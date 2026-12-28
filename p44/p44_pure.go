package p44

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p34"
	"math"
	"unsafe"
)

func Fn379(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, gM, gN, gO, gP, gQ, I, gR, gS, gT, gU, gV, gW, gX, gY, gZ int32
	var g0, g1, e, c, ab, eG, C, B, w, eH, z, u, v, g2, g3, g4 int32
	var g5, g6, g7, g8, g, g9, eI, eJ, cA, Q, ha, eK, eL, hb, hc, hd int32
	var he, hf, cB, hg, hh, E, eM, hi, hj, hk, hl, hm, hn, ho, ai, hp int32
	var cC, hq, hr, eN, eO, cD, hs, eP, ht, hu, eQ, hv, hw, aj, hx, hy int32
	var eR, hz, hA, hB, hC, hD, hE, hF, hG, hH, eS, hI, hJ, eT, hK, aw int32
	var ax, hL, hM, hN, hO, hP, hQ, cE, hR, hS, hT, hU, hV, bp, hW, eU int32
	var eV, eW, cF, cG, hX, ay, hY, hZ, h0, h1, h2, az, h3, h4, h5, h6 int32
	var h7, aA, ak, eX, eY, cH, h8, h9, ia, ib, ic, id, ie, bq, ig, ih int32
	var eZ, ii, ij, cI, V, ik, br, il, e0, im, in, bs, io, ip, bt, iq int32
	var ir, e1, is, cJ, it, iu, iv, cK, cL, cM, iw, e2, ix, iy, iz, cN int32
	var cO, cP, cQ, cR, iA, iB, iC, iD, iE, iF, aB, iG, iH, iI, e3, iJ int32
	var iK, e4, f, cS, iL, bu, iM, iN, aC, iO, e5, iP, e6, iQ, iR, cT int32
	var iS, cU, iT, iU, bv, iV, iW, iX, cV, iY, bw, iZ, i0, aD, i1, e7 int32
	var i2, e8, i3, i4, cW, i5, cX, i6, i7, bx, i8, i9, ja, by, jb, jc int32
	var jd, aE, je, e9, jf, jg, jh, cY, ji, cZ, jj, jk, bz, jl, jm, jn int32
	var bA, jo, jp, jq, aF, jr, fa, js, jt, ju, c0, jv, c1, jw, jx, bB int32
	var jy, jz, jA, bC, jB, jC, jD, aG, jE, fb, jF, jG, jH, c2, jI, c3 int32
	var jJ, jK, bD, jL, jM, jN, bE, jO, jP, jQ, aH, jR, fc, jS, jT, jU int32
	var c4, jV, c5, jW, jX, bF, jY, jZ, j0, y, j1, j2, aI, j3, fd, j4 int32
	var j5, j6, c6, j7, c7, j8, j9, bG, ka, kb, kc, A, kd, ke, aJ, kf int32
	var fe, kg, kh, ki, c8, kj, c9, kk, kl, bH, km, kn, ko, bI, kp, kq int32
	var kr, D, ks, kt, aK, ku, ff, kv, kw, kx, da, ky, db, kz, kA, bJ int32
	var kB, kC, kD, dc, kE, kF, aL, fg, kG, fh, kH, kI, kJ, kK, kL, dd int32
	var kM, kN, kO, bK, bL, fi, kP, kQ, kR, kS, kT, kU, kV, fj, kW, kX int32
	var bM, kY, kZ, bN, k0, fk, k1, k2, de, k3, fl, k4, k5, k6, k7, k8 int32
	var k9, la, df, lb, lc, ld, fm, le, dg, lf, lg, bO, lh, fn, li, lj int32
	var fo, fp, lk, ll, aM, lm, fq, ln, lo, lp, dh, lq, di, lr, ls, bP int32
	var lt, lu, lv, dj, lw, lx, aN, fr, ly, fs, lz, lA, lB, lC, lD, dk int32
	var lE, lF, lG, bQ, bR, ft, lH, lI, lJ, lK, lL, lM, lN, fu, lO, lP int32
	var bS, lQ, lR, bT, lS, fv, lT, lU, dl, lV, fw, lW, lX, lY, lZ, l3 int32
	var l4, l5, dm, l6, l7, l8, fx, l9, dn, ma, mb, bU, mc, fy, md, me int32
	var fz, fA, mf, mg, aO, mh, fB, mi, mj, mk, do, ml, dp, mm, mn, bV int32
	var mo, mp, mq, dq, mr, ms, aP, fC, mt, fD, mu, mv, mw, mx, my, dr int32
	var mz, mA, mB, bW, bX, fE, mC, mD, mE, mF, mG, mH, mI, fF, mJ, mK int32
	var bY, mL, mM, bZ, mN, fG, mO, mP, ds, mQ, fH, mR, mS, mT, mU, mV int32
	var mW, mX, dt, mY, mZ, m0, fI, m1, du, m2, m3, b0, m4, fJ, m5, m6 int32
	var dv, m7, dw, m8, fK, m9, na, nb, nc, nd, dx, ne, nf, ng, b1, b2 int32
	var fL, nh, ni, nj, nk, nl, nm, nn, fM, no, np, b3, nq, nr, b4, ns int32
	var fN, nt, nu, dy, nv, fO, nw, nx, ny, nz, nA, nB, nC, dz, nD, nE int32
	var nF, fP, nG, dA, nH, nI, b5, nJ, nK, nL, b6, nM, dB, nN, nO, nP int32
	var nQ, nR, dC, nS, nT, nU, aQ, aR, fQ, nV, nW, nX, nY, nZ, n0, n1 int32
	var fR, n2, n3, fS, aS, fT, n4, fU, n5, b7, n6, fV, fW, n7, n8, fX int32
	var fY, n9, oa, ob, oc, od, oe, of, dD, og, oh, oi, fZ, oj, b8, ok int32
	var f0, dE, ol, f1, om, on, oo, op, oq, dF, or, os, ot, b9, ca, f2 int32
	var ou, ov, ow, ox, oy, oz, oA, f3, oB, oC, cb, oD, oE, cc, oF, f4 int32
	var oG, oH, dG, oI, f5, oJ, oK, oL, oM, oN, oO, oP, dH, oQ, oR, oS int32
	var f6, oT, dI, oU, oV, cd, oW, oX, oY, dJ, oZ, ac, R, S, T, o0 int32
	var o1, o2, ce, o3, o4, o5, cf, o6, o7, o8, f7, aT, ad, N, x, o9 int32
	var pa, aU, pb, f8, pc, pd, pe, dK, pf, dL, pg, ph, cg, pi, pj, pk int32
	var al, f9, pl, ch, pm, pn, po, pp, ga, F, pq, pr, aV, ps, gb, pt int32
	var pu, pv, dM, pw, dN, px, py, ci, pz, pA, pB, am, gc, pC, cj, pD int32
	var pE, pF, pG, gd, U, pH, pI, aW, pJ, ge, pK, pL, pM, dO, pN, dP int32
	var pO, pP, ck, pQ, pR, pS, an, gf, pT, ao, pU, pV, pW, pX, gg, W int32
	var pY, X, ae, dQ, ap, gh, pZ, aX, K, L, cl, H, p0, gi, p1, p2 int32
	var p3, dR, p4, dS, p5, p6, cm, aY, p7, p8, p9, aZ, qa, cn, qb, qc int32
	var gj, qd, qe, gk, O, qf, qg, a0, a1, qh, gl, qi, qj, qk, dT, ql int32
	var dU, qm, qn, co, qo, qp, qq, Y, qr, a2, qs, cp, qt, qu, qv, qw int32
	var gm, a3, qx, gn, dV, dW, qy, a4, qz, qA, qB, qC, qD, a5, qE, qF int32
	var qG, qH, qI, a6, aq, gp, gq, dX, qJ, qK, qL, qM, qN, qO, qP, cq int32
	var qQ, qR, gr, qS, qT, dY, Z, qU, cr, qV, gs, qW, qX, cs, qY, qZ int32
	var ct, q0, q1, gt, q2, dZ, q3, q4, q5, d0, d1, d2, q6, gu, q7, q8 int32
	var q9, d3, d4, d5, d6, d7, ra, rb, rc, rd, re, rf, a7, rg, rh, ri int32
	var rj, d8, aa, rk, cu, cv, rl, rm, rn, ro, rp, af, gv, gw, gx, gy int32
	var gz, a8, cw, a9, ba, rq, gA, rr, rs, rt, ru, rv, d9, rw, rx, G int32
	var gB, ry, rz, rA, rB, rC, rD, rE, ar, rF, ea, rG, rH, gC, gD, eb int32
	var rI, gE, rJ, rK, gF, rL, rM, as, rN, rO, gG, rP, rQ, rR, rS, rT int32
	var rU, rV, rW, rX, gH, rY, rZ, gI, r0, bb, bc, r1, r2, r3, r4, r5 int32
	var r6, ec, r7, r8, r9, sa, sb, at, sc, sd, ed, se, ee, ef, eg, eh int32
	var ei, ej, ek, el, sf, sg, cx, sh, si, sj, gJ, em, en, eo, ep, eq int32
	var er, es, et, sk, sl, cy, sm, sn, so, bd, be, bf, bg, bh, bi, bj int32
	var bk, bl, sp, sq, eu, sr, ss, st, h, i, j, k, l, n, o, p int32
	var q, r, s, su, sv, sw, sx, sy, sz, J, sA, sB, sC int32
	var sD, ev, sE, ag, sF, sG, ew, ex, sH, ey, ez, gK, sI, bm, au, d float64
	var sJ, ah, sK, sL, eA, eB, sM, eC, eD, gL, sN, bn, av, cz, eE, eF float64
	var bo, t float64
	_, _ = ix, q7
	P = 0
	gM = m.G1
	if gM == 2 {
		goto x
	}
	e = l0
	c = l1
	ab = l2
	eG = P
	C = P
	B = P
	w = P
	eH = P
	z = P
	u = P
	v = P
	ev = float64(0)
y:
	g2 = m.G1
	if g2 == 2 {
		goto z
	}
	g = P
A:
	g9 = m.G1
	if g9 == 0 {
		goto B
	}
	cA = eG
	Q = eH
C:
	ha = m.G1
	eK = 0
	if base.B2i32(ha == eK)|base.B2i32(g == eK) != 0 {
		goto D
	}
	d = ev
E:
	hV = m.G1
	if hV != 0 {
		goto F
	}
	bp = base.F64_ne(d, d)
G:
	hW = m.G1
	if hW == 0 {
		goto H
	}
	cG = bp
I:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(g == 1) != 0 {
		goto J
	}
K:
	iK = m.G1
	if iK != 0 {
		goto L
	}
	e4 = 4598323
M:
	f = e4
	cS = cG
k:
	iL = m.G1
	if iL != 0 {
		goto N
	}
	bu = base.B2i32(c == 2)
O:
	iM = m.G1
	if iM == 0 {
		goto P
	}
	aC = bu
Q:
	iO = m.G1
	if aC != 0 {
		goto R
	}
	e5 = 1
S:
	if e5 != 0 {
		goto T
	}
	cU = aC
U:
	iT = m.G1
	if iT == 0 {
		goto V
	}
	bv = cU
W:
	iV = m.G1
	if base.B2i32(iV == 0)|base.B2i32(g == 3) != 0 {
		goto X
	}
	cV = bv
Y:
	iY = m.G1
	if iY != 0 {
		goto Z
	}
	bw = base.B2i32(cV != 2)
aa:
	iZ = m.G1
	if iZ == 0 {
		goto ab
	}
	aD = bw
ac:
	i1 = m.G1
	if aD != 0 {
		goto ad
	}
	e7 = 1
ae:
	if e7 != 0 {
		goto af
	}
	cX = aD
ag:
	i6 = m.G1
	if i6 == 0 {
		goto ah
	}
	bx = cX
ai:
	i8 = m.G1
	if base.B2i32(i8 == 0)|base.B2i32(g == 5) != 0 {
		goto aj
	}
	by = bx
ak:
	jb = m.G1
	if jb == 0 {
		goto al
	}
	aE = by
am:
	je = m.G1
	if aE != 0 {
		goto an
	}
	e9 = 1
ao:
	if e9 != 0 {
		goto ap
	}
	cZ = aE
aq:
	jj = m.G1
	if jj == 0 {
		goto ar
	}
	bz = cZ
as:
	jl = m.G1
	if base.B2i32(jl == 0)|base.B2i32(g == 7) != 0 {
		goto at
	}
	bA = bz
au:
	jo = m.G1
	if jo == 0 {
		goto av
	}
	aF = bA
aw:
	jr = m.G1
	if aF != 0 {
		goto ax
	}
	fa = 1
ay:
	if fa != 0 {
		goto az
	}
	c1 = aF
aA:
	jw = m.G1
	if jw == 0 {
		goto aB
	}
	bB = c1
aC:
	jy = m.G1
	if base.B2i32(jy == 0)|base.B2i32(g == 9) != 0 {
		goto aD
	}
	bC = bB
aE:
	jB = m.G1
	if jB == 0 {
		goto aF
	}
	aG = bC
aG:
	jE = m.G1
	if aG != 0 {
		goto aH
	}
	fb = 1
aI:
	if fb != 0 {
		goto aJ
	}
	c3 = aG
aK:
	jJ = m.G1
	if jJ == 0 {
		goto aL
	}
	bD = c3
aM:
	jL = m.G1
	if base.B2i32(jL == 0)|base.B2i32(g == 11) != 0 {
		goto aN
	}
	bE = bD
aO:
	jO = m.G1
	if jO == 0 {
		goto aP
	}
	aH = bE
aQ:
	jR = m.G1
	if aH != 0 {
		goto aR
	}
	fc = 1
aS:
	if fc != 0 {
		goto aT
	}
	c5 = aH
aU:
	jW = m.G1
	if jW == 0 {
		goto aV
	}
	bF = c5
aW:
	jY = m.G1
	if base.B2i32(jY == 0)|base.B2i32(g == 13) != 0 {
		goto aX
	}
	y = C
aY:
	j1 = m.G1
	if j1 == 0 {
		goto aZ
	}
	aI = bF
a0:
	j3 = m.G1
	if aI != 0 {
		goto a1
	}
	fd = 1
a2:
	if fd != 0 {
		goto a3
	}
	c7 = aI
a4:
	j8 = m.G1
	if j8 == 0 {
		goto a5
	}
	bG = c7
a6:
	ka = m.G1
	if base.B2i32(ka == 0)|base.B2i32(g == 15) != 0 {
		goto a7
	}
	A = B
a8:
	kd = m.G1
	if kd == 0 {
		goto a9
	}
	aJ = bG
ba:
	kf = m.G1
	if aJ != 0 {
		goto bb
	}
	fe = 1
bc:
	if fe != 0 {
		goto bd
	}
	c9 = aJ
be:
	kk = m.G1
	if kk == 0 {
		goto bf
	}
	bH = c9
bg:
	km = m.G1
	if base.B2i32(km == 0)|base.B2i32(g == 17) != 0 {
		goto bh
	}
	bI = bH
bi:
	kp = m.G1
	if base.B2i32(kp == 0)|base.B2i32(g == 18) != 0 {
		goto bj
	}
	D = z
bk:
	ks = m.G1
	if ks == 0 {
		goto bl
	}
	aK = bI
bm:
	ku = m.G1
	if aK != 0 {
		goto bn
	}
	ff = 1
bo:
	if ff != 0 {
		goto bp
	}
	db = aK
bq:
	kz = m.G1
	if kz == 0 {
		goto br
	}
	bJ = db
bs:
	kB = m.G1
	if base.B2i32(kB == 0)|base.B2i32(g == 20) != 0 {
		goto bt
	}
	dc = bJ
bu:
	kE = m.G1
	kF = m.G1
	if kF != 0 {
		goto bv
	}
	aL = base.B2i32(dc != 2)
bw:
	if aL != 0 {
		goto bx
	}
	fg = 1
by:
	if fg != 0 {
		goto bz
	}
	fp = aL
bA:
	lk = m.G1
	if lk == 0 {
		goto bB
	}
	aM = fp
bC:
	lm = m.G1
	if aM != 0 {
		goto bD
	}
	fq = 1
bE:
	if fq != 0 {
		goto bF
	}
	di = aM
bG:
	lr = m.G1
	if lr == 0 {
		goto bH
	}
	bP = di
bI:
	lt = m.G1
	if base.B2i32(lt == 0)|base.B2i32(g == 24) != 0 {
		goto bJ
	}
	dj = bP
bK:
	lw = m.G1
	lx = m.G1
	if lx != 0 {
		goto bL
	}
	aN = base.B2i32(dj != 2)
bM:
	if aN != 0 {
		goto bN
	}
	fr = 1
bO:
	if fr != 0 {
		goto bP
	}
	fA = aN
bQ:
	mf = m.G1
	if mf == 0 {
		goto bR
	}
	aO = fA
bS:
	mh = m.G1
	if aO != 0 {
		goto bT
	}
	fB = 1
bU:
	if fB != 0 {
		goto bV
	}
	dp = aO
bW:
	mm = m.G1
	if mm == 0 {
		goto bX
	}
	bV = dp
bY:
	mo = m.G1
	if base.B2i32(mo == 0)|base.B2i32(g == 28) != 0 {
		goto bZ
	}
	dq = bV
b0:
	mr = m.G1
	ms = m.G1
	if ms != 0 {
		goto b1
	}
	aP = base.B2i32(dq != 2)
b2:
	if aP != 0 {
		goto b3
	}
	fC = 1
b4:
	if fC != 0 {
		goto b5
	}
	dw = aP
b6:
	m8 = m.G1
	if base.B2i32(m8 == 0)|base.B2i32(g == 31) != 0 {
		goto b7
	}
	dA = dw
b8:
	nH = m.G1
	if nH == 0 {
		goto b9
	}
	b5 = dA
ca:
	nJ = m.G1
	if base.B2i32(nJ == 0)|base.B2i32(g == 32) != 0 {
		goto cb
	}
	b6 = b5
cc:
	nM = m.G1
	if base.B2i32(nM == 0)|base.B2i32(g == 33) != 0 {
		goto cd
	}
	b8 = b6
ce:
	ok = m.G1
	if ok == 0 {
		goto cf
	}
	dE = b8
cg:
	ol = m.G1
	if base.B2i32(ol == 0)|base.B2i32(g == 34) != 0 {
		goto ch
	}
	dI = dE
ci:
	oU = m.G1
	if oU == 0 {
		goto cj
	}
	cd = dI
ck:
	oW = m.G1
	if base.B2i32(oW == 0)|base.B2i32(g == 35) != 0 {
		goto cl
	}
	dJ = cd
cm:
	oZ = m.G1
	if oZ == 0 {
		aT = dJ
		ad = y
		N = A
		x = D
		goto h
	}
	ac = dJ
	R = y
	S = A
	T = D
d:
	o0 = m.G1
	if base.B2i32(o0 == 0)|base.B2i32(g == 36) != 0 {
		goto cn
	}
	ce = ac
co:
	o3 = m.G1
	if base.B2i32(o3 == 0)|base.B2i32(g == 37) != 0 {
		goto cp
	}
	cf = ce
cq:
	o6 = m.G1
	if base.B2i32(o6 == 0)|base.B2i32(g == 38) != 0 {
		goto cr
	}
	f7 = T
cs:
	aT = cf
	ad = R
	N = S
	x = f7
h:
	o9 = m.G1
	if o9 == 0 {
		goto ct
	}
	aU = aT
cu:
	pb = m.G1
	if aU != 0 {
		goto cv
	}
	f8 = 1
cw:
	if f8 != 0 {
		goto cx
	}
	dL = aU
cy:
	pg = m.G1
	if pg == 0 {
		goto cz
	}
	cg = dL
cA:
	pi = m.G1
	if base.B2i32(pi == 0)|base.B2i32(g == 40) != 0 {
		goto cB
	}
	al = cg
cC:
	f9 = 1
	pl = m.G1
	if pl != 0 {
		goto cD
	}
	ch = base.B2i32(al&f9 == 0)
cE:
	pm = m.G1
	if ch|pm == 0 {
		F = al >> (uint(f9) % 32)
		goto cF
	}
	pn = m.G1
	if base.B2i32(pn == 0)|base.B2i32(g == 41) != 0 {
		goto cG
	}
	ga = al
cH:
	F = ga
cF:
	pq = m.G1
	if pq == 0 {
		goto cI
	}
	aV = ch
cJ:
	ps = m.G1
	if aV != 0 {
		goto cK
	}
	gb = 1
cL:
	if gb != 0 {
		goto cM
	}
	dN = aV
cN:
	px = m.G1
	if px == 0 {
		goto cO
	}
	ci = dN
cP:
	pz = m.G1
	if base.B2i32(pz == 0)|base.B2i32(g == 43) != 0 {
		goto cQ
	}
	am = ci
cR:
	gc = 1
	pC = m.G1
	if pC != 0 {
		goto cS
	}
	cj = base.B2i32(am&gc == 0)
cT:
	pD = m.G1
	if cj|pD == 0 {
		U = am >> (uint(gc) % 32)
		goto cU
	}
	pE = m.G1
	if base.B2i32(pE == 0)|base.B2i32(g == 44) != 0 {
		goto cV
	}
	gd = am
cW:
	U = gd
cU:
	pH = m.G1
	if pH == 0 {
		goto cX
	}
	aW = cj
cY:
	pJ = m.G1
	if aW != 0 {
		goto cZ
	}
	ge = 1
c0:
	if ge != 0 {
		goto c1
	}
	dP = aW
c2:
	pO = m.G1
	if pO == 0 {
		goto c3
	}
	ck = dP
c4:
	pQ = m.G1
	if base.B2i32(pQ == 0)|base.B2i32(g == 46) != 0 {
		goto c5
	}
	an = ck
c6:
	gf = 1
	pT = m.G1
	if pT != 0 {
		goto c7
	}
	ao = base.B2i32(an&gf == 0)
c8:
	pU = m.G1
	if ao|pU == 0 {
		W = an >> (uint(gf) % 32)
		goto c9
	}
	pV = m.G1
	if base.B2i32(pV == 0)|base.B2i32(g == 47) != 0 {
		goto da
	}
	gg = an
db:
	W = gg
c9:
	pY = m.G1
	if pY == 0 {
		goto dc
	}
	aX = F
	K = U
	L = W
	cl = ao
	H = v
dd:
	p0 = m.G1
	if aX != 0 {
		goto de
	}
	gi = 1
df:
	if gi != 0 {
		goto dg
	}
	dS = aX
dh:
	p5 = m.G1
	if p5 == 0 {
		goto di
	}
	cm = dS
	aY = u
dj:
	p7 = m.G1
	if base.B2i32(p7 == 0)|base.B2i32(g == 49) != 0 {
		goto dk
	}
	aZ = cm
dl:
	qa = m.G1
	if qa != 0 {
		goto dm
	}
	cn = base.B2i32(uint32(aZ-1) < 2)
dn:
	qb = m.G1
	if qb == 0 {
		goto do
	}
dp:
	qc = m.G1
	if base.B2i32(qc == 0)|base.B2i32(g == 50) != 0 {
		goto dq
	}
	gk = aY
dr:
	O = gk
ds:
	qf = m.G1
	if qf == 0 {
		goto dt
	}
	a0 = aZ
	a1 = cn
du:
	qh = m.G1
	if a1 != 0 {
		goto dv
	}
	gl = 1
dw:
	if gl != 0 {
		goto dx
	}
	dU = a1
dy:
	qm = m.G1
	if qm == 0 {
		goto dz
	}
	co = dU
dA:
	qo = m.G1
	if base.B2i32(qo == 0)|base.B2i32(g == 52) != 0 {
		goto dB
	}
	Y = c
dC:
	qr = m.G1
	if qr != 0 {
		goto dD
	}
	a2 = base.B2i32(Y == 2)
dE:
	qs = m.G1
	if qs == 0 {
		goto dF
	}
	cp = a0
dG:
	qt = m.G1
	if qt|cp != 0 {
		goto dH
	}
	a3 = Y >> 1
dI:
	qx = m.G1
	if qx == 0 {
		goto dJ
	}
	dV = Y
	dW = a3
dK:
	qy = m.G1
	if base.B2i32(qy == 0)|base.B2i32(g == 54) != 0 {
		goto dL
	}
dM:
	d8 = dV
	aa = dW
l:
	rk = m.G1
	if rk == 0 {
		goto dN
	}
	cu = d8
	cv = a2
dO:
	rl = m.G1
	if base.B2i32(rl == 0)|base.B2i32(g == 55) != 0 {
		goto dP
	}
dQ:
	rn = m.G1
	if rn == 0 {
		goto dR
	}
	a8 = cu
	cw = K
	a9 = L
	ba = cv
dS:
	rq = m.G1
	if base.B2i32(rq == 0)|base.B2i32(g == 56) != 0 {
		goto dT
	}
	cz = d
dU:
	sb = m.G1
	if base.B2i32(sb == 0)|base.B2i32(g == 57) != 0 {
		goto dV
	}
	ed = a8
dW:
	se = m.G1
	if se == 0 {
		goto dX
	}
	ee = ed
	ef = aa
	eg = cw
	eh = a9
	ei = ba
	ej = x
	ek = O
	el = H
	eE = cz
dY:
	sf = m.G1
	if sf == 0 {
		goto dZ
	}
	cx = e
d0:
	sh = m.G1
	if base.B2i32(sh == 0)|base.B2i32(g == 58) != 0 {
		goto d1
	}
d2:
	sj = m.G1
	if sj == 0 {
		goto d3
	}
	gJ = cx
	em = ee
	en = ef
	eo = eg
	ep = eh
	eq = ei
	er = ej
	es = ek
	et = el
	eF = eE
d4:
	sk = m.G1
	if sk == 0 {
		goto d5
	}
	cy = gJ
d6:
	sm = m.G1
	if base.B2i32(sm == 0)|base.B2i32(g == 59) != 0 {
		goto d7
	}
d8:
	so = m.G1
	if so == 0 {
		goto d9
	}
	bd = cy
	be = em
	bf = en
	bg = eo
	bh = ep
	bi = eq
	bj = er
	bk = es
	bl = et
	bo = eF
g:
	sp = m.G1
	if sp == 0 {
		goto ea
	}
	eu = bd
eb:
	sr = m.G1
	if base.B2i32(sr == 0)|base.B2i32(g == 60) != 0 {
		goto ec
	}
ed:
	st = m.G1
	if st == 0 {
		goto ee
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP - 52
	gQ = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gR = *(*int32)(unsafe.Add(a, uint32(I)))
	gS = *(*int32)(unsafe.Add(a, uint32(I)+8))
	gT = *(*int32)(unsafe.Add(a, uint32(I)+12))
	gU = *(*int32)(unsafe.Add(a, uint32(I)+16))
	gV = *(*int32)(unsafe.Add(a, uint32(I)+20))
	gW = *(*int32)(unsafe.Add(a, uint32(I)+24))
	gX = *(*int32)(unsafe.Add(a, uint32(I)+28))
	sD = *(*float64)(unsafe.Add(a, uint32(I)+32))
	gY = *(*int32)(unsafe.Add(a, uint32(I)+40))
	gZ = *(*int32)(unsafe.Add(a, uint32(I)+44))
	g0 = *(*int32)(unsafe.Add(a, uint32(I)+48))
	g1 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	e = gR
	c = g1
	ab = gS
	eG = gT
	C = gU
	B = gV
	w = gW
	eH = gX
	z = gY
	u = g0
	v = gZ
	ev = sD
	goto y
a:
	su = m.G2
	sv = *(*int32)(unsafe.Add(a, uint32(su)))
	*(*int32)(unsafe.Add(a, uint32(sv))) = s
	sw = m.G2
	sx = m.G2
	sy = *(*int32)(unsafe.Add(a, uint32(sx)))
	*(*int32)(unsafe.Add(a, uint32(sw))) = sy + 4
	sz = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(sz)))
	*(*int32)(unsafe.Add(a, uint32(J))) = h
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = Q
	*(*float64)(unsafe.Add(a, uint32(J)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(J)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(J)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(J)+48)) = q
	sA = m.G2
	sB = m.G2
	sC = *(*int32)(unsafe.Add(a, uint32(sB)))
	*(*int32)(unsafe.Add(a, uint32(sA))) = sC + 52
	m.StepsLeft = b
	return 0
z:
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 - 4
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g = g8
	goto A
B:
	eI = m.G0
	eJ = eI - 16
	m.G0 = eJ
	cA = eI
	Q = eJ
	goto C
D:
	eL = 0
	hb = m.G1
	if hb == 2 {
		goto ef
	}
	E = ab
	eM = eL
	ag = float64(0)
eg:
	hi = m.G1
	if hi == 2 {
		goto eh
	}
	ai = eL
ei:
	hp = m.G1
	if hp != 0 {
		goto ej
	}
	cC = base.B2i32(E == 0)
ek:
	hq = m.G1
	if hq == 0 {
		goto el
	}
	cD = cC
em:
	hs = m.G1
	eP = 0
	if base.B2i32(hs == eP)|base.B2i32(ai == eP) != 0 {
		goto en
	}
eo:
	hu = m.G1
	if hu == 0 {
		goto ep
	}
	eQ = cD
eq:
	hv = m.G1
	if hv == 0 {
		goto er
	}
	aj = eQ
es:
	hx = m.G1
	if hx == 0 {
		goto et
	}
eu:
	hy = m.G1
	if base.B2i32(hy == 0)|base.B2i32(ai == 1) != 0 {
		goto ev
	}
	ew = ag
ew:
	hA = m.G1
	if hA == 0 {
		goto ex
	}
	ex = ew
ey:
	hB = m.G1
	if base.B2i32(hB == 0)|base.B2i32(ai == 2) != 0 {
		goto ez
	}
	ey = ex
eA:
	hD = m.G1
	if hD == 0 {
		goto eB
	}
	ez = ey
eC:
	hE = m.G1
	if base.B2i32(hE == 0)|base.B2i32(ai == 3) != 0 {
		goto eD
	}
eE:
	hG = m.G1
	if hG == 0 {
		goto eF
	}
	gK = ez
eG:
	hH = m.G1
	if base.B2i32(hH == 0)|base.B2i32(ai == 4) != 0 {
		goto eH
	}
	eT = E
eI:
	hK = m.G1
	if hK == 0 {
		goto eJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	hU = m.G1
	if hU == 1 {
		h = e
		i = c
		j = ab
		k = cA
		l = C
		n = B
		o = w
		p = z
		q = u
		r = v
		t = ev
		s = 0
		goto a
	}
	d = au
	goto E
ef:
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he - 16
	hf = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(hf)))
	hg = *(*int32)(unsafe.Add(a, uint32(cB)))
	hh = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	sE = *(*float64)(unsafe.Add(a, uint32(cB)+8))
	E = hg
	eM = hh
	ag = sE
	goto eg
e:
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = ax
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP + 4
	hQ = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = E
	*(*int32)(unsafe.Add(a, uint32(cE)+4)) = aw
	*(*float64)(unsafe.Add(a, uint32(cE)+8)) = bm
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT + 16
	au = float64(0)
	goto b
eh:
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl - 4
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	ai = ho
	goto ei
ej:
	cC = eM
	goto ek
el:
	if cC == 0 {
		goto eK
	}
eL:
	eN = 0
	eO = base.B2i32(E&1 == eN)
	if eO == eN {
		goto eM
	}
	cD = eO
	goto em
eK:
	hr = base.B2i32(E&3 == 0)
	if E&3 == 0 {
		eQ = hr
		goto eq
	}
	goto eL
eM:
	au = base.F64_convert_i32_s(E >> 1)
	goto b
en:
	m.StepsLeft = b - 1
	Fn2388(m, E, 16795689)
	a = m.M
	b = m.StepsLeft
	ht = m.G1
	if ht == 1 {
		aw = cD
		bm = ag
		ax = 0
		goto e
	}
	goto eo
ep:
	base.Wasm_trap_unreachable()
	for {
	}
er:
	hw = *(*int32)(unsafe.Add(a, uint32(E)))
	aj = hw&31 - 4
	goto es
et:
	switch aj {
	case 0:
		goto eN
	case 1:
		ez = ag
		goto eC
	default:
		gK = ag
		goto eG
	case 6:
	case 11:
		ex = ag
		goto ey
	}
	goto eu
eN:
	sF = *(*float64)(unsafe.Add(a, uint32(E+12)))
	au = sF
	goto b
ev:
	m.StepsLeft = b - 1
	sG = Fn1650(m, E)
	a = m.M
	b = m.StepsLeft
	eR = 1
	hz = m.G1
	if hz == eR {
		aw = aj
		bm = ag
		ax = eR
		goto e
	}
	ew = sG
	goto ew
ex:
	au = ew
	goto b
ez:
	m.StepsLeft = b - 1
	sH = Fn4468(m, E)
	a = m.M
	b = m.StepsLeft
	hC = m.G1
	if hC == 1 {
		aw = aj
		bm = ex
		ax = 2
		goto e
	}
	ey = sH
	goto eA
eB:
	au = ey
	goto b
eD:
	m.StepsLeft = b - 1
	Fn2388(m, E, 16795689)
	a = m.M
	b = m.StepsLeft
	hF = m.G1
	if hF == 1 {
		aw = aj
		bm = ez
		ax = 3
		goto e
	}
	goto eE
eF:
	base.Wasm_trap_unreachable()
	for {
	}
eH:
	eS = 4
	m.StepsLeft = b - 1
	hI = Fn4447(m, E, eS, 16795689, 3505)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		aw = aj
		bm = gK
		ax = eS
		goto e
	}
	eT = hI
	goto eI
eJ:
	sI = *(*float64)(unsafe.Add(a, uint32(eT+12)))
	au = sI
	goto b
F:
	bp = cA
	goto G
H:
	if bp != 0 {
		cF = bp
		goto m
	}
	eU = base.F64_eq(base.F64_abs(d), math.Float64frombits(uint64(0x7ff0000000000000)))
	if eU != 0 {
		f = ab
		cS = eU
		goto k
	}
	eV = base.F64_lt(d, float64(2.298874e+06))
	if eV != 0 {
		cF = eV
		goto m
	}
	eW = base.B2i32(base.F64_gt(d, float64(2.426355e+06)) == 0)
	if base.F64_gt(d, float64(2.426355e+06)) == 0 {
		f = ab
		cS = eW
		goto k
	}
	cF = eW
m:
	cG = cF
	goto I
J:
	ay = 0
	hY = m.G1
	if hY == 2 {
		goto eO
	}
	aA = 16878822
	ak = ay
	eX = ay
	eY = ay
	cH = ay
eP:
	h8 = m.G1
	if h8 == 2 {
		goto eQ
	}
	bq = ay
eR:
	ig = m.G1
	if ig == 0 {
		goto eS
	}
	cI = eX
	V = eY
eT:
	ik = m.G1
	if ik == 0 {
		goto eU
	}
	br = cI
eV:
	il = m.G1
	e0 = 0
	if base.B2i32(il == e0)|base.B2i32(bq == e0) != 0 {
		goto eW
	}
	bs = br
eX:
	io = m.G1
	if io == 0 {
		goto eY
	}
	bt = cH
eZ:
	iq = m.G1
	if base.B2i32(iq == 0)|base.B2i32(bq == 1) != 0 {
		goto e0
	}
	cJ = ak
e1:
	it = m.G1
	if it == 0 {
		goto e2
	}
	cK = aA
	cL = cJ
	cM = bs
e3:
	iw = m.G1
	if base.B2i32(iw == 0)|base.B2i32(bq == 2) != 0 {
		goto e4
	}
n:
	iz = m.G1
	if iz == 0 {
		goto e5
	}
o:
	e3 = 1
	iJ = m.G1
	if iJ == e3 {
		h = e
		i = c
		j = ab
		k = cG
		l = C
		n = B
		o = w
		p = z
		q = u
		r = v
		t = d
		s = e3
		goto a
	}
	goto K
eO:
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 - 20
	h2 = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(h2)))
	h3 = *(*int32)(unsafe.Add(a, uint32(az)))
	h4 = *(*int32)(unsafe.Add(a, uint32(az)+8))
	h5 = *(*int32)(unsafe.Add(a, uint32(az)+12))
	h6 = *(*int32)(unsafe.Add(a, uint32(az)+16))
	h7 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	aA = h3
	ak = h7
	eX = h4
	eY = h5
	cH = h6
	goto eP
i:
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = cR
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE + 4
	iF = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = cN
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = cO
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = cP
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(aB)+16)) = cQ
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI + 20
	goto o
eQ:
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib - 4
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	bq = ie
	goto eR
eS:
	ih = m.G0
	eZ = ih - 16
	m.G0 = eZ
	m.StepsLeft = b - 1
	ii = Fn7081(m)
	a = m.M
	b = m.StepsLeft
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	cI = base.B2i32(ij&-3 == 0)
	V = eZ
	goto eT
eU:
	if cI != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = ak
	br = V + 8
	goto eV
eW:
	m.StepsLeft = b - 1
	im = Fn7181(m, br)
	a = m.M
	b = m.StepsLeft
	in = m.G1
	if in == 1 {
		cN = aA
		cO = ak
		cP = br
		cQ = cH
		cR = 0
		goto i
	}
	bs = im
	goto eX
eY:
	ip = *(*int32)(unsafe.Add(a, uint32(V)+8))
	bt = ip
	goto eZ
e0:
	m.StepsLeft = b - 1
	ir = Fn2352(m, 0, bs, bt, aA, ak)
	a = m.M
	b = m.StepsLeft
	e1 = 1
	is = m.G1
	if is == e1 {
		cN = aA
		cO = ak
		cP = bs
		cQ = bt
		cR = e1
		goto i
	}
	cJ = ir
	goto e1
e2:
	iu = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = cJ
	iv = *(*int32)(unsafe.Add(a, _consts[1]))
	cK = iu
	cL = iv
	cM = V + 12
	goto e3
e4:
	e2 = 1
	m.StepsLeft = b - 1
	ix = Fn7065(m, cK, cL, e2, cM)
	a = m.M
	b = m.StepsLeft
	iy = m.G1
	if iy == e2 {
		cN = cK
		cO = cL
		cP = cM
		cQ = bt
		cR = 2
		goto i
	}
	goto n
e5:
	m.G0 = V + 16
	goto o
L:
	e4 = ab
	goto M
N:
	bu = cS
	goto O
P:
	if bu != 0 {
		ee = c
		ef = bu
		eg = C
		eh = B
		ei = w
		ej = z
		ek = u
		el = v
		eE = d
		goto dY
	}
	iN = *(*int32)(unsafe.Add(a, _consts[2]))
	aC = iN
	goto Q
R:
	e5 = iO
	goto S
T:
	iP = m.G1
	if base.B2i32(iP == 0)|base.B2i32(g == 2) != 0 {
		goto e6
	}
	cT = aC
e7:
	iS = m.G1
	if iS == 0 {
		goto e8
	}
e9:
	cU = cT
	goto U
e6:
	e6 = 2
	m.StepsLeft = b - 1
	iQ = Fn6292(m, 16875221, e6)
	a = m.M
	b = m.StepsLeft
	iR = m.G1
	if iR == 1 {
		h = e
		i = c
		j = f
		k = aC
		l = C
		n = B
		o = w
		p = z
		q = u
		r = v
		t = d
		s = e6
		goto a
	}
	cT = iQ
	goto e7
e8:
	*(*int32)(unsafe.Add(a, _consts[2])) = cT
	goto e9
V:
	m.StepsLeft = b - 1
	iU = Fn6298(m, cU)
	a = m.M
	b = m.StepsLeft
	bv = iU
	goto W
X:
	m.StepsLeft = b - 1
	iW = Fn3112(m, c, bv)
	a = m.M
	b = m.StepsLeft
	iX = m.G1
	if iX == 1 {
		h = e
		i = c
		j = f
		k = bv
		l = C
		n = B
		o = w
		p = z
		q = u
		r = v
		t = d
		s = 3
		goto a
	}
	cV = iW
	goto Y
Z:
	bw = cV
	goto aa
ab:
	if bw != 0 {
		ac = bw
		R = C
		S = B
		T = z
		goto d
	}
	i0 = *(*int32)(unsafe.Add(a, _consts[3]))
	aD = i0
	goto ac
ad:
	e7 = i1
	goto ae
af:
	i2 = m.G1
	if base.B2i32(i2 == 0)|base.B2i32(g == 4) != 0 {
		goto fa
	}
	cW = aD
fb:
	i5 = m.G1
	if i5 == 0 {
		goto fc
	}
fd:
	cX = cW
	goto ag
fa:
	e8 = 4
	m.StepsLeft = b - 1
	i3 = Fn6292(m, 16780938, e8)
	a = m.M
	b = m.StepsLeft
	i4 = m.G1
	if i4 == 1 {
		h = e
		i = c
		j = f
		k = aD
		l = C
		n = B
		o = w
		p = z
		q = u
		r = v
		t = d
		s = e8
		goto a
	}
	cW = i3
	goto fb
fc:
	*(*int32)(unsafe.Add(a, _consts[3])) = cW
	goto fd
ah:
	m.StepsLeft = b - 1
	i7 = Fn6298(m, cX)
	a = m.M
	b = m.StepsLeft
	bx = i7
	goto ai
aj:
	m.StepsLeft = b - 1
	i9 = Fn3112(m, c, bx)
	a = m.M
	b = m.StepsLeft
	ja = m.G1
	if ja == 1 {
		h = e
		i = c
		j = f
		k = bx
		l = C
		n = B
		o = w
		p = z
		q = u
		r = v
		t = d
		s = 5
		goto a
	}
	by = i9
	goto ak
al:
	jc = base.B2i32(by != 2)
	if by != 2 {
		ac = jc
		R = C
		S = B
		T = z
		goto d
	}
	jd = *(*int32)(unsafe.Add(a, _consts[4]))
	aE = jd
	goto am
an:
	e9 = je
	goto ao
ap:
	jf = m.G1
	if base.B2i32(jf == 0)|base.B2i32(g == 6) != 0 {
		goto fe
	}
	cY = aE
ff:
	ji = m.G1
	if ji == 0 {
		goto fg
	}
fh:
	cZ = cY
	goto aq
fe:
	m.StepsLeft = b - 1
	jg = Fn6292(m, 16821289, 4)
	a = m.M
	b = m.StepsLeft
	jh = m.G1
	if jh == 1 {
		h = e
		i = c
		j = f
		k = aE
		l = C
		n = B
		o = w
		p = z
		q = u
		r = v
		t = d
		s = 6
		goto a
	}
	cY = jg
	goto ff
fg:
	*(*int32)(unsafe.Add(a, _consts[4])) = cY
	goto fh
ar:
	m.StepsLeft = b - 1
	jk = Fn6298(m, cZ)
	a = m.M
	b = m.StepsLeft
	bz = jk
	goto as
at:
	m.StepsLeft = b - 1
	jm = Fn3112(m, c, bz)
	a = m.M
	b = m.StepsLeft
	jn = m.G1
	if jn == 1 {
		h = e
		i = c
		j = f
		k = bz
		l = C
		n = B
		o = w
		p = z
		q = u
		r = v
		t = d
		s = 7
		goto a
	}
	bA = jm
	goto au
av:
	jp = base.B2i32(bA == 2)
	if bA == 2 {
		ac = jp
		R = C
		S = B
		T = z
		goto d
	}
	jq = *(*int32)(unsafe.Add(a, _consts[5]))
	aF = jq
	goto aw
ax:
	fa = jr
	goto ay
az:
	js = m.G1
	if base.B2i32(js == 0)|base.B2i32(g == 8) != 0 {
		goto fi
	}
	c0 = aF
fj:
	jv = m.G1
	if jv == 0 {
		goto fk
	}
fl:
	c1 = c0
	goto aA
fi:
	m.StepsLeft = b - 1
	jt = Fn6292(m, 16826563, 3)
	a = m.M
	b = m.StepsLeft
	ju = m.G1
	if ju == 1 {
		h = e
		i = c
		j = f
		k = aF
		l = C
		n = B
		o = w
		p = z
		q = u
		r = v
		t = d
		s = 8
		goto a
	}
	c0 = jt
	goto fj
fk:
	*(*int32)(unsafe.Add(a, _consts[5])) = c0
	goto fl
aB:
	m.StepsLeft = b - 1
	jx = Fn6298(m, c1)
	a = m.M
	b = m.StepsLeft
	bB = jx
	goto aC
aD:
	m.StepsLeft = b - 1
	jz = Fn3112(m, c, bB)
	a = m.M
	b = m.StepsLeft
	jA = m.G1
	if jA == 1 {
		h = e
		i = c
		j = f
		k = bB
		l = C
		n = B
		o = w
		p = z
		q = u
		r = v
		t = d
		s = 9
		goto a
	}
	bC = jz
	goto aE
aF:
	jC = base.B2i32(bC == 2)
	if bC == 2 {
		ac = jC
		R = C
		S = B
		T = z
		goto d
	}
	jD = *(*int32)(unsafe.Add(a, _consts[6]))
	aG = jD
	goto aG
aH:
	fb = jE
	goto aI
aJ:
	jF = m.G1
	if base.B2i32(jF == 0)|base.B2i32(g == 10) != 0 {
		goto fm
	}
	c2 = aG
fn:
	jI = m.G1
	if jI == 0 {
		goto fo
	}
fp:
	c3 = c2
	goto aK
fm:
	m.StepsLeft = b - 1
	jG = Fn6292(m, 16781005, 4)
	a = m.M
	b = m.StepsLeft
	jH = m.G1
	if jH == 1 {
		h = e
		i = c
		j = f
		k = aG
		l = C
		n = B
		o = w
		p = z
		q = u
		r = v
		t = d
		s = 10
		goto a
	}
	c2 = jG
	goto fn
fo:
	*(*int32)(unsafe.Add(a, _consts[6])) = c2
	goto fp
aL:
	m.StepsLeft = b - 1
	jK = Fn6298(m, c3)
	a = m.M
	b = m.StepsLeft
	bD = jK
	goto aM
aN:
	m.StepsLeft = b - 1
	jM = Fn3112(m, c, bD)
	a = m.M
	b = m.StepsLeft
	jN = m.G1
	if jN == 1 {
		h = e
		i = c
		j = f
		k = bD
		l = C
		n = B
		o = w
		p = z
		q = u
		r = v
		t = d
		s = 11
		goto a
	}
	bE = jM
	goto aO
aP:
	jP = base.B2i32(bE == 2)
	if bE == 2 {
		ac = jP
		R = C
		S = B
		T = z
		goto d
	}
	jQ = *(*int32)(unsafe.Add(a, _consts[7]))
	aH = jQ
	goto aQ
aR:
	fc = jR
	goto aS
aT:
	jS = m.G1
	if base.B2i32(jS == 0)|base.B2i32(g == 12) != 0 {
		goto fq
	}
	c4 = aH
fr:
	jV = m.G1
	if jV == 0 {
		goto fs
	}
ft:
	c5 = c4
	goto aU
fq:
	m.StepsLeft = b - 1
	jT = Fn6292(m, 16821289, 4)
	a = m.M
	b = m.StepsLeft
	jU = m.G1
	if jU == 1 {
		h = e
		i = c
		j = f
		k = aH
		l = C
		n = B
		o = w
		p = z
		q = u
		r = v
		t = d
		s = 12
		goto a
	}
	c4 = jT
	goto fr
fs:
	*(*int32)(unsafe.Add(a, _consts[7])) = c4
	goto ft
aV:
	m.StepsLeft = b - 1
	jX = Fn6298(m, c5)
	a = m.M
	b = m.StepsLeft
	bF = jX
	goto aW
aX:
	m.StepsLeft = b - 1
	jZ = Fn3112(m, c, bF)
	a = m.M
	b = m.StepsLeft
	j0 = m.G1
	if j0 == 1 {
		h = e
		i = c
		j = f
		k = bF
		l = C
		n = B
		o = w
		p = z
		q = u
		r = v
		t = d
		s = 13
		goto a
	}
	y = jZ
	goto aY
aZ:
	j2 = *(*int32)(unsafe.Add(a, _consts[8]))
	aI = j2
	goto a0
a1:
	fd = j3
	goto a2
a3:
	j4 = m.G1
	if base.B2i32(j4 == 0)|base.B2i32(g == 14) != 0 {
		goto fu
	}
	c6 = aI
fv:
	j7 = m.G1
	if j7 == 0 {
		goto fw
	}
fx:
	c7 = c6
	goto a4
fu:
	m.StepsLeft = b - 1
	j5 = Fn6292(m, 16826563, 3)
	a = m.M
	b = m.StepsLeft
	j6 = m.G1
	if j6 == 1 {
		h = e
		i = c
		j = f
		k = aI
		l = y
		n = B
		o = w
		p = z
		q = u
		r = v
		t = d
		s = 14
		goto a
	}
	c6 = j5
	goto fv
fw:
	*(*int32)(unsafe.Add(a, _consts[8])) = c6
	goto fx
a5:
	m.StepsLeft = b - 1
	j9 = Fn6298(m, c7)
	a = m.M
	b = m.StepsLeft
	bG = j9
	goto a6
a7:
	m.StepsLeft = b - 1
	kb = Fn3112(m, c, bG)
	a = m.M
	b = m.StepsLeft
	kc = m.G1
	if kc == 1 {
		h = e
		i = c
		j = f
		k = bG
		l = y
		n = B
		o = w
		p = z
		q = u
		r = v
		t = d
		s = 15
		goto a
	}
	A = kb
	goto a8
a9:
	ke = *(*int32)(unsafe.Add(a, _consts[9]))
	aJ = ke
	goto ba
bb:
	fe = kf
	goto bc
bd:
	kg = m.G1
	if base.B2i32(kg == 0)|base.B2i32(g == 16) != 0 {
		goto fy
	}
	c8 = aJ
fz:
	kj = m.G1
	if kj == 0 {
		goto fA
	}
fB:
	c9 = c8
	goto be
fy:
	m.StepsLeft = b - 1
	kh = Fn6292(m, 16781005, 4)
	a = m.M
	b = m.StepsLeft
	ki = m.G1
	if ki == 1 {
		h = e
		i = c
		j = f
		k = aJ
		l = y
		n = A
		o = w
		p = z
		q = u
		r = v
		t = d
		s = 16
		goto a
	}
	c8 = kh
	goto fz
fA:
	*(*int32)(unsafe.Add(a, _consts[9])) = c8
	goto fB
bf:
	m.StepsLeft = b - 1
	kl = Fn6298(m, c9)
	a = m.M
	b = m.StepsLeft
	bH = kl
	goto bg
bh:
	m.StepsLeft = b - 1
	kn = Fn3112(m, c, bH)
	a = m.M
	b = m.StepsLeft
	ko = m.G1
	if ko == 1 {
		h = e
		i = c
		j = f
		k = bH
		l = y
		n = A
		o = w
		p = z
		q = u
		r = v
		t = d
		s = 17
		goto a
	}
	bI = kn
	goto bi
bj:
	m.StepsLeft = b - 1
	kq = Fn385(m, y, A, bI, f)
	a = m.M
	b = m.StepsLeft
	kr = m.G1
	if kr == 1 {
		h = e
		i = c
		j = f
		k = bI
		l = y
		n = A
		o = w
		p = z
		q = u
		r = v
		t = d
		s = 18
		goto a
	}
	D = kq
	goto bk
bl:
	kt = *(*int32)(unsafe.Add(a, _consts[10]))
	aK = kt
	goto bm
bn:
	ff = ku
	goto bo
bp:
	kv = m.G1
	if base.B2i32(kv == 0)|base.B2i32(g == 19) != 0 {
		goto fC
	}
	da = aK
fD:
	ky = m.G1
	if ky == 0 {
		goto fE
	}
fF:
	db = da
	goto bq
fC:
	m.StepsLeft = b - 1
	kw = Fn6292(m, 16810770, 4)
	a = m.M
	b = m.StepsLeft
	kx = m.G1
	if kx == 1 {
		h = e
		i = c
		j = f
		k = aK
		l = y
		n = A
		o = w
		p = D
		q = u
		r = v
		t = d
		s = 19
		goto a
	}
	da = kw
	goto fD
fE:
	*(*int32)(unsafe.Add(a, _consts[10])) = da
	goto fF
br:
	m.StepsLeft = b - 1
	kA = Fn6298(m, db)
	a = m.M
	b = m.StepsLeft
	bJ = kA
	goto bs
bt:
	m.StepsLeft = b - 1
	kC = Fn3112(m, c, bJ)
	a = m.M
	b = m.StepsLeft
	kD = m.G1
	if kD == 1 {
		h = e
		i = c
		j = f
		k = bJ
		l = y
		n = A
		o = w
		p = D
		q = u
		r = v
		t = d
		s = 20
		goto a
	}
	dc = kC
	goto bu
bv:
	aL = dc
	goto bw
bx:
	fg = kE
	goto by
bz:
	kG = m.G1
	if base.B2i32(kG == 0)|base.B2i32(g == 21) != 0 {
		goto fG
	}
	dg = aL
fH:
	lf = m.G1
	if lf == 0 {
		goto fI
	}
	bO = dg
fJ:
	lh = m.G1
	if base.B2i32(lh == 0)|base.B2i32(g == 22) != 0 {
		goto fK
	}
	fo = bO
fL:
	fp = fo
	goto bA
fG:
	fh = 0
	kH = m.G1
	if kH == 2 {
		goto fM
	}
	bK = 18624668
	bL = 16810770
	fi = fh
fN:
	kP = m.G1
	if kP == 2 {
		goto fO
	}
	fj = fh
fP:
	kW = m.G1
	if kW == 0 {
		goto fQ
	}
	bM = fi
fR:
	kY = m.G1
	if kY == 0 {
		goto fS
	}
	bN = bM
fT:
	k0 = m.G1
	fk = 0
	if base.B2i32(k0 == fk)|base.B2i32(fj == fk) != 0 {
		goto fU
	}
	de = bN
fV:
	k3 = m.G1
	if k3 == 0 {
		goto fW
	}
fX:
	fl = de
fY:
	k4 = m.G1
	if k4 == 0 {
		goto fZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	le = m.G1
	if le == 1 {
		h = e
		i = c
		j = f
		k = aL
		l = y
		n = A
		o = w
		p = D
		q = u
		r = v
		t = d
		s = 21
		goto a
	}
	dg = fm
	goto fH
fM:
	kI = m.G2
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(kI))) = kK - 12
	kL = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(kL)))
	kM = *(*int32)(unsafe.Add(a, uint32(dd)))
	kN = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	kO = *(*int32)(unsafe.Add(a, uint32(dd)+8))
	bK = kM
	bL = kN
	fi = kO
	goto fN
f0:
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k6))) = 0
	k7 = m.G2
	k8 = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = k9 + 4
	la = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(df))) = bK
	*(*int32)(unsafe.Add(a, uint32(df)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(df)+8)) = bN
	lb = m.G2
	lc = m.G2
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = ld + 12
	fm = 0
	goto p
fO:
	kQ = m.G2
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	*(*int32)(unsafe.Add(a, uint32(kQ))) = kS - 4
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	fj = kV
	goto fP
fQ:
	kX = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = kX
	goto fR
fS:
	if bM != 0 {
		fl = bM
		goto fY
	}
	m.StepsLeft = b - 1
	kZ = Fn8202(m, bL)
	a = m.M
	b = m.StepsLeft
	bN = kZ
	goto fT
fU:
	m.StepsLeft = b - 1
	k1 = Fn6292(m, bL, bN)
	a = m.M
	b = m.StepsLeft
	k2 = m.G1
	if k2 == 1 {
		goto f0
	}
	de = k1
	goto fV
fW:
	*(*int32)(unsafe.Add(a, uint32(bK))) = de
	goto fX
fZ:
	fm = fl
	goto p
fI:
	m.StepsLeft = b - 1
	lg = Fn6298(m, dg)
	a = m.M
	b = m.StepsLeft
	bO = lg
	goto fJ
fK:
	fn = 1
	m.StepsLeft = b - 1
	li = Fn3127(m, c, bO, fn)
	a = m.M
	b = m.StepsLeft
	lj = m.G1
	if lj == fn {
		h = e
		i = c
		j = f
		k = bO
		l = y
		n = A
		o = w
		p = D
		q = u
		r = v
		t = d
		s = 22
		goto a
	}
	fo = li
	goto fL
bB:
	ll = *(*int32)(unsafe.Add(a, _consts[11]))
	aM = ll
	goto bC
bD:
	fq = lm
	goto bE
bF:
	ln = m.G1
	if base.B2i32(ln == 0)|base.B2i32(g == 23) != 0 {
		goto f1
	}
	dh = aM
f2:
	lq = m.G1
	if lq == 0 {
		goto f3
	}
f4:
	di = dh
	goto bG
f1:
	m.StepsLeft = b - 1
	lo = Fn6292(m, 16831232, 3)
	a = m.M
	b = m.StepsLeft
	lp = m.G1
	if lp == 1 {
		h = e
		i = c
		j = f
		k = aM
		l = y
		n = A
		o = w
		p = D
		q = u
		r = v
		t = d
		s = 23
		goto a
	}
	dh = lo
	goto f2
f3:
	*(*int32)(unsafe.Add(a, _consts[11])) = dh
	goto f4
bH:
	m.StepsLeft = b - 1
	ls = Fn6298(m, di)
	a = m.M
	b = m.StepsLeft
	bP = ls
	goto bI
bJ:
	m.StepsLeft = b - 1
	lu = Fn3112(m, c, bP)
	a = m.M
	b = m.StepsLeft
	lv = m.G1
	if lv == 1 {
		h = e
		i = c
		j = f
		k = bP
		l = y
		n = A
		o = w
		p = D
		q = u
		r = v
		t = d
		s = 24
		goto a
	}
	dj = lu
	goto bK
bL:
	aN = dj
	goto bM
bN:
	fr = lw
	goto bO
bP:
	ly = m.G1
	if base.B2i32(ly == 0)|base.B2i32(g == 25) != 0 {
		goto f5
	}
	dn = aN
f6:
	ma = m.G1
	if ma == 0 {
		goto f7
	}
	bU = dn
f8:
	mc = m.G1
	if base.B2i32(mc == 0)|base.B2i32(g == 26) != 0 {
		goto f9
	}
	fz = bU
ga:
	fA = fz
	goto bQ
f5:
	fs = 0
	lz = m.G1
	if lz == 2 {
		goto gb
	}
	bQ = 18624676
	bR = 16831232
	ft = fs
gc:
	lH = m.G1
	if lH == 2 {
		goto gd
	}
	fu = fs
ge:
	lO = m.G1
	if lO == 0 {
		goto gf
	}
	bS = ft
gg:
	lQ = m.G1
	if lQ == 0 {
		goto gh
	}
	bT = bS
gi:
	lS = m.G1
	fv = 0
	if base.B2i32(lS == fv)|base.B2i32(fu == fv) != 0 {
		goto gj
	}
	dl = bT
gk:
	lV = m.G1
	if lV == 0 {
		goto gl
	}
gm:
	fw = dl
gn:
	lW = m.G1
	if lW == 0 {
		goto gp
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	l9 = m.G1
	if l9 == 1 {
		h = e
		i = c
		j = f
		k = aN
		l = y
		n = A
		o = w
		p = D
		q = u
		r = v
		t = d
		s = 25
		goto a
	}
	dn = fx
	goto f6
gb:
	lA = m.G2
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = lC - 12
	lD = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(lD)))
	lE = *(*int32)(unsafe.Add(a, uint32(dk)))
	lF = *(*int32)(unsafe.Add(a, uint32(dk)+4))
	lG = *(*int32)(unsafe.Add(a, uint32(dk)+8))
	bQ = lE
	bR = lF
	ft = lG
	goto gc
gq:
	lX = m.G2
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int32)(unsafe.Add(a, uint32(lY))) = 0
	lZ = m.G2
	l3 = m.G2
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(lZ))) = l4 + 4
	l5 = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = bQ
	*(*int32)(unsafe.Add(a, uint32(dm)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(dm)+8)) = bT
	l6 = m.G2
	l7 = m.G2
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = l8 + 12
	fx = 0
	goto q
gd:
	lI = m.G2
	lJ = m.G2
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	*(*int32)(unsafe.Add(a, uint32(lI))) = lK - 4
	lL = m.G2
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	fu = lN
	goto ge
gf:
	lP = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = lP
	goto gg
gh:
	if bS != 0 {
		fw = bS
		goto gn
	}
	m.StepsLeft = b - 1
	lR = Fn8202(m, bR)
	a = m.M
	b = m.StepsLeft
	bT = lR
	goto gi
gj:
	m.StepsLeft = b - 1
	lT = Fn6292(m, bR, bT)
	a = m.M
	b = m.StepsLeft
	lU = m.G1
	if lU == 1 {
		goto gq
	}
	dl = lT
	goto gk
gl:
	*(*int32)(unsafe.Add(a, uint32(bQ))) = dl
	goto gm
gp:
	fx = fw
	goto q
f7:
	m.StepsLeft = b - 1
	mb = Fn6298(m, dn)
	a = m.M
	b = m.StepsLeft
	bU = mb
	goto f8
f9:
	fy = 1
	m.StepsLeft = b - 1
	md = Fn3127(m, c, bU, fy)
	a = m.M
	b = m.StepsLeft
	me = m.G1
	if me == fy {
		h = e
		i = c
		j = f
		k = bU
		l = y
		n = A
		o = w
		p = D
		q = u
		r = v
		t = d
		s = 26
		goto a
	}
	fz = md
	goto ga
bR:
	mg = *(*int32)(unsafe.Add(a, _consts[12]))
	aO = mg
	goto bS
bT:
	fB = mh
	goto bU
bV:
	mi = m.G1
	if base.B2i32(mi == 0)|base.B2i32(g == 27) != 0 {
		goto gr
	}
	do = aO
gs:
	ml = m.G1
	if ml == 0 {
		goto gt
	}
gu:
	dp = do
	goto bW
gr:
	m.StepsLeft = b - 1
	mj = Fn6292(m, 16886035, 3)
	a = m.M
	b = m.StepsLeft
	mk = m.G1
	if mk == 1 {
		h = e
		i = c
		j = f
		k = aO
		l = y
		n = A
		o = w
		p = D
		q = u
		r = v
		t = d
		s = 27
		goto a
	}
	do = mj
	goto gs
gt:
	*(*int32)(unsafe.Add(a, _consts[12])) = do
	goto gu
bX:
	m.StepsLeft = b - 1
	mn = Fn6298(m, dp)
	a = m.M
	b = m.StepsLeft
	bV = mn
	goto bY
bZ:
	m.StepsLeft = b - 1
	mp = Fn3112(m, c, bV)
	a = m.M
	b = m.StepsLeft
	mq = m.G1
	if mq == 1 {
		h = e
		i = c
		j = f
		k = bV
		l = y
		n = A
		o = w
		p = D
		q = u
		r = v
		t = d
		s = 28
		goto a
	}
	dq = mp
	goto b0
b1:
	aP = dq
	goto b2
b3:
	fC = mr
	goto b4
b5:
	mt = m.G1
	if base.B2i32(mt == 0)|base.B2i32(g == 29) != 0 {
		goto gv
	}
	du = aP
gw:
	m2 = m.G1
	if m2 == 0 {
		goto gx
	}
	b0 = du
gy:
	m4 = m.G1
	if base.B2i32(m4 == 0)|base.B2i32(g == 30) != 0 {
		goto gz
	}
	dv = b0
gA:
	m7 = m.G1
	if m7 == 0 {
		aT = dv
		ad = y
		N = A
		x = D
		goto h
	}
	dw = dv
	goto b6
gv:
	fD = 0
	mu = m.G1
	if mu == 2 {
		goto gB
	}
	bW = 18624684
	bX = 16886035
	fE = fD
gC:
	mC = m.G1
	if mC == 2 {
		goto gD
	}
	fF = fD
gE:
	mJ = m.G1
	if mJ == 0 {
		goto gF
	}
	bY = fE
gG:
	mL = m.G1
	if mL == 0 {
		goto gH
	}
	bZ = bY
gI:
	mN = m.G1
	fG = 0
	if base.B2i32(mN == fG)|base.B2i32(fF == fG) != 0 {
		goto gJ
	}
	ds = bZ
gK:
	mQ = m.G1
	if mQ == 0 {
		goto gL
	}
gM:
	fH = ds
gN:
	mR = m.G1
	if mR == 0 {
		goto gO
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m1 = m.G1
	if m1 == 1 {
		h = e
		i = c
		j = f
		k = aP
		l = y
		n = A
		o = w
		p = D
		q = u
		r = v
		t = d
		s = 29
		goto a
	}
	du = fI
	goto gw
gB:
	mv = m.G2
	mw = m.G2
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	*(*int32)(unsafe.Add(a, uint32(mv))) = mx - 12
	my = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(my)))
	mz = *(*int32)(unsafe.Add(a, uint32(dr)))
	mA = *(*int32)(unsafe.Add(a, uint32(dr)+4))
	mB = *(*int32)(unsafe.Add(a, uint32(dr)+8))
	bW = mz
	bX = mA
	fE = mB
	goto gC
gP:
	mS = m.G2
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = 0
	mU = m.G2
	mV = m.G2
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	*(*int32)(unsafe.Add(a, uint32(mU))) = mW + 4
	mX = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(mX)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = bW
	*(*int32)(unsafe.Add(a, uint32(dt)+4)) = bX
	*(*int32)(unsafe.Add(a, uint32(dt)+8)) = bZ
	mY = m.G2
	mZ = m.G2
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	*(*int32)(unsafe.Add(a, uint32(mY))) = m0 + 12
	fI = 0
	goto r
gD:
	mD = m.G2
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mD))) = mF - 4
	mG = m.G2
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	fF = mI
	goto gE
gF:
	mK = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = mK
	goto gG
gH:
	if bY != 0 {
		fH = bY
		goto gN
	}
	m.StepsLeft = b - 1
	mM = Fn8202(m, bX)
	a = m.M
	b = m.StepsLeft
	bZ = mM
	goto gI
gJ:
	m.StepsLeft = b - 1
	mO = Fn6292(m, bX, bZ)
	a = m.M
	b = m.StepsLeft
	mP = m.G1
	if mP == 1 {
		goto gP
	}
	ds = mO
	goto gK
gL:
	*(*int32)(unsafe.Add(a, uint32(bW))) = ds
	goto gM
gO:
	fI = fH
	goto r
gx:
	m.StepsLeft = b - 1
	m3 = Fn6298(m, du)
	a = m.M
	b = m.StepsLeft
	b0 = m3
	goto gy
gz:
	fJ = 1
	m.StepsLeft = b - 1
	m5 = Fn3127(m, c, b0, fJ)
	a = m.M
	b = m.StepsLeft
	m6 = m.G1
	if m6 == fJ {
		h = e
		i = c
		j = f
		k = b0
		l = y
		n = A
		o = w
		p = D
		q = u
		r = v
		t = d
		s = 30
		goto a
	}
	dv = m5
	goto gA
b7:
	fK = 0
	m9 = m.G1
	if m9 == 2 {
		goto gQ
	}
	b1 = 18624688
	b2 = 16886035
	fL = fK
gR:
	nh = m.G1
	if nh == 2 {
		goto gS
	}
	fM = fK
gT:
	no = m.G1
	if no == 0 {
		goto gU
	}
	b3 = fL
gV:
	nq = m.G1
	if nq == 0 {
		goto gW
	}
	b4 = b3
gX:
	ns = m.G1
	fN = 0
	if base.B2i32(ns == fN)|base.B2i32(fM == fN) != 0 {
		goto gY
	}
	dy = b4
gZ:
	nv = m.G1
	if nv == 0 {
		goto g0
	}
g1:
	fO = dy
g2:
	nw = m.G1
	if nw == 0 {
		goto g3
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	nG = m.G1
	if nG == 1 {
		h = e
		i = c
		j = f
		k = dw
		l = y
		n = A
		o = w
		p = D
		q = u
		r = v
		t = d
		s = 31
		goto a
	}
	dA = fP
	goto b8
gQ:
	na = m.G2
	nb = m.G2
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	*(*int32)(unsafe.Add(a, uint32(na))) = nc - 12
	nd = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(nd)))
	ne = *(*int32)(unsafe.Add(a, uint32(dx)))
	nf = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	ng = *(*int32)(unsafe.Add(a, uint32(dx)+8))
	b1 = ne
	b2 = nf
	fL = ng
	goto gR
g4:
	nx = m.G2
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	*(*int32)(unsafe.Add(a, uint32(ny))) = 0
	nz = m.G2
	nA = m.G2
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	*(*int32)(unsafe.Add(a, uint32(nz))) = nB + 4
	nC = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(nC)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = b1
	*(*int32)(unsafe.Add(a, uint32(dz)+4)) = b2
	*(*int32)(unsafe.Add(a, uint32(dz)+8)) = b4
	nD = m.G2
	nE = m.G2
	nF = *(*int32)(unsafe.Add(a, uint32(nE)))
	*(*int32)(unsafe.Add(a, uint32(nD))) = nF + 12
	fP = 0
	goto s
gS:
	ni = m.G2
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(ni))) = nk - 4
	nl = m.G2
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	fM = nn
	goto gT
gU:
	np = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = np
	goto gV
gW:
	if b3 != 0 {
		fO = b3
		goto g2
	}
	m.StepsLeft = b - 1
	nr = Fn8202(m, b2)
	a = m.M
	b = m.StepsLeft
	b4 = nr
	goto gX
gY:
	m.StepsLeft = b - 1
	nt = Fn6292(m, b2, b4)
	a = m.M
	b = m.StepsLeft
	nu = m.G1
	if nu == 1 {
		goto g4
	}
	dy = nt
	goto gZ
g0:
	*(*int32)(unsafe.Add(a, uint32(b1))) = dy
	goto g1
g3:
	fP = fO
	goto s
b9:
	m.StepsLeft = b - 1
	nI = Fn6298(m, dA)
	a = m.M
	b = m.StepsLeft
	b5 = nI
	goto ca
cb:
	m.StepsLeft = b - 1
	nK = Fn3112(m, c, b5)
	a = m.M
	b = m.StepsLeft
	nL = m.G1
	if nL == 1 {
		h = e
		i = c
		j = f
		k = b5
		l = y
		n = A
		o = w
		p = D
		q = u
		r = v
		t = d
		s = 32
		goto a
	}
	b6 = nK
	goto cc
cd:
	dB = 0
	nN = m.G1
	if nN == 2 {
		goto g5
	}
	aQ = b6
	aR = 121
	fQ = dB
g6:
	nV = m.G1
	if nV == 2 {
		goto g7
	}
	fR = dB
g8:
	n2 = m.G1
	if n2 == 0 {
		goto g9
	}
	aS = fQ
	fT = dB
ha:
	n4 = m.G1
	if n4 == 0 {
		goto hb
	}
	b7 = aR
hc:
	n6 = m.G1
	fV = 0
	if base.B2i32(n6 == fV)|base.B2i32(fR == fV) != 0 {
		goto hd
	}
	fX = b7
he:
	fY = fX
hf:
	n9 = m.G1
	if n9 == 0 {
		goto hg
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	oj = m.G1
	if oj == 1 {
		h = e
		i = c
		j = f
		k = b6
		l = y
		n = A
		o = w
		p = D
		q = u
		r = v
		t = d
		s = 33
		goto a
	}
	b8 = fZ
	goto ce
g5:
	nO = m.G2
	nP = m.G2
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	*(*int32)(unsafe.Add(a, uint32(nO))) = nQ - 12
	nR = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(nR)))
	nS = *(*int32)(unsafe.Add(a, uint32(dC)))
	nT = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	nU = *(*int32)(unsafe.Add(a, uint32(dC)+8))
	aQ = nS
	aR = nT
	fQ = nU
	goto g6
hh:
	oa = m.G2
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	*(*int32)(unsafe.Add(a, uint32(ob))) = 0
	oc = m.G2
	od = m.G2
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	*(*int32)(unsafe.Add(a, uint32(oc))) = oe + 4
	of = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(of)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = aQ
	*(*int32)(unsafe.Add(a, uint32(dD)+4)) = b7
	*(*int32)(unsafe.Add(a, uint32(dD)+8)) = aS
	og = m.G2
	oh = m.G2
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	*(*int32)(unsafe.Add(a, uint32(og))) = oi + 12
	fZ = 0
	goto t
g7:
	nW = m.G2
	nX = m.G2
	nY = *(*int32)(unsafe.Add(a, uint32(nX)))
	*(*int32)(unsafe.Add(a, uint32(nW))) = nY - 4
	nZ = m.G2
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	fR = n1
	goto g8
g9:
	n3 = m.G0
	fS = n3 - 16
	m.G0 = fS
	aS = fS
	fT = base.B2i32(aQ&aR&1 == 0)
	goto ha
hb:
	if uint32(aQ^aR) < 2 {
		goto hi
	}
	fU = 0
hj:
	if fT == 0 {
		fY = fU
		goto hf
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = aR
	n5 = *(*int32)(unsafe.Add(a, _consts[13]))
	b7 = n5
	goto hc
hi:
	fU = 6
	goto hj
hd:
	fW = 1
	m.StepsLeft = b - 1
	n7 = Fn6978(m, aQ, b7, fW, aS)
	a = m.M
	b = m.StepsLeft
	n8 = m.G1
	if n8 == fW {
		goto hh
	}
	fX = n7
	goto he
hg:
	m.G0 = aS + 16
	fZ = fY
	goto t
cf:
	f0 = base.B2i32(b8 == 0)
	if b8 == 0 {
		aT = f0
		ad = y
		N = A
		x = D
		goto h
	}
	dE = f0
	goto cg
ch:
	f1 = 0
	om = m.G1
	if om == 2 {
		goto hk
	}
	b9 = 18624692
	ca = 16886035
	f2 = f1
hl:
	ou = m.G1
	if ou == 2 {
		goto hm
	}
	f3 = f1
hn:
	oB = m.G1
	if oB == 0 {
		goto ho
	}
	cb = f2
hp:
	oD = m.G1
	if oD == 0 {
		goto hq
	}
	cc = cb
hr:
	oF = m.G1
	f4 = 0
	if base.B2i32(oF == f4)|base.B2i32(f3 == f4) != 0 {
		goto hs
	}
	dG = cc
ht:
	oI = m.G1
	if oI == 0 {
		goto hu
	}
hv:
	f5 = dG
hw:
	oJ = m.G1
	if oJ == 0 {
		goto hx
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	oT = m.G1
	if oT == 1 {
		h = e
		i = c
		j = f
		k = dE
		l = y
		n = A
		o = w
		p = D
		q = u
		r = v
		t = d
		s = 34
		goto a
	}
	dI = f6
	goto ci
hk:
	on = m.G2
	oo = m.G2
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	*(*int32)(unsafe.Add(a, uint32(on))) = op - 12
	oq = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(oq)))
	or = *(*int32)(unsafe.Add(a, uint32(dF)))
	os = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	ot = *(*int32)(unsafe.Add(a, uint32(dF)+8))
	b9 = or
	ca = os
	f2 = ot
	goto hl
hy:
	oK = m.G2
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	*(*int32)(unsafe.Add(a, uint32(oL))) = 0
	oM = m.G2
	oN = m.G2
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	*(*int32)(unsafe.Add(a, uint32(oM))) = oO + 4
	oP = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(oP)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = b9
	*(*int32)(unsafe.Add(a, uint32(dH)+4)) = ca
	*(*int32)(unsafe.Add(a, uint32(dH)+8)) = cc
	oQ = m.G2
	oR = m.G2
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	*(*int32)(unsafe.Add(a, uint32(oQ))) = oS + 12
	f6 = 0
	goto u
hm:
	ov = m.G2
	ow = m.G2
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	*(*int32)(unsafe.Add(a, uint32(ov))) = ox - 4
	oy = m.G2
	oz = *(*int32)(unsafe.Add(a, uint32(oy)))
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	f3 = oA
	goto hn
ho:
	oC = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = oC
	goto hp
hq:
	if cb != 0 {
		f5 = cb
		goto hw
	}
	m.StepsLeft = b - 1
	oE = Fn8202(m, ca)
	a = m.M
	b = m.StepsLeft
	cc = oE
	goto hr
hs:
	m.StepsLeft = b - 1
	oG = Fn6292(m, ca, cc)
	a = m.M
	b = m.StepsLeft
	oH = m.G1
	if oH == 1 {
		goto hy
	}
	dG = oG
	goto ht
hu:
	*(*int32)(unsafe.Add(a, uint32(b9))) = dG
	goto hv
hx:
	f6 = f5
	goto u
cj:
	m.StepsLeft = b - 1
	oV = Fn6298(m, dI)
	a = m.M
	b = m.StepsLeft
	cd = oV
	goto ck
cl:
	m.StepsLeft = b - 1
	oX = Fn3127(m, c, cd, 119)
	a = m.M
	b = m.StepsLeft
	oY = m.G1
	if oY == 1 {
		h = e
		i = c
		j = f
		k = cd
		l = y
		n = A
		o = w
		p = D
		q = u
		r = v
		t = d
		s = 35
		goto a
	}
	dJ = oX
	goto cm
cn:
	m.StepsLeft = b - 1
	o1 = Fn386(m, c)
	a = m.M
	b = m.StepsLeft
	o2 = m.G1
	if o2 == 1 {
		h = e
		i = c
		j = f
		k = ac
		l = R
		n = S
		o = w
		p = T
		q = u
		r = v
		t = d
		s = 36
		goto a
	}
	ce = o1
	goto co
cp:
	m.StepsLeft = b - 1
	o4 = Fn387(m, e, ce)
	a = m.M
	b = m.StepsLeft
	o5 = m.G1
	if o5 == 1 {
		h = e
		i = c
		j = f
		k = ce
		l = R
		n = S
		o = w
		p = T
		q = u
		r = v
		t = d
		s = 37
		goto a
	}
	cf = o4
	goto cq
cr:
	m.StepsLeft = b - 1
	o7 = Fn388(m, cf, f)
	a = m.M
	b = m.StepsLeft
	o8 = m.G1
	if o8 == 1 {
		h = e
		i = c
		j = f
		k = cf
		l = R
		n = S
		o = w
		p = T
		q = u
		r = v
		t = d
		s = 38
		goto a
	}
	f7 = o7
	goto cs
ct:
	if x == 2 {
		gJ = e
		em = c
		en = aT
		eo = ad
		ep = N
		eq = w
		er = x
		es = u
		et = v
		eF = d
		goto d4
	}
	pa = *(*int32)(unsafe.Add(a, _consts[14]))
	aU = pa
	goto cu
cv:
	f8 = pb
	goto cw
cx:
	pc = m.G1
	if base.B2i32(pc == 0)|base.B2i32(g == 39) != 0 {
		goto hz
	}
	dK = aU
hA:
	pf = m.G1
	if pf == 0 {
		goto hB
	}
hC:
	dL = dK
	goto cy
hz:
	m.StepsLeft = b - 1
	pd = Fn6292(m, 16810770, 4)
	a = m.M
	b = m.StepsLeft
	pe = m.G1
	if pe == 1 {
		h = e
		i = c
		j = f
		k = aU
		l = ad
		n = N
		o = w
		p = x
		q = u
		r = v
		t = d
		s = 39
		goto a
	}
	dK = pd
	goto hA
hB:
	*(*int32)(unsafe.Add(a, _consts[14])) = dK
	goto hC
cz:
	m.StepsLeft = b - 1
	ph = Fn6298(m, dL)
	a = m.M
	b = m.StepsLeft
	cg = ph
	goto cA
cB:
	m.StepsLeft = b - 1
	pj = Fn3112(m, c, cg)
	a = m.M
	b = m.StepsLeft
	pk = m.G1
	if pk == 1 {
		h = e
		i = c
		j = f
		k = cg
		l = ad
		n = N
		o = w
		p = x
		q = u
		r = v
		t = d
		s = 40
		goto a
	}
	al = pj
	goto cC
cD:
	ch = ad
	goto cE
cG:
	m.StepsLeft = b - 1
	po = Fn4254(m, al)
	a = m.M
	b = m.StepsLeft
	pp = m.G1
	if pp == 1 {
		h = e
		i = c
		j = f
		k = al
		l = ch
		n = N
		o = w
		p = x
		q = u
		r = v
		t = d
		s = 41
		goto a
	}
	ga = po
	goto cH
cI:
	pr = *(*int32)(unsafe.Add(a, _consts[15]))
	aV = pr
	goto cJ
cK:
	gb = ps
	goto cL
cM:
	pt = m.G1
	if base.B2i32(pt == 0)|base.B2i32(g == 42) != 0 {
		goto hD
	}
	dM = aV
hE:
	pw = m.G1
	if pw == 0 {
		goto hF
	}
hG:
	dN = dM
	goto cN
hD:
	m.StepsLeft = b - 1
	pu = Fn6292(m, 16831232, 3)
	a = m.M
	b = m.StepsLeft
	pv = m.G1
	if pv == 1 {
		h = e
		i = c
		j = f
		k = F
		l = aV
		n = N
		o = w
		p = x
		q = u
		r = v
		t = d
		s = 42
		goto a
	}
	dM = pu
	goto hE
hF:
	*(*int32)(unsafe.Add(a, _consts[15])) = dM
	goto hG
cO:
	m.StepsLeft = b - 1
	py = Fn6298(m, dN)
	a = m.M
	b = m.StepsLeft
	ci = py
	goto cP
cQ:
	m.StepsLeft = b - 1
	pA = Fn3112(m, c, ci)
	a = m.M
	b = m.StepsLeft
	pB = m.G1
	if pB == 1 {
		h = e
		i = c
		j = f
		k = F
		l = ci
		n = N
		o = w
		p = x
		q = u
		r = v
		t = d
		s = 43
		goto a
	}
	am = pA
	goto cR
cS:
	cj = N
	goto cT
cV:
	m.StepsLeft = b - 1
	pF = Fn4254(m, am)
	a = m.M
	b = m.StepsLeft
	pG = m.G1
	if pG == 1 {
		h = e
		i = c
		j = f
		k = F
		l = am
		n = cj
		o = w
		p = x
		q = u
		r = v
		t = d
		s = 44
		goto a
	}
	gd = pF
	goto cW
cX:
	pI = *(*int32)(unsafe.Add(a, _consts[16]))
	aW = pI
	goto cY
cZ:
	ge = pJ
	goto c0
c1:
	pK = m.G1
	if base.B2i32(pK == 0)|base.B2i32(g == 45) != 0 {
		goto hH
	}
	dO = aW
hI:
	pN = m.G1
	if pN == 0 {
		goto hJ
	}
hK:
	dP = dO
	goto c2
hH:
	m.StepsLeft = b - 1
	pL = Fn6292(m, 16886035, 3)
	a = m.M
	b = m.StepsLeft
	pM = m.G1
	if pM == 1 {
		h = e
		i = c
		j = f
		k = F
		l = U
		n = aW
		o = w
		p = x
		q = u
		r = v
		t = d
		s = 45
		goto a
	}
	dO = pL
	goto hI
hJ:
	*(*int32)(unsafe.Add(a, _consts[16])) = dO
	goto hK
c3:
	m.StepsLeft = b - 1
	pP = Fn6298(m, dP)
	a = m.M
	b = m.StepsLeft
	ck = pP
	goto c4
c5:
	m.StepsLeft = b - 1
	pR = Fn3112(m, c, ck)
	a = m.M
	b = m.StepsLeft
	pS = m.G1
	if pS == 1 {
		h = e
		i = c
		j = f
		k = F
		l = U
		n = ck
		o = w
		p = x
		q = u
		r = v
		t = d
		s = 46
		goto a
	}
	an = pR
	goto c6
c7:
	ao = w
	goto c8
da:
	m.StepsLeft = b - 1
	pW = Fn4254(m, an)
	a = m.M
	b = m.StepsLeft
	pX = m.G1
	if pX == 1 {
		h = e
		i = c
		j = f
		k = F
		l = U
		n = an
		o = ao
		p = x
		q = u
		r = v
		t = d
		s = 47
		goto a
	}
	gg = pW
	goto db
dc:
	if F < 0 {
		goto hL
	}
	X = F
hM:
	if 24 < uint32(X) {
		bd = e
		be = c
		bf = F
		bg = U
		bh = W
		bi = ao
		bj = x
		bk = u
		bl = X
		bo = d
		goto g
	}
	if U < 0 {
		goto hN
	}
	ae = U
hO:
	if 59 < uint32(ae) {
		bd = e
		be = c
		bf = F
		bg = ae
		bh = W
		bi = ao
		bj = x
		bk = u
		bl = X
		bo = d
		goto g
	}
	dQ = base.B2i32(W < 0)
	if W < 0 {
		goto hP
	}
	ap = W
hQ:
	if 59 < uint32(ap) {
		bd = e
		be = c
		bf = F
		bg = ae
		bh = ap
		bi = dQ
		bj = x
		bk = u
		bl = X
		bo = d
		goto g
	}
	if ae|ap != 0 {
		goto hR
	}
	gh = 0
hS:
	if gh != 0 {
		bd = e
		be = c
		bf = F
		bg = ae
		bh = ap
		bi = dQ
		bj = x
		bk = u
		bl = X
		bo = d
		goto g
	}
	pZ = *(*int32)(unsafe.Add(a, _consts[17]))
	aX = pZ
	K = ae
	L = ap
	cl = dQ
	H = X
	goto dd
hL:
	X = F + 24
	goto hM
hN:
	ae = U + 60
	goto hO
hP:
	ap = W + 60
	goto hQ
hR:
	gh = base.B2i32(X == 24)
	goto hS
de:
	gi = p0
	goto df
dg:
	p1 = m.G1
	if base.B2i32(p1 == 0)|base.B2i32(g == 48) != 0 {
		goto hT
	}
	dR = aX
hU:
	p4 = m.G1
	if p4 == 0 {
		goto hV
	}
hW:
	dS = dR
	goto dh
hT:
	m.StepsLeft = b - 1
	p2 = Fn6292(m, 16828187, 12)
	a = m.M
	b = m.StepsLeft
	p3 = m.G1
	if p3 == 1 {
		h = e
		i = c
		j = f
		k = aX
		l = K
		n = L
		o = cl
		p = x
		q = u
		r = H
		t = d
		s = 48
		goto a
	}
	dR = p2
	goto hU
hV:
	*(*int32)(unsafe.Add(a, _consts[17])) = dR
	goto hW
di:
	m.StepsLeft = b - 1
	p6 = Fn6298(m, dS)
	a = m.M
	b = m.StepsLeft
	cm = p6
	aY = 1
	goto dj
dk:
	m.StepsLeft = b - 1
	p8 = Fn3112(m, c, cm)
	a = m.M
	b = m.StepsLeft
	p9 = m.G1
	if p9 == 1 {
		h = e
		i = c
		j = f
		k = cm
		l = K
		n = L
		o = cl
		p = x
		q = aY
		r = H
		t = d
		s = 49
		goto a
	}
	aZ = p8
	goto dl
dm:
	cn = cl
	goto dn
do:
	if cn != 0 {
		O = aY
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = 2000000001
	goto dp
dq:
	gj = 1
	m.StepsLeft = b - 1
	qd = Fn6978(m, aZ, 42, gj, Q)
	a = m.M
	b = m.StepsLeft
	qe = m.G1
	if qe == gj {
		h = e
		i = c
		j = f
		k = aZ
		l = K
		n = L
		o = cn
		p = x
		q = aY
		r = H
		t = d
		s = 50
		goto a
	}
	gk = qd
	goto dr
dt:
	qg = *(*int32)(unsafe.Add(a, _consts[18]))
	a0 = 0
	a1 = qg
	goto du
dv:
	gl = qh
	goto dw
dx:
	qi = m.G1
	if base.B2i32(qi == 0)|base.B2i32(g == 51) != 0 {
		goto hX
	}
	dT = a1
hY:
	ql = m.G1
	if ql == 0 {
		goto hZ
	}
h0:
	dU = dT
	goto dy
hX:
	m.StepsLeft = b - 1
	qj = Fn6292(m, 16792921, 6)
	a = m.M
	b = m.StepsLeft
	qk = m.G1
	if qk == 1 {
		h = e
		i = c
		j = f
		k = a0
		l = K
		n = L
		o = a1
		p = x
		q = O
		r = H
		t = d
		s = 51
		goto a
	}
	dT = qj
	goto hY
hZ:
	*(*int32)(unsafe.Add(a, _consts[18])) = dT
	goto h0
dz:
	m.StepsLeft = b - 1
	qn = Fn6298(m, dU)
	a = m.M
	b = m.StepsLeft
	co = qn
	goto dA
dB:
	m.StepsLeft = b - 1
	qp = Fn3112(m, c, co)
	a = m.M
	b = m.StepsLeft
	qq = m.G1
	if qq == 1 {
		h = e
		i = c
		j = f
		k = a0
		l = K
		n = L
		o = co
		p = x
		q = O
		r = H
		t = d
		s = 52
		goto a
	}
	Y = qp
	goto dC
dD:
	a2 = co
	goto dE
dF:
	if a2 != 0 {
		d8 = Y
		aa = a0
		goto l
	}
	cp = base.B2i32(Y&1 == 0)
	goto dG
dH:
	qu = m.G1
	if base.B2i32(qu == 0)|base.B2i32(g == 53) != 0 {
		goto h1
	}
	gm = cp
h2:
	a3 = gm
	goto dI
h1:
	m.StepsLeft = b - 1
	qv = Fn4254(m, Y)
	a = m.M
	b = m.StepsLeft
	qw = m.G1
	if qw == 1 {
		h = e
		i = Y
		j = f
		k = cp
		l = K
		n = L
		o = a2
		p = x
		q = O
		r = H
		t = d
		s = 53
		goto a
	}
	gm = qv
	goto h2
dJ:
	gn = base.B2i32(4294794494 < uint32(a3-86401))
	if 4294794494 < uint32(a3-86401) {
		d8 = gn
		aa = a3
		goto l
	}
	dV = gn
	dW = 0
	goto dK
dL:
	a4 = 0
	qz = m.G1
	if qz == 2 {
		goto h3
	}
	a6 = 16878877
	aq = a4
	gp = a4
	gq = a4
	dX = a4
h4:
	qJ = m.G1
	if qJ == 2 {
		goto h5
	}
	cq = a4
h6:
	qQ = m.G1
	if qQ == 0 {
		goto h7
	}
	dY = gp
	Z = gq
h8:
	qU = m.G1
	if qU == 0 {
		goto h9
	}
	cr = dY
ia:
	qV = m.G1
	gs = 0
	if base.B2i32(qV == gs)|base.B2i32(cq == gs) != 0 {
		goto ib
	}
	cs = cr
ic:
	qY = m.G1
	if qY == 0 {
		goto id
	}
	ct = dX
ie:
	q0 = m.G1
	if base.B2i32(q0 == 0)|base.B2i32(cq == 1) != 0 {
		goto ig
	}
	dZ = aq
ih:
	q3 = m.G1
	if q3 == 0 {
		goto ii
	}
	d0 = a6
	d1 = dZ
	d2 = cs
ij:
	q6 = m.G1
	if base.B2i32(q6 == 0)|base.B2i32(cq == 2) != 0 {
		goto ik
	}
v:
	q9 = m.G1
	if q9 == 0 {
		goto il
	}
w:
	rj = m.G1
	if rj == 1 {
		h = e
		i = dV
		j = f
		k = dW
		l = K
		n = L
		o = a2
		p = x
		q = O
		r = H
		t = d
		s = 54
		goto a
	}
	goto dM
h3:
	qA = m.G2
	qB = m.G2
	qC = *(*int32)(unsafe.Add(a, uint32(qB)))
	*(*int32)(unsafe.Add(a, uint32(qA))) = qC - 20
	qD = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(qD)))
	qE = *(*int32)(unsafe.Add(a, uint32(a5)))
	qF = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	qG = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	qH = *(*int32)(unsafe.Add(a, uint32(a5)+16))
	qI = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	a6 = qE
	aq = qI
	gp = qF
	gq = qG
	dX = qH
	goto h4
j:
	ra = m.G2
	rb = *(*int32)(unsafe.Add(a, uint32(ra)))
	*(*int32)(unsafe.Add(a, uint32(rb))) = d7
	rc = m.G2
	rd = m.G2
	re = *(*int32)(unsafe.Add(a, uint32(rd)))
	*(*int32)(unsafe.Add(a, uint32(rc))) = re + 4
	rf = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(rf)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = d3
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = d4
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = d5
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(a7)+16)) = d6
	rg = m.G2
	rh = m.G2
	ri = *(*int32)(unsafe.Add(a, uint32(rh)))
	*(*int32)(unsafe.Add(a, uint32(rg))) = ri + 20
	goto w
h5:
	qK = m.G2
	qL = m.G2
	qM = *(*int32)(unsafe.Add(a, uint32(qL)))
	*(*int32)(unsafe.Add(a, uint32(qK))) = qM - 4
	qN = m.G2
	qO = *(*int32)(unsafe.Add(a, uint32(qN)))
	qP = *(*int32)(unsafe.Add(a, uint32(qO)))
	cq = qP
	goto h6
h7:
	qR = m.G0
	gr = qR - 16
	m.G0 = gr
	m.StepsLeft = b - 1
	qS = Fn7081(m)
	a = m.M
	b = m.StepsLeft
	qT = *(*int32)(unsafe.Add(a, uint32(qS)))
	dY = base.B2i32(qT&-3 == 0)
	Z = gr
	goto h8
h9:
	if dY != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = aq
	cr = Z + 8
	goto ia
ib:
	m.StepsLeft = b - 1
	qW = Fn7181(m, cr)
	a = m.M
	b = m.StepsLeft
	qX = m.G1
	if qX == 1 {
		d3 = a6
		d4 = aq
		d5 = cr
		d6 = dX
		d7 = 0
		goto j
	}
	cs = qW
	goto ic
id:
	qZ = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	ct = qZ
	goto ie
ig:
	m.StepsLeft = b - 1
	q1 = Fn2352(m, 0, cs, ct, a6, aq)
	a = m.M
	b = m.StepsLeft
	gt = 1
	q2 = m.G1
	if q2 == gt {
		d3 = a6
		d4 = aq
		d5 = cs
		d6 = ct
		d7 = gt
		goto j
	}
	dZ = q1
	goto ih
ii:
	q4 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = dZ
	q5 = *(*int32)(unsafe.Add(a, _consts[1]))
	d0 = q4
	d1 = q5
	d2 = Z + 12
	goto ij
ik:
	gu = 1
	m.StepsLeft = b - 1
	q7 = Fn7065(m, d0, d1, gu, d2)
	a = m.M
	b = m.StepsLeft
	q8 = m.G1
	if q8 == gu {
		d3 = d0
		d4 = d1
		d5 = d2
		d6 = ct
		d7 = 2
		goto j
	}
	goto v
il:
	m.G0 = Z + 16
	goto w
dN:
	cu = Q + 12
	cv = Q + 8
	goto dO
dP:
	m.StepsLeft = b - 1
	Fn348(m, x, cu, cv)
	a = m.M
	b = m.StepsLeft
	rm = m.G1
	if rm == 1 {
		h = e
		i = cu
		j = f
		k = aa
		l = K
		n = L
		o = cv
		p = x
		q = O
		r = H
		t = d
		s = 55
		goto a
	}
	goto dQ
dR:
	ro = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	rp = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	af = L + (K*60 + H*3600) - aa
	gv = base.B2i32(86399 < uint32(af))
	if af < 0 {
		goto im
	}
	gw = gv
in:
	gx = 86400
	if 86399 < uint32(af) {
		goto io
	}
	gy = af
ip:
	if af < 0 {
		goto iq
	}
	gz = gy
ir:
	a8 = gz
	cw = gv
	a9 = rp + gw
	ba = ro
	goto dS
im:
	gw = -1
	goto in
io:
	gy = af - gx
	goto ip
iq:
	gz = af + gx
	goto ir
dT:
	gA = 0
	rr = m.G1
	if rr == 2 {
		goto is
	}
	G = f
	gB = gA
	ah = float64(0)
it:
	ry = m.G1
	if ry == 2 {
		goto iu
	}
	ar = gA
iv:
	rF = m.G1
	if rF != 0 {
		goto iw
	}
	ea = base.B2i32(G == 0)
ix:
	rG = m.G1
	if rG == 0 {
		goto iy
	}
	eb = ea
iz:
	rI = m.G1
	gE = 0
	if base.B2i32(rI == gE)|base.B2i32(ar == gE) != 0 {
		goto iA
	}
iB:
	rK = m.G1
	if rK == 0 {
		goto iC
	}
	gF = eb
iD:
	rL = m.G1
	if rL == 0 {
		goto iE
	}
	as = gF
iF:
	rN = m.G1
	if rN == 0 {
		goto iG
	}
iH:
	rO = m.G1
	if base.B2i32(rO == 0)|base.B2i32(ar == 1) != 0 {
		goto iI
	}
	eA = ah
iJ:
	rQ = m.G1
	if rQ == 0 {
		goto iK
	}
	eB = eA
iL:
	rR = m.G1
	if base.B2i32(rR == 0)|base.B2i32(ar == 2) != 0 {
		goto iM
	}
	eC = eB
iN:
	rT = m.G1
	if rT == 0 {
		goto iO
	}
	eD = eC
iP:
	rU = m.G1
	if base.B2i32(rU == 0)|base.B2i32(ar == 3) != 0 {
		goto iQ
	}
iR:
	rW = m.G1
	if rW == 0 {
		goto iS
	}
	gL = eD
iT:
	rX = m.G1
	if base.B2i32(rX == 0)|base.B2i32(ar == 4) != 0 {
		goto iU
	}
	gI = G
iV:
	r0 = m.G1
	if r0 == 0 {
		goto iW
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	sa = m.G1
	if sa == 1 {
		h = e
		i = a8
		j = f
		k = aa
		l = cw
		n = a9
		o = ba
		p = x
		q = O
		r = H
		t = d
		s = 56
		goto a
	}
	cz = av
	goto dU
is:
	rs = m.G2
	rt = m.G2
	ru = *(*int32)(unsafe.Add(a, uint32(rt)))
	*(*int32)(unsafe.Add(a, uint32(rs))) = ru - 16
	rv = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(rv)))
	rw = *(*int32)(unsafe.Add(a, uint32(d9)))
	rx = *(*int32)(unsafe.Add(a, uint32(d9)+4))
	sJ = *(*float64)(unsafe.Add(a, uint32(d9)+8))
	G = rw
	gB = rx
	ah = sJ
	goto it
f:
	r1 = m.G2
	r2 = *(*int32)(unsafe.Add(a, uint32(r1)))
	*(*int32)(unsafe.Add(a, uint32(r2))) = bc
	r3 = m.G2
	r4 = m.G2
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)))
	*(*int32)(unsafe.Add(a, uint32(r3))) = r5 + 4
	r6 = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(r6)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = G
	*(*int32)(unsafe.Add(a, uint32(ec)+4)) = bb
	*(*float64)(unsafe.Add(a, uint32(ec)+8)) = bn
	r7 = m.G2
	r8 = m.G2
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)))
	*(*int32)(unsafe.Add(a, uint32(r7))) = r9 + 16
	av = float64(0)
	goto c
iu:
	rz = m.G2
	rA = m.G2
	rB = *(*int32)(unsafe.Add(a, uint32(rA)))
	*(*int32)(unsafe.Add(a, uint32(rz))) = rB - 4
	rC = m.G2
	rD = *(*int32)(unsafe.Add(a, uint32(rC)))
	rE = *(*int32)(unsafe.Add(a, uint32(rD)))
	ar = rE
	goto iv
iw:
	ea = gB
	goto ix
iy:
	if ea == 0 {
		goto iX
	}
iY:
	gC = 0
	gD = base.B2i32(G&1 == gC)
	if gD == gC {
		goto iZ
	}
	eb = gD
	goto iz
iX:
	rH = base.B2i32(G&3 == 0)
	if G&3 == 0 {
		gF = rH
		goto iD
	}
	goto iY
iZ:
	av = base.F64_convert_i32_s(G >> 1)
	goto c
iA:
	m.StepsLeft = b - 1
	Fn2388(m, G, 16795689)
	a = m.M
	b = m.StepsLeft
	rJ = m.G1
	if rJ == 1 {
		bb = eb
		bn = ah
		bc = 0
		goto f
	}
	goto iB
iC:
	base.Wasm_trap_unreachable()
	for {
	}
iE:
	rM = *(*int32)(unsafe.Add(a, uint32(G)))
	as = rM&31 - 4
	goto iF
iG:
	switch as {
	case 0:
		goto i0
	case 1:
		eD = ah
		goto iP
	default:
		gL = ah
		goto iT
	case 6:
	case 11:
		eB = ah
		goto iL
	}
	goto iH
i0:
	sK = *(*float64)(unsafe.Add(a, uint32(G+12)))
	av = sK
	goto c
iI:
	m.StepsLeft = b - 1
	sL = Fn1650(m, G)
	a = m.M
	b = m.StepsLeft
	gG = 1
	rP = m.G1
	if rP == gG {
		bb = as
		bn = ah
		bc = gG
		goto f
	}
	eA = sL
	goto iJ
iK:
	av = eA
	goto c
iM:
	m.StepsLeft = b - 1
	sM = Fn4468(m, G)
	a = m.M
	b = m.StepsLeft
	rS = m.G1
	if rS == 1 {
		bb = as
		bn = eB
		bc = 2
		goto f
	}
	eC = sM
	goto iN
iO:
	av = eC
	goto c
iQ:
	m.StepsLeft = b - 1
	Fn2388(m, G, 16795689)
	a = m.M
	b = m.StepsLeft
	rV = m.G1
	if rV == 1 {
		bb = as
		bn = eD
		bc = 3
		goto f
	}
	goto iR
iS:
	base.Wasm_trap_unreachable()
	for {
	}
iU:
	gH = 4
	m.StepsLeft = b - 1
	rY = Fn4447(m, G, gH, 16795689, 3505)
	a = m.M
	b = m.StepsLeft
	rZ = m.G1
	if rZ == 1 {
		bb = as
		bn = gL
		bc = gH
		goto f
	}
	gI = rY
	goto iV
iW:
	sN = *(*float64)(unsafe.Add(a, uint32(gI+12)))
	av = sN
	goto c
dV:
	at = 0
	m.StepsLeft = b - 1
	sc = Fn368(m, e, ba, a9, a8, O, aa, cz, at, at, at, at, at, at, 3)
	a = m.M
	b = m.StepsLeft
	sd = m.G1
	if sd == 1 {
		h = e
		i = a8
		j = f
		k = aa
		l = cw
		n = a9
		o = ba
		p = x
		q = O
		r = H
		t = cz
		s = 57
		goto a
	}
	ed = sc
	goto dW
dX:
	m.G0 = Q + 16
	m.StepsLeft = b
	return ed
dZ:
	sg = *(*int32)(unsafe.Add(a, _consts[19]))
	cx = sg
	goto d0
d1:
	m.StepsLeft = b - 1
	Fn2345(m, cx, 16855021, 0)
	a = m.M
	b = m.StepsLeft
	si = m.G1
	if si == 1 {
		h = cx
		i = ee
		j = f
		k = ef
		l = eg
		n = eh
		o = ei
		p = ej
		q = ek
		r = el
		t = eE
		s = 58
		goto a
	}
	goto d2
d3:
	base.Wasm_trap_unreachable()
	for {
	}
d5:
	sl = *(*int32)(unsafe.Add(a, _consts[19]))
	cy = sl
	goto d6
d7:
	m.StepsLeft = b - 1
	Fn2345(m, cy, 16855021, 0)
	a = m.M
	b = m.StepsLeft
	sn = m.G1
	if sn == 1 {
		h = cy
		i = em
		j = f
		k = en
		l = eo
		n = ep
		o = eq
		p = er
		q = es
		r = et
		t = eF
		s = 59
		goto a
	}
	goto d8
d9:
	base.Wasm_trap_unreachable()
	for {
	}
ea:
	sq = *(*int32)(unsafe.Add(a, _consts[19]))
	eu = sq
	goto eb
ec:
	m.StepsLeft = b - 1
	Fn2345(m, eu, 16855021, 0)
	a = m.M
	b = m.StepsLeft
	ss = m.G1
	if ss == 1 {
		h = eu
		i = be
		j = f
		k = bf
		l = bg
		n = bh
		o = bi
		p = bj
		q = bk
		r = bl
		t = bo
		s = 60
		goto a
	}
	goto ed
ee:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn388(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, gK, gL, gM, gN, gO, K, gP, gQ, gR, gS, gT, gU, gV, gW, gX int32
	var c, ab, ek, bu, V, el, y, z, A, gY, gZ, g0, g1, g2, g3, g4 int32
	var d, g5, g6, em, g7, aF, s, g8, en, g9, eo, ha, hb, cR, hc, cS int32
	var hd, he, bv, hf, hg, ep, hh, bw, hi, aG, hj, hk, aH, hl, eq, hm int32
	var hn, ho, cT, hp, cU, hq, hr, bx, hs, ht, hu, H, hv, by, hw, hx int32
	var aI, hy, er, hz, es, hA, hB, cV, hC, cW, hD, hE, bz, hF, hG, hH int32
	var L, hI, hJ, aJ, hK, hL, hM, hN, et, aK, hO, eu, hP, hQ, hR, hS int32
	var hT, cX, hU, hV, t, ev, hW, hX, hY, hZ, h0, h1, h2, ak, h3, cY int32
	var h4, h5, ew, ex, cZ, h6, ey, h7, h8, ez, h9, ia, al, ib, ic, eA int32
	var id, ie, ig, ih, ii, ij, ik, il, im, eB, in, io, eC, ip, aL, aM int32
	var iq, ir, is, it, iu, iv, c0, iw, ix, iy, iz, iA, aN, am, an, ao int32
	var iB, iC, iD, bA, iE, iF, iG, iH, bB, bC, bD, iI, iJ, iK, bE, iL int32
	var eD, eE, bF, ap, W, B, o, p, iM, iN, aO, iO, eF, iP, iQ, iR int32
	var c1, iS, c2, iT, iU, bG, iV, iW, iX, C, iY, bH, iZ, i0, aP, i1 int32
	var eG, i2, i3, i4, c3, i5, c4, i6, i7, bI, i8, i9, ja, N, jb, jc int32
	var jd, aQ, je, eH, jf, jg, jh, c5, ji, c6, jj, jk, bJ, jl, jm, jn int32
	var ac, jo, eI, c7, jp, jq, jr, aR, js, jt, eJ, bK, aq, D, u, ju int32
	var jv, aS, jw, eK, jx, jy, jz, c8, jA, c9, jB, jC, bL, jD, jE, jF int32
	var ar, jG, bM, jH, jI, aT, jJ, eL, jK, jL, jM, da, jN, db, jO, jP int32
	var bN, jQ, jR, jS, Z, jT, eM, dc, jU, jV, jW, jX, jY, jZ, dd, j0 int32
	var j1, j2, eN, O, eO, j3, j4, j5, j6, j7, j8, j9, eP, ka, kb, eQ int32
	var de, aU, kc, kd, eR, eS, eT, eU, eV, eW, eX, ke, bO, kf, eY, eZ int32
	var kg, kh, e0, aV, ki, kj, kk, kl, km, kn, ko, df, kp, kq, kr, e1 int32
	var ks, dg, e2, kt, e3, e4, P, ku, kv, aW, kw, e5, kx, ky, kz, dh int32
	var kA, di, kB, kC, bP, kD, kE, kF, Q, kG, e6, dj, kH, e7, kI, kJ int32
	var kK, kL, kM, dk, kN, kO, kP, bQ, bR, e8, kQ, kR, kS, kT, kU, kV int32
	var kW, e9, kX, kY, bS, kZ, k0, bT, k1, fa, k2, k3, dl, k4, fb, k5 int32
	var k6, k7, k8, k9, la, lb, dm, lc, ld, le, fc, lf, dn, lg, lh, bU int32
	var li, lj, lk, ad, ll, fd, do, lm, ln, lo, lp, lq, lr, I, ls, lt int32
	var lu, lv, lw, lx, ly, lz, lA, lB, ae, as, af, fe, at, ff, aX, aY int32
	var aZ, a0, lC, lD, lE, lF, lG, lH, lI, au, lJ, lK, fg, x, bV, lL int32
	var lM, fh, lN, lO, fi, av, lP, a1, lQ, lR, lS, fj, lT, fk, a2, lU int32
	var fl, lV, lW, lX, lY, lZ, dp, l2, l3, v, fm, l4, l5, l6, l7, l8 int32
	var l9, ma, aw, mb, dq, mc, md, fn, fo, dr, me, fp, mf, mg, fq, mh int32
	var mi, ax, mj, mk, fr, ml, mm, mn, mo, mp, mq, mr, ms, mt, fs, mu int32
	var mv, ft, mw, a3, a4, mx, my, mz, mA, mB, mC, ds, mD, mE, mF, mG int32
	var mH, bW, bX, bY, bZ, b0, b1, mI, mJ, mK, dt, mL, mM, mN, du, b2 int32
	var dv, mO, mP, mQ, mR, fu, fv, mS, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, mT, mU, mV, mW, mX, mY, J, mZ, m0, m1, fw, m2, bf, m3 int32
	var m4, fx, bg, ay, E, w, m5, fy, m6, m7, m8, m9, na, dw, nb, nc int32
	var nd, b3, b4, fz, ne, nf, ng, nh, ni, nj, nk, fA, nl, nm, b5, nn int32
	var no, b6, np, fB, nq, nr, dx, ns, fC, nt, nu, nv, nw, nx, ny, nz int32
	var dy, nA, nB, nC, fD, nD, dz, nE, nF, b7, nG, nH, nI, bh, nJ, nK int32
	var az, fE, nL, fF, nM, nN, nO, nP, nQ, dA, nR, nS, nT, b8, b9, fG int32
	var nU, nV, nW, nX, nY, nZ, n0, fH, n1, n2, ca, n3, n4, cb, n5, fI int32
	var n6, n7, dB, n8, fJ, n9, oa, ob, oc, od, oe, of, dC, og, oh, oi int32
	var fK, oj, dD, ok, ol, cc, om, on, oo, aa, op, fL, dE, oq, dF, or int32
	var os, ot, ou, ov, dG, ow, ox, oy, bi, bj, fM, oz, oA, oB, oC, oD int32
	var oE, oF, fN, oG, oH, fO, bk, fP, oI, fQ, oJ, cd, oK, fR, fS, oL int32
	var oM, fT, fU, oN, oO, oP, oQ, oR, oS, oT, dH, oU, oV, oW, fV, oX int32
	var dI, fW, oY, fX, R, dJ, oZ, fY, o0, o1, o2, o3, o4, dK, o5, o6 int32
	var o7, ce, cf, fZ, o8, o9, pa, pb, pc, pd, pe, f0, pf, pg, cg, ph int32
	var pi, ch, pj, f1, pk, pl, dL, pm, f2, pn, po, pp, pq, pr, ps, pt int32
	var dM, pu, pv, pw, f3, px, dN, py, pz, ci, pA, pB, pC, S, pD, f4 int32
	var dO, pE, f5, pF, pG, pH, pI, pJ, dP, pK, pL, pM, cj, ck, f6, pN int32
	var pO, pP, pQ, pR, pS, pT, f7, pU, pV, cl, pW, pX, cm, pY, f8, pZ int32
	var p0, dQ, p1, f9, p2, p3, p4, p5, p6, p7, p8, dR, p9, qa, qb, ga int32
	var qc, dS, qd, qe, cn, qf, qg, qh, ag, qi, gb, dT, qj, gc, qk, ql int32
	var bl, qm, qn, gd, bm, aA, X, F, qo, ge, qp, qq, qr, qs, qt, dU int32
	var qu, qv, qw, co, cp, gf, qx, qy, qz, qA, qB, qC, qD, gg, qE, qF int32
	var cq, qG, qH, cr, qI, gh, qJ, qK, dV, qL, gi, qM, qN, qO, qP, qQ int32
	var qR, qS, dW, qT, qU, qV, gj, qW, dX, qX, qY, cs, qZ, q0, q1, bn int32
	var q2, ct, q3, bo, q4, gk, q5, q6, q7, q8, q9, dY, ra, rb, rc, cu int32
	var cv, gl, rd, re, rf, rg, rh, ri, rj, gm, rk, rl, cw, rm, rn, cx int32
	var ro, gn, rp, rq, dZ, rr, gp, rs, rt, ru, rv, rw, rx, ry, d0, rz int32
	var rA, rB, gq, rC, d1, rD, rE, cy, rF, rG, rH, cz, rI, rJ, gr, gs int32
	var cA, cB, rK, cC, rL, gt, rM, rN, cD, rO, cE, rP, gu, rQ, rR, Y int32
	var rS, rT, bp, d2, rU, gv, rV, rW, rX, rY, rZ, d3, r0, r1, r2, cF int32
	var cG, gw, r3, r4, r5, r6, r7, r8, r9, gx, sa, sb, cH, sc, sd, cI int32
	var se, gy, sf, sg, d4, sh, gz, si, sj, sk, sl, sm, sn, so, d5, sp int32
	var sq, sr, gA, ss, d6, st, su, cJ, sv, sw, sx, ah, sy, sz, aB, d7 int32
	var sA, gB, sB, sC, sD, sE, sF, d8, sG, sH, sI, cK, cL, gC, sJ, sK int32
	var sL, sM, sN, sO, sP, gD, sQ, sR, cM, sS, sT, cN, sU, gE, sV, sW int32
	var d9, sX, gF, sY, sZ, s0, s1, s2, s3, s4, ea, s5, s6, s7, gG, s8 int32
	var eb, s9, ta, cO, tb, tc, td, cP, te, tf, tg, th, gH, T, ti, e int32
	var f, g, h, i, j, k, l, tj, tk, tl, tm, tn, to, U, tp, tq int32
	var tr int32
	var ts, G, tt, ai, tu, tv, ec, ed, tw, ee, ef, gI, tx, bq, aC, aD float64
	var q, ty, br, tz, aj, tA, tB, eg, eh, tC, ei, ej, gJ, tD, bs, aE float64
	var cQ, bt, n float64
	r = 0
	gK = m.G1
	if gK == 2 {
		goto z
	}
	c = l0
	ab = l1
	ek = r
	bu = r
	V = r
	el = r
	y = r
	z = r
	A = r
	G = float64(0)
A:
	gY = m.G1
	if gY == 2 {
		goto B
	}
	d = r
C:
	g5 = m.G1
	if g5 == 0 {
		goto D
	}
	aF = ek
	s = el
E:
	g8 = m.G1
	if aF != 0 {
		goto F
	}
	en = 1
G:
	if en != 0 {
		goto H
	}
	cS = aF
I:
	hd = m.G1
	if hd == 0 {
		goto J
	}
	bv = cS
K:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(d == 1) != 0 {
		goto L
	}
	bw = bv
M:
	hi = m.G1
	if hi != 0 {
		goto N
	}
	aG = base.B2i32(bw != 2)
O:
	hj = m.G1
	if hj == 0 {
		goto P
	}
	aH = bw
Q:
	hl = m.G1
	if aH != 0 {
		goto R
	}
	eq = 1
S:
	if eq != 0 {
		goto T
	}
	cU = aH
U:
	hq = m.G1
	if hq == 0 {
		goto V
	}
	bx = cU
W:
	hs = m.G1
	if base.B2i32(hs == 0)|base.B2i32(d == 3) != 0 {
		goto X
	}
	H = bx
Y:
	hv = m.G1
	if hv != 0 {
		goto Z
	}
	by = base.B2i32(H == 2)
aa:
	hw = m.G1
	if hw == 0 {
		goto ab
	}
	aI = by
ac:
	hy = m.G1
	if aI != 0 {
		goto ad
	}
	er = 1
ae:
	if er != 0 {
		goto af
	}
	cW = aI
ag:
	hD = m.G1
	if hD == 0 {
		goto ah
	}
	bz = cW
ai:
	hF = m.G1
	if base.B2i32(hF == 0)|base.B2i32(d == 5) != 0 {
		goto aj
	}
	L = bz
ak:
	hI = m.G1
	if hI == 0 {
		goto al
	}
	aJ = V
am:
	hK = m.G1
	if hK|aJ != 0 {
		goto an
	}
	aK = H >> 1
ao:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(d == 7) != 0 {
		goto ap
	}
	aD = G
aq:
	iA = m.G1
	if iA == 0 {
		goto ar
	}
	aN = aJ
	am = y
	an = z
	ao = A
as:
	iB = m.G1
	if base.B2i32(iB == 0)|base.B2i32(d == 8) != 0 {
		goto at
	}
	bA = aK
au:
	iE = m.G1
	if iE == 0 {
		goto av
	}
	bB = bA
	bC = L
	bD = aN
aw:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(d == 9) != 0 {
		goto ax
	}
ay:
	iK = m.G1
	if iK == 0 {
		goto az
	}
	eD = bB
	eE = bC
aA:
	bF = eD
	ap = eE
	W = bD
	B = am
	o = an
	p = ao
	q = aD
i:
	iM = m.G1
	if iM == 0 {
		goto aB
	}
	aO = bF
aC:
	iO = m.G1
	if aO != 0 {
		goto aD
	}
	eF = 1
aE:
	if eF != 0 {
		goto aF
	}
	c2 = aO
aG:
	iT = m.G1
	if iT == 0 {
		goto aH
	}
	bG = c2
aI:
	iV = m.G1
	if base.B2i32(iV == 0)|base.B2i32(d == 11) != 0 {
		goto aJ
	}
	C = ap
aK:
	iY = m.G1
	if iY != 0 {
		goto aL
	}
	bH = base.B2i32(C == 2)
aM:
	iZ = m.G1
	if iZ == 0 {
		goto aN
	}
	aP = bH
aO:
	i1 = m.G1
	if aP != 0 {
		goto aP
	}
	eG = 1
aQ:
	if eG != 0 {
		goto aR
	}
	c4 = aP
aS:
	i6 = m.G1
	if i6 == 0 {
		goto aT
	}
	bI = c4
aU:
	i8 = m.G1
	if base.B2i32(i8 == 0)|base.B2i32(d == 13) != 0 {
		goto aV
	}
	N = bI
aW:
	jb = m.G1
	if jb == 0 {
		goto aX
	}
	aQ = W
aY:
	je = m.G1
	if aQ != 0 {
		goto aZ
	}
	eH = 1
a0:
	if eH != 0 {
		goto a1
	}
	c6 = aQ
a2:
	jj = m.G1
	if jj == 0 {
		goto a3
	}
	bJ = c6
a4:
	jl = m.G1
	if base.B2i32(jl == 0)|base.B2i32(d == 15) != 0 {
		goto a5
	}
	ac = bJ
a6:
	jo = m.G1
	if jo == 0 {
		goto a7
	}
	c7 = B
a8:
	jp = m.G1
	if base.B2i32(jp == 0)|base.B2i32(d == 16) != 0 {
		goto a9
	}
	aR = N
ba:
	js = m.G1
	if js == 0 {
		goto bb
	}
	eJ = C
bc:
	bK = aR
	aq = eJ
	D = ac
	u = c7
j:
	ju = m.G1
	if ju == 0 {
		goto bd
	}
	aS = bK
be:
	jw = m.G1
	if aS != 0 {
		goto bf
	}
	eK = 1
bg:
	if eK != 0 {
		goto bh
	}
	c9 = aS
bi:
	jB = m.G1
	if jB == 0 {
		goto bj
	}
	bL = c9
bk:
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(d == 18) != 0 {
		goto bl
	}
	ar = aq
bm:
	jG = m.G1
	if jG != 0 {
		goto bn
	}
	bM = base.B2i32(ar != 2)
bo:
	jH = m.G1
	if jH == 0 {
		goto bp
	}
	aT = bM
bq:
	jJ = m.G1
	if aT != 0 {
		goto br
	}
	eL = 1
bs:
	if eL != 0 {
		goto bt
	}
	db = aT
bu:
	jO = m.G1
	if jO == 0 {
		goto bv
	}
	bN = db
bw:
	jQ = m.G1
	if base.B2i32(jQ == 0)|base.B2i32(d == 20) != 0 {
		goto bx
	}
	Z = bN
by:
	jT = m.G1
	if jT == 0 {
		goto bz
	}
	dc = ar
bA:
	jU = m.G1
	if base.B2i32(jU == 0)|base.B2i32(d == 21) != 0 {
		goto bB
	}
	dg = dc
bC:
	if dg != 0 {
		goto bD
	}
	e2 = Z
bE:
	kt = m.G1
	if kt != 0 {
		goto bF
	}
	e3 = e2
bG:
	e4 = Z
	P = e3
bH:
	ku = m.G1
	if ku == 0 {
		goto bI
	}
	aW = e4
bJ:
	kw = m.G1
	if aW != 0 {
		goto bK
	}
	e5 = 1
bL:
	if e5 != 0 {
		goto bM
	}
	di = aW
bN:
	kB = m.G1
	if kB == 0 {
		goto bO
	}
	bP = di
bP:
	kD = m.G1
	if base.B2i32(kD == 0)|base.B2i32(d == 23) != 0 {
		goto bQ
	}
	Q = bP
bR:
	kG = m.G1
	if kG == 0 {
		goto bS
	}
	dj = D
bT:
	kH = m.G1
	if base.B2i32(kH == 0)|base.B2i32(d == 24) != 0 {
		goto bU
	}
	dn = dj
bV:
	lg = m.G1
	if lg == 0 {
		goto bW
	}
	bU = dn
bX:
	li = m.G1
	if base.B2i32(li == 0)|base.B2i32(d == 25) != 0 {
		goto bY
	}
	ad = bU
bZ:
	ll = m.G1
	if ll == 0 {
		goto b0
	}
	do = u
b1:
	lm = m.G1
	if base.B2i32(lm == 0)|base.B2i32(d == 26) != 0 {
		goto b2
	}
	bf = Q
b3:
	m3 = m.G1
	if m3 == 0 {
		goto b4
	}
	fx = P
b5:
	bg = bf
	ay = fx
	E = ad
	w = do
k:
	m5 = m.G1
	if base.B2i32(m5 == 0)|base.B2i32(d == 27) != 0 {
		goto b6
	}
	dz = bg
b7:
	nE = m.G1
	if nE == 0 {
		goto b8
	}
	b7 = dz
b9:
	nG = m.G1
	if base.B2i32(nG == 0)|base.B2i32(d == 28) != 0 {
		goto ca
	}
	bh = b7
cb:
	nJ = m.G1
	nK = m.G1
	if nK != 0 {
		goto cc
	}
	az = base.B2i32(bh != 2)
cd:
	if az != 0 {
		goto ce
	}
	fE = 1
cf:
	if fE != 0 {
		goto cg
	}
	R = bh
	dJ = az
ch:
	oZ = m.G1
	if base.B2i32(oZ == 0)|base.B2i32(d == 32) != 0 {
		goto ci
	}
	dN = dJ
cj:
	py = m.G1
	if py == 0 {
		goto ck
	}
	ci = dN
cl:
	pA = m.G1
	if base.B2i32(pA == 0)|base.B2i32(d == 33) != 0 {
		goto cm
	}
	S = ci
cn:
	pD = m.G1
	if pD == 0 {
		goto co
	}
	dO = E
cp:
	pE = m.G1
	if base.B2i32(pE == 0)|base.B2i32(d == 34) != 0 {
		goto cq
	}
	dS = dO
cr:
	qd = m.G1
	if qd == 0 {
		goto cs
	}
	cn = dS
ct:
	qf = m.G1
	if base.B2i32(qf == 0)|base.B2i32(d == 35) != 0 {
		goto cu
	}
	ag = cn
cv:
	qi = m.G1
	if qi == 0 {
		goto cw
	}
	dT = w
cx:
	qj = m.G1
	if base.B2i32(qj == 0)|base.B2i32(d == 36) != 0 {
		goto cy
	}
	bl = R
cz:
	qm = m.G1
	if qm == 0 {
		goto cA
	}
	gd = S
cB:
	bm = bl
	aA = gd
	X = ag
	F = dT
l:
	qo = m.G1
	if base.B2i32(qo == 0)|base.B2i32(d == 37) != 0 {
		goto cC
	}
	dX = bm
cD:
	qX = m.G1
	if qX == 0 {
		goto cE
	}
	cs = dX
cF:
	qZ = m.G1
	if base.B2i32(qZ == 0)|base.B2i32(d == 38) != 0 {
		goto cG
	}
	bn = aA
cH:
	q2 = m.G1
	if q2 != 0 {
		goto cI
	}
	ct = base.B2i32(bn != 2)
cJ:
	q3 = m.G1
	if q3 == 0 {
		goto cK
	}
	bo = ct
cL:
	q4 = m.G1
	if base.B2i32(q4 == 0)|base.B2i32(d == 39) != 0 {
		goto cM
	}
	d1 = bn
cN:
	rD = m.G1
	if rD == 0 {
		goto cO
	}
	cy = d1
cP:
	rF = m.G1
	if base.B2i32(rF == 0)|base.B2i32(d == 40) != 0 {
		goto cQ
	}
	cz = cy
cR:
	rI = m.G1
	if rI == 0 {
		goto cS
	}
	gr = X
cT:
	gs = bo
	cA = cz
	cB = gr
cU:
	rK = m.G1
	if rK == 0 {
		goto cV
	}
	cC = gs
cW:
	rL = m.G1
	if base.B2i32(rL == 0)|base.B2i32(d == 41) != 0 {
		goto cX
	}
	cD = cA
cY:
	rO = m.G1
	if rO == 0 {
		goto cZ
	}
	cE = cC
c0:
	rP = m.G1
	if base.B2i32(rP == 0)|base.B2i32(d == 42) != 0 {
		goto c1
	}
	Y = cD
c2:
	rS = m.G1
	if rS == 0 {
		goto c3
	}
	bp = cE
	d2 = cB
c4:
	rU = m.G1
	if base.B2i32(rU == 0)|base.B2i32(d == 43) != 0 {
		goto c5
	}
	d6 = d2
c6:
	st = m.G1
	if st == 0 {
		goto c7
	}
	cJ = d6
c8:
	sv = m.G1
	if base.B2i32(sv == 0)|base.B2i32(d == 44) != 0 {
		goto c9
	}
	ah = cJ
da:
	sy = m.G1
	if sy == 0 {
		goto db
	}
	aB = bp
	d7 = F
dc:
	sA = m.G1
	if base.B2i32(sA == 0)|base.B2i32(d == 45) != 0 {
		goto dd
	}
	eb = d7
de:
	s9 = m.G1
	if s9 == 0 {
		goto df
	}
	cO = eb
dg:
	tb = m.G1
	if base.B2i32(tb == 0)|base.B2i32(d == 46) != 0 {
		goto dh
	}
	cP = c
di:
	te = m.G1
	if base.B2i32(te == 0)&base.B2i32(cP == 2) != 0 {
		T = aB
		goto b
	}
	tf = m.G1
	if base.B2i32(tf == 0)|base.B2i32(d == 47) != 0 {
		goto dj
	}
	gH = aB
dk:
	T = gH
b:
	ti = m.G1
	if ti == 0 {
		goto dl
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 44
	gO = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(gO)))
	gP = *(*int32)(unsafe.Add(a, uint32(K)))
	gQ = *(*int32)(unsafe.Add(a, uint32(K)+8))
	gR = *(*int32)(unsafe.Add(a, uint32(K)+12))
	gS = *(*int32)(unsafe.Add(a, uint32(K)+16))
	gT = *(*int32)(unsafe.Add(a, uint32(K)+20))
	gU = *(*int32)(unsafe.Add(a, uint32(K)+24))
	ts = *(*float64)(unsafe.Add(a, uint32(K)+28))
	gV = *(*int32)(unsafe.Add(a, uint32(K)+36))
	gW = *(*int32)(unsafe.Add(a, uint32(K)+40))
	gX = *(*int32)(unsafe.Add(a, uint32(K)+4))
	c = gP
	ab = gX
	ek = gQ
	bu = gR
	V = gS
	el = gT
	y = gU
	z = gV
	A = gW
	G = ts
	goto A
a:
	tj = m.G2
	tk = *(*int32)(unsafe.Add(a, uint32(tj)))
	*(*int32)(unsafe.Add(a, uint32(tk))) = l
	tl = m.G2
	tm = m.G2
	tn = *(*int32)(unsafe.Add(a, uint32(tm)))
	*(*int32)(unsafe.Add(a, uint32(tl))) = tn + 4
	to = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(to)))
	*(*int32)(unsafe.Add(a, uint32(U))) = e
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(U)+24)) = i
	*(*float64)(unsafe.Add(a, uint32(U)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(U)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(U)+40)) = k
	tp = m.G2
	tq = m.G2
	tr = *(*int32)(unsafe.Add(a, uint32(tq)))
	*(*int32)(unsafe.Add(a, uint32(tp))) = tr + 44
	m.StepsLeft = b
	return 0
B:
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 - 4
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	d = g4
	goto C
D:
	g6 = m.G0
	em = g6 - 48
	m.G0 = em
	g7 = *(*int32)(unsafe.Add(a, _consts[20]))
	aF = g7
	s = em
	goto E
F:
	en = g8
	goto G
H:
	g9 = m.G1
	eo = 0
	if base.B2i32(g9 == eo)|base.B2i32(d == eo) != 0 {
		goto dm
	}
	cR = aF
dn:
	hc = m.G1
	if hc == 0 {
		goto do
	}
dp:
	cS = cR
	goto I
dm:
	m.StepsLeft = b - 1
	ha = Fn6292(m, 16875221, 2)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == 1 {
		e = c
		f = aF
		g = bu
		h = V
		i = y
		j = z
		k = A
		n = G
		l = 0
		goto a
	}
	cR = ha
	goto dn
do:
	*(*int32)(unsafe.Add(a, _consts[20])) = cR
	goto dp
J:
	m.StepsLeft = b - 1
	he = Fn6298(m, cS)
	a = m.M
	b = m.StepsLeft
	bv = he
	goto K
L:
	m.StepsLeft = b - 1
	hg = Fn3112(m, c, bv)
	a = m.M
	b = m.StepsLeft
	ep = 1
	hh = m.G1
	if hh == ep {
		e = c
		f = bv
		g = bu
		h = V
		i = y
		j = z
		k = A
		n = G
		l = ep
		goto a
	}
	bw = hg
	goto M
N:
	aG = bu
	goto O
P:
	if aG != 0 {
		T = bw
		goto b
	}
	hk = *(*int32)(unsafe.Add(a, _consts[21]))
	aH = hk
	goto Q
R:
	eq = hl
	goto S
T:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(d == 2) != 0 {
		goto dq
	}
	cT = aH
dr:
	hp = m.G1
	if hp == 0 {
		goto ds
	}
dt:
	cU = cT
	goto U
dq:
	m.StepsLeft = b - 1
	hn = Fn6292(m, 16780938, 4)
	a = m.M
	b = m.StepsLeft
	ho = m.G1
	if ho == 1 {
		e = c
		f = aH
		g = aG
		h = V
		i = y
		j = z
		k = A
		n = G
		l = 2
		goto a
	}
	cT = hn
	goto dr
ds:
	*(*int32)(unsafe.Add(a, _consts[21])) = cT
	goto dt
V:
	m.StepsLeft = b - 1
	hr = Fn6298(m, cU)
	a = m.M
	b = m.StepsLeft
	bx = hr
	goto W
X:
	m.StepsLeft = b - 1
	ht = Fn3112(m, c, bx)
	a = m.M
	b = m.StepsLeft
	hu = m.G1
	if hu == 1 {
		e = c
		f = bx
		g = aG
		h = V
		i = y
		j = z
		k = A
		n = G
		l = 3
		goto a
	}
	H = ht
	goto Y
Z:
	by = aG
	goto aa
ab:
	if by != 0 {
		bF = H
		ap = by
		W = V
		B = y
		o = z
		p = A
		q = G
		goto i
	}
	hx = *(*int32)(unsafe.Add(a, _consts[22]))
	aI = hx
	goto ac
ad:
	er = hy
	goto ae
af:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(d == 4) != 0 {
		goto du
	}
	cV = aI
dv:
	hC = m.G1
	if hC == 0 {
		goto dw
	}
dx:
	cW = cV
	goto ag
du:
	es = 4
	m.StepsLeft = b - 1
	hA = Fn6292(m, 16821289, es)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == 1 {
		e = c
		f = H
		g = aI
		h = V
		i = y
		j = z
		k = A
		n = G
		l = es
		goto a
	}
	cV = hA
	goto dv
dw:
	*(*int32)(unsafe.Add(a, _consts[22])) = cV
	goto dx
ah:
	m.StepsLeft = b - 1
	hE = Fn6298(m, cW)
	a = m.M
	b = m.StepsLeft
	bz = hE
	goto ai
aj:
	m.StepsLeft = b - 1
	hG = Fn3112(m, c, bz)
	a = m.M
	b = m.StepsLeft
	hH = m.G1
	if hH == 1 {
		e = c
		f = H
		g = bz
		h = V
		i = y
		j = z
		k = A
		n = G
		l = 5
		goto a
	}
	L = hG
	goto ak
al:
	hJ = base.B2i32(L == 2)
	if L == 2 {
		bF = H
		ap = L
		W = hJ
		B = y
		o = z
		p = A
		q = G
		goto i
	}
	aJ = base.B2i32(H&1 == 0)
	goto am
an:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(d == 6) != 0 {
		goto dy
	}
	et = H
dz:
	aK = et
	goto ao
dy:
	m.StepsLeft = b - 1
	hM = Fn4254(m, H)
	a = m.M
	b = m.StepsLeft
	hN = m.G1
	if hN == 1 {
		e = c
		f = H
		g = L
		h = aJ
		i = y
		j = z
		k = A
		n = G
		l = 6
		goto a
	}
	et = hM
	goto dz
ap:
	eu = 0
	hP = m.G1
	if hP == 2 {
		goto dA
	}
	t = ab
	ev = eu
	ai = float64(0)
dB:
	hW = m.G1
	if hW == 2 {
		goto dC
	}
	ak = eu
dD:
	h3 = m.G1
	if h3 != 0 {
		goto dE
	}
	cY = base.B2i32(t == 0)
dF:
	h4 = m.G1
	if h4 == 0 {
		goto dG
	}
	cZ = cY
dH:
	h6 = m.G1
	ey = 0
	if base.B2i32(h6 == ey)|base.B2i32(ak == ey) != 0 {
		goto dI
	}
dJ:
	h8 = m.G1
	if h8 == 0 {
		goto dK
	}
	ez = cZ
dL:
	h9 = m.G1
	if h9 == 0 {
		goto dM
	}
	al = ez
dN:
	ib = m.G1
	if ib == 0 {
		goto dO
	}
dP:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(ak == 1) != 0 {
		goto dQ
	}
	ec = ai
dR:
	ie = m.G1
	if ie == 0 {
		goto dS
	}
	ed = ec
dT:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(ak == 2) != 0 {
		goto dU
	}
	ee = ed
dV:
	ii = m.G1
	if ii == 0 {
		goto dW
	}
	ef = ee
dX:
	ij = m.G1
	if base.B2i32(ij == 0)|base.B2i32(ak == 3) != 0 {
		goto dY
	}
dZ:
	il = m.G1
	if il == 0 {
		goto d0
	}
	gI = ef
d1:
	im = m.G1
	if base.B2i32(im == 0)|base.B2i32(ak == 4) != 0 {
		goto d2
	}
	eC = t
d3:
	ip = m.G1
	if ip == 0 {
		goto d4
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	iz = m.G1
	if iz == 1 {
		e = c
		f = aK
		g = L
		h = aJ
		i = y
		j = z
		k = A
		n = G
		l = 7
		goto a
	}
	aD = aC
	goto aq
dA:
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS - 16
	hT = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(hT)))
	hU = *(*int32)(unsafe.Add(a, uint32(cX)))
	hV = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	tt = *(*float64)(unsafe.Add(a, uint32(cX)+8))
	t = hU
	ev = hV
	ai = tt
	goto dB
e:
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = aM
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu + 4
	iv = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = t
	*(*int32)(unsafe.Add(a, uint32(c0)+4)) = aL
	*(*float64)(unsafe.Add(a, uint32(c0)+8)) = bq
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy + 16
	aC = float64(0)
	goto c
dC:
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ - 4
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	ak = h2
	goto dD
dE:
	cY = ev
	goto dF
dG:
	if cY == 0 {
		goto d5
	}
d6:
	ew = 0
	ex = base.B2i32(t&1 == ew)
	if ex == ew {
		goto d7
	}
	cZ = ex
	goto dH
d5:
	h5 = base.B2i32(t&3 == 0)
	if t&3 == 0 {
		ez = h5
		goto dL
	}
	goto d6
d7:
	aC = base.F64_convert_i32_s(t >> 1)
	goto c
dI:
	m.StepsLeft = b - 1
	Fn2388(m, t, 16795689)
	a = m.M
	b = m.StepsLeft
	h7 = m.G1
	if h7 == 1 {
		aL = cZ
		bq = ai
		aM = 0
		goto e
	}
	goto dJ
dK:
	base.Wasm_trap_unreachable()
	for {
	}
dM:
	ia = *(*int32)(unsafe.Add(a, uint32(t)))
	al = ia&31 - 4
	goto dN
dO:
	switch al {
	case 0:
		goto d8
	case 1:
		ef = ai
		goto dX
	default:
		gI = ai
		goto d1
	case 6:
	case 11:
		ed = ai
		goto dT
	}
	goto dP
d8:
	tu = *(*float64)(unsafe.Add(a, uint32(t+12)))
	aC = tu
	goto c
dQ:
	m.StepsLeft = b - 1
	tv = Fn1650(m, t)
	a = m.M
	b = m.StepsLeft
	eA = 1
	id = m.G1
	if id == eA {
		aL = al
		bq = ai
		aM = eA
		goto e
	}
	ec = tv
	goto dR
dS:
	aC = ec
	goto c
dU:
	m.StepsLeft = b - 1
	tw = Fn4468(m, t)
	a = m.M
	b = m.StepsLeft
	ih = m.G1
	if ih == 1 {
		aL = al
		bq = ed
		aM = 2
		goto e
	}
	ee = tw
	goto dV
dW:
	aC = ee
	goto c
dY:
	m.StepsLeft = b - 1
	Fn2388(m, t, 16795689)
	a = m.M
	b = m.StepsLeft
	ik = m.G1
	if ik == 1 {
		aL = al
		bq = ef
		aM = 3
		goto e
	}
	goto dZ
d0:
	base.Wasm_trap_unreachable()
	for {
	}
d2:
	eB = 4
	m.StepsLeft = b - 1
	in = Fn4447(m, t, eB, 16795689, 3505)
	a = m.M
	b = m.StepsLeft
	io = m.G1
	if io == 1 {
		aL = al
		bq = gI
		aM = eB
		goto e
	}
	eC = in
	goto d3
d4:
	tx = *(*float64)(unsafe.Add(a, uint32(eC+12)))
	aC = tx
	goto c
ar:
	aN = s + 44
	am = s + 36
	an = s + 32
	ao = s + 28
	goto as
at:
	m.StepsLeft = b - 1
	iC = Fn343(m, L, aK, aD, aN, am, an, ao)
	a = m.M
	b = m.StepsLeft
	iD = m.G1
	if iD == 1 {
		e = c
		f = aK
		g = L
		h = aN
		i = am
		j = an
		k = ao
		n = aD
		l = 8
		goto a
	}
	bA = iC
	goto au
av:
	iF = base.B2i32(bA == 0)
	if bA == 0 {
		bF = iF
		ap = L
		W = aN
		B = am
		o = an
		p = ao
		q = aD
		goto i
	}
	iG = *(*int32)(unsafe.Add(a, uint32(s)+32))
	iH = *(*int32)(unsafe.Add(a, uint32(s)+44))
	bB = iH
	bC = iG
	bD = s + 40
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn357(m, bB, bC, bD)
	a = m.M
	b = m.StepsLeft
	iJ = m.G1
	if iJ == 1 {
		e = c
		f = bB
		g = bC
		h = bD
		i = am
		j = an
		k = ao
		n = aD
		l = 9
		goto a
	}
	goto ay
az:
	bE = *(*int32)(unsafe.Add(a, uint32(s)+40))
	iL = base.B2i32(bE != 2)
	if bE != 2 {
		T = bE
		goto b
	}
	eD = bE
	eE = iL
	goto aA
aB:
	iN = *(*int32)(unsafe.Add(a, _consts[23]))
	aO = iN
	goto aC
aD:
	eF = iO
	goto aE
aF:
	iP = m.G1
	if base.B2i32(iP == 0)|base.B2i32(d == 10) != 0 {
		goto d9
	}
	c1 = aO
ea:
	iS = m.G1
	if iS == 0 {
		goto eb
	}
ec:
	c2 = c1
	goto aG
d9:
	m.StepsLeft = b - 1
	iQ = Fn6292(m, 16781005, 4)
	a = m.M
	b = m.StepsLeft
	iR = m.G1
	if iR == 1 {
		e = c
		f = aO
		g = ap
		h = W
		i = B
		j = o
		k = p
		n = q
		l = 10
		goto a
	}
	c1 = iQ
	goto ea
eb:
	*(*int32)(unsafe.Add(a, _consts[23])) = c1
	goto ec
aH:
	m.StepsLeft = b - 1
	iU = Fn6298(m, c2)
	a = m.M
	b = m.StepsLeft
	bG = iU
	goto aI
aJ:
	m.StepsLeft = b - 1
	iW = Fn3112(m, c, bG)
	a = m.M
	b = m.StepsLeft
	iX = m.G1
	if iX == 1 {
		e = c
		f = bG
		g = ap
		h = W
		i = B
		j = o
		k = p
		n = q
		l = 11
		goto a
	}
	C = iW
	goto aK
aL:
	bH = bG
	goto aM
aN:
	if bH != 0 {
		bK = bH
		aq = C
		D = W
		u = B
		goto j
	}
	i0 = *(*int32)(unsafe.Add(a, _consts[24]))
	aP = i0
	goto aO
aP:
	eG = i1
	goto aQ
aR:
	i2 = m.G1
	if base.B2i32(i2 == 0)|base.B2i32(d == 12) != 0 {
		goto ed
	}
	c3 = aP
ee:
	i5 = m.G1
	if i5 == 0 {
		goto ef
	}
eg:
	c4 = c3
	goto aS
ed:
	m.StepsLeft = b - 1
	i3 = Fn6292(m, 16826563, 3)
	a = m.M
	b = m.StepsLeft
	i4 = m.G1
	if i4 == 1 {
		e = c
		f = aP
		g = C
		h = W
		i = B
		j = o
		k = p
		n = q
		l = 12
		goto a
	}
	c3 = i3
	goto ee
ef:
	*(*int32)(unsafe.Add(a, _consts[24])) = c3
	goto eg
aT:
	m.StepsLeft = b - 1
	i7 = Fn6298(m, c4)
	a = m.M
	b = m.StepsLeft
	bI = i7
	goto aU
aV:
	m.StepsLeft = b - 1
	i9 = Fn3112(m, c, bI)
	a = m.M
	b = m.StepsLeft
	ja = m.G1
	if ja == 1 {
		e = c
		f = bI
		g = C
		h = W
		i = B
		j = o
		k = p
		n = q
		l = 13
		goto a
	}
	N = i9
	goto aW
aX:
	jc = base.B2i32(N == 2)
	if N == 2 {
		bK = N
		aq = C
		D = jc
		u = B
		goto j
	}
	jd = *(*int32)(unsafe.Add(a, _consts[25]))
	aQ = jd
	goto aY
aZ:
	eH = je
	goto a0
a1:
	jf = m.G1
	if base.B2i32(jf == 0)|base.B2i32(d == 14) != 0 {
		goto eh
	}
	c5 = aQ
ei:
	ji = m.G1
	if ji == 0 {
		goto ej
	}
ek:
	c6 = c5
	goto a2
eh:
	m.StepsLeft = b - 1
	jg = Fn6292(m, 16821289, 4)
	a = m.M
	b = m.StepsLeft
	jh = m.G1
	if jh == 1 {
		e = c
		f = N
		g = C
		h = aQ
		i = B
		j = o
		k = p
		n = q
		l = 14
		goto a
	}
	c5 = jg
	goto ei
ej:
	*(*int32)(unsafe.Add(a, _consts[25])) = c5
	goto ek
a3:
	m.StepsLeft = b - 1
	jk = Fn6298(m, c6)
	a = m.M
	b = m.StepsLeft
	bJ = jk
	goto a4
a5:
	m.StepsLeft = b - 1
	jm = Fn3112(m, c, bJ)
	a = m.M
	b = m.StepsLeft
	jn = m.G1
	if jn == 1 {
		e = c
		f = N
		g = C
		h = bJ
		i = B
		j = o
		k = p
		n = q
		l = 15
		goto a
	}
	ac = jm
	goto a6
a7:
	eI = base.B2i32(ac == 2)
	if ac == 2 {
		bK = N
		aq = C
		D = ac
		u = eI
		goto j
	}
	c7 = eI
	goto a8
a9:
	m.StepsLeft = b - 1
	jq = Fn385(m, ac, N, C, ab)
	a = m.M
	b = m.StepsLeft
	jr = m.G1
	if jr == 1 {
		e = c
		f = N
		g = C
		h = ac
		i = c7
		j = o
		k = p
		n = q
		l = 16
		goto a
	}
	aR = jq
	goto ba
bb:
	jt = base.B2i32(aR != 2)
	if aR != 2 {
		T = aR
		goto b
	}
	eJ = jt
	goto bc
bd:
	jv = *(*int32)(unsafe.Add(a, _consts[26]))
	aS = jv
	goto be
bf:
	eK = jw
	goto bg
bh:
	jx = m.G1
	if base.B2i32(jx == 0)|base.B2i32(d == 17) != 0 {
		goto el
	}
	c8 = aS
em:
	jA = m.G1
	if jA == 0 {
		goto en
	}
eo:
	c9 = c8
	goto bi
el:
	m.StepsLeft = b - 1
	jy = Fn6292(m, 16780943, 5)
	a = m.M
	b = m.StepsLeft
	jz = m.G1
	if jz == 1 {
		e = c
		f = aS
		g = aq
		h = D
		i = u
		j = o
		k = p
		n = q
		l = 17
		goto a
	}
	c8 = jy
	goto em
en:
	*(*int32)(unsafe.Add(a, _consts[26])) = c8
	goto eo
bj:
	m.StepsLeft = b - 1
	jC = Fn6298(m, c9)
	a = m.M
	b = m.StepsLeft
	bL = jC
	goto bk
bl:
	m.StepsLeft = b - 1
	jE = Fn3112(m, c, bL)
	a = m.M
	b = m.StepsLeft
	jF = m.G1
	if jF == 1 {
		e = c
		f = bL
		g = aq
		h = D
		i = u
		j = o
		k = p
		n = q
		l = 18
		goto a
	}
	ar = jE
	goto bm
bn:
	bM = bL
	goto bo
bp:
	if bM != 0 {
		e4 = bM
		P = ar
		goto bH
	}
	jI = *(*int32)(unsafe.Add(a, _consts[27]))
	aT = jI
	goto bq
br:
	eL = jJ
	goto bs
bt:
	jK = m.G1
	if base.B2i32(jK == 0)|base.B2i32(d == 19) != 0 {
		goto ep
	}
	da = aT
eq:
	jN = m.G1
	if jN == 0 {
		goto er
	}
es:
	db = da
	goto bu
ep:
	m.StepsLeft = b - 1
	jL = Fn6292(m, 16780944, 4)
	a = m.M
	b = m.StepsLeft
	jM = m.G1
	if jM == 1 {
		e = c
		f = aT
		g = ar
		h = D
		i = u
		j = o
		k = p
		n = q
		l = 19
		goto a
	}
	da = jL
	goto eq
er:
	*(*int32)(unsafe.Add(a, _consts[27])) = da
	goto es
bv:
	m.StepsLeft = b - 1
	jP = Fn6298(m, db)
	a = m.M
	b = m.StepsLeft
	bN = jP
	goto bw
bx:
	m.StepsLeft = b - 1
	jR = Fn3112(m, c, bN)
	a = m.M
	b = m.StepsLeft
	jS = m.G1
	if jS == 1 {
		e = c
		f = bN
		g = ar
		h = D
		i = u
		j = o
		k = p
		n = q
		l = 20
		goto a
	}
	Z = jR
	goto by
bz:
	eM = base.B2i32(Z == 2)
	if Z == 2 {
		bg = Z
		ay = eM
		E = D
		w = u
		goto k
	}
	dc = eM
	goto bA
bB:
	jV = m.G1
	if jV == 2 {
		goto et
	}
	eN = 0
	O = Z
	eO = r
eu:
	j3 = m.G1
	if j3 == 2 {
		goto ev
	}
	eP = r
ew:
	ka = m.G1
	if ka == 0 {
		goto ex
	}
	de = eN
	aU = eO
ey:
	kc = m.G1
	if kc == 0 {
		goto ez
	}
	bO = de
eA:
	kf = m.G1
	eY = 0
	if base.B2i32(kf == eY)|base.B2i32(eP == eY) != 0 {
		goto eB
	}
	e0 = bO
eC:
	aV = e0
h:
	ki = m.G1
	if ki == 0 {
		goto eD
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ks = m.G1
	if ks == 1 {
		e = c
		f = Z
		g = dc
		h = D
		i = u
		j = o
		k = p
		n = q
		l = 21
		goto a
	}
	dg = e1
	goto bC
et:
	jW = m.G2
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = jY - 12
	jZ = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(jZ)))
	j0 = *(*int32)(unsafe.Add(a, uint32(dd)))
	j1 = *(*int32)(unsafe.Add(a, uint32(dd)+8))
	j2 = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	eN = j2
	O = j0
	eO = j1
	goto eu
eE:
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = 0
	kl = m.G2
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = kn + 4
	ko = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(df))) = O
	*(*int32)(unsafe.Add(a, uint32(df)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(df)+8)) = aU
	kp = m.G2
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = kr + 12
	e1 = 0
	goto m
ev:
	j4 = m.G2
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = j6 - 4
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	eP = j9
	goto ew
ex:
	kb = m.G0
	eQ = kb - 16
	m.G0 = eQ
	de = base.B2i32(O == 0)
	aU = eQ
	goto ey
ez:
	if de != 0 {
		goto n
	}
	if O&3 != 0 {
		goto n
	}
	kd = *(*int32)(unsafe.Add(a, uint32(O)))
	eT = kd & 31
eF:
	eU = 0
	switch eT - 10 {
	case 0:
		aV = eU
		goto h
	default:
	case 5:
		goto eG
	case 11:
		goto eH
	}
eI:
	*(*int32)(unsafe.Add(a, uint32(aU))) = 1
	ke = *(*int32)(unsafe.Add(a, _consts[13]))
	bO = ke
	goto eA
n:
	eR = base.I32_rotl(O, int32(31))
	if int32(1)<<(uint(eR)%32)&43 != 0 {
		goto eJ
	}
	eS = 0
eK:
	if eS != 0 {
		goto eI
	}
	eT = O&1 | 20
	goto eF
eJ:
	eS = base.B2i32(uint32(eR) <= 5)
	goto eK
eG:
	eW = *(*int32)(unsafe.Add(a, uint32(O+12)))
	if eW&1 == 0 {
		aV = eU
		goto h
	}
	if uint32(eW) < 2 {
		goto eL
	}
	eX = 0
eM:
	aV = eX
	goto h
eH:
	if uint32(O) < 2 {
		goto eN
	}
	eV = 0
eO:
	aV = eV
	goto h
eN:
	eV = 6
	goto eO
eL:
	eX = 6
	goto eM
eB:
	eZ = 1
	m.StepsLeft = b - 1
	kg = Fn6978(m, O, bO, eZ, aU)
	a = m.M
	b = m.StepsLeft
	kh = m.G1
	if kh == eZ {
		goto eE
	}
	e0 = kg
	goto eC
eD:
	m.G0 = aU + 16
	e1 = aV
	goto m
bD:
	e2 = 15
	goto bE
bF:
	e3 = dg
	goto bG
bI:
	kv = *(*int32)(unsafe.Add(a, _consts[28]))
	aW = kv
	goto bJ
bK:
	e5 = kw
	goto bL
bM:
	kx = m.G1
	if base.B2i32(kx == 0)|base.B2i32(d == 22) != 0 {
		goto eP
	}
	dh = aW
eQ:
	kA = m.G1
	if kA == 0 {
		goto eR
	}
eS:
	di = dh
	goto bN
eP:
	m.StepsLeft = b - 1
	ky = Fn6292(m, 16838609, 5)
	a = m.M
	b = m.StepsLeft
	kz = m.G1
	if kz == 1 {
		e = c
		f = aW
		g = P
		h = D
		i = u
		j = o
		k = p
		n = q
		l = 22
		goto a
	}
	dh = ky
	goto eQ
eR:
	*(*int32)(unsafe.Add(a, _consts[28])) = dh
	goto eS
bO:
	m.StepsLeft = b - 1
	kC = Fn6298(m, di)
	a = m.M
	b = m.StepsLeft
	bP = kC
	goto bP
bQ:
	m.StepsLeft = b - 1
	kE = Fn3112(m, c, bP)
	a = m.M
	b = m.StepsLeft
	kF = m.G1
	if kF == 1 {
		e = c
		f = bP
		g = P
		h = D
		i = u
		j = o
		k = p
		n = q
		l = 23
		goto a
	}
	Q = kE
	goto bR
bS:
	e6 = base.B2i32(Q == 2)
	if Q == 2 {
		bg = Q
		ay = P
		E = e6
		w = u
		goto k
	}
	dj = e6
	goto bT
bU:
	e7 = 0
	kI = m.G1
	if kI == 2 {
		goto eT
	}
	bQ = 18624468
	bR = 16821267
	e8 = e7
eU:
	kQ = m.G1
	if kQ == 2 {
		goto eV
	}
	e9 = e7
eW:
	kX = m.G1
	if kX == 0 {
		goto eX
	}
	bS = e8
eY:
	kZ = m.G1
	if kZ == 0 {
		goto eZ
	}
	bT = bS
e0:
	k1 = m.G1
	fa = 0
	if base.B2i32(k1 == fa)|base.B2i32(e9 == fa) != 0 {
		goto e1
	}
	dl = bT
e2:
	k4 = m.G1
	if k4 == 0 {
		goto e3
	}
e4:
	fb = dl
e5:
	k5 = m.G1
	if k5 == 0 {
		goto e6
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	lf = m.G1
	if lf == 1 {
		e = c
		f = Q
		g = P
		h = dj
		i = u
		j = o
		k = p
		n = q
		l = 24
		goto a
	}
	dn = fc
	goto bV
eT:
	kJ = m.G2
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = kL - 12
	kM = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(kM)))
	kN = *(*int32)(unsafe.Add(a, uint32(dk)))
	kO = *(*int32)(unsafe.Add(a, uint32(dk)+4))
	kP = *(*int32)(unsafe.Add(a, uint32(dk)+8))
	bQ = kN
	bR = kO
	e8 = kP
	goto eU
e7:
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = 0
	k8 = m.G2
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = la + 4
	lb = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = bQ
	*(*int32)(unsafe.Add(a, uint32(dm)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(dm)+8)) = bT
	lc = m.G2
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = le + 12
	fc = 0
	goto o
eV:
	kR = m.G2
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = kT - 4
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	e9 = kW
	goto eW
eX:
	kY = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = kY
	goto eY
eZ:
	if bS != 0 {
		fb = bS
		goto e5
	}
	m.StepsLeft = b - 1
	k0 = Fn8202(m, bR)
	a = m.M
	b = m.StepsLeft
	bT = k0
	goto e0
e1:
	m.StepsLeft = b - 1
	k2 = Fn6292(m, bR, bT)
	a = m.M
	b = m.StepsLeft
	k3 = m.G1
	if k3 == 1 {
		goto e7
	}
	dl = k2
	goto e2
e3:
	*(*int32)(unsafe.Add(a, uint32(bQ))) = dl
	goto e4
e6:
	fc = fb
	goto o
bW:
	m.StepsLeft = b - 1
	lh = Fn6298(m, dn)
	a = m.M
	b = m.StepsLeft
	bU = lh
	goto bX
bY:
	m.StepsLeft = b - 1
	lj = Fn3112(m, c, bU)
	a = m.M
	b = m.StepsLeft
	lk = m.G1
	if lk == 1 {
		e = c
		f = Q
		g = P
		h = bU
		i = u
		j = o
		k = p
		n = q
		l = 25
		goto a
	}
	ad = lj
	goto bZ
b0:
	fd = base.B2i32(ad == 2)
	if ad == 2 {
		bg = Q
		ay = P
		E = ad
		w = fd
		goto k
	}
	do = fd
	goto b1
b2:
	ln = m.G1
	if ln == 2 {
		goto e8
	}
	ae = ad
	as = Q
	af = P
	fe = r
	at = ab
	ff = r
	aX = r
	aY = r
	aZ = r
	a0 = r
	br = float64(0)
e9:
	lC = m.G1
	if lC == 2 {
		goto fa
	}
	au = r
fb:
	lJ = m.G1
	if lJ == 0 {
		goto fc
	}
	x = fe
	bV = ff
fd:
	lL = m.G1
	if lL|bV != 0 {
		goto fe
	}
	av = as >> 1
ff:
	lP = m.G1
	if lP != 0 {
		goto fg
	}
	a1 = base.B2i32(af&1 == 0)
fh:
	lQ = m.G1
	if a1|lQ != 0 {
		goto fi
	}
	a2 = af >> 1
fj:
	lU = m.G1
	if base.B2i32(lU == 0)|base.B2i32(au == 2) != 0 {
		goto fk
	}
	cQ = br
fl:
	mH = m.G1
	if mH == 0 {
		goto fm
	}
	bW = at
	bX = a1
	bY = aX
	bZ = aY
	b0 = aZ
	b1 = a0
fn:
	mI = m.G1
	if base.B2i32(mI == 0)|base.B2i32(au == 3) != 0 {
		goto fo
	}
	dt = ae
fp:
	mL = m.G1
	if mL == 0 {
		goto fq
	}
	du = dt
	b2 = av
	dv = a2
fr:
	mO = m.G1
	if base.B2i32(mO == 0)|base.B2i32(au == 4) != 0 {
		goto fs
	}
ft:
	mQ = m.G1
	if mQ != 0 {
		goto fu
	}
	mR = *(*int32)(unsafe.Add(a, uint32(x)+24))
	fu = mR
fv:
	fv = fu
fw:
	mS = m.G1
	if mS == 0 {
		goto fx
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m2 = m.G1
	if m2 == 1 {
		e = c
		f = Q
		g = P
		h = ad
		i = do
		j = o
		k = p
		n = q
		l = 26
		goto a
	}
	bf = fw
	goto b3
e8:
	lo = m.G2
	lp = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = lq - 48
	lr = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(lr)))
	ls = *(*int32)(unsafe.Add(a, uint32(I)))
	lt = *(*int32)(unsafe.Add(a, uint32(I)+8))
	lu = *(*int32)(unsafe.Add(a, uint32(I)+12))
	lv = *(*int32)(unsafe.Add(a, uint32(I)+16))
	lw = *(*int32)(unsafe.Add(a, uint32(I)+20))
	ty = *(*float64)(unsafe.Add(a, uint32(I)+24))
	lx = *(*int32)(unsafe.Add(a, uint32(I)+32))
	ly = *(*int32)(unsafe.Add(a, uint32(I)+36))
	lz = *(*int32)(unsafe.Add(a, uint32(I)+40))
	lA = *(*int32)(unsafe.Add(a, uint32(I)+44))
	lB = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ae = ls
	as = lB
	af = lt
	fe = lv
	at = lu
	ff = lw
	aX = lx
	aY = ly
	aZ = lz
	a0 = lA
	br = ty
	goto e9
f:
	mT = m.G2
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	*(*int32)(unsafe.Add(a, uint32(mU))) = be
	mV = m.G2
	mW = m.G2
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	*(*int32)(unsafe.Add(a, uint32(mV))) = mX + 4
	mY = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(J))) = a5
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = a8
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = a9
	*(*float64)(unsafe.Add(a, uint32(J)+24)) = bt
	*(*int32)(unsafe.Add(a, uint32(J)+32)) = ba
	*(*int32)(unsafe.Add(a, uint32(J)+36)) = bb
	*(*int32)(unsafe.Add(a, uint32(J)+40)) = bc
	*(*int32)(unsafe.Add(a, uint32(J)+44)) = bd
	mZ = m.G2
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = m1 + 48
	fw = 0
	goto p
fa:
	lD = m.G2
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(lD))) = lF - 4
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	au = lI
	goto fb
fc:
	lK = m.G0
	fg = lK - 32
	m.G0 = fg
	x = fg
	bV = base.B2i32(as&1 == 0)
	goto fd
fe:
	lM = m.G1
	fh = 0
	if base.B2i32(lM == fh)|base.B2i32(au == fh) != 0 {
		goto fy
	}
	fi = as
fz:
	av = fi
	goto ff
fy:
	m.StepsLeft = b - 1
	lN = Fn4254(m, as)
	a = m.M
	b = m.StepsLeft
	lO = m.G1
	if lO == 1 {
		a5 = ae
		a6 = as
		a7 = af
		a8 = at
		a9 = bV
		ba = aX
		bb = aY
		bc = aZ
		bd = a0
		bt = br
		be = 0
		goto f
	}
	fi = lN
	goto fz
fg:
	a1 = bV
	goto fh
fi:
	lR = m.G1
	if base.B2i32(lR == 0)|base.B2i32(au == 1) != 0 {
		goto fA
	}
	fk = af
fB:
	a2 = fk
	goto fj
fA:
	m.StepsLeft = b - 1
	lS = Fn4254(m, af)
	a = m.M
	b = m.StepsLeft
	fj = 1
	lT = m.G1
	if lT == fj {
		a5 = ae
		a6 = av
		a7 = af
		a8 = at
		a9 = a1
		ba = aX
		bb = aY
		bc = aZ
		bd = a0
		bt = br
		be = fj
		goto f
	}
	fk = lS
	goto fB
fk:
	fl = 0
	lV = m.G1
	if lV == 2 {
		goto fC
	}
	v = at
	fm = fl
	aj = float64(0)
fD:
	l4 = m.G1
	if l4 == 2 {
		goto fE
	}
	aw = fl
fF:
	mb = m.G1
	if mb != 0 {
		goto fG
	}
	dq = base.B2i32(v == 0)
fH:
	mc = m.G1
	if mc == 0 {
		goto fI
	}
	dr = dq
fJ:
	me = m.G1
	fp = 0
	if base.B2i32(me == fp)|base.B2i32(aw == fp) != 0 {
		goto fK
	}
fL:
	mg = m.G1
	if mg == 0 {
		goto fM
	}
	fq = dr
fN:
	mh = m.G1
	if mh == 0 {
		goto fO
	}
	ax = fq
fP:
	mj = m.G1
	if mj == 0 {
		goto fQ
	}
fR:
	mk = m.G1
	if base.B2i32(mk == 0)|base.B2i32(aw == 1) != 0 {
		goto fS
	}
	eg = aj
fT:
	mm = m.G1
	if mm == 0 {
		goto fU
	}
	eh = eg
fV:
	mn = m.G1
	if base.B2i32(mn == 0)|base.B2i32(aw == 2) != 0 {
		goto fW
	}
	ei = eh
fX:
	mp = m.G1
	if mp == 0 {
		goto fY
	}
	ej = ei
fZ:
	mq = m.G1
	if base.B2i32(mq == 0)|base.B2i32(aw == 3) != 0 {
		goto f0
	}
f1:
	ms = m.G1
	if ms == 0 {
		goto f2
	}
	gJ = ej
f3:
	mt = m.G1
	if base.B2i32(mt == 0)|base.B2i32(aw == 4) != 0 {
		goto f4
	}
	ft = v
f5:
	mw = m.G1
	if mw == 0 {
		goto f6
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	mG = m.G1
	if mG == 1 {
		a5 = ae
		a6 = av
		a7 = a2
		a8 = at
		a9 = a1
		ba = aX
		bb = aY
		bc = aZ
		bd = a0
		bt = br
		be = 2
		goto f
	}
	cQ = aE
	goto fl
fC:
	lW = m.G2
	lX = m.G2
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int32)(unsafe.Add(a, uint32(lW))) = lY - 16
	lZ = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(lZ)))
	l2 = *(*int32)(unsafe.Add(a, uint32(dp)))
	l3 = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	tz = *(*float64)(unsafe.Add(a, uint32(dp)+8))
	v = l2
	fm = l3
	aj = tz
	goto fD
g:
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(my))) = a4
	mz = m.G2
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	*(*int32)(unsafe.Add(a, uint32(mz))) = mB + 4
	mC = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(mC)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = v
	*(*int32)(unsafe.Add(a, uint32(ds)+4)) = a3
	*(*float64)(unsafe.Add(a, uint32(ds)+8)) = bs
	mD = m.G2
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mD))) = mF + 16
	aE = float64(0)
	goto d
fE:
	l5 = m.G2
	l6 = m.G2
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = l7 - 4
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	aw = ma
	goto fF
fG:
	dq = fm
	goto fH
fI:
	if dq == 0 {
		goto f7
	}
f8:
	fn = 0
	fo = base.B2i32(v&1 == fn)
	if fo == fn {
		goto f9
	}
	dr = fo
	goto fJ
f7:
	md = base.B2i32(v&3 == 0)
	if v&3 == 0 {
		fq = md
		goto fN
	}
	goto f8
f9:
	aE = base.F64_convert_i32_s(v >> 1)
	goto d
fK:
	m.StepsLeft = b - 1
	Fn2388(m, v, 16795689)
	a = m.M
	b = m.StepsLeft
	mf = m.G1
	if mf == 1 {
		a3 = dr
		bs = aj
		a4 = 0
		goto g
	}
	goto fL
fM:
	base.Wasm_trap_unreachable()
	for {
	}
fO:
	mi = *(*int32)(unsafe.Add(a, uint32(v)))
	ax = mi&31 - 4
	goto fP
fQ:
	switch ax {
	case 0:
		goto ga
	case 1:
		ej = aj
		goto fZ
	default:
		gJ = aj
		goto f3
	case 6:
	case 11:
		eh = aj
		goto fV
	}
	goto fR
ga:
	tA = *(*float64)(unsafe.Add(a, uint32(v+12)))
	aE = tA
	goto d
fS:
	m.StepsLeft = b - 1
	tB = Fn1650(m, v)
	a = m.M
	b = m.StepsLeft
	fr = 1
	ml = m.G1
	if ml == fr {
		a3 = ax
		bs = aj
		a4 = fr
		goto g
	}
	eg = tB
	goto fT
fU:
	aE = eg
	goto d
fW:
	m.StepsLeft = b - 1
	tC = Fn4468(m, v)
	a = m.M
	b = m.StepsLeft
	mo = m.G1
	if mo == 1 {
		a3 = ax
		bs = eh
		a4 = 2
		goto g
	}
	ei = tC
	goto fX
fY:
	aE = ei
	goto d
f0:
	m.StepsLeft = b - 1
	Fn2388(m, v, 16795689)
	a = m.M
	b = m.StepsLeft
	mr = m.G1
	if mr == 1 {
		a3 = ax
		bs = ej
		a4 = 3
		goto g
	}
	goto f1
f2:
	base.Wasm_trap_unreachable()
	for {
	}
f4:
	fs = 4
	m.StepsLeft = b - 1
	mu = Fn4447(m, v, fs, 16795689, 3505)
	a = m.M
	b = m.StepsLeft
	mv = m.G1
	if mv == 1 {
		a3 = ax
		bs = gJ
		a4 = fs
		goto g
	}
	ft = mu
	goto f5
f6:
	tD = *(*float64)(unsafe.Add(a, uint32(ft+12)))
	aE = tD
	goto d
fm:
	bW = x + 28
	bX = x + 20
	bY = x + 16
	bZ = x + 12
	b0 = x + 8
	b1 = x + 4
	goto fn
fo:
	m.StepsLeft = b - 1
	mJ = Fn346(m, ae, av, a2, cQ, bW, bX, bY, bZ, b0, b1)
	a = m.M
	b = m.StepsLeft
	mK = m.G1
	if mK == 1 {
		a5 = ae
		a6 = av
		a7 = a2
		a8 = bW
		a9 = bX
		ba = bY
		bb = bZ
		bc = b0
		bd = b1
		bt = cQ
		be = 3
		goto f
	}
	dt = mJ
	goto fp
fq:
	if dt == 0 {
		fv = 2
		goto fw
	}
	mM = *(*int32)(unsafe.Add(a, uint32(x)+8))
	mN = *(*int32)(unsafe.Add(a, uint32(x)+28))
	du = mN
	b2 = mM
	dv = x + 24
	goto fr
fs:
	m.StepsLeft = b - 1
	Fn357(m, du, b2, dv)
	a = m.M
	b = m.StepsLeft
	mP = m.G1
	if mP == 1 {
		a5 = du
		a6 = b2
		a7 = dv
		a8 = bW
		a9 = bX
		ba = bY
		bb = bZ
		bc = b0
		bd = b1
		bt = cQ
		be = 4
		goto f
	}
	goto ft
fu:
	fu = b2
	goto fv
fx:
	m.G0 = x + 32
	fw = fv
	goto p
b4:
	m4 = base.B2i32(bf != 2)
	if bf != 2 {
		T = bf
		goto b
	}
	fx = m4
	goto b5
b6:
	fy = 0
	m6 = m.G1
	if m6 == 2 {
		goto gb
	}
	b3 = 18624472
	b4 = 16780944
	fz = fy
gc:
	ne = m.G1
	if ne == 2 {
		goto gd
	}
	fA = fy
ge:
	nl = m.G1
	if nl == 0 {
		goto gf
	}
	b5 = fz
gg:
	nn = m.G1
	if nn == 0 {
		goto gh
	}
	b6 = b5
gi:
	np = m.G1
	fB = 0
	if base.B2i32(np == fB)|base.B2i32(fA == fB) != 0 {
		goto gj
	}
	dx = b6
gk:
	ns = m.G1
	if ns == 0 {
		goto gl
	}
gm:
	fC = dx
gn:
	nt = m.G1
	if nt == 0 {
		goto gp
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	nD = m.G1
	if nD == 1 {
		e = c
		f = bg
		g = ay
		h = E
		i = w
		j = o
		k = p
		n = q
		l = 27
		goto a
	}
	dz = fD
	goto b7
gb:
	m7 = m.G2
	m8 = m.G2
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	*(*int32)(unsafe.Add(a, uint32(m7))) = m9 - 12
	na = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(na)))
	nb = *(*int32)(unsafe.Add(a, uint32(dw)))
	nc = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	nd = *(*int32)(unsafe.Add(a, uint32(dw)+8))
	b3 = nb
	b4 = nc
	fz = nd
	goto gc
gq:
	nu = m.G2
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	*(*int32)(unsafe.Add(a, uint32(nv))) = 0
	nw = m.G2
	nx = m.G2
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	*(*int32)(unsafe.Add(a, uint32(nw))) = ny + 4
	nz = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(nz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = b3
	*(*int32)(unsafe.Add(a, uint32(dy)+4)) = b4
	*(*int32)(unsafe.Add(a, uint32(dy)+8)) = b6
	nA = m.G2
	nB = m.G2
	nC = *(*int32)(unsafe.Add(a, uint32(nB)))
	*(*int32)(unsafe.Add(a, uint32(nA))) = nC + 12
	fD = 0
	goto q
gd:
	nf = m.G2
	ng = m.G2
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	*(*int32)(unsafe.Add(a, uint32(nf))) = nh - 4
	ni = m.G2
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	fA = nk
	goto ge
gf:
	nm = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = nm
	goto gg
gh:
	if b5 != 0 {
		fC = b5
		goto gn
	}
	m.StepsLeft = b - 1
	no = Fn8202(m, b4)
	a = m.M
	b = m.StepsLeft
	b6 = no
	goto gi
gj:
	m.StepsLeft = b - 1
	nq = Fn6292(m, b4, b6)
	a = m.M
	b = m.StepsLeft
	nr = m.G1
	if nr == 1 {
		goto gq
	}
	dx = nq
	goto gk
gl:
	*(*int32)(unsafe.Add(a, uint32(b3))) = dx
	goto gm
gp:
	fD = fC
	goto q
b8:
	m.StepsLeft = b - 1
	nF = Fn6298(m, dz)
	a = m.M
	b = m.StepsLeft
	b7 = nF
	goto b9
ca:
	m.StepsLeft = b - 1
	nH = Fn3112(m, c, b7)
	a = m.M
	b = m.StepsLeft
	nI = m.G1
	if nI == 1 {
		e = c
		f = b7
		g = ay
		h = E
		i = w
		j = o
		k = p
		n = q
		l = 28
		goto a
	}
	bh = nH
	goto cb
cc:
	az = ay
	goto cd
ce:
	fE = nJ
	goto cf
cg:
	nL = m.G1
	if base.B2i32(nL == 0)|base.B2i32(d == 29) != 0 {
		goto gr
	}
	dD = bh
gs:
	ok = m.G1
	if ok == 0 {
		goto gt
	}
	cc = dD
gu:
	om = m.G1
	if base.B2i32(om == 0)|base.B2i32(d == 30) != 0 {
		goto gv
	}
	aa = cc
gw:
	op = m.G1
	if op == 0 {
		goto gx
	}
	dE = az
gy:
	oq = m.G1
	if base.B2i32(oq == 0)|base.B2i32(d == 31) != 0 {
		goto gz
	}
	dI = dE
gA:
	if dI != 0 {
		goto gB
	}
	fW = aa
gC:
	oY = m.G1
	if oY != 0 {
		goto gD
	}
	fX = fW
gE:
	R = fX
	dJ = dI
	goto ch
gr:
	fF = 0
	nM = m.G1
	if nM == 2 {
		goto gF
	}
	b8 = 18624476
	b9 = 16780943
	fG = fF
gG:
	nU = m.G1
	if nU == 2 {
		goto gH
	}
	fH = fF
gI:
	n1 = m.G1
	if n1 == 0 {
		goto gJ
	}
	ca = fG
gK:
	n3 = m.G1
	if n3 == 0 {
		goto gL
	}
	cb = ca
gM:
	n5 = m.G1
	fI = 0
	if base.B2i32(n5 == fI)|base.B2i32(fH == fI) != 0 {
		goto gN
	}
	dB = cb
gO:
	n8 = m.G1
	if n8 == 0 {
		goto gP
	}
gQ:
	fJ = dB
gR:
	n9 = m.G1
	if n9 == 0 {
		goto gS
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	oj = m.G1
	if oj == 1 {
		e = c
		f = bh
		g = az
		h = E
		i = w
		j = o
		k = p
		n = q
		l = 29
		goto a
	}
	dD = fK
	goto gs
gF:
	nN = m.G2
	nO = m.G2
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	*(*int32)(unsafe.Add(a, uint32(nN))) = nP - 12
	nQ = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(nQ)))
	nR = *(*int32)(unsafe.Add(a, uint32(dA)))
	nS = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	nT = *(*int32)(unsafe.Add(a, uint32(dA)+8))
	b8 = nR
	b9 = nS
	fG = nT
	goto gG
gT:
	oa = m.G2
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	*(*int32)(unsafe.Add(a, uint32(ob))) = 0
	oc = m.G2
	od = m.G2
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	*(*int32)(unsafe.Add(a, uint32(oc))) = oe + 4
	of = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(of)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = b8
	*(*int32)(unsafe.Add(a, uint32(dC)+4)) = b9
	*(*int32)(unsafe.Add(a, uint32(dC)+8)) = cb
	og = m.G2
	oh = m.G2
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	*(*int32)(unsafe.Add(a, uint32(og))) = oi + 12
	fK = 0
	goto r
gH:
	nV = m.G2
	nW = m.G2
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	*(*int32)(unsafe.Add(a, uint32(nV))) = nX - 4
	nY = m.G2
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	fH = n0
	goto gI
gJ:
	n2 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = n2
	goto gK
gL:
	if ca != 0 {
		fJ = ca
		goto gR
	}
	m.StepsLeft = b - 1
	n4 = Fn8202(m, b9)
	a = m.M
	b = m.StepsLeft
	cb = n4
	goto gM
gN:
	m.StepsLeft = b - 1
	n6 = Fn6292(m, b9, cb)
	a = m.M
	b = m.StepsLeft
	n7 = m.G1
	if n7 == 1 {
		goto gT
	}
	dB = n6
	goto gO
gP:
	*(*int32)(unsafe.Add(a, uint32(b8))) = dB
	goto gQ
gS:
	fK = fJ
	goto r
gt:
	m.StepsLeft = b - 1
	ol = Fn6298(m, dD)
	a = m.M
	b = m.StepsLeft
	cc = ol
	goto gu
gv:
	m.StepsLeft = b - 1
	on = Fn3112(m, c, cc)
	a = m.M
	b = m.StepsLeft
	oo = m.G1
	if oo == 1 {
		e = c
		f = cc
		g = az
		h = E
		i = w
		j = o
		k = p
		n = q
		l = 30
		goto a
	}
	aa = on
	goto gw
gx:
	fL = base.B2i32(aa == 2)
	if aa == 2 {
		bm = aa
		aA = fL
		X = E
		F = w
		goto l
	}
	dE = fL
	goto gy
gz:
	dF = 0
	or = m.G1
	if or == 2 {
		goto gU
	}
	bi = aa
	bj = 15
	fM = dF
gV:
	oz = m.G1
	if oz == 2 {
		goto gW
	}
	fN = dF
gX:
	oG = m.G1
	if oG == 0 {
		goto gY
	}
	bk = fM
	fP = dF
gZ:
	oI = m.G1
	if oI == 0 {
		goto g0
	}
	cd = bj
g1:
	oK = m.G1
	fR = 0
	if base.B2i32(oK == fR)|base.B2i32(fN == fR) != 0 {
		goto g2
	}
	fT = cd
g3:
	fU = fT
g4:
	oN = m.G1
	if oN == 0 {
		goto g5
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	oX = m.G1
	if oX == 1 {
		e = c
		f = aa
		g = dE
		h = E
		i = w
		j = o
		k = p
		n = q
		l = 31
		goto a
	}
	dI = fV
	goto gA
gU:
	os = m.G2
	ot = m.G2
	ou = *(*int32)(unsafe.Add(a, uint32(ot)))
	*(*int32)(unsafe.Add(a, uint32(os))) = ou - 12
	ov = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(ov)))
	ow = *(*int32)(unsafe.Add(a, uint32(dG)))
	ox = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	oy = *(*int32)(unsafe.Add(a, uint32(dG)+8))
	bi = ow
	bj = ox
	fM = oy
	goto gV
g6:
	oO = m.G2
	oP = *(*int32)(unsafe.Add(a, uint32(oO)))
	*(*int32)(unsafe.Add(a, uint32(oP))) = 0
	oQ = m.G2
	oR = m.G2
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	*(*int32)(unsafe.Add(a, uint32(oQ))) = oS + 4
	oT = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(oT)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = bi
	*(*int32)(unsafe.Add(a, uint32(dH)+4)) = cd
	*(*int32)(unsafe.Add(a, uint32(dH)+8)) = bk
	oU = m.G2
	oV = m.G2
	oW = *(*int32)(unsafe.Add(a, uint32(oV)))
	*(*int32)(unsafe.Add(a, uint32(oU))) = oW + 12
	fV = 0
	goto s
gW:
	oA = m.G2
	oB = m.G2
	oC = *(*int32)(unsafe.Add(a, uint32(oB)))
	*(*int32)(unsafe.Add(a, uint32(oA))) = oC - 4
	oD = m.G2
	oE = *(*int32)(unsafe.Add(a, uint32(oD)))
	oF = *(*int32)(unsafe.Add(a, uint32(oE)))
	fN = oF
	goto gX
gY:
	oH = m.G0
	fO = oH - 16
	m.G0 = fO
	bk = fO
	fP = base.B2i32(bi&bj&1 == 0)
	goto gZ
g0:
	if uint32(bi^bj) < 2 {
		goto g7
	}
	fQ = 0
g8:
	if fP == 0 {
		fU = fQ
		goto g4
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = bj
	oJ = *(*int32)(unsafe.Add(a, _consts[13]))
	cd = oJ
	goto g1
g7:
	fQ = 6
	goto g8
g2:
	fS = 1
	m.StepsLeft = b - 1
	oL = Fn6978(m, bi, cd, fS, bk)
	a = m.M
	b = m.StepsLeft
	oM = m.G1
	if oM == fS {
		goto g6
	}
	fT = oL
	goto g3
g5:
	m.G0 = bk + 16
	fV = fU
	goto s
gB:
	fW = 1
	goto gC
gD:
	fX = aa
	goto gE
ci:
	fY = 0
	o0 = m.G1
	if o0 == 2 {
		goto g9
	}
	ce = 18624480
	cf = 16921554
	fZ = fY
ha:
	o8 = m.G1
	if o8 == 2 {
		goto hb
	}
	f0 = fY
hc:
	pf = m.G1
	if pf == 0 {
		goto hd
	}
	cg = fZ
he:
	ph = m.G1
	if ph == 0 {
		goto hf
	}
	ch = cg
hg:
	pj = m.G1
	f1 = 0
	if base.B2i32(pj == f1)|base.B2i32(f0 == f1) != 0 {
		goto hh
	}
	dL = ch
hi:
	pm = m.G1
	if pm == 0 {
		goto hj
	}
hk:
	f2 = dL
hl:
	pn = m.G1
	if pn == 0 {
		goto hm
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	px = m.G1
	if px == 1 {
		e = c
		f = R
		g = dJ
		h = E
		i = w
		j = o
		k = p
		n = q
		l = 32
		goto a
	}
	dN = f3
	goto cj
g9:
	o1 = m.G2
	o2 = m.G2
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	*(*int32)(unsafe.Add(a, uint32(o1))) = o3 - 12
	o4 = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(o4)))
	o5 = *(*int32)(unsafe.Add(a, uint32(dK)))
	o6 = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	o7 = *(*int32)(unsafe.Add(a, uint32(dK)+8))
	ce = o5
	cf = o6
	fZ = o7
	goto ha
hn:
	po = m.G2
	pp = *(*int32)(unsafe.Add(a, uint32(po)))
	*(*int32)(unsafe.Add(a, uint32(pp))) = 0
	pq = m.G2
	pr = m.G2
	ps = *(*int32)(unsafe.Add(a, uint32(pr)))
	*(*int32)(unsafe.Add(a, uint32(pq))) = ps + 4
	pt = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(pt)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = ce
	*(*int32)(unsafe.Add(a, uint32(dM)+4)) = cf
	*(*int32)(unsafe.Add(a, uint32(dM)+8)) = ch
	pu = m.G2
	pv = m.G2
	pw = *(*int32)(unsafe.Add(a, uint32(pv)))
	*(*int32)(unsafe.Add(a, uint32(pu))) = pw + 12
	f3 = 0
	goto t
hb:
	o9 = m.G2
	pa = m.G2
	pb = *(*int32)(unsafe.Add(a, uint32(pa)))
	*(*int32)(unsafe.Add(a, uint32(o9))) = pb - 4
	pc = m.G2
	pd = *(*int32)(unsafe.Add(a, uint32(pc)))
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	f0 = pe
	goto hc
hd:
	pg = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = pg
	goto he
hf:
	if cg != 0 {
		f2 = cg
		goto hl
	}
	m.StepsLeft = b - 1
	pi = Fn8202(m, cf)
	a = m.M
	b = m.StepsLeft
	ch = pi
	goto hg
hh:
	m.StepsLeft = b - 1
	pk = Fn6292(m, cf, ch)
	a = m.M
	b = m.StepsLeft
	pl = m.G1
	if pl == 1 {
		goto hn
	}
	dL = pk
	goto hi
hj:
	*(*int32)(unsafe.Add(a, uint32(ce))) = dL
	goto hk
hm:
	f3 = f2
	goto t
ck:
	m.StepsLeft = b - 1
	pz = Fn6298(m, dN)
	a = m.M
	b = m.StepsLeft
	ci = pz
	goto cl
cm:
	m.StepsLeft = b - 1
	pB = Fn3112(m, c, ci)
	a = m.M
	b = m.StepsLeft
	pC = m.G1
	if pC == 1 {
		e = c
		f = R
		g = ci
		h = E
		i = w
		j = o
		k = p
		n = q
		l = 33
		goto a
	}
	S = pB
	goto cn
co:
	f4 = base.B2i32(S == 2)
	if S == 2 {
		bm = R
		aA = S
		X = f4
		F = w
		goto l
	}
	dO = f4
	goto cp
cq:
	f5 = 0
	pF = m.G1
	if pF == 2 {
		goto ho
	}
	cj = 18624484
	ck = 16821289
	f6 = f5
hp:
	pN = m.G1
	if pN == 2 {
		goto hq
	}
	f7 = f5
hr:
	pU = m.G1
	if pU == 0 {
		goto hs
	}
	cl = f6
ht:
	pW = m.G1
	if pW == 0 {
		goto hu
	}
	cm = cl
hv:
	pY = m.G1
	f8 = 0
	if base.B2i32(pY == f8)|base.B2i32(f7 == f8) != 0 {
		goto hw
	}
	dQ = cm
hx:
	p1 = m.G1
	if p1 == 0 {
		goto hy
	}
hz:
	f9 = dQ
hA:
	p2 = m.G1
	if p2 == 0 {
		goto hB
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	qc = m.G1
	if qc == 1 {
		e = c
		f = R
		g = S
		h = dO
		i = w
		j = o
		k = p
		n = q
		l = 34
		goto a
	}
	dS = ga
	goto cr
ho:
	pG = m.G2
	pH = m.G2
	pI = *(*int32)(unsafe.Add(a, uint32(pH)))
	*(*int32)(unsafe.Add(a, uint32(pG))) = pI - 12
	pJ = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(pJ)))
	pK = *(*int32)(unsafe.Add(a, uint32(dP)))
	pL = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	pM = *(*int32)(unsafe.Add(a, uint32(dP)+8))
	cj = pK
	ck = pL
	f6 = pM
	goto hp
hC:
	p3 = m.G2
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)))
	*(*int32)(unsafe.Add(a, uint32(p4))) = 0
	p5 = m.G2
	p6 = m.G2
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)))
	*(*int32)(unsafe.Add(a, uint32(p5))) = p7 + 4
	p8 = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(p8)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = cj
	*(*int32)(unsafe.Add(a, uint32(dR)+4)) = ck
	*(*int32)(unsafe.Add(a, uint32(dR)+8)) = cm
	p9 = m.G2
	qa = m.G2
	qb = *(*int32)(unsafe.Add(a, uint32(qa)))
	*(*int32)(unsafe.Add(a, uint32(p9))) = qb + 12
	ga = 0
	goto u
hq:
	pO = m.G2
	pP = m.G2
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)))
	*(*int32)(unsafe.Add(a, uint32(pO))) = pQ - 4
	pR = m.G2
	pS = *(*int32)(unsafe.Add(a, uint32(pR)))
	pT = *(*int32)(unsafe.Add(a, uint32(pS)))
	f7 = pT
	goto hr
hs:
	pV = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = pV
	goto ht
hu:
	if cl != 0 {
		f9 = cl
		goto hA
	}
	m.StepsLeft = b - 1
	pX = Fn8202(m, ck)
	a = m.M
	b = m.StepsLeft
	cm = pX
	goto hv
hw:
	m.StepsLeft = b - 1
	pZ = Fn6292(m, ck, cm)
	a = m.M
	b = m.StepsLeft
	p0 = m.G1
	if p0 == 1 {
		goto hC
	}
	dQ = pZ
	goto hx
hy:
	*(*int32)(unsafe.Add(a, uint32(cj))) = dQ
	goto hz
hB:
	ga = f9
	goto u
cs:
	m.StepsLeft = b - 1
	qe = Fn6298(m, dS)
	a = m.M
	b = m.StepsLeft
	cn = qe
	goto ct
cu:
	m.StepsLeft = b - 1
	qg = Fn3112(m, c, cn)
	a = m.M
	b = m.StepsLeft
	qh = m.G1
	if qh == 1 {
		e = c
		f = R
		g = S
		h = cn
		i = w
		j = o
		k = p
		n = q
		l = 35
		goto a
	}
	ag = qg
	goto cv
cw:
	gb = base.B2i32(ag == 2)
	if ag == 2 {
		bm = R
		aA = S
		X = ag
		F = gb
		goto l
	}
	dT = gb
	goto cx
cy:
	gc = 1
	m.StepsLeft = b - 1
	qk = Fn390(m, ag, S, R, gc, ab)
	a = m.M
	b = m.StepsLeft
	ql = m.G1
	if ql == gc {
		e = c
		f = R
		g = S
		h = ag
		i = dT
		j = o
		k = p
		n = q
		l = 36
		goto a
	}
	bl = qk
	goto cz
cA:
	qn = base.B2i32(bl != 2)
	if bl != 2 {
		T = bl
		goto b
	}
	gd = qn
	goto cB
cC:
	ge = 0
	qp = m.G1
	if qp == 2 {
		goto hD
	}
	co = 18624488
	cp = 16780944
	gf = ge
hE:
	qx = m.G1
	if qx == 2 {
		goto hF
	}
	gg = ge
hG:
	qE = m.G1
	if qE == 0 {
		goto hH
	}
	cq = gf
hI:
	qG = m.G1
	if qG == 0 {
		goto hJ
	}
	cr = cq
hK:
	qI = m.G1
	gh = 0
	if base.B2i32(qI == gh)|base.B2i32(gg == gh) != 0 {
		goto hL
	}
	dV = cr
hM:
	qL = m.G1
	if qL == 0 {
		goto hN
	}
hO:
	gi = dV
hP:
	qM = m.G1
	if qM == 0 {
		goto hQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	qW = m.G1
	if qW == 1 {
		e = c
		f = bm
		g = aA
		h = X
		i = F
		j = o
		k = p
		n = q
		l = 37
		goto a
	}
	dX = gj
	goto cD
hD:
	qq = m.G2
	qr = m.G2
	qs = *(*int32)(unsafe.Add(a, uint32(qr)))
	*(*int32)(unsafe.Add(a, uint32(qq))) = qs - 12
	qt = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(qt)))
	qu = *(*int32)(unsafe.Add(a, uint32(dU)))
	qv = *(*int32)(unsafe.Add(a, uint32(dU)+4))
	qw = *(*int32)(unsafe.Add(a, uint32(dU)+8))
	co = qu
	cp = qv
	gf = qw
	goto hE
hR:
	qN = m.G2
	qO = *(*int32)(unsafe.Add(a, uint32(qN)))
	*(*int32)(unsafe.Add(a, uint32(qO))) = 0
	qP = m.G2
	qQ = m.G2
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	*(*int32)(unsafe.Add(a, uint32(qP))) = qR + 4
	qS = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(qS)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = co
	*(*int32)(unsafe.Add(a, uint32(dW)+4)) = cp
	*(*int32)(unsafe.Add(a, uint32(dW)+8)) = cr
	qT = m.G2
	qU = m.G2
	qV = *(*int32)(unsafe.Add(a, uint32(qU)))
	*(*int32)(unsafe.Add(a, uint32(qT))) = qV + 12
	gj = 0
	goto v
hF:
	qy = m.G2
	qz = m.G2
	qA = *(*int32)(unsafe.Add(a, uint32(qz)))
	*(*int32)(unsafe.Add(a, uint32(qy))) = qA - 4
	qB = m.G2
	qC = *(*int32)(unsafe.Add(a, uint32(qB)))
	qD = *(*int32)(unsafe.Add(a, uint32(qC)))
	gg = qD
	goto hG
hH:
	qF = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = qF
	goto hI
hJ:
	if cq != 0 {
		gi = cq
		goto hP
	}
	m.StepsLeft = b - 1
	qH = Fn8202(m, cp)
	a = m.M
	b = m.StepsLeft
	cr = qH
	goto hK
hL:
	m.StepsLeft = b - 1
	qJ = Fn6292(m, cp, cr)
	a = m.M
	b = m.StepsLeft
	qK = m.G1
	if qK == 1 {
		goto hR
	}
	dV = qJ
	goto hM
hN:
	*(*int32)(unsafe.Add(a, uint32(co))) = dV
	goto hO
hQ:
	gj = gi
	goto v
cE:
	m.StepsLeft = b - 1
	qY = Fn6298(m, dX)
	a = m.M
	b = m.StepsLeft
	cs = qY
	goto cF
cG:
	m.StepsLeft = b - 1
	q0 = Fn3112(m, c, cs)
	a = m.M
	b = m.StepsLeft
	q1 = m.G1
	if q1 == 1 {
		e = c
		f = cs
		g = aA
		h = X
		i = F
		j = o
		k = p
		n = q
		l = 38
		goto a
	}
	bn = q0
	goto cH
cI:
	ct = cs
	goto cJ
cK:
	if ct != 0 {
		gs = ct
		cA = bn
		cB = X
		goto cU
	}
	bo = 2
	goto cL
cM:
	gk = 0
	q5 = m.G1
	if q5 == 2 {
		goto hS
	}
	cu = 18624492
	cv = 16780943
	gl = gk
hT:
	rd = m.G1
	if rd == 2 {
		goto hU
	}
	gm = gk
hV:
	rk = m.G1
	if rk == 0 {
		goto hW
	}
	cw = gl
hX:
	rm = m.G1
	if rm == 0 {
		goto hY
	}
	cx = cw
hZ:
	ro = m.G1
	gn = 0
	if base.B2i32(ro == gn)|base.B2i32(gm == gn) != 0 {
		goto h0
	}
	dZ = cx
h1:
	rr = m.G1
	if rr == 0 {
		goto h2
	}
h3:
	gp = dZ
h4:
	rs = m.G1
	if rs == 0 {
		goto h5
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	rC = m.G1
	if rC == 1 {
		e = c
		f = bo
		g = bn
		h = X
		i = F
		j = o
		k = p
		n = q
		l = 39
		goto a
	}
	d1 = gq
	goto cN
hS:
	q6 = m.G2
	q7 = m.G2
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)))
	*(*int32)(unsafe.Add(a, uint32(q6))) = q8 - 12
	q9 = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(q9)))
	ra = *(*int32)(unsafe.Add(a, uint32(dY)))
	rb = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	rc = *(*int32)(unsafe.Add(a, uint32(dY)+8))
	cu = ra
	cv = rb
	gl = rc
	goto hT
h6:
	rt = m.G2
	ru = *(*int32)(unsafe.Add(a, uint32(rt)))
	*(*int32)(unsafe.Add(a, uint32(ru))) = 0
	rv = m.G2
	rw = m.G2
	rx = *(*int32)(unsafe.Add(a, uint32(rw)))
	*(*int32)(unsafe.Add(a, uint32(rv))) = rx + 4
	ry = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(ry)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = cu
	*(*int32)(unsafe.Add(a, uint32(d0)+4)) = cv
	*(*int32)(unsafe.Add(a, uint32(d0)+8)) = cx
	rz = m.G2
	rA = m.G2
	rB = *(*int32)(unsafe.Add(a, uint32(rA)))
	*(*int32)(unsafe.Add(a, uint32(rz))) = rB + 12
	gq = 0
	goto w
hU:
	re = m.G2
	rf = m.G2
	rg = *(*int32)(unsafe.Add(a, uint32(rf)))
	*(*int32)(unsafe.Add(a, uint32(re))) = rg - 4
	rh = m.G2
	ri = *(*int32)(unsafe.Add(a, uint32(rh)))
	rj = *(*int32)(unsafe.Add(a, uint32(ri)))
	gm = rj
	goto hV
hW:
	rl = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = rl
	goto hX
hY:
	if cw != 0 {
		gp = cw
		goto h4
	}
	m.StepsLeft = b - 1
	rn = Fn8202(m, cv)
	a = m.M
	b = m.StepsLeft
	cx = rn
	goto hZ
h0:
	m.StepsLeft = b - 1
	rp = Fn6292(m, cv, cx)
	a = m.M
	b = m.StepsLeft
	rq = m.G1
	if rq == 1 {
		goto h6
	}
	dZ = rp
	goto h1
h2:
	*(*int32)(unsafe.Add(a, uint32(cu))) = dZ
	goto h3
h5:
	gq = gp
	goto w
cO:
	m.StepsLeft = b - 1
	rE = Fn6298(m, d1)
	a = m.M
	b = m.StepsLeft
	cy = rE
	goto cP
cQ:
	m.StepsLeft = b - 1
	rG = Fn3112(m, c, cy)
	a = m.M
	b = m.StepsLeft
	rH = m.G1
	if rH == 1 {
		e = c
		f = bo
		g = cy
		h = X
		i = F
		j = o
		k = p
		n = q
		l = 40
		goto a
	}
	cz = rG
	goto cR
cS:
	rJ = base.B2i32(cz == 2)
	if cz == 2 {
		T = bo
		goto b
	}
	gr = rJ
	goto cT
cV:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 3
	cC = s + 16
	goto cW
cX:
	gt = 1
	m.StepsLeft = b - 1
	rM = Fn6978(m, cA, 45, gt, cC)
	a = m.M
	b = m.StepsLeft
	rN = m.G1
	if rN == gt {
		e = c
		f = cC
		g = cA
		h = cB
		i = F
		j = o
		k = p
		n = q
		l = 41
		goto a
	}
	cD = rM
	goto cY
cZ:
	*(*int32)(unsafe.Add(a, uint32(s))) = 15
	cE = 2
	goto c0
c1:
	gu = 1
	m.StepsLeft = b - 1
	rQ = Fn6978(m, cD, 37, gu, s)
	a = m.M
	b = m.StepsLeft
	rR = m.G1
	if rR == gu {
		e = c
		f = cE
		g = cD
		h = cB
		i = F
		j = o
		k = p
		n = q
		l = 42
		goto a
	}
	Y = rQ
	goto c2
c3:
	rT = base.B2i32(Y == 2)
	if Y == 2 {
		T = cE
		goto b
	}
	bp = 2
	d2 = rT
	goto c4
c5:
	gv = 0
	rV = m.G1
	if rV == 2 {
		goto h7
	}
	cF = 18624496
	cG = 16921063
	gw = gv
h8:
	r3 = m.G1
	if r3 == 2 {
		goto h9
	}
	gx = gv
ia:
	sa = m.G1
	if sa == 0 {
		goto ib
	}
	cH = gw
ic:
	sc = m.G1
	if sc == 0 {
		goto id
	}
	cI = cH
ie:
	se = m.G1
	gy = 0
	if base.B2i32(se == gy)|base.B2i32(gx == gy) != 0 {
		goto ig
	}
	d4 = cI
ih:
	sh = m.G1
	if sh == 0 {
		goto ii
	}
ij:
	gz = d4
ik:
	si = m.G1
	if si == 0 {
		goto il
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ss = m.G1
	if ss == 1 {
		e = c
		f = bp
		g = Y
		h = d2
		i = F
		j = o
		k = p
		n = q
		l = 43
		goto a
	}
	d6 = gA
	goto c6
h7:
	rW = m.G2
	rX = m.G2
	rY = *(*int32)(unsafe.Add(a, uint32(rX)))
	*(*int32)(unsafe.Add(a, uint32(rW))) = rY - 12
	rZ = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(rZ)))
	r0 = *(*int32)(unsafe.Add(a, uint32(d3)))
	r1 = *(*int32)(unsafe.Add(a, uint32(d3)+4))
	r2 = *(*int32)(unsafe.Add(a, uint32(d3)+8))
	cF = r0
	cG = r1
	gw = r2
	goto h8
im:
	sj = m.G2
	sk = *(*int32)(unsafe.Add(a, uint32(sj)))
	*(*int32)(unsafe.Add(a, uint32(sk))) = 0
	sl = m.G2
	sm = m.G2
	sn = *(*int32)(unsafe.Add(a, uint32(sm)))
	*(*int32)(unsafe.Add(a, uint32(sl))) = sn + 4
	so = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(so)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = cF
	*(*int32)(unsafe.Add(a, uint32(d5)+4)) = cG
	*(*int32)(unsafe.Add(a, uint32(d5)+8)) = cI
	sp = m.G2
	sq = m.G2
	sr = *(*int32)(unsafe.Add(a, uint32(sq)))
	*(*int32)(unsafe.Add(a, uint32(sp))) = sr + 12
	gA = 0
	goto x
h9:
	r4 = m.G2
	r5 = m.G2
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)))
	*(*int32)(unsafe.Add(a, uint32(r4))) = r6 - 4
	r7 = m.G2
	r8 = *(*int32)(unsafe.Add(a, uint32(r7)))
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)))
	gx = r9
	goto ia
ib:
	sb = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = sb
	goto ic
id:
	if cH != 0 {
		gz = cH
		goto ik
	}
	m.StepsLeft = b - 1
	sd = Fn8202(m, cG)
	a = m.M
	b = m.StepsLeft
	cI = sd
	goto ie
ig:
	m.StepsLeft = b - 1
	sf = Fn6292(m, cG, cI)
	a = m.M
	b = m.StepsLeft
	sg = m.G1
	if sg == 1 {
		goto im
	}
	d4 = sf
	goto ih
ii:
	*(*int32)(unsafe.Add(a, uint32(cF))) = d4
	goto ij
il:
	gA = gz
	goto x
c7:
	m.StepsLeft = b - 1
	su = Fn6298(m, d6)
	a = m.M
	b = m.StepsLeft
	cJ = su
	goto c8
c9:
	m.StepsLeft = b - 1
	sw = Fn3112(m, c, cJ)
	a = m.M
	b = m.StepsLeft
	sx = m.G1
	if sx == 1 {
		e = c
		f = bp
		g = Y
		h = cJ
		i = F
		j = o
		k = p
		n = q
		l = 44
		goto a
	}
	ah = sw
	goto da
db:
	sz = base.B2i32(ah == 2)
	if ah == 2 {
		T = bp
		goto b
	}
	aB = 2
	d7 = sz
	goto dc
dd:
	gB = 0
	sB = m.G1
	if sB == 2 {
		goto in
	}
	cK = 18624500
	cL = 16821289
	gC = gB
io:
	sJ = m.G1
	if sJ == 2 {
		goto ip
	}
	gD = gB
iq:
	sQ = m.G1
	if sQ == 0 {
		goto ir
	}
	cM = gC
is:
	sS = m.G1
	if sS == 0 {
		goto it
	}
	cN = cM
iu:
	sU = m.G1
	gE = 0
	if base.B2i32(sU == gE)|base.B2i32(gD == gE) != 0 {
		goto iv
	}
	d9 = cN
iw:
	sX = m.G1
	if sX == 0 {
		goto ix
	}
iy:
	gF = d9
iz:
	sY = m.G1
	if sY == 0 {
		goto iA
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	s8 = m.G1
	if s8 == 1 {
		e = c
		f = aB
		g = Y
		h = ah
		i = d7
		j = o
		k = p
		n = q
		l = 45
		goto a
	}
	eb = gG
	goto de
in:
	sC = m.G2
	sD = m.G2
	sE = *(*int32)(unsafe.Add(a, uint32(sD)))
	*(*int32)(unsafe.Add(a, uint32(sC))) = sE - 12
	sF = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(sF)))
	sG = *(*int32)(unsafe.Add(a, uint32(d8)))
	sH = *(*int32)(unsafe.Add(a, uint32(d8)+4))
	sI = *(*int32)(unsafe.Add(a, uint32(d8)+8))
	cK = sG
	cL = sH
	gC = sI
	goto io
iB:
	sZ = m.G2
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)))
	*(*int32)(unsafe.Add(a, uint32(s0))) = 0
	s1 = m.G2
	s2 = m.G2
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)))
	*(*int32)(unsafe.Add(a, uint32(s1))) = s3 + 4
	s4 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(s4)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = cK
	*(*int32)(unsafe.Add(a, uint32(ea)+4)) = cL
	*(*int32)(unsafe.Add(a, uint32(ea)+8)) = cN
	s5 = m.G2
	s6 = m.G2
	s7 = *(*int32)(unsafe.Add(a, uint32(s6)))
	*(*int32)(unsafe.Add(a, uint32(s5))) = s7 + 12
	gG = 0
	goto y
ip:
	sK = m.G2
	sL = m.G2
	sM = *(*int32)(unsafe.Add(a, uint32(sL)))
	*(*int32)(unsafe.Add(a, uint32(sK))) = sM - 4
	sN = m.G2
	sO = *(*int32)(unsafe.Add(a, uint32(sN)))
	sP = *(*int32)(unsafe.Add(a, uint32(sO)))
	gD = sP
	goto iq
ir:
	sR = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = sR
	goto is
it:
	if cM != 0 {
		gF = cM
		goto iz
	}
	m.StepsLeft = b - 1
	sT = Fn8202(m, cL)
	a = m.M
	b = m.StepsLeft
	cN = sT
	goto iu
iv:
	m.StepsLeft = b - 1
	sV = Fn6292(m, cL, cN)
	a = m.M
	b = m.StepsLeft
	sW = m.G1
	if sW == 1 {
		goto iB
	}
	d9 = sV
	goto iw
ix:
	*(*int32)(unsafe.Add(a, uint32(cK))) = d9
	goto iy
iA:
	gG = gF
	goto y
df:
	m.StepsLeft = b - 1
	ta = Fn6298(m, eb)
	a = m.M
	b = m.StepsLeft
	cO = ta
	goto dg
dh:
	m.StepsLeft = b - 1
	tc = Fn3112(m, c, cO)
	a = m.M
	b = m.StepsLeft
	td = m.G1
	if td == 1 {
		e = c
		f = aB
		g = Y
		h = ah
		i = cO
		j = o
		k = p
		n = q
		l = 46
		goto a
	}
	cP = tc
	goto di
dj:
	m.StepsLeft = b - 1
	tg = Fn390(m, cP, ah, Y, 3, ab)
	a = m.M
	b = m.StepsLeft
	th = m.G1
	if th == 1 {
		e = cP
		f = aB
		g = Y
		h = ah
		i = cO
		j = o
		k = p
		n = q
		l = 47
		goto a
	}
	gH = tg
	goto dk
dl:
	m.G0 = s + 48
	m.StepsLeft = b
	return T
}
func Fn467(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, fh, fi, fj, fk, fl, F, fm, fn, fo, fp, fq, fr, fs, ft, fu int32
	var fv, fw, O, aD, bg, dg, G, cq, dh, x, A, ad, y, fx, fy, fz int32
	var fA, fB, fC, fD, H, fE, fF, cr, I, c, fG, di, dj, dk, fH, fI int32
	var dl, fJ, bh, e, fK, bi, fL, bj, dm, bk, aZ, J, fM, dn, do, fN int32
	var dp, bl, bm, bn, fO, bo, fP, fQ, fR, fS, fT, cs, fU, fV, fW, a0 int32
	var dq, dr, fX, fY, fZ, f0, f1, f2, f3, a1, f4, f5, ds, dt, an, du int32
	var a2, f6, f7, f8, dv, f9, ga, ct, gb, bp, gc, a3, gd, ge, dw, gf int32
	var bq, gg, dx, gh, br, gi, gj, gk, cu, gl, cv, gm, gn, gp, bs, bt int32
	var bu, gq, gr, gs, gt, gu, gv, cw, gw, gx, gy, dy, dz, gz, aE, gA int32
	var gB, dA, cx, bv, aF, bw, cy, aG, gC, bx, aH, gD, dB, by, a4, a5 int32
	var gE, bz, gF, gG, gH, gI, dC, aI, gJ, bA, gK, gL, bB, cz, gM, gN int32
	var gO, dD, ae, a6, bC, aJ, af, gP, gQ, ao, dE, bD, gR, ap, cA, aK int32
	var dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, gS, dQ, dR, dS, bE int32
	var aq, bF, a7, ar, as, gT, bG, dT, a8, dU, dV, gU, dW, dX, dY, C int32
	var d, B, P, u, K, f, gV, dZ, d0, d1, d2, d3, d4, bH, E, gW int32
	var bI, gX, gY, gZ, g0, g1, bJ, g2, g3, g4, g5, bK, cB, d5, d6, g6 int32
	var g7, g8, g9, ha, hb, hc, d7, hd, he, hf, cC, cD, hg, d8, hh, hi int32
	var d9, hj, hk, hl, hm, hn, ho, hp, bL, hq, hr, hs, ea, ht, a9, hu int32
	var eb, hv, hw, ec, hx, hy, v, h, hz, ed, hA, hB, hC, L, hD, hE int32
	var cE, ee, at, au, av, aL, hF, hG, ef, eg, eh, ei, ej, ek, bM, aw int32
	var bN, aM, ai, hH, hI, el, hJ, em, en, eo, ep, eq, hK, bO, bP, bQ int32
	var cF, er, bR, hL, hM, hN, ba, bS, bT, bU, bV, bW, bX, hO, es, hP int32
	var hQ, aN, j, bY, aO, aP, aQ, z, aR, w, hR, et, cG, cH, cI, bb int32
	var aj, cJ, bZ, b0, eu, ev, ew, cK, b1, cL, hS, cM, cN, cO, ak, ag int32
	var ax, ah, al, b2, ex, hT, hU, hV, ey, hW, hX, ez, eA, eB, eC, eD int32
	var hY, cP, cQ, cR, eE, eF, eG, bc, eH, cS, bd, b3, b4, cT, hZ, eI int32
	var b5, b6, b7, cU, b8, b9, eJ, cV, cW, cX, ay, ca, az, eK, eL, eM int32
	var cb, aA, cc, aS, am, h0, h1, eN, h2, eO, eP, eQ, eR, eS, h3, aB int32
	var be, aT, cY, cd, h4, h5, eT, ce, cf, aU, cg, h6, aV, h7, eU, eV int32
	var ch, cZ, c0, c1, ci, c2, c3, c4, h8, cj, h9, ia, ib, ic, id, aW int32
	var ie, ig, ih, ii, ij, ik, aC, ck, c5, cl, eW, eX, il, im, in, io int32
	var ip, iq, ir, eY, is, it, eZ, cm, D, iu, e0, e1, iv, e2, c6, c7 int32
	var c8, iw, e3, ix, iy, c9, iz, iA, iB, da, iC, iD, iE, iF, iG, iH int32
	var iI, aX, iJ, iK, iL, e4, iM, e5, k, l, n, o, p, q, i, r int32
	var g, s, t, iN, iO, iP, cn, iQ, co, iR, e6, cp, iS, db, aY, e7 int32
	var e8, e9, fa, dc, fb, fc, fd, dd, fe, ff, iT, bf, fg, de, df, iU int32
	var iV, iW, iX, iY, Q, R, S, T, U, V, W, X, Y, Z, aa, ab int32
	var iZ, i0, i1, i2, i3, i4, N, i5, i6, i7 int32
	_ = iV
	ac = 0
	fh = m.G1
	if fh == 2 {
		goto x
	}
	O = l0
	aD = l1
	bg = l2
	dg = ac
	G = ac
	cq = ac
	dh = ac
	x = ac
	A = ac
	ad = ac
	y = ac
y:
	fx = m.G1
	if fx == 2 {
		goto z
	}
	H = ac
A:
	fE = m.G1
	if fE == 0 {
		goto B
	}
	I = dg
	c = dh
C:
	fG = m.G1
	di = 0
	if base.B2i32(fG == di)|base.B2i32(H == di) != 0 {
		goto D
	}
E:
	fI = m.G1
	if fI == 0 {
		goto F
	}
	bh = bg
	e = cq
G:
	fK = m.G1
	if fK == 0 {
		goto H
	}
	bi = bh
I:
	fL = m.G1
	if fL == 0 {
		goto J
	}
	bk = O
	aZ = aD
	J = bi
K:
	fM = m.G1
	if fM == 0 {
		goto L
	}
	bl = bk
	bm = aZ
	bn = ad
M:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(H == 1) != 0 {
		goto N
	}
	aE = bl
O:
	gA = m.G1
	if gA == 0 {
		goto P
	}
	by = aE
	a4 = bm
	a5 = bn
g:
	gE = m.G1
	if gE != 0 {
		goto Q
	}
	bz = base.B2i32(J&1 == 0)
R:
	gF = m.G1
	if bz|gF != 0 {
		goto S
	}
	aI = J >> 1
T:
	gJ = m.G1
	if gJ == 0 {
		goto U
	}
	bB = bz
	cz = a5
V:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(H == 3) != 0 {
		goto W
	}
X:
	gO = m.G1
	if gO == 0 {
		goto Y
	}
	dD = bB
	ae = aI
	a6 = J
	bC = I
	aJ = G
	af = cz
Z:
	gP = m.G1
	if gP == 0 {
		goto aa
	}
	dK = dD
	dL = ae
	dM = a6
	dN = bC
	dO = aJ
	dP = af
ab:
	gS = m.G1
	if gS == 0 {
		goto ac
	}
	dR = dL
	dS = dP
ad:
	bE = dK
	aq = dR
	bF = dM
	a7 = dN
	ar = dO
	as = dS
h:
	gT = m.G1
	if gT == 0 {
		goto ae
	}
	dW = bE
	dX = bF
	dY = a7
af:
	C = dW
	d = aq
	B = dX
	P = dY
	u = ar
	K = A
	f = as
c:
	gV = m.G1
	if gV == 0 {
		goto ag
	}
	bH = C
	E = P
ah:
	gW = m.G1
	if base.B2i32(gW == 0)|base.B2i32(H == 4) != 0 {
		goto ai
	}
	a9 = bH
aj:
	hu = m.G1
	if hu == 0 {
		goto ak
	}
	v = a9
	h = K
al:
	hz = m.G1
	if B != 0 {
		goto am
	}
	ed = 1
an:
	if ed != 0 {
		goto ao
	}
	bR = B
ap:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(H == 6) != 0 {
		goto aq
	}
ar:
	hN = m.G1
	if hN == 0 {
		k = v
		l = d
		n = bR
		o = E
		p = u
		q = e
		i = c
		r = x
		g = h
		s = f
		t = y
		goto a
	}
	ba = v
	bS = d
	bT = bR
	bU = E
	bV = u
	bW = h
	bX = f
l:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(H == 7) != 0 {
		goto as
	}
at:
	hQ = m.G1
	if hQ == 0 {
		goto au
	}
	aN = ba
	j = bS
	bY = bT
	aO = bU
	aP = bV
	aQ = x
	z = bW
	aR = bX
	w = y
i:
	hR = m.G1
	if hR == 0 {
		goto av
	}
	ch = aN
	cZ = j
	c0 = bY
	c1 = aO
	ci = aP
	c2 = e
	c3 = aQ
	c4 = aR
aw:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(H == 8) != 0 {
		goto ax
	}
	e5 = ch
ay:
	k = e5
	l = cZ
	n = c0
	o = c1
	p = ci
	q = c2
	i = c
	r = c3
	g = z
	s = c4
	t = w
a:
	iN = m.G1
	if iN == 0 {
		goto az
	}
	de = k
	df = l
aA:
	iU = m.G1
	if base.B2i32(iU == 0)|base.B2i32(H == 9) != 0 {
		goto aB
	}
aC:
	iX = m.G1
	if iX == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 44
	fl = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(fl)))
	fm = *(*int32)(unsafe.Add(a, uint32(F)))
	fn = *(*int32)(unsafe.Add(a, uint32(F)+8))
	fo = *(*int32)(unsafe.Add(a, uint32(F)+12))
	fp = *(*int32)(unsafe.Add(a, uint32(F)+16))
	fq = *(*int32)(unsafe.Add(a, uint32(F)+20))
	fr = *(*int32)(unsafe.Add(a, uint32(F)+24))
	fs = *(*int32)(unsafe.Add(a, uint32(F)+28))
	ft = *(*int32)(unsafe.Add(a, uint32(F)+32))
	fu = *(*int32)(unsafe.Add(a, uint32(F)+36))
	fv = *(*int32)(unsafe.Add(a, uint32(F)+40))
	fw = *(*int32)(unsafe.Add(a, uint32(F)+4))
	O = fm
	aD = fw
	bg = fn
	dg = fo
	G = fp
	cq = fq
	dh = fr
	x = fs
	A = ft
	ad = fu
	y = fv
	goto y
b:
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = ab
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 + 4
	i4 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(N))) = Q
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = W
	*(*int32)(unsafe.Add(a, uint32(N)+28)) = X
	*(*int32)(unsafe.Add(a, uint32(N)+32)) = Y
	*(*int32)(unsafe.Add(a, uint32(N)+36)) = Z
	*(*int32)(unsafe.Add(a, uint32(N)+40)) = aa
	i5 = m.G2
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i7 + 44
	m.StepsLeft = b
	return 0
z:
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA - 4
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	H = fD
	goto A
B:
	fF = m.G0
	cr = fF - 32
	m.G0 = cr
	I = cr + 24
	c = cr
	goto C
D:
	dj = 0
	dk = 1
	m.StepsLeft = b - 1
	Fn514(m, I, bg, dj, dk)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == dk {
		Q = O
		R = aD
		S = bg
		T = I
		U = G
		V = cq
		W = c
		X = x
		Y = A
		Z = ad
		aa = y
		ab = dj
		goto b
	}
	goto E
F:
	dl = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dl
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fJ
	bh = base.B2i32(O < 0)
	e = dl
	goto G
H:
	if bh != 0 {
		ba = O
		bS = aD
		bT = bh
		bU = I
		bV = G
		bW = A
		bX = ad
		goto l
	}
	bi = base.B2i32(O == 0)
	goto I
J:
	if bi != 0 {
		dK = O
		dL = aD
		dM = bi
		dN = I
		dO = G
		dP = ad
		goto ab
	}
	bj = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bj
	dm = base.B2i32(O != 1)
	if O != 1 {
		ba = O
		bS = dm
		bT = bj
		bU = I
		bV = G
		bW = A
		bX = ad
		goto l
	}
	bk = base.B2i32(bj == 0)
	aZ = dm
	J = bj
	goto K
L:
	if bk != 0 {
		by = bk
		a4 = aZ
		a5 = ad
		goto g
	}
	dn = J & 3
	if dn != 0 {
		by = dn
		a4 = aZ
		a5 = ad
		goto g
	}
	do = *(*int32)(unsafe.Add(a, uint32(J)))
	fN = base.B2i32(do&31 != 5)
	if do&31 != 5 {
		by = fN
		a4 = aZ
		a5 = ad
		goto g
	}
	dp = 0
	bl = c + 12
	bm = dp
	bn = dp
	goto M
N:
	bo = 0
	fP = m.G1
	if fP == 2 {
		goto aE
	}
	a0 = bl
	dq = bo
	dr = bo
aF:
	fX = m.G1
	if fX == 2 {
		goto aG
	}
	a1 = bo
aH:
	f4 = m.G1
	if f4 == 0 {
		goto aI
	}
	an = dq
	du = bo
	a2 = dr
aJ:
	f6 = m.G1
	if f6 == 0 {
		goto aK
	}
aL:
	f8 = m.G1
	dv = 0
	if base.B2i32(f8 == dv)|base.B2i32(a1 == dv) != 0 {
		goto aM
	}
	ct = an
aN:
	gb = m.G1
	if gb == 0 {
		goto aO
	}
aP:
	bp = ct
aQ:
	gc = m.G1
	if gc != 0 {
		goto aR
	}
	a3 = a2 + 12
aS:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(a1 == 1) != 0 {
		goto aT
	}
	bq = bp
aU:
	gg = m.G1
	if gg == 0 {
		goto aV
	}
	br = bq
aW:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(a1 == 2) != 0 {
		goto aX
	}
aY:
	gk = m.G1
	if gk == 0 {
		goto aZ
	}
	cu = br
a0:
	gl = m.G1
	if gl == 0 {
		goto a1
	}
	cv = cu
a2:
	gm = m.G1
	if base.B2i32(gm == 0)|base.B2i32(a1 == 3) != 0 {
		goto a3
	}
a4:
	gp = m.G1
	if gp == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	dz = 1
	gz = m.G1
	if gz == dz {
		Q = bl
		R = bm
		S = J
		T = I
		U = G
		V = e
		W = c
		X = x
		Y = A
		Z = bn
		aa = y
		ab = dz
		goto b
	}
	aE = dy
	goto O
aE:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 12
	fT = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(fT)))
	fU = *(*int32)(unsafe.Add(a, uint32(cs)))
	fV = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	a0 = fU
	dq = fV
	dr = fW
	goto aF
d:
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = bu
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu + 4
	gv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = bs
	*(*int32)(unsafe.Add(a, uint32(cw)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(cw)+8)) = a2
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy + 12
	dy = 0
	goto m
aG:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 4
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	a1 = f3
	goto aH
aI:
	f5 = m.G0
	ds = f5 - 16
	m.G0 = ds
	dt = *(*int32)(unsafe.Add(a, uint32(a0)))
	an = dt
	du = base.B2i32(dt == 0)
	a2 = ds
	goto aJ
aK:
	if du != 0 {
		goto n
	}
	if an&3 != 0 {
		goto n
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(an)))
	if f7&31 == 5 {
		bp = an
		goto aQ
	}
n:
	goto aL
aM:
	m.StepsLeft = b - 1
	f9 = Fn4447(m, an, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		bs = a0
		bt = an
		bu = 0
		goto d
	}
	ct = f9
	goto aN
aO:
	*(*int32)(unsafe.Add(a, uint32(a0))) = ct
	goto aP
aR:
	a3 = a0
	goto aS
aT:
	m.StepsLeft = b - 1
	ge = Fn5968(m, bp, a3)
	a = m.M
	b = m.StepsLeft
	dw = 1
	gf = m.G1
	if gf == dw {
		bs = a3
		bt = bp
		bu = dw
		goto d
	}
	bq = ge
	goto aU
aV:
	if bq != 0 {
		cu = bq
		goto a0
	}
	dx = *(*int32)(unsafe.Add(a, _consts[29]))
	gh = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	if gh != 0 {
		cv = dx
		goto a2
	}
	br = dx
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn2345(m, br, 16852035, 0)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == 1 {
		bs = a3
		bt = br
		bu = 2
		goto d
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	m.G0 = a2 + 16
	dy = cu
	goto m
a3:
	m.StepsLeft = b - 1
	Fn2345(m, cv, 16821241, 0)
	a = m.M
	b = m.StepsLeft
	gn = m.G1
	if gn == 1 {
		bs = a3
		bt = cv
		bu = 3
		goto d
	}
	goto a4
a5:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	switch gB - 32 {
	case 0:
		goto a6
	default:
		cx = aE
		bv = bn
	case 11:
		goto a7
	}
o:
	aF = cx
	bw = bm
	cy = G
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	gC = base.B2i32(aG == 0)
	if aG == 0 {
		bE = aF
		aq = bw
		bF = aG
		a7 = gC
		ar = cy
		as = bv
		goto h
	}
	bx = aF + 1
	if aG == 32 {
		aF = bx
		goto j
	}
	aH = base.I32_extend8_s(aG)
	gD = base.B2i32(4294967290 < uint32(aH-14))
	if 4294967290 < uint32(aH-14) {
		aF = bx
		cy = gD
		goto j
	}
	dB = base.B2i32(uint32(aH-58) < 4294967286)
	if uint32(aH-58) < 4294967286 {
		dD = bx
		ae = bw
		a6 = aG
		bC = aH
		aJ = dB
		af = bv
		goto Z
	}
	aF = bx
	bw = aH + bw*10 - 48
	cy = dB
	goto j
a7:
	cx = aE + 1
	bv = 2
	goto o
a6:
	dA = 1
	cx = aE + dA
	bv = dA
	goto o
Q:
	bz = by
	goto R
S:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(H == 2) != 0 {
		goto a8
	}
	dC = a4
a9:
	aI = dC
	goto T
a8:
	m.StepsLeft = b - 1
	gH = Fn4254(m, J)
	a = m.M
	b = m.StepsLeft
	gI = m.G1
	if gI == 1 {
		Q = bz
		R = a4
		S = J
		T = I
		U = G
		V = e
		W = c
		X = x
		Y = A
		Z = a5
		aa = y
		ab = 2
		goto b
	}
	dC = gH
	goto a9
U:
	bA = 0
	gK = base.B2i32(bA < aI)
	if bA < aI {
		bE = gK
		aq = aI
		bF = J
		a7 = I
		ar = G
		as = bA
		goto h
	}
	gL = *(*int32)(unsafe.Add(a, _consts[29]))
	bB = gL
	cz = bA
	goto V
W:
	m.StepsLeft = b - 1
	Fn2345(m, bB, 16849839, 0)
	a = m.M
	b = m.StepsLeft
	gN = m.G1
	if gN == 1 {
		Q = bB
		R = aI
		S = J
		T = I
		U = G
		V = e
		W = c
		X = x
		Y = A
		Z = cz
		aa = y
		ab = 3
		goto b
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	gQ = base.B2i32(a6&223 != 70)
	if a6&223 != 70 {
		bE = gQ
		aq = ae
		bF = a6
		a7 = bC
		ar = aJ
		as = af
		goto h
	}
	ao = 0
	if e == ao {
		goto ba
	}
	dE = 32
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(e)+12)))
	switch bD {
	case 0, 3:
		C = dE
		d = ae
		B = ao
		P = bD
		u = aJ
		K = A
		f = af
		goto c
	case 1, 2:
		goto bb
	default:
	}
	gR = base.B2i32(bD == 65533)
	if bD == 65533 {
		C = dE
		d = ae
		B = ao
		P = gR
		u = aJ
		K = A
		f = af
		goto c
	}
bb:
	ap = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cA = ap*9 + 11
	aK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dF = 0
	dG = base.B2i32(dF <= aK)
	if dG == dF {
		goto bc
	}
	dI = base.B2i32(uint32(aK) <= uint32(ap))
	if uint32(aK) <= uint32(ap) {
		C = cA
		d = ae
		B = ao
		P = aK
		u = ap
		K = dI
		f = af
		goto c
	}
	dJ = (aK - ap) * 9
	C = dJ + cA
	d = ae
	B = ao
	P = dJ
	u = ap
	K = dI
	f = af
	goto c
ba:
	C = 24
	d = ae
	B = ao
	P = bC
	u = aJ
	K = A
	f = af
	goto c
bc:
	dH = aK * -9
	C = dH + cA
	d = ae
	B = ao
	P = dH
	u = ap
	K = dG
	f = af
	goto c
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	dQ = 0
	dR = dQ
	dS = dQ
	goto ad
ae:
	bG = 1
	if e == 0 {
		goto bd
	}
	dT = 32
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+12)))
	switch a8 {
	case 0, 3:
		C = dT
		d = aq
		B = bG
		P = a8
		u = ar
		K = A
		f = as
		goto c
	case 1, 2:
		dV = a8
		goto be
	default:
	}
	dU = base.B2i32(a8 == 65533)
	if a8 == 65533 {
		C = dT
		d = aq
		B = bG
		P = dU
		u = ar
		K = A
		f = as
		goto c
	}
	dV = dU
be:
	gU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dW = gU*9 + 25
	dX = bG
	dY = dV
	goto af
bd:
	C = 24
	d = aq
	B = bG
	P = a7
	u = ar
	K = A
	f = as
	goto c
ag:
	dZ = 0
	d0 = base.B2i32(d == dZ)
	if d0 == dZ {
		goto bf
	}
	d3 = C
	d4 = d0
bg:
	bH = d3
	E = d4
	goto ah
bf:
	d1 = 1
	d2 = base.I32_div_u_s(C+d-d1, d)
	d3 = d2 + C + d1
	d4 = d2
	goto bg
ai:
	bI = 0
	gX = m.G1
	if gX == 2 {
		goto bh
	}
	bK = bI
	cB = bH
	d5 = bI
	d6 = bI
bi:
	g6 = m.G1
	if g6 == 2 {
		goto bj
	}
	d7 = bI
bk:
	hd = m.G1
	if hd == 0 {
		goto bl
	}
	cC = d5
	cD = d6
bm:
	hg = m.G1
	d8 = 0
	if base.B2i32(hg == d8)|base.B2i32(d7 == d8) != 0 {
		goto bn
	}
	d9 = bK
bo:
	hj = m.G1
	if hj == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ht = m.G1
	if ht == 1 {
		Q = bH
		R = d
		S = B
		T = E
		U = u
		V = e
		W = c
		X = x
		Y = K
		Z = f
		aa = y
		ab = 4
		goto b
	}
	a9 = ea
	goto aj
bh:
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 - 16
	g1 = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(g1)))
	g2 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	g3 = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	g4 = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	g5 = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	bK = g2
	cB = g3
	d5 = g5
	d6 = g4
	goto bi
bq:
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = 0
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho + 4
	hp = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bK
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = cB
	*(*int32)(unsafe.Add(a, uint32(bL)+8)) = cD
	*(*int32)(unsafe.Add(a, uint32(bL)+12)) = cC
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs + 16
	ea = 0
	goto p
bj:
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 - 4
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	d7 = hc
	goto bk
bl:
	he = *(*int32)(unsafe.Add(a, _consts[30]))
	hf = *(*int32)(unsafe.Add(a, _consts[31]))
	cC = hf
	cD = he
	goto bm
bn:
	m.StepsLeft = b - 1
	hh = Fn5881(m, cC, bK, cB, cD)
	a = m.M
	b = m.StepsLeft
	hi = m.G1
	if hi == 1 {
		goto bq
	}
	d9 = hh
	goto bo
bp:
	ea = d9
	goto p
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a9
	eb = a9 + 16
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+1)))
	if hv&32 != 0 {
		goto br
	}
	ec = eb
bs:
	hx = *(*int32)(unsafe.Add(a, uint32(c)+24))
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+12))
	v = hy
	h = ec
	goto al
br:
	hw = *(*int32)(unsafe.Add(a, uint32(eb)))
	ec = hw
	goto bs
am:
	ed = hz
	goto an
ao:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(H == 5) != 0 {
		goto bt
	}
	L = B
bu:
	hD = m.G1
	if hD == 0 {
		goto bv
	}
	bR = L
	goto ap
bt:
	m.StepsLeft = b - 1
	hB = Fn519(m, e, h, v, f)
	a = m.M
	b = m.StepsLeft
	hC = m.G1
	if hC == 1 {
		Q = v
		R = d
		S = B
		T = E
		U = u
		V = e
		W = c
		X = x
		Y = h
		Z = f
		aa = y
		ab = 5
		goto b
	}
	L = hB
	goto bu
bv:
	if L != 0 {
		k = v
		l = d
		n = L
		o = E
		p = u
		q = e
		i = c
		r = x
		g = h
		s = f
		t = y
		goto a
	}
	hE = int32(*(*int16)(unsafe.Add(a, uint32(e)+12)))
	if hE < 0 {
		goto bw
	}
	switch f - 1 {
	case 0:
		goto bx
	case 1:
		goto by
	default:
		at = v
		au = h
	}
bz:
	av = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 0 < aL {
		goto bA
	}
	if at == 0 {
		k = at
		l = d
		n = L
		o = E
		p = au
		q = e
		i = c
		r = aL
		g = h
		s = f
		t = av
		goto a
	}
	hF = 48
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(hF)
	if at == 1 {
		k = at
		l = d
		n = L
		o = E
		p = au
		q = e
		i = c
		r = aL
		g = h
		s = f
		t = av
		goto a
	}
	hG = 46
	*(*uint8)(unsafe.Add(a, uint32(au)+1)) = uint8(hG)
	ef = 2
	eg = at - ef
	eh = au + ef
	if 0 <= aL {
		goto bB
	}
	ei = eg
	ej = d
	ek = eh
	bM = aL
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = ei
	bN = 9
	aM = ej
	ai = ek
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aw == 0 {
		k = aw
		l = d
		n = bN
		o = aM
		p = ai
		q = e
		i = c
		r = bM
		g = h
		s = f
		t = av
		goto a
	}
	if d == 0 {
		goto q
	}
	if aM != 0 {
		goto q
	}
	hH = 32
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(hH)
	if aw == 1 {
		k = aw
		l = d
		n = bN
		o = aM
		p = ai
		q = e
		i = c
		r = bM
		g = h
		s = f
		t = av
		goto a
	}
	hI = 48
	*(*uint8)(unsafe.Add(a, uint32(ai)+1)) = uint8(hI)
	el = 2
	ep = aw - el
	eq = ai + el
bE:
	hK = base.I32_rem_u_s(aM+1, d)
	bO = ep
	bP = hK
	bQ = eq
bF:
	cF = bN - 1
	if cF != 0 {
		aw = bO
		bN = cF
		aM = bP
		ai = bQ
		goto bD
	}
	er = bM + 1
	if er != 0 {
		ei = bO
		ej = bP
		ek = bQ
		bM = er
		goto bC
	}
	aN = bO
	j = d
	bY = cF
	aO = bP
	aP = bQ
	aQ = 0
	z = h
	aR = f
	w = av
	goto i
k:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(cE)
	ee = 1
	at = v - ee
	au = h + ee
	goto bz
bw:
	if v == 0 {
		k = v
		l = d
		n = L
		o = E
		p = u
		q = e
		i = c
		r = x
		g = h
		s = f
		t = y
		goto a
	}
	cE = 45
	goto k
by:
	if v == 0 {
		k = v
		l = d
		n = L
		o = E
		p = h
		q = e
		i = c
		r = x
		g = h
		s = f
		t = y
		goto a
	}
	cE = 43
	goto k
bx:
	if v == 0 {
		k = v
		l = d
		n = L
		o = E
		p = h
		q = e
		i = c
		r = x
		g = h
		s = f
		t = y
		goto a
	}
	cE = 32
	goto k
bA:
	aN = at
	j = d
	bY = L
	aO = d
	aP = au
	aQ = aL
	z = h
	aR = f
	w = av
	goto i
bB:
	aN = eg
	j = d
	bY = L
	aO = d
	aP = eh
	aQ = 0
	z = h
	aR = f
	w = av
	goto i
q:
	hJ = 48
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(hJ)
	em = 1
	en = aw - em
	eo = ai + em
	if d == 0 {
		bO = en
		bP = aM
		bQ = eo
		goto bF
	}
	ep = en
	eq = eo
	goto bE
aq:
	m.StepsLeft = b - 1
	Fn520(m, e, h, v, d, f)
	a = m.M
	b = m.StepsLeft
	hM = m.G1
	if hM == 1 {
		Q = v
		R = d
		S = bR
		T = E
		U = u
		V = e
		W = c
		X = x
		Y = h
		Z = f
		aa = y
		ab = 6
		goto b
	}
	goto ar
as:
	es = 1
	m.StepsLeft = b - 1
	Fn6954(m, ba, 0, es)
	a = m.M
	b = m.StepsLeft
	hP = m.G1
	if hP == es {
		Q = ba
		R = bS
		S = bT
		T = bU
		U = bV
		V = e
		W = c
		X = x
		Y = bW
		Z = bX
		aa = y
		ab = 7
		goto b
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	if w != 0 {
		goto bG
	}
	cV = aN
	cW = aO
	cX = aP
	ay = e
	ca = aQ
	az = aR
bH:
	if 0 < ca {
		goto bI
	}
	ce = cV
	cf = cW
	aU = cX
	cg = ca
bJ:
	h6 = 0
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(h6)
	aV = aU - 1
	h7 = base.B2i32(uint32(aV) <= uint32(z))
	if uint32(aV) <= uint32(z) {
		k = ce
		l = h7
		n = aV
		o = cf
		p = aU
		q = ay
		i = c
		r = cg
		g = z
		s = az
		t = w
		goto a
	}
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	eV = base.B2i32(eU != 46)
	if eU != 46 {
		k = ce
		l = eV
		n = aV
		o = cf
		p = aU
		q = ay
		i = c
		r = cg
		g = z
		s = az
		t = w
		goto a
	}
	ch = ce
	cZ = eV
	c0 = aV
	c1 = cf
	ci = aU
	c2 = ay
	c3 = cg
	c4 = az
	goto aw
bG:
	et = 1
	cG = aN
	cH = aO
	cI = aP
	bb = 0
	aj = aQ
	cJ = aR
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(e+16+bb<<2)))
	b0 = 100000000
	if aj <= 0 {
		cN = b0
		cO = cH
		goto r
	}
	if bb != 0 {
		cN = b0
		cO = cH
		goto r
	}
	if 99999999 < uint32(bZ) {
		goto bL
	}
	eu = b0
	ev = 0
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ew = ev + 1
	cK = base.I32_div_u_s(eu, int32(10))
	if uint32(bZ) < uint32(cK) {
		eu = cK
		ev = ew
		goto bM
	}
	b1 = cK
	cL = ew
bN:
	if j != 0 {
		goto bO
	}
	cM = cL
bP:
	if b1 == 0 {
		bc = cG
		eH = b1
		cS = cM
		bd = cI
		b3 = bZ
		b4 = cJ
		goto bQ
	}
	cN = b1
	cO = cM
r:
	ak = cG
	ag = cN
	ax = cO
	ah = cI
	al = bZ
	b2 = cJ
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ex = 0
	if base.B2i32(al != ex)|(base.B2i32(uint32(bb) < uint32(w-et))|base.B2i32(0 < aj)) == ex {
		goto bS
	}
	if ak == 0 {
		k = ak
		l = j
		n = ag
		o = ax
		p = ah
		q = al
		i = c
		r = aj
		g = z
		s = b2
		t = w
		goto a
	}
	if j == 0 {
		goto s
	}
	if ax != 0 {
		goto s
	}
	hT = 32
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(hT)
	if ak == 1 {
		k = ak
		l = j
		n = ag
		o = ax
		p = ah
		q = al
		i = c
		r = aj
		g = z
		s = b2
		t = w
		goto a
	}
	hU = base.I32_div_u_s(al, ag)
	hV = hU + 48
	*(*uint8)(unsafe.Add(a, uint32(ah)+1)) = uint8(hV)
	ey = 2
	eC = ak - ey
	eD = ah + ey
bT:
	hY = base.I32_rem_u_s(ax+1, j)
	cP = eC
	cQ = hY
	cR = eD
bU:
	eE = base.I32_rem_u_s(al, ag)
	eF = base.B2i32(9 < uint32(ag))
	eG = base.I32_div_u_s(ag, int32(10))
	if 9 < uint32(ag) {
		ak = cP
		ag = eG
		ax = cQ
		ah = cR
		al = eE
		b2 = eF
		goto bR
	}
	bc = cP
	eH = eG
	cS = cQ
	bd = cR
	b3 = eE
	b4 = eF
bQ:
	cT = aj - 1
	if cT != 0 {
		b5 = bc
		b6 = cS
		b7 = bd
		cU = b3
		b8 = cT
		b9 = b4
		goto t
	}
	if bc == 0 {
		k = bc
		l = j
		n = eH
		o = cS
		p = bd
		q = b3
		i = c
		r = cT
		g = z
		s = b4
		t = w
		goto a
	}
	hZ = 46
	*(*uint8)(unsafe.Add(a, uint32(bd))) = uint8(hZ)
	eI = 1
	b5 = bc - eI
	b6 = j
	b7 = bd + eI
	cU = b3
	b8 = 0
	b9 = b4
t:
	eJ = bb + 1
	if w != eJ {
		cG = b5
		cH = b6
		cI = b7
		bb = eJ
		aj = b8
		cJ = b9
		goto bK
	}
	cV = b5
	cW = b6
	cX = b7
	ay = cU
	ca = b8
	az = b9
	goto bH
bL:
	b1 = b0
	cL = 0
	goto bN
bO:
	hS = base.I32_rem_u_s(aj*9-cL, j)
	cM = j<<(uint(et)%32) - hS
	goto bP
bS:
	b5 = ak
	b6 = ax
	b7 = ah
	cU = al
	b8 = aj - 1
	b9 = b2
	goto t
s:
	hW = base.I32_div_u_s(al, ag)
	hX = hW + 48
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(hX)
	ez = 1
	eA = ak - ez
	eB = ah + ez
	if j == 0 {
		cP = eA
		cQ = ax
		cR = eB
		goto bU
	}
	eC = eA
	eD = eB
	goto bT
bI:
	eK = cV
	eL = cW
	eM = cX
	cb = ca
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = eK
	cc = 9
	aS = eL
	am = eM
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aA == 0 {
		k = aA
		l = j
		n = cc
		o = aS
		p = am
		q = ay
		i = c
		r = cb
		g = z
		s = az
		t = w
		goto a
	}
	if j == 0 {
		goto u
	}
	if aS != 0 {
		goto u
	}
	h0 = 32
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(h0)
	if aA == 1 {
		k = aA
		l = j
		n = cc
		o = aS
		p = am
		q = ay
		i = c
		r = cb
		g = z
		s = az
		t = w
		goto a
	}
	h1 = 48
	*(*uint8)(unsafe.Add(a, uint32(am)+1)) = uint8(h1)
	eN = 2
	eR = aA - eN
	eS = am + eN
bX:
	h3 = base.I32_rem_u_s(aS+1, j)
	aB = eR
	be = h3
	aT = eS
bY:
	cY = cc - 1
	if cY != 0 {
		aA = aB
		cc = cY
		aS = be
		am = aT
		goto bW
	}
	cd = cb - 1
	if cd != 0 {
		eK = aB
		eL = be
		eM = aT
		cb = cd
		goto bV
	}
	h4 = base.B2i32(aB == 0)
	if aB == 0 {
		k = aB
		l = h4
		n = cY
		o = be
		p = aT
		q = ay
		i = c
		r = cd
		g = z
		s = az
		t = w
		goto a
	}
	h5 = 46
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(h5)
	eT = 1
	ce = aB - eT
	cf = be
	aU = aT + eT
	cg = cd
	goto bJ
u:
	h2 = 48
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(h2)
	eO = 1
	eP = aA - eO
	eQ = am + eO
	if j == 0 {
		aB = eP
		be = aS
		aT = eQ
		goto bY
	}
	eR = eP
	eS = eQ
	goto bX
ax:
	cj = 0
	h9 = m.G1
	if h9 == 2 {
		goto bZ
	}
	aC = ci
	ck = ch
	c5 = 16922980
	cl = cj
	eW = cj
	eX = cj
b0:
	il = m.G1
	if il == 2 {
		goto b1
	}
	eY = cj
b2:
	is = m.G1
	if is == 0 {
		goto b3
	}
	cm = eW
	D = eX
b4:
	iu = m.G1
	if iu == 0 {
		goto b5
	}
	c7 = ck
	c8 = cm
b6:
	iw = m.G1
	e3 = 0
	if base.B2i32(iw == e3)|base.B2i32(eY == e3) != 0 {
		goto b7
	}
	c9 = c8
b8:
	iz = m.G1
	if iz == 0 {
		goto b9
	}
ca:
	da = c9
v:
	iC = m.G1
	if iC == 0 {
		goto cb
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	iM = m.G1
	if iM == 1 {
		Q = ch
		R = cZ
		S = c0
		T = c1
		U = ci
		V = c2
		W = c
		X = c3
		Y = z
		Z = c4
		aa = w
		ab = 8
		goto b
	}
	e5 = e4
	goto ay
bZ:
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic - 24
	id = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(id)))
	ie = *(*int32)(unsafe.Add(a, uint32(aW)))
	ig = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	ih = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	ii = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	ij = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	ik = *(*int32)(unsafe.Add(a, uint32(aW)+20))
	aC = ie
	ck = ig
	c5 = ih
	cl = ii
	eW = ik
	eX = ij
	goto b0
cc:
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = 0
	iF = m.G2
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = iH + 4
	iI = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aC
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = c7
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = c5
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = cl
	*(*int32)(unsafe.Add(a, uint32(aX)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(aX)+20)) = c8
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL + 24
	e4 = 0
	goto w
b1:
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io - 4
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	eY = ir
	goto b2
b3:
	it = m.G0
	eZ = it - 32
	m.G0 = eZ
	cm = base.B2i32(aC == 0)
	D = eZ
	goto b4
b5:
	if cm == 0 {
		goto cd
	}
	e1 = cm
ce:
	*(*int32)(unsafe.Add(a, uint32(D))) = cl
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = aC
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = aC
	iv = 520
	*(*uint16)(unsafe.Add(a, uint32(D)+12)) = uint16(iv)
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = 3467
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = e2
	if aC != 0 {
		goto cf
	}
	c6 = e2
cg:
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = c6
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = c6
	c7 = D + 4
	c8 = e1
	goto b6
cd:
	e0 = -1
	if ck <= 0 {
		da = e0
		goto v
	}
	e1 = e0
	goto ce
cf:
	c6 = ck - 1
	goto cg
b7:
	m.StepsLeft = b - 1
	ix = Fn5797(m, c7, c5, cl)
	a = m.M
	b = m.StepsLeft
	iy = m.G1
	if iy == 1 {
		goto cc
	}
	c9 = ix
	goto b8
b9:
	if aC == 0 {
		da = c9
		goto v
	}
	iA = *(*int32)(unsafe.Add(a, uint32(D)+4))
	iB = 0
	*(*uint8)(unsafe.Add(a, uint32(iA))) = uint8(iB)
	goto ca
cb:
	m.G0 = D + 32
	e4 = da
	goto w
az:
	iO = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if g&3 == 0 {
		aY = g
		goto e
	}
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if iP == 0 {
		goto ch
	}
	cn = g + 1
	if cn&3 == 0 {
		aY = cn
		goto e
	}
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	if iQ == 0 {
		bf = cn
		goto f
	}
	co = g + 2
	if co&3 == 0 {
		aY = co
		goto e
	}
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	if iR == 0 {
		bf = co
		goto f
	}
	e6 = 3
	cp = g + e6
	if cp&e6 == 0 {
		aY = cp
		goto e
	}
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	if iS == 0 {
		bf = cp
		goto f
	}
	db = g + 4
	if db&3 != 0 {
		bf = db
		goto f
	}
	aY = db
e:
	e7 = aY - 5
	e8 = aY - 4
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e9 = 4
	fa = e7 + e9
	dc = e8 + e9
	fb = *(*int32)(unsafe.Add(a, uint32(dc)))
	fc = -2139062144
	if (16843008-fb|fb)&fc == fc {
		e7 = fa
		e8 = dc
		goto ci
	}
	fd = fa
	dd = dc
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fe = 1
	ff = fd + fe
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(dd))))
	if iT != 0 {
		fd = ff
		dd = dd + fe
		goto cj
	}
	bf = ff
f:
	fg = bf - g
ck:
	de = iO
	df = fg
	goto aA
ch:
	fg = 0
	goto ck
aB:
	m.StepsLeft = b - 1
	iV = Fn5882(m, de, df)
	a = m.M
	b = m.StepsLeft
	iW = m.G1
	if iW == 1 {
		Q = de
		R = df
		S = n
		T = o
		U = p
		V = q
		W = i
		X = r
		Y = g
		Z = s
		aa = t
		ab = 9
		goto b
	}
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = i + 16
	iY = *(*int32)(unsafe.Add(a, uint32(i)+24))
	m.G0 = i + 32
	m.StepsLeft = b
	return iY
}
func Fn778(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, eU, eV, eW, eX, eY, C, eZ, e0, e1, e2, e3, e4, e5, e6, e7 int32
	var e8, z, w, x, y, u, cU, cV, cW, cX, bC, e9, fa, fb, fc, fd int32
	var fe, ff, e, fg, fh, cY, cZ, bD, bE, r, fi, c0, c1, bF, fj, c2 int32
	var c3, c4, c, ay, W, fk, K, bG, c5, fl, c6, c7, bH, fm, fn, c8 int32
	var X, c9, fo, bI, Y, bJ, fp, da, db, fq, fr, fs, ft, fu, bK, fv int32
	var fw, fx, az, bL, dc, fy, fz, fA, fB, fC, fD, fE, dd, fF, fG, bM int32
	var fH, de, fI, fJ, df, fK, fL, fM, fN, fO, fP, fQ, bN, fR, fS, fT int32
	var dg, fU, bO, fV, fW, aA, aB, fX, bP, fY, fZ, dh, f0, di, dj, dk int32
	var aC, d, f, f1, t, f2, f3, aD, f4, f5, f6, bQ, f7, Z, dl, f8 int32
	var aE, f9, ga, aa, gb, dm, gc, gd, ge, gf, gg, bR, gh, gi, gj, aF int32
	var bS, dn, gk, gl, gm, gn, gp, gq, gr, do, gs, gt, bT, gu, dp, gv int32
	var gw, dq, gx, gy, gz, gA, gB, gC, gD, bU, gE, gF, gG, dr, gH, bV int32
	var gI, gJ, aG, aH, gK, ds, gL, gM, dt, gN, aI, du, aJ, gO, gP, ab int32
	var gQ, dv, gR, gS, gT, gU, gV, bW, gW, gX, gY, aK, bX, dw, gZ, g0 int32
	var g1, g2, g3, g4, g5, dx, g6, g7, bY, g8, dy, g9, ha, dz, hb, hc int32
	var hd, he, hf, hg, hh, bZ, hi, hj, hk, dA, hl, b0, hm, hn, aL, ho int32
	var dB, hp, hq, dC, hr, N, dD, aM, hs, dE, ht, aN, aO, hu, dF, b1 int32
	var dG, hv, aP, dH, b2, dI, hw, ac, aQ, b3, aR, hx, dJ, hy, hz, hA int32
	var hB, hC, b4, hD, hE, hF, aS, b5, dK, hG, hH, hI, hJ, hK, hL, hM int32
	var dL, hN, hO, b6, hP, dM, hQ, hR, dN, hS, hT, hU, hV, hW, hX, hY int32
	var b7, hZ, h0, h1, dO, h2, b8, h3, h4, aT, aU, h5, dP, h6, h7, dQ int32
	var b9, ca, cb, cc, h8, h9, D, L, aV, I, ia, dR, ib, aW, ad, ic int32
	var dS, id, dT, dU, aX, dV, dW, dX, ie, ae, cd, aY, ig, dY, ih, ii int32
	var ij, ik, il, ce, im, in, io, aZ, cf, dZ, ip, iq, ir, is, it, iu int32
	var iv, d0, iw, ix, cg, iy, d1, iz, iA, d2, iB, iC, iD, iE, iF, iG int32
	var iH, ch, iI, iJ, iK, d3, iL, ci, iM, iN, a0, a1, iO, d4, iP, iQ int32
	var d5, a2, af, ag, iR, iS, iT, iU, iV, iW, a3, iX, iY, iZ, i0, ah int32
	var d6, cj, ai, i1, i2, i3, i4, i5, i6, i7, d7, i8, i9, a4, ja, d8 int32
	var jb, jc, B, jd, d9, je, jf, jg, jh, ji, jj, jk, jl, a5, jm, jn int32
	var jo, ea, jp, a6, jq, jr, js, jt, ju, jv, aj, jw, jx, jy, jz, jA int32
	var ck, ak, eb, cl, al, jB, jC, jD, jE, jF, jG, jH, ec, jI, jJ, a7 int32
	var jK, ed, jL, jM, A, jN, ee, jO, jP, jQ, jR, jS, jT, jU, jV, am int32
	var jW, jX, jY, ef, jZ, cm, j0, a8, eg, a9, ba, cn, O, j1, co, j2 int32
	var bb, bc, bd, j3, j4, j5, cp, j6, P, eh, be, Q, bf, G, bg, j7 int32
	var j8, bh, j9, cq, ka, kb, cr, kc, kd, bi, ke, cs, kf, kg, ct, kh int32
	var R, ei, bj, S, an, v, bk, ki, kj, bl, kk, kl, km, cu, kn, ko int32
	var bm, kp, kq, kr, cv, ks, kt, ku, kv, ao, ej, ap, T, U, H, V int32
	var kw, bn, kx, ky, aq, kz, ek, kA, kB, kC, kD, kE, cw, kF, kG, kH int32
	var bo, cx, el, kI, kJ, kK, kL, kM, kN, kO, em, kP, kQ, cy, kR, en int32
	var kS, kT, eo, kU, kV, kW, kX, kY, kZ, k0, cz, k1, k2, k3, ep, k4 int32
	var cA, k5, k6, bp, bq, k7, eq, k8, k9, er, la, br, es, cB, lb, lc int32
	var ar, ld, et, le, lf, lg, lh, li, cC, lj, lk, ll, bs, cD, eu, lm int32
	var ln, lo, lp, lq, lr, ls, ev, lt, lu, cE, lv, ew, lw, lx, ex, ly int32
	var lz, lA, lB, lC, lD, lE, cF, lF, lG, lH, ey, lI, cG, lJ, lK, bt int32
	var bu, lL, ez, lM, lN, eA, lO, as, eB, at, au, av, J, aw, lP, bv int32
	var lQ, lR, ax, lS, eC, lT, lU, lV, lW, lX, cH, lY, lZ, l5, bw, cI int32
	var eD, l6, l7, l8, l9, ma, mb, mc, eE, md, me, cJ, mf, eF, mg, mh int32
	var eG, mi, mj, mk, ml, mm, mn, mo, cK, mp, mq, mr, eH, ms, cL, mt int32
	var mu, bx, by, mv, eI, mw, mx, eJ, my, bz, eK, cM, mz, mA, bA, mB int32
	var eL, mC, mD, mE, mF, mG, cN, mH, mI, mJ, bB, cO, eM, mK, mL, mM int32
	var mN, mO, mP, mQ, eN, mR, mS, cP, mT, eO, mU, mV, eP, mW, mX, mY int32
	var mZ, m0, m1, m2, cQ, m3, m4, m5, eQ, m6, cR, m7, m8, cS, cT, m9 int32
	var eR, na, nb, s, nc, g, h, i, j, k, l, n, o, p, q, nd int32
	var ne, nf, ng, nh, ni, E, nj, nk, nl int32
	var eS, nm, nn, eT, no, np int64
	_ = na
	F = 0
	eU = m.G1
	if eU == 2 {
		goto v
	}
	z = l0
	w = l1
	x = l2
	y = l3
	u = l4
	cU = F
	cV = F
	cW = F
	cX = F
	bC = F
w:
	e9 = m.G1
	if e9 == 2 {
		goto x
	}
	e = F
y:
	fg = m.G1
	if fg == 0 {
		goto z
	}
	bD = cU
	bE = cV
	r = cW
A:
	fi = m.G1
	if fi == 0 {
		goto B
	}
	c = bD
	ay = bE
	W = cX
C:
	fk = m.G1
	if fk == 0 {
		goto D
	}
	bI = ay
	Y = W
	bJ = bC
E:
	fp = m.G1
	da = 0
	if base.B2i32(fp == da)|base.B2i32(e == da) != 0 {
		goto F
	}
	bO = bI
G:
	fV = m.G1
	if fV == 0 {
		goto H
	}
	aA = bO
	aB = bJ
I:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(e == 1) != 0 {
		goto J
	}
	dh = aA
K:
	f0 = m.G1
	if f0 == 0 {
		goto L
	}
	dj = dh
	dk = Y
M:
	aC = dj
	d = dk
	f = aB
c:
	f1 = m.G1
	if f1 != 0 {
		goto N
	}
	t = d&127 - 1
O:
	f2 = m.G1
	if f2 == 0 {
		goto P
	}
	aD = w
Q:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(e == 2) != 0 {
		goto R
	}
	bQ = z
S:
	f7 = m.G1
	if f7 == 0 {
		goto T
	}
	Z = bQ
	dl = aD
U:
	f8 = m.G1
	if f8 != 0 {
		goto V
	}
	aE = x - 1
W:
	f9 = m.G1
	if f9 == 0 {
		goto X
	}
	aa = aE
Y:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(e == 3) != 0 {
		goto Z
	}
	bV = Z
aa:
	gI = m.G1
	if gI == 0 {
		goto ab
	}
	aG = bV
	aH = x
ac:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(e == 4) != 0 {
		goto ad
	}
	dt = aG
ae:
	gN = m.G1
	if gN == 0 {
		s = c
		goto b
	}
	aI = dt
	du = aa
	aJ = aH
af:
	gO = m.G1
	if gO == 0 {
		goto ag
	}
	ab = du
ah:
	gQ = m.G1
	if base.B2i32(gQ == 0)|base.B2i32(e == 5) != 0 {
		goto ai
	}
	b0 = aI
aj:
	hm = m.G1
	if hm == 0 {
		goto ak
	}
	aL = b0
al:
	ho = m.G1
	if base.B2i32(ho == 0)|base.B2i32(e == 6) != 0 {
		goto am
	}
	dC = aL
an:
	hr = m.G1
	if hr == 0 {
		s = c
		goto b
	}
	N = dC
	dD = ab
	aM = aJ
ao:
	hs = m.G1
	if hs == 0 {
		goto ap
	}
	aN = dD
	aO = y
aq:
	hu = m.G1
	if hu == 0 {
		goto ar
	}
	ac = N
	aQ = aN
	b3 = aM
	aR = aO
as:
	hx = m.G1
	if base.B2i32(hx == 0)|base.B2i32(e == 7) != 0 {
		goto at
	}
	b8 = aQ
au:
	h3 = m.G1
	if h3 == 0 {
		goto av
	}
	aT = b8
	aU = b3
aw:
	h5 = m.G1
	if base.B2i32(h5 == 0)|base.B2i32(e == 8) != 0 {
		goto ax
	}
	dQ = ac
ay:
	b9 = dQ
	ca = aT
	cb = aU
	cc = aR
f:
	h8 = m.G1
	if h8 == 0 {
		goto az
	}
	D = b9
	L = ca
	aV = cb
	I = cc
aA:
	ia = m.G1
	if ia == 0 {
		goto aB
	}
	aW = u
	ad = c
aC:
	ic = m.G1
	if ic == 0 {
		goto aD
	}
	ae = aV
	cd = aW
	aY = ad
aE:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(e == 9) != 0 {
		goto aF
	}
	ci = cd
aG:
	iM = m.G1
	if iM == 0 {
		goto aH
	}
	a0 = ci
	a1 = aY
aI:
	iO = m.G1
	if base.B2i32(iO == 0)|base.B2i32(e == 10) != 0 {
		goto aJ
	}
	d5 = ae
aK:
	a2 = d5
	af = a0
	ag = a1
g:
	iR = m.G1
	if base.B2i32(iR == 0)|base.B2i32(e == 11) != 0 {
		goto aL
	}
	a6 = a2
aM:
	jq = m.G1
	if base.B2i32(jq == 0)|base.B2i32(e == 12) != 0 {
		goto aN
	}
	cm = ag
aO:
	j0 = m.G1
	if j0 == 0 {
		s = cm
		goto b
	}
	a8 = D
	eg = L
	a9 = a6
	ba = I
	cn = af
	O = cm
aP:
	j1 = m.G1
	if j1 == 0 {
		goto aQ
	}
	bb = eg
	bc = cn
	bd = t
aR:
	j3 = m.G1
	if base.B2i32(j3 == 0)|base.B2i32(e == 13) != 0 {
		goto aS
	}
	cp = a8
aT:
	j6 = m.G1
	if j6 == 0 {
		goto aU
	}
	P = cp
	eh = bb
	be = a9
	Q = ba
	bf = bc
	G = O
	bg = bd
aV:
	j7 = m.G1
	if j7 == 0 {
		goto aW
	}
	bh = eh
aX:
	j9 = m.G1
	if base.B2i32(j9 == 0)|base.B2i32(e == 14) != 0 {
		goto aY
	}
	cr = bh
aZ:
	kc = m.G1
	if kc == 0 {
		goto a0
	}
	bi = cr
a1:
	ke = m.G1
	if base.B2i32(ke == 0)|base.B2i32(e == 15) != 0 {
		goto a2
	}
	ct = P
a3:
	kh = m.G1
	if kh == 0 {
		goto a4
	}
	R = ct
	ei = bi
	bj = be
	S = Q
	an = bf
	v = G
	bk = bg
a5:
	ki = m.G1
	if ki == 0 {
		goto a6
	}
	bl = ei
a7:
	kk = m.G1
	if base.B2i32(kk == 0)|base.B2i32(e == 16) != 0 {
		goto a8
	}
	cu = bl
a9:
	kn = m.G1
	if kn == 0 {
		goto ba
	}
	bm = cu
bb:
	kp = m.G1
	if base.B2i32(kp == 0)|base.B2i32(e == 17) != 0 {
		goto bc
	}
	cv = R
bd:
	ks = m.G1
	if ks == 0 {
		goto be
	}
	ao = cv
	ej = bm
	ap = bj
	T = S
	U = an
	H = v
	V = bk
bf:
	kw = m.G1
	if kw != 0 {
		goto bg
	}
	bn = ap - 1
bh:
	kx = m.G1
	if kx == 0 {
		goto bi
	}
	aq = bn
bj:
	kz = m.G1
	if base.B2i32(kz == 0)|base.B2i32(e == 18) != 0 {
		goto bk
	}
	cA = ao
bl:
	k5 = m.G1
	if k5 == 0 {
		goto bm
	}
	bp = cA
	bq = ap
bn:
	k7 = m.G1
	if base.B2i32(k7 == 0)|base.B2i32(e == 19) != 0 {
		goto bo
	}
	er = bp
bp:
	la = m.G1
	if la == 0 {
		s = H
		goto b
	}
	br = er
	es = aq
	cB = bq
bq:
	lb = m.G1
	if lb == 0 {
		goto br
	}
	ar = es
bs:
	ld = m.G1
	if base.B2i32(ld == 0)|base.B2i32(e == 20) != 0 {
		goto bt
	}
	cG = br
bu:
	lJ = m.G1
	if lJ == 0 {
		goto bv
	}
	bt = cG
	bu = cB
bw:
	lL = m.G1
	if base.B2i32(lL == 0)|base.B2i32(e == 21) != 0 {
		goto bx
	}
	eA = bt
by:
	lO = m.G1
	if lO == 0 {
		s = H
		goto b
	}
	as = eA
	eB = ar
	at = bu
	au = T
	av = U
	J = H
	aw = V
bz:
	lP = m.G1
	if lP != 0 {
		goto bA
	}
	bv = at - 1
bB:
	lQ = m.G1
	if lQ == 0 {
		goto bC
	}
	ax = bv
bD:
	lS = m.G1
	if base.B2i32(lS == 0)|base.B2i32(e == 22) != 0 {
		goto bE
	}
	cL = as
bF:
	mt = m.G1
	if mt == 0 {
		goto bG
	}
	bx = cL
	by = at
bH:
	mv = m.G1
	if base.B2i32(mv == 0)|base.B2i32(e == 23) != 0 {
		goto bI
	}
	eJ = bx
bJ:
	my = m.G1
	if my == 0 {
		s = J
		goto b
	}
	bz = eJ
	eK = ax
	cM = by
bK:
	mz = m.G1
	if mz == 0 {
		goto bL
	}
	bA = eK
bM:
	mB = m.G1
	if base.B2i32(mB == 0)|base.B2i32(e == 24) != 0 {
		goto bN
	}
	cR = bz
bO:
	m7 = m.G1
	if m7 == 0 {
		goto bP
	}
	cS = cR
	cT = cM
bQ:
	m9 = m.G1
	if base.B2i32(m9 == 0)|base.B2i32(e == 25) != 0 {
		goto bR
	}
bS:
	s = J
b:
	nc = m.G1
	if nc == 0 {
		goto bT
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 40
	eY = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(eY)))
	eZ = *(*int32)(unsafe.Add(a, uint32(C)))
	e0 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	e1 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	e2 = *(*int32)(unsafe.Add(a, uint32(C)+16))
	e3 = *(*int32)(unsafe.Add(a, uint32(C)+20))
	e4 = *(*int32)(unsafe.Add(a, uint32(C)+24))
	e5 = *(*int32)(unsafe.Add(a, uint32(C)+28))
	e6 = *(*int32)(unsafe.Add(a, uint32(C)+32))
	e7 = *(*int32)(unsafe.Add(a, uint32(C)+36))
	e8 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	z = eZ
	w = e8
	x = e0
	y = e1
	u = e2
	cU = e3
	cV = e4
	cW = e5
	cX = e6
	bC = e7
	goto w
a:
	nd = m.G2
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	*(*int32)(unsafe.Add(a, uint32(ne))) = q
	nf = m.G2
	ng = m.G2
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	*(*int32)(unsafe.Add(a, uint32(nf))) = nh + 4
	ni = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(ni)))
	*(*int32)(unsafe.Add(a, uint32(E))) = g
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(E)+36)) = p
	nj = m.G2
	nk = m.G2
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	*(*int32)(unsafe.Add(a, uint32(nj))) = nl + 40
	m.StepsLeft = b
	return 0
x:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 4
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	e = ff
	goto y
z:
	fh = m.G0
	cY = fh - 144
	m.G0 = cY
	cZ = 0
	bD = cZ
	bE = base.B2i32(w == cZ)
	r = cY
	goto A
B:
	if bE != 0 {
		s = bD
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if c0&32512 == 17920 {
		goto bU
	}
	c2 = w
	c3 = c0
bV:
	c4 = int32(uint32(c3) >> 8)
	c = c2
	ay = base.B2i32(6 < uint32(c4&127-24))
	W = c4
	goto C
bU:
	c1 = 0
	bF = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if bF == c1 {
		s = c1
		goto b
	}
	fj = *(*int32)(unsafe.Add(a, uint32(bF)))
	c2 = bF
	c3 = fj
	goto bV
D:
	if ay != 0 {
		aC = ay
		d = W
		f = bC
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bG = base.B2i32(K == 0)
	if K == 0 {
		aC = K
		d = W
		f = bG
		goto c
	}
	if K == 0 {
		X = 1
		goto d
	}
	c5 = 0
	fl = *(*int32)(unsafe.Add(a, uint32(K)))
	switch int32(uint32(fl)>>8)&127 - 43 {
	case 0:
		c7 = K
		goto h
	case 1, 16, 17, 18, 19, 20, 25, 52, 53, 54, 58, 66, 67, 68:
		goto e
	case 2:
		goto bW
	default:
		X = c5
	}
d:
	c9 = base.B2i32(X == 0)
	if X == 0 {
		aC = c9
		d = W
		f = bG
		goto c
	}
	fo = *(*int32)(unsafe.Add(a, uint32(z)+256))
	bI = c9
	Y = fo
	bJ = bG
	goto E
e:
	X = 1
	goto d
h:
	bH = c7
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fm = *(*int32)(unsafe.Add(a, uint32(bH)+24))
	m.StepsLeft = b - 1
	fn = Fn938(m, fm)
	a = m.M
	b = m.StepsLeft
	if fn == 0 {
		X = c5
		goto d
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(bH)+32))
	if c8 != 0 {
		bH = c8
		goto bX
	}
	goto e
bW:
	c6 = *(*int32)(unsafe.Add(a, uint32(K)+24))
	if c6 == 0 {
		goto e
	}
	c7 = c6
	goto h
F:
	db = 0
	fq = m.G1
	if fq == 2 {
		goto bY
	}
	az = 16915462
	bL = 46
	dc = db
bZ:
	fy = m.G1
	if fy == 2 {
		goto b0
	}
	dd = db
b1:
	fF = m.G1
	if fF == 0 {
		goto b2
	}
	bM = dc
b3:
	fH = m.G1
	de = 0
	if base.B2i32(fH == de)|base.B2i32(dd == de) != 0 {
		goto b4
	}
	df = az
b5:
	fK = m.G1
	if fK == 0 {
		goto b6
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fU = m.G1
	if fU == 1 {
		g = z
		h = w
		i = x
		j = y
		k = u
		l = c
		n = bI
		o = Y
		p = bJ
		q = 0
		goto a
	}
	bO = dg
	goto G
bY:
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft - 12
	fu = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(fu)))
	fv = *(*int32)(unsafe.Add(a, uint32(bK)))
	fw = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	az = fv
	bL = fw
	dc = fx
	goto bZ
b7:
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = 0
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 4
	fQ = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = az
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(bN)+8)) = bM
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 12
	dg = 0
	goto i
b0:
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB - 4
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	dd = fE
	goto b1
b2:
	fG = *(*int32)(unsafe.Add(a, _consts[31]))
	bM = fG
	goto b3
b4:
	m.StepsLeft = b - 1
	fI = Fn5906(m, bM, az, bL, 2)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		goto b7
	}
	df = fI
	goto b5
b6:
	dg = df
	goto i
H:
	*(*int32)(unsafe.Add(a, uint32(r)+128)) = bO
	fW = *(*int32)(unsafe.Add(a, _consts[32]))
	aA = fW
	aB = r + 128
	goto I
J:
	bP = 1
	m.StepsLeft = b - 1
	fY = Fn6978(m, Y, aA, bP, aB)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == bP {
		g = z
		h = w
		i = x
		j = y
		k = u
		l = c
		n = aA
		o = Y
		p = aB
		q = bP
		goto a
	}
	dh = fY
	goto K
L:
	di = *(*int32)(unsafe.Add(a, uint32(c)))
	dj = di
	dk = int32(uint32(di) >> 8)
	goto M
N:
	t = aC
	goto O
P:
	switch t {
	case 0:
		a8 = z
		eg = w
		a9 = x
		ba = y
		cn = u
		O = c
		goto aP
	default:
		s = c
		goto b
	case 17:
	case 21, 22:
		P = z
		eh = w
		be = x
		Q = y
		bf = u
		G = c
		bg = t
		goto aV
	case 58, 59, 60, 61, 108, 110:
		as = z
		eB = w
		at = x
		au = y
		av = u
		J = c
		aw = t
		goto bz
	case 62, 63, 66, 109:
		Z = z
		dl = w
		goto U
	case 67:
		N = z
		dD = w
		aM = x
		goto ao
	case 68:
		D = z
		L = w
		aV = x
		I = y
		goto aA
	case 89, 90:
		R = z
		ei = w
		bj = x
		S = y
		an = u
		v = c
		bk = t
		goto a5
	case 100, 101:
		ao = z
		ej = w
		ap = x
		T = y
		U = u
		H = c
		V = t
		goto bf
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aD = f3
	goto Q
R:
	m.StepsLeft = b - 1
	f5 = Fn778(m, z, aD, x, y, u)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		g = z
		h = aD
		i = x
		j = y
		k = u
		l = c
		n = t
		o = d
		p = f
		q = 2
		goto a
	}
	bQ = f5
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bQ
	s = c
	goto b
V:
	aE = dl
	goto W
X:
	switch aE {
	case 0:
	case 1:
		aI = Z
		du = aE
		aJ = x
		goto af
	default:
		s = c
		goto b
	}
	ga = *(*int32)(unsafe.Add(a, uint32(Z)+256))
	aa = ga
	goto Y
Z:
	dm = 0
	gc = m.G1
	if gc == 2 {
		goto b8
	}
	aF = 16827748
	bS = 27
	dn = dm
b9:
	gk = m.G1
	if gk == 2 {
		goto ca
	}
	do = dm
cb:
	gs = m.G1
	if gs == 0 {
		goto cc
	}
	bT = dn
cd:
	gu = m.G1
	dp = 0
	if base.B2i32(gu == dp)|base.B2i32(do == dp) != 0 {
		goto ce
	}
	dq = aF
cf:
	gx = m.G1
	if gx == 0 {
		goto cg
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	gH = m.G1
	if gH == 1 {
		g = Z
		h = aa
		i = x
		j = y
		k = u
		l = c
		n = t
		o = d
		p = f
		q = 3
		goto a
	}
	bV = dr
	goto aa
b8:
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf - 12
	gg = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(gg)))
	gh = *(*int32)(unsafe.Add(a, uint32(bR)))
	gi = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	aF = gh
	bS = gi
	dn = gj
	goto b9
ch:
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = 0
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + 4
	gD = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = aF
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = bS
	*(*int32)(unsafe.Add(a, uint32(bU)+8)) = bT
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG + 12
	dr = 0
	goto j
ca:
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn - 4
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	do = gr
	goto cb
cc:
	gt = *(*int32)(unsafe.Add(a, _consts[31]))
	bT = gt
	goto cd
ce:
	m.StepsLeft = b - 1
	gv = Fn5906(m, bT, aF, bS, 2)
	a = m.M
	b = m.StepsLeft
	gw = m.G1
	if gw == 1 {
		goto ch
	}
	dq = gv
	goto cf
cg:
	dr = dq
	goto j
ab:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = bV
	gJ = *(*int32)(unsafe.Add(a, _consts[32]))
	aG = gJ
	aH = r + 16
	goto ac
ad:
	ds = 1
	m.StepsLeft = b - 1
	gL = Fn6978(m, aa, aG, ds, aH)
	a = m.M
	b = m.StepsLeft
	gM = m.G1
	if gM == ds {
		g = aG
		h = aa
		i = aH
		j = y
		k = u
		l = c
		n = t
		o = d
		p = f
		q = 4
		goto a
	}
	dt = gL
	goto ae
ag:
	gP = *(*int32)(unsafe.Add(a, uint32(aI)+256))
	ab = gP
	goto ah
ai:
	dv = 0
	gR = m.G1
	if gR == 2 {
		goto ci
	}
	aK = 16822437
	bX = 27
	dw = dv
cj:
	gZ = m.G1
	if gZ == 2 {
		goto ck
	}
	dx = dv
cl:
	g6 = m.G1
	if g6 == 0 {
		goto cm
	}
	bY = dw
cn:
	g8 = m.G1
	dy = 0
	if base.B2i32(g8 == dy)|base.B2i32(dx == dy) != 0 {
		goto co
	}
	dz = aK
cp:
	hb = m.G1
	if hb == 0 {
		goto cq
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	hl = m.G1
	if hl == 1 {
		g = aI
		h = ab
		i = aJ
		j = y
		k = u
		l = c
		n = t
		o = d
		p = f
		q = 5
		goto a
	}
	b0 = dA
	goto aj
ci:
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU - 12
	gV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gW = *(*int32)(unsafe.Add(a, uint32(bW)))
	gX = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	aK = gW
	bX = gX
	dw = gY
	goto cj
cr:
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = 0
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg + 4
	hh = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aK
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = bX
	*(*int32)(unsafe.Add(a, uint32(bZ)+8)) = bY
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk + 12
	dA = 0
	goto k
ck:
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 - 4
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	dx = g5
	goto cl
cm:
	g7 = *(*int32)(unsafe.Add(a, _consts[31]))
	bY = g7
	goto cn
co:
	m.StepsLeft = b - 1
	g9 = Fn5906(m, bY, aK, bX, 2)
	a = m.M
	b = m.StepsLeft
	ha = m.G1
	if ha == 1 {
		goto cr
	}
	dz = g9
	goto cp
cq:
	dA = dz
	goto k
ak:
	*(*int32)(unsafe.Add(a, uint32(r))) = b0
	hn = *(*int32)(unsafe.Add(a, _consts[32]))
	aL = hn
	goto al
am:
	dB = 1
	m.StepsLeft = b - 1
	hp = Fn6978(m, ab, aL, dB, r)
	a = m.M
	b = m.StepsLeft
	hq = m.G1
	if hq == dB {
		g = aL
		h = ab
		i = aJ
		j = y
		k = u
		l = c
		n = t
		o = d
		p = f
		q = 6
		goto a
	}
	dC = hp
	goto an
ap:
	dE = *(*int32)(unsafe.Add(a, uint32(N)+148))
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(dE))))
	aN = dE
	aO = base.B2i32(ht != 45)
	goto aq
ar:
	if aO != 0 {
		aP = aO
		goto l
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+1)))
	b1 = base.B2i32(dF != 101)
	if dF != 101 {
		aP = b1
		goto l
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+2)))
	hv = base.B2i32(dG == 0)
	if dG == 0 {
		b9 = N
		ca = hv
		cb = aM
		cc = b1
		goto f
	}
	aP = b1
l:
	dH = 16827693
	b2 = aM - 1
	switch b2 {
	case 0:
		dI = dH
	case 1:
		goto cs
	default:
		b9 = N
		ca = dH
		cb = b2
		cc = aP
		goto f
	}
ct:
	hw = *(*int32)(unsafe.Add(a, uint32(N)+256))
	ac = hw
	aQ = dI
	b3 = b2
	aR = aP
	goto as
cs:
	dI = 16822353
	goto ct
at:
	dJ = 0
	hy = m.G1
	if hy == 2 {
		goto cu
	}
	aS = aQ
	b5 = 26
	dK = dJ
cv:
	hG = m.G1
	if hG == 2 {
		goto cw
	}
	dL = dJ
cx:
	hN = m.G1
	if hN == 0 {
		goto cy
	}
	b6 = dK
cz:
	hP = m.G1
	dM = 0
	if base.B2i32(hP == dM)|base.B2i32(dL == dM) != 0 {
		goto cA
	}
	dN = aS
cB:
	hS = m.G1
	if hS == 0 {
		goto cC
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	h2 = m.G1
	if h2 == 1 {
		g = ac
		h = aQ
		i = b3
		j = aR
		k = u
		l = c
		n = t
		o = d
		p = f
		q = 7
		goto a
	}
	b8 = dO
	goto au
cu:
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB - 12
	hC = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(hC)))
	hD = *(*int32)(unsafe.Add(a, uint32(b4)))
	hE = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	hF = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	aS = hD
	b5 = hE
	dK = hF
	goto cv
cD:
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = 0
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX + 4
	hY = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = aS
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = b5
	*(*int32)(unsafe.Add(a, uint32(b7)+8)) = b6
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 + 12
	dO = 0
	goto m
cw:
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ - 4
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	dL = hM
	goto cx
cy:
	hO = *(*int32)(unsafe.Add(a, _consts[31]))
	b6 = hO
	goto cz
cA:
	m.StepsLeft = b - 1
	hQ = Fn5906(m, b6, aS, b5, 2)
	a = m.M
	b = m.StepsLeft
	hR = m.G1
	if hR == 1 {
		goto cD
	}
	dN = hQ
	goto cB
cC:
	dO = dN
	goto m
av:
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = b8
	h4 = *(*int32)(unsafe.Add(a, _consts[32]))
	aT = h4
	aU = r + 32
	goto aw
ax:
	dP = 1
	m.StepsLeft = b - 1
	h6 = Fn6978(m, ac, aT, dP, aU)
	a = m.M
	b = m.StepsLeft
	h7 = m.G1
	if h7 == dP {
		g = ac
		h = aT
		i = aU
		j = aR
		k = u
		l = c
		n = t
		o = d
		p = f
		q = 8
		goto a
	}
	dQ = h6
	goto ay
az:
	h9 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = h9&-32513 | 14336
	s = c
	goto b
aB:
	dR = *(*int32)(unsafe.Add(a, uint32(D)+148))
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(dR))))
	aW = base.B2i32(ib != 45)
	ad = dR
	goto aC
aD:
	if aW != 0 {
		aX = aW
		goto n
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1)))
	id = base.B2i32(dS != 101)
	if dS != 101 {
		aX = id
		goto n
	}
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+2)))
	dU = base.B2i32(dT == 0)
	if dT == 0 {
		a2 = aV
		af = dU
		ag = ad
		goto g
	}
	aX = dU
n:
	dV = 16827693
	dW = aV - 1
	switch dW {
	case 0:
		dX = dV
	case 1:
		goto cE
	default:
		a2 = dW
		af = aX
		ag = dV
		goto g
	}
cF:
	ie = *(*int32)(unsafe.Add(a, uint32(D)+256))
	ae = ie
	cd = aX
	aY = dX
	goto aE
cE:
	dX = 16822353
	goto cF
aF:
	dY = 0
	ih = m.G1
	if ih == 2 {
		goto cG
	}
	aZ = aY
	cf = 26
	dZ = dY
cH:
	ip = m.G1
	if ip == 2 {
		goto cI
	}
	d0 = dY
cJ:
	iw = m.G1
	if iw == 0 {
		goto cK
	}
	cg = dZ
cL:
	iy = m.G1
	d1 = 0
	if base.B2i32(iy == d1)|base.B2i32(d0 == d1) != 0 {
		goto cM
	}
	d2 = aZ
cN:
	iB = m.G1
	if iB == 0 {
		goto cO
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	iL = m.G1
	if iL == 1 {
		g = D
		h = L
		i = ae
		j = I
		k = cd
		l = aY
		n = t
		o = d
		p = f
		q = 9
		goto a
	}
	ci = d3
	goto aG
cG:
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik - 12
	il = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(il)))
	im = *(*int32)(unsafe.Add(a, uint32(ce)))
	in = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	io = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	aZ = im
	cf = in
	dZ = io
	goto cH
cP:
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = 0
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG + 4
	iH = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = aZ
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = cf
	*(*int32)(unsafe.Add(a, uint32(ch)+8)) = cg
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK + 12
	d3 = 0
	goto o
cI:
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is - 4
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	d0 = iv
	goto cJ
cK:
	ix = *(*int32)(unsafe.Add(a, _consts[31]))
	cg = ix
	goto cL
cM:
	m.StepsLeft = b - 1
	iz = Fn5906(m, cg, aZ, cf, 2)
	a = m.M
	b = m.StepsLeft
	iA = m.G1
	if iA == 1 {
		goto cP
	}
	d2 = iz
	goto cN
cO:
	d3 = d2
	goto o
aH:
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = ci
	iN = *(*int32)(unsafe.Add(a, _consts[33]))
	a0 = iN
	a1 = r + 48
	goto aI
aJ:
	d4 = 1
	m.StepsLeft = b - 1
	iP = Fn6978(m, ae, a0, d4, a1)
	a = m.M
	b = m.StepsLeft
	iQ = m.G1
	if iQ == d4 {
		g = D
		h = L
		i = ae
		j = I
		k = a0
		l = a1
		n = t
		o = d
		p = f
		q = 10
		goto a
	}
	d5 = iP
	goto aK
aL:
	iS = m.G1
	if iS == 2 {
		goto cQ
	}
	ah = I
	d6 = F
	cj = 4087
	ai = D
cR:
	i1 = m.G1
	if i1 == 2 {
		goto cS
	}
	d7 = F
cT:
	i8 = m.G1
	if i8 == 0 {
		goto cU
	}
	a4 = d6
cV:
	ja = m.G1
	d8 = 0
	if base.B2i32(ja == d8)|base.B2i32(d7 == d8) != 0 {
		goto cW
	}
	B = a4
cX:
	jd = m.G1
	if jd == 0 {
		goto cY
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	jp = m.G1
	if jp == 1 {
		g = D
		h = L
		i = a2
		j = I
		k = af
		l = ag
		n = t
		o = d
		p = f
		q = 11
		goto a
	}
	a6 = ea
	goto aM
cQ:
	iT = m.G2
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iV - 16
	iW = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(iW)))
	iX = *(*int32)(unsafe.Add(a, uint32(a3)))
	iY = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	iZ = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	i0 = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	ah = iZ
	d6 = i0
	cj = iY
	ai = iX
	goto cR
cZ:
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = 0
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk + 4
	jl = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = ai
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = cj
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = a4
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo + 16
	ea = 0
	goto p
cS:
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 - 4
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	d7 = i7
	goto cT
cU:
	i9 = *(*int32)(unsafe.Add(a, uint32(ai)+204))
	a4 = i9
	goto cV
cW:
	m.StepsLeft = b - 1
	jb = Fn4221(m, a4, 50, 28)
	a = m.M
	b = m.StepsLeft
	jc = m.G1
	if jc == 1 {
		goto cZ
	}
	B = jb
	goto cX
cY:
	eS = 0
	*(*int64)(unsafe.Add(a, uint32(B+4))) = eS
	*(*int64)(unsafe.Add(a, uint32(B+12))) = eS
	*(*int32)(unsafe.Add(a, uint32(B+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(B))) = 12800
	nm = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	*(*int64)(unsafe.Add(a, uint32(B)+12)) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(ah)))
	*(*int64)(unsafe.Add(a, uint32(B)+4)) = nn
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = cj
	d9 = *(*int32)(unsafe.Add(a, uint32(ai)+208))
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = d9
	*(*int32)(unsafe.Add(a, uint32(ai)+208)) = d9 + 1
	je = *(*int32)(unsafe.Add(a, uint32(B)))
	jf = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(B))) = je&32767 | jf<<15
	ea = B
	goto p
aN:
	jr = m.G1
	if jr == 2 {
		goto c0
	}
	ck = L
	ak = D
	eb = F
	cl = a6
	al = I
c1:
	jB = m.G1
	if jB == 2 {
		goto c2
	}
	ec = 0
c3:
	jI = m.G1
	if jI == 0 {
		goto c4
	}
	a7 = eb
c5:
	jK = m.G1
	ed = 0
	if base.B2i32(jK == ed)|base.B2i32(ec == ed) != 0 {
		goto c6
	}
	A = a7
c7:
	jN = m.G1
	if jN == 0 {
		goto c8
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	jZ = m.G1
	if jZ == 1 {
		g = D
		h = L
		i = a6
		j = I
		k = af
		l = ag
		n = t
		o = d
		p = f
		q = 12
		goto a
	}
	cm = ef
	goto aO
c0:
	js = m.G2
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(js))) = ju - 20
	jv = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(jv)))
	jw = *(*int32)(unsafe.Add(a, uint32(aj)))
	jx = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	jy = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	jz = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	jA = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	ck = jx
	ak = jw
	eb = jA
	cl = jy
	al = jz
	goto c1
c9:
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = 0
	jS = m.G2
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jU + 4
	jV = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ak
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = ck
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = cl
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = a7
	jW = m.G2
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = jY + 20
	ef = 0
	goto q
c2:
	jC = m.G2
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jE - 4
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	ec = jH
	goto c3
c4:
	jJ = *(*int32)(unsafe.Add(a, uint32(ak)+204))
	a7 = jJ
	goto c5
c6:
	m.StepsLeft = b - 1
	jL = Fn4221(m, a7, 57, 36)
	a = m.M
	b = m.StepsLeft
	jM = m.G1
	if jM == 1 {
		goto c9
	}
	A = jL
	goto c7
c8:
	eT = 0
	*(*int64)(unsafe.Add(a, uint32(A+4))) = eT
	*(*int64)(unsafe.Add(a, uint32(A+12))) = eT
	*(*int32)(unsafe.Add(a, uint32(A+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(A))) = 14592
	no = *(*int64)(unsafe.Add(a, uint32(al)+8))
	*(*int64)(unsafe.Add(a, uint32(A)+12)) = no
	np = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int64)(unsafe.Add(a, uint32(A)+4)) = np
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = cl
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = ck
	ee = *(*int32)(unsafe.Add(a, uint32(ak)+208))
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = ee
	*(*int32)(unsafe.Add(a, uint32(ak)+208)) = ee + 1
	jO = *(*int32)(unsafe.Add(a, uint32(A)))
	jP = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(A))) = jO&32767 | jP<<15
	ef = A
	goto q
aQ:
	co = *(*int32)(unsafe.Add(a, uint32(O)+28))
	j2 = *(*int32)(unsafe.Add(a, uint32(co)+24))
	bb = co
	bc = base.B2i32(co == O) & cn
	bd = j2
	goto aR
aS:
	m.StepsLeft = b - 1
	j4 = Fn778(m, a8, bd, a9, ba, bc)
	a = m.M
	b = m.StepsLeft
	j5 = m.G1
	if j5 == 1 {
		g = a8
		h = bb
		i = a9
		j = ba
		k = bc
		l = O
		n = bd
		o = d
		p = f
		q = 13
		goto a
	}
	cp = j4
	goto aT
aU:
	*(*int32)(unsafe.Add(a, uint32(bb)+24)) = cp
	s = O
	goto b
aW:
	j8 = *(*int32)(unsafe.Add(a, uint32(G)+24))
	bh = j8
	goto aX
aY:
	cq = 1
	m.StepsLeft = b - 1
	ka = Fn778(m, P, bh, cq, Q, cq)
	a = m.M
	b = m.StepsLeft
	kb = m.G1
	if kb == cq {
		g = P
		h = bh
		i = be
		j = Q
		k = bf
		l = G
		n = bg
		o = d
		p = f
		q = 14
		goto a
	}
	cr = ka
	goto aZ
a0:
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = cr
	kd = *(*int32)(unsafe.Add(a, uint32(G)+28))
	bi = kd
	goto a1
a2:
	cs = 1
	m.StepsLeft = b - 1
	kf = Fn778(m, P, bi, cs, Q, cs)
	a = m.M
	b = m.StepsLeft
	kg = m.G1
	if kg == cs {
		g = P
		h = bi
		i = be
		j = Q
		k = bf
		l = G
		n = bg
		o = d
		p = f
		q = 15
		goto a
	}
	ct = kf
	goto a3
a4:
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = ct
	s = G
	goto b
a6:
	if an == 0 {
		s = v
		goto b
	}
	kj = *(*int32)(unsafe.Add(a, uint32(v)+24))
	bl = kj
	goto a7
a8:
	m.StepsLeft = b - 1
	kl = Fn939(m, R, bl, S)
	a = m.M
	b = m.StepsLeft
	km = m.G1
	if km == 1 {
		g = R
		h = bl
		i = bj
		j = S
		k = an
		l = v
		n = bk
		o = d
		p = f
		q = 16
		goto a
	}
	cu = kl
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = cu
	ko = *(*int32)(unsafe.Add(a, uint32(v)+28))
	bm = ko
	goto bb
bc:
	m.StepsLeft = b - 1
	kq = Fn939(m, R, bm, S)
	a = m.M
	b = m.StepsLeft
	kr = m.G1
	if kr == 1 {
		g = R
		h = bm
		i = bj
		j = S
		k = an
		l = v
		n = bk
		o = d
		p = f
		q = 17
		goto a
	}
	cv = kq
	goto bd
be:
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = cv
	kt = *(*int32)(unsafe.Add(a, uint32(v)))
	switch int32(uint32(kt)>>8)&127 - 90 {
	case 0:
		goto da
	case 1:
	default:
		s = v
		goto b
	}
	kv = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = kv&-32513 | 23808
	s = v
	goto b
da:
	ku = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = ku&-32513 | 23552
	s = v
	goto b
bg:
	bn = ej
	goto bh
bi:
	switch bn {
	case 0:
	case 1:
		br = ao
		es = bn
		cB = ap
		goto bq
	default:
		s = H
		goto b
	}
	ky = *(*int32)(unsafe.Add(a, uint32(ao)+256))
	aq = ky
	goto bj
bk:
	ek = 0
	kA = m.G1
	if kA == 2 {
		goto db
	}
	bo = 16827720
	cx = 27
	el = ek
dc:
	kI = m.G1
	if kI == 2 {
		goto dd
	}
	em = ek
de:
	kP = m.G1
	if kP == 0 {
		goto df
	}
	cy = el
dg:
	kR = m.G1
	en = 0
	if base.B2i32(kR == en)|base.B2i32(em == en) != 0 {
		goto dh
	}
	eo = bo
di:
	kU = m.G1
	if kU == 0 {
		goto dj
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	k4 = m.G1
	if k4 == 1 {
		g = ao
		h = aq
		i = ap
		j = T
		k = U
		l = H
		n = V
		o = d
		p = f
		q = 18
		goto a
	}
	cA = ep
	goto bl
db:
	kB = m.G2
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = kD - 12
	kE = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(kE)))
	kF = *(*int32)(unsafe.Add(a, uint32(cw)))
	kG = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	kH = *(*int32)(unsafe.Add(a, uint32(cw)+8))
	bo = kF
	cx = kG
	el = kH
	goto dc
dk:
	kV = m.G2
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = 0
	kX = m.G2
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kX))) = kZ + 4
	k0 = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(k0)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = bo
	*(*int32)(unsafe.Add(a, uint32(cz)+4)) = cx
	*(*int32)(unsafe.Add(a, uint32(cz)+8)) = cy
	k1 = m.G2
	k2 = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = k3 + 12
	ep = 0
	goto r
dd:
	kJ = m.G2
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = kL - 4
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	em = kO
	goto de
df:
	kQ = *(*int32)(unsafe.Add(a, _consts[31]))
	cy = kQ
	goto dg
dh:
	m.StepsLeft = b - 1
	kS = Fn5906(m, cy, bo, cx, 2)
	a = m.M
	b = m.StepsLeft
	kT = m.G1
	if kT == 1 {
		goto dk
	}
	eo = kS
	goto di
dj:
	ep = eo
	goto r
bm:
	*(*int32)(unsafe.Add(a, uint32(r)+80)) = cA
	k6 = *(*int32)(unsafe.Add(a, _consts[33]))
	bp = k6
	bq = r + 80
	goto bn
bo:
	eq = 1
	m.StepsLeft = b - 1
	k8 = Fn6978(m, aq, bp, eq, bq)
	a = m.M
	b = m.StepsLeft
	k9 = m.G1
	if k9 == eq {
		g = bp
		h = aq
		i = bq
		j = T
		k = U
		l = H
		n = V
		o = d
		p = f
		q = 19
		goto a
	}
	er = k8
	goto bp
br:
	lc = *(*int32)(unsafe.Add(a, uint32(br)+256))
	ar = lc
	goto bs
bt:
	et = 0
	le = m.G1
	if le == 2 {
		goto dl
	}
	bs = 16822409
	cD = 27
	eu = et
dm:
	lm = m.G1
	if lm == 2 {
		goto dn
	}
	ev = et
do:
	lt = m.G1
	if lt == 0 {
		goto dp
	}
	cE = eu
dq:
	lv = m.G1
	ew = 0
	if base.B2i32(lv == ew)|base.B2i32(ev == ew) != 0 {
		goto dr
	}
	ex = bs
ds:
	ly = m.G1
	if ly == 0 {
		goto dt
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	lI = m.G1
	if lI == 1 {
		g = br
		h = ar
		i = cB
		j = T
		k = U
		l = H
		n = V
		o = d
		p = f
		q = 20
		goto a
	}
	cG = ey
	goto bu
dl:
	lf = m.G2
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = lh - 12
	li = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(li)))
	lj = *(*int32)(unsafe.Add(a, uint32(cC)))
	lk = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	ll = *(*int32)(unsafe.Add(a, uint32(cC)+8))
	bs = lj
	cD = lk
	eu = ll
	goto dm
du:
	lz = m.G2
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = 0
	lB = m.G2
	lC = m.G2
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	*(*int32)(unsafe.Add(a, uint32(lB))) = lD + 4
	lE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = bs
	*(*int32)(unsafe.Add(a, uint32(cF)+4)) = cD
	*(*int32)(unsafe.Add(a, uint32(cF)+8)) = cE
	lF = m.G2
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(lF))) = lH + 12
	ey = 0
	goto s
dn:
	ln = m.G2
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = lp - 4
	lq = m.G2
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	ev = ls
	goto do
dp:
	lu = *(*int32)(unsafe.Add(a, _consts[31]))
	cE = lu
	goto dq
dr:
	m.StepsLeft = b - 1
	lw = Fn5906(m, cE, bs, cD, 2)
	a = m.M
	b = m.StepsLeft
	lx = m.G1
	if lx == 1 {
		goto du
	}
	ex = lw
	goto ds
dt:
	ey = ex
	goto s
bv:
	*(*int32)(unsafe.Add(a, uint32(r)+64)) = cG
	lK = *(*int32)(unsafe.Add(a, _consts[33]))
	bt = lK
	bu = r - -64
	goto bw
bx:
	ez = 1
	m.StepsLeft = b - 1
	lM = Fn6978(m, ar, bt, ez, bu)
	a = m.M
	b = m.StepsLeft
	lN = m.G1
	if lN == ez {
		g = bt
		h = ar
		i = bu
		j = T
		k = U
		l = H
		n = V
		o = d
		p = f
		q = 21
		goto a
	}
	eA = lM
	goto by
bA:
	bv = eB
	goto bB
bC:
	switch bv {
	case 0:
	case 1:
		bz = as
		eK = bv
		cM = at
		goto bK
	default:
		s = J
		goto b
	}
	lR = *(*int32)(unsafe.Add(a, uint32(as)+256))
	ax = lR
	goto bD
bE:
	eC = 0
	lT = m.G1
	if lT == 2 {
		goto dv
	}
	bw = 16827755
	cI = 20
	eD = eC
dw:
	l6 = m.G1
	if l6 == 2 {
		goto dx
	}
	eE = eC
dy:
	md = m.G1
	if md == 0 {
		goto dz
	}
	cJ = eD
dA:
	mf = m.G1
	eF = 0
	if base.B2i32(mf == eF)|base.B2i32(eE == eF) != 0 {
		goto dB
	}
	eG = bw
dC:
	mi = m.G1
	if mi == 0 {
		goto dD
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ms = m.G1
	if ms == 1 {
		g = as
		h = ax
		i = at
		j = au
		k = av
		l = J
		n = aw
		o = d
		p = f
		q = 22
		goto a
	}
	cL = eH
	goto bF
dv:
	lU = m.G2
	lV = m.G2
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	*(*int32)(unsafe.Add(a, uint32(lU))) = lW - 12
	lX = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(lX)))
	lY = *(*int32)(unsafe.Add(a, uint32(cH)))
	lZ = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	l5 = *(*int32)(unsafe.Add(a, uint32(cH)+8))
	bw = lY
	cI = lZ
	eD = l5
	goto dw
dE:
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	*(*int32)(unsafe.Add(a, uint32(mk))) = 0
	ml = m.G2
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = mn + 4
	mo = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = bw
	*(*int32)(unsafe.Add(a, uint32(cK)+4)) = cI
	*(*int32)(unsafe.Add(a, uint32(cK)+8)) = cJ
	mp = m.G2
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mp))) = mr + 12
	eH = 0
	goto t
dx:
	l7 = m.G2
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = l9 - 4
	ma = m.G2
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	eE = mc
	goto dy
dz:
	me = *(*int32)(unsafe.Add(a, _consts[31]))
	cJ = me
	goto dA
dB:
	m.StepsLeft = b - 1
	mg = Fn5906(m, cJ, bw, cI, 2)
	a = m.M
	b = m.StepsLeft
	mh = m.G1
	if mh == 1 {
		goto dE
	}
	eG = mg
	goto dC
dD:
	eH = eG
	goto t
bG:
	*(*int32)(unsafe.Add(a, uint32(r)+112)) = cL
	mu = *(*int32)(unsafe.Add(a, _consts[33]))
	bx = mu
	by = r + 112
	goto bH
bI:
	eI = 1
	m.StepsLeft = b - 1
	mw = Fn6978(m, ax, bx, eI, by)
	a = m.M
	b = m.StepsLeft
	mx = m.G1
	if mx == eI {
		g = bx
		h = ax
		i = by
		j = au
		k = av
		l = J
		n = aw
		o = d
		p = f
		q = 23
		goto a
	}
	eJ = mw
	goto bJ
bL:
	mA = *(*int32)(unsafe.Add(a, uint32(bz)+256))
	bA = mA
	goto bM
bN:
	eL = 0
	mC = m.G1
	if mC == 2 {
		goto dF
	}
	bB = 16822444
	cO = 20
	eM = eL
dG:
	mK = m.G1
	if mK == 2 {
		goto dH
	}
	eN = eL
dI:
	mR = m.G1
	if mR == 0 {
		goto dJ
	}
	cP = eM
dK:
	mT = m.G1
	eO = 0
	if base.B2i32(mT == eO)|base.B2i32(eN == eO) != 0 {
		goto dL
	}
	eP = bB
dM:
	mW = m.G1
	if mW == 0 {
		goto dN
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m6 = m.G1
	if m6 == 1 {
		g = bz
		h = bA
		i = cM
		j = au
		k = av
		l = J
		n = aw
		o = d
		p = f
		q = 24
		goto a
	}
	cR = eQ
	goto bO
dF:
	mD = m.G2
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mD))) = mF - 12
	mG = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(mG)))
	mH = *(*int32)(unsafe.Add(a, uint32(cN)))
	mI = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	mJ = *(*int32)(unsafe.Add(a, uint32(cN)+8))
	bB = mH
	cO = mI
	eM = mJ
	goto dG
dO:
	mX = m.G2
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	*(*int32)(unsafe.Add(a, uint32(mY))) = 0
	mZ = m.G2
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = m1 + 4
	m2 = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(m2)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = bB
	*(*int32)(unsafe.Add(a, uint32(cQ)+4)) = cO
	*(*int32)(unsafe.Add(a, uint32(cQ)+8)) = cP
	m3 = m.G2
	m4 = m.G2
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	*(*int32)(unsafe.Add(a, uint32(m3))) = m5 + 12
	eQ = 0
	goto u
dH:
	mL = m.G2
	mM = m.G2
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	*(*int32)(unsafe.Add(a, uint32(mL))) = mN - 4
	mO = m.G2
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	eN = mQ
	goto dI
dJ:
	mS = *(*int32)(unsafe.Add(a, _consts[31]))
	cP = mS
	goto dK
dL:
	m.StepsLeft = b - 1
	mU = Fn5906(m, cP, bB, cO, 2)
	a = m.M
	b = m.StepsLeft
	mV = m.G1
	if mV == 1 {
		goto dO
	}
	eP = mU
	goto dM
dN:
	eQ = eP
	goto u
bP:
	*(*int32)(unsafe.Add(a, uint32(r)+96)) = cR
	m8 = *(*int32)(unsafe.Add(a, _consts[33]))
	cS = m8
	cT = r + 96
	goto bQ
bR:
	eR = 1
	m.StepsLeft = b - 1
	na = Fn6978(m, bA, cS, eR, cT)
	a = m.M
	b = m.StepsLeft
	nb = m.G1
	if nb == eR {
		g = cS
		h = bA
		i = cT
		j = au
		k = av
		l = J
		n = aw
		o = d
		p = f
		q = 25
		goto a
	}
	goto bS
bT:
	m.G0 = r + 144
	m.StepsLeft = b
	return s
}
func Fn939(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aw, ax, ay, az, aA, n, aB, aC, aD, aE, aF, aG, d, l, g int32
	var R, t, S, aH, aI, aJ, aK, aL, aM, aN, h, aO, T, U, V, p int32
	var aP, aQ, u, aR, W, aS, aT, v, aU, X, aV, w, x, aW, Y, E int32
	var Z, aX, F, aY, q, G, aZ, aa, a0, a1, a2, a3, a4, H, a5, a6 int32
	var a7, y, I, ab, a8, a9, ba, bb, bc, bd, be, ac, bf, bg, J, bh int32
	var ad, bi, bj, ae, bk, bl, bm, bn, bo, bp, bq, K, br, bs, bt, af int32
	var ag, bu, L, bv, bw, z, bx, ah, by, bz, ai, N, aj, bA, bB, r int32
	var bC, ak, bD, bE, bF, O, bG, A, bH, bI, B, bJ, bK, bL, f, bM int32
	var al, bN, bO, bP, C, bQ, bR, bS, c, bT, am, an, bU, bV, bW, D int32
	var bX, ao, bY, bZ, e, b0, ap, b1, b2, P, aq, b3, ar, b4, b5, as int32
	var Q, b6, i, j, k, b7, b8, b9, ca, cb, cc, o, cd, ce, cf int32
	var at, cg, ch, au, ci, cj, av, ck, cl int64
	s = 0
	aw = m.G1
	if aw == 2 {
		goto e
	}
	d = l0
	l = l1
	g = l2
	R = s
	t = s
	S = s
f:
	aH = m.G1
	if aH == 2 {
		goto g
	}
	h = s
h:
	aO = m.G1
	if aO == 0 {
		goto i
	}
	V = R
	p = S
j:
	aP = m.G1
	if aP == 0 {
		goto k
	}
	u = V
l:
	aR = m.G1
	W = 0
	if base.B2i32(aR == W)|base.B2i32(h == W) != 0 {
		goto m
	}
n:
	aT = m.G1
	if aT != 0 {
		goto o
	}
	v = base.B2i32(u&32512 != 15104)
p:
	aU = m.G1
	if aU == 0 {
		goto q
	}
	w = v
	x = t
r:
	aW = m.G1
	if aW == 0 {
		goto s
	}
	q = w
	G = x
t:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(h == 1) != 0 {
		goto u
	}
	L = G
v:
	bv = m.G1
	if bv == 0 {
		goto w
	}
	z = L
x:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(h == 2) != 0 {
		goto y
	}
	ai = q
z:
	N = ai
	aj = z
A:
	bA = m.G1
	if bA == 0 {
		goto B
	}
	r = aj
C:
	bC = m.G1
	if r != 0 {
		goto D
	}
	ak = 1
E:
	if ak != 0 {
		goto F
	}
	A = r
G:
	bH = m.G1
	if bH == 0 {
		goto H
	}
	B = N
I:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(h == 4) != 0 {
		goto J
	}
	f = B
K:
	bM = m.G1
	if bM == 0 {
		goto L
	}
	C = A
M:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(h == 5) != 0 {
		goto N
	}
	c = C
O:
	bT = m.G1
	if bT == 0 {
		goto P
	}
	D = f
Q:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(h == 6) != 0 {
		goto R
	}
	e = D
S:
	b0 = m.G1
	if b0 == 0 {
		goto T
	}
	P = e
	aq = c
U:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(h == 7) != 0 {
		goto V
	}
	as = P
W:
	Q = as
b:
	b6 = m.G1
	if b6 == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 24
	aA = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	aC = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(n)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d = aB
	l = aG
	g = aC
	R = aD
	t = aE
	S = aF
	goto f
a:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = k
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(o))) = d
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = p
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 24
	m.StepsLeft = b
	return 0
g:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	h = aN
	goto h
i:
	T = m.G0
	U = T - 16
	m.G0 = U
	V = T
	p = U
	goto j
k:
	if l != 0 {
		aQ = *(*int32)(unsafe.Add(a, uint32(l)))
		u = aQ
		goto l
	}
	Q = 0
	goto b
m:
	m.StepsLeft = b - 1
	Fn797(m, d, l)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		i = u
		j = t
		k = 0
		goto a
	}
	goto n
o:
	v = u
	goto p
q:
	if v != 0 {
		P = v
		aq = t
		goto U
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+148))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	w = X
	x = base.B2i32(aV != 45)
	goto r
s:
	if x != 0 {
		F = x
		goto c
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	E = base.B2i32(Y != 101)
	if Y != 101 {
		F = E
		goto c
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	aX = base.B2i32(Z == 0)
	if Z == 0 {
		N = aX
		aj = E
		goto A
	}
	F = E
c:
	aY = *(*int32)(unsafe.Add(a, uint32(d)+256))
	q = aY
	G = F
	goto t
u:
	aa = 0
	a0 = m.G1
	if a0 == 2 {
		goto Y
	}
	y = 16822380
	I = 28
	ab = aa
Z:
	a8 = m.G1
	if a8 == 2 {
		goto aa
	}
	ac = aa
ab:
	bf = m.G1
	if bf == 0 {
		goto ac
	}
	J = ab
ad:
	bh = m.G1
	ad = 0
	if base.B2i32(bh == ad)|base.B2i32(ac == ad) != 0 {
		goto ae
	}
	ae = y
af:
	bk = m.G1
	if bk == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ag = 1
	bu = m.G1
	if bu == ag {
		i = q
		j = G
		k = ag
		goto a
	}
	L = af
	goto v
Y:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 12
	a4 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(H)))
	a6 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	y = a5
	I = a6
	ab = a7
	goto Z
ah:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = 0
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(K))) = y
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = J
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 12
	af = 0
	goto d
aa:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	ac = be
	goto ab
ac:
	bg = *(*int32)(unsafe.Add(a, _consts[31]))
	J = bg
	goto ad
ae:
	m.StepsLeft = b - 1
	bi = Fn5906(m, J, y, I, 2)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		goto ah
	}
	ae = bi
	goto af
ag:
	af = ae
	goto d
w:
	*(*int32)(unsafe.Add(a, uint32(p))) = L
	bw = *(*int32)(unsafe.Add(a, _consts[32]))
	z = bw
	goto x
y:
	ah = 1
	m.StepsLeft = b - 1
	by = Fn6978(m, q, z, ah, p)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == ah {
		i = q
		j = z
		k = 2
		goto a
	}
	ai = by
	goto z
B:
	bB = *(*int32)(unsafe.Add(a, _consts[34]))
	r = bB
	goto C
D:
	ak = bC
	goto E
F:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(h == 3) != 0 {
		goto ai
	}
	O = r
aj:
	bG = m.G1
	if bG == 0 {
		goto ak
	}
al:
	A = O
	goto G
ai:
	m.StepsLeft = b - 1
	bE = Fn6292(m, 16928760, 2)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		i = N
		j = r
		k = 3
		goto a
	}
	O = bE
	goto aj
ak:
	*(*int32)(unsafe.Add(a, _consts[34])) = O
	goto al
H:
	bI = *(*int32)(unsafe.Add(a, uint32(d)+204))
	B = bI
	goto I
J:
	m.StepsLeft = b - 1
	bK = Fn4221(m, B, 50, 28)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		i = B
		j = A
		k = 4
		goto a
	}
	f = bK
	goto K
L:
	at = 0
	*(*int64)(unsafe.Add(a, uint32(f+4))) = at
	*(*int64)(unsafe.Add(a, uint32(f+12))) = at
	*(*int32)(unsafe.Add(a, uint32(f+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = 12800
	cg = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = ch
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = A
	al = *(*int32)(unsafe.Add(a, uint32(d)+208))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = al
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = al + 1
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	bO = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f))) = bN&32767 | bO<<15
	bP = *(*int32)(unsafe.Add(a, uint32(d)+204))
	C = bP
	goto M
N:
	m.StepsLeft = b - 1
	bR = Fn4221(m, C, 43, 36)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		i = f
		j = C
		k = 5
		goto a
	}
	c = bR
	goto O
P:
	au = 0
	*(*int64)(unsafe.Add(a, uint32(c+4))) = au
	*(*int64)(unsafe.Add(a, uint32(c+12))) = au
	*(*int32)(unsafe.Add(a, uint32(c+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = 11008
	ci = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = cj
	am = *(*int32)(unsafe.Add(a, uint32(d)+208))
	an = 1
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = am + an
	bU = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = an
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = am
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bV&32767 | bU<<15
	bW = *(*int32)(unsafe.Add(a, uint32(d)+204))
	D = bW
	goto Q
R:
	ao = 36
	m.StepsLeft = b - 1
	bY = Fn4221(m, D, ao, ao)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		i = D
		j = c
		k = 6
		goto a
	}
	e = bY
	goto S
T:
	av = 0
	*(*int64)(unsafe.Add(a, uint32(e+4))) = av
	*(*int64)(unsafe.Add(a, uint32(e+12))) = av
	*(*int32)(unsafe.Add(a, uint32(e+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = 9216
	ck = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = cl
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 140
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = l
	ap = *(*int32)(unsafe.Add(a, uint32(d)+208))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ap
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = ap + 1
	b1 = *(*int32)(unsafe.Add(a, uint32(e)))
	b2 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(e))) = b1&32767 | b2<<15
	Q = e
	goto b
V:
	ar = 1
	m.StepsLeft = b - 1
	b4 = Fn778(m, d, l, 2, g, ar)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == ar {
		i = P
		j = aq
		k = 7
		goto a
	}
	as = b4
	goto W
X:
	m.G0 = p + 16
	m.StepsLeft = b
	return Q
}
func Fn3152(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, mk, ml, mm, mn, mo, aX, mp, mq, mr, ms, mt, mu, mv, mw, g int32
	var cM, c, hw, hx, d7, d8, hy, mx, my, mz, mA, mB, mC, mD, bk, mE int32
	var mF, hz, d9, e, mG, hA, bl, cN, mH, cO, mI, hB, hC, hD, ea, mJ int32
	var eb, ec, hE, mK, mL, hF, ed, ee, mM, ef, hG, hH, hI, hJ, hK, as int32
	var hL, hM, eg, aY, mN, mO, mP, q, cP, mQ, hN, ca, cQ, mR, hO, eh int32
	var mS, hP, ei, bm, mT, mU, hQ, mV, ej, ek, el, mW, hR, hS, mX, mY int32
	var mZ, m0, m1, m2, m3, r, m4, m5, m6, m7, m8, m9, na, em, nb, hT int32
	var cR, nc, nd, hU, hV, en, cb, hW, ne, hX, eo, hY, nf, hZ, ng, nh int32
	var ni, h0, nj, nk, ep, nl, bn, nm, nn, h1, no, h2, np, h3, h4, nq int32
	var nr, ns, nt, nu, h5, nv, nw, nx, ny, nz, eq, nA, h6, x, bE, bF int32
	var nB, nC, nD, S, cS, nE, nF, nG, nH, h7, nI, h8, cT, nJ, nK, nL int32
	var cU, nM, er, es, nN, nO, cc, nP, cV, nQ, nR, nS, nT, h9, cW, ia int32
	var ib, ic, id, nU, k, l, n, o, p, nV, nW, nX, nY, nZ, n0, at int32
	var n1, n2, n3, n4, n5, n6, n7, n8, n9, oa, et, cd, eu, ev, ew, T int32
	var U, j, ce, cf, ob, oc, od, oe, of, og, oh, s, oi, ie, oj, ok int32
	var ol, om, on, oo, op, cX, oq, or, os, ot, ou, ov, ow, ox, ig, oy int32
	var oz, ih, oA, oB, oC, oD, oE, oF, ii, oG, oH, oI, oJ, oK, ij, oL int32
	var f, oM, oN, oO, ik, il, bo, cg, cY, oP, ex, ey, oQ, oR, ch, cZ int32
	var aZ, bG, bH, bI, oS, im, oT, oU, in, oV, ez, oW, eA, oX, oY, io int32
	var bp, c0, oZ, o0, o1, ci, o2, cj, ip, c1, bq, c2, o3, eB, iq, ir int32
	var is, it, eC, o4, iu, iv, iw, ix, ck, cl, br, H, I, o5, o6, c3 int32
	var o7, c4, o8, o9, pa, c5, c6, pb, pc, pd, eD, au, pe, iy, iz, iA int32
	var iB, iC, bs, iD, aM, pf, bJ, iE, cm, c7, pg, iF, eE, ph, iG, iH int32
	var iI, c8, c9, J, pi, pj, iJ, pk, eF, eG, pl, iK, pm, pn, po, pp int32
	var pq, pr, ps, t, pt, pu, pv, pw, px, py, pz, eH, pA, iL, da, pB int32
	var pC, iM, iN, eI, cn, iO, pD, iP, eJ, iQ, pE, iR, pF, pG, pH, iS int32
	var pI, pJ, eK, pK, bt, pL, pM, iT, pN, iU, pO, iV, iW, pP, pQ, pR int32
	var pS, pT, iX, pU, pV, pW, pX, pY, eL, pZ, iY, co, V, p0, p1, aN int32
	var p2, p3, p4, iZ, p5, db, p6, eM, eN, p7, p8, bK, p9, dc, qa, eO int32
	var eP, qb, qc, cp, qd, i0, dd, i1, eQ, eR, eS, qe, bu, bv, bw, bx int32
	var a0, a1, qf, qg, qh, qi, qj, qk, h, ql, qm, qn, qo, qp, qq, qr int32
	var qs, qt, qu, qv, qw, qx, qy, qz, qA, qB, qC, qD, qE, qF, qG, qH int32
	var bL, i2, eT, eU, de, eV, y, eW, eX, eY, eZ, e0, e1, e2, e3, e4 int32
	var e5, e6, e7, e8, e9, fa, fb, qI, qJ, qK, qL, qM, qN, qO, df, qP int32
	var dg, qQ, i3, dh, bM, i4, i5, qR, qS, qT, cq, di, qU, i6, qV, qW int32
	var i7, dj, i8, i9, ja, jb, jc, jd, je, jf, qX, av, aO, by, cr, aP int32
	var aw, aQ, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, bN, aJ int32
	var bO, qY, jg, dk, fc, qZ, jh, ji, fd, jj, jk, jl, jm, jn, aR, jo int32
	var jp, jq, dl, bP, dm, dn, jr, cs, do, dp, dq, aS, dr, ds, q0, js int32
	var jt, q1, dt, du, dv, K, D, q2, q3, ju, jv, fe, jw, dw, jx, L int32
	var jy, dx, jz, aT, ct, dy, cu, q4, jA, jB, jC, N, cv, A, dz, B int32
	var O, q5, ff, q6, jD, jE, jF, E, cw, dA, cx, q7, q8, q9, ra, rb int32
	var dB, aK, u, rc, rd, jG, re, a2, rf, jH, rg, jI, rh, jJ, ri, jK int32
	var fg, jL, jM, fh, fi, fj, fk, fl, rj, rk, rl, cy, jN, rm, jO, fm int32
	var rn, jP, dC, jQ, fn, jR, dD, jS, ro, fo, jT, jU, jV, jW, jX, jY int32
	var jZ, j0, j1, cz, cA, bQ, a3, bR, bS, bT, bU, bV, bW, rp, j2, dE int32
	var j3, j4, j5, j6, fp, dF, dG, dH, bX, dI, dJ, dK, dL, dM, dN, dO int32
	var rq, j7, j8, j9, ka, rr, kb, kc, dP, kd, fq, ke, kf, kg, kh, ki int32
	var kj, kk, kl, km, kn, ko, rs, kp, rt, ru, fr, kq, kr, fs, ks, ft int32
	var rv, kt, ku, kv, a4, kw, kx, aU, ky, kz, fu, fv, kA, fw, fx, fy int32
	var fz, kB, W, fA, fB, fC, aV, fD, rw, kC, kD, kE, fE, fF, dQ, X int32
	var rx, kF, kG, kH, kI, kJ, C, z, v, kK, kL, Y, kM, bz, bA, bY int32
	var bZ, bB, a5, ry, rz, cB, rA, rB, rC, rD, cC, P, bC, aW, rE, bD int32
	var kN, kO, kP, rF, dR, F, fG, Q, rG, kQ, rH, kR, kS, cD, dS, cE int32
	var R, G, rI, rJ, rK, rL, dT, w, rM, rN, rO, a6, rP, kT, rQ, kU int32
	var rR, kV, rS, b0, kW, kX, kY, kZ, dU, cF, cG, cH, cI, rT, k0, rU int32
	var rV, k1, dV, dW, k2, cJ, rW, k3, k4, fH, k5, k6, k7, rX, rY, k8 int32
	var k9, fI, fJ, fK, dX, fL, fM, fN, rZ, la, lb, lc, ld, fO, le, fP int32
	var lf, lg, lh, li, lj, lk, r0, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, bi, r1, fQ, fR, r2, fS, fT, fU, fV, fW, fX, fY, fZ, f0 int32
	var f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg int32
	var gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx int32
	var gy, r3, r4, r5, r6, r7, r8, i, r9, sa, sb, gz, gA, gB, gC, gD int32
	var gE, gF, gG, gH, gI, gJ, gK, gL, ll, gM, gN, gO, gP, gQ, sc, lm int32
	var ln, lo, lp, lq, lr, ls, lt, lu, lv, lw, lx, ly, lz, lA, lB, lC int32
	var lD, lE, gR, gS, gT, lF, gU, lG, lH, lI, gV, lJ, gW, lK, lL, lM int32
	var lN, gX, gY, lO, lP, sd, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8 int32
	var g9, ha, lQ, hb, hc, hd, he, hf, hg, se, sf, dY, sg, sh, si, hh int32
	var hi, hj, lR, hk, lS, hl, lT, hm, lU, hn, lV, lW, lX, lY, ho, hp int32
	var lZ, l3, sj, l4, sk, sl, sm, sn, so, l5, sp, sq, hq, l6, sr, ss int32
	var st, su, sv, sw, sx, l7, sy, sz, dZ, sA, hr, hs, sB, l8, sC, sD int32
	var sE, sF, sG, sH, sI, sJ, l9, sK, sL, sM, sN, sO, Z, aa, ab, ac int32
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, sP int32
	var sQ, sR, sS, sT, sU, aL, sV, sW, sX, d0, d1, d2, d3, d4, d5, d6 int32
	var cK, sY, ma, ht, sZ, b1, b2, b3, b4, b5, b6, b7, b8, b9, s0, s1 int32
	var s2, s3, s4, s5, bj, s6, s7, s8 int32
	var hu, mb, cL, mc, md, hv, me, mf, mg, mh, mi, s9, ta, mj, tb int64
	d = 0
	mk = m.G1
	if mk == 2 {
		goto M
	}
	g = l0
	cM = l1
	c = l2
	hw = d
	hx = d
	d7 = d
	d8 = d
	hy = d
N:
	mx = m.G1
	if mx == 2 {
		goto O
	}
	bk = d
P:
	mE = m.G1
	if mE == 0 {
		goto Q
	}
	d9 = hw
	e = hy
R:
	mG = m.G1
	if mG == 0 {
		goto S
	}
	bl = d9
	cN = hx
T:
	mH = m.G1
	if mH == 0 {
		goto U
	}
	hH = bl
	hI = cN
	hJ = d7
	hK = d8
V:
	as = cM
	hL = hH
	hM = hI
	eg = hJ
	aY = hK
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mN = m.G1
	if mN == 0 {
		goto X
	}
	q = hL
	cP = hM
Y:
	mQ = m.G1
	if mQ == 0 {
		goto Z
	}
	ek = cP
	el = eg
aa:
	mW = m.G1
	hR = 0
	if base.B2i32(mW == hR)|base.B2i32(bk == hR) != 0 {
		goto ab
	}
	h6 = q
ac:
	x = h6
	bE = ek
	bF = el
e:
	nB = m.G1
	if nB == 0 {
		goto ad
	}
	S = bE
	cS = bF
ae:
	nE = m.G1
	if nE|cS == 0 {
		goto af
	}
	nG = m.G1
	if base.B2i32(nG == 0)|base.B2i32(bk == 1) != 0 {
		goto ag
	}
	h8 = cS
ah:
	cT = h8
ai:
	nJ = m.G1
	if base.B2i32(nJ == 0)|base.B2i32(bk == 2) != 0 {
		goto aj
	}
ak:
	nL = m.G1
	if nL != 0 {
		goto al
	}
	cU = base.B2i32(x == 0)
am:
	nM = m.G1
	if nM == 0 {
		goto an
	}
	es = cU
ao:
	nN = m.G1
	if base.B2i32(nN == 0)|base.B2i32(bk == 3) != 0 {
		goto ap
	}
aq:
	cc = es
A:
	nP = m.G1
	if nP != 0 {
		goto ar
	}
	cV = base.B2i32(S == 0)
as:
	nQ = m.G1
	if nQ == 0 {
		goto at
	}
au:
	nR = m.G1
	if base.B2i32(nR == 0)|base.B2i32(bk == 4) != 0 {
		goto av
	}
o:
	nT = m.G1
	if nT == 0 {
		goto aw
	}
	ib = as
	ic = cV
	id = aY
ax:
	nU = m.G1
	if nU == 0 {
		ht = e
		goto B
	}
	k = ib
	l = ic
	n = S
	o = cc
	p = id
C:
	nV = m.G1
	if base.B2i32(nV == 0)|base.B2i32(bk == 5) != 0 {
		goto ay
	}
	ma = e
az:
	ht = ma
B:
	sZ = m.G1
	if sZ == 0 {
		goto aA
	}
aB:
	m.StepsLeft = b
	return
M:
	ml = m.G2
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = mn - 32
	mo = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(mo)))
	mp = *(*int32)(unsafe.Add(a, uint32(aX)))
	mq = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	mr = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	ms = *(*int32)(unsafe.Add(a, uint32(aX)+16))
	mt = *(*int32)(unsafe.Add(a, uint32(aX)+20))
	mu = *(*int32)(unsafe.Add(a, uint32(aX)+24))
	mv = *(*int32)(unsafe.Add(a, uint32(aX)+28))
	mw = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	g = mp
	cM = mw
	c = mq
	hw = mr
	hx = ms
	d7 = mt
	d8 = mu
	hy = mv
	goto N
d:
	s0 = m.G2
	s1 = *(*int32)(unsafe.Add(a, uint32(s0)))
	*(*int32)(unsafe.Add(a, uint32(s1))) = b9
	s2 = m.G2
	s3 = m.G2
	s4 = *(*int32)(unsafe.Add(a, uint32(s3)))
	*(*int32)(unsafe.Add(a, uint32(s2))) = s4 + 4
	s5 = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(s5)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = b1
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = b2
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = b3
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = b4
	*(*int32)(unsafe.Add(a, uint32(bj)+16)) = b5
	*(*int32)(unsafe.Add(a, uint32(bj)+20)) = b6
	*(*int32)(unsafe.Add(a, uint32(bj)+24)) = b7
	*(*int32)(unsafe.Add(a, uint32(bj)+28)) = b8
	s6 = m.G2
	s7 = m.G2
	s8 = *(*int32)(unsafe.Add(a, uint32(s7)))
	*(*int32)(unsafe.Add(a, uint32(s6))) = s8 + 32
	m.StepsLeft = b
	return
O:
	my = m.G2
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	*(*int32)(unsafe.Add(a, uint32(my))) = mA - 4
	mB = m.G2
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	bk = mD
	goto P
Q:
	mF = m.G0
	hz = mF - 16
	m.G0 = hz
	d9 = base.B2i32(g <= 0)
	e = hz
	goto R
S:
	if d9 != 0 {
		ht = e
		goto B
	}
	hA = *(*int32)(unsafe.Add(a, uint32(c)))
	bl = hA
	cN = hA & 32768
	goto T
U:
	if cN != 0 {
		k = cM
		l = bl
		n = cN
		o = d7
		p = d8
		goto C
	}
	cO = int32(uint32(bl)>>16)&15 + int32(uint32(g)>>1)
	mI = base.B2i32(c == 0)
	if c == 0 {
		ea = mI
		goto p
	}
	hB = c & 3
	if hB != 0 {
		ea = hB
		goto p
	}
	hC = base.B2i32(bl&31 != 26)
	if bl&31 != 26 {
		ea = hC
		goto p
	}
	if bl&131072 != 0 {
		goto aC
	}
	hD = 1610612736
aD:
	eb = hC
	ec = hD
aE:
	hE = 66584576
	if ec&hE != hE {
		goto aF
	}
	mK = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	mL = int32(*(*uint16)(unsafe.Add(a, uint32(mK+16))))
	hF = mL
aG:
	ed = hF - 20
	ee = 39
	mM = base.B2i32(uint32(ed) < uint32(ee))
	if uint32(ed) < uint32(ee) {
		goto aH
	}
	ef = ee
aI:
	hG = base.B2i32(uint32(int32(uint32(ef)>>3)) < uint32(cO))
	if uint32(int32(uint32(ef)>>3)) < uint32(cO) {
		k = cM
		l = hG
		n = cO
		o = eb
		p = mM
		goto C
	}
	hH = hG
	hI = cO
	hJ = eb
	hK = 0
	goto V
p:
	mJ = *(*int32)(unsafe.Add(a, uint32(c+8)))
	eb = ea
	ec = mJ
	goto aE
aC:
	hD = 1879048193
	goto aD
aF:
	hF = int32(uint32(ec)>>17)&508 + 12
	goto aG
aH:
	ef = ed
	goto aI
X:
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	mP = *(*int32)(unsafe.Add(a, uint32(as)))
	q = mP
	cP = mO & 1
	goto Y
Z:
	if cP != 0 {
		x = q
		bE = cP
		bF = eg
		goto e
	}
	if q == 0 {
		goto D
	}
	if q&3 != 0 {
		goto D
	}
	ca = q + 4
f:
	cQ = *(*int32)(unsafe.Add(a, uint32(ca)))
	if cQ == 0 {
		goto aJ
	}
	mR = int32(*(*uint16)(unsafe.Add(a, uint32(cQ))))
	if mR&8220 != 0 {
		goto aK
	}
	hP = cQ
aL:
	ei = hP
aM:
	bm = *(*int32)(unsafe.Add(a, _consts[31]))
	mT = base.B2i32(ei != bm)
	if ei != bm {
		x = q
		bE = mT
		bF = bm
		goto e
	}
	mU = base.B2i32(q == 0)
	if q == 0 {
		x = q
		bE = mU
		bF = bm
		goto e
	}
	hQ = q & 3
	if hQ != 0 {
		x = q
		bE = hQ
		bF = bm
		goto e
	}
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	ej = mV & 8
	if ej != 0 {
		x = q
		bE = ej
		bF = bm
		goto e
	}
	ek = ej
	el = bm
	goto aa
D:
	switch q {
	case 0:
		ca = 18652948
		goto f
	default:
	case 2:
		goto aN
	case 6:
		goto aO
	}
	if q&1 != 0 {
		goto aP
	}
	hN = 18654428
aQ:
	ca = hN
	goto f
aO:
	ca = 18652944
	goto f
aN:
	ca = 18652940
	goto f
aP:
	hN = 18652876
	goto aQ
aJ:
	ei = 0
	goto aM
aK:
	hO = cQ
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eh = *(*int32)(unsafe.Add(a, uint32(hO+20)))
	mS = int32(*(*uint16)(unsafe.Add(a, uint32(eh))))
	if mS&8220 != 0 {
		hO = eh
		goto aR
	}
	hP = eh
	goto aL
ab:
	hS = 0
	mX = m.G1
	if mX == 2 {
		goto aS
	}
	r = q
aT:
	m4 = m.G1
	if m4 == 2 {
		goto aU
	}
	em = hS
aV:
	nb = m.G1
	if nb == 0 {
		goto aW
	}
	cR = hS
aX:
	nc = m.G1
	if nc == 0 {
		goto aY
	}
aZ:
	ni = m.G1
	h0 = 0
	if base.B2i32(ni == h0)|base.B2i32(em == h0) != 0 {
		goto a0
	}
	ep = r
a1:
	nl = m.G1
	if nl == 0 {
		goto a2
	}
	bn = ep
g:
	nm = m.G1
	if base.B2i32(nm == 0)|base.B2i32(em == 1) != 0 {
		goto a3
	}
	h2 = bn
a4:
	np = m.G1
	if np == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	nA = m.G1
	if nA == 1 {
		b1 = g
		b2 = as
		b3 = c
		b4 = q
		b5 = ek
		b6 = el
		b7 = aY
		b8 = e
		b9 = 0
		goto d
	}
	h6 = eq
	goto ac
aS:
	mY = m.G2
	mZ = m.G2
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	*(*int32)(unsafe.Add(a, uint32(mY))) = m0 - 4
	m1 = m.G2
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	r = m3
	goto aT
E:
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(nr))) = h4
	ns = m.G2
	nt = m.G2
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	h5 = 4
	*(*int32)(unsafe.Add(a, uint32(ns))) = nu + h5
	nv = m.G2
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	*(*int32)(unsafe.Add(a, uint32(nw))) = h3
	nx = m.G2
	ny = m.G2
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	*(*int32)(unsafe.Add(a, uint32(nx))) = nz + h5
	eq = 0
	goto q
aU:
	m5 = m.G2
	m6 = m.G2
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	*(*int32)(unsafe.Add(a, uint32(m5))) = m7 - 4
	m8 = m.G2
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	em = na
	goto aV
aW:
	hT = 0
	cR = base.B2i32(r == hT) | base.B2i32(r&3 != hT)
	goto aX
aY:
	if cR == 0 {
		goto a6
	}
	hU = base.I32_rotl(r, int32(31))
	if int32(1)<<(uint(hU)%32)&43 != 0 {
		goto a7
	}
	hV = 0
a8:
	if hV != 0 {
		goto h
	}
	en = r&1 | 20
a9:
	if uint32(en) < 4 {
		goto r
	}
	if en == 26 {
		goto ba
	}
	if cR != 0 {
		goto h
	}
	eo = *(*int32)(unsafe.Add(a, uint32(r)))
	if eo&31 != 26 {
		goto h
	}
	if eo&127002 == 53274 {
		goto h
	}
	if eo&131072 != 0 {
		goto bb
	}
	hY = 1610612736
bc:
	hZ = hY
bd:
	if hZ&67633151 != 0 {
		bn = r
		goto g
	}
r:
	ng = *(*int32)(unsafe.Add(a, uint32(r+4)))
	nh = *(*int32)(unsafe.Add(a, _consts[31]))
	if ng != nh {
		bn = r
		goto g
	}
	goto aZ
be:
	if cb&131072 != 0 {
		bn = r
		goto g
	}
	goto r
h:
	nf = *(*int32)(unsafe.Add(a, uint32(r+8)))
	hZ = nf
	goto bd
a6:
	nd = *(*int32)(unsafe.Add(a, uint32(r)))
	en = nd & 31
	goto a9
a7:
	hV = base.B2i32(uint32(hU) <= 5)
	goto a8
ba:
	if cR != 0 {
		goto s
	}
	cb = *(*int32)(unsafe.Add(a, uint32(r)))
	if cb&127007 == 53274 {
		goto be
	}
	if cb&31 != 26 {
		goto s
	}
	if cb&127002 == 53274 {
		goto s
	}
	if cb&131072 != 0 {
		goto bf
	}
	hW = 1610612736
bg:
	hX = hW
bh:
	if hX&67633151 == 0 {
		goto r
	}
	bn = r
	goto g
s:
	ne = *(*int32)(unsafe.Add(a, uint32(r+8)))
	hX = ne
	goto bh
bf:
	hW = 1879048193
	goto bg
bb:
	hY = 1879048193
	goto bc
a0:
	m.StepsLeft = b - 1
	nj = Fn5880(m, r)
	a = m.M
	b = m.StepsLeft
	nk = m.G1
	if nk == 1 {
		h3 = r
		h4 = 0
		goto E
	}
	ep = nj
	goto a1
a2:
	eq = ep
	goto q
a3:
	m.StepsLeft = b - 1
	nn = Fn5926(m, bn)
	a = m.M
	b = m.StepsLeft
	h1 = 1
	no = m.G1
	if no == h1 {
		h3 = bn
		h4 = h1
		goto E
	}
	h2 = nn
	goto a4
a5:
	eq = h2
	goto q
ad:
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	nD = *(*int32)(unsafe.Add(a, uint32(as+4)))
	S = nD
	cS = base.B2i32(nC&1 == 0)
	goto ae
af:
	nF = *(*int32)(unsafe.Add(a, _consts[35]))
	hu = base.I64_extend_i32_u(nF+x) + 2198850233
	mb = 0
	cL = 32
	mc = 772520036
	md = int64(uint64(hu) >> (uint(cL) % 64))
	hv = 4294967295
	me = 3924458997
	mf = hu & hv
	mg = me * mf
	mh = int64(uint64(mg)>>(uint(cL)%64)) + me*md
	mi = mf*mc + mh&hv
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = hu*mb + mb + mc*md + int64(uint64(mh)>>(uint(cL)%64)) + int64(uint64(mi)>>(uint(cL)%64))
	*(*int64)(unsafe.Add(a, uint32(e))) = mg&hv | mi<<(uint(cL)%64)
	s9 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	ta = *(*int64)(unsafe.Add(a, uint32(e)))
	cT = base.I32_wrap_i64(s9 ^ ta)
	goto ai
ag:
	m.StepsLeft = b - 1
	nH = Fn3077(m, x, 1924)
	a = m.M
	b = m.StepsLeft
	h7 = 1
	nI = m.G1
	if nI == h7 {
		b1 = g
		b2 = as
		b3 = c
		b4 = x
		b5 = S
		b6 = cS
		b7 = aY
		b8 = e
		b9 = h7
		goto d
	}
	h8 = nH
	goto ah
aj:
	m.StepsLeft = b - 1
	Fn3108(m, c, x, S, cT)
	a = m.M
	b = m.StepsLeft
	nK = m.G1
	if nK == 1 {
		b1 = g
		b2 = as
		b3 = c
		b4 = x
		b5 = S
		b6 = cT
		b7 = aY
		b8 = e
		b9 = 2
		goto d
	}
	goto ak
al:
	cU = cT
	goto am
an:
	if cU != 0 {
		cc = cU
		goto A
	}
	er = x & 3
	if er != 0 {
		cc = er
		goto A
	}
	es = er
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn2819(m, c, x)
	a = m.M
	b = m.StepsLeft
	nO = m.G1
	if nO == 1 {
		b1 = g
		b2 = as
		b3 = c
		b4 = x
		b5 = S
		b6 = es
		b7 = aY
		b8 = e
		b9 = 3
		goto d
	}
	goto aq
ar:
	cV = x
	goto as
at:
	if cV != 0 {
		goto o
	}
	if S&3 != 0 {
		goto o
	}
	goto au
av:
	m.StepsLeft = b - 1
	Fn2819(m, c, S)
	a = m.M
	b = m.StepsLeft
	nS = m.G1
	if nS == 1 {
		b1 = g
		b2 = as
		b3 = c
		b4 = cV
		b5 = S
		b6 = cc
		b7 = aY
		b8 = e
		b9 = 4
		goto d
	}
	goto o
aw:
	h9 = as + 8
	cW = aY + 2
	ia = base.B2i32(cW < g)
	if cW < g {
		as = h9
		hL = ia
		hM = S
		eg = cc
		aY = cW
		goto W
	}
	ib = h9
	ic = ia
	id = cW
	goto ax
ay:
	nW = m.G1
	if nW == 2 {
		goto bi
	}
	et = d
	cd = 0
	eu = d
	ev = d
	ew = d
	T = k
	U = g
	j = c
	ce = d
	cf = d
bj:
	ob = m.G1
	if ob == 2 {
		goto bk
	}
	s = d
bl:
	oi = m.G1
	ie = 0
	if base.B2i32(oi == ie)|base.B2i32(s == ie) != 0 {
		goto bm
	}
	f = ew
bn:
	oM = m.G1
	if oM == 0 {
		goto bo
	}
	bo = et
	cg = eu
	cY = ev
bp:
	oP = m.G1
	if oP == 0 {
		goto bq
	}
	ch = bo
	cZ = cd
	aZ = cg
	bG = cY
	bH = ce
	bI = cf
br:
	oS = m.G1
	if ch != 0 {
		goto bs
	}
	im = 1
bt:
	if im != 0 {
		goto bu
	}
	eA = cZ
bv:
	oX = m.G1
	if oX == 0 {
		goto bw
	}
	bp = ch
	c0 = eA
bx:
	oZ = m.G1
	if base.B2i32(oZ == 0)|base.B2i32(s == 2) != 0 {
		goto by
	}
	ci = c0
bz:
	o2 = m.G1
	if o2 == 0 {
		goto bA
	}
	ip = aZ
bB:
	c1 = bp
	bq = ci
	c2 = ip
t:
	o3 = m.G1
	if o3 == 0 {
		goto bC
	}
	iv = c1
	iw = c2
bD:
	ix = iv
	ck = bq
	cl = iw
	br = bG
	H = bH
	I = bI
bE:
	o5 = m.G1
	if o5 == 0 {
		goto bF
	}
	c3 = ix
bG:
	o7 = m.G1
	if o7 == 0 {
		goto bH
	}
	c4 = c3
bI:
	o8 = m.G1
	if o8 == 0 {
		goto bJ
	}
	c5 = T
	c6 = U
bK:
	pb = m.G1
	if base.B2i32(pb == 0)|base.B2i32(s == 3) != 0 {
		goto bL
	}
bM:
	pd = m.G1
	if pd == 0 {
		d0 = g
		d1 = k
		d2 = c
		d3 = l
		d4 = n
		d5 = o
		d6 = p
		cK = e
		goto u
	}
	eD = c5
	au = c6
bN:
	pe = m.G1
	if pe == 0 {
		goto bO
	}
	iz = c4
	iA = cl
bP:
	iB = iz
	iC = ck
	bs = iA
	iD = br
	aM = eD
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pf = m.G1
	if pf == 0 {
		goto bR
	}
	c8 = iB
	c9 = iC
	J = iD
bS:
	pi = m.G1
	if pi == 0 {
		goto bT
	}
	eG = c8
bU:
	pl = m.G1
	if base.B2i32(pl == 0)|base.B2i32(s == 4) != 0 {
		goto bV
	}
	iY = J
bW:
	co = eG
	V = iY
i:
	p0 = m.G1
	if p0 == 0 {
		goto bX
	}
	aN = co
bY:
	p2 = m.G1
	if base.B2i32(p2 == 0)|base.B2i32(s == 5) != 0 {
		goto bZ
	}
	iZ = c9
b0:
	p5 = m.G1
	if p5 != 0 {
		goto b1
	}
	db = base.B2i32(V == 0)
b2:
	p6 = m.G1
	if p6 == 0 {
		goto b3
	}
	eN = db
b4:
	p7 = m.G1
	if base.B2i32(p7 == 0)|base.B2i32(s == 6) != 0 {
		goto b5
	}
b6:
	bK = eN
F:
	p9 = m.G1
	if p9 != 0 {
		goto b7
	}
	dc = base.B2i32(aN == 0)
b8:
	qa = m.G1
	if qa == 0 {
		goto b9
	}
	eP = dc
ca:
	qb = m.G1
	if base.B2i32(qb == 0)|base.B2i32(s == 7) != 0 {
		goto cb
	}
cc:
	cp = eP
G:
	qd = m.G1
	if qd == 0 {
		goto cd
	}
	eQ = aN
	eR = bs
	eS = aM
ce:
	qe = m.G1
	if qe == 0 {
		gR = g
		gS = k
		gT = c
		lF = eQ
		gU = l
		lG = bK
		lH = eR
		lI = cp
		gV = n
		lJ = f
		gW = o
		lK = eS
		lL = au
		lM = s
		lN = j
		gX = p
		gY = e
		lO = H
		lP = I
		goto cf
	}
	bu = eQ
	bv = bK
	bw = eR
	bx = cp
	a0 = eS
	a1 = au
H:
	qf = m.G1
	if base.B2i32(qf == 0)|base.B2i32(s == 8) != 0 {
		goto cg
	}
	lm = g
	ln = k
	lo = c
	lp = bu
	lq = l
	lr = bv
	ls = bw
	lt = bx
	lu = n
	lv = f
	lw = o
	lx = a0
	ly = a1
	lz = s
	lA = j
	lB = p
	lC = e
	lD = H
	lE = I
ch:
	gR = lm
	gS = ln
	gT = lo
	lF = lp
	gU = lq
	lG = lr
	lH = ls
	lI = lt
	gV = lu
	lJ = lv
	gW = lw
	lK = lx
	lL = ly
	lM = lz
	lN = lA
	gX = lB
	gY = lC
	lO = lD
	lP = lE
cf:
	sd = m.G1
	if sd == 0 {
		d0 = gR
		d1 = gS
		d2 = gT
		d3 = gU
		d4 = gV
		d5 = gW
		d6 = gX
		cK = gY
		goto u
	}
	gZ = gR
	g0 = gS
	g1 = gT
	g2 = lF
	g3 = gU
	g4 = lG
	g5 = lH
	g6 = lI
	g7 = gV
	g8 = lJ
	g9 = gW
	ha = lK
	lQ = lL
	hb = lM
	hc = lN
	hd = gX
	he = gY
	hf = lO
	hg = lP
ci:
	se = m.G1
	if se == 0 {
		goto cj
	}
	dY = lQ
ck:
	sg = m.G1
	if base.B2i32(sg == 0)|base.B2i32(hb == 9) != 0 {
		goto cl
	}
cm:
	si = m.G1
	if si == 0 {
		goto cn
	}
	hh = gZ
	hi = g0
	hj = g1
	lR = g2
	hk = g3
	lS = g4
	hl = g5
	lT = g6
	hm = g7
	lU = g8
	hn = g9
	lV = ha
	lW = dY
	lX = hb
	lY = hc
	ho = hd
	hp = he
	lZ = hf
	l3 = hg
co:
	sj = m.G1
	if base.B2i32(sj == 0)|base.B2i32(lX == 10) != 0 {
		goto cp
	}
cq:
	sO = m.G1
	if sO == 0 {
		goto cr
	}
	d0 = hh
	d1 = hi
	d2 = hj
	d3 = hk
	d4 = hm
	d5 = hn
	d6 = ho
	cK = hp
u:
	sY = m.G1
	if sY == 1 {
		b1 = d0
		b2 = d1
		b3 = d2
		b4 = d3
		b5 = d4
		b6 = d5
		b7 = d6
		b8 = cK
		b9 = 5
		goto d
	}
	ma = cK
	goto az
bi:
	nX = m.G2
	nY = m.G2
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	*(*int32)(unsafe.Add(a, uint32(nX))) = nZ - 40
	n0 = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(n0)))
	n1 = *(*int32)(unsafe.Add(a, uint32(at)))
	n2 = *(*int32)(unsafe.Add(a, uint32(at)+12))
	n3 = *(*int32)(unsafe.Add(a, uint32(at)+16))
	n4 = *(*int32)(unsafe.Add(a, uint32(at)+20))
	n5 = *(*int32)(unsafe.Add(a, uint32(at)+28))
	n6 = *(*int32)(unsafe.Add(a, uint32(at)+32))
	n7 = *(*int32)(unsafe.Add(a, uint32(at)+36))
	n8 = *(*int32)(unsafe.Add(a, uint32(at)+4))
	n9 = *(*int32)(unsafe.Add(a, uint32(at)+24))
	oa = *(*int32)(unsafe.Add(a, uint32(at)+8))
	et = n2
	cd = n9
	eu = n3
	ev = n4
	ew = n5
	T = n8
	U = n1
	j = oa
	ce = n6
	cf = n7
	goto bj
a:
	sP = m.G2
	sQ = *(*int32)(unsafe.Add(a, uint32(sP)))
	*(*int32)(unsafe.Add(a, uint32(sQ))) = ar
	sR = m.G2
	sS = m.G2
	sT = *(*int32)(unsafe.Add(a, uint32(sS)))
	*(*int32)(unsafe.Add(a, uint32(sR))) = sT + 4
	sU = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(sU)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = al
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(aL)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(aL)+20)) = ag
	*(*int32)(unsafe.Add(a, uint32(aL)+24)) = ae
	*(*int32)(unsafe.Add(a, uint32(aL)+28)) = ai
	*(*int32)(unsafe.Add(a, uint32(aL)+32)) = ap
	*(*int32)(unsafe.Add(a, uint32(aL)+36)) = aq
	sV = m.G2
	sW = m.G2
	sX = *(*int32)(unsafe.Add(a, uint32(sW)))
	*(*int32)(unsafe.Add(a, uint32(sV))) = sX + 40
	d0 = Z
	d1 = aa
	d2 = ab
	d3 = ad
	d4 = ah
	d5 = aj
	d6 = an
	cK = ao
	goto u
bk:
	oc = m.G2
	od = m.G2
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	*(*int32)(unsafe.Add(a, uint32(oc))) = oe - 4
	of = m.G2
	og = *(*int32)(unsafe.Add(a, uint32(of)))
	oh = *(*int32)(unsafe.Add(a, uint32(og)))
	s = oh
	goto bl
bm:
	oj = m.G1
	if oj == 2 {
		goto cs
	}
	cX = j
ct:
	oq = m.G1
	or = m.G1
	if or == 2 {
		goto cu
	}
	ig = 0
cv:
	if base.B2i32(oq == 0)|base.B2i32(ig == 0) != 0 {
		goto cw
	}
	ih = cX
cx:
	oA = m.G1
	if oA == 0 {
		ij = ih
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	oL = m.G1
	if oL == 1 {
		Z = g
		aa = k
		ab = c
		ac = et
		ad = l
		ae = cd
		af = eu
		ag = ev
		ah = n
		ai = ew
		aj = o
		ak = T
		al = U
		am = j
		an = p
		ao = e
		ap = ce
		aq = cf
		ar = 0
		goto a
	}
	f = ij
	goto bn
cs:
	ok = m.G2
	ol = m.G2
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	*(*int32)(unsafe.Add(a, uint32(ok))) = om - 4
	on = m.G2
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	cX = op
	goto ct
cy:
	oB = m.G2
	oC = *(*int32)(unsafe.Add(a, uint32(oB)))
	*(*int32)(unsafe.Add(a, uint32(oC))) = 0
	oD = m.G2
	oE = m.G2
	oF = *(*int32)(unsafe.Add(a, uint32(oE)))
	ii = 4
	*(*int32)(unsafe.Add(a, uint32(oD))) = oF + ii
	oG = m.G2
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	*(*int32)(unsafe.Add(a, uint32(oH))) = cX
	oI = m.G2
	oJ = m.G2
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	*(*int32)(unsafe.Add(a, uint32(oI))) = oK + ii
	ij = 0
	goto I
cu:
	os = m.G2
	ot = m.G2
	ou = *(*int32)(unsafe.Add(a, uint32(ot)))
	*(*int32)(unsafe.Add(a, uint32(os))) = ou - 4
	ov = m.G2
	ow = *(*int32)(unsafe.Add(a, uint32(ov)))
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	ig = ox
	goto cv
cw:
	m.StepsLeft = b - 1
	oy = Fn3100(m, cX)
	a = m.M
	b = m.StepsLeft
	oz = m.G1
	if oz == 1 {
		goto cy
	}
	ih = oy
	goto cx
bo:
	oN = *(*int32)(unsafe.Add(a, uint32(f+16)))
	oO = base.I32_div_s(U, int32(2))
	ik = oN + oO
	il = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	bo = ik
	cg = base.B2i32(uint32(ik) <= uint32(int32(1)<<(uint(il)%32)))
	cY = il
	goto bp
bq:
	if cg != 0 {
		ix = bo
		ck = cd
		cl = cg
		br = cY
		H = ce
		I = cf
		goto bE
	}
	if 134217728 <= uint32(bo) {
		gZ = g
		g0 = k
		g1 = c
		g2 = bo
		g3 = l
		g4 = cd
		g5 = cg
		g6 = cY
		g7 = n
		g8 = f
		g9 = o
		ha = T
		lQ = U
		hb = s
		hc = j
		hd = p
		he = e
		hf = ce
		hg = cf
		goto ci
	}
	ex = 32 - base.I32_clz(bo)
	ey = ex << 3
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(ey)+uint32(_consts[36]))))
	oR = int32(*(*uint8)(unsafe.Add(a, uint32(ey)+uint32(_consts[37]))))
	ch = base.B2i32(15 < uint32(bo))
	cZ = ey
	aZ = int32(12) << (uint(ex) % 32)
	bG = ex
	bH = oQ
	bI = oR
	goto br
bs:
	im = oS
	goto bt
bu:
	oT = m.G1
	if base.B2i32(oT == 0)|base.B2i32(s == 1) != 0 {
		goto cz
	}
	ez = cZ
cA:
	oW = m.G1
	if oW == 0 {
		c1 = ch
		bq = ez
		c2 = aZ
		goto t
	}
	eA = ez
	goto bv
cz:
	m.StepsLeft = b - 1
	oU = Fn2944(m, aZ)
	a = m.M
	b = m.StepsLeft
	in = 1
	oV = m.G1
	if oV == in {
		Z = g
		aa = k
		ab = c
		ac = ch
		ad = l
		ae = cZ
		af = aZ
		ag = bG
		ah = n
		ai = f
		aj = o
		ak = T
		al = U
		am = j
		an = p
		ao = e
		ap = bH
		aq = bI
		ar = in
		goto a
	}
	ez = oU
	goto cA
bw:
	oY = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[38])))
	io = oY << 2
	bp = io
	c0 = aZ + io
	goto bx
by:
	m.StepsLeft = b - 1
	o0 = Fn2944(m, c0)
	a = m.M
	b = m.StepsLeft
	o1 = m.G1
	if o1 == 1 {
		Z = g
		aa = k
		ab = c
		ac = bp
		ad = l
		ae = c0
		af = aZ
		ag = bG
		ah = n
		ai = f
		aj = o
		ak = T
		al = U
		am = j
		an = p
		ao = e
		ap = bH
		aq = bI
		ar = 2
		goto a
	}
	ci = o0
	goto bz
bA:
	cj = ci + aZ
	if cj == 0 {
		c1 = bp
		bq = ci
		c2 = cj
		goto t
	}
	if bp == 0 {
		c1 = bp
		bq = ci
		c2 = cj
		goto t
	}
	base.MemoryFill(m, cj, int32(0), bp)
	ip = cj
	goto bB
bC:
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	iq = int32(1) << (uint(eB) % 32)
	mj = base.I64_extend_i32_u(iq) * 12
	if base.I32_wrap_i64(int64(uint64(mj)>>32)) != 0 {
		hh = g
		hi = k
		hj = c
		lR = eB
		hk = l
		lS = bq
		hl = iq
		lT = bG
		hm = n
		lU = f
		hn = o
		lV = T
		lW = U
		lX = s
		lY = j
		ho = p
		hp = e
		lZ = bH
		l3 = bI
		goto co
	}
	ir = *(*int32)(unsafe.Add(a, uint32(f+20)))
	is = base.I32_wrap_i64(mj)
	if is != 0 {
		goto cB
	}
cC:
	if !(5 <= uint32(eB)) {
	}
	m.StepsLeft = b - 1
	Fn2967(m, ir)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f+20))) = bq
	*(*uint8)(unsafe.Add(a, uint32(f+2))) = uint8(bH)
	it = 1
	*(*uint8)(unsafe.Add(a, uint32(f+it))) = uint8(bI)
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bG)
	eC = f + 3
	o4 = int32(*(*uint8)(unsafe.Add(a, uint32(eC))))
	iu = o4 + it
	*(*uint8)(unsafe.Add(a, uint32(eC))) = uint8(iu)
	iv = eC
	iw = iu
	goto bD
cB:
	base.MemoryCopy(m, bq, ir, is)
	goto cC
bF:
	o6 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	c3 = o6
	goto bG
bH:
	if c3 != 0 {
		bu = c3
		bv = ck
		bw = cl
		bx = br
		a0 = T
		a1 = U
		goto H
	}
	c4 = base.B2i32(2 < U)
	goto bI
bJ:
	if c4 != 0 {
		eD = T
		au = U
		goto bN
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(T)))
	pa = *(*int32)(unsafe.Add(a, uint32(T+4)))
	c5 = pa
	c6 = o9
	goto bK
bL:
	m.StepsLeft = b - 1
	Fn5844(m, f, j, c6, c5)
	a = m.M
	b = m.StepsLeft
	pc = m.G1
	if pc == 1 {
		Z = g
		aa = k
		ab = c
		ac = c4
		ad = l
		ae = ck
		af = cl
		ag = br
		ah = n
		ai = f
		aj = o
		ak = c5
		al = c6
		am = j
		an = p
		ao = e
		ap = H
		aq = I
		ar = 3
		goto a
	}
	goto bM
bO:
	iy = base.B2i32(4 < uint32(br))
	if 4 < uint32(br) {
		bu = iy
		bv = ck
		bw = cl
		bx = br
		a0 = eD
		a1 = au
		goto H
	}
	iz = iy
	iA = 0
	goto bP
bR:
	bJ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if bJ == 0 {
		goto J
	}
	if bJ&3 != 0 {
		goto J
	}
	cm = bJ + 4
j:
	c7 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if c7 == 0 {
		goto cD
	}
	pg = int32(*(*uint16)(unsafe.Add(a, uint32(c7))))
	if pg&8220 != 0 {
		goto cE
	}
	iG = c7
cF:
	iH = iG
cG:
	iI = *(*int32)(unsafe.Add(a, _consts[31]))
	c8 = base.B2i32(iH != iI)
	c9 = iI
	J = bJ
	goto bS
J:
	switch bJ {
	case 0:
		cm = 18652948
		goto j
	default:
	case 2:
		goto cH
	case 6:
		goto cI
	}
	if bJ&1 != 0 {
		goto cJ
	}
	iE = 18654428
cK:
	cm = iE
	goto j
cI:
	cm = 18652944
	goto j
cH:
	cm = 18652940
	goto j
cJ:
	iE = 18652876
	goto cK
cD:
	iH = 0
	goto cG
cE:
	iF = c7
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eE = *(*int32)(unsafe.Add(a, uint32(iF+20)))
	ph = int32(*(*uint16)(unsafe.Add(a, uint32(eE))))
	if ph&8220 != 0 {
		iF = eE
		goto cL
	}
	iG = eE
	goto cF
bT:
	if c8 != 0 {
		co = c8
		V = J
		goto i
	}
	pj = base.B2i32(J == 0)
	if J == 0 {
		co = pj
		V = J
		goto i
	}
	iJ = J & 3
	if iJ != 0 {
		co = iJ
		V = J
		goto i
	}
	pk = int32(*(*uint8)(unsafe.Add(a, uint32(J)+1)))
	eF = pk & 8
	if eF != 0 {
		co = eF
		V = J
		goto i
	}
	eG = eF
	goto bU
bV:
	iK = 0
	pm = m.G1
	if pm == 2 {
		goto cM
	}
	t = J
cN:
	pt = m.G1
	if pt == 2 {
		goto cO
	}
	eH = iK
cP:
	pA = m.G1
	if pA == 0 {
		goto cQ
	}
	da = iK
cR:
	pB = m.G1
	if pB == 0 {
		goto cS
	}
cT:
	pH = m.G1
	iS = 0
	if base.B2i32(pH == iS)|base.B2i32(eH == iS) != 0 {
		goto cU
	}
	eK = t
cV:
	pK = m.G1
	if pK == 0 {
		goto cW
	}
	bt = eK
k:
	pL = m.G1
	if base.B2i32(pL == 0)|base.B2i32(eH == 1) != 0 {
		goto cX
	}
	iU = bt
cY:
	pO = m.G1
	if pO == 0 {
		goto cZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	pZ = m.G1
	if pZ == 1 {
		Z = g
		aa = k
		ab = c
		ac = eG
		ad = l
		ae = c9
		af = bs
		ag = J
		ah = n
		ai = f
		aj = o
		ak = aM
		al = au
		am = j
		an = p
		ao = e
		ap = H
		aq = I
		ar = 4
		goto a
	}
	iY = eL
	goto bW
cM:
	pn = m.G2
	po = m.G2
	pp = *(*int32)(unsafe.Add(a, uint32(po)))
	*(*int32)(unsafe.Add(a, uint32(pn))) = pp - 4
	pq = m.G2
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	ps = *(*int32)(unsafe.Add(a, uint32(pr)))
	t = ps
	goto cN
K:
	pP = m.G2
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)))
	*(*int32)(unsafe.Add(a, uint32(pQ))) = iW
	pR = m.G2
	pS = m.G2
	pT = *(*int32)(unsafe.Add(a, uint32(pS)))
	iX = 4
	*(*int32)(unsafe.Add(a, uint32(pR))) = pT + iX
	pU = m.G2
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	*(*int32)(unsafe.Add(a, uint32(pV))) = iV
	pW = m.G2
	pX = m.G2
	pY = *(*int32)(unsafe.Add(a, uint32(pX)))
	*(*int32)(unsafe.Add(a, uint32(pW))) = pY + iX
	eL = 0
	goto v
cO:
	pu = m.G2
	pv = m.G2
	pw = *(*int32)(unsafe.Add(a, uint32(pv)))
	*(*int32)(unsafe.Add(a, uint32(pu))) = pw - 4
	px = m.G2
	py = *(*int32)(unsafe.Add(a, uint32(px)))
	pz = *(*int32)(unsafe.Add(a, uint32(py)))
	eH = pz
	goto cP
cQ:
	iL = 0
	da = base.B2i32(t == iL) | base.B2i32(t&3 != iL)
	goto cR
cS:
	if da == 0 {
		goto c0
	}
	iM = base.I32_rotl(t, int32(31))
	if int32(1)<<(uint(iM)%32)&43 != 0 {
		goto c1
	}
	iN = 0
c2:
	if iN != 0 {
		goto l
	}
	eI = t&1 | 20
c3:
	if uint32(eI) < 4 {
		goto w
	}
	if eI == 26 {
		goto c4
	}
	if da != 0 {
		goto l
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if eJ&31 != 26 {
		goto l
	}
	if eJ&127002 == 53274 {
		goto l
	}
	if eJ&131072 != 0 {
		goto c5
	}
	iQ = 1610612736
c6:
	iR = iQ
c7:
	if iR&67633151 != 0 {
		bt = t
		goto k
	}
w:
	pF = *(*int32)(unsafe.Add(a, uint32(t+4)))
	pG = *(*int32)(unsafe.Add(a, _consts[31]))
	if pF != pG {
		bt = t
		goto k
	}
	goto cT
c8:
	if cn&131072 != 0 {
		bt = t
		goto k
	}
	goto w
l:
	pE = *(*int32)(unsafe.Add(a, uint32(t+8)))
	iR = pE
	goto c7
c0:
	pC = *(*int32)(unsafe.Add(a, uint32(t)))
	eI = pC & 31
	goto c3
c1:
	iN = base.B2i32(uint32(iM) <= 5)
	goto c2
c4:
	if da != 0 {
		goto x
	}
	cn = *(*int32)(unsafe.Add(a, uint32(t)))
	if cn&127007 == 53274 {
		goto c8
	}
	if cn&31 != 26 {
		goto x
	}
	if cn&127002 == 53274 {
		goto x
	}
	if cn&131072 != 0 {
		goto c9
	}
	iO = 1610612736
da:
	iP = iO
db:
	if iP&67633151 == 0 {
		goto w
	}
	bt = t
	goto k
x:
	pD = *(*int32)(unsafe.Add(a, uint32(t+8)))
	iP = pD
	goto db
c9:
	iO = 1879048193
	goto da
c5:
	iQ = 1879048193
	goto c6
cU:
	m.StepsLeft = b - 1
	pI = Fn5880(m, t)
	a = m.M
	b = m.StepsLeft
	pJ = m.G1
	if pJ == 1 {
		iV = t
		iW = 0
		goto K
	}
	eK = pI
	goto cV
cW:
	eL = eK
	goto v
cX:
	m.StepsLeft = b - 1
	pM = Fn5926(m, bt)
	a = m.M
	b = m.StepsLeft
	iT = 1
	pN = m.G1
	if pN == iT {
		iV = bt
		iW = iT
		goto K
	}
	iU = pM
	goto cY
cZ:
	eL = iU
	goto v
bX:
	p1 = *(*int32)(unsafe.Add(a, uint32(aM+4)))
	aN = p1
	goto bY
bZ:
	m.StepsLeft = b - 1
	p3 = Fn5821(m, f, V, aN)
	a = m.M
	b = m.StepsLeft
	p4 = m.G1
	if p4 == 1 {
		Z = g
		aa = k
		ab = c
		ac = aN
		ad = l
		ae = c9
		af = bs
		ag = V
		ah = n
		ai = f
		aj = o
		ak = aM
		al = au
		am = j
		an = p
		ao = e
		ap = H
		aq = I
		ar = 5
		goto a
	}
	iZ = p3
	goto b0
b1:
	db = iZ
	goto b2
b3:
	if db != 0 {
		bK = db
		goto F
	}
	eM = V & 3
	if eM != 0 {
		bK = eM
		goto F
	}
	eN = eM
	goto b4
b5:
	m.StepsLeft = b - 1
	Fn2819(m, j, V)
	a = m.M
	b = m.StepsLeft
	p8 = m.G1
	if p8 == 1 {
		Z = g
		aa = k
		ab = c
		ac = aN
		ad = l
		ae = eN
		af = bs
		ag = V
		ah = n
		ai = f
		aj = o
		ak = aM
		al = au
		am = j
		an = p
		ao = e
		ap = H
		aq = I
		ar = 6
		goto a
	}
	goto b6
b7:
	dc = V
	goto b8
b9:
	if dc != 0 {
		cp = dc
		goto G
	}
	eO = aN & 3
	if eO != 0 {
		cp = eO
		goto G
	}
	eP = eO
	goto ca
cb:
	m.StepsLeft = b - 1
	Fn2819(m, j, aN)
	a = m.M
	b = m.StepsLeft
	qc = m.G1
	if qc == 1 {
		Z = g
		aa = k
		ab = c
		ac = aN
		ad = l
		ae = bK
		af = bs
		ag = eP
		ah = n
		ai = f
		aj = o
		ak = aM
		al = au
		am = j
		an = p
		ao = e
		ap = H
		aq = I
		ar = 7
		goto a
	}
	goto cc
cd:
	i0 = aM + 8
	dd = bs + 2
	i1 = base.B2i32(dd < au)
	if dd < au {
		iB = i1
		iC = bK
		bs = dd
		iD = cp
		aM = i0
		goto bQ
	}
	eQ = i1
	eR = dd
	eS = i0
	goto ce
cg:
	qg = m.G1
	if qg == 2 {
		goto dc
	}
	bL = a1
	i2 = 0
	eT = a0
	eU = d
	de = j
	eV = d
	y = f
	eW = d
	eX = d
	eY = d
	eZ = d
	e0 = d
	e1 = d
	e2 = d
	e3 = d
	e4 = d
	e5 = d
	e6 = d
	e7 = d
	e8 = d
	e9 = d
	fa = d
	fb = d
dd:
	qI = m.G1
	if qI == 2 {
		goto de
	}
	df = d
df:
	qP = m.G1
	if qP != 0 {
		goto dg
	}
	dg = base.B2i32(bL <= 0)
dh:
	qQ = m.G1
	if qQ == 0 {
		goto di
	}
	i3 = dg
dj:
	dh = i3
	bM = eT
	i4 = eU
	i5 = eZ
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qR = m.G1
	if qR == 0 {
		goto dl
	}
	cq = i4
	di = i5
dm:
	qU = m.G1
	i6 = 0
	if base.B2i32(qU == i6)|base.B2i32(df == i6) != 0 {
		goto dn
	}
do:
	qW = m.G1
	if qW == 0 {
		goto dp
	}
	i9 = dh
	ja = bM
	jb = di
dq:
	jc = i9
	jd = ja
	je = cq
	jf = jb
dr:
	qX = m.G1
	if qX == 0 {
		goto ds
	}
	av = e0
	aO = e3
	by = e7
	cr = fb
dt:
	aP = bL
	aw = jc
	aQ = jd
	ax = je
	ay = de
	az = eV
	aA = eW
	aB = eX
	aC = eY
	aD = jf
	aE = e1
	aF = e2
	aG = e4
	aH = e5
	aI = e6
	bN = e8
	aJ = e9
	bO = fa
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qY = m.G1
	if qY == 0 {
		goto du
	}
	dk = aP
	fc = aQ
dv:
	qZ = m.G1
	if qZ == 0 {
		goto dw
	}
	jk = dk
	jl = ay
	jm = aC
	jn = aG
	aR = aI
dx:
	jo = jk
	jp = aw
	jq = fc
	dl = ax
	bP = jl
	dm = az
	dn = aA
	jr = aB
	cs = jm
	do = aD
	dp = aE
	dq = aF
	aS = jn
	dr = aH
	ds = aJ
dy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q0 = m.G1
	if q0 == 0 {
		goto dz
	}
	dt = jo
	du = jp
	dv = jq
	K = jr
	D = cs
dA:
	q2 = m.G1
	if q2 == 0 {
		goto dB
	}
	ju = dv
	jv = dp
dC:
	fe = dt
	jw = du
	dw = ju
	jx = dl
	L = bP
	jy = dm
	dx = dn
	jz = do
	aT = jv
	ct = dq
	dy = dr
	cu = ds
dD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q4 = m.G1
	if q4 == 0 {
		goto dE
	}
	N = fe
	cv = jw
	A = dw
	dz = jx
	B = jy
	O = jz
dF:
	q5 = m.G1
	if q5 == 0 {
		goto dG
	}
	E = cv
	cw = dz
	dA = dx
	cx = dy
dH:
	q7 = m.G1
	if q7 == 0 {
		goto dI
	}
	dB = dA
	aK = ct
	u = cu
dJ:
	rc = m.G1
	if base.B2i32(rc == 0)|base.B2i32(df == 1) != 0 {
		goto dK
	}
	a2 = cx
dL:
	rf = m.G1
	if rf == 0 {
		goto dM
	}
	jL = cw
	jM = dB
dN:
	fh = jL
	fi = jM
	fj = aK
	fk = a2
	fl = u
dO:
	rj = m.G1
	if rj == 0 {
		goto dP
	}
	jW = E
	jX = A
	jY = fh
	jZ = L
	j0 = B
	j1 = O
dQ:
	cz = jW
	cA = jX
	bQ = jY
	a3 = jZ
	bR = j0
	bS = fi
	bT = j1
	bU = fj
	bV = fk
	bW = fl
m:
	rp = m.G1
	if rp == 0 {
		goto dR
	}
	j4 = cz
	j5 = cA
	j6 = aT
dS:
	fp = N
	dF = j4
	dG = j5
	dH = bQ
	bX = a3
	dI = bR
	dJ = bS
	dK = bT
	dL = j6
	dM = bU
	dN = bV
	dO = bW
L:
	rq = m.G1
	if rq == 0 {
		goto dT
	}
	j9 = fp
	ka = aS
dU:
	rr = m.G1
	if rr == 0 {
		goto n
	}
	kb = j9
	kc = dF
	dP = dG
	kd = dH
	fq = bX
	ke = dI
	kf = dJ
	kg = K
	kh = D
	ki = dK
	kj = dL
	kk = dM
	kl = ka
	km = dN
	kn = aR
	ko = dO
dV:
	rs = m.G1
	if rs == 0 {
		goto dW
	}
	kt = kb
	ku = kc
	kv = fq
	a4 = ki
	kw = kk
	kx = bN
	aU = bO
dX:
	ky = kt
	kz = ku
	fu = dP
	fv = kd
	kA = kv
	fw = ke
	fx = kf
	fy = kg
	fz = kh
	kB = kj
	W = kw
	fA = kl
	fB = km
	fC = kn
	aV = kx
	fD = ko
dY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rw = m.G1
	if rw == 0 {
		goto dZ
	}
	fE = ky
	fF = kz
	dQ = kA
	X = kB
d0:
	rx = m.G1
	if rx == 0 {
		goto d1
	}
	kI = fE
	kJ = fy
	C = fA
d2:
	z = kI
	v = fF
	kK = fu
	kL = fv
	Y = dQ
	kM = fw
	bz = fx
	bA = kJ
	bY = fz
	bZ = fB
	bB = fC
	a5 = fD
d3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ry = m.G1
	if ry == 0 {
		goto d4
	}
	P = kK
	bC = kL
	aW = kM
d5:
	rE = m.G1
	if rE == 0 {
		goto d6
	}
	dR = bC
	F = aW
	fG = bY
	Q = bZ
d7:
	rG = m.G1
	if rG == 0 {
		goto d8
	}
	cD = dR
	dS = bz
	cE = bA
	R = fG
	G = bB
d9:
	rI = m.G1
	if rI == 0 {
		goto ea
	}
	dT = dS
	w = a5
eb:
	rM = m.G1
	if base.B2i32(rM == 0)|base.B2i32(df == 2) != 0 {
		goto ec
	}
	a6 = cE
ed:
	rP = m.G1
	if rP == 0 {
		goto ee
	}
	kX = v
	kY = cD
	kZ = dT
ef:
	dU = kX
	cF = kY
	cG = kZ
	cH = a6
	cI = w
eg:
	rT = m.G1
	if rT == 0 {
		goto eh
	}
	k4 = dU
	fH = cF
	k5 = cG
	k6 = cH
	k7 = cI
ei:
	rX = m.G1
	if rX == 0 {
		goto ej
	}
	k8 = k4
	k9 = k6
ek:
	fI = k8
	fJ = fH
	fK = k5
	dX = k9
	fL = R
	fM = G
	fN = k7
el:
	rZ = m.G1
	if rZ == 0 {
		goto em
	}
	ld = fI
	fO = P
	le = fJ
	fP = F
	lf = fK
	lg = dX
	lh = fL
	li = Q
	lj = fM
	lk = fN
en:
	r0 = m.G1
	if r0 == 0 {
		goto eo
	}
ep:
	a7 = ld
	a8 = fO
	a9 = le
	ba = Y
	bb = fP
	bc = lf
	bd = lg
	be = lh
	bf = C
	bg = li
	bh = lj
	bi = lk
c:
	r1 = m.G1
	if r1 == 0 {
		goto eq
	}
n:
	gz = g
	gA = k
	gB = c
	gC = bu
	gD = l
	gE = bv
	gF = bw
	gG = bx
	gH = n
	gI = f
	gJ = o
	gK = a0
	gL = a1
	ll = s
	gM = j
	gN = p
	gO = e
	gP = H
	gQ = I
er:
	sc = m.G1
	if sc == 1 {
		Z = gz
		aa = gA
		ab = gB
		ac = gC
		ad = gD
		ae = gE
		af = gF
		ag = gG
		ah = gH
		ai = gI
		aj = gJ
		ak = gK
		al = gL
		am = gM
		an = gN
		ao = gO
		ap = gP
		aq = gQ
		ar = 8
		goto a
	}
	lm = gz
	ln = gA
	lo = gB
	lp = gC
	lq = gD
	lr = gE
	ls = gF
	lt = gG
	lu = gH
	lv = gI
	lw = gJ
	lx = gK
	ly = gL
	lz = ll
	lA = gM
	lB = gN
	lC = gO
	lD = gP
	lE = gQ
	goto ch
dc:
	qh = m.G2
	qi = m.G2
	qj = *(*int32)(unsafe.Add(a, uint32(qi)))
	*(*int32)(unsafe.Add(a, uint32(qh))) = qj - 92
	qk = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(qk)))
	ql = *(*int32)(unsafe.Add(a, uint32(h)))
	qm = *(*int32)(unsafe.Add(a, uint32(h)+8))
	qn = *(*int32)(unsafe.Add(a, uint32(h)+12))
	qo = *(*int32)(unsafe.Add(a, uint32(h)+16))
	qp = *(*int32)(unsafe.Add(a, uint32(h)+20))
	qq = *(*int32)(unsafe.Add(a, uint32(h)+24))
	qr = *(*int32)(unsafe.Add(a, uint32(h)+28))
	qs = *(*int32)(unsafe.Add(a, uint32(h)+32))
	qt = *(*int32)(unsafe.Add(a, uint32(h)+36))
	qu = *(*int32)(unsafe.Add(a, uint32(h)+40))
	qv = *(*int32)(unsafe.Add(a, uint32(h)+44))
	qw = *(*int32)(unsafe.Add(a, uint32(h)+48))
	qx = *(*int32)(unsafe.Add(a, uint32(h)+52))
	qy = *(*int32)(unsafe.Add(a, uint32(h)+56))
	qz = *(*int32)(unsafe.Add(a, uint32(h)+60))
	qA = *(*int32)(unsafe.Add(a, uint32(h)+64))
	qB = *(*int32)(unsafe.Add(a, uint32(h)+68))
	qC = *(*int32)(unsafe.Add(a, uint32(h)+72))
	qD = *(*int32)(unsafe.Add(a, uint32(h)+76))
	qE = *(*int32)(unsafe.Add(a, uint32(h)+80))
	qF = *(*int32)(unsafe.Add(a, uint32(h)+84))
	qG = *(*int32)(unsafe.Add(a, uint32(h)+88))
	qH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bL = qH
	i2 = qo
	eT = qm
	eU = qp
	de = qn
	eV = qq
	y = ql
	eW = qr
	eX = qs
	eY = qt
	eZ = qu
	e0 = qv
	e1 = qw
	e2 = qx
	e3 = qy
	e4 = qz
	e5 = qB
	e6 = qA
	e7 = qC
	e8 = qD
	e9 = qE
	fa = qF
	fb = qG
	goto dd
y:
	r3 = m.G2
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)))
	*(*int32)(unsafe.Add(a, uint32(r4))) = gy
	r5 = m.G2
	r6 = m.G2
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)))
	*(*int32)(unsafe.Add(a, uint32(r5))) = r7 + 4
	r8 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(r8)))
	*(*int32)(unsafe.Add(a, uint32(i))) = y
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = fV
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = fX
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = f2
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = fW
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = f0
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = f6
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = f8
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = f9
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = gb
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = gd
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = gg
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = gh
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = gi
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = gj
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = gk
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = gn
	*(*int32)(unsafe.Add(a, uint32(i)+68)) = gl
	*(*int32)(unsafe.Add(a, uint32(i)+72)) = gq
	*(*int32)(unsafe.Add(a, uint32(i)+76)) = gr
	*(*int32)(unsafe.Add(a, uint32(i)+80)) = gt
	*(*int32)(unsafe.Add(a, uint32(i)+84)) = gu
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = gv
	r9 = m.G2
	sa = m.G2
	sb = *(*int32)(unsafe.Add(a, uint32(sa)))
	*(*int32)(unsafe.Add(a, uint32(r9))) = sb + 92
	gz = fS
	gA = fT
	gB = fU
	gC = fY
	gD = fZ
	gE = f1
	gF = f3
	gG = f4
	gH = f5
	gI = f7
	gJ = ga
	gK = gc
	gL = ge
	ll = gf
	gM = gm
	gN = gp
	gO = gs
	gP = gw
	gQ = gx
	goto er
de:
	qJ = m.G2
	qK = m.G2
	qL = *(*int32)(unsafe.Add(a, uint32(qK)))
	*(*int32)(unsafe.Add(a, uint32(qJ))) = qL - 4
	qM = m.G2
	qN = *(*int32)(unsafe.Add(a, uint32(qM)))
	qO = *(*int32)(unsafe.Add(a, uint32(qN)))
	df = qO
	goto df
dg:
	dg = i2
	goto dh
di:
	if dg != 0 {
		jc = dg
		jd = eT
		je = eU
		jf = eZ
		goto dr
	}
	i3 = 0
	goto dj
dl:
	qS = *(*int32)(unsafe.Add(a, uint32(bM+4)))
	qT = *(*int32)(unsafe.Add(a, uint32(bM)))
	cq = qT
	di = qS
	goto dm
dn:
	m.StepsLeft = b - 1
	Fn5844(m, y, de, cq, di)
	a = m.M
	b = m.StepsLeft
	qV = m.G1
	if qV == 1 {
		fS = g
		fT = k
		fU = c
		fV = bL
		fW = dh
		fX = bM
		fY = bu
		fZ = l
		f0 = cq
		f1 = bv
		f2 = de
		f3 = bw
		f4 = bx
		f5 = n
		f6 = eV
		f7 = f
		f8 = eW
		f9 = eX
		ga = o
		gb = eY
		gc = a0
		gd = di
		ge = a1
		gf = s
		gg = e0
		gh = e1
		gi = e2
		gj = e3
		gk = e4
		gl = e5
		gm = j
		gn = e6
		gp = p
		gq = e7
		gr = e8
		gs = e
		gt = e9
		gu = fa
		gv = fb
		gw = H
		gx = I
		gy = 0
		goto y
	}
	goto do
dp:
	i7 = bM + 8
	dj = dh + 2
	i8 = base.B2i32(dj < bL)
	if dj < bL {
		dh = dj
		bM = i7
		i4 = cq
		i5 = i8
		goto dk
	}
	i9 = dj
	ja = i7
	jb = i8
	goto dq
ds:
	av = y + 20
	aO = y + 16
	by = y + 3
	cr = y + 8
	goto dt
du:
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	dk = base.B2i32(4 < uint32(jg))
	fc = jg
	goto dv
dw:
	if dk != 0 {
		kb = dk
		kc = aw
		dP = fc
		kd = ax
		fq = ay
		ke = az
		kf = aA
		kg = aB
		kh = aC
		ki = aD
		kj = aE
		kk = aF
		kl = aG
		km = aH
		kn = aI
		ko = aJ
		goto dV
	}
	jh = *(*int32)(unsafe.Add(a, uint32(aO)))
	ji = y + 4
	fd = *(*int32)(unsafe.Add(a, uint32(ji)))
	if uint32(jh) <= uint32(fd) {
		goto n
	}
	jj = fd * 12
	jk = jj
	jl = jh
	jm = fd
	jn = jj + 24
	aR = ji
	goto dx
dz:
	js = *(*int32)(unsafe.Add(a, uint32(av)))
	jt = js + cs*12
	q1 = *(*int32)(unsafe.Add(a, uint32(jt)))
	dt = cs
	du = js
	dv = base.B2i32(q1 == -1)
	K = jt
	D = cs + 1
	goto dA
dB:
	if dv != 0 {
		fp = dt
		dF = du
		dG = dv
		dH = dl
		bX = bP
		dI = dm
		dJ = dn
		dK = do
		dL = dp
		dM = dq
		dN = dr
		dO = ds
		goto L
	}
	q3 = base.B2i32(uint32(bP) <= uint32(D))
	if uint32(bP) <= uint32(D) {
		fp = dt
		dF = du
		dG = q3
		dH = dl
		bX = bP
		dI = dm
		dJ = dn
		dK = do
		dL = dp
		dM = dq
		dN = dr
		dO = ds
		goto L
	}
	ju = D
	jv = aS
	goto dC
dE:
	jA = *(*int32)(unsafe.Add(a, uint32(av)))
	jB = jA + dw*12
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	N = dw
	cv = jC
	A = jB
	dz = base.B2i32(jC == -1)
	B = jA
	O = fe
	goto dF
dG:
	if dz != 0 {
		cz = cv
		cA = A
		bQ = dz
		a3 = L
		bR = B
		bS = dx
		bT = O
		bU = ct
		bV = dy
		bW = cu
		goto m
	}
	ff = *(*int32)(unsafe.Add(a, uint32(K)))
	q6 = base.B2i32(cv != ff)
	if cv != ff {
		cz = q6
		cA = A
		bQ = ff
		a3 = L
		bR = B
		bS = dx
		bT = O
		bU = ct
		bV = dy
		bW = cu
		goto m
	}
	jD = 4
	jE = *(*int32)(unsafe.Add(a, uint32(A+jD)))
	jF = *(*int32)(unsafe.Add(a, uint32(K+jD)))
	E = y + 12
	cw = jE
	dA = base.B2i32(jE == jF)
	cx = jF
	goto dH
dI:
	if dA != 0 {
		fh = cw
		fi = dA
		fj = ct
		fk = cx
		fl = cu
		goto dO
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(E)))
	q9 = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	ra = *(*int32)(unsafe.Add(a, uint32(cr)))
	rb = *(*int32)(unsafe.Add(a, uint32(ra)))
	dB = rb
	aK = q8
	u = q9
	goto dJ
dK:
	m.StepsLeft = b - 1
	rd = m.T0[dB].(func(*base.Module, int32, int32) int32)(m, cw, cx)
	a = m.M
	b = m.StepsLeft
	jG = 1
	re = m.G1
	if re == jG {
		fS = g
		fT = k
		fU = c
		fV = N
		fW = E
		fX = A
		fY = bu
		fZ = l
		f0 = cw
		f1 = bv
		f2 = L
		f3 = bw
		f4 = bx
		f5 = n
		f6 = B
		f7 = f
		f8 = dB
		f9 = K
		ga = o
		gb = D
		gc = a0
		gd = O
		ge = a1
		gf = s
		gg = av
		gh = aT
		gi = aK
		gj = aO
		gk = aS
		gl = cx
		gm = j
		gn = aR
		gp = p
		gq = by
		gr = bN
		gs = e
		gt = u
		gu = bO
		gv = cr
		gw = H
		gx = I
		gy = jG
		goto y
	}
	a2 = rd
	goto dL
dM:
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	rg = base.B2i32(u != jH)
	if u != jH {
		aP = N
		aw = E
		aQ = A
		ax = rg
		ay = L
		az = B
		aA = u
		aB = K
		aC = D
		aD = O
		aE = aT
		aF = aK
		aG = aS
		aH = a2
		aI = aR
		aJ = u
		goto b
	}
	jI = *(*int32)(unsafe.Add(a, uint32(aO)))
	rh = base.B2i32(jI != L)
	if jI != L {
		aP = N
		aw = E
		aQ = A
		ax = rh
		ay = L
		az = B
		aA = u
		aB = K
		aC = D
		aD = O
		aE = aT
		aF = aK
		aG = aS
		aH = a2
		aI = aR
		aJ = u
		goto b
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(E)))
	ri = base.B2i32(aK != jJ)
	if aK != jJ {
		aP = N
		aw = E
		aQ = A
		ax = ri
		ay = L
		az = B
		aA = u
		aB = K
		aC = D
		aD = O
		aE = aT
		aF = aK
		aG = aS
		aH = a2
		aI = aR
		aJ = u
		goto b
	}
	jK = *(*int32)(unsafe.Add(a, uint32(av)))
	fg = base.B2i32(B != jK)
	if B != jK {
		aP = N
		aw = E
		aQ = A
		ax = fg
		ay = L
		az = B
		aA = u
		aB = K
		aC = D
		aD = O
		aE = aT
		aF = aK
		aG = aS
		aH = a2
		aI = aR
		aJ = u
		goto b
	}
	if a2 != 0 {
		cz = E
		cA = A
		bQ = fg
		a3 = L
		bR = B
		bS = u
		bT = O
		bU = aK
		bV = a2
		bW = u
		goto m
	}
	jL = fg
	jM = u
	goto dN
dP:
	rk = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = rk
	tb = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(K))) = tb
	*(*int32)(unsafe.Add(a, uint32(A))) = -1
	rl = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = rl - 1
	cy = *(*int32)(unsafe.Add(a, uint32(aO)))
	jN = *(*int32)(unsafe.Add(a, uint32(aR)))
	rm = base.B2i32(jN != N)
	if jN != N {
		cz = E
		cA = rm
		bQ = fh
		a3 = cy
		bR = B
		bS = fi
		bT = O
		bU = fj
		bV = fk
		bW = fl
		goto m
	}
	jO = O + 2
	if uint32(jO) < uint32(cy) {
		goto es
	}
	fm = jO
et:
	rn = *(*int32)(unsafe.Add(a, uint32(av)))
	jP = N
	dC = aT + rn
	jQ = B
eu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fn = jP + 1
	jR = base.B2i32(uint32(fn) < uint32(cy))
	if jR == 0 {
		goto ev
	}
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	jS = dC + 12
	ro = base.B2i32(dD == -1)
	if dD == -1 {
		jP = fn
		dC = jS
		jQ = dD
		goto eu
	}
	fo = fn
	jT = jS
	jU = ro
	jV = dD
ew:
	*(*int32)(unsafe.Add(a, uint32(aR))) = fo
	jW = fo
	jX = jT
	jY = jU
	jZ = cy
	j0 = jV
	j1 = fm
	goto dQ
es:
	fm = cy
	goto et
ev:
	fo = fm
	jT = dC
	jU = jR
	jV = jQ
	goto ew
dR:
	j2 = aT + 12
	dE = N + 1
	j3 = base.B2i32(uint32(dE) < uint32(a3))
	if uint32(dE) < uint32(a3) {
		fe = N
		jw = j3
		dw = dE
		jx = bQ
		L = a3
		jy = bR
		dx = bS
		jz = bT
		aT = j2
		ct = bU
		dy = bV
		cu = bW
		goto dD
	}
	j4 = j3
	j5 = dE
	j6 = j2
	goto dS
dT:
	j7 = aS + 12
	j8 = base.B2i32(uint32(D) < uint32(bX))
	if uint32(D) < uint32(bX) {
		jo = j8
		jp = dF
		jq = dG
		dl = dH
		bP = bX
		dm = dI
		dn = dJ
		jr = K
		cs = D
		do = dK
		dp = dL
		dq = dM
		aS = j7
		dr = dN
		ds = dO
		goto dy
	}
	j9 = j8
	ka = j7
	goto dU
dW:
	kp = 2
	rt = int32(*(*uint8)(unsafe.Add(a, uint32(y+kp))))
	ru = *(*int32)(unsafe.Add(a, uint32(dP<<3)+uint32(_consts[38])))
	fr = ru << (uint(kp) % 32)
	if fr != 0 {
		goto ex
	}
	kr = fq
ey:
	fs = *(*int32)(unsafe.Add(a, uint32(aO)))
	ks = y + 4
	ft = *(*int32)(unsafe.Add(a, uint32(ks)))
	rv = base.B2i32(uint32(fs) <= uint32(ft))
	if uint32(fs) <= uint32(ft) {
		goto n
	}
	kt = rv
	ku = fr
	kv = kr
	a4 = rt
	kw = fs
	kx = ft
	aU = ks
	goto dX
ex:
	kq = *(*int32)(unsafe.Add(a, uint32(av)))
	base.MemoryFill(m, int32(int64(kq)+int64(int32(12)<<(uint(dP)%32))), int32(0), fr)
	kr = kq
	goto ey
dZ:
	kC = *(*int32)(unsafe.Add(a, uint32(av)))
	kD = kC + aV*12
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	fE = base.B2i32(kE == -1)
	fF = kC
	dQ = kE
	X = kD
	goto d0
d1:
	if fE != 0 {
		a7 = fF
		a8 = fu
		a9 = fv
		ba = dQ
		bb = fw
		bc = fx
		bd = fy
		be = fz
		bf = fA
		bg = fB
		bh = fC
		bi = fD
		goto c
	}
	kF = -1
	kG = y + 1
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(kG))))
	kI = dQ & int32(int64(kF<<(uint(kH)%32))^int64(kF))
	kJ = kH
	C = kG
	goto d2
d4:
	rz = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	cB = int32(int64(v) + int64(int32(12)<<(uint(rz)%32)))
	switch a4 {
	case 0:
		goto ez
	case 1:
		goto eA
	case 2:
		goto eB
	default:
	}
	rD = *(*int32)(unsafe.Add(a, uint32(cB+z<<2)))
	cC = rD
z:
	P = cC
	bC = base.B2i32(1 < uint32(cC))
	aW = cB
	goto d5
eB:
	rC = *(*int32)(unsafe.Add(a, uint32(cB+z<<2)))
	cC = rC
	goto z
eA:
	rB = int32(*(*uint16)(unsafe.Add(a, uint32(cB+z<<1))))
	cC = rB
	goto z
ez:
	rA = int32(*(*uint8)(unsafe.Add(a, uint32(z+cB))))
	cC = rA
	goto z
d6:
	if bC != 0 {
		kN = P * 12
		kO = kN + v
		kP = *(*int32)(unsafe.Add(a, uint32(kO-24)))
		rF = *(*int32)(unsafe.Add(a, uint32(X)))
		dR = base.B2i32(kP != rF)
		F = kO
		fG = kP
		Q = kN
		goto d7
	}
	bD = aV + 2
	switch a4 {
	case 0:
		ld = v
		fO = bD
		le = bC
		fP = aW
		lf = bz
		lg = bA
		lh = bY
		li = bZ
		lj = bB
		lk = a5
		goto en
	case 1:
		goto eC
	case 2:
		goto eD
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(aW+z<<2))) = bD
	a7 = v
	a8 = bD
	a9 = bC
	ba = Y
	bb = aW
	bc = bz
	bd = bA
	be = bY
	bf = C
	bg = bZ
	bh = bB
	bi = a5
	goto c
eD:
	*(*int32)(unsafe.Add(a, uint32(aW+z<<2))) = bD
	a7 = v
	a8 = bD
	a9 = bC
	ba = Y
	bb = aW
	bc = bz
	bd = bA
	be = bY
	bf = C
	bg = bZ
	bh = bB
	bi = a5
	goto c
eC:
	*(*uint16)(unsafe.Add(a, uint32(aW+z<<1))) = uint16(bD)
	a7 = v
	a8 = bD
	a9 = bC
	ba = Y
	bb = aW
	bc = bz
	bd = bA
	be = bY
	bf = C
	bg = bZ
	bh = bB
	bi = a5
	goto c
d8:
	if dR != 0 {
		fI = v
		fJ = dR
		fK = bz
		dX = bA
		fL = fG
		fM = bB
		fN = a5
		goto el
	}
	kQ = y + 12
	rH = *(*int32)(unsafe.Add(a, uint32(kQ)))
	kR = *(*int32)(unsafe.Add(a, uint32(X+4)))
	kS = *(*int32)(unsafe.Add(a, uint32(F-20)))
	cD = kR
	dS = base.B2i32(kR == kS)
	cE = kS
	R = kQ
	G = rH
	goto d9
ea:
	if dS != 0 {
		dU = v
		cF = cD
		cG = dS
		cH = cE
		cI = a5
		goto eg
	}
	rJ = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	rK = *(*int32)(unsafe.Add(a, uint32(cr)))
	rL = *(*int32)(unsafe.Add(a, uint32(rK)))
	dT = rL
	w = rJ
	goto eb
ec:
	m.StepsLeft = b - 1
	rN = m.T0[dT].(func(*base.Module, int32, int32) int32)(m, cD, cE)
	a = m.M
	b = m.StepsLeft
	rO = m.G1
	if rO == 1 {
		fS = g
		fT = k
		fU = c
		fV = z
		fW = v
		fX = P
		fY = bu
		fZ = l
		f0 = cD
		f1 = bv
		f2 = Y
		f3 = bw
		f4 = bx
		f5 = n
		f6 = F
		f7 = f
		f8 = dT
		f9 = cE
		ga = o
		gb = R
		gc = a0
		gd = a4
		ge = a1
		gf = s
		gg = av
		gh = X
		gi = W
		gj = aO
		gk = C
		gl = Q
		gm = j
		gn = G
		gp = p
		gq = by
		gr = aV
		gs = e
		gt = w
		gu = aU
		gv = cr
		gw = H
		gx = I
		gy = 2
		goto y
	}
	a6 = rN
	goto ed
ee:
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	rQ = base.B2i32(w != kT)
	if w != kT {
		aP = z
		aw = v
		aQ = P
		ax = rQ
		ay = Y
		az = F
		aA = w
		aB = a6
		aC = R
		aD = a4
		aE = X
		aF = W
		aG = C
		aH = Q
		aI = G
		bN = aV
		aJ = w
		bO = aU
		goto b
	}
	kU = *(*int32)(unsafe.Add(a, uint32(aO)))
	rR = base.B2i32(W != kU)
	if W != kU {
		aP = z
		aw = v
		aQ = P
		ax = rR
		ay = Y
		az = F
		aA = w
		aB = a6
		aC = R
		aD = a4
		aE = X
		aF = W
		aG = C
		aH = Q
		aI = G
		bN = aV
		aJ = w
		bO = aU
		goto b
	}
	kV = *(*int32)(unsafe.Add(a, uint32(R)))
	rS = base.B2i32(G != kV)
	if G != kV {
		aP = z
		aw = v
		aQ = P
		ax = rS
		ay = Y
		az = F
		aA = w
		aB = a6
		aC = R
		aD = a4
		aE = X
		aF = W
		aG = C
		aH = Q
		aI = G
		bN = aV
		aJ = w
		bO = aU
		goto b
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(av)))
	kW = base.B2i32(v != b0)
	if v != b0 {
		aP = z
		aw = kW
		aQ = P
		ax = b0
		ay = Y
		az = F
		aA = w
		aB = a6
		aC = R
		aD = a4
		aE = X
		aF = W
		aG = C
		aH = Q
		aI = G
		bN = aV
		aJ = w
		bO = aU
		goto b
	}
	if a6 != 0 {
		k4 = kW
		fH = b0
		k5 = w
		k6 = a6
		k7 = w
		goto ei
	}
	kX = b0
	kY = b0
	kZ = w
	goto ef
eh:
	*(*int32)(unsafe.Add(a, uint32(X))) = -1
	*(*int32)(unsafe.Add(a, uint32(R))) = G - 1
	k0 = F - 16
	rU = *(*int32)(unsafe.Add(a, uint32(X+8)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = rU
	rV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if P != rV {
		a7 = dU
		a8 = P
		a9 = cF
		ba = k0
		bb = F
		bc = cG
		bd = cH
		be = R
		bf = C
		bg = Q
		bh = G
		bi = cI
		goto c
	}
	k1 = P + 1
	if uint32(k1) < uint32(W) {
		goto eE
	}
	dV = k1
eF:
	dW = dU + Q + 12
	k2 = P
eG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = k2 + 1
	if uint32(W) <= uint32(cJ) {
		goto eH
	}
	rW = *(*int32)(unsafe.Add(a, uint32(dW)))
	k3 = dW + 12
	if rW == -1 {
		dW = k3
		k2 = cJ
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cJ
	a7 = k3
	a8 = cJ
	a9 = cF
	ba = dV
	bb = F
	bc = cG
	bd = cH
	be = R
	bf = C
	bg = Q
	bh = G
	bi = cI
	goto c
eE:
	dV = W
	goto eF
eH:
	*(*int32)(unsafe.Add(a, uint32(aU))) = dV
	a7 = dW
	a8 = cJ
	a9 = cF
	ba = dV
	bb = F
	bc = cG
	bd = cH
	be = R
	bf = C
	bg = Q
	bh = G
	bi = cI
	goto c
ej:
	rY = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	k8 = fH
	k9 = rY
	goto ek
em:
	la = int32(uint32(Y) >> 11)
	lb = la + z*5 + 1
	lc = -1
	z = lb & int32(int64(lc<<(uint(dX)%32))^int64(lc))
	v = fI
	kK = lb
	kL = fJ
	Y = la
	kM = F
	bz = fK
	bA = dX
	bY = fL
	bZ = Q
	bB = fM
	a5 = fN
	goto d3
eo:
	*(*uint8)(unsafe.Add(a, uint32(z+fP))) = uint8(fO)
	goto ep
eq:
	fQ = *(*int32)(unsafe.Add(a, uint32(aO)))
	fR = aV + 1
	r2 = base.B2i32(uint32(fR) < uint32(fQ))
	if uint32(fR) < uint32(fQ) {
		ky = r2
		kz = a7
		fu = a8
		fv = a9
		kA = ba
		fw = bb
		fx = bc
		fy = bd
		fz = be
		kB = X
		W = fQ
		fA = bf
		fB = bg
		fC = bh
		aV = fR
		fD = bi
		goto dY
	}
	goto n
cj:
	sf = *(*int32)(unsafe.Add(a, _consts[39]))
	dY = sf
	goto ck
cl:
	m.StepsLeft = b - 1
	Fn2345(m, dY, 16847558, 0)
	a = m.M
	b = m.StepsLeft
	sh = m.G1
	if sh == 1 {
		Z = gZ
		aa = g0
		ab = g1
		ac = g2
		ad = g3
		ae = g4
		af = g5
		ag = g6
		ah = g7
		ai = g8
		aj = g9
		ak = ha
		al = dY
		am = hc
		an = hd
		ao = he
		ap = hf
		aq = hg
		ar = 9
		goto a
	}
	goto cm
cn:
	base.Wasm_trap_unreachable()
	for {
	}
cp:
	l4 = 0
	sk = m.G1
	if sk == 2 {
		goto eI
	}
	hq = 12
	l6 = l4
eJ:
	sr = m.G1
	if sr == 2 {
		goto eK
	}
	l7 = l4
eL:
	sy = m.G1
	if sy == 0 {
		goto eM
	}
	hr = hq
	hs = l6
eN:
	sB = m.G1
	l8 = 0
	if base.B2i32(sB == l8)|base.B2i32(l7 == l8) != 0 {
		goto eO
	}
eP:
	sD = m.G1
	if sD == 0 {
		goto eQ
	}
eR:
	sN = m.G1
	if sN == 1 {
		Z = hh
		aa = hi
		ab = hj
		ac = lR
		ad = hk
		ae = lS
		af = hl
		ag = lT
		ah = hm
		ai = lU
		aj = hn
		ak = lV
		al = lW
		am = lY
		an = ho
		ao = hp
		ap = lZ
		aq = l3
		ar = 10
		goto a
	}
	goto cq
eI:
	sl = m.G2
	sm = m.G2
	sn = *(*int32)(unsafe.Add(a, uint32(sm)))
	*(*int32)(unsafe.Add(a, uint32(sl))) = sn - 8
	so = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(so)))
	sp = *(*int32)(unsafe.Add(a, uint32(l5)))
	sq = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	hq = sp
	l6 = sq
	goto eJ
eS:
	sE = m.G2
	sF = *(*int32)(unsafe.Add(a, uint32(sE)))
	*(*int32)(unsafe.Add(a, uint32(sF))) = 0
	sG = m.G2
	sH = m.G2
	sI = *(*int32)(unsafe.Add(a, uint32(sH)))
	*(*int32)(unsafe.Add(a, uint32(sG))) = sI + 4
	sJ = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(sJ)))
	*(*int32)(unsafe.Add(a, uint32(l9))) = hr
	*(*int32)(unsafe.Add(a, uint32(l9)+4)) = hs
	sK = m.G2
	sL = m.G2
	sM = *(*int32)(unsafe.Add(a, uint32(sL)))
	*(*int32)(unsafe.Add(a, uint32(sK))) = sM + 8
	goto eR
eK:
	ss = m.G2
	st = m.G2
	su = *(*int32)(unsafe.Add(a, uint32(st)))
	*(*int32)(unsafe.Add(a, uint32(ss))) = su - 4
	sv = m.G2
	sw = *(*int32)(unsafe.Add(a, uint32(sv)))
	sx = *(*int32)(unsafe.Add(a, uint32(sw)))
	l7 = sx
	goto eL
eM:
	sz = m.G0
	dZ = sz - 16
	m.G0 = dZ
	*(*int32)(unsafe.Add(a, uint32(dZ))) = hq
	*(*int32)(unsafe.Add(a, uint32(dZ)+4)) = hl
	sA = *(*int32)(unsafe.Add(a, _consts[29]))
	hr = sA
	hs = dZ
	goto eN
eO:
	m.StepsLeft = b - 1
	Fn2345(m, hr, 16929902, hs)
	a = m.M
	b = m.StepsLeft
	sC = m.G1
	if sC == 1 {
		goto eS
	}
	goto eP
eQ:
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	m.G0 = ht + 16
	goto aB
}
func Fn3907(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, i2, i3, i4, i5, i6, I, i7, i8, i9, ja, jb, jc, jd, je, jf int32
	var jg, jh, ji, jj, jk, jl, e, O, g, i, d, D, F, fD, fE, aj int32
	var fF, ak, al, am, an, jm, jn, jo, jp, jq, jr, js, k, jt, ju, fG int32
	var jv, fH, aN, ao, c, jw, fI, dt, jx, fJ, fK, jy, jz, cr, jA, aO int32
	var fL, bg, jB, fM, fN, du, fO, fP, aP, jC, fQ, fR, fS, jD, fT, bU int32
	var fU, fV, jE, ap, jF, jG, jH, jI, fW, fX, dv, dw, bV, f, cs, Y int32
	var G, Z, h, l, jJ, jK, fY, fZ, f0, ct, dx, jL, dy, jM, jN, jO int32
	var jP, jQ, bh, jR, jS, jT, jU, jV, jW, cu, cv, cw, bi, f1, f2, jX int32
	var jY, jZ, j0, j1, j2, j3, cx, j4, j5, dz, j6, f3, j7, aq, dA, j8 int32
	var f4, f5, j9, ka, aQ, kb, f6, f7, kc, cy, dB, dC, kd, cz, ke, f8 int32
	var kf, f9, kg, dD, ga, dE, kh, dF, ki, kj, kk, kl, cA, km, gb, kn int32
	var ko, kp, gc, dG, dH, dI, dJ, dK, kq, kr, ks, kt, ku, kv, bj, kw int32
	var kx, ky, gd, ge, kz, gf, gg, j, kA, dL, kB, kC, gh, dM, kD, kE int32
	var kF, gi, dN, kG, kH, gj, kI, kJ, kK, bk, bW, kL, gk, kM, gl, kN int32
	var kO, dO, kP, cB, kQ, gm, cC, kR, gn, kS, kT, gp, L, gq, kU, dP int32
	var cD, R, gr, gs, gt, gu, gv, gw, kV, gx, kW, gy, gz, cE, gA, dQ int32
	var dR, cF, H, ar, kX, cG, kY, kZ, k0, k1, k2, dS, gB, gC, gD, aR int32
	var bX, bY, aa, cH, k3, k4, dT, gE, gF, gG, cI, dU, k5, dV, k6, k7 int32
	var k8, k9, la, bl, lb, lc, ld, le, lf, lg, cJ, cK, cL, bm, gH, gI int32
	var lh, li, lj, lk, ll, lm, ln, cM, lo, lp, dW, lq, gJ, lr, as, dX int32
	var ls, gK, gL, lt, lu, aS, lv, gM, gN, lw, cN, dY, dZ, lx, cO, ly int32
	var gO, lz, gP, lA, d0, gQ, d1, lB, d2, lC, lD, lE, lF, cP, lG, gR int32
	var lH, lI, lJ, gS, d3, d4, d5, d6, d7, lK, lL, lM, lN, lO, lP, bn int32
	var lQ, lR, lS, gT, lT, gU, gV, bZ, b0, E, lU, cQ, lV, d8, d9, lW int32
	var lX, ea, lY, eb, lZ, ec, l7, l8, l9, gW, ed, gX, ee, b1, b2, aT int32
	var b3, at, aU, ma, mb, ef, gY, gZ, cR, eg, mc, eh, md, me, mf, mg int32
	var mh, bo, mi, mj, mk, ml, mm, mn, cS, cT, cU, bp, g0, g1, mo, mp int32
	var mq, mr, ms, mt, mu, cV, mv, mw, ei, mx, g2, my, au, ej, mz, g3 int32
	var g4, mA, mB, aV, mC, g5, g6, mD, cW, ek, el, mE, cX, mF, g7, mG int32
	var g8, mH, em, g9, en, mI, eo, mJ, mK, mL, mM, cY, mN, ha, mO, mP int32
	var mQ, hb, ep, eq, er, es, et, mR, mS, mT, mU, mV, mW, bq, mX, mY int32
	var mZ, hc, m0, hd, he, b4, ab, m1, eu, m2, ev, ew, ex, m3, m4, aW int32
	var S, b5, br, av, aw, m5, m6, cZ, m7, ey, ez, m8, m9, eA, na, nb int32
	var hf, nc, b6, T, c0, U, nd, hg, ne, hh, nf, ng, bs, nh, hi, hj int32
	var eB, ni, eC, hk, hl, hm, hn, b7, c1, eD, eE, nj, ho, nk, nl, aX int32
	var nm, hp, hq, eF, hr, hs, ht, hu, eG, eH, eI, nn, hv, no, np, aY int32
	var nq, hw, hx, hy, eJ, c2, hz, hA, hB, hC, hD, c3, c4, b8, b9, nr int32
	var ns, hE, nt, nu, aZ, nv, hF, c5, hG, eK, ca, nw, hH, hI, hJ, hK int32
	var hL, c6, cb, cc, bt, bu, ac, ad, nx, c7, ny, hM, nz, nA, cd, c8 int32
	var c9, nB, hN, nC, nD, a0, nE, eL, da, db, nF, nG, nH, dc, dd, eM int32
	var ce, eN, nI, hO, nJ, nK, cf, nL, eO, hP, hQ, hR, hS, eP, eQ, eR int32
	var eS, eT, nM, hT, hU, hV, hW, hX, hY, hZ, h0, nN, h1, bv, h2, cg int32
	var de, h3, h4, df, eU, nO, nP, nQ, dg, dh, nR, h5, nS, nT, a1, nU int32
	var eV, h6, eW, eX, eY, eZ, e0, nV, a2, ax, a3, ae, e1, h7, h8, h9 int32
	var ia, ib, bw, bx, nW, e2, ic, id, nX, ie, e3, nY, ig, a4, ch, by int32
	var a5, a6, a7, nZ, ih, n0, n1, bz, n2, ii, e4, e5, n3, n4, ij, ik int32
	var di, e6, e7, n5, n6, P, ay, bA, V, K, W, il, e8, ci, cj, af int32
	var ag, ah, n7, e9, fa, bB, n8, im, n9, oa, dj, ob, Q, in, dk, oc int32
	var io, ck, od, ip, iq, fb, ir, cl, oe, is, it, fc, cm, iu, fd, iv int32
	var dl, of, dm, fe, N, iw, ix, iy, iz, og, ff, oh, iA, oi, oj, ok int32
	var cn, co, fg, dn, do, dp, ol, iB, om, on, bC, oo, fh, fi, bD, dq int32
	var az, a8, a9, ba, bE, dr, bb, bc, bd, be, bf, op, iC, iD, bF, cp int32
	var oq, iE, or, os, cq, ot, iF, fj, iG, fk, ds, fl, fm, ou, ov, iH int32
	var iI, iJ, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT int32
	var ow, iK, aA, aB, aC, aD, aE, aF, aG, aH, ai, aI, aJ, aK, aL, aM int32
	var ox, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB int32
	var fC, oy, oz, oA, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW int32
	var iX, iY, iZ, i0, oB, oC, oD, n, o, p, q, r, s, t, u, v int32
	var w, x, y, z, A, B, C, oE, oF, oG, oH, oI, oJ, J, oK, oL int32
	var oM int32
	var i1 int64
	_, _, _ = kj, lD, mK
	X = 0
	i2 = m.G1
	if i2 == 2 {
		goto t
	}
	e = l0
	O = l1
	g = l2
	i = l3
	d = l4
	D = l5
	F = l6
	fD = X
	fE = X
	aj = X
	fF = X
	ak = X
	al = X
	am = X
	an = X
u:
	jm = m.G1
	if jm == 2 {
		goto v
	}
	k = X
w:
	jt = m.G1
	if jt == 0 {
		goto x
	}
	aN = fD
	ao = fE
	c = fF
y:
	jw = m.G1
	if jw == 0 {
		goto z
	}
	dt = aN
A:
	jx = m.G1
	fJ = 0
	if base.B2i32(jx == fJ)|base.B2i32(k == fJ) != 0 {
		goto B
	}
	cr = dt
C:
	jA = m.G1
	if jA == 0 {
		goto D
	}
	bV = O
	f = cr
	cs = ao
	Y = aj
	G = ak
	Z = al
	h = am
	l = an
E:
	jJ = m.G1
	if jJ == 0 {
		goto F
	}
	dx = cs
G:
	jL = m.G1
	if base.B2i32(jL == 0)|base.B2i32(k == 1) != 0 {
		goto H
	}
	gf = bV
I:
	gg = dx
	j = gf
J:
	kA = m.G1
	if kA != 0 {
		goto K
	}
	dL = base.B2i32(j == 0)
L:
	kB = m.G1
	if kB == 0 {
		goto M
	}
	dM = dL
N:
	kD = m.G1
	if base.B2i32(kD == 0)|base.B2i32(k == 2) != 0 {
		goto O
	}
P:
	kF = m.G1
	if kF == 0 {
		goto Q
	}
	dN = dM
R:
	kG = m.G1
	if base.B2i32(kG == 0)|base.B2i32(k == 3) != 0 {
		goto S
	}
T:
	gj = dN
U:
	kI = m.G1
	if kI == 0 {
		goto V
	}
	bk = gj
	bW = Y
W:
	kL = m.G1
	if h != 0 {
		goto X
	}
	gk = 1
Y:
	if gk != 0 {
		goto Z
	}
	cB = bW
aa:
	kQ = m.G1
	if kQ == 0 {
		goto ab
	}
	cC = Z
ac:
	kR = m.G1
	if base.B2i32(kR == 0)|base.B2i32(k == 5) != 0 {
		goto ad
	}
	gp = cB
ae:
	L = gp
	gq = cC
af:
	kU = m.G1
	if kU == 0 {
		goto ag
	}
	dQ = D
	dR = F
	cF = bk
	H = G
	ar = gq
ah:
	kX = m.G1
	if kX == 0 {
		goto ai
	}
	aR = j
	bX = dQ
	bY = dR
	aa = cF
	cH = L
aj:
	k3 = m.G1
	if k3 == 0 {
		goto ak
	}
	dU = cH
al:
	k5 = m.G1
	if base.B2i32(k5 == 0)|base.B2i32(k == 6) != 0 {
		goto am
	}
	gU = bX
an:
	gV = aR
	bZ = bY
	b0 = dU
	E = gU
ao:
	lU = m.G1
	if lU != 0 {
		goto ap
	}
	cQ = base.B2i32(E == 0)
aq:
	lV = m.G1
	if lV == 0 {
		goto ar
	}
	d9 = cQ
as:
	lW = m.G1
	if base.B2i32(lW == 0)|base.B2i32(k == 7) != 0 {
		goto at
	}
au:
	ea = d9
m:
	lY = m.G1
	if lY != 0 {
		goto av
	}
	eb = E & 1
aw:
	lZ = m.G1
	if lZ == 0 {
		goto ax
	}
	b1 = eb
	b2 = E
	aT = bZ
	b3 = aa
	at = b0
	aU = ar
ay:
	ma = m.G1
	if ma == 0 {
		goto az
	}
	eg = b3
aA:
	mc = m.G1
	if base.B2i32(mc == 0)|base.B2i32(k == 8) != 0 {
		goto aB
	}
	hd = b2
aC:
	he = b1
	b4 = eg
	ab = hd
aD:
	m1 = m.G1
	if m1 == 0 {
		goto aE
	}
	ew = he
	ex = aT
aF:
	m3 = m.G1
	if base.B2i32(m3 == 0)|base.B2i32(k == 9) != 0 {
		goto aG
	}
aH:
	aW = ew
	S = ab
	b5 = ex
	br = b4
	av = at
	aw = aU
d:
	m5 = m.G1
	if m5 == 0 {
		goto aI
	}
	cZ = b5
aJ:
	m7 = m.G1
	if m7 == 0 {
		goto aK
	}
	ez = cZ
aL:
	m8 = m.G1
	if base.B2i32(m8 == 0)|base.B2i32(k == 10) != 0 {
		goto aM
	}
aN:
	eA = ez
n:
	na = m.G1
	if na == 0 {
		goto aO
	}
	b6 = aW
	T = S
	c0 = eA
	U = br
aP:
	nd = m.G1
	if b6 != 0 {
		goto aQ
	}
	hg = 1
aR:
	if hg == 0 {
		c3 = b6
		c4 = c0
		b8 = av
		b9 = aw
		goto o
	}
	ne = m.G1
	if base.B2i32(ne == 0)|base.B2i32(k == 11) != 0 {
		goto aS
	}
	bs = c0
aT:
	nh = m.G1
	if nh == 0 {
		goto aU
	}
	b7 = b6
	c1 = bs
	eD = av
	eE = aw
aV:
	nj = m.G1
	if base.B2i32(nj == 0)|base.B2i32(k == 12) != 0 {
		goto aW
	}
	aX = c1
aX:
	nm = m.G1
	if nm == 0 {
		goto aY
	}
	eG = b7
	eH = eD
	eI = eE
aZ:
	nn = m.G1
	if base.B2i32(nn == 0)|base.B2i32(k == 13) != 0 {
		goto a0
	}
	aY = eG
a1:
	nq = m.G1
	if nq == 0 {
		goto a2
	}
	hB = aX
	hC = eH
	hD = eI
a3:
	c3 = aY
	c4 = hB
	b8 = hC
	b9 = hD
o:
	nr = m.G1
	if nr == 0 {
		goto a4
	}
a5:
	ns = m.G1
	if base.B2i32(ns == 0)|base.B2i32(k == 14) != 0 {
		goto a6
	}
	aZ = T
a7:
	nv = m.G1
	if nv == 0 {
		goto a8
	}
	hI = c3
	hJ = c4
	hK = f
	hL = U
a9:
	c6 = hI
	cb = aZ
	cc = hJ
	bt = hK
	bu = hL
	ac = b8
	ad = b9
h:
	nx = m.G1
	if nx != 0 {
		goto ba
	}
	c7 = base.B2i32(l != 25)
bb:
	ny = m.G1
	if ny == 0 {
		goto bc
	}
	cd = c7
	c8 = cb
	c9 = cc
bd:
	nB = m.G1
	if base.B2i32(nB == 0)|base.B2i32(k == 15) != 0 {
		goto be
	}
	a0 = c8
bf:
	nE = m.G1
	if nE == 0 {
		goto bg
	}
	dc = cd
	dd = g
	eM = c9
	ce = bt
	eN = bu
bh:
	nI = m.G1
	if base.B2i32(nI == 0)|base.B2i32(k == 16) != 0 {
		goto bi
	}
	cf = a0
bj:
	nL = m.G1
	if nL == 0 {
		goto bk
	}
	hQ = dc
	hR = eN
bl:
	hS = hQ
	eP = dd
	eQ = cf
	eR = eM
	eS = ce
	eT = hR
bm:
	nM = m.G1
	if nM == 0 {
		goto bn
	}
	hU = hS
bo:
	hV = hU
	hW = eP
	hX = eQ
	hY = eR
	hZ = eS
	h0 = eT
bp:
	nN = m.G1
	if nN == 0 {
		goto bq
	}
	bv = hV
	h2 = hX
	cg = hY
	de = h0
br:
	h3 = hW
	h4 = i
	df = h2
	eU = hZ
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nO = m.G1
	if nO == 0 {
		goto bt
	}
	dg = h3
	dh = h4
bu:
	nR = m.G1
	if base.B2i32(nR == 0)|base.B2i32(k == 17) != 0 {
		goto bv
	}
	a1 = eU
bw:
	nU = m.G1
	if nU == 0 {
		goto bx
	}
	eY = dg
	eZ = dh
	e0 = df
by:
	nV = m.G1
	if nV == 0 {
		aA = e
		aB = bv
		aC = eY
		aD = eZ
		aE = d
		aF = e0
		aG = cg
		aH = a1
		ai = de
		aI = ac
		aJ = H
		aK = ad
		aL = h
		aM = l
		goto b
	}
	a2 = bv
	ax = eY
	a3 = eZ
	ae = e0
	e1 = cg
	h7 = a1
	h8 = de
	h9 = ac
	ia = H
	ib = ad
	bw = h
	bx = l
bz:
	nW = m.G1
	if nW == 0 {
		goto bA
	}
	a4 = e1
	ch = h7
	by = h8
	a5 = h9
	a6 = ia
	a7 = ib
bB:
	nZ = m.G1
	if base.B2i32(nZ == 0)|base.B2i32(k == 18) != 0 {
		goto bC
	}
	bz = e
bD:
	n2 = m.G1
	if n2 == 0 {
		goto bE
	}
	P = bz
	ay = a2
	bA = ax
	V = a3
	K = ae
	W = a4
	il = ch
	e8 = by
	ci = a5
	cj = a6
	af = a7
	ag = bw
	ah = bx
bF:
	n7 = m.G1
	if n7 == 0 {
		goto bG
	}
	fa = il
	bB = e8
bH:
	n8 = m.G1
	if base.B2i32(n8 == 0)|base.B2i32(k == 19) != 0 {
		goto bI
	}
	dj = fa
bJ:
	ob = m.G1
	if ob == 0 {
		goto bK
	}
	cn = ay
	co = bA
	fg = dj
	dn = bB
	do = ci
	dp = cj
bL:
	ol = m.G1
	if base.B2i32(ol == 0)|base.B2i32(k == 20) != 0 {
		goto bM
	}
	bC = fg
bN:
	oo = m.G1
	if oo == 0 {
		goto bO
	}
	bD = P
	dq = cn
	az = co
	a8 = V
	a9 = K
	ba = W
	bE = bC
	dr = dn
	bb = do
	bc = dp
	bd = af
	be = ag
	bf = ah
i:
	op = m.G1
	if op == 0 {
		goto bP
	}
	bF = dq
	cp = dr
bQ:
	oq = m.G1
	if base.B2i32(oq == 0)|base.B2i32(k == 21) != 0 {
		goto bR
	}
	cq = bD
bS:
	ot = m.G1
	if ot == 0 {
		goto bT
	}
	iH = d
	iI = a9
	iJ = bE
bU:
	bG = cq
	bH = bF
	bI = az
	bJ = a8
	bK = iH
	bL = iI
	bM = ba
	bN = iJ
	bO = cp
	bP = bb
	bQ = bc
	bR = bd
	bS = be
	bT = bf
c:
	ow = m.G1
	if ow != 0 {
		goto bV
	}
	iK = 1
bW:
	aA = bG
	aB = bH
	aC = bI
	aD = bJ
	aE = bK
	aF = bL
	aG = bM
	aH = bN
	ai = iK
	aI = bP
	aJ = bQ
	aK = bR
	aL = bS
	aM = bT
b:
	ox = m.G1
	if ox == 0 {
		goto bX
	}
	fn = aA
	fo = aB
	fp = aC
	fq = aD
	fr = aE
	fs = aF
	ft = aG
	fu = aH
	fv = ai
	fw = aI
	fx = c
	fy = k
	fz = aJ
	fA = aK
	fB = aL
	fC = aM
bY:
	oy = m.G1
	if base.B2i32(oy == 0)|base.B2i32(fy == 22) != 0 {
		goto bZ
	}
b0:
	oA = m.G1
	if oA == 0 {
		goto b1
	}
	iL = fn
	iM = fo
	iN = fp
	iO = fq
	iP = fr
	iQ = fs
	iR = ft
	iS = fu
	iT = fv
	iU = fw
	iV = fx
	iW = fy
	iX = fz
	iY = fA
	iZ = fB
	i0 = fC
b2:
	oB = m.G1
	if base.B2i32(oB == 0)|base.B2i32(iW == 23) != 0 {
		goto b3
	}
b4:
	oD = m.G1
	if oD == 0 {
		goto b5
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	i3 = m.G2
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i5 - 60
	i6 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(i6)))
	i7 = *(*int32)(unsafe.Add(a, uint32(I)))
	i8 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	i9 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	ja = *(*int32)(unsafe.Add(a, uint32(I)+16))
	jb = *(*int32)(unsafe.Add(a, uint32(I)+20))
	jc = *(*int32)(unsafe.Add(a, uint32(I)+24))
	jd = *(*int32)(unsafe.Add(a, uint32(I)+28))
	je = *(*int32)(unsafe.Add(a, uint32(I)+32))
	jf = *(*int32)(unsafe.Add(a, uint32(I)+36))
	jg = *(*int32)(unsafe.Add(a, uint32(I)+40))
	jh = *(*int32)(unsafe.Add(a, uint32(I)+44))
	ji = *(*int32)(unsafe.Add(a, uint32(I)+48))
	jj = *(*int32)(unsafe.Add(a, uint32(I)+52))
	jk = *(*int32)(unsafe.Add(a, uint32(I)+56))
	jl = *(*int32)(unsafe.Add(a, uint32(I)+4))
	e = i7
	O = jl
	g = i8
	i = i9
	d = ja
	D = jb
	F = jc
	fD = jd
	fE = je
	aj = jf
	fF = jg
	ak = jh
	al = ji
	am = jj
	an = jk
	goto u
a:
	oE = m.G2
	oF = *(*int32)(unsafe.Add(a, uint32(oE)))
	*(*int32)(unsafe.Add(a, uint32(oF))) = C
	oG = m.G2
	oH = m.G2
	oI = *(*int32)(unsafe.Add(a, uint32(oH)))
	*(*int32)(unsafe.Add(a, uint32(oG))) = oI + 4
	oJ = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(oJ)))
	*(*int32)(unsafe.Add(a, uint32(J))) = n
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(J)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(J)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(J)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(J)+44)) = y
	*(*int32)(unsafe.Add(a, uint32(J)+48)) = z
	*(*int32)(unsafe.Add(a, uint32(J)+52)) = A
	*(*int32)(unsafe.Add(a, uint32(J)+56)) = B
	oK = m.G2
	oL = m.G2
	oM = *(*int32)(unsafe.Add(a, uint32(oL)))
	*(*int32)(unsafe.Add(a, uint32(oK))) = oM + 60
	m.StepsLeft = b
	return 0
v:
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp - 4
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	k = js
	goto w
x:
	ju = m.G0
	fG = ju - 80
	m.G0 = fG
	jv = *(*int32)(unsafe.Add(a, uint32(d)))
	fH = int32(uint32(jv)>>8) & 127
	aN = fH
	ao = fH - 24
	c = fG
	goto y
z:
	switch ao {
	case 0:
		a2 = O
		ax = g
		a3 = i
		ae = D
		e1 = F
		h7 = aN
		h8 = ao
		h9 = aj
		ia = ak
		ib = al
		bw = am
		bx = an
		goto bz
	case 1, 2, 3, 4:
		bD = e
		dq = O
		az = g
		a8 = i
		a9 = D
		ba = F
		bE = aN
		dr = ao
		bb = aj
		bc = ak
		bd = al
		be = am
		bf = an
		goto i
	case 5:
		P = e
		ay = O
		bA = g
		V = i
		K = D
		W = F
		il = aN
		e8 = ao
		ci = aj
		cj = ak
		af = al
		ag = am
		ah = an
		goto bF
	default:
	}
	fI = base.B2i32(aN != 103)
	if aN != 103 {
		bD = e
		dq = O
		az = g
		a8 = i
		a9 = D
		ba = F
		bE = fI
		dr = ao
		bb = aj
		bc = ak
		bd = al
		be = am
		bf = an
		goto i
	}
	dt = fI
	goto A
B:
	fK = 1
	m.StepsLeft = b - 1
	jy = Fn3774(m, e, O, d, fK)
	a = m.M
	b = m.StepsLeft
	jz = m.G1
	if jz == fK {
		n = e
		o = O
		p = g
		q = i
		r = d
		s = D
		t = F
		u = dt
		v = ao
		w = aj
		x = c
		y = ak
		z = al
		A = am
		B = an
		C = 0
		goto a
	}
	cr = jy
	goto C
D:
	if cr == 0 {
		goto b6
	}
	aO = *(*int32)(unsafe.Add(a, uint32(O+12)))
	fL = aO
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = *(*int32)(unsafe.Add(a, uint32(fL+8)))
	if bg != 0 {
		goto b8
	}
b9:
	fM = *(*int32)(unsafe.Add(a, uint32(aO+8)))
	fN = 4
	du = *(*int32)(unsafe.Add(a, uint32(aO+fN)))
	*(*int32)(unsafe.Add(a, uint32(fM+fN))) = du
	if du != 0 {
		goto ca
	}
cb:
	fO = *(*int32)(unsafe.Add(a, uint32(bg+12)))
	if fO == 25 {
		bU = bg
		goto p
	}
	fP = bg
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = *(*int32)(unsafe.Add(a, uint32(fP+8)))
	if aP != 0 {
		goto cd
	}
ce:
	fQ = 4
	fR = aO + fQ
	fS = aP + fQ
	jD = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = jD
	*(*int32)(unsafe.Add(a, uint32(fS))) = aO
	*(*int32)(unsafe.Add(a, uint32(aO+8))) = aP
	fT = *(*int32)(unsafe.Add(a, uint32(fR)))
	if fT == 0 {
		bU = aP
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(fT+8))) = aO
	bU = aP
p:
	fU = *(*int32)(unsafe.Add(a, uint32(bU+8)))
	*(*int32)(unsafe.Add(a, uint32(O+12))) = fU
	fV = 0
	*(*int32)(unsafe.Add(a, uint32(fU+4))) = fV
	jE = *(*int32)(unsafe.Add(a, uint32(bU+24)))
	ap = *(*int32)(unsafe.Add(a, uint32(jE)))
	if ap&1 != 0 {
		goto cf
	}
	jF = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	jG = *(*int32)(unsafe.Add(a, uint32(ap+8)))
	jH = *(*int32)(unsafe.Add(a, uint32(ap+16)))
	jI = *(*int32)(unsafe.Add(a, uint32(ap+12)))
	fW = jG
	fX = jF
	dv = jH
	dw = jI
cg:
	bV = dw
	f = bU
	cs = base.B2i32(8191 < uint32(dw))
	Y = fW
	G = dv + 1
	Z = fX
	h = dv
	l = fO
	goto E
b6:
	aA = e
	aB = O
	aC = g
	aD = i
	aE = d
	aF = D
	aG = F
	aH = cr
	ai = 0
	aI = aj
	aJ = ak
	aK = al
	aL = am
	aM = an
	goto b
b8:
	jB = *(*int32)(unsafe.Add(a, uint32(bg)))
	if jB&-2 != 2 {
		fL = bg
		goto b7
	}
	goto b9
ca:
	*(*int32)(unsafe.Add(a, uint32(du+8))) = fM
	goto cb
cd:
	jC = *(*int32)(unsafe.Add(a, uint32(aP)))
	if jC&-2 != 2 {
		fP = aP
		goto cc
	}
	goto ce
cf:
	fW = int32(uint32(ap) >> 17)
	fX = fV
	dv = int32(uint32(ap)>>1) & 7
	dw = int32(uint32(ap)>>4) & 8191
	goto cg
F:
	if cs != 0 {
		ct = cs
		goto e
	}
	jK = base.B2i32(32767 < uint32(Y))
	if 32767 < uint32(Y) {
		ct = jK
		goto e
	}
	fY = base.B2i32(7 < uint32(G))
	if 7 < uint32(G) {
		ct = fY
		goto e
	}
	if Z != 0 {
		ct = fY
		goto e
	}
	fZ = 1
	f0 = G << (uint(fZ) % 32)
	gg = f0
	j = f0 | (bV<<4 | Y<<17) | fZ
	goto J
e:
	dx = ct
	goto G
H:
	dy = 0
	jM = m.G1
	if jM == 2 {
		goto ch
	}
	cu = Y
	cv = bV
	cw = G
	bi = Z
	f1 = dy
	f2 = dy
ci:
	jX = m.G1
	if jX == 2 {
		goto cj
	}
	cx = dy
ck:
	j4 = m.G1
	if j4 == 0 {
		goto cl
	}
	aq = f1
	dA = f2
cm:
	j8 = m.G1
	f4 = 0
	if base.B2i32(j8 == f4)|base.B2i32(cx == f4) != 0 {
		goto cn
	}
	aQ = bi
co:
	kb = m.G1
	if kb == 0 {
		goto cp
	}
	cy = cu
	dB = cv
	dC = cw
cq:
	kd = m.G1
	if kd == 0 {
		goto cr
	}
	cz = cy
cs:
	ke = m.G1
	if base.B2i32(ke == 0)|base.B2i32(cx == 1) != 0 {
		goto ct
	}
cu:
	f9 = cz
cv:
	kg = m.G1
	if kg != 0 {
		goto cw
	}
	dD = dA + 628
cx:
	ga = f9
	dE = dC
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kh = m.G1
	if kh != 0 {
		goto cz
	}
	dF = aq + 12
cA:
	ki = m.G1
	if base.B2i32(ki == 0)|base.B2i32(cx == 2) != 0 {
		goto cB
	}
cC:
	kl = m.G1
	if kl == 0 {
		goto cD
	}
	gb = dE
cE:
	kn = m.G1
	if kn == 0 {
		goto cF
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ge = 1
	kz = m.G1
	if kz == ge {
		n = e
		o = bV
		p = g
		q = i
		r = d
		s = D
		t = F
		u = f
		v = dx
		w = Y
		x = c
		y = G
		z = Z
		A = h
		B = l
		C = ge
		goto a
	}
	gf = gd
	goto I
ch:
	jN = m.G2
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = jP - 24
	jQ = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(jQ)))
	jR = *(*int32)(unsafe.Add(a, uint32(bh)))
	jS = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	jT = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	jU = *(*int32)(unsafe.Add(a, uint32(bh)+16))
	jV = *(*int32)(unsafe.Add(a, uint32(bh)+20))
	jW = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	cu = jR
	cv = jW
	cw = jS
	bi = jT
	f1 = jU
	f2 = jV
	goto ci
j:
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = dK
	ks = m.G2
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = ku + 4
	kv = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = dG
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = dH
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = dI
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = dJ
	*(*int32)(unsafe.Add(a, uint32(bj)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(bj)+20)) = dA
	kw = m.G2
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = ky + 24
	gd = 0
	goto q
cj:
	jY = m.G2
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = j0 - 4
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	cx = j3
	goto ck
cl:
	j5 = m.G0
	dz = j5 - 16
	m.G0 = dz
	j6 = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(dz)+12)) = 0
	if bi != 0 {
		goto cG
	}
cH:
	aq = dz
	dA = j6
	goto cm
cG:
	f3 = bi + 4
	j7 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = j7 + 1
	goto cH
cn:
	f5 = 1
	m.StepsLeft = b - 1
	j9 = Fn3301(m, 10, bi, 20, f5)
	a = m.M
	b = m.StepsLeft
	ka = m.G1
	if ka == f5 {
		dG = cu
		dH = cv
		dI = cw
		dJ = bi
		dK = 0
		goto j
	}
	aQ = j9
	goto co
cp:
	*(*int32)(unsafe.Add(a, uint32(aQ+16))) = cw
	f6 = aQ + 12
	*(*int32)(unsafe.Add(a, uint32(f6))) = cv
	f7 = aQ + 8
	*(*int32)(unsafe.Add(a, uint32(f7))) = cu
	kc = *(*int32)(unsafe.Add(a, _consts[41]))
	cy = kc
	dB = f7
	dC = f6
	goto cq
cr:
	if cy != 0 {
		f9 = cy
		goto cv
	}
	cz = aq + 8
	goto cs
ct:
	m.StepsLeft = b - 1
	Fn7436(m, cz)
	a = m.M
	b = m.StepsLeft
	f8 = 1
	kf = m.G1
	if kf == f8 {
		dG = cz
		dH = dB
		dI = dC
		dJ = aQ
		dK = f8
		goto j
	}
	goto cu
cw:
	dD = dB
	goto cx
cz:
	dF = ga
	goto cA
cB:
	m.StepsLeft = b - 1
	kj = Fn5831(m, dD, aQ, 4016, dF)
	a = m.M
	b = m.StepsLeft
	kk = m.G1
	if kk == 1 {
		dG = dF
		dH = dD
		dI = dE
		dJ = aQ
		dK = 2
		goto j
	}
	goto cC
cD:
	cA = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	km = base.B2i32(cA == 0)
	if cA == 0 {
		ga = km
		dE = cA
		goto cy
	}
	gb = cA
	goto cE
cF:
	ko = *(*int32)(unsafe.Add(a, _consts[41]))
	if ko == 0 {
		goto cI
	}
	gc = gb
cJ:
	m.G0 = aq + 16
	gd = gc
	goto q
cI:
	m.StepsLeft = b - 1
	Fn7439(m, aq+8)
	a = m.M
	b = m.StepsLeft
	kp = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	gc = kp
	goto cJ
K:
	dL = gg
	goto L
M:
	if dL == 0 {
		goto cK
	}
cL:
	gh = *(*int32)(unsafe.Add(a, uint32(f+24)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = j
	gj = gh
	goto U
cM:
	dM = kC
	goto N
cK:
	kC = base.B2i32(j&3 == 0)
	if j&3 == 0 {
		goto cM
	}
	goto cL
O:
	m.StepsLeft = b - 1
	Fn2819(m, e, j)
	a = m.M
	b = m.StepsLeft
	kE = m.G1
	if kE == 1 {
		n = e
		o = j
		p = g
		q = i
		r = d
		s = D
		t = F
		u = f
		v = dM
		w = Y
		x = c
		y = G
		z = Z
		A = h
		B = l
		C = 2
		goto a
	}
	goto P
Q:
	gi = *(*int32)(unsafe.Add(a, uint32(f+24)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = j
	dN = gi
	goto R
S:
	m.StepsLeft = b - 1
	Fn2819(m, e, j)
	a = m.M
	b = m.StepsLeft
	kH = m.G1
	if kH == 1 {
		n = e
		o = j
		p = g
		q = i
		r = d
		s = D
		t = F
		u = f
		v = dN
		w = Y
		x = c
		y = G
		z = Z
		A = h
		B = l
		C = 3
		goto a
	}
	goto T
V:
	kJ = *(*int32)(unsafe.Add(a, uint32(d)))
	kK = *(*int32)(unsafe.Add(a, uint32(d+20)))
	bk = kJ >> 15
	bW = kK
	goto W
X:
	gk = kL
	goto Y
Z:
	kM = m.G1
	if base.B2i32(kM == 0)|base.B2i32(k == 4) != 0 {
		goto cN
	}
	dO = bW
cO:
	kP = m.G1
	if kP == 0 {
		L = dO
		gq = Z
		goto af
	}
	cB = dO
	goto aa
cN:
	gl = 0
	m.StepsLeft = b - 1
	kN = Fn3767(m, e, bk, bW, 57, gl, gl)
	a = m.M
	b = m.StepsLeft
	kO = m.G1
	if kO == 1 {
		n = e
		o = j
		p = g
		q = i
		r = d
		s = D
		t = F
		u = f
		v = bk
		w = bW
		x = c
		y = G
		z = Z
		A = h
		B = l
		C = 4
		goto a
	}
	dO = kN
	goto cO
ab:
	gm = 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = G<<(uint(gm)%32) | gm
	cC = c + 32
	goto ac
ad:
	gn = 1
	m.StepsLeft = b - 1
	kS = Fn3770(m, e, bk, cB, 59, gn, cC)
	a = m.M
	b = m.StepsLeft
	kT = m.G1
	if kT == gn {
		n = e
		o = j
		p = g
		q = i
		r = d
		s = D
		t = F
		u = f
		v = bk
		w = cB
		x = c
		y = G
		z = cC
		A = h
		B = l
		C = 5
		goto a
	}
	gp = kS
	goto ae
ag:
	dP = g + 12
	cD = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(L+8))) = cD
	*(*int32)(unsafe.Add(a, uint32(dP))) = L
	*(*int32)(unsafe.Add(a, uint32(cD+4))) = L
	if D == 0 {
		fn = e
		fo = j
		fp = g
		fq = i
		fr = d
		fs = D
		ft = F
		fu = f
		fv = dP
		fw = L
		fx = c
		fy = k
		fz = G
		fA = cD
		fB = h
		fC = l
		goto bY
	}
	m.StepsLeft = b - 1
	R = Fn8209(m, 24)
	a = m.M
	b = m.StepsLeft
	if R == 0 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = L
	*(*int32)(unsafe.Add(a, uint32(R+8))) = d
	*(*int32)(unsafe.Add(a, uint32(R+16))) = G
	*(*int32)(unsafe.Add(a, uint32(R+20))) = F
	gr = 0
	*(*int32)(unsafe.Add(a, uint32(R+4))) = gr
	gs = 12
	gt = D + gs
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = G + gu
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv
	gw = R + gs
	*(*int32)(unsafe.Add(a, uint32(gw))) = gu + 1
	kV = *(*int32)(unsafe.Add(a, uint32(D)))
	if kV == gr {
		goto cQ
	}
	gx = 4
	kW = *(*int32)(unsafe.Add(a, uint32(D+gx)))
	*(*int32)(unsafe.Add(a, uint32(kW+gx))) = R
cR:
	gy = f + 8
	*(*int32)(unsafe.Add(a, uint32(gy))) = L
	gz = 4
	*(*int32)(unsafe.Add(a, uint32(D+gz))) = R
	*(*int32)(unsafe.Add(a, uint32(L+gz))) = f
	cE = f
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gA = *(*int32)(unsafe.Add(a, uint32(cE+4)))
	if gA != 0 {
		cE = gA
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(g+12))) = cE
	dQ = j & 1
	dR = gy
	cF = cE
	H = gv
	ar = gw
	goto ah
cP:
	aA = e
	aB = j
	aC = g
	aD = i
	aE = d
	aF = D
	aG = F
	aH = f
	ai = 0
	aI = L
	aJ = G
	aK = cD
	aL = h
	aM = l
	goto b
cQ:
	*(*int32)(unsafe.Add(a, uint32(D))) = R
	goto cR
ai:
	if dQ == 0 {
		goto cT
	}
	k2 = base.B2i32(j&16 == 0)
	if j&16 == 0 {
		c6 = j
		cb = k2
		cc = dR
		bt = f
		bu = cF
		ac = L
		ad = ar
		goto h
	}
	dS = int32(uint32(j)>>4) & 8191
	gB = 0
	gC = int32(uint32(j) >> 17)
	gD = int32(uint32(j)>>1) & 7
cU:
	aR = gD - 1
	bX = dS
	bY = gB
	aa = gC
	cH = base.B2i32(8191 < uint32(dS))
	goto aj
cT:
	cG = *(*int32)(unsafe.Add(a, uint32(j+12)))
	kY = base.B2i32(cG&1 == 0)
	if cG&1 == 0 {
		c6 = j
		cb = cG
		cc = kY
		bt = f
		bu = cF
		ac = L
		ad = ar
		goto h
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(j+4)))
	k0 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	k1 = *(*int32)(unsafe.Add(a, uint32(j+16)))
	dS = cG
	gB = kZ
	gC = k0
	gD = k1
	goto cU
ak:
	if cH != 0 {
		cI = cH
		goto f
	}
	k4 = base.B2i32(32767 < uint32(aa))
	if 32767 < uint32(aa) {
		cI = k4
		goto f
	}
	dT = base.B2i32(7 < uint32(aR))
	if 7 < uint32(aR) {
		cI = dT
		goto f
	}
	if bY != 0 {
		cI = dT
		goto f
	}
	gE = aa << 17
	gF = 1
	gG = gE | bX<<4 | aR<<(uint(gF)%32)
	gV = gG
	bZ = gE
	b0 = dT
	E = gG | gF
	goto ao
f:
	dU = cI
	goto al
am:
	dV = 0
	k6 = m.G1
	if k6 == 2 {
		goto cV
	}
	cJ = aa
	cK = bX
	cL = aR
	bm = bY
	gH = dV
	gI = dV
cW:
	lh = m.G1
	if lh == 2 {
		goto cX
	}
	cM = dV
cY:
	lo = m.G1
	if lo == 0 {
		goto cZ
	}
	as = gH
	dX = gI
c0:
	ls = m.G1
	gK = 0
	if base.B2i32(ls == gK)|base.B2i32(cM == gK) != 0 {
		goto c1
	}
	aS = bm
c2:
	lv = m.G1
	if lv == 0 {
		goto c3
	}
	cN = cJ
	dY = cK
	dZ = cL
c4:
	lx = m.G1
	if lx == 0 {
		goto c5
	}
	cO = cN
c6:
	ly = m.G1
	if base.B2i32(ly == 0)|base.B2i32(cM == 1) != 0 {
		goto c7
	}
c8:
	gP = cO
c9:
	lA = m.G1
	if lA != 0 {
		goto da
	}
	d0 = dX + 628
db:
	gQ = gP
	d1 = dZ
dc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lB = m.G1
	if lB != 0 {
		goto dd
	}
	d2 = as + 12
de:
	lC = m.G1
	if base.B2i32(lC == 0)|base.B2i32(cM == 2) != 0 {
		goto df
	}
dg:
	lF = m.G1
	if lF == 0 {
		goto dh
	}
	gR = d1
di:
	lH = m.G1
	if lH == 0 {
		goto dj
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	lT = m.G1
	if lT == 1 {
		n = e
		o = aR
		p = g
		q = i
		r = d
		s = bX
		t = bY
		u = f
		v = aa
		w = dU
		x = c
		y = H
		z = ar
		A = h
		B = l
		C = 6
		goto a
	}
	gU = gT
	goto an
cV:
	k7 = m.G2
	k8 = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = k9 - 24
	la = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(la)))
	lb = *(*int32)(unsafe.Add(a, uint32(bl)))
	lc = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	ld = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	le = *(*int32)(unsafe.Add(a, uint32(bl)+16))
	lf = *(*int32)(unsafe.Add(a, uint32(bl)+20))
	lg = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	cJ = lb
	cK = lg
	cL = lc
	bm = ld
	gH = le
	gI = lf
	goto cW
k:
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lL))) = d7
	lM = m.G2
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(lM))) = lO + 4
	lP = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = d3
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = d4
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = d5
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = d6
	*(*int32)(unsafe.Add(a, uint32(bn)+16)) = as
	*(*int32)(unsafe.Add(a, uint32(bn)+20)) = dX
	lQ = m.G2
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = lS + 24
	gT = 0
	goto r
cX:
	li = m.G2
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(li))) = lk - 4
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	cM = ln
	goto cY
cZ:
	lp = m.G0
	dW = lp - 16
	m.G0 = dW
	lq = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(dW)+12)) = 0
	if bm != 0 {
		goto dk
	}
dl:
	as = dW
	dX = lq
	goto c0
dk:
	gJ = bm + 4
	lr = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = lr + 1
	goto dl
c1:
	gL = 1
	m.StepsLeft = b - 1
	lt = Fn3301(m, 10, bm, 20, gL)
	a = m.M
	b = m.StepsLeft
	lu = m.G1
	if lu == gL {
		d3 = cJ
		d4 = cK
		d5 = cL
		d6 = bm
		d7 = 0
		goto k
	}
	aS = lt
	goto c2
c3:
	*(*int32)(unsafe.Add(a, uint32(aS+16))) = cL
	gM = aS + 12
	*(*int32)(unsafe.Add(a, uint32(gM))) = cK
	gN = aS + 8
	*(*int32)(unsafe.Add(a, uint32(gN))) = cJ
	lw = *(*int32)(unsafe.Add(a, _consts[41]))
	cN = lw
	dY = gN
	dZ = gM
	goto c4
c5:
	if cN != 0 {
		gP = cN
		goto c9
	}
	cO = as + 8
	goto c6
c7:
	m.StepsLeft = b - 1
	Fn7436(m, cO)
	a = m.M
	b = m.StepsLeft
	gO = 1
	lz = m.G1
	if lz == gO {
		d3 = cO
		d4 = dY
		d5 = dZ
		d6 = aS
		d7 = gO
		goto k
	}
	goto c8
da:
	d0 = dY
	goto db
dd:
	d2 = gQ
	goto de
df:
	m.StepsLeft = b - 1
	lD = Fn5831(m, d0, aS, 4016, d2)
	a = m.M
	b = m.StepsLeft
	lE = m.G1
	if lE == 1 {
		d3 = d2
		d4 = d0
		d5 = d1
		d6 = aS
		d7 = 2
		goto k
	}
	goto dg
dh:
	cP = *(*int32)(unsafe.Add(a, uint32(as)+12))
	lG = base.B2i32(cP == 0)
	if cP == 0 {
		gQ = lG
		d1 = cP
		goto dc
	}
	gR = cP
	goto di
dj:
	lI = *(*int32)(unsafe.Add(a, _consts[41]))
	if lI == 0 {
		goto dm
	}
	gS = gR
dn:
	m.G0 = as + 16
	gT = gS
	goto r
dm:
	m.StepsLeft = b - 1
	Fn7439(m, as+8)
	a = m.M
	b = m.StepsLeft
	lJ = *(*int32)(unsafe.Add(a, uint32(as)+12))
	gS = lJ
	goto dn
ap:
	cQ = gV
	goto aq
ar:
	if cQ != 0 {
		ea = cQ
		goto m
	}
	d8 = E & 3
	if d8 != 0 {
		ea = d8
		goto m
	}
	d9 = d8
	goto as
at:
	m.StepsLeft = b - 1
	Fn2819(m, e, E)
	a = m.M
	b = m.StepsLeft
	lX = m.G1
	if lX == 1 {
		n = e
		o = d9
		p = g
		q = i
		r = d
		s = E
		t = bZ
		u = f
		v = aa
		w = b0
		x = c
		y = H
		z = ar
		A = h
		B = l
		C = 7
		goto a
	}
	goto au
av:
	eb = ea
	goto aw
ax:
	if eb == 0 {
		goto do
	}
	if E&65536 != 0 {
		goto dp
	}
	gW = int32(uint32(E)>>1) & 7
	ed = int32(uint32(E)>>4) & 4095
	gX = 0
	ee = int32(uint32(E) >> 17)
dq:
	b1 = ee
	b2 = ed | 4096
	aT = gW
	b3 = ed
	at = gX
	aU = base.B2i32(32767 < uint32(ee))
	goto ay
dr:
	l7 = *(*int32)(unsafe.Add(a, uint32(E+4)))
	l8 = *(*int32)(unsafe.Add(a, uint32(E+16)))
	l9 = *(*int32)(unsafe.Add(a, uint32(E+8)))
	gW = l8
	ed = ec
	gX = l7
	ee = l9
	goto dq
do:
	ec = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if ec&4096 == 0 {
		goto dr
	}
	aW = 0
	S = E
	b5 = bZ
	br = ec
	av = b0
	aw = ar
	goto d
dp:
	aW = 0
	S = E
	b5 = bZ
	br = aa
	av = b0
	aw = ar
	goto d
az:
	if aU != 0 {
		cR = b3
		goto g
	}
	mb = base.B2i32(8191 < uint32(b3))
	if 8191 < uint32(b3) {
		cR = mb
		goto g
	}
	ef = base.B2i32(7 < uint32(aT))
	if 7 < uint32(aT) {
		cR = ef
		goto g
	}
	if at != 0 {
		cR = ef
		goto g
	}
	gY = 1
	gZ = b1<<17 | b2<<4 | aT<<(uint(gY)%32)
	he = gZ
	b4 = ef
	ab = gZ | gY
	goto aD
g:
	eg = cR
	goto aA
aB:
	eh = 0
	md = m.G1
	if md == 2 {
		goto ds
	}
	cS = b1
	cT = b2
	cU = aT
	bp = at
	g0 = eh
	g1 = eh
dt:
	mo = m.G1
	if mo == 2 {
		goto du
	}
	cV = eh
dv:
	mv = m.G1
	if mv == 0 {
		goto dw
	}
	au = g0
	ej = g1
dx:
	mz = m.G1
	g3 = 0
	if base.B2i32(mz == g3)|base.B2i32(cV == g3) != 0 {
		goto dy
	}
	aV = bp
dz:
	mC = m.G1
	if mC == 0 {
		goto dA
	}
	cW = cS
	ek = cT
	el = cU
dB:
	mE = m.G1
	if mE == 0 {
		goto dC
	}
	cX = cW
dD:
	mF = m.G1
	if base.B2i32(mF == 0)|base.B2i32(cV == 1) != 0 {
		goto dE
	}
dF:
	g8 = cX
dG:
	mH = m.G1
	if mH != 0 {
		goto dH
	}
	em = ej + 628
dI:
	g9 = g8
	en = el
dJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mI = m.G1
	if mI != 0 {
		goto dK
	}
	eo = au + 12
dL:
	mJ = m.G1
	if base.B2i32(mJ == 0)|base.B2i32(cV == 2) != 0 {
		goto dM
	}
dN:
	mM = m.G1
	if mM == 0 {
		goto dO
	}
	ha = en
dP:
	mO = m.G1
	if mO == 0 {
		goto dQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m0 = m.G1
	if m0 == 1 {
		n = e
		o = b1
		p = g
		q = i
		r = d
		s = b2
		t = aT
		u = f
		v = eg
		w = at
		x = c
		y = H
		z = aU
		A = h
		B = l
		C = 8
		goto a
	}
	hd = hc
	goto aC
ds:
	me = m.G2
	mf = m.G2
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	*(*int32)(unsafe.Add(a, uint32(me))) = mg - 24
	mh = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(mh)))
	mi = *(*int32)(unsafe.Add(a, uint32(bo)))
	mj = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	mk = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	ml = *(*int32)(unsafe.Add(a, uint32(bo)+16))
	mm = *(*int32)(unsafe.Add(a, uint32(bo)+20))
	mn = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	cS = mi
	cT = mn
	cU = mj
	bp = mk
	g0 = ml
	g1 = mm
	goto dt
l:
	mR = m.G2
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	*(*int32)(unsafe.Add(a, uint32(mS))) = et
	mT = m.G2
	mU = m.G2
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = mV + 4
	mW = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(mW)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = ep
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = eq
	*(*int32)(unsafe.Add(a, uint32(bq)+8)) = er
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = es
	*(*int32)(unsafe.Add(a, uint32(bq)+16)) = au
	*(*int32)(unsafe.Add(a, uint32(bq)+20)) = ej
	mX = m.G2
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(mX))) = mZ + 24
	hc = 0
	goto s
du:
	mp = m.G2
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mp))) = mr - 4
	ms = m.G2
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	cV = mu
	goto dv
dw:
	mw = m.G0
	ei = mw - 16
	m.G0 = ei
	mx = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(ei)+12)) = 0
	if bp != 0 {
		goto dR
	}
dS:
	au = ei
	ej = mx
	goto dx
dR:
	g2 = bp + 4
	my = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = my + 1
	goto dS
dy:
	g4 = 1
	m.StepsLeft = b - 1
	mA = Fn3301(m, 10, bp, 20, g4)
	a = m.M
	b = m.StepsLeft
	mB = m.G1
	if mB == g4 {
		ep = cS
		eq = cT
		er = cU
		es = bp
		et = 0
		goto l
	}
	aV = mA
	goto dz
dA:
	*(*int32)(unsafe.Add(a, uint32(aV+16))) = cU
	g5 = aV + 12
	*(*int32)(unsafe.Add(a, uint32(g5))) = cT
	g6 = aV + 8
	*(*int32)(unsafe.Add(a, uint32(g6))) = cS
	mD = *(*int32)(unsafe.Add(a, _consts[41]))
	cW = mD
	ek = g6
	el = g5
	goto dB
dC:
	if cW != 0 {
		g8 = cW
		goto dG
	}
	cX = au + 8
	goto dD
dE:
	m.StepsLeft = b - 1
	Fn7436(m, cX)
	a = m.M
	b = m.StepsLeft
	g7 = 1
	mG = m.G1
	if mG == g7 {
		ep = cX
		eq = ek
		er = el
		es = aV
		et = g7
		goto l
	}
	goto dF
dH:
	em = ek
	goto dI
dK:
	eo = g9
	goto dL
dM:
	m.StepsLeft = b - 1
	mK = Fn5831(m, em, aV, 4016, eo)
	a = m.M
	b = m.StepsLeft
	mL = m.G1
	if mL == 1 {
		ep = eo
		eq = em
		er = en
		es = aV
		et = 2
		goto l
	}
	goto dN
dO:
	cY = *(*int32)(unsafe.Add(a, uint32(au)+12))
	mN = base.B2i32(cY == 0)
	if cY == 0 {
		g9 = mN
		en = cY
		goto dJ
	}
	ha = cY
	goto dP
dQ:
	mP = *(*int32)(unsafe.Add(a, _consts[41]))
	if mP == 0 {
		goto dT
	}
	hb = ha
dU:
	m.G0 = au + 16
	hc = hb
	goto s
dT:
	m.StepsLeft = b - 1
	Fn7439(m, au+8)
	a = m.M
	b = m.StepsLeft
	mQ = *(*int32)(unsafe.Add(a, uint32(au)+12))
	hb = mQ
	goto dU
aE:
	eu = 1
	m2 = base.B2i32(ab == 0)
	if ab == 0 {
		aW = eu
		S = ab
		b5 = m2
		br = b4
		av = at
		aw = aU
		goto d
	}
	ev = ab & 3
	if ev != 0 {
		aW = eu
		S = ab
		b5 = ev
		br = b4
		av = at
		aw = aU
		goto d
	}
	ew = eu
	ex = ev
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn2819(m, e, ab)
	a = m.M
	b = m.StepsLeft
	m4 = m.G1
	if m4 == 1 {
		n = e
		o = ew
		p = g
		q = i
		r = d
		s = ab
		t = ex
		u = f
		v = b4
		w = at
		x = c
		y = H
		z = aU
		A = h
		B = l
		C = 9
		goto a
	}
	goto aH
aI:
	m6 = *(*int32)(unsafe.Add(a, uint32(f+24)))
	*(*int32)(unsafe.Add(a, uint32(m6))) = S
	cZ = base.B2i32(S == 0)
	goto aJ
aK:
	if cZ != 0 {
		eA = cZ
		goto n
	}
	ey = S & 3
	if ey != 0 {
		eA = ey
		goto n
	}
	ez = ey
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn2819(m, e, S)
	a = m.M
	b = m.StepsLeft
	m9 = m.G1
	if m9 == 1 {
		n = e
		o = aW
		p = g
		q = i
		r = d
		s = S
		t = ez
		u = f
		v = br
		w = av
		x = c
		y = H
		z = aw
		A = h
		B = l
		C = 10
		goto a
	}
	goto aN
aO:
	nb = *(*int32)(unsafe.Add(a, uint32(d)))
	hf = d + 20
	nc = *(*int32)(unsafe.Add(a, uint32(hf)))
	b6 = base.B2i32(aW == 0)
	T = nb >> 15
	c0 = hf
	U = nc
	goto aP
aQ:
	hg = nd
	goto aR
aS:
	hh = 0
	m.StepsLeft = b - 1
	nf = Fn3767(m, e, T, U, 57, hh, hh)
	a = m.M
	b = m.StepsLeft
	ng = m.G1
	if ng == 1 {
		n = e
		o = b6
		p = g
		q = i
		r = d
		s = T
		t = c0
		u = f
		v = U
		w = av
		x = c
		y = H
		z = aw
		A = h
		B = l
		C = 11
		goto a
	}
	bs = nf
	goto aT
aU:
	hi = 8
	hj = bs + hi
	eB = f + hi
	ni = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = ni
	*(*int32)(unsafe.Add(a, uint32(eB))) = bs
	*(*int32)(unsafe.Add(a, uint32(bs+4))) = f
	eC = *(*int32)(unsafe.Add(a, uint32(hj)))
	hk = 0
	hl = base.B2i32(eC == hk)
	if hl == hk {
		goto dV
	}
	hn = eC
dW:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 6
	b7 = eB
	c1 = c + 16
	eD = hn
	eE = hl
	goto aV
dV:
	hm = eC + 4
	*(*int32)(unsafe.Add(a, uint32(hm))) = bs
	hn = hm
	goto dW
aW:
	ho = 1
	m.StepsLeft = b - 1
	nk = Fn3770(m, e, T, U, 53, ho, c1)
	a = m.M
	b = m.StepsLeft
	nl = m.G1
	if nl == ho {
		n = e
		o = b7
		p = g
		q = i
		r = d
		s = T
		t = c1
		u = f
		v = U
		w = eD
		x = c
		y = H
		z = eE
		A = h
		B = l
		C = 12
		goto a
	}
	aX = nk
	goto aX
aY:
	hp = aX + 8
	hq = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hq
	*(*int32)(unsafe.Add(a, uint32(b7))) = aX
	*(*int32)(unsafe.Add(a, uint32(aX+4))) = f
	eF = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = 0
	hs = base.B2i32(eF == hr)
	if hs == hr {
		goto dX
	}
	hu = eF
dY:
	eG = hu
	eH = hs
	eI = hq
	goto aZ
dX:
	ht = eF + 4
	*(*int32)(unsafe.Add(a, uint32(ht))) = aX
	hu = ht
	goto dY
a0:
	hv = 0
	m.StepsLeft = b - 1
	no = Fn3767(m, e, T, U, 57, hv, hv)
	a = m.M
	b = m.StepsLeft
	np = m.G1
	if np == 1 {
		n = e
		o = eG
		p = g
		q = i
		r = d
		s = T
		t = aX
		u = f
		v = U
		w = eH
		x = c
		y = H
		z = eI
		A = h
		B = l
		C = 13
		goto a
	}
	aY = no
	goto a1
a2:
	hw = 8
	hx = aY + hw
	hy = f + hw
	eJ = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = eJ
	*(*int32)(unsafe.Add(a, uint32(hy))) = aY
	*(*int32)(unsafe.Add(a, uint32(aY+4))) = f
	c2 = *(*int32)(unsafe.Add(a, uint32(hx)))
	hz = base.B2i32(c2 == 0)
	if c2 == 0 {
		c3 = aY
		c4 = c2
		b8 = hz
		b9 = eJ
		goto o
	}
	hA = c2 + 4
	*(*int32)(unsafe.Add(a, uint32(hA))) = aY
	hB = hA
	hC = hz
	hD = eJ
	goto a3
a4:
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	goto a5
a6:
	hE = 1
	m.StepsLeft = b - 1
	nt = Fn3770(m, e, T, U, 52, hE, c)
	a = m.M
	b = m.StepsLeft
	nu = m.G1
	if nu == hE {
		n = e
		o = c3
		p = g
		q = i
		r = d
		s = T
		t = c4
		u = f
		v = U
		w = b8
		x = c
		y = H
		z = b9
		A = h
		B = l
		C = 14
		goto a
	}
	aZ = nt
	goto a7
a8:
	hF = 8
	c5 = aZ + hF
	hG = f + hF
	eK = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = eK
	*(*int32)(unsafe.Add(a, uint32(hG))) = aZ
	*(*int32)(unsafe.Add(a, uint32(aZ+4))) = f
	ca = *(*int32)(unsafe.Add(a, uint32(c5)))
	nw = base.B2i32(ca == 0)
	if ca == 0 {
		c6 = nw
		cb = aZ
		cc = eK
		bt = ca
		bu = c5
		ac = b8
		ad = b9
		goto h
	}
	hH = ca + 4
	*(*int32)(unsafe.Add(a, uint32(hH))) = aZ
	hI = hH
	hJ = eK
	hK = ca
	hL = c5
	goto a9
ba:
	c7 = c6
	goto bb
bc:
	if c7 != 0 {
		hS = c7
		eP = g
		eQ = cb
		eR = cc
		eS = bt
		eT = bu
		goto bm
	}
	hM = d + 20
	nz = *(*int32)(unsafe.Add(a, uint32(hM)))
	nA = *(*int32)(unsafe.Add(a, uint32(d)))
	cd = hM
	c8 = nA >> 15
	c9 = nz
	goto bd
be:
	hN = 0
	m.StepsLeft = b - 1
	nC = Fn3767(m, e, c8, c9, 9, hN, hN)
	a = m.M
	b = m.StepsLeft
	nD = m.G1
	if nD == 1 {
		n = e
		o = cd
		p = g
		q = i
		r = d
		s = c8
		t = c9
		u = bt
		v = bu
		w = ac
		x = c
		y = H
		z = ad
		A = h
		B = l
		C = 15
		goto a
	}
	a0 = nC
	goto bf
bg:
	eL = a0 + 8
	da = g + 12
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = db
	*(*int32)(unsafe.Add(a, uint32(da))) = a0
	*(*int32)(unsafe.Add(a, uint32(db+4))) = a0
	nF = base.B2i32(h == 0)
	if h == 0 {
		hV = cd
		hW = nF
		hX = a0
		hY = eL
		hZ = da
		h0 = db
		goto bp
	}
	nG = *(*int32)(unsafe.Add(a, uint32(d)))
	nH = *(*int32)(unsafe.Add(a, uint32(cd)))
	dc = nH
	dd = nG >> 15
	eM = eL
	ce = da
	eN = db
	goto bh
bi:
	hO = 0
	m.StepsLeft = b - 1
	nJ = Fn3767(m, e, dd, dc, 9, hO, hO)
	a = m.M
	b = m.StepsLeft
	nK = m.G1
	if nK == 1 {
		n = e
		o = dc
		p = dd
		q = i
		r = d
		s = a0
		t = eM
		u = ce
		v = eN
		w = ac
		x = c
		y = H
		z = ad
		A = h
		B = l
		C = 16
		goto a
	}
	cf = nJ
	goto bj
bk:
	eO = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf+8))) = eO
	*(*int32)(unsafe.Add(a, uint32(ce))) = cf
	hP = eO + 4
	*(*int32)(unsafe.Add(a, uint32(hP))) = cf
	hQ = hP
	hR = eO
	goto bl
bn:
	hT = base.B2i32(2147483646 < uint32(h))
	if 2147483646 < uint32(h) {
		bG = e
		bH = hT
		bI = eP
		bJ = i
		bK = d
		bL = eQ
		bM = eR
		bN = eS
		bO = eT
		bP = ac
		bQ = H
		bR = ad
		bS = h
		bT = l
		goto c
	}
	hU = hT
	goto bo
bq:
	h1 = 1
	bv = i + 12
	h2 = h + h1
	cg = d + 20
	de = h1
	goto br
bt:
	nP = *(*int32)(unsafe.Add(a, uint32(cg)))
	nQ = *(*int32)(unsafe.Add(a, uint32(d)))
	dg = nQ >> 15
	dh = nP
	goto bu
bv:
	h5 = 0
	m.StepsLeft = b - 1
	nS = Fn3767(m, e, dg, dh, 9, h5, h5)
	a = m.M
	b = m.StepsLeft
	nT = m.G1
	if nT == 1 {
		n = e
		o = bv
		p = dg
		q = dh
		r = d
		s = df
		t = cg
		u = eU
		v = de
		w = ac
		x = c
		y = H
		z = ad
		A = h
		B = l
		C = 17
		goto a
	}
	a1 = nS
	goto bw
bx:
	eV = a1 + 8
	h6 = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = h6
	*(*int32)(unsafe.Add(a, uint32(bv))) = a1
	eW = h6 + 4
	*(*int32)(unsafe.Add(a, uint32(eW))) = a1
	eX = df - 1
	if eX != 0 {
		h3 = eW
		h4 = eV
		df = eX
		eU = a1
		goto bs
	}
	eY = eW
	eZ = eV
	e0 = eX
	goto by
bA:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = e2
	i1 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = i1
	ic = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ic
	id = ae + 8
	nX = *(*int32)(unsafe.Add(a, uint32(id)))
	ie = 1
	*(*int32)(unsafe.Add(a, uint32(id))) = e1 - ie
	e3 = ae + 16
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(e3))))
	*(*uint8)(unsafe.Add(a, uint32(e3))) = uint8(ie)
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = e2
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = i1
	ig = c + 48
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ig
	a4 = nY
	ch = e3
	by = e2
	a5 = nX
	a6 = ig
	a7 = ic
	goto bB
bC:
	ih = 1
	m.StepsLeft = b - 1
	n0 = Fn3883(m, e, a2, a7, a6, a3, d, ae, ih)
	a = m.M
	b = m.StepsLeft
	n1 = m.G1
	if n1 == ih {
		n = e
		o = a2
		p = ax
		q = a3
		r = d
		s = ae
		t = a4
		u = ch
		v = by
		w = a5
		x = c
		y = a6
		z = a7
		A = bw
		B = bx
		C = 18
		goto a
	}
	bz = n0
	goto bD
bE:
	if bz == 0 {
		aA = bz
		aB = a2
		aC = ax
		aD = a3
		aE = d
		aF = ae
		aG = a4
		aH = ch
		ai = by
		aI = a5
		aJ = a6
		aK = a7
		aL = bw
		aM = bx
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(ch))) = uint8(a4)
	*(*int32)(unsafe.Add(a, uint32(ae+8))) = a5
	ii = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if ii != 0 {
		goto dZ
	}
	ij = d
	ik = ae
d0:
	di = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if di == 0 {
		bG = bz
		bH = a2
		bI = ax
		bJ = a3
		bK = ij
		bL = ik
		bM = a4
		bN = di
		bO = by
		bP = a5
		bQ = a6
		bR = a7
		bS = bw
		bT = bx
		goto c
	}
	e6 = ax + 12
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e7+4))) = di
	n5 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(e6))) = n5
	n6 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(n6+8))) = e7
	bG = bz
	bH = a2
	bI = ax
	bJ = a3
	bK = e6
	bL = e7
	bM = a4
	bN = di
	bO = by
	bP = a5
	bQ = a6
	bR = a7
	bS = bw
	bT = bx
	goto c
dZ:
	e4 = ax + 12
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e5+4))) = ii
	n3 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(e4))) = n3
	n4 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(n4+8))) = e5
	ij = e4
	ik = e5
	goto d0
bG:
	e9 = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if e9 != 0 {
		bD = P
		dq = ay
		az = bA
		a8 = V
		a9 = K
		ba = W
		bE = e9
		dr = e8
		bb = ci
		bc = cj
		bd = af
		be = ag
		bf = ah
		goto i
	}
	fa = e9
	bB = 0
	goto bH
bI:
	im = 1
	m.StepsLeft = b - 1
	n9 = Fn3774(m, P, ay, d, im)
	a = m.M
	b = m.StepsLeft
	oa = m.G1
	if oa == im {
		n = P
		o = ay
		p = bA
		q = V
		r = d
		s = K
		t = W
		u = fa
		v = bB
		w = ci
		x = c
		y = cj
		z = af
		A = ag
		B = ah
		C = 19
		goto a
	}
	dj = n9
	goto bJ
bK:
	if dj == 0 {
		aA = P
		aB = ay
		aC = bA
		aD = V
		aE = d
		aF = K
		aG = W
		aH = dj
		ai = bB
		aI = ci
		aJ = cj
		aK = af
		aL = ag
		aM = ah
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(ay+12)))
	in = Q
d1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = *(*int32)(unsafe.Add(a, uint32(in+8)))
	if dk != 0 {
		goto d2
	}
d3:
	io = dk
d4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ck = *(*int32)(unsafe.Add(a, uint32(io+8)))
	if ck != 0 {
		goto d5
	}
d6:
	ip = *(*int32)(unsafe.Add(a, uint32(ck+8)))
	iq = 4
	fb = *(*int32)(unsafe.Add(a, uint32(ck+iq)))
	*(*int32)(unsafe.Add(a, uint32(ip+iq))) = fb
	if fb != 0 {
		goto d7
	}
d8:
	ir = Q
d9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ir+8)))
	if cl != 0 {
		goto ea
	}
eb:
	is = *(*int32)(unsafe.Add(a, uint32(cl+8)))
	it = 4
	fc = *(*int32)(unsafe.Add(a, uint32(cl+it)))
	*(*int32)(unsafe.Add(a, uint32(is+it))) = fc
	if fc != 0 {
		goto ec
	}
ed:
	cm = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	iu = 4
	fd = *(*int32)(unsafe.Add(a, uint32(Q+iu)))
	*(*int32)(unsafe.Add(a, uint32(cm+iu))) = fd
	if fd != 0 {
		goto ee
	}
ef:
	iv = 12
	dl = Q + 8
	of = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(ay+iv))) = of
	dm = bA + iv
	fe = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = Q
	*(*int32)(unsafe.Add(a, uint32(dl))) = fe
	*(*int32)(unsafe.Add(a, uint32(fe+4))) = Q
	if K == 0 {
		iL = P
		iM = dl
		iN = dm
		iO = V
		iP = d
		iQ = K
		iR = W
		iS = fe
		iT = bB
		iU = Q
		iV = c
		iW = k
		iX = cm
		iY = af
		iZ = ag
		i0 = ah
		goto b2
	}
	m.StepsLeft = b - 1
	N = Fn8209(m, 24)
	a = m.M
	b = m.StepsLeft
	if N == 0 {
		aA = P
		aB = dl
		aC = dm
		aD = V
		aE = d
		aF = K
		aG = W
		aH = N
		ai = bB
		aI = Q
		aJ = cm
		aK = af
		aL = ag
		aM = ah
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = Q
	*(*int32)(unsafe.Add(a, uint32(N+8))) = d
	iw = 1
	*(*int32)(unsafe.Add(a, uint32(N+16))) = iw
	*(*int32)(unsafe.Add(a, uint32(N+20))) = W
	ix = 0
	*(*int32)(unsafe.Add(a, uint32(N+4))) = ix
	iy = 12
	iz = K + iy
	og = *(*int32)(unsafe.Add(a, uint32(iz)))
	ff = og + iw
	*(*int32)(unsafe.Add(a, uint32(iz))) = ff
	*(*int32)(unsafe.Add(a, uint32(N+iy))) = ff
	oh = *(*int32)(unsafe.Add(a, uint32(K)))
	if oh == ix {
		goto eg
	}
	iA = 4
	oi = *(*int32)(unsafe.Add(a, uint32(K+iA)))
	*(*int32)(unsafe.Add(a, uint32(oi+iA))) = N
eh:
	*(*int32)(unsafe.Add(a, uint32(K+4))) = N
	oj = *(*int32)(unsafe.Add(a, uint32(d+20)))
	ok = *(*int32)(unsafe.Add(a, uint32(d)))
	cn = ok >> 15
	co = oj
	fg = N
	dn = ff
	do = Q
	dp = cm
	goto bL
d2:
	oc = *(*int32)(unsafe.Add(a, uint32(dk)))
	if oc&-2 != 2 {
		in = dk
		goto d1
	}
	goto d3
d5:
	od = *(*int32)(unsafe.Add(a, uint32(ck)))
	if od&-2 != 2 {
		io = ck
		goto d4
	}
	goto d6
d7:
	*(*int32)(unsafe.Add(a, uint32(fb+8))) = ip
	goto d8
ea:
	oe = *(*int32)(unsafe.Add(a, uint32(cl)))
	if oe&-2 != 2 {
		ir = cl
		goto d9
	}
	goto eb
ec:
	*(*int32)(unsafe.Add(a, uint32(fc+8))) = is
	goto ed
ee:
	*(*int32)(unsafe.Add(a, uint32(fd+8))) = cm
	goto ef
eg:
	*(*int32)(unsafe.Add(a, uint32(K))) = N
	goto eh
bM:
	iB = 0
	m.StepsLeft = b - 1
	om = Fn3767(m, P, cn, co, 9, iB, iB)
	a = m.M
	b = m.StepsLeft
	on = m.G1
	if on == 1 {
		n = P
		o = cn
		p = co
		q = V
		r = d
		s = K
		t = W
		u = fg
		v = dn
		w = do
		x = c
		y = dp
		z = af
		A = ag
		B = ah
		C = 20
		goto a
	}
	bC = om
	goto bN
bO:
	fh = V + 12
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(bC+8))) = fi
	*(*int32)(unsafe.Add(a, uint32(fh))) = bC
	*(*int32)(unsafe.Add(a, uint32(fi+4))) = bC
	bG = P
	bH = cn
	bI = co
	bJ = V
	bK = fh
	bL = fi
	bM = W
	bN = bC
	bO = dn
	bP = do
	bQ = dp
	bR = af
	bS = ag
	bT = ah
	goto c
bP:
	iC = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = iC
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	iD = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = iD
	bF = iD
	cp = iC
	goto bQ
bR:
	iE = 1
	m.StepsLeft = b - 1
	or = Fn3774(m, bD, bF, d, iE)
	a = m.M
	b = m.StepsLeft
	os = m.G1
	if os == iE {
		n = bD
		o = bF
		p = az
		q = a8
		r = d
		s = a9
		t = ba
		u = bE
		v = cp
		w = bb
		x = c
		y = bc
		z = bd
		A = be
		B = bf
		C = 21
		goto a
	}
	cq = or
	goto bS
bT:
	if cq == 0 {
		aA = cq
		aB = bF
		aC = az
		aD = a8
		aE = d
		aF = a9
		aG = ba
		aH = bE
		ai = cp
		aI = bb
		aJ = bc
		aK = bd
		aL = be
		aM = bf
		goto b
	}
	iF = *(*int32)(unsafe.Add(a, uint32(c)+68))
	fj = *(*int32)(unsafe.Add(a, uint32(iF+8)))
	iG = 4
	fk = *(*int32)(unsafe.Add(a, uint32(iF+iG)))
	*(*int32)(unsafe.Add(a, uint32(fj+iG))) = fk
	if fk != 0 {
		goto ei
	}
ej:
	ds = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if ds == 0 {
		bG = cq
		bH = bF
		bI = az
		bJ = a8
		bK = fj
		bL = a9
		bM = ba
		bN = ds
		bO = cp
		bP = bb
		bQ = bc
		bR = bd
		bS = be
		bT = bf
		goto c
	}
	fl = az + 12
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fm+4))) = ds
	ou = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(fl))) = ou
	ov = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(ov+8))) = fm
	iH = fl
	iI = fm
	iJ = ds
	goto bU
ei:
	*(*int32)(unsafe.Add(a, uint32(fk+8))) = fj
	goto ej
bV:
	iK = bO
	goto bW
bX:
	m.G0 = c + 80
	m.StepsLeft = b
	return ai
bZ:
	m.StepsLeft = b - 1
	Fn2365(m, 16852581, 0)
	a = m.M
	b = m.StepsLeft
	oz = m.G1
	if oz == 1 {
		n = fn
		o = fo
		p = fp
		q = fq
		r = fr
		s = fs
		t = ft
		u = fu
		v = fv
		w = fw
		x = fx
		y = fz
		z = fA
		A = fB
		B = fC
		C = 22
		goto a
	}
	goto b0
b1:
	base.Wasm_trap_unreachable()
	for {
	}
b3:
	m.StepsLeft = b - 1
	Fn2365(m, 16852581, 0)
	a = m.M
	b = m.StepsLeft
	oC = m.G1
	if oC == 1 {
		n = iL
		o = iM
		p = iN
		q = iO
		r = iP
		s = iQ
		t = iR
		u = iS
		v = iT
		w = iU
		x = iV
		y = iX
		z = iY
		A = iZ
		B = i0
		C = 23
		goto a
	}
	goto b4
b5:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3955(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, eK, eL, eM, eN, eO, u, eP, eQ, eR, eS, eT, eU, eV, eW, eX int32
	var eY, eZ, e0, n, y, aa, J, K, bn, cG, cH, cI, cJ, cK, cL, e1 int32
	var e2, e3, e4, e5, e6, e7, f, e8, e9, av, C, cM, x, aw, bo, z int32
	var cN, fa, bp, ax, fb, cO, ay, az, ab, bq, cP, cQ, cR, cS, aA, br int32
	var bs, bt, fc, bu, aB, fd, cT, aC, bv, aD, aE, fe, aF, bw, cU, ff int32
	var cV, ac, ad, cW, fg, fh, fi, bx, aG, aH, by, p, d, q, bz, fj int32
	var cX, fk, fl, r, fm, bA, fn, cY, cZ, c0, bB, fo, fp, fq, fr, bC int32
	var aI, aJ, bD, bE, fs, ft, c1, fu, e, fv, fw, c2, c3, c4, bF, fx int32
	var c5, bG, aK, bH, fy, bI, c6, ae, fz, fA, fB, fC, fD, aL, fE, fF int32
	var fG, fH, D, c7, c8, bJ, fI, fJ, fK, fL, fM, fN, fO, aM, fP, fQ int32
	var c9, fR, bK, A, da, fS, db, bL, bM, fT, bN, fU, dc, fV, fW, aN int32
	var fX, fY, dd, fZ, bO, f0, de, df, f1, f2, f3, bP, bQ, bR, f4, f5 int32
	var f6, f7, f8, f9, aO, ga, gb, gc, dg, gd, o, ge, gf, af, gg, dh int32
	var gh, gi, gj, bS, gk, ag, gl, di, gm, dj, gn, bT, ah, gp, dk, gq int32
	var gr, gs, bU, gt, ai, gu, gv, bV, aP, bW, gw, dl, gx, gy, aj, gz int32
	var bX, dm, aQ, c, gA, dn, gB, gC, ak, gD, do, aR, gE, dp, gF, gG int32
	var al, gH, dq, dr, gI, gJ, aS, gK, ds, gL, gM, am, gN, dt, aT, gO int32
	var du, gP, gQ, L, gR, dv, gS, dw, gT, gU, gV, gW, gX, bY, gY, gZ int32
	var g0, aU, E, dx, g1, g2, g3, g4, g5, g6, g7, aV, g8, g9, bZ, s int32
	var ha, dy, b0, hb, dz, hc, hd, aW, he, hf, hg, aX, hh, hi, dA, hj int32
	var b1, hk, aY, b2, hl, hm, hn, dB, ho, b3, b4, b5, hp, hq, hr, hs int32
	var ht, hu, b6, hv, hw, hx, dC, hy, b7, hz, aZ, hA, dD, hB, hC, an int32
	var hD, dE, a0, hE, dF, hF, hG, ao, hH, dG, a1, hI, dH, hJ, hK, N int32
	var hL, dI, hM, dJ, dK, hN, hO, O, hP, dL, hQ, dM, dN, hR, hS, ap int32
	var hT, dO, a2, hU, dP, hV, hW, P, hX, dQ, dR, dS, dT, hY, hZ, a3 int32
	var h0, dU, h1, h2, Q, h3, dV, a4, h4, dW, h5, h6, F, h7, dX, dY int32
	var b8, h8, dZ, h9, ia, ib, ic, id, b9, ie, ig, ih, a5, G, d0, ii int32
	var ij, ik, il, im, in, io, a6, ip, iq, ca, t, ir, d1, cb, is, d2 int32
	var it, iu, a7, iv, iw, ix, a8, iy, iz, d3, iA, cc, iB, a9, cd, iC int32
	var iD, iE, d4, iF, ce, cf, cg, iG, iH, iI, iJ, iK, iL, ch, iM, iN int32
	var iO, d5, iP, ci, iQ, ba, iR, d6, iS, iT, R, iU, d7, bb, iV, d8 int32
	var iW, iX, S, iY, d9, bc, iZ, ea, i0, i1, T, i2, eb, ec, cj, i3 int32
	var ed, ee, i4, i5, U, i6, ef, bd, i7, eg, i8, i9, V, ja, eh, be int32
	var jb, ei, jc, jd, aq, je, ck, jf, w, ar, jg, ej, jh, ji, jj, cl int32
	var jk, bf, jl, jm, jn, W, jo, ek, el, cm, jp, em, en, jq, jr, H int32
	var js, eo, ep, eq, bg, jt, er, ju, jv, I, jw, cn, es, bh, bi, jx int32
	var et, jy, eu, jz, jA, X, jB, co, cp, bj, as, cq, jC, ev, jD, jE int32
	var Y, jF, cr, cs, jG, bk, ct, cu, jH, ew, jI, jJ, cv, jK, ex, cw int32
	var cx, cy, jL, bl, jM, ey, jN, jO, at, jP, cz, cA, cB, jQ, ez, cC int32
	var Z, cD, cE, jR, eA, jS, jT, au, jU, cF, eB, jV, eC, jW, jX, eD int32
	var bm, jY, eE, eF, g, h, i, j, k, l, jZ, j0, j1, j2, j3, j4 int32
	var v, j5, j6, j7 int32
	var eG, eH, eI, eJ int64
	_ = fe
	B = 0
	eK = m.G1
	if eK == 2 {
		goto l
	}
	n = l0
	y = l1
	aa = l2
	J = l3
	K = l4
	bn = l5
	cG = B
	cH = B
	cI = B
	cJ = B
	cK = B
	cL = B
m:
	e1 = m.G1
	if e1 == 2 {
		goto n
	}
	f = B
o:
	e8 = m.G1
	if e8 == 0 {
		goto p
	}
	aG = y
	aH = cG
	by = cH
	p = cI
	d = cJ
	q = cK
	bz = cL
q:
	fj = m.G1
	cX = 0
	if base.B2i32(fj == cX)|base.B2i32(f == cX) != 0 {
		goto r
	}
	r = by
s:
	fm = m.G1
	if fm == 0 {
		goto t
	}
	aI = aG
	aJ = aa
	bD = aH
	bE = bz
u:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(f == 1) != 0 {
		goto v
	}
	e = bE
w:
	fv = m.G1
	if fv == 0 {
		goto x
	}
	bG = aI
	aK = aJ
	bH = bD
y:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(f == 2) != 0 {
		goto z
	}
	o = bG
A:
	ge = m.G1
	if ge == 0 {
		goto B
	}
	af = bH
C:
	gg = m.G1
	if af != 0 {
		goto D
	}
	dh = 1
E:
	if dh != 0 {
		goto F
	}
	ag = af
G:
	gl = m.G1
	if gl == 0 {
		goto H
	}
	bT = aK
	ah = ag
I:
	gp = m.G1
	if ah != 0 {
		goto J
	}
	dk = 1
K:
	if dk != 0 {
		goto L
	}
	ai = ah
M:
	gu = m.G1
	if gu == 0 {
		goto N
	}
	aP = bT
	bW = ai
O:
	gw = m.G1
	if base.B2i32(gw == 0)|base.B2i32(f == 5) != 0 {
		goto P
	}
	aj = aP
Q:
	gz = m.G1
	if gz == 0 {
		goto R
	}
	aQ = aj
	c = bW
S:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(f == 6) != 0 {
		goto T
	}
	ak = aQ
U:
	gD = m.G1
	if gD == 0 {
		goto V
	}
	aR = ak
W:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(f == 7) != 0 {
		goto X
	}
	al = aR
Y:
	gH = m.G1
	if gH == 0 {
		goto Z
	}
	aS = al
aa:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(f == 8) != 0 {
		goto ab
	}
	am = aS
ac:
	gN = m.G1
	if gN == 0 {
		goto ad
	}
	aT = am
ae:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(f == 9) != 0 {
		goto af
	}
	L = aT
ag:
	gR = m.G1
	if gR == 0 {
		goto ah
	}
ai:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(f == 10) != 0 {
		goto aj
	}
	b7 = L
ak:
	hz = m.G1
	if hz == 0 {
		goto al
	}
	aZ = b7
am:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(f == 11) != 0 {
		goto an
	}
	an = aZ
ao:
	hD = m.G1
	if hD == 0 {
		goto ap
	}
	a0 = an
aq:
	hE = m.G1
	if base.B2i32(hE == 0)|base.B2i32(f == 12) != 0 {
		goto ar
	}
	ao = a0
as:
	hH = m.G1
	if hH == 0 {
		goto at
	}
	a1 = ao
au:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(f == 13) != 0 {
		goto av
	}
	N = a1
aw:
	hL = m.G1
	if hL == 0 {
		goto ax
	}
ay:
	hM = m.G1
	if base.B2i32(hM == 0)|base.B2i32(f == 14) != 0 {
		goto az
	}
	O = N
aA:
	hP = m.G1
	if hP == 0 {
		goto aB
	}
aC:
	hQ = m.G1
	if base.B2i32(hQ == 0)|base.B2i32(f == 15) != 0 {
		goto aD
	}
	ap = O
aE:
	hT = m.G1
	if hT == 0 {
		goto aF
	}
	a2 = ap
aG:
	hU = m.G1
	if base.B2i32(hU == 0)|base.B2i32(f == 16) != 0 {
		goto aH
	}
	P = a2
aI:
	hX = m.G1
	if hX == 0 {
		goto aJ
	}
	a3 = P
aK:
	h0 = m.G1
	if base.B2i32(h0 == 0)|base.B2i32(f == 17) != 0 {
		goto aL
	}
	Q = r
aM:
	h3 = m.G1
	if h3 == 0 {
		goto aN
	}
	a4 = a3
aO:
	h4 = m.G1
	if base.B2i32(h4 == 0)|base.B2i32(f == 18) != 0 {
		goto aP
	}
	F = Q
aQ:
	h7 = m.G1
	if h7 == 0 {
		goto aR
	}
	b8 = a4
aS:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(f == 19) != 0 {
		goto aT
	}
	ci = b8
aU:
	iQ = m.G1
	if iQ == 0 {
		goto aV
	}
	ba = ci
aW:
	iR = m.G1
	if base.B2i32(iR == 0)|base.B2i32(f == 20) != 0 {
		goto aX
	}
	R = F
aY:
	iU = m.G1
	if iU == 0 {
		goto aZ
	}
	bb = ba
a0:
	iV = m.G1
	if base.B2i32(iV == 0)|base.B2i32(f == 21) != 0 {
		goto a1
	}
	S = R
a2:
	iY = m.G1
	if iY == 0 {
		goto a3
	}
	bc = bb
a4:
	iZ = m.G1
	if base.B2i32(iZ == 0)|base.B2i32(f == 22) != 0 {
		goto a5
	}
	T = S
a6:
	i2 = m.G1
	if i2 == 0 {
		goto a7
	}
	cj = bc
a8:
	i3 = m.G1
	if base.B2i32(i3 == 0)|base.B2i32(f == 23) != 0 {
		goto a9
	}
	U = T
ba:
	i6 = m.G1
	if i6 == 0 {
		goto bb
	}
	bd = cj
bc:
	i7 = m.G1
	if base.B2i32(i7 == 0)|base.B2i32(f == 24) != 0 {
		goto bd
	}
	V = U
be:
	ja = m.G1
	if ja == 0 {
		goto bf
	}
	be = bd
bg:
	jb = m.G1
	if base.B2i32(jb == 0)|base.B2i32(f == 25) != 0 {
		goto bh
	}
	aq = V
bi:
	je = m.G1
	if je == 0 {
		goto bj
	}
	w = be
	ar = aq
bk:
	jg = m.G1
	if ar != 0 {
		goto bl
	}
	ej = 1
bm:
	if ej != 0 {
		goto bn
	}
	bf = ar
bo:
	jl = m.G1
	if base.B2i32(jl == 0)|base.B2i32(f == 27) != 0 {
		goto bp
	}
	W = bf
bq:
	jo = m.G1
	if jo == 0 {
		goto br
	}
	cm = o
bs:
	jp = m.G1
	if base.B2i32(jp == 0)|base.B2i32(f == 28) != 0 {
		goto bt
	}
	H = W
bu:
	js = m.G1
	if js == 0 {
		goto bv
	}
	bg = cm
bw:
	jt = m.G1
	if base.B2i32(jt == 0)|base.B2i32(f == 29) != 0 {
		goto bx
	}
	I = H
by:
	jw = m.G1
	if jw == 0 {
		goto bz
	}
	bh = bg
	bi = e
bA:
	jx = m.G1
	if bn != 0 {
		goto bB
	}
	et = 1
bC:
	if et != 0 {
		goto bD
	}
	ex = bh
	cw = c
	cx = I
	cy = bi
bE:
	jL = m.G1
	if jL == 0 {
		goto bF
	}
	bl = ex
bG:
	jM = m.G1
	if base.B2i32(jM == 0)|base.B2i32(f == 33) != 0 {
		goto bH
	}
	at = cx
bI:
	jP = m.G1
	if jP == 0 {
		goto bJ
	}
	cC = bl
	Z = cw
	cD = at
	cE = cy
bK:
	jR = m.G1
	if base.B2i32(jR == 0)|base.B2i32(f == 34) != 0 {
		goto bL
	}
	au = cD
bM:
	jU = m.G1
	if jU == 0 {
		goto bN
	}
	eB = cE
bO:
	jV = m.G1
	if base.B2i32(jV == 0)|base.B2i32(f == 35) != 0 {
		goto bP
	}
	eD = Z
bQ:
	bm = eD
bR:
	jY = m.G1
	if jY == 0 {
		goto bS
	}
bT:
	m.StepsLeft = b
	return
l:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 48
	eO = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(eO)))
	eP = *(*int32)(unsafe.Add(a, uint32(u)))
	eQ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	eR = *(*int32)(unsafe.Add(a, uint32(u)+12))
	eS = *(*int32)(unsafe.Add(a, uint32(u)+16))
	eT = *(*int32)(unsafe.Add(a, uint32(u)+20))
	eU = *(*int32)(unsafe.Add(a, uint32(u)+24))
	eV = *(*int32)(unsafe.Add(a, uint32(u)+28))
	eW = *(*int32)(unsafe.Add(a, uint32(u)+32))
	eX = *(*int32)(unsafe.Add(a, uint32(u)+36))
	eY = *(*int32)(unsafe.Add(a, uint32(u)+40))
	eZ = *(*int32)(unsafe.Add(a, uint32(u)+44))
	e0 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	n = eP
	y = e0
	aa = eQ
	J = eR
	K = eS
	bn = eT
	cG = eU
	cH = eV
	cI = eW
	cJ = eX
	cK = eY
	cL = eZ
	goto m
a:
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = l
	j1 = m.G2
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = j3 + 4
	j4 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(v))) = n
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = bn
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(v)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+44)) = k
	j5 = m.G2
	j6 = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(j5))) = j7 + 48
	m.StepsLeft = b
	return
n:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 4
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	f = e7
	goto o
p:
	e9 = m.G0
	av = e9 - 336
	m.G0 = av
	C = *(*int32)(unsafe.Add(a, uint32(y - -64)))
	cM = 8
	x = *(*int32)(unsafe.Add(a, uint32(aa+cM)))
	aw = *(*int32)(unsafe.Add(a, uint32(y+60)))
	bo = *(*int32)(unsafe.Add(a, uint32(aw+cM)))
	z = *(*int32)(unsafe.Add(a, uint32(y+112)))
	cN = bo + z<<2
	fa = *(*int32)(unsafe.Add(a, uint32(cN)))
	if uint32(fa) <= uint32(x) {
		goto bU
	}
	cS = z - 8
	if uint32(z) < uint32(cS) {
		goto bV
	}
	aA = cS
bW:
	br = z
	bs = cN - 4
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(br) <= uint32(aA) {
		bu = aA
		goto c
	}
	bt = br - 1
	fc = *(*int32)(unsafe.Add(a, uint32(bs)))
	if uint32(x) < uint32(fc) {
		br = bt
		bs = bs - 4
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(y+112))) = bt
	ac = C + bt
	ad = aA
b:
	cW = 0
	fg = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	if fh&16 != 0 {
		goto bY
	}
	bx = cW
bZ:
	aG = bx + 44
	aH = cW
	by = bx
	p = ac
	d = av
	q = fg
	bz = ad
	goto q
c:
	aB = av + 328
	fd = *(*int32)(unsafe.Add(a, uint32(aw)))
	cT = *(*int32)(unsafe.Add(a, uint32(aw+8)))
	aC = 0
	bv = fd - 1
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = int32(uint32(bv-aC)>>1) + aC
	aE = *(*int32)(unsafe.Add(a, uint32(cT+aD<<2)))
	if x == aE {
		goto b1
	}
	fe = base.B2i32(uint32(aE) < uint32(x))
	if uint32(aE) < uint32(x) {
		goto b2
	}
	aF = aC
b3:
	if uint32(aE) < uint32(x) {
		goto b4
	}
	bw = aD - 1
b5:
	if uint32(aF) <= uint32(bw) {
		aC = aF
		bv = bw
		goto b0
	}
	cU = aF - 1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cU + C
	ff = *(*int32)(unsafe.Add(a, uint32(cT+cU<<2)))
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = x - ff
b6:
	cV = *(*int32)(unsafe.Add(a, uint32(av)+328))
	*(*int32)(unsafe.Add(a, uint32(y+112))) = cV - C
	ac = cV
	ad = bu
	goto b
bU:
	bp = z + 1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if uint32(bp) < uint32(ax) {
		goto b7
	}
b8:
	ac = C + z
	ad = ax
	goto b
b9:
	cO = z + 9
	if uint32(cO) < uint32(ax) {
		goto ca
	}
	ay = ax
cb:
	if uint32(ay) <= uint32(bp) {
		bu = ay
		goto c
	}
	az = ay - 1
	ab = z
	bq = bo + z<<2 + 4
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = *(*int32)(unsafe.Add(a, uint32(bq)))
	if uint32(x) < uint32(cP) {
		goto cd
	}
	if x == cP {
		goto ce
	}
	cR = ab + 1
	if az != cR {
		ab = cR
		bq = bq + 4
		goto cc
	}
	bu = az
	goto c
b7:
	fb = *(*int32)(unsafe.Add(a, uint32(bp<<2+bo)))
	if uint32(fb) <= uint32(x) {
		goto b9
	}
	goto b8
ca:
	ay = cO
	goto cb
cd:
	*(*int32)(unsafe.Add(a, uint32(y+112))) = ab
	ac = C + ab
	ad = az
	goto b
ce:
	cQ = ab + 1
	*(*int32)(unsafe.Add(a, uint32(y+112))) = cQ
	ac = C + cQ
	ad = az
	goto b
bV:
	aA = 0
	goto bW
b1:
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(aB))) = C + aD
	goto b6
b2:
	aF = aD + 1
	goto b3
b4:
	bw = bv
	goto b5
bY:
	fi = *(*int32)(unsafe.Add(a, uint32(n+8)))
	bx = fi
	goto bZ
r:
	m.StepsLeft = b - 1
	fk = Fn3771(m, aG, 36)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		g = aG
		h = aa
		i = aH
		j = by
		k = bz
		l = 0
		goto a
	}
	r = fk
	goto s
t:
	*(*int64)(unsafe.Add(a, uint32(r))) = 1
	bA = n + 8
	fn = *(*int32)(unsafe.Add(a, uint32(bA)))
	cY = fn + 68
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = cZ + 1
	eG = 4294967295
	*(*int64)(unsafe.Add(a, uint32(r+24))) = eG
	c0 = 16
	*(*int64)(unsafe.Add(a, uint32(r+c0))) = eG
	*(*int32)(unsafe.Add(a, uint32(r+12))) = cZ
	bB = r + 32
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	fp = fo & 192
	*(*uint8)(unsafe.Add(a, uint32(bB))) = uint8(fp)
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	if fq&c0 != 0 {
		goto cf
	}
	bC = aH
cg:
	aI = bA
	aJ = bC + 44
	bD = bC
	bE = bB
	goto u
cf:
	fr = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = fr
	goto cg
v:
	m.StepsLeft = b - 1
	ft = Fn3771(m, aJ, 36)
	a = m.M
	b = m.StepsLeft
	c1 = 1
	fu = m.G1
	if fu == c1 {
		g = aI
		h = aJ
		i = bD
		j = r
		k = bE
		l = c1
		goto a
	}
	e = ft
	goto w
x:
	*(*int64)(unsafe.Add(a, uint32(e))) = 1
	fw = *(*int32)(unsafe.Add(a, uint32(aI)))
	c2 = fw + 68
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = c3 + 1
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4
	eH = 4294967295
	*(*int64)(unsafe.Add(a, uint32(e+24))) = eH
	*(*int64)(unsafe.Add(a, uint32(e+16))) = eH
	*(*int32)(unsafe.Add(a, uint32(e+12))) = c3
	bF = e + 32
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	c5 = fx & 192
	*(*uint8)(unsafe.Add(a, uint32(bF))) = uint8(c5)
	bG = c5
	aK = c4
	bH = bF
	goto y
z:
	bI = 2
	c6 = 8
	ae = 0
	fz = m.G1
	if fz == bI {
		goto ch
	}
	D = 4
	c7 = ae
	c8 = ae
	bJ = ae
ci:
	fI = m.G1
	if fI == 2 {
		goto cj
	}
	aM = ae
ck:
	fP = m.G1
	if fP == 0 {
		goto cl
	}
	bK = c7
	A = c8
	da = ae
	eJ = 0
cm:
	fS = m.G1
	if fS == 0 {
		goto cn
	}
	bN = bJ
co:
	fU = m.G1
	dc = 0
	if base.B2i32(fU == dc)|base.B2i32(aM == dc) != 0 {
		goto cp
	}
cq:
	fW = m.G1
	if fW == 0 {
		goto cr
	}
	aN = bN
cs:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(aM == 1) != 0 {
		goto ct
	}
	bO = D
cu:
	f0 = m.G1
	if f0 == 0 {
		goto cv
	}
	de = bO
	df = aN
cw:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(aM == 2) != 0 {
		goto cx
	}
cy:
	f3 = m.G1
	if f3 == 0 {
		goto cz
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	gd = m.G1
	if gd == 1 {
		g = bG
		h = aK
		i = bH
		j = r
		k = e
		l = 2
		goto a
	}
	o = dg
	goto A
ch:
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC - 16
	fD = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(fD)))
	fE = *(*int32)(unsafe.Add(a, uint32(aL)))
	fF = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	fH = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	D = fE
	c7 = fH
	c8 = fF
	bJ = fG
	goto ci
d:
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = bR
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 4
	f9 = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = bP
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = bQ
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = bK
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 16
	dg = 0
	goto g
cj:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 4
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	aM = fO
	goto ck
cl:
	fQ = m.G0
	c9 = fQ - 16
	m.G0 = c9
	eI = base.I64_extend_i32_u(bI) * base.I64_extend_i32_u(D)
	fR = *(*int32)(unsafe.Add(a, _consts[29]))
	bK = fR
	A = c9
	da = base.I32_wrap_i64(int64(uint64(eI) >> 32))
	eJ = eI
	goto cm
cn:
	if da == 0 {
		goto cA
	}
	bM = bJ
cB:
	m.StepsLeft = b - 1
	fT = Fn2802(m)
	a = m.M
	b = m.StepsLeft
	if fT != 0 {
		de = D
		df = bM
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = c6
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(A))) = bI
	bN = bM
	goto co
cA:
	db = base.I32_wrap_i64(eJ)
	bL = db + c6
	if uint32(db) <= uint32(bL) {
		aN = bL
		goto cs
	}
	bM = bL
	goto cB
cp:
	m.StepsLeft = b - 1
	Fn2803(m, bK, 16783228, A)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		bP = D
		bQ = bN
		bR = 0
		goto d
	}
	goto cq
cr:
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	m.StepsLeft = b - 1
	fY = Fn2944(m, aN)
	a = m.M
	b = m.StepsLeft
	dd = 1
	fZ = m.G1
	if fZ == dd {
		bP = D
		bQ = aN
		bR = dd
		goto d
	}
	bO = fY
	goto cu
cv:
	m.G0 = A + 16
	dg = bO
	goto g
cx:
	m.StepsLeft = b - 1
	Fn2804(m)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		bP = de
		bQ = df
		bR = 2
		goto d
	}
	goto cy
cz:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	*(*int64)(unsafe.Add(a, uint32(o))) = 2
	gf = *(*int32)(unsafe.Add(a, _consts[42]))
	af = gf
	goto C
D:
	dh = gg
	goto E
F:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(f == 3) != 0 {
		goto cC
	}
	bS = af
cD:
	gk = m.G1
	if gk == 0 {
		goto cE
	}
cF:
	ag = bS
	goto G
cC:
	m.StepsLeft = b - 1
	gi = Fn6292(m, 16866284, 7)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == 1 {
		g = o
		h = aK
		i = af
		j = r
		k = e
		l = 3
		goto a
	}
	bS = gi
	goto cD
cE:
	*(*int32)(unsafe.Add(a, _consts[42])) = bS
	goto cF
H:
	di = o + 8
	if ag&1 != 0 {
		goto cG
	}
	m.StepsLeft = b - 1
	gm = Fn6298(m, ag)
	a = m.M
	b = m.StepsLeft
	dj = gm
cH:
	*(*int32)(unsafe.Add(a, uint32(di))) = dj
	gn = *(*int32)(unsafe.Add(a, _consts[43]))
	bT = di
	ah = gn
	goto I
cG:
	dj = ag<<8 | 14
	goto cH
J:
	dk = gp
	goto K
L:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(f == 4) != 0 {
		goto cI
	}
	bU = ah
cJ:
	gt = m.G1
	if gt == 0 {
		goto cK
	}
cL:
	ai = bU
	goto M
cI:
	m.StepsLeft = b - 1
	gr = Fn6292(m, 16780227, 3)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == 1 {
		g = o
		h = bT
		i = ah
		j = r
		k = e
		l = 4
		goto a
	}
	bU = gr
	goto cJ
cK:
	*(*int32)(unsafe.Add(a, _consts[43])) = bU
	goto cL
N:
	if ai&1 != 0 {
		goto cM
	}
	m.StepsLeft = b - 1
	gv = Fn6298(m, ai)
	a = m.M
	b = m.StepsLeft
	bV = gv
cN:
	*(*int32)(unsafe.Add(a, uint32(o+12))) = bV
	*(*int32)(unsafe.Add(a, uint32(d)+320)) = 3
	aP = d + 320
	bW = bV
	goto O
cM:
	bV = ai<<8 | 14
	goto cN
P:
	dl = 1
	m.StepsLeft = b - 1
	gx = Fn3770(m, n, p, q, 16, dl, aP)
	a = m.M
	b = m.StepsLeft
	gy = m.G1
	if gy == dl {
		g = o
		h = aP
		i = bW
		j = r
		k = e
		l = 5
		goto a
	}
	aj = gx
	goto Q
R:
	bX = J + 12
	dm = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(aj+8))) = dm
	*(*int32)(unsafe.Add(a, uint32(bX))) = aj
	*(*int32)(unsafe.Add(a, uint32(dm+4))) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+304)) = 9
	aQ = d + 304
	c = bX
	goto S
T:
	dn = 1
	m.StepsLeft = b - 1
	gB = Fn3770(m, n, p, q, 59, dn, aQ)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == dn {
		g = o
		h = aQ
		i = c
		j = r
		k = e
		l = 6
		goto a
	}
	ak = gB
	goto U
V:
	do = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(ak+8))) = do
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	*(*int32)(unsafe.Add(a, uint32(do+4))) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+288)) = r
	aR = d + 288
	goto W
X:
	dp = 1
	m.StepsLeft = b - 1
	gF = Fn3770(m, n, p, q, 21, dp, aR)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == dp {
		g = o
		h = aR
		i = c
		j = r
		k = e
		l = 7
		goto a
	}
	al = gF
	goto Y
Z:
	dq = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(al+8))) = dq
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	*(*int32)(unsafe.Add(a, uint32(dq+4))) = al
	dr = r + 28
	gI = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = gI + 1
	gJ = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(d)+272)) = gJ
	aS = d + 272
	goto aa
ab:
	ds = 1
	m.StepsLeft = b - 1
	gL = Fn3770(m, n, p, q, 7, ds, aS)
	a = m.M
	b = m.StepsLeft
	gM = m.G1
	if gM == ds {
		g = o
		h = aS
		i = c
		j = r
		k = e
		l = 8
		goto a
	}
	am = gL
	goto ac
ad:
	dt = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(am+8))) = dt
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	*(*int32)(unsafe.Add(a, uint32(dt+4))) = am
	*(*int32)(unsafe.Add(a, uint32(d)+256)) = 3
	aT = d + 256
	goto ae
af:
	du = 1
	m.StepsLeft = b - 1
	gP = Fn3770(m, n, p, q, 16, du, aT)
	a = m.M
	b = m.StepsLeft
	gQ = m.G1
	if gQ == du {
		g = o
		h = aT
		i = c
		j = r
		k = e
		l = 9
		goto a
	}
	L = gP
	goto ag
ah:
	dv = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(L+8))) = dv
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	*(*int32)(unsafe.Add(a, uint32(dv+4))) = L
	goto ai
aj:
	dw = 0
	gT = m.G1
	if gT == 2 {
		goto cO
	}
	aU = 16807980
	E = 6
	dx = dw
cP:
	g1 = m.G1
	if g1 == 2 {
		goto cQ
	}
	aV = dw
cR:
	g8 = m.G1
	if g8 == 0 {
		goto cS
	}
	s = dx
cT:
	ha = m.G1
	if ha == 0 {
		goto cU
	}
	b0 = aU
cV:
	hb = m.G1
	dz = 0
	if base.B2i32(hb == dz)|base.B2i32(aV == dz) != 0 {
		goto cW
	}
cX:
	hd = m.G1
	if hd == 0 {
		goto cY
	}
	aW = b0
h:
	he = m.G1
	if he == 0 {
		goto cZ
	}
	aX = aW
c0:
	hh = m.G1
	if base.B2i32(hh == 0)|base.B2i32(aV == 1) != 0 {
		goto c1
	}
	b1 = aX
c2:
	hk = m.G1
	if hk == 0 {
		goto c3
	}
	aY = b1
	b2 = E
c4:
	hl = m.G1
	if base.B2i32(hl == 0)|base.B2i32(aV == 2) != 0 {
		goto c5
	}
	dB = aY
c6:
	ho = m.G1
	if ho == 0 {
		goto c7
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	hy = m.G1
	if hy == 1 {
		g = o
		h = L
		i = c
		j = r
		k = e
		l = 10
		goto a
	}
	b7 = dC
	goto ak
cO:
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW - 12
	gX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gY = *(*int32)(unsafe.Add(a, uint32(bY)))
	gZ = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	g0 = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	aU = gY
	E = g0
	dx = gZ
	goto cP
e:
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = b5
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + 4
	hu = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b3
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = b4
	*(*int32)(unsafe.Add(a, uint32(b6)+8)) = s
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx + 12
	dC = 0
	goto i
cQ:
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 - 4
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	aV = g7
	goto cR
cS:
	g9 = m.G0
	bZ = g9 - 32
	m.G0 = bZ
	*(*int32)(unsafe.Add(a, uint32(bZ)+12)) = 1610612736
	s = bZ
	goto cT
cU:
	if aU != 0 {
		aW = aU
		goto h
	}
	dy = 16976656
	if E == 0 {
		aW = dy
		goto h
	}
	b0 = dy
	goto cV
cW:
	m.StepsLeft = b - 1
	Fn2369(m, 16886476, 755, 16810795, 16922430)
	a = m.M
	b = m.StepsLeft
	hc = m.G1
	if hc == 1 {
		b3 = b0
		b4 = E
		b5 = 0
		goto e
	}
	goto cX
cY:
	base.Wasm_trap_unreachable()
	for {
	}
cZ:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = aW
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = E
	hf = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = hf
	hg = 0
	*(*uint16)(unsafe.Add(a, uint32(s)+30)) = uint16(hg)
	aX = s + 4
	goto c0
c1:
	m.StepsLeft = b - 1
	hi = Fn5883(m, aX)
	a = m.M
	b = m.StepsLeft
	dA = 1
	hj = m.G1
	if hj == dA {
		b3 = aX
		b4 = E
		b5 = dA
		goto e
	}
	b1 = hi
	goto c2
c3:
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = b1
	aY = s + 4
	b2 = s + 30
	goto c4
c5:
	m.StepsLeft = b - 1
	hm = Fn5867(m, 18654384, aY, b2)
	a = m.M
	b = m.StepsLeft
	hn = m.G1
	if hn == 1 {
		b3 = aY
		b4 = b2
		b5 = 2
		goto e
	}
	dB = hm
	goto c6
c7:
	m.G0 = s + 32
	dC = dB
	goto i
al:
	*(*int32)(unsafe.Add(a, uint32(d)+240)) = b7
	aZ = d + 240
	goto am
an:
	dD = 1
	m.StepsLeft = b - 1
	hB = Fn3770(m, n, p, q, 7, dD, aZ)
	a = m.M
	b = m.StepsLeft
	hC = m.G1
	if hC == dD {
		g = o
		h = aZ
		i = c
		j = r
		k = e
		l = 11
		goto a
	}
	an = hB
	goto ao
ap:
	dE = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(an+8))) = dE
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	*(*int32)(unsafe.Add(a, uint32(dE+4))) = an
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = 9
	a0 = d + 224
	goto aq
ar:
	dF = 1
	m.StepsLeft = b - 1
	hF = Fn3770(m, n, p, q, 59, dF, a0)
	a = m.M
	b = m.StepsLeft
	hG = m.G1
	if hG == dF {
		g = o
		h = a0
		i = c
		j = r
		k = e
		l = 12
		goto a
	}
	ao = hF
	goto as
at:
	dG = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(ao+8))) = dG
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	*(*int32)(unsafe.Add(a, uint32(dG+4))) = ao
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = 15
	a1 = d + 208
	goto au
av:
	dH = 1
	m.StepsLeft = b - 1
	hJ = Fn3770(m, n, p, q, 59, dH, a1)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == dH {
		g = o
		h = a1
		i = c
		j = r
		k = e
		l = 13
		goto a
	}
	N = hJ
	goto aw
ax:
	dI = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(N+8))) = dI
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	*(*int32)(unsafe.Add(a, uint32(dI+4))) = N
	goto ay
az:
	dJ = 0
	dK = 1
	m.StepsLeft = b - 1
	hN = Fn3808(m, n, p, q, 173, 7, dJ, dK, dJ)
	a = m.M
	b = m.StepsLeft
	hO = m.G1
	if hO == dK {
		g = o
		h = N
		i = c
		j = r
		k = e
		l = 14
		goto a
	}
	O = hN
	goto aA
aB:
	dL = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(O+8))) = dL
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	*(*int32)(unsafe.Add(a, uint32(dL+4))) = O
	goto aC
aD:
	dM = 0
	dN = 1
	m.StepsLeft = b - 1
	hR = Fn3808(m, n, p, q, 172, 5, dM, dN, dM)
	a = m.M
	b = m.StepsLeft
	hS = m.G1
	if hS == dN {
		g = o
		h = O
		i = c
		j = r
		k = e
		l = 15
		goto a
	}
	ap = hR
	goto aE
aF:
	dO = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(ap+8))) = dO
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	*(*int32)(unsafe.Add(a, uint32(dO+4))) = ap
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = e
	a2 = d + 192
	goto aG
aH:
	dP = 1
	m.StepsLeft = b - 1
	hV = Fn3770(m, n, p, q, 23, dP, a2)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == dP {
		g = o
		h = a2
		i = c
		j = r
		k = e
		l = 16
		goto a
	}
	P = hV
	goto aI
aJ:
	dQ = 8
	dR = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(P+dQ))) = dR
	dS = 4
	*(*int32)(unsafe.Add(a, uint32(dR+dS))) = P
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	*(*int32)(unsafe.Add(a, uint32(r+dQ))) = P
	dT = e + 28
	hY = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = hY + 1
	*(*int32)(unsafe.Add(a, uint32(P+dS))) = r
	hZ = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = hZ
	a3 = d + 176
	goto aK
aL:
	dU = 1
	m.StepsLeft = b - 1
	h1 = Fn3770(m, n, p, q, 7, dU, a3)
	a = m.M
	b = m.StepsLeft
	h2 = m.G1
	if h2 == dU {
		g = o
		h = a3
		i = c
		j = r
		k = e
		l = 17
		goto a
	}
	Q = h1
	goto aM
aN:
	dV = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(Q+8))) = dV
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	*(*int32)(unsafe.Add(a, uint32(dV+4))) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = 3
	a4 = d + 160
	goto aO
aP:
	dW = 1
	m.StepsLeft = b - 1
	h5 = Fn3770(m, n, p, q, 16, dW, a4)
	a = m.M
	b = m.StepsLeft
	h6 = m.G1
	if h6 == dW {
		g = o
		h = a4
		i = c
		j = Q
		k = e
		l = 18
		goto a
	}
	F = h5
	goto aQ
aR:
	dX = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(F+8))) = dX
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	dY = dX + 4
	*(*int32)(unsafe.Add(a, uint32(dY))) = F
	b8 = dY
	goto aS
aT:
	dZ = 0
	h9 = m.G1
	if h9 == 2 {
		goto c8
	}
	a5 = 16807980
	G = 6
	d0 = dZ
c9:
	ii = m.G1
	if ii == 2 {
		goto da
	}
	a6 = dZ
db:
	ip = m.G1
	if ip == 0 {
		goto dc
	}
	t = d0
dd:
	ir = m.G1
	if ir == 0 {
		goto de
	}
	cb = a5
df:
	is = m.G1
	d2 = 0
	if base.B2i32(is == d2)|base.B2i32(a6 == d2) != 0 {
		goto dg
	}
dh:
	iu = m.G1
	if iu == 0 {
		goto di
	}
	a7 = cb
j:
	iv = m.G1
	if iv == 0 {
		goto dj
	}
	a8 = a7
dk:
	iy = m.G1
	if base.B2i32(iy == 0)|base.B2i32(a6 == 1) != 0 {
		goto dl
	}
	cc = a8
dm:
	iB = m.G1
	if iB == 0 {
		goto dn
	}
	a9 = cc
	cd = G
do:
	iC = m.G1
	if base.B2i32(iC == 0)|base.B2i32(a6 == 2) != 0 {
		goto dp
	}
	d4 = a9
dq:
	iF = m.G1
	if iF == 0 {
		goto dr
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	iP = m.G1
	if iP == 1 {
		g = o
		h = b8
		i = c
		j = F
		k = e
		l = 19
		goto a
	}
	ci = d5
	goto aU
c8:
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic - 12
	id = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(id)))
	ie = *(*int32)(unsafe.Add(a, uint32(b9)))
	ig = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	ih = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	a5 = ie
	G = ih
	d0 = ig
	goto c9
f:
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = cg
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK + 4
	iL = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = ce
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = cf
	*(*int32)(unsafe.Add(a, uint32(ch)+8)) = t
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO + 12
	d5 = 0
	goto k
da:
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il - 4
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	a6 = io
	goto db
dc:
	iq = m.G0
	ca = iq - 32
	m.G0 = ca
	*(*int32)(unsafe.Add(a, uint32(ca)+12)) = 1610612736
	t = ca
	goto dd
de:
	if a5 != 0 {
		a7 = a5
		goto j
	}
	d1 = 16976656
	if G == 0 {
		a7 = d1
		goto j
	}
	cb = d1
	goto df
dg:
	m.StepsLeft = b - 1
	Fn2369(m, 16886476, 755, 16810795, 16922430)
	a = m.M
	b = m.StepsLeft
	it = m.G1
	if it == 1 {
		ce = cb
		cf = G
		cg = 0
		goto f
	}
	goto dh
di:
	base.Wasm_trap_unreachable()
	for {
	}
dj:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = a7
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = G
	iw = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = iw
	ix = 0
	*(*uint16)(unsafe.Add(a, uint32(t)+30)) = uint16(ix)
	a8 = t + 4
	goto dk
dl:
	m.StepsLeft = b - 1
	iz = Fn5883(m, a8)
	a = m.M
	b = m.StepsLeft
	d3 = 1
	iA = m.G1
	if iA == d3 {
		ce = a8
		cf = G
		cg = d3
		goto f
	}
	cc = iz
	goto dm
dn:
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = cc
	a9 = t + 4
	cd = t + 30
	goto do
dp:
	m.StepsLeft = b - 1
	iD = Fn5867(m, 18654384, a9, cd)
	a = m.M
	b = m.StepsLeft
	iE = m.G1
	if iE == 1 {
		ce = a9
		cf = cd
		cg = 2
		goto f
	}
	d4 = iD
	goto dq
dr:
	m.G0 = t + 32
	d5 = d4
	goto k
aV:
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = ci
	ba = d + 144
	goto aW
aX:
	d6 = 1
	m.StepsLeft = b - 1
	iS = Fn3770(m, n, p, q, 7, d6, ba)
	a = m.M
	b = m.StepsLeft
	iT = m.G1
	if iT == d6 {
		g = o
		h = ba
		i = c
		j = F
		k = e
		l = 20
		goto a
	}
	R = iS
	goto aY
aZ:
	d7 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(R+8))) = d7
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	*(*int32)(unsafe.Add(a, uint32(d7+4))) = R
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = 9
	bb = d + 128
	goto a0
a1:
	d8 = 1
	m.StepsLeft = b - 1
	iW = Fn3770(m, n, p, q, 59, d8, bb)
	a = m.M
	b = m.StepsLeft
	iX = m.G1
	if iX == d8 {
		g = o
		h = bb
		i = c
		j = R
		k = e
		l = 21
		goto a
	}
	S = iW
	goto a2
a3:
	d9 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(S+8))) = d9
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	*(*int32)(unsafe.Add(a, uint32(d9+4))) = S
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = 15
	bc = d + 112
	goto a4
a5:
	ea = 1
	m.StepsLeft = b - 1
	i0 = Fn3770(m, n, p, q, 59, ea, bc)
	a = m.M
	b = m.StepsLeft
	i1 = m.G1
	if i1 == ea {
		g = o
		h = bc
		i = c
		j = S
		k = e
		l = 22
		goto a
	}
	T = i0
	goto a6
a7:
	eb = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(T+8))) = eb
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	ec = eb + 4
	*(*int32)(unsafe.Add(a, uint32(ec))) = T
	cj = ec
	goto a8
a9:
	ed = 0
	ee = 1
	m.StepsLeft = b - 1
	i4 = Fn3808(m, n, p, q, 173, 7, ed, ee, ed)
	a = m.M
	b = m.StepsLeft
	i5 = m.G1
	if i5 == ee {
		g = o
		h = cj
		i = c
		j = T
		k = e
		l = 23
		goto a
	}
	U = i4
	goto ba
bb:
	ef = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(U+8))) = ef
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	*(*int32)(unsafe.Add(a, uint32(ef+4))) = U
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = 15
	bd = d + 96
	goto bc
bd:
	eg = 1
	m.StepsLeft = b - 1
	i8 = Fn3770(m, n, p, q, 59, eg, bd)
	a = m.M
	b = m.StepsLeft
	i9 = m.G1
	if i9 == eg {
		g = o
		h = bd
		i = c
		j = U
		k = e
		l = 24
		goto a
	}
	V = i8
	goto be
bf:
	eh = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(V+8))) = eh
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	*(*int32)(unsafe.Add(a, uint32(eh+4))) = V
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = 19
	be = d + 80
	goto bg
bh:
	ei = 1
	m.StepsLeft = b - 1
	jc = Fn3770(m, n, p, q, 59, ei, be)
	a = m.M
	b = m.StepsLeft
	jd = m.G1
	if jd == ei {
		g = o
		h = be
		i = c
		j = V
		k = e
		l = 25
		goto a
	}
	aq = jc
	goto bi
bj:
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(aq+8))) = ck
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	*(*int32)(unsafe.Add(a, uint32(ck+4))) = aq
	jf = *(*int32)(unsafe.Add(a, _consts[46]))
	w = ck
	ar = jf
	goto bk
bl:
	ej = jg
	goto bm
bn:
	jh = m.G1
	if base.B2i32(jh == 0)|base.B2i32(f == 26) != 0 {
		goto ds
	}
	cl = ar
dt:
	jk = m.G1
	if jk == 0 {
		goto du
	}
dv:
	bf = cl
	goto bo
ds:
	m.StepsLeft = b - 1
	ji = Fn6292(m, 16783010, 3)
	a = m.M
	b = m.StepsLeft
	jj = m.G1
	if jj == 1 {
		g = o
		h = w
		i = c
		j = ar
		k = e
		l = 26
		goto a
	}
	cl = ji
	goto dt
du:
	*(*int32)(unsafe.Add(a, _consts[46])) = cl
	goto dv
bp:
	m.StepsLeft = b - 1
	jm = Fn3808(m, n, p, q, bf, 3, 0, 65, o)
	a = m.M
	b = m.StepsLeft
	jn = m.G1
	if jn == 1 {
		g = o
		h = w
		i = c
		j = bf
		k = e
		l = 27
		goto a
	}
	W = jm
	goto bq
br:
	ek = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(W+8))) = ek
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	el = ek + 4
	*(*int32)(unsafe.Add(a, uint32(el))) = W
	cm = el
	goto bs
bt:
	em = 0
	en = 1
	m.StepsLeft = b - 1
	jq = Fn3808(m, n, p, q, 172, 3, em, en, em)
	a = m.M
	b = m.StepsLeft
	jr = m.G1
	if jr == en {
		g = cm
		h = w
		i = c
		j = W
		k = e
		l = 28
		goto a
	}
	H = jq
	goto bu
bv:
	eo = 8
	ep = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(H+eo))) = ep
	eq = 4
	*(*int32)(unsafe.Add(a, uint32(ep+eq))) = H
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(e+eo))) = H
	*(*int32)(unsafe.Add(a, uint32(H+eq))) = e
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = 15
	bg = d - -64
	goto bw
bx:
	er = 1
	m.StepsLeft = b - 1
	ju = Fn3770(m, n, p, q, 61, er, bg)
	a = m.M
	b = m.StepsLeft
	jv = m.G1
	if jv == er {
		g = bg
		h = w
		i = c
		j = H
		k = e
		l = 29
		goto a
	}
	I = ju
	goto by
bz:
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(I+8))) = cn
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	es = cn + 4
	*(*int32)(unsafe.Add(a, uint32(es))) = I
	bh = es
	bi = cn
	goto bA
bB:
	et = jx
	goto bC
bD:
	jy = m.G1
	if base.B2i32(jy == 0)|base.B2i32(f == 30) != 0 {
		goto dw
	}
	X = I
dx:
	jB = m.G1
	if jB == 0 {
		goto dy
	}
	bj = bh
	as = c
	cq = bi
dz:
	jC = m.G1
	if base.B2i32(jC == 0)|base.B2i32(f == 31) != 0 {
		goto dA
	}
	Y = X
dB:
	jF = m.G1
	if jF == 0 {
		goto dC
	}
	bk = bj
	ct = as
	cu = cq
dD:
	jH = m.G1
	if base.B2i32(jH == 0)|base.B2i32(f == 32) != 0 {
		goto dE
	}
	cv = ct
dF:
	jK = m.G1
	if jK == 0 {
		bm = cv
		goto bR
	}
	ex = bk
	cw = cv
	cx = Y
	cy = cu
	goto bE
dw:
	eu = 0
	m.StepsLeft = b - 1
	jz = Fn3767(m, n, p, q, 14, eu, eu)
	a = m.M
	b = m.StepsLeft
	jA = m.G1
	if jA == 1 {
		g = bh
		h = w
		i = c
		j = I
		k = bi
		l = 30
		goto a
	}
	X = jz
	goto dx
dy:
	co = J + 12
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(X+8))) = cp
	*(*int32)(unsafe.Add(a, uint32(co))) = X
	*(*int32)(unsafe.Add(a, uint32(cp+4))) = X
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = K
	bj = d + 48
	as = co
	cq = cp
	goto dz
dA:
	ev = 1
	m.StepsLeft = b - 1
	jD = Fn3770(m, n, p, q, 23, ev, bj)
	a = m.M
	b = m.StepsLeft
	jE = m.G1
	if jE == ev {
		g = bj
		h = w
		i = as
		j = X
		k = cq
		l = 31
		goto a
	}
	Y = jD
	goto dB
dC:
	cr = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(Y+8))) = cr
	*(*int32)(unsafe.Add(a, uint32(as))) = Y
	*(*int32)(unsafe.Add(a, uint32(cr+4))) = Y
	cs = K + 28
	jG = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = jG + 1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 11
	bk = d + 32
	ct = cs
	cu = cr
	goto dD
dE:
	ew = 1
	m.StepsLeft = b - 1
	jI = Fn3770(m, n, p, q, 56, ew, bk)
	a = m.M
	b = m.StepsLeft
	jJ = m.G1
	if jJ == ew {
		g = bk
		h = w
		i = ct
		j = Y
		k = cu
		l = 32
		goto a
	}
	cv = jI
	goto dF
bF:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = K
	bl = d + 16
	goto bG
bH:
	ey = 1
	m.StepsLeft = b - 1
	jN = Fn3770(m, n, p, q, 23, ey, bl)
	a = m.M
	b = m.StepsLeft
	jO = m.G1
	if jO == ey {
		g = bl
		h = w
		i = cw
		j = cx
		k = cy
		l = 33
		goto a
	}
	at = jN
	goto bI
bJ:
	cz = J + 12
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(at+8))) = cA
	*(*int32)(unsafe.Add(a, uint32(cz))) = at
	*(*int32)(unsafe.Add(a, uint32(cA+4))) = at
	cB = K + 28
	jQ = *(*int32)(unsafe.Add(a, uint32(cB)))
	ez = jQ + 1
	*(*int32)(unsafe.Add(a, uint32(cB))) = ez
	*(*int32)(unsafe.Add(a, uint32(d))) = 11
	cC = ez
	Z = cz
	cD = cB
	cE = cA
	goto bK
bL:
	eA = 1
	m.StepsLeft = b - 1
	jS = Fn3770(m, n, p, q, 56, eA, d)
	a = m.M
	b = m.StepsLeft
	jT = m.G1
	if jT == eA {
		g = cC
		h = w
		i = Z
		j = cD
		k = cE
		l = 34
		goto a
	}
	au = jS
	goto bM
bN:
	cF = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(au+8))) = cF
	*(*int32)(unsafe.Add(a, uint32(Z))) = au
	*(*int32)(unsafe.Add(a, uint32(cF+4))) = au
	eB = cF
	goto bO
bP:
	eC = 0
	m.StepsLeft = b - 1
	jW = Fn3767(m, n, p, q, 14, eC, eC)
	a = m.M
	b = m.StepsLeft
	jX = m.G1
	if jX == 1 {
		g = cC
		h = w
		i = Z
		j = au
		k = eB
		l = 35
		goto a
	}
	eD = jW
	goto bQ
bS:
	eE = J + 12
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(bm+8))) = eF
	*(*int32)(unsafe.Add(a, uint32(eE))) = bm
	*(*int32)(unsafe.Add(a, uint32(eF+4))) = bm
	m.G0 = d + 336
	goto bT
}
func Fn4096(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, ma, mb, mc, md, me, ap, mf, mg, mh, mi, mj, mk, ml, mm, mn int32
	var ae, N, c, aq, hf, hg, hh, hi, hj, mo, mp, mq, mr, ms, mt, mu int32
	var q, mv, mw, hk, hl, hm, en, mx, my, eo, ep, hn, ho, mz, eq, hp int32
	var cz, af, r, aJ, d, mA, ag, hq, mB, hr, bk, hs, ht, bl, mC, hu int32
	var bm, hv, hw, bn, mD, er, bo, hx, hy, bp, mE, hz, hA, X, Y, az int32
	var mF, cA, es, mG, hB, hC, hD, hE, et, eu, cB, aX, aY, cC, hF, mH int32
	var hG, hH, hI, bq, mI, mJ, hJ, mK, cD, aZ, mL, hK, hL, hM, mM, mN int32
	var ev, mO, br, mP, hN, ew, mQ, ex, cE, cF, mR, ey, mS, mT, mU, mV int32
	var mW, ez, mX, mY, mZ, bs, hO, hP, m0, m1, m2, m3, m4, m5, m6, hQ int32
	var m7, m8, m9, eA, eB, na, hR, nb, nc, hS, nd, ne, nf, ng, nh, ni int32
	var nj, eC, nk, nl, nm, hT, hU, nn, eD, no, bt, cG, cH, np, nq, nr int32
	var aA, ns, hV, nt, nu, nv, eE, eF, hW, hX, nw, hY, bu, cI, cJ, cK int32
	var nx, eG, ny, nz, eH, nA, nB, cL, cM, hZ, cN, bv, cO, nC, h0, h1 int32
	var a0, bw, eI, bx, a1, eJ, nD, aK, cP, nE, eK, nF, nG, a2, nH, h2 int32
	var eL, nI, eM, cQ, eN, nJ, eO, nK, nL, nM, nN, nO, eP, nP, nQ, nR int32
	var by, h3, h4, nS, nT, nU, nV, nW, nX, nY, h5, nZ, n0, n1, eQ, eR int32
	var n2, h6, n3, n4, h7, n5, n6, n7, n8, n9, oa, ob, eS, oc, od, oe int32
	var h8, of, eT, og, cR, cS, eU, cT, bz, cU, oh, h9, ia, ib, eV, eW int32
	var eX, cV, eY, eZ, oi, ic, a3, bA, e0, bB, O, aL, oj, bC, ok, id int32
	var ol, om, e1, on, cW, oo, ie, e2, op, e3, cX, cY, oq, e4, or, os int32
	var ot, ou, ov, e5, ow, ox, oy, bD, ig, ih, oz, oA, oB, oC, oD, oE int32
	var oF, ii, oG, oH, oI, e6, e7, oJ, ij, oK, oL, ik, oM, oN, oO, oP int32
	var oQ, oR, oS, e8, oT, oU, oV, il, oW, e9, oX, ar, as, cZ, oY, oZ int32
	var o0, fa, c0, aM, o1, im, o2, o3, o4, o5, o6, fb, o7, o8, o9, c1 int32
	var fc, c2, pa, pb, pc, pd, pe, pf, pg, fd, ph, in, pi, pj, c3, pk int32
	var io, pl, pm, ip, iq, pn, po, pp, pq, pr, ps, fe, pt, pu, pv, ir int32
	var pw, Z, px, py, pz, is, pA, c4, pB, it, pC, ff, fg, pD, pE, bE int32
	var pF, pG, pH, ah, pI, pJ, iu, pK, pL, pM, fh, fi, iv, iw, pN, ix int32
	var c5, bF, c6, c7, pO, iy, pP, pQ, fj, pR, pS, bG, a4, bH, bI, bJ int32
	var bK, pT, iz, iA, aa, iB, P, ai, bL, c8, pU, bM, pV, pW, pX, pY int32
	var pZ, p0, ab, p1, p2, p3, p4, p5, p6, p7, p8, p9, qa, qb, fk, iC int32
	var at, fl, Q, iD, fm, aj, C, au, I, qc, qd, qe, qf, qg, qh, qi int32
	var e, qj, iE, iF, fn, D, qk, iG, c9, ql, qm, qn, qo, qp, fo, qq int32
	var qr, qs, bN, iH, iI, qt, qu, qv, qw, qx, qy, qz, bO, qA, qB, iJ int32
	var iK, aN, iL, bP, qC, qD, qE, iM, qF, qG, fp, qH, da, qI, bQ, qJ int32
	var qK, iN, qL, db, qM, iO, qN, dc, qO, qP, qQ, fq, qR, fr, qS, qT int32
	var qU, dd, de, df, qV, qW, qX, qY, qZ, q0, fs, q1, q2, q3, iP, q4 int32
	var aB, q5, q6, ft, q7, q8, iQ, R, bR, ak, q9, ra, rb, dg, rc, dh int32
	var rd, re, rf, rg, rh, di, ri, rj, rk, rl, dj, fu, iR, iS, rm, rn int32
	var ro, rp, rq, rr, rs, iT, rt, ru, rv, fv, fw, rw, iU, rx, ry, iV int32
	var rz, rA, rB, rC, rD, rE, rF, dk, rG, rH, rI, iW, iX, rJ, bS, rK int32
	var iY, iZ, rL, rM, dl, rN, bT, i0, rO, i1, rP, i2, i3, i4, i5, dm int32
	var i6, rQ, rR, dn, rS, do, rT, rU, rV, rW, rX, dp, rY, rZ, r0, r1 int32
	var dq, fx, i7, i8, r2, r3, r4, r5, r6, r7, r8, i9, r9, sa, sb, fy int32
	var fz, sc, ja, sd, se, jb, sf, sg, sh, si, sj, sk, sl, dr, sm, sn int32
	var so, jc, sp, ds, sq, jd, sr, ss, je, S, jf, st, jg, su, jh, ji int32
	var aC, jj, aO, dt, aD, fA, aE, sv, jk, sw, sx, sy, sz, sA, fB, sB int32
	var sC, sD, fC, bU, fD, sE, sF, sG, sH, sI, sJ, sK, fE, sL, sM, du int32
	var sN, jl, jm, sO, sP, dv, sQ, sR, fF, sS, sT, jn, sU, jo, sV, jp int32
	var jq, jr, sW, sX, sY, sZ, s0, s1, fG, s2, s3, s4, js, s5, jt, s6 int32
	var ju, s7, s8, jv, a5, fH, s9, ta, tb, fI, tc, dw, td, te, dx, tf int32
	var jw, tg, th, ti, tj, tk, fJ, tl, tm, tn, T, aP, fK, to, tp, tq int32
	var tr, ts, tt, tu, a6, tv, jx, tw, tx, fL, ty, tz, dy, tA, tB, jy int32
	var tC, jz, tD, tE, dz, tF, tG, tH, jA, tI, fM, bV, dA, tJ, tK, tL int32
	var tM, fN, tN, tO, tP, tQ, tR, bW, bX, bY, tS, tT, tU, tV, tW, tX int32
	var fO, tY, tZ, t0, jB, t1, fP, t2, dB, t3, t4, t5, jC, fQ, jD, jE int32
	var jF, jG, t6, dC, fR, aF, bZ, al, aQ, a7, t7, dD, t8, fS, t9, ua int32
	var ub, uc, ud, fT, ue, uf, ug, dE, fU, fV, uh, ui, uj, uk, ul, um int32
	var un, fW, uo, jH, up, uq, dF, ur, us, jI, ut, jJ, uu, uv, jK, jL int32
	var uw, ux, uy, uz, uA, uB, fX, uC, uD, uE, jM, uF, av, uG, uH, dG int32
	var uI, jN, uJ, uK, uL, uM, uN, jO, uO, uP, b0, jP, uQ, uR, uS, uT int32
	var uU, uV, uW, jQ, uX, uY, fY, uZ, jR, u0, u1, jS, u2, u3, u4, u5 int32
	var u6, u7, u8, jT, u9, va, vb, jU, vc, A, vd, jV, ve, fZ, E, vf int32
	var vg, vh, H, vi, vj, b1, vk, jW, vl, vm, vn, vo, vp, jX, vq, vr int32
	var dH, jY, vs, vt, vu, vv, vw, vx, vy, jZ, vz, vA, f0, vB, j0, f1 int32
	var vC, vD, j1, vE, vF, vG, vH, vI, vJ, vK, j2, vL, vM, vN, j3, vO int32
	var a8, vP, vQ, vR, vS, j4, vT, j5, f2, dI, vU, j6, f3, dJ, f4, f5 int32
	var f6, J, vV, j7, vW, vX, vY, vZ, v0, f7, v1, v2, v3, f8, b2, f9 int32
	var v4, v5, v6, v7, v8, v9, wa, ga, wb, wc, dK, wd, j8, j9, we, wf int32
	var dL, wg, wh, gb, wi, wj, ka, wk, kb, wl, kc, kd, ke, wm, wn, wo int32
	var wp, wq, wr, gc, ws, wt, wu, kf, wv, kg, ww, kh, ki, kj, aG, F int32
	var kk, U, K, wx, gd, kl, wy, wz, wA, km, kn, aw, ge, wB, ko, wC int32
	var wD, b3, wE, kp, wF, wG, wH, gf, wI, b4, wJ, gg, wK, wL, wM, wN int32
	var wO, b5, wP, wQ, wR, wS, wT, dM, gh, gi, gj, gk, wU, wV, wW, wX int32
	var wY, wZ, w0, w1, kq, kr, w2, w3, ks, w4, w5, w6, w7, w8, w9, xa int32
	var b6, xb, xc, xd, kt, xe, gl, xf, dN, xg, gm, xh, xi, xj, xk, xl int32
	var ku, xm, xn, dO, kv, xo, xp, xq, xr, xs, xt, xu, kw, xv, kx, aR int32
	var ky, xw, xx, xy, kz, xz, xA, gn, xB, kA, xC, xD, xE, xF, xG, xH int32
	var xI, kB, xJ, xK, xL, kC, xM, kD, xN, xO, kE, dP, gp, xP, dQ, xQ int32
	var xR, xS, xT, xU, dR, xV, xW, xX, xY, L, kF, kG, b7, xZ, x0, x1 int32
	var x2, x3, x4, x5, a9, x6, x7, kH, kI, dS, gq, x8, kJ, gr, x9, kK int32
	var ya, yb, am, yc, dT, yd, dU, kL, kM, b8, gs, ye, yf, kN, yg, b9 int32
	var yh, yi, yj, dV, dW, yk, yl, ym, kO, aS, ba, bb, bc, yn, yo, yp int32
	var dX, yq, yr, ys, kP, yt, ca, cb, cc, cd, ce, yu, yv, yw, yx, yy int32
	var yz, dY, yA, yB, yC, kQ, yD, bd, yE, yF, dZ, yG, yH, an, yI, kR int32
	var yJ, yK, yL, yM, yN, cf, yO, yP, yQ, yR, yS, cg, ao, aT, gt, kS int32
	var yT, yU, yV, yW, yX, yY, yZ, be, y0, kT, y1, y2, kU, d0, y3, kV int32
	var kW, gu, y4, kX, gv, y5, y6, kY, y7, bf, kZ, y8, y9, bg, za, k0 int32
	var zb, zc, zd, ze, d1, zf, zg, zh, k1, k2, zi, k3, zj, zk, zl, zm int32
	var zn, ch, ci, cj, ck, zo, zp, zq, zr, zs, zt, cl, zu, zv, zw, zx int32
	var zy, k4, zz, zA, k5, d2, zB, zC, zD, d3, zE, k6, zF, gw, d4, zG int32
	var k7, zH, zI, zJ, zK, zL, gx, zM, zN, zO, V, aU, gy, zP, zQ, zR int32
	var zS, zT, zU, zV, bh, zW, k8, zX, zY, gz, zZ, z0, d5, z1, z2, k9 int32
	var z3, la, z4, z5, d6, z6, z7, z8, lb, z9, gA, cm, d7, Aa, Ab, Ac int32
	var Ad, gB, Ae, Af, Ag, Ah, Ai, cn, co, cp, Aj, Ak, Al, Am, An, Ao int32
	var gC, Ap, Aq, Ar, lc, As, gD, At, gE, d8, d9, Au, Av, cq, cr, bi int32
	var Aw, Ax, Ay, gF, gG, ld, le, Az, AA, lf, lg, lh, li, lj, gH, lk int32
	var AB, gI, AC, AD, AE, AF, aV, AG, f, g, h, i, j, k, l, n int32
	var o, p, AH, AI, AJ, AK, AL, AM, ac, AN, AO, AP, ll, AQ, W, AR int32
	var AS, gJ, lm, AT, ln, cs, ct, AU, lo, AV, lp, AW, AX, AY, AZ, A0 int32
	var lq, A1, A2, cu, lr, A3, A4, A5, A6, A7, A8, A9, ls, Ba, Bb, gK int32
	var Bc, lt, Bd, Be, lu, Bf, Bg, Bh, Bi, Bj, Bk, Bl, lv, Bm, Bn, Bo int32
	var lw, Bp, cv, Bq, Br, Bs, Bt, lx, ea, ly, Bu, lz, lA, Bv, Bw, lB int32
	var gL, aW, bj, Bx, By, Bz, eb, BA, lC, gM, BB, gN, BC, BD, BE, BF int32
	var BG, gO, BH, BI, BJ, cw, lD, lE, BK, BL, BM, BN, BO, BP, BQ, lF int32
	var BR, BS, BT, gP, gQ, BU, lG, BV, BW, lH, BX, BY, BZ, B0, B1, B2 int32
	var B3, gR, B4, B5, B6, lI, B7, gS, B8, ad, ax, aH, aI, B9, gT, lJ int32
	var lK, Ca, Cb, lL, ec, gU, gV, Cc, gW, lM, Cd, Ce, gX, Cf, gY, gZ int32
	var g0, ed, Cg, lN, cx, ee, lO, lP, Ch, g1, lQ, Ci, Cj, Ck, g2, g3 int32
	var lR, lS, Cl, lT, ef, eg, eh, ei, Cm, lU, Cn, Co, g4, Cp, Cq, Cr int32
	var lV, g5, g6, ej, ek, el, g7, g8, Cs, lW, em, g9, Ct, lX, Cu, ha int32
	var Cv, Cw, Cx, Cy, Cz, hb, CA, CB, CC, cy, lY, lZ, CD, CE, CF, CG int32
	var CH, CI, CJ, l4, CK, CL, CM, hc, hd, CN, l5, CO, CP, l6, CQ, CR int32
	var CS, CT, CU, CV, CW, he, CX, CY, CZ, l7, C0, l8, C1, C2, l9, G int32
	var C3, s, t, u, v, w, x, y, z, C4, C5, C6, C7, C8, C9, ay int32
	var Da, Db, Dc int32
	_, _, _ = zj, zm, AD
	B = 0
	ma = m.G1
	if ma == 2 {
		goto af
	}
	ae = l0
	N = l1
	c = l2
	aq = l3
	hf = B
	hg = B
	hh = B
	hi = B
	hj = B
ag:
	mo = m.G1
	if mo == 2 {
		goto ah
	}
	q = B
ai:
	mv = m.G1
	if mv == 0 {
		goto aj
	}
	hp = B
	cz = hf
	af = hg
	r = hh
	aJ = hi
	d = hj
ak:
	mA = m.G1
	if mA == 0 {
		goto al
	}
	bq = cz
am:
	mI = m.G1
	if mI == 0 {
		goto an
	}
	cD = bq
	aZ = aJ
ao:
	mL = m.G1
	hK = 0
	if base.B2i32(mL == hK)|base.B2i32(q == hK) != 0 {
		goto ap
	}
	ev = af
aq:
	mO = m.G1
	if mO != 0 {
		goto ar
	}
	br = base.B2i32(ev == 0)
as:
	mP = m.G1
	if mP == 0 {
		goto at
	}
	ex = ae
	cE = N
	cF = cD
au:
	mR = m.G1
	if base.B2i32(mR == 0)|base.B2i32(q == 1) != 0 {
		goto av
	}
	eD = ex
aw:
	no = m.G1
	if no == 0 {
		goto ax
	}
	bt = eD
	cG = cE
	cH = cF
ay:
	np = m.G1
	if base.B2i32(np == 0)|base.B2i32(q == 2) != 0 {
		goto az
	}
	aA = cG
aA:
	ns = m.G1
	if ns == 0 {
		goto aB
	}
	bu = cH
	cI = br
	cJ = r
	cK = aZ
aC:
	nx = m.G1
	if base.B2i32(nx == 0)|base.B2i32(q == 3) != 0 {
		goto aD
	}
	eH = bt
aE:
	nA = m.G1
	if nA == 0 {
		goto aF
	}
	cL = eH
	cM = aA
	hZ = bu
	cN = cI
	bv = cJ
	cO = cK
aG:
	nC = m.G1
	if nC == 0 {
		goto aH
	}
	a0 = cL
	bw = cM
	eI = hZ
	bx = cN
	a1 = bv
	eJ = cO
u:
	nD = m.G1
	if nD == 0 {
		goto aI
	}
	aK = eI
	cP = eJ
aJ:
	nE = m.G1
	if base.B2i32(nE == 0)|base.B2i32(q == 4) != 0 {
		goto aK
	}
	a2 = bx
aL:
	nH = m.G1
	if nH == 0 {
		goto aM
	}
	eM = a0
	cQ = bw
	eN = cP
aN:
	nJ = m.G1
	if base.B2i32(nJ == 0)|base.B2i32(q == 5) != 0 {
		goto aO
	}
	eT = eM
aP:
	og = m.G1
	if og == 0 {
		goto aQ
	}
	cR = eT
	cS = cQ
	eU = aK
	cT = a2
	bz = a1
	cU = eN
aR:
	oh = m.G1
	if oh == 0 {
		goto aS
	}
	eV = cR
	eW = cS
	eX = eU
	cV = cT
	eY = bz
	eZ = cU
aT:
	oi = m.G1
	if oi == 0 {
		goto aU
	}
	a3 = eV
	bA = eW
	e0 = eX
	bB = cV
	O = eY
	aL = eZ
v:
	oj = m.G1
	if oj != 0 {
		goto aV
	}
	bC = d + 8
aW:
	ok = m.G1
	if base.B2i32(ok == 0)|base.B2i32(q == 6) != 0 {
		goto aX
	}
	e1 = bB
aY:
	on = m.G1
	if on != 0 {
		goto aZ
	}
	cW = base.B2i32(e1 == 0)
a0:
	oo = m.G1
	if oo == 0 {
		goto a1
	}
	e3 = a3
	cX = bA
	cY = bC
a2:
	oq = m.G1
	if base.B2i32(oq == 0)|base.B2i32(q == 7) != 0 {
		goto a3
	}
	e9 = e3
a4:
	oX = m.G1
	if oX == 0 {
		goto a5
	}
	ar = e9
	as = cX
	cZ = cY
a6:
	oY = m.G1
	if oY == 0 {
		goto a7
	}
	c0 = cW
	aM = aL
a8:
	o1 = m.G1
	if base.B2i32(o1 == 0)|base.B2i32(q == 8) != 0 {
		goto a9
	}
	Z = c0
ba:
	px = m.G1
	if base.B2i32(px == 0)|base.B2i32(q == 9) != 0 {
		goto bb
	}
	is = cZ
bc:
	pA = m.G1
	if pA != 0 {
		goto bd
	}
	c4 = base.B2i32(Z == 0)
be:
	pB = m.G1
	if pB == 0 {
		goto bf
	}
	fg = c4
bg:
	pD = m.G1
	if base.B2i32(pD == 0)|base.B2i32(q == 10) != 0 {
		goto bh
	}
bi:
	bE = fg
q:
	pF = m.G1
	if base.B2i32(pF == 0)|base.B2i32(q == 11) != 0 {
		goto bj
	}
	ah = Z
bk:
	pI = m.G1
	if pI == 0 {
		goto bl
	}
	c5 = as
	bF = bE
	c6 = O
	c7 = aM
bm:
	pO = m.G1
	if base.B2i32(pO == 0)|base.B2i32(q == 12) != 0 {
		goto bn
	}
	fj = ar
bo:
	pR = m.G1
	if pR == 0 {
		goto bp
	}
	bG = fj
	a4 = c5
	bH = bF
	bI = ah
	bJ = c6
	bK = c7
k:
	pT = m.G1
	if pT != 0 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a4
	iz = 0
	iA = 17899016
br:
	aa = bG
	iB = bH
	P = iz
	ai = bJ
	bL = bK
	c8 = iA
bs:
	pU = m.G1
	if pU != 0 {
		goto bt
	}
	bM = d + 12
bu:
	pV = m.G1
	if base.B2i32(pV == 0)|base.B2i32(q == 13) != 0 {
		goto bv
	}
	W = c8
bw:
	AR = m.G1
	if AR == 0 {
		goto bx
	}
	cs = bM
	ct = bL
by:
	AU = m.G1
	if ai != 0 {
		goto bz
	}
	lo = 1
bA:
	if lo != 0 {
		goto bB
	}
	ea = cs
	ly = ai
bC:
	Bu = m.G1
	if Bu == 0 {
		goto bD
	}
	gL = ea
	aW = ly
	bj = ct
bE:
	Bx = m.G1
	if base.B2i32(Bx == 0)|base.B2i32(q == 16) != 0 {
		goto bF
	}
	eb = gL
bG:
	BA = m.G1
	if BA == 0 {
		goto bH
	}
	gM = eb
bI:
	BB = m.G1
	if base.B2i32(BB == 0)|base.B2i32(q == 17) != 0 {
		goto bJ
	}
	gS = aa
bK:
	B8 = m.G1
	if B8 == 0 {
		goto bL
	}
	ad = gS
	ax = gM
	aH = aW
	aI = bj
l:
	B9 = m.G1
	if B9 == 0 {
		goto bM
	}
	ec = W
	gU = c
	gV = P
bN:
	Cc = m.G1
	if base.B2i32(Cc == 0)|base.B2i32(q == 18) != 0 {
		goto bO
	}
	gX = ax
bP:
	Cf = m.G1
	if Cf == 0 {
		G = gX
		goto c
	}
	gY = ec
	gZ = gU
	g0 = gX
	ed = gV
bQ:
	Cg = m.G1
	if ed != 0 {
		goto bR
	}
	lN = 1
bS:
	if lN == 0 {
		g5 = ad
		g6 = gY
		ej = gZ
		ek = g0
		el = ed
		g7 = aH
		g8 = aI
		goto w
	}
	cx = gY
	ee = gZ
	lO = g0
	lP = ed
bT:
	Ch = m.G1
	if Ch == 0 {
		goto bU
	}
	ef = lO
	eg = lP
	eh = aH
	ei = aI
bV:
	Cm = m.G1
	if base.B2i32(Cm == 0)|base.B2i32(q == 19) != 0 {
		goto bW
	}
	g4 = ad
bX:
	Cp = m.G1
	if Cp == 0 {
		goto bY
	}
	g5 = g4
	g6 = cx
	ej = ee
	ek = ef
	el = eg
	g7 = eh
	g8 = ei
w:
	Cs = m.G1
	if Cs == 0 {
		goto bZ
	}
	em = g5
	g9 = g6
b0:
	Ct = m.G1
	if em != 0 {
		goto b1
	}
	lX = 1
b2:
	if lX != 0 {
		goto b3
	}
b4:
	C2 = m.G1
	if C2 != 0 {
		goto b5
	}
	l9 = el
b6:
	G = l9
c:
	C3 = m.G1
	if C3 == 0 {
		goto b7
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	mb = m.G2
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(mb))) = md - 36
	me = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(me)))
	mf = *(*int32)(unsafe.Add(a, uint32(ap)))
	mg = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	mh = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	mi = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	mj = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	mk = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	ml = *(*int32)(unsafe.Add(a, uint32(ap)+24))
	mm = *(*int32)(unsafe.Add(a, uint32(ap)+28))
	mn = *(*int32)(unsafe.Add(a, uint32(ap)+32))
	ae = mf
	N = mg
	c = mh
	aq = mi
	hf = mj
	hg = mk
	hh = ml
	hi = mn
	hj = mm
	goto ag
b:
	C4 = m.G2
	C5 = *(*int32)(unsafe.Add(a, uint32(C4)))
	*(*int32)(unsafe.Add(a, uint32(C5))) = z
	C6 = m.G2
	C7 = m.G2
	C8 = *(*int32)(unsafe.Add(a, uint32(C7)))
	*(*int32)(unsafe.Add(a, uint32(C6))) = C8 + 4
	C9 = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(C9)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = s
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(ay)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(ay)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(ay)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(ay)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(ay)+32)) = y
	Da = m.G2
	Db = m.G2
	Dc = *(*int32)(unsafe.Add(a, uint32(Db)))
	*(*int32)(unsafe.Add(a, uint32(Da))) = Dc + 36
	m.StepsLeft = b
	return 0
ah:
	mp = m.G2
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mp))) = mr - 4
	ms = m.G2
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	q = mu
	goto ai
aj:
	mw = m.G0
	hk = 16
	hl = mw - hk
	m.G0 = hl
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	hm = *(*int32)(unsafe.Add(a, uint32(N+12)))
	en = N + hk
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(N)+1)))
	if mx&32 != 0 {
		goto b8
	}
	eo = en
b9:
	ep = hm
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ep == 0 {
		goto cb
	}
	hn = ep - 1
	ho = hn + eo
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(ho))))
	if mz != 46 {
		ep = hn
		goto ca
	}
	eq = ho
cc:
	hp = base.B2i32(eq == 0)
	cz = hm
	af = eo
	r = eq
	aJ = en
	d = hl
	goto ak
b8:
	my = *(*int32)(unsafe.Add(a, uint32(en)))
	eo = my
	goto b9
cb:
	eq = 0
	goto cc
al:
	if hp != 0 {
		a0 = ae
		bw = N
		eI = cz
		bx = af
		a1 = r
		eJ = aJ
		goto u
	}
	ag = cz + af - r
	hq = 0
	if r&3 == hq {
		goto x
	}
	if ag == 0 {
		goto x
	}
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if mB == 47 {
		goto cd
	}
	hr = 1
	bk = ag - hr
	hs = 0
	ht = base.B2i32(bk != hs)
	bl = r + hr
	if bl&3 == hs {
		X = bl
		Y = bk
		az = ht
		goto d
	}
	if bk == 0 {
		X = bl
		Y = bk
		az = ht
		goto d
	}
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if mC == 47 {
		aX = bl
		aY = bk
		goto f
	}
	hu = 2
	bm = ag - hu
	hv = 0
	hw = base.B2i32(bm != hv)
	bn = r + hu
	if bn&3 == hv {
		X = bn
		Y = bm
		az = hw
		goto d
	}
	if bm == 0 {
		X = bn
		Y = bm
		az = hw
		goto d
	}
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if mD == 47 {
		aX = bn
		aY = bm
		goto f
	}
	er = 3
	bo = ag - er
	hx = 0
	hy = base.B2i32(bo != hx)
	bp = r + er
	if bp&er == hx {
		X = bp
		Y = bo
		az = hy
		goto d
	}
	if bo == 0 {
		X = bp
		Y = bo
		az = hy
		goto d
	}
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if mE == 47 {
		aX = bp
		aY = bo
		goto f
	}
	hz = 4
	hA = ag - hz
	X = r + hz
	Y = hA
	az = base.B2i32(hA != 0)
d:
	if az == 0 {
		goto y
	}
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if mF == 47 {
		eu = X
		cB = Y
		goto z
	}
	if uint32(Y) < 4 {
		eu = X
		cB = Y
		goto z
	}
	cA = X
	es = Y
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mG = *(*int32)(unsafe.Add(a, uint32(cA)))
	hB = mG ^ 791621423
	hC = -2139062144
	if (16843008-hB|hB)&hC != hC {
		aX = cA
		aY = es
		goto f
	}
	hD = 4
	hE = cA + hD
	et = es - hD
	if 3 < uint32(et) {
		cA = hE
		es = et
		goto ce
	}
	eu = hE
	cB = et
z:
	if cB == 0 {
		goto y
	}
	aX = eu
	aY = cB
f:
	cC = aX
	hF = aY
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mH = int32(*(*uint8)(unsafe.Add(a, uint32(cC))))
	if 47 == mH {
		goto cg
	}
	hG = 1
	hH = hF - hG
	if hH != 0 {
		cC = cC + hG
		hF = hH
		goto cf
	}
y:
	hI = 0
ch:
	if hI != 0 {
		a0 = ae
		bw = N
		eI = ag
		bx = af
		a1 = r
		eJ = aJ
		goto u
	}
	bq = ag - 2
	goto am
x:
	X = r
	Y = ag
	az = base.B2i32(ag != hq)
	goto d
cd:
	aX = r
	aY = ag
	goto f
cg:
	hI = cC
	goto ch
an:
	switch bq {
	case 0:
		cL = ae
		cM = N
		hZ = bq
		cN = af
		bv = r
		cO = aJ
		goto aG
	case 1:
	default:
		bG = ae
		a4 = N
		bH = bq
		bI = af
		bJ = r
		bK = aJ
		goto k
	}
	mJ = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	hJ = r + 2
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(hJ))))
	if mJ^29230|(mK^98) != 0 {
		cR = ae
		cS = N
		eU = hJ
		cT = af
		bz = r
		cU = aJ
		goto aR
	}
	cD = 0
	aZ = d + 8
	goto ao
ap:
	hL = 1
	hM = 0
	m.StepsLeft = b - 1
	mM = m.T0[aq].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, ae, af, r, hL, hM, aZ)
	a = m.M
	b = m.StepsLeft
	mN = m.G1
	if mN == hL {
		s = ae
		t = N
		u = c
		v = cD
		w = af
		x = r
		y = aZ
		z = hM
		goto b
	}
	ev = mM
	goto aq
ar:
	br = ev
	goto as
at:
	if br != 0 {
		bt = ae
		cG = N
		cH = cD
		goto ay
	}
	hN = 114
	ew = *(*int32)(unsafe.Add(a, uint32(d)+8))
	mQ = base.B2i32(ew == 0)
	if ew == 0 {
		G = hN
		goto c
	}
	ex = mQ
	cE = ew
	cF = hN
	goto au
av:
	ey = 0
	mS = m.G1
	if mS == 2 {
		goto ci
	}
	bs = cE
	hO = ey
	hP = ey
cj:
	m0 = m.G1
	if m0 == 2 {
		goto ck
	}
	hQ = ey
cl:
	m7 = m.G1
	if m7 == 0 {
		goto cm
	}
	eA = hO
	eB = hP
cn:
	na = m.G1
	hR = 0
	if base.B2i32(na == hR)|base.B2i32(hQ == hR) != 0 {
		goto co
	}
	hS = bs
cp:
	nd = m.G1
	if nd == 0 {
		goto cq
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	hU = 1
	nn = m.G1
	if nn == hU {
		s = ex
		t = cE
		u = c
		v = cF
		w = br
		x = r
		y = aZ
		z = hU
		goto b
	}
	eD = hT
	goto aw
ci:
	mT = m.G2
	mU = m.G2
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = mV - 12
	mW = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(mW)))
	mX = *(*int32)(unsafe.Add(a, uint32(ez)))
	mY = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	mZ = *(*int32)(unsafe.Add(a, uint32(ez)+8))
	bs = mX
	hO = mZ
	hP = mY
	goto cj
cr:
	ne = m.G2
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	*(*int32)(unsafe.Add(a, uint32(nf))) = 0
	ng = m.G2
	nh = m.G2
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	*(*int32)(unsafe.Add(a, uint32(ng))) = ni + 4
	nj = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = bs
	*(*int32)(unsafe.Add(a, uint32(eC)+4)) = eB
	*(*int32)(unsafe.Add(a, uint32(eC)+8)) = eA
	nk = m.G2
	nl = m.G2
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	*(*int32)(unsafe.Add(a, uint32(nk))) = nm + 12
	hT = 0
	goto A
ck:
	m1 = m.G2
	m2 = m.G2
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	*(*int32)(unsafe.Add(a, uint32(m1))) = m3 - 4
	m4 = m.G2
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	hQ = m6
	goto cl
cm:
	m.StepsLeft = b - 1
	m8 = Fn8202(m, bs)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	m9 = Fn1967(m)
	a = m.M
	b = m.StepsLeft
	eA = m8
	eB = m9
	goto cn
co:
	m.StepsLeft = b - 1
	nb = Fn5921(m, bs, eA, eB)
	a = m.M
	b = m.StepsLeft
	nc = m.G1
	if nc == 1 {
		goto cr
	}
	hS = nb
	goto cp
cq:
	hT = hS
	goto A
ax:
	*(*int32)(unsafe.Add(a, uint32(c))) = eD
	G = cF
	goto c
az:
	m.StepsLeft = b - 1
	nq = Fn2672(m, cG)
	a = m.M
	b = m.StepsLeft
	nr = m.G1
	if nr == 1 {
		s = bt
		t = cG
		u = c
		v = cH
		w = br
		x = r
		y = aZ
		z = 2
		goto b
	}
	aA = nq
	goto aA
aB:
	if aA == 0 {
		G = cH
		goto c
	}
	hV = aA + 16
	nt = *(*int32)(unsafe.Add(a, uint32(aA+12)))
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+1)))
	if nu&32 != 0 {
		goto cs
	}
	eE = hV
ct:
	eF = nt
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eF == 0 {
		goto cv
	}
	hW = eF - 1
	hX = hW + eE
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(hX))))
	if nw != 46 {
		eF = hW
		goto cu
	}
	hY = hX
cw:
	bu = 114
	cI = eE
	cJ = d + 8
	cK = hY
	goto aC
cs:
	nv = *(*int32)(unsafe.Add(a, uint32(hV)))
	eE = nv
	goto ct
cv:
	hY = 0
	goto cw
aD:
	eG = 1
	m.StepsLeft = b - 1
	ny = m.T0[aq].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, bt, cI, cK, eG, eG, cJ)
	a = m.M
	b = m.StepsLeft
	nz = m.G1
	if nz == eG {
		s = bt
		t = aA
		u = c
		v = bu
		w = cI
		x = cJ
		y = cK
		z = 3
		goto b
	}
	eH = ny
	goto aE
aF:
	if eH != 0 {
		goto cx
	}
cy:
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	G = bu
	goto c
cx:
	nB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if nB == 0 {
		G = bu
		goto c
	}
	goto cy
aH:
	h0 = int32(*(*uint16)(unsafe.Add(a, uint32(bv))))
	h1 = base.B2i32(h0 != 28462)
	if h0 != 28462 {
		bG = cL
		a4 = cM
		bH = h1
		bI = cN
		bJ = bv
		bK = cO
		goto k
	}
	a3 = cL
	bA = cM
	e0 = h1
	bB = cN
	O = bv
	aL = cO
	goto v
aI:
	aK = 114
	cP = d + 8
	goto aJ
aK:
	eK = 0
	m.StepsLeft = b - 1
	nF = m.T0[aq].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, a0, bx, eK, eK, eK, cP)
	a = m.M
	b = m.StepsLeft
	nG = m.G1
	if nG == 1 {
		s = a0
		t = bw
		u = c
		v = aK
		w = bx
		x = a1
		y = cP
		z = 4
		goto b
	}
	a2 = nF
	goto aL
aM:
	h2 = base.B2i32(a2 != 114)
	if a2 != 114 {
		eV = a0
		eW = bw
		eX = aK
		cV = a2
		eY = a1
		eZ = h2
		goto aT
	}
	eL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	nI = base.B2i32(eL == 0)
	if eL == 0 {
		G = aK
		goto c
	}
	eM = nI
	cQ = eL
	eN = h2
	goto aN
aO:
	eO = 0
	nK = m.G1
	if nK == 2 {
		goto cz
	}
	by = cQ
	h3 = eO
	h4 = eO
cA:
	nS = m.G1
	if nS == 2 {
		goto cB
	}
	h5 = eO
cC:
	nZ = m.G1
	if nZ == 0 {
		goto cD
	}
	eQ = h3
	eR = h4
cE:
	n2 = m.G1
	h6 = 0
	if base.B2i32(n2 == h6)|base.B2i32(h5 == h6) != 0 {
		goto cF
	}
	h7 = by
cG:
	n5 = m.G1
	if n5 == 0 {
		goto cH
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	of = m.G1
	if of == 1 {
		s = eM
		t = cQ
		u = c
		v = aK
		w = a2
		x = a1
		y = eN
		z = 5
		goto b
	}
	eT = h8
	goto aP
cz:
	nL = m.G2
	nM = m.G2
	nN = *(*int32)(unsafe.Add(a, uint32(nM)))
	*(*int32)(unsafe.Add(a, uint32(nL))) = nN - 12
	nO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(nO)))
	nP = *(*int32)(unsafe.Add(a, uint32(eP)))
	nQ = *(*int32)(unsafe.Add(a, uint32(eP)+4))
	nR = *(*int32)(unsafe.Add(a, uint32(eP)+8))
	by = nP
	h3 = nR
	h4 = nQ
	goto cA
cI:
	n6 = m.G2
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	*(*int32)(unsafe.Add(a, uint32(n7))) = 0
	n8 = m.G2
	n9 = m.G2
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	*(*int32)(unsafe.Add(a, uint32(n8))) = oa + 4
	ob = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(ob)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = by
	*(*int32)(unsafe.Add(a, uint32(eS)+4)) = eR
	*(*int32)(unsafe.Add(a, uint32(eS)+8)) = eQ
	oc = m.G2
	od = m.G2
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	*(*int32)(unsafe.Add(a, uint32(oc))) = oe + 12
	h8 = 0
	goto B
cB:
	nT = m.G2
	nU = m.G2
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	*(*int32)(unsafe.Add(a, uint32(nT))) = nV - 4
	nW = m.G2
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	nY = *(*int32)(unsafe.Add(a, uint32(nX)))
	h5 = nY
	goto cC
cD:
	m.StepsLeft = b - 1
	n0 = Fn8202(m, by)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	n1 = Fn1967(m)
	a = m.M
	b = m.StepsLeft
	eQ = n0
	eR = n1
	goto cE
cF:
	m.StepsLeft = b - 1
	n3 = Fn5921(m, by, eQ, eR)
	a = m.M
	b = m.StepsLeft
	n4 = m.G1
	if n4 == 1 {
		goto cI
	}
	h7 = n3
	goto cG
cH:
	h8 = h7
	goto B
aQ:
	*(*int32)(unsafe.Add(a, uint32(c))) = eT
	G = aK
	goto c
aS:
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(eU))))
	ia = int32(*(*uint16)(unsafe.Add(a, uint32(bz))))
	ib = base.B2i32(h9^111|(ia^29486) == 0)
	if h9^111|(ia^29486) == 0 {
		a3 = cR
		bA = cS
		e0 = ib
		bB = cT
		O = bz
		aL = cU
		goto v
	}
	bG = cR
	a4 = cS
	bH = ib
	bI = cT
	bJ = bz
	bK = cU
	goto k
aU:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = eW
	if cV == 115 {
		goto cJ
	}
	ic = 17899016
cK:
	aa = eV
	iB = eX
	P = cV
	ai = eY
	bL = eZ
	c8 = ic
	goto bs
cJ:
	ic = 17899008
	goto cK
aV:
	bC = e0
	goto aW
aX:
	id = 0
	m.StepsLeft = b - 1
	ol = m.T0[aq].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, a3, bB, O, id, id, bC)
	a = m.M
	b = m.StepsLeft
	om = m.G1
	if om == 1 {
		s = a3
		t = bA
		u = c
		v = bC
		w = bB
		x = O
		y = aL
		z = 6
		goto b
	}
	e1 = ol
	goto aY
aZ:
	cW = e1
	goto a0
a1:
	if cW != 0 {
		ar = a3
		as = bA
		cZ = bC
		goto a6
	}
	ie = 115
	e2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	op = base.B2i32(e2 == 0)
	if e2 == 0 {
		G = ie
		goto c
	}
	e3 = op
	cX = e2
	cY = ie
	goto a2
a3:
	e4 = 0
	or = m.G1
	if or == 2 {
		goto cL
	}
	bD = cX
	ig = e4
	ih = e4
cM:
	oz = m.G1
	if oz == 2 {
		goto cN
	}
	ii = e4
cO:
	oG = m.G1
	if oG == 0 {
		goto cP
	}
	e6 = ig
	e7 = ih
cQ:
	oJ = m.G1
	ij = 0
	if base.B2i32(oJ == ij)|base.B2i32(ii == ij) != 0 {
		goto cR
	}
	ik = bD
cS:
	oM = m.G1
	if oM == 0 {
		goto cT
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	oW = m.G1
	if oW == 1 {
		s = e3
		t = cX
		u = c
		v = cY
		w = cW
		x = O
		y = aL
		z = 7
		goto b
	}
	e9 = il
	goto a4
cL:
	os = m.G2
	ot = m.G2
	ou = *(*int32)(unsafe.Add(a, uint32(ot)))
	*(*int32)(unsafe.Add(a, uint32(os))) = ou - 12
	ov = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(ov)))
	ow = *(*int32)(unsafe.Add(a, uint32(e5)))
	ox = *(*int32)(unsafe.Add(a, uint32(e5)+4))
	oy = *(*int32)(unsafe.Add(a, uint32(e5)+8))
	bD = ow
	ig = oy
	ih = ox
	goto cM
cU:
	oN = m.G2
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	*(*int32)(unsafe.Add(a, uint32(oO))) = 0
	oP = m.G2
	oQ = m.G2
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)))
	*(*int32)(unsafe.Add(a, uint32(oP))) = oR + 4
	oS = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(oS)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = bD
	*(*int32)(unsafe.Add(a, uint32(e8)+4)) = e7
	*(*int32)(unsafe.Add(a, uint32(e8)+8)) = e6
	oT = m.G2
	oU = m.G2
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	*(*int32)(unsafe.Add(a, uint32(oT))) = oV + 12
	il = 0
	goto C
cN:
	oA = m.G2
	oB = m.G2
	oC = *(*int32)(unsafe.Add(a, uint32(oB)))
	*(*int32)(unsafe.Add(a, uint32(oA))) = oC - 4
	oD = m.G2
	oE = *(*int32)(unsafe.Add(a, uint32(oD)))
	oF = *(*int32)(unsafe.Add(a, uint32(oE)))
	ii = oF
	goto cO
cP:
	m.StepsLeft = b - 1
	oH = Fn8202(m, bD)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	oI = Fn1967(m)
	a = m.M
	b = m.StepsLeft
	e6 = oH
	e7 = oI
	goto cQ
cR:
	m.StepsLeft = b - 1
	oK = Fn5921(m, bD, e6, e7)
	a = m.M
	b = m.StepsLeft
	oL = m.G1
	if oL == 1 {
		goto cU
	}
	ik = oK
	goto cS
cT:
	il = ik
	goto C
a5:
	*(*int32)(unsafe.Add(a, uint32(c))) = e9
	G = cY
	goto c
a7:
	oZ = int32(*(*uint8)(unsafe.Add(a, uint32(as)+1)))
	if oZ&32 != 0 {
		goto cV
	}
	fa = aL
cW:
	c0 = O - fa
	aM = fa
	goto a8
cV:
	o0 = *(*int32)(unsafe.Add(a, uint32(aL)))
	fa = o0
	goto cW
a9:
	im = 0
	o2 = m.G1
	if o2 == 2 {
		goto cX
	}
	c1 = as
	fc = im
	c2 = c0
cY:
	pa = m.G1
	if pa == 2 {
		goto cZ
	}
	fd = im
c0:
	ph = m.G1
	in = 0
	if base.B2i32(ph == in)|base.B2i32(fd == in) != 0 {
		goto c1
	}
	c3 = c2
c2:
	pk = m.G1
	if base.B2i32(pk == 0)|base.B2i32(fd == 1) != 0 {
		goto c3
	}
c4:
	pm = m.G1
	if pm == 0 {
		goto c5
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	pw = m.G1
	if pw == 1 {
		s = ar
		t = as
		u = c
		v = cZ
		w = c0
		x = O
		y = aM
		z = 8
		goto b
	}
	Z = ir
	goto ba
cX:
	o3 = m.G2
	o4 = m.G2
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	*(*int32)(unsafe.Add(a, uint32(o3))) = o5 - 12
	o6 = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(o6)))
	o7 = *(*int32)(unsafe.Add(a, uint32(fb)))
	o8 = *(*int32)(unsafe.Add(a, uint32(fb)+4))
	o9 = *(*int32)(unsafe.Add(a, uint32(fb)+8))
	c1 = o7
	fc = o8
	c2 = o9
	goto cY
E:
	pn = m.G2
	po = *(*int32)(unsafe.Add(a, uint32(pn)))
	*(*int32)(unsafe.Add(a, uint32(po))) = iq
	pp = m.G2
	pq = m.G2
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	*(*int32)(unsafe.Add(a, uint32(pp))) = pr + 4
	ps = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(ps)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = c1
	*(*int32)(unsafe.Add(a, uint32(fe)+4)) = fc
	*(*int32)(unsafe.Add(a, uint32(fe)+8)) = ip
	pt = m.G2
	pu = m.G2
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	*(*int32)(unsafe.Add(a, uint32(pt))) = pv + 12
	ir = 0
	goto D
cZ:
	pb = m.G2
	pc = m.G2
	pd = *(*int32)(unsafe.Add(a, uint32(pc)))
	*(*int32)(unsafe.Add(a, uint32(pb))) = pd - 4
	pe = m.G2
	pf = *(*int32)(unsafe.Add(a, uint32(pe)))
	pg = *(*int32)(unsafe.Add(a, uint32(pf)))
	fd = pg
	goto c0
c1:
	m.StepsLeft = b - 1
	pi = Fn5976(m, c1, fc, c2)
	a = m.M
	b = m.StepsLeft
	pj = m.G1
	if pj == 1 {
		ip = c2
		iq = 0
		goto E
	}
	c3 = pi
	goto c2
c3:
	m.StepsLeft = b - 1
	Fn5962(m, c3, c1)
	a = m.M
	b = m.StepsLeft
	io = 1
	pl = m.G1
	if pl == io {
		ip = c3
		iq = io
		goto E
	}
	goto c4
c5:
	ir = c3
	goto D
bb:
	m.StepsLeft = b - 1
	py = Fn5919(m, Z, 16825108, 3)
	a = m.M
	b = m.StepsLeft
	pz = m.G1
	if pz == 1 {
		s = ar
		t = as
		u = c
		v = cZ
		w = Z
		x = O
		y = aM
		z = 9
		goto b
	}
	is = py
	goto bc
bd:
	c4 = is
	goto be
bf:
	if c4 != 0 {
		bE = c4
		goto q
	}
	it = Z & 3
	if it != 0 {
		bE = it
		goto q
	}
	pC = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+1)))
	ff = pC & 8
	if ff != 0 {
		bE = ff
		goto q
	}
	fg = ff
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn6784(m, Z)
	a = m.M
	b = m.StepsLeft
	pE = m.G1
	if pE == 1 {
		s = ar
		t = as
		u = c
		v = fg
		w = Z
		x = O
		y = aM
		z = 10
		goto b
	}
	goto bi
bj:
	m.StepsLeft = b - 1
	pG = Fn2672(m, Z)
	a = m.M
	b = m.StepsLeft
	pH = m.G1
	if pH == 1 {
		s = ar
		t = as
		u = c
		v = bE
		w = Z
		x = O
		y = aM
		z = 11
		goto b
	}
	ah = pG
	goto bk
bl:
	pJ = base.B2i32(ah == 0)
	if ah == 0 {
		bG = ar
		a4 = as
		bH = pJ
		bI = ah
		bJ = O
		bK = aM
		goto k
	}
	iu = ah + 16
	pK = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	pL = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+1)))
	if pL&32 != 0 {
		goto c6
	}
	fh = iu
c7:
	fi = pK
c8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fi == 0 {
		goto c9
	}
	iv = fi - 1
	iw = iv + fh
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(iw))))
	if pN != 46 {
		fi = iv
		goto c8
	}
	ix = iw
da:
	c5 = fh
	bF = 115
	c6 = d + 8
	c7 = ix
	goto bm
c6:
	pM = *(*int32)(unsafe.Add(a, uint32(iu)))
	fh = pM
	goto c7
c9:
	ix = 0
	goto da
bn:
	iy = 1
	m.StepsLeft = b - 1
	pP = m.T0[aq].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, ar, c5, c7, 0, iy, c6)
	a = m.M
	b = m.StepsLeft
	pQ = m.G1
	if pQ == iy {
		s = ar
		t = c5
		u = c
		v = bF
		w = ah
		x = c6
		y = c7
		z = 12
		goto b
	}
	fj = pP
	goto bo
bp:
	if fj != 0 {
		goto db
	}
dc:
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	G = bF
	goto c
db:
	pS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if pS == 0 {
		G = bF
		goto c
	}
	goto dc
bq:
	iz = bI
	iA = a4
	goto br
bt:
	bM = iB
	goto bu
bv:
	pW = m.G1
	if pW == 2 {
		goto dd
	}
	fk = B
	iC = B
	at = B
	fl = B
	Q = c8
	iD = B
	fm = B
	aj = bM
	C = B
	au = B
	I = B
de:
	qc = m.G1
	if qc == 2 {
		goto df
	}
	e = B
dg:
	qj = m.G1
	if qj == 0 {
		goto dh
	}
	fn = iC
	D = iD
di:
	qk = m.G1
	iG = 0
	if base.B2i32(qk == iG)|base.B2i32(e == iG) != 0 {
		goto dj
	}
	aB = fk
dk:
	q5 = m.G1
	if q5 == 0 {
		goto dl
	}
	ft = fn
dm:
	q7 = m.G1
	if q7 == 0 {
		goto dn
	}
	R = ft
	bR = fl
	ak = fm
do:
	q9 = m.G1
	if q9 == 0 {
		goto dp
	}
	dg = bR
dq:
	rc = m.G1
	if base.B2i32(rc == 0)|base.B2i32(e == 1) != 0 {
		goto dr
	}
	bS = dg
ds:
	rK = m.G1
	if base.B2i32(rK == 0)|base.B2i32(e == 2) != 0 {
		goto dt
	}
	dl = aB
du:
	rN = m.G1
	if rN == 0 {
		goto dv
	}
	bT = dl
	i0 = bS
dw:
	rO = m.G1
	if rO == 0 {
		goto dx
	}
	i5 = i0
dy:
	dm = bT
	i6 = i5
dz:
	rQ = m.G1
	if rQ == 0 {
		goto dA
	}
	dn = i6
dB:
	rS = m.G1
	if base.B2i32(rS == 0)|base.B2i32(e == 3) != 0 {
		goto dC
	}
	ds = dn
dD:
	sq = m.G1
	if base.B2i32(sq == 0)|base.B2i32(e == 4) != 0 {
		goto dE
	}
	je = dm
dF:
	S = je
	jf = ds
dG:
	st = m.G1
	if st == 0 {
		goto dH
	}
	jh = R
	ji = at
	aC = jf
	jj = ak
	aO = au
dI:
	dt = jh
	aD = ji
	fA = Q
	aE = jj
dJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sv = m.G1
	if base.B2i32(sv == 0)|base.B2i32(e == 5) != 0 {
		goto dK
	}
	jt = fA
dL:
	s6 = m.G1
	if s6 == 0 {
		goto dM
	}
	a5 = dt
	fH = jt
dN:
	s9 = m.G1
	if base.B2i32(s9 == 0)|base.B2i32(e == 6) != 0 {
		goto dO
	}
	fI = fH
dP:
	tc = m.G1
	if tc != 0 {
		goto dQ
	}
	dw = base.B2i32(fI == 0)
dR:
	td = m.G1
	if td == 0 {
		goto dS
	}
	dx = dw
dT:
	tf = m.G1
	if base.B2i32(tf == 0)|base.B2i32(e == 7) != 0 {
		goto dU
	}
	fP = dx
dV:
	t2 = m.G1
	if t2 == 0 {
		goto dW
	}
	dB = fP
dX:
	t3 = m.G1
	if base.B2i32(t3 == 0)|base.B2i32(e == 8) != 0 {
		goto dY
	}
dZ:
	t5 = m.G1
	if t5 == 0 {
		goto d0
	}
	jE = a5
	jF = aD
	jG = aE
d1:
	t6 = m.G1
	if t6 == 0 {
		goto d2
	}
	dC = S
	fR = jE
	aF = jF
	bZ = aC
	al = dB
	aQ = jG
	a7 = aO
F:
	t7 = m.G1
	if t7 != 0 {
		goto d3
	}
	dD = D + 8
d4:
	t8 = m.G1
	if base.B2i32(t8 == 0)|base.B2i32(e == 9) != 0 {
		goto d5
	}
	av = dC
d6:
	uG = m.G1
	if uG == 0 {
		goto d7
	}
	dG = dD
d8:
	uI = m.G1
	if base.B2i32(uI == 0)|base.B2i32(e == 10) != 0 {
		goto d9
	}
	A = bZ
ea:
	vd = m.G1
	if vd == 0 {
		goto eb
	}
	fZ = dG
	E = I
ec:
	vf = m.G1
	if base.B2i32(vf == 0)|base.B2i32(e == 11) != 0 {
		goto ed
	}
	H = a7
ee:
	vi = m.G1
	if vi == 0 {
		goto ef
	}
	b1 = fZ
eg:
	vk = m.G1
	if base.B2i32(vk == 0)|base.B2i32(e == 12) != 0 {
		goto eh
	}
	a8 = aQ
ei:
	vP = m.G1
	if vP == 0 {
		goto ej
	}
ek:
	vQ = m.G1
	if base.B2i32(vQ == 0)|base.B2i32(e == 13) != 0 {
		goto el
	}
	j4 = b1
em:
	vT = m.G1
	if vT == 0 {
		goto en
	}
	f2 = j4
	dI = aF
eo:
	vU = m.G1
	if vU == 0 {
		goto ep
	}
	j6 = C
eq:
	f3 = av
	dJ = f2
	f4 = dI
	f5 = al
	f6 = a8
	J = j6
er:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vV = m.G1
	if base.B2i32(vV == 0)|base.B2i32(e == 14) != 0 {
		goto es
	}
	kg = dJ
et:
	ww = m.G1
	if ww == 0 {
		goto eu
	}
	ki = kg
	kj = f6
ev:
	aG = f3
	F = ki
	kk = f4
	U = f5
	K = kj
ew:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wx = m.G1
	if wx == 0 {
		goto ex
	}
	aw = aG
	ge = kk
ey:
	wB = m.G1
	if wB == 0 {
		goto ez
	}
	b3 = ge
eA:
	wE = m.G1
	if b3 != 0 {
		goto eB
	}
	kp = 1
eC:
	if kp != 0 {
		goto eD
	}
	b4 = b3
eE:
	wJ = m.G1
	if base.B2i32(wJ == 0)|base.B2i32(e == 16) != 0 {
		goto eF
	}
	gl = aw
eG:
	xf = m.G1
	if xf == 0 {
		goto eH
	}
	dN = gl
eI:
	xg = m.G1
	if base.B2i32(xg == 0)|base.B2i32(e == 17) != 0 {
		goto eJ
	}
	kD = dN
eK:
	xN = m.G1
	if xN == 0 {
		goto eL
	}
	kE = kD
eM:
	dP = kE
	gp = b4
eN:
	xP = m.G1
	if base.B2i32(xP == 0)|base.B2i32(e == 18) != 0 {
		goto eO
	}
	bd = gp
eP:
	yE = m.G1
	if yE == 0 {
		goto eQ
	}
	dZ = dP
eR:
	yG = m.G1
	if yG == 0 {
		goto eS
	}
	an = dZ
eT:
	yI = m.G1
	if base.B2i32(yI == 0)|base.B2i32(e == 19) != 0 {
		goto eU
	}
eV:
	zy = m.G1
	if zy == 0 {
		goto eW
	}
	d2 = bd
eX:
	zB = m.G1
	if base.B2i32(zB == 0)|base.B2i32(e == 20) != 0 {
		goto eY
	}
	d3 = d2
eZ:
	zE = m.G1
	if zE == 0 {
		goto e0
	}
	gw = d3
	d4 = U
e1:
	zG = m.G1
	if base.B2i32(zG == 0)|base.B2i32(e == 21) != 0 {
		goto e2
	}
	gD = d4
e3:
	At = m.G1
	if At == 0 {
		goto e4
	}
	gE = an
	d8 = gw
	d9 = gD
G:
	Au = m.G1
	if Au == 0 {
		goto e5
	}
	cq = gE
	cr = d8
	bi = d9
H:
	Aw = m.G1
	if base.B2i32(Aw == 0)|base.B2i32(e == 22) != 0 {
		goto e6
	}
e7:
	Ay = m.G1
	if Ay == 0 {
		goto e8
	}
	ld = F
	le = J
e9:
	Az = m.G1
	if Az == 0 {
		goto fa
	}
	lf = K
fb:
	lg = cq
	lh = ld
	li = cr
	lj = bi
	gH = lf
	lk = le
fc:
	AB = m.G1
	if AB != 0 {
		goto fd
	}
	gI = 0
fe:
	AC = m.G1
	if base.B2i32(AC == 0)|base.B2i32(e == 23) != 0 {
		goto ff
	}
fg:
	AF = m.G1
	if AF == 0 {
		goto fh
	}
fi:
	aV = gI
e:
	AG = m.G1
	if AG == 0 {
		goto fj
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	AQ = m.G1
	if AQ == 1 {
		s = aa
		t = c8
		u = c
		v = bM
		w = P
		x = ai
		y = bL
		z = 13
		goto b
	}
	W = ll
	goto bw
dd:
	pX = m.G2
	pY = m.G2
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)))
	*(*int32)(unsafe.Add(a, uint32(pX))) = pZ - 44
	p0 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(p0)))
	p1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	p2 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	p3 = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	p4 = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	p5 = *(*int32)(unsafe.Add(a, uint32(ab)+24))
	p6 = *(*int32)(unsafe.Add(a, uint32(ab)+28))
	p7 = *(*int32)(unsafe.Add(a, uint32(ab)+32))
	p8 = *(*int32)(unsafe.Add(a, uint32(ab)+36))
	p9 = *(*int32)(unsafe.Add(a, uint32(ab)+40))
	qa = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	qb = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	fk = qb
	iC = p2
	at = p3
	fl = p4
	Q = qa
	iD = p5
	fm = p6
	aj = p1
	C = p7
	au = p8
	I = p9
	goto de
a:
	AH = m.G2
	AI = *(*int32)(unsafe.Add(a, uint32(AH)))
	*(*int32)(unsafe.Add(a, uint32(AI))) = p
	AJ = m.G2
	AK = m.G2
	AL = *(*int32)(unsafe.Add(a, uint32(AK)))
	*(*int32)(unsafe.Add(a, uint32(AJ))) = AL + 4
	AM = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(AM)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = aj
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(ac)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(ac)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(ac)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(ac)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(ac)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(ac)+40)) = o
	AN = m.G2
	AO = m.G2
	AP = *(*int32)(unsafe.Add(a, uint32(AO)))
	*(*int32)(unsafe.Add(a, uint32(AN))) = AP + 44
	ll = 0
	goto I
df:
	qd = m.G2
	qe = m.G2
	qf = *(*int32)(unsafe.Add(a, uint32(qe)))
	*(*int32)(unsafe.Add(a, uint32(qd))) = qf - 4
	qg = m.G2
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	qi = *(*int32)(unsafe.Add(a, uint32(qh)))
	e = qi
	goto dg
dh:
	iE = m.G0
	iF = iE - 16
	m.G0 = iF
	fn = iE
	D = iF
	goto di
dj:
	c9 = 0
	ql = m.G1
	if ql == 2 {
		goto fk
	}
	bN = aj
	iH = c9
	iI = c9
fl:
	qt = m.G1
	if qt == 2 {
		goto fm
	}
	bO = c9
fn:
	qA = m.G1
	if qA == 0 {
		goto fo
	}
	aN = iH
	iL = c9
	bP = iI
fp:
	qC = m.G1
	if qC == 0 {
		goto fq
	}
fr:
	qE = m.G1
	iM = 0
	if base.B2i32(qE == iM)|base.B2i32(bO == iM) != 0 {
		goto fs
	}
	fp = aN
ft:
	qH = m.G1
	if qH == 0 {
		goto fu
	}
fv:
	da = fp
fw:
	qI = m.G1
	if qI != 0 {
		goto fx
	}
	bQ = bP + 12
fy:
	qJ = m.G1
	if base.B2i32(qJ == 0)|base.B2i32(bO == 1) != 0 {
		goto fz
	}
	db = da
fA:
	qM = m.G1
	if qM == 0 {
		goto fB
	}
	dc = db
fC:
	qO = m.G1
	if base.B2i32(qO == 0)|base.B2i32(bO == 2) != 0 {
		goto fD
	}
fE:
	qQ = m.G1
	if qQ == 0 {
		goto fF
	}
	fq = dc
fG:
	qR = m.G1
	if qR == 0 {
		goto fH
	}
	fr = fq
fI:
	qS = m.G1
	if base.B2i32(qS == 0)|base.B2i32(bO == 3) != 0 {
		goto fJ
	}
fK:
	qU = m.G1
	if qU == 0 {
		goto fL
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	q4 = m.G1
	if q4 == 1 {
		f = fk
		g = fn
		h = at
		i = fl
		j = Q
		k = fm
		l = C
		n = au
		o = I
		p = 0
		goto a
	}
	aB = iP
	goto dk
fk:
	qm = m.G2
	qn = m.G2
	qo = *(*int32)(unsafe.Add(a, uint32(qn)))
	*(*int32)(unsafe.Add(a, uint32(qm))) = qo - 12
	qp = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(qp)))
	qq = *(*int32)(unsafe.Add(a, uint32(fo)))
	qr = *(*int32)(unsafe.Add(a, uint32(fo)+4))
	qs = *(*int32)(unsafe.Add(a, uint32(fo)+8))
	bN = qq
	iH = qr
	iI = qs
	goto fl
m:
	qV = m.G2
	qW = *(*int32)(unsafe.Add(a, uint32(qV)))
	*(*int32)(unsafe.Add(a, uint32(qW))) = df
	qX = m.G2
	qY = m.G2
	qZ = *(*int32)(unsafe.Add(a, uint32(qY)))
	*(*int32)(unsafe.Add(a, uint32(qX))) = qZ + 4
	q0 = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(q0)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = dd
	*(*int32)(unsafe.Add(a, uint32(fs)+4)) = de
	*(*int32)(unsafe.Add(a, uint32(fs)+8)) = bP
	q1 = m.G2
	q2 = m.G2
	q3 = *(*int32)(unsafe.Add(a, uint32(q2)))
	*(*int32)(unsafe.Add(a, uint32(q1))) = q3 + 12
	iP = 0
	goto J
fm:
	qu = m.G2
	qv = m.G2
	qw = *(*int32)(unsafe.Add(a, uint32(qv)))
	*(*int32)(unsafe.Add(a, uint32(qu))) = qw - 4
	qx = m.G2
	qy = *(*int32)(unsafe.Add(a, uint32(qx)))
	qz = *(*int32)(unsafe.Add(a, uint32(qy)))
	bO = qz
	goto fn
fo:
	qB = m.G0
	iJ = qB - 16
	m.G0 = iJ
	iK = *(*int32)(unsafe.Add(a, uint32(bN)))
	aN = iK
	iL = base.B2i32(iK == 0)
	bP = iJ
	goto fp
fq:
	if iL != 0 {
		goto K
	}
	if aN&3 != 0 {
		goto K
	}
	qD = *(*int32)(unsafe.Add(a, uint32(aN)))
	if qD&31 == 5 {
		da = aN
		goto fw
	}
K:
	goto fr
fs:
	m.StepsLeft = b - 1
	qF = Fn4447(m, aN, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	qG = m.G1
	if qG == 1 {
		dd = bN
		de = aN
		df = 0
		goto m
	}
	fp = qF
	goto ft
fu:
	*(*int32)(unsafe.Add(a, uint32(bN))) = fp
	goto fv
fx:
	bQ = bN
	goto fy
fz:
	m.StepsLeft = b - 1
	qK = Fn5968(m, da, bQ)
	a = m.M
	b = m.StepsLeft
	iN = 1
	qL = m.G1
	if qL == iN {
		dd = bQ
		de = da
		df = iN
		goto m
	}
	db = qK
	goto fA
fB:
	if db != 0 {
		fq = db
		goto fG
	}
	iO = *(*int32)(unsafe.Add(a, _consts[29]))
	qN = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	if qN != 0 {
		fr = iO
		goto fI
	}
	dc = iO
	goto fC
fD:
	m.StepsLeft = b - 1
	Fn2345(m, dc, 16852035, 0)
	a = m.M
	b = m.StepsLeft
	qP = m.G1
	if qP == 1 {
		dd = bQ
		de = dc
		df = 2
		goto m
	}
	goto fE
fF:
	base.Wasm_trap_unreachable()
	for {
	}
fH:
	m.G0 = bP + 16
	iP = fq
	goto J
fJ:
	m.StepsLeft = b - 1
	Fn2345(m, fr, 16821241, 0)
	a = m.M
	b = m.StepsLeft
	qT = m.G1
	if qT == 1 {
		dd = bQ
		de = fr
		df = 3
		goto m
	}
	goto fK
fL:
	base.Wasm_trap_unreachable()
	for {
	}
dl:
	q6 = *(*int32)(unsafe.Add(a, uint32(Q)))
	ft = q6
	goto dm
dn:
	if ft != 0 {
		q8 = *(*int32)(unsafe.Add(a, uint32(aj)))
		iQ = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
		R = q8
		bR = iQ - 46
		ak = iQ
		goto do
	}
	aV = 0
	goto e
dp:
	switch bR {
	case 0:
		bT = aB
		i0 = bR
		goto dw
	case 1:
		dm = aB
		i6 = bR
		goto dz
	default:
	}
	ra = base.B2i32(ak != 126)
	if ak != 126 {
		dC = aB
		fR = R
		aF = at
		bZ = ra
		al = Q
		aQ = ak
		a7 = au
		goto F
	}
	rb = *(*int32)(unsafe.Add(a, uint32(R+12)))
	dg = rb + 3
	goto dq
dr:
	dh = 0
	rd = m.G1
	if rd == 2 {
		goto fM
	}
	dj = dh
	fu = dg
	iR = dh
	iS = dh
fN:
	rm = m.G1
	if rm == 2 {
		goto fO
	}
	iT = dh
fP:
	rt = m.G1
	if rt == 0 {
		goto fQ
	}
	fv = iR
	fw = iS
fR:
	rw = m.G1
	iU = 0
	if base.B2i32(rw == iU)|base.B2i32(iT == iU) != 0 {
		goto fS
	}
	iV = dj
fT:
	rz = m.G1
	if rz == 0 {
		goto fU
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	iX = 1
	rJ = m.G1
	if rJ == iX {
		f = aB
		g = R
		h = at
		i = dg
		j = Q
		k = ak
		l = C
		n = au
		o = I
		p = iX
		goto a
	}
	bS = iW
	goto ds
fM:
	re = m.G2
	rf = m.G2
	rg = *(*int32)(unsafe.Add(a, uint32(rf)))
	*(*int32)(unsafe.Add(a, uint32(re))) = rg - 16
	rh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(rh)))
	ri = *(*int32)(unsafe.Add(a, uint32(di)))
	rj = *(*int32)(unsafe.Add(a, uint32(di)+4))
	rk = *(*int32)(unsafe.Add(a, uint32(di)+8))
	rl = *(*int32)(unsafe.Add(a, uint32(di)+12))
	dj = ri
	fu = rj
	iR = rl
	iS = rk
	goto fN
fV:
	rA = m.G2
	rB = *(*int32)(unsafe.Add(a, uint32(rA)))
	*(*int32)(unsafe.Add(a, uint32(rB))) = 0
	rC = m.G2
	rD = m.G2
	rE = *(*int32)(unsafe.Add(a, uint32(rD)))
	*(*int32)(unsafe.Add(a, uint32(rC))) = rE + 4
	rF = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(rF)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dj
	*(*int32)(unsafe.Add(a, uint32(dk)+4)) = fu
	*(*int32)(unsafe.Add(a, uint32(dk)+8)) = fw
	*(*int32)(unsafe.Add(a, uint32(dk)+12)) = fv
	rG = m.G2
	rH = m.G2
	rI = *(*int32)(unsafe.Add(a, uint32(rH)))
	*(*int32)(unsafe.Add(a, uint32(rG))) = rI + 16
	iW = 0
	goto L
fO:
	rn = m.G2
	ro = m.G2
	rp = *(*int32)(unsafe.Add(a, uint32(ro)))
	*(*int32)(unsafe.Add(a, uint32(rn))) = rp - 4
	rq = m.G2
	rr = *(*int32)(unsafe.Add(a, uint32(rq)))
	rs = *(*int32)(unsafe.Add(a, uint32(rr)))
	iT = rs
	goto fP
fQ:
	ru = *(*int32)(unsafe.Add(a, _consts[30]))
	rv = *(*int32)(unsafe.Add(a, _consts[31]))
	fv = rv
	fw = ru
	goto fR
fS:
	m.StepsLeft = b - 1
	rx = Fn5881(m, fv, dj, fu, fw)
	a = m.M
	b = m.StepsLeft
	ry = m.G1
	if ry == 1 {
		goto fV
	}
	iV = rx
	goto fT
fU:
	iW = iV
	goto L
dt:
	iY = 2
	iZ = 0
	m.StepsLeft = b - 1
	rL = Fn2654(m, R, iY, iZ, iZ, bS)
	a = m.M
	b = m.StepsLeft
	rM = m.G1
	if rM == 1 {
		f = aB
		g = R
		h = at
		i = bS
		j = Q
		k = ak
		l = C
		n = au
		o = I
		p = iY
		goto a
	}
	dl = rL
	goto du
dv:
	*(*int32)(unsafe.Add(a, uint32(aj))) = dl
	S = dl
	jf = bS
	goto dG
dx:
	i1 = 1
	rP = int32(*(*uint8)(unsafe.Add(a, uint32(bT+i1))))
	if rP == 46 {
		goto fW
	}
	i2 = i1
fX:
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(i2+bT))))
	i4 = base.B2i32(i3 != 47)
	if i3 != 47 {
		dC = bT
		fR = R
		aF = at
		bZ = i4
		al = Q
		aQ = ak
		a7 = au
		goto F
	}
	i5 = i4
	goto dy
fW:
	i2 = 2
	goto fX
dA:
	rR = *(*int32)(unsafe.Add(a, uint32(R+12)))
	dn = rR + 3
	goto dB
dC:
	do = 0
	rT = m.G1
	if rT == 2 {
		goto fY
	}
	dq = do
	fx = dn
	i7 = do
	i8 = do
fZ:
	r2 = m.G1
	if r2 == 2 {
		goto f0
	}
	i9 = do
f1:
	r9 = m.G1
	if r9 == 0 {
		goto f2
	}
	fy = i7
	fz = i8
f3:
	sc = m.G1
	ja = 0
	if base.B2i32(sc == ja)|base.B2i32(i9 == ja) != 0 {
		goto f4
	}
	jb = dq
f5:
	sf = m.G1
	if sf == 0 {
		goto f6
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	sp = m.G1
	if sp == 1 {
		f = dm
		g = R
		h = at
		i = dn
		j = Q
		k = ak
		l = C
		n = au
		o = I
		p = 3
		goto a
	}
	ds = jc
	goto dD
fY:
	rU = m.G2
	rV = m.G2
	rW = *(*int32)(unsafe.Add(a, uint32(rV)))
	*(*int32)(unsafe.Add(a, uint32(rU))) = rW - 16
	rX = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(rX)))
	rY = *(*int32)(unsafe.Add(a, uint32(dp)))
	rZ = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	r0 = *(*int32)(unsafe.Add(a, uint32(dp)+8))
	r1 = *(*int32)(unsafe.Add(a, uint32(dp)+12))
	dq = rY
	fx = rZ
	i7 = r1
	i8 = r0
	goto fZ
f7:
	sg = m.G2
	sh = *(*int32)(unsafe.Add(a, uint32(sg)))
	*(*int32)(unsafe.Add(a, uint32(sh))) = 0
	si = m.G2
	sj = m.G2
	sk = *(*int32)(unsafe.Add(a, uint32(sj)))
	*(*int32)(unsafe.Add(a, uint32(si))) = sk + 4
	sl = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(sl)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dq
	*(*int32)(unsafe.Add(a, uint32(dr)+4)) = fx
	*(*int32)(unsafe.Add(a, uint32(dr)+8)) = fz
	*(*int32)(unsafe.Add(a, uint32(dr)+12)) = fy
	sm = m.G2
	sn = m.G2
	so = *(*int32)(unsafe.Add(a, uint32(sn)))
	*(*int32)(unsafe.Add(a, uint32(sm))) = so + 16
	jc = 0
	goto M
f0:
	r3 = m.G2
	r4 = m.G2
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)))
	*(*int32)(unsafe.Add(a, uint32(r3))) = r5 - 4
	r6 = m.G2
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)))
	r8 = *(*int32)(unsafe.Add(a, uint32(r7)))
	i9 = r8
	goto f1
f2:
	sa = *(*int32)(unsafe.Add(a, _consts[30]))
	sb = *(*int32)(unsafe.Add(a, _consts[31]))
	fy = sb
	fz = sa
	goto f3
f4:
	m.StepsLeft = b - 1
	sd = Fn5881(m, fy, dq, fx, fz)
	a = m.M
	b = m.StepsLeft
	se = m.G1
	if se == 1 {
		goto f7
	}
	jb = sd
	goto f5
f6:
	jc = jb
	goto M
dE:
	jd = 0
	m.StepsLeft = b - 1
	sr = Fn2654(m, R, 2, jd, jd, ds)
	a = m.M
	b = m.StepsLeft
	ss = m.G1
	if ss == 1 {
		f = dm
		g = R
		h = at
		i = ds
		j = Q
		k = ak
		l = C
		n = au
		o = I
		p = 4
		goto a
	}
	je = sr
	goto dF
dH:
	jg = *(*int32)(unsafe.Add(a, uint32(Q)))
	if jg != 0 {
		su = *(*int32)(unsafe.Add(a, uint32(S+12)))
		jh = jg
		ji = 1
		aC = S + 16
		jj = Q + 4
		aO = su
		goto dI
	}
	aV = 0
	goto e
dK:
	jk = 0
	sw = m.G1
	if sw == 2 {
		goto f8
	}
	fC = S
	bU = dt
	fD = jk
f9:
	sE = m.G1
	if sE == 2 {
		goto ga
	}
	fE = jk
gb:
	sL = m.G1
	if sL == 0 {
		goto gc
	}
	du = fC
gd:
	sN = m.G1
	jl = 0
	if base.B2i32(sN == jl)|base.B2i32(fE == jl) != 0 {
		goto ge
	}
gf:
	sP = m.G1
	if sP == 0 {
		goto gg
	}
	dv = du
gh:
	sQ = m.G1
	if sQ == 0 {
		goto gi
	}
	fF = fD
gj:
	sS = m.G1
	if base.B2i32(sS == 0)|base.B2i32(fE == 1) != 0 {
		goto gk
	}
	jo = dv
gl:
	sV = m.G1
	if sV == 0 {
		goto gm
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	s5 = m.G1
	if s5 == 1 {
		f = S
		g = dt
		h = aD
		i = aC
		j = fA
		k = aE
		l = C
		n = aO
		o = I
		p = 5
		goto a
	}
	jt = js
	goto dL
f8:
	sx = m.G2
	sy = m.G2
	sz = *(*int32)(unsafe.Add(a, uint32(sy)))
	*(*int32)(unsafe.Add(a, uint32(sx))) = sz - 12
	sA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(sA)))
	sB = *(*int32)(unsafe.Add(a, uint32(fB)))
	sC = *(*int32)(unsafe.Add(a, uint32(fB)+4))
	sD = *(*int32)(unsafe.Add(a, uint32(fB)+8))
	fC = sB
	bU = sC
	fD = sD
	goto f9
O:
	sW = m.G2
	sX = *(*int32)(unsafe.Add(a, uint32(sW)))
	*(*int32)(unsafe.Add(a, uint32(sX))) = jr
	sY = m.G2
	sZ = m.G2
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)))
	*(*int32)(unsafe.Add(a, uint32(sY))) = s0 + 4
	s1 = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(s1)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = jp
	*(*int32)(unsafe.Add(a, uint32(fG)+4)) = bU
	*(*int32)(unsafe.Add(a, uint32(fG)+8)) = jq
	s2 = m.G2
	s3 = m.G2
	s4 = *(*int32)(unsafe.Add(a, uint32(s3)))
	*(*int32)(unsafe.Add(a, uint32(s2))) = s4 + 12
	js = 0
	goto N
ga:
	sF = m.G2
	sG = m.G2
	sH = *(*int32)(unsafe.Add(a, uint32(sG)))
	*(*int32)(unsafe.Add(a, uint32(sF))) = sH - 4
	sI = m.G2
	sJ = *(*int32)(unsafe.Add(a, uint32(sI)))
	sK = *(*int32)(unsafe.Add(a, uint32(sJ)))
	fE = sK
	goto gb
gc:
	if bU != 0 {
		dv = fC
		goto gh
	}
	sM = *(*int32)(unsafe.Add(a, _consts[29]))
	du = sM
	goto gd
ge:
	jm = 0
	m.StepsLeft = b - 1
	Fn2345(m, du, 16831967, jm)
	a = m.M
	b = m.StepsLeft
	sO = m.G1
	if sO == 1 {
		jp = du
		jq = fD
		jr = jm
		goto O
	}
	goto gf
gg:
	base.Wasm_trap_unreachable()
	for {
	}
gi:
	m.StepsLeft = b - 1
	sR = Fn8202(m, bU)
	a = m.M
	b = m.StepsLeft
	fF = sR
	goto gj
gk:
	m.StepsLeft = b - 1
	sT = Fn5919(m, dv, bU, fF)
	a = m.M
	b = m.StepsLeft
	jn = 1
	sU = m.G1
	if sU == jn {
		jp = dv
		jq = fF
		jr = jn
		goto O
	}
	jo = sT
	goto gl
gm:
	js = jo
	goto N
dM:
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1)))
	s7 = base.B2i32(ju&32 == 0)
	if ju&32 == 0 {
		goto gn
	}
	s8 = *(*int32)(unsafe.Add(a, uint32(aC)))
	jv = s8
gp:
	a5 = jv
	fH = s7
	goto dN
gn:
	jv = aC
	goto gp
dO:
	m.StepsLeft = b - 1
	ta = Fn2668(m, a5)
	a = m.M
	b = m.StepsLeft
	tb = m.G1
	if tb == 1 {
		f = S
		g = a5
		h = aD
		i = aC
		j = fH
		k = aE
		l = C
		n = aO
		o = I
		p = 6
		goto a
	}
	fI = ta
	goto dP
dQ:
	dw = fI
	goto dR
dS:
	if dw != 0 {
		dB = dw
		goto dX
	}
	te = *(*int32)(unsafe.Add(a, uint32(aj)))
	dx = te
	goto dT
dU:
	jw = 0
	tg = m.G1
	if tg == 2 {
		goto gq
	}
	T = S
	aP = dx
	fK = jw
gr:
	to = m.G1
	if to == 2 {
		goto gs
	}
	a6 = jw
gt:
	tv = m.G1
	jx = 0
	if base.B2i32(tv == jx)|base.B2i32(a6 == jx) != 0 {
		goto gu
	}
	fL = fK
gv:
	ty = m.G1
	if ty|fL&-3 == 0 {
		goto gw
	}
	dy = fL
gx:
	tA = m.G1
	if base.B2i32(tA == 0)|base.B2i32(a6 == 1) != 0 {
		goto gy
	}
	jz = dy
gz:
	tD = m.G1
	if tD == 0 {
		goto gA
	}
	dz = jz
gB:
	tF = m.G1
	if base.B2i32(tF == 0)|base.B2i32(a6 == 2) != 0 {
		goto gC
	}
	jA = dz
gD:
	tI = m.G1
	if tI == 0 {
		goto gE
	}
	bV = aP
	dA = jA
gF:
	tJ = m.G1
	if tJ == 0 {
		goto gG
	}
gH:
	tK = m.G1
	if base.B2i32(tK == 0)|base.B2i32(a6 == 3) != 0 {
		goto gI
	}
r:
	tM = m.G1
	if tM != 0 {
		goto gJ
	}
	fN = base.B2i32(T == 0)
gK:
	tN = m.G1
	if tN == 0 {
		goto gL
	}
gM:
	tP = m.G1
	if base.B2i32(tP == 0)|base.B2i32(a6 == 4) != 0 {
		goto gN
	}
n:
	tR = m.G1
	if tR == 0 {
		goto gO
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	t1 = m.G1
	if t1 == 1 {
		f = S
		g = a5
		h = aD
		i = aC
		j = dx
		k = aE
		l = C
		n = aO
		o = I
		p = 7
		goto a
	}
	fP = jB
	goto dV
gq:
	th = m.G2
	ti = m.G2
	tj = *(*int32)(unsafe.Add(a, uint32(ti)))
	*(*int32)(unsafe.Add(a, uint32(th))) = tj - 12
	tk = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(tk)))
	tl = *(*int32)(unsafe.Add(a, uint32(fJ)))
	tm = *(*int32)(unsafe.Add(a, uint32(fJ)+8))
	tn = *(*int32)(unsafe.Add(a, uint32(fJ)+4))
	T = tl
	aP = tn
	fK = tm
	goto gr
g:
	tS = m.G2
	tT = *(*int32)(unsafe.Add(a, uint32(tS)))
	*(*int32)(unsafe.Add(a, uint32(tT))) = bY
	tU = m.G2
	tV = m.G2
	tW = *(*int32)(unsafe.Add(a, uint32(tV)))
	*(*int32)(unsafe.Add(a, uint32(tU))) = tW + 4
	tX = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(tX)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = T
	*(*int32)(unsafe.Add(a, uint32(fO)+4)) = bW
	*(*int32)(unsafe.Add(a, uint32(fO)+8)) = bX
	tY = m.G2
	tZ = m.G2
	t0 = *(*int32)(unsafe.Add(a, uint32(tZ)))
	*(*int32)(unsafe.Add(a, uint32(tY))) = t0 + 12
	jB = 0
	goto P
gs:
	tp = m.G2
	tq = m.G2
	tr = *(*int32)(unsafe.Add(a, uint32(tq)))
	*(*int32)(unsafe.Add(a, uint32(tp))) = tr - 4
	ts = m.G2
	tt = *(*int32)(unsafe.Add(a, uint32(ts)))
	tu = *(*int32)(unsafe.Add(a, uint32(tt)))
	a6 = tu
	goto gt
gu:
	m.StepsLeft = b - 1
	tw = Fn1919(m, aP)
	a = m.M
	b = m.StepsLeft
	tx = m.G1
	if tx == 1 {
		bW = aP
		bX = fK
		bY = 0
		goto g
	}
	fL = tw
	goto gv
gw:
	tz = *(*int32)(unsafe.Add(a, _consts[47]))
	dy = tz
	goto gx
gy:
	m.StepsLeft = b - 1
	tB = Fn1948(m, T, dy)
	a = m.M
	b = m.StepsLeft
	jy = 1
	tC = m.G1
	if tC == jy {
		bW = aP
		bX = dy
		bY = jy
		goto g
	}
	jz = tB
	goto gz
gA:
	tE = *(*int32)(unsafe.Add(a, uint32(T+12)))
	dz = tE
	goto gB
gC:
	m.StepsLeft = b - 1
	tG = Fn5882(m, T, dz)
	a = m.M
	b = m.StepsLeft
	tH = m.G1
	if tH == 1 {
		bW = aP
		bX = dz
		bY = 2
		goto g
	}
	jA = tG
	goto gD
gE:
	m.StepsLeft = b - 1
	fM = Fn4410(m, aP)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(T+4))) = fM
	bV = fM
	dA = base.B2i32(fM == 0)
	goto gF
gG:
	if dA != 0 {
		goto r
	}
	if bV&3 != 0 {
		goto r
	}
	goto gH
gI:
	m.StepsLeft = b - 1
	Fn2819(m, T, bV)
	a = m.M
	b = m.StepsLeft
	tL = m.G1
	if tL == 1 {
		bW = bV
		bX = dA
		bY = 3
		goto g
	}
	goto r
gJ:
	fN = bV
	goto gK
gL:
	if fN != 0 {
		goto n
	}
	if T&3 != 0 {
		goto n
	}
	tO = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1)))
	if tO&8 != 0 {
		goto n
	}
	goto gM
gN:
	m.StepsLeft = b - 1
	Fn6784(m, T)
	a = m.M
	b = m.StepsLeft
	tQ = m.G1
	if tQ == 1 {
		bW = fN
		bX = dA
		bY = 4
		goto g
	}
	goto n
gO:
	jB = T
	goto P
dW:
	*(*int32)(unsafe.Add(a, uint32(aj))) = fP
	aV = aD
	goto e
dY:
	m.StepsLeft = b - 1
	Fn5915(m, S, aO)
	a = m.M
	b = m.StepsLeft
	t4 = m.G1
	if t4 == 1 {
		f = S
		g = a5
		h = aD
		i = aC
		j = dB
		k = aE
		l = C
		n = aO
		o = I
		p = 8
		goto a
	}
	goto dZ
d0:
	jC = aD + 1
	fQ = *(*int32)(unsafe.Add(a, uint32(aE)))
	jD = aE + 4
	if fQ != 0 {
		dt = fQ
		aD = jC
		fA = dB
		aE = jD
		goto dJ
	}
	jE = fQ
	jF = jC
	jG = jD
	goto d1
d2:
	aV = 0
	goto e
d3:
	dD = fR
	goto d4
d5:
	fS = 0
	t9 = m.G1
	if t9 == 2 {
		goto gP
	}
	dE = dD
	fU = fS
	fV = fS
gQ:
	uh = m.G1
	if uh == 2 {
		goto gR
	}
	fW = fS
gS:
	uo = m.G1
	jH = 0
	if base.B2i32(uo == jH)|base.B2i32(fW == jH) != 0 {
		goto gT
	}
	dF = fU
gU:
	ur = m.G1
	if base.B2i32(ur == 0)|base.B2i32(fW == 1) != 0 {
		goto gV
	}
	jJ = fV
gW:
	uu = m.G1
	if uu == 0 {
		goto gX
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	uF = m.G1
	if uF == 1 {
		f = dC
		g = dD
		h = aF
		i = bZ
		j = al
		k = aQ
		l = C
		n = a7
		o = I
		p = 9
		goto a
	}
	av = jM
	goto d6
gP:
	ua = m.G2
	ub = m.G2
	uc = *(*int32)(unsafe.Add(a, uint32(ub)))
	*(*int32)(unsafe.Add(a, uint32(ua))) = uc - 12
	ud = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(ud)))
	ue = *(*int32)(unsafe.Add(a, uint32(fT)))
	uf = *(*int32)(unsafe.Add(a, uint32(fT)+8))
	ug = *(*int32)(unsafe.Add(a, uint32(fT)+4))
	dE = ue
	fU = ug
	fV = uf
	goto gQ
R:
	uw = m.G2
	ux = *(*int32)(unsafe.Add(a, uint32(uw)))
	*(*int32)(unsafe.Add(a, uint32(ux))) = jL
	uy = m.G2
	uz = m.G2
	uA = *(*int32)(unsafe.Add(a, uint32(uz)))
	*(*int32)(unsafe.Add(a, uint32(uy))) = uA + 4
	uB = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(uB)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = dE
	*(*int32)(unsafe.Add(a, uint32(fX)+4)) = jK
	*(*int32)(unsafe.Add(a, uint32(fX)+8)) = fV
	uC = m.G2
	uD = m.G2
	uE = *(*int32)(unsafe.Add(a, uint32(uD)))
	*(*int32)(unsafe.Add(a, uint32(uC))) = uE + 12
	jM = 0
	goto Q
gR:
	ui = m.G2
	uj = m.G2
	uk = *(*int32)(unsafe.Add(a, uint32(uj)))
	*(*int32)(unsafe.Add(a, uint32(ui))) = uk - 4
	ul = m.G2
	um = *(*int32)(unsafe.Add(a, uint32(ul)))
	un = *(*int32)(unsafe.Add(a, uint32(um)))
	fW = un
	goto gS
gT:
	m.StepsLeft = b - 1
	up = Fn1705(m)
	a = m.M
	b = m.StepsLeft
	uq = m.G1
	if uq == 1 {
		jK = fU
		jL = 0
		goto R
	}
	dF = up
	goto gU
gV:
	m.StepsLeft = b - 1
	us = Fn4075(m, dF)
	a = m.M
	b = m.StepsLeft
	jI = 1
	ut = m.G1
	if ut == jI {
		jK = dF
		jL = jI
		goto R
	}
	jJ = us
	goto gW
gX:
	if dE != 0 {
		goto gY
	}
gZ:
	jM = jJ
	goto Q
gY:
	uv = *(*int32)(unsafe.Add(a, uint32(dF+28)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = uv
	goto gZ
d7:
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = av
	if av != 0 {
		uH = *(*int32)(unsafe.Add(a, uint32(aj)))
		dG = uH
		goto d8
	}
	aV = 0
	goto e
d9:
	jN = 0
	uJ = m.G1
	if uJ == 2 {
		goto g0
	}
	b0 = dG
	jP = jN
g1:
	uQ = m.G1
	if uQ == 2 {
		goto g2
	}
	jQ = jN
g3:
	uX = m.G1
	if uX == 0 {
		goto g4
	}
	fY = jP
g5:
	uZ = m.G1
	jR = 0
	if base.B2i32(uZ == jR)|base.B2i32(jQ == jR) != 0 {
		goto g6
	}
	jS = b0
g7:
	u2 = m.G1
	if u2 == 0 {
		goto g8
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	vc = m.G1
	if vc == 1 {
		f = av
		g = dG
		h = aF
		i = bZ
		j = al
		k = aQ
		l = C
		n = a7
		o = I
		p = 10
		goto a
	}
	A = jU
	goto ea
g0:
	uK = m.G2
	uL = m.G2
	uM = *(*int32)(unsafe.Add(a, uint32(uL)))
	*(*int32)(unsafe.Add(a, uint32(uK))) = uM - 8
	uN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(uN)))
	uO = *(*int32)(unsafe.Add(a, uint32(jO)))
	uP = *(*int32)(unsafe.Add(a, uint32(jO)+4))
	b0 = uO
	jP = uP
	goto g1
g9:
	u3 = m.G2
	u4 = *(*int32)(unsafe.Add(a, uint32(u3)))
	*(*int32)(unsafe.Add(a, uint32(u4))) = 0
	u5 = m.G2
	u6 = m.G2
	u7 = *(*int32)(unsafe.Add(a, uint32(u6)))
	*(*int32)(unsafe.Add(a, uint32(u5))) = u7 + 4
	u8 = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(u8)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = b0
	*(*int32)(unsafe.Add(a, uint32(jT)+4)) = fY
	u9 = m.G2
	va = m.G2
	vb = *(*int32)(unsafe.Add(a, uint32(va)))
	*(*int32)(unsafe.Add(a, uint32(u9))) = vb + 8
	jU = 0
	goto S
g2:
	uR = m.G2
	uS = m.G2
	uT = *(*int32)(unsafe.Add(a, uint32(uS)))
	*(*int32)(unsafe.Add(a, uint32(uR))) = uT - 4
	uU = m.G2
	uV = *(*int32)(unsafe.Add(a, uint32(uU)))
	uW = *(*int32)(unsafe.Add(a, uint32(uV)))
	jQ = uW
	goto g3
g4:
	m.StepsLeft = b - 1
	uY = Fn4410(m, b0)
	a = m.M
	b = m.StepsLeft
	fY = uY
	goto g5
g6:
	m.StepsLeft = b - 1
	u0 = Fn5911(m, fY, b0)
	a = m.M
	b = m.StepsLeft
	u1 = m.G1
	if u1 == 1 {
		goto g9
	}
	jS = u0
	goto g7
g8:
	jU = jS
	goto S
eb:
	*(*int32)(unsafe.Add(a, uint32(A+4))) = 0
	jV = A + 12
	ve = *(*int32)(unsafe.Add(a, uint32(jV)))
	fZ = jV
	E = ve
	goto ec
ed:
	m.StepsLeft = b - 1
	vg = Fn2670(m, A)
	a = m.M
	b = m.StepsLeft
	vh = m.G1
	if vh == 1 {
		f = av
		g = fZ
		h = aF
		i = A
		j = al
		k = aQ
		l = C
		n = a7
		o = E
		p = 11
		goto a
	}
	H = vg
	goto ee
ef:
	vj = *(*int32)(unsafe.Add(a, uint32(D)+8))
	b1 = E + vj + 2
	goto eg
eh:
	jW = 0
	vl = m.G1
	if vl == 2 {
		goto ha
	}
	dH = b1
	jY = jW
hb:
	vs = m.G1
	if vs == 2 {
		goto hc
	}
	jZ = jW
hd:
	vz = m.G1
	if vz == 0 {
		goto he
	}
	f0 = jY
hf:
	vB = m.G1
	j0 = 0
	if base.B2i32(vB == j0)|base.B2i32(jZ == j0) != 0 {
		goto hg
	}
	j1 = dH
hh:
	vE = m.G1
	if vE == 0 {
		goto hi
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	vO = m.G1
	if vO == 1 {
		f = av
		g = b1
		h = aF
		i = A
		j = al
		k = aQ
		l = C
		n = H
		o = E
		p = 12
		goto a
	}
	a8 = j3
	goto ei
ha:
	vm = m.G2
	vn = m.G2
	vo = *(*int32)(unsafe.Add(a, uint32(vn)))
	*(*int32)(unsafe.Add(a, uint32(vm))) = vo - 8
	vp = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(vp)))
	vq = *(*int32)(unsafe.Add(a, uint32(jX)))
	vr = *(*int32)(unsafe.Add(a, uint32(jX)+4))
	dH = vq
	jY = vr
	goto hb
hj:
	vF = m.G2
	vG = *(*int32)(unsafe.Add(a, uint32(vF)))
	*(*int32)(unsafe.Add(a, uint32(vG))) = f1
	vH = m.G2
	vI = m.G2
	vJ = *(*int32)(unsafe.Add(a, uint32(vI)))
	*(*int32)(unsafe.Add(a, uint32(vH))) = vJ + 4
	vK = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(vK)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = dH
	*(*int32)(unsafe.Add(a, uint32(j2)+4)) = f0
	vL = m.G2
	vM = m.G2
	vN = *(*int32)(unsafe.Add(a, uint32(vM)))
	*(*int32)(unsafe.Add(a, uint32(vL))) = vN + 8
	j3 = 0
	goto T
hc:
	vt = m.G2
	vu = m.G2
	vv = *(*int32)(unsafe.Add(a, uint32(vu)))
	*(*int32)(unsafe.Add(a, uint32(vt))) = vv - 4
	vw = m.G2
	vx = *(*int32)(unsafe.Add(a, uint32(vw)))
	vy = *(*int32)(unsafe.Add(a, uint32(vx)))
	jZ = vy
	goto hd
he:
	vA = *(*int32)(unsafe.Add(a, _consts[48]))
	f0 = vA
	goto hf
hg:
	f1 = 0
	m.StepsLeft = b - 1
	vC = Fn5881(m, f1, f1, dH, f0)
	a = m.M
	b = m.StepsLeft
	vD = m.G1
	if vD == 1 {
		goto hj
	}
	j1 = vC
	goto hh
hi:
	j3 = j1
	goto T
ej:
	*(*int32)(unsafe.Add(a, uint32(D))) = a8
	goto ek
el:
	m.StepsLeft = b - 1
	vR = Fn1948(m, a8, 2)
	a = m.M
	b = m.StepsLeft
	vS = m.G1
	if vS == 1 {
		f = av
		g = b1
		h = aF
		i = A
		j = al
		k = a8
		l = C
		n = H
		o = E
		p = 13
		goto a
	}
	j4 = vR
	goto em
en:
	j5 = *(*int32)(unsafe.Add(a, uint32(al)))
	f2 = j5
	dI = base.B2i32(j5 == 0)
	goto eo
ep:
	if dI != 0 {
		lg = av
		lh = f2
		li = dI
		lj = al
		gH = a8
		lk = C
		goto fc
	}
	j6 = 0
	goto eq
es:
	j7 = 0
	vW = m.G1
	if vW == 2 {
		goto hk
	}
	f8 = A
	b2 = dJ
	f9 = j7
hl:
	v4 = m.G1
	if v4 == 2 {
		goto hm
	}
	ga = j7
hn:
	wb = m.G1
	if wb == 0 {
		goto ho
	}
	dK = f8
hp:
	wd = m.G1
	j8 = 0
	if base.B2i32(wd == j8)|base.B2i32(ga == j8) != 0 {
		goto hq
	}
hr:
	wf = m.G1
	if wf == 0 {
		goto hs
	}
	dL = dK
ht:
	wg = m.G1
	if wg == 0 {
		goto hu
	}
	gb = f9
hv:
	wi = m.G1
	if base.B2i32(wi == 0)|base.B2i32(ga == 1) != 0 {
		goto hw
	}
	kb = dL
hx:
	wl = m.G1
	if wl == 0 {
		goto hy
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	wv = m.G1
	if wv == 1 {
		f = f3
		g = dJ
		h = f4
		i = A
		j = f5
		k = f6
		l = J
		n = H
		o = E
		p = 14
		goto a
	}
	kg = kf
	goto et
hk:
	vX = m.G2
	vY = m.G2
	vZ = *(*int32)(unsafe.Add(a, uint32(vY)))
	*(*int32)(unsafe.Add(a, uint32(vX))) = vZ - 12
	v0 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(v0)))
	v1 = *(*int32)(unsafe.Add(a, uint32(f7)))
	v2 = *(*int32)(unsafe.Add(a, uint32(f7)+4))
	v3 = *(*int32)(unsafe.Add(a, uint32(f7)+8))
	f8 = v1
	b2 = v2
	f9 = v3
	goto hl
V:
	wm = m.G2
	wn = *(*int32)(unsafe.Add(a, uint32(wm)))
	*(*int32)(unsafe.Add(a, uint32(wn))) = ke
	wo = m.G2
	wp = m.G2
	wq = *(*int32)(unsafe.Add(a, uint32(wp)))
	*(*int32)(unsafe.Add(a, uint32(wo))) = wq + 4
	wr = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(wr)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = kc
	*(*int32)(unsafe.Add(a, uint32(gc)+4)) = b2
	*(*int32)(unsafe.Add(a, uint32(gc)+8)) = kd
	ws = m.G2
	wt = m.G2
	wu = *(*int32)(unsafe.Add(a, uint32(wt)))
	*(*int32)(unsafe.Add(a, uint32(ws))) = wu + 12
	kf = 0
	goto U
hm:
	v5 = m.G2
	v6 = m.G2
	v7 = *(*int32)(unsafe.Add(a, uint32(v6)))
	*(*int32)(unsafe.Add(a, uint32(v5))) = v7 - 4
	v8 = m.G2
	v9 = *(*int32)(unsafe.Add(a, uint32(v8)))
	wa = *(*int32)(unsafe.Add(a, uint32(v9)))
	ga = wa
	goto hn
ho:
	if b2 != 0 {
		dL = f8
		goto ht
	}
	wc = *(*int32)(unsafe.Add(a, _consts[29]))
	dK = wc
	goto hp
hq:
	j9 = 0
	m.StepsLeft = b - 1
	Fn2345(m, dK, 16831967, j9)
	a = m.M
	b = m.StepsLeft
	we = m.G1
	if we == 1 {
		kc = dK
		kd = f9
		ke = j9
		goto V
	}
	goto hr
hs:
	base.Wasm_trap_unreachable()
	for {
	}
hu:
	m.StepsLeft = b - 1
	wh = Fn8202(m, b2)
	a = m.M
	b = m.StepsLeft
	gb = wh
	goto hv
hw:
	m.StepsLeft = b - 1
	wj = Fn5919(m, dL, b2, gb)
	a = m.M
	b = m.StepsLeft
	ka = 1
	wk = m.G1
	if wk == ka {
		kc = dL
		kd = gb
		ke = ka
		goto V
	}
	kb = wj
	goto hx
hy:
	kf = kb
	goto U
eu:
	kh = 0
	ki = kh
	kj = kh
	goto ev
ex:
	gd = *(*int32)(unsafe.Add(a, uint32(aG)))
	if gd&8192 == 0 {
		goto hz
	}
	wA = base.B2i32(uint32(int32(uint32(gd)>>15)&127) <= uint32(F))
	if uint32(int32(uint32(gd)>>15)&127) <= uint32(F) {
		cq = aG
		cr = wA
		bi = U
		goto H
	}
	km = aG + 12
hA:
	kn = *(*int32)(unsafe.Add(a, uint32(km+K)))
	aw = kn
	ge = base.B2i32(kn == 0)
	goto ey
hz:
	kl = *(*int32)(unsafe.Add(a, uint32(aG+12)))
	wy = base.B2i32(kl <= F)
	if kl <= F {
		cq = aG
		cr = wy
		bi = U
		goto H
	}
	wz = *(*int32)(unsafe.Add(a, uint32(aG+20)))
	km = wz
	goto hA
ez:
	if ge != 0 {
		goto W
	}
	if aw&3 != 0 {
		goto W
	}
	ko = *(*int32)(unsafe.Add(a, uint32(aw)))
	wC = base.B2i32(ko&31 == 5)
	if ko&31 == 5 {
		dP = aw
		gp = wC
		goto eN
	}
W:
	wD = *(*int32)(unsafe.Add(a, _consts[49]))
	b3 = wD
	goto eA
eB:
	kp = wE
	goto eC
eD:
	wF = m.G1
	if base.B2i32(wF == 0)|base.B2i32(e == 15) != 0 {
		goto hB
	}
	gf = b3
hC:
	wI = m.G1
	if wI == 0 {
		goto hD
	}
hE:
	b4 = gf
	goto eE
hB:
	m.StepsLeft = b - 1
	wG = Fn6292(m, 16842056, 7)
	a = m.M
	b = m.StepsLeft
	wH = m.G1
	if wH == 1 {
		f = aw
		g = F
		h = b3
		i = A
		j = U
		k = K
		l = J
		n = H
		o = E
		p = 15
		goto a
	}
	gf = wG
	goto hC
hD:
	*(*int32)(unsafe.Add(a, _consts[49])) = gf
	goto hE
eF:
	gg = 0
	wK = m.G1
	if wK == 2 {
		goto hF
	}
	dM = aw
	gh = b4
	gi = gg
	gj = gg
	gk = aw
hG:
	wU = m.G1
	wV = m.G1
	if wV == 2 {
		goto hH
	}
	kq = gg
hI:
	if base.B2i32(wU == 0)|base.B2i32(kq == 0) != 0 {
		goto hJ
	}
	ks = dM
hK:
	w4 = m.G1
	if w4 == 0 {
		goto hL
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	xe = m.G1
	if xe == 1 {
		f = aw
		g = F
		h = b4
		i = A
		j = U
		k = K
		l = J
		n = H
		o = E
		p = 16
		goto a
	}
	gl = kt
	goto eG
hF:
	wL = m.G2
	wM = m.G2
	wN = *(*int32)(unsafe.Add(a, uint32(wM)))
	*(*int32)(unsafe.Add(a, uint32(wL))) = wN - 20
	wO = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(wO)))
	wP = *(*int32)(unsafe.Add(a, uint32(b5)))
	wQ = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	wR = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	wS = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	wT = *(*int32)(unsafe.Add(a, uint32(b5)+16))
	dM = wP
	gh = wQ
	gi = wR
	gj = wS
	gk = wT
	goto hG
hM:
	w5 = m.G2
	w6 = *(*int32)(unsafe.Add(a, uint32(w5)))
	*(*int32)(unsafe.Add(a, uint32(w6))) = kr
	w7 = m.G2
	w8 = m.G2
	w9 = *(*int32)(unsafe.Add(a, uint32(w8)))
	*(*int32)(unsafe.Add(a, uint32(w7))) = w9 + 4
	xa = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(xa)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = dM
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = gh
	*(*int32)(unsafe.Add(a, uint32(b6)+8)) = gi
	*(*int32)(unsafe.Add(a, uint32(b6)+12)) = gj
	*(*int32)(unsafe.Add(a, uint32(b6)+16)) = gk
	xb = m.G2
	xc = m.G2
	xd = *(*int32)(unsafe.Add(a, uint32(xc)))
	*(*int32)(unsafe.Add(a, uint32(xb))) = xd + 20
	kt = 0
	goto X
hH:
	wW = m.G2
	wX = m.G2
	wY = *(*int32)(unsafe.Add(a, uint32(wX)))
	*(*int32)(unsafe.Add(a, uint32(wW))) = wY - 4
	wZ = m.G2
	w0 = *(*int32)(unsafe.Add(a, uint32(wZ)))
	w1 = *(*int32)(unsafe.Add(a, uint32(w0)))
	kq = w1
	goto hI
hJ:
	kr = 0
	m.StepsLeft = b - 1
	w2 = Fn6990(m, dM, gh, gi, gj, gk, kr)
	a = m.M
	b = m.StepsLeft
	w3 = m.G1
	if w3 == 1 {
		goto hM
	}
	ks = w2
	goto hK
hL:
	kt = ks
	goto X
eH:
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = gl
	dN = D + 12
	goto eI
eJ:
	gm = 0
	xh = m.G1
	if xh == 2 {
		goto hN
	}
	dO = dN
	kv = gm
hO:
	xo = m.G1
	if xo == 2 {
		goto hP
	}
	kw = gm
hQ:
	xv = m.G1
	if xv == 0 {
		goto hR
	}
	aR = kv
	ky = gm
hS:
	xw = m.G1
	if xw == 0 {
		goto hT
	}
hU:
	xy = m.G1
	kz = 0
	if base.B2i32(xy == kz)|base.B2i32(kw == kz) != 0 {
		goto hV
	}
	gn = aR
hW:
	xB = m.G1
	if xB == 0 {
		goto hX
	}
hY:
	kA = gn
hZ:
	xC = m.G1
	if xC == 0 {
		goto h0
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	xM = m.G1
	if xM == 1 {
		f = dN
		g = F
		h = b4
		i = A
		j = U
		k = K
		l = J
		n = H
		o = E
		p = 17
		goto a
	}
	kD = kC
	goto eK
hN:
	xi = m.G2
	xj = m.G2
	xk = *(*int32)(unsafe.Add(a, uint32(xj)))
	*(*int32)(unsafe.Add(a, uint32(xi))) = xk - 8
	xl = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(xl)))
	xm = *(*int32)(unsafe.Add(a, uint32(ku)))
	xn = *(*int32)(unsafe.Add(a, uint32(ku)+4))
	dO = xm
	kv = xn
	goto hO
h1:
	xD = m.G2
	xE = *(*int32)(unsafe.Add(a, uint32(xD)))
	*(*int32)(unsafe.Add(a, uint32(xE))) = 0
	xF = m.G2
	xG = m.G2
	xH = *(*int32)(unsafe.Add(a, uint32(xG)))
	*(*int32)(unsafe.Add(a, uint32(xF))) = xH + 4
	xI = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(xI)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = dO
	*(*int32)(unsafe.Add(a, uint32(kB)+4)) = aR
	xJ = m.G2
	xK = m.G2
	xL = *(*int32)(unsafe.Add(a, uint32(xK)))
	*(*int32)(unsafe.Add(a, uint32(xJ))) = xL + 8
	kC = 0
	goto Y
hP:
	xp = m.G2
	xq = m.G2
	xr = *(*int32)(unsafe.Add(a, uint32(xq)))
	*(*int32)(unsafe.Add(a, uint32(xp))) = xr - 4
	xs = m.G2
	xt = *(*int32)(unsafe.Add(a, uint32(xs)))
	xu = *(*int32)(unsafe.Add(a, uint32(xt)))
	kw = xu
	goto hQ
hR:
	kx = *(*int32)(unsafe.Add(a, uint32(dO)))
	aR = kx
	ky = base.B2i32(kx == 0)
	goto hS
hT:
	if ky != 0 {
		goto Z
	}
	if aR&3 != 0 {
		goto Z
	}
	xx = *(*int32)(unsafe.Add(a, uint32(aR)))
	if xx&31 == 5 {
		kA = aR
		goto hZ
	}
Z:
	goto hU
hV:
	m.StepsLeft = b - 1
	xz = Fn4447(m, aR, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	xA = m.G1
	if xA == 1 {
		goto h1
	}
	gn = xz
	goto hW
hX:
	*(*int32)(unsafe.Add(a, uint32(dO))) = gn
	goto hY
h0:
	kC = kA
	goto Y
eL:
	xO = *(*int32)(unsafe.Add(a, uint32(D)+12))
	kE = xO
	goto eM
eO:
	dQ = 0
	xQ = m.G1
	if xQ == 2 {
		goto h2
	}
	L = dP
	kF = dQ
	kG = dQ
	b7 = dQ
h3:
	xZ = m.G1
	if xZ == 2 {
		goto h4
	}
	a9 = dQ
h5:
	x6 = m.G1
	if x6 == 0 {
		goto h6
	}
	dS = kF
	gq = kG
h7:
	x8 = m.G1
	if dS != 0 {
		goto h8
	}
	kJ = 1
h9:
	gr = 0
	x9 = m.G1
	if base.B2i32(x9 == gr)|base.B2i32(a9 == gr) != 0 {
		goto ia
	}
	kK = gr
ib:
	if kK != 0 {
		goto ic
	}
	am = gq
id:
	yc = m.G1
	if yc != 0 {
		goto ie
	}
	dT = base.B2i32(am&-3 == 0)
ig:
	yd = m.G1
	if yd == 0 {
		goto ih
	}
	b8 = dT
	gs = b7
ii:
	ye = m.G1
	if base.B2i32(ye == 0)|base.B2i32(a9 == 1) != 0 {
		goto ij
	}
	b9 = gs
ik:
	yh = m.G1
	if yh == 0 {
		goto il
	}
	dV = b8
	dW = am
im:
	yk = m.G1
	if base.B2i32(yk == 0)|base.B2i32(a9 == 2) != 0 {
		goto in
	}
	kO = L
io:
	aS = kO
	ba = dV
	bb = dW
	bc = b9
o:
	yn = m.G1
	if base.B2i32(yn == 0)|base.B2i32(a9 == 3) != 0 {
		goto ip
	}
	dX = aS
iq:
	yq = m.G1
	if base.B2i32(yq == 0)|base.B2i32(a9 == 4) != 0 {
		goto ir
	}
	kP = dX
is:
	yt = m.G1
	if yt == 0 {
		goto it
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	yD = m.G1
	if yD == 1 {
		f = dP
		g = F
		h = gp
		i = A
		j = U
		k = K
		l = J
		n = H
		o = E
		p = 18
		goto a
	}
	bd = kQ
	goto eP
h2:
	xR = m.G2
	xS = m.G2
	xT = *(*int32)(unsafe.Add(a, uint32(xS)))
	*(*int32)(unsafe.Add(a, uint32(xR))) = xT - 16
	xU = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(xU)))
	xV = *(*int32)(unsafe.Add(a, uint32(dR)))
	xW = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	xX = *(*int32)(unsafe.Add(a, uint32(dR)+12))
	xY = *(*int32)(unsafe.Add(a, uint32(dR)+8))
	L = xV
	kF = xW
	kG = xY
	b7 = xX
	goto h3
h:
	yu = m.G2
	yv = *(*int32)(unsafe.Add(a, uint32(yu)))
	*(*int32)(unsafe.Add(a, uint32(yv))) = ce
	yw = m.G2
	yx = m.G2
	yy = *(*int32)(unsafe.Add(a, uint32(yx)))
	*(*int32)(unsafe.Add(a, uint32(yw))) = yy + 4
	yz = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(yz)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = ca
	*(*int32)(unsafe.Add(a, uint32(dY)+4)) = cb
	*(*int32)(unsafe.Add(a, uint32(dY)+8)) = cc
	*(*int32)(unsafe.Add(a, uint32(dY)+12)) = cd
	yA = m.G2
	yB = m.G2
	yC = *(*int32)(unsafe.Add(a, uint32(yB)))
	*(*int32)(unsafe.Add(a, uint32(yA))) = yC + 16
	kQ = 0
	goto aa
h4:
	x0 = m.G2
	x1 = m.G2
	x2 = *(*int32)(unsafe.Add(a, uint32(x1)))
	*(*int32)(unsafe.Add(a, uint32(x0))) = x2 - 4
	x3 = m.G2
	x4 = *(*int32)(unsafe.Add(a, uint32(x3)))
	x5 = *(*int32)(unsafe.Add(a, uint32(x4)))
	a9 = x5
	goto h5
h6:
	x7 = *(*int32)(unsafe.Add(a, uint32(L)))
	kH = 127
	kI = int32(uint32(x7)>>22) & kH
	dS = base.B2i32(kI != kH)
	gq = kI
	goto h7
h8:
	kJ = x8
	goto h9
ia:
	kK = kJ
	goto ib
ic:
	m.StepsLeft = b - 1
	ya = Fn1919(m, L)
	a = m.M
	b = m.StepsLeft
	yb = m.G1
	if yb == 1 {
		ca = L
		cb = dS
		cc = gq
		cd = b7
		ce = 0
		goto h
	}
	am = ya
	goto id
ie:
	dT = dS
	goto ig
ih:
	if dT != 0 {
		aS = L
		ba = dT
		bb = am
		bc = b7
		goto o
	}
	dU = *(*int32)(unsafe.Add(a, _consts[47]))
	if dU == am {
		aS = L
		ba = dU
		bb = am
		bc = b7
		goto o
	}
	m.StepsLeft = b - 1
	kL = Fn1972(m)
	a = m.M
	b = m.StepsLeft
	kM = base.B2i32(kL == 0)
	if kL == 0 {
		aS = L
		ba = dU
		bb = am
		bc = kM
		goto o
	}
	b8 = dU
	gs = kM
	goto ii
ij:
	m.StepsLeft = b - 1
	yf = Fn5896(m, L)
	a = m.M
	b = m.StepsLeft
	kN = 1
	yg = m.G1
	if yg == kN {
		ca = L
		cb = b8
		cc = am
		cd = gs
		ce = kN
		goto h
	}
	b9 = yf
	goto ik
il:
	if b9 != 0 {
		aS = L
		ba = b8
		bb = am
		bc = b9
		goto o
	}
	m.StepsLeft = b - 1
	yi = Fn1926(m, am)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	yj = Fn1926(m, b8)
	a = m.M
	b = m.StepsLeft
	dV = yj
	dW = yi
	goto im
in:
	m.StepsLeft = b - 1
	yl = Fn5920(m, L, dW, dV)
	a = m.M
	b = m.StepsLeft
	ym = m.G1
	if ym == 1 {
		ca = L
		cb = dV
		cc = dW
		cd = b9
		ce = 2
		goto h
	}
	kO = yl
	goto io
ip:
	m.StepsLeft = b - 1
	yo = Fn2636(m, aS)
	a = m.M
	b = m.StepsLeft
	yp = m.G1
	if yp == 1 {
		ca = aS
		cb = ba
		cc = bb
		cd = bc
		ce = 3
		goto h
	}
	dX = yo
	goto iq
ir:
	m.StepsLeft = b - 1
	yr = Fn5926(m, dX)
	a = m.M
	b = m.StepsLeft
	ys = m.G1
	if ys == 1 {
		ca = dX
		cb = ba
		cc = bb
		cd = bc
		ce = 4
		goto h
	}
	kP = yr
	goto is
it:
	kQ = kP
	goto aa
eQ:
	yF = *(*int32)(unsafe.Add(a, uint32(bd+12)))
	dZ = base.B2i32(yF == 0)
	goto eR
eS:
	if dZ != 0 {
		gE = dZ
		d8 = bd
		d9 = U
		goto G
	}
	yH = *(*int32)(unsafe.Add(a, uint32(D)))
	an = yH
	goto eT
eU:
	kR = 0
	yJ = m.G1
	if yJ == 2 {
		goto iu
	}
	cg = A
	ao = bd
	aT = an
	gt = H
	kS = kR
iv:
	yT = m.G1
	if yT == 2 {
		goto iw
	}
	be = kR
ix:
	y0 = m.G1
	if y0 == 0 {
		goto iy
	}
	d0 = kS
iz:
	y3 = m.G1
	if y3|gt == 0 {
		goto iA
	}
	gu = gt
iB:
	y4 = m.G1
	kX = 0
	if base.B2i32(y4 == kX)|base.B2i32(be == kX) != 0 {
		goto iC
	}
	kY = cg
iD:
	y7 = m.G1
	if y7 == 0 {
		goto s
	}
	bf = kY
	kZ = gu
iE:
	y8 = m.G1
	if y8 == 0 {
		goto iF
	}
	bg = kZ
iG:
	za = m.G1
	if base.B2i32(za == 0)|base.B2i32(be == 1) != 0 {
		goto iH
	}
iI:
	zc = m.G1
	if base.B2i32(zc == 0)|base.B2i32(be == 2) != 0 {
		goto iJ
	}
	d1 = ao
iK:
	zf = m.G1
	zg = m.G1
	if zg != 0 {
		goto iL
	}
	zh = int32(*(*uint8)(unsafe.Add(a, uint32(bg+d0-1))))
	k1 = base.B2i32(zh == 47)
iM:
	if k1 != 0 {
		goto iN
	}
	k2 = 1
iO:
	if k2 != 0 {
		goto iP
	}
iQ:
	zl = m.G1
	if base.B2i32(zl == 0)|base.B2i32(be == 4) != 0 {
		goto iR
	}
s:
	zx = m.G1
	if zx == 1 {
		f = an
		g = F
		h = bd
		i = A
		j = U
		k = K
		l = J
		n = H
		o = E
		p = 19
		goto a
	}
	goto eV
iu:
	yK = m.G2
	yL = m.G2
	yM = *(*int32)(unsafe.Add(a, uint32(yL)))
	*(*int32)(unsafe.Add(a, uint32(yK))) = yM - 20
	yN = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(yN)))
	yO = *(*int32)(unsafe.Add(a, uint32(cf)))
	yP = *(*int32)(unsafe.Add(a, uint32(cf)+8))
	yQ = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	yR = *(*int32)(unsafe.Add(a, uint32(cf)+16))
	yS = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	cg = yO
	ao = yS
	aT = yP
	gt = yQ
	kS = yR
	goto iv
i:
	zo = m.G2
	zp = *(*int32)(unsafe.Add(a, uint32(zo)))
	*(*int32)(unsafe.Add(a, uint32(zp))) = ck
	zq = m.G2
	zr = m.G2
	zs = *(*int32)(unsafe.Add(a, uint32(zr)))
	*(*int32)(unsafe.Add(a, uint32(zq))) = zs + 4
	zt = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(zt)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = ch
	*(*int32)(unsafe.Add(a, uint32(cl)+4)) = ci
	*(*int32)(unsafe.Add(a, uint32(cl)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(cl)+12)) = cj
	*(*int32)(unsafe.Add(a, uint32(cl)+16)) = d0
	zu = m.G2
	zv = m.G2
	zw = *(*int32)(unsafe.Add(a, uint32(zv)))
	*(*int32)(unsafe.Add(a, uint32(zu))) = zw + 20
	goto s
iw:
	yU = m.G2
	yV = m.G2
	yW = *(*int32)(unsafe.Add(a, uint32(yV)))
	*(*int32)(unsafe.Add(a, uint32(yU))) = yW - 4
	yX = m.G2
	yY = *(*int32)(unsafe.Add(a, uint32(yX)))
	yZ = *(*int32)(unsafe.Add(a, uint32(yY)))
	be = yZ
	goto ix
iy:
	kT = ao + 16
	y1 = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+1)))
	if y1&32 != 0 {
		goto iS
	}
	kU = kT
iT:
	d0 = kU
	goto iz
iS:
	y2 = *(*int32)(unsafe.Add(a, uint32(kT)))
	kU = y2
	goto iT
iA:
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(d0))))
	kW = base.B2i32(kV != 126)
	if kV != 126 {
		bf = cg
		kZ = kW
		goto iE
	}
	gu = kW
	goto iB
iC:
	gv = 0
	m.StepsLeft = b - 1
	y5 = Fn2654(m, cg, ao, gv, gv, aT)
	a = m.M
	b = m.StepsLeft
	y6 = m.G1
	if y6 == 1 {
		ch = cg
		ci = ao
		cj = gu
		ck = gv
		goto i
	}
	kY = y5
	goto iD
iF:
	y9 = *(*int32)(unsafe.Add(a, uint32(ao+12)))
	bg = y9
	goto iG
iH:
	m.StepsLeft = b - 1
	Fn5915(m, aT, 0)
	a = m.M
	b = m.StepsLeft
	k0 = 1
	zb = m.G1
	if zb == k0 {
		ch = bf
		ci = ao
		cj = bg
		ck = k0
		goto i
	}
	goto iI
iJ:
	m.StepsLeft = b - 1
	zd = Fn5988(m, aT, ao)
	a = m.M
	b = m.StepsLeft
	ze = m.G1
	if ze == 1 {
		ch = bf
		ci = ao
		cj = bg
		ck = 2
		goto i
	}
	d1 = zd
	goto iK
iL:
	k1 = d1
	goto iM
iN:
	k2 = zf
	goto iO
iP:
	zi = m.G1
	if base.B2i32(zi == 0)|base.B2i32(be == 3) != 0 {
		goto iU
	}
iV:
	goto iQ
iU:
	k3 = 1
	m.StepsLeft = b - 1
	zj = Fn5919(m, aT, 16923300, k3)
	a = m.M
	b = m.StepsLeft
	zk = m.G1
	if zk == k3 {
		ch = bf
		ci = d1
		cj = bg
		ck = 3
		goto i
	}
	goto iV
iR:
	m.StepsLeft = b - 1
	zm = Fn5988(m, aT, bf)
	a = m.M
	b = m.StepsLeft
	zn = m.G1
	if zn == 1 {
		ch = bf
		ci = d1
		cj = bg
		ck = 4
		goto i
	}
	goto s
eW:
	k4 = an + 16
	zz = int32(*(*uint8)(unsafe.Add(a, uint32(an)+1)))
	if zz&32 != 0 {
		goto iW
	}
	k5 = k4
iX:
	d2 = k5
	goto eX
iW:
	zA = *(*int32)(unsafe.Add(a, uint32(k4)))
	k5 = zA
	goto iX
eY:
	m.StepsLeft = b - 1
	zC = Fn2668(m, d2)
	a = m.M
	b = m.StepsLeft
	zD = m.G1
	if zD == 1 {
		f = an
		g = F
		h = d2
		i = A
		j = U
		k = K
		l = J
		n = H
		o = E
		p = 20
		goto a
	}
	d3 = zC
	goto eZ
e0:
	k6 = base.B2i32(d3 == 0)
	if d3 == 0 {
		gE = an
		d8 = k6
		d9 = U
		goto G
	}
	zF = *(*int32)(unsafe.Add(a, uint32(aj)))
	gw = k6
	d4 = zF
	goto e1
e2:
	k7 = 0
	zH = m.G1
	if zH == 2 {
		goto iY
	}
	V = an
	aU = d4
	gy = k7
iZ:
	zP = m.G1
	if zP == 2 {
		goto i0
	}
	bh = k7
i1:
	zW = m.G1
	k8 = 0
	if base.B2i32(zW == k8)|base.B2i32(bh == k8) != 0 {
		goto i2
	}
	gz = gy
i3:
	zZ = m.G1
	if zZ|gz&-3 == 0 {
		goto i4
	}
	d5 = gz
i5:
	z1 = m.G1
	if base.B2i32(z1 == 0)|base.B2i32(bh == 1) != 0 {
		goto i6
	}
	la = d5
i7:
	z4 = m.G1
	if z4 == 0 {
		goto i8
	}
	d6 = la
i9:
	z6 = m.G1
	if base.B2i32(z6 == 0)|base.B2i32(bh == 2) != 0 {
		goto ja
	}
	lb = d6
jb:
	z9 = m.G1
	if z9 == 0 {
		goto jc
	}
	cm = aU
	d7 = lb
jd:
	Aa = m.G1
	if Aa == 0 {
		goto je
	}
jf:
	Ab = m.G1
	if base.B2i32(Ab == 0)|base.B2i32(bh == 3) != 0 {
		goto jg
	}
t:
	Ad = m.G1
	if Ad != 0 {
		goto jh
	}
	gB = base.B2i32(V == 0)
ji:
	Ae = m.G1
	if Ae == 0 {
		goto jj
	}
jk:
	Ag = m.G1
	if base.B2i32(Ag == 0)|base.B2i32(bh == 4) != 0 {
		goto jl
	}
p:
	Ai = m.G1
	if Ai == 0 {
		goto jm
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	As = m.G1
	if As == 1 {
		f = an
		g = F
		h = gw
		i = A
		j = d4
		k = K
		l = J
		n = H
		o = E
		p = 21
		goto a
	}
	gD = lc
	goto e3
iY:
	zI = m.G2
	zJ = m.G2
	zK = *(*int32)(unsafe.Add(a, uint32(zJ)))
	*(*int32)(unsafe.Add(a, uint32(zI))) = zK - 12
	zL = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(zL)))
	zM = *(*int32)(unsafe.Add(a, uint32(gx)))
	zN = *(*int32)(unsafe.Add(a, uint32(gx)+8))
	zO = *(*int32)(unsafe.Add(a, uint32(gx)+4))
	V = zM
	aU = zO
	gy = zN
	goto iZ
j:
	Aj = m.G2
	Ak = *(*int32)(unsafe.Add(a, uint32(Aj)))
	*(*int32)(unsafe.Add(a, uint32(Ak))) = cp
	Al = m.G2
	Am = m.G2
	An = *(*int32)(unsafe.Add(a, uint32(Am)))
	*(*int32)(unsafe.Add(a, uint32(Al))) = An + 4
	Ao = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(Ao)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = V
	*(*int32)(unsafe.Add(a, uint32(gC)+4)) = cn
	*(*int32)(unsafe.Add(a, uint32(gC)+8)) = co
	Ap = m.G2
	Aq = m.G2
	Ar = *(*int32)(unsafe.Add(a, uint32(Aq)))
	*(*int32)(unsafe.Add(a, uint32(Ap))) = Ar + 12
	lc = 0
	goto ab
i0:
	zQ = m.G2
	zR = m.G2
	zS = *(*int32)(unsafe.Add(a, uint32(zR)))
	*(*int32)(unsafe.Add(a, uint32(zQ))) = zS - 4
	zT = m.G2
	zU = *(*int32)(unsafe.Add(a, uint32(zT)))
	zV = *(*int32)(unsafe.Add(a, uint32(zU)))
	bh = zV
	goto i1
i2:
	m.StepsLeft = b - 1
	zX = Fn1919(m, aU)
	a = m.M
	b = m.StepsLeft
	zY = m.G1
	if zY == 1 {
		cn = aU
		co = gy
		cp = 0
		goto j
	}
	gz = zX
	goto i3
i4:
	z0 = *(*int32)(unsafe.Add(a, _consts[47]))
	d5 = z0
	goto i5
i6:
	m.StepsLeft = b - 1
	z2 = Fn1948(m, V, d5)
	a = m.M
	b = m.StepsLeft
	k9 = 1
	z3 = m.G1
	if z3 == k9 {
		cn = aU
		co = d5
		cp = k9
		goto j
	}
	la = z2
	goto i7
i8:
	z5 = *(*int32)(unsafe.Add(a, uint32(V+12)))
	d6 = z5
	goto i9
ja:
	m.StepsLeft = b - 1
	z7 = Fn5882(m, V, d6)
	a = m.M
	b = m.StepsLeft
	z8 = m.G1
	if z8 == 1 {
		cn = aU
		co = d6
		cp = 2
		goto j
	}
	lb = z7
	goto jb
jc:
	m.StepsLeft = b - 1
	gA = Fn4410(m, aU)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(V+4))) = gA
	cm = gA
	d7 = base.B2i32(gA == 0)
	goto jd
je:
	if d7 != 0 {
		goto t
	}
	if cm&3 != 0 {
		goto t
	}
	goto jf
jg:
	m.StepsLeft = b - 1
	Fn2819(m, V, cm)
	a = m.M
	b = m.StepsLeft
	Ac = m.G1
	if Ac == 1 {
		cn = cm
		co = d7
		cp = 3
		goto j
	}
	goto t
jh:
	gB = cm
	goto ji
jj:
	if gB != 0 {
		goto p
	}
	if V&3 != 0 {
		goto p
	}
	Af = int32(*(*uint8)(unsafe.Add(a, uint32(V)+1)))
	if Af&8 != 0 {
		goto p
	}
	goto jk
jl:
	m.StepsLeft = b - 1
	Fn6784(m, V)
	a = m.M
	b = m.StepsLeft
	Ah = m.G1
	if Ah == 1 {
		cn = gB
		co = d7
		cp = 4
		goto j
	}
	goto p
jm:
	lc = V
	goto ab
e4:
	*(*int32)(unsafe.Add(a, uint32(aj))) = gD
	aV = J + 1
	goto e
e5:
	Av = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aG = Av
	F = F + 1
	kk = d8
	U = d9
	K = K + 4
	goto ew
e6:
	m.StepsLeft = b - 1
	Fn5915(m, A, E)
	a = m.M
	b = m.StepsLeft
	Ax = m.G1
	if Ax == 1 {
		f = cq
		g = F
		h = cr
		i = A
		j = bi
		k = K
		l = J
		n = H
		o = E
		p = 22
		goto a
	}
	goto e7
e8:
	gF = J + 1
	gG = *(*int32)(unsafe.Add(a, uint32(gF<<2+bi)))
	if gG != 0 {
		f3 = cq
		dJ = gG
		f4 = cr
		f5 = bi
		f6 = K
		J = gF
		goto er
	}
	ld = gG
	le = gF
	goto e9
fa:
	AA = *(*int32)(unsafe.Add(a, uint32(D)))
	lf = AA
	goto fb
fd:
	gI = li
	goto fe
ff:
	m.StepsLeft = b - 1
	AD = Fn5882(m, gH, 0)
	a = m.M
	b = m.StepsLeft
	AE = m.G1
	if AE == 1 {
		f = lg
		g = lh
		h = gI
		i = A
		j = lj
		k = gH
		l = lk
		n = H
		o = E
		p = 23
		goto a
	}
	goto fg
fh:
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = D + 4
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = D
	goto fi
fj:
	m.G0 = D + 16
	ll = aV
	goto I
bx:
	if P != 0 {
		ad = aa
		ax = bM
		aH = ai
		aI = bL
		goto l
	}
	AS = base.B2i32(W == 1)
	if W == 1 {
		ad = aa
		ax = AS
		aH = ai
		aI = bL
		goto l
	}
	gJ = *(*int32)(unsafe.Add(a, _consts[40]))
	lm = *(*int32)(unsafe.Add(a, uint32(gJ+248)))
	AT = base.B2i32(lm == 0)
	if lm == 0 {
		ad = aa
		ax = AT
		aH = ai
		aI = gJ
		goto l
	}
	ln = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ln
	cs = ln
	ct = gJ
	goto by
bz:
	lo = AU
	goto bA
bB:
	AV = m.G1
	if base.B2i32(AV == 0)|base.B2i32(q == 14) != 0 {
		goto jn
	}
	cv = cs
jo:
	Bq = m.G1
	if Bq == 0 {
		goto jp
	}
jq:
	Br = m.G1
	if base.B2i32(Br == 0)|base.B2i32(q == 15) != 0 {
		goto jr
	}
	lx = ai
js:
	ea = cv
	ly = lx
	goto bC
jn:
	lp = 0
	AW = m.G1
	if AW == 2 {
		goto jt
	}
	cu = cs
	lr = lp
ju:
	A3 = m.G1
	if A3 == 2 {
		goto jv
	}
	ls = lp
jw:
	Ba = m.G1
	if Ba == 0 {
		goto jx
	}
	gK = lr
jy:
	Bc = m.G1
	lt = 0
	if base.B2i32(Bc == lt)|base.B2i32(ls == lt) != 0 {
		goto jz
	}
	lu = cu
jA:
	Bf = m.G1
	if Bf == 0 {
		goto jB
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	Bp = m.G1
	if Bp == 1 {
		s = aa
		t = W
		u = c
		v = cs
		w = P
		x = ai
		y = ct
		z = 14
		goto b
	}
	cv = lw
	goto jo
jt:
	AX = m.G2
	AY = m.G2
	AZ = *(*int32)(unsafe.Add(a, uint32(AY)))
	*(*int32)(unsafe.Add(a, uint32(AX))) = AZ - 8
	A0 = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(A0)))
	A1 = *(*int32)(unsafe.Add(a, uint32(lq)))
	A2 = *(*int32)(unsafe.Add(a, uint32(lq)+4))
	cu = A1
	lr = A2
	goto ju
jC:
	Bg = m.G2
	Bh = *(*int32)(unsafe.Add(a, uint32(Bg)))
	*(*int32)(unsafe.Add(a, uint32(Bh))) = 0
	Bi = m.G2
	Bj = m.G2
	Bk = *(*int32)(unsafe.Add(a, uint32(Bj)))
	*(*int32)(unsafe.Add(a, uint32(Bi))) = Bk + 4
	Bl = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(Bl)))
	*(*int32)(unsafe.Add(a, uint32(lv))) = cu
	*(*int32)(unsafe.Add(a, uint32(lv)+4)) = gK
	Bm = m.G2
	Bn = m.G2
	Bo = *(*int32)(unsafe.Add(a, uint32(Bn)))
	*(*int32)(unsafe.Add(a, uint32(Bm))) = Bo + 8
	lw = 0
	goto ac
jv:
	A4 = m.G2
	A5 = m.G2
	A6 = *(*int32)(unsafe.Add(a, uint32(A5)))
	*(*int32)(unsafe.Add(a, uint32(A4))) = A6 - 4
	A7 = m.G2
	A8 = *(*int32)(unsafe.Add(a, uint32(A7)))
	A9 = *(*int32)(unsafe.Add(a, uint32(A8)))
	ls = A9
	goto jw
jx:
	m.StepsLeft = b - 1
	Bb = Fn4410(m, cu)
	a = m.M
	b = m.StepsLeft
	gK = Bb
	goto jy
jz:
	m.StepsLeft = b - 1
	Bd = Fn5911(m, gK, cu)
	a = m.M
	b = m.StepsLeft
	Be = m.G1
	if Be == 1 {
		goto jC
	}
	lu = Bd
	goto jA
jB:
	lw = lu
	goto ac
jp:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cv
	goto jq
jr:
	m.StepsLeft = b - 1
	Bs = Fn5919(m, cv, 16825108, 3)
	a = m.M
	b = m.StepsLeft
	Bt = m.G1
	if Bt == 1 {
		s = aa
		t = W
		u = c
		v = cv
		w = P
		x = ai
		y = ct
		z = 15
		goto b
	}
	lx = Bs
	goto js
bD:
	lz = ea + 16
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(ea)+1)))
	Bv = base.B2i32(lA&32 == 0)
	if lA&32 == 0 {
		goto jD
	}
	Bw = *(*int32)(unsafe.Add(a, uint32(lz)))
	lB = Bw
jE:
	gL = Bv
	aW = lB
	bj = ct + 236
	goto bE
jD:
	lB = lz
	goto jE
bF:
	m.StepsLeft = b - 1
	By = Fn5818(m, bj, aW, 0)
	a = m.M
	b = m.StepsLeft
	Bz = m.G1
	if Bz == 1 {
		s = aa
		t = W
		u = c
		v = gL
		w = P
		x = aW
		y = bj
		z = 16
		goto b
	}
	eb = By
	goto bG
bH:
	lC = base.B2i32(eb == 0)
	if eb == 0 {
		ad = aa
		ax = lC
		aH = aW
		aI = bj
		goto l
	}
	gM = lC
	goto bI
bJ:
	gN = 0
	BC = m.G1
	if BC == 2 {
		goto jF
	}
	cw = aW
	lD = gN
	lE = gN
jG:
	BK = m.G1
	if BK == 2 {
		goto jH
	}
	lF = gN
jI:
	BR = m.G1
	if BR == 0 {
		goto jJ
	}
	gP = lD
	gQ = lE
jK:
	BU = m.G1
	lG = 0
	if base.B2i32(BU == lG)|base.B2i32(lF == lG) != 0 {
		goto jL
	}
	lH = cw
jM:
	BX = m.G1
	if BX == 0 {
		goto jN
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	B7 = m.G1
	if B7 == 1 {
		s = aa
		t = W
		u = c
		v = gM
		w = P
		x = aW
		y = bj
		z = 17
		goto b
	}
	gS = lI
	goto bK
jF:
	BD = m.G2
	BE = m.G2
	BF = *(*int32)(unsafe.Add(a, uint32(BE)))
	*(*int32)(unsafe.Add(a, uint32(BD))) = BF - 12
	BG = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(BG)))
	BH = *(*int32)(unsafe.Add(a, uint32(gO)))
	BI = *(*int32)(unsafe.Add(a, uint32(gO)+4))
	BJ = *(*int32)(unsafe.Add(a, uint32(gO)+8))
	cw = BH
	lD = BJ
	lE = BI
	goto jG
jO:
	BY = m.G2
	BZ = *(*int32)(unsafe.Add(a, uint32(BY)))
	*(*int32)(unsafe.Add(a, uint32(BZ))) = 0
	B0 = m.G2
	B1 = m.G2
	B2 = *(*int32)(unsafe.Add(a, uint32(B1)))
	*(*int32)(unsafe.Add(a, uint32(B0))) = B2 + 4
	B3 = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(B3)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = cw
	*(*int32)(unsafe.Add(a, uint32(gR)+4)) = gQ
	*(*int32)(unsafe.Add(a, uint32(gR)+8)) = gP
	B4 = m.G2
	B5 = m.G2
	B6 = *(*int32)(unsafe.Add(a, uint32(B5)))
	*(*int32)(unsafe.Add(a, uint32(B4))) = B6 + 12
	lI = 0
	goto ad
jH:
	BL = m.G2
	BM = m.G2
	BN = *(*int32)(unsafe.Add(a, uint32(BM)))
	*(*int32)(unsafe.Add(a, uint32(BL))) = BN - 4
	BO = m.G2
	BP = *(*int32)(unsafe.Add(a, uint32(BO)))
	BQ = *(*int32)(unsafe.Add(a, uint32(BP)))
	lF = BQ
	goto jI
jJ:
	m.StepsLeft = b - 1
	BS = Fn8202(m, cw)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	BT = Fn1967(m)
	a = m.M
	b = m.StepsLeft
	gP = BS
	gQ = BT
	goto jK
jL:
	m.StepsLeft = b - 1
	BV = Fn5921(m, cw, gP, gQ)
	a = m.M
	b = m.StepsLeft
	BW = m.G1
	if BW == 1 {
		goto jO
	}
	lH = BV
	goto jM
jN:
	lI = lH
	goto ad
bL:
	*(*int32)(unsafe.Add(a, uint32(c))) = gS
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 4
	G = 115
	goto c
bM:
	switch W {
	case 0:
	case 1:
		cx = W
		ee = c
		lO = ax
		lP = P
		goto bT
	default:
		gY = W
		gZ = c
		g0 = ax
		ed = P
		goto bQ
	}
	if P != 0 {
		g5 = ad
		g6 = W
		ej = c
		ek = ax
		el = P
		g7 = aH
		g8 = aI
		goto w
	}
	gT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	lJ = gT + 16
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(gT)+1)))
	Ca = base.B2i32(lK&32 == 0)
	if lK&32 == 0 {
		goto jP
	}
	Cb = *(*int32)(unsafe.Add(a, uint32(lJ)))
	lL = Cb
jQ:
	ec = lL
	gU = Ca
	gV = gT
	goto bN
jP:
	lL = lJ
	goto jQ
bO:
	gW = 0
	lM = 1
	m.StepsLeft = b - 1
	Cd = m.T0[aq].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, ad, ec, gW, gW, lM, gW)
	a = m.M
	b = m.StepsLeft
	Ce = m.G1
	if Ce == lM {
		s = ad
		t = ec
		u = gU
		v = ax
		w = gV
		x = aH
		y = aI
		z = 18
		goto b
	}
	gX = Cd
	goto bP
bR:
	lN = Cg
	goto bS
bU:
	g1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	lQ = g1 + 16
	Ci = *(*int32)(unsafe.Add(a, uint32(g1+12)))
	Cj = int32(*(*uint8)(unsafe.Add(a, uint32(g1)+1)))
	if Cj&32 != 0 {
		goto jR
	}
	g2 = lQ
jS:
	g3 = Ci
jT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g3 == 0 {
		goto jU
	}
	lR = g3 - 1
	lS = lR + g2
	Cl = int32(*(*uint8)(unsafe.Add(a, uint32(lS))))
	if Cl != 46 {
		g3 = lR
		goto jT
	}
	lT = lS
jV:
	ef = lT
	eg = g2
	eh = d + 8
	ei = base.B2i32(cx == 1)
	goto bV
jR:
	Ck = *(*int32)(unsafe.Add(a, uint32(lQ)))
	g2 = Ck
	goto jS
jU:
	lT = 0
	goto jV
bW:
	lU = 1
	m.StepsLeft = b - 1
	Cn = m.T0[aq].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, ad, eg, ef, ei, lU, eh)
	a = m.M
	b = m.StepsLeft
	Co = m.G1
	if Co == lU {
		s = ad
		t = cx
		u = ee
		v = ef
		w = eg
		x = eh
		y = ei
		z = 19
		goto b
	}
	g4 = Cn
	goto bX
bY:
	if g4 != 0 {
		goto jW
	}
jX:
	Cr = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(ee))) = Cr
jY:
	if 1 < uint32(cx) {
		goto jZ
	}
	lV = 114
j0:
	G = lV
	goto c
jW:
	Cq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if Cq == 0 {
		goto jY
	}
	goto jX
jZ:
	lV = 115
	goto j0
bZ:
	lW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	em = base.B2i32(lW == 0)
	g9 = lW
	goto b0
b1:
	lX = Ct
	goto b2
b3:
	Cu = m.G1
	if base.B2i32(Cu == 0)|base.B2i32(q == 20) != 0 {
		goto j1
	}
	l8 = em
j2:
	C1 = m.G1
	if C1 == 0 {
		goto j3
	}
j4:
	goto b4
j1:
	ha = 0
	Cv = m.G1
	if Cv == 2 {
		goto j5
	}
	cy = g9
	lY = ha
	lZ = ha
j6:
	CD = m.G1
	if CD == 2 {
		goto j7
	}
	l4 = ha
j8:
	CK = m.G1
	if CK == 0 {
		goto j9
	}
	hc = lY
	hd = lZ
ka:
	CN = m.G1
	l5 = 0
	if base.B2i32(CN == l5)|base.B2i32(l4 == l5) != 0 {
		goto kb
	}
	l6 = cy
kc:
	CQ = m.G1
	if CQ == 0 {
		goto kd
	}
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	C0 = m.G1
	if C0 == 1 {
		s = em
		t = g9
		u = ej
		v = ek
		w = el
		x = g7
		y = g8
		z = 20
		goto b
	}
	l8 = l7
	goto j2
j5:
	Cw = m.G2
	Cx = m.G2
	Cy = *(*int32)(unsafe.Add(a, uint32(Cx)))
	*(*int32)(unsafe.Add(a, uint32(Cw))) = Cy - 12
	Cz = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(Cz)))
	CA = *(*int32)(unsafe.Add(a, uint32(hb)))
	CB = *(*int32)(unsafe.Add(a, uint32(hb)+4))
	CC = *(*int32)(unsafe.Add(a, uint32(hb)+8))
	cy = CA
	lY = CC
	lZ = CB
	goto j6
ke:
	CR = m.G2
	CS = *(*int32)(unsafe.Add(a, uint32(CR)))
	*(*int32)(unsafe.Add(a, uint32(CS))) = 0
	CT = m.G2
	CU = m.G2
	CV = *(*int32)(unsafe.Add(a, uint32(CU)))
	*(*int32)(unsafe.Add(a, uint32(CT))) = CV + 4
	CW = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(CW)))
	*(*int32)(unsafe.Add(a, uint32(he))) = cy
	*(*int32)(unsafe.Add(a, uint32(he)+4)) = hd
	*(*int32)(unsafe.Add(a, uint32(he)+8)) = hc
	CX = m.G2
	CY = m.G2
	CZ = *(*int32)(unsafe.Add(a, uint32(CY)))
	*(*int32)(unsafe.Add(a, uint32(CX))) = CZ + 12
	l7 = 0
	goto ae
j7:
	CE = m.G2
	CF = m.G2
	CG = *(*int32)(unsafe.Add(a, uint32(CF)))
	*(*int32)(unsafe.Add(a, uint32(CE))) = CG - 4
	CH = m.G2
	CI = *(*int32)(unsafe.Add(a, uint32(CH)))
	CJ = *(*int32)(unsafe.Add(a, uint32(CI)))
	l4 = CJ
	goto j8
j9:
	m.StepsLeft = b - 1
	CL = Fn8202(m, cy)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	CM = Fn1967(m)
	a = m.M
	b = m.StepsLeft
	hc = CL
	hd = CM
	goto ka
kb:
	m.StepsLeft = b - 1
	CO = Fn5921(m, cy, hc, hd)
	a = m.M
	b = m.StepsLeft
	CP = m.G1
	if CP == 1 {
		goto ke
	}
	l6 = CO
	goto kc
kd:
	l7 = l6
	goto ae
j3:
	*(*int32)(unsafe.Add(a, uint32(ej))) = l8
	goto j4
b5:
	l9 = ek
	goto b6
b7:
	m.G0 = d + 16
	m.StepsLeft = b
	return G
}
func Fn5070(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, jR, jS, jT, jU, jV, S, jW, jX, jY, jZ, j0, j1, j2, j3, j4 int32
	var i, aa, ak, J, cK, a2, e0, e1, cL, j5, j6, j7, j8, j9, ka, kb int32
	var j, kc, e2, e3, e, cM, kd, e4, cN, ke, kf, kg, kh, ki, cO, kj int32
	var kk, kl, al, cP, cQ, km, kn, ko, kp, kq, kr, ks, a3, kt, e5, ku int32
	var kv, aw, kw, kx, e6, ky, a4, kz, kA, e7, e8, kB, kC, kD, cR, cS int32
	var cT, kE, kF, kG, kH, kI, kJ, cU, kK, kL, kM, e9, kN, g, kO, kP int32
	var a5, am, kQ, kR, fa, kS, cV, kT, kU, ax, fb, kV, cW, kW, kX, kY int32
	var kZ, k0, ay, k1, k2, k3, k4, k5, cX, cY, a6, fc, fd, k6, k7, k8 int32
	var k9, la, lb, lc, fe, ld, le, cZ, ff, lf, lg, lh, c0, c1, li, fg int32
	var lj, lk, fh, ll, lm, ln, lo, lp, lq, lr, az, ls, lt, lu, fi, lv int32
	var W, lw, c2, lx, ly, fj, aA, a7, lz, lA, lB, ab, a8, a9, c3, c4 int32
	var c, u, lC, lD, lE, T, lF, lG, lH, c5, lI, lJ, lK, lL, lM, fk int32
	var lN, lO, c6, c7, lP, lQ, lR, lS, lT, lU, lV, c8, lW, fl, lX, lY int32
	var c9, lZ, l6, fm, l7, an, l8, fn, fo, l9, ma, mb, mc, md, me, fp int32
	var mf, mg, mh, fq, mi, da, mj, fr, ba, mk, fs, ml, mm, mn, mo, mp int32
	var ft, mq, mr, bb, db, ms, mt, mu, mv, mw, mx, my, mz, fu, mA, mB int32
	var fv, mC, mD, mE, mF, mG, mH, mI, fw, mJ, mK, mL, fx, mM, fy, mN int32
	var dc, dd, fz, de, ac, mO, bc, mP, bd, mQ, mR, mS, mT, mU, df, mV int32
	var mW, mX, aB, fA, fB, mY, mZ, m0, m1, m2, m3, m4, aC, m5, m6, fC int32
	var fD, ad, fE, aD, m7, m8, m9, fF, na, nb, dg, nc, be, nd, aE, ne int32
	var nf, fG, ng, bf, nh, fH, ni, bg, nj, nk, nl, dh, nm, di, nn, no int32
	var np, bh, bi, bj, nq, nr, ns, nt, nu, nv, dj, nw, nx, ny, fI, nz int32
	var fJ, nA, nB, bk, nC, fK, nD, nE, nF, nG, nH, fL, nI, nJ, bl, fM int32
	var nK, dk, nL, nM, nN, nO, nP, nQ, nR, nS, fN, nT, nU, dl, nV, fO int32
	var nW, nX, dm, nY, nZ, n0, n1, n2, n3, fP, n4, n5, n6, fQ, n7, ao int32
	var n8, n9, oa, dn, ob, bm, bn, oc, fR, od, oe, of, og, oh, fS, oi int32
	var oj, ae, fT, ok, ol, om, on, oo, op, oq, fU, or, os, do, ot, ou int32
	var dp, ov, fV, fW, ow, ox, fX, fY, oy, oz, oA, oB, oC, oD, oE, fZ int32
	var oF, oG, oH, f0, oI, aF, oJ, oK, oL, aG, f1, oM, af, oN, oO, oP int32
	var oQ, oR, f2, bo, oS, oT, dq, oU, oV, f3, bp, oW, aH, oX, oY, oZ int32
	var o0, o1, bq, o2, o3, o4, o5, br, f4, f5, f6, o6, o7, o8, o9, pa int32
	var pb, pc, f7, pd, pe, dr, f8, f9, ga, gb, gc, pf, bs, pg, gd, bt int32
	var ge, bu, ph, gf, pi, gg, gh, gi, gj, gk, pj, ds, dt, pk, gl, pl int32
	var pm, pn, po, pp, pq, pr, ps, bv, pt, pu, pv, pw, px, py, gm, gn int32
	var bw, pz, pA, du, pB, gp, pC, gq, dv, pD, gr, gs, pE, pF, aI, dw int32
	var pG, pH, pI, pJ, pK, pL, pM, pN, gt, pO, pP, pQ, pR, pS, pT, pU int32
	var gu, pV, pW, pX, pY, gv, gw, bx, gx, X, pZ, gy, dx, by, p0, bz int32
	var p1, gz, p2, p3, p4, p5, p6, p7, p8, gA, p9, qa, qb, qc, qd, gB int32
	var qe, aJ, qf, qg, qh, qi, qj, qk, ql, K, qm, qn, qo, qp, qq, qr int32
	var qs, qt, qu, qv, qw, qx, dy, gC, gD, dz, gE, f, dA, dB, gF, gG int32
	var dC, dD, qy, qz, qA, qB, qC, qD, qE, v, qF, gH, Q, gI, gJ, gK int32
	var gL, qG, dE, gM, qH, qI, bA, d, dF, I, L, aK, P, qJ, bB, qK int32
	var gN, aL, qL, qM, qN, qO, qP, bC, qQ, qR, qS, qT, bD, gO, gP, gQ int32
	var qU, qV, qW, qX, qY, qZ, q0, gR, q1, q2, dG, gS, gT, gU, gV, gW int32
	var q3, bE, q4, gX, bF, gY, bG, q5, gZ, q6, g0, g1, g2, g3, g4, q7 int32
	var dH, dI, q8, g5, q9, ra, rb, rc, rd, re, rf, rg, bH, rh, ri, rj int32
	var rk, g6, rl, g7, g8, g9, rm, ha, dJ, hb, hc, hd, dK, rn, he, hf int32
	var ro, dL, dM, bI, ap, ag, bJ, w, rp, rq, hg, rr, Y, rs, rt, ru int32
	var rv, rw, rx, ry, hh, rz, rA, s, hi, rB, rC, dN, rD, rE, rF, rG int32
	var rH, rI, rJ, rK, hj, rL, hk, rM, dO, rN, hl, rO, rP, rQ, rR, rS int32
	var rT, rU, hm, rV, rW, rX, hn, rY, x, rZ, bK, r0, r1, bL, r2, aM int32
	var r3, r4, r5, r6, r7, bM, r8, r9, sa, sb, bN, ho, hp, hq, sc, sd int32
	var se, sf, sg, sh, si, hr, sj, sk, hs, ht, hu, hv, sl, hw, hx, hy int32
	var sm, sn, so, dP, hz, dQ, dR, dS, hA, hB, dT, sp, hC, sq, sr, ss int32
	var st, su, sv, sw, sx, bO, sy, sz, sA, hD, sB, dU, sC, sD, hE, hF int32
	var sE, hG, sF, bP, dV, dW, sG, sH, sI, sJ, sK, sL, aN, sM, sN, sO int32
	var sP, sQ, aO, hH, dX, hI, bQ, sR, sS, sT, sU, sV, sW, sX, aP, sY int32
	var hJ, hK, bR, bS, sZ, hL, s0, s1, s2, s3, s4, bT, s5, s6, s7, s8 int32
	var bU, dY, dZ, d0, s9, ta, tb, tc, td, te, tf, tg, hM, th, ti, hN int32
	var tj, tk, tl, tm, tn, to, tp, bV, tq, tr, ts, hO, tt, ah, tu, bW int32
	var tv, tw, tx, ty, tz, bX, tA, tB, tC, tD, Z, aq, aQ, hP, tE, tF int32
	var tG, tH, tI, tJ, tK, d1, tL, ar, tM, tN, hQ, hR, hS, bY, bZ, tO int32
	var d2, hT, tP, hU, tQ, tR, tS, hV, tT, hW, b0, b1, tU, tV, d3, tW int32
	var hX, tX, tY, hY, hZ, h0, h1, tZ, t0, t1, t2, t3, t4, b2, t5, t6 int32
	var t7, h2, h3, t8, ai, t9, h4, h5, h6, h7, ua, d4, h8, b3, ub, uc int32
	var ud, h9, ue, uf, ug, uh, ui, d5, uj, uk, ul, d6, b4, ia, um, un int32
	var uo, up, uq, ur, us, d7, ut, uu, ib, uv, uw, b5, d8, ux, ic, uy int32
	var uz, aR, uA, id, uB, uC, ie, ig, uD, uE, uF, uG, uH, uI, d9, uJ int32
	var uK, uL, uM, uN, b6, b7, b8, b9, uO, uP, uQ, uR, uS, uT, aS, uU int32
	var uV, uW, ih, uX, ea, uY, uZ, u0, ii, ij, ik, as, eb, aT, aU, u1 int32
	var il, u2, ec, u3, im, ed, ee, in, u4, aV, u5, u6, ca, u7, io, u8 int32
	var u9, cb, ef, va, eg, cc, ip, cd, eh, ce, vb, vc, vd, ei, cf, cg int32
	var ve, iq, ir, ch, vf, vg, ej, vh, is, vi, it, ek, vj, vk, el, iu int32
	var iv, iw, em, vl, ix, iy, vm, en, eo, ci, at, R, aj, U, vn, vo int32
	var vp, N, vq, vr, vs, vt, vu, vv, vw, iz, vx, vy, t, iA, vz, vA int32
	var ep, vB, vC, vD, vE, vF, vG, vH, vI, iB, vJ, iC, vK, eq, vL, iD int32
	var vM, vN, vO, vP, vQ, vR, vS, iE, vT, vU, vV, iF, vW, cj, vX, vY int32
	var ck, vZ, aW, v0, v1, v2, v3, v4, cl, v5, v6, v7, v8, cm, iG, iH int32
	var iI, v9, wa, wb, wc, wd, we, wf, iJ, wg, wh, iK, iL, iM, iN, wi int32
	var iO, iP, iQ, wj, wk, wl, er, iR, es, et, eu, iS, iT, ev, wm, iU int32
	var wn, wo, wp, wq, wr, ws, wt, wu, cn, wv, ww, wx, iV, wy, au, wz int32
	var wA, iW, wB, ew, wC, iX, ex, ey, iY, wD, aX, wE, wF, co, wG, wH int32
	var cp, av, wI, cq, wJ, aY, wK, wL, wM, wN, wO, cr, wP, wQ, wR, wS int32
	var cs, iZ, i0, i1, wT, wU, wV, wW, wX, wY, wZ, i2, w0, w1, ez, i3 int32
	var i4, i5, i6, i7, w2, ct, w3, i8, cu, i9, cv, w4, ja, w5, jb, jc int32
	var jd, je, jf, w6, eA, eB, w7, jg, w8, w9, xa, xb, xc, xd, xe, xf int32
	var cw, xg, xh, xi, xj, jh, xk, xl, eC, eD, xm, aZ, cx, ji, jj, xn int32
	var xo, xp, jk, jl, jm, xq, jn, jo, cy, xr, xs, eE, xt, jp, xu, jq int32
	var eF, xv, xw, xx, xy, xz, xA, xB, xC, eG, xD, xE, xF, xG, xH, xI int32
	var xJ, jr, xK, js, xL, eH, xM, jt, xN, xO, xP, xQ, xR, xS, xT, ju int32
	var xU, xV, xW, xX, xY, xZ, x0, eI, eJ, eK, eL, cz, eM, eN, x1, x2 int32
	var x3, x4, x5, x6, x7, x8, eO, x9, ya, yb, yc, yd, ye, yf, jv, yg int32
	var jw, yh, eP, yi, jx, yj, yk, yl, ym, yn, yo, yp, jy, yq, yr, ys int32
	var yt, yu, yv, yw, jz, jA, jB, jC, jD, eQ, jE, yx, eR, yy, yz, yA int32
	var y, z, A, B, C, D, E, F, G, H, yB, yC, yD, yE, yF, yG int32
	var O, yH, yI, yJ, yK, jF, yL, yM, jG, jH, cA, cB, cC, yN, yO, a0 int32
	var cD, yP, yQ, yR, cE, yS, jI, yT, yU, yV, yW, yX, eS, yY, yZ, y0 int32
	var cF, cG, jJ, y1, y2, y3, y4, y5, y6, y7, eT, y8, cH, y9, za, cI int32
	var zb, jK, zc, zd, jL, ze, jM, zf, zg, jN, jO, zh, zi, zj, zk, zl int32
	var zm, eU, zn, zo, zp, zq, zr, eV, cJ, eW, eX, eY, zs, zt, zu, eZ int32
	var zv, zw, zx, k, l, n, o, p, q, r, zy, zz, zA, zB, zC, zD int32
	var V, zE, zF, zG int32
	var zH, zI, zJ, jP, zK, jQ, zL, a1 int64
	_, _, _ = oV, py, zc
	h = 0
	jR = m.G1
	if jR == 2 {
		goto ac
	}
	i = l0
	aa = l1
	ak = l2
	J = l3
	cK = l4
	a2 = l5
	e0 = h
	e1 = h
	cL = h
ad:
	j5 = m.G1
	if j5 == 2 {
		goto ae
	}
	j = h
af:
	kc = m.G1
	if kc == 0 {
		goto ag
	}
	e = e0
	cM = e1
ah:
	kd = m.G1
	e4 = 0
	if base.B2i32(kd == e4)|base.B2i32(j == e4) != 0 {
		goto ai
	}
	g = cL
aj:
	kO = m.G1
	if kO == 0 {
		goto ak
	}
	a5 = a2
	am = cM
al:
	kQ = m.G1
	if base.B2i32(kQ == 0)|base.B2i32(j == 1) != 0 {
		goto am
	}
	cV = a5
an:
	kT = m.G1
	kU = m.G1
	if kU != 0 {
		goto ao
	}
	ax = base.B2i32(cV == 0)
ap:
	if ax != 0 {
		goto aq
	}
	fb = 1
ar:
	if fb != 0 {
		goto as
	}
	jG = i
	jH = aa
	cA = J
	cB = ax
	cC = am
at:
	yN = m.G1
	if yN == 0 {
		goto au
	}
	a0 = jG
	cD = jH
av:
	yP = m.G1
	if base.B2i32(yP == 0)|base.B2i32(j == 15) != 0 {
		goto aw
	}
	cE = cD
ax:
	yS = m.G1
	if base.B2i32(yS == 0)|base.B2i32(j == 16) != 0 {
		goto ay
	}
az:
	zr = m.G1
	if zr == 0 {
		goto aA
	}
	eV = a0
	cJ = cE
	eW = cA
	eX = cB
	eY = cC
o:
	zs = m.G1
	if zs == 0 {
		goto aB
	}
	eZ = eV
aC:
	zv = m.G1
	if base.B2i32(zv == 0)|base.B2i32(j == 17) != 0 {
		goto aD
	}
aE:
	zx = m.G1
	if zx == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	jS = m.G2
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jU - 36
	jV = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(jV)))
	jW = *(*int32)(unsafe.Add(a, uint32(S)))
	jX = *(*int32)(unsafe.Add(a, uint32(S)+8))
	jY = *(*int32)(unsafe.Add(a, uint32(S)+12))
	jZ = *(*int32)(unsafe.Add(a, uint32(S)+16))
	j0 = *(*int32)(unsafe.Add(a, uint32(S)+20))
	j1 = *(*int32)(unsafe.Add(a, uint32(S)+24))
	j2 = *(*int32)(unsafe.Add(a, uint32(S)+28))
	j3 = *(*int32)(unsafe.Add(a, uint32(S)+32))
	j4 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	i = jW
	aa = j4
	ak = jX
	J = jY
	cK = jZ
	a2 = j0
	e0 = j1
	e1 = j2
	cL = j3
	goto ad
a:
	zy = m.G2
	zz = *(*int32)(unsafe.Add(a, uint32(zy)))
	*(*int32)(unsafe.Add(a, uint32(zz))) = r
	zA = m.G2
	zB = m.G2
	zC = *(*int32)(unsafe.Add(a, uint32(zB)))
	*(*int32)(unsafe.Add(a, uint32(zA))) = zC + 4
	zD = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(zD)))
	*(*int32)(unsafe.Add(a, uint32(V))) = k
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = cK
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(V)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(V)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(V)+32)) = q
	zE = m.G2
	zF = m.G2
	zG = *(*int32)(unsafe.Add(a, uint32(zF)))
	*(*int32)(unsafe.Add(a, uint32(zE))) = zG + 36
	m.StepsLeft = b
	return 0
ae:
	j6 = m.G2
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = j8 - 4
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	j = kb
	goto af
ag:
	e2 = m.G0
	e3 = e2 - 32
	m.G0 = e3
	e = e3
	cM = e2
	goto ah
ai:
	cN = 0
	ke = m.G1
	if ke == 2 {
		goto aG
	}
	al = a2
	cP = cN
	cQ = cN
aH:
	km = m.G1
	if km == 2 {
		goto aI
	}
	a3 = cN
aJ:
	kt = m.G1
	e5 = 0
	if base.B2i32(kt == e5)|base.B2i32(a3 == e5) != 0 {
		goto aK
	}
	aw = cP
aL:
	kw = m.G1
	if base.B2i32(kw == 0)|base.B2i32(a3 == 1) != 0 {
		goto aM
	}
	a4 = al
aN:
	kz = m.G1
	kA = m.G1
	if kA != 0 {
		goto aO
	}
	e7 = base.B2i32(a4 == 2)
aP:
	if e7 != 0 {
		goto aQ
	}
	e8 = 1
aR:
	if e8 != 0 {
		goto aS
	}
aT:
	kD = m.G1
	if kD == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	kN = m.G1
	if kN == 1 {
		k = i
		l = aa
		n = J
		o = a2
		p = cM
		q = cL
		r = 0
		goto a
	}
	g = e9
	goto aj
aG:
	kf = m.G2
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kh - 12
	ki = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(ki)))
	kj = *(*int32)(unsafe.Add(a, uint32(cO)))
	kk = *(*int32)(unsafe.Add(a, uint32(cO)+8))
	kl = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	al = kj
	cP = kl
	cQ = kk
	goto aH
h:
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kF))) = cT
	kG = m.G2
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(kG))) = kI + 4
	kJ = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cR
	*(*int32)(unsafe.Add(a, uint32(cU)+4)) = cS
	*(*int32)(unsafe.Add(a, uint32(cU)+8)) = cQ
	kK = m.G2
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = kM + 12
	e9 = 0
	goto p
aI:
	kn = m.G2
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(kn))) = kp - 4
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	a3 = ks
	goto aJ
aK:
	m.StepsLeft = b - 1
	ku = Fn7185(m, al)
	a = m.M
	b = m.StepsLeft
	kv = m.G1
	if kv == 1 {
		cR = al
		cS = cP
		cT = 0
		goto h
	}
	aw = ku
	goto aL
aM:
	m.StepsLeft = b - 1
	kx = Fn4753(m, al)
	a = m.M
	b = m.StepsLeft
	e6 = 1
	ky = m.G1
	if ky == e6 {
		cR = al
		cS = aw
		cT = e6
		goto h
	}
	a4 = kx
	goto aN
aO:
	e7 = cQ
	goto aP
aQ:
	e8 = kz
	goto aR
aS:
	kB = m.G1
	if base.B2i32(kB == 0)|base.B2i32(a3 == 2) != 0 {
		goto aV
	}
aW:
	goto aT
aV:
	m.StepsLeft = b - 1
	Fn4754(m, aw, a4)
	a = m.M
	b = m.StepsLeft
	kC = m.G1
	if kC == 1 {
		cR = a4
		cS = aw
		cT = 2
		goto h
	}
	goto aW
aU:
	e9 = aw
	goto p
ak:
	kP = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = kP
	zH = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = zH
	zI = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = zI
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	a5 = e + 8
	am = e + 4
	goto al
am:
	m.StepsLeft = b - 1
	kR = Fn7187(m, g, 2, a5, am)
	a = m.M
	b = m.StepsLeft
	fa = 1
	kS = m.G1
	if kS == fa {
		k = i
		l = aa
		n = J
		o = a5
		p = am
		q = g
		r = fa
		goto a
	}
	cV = kR
	goto an
ao:
	ax = cV
	goto ap
aq:
	fb = kT
	goto ar
as:
	kV = m.G1
	if base.B2i32(kV == 0)|base.B2i32(j == 2) != 0 {
		goto aX
	}
	W = ax
aY:
	lw = m.G1
	if lw == 0 {
		goto aZ
	}
	aA = aa
	a7 = am
a0:
	lz = m.G1
	if base.B2i32(lz == 0)|base.B2i32(j == 3) != 0 {
		goto a1
	}
a2:
	lB = m.G1
	if lB == 0 {
		goto a3
	}
	c4 = aA
	c = W
	u = a7
a4:
	lC = m.G1
	if base.B2i32(lC == 0)|base.B2i32(j == 4) != 0 {
		goto a5
	}
	T = c4
a6:
	lF = m.G1
	if lF == 0 {
		goto a7
	}
a8:
	lH = m.G1
	if base.B2i32(lH == 0)|base.B2i32(j == 5) != 0 {
		goto a9
	}
	da = T
ba:
	mj = m.G1
	if mj == 0 {
		goto bb
	}
	ba = da
bc:
	mk = m.G1
	if base.B2i32(mk == 0)|base.B2i32(j == 6) != 0 {
		goto bd
	}
	fy = ba
be:
	mN = m.G1
	if mN == 0 {
		goto bf
	}
	de = fy
	ac = J
bg:
	mO = m.G1
	if mO == 0 {
		goto bh
	}
	bc = de
bi:
	mP = m.G1
	if base.B2i32(mP == 0)|base.B2i32(j == 7) != 0 {
		goto bj
	}
	fJ = bc
bk:
	nA = m.G1
	if nA == 0 {
		goto bl
	}
	bk = fJ
bm:
	nC = m.G1
	if base.B2i32(nC == 0)|base.B2i32(j == 8) != 0 {
		goto bn
	}
	ao = bk
bo:
	n8 = m.G1
	if n8 == 0 {
		goto bp
	}
	bm = ao
	bn = ac
bq:
	oc = m.G1
	if base.B2i32(oc == 0)|base.B2i32(j == 9) != 0 {
		goto br
	}
	aF = bm
bs:
	oJ = m.G1
	if base.B2i32(oJ == 0)|base.B2i32(j == 10) != 0 {
		goto bt
	}
bu:
	oL = m.G1
	if oL == 0 {
		goto bv
	}
bw:
	aG = aF
	f1 = bn
bx:
	oM = m.G1
	if oM != 0 {
		goto by
	}
	af = base.B2i32(ak == 0)
bz:
	oN = m.G1
	if oN == 0 {
		goto bA
	}
bB:
	oO = m.G1
	if base.B2i32(oO == 0)|base.B2i32(j == 11) != 0 {
		goto bC
	}
bD:
	oQ = m.G1
	if oQ == 0 {
		goto bE
	}
	f2 = aG
bF:
	bo = f2
q:
	oS = m.G1
	if oS == 0 {
		goto bG
	}
	dq = bo
bH:
	oU = m.G1
	if oU == 0 {
		goto bI
	}
	bp = dq
bJ:
	oW = m.G1
	if base.B2i32(oW == 0)|base.B2i32(j == 12) != 0 {
		goto bK
	}
bL:
	px = m.G1
	if px == 0 {
		goto bM
	}
	gq = bp
bN:
	dv = gq
r:
	pD = m.G1
	if pD == 0 {
		goto bO
	}
	aI = i
	dw = dv
bP:
	pG = m.G1
	if base.B2i32(pG == 0)|base.B2i32(j == 13) != 0 {
		goto bQ
	}
	aJ = dw
bR:
	qf = m.G1
	if qf == 0 {
		goto bS
	}
bT:
	qg = m.G1
	if base.B2i32(qg == 0)|base.B2i32(j == 14) != 0 {
		goto bU
	}
	jF = aI
bV:
	yL = m.G1
	if yL == 0 {
		goto bW
	}
	jG = jF
	jH = aJ
	cA = af
	cB = c
	cC = u
	goto at
aX:
	cW = 0
	kW = m.G1
	if kW == 2 {
		goto bX
	}
	cX = aa
	cY = 336
	a6 = 17998200
	fc = cW
	fd = cW
bY:
	k6 = m.G1
	if k6 == 2 {
		goto bZ
	}
	fe = cW
b0:
	ld = m.G1
	if ld == 0 {
		goto b1
	}
	c0 = fc
	c1 = fd
b2:
	li = m.G1
	fg = 0
	if base.B2i32(li == fg)|base.B2i32(fe == fg) != 0 {
		goto b3
	}
	fh = a6
b4:
	ll = m.G1
	if ll == 0 {
		goto b5
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	lv = m.G1
	if lv == 1 {
		k = i
		l = aa
		n = J
		o = ax
		p = am
		q = g
		r = 2
		goto a
	}
	W = fi
	goto aY
bX:
	kX = m.G2
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kX))) = kZ - 20
	k0 = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(k0)))
	k1 = *(*int32)(unsafe.Add(a, uint32(ay)))
	k2 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	k3 = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	k4 = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	k5 = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	cX = k1
	cY = k2
	a6 = k3
	fc = k5
	fd = k4
	goto bY
b6:
	lm = m.G2
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = 0
	lo = m.G2
	lp = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = lq + 4
	lr = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(az))) = cX
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = cY
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = c1
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = c0
	ls = m.G2
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = lu + 20
	fi = 0
	goto s
bZ:
	k7 = m.G2
	k8 = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = k9 - 4
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	fe = lc
	goto b0
b1:
	le = m.G0
	cZ = le - 16
	m.G0 = cZ
	ff = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(cZ)+12)) = ff
	lf = *(*int32)(unsafe.Add(a, uint32(ff+28)))
	lg = *(*int32)(unsafe.Add(a, uint32(lf+12)))
	lh = *(*int32)(unsafe.Add(a, uint32(lg+328)))
	c0 = lh
	c1 = cZ
	goto b2
b3:
	m.StepsLeft = b - 1
	lj = Fn2826(m, c0, cX, cY, a6)
	a = m.M
	b = m.StepsLeft
	lk = m.G1
	if lk == 1 {
		goto b6
	}
	fh = lj
	goto b4
b5:
	m.G0 = c1 + 16
	fi = fh
	goto s
aZ:
	c2 = W + 20
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(W+16))))
	if lx&1 != 0 {
		goto b7
	}
	ly = *(*int32)(unsafe.Add(a, uint32(c2)))
	fj = ly
b8:
	aA = fj
	a7 = c2
	goto a0
b7:
	fj = c2
	goto b8
a1:
	m.StepsLeft = b - 1
	Fn4984(m, W)
	a = m.M
	b = m.StepsLeft
	lA = m.G1
	if lA == 1 {
		k = i
		l = aA
		n = J
		o = W
		p = a7
		q = g
		r = 3
		goto a
	}
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(aA))) = W
	*(*int64)(unsafe.Add(a, uint32(aA+280))) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = W
	ab = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = J
	a8 = ab + 108
	*(*int32)(unsafe.Add(a, uint32(ab+112))) = a8
	a9 = ab + 100
	*(*int32)(unsafe.Add(a, uint32(ab+104))) = a9
	c3 = ab + 72
	*(*int32)(unsafe.Add(a, uint32(ab+76))) = c3
	*(*int32)(unsafe.Add(a, uint32(a9))) = a9
	*(*int32)(unsafe.Add(a, uint32(a8))) = a8
	*(*int32)(unsafe.Add(a, uint32(c3))) = c3
	c4 = a8
	c = ab
	u = a9
	goto a4
a5:
	m.StepsLeft = b - 1
	lD = Fn2944(m, 12)
	a = m.M
	b = m.StepsLeft
	lE = m.G1
	if lE == 1 {
		k = i
		l = c4
		n = J
		o = c
		p = u
		q = g
		r = 4
		goto a
	}
	T = lD
	goto a6
a7:
	lG = 256
	*(*uint16)(unsafe.Add(a, uint32(T)+8)) = uint16(lG)
	*(*int32)(unsafe.Add(a, uint32(c+68))) = T
	*(*int32)(unsafe.Add(a, uint32(T))) = T
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = T
	goto a8
a9:
	c5 = 0
	lI = m.G1
	if lI == 2 {
		goto b9
	}
	c6 = c5
	c7 = c5
ca:
	lP = m.G1
	if lP == 2 {
		goto cb
	}
	c8 = c5
cc:
	lW = m.G1
	fl = 0
	if base.B2i32(lW == fl)|base.B2i32(c8 == fl) != 0 {
		goto cd
	}
	c9 = c7
ce:
	lZ = m.G1
	if base.B2i32(lZ == 0)|base.B2i32(c8 == 1) != 0 {
		goto cf
	}
	an = c6
cg:
	l8 = m.G1
	if l8 == 0 {
		goto ch
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	mi = m.G1
	if mi == 1 {
		k = i
		l = T
		n = J
		o = c
		p = u
		q = g
		r = 5
		goto a
	}
	da = fq
	goto ba
b9:
	lJ = m.G2
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lJ))) = lL - 8
	lM = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(lM)))
	lN = *(*int32)(unsafe.Add(a, uint32(fk)))
	lO = *(*int32)(unsafe.Add(a, uint32(fk)+4))
	c6 = lN
	c7 = lO
	goto ca
u:
	l9 = m.G2
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	*(*int32)(unsafe.Add(a, uint32(ma))) = fo
	mb = m.G2
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(mb))) = md + 4
	me = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(me)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = c6
	*(*int32)(unsafe.Add(a, uint32(fp)+4)) = fn
	mf = m.G2
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mf))) = mh + 8
	fq = 0
	goto t
cb:
	lQ = m.G2
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = lS - 4
	lT = m.G2
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	c8 = lV
	goto cc
cd:
	m.StepsLeft = b - 1
	lX = Fn2944(m, 48)
	a = m.M
	b = m.StepsLeft
	lY = m.G1
	if lY == 1 {
		fn = c7
		fo = 0
		goto u
	}
	c9 = lX
	goto ce
cf:
	m.StepsLeft = b - 1
	l6 = Fn2944(m, 24)
	a = m.M
	b = m.StepsLeft
	fm = 1
	l7 = m.G1
	if l7 == fm {
		fn = c9
		fo = fm
		goto u
	}
	an = l6
	goto cg
ch:
	*(*int32)(unsafe.Add(a, uint32(an)+20)) = c9
	*(*int64)(unsafe.Add(a, uint32(an)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = 18005712
	*(*int64)(unsafe.Add(a, uint32(an))) = 770
	fq = an
	goto t
bb:
	*(*int32)(unsafe.Add(a, uint32(c+120))) = 10
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(c+92))) = fr
	*(*int32)(unsafe.Add(a, uint32(c+80))) = fr
	*(*int32)(unsafe.Add(a, uint32(c+84))) = da
	ba = c + 36
	goto bc
bd:
	fs = 0
	ml = m.G1
	if ml == 2 {
		goto ci
	}
	bb = ba
	db = fs
cj:
	ms = m.G1
	mt = m.G1
	if mt == 2 {
		goto ck
	}
	fu = fs
cl:
	if base.B2i32(ms == 0)|base.B2i32(fu == 0) != 0 {
		goto cm
	}
	fv = bb
cn:
	mC = m.G1
	if mC == 0 {
		goto co
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	mM = m.G1
	if mM == 1 {
		k = i
		l = ba
		n = J
		o = c
		p = u
		q = g
		r = 6
		goto a
	}
	fy = fx
	goto be
ci:
	mm = m.G2
	mn = m.G2
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = mo - 8
	mp = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(mp)))
	mq = *(*int32)(unsafe.Add(a, uint32(ft)))
	mr = *(*int32)(unsafe.Add(a, uint32(ft)+4))
	bb = mq
	db = mr
	goto cj
cp:
	mD = m.G2
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	*(*int32)(unsafe.Add(a, uint32(mE))) = 0
	mF = m.G2
	mG = m.G2
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	*(*int32)(unsafe.Add(a, uint32(mF))) = mH + 4
	mI = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(mI)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = bb
	*(*int32)(unsafe.Add(a, uint32(fw)+4)) = db
	mJ = m.G2
	mK = m.G2
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	*(*int32)(unsafe.Add(a, uint32(mJ))) = mL + 8
	fx = 0
	goto v
ck:
	mu = m.G2
	mv = m.G2
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	*(*int32)(unsafe.Add(a, uint32(mu))) = mw - 4
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	fu = mz
	goto cl
cm:
	m.StepsLeft = b - 1
	mA = Fn5804(m, bb, 18005712, db)
	a = m.M
	b = m.StepsLeft
	mB = m.G1
	if mB == 1 {
		goto cp
	}
	fv = mA
	goto cn
co:
	fx = fv
	goto v
bf:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(c+28))) = dc
	*(*uint8)(unsafe.Add(a, uint32(c+240))) = uint8(dc)
	*(*int64)(unsafe.Add(a, uint32(c+168))) = 0
	dd = c + 160
	*(*int32)(unsafe.Add(a, uint32(c+164))) = dd
	*(*int32)(unsafe.Add(a, uint32(c+236))) = dc
	*(*int32)(unsafe.Add(a, uint32(dd))) = dd
	fz = 2
	de = fz
	ac = base.B2i32(J == fz)
	goto bg
bh:
	if ac != 0 {
		aG = de
		f1 = ac
		goto bx
	}
	bc = e + 8
	goto bi
bj:
	bd = 0
	mQ = m.G1
	if mQ == 2 {
		goto cq
	}
	aB = bc
	fA = bd
	fB = bd
cr:
	mY = m.G1
	if mY == 2 {
		goto cs
	}
	aC = bd
ct:
	m5 = m.G1
	if m5 == 0 {
		goto cu
	}
	ad = fA
	fE = bd
	aD = fB
cv:
	m7 = m.G1
	if m7 == 0 {
		goto cw
	}
cx:
	m9 = m.G1
	fF = 0
	if base.B2i32(m9 == fF)|base.B2i32(aC == fF) != 0 {
		goto cy
	}
	dg = ad
cz:
	nc = m.G1
	if nc == 0 {
		goto cA
	}
cB:
	be = dg
cC:
	nd = m.G1
	if nd != 0 {
		goto cD
	}
	aE = aD + 12
cE:
	ne = m.G1
	if base.B2i32(ne == 0)|base.B2i32(aC == 1) != 0 {
		goto cF
	}
	bf = be
cG:
	nh = m.G1
	if nh == 0 {
		goto cH
	}
	bg = bf
cI:
	nj = m.G1
	if base.B2i32(nj == 0)|base.B2i32(aC == 2) != 0 {
		goto cJ
	}
cK:
	nl = m.G1
	if nl == 0 {
		goto cL
	}
	dh = bg
cM:
	nm = m.G1
	if nm == 0 {
		goto cN
	}
	di = dh
cO:
	nn = m.G1
	if base.B2i32(nn == 0)|base.B2i32(aC == 3) != 0 {
		goto cP
	}
cQ:
	np = m.G1
	if np == 0 {
		goto cR
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	nz = m.G1
	if nz == 1 {
		k = i
		l = bc
		n = ac
		o = c
		p = u
		q = g
		r = 7
		goto a
	}
	fJ = fI
	goto bk
cq:
	mR = m.G2
	mS = m.G2
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	*(*int32)(unsafe.Add(a, uint32(mR))) = mT - 12
	mU = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(mU)))
	mV = *(*int32)(unsafe.Add(a, uint32(df)))
	mW = *(*int32)(unsafe.Add(a, uint32(df)+4))
	mX = *(*int32)(unsafe.Add(a, uint32(df)+8))
	aB = mV
	fA = mW
	fB = mX
	goto cr
d:
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(nr))) = bj
	ns = m.G2
	nt = m.G2
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	*(*int32)(unsafe.Add(a, uint32(ns))) = nu + 4
	nv = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(nv)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = bh
	*(*int32)(unsafe.Add(a, uint32(dj)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(dj)+8)) = aD
	nw = m.G2
	nx = m.G2
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	*(*int32)(unsafe.Add(a, uint32(nw))) = ny + 12
	fI = 0
	goto w
cs:
	mZ = m.G2
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = m1 - 4
	m2 = m.G2
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	aC = m4
	goto ct
cu:
	m6 = m.G0
	fC = m6 - 16
	m.G0 = fC
	fD = *(*int32)(unsafe.Add(a, uint32(aB)))
	ad = fD
	fE = base.B2i32(fD == 0)
	aD = fC
	goto cv
cw:
	if fE != 0 {
		goto x
	}
	if ad&3 != 0 {
		goto x
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if m8&31 == 5 {
		be = ad
		goto cC
	}
x:
	goto cx
cy:
	m.StepsLeft = b - 1
	na = Fn4447(m, ad, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	nb = m.G1
	if nb == 1 {
		bh = aB
		bi = ad
		bj = 0
		goto d
	}
	dg = na
	goto cz
cA:
	*(*int32)(unsafe.Add(a, uint32(aB))) = dg
	goto cB
cD:
	aE = aB
	goto cE
cF:
	m.StepsLeft = b - 1
	nf = Fn5968(m, be, aE)
	a = m.M
	b = m.StepsLeft
	fG = 1
	ng = m.G1
	if ng == fG {
		bh = aE
		bi = be
		bj = fG
		goto d
	}
	bf = nf
	goto cG
cH:
	if bf != 0 {
		dh = bf
		goto cM
	}
	fH = *(*int32)(unsafe.Add(a, _consts[29]))
	ni = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	if ni != 0 {
		di = fH
		goto cO
	}
	bg = fH
	goto cI
cJ:
	m.StepsLeft = b - 1
	Fn2345(m, bg, 16852035, 0)
	a = m.M
	b = m.StepsLeft
	nk = m.G1
	if nk == 1 {
		bh = aE
		bi = bg
		bj = 2
		goto d
	}
	goto cK
cL:
	base.Wasm_trap_unreachable()
	for {
	}
cN:
	m.G0 = aD + 16
	fI = dh
	goto w
cP:
	m.StepsLeft = b - 1
	Fn2345(m, di, 16821241, 0)
	a = m.M
	b = m.StepsLeft
	no = m.G1
	if no == 1 {
		bh = aE
		bi = di
		bj = 3
		goto d
	}
	goto cQ
cR:
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	nB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bk = nB
	goto bm
bn:
	fK = 0
	nD = m.G1
	if nD == 2 {
		goto cS
	}
	bl = bk
	fM = fK
cT:
	nK = m.G1
	if nK != 0 {
		goto cU
	}
	dk = 0
cV:
	nL = m.G1
	nM = m.G1
	if nM == 2 {
		goto cW
	}
	fN = fK
cX:
	if base.B2i32(nL == 0)|base.B2i32(fN == 0) != 0 {
		goto cY
	}
	dl = bl
cZ:
	nV = m.G1
	if nV == 0 {
		goto c0
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	n7 = m.G1
	if n7 == 1 {
		k = i
		l = bk
		n = ac
		o = c
		p = u
		q = g
		r = 8
		goto a
	}
	ao = fQ
	goto bo
c1:
	nY = m.G2
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	*(*int32)(unsafe.Add(a, uint32(nZ))) = 0
	n0 = m.G2
	n1 = m.G2
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)))
	*(*int32)(unsafe.Add(a, uint32(n0))) = n2 + 4
	n3 = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(n3)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = bl
	*(*int32)(unsafe.Add(a, uint32(fP)+4)) = dk
	n4 = m.G2
	n5 = m.G2
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	*(*int32)(unsafe.Add(a, uint32(n4))) = n6 + 8
	fQ = 0
	goto y
cS:
	nE = m.G2
	nF = m.G2
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	*(*int32)(unsafe.Add(a, uint32(nE))) = nG - 8
	nH = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(nH)))
	nI = *(*int32)(unsafe.Add(a, uint32(fL)))
	nJ = *(*int32)(unsafe.Add(a, uint32(fL)+4))
	bl = nI
	fM = nJ
	goto cT
cU:
	dk = fM
	goto cV
cW:
	nN = m.G2
	nO = m.G2
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	*(*int32)(unsafe.Add(a, uint32(nN))) = nP - 4
	nQ = m.G2
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	fN = nS
	goto cX
cY:
	m.StepsLeft = b - 1
	nT = Fn1919(m, bl)
	a = m.M
	b = m.StepsLeft
	nU = m.G1
	if nU == 1 {
		goto c1
	}
	dl = nT
	goto cZ
c0:
	if dl < 0 {
		dm = dk
		goto z
	}
	fO = dl & 16777215
	nW = *(*int32)(unsafe.Add(a, _consts[54]))
	if nW <= fO {
		dm = 0
		goto z
	}
	nX = *(*int32)(unsafe.Add(a, uint32(fO<<4)+uint32(_consts[55])))
	dm = nX
z:
	fQ = dm
	goto y
bp:
	n9 = *(*int32)(unsafe.Add(a, uint32(ao+12)))
	if n9 != 1 {
		eV = i
		cJ = ao
		eW = ac
		eX = c
		eY = u
		goto o
	}
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(ao+71))))
	dn = oa & 1
	if dn != 0 {
		eV = i
		cJ = ao
		eW = dn
		eX = c
		eY = u
		goto o
	}
	ob = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bm = ob
	bn = dn
	goto bq
br:
	fR = 0
	od = m.G1
	if od == 2 {
		goto c2
	}
	ae = bm
	fT = fR
c3:
	ok = m.G1
	if ok == 2 {
		goto c4
	}
	fU = fR
c5:
	or = m.G1
	if or == 0 {
		goto c6
	}
	do = fT
c7:
	ot = m.G1
	if ot == 0 {
		goto c8
	}
	dp = do
c9:
	ov = m.G1
	fV = 0
	if base.B2i32(ov == fV)|base.B2i32(fU == fV) != 0 {
		goto da
	}
	fX = ae
db:
	fY = fX
dc:
	oy = m.G1
	if oy == 0 {
		goto dd
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	oI = m.G1
	if oI == 1 {
		k = i
		l = bm
		n = bn
		o = c
		p = u
		q = g
		r = 9
		goto a
	}
	aF = f0
	goto bs
c2:
	oe = m.G2
	of = m.G2
	og = *(*int32)(unsafe.Add(a, uint32(of)))
	*(*int32)(unsafe.Add(a, uint32(oe))) = og - 8
	oh = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(oh)))
	oi = *(*int32)(unsafe.Add(a, uint32(fS)))
	oj = *(*int32)(unsafe.Add(a, uint32(fS)+4))
	ae = oi
	fT = oj
	goto c3
de:
	oz = m.G2
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	*(*int32)(unsafe.Add(a, uint32(oA))) = 0
	oB = m.G2
	oC = m.G2
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	*(*int32)(unsafe.Add(a, uint32(oB))) = oD + 4
	oE = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(oE)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = ae
	*(*int32)(unsafe.Add(a, uint32(fZ)+4)) = dp
	oF = m.G2
	oG = m.G2
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	*(*int32)(unsafe.Add(a, uint32(oF))) = oH + 8
	f0 = 0
	goto A
c4:
	ol = m.G2
	om = m.G2
	on = *(*int32)(unsafe.Add(a, uint32(om)))
	*(*int32)(unsafe.Add(a, uint32(ol))) = on - 4
	oo = m.G2
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	fU = oq
	goto c5
c6:
	os = *(*int32)(unsafe.Add(a, uint32(ae)))
	do = base.B2i32(os&18432 == 2048)
	goto c7
c8:
	if do != 0 {
		fY = ae
		goto dc
	}
	m.StepsLeft = b - 1
	ou = Fn4410(m, ae)
	a = m.M
	b = m.StepsLeft
	dp = ou
	goto c9
da:
	fW = 1
	m.StepsLeft = b - 1
	ow = Fn5886(m, dp, ae, fW)
	a = m.M
	b = m.StepsLeft
	ox = m.G1
	if ox == fW {
		goto de
	}
	fX = ow
	goto db
dd:
	f0 = fY
	goto A
bt:
	m.StepsLeft = b - 1
	Fn4984(m, aF)
	a = m.M
	b = m.StepsLeft
	oK = m.G1
	if oK == 1 {
		k = i
		l = aF
		n = bn
		o = c
		p = u
		q = g
		r = 10
		goto a
	}
	goto bu
bv:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aF
	goto bw
by:
	af = f1
	goto bz
bA:
	if af != 0 {
		bo = aG
		goto q
	}
	if ak&3 != 0 {
		bo = aG
		goto q
	}
	goto bB
bC:
	m.StepsLeft = b - 1
	Fn4984(m, ak)
	a = m.M
	b = m.StepsLeft
	oP = m.G1
	if oP == 1 {
		k = i
		l = aG
		n = af
		o = c
		p = u
		q = g
		r = 11
		goto a
	}
	goto bD
bE:
	oR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f2 = oR
	goto bF
bG:
	*(*int32)(unsafe.Add(a, uint32(c+256))) = bo
	*(*int32)(unsafe.Add(a, uint32(c+260))) = ak
	oT = *(*int32)(unsafe.Add(a, _consts[41]))
	dq = base.B2i32(oT == 0)
	goto bH
bI:
	if dq != 0 {
		bp = e + 8
		goto bJ
	}
	oV = 18620528
	zJ = *(*int64)(unsafe.Add(a, _consts[56]))
	jP = zJ + 1
	*(*int64)(unsafe.Add(a, _consts[56])) = jP
	f3 = c + 8
	*(*int64)(unsafe.Add(a, uint32(f3))) = jP
	dv = f3
	goto r
bK:
	aH = 0
	oX = m.G1
	if oX == 2 {
		goto df
	}
	br = bp
	f4 = aH
	f5 = aH
	f6 = aH
dg:
	o6 = m.G1
	if o6 == 2 {
		goto dh
	}
	f7 = aH
di:
	pd = m.G1
	if pd == 0 {
		goto dj
	}
	gd = aH
	bt = f4
	ge = f5
	bu = f6
dk:
	ph = m.G1
	if ph == 0 {
		goto dl
	}
	dt = ge
dm:
	pk = m.G1
	gl = 0
	if base.B2i32(pk == gl)|base.B2i32(f7 == gl) != 0 {
		goto dn
	}
B:
	pm = m.G1
	if pm == 0 {
		goto do
	}
C:
	pw = m.G1
	if pw == 1 {
		k = i
		l = bp
		n = af
		o = c
		p = u
		q = g
		r = 12
		goto a
	}
	goto bL
df:
	oY = m.G2
	oZ = m.G2
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	*(*int32)(unsafe.Add(a, uint32(oY))) = o0 - 16
	o1 = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(o1)))
	o2 = *(*int32)(unsafe.Add(a, uint32(bq)))
	o3 = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	o4 = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	o5 = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	br = o2
	f4 = o5
	f5 = o3
	f6 = o4
	goto dg
dp:
	pn = m.G2
	po = *(*int32)(unsafe.Add(a, uint32(pn)))
	*(*int32)(unsafe.Add(a, uint32(po))) = 0
	pp = m.G2
	pq = m.G2
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	*(*int32)(unsafe.Add(a, uint32(pp))) = pr + 4
	ps = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(ps)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = br
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = dt
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = bt
	pt = m.G2
	pu = m.G2
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	*(*int32)(unsafe.Add(a, uint32(pt))) = pv + 16
	goto C
dh:
	o7 = m.G2
	o8 = m.G2
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)))
	*(*int32)(unsafe.Add(a, uint32(o7))) = o9 - 4
	pa = m.G2
	pb = *(*int32)(unsafe.Add(a, uint32(pa)))
	pc = *(*int32)(unsafe.Add(a, uint32(pb)))
	f7 = pc
	goto di
dj:
	pe = m.G0
	dr = pe - 16
	m.G0 = dr
	f8 = *(*int32)(unsafe.Add(a, _consts[40]))
	f9 = *(*int32)(unsafe.Add(a, _consts[41]))
	if f9 != 0 {
		bs = f9
		goto D
	}
	ga = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(dr)+8)) = ga
	gb = 0
	gc = *(*int32)(unsafe.Add(a, uint32(ga+28)))
	if gc == gb {
		bs = gb
		goto D
	}
	pf = *(*int32)(unsafe.Add(a, uint32(gc+12)))
	bs = pf
D:
	pg = *(*int32)(unsafe.Add(a, uint32(f8+44)))
	gd = base.B2i32(bs != pg)
	bt = dr
	ge = bs
	bu = f8
	goto dk
dl:
	if gd == 0 {
		goto dq
	}
	gh = *(*int32)(unsafe.Add(a, _consts[41]))
	if gh != 0 {
		ds = gh
		goto E
	}
	gi = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = gi
	gj = 0
	gk = *(*int32)(unsafe.Add(a, uint32(gi+28)))
	if gk == gj {
		ds = gj
		goto E
	}
	pj = *(*int32)(unsafe.Add(a, uint32(gk+12)))
	ds = pj
E:
	dt = ds
	goto dm
dq:
	gf = bu + 48
	pi = *(*int32)(unsafe.Add(a, uint32(gf)))
	gg = pi + 1
	*(*int32)(unsafe.Add(a, uint32(gf))) = gg
	*(*int32)(unsafe.Add(a, uint32(br))) = gg
	goto B
dn:
	m.StepsLeft = b - 1
	Fn7437(m, dt, bu, br)
	a = m.M
	b = m.StepsLeft
	pl = m.G1
	if pl == 1 {
		goto dp
	}
	goto B
do:
	m.G0 = bt + 16
	goto C
bM:
	py = 18620528
	zK = *(*int64)(unsafe.Add(a, _consts[56]))
	jQ = zK + 1
	*(*int64)(unsafe.Add(a, _consts[56])) = jQ
	*(*int64)(unsafe.Add(a, uint32(c+8))) = jQ
	gm = *(*int32)(unsafe.Add(a, _consts[41]))
	if gm != 0 {
		dv = gm
		goto r
	}
	gn = e + 8
	bw = *(*int32)(unsafe.Add(a, _consts[40]))
	pz = *(*int32)(unsafe.Add(a, uint32(bw+184)))
	pA = *(*int32)(unsafe.Add(a, uint32(bw+44)))
	if pz == pA {
	}
	du = bw + 48
	pB = *(*int32)(unsafe.Add(a, uint32(du)))
	gp = pB - 1
	*(*int32)(unsafe.Add(a, uint32(du))) = gp
	*(*int32)(unsafe.Add(a, uint32(gn))) = gp
	pC = *(*int32)(unsafe.Add(a, uint32(du)))
	if pC == 0 {
		goto dr
	}
ds:
	gq = gn
	goto bN
dr:
	*(*int32)(unsafe.Add(a, uint32(bw+44))) = 0
	goto ds
bO:
	gr = 312
	gs = c + gr
	pE = *(*int32)(unsafe.Add(a, uint32(i+28)))
	pF = *(*int32)(unsafe.Add(a, uint32(pE+12)))
	zL = *(*int64)(unsafe.Add(a, uint32(pF+gr)))
	*(*int64)(unsafe.Add(a, uint32(gs))) = zL
	aI = c + 328
	dw = gs
	goto bP
bQ:
	pH = m.G1
	if pH == 2 {
		goto dt
	}
	gt = 0
du:
	pO = m.G1
	if pO == 2 {
		goto dv
	}
	gu = h
dw:
	pV = m.G1
	if pV == 0 {
		goto dx
	}
	bz = gt
dy:
	p1 = m.G1
	gz = 0
	if base.B2i32(p1 == gz)|base.B2i32(gu == gz) != 0 {
		goto dz
	}
dA:
	p3 = m.G1
	if p3 == 0 {
		gB = bz
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	qe = m.G1
	if qe == 1 {
		k = aI
		l = dw
		n = af
		o = c
		p = u
		q = g
		r = 13
		goto a
	}
	aJ = gB
	goto bR
dt:
	pI = m.G2
	pJ = m.G2
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)))
	*(*int32)(unsafe.Add(a, uint32(pI))) = pK - 4
	pL = m.G2
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	gt = pN
	goto du
dB:
	p4 = m.G2
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)))
	*(*int32)(unsafe.Add(a, uint32(p5))) = 0
	p6 = m.G2
	p7 = m.G2
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)))
	gA = 4
	*(*int32)(unsafe.Add(a, uint32(p6))) = p8 + gA
	p9 = m.G2
	qa = *(*int32)(unsafe.Add(a, uint32(p9)))
	*(*int32)(unsafe.Add(a, uint32(qa))) = bz
	qb = m.G2
	qc = m.G2
	qd = *(*int32)(unsafe.Add(a, uint32(qc)))
	*(*int32)(unsafe.Add(a, uint32(qb))) = qd + gA
	gB = 0
	goto F
dv:
	pP = m.G2
	pQ = m.G2
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)))
	*(*int32)(unsafe.Add(a, uint32(pP))) = pR - 4
	pS = m.G2
	pT = *(*int32)(unsafe.Add(a, uint32(pS)))
	pU = *(*int32)(unsafe.Add(a, uint32(pT)))
	gu = pU
	goto dw
dx:
	pW = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if pW == 0 {
		goto dC
	}
dD:
	pY = *(*int32)(unsafe.Add(a, _consts[58]))
	if pY == 0 {
		goto dE
	}
dF:
	dx = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(1408)))
	m.StepsLeft = b - 1
	by = Fn8209(m, dx)
	a = m.M
	b = m.StepsLeft
	if by == 0 {
		goto i
	}
	p0 = int32(*(*uint8)(unsafe.Add(a, uint32(by-4))))
	if p0&3 == 0 {
		goto i
	}
	if dx == 0 {
		goto i
	}
	base.MemoryFill(m, by, int32(0), dx)
i:
	bz = by
	goto dy
dC:
	pX = 1
	*(*uint8)(unsafe.Add(a, _consts[57])) = uint8(pX)
	goto dD
dE:
	a1 = 0
	*(*int64)(unsafe.Add(a, _consts[59])) = a1
	gv = 18648376
	*(*int32)(unsafe.Add(a, _consts[60])) = gv
	*(*int32)(unsafe.Add(a, _consts[61])) = gv
	*(*int64)(unsafe.Add(a, _consts[62])) = a1
	*(*int64)(unsafe.Add(a, _consts[63])) = a1
	*(*int64)(unsafe.Add(a, _consts[64])) = a1
	*(*int32)(unsafe.Add(a, _consts[65])) = -1
	*(*int64)(unsafe.Add(a, _consts[66])) = a1
	gw = 0
	*(*int32)(unsafe.Add(a, _consts[67])) = gw
	bx = int32(*(*int16)(unsafe.Add(a, _consts[68])))
	if bx != 0 {
		goto dG
	}
	*(*int32)(unsafe.Add(a, _consts[69])) = 28
	X = -1
c:
	if 0 < X {
		goto dH
	}
	gy = gw
dI:
	*(*int32)(unsafe.Add(a, _consts[58])) = 18648368
	*(*uint8)(unsafe.Add(a, _consts[70])) = uint8(gy)
	goto dF
dG:
	if -2 < bx {
		goto dJ
	}
	switch bx&255 - 1 {
	case 0:
		gx = 200809
		goto dK
	case 1:
		goto dL
	default:
	case 3:
		goto dM
	case 5, 6:
		goto dN
	case 9:
		goto dO
	case 10:
		goto dP
	}
dJ:
	gx = bx
dK:
	X = gx
	goto c
dO:
	X = 0
	goto c
dN:
	X = 1
	goto c
dP:
	X = 2147483647
	goto c
dM:
	X = 65536
	goto c
dL:
	X = 131072
	goto c
dH:
	pZ = base.I32_rem_u_s(int32(65536), X)
	gy = base.B2i32(pZ == 0)
	goto dI
dz:
	m.StepsLeft = b - 1
	Fn2806(m, bz)
	a = m.M
	b = m.StepsLeft
	p2 = m.G1
	if p2 == 1 {
		goto dB
	}
	goto dA
bS:
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
	*(*int32)(unsafe.Add(a, uint32(aJ+1404))) = c
	goto bT
bU:
	qh = m.G1
	if qh == 2 {
		goto dQ
	}
	dy = cK
	gC = h
	gD = h
	dz = g
	gE = h
	f = c
	dA = h
	dB = h
	gF = h
	gG = h
	dC = h
	dD = h
dR:
	qy = m.G1
	if qy == 2 {
		goto dS
	}
	v = h
dT:
	qF = m.G1
	if qF == 0 {
		goto dU
	}
	bA = dy
	d = gC
	dF = gD
	I = dz
	L = gE
	aK = gF
	P = gG
dV:
	qJ = m.G1
	if qJ == 0 {
		goto dW
	}
	bB = bA
dX:
	qK = m.G1
	gN = 0
	if base.B2i32(qK == gN)|base.B2i32(v == gN) != 0 {
		goto dY
	}
dZ:
	g6 = bB
d0:
	rl = m.G1
	if rl == 0 {
		goto d1
	}
	dM = g6
	bI = dF
	ap = dA
	ag = dB
	bJ = dC
	w = dD
d2:
	rp = m.G1
	if base.B2i32(rp == 0)|base.B2i32(v == 1) != 0 {
		goto d3
	}
	Y = dM
d4:
	rs = m.G1
	if rs == 0 {
		goto d5
	}
d6:
	rt = m.G1
	if base.B2i32(rt == 0)|base.B2i32(v == 2) != 0 {
		goto d7
	}
	x = bJ
d8:
	rZ = m.G1
	if rZ != 0 {
		goto d9
	}
	bK = base.B2i32(x == 0)
ea:
	r0 = m.G1
	if r0 == 0 {
		goto eb
	}
	bL = bK
ec:
	r2 = m.G1
	if base.B2i32(r2 == 0)|base.B2i32(v == 3) != 0 {
		goto ed
	}
	dU = ap
ee:
	sC = m.G1
	if sC == 0 {
		goto ef
	}
	hE = bL
	hF = dU
eg:
	sE = m.G1
	if sE == 0 {
		goto eh
	}
	bP = Y
	dV = hE
	dW = hF
ei:
	sG = m.G1
	if base.B2i32(sG == 0)|base.B2i32(v == 4) != 0 {
		goto ej
	}
	ea = bP
ek:
	uY = m.G1
	if uY == 0 {
		goto el
	}
	ii = ea
	ij = dV
	ik = ag
em:
	as = ii
	eb = ij
	aT = dW
	aU = ik
en:
	u1 = m.G1
	if u1 == 0 {
		goto eo
	}
	cb = as
	ef = eb
ep:
	va = m.G1
	if va == 0 {
		goto eq
	}
	cd = cb
	eh = ef
	ce = L
er:
	vb = m.G1
	if base.B2i32(vb == 0)|base.B2i32(v == 5) != 0 {
		goto es
	}
et:
	vd = m.G1
	if vd == 0 {
		goto eu
	}
ev:
	ei = cd
	cf = eh
	cg = ce
G:
	ve = m.G1
	if ve == 0 {
		goto ew
	}
	ek = ei
ex:
	vj = m.G1
	if vj == 0 {
		goto ey
	}
	eo = ek
	ci = cf
	at = cg
	R = aT
	aj = aU
	U = P
ez:
	vn = m.G1
	if base.B2i32(vn == 0)|base.B2i32(v == 6) != 0 {
		goto eA
	}
	N = eo
eB:
	vq = m.G1
	if vq == 0 {
		goto eC
	}
eD:
	vr = m.G1
	if base.B2i32(vr == 0)|base.B2i32(v == 7) != 0 {
		goto eE
	}
	cj = ci
eF:
	vX = m.G1
	if vX == 0 {
		goto eG
	}
	ck = cj
eH:
	vZ = m.G1
	if base.B2i32(vZ == 0)|base.B2i32(v == 8) != 0 {
		goto eI
	}
	au = at
eJ:
	wz = m.G1
	if wz == 0 {
		goto eK
	}
	cp = N
	av = ck
eL:
	wI = m.G1
	if wI == 0 {
		goto eM
	}
	cq = cp
eN:
	wJ = m.G1
	if base.B2i32(wJ == 0)|base.B2i32(v == 9) != 0 {
		goto eO
	}
eP:
	jh = cq
eQ:
	xk = m.G1
	xl = m.G1
	if xl != 0 {
		goto eR
	}
	eC = *(*int32)(unsafe.Add(a, uint32(f+328)))
	eD = aK + 332
	xm = *(*int32)(unsafe.Add(a, uint32(eD)))
	if eC == xm {
		goto eS
	}
eT:
	aZ = eC
	cx = eD
	ji = base.B2i32(eC == 0)
eU:
	if ji != 0 {
		goto eV
	}
	jj = 1
eW:
	if jj != 0 {
		goto eX
	}
	jm = f
eY:
	xq = m.G1
	if xq == 0 {
		goto eZ
	}
	eF = jm
e0:
	xv = m.G1
	if base.B2i32(xv == 0)|base.B2i32(v == 11) != 0 {
		goto e1
	}
e2:
	x0 = m.G1
	if x0 == 0 {
		goto e3
	}
	eI = aZ
	eJ = av
	eK = au
	eL = eF
	cz = R
	eM = cx
	eN = U
e4:
	x1 = m.G1
	if base.B2i32(x1 == 0)|base.B2i32(v == 12) != 0 {
		goto e5
	}
e6:
	yw = m.G1
	if yw == 0 {
		goto e7
	}
	jz = eI
	jA = eJ
	jB = eK
	jC = eL
	jD = cz
	eQ = eM
	jE = eN
e8:
	yx = m.G1
	if yx == 0 {
		goto e9
	}
	eR = jC
fa:
	yy = m.G1
	if base.B2i32(yy == 0)|base.B2i32(v == 13) != 0 {
		goto fb
	}
fc:
	yA = m.G1
	if yA == 0 {
		goto fd
	}
	base.Wasm_trap_unreachable()
	for {
	}
dQ:
	qi = m.G2
	qj = m.G2
	qk = *(*int32)(unsafe.Add(a, uint32(qj)))
	*(*int32)(unsafe.Add(a, uint32(qi))) = qk - 48
	ql = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(ql)))
	qm = *(*int32)(unsafe.Add(a, uint32(K)))
	qn = *(*int32)(unsafe.Add(a, uint32(K)+8))
	qo = *(*int32)(unsafe.Add(a, uint32(K)+12))
	qp = *(*int32)(unsafe.Add(a, uint32(K)+16))
	qq = *(*int32)(unsafe.Add(a, uint32(K)+20))
	qr = *(*int32)(unsafe.Add(a, uint32(K)+24))
	qs = *(*int32)(unsafe.Add(a, uint32(K)+28))
	qt = *(*int32)(unsafe.Add(a, uint32(K)+32))
	qu = *(*int32)(unsafe.Add(a, uint32(K)+36))
	qv = *(*int32)(unsafe.Add(a, uint32(K)+40))
	qw = *(*int32)(unsafe.Add(a, uint32(K)+44))
	qx = *(*int32)(unsafe.Add(a, uint32(K)+4))
	dy = qx
	gC = qo
	gD = qp
	dz = qn
	gE = qq
	f = qm
	dA = qr
	dB = qs
	gF = qt
	gG = qu
	dC = qv
	dD = qw
	goto dR
b:
	yB = m.G2
	yC = *(*int32)(unsafe.Add(a, uint32(yB)))
	*(*int32)(unsafe.Add(a, uint32(yC))) = H
	yD = m.G2
	yE = m.G2
	yF = *(*int32)(unsafe.Add(a, uint32(yE)))
	*(*int32)(unsafe.Add(a, uint32(yD))) = yF + 4
	yG = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(yG)))
	*(*int32)(unsafe.Add(a, uint32(O))) = B
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(O)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(O)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(O)+32)) = aK
	*(*int32)(unsafe.Add(a, uint32(O)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(O)+40)) = F
	*(*int32)(unsafe.Add(a, uint32(O)+44)) = G
	yH = m.G2
	yI = m.G2
	yJ = *(*int32)(unsafe.Add(a, uint32(yI)))
	*(*int32)(unsafe.Add(a, uint32(yH))) = yJ + 48
	yK = m.G1
	if yK == 1 {
		k = aI
		l = aJ
		n = af
		o = c
		p = u
		q = g
		r = 14
		goto a
	}
	jF = 0
	goto bV
dS:
	qz = m.G2
	qA = m.G2
	qB = *(*int32)(unsafe.Add(a, uint32(qA)))
	*(*int32)(unsafe.Add(a, uint32(qz))) = qB - 4
	qC = m.G2
	qD = *(*int32)(unsafe.Add(a, uint32(qC)))
	qE = *(*int32)(unsafe.Add(a, uint32(qD)))
	v = qE
	goto dT
dU:
	gH = m.G0
	Q = gH + -64
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = dz
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = dy
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = 0
	gI = *(*int32)(unsafe.Add(a, _consts[41]))
	if gI != 0 {
		dE = gI
		goto H
	}
	gJ = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(Q)+28)) = gJ
	gK = 0
	gL = *(*int32)(unsafe.Add(a, uint32(gJ+28)))
	if gL == gK {
		dE = gK
		goto H
	}
	qG = *(*int32)(unsafe.Add(a, uint32(gL+12)))
	dE = qG
H:
	gM = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(Q)+28)) = gM
	qH = *(*int32)(unsafe.Add(a, uint32(f+328)))
	*(*int32)(unsafe.Add(a, uint32(Q)+60)) = 10
	qI = *(*int32)(unsafe.Add(a, _consts[41]))
	bA = qI
	d = Q
	dF = gH
	I = gM
	L = qH
	aK = dE
	P = 1
	goto dV
dW:
	if bA != 0 {
		g6 = bA
		goto d0
	}
	bB = d + 56
	goto dX
dY:
	aL = 0
	qL = m.G1
	if qL == 2 {
		goto fe
	}
	bD = bB
	gO = aL
	gP = aL
	gQ = aL
ff:
	qU = m.G1
	if qU == 2 {
		goto fg
	}
	gR = aL
fh:
	q1 = m.G1
	if q1 == 0 {
		goto fi
	}
	gX = aL
	bF = gO
	gY = gP
	bG = gQ
fj:
	q5 = m.G1
	if q5 == 0 {
		goto fk
	}
	dI = gY
fl:
	q8 = m.G1
	g5 = 0
	if base.B2i32(q8 == g5)|base.B2i32(gR == g5) != 0 {
		goto fm
	}
I:
	ra = m.G1
	if ra == 0 {
		goto fn
	}
J:
	rk = m.G1
	if rk == 1 {
		y = bB
		z = dF
		A = L
		B = f
		C = dA
		D = dB
		E = P
		F = dC
		G = dD
		H = 0
		goto b
	}
	goto dZ
fe:
	qM = m.G2
	qN = m.G2
	qO = *(*int32)(unsafe.Add(a, uint32(qN)))
	*(*int32)(unsafe.Add(a, uint32(qM))) = qO - 16
	qP = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(qP)))
	qQ = *(*int32)(unsafe.Add(a, uint32(bC)))
	qR = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	qS = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	qT = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	bD = qQ
	gO = qT
	gP = qR
	gQ = qS
	goto ff
fo:
	rb = m.G2
	rc = *(*int32)(unsafe.Add(a, uint32(rb)))
	*(*int32)(unsafe.Add(a, uint32(rc))) = 0
	rd = m.G2
	re = m.G2
	rf = *(*int32)(unsafe.Add(a, uint32(re)))
	*(*int32)(unsafe.Add(a, uint32(rd))) = rf + 4
	rg = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(rg)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bD
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = dI
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = bG
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = bF
	rh = m.G2
	ri = m.G2
	rj = *(*int32)(unsafe.Add(a, uint32(ri)))
	*(*int32)(unsafe.Add(a, uint32(rh))) = rj + 16
	goto J
fg:
	qV = m.G2
	qW = m.G2
	qX = *(*int32)(unsafe.Add(a, uint32(qW)))
	*(*int32)(unsafe.Add(a, uint32(qV))) = qX - 4
	qY = m.G2
	qZ = *(*int32)(unsafe.Add(a, uint32(qY)))
	q0 = *(*int32)(unsafe.Add(a, uint32(qZ)))
	gR = q0
	goto fh
fi:
	q2 = m.G0
	dG = q2 - 16
	m.G0 = dG
	gS = *(*int32)(unsafe.Add(a, _consts[40]))
	gT = *(*int32)(unsafe.Add(a, _consts[41]))
	if gT != 0 {
		bE = gT
		goto K
	}
	gU = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(dG)+8)) = gU
	gV = 0
	gW = *(*int32)(unsafe.Add(a, uint32(gU+28)))
	if gW == gV {
		bE = gV
		goto K
	}
	q3 = *(*int32)(unsafe.Add(a, uint32(gW+12)))
	bE = q3
K:
	q4 = *(*int32)(unsafe.Add(a, uint32(gS+44)))
	gX = base.B2i32(bE != q4)
	bF = dG
	gY = bE
	bG = gS
	goto fj
fk:
	if gX == 0 {
		goto fp
	}
	g1 = *(*int32)(unsafe.Add(a, _consts[41]))
	if g1 != 0 {
		dH = g1
		goto L
	}
	g2 = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(bF)+12)) = g2
	g3 = 0
	g4 = *(*int32)(unsafe.Add(a, uint32(g2+28)))
	if g4 == g3 {
		dH = g3
		goto L
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(g4+12)))
	dH = q7
L:
	dI = dH
	goto fl
fp:
	gZ = bG + 48
	q6 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g0 = q6 + 1
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g0
	*(*int32)(unsafe.Add(a, uint32(bD))) = g0
	goto I
fm:
	m.StepsLeft = b - 1
	Fn7437(m, dI, bG, bD)
	a = m.M
	b = m.StepsLeft
	q9 = m.G1
	if q9 == 1 {
		goto fo
	}
	goto I
fn:
	m.G0 = bF + 16
	goto J
d1:
	if P != 0 {
		goto fq
	}
fr:
	g7 = 16
	g8 = L + g7
	g9 = int32(*(*uint16)(unsafe.Add(a, uint32(g8))))
	rm = g9 | 8
	*(*uint16)(unsafe.Add(a, uint32(g8))) = uint16(rm)
	ha = 28
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 10
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = dJ
	hb = 12
	hc = *(*int32)(unsafe.Add(a, uint32(I+hb)))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(I+ha)))
	dK = *(*int32)(unsafe.Add(a, uint32(hd+g7)))
	rn = *(*int32)(unsafe.Add(a, uint32(dK+44)))
	he = *(*int32)(unsafe.Add(a, uint32(hd+hb)))
	hf = base.B2i32(rn != he)
	if hf == dJ {
		goto fs
	}
	dL = dJ
ft:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dL
	dM = dL
	bI = hf
	ap = he
	ag = hc
	bJ = dK
	w = g9 << (uint(ha) % 32) >> 31 & 6
	goto d2
fq:
	*(*int32)(unsafe.Add(a, uint32(aK+332))) = L
	goto fr
fs:
	ro = *(*int32)(unsafe.Add(a, uint32(dK+48)))
	dL = ro
	goto ft
d3:
	m.StepsLeft = b - 1
	rq = Fn2944(m, 24600)
	a = m.M
	b = m.StepsLeft
	hg = 1
	rr = m.G1
	if rr == hg {
		y = dM
		z = bI
		A = L
		B = f
		C = ap
		D = ag
		E = P
		F = bJ
		G = w
		H = hg
		goto b
	}
	Y = rq
	goto d4
d5:
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[71]))) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = Y
	goto d6
d7:
	ru = m.G1
	if ru == 2 {
		goto fu
	}
	s = Y
	hi = 0
fv:
	rB = m.G0
	rC = m.G1
	if rC != 0 {
		goto fw
	}
	dN = rB
fx:
	rD = m.G1
	rE = m.G1
	if rE == 2 {
		goto fy
	}
	hj = 0
fz:
	if base.B2i32(rD == 0)|base.B2i32(hj == 0) != 0 {
		goto fA
	}
	hl = s
fB:
	rO = m.G1
	if rO == 0 {
		goto fC
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	rY = m.G1
	if rY == 1 {
		y = Y
		z = bI
		A = L
		B = f
		C = ap
		D = ag
		E = P
		F = bJ
		G = w
		H = 2
		goto b
	}
	x = hn
	goto d8
fD:
	rP = m.G2
	rQ = *(*int32)(unsafe.Add(a, uint32(rP)))
	*(*int32)(unsafe.Add(a, uint32(rQ))) = 0
	rR = m.G2
	rS = m.G2
	rT = *(*int32)(unsafe.Add(a, uint32(rS)))
	*(*int32)(unsafe.Add(a, uint32(rR))) = rT + 4
	rU = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(rU)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = s
	*(*int32)(unsafe.Add(a, uint32(hm)+4)) = dN
	rV = m.G2
	rW = m.G2
	rX = *(*int32)(unsafe.Add(a, uint32(rW)))
	*(*int32)(unsafe.Add(a, uint32(rV))) = rX + 8
	hn = 0
	goto M
fu:
	rv = m.G2
	rw = m.G2
	rx = *(*int32)(unsafe.Add(a, uint32(rw)))
	*(*int32)(unsafe.Add(a, uint32(rv))) = rx - 8
	ry = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(ry)))
	rz = *(*int32)(unsafe.Add(a, uint32(hh)))
	rA = *(*int32)(unsafe.Add(a, uint32(hh)+4))
	s = rz
	hi = rA
	goto fv
fw:
	dN = hi
	goto fx
fy:
	rF = m.G2
	rG = m.G2
	rH = *(*int32)(unsafe.Add(a, uint32(rG)))
	*(*int32)(unsafe.Add(a, uint32(rF))) = rH - 4
	rI = m.G2
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)))
	rK = *(*int32)(unsafe.Add(a, uint32(rJ)))
	hj = rK
	goto fz
fA:
	rL = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[71])))
	switch rL {
	case 0:
		goto fE
	case 1:
		goto fF
	default:
	case 3:
		goto fG
	}
	m.StepsLeft = b - 1
	Fn8100(m, 16946646, 16886370, 108, 16837513)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
j:
	rN = m.G1
	if rN == 1 {
		goto fD
	}
	hl = dO
	goto fB
fE:
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[72]))) = 0
	*(*int32)(unsafe.Add(a, _consts[73])) = s
	*(*int32)(unsafe.Add(a, uint32(s+4))) = s + 24584
	*(*int32)(unsafe.Add(a, uint32(s))) = s + 8
	*(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[74]))) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[75])) = s
	m.StepsLeft = b - 1
	Fn8223(m, s)
	a = m.M
	b = m.StepsLeft
	dO = -1
	goto j
fG:
	m.StepsLeft = b - 1
	Fn8224(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[71]))) = 2
	*(*int32)(unsafe.Add(a, _consts[73])) = 0
	rM = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[74])))
	dO = rM
	goto j
fF:
	m.StepsLeft = b - 1
	Fn8224(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[71]))) = 2
	hk = 0
	*(*int32)(unsafe.Add(a, _consts[73])) = hk
	dO = hk
	goto j
fC:
	m.G0 = dN
	hn = hl
	goto M
d9:
	bK = bI
	goto ea
eb:
	if bK != 0 {
		hE = bK
		hF = ap
		goto eg
	}
	r1 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	bL = r1
	goto ec
ed:
	aM = 0
	r3 = m.G1
	if r3 == 2 {
		goto fH
	}
	bN = bL
	ho = aM
	hp = aM
	hq = aM
fI:
	sc = m.G1
	if sc == 2 {
		goto fJ
	}
	hr = aM
fK:
	sj = m.G1
	sk = m.G1
	if sk != 0 {
		goto fL
	}
	hs = 12
	ht = *(*int32)(unsafe.Add(a, uint32(bN+hs)))
	hu = 16
	hv = ht + hu
	sl = *(*int32)(unsafe.Add(a, uint32(hv)))
	hw = 0
	*(*int32)(unsafe.Add(a, uint32(hv))) = hw
	hx = *(*int32)(unsafe.Add(a, uint32(bN+28)))
	hy = *(*int32)(unsafe.Add(a, uint32(hx+hu)))
	sm = *(*int32)(unsafe.Add(a, uint32(hy+44)))
	sn = *(*int32)(unsafe.Add(a, uint32(hx+hs)))
	if sm == sn {
		goto fM
	}
	dP = hw
fN:
	hz = *(*int32)(unsafe.Add(a, uint32(ht+20)))
	dQ = sl
	dR = hz
	dS = dP
	hA = base.B2i32(dP == hz)
fO:
	if hA != 0 {
		goto fP
	}
	hB = 1
fQ:
	dT = 0
	sp = m.G1
	if base.B2i32(sp == dT)|base.B2i32(hr == dT) != 0 {
		goto fR
	}
	hC = dT
fS:
	if hC != 0 {
		goto fT
	}
fU:
	sr = m.G1
	if sr == 0 {
		goto fV
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	sB = m.G1
	if sB == 1 {
		y = Y
		z = bL
		A = L
		B = f
		C = ap
		D = ag
		E = P
		F = x
		G = w
		H = 3
		goto b
	}
	dU = hD
	goto ee
fH:
	r4 = m.G2
	r5 = m.G2
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)))
	*(*int32)(unsafe.Add(a, uint32(r4))) = r6 - 16
	r7 = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(r7)))
	r8 = *(*int32)(unsafe.Add(a, uint32(bM)))
	r9 = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	sa = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	sb = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	bN = r8
	ho = sb
	hp = r9
	hq = sa
	goto fI
fW:
	ss = m.G2
	st = *(*int32)(unsafe.Add(a, uint32(ss)))
	*(*int32)(unsafe.Add(a, uint32(st))) = 0
	su = m.G2
	sv = m.G2
	sw = *(*int32)(unsafe.Add(a, uint32(sv)))
	*(*int32)(unsafe.Add(a, uint32(su))) = sw + 4
	sx = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(sx)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bN
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = dR
	*(*int32)(unsafe.Add(a, uint32(bO)+8)) = dS
	*(*int32)(unsafe.Add(a, uint32(bO)+12)) = dQ
	sy = m.G2
	sz = m.G2
	sA = *(*int32)(unsafe.Add(a, uint32(sz)))
	*(*int32)(unsafe.Add(a, uint32(sy))) = sA + 16
	hD = 0
	goto N
fJ:
	sd = m.G2
	se = m.G2
	sf = *(*int32)(unsafe.Add(a, uint32(se)))
	*(*int32)(unsafe.Add(a, uint32(sd))) = sf - 4
	sg = m.G2
	sh = *(*int32)(unsafe.Add(a, uint32(sg)))
	si = *(*int32)(unsafe.Add(a, uint32(sh)))
	hr = si
	goto fK
fL:
	dQ = ho
	dR = hp
	dS = hq
	hA = aM
	goto fO
fM:
	so = *(*int32)(unsafe.Add(a, uint32(hy+48)))
	dP = so
	goto fN
fP:
	hB = sj
	goto fQ
fR:
	hC = hB
	goto fS
fT:
	m.StepsLeft = b - 1
	Fn7443(m, dR, dS)
	a = m.M
	b = m.StepsLeft
	sq = m.G1
	if sq == 1 {
		goto fW
	}
	goto fU
fV:
	hD = dQ
	goto N
ef:
	sD = *(*int32)(unsafe.Add(a, uint32(d)+52))
	as = Y
	eb = sD
	aT = dU
	aU = ag
	goto en
eh:
	hG = d + 28
	*(*int32)(unsafe.Add(a, uint32(I+12))) = hG
	sF = *(*int32)(unsafe.Add(a, _consts[76]))
	bP = sF
	dV = hG
	dW = 0
	goto ei
ej:
	sH = m.G1
	if sH == 2 {
		goto fX
	}
	aO = bP
	hH = h
	dX = h
	hI = h
	bQ = L
fY:
	sR = m.G1
	if sR == 2 {
		goto fZ
	}
	aP = h
f0:
	sY = m.G1
	if sY == 0 {
		goto f1
	}
	bR = hH
	bS = hI
f2:
	sZ = m.G1
	hL = 0
	if base.B2i32(sZ == hL)|base.B2i32(aP == hL) != 0 {
		goto f3
	}
	ah = dX
f4:
	tu = m.G1
	if base.B2i32(tu == 0)|base.B2i32(aP == 1) != 0 {
		goto f5
	}
	ai = aO
f6:
	t9 = m.G1
	if t9 == 0 {
		goto f7
	}
	b3 = bR
f8:
	ub = m.G1
	if base.B2i32(ub == 0)|base.B2i32(aP == 2) != 0 {
		goto f9
	}
ga:
	ud = m.G1
	if base.B2i32(ud == 0)|base.B2i32(aP == 3) != 0 {
		goto gb
	}
gc:
	uN = m.G1
	if uN == 0 {
		goto gd
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	uX = m.G1
	if uX == 1 {
		y = bP
		z = dV
		A = L
		B = f
		C = dW
		D = ag
		E = P
		F = x
		G = w
		H = 4
		goto b
	}
	ea = ih
	goto ek
fX:
	sI = m.G2
	sJ = m.G2
	sK = *(*int32)(unsafe.Add(a, uint32(sJ)))
	*(*int32)(unsafe.Add(a, uint32(sI))) = sK - 20
	sL = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(sL)))
	sM = *(*int32)(unsafe.Add(a, uint32(aN)))
	sN = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	sO = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	sP = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	sQ = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	aO = sM
	hH = sN
	dX = sQ
	hI = sO
	bQ = sP
	goto fY
e:
	uO = m.G2
	uP = *(*int32)(unsafe.Add(a, uint32(uO)))
	*(*int32)(unsafe.Add(a, uint32(uP))) = b9
	uQ = m.G2
	uR = m.G2
	uS = *(*int32)(unsafe.Add(a, uint32(uR)))
	*(*int32)(unsafe.Add(a, uint32(uQ))) = uS + 4
	uT = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(uT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = b6
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = bQ
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = b7
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = bS
	*(*int32)(unsafe.Add(a, uint32(aS)+16)) = b8
	uU = m.G2
	uV = m.G2
	uW = *(*int32)(unsafe.Add(a, uint32(uV)))
	*(*int32)(unsafe.Add(a, uint32(uU))) = uW + 20
	ih = 0
	goto O
fZ:
	sS = m.G2
	sT = m.G2
	sU = *(*int32)(unsafe.Add(a, uint32(sT)))
	*(*int32)(unsafe.Add(a, uint32(sS))) = sU - 4
	sV = m.G2
	sW = *(*int32)(unsafe.Add(a, uint32(sV)))
	sX = *(*int32)(unsafe.Add(a, uint32(sW)))
	aP = sX
	goto f0
f1:
	hJ = m.G0
	hK = hJ - 16
	m.G0 = hK
	bR = hJ
	bS = hK
	goto f2
f3:
	s0 = m.G1
	if s0 == 2 {
		goto ge
	}
	bU = bQ
	dY = aO
	dZ = 18012304
	d0 = 264
gf:
	s9 = m.G1
	ta = m.G1
	if ta == 2 {
		goto gg
	}
	hM = 0
gh:
	if base.B2i32(s9 == 0)|base.B2i32(hM == 0) != 0 {
		goto gi
	}
	hN = bU
gj:
	tj = m.G1
	if tj == 0 {
		goto gk
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	tt = m.G1
	if tt == 1 {
		b6 = aO
		b7 = bR
		b8 = dX
		b9 = 0
		goto e
	}
	ah = hO
	goto f4
ge:
	s1 = m.G2
	s2 = m.G2
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)))
	*(*int32)(unsafe.Add(a, uint32(s1))) = s3 - 16
	s4 = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(s4)))
	s5 = *(*int32)(unsafe.Add(a, uint32(bT)))
	s6 = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	s7 = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	s8 = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	bU = s5
	dY = s6
	dZ = s8
	d0 = s7
	goto gf
gl:
	tk = m.G2
	tl = *(*int32)(unsafe.Add(a, uint32(tk)))
	*(*int32)(unsafe.Add(a, uint32(tl))) = 0
	tm = m.G2
	tn = m.G2
	to = *(*int32)(unsafe.Add(a, uint32(tn)))
	*(*int32)(unsafe.Add(a, uint32(tm))) = to + 4
	tp = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(tp)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bU
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = dY
	*(*int32)(unsafe.Add(a, uint32(bV)+8)) = d0
	*(*int32)(unsafe.Add(a, uint32(bV)+12)) = dZ
	tq = m.G2
	tr = m.G2
	ts = *(*int32)(unsafe.Add(a, uint32(tr)))
	*(*int32)(unsafe.Add(a, uint32(tq))) = ts + 16
	hO = 0
	goto P
gg:
	tb = m.G2
	tc = m.G2
	td = *(*int32)(unsafe.Add(a, uint32(tc)))
	*(*int32)(unsafe.Add(a, uint32(tb))) = td - 4
	te = m.G2
	tf = *(*int32)(unsafe.Add(a, uint32(te)))
	tg = *(*int32)(unsafe.Add(a, uint32(tf)))
	hM = tg
	goto gh
gi:
	m.StepsLeft = b - 1
	th = Fn2826(m, bU, dY, d0, dZ)
	a = m.M
	b = m.StepsLeft
	ti = m.G1
	if ti == 1 {
		goto gl
	}
	hN = th
	goto gj
gk:
	hO = hN
	goto P
f5:
	bW = 0
	tv = m.G1
	if tv == 2 {
		goto gm
	}
	Z = ah
	aq = 18012304
	aQ = bW
	hP = bW
gn:
	tE = m.G1
	if tE == 2 {
		goto gp
	}
	d1 = bW
gq:
	tL = m.G1
	if tL != 0 {
		goto gr
	}
	ar = base.B2i32(Z == 0)
gs:
	tM = m.G1
	if tM == 0 {
		goto gt
	}
	hS = bW
	bY = aQ
	bZ = ar
gu:
	tO = m.G1
	if tO == 0 {
		goto gv
	}
gw:
	tP = m.G1
	hU = 0
	if base.B2i32(tP == hU)|base.B2i32(d1 == hU) != 0 {
		goto gx
	}
gy:
	tR = m.G1
	if tR == 0 {
		goto gz
	}
gA:
	tS = m.G1
	if tS == 0 {
		goto gB
	}
	b0 = bY
	b1 = bZ
k:
	tU = m.G1
	if tU == 0 {
		goto gC
	}
	d3 = aq
gD:
	tW = m.G1
	if base.B2i32(tW == 0)|base.B2i32(d1 == 1) != 0 {
		goto gE
	}
gF:
	tY = m.G1
	if tY == 0 {
		goto gG
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	h3 = 1
	t8 = m.G1
	if t8 == h3 {
		b6 = aO
		b7 = bR
		b8 = ah
		b9 = h3
		goto e
	}
	ai = h2
	goto f6
gm:
	tw = m.G2
	tx = m.G2
	ty = *(*int32)(unsafe.Add(a, uint32(tx)))
	*(*int32)(unsafe.Add(a, uint32(tw))) = ty - 16
	tz = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(tz)))
	tA = *(*int32)(unsafe.Add(a, uint32(bX)))
	tB = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	tC = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	tD = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	Z = tA
	aq = tB
	aQ = tD
	hP = tC
	goto gn
R:
	tZ = m.G2
	t0 = *(*int32)(unsafe.Add(a, uint32(tZ)))
	*(*int32)(unsafe.Add(a, uint32(t0))) = h1
	t1 = m.G2
	t2 = m.G2
	t3 = *(*int32)(unsafe.Add(a, uint32(t2)))
	*(*int32)(unsafe.Add(a, uint32(t1))) = t3 + 4
	t4 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(t4)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = Z
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = hY
	*(*int32)(unsafe.Add(a, uint32(b2)+8)) = h0
	*(*int32)(unsafe.Add(a, uint32(b2)+12)) = hZ
	t5 = m.G2
	t6 = m.G2
	t7 = *(*int32)(unsafe.Add(a, uint32(t6)))
	*(*int32)(unsafe.Add(a, uint32(t5))) = t7 + 16
	h2 = 0
	goto Q
gp:
	tF = m.G2
	tG = m.G2
	tH = *(*int32)(unsafe.Add(a, uint32(tG)))
	*(*int32)(unsafe.Add(a, uint32(tF))) = tH - 4
	tI = m.G2
	tJ = *(*int32)(unsafe.Add(a, uint32(tI)))
	tK = *(*int32)(unsafe.Add(a, uint32(tJ)))
	d1 = tK
	goto gq
gr:
	ar = hP
	goto gs
gt:
	if ar != 0 {
		b0 = aQ
		b1 = ar
		goto k
	}
	if Z&3 != 0 {
		b0 = aQ
		b1 = ar
		goto k
	}
	tN = *(*int32)(unsafe.Add(a, uint32(Z)))
	if tN&31 != 12 {
		b0 = aQ
		b1 = ar
		goto k
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(Z+16)))
	hR = hQ & -2
	hS = hR
	bY = hQ
	bZ = hR
	goto gu
gv:
	d2 = hS
gH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aq == d2 {
		goto gA
	}
	hT = *(*int32)(unsafe.Add(a, uint32(d2+52)))
	if hT != 0 {
		d2 = hT
		goto gH
	}
	goto gw
gx:
	m.StepsLeft = b - 1
	Fn2371(m, bZ, aq)
	a = m.M
	b = m.StepsLeft
	tQ = m.G1
	if tQ == 1 {
		hY = aq
		hZ = bY
		h0 = bZ
		h1 = 0
		goto R
	}
	goto gy
gz:
	base.Wasm_trap_unreachable()
	for {
	}
gB:
	hV = Z + 20
	if bY&1 != 0 {
		goto gI
	}
	tT = *(*int32)(unsafe.Add(a, uint32(hV)))
	hW = tT
gJ:
	h2 = hW
	goto Q
gI:
	hW = hV
	goto gJ
gC:
	tV = *(*int32)(unsafe.Add(a, uint32(aq)))
	d3 = tV
	goto gD
gE:
	m.StepsLeft = b - 1
	Fn2372(m, Z, d3)
	a = m.M
	b = m.StepsLeft
	hX = 1
	tX = m.G1
	if tX == hX {
		hY = d3
		hZ = b0
		h0 = b1
		h1 = hX
		goto R
	}
	goto gF
gG:
	base.Wasm_trap_unreachable()
	for {
	}
f7:
	h4 = *(*int32)(unsafe.Add(a, _consts[41]))
	if h4 != 0 {
		d4 = h4
		goto S
	}
	h5 = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(bS)+12)) = h5
	h6 = 0
	h7 = *(*int32)(unsafe.Add(a, uint32(h5+28)))
	if h7 == h6 {
		d4 = h6
		goto S
	}
	ua = *(*int32)(unsafe.Add(a, uint32(h7+12)))
	d4 = ua
S:
	*(*int32)(unsafe.Add(a, uint32(ai+12))) = d4
	h8 = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(ai+16))) = h8
	b3 = h8
	goto f8
f9:
	m.StepsLeft = b - 1
	Fn7232(m, ai, ah, b3)
	a = m.M
	b = m.StepsLeft
	uc = m.G1
	if uc == 1 {
		b6 = ai
		b7 = b3
		b8 = ah
		b9 = 2
		goto e
	}
	goto ga
gb:
	h9 = 0
	ue = m.G1
	if ue == 2 {
		goto gK
	}
	d6 = ai
	b4 = bQ
	ia = h9
gL:
	um = m.G1
	if um == 2 {
		goto gM
	}
	d7 = h9
gN:
	ut = m.G1
	if ut == 0 {
		goto gO
	}
	b5 = d6
	d8 = ia
gP:
	ux = m.G1
	ic = 0
	if base.B2i32(ux == ic)|base.B2i32(d7 == ic) != 0 {
		goto gQ
	}
	aR = b4
gR:
	uA = m.G1
	if base.B2i32(uA == 0)|base.B2i32(d7 == 1) != 0 {
		goto gS
	}
gT:
	uC = m.G1
	if uC == 0 {
		goto gU
	}
T:
	uM = m.G1
	if uM == 1 {
		b6 = ai
		b7 = b3
		b8 = ah
		b9 = 3
		goto e
	}
	goto gc
gK:
	uf = m.G2
	ug = m.G2
	uh = *(*int32)(unsafe.Add(a, uint32(ug)))
	*(*int32)(unsafe.Add(a, uint32(uf))) = uh - 12
	ui = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(ui)))
	uj = *(*int32)(unsafe.Add(a, uint32(d5)))
	uk = *(*int32)(unsafe.Add(a, uint32(d5)+8))
	ul = *(*int32)(unsafe.Add(a, uint32(d5)+4))
	d6 = uj
	b4 = ul
	ia = uk
	goto gL
U:
	uD = m.G2
	uE = *(*int32)(unsafe.Add(a, uint32(uD)))
	*(*int32)(unsafe.Add(a, uint32(uE))) = ig
	uF = m.G2
	uG = m.G2
	uH = *(*int32)(unsafe.Add(a, uint32(uG)))
	*(*int32)(unsafe.Add(a, uint32(uF))) = uH + 4
	uI = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(uI)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = b5
	*(*int32)(unsafe.Add(a, uint32(d9)+4)) = ie
	*(*int32)(unsafe.Add(a, uint32(d9)+8)) = d8
	uJ = m.G2
	uK = m.G2
	uL = *(*int32)(unsafe.Add(a, uint32(uK)))
	*(*int32)(unsafe.Add(a, uint32(uJ))) = uL + 12
	goto T
gM:
	un = m.G2
	uo = m.G2
	up = *(*int32)(unsafe.Add(a, uint32(uo)))
	*(*int32)(unsafe.Add(a, uint32(un))) = up - 4
	uq = m.G2
	ur = *(*int32)(unsafe.Add(a, uint32(uq)))
	us = *(*int32)(unsafe.Add(a, uint32(ur)))
	d7 = us
	goto gN
gO:
	uu = *(*int32)(unsafe.Add(a, _consts[77]))
	ib = 24
	uv = *(*int32)(unsafe.Add(a, uint32(d6+ib)))
	uw = *(*int32)(unsafe.Add(a, uint32(uv+ib)))
	b5 = uw
	d8 = uu
	goto gP
gQ:
	m.StepsLeft = b - 1
	uy = Fn2824(m, b4, d8)
	a = m.M
	b = m.StepsLeft
	uz = m.G1
	if uz == 1 {
		ie = b4
		ig = 0
		goto U
	}
	aR = uy
	goto gR
gS:
	m.StepsLeft = b - 1
	Fn2829(m, aR)
	a = m.M
	b = m.StepsLeft
	id = 1
	uB = m.G1
	if uB == id {
		ie = aR
		ig = id
		goto U
	}
	goto gT
gU:
	*(*int32)(unsafe.Add(a, uint32(b5+12))) = aR
	*(*int32)(unsafe.Add(a, uint32(aR+20))) = b5
	goto T
gd:
	m.G0 = bS + 16
	ih = ah
	goto O
el:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = ea
	uZ = *(*int32)(unsafe.Add(a, uint32(d)+40))
	u0 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ii = u0
	ij = I
	ik = uZ
	goto em
eo:
	il = eb + 12
	*(*int32)(unsafe.Add(a, uint32(il))) = aU
	u2 = m.G0
	ec = u2 - 16
	m.G0 = ec
	if as == 0 {
		goto l
	}
	u3 = *(*int32)(unsafe.Add(a, _consts[40]))
	if u3 != 0 {
		goto gV
	}
	m.StepsLeft = b - 1
	Fn8210(m, as)
	a = m.M
	b = m.StepsLeft
l:
	m.G0 = ec + 16
	if w == 0 {
		goto gW
	}
gX:
	cb = base.B2i32(x == 0)
	ef = il
	goto ep
gV:
	im = *(*int32)(unsafe.Add(a, _consts[41]))
	if im == 0 {
		goto gY
	}
	aV = im
gZ:
	if aV == 0 {
		ca = aV
		goto f
	}
	u5 = *(*int32)(unsafe.Add(a, _consts[78]))
	if u5 != 0 {
		ca = aV
		goto f
	}
	u6 = *(*int32)(unsafe.Add(a, uint32(aV+328)))
	m.StepsLeft = b - 1
	Fn2890(m, u6, as)
	a = m.M
	b = m.StepsLeft
	goto l
f:
	m.StepsLeft = b - 1
	u7 = Fn2800(m, ca)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2890(m, u7, as)
	a = m.M
	b = m.StepsLeft
	goto l
gY:
	ed = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(ec)+12)) = ed
	ee = 0
	if ed == ee {
		ca = ee
		goto f
	}
	in = *(*int32)(unsafe.Add(a, uint32(ed+28)))
	if in == 0 {
		ca = ee
		goto f
	}
	u4 = *(*int32)(unsafe.Add(a, uint32(in+12)))
	aV = u4
	goto gZ
gW:
	io = L + 16
	u8 = int32(*(*uint16)(unsafe.Add(a, uint32(io))))
	u9 = u8 & 65527
	*(*uint16)(unsafe.Add(a, uint32(io))) = uint16(u9)
	goto gX
eq:
	if cb != 0 {
		ei = cb
		cf = ef
		cg = L
		goto G
	}
	if P != 0 {
		goto g0
	}
g1:
	eg = f + 328
	cc = *(*int32)(unsafe.Add(a, uint32(eg)))
	ip = base.B2i32(cc == 0)
	if cc == 0 {
		ei = eg
		cf = ip
		cg = cc
		goto G
	}
	cd = eg
	eh = ip
	ce = cc
	goto er
g0:
	*(*int32)(unsafe.Add(a, uint32(aK+332))) = 0
	goto g1
es:
	m.StepsLeft = b - 1
	Fn2913(m, ce)
	a = m.M
	b = m.StepsLeft
	vc = m.G1
	if vc == 1 {
		y = cd
		z = eh
		A = ce
		B = f
		C = aT
		D = aU
		E = P
		F = x
		G = w
		H = 5
		goto b
	}
	goto et
eu:
	*(*int32)(unsafe.Add(a, uint32(cd))) = 0
	goto ev
ew:
	iq = *(*int32)(unsafe.Add(a, _consts[41]))
	if iq == 0 {
		goto g2
	}
	it = iq
g3:
	ek = it
	goto ex
g2:
	ir = d + 56
	ch = *(*int32)(unsafe.Add(a, _consts[40]))
	vf = *(*int32)(unsafe.Add(a, uint32(ch+184)))
	vg = *(*int32)(unsafe.Add(a, uint32(ch+44)))
	if vf == vg {
	}
	ej = ch + 48
	vh = *(*int32)(unsafe.Add(a, uint32(ej)))
	is = vh - 1
	*(*int32)(unsafe.Add(a, uint32(ej))) = is
	*(*int32)(unsafe.Add(a, uint32(ir))) = is
	vi = *(*int32)(unsafe.Add(a, uint32(ej)))
	if vi == 0 {
		goto g4
	}
g5:
	it = ir
	goto g3
g4:
	*(*int32)(unsafe.Add(a, uint32(ch+44))) = 0
	goto g5
ey:
	if aT != 0 {
		eI = ek
		eJ = cf
		eK = cg
		eL = f
		cz = aT
		eM = aU
		eN = P
		goto e4
	}
	vk = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 10
	el = 0
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = el
	iu = 12
	iv = *(*int32)(unsafe.Add(a, uint32(I+iu)))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = iv
	iw = *(*int32)(unsafe.Add(a, uint32(I+28)))
	em = *(*int32)(unsafe.Add(a, uint32(iw+16)))
	vl = *(*int32)(unsafe.Add(a, uint32(em+44)))
	ix = *(*int32)(unsafe.Add(a, uint32(iw+iu)))
	iy = base.B2i32(vl != ix)
	if iy == el {
		goto g6
	}
	en = el
g7:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = en
	eo = en
	ci = iy
	at = ix
	R = iv
	aj = vk
	U = em
	goto ez
g6:
	vm = *(*int32)(unsafe.Add(a, uint32(em+48)))
	en = vm
	goto g7
eA:
	m.StepsLeft = b - 1
	vo = Fn2944(m, 24600)
	a = m.M
	b = m.StepsLeft
	vp = m.G1
	if vp == 1 {
		y = eo
		z = ci
		A = at
		B = f
		C = R
		D = aj
		E = U
		F = x
		G = w
		H = 6
		goto b
	}
	N = vo
	goto eB
eC:
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[71]))) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = N
	goto eD
eE:
	vs = m.G1
	if vs == 2 {
		goto g8
	}
	t = N
	iA = 0
g9:
	vz = m.G0
	vA = m.G1
	if vA != 0 {
		goto ha
	}
	ep = vz
hb:
	vB = m.G1
	vC = m.G1
	if vC == 2 {
		goto hc
	}
	iB = 0
hd:
	if base.B2i32(vB == 0)|base.B2i32(iB == 0) != 0 {
		goto he
	}
	iD = t
hf:
	vM = m.G1
	if vM == 0 {
		goto hg
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	vW = m.G1
	if vW == 1 {
		y = N
		z = ci
		A = at
		B = f
		C = R
		D = aj
		E = U
		F = x
		G = w
		H = 7
		goto b
	}
	cj = iF
	goto eF
hh:
	vN = m.G2
	vO = *(*int32)(unsafe.Add(a, uint32(vN)))
	*(*int32)(unsafe.Add(a, uint32(vO))) = 0
	vP = m.G2
	vQ = m.G2
	vR = *(*int32)(unsafe.Add(a, uint32(vQ)))
	*(*int32)(unsafe.Add(a, uint32(vP))) = vR + 4
	vS = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(vS)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = t
	*(*int32)(unsafe.Add(a, uint32(iE)+4)) = ep
	vT = m.G2
	vU = m.G2
	vV = *(*int32)(unsafe.Add(a, uint32(vU)))
	*(*int32)(unsafe.Add(a, uint32(vT))) = vV + 8
	iF = 0
	goto V
g8:
	vt = m.G2
	vu = m.G2
	vv = *(*int32)(unsafe.Add(a, uint32(vu)))
	*(*int32)(unsafe.Add(a, uint32(vt))) = vv - 8
	vw = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(vw)))
	vx = *(*int32)(unsafe.Add(a, uint32(iz)))
	vy = *(*int32)(unsafe.Add(a, uint32(iz)+4))
	t = vx
	iA = vy
	goto g9
ha:
	ep = iA
	goto hb
hc:
	vD = m.G2
	vE = m.G2
	vF = *(*int32)(unsafe.Add(a, uint32(vE)))
	*(*int32)(unsafe.Add(a, uint32(vD))) = vF - 4
	vG = m.G2
	vH = *(*int32)(unsafe.Add(a, uint32(vG)))
	vI = *(*int32)(unsafe.Add(a, uint32(vH)))
	iB = vI
	goto hd
he:
	vJ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[71])))
	switch vJ {
	case 0:
		goto hi
	case 1:
		goto hj
	default:
	case 3:
		goto hk
	}
	m.StepsLeft = b - 1
	Fn8100(m, 16946646, 16886370, 108, 16837513)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
m:
	vL = m.G1
	if vL == 1 {
		goto hh
	}
	iD = eq
	goto hf
hi:
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[72]))) = 0
	*(*int32)(unsafe.Add(a, _consts[73])) = t
	*(*int32)(unsafe.Add(a, uint32(t+4))) = t + 24584
	*(*int32)(unsafe.Add(a, uint32(t))) = t + 8
	*(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[74]))) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[75])) = t
	m.StepsLeft = b - 1
	Fn8223(m, t)
	a = m.M
	b = m.StepsLeft
	eq = -1
	goto m
hk:
	m.StepsLeft = b - 1
	Fn8224(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[71]))) = 2
	*(*int32)(unsafe.Add(a, _consts[73])) = 0
	vK = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[74])))
	eq = vK
	goto m
hj:
	m.StepsLeft = b - 1
	Fn8224(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[71]))) = 2
	iC = 0
	*(*int32)(unsafe.Add(a, _consts[73])) = iC
	eq = iC
	goto m
hg:
	m.G0 = ep
	iF = iD
	goto V
eG:
	if cj == 0 {
		jz = N
		jA = cj
		jB = at
		jC = f
		jD = R
		eQ = aj
		jE = U
		goto e8
	}
	vY = *(*int32)(unsafe.Add(a, uint32(d)+60))
	ck = vY
	goto eH
eI:
	aW = 0
	v0 = m.G1
	if v0 == 2 {
		goto hl
	}
	cm = ck
	iG = aW
	iH = aW
	iI = aW
hm:
	v9 = m.G1
	if v9 == 2 {
		goto hn
	}
	iJ = aW
ho:
	wg = m.G1
	wh = m.G1
	if wh != 0 {
		goto hp
	}
	iK = 12
	iL = *(*int32)(unsafe.Add(a, uint32(cm+iK)))
	iM = 16
	iN = iL + iM
	wi = *(*int32)(unsafe.Add(a, uint32(iN)))
	iO = 0
	*(*int32)(unsafe.Add(a, uint32(iN))) = iO
	iP = *(*int32)(unsafe.Add(a, uint32(cm+28)))
	iQ = *(*int32)(unsafe.Add(a, uint32(iP+iM)))
	wj = *(*int32)(unsafe.Add(a, uint32(iQ+44)))
	wk = *(*int32)(unsafe.Add(a, uint32(iP+iK)))
	if wj == wk {
		goto hq
	}
	er = iO
hr:
	iR = *(*int32)(unsafe.Add(a, uint32(iL+20)))
	es = wi
	et = iR
	eu = er
	iS = base.B2i32(er == iR)
hs:
	if iS != 0 {
		goto ht
	}
	iT = 1
hu:
	ev = 0
	wm = m.G1
	if base.B2i32(wm == ev)|base.B2i32(iJ == ev) != 0 {
		goto hv
	}
	iU = ev
hw:
	if iU != 0 {
		goto hx
	}
hy:
	wo = m.G1
	if wo == 0 {
		goto hz
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	wy = m.G1
	if wy == 1 {
		y = N
		z = ck
		A = at
		B = f
		C = R
		D = aj
		E = U
		F = x
		G = w
		H = 8
		goto b
	}
	au = iV
	goto eJ
hl:
	v1 = m.G2
	v2 = m.G2
	v3 = *(*int32)(unsafe.Add(a, uint32(v2)))
	*(*int32)(unsafe.Add(a, uint32(v1))) = v3 - 16
	v4 = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(v4)))
	v5 = *(*int32)(unsafe.Add(a, uint32(cl)))
	v6 = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	v7 = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	v8 = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	cm = v5
	iG = v8
	iH = v6
	iI = v7
	goto hm
hA:
	wp = m.G2
	wq = *(*int32)(unsafe.Add(a, uint32(wp)))
	*(*int32)(unsafe.Add(a, uint32(wq))) = 0
	wr = m.G2
	ws = m.G2
	wt = *(*int32)(unsafe.Add(a, uint32(ws)))
	*(*int32)(unsafe.Add(a, uint32(wr))) = wt + 4
	wu = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(wu)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cm
	*(*int32)(unsafe.Add(a, uint32(cn)+4)) = et
	*(*int32)(unsafe.Add(a, uint32(cn)+8)) = eu
	*(*int32)(unsafe.Add(a, uint32(cn)+12)) = es
	wv = m.G2
	ww = m.G2
	wx = *(*int32)(unsafe.Add(a, uint32(ww)))
	*(*int32)(unsafe.Add(a, uint32(wv))) = wx + 16
	iV = 0
	goto W
hn:
	wa = m.G2
	wb = m.G2
	wc = *(*int32)(unsafe.Add(a, uint32(wb)))
	*(*int32)(unsafe.Add(a, uint32(wa))) = wc - 4
	wd = m.G2
	we = *(*int32)(unsafe.Add(a, uint32(wd)))
	wf = *(*int32)(unsafe.Add(a, uint32(we)))
	iJ = wf
	goto ho
hp:
	es = iG
	et = iH
	eu = iI
	iS = aW
	goto hs
hq:
	wl = *(*int32)(unsafe.Add(a, uint32(iQ+48)))
	er = wl
	goto hr
ht:
	iT = wg
	goto hu
hv:
	iU = iT
	goto hw
hx:
	m.StepsLeft = b - 1
	Fn7443(m, et, eu)
	a = m.M
	b = m.StepsLeft
	wn = m.G1
	if wn == 1 {
		goto hA
	}
	goto hy
hz:
	iV = es
	goto W
eK:
	wA = *(*int32)(unsafe.Add(a, uint32(d)+60))
	iW = wA + 12
	*(*int32)(unsafe.Add(a, uint32(iW))) = R
	wB = m.G0
	ew = wB - 16
	m.G0 = ew
	if N == 0 {
		goto n
	}
	wC = *(*int32)(unsafe.Add(a, _consts[40]))
	if wC != 0 {
		goto hB
	}
	m.StepsLeft = b - 1
	Fn8210(m, N)
	a = m.M
	b = m.StepsLeft
n:
	m.G0 = ew + 16
	wH = *(*int32)(unsafe.Add(a, _consts[41]))
	cp = wH
	av = iW
	goto eL
hB:
	iX = *(*int32)(unsafe.Add(a, _consts[41]))
	if iX == 0 {
		goto hC
	}
	aX = iX
hD:
	if aX == 0 {
		co = aX
		goto g
	}
	wE = *(*int32)(unsafe.Add(a, _consts[78]))
	if wE != 0 {
		co = aX
		goto g
	}
	wF = *(*int32)(unsafe.Add(a, uint32(aX+328)))
	m.StepsLeft = b - 1
	Fn2890(m, wF, N)
	a = m.M
	b = m.StepsLeft
	goto n
g:
	m.StepsLeft = b - 1
	wG = Fn2800(m, co)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2890(m, wG, N)
	a = m.M
	b = m.StepsLeft
	goto n
hC:
	ex = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(ew)+12)) = ex
	ey = 0
	if ex == ey {
		co = ey
		goto g
	}
	iY = *(*int32)(unsafe.Add(a, uint32(ex+28)))
	if iY == 0 {
		co = ey
		goto g
	}
	wD = *(*int32)(unsafe.Add(a, uint32(iY+12)))
	aX = wD
	goto hD
eM:
	if cp != 0 {
		jh = cp
		goto eQ
	}
	cq = d + 28
	goto eN
eO:
	aY = 0
	wK = m.G1
	if wK == 2 {
		goto hE
	}
	cs = cq
	iZ = aY
	i0 = aY
	i1 = aY
hF:
	wT = m.G1
	if wT == 2 {
		goto hG
	}
	i2 = aY
hH:
	w0 = m.G1
	if w0 == 0 {
		goto hI
	}
	i8 = aY
	cu = iZ
	i9 = i0
	cv = i1
hJ:
	w4 = m.G1
	if w4 == 0 {
		goto hK
	}
	eB = i9
hL:
	w7 = m.G1
	jg = 0
	if base.B2i32(w7 == jg)|base.B2i32(i2 == jg) != 0 {
		goto hM
	}
X:
	w9 = m.G1
	if w9 == 0 {
		goto hN
	}
Y:
	xj = m.G1
	if xj == 1 {
		y = cq
		z = av
		A = au
		B = f
		C = R
		D = aj
		E = U
		F = x
		G = w
		H = 9
		goto b
	}
	goto eP
hE:
	wL = m.G2
	wM = m.G2
	wN = *(*int32)(unsafe.Add(a, uint32(wM)))
	*(*int32)(unsafe.Add(a, uint32(wL))) = wN - 16
	wO = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(wO)))
	wP = *(*int32)(unsafe.Add(a, uint32(cr)))
	wQ = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	wR = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	wS = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	cs = wP
	iZ = wS
	i0 = wQ
	i1 = wR
	goto hF
hO:
	xa = m.G2
	xb = *(*int32)(unsafe.Add(a, uint32(xa)))
	*(*int32)(unsafe.Add(a, uint32(xb))) = 0
	xc = m.G2
	xd = m.G2
	xe = *(*int32)(unsafe.Add(a, uint32(xd)))
	*(*int32)(unsafe.Add(a, uint32(xc))) = xe + 4
	xf = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(xf)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cs
	*(*int32)(unsafe.Add(a, uint32(cw)+4)) = eB
	*(*int32)(unsafe.Add(a, uint32(cw)+8)) = cv
	*(*int32)(unsafe.Add(a, uint32(cw)+12)) = cu
	xg = m.G2
	xh = m.G2
	xi = *(*int32)(unsafe.Add(a, uint32(xh)))
	*(*int32)(unsafe.Add(a, uint32(xg))) = xi + 16
	goto Y
hG:
	wU = m.G2
	wV = m.G2
	wW = *(*int32)(unsafe.Add(a, uint32(wV)))
	*(*int32)(unsafe.Add(a, uint32(wU))) = wW - 4
	wX = m.G2
	wY = *(*int32)(unsafe.Add(a, uint32(wX)))
	wZ = *(*int32)(unsafe.Add(a, uint32(wY)))
	i2 = wZ
	goto hH
hI:
	w1 = m.G0
	ez = w1 - 16
	m.G0 = ez
	i3 = *(*int32)(unsafe.Add(a, _consts[40]))
	i4 = *(*int32)(unsafe.Add(a, _consts[41]))
	if i4 != 0 {
		ct = i4
		goto Z
	}
	i5 = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(ez)+8)) = i5
	i6 = 0
	i7 = *(*int32)(unsafe.Add(a, uint32(i5+28)))
	if i7 == i6 {
		ct = i6
		goto Z
	}
	w2 = *(*int32)(unsafe.Add(a, uint32(i7+12)))
	ct = w2
Z:
	w3 = *(*int32)(unsafe.Add(a, uint32(i3+44)))
	i8 = base.B2i32(ct != w3)
	cu = ez
	i9 = ct
	cv = i3
	goto hJ
hK:
	if i8 == 0 {
		goto hP
	}
	jc = *(*int32)(unsafe.Add(a, _consts[41]))
	if jc != 0 {
		eA = jc
		goto aa
	}
	jd = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(cu)+12)) = jd
	je = 0
	jf = *(*int32)(unsafe.Add(a, uint32(jd+28)))
	if jf == je {
		eA = je
		goto aa
	}
	w6 = *(*int32)(unsafe.Add(a, uint32(jf+12)))
	eA = w6
aa:
	eB = eA
	goto hL
hP:
	ja = cv + 48
	w5 = *(*int32)(unsafe.Add(a, uint32(ja)))
	jb = w5 + 1
	*(*int32)(unsafe.Add(a, uint32(ja))) = jb
	*(*int32)(unsafe.Add(a, uint32(cs))) = jb
	goto X
hM:
	m.StepsLeft = b - 1
	Fn7437(m, eB, cv, cs)
	a = m.M
	b = m.StepsLeft
	w8 = m.G1
	if w8 == 1 {
		goto hO
	}
	goto X
hN:
	m.G0 = cu + 16
	goto Y
eR:
	aZ = jh
	cx = aj
	ji = av
	goto eU
eS:
	*(*int32)(unsafe.Add(a, uint32(eD))) = 0
	goto eT
eV:
	jj = xk
	goto eW
eX:
	xn = m.G1
	if base.B2i32(xn == 0)|base.B2i32(v == 10) != 0 {
		goto hQ
	}
hR:
	xp = m.G1
	if xp == 0 {
		goto hS
	}
	jl = f
hT:
	jm = jl
	goto eY
hQ:
	m.StepsLeft = b - 1
	Fn2913(m, aZ)
	a = m.M
	b = m.StepsLeft
	xo = m.G1
	if xo == 1 {
		y = aZ
		z = av
		A = au
		B = f
		C = R
		D = cx
		E = U
		F = x
		G = w
		H = 10
		goto b
	}
	goto hR
hS:
	jk = f + 328
	*(*int32)(unsafe.Add(a, uint32(jk))) = 0
	jl = jk
	goto hT
eZ:
	jn = *(*int32)(unsafe.Add(a, _consts[41]))
	if jn == 0 {
		goto hU
	}
	jq = jn
hV:
	eF = jq
	goto e0
hU:
	jo = d + 28
	cy = *(*int32)(unsafe.Add(a, _consts[40]))
	xr = *(*int32)(unsafe.Add(a, uint32(cy+184)))
	xs = *(*int32)(unsafe.Add(a, uint32(cy+44)))
	if xr == xs {
	}
	eE = cy + 48
	xt = *(*int32)(unsafe.Add(a, uint32(eE)))
	jp = xt - 1
	*(*int32)(unsafe.Add(a, uint32(eE))) = jp
	*(*int32)(unsafe.Add(a, uint32(jo))) = jp
	xu = *(*int32)(unsafe.Add(a, uint32(eE)))
	if xu == 0 {
		goto hW
	}
hX:
	jq = jo
	goto hV
hW:
	*(*int32)(unsafe.Add(a, uint32(cy+44))) = 0
	goto hX
e1:
	xw = m.G1
	if xw == 2 {
		goto hY
	}
	eG = I
hZ:
	xD = m.G1
	if xD == 2 {
		goto h0
	}
	jr = 0
h1:
	xK = m.G1
	if xK == 0 {
		goto h2
	}
	eH = eG
h3:
	xM = m.G1
	jt = 0
	if base.B2i32(xM == jt)|base.B2i32(jr == jt) != 0 {
		goto h4
	}
h5:
	xO = m.G1
	if xO == 0 {
		goto h6
	}
h7:
	xZ = m.G1
	if xZ == 1 {
		y = aZ
		z = av
		A = au
		B = eF
		C = R
		D = cx
		E = U
		F = x
		G = w
		H = 11
		goto b
	}
	goto e2
hY:
	xx = m.G2
	xy = m.G2
	xz = *(*int32)(unsafe.Add(a, uint32(xy)))
	*(*int32)(unsafe.Add(a, uint32(xx))) = xz - 4
	xA = m.G2
	xB = *(*int32)(unsafe.Add(a, uint32(xA)))
	xC = *(*int32)(unsafe.Add(a, uint32(xB)))
	eG = xC
	goto hZ
h8:
	xP = m.G2
	xQ = *(*int32)(unsafe.Add(a, uint32(xP)))
	*(*int32)(unsafe.Add(a, uint32(xQ))) = 0
	xR = m.G2
	xS = m.G2
	xT = *(*int32)(unsafe.Add(a, uint32(xS)))
	ju = 4
	*(*int32)(unsafe.Add(a, uint32(xR))) = xT + ju
	xU = m.G2
	xV = *(*int32)(unsafe.Add(a, uint32(xU)))
	*(*int32)(unsafe.Add(a, uint32(xV))) = eH
	xW = m.G2
	xX = m.G2
	xY = *(*int32)(unsafe.Add(a, uint32(xX)))
	*(*int32)(unsafe.Add(a, uint32(xW))) = xY + ju
	goto h7
h0:
	xE = m.G2
	xF = m.G2
	xG = *(*int32)(unsafe.Add(a, uint32(xF)))
	*(*int32)(unsafe.Add(a, uint32(xE))) = xG - 4
	xH = m.G2
	xI = *(*int32)(unsafe.Add(a, uint32(xH)))
	xJ = *(*int32)(unsafe.Add(a, uint32(xI)))
	jr = xJ
	goto h1
h2:
	js = *(*int32)(unsafe.Add(a, uint32(eG+12)))
	*(*int32)(unsafe.Add(a, uint32(js+16))) = au
	xL = *(*int32)(unsafe.Add(a, uint32(js+8)))
	eH = xL
	goto h3
h4:
	m.StepsLeft = b - 1
	Fn8012(m, eH)
	a = m.M
	b = m.StepsLeft
	xN = m.G1
	if xN == 1 {
		goto h8
	}
	goto h5
h6:
	base.Wasm_trap_unreachable()
	for {
	}
e3:
	base.Wasm_trap_unreachable()
	for {
	}
e5:
	x2 = m.G1
	if x2 == 2 {
		goto h9
	}
	eO = I
ia:
	x9 = m.G1
	if x9 == 2 {
		goto ib
	}
	jv = 0
ic:
	yg = m.G1
	if yg == 0 {
		goto id
	}
	eP = eO
ie:
	yi = m.G1
	jx = 0
	if base.B2i32(yi == jx)|base.B2i32(jv == jx) != 0 {
		goto ig
	}
ih:
	yk = m.G1
	if yk == 0 {
		goto ii
	}
ij:
	yv = m.G1
	if yv == 1 {
		y = eI
		z = eJ
		A = eK
		B = eL
		C = cz
		D = eM
		E = eN
		F = x
		G = w
		H = 12
		goto b
	}
	goto e6
h9:
	x3 = m.G2
	x4 = m.G2
	x5 = *(*int32)(unsafe.Add(a, uint32(x4)))
	*(*int32)(unsafe.Add(a, uint32(x3))) = x5 - 4
	x6 = m.G2
	x7 = *(*int32)(unsafe.Add(a, uint32(x6)))
	x8 = *(*int32)(unsafe.Add(a, uint32(x7)))
	eO = x8
	goto ia
ik:
	yl = m.G2
	ym = *(*int32)(unsafe.Add(a, uint32(yl)))
	*(*int32)(unsafe.Add(a, uint32(ym))) = 0
	yn = m.G2
	yo = m.G2
	yp = *(*int32)(unsafe.Add(a, uint32(yo)))
	jy = 4
	*(*int32)(unsafe.Add(a, uint32(yn))) = yp + jy
	yq = m.G2
	yr = *(*int32)(unsafe.Add(a, uint32(yq)))
	*(*int32)(unsafe.Add(a, uint32(yr))) = eP
	ys = m.G2
	yt = m.G2
	yu = *(*int32)(unsafe.Add(a, uint32(yt)))
	*(*int32)(unsafe.Add(a, uint32(ys))) = yu + jy
	goto ij
ib:
	ya = m.G2
	yb = m.G2
	yc = *(*int32)(unsafe.Add(a, uint32(yb)))
	*(*int32)(unsafe.Add(a, uint32(ya))) = yc - 4
	yd = m.G2
	ye = *(*int32)(unsafe.Add(a, uint32(yd)))
	yf = *(*int32)(unsafe.Add(a, uint32(ye)))
	jv = yf
	goto ic
id:
	jw = *(*int32)(unsafe.Add(a, uint32(eO+12)))
	*(*int32)(unsafe.Add(a, uint32(jw+16))) = cz
	yh = *(*int32)(unsafe.Add(a, uint32(jw+8)))
	eP = yh
	goto ie
ig:
	m.StepsLeft = b - 1
	Fn8012(m, eP)
	a = m.M
	b = m.StepsLeft
	yj = m.G1
	if yj == 1 {
		goto ik
	}
	goto ih
ii:
	base.Wasm_trap_unreachable()
	for {
	}
e7:
	base.Wasm_trap_unreachable()
	for {
	}
e9:
	*(*int32)(unsafe.Add(a, uint32(I+12))) = d + 28
	eR = d + 8
	goto fa
fb:
	m.StepsLeft = b - 1
	Fn6436(m, eQ, eR)
	a = m.M
	b = m.StepsLeft
	yz = m.G1
	if yz == 1 {
		y = jz
		z = jA
		A = jB
		B = eR
		C = jD
		D = eQ
		E = jE
		F = x
		G = w
		H = 13
		goto b
	}
	goto fc
fd:
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e + 4
	yM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.G0 = e + 32
	m.StepsLeft = b
	return yM
au:
	yO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a0 = yO
	cD = e + 8
	goto av
aw:
	m.StepsLeft = b - 1
	yQ = Fn5015(m, cD)
	a = m.M
	b = m.StepsLeft
	yR = m.G1
	if yR == 1 {
		k = a0
		l = cD
		n = cA
		o = cB
		p = cC
		q = g
		r = 15
		goto a
	}
	cE = yQ
	goto ax
ay:
	jI = 0
	yT = m.G1
	if yT == 2 {
		goto il
	}
	cF = a0
	cG = cE
	jJ = jI
im:
	y1 = m.G1
	if y1 == 2 {
		goto in
	}
	eT = jI
io:
	y8 = m.G1
	if y8 != 0 {
		goto ip
	}
	cH = base.B2i32(cG == 2)
iq:
	y9 = m.G1
	if y9 == 0 {
		goto ir
	}
	cI = cH
is:
	zb = m.G1
	jK = 0
	if base.B2i32(zb == jK)|base.B2i32(eT == jK) != 0 {
		goto it
	}
iu:
	jL = cI
iv:
	ze = m.G1
	if base.B2i32(ze == 0)|base.B2i32(eT == 1) != 0 {
		goto iw
	}
ix:
	zg = m.G1
	if zg == 0 {
		goto iy
	}
iz:
	zq = m.G1
	if zq == 1 {
		k = a0
		l = cE
		n = cA
		o = cB
		p = cC
		q = g
		r = 16
		goto a
	}
	goto az
il:
	yU = m.G2
	yV = m.G2
	yW = *(*int32)(unsafe.Add(a, uint32(yV)))
	*(*int32)(unsafe.Add(a, uint32(yU))) = yW - 12
	yX = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(yX)))
	yY = *(*int32)(unsafe.Add(a, uint32(eS)))
	yZ = *(*int32)(unsafe.Add(a, uint32(eS)+4))
	y0 = *(*int32)(unsafe.Add(a, uint32(eS)+8))
	cF = yY
	cG = yZ
	jJ = y0
	goto im
ab:
	zh = m.G2
	zi = *(*int32)(unsafe.Add(a, uint32(zh)))
	*(*int32)(unsafe.Add(a, uint32(zi))) = jO
	zj = m.G2
	zk = m.G2
	zl = *(*int32)(unsafe.Add(a, uint32(zk)))
	*(*int32)(unsafe.Add(a, uint32(zj))) = zl + 4
	zm = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(zm)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = cF
	*(*int32)(unsafe.Add(a, uint32(eU)+4)) = cG
	*(*int32)(unsafe.Add(a, uint32(eU)+8)) = jN
	zn = m.G2
	zo = m.G2
	zp = *(*int32)(unsafe.Add(a, uint32(zo)))
	*(*int32)(unsafe.Add(a, uint32(zn))) = zp + 12
	goto iz
in:
	y2 = m.G2
	y3 = m.G2
	y4 = *(*int32)(unsafe.Add(a, uint32(y3)))
	*(*int32)(unsafe.Add(a, uint32(y2))) = y4 - 4
	y5 = m.G2
	y6 = *(*int32)(unsafe.Add(a, uint32(y5)))
	y7 = *(*int32)(unsafe.Add(a, uint32(y6)))
	eT = y7
	goto io
ip:
	cH = jJ
	goto iq
ir:
	if cH != 0 {
		jL = cH
		goto iv
	}
	za = *(*int32)(unsafe.Add(a, _consts[79]))
	cI = za
	goto is
it:
	m.StepsLeft = b - 1
	zc = Fn6853(m, cF, cI, cG)
	a = m.M
	b = m.StepsLeft
	zd = m.G1
	if zd == 1 {
		jN = cI
		jO = 0
		goto ab
	}
	goto iu
iw:
	m.StepsLeft = b - 1
	Fn2474(m, cF)
	a = m.M
	b = m.StepsLeft
	jM = 1
	zf = m.G1
	if zf == jM {
		jN = jL
		jO = jM
		goto ab
	}
	goto ix
iy:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	zt = *(*int32)(unsafe.Add(a, uint32(cJ+4)))
	*(*int32)(unsafe.Add(a, uint32(e))) = zt
	zu = *(*int32)(unsafe.Add(a, _consts[29]))
	eZ = zu
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn2345(m, eZ, 16932516, e)
	a = m.M
	b = m.StepsLeft
	zw = m.G1
	if zw == 1 {
		k = eZ
		l = cJ
		n = eW
		o = eX
		p = eY
		q = g
		r = 17
		goto a
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6000(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, gV, gW, gX, gY, gZ, W, g0, g1, g2, g3, g4, g5, g6, g7, g8 int32
	var g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho int32
	var hp, hq, hr, f, eb, ec, cN, cO, cP, cQ, cR, ed, cS, cT, cU, cV int32
	var cW, cX, ee, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, hs int32
	var ht, hu, hv, hw, hx, hy, n, hz, hA, bp, hB, hC, ef, da, aj, aL int32
	var hD, hE, eg, eh, bq, db, hF, ei, dc, hG, ej, hH, hI, br, hJ, dd int32
	var ek, el, hK, hL, aE, bs, em, hM, en, hN, de, eo, ep, eq, c, j int32
	var k, er, es, g, h, i, et, eu, o, p, q, ev, ew, ex, ey, ez int32
	var eA, Y, eB, r, Z, eC, eD, eE, eF, s, eG, hO, eH, eI, l, df int32
	var eJ, eK, eL, eM, af, aM, aN, au, ag, ay, hP, az, bt, dg, a8, aO int32
	var hQ, hR, eN, hS, d, hT, hU, hV, aF, eO, eP, hW, eQ, eR, bu, bv int32
	var dh, ap, hX, hY, hZ, e, h0, eS, di, h1, h2, bw, U, a9, h3, h4 int32
	var h5, aP, h6, h7, ba, h8, eT, h9, ia, ac, ib, ic, bb, bx, id, eU int32
	var ie, ig, by, ih, eV, eW, dj, bc, ad, ii, eX, eY, eZ, e0, dk, aa int32
	var ij, ik, il, dl, im, bz, in, io, bA, ip, iq, ir, bB, is, it, bC int32
	var iu, iv, iw, dm, ix, e1, dn, bd, iy, iz, iA, do, iB, bD, iC, iD int32
	var bE, iE, iF, iG, bF, iH, iI, bG, iJ, iK, iL, dp, iM, e2, dq, e3 int32
	var iN, e4, e5, e6, e7, ab, e8, e9, fa, as, ah, iO, iP, bH, aQ, iQ int32
	var fb, iR, iS, iT, bI, iU, iV, iW, bJ, iX, iY, iZ, a2, i0, i1, i2 int32
	var aR, bK, i3, i4, i5, bL, i6, i7, i8, aS, i9, ja, jb, dr, jc, jd int32
	var je, bM, jf, fc, fd, fe, aq, aG, aH, jg, bN, bO, jh, ff, fg, fh int32
	var ds, aT, dt, ji, jj, jk, av, jl, jm, bP, fi, fj, jn, du, bQ, bR int32
	var jo, fk, aA, fl, jp, bS, jq, jr, js, dv, jt, fm, dw, fn, fo, fp int32
	var fq, dx, dy, a3, ju, bT, fr, dz, bU, aU, jv, jw, bV, jx, jy, jz int32
	var bW, jA, jB, a4, jC, jD, jE, bX, jF, fs, aV, aw, ax, jG, jH, be int32
	var jI, ft, jJ, jK, jL, fu, dA, jM, dB, bY, bZ, b0, b1, b2, b3, jN int32
	var b4, aW, aX, at, aY, ak, al, am, an, ao, jO, bf, jP, jQ, jR, jS int32
	var jT, b5, jU, b6, jV, aI, dC, ai, dD, b7, aJ, aZ, jW, jX, jY, ae int32
	var jZ, b8, j0, fv, fw, b9, aK, j1, j2, j3, dE, j4, j5, ca, j6, j7 int32
	var j8, dF, j9, ka, bg, fx, kb, kc, kd, fy, fz, ke, kf, fA, fB, fC int32
	var fD, fE, fF, fG, fH, fI, cb, cc, cd, ce, kg, kh, ki, cf, kj, fJ int32
	var fK, fL, fM, fN, fO, fP, fQ, kk, fR, fS, fT, fU, fV, bh, fW, cg int32
	var ch, ar, aB, kl, dG, ci, km, fX, fY, cj, ck, kn, fZ, ko, kp, kq int32
	var f0, cl, kr, f1, f2, ks, kt, dH, ku, kv, f3, f4, aC, a0, kw, cm int32
	var kx, f5, dI, dJ, f6, ky, dK, f7, kz, kA, dL, dM, cn, f8, a5, dN int32
	var co, dO, bi, kB, cp, kC, kD, kE, kF, kG, cq, kH, kI, kJ, kK, a1 int32
	var f9, ga, gb, kL, kM, kN, kO, kP, kQ, kR, cr, kS, kT, gc, kU, dP int32
	var aD, kV, gd, cs, kW, ge, dQ, kX, gf, kY, kZ, ct, k0, k1, gg, k2 int32
	var dR, k3, gh, gi, k4, k5, k6, dS, dT, dU, k7, k8, k9, la, lb, lc int32
	var cu, ld, le, lf, gj, lg, bj, lh, cv, li, dV, gk, gl, lj, dW, gm int32
	var gn, lk, ll, gp, dX, lm, gq, bk, gr, gs, gt, gu, ln, gv, lo, gw int32
	var lp, bl, a6, bm, cw, bn, bo, a7, lq, lr, gx, gy, cx, gz, gA, ls int32
	var lt, lu, gB, cy, lv, gC, gD, lw, lx, dY, gE, ly, gF, gG, gH, cz int32
	var lz, cA, cB, lA, lB, lC, dZ, lD, d0, d1, cC, d2, cD, cE, cF, cG int32
	var cH, lE, lF, lG, d3, d4, d5, gI, gJ, cI, gK, lH, gL, gM, gN, cJ int32
	var cK, d6, d7, lI, gO, lJ, lK, lL, gP, cL, lM, gQ, gR, lN, lO, d8 int32
	var lP, lQ, gS, lR, cM, d9, ea, lS, lT, lU, gT, lV, lW, lX, t, u int32
	var v, w, x, y, z, A, B, C, D, E, F, G, H, I, J, K int32
	var L, N, O, P, Q, R, S, T, lY, lZ, l1, l2, l3, l4, X, l5 int32
	var l6, l7 int32
	var gU int64
	V = 0
	gV = m.G1
	if gV == 2 {
		goto w
	}
	f = l0
	eb = V
	ec = V
	cN = V
	cO = V
	cP = V
	cQ = V
	cR = V
	ed = V
	cS = V
	cT = V
	cU = V
	cV = V
	cW = V
	cX = V
	ee = V
	cY = V
	cZ = V
	c0 = V
	c1 = V
	c2 = V
	c3 = V
	c4 = V
	c5 = V
	c6 = V
	c7 = V
	c8 = V
	c9 = V
x:
	hs = m.G1
	if hs == 2 {
		goto y
	}
	n = V
z:
	hz = m.G1
	if hz == 0 {
		goto A
	}
	da = eb
	aj = ed
	aL = ee
B:
	hD = m.G1
	if hD == 0 {
		goto C
	}
	bq = da
	db = ec
D:
	hF = m.G1
	if bq != 0 {
		goto E
	}
	ei = 1
F:
	dc = 0
	hG = m.G1
	if base.B2i32(hG == dc)|base.B2i32(n == dc) != 0 {
		goto G
	}
	ej = dc
H:
	if ej != 0 {
		goto I
	}
	br = db
J:
	hJ = m.G1
	if hJ == 0 {
		goto K
	}
	ep = bq
	eq = br
	c = cP
	j = cS
	k = cT
	er = cU
	es = cW
	g = cX
	h = cY
	i = cZ
	et = c0
	eu = c5
	o = c6
	p = c7
	q = c8
L:
	ev = ep
	ew = eq
	ex = cN
	ey = cO
	ez = cQ
	eA = cR
	Y = er
	eB = cV
	r = es
	Z = et
	eC = c1
	eD = c2
	eE = c3
	eF = c4
	s = eu
	eG = c9
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hO = m.G1
	if hO == 0 {
		goto N
	}
	eI = ev
	l = eG
O:
	df = eI
	eJ = ew
	eK = ex
	eL = ey
	eM = ez
	af = eA
	aM = eB
	aN = eC
	au = eD
	ag = eE
	ay = eF
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hP = m.G1
	if hP != 0 {
		goto Q
	}
	az = df & 1
R:
	bt = eJ
	dg = eK
	a8 = eL
	aO = eM
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hQ = m.G1
	if base.B2i32(hQ == 0)|base.B2i32(n == 1) != 0 {
		goto T
	}
	d = bt
U:
	hT = m.G1
	if hT == 0 {
		goto V
	}
	dh = dg
	ap = a8
W:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(n == 2) != 0 {
		goto X
	}
	e = aO
Y:
	h0 = m.G1
	if h0 == 0 {
		goto Z
	}
	di = dh
aa:
	h1 = m.G1
	if h1 == 0 {
		goto ab
	}
	bw = az
	U = aM
	a9 = aN
ac:
	h3 = m.G1
	if base.B2i32(h3 == 0)|base.B2i32(n == 3) != 0 {
		goto ad
	}
	aP = bw
ae:
	h6 = m.G1
	if h6 == 0 {
		goto af
	}
	ba = di
ag:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(n == 4) != 0 {
		goto ah
	}
	ac = ay
ai:
	ib = m.G1
	if ib == 0 {
		goto aj
	}
	bb = ba
	bx = a9
ak:
	id = m.G1
	if base.B2i32(id == 0)|base.B2i32(n == 5) != 0 {
		goto al
	}
	by = aP
am:
	ih = m.G1
	if ih == 0 {
		goto an
	}
	eW = by
ao:
	dj = eW
	bc = bb
	ad = bx
ap:
	ii = m.G1
	if ii == 0 {
		goto aq
	}
	dk = dj
	aa = au
ar:
	ij = m.G1
	if base.B2i32(ij == 0)|base.B2i32(n == 6) != 0 {
		goto as
	}
	dl = dk
at:
	im = m.G1
	if im != 0 {
		goto au
	}
	bz = base.B2i32(dl != 1)
av:
	in = m.G1
	if in == 0 {
		goto aw
	}
	bA = bz
ax:
	ip = m.G1
	if base.B2i32(ip == 0)|base.B2i32(n == 7) != 0 {
		goto ay
	}
	bB = bA
az:
	is = m.G1
	if is == 0 {
		goto aA
	}
	bC = bc
aB:
	iu = m.G1
	if base.B2i32(iu == 0)|base.B2i32(n == 8) != 0 {
		goto aC
	}
	dm = bB
aD:
	ix = m.G1
	if dm != 0 {
		goto aE
	}
	e1 = 1
aF:
	if e1 == 0 {
		goto c
	}
	dn = dm
	bd = bC
aG:
	iy = m.G1
	if base.B2i32(iy == 0)|base.B2i32(n == 9) != 0 {
		goto aH
	}
	do = dn
aI:
	iB = m.G1
	if iB != 0 {
		goto aJ
	}
	bD = base.B2i32(do != 1)
aK:
	iC = m.G1
	if iC == 0 {
		goto aL
	}
	bE = bD
aM:
	iE = m.G1
	if base.B2i32(iE == 0)|base.B2i32(n == 10) != 0 {
		goto aN
	}
	bF = bE
aO:
	iH = m.G1
	if iH == 0 {
		goto aP
	}
	bG = bd
aQ:
	iJ = m.G1
	if base.B2i32(iJ == 0)|base.B2i32(n == 11) != 0 {
		goto aR
	}
	dp = bF
aS:
	iM = m.G1
	if dp != 0 {
		goto aT
	}
	e2 = 1
aU:
	if e2 == 0 {
		goto c
	}
	dq = dp
	e3 = bG
aV:
	iN = m.G1
	if iN == 0 {
		goto aW
	}
	e7 = dq
	ab = e3
	e8 = ag
aX:
	e9 = e7
	fa = ap
	as = af
	ah = e8
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iO = m.G1
	if iO == 0 {
		goto aZ
	}
	bH = e9
	aQ = fa
a0:
	iQ = m.G1
	if aQ != 0 {
		goto a1
	}
	fb = 1
a2:
	if fb != 0 {
		goto a3
	}
	fd = bH
	fe = aQ
a4:
	aq = fd
	aG = fe
	aH = as
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jg = m.G1
	if jg == 0 {
		goto a5
	}
	ds = aq
	aT = aG
	dt = aH
a6:
	ji = m.G1
	if base.B2i32(ji == 0)|base.B2i32(n == 17) != 0 {
		goto a7
	}
	av = dt
a8:
	jl = m.G1
	if jl == 0 {
		goto a9
	}
	du = ds
	bQ = aT
	bR = av
ba:
	jo = m.G1
	if bQ != 0 {
		goto bb
	}
	fk = 1
bc:
	if fk == 0 {
		dx = du
		dy = bQ
		a3 = bR
		goto j
	}
	aA = du
	fl = bQ
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jp = m.G1
	if jp != 0 {
		goto be
	}
	bS = aA + d
bf:
	jq = m.G1
	if base.B2i32(jq == 0)|base.B2i32(n == 18) != 0 {
		goto bg
	}
	dv = bS
bh:
	jt = m.G1
	if jt == 0 {
		goto bi
	}
	fp = aA
	fq = dv
bj:
	dx = fp
	dy = fq
	a3 = bR
j:
	ju = m.G1
	if ju == 0 {
		goto bk
	}
	dz = dx
	bU = dy
	aU = a3
k:
	jv = m.G1
	if jv == 0 {
		goto bl
	}
	bV = dz
bm:
	jx = m.G1
	if base.B2i32(jx == 0)|base.B2i32(n == 19) != 0 {
		goto bn
	}
	bW = bV
bo:
	jA = m.G1
	if jA == 0 {
		goto bp
	}
	a4 = bU
bq:
	jC = m.G1
	if base.B2i32(jC == 0)|base.B2i32(n == 20) != 0 {
		goto br
	}
	bX = bW
bs:
	jF = m.G1
	if jF == 0 {
		goto bt
	}
	aV = bX
	aw = a4
	ax = aU
d:
	jG = m.G1
	if jG == 0 {
		goto bu
	}
	be = aV
bv:
	jI = m.G1
	if be != 0 {
		goto bw
	}
	ft = 1
bx:
	if ft != 0 {
		goto by
	}
	dA = be
bz:
	jM = m.G1
	if jM == 0 {
		goto bA
	}
	dB = dA
	bY = ab
	bZ = aw
	b0 = ax
	b1 = ad
	b2 = aa
	b3 = ah
l:
	jN = m.G1
	if jN == 0 {
		goto bB
	}
	b4 = dB
	aW = bY
	aX = bZ
	at = e
	aY = b0
	ak = U
	al = b1
	am = b2
	an = b3
	ao = ac
e:
	jO = m.G1
	if jO != 0 {
		goto bC
	}
	bf = s
bD:
	jP = m.G1
	if bf|jP == 0 {
		goto bE
	}
	jR = m.G1
	if base.B2i32(jR == 0)|base.B2i32(n == 22) != 0 {
		goto bF
	}
	b5 = d
bG:
	jU = m.G1
	if jU != 0 {
		goto bH
	}
	b6 = base.B2i32(b5 == 0)
bI:
	jV = m.G1
	if jV == 0 {
		goto bJ
	}
	aI = aY
bK:
	dC = b6
	ai = b5
	dD = aW
	b7 = aX
	aJ = Y
	aZ = Z
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jW = m.G1
	if base.B2i32(jW == 0)|base.B2i32(n == 23) != 0 {
		goto bM
	}
	ae = dC
bN:
	jZ = m.G1
	if jZ != 0 {
		goto bO
	}
	b8 = base.B2i32(ae <= 0)
bP:
	j0 = m.G1
	if j0 == 0 {
		goto bQ
	}
	b9 = b8
	aK = b7
bR:
	j1 = m.G1
	if base.B2i32(j1 == 0)|base.B2i32(n == 24) != 0 {
		goto bS
	}
	dE = b9
bT:
	j4 = m.G1
	if j4 == 0 {
		goto bU
	}
	ca = dE
bV:
	j6 = m.G1
	if base.B2i32(j6 == 0)|base.B2i32(n == 25) != 0 {
		goto bW
	}
	dF = ca
bX:
	j9 = m.G1
	ka = m.G1
	if ka != 0 {
		goto bY
	}
	bg = base.B2i32(ae == dF)
bZ:
	if bg != 0 {
		goto b0
	}
	fx = 1
b1:
	if fx != 0 {
		goto b2
	}
	fz = bg
b3:
	ke = m.G1
	if ke == 0 {
		goto b4
	}
	fG = fz
	fH = aJ
	fI = aZ
b5:
	cb = fG
	cc = aK
	cd = fH
	ce = fI
b6:
	kg = m.G1
	if base.B2i32(kg == 0)|base.B2i32(n == 27) != 0 {
		goto b7
	}
	cf = ai
b8:
	kj = m.G1
	if cf != 0 {
		goto b9
	}
	fJ = 1
ca:
	if fJ == 0 {
		dC = ae
		ai = cf
		dD = cb
		b7 = cc
		aJ = cd
		aZ = ce
		goto bL
	}
	fK = ae
	fL = cf
	fM = cb
	fN = cc
	fO = aI
	fP = cd
	fQ = ce
cb:
	kk = m.G1
	if kk == 0 {
		goto cc
	}
	fT = fK
	fU = fL
cd:
	fV = fT
	bh = fU
	fW = fM
	cg = fN
	ch = fO
	ar = fP
	aB = fQ
ce:
	kl = m.G1
	if kl == 0 {
		goto cf
	}
	dG = fV
	ci = fW
cg:
	km = m.G1
	if km == 0 {
		goto ch
	}
	cj = dG
	ck = bh
ci:
	kn = m.G1
	if cj != 0 {
		goto cj
	}
	fZ = 1
ck:
	if fZ != 0 {
		goto cl
	}
	cl = ck
cm:
	kr = m.G1
	if kr == 0 {
		goto cn
	}
	f3 = cj
	f4 = cl
co:
	aC = f3
	a0 = f4
cp:
	kw = m.G1
	if kw != 0 {
		goto cq
	}
	cm = a0 & 8192
cr:
	kx = m.G1
	if kx == 0 {
		goto cs
	}
	a5 = a0
	dN = cm
	co = cg
	dO = at
	bi = ch
ct:
	kB = m.G1
	if base.B2i32(kB == 0)|base.B2i32(n == 29) != 0 {
		goto cu
	}
	bj = dO
cv:
	lh = m.G1
	if lh == 0 {
		goto cw
	}
	bk = a5
	gr = dN
	gs = co
	gt = bj
	gu = bi
cx:
	ln = m.G1
	if ln == 0 {
		goto cy
	}
	bl = gr
	a6 = gs
	bm = gt
	cw = gu
	bn = j
	bo = k
	a7 = r
cz:
	lq = m.G1
	lr = m.G1
	if lr != 0 {
		goto cA
	}
	if a7 != 0 {
		gH = bk
		cz = cw
		goto cB
	}
	gx = 127
	gy = int32(uint32(bk)>>22) & gx
	cx = gy
	gz = base.B2i32(gy != gx)
cC:
	if gz != 0 {
		goto cD
	}
	gA = 1
cE:
	if gA != 0 {
		goto cF
	}
	cy = cx
cG:
	lv = m.G1
	if lv == 0 {
		goto cH
	}
	gF = cy
	gG = cw
cI:
	gH = gF
	cz = gG
cB:
	lz = m.G1
	if lz == 0 {
		goto cJ
	}
	cA = aC
	cB = gH
cK:
	lA = m.G1
	if base.B2i32(lA == 0)|base.B2i32(n == 31) != 0 {
		goto cL
	}
	dZ = cB
cM:
	lD = m.G1
	if lD == 0 {
		goto cN
	}
cO:
	d0 = cA
	d1 = dZ
	cC = bl
	d2 = a6
	cD = bm
	cE = cz
	cF = bn
	cG = bo
	cH = a7
m:
	lE = m.G1
	if lE == 0 {
		goto cP
	}
	cJ = d0
	cK = d1
	d6 = d2
	d7 = c
cQ:
	lI = m.G1
	if cJ != 0 {
		goto cR
	}
	gO = 1
cS:
	if gO != 0 {
		goto cT
	}
	cL = cK
cU:
	lM = m.G1
	if lM == 0 {
		goto cV
	}
	cM = cJ
	d9 = cL
	ea = g
cW:
	lS = m.G1
	if base.B2i32(lS == 0)|base.B2i32(n == 33) != 0 {
		goto cX
	}
	gT = cM
cY:
	lV = m.G1
	if lV == 0 {
		goto cZ
	}
c:
	lX = m.G1
	if lX == 0 {
		goto c0
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 112
	gZ = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g0 = *(*int32)(unsafe.Add(a, uint32(W)))
	g1 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	g2 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	g3 = *(*int32)(unsafe.Add(a, uint32(W)+16))
	g4 = *(*int32)(unsafe.Add(a, uint32(W)+20))
	g5 = *(*int32)(unsafe.Add(a, uint32(W)+24))
	g6 = *(*int32)(unsafe.Add(a, uint32(W)+28))
	g7 = *(*int32)(unsafe.Add(a, uint32(W)+32))
	g8 = *(*int32)(unsafe.Add(a, uint32(W)+36))
	g9 = *(*int32)(unsafe.Add(a, uint32(W)+40))
	ha = *(*int32)(unsafe.Add(a, uint32(W)+44))
	hb = *(*int32)(unsafe.Add(a, uint32(W)+48))
	hc = *(*int32)(unsafe.Add(a, uint32(W)+52))
	hd = *(*int32)(unsafe.Add(a, uint32(W)+56))
	he = *(*int32)(unsafe.Add(a, uint32(W)+60))
	hf = *(*int32)(unsafe.Add(a, uint32(W)+64))
	hg = *(*int32)(unsafe.Add(a, uint32(W)+68))
	hh = *(*int32)(unsafe.Add(a, uint32(W)+72))
	hi = *(*int32)(unsafe.Add(a, uint32(W)+76))
	hj = *(*int32)(unsafe.Add(a, uint32(W)+80))
	hk = *(*int32)(unsafe.Add(a, uint32(W)+84))
	hl = *(*int32)(unsafe.Add(a, uint32(W)+88))
	hm = *(*int32)(unsafe.Add(a, uint32(W)+92))
	hn = *(*int32)(unsafe.Add(a, uint32(W)+96))
	ho = *(*int32)(unsafe.Add(a, uint32(W)+100))
	hp = *(*int32)(unsafe.Add(a, uint32(W)+104))
	hq = *(*int32)(unsafe.Add(a, uint32(W)+108))
	hr = *(*int32)(unsafe.Add(a, uint32(W)+4))
	f = g0
	eb = hr
	ec = g1
	cN = g2
	cO = g3
	cP = g4
	cQ = g5
	cR = g6
	ed = g7
	cS = g8
	cT = g9
	cU = ha
	cV = hb
	cW = hc
	cX = hd
	ee = he
	cY = hf
	cZ = hg
	c0 = hh
	c1 = hi
	c2 = hj
	c3 = hk
	c4 = hm
	c5 = hl
	c6 = hn
	c7 = ho
	c8 = hp
	c9 = hq
	goto x
a:
	lY = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	*(*int32)(unsafe.Add(a, uint32(lZ))) = T
	l1 = m.G2
	l2 = m.G2
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = l3 + 4
	l4 = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(X))) = f
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(X)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(X)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(X)+32)) = aj
	*(*int32)(unsafe.Add(a, uint32(X)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(X)+40)) = B
	*(*int32)(unsafe.Add(a, uint32(X)+44)) = C
	*(*int32)(unsafe.Add(a, uint32(X)+48)) = D
	*(*int32)(unsafe.Add(a, uint32(X)+52)) = E
	*(*int32)(unsafe.Add(a, uint32(X)+56)) = F
	*(*int32)(unsafe.Add(a, uint32(X)+60)) = aL
	*(*int32)(unsafe.Add(a, uint32(X)+64)) = G
	*(*int32)(unsafe.Add(a, uint32(X)+68)) = H
	*(*int32)(unsafe.Add(a, uint32(X)+72)) = I
	*(*int32)(unsafe.Add(a, uint32(X)+76)) = J
	*(*int32)(unsafe.Add(a, uint32(X)+80)) = K
	*(*int32)(unsafe.Add(a, uint32(X)+84)) = L
	*(*int32)(unsafe.Add(a, uint32(X)+88)) = O
	*(*int32)(unsafe.Add(a, uint32(X)+92)) = N
	*(*int32)(unsafe.Add(a, uint32(X)+96)) = P
	*(*int32)(unsafe.Add(a, uint32(X)+100)) = Q
	*(*int32)(unsafe.Add(a, uint32(X)+104)) = R
	*(*int32)(unsafe.Add(a, uint32(X)+108)) = S
	l5 = m.G2
	l6 = m.G2
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = l7 + 112
	m.StepsLeft = b
	return 0
y:
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv - 4
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	n = hy
	goto z
A:
	hA = m.G0
	bp = hA - 16
	m.G0 = bp
	hB = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(bp)+3)) = hB
	hC = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(bp))) = hC
	ef = *(*int32)(unsafe.Add(a, uint32(f+12)))
	da = base.B2i32(ef == 0)
	aj = bp
	aL = ef
	goto B
C:
	if da != 0 {
		goto c
	}
	hE = *(*int32)(unsafe.Add(a, uint32(f)))
	eg = 127
	eh = int32(uint32(hE)>>22) & eg
	bq = base.B2i32(eh != eg)
	db = eh
	goto D
E:
	ei = hF
	goto F
G:
	ej = ei
	goto H
I:
	m.StepsLeft = b - 1
	hH = Fn1919(m, f)
	a = m.M
	b = m.StepsLeft
	hI = m.G1
	if hI == 1 {
		t = bq
		u = db
		v = cN
		w = cO
		x = cP
		y = cQ
		z = cR
		A = cS
		B = cT
		C = cU
		D = cV
		E = cW
		F = cX
		G = cY
		H = cZ
		I = c0
		J = c1
		K = c2
		L = c3
		N = c4
		O = c5
		P = c6
		Q = c7
		R = c8
		S = c9
		T = 0
		goto a
	}
	br = hH
	goto J
K:
	dd = f + 16
	ek = 0
	if br < ek {
		aE = ek
		goto n
	}
	el = br & 16777215
	hK = *(*int32)(unsafe.Add(a, _consts[54]))
	if hK <= el {
		aE = 0
		goto n
	}
	hL = *(*int32)(unsafe.Add(a, uint32(el<<4)+uint32(_consts[55])))
	aE = hL
n:
	bs = 0
	em = 1
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	en = base.B2i32(hM&32 == bs)
	if en == bs {
		goto c1
	}
	de = dd
c2:
	eo = de + aL
	ep = en
	eq = eo
	c = aE
	j = de
	k = eo
	er = em
	es = bs
	g = dd
	h = aE + 48
	i = aE + 20
	et = bs
	eu = em
	o = aE + 12
	p = aE + 24
	q = aE + 28
	goto L
c1:
	hN = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = hN
	goto c2
N:
	eH = 0
	eI = eH
	l = base.B2i32(r != eH)
	goto O
Q:
	az = df
	goto R
T:
	m.StepsLeft = b - 1
	hR = Fn5459(m, c, j, bt, k)
	a = m.M
	b = m.StepsLeft
	eN = 1
	hS = m.G1
	if hS == eN {
		t = az
		u = bt
		v = dg
		w = a8
		x = c
		y = aO
		z = af
		A = j
		B = k
		C = Y
		D = aM
		E = r
		F = g
		G = h
		H = i
		I = Z
		J = aN
		K = au
		L = ag
		N = ay
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = eN
		goto a
	}
	d = hR
	goto U
V:
	hU = base.B2i32(d == 0)
	if d == 0 {
		b4 = az
		aW = hU
		aX = a8
		at = aO
		aY = af
		ak = aM
		al = aN
		am = au
		an = ag
		ao = ay
		goto e
	}
	hV = base.B2i32(az == 0)
	if az == 0 {
		bu = hV
		bv = a8
		goto f
	}
	aF = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	if 4294967270 <= uint32(aF&-33-91) {
		goto c3
	}
	hW = base.B2i32(uint32(aF-58) < 4294967286)
	if uint32(aF-58) < 4294967286 {
		bu = hW
		bv = aF
		goto f
	}
	eQ = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	eR = base.B2i32(4294967269 < uint32(eQ&-33-91))
	if 4294967269 < uint32(eQ&-33-91) {
		b4 = az
		aW = eR
		aX = aF
		at = aO
		aY = af
		ak = aM
		al = aN
		am = au
		an = ag
		ao = ay
		goto e
	}
	bu = eR
	bv = aF
f:
	dh = bu
	ap = bv
	goto W
c3:
	eO = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	eP = base.B2i32(uint32(eO-58) < 4294967286)
	if uint32(eO-58) < 4294967286 {
		bu = eP
		bv = aF
		goto f
	}
	b4 = az
	aW = eP
	aX = aF
	at = aO
	aY = af
	ak = aM
	al = aN
	am = au
	an = ag
	ao = ay
	goto e
X:
	m.StepsLeft = b - 1
	hY = Fn1960(m, d, k, c)
	a = m.M
	b = m.StepsLeft
	hZ = m.G1
	if hZ == 1 {
		t = az
		u = d
		v = dh
		w = ap
		x = c
		y = aO
		z = af
		A = j
		B = k
		C = Y
		D = aM
		E = r
		F = g
		G = h
		H = i
		I = Z
		J = aN
		K = au
		L = ag
		N = ay
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 2
		goto a
	}
	e = hY
	goto Y
Z:
	eS = base.B2i32(e <= 0)
	if e <= 0 {
		bt = d
		dg = eS
		a8 = ap
		aO = e
		goto S
	}
	di = eS
	goto aa
ab:
	h2 = *(*int32)(unsafe.Add(a, uint32(i)))
	bw = h2
	U = d + e
	a9 = 4
	goto ac
ad:
	m.StepsLeft = b - 1
	h4 = m.T0[bw].(func(*base.Module, int32, int32, int32) int32)(m, d, U, c)
	a = m.M
	b = m.StepsLeft
	h5 = m.G1
	if h5 == 1 {
		t = bw
		u = d
		v = di
		w = ap
		x = c
		y = e
		z = af
		A = j
		B = k
		C = Y
		D = U
		E = r
		F = g
		G = h
		H = i
		I = Z
		J = a9
		K = au
		L = ag
		N = ay
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 3
		goto a
	}
	aP = h4
	goto ae
af:
	h7 = *(*int32)(unsafe.Add(a, uint32(h)))
	ba = h7
	goto ag
ah:
	eT = 4
	m.StepsLeft = b - 1
	h9 = m.T0[ba].(func(*base.Module, int32, int32, int32) int32)(m, aP, eT, c)
	a = m.M
	b = m.StepsLeft
	ia = m.G1
	if ia == 1 {
		t = aP
		u = d
		v = ba
		w = ap
		x = c
		y = e
		z = af
		A = j
		B = k
		C = Y
		D = U
		E = r
		F = g
		G = h
		H = i
		I = Z
		J = a9
		K = au
		L = ag
		N = ay
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = eT
		goto a
	}
	ac = h9
	goto ai
aj:
	if ac != 0 {
		dj = aP
		bc = ba
		ad = a9
		goto ap
	}
	ic = *(*int32)(unsafe.Add(a, uint32(h)))
	bb = ic
	bx = 1
	goto ak
al:
	eU = 1
	m.StepsLeft = b - 1
	ie = m.T0[bb].(func(*base.Module, int32, int32, int32) int32)(m, aP, eU, c)
	a = m.M
	b = m.StepsLeft
	ig = m.G1
	if ig == eU {
		t = aP
		u = d
		v = bb
		w = ap
		x = c
		y = e
		z = af
		A = j
		B = k
		C = Y
		D = U
		E = r
		F = g
		G = h
		H = i
		I = Z
		J = bx
		K = au
		L = ag
		N = ac
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 5
		goto a
	}
	by = ie
	goto am
an:
	eV = base.B2i32(by == 0)
	if by == 0 {
		dB = eV
		bY = bb
		bZ = ap
		b0 = af
		b1 = bx
		b2 = au
		b3 = ag
		goto l
	}
	eW = eV
	goto ao
aq:
	eX = 0
	eY = base.B2i32(e == eX)
	if eY == eX {
		goto c4
	}
	e0 = dj
c5:
	dk = e0
	aa = eY
	goto ar
c4:
	eZ = aj + 9
	base.MemoryCopy(m, eZ, d, e)
	e0 = eZ
	goto c5
as:
	m.StepsLeft = b - 1
	ik = Fn6001(m, d, e, c)
	a = m.M
	b = m.StepsLeft
	il = m.G1
	if il == 1 {
		t = dk
		u = d
		v = bc
		w = ap
		x = c
		y = e
		z = af
		A = j
		B = k
		C = Y
		D = U
		E = r
		F = g
		G = h
		H = i
		I = Z
		J = ad
		K = aa
		L = ag
		N = ac
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 6
		goto a
	}
	dl = ik
	goto at
au:
	bz = dl
	goto av
aw:
	if bz != 0 {
		dn = bz
		bd = bc
		goto aG
	}
	io = *(*int32)(unsafe.Add(a, uint32(i)))
	bA = io
	goto ax
ay:
	m.StepsLeft = b - 1
	iq = m.T0[bA].(func(*base.Module, int32, int32, int32) int32)(m, d, U, c)
	a = m.M
	b = m.StepsLeft
	ir = m.G1
	if ir == 1 {
		t = bA
		u = d
		v = bc
		w = ap
		x = c
		y = e
		z = af
		A = j
		B = k
		C = Y
		D = U
		E = r
		F = g
		G = h
		H = i
		I = Z
		J = ad
		K = aa
		L = ag
		N = ac
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 7
		goto a
	}
	bB = iq
	goto az
aA:
	it = *(*int32)(unsafe.Add(a, uint32(h)))
	bC = it
	goto aB
aC:
	m.StepsLeft = b - 1
	iv = m.T0[bC].(func(*base.Module, int32, int32, int32) int32)(m, bB, ad, c)
	a = m.M
	b = m.StepsLeft
	iw = m.G1
	if iw == 1 {
		t = bB
		u = d
		v = bC
		w = ap
		x = c
		y = e
		z = af
		A = j
		B = k
		C = Y
		D = U
		E = r
		F = g
		G = h
		H = i
		I = Z
		J = ad
		K = aa
		L = ag
		N = ac
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 8
		goto a
	}
	dm = iv
	goto aD
aE:
	e1 = ix
	goto aF
aH:
	m.StepsLeft = b - 1
	iz = Fn6001(m, d, e, c)
	a = m.M
	b = m.StepsLeft
	iA = m.G1
	if iA == 1 {
		t = dn
		u = d
		v = bd
		w = ap
		x = c
		y = e
		z = af
		A = j
		B = k
		C = Y
		D = U
		E = r
		F = g
		G = h
		H = i
		I = Z
		J = ad
		K = aa
		L = ag
		N = ac
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 9
		goto a
	}
	do = iz
	goto aI
aJ:
	bD = do
	goto aK
aL:
	if bD != 0 {
		dq = bD
		e3 = bd
		goto aV
	}
	iD = *(*int32)(unsafe.Add(a, uint32(i)))
	bE = iD
	goto aM
aN:
	m.StepsLeft = b - 1
	iF = m.T0[bE].(func(*base.Module, int32, int32, int32) int32)(m, d, U, c)
	a = m.M
	b = m.StepsLeft
	iG = m.G1
	if iG == 1 {
		t = bE
		u = d
		v = bd
		w = ap
		x = c
		y = e
		z = af
		A = j
		B = k
		C = Y
		D = U
		E = r
		F = g
		G = h
		H = i
		I = Z
		J = ad
		K = aa
		L = ag
		N = ac
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 10
		goto a
	}
	bF = iF
	goto aO
aP:
	iI = *(*int32)(unsafe.Add(a, uint32(h)))
	bG = iI
	goto aQ
aR:
	m.StepsLeft = b - 1
	iK = m.T0[bG].(func(*base.Module, int32, int32, int32) int32)(m, bF, ad, c)
	a = m.M
	b = m.StepsLeft
	iL = m.G1
	if iL == 1 {
		t = bF
		u = d
		v = bG
		w = ap
		x = c
		y = e
		z = af
		A = j
		B = k
		C = Y
		D = U
		E = r
		F = g
		G = h
		H = i
		I = Z
		J = ad
		K = aa
		L = ag
		N = ac
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 11
		goto a
	}
	dp = iK
	goto aS
aT:
	e2 = iM
	goto aU
aW:
	if aa == 0 {
		goto c6
	}
	e5 = dq
c7:
	e6 = 1
	e7 = e5
	ab = e - e6
	e8 = e6
	goto aX
c6:
	e4 = aj + 9
	base.MemoryCopy(m, d, e4, e)
	e5 = e4
	goto c7
aZ:
	if aa == 0 {
		goto c8
	}
c9:
	iP = *(*int32)(unsafe.Add(a, uint32(o)))
	bH = ab
	aQ = base.B2i32(iP <= 1)
	goto a0
c8:
	base.MemoryCopy(m, aj+9, d, e)
	goto c9
a1:
	fb = iQ
	goto a2
a3:
	iR = m.G1
	if base.B2i32(iR == 0)|base.B2i32(n == 12) != 0 {
		goto da
	}
	bI = bH
db:
	iU = m.G1
	if iU == 0 {
		goto dc
	}
	bJ = bI
dd:
	iX = m.G1
	if base.B2i32(iX == 0)|base.B2i32(n == 13) != 0 {
		goto de
	}
	a2 = bJ
df:
	i0 = m.G1
	if i0 == 0 {
		goto dg
	}
	aR = a2
	bK = aQ
dh:
	i3 = m.G1
	if base.B2i32(i3 == 0)|base.B2i32(n == 14) != 0 {
		goto di
	}
	bL = bK
dj:
	i6 = m.G1
	if i6 == 0 {
		goto dk
	}
	aS = bL
dl:
	i9 = m.G1
	if base.B2i32(i9 == 0)|base.B2i32(n == 15) != 0 {
		goto dm
	}
	dr = aR
dn:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(n == 16) != 0 {
		goto do
	}
	bM = dr
dp:
	jf = m.G1
	if jf == 0 {
		goto dq
	}
	fd = bM
	fe = aS
	goto a4
da:
	m.StepsLeft = b - 1
	iS = Fn1960(m, d, U, c)
	a = m.M
	b = m.StepsLeft
	iT = m.G1
	if iT == 1 {
		t = bH
		u = d
		v = ab
		w = aQ
		x = c
		y = e
		z = as
		A = j
		B = k
		C = Y
		D = U
		E = r
		F = g
		G = h
		H = i
		I = Z
		J = ad
		K = aa
		L = ah
		N = ac
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 12
		goto a
	}
	bI = iS
	goto db
dc:
	iV = base.B2i32(bI <= 0)
	if bI <= 0 {
		aV = iV
		aw = aQ
		ax = as
		goto d
	}
	iW = *(*int32)(unsafe.Add(a, uint32(i)))
	bJ = iW
	goto dd
de:
	m.StepsLeft = b - 1
	iY = m.T0[bJ].(func(*base.Module, int32, int32, int32) int32)(m, d, U, c)
	a = m.M
	b = m.StepsLeft
	iZ = m.G1
	if iZ == 1 {
		t = bJ
		u = d
		v = ab
		w = aQ
		x = c
		y = e
		z = as
		A = j
		B = k
		C = Y
		D = U
		E = r
		F = g
		G = h
		H = i
		I = Z
		J = ad
		K = aa
		L = ah
		N = ac
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 13
		goto a
	}
	a2 = iY
	goto df
dg:
	i1 = base.B2i32(a2 == 0)
	if a2 == 0 {
		aV = a2
		aw = i1
		ax = as
		goto d
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(p)))
	aR = a2 - 1
	bK = i2
	goto dh
di:
	m.StepsLeft = b - 1
	i4 = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, aR, c)
	a = m.M
	b = m.StepsLeft
	i5 = m.G1
	if i5 == 1 {
		t = aR
		u = d
		v = ab
		w = bK
		x = c
		y = e
		z = as
		A = j
		B = k
		C = Y
		D = U
		E = r
		F = g
		G = h
		H = i
		I = Z
		J = ad
		K = aa
		L = ah
		N = ac
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 14
		goto a
	}
	bL = i4
	goto dj
dk:
	i7 = base.B2i32(bL != e)
	if bL != e {
		aV = aR
		aw = i7
		ax = as
		goto d
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(q)))
	aS = i8
	goto dl
dm:
	m.StepsLeft = b - 1
	ja = m.T0[aS].(func(*base.Module, int32, int32, int32) int32)(m, aR, d, c)
	a = m.M
	b = m.StepsLeft
	jb = m.G1
	if jb == 1 {
		t = aR
		u = d
		v = ab
		w = aS
		x = c
		y = e
		z = as
		A = j
		B = k
		C = Y
		D = U
		E = r
		F = g
		G = h
		H = i
		I = Z
		J = ad
		K = aa
		L = ah
		N = ac
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 15
		goto a
	}
	dr = ja
	goto dn
do:
	m.StepsLeft = b - 1
	jd = Fn1960(m, d, U, c)
	a = m.M
	b = m.StepsLeft
	je = m.G1
	if je == 1 {
		t = dr
		u = d
		v = ab
		w = aS
		x = c
		y = e
		z = as
		A = j
		B = k
		C = Y
		D = U
		E = r
		F = g
		G = h
		H = i
		I = Z
		J = ad
		K = aa
		L = ah
		N = ac
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 16
		goto a
	}
	bM = jd
	goto dp
dq:
	fc = base.B2i32(bM <= 0)
	if bM <= 0 {
		aV = fc
		aw = aS
		ax = as
		goto d
	}
	dz = fc
	bU = aS
	aU = as
	goto k
a5:
	bN = aq + d
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	if bO != 0 {
		fh = bO - 1
		*(*uint8)(unsafe.Add(a, uint32(bN))) = uint8(fh)
		ds = bN
		aT = aq
		dt = fh
		goto a6
	}
	jh = 255
	*(*uint8)(unsafe.Add(a, uint32(bN))) = uint8(jh)
	ff = aq - 1
	fg = base.B2i32(0 < aq)
	if 0 < aq {
		aq = ff
		aG = fg
		aH = bO
		goto b
	}
	aV = ff
	aw = fg
	ax = bO
	goto d
a7:
	m.StepsLeft = b - 1
	jj = Fn1960(m, d, U, c)
	a = m.M
	b = m.StepsLeft
	jk = m.G1
	if jk == 1 {
		t = ds
		u = d
		v = ab
		w = aT
		x = c
		y = e
		z = dt
		A = j
		B = k
		C = Y
		D = U
		E = r
		F = g
		G = h
		H = i
		I = Z
		J = ad
		K = aa
		L = ah
		N = ac
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 17
		goto a
	}
	av = jj
	goto a8
a9:
	if 0 < av {
		goto dr
	}
	fj = base.B2i32(av != -1)
	if av != -1 {
		aq = ab
		aG = aT
		aH = fj
		goto b
	}
	jn = base.B2i32(ab <= aT)
	if ab <= aT {
		aq = ab
		aG = jn
		aH = fj
		goto b
	}
	du = ab
	bQ = base.B2i32(e == 1)
	bR = 0
	goto ba
dr:
	jm = base.B2i32(e == av)
	if e == av {
		dz = jm
		bU = aT
		aU = av
		goto k
	}
	bP = e - av
	if bP == 0 {
		aq = ab
		aG = bP
		aH = av
		goto b
	}
	fi = d + av
	base.MemoryFill(m, fi, int32(0), bP)
	aq = ab
	aG = bP
	aH = fi
	goto b
bb:
	fk = jo
	goto bc
be:
	bS = fl
	goto bf
bg:
	m.StepsLeft = b - 1
	jr = Fn1960(m, d, bS, c)
	a = m.M
	b = m.StepsLeft
	js = m.G1
	if js == 1 {
		t = aA
		u = d
		v = ab
		w = bS
		x = c
		y = e
		z = bR
		A = j
		B = k
		C = Y
		D = U
		E = r
		F = g
		G = h
		H = i
		I = Z
		J = ad
		K = aa
		L = ah
		N = ac
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 18
		goto a
	}
	dv = jr
	goto bh
bi:
	fm = base.B2i32(dv == -1)
	if fm == 0 {
		goto ds
	}
	dw = 1
	fn = base.B2i32(dw < aA)
	fo = aA - dw
	if dw < aA {
		aA = fo
		fl = fn
		goto bd
	}
	fp = fo
	fq = fn
	goto bj
ds:
	dx = aA
	dy = fm
	a3 = aA
	goto j
bk:
	bT = e + (a3 ^ -1)
	if bT == 0 {
		aq = ab
		aG = bT
		aH = a3
		goto b
	}
	fr = d + a3 + 1
	base.MemoryFill(m, fr, int32(0), bT)
	aq = ab
	aG = bT
	aH = fr
	goto b
bl:
	jw = *(*int32)(unsafe.Add(a, uint32(i)))
	bV = jw
	goto bm
bn:
	m.StepsLeft = b - 1
	jy = m.T0[bV].(func(*base.Module, int32, int32, int32) int32)(m, d, U, c)
	a = m.M
	b = m.StepsLeft
	jz = m.G1
	if jz == 1 {
		t = bV
		u = d
		v = ab
		w = bU
		x = c
		y = e
		z = aU
		A = j
		B = k
		C = Y
		D = U
		E = r
		F = g
		G = h
		H = i
		I = Z
		J = ad
		K = aa
		L = ah
		N = ac
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 19
		goto a
	}
	bW = jy
	goto bo
bp:
	jB = *(*int32)(unsafe.Add(a, uint32(h)))
	a4 = jB
	goto bq
br:
	m.StepsLeft = b - 1
	jD = m.T0[a4].(func(*base.Module, int32, int32, int32) int32)(m, bW, ad, c)
	a = m.M
	b = m.StepsLeft
	jE = m.G1
	if jE == 1 {
		t = bW
		u = d
		v = ab
		w = a4
		x = c
		y = e
		z = aU
		A = j
		B = k
		C = Y
		D = U
		E = r
		F = g
		G = h
		H = i
		I = Z
		J = ad
		K = aa
		L = ah
		N = ac
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 20
		goto a
	}
	bX = jD
	goto bs
bt:
	fs = base.B2i32(bX == 0)
	if bX == 0 {
		aV = fs
		aw = a4
		ax = aU
		goto d
	}
	e9 = fs
	fa = a4
	as = aU
	ah = ah + 1
	goto aY
bu:
	if aa == 0 {
		goto dt
	}
du:
	jH = base.B2i32(ah == 1)
	if ah == 1 {
		dB = jH
		bY = ab
		bZ = aw
		b0 = ax
		b1 = ad
		b2 = aa
		b3 = ah
		goto l
	}
	if aa == 0 {
		goto dv
	}
dw:
	be = base.B2i32(ac == 0)
	goto bv
dt:
	base.MemoryCopy(m, d, aj+9, e)
	goto du
dv:
	base.MemoryCopy(m, aj, aj+9, e)
	goto dw
bw:
	ft = jI
	goto bx
by:
	jJ = m.G1
	if base.B2i32(jJ == 0)|base.B2i32(n == 21) != 0 {
		goto dx
	}
	fu = be
dy:
	dA = fu
	goto bz
dx:
	m.StepsLeft = b - 1
	jK = Fn6001(m, aj, e, c)
	a = m.M
	b = m.StepsLeft
	jL = m.G1
	if jL == 1 {
		t = be
		u = d
		v = ab
		w = aw
		x = c
		y = e
		z = ax
		A = j
		B = k
		C = Y
		D = U
		E = r
		F = g
		G = h
		H = i
		I = Z
		J = ad
		K = aa
		L = ah
		N = ac
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 21
		goto a
	}
	fu = jK
	goto dy
bA:
	ev = dA
	ew = d
	ex = ab
	ey = aw
	ez = e
	eA = ax
	Y = e
	eB = U
	r = d
	Z = d - j
	eC = ad
	eD = aa
	eE = ah
	eF = ac
	s = 0
	eG = l
	goto M
bB:
	df = l
	eJ = d
	eK = bY
	eL = bZ
	eM = e
	af = b0
	aM = U
	aN = b1
	au = b2
	ag = b3
	ay = ac
	goto P
bC:
	bf = b4
	goto bD
bE:
	jQ = *(*int32)(unsafe.Add(a, uint32(f)))
	fV = bf
	bh = jQ
	fW = aW
	cg = aX
	ch = aY
	ar = Y
	aB = Z
	goto ce
bF:
	m.StepsLeft = b - 1
	jS = Fn5459(m, c, j, k, k)
	a = m.M
	b = m.StepsLeft
	jT = m.G1
	if jT == 1 {
		t = bf
		u = d
		v = aW
		w = aX
		x = c
		y = at
		z = aY
		A = j
		B = k
		C = Y
		D = ak
		E = r
		F = g
		G = h
		H = i
		I = Z
		J = al
		K = am
		L = an
		N = ao
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 22
		goto a
	}
	b5 = jS
	goto bG
bH:
	b6 = bf
	goto bI
bJ:
	if b6 != 0 {
		fK = b6
		fL = b5
		fM = aW
		fN = aX
		fO = aY
		fP = Y
		fQ = Z
		goto cb
	}
	aI = c + 12
	goto bK
bM:
	m.StepsLeft = b - 1
	jX = Fn1960(m, ai, k, c)
	a = m.M
	b = m.StepsLeft
	jY = m.G1
	if jY == 1 {
		t = dC
		u = ai
		v = dD
		w = b7
		x = c
		y = at
		z = aI
		A = j
		B = k
		C = aJ
		D = ak
		E = r
		F = g
		G = h
		H = i
		I = aZ
		J = al
		K = am
		L = an
		N = ao
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 23
		goto a
	}
	ae = jX
	goto bN
bO:
	b8 = dD
	goto bP
bQ:
	if b8 != 0 {
		cb = b8
		cc = b7
		cd = aJ
		ce = aZ
		goto b6
	}
	fv = 0
	fw = base.B2i32(ae == fv)
	if fw == fv {
		goto dz
	}
dA:
	b9 = aj + 9
	aK = fw
	goto bR
dz:
	base.MemoryCopy(m, aj+9, ai, ae)
	goto dA
bS:
	m.StepsLeft = b - 1
	j2 = Fn6001(m, b9, ae, c)
	a = m.M
	b = m.StepsLeft
	j3 = m.G1
	if j3 == 1 {
		t = ae
		u = ai
		v = b9
		w = aK
		x = c
		y = at
		z = aI
		A = j
		B = k
		C = aJ
		D = ak
		E = r
		F = g
		G = h
		H = i
		I = aZ
		J = al
		K = am
		L = an
		N = ao
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 24
		goto a
	}
	dE = j2
	goto bT
bU:
	switch dE - 1 {
	case 0:
		goto dB
	case 1:
		goto dC
	default:
	}
o:
	ca = ae + ai
	goto bV
dC:
	if aK != 0 {
		goto o
	}
	base.MemoryCopy(m, ai, aj+9, ae)
	goto o
dB:
	if aK == 0 {
		goto dD
	}
dE:
	j5 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = j5 & -3145729
	goto c
dD:
	base.MemoryCopy(m, ai, aj+9, ae)
	goto dE
bW:
	m.StepsLeft = b - 1
	j7 = Fn1960(m, ai, ca, c)
	a = m.M
	b = m.StepsLeft
	j8 = m.G1
	if j8 == 1 {
		t = ae
		u = ai
		v = ca
		w = aK
		x = c
		y = at
		z = aI
		A = j
		B = k
		C = aJ
		D = ak
		E = r
		F = g
		G = h
		H = i
		I = aZ
		J = al
		K = am
		L = an
		N = ao
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 25
		goto a
	}
	dF = j7
	goto bX
bY:
	bg = dF
	goto bZ
b0:
	fx = j9
	goto b1
b2:
	kb = m.G1
	if base.B2i32(kb == 0)|base.B2i32(n == 26) != 0 {
		goto dF
	}
	fy = bg
dG:
	fz = fy
	goto b3
dF:
	m.StepsLeft = b - 1
	kc = Fn6001(m, ai, ae, c)
	a = m.M
	b = m.StepsLeft
	kd = m.G1
	if kd == 1 {
		t = ae
		u = ai
		v = bg
		w = aK
		x = c
		y = at
		z = aI
		A = j
		B = k
		C = aJ
		D = ak
		E = r
		F = g
		G = h
		H = i
		I = aZ
		J = al
		K = am
		L = an
		N = ao
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 26
		goto a
	}
	fy = kc
	goto dG
b4:
	kf = *(*int32)(unsafe.Add(a, uint32(aI)))
	fA = base.B2i32(kf != 1)
	if fA == 0 {
		goto dH
	}
	fD = fA
dI:
	if aK == 0 {
		goto dJ
	}
dK:
	fE = fD
	fF = ae
dL:
	fG = fE
	fH = fF
	fI = ai - j
	goto b5
dH:
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(c+71))))
	fC = base.B2i32(fB&1 == 0)
	if fB&1 == 0 {
		fE = fC
		fF = aJ
		goto dL
	}
	fD = fC
	goto dI
dJ:
	base.MemoryCopy(m, aj, ai, ae)
	goto dK
b7:
	m.StepsLeft = b - 1
	kh = Fn5459(m, c, j, ai, k)
	a = m.M
	b = m.StepsLeft
	ki = m.G1
	if ki == 1 {
		t = ae
		u = ai
		v = cb
		w = cc
		x = c
		y = at
		z = aI
		A = j
		B = k
		C = cd
		D = ak
		E = r
		F = g
		G = h
		H = i
		I = ce
		J = al
		K = am
		L = an
		N = ao
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 27
		goto a
	}
	cf = kh
	goto b8
b9:
	fJ = kj
	goto ca
cc:
	fR = *(*int32)(unsafe.Add(a, uint32(f)))
	fS = fR & -3145729
	*(*int32)(unsafe.Add(a, uint32(f))) = fS
	fT = fR
	fU = fS
	goto cd
cf:
	dG = 1
	ci = base.B2i32(uint32(bh&532676608) < 12582912)
	goto cg
ch:
	if ci != 0 {
		aC = dG
		a0 = bh
		goto cp
	}
	fX = 127
	fY = int32(uint32(bh)>>22) & fX
	cj = base.B2i32(fY != fX)
	ck = fY
	goto ci
cj:
	fZ = kn
	goto ck
cl:
	ko = m.G1
	if base.B2i32(ko == 0)|base.B2i32(n == 28) != 0 {
		goto dM
	}
	f0 = ck
dN:
	cl = f0
	goto cm
dM:
	m.StepsLeft = b - 1
	kp = Fn1919(m, f)
	a = m.M
	b = m.StepsLeft
	kq = m.G1
	if kq == 1 {
		t = cj
		u = ck
		v = ci
		w = cg
		x = c
		y = at
		z = ch
		A = j
		B = k
		C = ar
		D = ak
		E = r
		F = g
		G = h
		H = i
		I = aB
		J = al
		K = am
		L = an
		N = ao
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 28
		goto a
	}
	f0 = kp
	goto dN
cn:
	f1 = 0
	if cl < f1 {
		dH = f1
		goto p
	}
	f2 = cl & 16777215
	ks = *(*int32)(unsafe.Add(a, _consts[54]))
	if ks <= f2 {
		dH = 0
		goto p
	}
	kt = *(*int32)(unsafe.Add(a, uint32(f2<<4)+uint32(_consts[55])))
	dH = kt
p:
	ku = *(*int32)(unsafe.Add(a, uint32(dH+12)))
	kv = *(*int32)(unsafe.Add(a, uint32(f)))
	f3 = ku
	f4 = kv
	goto co
cq:
	cm = ci
	goto cr
cs:
	if cm != 0 {
		bk = a0
		gr = cm
		gs = cg
		gt = at
		gu = ch
		goto cx
	}
	f5 = 0
	dI = f & 3
	dJ = base.B2i32(f == f5) | base.B2i32(dI != f5)
	if dJ != 0 {
		goto g
	}
	if a0&31 != 26 {
		goto g
	}
	if a0&118810 == 53274 {
		goto g
	}
	if a0&131072 != 0 {
		goto dO
	}
	f6 = 1610612736
dP:
	dK = f6
dQ:
	f7 = 66584576
	if dK&f7 != f7 {
		goto dR
	}
	kz = *(*int32)(unsafe.Add(a, uint32(f&-65536)))
	kA = int32(*(*uint16)(unsafe.Add(a, uint32(kz+16))))
	dL = kA
dS:
	dM = ar + aL
	cn = dM + aC
	f8 = base.B2i32(cn <= dL-16)
	if cn <= dL-16 {
		d0 = aC
		d1 = dM
		cC = f8
		d2 = dJ
		cD = cn
		cE = dI
		cF = j
		cG = k
		cH = r
		goto m
	}
	a5 = dM
	dN = f8
	co = dJ
	dO = cn
	bi = dI
	goto ct
g:
	ky = *(*int32)(unsafe.Add(a, uint32(f+8)))
	dK = ky
	goto dQ
dO:
	f6 = 1879048193
	goto dP
dR:
	dL = int32(uint32(dK)>>17)&508 + 12
	goto dS
cu:
	cp = 0
	kC = m.G1
	if kC == 2 {
		goto dT
	}
	a1 = a5
	f9 = cp
	ga = cp
	gb = cp
dU:
	kL = m.G1
	if kL == 2 {
		goto dV
	}
	cr = cp
dW:
	kS = m.G1
	if kS == 0 {
		goto dX
	}
	dP = f9
	aD = ga
	gU = 0
dY:
	kV = m.G1
	if kV == 0 {
		goto dZ
	}
	dQ = gb
d0:
	kX = m.G1
	gf = 0
	if base.B2i32(kX == gf)|base.B2i32(cr == gf) != 0 {
		goto d1
	}
d2:
	kZ = m.G1
	if kZ == 0 {
		goto d3
	}
	ct = dQ
d4:
	k0 = m.G1
	if base.B2i32(k0 == 0)|base.B2i32(cr == 1) != 0 {
		goto d5
	}
	dR = a1
d6:
	k3 = m.G1
	if k3 == 0 {
		goto d7
	}
	gh = dR
	gi = ct
d8:
	k4 = m.G1
	if base.B2i32(k4 == 0)|base.B2i32(cr == 2) != 0 {
		goto d9
	}
ea:
	k6 = m.G1
	if k6 == 0 {
		goto eb
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	lg = m.G1
	if lg == 1 {
		t = aC
		u = a5
		v = dN
		w = co
		x = c
		y = dO
		z = bi
		A = j
		B = k
		C = ar
		D = ak
		E = r
		F = g
		G = h
		H = i
		I = aB
		J = al
		K = am
		L = an
		N = ao
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 29
		goto a
	}
	bj = gj
	goto cv
dT:
	kD = m.G2
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = kF - 16
	kG = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(kG)))
	kH = *(*int32)(unsafe.Add(a, uint32(cq)))
	kI = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	kJ = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	kK = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	a1 = kH
	f9 = kK
	ga = kI
	gb = kJ
	goto dU
h:
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = dU
	k9 = m.G2
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(k9))) = lb + 4
	lc = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = dS
	*(*int32)(unsafe.Add(a, uint32(cu)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(cu)+8)) = dT
	*(*int32)(unsafe.Add(a, uint32(cu)+12)) = dP
	ld = m.G2
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(ld))) = lf + 16
	gj = 0
	goto q
dV:
	kM = m.G2
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = kO - 4
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	cr = kR
	goto dW
dX:
	kT = m.G0
	gc = kT - 32
	m.G0 = gc
	kU = *(*int32)(unsafe.Add(a, _consts[29]))
	dP = kU
	aD = gc
	gU = base.I64_extend_i32_u(a1)
	goto dY
dZ:
	gd = base.I32_wrap_i64(gU)
	cs = aC + gd
	if uint32(gd) <= uint32(cs) {
		ct = cs
		goto d4
	}
	m.StepsLeft = b - 1
	kW = Fn2802(m)
	a = m.M
	b = m.StepsLeft
	if kW != 0 {
		gh = a1
		gi = cs
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(aD+16))) = -1
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = aC
	ge = 1
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = ge
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ge
	dQ = cs
	goto d0
d1:
	m.StepsLeft = b - 1
	Fn2803(m, dP, 16871853, aD)
	a = m.M
	b = m.StepsLeft
	kY = m.G1
	if kY == 1 {
		dS = a1
		dT = dQ
		dU = 0
		goto h
	}
	goto d2
d3:
	base.Wasm_trap_unreachable()
	for {
	}
d5:
	m.StepsLeft = b - 1
	k1 = Fn2944(m, ct)
	a = m.M
	b = m.StepsLeft
	gg = 1
	k2 = m.G1
	if k2 == gg {
		dS = a1
		dT = ct
		dU = gg
		goto h
	}
	dR = k1
	goto d6
d7:
	m.G0 = aD + 32
	gj = dR
	goto q
d9:
	m.StepsLeft = b - 1
	Fn2804(m)
	a = m.M
	b = m.StepsLeft
	k5 = m.G1
	if k5 == 1 {
		dS = gh
		dT = gi
		dU = 2
		goto h
	}
	goto ea
eb:
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	cv = *(*int32)(unsafe.Add(a, uint32(f)))
	if cv&8192 != 0 {
		goto ec
	}
	dV = g
ed:
	gk = f + 12
	if co != 0 {
		goto i
	}
	if cv&31 != 26 {
		goto i
	}
	if cv&127002 == 53274 {
		goto i
	}
	if cv&131072 != 0 {
		goto ee
	}
	gl = 1610612736
ef:
	dW = gl
eg:
	gm = *(*int32)(unsafe.Add(a, uint32(gk)))
	gn = 66584576
	if dW&gn != gn {
		goto eh
	}
	lk = *(*int32)(unsafe.Add(a, uint32(f&-65536)))
	ll = int32(*(*uint16)(unsafe.Add(a, uint32(lk+16))))
	gp = ll
ei:
	dX = gp - 16
	if dX == 0 {
		goto r
	}
	if dX == 0 {
		goto r
	}
	base.MemoryCopy(m, bj, dV, dX)
r:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = gm
	*(*int32)(unsafe.Add(a, uint32(f+16))) = bj
	if f == 0 {
		goto s
	}
	if bi != 0 {
		goto s
	}
	lm = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = lm&-405505 | 8192
s:
	gq = f + 20
	*(*int32)(unsafe.Add(a, uint32(gq))) = a5
	d0 = gq
	d1 = a5
	cC = dV
	d2 = gm
	cD = bj
	cE = bi
	cF = j
	cG = gk
	cH = r
	goto m
ec:
	li = *(*int32)(unsafe.Add(a, uint32(g)))
	dV = li
	goto ed
i:
	lj = *(*int32)(unsafe.Add(a, uint32(f+8)))
	dW = lj
	goto eg
ee:
	gl = 1879048193
	goto ef
eh:
	gp = int32(uint32(dW)>>17)&508 + 12
	goto ei
cy:
	gv = f + 20
	lo = *(*int32)(unsafe.Add(a, uint32(gv)))
	gw = f + 16
	lp = *(*int32)(unsafe.Add(a, uint32(gw)))
	bl = gw
	a6 = ar + aL
	bm = gv
	cw = 1
	bn = lp
	bo = lo
	a7 = base.B2i32(uint32(bk&532676608) < 12582912)
	goto cz
cA:
	cx = bk
	gz = a7
	goto cC
cD:
	gA = lq
	goto cE
cF:
	ls = m.G1
	if base.B2i32(ls == 0)|base.B2i32(n == 30) != 0 {
		goto ej
	}
	gB = cx
ek:
	cy = gB
	goto cG
ej:
	m.StepsLeft = b - 1
	lt = Fn1919(m, f)
	a = m.M
	b = m.StepsLeft
	lu = m.G1
	if lu == 1 {
		t = aC
		u = cx
		v = bl
		w = a6
		x = c
		y = bm
		z = cw
		A = bn
		B = bo
		C = ar
		D = ak
		E = a7
		F = g
		G = h
		H = i
		I = aB
		J = al
		K = am
		L = an
		N = ao
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 30
		goto a
	}
	gB = lt
	goto ek
cH:
	gC = 0
	if cy < gC {
		dY = gC
		goto t
	}
	gD = cy & 16777215
	lw = *(*int32)(unsafe.Add(a, _consts[54]))
	if lw <= gD {
		dY = 0
		goto t
	}
	lx = *(*int32)(unsafe.Add(a, uint32(gD<<4)+uint32(_consts[55])))
	dY = lx
t:
	gE = dY + 12
	ly = *(*int32)(unsafe.Add(a, uint32(gE)))
	gF = gE
	gG = ly
	goto cI
cJ:
	cA = aC + a6
	cB = cz + bo
	goto cK
cL:
	m.StepsLeft = b - 1
	lB = Fn2962(m, bn, cA, cB)
	a = m.M
	b = m.StepsLeft
	lC = m.G1
	if lC == 1 {
		t = cA
		u = cB
		v = bl
		w = a6
		x = c
		y = bm
		z = cz
		A = bn
		B = bo
		C = ar
		D = ak
		E = a7
		F = g
		G = h
		H = i
		I = aB
		J = al
		K = am
		L = an
		N = ao
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 31
		goto a
	}
	dZ = lB
	goto cM
cN:
	*(*int32)(unsafe.Add(a, uint32(bm))) = a6
	*(*int32)(unsafe.Add(a, uint32(bl))) = dZ
	goto cO
cP:
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if lF&32 != 0 {
		goto el
	}
	d3 = g
em:
	d4 = d3 + aB
	d5 = aL - aB
	if d5 != 0 {
		goto en
	}
eo:
	if ar != 0 {
		goto ep
	}
eq:
	gI = 12
	gJ = ar + aL
	*(*int32)(unsafe.Add(a, uint32(f+gI))) = gJ
	cI = *(*int32)(unsafe.Add(a, uint32(c+gI)))
	gK = gJ + d3
	lH = 0
	*(*uint8)(unsafe.Add(a, uint32(gK))) = uint8(lH)
	if cI < 2 {
		goto u
	}
	if cI == 0 {
		goto u
	}
	base.MemoryFill(m, gK, int32(0), cI)
u:
	gL = *(*int32)(unsafe.Add(a, uint32(f)))
	if gL&3145728 != 0 {
		goto c
	}
	gM = 127
	gN = int32(uint32(gL)>>22) & gM
	cJ = base.B2i32(gN != gM)
	cK = gN
	d6 = d5
	d7 = cI
	goto cQ
el:
	lG = *(*int32)(unsafe.Add(a, uint32(g)))
	d3 = lG
	goto em
en:
	base.MemoryCopy(m, d4+ar, d4, d5)
	goto eo
ep:
	base.MemoryCopy(m, d4, aj, ar)
	goto eq
cR:
	gO = lI
	goto cS
cT:
	lJ = m.G1
	if base.B2i32(lJ == 0)|base.B2i32(n == 32) != 0 {
		goto er
	}
	gP = cK
es:
	cL = gP
	goto cU
er:
	m.StepsLeft = b - 1
	lK = Fn1919(m, f)
	a = m.M
	b = m.StepsLeft
	lL = m.G1
	if lL == 1 {
		t = cJ
		u = cK
		v = cC
		w = d6
		x = d7
		y = cD
		z = cE
		A = cF
		B = cG
		C = ar
		D = ak
		E = cH
		F = g
		G = h
		H = i
		I = aB
		J = al
		K = am
		L = an
		N = ao
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 32
		goto a
	}
	gP = lK
	goto es
cV:
	gQ = 0
	if cL < gQ {
		d8 = gQ
		goto v
	}
	gR = cL & 16777215
	lN = *(*int32)(unsafe.Add(a, _consts[54]))
	if lN <= gR {
		d8 = 0
		goto v
	}
	lO = *(*int32)(unsafe.Add(a, uint32(gR<<4)+uint32(_consts[55])))
	d8 = lO
v:
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if lP&32 != 0 {
		goto et
	}
	gS = g
eu:
	lR = *(*int32)(unsafe.Add(a, uint32(f+12)))
	cM = lR
	d9 = d8
	ea = gS
	goto cW
et:
	lQ = *(*int32)(unsafe.Add(a, uint32(g)))
	gS = lQ
	goto eu
cX:
	m.StepsLeft = b - 1
	lT = Fn5894(m, ea, cM, d9)
	a = m.M
	b = m.StepsLeft
	lU = m.G1
	if lU == 1 {
		t = cM
		u = d9
		v = cC
		w = d6
		x = d7
		y = cD
		z = cE
		A = cF
		B = cG
		C = ar
		D = ak
		E = cH
		F = ea
		G = h
		H = i
		I = aB
		J = al
		K = am
		L = an
		N = ao
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 33
		goto a
	}
	gT = lT
	goto cY
cZ:
	lW = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = lW&-3145729 | gT
	goto c
c0:
	m.G0 = aj + 16
	m.StepsLeft = b
	return f
}
func Fn6661(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, kU, kV, kW, kX, kY, ac, kZ, k0, k1, k2, k3, k4, k5, k6, k7 int32
	var k8, k9, la, lb, lc, ld, le, lf, lg, iw, H, cs, f, as, ix, N int32
	var aG, ak, a9, O, ee, aH, F, am, T, af, ap, lh, li, lj, lk, ll int32
	var lm, ln, g, lo, lp, iy, bU, c, lq, iz, iA, lr, ls, lt, lu, lv int32
	var lw, lx, aA, ly, lz, lA, lB, lC, lD, lE, iB, lF, iC, lG, lH, lI int32
	var iD, lJ, lK, iE, iF, lL, lM, lN, lO, lP, lQ, iG, lR, lS, lT, lU int32
	var lV, iH, lW, e, lX, lY, ct, iI, lZ, iJ, l5, l6, l7, l8, l9, iK int32
	var ma, mb, cu, iL, mc, ef, md, me, mf, mg, mh, mi, mj, mk, iM, ml int32
	var mm, eg, mn, iN, mo, mp, eh, mq, mr, ms, mt, mu, mv, iO, mw, mx int32
	var my, iP, iQ, mz, bV, mA, mB, ba, mC, mD, iR, cv, cw, mE, iS, ei int32
	var ej, mF, mG, mH, mI, mJ, mK, mL, mM, cx, mN, mO, mP, mQ, mR, mS int32
	var mT, mU, iT, iU, mV, mW, iV, mX, mY, mZ, m0, m1, m2, iW, m3, m4 int32
	var m5, m6, m7, iX, m8, iY, ek, h, m9, iZ, bb, na, nb, av, aI, bW int32
	var i0, nc, bX, i1, nd, cy, i, bY, d, j, ne, i2, nf, ng, k, nh int32
	var ni, el, cz, aJ, bZ, em, en, nj, cA, aK, K, an, nk, nl, nm, G int32
	var nn, no, b0, np, cB, b1, nq, nr, ns, J, nt, nu, aL, bc, nv, aM int32
	var i3, i4, i5, eo, i6, i7, cC, cD, Q, b2, nw, nx, ny, U, nz, nA int32
	var i8, bd, cE, nB, aN, ep, nC, i9, ja, nD, cF, cG, eq, er, nE, nF int32
	var nG, es, b3, jb, et, nH, cH, b4, nI, nJ, nK, ag, nL, nM, jc, be int32
	var cI, nN, aO, eu, nO, jd, je, nP, cJ, cK, ev, ew, nQ, nR, nS, ex int32
	var aq, jf, ey, nT, cL, aP, nU, nV, nW, ao, nX, nY, b5, nZ, ez, aQ int32
	var n0, b6, n1, aR, n2, bf, n3, eA, cM, cN, cO, cP, bg, n4, n5, n6 int32
	var aS, n7, bh, n8, n9, jg, cQ, eB, jh, ji, jj, jk, eC, eD, eE, eF int32
	var eG, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, oa int32
	var ob, c5, oc, od, oe, b7, b8, bi, bj, bk, bl, bm, bn, bo, bp, bq int32
	var br, bs, bt, bu, of, og, c6, c7, oh, oi, oj, jl, eH, eI, eJ, eK int32
	var eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, ok, ol, c8, om, on, oo int32
	var c9, jm, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, op int32
	var oq, or, da, db, os, ot, ou, jn, e8, e9, fa, fb, fc, fd, fe, ff int32
	var fg, fh, fi, fj, fk, fl, ov, ow, dc, ox, oy, oz, jo, fm, fn, fo int32
	var fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, oA, oB, dd, oC, oD int32
	var oE, jp, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN int32
	var fO, fP, fQ, fR, oF, oG, de, oH, oI, oJ, fS, jq, fT, fU, fV, bv int32
	var fW, b9, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, oK, oL, df int32
	var dg, oM, oN, oO, jr, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi int32
	var gj, gk, gl, gm, gn, gp, gq, oP, oQ, dh, oR, oS, oT, gr, js, gs int32
	var gt, gu, bw, gv, ca, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG int32
	var oU, oV, di, dj, oW, oX, oY, jt, gH, gI, gJ, gK, gL, gM, gN, gO int32
	var gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, oZ, o0, dk, o1, o2, o3 int32
	var cb, bx, aT, aU, aB, at, aV, ax, aC, aW, aX, aY, aD, aZ, a0, a1 int32
	var a2, a3, a4, o4, ju, o5, o6, o7, o8, o9, jv, pa, pb, dl, jw, pc int32
	var gZ, pd, pe, pf, pg, ph, pi, pj, pk, jx, pl, pm, g0, pn, jy, po int32
	var pp, g1, pq, pr, ps, pt, pu, pv, jz, pw, px, py, jA, pz, dm, pA int32
	var pB, pC, dn, pD, pE, jB, jC, pF, do, dp, pG, pH, pI, by, bz, bA int32
	var bB, bC, bD, bE, bF, bG, bH, bI, cc, bJ, bK, cd, bL, bM, bN, bO int32
	var pJ, jD, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, g2, dB, dC int32
	var g3, dD, g4, dE, dF, pK, g5, g6, g7, g8, g9, ha, hb, hc, hd, he int32
	var hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, pL, dG, jE, jF, jG, jH int32
	var ar, ah, a5, aw, aE, L, X, a6, I, P, a7, Y, V, W, Z, R int32
	var aa, ab, S, pM, ce, jI, dH, jJ, hp, jK, aF, hq, hr, jL, a8, jM int32
	var cf, jN, hs, jO, cg, dI, dJ, dK, dL, ht, ai, ad, pN, dM, hu, dN int32
	var jP, jQ, hv, jR, jS, dO, hw, au, pO, ch, ci, pP, pQ, pR, pS, pT int32
	var pU, hx, pV, pW, pX, dP, hy, dQ, pY, pZ, p0, p1, p2, p3, p4, hz int32
	var p5, jT, p6, p7, dR, p8, jU, p9, qa, jV, jW, qb, qc, qd, qe, qf int32
	var qg, hA, qh, qi, qj, jX, qk, hB, ql, jY, hC, hD, qm, jZ, j0, j1 int32
	var hE, ay, qn, qo, j2, dS, az, qp, dT, qq, qr, qs, qt, qu, qv, j3 int32
	var qw, qx, dU, hF, qy, qz, qA, qB, qC, qD, qE, qF, j4, qG, qH, j5 int32
	var qI, qJ, qK, qL, qM, qN, qO, j6, qP, qQ, qR, j7, qS, dV, qT, qU int32
	var qV, hG, qW, cj, qX, dW, qY, qZ, q0, q1, q2, q3, j8, q4, q5, dX int32
	var hH, q6, q7, q8, q9, ra, rb, rc, rd, j9, re, rf, ka, rg, rh, ri int32
	var rj, rk, rl, rm, kb, rn, ro, rp, kc, rq, dY, rr, kd, rs, rt, ru int32
	var rv, rw, hI, rx, ry, rz, dZ, hJ, ke, rA, rB, rC, rD, rE, rF, rG int32
	var kf, rH, rI, hK, rJ, kg, rK, rL, kh, rM, rN, rO, rP, rQ, rR, rS int32
	var hL, rT, rU, rV, ki, rW, kj, ck, rX, kk, hM, bP, bQ, bR, rY, rZ int32
	var r0, r1, r2, r3, r4, r5, hN, r6, r7, r8, r9, sa, sb, sc, sd, kl int32
	var km, se, sf, sg, sh, si, hO, sj, sk, sl, d0, hP, kn, sm, sn, so int32
	var sp, sq, sr, ss, ko, st, su, hQ, sv, kp, kq, sw, sx, kr, sy, sz int32
	var sA, sB, sC, sD, sE, hR, sF, sG, sH, ks, sI, kt, sJ, sK, sL, sM int32
	var sN, sO, ku, sP, sQ, sR, sS, sT, kv, sU, bS, sV, kw, d1, bT, sW int32
	var sX, sY, kx, sZ, s0, cl, s1, ky, s2, s3, s4, s5, s6, hS, s7, s8 int32
	var s9, hT, hU, kz, ta, tb, tc, td, te, tf, tg, hV, th, ti, cm, tj int32
	var d2, d3, tk, kA, tl, tm, kB, tn, d4, to, hW, tp, tq, kC, tr, kD int32
	var kE, ts, tt, tu, tv, tw, tx, hX, ty, tz, tA, kF, tB, d5, tC, tD int32
	var tE, tF, tG, tH, tI, tJ, hY, tK, tL, tM, tN, tO, tP, tQ, tR, kG int32
	var tS, tT, tU, tV, tW, tX, tY, kH, tZ, t0, t1, t2, t3, t4, t5, kI int32
	var hZ, h0, h1, h2, h3, t6, t7, d6, t8, t9, ua, h4, h5, h6, h7, h8 int32
	var d7, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il, d8, ub, kJ int32
	var im, d9, in, ea, io, aj, ip, iq, ir, eb, is, cn, it, iu, co, cp int32
	var cq, cr, iv, uc, ec, ud, kK, ue, kL, kM, kN, kO, kP, kQ, ed, uf int32
	var ug, uh, kR, kS, kT, ui, l, n, o, p, q, r, s, t, u, v int32
	var w, x, y, z, A, B, C, D, E, uj, uk, ul, um, un, uo, ae int32
	var up, uq, ur int32
	var us, ut, uu int64
	al = 0
	kU = m.G1
	if kU == 2 {
		goto G
	}
	iw = l0
	H = l1
	cs = l2
	f = l3
	as = l4
	ix = al
	N = al
	aG = al
	ak = al
	a9 = al
	O = al
	ee = al
	aH = al
	F = al
	am = al
	T = al
	af = al
	ap = al
H:
	lh = m.G1
	if lh == 2 {
		goto I
	}
	g = al
J:
	lo = m.G1
	if lo == 0 {
		goto K
	}
	bU = iw
	c = ix
L:
	lq = m.G1
	iz = 0
	if base.B2i32(lq == iz)|base.B2i32(g == iz) != 0 {
		goto M
	}
	e = ee
N:
	lX = m.G1
	lY = m.G1
	if lY != 0 {
		goto O
	}
	ct = base.B2i32(e == 2)
P:
	if ct != 0 {
		goto Q
	}
	iI = 1
R:
	if iI != 0 {
		goto S
	}
	kS = bU
	kT = c
T:
	ui = m.G1
	if ui == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	kV = m.G2
	kW = m.G2
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	*(*int32)(unsafe.Add(a, uint32(kV))) = kX - 72
	kY = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(kY)))
	kZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	k0 = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	k1 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	k2 = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	k3 = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	k4 = *(*int32)(unsafe.Add(a, uint32(ac)+24))
	k5 = *(*int32)(unsafe.Add(a, uint32(ac)+28))
	k6 = *(*int32)(unsafe.Add(a, uint32(ac)+32))
	k7 = *(*int32)(unsafe.Add(a, uint32(ac)+36))
	k8 = *(*int32)(unsafe.Add(a, uint32(ac)+40))
	k9 = *(*int32)(unsafe.Add(a, uint32(ac)+44))
	la = *(*int32)(unsafe.Add(a, uint32(ac)+48))
	lb = *(*int32)(unsafe.Add(a, uint32(ac)+52))
	lc = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	ld = *(*int32)(unsafe.Add(a, uint32(ac)+60))
	le = *(*int32)(unsafe.Add(a, uint32(ac)+64))
	lf = *(*int32)(unsafe.Add(a, uint32(ac)+68))
	lg = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	iw = kZ
	H = lg
	cs = k0
	f = k1
	as = k2
	ix = k3
	N = k4
	aG = k5
	ak = k6
	a9 = k7
	O = k8
	ee = k9
	aH = la
	F = lb
	am = lc
	T = ld
	af = le
	ap = lf
	goto H
a:
	uj = m.G2
	uk = *(*int32)(unsafe.Add(a, uint32(uj)))
	*(*int32)(unsafe.Add(a, uint32(uk))) = E
	ul = m.G2
	um = m.G2
	un = *(*int32)(unsafe.Add(a, uint32(um)))
	*(*int32)(unsafe.Add(a, uint32(ul))) = un + 4
	uo = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(uo)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = l
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(ae)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(ae)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(ae)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(ae)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(ae)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(ae)+40)) = w
	*(*int32)(unsafe.Add(a, uint32(ae)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(ae)+48)) = y
	*(*int32)(unsafe.Add(a, uint32(ae)+52)) = z
	*(*int32)(unsafe.Add(a, uint32(ae)+56)) = A
	*(*int32)(unsafe.Add(a, uint32(ae)+60)) = B
	*(*int32)(unsafe.Add(a, uint32(ae)+64)) = C
	*(*int32)(unsafe.Add(a, uint32(ae)+68)) = D
	up = m.G2
	uq = m.G2
	ur = *(*int32)(unsafe.Add(a, uint32(uq)))
	*(*int32)(unsafe.Add(a, uint32(up))) = ur + 72
	m.StepsLeft = b
	return 0
I:
	li = m.G2
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(li))) = lk - 4
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	g = ln
	goto J
K:
	lp = m.G0
	iy = lp - 176
	m.G0 = iy
	bU = 2
	c = iy
	goto L
M:
	iA = 0
	lr = m.G1
	if lr == 2 {
		goto V
	}
	aA = cs
W:
	ly = m.G1
	if ly == 2 {
		goto X
	}
	iB = iA
Y:
	lF = m.G1
	if lF != 0 {
		goto Z
	}
	iC = base.B2i32(aA == 0)
aa:
	lG = m.G1
	if lG == 0 {
		goto ab
	}
ac:
	lI = m.G1
	iD = 0
	if base.B2i32(lI == iD)|base.B2i32(iB == iD) != 0 {
		goto ad
	}
	iE = aA
ae:
	iF = iE
af:
	lL = m.G1
	if lL == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	lW = m.G1
	if lW == 1 {
		l = bU
		n = H
		o = cs
		p = f
		q = as
		r = c
		s = N
		t = aG
		u = ak
		v = a9
		w = O
		x = ee
		y = aH
		z = F
		A = am
		B = T
		C = af
		D = ap
		E = 0
		goto a
	}
	e = iH
	goto N
V:
	ls = m.G2
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = lu - 4
	lv = m.G2
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	aA = lx
	goto W
ah:
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(lN))) = 0
	lO = m.G2
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	iG = 4
	*(*int32)(unsafe.Add(a, uint32(lO))) = lQ + iG
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lS))) = aA
	lT = m.G2
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = lV + iG
	iH = 0
	goto g
X:
	lz = m.G2
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = lB - 4
	lC = m.G2
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	iB = lE
	goto Y
Z:
	iC = iA
	goto aa
ab:
	if iC != 0 {
		goto h
	}
	if aA&3 != 0 {
		goto h
	}
	lH = *(*int32)(unsafe.Add(a, uint32(aA)))
	if lH&31 == 5 {
		iF = aA
		goto af
	}
h:
	goto ac
ad:
	m.StepsLeft = b - 1
	lJ = Fn4449(m, aA, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	lK = m.G1
	if lK == 1 {
		goto ah
	}
	iE = lJ
	goto ae
ag:
	iH = iF
	goto g
O:
	ct = cs
	goto P
Q:
	iI = lX
	goto R
S:
	lZ = m.G1
	if base.B2i32(lZ == 0)|base.B2i32(g == 1) != 0 {
		goto ai
	}
	bV = bU
aj:
	mA = m.G1
	if mA == 0 {
		goto ak
	}
	ba = ct
al:
	mC = m.G1
	if mC == 0 {
		goto am
	}
	cv = bV
	cw = a9
an:
	mE = m.G1
	if mE == 0 {
		goto ao
	}
	ej = cv
ap:
	mF = m.G1
	if base.B2i32(mF == 0)|base.B2i32(g == 2) != 0 {
		goto aq
	}
	iY = cw
ar:
	ek = ej
	h = iY
i:
	m9 = m.G1
	if m9 == 0 {
		goto as
	}
	cy = ek
	i = ba
	bY = as
	d = aG
	j = aH
at:
	ne = m.G1
	if base.B2i32(ne == 0)|base.B2i32(g == 3) != 0 {
		goto au
	}
	k = ap
av:
	nh = m.G1
	if nh == 0 {
		goto aw
	}
	cA = cy
	aK = bY
	K = ak
	an = am
ax:
	nk = m.G1
	if base.B2i32(nk == 0)|base.B2i32(g == 4) != 0 {
		goto ay
	}
	G = af
az:
	nn = m.G1
	if nn == 0 {
		goto aA
	}
	cB = cA
	b1 = aK
aB:
	nq = m.G1
	if base.B2i32(nq == 0)|base.B2i32(g == 5) != 0 {
		goto aC
	}
	J = T
aD:
	nt = m.G1
	if nt == 0 {
		goto aE
	}
	cC = cB
	cD = b1
	Q = N
	b2 = O
aF:
	nw = m.G1
	if base.B2i32(nw == 0)|base.B2i32(g == 6) != 0 {
		goto aG
	}
	U = an
aH:
	nz = m.G1
	if nz == 0 {
		goto aI
	}
	bd = cC
	cE = cD
aJ:
	nB = m.G1
	if nB == 0 {
		goto aK
	}
	cF = bd
	cG = H
	eq = cE
	er = b2
aL:
	nE = m.G1
	if base.B2i32(nE == 0)|base.B2i32(g == 7) != 0 {
		goto aM
	}
aN:
	nG = m.G1
	if nG == 0 {
		goto aO
	}
	es = cF
	b3 = cG
	jb = eq
	et = er
aP:
	nH = m.G1
	if nH == 0 {
		goto aQ
	}
	cH = es
	b4 = jb
aR:
	nI = m.G1
	if base.B2i32(nI == 0)|base.B2i32(g == 8) != 0 {
		goto aS
	}
	ag = et
aT:
	nL = m.G1
	if nL == 0 {
		goto aU
	}
	be = cH
	cI = b4
aV:
	nN = m.G1
	if nN == 0 {
		goto aW
	}
	cJ = be
	cK = b3
	ev = cI
	ew = F
aX:
	nQ = m.G1
	if base.B2i32(nQ == 0)|base.B2i32(g == 9) != 0 {
		goto aY
	}
aZ:
	nS = m.G1
	if nS == 0 {
		goto a0
	}
	ex = cJ
	aq = cK
	jf = ev
	ey = ew
a1:
	nT = m.G1
	if nT == 0 {
		goto a2
	}
	cL = ex
	aP = jf
a3:
	nU = m.G1
	if base.B2i32(nU == 0)|base.B2i32(g == 10) != 0 {
		goto a4
	}
	ao = ey
a5:
	nX = m.G1
	if nX == 0 {
		goto a6
	}
	cM = cL
	cN = aP
	cO = Q
	cP = K
	bg = h
a7:
	n4 = m.G1
	if base.B2i32(n4 == 0)|base.B2i32(g == 11) != 0 {
		goto a8
	}
	aS = cN
a9:
	n7 = m.G1
	if n7 == 0 {
		goto ba
	}
	eG = cM
	cR = aq
	cS = i
	cT = aS
	cU = cO
	cV = d
	cW = cP
	cX = bg
	cY = ag
	cZ = j
	c0 = ao
	c1 = U
	c2 = J
	c3 = G
	c4 = k
j:
	oa = m.G1
	if oa == 0 {
		goto bb
	}
	c5 = eG
bc:
	oc = m.G1
	if base.B2i32(oc == 0)|base.B2i32(g == 12) != 0 {
		goto bd
	}
be:
	oe = m.G1
	if oe == 0 {
		goto bf
	}
	b7 = c5
	b8 = cR
	bi = cS
	bj = cT
	bk = cU
	bl = cV
	bm = cW
	bn = cX
	bo = cY
	bp = cZ
	bq = c0
	br = c1
	bs = c2
	bt = c3
	bu = c4
c:
	of = m.G1
	if of == 0 {
		goto bg
	}
	c6 = b7
	c7 = b8
bh:
	oh = m.G1
	if base.B2i32(oh == 0)|base.B2i32(g == 13) != 0 {
		goto bi
	}
bj:
	oj = m.G1
	if oj == 0 {
		goto bk
	}
	jl = c6
	eH = c7
	eI = bi
	eJ = bj
	eK = bk
	eL = bl
	eM = bm
	eN = bn
	eO = bo
	eP = bp
	eQ = bq
	eR = br
	eS = bs
	eT = bt
	eU = bu
bl:
	ok = m.G1
	if ok == 0 {
		goto bm
	}
	c8 = jl
bn:
	om = m.G1
	if base.B2i32(om == 0)|base.B2i32(g == 14) != 0 {
		goto bo
	}
bp:
	oo = m.G1
	if oo == 0 {
		goto bq
	}
	c9 = c8
	jm = eH
	eV = eI
	eW = eJ
	eX = eK
	eY = eL
	eZ = eM
	e0 = eN
	e1 = eO
	e2 = eP
	e3 = eQ
	e4 = eR
	e5 = eS
	e6 = eT
	e7 = eU
br:
	op = m.G1
	if op == 0 {
		goto bs
	}
	da = c9
	db = jm
bt:
	os = m.G1
	if base.B2i32(os == 0)|base.B2i32(g == 15) != 0 {
		goto bu
	}
bv:
	ou = m.G1
	if ou == 0 {
		goto bw
	}
	jn = da
	e8 = db
	e9 = eV
	fa = eW
	fb = eX
	fc = eY
	fd = eZ
	fe = e0
	ff = e1
	fg = e2
	fh = e3
	fi = e4
	fj = e5
	fk = e6
	fl = e7
bx:
	ov = m.G1
	if ov == 0 {
		goto by
	}
	dc = jn
bz:
	ox = m.G1
	if base.B2i32(ox == 0)|base.B2i32(g == 16) != 0 {
		goto bA
	}
bB:
	oz = m.G1
	if oz == 0 {
		goto bC
	}
	jo = dc
	fm = e8
	fn = e9
	fo = fa
	fp = fb
	fq = fc
	fr = fd
	fs = fe
	ft = ff
	fu = fg
	fv = fh
	fw = fi
	fx = fj
	fy = fk
	fz = fl
bD:
	oA = m.G1
	if oA == 0 {
		goto bE
	}
	dd = jo
bF:
	oC = m.G1
	if base.B2i32(oC == 0)|base.B2i32(g == 17) != 0 {
		goto bG
	}
bH:
	oE = m.G1
	if oE == 0 {
		goto bI
	}
	jp = dd
	fA = fm
	fB = fn
	fC = f
	fD = fo
	fE = c
	fF = g
	fG = fp
	fH = fq
	fI = fr
	fJ = fs
	fK = ft
	fL = e
	fM = fu
	fN = fv
	fO = fw
	fP = fx
	fQ = fy
	fR = fz
bJ:
	oF = m.G1
	if oF == 0 {
		goto bK
	}
	de = jp
bL:
	oH = m.G1
	if base.B2i32(oH == 0)|base.B2i32(fF == 18) != 0 {
		goto bM
	}
bN:
	oJ = m.G1
	if oJ == 0 {
		goto bO
	}
	fS = de
	jq = fA
	fT = fB
	fU = fC
	fV = fD
	bv = fE
	fW = fF
	b9 = fG
	fX = fH
	fY = fI
	fZ = fJ
	f0 = fK
	f1 = fL
	f2 = fM
	f3 = fN
	f4 = fO
	f5 = fP
	f6 = fQ
	f7 = fR
bP:
	oK = m.G1
	if oK == 0 {
		goto bQ
	}
	df = fS
	dg = jq
bR:
	oM = m.G1
	if base.B2i32(oM == 0)|base.B2i32(fW == 19) != 0 {
		goto bS
	}
bT:
	oO = m.G1
	if oO == 0 {
		goto bU
	}
	jr = df
	f8 = dg
	f9 = fT
	ga = fU
	gb = fV
	gc = bv
	gd = fW
	ge = b9
	gf = fX
	gg = fY
	gh = fZ
	gi = f0
	gj = f1
	gk = f2
	gl = f3
	gm = f4
	gn = f5
	gp = f6
	gq = f7
bV:
	oP = m.G1
	if oP == 0 {
		goto bW
	}
	dh = jr
bX:
	oR = m.G1
	if base.B2i32(oR == 0)|base.B2i32(gd == 20) != 0 {
		goto bY
	}
bZ:
	oT = m.G1
	if oT == 0 {
		goto b0
	}
	gr = dh
	js = f8
	gs = f9
	gt = ga
	gu = gb
	bw = gc
	gv = gd
	ca = ge
	gw = gf
	gx = gg
	gy = gh
	gz = gi
	gA = gj
	gB = gk
	gC = gl
	gD = gm
	gE = gn
	gF = gp
	gG = gq
b1:
	oU = m.G1
	if oU == 0 {
		goto b2
	}
	di = gr
	dj = js
b3:
	oW = m.G1
	if base.B2i32(oW == 0)|base.B2i32(gv == 21) != 0 {
		goto b4
	}
b5:
	oY = m.G1
	if oY == 0 {
		goto b6
	}
	jt = di
	gH = dj
	gI = gs
	gJ = gt
	gK = gu
	gL = bw
	gM = gv
	gN = ca
	gO = gw
	gP = gx
	gQ = gy
	gR = gz
	gS = gA
	gT = gB
	gU = gC
	gV = gD
	gW = gE
	gX = gF
	gY = gG
b7:
	oZ = m.G1
	if oZ == 0 {
		goto b8
	}
	dk = jt
b9:
	o1 = m.G1
	if base.B2i32(o1 == 0)|base.B2i32(gM == 22) != 0 {
		goto ca
	}
cb:
	o3 = m.G1
	if o3 == 0 {
		goto cc
	}
	cb = dk
	bx = gH
	aT = gI
	aU = gJ
	aB = gK
	at = gL
	aV = gM
	ax = gN
	aC = gO
	aW = gP
	aX = gQ
	aY = gR
	aD = gS
	aZ = gT
	a0 = gU
	a1 = gV
	a2 = gW
	a3 = gX
	a4 = gY
e:
	o4 = m.G1
	if base.B2i32(o4 == 0)|base.B2i32(aV == 23) != 0 {
		goto cd
	}
	dm = cb
ce:
	pA = m.G1
	if base.B2i32(pA == 0)|base.B2i32(aV == 24) != 0 {
		goto cf
	}
	dn = dm
cg:
	pD = m.G1
	if pD == 0 {
		goto ch
	}
	do = dn
	dp = bx
ci:
	pG = m.G1
	if base.B2i32(pG == 0)|base.B2i32(aV == 25) != 0 {
		goto cj
	}
ck:
	pI = m.G1
	if pI == 0 {
		goto cl
	}
	by = do
	bz = dp
	bA = aT
	bB = aU
	bC = aB
	bD = at
	bE = aV
	bF = ax
	bG = aC
	bH = aW
	bI = aX
	cc = aY
	bJ = aD
	bK = aZ
	cd = a0
	bL = a1
	bM = a2
	bN = a3
	bO = a4
d:
	pJ = m.G1
	if pJ == 0 {
		goto cm
	}
	dq = by
	dr = bz
	ds = bA
	dt = bB
	du = bC
	dv = bD
	dw = bE
	dx = bF
	dy = bG
	dz = bH
	dA = bI
	g2 = cc
	dB = bJ
	dC = bK
	g3 = cd
	dD = bL
	g4 = bM
	dE = bN
	dF = bO
k:
	pK = m.G1
	if pK == 0 {
		goto cn
	}
	g6 = dq
	g7 = dr
	g8 = ds
	g9 = dt
	ha = du
	hb = dv
	hc = dw
	hd = dx
	he = dy
	hf = dz
	hg = dA
	hh = g2
	hi = dB
	hj = dC
	hk = g3
	hl = dD
	hm = g4
	hn = dE
	ho = dF
l:
	pL = m.G1
	if pL == 0 {
		goto co
	}
	jE = hh
	jF = hk
	jG = hm
	jH = hn
cp:
	ar = g6
	ah = g7
	a5 = g8
	aw = g9
	aE = ha
	L = hb
	X = hc
	a6 = hd
	I = he
	P = hf
	a7 = hg
	Y = jE
	V = hi
	W = hj
	Z = jF
	R = hl
	aa = jG
	ab = jH
	S = ho
b:
	pM = m.G1
	if pM == 0 {
		goto cq
	}
	dK = ar
	dL = a5
	ht = aE
	ai = a6
	ad = a7
cr:
	pN = m.G1
	if pN == 0 {
		goto cs
	}
	dO = dK
	hw = dL
	au = ht
ct:
	pO = m.G1
	if pO == 0 {
		goto cu
	}
	ch = dO
	ci = hw
cv:
	pP = m.G1
	if base.B2i32(pP == 0)|base.B2i32(X == 26) != 0 {
		goto cw
	}
	hB = aw
cx:
	ql = m.G1
	if ql == 0 {
		j1 = ch
		hE = ci
		ay = hB
		goto cy
	}
	jY = ch
	hC = ci
	hD = hB
cz:
	qm = m.G1
	if qm == 0 {
		goto cA
	}
	j0 = jY
cB:
	j1 = j0
	hE = hC
	ay = hD
cy:
	qn = m.G1
	if qn == 0 {
		goto cC
	}
	dS = j1
	az = hE
cD:
	qp = m.G1
	if qp == 0 {
		goto cE
	}
	dT = dS
cF:
	qq = m.G1
	if base.B2i32(qq == 0)|base.B2i32(X == 27) != 0 {
		goto cG
	}
	dV = dT
cH:
	qT = m.G1
	if base.B2i32(qT == 0)|base.B2i32(X == 28) != 0 {
		goto cI
	}
	hG = dV
cJ:
	qW = m.G1
	if qW == 0 {
		ck = hG
		goto cK
	}
	cj = hG
cL:
	qX = m.G1
	if qX == 0 {
		goto cM
	}
	dW = cj
cN:
	qY = m.G1
	if base.B2i32(qY == 0)|base.B2i32(X == 29) != 0 {
		goto cO
	}
	dY = dW
cP:
	rr = m.G1
	if base.B2i32(rr == 0)|base.B2i32(X == 30) != 0 {
		goto cQ
	}
	kj = dY
cR:
	ck = kj
cK:
	rX = m.G1
	if rX == 0 {
		goto cS
	}
	hM = ck
	bP = az
	bQ = ay
	bR = au
cT:
	rY = m.G1
	if base.B2i32(rY == 0)|base.B2i32(X == 31) != 0 {
		goto cU
	}
	bS = hM
cV:
	sV = m.G1
	if sV == 0 {
		goto cW
	}
	d1 = ah
	bT = L
cX:
	sW = m.G1
	if base.B2i32(sW == 0)|base.B2i32(X == 32) != 0 {
		goto cY
	}
	kx = d1
cZ:
	sZ = m.G1
	if sZ == 0 {
		goto c0
	}
	cl = kx
c1:
	s1 = m.G1
	if base.B2i32(s1 == 0)|base.B2i32(X == 33) != 0 {
		goto c2
	}
	d5 = bS
c3:
	tC = m.G1
	if base.B2i32(tC == 0)|base.B2i32(X == 34) != 0 {
		goto c4
	}
c5:
	t5 = m.G1
	if t5 == 0 {
		goto c6
	}
	kI = d5
	hZ = cl
	h0 = bP
	h1 = bQ
	h2 = bR
	h3 = bT
c7:
	t6 = m.G1
	if t6 == 0 {
		goto c8
	}
	d6 = kI
c9:
	t8 = m.G1
	if base.B2i32(t8 == 0)|base.B2i32(X == 35) != 0 {
		goto da
	}
db:
	ua = m.G1
	if ua == 0 {
		goto dc
	}
	h4 = d6
	h5 = hZ
	h6 = h0
	h7 = h1
	h8 = h2
	d7 = h3
	h9 = X
	ia = ai
	ib = I
	ic = P
	id = ad
	ie = Y
	ig = V
	ih = W
	ii = Z
	ij = R
	ik = aa
	il = ab
	d8 = S
m:
	ub = m.G1
	if ub == 0 {
		goto dd
	}
	kJ = ic
de:
	im = h4
	d9 = h5
	in = h6
	ea = h7
	io = h8
	aj = d7
	ip = h9
	iq = ia
	ir = ib
	eb = kJ
	is = id
	cn = ie
	it = ig
	iu = ih
	co = ii
	cp = ij
	cq = ik
	cr = il
	iv = d8
n:
	uc = m.G1
	if uc == 0 {
		goto df
	}
	ed = im
dg:
	uf = m.G1
	if base.B2i32(uf == 0)|base.B2i32(ip == 36) != 0 {
		goto dh
	}
	kR = ed
di:
	kS = kR
	kT = aj
	goto T
ai:
	iJ = 0
	l5 = m.G1
	if l5 == 2 {
		goto dj
	}
	cu = e
	iL = iJ
dk:
	mc = m.G1
	if mc != 0 {
		goto dl
	}
	ef = 0
dm:
	md = m.G1
	me = m.G1
	if me == 2 {
		goto dn
	}
	iM = iJ
do:
	if base.B2i32(md == 0)|base.B2i32(iM == 0) != 0 {
		goto dp
	}
	eg = cu
dq:
	mn = m.G1
	if mn == 0 {
		goto dr
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	iQ = 1
	mz = m.G1
	if mz == iQ {
		l = bU
		n = H
		o = ct
		p = f
		q = as
		r = c
		s = N
		t = aG
		u = ak
		v = a9
		w = O
		x = e
		y = aH
		z = F
		A = am
		B = T
		C = af
		D = ap
		E = iQ
		goto a
	}
	bV = iP
	goto aj
ds:
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mr))) = 0
	ms = m.G2
	mt = m.G2
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	*(*int32)(unsafe.Add(a, uint32(ms))) = mu + 4
	mv = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(mv)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = cu
	*(*int32)(unsafe.Add(a, uint32(iO)+4)) = ef
	mw = m.G2
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(mw))) = my + 8
	iP = 0
	goto o
dj:
	l6 = m.G2
	l7 = m.G2
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = l8 - 8
	l9 = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(l9)))
	ma = *(*int32)(unsafe.Add(a, uint32(iK)))
	mb = *(*int32)(unsafe.Add(a, uint32(iK)+4))
	cu = ma
	iL = mb
	goto dk
dl:
	ef = iL
	goto dm
dn:
	mf = m.G2
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mf))) = mh - 4
	mi = m.G2
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	iM = mk
	goto do
dp:
	m.StepsLeft = b - 1
	ml = Fn1919(m, cu)
	a = m.M
	b = m.StepsLeft
	mm = m.G1
	if mm == 1 {
		goto ds
	}
	eg = ml
	goto dq
dr:
	if eg < 0 {
		eh = ef
		goto p
	}
	iN = eg & 16777215
	mo = *(*int32)(unsafe.Add(a, _consts[54]))
	if mo <= iN {
		eh = 0
		goto p
	}
	mp = *(*int32)(unsafe.Add(a, uint32(iN<<4)+uint32(_consts[55])))
	eh = mp
p:
	iP = eh
	goto o
ak:
	mB = *(*int32)(unsafe.Add(a, uint32(bV+12)))
	ba = base.B2i32(mB != 1)
	goto al
am:
	if ba != 0 {
		eG = bV
		cR = H
		cS = ba
		cT = as
		cU = N
		cV = aG
		cW = ak
		cX = a9
		cY = O
		cZ = aH
		c0 = F
		c1 = am
		c2 = T
		c3 = af
		c4 = ap
		goto j
	}
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(bV+71))))
	iR = mD & 1
	if iR != 0 {
		eG = iR
		cR = H
		cS = ba
		cT = as
		cU = N
		cV = aG
		cW = ak
		cX = a9
		cY = O
		cZ = aH
		c0 = F
		c1 = am
		c2 = T
		c3 = af
		c4 = ap
		goto j
	}
	cv = base.B2i32(as == 2)
	cw = -1
	goto an
ao:
	if cv != 0 {
		ek = cv
		h = cw
		goto i
	}
	iS = 0
	ei = base.B2i32(as&1 == iS)
	if ei != iS {
		ej = ei
		goto ap
	}
	ek = ei
	h = as >> 1
	goto i
aq:
	mG = m.G1
	if mG == 2 {
		goto dt
	}
	cx = as
du:
	mN = m.G1
	mO = m.G1
	if mO == 2 {
		goto dv
	}
	iT = 0
dw:
	if base.B2i32(mN == 0)|base.B2i32(iT == 0) != 0 {
		goto dx
	}
	iV = cx
dy:
	mX = m.G1
	if mX == 0 {
		goto dz
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m8 = m.G1
	if m8 == 1 {
		l = ej
		n = H
		o = ba
		p = f
		q = as
		r = c
		s = N
		t = aG
		u = ak
		v = cw
		w = O
		x = e
		y = aH
		z = F
		A = am
		B = T
		C = af
		D = ap
		E = 2
		goto a
	}
	iY = iX
	goto ar
dt:
	mH = m.G2
	mI = m.G2
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	*(*int32)(unsafe.Add(a, uint32(mH))) = mJ - 4
	mK = m.G2
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	cx = mM
	goto du
dA:
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = iU
	m0 = m.G2
	m1 = m.G2
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	iW = 4
	*(*int32)(unsafe.Add(a, uint32(m0))) = m2 + iW
	m3 = m.G2
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	*(*int32)(unsafe.Add(a, uint32(m4))) = cx
	m5 = m.G2
	m6 = m.G2
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	*(*int32)(unsafe.Add(a, uint32(m5))) = m7 + iW
	iX = 0
	goto q
dv:
	mP = m.G2
	mQ = m.G2
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	*(*int32)(unsafe.Add(a, uint32(mP))) = mR - 4
	mS = m.G2
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	iT = mU
	goto dw
dx:
	iU = 0
	m.StepsLeft = b - 1
	mV = Fn4279(m, cx, iU)
	a = m.M
	b = m.StepsLeft
	mW = m.G1
	if mW == 1 {
		goto dA
	}
	iV = mV
	goto dy
dz:
	iX = iV
	goto q
as:
	iZ = e + 16
	bb = *(*int32)(unsafe.Add(a, uint32(e+12)))
	na = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if na&32 != 0 {
		goto dB
	}
	av = iZ
dC:
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = av
	aI = bb + av
	if uint32(av) < uint32(aI) {
		goto dD
	}
dE:
	cy = c + 172
	i = bb
	bY = c + 168
	d = aI
	j = av
	goto at
dB:
	nb = *(*int32)(unsafe.Add(a, uint32(iZ)))
	av = nb
	goto dC
dD:
	bW = int32(*(*int8)(unsafe.Add(a, uint32(av))))
	i0 = base.B2i32(bW == 32)
	if bW == 32 {
		b7 = bW
		b8 = H
		bi = bb
		bj = i0
		bk = N
		bl = aI
		bm = ak
		bn = h
		bo = O
		bp = av
		bq = F
		br = am
		bs = T
		bt = af
		bu = ap
		goto c
	}
	nc = base.B2i32(4294967290 < uint32(bW-14))
	if 4294967290 < uint32(bW-14) {
		b7 = nc
		b8 = H
		bi = bb
		bj = i0
		bk = N
		bl = aI
		bm = ak
		bn = h
		bo = O
		bp = av
		bq = F
		br = am
		bs = T
		bt = af
		bu = ap
		goto c
	}
	bX = int32(*(*int8)(unsafe.Add(a, uint32(aI-1))))
	i1 = base.B2i32(bX == 32)
	if bX == 32 {
		b7 = bX
		b8 = H
		bi = bb
		bj = i1
		bk = N
		bl = aI
		bm = ak
		bn = h
		bo = O
		bp = av
		bq = F
		br = am
		bs = T
		bt = af
		bu = ap
		goto c
	}
	nd = base.B2i32(4294967291 <= uint32(bX-14))
	if 4294967291 <= uint32(bX-14) {
		b7 = nd
		b8 = H
		bi = bb
		bj = i1
		bk = N
		bl = aI
		bm = ak
		bn = h
		bo = O
		bp = av
		bq = F
		br = am
		bs = T
		bt = af
		bu = ap
		goto c
	}
	goto dE
au:
	i2 = 1
	m.StepsLeft = b - 1
	nf = Fn1633(m, j, i, cy, bY, 10, i2)
	a = m.M
	b = m.StepsLeft
	ng = m.G1
	if ng == i2 {
		l = cy
		n = H
		o = i
		p = f
		q = bY
		r = c
		s = N
		t = d
		u = ak
		v = h
		w = O
		x = e
		y = j
		z = F
		A = am
		B = T
		C = af
		D = ap
		E = 3
		goto a
	}
	k = nf
	goto av
aw:
	ni = base.B2i32(k == 2)
	if k == 2 {
		jl = ni
		eH = H
		eI = i
		eJ = bY
		eK = N
		eL = d
		eM = ak
		eN = h
		eO = O
		eP = j
		eQ = F
		eR = am
		eS = T
		eT = af
		eU = k
		goto bl
	}
	el = *(*int32)(unsafe.Add(a, uint32(c)+168))
	cz = base.B2i32(uint32(el) <= 3)
	if uint32(el) <= 3 {
		c9 = el
		jm = H
		eV = i
		eW = cz
		eX = N
		eY = d
		eZ = ak
		e0 = h
		e1 = O
		e2 = j
		e3 = F
		e4 = am
		e5 = T
		e6 = af
		e7 = k
		goto br
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if aJ == d {
		goto dF
	}
	em = 2
	en = -1
	if d-aJ <= 0 {
		g6 = aJ
		g7 = H
		g8 = i
		g9 = f
		ha = cz
		hb = c
		hc = g
		hd = N
		he = d
		hf = em
		hg = h
		hh = O
		hi = e
		hj = j
		hk = F
		hl = en
		hm = T
		hn = af
		ho = k
		goto l
	}
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if nj != 45 {
		g6 = aJ
		g7 = H
		g8 = i
		g9 = f
		ha = cz
		hb = c
		hc = g
		hd = N
		he = d
		hf = em
		hg = h
		hh = O
		hi = e
		hj = j
		hk = F
		hl = en
		hm = T
		hn = af
		ho = k
		goto l
	}
	cA = aJ + 1
	aK = c + 172
	K = em
	an = en
	goto ax
dF:
	bZ = -1
	h4 = aJ
	h5 = H
	h6 = i
	h7 = f
	h8 = cz
	d7 = c
	h9 = g
	ia = N
	ib = d
	ic = ak
	id = h
	ie = bZ
	ig = e
	ih = j
	ii = bZ
	ij = bZ
	ik = bZ
	il = bZ
	d8 = k
	goto m
ay:
	m.StepsLeft = b - 1
	nl = Fn6662(m, cA, d, aK, 16826563)
	a = m.M
	b = m.StepsLeft
	nm = m.G1
	if nm == 1 {
		l = cA
		n = H
		o = i
		p = f
		q = aK
		r = c
		s = N
		t = d
		u = K
		v = h
		w = O
		x = e
		y = j
		z = F
		A = an
		B = T
		C = af
		D = k
		E = 4
		goto a
	}
	G = nl
	goto az
aA:
	no = base.B2i32(16 <= uint32(G))
	if 16 <= uint32(G) {
		jn = no
		e8 = H
		e9 = i
		fa = aK
		fb = N
		fc = d
		fd = K
		fe = h
		ff = O
		fg = j
		fh = F
		fi = an
		fj = T
		fk = G
		fl = k
		goto bx
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if d-b0 <= 0 {
		dq = b0
		dr = H
		ds = i
		dt = f
		du = aK
		dv = c
		dw = g
		dx = N
		dy = d
		dz = K
		dA = h
		g2 = O
		dB = e
		dC = j
		g3 = F
		dD = an
		g4 = T
		dE = G
		dF = k
		goto k
	}
	np = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	if np != 45 {
		dq = b0
		dr = H
		ds = i
		dt = f
		du = aK
		dv = c
		dw = g
		dx = N
		dy = d
		dz = K
		dA = h
		g2 = O
		dB = e
		dC = j
		g3 = F
		dD = an
		g4 = T
		dE = G
		dF = k
		goto k
	}
	cB = b0 + 1
	b1 = c + 172
	goto aB
aC:
	m.StepsLeft = b - 1
	nr = Fn6662(m, cB, d, b1, 16781005)
	a = m.M
	b = m.StepsLeft
	ns = m.G1
	if ns == 1 {
		l = cB
		n = H
		o = i
		p = f
		q = b1
		r = c
		s = N
		t = d
		u = K
		v = h
		w = O
		x = e
		y = j
		z = F
		A = an
		B = T
		C = G
		D = k
		E = 5
		goto a
	}
	J = nr
	goto aD
aE:
	nu = base.B2i32(32 <= uint32(J))
	if 32 <= uint32(J) {
		jo = nu
		fm = H
		fn = i
		fo = b1
		fp = N
		fq = d
		fr = K
		fs = h
		ft = O
		fu = j
		fv = F
		fw = an
		fx = J
		fy = G
		fz = k
		goto bD
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+172))
	bc = d - aL
	nv = base.B2i32(bc <= 0)
	if bc <= 0 {
		by = aL
		bz = H
		bA = i
		bB = f
		bC = bc
		bD = c
		bE = g
		bF = nv
		bG = d
		bH = K
		bI = h
		cc = O
		bJ = e
		bK = j
		cd = F
		bL = an
		bM = J
		bN = G
		bO = k
		goto d
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	i3 = base.B2i32(aM == 84)
	if i3 == 0 {
		goto dG
	}
	i5 = i3
dH:
	if bc == 1 {
		by = aL
		bz = H
		bA = i
		bB = f
		bC = bc
		bD = c
		bE = g
		bF = i5
		bG = d
		bH = K
		bI = h
		cc = aM
		bJ = e
		bK = j
		cd = F
		bL = an
		bM = J
		bN = G
		bO = k
		goto d
	}
	eo = aL + 1
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(eo))))
	i7 = base.B2i32(uint32((i6-58)&255) < 246)
	if uint32((i6-58)&255) < 246 {
		by = aL
		bz = H
		bA = i
		bB = f
		bC = i7
		bD = c
		bE = g
		bF = eo
		bG = d
		bH = K
		bI = h
		cc = aM
		bJ = e
		bK = j
		cd = F
		bL = an
		bM = J
		bN = G
		bO = k
		goto d
	}
	cC = c + 172
	cD = i7
	Q = eo
	b2 = aM
	goto aF
dG:
	i4 = base.B2i32(aM != 32)
	if aM != 32 {
		by = aL
		bz = H
		bA = i
		bB = f
		bC = bc
		bD = c
		bE = g
		bF = i4
		bG = d
		bH = K
		bI = h
		cc = aM
		bJ = e
		bK = j
		cd = F
		bL = an
		bM = J
		bN = G
		bO = k
		goto d
	}
	i5 = i4
	goto dH
aG:
	m.StepsLeft = b - 1
	nx = Fn6662(m, Q, d, cC, 16810770)
	a = m.M
	b = m.StepsLeft
	ny = m.G1
	if ny == 1 {
		l = cC
		n = H
		o = i
		p = f
		q = cD
		r = c
		s = Q
		t = d
		u = K
		v = h
		w = b2
		x = e
		y = j
		z = F
		A = an
		B = J
		C = G
		D = k
		E = 6
		goto a
	}
	U = nx
	goto aH
aI:
	nA = base.B2i32(32 <= uint32(U))
	if 32 <= uint32(U) {
		jp = nA
		fA = H
		fB = i
		fC = f
		fD = cD
		fE = c
		fF = g
		fG = Q
		fH = d
		fI = K
		fJ = h
		fK = b2
		fL = e
		fM = j
		fN = F
		fO = U
		fP = J
		fQ = G
		fR = k
		goto bJ
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(c)+172))
	bd = i8
	cE = base.B2i32(d-i8 <= 0)
	goto aJ
aK:
	if cE == 0 {
		goto dI
	}
	i9 = cE
	ja = b2
dJ:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bd - Q + 1
	nD = *(*int32)(unsafe.Add(a, _consts[29]))
	cF = nD
	cG = c + 48
	eq = i9
	er = ja
	goto aL
dI:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	ep = base.B2i32(aN == 58)
	if aN == 58 {
		es = bd
		b3 = H
		jb = aN
		et = ep
		goto aP
	}
	nC = base.B2i32(aN == 46)
	if aN == 46 {
		fS = bd
		jq = nC
		fT = i
		fU = f
		fV = aN
		bv = c
		fW = g
		b9 = Q
		fX = d
		fY = K
		fZ = h
		f0 = ep
		f1 = e
		f2 = j
		f3 = F
		f4 = U
		f5 = J
		f6 = G
		f7 = k
		goto bP
	}
	i9 = aN
	ja = ep
	goto dJ
aM:
	m.StepsLeft = b - 1
	Fn2345(m, cF, 16805149, cG)
	a = m.M
	b = m.StepsLeft
	nF = m.G1
	if nF == 1 {
		l = cF
		n = cG
		o = i
		p = f
		q = eq
		r = c
		s = Q
		t = d
		u = K
		v = h
		w = er
		x = e
		y = j
		z = F
		A = U
		B = J
		C = G
		D = k
		E = 7
		goto a
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	cH = es + 1
	b4 = c + 172
	goto aR
aS:
	m.StepsLeft = b - 1
	nJ = Fn6662(m, cH, d, b4, 16831232)
	a = m.M
	b = m.StepsLeft
	nK = m.G1
	if nK == 1 {
		l = cH
		n = b3
		o = i
		p = f
		q = b4
		r = c
		s = Q
		t = d
		u = K
		v = h
		w = et
		x = e
		y = j
		z = F
		A = U
		B = J
		C = G
		D = k
		E = 8
		goto a
	}
	ag = nJ
	goto aT
aU:
	nM = base.B2i32(64 <= uint32(ag))
	if 64 <= uint32(ag) {
		jr = nM
		f8 = b3
		f9 = i
		ga = f
		gb = b4
		gc = c
		gd = g
		ge = Q
		gf = d
		gg = K
		gh = h
		gi = ag
		gj = e
		gk = j
		gl = F
		gm = U
		gn = J
		gp = G
		gq = k
		goto bV
	}
	jc = *(*int32)(unsafe.Add(a, uint32(c)+172))
	be = jc
	cI = base.B2i32(d-jc <= 0)
	goto aV
aW:
	if cI == 0 {
		goto dK
	}
	jd = cI
	je = F
dL:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = be - Q + 1
	nP = *(*int32)(unsafe.Add(a, _consts[29]))
	cJ = nP
	cK = c + 80
	ev = jd
	ew = je
	goto aX
dK:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	eu = base.B2i32(aO == 58)
	if aO == 58 {
		ex = be
		aq = b3
		jf = aO
		ey = eu
		goto a1
	}
	nO = base.B2i32(aO == 46)
	if aO == 46 {
		gr = be
		js = nO
		gs = i
		gt = f
		gu = aO
		bw = c
		gv = g
		ca = Q
		gw = d
		gx = K
		gy = h
		gz = ag
		gA = e
		gB = j
		gC = eu
		gD = U
		gE = J
		gF = G
		gG = k
		goto b1
	}
	jd = aO
	je = eu
	goto dL
aY:
	m.StepsLeft = b - 1
	Fn2345(m, cJ, 16805172, cK)
	a = m.M
	b = m.StepsLeft
	nR = m.G1
	if nR == 1 {
		l = cJ
		n = cK
		o = i
		p = f
		q = ev
		r = c
		s = Q
		t = d
		u = K
		v = h
		w = ag
		x = e
		y = j
		z = ew
		A = U
		B = J
		C = G
		D = k
		E = 9
		goto a
	}
	goto aZ
a0:
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	cL = ex + 1
	aP = c + 172
	goto a3
a4:
	m.StepsLeft = b - 1
	nV = Fn6662(m, cL, d, aP, 16886035)
	a = m.M
	b = m.StepsLeft
	nW = m.G1
	if nW == 1 {
		l = cL
		n = aq
		o = i
		p = f
		q = aP
		r = c
		s = Q
		t = d
		u = K
		v = h
		w = ag
		x = e
		y = j
		z = ey
		A = U
		B = J
		C = G
		D = k
		E = 10
		goto a
	}
	ao = nV
	goto a5
a6:
	nY = base.B2i32(64 <= uint32(ao))
	if 64 <= uint32(ao) {
		jt = nY
		gH = aq
		gI = i
		gJ = f
		gK = aP
		gL = c
		gM = g
		gN = Q
		gO = d
		gP = K
		gQ = h
		gR = ag
		gS = e
		gT = j
		gU = ao
		gV = U
		gW = J
		gX = G
		gY = k
		goto b7
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if d-b5 <= 0 {
		ar = b5
		ah = aq
		a5 = i
		aw = f
		aE = aP
		L = c
		X = g
		a6 = Q
		I = d
		P = K
		a7 = h
		Y = ag
		V = e
		W = j
		Z = ao
		R = U
		aa = J
		ab = G
		S = k
		goto b
	}
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	if nZ != 46 {
		ar = b5
		ah = aq
		a5 = i
		aw = f
		aE = aP
		L = c
		X = g
		a6 = Q
		I = d
		P = K
		a7 = h
		Y = ag
		V = e
		W = j
		Z = ao
		R = U
		aa = J
		ab = G
		S = k
		goto b
	}
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = ez
	aQ = b5 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = aQ
	n0 = base.B2i32(h == ez)
	if h == ez {
		cb = n0
		bx = aq
		aT = i
		aU = f
		aB = aQ
		at = c
		aV = g
		ax = Q
		aC = d
		aW = K
		aX = h
		aY = ag
		aD = e
		aZ = j
		a0 = ao
		a1 = U
		a2 = J
		a3 = G
		a4 = k
		goto e
	}
	b6 = d - aQ
	n1 = base.B2i32(b6 <= 0)
	if b6 <= 0 {
		cb = n1
		bx = aq
		aT = i
		aU = f
		aB = aQ
		at = c
		aV = g
		ax = Q
		aC = d
		aW = b6
		aX = h
		aY = ag
		aD = e
		aZ = j
		a0 = ao
		a1 = U
		a2 = J
		a3 = G
		a4 = k
		goto e
	}
	aR = 0
dM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n2 = int32(*(*uint8)(unsafe.Add(a, uint32(aR+aQ))))
	if uint32((n2-58)&255) < 246 {
		goto dN
	}
	bf = aR + 1
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = bf
	if uint32(h) <= uint32(bf) {
		eA = bf
		goto r
	}
	if bf < b6 {
		aR = bf
		goto dM
	}
	eA = bf
r:
	cM = eA
	cN = aQ
	cO = c + 172
	cP = 2
	bg = c + 168
	goto a7
dN:
	n3 = base.B2i32(aR == 0)
	if aR == 0 {
		cb = aR
		bx = aq
		aT = i
		aU = f
		aB = aQ
		at = c
		aV = g
		ax = Q
		aC = d
		aW = b6
		aX = n3
		aY = ag
		aD = e
		aZ = j
		a0 = ao
		a1 = U
		a2 = J
		a3 = G
		a4 = k
		goto e
	}
	eA = aR
	goto r
a8:
	m.StepsLeft = b - 1
	n5 = Fn1633(m, cN, cM, cO, bg, 10, 0)
	a = m.M
	b = m.StepsLeft
	n6 = m.G1
	if n6 == 1 {
		l = cM
		n = aq
		o = i
		p = f
		q = cN
		r = c
		s = cO
		t = d
		u = cP
		v = bg
		w = ag
		x = e
		y = j
		z = ao
		A = U
		B = J
		C = G
		D = k
		E = 11
		goto a
	}
	aS = n5
	goto a9
ba:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+172))
	n8 = base.B2i32(aS == 2)
	if aS == 2 {
		ar = bh
		ah = aq
		a5 = i
		aw = f
		aE = aS
		L = c
		X = g
		a6 = n8
		I = d
		P = cP
		a7 = bg
		Y = ag
		V = e
		W = j
		Z = ao
		R = U
		aa = J
		ab = G
		S = k
		goto b
	}
	n9 = base.B2i32(uint32(d) <= uint32(bh))
	if uint32(d) <= uint32(bh) {
		eD = bh
		eE = i
		eF = n9
		goto s
	}
	jg = i + j
	cQ = bh
	eB = jg - bh
dO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jh = int32(*(*int8)(unsafe.Add(a, uint32(cQ))))
	ji = base.B2i32(uint32(jh-58) < 4294967286)
	if uint32(jh-58) < 4294967286 {
		eD = cQ
		eE = eB
		eF = ji
		goto s
	}
	jj = 1
	jk = cQ + jj
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = jk
	eC = eB - jj
	if eC != 0 {
		cQ = jk
		eB = eC
		goto dO
	}
	eD = jg
	eE = eC
	eF = ji
s:
	ar = eD
	ah = aq
	a5 = eE
	aw = f
	aE = aS
	L = c
	X = g
	a6 = eF
	I = d
	P = aS
	a7 = bg
	Y = ag
	V = e
	W = j
	Z = ao
	R = U
	aa = J
	ab = G
	S = k
	goto b
bb:
	ob = *(*int32)(unsafe.Add(a, _consts[29]))
	c5 = ob
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn2345(m, c5, 16847057, 0)
	a = m.M
	b = m.StepsLeft
	od = m.G1
	if od == 1 {
		l = c5
		n = cR
		o = cS
		p = f
		q = cT
		r = c
		s = cU
		t = cV
		u = cW
		v = cX
		w = cY
		x = e
		y = cZ
		z = c0
		A = c1
		B = c2
		C = c3
		D = c4
		E = 12
		goto a
	}
	goto be
bf:
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = e
	og = *(*int32)(unsafe.Add(a, _consts[29]))
	c6 = og
	c7 = c + 128
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn2345(m, c6, 16957411, c7)
	a = m.M
	b = m.StepsLeft
	oi = m.G1
	if oi == 1 {
		l = c6
		n = c7
		o = bi
		p = f
		q = bj
		r = c
		s = bk
		t = bl
		u = bm
		v = bn
		w = bo
		x = e
		y = bp
		z = bq
		A = br
		B = bs
		C = bt
		D = bu
		E = 13
		goto a
	}
	goto bj
bk:
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	ol = *(*int32)(unsafe.Add(a, _consts[29]))
	c8 = ol
	goto bn
bo:
	m.StepsLeft = b - 1
	Fn2345(m, c8, 16957411, c)
	a = m.M
	b = m.StepsLeft
	on = m.G1
	if on == 1 {
		l = c8
		n = eH
		o = eI
		p = f
		q = eJ
		r = c
		s = eK
		t = eL
		u = eM
		v = eN
		w = eO
		x = e
		y = eP
		z = eQ
		A = eR
		B = eS
		C = eT
		D = eU
		E = 14
		goto a
	}
	goto bp
bq:
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c9
	oq = *(*int32)(unsafe.Add(a, uint32(c)+172))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = oq - c9
	or = *(*int32)(unsafe.Add(a, _consts[29]))
	da = or
	db = c + 16
	goto bt
bu:
	m.StepsLeft = b - 1
	Fn2345(m, da, 16805230, db)
	a = m.M
	b = m.StepsLeft
	ot = m.G1
	if ot == 1 {
		l = da
		n = db
		o = eV
		p = f
		q = eW
		r = c
		s = eX
		t = eY
		u = eZ
		v = e0
		w = e1
		x = e
		y = e2
		z = e3
		A = e4
		B = e5
		C = e6
		D = e7
		E = 15
		goto a
	}
	goto bv
bw:
	base.Wasm_trap_unreachable()
	for {
	}
by:
	ow = *(*int32)(unsafe.Add(a, _consts[29]))
	dc = ow
	goto bz
bA:
	m.StepsLeft = b - 1
	Fn2345(m, dc, 16865480, 0)
	a = m.M
	b = m.StepsLeft
	oy = m.G1
	if oy == 1 {
		l = dc
		n = e8
		o = e9
		p = f
		q = fa
		r = c
		s = fb
		t = fc
		u = fd
		v = fe
		w = ff
		x = e
		y = fg
		z = fh
		A = fi
		B = fj
		C = fk
		D = fl
		E = 16
		goto a
	}
	goto bB
bC:
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	oB = *(*int32)(unsafe.Add(a, _consts[29]))
	dd = oB
	goto bF
bG:
	m.StepsLeft = b - 1
	Fn2345(m, dd, 16865273, 0)
	a = m.M
	b = m.StepsLeft
	oD = m.G1
	if oD == 1 {
		l = dd
		n = fm
		o = fn
		p = f
		q = fo
		r = c
		s = fp
		t = fq
		u = fr
		v = fs
		w = ft
		x = e
		y = fu
		z = fv
		A = fw
		B = fx
		C = fy
		D = fz
		E = 17
		goto a
	}
	goto bH
bI:
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	oG = *(*int32)(unsafe.Add(a, _consts[29]))
	de = oG
	goto bL
bM:
	m.StepsLeft = b - 1
	Fn2345(m, de, 16865462, 0)
	a = m.M
	b = m.StepsLeft
	oI = m.G1
	if oI == 1 {
		l = de
		n = fA
		o = fB
		p = fC
		q = fD
		r = fE
		s = fG
		t = fH
		u = fI
		v = fJ
		w = fK
		x = fL
		y = fM
		z = fN
		A = fO
		B = fP
		C = fQ
		D = fR
		E = 18
		goto a
	}
	goto bN
bO:
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	*(*int32)(unsafe.Add(a, uint32(bv)+68)) = b9
	*(*int32)(unsafe.Add(a, uint32(bv)+64)) = fS - b9 + 1
	oL = *(*int32)(unsafe.Add(a, _consts[29]))
	df = oL
	dg = bv - -64
	goto bR
bS:
	m.StepsLeft = b - 1
	Fn2345(m, df, 16805303, dg)
	a = m.M
	b = m.StepsLeft
	oN = m.G1
	if oN == 1 {
		l = df
		n = dg
		o = fT
		p = fU
		q = fV
		r = bv
		s = b9
		t = fX
		u = fY
		v = fZ
		w = f0
		x = f1
		y = f2
		z = f3
		A = f4
		B = f5
		C = f6
		D = f7
		E = 19
		goto a
	}
	goto bT
bU:
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	oQ = *(*int32)(unsafe.Add(a, _consts[29]))
	dh = oQ
	goto bX
bY:
	m.StepsLeft = b - 1
	Fn2345(m, dh, 16865497, 0)
	a = m.M
	b = m.StepsLeft
	oS = m.G1
	if oS == 1 {
		l = dh
		n = f8
		o = f9
		p = ga
		q = gb
		r = gc
		s = ge
		t = gf
		u = gg
		v = gh
		w = gi
		x = gj
		y = gk
		z = gl
		A = gm
		B = gn
		C = gp
		D = gq
		E = 20
		goto a
	}
	goto bZ
b0:
	base.Wasm_trap_unreachable()
	for {
	}
b2:
	*(*int32)(unsafe.Add(a, uint32(bw)+100)) = ca
	*(*int32)(unsafe.Add(a, uint32(bw)+96)) = gr - ca + 1
	oV = *(*int32)(unsafe.Add(a, _consts[29]))
	di = oV
	dj = bw + 96
	goto b3
b4:
	m.StepsLeft = b - 1
	Fn2345(m, di, 16805340, dj)
	a = m.M
	b = m.StepsLeft
	oX = m.G1
	if oX == 1 {
		l = di
		n = dj
		o = gs
		p = gt
		q = gu
		r = bw
		s = ca
		t = gw
		u = gx
		v = gy
		w = gz
		x = gA
		y = gB
		z = gC
		A = gD
		B = gE
		C = gF
		D = gG
		E = 21
		goto a
	}
	goto b5
b6:
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	o0 = *(*int32)(unsafe.Add(a, _consts[29]))
	dk = o0
	goto b9
ca:
	m.StepsLeft = b - 1
	Fn2345(m, dk, 16865560, 0)
	a = m.M
	b = m.StepsLeft
	o2 = m.G1
	if o2 == 1 {
		l = dk
		n = gH
		o = gI
		p = gJ
		q = gK
		r = gL
		s = gN
		t = gO
		u = gP
		v = gQ
		w = gR
		x = gS
		y = gT
		z = gU
		A = gV
		B = gW
		C = gX
		D = gY
		E = 22
		goto a
	}
	goto cb
cc:
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	ju = 0
	o5 = m.G1
	if o5 == 2 {
		goto dP
	}
	dl = aD
	jw = ju
dQ:
	pc = m.G1
	if pc != 0 {
		goto dR
	}
	gZ = 0
dS:
	pd = m.G1
	pe = m.G1
	if pe == 2 {
		goto dT
	}
	jx = ju
dU:
	if base.B2i32(pd == 0)|base.B2i32(jx == 0) != 0 {
		goto dV
	}
	g0 = dl
dW:
	pn = m.G1
	if pn == 0 {
		goto dX
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	pz = m.G1
	if pz == 1 {
		l = cb
		n = bx
		o = aT
		p = aU
		q = aB
		r = at
		s = ax
		t = aC
		u = aW
		v = aX
		w = aY
		x = aD
		y = aZ
		z = a0
		A = a1
		B = a2
		C = a3
		D = a4
		E = 23
		goto a
	}
	dm = jA
	goto ce
dY:
	pq = m.G2
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	*(*int32)(unsafe.Add(a, uint32(pr))) = 0
	ps = m.G2
	pt = m.G2
	pu = *(*int32)(unsafe.Add(a, uint32(pt)))
	*(*int32)(unsafe.Add(a, uint32(ps))) = pu + 4
	pv = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(pv)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = dl
	*(*int32)(unsafe.Add(a, uint32(jz)+4)) = gZ
	pw = m.G2
	px = m.G2
	py = *(*int32)(unsafe.Add(a, uint32(px)))
	*(*int32)(unsafe.Add(a, uint32(pw))) = py + 8
	jA = 0
	goto t
dP:
	o6 = m.G2
	o7 = m.G2
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)))
	*(*int32)(unsafe.Add(a, uint32(o6))) = o8 - 8
	o9 = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(o9)))
	pa = *(*int32)(unsafe.Add(a, uint32(jv)))
	pb = *(*int32)(unsafe.Add(a, uint32(jv)+4))
	dl = pa
	jw = pb
	goto dQ
dR:
	gZ = jw
	goto dS
dT:
	pf = m.G2
	pg = m.G2
	ph = *(*int32)(unsafe.Add(a, uint32(pg)))
	*(*int32)(unsafe.Add(a, uint32(pf))) = ph - 4
	pi = m.G2
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	pk = *(*int32)(unsafe.Add(a, uint32(pj)))
	jx = pk
	goto dU
dV:
	m.StepsLeft = b - 1
	pl = Fn1919(m, dl)
	a = m.M
	b = m.StepsLeft
	pm = m.G1
	if pm == 1 {
		goto dY
	}
	g0 = pl
	goto dW
dX:
	if g0 < 0 {
		g1 = gZ
		goto u
	}
	jy = g0 & 16777215
	po = *(*int32)(unsafe.Add(a, _consts[54]))
	if po <= jy {
		g1 = 0
		goto u
	}
	pp = *(*int32)(unsafe.Add(a, uint32(jy<<4)+uint32(_consts[55])))
	g1 = pp
u:
	jA = g1
	goto t
cf:
	m.StepsLeft = b - 1
	pB = Fn1960(m, aB, aC, dm)
	a = m.M
	b = m.StepsLeft
	pC = m.G1
	if pC == 1 {
		l = dm
		n = bx
		o = aT
		p = aU
		q = aB
		r = at
		s = ax
		t = aC
		u = aW
		v = aX
		w = aY
		x = aD
		y = aZ
		z = a0
		A = a1
		B = a2
		C = a3
		D = a4
		E = 24
		goto a
	}
	dn = pB
	goto cg
ch:
	*(*int32)(unsafe.Add(a, uint32(at)+116)) = ax
	pE = *(*int32)(unsafe.Add(a, uint32(at)+172))
	jB = 0
	if jB < dn {
		goto dZ
	}
	jC = jB
d0:
	*(*int32)(unsafe.Add(a, uint32(at)+112)) = pE + (jC - ax)
	pF = *(*int32)(unsafe.Add(a, _consts[29]))
	do = pF
	dp = at + 112
	goto ci
dZ:
	jC = dn
	goto d0
cj:
	m.StepsLeft = b - 1
	Fn2345(m, do, 16805195, dp)
	a = m.M
	b = m.StepsLeft
	pH = m.G1
	if pH == 1 {
		l = do
		n = dp
		o = aT
		p = aU
		q = aB
		r = at
		s = ax
		t = aC
		u = aW
		v = aX
		w = aY
		x = aD
		y = aZ
		z = a0
		A = a1
		B = a2
		C = a3
		D = a4
		E = 25
		goto a
	}
	goto ck
cl:
	base.Wasm_trap_unreachable()
	for {
	}
cm:
	jD = -1
	ar = by
	ah = bz
	a5 = bA
	aw = bB
	aE = bC
	L = bD
	X = bE
	a6 = bF
	I = bG
	P = bH
	a7 = bI
	Y = jD
	V = bJ
	W = bK
	Z = jD
	R = bL
	aa = bM
	ab = bN
	S = bO
	goto b
cn:
	g5 = -1
	ar = dq
	ah = dr
	a5 = ds
	aw = dt
	aE = du
	L = dv
	X = dw
	a6 = dx
	I = dy
	P = dz
	a7 = dA
	Y = g5
	V = dB
	W = dC
	Z = g5
	R = dD
	aa = g5
	ab = dE
	S = dF
	goto b
co:
	dG = -1
	jE = dG
	jF = dG
	jG = dG
	jH = dG
	goto cp
cq:
	if uint32(I) <= uint32(ar) {
		aF = ar
		hq = aE
		hr = ar
		goto v
	}
	ce = ar
	jI = I - ar
d1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dH = int32(*(*int8)(unsafe.Add(a, uint32(ce))))
	if dH == 32 {
		goto w
	}
	if 4294967291 <= uint32(dH-14) {
		goto w
	}
	aF = ce
	hq = dH
	hr = ce
v:
	if uint32(I) <= uint32(aF) {
		goto d2
	}
	jL = I - aF
	a8 = aF
	jM = jL
d3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = int32(*(*int8)(unsafe.Add(a, uint32(a8))))
	if cf == 32 {
		goto d4
	}
	if 4294967290 < uint32(cf-14) {
		goto d5
	}
	jN = 1
	hs = a8 + jN
	*(*int32)(unsafe.Add(a, uint32(L)+172)) = hs
	jO = jM - jN
	if jO != 0 {
		a8 = hs
		jM = jO
		goto d3
	}
	cg = hs
	dI = cf
	dJ = jL + aF
f:
	dK = cg
	dL = base.B2i32(uint32(I) <= uint32(cg))
	ht = dI
	ai = dJ
	ad = hr
	goto cr
d6:
	aF = hp
	hq = dH
	hr = I
	goto v
w:
	jJ = 1
	hp = ce + jJ
	*(*int32)(unsafe.Add(a, uint32(L)+172)) = hp
	jK = jI - jJ
	if jK != 0 {
		ce = hp
		jI = jK
		goto d1
	}
	goto d6
d2:
	cg = aF
	dI = hq
	dJ = aF
	goto f
d4:
	cg = a8
	dI = cf
	dJ = a8
	goto f
d5:
	cg = a8
	dI = cf
	dJ = a8
	goto f
cs:
	if dL == 0 {
		goto d7
	}
	jR = dL
	jS = ht
d8:
	dO = base.B2i32(uint32(ai) <= uint32(ad))
	hw = jR
	au = jS
	goto ct
d7:
	dM = dK
	hu = I - dK
d9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dN = int32(*(*int8)(unsafe.Add(a, uint32(dM))))
	if base.B2i32(dN != 32)&base.B2i32(uint32(dN-14) < 4294967291) != 0 {
		hM = dM
		bP = hu
		bQ = aw
		bR = dN
		goto cT
	}
	jP = 1
	jQ = dM + jP
	*(*int32)(unsafe.Add(a, uint32(L)+172)) = jQ
	hv = hu - jP
	if hv != 0 {
		dM = jQ
		hu = hv
		goto d9
	}
	jR = hv
	jS = dN
	goto d8
cu:
	if dO != 0 {
		jY = dO
		hC = hw
		hD = aw
		goto cz
	}
	ch = ad - W
	ci = ai - ad
	goto cv
cw:
	pQ = m.G1
	if pQ == 2 {
		goto ea
	}
	dP = V
	hy = ch
	dQ = ci
eb:
	pY = m.G1
	if pY == 2 {
		goto ec
	}
	hz = 0
ed:
	p5 = m.G1
	jT = 0
	if base.B2i32(p5 == jT)|base.B2i32(hz == jT) != 0 {
		goto ee
	}
	dR = dQ
ef:
	p8 = m.G1
	if base.B2i32(p8 == 0)|base.B2i32(hz == 1) != 0 {
		goto eg
	}
eh:
	qa = m.G1
	if qa == 0 {
		goto ei
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	qk = m.G1
	if qk == 1 {
		l = ch
		n = ah
		o = ci
		p = aw
		q = au
		r = L
		s = ai
		t = I
		u = P
		v = ad
		w = Y
		x = V
		y = W
		z = Z
		A = R
		B = aa
		C = ab
		D = S
		E = 26
		goto a
	}
	hB = jX
	goto cx
ea:
	pR = m.G2
	pS = m.G2
	pT = *(*int32)(unsafe.Add(a, uint32(pS)))
	*(*int32)(unsafe.Add(a, uint32(pR))) = pT - 12
	pU = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(pU)))
	pV = *(*int32)(unsafe.Add(a, uint32(hx)))
	pW = *(*int32)(unsafe.Add(a, uint32(hx)+4))
	pX = *(*int32)(unsafe.Add(a, uint32(hx)+8))
	dP = pV
	hy = pW
	dQ = pX
	goto eb
y:
	qb = m.G2
	qc = *(*int32)(unsafe.Add(a, uint32(qb)))
	*(*int32)(unsafe.Add(a, uint32(qc))) = jW
	qd = m.G2
	qe = m.G2
	qf = *(*int32)(unsafe.Add(a, uint32(qe)))
	*(*int32)(unsafe.Add(a, uint32(qd))) = qf + 4
	qg = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(qg)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = dP
	*(*int32)(unsafe.Add(a, uint32(hA)+4)) = hy
	*(*int32)(unsafe.Add(a, uint32(hA)+8)) = jV
	qh = m.G2
	qi = m.G2
	qj = *(*int32)(unsafe.Add(a, uint32(qi)))
	*(*int32)(unsafe.Add(a, uint32(qh))) = qj + 12
	jX = 0
	goto x
ec:
	pZ = m.G2
	p0 = m.G2
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)))
	*(*int32)(unsafe.Add(a, uint32(pZ))) = p1 - 4
	p2 = m.G2
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)))
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)))
	hz = p4
	goto ed
ee:
	m.StepsLeft = b - 1
	p6 = Fn5976(m, dP, hy, dQ)
	a = m.M
	b = m.StepsLeft
	p7 = m.G1
	if p7 == 1 {
		jV = dQ
		jW = 0
		goto y
	}
	dR = p6
	goto ef
eg:
	m.StepsLeft = b - 1
	Fn5962(m, dR, dP)
	a = m.M
	b = m.StepsLeft
	jU = 1
	p9 = m.G1
	if p9 == jU {
		jV = dR
		jW = jU
		goto y
	}
	goto eh
ei:
	jX = dR
	goto x
cA:
	jZ = base.B2i32(R == -1)
	if R == -1 {
		kI = jZ
		hZ = ah
		h0 = hC
		h1 = hD
		h2 = au
		h3 = L
		goto c7
	}
	j0 = jZ
	goto cB
cC:
	qo = base.B2i32(P == 2)
	if P == 2 {
		h4 = qo
		h5 = ah
		h6 = hE
		h7 = ay
		h8 = au
		d7 = L
		h9 = X
		ia = ai
		ib = I
		ic = P
		id = ad
		ie = Y
		ig = V
		ih = W
		ii = Z
		ij = R
		ik = aa
		il = ab
		d8 = S
		goto m
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(L)+168))
	dS = j2
	az = base.B2i32(8 < uint32(j2))
	goto cD
cE:
	if az != 0 {
		cj = dS
		goto cL
	}
	dT = 9 - dS
	goto cF
cG:
	qr = m.G1
	if qr == 2 {
		goto ej
	}
	dU = 10
	hF = dT
ek:
	qy = m.G1
	qz = m.G1
	if qz == 2 {
		goto el
	}
	j4 = 0
em:
	if base.B2i32(qy == 0)|base.B2i32(j4 == 0) != 0 {
		goto en
	}
	j5 = dU
eo:
	qI = m.G1
	if qI == 0 {
		goto ep
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	qS = m.G1
	if qS == 1 {
		l = dT
		n = ah
		o = az
		p = ay
		q = au
		r = L
		s = ai
		t = I
		u = P
		v = ad
		w = Y
		x = V
		y = W
		z = Z
		A = R
		B = aa
		C = ab
		D = S
		E = 27
		goto a
	}
	dV = j7
	goto cH
ej:
	qs = m.G2
	qt = m.G2
	qu = *(*int32)(unsafe.Add(a, uint32(qt)))
	*(*int32)(unsafe.Add(a, uint32(qs))) = qu - 8
	qv = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(qv)))
	qw = *(*int32)(unsafe.Add(a, uint32(j3)))
	qx = *(*int32)(unsafe.Add(a, uint32(j3)+4))
	dU = qw
	hF = qx
	goto ek
eq:
	qJ = m.G2
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)))
	*(*int32)(unsafe.Add(a, uint32(qK))) = 0
	qL = m.G2
	qM = m.G2
	qN = *(*int32)(unsafe.Add(a, uint32(qM)))
	*(*int32)(unsafe.Add(a, uint32(qL))) = qN + 4
	qO = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(qO)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = dU
	*(*int32)(unsafe.Add(a, uint32(j6)+4)) = hF
	qP = m.G2
	qQ = m.G2
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	*(*int32)(unsafe.Add(a, uint32(qP))) = qR + 8
	j7 = 0
	goto z
el:
	qA = m.G2
	qB = m.G2
	qC = *(*int32)(unsafe.Add(a, uint32(qB)))
	*(*int32)(unsafe.Add(a, uint32(qA))) = qC - 4
	qD = m.G2
	qE = *(*int32)(unsafe.Add(a, uint32(qD)))
	qF = *(*int32)(unsafe.Add(a, uint32(qE)))
	j4 = qF
	goto em
en:
	m.StepsLeft = b - 1
	qG = Fn4262(m, dU, hF)
	a = m.M
	b = m.StepsLeft
	qH = m.G1
	if qH == 1 {
		goto eq
	}
	j5 = qG
	goto eo
ep:
	j7 = j5
	goto z
cI:
	m.StepsLeft = b - 1
	qU = Fn4266(m, P, dV)
	a = m.M
	b = m.StepsLeft
	qV = m.G1
	if qV == 1 {
		l = dV
		n = ah
		o = az
		p = ay
		q = au
		r = L
		s = ai
		t = I
		u = P
		v = ad
		w = Y
		x = V
		y = W
		z = Z
		A = R
		B = aa
		C = ab
		D = S
		E = 28
		goto a
	}
	hG = qU
	goto cJ
cM:
	if cj != 9 {
		dW = cj - 9
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(L)+144)) = S
	im = cj
	d9 = ah
	in = az
	ea = ay
	io = au
	aj = L
	ip = X
	iq = ai
	ir = I
	eb = P
	is = ad
	cn = Y
	it = V
	iu = W
	co = Z
	cp = R
	cq = aa
	cr = ab
	iv = S
	goto n
cO:
	qZ = m.G1
	if qZ == 2 {
		goto er
	}
	dX = 10
	hH = dW
es:
	q6 = m.G1
	q7 = m.G1
	if q7 == 2 {
		goto et
	}
	j9 = 0
eu:
	if base.B2i32(q6 == 0)|base.B2i32(j9 == 0) != 0 {
		goto ev
	}
	ka = dX
ew:
	rg = m.G1
	if rg == 0 {
		goto ex
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	rq = m.G1
	if rq == 1 {
		l = dW
		n = ah
		o = az
		p = ay
		q = au
		r = L
		s = ai
		t = I
		u = P
		v = ad
		w = Y
		x = V
		y = W
		z = Z
		A = R
		B = aa
		C = ab
		D = S
		E = 29
		goto a
	}
	dY = kc
	goto cP
er:
	q0 = m.G2
	q1 = m.G2
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)))
	*(*int32)(unsafe.Add(a, uint32(q0))) = q2 - 8
	q3 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(q3)))
	q4 = *(*int32)(unsafe.Add(a, uint32(j8)))
	q5 = *(*int32)(unsafe.Add(a, uint32(j8)+4))
	dX = q4
	hH = q5
	goto es
ey:
	rh = m.G2
	ri = *(*int32)(unsafe.Add(a, uint32(rh)))
	*(*int32)(unsafe.Add(a, uint32(ri))) = 0
	rj = m.G2
	rk = m.G2
	rl = *(*int32)(unsafe.Add(a, uint32(rk)))
	*(*int32)(unsafe.Add(a, uint32(rj))) = rl + 4
	rm = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(rm)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = dX
	*(*int32)(unsafe.Add(a, uint32(kb)+4)) = hH
	rn = m.G2
	ro = m.G2
	rp = *(*int32)(unsafe.Add(a, uint32(ro)))
	*(*int32)(unsafe.Add(a, uint32(rn))) = rp + 8
	kc = 0
	goto A
et:
	q8 = m.G2
	q9 = m.G2
	ra = *(*int32)(unsafe.Add(a, uint32(q9)))
	*(*int32)(unsafe.Add(a, uint32(q8))) = ra - 4
	rb = m.G2
	rc = *(*int32)(unsafe.Add(a, uint32(rb)))
	rd = *(*int32)(unsafe.Add(a, uint32(rc)))
	j9 = rd
	goto eu
ev:
	m.StepsLeft = b - 1
	re = Fn4262(m, dX, hH)
	a = m.M
	b = m.StepsLeft
	rf = m.G1
	if rf == 1 {
		goto ey
	}
	ka = re
	goto ew
ex:
	kc = ka
	goto A
cQ:
	kd = 0
	rs = m.G1
	if rs == 2 {
		goto ez
	}
	dZ = P
	hJ = dY
	ke = kd
eA:
	rA = m.G1
	if rA == 2 {
		goto eB
	}
	kf = kd
eC:
	rH = m.G1
	if rH == 0 {
		goto eD
	}
	hK = ke
eE:
	rJ = m.G1
	kg = 0
	if base.B2i32(rJ == kg)|base.B2i32(kf == kg) != 0 {
		goto eF
	}
	kh = dZ
eG:
	rM = m.G1
	if rM == 0 {
		goto eH
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	rW = m.G1
	if rW == 1 {
		l = dY
		n = ah
		o = az
		p = ay
		q = au
		r = L
		s = ai
		t = I
		u = P
		v = ad
		w = Y
		x = V
		y = W
		z = Z
		A = R
		B = aa
		C = ab
		D = S
		E = 30
		goto a
	}
	kj = ki
	goto cR
ez:
	rt = m.G2
	ru = m.G2
	rv = *(*int32)(unsafe.Add(a, uint32(ru)))
	*(*int32)(unsafe.Add(a, uint32(rt))) = rv - 12
	rw = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(rw)))
	rx = *(*int32)(unsafe.Add(a, uint32(hI)))
	ry = *(*int32)(unsafe.Add(a, uint32(hI)+4))
	rz = *(*int32)(unsafe.Add(a, uint32(hI)+8))
	dZ = rx
	hJ = ry
	ke = rz
	goto eA
eI:
	rN = m.G2
	rO = *(*int32)(unsafe.Add(a, uint32(rN)))
	*(*int32)(unsafe.Add(a, uint32(rO))) = 0
	rP = m.G2
	rQ = m.G2
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)))
	*(*int32)(unsafe.Add(a, uint32(rP))) = rR + 4
	rS = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(rS)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = dZ
	*(*int32)(unsafe.Add(a, uint32(hL)+4)) = hJ
	*(*int32)(unsafe.Add(a, uint32(hL)+8)) = hK
	rT = m.G2
	rU = m.G2
	rV = *(*int32)(unsafe.Add(a, uint32(rU)))
	*(*int32)(unsafe.Add(a, uint32(rT))) = rV + 12
	ki = 0
	goto B
eB:
	rB = m.G2
	rC = m.G2
	rD = *(*int32)(unsafe.Add(a, uint32(rC)))
	*(*int32)(unsafe.Add(a, uint32(rB))) = rD - 4
	rE = m.G2
	rF = *(*int32)(unsafe.Add(a, uint32(rE)))
	rG = *(*int32)(unsafe.Add(a, uint32(rF)))
	kf = rG
	goto eC
eD:
	rI = *(*int32)(unsafe.Add(a, _consts[82]))
	hK = rI
	goto eE
eF:
	m.StepsLeft = b - 1
	rK = Fn5224(m, hK, dZ, hJ)
	a = m.M
	b = m.StepsLeft
	rL = m.G1
	if rL == 1 {
		goto eI
	}
	kh = rK
	goto eG
eH:
	ki = kh
	goto B
cS:
	*(*int32)(unsafe.Add(a, uint32(L)+144)) = S
	if ck == 2 {
		goto eJ
	}
	kk = ck
eK:
	im = ck
	d9 = ah
	in = az
	ea = ay
	io = au
	aj = L
	ip = X
	iq = ai
	ir = I
	eb = kk
	is = ad
	cn = Y
	it = V
	iu = W
	co = Z
	cp = R
	cq = aa
	cr = ab
	iv = S
	goto n
eJ:
	kk = 1
	goto eK
cU:
	rZ = m.G1
	if rZ == 2 {
		goto eL
	}
	hN = 0
eM:
	r6 = m.G1
	r7 = m.G1
	if r7 == 2 {
		goto eN
	}
	kl = 0
eO:
	if base.B2i32(r6 == 0)|base.B2i32(kl == 0) != 0 {
		goto eP
	}
	kt = hN
eQ:
	sJ = m.G1
	if sJ == 0 {
		kv = kt
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	sU = m.G1
	if sU == 1 {
		l = hM
		n = ah
		o = bP
		p = bQ
		q = bR
		r = L
		s = ai
		t = I
		u = P
		v = ad
		w = Y
		x = V
		y = W
		z = Z
		A = R
		B = aa
		C = ab
		D = S
		E = 31
		goto a
	}
	bS = kv
	goto cV
eL:
	r0 = m.G2
	r1 = m.G2
	r2 = *(*int32)(unsafe.Add(a, uint32(r1)))
	*(*int32)(unsafe.Add(a, uint32(r0))) = r2 - 4
	r3 = m.G2
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)))
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)))
	hN = r5
	goto eM
eR:
	sK = m.G2
	sL = *(*int32)(unsafe.Add(a, uint32(sK)))
	*(*int32)(unsafe.Add(a, uint32(sL))) = 0
	sM = m.G2
	sN = m.G2
	sO = *(*int32)(unsafe.Add(a, uint32(sN)))
	ku = 4
	*(*int32)(unsafe.Add(a, uint32(sM))) = sO + ku
	sP = m.G2
	sQ = *(*int32)(unsafe.Add(a, uint32(sP)))
	*(*int32)(unsafe.Add(a, uint32(sQ))) = hN
	sR = m.G2
	sS = m.G2
	sT = *(*int32)(unsafe.Add(a, uint32(sS)))
	*(*int32)(unsafe.Add(a, uint32(sR))) = sT + ku
	kv = 0
	goto C
eN:
	r8 = m.G2
	r9 = m.G2
	sa = *(*int32)(unsafe.Add(a, uint32(r9)))
	*(*int32)(unsafe.Add(a, uint32(r8))) = sa - 4
	sb = m.G2
	sc = *(*int32)(unsafe.Add(a, uint32(sb)))
	sd = *(*int32)(unsafe.Add(a, uint32(sc)))
	kl = sd
	goto eO
eP:
	km = 0
	se = m.G1
	if se == 2 {
		goto eS
	}
	d0 = 16951691
	hP = 16
	kn = km
eT:
	sm = m.G1
	if sm == 2 {
		goto eU
	}
	ko = km
eV:
	st = m.G1
	if st == 0 {
		goto eW
	}
	hQ = kn
eX:
	sv = m.G1
	kp = 0
	if base.B2i32(sv == kp)|base.B2i32(ko == kp) != 0 {
		goto eY
	}
	kr = d0
eZ:
	sy = m.G1
	if sy == 0 {
		goto e0
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	sI = m.G1
	if sI == 1 {
		goto eR
	}
	kt = ks
	goto eQ
eS:
	sf = m.G2
	sg = m.G2
	sh = *(*int32)(unsafe.Add(a, uint32(sg)))
	*(*int32)(unsafe.Add(a, uint32(sf))) = sh - 12
	si = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(si)))
	sj = *(*int32)(unsafe.Add(a, uint32(hO)))
	sk = *(*int32)(unsafe.Add(a, uint32(hO)+4))
	sl = *(*int32)(unsafe.Add(a, uint32(hO)+8))
	d0 = sj
	hP = sk
	kn = sl
	goto eT
e1:
	sz = m.G2
	sA = *(*int32)(unsafe.Add(a, uint32(sz)))
	*(*int32)(unsafe.Add(a, uint32(sA))) = kq
	sB = m.G2
	sC = m.G2
	sD = *(*int32)(unsafe.Add(a, uint32(sC)))
	*(*int32)(unsafe.Add(a, uint32(sB))) = sD + 4
	sE = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(sE)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = d0
	*(*int32)(unsafe.Add(a, uint32(hR)+4)) = hP
	*(*int32)(unsafe.Add(a, uint32(hR)+8)) = hQ
	sF = m.G2
	sG = m.G2
	sH = *(*int32)(unsafe.Add(a, uint32(sG)))
	*(*int32)(unsafe.Add(a, uint32(sF))) = sH + 12
	ks = 0
	goto D
eU:
	sn = m.G2
	so = m.G2
	sp = *(*int32)(unsafe.Add(a, uint32(so)))
	*(*int32)(unsafe.Add(a, uint32(sn))) = sp - 4
	sq = m.G2
	sr = *(*int32)(unsafe.Add(a, uint32(sq)))
	ss = *(*int32)(unsafe.Add(a, uint32(sr)))
	ko = ss
	goto eV
eW:
	su = *(*int32)(unsafe.Add(a, _consts[31]))
	hQ = su
	goto eX
eY:
	kq = 0
	m.StepsLeft = b - 1
	sw = Fn5906(m, hQ, d0, hP, kq)
	a = m.M
	b = m.StepsLeft
	sx = m.G1
	if sx == 1 {
		goto e1
	}
	kr = sw
	goto eZ
e0:
	ks = kr
	goto D
cW:
	kw = *(*int32)(unsafe.Add(a, uint32(L)+172))
	d1 = I - kw
	bT = kw
	goto cX
cY:
	m.StepsLeft = b - 1
	sX = Fn5919(m, bS, bT, d1)
	a = m.M
	b = m.StepsLeft
	sY = m.G1
	if sY == 1 {
		l = bS
		n = d1
		o = bP
		p = bQ
		q = bR
		r = bT
		s = ai
		t = I
		u = P
		v = ad
		w = Y
		x = V
		y = W
		z = Z
		A = R
		B = aa
		C = ab
		D = S
		E = 32
		goto a
	}
	kx = sX
	goto cZ
c0:
	s0 = *(*int32)(unsafe.Add(a, _consts[29]))
	cl = s0
	goto c1
c2:
	ky = 0
	s2 = m.G1
	if s2 == 2 {
		goto e2
	}
	hT = cl
	hU = bS
	kz = ky
e3:
	ta = m.G1
	if ta == 2 {
		goto e4
	}
	hV = ky
e5:
	th = m.G1
	if th == 0 {
		goto e6
	}
	d2 = hU
	d3 = kz
e7:
	tk = m.G1
	kA = 0
	if base.B2i32(tk == kA)|base.B2i32(hV == kA) != 0 {
		goto e8
	}
	kB = d2
e9:
	tn = m.G1
	if tn != 0 {
		goto fa
	}
	d4 = d3 + 8
fb:
	to = m.G1
	if base.B2i32(to == 0)|base.B2i32(hV == 1) != 0 {
		goto fc
	}
	kC = d4
fd:
	tr = m.G1
	if tr == 0 {
		goto fe
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	tB = m.G1
	if tB == 1 {
		l = bS
		n = cl
		o = bP
		p = bQ
		q = bR
		r = bT
		s = ai
		t = I
		u = P
		v = ad
		w = Y
		x = V
		y = W
		z = Z
		A = R
		B = aa
		C = ab
		D = S
		E = 33
		goto a
	}
	d5 = kF
	goto c3
e2:
	s3 = m.G2
	s4 = m.G2
	s5 = *(*int32)(unsafe.Add(a, uint32(s4)))
	*(*int32)(unsafe.Add(a, uint32(s3))) = s5 - 12
	s6 = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(s6)))
	s7 = *(*int32)(unsafe.Add(a, uint32(hS)))
	s8 = *(*int32)(unsafe.Add(a, uint32(hS)+8))
	s9 = *(*int32)(unsafe.Add(a, uint32(hS)+4))
	hT = s7
	hU = s9
	kz = s8
	goto e3
F:
	ts = m.G2
	tt = *(*int32)(unsafe.Add(a, uint32(ts)))
	*(*int32)(unsafe.Add(a, uint32(tt))) = kE
	tu = m.G2
	tv = m.G2
	tw = *(*int32)(unsafe.Add(a, uint32(tv)))
	*(*int32)(unsafe.Add(a, uint32(tu))) = tw + 4
	tx = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(tx)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hT
	*(*int32)(unsafe.Add(a, uint32(hX)+4)) = kD
	*(*int32)(unsafe.Add(a, uint32(hX)+8)) = d3
	ty = m.G2
	tz = m.G2
	tA = *(*int32)(unsafe.Add(a, uint32(tz)))
	*(*int32)(unsafe.Add(a, uint32(ty))) = tA + 12
	kF = 0
	goto E
e4:
	tb = m.G2
	tc = m.G2
	td = *(*int32)(unsafe.Add(a, uint32(tc)))
	*(*int32)(unsafe.Add(a, uint32(tb))) = td - 4
	te = m.G2
	tf = *(*int32)(unsafe.Add(a, uint32(te)))
	tg = *(*int32)(unsafe.Add(a, uint32(tf)))
	hV = tg
	goto e5
e6:
	ti = m.G0
	cm = ti - 16
	m.G0 = cm
	*(*int32)(unsafe.Add(a, uint32(cm)+8)) = hU
	tj = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(cm)+12)) = tj
	d2 = cm + 8
	d3 = cm
	goto e7
e8:
	m.StepsLeft = b - 1
	tl = Fn5960(m, d2)
	a = m.M
	b = m.StepsLeft
	tm = m.G1
	if tm == 1 {
		kD = d2
		kE = 0
		goto F
	}
	kB = tl
	goto e9
fa:
	d4 = kB
	goto fb
fc:
	hW = 1
	m.StepsLeft = b - 1
	tp = Fn4440(m, hW, d4, hT)
	a = m.M
	b = m.StepsLeft
	tq = m.G1
	if tq == hW {
		kD = d4
		kE = hW
		goto F
	}
	kC = tp
	goto fd
fe:
	m.G0 = d3 + 16
	kF = kC
	goto E
c4:
	tD = m.G1
	if tD == 2 {
		goto ff
	}
	hY = d5
fg:
	tK = m.G1
	tL = m.G1
	if tL == 2 {
		goto fh
	}
	kG = 0
fi:
	if base.B2i32(tK == 0)|base.B2i32(kG == 0) != 0 {
		goto fj
	}
fk:
	tT = m.G1
	if tT == 0 {
		goto fl
	}
fm:
	t4 = m.G1
	if t4 == 1 {
		l = d5
		n = cl
		o = bP
		p = bQ
		q = bR
		r = bT
		s = ai
		t = I
		u = P
		v = ad
		w = Y
		x = V
		y = W
		z = Z
		A = R
		B = aa
		C = ab
		D = S
		E = 34
		goto a
	}
	goto c5
ff:
	tE = m.G2
	tF = m.G2
	tG = *(*int32)(unsafe.Add(a, uint32(tF)))
	*(*int32)(unsafe.Add(a, uint32(tE))) = tG - 4
	tH = m.G2
	tI = *(*int32)(unsafe.Add(a, uint32(tH)))
	tJ = *(*int32)(unsafe.Add(a, uint32(tI)))
	hY = tJ
	goto fg
fn:
	tU = m.G2
	tV = *(*int32)(unsafe.Add(a, uint32(tU)))
	*(*int32)(unsafe.Add(a, uint32(tV))) = 0
	tW = m.G2
	tX = m.G2
	tY = *(*int32)(unsafe.Add(a, uint32(tX)))
	kH = 4
	*(*int32)(unsafe.Add(a, uint32(tW))) = tY + kH
	tZ = m.G2
	t0 = *(*int32)(unsafe.Add(a, uint32(tZ)))
	*(*int32)(unsafe.Add(a, uint32(t0))) = hY
	t1 = m.G2
	t2 = m.G2
	t3 = *(*int32)(unsafe.Add(a, uint32(t2)))
	*(*int32)(unsafe.Add(a, uint32(t1))) = t3 + kH
	goto fm
fh:
	tM = m.G2
	tN = m.G2
	tO = *(*int32)(unsafe.Add(a, uint32(tN)))
	*(*int32)(unsafe.Add(a, uint32(tM))) = tO - 4
	tP = m.G2
	tQ = *(*int32)(unsafe.Add(a, uint32(tP)))
	tR = *(*int32)(unsafe.Add(a, uint32(tQ)))
	kG = tR
	goto fi
fj:
	m.StepsLeft = b - 1
	Fn2486(m, hY, 6, 10)
	a = m.M
	b = m.StepsLeft
	tS = m.G1
	if tS == 1 {
		goto fn
	}
	goto fk
fl:
	base.Wasm_trap_unreachable()
	for {
	}
c6:
	base.Wasm_trap_unreachable()
	for {
	}
c8:
	t7 = *(*int32)(unsafe.Add(a, _consts[29]))
	d6 = t7
	goto c9
da:
	m.StepsLeft = b - 1
	Fn2345(m, d6, 16829293, 0)
	a = m.M
	b = m.StepsLeft
	t9 = m.G1
	if t9 == 1 {
		l = d6
		n = hZ
		o = h0
		p = h1
		q = h2
		r = h3
		s = ai
		t = I
		u = P
		v = ad
		w = Y
		x = V
		y = W
		z = Z
		A = R
		B = aa
		C = ab
		D = S
		E = 35
		goto a
	}
	goto db
dc:
	base.Wasm_trap_unreachable()
	for {
	}
dd:
	*(*int32)(unsafe.Add(a, uint32(d7)+144)) = d8
	kJ = 1
	goto de
df:
	*(*int32)(unsafe.Add(a, uint32(aj)+148)) = eb
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(aj)+152)) = ec
	ud = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, uint32(aj)+156)) = ud
	*(*uint16)(unsafe.Add(a, uint32(aj)+166)) = uint16(ec)
	if ec < co {
		goto fo
	}
	kK = ec
fp:
	ue = kK&63 | 448
	*(*uint16)(unsafe.Add(a, uint32(aj)+164)) = uint16(ue)
	kL = 0
	if kL < cp {
		goto fq
	}
	kM = kL
fr:
	kN = 0
	if kN < cn {
		goto fs
	}
	kO = kN
ft:
	if cq < 0 {
		goto fu
	}
	kP = cq << 13 & 253952
fv:
	if cr < 0 {
		goto fw
	}
	kQ = cr << 9 & 7680
fx:
	*(*int32)(unsafe.Add(a, uint32(aj)+160)) = kM<<18&8126464 | (kO<<23&528482304 | (kP | kQ))
	us = *(*int64)(unsafe.Add(a, uint32(aj)+144))
	*(*int64)(unsafe.Add(a, uint32(aj)+24)) = us
	ut = *(*int64)(unsafe.Add(a, uint32(aj)+152))
	*(*int64)(unsafe.Add(a, uint32(aj)+32)) = ut
	uu = *(*int64)(unsafe.Add(a, uint32(aj)+160))
	*(*int64)(unsafe.Add(a, uint32(aj)+40)) = uu
	ed = aj + 24
	goto dg
fo:
	kK = co
	goto fp
fq:
	kM = cp
	goto fr
fs:
	kO = cn
	goto ft
fu:
	kP = 8192
	goto fv
fw:
	kQ = 512
	goto fx
dh:
	m.StepsLeft = b - 1
	ug = Fn6663(m, d9, ed, ea)
	a = m.M
	b = m.StepsLeft
	uh = m.G1
	if uh == 1 {
		l = ed
		n = d9
		o = in
		p = ea
		q = io
		r = aj
		s = iq
		t = ir
		u = eb
		v = is
		w = cn
		x = it
		y = iu
		z = co
		A = cp
		B = cq
		C = cr
		D = iv
		E = 36
		goto a
	}
	kR = ug
	goto di
U:
	m.G0 = kT + 176
	m.StepsLeft = b
	return kS
}
func Fn6673(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, jF, jG, jH, jI, jJ, C, jK, jL, jM, jN, jO, jP, jQ, jR, jS int32
	var jT, K, t, fI, bQ, fJ, u, bR, az, bS, v, jU, jV, jW, jX, jY int32
	var jZ, j0, d, j1, j2, bT, bU, c, j3, fK, j4, j5, bV, j6, bW, bg int32
	var aU, aV, j7, fL, j8, j9, bX, ka, fM, fN, ds, kb, fO, kc, kd, ke int32
	var kf, kg, dt, kh, fP, ki, kj, kk, kl, km, kn, ko, fQ, kp, fR, kq int32
	var bY, kr, fS, fT, ks, kt, U, ku, fU, fV, fW, kv, fX, kw, kx, ky int32
	var kz, kA, kB, kC, du, kD, kE, kF, dv, kG, dw, kH, fY, kI, fZ, ah int32
	var kJ, bZ, kK, b0, kL, kM, f0, kN, b1, aW, aA, bh, kO, kP, kQ, b2 int32
	var kR, f1, f2, b3, dx, bi, f3, kS, kT, dy, kU, kV, kW, kX, kY, dz int32
	var kZ, k0, k1, bj, f4, f5, k2, k3, k4, k5, k6, k7, k8, f6, k9, f7 int32
	var la, b4, b5, lb, f8, dA, lc, ld, aB, le, dB, f9, lf, ga, gb, lg int32
	var lh, li, lj, lk, ll, dC, lm, ln, lo, gc, lp, gd, dD, lq, lr, ge int32
	var ls, lt, gf, gg, lu, lv, lw, lx, ly, gh, lz, lA, gi, gj, lB, gk int32
	var bk, b6, dE, dF, b7, gl, lC, lD, dG, lE, lF, lG, lH, lI, dH, lJ int32
	var lK, lL, bl, gm, gn, lM, lN, lO, lP, lQ, lR, lS, gp, lT, gq, lU int32
	var b8, b9, lV, gr, dI, lW, lX, aC, lY, dJ, gs, lZ, gt, gu, l2, l3 int32
	var l4, l5, l6, l7, dK, l8, l9, ma, gv, mb, gw, dL, mc, md, r, dM int32
	var ca, D, E, dN, me, cb, q, mf, mg, mh, dO, mi, gx, z, dP, mj int32
	var gy, cc, mk, gz, gA, gB, cd, ml, mm, mn, dQ, mo, ai, ce, mp, cf int32
	var mq, gC, mr, ms, cg, mt, mu, mv, gD, dR, ch, mw, mx, my, gE, F int32
	var gF, mz, dS, mA, gG, gH, dT, gI, gJ, ci, mB, gK, gL, gM, cj, mC int32
	var mD, mE, dU, mF, aX, ck, mG, cl, mH, gN, mI, mJ, gO, aD, dV, cm int32
	var mK, cn, mL, mM, mN, mO, gP, aY, mP, gQ, co, gR, mQ, gS, cp, mR int32
	var mS, dW, mT, dX, mU, mV, gT, cq, gU, gV, bm, cr, dY, dZ, d0, cs int32
	var d1, mW, gW, ct, bn, w, bo, bp, x, mX, mY, mZ, cu, m0, gX, gY int32
	var d2, m1, gZ, m2, m3, m4, m5, m6, d3, m7, g0, m8, m9, na, nb, nc int32
	var nd, ne, g1, nf, g2, ng, cv, nh, g3, g4, ni, nj, V, nk, g5, g6 int32
	var g7, nl, g8, nm, nn, no, np, nq, nr, ns, d4, nt, nu, nv, d5, nw int32
	var d6, nx, g9, ny, ha, aE, nz, cw, nA, d7, hb, cx, cy, hc, hd, he int32
	var hf, hg, d8, d9, ea, nB, eb, nC, nD, nE, nF, nG, cz, nH, nI, nJ int32
	var nK, L, aj, hh, hi, nL, nM, nN, nO, nP, nQ, nR, bq, nS, nT, ec int32
	var cA, cB, nU, hj, hk, hl, ed, nV, hm, nW, nX, ee, nY, O, cC, nZ int32
	var br, n0, n1, cD, n2, ef, n3, n4, eg, n5, aF, n6, n7, n8, eh, n9 int32
	var oa, ob, hn, ei, oc, cE, cF, cG, cH, od, oe, of, og, oh, oi, cI int32
	var oj, ok, ol, ho, om, hp, hq, P, aZ, N, on, ej, oo, op, hr, oq int32
	var or, A, hs, ht, os, hu, hv, hw, B, ek, ot, el, ou, ov, ow, ox int32
	var oy, em, oz, oA, oB, cJ, a0, hx, oC, oD, oE, oF, oG, oH, oI, hy int32
	var oJ, oK, hz, a1, oL, hA, oM, oN, ak, oO, hB, hC, oP, oQ, en, hD int32
	var cK, eo, bs, ep, hE, hF, oR, eq, oS, hG, er, oT, oU, oV, oW, oX int32
	var oY, es, oZ, o0, o1, hH, o2, cL, o3, o4, cM, o5, bt, o6, o7, o8 int32
	var o9, pa, W, pb, pc, pd, pe, pf, pg, ph, pi, pj, bu, et, eu, ev int32
	var ew, ex, hI, ey, ez, pk, pl, pm, pn, po, pp, pq, eA, pr, ps, eB int32
	var al, pt, hJ, pu, pv, eC, pw, hK, hL, aG, hM, eD, eE, eF, px, py int32
	var eG, eH, eI, cN, eJ, eK, pz, pA, hN, pB, hO, pC, hP, hQ, hR, hS int32
	var pD, pE, pF, pG, pH, pI, X, pJ, pK, pL, hT, pM, a2, pN, aH, hU int32
	var pO, hV, Q, Y, Z, pP, bv, a3, aI, pQ, cO, pR, hW, hX, eL, pS int32
	var hY, pT, pU, pV, pW, pX, eM, pY, hZ, pZ, p0, p1, p2, p3, p4, p5 int32
	var h0, p6, h1, p7, cP, p8, h2, h3, p9, qa, aa, qb, h4, h5, h6, qc int32
	var h7, qd, qe, qf, qg, qh, qi, qj, eN, qk, ql, qm, eO, qn, eP, qo int32
	var h8, qp, h9, aJ, qq, cQ, qr, ia, qs, qt, ib, qu, qv, cR, aK, aL int32
	var am, qw, qx, qy, eQ, qz, qA, ic, qB, qC, bw, qD, qE, qF, cS, qG int32
	var qH, qI, qJ, qK, eR, qL, qM, qN, cT, id, ie, qO, qP, qQ, qR, qS int32
	var qT, qU, ig, qV, qW, cU, eS, cV, qX, ih, ii, qY, qZ, q0, q1, q2 int32
	var q3, q4, q5, q6, eT, q7, q8, q9, ra, rb, cW, a4, rc, rd, re, ij int32
	var rf, rg, rh, bx, ri, rj, rk, G, rl, rm, rn, ro, rp, rq, rr, rs int32
	var ik, rt, ru, a5, il, rv, by, im, cX, in, io, ip, rw, rx, an, cY int32
	var ry, rz, iq, rA, eU, eV, rB, eW, ir, rC, is, it, rD, rE, rF, rG int32
	var rH, rI, rJ, rK, rL, iu, eX, eY, rM, rN, iv, rO, eZ, e0, e1, e2 int32
	var e3, a6, rP, rQ, cZ, bz, bA, bB, bC, rR, rS, rT, e4, rU, e5, rV int32
	var rW, iw, c0, bD, bE, c1, rX, rY, rZ, e6, r0, r1, r2, ix, iy, iz int32
	var iA, iB, iC, r3, r4, r5, iD, iE, y, c2, c3, ab, ac, H, r6, e7 int32
	var e8, r7, iF, r8, r9, iG, sa, aM, iH, iI, I, c4, sb, iJ, iK, iL int32
	var e9, sc, fa, sd, se, sf, sg, sh, fb, si, sj, sk, c5, a7, iM, sl int32
	var sm, sn, so, sp, sq, sr, iN, ss, st, iO, a8, su, iP, sv, sw, ao int32
	var sx, iQ, iR, sy, sz, fc, iS, c6, fd, bF, fe, iT, iU, sA, ff, sB int32
	var iV, fg, sC, sD, sE, sF, sG, sH, fh, sI, sJ, sK, iW, sL, c7, sM int32
	var sN, c8, sO, bG, sP, sQ, sR, sS, sT, ad, sU, sV, sW, sX, sY, sZ int32
	var s0, s1, s2, bH, fi, fj, fk, fl, fm, iX, fn, fo, s3, s4, s5, s6 int32
	var s7, s8, s9, fp, ta, tb, fq, ap, tc, iY, td, te, fr, tf, iZ, i0 int32
	var aN, i1, fs, ft, fu, tg, th, fv, fw, fx, c9, fy, fz, ti, tj, i2 int32
	var tk, i3, tl, i4, i5, i6, i7, tm, tn, to, tp, tq, tr, ae, ts, tt int32
	var tu, i8, tv, a9, tw, aO, i9, tx, ja, aq, ar, ty, ba, bb, bc, tz int32
	var da, db, bI, tA, tB, tC, dc, dd, de, tD, tE, tF, df, tG, tH, tI int32
	var jb, tJ, jc, tK, tL, jd, tM, je, fA, tN, e, f, g, h, i, j int32
	var k, l, n, tO, tP, tQ, tR, tS, tT, J, tU, tV, tW int32
	var jf, tX, tY, jg, bJ, jh, dg, fB, ji, fC, tZ, jj, aP, dh, di, bK int64
	var t0, t1, aQ, jk, jl, as, fD, at, t2, jm, aR, fE, s, jn, au, t3 int64
	var t4, jo, bd, jp, dj, dk, bL, t5, t6, aS, jq, jr, av, fF, R, bM int64
	var dl, js, dm, jt, af, ju, aw, dn, bN, t7, t8, aT, jv, jw, ax, fG int64
	var do, t9, jx, bO, jy, dp, ua, jz, jA, be, fH, bf, ag, bP, dq, jB int64
	var dr, jC, ay, jD, S, jE, ub, uc, ud, o, p int64
	_ = qY
	T = 0
	jf = 0
	jF = m.G1
	if jF == 2 {
		goto S
	}
	K = l0
	t = l1
	fI = T
	bQ = T
	fJ = T
	u = T
	bR = T
	az = T
	bS = T
	v = T
	jg = jf
	bJ = jf
T:
	jU = m.G1
	if jU == 2 {
		goto U
	}
	d = T
V:
	j1 = m.G1
	if j1 == 0 {
		goto W
	}
	bU = fI
	c = fJ
	dg = jg
X:
	j3 = m.G1
	fK = 0
	if base.B2i32(j3 == fK)|base.B2i32(d == fK) != 0 {
		goto Y
	}
	bV = bU
Z:
	j6 = m.G1
	if j6 == 0 {
		goto aa
	}
	bW = bV
	bg = bQ
	aU = bR
	aV = bS
	fC = dg
ab:
	j7 = m.G1
	if base.B2i32(j7 == 0)|base.B2i32(d == 1) != 0 {
		goto ac
	}
ad:
	j9 = m.G1
	if j9 == 0 {
		goto ae
	}
	bX = bW
	aP = fC
	dh = bJ
af:
	ka = m.G1
	if ka == 0 {
		goto ag
	}
	ds = bX
	bK = dh
ah:
	kb = m.G1
	if base.B2i32(kb == 0)|base.B2i32(d == 2) != 0 {
		goto ai
	}
	dw = ds
aj:
	kH = m.G1
	if kH == 0 {
		ah = dw
		at = bK
		goto q
	}
	fY = dw
	fD = bK
ak:
	kI = m.G1
	if kI != 0 {
		goto al
	}
	fZ = base.I32_wrap_i64(fD)
am:
	ah = fZ
	at = fD
q:
	kJ = m.G1
	if kJ != 0 {
		goto an
	}
	bZ = base.B2i32(aP&1 == 0)
ao:
	kK = m.G1
	if kK == 0 {
		goto ap
	}
	b0 = bZ
aq:
	kL = m.G1
	if base.B2i32(kL == 0)|base.B2i32(d == 3) != 0 {
		goto ar
	}
	jm = aP
as:
	f0 = b0
	aR = jm
at:
	kN = m.G1
	if kN == 0 {
		goto au
	}
	b1 = f0
	aW = aU
	aA = az
	bh = aV
av:
	kO = m.G1
	if base.B2i32(kO == 0)|base.B2i32(d == 4) != 0 {
		goto aw
	}
	b2 = b1
ax:
	kR = m.G1
	if kR == 0 {
		goto ay
	}
	b3 = K
	dx = b2
	bi = bh
az:
	f3 = 1
	kS = m.G1
	if kS|b3 == 0 {
		dD = bi<<(uint(f3)%32) | f3
		goto aA
	}
	kT = m.G1
	if base.B2i32(kT == 0)|base.B2i32(d == 5) != 0 {
		goto aB
	}
	gd = b3
aC:
	dD = gd
aA:
	lq = m.G1
	if lq == 0 {
		goto aD
	}
	bk = dD
	b6 = ah
	dE = dx
	dF = aW
	b7 = bi
aE:
	gl = 1
	lC = m.G1
	if lC|b6 == 0 {
		dL = bk<<(uint(gl)%32) | gl
		goto aF
	}
	lD = m.G1
	if base.B2i32(lD == 0)|base.B2i32(d == 6) != 0 {
		goto aG
	}
	gw = bk
aH:
	dL = gw
aF:
	mc = m.G1
	if mc == 0 {
		goto aI
	}
	r = dL
	dM = b6
	ca = dE
	D = dF
	E = aA
	dN = b7
	fE = aR
	s = at
r:
	me = m.G1
	if me == 0 {
		goto aJ
	}
	cb = dM
	q = dN
	au = fE
aK:
	mf = m.G1
	if base.B2i32(mf == 0)|base.B2i32(d == 7) != 0 {
		goto aL
	}
	dO = cb
aM:
	mi = m.G1
	if mi == 0 {
		goto aN
	}
	z = dO
	dP = ca
aO:
	mj = m.G1
	if mj == 0 {
		goto aP
	}
	cc = dP
aQ:
	mk = m.G1
	if mk == 0 {
		goto aR
	}
	cd = cc
aS:
	ml = m.G1
	if base.B2i32(ml == 0)|base.B2i32(d == 8) != 0 {
		goto aT
	}
	dQ = z
aU:
	mo = m.G1
	if mo == 0 {
		dR = cd
		ch = dQ >> 1
		goto aV
	}
	ai = dQ
	ce = cd
g:
	mp = m.G1
	if mp == 0 {
		goto aW
	}
	cf = ce
aX:
	mq = m.G1
	if base.B2i32(mq == 0)|base.B2i32(d == 9) != 0 {
		goto aY
	}
	cg = cf
aZ:
	mt = m.G1
	if base.B2i32(mt == 0)|base.B2i32(d == 10) != 0 {
		goto a0
	}
	gD = ai
a1:
	dR = cg
	ch = gD
aV:
	mw = m.G1
	if mw == 0 {
		goto a2
	}
	gE = ch
a3:
	F = gE
	gF = dR
a4:
	mz = m.G1
	if mz == 0 {
		goto a5
	}
	dS = gF
	bd = au
a6:
	mA = m.G1
	if mA == 0 {
		goto a7
	}
	ci = dS
a8:
	mB = m.G1
	if mB == 0 {
		goto a9
	}
	cj = ci
ba:
	mC = m.G1
	if base.B2i32(mC == 0)|base.B2i32(d == 11) != 0 {
		goto bb
	}
	dU = F
bc:
	mF = m.G1
	if mF == 0 {
		aD = dU
		dV = cj
		cm = D
		goto s
	}
	aX = dU
	ck = cj
h:
	mG = m.G1
	if mG == 0 {
		goto bd
	}
	cl = ck
be:
	mH = m.G1
	if base.B2i32(mH == 0)|base.B2i32(d == 12) != 0 {
		goto bf
	}
	gO = aX
bg:
	aD = gO
	dV = cl
	cm = D
s:
	mK = m.G1
	if mK != 0 {
		goto bh
	}
	cn = base.B2i32(aD&1 == 0)
bi:
	mL = m.G1
	if cn|mL != 0 {
		goto bj
	}
	aY = aD >> 1
bk:
	mP = m.G1
	if mP == 0 {
		goto bl
	}
	ct = aD
	bn = aY
	w = u
	bo = cm
	bp = E
	x = v
bm:
	mX = m.G1
	if base.B2i32(mX == 0)|base.B2i32(d == 14) != 0 {
		goto bn
	}
bo:
	mZ = m.G1
	if mZ == 0 {
		goto bp
	}
	cu = ct
	dj = bd
bq:
	m0 = m.G1
	if m0 == 0 {
		goto br
	}
	d2 = cu
	bL = dj
bs:
	m1 = m.G1
	if base.B2i32(m1 == 0)|base.B2i32(d == 15) != 0 {
		goto bt
	}
	d6 = d2
bu:
	nx = m.G1
	if nx == 0 {
		aE = d6
		R = bL
		goto t
	}
	g9 = d6
	fF = bL
bv:
	ny = m.G1
	if ny != 0 {
		goto bw
	}
	ha = base.I32_wrap_i64(fF)
bx:
	aE = ha
	R = fF
t:
	nz = m.G1
	if nz != 0 {
		goto by
	}
	cw = base.B2i32(aE&1 == 0)
bz:
	nA = m.G1
	if nA == 0 {
		goto bA
	}
	d8 = cw
	d9 = bo
	ea = bp
bB:
	nB = m.G1
	if base.B2i32(nB == 0)|base.B2i32(d == 16) != 0 {
		goto bC
	}
	hp = aE
bD:
	hq = d8
	P = d9
	aZ = ea
	N = hp
bE:
	on = m.G1
	if on != 0 {
		goto bF
	}
	ej = base.B2i32(N == 0)
bG:
	oo = m.G1
	if oo == 0 {
		goto bH
	}
	B = N
	ek = ej
bI:
	ot = m.G1
	if base.B2i32(ot == 0)|base.B2i32(d == 17) != 0 {
		goto bJ
	}
	cL = ek
bK:
	o3 = m.G1
	if o3 == 0 {
		goto bL
	}
	cM = cL
	bM = R
bM:
	o5 = m.G1
	if base.B2i32(o5 == 0)|base.B2i32(d == 18) != 0 {
		goto bN
	}
	a2 = cM
bO:
	pN = m.G1
	if pN == 0 {
		goto bP
	}
	Q = B
	Y = a2
	Z = P
	af = bM
b:
	pP = m.G1
	if pP != 0 {
		goto bQ
	}
	ju = base.I64_extend_i32_u(Q)
bR:
	bv = Q
	a3 = Y
	aI = Z
	aw = ju
e:
	pQ = m.G1
	if pQ != 0 {
		goto bS
	}
	cO = base.B2i32(aw&1 == 0)
bT:
	pR = m.G1
	if pR == 0 {
		goto bU
	}
	eL = cO
	bN = aw
bV:
	pS = m.G1
	if base.B2i32(pS == 0)|base.B2i32(d == 19) != 0 {
		goto bW
	}
	eP = eL
bX:
	qo = m.G1
	if qo == 0 {
		aJ = eP
		do = bN
		goto u
	}
	h8 = eP
	fG = bN
bY:
	qp = m.G1
	if qp != 0 {
		goto bZ
	}
	h9 = base.I32_wrap_i64(fG)
b0:
	aJ = h9
	do = fG
u:
	qq = m.G1
	if qq != 0 {
		goto b1
	}
	cQ = base.B2i32(aJ&1 == 0)
b2:
	qr = m.G1
	if cQ|qr == 0 {
		goto b3
	}
	qs = m.G1
	if base.B2i32(qs == 0)|base.B2i32(d == 20) != 0 {
		goto b4
	}
	jx = do
b5:
	ib = aJ
	bO = jx
b6:
	qu = m.G1
	if qu == 0 {
		goto b7
	}
	cR = ib
	aK = cQ
	aL = aI
	am = aZ
b8:
	qw = m.G1
	if base.B2i32(qw == 0)|base.B2i32(d == 21) != 0 {
		goto b9
	}
	eQ = cR
ca:
	qz = m.G1
	if qz == 0 {
		goto cb
	}
	bw = eQ
	dp = bO
cc:
	qD = m.G1
	if qD|bw == 0 {
		goto cd
	}
	qF = m.G1
	if base.B2i32(qF == 0)|base.B2i32(d == 22) != 0 {
		goto ce
	}
	be = dp
cf:
	rb = m.G1
	if rb == 0 {
		goto cg
	}
	cW = bw
	a4 = aK
ch:
	rc = m.G1
	if base.B2i32(rc == 0)|base.B2i32(d == 23) != 0 {
		goto ci
	}
	ij = cW
cj:
	rf = m.G1
	if rf == 0 {
		goto ck
	}
	bx = ij
cl:
	ri = m.G1
	if base.B2i32(ri == 0)|base.B2i32(d == 24) != 0 {
		goto cm
	}
	G = aL
cn:
	rl = m.G1
	if base.B2i32(rl == 0)|base.B2i32(d == 25) != 0 {
		goto co
	}
cp:
	rL = m.G1
	if rL == 0 {
		goto cq
	}
cr:
	iu = bx
	eX = a4
	eY = G
	fH = be
cs:
	rM = m.G1
	if rM == 0 {
		goto ct
	}
	eZ = iu
	e0 = eX
	e1 = w
	e2 = eY
	e3 = am
	a6 = x
	bf = fH
v:
	rP = m.G1
	if rP == 0 {
		goto cu
	}
	cZ = eZ
	bz = e0
	bA = e1
	bB = e2
	bC = e3
cv:
	rR = m.G1
	if base.B2i32(rR == 0)|base.B2i32(d == 26) != 0 {
		goto cw
	}
	e4 = cZ
cx:
	rU = m.G1
	if rU != 0 {
		goto cy
	}
	e5 = base.B2i32(e4 == 0)
cz:
	rV = m.G1
	if rV == 0 {
		goto cA
	}
	c0 = e5
	bD = bz
	bE = bA
	c1 = bB
cB:
	rX = m.G1
	if base.B2i32(rX == 0)|base.B2i32(d == 27) != 0 {
		goto cC
	}
	e6 = c0
cD:
	r0 = m.G1
	if r0 != 0 {
		goto cE
	}
	if e6 == 0 {
		goto cF
	}
	r2 = *(*int32)(unsafe.Add(a, uint32(c)+136))
	ix = 1
	iy = r2<<(uint(ix)%32) | ix
cG:
	iz = bD
	iA = bE
	iB = c1
	iC = iy
cH:
	r3 = m.G1
	if r3 == 0 {
		goto cI
	}
	iD = iB
	iE = bC
cJ:
	y = iC
	c2 = iz
	c3 = iA
	ab = iD
	ac = iE
	H = a6
	ag = bf
i:
	r6 = m.G1
	if r6 == 0 {
		goto cK
	}
	e7 = c2
	e8 = c3
cL:
	r7 = m.G1
	if r7 == 0 {
		goto cM
	}
	I = e7
	c4 = e8
cN:
	sb = m.G1
	if sb == 0 {
		goto cO
	}
	e9 = c4
cP:
	sc = m.G1
	if base.B2i32(sc == 0)|base.B2i32(d == 28) != 0 {
		goto cQ
	}
	c7 = e9
cR:
	sM = m.G1
	if sM == 0 {
		goto cS
	}
	c8 = c7
	bP = ag
cT:
	sO = m.G1
	if base.B2i32(sO == 0)|base.B2i32(d == 29) != 0 {
		goto cU
	}
	a9 = c8
cV:
	tw = m.G1
	if tw == 0 {
		goto cW
	}
	aq = a9
	ar = H
	ay = bP
c:
	ty = m.G1
	if ty != 0 {
		goto cX
	}
	jD = base.I64_extend_i32_u(I)
cY:
	ba = I
	bb = aq
	bc = ar
	S = jD
d:
	tz = m.G1
	if tz == 0 {
		goto cZ
	}
	da = ba
	db = bb
	bI = bc
c0:
	tA = m.G1
	if base.B2i32(tA == 0)|base.B2i32(d == 30) != 0 {
		goto c1
	}
c2:
	tC = m.G1
	if tC == 0 {
		goto c3
	}
	dc = r
	dd = da
	de = db
c4:
	tD = m.G1
	if base.B2i32(tD == 0)|base.B2i32(d == 31) != 0 {
		goto c5
	}
c6:
	tF = m.G1
	if tF == 0 {
		goto c7
	}
	df = dc
c8:
	tG = m.G1
	if base.B2i32(tG == 0)|base.B2i32(d == 32) != 0 {
		goto c9
	}
	jb = df
da:
	tJ = m.G1
	if tJ == 0 {
		goto db
	}
dc:
	jd = q
dd:
	tM = m.G1
	if tM != 0 {
		goto de
	}
	je = t
df:
	fA = je
w:
	tN = m.G1
	if tN == 0 {
		goto dg
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI - 56
	jJ = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(jJ)))
	jK = *(*int32)(unsafe.Add(a, uint32(C)))
	jL = *(*int32)(unsafe.Add(a, uint32(C)+8))
	jM = *(*int32)(unsafe.Add(a, uint32(C)+12))
	jN = *(*int32)(unsafe.Add(a, uint32(C)+16))
	tX = *(*int64)(unsafe.Add(a, uint32(C)+20))
	jO = *(*int32)(unsafe.Add(a, uint32(C)+28))
	jP = *(*int32)(unsafe.Add(a, uint32(C)+32))
	jQ = *(*int32)(unsafe.Add(a, uint32(C)+36))
	jR = *(*int32)(unsafe.Add(a, uint32(C)+40))
	tY = *(*int64)(unsafe.Add(a, uint32(C)+44))
	jS = *(*int32)(unsafe.Add(a, uint32(C)+52))
	jT = *(*int32)(unsafe.Add(a, uint32(C)+4))
	K = jK
	t = jT
	fI = jL
	bQ = jM
	fJ = jN
	u = jO
	bR = jP
	az = jQ
	bS = jR
	v = jS
	jg = tX
	bJ = tY
	goto T
a:
	tO = m.G2
	tP = *(*int32)(unsafe.Add(a, uint32(tO)))
	*(*int32)(unsafe.Add(a, uint32(tP))) = n
	tQ = m.G2
	tR = m.G2
	tS = *(*int32)(unsafe.Add(a, uint32(tR)))
	*(*int32)(unsafe.Add(a, uint32(tQ))) = tS + 4
	tT = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(tT)))
	*(*int32)(unsafe.Add(a, uint32(J))) = e
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(J)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(J)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(J)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(J)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(J)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(J)+52)) = l
	tU = m.G2
	tV = m.G2
	tW = *(*int32)(unsafe.Add(a, uint32(tV)))
	*(*int32)(unsafe.Add(a, uint32(tU))) = tW + 56
	m.StepsLeft = b
	return 0
U:
	jV = m.G2
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = jX - 4
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	d = j0
	goto V
W:
	j2 = m.G0
	bT = j2 - 240
	m.G0 = bT
	jh = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(bT)+96)) = jh
	bU = bT + 96
	c = bT
	dg = jh
	goto X
Y:
	m.StepsLeft = b - 1
	j4 = Fn6582(m, bU)
	a = m.M
	b = m.StepsLeft
	j5 = m.G1
	if j5 == 1 {
		e = K
		f = bU
		g = bQ
		h = u
		i = bR
		j = az
		k = bS
		l = v
		o = dg
		p = bJ
		n = 0
		goto a
	}
	bV = j4
	goto Z
aa:
	if bV != 0 {
		r = K
		dM = bV
		ca = bQ
		D = bR
		E = az
		dN = bS
		fE = dg
		s = bJ
		goto r
	}
	fB = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = fB
	ji = 2000000001
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = ji
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = fB
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = ji
	bW = c + 88
	bg = c + 80
	aU = c + 184
	aV = c + 160
	fC = fB
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn6576(m, bW, bg, aV, aU)
	a = m.M
	b = m.StepsLeft
	fL = 1
	j8 = m.G1
	if j8 == fL {
		e = K
		f = bW
		g = bg
		h = u
		i = aU
		j = az
		k = aV
		l = v
		o = fC
		p = bJ
		n = fL
		goto a
	}
	goto ad
ae:
	tZ = *(*int64)(unsafe.Add(a, uint32(c)+160))
	jj = *(*int64)(unsafe.Add(a, uint32(c)+184))
	bX = base.B2i32(jj&1 == 0)
	aP = tZ
	dh = jj
	goto af
ag:
	if bX != 0 {
		fY = bX
		fD = dh
		goto ak
	}
	di = dh >> 1
	fM = base.B2i32(2147483647 < uint64(di+1073741824))
	if fM != 0 {
		ds = fM
		bK = di
		goto ah
	}
	fN = 1
	ah = base.I32_wrap_i64(di)<<(uint(fN)%32) | fN
	at = di
	goto q
ai:
	fO = 0
	kc = m.G1
	if kc == 2 {
		goto dh
	}
	aQ = bK
	fP = fO
	jk = 0
di:
	ki = m.G1
	if ki == 2 {
		goto dj
	}
	fQ = fO
dk:
	kp = m.G1
	if kp == 0 {
		goto dl
	}
	bY = fP
	as = jk
dm:
	kr = m.G1
	fS = 0
	if base.B2i32(kr == fS)|base.B2i32(fQ == fS) != 0 {
		goto dn
	}
	U = bY
do:
	ku = m.G1
	if ku == 0 {
		goto dp
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	kG = m.G1
	if kG == 1 {
		e = K
		f = ds
		g = bg
		h = u
		i = aU
		j = az
		k = aV
		l = v
		o = aP
		p = bK
		n = 2
		goto a
	}
	dw = dv
	goto aj
dh:
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf - 20
	kg = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(kg)))
	t0 = *(*int64)(unsafe.Add(a, uint32(dt)))
	t1 = *(*int64)(unsafe.Add(a, uint32(dt)+12))
	kh = *(*int32)(unsafe.Add(a, uint32(dt)+8))
	aQ = t0
	fP = kh
	jk = t1
	goto di
dq:
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(ky))) = 0
	kz = m.G2
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = kB + 4
	kC = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int64)(unsafe.Add(a, uint32(du))) = aQ
	*(*int32)(unsafe.Add(a, uint32(du)+8)) = bY
	*(*int64)(unsafe.Add(a, uint32(du)+12)) = as
	kD = m.G2
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = kF + 20
	dv = 0
	goto j
dj:
	kj = m.G2
	kk = m.G2
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(kj))) = kl - 4
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	fQ = ko
	goto dk
dl:
	if !(uint64(aQ+1073741824) <= 2147483647) {
		jl = aQ >> 63
		kq = *(*int32)(unsafe.Add(a, _consts[84]))
		bY = kq
		as = jl ^ aQ - jl
		goto dm
	}
	fR = 1
	dv = base.I32_wrap_i64(aQ)<<(uint(fR)%32) | fR
	goto j
dn:
	fT = 1
	m.StepsLeft = b - 1
	ks = Fn1604(m, bY, 2, fT)
	a = m.M
	b = m.StepsLeft
	kt = m.G1
	if kt == fT {
		goto dq
	}
	U = ks
	goto do
dp:
	fU = *(*int32)(unsafe.Add(a, uint32(U)))
	if fU&16384 != 0 {
		goto dr
	}
	kv = *(*int32)(unsafe.Add(a, uint32(U+16)))
	*(*int64)(unsafe.Add(a, uint32(kv))) = as
	if 4294967296 <= uint64(as) {
		goto ds
	}
	fX = base.B2i32(base.I32_wrap_i64(as) != 0)
dt:
	*(*int32)(unsafe.Add(a, uint32(U+12))) = fX
du:
	if aQ < 0 {
		goto dv
	}
dw:
	dv = U
	goto j
dr:
	*(*int64)(unsafe.Add(a, uint32(U+12))) = as
	if base.I32_wrap_i64(as) != 0 {
		goto dx
	}
	fV = 0
dy:
	if 4294967296 <= uint64(as) {
		goto dz
	}
	fW = fV
dA:
	*(*int32)(unsafe.Add(a, uint32(U))) = fU&-16744449 | fW
	goto du
dx:
	fV = 32768
	goto dy
dz:
	fW = 65536
	goto dA
ds:
	fX = 2
	goto dt
dv:
	kw = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = kw & -8193
	goto dw
al:
	fZ = fY
	goto am
an:
	bZ = bg
	goto ao
ap:
	if bZ == 0 {
		f0 = bZ
		aR = aP >> 1
		goto at
	}
	b0 = base.I32_wrap_i64(aP)
	goto aq
ar:
	m.StepsLeft = b - 1
	t2 = Fn4281(m, b0)
	a = m.M
	b = m.StepsLeft
	kM = m.G1
	if kM == 1 {
		e = K
		f = ah
		g = b0
		h = u
		i = aU
		j = az
		k = aV
		l = v
		o = aP
		p = at
		n = 3
		goto a
	}
	jm = t2
	goto as
au:
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = aR
	b1 = c + 120
	aW = c + 148
	aA = c + 132
	bh = c + 192
	goto av
aw:
	m.StepsLeft = b - 1
	kP = Fn6676(m, b1, bh, aW, aA)
	a = m.M
	b = m.StepsLeft
	kQ = m.G1
	if kQ == 1 {
		e = K
		f = ah
		g = b1
		h = u
		i = aW
		j = aA
		k = bh
		l = v
		o = aR
		p = at
		n = 4
		goto a
	}
	b2 = kP
	goto ax
ay:
	f1 = base.B2i32(b2 == 0)
	if b2 == 0 {
		r = K
		dM = ah
		ca = f1
		D = aW
		E = aA
		dN = bh
		fE = aR
		s = at
		goto r
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(c)+212))
	b3 = base.B2i32(f2+1073743724 < 0)
	dx = f1
	bi = f2 + 1900
	goto az
aB:
	dy = 0
	kU = m.G1
	if kU == 2 {
		goto dB
	}
	bj = bi
	f4 = dy
	f5 = dy
dC:
	k2 = m.G1
	if k2 == 2 {
		goto dD
	}
	f6 = dy
dE:
	k9 = m.G1
	if k9 == 0 {
		goto dF
	}
	b4 = f4
	b5 = f5
dG:
	lb = m.G1
	f8 = 0
	if base.B2i32(lb == f8)|base.B2i32(f6 == f8) != 0 {
		goto dH
	}
	aB = b4
dI:
	le = m.G1
	if le == 0 {
		goto dJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	lp = m.G1
	if lp == 1 {
		e = b3
		f = ah
		g = dx
		h = u
		i = aW
		j = aA
		k = bi
		l = v
		o = aR
		p = at
		n = 5
		goto a
	}
	gd = gc
	goto aC
dB:
	kV = m.G2
	kW = m.G2
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	*(*int32)(unsafe.Add(a, uint32(kV))) = kX - 12
	kY = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(kY)))
	kZ = *(*int32)(unsafe.Add(a, uint32(dz)))
	k0 = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	k1 = *(*int32)(unsafe.Add(a, uint32(dz)+8))
	bj = kZ
	f4 = k0
	f5 = k1
	goto dC
dK:
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lh))) = 0
	li = m.G2
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(li))) = lk + 4
	ll = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = bj
	*(*int32)(unsafe.Add(a, uint32(dC)+4)) = b4
	*(*int32)(unsafe.Add(a, uint32(dC)+8)) = b5
	lm = m.G2
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(lm))) = lo + 12
	gc = 0
	goto x
dD:
	k3 = m.G2
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(k3))) = k5 - 4
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	f6 = k8
	goto dE
dF:
	f7 = bj >> 31
	la = *(*int32)(unsafe.Add(a, _consts[84]))
	b4 = la
	b5 = f7 ^ bj - f7
	goto dG
dH:
	dA = 1
	m.StepsLeft = b - 1
	lc = Fn1604(m, b4, dA, dA)
	a = m.M
	b = m.StepsLeft
	ld = m.G1
	if ld == dA {
		goto dK
	}
	aB = lc
	goto dI
dJ:
	dB = *(*int32)(unsafe.Add(a, uint32(aB)))
	if dB&16384 != 0 {
		goto dL
	}
	lf = *(*int32)(unsafe.Add(a, uint32(aB+16)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = b5
	ga = dB
	gb = 1
dM:
	*(*int32)(unsafe.Add(a, uint32(aB+12))) = gb
	if bj < 0 {
		goto dN
	}
dO:
	gc = aB
	goto x
dL:
	f9 = dB&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(aB))) = f9
	ga = f9
	gb = b5
	goto dM
dN:
	*(*int32)(unsafe.Add(a, uint32(aB))) = ga & -8193
	goto dO
aD:
	*(*int32)(unsafe.Add(a, uint32(t))) = dD
	*(*int32)(unsafe.Add(a, uint32(t+4))) = ah
	lr = int32(*(*uint16)(unsafe.Add(a, uint32(c)+224)))
	ge = 9
	ls = int32(*(*uint16)(unsafe.Add(a, uint32(c)+216)))
	lt = int32(*(*uint16)(unsafe.Add(a, uint32(c)+192)))
	gf = lt & 63
	gg = t + 20
	lu = int32(*(*uint16)(unsafe.Add(a, uint32(gg))))
	lv = lr<<(uint(ge)%32)&1536 | (ls<<6&448 | (gf | lu&63488))
	*(*uint16)(unsafe.Add(a, uint32(gg))) = uint16(lv)
	lw = *(*int32)(unsafe.Add(a, uint32(c)+200))
	lx = *(*int32)(unsafe.Add(a, uint32(c)+204))
	ly = *(*int32)(unsafe.Add(a, uint32(c)+208))
	gh = t + 16
	lz = *(*int32)(unsafe.Add(a, uint32(gh)))
	lA = *(*int32)(unsafe.Add(a, uint32(c)+196))
	gi = lA << 23 & 528482304
	gj = gi | (lw<<18&8126464 | (lx<<13&253952 | ((ly<<(uint(ge)%32)+512)&7680 | lz&-536870912)))
	lB = *(*int32)(unsafe.Add(a, uint32(c)+220))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj | (lB+1)&511
	gk = *(*int32)(unsafe.Add(a, uint32(c)+148))
	bk = gk
	b6 = base.B2i32(gk+1073741824 < 0)
	dE = gj
	dF = gf
	b7 = gi
	goto aE
aG:
	dG = 0
	lE = m.G1
	if lE == 2 {
		goto dP
	}
	bl = bk
	gm = dG
	gn = dG
dQ:
	lM = m.G1
	if lM == 2 {
		goto dR
	}
	gp = dG
dS:
	lT = m.G1
	if lT == 0 {
		goto dT
	}
	b8 = gm
	b9 = gn
dU:
	lV = m.G1
	gr = 0
	if base.B2i32(lV == gr)|base.B2i32(gp == gr) != 0 {
		goto dV
	}
	aC = b8
dW:
	lY = m.G1
	if lY == 0 {
		goto dX
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	mb = m.G1
	if mb == 1 {
		e = bk
		f = b6
		g = dE
		h = u
		i = dF
		j = aA
		k = b7
		l = v
		o = aR
		p = at
		n = 6
		goto a
	}
	gw = gv
	goto aH
dP:
	lF = m.G2
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(lF))) = lH - 12
	lI = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(lI)))
	lJ = *(*int32)(unsafe.Add(a, uint32(dH)))
	lK = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	lL = *(*int32)(unsafe.Add(a, uint32(dH)+8))
	bl = lJ
	gm = lK
	gn = lL
	goto dQ
dY:
	l2 = m.G2
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	l4 = m.G2
	l5 = m.G2
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = l6 + 4
	l7 = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = bl
	*(*int32)(unsafe.Add(a, uint32(dK)+4)) = b8
	*(*int32)(unsafe.Add(a, uint32(dK)+8)) = b9
	l8 = m.G2
	l9 = m.G2
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	*(*int32)(unsafe.Add(a, uint32(l8))) = ma + 12
	gv = 0
	goto y
dR:
	lN = m.G2
	lO = m.G2
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	*(*int32)(unsafe.Add(a, uint32(lN))) = lP - 4
	lQ = m.G2
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	gp = lS
	goto dS
dT:
	gq = bl >> 31
	lU = *(*int32)(unsafe.Add(a, _consts[84]))
	b8 = lU
	b9 = gq ^ bl - gq
	goto dU
dV:
	dI = 1
	m.StepsLeft = b - 1
	lW = Fn1604(m, b8, dI, dI)
	a = m.M
	b = m.StepsLeft
	lX = m.G1
	if lX == dI {
		goto dY
	}
	aC = lW
	goto dW
dX:
	dJ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if dJ&16384 != 0 {
		goto dZ
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(aC+16)))
	*(*int32)(unsafe.Add(a, uint32(lZ))) = b9
	gt = dJ
	gu = 1
d0:
	*(*int32)(unsafe.Add(a, uint32(aC+12))) = gu
	if bl < 0 {
		goto d1
	}
d2:
	gv = aC
	goto y
dZ:
	gs = dJ&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(aC))) = gs
	gt = gs
	gu = b9
	goto d0
d1:
	*(*int32)(unsafe.Add(a, uint32(aC))) = gt & -8193
	goto d2
aI:
	*(*int32)(unsafe.Add(a, uint32(t+8))) = dL
	md = *(*int32)(unsafe.Add(a, uint32(c)+132))
	*(*int32)(unsafe.Add(a, uint32(t+12))) = md
	jd = b7
	goto dd
aJ:
	jn = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = jn
	cb = c + 72
	q = 0
	au = jn
	goto aK
aL:
	m.StepsLeft = b - 1
	mg = Fn6575(m, cb, t)
	a = m.M
	b = m.StepsLeft
	mh = m.G1
	if mh == 1 {
		e = r
		f = cb
		g = ca
		h = u
		i = D
		j = E
		k = q
		l = v
		o = au
		p = s
		n = 7
		goto a
	}
	dO = mg
	goto aM
aN:
	if dO == 0 {
		fA = q
		goto w
	}
	gx = *(*int32)(unsafe.Add(a, uint32(t)))
	z = gx
	dP = base.B2i32(gx&1 == 0)
	goto aO
aP:
	if dP != 0 {
		cc = base.B2i32(z == 0)
		goto aQ
	}
	gy = base.B2i32(3833 <= z)
	if 3833 <= z {
		F = z
		gF = gy
		goto a4
	}
	eZ = z
	e0 = gy
	e1 = u
	e2 = D
	e3 = E
	a6 = v
	bf = au
	goto v
aR:
	if cc != 0 {
		ai = z
		ce = cc
		goto g
	}
	gz = z & 2
	if gz != 0 {
		ai = z
		ce = gz
		goto g
	}
	gA = *(*int32)(unsafe.Add(a, uint32(z)))
	gB = base.B2i32(gA&31 != 10)
	if gA&31 != 10 {
		ai = z
		ce = gB
		goto g
	}
	cd = gB
	goto aS
aT:
	m.StepsLeft = b - 1
	mm = Fn1653(m, z, 3833)
	a = m.M
	b = m.StepsLeft
	mn = m.G1
	if mn == 1 {
		e = r
		f = z
		g = cd
		h = u
		i = D
		j = E
		k = q
		l = v
		o = au
		p = s
		n = 8
		goto a
	}
	dQ = mm
	goto aU
aW:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 3833
	cf = c - -64
	goto aX
aY:
	gC = 1
	m.StepsLeft = b - 1
	mr = Fn6978(m, ai, 135, gC, cf)
	a = m.M
	b = m.StepsLeft
	ms = m.G1
	if ms == gC {
		e = r
		f = ai
		g = cf
		h = u
		i = D
		j = E
		k = q
		l = v
		o = au
		p = s
		n = 9
		goto a
	}
	cg = mr
	goto aZ
a0:
	m.StepsLeft = b - 1
	mu = Fn1615(m, cg, ai, 3833)
	a = m.M
	b = m.StepsLeft
	mv = m.G1
	if mv == 1 {
		e = r
		f = ai
		g = cg
		h = u
		i = D
		j = E
		k = q
		l = v
		o = au
		p = s
		n = 10
		goto a
	}
	gD = mu
	goto a1
a2:
	mx = base.B2i32(ch < 0)
	if ch < 0 {
		eZ = mx
		e0 = dR
		e1 = u
		e2 = D
		e3 = E
		a6 = v
		bf = au
		goto v
	}
	my = *(*int32)(unsafe.Add(a, uint32(t)))
	gE = my
	goto a3
a5:
	t3 = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = t3
	t4 = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = t4
	jo = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = jo
	dS = base.B2i32(F&1 == 0)
	bd = jo
	goto a6
a7:
	if dS != 0 {
		ci = base.B2i32(F == 0)
		goto a8
	}
	gG = 1
	gH = base.I32_rem_s(F>>(uint(gG)%32), int32(400))
	dT = gH << (uint(gG) % 32)
	gI = dT + 800
	if gH < 0 {
		goto d3
	}
	gJ = dT
d4:
	aD = gJ | 1
	dV = dT
	cm = gI
	goto s
d3:
	gJ = gI
	goto d4
a9:
	if ci != 0 {
		aX = F
		ck = ci
		goto h
	}
	gK = F & 2
	if gK != 0 {
		aX = F
		ck = gK
		goto h
	}
	gL = *(*int32)(unsafe.Add(a, uint32(F)))
	gM = base.B2i32(gL&31 != 10)
	if gL&31 != 10 {
		aX = F
		ck = gM
		goto h
	}
	cj = gM
	goto ba
bb:
	m.StepsLeft = b - 1
	mD = Fn1672(m, F, 801)
	a = m.M
	b = m.StepsLeft
	mE = m.G1
	if mE == 1 {
		e = r
		f = F
		g = cj
		h = u
		i = D
		j = E
		k = q
		l = v
		o = bd
		p = s
		n = 11
		goto a
	}
	dU = mD
	goto bc
bd:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 801
	cl = c + 48
	goto be
bf:
	gN = 1
	m.StepsLeft = b - 1
	mI = Fn6978(m, aX, 37, gN, cl)
	a = m.M
	b = m.StepsLeft
	mJ = m.G1
	if mJ == gN {
		e = r
		f = aX
		g = cl
		h = u
		i = D
		j = E
		k = q
		l = v
		o = bd
		p = s
		n = 12
		goto a
	}
	gO = mI
	goto bg
bh:
	cn = dV
	goto bi
bj:
	mM = m.G1
	if base.B2i32(mM == 0)|base.B2i32(d == 13) != 0 {
		goto d5
	}
	gP = cn
d6:
	aY = gP
	goto bk
d5:
	m.StepsLeft = b - 1
	mN = Fn4254(m, aD)
	a = m.M
	b = m.StepsLeft
	mO = m.G1
	if mO == 1 {
		e = r
		f = aD
		g = cn
		h = u
		i = cm
		j = E
		k = q
		l = v
		o = bd
		p = s
		n = 13
		goto a
	}
	gP = mN
	goto d6
bl:
	gQ = *(*int32)(unsafe.Add(a, uint32(t+16)))
	co = int32(uint32(gQ)>>9) & 15
	gR = 12
	mQ = base.I32_div_s(14-co, gR)
	gS = mQ & 255
	cp = aY - gS + 4800
	mR = base.I32_div_s(cp, int32(4))
	mS = base.I32_div_s(cp, int32(-100))
	dW = cp*365 + mR + mS
	mT = base.I32_div_s(base.I32_extend16_s((co+gS*gR)*153-457), int32(5))
	dX = base.I32_extend16_s(mT + 1)
	mU = base.I32_div_s(cp, int32(400))
	mV = base.I32_rem_s(dX+(dW+mU)+2, int32(7))
	if gQ&7680 != 1024 {
		dY = dX
		dZ = dW
		goto z
	}
	gT = 0
	if aY < gT {
		goto d7
	}
	cq = aY
d8:
	if cq&3 != 0 {
		dY = dX
		dZ = dW
		goto z
	}
	gU = 18010560
	gV = 100
	bm = base.I32_div_u_s(cq, gV)
	cr = bm * gV
	if cr != cq {
		d0 = bm
		cs = gU
		d1 = cr
		goto A
	}
	if bm&3 == 0 {
		d0 = bm
		cs = gU
		d1 = cr
		goto A
	}
	dY = bm
	dZ = cr
z:
	d0 = dY
	cs = co*28 + 18010564
	d1 = dZ
A:
	mW = *(*int32)(unsafe.Add(a, uint32(cs+mV<<2)))
	gW = 1
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = mW<<(uint(gW)%32) | gW
	ct = c + 152
	bn = c + 160
	w = d0
	bo = cs
	bp = co
	x = d1
	goto bm
d7:
	cq = gT - aY
	goto d8
bn:
	m.StepsLeft = b - 1
	Fn6641(m, ct, bn)
	a = m.M
	b = m.StepsLeft
	mY = m.G1
	if mY == 1 {
		e = r
		f = ct
		g = bn
		h = w
		i = bo
		j = bp
		k = q
		l = x
		o = bd
		p = s
		n = 14
		goto a
	}
	goto bo
bp:
	jp = *(*int64)(unsafe.Add(a, uint32(c)+152))
	cu = base.B2i32(jp&1 == 0)
	dj = jp
	goto bq
br:
	if cu != 0 {
		g9 = cu
		fF = dj
		goto bv
	}
	dk = dj >> 1
	gX = base.B2i32(2147483647 < uint64(dk+1073741824))
	if gX != 0 {
		d2 = gX
		bL = dk
		goto bs
	}
	gY = 1
	aE = base.I32_wrap_i64(dk)<<(uint(gY)%32) | gY
	R = dk
	goto t
bt:
	gZ = 0
	m2 = m.G1
	if m2 == 2 {
		goto d9
	}
	aS = bL
	g0 = gZ
	jq = 0
ea:
	m8 = m.G1
	if m8 == 2 {
		goto eb
	}
	g1 = gZ
ec:
	nf = m.G1
	if nf == 0 {
		goto ed
	}
	cv = g0
	av = jq
ee:
	nh = m.G1
	g3 = 0
	if base.B2i32(nh == g3)|base.B2i32(g1 == g3) != 0 {
		goto ef
	}
	V = cv
eg:
	nk = m.G1
	if nk == 0 {
		goto eh
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	nw = m.G1
	if nw == 1 {
		e = r
		f = d2
		g = bn
		h = w
		i = bo
		j = bp
		k = q
		l = x
		o = bL
		p = s
		n = 15
		goto a
	}
	d6 = d5
	goto bu
d9:
	m3 = m.G2
	m4 = m.G2
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	*(*int32)(unsafe.Add(a, uint32(m3))) = m5 - 20
	m6 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(m6)))
	t5 = *(*int64)(unsafe.Add(a, uint32(d3)))
	t6 = *(*int64)(unsafe.Add(a, uint32(d3)+12))
	m7 = *(*int32)(unsafe.Add(a, uint32(d3)+8))
	aS = t5
	g0 = m7
	jq = t6
	goto ea
ei:
	nn = m.G2
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	*(*int32)(unsafe.Add(a, uint32(no))) = 0
	np = m.G2
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(np))) = nr + 4
	ns = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(ns)))
	*(*int64)(unsafe.Add(a, uint32(d4))) = aS
	*(*int32)(unsafe.Add(a, uint32(d4)+8)) = cv
	*(*int64)(unsafe.Add(a, uint32(d4)+12)) = av
	nt = m.G2
	nu = m.G2
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	*(*int32)(unsafe.Add(a, uint32(nt))) = nv + 20
	d5 = 0
	goto k
eb:
	m9 = m.G2
	na = m.G2
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	*(*int32)(unsafe.Add(a, uint32(m9))) = nb - 4
	nc = m.G2
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	g1 = ne
	goto ec
ed:
	if !(uint64(aS+1073741824) <= 2147483647) {
		jr = aS >> 63
		ng = *(*int32)(unsafe.Add(a, _consts[84]))
		cv = ng
		av = jr ^ aS - jr
		goto ee
	}
	g2 = 1
	d5 = base.I32_wrap_i64(aS)<<(uint(g2)%32) | g2
	goto k
ef:
	g4 = 1
	m.StepsLeft = b - 1
	ni = Fn1604(m, cv, 2, g4)
	a = m.M
	b = m.StepsLeft
	nj = m.G1
	if nj == g4 {
		goto ei
	}
	V = ni
	goto eg
eh:
	g5 = *(*int32)(unsafe.Add(a, uint32(V)))
	if g5&16384 != 0 {
		goto ej
	}
	nl = *(*int32)(unsafe.Add(a, uint32(V+16)))
	*(*int64)(unsafe.Add(a, uint32(nl))) = av
	if 4294967296 <= uint64(av) {
		goto ek
	}
	g8 = base.B2i32(base.I32_wrap_i64(av) != 0)
el:
	*(*int32)(unsafe.Add(a, uint32(V+12))) = g8
em:
	if aS < 0 {
		goto en
	}
eo:
	d5 = V
	goto k
ej:
	*(*int64)(unsafe.Add(a, uint32(V+12))) = av
	if base.I32_wrap_i64(av) != 0 {
		goto ep
	}
	g6 = 0
eq:
	if 4294967296 <= uint64(av) {
		goto er
	}
	g7 = g6
es:
	*(*int32)(unsafe.Add(a, uint32(V))) = g5&-16744449 | g7
	goto em
ep:
	g6 = 32768
	goto eq
er:
	g7 = 65536
	goto es
ek:
	g8 = 2
	goto el
en:
	nm = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = nm & -8193
	goto eo
bw:
	ha = g9
	goto bx
by:
	cw = bn
	goto bz
bA:
	if cw != 0 {
		he = cw
		hf = bo
		hg = bp
		goto B
	}
	d7 = aE >> 1
	hb = 1000000000
	cx = base.I32_div_s(d7, hb)
	cy = cx * hb
	hc = base.B2i32(d7 != cy)
	if d7 != cy {
		he = hc
		hf = cy
		hg = cx
		goto B
	}
	hd = 1
	hq = hc
	P = cy
	aZ = cx
	N = cx<<(uint(hd)%32) | hd
	goto bE
B:
	d8 = he
	d9 = hf
	ea = hg
	goto bB
bC:
	eb = 0
	nC = m.G1
	if nC == 2 {
		goto et
	}
	L = aE
	aj = 2000000001
	hh = eb
	hi = eb
eu:
	nL = m.G1
	if nL == 2 {
		goto ev
	}
	bq = eb
ew:
	nS = m.G1
	if nS == 0 {
		goto ex
	}
	cA = hh
	cB = hi
ey:
	nU = m.G1
	if nU == 0 {
		goto ez
	}
	ed = cA
eA:
	nV = m.G1
	hm = 0
	if base.B2i32(nV == hm)|base.B2i32(bq == hm) != 0 {
		goto eB
	}
	ee = aj
eC:
	nY = m.G1
	if nY == 0 {
		ei = ee
		goto C
	}
	O = ee
	cC = ed
l:
	nZ = m.G1
	if nZ != 0 {
		goto eD
	}
	br = base.B2i32(O == 0)
eE:
	n0 = m.G1
	if n0 == 0 {
		goto eF
	}
	cD = O
eG:
	n2 = m.G1
	if base.B2i32(n2 == 0)|base.B2i32(bq == 1) != 0 {
		goto eH
	}
	eg = cD
eI:
	n5 = m.G1
	if n5 == 0 {
		ei = eg
		goto C
	}
	aF = eg
m:
	n6 = m.G1
	if base.B2i32(n6 == 0)|base.B2i32(bq == 2) != 0 {
		goto eJ
	}
	eh = L
eK:
	n9 = m.G1
	if base.B2i32(n9 == 0)|base.B2i32(bq == 3) != 0 {
		goto eL
	}
	hn = aF
eM:
	ei = hn
C:
	oc = m.G1
	if oc == 0 {
		goto eN
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	om = m.G1
	if om == 1 {
		e = r
		f = aE
		g = d8
		h = w
		i = d9
		j = ea
		k = q
		l = x
		o = R
		p = s
		n = 16
		goto a
	}
	hp = ho
	goto bD
et:
	nD = m.G2
	nE = m.G2
	nF = *(*int32)(unsafe.Add(a, uint32(nE)))
	*(*int32)(unsafe.Add(a, uint32(nD))) = nF - 16
	nG = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(nG)))
	nH = *(*int32)(unsafe.Add(a, uint32(cz)))
	nI = *(*int32)(unsafe.Add(a, uint32(cz)+8))
	nJ = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	nK = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	L = nH
	aj = nK
	hh = nI
	hi = nJ
	goto eu
f:
	od = m.G2
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	*(*int32)(unsafe.Add(a, uint32(oe))) = cH
	of = m.G2
	og = m.G2
	oh = *(*int32)(unsafe.Add(a, uint32(og)))
	*(*int32)(unsafe.Add(a, uint32(of))) = oh + 4
	oi = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(oi)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cE
	*(*int32)(unsafe.Add(a, uint32(cI)+4)) = cF
	*(*int32)(unsafe.Add(a, uint32(cI)+8)) = cG
	*(*int32)(unsafe.Add(a, uint32(cI)+12)) = cB
	oj = m.G2
	ok = m.G2
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	*(*int32)(unsafe.Add(a, uint32(oj))) = ol + 16
	ho = 0
	goto D
ev:
	nM = m.G2
	nN = m.G2
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	*(*int32)(unsafe.Add(a, uint32(nM))) = nO - 4
	nP = m.G2
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	bq = nR
	goto ew
ex:
	nT = m.G0
	ec = nT - 16
	m.G0 = ec
	*(*int32)(unsafe.Add(a, uint32(ec)+12)) = aj
	cA = base.B2i32(L == 0)
	cB = ec
	goto ey
ez:
	if cA != 0 {
		O = aj
		cC = cA
		goto l
	}
	hj = L & 3
	if hj != 0 {
		O = aj
		cC = hj
		goto l
	}
	hk = *(*int32)(unsafe.Add(a, uint32(L)))
	hl = base.B2i32(hk&31 != 14)
	if hk&31 != 14 {
		O = aj
		cC = hl
		goto l
	}
	ed = hl
	goto eA
eB:
	m.StepsLeft = b - 1
	nW = Fn1856(m, L, aj)
	a = m.M
	b = m.StepsLeft
	nX = m.G1
	if nX == 1 {
		cE = L
		cF = aj
		cG = ed
		cH = 0
		goto f
	}
	ee = nW
	goto eC
eD:
	br = cC
	goto eE
eF:
	if br != 0 {
		aF = O
		goto m
	}
	if O&3 != 0 {
		aF = O
		goto m
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(O)))
	if n1&31 != 4 {
		aF = O
		goto m
	}
	cD = cB + 12
	goto eG
eH:
	ef = 1
	m.StepsLeft = b - 1
	n3 = Fn7065(m, L, 3729, ef, cD)
	a = m.M
	b = m.StepsLeft
	n4 = m.G1
	if n4 == ef {
		cE = L
		cF = cD
		cG = br
		cH = ef
		goto f
	}
	eg = n3
	goto eI
eJ:
	m.StepsLeft = b - 1
	n7 = Fn4445(m, L, 15, 16837676, 16821339)
	a = m.M
	b = m.StepsLeft
	n8 = m.G1
	if n8 == 1 {
		cE = L
		cF = aF
		cG = br
		cH = 2
		goto f
	}
	eh = n7
	goto eK
eL:
	m.StepsLeft = b - 1
	oa = Fn5233(m, eh, aF)
	a = m.M
	b = m.StepsLeft
	ob = m.G1
	if ob == 1 {
		cE = eh
		cF = aF
		cG = br
		cH = 3
		goto f
	}
	hn = oa
	goto eM
eN:
	m.G0 = cB + 16
	ho = ei
	goto D
bF:
	ej = hq
	goto bG
bH:
	if ej != 0 {
		A = N
		goto n
	}
	if N&3 != 0 {
		A = N
		goto n
	}
	op = *(*int32)(unsafe.Add(a, uint32(N)))
	if op&31 != 15 {
		A = N
		goto n
	}
	hr = *(*int32)(unsafe.Add(a, uint32(N+16)))
	oq = base.B2i32(hr != 3)
	if hr != 3 {
		Q = N
		Y = oq
		Z = P
		af = R
		goto b
	}
	or = *(*int32)(unsafe.Add(a, uint32(N+12)))
	A = or
n:
	hs = 0
	ht = base.B2i32(A&1 == hs)
	if ht == hs {
		goto eO
	}
	os = base.B2i32(A == 0)
	if A == 0 {
		Q = A
		Y = os
		Z = P
		af = R
		goto b
	}
	hu = A & 2
	if hu != 0 {
		Q = A
		Y = hu
		Z = P
		af = R
		goto b
	}
	hv = *(*int32)(unsafe.Add(a, uint32(A)))
	hw = base.B2i32(hv&31 != 10)
	if hv&31 != 10 {
		Q = A
		Y = hw
		Z = P
		af = R
		goto b
	}
	B = A
	ek = hw
	goto bI
eO:
	bv = A
	a3 = ht
	aI = P
	aw = base.I64_extend_i32_s(A)
	goto e
bJ:
	el = 0
	ou = m.G1
	if ou == 2 {
		goto eP
	}
	cJ = B
	a0 = el
	hx = el
eQ:
	oC = m.G1
	if oC == 2 {
		goto eR
	}
	hy = el
eS:
	oJ = m.G1
	if oJ == 0 {
		goto eT
	}
	a1 = hx
eU:
	oL = m.G1
	hA = 0
	if base.B2i32(oL == hA)|base.B2i32(hy == hA) != 0 {
		goto eV
	}
	ak = cJ
eW:
	oO = m.G1
	if oO == 0 {
		goto eX
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	o2 = m.G1
	if o2 == 1 {
		e = r
		f = B
		g = ek
		h = w
		i = P
		j = aZ
		k = q
		l = x
		o = R
		p = s
		n = 17
		goto a
	}
	cL = hH
	goto bK
eP:
	ov = m.G2
	ow = m.G2
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	*(*int32)(unsafe.Add(a, uint32(ov))) = ox - 12
	oy = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(oy)))
	oz = *(*int32)(unsafe.Add(a, uint32(em)))
	oA = *(*int32)(unsafe.Add(a, uint32(em)+8))
	oB = *(*int32)(unsafe.Add(a, uint32(em)+4))
	cJ = oz
	a0 = oB
	hx = oA
	goto eQ
eY:
	oT = m.G2
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	*(*int32)(unsafe.Add(a, uint32(oU))) = 0
	oV = m.G2
	oW = m.G2
	oX = *(*int32)(unsafe.Add(a, uint32(oW)))
	*(*int32)(unsafe.Add(a, uint32(oV))) = oX + 4
	oY = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(oY)))
	*(*int32)(unsafe.Add(a, uint32(es))) = cJ
	*(*int32)(unsafe.Add(a, uint32(es)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(es)+8)) = a1
	oZ = m.G2
	o0 = m.G2
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	*(*int32)(unsafe.Add(a, uint32(oZ))) = o1 + 12
	hH = 0
	goto E
eR:
	oD = m.G2
	oE = m.G2
	oF = *(*int32)(unsafe.Add(a, uint32(oE)))
	*(*int32)(unsafe.Add(a, uint32(oD))) = oF - 4
	oG = m.G2
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	oI = *(*int32)(unsafe.Add(a, uint32(oH)))
	hy = oI
	goto eS
eT:
	oK = m.G0
	hz = oK - 16
	m.G0 = hz
	a1 = hz
	goto eU
eV:
	m.StepsLeft = b - 1
	oM = Fn4451(m, cJ)
	a = m.M
	b = m.StepsLeft
	oN = m.G1
	if oN == 1 {
		goto eY
	}
	ak = oM
	goto eW
eX:
	if ak&1 != 0 {
		goto eZ
	}
	hC = *(*int32)(unsafe.Add(a, uint32(ak)))
	if hC&16384 == 0 {
		goto e0
	}
	en = ak + 12
	hD = int32(uint32(hC)>>15) & 511
e1:
	cK = en
	eo = hD<<2 + en
e2:
	bs = eo
	ep = cK - eo
e3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bs) <= uint32(cK) {
		goto e4
	}
	hE = 4
	hF = bs - hE
	oR = *(*int32)(unsafe.Add(a, uint32(hF)))
	if oR == 0 {
		bs = hF
		ep = ep + hE
		goto e3
	}
e4:
	if bs == cK {
		goto e5
	}
	oS = *(*int32)(unsafe.Add(a, uint32(bs-4)))
	hG = base.I32_clz(oS)
	if a0 != 0 {
		goto e6
	}
e7:
	er = 0 - (ep + int32(uint32(hG)>>3))
F:
	m.G0 = a1 + 16
	hH = er
	goto E
eZ:
	hB = ak >> 31
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = ak>>1 ^ hB - hB
	cK = a1 + 12
	eo = a1 + 16
	goto e2
e0:
	oP = *(*int32)(unsafe.Add(a, uint32(ak+16)))
	oQ = *(*int32)(unsafe.Add(a, uint32(ak+12)))
	en = oP
	hD = oQ
	goto e1
e5:
	eq = 0
	if a0 == eq {
		er = eq
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = 0
	er = eq
	goto F
e6:
	*(*int32)(unsafe.Add(a, uint32(a0))) = hG & 7
	goto e7
bL:
	o4 = base.B2i32(8 < uint32(cL))
	if 8 < uint32(cL) {
		Q = B
		Y = o4
		Z = P
		af = R
		goto b
	}
	cM = c + 192
	bM = 1
	goto bM
bN:
	bt = 0
	o6 = m.G1
	if o6 == 2 {
		goto e8
	}
	bu = B
	et = cM
	eu = 1
	ev = 8
	ew = bt
	ex = 64
	hI = bt
	ey = bt
	ez = bt
e9:
	pk = m.G1
	if pk == 2 {
		goto fa
	}
	eA = bt
fb:
	pr = m.G1
	if pr == 0 {
		goto fc
	}
	al = hI
fd:
	pt = m.G1
	hJ = 0
	if base.B2i32(pt == hJ)|base.B2i32(eA == hJ) != 0 {
		goto fe
	}
	eC = bu
ff:
	pw = m.G1
	if pw == 0 {
		goto fg
	}
	cN = eC
	eJ = ey
	eK = ez
fh:
	pz = m.G1
	if base.B2i32(pz == 0)|base.B2i32(eA == 1) != 0 {
		goto fi
	}
	hO = cN
fj:
	pC = m.G1
	if pC == 0 {
		goto fk
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	pM = m.G1
	if pM == 1 {
		e = r
		f = B
		g = cM
		h = w
		i = P
		j = aZ
		k = q
		l = x
		o = bM
		p = s
		n = 18
		goto a
	}
	a2 = hT
	goto bO
e8:
	o7 = m.G2
	o8 = m.G2
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)))
	*(*int32)(unsafe.Add(a, uint32(o7))) = o9 - 36
	pa = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(pa)))
	pb = *(*int32)(unsafe.Add(a, uint32(W)))
	pc = *(*int32)(unsafe.Add(a, uint32(W)+8))
	pd = *(*int32)(unsafe.Add(a, uint32(W)+12))
	pe = *(*int32)(unsafe.Add(a, uint32(W)+16))
	pf = *(*int32)(unsafe.Add(a, uint32(W)+20))
	pg = *(*int32)(unsafe.Add(a, uint32(W)+24))
	ph = *(*int32)(unsafe.Add(a, uint32(W)+28))
	pi = *(*int32)(unsafe.Add(a, uint32(W)+32))
	pj = *(*int32)(unsafe.Add(a, uint32(W)+4))
	bu = pb
	et = pj
	eu = pc
	ev = pd
	ew = pe
	ex = pf
	hI = pg
	ey = ph
	ez = pi
	goto e9
H:
	pD = m.G2
	pE = *(*int32)(unsafe.Add(a, uint32(pD)))
	*(*int32)(unsafe.Add(a, uint32(pE))) = hS
	pF = m.G2
	pG = m.G2
	pH = *(*int32)(unsafe.Add(a, uint32(pG)))
	*(*int32)(unsafe.Add(a, uint32(pF))) = pH + 4
	pI = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(pI)))
	*(*int32)(unsafe.Add(a, uint32(X))) = hP
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = et
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = eu
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = ev
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = ew
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = ex
	*(*int32)(unsafe.Add(a, uint32(X)+24)) = al
	*(*int32)(unsafe.Add(a, uint32(X)+28)) = hQ
	*(*int32)(unsafe.Add(a, uint32(X)+32)) = hR
	pJ = m.G2
	pK = m.G2
	pL = *(*int32)(unsafe.Add(a, uint32(pK)))
	*(*int32)(unsafe.Add(a, uint32(pJ))) = pL + 36
	hT = 0
	goto G
fa:
	pl = m.G2
	pm = m.G2
	pn = *(*int32)(unsafe.Add(a, uint32(pm)))
	*(*int32)(unsafe.Add(a, uint32(pl))) = pn - 4
	po = m.G2
	pp = *(*int32)(unsafe.Add(a, uint32(po)))
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	eA = pq
	goto fb
fc:
	ps = m.G0
	eB = ps - 16
	m.G0 = eB
	*(*int32)(unsafe.Add(a, uint32(eB)+12)) = bu
	al = eB
	goto fd
fe:
	m.StepsLeft = b - 1
	pu = Fn4451(m, bu)
	a = m.M
	b = m.StepsLeft
	pv = m.G1
	if pv == 1 {
		hP = bu
		hQ = ey
		hR = ez
		hS = 0
		goto H
	}
	eC = pu
	goto ff
fg:
	hK = al + 12
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = hK
	*(*int32)(unsafe.Add(a, uint32(hK))) = eC
	hL = 1
	aG = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if aG&hL != 0 {
		goto fl
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aG)))
	if eE&8192 != 0 {
		goto fm
	}
	eF = -1
fn:
	if eE&16384 == 0 {
		goto fo
	}
	eG = int32(uint32(eE)>>15) & 511
	eH = eF
	eI = aG + 12
I:
	cN = eI
	eJ = eG
	eK = eH
	goto fh
fl:
	hM = 1
	eD = aG >> 31
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = aG>>(uint(hM)%32) ^ eD - eD
	eG = hL
	eH = eD | hM
	eI = al + 8
	goto I
fm:
	eF = 1
	goto fn
fo:
	px = *(*int32)(unsafe.Add(a, uint32(aG+12)))
	py = *(*int32)(unsafe.Add(a, uint32(aG+16)))
	eG = px
	eH = eF
	eI = py
	goto I
fi:
	m.StepsLeft = b - 1
	pA = Fn1624(m, eK, cN, eJ, et, eu, ev, ew, ex)
	a = m.M
	b = m.StepsLeft
	hN = 1
	pB = m.G1
	if pB == hN {
		hP = cN
		hQ = eJ
		hR = eK
		hS = hN
		goto H
	}
	hO = pA
	goto fj
fk:
	m.G0 = al + 16
	hT = hO
	goto G
bP:
	aH = a2 + 1
	switch aH {
	case 0:
		goto fp
	case 1:
		bv = B
		a3 = a2
		aI = aH
		aw = bM
		goto e
	default:
	}
	pO = base.B2i32(a2 != 1)
	if a2 != 1 {
		Q = B
		Y = pO
		Z = aH
		af = bM
		goto b
	}
	dm = *(*int64)(unsafe.Add(a, uint32(c)+192))
	hV = base.B2i32(4611686018427387903 < uint64(dm))
	if 4611686018427387903 < uint64(dm) {
		Q = B
		Y = hV
		Z = aH
		af = dm
		goto b
	}
	jt = 1
	bv = B
	a3 = hV
	aI = aH
	aw = dm<<(uint(jt)%64) | jt
	goto e
fp:
	dl = *(*int64)(unsafe.Add(a, uint32(c)+192))
	hU = base.B2i32(4611686018427387904 < uint64(dl))
	if 4611686018427387904 < uint64(dl) {
		Q = B
		Y = hU
		Z = aH
		af = dl
		goto b
	}
	js = 1
	bv = B
	a3 = hU
	aI = aH
	aw = js - dl<<(uint(js)%64)
	goto e
bQ:
	ju = af
	goto bR
bS:
	cO = bv
	goto bT
bU:
	if cO != 0 {
		h8 = cO
		fG = aw
		goto bY
	}
	dn = aw >> 1
	hW = base.B2i32(2147483647 < uint64(dn+1073741824))
	if hW != 0 {
		eL = hW
		bN = dn
		goto bV
	}
	hX = 1
	aJ = base.I32_wrap_i64(dn)<<(uint(hX)%32) | hX
	do = dn
	goto u
bW:
	hY = 0
	pT = m.G1
	if pT == 2 {
		goto fq
	}
	aT = bN
	hZ = hY
	jv = 0
fr:
	pZ = m.G1
	if pZ == 2 {
		goto fs
	}
	h0 = hY
ft:
	p6 = m.G1
	if p6 == 0 {
		goto fu
	}
	cP = hZ
	ax = jv
fv:
	p8 = m.G1
	h2 = 0
	if base.B2i32(p8 == h2)|base.B2i32(h0 == h2) != 0 {
		goto fw
	}
	aa = cP
fx:
	qb = m.G1
	if qb == 0 {
		goto fy
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	qn = m.G1
	if qn == 1 {
		e = r
		f = eL
		g = a3
		h = w
		i = aI
		j = aZ
		k = q
		l = x
		o = bN
		p = s
		n = 19
		goto a
	}
	eP = eO
	goto bX
fq:
	pU = m.G2
	pV = m.G2
	pW = *(*int32)(unsafe.Add(a, uint32(pV)))
	*(*int32)(unsafe.Add(a, uint32(pU))) = pW - 20
	pX = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(pX)))
	t7 = *(*int64)(unsafe.Add(a, uint32(eM)))
	t8 = *(*int64)(unsafe.Add(a, uint32(eM)+12))
	pY = *(*int32)(unsafe.Add(a, uint32(eM)+8))
	aT = t7
	hZ = pY
	jv = t8
	goto fr
fz:
	qe = m.G2
	qf = *(*int32)(unsafe.Add(a, uint32(qe)))
	*(*int32)(unsafe.Add(a, uint32(qf))) = 0
	qg = m.G2
	qh = m.G2
	qi = *(*int32)(unsafe.Add(a, uint32(qh)))
	*(*int32)(unsafe.Add(a, uint32(qg))) = qi + 4
	qj = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(qj)))
	*(*int64)(unsafe.Add(a, uint32(eN))) = aT
	*(*int32)(unsafe.Add(a, uint32(eN)+8)) = cP
	*(*int64)(unsafe.Add(a, uint32(eN)+12)) = ax
	qk = m.G2
	ql = m.G2
	qm = *(*int32)(unsafe.Add(a, uint32(ql)))
	*(*int32)(unsafe.Add(a, uint32(qk))) = qm + 20
	eO = 0
	goto o
fs:
	p0 = m.G2
	p1 = m.G2
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)))
	*(*int32)(unsafe.Add(a, uint32(p0))) = p2 - 4
	p3 = m.G2
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)))
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)))
	h0 = p5
	goto ft
fu:
	if !(uint64(aT+1073741824) <= 2147483647) {
		jw = aT >> 63
		p7 = *(*int32)(unsafe.Add(a, _consts[84]))
		cP = p7
		ax = jw ^ aT - jw
		goto fv
	}
	h1 = 1
	eO = base.I32_wrap_i64(aT)<<(uint(h1)%32) | h1
	goto o
fw:
	h3 = 1
	m.StepsLeft = b - 1
	p9 = Fn1604(m, cP, 2, h3)
	a = m.M
	b = m.StepsLeft
	qa = m.G1
	if qa == h3 {
		goto fz
	}
	aa = p9
	goto fx
fy:
	h4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if h4&16384 != 0 {
		goto fA
	}
	qc = *(*int32)(unsafe.Add(a, uint32(aa+16)))
	*(*int64)(unsafe.Add(a, uint32(qc))) = ax
	if 4294967296 <= uint64(ax) {
		goto fB
	}
	h7 = base.B2i32(base.I32_wrap_i64(ax) != 0)
fC:
	*(*int32)(unsafe.Add(a, uint32(aa+12))) = h7
fD:
	if aT < 0 {
		goto fE
	}
fF:
	eO = aa
	goto o
fA:
	*(*int64)(unsafe.Add(a, uint32(aa+12))) = ax
	if base.I32_wrap_i64(ax) != 0 {
		goto fG
	}
	h5 = 0
fH:
	if 4294967296 <= uint64(ax) {
		goto fI
	}
	h6 = h5
fJ:
	*(*int32)(unsafe.Add(a, uint32(aa))) = h4&-16744449 | h6
	goto fD
fG:
	h5 = 32768
	goto fH
fI:
	h6 = 65536
	goto fJ
fB:
	h7 = 2
	goto fC
fE:
	qd = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = qd & -8193
	goto fF
bZ:
	h9 = h8
	goto b0
b1:
	cQ = a3
	goto b2
b3:
	ia = aJ >> 1
	ib = ia
	bO = base.I64_extend_i32_s(ia)
	goto b6
b4:
	m.StepsLeft = b - 1
	t9 = Fn4281(m, aJ)
	a = m.M
	b = m.StepsLeft
	qt = m.G1
	if qt == 1 {
		e = r
		f = aJ
		g = cQ
		h = w
		i = aI
		j = aZ
		k = q
		l = x
		o = do
		p = s
		n = 20
		goto a
	}
	jx = t9
	goto b5
b7:
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = bO
	qv = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = qv
	cR = c + 184
	aK = c + 192
	aL = c + 136
	am = c + 120
	goto b8
b9:
	m.StepsLeft = b - 1
	qx = Fn6676(m, cR, aK, aL, am)
	a = m.M
	b = m.StepsLeft
	qy = m.G1
	if qy == 1 {
		e = r
		f = cR
		g = aK
		h = w
		i = aL
		j = am
		k = q
		l = x
		o = bO
		p = s
		n = 21
		goto a
	}
	eQ = qx
	goto ca
cb:
	if eQ == 0 {
		jy = *(*int64)(unsafe.Add(a, _consts[86]))
		bw = base.B2i32(jy == 0)
		dp = jy
		goto cc
	}
	qA = *(*int32)(unsafe.Add(a, uint32(c)+136))
	ic = 1
	qB = *(*int32)(unsafe.Add(a, uint32(c)+120))
	qC = *(*int32)(unsafe.Add(a, uint32(c)+224))
	y = qA<<(uint(ic)%32) | ic
	c2 = aK
	c3 = w
	ab = qB
	ac = qC
	H = x
	ag = bO
	goto i
cd:
	qE = *(*int32)(unsafe.Add(a, _consts[87]))
	iu = bw
	eX = aK
	eY = qE
	fH = dp
	goto cs
ce:
	cS = 0
	qG = m.G1
	if qG == 2 {
		goto fK
	}
	cT = cS
	id = cS
	ie = cS
fL:
	qO = m.G1
	if qO == 2 {
		goto fM
	}
	ig = cS
fN:
	qV = m.G1
	if qV == 0 {
		goto fO
	}
	eS = id
	cV = ie
fP:
	qX = m.G1
	ih = 0
	if base.B2i32(qX == ih)|base.B2i32(ig == ih) != 0 {
		goto fQ
	}
fR:
	q0 = m.G1
	if q0 == 0 {
		goto fS
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	ra = m.G1
	if ra == 1 {
		e = r
		f = bw
		g = aK
		h = w
		i = aL
		j = am
		k = q
		l = x
		o = dp
		p = s
		n = 22
		goto a
	}
	be = jA
	goto cf
fK:
	qH = m.G2
	qI = m.G2
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)))
	*(*int32)(unsafe.Add(a, uint32(qH))) = qJ - 12
	qK = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(qK)))
	qL = *(*int32)(unsafe.Add(a, uint32(eR)))
	qM = *(*int32)(unsafe.Add(a, uint32(eR)+4))
	qN = *(*int32)(unsafe.Add(a, uint32(eR)+8))
	cT = qL
	id = qN
	ie = qM
	goto fL
fT:
	q1 = m.G2
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)))
	*(*int32)(unsafe.Add(a, uint32(q2))) = ii
	q3 = m.G2
	q4 = m.G2
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)))
	*(*int32)(unsafe.Add(a, uint32(q3))) = q5 + 4
	q6 = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(q6)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = cT
	*(*int32)(unsafe.Add(a, uint32(eT)+4)) = cV
	*(*int32)(unsafe.Add(a, uint32(eT)+8)) = eS
	q7 = m.G2
	q8 = m.G2
	q9 = *(*int32)(unsafe.Add(a, uint32(q8)))
	*(*int32)(unsafe.Add(a, uint32(q7))) = q9 + 12
	jA = 0
	goto J
fM:
	qP = m.G2
	qQ = m.G2
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	*(*int32)(unsafe.Add(a, uint32(qP))) = qR - 4
	qS = m.G2
	qT = *(*int32)(unsafe.Add(a, uint32(qS)))
	qU = *(*int32)(unsafe.Add(a, uint32(qT)))
	ig = qU
	goto fN
fO:
	qW = m.G0
	cU = qW - 16
	m.G0 = cU
	*(*int64)(unsafe.Add(a, uint32(cU)+8)) = 0
	eS = cU + 8
	cV = cU
	goto fP
fQ:
	ii = 0
	m.StepsLeft = b - 1
	qY = Fn8059(m, ii, 1000000000, eS)
	a = m.M
	b = m.StepsLeft
	qZ = m.G1
	if qZ == 1 {
		goto fT
	}
	goto fR
fS:
	ua = *(*int64)(unsafe.Add(a, uint32(cV)+8))
	jz = base.I64_div_u_s(ua, int64(1000000000))
	if cT != 0 {
		goto fU
	}
fV:
	m.G0 = cV + 16
	jA = jz
	goto J
fU:
	*(*int64)(unsafe.Add(a, uint32(cT))) = jz
	goto fV
cg:
	*(*int64)(unsafe.Add(a, _consts[86])) = be
	cW = c + 192
	a4 = c + 148
	goto ch
ci:
	m.StepsLeft = b - 1
	rd = Fn6676(m, 18654728, cW, 18654736, a4)
	a = m.M
	b = m.StepsLeft
	re = m.G1
	if re == 1 {
		e = r
		f = cW
		g = a4
		h = w
		i = aL
		j = am
		k = q
		l = x
		o = be
		p = s
		n = 23
		goto a
	}
	ij = rd
	goto cj
ck:
	rg = *(*int32)(unsafe.Add(a, uint32(c)+224))
	*(*int32)(unsafe.Add(a, _consts[88])) = rg
	rh = *(*int32)(unsafe.Add(a, uint32(c)+148))
	bx = rh
	goto cl
cm:
	m.StepsLeft = b - 1
	rj = Fn5880(m, bx)
	a = m.M
	b = m.StepsLeft
	rk = m.G1
	if rk == 1 {
		e = r
		f = bx
		g = a4
		h = w
		i = aL
		j = am
		k = q
		l = x
		o = be
		p = s
		n = 24
		goto a
	}
	G = rj
	goto cn
co:
	rm = m.G1
	if rm == 2 {
		goto fW
	}
	ik = 0
fX:
	rt = m.G1
	if rt == 0 {
		goto fY
	}
fZ:
	rC = m.G1
	is = 0
	if base.B2i32(rC == is)|base.B2i32(ik == is) != 0 {
		goto f0
	}
f1:
	rE = m.G1
	if rE == 0 {
		goto f2
	}
K:
	rK = m.G1
	if rK == 1 {
		e = r
		f = bx
		g = a4
		h = w
		i = G
		j = am
		k = q
		l = x
		o = be
		p = s
		n = 25
		goto a
	}
	goto cp
f3:
	rF = m.G2
	rG = *(*int32)(unsafe.Add(a, uint32(rF)))
	*(*int32)(unsafe.Add(a, uint32(rG))) = it
	rH = m.G2
	rI = m.G2
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)))
	*(*int32)(unsafe.Add(a, uint32(rH))) = rJ + 4
	goto K
fW:
	rn = m.G2
	ro = m.G2
	rp = *(*int32)(unsafe.Add(a, uint32(ro)))
	*(*int32)(unsafe.Add(a, uint32(rn))) = rp - 4
	rq = m.G2
	rr = *(*int32)(unsafe.Add(a, uint32(rq)))
	rs = *(*int32)(unsafe.Add(a, uint32(rr)))
	ik = rs
	goto fX
fY:
	ru = m.G0
	a5 = ru - 16
	m.G0 = a5
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = G
	if G == 0 {
		goto p
	}
	if G&3 != 0 {
		goto p
	}
	il = *(*int32)(unsafe.Add(a, uint32(G)))
	if il&30 != 2 {
		goto L
	}
	if il&4096 != 0 {
		goto p
	}
	rv = *(*int32)(unsafe.Add(a, uint32(G)))
	by = rv
f4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	im = by | 4096
	if im == by {
		goto L
	}
	cX = *(*int32)(unsafe.Add(a, uint32(G)))
	if by == cX {
		goto f5
	}
	in = cX
f6:
	*(*int32)(unsafe.Add(a, uint32(G))) = in
	if by != cX {
		by = cX
		goto f4
	}
L:
	io = *(*int32)(unsafe.Add(a, _consts[41]))
	if io == 0 {
		goto f7
	}
	an = io
f8:
	cY = *(*int32)(unsafe.Add(a, uint32(an+132)))
	ry = *(*int32)(unsafe.Add(a, uint32(an+136)))
	if cY != ry {
		goto f9
	}
	iq = an + 128
	rA = *(*int32)(unsafe.Add(a, uint32(iq)))
	if cY != 0 {
		goto ga
	}
	eU = 64
gb:
	m.StepsLeft = b - 1
	eV = Fn8212(m, rA, eU<<2)
	a = m.M
	b = m.StepsLeft
	if eV == 0 {
		goto fZ
	}
	*(*int32)(unsafe.Add(a, uint32(an+136))) = eU
	*(*int32)(unsafe.Add(a, uint32(iq))) = eV
	rB = *(*int32)(unsafe.Add(a, uint32(an+132)))
	eW = rB
	ir = eV
gc:
	*(*int32)(unsafe.Add(a, uint32(an+132))) = eW + 1
	*(*int32)(unsafe.Add(a, uint32(ir+eW<<2))) = G
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = a5 + 8
p:
	m.G0 = a5 + 16
	goto K
f5:
	in = im
	goto f6
f7:
	ip = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = ip
	rw = *(*int32)(unsafe.Add(a, uint32(ip+28)))
	rx = *(*int32)(unsafe.Add(a, uint32(rw+12)))
	an = rx
	goto f8
f9:
	rz = *(*int32)(unsafe.Add(a, uint32(an+128)))
	eW = cY
	ir = rz
	goto gc
ga:
	eU = cY << 1
	goto gb
f0:
	it = 0
	m.StepsLeft = b - 1
	Fn2365(m, 16778590, it)
	a = m.M
	b = m.StepsLeft
	rD = m.G1
	if rD == 1 {
		goto f3
	}
	goto f1
f2:
	base.Wasm_trap_unreachable()
	for {
	}
cq:
	*(*int32)(unsafe.Add(a, _consts[87])) = G
	goto cr
ct:
	rN = *(*int32)(unsafe.Add(a, _consts[89]))
	iv = 1
	rO = *(*int32)(unsafe.Add(a, _consts[88]))
	y = rN<<(uint(iv)%32) | iv
	c2 = eX
	c3 = w
	ab = eY
	ac = rO
	H = x
	ag = fH
	goto i
cu:
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = -11700288000
	rQ = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = rQ
	cZ = c + 184
	bz = c + 192
	bA = c + 120
	bB = c + 136
	bC = 0
	goto cv
cw:
	m.StepsLeft = b - 1
	rS = Fn6676(m, cZ, bz, bB, bA)
	a = m.M
	b = m.StepsLeft
	rT = m.G1
	if rT == 1 {
		e = r
		f = cZ
		g = bz
		h = bA
		i = bB
		j = bC
		k = q
		l = a6
		o = bf
		p = s
		n = 26
		goto a
	}
	e4 = rS
	goto cx
cy:
	e5 = e4
	goto cz
cA:
	if e5 != 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+184)) = 0
		c0 = c + 184
		bD = c + 192
		bE = c + 120
		c1 = c + 136
		goto cB
	}
	rW = *(*int32)(unsafe.Add(a, uint32(c)+136))
	iw = 1
	iz = bz
	iA = bA
	iB = bB
	iC = rW<<(uint(iw)%32) | iw
	goto cH
cC:
	m.StepsLeft = b - 1
	rY = Fn6676(m, c0, bD, c1, bE)
	a = m.M
	b = m.StepsLeft
	rZ = m.G1
	if rZ == 1 {
		e = r
		f = c0
		g = bD
		h = bE
		i = c1
		j = bC
		k = q
		l = a6
		o = bf
		p = s
		n = 27
		goto a
	}
	e6 = rY
	goto cD
cE:
	iy = e6
	goto cG
cF:
	r1 = *(*int32)(unsafe.Add(a, uint32(c)+120))
	y = 1
	c2 = bD
	c3 = bE
	ab = r1
	ac = bC
	H = a6
	ag = bf
	goto i
cI:
	r4 = *(*int32)(unsafe.Add(a, uint32(c)+224))
	r5 = *(*int32)(unsafe.Add(a, uint32(c)+120))
	iD = r5
	iE = r4
	goto cJ
cK:
	e7 = y
	e8 = y & 3
	goto cL
cM:
	if e8 != 0 {
		aM = e7
		goto M
	}
	iF = *(*int32)(unsafe.Add(a, uint32(y)))
	r8 = base.B2i32(iF&31 != 15)
	if iF&31 != 15 {
		aM = y
		goto M
	}
	r9 = *(*int32)(unsafe.Add(a, uint32(y+16)))
	iG = base.B2i32(r9 == 3)
	if iG == 0 {
		goto gd
	}
	sa = *(*int32)(unsafe.Add(a, uint32(y+12)))
	aM = sa
M:
	iH = 0
	iI = base.B2i32(aM&1 == iH)
	if iI == iH {
		goto ge
	}
	I = aM
	c4 = base.B2i32(aM == 0)
	goto cN
gd:
	ba = iG
	bb = r8
	bc = H
	S = base.I64_extend_i32_u(y)
	goto d
ge:
	ba = aM
	bb = iI
	bc = H
	S = base.I64_extend_i32_s(aM)
	goto d
cO:
	if c4 != 0 {
		aq = c4
		ar = H
		ay = ag
		goto c
	}
	iJ = I & 2
	if iJ != 0 {
		aq = iJ
		ar = H
		ay = ag
		goto c
	}
	iK = *(*int32)(unsafe.Add(a, uint32(I)))
	iL = base.B2i32(iK&31 != 10)
	if iK&31 != 10 {
		aq = iL
		ar = H
		ay = ag
		goto c
	}
	e9 = iL
	goto cP
cQ:
	fa = 0
	sd = m.G1
	if sd == 2 {
		goto gf
	}
	c5 = I
	a7 = fa
	iM = fa
gg:
	sl = m.G1
	if sl == 2 {
		goto gh
	}
	iN = fa
gi:
	ss = m.G1
	if ss == 0 {
		goto gj
	}
	a8 = iM
gk:
	su = m.G1
	iP = 0
	if base.B2i32(su == iP)|base.B2i32(iN == iP) != 0 {
		goto gl
	}
	ao = c5
gm:
	sx = m.G1
	if sx == 0 {
		goto gn
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	sL = m.G1
	if sL == 1 {
		e = r
		f = y
		g = I
		h = e9
		i = ab
		j = ac
		k = q
		l = H
		o = ag
		p = s
		n = 28
		goto a
	}
	c7 = iW
	goto cR
gf:
	se = m.G2
	sf = m.G2
	sg = *(*int32)(unsafe.Add(a, uint32(sf)))
	*(*int32)(unsafe.Add(a, uint32(se))) = sg - 12
	sh = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(sh)))
	si = *(*int32)(unsafe.Add(a, uint32(fb)))
	sj = *(*int32)(unsafe.Add(a, uint32(fb)+8))
	sk = *(*int32)(unsafe.Add(a, uint32(fb)+4))
	c5 = si
	a7 = sk
	iM = sj
	goto gg
gp:
	sC = m.G2
	sD = *(*int32)(unsafe.Add(a, uint32(sC)))
	*(*int32)(unsafe.Add(a, uint32(sD))) = 0
	sE = m.G2
	sF = m.G2
	sG = *(*int32)(unsafe.Add(a, uint32(sF)))
	*(*int32)(unsafe.Add(a, uint32(sE))) = sG + 4
	sH = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(sH)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = c5
	*(*int32)(unsafe.Add(a, uint32(fh)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(fh)+8)) = a8
	sI = m.G2
	sJ = m.G2
	sK = *(*int32)(unsafe.Add(a, uint32(sJ)))
	*(*int32)(unsafe.Add(a, uint32(sI))) = sK + 12
	iW = 0
	goto N
gh:
	sm = m.G2
	sn = m.G2
	so = *(*int32)(unsafe.Add(a, uint32(sn)))
	*(*int32)(unsafe.Add(a, uint32(sm))) = so - 4
	sp = m.G2
	sq = *(*int32)(unsafe.Add(a, uint32(sp)))
	sr = *(*int32)(unsafe.Add(a, uint32(sq)))
	iN = sr
	goto gi
gj:
	st = m.G0
	iO = st - 16
	m.G0 = iO
	a8 = iO
	goto gk
gl:
	m.StepsLeft = b - 1
	sv = Fn4451(m, c5)
	a = m.M
	b = m.StepsLeft
	sw = m.G1
	if sw == 1 {
		goto gp
	}
	ao = sv
	goto gm
gn:
	if ao&1 != 0 {
		goto gq
	}
	iR = *(*int32)(unsafe.Add(a, uint32(ao)))
	if iR&16384 == 0 {
		goto gr
	}
	fc = ao + 12
	iS = int32(uint32(iR)>>15) & 511
gs:
	c6 = fc
	fd = iS<<2 + fc
gt:
	bF = fd
	fe = c6 - fd
gu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bF) <= uint32(c6) {
		goto gv
	}
	iT = 4
	iU = bF - iT
	sA = *(*int32)(unsafe.Add(a, uint32(iU)))
	if sA == 0 {
		bF = iU
		fe = fe + iT
		goto gu
	}
gv:
	if bF == c6 {
		goto gw
	}
	sB = *(*int32)(unsafe.Add(a, uint32(bF-4)))
	iV = base.I32_clz(sB)
	if a7 != 0 {
		goto gx
	}
gy:
	fg = 0 - (fe + int32(uint32(iV)>>3))
O:
	m.G0 = a8 + 16
	iW = fg
	goto N
gq:
	iQ = ao >> 31
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = ao>>1 ^ iQ - iQ
	c6 = a8 + 12
	fd = a8 + 16
	goto gt
gr:
	sy = *(*int32)(unsafe.Add(a, uint32(ao+16)))
	sz = *(*int32)(unsafe.Add(a, uint32(ao+12)))
	fc = sy
	iS = sz
	goto gs
gw:
	ff = 0
	if a7 == ff {
		fg = ff
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = 0
	fg = ff
	goto O
gx:
	*(*int32)(unsafe.Add(a, uint32(a7))) = iV & 7
	goto gy
cS:
	sN = base.B2i32(8 < uint32(c7))
	if 8 < uint32(c7) {
		aq = sN
		ar = H
		ay = ag
		goto c
	}
	c8 = c + 192
	bP = 1
	goto cT
cU:
	bG = 0
	sP = m.G1
	if sP == 2 {
		goto gz
	}
	bH = I
	fi = c8
	fj = 1
	fk = 8
	fl = bG
	fm = 64
	iX = bG
	fn = bG
	fo = bG
gA:
	s3 = m.G1
	if s3 == 2 {
		goto gB
	}
	fp = bG
gC:
	ta = m.G1
	if ta == 0 {
		goto gD
	}
	ap = iX
gE:
	tc = m.G1
	iY = 0
	if base.B2i32(tc == iY)|base.B2i32(fp == iY) != 0 {
		goto gF
	}
	fr = bH
gG:
	tf = m.G1
	if tf == 0 {
		goto gH
	}
	c9 = fr
	fy = fn
	fz = fo
gI:
	ti = m.G1
	if base.B2i32(ti == 0)|base.B2i32(fp == 1) != 0 {
		goto gJ
	}
	i3 = c9
gK:
	tl = m.G1
	if tl == 0 {
		goto gL
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	tv = m.G1
	if tv == 1 {
		e = r
		f = y
		g = I
		h = c8
		i = ab
		j = ac
		k = q
		l = H
		o = bP
		p = s
		n = 29
		goto a
	}
	a9 = i8
	goto cV
gz:
	sQ = m.G2
	sR = m.G2
	sS = *(*int32)(unsafe.Add(a, uint32(sR)))
	*(*int32)(unsafe.Add(a, uint32(sQ))) = sS - 36
	sT = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(sT)))
	sU = *(*int32)(unsafe.Add(a, uint32(ad)))
	sV = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	sW = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	sX = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	sY = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	sZ = *(*int32)(unsafe.Add(a, uint32(ad)+24))
	s0 = *(*int32)(unsafe.Add(a, uint32(ad)+28))
	s1 = *(*int32)(unsafe.Add(a, uint32(ad)+32))
	s2 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	bH = sU
	fi = s2
	fj = sV
	fk = sW
	fl = sX
	fm = sY
	iX = sZ
	fn = s0
	fo = s1
	goto gA
Q:
	tm = m.G2
	tn = *(*int32)(unsafe.Add(a, uint32(tm)))
	*(*int32)(unsafe.Add(a, uint32(tn))) = i7
	to = m.G2
	tp = m.G2
	tq = *(*int32)(unsafe.Add(a, uint32(tp)))
	*(*int32)(unsafe.Add(a, uint32(to))) = tq + 4
	tr = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(tr)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = i4
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = fi
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = fj
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = fk
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = fl
	*(*int32)(unsafe.Add(a, uint32(ae)+20)) = fm
	*(*int32)(unsafe.Add(a, uint32(ae)+24)) = ap
	*(*int32)(unsafe.Add(a, uint32(ae)+28)) = i5
	*(*int32)(unsafe.Add(a, uint32(ae)+32)) = i6
	ts = m.G2
	tt = m.G2
	tu = *(*int32)(unsafe.Add(a, uint32(tt)))
	*(*int32)(unsafe.Add(a, uint32(ts))) = tu + 36
	i8 = 0
	goto P
gB:
	s4 = m.G2
	s5 = m.G2
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)))
	*(*int32)(unsafe.Add(a, uint32(s4))) = s6 - 4
	s7 = m.G2
	s8 = *(*int32)(unsafe.Add(a, uint32(s7)))
	s9 = *(*int32)(unsafe.Add(a, uint32(s8)))
	fp = s9
	goto gC
gD:
	tb = m.G0
	fq = tb - 16
	m.G0 = fq
	*(*int32)(unsafe.Add(a, uint32(fq)+12)) = bH
	ap = fq
	goto gE
gF:
	m.StepsLeft = b - 1
	td = Fn4451(m, bH)
	a = m.M
	b = m.StepsLeft
	te = m.G1
	if te == 1 {
		i4 = bH
		i5 = fn
		i6 = fo
		i7 = 0
		goto Q
	}
	fr = td
	goto gG
gH:
	iZ = ap + 12
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = iZ
	*(*int32)(unsafe.Add(a, uint32(iZ))) = fr
	i0 = 1
	aN = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	if aN&i0 != 0 {
		goto gM
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aN)))
	if ft&8192 != 0 {
		goto gN
	}
	fu = -1
gO:
	if ft&16384 == 0 {
		goto gP
	}
	fv = int32(uint32(ft)>>15) & 511
	fw = fu
	fx = aN + 12
R:
	c9 = fx
	fy = fv
	fz = fw
	goto gI
gM:
	i1 = 1
	fs = aN >> 31
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = aN>>(uint(i1)%32) ^ fs - fs
	fv = i0
	fw = fs | i1
	fx = ap + 8
	goto R
gN:
	fu = 1
	goto gO
gP:
	tg = *(*int32)(unsafe.Add(a, uint32(aN+12)))
	th = *(*int32)(unsafe.Add(a, uint32(aN+16)))
	fv = tg
	fw = fu
	fx = th
	goto R
gJ:
	m.StepsLeft = b - 1
	tj = Fn1624(m, fz, c9, fy, fi, fj, fk, fl, fm)
	a = m.M
	b = m.StepsLeft
	i2 = 1
	tk = m.G1
	if tk == i2 {
		i4 = c9
		i5 = fy
		i6 = fz
		i7 = i2
		goto Q
	}
	i3 = tj
	goto gK
gL:
	m.G0 = ap + 16
	i8 = i3
	goto P
cW:
	aO = a9 + 1
	switch aO {
	case 0:
		goto gQ
	case 1:
		ba = I
		bb = a9
		bc = aO
		S = bP
		goto d
	default:
	}
	tx = base.B2i32(a9 != 1)
	if a9 != 1 {
		aq = tx
		ar = aO
		ay = bP
		goto c
	}
	dr = *(*int64)(unsafe.Add(a, uint32(c)+192))
	ja = base.B2i32(4611686018427387903 < uint64(dr))
	if 4611686018427387903 < uint64(dr) {
		aq = ja
		ar = aO
		ay = dr
		goto c
	}
	jC = 1
	ba = I
	bb = ja
	bc = aO
	S = dr<<(uint(jC)%64) | jC
	goto d
gQ:
	dq = *(*int64)(unsafe.Add(a, uint32(c)+192))
	i9 = base.B2i32(4611686018427387904 < uint64(dq))
	if 4611686018427387904 < uint64(dq) {
		aq = i9
		ar = aO
		ay = dq
		goto c
	}
	jB = 1
	ba = I
	bb = i9
	bc = aO
	S = jB - dq<<(uint(jB)%64)
	goto d
cX:
	jD = ay
	goto cY
cZ:
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = S
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = S
	jE = 2000000001
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = jE
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = jE
	da = c + 104
	db = c + 40
	bI = c + 32
	goto c0
c1:
	m.StepsLeft = b - 1
	Fn6564(m, da, db, bI)
	a = m.M
	b = m.StepsLeft
	tB = m.G1
	if tB == 1 {
		e = r
		f = y
		g = da
		h = db
		i = ab
		j = ac
		k = q
		l = bI
		o = S
		p = s
		n = 30
		goto a
	}
	goto c2
c3:
	ub = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ub
	uc = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = uc
	dc = c + 112
	dd = c + 24
	de = c + 16
	goto c4
c5:
	m.StepsLeft = b - 1
	Fn6565(m, dc, dd, de)
	a = m.M
	b = m.StepsLeft
	tE = m.G1
	if tE == 1 {
		e = dc
		f = y
		g = dd
		h = de
		i = ab
		j = ac
		k = q
		l = bI
		o = S
		p = s
		n = 31
		goto a
	}
	goto c6
c7:
	ud = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ud
	df = c + 8
	goto c8
c9:
	m.StepsLeft = b - 1
	tH = Fn6575(m, df, t)
	a = m.M
	b = m.StepsLeft
	tI = m.G1
	if tI == 1 {
		e = df
		f = y
		g = dd
		h = de
		i = ab
		j = ac
		k = q
		l = bI
		o = S
		p = s
		n = 32
		goto a
	}
	jb = tH
	goto da
db:
	if jb == 0 {
		fA = q
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(t+8))) = y
	*(*int32)(unsafe.Add(a, uint32(t+12))) = ab
	jc = t + 20
	tK = int32(*(*uint16)(unsafe.Add(a, uint32(jc))))
	tL = tK&63999 | ac<<9&1536
	*(*uint16)(unsafe.Add(a, uint32(jc))) = uint16(tL)
	goto dc
de:
	je = jd
	goto df
dg:
	m.G0 = c + 240
	m.StepsLeft = b
	return fA
}
func Fn7759(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var K, jg, jh, ji, jj, jk, H, jl, jm, jn, jo, jp, jq, jr, js, jt int32
	var ju, jv, jw, jx, jy, jz, jA, jB, jC, jD, jE, jF, c, bp, an, fJ int32
	var fK, fL, bB, fM, bC, af, bD, R, e, S, bq, L, N, O, P, f int32
	var g, jG, jH, jI, jJ, jK, jL, jM, j, jN, jO, fN, b, dE, jP, dF int32
	var dG, dH, cg, fO, ch, ci, cj, jQ, fP, jR, jS, dI, jT, br, fQ, dJ int32
	var dK, jU, aD, jV, jW, jX, jY, jZ, fR, fS, dL, aj, aE, ag, av, aF int32
	var j0, fT, j1, j2, j3, fU, j4, bE, h, j5, fV, dM, j6, j7, j8, fW int32
	var j9, fX, ka, kb, fY, ck, bF, fZ, dN, f0, kc, f1, f2, dO, f3, cl int32
	var cm, cn, co, kd, ke, kf, f4, f5, f6, f7, f8, f9, ga, dP, bG, dQ int32
	var kg, cp, kh, gb, gc, ki, gd, ge, dR, gf, gg, gh, gi, kj, cq, bH int32
	var bI, bJ, bK, cr, bL, bM, kk, dS, kl, km, kn, ko, kp, ao, kq, kr int32
	var ks, kt, ku, kv, kw, kx, ky, cs, dT, dU, dV, dW, dX, dY, gj, dZ int32
	var kz, kA, kB, kC, kD, kE, kF, gk, kG, gl, aG, gm, kH, kI, d0, gn int32
	var gp, ct, kJ, gq, kK, kL, gr, ak, kM, kN, kO, kP, kQ, kR, kS, kT int32
	var ap, kU, kV, kW, gs, kX, d1, kY, gt, gu, cu, gv, gw, gx, gy, gz int32
	var kZ, d2, gA, k0, gB, gC, gD, d3, gE, gF, gG, gH, gI, k1, gJ, gK int32
	var cv, cw, cx, cy, cz, d4, cA, cB, cC, k2, d5, k3, k4, k5, k6, k7 int32
	var aq, k8, k9, la, lb, lc, ld, le, lf, lg, cD, d6, d7, d8, d9, ea int32
	var eb, ec, gL, lh, li, lj, lk, ll, lm, ln, gM, lo, gN, aH, gO, lp int32
	var lq, ed, gP, gQ, cE, lr, gR, ls, lt, gS, al, lu, lv, lw, lx, ly int32
	var lz, lA, lB, ar, lC, lD, lE, gT, lF, gU, bN, ee, ef, eg, eh, cF int32
	var ei, ej, ek, lG, lH, lI, el, cG, cH, cI, aI, cJ, am, gV, k, lJ int32
	var gW, cK, aJ, lK, lL, lM, cL, lN, lO, gX, gY, gZ, lP, g0, g1, lQ int32
	var cM, cN, bO, bP, cO, lR, bQ, lS, lT, lU, lV, lW, bs, lX, lY, lZ int32
	var l3, l4, l5, cP, em, en, eo, g2, ep, l6, l7, l8, l9, ma, mb, mc int32
	var g3, md, g4, aK, g5, me, mf, eq, g6, g7, cQ, mg, g8, mh, mi, g9 int32
	var aL, mj, mk, ml, mm, mn, mo, mp, mq, bt, mr, ms, mt, ha, mu, er int32
	var mv, aa, cR, hb, ah, i, mw, mx, cS, my, mz, hc, hd, mA, es, mB int32
	var he, hf, mC, et, mD, eu, hg, mE, hh, hi, hj, hk, mF, hl, hm, cT int32
	var ev, aM, aN, aO, aP, mG, cU, mH, mI, cV, cW, cX, mJ, mK, ew, bR int32
	var bS, mL, mM, cY, mN, hn, cZ, mO, mP, mQ, ho, mR, mS, hp, c0, bT int32
	var hq, ex, hr, mT, hs, ht, ey, hu, bU, bV, bW, bX, mU, mV, mW, mX int32
	var J, ez, V, eA, T, c1, eB, eC, mY, ai, W, X, U, Y, Q, Z int32
	var hv, bY, bu, mZ, m0, bZ, hw, m1, hx, hy, b0, c2, hz, eD, hA, b1 int32
	var c3, c4, m2, m3, m4, eE, c5, b2, m5, m6, b3, m7, hB, m8, m9, na int32
	var c6, nb, hC, nc, hD, c7, nd, b4, c8, hE, eF, hF, c9, eG, eH, ne int32
	var nf, b5, as, ad, ab, ng, nh, bv, ni, nj, nk, nl, eI, nm, hG, nn int32
	var hH, da, no, np, nq, hI, nr, ns, hJ, db, b6, hK, eJ, hL, nt, hM int32
	var hN, eK, hO, dc, dd, de, df, nu, nv, nw, hP, hQ, hR, hS, hT, hU int32
	var hV, bw, nx, ny, hW, hX, dg, aQ, eL, nz, dh, b7, nA, nB, nC, eM int32
	var nD, hY, hZ, nE, di, dj, nF, nG, nH, dk, nI, nJ, h0, nK, nL, h1 int32
	var nM, h2, h3, h4, h5, h6, h7, ac, dl, h8, dm, nN, nO, b8, nP, eN int32
	var nQ, nR, eO, h9, ia, ib, ic, id, at, ie, aw, ax, ay, az, aA, ig int32
	var au, bx, aB, aR, eP, by, dn, aS, nS, nT, eQ, nU, ae, b9, nV, ih int32
	var nW, nX, nY, eR, nZ, ii, ij, ca, n0, ik, bz, cb, n1, do, n2, n3 int32
	var dp, dq, n4, n5, eS, eT, n6, n7, n8, n9, oa, ob, dr, cc, cd, oc int32
	var od, oe, ds, of, eU, eV, eW, og, il, oh, im, in, eX, io, eY, eZ int32
	var oi, ip, iq, dt, ir, is, it, iu, iv, iw, du, ce, dv, dw, dx, dy int32
	var cf, dz, dA, oj, ok, e0, ol, ix, iy, iz, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, om, on, oo, a8, a9, aC, ba int32
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, op, oq int32
	var dB, iA, or, dC, os, dD, e1, ot, iB, iC, iD, e2, iE, iF, iG, iH int32
	var iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, ou, e3 int32
	var e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj int32
	var fk, fl, fm, ov, iW, ow, ox, oy, oz, oA, oB, oC, iX, oD, oE, oF int32
	var oG, oH, oI, oJ, iY, oK, oL, bA, fn, oM, iZ, oN, oO, oP, oQ, oR int32
	var oS, oT, oU, i0, oV, oW, oX, oY, oZ, o0, o1, fo, fp, fq, fr, fs int32
	var ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, o2 int32
	var i1, o3, o4, o5, o6, o7, o8, o9, i2, pa, pb, pc, pd, pe, pf, pg int32
	var i3, ph, pi, fI, pj, i4, i5, pk, pl, pm, pn, po, pp, pq, pr, i6 int32
	var ps, pt, pu, pv, pw, px, py, l, n, o, p, q, r, s, t, u int32
	var v, w, x, y, z, A, B, C, D, E, F, G, pz, pA, pB, pC int32
	var pD, pE, I, pF, pG, pH int32
	var pI, pJ, i7, i8, pK, pL, pM, pN, pO, pP, pQ, pR, pS, pT, pU, pV int64
	var pW, pX, pY, pZ, p0, p1, p2, p3, p4, p5, p6, i9, ja, p7, jb, jc int64
	var p8, jd, p9, je, jf, qa, qb int64
	_, _ = oN, pk
	K = 0
	jg = m.G1
	if jg == 2 {
		goto t
	}
	c = l0
	bp = l1
	an = l2
	fJ = K
	fK = K
	fL = K
	bB = K
	fM = K
	bC = K
	af = K
	bD = K
	R = K
	e = K
	S = K
	bq = K
	L = K
	N = K
	O = K
	P = K
	f = K
	g = K
u:
	jG = m.G1
	if jG == 2 {
		goto v
	}
	j = K
w:
	jN = m.G1
	if jN == 0 {
		goto x
	}
	b = fJ
	dE = fL
y:
	jP = m.G1
	if jP|dE == 0 {
		goto z
	}
	ch = fK
	ci = dE
	cj = fM
A:
	jQ = m.G1
	fP = 0
	if base.B2i32(jQ == fP)|base.B2i32(j == fP) != 0 {
		goto B
	}
	dI = bp
C:
	jT = m.G1
	if jT == 0 {
		iD = c
		e2 = dI
		iE = an
		iF = ch
		iG = ci
		iH = bB
		iI = cj
		iJ = bC
		iK = af
		iL = bD
		iM = R
		iN = e
		iO = S
		iP = bq
		iQ = L
		iR = N
		iS = O
		iT = P
		iU = f
		iV = g
		goto D
	}
	br = dI
	fQ = ch
	dJ = ci
	dK = cj
E:
	jU = m.G1
	if jU == 0 {
		goto F
	}
	dL = fQ
	aj = dJ
	aE = bB
	ag = dK
	av = bC
	aF = bD
G:
	j0 = m.G1
	if base.B2i32(j0 == 0)|base.B2i32(j == 1) != 0 {
		goto H
	}
I:
	j2 = m.G1
	if j2 == 0 {
		goto J
	}
	bE = dL
	h = bq
K:
	j5 = m.G1
	if j5 == 0 {
		goto L
	}
	dM = br
M:
	j6 = m.G1
	if base.B2i32(j6 == 0)|base.B2i32(j == 2) != 0 {
		goto N
	}
O:
	j8 = m.G1
	if j8 == 0 {
		goto P
	}
	fX = dM
Q:
	ka = m.G1
	if ka == 0 {
		goto R
	}
	cl = fX
	cm = an
	cn = bE
	co = aj
S:
	kd = m.G1
	if base.B2i32(kd == 0)|base.B2i32(j == 3) != 0 {
		goto T
	}
U:
	kf = m.G1
	if kf == 0 {
		goto V
	}
	f7 = cl
	f8 = cm
	f9 = cn
W:
	ga = f7
	dP = f8
	bG = f9
	dQ = co
X:
	kg = m.G1
	if kg != 0 {
		goto Y
	}
	cp = base.B2i32(av != 96)
Z:
	kh = m.G1
	if kh == 0 {
		goto aa
	}
	cq = cp
	bH = dP
	bI = bG
	bJ = dQ
	bK = aE
	cr = ag
	bL = av
	bM = aF
ab:
	kk = m.G1
	if base.B2i32(kk == 0)|base.B2i32(j == 4) != 0 {
		goto ac
	}
	d1 = cq
ad:
	kY = m.G1
	if kY == 0 {
		bN = d1
		ee = bH
		ef = bI
		eg = bJ
		eh = bK
		cF = cr
		ei = bL
		ej = af
		ek = bM
		goto ae
	}
	gt = d1
	gu = bH
	cu = bI
	gv = bJ
	gw = bK
	gx = cr
	gy = bL
	gz = bM
af:
	kZ = m.G1
	if kZ == 0 {
		goto ag
	}
	cv = gt
	cw = gu
	cx = cu
	cy = gv
	cz = gw
	d4 = gx
	cA = gy
	cB = af
	cC = gz
ah:
	k2 = m.G1
	if base.B2i32(k2 == 0)|base.B2i32(j == 5) != 0 {
		goto ai
	}
	gU = cv
aj:
	bN = gU
	ee = cw
	ef = cx
	eg = cy
	eh = cz
	cF = d4
	ei = cA
	ej = cB
	ek = cC
ae:
	lG = m.G1
	if lG == 0 {
		goto ak
	}
	el = bN
	cG = ee
	cH = ef
	cI = eg
	aI = eh
	cJ = cF
	am = ei
	gV = ej
	k = ek
al:
	lJ = m.G1
	if lJ == 0 {
		goto am
	}
	cK = el
	aJ = gV
an:
	lK = m.G1
	if base.B2i32(lK == 0)|base.B2i32(j == 6) != 0 {
		goto ao
	}
	cL = cK
ap:
	lN = m.G1
	if lN == 0 {
		goto aq
	}
	cM = cL
	cN = cG
	bO = cH
	bP = cI
	cO = cJ
ar:
	lR = m.G1
	if base.B2i32(lR == 0)|base.B2i32(j == 7) != 0 {
		goto as
	}
	er = cM
at:
	mv = m.G1
	if mv == 0 {
		a8 = er
		a9 = cN
		aC = bO
		ba = bP
		bb = aI
		bc = cO
		bd = am
		be = aJ
		bf = k
		bg = R
		bh = e
		bi = S
		bj = L
		bk = N
		bl = O
		bm = P
		bn = f
		bo = g
		goto b
	}
	aa = er
	cR = cN
	hb = bO
	ah = bP
	i = cO
au:
	mw = m.G1
	if mw == 0 {
		goto av
	}
	cS = hb
aw:
	my = m.G1
	if my == 0 {
		goto ax
	}
	cT = cR
	ev = cS
	aM = aI
	aN = aJ
	aO = R
	aP = S
ay:
	mG = m.G1
	if mG == 0 {
		goto az
	}
	cV = cT
	cW = ev
	cX = am
aA:
	mJ = m.G1
	if base.B2i32(mJ == 0)|base.B2i32(j == 8) != 0 {
		goto aB
	}
aC:
	ew = cV
	bR = cW
	bS = cX
e:
	mL = m.G1
	if mL == 0 {
		goto aD
	}
	cY = ew
aE:
	mN = m.G1
	if mN == 0 {
		goto aF
	}
	cZ = cY
aG:
	mO = m.G1
	if base.B2i32(mO == 0)|base.B2i32(j == 9) != 0 {
		goto aH
	}
aI:
	mQ = m.G1
	if mQ == 0 {
		a8 = aa
		a9 = cZ
		aC = bR
		ba = ah
		bb = aM
		bc = i
		bd = bS
		be = aN
		bf = k
		bg = aO
		bh = e
		bi = aP
		bj = L
		bk = N
		bl = O
		bm = P
		bn = f
		bo = g
		goto b
	}
	ho = cZ
aJ:
	mR = m.G1
	if mR == 0 {
		goto aK
	}
	bU = ho
	bV = bR
	bW = ah
	bX = bS
aL:
	mU = m.G1
	if base.B2i32(mU == 0)|base.B2i32(j == 10) != 0 {
		goto aM
	}
aN:
	mW = m.G1
	if mW == 0 {
		goto aO
	}
	J = bU
	ez = bV
	V = bW
	eA = aM
	T = bX
	c1 = aN
	eB = aO
	eC = aP
f:
	mY = m.G1
	if mY == 0 {
		goto aP
	}
	ai = ez
	W = c1
	X = eB
	U = L
	Y = N
	Q = P
aQ:
	Z = aa
	hv = eA
	bY = eC
	bu = O
aR:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	mZ = m.G1
	m0 = m.G1
	if m0 != 0 {
		goto aS
	}
	bZ = base.B2i32(Z == 0)
aT:
	if bZ != 0 {
		goto aU
	}
	hw = 1
aV:
	if hw == 0 {
		b5 = Z
		as = bZ
		ad = bY
		ab = bu
		goto c
	}
	m1 = m.G1
	if m1 == 0 {
		goto aW
	}
	b1 = bZ
	c3 = bY
	c4 = bu
aX:
	m2 = m.G1
	if base.B2i32(m2 == 0)|base.B2i32(j == 11) != 0 {
		goto aY
	}
aZ:
	m4 = m.G1
	if m4 == 0 {
		b5 = Z
		as = b1
		ad = c3
		ab = c4
		goto c
	}
	eE = b1
	c5 = c3
	b2 = c4
g:
	m5 = m.G1
	if m5 == 0 {
		goto a0
	}
	b3 = eE
a1:
	m7 = m.G1
	if b3 != 0 {
		goto a2
	}
	hB = 1
a3:
	if hB == 0 {
		c7 = b3
		goto h
	}
	m8 = m.G1
	if base.B2i32(m8 == 0)|base.B2i32(j == 12) != 0 {
		goto a4
	}
	c6 = b3
a5:
	nb = m.G1
	if nb == 0 {
		goto a6
	}
	hD = c6
a7:
	c7 = hD
h:
	nd = m.G1
	if nd == 0 {
		goto a8
	}
	c9 = c7
	eG = c5
	eH = b2
a9:
	ne = m.G1
	if base.B2i32(ne == 0)|base.B2i32(j == 13) != 0 {
		goto ba
	}
bb:
	b5 = Z
	as = c9
	ad = eG
	ab = eH
c:
	ng = m.G1
	if ng == 0 {
		goto bc
	}
	bv = b5
bd:
	ni = m.G1
	if ni == 0 {
		goto be
	}
bf:
	nj = m.G1
	if base.B2i32(nj == 0)|base.B2i32(j == 14) != 0 {
		goto bg
	}
	eI = bv
bh:
	nm = m.G1
	if nm == 0 {
		Z = eI
		hv = as
		bY = ad
		bu = ab
		goto aR
	}
	hG = eI
bi:
	nn = m.G1
	if nn == 0 {
		goto bj
	}
	da = hG
bk:
	no = m.G1
	if base.B2i32(no == 0)|base.B2i32(j == 15) != 0 {
		goto bl
	}
bm:
	nq = m.G1
	if nq == 0 {
		hT = da
		hU = ai
		hV = V
		bw = as
		goto bn
	}
	hI = da
bo:
	nr = m.G1
	if nr == 0 {
		goto bp
	}
	dc = hI
	dd = ai
	de = V
	df = as
bq:
	nu = m.G1
	if base.B2i32(nu == 0)|base.B2i32(j == 16) != 0 {
		goto br
	}
bs:
	nw = m.G1
	if nw == 0 {
		goto bt
	}
	hR = dc
	hS = de
bu:
	hT = hR
	hU = dd
	hV = hS
	bw = df
bn:
	nx = m.G1
	if nx == 0 {
		goto bv
	}
	dg = hT
	aQ = hU
	eL = hV
bw:
	nz = m.G1
	if nz == 0 {
		goto bx
	}
	dh = dg
	b7 = eL
by:
	nA = m.G1
	if base.B2i32(nA == 0)|base.B2i32(j == 17) != 0 {
		goto bz
	}
	eM = dh
bA:
	nD = m.G1
	if nD == 0 {
		ac = eM
		dl = aQ
		h8 = b7
		dm = i
		goto bB
	}
	hY = eM
	hZ = b7
bC:
	nE = m.G1
	if nE == 0 {
		goto bD
	}
	di = hY
	dj = hZ
bE:
	nF = m.G1
	if base.B2i32(nF == 0)|base.B2i32(j == 18) != 0 {
		goto bF
	}
	dk = di
bG:
	nI = m.G1
	if nI == 0 {
		goto bH
	}
	h5 = aQ
	h6 = dj
	h7 = i
bI:
	ac = dk
	dl = h5
	h8 = h6
	dm = h7
bB:
	nN = m.G1
	if nN == 0 {
		goto bJ
	}
	b8 = h8
bK:
	nP = m.G1
	if nP == 0 {
		goto bL
	}
	ia = b8
	ib = bw
	ic = dm
	id = T
	at = k
	ie = X
	aw = ad
	ax = U
	ay = Y
	az = ab
	aA = f
bM:
	ig = dl
	au = ia
	bx = ib
	aB = ic
	aR = id
	eP = W
	by = ie
	dn = e
	aS = g
bN:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	nS = m.G1
	if nS == 0 {
		goto bO
	}
	ae = ig
	b9 = eP
bP:
	nV = m.G1
	if b9 != 0 {
		goto bQ
	}
	ih = 1
bR:
	if ih != 0 {
		goto bS
	}
	ij = b9
	ca = by
bT:
	n0 = m.G1
	if n0 == 0 {
		goto bU
	}
	bz = ij
	cb = dn
bV:
	n1 = m.G1
	if n1 == 0 {
		goto bW
	}
	do = bx
bX:
	n2 = m.G1
	if n2 == 0 {
		goto bY
	}
	dp = do
	dq = cb
bZ:
	n4 = m.G1
	if base.B2i32(n4 == 0)|base.B2i32(j == 20) != 0 {
		goto b0
	}
b1:
	eS = dp
	eT = dq
b2:
	n6 = m.G1
	if n6 == 0 {
		goto b3
	}
	dr = eS
	cc = eT
	cd = aS
b4:
	oc = m.G1
	if base.B2i32(oc == 0)|base.B2i32(j == 21) != 0 {
		goto b5
	}
	ds = dr
b6:
	of = m.G1
	if of|ds == 0 {
		eX = au
		io = ds
		eY = cc
		eZ = cd
		goto b7
	}
	eU = ds
	eV = cc
	eW = cd
i:
	og = m.G1
	if og == 0 {
		goto b8
	}
	im = au
	in = eV
b9:
	eX = im
	io = eU
	eY = in
	eZ = eW
b7:
	oi = m.G1
	if oi == 0 {
		goto ca
	}
	it = ae
	iu = io
	iv = aB
	iw = aR
cb:
	du = it
	ce = eX
	dv = iu
	dw = iv
	dx = iw
	dy = bz
	cf = ca
	dz = eY
	dA = eZ
cc:
	oj = m.G1
	if oj == 0 {
		goto cd
	}
	iy = du
	iz = ce
ce:
	aT = iy
	aU = iz
	aV = dv
	aW = dw
	aX = dx
	aY = dy
	aZ = at
	a0 = cf
	a1 = dz
	a2 = aw
	a3 = ax
	a4 = ay
	a5 = az
	a6 = aA
	a7 = dA
d:
	om = m.G1
	if om == 0 {
		goto cf
	}
cg:
	a8 = ac
	a9 = J
	aC = aT
	ba = aU
	bb = aV
	bc = aW
	bd = aX
	be = aY
	bf = aZ
	bg = a0
	bh = a1
	bi = a2
	bj = a3
	bk = a4
	bl = a5
	bm = Q
	bn = a6
	bo = a7
b:
	op = m.G1
	if op == 0 {
		goto ch
	}
	iB = c
	iC = aC
ci:
	iD = iB
	e2 = a8
	iE = a9
	iF = iC
	iG = ba
	iH = bb
	iI = bc
	iJ = bd
	iK = be
	iL = bf
	iM = bg
	iN = bh
	iO = bi
	iP = h
	iQ = bj
	iR = bk
	iS = bl
	iT = bm
	iU = bn
	iV = bo
D:
	ou = m.G1
	if ou == 0 {
		goto cj
	}
	e3 = iD
	e4 = e2
	e5 = iE
	e6 = iF
	e7 = iG
	e8 = iH
	e9 = iI
	fa = iJ
	fb = iK
	fc = iL
	fd = iM
	fe = iN
	ff = iO
	fg = iP
	fh = iQ
	fi = iR
	fj = iS
	fk = iT
	fl = iU
	fm = iV
ck:
	ov = m.G1
	if base.B2i32(ov == 0)|base.B2i32(j == 22) != 0 {
		goto cl
	}
cm:
	o1 = m.G1
	if o1 == 0 {
		goto cn
	}
	fo = e3
	fp = e4
	fq = e5
	fr = e6
	fs = e7
	ft = e8
	fu = e9
	fv = fa
	fw = fb
	fx = fc
	fy = fd
	fz = fe
	fA = ff
	fB = fg
	fC = fh
	fD = fi
	fE = fj
	fF = fk
	fG = fl
	fH = fm
j:
	o2 = m.G1
	if base.B2i32(o2 == 0)|base.B2i32(j == 23) != 0 {
		goto co
	}
cp:
	py = m.G1
	if py == 0 {
		goto cq
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	jh = m.G2
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = jj - 84
	jk = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(jk)))
	jl = *(*int32)(unsafe.Add(a, uint32(H)))
	jm = *(*int32)(unsafe.Add(a, uint32(H)+8))
	jn = *(*int32)(unsafe.Add(a, uint32(H)+12))
	jo = *(*int32)(unsafe.Add(a, uint32(H)+16))
	jp = *(*int32)(unsafe.Add(a, uint32(H)+20))
	jq = *(*int32)(unsafe.Add(a, uint32(H)+24))
	jr = *(*int32)(unsafe.Add(a, uint32(H)+28))
	js = *(*int32)(unsafe.Add(a, uint32(H)+32))
	jt = *(*int32)(unsafe.Add(a, uint32(H)+36))
	ju = *(*int32)(unsafe.Add(a, uint32(H)+40))
	jv = *(*int32)(unsafe.Add(a, uint32(H)+44))
	jw = *(*int32)(unsafe.Add(a, uint32(H)+48))
	jx = *(*int32)(unsafe.Add(a, uint32(H)+52))
	jy = *(*int32)(unsafe.Add(a, uint32(H)+56))
	jz = *(*int32)(unsafe.Add(a, uint32(H)+60))
	jA = *(*int32)(unsafe.Add(a, uint32(H)+64))
	jB = *(*int32)(unsafe.Add(a, uint32(H)+68))
	jC = *(*int32)(unsafe.Add(a, uint32(H)+72))
	jD = *(*int32)(unsafe.Add(a, uint32(H)+76))
	jE = *(*int32)(unsafe.Add(a, uint32(H)+80))
	jF = *(*int32)(unsafe.Add(a, uint32(H)+4))
	c = jl
	bp = jF
	an = jm
	fJ = jn
	fK = jo
	fL = jp
	bB = jq
	fM = jr
	bC = js
	af = jt
	bD = ju
	R = jv
	e = jw
	S = jx
	bq = jy
	L = jz
	N = jA
	O = jB
	P = jC
	f = jD
	g = jE
	goto u
a:
	pz = m.G2
	pA = *(*int32)(unsafe.Add(a, uint32(pz)))
	*(*int32)(unsafe.Add(a, uint32(pA))) = G
	pB = m.G2
	pC = m.G2
	pD = *(*int32)(unsafe.Add(a, uint32(pC)))
	*(*int32)(unsafe.Add(a, uint32(pB))) = pD + 4
	pE = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(pE)))
	*(*int32)(unsafe.Add(a, uint32(I))) = l
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(I)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(I)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(I)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(I)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(I)+44)) = w
	*(*int32)(unsafe.Add(a, uint32(I)+48)) = x
	*(*int32)(unsafe.Add(a, uint32(I)+52)) = y
	*(*int32)(unsafe.Add(a, uint32(I)+56)) = z
	*(*int32)(unsafe.Add(a, uint32(I)+60)) = A
	*(*int32)(unsafe.Add(a, uint32(I)+64)) = B
	*(*int32)(unsafe.Add(a, uint32(I)+68)) = C
	*(*int32)(unsafe.Add(a, uint32(I)+72)) = D
	*(*int32)(unsafe.Add(a, uint32(I)+76)) = E
	*(*int32)(unsafe.Add(a, uint32(I)+80)) = F
	pF = m.G2
	pG = m.G2
	pH = *(*int32)(unsafe.Add(a, uint32(pG)))
	*(*int32)(unsafe.Add(a, uint32(pF))) = pH + 84
	m.StepsLeft = d
	return 0
v:
	jH = m.G2
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = jJ - 4
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	j = jM
	goto w
x:
	jO = m.G0
	fN = jO - 192
	m.G0 = fN
	b = fN
	dE = base.B2i32(9999 < uint32(bp))
	goto y
z:
	dF = *(*int32)(unsafe.Add(a, uint32(c+464)))
	dG = b - dF
	if uint32(b) < uint32(dF) {
		goto cr
	}
	dH = dG
cs:
	cg = *(*int32)(unsafe.Add(a, uint32(c+468)))
	fO = base.B2i32(uint32(dH) <= uint32(cg))
	if uint32(dH) <= uint32(cg) {
		br = bp
		fQ = cg
		dJ = fO
		dK = dG
		goto E
	}
	ch = cg
	ci = fO
	cj = dG
	goto A
cr:
	dH = dF - b
	goto cs
B:
	m.StepsLeft = d - 1
	jR = Fn7755(m, c, bp)
	a = m.M
	d = m.StepsLeft
	jS = m.G1
	if jS == 1 {
		l = c
		n = bp
		o = an
		p = ch
		q = ci
		r = bB
		s = cj
		t = bC
		u = af
		v = bD
		w = R
		x = e
		y = S
		z = bq
		A = L
		B = N
		C = O
		D = P
		E = f
		F = g
		G = 0
		goto a
	}
	dI = jR
	goto C
F:
	aD = *(*int32)(unsafe.Add(a, uint32(c+112)))
	jV = *(*int32)(unsafe.Add(a, uint32(aD)))
	if jV != 3 {
		e3 = c
		e4 = br
		e5 = an
		e6 = aD
		e7 = dJ
		e8 = bB
		e9 = dK
		fa = bC
		fb = af
		fc = bD
		fd = R
		fe = e
		ff = S
		fg = bq
		fh = L
		fi = N
		fj = O
		fk = P
		fl = f
		fm = g
		goto ck
	}
	jW = *(*int32)(unsafe.Add(a, uint32(aD+16)))
	jX = *(*int32)(unsafe.Add(a, uint32(aD+12)))
	jY = *(*int32)(unsafe.Add(a, uint32(aD+8)))
	jZ = *(*int32)(unsafe.Add(a, uint32(aD+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = -1
	fR = aD + 24
	fS = b + 164
	*(*int32)(unsafe.Add(a, uint32(fR))) = fS
	dL = fR
	aj = jZ
	aE = fS
	ag = jY
	av = jX
	aF = jW
	goto G
H:
	m.StepsLeft = d - 1
	Fn7722(m, c)
	a = m.M
	d = m.StepsLeft
	fT = 1
	j1 = m.G1
	if j1 == fT {
		l = c
		n = br
		o = an
		p = dL
		q = aj
		r = aE
		s = ag
		t = av
		u = af
		v = aF
		w = R
		x = e
		y = S
		z = bq
		A = L
		B = N
		C = O
		D = P
		E = f
		F = g
		G = fT
		goto a
	}
	goto I
J:
	j3 = *(*int32)(unsafe.Add(a, uint32(c+192)))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = j3
	fU = c + 184
	pI = *(*int64)(unsafe.Add(a, uint32(fU)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = pI
	j4 = *(*int32)(unsafe.Add(a, uint32(c+196)))
	bE = j4 - 1
	h = fU
	goto K
L:
	switch bE {
	case 0:
		fX = br
		goto Q
	default:
		el = br
		cG = an
		cH = bE
		cI = aj
		aI = aE
		cJ = ag
		am = av
		gV = af
		k = aF
		goto al
	case 4:
	}
	fV = c + 44
	*(*int32)(unsafe.Add(a, uint32(fV))) = 2
	dM = fV
	goto M
N:
	m.StepsLeft = d - 1
	Fn7722(m, c)
	a = m.M
	d = m.StepsLeft
	j7 = m.G1
	if j7 == 1 {
		l = c
		n = dM
		o = an
		p = bE
		q = aj
		r = aE
		s = ag
		t = av
		u = af
		v = aF
		w = R
		x = e
		y = S
		z = h
		A = L
		B = N
		C = O
		D = P
		E = f
		F = g
		G = 2
		goto a
	}
	goto O
P:
	fW = c + 188
	j9 = *(*int32)(unsafe.Add(a, uint32(fW)))
	ga = fW
	dP = an
	bG = j9
	dQ = aj
	goto X
R:
	kb = *(*int32)(unsafe.Add(a, uint32(c+172)))
	if ag != 0 {
		goto ct
	}
	dO = 0
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aj
	if dO != 0 {
		goto cv
	}
	f3 = ag
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f3
	pK = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = pK
	cl = aj - kb
	cm = c + 4
	cn = b + 112
	co = c + 276
	goto S
ct:
	fY = 0
	ck = aj
	bF = ag
cx:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(bF) < 8 {
		goto cy
	}
	fZ = 8
	pJ = *(*int64)(unsafe.Add(a, uint32(ck)))
	i7 = pJ ^ base.I64_extend_i32_u(fY)*72340172838076673
	i8 = -9187201950435737472
	if (72340172838076672-i7|i7)&i8 == i8 {
		ck = ck + fZ
		bF = bF - fZ
		goto cx
	}
cz:
	dN = 0
cA:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	f0 = dN + ck
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(f0))))
	if kc == fY {
		f2 = f0
		goto cB
	}
	f1 = dN + 1
	if bF != f1 {
		dN = f1
		goto cA
	}
cC:
	f2 = 0
cB:
	dO = f2
	goto cu
cy:
	if bF == 0 {
		goto cC
	}
	goto cz
cv:
	f3 = dO - aj
	goto cw
T:
	m.StepsLeft = d - 1
	Fn7582(m, cm, co, cl, ag, 137, cn)
	a = m.M
	d = m.StepsLeft
	ke = m.G1
	if ke == 1 {
		l = c
		n = cl
		o = cm
		p = cn
		q = co
		r = aE
		s = ag
		t = av
		u = af
		v = aF
		w = R
		x = e
		y = S
		z = h
		A = L
		B = N
		C = O
		D = P
		E = f
		F = g
		G = 3
		goto a
	}
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(c+184))) = 0
	f4 = c + 188
	f5 = c + 192
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6
	f7 = f4
	f8 = f5
	f9 = f6
	goto W
Y:
	cp = ga
	goto Z
aa:
	if cp != 0 {
		gt = cp
		gu = dP
		cu = bG
		gv = dQ
		gw = aE
		gx = ag
		gy = av
		gz = aF
		goto af
	}
	gb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gb
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 18029704
	gc = c + 28
	ki = *(*int32)(unsafe.Add(a, uint32(gc)))
	gd = ki + 1
	*(*int32)(unsafe.Add(a, uint32(gc))) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(c+192)))
	dR = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ge - dR
	gf = *(*int32)(unsafe.Add(a, uint32(c+172)))
	gg = dR - gf
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = gh - dR
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = gg
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = gb
	gi = bG - gf
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = gi
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ge - bG
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gi
	kj = *(*int32)(unsafe.Add(a, uint32(c)))
	pL = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = pL
	pM = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = pM
	pN = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = pN
	pO = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = pO
	pP = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = pP
	cq = b - -64
	bH = b + 56
	bI = kj
	bJ = gd
	bK = b + 40
	cr = gh
	bL = b + 48
	bM = b + 32
	goto ab
ac:
	dS = 0
	kl = m.G1
	if kl == 2 {
		goto cD
	}
	cs = bI
	dT = bJ
	dU = cq
	dV = bH
	dW = bL
	dX = bK
	dY = bM
	gj = dS
	dZ = 16
cE:
	kz = m.G1
	if kz == 2 {
		goto cF
	}
	gk = dS
cG:
	kG = m.G1
	if kG == 0 {
		goto cH
	}
	aG = gj
	gm = dS
cI:
	kH = m.G1
	if kH == 0 {
		goto cJ
	}
cK:
	kJ = m.G1
	gq = 0
	if base.B2i32(kJ == gq)|base.B2i32(gk == gq) != 0 {
		goto cL
	}
	gr = aG
cM:
	ak = gr
cN:
	kM = m.G1
	if kM == 0 {
		goto cO
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	kX = m.G1
	if kX == 1 {
		l = c
		n = cq
		o = bH
		p = bI
		q = bJ
		r = bK
		s = cr
		t = bL
		u = af
		v = bM
		w = R
		x = e
		y = S
		z = h
		A = L
		B = N
		C = O
		D = P
		E = f
		F = g
		G = 4
		goto a
	}
	d1 = gs
	goto ad
cD:
	km = m.G2
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(km))) = ko - 36
	kp = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(kp)))
	kq = *(*int32)(unsafe.Add(a, uint32(ao)))
	kr = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	ks = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	kt = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	ku = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	kv = *(*int32)(unsafe.Add(a, uint32(ao)+24))
	kw = *(*int32)(unsafe.Add(a, uint32(ao)+28))
	kx = *(*int32)(unsafe.Add(a, uint32(ao)+32))
	ky = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	cs = kq
	dT = ky
	dU = ks
	dV = kt
	dW = ku
	dX = kv
	dY = kw
	gj = kx
	dZ = kr
	goto cE
cP:
	kO = m.G2
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = 0
	kQ = m.G2
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	*(*int32)(unsafe.Add(a, uint32(kQ))) = kS + 4
	kT = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = cs
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = dT
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = dZ
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = dU
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = dV
	*(*int32)(unsafe.Add(a, uint32(ap)+20)) = dW
	*(*int32)(unsafe.Add(a, uint32(ap)+24)) = dX
	*(*int32)(unsafe.Add(a, uint32(ap)+28)) = dY
	*(*int32)(unsafe.Add(a, uint32(ap)+32)) = aG
	kU = m.G2
	kV = m.G2
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(kU))) = kW + 36
	gs = 0
	goto k
cF:
	kA = m.G2
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = kC - 4
	kD = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	gk = kF
	goto cG
cH:
	gl = *(*int32)(unsafe.Add(a, uint32(cs)))
	aG = gl
	gm = base.B2i32(gl == 0)
	goto cI
cJ:
	if gm != 0 {
		goto l
	}
	kI = *(*int32)(unsafe.Add(a, uint32(aG+4)))
	d0 = *(*int32)(unsafe.Add(a, uint32(aG+8)))
	gn = kI - d0
	gp = aG + d0
	ct = (-12 - gp) & 3
	if uint32(gn) < uint32(ct) {
		goto l
	}
	if !(uint32(gn-ct) < 48) {
		*(*int32)(unsafe.Add(a, uint32(aG+8))) = ct + d0 + 48
		ak = ct + (gp + 12)
		goto cN
	}
l:
	goto cK
cL:
	m.StepsLeft = d - 1
	kK = Fn7533(m, cs, 48, 4)
	a = m.M
	d = m.StepsLeft
	kL = m.G1
	if kL == 1 {
		goto cP
	}
	gr = kK
	goto cM
cO:
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = dT
	*(*uint16)(unsafe.Add(a, uint32(ak)+2)) = uint16(dZ)
	kN = 151
	*(*uint16)(unsafe.Add(a, uint32(ak))) = uint16(kN)
	pQ = *(*int64)(unsafe.Add(a, uint32(dY)))
	*(*int64)(unsafe.Add(a, uint32(ak)+40)) = pQ
	pR = *(*int64)(unsafe.Add(a, uint32(dX)))
	*(*int64)(unsafe.Add(a, uint32(ak)+32)) = pR
	pS = *(*int64)(unsafe.Add(a, uint32(dW)))
	*(*int64)(unsafe.Add(a, uint32(ak)+24)) = pS
	pT = *(*int64)(unsafe.Add(a, uint32(dV)))
	*(*int64)(unsafe.Add(a, uint32(ak)+16)) = pT
	pU = *(*int64)(unsafe.Add(a, uint32(dU)))
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = pU
	gs = ak
	goto k
ag:
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 18029704
	gA = c + 28
	k0 = *(*int32)(unsafe.Add(a, uint32(gA)))
	gB = 1
	gC = k0 + gB
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(c+192)))
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gD - d3
	gE = *(*int32)(unsafe.Add(a, uint32(c+172)))
	gF = d3 - gE
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = gG - d3
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = gF
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = d2
	gH = cu - gE
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = gH
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gD - cu
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gH
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(c+477))))
	k1 = *(*int32)(unsafe.Add(a, uint32(c)))
	pV = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = pV
	pW = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = pW
	pX = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = pX
	pY = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = pY
	pZ = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = pZ
	if gI == gB {
		goto cQ
	}
	gJ = d2
cR:
	if gI == 255 {
		goto cS
	}
	gK = gJ
cT:
	cv = k1
	cw = gK
	cx = b + 104
	cy = gC
	cz = b + 88
	d4 = gG
	cA = b + 96
	cB = b + 72
	cC = b + 80
	goto ah
cQ:
	gJ = 18
	goto cR
cS:
	gK = 32
	goto cT
ai:
	d5 = 0
	k3 = m.G1
	if k3 == 2 {
		goto cU
	}
	cD = cv
	d6 = cy
	d7 = cw
	d8 = cx
	d9 = cA
	ea = cz
	eb = cC
	ec = cB
	gL = d5
cV:
	lh = m.G1
	if lh == 2 {
		goto cW
	}
	gM = d5
cX:
	lo = m.G1
	if lo == 0 {
		goto cY
	}
	aH = gL
	gO = d5
cZ:
	lp = m.G1
	if lp == 0 {
		goto c0
	}
c1:
	lr = m.G1
	gR = 0
	if base.B2i32(lr == gR)|base.B2i32(gM == gR) != 0 {
		goto c2
	}
	gS = aH
c3:
	al = gS
c4:
	lu = m.G1
	if lu == 0 {
		goto c5
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	lF = m.G1
	if lF == 1 {
		l = c
		n = cv
		o = cw
		p = cx
		q = cy
		r = cz
		s = d4
		t = cA
		u = cB
		v = cC
		w = R
		x = e
		y = S
		z = h
		A = L
		B = N
		C = O
		D = P
		E = f
		F = g
		G = 5
		goto a
	}
	gU = gT
	goto aj
cU:
	k4 = m.G2
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = k6 - 36
	k7 = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(k7)))
	k8 = *(*int32)(unsafe.Add(a, uint32(aq)))
	k9 = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	la = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	lb = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	lc = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	ld = *(*int32)(unsafe.Add(a, uint32(aq)+24))
	le = *(*int32)(unsafe.Add(a, uint32(aq)+28))
	lf = *(*int32)(unsafe.Add(a, uint32(aq)+32))
	lg = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	cD = k8
	d6 = lg
	d7 = k9
	d8 = la
	d9 = lb
	ea = lc
	eb = ld
	ec = le
	gL = lf
	goto cV
c6:
	lw = m.G2
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	*(*int32)(unsafe.Add(a, uint32(lx))) = 0
	ly = m.G2
	lz = m.G2
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	*(*int32)(unsafe.Add(a, uint32(ly))) = lA + 4
	lB = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = cD
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = d6
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = d7
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = d8
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = d9
	*(*int32)(unsafe.Add(a, uint32(ar)+20)) = ea
	*(*int32)(unsafe.Add(a, uint32(ar)+24)) = eb
	*(*int32)(unsafe.Add(a, uint32(ar)+28)) = ec
	*(*int32)(unsafe.Add(a, uint32(ar)+32)) = aH
	lC = m.G2
	lD = m.G2
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	*(*int32)(unsafe.Add(a, uint32(lC))) = lE + 36
	gT = 0
	goto m
cW:
	li = m.G2
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(li))) = lk - 4
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	gM = ln
	goto cX
cY:
	gN = *(*int32)(unsafe.Add(a, uint32(cD)))
	aH = gN
	gO = base.B2i32(gN == 0)
	goto cZ
c0:
	if gO != 0 {
		goto n
	}
	lq = *(*int32)(unsafe.Add(a, uint32(aH+4)))
	ed = *(*int32)(unsafe.Add(a, uint32(aH+8)))
	gP = lq - ed
	gQ = aH + ed
	cE = (-12 - gQ) & 3
	if uint32(gP) < uint32(cE) {
		goto n
	}
	if !(uint32(gP-cE) < 48) {
		*(*int32)(unsafe.Add(a, uint32(aH+8))) = cE + ed + 48
		al = cE + (gQ + 12)
		goto c4
	}
n:
	goto c1
c2:
	m.StepsLeft = d - 1
	ls = Fn7533(m, cD, 48, 4)
	a = m.M
	d = m.StepsLeft
	lt = m.G1
	if lt == 1 {
		goto c6
	}
	gS = ls
	goto c3
c5:
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = d6
	*(*uint16)(unsafe.Add(a, uint32(al)+2)) = uint16(d7)
	lv = 142
	*(*uint16)(unsafe.Add(a, uint32(al))) = uint16(lv)
	p0 = *(*int64)(unsafe.Add(a, uint32(ec)))
	*(*int64)(unsafe.Add(a, uint32(al)+40)) = p0
	p1 = *(*int64)(unsafe.Add(a, uint32(eb)))
	*(*int64)(unsafe.Add(a, uint32(al)+32)) = p1
	p2 = *(*int64)(unsafe.Add(a, uint32(ea)))
	*(*int64)(unsafe.Add(a, uint32(al)+24)) = p2
	p3 = *(*int64)(unsafe.Add(a, uint32(d9)))
	*(*int64)(unsafe.Add(a, uint32(al)+16)) = p3
	p4 = *(*int64)(unsafe.Add(a, uint32(d8)))
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = p4
	gT = al
	goto m
ak:
	lH = *(*int32)(unsafe.Add(a, uint32(c+172)))
	lI = *(*int32)(unsafe.Add(a, uint32(bN+8)))
	*(*int32)(unsafe.Add(a, uint32(bN+12))) = cF - (lH + lI)
	a8 = bN
	a9 = ee
	aC = ef
	ba = eg
	bb = eh
	bc = cF
	bd = ei
	be = ej
	bf = ek
	bg = R
	bh = e
	bi = S
	bj = L
	bk = N
	bl = O
	bm = P
	bn = f
	bo = g
	goto b
am:
	gW = el + 1
	cK = gW & 65535
	aJ = gW
	goto an
ao:
	m.StepsLeft = d - 1
	lL = Fn7798(m, c, cK)
	a = m.M
	d = m.StepsLeft
	lM = m.G1
	if lM == 1 {
		l = c
		n = cK
		o = cG
		p = cH
		q = cI
		r = aI
		s = cJ
		t = am
		u = aJ
		v = k
		w = R
		x = e
		y = S
		z = h
		A = L
		B = N
		C = O
		D = P
		E = f
		F = g
		G = 6
		goto a
	}
	cL = lL
	goto ap
aq:
	if cL != 0 {
		aa = cL
		cR = cG
		hb = cH
		ah = cI
		i = cJ
		goto au
	}
	lO = *(*int32)(unsafe.Add(a, uint32(c+172)))
	gX = *(*int32)(unsafe.Add(a, uint32(c+192)))
	gY = *(*int32)(unsafe.Add(a, uint32(c+188)))
	gZ = c + 28
	lP = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g0 = lP + 1
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g0
	g1 = gX - gY
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g1
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gY - lO
	lQ = *(*int32)(unsafe.Add(a, uint32(c)))
	p5 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p5
	cM = b + 8
	cN = g1
	bO = lQ
	bP = g0
	cO = gX
	goto ar
as:
	bQ = 0
	lS = m.G1
	if lS == 2 {
		goto c7
	}
	cP = bO
	em = bP
	en = cM
	eo = bQ
	g2 = bQ
	ep = bQ
c8:
	l6 = m.G1
	if l6 == 2 {
		goto c9
	}
	g3 = bQ
da:
	md = m.G1
	if md == 0 {
		goto db
	}
	aK = g2
	g5 = bQ
dc:
	me = m.G1
	if me == 0 {
		goto dd
	}
de:
	mg = m.G1
	g8 = 0
	if base.B2i32(mg == g8)|base.B2i32(g3 == g8) != 0 {
		goto df
	}
	g9 = aK
dg:
	aL = g9
dh:
	mj = m.G1
	if mj == 0 {
		goto di
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	mu = m.G1
	if mu == 1 {
		l = c
		n = cM
		o = cN
		p = bO
		q = bP
		r = aI
		s = cO
		t = am
		u = aJ
		v = k
		w = R
		x = e
		y = S
		z = h
		A = L
		B = N
		C = O
		D = P
		E = f
		F = g
		G = 7
		goto a
	}
	er = ha
	goto at
c7:
	lT = m.G2
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = lV - 24
	lW = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(lW)))
	lX = *(*int32)(unsafe.Add(a, uint32(bs)))
	lY = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	lZ = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	l3 = *(*int32)(unsafe.Add(a, uint32(bs)+16))
	l4 = *(*int32)(unsafe.Add(a, uint32(bs)+20))
	l5 = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	cP = lX
	em = l5
	en = lZ
	eo = l3
	g2 = l4
	ep = lY
	goto c8
dj:
	ml = m.G2
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = 0
	mn = m.G2
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(mn))) = mp + 4
	mq = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = cP
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = em
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = ep
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = en
	*(*int32)(unsafe.Add(a, uint32(bt)+16)) = eo
	*(*int32)(unsafe.Add(a, uint32(bt)+20)) = aK
	mr = m.G2
	ms = m.G2
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	*(*int32)(unsafe.Add(a, uint32(mr))) = mt + 24
	ha = 0
	goto o
c9:
	l7 = m.G2
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = l9 - 4
	ma = m.G2
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	g3 = mc
	goto da
db:
	g4 = *(*int32)(unsafe.Add(a, uint32(cP)))
	aK = g4
	g5 = base.B2i32(g4 == 0)
	goto dc
dd:
	if g5 != 0 {
		goto p
	}
	mf = *(*int32)(unsafe.Add(a, uint32(aK+4)))
	eq = *(*int32)(unsafe.Add(a, uint32(aK+8)))
	g6 = mf - eq
	g7 = aK + eq
	cQ = (-12 - g7) & 3
	if uint32(g6) < uint32(cQ) {
		goto p
	}
	if !(uint32(g6-cQ) < 20) {
		*(*int32)(unsafe.Add(a, uint32(aK+8))) = cQ + eq + 20
		aL = cQ + (g7 + 12)
		goto dh
	}
p:
	goto de
df:
	m.StepsLeft = d - 1
	mh = Fn7533(m, cP, 20, 4)
	a = m.M
	d = m.StepsLeft
	mi = m.G1
	if mi == 1 {
		goto dj
	}
	g9 = mh
	goto dg
di:
	*(*int32)(unsafe.Add(a, uint32(aL)+16)) = eo
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = em
	*(*uint16)(unsafe.Add(a, uint32(aL)+2)) = uint16(ep)
	mk = 51
	*(*uint16)(unsafe.Add(a, uint32(aL))) = uint16(mk)
	p6 = *(*int64)(unsafe.Add(a, uint32(en)))
	*(*int64)(unsafe.Add(a, uint32(aL)+8)) = p6
	ha = aL
	goto o
av:
	mx = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	cS = base.B2i32(mx != 142)
	goto aw
ax:
	if cS != 0 {
		J = cR
		ez = cS
		V = ah
		eA = aI
		T = am
		c1 = aJ
		eB = R
		eC = S
		goto f
	}
	mz = *(*int32)(unsafe.Add(a, uint32(c+196)))
	hc = mz - 1
	switch hc {
	case 0, 4:
	default:
		J = cR
		ez = hc
		V = ah
		eA = aI
		T = am
		c1 = aJ
		eB = R
		eC = S
		goto f
	}
	hd = *(*int32)(unsafe.Add(a, uint32(c+456)))
	if hd == 0 {
		goto q
	}
	if hd == 18021520 {
		es = 4
		goto r
	}
	mA = *(*int32)(unsafe.Add(a, uint32(c+336)))
	if mA != 18021532 {
		goto q
	}
	es = 8
r:
	mB = *(*int32)(unsafe.Add(a, uint32(b)+160))
	he = *(*int32)(unsafe.Add(a, uint32(b)+156))
	i9 = 32
	hf = c + 172
	mC = *(*int32)(unsafe.Add(a, uint32(hf)))
	ja = base.I64_extend_i32_u(mB-he)<<(uint(i9)%64) | base.I64_extend_i32_u(he-mC)
	*(*int64)(unsafe.Add(a, uint32(aa+16))) = ja
	et = aa + 2
	mD = int32(*(*uint16)(unsafe.Add(a, uint32(et))))
	eu = mD | es
	*(*uint16)(unsafe.Add(a, uint32(et))) = uint16(eu)
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	mE = *(*int32)(unsafe.Add(a, uint32(c+204)))
	hh = *(*int32)(unsafe.Add(a, uint32(c+200)))
	*(*int64)(unsafe.Add(a, uint32(aa+8))) = ja
	hi = aa + 32
	hj = mE - hh
	*(*int64)(unsafe.Add(a, uint32(hi))) = base.I64_extend_i32_u(hh-hg) | base.I64_extend_i32_u(hj)<<(uint(i9)%64)
	hk = base.B2i32(am != 96)
	if hk == 0 {
		goto dk
	}
	hm = hk
dl:
	cT = base.B2i32(k != 2)
	ev = hm
	aM = eu
	aN = hg
	aO = hj
	aP = hi
	goto ay
q:
	es = 0
	goto r
dk:
	mF = 151
	*(*uint16)(unsafe.Add(a, uint32(aa))) = uint16(mF)
	hl = eu & 65533
	*(*uint16)(unsafe.Add(a, uint32(et))) = uint16(hl)
	hm = hl
	goto dl
az:
	if cT != 0 {
		ew = cT
		bR = ev
		bS = am
		goto e
	}
	cU = *(*int32)(unsafe.Add(a, uint32(b)+164))
	mH = base.B2i32(cU == 0)
	if cU == 0 {
		ew = mH
		bR = cU
		bS = am
		goto e
	}
	mI = *(*int32)(unsafe.Add(a, uint32(c)))
	cV = mI
	cW = cU
	cX = aa + 40
	goto aA
aB:
	m.StepsLeft = d - 1
	Fn7843(m, cV, cX, cW)
	a = m.M
	d = m.StepsLeft
	mK = m.G1
	if mK == 1 {
		l = c
		n = aa
		o = cV
		p = cW
		q = ah
		r = aM
		s = i
		t = cX
		u = aN
		v = k
		w = aO
		x = e
		y = aP
		z = h
		A = L
		B = N
		C = O
		D = P
		E = f
		F = g
		G = 8
		goto a
	}
	goto aC
aD:
	mM = *(*int32)(unsafe.Add(a, uint32(c+196)))
	cY = base.B2i32(mM != 5)
	goto aE
aF:
	if cY != 0 {
		ho = cY
		goto aJ
	}
	hn = c + 44
	*(*int32)(unsafe.Add(a, uint32(hn))) = 2
	cZ = hn
	goto aG
aH:
	m.StepsLeft = d - 1
	Fn7722(m, c)
	a = m.M
	d = m.StepsLeft
	mP = m.G1
	if mP == 1 {
		l = c
		n = aa
		o = cZ
		p = bR
		q = ah
		r = aM
		s = i
		t = bS
		u = aN
		v = k
		w = aO
		x = e
		y = aP
		z = h
		A = L
		B = N
		C = O
		D = P
		E = f
		F = g
		G = 9
		goto a
	}
	goto aI
aK:
	mS = *(*int32)(unsafe.Add(a, uint32(c+172)))
	if i != 0 {
		goto dm
	}
	ey = 0
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ah
	if ey != 0 {
		goto do
	}
	hu = i
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = hu
	p8 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p8
	bU = c + 4
	bV = b + 24
	bW = c + 276
	bX = ah - mS
	goto aL
dm:
	hp = 0
	c0 = ah
	bT = i
dq:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(bT) < 8 {
		goto dr
	}
	hq = 8
	p7 = *(*int64)(unsafe.Add(a, uint32(c0)))
	jb = p7 ^ base.I64_extend_i32_u(hp)*72340172838076673
	jc = -9187201950435737472
	if (72340172838076672-jb|jb)&jc == jc {
		c0 = c0 + hq
		bT = bT - hq
		goto dq
	}
ds:
	ex = 0
dt:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	hr = ex + c0
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(hr))))
	if mT == hp {
		ht = hr
		goto du
	}
	hs = ex + 1
	if bT != hs {
		ex = hs
		goto dt
	}
dv:
	ht = 0
du:
	ey = ht
	goto dn
dr:
	if bT == 0 {
		goto dv
	}
	goto ds
do:
	hu = ey - ah
	goto dp
aM:
	m.StepsLeft = d - 1
	Fn7582(m, bU, bW, bX, i, 137, bV)
	a = m.M
	d = m.StepsLeft
	mV = m.G1
	if mV == 1 {
		l = c
		n = aa
		o = bU
		p = bV
		q = bW
		r = aM
		s = i
		t = bX
		u = aN
		v = k
		w = aO
		x = e
		y = aP
		z = h
		A = L
		B = N
		C = O
		D = P
		E = f
		F = g
		G = 10
		goto a
	}
	goto aN
aO:
	*(*int32)(unsafe.Add(a, uint32(c+184))) = 0
	mX = *(*int32)(unsafe.Add(a, uint32(c+192)))
	*(*int32)(unsafe.Add(a, uint32(c+188))) = mX
	a8 = aa
	a9 = bU
	aC = bV
	ba = bW
	bb = aM
	bc = i
	bd = bX
	be = aN
	bf = k
	bg = aO
	bh = e
	bi = aP
	bj = L
	bk = N
	bl = O
	bm = P
	bn = f
	bo = g
	goto b
aP:
	jd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jd
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = jd
	ai = c + 196
	W = c1 & 65535
	X = base.B2i32(k != 2)
	U = c + 156
	Y = c + 486
	Q = b + 128
	goto aQ
aS:
	bZ = hv
	goto aT
aU:
	hw = mZ
	goto aV
aW:
	if X != 0 {
		eE = bZ
		c5 = bY
		b2 = bu
		goto g
	}
	hx = *(*int32)(unsafe.Add(a, uint32(b)+164))
	hy = base.B2i32(hx == 0)
	if hx == 0 {
		eE = hy
		c5 = bY
		b2 = bu
		goto g
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if b0 == -1 {
		fo = c
		fp = Z
		fq = J
		fr = ai
		fs = V
		ft = hy
		fu = i
		fv = T
		fw = W
		fx = k
		fy = X
		fz = e
		fA = b0
		fB = h
		fC = U
		fD = Y
		fE = bu
		fF = Q
		fG = f
		fH = g
		goto j
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	hz = 0
	eD = base.B2i32(c2&31 == hz)
	if eD != hz {
		b1 = b + 120
		c3 = b0
		c4 = eD
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c2 + 4
	hA = b0 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hA
	b5 = hA
	as = c2
	ad = b0
	ab = eD
	goto c
aY:
	m.StepsLeft = d - 1
	Fn7607(m, U, b1, Z)
	a = m.M
	d = m.StepsLeft
	m3 = m.G1
	if m3 == 1 {
		l = c
		n = Z
		o = J
		p = ai
		q = V
		r = b1
		s = i
		t = T
		u = W
		v = k
		w = X
		x = e
		y = c3
		z = h
		A = U
		B = Y
		C = c4
		D = Q
		E = f
		F = g
		G = 11
		goto a
	}
	goto aZ
a0:
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	b3 = base.B2i32(m6 != 1)
	goto a1
a2:
	hB = m7
	goto a3
a4:
	m.StepsLeft = d - 1
	m9 = Fn7844(m, c, Z, Q)
	a = m.M
	d = m.StepsLeft
	na = m.G1
	if na == 1 {
		l = c
		n = Z
		o = J
		p = ai
		q = V
		r = b3
		s = i
		t = T
		u = W
		v = k
		w = X
		x = e
		y = c5
		z = h
		A = U
		B = Y
		C = b2
		D = Q
		E = f
		F = g
		G = 12
		goto a
	}
	c6 = m9
	goto a5
a6:
	hC = base.B2i32(c6 != 2)
	if c6 != 2 {
		c7 = hC
		goto h
	}
	nc = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+132)) = uint8(nc)
	hD = hC
	goto a7
a8:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if b4 == -1 {
		fo = c
		fp = Z
		fq = J
		fr = ai
		fs = V
		ft = c7
		fu = i
		fv = T
		fw = W
		fx = k
		fy = X
		fz = e
		fA = b4
		fB = h
		fC = U
		fD = Y
		fE = b2
		fF = Q
		fG = f
		fH = g
		goto j
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	hE = 0
	eF = base.B2i32(c8&31 == hE)
	if eF != hE {
		c9 = b + 120
		eG = b4
		eH = eF
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c8 + 4
	hF = b4 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hF
	b5 = hF
	as = c8
	ad = b4
	ab = eF
	goto c
ba:
	m.StepsLeft = d - 1
	Fn7607(m, U, c9, Z)
	a = m.M
	d = m.StepsLeft
	nf = m.G1
	if nf == 1 {
		l = c
		n = Z
		o = J
		p = ai
		q = V
		r = c9
		s = i
		t = T
		u = W
		v = k
		w = X
		x = e
		y = eG
		z = h
		A = U
		B = Y
		C = eH
		D = Q
		E = f
		F = g
		G = 13
		goto a
	}
	goto bb
bc:
	nh = *(*int32)(unsafe.Add(a, uint32(ai)))
	bv = nh - 1
	goto bd
be:
	switch bv {
	case 0:
		hI = bv
		goto bo
	default:
	case 4:
		hG = bv
		goto bi
	}
	goto bf
bg:
	m.StepsLeft = d - 1
	nk = Fn7798(m, c, W)
	a = m.M
	d = m.StepsLeft
	nl = m.G1
	if nl == 1 {
		l = c
		n = bv
		o = J
		p = ai
		q = V
		r = as
		s = i
		t = T
		u = W
		v = k
		w = X
		x = e
		y = ad
		z = h
		A = U
		B = Y
		C = ab
		D = Q
		E = f
		F = g
		G = 14
		goto a
	}
	eI = nk
	goto bh
bj:
	hH = c + 44
	*(*int32)(unsafe.Add(a, uint32(hH))) = 2
	da = hH
	goto bk
bl:
	m.StepsLeft = d - 1
	Fn7722(m, c)
	a = m.M
	d = m.StepsLeft
	np = m.G1
	if np == 1 {
		l = c
		n = da
		o = J
		p = ai
		q = V
		r = as
		s = i
		t = T
		u = W
		v = k
		w = X
		x = e
		y = ad
		z = h
		A = U
		B = Y
		C = ab
		D = Q
		E = f
		F = g
		G = 15
		goto a
	}
	goto bm
bp:
	ns = *(*int32)(unsafe.Add(a, uint32(c+172)))
	if i != 0 {
		goto dw
	}
	eK = 0
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = V
	if eK != 0 {
		goto dy
	}
	hO = i
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = hO
	qa = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = qa
	dc = V - ns
	dd = c + 276
	de = c + 4
	df = b + 16
	goto bq
dw:
	hJ = 0
	db = V
	b6 = i
dA:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(b6) < 8 {
		goto dB
	}
	hK = 8
	p9 = *(*int64)(unsafe.Add(a, uint32(db)))
	je = p9 ^ base.I64_extend_i32_u(hJ)*72340172838076673
	jf = -9187201950435737472
	if (72340172838076672-je|je)&jf == jf {
		db = db + hK
		b6 = b6 - hK
		goto dA
	}
dC:
	eJ = 0
dD:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	hL = eJ + db
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(hL))))
	if nt == hJ {
		hN = hL
		goto dE
	}
	hM = eJ + 1
	if b6 != hM {
		eJ = hM
		goto dD
	}
dF:
	hN = 0
dE:
	eK = hN
	goto dx
dB:
	if b6 == 0 {
		goto dF
	}
	goto dC
dy:
	hO = eK - V
	goto dz
br:
	m.StepsLeft = d - 1
	Fn7582(m, de, dd, dc, i, 137, df)
	a = m.M
	d = m.StepsLeft
	nv = m.G1
	if nv == 1 {
		l = c
		n = dc
		o = J
		p = dd
		q = de
		r = df
		s = i
		t = T
		u = W
		v = k
		w = X
		x = e
		y = ad
		z = h
		A = U
		B = Y
		C = ab
		D = Q
		E = f
		F = g
		G = 16
		goto a
	}
	goto bs
bt:
	*(*int32)(unsafe.Add(a, uint32(c+184))) = 0
	hP = c + 188
	hQ = *(*int32)(unsafe.Add(a, uint32(c+192)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hQ
	hR = hP
	hS = hQ
	goto bu
bv:
	ny = *(*int32)(unsafe.Add(a, uint32(b)+164))
	hW = base.B2i32(ny != 0)
	hX = hW & base.B2i32(k == 2)
	*(*uint8)(unsafe.Add(a, uint32(b)+133)) = uint8(hX)
	dg = base.B2i32(T != 96)
	aQ = hX
	eL = hW
	goto bw
bx:
	if dg != 0 {
		hY = dg
		hZ = eL
		goto bC
	}
	dh = b + 152
	b7 = b + 120
	goto by
bz:
	m.StepsLeft = d - 1
	nB = Fn7799(m, c, dh, b7, h, aQ)
	a = m.M
	d = m.StepsLeft
	nC = m.G1
	if nC == 1 {
		l = c
		n = dh
		o = J
		p = aQ
		q = b7
		r = bw
		s = i
		t = T
		u = W
		v = k
		w = X
		x = e
		y = ad
		z = h
		A = U
		B = Y
		C = ab
		D = Q
		E = f
		F = g
		G = 17
		goto a
	}
	eM = nB
	goto bA
bD:
	di = b + 152
	dj = b + 120
	goto bE
bF:
	m.StepsLeft = d - 1
	nG = Fn7845(m, c, di, dj, h, aQ)
	a = m.M
	d = m.StepsLeft
	nH = m.G1
	if nH == 1 {
		l = c
		n = di
		o = J
		p = aQ
		q = dj
		r = bw
		s = i
		t = T
		u = W
		v = k
		w = X
		x = e
		y = ad
		z = h
		A = U
		B = Y
		C = ab
		D = Q
		E = f
		F = g
		G = 18
		goto a
	}
	dk = nG
	goto bG
bH:
	nJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+132)))
	if nJ == 1 {
		goto dG
	}
dH:
	h1 = dk + 8
	nM = *(*int32)(unsafe.Add(a, uint32(b)+160))
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	h3 = *(*int32)(unsafe.Add(a, uint32(c+172)))
	h4 = h2 - h3
	*(*int64)(unsafe.Add(a, uint32(h1))) = base.I64_extend_i32_u(nM-h2)<<32 | base.I64_extend_i32_u(h4)
	h5 = h4
	h6 = h1
	h7 = h3
	goto bI
dG:
	h0 = dk + 2
	nK = int32(*(*uint16)(unsafe.Add(a, uint32(h0))))
	nL = nK & 65489
	*(*uint16)(unsafe.Add(a, uint32(h0))) = uint16(nL)
	goto dH
bJ:
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+133)))
	b8 = base.B2i32(nO != 1)
	goto bK
bL:
	if b8 != 0 {
		aT = dl
		aU = b8
		aV = bw
		aW = dm
		aX = T
		aY = W
		aZ = k
		a0 = X
		a1 = e
		a2 = ad
		a3 = U
		a4 = Y
		a5 = ab
		a6 = f
		a7 = g
		goto d
	}
	eN = ac + 24
	nQ = *(*int32)(unsafe.Add(a, uint32(eN)))
	if nQ == 0 {
		aT = dl
		aU = b8
		aV = bw
		aW = dm
		aX = T
		aY = W
		aZ = k
		a0 = X
		a1 = e
		a2 = eN
		a3 = U
		a4 = Y
		a5 = ab
		a6 = f
		a7 = g
		goto d
	}
	nR = *(*int32)(unsafe.Add(a, uint32(b)+164))
	eO = 0
	h9 = 1
	ia = eO
	ib = h9
	ic = eO
	id = eO
	at = ac + 28
	ie = h9
	aw = eN
	ax = nR
	ay = c + 486
	az = c + 172
	aA = c + 336
	goto bM
bO:
	nT = *(*int32)(unsafe.Add(a, uint32(at)))
	eQ = *(*int32)(unsafe.Add(a, uint32(aB+nT)))
	if eQ == 0 {
		du = eQ
		ce = au
		dv = bx
		dw = aB
		dx = aR
		dy = eP
		cf = by
		dz = dn
		dA = aS
		goto cc
	}
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	ae = eQ
	b9 = base.B2i32(by&nU&1 == 0)
	goto bP
bQ:
	ih = nV
	goto bR
bS:
	nW = m.G1
	if base.B2i32(nW == 0)|base.B2i32(j == 19) != 0 {
		goto dI
	}
	eR = b9
dJ:
	nZ = m.G1
	if nZ != 0 {
		goto dK
	}
	ii = base.B2i32(eR != 2)
dL:
	ij = eR
	ca = ii
	goto bT
dI:
	m.StepsLeft = d - 1
	nX = Fn7844(m, c, ae, Q)
	a = m.M
	d = m.StepsLeft
	nY = m.G1
	if nY == 1 {
		l = c
		n = ac
		o = J
		p = ae
		q = au
		r = bx
		s = aB
		t = aR
		u = b9
		v = at
		w = by
		x = dn
		y = aw
		z = h
		A = ax
		B = ay
		C = az
		D = Q
		E = aA
		F = aS
		G = 19
		goto a
	}
	eR = nX
	goto dJ
dK:
	ii = by
	goto dL
bU:
	ik = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	bz = ik
	cb = base.B2i32(ik != 142)
	goto bV
bW:
	if cb != 0 {
		eU = bx
		eV = cb
		eW = aS
		goto i
	}
	do = base.B2i32(bx&1 == 0)
	goto bX
bY:
	if do != 0 {
		eS = do
		eT = cb
		goto b2
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(c)))
	dp = n3
	dq = ae + 40
	goto bZ
b0:
	m.StepsLeft = d - 1
	Fn7843(m, dp, dq, ax)
	a = m.M
	d = m.StepsLeft
	n5 = m.G1
	if n5 == 1 {
		l = c
		n = ac
		o = J
		p = ae
		q = au
		r = dp
		s = aB
		t = aR
		u = bz
		v = at
		w = ca
		x = dq
		y = aw
		z = h
		A = ax
		B = ay
		C = az
		D = Q
		E = aA
		F = aS
		G = 20
		goto a
	}
	goto b1
b3:
	n7 = *(*int32)(unsafe.Add(a, uint32(ae+44)))
	if n7 != 0 {
		eU = eS
		eV = eT
		eW = aS
		goto i
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(ae+28)))
	n9 = *(*int32)(unsafe.Add(a, uint32(aA)))
	oa = *(*int32)(unsafe.Add(a, uint32(az)))
	ob = *(*int32)(unsafe.Add(a, uint32(ae+24)))
	dr = oa + ob
	cc = n8
	cd = n9
	goto b4
b5:
	m.StepsLeft = d - 1
	od = Fn7674(m, dr, 92, cc, cd)
	a = m.M
	d = m.StepsLeft
	oe = m.G1
	if oe == 1 {
		l = c
		n = ac
		o = J
		p = ae
		q = au
		r = dr
		s = aB
		t = aR
		u = bz
		v = at
		w = ca
		x = cc
		y = aw
		z = h
		A = ax
		B = ay
		C = az
		D = Q
		E = aA
		F = cd
		G = 21
		goto a
	}
	ds = od
	goto b6
b8:
	il = au << 2
	oh = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(il+oh))) = ae
	im = au + 1
	in = il
	goto b9
ca:
	ip = base.B2i32(bz == 142)
	iq = aB + 4
	dt = aR + 1
	ir = *(*int32)(unsafe.Add(a, uint32(aw)))
	is = base.B2i32(uint32(dt) < uint32(ir))
	if uint32(dt) < uint32(ir) {
		ig = is
		au = eX
		bx = ip
		aB = iq
		aR = dt
		eP = bz
		by = ca
		dn = eY
		aS = eZ
		goto bN
	}
	it = is
	iu = ip
	iv = iq
	iw = dt
	goto cb
cd:
	*(*int32)(unsafe.Add(a, uint32(ac+24))) = ce
	if cf&1 != 0 {
		aT = du
		aU = ce
		aV = dv
		aW = dw
		aX = dx
		aY = dy
		aZ = at
		a0 = cf
		a1 = dz
		a2 = aw
		a3 = ax
		a4 = ay
		a5 = az
		a6 = aA
		a7 = dA
		goto d
	}
	ok = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	if ok != 86 {
		aT = du
		aU = ce
		aV = dv
		aW = dw
		aX = dx
		aY = dy
		aZ = at
		a0 = cf
		a1 = dz
		a2 = aw
		a3 = ax
		a4 = ay
		a5 = az
		a6 = aA
		a7 = dA
		goto d
	}
	e0 = ac + 2
	ol = int32(*(*uint16)(unsafe.Add(a, uint32(e0))))
	ix = ol & 65489
	*(*uint16)(unsafe.Add(a, uint32(e0))) = uint16(ix)
	iy = e0
	iz = ix
	goto ce
cf:
	if J == 0 {
		a8 = ac
		a9 = J
		aC = aT
		ba = aU
		bb = aV
		bc = aW
		bd = aX
		be = aY
		bf = aZ
		bg = a0
		bh = a1
		bi = a2
		bj = a3
		bk = a4
		bl = a5
		bm = Q
		bn = a6
		bo = a7
		goto b
	}
	on = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	if on != 86 {
		a8 = ac
		a9 = J
		aC = aT
		ba = aU
		bb = aV
		bc = aW
		bd = aX
		be = aY
		bf = aZ
		bg = a0
		bh = a1
		bi = a2
		bj = a3
		bk = a4
		bl = a5
		bm = Q
		bn = a6
		bo = a7
		goto b
	}
	oo = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(J))) = oo
	goto cg
ch:
	oq = *(*int32)(unsafe.Add(a, uint32(c+112)))
	dB = oq
	iA = aC
dM:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	or = *(*int32)(unsafe.Add(a, uint32(dB)))
	if or != 3 {
		dD = iA
		goto s
	}
	dC = dB + 24
	os = *(*int32)(unsafe.Add(a, uint32(dC)))
	if os != b+164 {
		dD = dC
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = 0
	dD = dC
s:
	e1 = *(*int32)(unsafe.Add(a, uint32(dB+32)))
	if e1 != 0 {
		dB = e1
		iA = dD
		goto dM
	}
	ot = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ot
	qb = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(h))) = qb
	iB = e1
	iC = dD
	goto ci
cj:
	m.G0 = b + 192
	m.StepsLeft = d
	return e2
cl:
	iW = 0
	ow = m.G1
	if ow == 2 {
		goto dN
	}
	iX = iW
dO:
	oD = m.G1
	if oD == 2 {
		goto dP
	}
	iY = iW
dQ:
	oK = m.G1
	if oK == 0 {
		goto dR
	}
	fn = iX
dS:
	oM = m.G1
	iZ = 0
	if base.B2i32(oM == iZ)|base.B2i32(iY == iZ) != 0 {
		goto dT
	}
dU:
	oP = m.G1
	if oP == 0 {
		goto dV
	}
dW:
	o0 = m.G1
	if o0 == 1 {
		l = e3
		n = e4
		o = e5
		p = e6
		q = e7
		r = e8
		s = e9
		t = fa
		u = fb
		v = fc
		w = fd
		x = fe
		y = ff
		z = fg
		A = fh
		B = fi
		C = fj
		D = fk
		E = fl
		F = fm
		G = 22
		goto a
	}
	goto cm
dN:
	ox = m.G2
	oy = m.G2
	oz = *(*int32)(unsafe.Add(a, uint32(oy)))
	*(*int32)(unsafe.Add(a, uint32(ox))) = oz - 4
	oA = m.G2
	oB = *(*int32)(unsafe.Add(a, uint32(oA)))
	oC = *(*int32)(unsafe.Add(a, uint32(oB)))
	iX = oC
	goto dO
dX:
	oQ = m.G2
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)))
	*(*int32)(unsafe.Add(a, uint32(oR))) = 0
	oS = m.G2
	oT = m.G2
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	i0 = 4
	*(*int32)(unsafe.Add(a, uint32(oS))) = oU + i0
	oV = m.G2
	oW = *(*int32)(unsafe.Add(a, uint32(oV)))
	*(*int32)(unsafe.Add(a, uint32(oW))) = fn
	oX = m.G2
	oY = m.G2
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)))
	*(*int32)(unsafe.Add(a, uint32(oX))) = oZ + i0
	goto dW
dP:
	oE = m.G2
	oF = m.G2
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	*(*int32)(unsafe.Add(a, uint32(oE))) = oG - 4
	oH = m.G2
	oI = *(*int32)(unsafe.Add(a, uint32(oH)))
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	iY = oJ
	goto dQ
dR:
	oL = m.G0
	bA = oL - 16
	m.G0 = bA
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = 19675
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = 16885552
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = 16886404
	*(*int32)(unsafe.Add(a, uint32(bA))) = 16910546
	fn = bA
	goto dS
dT:
	m.StepsLeft = d - 1
	oN = Fn8169(m, 18622928, 16974679, fn)
	a = m.M
	d = m.StepsLeft
	oO = m.G1
	if oO == 1 {
		goto dX
	}
	goto dU
dV:
	base.Wasm_trap_unreachable()
	for {
	}
cn:
	base.Wasm_trap_unreachable()
	for {
	}
co:
	i1 = 0
	o3 = m.G1
	if o3 == 2 {
		goto dY
	}
	i2 = i1
dZ:
	pa = m.G1
	if pa == 2 {
		goto d0
	}
	i3 = i1
d1:
	ph = m.G1
	if ph == 0 {
		goto d2
	}
	fI = i2
d3:
	pj = m.G1
	i4 = 0
	if base.B2i32(pj == i4)|base.B2i32(i3 == i4) != 0 {
		goto d4
	}
d5:
	pm = m.G1
	if pm == 0 {
		goto d6
	}
d7:
	px = m.G1
	if px == 1 {
		l = fo
		n = fp
		o = fq
		p = fr
		q = fs
		r = ft
		s = fu
		t = fv
		u = fw
		v = fx
		w = fy
		x = fz
		y = fA
		z = fB
		A = fC
		B = fD
		C = fE
		D = fF
		E = fG
		F = fH
		G = 23
		goto a
	}
	goto cp
dY:
	o4 = m.G2
	o5 = m.G2
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)))
	*(*int32)(unsafe.Add(a, uint32(o4))) = o6 - 4
	o7 = m.G2
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)))
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)))
	i2 = o9
	goto dZ
d8:
	pn = m.G2
	po = *(*int32)(unsafe.Add(a, uint32(pn)))
	*(*int32)(unsafe.Add(a, uint32(po))) = 0
	pp = m.G2
	pq = m.G2
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	i6 = 4
	*(*int32)(unsafe.Add(a, uint32(pp))) = pr + i6
	ps = m.G2
	pt = *(*int32)(unsafe.Add(a, uint32(ps)))
	*(*int32)(unsafe.Add(a, uint32(pt))) = fI
	pu = m.G2
	pv = m.G2
	pw = *(*int32)(unsafe.Add(a, uint32(pv)))
	*(*int32)(unsafe.Add(a, uint32(pu))) = pw + i6
	goto d7
d0:
	pb = m.G2
	pc = m.G2
	pd = *(*int32)(unsafe.Add(a, uint32(pc)))
	*(*int32)(unsafe.Add(a, uint32(pb))) = pd - 4
	pe = m.G2
	pf = *(*int32)(unsafe.Add(a, uint32(pe)))
	pg = *(*int32)(unsafe.Add(a, uint32(pf)))
	i3 = pg
	goto d1
d2:
	pi = *(*int32)(unsafe.Add(a, _consts[90]))
	fI = pi
	goto d3
d4:
	i5 = 1
	m.StepsLeft = d - 1
	pk = Fn8174(m, 16965872, 33, i5, fI)
	a = m.M
	d = m.StepsLeft
	pl = m.G1
	if pl == i5 {
		goto d8
	}
	goto d5
d6:
	base.Wasm_trap_unreachable()
	for {
	}
cq:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7878(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var X, i3, i4, i5, i6, i7, S, i8, i9, ja, jb, jc, jd, je, jf, jg int32
	var jh, ji, jj, jk, jl, jm, jn, jo, jp, jq, jr, js, b, U, H, V int32
	var fY, fZ, f0, aj, bW, aP, ak, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, jt, ju, jv, jw, jx, jy, jz, e, jA, jB, aQ, f1, ai, d, eo int32
	var jC, jD, f2, jE, jF, jG, jH, f3, aR, f4, jI, ep, jJ, f5, f6, cT int32
	var eq, er, es, jK, jL, jM, bX, bY, bZ, b0, jN, f7, jO, jP, f8, cU int32
	var cV, cW, jQ, cX, jR, et, jS, jT, cY, jU, jV, jW, jX, cZ, c0, c1 int32
	var c2, jY, jZ, eu, c3, aD, aE, j0, j1, ax, j2, ev, j3, j4, j5, j6 int32
	var j7, f9, j8, j9, bf, ga, ka, kb, kc, kd, ke, kf, kg, gb, kh, b1 int32
	var gc, ki, gd, kj, ew, kk, ge, kl, km, gf, kn, gg, ko, kp, gh, ex int32
	var kq, kr, ks, kt, ku, kv, kw, gi, kx, ky, kz, ey, kA, c4, kB, ez int32
	var kC, kD, b2, c5, kE, gj, kF, kG, kH, eA, kI, gk, kJ, kK, gl, gm int32
	var kL, gn, kM, c6, b3, c7, b4, kN, b5, kO, kP, kQ, kR, kS, bg, kT int32
	var kU, kV, kW, kX, kY, c8, eB, eC, eD, gp, eE, kZ, k0, k1, k2, k3 int32
	var k4, k5, gq, k6, gr, aS, gs, k7, k8, eF, gt, gu, c9, k9, gv, la int32
	var lb, gw, aT, lc, ld, le, lf, lg, lh, li, lj, bh, lk, ll, lm, gx int32
	var ln, eG, lo, da, b6, b7, b8, lp, db, lq, lr, ls, gy, bi, b9, dc int32
	var aK, lt, lu, lv, aL, lw, eH, eI, gz, eJ, gA, gB, ca, cb, dd, lx int32
	var ly, lz, av, bj, cc, cd, ce, lA, gC, lB, lC, gD, de, df, aF, dg int32
	var aG, aH, lD, lE, lF, gE, lG, gF, lH, dh, bk, cf, lI, cg, lJ, lK int32
	var lL, lM, lN, bl, lO, lP, lQ, lR, lS, lT, di, eK, eL, eM, gG, eN int32
	var lU, lV, lW, lX, lY, lZ, l4, gH, l5, gI, aU, gJ, l6, l7, eO, gK int32
	var gL, dj, l8, gM, l9, ma, gN, aV, mb, mc, md, me, mf, mg, mh, mi int32
	var bm, mj, mk, ml, gO, mm, ch, mn, mo, mp, aW, mq, eP, eQ, gP, eR int32
	var gQ, gR, dk, dl, eS, mr, ms, dm, dn, do, dp, dq, dr, ds, mt, gS int32
	var dt, eT, du, dv, eU, dw, dx, mu, gT, mv, dy, E, mw, gU, gV, B int32
	var C, F, G, I, J, K, L, N, aM, D, dz, eV, at, ap, P, Q int32
	var R, mx, my, mz, mA, au, mB, eW, mC, mD, mE, mF, mG, gW, mH, mI int32
	var bn, gX, mJ, mK, mL, mM, mN, mO, mP, gY, mQ, ci, gZ, mR, g0, mS int32
	var eX, mT, g1, mU, mV, g2, mW, g3, mX, mY, g4, eY, mZ, m0, m1, m2 int32
	var m3, m4, m5, g5, m6, m7, m8, eZ, m9, dA, na, nb, g6, e0, nc, nd int32
	var cj, ck, dB, ne, nf, ng, O, dC, dD, nh, g7, aN, bo, ni, nj, nk int32
	var nl, ar, nm, nn, no, cl, dE, np, nq, nr, cm, e1, g8, e2, g9, cn int32
	var dF, dG, ns, nt, nu, e3, e4, e5, aX, nv, ha, hb, nw, nx, ao, ny int32
	var hc, co, cp, nz, nA, nB, nC, cq, cr, nD, nE, nF, hd, he, nG, nH int32
	var cs, hf, nI, e6, nJ, e7, hg, hh, hi, hj, hk, e8, e9, ct, nK, nL int32
	var nM, cu, cv, nN, nO, nP, hl, cw, fa, fb, nQ, hm, hn, ho, hp, fc int32
	var fd, nR, hq, nS, dH, dI, nT, nU, nV, dJ, nW, nX, hr, nY, hs, nZ int32
	var cx, dK, cy, cz, cA, cB, cC, n0, ht, fe, n1, n2, n3, n4, n5, aI int32
	var n6, n7, n8, n9, oa, ob, oc, od, oe, dL, ff, fg, fh, fi, fj, fk int32
	var fl, hu, of, og, oh, oi, oj, ok, ol, hv, om, hw, aY, hx, on, oo int32
	var fm, hy, hz, dM, op, hA, oq, or, hB, ay, os, ot, ou, ov, ow, ox int32
	var oy, oz, aJ, oA, oB, oC, hC, oD, fn, oE, dN, dO, dP, dQ, dR, dS int32
	var dT, oF, oG, oH, oI, oJ, hD, cD, W, aZ, as, al, am, an, oK, dU int32
	var oL, hE, oM, oN, fo, oO, dV, oP, oQ, oR, dW, dX, oS, oT, hF, fp int32
	var oU, oV, az, oW, fq, oX, oY, oZ, o0, o1, hG, o2, o3, bp, hH, o4 int32
	var o5, o6, o7, o8, o9, pa, hI, pb, cE, hJ, pc, hK, pd, fr, pe, hL int32
	var pf, pg, hM, ph, hN, pi, pj, hO, fs, pk, pl, pm, pn, po, pp, pq int32
	var hP, pr, ps, pt, ft, pu, dY, pv, fu, pw, px, cF, dZ, py, hQ, pz int32
	var pA, pB, fv, pC, hR, pD, pE, pF, pG, hS, pH, d0, cG, cH, pI, cI int32
	var pJ, pK, pL, pM, pN, bq, pO, pP, pQ, pR, pS, pT, d1, fw, fx, fy int32
	var hT, fz, pU, pV, pW, pX, pY, pZ, p0, hU, p1, hV, a0, hW, p2, p3 int32
	var fA, hX, hY, d2, p4, hZ, p5, p6, h0, a1, p7, p8, p9, qa, qb, qc int32
	var qd, qe, br, qf, qg, qh, h1, qi, fB, qj, cJ, cK, cL, qk, ql, qm int32
	var h2, cM, cN, bs, qn, qo, qp, aA, qq, d3, qr, qs, qt, d4, d5, qu int32
	var qv, fC, h3, qw, cO, fD, h4, fE, h5, d6, fF, fG, qx, qy, bt, cP int32
	var bu, bv, bw, bx, by, bz, qz, h6, h7, h8, d7, aq, d8, d9, bA, a2 int32
	var aO, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, qA, qB, cQ, cR int32
	var ea, qC, qD, qE, eb, fH, h9, ia, qF, ib, qG, ic, fI, qH, id, ie int32
	var qI, ig, ih, ii, ij, qJ, ik, qK, qL, qM, il, qN, ec, ed, fJ, im int32
	var qO, in, qP, ee, ef, eg, eh, ei, fK, fL, qQ, cS, qR, qS, qT, qU int32
	var qV, aB, qW, qX, qY, qZ, q0, q1, q2, q3, q4, q5, ej, fM, fN, fO int32
	var fP, fQ, fR, io, fS, fT, q6, q7, q8, q9, ra, rb, rc, ip, rd, iq int32
	var be, ir, re, rf, fU, is, it, ek, rg, iu, rh, ri, iv, aw, rj, rk int32
	var rl, rm, rn, ro, rp, rq, aC, rr, rs, rt, iw, ru, fV, rv, rw, rx int32
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int32
	var bR, bS, bT, bU, ry, ix, rz, rA, rB, rC, rD, rE, rF, iy, rG, rH int32
	var rI, rJ, rK, rL, rM, iz, rN, rO, fW, rP, iA, iB, rQ, rR, rS, rT int32
	var rU, rV, rW, rX, iC, rY, rZ, r0, r1, r2, r3, r4, iD, iE, iF, iG int32
	var iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW int32
	var r5, iX, r6, r7, r8, r9, sa, sb, sc, iY, sd, se, sf, sg, sh, si int32
	var sj, iZ, sk, sl, bV, fX, sm, i0, sn, so, sp, sq, sr, ss, st, su int32
	var i1, sv, sw, sx, sy, sz, sA, sB, f, g, h, i, j, k, l, n int32
	var o, p, q, r, s, t, u, v, w, x, y, z, A, sC, sD, sE int32
	var sF, sG, sH, T, sI, sJ, sK int32
	var el, sL, sM, i2, sN, em, sO, sP, sQ, sR, sS, sT, sU, sV, sW, sX int64
	var en, sY, sZ, s0, s1, s2, s3 int64
	_, _ = rQ, sn
	X = 0
	i3 = m.G1
	if i3 == 2 {
		goto G
	}
	b = l0
	U = l1
	H = l2
	V = l3
	fY = X
	fZ = X
	f0 = X
	aj = X
	bW = X
	aP = X
	ak = X
	Y = X
	Z = X
	aa = X
	ab = X
	ac = X
	ad = X
	ae = X
	af = X
	ag = X
	ah = X
H:
	jt = m.G1
	if jt == 2 {
		goto I
	}
	e = X
J:
	jA = m.G1
	if jA == 0 {
		goto K
	}
	ai = fY
	d = fZ
	eo = f0
L:
	jC = m.G1
	if jC == 0 {
		goto M
	}
	cT = ai
	eq = eo
	er = bW
	es = aP
N:
	jK = m.G1
	if jK == 0 {
		goto O
	}
	bX = cT
	bY = eq
	bZ = er
	b0 = es
P:
	jN = m.G1
	f7 = 0
	if base.B2i32(jN == f7)|base.B2i32(e == f7) != 0 {
		goto Q
	}
R:
	jP = m.G1
	if jP == 0 {
		eu = bX
		c3 = bY
		aD = bZ
		aE = b0
		goto n
	}
	f8 = bX
	cU = bY
	cV = bZ
	cW = b0
S:
	jQ = m.G1
	if jQ != 0 {
		goto T
	}
	cX = d + 96
U:
	jR = m.G1
	if base.B2i32(jR == 0)|base.B2i32(e == 1) != 0 {
		goto V
	}
	cY = cX
W:
	jU = m.G1
	if jU == 0 {
		goto X
	}
	cZ = cY
	c0 = cU
	c1 = cV
	c2 = cW
Y:
	jY = m.G1
	if base.B2i32(jY == 0)|base.B2i32(e == 2) != 0 {
		goto Z
	}
aa:
	eu = cZ
	c3 = c0
	aD = c1
	aE = c2
n:
	j0 = m.G1
	if j0 == 0 {
		goto ab
	}
	ax = eu
ac:
	j2 = m.G1
	if base.B2i32(j2 == 0)|base.B2i32(e == 3) != 0 {
		goto ad
	}
	c4 = c3
ae:
	kB = m.G1
	if kB == 0 {
		goto af
	}
	b2 = ax
	c5 = c4
ag:
	kE = m.G1
	if b2 != 0 {
		goto ah
	}
	gj = 1
ai:
	if gj != 0 {
		goto aj
	}
	gk = b2
ak:
	kJ = m.G1
	if kJ == 0 {
		goto al
	}
	c6 = gk
	b3 = c5
	c7 = aD
	b4 = aE
am:
	kN = m.G1
	if base.B2i32(kN == 0)|base.B2i32(e == 5) != 0 {
		goto an
	}
	eG = c6
ao:
	lo = m.G1
	if lo == 0 {
		bi = eG
		b9 = b3
		dc = c7
		aK = b4
		goto o
	}
	da = eG
	b6 = b3
	b7 = c7
	b8 = b4
f:
	lp = m.G1
	if lp != 0 {
		goto ap
	}
	db = (V + 1) & 65535
aq:
	lq = m.G1
	if base.B2i32(lq == 0)|base.B2i32(e == 6) != 0 {
		goto ar
	}
	gy = db
as:
	bi = gy
	b9 = b6
	dc = b7
	aK = b8
o:
	lt = m.G1
	if base.B2i32(lt == 0)|base.B2i32(e == 7) != 0 {
		goto at
	}
	aL = dc
au:
	lw = m.G1
	if lw == 0 {
		goto av
	}
	ca = H
	cb = bi
	dd = b9
aw:
	lx = m.G1
	if base.B2i32(lx == 0)|base.B2i32(e == 8) != 0 {
		goto ax
	}
ay:
	lz = m.G1
	if lz == 0 {
		dm = ca
		dn = cb
		do = dd
		dp = aj
		dq = aL
		dr = aK
		ds = ak
		goto g
	}
	av = ca
	bj = cb
	cc = dd
	cd = aL
	ce = aK
b:
	lA = m.G1
	if lA == 0 {
		goto az
	}
	de = bj
	df = cc
	aF = aj
	dg = cd
	aG = ce
	aH = ak
aA:
	lD = m.G1
	if base.B2i32(lD == 0)|base.B2i32(e == 9) != 0 {
		goto aB
	}
aC:
	lF = m.G1
	if lF == 0 {
		goto aD
	}
	dh = de
	bk = df
	cf = dg
aE:
	lI = m.G1
	if base.B2i32(lI == 0)|base.B2i32(e == 10) != 0 {
		goto aF
	}
	ch = dh
aG:
	mn = m.G1
	if base.B2i32(mn == 0)|base.B2i32(e == 11) != 0 {
		goto aH
	}
	aW = cf
aI:
	mq = m.G1
	if mq == 0 {
		goto aJ
	}
	dk = av
	dl = ch
	eS = bk
aK:
	mr = m.G1
	if base.B2i32(mr == 0)|base.B2i32(e == 12) != 0 {
		goto aL
	}
aM:
	dm = dk
	dn = dl
	do = eS
	dp = aF
	dq = aW
	dr = aG
	ds = aH
g:
	mt = m.G1
	if mt != 0 {
		goto aN
	}
	gS = 0
aO:
	dt = gS
	eT = dn
	du = do
	dv = dp
	eU = dq
	dw = dr
	dx = ds
p:
	mu = m.G1
	if mu == 0 {
		goto aP
	}
	dy = eT
	E = eU
aQ:
	mw = m.G1
	if mw == 0 {
		goto aR
	}
	gV = V
	B = du
	C = dw
	F = dx
	G = Z
	I = aa
	J = ab
	K = ac
	L = ad
	N = ae
aS:
	aM = U
	D = dt
	dz = gV
	eV = dy
	at = dv
	ap = Y
	P = af
	Q = ag
	R = ah
aT:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	mx = m.G1
	if base.B2i32(mx == 0)|base.B2i32(e == 13) != 0 {
		goto aU
	}
aV:
	mz = m.G1
	if mz == 0 {
		goto aW
	}
	au = eV
aX:
	mB = m.G1
	if base.B2i32(mB == 0)|base.B2i32(e == 14) != 0 {
		goto aY
	}
	dA = dz
aZ:
	na = m.G1
	if na == 0 {
		goto a0
	}
	cj = aM
	ck = dA
	dB = au
a1:
	ne = m.G1
	if base.B2i32(ne == 0)|base.B2i32(e == 15) != 0 {
		goto a2
	}
a3:
	ng = m.G1
	if ng == 0 {
		d7 = cj
		aq = D
		d8 = ck
		d9 = dB
		bA = B
		a2 = at
		aO = C
		a3 = F
		a4 = ap
		a5 = G
		a6 = I
		a7 = J
		a8 = K
		a9 = L
		ba = N
		bb = P
		bc = Q
		bd = R
		goto h
	}
	O = cj
	dC = ck
	dD = dB
i:
	nh = m.G1
	if nh == 0 {
		goto a4
	}
	aN = dC
	bo = dD
a5:
	ni = m.G1
	if ni == 0 {
		goto a6
	}
a7:
	nj = m.G1
	if base.B2i32(nj == 0)|base.B2i32(e == 16) != 0 {
		goto a8
	}
	ar = bo
a9:
	nm = m.G1
	if nm == 0 {
		goto ba
	}
	cl = aN
	dE = at
bb:
	np = m.G1
	if base.B2i32(np == 0)|base.B2i32(e == 17) != 0 {
		goto bc
	}
bd:
	nr = m.G1
	if nr == 0 {
		goto be
	}
	cn = cl
	dF = dE
	dG = ap
bf:
	ns = m.G1
	if base.B2i32(ns == 0)|base.B2i32(e == 18) != 0 {
		goto bg
	}
bh:
	nu = m.G1
	if nu == 0 {
		bt = D
		cP = cn
		bu = ar
		bv = dF
		bw = dG
		bx = P
		by = Q
		bz = R
		goto c
	}
	e3 = cn
	e4 = ar
	e5 = dF
	aX = dG
bi:
	nv = m.G1
	if base.B2i32(nv == 0)|base.B2i32(e == 19) != 0 {
		goto bj
	}
	ao = e4
bk:
	ny = m.G1
	if ny == 0 {
		goto bl
	}
	co = e3
	cp = e5
bm:
	nz = m.G1
	if nz == 0 {
		goto bn
	}
	cq = co
	cr = cp
bo:
	nD = m.G1
	if base.B2i32(nD == 0)|base.B2i32(e == 20) != 0 {
		goto bp
	}
bq:
	nF = m.G1
	if nF == 0 {
		cD = cq
		W = ao
		aZ = cr
		as = aX
		al = P
		am = Q
		an = R
		goto d
	}
	hd = cq
	he = cr
br:
	nG = m.G1
	if nG == 0 {
		goto bs
	}
	hi = hd
	hj = he
	hk = aX
bt:
	e8 = hi
	e9 = hj
	ct = hk
q:
	nK = m.G1
	if nK == 0 {
		goto bu
	}
	cu = e8
	cv = e9
bv:
	nN = m.G1
	if base.B2i32(nN == 0)|base.B2i32(e == 21) != 0 {
		goto bw
	}
bx:
	nP = m.G1
	if nP == 0 {
		cD = cu
		W = ao
		aZ = cv
		as = ct
		al = P
		am = Q
		an = R
		goto d
	}
	hl = cu
	cw = ao
	fa = cv
	fb = ct
by:
	nQ = m.G1
	if nQ == 0 {
		goto bz
	}
	hn = hl
bA:
	ho = hn
	hp = cw
	fc = fa
	fd = fb
bB:
	nR = m.G1
	if nR == 0 {
		goto bC
	}
	dH = ho
	dI = hp
bD:
	nT = m.G1
	if base.B2i32(nT == 0)|base.B2i32(e == 22) != 0 {
		goto bE
	}
bF:
	nV = m.G1
	if nV == 0 {
		goto bG
	}
	cx = dH
	dK = dI
	cy = fc
	cz = fd
	cA = P
	cB = Q
	cC = R
bH:
	n0 = m.G1
	if base.B2i32(n0 == 0)|base.B2i32(e == 23) != 0 {
		goto bI
	}
	fn = dK
bJ:
	oE = m.G1
	if oE == 0 {
		cD = cx
		W = fn
		aZ = cy
		as = cz
		al = cA
		am = cB
		an = cC
		goto d
	}
	dN = cx
	dO = fn
	dP = cy
	dQ = cz
	dR = cA
	dS = cB
	dT = cC
bK:
	oF = m.G1
	if base.B2i32(oF == 0)|base.B2i32(e == 24) != 0 {
		goto bL
	}
bM:
	oH = m.G1
	if base.B2i32(oH == 0)|base.B2i32(e == 25) != 0 {
		goto bN
	}
	hD = dO
bO:
	cD = dN
	W = hD
	aZ = dP
	as = dQ
	al = dR
	am = dS
	an = dT
d:
	oK = m.G1
	if oK != 0 {
		goto bP
	}
	dU = d + 96
bQ:
	oL = m.G1
	if base.B2i32(oL == 0)|base.B2i32(e == 26) != 0 {
		goto bR
	}
	fo = dU
bS:
	oO = m.G1
	if oO != 0 {
		goto bT
	}
	dV = base.B2i32(fo == 0)
bU:
	oP = m.G1
	if oP == 0 {
		goto bV
	}
	dW = dV
	dX = aZ
bW:
	oS = m.G1
	if base.B2i32(oS == 0)|base.B2i32(e == 27) != 0 {
		goto bX
	}
bY:
	hF = dW
	fp = dX
bZ:
	oU = m.G1
	if oU == 0 {
		goto b0
	}
	az = hF
b1:
	oW = m.G1
	if base.B2i32(oW == 0)|base.B2i32(e == 28) != 0 {
		goto b2
	}
	dY = fp
b3:
	pv = m.G1
	if pv == 0 {
		goto b4
	}
	cF = az
	dZ = dY
b5:
	py = m.G1
	if cF != 0 {
		goto b6
	}
	hQ = 1
b7:
	if hQ != 0 {
		goto b8
	}
	hR = cF
b9:
	pD = m.G1
	if pD == 0 {
		goto ca
	}
	d0 = hR
	cG = dZ
	cH = as
cb:
	pI = m.G1
	if base.B2i32(pI == 0)|base.B2i32(e == 30) != 0 {
		goto cc
	}
	fB = d0
cd:
	qj = m.G1
	if qj == 0 {
		cM = fB
		cN = cG
		bs = cH
		goto r
	}
	cJ = fB
	cK = cG
	cL = cH
j:
	qk = m.G1
	if base.B2i32(qk == 0)|base.B2i32(e == 31) != 0 {
		goto ce
	}
	h2 = cJ
cf:
	cM = h2
	cN = cK
	bs = cL
r:
	qn = m.G1
	if base.B2i32(qn == 0)|base.B2i32(e == 32) != 0 {
		goto cg
	}
	aA = W
ch:
	qq = m.G1
	if qq != 0 {
		goto ci
	}
	d3 = base.B2i32(D == 0)
cj:
	qr = m.G1
	if qr == 0 {
		goto ck
	}
	d4 = d3
	d5 = cN
cl:
	qu = m.G1
	if base.B2i32(qu == 0)|base.B2i32(e == 33) != 0 {
		goto cm
	}
cn:
	fC = d4
	h3 = d5
co:
	qw = m.G1
	if qw == 0 {
		goto cp
	}
	d6 = fC
	fF = h3
	fG = bs
cq:
	qx = m.G1
	if base.B2i32(qx == 0)|base.B2i32(e == 34) != 0 {
		goto cr
	}
cs:
	bt = D
	cP = d6
	bu = aA
	bv = fF
	bw = fG
	bx = al
	by = am
	bz = an
c:
	qz = m.G1
	if qz == 0 {
		goto ct
	}
	h8 = cP
cu:
	d7 = O
	aq = bt
	d8 = h8
	d9 = bu
	bA = B
	a2 = bv
	aO = C
	a3 = F
	a4 = bw
	a5 = G
	a6 = I
	a7 = J
	a8 = K
	a9 = L
	ba = N
	bb = bx
	bc = by
	bd = bz
h:
	qA = m.G1
	if qA == 0 {
		goto cv
	}
	cQ = d7
	cR = d8
	ea = d9
cw:
	qC = m.G1
	if base.B2i32(qC == 0)|base.B2i32(e == 35) != 0 {
		goto cx
	}
cy:
	qE = m.G1
	if qE == 0 {
		goto cz
	}
	ee = b
	ef = cQ
	eg = cR
	eh = ea
	ei = bA
	fK = E
	fL = aO
cA:
	qQ = m.G1
	if base.B2i32(qQ == 0)|base.B2i32(e == 36) != 0 {
		goto cB
	}
	fV = ee
cC:
	rv = m.G1
	if rv == 0 {
		goto cD
	}
	bB = fV
	bC = ef
	bD = aq
	bE = eg
	bF = eh
	bG = ei
	bH = a2
	bI = fK
	bJ = fL
	bK = a3
	bL = a4
	bM = a5
	bN = a6
	bO = a7
	bP = a8
	bQ = a9
	bR = ba
	bS = bb
	bT = bc
	bU = bd
e:
	ry = m.G1
	if base.B2i32(ry == 0)|base.B2i32(e == 37) != 0 {
		goto cE
	}
cF:
	r4 = m.G1
	if r4 == 0 {
		goto cG
	}
	iD = bB
	iE = bC
	iF = bD
	iG = bE
	iH = bF
	iI = bG
	iJ = bH
	iK = bI
	iL = bJ
	iM = bK
	iN = bL
	iO = bM
	iP = bN
	iQ = bO
	iR = bP
	iS = bQ
	iT = bR
	iU = bS
	iV = bT
	iW = bU
cH:
	r5 = m.G1
	if base.B2i32(r5 == 0)|base.B2i32(e == 38) != 0 {
		goto cI
	}
cJ:
	sB = m.G1
	if sB == 0 {
		goto cK
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 - 84
	i7 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(i7)))
	i8 = *(*int32)(unsafe.Add(a, uint32(S)))
	i9 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	ja = *(*int32)(unsafe.Add(a, uint32(S)+12))
	jb = *(*int32)(unsafe.Add(a, uint32(S)+16))
	jc = *(*int32)(unsafe.Add(a, uint32(S)+20))
	jd = *(*int32)(unsafe.Add(a, uint32(S)+24))
	je = *(*int32)(unsafe.Add(a, uint32(S)+28))
	jf = *(*int32)(unsafe.Add(a, uint32(S)+32))
	jg = *(*int32)(unsafe.Add(a, uint32(S)+36))
	jh = *(*int32)(unsafe.Add(a, uint32(S)+40))
	ji = *(*int32)(unsafe.Add(a, uint32(S)+44))
	jj = *(*int32)(unsafe.Add(a, uint32(S)+48))
	jk = *(*int32)(unsafe.Add(a, uint32(S)+52))
	jl = *(*int32)(unsafe.Add(a, uint32(S)+56))
	jm = *(*int32)(unsafe.Add(a, uint32(S)+60))
	jn = *(*int32)(unsafe.Add(a, uint32(S)+64))
	jo = *(*int32)(unsafe.Add(a, uint32(S)+68))
	jp = *(*int32)(unsafe.Add(a, uint32(S)+72))
	jq = *(*int32)(unsafe.Add(a, uint32(S)+76))
	jr = *(*int32)(unsafe.Add(a, uint32(S)+80))
	js = *(*int32)(unsafe.Add(a, uint32(S)+4))
	b = i8
	U = js
	H = i9
	V = ja
	fY = jb
	fZ = jc
	f0 = jd
	aj = je
	bW = jf
	aP = jg
	ak = jh
	Y = ji
	Z = jj
	aa = jk
	ab = jl
	ac = jm
	ad = jn
	ae = jo
	af = jp
	ag = jq
	ah = jr
	goto H
a:
	sC = m.G2
	sD = *(*int32)(unsafe.Add(a, uint32(sC)))
	*(*int32)(unsafe.Add(a, uint32(sD))) = A
	sE = m.G2
	sF = m.G2
	sG = *(*int32)(unsafe.Add(a, uint32(sF)))
	*(*int32)(unsafe.Add(a, uint32(sE))) = sG + 4
	sH = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(sH)))
	*(*int32)(unsafe.Add(a, uint32(T))) = f
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(T)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(T)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(T)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(T)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(T)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(T)+44)) = q
	*(*int32)(unsafe.Add(a, uint32(T)+48)) = r
	*(*int32)(unsafe.Add(a, uint32(T)+52)) = s
	*(*int32)(unsafe.Add(a, uint32(T)+56)) = t
	*(*int32)(unsafe.Add(a, uint32(T)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(T)+64)) = v
	*(*int32)(unsafe.Add(a, uint32(T)+68)) = w
	*(*int32)(unsafe.Add(a, uint32(T)+72)) = x
	*(*int32)(unsafe.Add(a, uint32(T)+76)) = y
	*(*int32)(unsafe.Add(a, uint32(T)+80)) = z
	sI = m.G2
	sJ = m.G2
	sK = *(*int32)(unsafe.Add(a, uint32(sJ)))
	*(*int32)(unsafe.Add(a, uint32(sI))) = sK + 84
	m.StepsLeft = c
	return 0
I:
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw - 4
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	e = jz
	goto J
K:
	jB = m.G0
	aQ = jB - 176
	m.G0 = aQ
	el = 0
	*(*int64)(unsafe.Add(a, uint32(aQ)+128)) = el
	*(*int32)(unsafe.Add(a, uint32(aQ)+120)) = 0
	*(*int64)(unsafe.Add(a, uint32(aQ)+112)) = el
	*(*int64)(unsafe.Add(a, uint32(aQ)+104)) = el
	*(*int64)(unsafe.Add(a, uint32(aQ)+96)) = el
	f1 = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	ai = f1
	d = aQ
	eo = base.B2i32(109 < uint32(f1))
	goto L
M:
	if eo == 0 {
		goto cL
	}
	jF = base.B2i32(ai == 110)
	if ai == 110 {
		dt = H
		eT = ai
		du = jF
		dv = aj
		eU = bW
		dw = aP
		dx = ak
		goto p
	}
	jG = base.B2i32(ai != 144)
	if ai != 144 {
		av = H
		bj = ai
		cc = jG
		cd = bW
		ce = aP
		goto b
	}
	jH = *(*int32)(unsafe.Add(a, uint32(H+20)))
	if jH != 0 {
		goto cM
	}
	f3 = 1
cN:
	aR = f3
cO:
	f4 = *(*int32)(unsafe.Add(a, uint32(H+36)))
	jI = base.B2i32(aR != f4)
	if aR != f4 {
		av = H
		bj = ai
		cc = jI
		cd = aR
		ce = aP
		goto b
	}
	ep = *(*int32)(unsafe.Add(a, uint32(H+32)))
	jJ = *(*int32)(unsafe.Add(a, uint32(b+172)))
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(aR+(ep+jJ)-1))))
	f6 = base.B2i32(f5 != 58)
	if f5 != 58 {
		av = H
		bj = ai
		cc = f6
		cd = aR
		ce = ep
		goto b
	}
	cT = base.B2i32(ai != 87)
	eq = f6
	er = aR
	es = ep
	goto N
cL:
	jD = base.B2i32(ai == 9)
	if ai == 9 {
		dt = H
		eT = ai
		du = jD
		dv = aj
		eU = bW
		dw = aP
		dx = ak
		goto p
	}
	f2 = 2
	jE = base.B2i32(ai == 87)
	if ai == 87 {
		aR = f2
		goto cO
	}
	av = H
	bj = ai
	cc = jE
	cd = f2
	ce = aP
	goto b
cM:
	f3 = 2
	goto cN
O:
	if cT != 0 {
		f8 = cT
		cU = eq
		cV = er
		cW = es
		goto S
	}
	jL = *(*int32)(unsafe.Add(a, uint32(H+8)))
	jM = *(*int32)(unsafe.Add(a, uint32(H+12)))
	bX = b + 4
	bY = b + 276
	bZ = jM
	b0 = jL
	goto P
Q:
	m.StepsLeft = c - 1
	Fn7578(m, bX, bY, b0, bZ, 237)
	a = m.M
	c = m.StepsLeft
	jO = m.G1
	if jO == 1 {
		f = b
		g = U
		h = H
		i = V
		j = bX
		k = bY
		l = aj
		n = bZ
		o = b0
		p = ak
		q = Y
		r = Z
		s = aa
		t = ab
		u = ac
		v = ad
		w = ae
		x = af
		y = ag
		z = ah
		A = 0
		goto a
	}
	goto R
T:
	cX = f8
	goto U
V:
	et = 1
	m.StepsLeft = c - 1
	jS = Fn7931(m, b, cX, H, et)
	a = m.M
	c = m.StepsLeft
	jT = m.G1
	if jT == et {
		f = b
		g = U
		h = H
		i = V
		j = cX
		k = cU
		l = aj
		n = cV
		o = cW
		p = ak
		q = Y
		r = Z
		s = aa
		t = ab
		u = ac
		v = ad
		w = ae
		x = af
		y = ag
		z = ah
		A = et
		goto a
	}
	cY = jS
	goto W
X:
	jV = base.B2i32(cY == 0)
	if cY == 0 {
		eu = jV
		c3 = cU
		aD = cV
		aE = cW
		goto n
	}
	jW = *(*int32)(unsafe.Add(a, uint32(H+8)))
	jX = *(*int32)(unsafe.Add(a, uint32(H+12)))
	cZ = b + 4
	c0 = b + 276
	c1 = jX
	c2 = jW
	goto Y
Z:
	m.StepsLeft = c - 1
	Fn7578(m, cZ, c0, c2, c1, 236)
	a = m.M
	c = m.StepsLeft
	jZ = m.G1
	if jZ == 1 {
		f = b
		g = U
		h = H
		i = V
		j = cZ
		k = c0
		l = aj
		n = c1
		o = c2
		p = ak
		q = Y
		r = Z
		s = aa
		t = ab
		u = ac
		v = ad
		w = ae
		x = af
		y = ag
		z = ah
		A = 2
		goto a
	}
	goto aa
ab:
	j1 = *(*int32)(unsafe.Add(a, uint32(b+196)))
	ax = j1
	goto ac
ad:
	ev = 0
	j3 = m.G1
	if j3 == 2 {
		goto cP
	}
	bf = ax
	ga = ev
cQ:
	ka = m.G1
	if ka == 2 {
		goto cR
	}
	gb = ev
cS:
	kh = m.G1
	if kh == 0 {
		goto cT
	}
	b1 = ga
	gc = ev
cU:
	ki = m.G1
	if ki == 0 {
		goto cV
	}
	ew = bf
cW:
	kk = m.G1
	ge = 0
	if base.B2i32(kk == ge)|base.B2i32(gb == ge) != 0 {
		goto cX
	}
cY:
	km = m.G1
	if km == 0 {
		goto cZ
	}
	gf = ew
c0:
	kn = m.G1
	if kn == 0 {
		goto c1
	}
	gg = gf
c2:
	ko = m.G1
	if ko == 0 {
		goto c3
	}
	gh = b1
c4:
	ex = gh
s:
	kq = m.G1
	if kq == 0 {
		goto c5
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	kA = m.G1
	if kA == 1 {
		f = b
		g = U
		h = H
		i = V
		j = ax
		k = c3
		l = aj
		n = aD
		o = aE
		p = ak
		q = Y
		r = Z
		s = aa
		t = ab
		u = ac
		v = ad
		w = ae
		x = af
		y = ag
		z = ah
		A = 3
		goto a
	}
	c4 = ey
	goto ae
cP:
	j4 = m.G2
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = j6 - 8
	j7 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(j7)))
	j8 = *(*int32)(unsafe.Add(a, uint32(f9)))
	j9 = *(*int32)(unsafe.Add(a, uint32(f9)+4))
	bf = j8
	ga = j9
	goto cQ
c6:
	kr = m.G2
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = 0
	kt = m.G2
	ku = m.G2
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	*(*int32)(unsafe.Add(a, uint32(kt))) = kv + 4
	kw = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(kw)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = ew
	*(*int32)(unsafe.Add(a, uint32(gi)+4)) = b1
	kx = m.G2
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = kz + 8
	ey = 0
	goto k
cR:
	kb = m.G2
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = kd - 4
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	gb = kg
	goto cS
cT:
	b1 = 0
	gc = bf - 1
	goto cU
cV:
	switch gc {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 16, 18, 36, 41, 84, 85, 86, 117:
	case 10, 56, 157:
		ex = b1
		goto s
	default:
		gg = bf
		goto c2
	case 26, 156, 158, 159, 160, 161, 162, 163:
		gf = bf
		goto c0
	}
	gd = *(*int32)(unsafe.Add(a, uint32(bf*12)+uint32(_consts[91])))
	kj = base.B2i32(gd == 0)
	if gd == 0 {
		ex = b1
		goto s
	}
	ew = kj
	goto cW
cX:
	m.StepsLeft = c - 1
	Fn8100(m, 16893700, 16886404, 13365, 16823413)
	a = m.M
	c = m.StepsLeft
	kl = m.G1
	if kl == 1 {
		goto c6
	}
	goto cY
cZ:
	base.Wasm_trap_unreachable()
	for {
	}
c1:
	ey = 1
	goto k
c3:
	kp = *(*int32)(unsafe.Add(a, uint32(gg*12)+uint32(_consts[91])))
	gh = base.B2i32(kp == 0)
	goto c4
c5:
	ey = ex
	goto k
af:
	if c4 != 0 {
		da = ax
		b6 = c4
		b7 = aD
		b8 = aE
		goto f
	}
	ez = base.B2i32(uint32(ax-165) < 2)
	if uint32(ax-165) < 2 {
		da = ax
		b6 = ez
		b7 = aD
		b8 = aE
		goto f
	}
	kC = base.B2i32(ax == 38)
	if ax == 38 {
		da = kC
		b6 = ez
		b7 = aD
		b8 = aE
		goto f
	}
	kD = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	b2 = base.B2i32(kD != 144)
	c5 = ez
	goto ag
ah:
	gj = kE
	goto ai
aj:
	kF = m.G1
	if base.B2i32(kF == 0)|base.B2i32(e == 4) != 0 {
		goto c7
	}
	eA = b2
c8:
	kI = m.G1
	if kI == 0 {
		bi = eA
		b9 = c5
		dc = aD
		aK = aE
		goto o
	}
	gk = eA
	goto ak
c7:
	m.StepsLeft = c - 1
	kG = Fn7883(m, b, U, H)
	a = m.M
	c = m.StepsLeft
	kH = m.G1
	if kH == 1 {
		f = b
		g = U
		h = H
		i = V
		j = b2
		k = c5
		l = aj
		n = aD
		o = aE
		p = ak
		q = Y
		r = Z
		s = aa
		t = ab
		u = ac
		v = ad
		w = ae
		x = af
		y = ag
		z = ah
		A = 4
		goto a
	}
	eA = kG
	goto c8
al:
	kK = *(*int32)(unsafe.Add(a, uint32(H+12)))
	gl = *(*int32)(unsafe.Add(a, uint32(H+8)))
	gm = b + 28
	kL = *(*int32)(unsafe.Add(a, uint32(gm)))
	gn = kL + 1
	*(*int32)(unsafe.Add(a, uint32(gm))) = gn
	*(*int32)(unsafe.Add(a, uint32(d)+172)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = kK + gl
	kM = *(*int32)(unsafe.Add(a, uint32(b)))
	sL = *(*int64)(unsafe.Add(a, uint32(d)+168))
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = sL
	c6 = kM
	b3 = gn
	c7 = gl
	b4 = d + 88
	goto am
an:
	b5 = 0
	kO = m.G1
	if kO == 2 {
		goto c9
	}
	c8 = c6
	eB = b3
	eC = b4
	eD = b5
	gp = b5
	eE = b5
da:
	kZ = m.G1
	if kZ == 2 {
		goto db
	}
	gq = b5
dc:
	k6 = m.G1
	if k6 == 0 {
		goto dd
	}
	aS = gp
	gs = b5
de:
	k7 = m.G1
	if k7 == 0 {
		goto df
	}
dg:
	k9 = m.G1
	gv = 0
	if base.B2i32(k9 == gv)|base.B2i32(gq == gv) != 0 {
		goto dh
	}
	gw = aS
di:
	aT = gw
dj:
	lc = m.G1
	if lc == 0 {
		goto dk
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ln = m.G1
	if ln == 1 {
		f = b
		g = U
		h = H
		i = V
		j = c6
		k = b3
		l = aj
		n = c7
		o = b4
		p = ak
		q = Y
		r = Z
		s = aa
		t = ab
		u = ac
		v = ad
		w = ae
		x = af
		y = ag
		z = ah
		A = 5
		goto a
	}
	eG = gx
	goto ao
c9:
	kP = m.G2
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = kR - 24
	kS = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(kS)))
	kT = *(*int32)(unsafe.Add(a, uint32(bg)))
	kU = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	kV = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	kW = *(*int32)(unsafe.Add(a, uint32(bg)+16))
	kX = *(*int32)(unsafe.Add(a, uint32(bg)+20))
	kY = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	c8 = kT
	eB = kY
	eC = kV
	eD = kW
	gp = kX
	eE = kU
	goto da
dl:
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = 0
	lg = m.G2
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = li + 4
	lj = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = c8
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = eB
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = eE
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = eC
	*(*int32)(unsafe.Add(a, uint32(bh)+16)) = eD
	*(*int32)(unsafe.Add(a, uint32(bh)+20)) = aS
	lk = m.G2
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = lm + 24
	gx = 0
	goto t
db:
	k0 = m.G2
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = k2 - 4
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	gq = k5
	goto dc
dd:
	gr = *(*int32)(unsafe.Add(a, uint32(c8)))
	aS = gr
	gs = base.B2i32(gr == 0)
	goto de
df:
	if gs != 0 {
		goto u
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(aS+4)))
	eF = *(*int32)(unsafe.Add(a, uint32(aS+8)))
	gt = k8 - eF
	gu = aS + eF
	c9 = (-12 - gu) & 3
	if uint32(gt) < uint32(c9) {
		goto u
	}
	if !(uint32(gt-c9) < 20) {
		*(*int32)(unsafe.Add(a, uint32(aS+8))) = c9 + eF + 20
		aT = c9 + (gu + 12)
		goto dj
	}
u:
	goto dg
dh:
	m.StepsLeft = c - 1
	la = Fn7533(m, c8, 20, 4)
	a = m.M
	c = m.StepsLeft
	lb = m.G1
	if lb == 1 {
		goto dl
	}
	gw = la
	goto di
dk:
	*(*int32)(unsafe.Add(a, uint32(aT)+16)) = eD
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = eB
	*(*uint16)(unsafe.Add(a, uint32(aT)+2)) = uint16(eE)
	ld = 51
	*(*uint16)(unsafe.Add(a, uint32(aT))) = uint16(ld)
	sM = *(*int64)(unsafe.Add(a, uint32(eC)))
	*(*int64)(unsafe.Add(a, uint32(aT)+8)) = sM
	gx = aT
	goto t
ap:
	db = da
	goto aq
ar:
	m.StepsLeft = c - 1
	lr = Fn7824(m, b, U, 0, 227, db)
	a = m.M
	c = m.StepsLeft
	ls = m.G1
	if ls == 1 {
		f = b
		g = U
		h = H
		i = V
		j = db
		k = b6
		l = aj
		n = b7
		o = b8
		p = ak
		q = Y
		r = Z
		s = aa
		t = ab
		u = ac
		v = ad
		w = ae
		x = af
		y = ag
		z = ah
		A = 6
		goto a
	}
	gy = lr
	goto as
at:
	m.StepsLeft = c - 1
	lu = Fn7727(m, b, H, 0, bi)
	a = m.M
	c = m.StepsLeft
	lv = m.G1
	if lv == 1 {
		f = b
		g = U
		h = H
		i = V
		j = bi
		k = b9
		l = aj
		n = dc
		o = aK
		p = ak
		q = Y
		r = Z
		s = aa
		t = ab
		u = ac
		v = ad
		w = ae
		x = af
		y = ag
		z = ah
		A = 7
		goto a
	}
	aL = lu
	goto au
av:
	eH = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if eH == -1 {
		bB = b
		bC = U
		bD = eH
		bE = V
		bF = bi
		bG = b9
		bH = aj
		bI = aL
		bJ = aK
		bK = ak
		bL = Y
		bM = Z
		bN = aa
		bO = ab
		bP = ac
		bQ = ad
		bR = ae
		bS = af
		bT = ag
		bU = ah
		goto e
	}
	eI = *(*int32)(unsafe.Add(a, uint32(d)+132))
	gz = 0
	eJ = base.B2i32(eI&31 == gz)
	if eJ != gz {
		ca = b + 156
		cb = d + 128
		dd = eJ
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(eI))) = aL
	gA = eI + 4
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = gA
	gB = eH + 1
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = gB
	dm = gB
	dn = gA
	do = eJ
	dp = aj
	dq = aL
	dr = aK
	ds = ak
	goto g
ax:
	m.StepsLeft = c - 1
	Fn7607(m, ca, cb, aL)
	a = m.M
	c = m.StepsLeft
	ly = m.G1
	if ly == 1 {
		f = b
		g = U
		h = ca
		i = V
		j = cb
		k = dd
		l = aj
		n = aL
		o = aK
		p = ak
		q = Y
		r = Z
		s = aa
		t = ab
		u = ac
		v = ad
		w = ae
		x = af
		y = ag
		z = ah
		A = 8
		goto a
	}
	goto ay
az:
	gC = av + 8
	lB = *(*int32)(unsafe.Add(a, uint32(gC)))
	lC = *(*int32)(unsafe.Add(a, uint32(av+12)))
	if bj == 87 {
		goto dm
	}
	gD = 238
dn:
	de = gD
	df = b + 4
	aF = lB
	dg = gC
	aG = b + 276
	aH = lC
	goto aA
dm:
	gD = 237
	goto dn
aB:
	m.StepsLeft = c - 1
	Fn7578(m, df, aG, aF, aH, de)
	a = m.M
	c = m.StepsLeft
	lE = m.G1
	if lE == 1 {
		f = b
		g = U
		h = av
		i = V
		j = de
		k = df
		l = aF
		n = dg
		o = aG
		p = aH
		q = Y
		r = Z
		s = aa
		t = ab
		u = ac
		v = ad
		w = ae
		x = af
		y = ag
		z = ah
		A = 9
		goto a
	}
	goto aC
aD:
	i2 = *(*int64)(unsafe.Add(a, uint32(dg)))
	gE = b + 28
	lG = *(*int32)(unsafe.Add(a, uint32(gE)))
	gF = lG + 1
	*(*int32)(unsafe.Add(a, uint32(gE))) = gF
	*(*int64)(unsafe.Add(a, uint32(d)+168)) = i2
	lH = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = i2
	dh = gF
	bk = d + 80
	cf = lH
	goto aE
aF:
	cg = 0
	lJ = m.G1
	if lJ == 2 {
		goto do
	}
	di = cf
	eK = dh
	eL = bk
	eM = cg
	gG = cg
	eN = cg
dp:
	lU = m.G1
	if lU == 2 {
		goto dq
	}
	gH = cg
dr:
	l5 = m.G1
	if l5 == 0 {
		goto ds
	}
	aU = gG
	gJ = cg
dt:
	l6 = m.G1
	if l6 == 0 {
		goto du
	}
dv:
	l8 = m.G1
	gM = 0
	if base.B2i32(l8 == gM)|base.B2i32(gH == gM) != 0 {
		goto dw
	}
	gN = aU
dx:
	aV = gN
dy:
	mb = m.G1
	if mb == 0 {
		goto dz
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	mm = m.G1
	if mm == 1 {
		f = b
		g = U
		h = av
		i = V
		j = dh
		k = bk
		l = aF
		n = cf
		o = aG
		p = aH
		q = Y
		r = Z
		s = aa
		t = ab
		u = ac
		v = ad
		w = ae
		x = af
		y = ag
		z = ah
		A = 10
		goto a
	}
	ch = gO
	goto aG
do:
	lK = m.G2
	lL = m.G2
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	*(*int32)(unsafe.Add(a, uint32(lK))) = lM - 24
	lN = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(lN)))
	lO = *(*int32)(unsafe.Add(a, uint32(bl)))
	lP = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	lQ = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	lR = *(*int32)(unsafe.Add(a, uint32(bl)+16))
	lS = *(*int32)(unsafe.Add(a, uint32(bl)+20))
	lT = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	di = lO
	eK = lT
	eL = lQ
	eM = lR
	gG = lS
	eN = lP
	goto dp
dA:
	md = m.G2
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	*(*int32)(unsafe.Add(a, uint32(me))) = 0
	mf = m.G2
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mf))) = mh + 4
	mi = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(mi)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = di
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = eK
	*(*int32)(unsafe.Add(a, uint32(bm)+8)) = eN
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = eL
	*(*int32)(unsafe.Add(a, uint32(bm)+16)) = eM
	*(*int32)(unsafe.Add(a, uint32(bm)+20)) = aU
	mj = m.G2
	mk = m.G2
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	*(*int32)(unsafe.Add(a, uint32(mj))) = ml + 24
	gO = 0
	goto v
dq:
	lV = m.G2
	lW = m.G2
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	*(*int32)(unsafe.Add(a, uint32(lV))) = lX - 4
	lY = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	l4 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	gH = l4
	goto dr
ds:
	gI = *(*int32)(unsafe.Add(a, uint32(di)))
	aU = gI
	gJ = base.B2i32(gI == 0)
	goto dt
du:
	if gJ != 0 {
		goto w
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(aU+4)))
	eO = *(*int32)(unsafe.Add(a, uint32(aU+8)))
	gK = l7 - eO
	gL = aU + eO
	dj = (-12 - gL) & 3
	if uint32(gK) < uint32(dj) {
		goto w
	}
	if !(uint32(gK-dj) < 20) {
		*(*int32)(unsafe.Add(a, uint32(aU+8))) = dj + eO + 20
		aV = dj + (gL + 12)
		goto dy
	}
w:
	goto dv
dw:
	m.StepsLeft = c - 1
	l9 = Fn7533(m, di, 20, 4)
	a = m.M
	c = m.StepsLeft
	ma = m.G1
	if ma == 1 {
		goto dA
	}
	gN = l9
	goto dx
dz:
	*(*int32)(unsafe.Add(a, uint32(aV)+16)) = eM
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = eK
	*(*uint16)(unsafe.Add(a, uint32(aV)+2)) = uint16(eN)
	mc = 51
	*(*uint16)(unsafe.Add(a, uint32(aV))) = uint16(mc)
	sN = *(*int64)(unsafe.Add(a, uint32(eL)))
	*(*int64)(unsafe.Add(a, uint32(aV)+8)) = sN
	gO = aV
	goto v
aH:
	m.StepsLeft = c - 1
	mo = Fn7727(m, b, av, 0, ch)
	a = m.M
	c = m.StepsLeft
	mp = m.G1
	if mp == 1 {
		f = b
		g = U
		h = av
		i = V
		j = ch
		k = bk
		l = aF
		n = cf
		o = aG
		p = aH
		q = Y
		r = Z
		s = aa
		t = ab
		u = ac
		v = ad
		w = ae
		x = af
		y = ag
		z = ah
		A = 11
		goto a
	}
	aW = mo
	goto aI
aJ:
	eP = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if eP == -1 {
		bB = b
		bC = U
		bD = eP
		bE = V
		bF = ch
		bG = bk
		bH = aF
		bI = aW
		bJ = aG
		bK = aH
		bL = Y
		bM = Z
		bN = aa
		bO = ab
		bP = ac
		bQ = ad
		bR = ae
		bS = af
		bT = ag
		bU = ah
		goto e
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(d)+132))
	gP = 0
	eR = base.B2i32(eQ&31 == gP)
	if eR != gP {
		dk = b + 156
		dl = d + 128
		eS = eR
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(eQ))) = aW
	gQ = eQ + 4
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = gQ
	gR = eP + 1
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = gR
	dm = gR
	dn = gQ
	do = eR
	dp = aF
	dq = aW
	dr = aG
	ds = aH
	goto g
aL:
	m.StepsLeft = c - 1
	Fn7607(m, dk, dl, aW)
	a = m.M
	c = m.StepsLeft
	ms = m.G1
	if ms == 1 {
		f = b
		g = U
		h = dk
		i = V
		j = dl
		k = eS
		l = aF
		n = aW
		o = aG
		p = aH
		q = Y
		r = Z
		s = aa
		t = ab
		u = ac
		v = ad
		w = ae
		x = af
		y = ag
		z = ah
		A = 12
		goto a
	}
	goto aM
aN:
	gS = dm
	goto aO
aP:
	gT = b + 196
	mv = *(*int32)(unsafe.Add(a, uint32(gT)))
	dy = base.B2i32(mv != 3)
	E = gT
	goto aQ
aR:
	if dy != 0 {
		d7 = U
		aq = dt
		d8 = V
		d9 = dy
		bA = du
		a2 = dv
		aO = dw
		a3 = dx
		a4 = Y
		a5 = Z
		a6 = aa
		a7 = ab
		a8 = ac
		a9 = ad
		ba = ae
		bb = af
		bc = ag
		bd = ah
		goto h
	}
	gU = V + 1
	gV = gU
	B = b + 276
	C = b + 4
	F = b + 28
	G = b + 172
	I = b + 156
	J = b + 184
	K = gU & 65535
	L = b + 192
	N = b + 188
	goto aS
aU:
	m.StepsLeft = c - 1
	Fn7722(m, b)
	a = m.M
	c = m.StepsLeft
	my = m.G1
	if my == 1 {
		f = b
		g = aM
		h = D
		i = dz
		j = eV
		k = B
		l = at
		n = E
		o = C
		p = F
		q = ap
		r = G
		s = I
		t = J
		u = K
		v = L
		w = N
		x = P
		y = Q
		z = R
		A = 13
		goto a
	}
	goto aV
aW:
	mA = *(*int32)(unsafe.Add(a, uint32(E)))
	au = mA
	goto aX
aY:
	eW = 0
	mC = m.G1
	if mC == 2 {
		goto dB
	}
	bn = au
	gX = eW
dC:
	mJ = m.G1
	if mJ == 2 {
		goto dD
	}
	gY = eW
dE:
	mQ = m.G1
	if mQ == 0 {
		goto dF
	}
	ci = gX
	gZ = eW
dG:
	mR = m.G1
	if mR == 0 {
		goto dH
	}
	eX = bn
dI:
	mT = m.G1
	g1 = 0
	if base.B2i32(mT == g1)|base.B2i32(gY == g1) != 0 {
		goto dJ
	}
dK:
	mV = m.G1
	if mV == 0 {
		goto dL
	}
	g2 = eX
dM:
	mW = m.G1
	if mW == 0 {
		goto dN
	}
	g3 = g2
dO:
	mX = m.G1
	if mX == 0 {
		goto dP
	}
	g4 = ci
dQ:
	eY = g4
x:
	mZ = m.G1
	if mZ == 0 {
		goto dR
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m9 = m.G1
	if m9 == 1 {
		f = b
		g = aM
		h = D
		i = dz
		j = au
		k = B
		l = at
		n = E
		o = C
		p = F
		q = ap
		r = G
		s = I
		t = J
		u = K
		v = L
		w = N
		x = P
		y = Q
		z = R
		A = 14
		goto a
	}
	dA = eZ
	goto aZ
dB:
	mD = m.G2
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mD))) = mF - 8
	mG = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(mG)))
	mH = *(*int32)(unsafe.Add(a, uint32(gW)))
	mI = *(*int32)(unsafe.Add(a, uint32(gW)+4))
	bn = mH
	gX = mI
	goto dC
dS:
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(m1))) = 0
	m2 = m.G2
	m3 = m.G2
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	*(*int32)(unsafe.Add(a, uint32(m2))) = m4 + 4
	m5 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(m5)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = eX
	*(*int32)(unsafe.Add(a, uint32(g5)+4)) = ci
	m6 = m.G2
	m7 = m.G2
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	*(*int32)(unsafe.Add(a, uint32(m6))) = m8 + 8
	eZ = 0
	goto l
dD:
	mK = m.G2
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	*(*int32)(unsafe.Add(a, uint32(mK))) = mM - 4
	mN = m.G2
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	gY = mP
	goto dE
dF:
	ci = 0
	gZ = bn - 1
	goto dG
dH:
	switch gZ {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 16, 18, 36, 41, 84, 85, 86, 117:
	case 10, 56, 157:
		eY = ci
		goto x
	default:
		g3 = bn
		goto dO
	case 26, 156, 158, 159, 160, 161, 162, 163:
		g2 = bn
		goto dM
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(bn*12)+uint32(_consts[91])))
	mS = base.B2i32(g0 == 0)
	if g0 == 0 {
		eY = ci
		goto x
	}
	eX = mS
	goto dI
dJ:
	m.StepsLeft = c - 1
	Fn8100(m, 16893700, 16886404, 13365, 16823413)
	a = m.M
	c = m.StepsLeft
	mU = m.G1
	if mU == 1 {
		goto dS
	}
	goto dK
dL:
	base.Wasm_trap_unreachable()
	for {
	}
dN:
	eZ = 1
	goto l
dP:
	mY = *(*int32)(unsafe.Add(a, uint32(g3*12)+uint32(_consts[91])))
	g4 = base.B2i32(mY == 0)
	goto dQ
dR:
	eZ = eY
	goto l
a0:
	if dA != 0 {
		O = aM
		dC = dA
		dD = au
		goto i
	}
	nb = base.B2i32(uint32(au-165) < 2)
	if uint32(au-165) < 2 {
		O = aM
		dC = nb
		dD = au
		goto i
	}
	g6 = base.B2i32(au == 38)
	if au == 38 {
		O = aM
		dC = g6
		dD = au
		goto i
	}
	if D != 0 {
		e0 = *(*int32)(unsafe.Add(a, uint32(b+200)))
		nc = *(*int32)(unsafe.Add(a, uint32(b+172)))
		nd = *(*int32)(unsafe.Add(a, uint32(b+204)))
		cj = e0 - nc
		ck = nd - e0
		dB = e0
		goto a1
	}
	d7 = aM
	aq = 0
	d8 = g6
	d9 = au
	bA = B
	a2 = at
	aO = C
	a3 = F
	a4 = ap
	a5 = G
	a6 = I
	a7 = J
	a8 = K
	a9 = L
	ba = N
	bb = P
	bc = Q
	bd = R
	goto h
a2:
	m.StepsLeft = c - 1
	Fn7578(m, C, B, cj, ck, 232)
	a = m.M
	c = m.StepsLeft
	nf = m.G1
	if nf == 1 {
		f = b
		g = cj
		h = D
		i = ck
		j = dB
		k = B
		l = at
		n = E
		o = C
		p = F
		q = ap
		r = G
		s = I
		t = J
		u = K
		v = L
		w = N
		x = P
		y = Q
		z = R
		A = 15
		goto a
	}
	goto a3
a4:
	g7 = *(*int32)(unsafe.Add(a, uint32(E)))
	aN = g7 - 153
	bo = g7
	goto a5
a6:
	switch aN {
	case 0:
		e3 = aN
		e4 = bo
		e5 = at
		aX = ap
		goto bi
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		ho = aN
		hp = bo
		fc = at
		fd = ap
		goto bB
	case 13:
	default:
		hl = aN
		cw = bo
		fa = at
		fb = ap
		goto by
	}
	goto a7
a8:
	m.StepsLeft = c - 1
	nk = Fn7879(m, b, O)
	a = m.M
	c = m.StepsLeft
	nl = m.G1
	if nl == 1 {
		f = b
		g = O
		h = D
		i = aN
		j = bo
		k = B
		l = at
		n = E
		o = C
		p = F
		q = ap
		r = G
		s = I
		t = J
		u = K
		v = L
		w = N
		x = P
		y = Q
		z = R
		A = 16
		goto a
	}
	ar = nk
	goto a9
ba:
	if D != 0 {
		nn = *(*int32)(unsafe.Add(a, uint32(ar+12)))
		no = *(*int32)(unsafe.Add(a, uint32(ar+8)))
		cl = no
		dE = nn
		goto bb
	}
	bt = ar
	cP = aN
	bu = ar
	bv = at
	bw = ap
	bx = P
	by = Q
	bz = R
	goto c
bc:
	m.StepsLeft = c - 1
	Fn7578(m, C, B, cl, dE, 232)
	a = m.M
	c = m.StepsLeft
	nq = m.G1
	if nq == 1 {
		f = b
		g = O
		h = D
		i = cl
		j = ar
		k = B
		l = dE
		n = E
		o = C
		p = F
		q = ap
		r = G
		s = I
		t = J
		u = K
		v = L
		w = N
		x = P
		y = Q
		z = R
		A = 17
		goto a
	}
	goto bd
be:
	cm = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if cm == -1 {
		bB = b
		bC = O
		bD = D
		bE = cl
		bF = ar
		bG = B
		bH = cm
		bI = E
		bJ = C
		bK = F
		bL = ap
		bM = G
		bN = I
		bO = J
		bP = K
		bQ = L
		bR = N
		bS = P
		bT = Q
		bU = R
		goto e
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(d)+132))
	g8 = 0
	e2 = base.B2i32(e1&31 == g8)
	if e2 != g8 {
		cn = d + 128
		dF = cm
		dG = e2
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(e1))) = ar
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = e1 + 4
	g9 = cm + 1
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = g9
	bt = D
	cP = g9
	bu = ar
	bv = cm
	bw = e2
	bx = P
	by = Q
	bz = R
	goto c
bg:
	m.StepsLeft = c - 1
	Fn7607(m, I, cn, ar)
	a = m.M
	c = m.StepsLeft
	nt = m.G1
	if nt == 1 {
		f = b
		g = O
		h = D
		i = cn
		j = ar
		k = B
		l = dF
		n = E
		o = C
		p = F
		q = dG
		r = G
		s = I
		t = J
		u = K
		v = L
		w = N
		x = P
		y = Q
		z = R
		A = 18
		goto a
	}
	goto bh
bj:
	ha = 0
	hb = 1
	m.StepsLeft = c - 1
	nw = Fn7776(m, b, ha, ha, hb, K)
	a = m.M
	c = m.StepsLeft
	nx = m.G1
	if nx == hb {
		f = b
		g = O
		h = D
		i = e3
		j = e4
		k = B
		l = e5
		n = E
		o = C
		p = F
		q = aX
		r = G
		s = I
		t = J
		u = K
		v = L
		w = N
		x = P
		y = Q
		z = R
		A = 19
		goto a
	}
	ao = nw
	goto bk
bl:
	hc = int32(*(*uint16)(unsafe.Add(a, uint32(ao))))
	co = hc
	cp = base.B2i32(hc == 144)
	goto bm
bn:
	if cp != 0 {
		hd = co
		he = cp
		goto br
	}
	nA = base.B2i32(co != 87)
	if co != 87 {
		e8 = nA
		e9 = cp
		ct = aX
		goto q
	}
	nB = *(*int32)(unsafe.Add(a, uint32(ao+12)))
	nC = *(*int32)(unsafe.Add(a, uint32(ao+8)))
	cq = nC
	cr = nB
	goto bo
bp:
	m.StepsLeft = c - 1
	Fn7578(m, C, B, cq, cr, 237)
	a = m.M
	c = m.StepsLeft
	nE = m.G1
	if nE == 1 {
		f = b
		g = O
		h = D
		i = cq
		j = ao
		k = B
		l = cr
		n = E
		o = C
		p = F
		q = aX
		r = G
		s = I
		t = J
		u = K
		v = L
		w = N
		x = P
		y = Q
		z = R
		A = 20
		goto a
	}
	goto bq
bs:
	nH = *(*int32)(unsafe.Add(a, uint32(ao+20)))
	if nH != 0 {
		goto dT
	}
	cs = 1
dU:
	hf = *(*int32)(unsafe.Add(a, uint32(ao+36)))
	nI = base.B2i32(cs != hf)
	if cs != hf {
		e8 = cs
		e9 = nI
		ct = aX
		goto q
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(ao+32)))
	nJ = *(*int32)(unsafe.Add(a, uint32(G)))
	e7 = e6 + nJ
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(e7+cs-1))))
	hh = base.B2i32(hg == 58)
	if hg == 58 {
		cD = hh
		W = ao
		aZ = e7
		as = e6
		al = P
		am = Q
		an = R
		goto d
	}
	hi = hh
	hj = e7
	hk = e6
	goto bt
dT:
	cs = 2
	goto dU
bu:
	nL = *(*int32)(unsafe.Add(a, uint32(ao+12)))
	nM = *(*int32)(unsafe.Add(a, uint32(ao+8)))
	cu = nM
	cv = nL
	goto bv
bw:
	m.StepsLeft = c - 1
	Fn7578(m, C, B, cu, cv, 241)
	a = m.M
	c = m.StepsLeft
	nO = m.G1
	if nO == 1 {
		f = b
		g = O
		h = D
		i = cu
		j = ao
		k = B
		l = cv
		n = E
		o = C
		p = F
		q = ct
		r = G
		s = I
		t = J
		u = K
		v = L
		w = N
		x = P
		y = Q
		z = R
		A = 21
		goto a
	}
	goto bx
bz:
	hm = base.B2i32(cw == 116)
	if cw == 116 {
		dN = hm
		dO = cw
		dP = fa
		dQ = fb
		dR = P
		dS = Q
		dT = R
		goto bK
	}
	hn = hm
	goto bA
bC:
	hq = *(*int32)(unsafe.Add(a, uint32(L)))
	nS = *(*int32)(unsafe.Add(a, uint32(G)))
	dH = hq - nS
	dI = hq
	goto bD
bE:
	m.StepsLeft = c - 1
	Fn7578(m, C, B, dH, 0, 241)
	a = m.M
	c = m.StepsLeft
	nU = m.G1
	if nU == 1 {
		f = b
		g = O
		h = D
		i = dH
		j = dI
		k = B
		l = fc
		n = E
		o = C
		p = F
		q = fd
		r = G
		s = I
		t = J
		u = K
		v = L
		w = N
		x = P
		y = Q
		z = R
		A = 22
		goto a
	}
	goto bF
bG:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(J))) = dJ
	*(*int32)(unsafe.Add(a, uint32(N))) = dI
	nW = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = dJ
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = 18029704
	nX = *(*int32)(unsafe.Add(a, uint32(F)))
	hr = nX + 1
	*(*int32)(unsafe.Add(a, uint32(F))) = hr
	*(*int32)(unsafe.Add(a, uint32(d)+172)) = dJ
	nY = *(*int32)(unsafe.Add(a, uint32(G)))
	hs = nW - nY
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = hs
	em = 0
	*(*int64)(unsafe.Add(a, uint32(d)+160)) = em
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = dJ
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = hs
	*(*int64)(unsafe.Add(a, uint32(d)+144)) = em
	nZ = *(*int32)(unsafe.Add(a, uint32(b)))
	sO = *(*int64)(unsafe.Add(a, uint32(d)+168))
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = sO
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = em
	sP = *(*int64)(unsafe.Add(a, uint32(d)+152))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = sP
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = em
	sQ = *(*int64)(unsafe.Add(a, uint32(d)+136))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = sQ
	cx = hr
	dK = nZ
	cy = d + 72
	cz = d - -64
	cA = d + 56
	cB = d + 48
	cC = d + 40
	goto bH
bI:
	ht = 2
	fe = 0
	n1 = m.G1
	if n1 == ht {
		goto dV
	}
	dL = dK
	ff = cx
	fg = ht
	fh = cy
	fi = cz
	fj = cA
	fk = cB
	fl = cC
	hu = fe
dW:
	of = m.G1
	if of == 2 {
		goto dX
	}
	hv = fe
dY:
	om = m.G1
	if om == 0 {
		goto dZ
	}
	aY = hu
	hx = fe
d0:
	on = m.G1
	if on == 0 {
		goto d1
	}
d2:
	op = m.G1
	hA = 0
	if base.B2i32(op == hA)|base.B2i32(hv == hA) != 0 {
		goto d3
	}
	hB = aY
d4:
	ay = hB
d5:
	os = m.G1
	if os == 0 {
		goto d6
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	oD = m.G1
	if oD == 1 {
		f = b
		g = O
		h = D
		i = cx
		j = dK
		k = B
		l = cy
		n = E
		o = C
		p = F
		q = cz
		r = G
		s = I
		t = J
		u = K
		v = L
		w = N
		x = cA
		y = cB
		z = cC
		A = 23
		goto a
	}
	fn = hC
	goto bJ
dV:
	n2 = m.G2
	n3 = m.G2
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	*(*int32)(unsafe.Add(a, uint32(n2))) = n4 - 36
	n5 = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(n5)))
	n6 = *(*int32)(unsafe.Add(a, uint32(aI)))
	n7 = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	n8 = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	n9 = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	oa = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	ob = *(*int32)(unsafe.Add(a, uint32(aI)+24))
	oc = *(*int32)(unsafe.Add(a, uint32(aI)+28))
	od = *(*int32)(unsafe.Add(a, uint32(aI)+32))
	oe = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	dL = n6
	ff = oe
	fg = n7
	fh = n8
	fi = n9
	fj = oa
	fk = ob
	fl = oc
	hu = od
	goto dW
d7:
	ou = m.G2
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	*(*int32)(unsafe.Add(a, uint32(ov))) = 0
	ow = m.G2
	ox = m.G2
	oy = *(*int32)(unsafe.Add(a, uint32(ox)))
	*(*int32)(unsafe.Add(a, uint32(ow))) = oy + 4
	oz = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(oz)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dL
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = ff
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = fg
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = fh
	*(*int32)(unsafe.Add(a, uint32(aJ)+16)) = fi
	*(*int32)(unsafe.Add(a, uint32(aJ)+20)) = fj
	*(*int32)(unsafe.Add(a, uint32(aJ)+24)) = fk
	*(*int32)(unsafe.Add(a, uint32(aJ)+28)) = fl
	*(*int32)(unsafe.Add(a, uint32(aJ)+32)) = aY
	oA = m.G2
	oB = m.G2
	oC = *(*int32)(unsafe.Add(a, uint32(oB)))
	*(*int32)(unsafe.Add(a, uint32(oA))) = oC + 36
	hC = 0
	goto y
dX:
	og = m.G2
	oh = m.G2
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	*(*int32)(unsafe.Add(a, uint32(og))) = oi - 4
	oj = m.G2
	ok = *(*int32)(unsafe.Add(a, uint32(oj)))
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	hv = ol
	goto dY
dZ:
	hw = *(*int32)(unsafe.Add(a, uint32(dL)))
	aY = hw
	hx = base.B2i32(hw == 0)
	goto d0
d1:
	if hx != 0 {
		goto z
	}
	oo = *(*int32)(unsafe.Add(a, uint32(aY+4)))
	fm = *(*int32)(unsafe.Add(a, uint32(aY+8)))
	hy = oo - fm
	hz = aY + fm
	dM = (-12 - hz) & 3
	if uint32(hy) < uint32(dM) {
		goto z
	}
	if !(uint32(hy-dM) < 48) {
		*(*int32)(unsafe.Add(a, uint32(aY+8))) = dM + fm + 48
		ay = dM + (hz + 12)
		goto d5
	}
z:
	goto d2
d3:
	m.StepsLeft = c - 1
	oq = Fn7533(m, dL, 48, 4)
	a = m.M
	c = m.StepsLeft
	or = m.G1
	if or == 1 {
		goto d7
	}
	hB = oq
	goto d4
d6:
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = ff
	*(*uint16)(unsafe.Add(a, uint32(ay)+2)) = uint16(fg)
	ot = 144
	*(*uint16)(unsafe.Add(a, uint32(ay))) = uint16(ot)
	sR = *(*int64)(unsafe.Add(a, uint32(fl)))
	*(*int64)(unsafe.Add(a, uint32(ay)+40)) = sR
	sS = *(*int64)(unsafe.Add(a, uint32(fk)))
	*(*int64)(unsafe.Add(a, uint32(ay)+32)) = sS
	sT = *(*int64)(unsafe.Add(a, uint32(fj)))
	*(*int64)(unsafe.Add(a, uint32(ay)+24)) = sT
	sU = *(*int64)(unsafe.Add(a, uint32(fi)))
	*(*int64)(unsafe.Add(a, uint32(ay)+16)) = sU
	sV = *(*int64)(unsafe.Add(a, uint32(fh)))
	*(*int64)(unsafe.Add(a, uint32(ay)+8)) = sV
	hC = ay
	goto y
bL:
	m.StepsLeft = c - 1
	Fn7722(m, b)
	a = m.M
	c = m.StepsLeft
	oG = m.G1
	if oG == 1 {
		f = b
		g = O
		h = D
		i = dN
		j = dO
		k = B
		l = dP
		n = E
		o = C
		p = F
		q = dQ
		r = G
		s = I
		t = J
		u = K
		v = L
		w = N
		x = dR
		y = dS
		z = dT
		A = 24
		goto a
	}
	goto bM
bN:
	m.StepsLeft = c - 1
	oI = Fn7868(m, b, J)
	a = m.M
	c = m.StepsLeft
	oJ = m.G1
	if oJ == 1 {
		f = b
		g = O
		h = D
		i = dN
		j = dO
		k = B
		l = dP
		n = E
		o = C
		p = F
		q = dQ
		r = G
		s = I
		t = J
		u = K
		v = L
		w = N
		x = dR
		y = dS
		z = dT
		A = 25
		goto a
	}
	hD = oI
	goto bO
bP:
	dU = cD
	goto bQ
bR:
	hE = 1
	m.StepsLeft = c - 1
	oM = Fn7931(m, b, dU, W, hE)
	a = m.M
	c = m.StepsLeft
	oN = m.G1
	if oN == hE {
		f = b
		g = O
		h = D
		i = dU
		j = W
		k = B
		l = aZ
		n = E
		o = C
		p = F
		q = as
		r = G
		s = I
		t = J
		u = K
		v = L
		w = N
		x = al
		y = am
		z = an
		A = 26
		goto a
	}
	fo = oM
	goto bS
bT:
	dV = fo
	goto bU
bV:
	if dV != 0 {
		hF = dV
		fp = aZ
		goto bZ
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(W+12)))
	oR = *(*int32)(unsafe.Add(a, uint32(W+8)))
	dW = oR
	dX = oQ
	goto bW
bX:
	m.StepsLeft = c - 1
	Fn7578(m, C, B, dW, dX, 236)
	a = m.M
	c = m.StepsLeft
	oT = m.G1
	if oT == 1 {
		f = b
		g = O
		h = D
		i = dW
		j = W
		k = B
		l = dX
		n = E
		o = C
		p = F
		q = as
		r = G
		s = I
		t = J
		u = K
		v = L
		w = N
		x = al
		y = am
		z = an
		A = 27
		goto a
	}
	goto bY
b0:
	oV = *(*int32)(unsafe.Add(a, uint32(E)))
	az = oV
	goto b1
b2:
	fq = 0
	oX = m.G1
	if oX == 2 {
		goto d8
	}
	bp = az
	hH = fq
d9:
	o4 = m.G1
	if o4 == 2 {
		goto ea
	}
	hI = fq
eb:
	pb = m.G1
	if pb == 0 {
		goto ec
	}
	cE = hH
	hJ = fq
ed:
	pc = m.G1
	if pc == 0 {
		goto ee
	}
	fr = bp
ef:
	pe = m.G1
	hL = 0
	if base.B2i32(pe == hL)|base.B2i32(hI == hL) != 0 {
		goto eg
	}
eh:
	pg = m.G1
	if pg == 0 {
		goto ei
	}
	hM = fr
ej:
	ph = m.G1
	if ph == 0 {
		goto ek
	}
	hN = hM
el:
	pi = m.G1
	if pi == 0 {
		goto em
	}
	hO = cE
en:
	fs = hO
A:
	pk = m.G1
	if pk == 0 {
		goto eo
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	pu = m.G1
	if pu == 1 {
		f = b
		g = O
		h = D
		i = az
		j = W
		k = B
		l = fp
		n = E
		o = C
		p = F
		q = as
		r = G
		s = I
		t = J
		u = K
		v = L
		w = N
		x = al
		y = am
		z = an
		A = 28
		goto a
	}
	dY = ft
	goto b3
d8:
	oY = m.G2
	oZ = m.G2
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	*(*int32)(unsafe.Add(a, uint32(oY))) = o0 - 8
	o1 = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(o1)))
	o2 = *(*int32)(unsafe.Add(a, uint32(hG)))
	o3 = *(*int32)(unsafe.Add(a, uint32(hG)+4))
	bp = o2
	hH = o3
	goto d9
ep:
	pl = m.G2
	pm = *(*int32)(unsafe.Add(a, uint32(pl)))
	*(*int32)(unsafe.Add(a, uint32(pm))) = 0
	pn = m.G2
	po = m.G2
	pp = *(*int32)(unsafe.Add(a, uint32(po)))
	*(*int32)(unsafe.Add(a, uint32(pn))) = pp + 4
	pq = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(pq)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = fr
	*(*int32)(unsafe.Add(a, uint32(hP)+4)) = cE
	pr = m.G2
	ps = m.G2
	pt = *(*int32)(unsafe.Add(a, uint32(ps)))
	*(*int32)(unsafe.Add(a, uint32(pr))) = pt + 8
	ft = 0
	goto m
ea:
	o5 = m.G2
	o6 = m.G2
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	*(*int32)(unsafe.Add(a, uint32(o5))) = o7 - 4
	o8 = m.G2
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)))
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	hI = pa
	goto eb
ec:
	cE = 0
	hJ = bp - 1
	goto ed
ee:
	switch hJ {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 16, 18, 36, 41, 84, 85, 86, 117:
	case 10, 56, 157:
		fs = cE
		goto A
	default:
		hN = bp
		goto el
	case 26, 156, 158, 159, 160, 161, 162, 163:
		hM = bp
		goto ej
	}
	hK = *(*int32)(unsafe.Add(a, uint32(bp*12)+uint32(_consts[91])))
	pd = base.B2i32(hK == 0)
	if hK == 0 {
		fs = cE
		goto A
	}
	fr = pd
	goto ef
eg:
	m.StepsLeft = c - 1
	Fn8100(m, 16893700, 16886404, 13365, 16823413)
	a = m.M
	c = m.StepsLeft
	pf = m.G1
	if pf == 1 {
		goto ep
	}
	goto eh
ei:
	base.Wasm_trap_unreachable()
	for {
	}
ek:
	ft = 1
	goto m
em:
	pj = *(*int32)(unsafe.Add(a, uint32(hN*12)+uint32(_consts[91])))
	hO = base.B2i32(pj == 0)
	goto en
eo:
	ft = fs
	goto m
b4:
	if dY != 0 {
		cJ = az
		cK = dY
		cL = as
		goto j
	}
	fu = base.B2i32(uint32(az-165) < 2)
	if uint32(az-165) < 2 {
		cJ = az
		cK = fu
		cL = as
		goto j
	}
	pw = base.B2i32(az == 38)
	if az == 38 {
		cJ = pw
		cK = fu
		cL = as
		goto j
	}
	px = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	cF = base.B2i32(px != 144)
	dZ = fu
	goto b5
b6:
	hQ = py
	goto b7
b8:
	pz = m.G1
	if base.B2i32(pz == 0)|base.B2i32(e == 29) != 0 {
		goto eq
	}
	fv = cF
er:
	pC = m.G1
	if pC == 0 {
		cM = fv
		cN = dZ
		bs = as
		goto r
	}
	hR = fv
	goto b9
eq:
	m.StepsLeft = c - 1
	pA = Fn7883(m, b, O, W)
	a = m.M
	c = m.StepsLeft
	pB = m.G1
	if pB == 1 {
		f = b
		g = O
		h = D
		i = cF
		j = W
		k = B
		l = dZ
		n = E
		o = C
		p = F
		q = as
		r = G
		s = I
		t = J
		u = K
		v = L
		w = N
		x = al
		y = am
		z = an
		A = 29
		goto a
	}
	fv = pA
	goto er
ca:
	pE = *(*int32)(unsafe.Add(a, uint32(W+12)))
	pF = *(*int32)(unsafe.Add(a, uint32(W+8)))
	pG = *(*int32)(unsafe.Add(a, uint32(F)))
	hS = pG + 1
	*(*int32)(unsafe.Add(a, uint32(F))) = hS
	*(*int32)(unsafe.Add(a, uint32(d)+172)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = pE + pF
	pH = *(*int32)(unsafe.Add(a, uint32(b)))
	sW = *(*int64)(unsafe.Add(a, uint32(d)+168))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = sW
	d0 = pH
	cG = d + 32
	cH = hS
	goto cb
cc:
	cI = 0
	pJ = m.G1
	if pJ == 2 {
		goto es
	}
	d1 = d0
	fw = cH
	fx = cG
	fy = cI
	hT = cI
	fz = cI
et:
	pU = m.G1
	if pU == 2 {
		goto eu
	}
	hU = cI
ev:
	p1 = m.G1
	if p1 == 0 {
		goto ew
	}
	a0 = hT
	hW = cI
ex:
	p2 = m.G1
	if p2 == 0 {
		goto ey
	}
ez:
	p4 = m.G1
	hZ = 0
	if base.B2i32(p4 == hZ)|base.B2i32(hU == hZ) != 0 {
		goto eA
	}
	h0 = a0
eB:
	a1 = h0
eC:
	p7 = m.G1
	if p7 == 0 {
		goto eD
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	qi = m.G1
	if qi == 1 {
		f = b
		g = O
		h = D
		i = d0
		j = W
		k = B
		l = cG
		n = E
		o = C
		p = F
		q = cH
		r = G
		s = I
		t = J
		u = K
		v = L
		w = N
		x = al
		y = am
		z = an
		A = 30
		goto a
	}
	fB = h1
	goto cd
es:
	pK = m.G2
	pL = m.G2
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	*(*int32)(unsafe.Add(a, uint32(pK))) = pM - 24
	pN = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(pN)))
	pO = *(*int32)(unsafe.Add(a, uint32(bq)))
	pP = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	pQ = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	pR = *(*int32)(unsafe.Add(a, uint32(bq)+16))
	pS = *(*int32)(unsafe.Add(a, uint32(bq)+20))
	pT = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	d1 = pO
	fw = pT
	fx = pQ
	fy = pR
	hT = pS
	fz = pP
	goto et
eE:
	p9 = m.G2
	qa = *(*int32)(unsafe.Add(a, uint32(p9)))
	*(*int32)(unsafe.Add(a, uint32(qa))) = 0
	qb = m.G2
	qc = m.G2
	qd = *(*int32)(unsafe.Add(a, uint32(qc)))
	*(*int32)(unsafe.Add(a, uint32(qb))) = qd + 4
	qe = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(qe)))
	*(*int32)(unsafe.Add(a, uint32(br))) = d1
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = fw
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = fz
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = fx
	*(*int32)(unsafe.Add(a, uint32(br)+16)) = fy
	*(*int32)(unsafe.Add(a, uint32(br)+20)) = a0
	qf = m.G2
	qg = m.G2
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	*(*int32)(unsafe.Add(a, uint32(qf))) = qh + 24
	h1 = 0
	goto B
eu:
	pV = m.G2
	pW = m.G2
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	*(*int32)(unsafe.Add(a, uint32(pV))) = pX - 4
	pY = m.G2
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)))
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)))
	hU = p0
	goto ev
ew:
	hV = *(*int32)(unsafe.Add(a, uint32(d1)))
	a0 = hV
	hW = base.B2i32(hV == 0)
	goto ex
ey:
	if hW != 0 {
		goto C
	}
	p3 = *(*int32)(unsafe.Add(a, uint32(a0+4)))
	fA = *(*int32)(unsafe.Add(a, uint32(a0+8)))
	hX = p3 - fA
	hY = a0 + fA
	d2 = (-12 - hY) & 3
	if uint32(hX) < uint32(d2) {
		goto C
	}
	if !(uint32(hX-d2) < 20) {
		*(*int32)(unsafe.Add(a, uint32(a0+8))) = d2 + fA + 20
		a1 = d2 + (hY + 12)
		goto eC
	}
C:
	goto ez
eA:
	m.StepsLeft = c - 1
	p5 = Fn7533(m, d1, 20, 4)
	a = m.M
	c = m.StepsLeft
	p6 = m.G1
	if p6 == 1 {
		goto eE
	}
	h0 = p5
	goto eB
eD:
	*(*int32)(unsafe.Add(a, uint32(a1)+16)) = fy
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = fw
	*(*uint16)(unsafe.Add(a, uint32(a1)+2)) = uint16(fz)
	p8 = 51
	*(*uint16)(unsafe.Add(a, uint32(a1))) = uint16(p8)
	sX = *(*int64)(unsafe.Add(a, uint32(fx)))
	*(*int64)(unsafe.Add(a, uint32(a1)+8)) = sX
	h1 = a1
	goto B
ce:
	m.StepsLeft = c - 1
	ql = Fn7824(m, b, O, 0, 227, K)
	a = m.M
	c = m.StepsLeft
	qm = m.G1
	if qm == 1 {
		f = b
		g = O
		h = D
		i = cJ
		j = W
		k = B
		l = cK
		n = E
		o = C
		p = F
		q = cL
		r = G
		s = I
		t = J
		u = K
		v = L
		w = N
		x = al
		y = am
		z = an
		A = 31
		goto a
	}
	h2 = ql
	goto cf
cg:
	m.StepsLeft = c - 1
	qo = Fn7727(m, b, W, 0, cM)
	a = m.M
	c = m.StepsLeft
	qp = m.G1
	if qp == 1 {
		f = b
		g = O
		h = D
		i = cM
		j = W
		k = B
		l = cN
		n = E
		o = C
		p = F
		q = bs
		r = G
		s = I
		t = J
		u = K
		v = L
		w = N
		x = al
		y = am
		z = an
		A = 32
		goto a
	}
	aA = qo
	goto ch
ci:
	d3 = cM
	goto cj
ck:
	if d3 != 0 {
		fC = d3
		h3 = cN
		goto co
	}
	qs = *(*int32)(unsafe.Add(a, uint32(aA+12)))
	qt = *(*int32)(unsafe.Add(a, uint32(aA+8)))
	d4 = qt
	d5 = qs
	goto cl
cm:
	m.StepsLeft = c - 1
	Fn7578(m, C, B, d4, d5, 232)
	a = m.M
	c = m.StepsLeft
	qv = m.G1
	if qv == 1 {
		f = b
		g = O
		h = D
		i = d4
		j = aA
		k = B
		l = d5
		n = E
		o = C
		p = F
		q = bs
		r = G
		s = I
		t = J
		u = K
		v = L
		w = N
		x = al
		y = am
		z = an
		A = 33
		goto a
	}
	goto cn
cp:
	cO = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if cO == -1 {
		bB = b
		bC = O
		bD = D
		bE = fC
		bF = aA
		bG = B
		bH = cO
		bI = E
		bJ = C
		bK = F
		bL = bs
		bM = G
		bN = I
		bO = J
		bP = K
		bQ = L
		bR = N
		bS = al
		bT = am
		bU = an
		goto e
	}
	fD = *(*int32)(unsafe.Add(a, uint32(d)+132))
	h4 = 0
	fE = base.B2i32(fD&31 == h4)
	if fE != h4 {
		d6 = d + 128
		fF = cO
		fG = fE
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(fD))) = aA
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = fD + 4
	h5 = cO + 1
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = h5
	bt = D
	cP = h5
	bu = aA
	bv = cO
	bw = fE
	bx = al
	by = am
	bz = an
	goto c
cr:
	m.StepsLeft = c - 1
	Fn7607(m, I, d6, aA)
	a = m.M
	c = m.StepsLeft
	qy = m.G1
	if qy == 1 {
		f = b
		g = O
		h = D
		i = d6
		j = aA
		k = B
		l = fF
		n = E
		o = C
		p = F
		q = fG
		r = G
		s = I
		t = J
		u = K
		v = L
		w = N
		x = al
		y = am
		z = an
		A = 34
		goto a
	}
	goto cs
ct:
	h6 = *(*int32)(unsafe.Add(a, uint32(E)))
	h7 = base.B2i32(h6 == 3)
	if h6 == 3 {
		aM = O
		D = bt
		dz = h7
		eV = bu
		at = bv
		ap = bw
		P = bx
		Q = by
		R = bz
		goto aT
	}
	h8 = h7
	goto cu
cv:
	qB = *(*int32)(unsafe.Add(a, uint32(b)))
	cQ = b + 156
	cR = qB
	ea = d + 128
	goto cw
cx:
	m.StepsLeft = c - 1
	Fn7608(m, cQ, cR, ea)
	a = m.M
	c = m.StepsLeft
	qD = m.G1
	if qD == 1 {
		f = b
		g = cQ
		h = aq
		i = cR
		j = ea
		k = bA
		l = a2
		n = E
		o = aO
		p = a3
		q = a4
		r = a5
		s = a6
		t = a7
		u = a8
		v = a9
		w = ba
		x = bb
		y = bc
		z = bd
		A = 35
		goto a
	}
	goto cy
cz:
	eb = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if eb != 0 {
		goto eF
	}
	if aq == 0 {
		iD = b
		iE = cQ
		iF = aq
		iG = cR
		iH = eb
		iI = bA
		iJ = a2
		iK = E
		iL = aO
		iM = a3
		iN = a4
		iO = a5
		iP = a6
		iQ = a7
		iR = a8
		iS = a9
		iT = ba
		iU = bb
		iV = bc
		iW = bd
		goto cH
	}
	il = *(*int32)(unsafe.Add(a, uint32(aq+8)))
	qN = *(*int32)(unsafe.Add(a, uint32(aq+12)))
	ec = il
	ed = il + qN
	fJ = aO
D:
	im = b + 28
	qO = *(*int32)(unsafe.Add(a, uint32(im)))
	in = qO + 1
	*(*int32)(unsafe.Add(a, uint32(im))) = in
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = ec
	*(*int32)(unsafe.Add(a, uint32(d)+172)) = ed - ec
	en = 0
	*(*int64)(unsafe.Add(a, uint32(d)+160)) = en
	*(*int64)(unsafe.Add(a, uint32(d)+152)) = en
	qP = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = en
	*(*int64)(unsafe.Add(a, uint32(d))) = en
	sY = *(*int64)(unsafe.Add(a, uint32(d)+168))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = sY
	sZ = *(*int64)(unsafe.Add(a, uint32(d)+128))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = sZ
	ee = qP
	ef = d + 24
	eg = d + 16
	eh = d + 8
	ei = in
	fK = ed
	fL = fJ
	goto cA
eF:
	if aq == 0 {
		ii = *(*int32)(unsafe.Add(a, uint32(d)+132))
		ij = *(*int32)(unsafe.Add(a, uint32(ii+eb<<2-4)))
		qJ = *(*int32)(unsafe.Add(a, uint32(ij+12)))
		ik = 8
		qK = *(*int32)(unsafe.Add(a, uint32(ij+ik)))
		qL = *(*int32)(unsafe.Add(a, uint32(ii)))
		qM = *(*int32)(unsafe.Add(a, uint32(qL+ik)))
		ec = qM
		ed = qJ + qK
		fJ = aO
		goto D
	}
	fH = *(*int32)(unsafe.Add(a, uint32(d)+132))
	h9 = *(*int32)(unsafe.Add(a, uint32(fH+eb<<2-4)))
	ia = 12
	qF = *(*int32)(unsafe.Add(a, uint32(h9+ia)))
	ib = 8
	qG = *(*int32)(unsafe.Add(a, uint32(h9+ib)))
	ic = qF + qG
	fI = *(*int32)(unsafe.Add(a, uint32(aq+ib)))
	qH = *(*int32)(unsafe.Add(a, uint32(aq+ia)))
	id = fI + qH
	if uint32(ic) < uint32(id) {
		goto eG
	}
	ie = ic
eH:
	qI = *(*int32)(unsafe.Add(a, uint32(fH)))
	ig = *(*int32)(unsafe.Add(a, uint32(qI+8)))
	if uint32(fI) < uint32(ig) {
		goto eI
	}
	ih = ig
eJ:
	ec = ih
	ed = ie
	fJ = fH
	goto D
eG:
	ie = id
	goto eH
eI:
	ih = fI
	goto eJ
cB:
	cS = 0
	qR = m.G1
	if qR == 2 {
		goto eK
	}
	ej = ee
	fM = ei
	fN = ef
	fO = eg
	fP = aq
	fQ = eh
	fR = d
	io = cS
	fS = cS
	fT = cS
eL:
	q6 = m.G1
	if q6 == 2 {
		goto eM
	}
	ip = cS
eN:
	rd = m.G1
	if rd == 0 {
		goto eO
	}
	be = io
	ir = cS
eP:
	re = m.G1
	if re == 0 {
		goto eQ
	}
eR:
	rg = m.G1
	iu = 0
	if base.B2i32(rg == iu)|base.B2i32(ip == iu) != 0 {
		goto eS
	}
	iv = be
eT:
	aw = iv
eU:
	rj = m.G1
	if rj == 0 {
		goto eV
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	ru = m.G1
	if ru == 1 {
		f = ee
		g = ef
		h = aq
		i = eg
		j = eh
		k = ei
		l = a2
		n = fK
		o = fL
		p = a3
		q = a4
		r = a5
		s = a6
		t = a7
		u = a8
		v = a9
		w = ba
		x = bb
		y = bc
		z = bd
		A = 36
		goto a
	}
	fV = iw
	goto cC
eK:
	qS = m.G2
	qT = m.G2
	qU = *(*int32)(unsafe.Add(a, uint32(qT)))
	*(*int32)(unsafe.Add(a, uint32(qS))) = qU - 40
	qV = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(qV)))
	qW = *(*int32)(unsafe.Add(a, uint32(aB)))
	qX = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	qY = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	qZ = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	q0 = *(*int32)(unsafe.Add(a, uint32(aB)+20))
	q1 = *(*int32)(unsafe.Add(a, uint32(aB)+24))
	q2 = *(*int32)(unsafe.Add(a, uint32(aB)+28))
	q3 = *(*int32)(unsafe.Add(a, uint32(aB)+32))
	q4 = *(*int32)(unsafe.Add(a, uint32(aB)+36))
	q5 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	ej = qW
	fM = q5
	fN = qY
	fO = q0
	fP = q1
	fQ = q2
	fR = q3
	io = q4
	fS = qZ
	fT = qX
	goto eL
eW:
	rl = m.G2
	rm = *(*int32)(unsafe.Add(a, uint32(rl)))
	*(*int32)(unsafe.Add(a, uint32(rm))) = 0
	rn = m.G2
	ro = m.G2
	rp = *(*int32)(unsafe.Add(a, uint32(ro)))
	*(*int32)(unsafe.Add(a, uint32(rn))) = rp + 4
	rq = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(rq)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = ej
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = fM
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = fT
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = fN
	*(*int32)(unsafe.Add(a, uint32(aC)+16)) = fS
	*(*int32)(unsafe.Add(a, uint32(aC)+20)) = fO
	*(*int32)(unsafe.Add(a, uint32(aC)+24)) = fP
	*(*int32)(unsafe.Add(a, uint32(aC)+28)) = fQ
	*(*int32)(unsafe.Add(a, uint32(aC)+32)) = fR
	*(*int32)(unsafe.Add(a, uint32(aC)+36)) = be
	rr = m.G2
	rs = m.G2
	rt = *(*int32)(unsafe.Add(a, uint32(rs)))
	*(*int32)(unsafe.Add(a, uint32(rr))) = rt + 40
	iw = 0
	goto E
eM:
	q7 = m.G2
	q8 = m.G2
	q9 = *(*int32)(unsafe.Add(a, uint32(q8)))
	*(*int32)(unsafe.Add(a, uint32(q7))) = q9 - 4
	ra = m.G2
	rb = *(*int32)(unsafe.Add(a, uint32(ra)))
	rc = *(*int32)(unsafe.Add(a, uint32(rb)))
	ip = rc
	goto eN
eO:
	iq = *(*int32)(unsafe.Add(a, uint32(ej)))
	be = iq
	ir = base.B2i32(iq == 0)
	goto eP
eQ:
	if ir != 0 {
		goto F
	}
	rf = *(*int32)(unsafe.Add(a, uint32(be+4)))
	fU = *(*int32)(unsafe.Add(a, uint32(be+8)))
	is = rf - fU
	it = be + fU
	ek = (-12 - it) & 3
	if uint32(is) < uint32(ek) {
		goto F
	}
	if !(uint32(is-ek) < 48) {
		*(*int32)(unsafe.Add(a, uint32(be+8))) = ek + fU + 48
		aw = ek + (it + 12)
		goto eU
	}
F:
	goto eR
eS:
	m.StepsLeft = c - 1
	rh = Fn7533(m, ej, 48, 4)
	a = m.M
	c = m.StepsLeft
	ri = m.G1
	if ri == 1 {
		goto eW
	}
	iv = rh
	goto eT
eV:
	*(*int32)(unsafe.Add(a, uint32(aw)+28)) = fP
	*(*int32)(unsafe.Add(a, uint32(aw)+16)) = fS
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = fM
	*(*uint16)(unsafe.Add(a, uint32(aw)+2)) = uint16(fT)
	rk = 67
	*(*uint16)(unsafe.Add(a, uint32(aw))) = uint16(rk)
	s0 = *(*int64)(unsafe.Add(a, uint32(fR)))
	*(*int64)(unsafe.Add(a, uint32(aw)+40)) = s0
	s1 = *(*int64)(unsafe.Add(a, uint32(fQ)))
	*(*int64)(unsafe.Add(a, uint32(aw)+32)) = s1
	s2 = *(*int64)(unsafe.Add(a, uint32(fO)))
	*(*int64)(unsafe.Add(a, uint32(aw)+20)) = s2
	s3 = *(*int64)(unsafe.Add(a, uint32(fN)))
	*(*int64)(unsafe.Add(a, uint32(aw)+8)) = s3
	iw = aw
	goto E
cD:
	rw = *(*int32)(unsafe.Add(a, uint32(d+120)))
	if rw != 0 {
		goto eX
	}
eY:
	m.G0 = d + 176
	m.StepsLeft = c
	return fV
eX:
	rx = *(*int32)(unsafe.Add(a, uint32(d+112)))
	m.StepsLeft = c - 1
	Fn2967(m, rx)
	a = m.M
	c = m.StepsLeft
	goto eY
cE:
	ix = 0
	rz = m.G1
	if rz == 2 {
		goto eZ
	}
	iy = ix
e0:
	rG = m.G1
	if rG == 2 {
		goto e1
	}
	iz = ix
e2:
	rN = m.G1
	if rN == 0 {
		goto e3
	}
	fW = iy
e4:
	rP = m.G1
	iA = 0
	if base.B2i32(rP == iA)|base.B2i32(iz == iA) != 0 {
		goto e5
	}
e6:
	rS = m.G1
	if rS == 0 {
		goto e7
	}
e8:
	r3 = m.G1
	if r3 == 1 {
		f = bB
		g = bC
		h = bD
		i = bE
		j = bF
		k = bG
		l = bH
		n = bI
		o = bJ
		p = bK
		q = bL
		r = bM
		s = bN
		t = bO
		u = bP
		v = bQ
		w = bR
		x = bS
		y = bT
		z = bU
		A = 37
		goto a
	}
	goto cF
eZ:
	rA = m.G2
	rB = m.G2
	rC = *(*int32)(unsafe.Add(a, uint32(rB)))
	*(*int32)(unsafe.Add(a, uint32(rA))) = rC - 4
	rD = m.G2
	rE = *(*int32)(unsafe.Add(a, uint32(rD)))
	rF = *(*int32)(unsafe.Add(a, uint32(rE)))
	iy = rF
	goto e0
e9:
	rT = m.G2
	rU = *(*int32)(unsafe.Add(a, uint32(rT)))
	*(*int32)(unsafe.Add(a, uint32(rU))) = 0
	rV = m.G2
	rW = m.G2
	rX = *(*int32)(unsafe.Add(a, uint32(rW)))
	iC = 4
	*(*int32)(unsafe.Add(a, uint32(rV))) = rX + iC
	rY = m.G2
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)))
	*(*int32)(unsafe.Add(a, uint32(rZ))) = fW
	r0 = m.G2
	r1 = m.G2
	r2 = *(*int32)(unsafe.Add(a, uint32(r1)))
	*(*int32)(unsafe.Add(a, uint32(r0))) = r2 + iC
	goto e8
e1:
	rH = m.G2
	rI = m.G2
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)))
	*(*int32)(unsafe.Add(a, uint32(rH))) = rJ - 4
	rK = m.G2
	rL = *(*int32)(unsafe.Add(a, uint32(rK)))
	rM = *(*int32)(unsafe.Add(a, uint32(rL)))
	iz = rM
	goto e2
e3:
	rO = *(*int32)(unsafe.Add(a, _consts[90]))
	fW = rO
	goto e4
e5:
	iB = 1
	m.StepsLeft = c - 1
	rQ = Fn8174(m, 16965872, 33, iB, fW)
	a = m.M
	c = m.StepsLeft
	rR = m.G1
	if rR == iB {
		goto e9
	}
	goto e6
e7:
	base.Wasm_trap_unreachable()
	for {
	}
cG:
	base.Wasm_trap_unreachable()
	for {
	}
cI:
	iX = 0
	r6 = m.G1
	if r6 == 2 {
		goto fa
	}
	iY = iX
fb:
	sd = m.G1
	if sd == 2 {
		goto fc
	}
	iZ = iX
fd:
	sk = m.G1
	if sk == 0 {
		goto fe
	}
	fX = iY
ff:
	sm = m.G1
	i0 = 0
	if base.B2i32(sm == i0)|base.B2i32(iZ == i0) != 0 {
		goto fg
	}
fh:
	sp = m.G1
	if sp == 0 {
		goto fi
	}
fj:
	sA = m.G1
	if sA == 1 {
		f = iD
		g = iE
		h = iF
		i = iG
		j = iH
		k = iI
		l = iJ
		n = iK
		o = iL
		p = iM
		q = iN
		r = iO
		s = iP
		t = iQ
		u = iR
		v = iS
		w = iT
		x = iU
		y = iV
		z = iW
		A = 38
		goto a
	}
	goto cJ
fa:
	r7 = m.G2
	r8 = m.G2
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)))
	*(*int32)(unsafe.Add(a, uint32(r7))) = r9 - 4
	sa = m.G2
	sb = *(*int32)(unsafe.Add(a, uint32(sa)))
	sc = *(*int32)(unsafe.Add(a, uint32(sb)))
	iY = sc
	goto fb
fk:
	sq = m.G2
	sr = *(*int32)(unsafe.Add(a, uint32(sq)))
	*(*int32)(unsafe.Add(a, uint32(sr))) = 0
	ss = m.G2
	st = m.G2
	su = *(*int32)(unsafe.Add(a, uint32(st)))
	i1 = 4
	*(*int32)(unsafe.Add(a, uint32(ss))) = su + i1
	sv = m.G2
	sw = *(*int32)(unsafe.Add(a, uint32(sv)))
	*(*int32)(unsafe.Add(a, uint32(sw))) = fX
	sx = m.G2
	sy = m.G2
	sz = *(*int32)(unsafe.Add(a, uint32(sy)))
	*(*int32)(unsafe.Add(a, uint32(sx))) = sz + i1
	goto fj
fc:
	se = m.G2
	sf = m.G2
	sg = *(*int32)(unsafe.Add(a, uint32(sf)))
	*(*int32)(unsafe.Add(a, uint32(se))) = sg - 4
	sh = m.G2
	si = *(*int32)(unsafe.Add(a, uint32(sh)))
	sj = *(*int32)(unsafe.Add(a, uint32(si)))
	iZ = sj
	goto fd
fe:
	sl = m.G0
	bV = sl - 16
	m.G0 = bV
	*(*int32)(unsafe.Add(a, uint32(bV)+12)) = 4406
	*(*int32)(unsafe.Add(a, uint32(bV)+8)) = 16852941
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = 16886404
	*(*int32)(unsafe.Add(a, uint32(bV))) = 16940234
	fX = bV
	goto ff
fg:
	m.StepsLeft = c - 1
	sn = Fn8169(m, 18622928, 16974679, fX)
	a = m.M
	c = m.StepsLeft
	so = m.G1
	if so == 1 {
		goto fk
	}
	goto fh
fi:
	base.Wasm_trap_unreachable()
	for {
	}
cK:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7943(m *base.Module, l0 int32, l1 int32) int64 {
	c := m.StepsLeft
	a := m.M
	var bW, iF, b, bX, iG, iH, iI, bY, bZ, b0, b1, b2, b3, b4, b5, b6 int32
	var v, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ad, ac, ci, cj int32
	var ck, ae, cl, cm, aI, af, cn, co, cp, cq, cr, aJ, ag, cs, ct, cu int32
	var cv, cw, cx, ah, cy, cz, cA, cB, cC, cD, cE, cF, aK, cG, e, f int32
	var cH, cI, cJ, cK, g, h, cL, cM, cN, i, cO, cP, cQ int32
	var cR, cS, iJ, iK, aL, cT, cU, cV, iL, ai, cW, iM, d, w, cX, cY int64
	var aj, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, iN, iO, db int64
	var dc, dd, iP, aM, de, iQ, aN, x, df, dg, ak, dh, di, dj, dk, dl int64
	var iR, aO, dm, iS, aP, y, dn, do, al, dp, dq, dr, ds, dt, iT, aQ int64
	var du, iU, aR, z, dv, dw, am, dx, dy, dz, dA, dB, iV, aS, dC, iW int64
	var aT, A, dD, dE, an, dF, dG, dH, dI, dJ, iX, aU, dK, iY, aV, B int64
	var dL, dM, ao, dN, dO, dP, dQ, dR, iZ, aW, dS, i0, aX, C, dT, dU int64
	var ap, dV, dW, dX, dY, dZ, i1, aY, d0, i2, aZ, D, d1, d2, aq, d3 int64
	var d4, d5, d6, d7, i3, a0, d8, i4, a1, E, d9, ea, ar, eb, ec, ed int64
	var ee, ef, i5, i6, i7, i8, i9, ja, jb, jc, jd, je, jf, jg, jh, ji int64
	var jj, jk, eg, eh, ei, jl, a2, ej, jm, a3, F, ek, el, as, em, en int64
	var eo, ep, eq, jn, jo, er, jp, a4, es, jq, a5, G, et, eu, at, ev int64
	var ew, ex, ey, ez, jr, js, eA, jt, a6, eB, ju, a7, H, eC, eD, au int64
	var eE, eF, eG, eH, eI, jv, jw, eJ, jx, a8, eK, jy, a9, I, eL, eM int64
	var av, eN, eO, eP, eQ, eR, jz, jA, eS, jB, ba, eT, jC, bb, J, eU int64
	var eV, aw, eW, eX, eY, eZ, e0, jD, jE, e1, jF, bc, e2, jG, bd, K int64
	var e3, e4, ax, e5, e6, e7, e8, e9, jH, jI, fa, jJ, be, fb, jK, bf int64
	var L, fc, fd, ay, fe, ff, fg, fh, fi, jL, jM, j, jN, bg, fj, jO int64
	var bh, N, fk, fl, az, fm, fn, fo, fp, fq, jP, jQ, jR, jS, bi, fr int64
	var jT, jU, bj, O, fs, ft, aA, fu, fv, fw, fx, fy, jV, jW, bk, fz int64
	var jX, jY, bl, P, fA, fB, aB, fC, fD, fE, fF, fG, jZ, j0, j1, j2 int64
	var fH, j3, j4, bm, fI, j5, j6, bn, Q, fJ, fK, aC, fL, fM, fN, fO int64
	var fP, j7, j8, bo, fQ, j9, ka, bp, R, fR, fS, aD, fT, fU, fV, fW int64
	var fX, kb, kc, kd, ke, fY, kf, kg, bq, fZ, kh, ki, br, S, f0, f1 int64
	var aE, f2, f3, f4, f5, f6, kj, kk, bs, f7, kl, km, bt, T, f8, f9 int64
	var aF, ga, gb, gc, gd, ge, kn, ko, kp, kq, gf, kr, ks, bu, gg, kt int64
	var ku, bv, U, gh, gi, aG, gj, gk, gl, gm, gn, kv, kw, bw, gp, kx int64
	var ky, bx, V, gq, gr, aH, gs, gt, gu, gv, gw, kz, kA, kB, kC, W int64
	var gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM int64
	var gN, gO, gP, kD, gQ, k, l, by, kE, gR, bz, gS, gT, kF, gU, bA int64
	var kG, gV, bB, gW, gX, kH, gY, bC, kI, gZ, bD, g0, g1, kJ, g2, bE int64
	var kK, g3, bF, n, o, g4, g5, g6, g7, g8, g9, ha, hb, bG, bH, bI int64
	var bJ, bK, bL, bM, bN, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, kL int64
	var hm, p, q, hn, kM, ho, hp, hq, hr, kN, hs, ht, kO, hu, hv, hw int64
	var hx, kP, hy, hz, kQ, hA, hB, hC, hD, kR, hE, hF, kS, hG, hH, hI int64
	var hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, X, r, bO, hT, hU, bP int64
	var hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4, Y, s, bQ, h5, h6, bR int64
	var h7, h8, h9, ia, ib, ic, id, ie, ig, ih, Z, t, bS, ii, ij, bT int64
	var ik, il, im, in, io, ip, iq, ir, is, it, aa, u, bU, iu, iv, bV int64
	var iw, ix, iy, iz, iA, iB, iC, kT, kU, kV, kW, kX, kY, kZ, k0, iD int64
	var iE, ab int64
	bW = 0
	iF = m.G0
	b = iF - 464
	m.G0 = b
	if l1 == bW {
		ab = 3244421341483603138
	} else {
		if uint32(l1) <= 3 {
			bX = 1
			iG = int32(*(*uint8)(unsafe.Add(a, uint32(l0+l1-bX))))
			iH = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
			iI = int32(*(*uint8)(unsafe.Add(a, uint32(l0+int32(uint32(l1)>>(uint(bX)%32))))))
			cR = base.I64_extend_i32_u(iG|l1<<8|iH<<16|iI<<24^-2027464037) * -4417276706812531889
			cS = (int64(uint64(cR)>>29) ^ cR) * 1609587929392839161
			ab = int64(uint64(cS)>>32) ^ cS
		} else {
			if uint32(l1) <= 8 {
				iJ = int64(*(*uint32)(unsafe.Add(a, uint32(l0+l1-4))))
				iK = int64(*(*uint32)(unsafe.Add(a, uint32(l0))))
				aL = iJ | iK<<32 ^ -4090762196417718878
				cT = -6939452855193903323
				cU = (base.I64_rotl(aL, int64(49)) ^ base.I64_rotl(aL, int64(24)) ^ aL) * cT
				cV = (base.I64_extend_i32_u(l1) + int64(uint64(cU)>>35) ^ cU) * cT
				ab = int64(uint64(cV)>>28) ^ cV
			} else {
				if uint32(l1) <= 16 {
					iL = *(*int64)(unsafe.Add(a, uint32(l0+l1-8)))
					ai = iL ^ -5812251307325107654
					cW = 0
					iM = *(*int64)(unsafe.Add(a, uint32(l0)))
					d = iM ^ 7458650908927343033
					w = 32
					cX = int64(uint64(d) >> (uint(w) % 64))
					cY = int64(uint64(ai) >> (uint(w) % 64))
					aj = 4294967295
					cZ = d & aj
					c0 = ai & aj
					c1 = cZ * c0
					c2 = int64(uint64(c1)>>(uint(w)%64)) + cZ*cY
					c3 = c0*cX + c2&aj
					*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai*cW + cW*d + cX*cY + int64(uint64(c2)>>(uint(w)%64)) + int64(uint64(c3)>>(uint(w)%64))
					*(*int64)(unsafe.Add(a, uint32(b))) = c1&aj | c3<<(uint(w)%64)
					c4 = 56
					c5 = 65280
					c6 = 40
					c7 = 16711680
					c8 = 24
					c9 = 4278190080
					da = 8
					iN = *(*int64)(unsafe.Add(a, uint32(b)+8))
					iO = *(*int64)(unsafe.Add(a, uint32(b)))
					db = base.I64_extend_i32_u(l1) + (d<<(uint(c4)%64) | d&c5<<(uint(c6)%64) | (d&c7<<(uint(c8)%64) | d&c9<<(uint(da)%64)) | (int64(uint64(d)>>(uint(da)%64))&c9 | int64(uint64(d)>>(uint(c8)%64))&c7 | (int64(uint64(d)>>(uint(c6)%64))&c5 | int64(uint64(d)>>(uint(c4)%64))))) + ai + (iN ^ iO)
					dc = (int64(uint64(db)>>37) ^ db) * 1609587791953885689
					ab = int64(uint64(dc)>>32) ^ dc
				} else {
					if uint32(l1) <= 240 {
						dd = base.I64_extend_i32_u(l1) * -7046029288634856825
						if 129 <= uint32(l1) {
							bY = b + 384
							iP = *(*int64)(unsafe.Add(a, uint32(l0+8)))
							aM = iP ^ 2066345149520216444
							de = 0
							iQ = *(*int64)(unsafe.Add(a, uint32(l0)))
							aN = iQ ^ -4734510112055689544
							x = 32
							df = int64(uint64(aN) >> (uint(x) % 64))
							dg = int64(uint64(aM) >> (uint(x) % 64))
							ak = 4294967295
							dh = aN & ak
							di = aM & ak
							dj = dh * di
							dk = int64(uint64(dj)>>(uint(x)%64)) + dh*dg
							dl = di*df + dk&ak
							*(*int64)(unsafe.Add(a, uint32(bY)+8)) = aM*de + de*aN + df*dg + int64(uint64(dk)>>(uint(x)%64)) + int64(uint64(dl)>>(uint(x)%64))
							*(*int64)(unsafe.Add(a, uint32(bY))) = dj&ak | dl<<(uint(x)%64)
							bZ = b + 368
							iR = *(*int64)(unsafe.Add(a, uint32(l0+24)))
							aO = iR ^ 2262974939099578482
							dm = 0
							iS = *(*int64)(unsafe.Add(a, uint32(l0+16)))
							aP = iS ^ -2623469361688619810
							y = 32
							dn = int64(uint64(aP) >> (uint(y) % 64))
							do = int64(uint64(aO) >> (uint(y) % 64))
							al = 4294967295
							dp = aP & al
							dq = aO & al
							dr = dp * dq
							ds = int64(uint64(dr)>>(uint(y)%64)) + dp*do
							dt = dq*dn + ds&al
							*(*int64)(unsafe.Add(a, uint32(bZ)+8)) = aO*dm + dm*aP + dn*do + int64(uint64(ds)>>(uint(y)%64)) + int64(uint64(dt)>>(uint(y)%64))
							*(*int64)(unsafe.Add(a, uint32(bZ))) = dr&al | dt<<(uint(y)%64)
							b0 = b + 352
							iT = *(*int64)(unsafe.Add(a, uint32(l0+40)))
							aQ = iT ^ 2410270004345854594
							du = 0
							iU = *(*int64)(unsafe.Add(a, uint32(l0+32)))
							aR = iU ^ 8711581037947681227
							z = 32
							dv = int64(uint64(aR) >> (uint(z) % 64))
							dw = int64(uint64(aQ) >> (uint(z) % 64))
							am = 4294967295
							dx = aR & am
							dy = aQ & am
							dz = dx * dy
							dA = int64(uint64(dz)>>(uint(z)%64)) + dx*dw
							dB = dy*dv + dA&am
							*(*int64)(unsafe.Add(a, uint32(b0)+8)) = aQ*du + du*aR + dv*dw + int64(uint64(dA)>>(uint(z)%64)) + int64(uint64(dB)>>(uint(z)%64))
							*(*int64)(unsafe.Add(a, uint32(b0))) = dz&am | dB<<(uint(z)%64)
							b1 = b + 336
							iV = *(*int64)(unsafe.Add(a, uint32(l0+56)))
							aS = iV ^ 5487137525590930912
							dC = 0
							iW = *(*int64)(unsafe.Add(a, uint32(l0+48)))
							aT = iW ^ -8204357891075471176
							A = 32
							dD = int64(uint64(aT) >> (uint(A) % 64))
							dE = int64(uint64(aS) >> (uint(A) % 64))
							an = 4294967295
							dF = aT & an
							dG = aS & an
							dH = dF * dG
							dI = int64(uint64(dH)>>(uint(A)%64)) + dF*dE
							dJ = dG*dD + dI&an
							*(*int64)(unsafe.Add(a, uint32(b1)+8)) = aS*dC + dC*aT + dD*dE + int64(uint64(dI)>>(uint(A)%64)) + int64(uint64(dJ)>>(uint(A)%64))
							*(*int64)(unsafe.Add(a, uint32(b1))) = dH&an | dJ<<(uint(A)%64)
							b2 = b + 320
							iX = *(*int64)(unsafe.Add(a, uint32(l0+72)))
							aU = iX ^ -6688317018830679928
							dK = 0
							iY = *(*int64)(unsafe.Add(a, uint32(l0 - -64)))
							aV = iY ^ -3818837453329782724
							B = 32
							dL = int64(uint64(aV) >> (uint(B) % 64))
							dM = int64(uint64(aU) >> (uint(B) % 64))
							ao = 4294967295
							dN = aV & ao
							dO = aU & ao
							dP = dN * dO
							dQ = int64(uint64(dP)>>(uint(B)%64)) + dN*dM
							dR = dO*dL + dQ&ao
							*(*int64)(unsafe.Add(a, uint32(b2)+8)) = aU*dK + dK*aV + dL*dM + int64(uint64(dQ)>>(uint(B)%64)) + int64(uint64(dR)>>(uint(B)%64))
							*(*int64)(unsafe.Add(a, uint32(b2))) = dP&ao | dR<<(uint(B)%64)
							b3 = b + 304
							iZ = *(*int64)(unsafe.Add(a, uint32(l0+88)))
							aW = iZ ^ -2833645246901970632
							dS = 0
							i0 = *(*int64)(unsafe.Add(a, uint32(l0+80)))
							aX = i0 ^ 5690594596133299313
							C = 32
							dT = int64(uint64(aX) >> (uint(C) % 64))
							dU = int64(uint64(aW) >> (uint(C) % 64))
							ap = 4294967295
							dV = aX & ap
							dW = aW & ap
							dX = dV * dW
							dY = int64(uint64(dX)>>(uint(C)%64)) + dV*dU
							dZ = dW*dT + dY&ap
							*(*int64)(unsafe.Add(a, uint32(b3)+8)) = aW*dS + dS*aX + dT*dU + int64(uint64(dY)>>(uint(C)%64)) + int64(uint64(dZ)>>(uint(C)%64))
							*(*int64)(unsafe.Add(a, uint32(b3))) = dX&ap | dZ<<(uint(C)%64)
							b4 = b + 288
							i1 = *(*int64)(unsafe.Add(a, uint32(l0+104)))
							aY = i1 ^ 2111919702937427193
							d0 = 0
							i2 = *(*int64)(unsafe.Add(a, uint32(l0+96)))
							aZ = i2 ^ 4554437623014685352
							D = 32
							d1 = int64(uint64(aZ) >> (uint(D) % 64))
							d2 = int64(uint64(aY) >> (uint(D) % 64))
							aq = 4294967295
							d3 = aZ & aq
							d4 = aY & aq
							d5 = d3 * d4
							d6 = int64(uint64(d5)>>(uint(D)%64)) + d3*d2
							d7 = d4*d1 + d6&aq
							*(*int64)(unsafe.Add(a, uint32(b4)+8)) = aY*d0 + d0*aZ + d1*d2 + int64(uint64(d6)>>(uint(D)%64)) + int64(uint64(d7)>>(uint(D)%64))
							*(*int64)(unsafe.Add(a, uint32(b4))) = d5&aq | d7<<(uint(D)%64)
							b5 = b + 272
							i3 = *(*int64)(unsafe.Add(a, uint32(l0+120)))
							a0 = i3 ^ 7238261902898274248
							d8 = 0
							i4 = *(*int64)(unsafe.Add(a, uint32(l0+112)))
							a1 = i4 ^ 3556072174620004746
							E = 32
							d9 = int64(uint64(a1) >> (uint(E) % 64))
							ea = int64(uint64(a0) >> (uint(E) % 64))
							ar = 4294967295
							eb = a1 & ar
							ec = a0 & ar
							ed = eb * ec
							ee = int64(uint64(ed)>>(uint(E)%64)) + eb*ea
							ef = ec*d9 + ee&ar
							*(*int64)(unsafe.Add(a, uint32(b5)+8)) = a0*d8 + d8*a1 + d9*ea + int64(uint64(ee)>>(uint(E)%64)) + int64(uint64(ef)>>(uint(E)%64))
							*(*int64)(unsafe.Add(a, uint32(b5))) = ed&ar | ef<<(uint(E)%64)
							i5 = *(*int64)(unsafe.Add(a, uint32(b)+392))
							i6 = *(*int64)(unsafe.Add(a, uint32(b)+384))
							i7 = *(*int64)(unsafe.Add(a, uint32(b)+376))
							i8 = *(*int64)(unsafe.Add(a, uint32(b)+368))
							i9 = *(*int64)(unsafe.Add(a, uint32(b)+360))
							ja = *(*int64)(unsafe.Add(a, uint32(b)+352))
							jb = *(*int64)(unsafe.Add(a, uint32(b)+344))
							jc = *(*int64)(unsafe.Add(a, uint32(b)+336))
							jd = *(*int64)(unsafe.Add(a, uint32(b)+328))
							je = *(*int64)(unsafe.Add(a, uint32(b)+320))
							jf = *(*int64)(unsafe.Add(a, uint32(b)+312))
							jg = *(*int64)(unsafe.Add(a, uint32(b)+304))
							jh = *(*int64)(unsafe.Add(a, uint32(b)+296))
							ji = *(*int64)(unsafe.Add(a, uint32(b)+288))
							jj = *(*int64)(unsafe.Add(a, uint32(b)+280))
							jk = *(*int64)(unsafe.Add(a, uint32(b)+272))
							eg = dd + (i5 ^ i6) + (i7 ^ i8) + (i9 ^ ja) + (jb ^ jc) + (jd ^ je) + (jf ^ jg) + (jh ^ ji) + (jj ^ jk)
							eh = (int64(uint64(eg)>>37) ^ eg) * 1609587791953885689
							ei = int64(uint64(eh)>>32) ^ eh
							if uint32(l1) <= 143 {
								j = ei
							} else {
								b6 = b + 256
								jl = *(*int64)(unsafe.Add(a, uint32(l0+136)))
								a2 = jl ^ 7914194659941938988
								ej = 0
								jm = *(*int64)(unsafe.Add(a, uint32(l0+128)))
								a3 = jm ^ -9150895811085458631
								F = 32
								ek = int64(uint64(a3) >> (uint(F) % 64))
								el = int64(uint64(a2) >> (uint(F) % 64))
								as = 4294967295
								em = a3 & as
								en = a2 & as
								eo = em * en
								ep = int64(uint64(eo)>>(uint(F)%64)) + em*el
								eq = en*ek + ep&as
								*(*int64)(unsafe.Add(a, uint32(b6)+8)) = a2*ej + ej*a3 + ek*el + int64(uint64(ep)>>(uint(F)%64)) + int64(uint64(eq)>>(uint(F)%64))
								*(*int64)(unsafe.Add(a, uint32(b6))) = eo&as | eq<<(uint(F)%64)
								jn = *(*int64)(unsafe.Add(a, uint32(b)+264))
								jo = *(*int64)(unsafe.Add(a, uint32(b)+256))
								er = ei + (jn ^ jo)
								v = int32(uint32(l1) >> 4)
								if v == 9 {
									j = er
								} else {
									b7 = b + 240
									jp = *(*int64)(unsafe.Add(a, uint32(l0+152)))
									a4 = jp ^ -1839215637059881052
									es = 0
									jq = *(*int64)(unsafe.Add(a, uint32(l0+144)))
									a5 = jq ^ -6611157965513653271
									G = 32
									et = int64(uint64(a5) >> (uint(G) % 64))
									eu = int64(uint64(a4) >> (uint(G) % 64))
									at = 4294967295
									ev = a5 & at
									ew = a4 & at
									ex = ev * ew
									ey = int64(uint64(ex)>>(uint(G)%64)) + ev*eu
									ez = ew*et + ey&at
									*(*int64)(unsafe.Add(a, uint32(b7)+8)) = a4*es + es*a5 + et*eu + int64(uint64(ey)>>(uint(G)%64)) + int64(uint64(ez)>>(uint(G)%64))
									*(*int64)(unsafe.Add(a, uint32(b7))) = ex&at | ez<<(uint(G)%64)
									jr = *(*int64)(unsafe.Add(a, uint32(b)+248))
									js = *(*int64)(unsafe.Add(a, uint32(b)+240))
									eA = er + (jr ^ js)
									if v == 10 {
										j = eA
									} else {
										b8 = b + 224
										jt = *(*int64)(unsafe.Add(a, uint32(l0+168)))
										a6 = jt ^ 5046485836271438973
										eB = 0
										ju = *(*int64)(unsafe.Add(a, uint32(l0+160)))
										a7 = ju ^ -3433288310154277810
										H = 32
										eC = int64(uint64(a7) >> (uint(H) % 64))
										eD = int64(uint64(a6) >> (uint(H) % 64))
										au = 4294967295
										eE = a7 & au
										eF = a6 & au
										eG = eE * eF
										eH = int64(uint64(eG)>>(uint(H)%64)) + eE*eD
										eI = eF*eC + eH&au
										*(*int64)(unsafe.Add(a, uint32(b8)+8)) = a6*eB + eB*a7 + eC*eD + int64(uint64(eH)>>(uint(H)%64)) + int64(uint64(eI)>>(uint(H)%64))
										*(*int64)(unsafe.Add(a, uint32(b8))) = eG&au | eI<<(uint(H)%64)
										jv = *(*int64)(unsafe.Add(a, uint32(b)+232))
										jw = *(*int64)(unsafe.Add(a, uint32(b)+224))
										eJ = eA + (jv ^ jw)
										if v == 11 {
											j = eJ
										} else {
											b9 = b + 208
											jx = *(*int64)(unsafe.Add(a, uint32(l0+184)))
											a8 = jx ^ 5920048007935066598
											eK = 0
											jy = *(*int64)(unsafe.Add(a, uint32(l0+176)))
											a9 = jy ^ -8055285457383852172
											I = 32
											eL = int64(uint64(a9) >> (uint(I) % 64))
											eM = int64(uint64(a8) >> (uint(I) % 64))
											av = 4294967295
											eN = a9 & av
											eO = a8 & av
											eP = eN * eO
											eQ = int64(uint64(eP)>>(uint(I)%64)) + eN*eM
											eR = eO*eL + eQ&av
											*(*int64)(unsafe.Add(a, uint32(b9)+8)) = a8*eK + eK*a9 + eL*eM + int64(uint64(eQ)>>(uint(I)%64)) + int64(uint64(eR)>>(uint(I)%64))
											*(*int64)(unsafe.Add(a, uint32(b9))) = eP&av | eR<<(uint(I)%64)
											jz = *(*int64)(unsafe.Add(a, uint32(b)+216))
											jA = *(*int64)(unsafe.Add(a, uint32(b)+208))
											eS = eJ + (jz ^ jA)
											if v == 12 {
												j = eS
											} else {
												ca = 192
												cb = b + ca
												jB = *(*int64)(unsafe.Add(a, uint32(l0+200)))
												ba = jB ^ 5216419214072683403
												eT = 0
												jC = *(*int64)(unsafe.Add(a, uint32(l0+ca)))
												bb = jC ^ 7336514198459093435
												J = 32
												eU = int64(uint64(bb) >> (uint(J) % 64))
												eV = int64(uint64(ba) >> (uint(J) % 64))
												aw = 4294967295
												eW = bb & aw
												eX = ba & aw
												eY = eW * eX
												eZ = int64(uint64(eY)>>(uint(J)%64)) + eW*eV
												e0 = eX*eU + eZ&aw
												*(*int64)(unsafe.Add(a, uint32(cb)+8)) = ba*eT + eT*bb + eU*eV + int64(uint64(eZ)>>(uint(J)%64)) + int64(uint64(e0)>>(uint(J)%64))
												*(*int64)(unsafe.Add(a, uint32(cb))) = eY&aw | e0<<(uint(J)%64)
												jD = *(*int64)(unsafe.Add(a, uint32(b)+200))
												jE = *(*int64)(unsafe.Add(a, uint32(b)+192))
												e1 = eS + (jD ^ jE)
												if v == 13 {
													j = e1
												} else {
													cc = b + 176
													jF = *(*int64)(unsafe.Add(a, uint32(l0+216)))
													bc = jF ^ 8573350489219836230
													e2 = 0
													jG = *(*int64)(unsafe.Add(a, uint32(l0+208)))
													bd = jG ^ -1217880312389983593
													K = 32
													e3 = int64(uint64(bd) >> (uint(K) % 64))
													e4 = int64(uint64(bc) >> (uint(K) % 64))
													ax = 4294967295
													e5 = bd & ax
													e6 = bc & ax
													e7 = e5 * e6
													e8 = int64(uint64(e7)>>(uint(K)%64)) + e5*e4
													e9 = e6*e3 + e8&ax
													*(*int64)(unsafe.Add(a, uint32(cc)+8)) = bc*e2 + e2*bd + e3*e4 + int64(uint64(e8)>>(uint(K)%64)) + int64(uint64(e9)>>(uint(K)%64))
													*(*int64)(unsafe.Add(a, uint32(cc))) = e7&ax | e9<<(uint(K)%64)
													jH = *(*int64)(unsafe.Add(a, uint32(b)+184))
													jI = *(*int64)(unsafe.Add(a, uint32(b)+176))
													fa = e1 + (jH ^ jI)
													if v == 14 {
														j = fa
													} else {
														cd = b + 160
														jJ = *(*int64)(unsafe.Add(a, uint32(l0+232)))
														be = jJ ^ -2282891677615274041
														fb = 0
														jK = *(*int64)(unsafe.Add(a, uint32(l0+224)))
														bf = jK ^ -4909775443879730369
														L = 32
														fc = int64(uint64(bf) >> (uint(L) % 64))
														fd = int64(uint64(be) >> (uint(L) % 64))
														ay = 4294967295
														fe = bf & ay
														ff = be & ay
														fg = fe * ff
														fh = int64(uint64(fg)>>(uint(L)%64)) + fe*fd
														fi = ff*fc + fh&ay
														*(*int64)(unsafe.Add(a, uint32(cd)+8)) = be*fb + fb*bf + fc*fd + int64(uint64(fh)>>(uint(L)%64)) + int64(uint64(fi)>>(uint(L)%64))
														*(*int64)(unsafe.Add(a, uint32(cd))) = fg&ay | fi<<(uint(L)%64)
														jL = *(*int64)(unsafe.Add(a, uint32(b)+168))
														jM = *(*int64)(unsafe.Add(a, uint32(b)+160))
														j = fa + (jL ^ jM)
													}
												}
											}
										}
									}
								}
							}
							ce = b + 144
							cf = l0 + l1
							jN = *(*int64)(unsafe.Add(a, uint32(cf-8)))
							bg = jN ^ -1453760514566526364
							fj = 0
							jO = *(*int64)(unsafe.Add(a, uint32(cf-16)))
							bh = jO ^ 8320639771003045937
							N = 32
							fk = int64(uint64(bh) >> (uint(N) % 64))
							fl = int64(uint64(bg) >> (uint(N) % 64))
							az = 4294967295
							fm = bh & az
							fn = bg & az
							fo = fm * fn
							fp = int64(uint64(fo)>>(uint(N)%64)) + fm*fl
							fq = fn*fk + fp&az
							*(*int64)(unsafe.Add(a, uint32(ce)+8)) = bg*fj + fj*bh + fk*fl + int64(uint64(fp)>>(uint(N)%64)) + int64(uint64(fq)>>(uint(N)%64))
							*(*int64)(unsafe.Add(a, uint32(ce))) = fo&az | fq<<(uint(N)%64)
							jP = *(*int64)(unsafe.Add(a, uint32(b)+152))
							jQ = *(*int64)(unsafe.Add(a, uint32(b)+144))
							W = j + (jP ^ jQ)
						} else {
							cg = b + 112
							ch = l1 - 1
							ad = ch & -32
							jR = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[92])))
							ac = int32(uint32(ch) >> 5)
							ci = ac << 4
							cj = l0 + ci
							jS = *(*int64)(unsafe.Add(a, uint32(cj+8)))
							bi = jR ^ jS
							fr = 0
							jT = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[93])))
							jU = *(*int64)(unsafe.Add(a, uint32(cj)))
							bj = jT ^ jU
							O = 32
							fs = int64(uint64(bj) >> (uint(O) % 64))
							ft = int64(uint64(bi) >> (uint(O) % 64))
							aA = 4294967295
							fu = bj & aA
							fv = bi & aA
							fw = fu * fv
							fx = int64(uint64(fw)>>(uint(O)%64)) + fu*ft
							fy = fv*fs + fx&aA
							*(*int64)(unsafe.Add(a, uint32(cg)+8)) = bi*fr + fr*bj + fs*ft + int64(uint64(fx)>>(uint(O)%64)) + int64(uint64(fy)>>(uint(O)%64))
							*(*int64)(unsafe.Add(a, uint32(cg))) = fw&aA | fy<<(uint(O)%64)
							ck = b + 128
							jV = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[94])))
							ae = l0 + l1
							cl = ae - ci
							jW = *(*int64)(unsafe.Add(a, uint32(cl-8)))
							bk = jV ^ jW
							fz = 0
							jX = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[95])))
							jY = *(*int64)(unsafe.Add(a, uint32(cl-16)))
							bl = jX ^ jY
							P = 32
							fA = int64(uint64(bl) >> (uint(P) % 64))
							fB = int64(uint64(bk) >> (uint(P) % 64))
							aB = 4294967295
							fC = bl & aB
							fD = bk & aB
							fE = fC * fD
							fF = int64(uint64(fE)>>(uint(P)%64)) + fC*fB
							fG = fD*fA + fF&aB
							*(*int64)(unsafe.Add(a, uint32(ck)+8)) = bk*fz + fz*bl + fA*fB + int64(uint64(fF)>>(uint(P)%64)) + int64(uint64(fG)>>(uint(P)%64))
							*(*int64)(unsafe.Add(a, uint32(ck))) = fE&aB | fG<<(uint(P)%64)
							jZ = *(*int64)(unsafe.Add(a, uint32(b)+120))
							j0 = *(*int64)(unsafe.Add(a, uint32(b)+112))
							j1 = *(*int64)(unsafe.Add(a, uint32(b)+136))
							j2 = *(*int64)(unsafe.Add(a, uint32(b)+128))
							fH = dd + (jZ ^ j0) + (j1 ^ j2)
							if ac == 0 {
								W = fH
							} else {
								cm = b + 96
								aI = ac - 1
								af = aI << 5
								j3 = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[92])))
								cn = aI << 4
								co = l0 + cn
								j4 = *(*int64)(unsafe.Add(a, uint32(co+8)))
								bm = j3 ^ j4
								fI = 0
								j5 = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[93])))
								j6 = *(*int64)(unsafe.Add(a, uint32(co)))
								bn = j5 ^ j6
								Q = 32
								fJ = int64(uint64(bn) >> (uint(Q) % 64))
								fK = int64(uint64(bm) >> (uint(Q) % 64))
								aC = 4294967295
								fL = bn & aC
								fM = bm & aC
								fN = fL * fM
								fO = int64(uint64(fN)>>(uint(Q)%64)) + fL*fK
								fP = fM*fJ + fO&aC
								*(*int64)(unsafe.Add(a, uint32(cm)+8)) = bm*fI + fI*bn + fJ*fK + int64(uint64(fO)>>(uint(Q)%64)) + int64(uint64(fP)>>(uint(Q)%64))
								*(*int64)(unsafe.Add(a, uint32(cm))) = fN&aC | fP<<(uint(Q)%64)
								cp = b + 80
								j7 = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[94])))
								cq = ae - cn
								j8 = *(*int64)(unsafe.Add(a, uint32(cq-8)))
								bo = j7 ^ j8
								fQ = 0
								j9 = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[95])))
								ka = *(*int64)(unsafe.Add(a, uint32(cq-16)))
								bp = j9 ^ ka
								R = 32
								fR = int64(uint64(bp) >> (uint(R) % 64))
								fS = int64(uint64(bo) >> (uint(R) % 64))
								aD = 4294967295
								fT = bp & aD
								fU = bo & aD
								fV = fT * fU
								fW = int64(uint64(fV)>>(uint(R)%64)) + fT*fS
								fX = fU*fR + fW&aD
								*(*int64)(unsafe.Add(a, uint32(cp)+8)) = bo*fQ + fQ*bp + fR*fS + int64(uint64(fW)>>(uint(R)%64)) + int64(uint64(fX)>>(uint(R)%64))
								*(*int64)(unsafe.Add(a, uint32(cp))) = fV&aD | fX<<(uint(R)%64)
								kb = *(*int64)(unsafe.Add(a, uint32(b)+104))
								kc = *(*int64)(unsafe.Add(a, uint32(b)+96))
								kd = *(*int64)(unsafe.Add(a, uint32(b)+88))
								ke = *(*int64)(unsafe.Add(a, uint32(b)+80))
								fY = fH + (kb ^ kc) + (kd ^ ke)
								if aI == 0 {
									W = fY
								} else {
									cr = b - -64
									aJ = ac - 2
									ag = aJ << 5
									kf = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[92])))
									cs = aJ << 4
									ct = l0 + cs
									kg = *(*int64)(unsafe.Add(a, uint32(ct+8)))
									bq = kf ^ kg
									fZ = 0
									kh = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[93])))
									ki = *(*int64)(unsafe.Add(a, uint32(ct)))
									br = kh ^ ki
									S = 32
									f0 = int64(uint64(br) >> (uint(S) % 64))
									f1 = int64(uint64(bq) >> (uint(S) % 64))
									aE = 4294967295
									f2 = br & aE
									f3 = bq & aE
									f4 = f2 * f3
									f5 = int64(uint64(f4)>>(uint(S)%64)) + f2*f1
									f6 = f3*f0 + f5&aE
									*(*int64)(unsafe.Add(a, uint32(cr)+8)) = bq*fZ + fZ*br + f0*f1 + int64(uint64(f5)>>(uint(S)%64)) + int64(uint64(f6)>>(uint(S)%64))
									*(*int64)(unsafe.Add(a, uint32(cr))) = f4&aE | f6<<(uint(S)%64)
									cu = b + 48
									kj = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[94])))
									cv = ae - cs
									kk = *(*int64)(unsafe.Add(a, uint32(cv-8)))
									bs = kj ^ kk
									f7 = 0
									kl = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[95])))
									km = *(*int64)(unsafe.Add(a, uint32(cv-16)))
									bt = kl ^ km
									T = 32
									f8 = int64(uint64(bt) >> (uint(T) % 64))
									f9 = int64(uint64(bs) >> (uint(T) % 64))
									aF = 4294967295
									ga = bt & aF
									gb = bs & aF
									gc = ga * gb
									gd = int64(uint64(gc)>>(uint(T)%64)) + ga*f9
									ge = gb*f8 + gd&aF
									*(*int64)(unsafe.Add(a, uint32(cu)+8)) = bs*f7 + f7*bt + f8*f9 + int64(uint64(gd)>>(uint(T)%64)) + int64(uint64(ge)>>(uint(T)%64))
									*(*int64)(unsafe.Add(a, uint32(cu))) = gc&aF | ge<<(uint(T)%64)
									kn = *(*int64)(unsafe.Add(a, uint32(b)+72))
									ko = *(*int64)(unsafe.Add(a, uint32(b)+64))
									kp = *(*int64)(unsafe.Add(a, uint32(b)+56))
									kq = *(*int64)(unsafe.Add(a, uint32(b)+48))
									gf = fY + (kn ^ ko) + (kp ^ kq)
									if aJ == 0 {
										W = gf
									} else {
										cw = b + 32
										cx = ac - 3
										ah = cx << 5
										kr = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[92])))
										cy = cx << 4
										cz = l0 + cy
										ks = *(*int64)(unsafe.Add(a, uint32(cz+8)))
										bu = kr ^ ks
										gg = 0
										kt = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[93])))
										ku = *(*int64)(unsafe.Add(a, uint32(cz)))
										bv = kt ^ ku
										U = 32
										gh = int64(uint64(bv) >> (uint(U) % 64))
										gi = int64(uint64(bu) >> (uint(U) % 64))
										aG = 4294967295
										gj = bv & aG
										gk = bu & aG
										gl = gj * gk
										gm = int64(uint64(gl)>>(uint(U)%64)) + gj*gi
										gn = gk*gh + gm&aG
										*(*int64)(unsafe.Add(a, uint32(cw)+8)) = bu*gg + gg*bv + gh*gi + int64(uint64(gm)>>(uint(U)%64)) + int64(uint64(gn)>>(uint(U)%64))
										*(*int64)(unsafe.Add(a, uint32(cw))) = gl&aG | gn<<(uint(U)%64)
										cA = 16
										cB = b + cA
										kv = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[94])))
										cC = ae - cy
										kw = *(*int64)(unsafe.Add(a, uint32(cC-8)))
										bw = kv ^ kw
										gp = 0
										kx = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[95])))
										ky = *(*int64)(unsafe.Add(a, uint32(cC-cA)))
										bx = kx ^ ky
										V = 32
										gq = int64(uint64(bx) >> (uint(V) % 64))
										gr = int64(uint64(bw) >> (uint(V) % 64))
										aH = 4294967295
										gs = bx & aH
										gt = bw & aH
										gu = gs * gt
										gv = int64(uint64(gu)>>(uint(V)%64)) + gs*gr
										gw = gt*gq + gv&aH
										*(*int64)(unsafe.Add(a, uint32(cB)+8)) = bw*gp + gp*bx + gq*gr + int64(uint64(gv)>>(uint(V)%64)) + int64(uint64(gw)>>(uint(V)%64))
										*(*int64)(unsafe.Add(a, uint32(cB))) = gu&aH | gw<<(uint(V)%64)
										kz = *(*int64)(unsafe.Add(a, uint32(b)+40))
										kA = *(*int64)(unsafe.Add(a, uint32(b)+32))
										kB = *(*int64)(unsafe.Add(a, uint32(b)+24))
										kC = *(*int64)(unsafe.Add(a, uint32(b)+16))
										W = gf + (kz ^ kA) + (kB ^ kC)
									}
								}
							}
						}
						gx = (W ^ int64(uint64(W)>>37)) * 1609587791953885689
						ab = int64(uint64(gx)>>32) ^ gx
					} else {
						cD = l1 - 1
						cE = cD & -1024
						cF = int32(uint32(cD) >> 10)
						if cF == 0 {
							bG = 3266489917
							bH = -7046029288634856825
							bI = -4417276706812531889
							bJ = 1609587929392839161
							bK = -8796714831421723037
							bL = 2246822519
							bM = 2870177450012600261
							bN = 2654435761
						} else {
							gy = 3266489917
							gz = -7046029288634856825
							gA = -4417276706812531889
							gB = 1609587929392839161
							gC = -8796714831421723037
							gD = 2246822519
							gE = 2870177450012600261
							gF = 2654435761
							aK = l0
							cG = bW
							for {
								c--
								if c < 0 {
									c = base.StepsOut(m, c)
								}
								gG = gy
								gH = gz
								gI = gA
								gJ = gB
								gK = gC
								gL = gD
								gM = gE
								gN = gF
								e = aK
								f = 0
								for {
									c--
									if c < 0 {
										c = base.StepsOut(m, c)
									}
									gO = *(*int64)(unsafe.Add(a, uint32(e+48)))
									gP = *(*int64)(unsafe.Add(a, uint32(e+56)))
									kD = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[96])))
									gQ = gP ^ kD
									k = 4294967295
									l = 32
									by = gO + gN + gQ&k*int64(uint64(gQ)>>(uint(l)%64))
									kE = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[97])))
									gR = kE ^ gO
									bz = gP + gM + gR&k*int64(uint64(gR)>>(uint(l)%64))
									gS = *(*int64)(unsafe.Add(a, uint32(e+32)))
									gT = *(*int64)(unsafe.Add(a, uint32(e+40)))
									kF = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[98])))
									gU = gT ^ kF
									bA = gS + gL + gU&k*int64(uint64(gU)>>(uint(l)%64))
									kG = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[99])))
									gV = kG ^ gS
									bB = gT + gK + gV&k*int64(uint64(gV)>>(uint(l)%64))
									gW = *(*int64)(unsafe.Add(a, uint32(e+16)))
									gX = *(*int64)(unsafe.Add(a, uint32(e+24)))
									kH = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[94])))
									gY = gX ^ kH
									bC = gW + gJ + gY&k*int64(uint64(gY)>>(uint(l)%64))
									kI = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[95])))
									gZ = kI ^ gW
									bD = gI + gX + gZ&k*int64(uint64(gZ)>>(uint(l)%64))
									g0 = *(*int64)(unsafe.Add(a, uint32(e)))
									cH = 8
									g1 = *(*int64)(unsafe.Add(a, uint32(e+cH)))
									kJ = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[92])))
									g2 = g1 ^ kJ
									bE = g0 + gH + g2&k*int64(uint64(g2)>>(uint(l)%64))
									kK = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[93])))
									g3 = kK ^ g0
									bF = gG + g1 + g3&k*int64(uint64(g3)>>(uint(l)%64))
									cI = f + cH
									if cI != 128 {
										gG = bF
										gH = bE
										gI = bD
										gJ = bC
										gK = bB
										gL = bA
										gM = bz
										gN = by
										e = e - -64
										f = cI
										continue
									}
									break
									break
								}
								n = 47
								o = 2654435761
								g4 = (by ^ int64(uint64(by)>>(uint(n)%64)) ^ 9097354517224871855) * o
								g5 = (bz ^ int64(uint64(bz)>>(uint(n)%64)) ^ 2883454493032893253) * o
								g6 = (bA ^ int64(uint64(bA)>>(uint(n)%64)) ^ -3588858202114426737) * o
								g7 = (bB ^ int64(uint64(bB)>>(uint(n)%64)) ^ -242834301215959509) * o
								g8 = (bC ^ int64(uint64(bC)>>(uint(n)%64)) ^ -7032137544937171245) * o
								g9 = (bD ^ int64(uint64(bD)>>(uint(n)%64)) ^ 5321830579834785047) * o
								ha = (bE ^ int64(uint64(bE)>>(uint(n)%64)) ^ -1485321483350670907) * o
								hb = (bF ^ int64(uint64(bF)>>(uint(n)%64)) ^ -4329134394285701654) * o
								cJ = cG + 1
								if cJ != cF {
									gy = hb
									gz = ha
									gA = g9
									gB = g8
									gC = g7
									gD = g6
									gE = g5
									gF = g4
									aK = aK + 1024
									cG = cJ
									continue
								}
								break
								break
							}
							bG = hb
							bH = ha
							bI = g9
							bJ = g8
							bK = g7
							bL = g6
							bM = g5
							bN = g4
						}
						cK = int32(uint32(l1+(cE^-1)) >> 6)
						if cK != 0 {
							hc = bG
							hd = bH
							he = bI
							hf = bJ
							hg = bK
							hh = bL
							hi = bM
							hj = bN
							g = l0 + cE
							h = 0
							for {
								c--
								if c < 0 {
									c = base.StepsOut(m, c)
								}
								hk = *(*int64)(unsafe.Add(a, uint32(g+48)))
								hl = *(*int64)(unsafe.Add(a, uint32(g+56)))
								kL = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[96])))
								hm = hl ^ kL
								p = 4294967295
								q = 32
								hn = hk + hj + hm&p*int64(uint64(hm)>>(uint(q)%64))
								kM = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[97])))
								ho = kM ^ hk
								hp = hl + hi + ho&p*int64(uint64(ho)>>(uint(q)%64))
								hq = *(*int64)(unsafe.Add(a, uint32(g+32)))
								hr = *(*int64)(unsafe.Add(a, uint32(g+40)))
								kN = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[98])))
								hs = hr ^ kN
								ht = hq + hh + hs&p*int64(uint64(hs)>>(uint(q)%64))
								kO = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[99])))
								hu = kO ^ hq
								hv = hr + hg + hu&p*int64(uint64(hu)>>(uint(q)%64))
								hw = *(*int64)(unsafe.Add(a, uint32(g+16)))
								hx = *(*int64)(unsafe.Add(a, uint32(g+24)))
								kP = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[94])))
								hy = hx ^ kP
								hz = hw + hf + hy&p*int64(uint64(hy)>>(uint(q)%64))
								kQ = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[95])))
								hA = kQ ^ hw
								hB = he + hx + hA&p*int64(uint64(hA)>>(uint(q)%64))
								hC = *(*int64)(unsafe.Add(a, uint32(g)))
								cL = 8
								hD = *(*int64)(unsafe.Add(a, uint32(g+cL)))
								kR = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[92])))
								hE = hD ^ kR
								hF = hC + hd + hE&p*int64(uint64(hE)>>(uint(q)%64))
								kS = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[93])))
								hG = kS ^ hC
								hH = hc + hD + hG&p*int64(uint64(hG)>>(uint(q)%64))
								cM = h + cL
								if cK<<3 != cM {
									hc = hH
									hd = hF
									he = hB
									hf = hz
									hg = hv
									hh = ht
									hi = hp
									hj = hn
									g = g - -64
									h = cM
									continue
								}
								break
								break
							}
							hI = hH
							hJ = hF
							hK = hB
							hL = hz
							hM = hv
							hN = ht
							hO = hp
							hP = hn
						} else {
							hI = bG
							hJ = bH
							hK = bI
							hL = bJ
							hM = bK
							hN = bL
							hO = bM
							hP = bN
						}
						cN = b + 448
						i = l0 + l1
						hQ = *(*int64)(unsafe.Add(a, uint32(i+-64)))
						hR = *(*int64)(unsafe.Add(a, uint32(i-56)))
						hS = hR ^ -4196251135427498811
						X = 4294967295
						r = 32
						bO = hQ + hJ + hS&X*int64(uint64(hS)>>(uint(r)%64)) ^ -6611157965513653271
						hT = 0
						hU = hQ ^ -1556992608276218209
						bP = hI + hR + hU&X*int64(uint64(hU)>>(uint(r)%64)) ^ 7914194659941938988
						hV = int64(uint64(bP) >> (uint(r) % 64))
						hW = int64(uint64(bO) >> (uint(r) % 64))
						hX = bP & X
						hY = bO & X
						hZ = hX * hY
						h0 = int64(uint64(hZ)>>(uint(r)%64)) + hX*hW
						h1 = hY*hV + h0&X
						*(*int64)(unsafe.Add(a, uint32(cN)+8)) = bO*hT + hT*bP + hV*hW + int64(uint64(h0)>>(uint(r)%64)) + int64(uint64(h1)>>(uint(r)%64))
						*(*int64)(unsafe.Add(a, uint32(cN))) = hZ&X | h1<<(uint(r)%64)
						cO = b + 432
						h2 = *(*int64)(unsafe.Add(a, uint32(i-48)))
						h3 = *(*int64)(unsafe.Add(a, uint32(i-40)))
						h4 = h3 ^ -3221803331004277491
						Y = 4294967295
						s = 32
						bQ = h2 + hL + h4&Y*int64(uint64(h4)>>(uint(s)%64)) ^ -3433288310154277810
						h5 = 0
						h6 = h2 ^ 1723580219865931905
						bR = h3 + hK + h6&Y*int64(uint64(h6)>>(uint(s)%64)) ^ -1839215637059881052
						h7 = int64(uint64(bR) >> (uint(s) % 64))
						h8 = int64(uint64(bQ) >> (uint(s) % 64))
						h9 = bR & Y
						ia = bQ & Y
						ib = h9 * ia
						ic = int64(uint64(ib)>>(uint(s)%64)) + h9*h8
						id = ia*h7 + ic&Y
						*(*int64)(unsafe.Add(a, uint32(cO)+8)) = bQ*h5 + h5*bR + h7*h8 + int64(uint64(ic)>>(uint(s)%64)) + int64(uint64(id)>>(uint(s)%64))
						*(*int64)(unsafe.Add(a, uint32(cO))) = ib&Y | id<<(uint(s)%64)
						cP = b + 416
						ie = *(*int64)(unsafe.Add(a, uint32(i-32)))
						ig = *(*int64)(unsafe.Add(a, uint32(i-24)))
						ih = ig ^ -8071399103737053674
						Z = 4294967295
						t = 32
						bS = ie + hN + ih&Z*int64(uint64(ih)>>(uint(t)%64)) ^ -8055285457383852172
						ii = 0
						ij = ie ^ 3143064850383918358
						bT = ig + hM + ij&Z*int64(uint64(ij)>>(uint(t)%64)) ^ 5046485836271438973
						ik = int64(uint64(bT) >> (uint(t) % 64))
						il = int64(uint64(bS) >> (uint(t) % 64))
						im = bT & Z
						in = bS & Z
						io = im * in
						ip = int64(uint64(io)>>(uint(t)%64)) + im*il
						iq = in*ik + ip&Z
						*(*int64)(unsafe.Add(a, uint32(cP)+8)) = bS*ii + ii*bT + ik*il + int64(uint64(ip)>>(uint(t)%64)) + int64(uint64(iq)>>(uint(t)%64))
						*(*int64)(unsafe.Add(a, uint32(cP))) = io&Z | iq<<(uint(t)%64)
						cQ = b + 400
						ir = *(*int64)(unsafe.Add(a, uint32(i-16)))
						is = *(*int64)(unsafe.Add(a, uint32(i-8)))
						it = is ^ -5825401622958753077
						aa = 4294967295
						u = 32
						bU = ir + hP + it&aa*int64(uint64(it)>>(uint(u)%64)) ^ 7336514198459093435
						iu = 0
						iv = ir ^ 5030012605302946040
						bV = is + hO + iv&aa*int64(uint64(iv)>>(uint(u)%64)) ^ 5920048007935066598
						iw = int64(uint64(bV) >> (uint(u) % 64))
						ix = int64(uint64(bU) >> (uint(u) % 64))
						iy = bV & aa
						iz = bU & aa
						iA = iy * iz
						iB = int64(uint64(iA)>>(uint(u)%64)) + iy*ix
						iC = iz*iw + iB&aa
						*(*int64)(unsafe.Add(a, uint32(cQ)+8)) = bU*iu + iu*bV + iw*ix + int64(uint64(iB)>>(uint(u)%64)) + int64(uint64(iC)>>(uint(u)%64))
						*(*int64)(unsafe.Add(a, uint32(cQ))) = iA&aa | iC<<(uint(u)%64)
						kT = *(*int64)(unsafe.Add(a, uint32(b)+456))
						kU = *(*int64)(unsafe.Add(a, uint32(b)+448))
						kV = *(*int64)(unsafe.Add(a, uint32(b)+440))
						kW = *(*int64)(unsafe.Add(a, uint32(b)+432))
						kX = *(*int64)(unsafe.Add(a, uint32(b)+424))
						kY = *(*int64)(unsafe.Add(a, uint32(b)+416))
						kZ = *(*int64)(unsafe.Add(a, uint32(b)+408))
						k0 = *(*int64)(unsafe.Add(a, uint32(b)+400))
						iD = base.I64_extend_i32_u(l1)*-7046029288634856825 + (kT ^ kU) + (kV ^ kW) + (kX ^ kY) + (kZ ^ k0)
						iE = (int64(uint64(iD)>>37) ^ iD) * 1609587791953885689
						ab = int64(uint64(iE)>>32) ^ iE
					}
				}
			}
		}
	}
	m.G0 = b + 464
	m.StepsLeft = c
	return ab
}
func Fn8128(m *base.Module, l0 float64, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var bj, ex, h, bk, n, bl, aq, bm, g, Q, ey, c, bn, bo, bp, x int32
	var s, k, y, bq, ar, br, bs, R, as, S, bt, ez, eA, T, at, bu int32
	var eB, e, au, bv, z, av, bw, U, V, bx, by, bz, aw, ax, bA, bB int32
	var bC, bD, d, bE, bF, W, X, bG, bH, Y, bI, bJ, bK, bL, bM, bN int32
	var A, B, ay, eC, bO, bP, bQ, bR, eD, az, Z, aA, bS, aa, C, bT int32
	var bU, bV, bW, bX, bY, bZ, b0, aB, b1, aC, b2, b3, b4, b5, b6, ab int32
	var b7, b8, eE, aD, b9, ca, cb, cc, cd, D, t, E, ce, cf, cg, u int32
	var ch, ci, cj, eF, aE, eG, eH, eI, aF, ck, cl, cm, cn, aG, co, cp int32
	var eJ, cq, cr, cs, aH, ct, cu, cv, cw, eK, aI, cx, aJ, eL, aK, aL int32
	var cy, ac, eM, cz, ad, ae, cA, cB, cC, aM, aN, cD, l, cE, cF, cG int32
	var cH, F, cI, cJ, aO, cK, f, i, cL, cM, cN, cO, G, eN, af, ag int32
	var ah, cP, eO, cQ, eP, cR, ai, aj, aP, ak, cS, cT, cU, aQ, p, cV int32
	var al, aR, cW, am, cX, cY, cZ, c0, aS, c1, c2, c3, c4, c5, aT, v int32
	var c6, c7, c8, c9, w, aU, da, db, aV, dc, dd, de, j int32
	var q int64
	var df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du float64
	var dv, dw, dx, dy, dz, dA, dB, dC, r, an, dD, aW, dE, H, dF, aX float64
	var dG, aY, dH, dI, aZ, a0, a1, dJ, dK, dL, dM, dN, dO, eQ, dP, dQ float64
	var dR, dS, dT, eR, eS, eT, eU, a2, dU, eV, eW, a3, a4, a5, dV, dW float64
	var dX, eX, dY, dZ, eY, a6, a7, d0, eZ, I, d1, d2, J, d3, d4, K float64
	var d5, a8, d6, d7, L, o, d8, d9, e0, e1, e2, e3, a9, ea, e4, e5 float64
	var ba, eb, ec, N, ao, bb, ed, ee, O, bc, ef, bd, eg, eh, ei, e6 float64
	var e7, e8, e9, fa, fb, fc, fd, be, ej, ek, fe, ff, el, bf, em, fg float64
	var en, bg, eo, fh, fi, fj, fk, ep, P, eq, fl, bh, er, fm, fn, fo float64
	var fp, bi, es, et, fq, eu, ap, ev, ew, fr, fs float64
	bj = 0
	ex = m.G0
	h = ex - 48
	m.G0 = h
	q = base.I64_reinterpret_f64(l0)
	bk = base.I32_wrap_i64(int64(uint64(q) >> 32))
	n = bk & 2147483647
	if uint32(n) <= 1074752122 {
		goto t
	}
	if uint32(n) <= 1075594811 {
		goto u
	}
	if 1094263290 < uint32(n) {
		goto v
	}
g:
	r = base.F64_add(base.F64_add(base.F64_mul(l0, float64(0.6366197723675814)), float64(6.755399441055744e+15)), float64(-6.755399441055744e+15))
	an = base.F64_add(l0, base.F64_mul(r, float64(-1.5707963267341256)))
	dD = base.F64_mul(r, float64(6.077100506506192e-11))
	aW = base.F64_sub(an, dD)
	*(*float64)(unsafe.Add(a, uint32(l1))) = aW
	bl = int32(uint32(n) >> 20)
	if bl-base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(aW))>>52))&2047 < 17 {
		aZ = aW
		a0 = an
		a1 = dD
		goto i
	}
	dE = base.F64_mul(r, float64(6.077100506303966e-11))
	H = base.F64_sub(an, dE)
	dF = base.F64_sub(base.F64_mul(r, float64(2.0222662487959506e-21)), base.F64_sub(base.F64_sub(an, H), dE))
	aX = base.F64_sub(H, dF)
	*(*float64)(unsafe.Add(a, uint32(l1))) = aX
	if bl-base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(aX))>>52))&2047 < 50 {
		goto w
	}
	dG = base.F64_mul(r, float64(2.0222662487111665e-21))
	aY = base.F64_sub(H, dG)
	dH = base.F64_sub(base.F64_mul(r, float64(8.4784276603689e-32)), base.F64_sub(base.F64_sub(H, aY), dG))
	dI = base.F64_sub(aY, dH)
	*(*float64)(unsafe.Add(a, uint32(l1))) = dI
	aZ = dI
	a0 = aY
	a1 = dH
i:
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_sub(base.F64_sub(a0, aZ), a1)
	j = base.I32_trunc_sat_f64_s(r)
a:
	m.G0 = h + 48
	m.StepsLeft = b
	return j
v:
	if 2146435072 <= uint32(n) {
		goto x
	}
	dK = base.F64_reinterpret_i64(q&4503599627370495 | 4710765210229538816)
	dL = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(dK))
	*(*float64)(unsafe.Add(a, uint32(h)+16)) = dL
	dM = float64(1.6777216e+07)
	dN = base.F64_mul(base.F64_sub(dK, dL), dM)
	dO = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(dN))
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = dO
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = base.F64_mul(base.F64_sub(dN, dO), dM)
	aq = h + 32
	bm = 4
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = bm - 1
	eQ = *(*float64)(unsafe.Add(a, uint32(aq)))
	if base.F64_eq(eQ, float64(0)) != 0 {
		aq = aq - 8
		bm = g
		goto y
	}
	Q = h + 16
	ey = m.G0
	c = ey - 560
	m.G0 = c
	bn = int32(uint32(n)>>20) - 1046
	bo = base.I32_div_s(bn-3, int32(24))
	bp = 0
	if bp < bo {
		goto z
	}
	x = bp
A:
	s = bn + x*-24
	k = *(*int32)(unsafe.Add(a, _consts[100]))
	y = g - 1
	bq = k + y
	if bq < 0 {
		goto j
	}
	ar = x - y
	if bq != 0 {
		goto B
	}
	at = ar
	bu = bj
C:
	if at < 0 {
		goto D
	}
	eB = *(*int32)(unsafe.Add(a, uint32(at<<2)+uint32(_consts[101])))
	dR = base.F64_convert_i32_s(eB)
E:
	*(*float64)(unsafe.Add(a, uint32(c+320+bu<<3))) = dR
j:
	e = s - 24
	au = 0
	if au < k {
		goto F
	}
	bv = au
G:
	z = au
	av = g<<3 + c + 304
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g <= 0 {
		goto I
	}
	bw = 0
	dS = float64(0)
	if y != 0 {
		goto J
	}
	dU = dS
	ax = bw
K:
	bA = 3
	eV = *(*float64)(unsafe.Add(a, uint32(Q+ax<<(uint(bA)%32))))
	eW = *(*float64)(unsafe.Add(a, uint32(c+320+(z+y-ax)<<(uint(bA)%32))))
	a3 = base.F64_add(base.F64_mul(eV, eW), dU)
k:
	*(*float64)(unsafe.Add(a, uint32(c+z<<3))) = a3
	if z != bv {
		z = z + 1
		av = av + 8
		goto H
	}
	bB = 48 - s
	bC = c + 476
	bD = 2
	d = k
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = d << 3
	a4 = *(*float64)(unsafe.Add(a, uint32(c+bE)))
	if d <= 0 {
		I = a4
		goto l
	}
	bF = 0
	if d == 1 {
		goto M
	}
	a5 = a4
	W = bE + (c - 16)
	X = c + 480
	bG = bF
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dV = float64(5.960464477539063e-08)
	dW = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(base.F64_mul(a5, dV)))
	dX = float64(-1.6777216e+07)
	*(*int32)(unsafe.Add(a, uint32(X))) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(dW, dX), a5))
	bH = 8
	eX = *(*float64)(unsafe.Add(a, uint32(W+bH)))
	dY = base.F64_add(eX, dW)
	dZ = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(base.F64_mul(dY, dV)))
	*(*int32)(unsafe.Add(a, uint32(X+4))) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(dZ, dX), dY))
	eY = *(*float64)(unsafe.Add(a, uint32(W)))
	a6 = base.F64_add(eY, dZ)
	Y = bG + 2
	if d&2147483646 != Y {
		a5 = a6
		W = W - 16
		X = X + bH
		bG = Y
		goto N
	}
	if d&1 == 0 {
		I = a6
		goto l
	}
	a7 = a6
	bI = Y
	bJ = d - Y
O:
	d0 = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(base.F64_mul(a7, float64(5.960464477539063e-08))))
	*(*int32)(unsafe.Add(a, uint32(c+480+bI<<2))) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(d0, float64(-1.6777216e+07)), a7))
	eZ = *(*float64)(unsafe.Add(a, uint32(c+bJ<<3-8)))
	I = base.F64_add(eZ, d0)
l:
	if 1024 <= e {
		goto P
	}
	if -1023 < e {
		J = I
		A = e
		goto b
	}
	d2 = base.F64_mul(I, float64(2.004168360008973e-292))
	if 4294965304 < uint32(e) {
		goto Q
	}
	bM = -2960
	if uint32(e) <= uint32(bM) {
		goto R
	}
	bN = e
S:
	J = base.F64_mul(d2, float64(2.004168360008973e-292))
	A = bN + 1938
b:
	d3 = base.F64_mul(J, base.F64_reinterpret_i64(base.I64_extend_i32_u(A+1023)<<52))
	d4 = base.F64_add(base.F64_mul(base.F64_floor(base.F64_mul(d3, float64(0.125))), float64(-8)), d3)
	B = base.I32_trunc_sat_f64_s(d4)
	K = base.F64_sub(d4, base.F64_convert_i32_s(B))
	ay = 0
	eC = base.B2i32(e <= ay)
	if eC == ay {
		goto T
	}
	if e != 0 {
		goto U
	}
	eD = *(*int32)(unsafe.Add(a, uint32(d<<2+c+476)))
	az = B
	Z = eD >> 23
V:
	if Z <= 0 {
		o = K
		t = Z
		E = az
		goto c
	}
	aA = Z
	bS = az
W:
	if d <= 0 {
		ab = 1
		goto h
	}
	aa = 0
	if d != 1 {
		goto X
	}
	b2 = aa
	b3 = aa
Y:
	b4 = c + 480 + b2<<2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if b3 != 0 {
		goto Z
	}
	if b5 == 0 {
		ab = 1
		goto h
	}
	b6 = 16777216
aa:
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - b5
	ab = 0
h:
	if e <= ay {
		goto m
	}
	switch s - 25 {
	case 0:
		b7 = 8388607
		goto n
	case 1:
		goto ab
	default:
	}
m:
	aD = bS + 1
	if aA != 2 {
		o = K
		t = aA
		E = aD
		goto c
	}
	d5 = base.F64_sub(float64(1), K)
	b9 = 2
	if ab != 0 {
		o = d5
		t = b9
		E = aD
		goto c
	}
	a8 = float64(1)
	if 1024 <= e {
		goto ac
	}
	if -1023 < e {
		L = a8
		D = e
		goto d
	}
	d7 = base.F64_mul(a8, float64(2.004168360008973e-292))
	if 4294965304 < uint32(e) {
		goto ad
	}
	cc = -2960
	if uint32(e) <= uint32(cc) {
		goto ae
	}
	cd = e
af:
	L = base.F64_mul(d7, float64(2.004168360008973e-292))
	D = cd + 1938
d:
	o = base.F64_sub(d5, base.F64_mul(L, base.F64_reinterpret_i64(base.I64_extend_i32_u(D+1023)<<52)))
	t = b9
	E = aD
c:
	if base.F64_eq(o, float64(0)) != 0 {
		goto ag
	}
	l = 24 - s
	if 1024 <= l {
		goto ah
	}
	if -1023 < l {
		N = o
		F = l
		goto e
	}
	ec = base.F64_mul(o, float64(2.004168360008973e-292))
	if 4294965304 < uint32(l) {
		goto ai
	}
	cG = -2960
	if uint32(l) <= uint32(cG) {
		goto aj
	}
	cH = l
ak:
	N = base.F64_mul(ec, float64(2.004168360008973e-292))
	F = cH + 1938
e:
	ao = base.F64_mul(N, base.F64_reinterpret_i64(base.I64_extend_i32_u(F+1023)<<52))
	if base.F64_ge(ao, float64(1.6777216e+07)) != 0 {
		goto al
	}
	cJ = base.I32_trunc_sat_f64_s(ao)
	aO = d
	cK = e
am:
	*(*int32)(unsafe.Add(a, uint32(c+480+aO<<2))) = cJ
	f = aO
	i = cK
an:
	if 0 <= f {
		goto ao
	}
ap:
	if f < 0 {
		goto aq
	}
	cZ = 3
	if f&cZ == cZ {
		goto ar
	}
	c0 = 3
	em = float64(0)
	aS = c + 160 + f<<(uint(c0)%32)
	c1 = f
	c2 = (f + 1) & c0
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c3 = 1
	c4 = c1 - c3
	fg = *(*float64)(unsafe.Add(a, uint32(aS)))
	en = base.F64_add(em, fg)
	c5 = c2 - c3
	if c5 != 0 {
		em = en
		aS = aS - 8
		c1 = c4
		c2 = c5
		goto as
	}
	bg = en
	aT = c4
at:
	if uint32(f) < 3 {
		P = bg
		goto o
	}
	eo = bg
	v = aT<<3 + c + 136
	c6 = aT + 1
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fh = *(*float64)(unsafe.Add(a, uint32(v+24)))
	fi = *(*float64)(unsafe.Add(a, uint32(v+16)))
	fj = *(*float64)(unsafe.Add(a, uint32(v+8)))
	fk = *(*float64)(unsafe.Add(a, uint32(v)))
	ep = base.F64_add(base.F64_add(base.F64_add(base.F64_add(eo, fh), fi), fj), fk)
	c7 = c6 - 4
	if c7 != 0 {
		eo = ep
		v = v - 32
		c6 = c7
		goto au
	}
	P = ep
o:
	if t != 0 {
		goto av
	}
	eq = P
aw:
	*(*float64)(unsafe.Add(a, uint32(h))) = eq
	fl = *(*float64)(unsafe.Add(a, uint32(c)+160))
	bh = base.F64_sub(fl, P)
	if f <= 0 {
		ap = bh
		goto p
	}
	c8 = 3
	c9 = f & c8
	if uint32(c8) <= uint32(f-1) {
		goto ax
	}
	es = bh
	db = 1
ay:
	et = es
	aV = c + 160 + db<<3
	dc = c9
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fq = *(*float64)(unsafe.Add(a, uint32(aV)))
	eu = base.F64_add(et, fq)
	dd = dc - 1
	if dd != 0 {
		et = eu
		aV = aV + 8
		dc = dd
		goto az
	}
	ap = eu
p:
	if t != 0 {
		goto aA
	}
	ev = ap
aB:
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = ev
	m.G0 = c + 560
	de = E & 7
	ew = *(*float64)(unsafe.Add(a, uint32(h)))
	if q < 0 {
		goto aC
	}
	*(*float64)(unsafe.Add(a, uint32(l1))) = ew
	fs = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = fs
	j = de
	goto a
t:
	if bk&1048575 == 598523 {
		goto g
	}
	if uint32(n) <= 1073928572 {
		goto aD
	}
	if 0 <= q {
		goto aE
	}
	do = base.F64_add(l0, float64(3.1415926534682512))
	dp = float64(1.2154201013012384e-10)
	dq = base.F64_add(do, dp)
	*(*float64)(unsafe.Add(a, uint32(l1))) = dq
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(do, dq), dp)
	j = -2
	goto a
aD:
	if !(0 <= q) {
		di = base.F64_add(l0, float64(1.5707963267341256))
		dj = float64(6.077100506506192e-11)
		dk = base.F64_add(di, dj)
		*(*float64)(unsafe.Add(a, uint32(l1))) = dk
		*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(di, dk), dj)
		j = -1
		goto a
	}
	df = base.F64_add(l0, float64(-1.5707963267341256))
	dg = float64(-6.077100506506192e-11)
	dh = base.F64_add(df, dg)
	*(*float64)(unsafe.Add(a, uint32(l1))) = dh
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(df, dh), dg)
	j = 1
	goto a
aE:
	dl = base.F64_add(l0, float64(-3.1415926534682512))
	dm = float64(-1.2154201013012384e-10)
	dn = base.F64_add(dl, dm)
	*(*float64)(unsafe.Add(a, uint32(l1))) = dn
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(dl, dn), dm)
	j = 2
	goto a
u:
	if uint32(n) <= 1075183036 {
		goto aF
	}
	if n == 1075388923 {
		goto g
	}
	if 0 <= q {
		goto aG
	}
	dA = base.F64_add(l0, float64(6.2831853069365025))
	dB = float64(2.430840202602477e-10)
	dC = base.F64_add(dA, dB)
	*(*float64)(unsafe.Add(a, uint32(l1))) = dC
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(dA, dC), dB)
	j = -4
	goto a
aF:
	if n == 1074977148 {
		goto g
	}
	if !(0 <= q) {
		du = base.F64_add(l0, float64(4.712388980202377))
		dv = float64(1.8231301519518578e-10)
		dw = base.F64_add(du, dv)
		*(*float64)(unsafe.Add(a, uint32(l1))) = dw
		*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(du, dw), dv)
		j = -3
		goto a
	}
	dr = base.F64_add(l0, float64(-4.712388980202377))
	ds = float64(-1.8231301519518578e-10)
	dt = base.F64_add(dr, ds)
	*(*float64)(unsafe.Add(a, uint32(l1))) = dt
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(dr, dt), ds)
	j = 3
	goto a
aG:
	dx = base.F64_add(l0, float64(-6.2831853069365025))
	dy = float64(-2.430840202602477e-10)
	dz = base.F64_add(dx, dy)
	*(*float64)(unsafe.Add(a, uint32(l1))) = dz
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(dx, dz), dy)
	j = 4
	goto a
w:
	aZ = aX
	a0 = H
	a1 = dF
	goto i
x:
	dJ = base.F64_sub(l0, l0)
	*(*float64)(unsafe.Add(a, uint32(l1))) = dJ
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = dJ
	j = 0
	goto a
z:
	x = bo
	goto A
B:
	br = g + k
	bs = 2
	R = c + 320
	as = bj
	S = x<<(uint(bs)%32) - g<<(uint(bs)%32) + 18603496
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = ar + as
	if 0 <= bt {
		goto aI
	}
	dP = float64(0)
aJ:
	*(*float64)(unsafe.Add(a, uint32(R))) = dP
	if -1 <= bt {
		goto aK
	}
	dQ = float64(0)
aL:
	*(*float64)(unsafe.Add(a, uint32(R+8))) = dQ
	T = as + 2
	if br&-2 != T {
		R = R + 16
		as = T
		S = S + 8
		goto aH
	}
	if br&1 == 0 {
		goto j
	}
	at = ar + T
	bu = T
	goto C
aI:
	ez = *(*int32)(unsafe.Add(a, uint32(S-4)))
	dP = base.F64_convert_i32_s(ez)
	goto aJ
aK:
	eA = *(*int32)(unsafe.Add(a, uint32(S)))
	dQ = base.F64_convert_i32_s(eA)
	goto aL
D:
	dR = float64(0)
	goto E
F:
	bv = k
	goto G
I:
	a3 = float64(0)
	goto k
J:
	dT = dS
	U = av
	V = Q
	bx = bw
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = 8
	eR = *(*float64)(unsafe.Add(a, uint32(V+by)))
	eS = *(*float64)(unsafe.Add(a, uint32(U)))
	eT = *(*float64)(unsafe.Add(a, uint32(V)))
	eU = *(*float64)(unsafe.Add(a, uint32(U+by)))
	a2 = base.F64_add(base.F64_mul(eR, eS), base.F64_add(base.F64_mul(eT, eU), dT))
	bz = 16
	aw = bx + 2
	if g&2147483646 != aw {
		dT = a2
		U = U - bz
		V = V + bz
		bx = aw
		goto aM
	}
	if g&1 == 0 {
		a3 = a2
		goto k
	}
	dU = a2
	ax = aw
	goto K
M:
	a7 = a4
	bI = bF
	bJ = d
	goto O
P:
	d1 = base.F64_mul(I, float64(8.98846567431158e+307))
	if uint32(e) < 2047 {
		goto aN
	}
	bK = 3069
	if uint32(bK) <= uint32(e) {
		goto aO
	}
	bL = e
aP:
	J = base.F64_mul(d1, float64(8.98846567431158e+307))
	A = bL - 2046
	goto b
aN:
	J = d1
	A = e - 1023
	goto b
aO:
	bL = bK
	goto aP
Q:
	J = d2
	A = e + 969
	goto b
R:
	bN = bM
	goto S
U:
	if base.F64_ge(K, float64(0.5)) != 0 {
		aA = 2
		bS = B
		goto W
	}
	o = K
	t = 0
	E = B
	goto c
T:
	bO = d<<2 + c + 476
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = bP >> (uint(bB) % 32)
	bR = bP - bQ<<(uint(bB)%32)
	*(*int32)(unsafe.Add(a, uint32(bO))) = bR
	az = bQ + B
	Z = bR >> (uint(47-s) % 32)
	goto V
X:
	C = c + 480
	bT = aa
	bU = aa
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = *(*int32)(unsafe.Add(a, uint32(C)))
	if bU != 0 {
		goto aR
	}
	if bV == 0 {
		goto aS
	}
	bW = 16777216
aT:
	*(*int32)(unsafe.Add(a, uint32(C))) = bW - bV
	bX = 0
aU:
	bY = C + 4
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if bX != 0 {
		goto aV
	}
	b0 = 16777215
aW:
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - bZ
	aB = 1
	b1 = 0
aX:
	aC = bT + 2
	if d&2147483646 != aC {
		C = C + 8
		bT = aC
		bU = aB
		goto aQ
	}
	if d&1 == 0 {
		ab = b1
		goto h
	}
	b2 = aC
	b3 = aB
	goto Y
aS:
	bX = 1
	goto aU
aR:
	bW = 16777215
	goto aT
aY:
	aB = 0
	b1 = 1
	goto aX
aV:
	if bZ == 0 {
		goto aY
	}
	b0 = 16777216
	goto aW
Z:
	b6 = 16777215
	goto aa
n:
	b8 = d<<2 + c + 476
	eE = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = eE & b7
	goto m
ab:
	b7 = 4194303
	goto n
ac:
	d6 = base.F64_mul(a8, float64(8.98846567431158e+307))
	if uint32(e) < 2047 {
		goto aZ
	}
	ca = 3069
	if uint32(ca) <= uint32(e) {
		goto a0
	}
	cb = e
a1:
	L = base.F64_mul(d6, float64(8.98846567431158e+307))
	D = cb - 2046
	goto d
aZ:
	L = d6
	D = e - 1023
	goto d
a0:
	cb = ca
	goto a1
ad:
	L = d7
	D = e + 969
	goto d
ae:
	cd = cc
	goto af
ag:
	if d <= k {
		goto q
	}
	ce = d - k
	cf = ce & 3
	cg = 0
	if uint32(k-d) <= 4294967292 {
		goto a2
	}
	cm = cg
	cn = d
a3:
	aG = bC + cn<<2
	co = cm
	cp = cf
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aG)))
	cq = eJ | co
	cr = cp - 1
	if cr != 0 {
		aG = aG - 4
		co = cq
		cp = cr
		goto a4
	}
	cs = cq
a5:
	if cs == 0 {
		goto q
	}
	aH = d<<2 + c + 476
	ct = d
	cu = e
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = ct - 1
	cw = cu - 24
	eK = *(*int32)(unsafe.Add(a, uint32(aH)))
	if eK == 0 {
		aH = aH - 4
		ct = cv
		cu = cw
		goto a6
	}
	f = cv
	i = cw
	goto an
q:
	aI = bC + k<<(uint(bD)%32)
	cx = d
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = cx + 1
	eL = *(*int32)(unsafe.Add(a, uint32(aI)))
	if eL == 0 {
		aI = aI - 4
		cx = aJ
		goto a7
	}
	aK = d
	aL = c + 312 + (d+g)<<3
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = aK + g
	ac = aK + 1
	eM = *(*int32)(unsafe.Add(a, uint32(x<<(uint(bD)%32)+18603488+ac<<2)))
	*(*float64)(unsafe.Add(a, uint32(c+320+cy<<3))) = base.F64_convert_i32_s(eM)
	if g <= 0 {
		goto a9
	}
	cz = 0
	d8 = float64(0)
	if y != 0 {
		goto ba
	}
	ea = d8
	aN = cz
bb:
	cD = 3
	e4 = *(*float64)(unsafe.Add(a, uint32(Q+aN<<(uint(cD)%32))))
	e5 = *(*float64)(unsafe.Add(a, uint32(c+320+(cy-aN)<<(uint(cD)%32))))
	ba = base.F64_add(base.F64_mul(e4, e5), ea)
r:
	*(*float64)(unsafe.Add(a, uint32(c+ac<<3))) = ba
	if ac < aJ {
		aK = ac
		aL = aL + 8
		goto a8
	}
	d = aJ
	goto L
a2:
	u = c + 464 + d<<2
	ch = cg
	ci = d
	cj = ce & -4
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eF = *(*int32)(unsafe.Add(a, uint32(u)))
	aE = 4
	eG = *(*int32)(unsafe.Add(a, uint32(u+aE)))
	eH = *(*int32)(unsafe.Add(a, uint32(u+8)))
	eI = *(*int32)(unsafe.Add(a, uint32(u+12)))
	aF = eF | (eG | (eH | (eI | ch)))
	ck = ci - aE
	cl = cj - aE
	if cl != 0 {
		u = u - 16
		ch = aF
		ci = ck
		cj = cl
		goto bc
	}
	if cf == 0 {
		cs = aF
		goto a5
	}
	cm = aF
	cn = ck
	goto a3
a9:
	ba = float64(0)
	goto r
ba:
	d9 = d8
	ad = aL
	ae = Q
	cA = cz
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = 8
	e0 = *(*float64)(unsafe.Add(a, uint32(ae+cB)))
	e1 = *(*float64)(unsafe.Add(a, uint32(ad)))
	e2 = *(*float64)(unsafe.Add(a, uint32(ae)))
	e3 = *(*float64)(unsafe.Add(a, uint32(ad+cB)))
	a9 = base.F64_add(base.F64_mul(e0, e1), base.F64_add(base.F64_mul(e2, e3), d9))
	cC = 16
	aM = cA + 2
	if g&2147483646 != aM {
		d9 = a9
		ad = ad - cC
		ae = ae + cC
		cA = aM
		goto bd
	}
	if g&1 == 0 {
		ba = a9
		goto r
	}
	ea = a9
	aN = aM
	goto bb
ah:
	eb = base.F64_mul(o, float64(8.98846567431158e+307))
	if uint32(l) < 2047 {
		goto be
	}
	cE = 3069
	if uint32(cE) <= uint32(l) {
		goto bf
	}
	cF = l
bg:
	N = base.F64_mul(eb, float64(8.98846567431158e+307))
	F = cF - 2046
	goto e
be:
	N = eb
	F = l - 1023
	goto e
bf:
	cF = cE
	goto bg
ai:
	N = ec
	F = l + 969
	goto e
aj:
	cH = cG
	goto ak
al:
	cI = base.I32_trunc_sat_f64_s(base.F64_mul(ao, float64(5.960464477539063e-08)))
	*(*int32)(unsafe.Add(a, uint32(c+480+d<<2))) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(base.F64_convert_i32_s(cI), float64(-1.6777216e+07)), ao))
	cJ = cI
	aO = d + 1
	cK = s
	goto am
ao:
	bb = float64(1)
	if 1024 <= i {
		goto bh
	}
	if -1023 < i {
		O = bb
		G = i
		goto f
	}
	ee = base.F64_mul(bb, float64(2.004168360008973e-292))
	if 4294965304 < uint32(i) {
		goto bi
	}
	cN = -2960
	if uint32(i) <= uint32(cN) {
		goto bj
	}
	cO = i
bk:
	O = base.F64_mul(ee, float64(2.004168360008973e-292))
	G = cO + 1938
f:
	bc = base.F64_mul(O, base.F64_reinterpret_i64(base.I64_extend_i32_u(G+1023)<<52))
	if f&1 != 0 {
		goto bl
	}
	eN = *(*int32)(unsafe.Add(a, uint32(c+480+f<<2)))
	*(*float64)(unsafe.Add(a, uint32(c+f<<3))) = base.F64_mul(bc, base.F64_convert_i32_s(eN))
	ef = base.F64_mul(bc, float64(5.960464477539063e-08))
	af = f - 1
bm:
	if f != 0 {
		goto bn
	}
bo:
	ai = f
	aj = c + f<<3
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = f - ai
	if k < aP {
		goto bq
	}
	ak = aP
br:
	if ak < 0 {
		goto bs
	}
	cS = ak + 1
	cT = 3
	cU = cS & cT
	if uint32(ak) < uint32(cT) {
		goto bt
	}
	aQ = 0
	ei = float64(0)
	p = aQ
	cV = aQ
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e6 = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[102])))
	al = p + aj
	e7 = *(*float64)(unsafe.Add(a, uint32(al+24)))
	e8 = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[103])))
	e9 = *(*float64)(unsafe.Add(a, uint32(al+16)))
	fa = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[104])))
	fb = *(*float64)(unsafe.Add(a, uint32(al+8)))
	fc = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[105])))
	fd = *(*float64)(unsafe.Add(a, uint32(al)))
	be = base.F64_add(base.F64_mul(e6, e7), base.F64_add(base.F64_mul(e8, e9), base.F64_add(base.F64_mul(fa, fb), base.F64_add(base.F64_mul(fc, fd), ei))))
	aR = cV - 4
	if aQ-cS&-4 != aR {
		ei = be
		p = p + 32
		cV = aR
		goto bu
	}
	if cU == 0 {
		bf = be
		goto s
	}
	ej = be
	cW = 0 - aR
bv:
	ek = ej
	am = cW << 3
	cX = cU
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fe = *(*float64)(unsafe.Add(a, uint32(am)+uint32(_consts[105])))
	ff = *(*float64)(unsafe.Add(a, uint32(am+aj)))
	el = base.F64_add(base.F64_mul(fe, ff), ek)
	cY = cX - 1
	if cY != 0 {
		ek = el
		am = am + 8
		cX = cY
		goto bw
	}
	bf = el
s:
	*(*float64)(unsafe.Add(a, uint32(c+160+aP<<3))) = bf
	if 0 < ai {
		ai = ai - 1
		aj = aj - 8
		goto bp
	}
	goto ap
bh:
	ed = base.F64_mul(bb, float64(8.98846567431158e+307))
	if uint32(i) < 2047 {
		goto bx
	}
	cL = 3069
	if uint32(cL) <= uint32(i) {
		goto by
	}
	cM = i
bz:
	O = base.F64_mul(ed, float64(8.98846567431158e+307))
	G = cM - 2046
	goto f
bx:
	O = ed
	G = i - 1023
	goto f
by:
	cM = cL
	goto bz
bi:
	O = ee
	G = i + 969
	goto f
bj:
	cO = cN
	goto bk
bl:
	ef = bc
	af = f
	goto bm
bn:
	bd = ef
	ag = af<<2 + c + 476
	ah = af<<3 + c - 8
	cP = af + 1
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eg = float64(5.960464477539063e-08)
	eh = base.F64_mul(bd, eg)
	eO = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*float64)(unsafe.Add(a, uint32(ah))) = base.F64_mul(eh, base.F64_convert_i32_s(eO))
	cQ = 8
	eP = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	*(*float64)(unsafe.Add(a, uint32(ah+cQ))) = base.F64_mul(bd, base.F64_convert_i32_s(eP))
	cR = cP - 2
	if cR != 0 {
		bd = base.F64_mul(eh, eg)
		ag = ag - cQ
		ah = ah - 16
		cP = cR
		goto bA
	}
	goto bo
bq:
	ak = k
	goto br
bs:
	bf = float64(0)
	goto s
bt:
	ej = float64(0)
	cW = 0
	goto bv
aq:
	P = float64(0)
	goto o
ar:
	bg = float64(0)
	aT = f
	goto at
av:
	eq = base.F64_neg(P)
	goto aw
ax:
	er = bh
	w = c + 192
	aU = 0
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fm = *(*float64)(unsafe.Add(a, uint32(w-24)))
	fn = *(*float64)(unsafe.Add(a, uint32(w-16)))
	fo = *(*float64)(unsafe.Add(a, uint32(w-8)))
	fp = *(*float64)(unsafe.Add(a, uint32(w)))
	bi = base.F64_add(base.F64_add(base.F64_add(base.F64_add(er, fm), fn), fo), fp)
	da = aU + 4
	if f&2147483644 != da {
		er = bi
		w = w + 32
		aU = da
		goto bB
	}
	if c9 == 0 {
		ap = bi
		goto p
	}
	es = bi
	db = aU + 5
	goto ay
aA:
	ev = base.F64_neg(ap)
	goto aB
aC:
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_neg(ew)
	fr = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_neg(fr)
	j = 0 - de
	goto a
}
