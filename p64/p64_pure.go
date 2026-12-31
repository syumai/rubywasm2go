package p64

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p54"
	"unsafe"
)

func Fn258(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, iY, iZ, i0, i1, i2, i, i3, i4, i5, i6, i7, i8, i9, ja, jb int32
	var jc, jd, je, jf, jg, jh, ji, jj, c, av, l, a4, e4, a5, cO, e5 int32
	var e6, e7, e8, e9, fa, a6, ab, a7, a8, jk, jl, jm, jn, jo, jp, jq int32
	var p, jr, js, fb, cP, d, jt, aL, ju, ac, jv, cQ, jw, fc, fd, fe int32
	var ff, cR, cS, fg, aw, fh, fi, fj, jx, jy, jz, a9, cT, fk, cU, ba int32
	var fl, fm, fn, cV, fo, fp, fq, fr, fs, ft, cW, cX, cY, cZ, c0, c1 int32
	var c2, c3, c4, c5, g, h, ax, k, q, jA, fu, jB, jC, c6, jD, bb int32
	var jE, ak, r, fv, fw, al, bc, c7, aM, fx, c8, c9, fy, jF, jG, fz int32
	var da, fA, fB, fC, jH, fD, fE, jI, db, dc, jJ, bd, fF, fG, fH, aN int32
	var fI, fJ, be, fK, jK, jL, dd, de, ad, fL, fM, jM, jN, fN, jO, jP int32
	var jQ, jR, jS, jT, fO, jU, fP, fQ, fR, fS, fT, bf, fU, fV, df, dg int32
	var fW, jV, jW, fX, dh, fY, fZ, jX, f0, bg, di, f1, dj, f2, dk, f3 int32
	var f4, f5, jY, bh, dl, dm, dn, bi, do, bj, dp, dq, f, dr, jZ, f6 int32
	var f7, n, s, f8, t, f9, ga, ds, dt, du, e, j0, gb, bk, dv, gc int32
	var gd, dw, bl, dx, aO, dy, am, ge, gf, ay, gg, gh, j1, j2, j3, j4 int32
	var bm, dz, gi, gj, gk, gl, gm, dA, gn, gp, j5, gq, gr, gs, gt, gu int32
	var ae, bn, bo, bp, j6, gv, dB, gw, gx, gy, j7, dC, gz, gA, gB, gC int32
	var gD, gE, dD, Z, bq, dE, Y, u, j8, j9, gF, ka, aP, an, kb, br int32
	var kc, kd, ke, kf, kg, aQ, kh, ki, kj, kk, dF, dG, gG, gH, kl, km int32
	var kn, ko, kp, kq, kr, gI, ks, kt, dH, bs, dI, bt, ku, gJ, kv, kw int32
	var bu, kx, gK, ky, kz, kA, kB, kC, kD, aR, kE, kF, kG, gL, kH, kI int32
	var kJ, bv, kK, gM, kL, kM, kN, kO, kP, bw, kQ, kR, kS, kT, dJ, dK int32
	var dL, gN, kU, kV, kW, kX, kY, kZ, k0, gO, k1, k2, az, dM, bx, by int32
	var k3, gP, gQ, k4, k5, bz, k6, gR, k7, gS, k8, k9, la, lb, lc, ld int32
	var bA, le, lf, lg, gT, lh, bB, li, gU, gV, aA, lj, gW, lk, dN, ao int32
	var ll, bC, lm, ln, lo, lp, lq, aS, lr, ls, lt, lu, dO, dP, gX, gY int32
	var lv, lw, lx, ly, lz, lA, lB, gZ, lC, lD, dQ, bD, dR, bE, lE, g0 int32
	var lF, lG, bF, lH, g1, lI, lJ, lK, lL, lM, lN, aT, lO, lP, lQ, lR int32
	var lS, lT, lU, bG, lV, g2, lW, lX, lY, lZ, l4, bH, l5, l6, l7, l8 int32
	var dS, dT, dU, g3, l9, ma, mb, mc, md, me, mf, g4, mg, mh, aB, dV int32
	var bI, bJ, mi, g5, g6, mj, mk, bK, ml, g7, mm, g8, mn, mo, mp, mq int32
	var mr, ms, bL, mt, mu, mv, g9, mw, bM, mx, ha, hb, hc, hd, he, my int32
	var dW, mz, hf, mA, af, bN, P, ap, mB, mC, aU, mD, bO, mE, mF, mG int32
	var mH, mI, aV, mJ, mK, mL, mM, dX, dY, hg, hh, mN, mO, mP, mQ, mR int32
	var mS, mT, hi, mU, mV, dZ, bP, d0, bQ, mW, hj, mX, mY, bR, mZ, hk int32
	var m0, m1, m2, m3, m4, m5, aW, m6, m7, m8, m9, na, nb, bS, nc, hl int32
	var nd, ne, nf, ng, nh, bT, ni, nj, nk, nl, d1, d2, d3, hm, nm, nn int32
	var no, np, nq, nr, ns, hn, nt, nu, aC, d4, bU, bV, nv, ho, hp, nw int32
	var nx, bW, ny, hq, nz, hr, nA, nB, nC, nD, nE, nF, bX, nG, nH, nI int32
	var hs, nJ, bY, nK, ht, hu, hv, nL, nM, d5, nN, nO, hw, nP, bZ, aq int32
	var Q, nQ, b0, nR, nS, nT, nU, nV, aX, nW, nX, nY, nZ, d6, d7, hx int32
	var hy, n0, n1, n2, n3, n4, n5, n6, hz, n7, n8, d8, b1, d9, b2, n9 int32
	var hA, oa, ob, b3, oc, hB, od, oe, of, og, oh, oi, aY, oj, ok, ol int32
	var om, on, oo, op, b4, oq, hC, or, os, ot, ou, ov, b5, ow, ox, oy int32
	var oz, ea, eb, ec, hD, oA, oB, oC, oD, oE, oF, oG, hE, oH, oI, aD int32
	var ed, b6, b7, oJ, hF, hG, oK, oL, b8, oM, hH, oN, hI, oO, oP, oQ int32
	var oR, oS, oT, b9, oU, oV, oW, hJ, oX, ca, oY, oZ, cb, o0, ee, hK int32
	var ef, eg, o1, hL, o2, hM, o3, cc, ag, ah, o4, cd, o5, o6, o7, o8 int32
	var o9, aZ, pa, pb, pc, pd, eh, ei, hN, hO, pe, pf, pg, ph, pi, pj int32
	var pk, hP, pl, pm, ej, ce, ek, cf, pn, hQ, po, pp, cg, pq, hR, pr int32
	var ps, pt, pu, pv, pw, a0, px, py, pz, pA, pB, pC, pD, ch, pE, hS int32
	var pF, pG, pH, pI, pJ, ci, pK, pL, pM, pN, el, em, en, hT, pO, pP int32
	var pQ, pR, pS, pT, pU, hU, pV, pW, aE, eo, cj, ck, pX, hV, hW, pY int32
	var pZ, cl, p0, hX, p1, hY, p2, p3, p4, p5, p6, p7, cm, p8, p9, qa int32
	var hZ, qb, cn, qc, ep, eq, er, es, qd, h0, h1, qe, qf, qg, qh, qi int32
	var co, qj, qk, ql, qm, et, eu, ev, h2, qn, qo, qp, qq, qr, qs, qt int32
	var h3, qu, qv, aF, ew, cp, cq, qw, h4, h5, qx, qy, cr, qz, h6, qA int32
	var h7, qB, qC, qD, qE, qF, qG, cs, qH, qI, qJ, h8, qK, h9, R, S int32
	var T, U, V, qL, qM, ia, ex, ib, ic, id, ie, qN, ig, W, ct, ih int32
	var ey, ii, ai, ar, aG, ez, eA, cu, as, eB, eC, eD, eE, qO, ij, qP int32
	var ik, cv, eF, il, qQ, qR, qS, qT, a1, cw, eG, eH, eI, qU, cx, qV int32
	var qW, qX, qY, qZ, a2, q0, q1, q2, q3, eJ, eK, im, in, q4, q5, q6 int32
	var q7, q8, q9, ra, io, rb, rc, eL, cy, eM, cz, rd, ip, re, rf, cA int32
	var rg, iq, rh, ri, rj, rk, rl, rm, a3, rn, ro, rp, rq, rr, eN, rs int32
	var rt, cB, ru, ir, rv, rw, rx, ry, rz, cC, rA, rB, rC, rD, eO, eP int32
	var eQ, is, rE, rF, rG, rH, rI, rJ, rK, it, rL, rM, aH, eR, cD, cE int32
	var rN, iu, iv, rO, rP, cF, rQ, iw, rR, ix, rS, rT, rU, rV, rW, rX int32
	var cG, rY, rZ, r0, iy, r1, iz, r2, iA, r3, r4, iB, eS, iC, iD, r5 int32
	var r6, iE, iF, aI, aJ, r7, iG, eT, eU, r8, v, w, x, y, z, A int32
	var B, C, D, E, F, G, H, I, J, K, L, N, r9, sa, sb, sc int32
	var sd, se, j, sf, sg, sh int32
	var si, cH, eV, cI, sj, eW, sk, iH, iI, at, iJ, cJ, sl, eX, sm, iK int64
	var iL, au, eY, cK, sn, eZ, so, iM, iN, aK, iO, iP, cL, sp, e0, sq int64
	var iQ, iR, aj, cM, sr, e1, ss, iS, iT, aa, X, iU, iV, cN, st, e2 int64
	var su, iW, iX, e3, O int64
	o = 0
	iY = m.G1
	if iY == 2 {
		goto C
	}
	c = l0
	av = l1
	l = l2
	a4 = l3
	e4 = o
	a5 = o
	cH = 0
	cO = o
	e5 = o
	e6 = o
	e7 = o
	e8 = o
	e9 = o
	fa = o
	a6 = o
	ab = o
	a7 = o
	a8 = o
D:
	jk = m.G1
	if jk == 2 {
		goto E
	}
	p = o
F:
	jr = m.G1
	if jr == 0 {
		goto G
	}
	cP = e4
	d = e6
H:
	jt = m.G1
	if jt == 0 {
		goto I
	}
	c2 = av
	c3 = cP
	c4 = a5
	c5 = cO
	g = e5
	h = e7
	ax = e8
	k = e9
	q = fa
J:
	jA = m.G1
	fu = 0
	if base.B2i32(jA == fu)|base.B2i32(p == fu) != 0 {
		goto K
	}
	c6 = c2
L:
	jD = m.G1
	if jD != 0 {
		goto M
	}
	bb = base.B2i32(c6 == 0)
N:
	jE = m.G1
	if jE == 0 {
		goto O
	}
	do = bb
	bj = a4
	dp = c3
	dq = c4
	f = c5
	dr = ab
P:
	jZ = m.G1
	if jZ == 0 {
		goto Q
	}
	f7 = do
	n = a6
	s = dr
	f8 = a7
	t = a8
R:
	f9 = f7
	ga = bj
	ds = dp
	dt = dq
	eV = cH
	du = ax
	e = f8
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j0 = m.G1
	if j0 == 0 {
		goto T
	}
	Z = f9
	bq = ga
	dE = ds
	Y = dt
	u = du
U:
	j8 = m.G1
	if j8 == 0 {
		goto V
	}
	aP = bq
	an = dE
	cI = eV
W:
	kb = m.G1
	if base.B2i32(kb == 0)|base.B2i32(p == 1) != 0 {
		goto X
	}
	at = cI
Y:
	kI = m.G1
	if kI == 0 {
		goto Z
	}
	bv = aP
aa:
	kK = m.G1
	if base.B2i32(kK == 0)|base.B2i32(p == 2) != 0 {
		goto ab
	}
	bB = bv
ac:
	li = m.G1
	if li == 0 {
		goto ad
	}
	gV = bB
	aA = an
	iJ = at
ae:
	lj = m.G1
	if lj == 0 {
		goto af
	}
	dN = Z
	ao = gV
	cJ = iJ
ag:
	ll = m.G1
	if base.B2i32(ll == 0)|base.B2i32(p == 3) != 0 {
		goto ah
	}
	au = cJ
ai:
	lS = m.G1
	if lS == 0 {
		goto aj
	}
	bG = dN
ak:
	lV = m.G1
	if base.B2i32(lV == 0)|base.B2i32(p == 4) != 0 {
		goto al
	}
	bM = bG
am:
	mx = m.G1
	if mx == 0 {
		goto an
	}
	hb = bM
ao:
	hc = hb
	hd = ao
	he = aA
	eY = au
ap:
	my = m.G1
	if my == 0 {
		goto aq
	}
	af = hc
	bN = hd
	P = he
	ap = Y
ar:
	mB = m.G1
	if mB == 0 {
		goto as
	}
	aU = bN
	cK = eY
at:
	mD = m.G1
	if base.B2i32(mD == 0)|base.B2i32(p == 5) != 0 {
		goto au
	}
	aK = cK
av:
	na = m.G1
	if na == 0 {
		goto aw
	}
	bS = aU
ax:
	nc = m.G1
	if base.B2i32(nc == 0)|base.B2i32(p == 6) != 0 {
		goto ay
	}
	bY = bS
az:
	nK = m.G1
	if nK == 0 {
		goto aA
	}
	hu = bY
aB:
	hv = hu
	iO = aK
aC:
	nL = m.G1
	if nL == 0 {
		goto aD
	}
	bZ = af
	aq = hv
	Q = ap
	cL = iO
aE:
	nQ = m.G1
	if base.B2i32(nQ == 0)|base.B2i32(p == 7) != 0 {
		goto aF
	}
	aj = cL
aG:
	on = m.G1
	if on == 0 {
		goto aH
	}
	b4 = bZ
aI:
	oq = m.G1
	if base.B2i32(oq == 0)|base.B2i32(p == 8) != 0 {
		goto aJ
	}
	ca = b4
aK:
	oY = m.G1
	if oY == 0 {
		goto aL
	}
	cc = ca
	ag = aq
	ah = P
	cM = aj
aM:
	o4 = m.G1
	if base.B2i32(o4 == 0)|base.B2i32(p == 9) != 0 {
		goto aN
	}
	aa = cM
aO:
	pB = m.G1
	if pB == 0 {
		goto aP
	}
	ch = cc
aQ:
	pE = m.G1
	if base.B2i32(pE == 0)|base.B2i32(p == 10) != 0 {
		goto aR
	}
	cn = ch
aS:
	qc = m.G1
	if qc == 0 {
		goto aT
	}
	er = cn
	es = e
aU:
	qd = m.G1
	if base.B2i32(qd == 0)|base.B2i32(p == 11) != 0 {
		goto aV
	}
	h9 = er
aW:
	R = h9
	S = ag
	T = ah
	U = Q
	X = aa
	V = es
b:
	qL = m.G1
	if qL == 0 {
		goto aX
	}
	ex = R
	ib = S
	ic = T
	id = U
	iU = X
	ie = V
aY:
	qN = m.G1
	if qN != 0 {
		goto aZ
	}
	ig = ex
a0:
	W = c
	ct = ex
	ih = ib
	ey = ig
	ii = id
	iV = iU
	ai = f
	ar = g
	aG = d
	ez = h
	eA = u
	cu = k
	as = q
	eB = n
	eC = s
	eD = ie
	eE = t
a1:
	qO = m.G1
	if qO == 0 {
		goto a2
	}
	a1 = ct
	cw = l
	eG = ih
	eH = ey
	eI = ii
	cN = iV
a3:
	qU = m.G1
	if base.B2i32(qU == 0)|base.B2i32(p == 12) != 0 {
		goto a4
	}
	e3 = cN
a5:
	rr = m.G1
	if rr != 0 {
		goto a6
	}
	eN = base.B2i32(e3 < 0)
a7:
	rs = m.G1
	if rs == 0 {
		goto a8
	}
	cB = eN
a9:
	ru = m.G1
	if base.B2i32(ru == 0)|base.B2i32(p == 13) != 0 {
		goto ba
	}
	iz = cB
bb:
	r2 = m.G1
	iA = 0
	if base.B2i32(r2 == iA)&base.B2i32(iA <= iz) != 0 {
		eT = a1
		eU = aG
		goto f
	}
bc:
	r3 = m.G1
	if r3 == 0 {
		goto bd
	}
	eS = W
	iC = a1
	iD = aG
be:
	r5 = m.G1
	if r5 == 0 {
		goto bf
	}
	iF = iC
bg:
	aI = iF
	aJ = iD
c:
	r7 = m.G1
	if r7 != 0 {
		goto bh
	}
	iG = -1
bi:
	eT = iG
	eU = aJ
f:
	r8 = m.G1
	if r8 == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 - 76
	i2 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(i2)))
	i3 = *(*int32)(unsafe.Add(a, uint32(i)))
	i4 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	i5 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	i6 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	i7 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	si = *(*int64)(unsafe.Add(a, uint32(i)+24))
	i8 = *(*int32)(unsafe.Add(a, uint32(i)+32))
	i9 = *(*int32)(unsafe.Add(a, uint32(i)+36))
	ja = *(*int32)(unsafe.Add(a, uint32(i)+40))
	jb = *(*int32)(unsafe.Add(a, uint32(i)+44))
	jc = *(*int32)(unsafe.Add(a, uint32(i)+48))
	jd = *(*int32)(unsafe.Add(a, uint32(i)+52))
	je = *(*int32)(unsafe.Add(a, uint32(i)+56))
	jf = *(*int32)(unsafe.Add(a, uint32(i)+60))
	jg = *(*int32)(unsafe.Add(a, uint32(i)+64))
	jh = *(*int32)(unsafe.Add(a, uint32(i)+68))
	ji = *(*int32)(unsafe.Add(a, uint32(i)+72))
	jj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = i3
	av = jj
	l = i4
	a4 = i5
	e4 = i6
	a5 = i7
	cH = si
	cO = i8
	e5 = i9
	e6 = ja
	e7 = jb
	e8 = jc
	e9 = jd
	fa = je
	a6 = jg
	ab = jf
	a7 = jh
	a8 = ji
	goto D
a:
	r9 = m.G2
	sa = *(*int32)(unsafe.Add(a, uint32(r9)))
	*(*int32)(unsafe.Add(a, uint32(sa))) = N
	sb = m.G2
	sc = m.G2
	sd = *(*int32)(unsafe.Add(a, uint32(sc)))
	*(*int32)(unsafe.Add(a, uint32(sb))) = sd + 4
	se = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(se)))
	*(*int32)(unsafe.Add(a, uint32(j))) = v
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = A
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = F
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = G
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = H
	*(*int32)(unsafe.Add(a, uint32(j)+60)) = J
	*(*int32)(unsafe.Add(a, uint32(j)+64)) = I
	*(*int32)(unsafe.Add(a, uint32(j)+68)) = K
	*(*int32)(unsafe.Add(a, uint32(j)+72)) = L
	sf = m.G2
	sg = m.G2
	sh = *(*int32)(unsafe.Add(a, uint32(sg)))
	*(*int32)(unsafe.Add(a, uint32(sf))) = sh + 76
	m.StepsLeft = b
	return 0
E:
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn - 4
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	p = jq
	goto F
G:
	js = m.G0
	fb = js - 2048
	m.G0 = fb
	cP = base.B2i32(c == 0)
	d = fb
	goto H
I:
	if cP != 0 {
		cQ = av
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(av)))
	ju = base.B2i32(aL == 0)
	if aL == 0 {
		cQ = av
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(av)+4))
	jv = base.B2i32(0 <= ac)
	if 0 <= ac {
		goto bk
	}
	cQ = jv
g:
	*(*int32)(unsafe.Add(a, _consts[0])) = 28
	aI = cQ
	aJ = d
	goto c
bk:
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	fc = 0
	fd = base.B2i32(jw&1 == fc)
	if fd == fc {
		goto bl
	}
	fe = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ff = fe + ac
	cR = base.B2i32(uint32(ff) < 1009)
	if cR == 0 {
		goto bm
	}
	if ac == 0 {
		goto bn
	}
	cS = ac & 3
	fg = 0
	if 4 <= uint32(ac) {
		goto bo
	}
	fl = aL
	fm = a5
	fn = fg
bp:
	cV = fl
	fo = cS
	fp = fn
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	fr = fq + fp*65587
	fs = 1
	ft = cV + fs
	cW = fo - fs
	if cW != 0 {
		cV = ft
		fo = cW
		fp = fr
		goto bq
	}
	cX = ft
	cY = cW
	cZ = fm
	c0 = fq
	c1 = fr
h:
	c2 = cX
	c3 = cY
	c4 = cZ
	c5 = c0
	g = ac
	h = c1
	ax = ff
	k = aL
	q = fe
	goto J
bl:
	*(*int32)(unsafe.Add(a, _consts[0])) = 63
	aI = fd
	aJ = d
	goto c
bm:
	*(*int32)(unsafe.Add(a, _consts[0])) = 28
	aI = cR
	aJ = d
	goto c
bn:
	cX = cR
	cY = ju
	cZ = a5
	c0 = cO
	c1 = 0
	goto h
bo:
	aw = aL
	fh = ac & 2147483644
	fi = fg
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(aw+3))))
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(aw+2))))
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(aw+1))))
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	a9 = 65587
	cT = fj + (jx+(jy+(jz+fi*a9)*a9)*a9)*a9
	fk = 4
	cU = aw + fk
	ba = fh - fk
	if ba != 0 {
		aw = cU
		fh = ba
		fi = cT
		goto br
	}
	if cS == 0 {
		cX = cU
		cY = cS
		cZ = ba
		c0 = fj
		c1 = cT
		goto h
	}
	fl = cU
	fm = ba
	fn = cT
	goto bp
K:
	m.StepsLeft = b - 1
	jB = Fn256(m, c, h)
	a = m.M
	b = m.StepsLeft
	jC = m.G1
	if jC == 1 {
		v = c
		w = c2
		x = l
		y = a4
		z = c3
		A = c4
		O = cH
		B = c5
		C = g
		D = d
		E = h
		F = ax
		G = k
		H = q
		I = a6
		J = ab
		K = a7
		L = a8
		N = 0
		goto a
	}
	c6 = jB
	goto L
M:
	bb = c6
	goto N
O:
	if bb != 0 {
		eS = c
		iC = bb
		iD = d
		goto be
	}
	ak = c + 44
	r = int32(*(*int16)(unsafe.Add(a, uint32(c)+44)))
	if a4 == 1 {
		goto bs
	}
	if r <= 0 {
		goto bt
	}
	fS = 1
	if r == fS {
		goto bu
	}
	fT = 1024
	bf = c + 48
	fU = fS
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fV = int32(*(*int16)(unsafe.Add(a, uint32(bf-2))))
	if g != fT-fV {
		goto i
	}
	if g != 0 {
		goto bw
	}
bx:
	fZ = 0
by:
	if fZ != 0 {
		goto i
	}
	eT = 1
	eU = d
	goto f
d:
	do = bh
	bj = base.B2i32(ax+4 <= bi-bh<<1-2)
	dp = dl
	dq = bi
	f = dm
	dr = dn
	goto P
j:
	jY = int32(*(*int16)(unsafe.Add(a, uint32(dk<<1+c)+44)))
	bh = dk
	dl = f3
	dm = f5
	dn = f4
	bi = jY
	goto d
bu:
	f2 = 1
	dk = f2
	f3 = f2
	f4 = ab
	f5 = c + 44
	goto j
k:
	f1 = c + 44
	dj = base.I32_extend16_s(bg)
	if 0 < dj {
		dk = dj
		f3 = bg
		f4 = di
		f5 = f1
		goto j
	}
	bh = dj
	dl = bg
	dm = f1
	dn = di
	bi = 1024
	goto d
e:
	bg = r
	di = ab
	goto k
bs:
	if r < 2 {
		goto e
	}
	fv = 0
	fw = 1024
	al = fv
	bc = fv
	c7 = o
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = c + bc
	fx = int32(*(*int16)(unsafe.Add(a, uint32(aM+46))))
	if fw-fx == g {
		goto bA
	}
bB:
	fC = 2
	jH = int32(*(*int16)(unsafe.Add(a, uint32(aM+48))))
	if al+3 < r {
		fw = jH
		al = al + fC
		bc = bc + 4
		c7 = c7 + fC
		goto bz
	}
	goto e
bC:
	fD = 1
	fE = al + fD
	if fE < r-fD {
		goto bD
	}
	fP = ab
	fQ = r
bE:
	fR = fQ - 2
	*(*uint16)(unsafe.Add(a, uint32(ak))) = uint16(fR)
	bg = fR
	di = fP
	goto k
bA:
	if g != 0 {
		goto bF
	}
bG:
	fB = 0
bH:
	if fB == 0 {
		goto bC
	}
	goto bB
bF:
	c8 = k
	c9 = fx + ak
	fy = g
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(c9))))
	fz = jF - jG
	if fz != 0 {
		fB = fz
		goto bH
	}
	da = 1
	fA = fy - da
	if fA != 0 {
		c8 = c8 + da
		c9 = c9 + da
		fy = fA
		goto bI
	}
	goto bG
bD:
	if bc != 0 {
		goto bJ
	}
	db = 1024
bK:
	dc = int32(*(*int16)(unsafe.Add(a, uint32(aM+48))))
	jJ = int32(*(*int16)(unsafe.Add(a, uint32(ak+r<<1))))
	bd = dc - jJ
	if bd != 0 {
		goto bL
	}
	fG = ab
bM:
	fH = 3
	aN = db - dc
	fI = r ^ 2
	if (fI-al)&fH != 0 {
		goto bN
	}
	de = fE
bO:
	if 3 <= uint32(r-al-fH) {
		goto bP
	}
bQ:
	jU = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	fP = fG
	fQ = jU
	goto bE
bJ:
	jI = int32(*(*int16)(unsafe.Add(a, uint32(aM+44))))
	db = jI
	goto bK
bL:
	fF = dc + ak - bd
	base.MemoryCopy(m, db+ak-bd, fF, bd)
	fG = fF
	goto bM
bN:
	fJ = 0
	be = aM + 46
	fK = fJ
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jK = int32(*(*uint16)(unsafe.Add(a, uint32(be+4))))
	jL = aN + jK
	*(*uint16)(unsafe.Add(a, uint32(be))) = uint16(jL)
	dd = fK - 1
	if dd != fJ-(fI+c7)&3 {
		be = be + 2
		fK = dd
		goto bR
	}
	de = al - dd + 1
	goto bO
bP:
	ad = de<<1 + c
	fL = de ^ -1 + r
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fM = ad + 48
	jM = int32(*(*uint16)(unsafe.Add(a, uint32(fM))))
	jN = aN + jM
	*(*uint16)(unsafe.Add(a, uint32(ad+44))) = uint16(jN)
	fN = ad + 50
	jO = int32(*(*uint16)(unsafe.Add(a, uint32(fN))))
	jP = int32(*(*uint16)(unsafe.Add(a, uint32(ad+54))))
	jQ = aN + jP
	*(*uint16)(unsafe.Add(a, uint32(fN))) = uint16(jQ)
	jR = aN + jO
	*(*uint16)(unsafe.Add(a, uint32(ad+46))) = uint16(jR)
	jS = int32(*(*uint16)(unsafe.Add(a, uint32(ad+52))))
	jT = aN + jS
	*(*uint16)(unsafe.Add(a, uint32(fM))) = uint16(jT)
	fO = fL - 4
	if fO != 0 {
		ad = ad + 8
		fL = fO
		goto bS
	}
	goto bQ
bt:
	bh = r
	dl = r
	dm = c + 44
	dn = ab
	bi = 1024
	goto d
i:
	jX = int32(*(*int16)(unsafe.Add(a, uint32(bf))))
	f0 = fU + 2
	if uint32(f0) < uint32(r) {
		fT = jX
		bf = bf + 4
		fU = f0
		goto bv
	}
	goto e
bw:
	df = k
	dg = fV + ak
	fW = g
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(df))))
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(dg))))
	fX = jV - jW
	if fX != 0 {
		fZ = fX
		goto by
	}
	dh = 1
	fY = fW - dh
	if fY != 0 {
		df = df + dh
		dg = dg + dh
		fW = fY
		goto bT
	}
	goto bx
Q:
	if bj != 0 {
		W = c
		ct = do
		ih = bj
		ey = dp
		ii = dq
		iV = cH
		ai = f
		ar = g
		aG = d
		ez = h
		eA = ax
		cu = k
		as = q
		eB = a6
		eC = dr
		eD = a7
		eE = a8
		goto a1
	}
	f6 = d + 1024
	f7 = f6
	n = c + 1072
	s = f6 | 2
	f8 = 10
	t = ax + 6
	goto R
T:
	gb = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bk = 1024
	base.MemoryCopy(m, d+bk, f, bk)
	dv = 0
	base.MemoryFill(m, f, dv, bk)
	base.MemoryFill(m, d, dv, bk)
	gc = gb + 1
	gd = int32(*(*int16)(unsafe.Add(a, uint32(d)+1024)))
	if dv < gd {
		goto bU
	}
	gB = gb
	gC = ds
	gD = dt
	gE = du
	dD = gc
bV:
	Z = dD | gB&h
	bq = base.B2i32(h&dD == 0)
	dE = gC
	Y = gD
	u = gE
	goto U
bU:
	dw = 1024
	bl = s
	dx = gd
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = int32(*(*int16)(unsafe.Add(a, uint32(bl))))
	dy = aO + (d + 1024)
	am = dw - aO
	if am != 0 {
		goto bX
	}
	ae = f
bY:
	bn = int32(*(*int16)(unsafe.Add(a, uint32(bl)+2)))
	bo = aO - bn
	bp = int32(*(*int16)(unsafe.Add(a, uint32(ae))))
	if bp <= 0 {
		goto bZ
	}
	j6 = int32(*(*int16)(unsafe.Add(a, uint32(bp<<1+ae))))
	gv = j6
b0:
	dB = gv - am
	if am == 0 {
		goto l
	}
	if am == 0 {
		goto l
	}
	base.MemoryCopy(m, ae+dB, dy, am)
l:
	gw = bp<<1 + ae
	*(*uint16)(unsafe.Add(a, uint32(gw+2))) = uint16(dB)
	gx = dB - bo
	if bn == aO {
		goto m
	}
	if bo == 0 {
		goto m
	}
	base.MemoryCopy(m, ae+gx, d+1024+bn, bo)
m:
	gy = 4
	*(*uint16)(unsafe.Add(a, uint32(gw+gy))) = uint16(gx)
	j7 = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	dC = 2
	gz = j7 + dC
	*(*uint16)(unsafe.Add(a, uint32(ae))) = uint16(gz)
	if dC < dx {
		dw = bn
		bl = bl + gy
		dx = dx - dC
		goto bW
	}
	gA = *(*int32)(unsafe.Add(a, uint32(c)+28))
	gB = gA
	gC = gz
	gD = bo
	gE = bp
	dD = gA + 1
	goto bV
bX:
	ge = am & 3
	gf = 0
	if uint32(aO-dw) <= 4294967292 {
		goto b1
	}
	gl = dy
	gm = gf
b2:
	dA = gl
	gn = gm
	gp = ge
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(dA))))
	gq = j5 + gn*65587
	gr = 1
	gs = gp - gr
	if gs != 0 {
		dA = dA + gr
		gn = gq
		gp = gs
		goto b3
	}
	gt = gq
b4:
	if gt&gc != 0 {
		goto b5
	}
	gu = f
b6:
	ae = gu
	goto bY
b1:
	ay = dy
	gg = am & -4
	gh = gf
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(ay+3))))
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(ay+2))))
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(ay+1))))
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	bm = 65587
	dz = j1 + (j2+(j3+(j4+gh*bm)*bm)*bm)*bm
	gi = 4
	gj = ay + gi
	gk = gg - gi
	if gk != 0 {
		ay = gj
		gg = gk
		gh = dz
		goto b7
	}
	if ge == 0 {
		gt = dz
		goto b4
	}
	gl = gj
	gm = dz
	goto b2
b5:
	gu = d
	goto b6
bZ:
	gv = 1024
	goto b0
V:
	if bq != 0 {
		gV = bq
		aA = dE
		iJ = eV
		goto ae
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	gF = j9 << 10
	ka = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = ka
	an = gF
	cI = base.I64_extend_i32_s(gF)
	goto W
X:
	br = 0
	kc = m.G1
	if kc == 2 {
		goto b8
	}
	dF = aP
	eW = cI
	dG = br
	gG = br
	gH = br
b9:
	kl = m.G1
	if kl == 2 {
		goto ca
	}
	gI = br
cb:
	ks = m.G1
	if ks == 0 {
		goto cc
	}
	bs = dG
	dI = gG
	bt = gH
cd:
	ku = m.G1
	gJ = 0
	if base.B2i32(ku == gJ)|base.B2i32(gI == gJ) != 0 {
		goto ce
	}
	bu = bs
cf:
	kx = m.G1
	if kx == 0 {
		goto cg
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gL = 1
	kH = m.G1
	if kH == gL {
		v = c
		w = Z
		x = l
		y = aP
		z = an
		A = Y
		O = cI
		B = f
		C = g
		D = d
		E = h
		F = u
		G = k
		H = q
		I = n
		J = s
		K = e
		L = t
		N = gL
		goto a
	}
	at = iI
	goto Y
b8:
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf - 24
	kg = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(kg)))
	kh = *(*int32)(unsafe.Add(a, uint32(aQ)))
	sj = *(*int64)(unsafe.Add(a, uint32(aQ)+4))
	ki = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	kj = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	kk = *(*int32)(unsafe.Add(a, uint32(aQ)+20))
	dF = kh
	eW = sj
	dG = ki
	gG = kk
	gH = kj
	goto b9
ch:
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = 0
	kA = m.G2
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = kC + 4
	kD = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = dF
	*(*int64)(unsafe.Add(a, uint32(aR)+4)) = eW
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = bs
	*(*int32)(unsafe.Add(a, uint32(aR)+16)) = bt
	*(*int32)(unsafe.Add(a, uint32(aR)+20)) = dI
	kE = m.G2
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = kG + 24
	iI = 0
	goto n
ca:
	km = m.G2
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(km))) = ko - 4
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	gI = kr
	goto cb
cc:
	kt = m.G0
	dH = kt - 16
	m.G0 = dH
	bs = dG & 255
	dI = dH + 8
	bt = dH
	goto cd
ce:
	m.StepsLeft = b - 1
	kv = Fn12512(m, dF, eW, bs, dI)
	a = m.M
	b = m.StepsLeft
	kw = m.G1
	if kw == 1 {
		goto ch
	}
	bu = kv
	goto cf
cg:
	if bu != 0 {
		goto ci
	}
	sk = *(*int64)(unsafe.Add(a, uint32(bt)+8))
	iH = sk
cj:
	m.G0 = bt + 16
	iI = iH
	goto n
ci:
	if bu == 76 {
		goto ck
	}
	gK = bu
cl:
	*(*int32)(unsafe.Add(a, _consts[0])) = gK
	iH = -1
	goto cj
ck:
	gK = 70
	goto cl
Z:
	if at < 0 {
		R = Z
		S = aP
		T = an
		U = Y
		X = at
		V = e
		goto b
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bv = kJ
	goto aa
ab:
	gM = 0
	kL = m.G1
	if kL == 2 {
		goto cm
	}
	dJ = bv
	dK = f
	dL = 1024
	gN = gM
cn:
	kU = m.G1
	if kU == 2 {
		goto co
	}
	gO = gM
cp:
	k1 = m.G1
	if k1 == 0 {
		goto cq
	}
	dM = dK
	bx = dL
	by = gN
cr:
	k3 = m.G1
	gP = 0
	if base.B2i32(k3 == gP)|base.B2i32(gO == gP) != 0 {
		goto cs
	}
	bz = bx
ct:
	k6 = m.G1
	if k6 == 0 {
		goto cu
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	lh = m.G1
	if lh == 1 {
		v = c
		w = Z
		x = l
		y = bv
		z = an
		A = Y
		O = at
		B = f
		C = g
		D = d
		E = h
		F = u
		G = k
		H = q
		I = n
		J = s
		K = e
		L = t
		N = 2
		goto a
	}
	bB = gT
	goto ac
cm:
	kM = m.G2
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = kO - 16
	kP = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(kP)))
	kQ = *(*int32)(unsafe.Add(a, uint32(bw)))
	kR = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	kS = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	kT = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	dJ = kQ
	dK = kR
	dL = kS
	gN = kT
	goto cn
cv:
	k8 = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(k9))) = 0
	la = m.G2
	lb = m.G2
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(la))) = lc + 4
	ld = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = dJ
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = dM
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = by
	le = m.G2
	lf = m.G2
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(le))) = lg + 16
	gT = 0
	goto o
co:
	kV = m.G2
	kW = m.G2
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	*(*int32)(unsafe.Add(a, uint32(kV))) = kX - 4
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	gO = k0
	goto cp
cq:
	k2 = m.G0
	az = k2 - 16
	m.G0 = az
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = dL
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = dK
	dM = az + 8
	bx = az + 4
	by = az
	goto cr
cs:
	gQ = 1
	m.StepsLeft = b - 1
	k4 = Fn12515(m, dJ, dM, gQ, bx)
	a = m.M
	b = m.StepsLeft
	k5 = m.G1
	if k5 == gQ {
		goto cv
	}
	bz = k4
	goto ct
cu:
	if bz != 0 {
		goto cw
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(by)+4))
	gS = k7
cx:
	m.G0 = by + 16
	gT = gS
	goto o
cw:
	if bz == 76 {
		goto cy
	}
	gR = bz
cz:
	*(*int32)(unsafe.Add(a, _consts[0])) = gR
	gS = -1
	goto cx
cy:
	gR = 8
	goto cz
ad:
	gU = base.B2i32(bB < 0)
	if bB < 0 {
		R = Z
		S = gU
		T = an
		U = Y
		X = at
		V = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = Z
	base.MemoryCopy(m, f, d, int32(1024))
	hc = Z
	hd = gU
	he = an
	eY = at
	goto ap
af:
	gW = Z << 10
	lk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dN = gW
	ao = lk
	cJ = base.I64_extend_i32_s(gW)
	goto ag
ah:
	bC = 0
	lm = m.G1
	if lm == 2 {
		goto cA
	}
	dO = ao
	eX = cJ
	dP = bC
	gX = bC
	gY = bC
cB:
	lv = m.G1
	if lv == 2 {
		goto cC
	}
	gZ = bC
cD:
	lC = m.G1
	if lC == 0 {
		goto cE
	}
	bD = dP
	dR = gX
	bE = gY
cF:
	lE = m.G1
	g0 = 0
	if base.B2i32(lE == g0)|base.B2i32(gZ == g0) != 0 {
		goto cG
	}
	bF = bD
cH:
	lH = m.G1
	if lH == 0 {
		goto cI
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	lR = m.G1
	if lR == 1 {
		v = c
		w = dN
		x = l
		y = ao
		z = aA
		A = Y
		O = cJ
		B = f
		C = g
		D = d
		E = h
		F = u
		G = k
		H = q
		I = n
		J = s
		K = e
		L = t
		N = 3
		goto a
	}
	au = iL
	goto ai
cA:
	ln = m.G2
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = lp - 24
	lq = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(lq)))
	lr = *(*int32)(unsafe.Add(a, uint32(aS)))
	sl = *(*int64)(unsafe.Add(a, uint32(aS)+4))
	ls = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	lt = *(*int32)(unsafe.Add(a, uint32(aS)+16))
	lu = *(*int32)(unsafe.Add(a, uint32(aS)+20))
	dO = lr
	eX = sl
	dP = ls
	gX = lu
	gY = lt
	goto cB
cJ:
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lJ))) = 0
	lK = m.G2
	lL = m.G2
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	*(*int32)(unsafe.Add(a, uint32(lK))) = lM + 4
	lN = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = dO
	*(*int64)(unsafe.Add(a, uint32(aT)+4)) = eX
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = bD
	*(*int32)(unsafe.Add(a, uint32(aT)+16)) = bE
	*(*int32)(unsafe.Add(a, uint32(aT)+20)) = dR
	lO = m.G2
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = lQ + 24
	iL = 0
	goto p
cC:
	lw = m.G2
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = ly - 4
	lz = m.G2
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	gZ = lB
	goto cD
cE:
	lD = m.G0
	dQ = lD - 16
	m.G0 = dQ
	bD = dP & 255
	dR = dQ + 8
	bE = dQ
	goto cF
cG:
	m.StepsLeft = b - 1
	lF = Fn12512(m, dO, eX, bD, dR)
	a = m.M
	b = m.StepsLeft
	lG = m.G1
	if lG == 1 {
		goto cJ
	}
	bF = lF
	goto cH
cI:
	if bF != 0 {
		goto cK
	}
	sm = *(*int64)(unsafe.Add(a, uint32(bE)+8))
	iK = sm
cL:
	m.G0 = bE + 16
	iL = iK
	goto p
cK:
	if bF == 76 {
		goto cM
	}
	g1 = bF
cN:
	*(*int32)(unsafe.Add(a, _consts[0])) = g1
	iK = -1
	goto cL
cM:
	g1 = 70
	goto cN
aj:
	lT = base.B2i32(au < 0)
	if au < 0 {
		R = lT
		S = ao
		T = aA
		U = Y
		X = au
		V = e
		goto b
	}
	lU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bG = lU
	goto ak
al:
	g2 = 0
	lW = m.G1
	if lW == 2 {
		goto cO
	}
	dS = bG
	dT = d
	dU = 1024
	g3 = g2
cP:
	l9 = m.G1
	if l9 == 2 {
		goto cQ
	}
	g4 = g2
cR:
	mg = m.G1
	if mg == 0 {
		goto cS
	}
	dV = dT
	bI = dU
	bJ = g3
cT:
	mi = m.G1
	g5 = 0
	if base.B2i32(mi == g5)|base.B2i32(g4 == g5) != 0 {
		goto cU
	}
	bK = bI
cV:
	ml = m.G1
	if ml == 0 {
		goto cW
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	mw = m.G1
	if mw == 1 {
		v = c
		w = bG
		x = l
		y = ao
		z = aA
		A = Y
		O = au
		B = f
		C = g
		D = d
		E = h
		F = u
		G = k
		H = q
		I = n
		J = s
		K = e
		L = t
		N = 4
		goto a
	}
	bM = g9
	goto am
cO:
	lX = m.G2
	lY = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	*(*int32)(unsafe.Add(a, uint32(lX))) = lZ - 16
	l4 = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(l4)))
	l5 = *(*int32)(unsafe.Add(a, uint32(bH)))
	l6 = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	l7 = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	l8 = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	dS = l5
	dT = l6
	dU = l7
	g3 = l8
	goto cP
cX:
	mn = m.G2
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(mo))) = 0
	mp = m.G2
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mp))) = mr + 4
	ms = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(ms)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = dS
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = dV
	*(*int32)(unsafe.Add(a, uint32(bL)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(bL)+12)) = bJ
	mt = m.G2
	mu = m.G2
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	*(*int32)(unsafe.Add(a, uint32(mt))) = mv + 16
	g9 = 0
	goto q
cQ:
	ma = m.G2
	mb = m.G2
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	*(*int32)(unsafe.Add(a, uint32(ma))) = mc - 4
	md = m.G2
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	g4 = mf
	goto cR
cS:
	mh = m.G0
	aB = mh - 16
	m.G0 = aB
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = dU
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = dT
	dV = aB + 8
	bI = aB + 4
	bJ = aB
	goto cT
cU:
	g6 = 1
	m.StepsLeft = b - 1
	mj = Fn12515(m, dS, dV, g6, bI)
	a = m.M
	b = m.StepsLeft
	mk = m.G1
	if mk == g6 {
		goto cX
	}
	bK = mj
	goto cV
cW:
	if bK != 0 {
		goto cY
	}
	mm = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	g8 = mm
cZ:
	m.G0 = bJ + 16
	g9 = g8
	goto q
cY:
	if bK == 76 {
		goto c0
	}
	g7 = bK
c1:
	*(*int32)(unsafe.Add(a, _consts[0])) = g7
	g8 = -1
	goto cZ
c0:
	g7 = 8
	goto c1
an:
	ha = base.B2i32(bM < 0)
	if bM < 0 {
		R = ha
		S = ao
		T = aA
		U = Y
		X = au
		V = e
		goto b
	}
	hb = ha
	goto ao
aq:
	dW = *(*int32)(unsafe.Add(a, uint32(c)+24))
	mz = base.I32_div_s(dW, int32(8))
	hf = base.I32_div_s(dW, int32(32768))
	mA = *(*int32)(unsafe.Add(a, uint32(c)+1068))
	af = dW
	bN = base.B2i32(hf == mA)
	P = hf
	ap = mz
	goto ar
as:
	if bN != 0 {
		hv = bN
		iO = eY
		goto aC
	}
	mC = *(*int32)(unsafe.Add(a, uint32(c)))
	aU = mC
	cK = base.I64_extend_i32_s(P << 12)
	goto at
au:
	bO = 0
	mE = m.G1
	if mE == 2 {
		goto c2
	}
	dX = aU
	eZ = cK
	dY = bO
	hg = bO
	hh = bO
c3:
	mN = m.G1
	if mN == 2 {
		goto c4
	}
	hi = bO
c5:
	mU = m.G1
	if mU == 0 {
		goto c6
	}
	bP = dY
	d0 = hg
	bQ = hh
c7:
	mW = m.G1
	hj = 0
	if base.B2i32(mW == hj)|base.B2i32(hi == hj) != 0 {
		goto c8
	}
	bR = bP
c9:
	mZ = m.G1
	if mZ == 0 {
		goto da
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m9 = m.G1
	if m9 == 1 {
		v = c
		w = af
		x = l
		y = aU
		z = P
		A = ap
		O = cK
		B = f
		C = g
		D = d
		E = h
		F = u
		G = k
		H = q
		I = n
		J = s
		K = e
		L = t
		N = 5
		goto a
	}
	aK = iN
	goto av
c2:
	mF = m.G2
	mG = m.G2
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	*(*int32)(unsafe.Add(a, uint32(mF))) = mH - 24
	mI = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(mI)))
	mJ = *(*int32)(unsafe.Add(a, uint32(aV)))
	sn = *(*int64)(unsafe.Add(a, uint32(aV)+4))
	mK = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	mL = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	mM = *(*int32)(unsafe.Add(a, uint32(aV)+20))
	dX = mJ
	eZ = sn
	dY = mK
	hg = mM
	hh = mL
	goto c3
db:
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(m1))) = 0
	m2 = m.G2
	m3 = m.G2
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	*(*int32)(unsafe.Add(a, uint32(m2))) = m4 + 4
	m5 = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(m5)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = dX
	*(*int64)(unsafe.Add(a, uint32(aW)+4)) = eZ
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = bP
	*(*int32)(unsafe.Add(a, uint32(aW)+16)) = bQ
	*(*int32)(unsafe.Add(a, uint32(aW)+20)) = d0
	m6 = m.G2
	m7 = m.G2
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	*(*int32)(unsafe.Add(a, uint32(m6))) = m8 + 24
	iN = 0
	goto r
c4:
	mO = m.G2
	mP = m.G2
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	*(*int32)(unsafe.Add(a, uint32(mO))) = mQ - 4
	mR = m.G2
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	hi = mT
	goto c5
c6:
	mV = m.G0
	dZ = mV - 16
	m.G0 = dZ
	bP = dY & 255
	d0 = dZ + 8
	bQ = dZ
	goto c7
c8:
	m.StepsLeft = b - 1
	mX = Fn12512(m, dX, eZ, bP, d0)
	a = m.M
	b = m.StepsLeft
	mY = m.G1
	if mY == 1 {
		goto db
	}
	bR = mX
	goto c9
da:
	if bR != 0 {
		goto dc
	}
	so = *(*int64)(unsafe.Add(a, uint32(bQ)+8))
	iM = so
dd:
	m.G0 = bQ + 16
	iN = iM
	goto r
dc:
	if bR == 76 {
		goto de
	}
	hk = bR
df:
	*(*int32)(unsafe.Add(a, _consts[0])) = hk
	iM = -1
	goto dd
de:
	hk = 70
	goto df
aw:
	if aK < 0 {
		R = af
		S = aU
		T = P
		U = ap
		X = aK
		V = e
		goto b
	}
	nb = *(*int32)(unsafe.Add(a, uint32(c)))
	bS = nb
	goto ax
ay:
	hl = 0
	nd = m.G1
	if nd == 2 {
		goto dg
	}
	d1 = bS
	d2 = n
	d3 = 4096
	hm = hl
dh:
	nm = m.G1
	if nm == 2 {
		goto di
	}
	hn = hl
dj:
	nt = m.G1
	if nt == 0 {
		goto dk
	}
	d4 = d2
	bU = d3
	bV = hm
dl:
	nv = m.G1
	ho = 0
	if base.B2i32(nv == ho)|base.B2i32(hn == ho) != 0 {
		goto dm
	}
	bW = bU
dn:
	ny = m.G1
	if ny == 0 {
		goto do
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	nJ = m.G1
	if nJ == 1 {
		v = c
		w = af
		x = l
		y = bS
		z = P
		A = ap
		O = aK
		B = f
		C = g
		D = d
		E = h
		F = u
		G = k
		H = q
		I = n
		J = s
		K = e
		L = t
		N = 6
		goto a
	}
	bY = hs
	goto az
dg:
	ne = m.G2
	nf = m.G2
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	*(*int32)(unsafe.Add(a, uint32(ne))) = ng - 16
	nh = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(nh)))
	ni = *(*int32)(unsafe.Add(a, uint32(bT)))
	nj = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	nk = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	nl = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	d1 = ni
	d2 = nj
	d3 = nk
	hm = nl
	goto dh
dp:
	nA = m.G2
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	*(*int32)(unsafe.Add(a, uint32(nB))) = 0
	nC = m.G2
	nD = m.G2
	nE = *(*int32)(unsafe.Add(a, uint32(nD)))
	*(*int32)(unsafe.Add(a, uint32(nC))) = nE + 4
	nF = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(nF)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = d1
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = d4
	*(*int32)(unsafe.Add(a, uint32(bX)+8)) = bU
	*(*int32)(unsafe.Add(a, uint32(bX)+12)) = bV
	nG = m.G2
	nH = m.G2
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	*(*int32)(unsafe.Add(a, uint32(nG))) = nI + 16
	hs = 0
	goto s
di:
	nn = m.G2
	no = m.G2
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(nn))) = np - 4
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	hn = ns
	goto dj
dk:
	nu = m.G0
	aC = nu - 16
	m.G0 = aC
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = d3
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = d2
	d4 = aC + 8
	bU = aC + 4
	bV = aC
	goto dl
dm:
	hp = 1
	m.StepsLeft = b - 1
	nw = Fn12509(m, d1, d4, hp, bU)
	a = m.M
	b = m.StepsLeft
	nx = m.G1
	if nx == hp {
		goto dp
	}
	bW = nw
	goto dn
do:
	if bW != 0 {
		goto dq
	}
	nz = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	hr = nz
dr:
	m.G0 = bV + 16
	hs = hr
	goto s
dq:
	if bW == 76 {
		goto ds
	}
	hq = bW
dt:
	*(*int32)(unsafe.Add(a, _consts[0])) = hq
	hr = -1
	goto dr
ds:
	hq = 8
	goto dt
aA:
	ht = base.B2i32(bY < 0)
	if bY < 0 {
		R = af
		S = ht
		T = P
		U = ap
		X = aK
		V = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1068)) = P
	hu = ht
	goto aB
aD:
	nM = base.I32_rem_s(ap, int32(4096))
	d5 = n + nM
	nN = int32(*(*uint8)(unsafe.Add(a, uint32(d5))))
	nO = int32(int64(nN) | int64(int32(1)<<(uint(af&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(d5))) = uint8(nO)
	iP = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if iP <= base.I64_extend_i32_s(af) {
		goto du
	}
dv:
	hw = P << 12
	nP = *(*int32)(unsafe.Add(a, uint32(c)))
	bZ = nP
	aq = hw
	Q = d5
	cL = base.I64_extend_i32_s(hw)
	goto aE
du:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = iP + 32768
	goto dv
aF:
	b0 = 0
	nR = m.G1
	if nR == 2 {
		goto dw
	}
	d6 = bZ
	e0 = cL
	d7 = b0
	hx = b0
	hy = b0
dx:
	n0 = m.G1
	if n0 == 2 {
		goto dy
	}
	hz = b0
dz:
	n7 = m.G1
	if n7 == 0 {
		goto dA
	}
	b1 = d7
	d9 = hx
	b2 = hy
dB:
	n9 = m.G1
	hA = 0
	if base.B2i32(n9 == hA)|base.B2i32(hz == hA) != 0 {
		goto dC
	}
	b3 = b1
dD:
	oc = m.G1
	if oc == 0 {
		goto dE
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	om = m.G1
	if om == 1 {
		v = c
		w = bZ
		x = l
		y = aq
		z = P
		A = Q
		O = cL
		B = f
		C = g
		D = d
		E = h
		F = u
		G = k
		H = q
		I = n
		J = s
		K = e
		L = t
		N = 7
		goto a
	}
	aj = iR
	goto aG
dw:
	nS = m.G2
	nT = m.G2
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	*(*int32)(unsafe.Add(a, uint32(nS))) = nU - 24
	nV = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(nV)))
	nW = *(*int32)(unsafe.Add(a, uint32(aX)))
	sp = *(*int64)(unsafe.Add(a, uint32(aX)+4))
	nX = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	nY = *(*int32)(unsafe.Add(a, uint32(aX)+16))
	nZ = *(*int32)(unsafe.Add(a, uint32(aX)+20))
	d6 = nW
	e0 = sp
	d7 = nX
	hx = nZ
	hy = nY
	goto dx
dF:
	od = m.G2
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	*(*int32)(unsafe.Add(a, uint32(oe))) = 0
	of = m.G2
	og = m.G2
	oh = *(*int32)(unsafe.Add(a, uint32(og)))
	*(*int32)(unsafe.Add(a, uint32(of))) = oh + 4
	oi = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(oi)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = d6
	*(*int64)(unsafe.Add(a, uint32(aY)+4)) = e0
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = b1
	*(*int32)(unsafe.Add(a, uint32(aY)+16)) = b2
	*(*int32)(unsafe.Add(a, uint32(aY)+20)) = d9
	oj = m.G2
	ok = m.G2
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	*(*int32)(unsafe.Add(a, uint32(oj))) = ol + 24
	iR = 0
	goto t
dy:
	n1 = m.G2
	n2 = m.G2
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	*(*int32)(unsafe.Add(a, uint32(n1))) = n3 - 4
	n4 = m.G2
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	hz = n6
	goto dz
dA:
	n8 = m.G0
	d8 = n8 - 16
	m.G0 = d8
	b1 = d7 & 255
	d9 = d8 + 8
	b2 = d8
	goto dB
dC:
	m.StepsLeft = b - 1
	oa = Fn12512(m, d6, e0, b1, d9)
	a = m.M
	b = m.StepsLeft
	ob = m.G1
	if ob == 1 {
		goto dF
	}
	b3 = oa
	goto dD
dE:
	if b3 != 0 {
		goto dG
	}
	sq = *(*int64)(unsafe.Add(a, uint32(b2)+8))
	iQ = sq
dH:
	m.G0 = b2 + 16
	iR = iQ
	goto t
dG:
	if b3 == 76 {
		goto dI
	}
	hB = b3
dJ:
	*(*int32)(unsafe.Add(a, _consts[0])) = hB
	iQ = -1
	goto dH
dI:
	hB = 70
	goto dJ
aH:
	oo = base.B2i32(aj < 0)
	if aj < 0 {
		R = oo
		S = aq
		T = P
		U = Q
		X = aj
		V = e
		goto b
	}
	op = *(*int32)(unsafe.Add(a, uint32(c)))
	b4 = op
	goto aI
aJ:
	hC = 0
	or = m.G1
	if or == 2 {
		goto dK
	}
	ea = b4
	eb = n
	ec = 4096
	hD = hC
dL:
	oA = m.G1
	if oA == 2 {
		goto dM
	}
	hE = hC
dN:
	oH = m.G1
	if oH == 0 {
		goto dO
	}
	ed = eb
	b6 = ec
	b7 = hD
dP:
	oJ = m.G1
	hF = 0
	if base.B2i32(oJ == hF)|base.B2i32(hE == hF) != 0 {
		goto dQ
	}
	b8 = b6
dR:
	oM = m.G1
	if oM == 0 {
		goto dS
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	oX = m.G1
	if oX == 1 {
		v = c
		w = b4
		x = l
		y = aq
		z = P
		A = Q
		O = aj
		B = f
		C = g
		D = d
		E = h
		F = u
		G = k
		H = q
		I = n
		J = s
		K = e
		L = t
		N = 8
		goto a
	}
	ca = hJ
	goto aK
dK:
	os = m.G2
	ot = m.G2
	ou = *(*int32)(unsafe.Add(a, uint32(ot)))
	*(*int32)(unsafe.Add(a, uint32(os))) = ou - 16
	ov = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(ov)))
	ow = *(*int32)(unsafe.Add(a, uint32(b5)))
	ox = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	oy = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	oz = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	ea = ow
	eb = ox
	ec = oy
	hD = oz
	goto dL
dT:
	oO = m.G2
	oP = *(*int32)(unsafe.Add(a, uint32(oO)))
	*(*int32)(unsafe.Add(a, uint32(oP))) = 0
	oQ = m.G2
	oR = m.G2
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	*(*int32)(unsafe.Add(a, uint32(oQ))) = oS + 4
	oT = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(oT)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = ea
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = ed
	*(*int32)(unsafe.Add(a, uint32(b9)+8)) = b6
	*(*int32)(unsafe.Add(a, uint32(b9)+12)) = b7
	oU = m.G2
	oV = m.G2
	oW = *(*int32)(unsafe.Add(a, uint32(oV)))
	*(*int32)(unsafe.Add(a, uint32(oU))) = oW + 16
	hJ = 0
	goto u
dM:
	oB = m.G2
	oC = m.G2
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	*(*int32)(unsafe.Add(a, uint32(oB))) = oD - 4
	oE = m.G2
	oF = *(*int32)(unsafe.Add(a, uint32(oE)))
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	hE = oG
	goto dN
dO:
	oI = m.G0
	aD = oI - 16
	m.G0 = aD
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = ec
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = eb
	ed = aD + 8
	b6 = aD + 4
	b7 = aD
	goto dP
dQ:
	hG = 1
	m.StepsLeft = b - 1
	oK = Fn12515(m, ea, ed, hG, b6)
	a = m.M
	b = m.StepsLeft
	oL = m.G1
	if oL == hG {
		goto dT
	}
	b8 = oK
	goto dR
dS:
	if b8 != 0 {
		goto dU
	}
	oN = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	hI = oN
dV:
	m.G0 = b7 + 16
	hJ = hI
	goto u
dU:
	if b8 == 76 {
		goto dW
	}
	hH = b8
dX:
	*(*int32)(unsafe.Add(a, _consts[0])) = hH
	hI = -1
	goto dV
dW:
	hH = 8
	goto dX
aL:
	oZ = base.B2i32(ca < 0)
	if ca < 0 {
		R = oZ
		S = aq
		T = P
		U = Q
		X = aj
		V = e
		goto b
	}
	cb = int32(*(*int16)(unsafe.Add(a, uint32(f))))
	if cb <= 0 {
		goto dY
	}
	o0 = int32(*(*int16)(unsafe.Add(a, uint32(f+cb<<1))))
	ee = o0
dZ:
	if t <= ee-cb<<1 {
		ex = cb
		ib = aq
		ic = ee
		id = Q
		iU = aj
		ie = e
		goto aY
	}
	hK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ef = 1
	eg = hK + ef
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = hK | eg
	o1 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if eg&h != 0 {
		goto d0
	}
	hL = ef
d1:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = o1<<(uint(ef)%32) + hL
	o2 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	hM = o2 << 10
	o3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cc = o3
	ag = hM
	ah = eg
	cM = base.I64_extend_i32_s(hM)
	goto aM
dY:
	ee = 1024
	goto dZ
d0:
	hL = 2
	goto d1
aN:
	cd = 0
	o5 = m.G1
	if o5 == 2 {
		goto d2
	}
	eh = cc
	e1 = cM
	ei = cd
	hN = cd
	hO = cd
d3:
	pe = m.G1
	if pe == 2 {
		goto d4
	}
	hP = cd
d5:
	pl = m.G1
	if pl == 0 {
		goto d6
	}
	ce = ei
	ek = hN
	cf = hO
d7:
	pn = m.G1
	hQ = 0
	if base.B2i32(pn == hQ)|base.B2i32(hP == hQ) != 0 {
		goto d8
	}
	cg = ce
d9:
	pq = m.G1
	if pq == 0 {
		goto ea
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	pA = m.G1
	if pA == 1 {
		v = c
		w = cc
		x = l
		y = ag
		z = ah
		A = Q
		O = cM
		B = f
		C = g
		D = d
		E = h
		F = u
		G = k
		H = q
		I = n
		J = s
		K = e
		L = t
		N = 9
		goto a
	}
	aa = iT
	goto aO
d2:
	o6 = m.G2
	o7 = m.G2
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)))
	*(*int32)(unsafe.Add(a, uint32(o6))) = o8 - 24
	o9 = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(o9)))
	pa = *(*int32)(unsafe.Add(a, uint32(aZ)))
	sr = *(*int64)(unsafe.Add(a, uint32(aZ)+4))
	pb = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	pc = *(*int32)(unsafe.Add(a, uint32(aZ)+16))
	pd = *(*int32)(unsafe.Add(a, uint32(aZ)+20))
	eh = pa
	e1 = sr
	ei = pb
	hN = pd
	hO = pc
	goto d3
eb:
	pr = m.G2
	ps = *(*int32)(unsafe.Add(a, uint32(pr)))
	*(*int32)(unsafe.Add(a, uint32(ps))) = 0
	pt = m.G2
	pu = m.G2
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	*(*int32)(unsafe.Add(a, uint32(pt))) = pv + 4
	pw = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(pw)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = eh
	*(*int64)(unsafe.Add(a, uint32(a0)+4)) = e1
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = ce
	*(*int32)(unsafe.Add(a, uint32(a0)+16)) = cf
	*(*int32)(unsafe.Add(a, uint32(a0)+20)) = ek
	px = m.G2
	py = m.G2
	pz = *(*int32)(unsafe.Add(a, uint32(py)))
	*(*int32)(unsafe.Add(a, uint32(px))) = pz + 24
	iT = 0
	goto v
d4:
	pf = m.G2
	pg = m.G2
	ph = *(*int32)(unsafe.Add(a, uint32(pg)))
	*(*int32)(unsafe.Add(a, uint32(pf))) = ph - 4
	pi = m.G2
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	pk = *(*int32)(unsafe.Add(a, uint32(pj)))
	hP = pk
	goto d5
d6:
	pm = m.G0
	ej = pm - 16
	m.G0 = ej
	ce = ei & 255
	ek = ej + 8
	cf = ej
	goto d7
d8:
	m.StepsLeft = b - 1
	po = Fn12512(m, eh, e1, ce, ek)
	a = m.M
	b = m.StepsLeft
	pp = m.G1
	if pp == 1 {
		goto eb
	}
	cg = po
	goto d9
ea:
	if cg != 0 {
		goto ec
	}
	ss = *(*int64)(unsafe.Add(a, uint32(cf)+8))
	iS = ss
ed:
	m.G0 = cf + 16
	iT = iS
	goto v
ec:
	if cg == 76 {
		goto ee
	}
	hR = cg
ef:
	*(*int32)(unsafe.Add(a, _consts[0])) = hR
	iS = -1
	goto ed
ee:
	hR = 70
	goto ef
aP:
	pC = base.B2i32(aa < 0)
	if aa < 0 {
		R = pC
		S = ag
		T = ah
		U = Q
		X = aa
		V = e
		goto b
	}
	pD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ch = pD
	goto aQ
aR:
	hS = 0
	pF = m.G1
	if pF == 2 {
		goto eg
	}
	el = ch
	em = f
	en = 1024
	hT = hS
eh:
	pO = m.G1
	if pO == 2 {
		goto ei
	}
	hU = hS
ej:
	pV = m.G1
	if pV == 0 {
		goto ek
	}
	eo = em
	cj = en
	ck = hT
el:
	pX = m.G1
	hV = 0
	if base.B2i32(pX == hV)|base.B2i32(hU == hV) != 0 {
		goto em
	}
	cl = cj
en:
	p0 = m.G1
	if p0 == 0 {
		goto eo
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	qb = m.G1
	if qb == 1 {
		v = c
		w = ch
		x = l
		y = ag
		z = ah
		A = Q
		O = aa
		B = f
		C = g
		D = d
		E = h
		F = u
		G = k
		H = q
		I = n
		J = s
		K = e
		L = t
		N = 10
		goto a
	}
	cn = hZ
	goto aS
eg:
	pG = m.G2
	pH = m.G2
	pI = *(*int32)(unsafe.Add(a, uint32(pH)))
	*(*int32)(unsafe.Add(a, uint32(pG))) = pI - 16
	pJ = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(pJ)))
	pK = *(*int32)(unsafe.Add(a, uint32(ci)))
	pL = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	pM = *(*int32)(unsafe.Add(a, uint32(ci)+8))
	pN = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	el = pK
	em = pL
	en = pM
	hT = pN
	goto eh
ep:
	p2 = m.G2
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)))
	*(*int32)(unsafe.Add(a, uint32(p3))) = 0
	p4 = m.G2
	p5 = m.G2
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)))
	*(*int32)(unsafe.Add(a, uint32(p4))) = p6 + 4
	p7 = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(p7)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = el
	*(*int32)(unsafe.Add(a, uint32(cm)+4)) = eo
	*(*int32)(unsafe.Add(a, uint32(cm)+8)) = cj
	*(*int32)(unsafe.Add(a, uint32(cm)+12)) = ck
	p8 = m.G2
	p9 = m.G2
	qa = *(*int32)(unsafe.Add(a, uint32(p9)))
	*(*int32)(unsafe.Add(a, uint32(p8))) = qa + 16
	hZ = 0
	goto w
ei:
	pP = m.G2
	pQ = m.G2
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)))
	*(*int32)(unsafe.Add(a, uint32(pP))) = pR - 4
	pS = m.G2
	pT = *(*int32)(unsafe.Add(a, uint32(pS)))
	pU = *(*int32)(unsafe.Add(a, uint32(pT)))
	hU = pU
	goto ej
ek:
	pW = m.G0
	aE = pW - 16
	m.G0 = aE
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = en
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = em
	eo = aE + 8
	cj = aE + 4
	ck = aE
	goto el
em:
	hW = 1
	m.StepsLeft = b - 1
	pY = Fn12515(m, el, eo, hW, cj)
	a = m.M
	b = m.StepsLeft
	pZ = m.G1
	if pZ == hW {
		goto ep
	}
	cl = pY
	goto en
eo:
	if cl != 0 {
		goto eq
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	hY = p1
er:
	m.G0 = ck + 16
	hZ = hY
	goto w
eq:
	if cl == 76 {
		goto es
	}
	hX = cl
et:
	*(*int32)(unsafe.Add(a, _consts[0])) = hX
	hY = -1
	goto er
es:
	hX = 8
	goto et
aT:
	ep = base.B2i32(cn < 0)
	if cn < 0 {
		R = ep
		S = ag
		T = ah
		U = Q
		X = aa
		V = e
		goto b
	}
	eq = e - 1
	if eq != 0 {
		f9 = ep
		ga = ag
		ds = ah
		dt = Q
		eV = aa
		du = u
		e = eq
		goto S
	}
	er = ep
	es = eq
	goto aU
aV:
	h0 = 2
	h1 = 0
	qe = m.G1
	if qe == h0 {
		goto eu
	}
	et = h0
	eu = 25399802
	ev = 44
	h2 = h1
ev:
	qn = m.G1
	if qn == 2 {
		goto ew
	}
	h3 = h1
ex:
	qu = m.G1
	if qu == 0 {
		goto ey
	}
	ew = eu
	cp = ev
	cq = h2
ez:
	qw = m.G1
	h4 = 0
	if base.B2i32(qw == h4)|base.B2i32(h3 == h4) != 0 {
		goto eA
	}
	cr = cp
eB:
	qz = m.G1
	if qz == 0 {
		goto eC
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	qK = m.G1
	if qK == 1 {
		v = c
		w = er
		x = l
		y = ag
		z = ah
		A = Q
		O = aa
		B = f
		C = g
		D = d
		E = h
		F = u
		G = k
		H = q
		I = n
		J = s
		K = es
		L = t
		N = 11
		goto a
	}
	h9 = h8
	goto aW
eu:
	qf = m.G2
	qg = m.G2
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	*(*int32)(unsafe.Add(a, uint32(qf))) = qh - 16
	qi = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(qi)))
	qj = *(*int32)(unsafe.Add(a, uint32(co)))
	qk = *(*int32)(unsafe.Add(a, uint32(co)+4))
	ql = *(*int32)(unsafe.Add(a, uint32(co)+8))
	qm = *(*int32)(unsafe.Add(a, uint32(co)+12))
	et = qj
	eu = qk
	ev = ql
	h2 = qm
	goto ev
eD:
	qB = m.G2
	qC = *(*int32)(unsafe.Add(a, uint32(qB)))
	*(*int32)(unsafe.Add(a, uint32(qC))) = 0
	qD = m.G2
	qE = m.G2
	qF = *(*int32)(unsafe.Add(a, uint32(qE)))
	*(*int32)(unsafe.Add(a, uint32(qD))) = qF + 4
	qG = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(qG)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = et
	*(*int32)(unsafe.Add(a, uint32(cs)+4)) = ew
	*(*int32)(unsafe.Add(a, uint32(cs)+8)) = cp
	*(*int32)(unsafe.Add(a, uint32(cs)+12)) = cq
	qH = m.G2
	qI = m.G2
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)))
	*(*int32)(unsafe.Add(a, uint32(qH))) = qJ + 16
	h8 = 0
	goto x
ew:
	qo = m.G2
	qp = m.G2
	qq = *(*int32)(unsafe.Add(a, uint32(qp)))
	*(*int32)(unsafe.Add(a, uint32(qo))) = qq - 4
	qr = m.G2
	qs = *(*int32)(unsafe.Add(a, uint32(qr)))
	qt = *(*int32)(unsafe.Add(a, uint32(qs)))
	h3 = qt
	goto ex
ey:
	qv = m.G0
	aF = qv - 16
	m.G0 = aF
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = ev
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = eu
	ew = aF + 8
	cp = aF + 4
	cq = aF
	goto ez
eA:
	h5 = 1
	m.StepsLeft = b - 1
	qx = Fn12515(m, et, ew, h5, cp)
	a = m.M
	b = m.StepsLeft
	qy = m.G1
	if qy == h5 {
		goto eD
	}
	cr = qx
	goto eB
eC:
	if cr != 0 {
		goto eE
	}
	qA = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	h7 = qA
eF:
	m.G0 = cq + 16
	h8 = h7
	goto x
eE:
	if cr == 76 {
		goto eG
	}
	h6 = cr
eH:
	*(*int32)(unsafe.Add(a, _consts[0])) = h6
	h7 = -1
	goto eF
eG:
	h6 = 8
	goto eH
aX:
	qM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ia = qM | 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ia
	aI = ia
	aJ = d
	goto c
aZ:
	ig = ic
	goto a0
a2:
	ij = *(*int32)(unsafe.Add(a, uint32(l)))
	if base.I32_extend16_s(ey) <= 0 {
		goto eI
	}
	qP = int32(*(*int16)(unsafe.Add(a, uint32(ai+ct<<1))))
	ik = qP
eJ:
	cv = ik - ar
	if ar == 0 {
		goto y
	}
	if ar == 0 {
		goto y
	}
	base.MemoryCopy(m, cv+ai, cu, ar)
y:
	eF = ai + ct<<1
	*(*uint16)(unsafe.Add(a, uint32(eF+2))) = uint16(cv)
	il = cv - as
	if as == 0 {
		goto z
	}
	if as == 0 {
		goto z
	}
	base.MemoryCopy(m, il+ai, ij, as)
z:
	*(*uint16)(unsafe.Add(a, uint32(eF+4))) = uint16(il)
	qQ = int32(*(*uint16)(unsafe.Add(a, uint32(W)+44)))
	qR = qQ + 2
	*(*uint16)(unsafe.Add(a, uint32(W)+44)) = uint16(qR)
	qS = *(*int32)(unsafe.Add(a, uint32(W)+4))
	qT = *(*int32)(unsafe.Add(a, uint32(W)+40))
	a1 = 0
	cw = qS
	eG = ij
	eH = cv
	eI = eF
	cN = base.I64_extend_i32_s(qT << 10)
	goto a3
eI:
	ik = 1024
	goto eJ
a4:
	cx = 0
	qV = m.G1
	if qV == 2 {
		goto eK
	}
	eJ = cw
	e2 = cN
	eK = cx
	im = cx
	in = cx
eL:
	q4 = m.G1
	if q4 == 2 {
		goto eM
	}
	io = cx
eN:
	rb = m.G1
	if rb == 0 {
		goto eO
	}
	cy = eK
	eM = im
	cz = in
eP:
	rd = m.G1
	ip = 0
	if base.B2i32(rd == ip)|base.B2i32(io == ip) != 0 {
		goto eQ
	}
	cA = cy
eR:
	rg = m.G1
	if rg == 0 {
		goto eS
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	rq = m.G1
	if rq == 1 {
		v = W
		w = a1
		x = cw
		y = eG
		z = eH
		A = eI
		O = cN
		B = ai
		C = ar
		D = aG
		E = ez
		F = eA
		G = cu
		H = as
		I = eB
		J = eC
		K = eD
		L = eE
		N = 12
		goto a
	}
	e3 = iX
	goto a5
eK:
	qW = m.G2
	qX = m.G2
	qY = *(*int32)(unsafe.Add(a, uint32(qX)))
	*(*int32)(unsafe.Add(a, uint32(qW))) = qY - 24
	qZ = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(qZ)))
	q0 = *(*int32)(unsafe.Add(a, uint32(a2)))
	st = *(*int64)(unsafe.Add(a, uint32(a2)+4))
	q1 = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	q2 = *(*int32)(unsafe.Add(a, uint32(a2)+16))
	q3 = *(*int32)(unsafe.Add(a, uint32(a2)+20))
	eJ = q0
	e2 = st
	eK = q1
	im = q3
	in = q2
	goto eL
eT:
	rh = m.G2
	ri = *(*int32)(unsafe.Add(a, uint32(rh)))
	*(*int32)(unsafe.Add(a, uint32(ri))) = 0
	rj = m.G2
	rk = m.G2
	rl = *(*int32)(unsafe.Add(a, uint32(rk)))
	*(*int32)(unsafe.Add(a, uint32(rj))) = rl + 4
	rm = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(rm)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = eJ
	*(*int64)(unsafe.Add(a, uint32(a3)+4)) = e2
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = cy
	*(*int32)(unsafe.Add(a, uint32(a3)+16)) = cz
	*(*int32)(unsafe.Add(a, uint32(a3)+20)) = eM
	rn = m.G2
	ro = m.G2
	rp = *(*int32)(unsafe.Add(a, uint32(ro)))
	*(*int32)(unsafe.Add(a, uint32(rn))) = rp + 24
	iX = 0
	goto A
eM:
	q5 = m.G2
	q6 = m.G2
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)))
	*(*int32)(unsafe.Add(a, uint32(q5))) = q7 - 4
	q8 = m.G2
	q9 = *(*int32)(unsafe.Add(a, uint32(q8)))
	ra = *(*int32)(unsafe.Add(a, uint32(q9)))
	io = ra
	goto eN
eO:
	rc = m.G0
	eL = rc - 16
	m.G0 = eL
	cy = eK & 255
	eM = eL + 8
	cz = eL
	goto eP
eQ:
	m.StepsLeft = b - 1
	re = Fn12512(m, eJ, e2, cy, eM)
	a = m.M
	b = m.StepsLeft
	rf = m.G1
	if rf == 1 {
		goto eT
	}
	cA = re
	goto eR
eS:
	if cA != 0 {
		goto eU
	}
	su = *(*int64)(unsafe.Add(a, uint32(cz)+8))
	iW = su
eV:
	m.G0 = cz + 16
	iX = iW
	goto A
eU:
	if cA == 76 {
		goto eW
	}
	iq = cA
eX:
	*(*int32)(unsafe.Add(a, _consts[0])) = iq
	iW = -1
	goto eV
eW:
	iq = 70
	goto eX
a6:
	eN = cw
	goto a7
a8:
	if eN != 0 {
		goto bc
	}
	rt = *(*int32)(unsafe.Add(a, uint32(W)+4))
	cB = rt
	goto a9
ba:
	ir = 0
	rv = m.G1
	if rv == 2 {
		goto eY
	}
	eO = cB
	eP = ai
	eQ = 1024
	is = ir
eZ:
	rE = m.G1
	if rE == 2 {
		goto e0
	}
	it = ir
e1:
	rL = m.G1
	if rL == 0 {
		goto e2
	}
	eR = eP
	cD = eQ
	cE = is
e3:
	rN = m.G1
	iu = 0
	if base.B2i32(rN == iu)|base.B2i32(it == iu) != 0 {
		goto e4
	}
	cF = cD
e5:
	rQ = m.G1
	if rQ == 0 {
		goto e6
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	r1 = m.G1
	if r1 == 1 {
		v = W
		w = a1
		x = cB
		y = eG
		z = eH
		A = eI
		O = e3
		B = ai
		C = ar
		D = aG
		E = ez
		F = eA
		G = cu
		H = as
		I = eB
		J = eC
		K = eD
		L = eE
		N = 13
		goto a
	}
	iz = iy
	goto bb
eY:
	rw = m.G2
	rx = m.G2
	ry = *(*int32)(unsafe.Add(a, uint32(rx)))
	*(*int32)(unsafe.Add(a, uint32(rw))) = ry - 16
	rz = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(rz)))
	rA = *(*int32)(unsafe.Add(a, uint32(cC)))
	rB = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	rC = *(*int32)(unsafe.Add(a, uint32(cC)+8))
	rD = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	eO = rA
	eP = rB
	eQ = rC
	is = rD
	goto eZ
e7:
	rS = m.G2
	rT = *(*int32)(unsafe.Add(a, uint32(rS)))
	*(*int32)(unsafe.Add(a, uint32(rT))) = 0
	rU = m.G2
	rV = m.G2
	rW = *(*int32)(unsafe.Add(a, uint32(rV)))
	*(*int32)(unsafe.Add(a, uint32(rU))) = rW + 4
	rX = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(rX)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = eO
	*(*int32)(unsafe.Add(a, uint32(cG)+4)) = eR
	*(*int32)(unsafe.Add(a, uint32(cG)+8)) = cD
	*(*int32)(unsafe.Add(a, uint32(cG)+12)) = cE
	rY = m.G2
	rZ = m.G2
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)))
	*(*int32)(unsafe.Add(a, uint32(rY))) = r0 + 16
	iy = 0
	goto B
e0:
	rF = m.G2
	rG = m.G2
	rH = *(*int32)(unsafe.Add(a, uint32(rG)))
	*(*int32)(unsafe.Add(a, uint32(rF))) = rH - 4
	rI = m.G2
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)))
	rK = *(*int32)(unsafe.Add(a, uint32(rJ)))
	it = rK
	goto e1
e2:
	rM = m.G0
	aH = rM - 16
	m.G0 = aH
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = eQ
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = eP
	eR = aH + 8
	cD = aH + 4
	cE = aH
	goto e3
e4:
	iv = 1
	m.StepsLeft = b - 1
	rO = Fn12515(m, eO, eR, iv, cD)
	a = m.M
	b = m.StepsLeft
	rP = m.G1
	if rP == iv {
		goto e7
	}
	cF = rO
	goto e5
e6:
	if cF != 0 {
		goto e8
	}
	rR = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	ix = rR
e9:
	m.G0 = cE + 16
	iy = ix
	goto B
e8:
	if cF == 76 {
		goto fa
	}
	iw = cF
fb:
	*(*int32)(unsafe.Add(a, _consts[0])) = iw
	ix = -1
	goto e9
fa:
	iw = 8
	goto fb
bd:
	r4 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	iB = r4 | 2
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = iB
	aI = iB
	aJ = aG
	goto c
bf:
	r6 = *(*int32)(unsafe.Add(a, uint32(eS)+8))
	iE = r6 | 2
	*(*int32)(unsafe.Add(a, uint32(eS)+8)) = iE
	iF = iE
	goto bg
bh:
	iG = aI
	goto bi
bj:
	m.G0 = eU + 2048
	m.StepsLeft = b
	return eT
}
func Fn539(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, fx, fy, fz, fA, fB, F, fC, fD, fE, fF, fG, fH, fI, fJ, fK int32
	var c, X, ds, aV, Q, dt, v, w, x, fL, fM, fN, fO, fP, fQ, fR int32
	var d, fS, fT, du, fU, ar, r, fV, dv, fW, dw, fX, fY, b9, fZ, ca int32
	var f0, f1, aW, f2, f3, dx, f4, aX, f5, as, f6, f7, at, f8, dy, f9 int32
	var ga, gb, cb, gc, cc, gd, ge, aY, gf, gg, gh, E, gi, aZ, gj, gk int32
	var au, gl, dz, gm, dA, gn, gp, cd, gq, ce, gr, gs, a0, gt, gu, gv int32
	var G, gw, gx, av, gy, gz, gA, gB, dB, aw, gC, dC, gD, gE, gF, gG int32
	var gH, cf, gI, gJ, s, dD, gK, gL, gM, gN, gO, gP, gQ, ad, gR, cg int32
	var gS, gT, dE, dF, ch, gU, dG, gV, gW, dH, gX, gY, ae, gZ, g0, dI int32
	var g1, g2, g3, g4, g5, g6, g7, g8, g9, dJ, ha, hb, dK, hc, ax, ay int32
	var hd, he, hf, hg, hh, hi, ci, hj, hk, hl, hm, hn, az, af, ag, ah int32
	var ho, hp, hq, a1, hr, hs, ht, hu, a2, a3, a4, hv, hw, hx, a5, hy int32
	var dL, dM, a6, ai, R, y, o, p, hz, hA, aA, hB, dN, hC, hD, hE int32
	var cj, hF, ck, hG, hH, a7, hI, hJ, hK, z, hL, a8, hM, hN, aB, hO int32
	var dO, hP, hQ, hR, cl, hS, cm, hT, hU, a9, hV, hW, hX, H, hY, hZ int32
	var h0, aC, h1, dP, h2, h3, h4, cn, h5, co, h6, h7, ba, h8, h9, ia int32
	var Y, ib, dQ, cp, ic, id, ie, aD, ig, ih, dR, bb, aj, A, t, ii int32
	var ij, aE, ik, dS, il, im, in, cq, io, cr, ip, iq, bc, ir, is, it int32
	var ak, iu, bd, iv, iw, aF, ix, dT, iy, iz, iA, cs, iB, ct, iC, iD int32
	var be, iE, iF, iG, V, iH, dU, cu, iI, cv, iJ, iK, iL, iM, iN, cw int32
	var iO, iP, iQ, I, dV, dW, iR, iS, iT, iU, iV, iW, iX, dX, iY, iZ int32
	var dY, cx, aG, i0, i1, dZ, d0, d1, d2, d3, d4, d5, i2, bf, i3, d6 int32
	var d7, i4, i5, d8, aH, i6, i7, i8, i9, ja, jb, jc, cy, jd, je, jf int32
	var d9, jg, cz, ea, jh, eb, ec, J, ji, jj, aI, jk, ed, jl, jm, jn int32
	var cA, jo, cB, jp, jq, bg, jr, js, jt, K, ju, ee, cC, jv, ef, jw int32
	var jx, jy, jz, jA, cD, jB, jC, jD, bh, bi, eg, jE, jF, jG, jH, jI int32
	var jJ, jK, eh, jL, jM, bj, jN, jO, bk, jP, ei, jQ, jR, cE, jS, ej int32
	var jT, jU, jV, jW, jX, jY, jZ, cF, j0, j1, j2, ek, j3, cG, j4, j5 int32
	var bl, j6, j7, j8, Z, j9, el, cH, ka, kb, kc, aJ, kd, ke, em, aK int32
	var al, B, u, kf, en, kg, kh, ki, kj, kk, cI, kl, km, kn, bm, bn int32
	var eo, ko, kp, kq, kr, ks, kt, ku, ep, kv, kw, bo, kx, ky, bp, kz int32
	var eq, kA, kB, cJ, kC, er, kD, kE, kF, kG, kH, kI, kJ, cK, kK, kL int32
	var kM, es, kN, cL, kO, kP, bq, kQ, kR, kS, aL, kT, kU, am, et, kV int32
	var eu, kW, kX, kY, kZ, k0, cM, k1, k2, k3, br, bs, ev, k4, k5, k6 int32
	var k7, k8, k9, la, ew, lb, lc, bt, ld, le, bu, lf, ex, lg, lh, cN int32
	var li, ey, lj, lk, ll, lm, ln, lo, lp, cO, lq, lr, ls, ez, lt, cP int32
	var lu, lv, bv, lw, lx, ly, W, lz, eA, cQ, lA, cR, lB, lC, lD, lE int32
	var lF, cS, lG, lH, lI, aM, aN, eB, lJ, lK, lL, lM, lN, lO, lP, eC int32
	var lQ, lR, eD, aO, eE, lS, eF, lT, bw, lU, eG, eH, lV, lW, eI, eJ int32
	var lX, lY, lZ, l2, l3, l4, l5, cT, l6, l7, l8, eK, l9, cU, eL, ma int32
	var eM, L, cV, mb, eN, mc, md, me, mf, mg, cW, mh, mi, mj, bx, by int32
	var eO, mk, ml, mm, mn, mo, mp, mq, eP, mr, ms, bz, mt, mu, bA, mv int32
	var eQ, mw, mx, cX, my, eR, mz, mA, mB, mC, mD, mE, mF, cY, mG, mH int32
	var mI, eS, mJ, cZ, mK, mL, bB, mM, mN, mO, N, mP, eT, c0, mQ, eU int32
	var mR, mS, mT, mU, mV, c1, mW, mX, mY, bC, bD, eV, mZ, m0, m1, m2 int32
	var m3, m4, m5, eW, m6, m7, bE, m8, m9, bF, na, eX, nb, nc, c2, nd int32
	var eY, ne, nf, ng, nh, ni, nj, nk, c3, nl, nm, nn, eZ, no, c4, np int32
	var nq, bG, nr, ns, nt, aa, nu, e0, c5, nv, e1, nw, nx, aP, ny, nz int32
	var e2, aQ, an, S, C, nA, e3, nB, nC, nD, nE, nF, c6, nG, nH, nI int32
	var bH, bI, e4, nJ, nK, nL, nM, nN, nO, nP, e5, nQ, nR, bJ, nS, nT int32
	var bK, nU, e6, nV, nW, c7, nX, e7, nY, nZ, n0, n1, n2, n3, n4, c8 int32
	var n5, n6, n7, e8, n8, c9, n9, oa, bL, ob, oc, od, aR, oe, bM, of int32
	var aS, og, e9, oh, oi, oj, ok, ol, da, om, on, oo, bN, bO, fa, op int32
	var oq, or, os, ot, ou, ov, fb, ow, ox, bP, oy, oz, bQ, oA, fc, oB int32
	var oC, db, oD, fd, oE, oF, oG, oH, oI, oJ, oK, dc, oL, oM, oN, fe int32
	var oO, dd, oP, oQ, bR, oR, oS, oT, bS, oU, oV, ff, fg, bT, bU, oW int32
	var bV, oX, fh, oY, oZ, bW, o0, bX, o1, fi, o2, o3, T, o4, o5, aT int32
	var de, o6, fj, o7, o8, o9, pa, pb, df, pc, pd, pe, bY, bZ, fk, pf int32
	var pg, ph, pi, pj, pk, pl, fl, pm, pn, b0, po, pp, b1, pq, fm, pr int32
	var ps, dg, pt, fn, pu, pv, pw, px, py, pz, pA, dh, pB, pC, pD, fo int32
	var pE, di, pF, pG, b2, pH, pI, pJ, ab, pK, pL, ao, dj, pM, fp, pN int32
	var pO, pP, pQ, pR, dk, pS, pT, pU, b3, b4, fq, pV, pW, pX, pY, pZ int32
	var p0, p1, fr, p2, p3, b5, p4, p5, b6, p6, fs, p7, p8, dl, p9, ft int32
	var qa, qb, qc, qd, qe, qf, qg, dm, qh, qi, qj, fu, qk, dn, ql, qm int32
	var b7, qn, qo, qp, b8, qq, qr, qs, qt, fv, O, qu, e, f, g, h int32
	var i, j, k, l, qv, qw, qx, qy, qz, qA, P, qB, qC, qD int32
	var qE, D, qF, ac, qG, qH, do, dp, qI, dq, dr, fw, qJ, aU, ap, aq float64
	var q, n float64
	U = 0
	fx = m.G1
	if fx == 2 {
		goto v
	}
	c = l0
	X = l1
	ds = U
	aV = U
	Q = U
	dt = U
	v = U
	D = float64(0)
	w = U
	x = U
w:
	fL = m.G1
	if fL == 2 {
		goto x
	}
	d = U
y:
	fS = m.G1
	if fS == 0 {
		goto z
	}
	ar = ds
	r = dt
A:
	fV = m.G1
	if ar != 0 {
		goto B
	}
	dv = 1
C:
	if dv != 0 {
		goto D
	}
	ca = ar
E:
	f0 = m.G1
	if f0 == 0 {
		goto F
	}
	aW = ca
G:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(d == 1) != 0 {
		goto H
	}
	aX = aW
I:
	f5 = m.G1
	if f5 != 0 {
		goto J
	}
	as = base.B2i32(aX != 2)
K:
	f6 = m.G1
	if f6 == 0 {
		goto L
	}
	at = aX
M:
	f8 = m.G1
	if at != 0 {
		goto N
	}
	dy = 1
O:
	if dy != 0 {
		goto P
	}
	cc = at
Q:
	gd = m.G1
	if gd == 0 {
		goto R
	}
	aY = cc
S:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(d == 3) != 0 {
		goto T
	}
	E = aY
U:
	gi = m.G1
	if gi != 0 {
		goto V
	}
	aZ = base.B2i32(E == 2)
W:
	gj = m.G1
	if gj == 0 {
		goto X
	}
	au = aZ
Y:
	gl = m.G1
	if au != 0 {
		goto Z
	}
	dz = 1
aa:
	if dz != 0 {
		goto ab
	}
	ce = au
ac:
	gr = m.G1
	if gr == 0 {
		goto ad
	}
	a0 = ce
ae:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(d == 5) != 0 {
		goto af
	}
	G = a0
ag:
	gw = m.G1
	if gw == 0 {
		goto ah
	}
	av = Q
ai:
	gy = m.G1
	if gy|av != 0 {
		goto aj
	}
	aw = E >> 1
ak:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(d == 7) != 0 {
		goto al
	}
	aq = D
am:
	hn = m.G1
	if hn == 0 {
		goto an
	}
	az = av
	af = v
	ag = w
	ah = x
ao:
	ho = m.G1
	if base.B2i32(ho == 0)|base.B2i32(d == 8) != 0 {
		goto ap
	}
	a1 = aw
aq:
	hr = m.G1
	if hr == 0 {
		goto ar
	}
	a2 = a1
	a3 = G
	a4 = az
as:
	hv = m.G1
	if base.B2i32(hv == 0)|base.B2i32(d == 9) != 0 {
		goto at
	}
au:
	hx = m.G1
	if hx == 0 {
		goto av
	}
	dL = a2
	dM = a3
aw:
	a6 = dL
	ai = dM
	R = a4
	y = af
	q = aq
	o = ag
	p = ah
f:
	hz = m.G1
	if hz == 0 {
		goto ax
	}
	aA = a6
ay:
	hB = m.G1
	if aA != 0 {
		goto az
	}
	dN = 1
aA:
	if dN != 0 {
		goto aB
	}
	ck = aA
aC:
	hG = m.G1
	if hG == 0 {
		goto aD
	}
	a7 = ck
aE:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(d == 11) != 0 {
		goto aF
	}
	z = ai
aG:
	hL = m.G1
	if hL != 0 {
		goto aH
	}
	a8 = base.B2i32(z == 2)
aI:
	hM = m.G1
	if hM == 0 {
		goto aJ
	}
	aB = a8
aK:
	hO = m.G1
	if aB != 0 {
		goto aL
	}
	dO = 1
aM:
	if dO != 0 {
		goto aN
	}
	cm = aB
aO:
	hT = m.G1
	if hT == 0 {
		goto aP
	}
	a9 = cm
aQ:
	hV = m.G1
	if base.B2i32(hV == 0)|base.B2i32(d == 13) != 0 {
		goto aR
	}
	H = a9
aS:
	hY = m.G1
	if hY == 0 {
		goto aT
	}
	aC = R
aU:
	h1 = m.G1
	if aC != 0 {
		goto aV
	}
	dP = 1
aW:
	if dP != 0 {
		goto aX
	}
	co = aC
aY:
	h6 = m.G1
	if h6 == 0 {
		goto aZ
	}
	ba = co
a0:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(d == 15) != 0 {
		goto a1
	}
	Y = ba
a2:
	ib = m.G1
	if ib == 0 {
		goto a3
	}
	cp = y
a4:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(d == 16) != 0 {
		goto a5
	}
	aD = H
a6:
	ig = m.G1
	if ig == 0 {
		goto a7
	}
	dR = z
a8:
	bb = aD
	aj = dR
	A = Y
	t = cp
g:
	ii = m.G1
	if ii == 0 {
		goto a9
	}
	aE = bb
ba:
	ik = m.G1
	if aE != 0 {
		goto bb
	}
	dS = 1
bc:
	if dS != 0 {
		goto bd
	}
	cr = aE
be:
	ip = m.G1
	if ip == 0 {
		goto bf
	}
	bc = cr
bg:
	ir = m.G1
	if base.B2i32(ir == 0)|base.B2i32(d == 18) != 0 {
		goto bh
	}
	ak = aj
bi:
	iu = m.G1
	if iu != 0 {
		goto bj
	}
	bd = base.B2i32(ak != 2)
bk:
	iv = m.G1
	if iv == 0 {
		goto bl
	}
	aF = bd
bm:
	ix = m.G1
	if aF != 0 {
		goto bn
	}
	dT = 1
bo:
	if dT != 0 {
		goto bp
	}
	ct = aF
bq:
	iC = m.G1
	if iC == 0 {
		goto br
	}
	be = ct
bs:
	iE = m.G1
	if base.B2i32(iE == 0)|base.B2i32(d == 20) != 0 {
		goto bt
	}
	V = be
bu:
	iH = m.G1
	if iH == 0 {
		goto bv
	}
	cu = ak
bw:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(d == 21) != 0 {
		goto bx
	}
	cz = cu
by:
	if cz != 0 {
		goto bz
	}
	ea = V
bA:
	jh = m.G1
	if jh != 0 {
		goto bB
	}
	eb = ea
bC:
	ec = V
	J = eb
bD:
	ji = m.G1
	if ji == 0 {
		goto bE
	}
	aI = ec
bF:
	jk = m.G1
	if aI != 0 {
		goto bG
	}
	ed = 1
bH:
	if ed != 0 {
		goto bI
	}
	cB = aI
bJ:
	jp = m.G1
	if jp == 0 {
		goto bK
	}
	bg = cB
bL:
	jr = m.G1
	if base.B2i32(jr == 0)|base.B2i32(d == 23) != 0 {
		goto bM
	}
	K = bg
bN:
	ju = m.G1
	if ju == 0 {
		goto bO
	}
	cC = A
bP:
	jv = m.G1
	if base.B2i32(jv == 0)|base.B2i32(d == 24) != 0 {
		goto bQ
	}
	cG = cC
bR:
	j4 = m.G1
	if j4 == 0 {
		goto bS
	}
	bl = cG
bT:
	j6 = m.G1
	if base.B2i32(j6 == 0)|base.B2i32(d == 25) != 0 {
		goto bU
	}
	Z = bl
bV:
	j9 = m.G1
	if j9 == 0 {
		goto bW
	}
	cH = t
bX:
	ka = m.G1
	if base.B2i32(ka == 0)|base.B2i32(d == 26) != 0 {
		goto bY
	}
	aJ = K
bZ:
	kd = m.G1
	if kd == 0 {
		goto b0
	}
	em = J
b1:
	aK = aJ
	al = em
	B = Z
	u = cH
h:
	kf = m.G1
	if base.B2i32(kf == 0)|base.B2i32(d == 27) != 0 {
		goto b2
	}
	cL = aK
b3:
	kO = m.G1
	if kO == 0 {
		goto b4
	}
	bq = cL
b5:
	kQ = m.G1
	if base.B2i32(kQ == 0)|base.B2i32(d == 28) != 0 {
		goto b6
	}
	aL = bq
b7:
	kT = m.G1
	kU = m.G1
	if kU != 0 {
		goto b8
	}
	am = base.B2i32(aL != 2)
b9:
	if am != 0 {
		goto ca
	}
	et = 1
cb:
	if et != 0 {
		goto cc
	}
	L = aL
	cV = am
cd:
	mb = m.G1
	if base.B2i32(mb == 0)|base.B2i32(d == 32) != 0 {
		goto ce
	}
	cZ = cV
cf:
	mK = m.G1
	if mK == 0 {
		goto cg
	}
	bB = cZ
ch:
	mM = m.G1
	if base.B2i32(mM == 0)|base.B2i32(d == 33) != 0 {
		goto ci
	}
	N = bB
cj:
	mP = m.G1
	if mP == 0 {
		goto ck
	}
	c0 = B
cl:
	mQ = m.G1
	if base.B2i32(mQ == 0)|base.B2i32(d == 34) != 0 {
		goto cm
	}
	c4 = c0
cn:
	np = m.G1
	if np == 0 {
		goto co
	}
	bG = c4
cp:
	nr = m.G1
	if base.B2i32(nr == 0)|base.B2i32(d == 35) != 0 {
		goto cq
	}
	aa = bG
cr:
	nu = m.G1
	if nu == 0 {
		goto cs
	}
	c5 = u
ct:
	nv = m.G1
	if base.B2i32(nv == 0)|base.B2i32(d == 36) != 0 {
		goto cu
	}
	aP = L
cv:
	ny = m.G1
	if ny == 0 {
		goto cw
	}
	e2 = N
cx:
	aQ = aP
	an = e2
	S = aa
	C = c5
i:
	nA = m.G1
	if base.B2i32(nA == 0)|base.B2i32(d == 37) != 0 {
		goto cy
	}
	c9 = aQ
cz:
	n9 = m.G1
	if n9 == 0 {
		goto cA
	}
	bL = c9
cB:
	ob = m.G1
	if base.B2i32(ob == 0)|base.B2i32(d == 38) != 0 {
		goto cC
	}
	aR = an
cD:
	oe = m.G1
	if oe != 0 {
		goto cE
	}
	bM = base.B2i32(aR != 2)
cF:
	of = m.G1
	if of == 0 {
		goto cG
	}
	aS = bM
cH:
	og = m.G1
	if base.B2i32(og == 0)|base.B2i32(d == 39) != 0 {
		goto cI
	}
	dd = aR
cJ:
	oP = m.G1
	if oP == 0 {
		goto cK
	}
	bR = dd
cL:
	oR = m.G1
	if base.B2i32(oR == 0)|base.B2i32(d == 40) != 0 {
		goto cM
	}
	bS = bR
cN:
	oU = m.G1
	if oU == 0 {
		goto cO
	}
	ff = S
cP:
	fg = aS
	bT = bS
	bU = ff
cQ:
	oW = m.G1
	if oW == 0 {
		goto cR
	}
	bV = fg
cS:
	oX = m.G1
	if base.B2i32(oX == 0)|base.B2i32(d == 41) != 0 {
		goto cT
	}
	bW = bT
cU:
	o0 = m.G1
	if o0 == 0 {
		goto cV
	}
	bX = bV
cW:
	o1 = m.G1
	if base.B2i32(o1 == 0)|base.B2i32(d == 42) != 0 {
		goto cX
	}
	T = bW
cY:
	o4 = m.G1
	if o4 == 0 {
		goto cZ
	}
	aT = bX
	de = bU
c0:
	o6 = m.G1
	if base.B2i32(o6 == 0)|base.B2i32(d == 43) != 0 {
		goto c1
	}
	di = de
c2:
	pF = m.G1
	if pF == 0 {
		goto c3
	}
	b2 = di
c4:
	pH = m.G1
	if base.B2i32(pH == 0)|base.B2i32(d == 44) != 0 {
		goto c5
	}
	ab = b2
c6:
	pK = m.G1
	if pK == 0 {
		goto c7
	}
	ao = aT
	dj = C
c8:
	pM = m.G1
	if base.B2i32(pM == 0)|base.B2i32(d == 45) != 0 {
		goto c9
	}
	dn = dj
da:
	ql = m.G1
	if ql == 0 {
		goto db
	}
	b7 = dn
dc:
	qn = m.G1
	if base.B2i32(qn == 0)|base.B2i32(d == 46) != 0 {
		goto dd
	}
	b8 = c
de:
	qq = m.G1
	if base.B2i32(qq == 0)&base.B2i32(b8 == 2) != 0 {
		O = ao
		goto b
	}
	qr = m.G1
	if base.B2i32(qr == 0)|base.B2i32(d == 47) != 0 {
		goto df
	}
	fv = ao
dg:
	O = fv
b:
	qu = m.G1
	if qu == 0 {
		goto dh
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA - 44
	fB = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(fB)))
	fC = *(*int32)(unsafe.Add(a, uint32(F)))
	fD = *(*int32)(unsafe.Add(a, uint32(F)+8))
	fE = *(*int32)(unsafe.Add(a, uint32(F)+12))
	fF = *(*int32)(unsafe.Add(a, uint32(F)+16))
	fG = *(*int32)(unsafe.Add(a, uint32(F)+20))
	fH = *(*int32)(unsafe.Add(a, uint32(F)+24))
	qE = *(*float64)(unsafe.Add(a, uint32(F)+28))
	fI = *(*int32)(unsafe.Add(a, uint32(F)+36))
	fJ = *(*int32)(unsafe.Add(a, uint32(F)+40))
	fK = *(*int32)(unsafe.Add(a, uint32(F)+4))
	c = fC
	X = fK
	ds = fD
	aV = fE
	Q = fF
	dt = fG
	v = fH
	D = qE
	w = fI
	x = fJ
	goto w
a:
	qv = m.G2
	qw = *(*int32)(unsafe.Add(a, uint32(qv)))
	*(*int32)(unsafe.Add(a, uint32(qw))) = l
	qx = m.G2
	qy = m.G2
	qz = *(*int32)(unsafe.Add(a, uint32(qy)))
	*(*int32)(unsafe.Add(a, uint32(qx))) = qz + 4
	qA = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(qA)))
	*(*int32)(unsafe.Add(a, uint32(P))) = e
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = i
	*(*float64)(unsafe.Add(a, uint32(P)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(P)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(P)+40)) = k
	qB = m.G2
	qC = m.G2
	qD = *(*int32)(unsafe.Add(a, uint32(qC)))
	*(*int32)(unsafe.Add(a, uint32(qB))) = qD + 44
	m.StepsLeft = b
	return 0
x:
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO - 4
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	d = fR
	goto y
z:
	fT = m.G0
	du = fT - 48
	m.G0 = du
	fU = *(*int32)(unsafe.Add(a, _consts[1]))
	ar = fU
	r = du
	goto A
B:
	dv = fV
	goto C
D:
	fW = m.G1
	dw = 0
	if base.B2i32(fW == dw)|base.B2i32(d == dw) != 0 {
		goto di
	}
	b9 = ar
dj:
	fZ = m.G1
	if fZ == 0 {
		goto dk
	}
dl:
	ca = b9
	goto E
di:
	m.StepsLeft = b - 1
	fX = Fn9994(m, 25285005, 2)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		e = c
		f = ar
		g = aV
		h = Q
		i = v
		n = D
		j = w
		k = x
		l = 0
		goto a
	}
	b9 = fX
	goto dj
dk:
	*(*int32)(unsafe.Add(a, _consts[1])) = b9
	goto dl
F:
	m.StepsLeft = b - 1
	f1 = Fn10002(m, ca)
	a = m.M
	b = m.StepsLeft
	aW = f1
	goto G
H:
	m.StepsLeft = b - 1
	f3 = Fn6020(m, c, aW)
	a = m.M
	b = m.StepsLeft
	dx = 1
	f4 = m.G1
	if f4 == dx {
		e = c
		f = aW
		g = aV
		h = Q
		i = v
		n = D
		j = w
		k = x
		l = dx
		goto a
	}
	aX = f3
	goto I
J:
	as = aV
	goto K
L:
	if as != 0 {
		O = aX
		goto b
	}
	f7 = *(*int32)(unsafe.Add(a, _consts[2]))
	at = f7
	goto M
N:
	dy = f8
	goto O
P:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(d == 2) != 0 {
		goto dm
	}
	cb = at
dn:
	gc = m.G1
	if gc == 0 {
		goto do
	}
dp:
	cc = cb
	goto Q
dm:
	m.StepsLeft = b - 1
	ga = Fn9994(m, 25170112, 4)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		e = c
		f = at
		g = as
		h = Q
		i = v
		n = D
		j = w
		k = x
		l = 2
		goto a
	}
	cb = ga
	goto dn
do:
	*(*int32)(unsafe.Add(a, _consts[2])) = cb
	goto dp
R:
	m.StepsLeft = b - 1
	ge = Fn10002(m, cc)
	a = m.M
	b = m.StepsLeft
	aY = ge
	goto S
T:
	m.StepsLeft = b - 1
	gg = Fn6020(m, c, aY)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		e = c
		f = aY
		g = as
		h = Q
		i = v
		n = D
		j = w
		k = x
		l = 3
		goto a
	}
	E = gg
	goto U
V:
	aZ = as
	goto W
X:
	if aZ != 0 {
		a6 = E
		ai = aZ
		R = Q
		y = v
		q = D
		o = w
		p = x
		goto f
	}
	gk = *(*int32)(unsafe.Add(a, _consts[3]))
	au = gk
	goto Y
Z:
	dz = gl
	goto aa
ab:
	gm = m.G1
	if base.B2i32(gm == 0)|base.B2i32(d == 4) != 0 {
		goto dq
	}
	cd = au
dr:
	gq = m.G1
	if gq == 0 {
		goto ds
	}
dt:
	ce = cd
	goto ac
dq:
	dA = 4
	m.StepsLeft = b - 1
	gn = Fn9994(m, 25221136, dA)
	a = m.M
	b = m.StepsLeft
	gp = m.G1
	if gp == 1 {
		e = c
		f = E
		g = au
		h = Q
		i = v
		n = D
		j = w
		k = x
		l = dA
		goto a
	}
	cd = gn
	goto dr
ds:
	*(*int32)(unsafe.Add(a, _consts[3])) = cd
	goto dt
ad:
	m.StepsLeft = b - 1
	gs = Fn10002(m, ce)
	a = m.M
	b = m.StepsLeft
	a0 = gs
	goto ae
af:
	m.StepsLeft = b - 1
	gu = Fn6020(m, c, a0)
	a = m.M
	b = m.StepsLeft
	gv = m.G1
	if gv == 1 {
		e = c
		f = E
		g = a0
		h = Q
		i = v
		n = D
		j = w
		k = x
		l = 5
		goto a
	}
	G = gu
	goto ag
ah:
	gx = base.B2i32(G == 2)
	if G == 2 {
		a6 = E
		ai = G
		R = gx
		y = v
		q = D
		o = w
		p = x
		goto f
	}
	av = base.B2i32(E&1 == 0)
	goto ai
aj:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(d == 6) != 0 {
		goto du
	}
	dB = E
dv:
	aw = dB
	goto ak
du:
	m.StepsLeft = b - 1
	gA = Fn7453(m, E)
	a = m.M
	b = m.StepsLeft
	gB = m.G1
	if gB == 1 {
		e = c
		f = E
		g = G
		h = av
		i = v
		n = D
		j = w
		k = x
		l = 6
		goto a
	}
	dB = gA
	goto dv
al:
	dC = 0
	gD = m.G1
	if gD == 2 {
		goto dw
	}
	s = X
	dD = dC
	ac = float64(0)
dx:
	gK = m.G1
	if gK == 2 {
		goto dy
	}
	ad = dC
dz:
	gR = m.G1
	if gR != 0 {
		goto dA
	}
	cg = base.B2i32(s == 0)
dB:
	gS = m.G1
	if gS == 0 {
		goto dC
	}
	ch = cg
dD:
	gU = m.G1
	dG = 0
	if base.B2i32(gU == dG)|base.B2i32(ad == dG) != 0 {
		goto dE
	}
dF:
	gW = m.G1
	if gW == 0 {
		goto dG
	}
	dH = ch
dH:
	gX = m.G1
	if gX == 0 {
		goto dI
	}
	ae = dH
dJ:
	gZ = m.G1
	if gZ == 0 {
		goto dK
	}
dL:
	g0 = m.G1
	if base.B2i32(g0 == 0)|base.B2i32(ad == 1) != 0 {
		goto dM
	}
	do = ac
dN:
	g2 = m.G1
	if g2 == 0 {
		goto dO
	}
	dp = do
dP:
	g3 = m.G1
	if base.B2i32(g3 == 0)|base.B2i32(ad == 2) != 0 {
		goto dQ
	}
	dq = dp
dR:
	g5 = m.G1
	if g5 == 0 {
		goto dS
	}
	dr = dq
dT:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(ad == 3) != 0 {
		goto dU
	}
dV:
	g8 = m.G1
	if g8 == 0 {
		goto dW
	}
	fw = dr
dX:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(ad == 4) != 0 {
		goto dY
	}
	dK = s
dZ:
	hc = m.G1
	if hc == 0 {
		goto d0
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	hm = m.G1
	if hm == 1 {
		e = c
		f = aw
		g = G
		h = av
		i = v
		n = D
		j = w
		k = x
		l = 7
		goto a
	}
	aq = ap
	goto am
dw:
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG - 16
	gH = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(gH)))
	gI = *(*int32)(unsafe.Add(a, uint32(cf)))
	qF = *(*float64)(unsafe.Add(a, uint32(cf)+8))
	gJ = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	s = gI
	dD = gJ
	ac = qF
	goto dx
d:
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(he))) = ay
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 4
	hi = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = s
	*(*int32)(unsafe.Add(a, uint32(ci)+4)) = ax
	*(*float64)(unsafe.Add(a, uint32(ci)+8)) = aU
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl + 16
	ap = float64(0)
	goto c
dy:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 4
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	ad = gQ
	goto dz
dA:
	cg = dD
	goto dB
dC:
	if cg == 0 {
		goto d1
	}
d2:
	dE = 0
	dF = base.B2i32(s&1 == dE)
	if dF == dE {
		goto d3
	}
	ch = dF
	goto dD
d1:
	gT = base.B2i32(s&3 == 0)
	if s&3 == 0 {
		dH = gT
		goto dH
	}
	goto d2
d3:
	ap = base.F64_convert_i32_s(s >> 1)
	goto c
dE:
	m.StepsLeft = b - 1
	Fn5144(m, s, 25187822)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		ax = ch
		aU = ac
		ay = 0
		goto d
	}
	goto dF
dG:
	base.Wasm_trap_unreachable()
	for {
	}
dI:
	gY = *(*int32)(unsafe.Add(a, uint32(s)))
	ae = gY&31 - 4
	goto dJ
dK:
	switch ae {
	case 0:
		goto d4
	case 1:
		dr = ac
		goto dT
	default:
		fw = ac
		goto dX
	case 6:
	case 11:
		dp = ac
		goto dP
	}
	goto dL
d4:
	qG = *(*float64)(unsafe.Add(a, uint32(s+12)))
	ap = qG
	goto c
dM:
	m.StepsLeft = b - 1
	qH = Fn4279(m, s)
	a = m.M
	b = m.StepsLeft
	dI = 1
	g1 = m.G1
	if g1 == dI {
		ax = ae
		aU = ac
		ay = dI
		goto d
	}
	do = qH
	goto dN
dO:
	ap = do
	goto c
dQ:
	m.StepsLeft = b - 1
	qI = Fn7691(m, s)
	a = m.M
	b = m.StepsLeft
	g4 = m.G1
	if g4 == 1 {
		ax = ae
		aU = dp
		ay = 2
		goto d
	}
	dq = qI
	goto dR
dS:
	ap = dq
	goto c
dU:
	m.StepsLeft = b - 1
	Fn5144(m, s, 25187822)
	a = m.M
	b = m.StepsLeft
	g7 = m.G1
	if g7 == 1 {
		ax = ae
		aU = dr
		ay = 3
		goto d
	}
	goto dV
dW:
	base.Wasm_trap_unreachable()
	for {
	}
dY:
	dJ = 4
	m.StepsLeft = b - 1
	ha = Fn7668(m, s, dJ, 25187822, 3505)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == 1 {
		ax = ae
		aU = fw
		ay = dJ
		goto d
	}
	dK = ha
	goto dZ
d0:
	qJ = *(*float64)(unsafe.Add(a, uint32(dK+12)))
	ap = qJ
	goto c
an:
	az = r + 44
	af = r + 36
	ag = r + 32
	ah = r + 28
	goto ao
ap:
	m.StepsLeft = b - 1
	hp = Fn489(m, G, aw, aq, az, af, ag, ah)
	a = m.M
	b = m.StepsLeft
	hq = m.G1
	if hq == 1 {
		e = c
		f = aw
		g = G
		h = az
		i = af
		n = aq
		j = ag
		k = ah
		l = 8
		goto a
	}
	a1 = hp
	goto aq
ar:
	hs = base.B2i32(a1 == 0)
	if a1 == 0 {
		a6 = hs
		ai = G
		R = az
		y = af
		q = aq
		o = ag
		p = ah
		goto f
	}
	ht = *(*int32)(unsafe.Add(a, uint32(r)+32))
	hu = *(*int32)(unsafe.Add(a, uint32(r)+44))
	a2 = hu
	a3 = ht
	a4 = r + 40
	goto as
at:
	m.StepsLeft = b - 1
	Fn503(m, a2, a3, a4)
	a = m.M
	b = m.StepsLeft
	hw = m.G1
	if hw == 1 {
		e = c
		f = a2
		g = a3
		h = a4
		i = af
		n = aq
		j = ag
		k = ah
		l = 9
		goto a
	}
	goto au
av:
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+40))
	hy = base.B2i32(a5 != 2)
	if a5 != 2 {
		O = a5
		goto b
	}
	dL = a5
	dM = hy
	goto aw
ax:
	hA = *(*int32)(unsafe.Add(a, _consts[4]))
	aA = hA
	goto ay
az:
	dN = hB
	goto aA
aB:
	hC = m.G1
	if base.B2i32(hC == 0)|base.B2i32(d == 10) != 0 {
		goto d5
	}
	cj = aA
d6:
	hF = m.G1
	if hF == 0 {
		goto d7
	}
d8:
	ck = cj
	goto aC
d5:
	m.StepsLeft = b - 1
	hD = Fn9994(m, 25170189, 4)
	a = m.M
	b = m.StepsLeft
	hE = m.G1
	if hE == 1 {
		e = c
		f = aA
		g = ai
		h = R
		i = y
		n = q
		j = o
		k = p
		l = 10
		goto a
	}
	cj = hD
	goto d6
d7:
	*(*int32)(unsafe.Add(a, _consts[4])) = cj
	goto d8
aD:
	m.StepsLeft = b - 1
	hH = Fn10002(m, ck)
	a = m.M
	b = m.StepsLeft
	a7 = hH
	goto aE
aF:
	m.StepsLeft = b - 1
	hJ = Fn6020(m, c, a7)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == 1 {
		e = c
		f = a7
		g = ai
		h = R
		i = y
		n = q
		j = o
		k = p
		l = 11
		goto a
	}
	z = hJ
	goto aG
aH:
	a8 = a7
	goto aI
aJ:
	if a8 != 0 {
		bb = a8
		aj = z
		A = R
		t = y
		goto g
	}
	hN = *(*int32)(unsafe.Add(a, _consts[5]))
	aB = hN
	goto aK
aL:
	dO = hO
	goto aM
aN:
	hP = m.G1
	if base.B2i32(hP == 0)|base.B2i32(d == 12) != 0 {
		goto d9
	}
	cl = aB
ea:
	hS = m.G1
	if hS == 0 {
		goto eb
	}
ec:
	cm = cl
	goto aO
d9:
	m.StepsLeft = b - 1
	hQ = Fn9994(m, 25227984, 3)
	a = m.M
	b = m.StepsLeft
	hR = m.G1
	if hR == 1 {
		e = c
		f = aB
		g = z
		h = R
		i = y
		n = q
		j = o
		k = p
		l = 12
		goto a
	}
	cl = hQ
	goto ea
eb:
	*(*int32)(unsafe.Add(a, _consts[5])) = cl
	goto ec
aP:
	m.StepsLeft = b - 1
	hU = Fn10002(m, cm)
	a = m.M
	b = m.StepsLeft
	a9 = hU
	goto aQ
aR:
	m.StepsLeft = b - 1
	hW = Fn6020(m, c, a9)
	a = m.M
	b = m.StepsLeft
	hX = m.G1
	if hX == 1 {
		e = c
		f = a9
		g = z
		h = R
		i = y
		n = q
		j = o
		k = p
		l = 13
		goto a
	}
	H = hW
	goto aS
aT:
	hZ = base.B2i32(H == 2)
	if H == 2 {
		bb = H
		aj = z
		A = hZ
		t = y
		goto g
	}
	h0 = *(*int32)(unsafe.Add(a, _consts[6]))
	aC = h0
	goto aU
aV:
	dP = h1
	goto aW
aX:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(d == 14) != 0 {
		goto ed
	}
	cn = aC
ee:
	h5 = m.G1
	if h5 == 0 {
		goto ef
	}
eg:
	co = cn
	goto aY
ed:
	m.StepsLeft = b - 1
	h3 = Fn9994(m, 25221136, 4)
	a = m.M
	b = m.StepsLeft
	h4 = m.G1
	if h4 == 1 {
		e = c
		f = H
		g = z
		h = aC
		i = y
		n = q
		j = o
		k = p
		l = 14
		goto a
	}
	cn = h3
	goto ee
ef:
	*(*int32)(unsafe.Add(a, _consts[6])) = cn
	goto eg
aZ:
	m.StepsLeft = b - 1
	h7 = Fn10002(m, co)
	a = m.M
	b = m.StepsLeft
	ba = h7
	goto a0
a1:
	m.StepsLeft = b - 1
	h9 = Fn6020(m, c, ba)
	a = m.M
	b = m.StepsLeft
	ia = m.G1
	if ia == 1 {
		e = c
		f = H
		g = z
		h = ba
		i = y
		n = q
		j = o
		k = p
		l = 15
		goto a
	}
	Y = h9
	goto a2
a3:
	dQ = base.B2i32(Y == 2)
	if Y == 2 {
		bb = H
		aj = z
		A = Y
		t = dQ
		goto g
	}
	cp = dQ
	goto a4
a5:
	m.StepsLeft = b - 1
	id = Fn536(m, Y, H, z, X)
	a = m.M
	b = m.StepsLeft
	ie = m.G1
	if ie == 1 {
		e = c
		f = H
		g = z
		h = Y
		i = cp
		n = q
		j = o
		k = p
		l = 16
		goto a
	}
	aD = id
	goto a6
a7:
	ih = base.B2i32(aD != 2)
	if aD != 2 {
		O = aD
		goto b
	}
	dR = ih
	goto a8
a9:
	ij = *(*int32)(unsafe.Add(a, _consts[7]))
	aE = ij
	goto ba
bb:
	dS = ik
	goto bc
bd:
	il = m.G1
	if base.B2i32(il == 0)|base.B2i32(d == 17) != 0 {
		goto eh
	}
	cq = aE
ei:
	io = m.G1
	if io == 0 {
		goto ej
	}
ek:
	cr = cq
	goto be
eh:
	m.StepsLeft = b - 1
	im = Fn9994(m, 25170117, 5)
	a = m.M
	b = m.StepsLeft
	in = m.G1
	if in == 1 {
		e = c
		f = aE
		g = aj
		h = A
		i = t
		n = q
		j = o
		k = p
		l = 17
		goto a
	}
	cq = im
	goto ei
ej:
	*(*int32)(unsafe.Add(a, _consts[7])) = cq
	goto ek
bf:
	m.StepsLeft = b - 1
	iq = Fn10002(m, cr)
	a = m.M
	b = m.StepsLeft
	bc = iq
	goto bg
bh:
	m.StepsLeft = b - 1
	is = Fn6020(m, c, bc)
	a = m.M
	b = m.StepsLeft
	it = m.G1
	if it == 1 {
		e = c
		f = bc
		g = aj
		h = A
		i = t
		n = q
		j = o
		k = p
		l = 18
		goto a
	}
	ak = is
	goto bi
bj:
	bd = bc
	goto bk
bl:
	if bd != 0 {
		ec = bd
		J = ak
		goto bD
	}
	iw = *(*int32)(unsafe.Add(a, _consts[8]))
	aF = iw
	goto bm
bn:
	dT = ix
	goto bo
bp:
	iy = m.G1
	if base.B2i32(iy == 0)|base.B2i32(d == 19) != 0 {
		goto el
	}
	cs = aF
em:
	iB = m.G1
	if iB == 0 {
		goto en
	}
eo:
	ct = cs
	goto bq
el:
	m.StepsLeft = b - 1
	iz = Fn9994(m, 25170118, 4)
	a = m.M
	b = m.StepsLeft
	iA = m.G1
	if iA == 1 {
		e = c
		f = aF
		g = ak
		h = A
		i = t
		n = q
		j = o
		k = p
		l = 19
		goto a
	}
	cs = iz
	goto em
en:
	*(*int32)(unsafe.Add(a, _consts[8])) = cs
	goto eo
br:
	m.StepsLeft = b - 1
	iD = Fn10002(m, ct)
	a = m.M
	b = m.StepsLeft
	be = iD
	goto bs
bt:
	m.StepsLeft = b - 1
	iF = Fn6020(m, c, be)
	a = m.M
	b = m.StepsLeft
	iG = m.G1
	if iG == 1 {
		e = c
		f = be
		g = ak
		h = A
		i = t
		n = q
		j = o
		k = p
		l = 20
		goto a
	}
	V = iF
	goto bu
bv:
	dU = base.B2i32(V == 2)
	if V == 2 {
		aK = V
		al = dU
		B = A
		u = t
		goto h
	}
	cu = dU
	goto bw
bx:
	cv = 0
	iJ = m.G1
	if iJ == 2 {
		goto ep
	}
	I = V
	dV = cv
	dW = cv
eq:
	iR = m.G1
	if iR == 2 {
		goto er
	}
	dX = cv
es:
	iY = m.G1
	if iY == 0 {
		goto et
	}
	cx = dV
	aG = dW
eu:
	i0 = m.G1
	if i0 == 0 {
		goto ev
	}
	bf = cx
ew:
	i3 = m.G1
	d6 = 0
	if base.B2i32(i3 == d6)|base.B2i32(dX == d6) != 0 {
		goto ex
	}
	d8 = bf
ey:
	aH = d8
e:
	i6 = m.G1
	if i6 == 0 {
		goto ez
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	jg = m.G1
	if jg == 1 {
		e = c
		f = V
		g = cu
		h = A
		i = t
		n = q
		j = o
		k = p
		l = 21
		goto a
	}
	cz = d9
	goto by
ep:
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM - 12
	iN = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(iN)))
	iO = *(*int32)(unsafe.Add(a, uint32(cw)))
	iP = *(*int32)(unsafe.Add(a, uint32(cw)+8))
	iQ = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	I = iO
	dV = iQ
	dW = iP
	goto eq
eA:
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = 0
	i9 = m.G2
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = jb + 4
	jc = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = I
	*(*int32)(unsafe.Add(a, uint32(cy)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(cy)+8)) = aG
	jd = m.G2
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = jf + 12
	d9 = 0
	goto j
er:
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU - 4
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	dX = iX
	goto es
et:
	iZ = m.G0
	dY = iZ - 16
	m.G0 = dY
	cx = base.B2i32(I == 0)
	aG = dY
	goto eu
ev:
	if cx != 0 {
		goto k
	}
	if I&3 != 0 {
		goto k
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(I)))
	d1 = i1 & 31
eB:
	d2 = 0
	switch d1 - 10 {
	case 0:
		aH = d2
		goto e
	default:
	case 5:
		goto eC
	case 11:
		goto eD
	}
eE:
	*(*int32)(unsafe.Add(a, uint32(aG))) = 1
	i2 = *(*int32)(unsafe.Add(a, _consts[9]))
	bf = i2
	goto ew
k:
	dZ = base.I32_rotl(I, int32(31))
	if int32(1)<<(uint(dZ)%32)&43 != 0 {
		goto eF
	}
	d0 = 0
eG:
	if d0 != 0 {
		goto eE
	}
	d1 = I&1 | 20
	goto eB
eF:
	d0 = base.B2i32(uint32(dZ) <= 5)
	goto eG
eC:
	m.StepsLeft = b - 1
	d4 = Fn8710(m, I)
	a = m.M
	b = m.StepsLeft
	if d4&1 == 0 {
		aH = d2
		goto e
	}
	if uint32(d4) < 2 {
		goto eH
	}
	d5 = 0
eI:
	aH = d5
	goto e
eD:
	if uint32(I) < 2 {
		goto eJ
	}
	d3 = 0
eK:
	aH = d3
	goto e
eJ:
	d3 = 6
	goto eK
eH:
	d5 = 6
	goto eI
ex:
	d7 = 1
	m.StepsLeft = b - 1
	i4 = Fn10882(m, I, bf, d7, aG)
	a = m.M
	b = m.StepsLeft
	i5 = m.G1
	if i5 == d7 {
		goto eA
	}
	d8 = i4
	goto ey
ez:
	m.G0 = aG + 16
	d9 = aH
	goto j
bz:
	ea = 15
	goto bA
bB:
	eb = cz
	goto bC
bE:
	jj = *(*int32)(unsafe.Add(a, _consts[10]))
	aI = jj
	goto bF
bG:
	ed = jk
	goto bH
bI:
	jl = m.G1
	if base.B2i32(jl == 0)|base.B2i32(d == 22) != 0 {
		goto eL
	}
	cA = aI
eM:
	jo = m.G1
	if jo == 0 {
		goto eN
	}
eO:
	cB = cA
	goto bJ
eL:
	m.StepsLeft = b - 1
	jm = Fn9994(m, 25242803, 5)
	a = m.M
	b = m.StepsLeft
	jn = m.G1
	if jn == 1 {
		e = c
		f = aI
		g = J
		h = A
		i = t
		n = q
		j = o
		k = p
		l = 22
		goto a
	}
	cA = jm
	goto eM
eN:
	*(*int32)(unsafe.Add(a, _consts[10])) = cA
	goto eO
bK:
	m.StepsLeft = b - 1
	jq = Fn10002(m, cB)
	a = m.M
	b = m.StepsLeft
	bg = jq
	goto bL
bM:
	m.StepsLeft = b - 1
	js = Fn6020(m, c, bg)
	a = m.M
	b = m.StepsLeft
	jt = m.G1
	if jt == 1 {
		e = c
		f = bg
		g = J
		h = A
		i = t
		n = q
		j = o
		k = p
		l = 23
		goto a
	}
	K = js
	goto bN
bO:
	ee = base.B2i32(K == 2)
	if K == 2 {
		aK = K
		al = J
		B = ee
		u = t
		goto h
	}
	cC = ee
	goto bP
bQ:
	ef = 0
	jw = m.G1
	if jw == 2 {
		goto eP
	}
	bh = 28480980
	bi = 25221114
	eg = ef
eQ:
	jE = m.G1
	if jE == 2 {
		goto eR
	}
	eh = ef
eS:
	jL = m.G1
	if jL == 0 {
		goto eT
	}
	bj = eg
eU:
	jN = m.G1
	if jN == 0 {
		goto eV
	}
	bk = bj
eW:
	jP = m.G1
	ei = 0
	if base.B2i32(jP == ei)|base.B2i32(eh == ei) != 0 {
		goto eX
	}
	cE = bk
eY:
	jS = m.G1
	if jS == 0 {
		goto eZ
	}
e0:
	ej = cE
e1:
	jT = m.G1
	if jT == 0 {
		goto e2
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	j3 = m.G1
	if j3 == 1 {
		e = c
		f = K
		g = J
		h = cC
		i = t
		n = q
		j = o
		k = p
		l = 24
		goto a
	}
	cG = ek
	goto bR
eP:
	jx = m.G2
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = jz - 12
	jA = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(jA)))
	jB = *(*int32)(unsafe.Add(a, uint32(cD)))
	jC = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	jD = *(*int32)(unsafe.Add(a, uint32(cD)+8))
	bh = jB
	bi = jC
	eg = jD
	goto eQ
e3:
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = 0
	jW = m.G2
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = jY + 4
	jZ = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = bh
	*(*int32)(unsafe.Add(a, uint32(cF)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(cF)+8)) = bk
	j0 = m.G2
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = j2 + 12
	ek = 0
	goto l
eR:
	jF = m.G2
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = jH - 4
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	eh = jK
	goto eS
eT:
	jM = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = jM
	goto eU
eV:
	if bj != 0 {
		ej = bj
		goto e1
	}
	m.StepsLeft = b - 1
	jO = Fn12725(m, bi)
	a = m.M
	b = m.StepsLeft
	bk = jO
	goto eW
eX:
	m.StepsLeft = b - 1
	jQ = Fn9994(m, bi, bk)
	a = m.M
	b = m.StepsLeft
	jR = m.G1
	if jR == 1 {
		goto e3
	}
	cE = jQ
	goto eY
eZ:
	*(*int32)(unsafe.Add(a, uint32(bh))) = cE
	goto e0
e2:
	ek = ej
	goto l
bS:
	m.StepsLeft = b - 1
	j5 = Fn10002(m, cG)
	a = m.M
	b = m.StepsLeft
	bl = j5
	goto bT
bU:
	m.StepsLeft = b - 1
	j7 = Fn6020(m, c, bl)
	a = m.M
	b = m.StepsLeft
	j8 = m.G1
	if j8 == 1 {
		e = c
		f = K
		g = J
		h = bl
		i = t
		n = q
		j = o
		k = p
		l = 25
		goto a
	}
	Z = j7
	goto bV
bW:
	el = base.B2i32(Z == 2)
	if Z == 2 {
		aK = K
		al = J
		B = Z
		u = el
		goto h
	}
	cH = el
	goto bX
bY:
	m.StepsLeft = b - 1
	kb = Fn540(m, Z, K, J, X)
	a = m.M
	b = m.StepsLeft
	kc = m.G1
	if kc == 1 {
		e = c
		f = K
		g = J
		h = Z
		i = cH
		n = q
		j = o
		k = p
		l = 26
		goto a
	}
	aJ = kb
	goto bZ
b0:
	ke = base.B2i32(aJ != 2)
	if aJ != 2 {
		O = aJ
		goto b
	}
	em = ke
	goto b1
b2:
	en = 0
	kg = m.G1
	if kg == 2 {
		goto e4
	}
	bm = 28480984
	bn = 25170118
	eo = en
e5:
	ko = m.G1
	if ko == 2 {
		goto e6
	}
	ep = en
e7:
	kv = m.G1
	if kv == 0 {
		goto e8
	}
	bo = eo
e9:
	kx = m.G1
	if kx == 0 {
		goto fa
	}
	bp = bo
fb:
	kz = m.G1
	eq = 0
	if base.B2i32(kz == eq)|base.B2i32(ep == eq) != 0 {
		goto fc
	}
	cJ = bp
fd:
	kC = m.G1
	if kC == 0 {
		goto fe
	}
ff:
	er = cJ
fg:
	kD = m.G1
	if kD == 0 {
		goto fh
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	kN = m.G1
	if kN == 1 {
		e = c
		f = aK
		g = al
		h = B
		i = u
		n = q
		j = o
		k = p
		l = 27
		goto a
	}
	cL = es
	goto b3
e4:
	kh = m.G2
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = kj - 12
	kk = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(kk)))
	kl = *(*int32)(unsafe.Add(a, uint32(cI)))
	km = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	kn = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	bm = kl
	bn = km
	eo = kn
	goto e5
fi:
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kF))) = 0
	kG = m.G2
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(kG))) = kI + 4
	kJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = bm
	*(*int32)(unsafe.Add(a, uint32(cK)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(cK)+8)) = bp
	kK = m.G2
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = kM + 12
	es = 0
	goto m
e6:
	kp = m.G2
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = kr - 4
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	ep = ku
	goto e7
e8:
	kw = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = kw
	goto e9
fa:
	if bo != 0 {
		er = bo
		goto fg
	}
	m.StepsLeft = b - 1
	ky = Fn12725(m, bn)
	a = m.M
	b = m.StepsLeft
	bp = ky
	goto fb
fc:
	m.StepsLeft = b - 1
	kA = Fn9994(m, bn, bp)
	a = m.M
	b = m.StepsLeft
	kB = m.G1
	if kB == 1 {
		goto fi
	}
	cJ = kA
	goto fd
fe:
	*(*int32)(unsafe.Add(a, uint32(bm))) = cJ
	goto ff
fh:
	es = er
	goto m
b4:
	m.StepsLeft = b - 1
	kP = Fn10002(m, cL)
	a = m.M
	b = m.StepsLeft
	bq = kP
	goto b5
b6:
	m.StepsLeft = b - 1
	kR = Fn6020(m, c, bq)
	a = m.M
	b = m.StepsLeft
	kS = m.G1
	if kS == 1 {
		e = c
		f = bq
		g = al
		h = B
		i = u
		n = q
		j = o
		k = p
		l = 28
		goto a
	}
	aL = kR
	goto b7
b8:
	am = al
	goto b9
ca:
	et = kT
	goto cb
cc:
	kV = m.G1
	if base.B2i32(kV == 0)|base.B2i32(d == 29) != 0 {
		goto fj
	}
	cP = aL
fk:
	lu = m.G1
	if lu == 0 {
		goto fl
	}
	bv = cP
fm:
	lw = m.G1
	if base.B2i32(lw == 0)|base.B2i32(d == 30) != 0 {
		goto fn
	}
	W = bv
fo:
	lz = m.G1
	if lz == 0 {
		goto fp
	}
	cQ = am
fq:
	lA = m.G1
	if base.B2i32(lA == 0)|base.B2i32(d == 31) != 0 {
		goto fr
	}
	cU = cQ
fs:
	if cU != 0 {
		goto ft
	}
	eL = W
fu:
	ma = m.G1
	if ma != 0 {
		goto fv
	}
	eM = eL
fw:
	L = eM
	cV = cU
	goto cd
fj:
	eu = 0
	kW = m.G1
	if kW == 2 {
		goto fx
	}
	br = 28480988
	bs = 25170117
	ev = eu
fy:
	k4 = m.G1
	if k4 == 2 {
		goto fz
	}
	ew = eu
fA:
	lb = m.G1
	if lb == 0 {
		goto fB
	}
	bt = ev
fC:
	ld = m.G1
	if ld == 0 {
		goto fD
	}
	bu = bt
fE:
	lf = m.G1
	ex = 0
	if base.B2i32(lf == ex)|base.B2i32(ew == ex) != 0 {
		goto fF
	}
	cN = bu
fG:
	li = m.G1
	if li == 0 {
		goto fH
	}
fI:
	ey = cN
fJ:
	lj = m.G1
	if lj == 0 {
		goto fK
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	lt = m.G1
	if lt == 1 {
		e = c
		f = aL
		g = am
		h = B
		i = u
		n = q
		j = o
		k = p
		l = 29
		goto a
	}
	cP = ez
	goto fk
fx:
	kX = m.G2
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kX))) = kZ - 12
	k0 = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(k0)))
	k1 = *(*int32)(unsafe.Add(a, uint32(cM)))
	k2 = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	k3 = *(*int32)(unsafe.Add(a, uint32(cM)+8))
	br = k1
	bs = k2
	ev = k3
	goto fy
fL:
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(ll))) = 0
	lm = m.G2
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(lm))) = lo + 4
	lp = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = br
	*(*int32)(unsafe.Add(a, uint32(cO)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(cO)+8)) = bu
	lq = m.G2
	lr = m.G2
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(lq))) = ls + 12
	ez = 0
	goto n
fz:
	k5 = m.G2
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k5))) = k7 - 4
	k8 = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	ew = la
	goto fA
fB:
	lc = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = lc
	goto fC
fD:
	if bt != 0 {
		ey = bt
		goto fJ
	}
	m.StepsLeft = b - 1
	le = Fn12725(m, bs)
	a = m.M
	b = m.StepsLeft
	bu = le
	goto fE
fF:
	m.StepsLeft = b - 1
	lg = Fn9994(m, bs, bu)
	a = m.M
	b = m.StepsLeft
	lh = m.G1
	if lh == 1 {
		goto fL
	}
	cN = lg
	goto fG
fH:
	*(*int32)(unsafe.Add(a, uint32(br))) = cN
	goto fI
fK:
	ez = ey
	goto n
fl:
	m.StepsLeft = b - 1
	lv = Fn10002(m, cP)
	a = m.M
	b = m.StepsLeft
	bv = lv
	goto fm
fn:
	m.StepsLeft = b - 1
	lx = Fn6020(m, c, bv)
	a = m.M
	b = m.StepsLeft
	ly = m.G1
	if ly == 1 {
		e = c
		f = bv
		g = am
		h = B
		i = u
		n = q
		j = o
		k = p
		l = 30
		goto a
	}
	W = lx
	goto fo
fp:
	eA = base.B2i32(W == 2)
	if W == 2 {
		aQ = W
		an = eA
		S = B
		C = u
		goto i
	}
	cQ = eA
	goto fq
fr:
	cR = 0
	lB = m.G1
	if lB == 2 {
		goto fM
	}
	aM = W
	aN = 15
	eB = cR
fN:
	lJ = m.G1
	if lJ == 2 {
		goto fO
	}
	eC = cR
fP:
	lQ = m.G1
	if lQ == 0 {
		goto fQ
	}
	aO = eB
	eE = cR
fR:
	lS = m.G1
	if lS == 0 {
		goto fS
	}
	bw = aN
fT:
	lU = m.G1
	eG = 0
	if base.B2i32(lU == eG)|base.B2i32(eC == eG) != 0 {
		goto fU
	}
	eI = bw
fV:
	eJ = eI
fW:
	lX = m.G1
	if lX == 0 {
		goto fX
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	l9 = m.G1
	if l9 == 1 {
		e = c
		f = W
		g = cQ
		h = B
		i = u
		n = q
		j = o
		k = p
		l = 31
		goto a
	}
	cU = eK
	goto fs
fM:
	lC = m.G2
	lD = m.G2
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	*(*int32)(unsafe.Add(a, uint32(lC))) = lE - 12
	lF = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(lF)))
	lG = *(*int32)(unsafe.Add(a, uint32(cS)))
	lH = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	lI = *(*int32)(unsafe.Add(a, uint32(cS)+8))
	aM = lG
	aN = lH
	eB = lI
	goto fN
fY:
	lY = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	*(*int32)(unsafe.Add(a, uint32(lZ))) = 0
	l2 = m.G2
	l3 = m.G2
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = l4 + 4
	l5 = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = aM
	*(*int32)(unsafe.Add(a, uint32(cT)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(cT)+8)) = aO
	l6 = m.G2
	l7 = m.G2
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = l8 + 12
	eK = 0
	goto o
fO:
	lK = m.G2
	lL = m.G2
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	*(*int32)(unsafe.Add(a, uint32(lK))) = lM - 4
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	eC = lP
	goto fP
fQ:
	lR = m.G0
	eD = lR - 16
	m.G0 = eD
	aO = eD
	eE = base.B2i32(aM&aN&1 == 0)
	goto fR
fS:
	if uint32(aM^aN) < 2 {
		goto fZ
	}
	eF = 0
f0:
	if eE == 0 {
		eJ = eF
		goto fW
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = aN
	lT = *(*int32)(unsafe.Add(a, _consts[9]))
	bw = lT
	goto fT
fZ:
	eF = 6
	goto f0
fU:
	eH = 1
	m.StepsLeft = b - 1
	lV = Fn10882(m, aM, bw, eH, aO)
	a = m.M
	b = m.StepsLeft
	lW = m.G1
	if lW == eH {
		goto fY
	}
	eI = lV
	goto fV
fX:
	m.G0 = aO + 16
	eK = eJ
	goto o
ft:
	eL = 1
	goto fu
fv:
	eM = W
	goto fw
ce:
	eN = 0
	mc = m.G1
	if mc == 2 {
		goto f1
	}
	bx = 28480992
	by = 25340984
	eO = eN
f2:
	mk = m.G1
	if mk == 2 {
		goto f3
	}
	eP = eN
f4:
	mr = m.G1
	if mr == 0 {
		goto f5
	}
	bz = eO
f6:
	mt = m.G1
	if mt == 0 {
		goto f7
	}
	bA = bz
f8:
	mv = m.G1
	eQ = 0
	if base.B2i32(mv == eQ)|base.B2i32(eP == eQ) != 0 {
		goto f9
	}
	cX = bA
ga:
	my = m.G1
	if my == 0 {
		goto gb
	}
gc:
	eR = cX
gd:
	mz = m.G1
	if mz == 0 {
		goto ge
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	mJ = m.G1
	if mJ == 1 {
		e = c
		f = L
		g = cV
		h = B
		i = u
		n = q
		j = o
		k = p
		l = 32
		goto a
	}
	cZ = eS
	goto cf
f1:
	md = m.G2
	me = m.G2
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	*(*int32)(unsafe.Add(a, uint32(md))) = mf - 12
	mg = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(mg)))
	mh = *(*int32)(unsafe.Add(a, uint32(cW)))
	mi = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	mj = *(*int32)(unsafe.Add(a, uint32(cW)+8))
	bx = mh
	by = mi
	eO = mj
	goto f2
gf:
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	*(*int32)(unsafe.Add(a, uint32(mB))) = 0
	mC = m.G2
	mD = m.G2
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	*(*int32)(unsafe.Add(a, uint32(mC))) = mE + 4
	mF = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(mF)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = bx
	*(*int32)(unsafe.Add(a, uint32(cY)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(cY)+8)) = bA
	mG = m.G2
	mH = m.G2
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	*(*int32)(unsafe.Add(a, uint32(mG))) = mI + 12
	eS = 0
	goto p
f3:
	ml = m.G2
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = mn - 4
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	eP = mq
	goto f4
f5:
	ms = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = ms
	goto f6
f7:
	if bz != 0 {
		eR = bz
		goto gd
	}
	m.StepsLeft = b - 1
	mu = Fn12725(m, by)
	a = m.M
	b = m.StepsLeft
	bA = mu
	goto f8
f9:
	m.StepsLeft = b - 1
	mw = Fn9994(m, by, bA)
	a = m.M
	b = m.StepsLeft
	mx = m.G1
	if mx == 1 {
		goto gf
	}
	cX = mw
	goto ga
gb:
	*(*int32)(unsafe.Add(a, uint32(bx))) = cX
	goto gc
ge:
	eS = eR
	goto p
cg:
	m.StepsLeft = b - 1
	mL = Fn10002(m, cZ)
	a = m.M
	b = m.StepsLeft
	bB = mL
	goto ch
ci:
	m.StepsLeft = b - 1
	mN = Fn6020(m, c, bB)
	a = m.M
	b = m.StepsLeft
	mO = m.G1
	if mO == 1 {
		e = c
		f = L
		g = bB
		h = B
		i = u
		n = q
		j = o
		k = p
		l = 33
		goto a
	}
	N = mN
	goto cj
ck:
	eT = base.B2i32(N == 2)
	if N == 2 {
		aQ = L
		an = N
		S = eT
		C = u
		goto i
	}
	c0 = eT
	goto cl
cm:
	eU = 0
	mR = m.G1
	if mR == 2 {
		goto gg
	}
	bC = 28480996
	bD = 25221136
	eV = eU
gh:
	mZ = m.G1
	if mZ == 2 {
		goto gi
	}
	eW = eU
gj:
	m6 = m.G1
	if m6 == 0 {
		goto gk
	}
	bE = eV
gl:
	m8 = m.G1
	if m8 == 0 {
		goto gm
	}
	bF = bE
gn:
	na = m.G1
	eX = 0
	if base.B2i32(na == eX)|base.B2i32(eW == eX) != 0 {
		goto gp
	}
	c2 = bF
gq:
	nd = m.G1
	if nd == 0 {
		goto gr
	}
gs:
	eY = c2
gt:
	ne = m.G1
	if ne == 0 {
		goto gu
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	no = m.G1
	if no == 1 {
		e = c
		f = L
		g = N
		h = c0
		i = u
		n = q
		j = o
		k = p
		l = 34
		goto a
	}
	c4 = eZ
	goto cn
gg:
	mS = m.G2
	mT = m.G2
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	*(*int32)(unsafe.Add(a, uint32(mS))) = mU - 12
	mV = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(mV)))
	mW = *(*int32)(unsafe.Add(a, uint32(c1)))
	mX = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	mY = *(*int32)(unsafe.Add(a, uint32(c1)+8))
	bC = mW
	bD = mX
	eV = mY
	goto gh
gv:
	nf = m.G2
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	*(*int32)(unsafe.Add(a, uint32(ng))) = 0
	nh = m.G2
	ni = m.G2
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	*(*int32)(unsafe.Add(a, uint32(nh))) = nj + 4
	nk = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(nk)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = bC
	*(*int32)(unsafe.Add(a, uint32(c3)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(c3)+8)) = bF
	nl = m.G2
	nm = m.G2
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	*(*int32)(unsafe.Add(a, uint32(nl))) = nn + 12
	eZ = 0
	goto q
gi:
	m0 = m.G2
	m1 = m.G2
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	*(*int32)(unsafe.Add(a, uint32(m0))) = m2 - 4
	m3 = m.G2
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	eW = m5
	goto gj
gk:
	m7 = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m7
	goto gl
gm:
	if bE != 0 {
		eY = bE
		goto gt
	}
	m.StepsLeft = b - 1
	m9 = Fn12725(m, bD)
	a = m.M
	b = m.StepsLeft
	bF = m9
	goto gn
gp:
	m.StepsLeft = b - 1
	nb = Fn9994(m, bD, bF)
	a = m.M
	b = m.StepsLeft
	nc = m.G1
	if nc == 1 {
		goto gv
	}
	c2 = nb
	goto gq
gr:
	*(*int32)(unsafe.Add(a, uint32(bC))) = c2
	goto gs
gu:
	eZ = eY
	goto q
co:
	m.StepsLeft = b - 1
	nq = Fn10002(m, c4)
	a = m.M
	b = m.StepsLeft
	bG = nq
	goto cp
cq:
	m.StepsLeft = b - 1
	ns = Fn6020(m, c, bG)
	a = m.M
	b = m.StepsLeft
	nt = m.G1
	if nt == 1 {
		e = c
		f = L
		g = N
		h = bG
		i = u
		n = q
		j = o
		k = p
		l = 35
		goto a
	}
	aa = ns
	goto cr
cs:
	e0 = base.B2i32(aa == 2)
	if aa == 2 {
		aQ = L
		an = N
		S = aa
		C = e0
		goto i
	}
	c5 = e0
	goto ct
cu:
	e1 = 1
	m.StepsLeft = b - 1
	nw = Fn542(m, aa, N, L, e1, X)
	a = m.M
	b = m.StepsLeft
	nx = m.G1
	if nx == e1 {
		e = c
		f = L
		g = N
		h = aa
		i = c5
		n = q
		j = o
		k = p
		l = 36
		goto a
	}
	aP = nw
	goto cv
cw:
	nz = base.B2i32(aP != 2)
	if aP != 2 {
		O = aP
		goto b
	}
	e2 = nz
	goto cx
cy:
	e3 = 0
	nB = m.G1
	if nB == 2 {
		goto gw
	}
	bH = 28481000
	bI = 25170118
	e4 = e3
gx:
	nJ = m.G1
	if nJ == 2 {
		goto gy
	}
	e5 = e3
gz:
	nQ = m.G1
	if nQ == 0 {
		goto gA
	}
	bJ = e4
gB:
	nS = m.G1
	if nS == 0 {
		goto gC
	}
	bK = bJ
gD:
	nU = m.G1
	e6 = 0
	if base.B2i32(nU == e6)|base.B2i32(e5 == e6) != 0 {
		goto gE
	}
	c7 = bK
gF:
	nX = m.G1
	if nX == 0 {
		goto gG
	}
gH:
	e7 = c7
gI:
	nY = m.G1
	if nY == 0 {
		goto gJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	n8 = m.G1
	if n8 == 1 {
		e = c
		f = aQ
		g = an
		h = S
		i = C
		n = q
		j = o
		k = p
		l = 37
		goto a
	}
	c9 = e8
	goto cz
gw:
	nC = m.G2
	nD = m.G2
	nE = *(*int32)(unsafe.Add(a, uint32(nD)))
	*(*int32)(unsafe.Add(a, uint32(nC))) = nE - 12
	nF = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(nF)))
	nG = *(*int32)(unsafe.Add(a, uint32(c6)))
	nH = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	nI = *(*int32)(unsafe.Add(a, uint32(c6)+8))
	bH = nG
	bI = nH
	e4 = nI
	goto gx
gK:
	nZ = m.G2
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	*(*int32)(unsafe.Add(a, uint32(n0))) = 0
	n1 = m.G2
	n2 = m.G2
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	*(*int32)(unsafe.Add(a, uint32(n1))) = n3 + 4
	n4 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(n4)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = bH
	*(*int32)(unsafe.Add(a, uint32(c8)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(c8)+8)) = bK
	n5 = m.G2
	n6 = m.G2
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	*(*int32)(unsafe.Add(a, uint32(n5))) = n7 + 12
	e8 = 0
	goto r
gy:
	nK = m.G2
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nK))) = nM - 4
	nN = m.G2
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	e5 = nP
	goto gz
gA:
	nR = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = nR
	goto gB
gC:
	if bJ != 0 {
		e7 = bJ
		goto gI
	}
	m.StepsLeft = b - 1
	nT = Fn12725(m, bI)
	a = m.M
	b = m.StepsLeft
	bK = nT
	goto gD
gE:
	m.StepsLeft = b - 1
	nV = Fn9994(m, bI, bK)
	a = m.M
	b = m.StepsLeft
	nW = m.G1
	if nW == 1 {
		goto gK
	}
	c7 = nV
	goto gF
gG:
	*(*int32)(unsafe.Add(a, uint32(bH))) = c7
	goto gH
gJ:
	e8 = e7
	goto r
cA:
	m.StepsLeft = b - 1
	oa = Fn10002(m, c9)
	a = m.M
	b = m.StepsLeft
	bL = oa
	goto cB
cC:
	m.StepsLeft = b - 1
	oc = Fn6020(m, c, bL)
	a = m.M
	b = m.StepsLeft
	od = m.G1
	if od == 1 {
		e = c
		f = bL
		g = an
		h = S
		i = C
		n = q
		j = o
		k = p
		l = 38
		goto a
	}
	aR = oc
	goto cD
cE:
	bM = bL
	goto cF
cG:
	if bM != 0 {
		fg = bM
		bT = aR
		bU = S
		goto cQ
	}
	aS = 2
	goto cH
cI:
	e9 = 0
	oh = m.G1
	if oh == 2 {
		goto gL
	}
	bN = 28481004
	bO = 25170117
	fa = e9
gM:
	op = m.G1
	if op == 2 {
		goto gN
	}
	fb = e9
gO:
	ow = m.G1
	if ow == 0 {
		goto gP
	}
	bP = fa
gQ:
	oy = m.G1
	if oy == 0 {
		goto gR
	}
	bQ = bP
gS:
	oA = m.G1
	fc = 0
	if base.B2i32(oA == fc)|base.B2i32(fb == fc) != 0 {
		goto gT
	}
	db = bQ
gU:
	oD = m.G1
	if oD == 0 {
		goto gV
	}
gW:
	fd = db
gX:
	oE = m.G1
	if oE == 0 {
		goto gY
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	oO = m.G1
	if oO == 1 {
		e = c
		f = aS
		g = aR
		h = S
		i = C
		n = q
		j = o
		k = p
		l = 39
		goto a
	}
	dd = fe
	goto cJ
gL:
	oi = m.G2
	oj = m.G2
	ok = *(*int32)(unsafe.Add(a, uint32(oj)))
	*(*int32)(unsafe.Add(a, uint32(oi))) = ok - 12
	ol = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(ol)))
	om = *(*int32)(unsafe.Add(a, uint32(da)))
	on = *(*int32)(unsafe.Add(a, uint32(da)+4))
	oo = *(*int32)(unsafe.Add(a, uint32(da)+8))
	bN = om
	bO = on
	fa = oo
	goto gM
gZ:
	oF = m.G2
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	*(*int32)(unsafe.Add(a, uint32(oG))) = 0
	oH = m.G2
	oI = m.G2
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	*(*int32)(unsafe.Add(a, uint32(oH))) = oJ + 4
	oK = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(oK)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = bN
	*(*int32)(unsafe.Add(a, uint32(dc)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(dc)+8)) = bQ
	oL = m.G2
	oM = m.G2
	oN = *(*int32)(unsafe.Add(a, uint32(oM)))
	*(*int32)(unsafe.Add(a, uint32(oL))) = oN + 12
	fe = 0
	goto s
gN:
	oq = m.G2
	or = m.G2
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	*(*int32)(unsafe.Add(a, uint32(oq))) = os - 4
	ot = m.G2
	ou = *(*int32)(unsafe.Add(a, uint32(ot)))
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	fb = ov
	goto gO
gP:
	ox = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = ox
	goto gQ
gR:
	if bP != 0 {
		fd = bP
		goto gX
	}
	m.StepsLeft = b - 1
	oz = Fn12725(m, bO)
	a = m.M
	b = m.StepsLeft
	bQ = oz
	goto gS
gT:
	m.StepsLeft = b - 1
	oB = Fn9994(m, bO, bQ)
	a = m.M
	b = m.StepsLeft
	oC = m.G1
	if oC == 1 {
		goto gZ
	}
	db = oB
	goto gU
gV:
	*(*int32)(unsafe.Add(a, uint32(bN))) = db
	goto gW
gY:
	fe = fd
	goto s
cK:
	m.StepsLeft = b - 1
	oQ = Fn10002(m, dd)
	a = m.M
	b = m.StepsLeft
	bR = oQ
	goto cL
cM:
	m.StepsLeft = b - 1
	oS = Fn6020(m, c, bR)
	a = m.M
	b = m.StepsLeft
	oT = m.G1
	if oT == 1 {
		e = c
		f = aS
		g = bR
		h = S
		i = C
		n = q
		j = o
		k = p
		l = 40
		goto a
	}
	bS = oS
	goto cN
cO:
	oV = base.B2i32(bS == 2)
	if bS == 2 {
		O = aS
		goto b
	}
	ff = oV
	goto cP
cR:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 3
	bV = r + 16
	goto cS
cT:
	fh = 1
	m.StepsLeft = b - 1
	oY = Fn10882(m, bT, 45, fh, bV)
	a = m.M
	b = m.StepsLeft
	oZ = m.G1
	if oZ == fh {
		e = c
		f = bV
		g = bT
		h = bU
		i = C
		n = q
		j = o
		k = p
		l = 41
		goto a
	}
	bW = oY
	goto cU
cV:
	*(*int32)(unsafe.Add(a, uint32(r))) = 15
	bX = 2
	goto cW
cX:
	fi = 1
	m.StepsLeft = b - 1
	o2 = Fn10882(m, bW, 37, fi, r)
	a = m.M
	b = m.StepsLeft
	o3 = m.G1
	if o3 == fi {
		e = c
		f = bX
		g = bW
		h = bU
		i = C
		n = q
		j = o
		k = p
		l = 42
		goto a
	}
	T = o2
	goto cY
cZ:
	o5 = base.B2i32(T == 2)
	if T == 2 {
		O = bX
		goto b
	}
	aT = 2
	de = o5
	goto c0
c1:
	fj = 0
	o7 = m.G1
	if o7 == 2 {
		goto g0
	}
	bY = 28481008
	bZ = 25340186
	fk = fj
g1:
	pf = m.G1
	if pf == 2 {
		goto g2
	}
	fl = fj
g3:
	pm = m.G1
	if pm == 0 {
		goto g4
	}
	b0 = fk
g5:
	po = m.G1
	if po == 0 {
		goto g6
	}
	b1 = b0
g7:
	pq = m.G1
	fm = 0
	if base.B2i32(pq == fm)|base.B2i32(fl == fm) != 0 {
		goto g8
	}
	dg = b1
g9:
	pt = m.G1
	if pt == 0 {
		goto ha
	}
hb:
	fn = dg
hc:
	pu = m.G1
	if pu == 0 {
		goto hd
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	pE = m.G1
	if pE == 1 {
		e = c
		f = aT
		g = T
		h = de
		i = C
		n = q
		j = o
		k = p
		l = 43
		goto a
	}
	di = fo
	goto c2
g0:
	o8 = m.G2
	o9 = m.G2
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	*(*int32)(unsafe.Add(a, uint32(o8))) = pa - 12
	pb = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(pb)))
	pc = *(*int32)(unsafe.Add(a, uint32(df)))
	pd = *(*int32)(unsafe.Add(a, uint32(df)+4))
	pe = *(*int32)(unsafe.Add(a, uint32(df)+8))
	bY = pc
	bZ = pd
	fk = pe
	goto g1
he:
	pv = m.G2
	pw = *(*int32)(unsafe.Add(a, uint32(pv)))
	*(*int32)(unsafe.Add(a, uint32(pw))) = 0
	px = m.G2
	py = m.G2
	pz = *(*int32)(unsafe.Add(a, uint32(py)))
	*(*int32)(unsafe.Add(a, uint32(px))) = pz + 4
	pA = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(pA)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = bY
	*(*int32)(unsafe.Add(a, uint32(dh)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(dh)+8)) = b1
	pB = m.G2
	pC = m.G2
	pD = *(*int32)(unsafe.Add(a, uint32(pC)))
	*(*int32)(unsafe.Add(a, uint32(pB))) = pD + 12
	fo = 0
	goto t
g2:
	pg = m.G2
	ph = m.G2
	pi = *(*int32)(unsafe.Add(a, uint32(ph)))
	*(*int32)(unsafe.Add(a, uint32(pg))) = pi - 4
	pj = m.G2
	pk = *(*int32)(unsafe.Add(a, uint32(pj)))
	pl = *(*int32)(unsafe.Add(a, uint32(pk)))
	fl = pl
	goto g3
g4:
	pn = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = pn
	goto g5
g6:
	if b0 != 0 {
		fn = b0
		goto hc
	}
	m.StepsLeft = b - 1
	pp = Fn12725(m, bZ)
	a = m.M
	b = m.StepsLeft
	b1 = pp
	goto g7
g8:
	m.StepsLeft = b - 1
	pr = Fn9994(m, bZ, b1)
	a = m.M
	b = m.StepsLeft
	ps = m.G1
	if ps == 1 {
		goto he
	}
	dg = pr
	goto g9
ha:
	*(*int32)(unsafe.Add(a, uint32(bY))) = dg
	goto hb
hd:
	fo = fn
	goto t
c3:
	m.StepsLeft = b - 1
	pG = Fn10002(m, di)
	a = m.M
	b = m.StepsLeft
	b2 = pG
	goto c4
c5:
	m.StepsLeft = b - 1
	pI = Fn6020(m, c, b2)
	a = m.M
	b = m.StepsLeft
	pJ = m.G1
	if pJ == 1 {
		e = c
		f = aT
		g = T
		h = b2
		i = C
		n = q
		j = o
		k = p
		l = 44
		goto a
	}
	ab = pI
	goto c6
c7:
	pL = base.B2i32(ab == 2)
	if ab == 2 {
		O = aT
		goto b
	}
	ao = 2
	dj = pL
	goto c8
c9:
	fp = 0
	pN = m.G1
	if pN == 2 {
		goto hf
	}
	b3 = 28481012
	b4 = 25221136
	fq = fp
hg:
	pV = m.G1
	if pV == 2 {
		goto hh
	}
	fr = fp
hi:
	p2 = m.G1
	if p2 == 0 {
		goto hj
	}
	b5 = fq
hk:
	p4 = m.G1
	if p4 == 0 {
		goto hl
	}
	b6 = b5
hm:
	p6 = m.G1
	fs = 0
	if base.B2i32(p6 == fs)|base.B2i32(fr == fs) != 0 {
		goto hn
	}
	dl = b6
ho:
	p9 = m.G1
	if p9 == 0 {
		goto hp
	}
hq:
	ft = dl
hr:
	qa = m.G1
	if qa == 0 {
		goto hs
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	qk = m.G1
	if qk == 1 {
		e = c
		f = ao
		g = T
		h = ab
		i = dj
		n = q
		j = o
		k = p
		l = 45
		goto a
	}
	dn = fu
	goto da
hf:
	pO = m.G2
	pP = m.G2
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)))
	*(*int32)(unsafe.Add(a, uint32(pO))) = pQ - 12
	pR = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(pR)))
	pS = *(*int32)(unsafe.Add(a, uint32(dk)))
	pT = *(*int32)(unsafe.Add(a, uint32(dk)+4))
	pU = *(*int32)(unsafe.Add(a, uint32(dk)+8))
	b3 = pS
	b4 = pT
	fq = pU
	goto hg
ht:
	qb = m.G2
	qc = *(*int32)(unsafe.Add(a, uint32(qb)))
	*(*int32)(unsafe.Add(a, uint32(qc))) = 0
	qd = m.G2
	qe = m.G2
	qf = *(*int32)(unsafe.Add(a, uint32(qe)))
	*(*int32)(unsafe.Add(a, uint32(qd))) = qf + 4
	qg = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(qg)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = b3
	*(*int32)(unsafe.Add(a, uint32(dm)+4)) = b4
	*(*int32)(unsafe.Add(a, uint32(dm)+8)) = b6
	qh = m.G2
	qi = m.G2
	qj = *(*int32)(unsafe.Add(a, uint32(qi)))
	*(*int32)(unsafe.Add(a, uint32(qh))) = qj + 12
	fu = 0
	goto u
hh:
	pW = m.G2
	pX = m.G2
	pY = *(*int32)(unsafe.Add(a, uint32(pX)))
	*(*int32)(unsafe.Add(a, uint32(pW))) = pY - 4
	pZ = m.G2
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)))
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)))
	fr = p1
	goto hi
hj:
	p3 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = p3
	goto hk
hl:
	if b5 != 0 {
		ft = b5
		goto hr
	}
	m.StepsLeft = b - 1
	p5 = Fn12725(m, b4)
	a = m.M
	b = m.StepsLeft
	b6 = p5
	goto hm
hn:
	m.StepsLeft = b - 1
	p7 = Fn9994(m, b4, b6)
	a = m.M
	b = m.StepsLeft
	p8 = m.G1
	if p8 == 1 {
		goto ht
	}
	dl = p7
	goto ho
hp:
	*(*int32)(unsafe.Add(a, uint32(b3))) = dl
	goto hq
hs:
	fu = ft
	goto u
db:
	m.StepsLeft = b - 1
	qm = Fn10002(m, dn)
	a = m.M
	b = m.StepsLeft
	b7 = qm
	goto dc
dd:
	m.StepsLeft = b - 1
	qo = Fn6020(m, c, b7)
	a = m.M
	b = m.StepsLeft
	qp = m.G1
	if qp == 1 {
		e = c
		f = ao
		g = T
		h = ab
		i = b7
		n = q
		j = o
		k = p
		l = 46
		goto a
	}
	b8 = qo
	goto de
df:
	m.StepsLeft = b - 1
	qs = Fn542(m, b8, ab, T, 3, X)
	a = m.M
	b = m.StepsLeft
	qt = m.G1
	if qt == 1 {
		e = b8
		f = ao
		g = T
		h = ab
		i = b7
		n = q
		j = o
		k = p
		l = 47
		goto a
	}
	fv = qs
	goto dg
dh:
	m.G0 = r + 48
	m.StepsLeft = b
	return O
}
func Fn1050(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aR, bW, bX, bY, bZ, b0, aS, b1, b2, d, aT, b3, b4, b5, b6, b7 int32
	var b8, b9, e, ca, cb, aU, h, cc, cd, i, ce, aV, cf, aW, cg, ch int32
	var ao, ci, j, cj, aX, ck, cl, k, cm, aY, cn, co, aZ, cp, ap, cq int32
	var l, cr, cs, a0, ct, cu, n, cv, a1, cw, cx, cy, aq, cz, o, cA int32
	var cB, a2, cC, cD, p, cE, a3, cF, cG, cH, ar, cI, q, cJ, cK, a4 int32
	var cL, cM, r, cN, a5, cO, cP, cQ, as, cR, s, cS, cT, a6, cU, cV int32
	var t, cW, a7, cX, cY, cZ, at, c0, u, c1, c2, a8, c3, c4, v, c5 int32
	var a9, c6, c7, c8, au, c9, w, da, db, ba, dc, dd, x, de, bb, df int32
	var bc, dg, dh, av, di, y, dj, dk, bd, dl, dm, z, dn, be, do, dp int32
	var dq, aw, dr, A, ds, dt, bf, du, dv, B, dw, bg, dx, dy, dz, ax int32
	var dA, C, dB, dC, bh, dD, dE, D, dF, bi, dG, dH, dI, ay, dJ, E int32
	var dK, dL, bj, dM, dN, F, dO, bk, dP, dQ, dR, az, dS, G, dT, dU int32
	var bl, dV, dW, H, dX, bm, dY, dZ, d0, aA, d1, I, d2, d3, bn, d4 int32
	var d5, J, d6, bo, d7, d8, d9, aB, ea, K, eb, ec, bp, ed, ee, L int32
	var ef, bq, eg, eh, ei, aC, ej, N, ek, el, br, em, en, O, eo, bs int32
	var ep, eq, er, aD, es, P, et, eu, bt, ev, ew, Q, ex, bu, ey, ez int32
	var eA, aE, eB, R, eC, eD, bv, eE, eF, S, eG, bw, eH, eI, eJ, aF int32
	var eK, T, eL, eM, bx, eN, eO, U, eP, by, eQ, eR, eS, aG, eT, V int32
	var eU, eV, bz, eW, eX, W, eY, bA, eZ, e0, e1, aH, e2, X, e3, e4 int32
	var bB, e5, e6, Y, e7, bC, e8, e9, fa, aI, fb, Z, fc, fd, bD, fe int32
	var ff, aa, fg, bE, fh, fi, fj, aJ, fk, ab, fl, fm, bF, fn, fo, ac int32
	var fp, bG, fq, fr, fs, aK, ft, ad, fu, fv, bH, fw, fx, ae, fy, bI int32
	var fz, fA, fB, aL, fC, af, fD, fE, bJ, fF, fG, ag, fH, bK, fI, fJ int32
	var fK, aM, fL, ah, fM, fN, bL, fO, fP, ai, fQ, bM, fR, fS, fT, aN int32
	var fU, aj, fV, fW, bN, fX, fY, ak, fZ, bO, f0, f1, f2, aO, f3, al int32
	var f4, f5, am, f6, f7, f8, f9, ga, gb, gc, bP, gd, ge, aP, an, gf int32
	var gg, gh, gi, gj, gk, gl, bQ, gm, gn, bR, gp, bS, gq, gr, gs, gt int32
	var gu, gv, gw, gx, bT, gy, gz, gA, gB, gC, aQ, gD, gE, bU, c, gF int32
	var f, g, gG, gH, gI, gJ, gK, gL, bV, gM, gN, gO int32
	aR = 0
	bW = m.G1
	if bW == 2 {
		goto c
	}
	d = l0
	aT = aR
d:
	b3 = m.G1
	if b3 == 2 {
		goto e
	}
	e = aR
f:
	ca = m.G1
	if ca == 0 {
		goto g
	}
	h = aT
h:
	cc = m.G1
	if cc == 0 {
		goto i
	}
	i = d
j:
	ce = m.G1
	if i != 0 {
		goto k
	}
	aV = 1
l:
	if aV != 0 {
		goto m
	}
	j = i
n:
	cj = m.G1
	if cj == 0 {
		goto o
	}
	aX = j
p:
	ck = m.G1
	if ck == 0 {
		goto q
	}
	k = aX
r:
	cm = m.G1
	if k != 0 {
		goto s
	}
	aY = 1
t:
	if aY != 0 {
		goto u
	}
	l = k
v:
	cr = m.G1
	if cr == 0 {
		goto w
	}
	a0 = l
x:
	ct = m.G1
	if ct == 0 {
		goto y
	}
	n = a0
z:
	cv = m.G1
	if n != 0 {
		goto A
	}
	a1 = 1
B:
	if a1 != 0 {
		goto C
	}
	o = n
D:
	cA = m.G1
	if cA == 0 {
		goto E
	}
	a2 = o
F:
	cC = m.G1
	if cC == 0 {
		goto G
	}
	p = a2
H:
	cE = m.G1
	if p != 0 {
		goto I
	}
	a3 = 1
J:
	if a3 != 0 {
		goto K
	}
	q = p
L:
	cJ = m.G1
	if cJ == 0 {
		goto M
	}
	a4 = q
N:
	cL = m.G1
	if cL == 0 {
		goto O
	}
	r = a4
P:
	cN = m.G1
	if r != 0 {
		goto Q
	}
	a5 = 1
R:
	if a5 != 0 {
		goto S
	}
	s = r
T:
	cS = m.G1
	if cS == 0 {
		goto U
	}
	a6 = s
V:
	cU = m.G1
	if cU == 0 {
		goto W
	}
	t = a6
X:
	cW = m.G1
	if t != 0 {
		goto Y
	}
	a7 = 1
Z:
	if a7 != 0 {
		goto aa
	}
	u = t
ab:
	c1 = m.G1
	if c1 == 0 {
		goto ac
	}
	a8 = u
ad:
	c3 = m.G1
	if c3 == 0 {
		goto ae
	}
	v = a8
af:
	c5 = m.G1
	if v != 0 {
		goto ag
	}
	a9 = 1
ah:
	if a9 != 0 {
		goto ai
	}
	w = v
aj:
	da = m.G1
	if da == 0 {
		goto ak
	}
	ba = w
al:
	dc = m.G1
	if dc == 0 {
		goto am
	}
	x = ba
an:
	de = m.G1
	if x != 0 {
		goto ao
	}
	bb = 1
ap:
	if bb != 0 {
		goto aq
	}
	y = x
ar:
	dj = m.G1
	if dj == 0 {
		goto as
	}
	bd = y
at:
	dl = m.G1
	if dl == 0 {
		goto au
	}
	z = bd
av:
	dn = m.G1
	if z != 0 {
		goto aw
	}
	be = 1
ax:
	if be != 0 {
		goto ay
	}
	A = z
az:
	ds = m.G1
	if ds == 0 {
		goto aA
	}
	bf = A
aB:
	du = m.G1
	if du == 0 {
		goto aC
	}
	B = bf
aD:
	dw = m.G1
	if B != 0 {
		goto aE
	}
	bg = 1
aF:
	if bg != 0 {
		goto aG
	}
	C = B
aH:
	dB = m.G1
	if dB == 0 {
		goto aI
	}
	bh = C
aJ:
	dD = m.G1
	if dD == 0 {
		goto aK
	}
	D = bh
aL:
	dF = m.G1
	if D != 0 {
		goto aM
	}
	bi = 1
aN:
	if bi != 0 {
		goto aO
	}
	E = D
aP:
	dK = m.G1
	if dK == 0 {
		goto aQ
	}
	bj = E
aR:
	dM = m.G1
	if dM == 0 {
		goto aS
	}
	F = bj
aT:
	dO = m.G1
	if F != 0 {
		goto aU
	}
	bk = 1
aV:
	if bk != 0 {
		goto aW
	}
	G = F
aX:
	dT = m.G1
	if dT == 0 {
		goto aY
	}
	bl = G
aZ:
	dV = m.G1
	if dV == 0 {
		goto a0
	}
	H = bl
a1:
	dX = m.G1
	if H != 0 {
		goto a2
	}
	bm = 1
a3:
	if bm != 0 {
		goto a4
	}
	I = H
a5:
	d2 = m.G1
	if d2 == 0 {
		goto a6
	}
	bn = I
a7:
	d4 = m.G1
	if d4 == 0 {
		goto a8
	}
	J = bn
a9:
	d6 = m.G1
	if J != 0 {
		goto ba
	}
	bo = 1
bb:
	if bo != 0 {
		goto bc
	}
	K = J
bd:
	eb = m.G1
	if eb == 0 {
		goto be
	}
	bp = K
bf:
	ed = m.G1
	if ed == 0 {
		goto bg
	}
	L = bp
bh:
	ef = m.G1
	if L != 0 {
		goto bi
	}
	bq = 1
bj:
	if bq != 0 {
		goto bk
	}
	N = L
bl:
	ek = m.G1
	if ek == 0 {
		goto bm
	}
	br = N
bn:
	em = m.G1
	if em == 0 {
		goto bo
	}
	O = br
bp:
	eo = m.G1
	if O != 0 {
		goto bq
	}
	bs = 1
br:
	if bs != 0 {
		goto bs
	}
	P = O
bt:
	et = m.G1
	if et == 0 {
		goto bu
	}
	bt = P
bv:
	ev = m.G1
	if ev == 0 {
		goto bw
	}
	Q = bt
bx:
	ex = m.G1
	if Q != 0 {
		goto by
	}
	bu = 1
bz:
	if bu != 0 {
		goto bA
	}
	R = Q
bB:
	eC = m.G1
	if eC == 0 {
		goto bC
	}
	bv = R
bD:
	eE = m.G1
	if eE == 0 {
		goto bE
	}
	S = bv
bF:
	eG = m.G1
	if S != 0 {
		goto bG
	}
	bw = 1
bH:
	if bw != 0 {
		goto bI
	}
	T = S
bJ:
	eL = m.G1
	if eL == 0 {
		goto bK
	}
	bx = T
bL:
	eN = m.G1
	if eN == 0 {
		goto bM
	}
	U = bx
bN:
	eP = m.G1
	if U != 0 {
		goto bO
	}
	by = 1
bP:
	if by != 0 {
		goto bQ
	}
	V = U
bR:
	eU = m.G1
	if eU == 0 {
		goto bS
	}
	bz = V
bT:
	eW = m.G1
	if eW == 0 {
		goto bU
	}
	W = bz
bV:
	eY = m.G1
	if W != 0 {
		goto bW
	}
	bA = 1
bX:
	if bA != 0 {
		goto bY
	}
	X = W
bZ:
	e3 = m.G1
	if e3 == 0 {
		goto b0
	}
	bB = X
b1:
	e5 = m.G1
	if e5 == 0 {
		goto b2
	}
	Y = bB
b3:
	e7 = m.G1
	if Y != 0 {
		goto b4
	}
	bC = 1
b5:
	if bC != 0 {
		goto b6
	}
	Z = Y
b7:
	fc = m.G1
	if fc == 0 {
		goto b8
	}
	bD = Z
b9:
	fe = m.G1
	if fe == 0 {
		goto ca
	}
	aa = bD
cb:
	fg = m.G1
	if aa != 0 {
		goto cc
	}
	bE = 1
cd:
	if bE != 0 {
		goto ce
	}
	ab = aa
cf:
	fl = m.G1
	if fl == 0 {
		goto cg
	}
	bF = ab
ch:
	fn = m.G1
	if fn == 0 {
		goto ci
	}
	ac = bF
cj:
	fp = m.G1
	if ac != 0 {
		goto ck
	}
	bG = 1
cl:
	if bG != 0 {
		goto cm
	}
	ad = ac
cn:
	fu = m.G1
	if fu == 0 {
		goto co
	}
	bH = ad
cp:
	fw = m.G1
	if fw == 0 {
		goto cq
	}
	ae = bH
cr:
	fy = m.G1
	if ae != 0 {
		goto cs
	}
	bI = 1
ct:
	if bI != 0 {
		goto cu
	}
	af = ae
cv:
	fD = m.G1
	if fD == 0 {
		goto cw
	}
	bJ = af
cx:
	fF = m.G1
	if fF == 0 {
		goto cy
	}
	ag = bJ
cz:
	fH = m.G1
	if ag != 0 {
		goto cA
	}
	bK = 1
cB:
	if bK != 0 {
		goto cC
	}
	ah = ag
cD:
	fM = m.G1
	if fM == 0 {
		goto cE
	}
	bL = ah
cF:
	fO = m.G1
	if fO == 0 {
		goto cG
	}
	ai = bL
cH:
	fQ = m.G1
	if ai != 0 {
		goto cI
	}
	bM = 1
cJ:
	if bM != 0 {
		goto cK
	}
	aj = ai
cL:
	fV = m.G1
	if fV == 0 {
		goto cM
	}
	bN = aj
cN:
	fX = m.G1
	if fX == 0 {
		goto cO
	}
	ak = bN
cP:
	fZ = m.G1
	if ak != 0 {
		goto cQ
	}
	bO = 1
cR:
	if bO != 0 {
		goto cS
	}
	al = ak
cT:
	f4 = m.G1
	if f4 == 0 {
		goto cU
	}
	am = al
cV:
	f6 = m.G1
	if f6 == 0 {
		goto cW
	}
cX:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(e == 27) != 0 {
		goto cY
	}
cZ:
	gC = m.G1
	if gC == 0 {
		goto c0
	}
	aQ = am
c1:
	gD = m.G1
	if gD != 0 {
		goto c2
	}
	m.StepsLeft = b - 1
	gE = Fn10002(m, aQ)
	a = m.M
	b = m.StepsLeft
	bU = gE
c3:
	c = bU
a:
	gF = m.G1
	if gF == 0 {
		goto c4
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 8
	b0 = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(aS)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	d = b1
	aT = b2
	goto d
b:
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = g
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK + 4
	gL = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = f
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = h
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + 8
	m.StepsLeft = b
	return 0
e:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	e = b9
	goto f
g:
	cb = m.G0
	aU = cb - 16
	m.G0 = aU
	h = aU
	goto h
i:
	switch d {
	case 0:
	case 1:
		aX = d
		goto p
	case 2:
		a0 = d
		goto x
	case 3:
		a2 = d
		goto F
	case 4:
		a4 = d
		goto N
	case 5:
		a6 = d
		goto V
	case 6:
		a8 = d
		goto ad
	case 7:
		ba = d
		goto al
	case 8:
		bd = d
		goto at
	case 9:
		bf = d
		goto aB
	case 10:
		bh = d
		goto aJ
	case 11:
		bj = d
		goto aR
	case 12:
		bl = d
		goto aZ
	case 13:
		bn = d
		goto a7
	case 14:
		bp = d
		goto bf
	case 15:
		br = d
		goto bn
	default:
		am = d
		goto cV
	case 17:
		bt = d
		goto bv
	case 18:
		bv = d
		goto bD
	case 19:
		bx = d
		goto bL
	case 20:
		bz = d
		goto bT
	case 21:
		bB = d
		goto b1
	case 22:
		bD = d
		goto b9
	case 26:
		bF = d
		goto ch
	case 27:
		bH = d
		goto cp
	case 28:
		bJ = d
		goto cx
	case 29:
		bN = d
		goto cN
	case 30:
		bL = d
		goto cF
	}
	cd = *(*int32)(unsafe.Add(a, _consts[11]))
	i = cd
	goto j
k:
	aV = ce
	goto l
m:
	cf = m.G1
	aW = 0
	if base.B2i32(cf == aW)|base.B2i32(e == aW) != 0 {
		goto c5
	}
	ao = i
c6:
	ci = m.G1
	if ci == 0 {
		goto c7
	}
c8:
	j = ao
	goto n
c5:
	m.StepsLeft = b - 1
	cg = Fn9994(m, 25320560, 6)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		f = i
		g = 0
		goto b
	}
	ao = cg
	goto c6
c7:
	*(*int32)(unsafe.Add(a, _consts[11])) = ao
	goto c8
o:
	if j&1 == 0 {
		aQ = j
		goto c1
	}
	c = j<<8 | 14
	goto a
q:
	cl = *(*int32)(unsafe.Add(a, _consts[12]))
	k = cl
	goto r
s:
	aY = cm
	goto t
u:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(e == 1) != 0 {
		goto c9
	}
	ap = k
da:
	cq = m.G1
	if cq == 0 {
		goto db
	}
dc:
	l = ap
	goto v
c9:
	m.StepsLeft = b - 1
	co = Fn9994(m, 25308015, 8)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	cp = m.G1
	if cp == aZ {
		f = k
		g = aZ
		goto b
	}
	ap = co
	goto da
db:
	*(*int32)(unsafe.Add(a, _consts[12])) = ap
	goto dc
w:
	if l&1 != 0 {
		c = l<<8 | 14
		goto a
	}
	m.StepsLeft = b - 1
	cs = Fn10002(m, l)
	a = m.M
	b = m.StepsLeft
	c = cs
	goto a
y:
	cu = *(*int32)(unsafe.Add(a, _consts[13]))
	n = cu
	goto z
A:
	a1 = cv
	goto B
C:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(e == 2) != 0 {
		goto dd
	}
	aq = n
de:
	cz = m.G1
	if cz == 0 {
		goto df
	}
dg:
	o = aq
	goto D
dd:
	m.StepsLeft = b - 1
	cx = Fn9994(m, 25308872, 7)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		f = n
		g = 2
		goto b
	}
	aq = cx
	goto de
df:
	*(*int32)(unsafe.Add(a, _consts[13])) = aq
	goto dg
E:
	if o&1 != 0 {
		c = o<<8 | 14
		goto a
	}
	m.StepsLeft = b - 1
	cB = Fn10002(m, o)
	a = m.M
	b = m.StepsLeft
	c = cB
	goto a
G:
	cD = *(*int32)(unsafe.Add(a, _consts[14]))
	p = cD
	goto H
I:
	a3 = cE
	goto J
K:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(e == 3) != 0 {
		goto dh
	}
	ar = p
di:
	cI = m.G1
	if cI == 0 {
		goto dj
	}
dk:
	q = ar
	goto L
dh:
	m.StepsLeft = b - 1
	cG = Fn9994(m, 25321037, 8)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		f = p
		g = 3
		goto b
	}
	ar = cG
	goto di
dj:
	*(*int32)(unsafe.Add(a, _consts[14])) = ar
	goto dk
M:
	if q&1 != 0 {
		c = q<<8 | 14
		goto a
	}
	m.StepsLeft = b - 1
	cK = Fn10002(m, q)
	a = m.M
	b = m.StepsLeft
	c = cK
	goto a
O:
	cM = *(*int32)(unsafe.Add(a, _consts[15]))
	r = cM
	goto P
Q:
	a5 = cN
	goto R
S:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(e == 4) != 0 {
		goto dl
	}
	as = r
dm:
	cR = m.G1
	if cR == 0 {
		goto dn
	}
do:
	s = as
	goto T
dl:
	m.StepsLeft = b - 1
	cP = Fn9994(m, 25308031, 7)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		f = r
		g = 4
		goto b
	}
	as = cP
	goto dm
dn:
	*(*int32)(unsafe.Add(a, _consts[15])) = as
	goto do
U:
	if s&1 != 0 {
		c = s<<8 | 14
		goto a
	}
	m.StepsLeft = b - 1
	cT = Fn10002(m, s)
	a = m.M
	b = m.StepsLeft
	c = cT
	goto a
W:
	cV = *(*int32)(unsafe.Add(a, _consts[16]))
	t = cV
	goto X
Y:
	a7 = cW
	goto Z
aa:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(e == 5) != 0 {
		goto dp
	}
	at = t
dq:
	c0 = m.G1
	if c0 == 0 {
		goto dr
	}
ds:
	u = at
	goto ab
dp:
	m.StepsLeft = b - 1
	cY = Fn9994(m, 25318409, 8)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		f = t
		g = 5
		goto b
	}
	at = cY
	goto dq
dr:
	*(*int32)(unsafe.Add(a, _consts[16])) = at
	goto ds
ac:
	if u&1 != 0 {
		c = u<<8 | 14
		goto a
	}
	m.StepsLeft = b - 1
	c2 = Fn10002(m, u)
	a = m.M
	b = m.StepsLeft
	c = c2
	goto a
ae:
	c4 = *(*int32)(unsafe.Add(a, _consts[17]))
	v = c4
	goto af
ag:
	a9 = c5
	goto ah
ai:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(e == 6) != 0 {
		goto dt
	}
	au = v
du:
	c9 = m.G1
	if c9 == 0 {
		goto dv
	}
dw:
	w = au
	goto aj
dt:
	m.StepsLeft = b - 1
	c7 = Fn9994(m, 25313099, 8)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		f = v
		g = 6
		goto b
	}
	au = c7
	goto du
dv:
	*(*int32)(unsafe.Add(a, _consts[17])) = au
	goto dw
ak:
	if w&1 != 0 {
		c = w<<8 | 14
		goto a
	}
	m.StepsLeft = b - 1
	db = Fn10002(m, w)
	a = m.M
	b = m.StepsLeft
	c = db
	goto a
am:
	dd = *(*int32)(unsafe.Add(a, _consts[18]))
	x = dd
	goto an
ao:
	bb = de
	goto ap
aq:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(e == 7) != 0 {
		goto dx
	}
	av = x
dy:
	di = m.G1
	if di == 0 {
		goto dz
	}
dA:
	y = av
	goto ar
dx:
	bc = 7
	m.StepsLeft = b - 1
	dg = Fn9994(m, 25304625, bc)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		f = x
		g = bc
		goto b
	}
	av = dg
	goto dy
dz:
	*(*int32)(unsafe.Add(a, _consts[18])) = av
	goto dA
as:
	if y&1 != 0 {
		c = y<<8 | 14
		goto a
	}
	m.StepsLeft = b - 1
	dk = Fn10002(m, y)
	a = m.M
	b = m.StepsLeft
	c = dk
	goto a
au:
	dm = *(*int32)(unsafe.Add(a, _consts[19]))
	z = dm
	goto av
aw:
	be = dn
	goto ax
ay:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(e == 8) != 0 {
		goto dB
	}
	aw = z
dC:
	dr = m.G1
	if dr == 0 {
		goto dD
	}
dE:
	A = aw
	goto az
dB:
	m.StepsLeft = b - 1
	dp = Fn9994(m, 25317997, 6)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		f = z
		g = 8
		goto b
	}
	aw = dp
	goto dC
dD:
	*(*int32)(unsafe.Add(a, _consts[19])) = aw
	goto dE
aA:
	if A&1 != 0 {
		c = A<<8 | 14
		goto a
	}
	m.StepsLeft = b - 1
	dt = Fn10002(m, A)
	a = m.M
	b = m.StepsLeft
	c = dt
	goto a
aC:
	dv = *(*int32)(unsafe.Add(a, _consts[20]))
	B = dv
	goto aD
aE:
	bg = dw
	goto aF
aG:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(e == 9) != 0 {
		goto dF
	}
	ax = B
dG:
	dA = m.G1
	if dA == 0 {
		goto dH
	}
dI:
	C = ax
	goto aH
dF:
	m.StepsLeft = b - 1
	dy = Fn9994(m, 25307891, 8)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		f = B
		g = 9
		goto b
	}
	ax = dy
	goto dG
dH:
	*(*int32)(unsafe.Add(a, _consts[20])) = ax
	goto dI
aI:
	if C&1 != 0 {
		c = C<<8 | 14
		goto a
	}
	m.StepsLeft = b - 1
	dC = Fn10002(m, C)
	a = m.M
	b = m.StepsLeft
	c = dC
	goto a
aK:
	dE = *(*int32)(unsafe.Add(a, _consts[21]))
	D = dE
	goto aL
aM:
	bi = dF
	goto aN
aO:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(e == 10) != 0 {
		goto dJ
	}
	ay = D
dK:
	dJ = m.G1
	if dJ == 0 {
		goto dL
	}
dM:
	E = ay
	goto aP
dJ:
	m.StepsLeft = b - 1
	dH = Fn9994(m, 25315939, 8)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		f = D
		g = 10
		goto b
	}
	ay = dH
	goto dK
dL:
	*(*int32)(unsafe.Add(a, _consts[21])) = ay
	goto dM
aQ:
	if E&1 != 0 {
		c = E<<8 | 14
		goto a
	}
	m.StepsLeft = b - 1
	dL = Fn10002(m, E)
	a = m.M
	b = m.StepsLeft
	c = dL
	goto a
aS:
	dN = *(*int32)(unsafe.Add(a, _consts[22]))
	F = dN
	goto aT
aU:
	bk = dO
	goto aV
aW:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(e == 11) != 0 {
		goto dN
	}
	az = F
dO:
	dS = m.G1
	if dS == 0 {
		goto dP
	}
dQ:
	G = az
	goto aX
dN:
	m.StepsLeft = b - 1
	dQ = Fn9994(m, 25321114, 6)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		f = F
		g = 11
		goto b
	}
	az = dQ
	goto dO
dP:
	*(*int32)(unsafe.Add(a, _consts[22])) = az
	goto dQ
aY:
	if G&1 != 0 {
		c = G<<8 | 14
		goto a
	}
	m.StepsLeft = b - 1
	dU = Fn10002(m, G)
	a = m.M
	b = m.StepsLeft
	c = dU
	goto a
a0:
	dW = *(*int32)(unsafe.Add(a, _consts[23]))
	H = dW
	goto a1
a2:
	bm = dX
	goto a3
a4:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(e == 12) != 0 {
		goto dR
	}
	aA = H
dS:
	d1 = m.G1
	if d1 == 0 {
		goto dT
	}
dU:
	I = aA
	goto a5
dR:
	m.StepsLeft = b - 1
	dZ = Fn9994(m, 25328505, 6)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		f = H
		g = 12
		goto b
	}
	aA = dZ
	goto dS
dT:
	*(*int32)(unsafe.Add(a, _consts[23])) = aA
	goto dU
a6:
	if I&1 != 0 {
		c = I<<8 | 14
		goto a
	}
	m.StepsLeft = b - 1
	d3 = Fn10002(m, I)
	a = m.M
	b = m.StepsLeft
	c = d3
	goto a
a8:
	d5 = *(*int32)(unsafe.Add(a, _consts[24]))
	J = d5
	goto a9
ba:
	bo = d6
	goto bb
bc:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(e == 13) != 0 {
		goto dV
	}
	aB = J
dW:
	ea = m.G1
	if ea == 0 {
		goto dX
	}
dY:
	K = aB
	goto bd
dV:
	m.StepsLeft = b - 1
	d8 = Fn9994(m, 25318029, 7)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		f = J
		g = 13
		goto b
	}
	aB = d8
	goto dW
dX:
	*(*int32)(unsafe.Add(a, _consts[24])) = aB
	goto dY
be:
	if K&1 != 0 {
		c = K<<8 | 14
		goto a
	}
	m.StepsLeft = b - 1
	ec = Fn10002(m, K)
	a = m.M
	b = m.StepsLeft
	c = ec
	goto a
bg:
	ee = *(*int32)(unsafe.Add(a, _consts[25]))
	L = ee
	goto bh
bi:
	bq = ef
	goto bj
bk:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(e == 14) != 0 {
		goto dZ
	}
	aC = L
d0:
	ej = m.G1
	if ej == 0 {
		goto d1
	}
d2:
	N = aC
	goto bl
dZ:
	m.StepsLeft = b - 1
	eh = Fn9994(m, 25304915, 9)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		f = L
		g = 14
		goto b
	}
	aC = eh
	goto d0
d1:
	*(*int32)(unsafe.Add(a, _consts[25])) = aC
	goto d2
bm:
	if N&1 != 0 {
		c = N<<8 | 14
		goto a
	}
	m.StepsLeft = b - 1
	el = Fn10002(m, N)
	a = m.M
	b = m.StepsLeft
	c = el
	goto a
bo:
	en = *(*int32)(unsafe.Add(a, _consts[26]))
	O = en
	goto bp
bq:
	bs = eo
	goto br
bs:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(e == 15) != 0 {
		goto d3
	}
	aD = O
d4:
	es = m.G1
	if es == 0 {
		goto d5
	}
d6:
	P = aD
	goto bt
d3:
	m.StepsLeft = b - 1
	eq = Fn9994(m, 25317263, 10)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		f = O
		g = 15
		goto b
	}
	aD = eq
	goto d4
d5:
	*(*int32)(unsafe.Add(a, _consts[26])) = aD
	goto d6
bu:
	if P&1 != 0 {
		c = P<<8 | 14
		goto a
	}
	m.StepsLeft = b - 1
	eu = Fn10002(m, P)
	a = m.M
	b = m.StepsLeft
	c = eu
	goto a
bw:
	ew = *(*int32)(unsafe.Add(a, _consts[27]))
	Q = ew
	goto bx
by:
	bu = ex
	goto bz
bA:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(e == 16) != 0 {
		goto d7
	}
	aE = Q
d8:
	eB = m.G1
	if eB == 0 {
		goto d9
	}
ea:
	R = aE
	goto bB
d7:
	m.StepsLeft = b - 1
	ez = Fn9994(m, 25316537, 5)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		f = Q
		g = 16
		goto b
	}
	aE = ez
	goto d8
d9:
	*(*int32)(unsafe.Add(a, _consts[27])) = aE
	goto ea
bC:
	if R&1 != 0 {
		c = R<<8 | 14
		goto a
	}
	m.StepsLeft = b - 1
	eD = Fn10002(m, R)
	a = m.M
	b = m.StepsLeft
	c = eD
	goto a
bE:
	eF = *(*int32)(unsafe.Add(a, _consts[28]))
	S = eF
	goto bF
bG:
	bw = eG
	goto bH
bI:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(e == 17) != 0 {
		goto eb
	}
	aF = S
ec:
	eK = m.G1
	if eK == 0 {
		goto ed
	}
ee:
	T = aF
	goto bJ
eb:
	m.StepsLeft = b - 1
	eI = Fn9994(m, 25319795, 6)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		f = S
		g = 17
		goto b
	}
	aF = eI
	goto ec
ed:
	*(*int32)(unsafe.Add(a, _consts[28])) = aF
	goto ee
bK:
	if T&1 != 0 {
		c = T<<8 | 14
		goto a
	}
	m.StepsLeft = b - 1
	eM = Fn10002(m, T)
	a = m.M
	b = m.StepsLeft
	c = eM
	goto a
bM:
	eO = *(*int32)(unsafe.Add(a, _consts[29]))
	U = eO
	goto bN
bO:
	by = eP
	goto bP
bQ:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(e == 18) != 0 {
		goto ef
	}
	aG = U
eg:
	eT = m.G1
	if eT == 0 {
		goto eh
	}
ei:
	V = aG
	goto bR
ef:
	m.StepsLeft = b - 1
	eR = Fn9994(m, 25320164, 7)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		f = U
		g = 18
		goto b
	}
	aG = eR
	goto eg
eh:
	*(*int32)(unsafe.Add(a, _consts[29])) = aG
	goto ei
bS:
	if V&1 != 0 {
		c = V<<8 | 14
		goto a
	}
	m.StepsLeft = b - 1
	eV = Fn10002(m, V)
	a = m.M
	b = m.StepsLeft
	c = eV
	goto a
bU:
	eX = *(*int32)(unsafe.Add(a, _consts[30]))
	W = eX
	goto bV
bW:
	bA = eY
	goto bX
bY:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(e == 19) != 0 {
		goto ej
	}
	aH = W
ek:
	e2 = m.G1
	if e2 == 0 {
		goto el
	}
em:
	X = aH
	goto bZ
ej:
	m.StepsLeft = b - 1
	e0 = Fn9994(m, 25316160, 8)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		f = W
		g = 19
		goto b
	}
	aH = e0
	goto ek
el:
	*(*int32)(unsafe.Add(a, _consts[30])) = aH
	goto em
b0:
	if X&1 != 0 {
		c = X<<8 | 14
		goto a
	}
	m.StepsLeft = b - 1
	e4 = Fn10002(m, X)
	a = m.M
	b = m.StepsLeft
	c = e4
	goto a
b2:
	e6 = *(*int32)(unsafe.Add(a, _consts[31]))
	Y = e6
	goto b3
b4:
	bC = e7
	goto b5
b6:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(e == 20) != 0 {
		goto en
	}
	aI = Y
eo:
	fb = m.G1
	if fb == 0 {
		goto ep
	}
eq:
	Z = aI
	goto b7
en:
	m.StepsLeft = b - 1
	e9 = Fn9994(m, 25315930, 8)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		f = Y
		g = 20
		goto b
	}
	aI = e9
	goto eo
ep:
	*(*int32)(unsafe.Add(a, _consts[31])) = aI
	goto eq
b8:
	if Z&1 != 0 {
		c = Z<<8 | 14
		goto a
	}
	m.StepsLeft = b - 1
	fd = Fn10002(m, Z)
	a = m.M
	b = m.StepsLeft
	c = fd
	goto a
ca:
	ff = *(*int32)(unsafe.Add(a, _consts[32]))
	aa = ff
	goto cb
cc:
	bE = fg
	goto cd
ce:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(e == 21) != 0 {
		goto er
	}
	aJ = aa
es:
	fk = m.G1
	if fk == 0 {
		goto et
	}
eu:
	ab = aJ
	goto cf
er:
	m.StepsLeft = b - 1
	fi = Fn9994(m, 25319274, 7)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		f = aa
		g = 21
		goto b
	}
	aJ = fi
	goto es
et:
	*(*int32)(unsafe.Add(a, _consts[32])) = aJ
	goto eu
cg:
	if ab&1 != 0 {
		c = ab<<8 | 14
		goto a
	}
	m.StepsLeft = b - 1
	fm = Fn10002(m, ab)
	a = m.M
	b = m.StepsLeft
	c = fm
	goto a
ci:
	fo = *(*int32)(unsafe.Add(a, _consts[33]))
	ac = fo
	goto cj
ck:
	bG = fp
	goto cl
cm:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(e == 22) != 0 {
		goto ev
	}
	aK = ac
ew:
	ft = m.G1
	if ft == 0 {
		goto ex
	}
ey:
	ad = aK
	goto cn
ev:
	m.StepsLeft = b - 1
	fr = Fn9994(m, 25313416, 7)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		f = ac
		g = 22
		goto b
	}
	aK = fr
	goto ew
ex:
	*(*int32)(unsafe.Add(a, _consts[33])) = aK
	goto ey
co:
	if ad&1 != 0 {
		c = ad<<8 | 14
		goto a
	}
	m.StepsLeft = b - 1
	fv = Fn10002(m, ad)
	a = m.M
	b = m.StepsLeft
	c = fv
	goto a
cq:
	fx = *(*int32)(unsafe.Add(a, _consts[34]))
	ae = fx
	goto cr
cs:
	bI = fy
	goto ct
cu:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(e == 23) != 0 {
		goto ez
	}
	aL = ae
eA:
	fC = m.G1
	if fC == 0 {
		goto eB
	}
eC:
	af = aL
	goto cv
ez:
	m.StepsLeft = b - 1
	fA = Fn9994(m, 25321991, 6)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		f = ae
		g = 23
		goto b
	}
	aL = fA
	goto eA
eB:
	*(*int32)(unsafe.Add(a, _consts[34])) = aL
	goto eC
cw:
	if af&1 != 0 {
		c = af<<8 | 14
		goto a
	}
	m.StepsLeft = b - 1
	fE = Fn10002(m, af)
	a = m.M
	b = m.StepsLeft
	c = fE
	goto a
cy:
	fG = *(*int32)(unsafe.Add(a, _consts[35]))
	ag = fG
	goto cz
cA:
	bK = fH
	goto cB
cC:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(e == 24) != 0 {
		goto eD
	}
	aM = ag
eE:
	fL = m.G1
	if fL == 0 {
		goto eF
	}
eG:
	ah = aM
	goto cD
eD:
	m.StepsLeft = b - 1
	fJ = Fn9994(m, 25308928, 8)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		f = ag
		g = 24
		goto b
	}
	aM = fJ
	goto eE
eF:
	*(*int32)(unsafe.Add(a, _consts[35])) = aM
	goto eG
cE:
	if ah&1 != 0 {
		c = ah<<8 | 14
		goto a
	}
	m.StepsLeft = b - 1
	fN = Fn10002(m, ah)
	a = m.M
	b = m.StepsLeft
	c = fN
	goto a
cG:
	fP = *(*int32)(unsafe.Add(a, _consts[36]))
	ai = fP
	goto cH
cI:
	bM = fQ
	goto cJ
cK:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(e == 25) != 0 {
		goto eH
	}
	aN = ai
eI:
	fU = m.G1
	if fU == 0 {
		goto eJ
	}
eK:
	aj = aN
	goto cL
eH:
	m.StepsLeft = b - 1
	fS = Fn9994(m, 25327060, 7)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		f = ai
		g = 25
		goto b
	}
	aN = fS
	goto eI
eJ:
	*(*int32)(unsafe.Add(a, _consts[36])) = aN
	goto eK
cM:
	if aj&1 != 0 {
		c = aj<<8 | 14
		goto a
	}
	m.StepsLeft = b - 1
	fW = Fn10002(m, aj)
	a = m.M
	b = m.StepsLeft
	c = fW
	goto a
cO:
	fY = *(*int32)(unsafe.Add(a, _consts[37]))
	ak = fY
	goto cP
cQ:
	bO = fZ
	goto cR
cS:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(e == 26) != 0 {
		goto eL
	}
	aO = ak
eM:
	f3 = m.G1
	if f3 == 0 {
		goto eN
	}
eO:
	al = aO
	goto cT
eL:
	m.StepsLeft = b - 1
	f1 = Fn9994(m, 25321406, 8)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		f = ak
		g = 26
		goto b
	}
	aO = f1
	goto eM
eN:
	*(*int32)(unsafe.Add(a, _consts[37])) = aO
	goto eO
cU:
	if al&1 != 0 {
		c = al<<8 | 14
		goto a
	}
	m.StepsLeft = b - 1
	f5 = Fn10002(m, al)
	a = m.M
	b = m.StepsLeft
	c = f5
	goto a
cW:
	*(*int32)(unsafe.Add(a, uint32(h))) = am
	goto cX
cY:
	f8 = m.G1
	if f8 == 2 {
		goto eP
	}
	aP = 25359965
	an = h
eQ:
	gf = m.G1
	if gf == 2 {
		goto eR
	}
	bQ = 0
eS:
	gm = m.G1
	if gm == 0 {
		goto eT
	}
eU:
	gp = m.G1
	bS = 0
	if base.B2i32(gp == bS)|base.B2i32(bQ == bS) != 0 {
		goto eV
	}
eW:
	gr = m.G1
	if gr == 0 {
		goto eX
	}
eY:
	gB = m.G1
	if gB == 1 {
		f = am
		g = 27
		goto b
	}
	goto cZ
eP:
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb - 8
	gc = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(gc)))
	gd = *(*int32)(unsafe.Add(a, uint32(bP)))
	ge = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	aP = gd
	an = ge
	goto eQ
eZ:
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = 0
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + 4
	gx = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = aP
	*(*int32)(unsafe.Add(a, uint32(bT)+4)) = an
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + 8
	goto eY
eR:
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi - 4
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	bQ = gl
	goto eS
eT:
	gn = m.G0
	bR = gn - 16
	m.G0 = bR
	*(*int32)(unsafe.Add(a, uint32(bR)+12)) = an
	goto eU
eV:
	m.StepsLeft = b - 1
	Fn5110(m, aP, an)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		goto eZ
	}
	goto eW
eX:
	m.StepsLeft = b - 1
	Fn5113(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c0:
	base.Wasm_trap_unreachable()
	for {
	}
c2:
	bU = aQ
	goto c3
c4:
	m.G0 = h + 16
	m.StepsLeft = b
	return c
}
func Fn1390(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var T, fU, fV, fW, fX, fY, C, fZ, f0, f1, f2, f3, f4, f5, f6, f7 int32
	var f8, b, aI, t, cn, co, cp, cq, dy, cr, dz, f9, ga, gb, gc, gd int32
	var ge, gf, d, gg, gh, U, cs, gi, dA, gj, gk, ct, gl, cu, gm, dB int32
	var dC, a2, dD, af, a3, a4, gn, dE, gp, cv, a5, gq, gr, dF, gs, a6 int32
	var gt, gu, dG, gv, a7, gw, gx, dH, dI, V, gy, ao, cw, gz, dJ, dK int32
	var cx, dL, dM, dN, dO, dP, x, ap, aJ, aq, gA, gB, a8, gC, dQ, gD int32
	var gE, dR, gF, aK, a9, ag, ah, gG, gH, gI, cy, gJ, ba, cz, gK, cA int32
	var dS, bb, bc, bd, gL, gM, gN, be, gO, gP, w, cB, cC, G, ar, W int32
	var gQ, bf, as, at, gR, gS, gT, dT, gU, bg, bh, gV, dU, dV, cD, dW int32
	var gW, dX, dY, bi, dZ, gX, d0, gY, bj, aL, bk, bl, bm, gZ, g0, g1 int32
	var g2, g3, g4, cE, g5, g6, g7, bn, cF, cG, g8, g9, ha, hb, hc, hd int32
	var he, hf, d1, d2, hg, hh, d3, hi, hj, hk, hl, hm, hn, ho, cH, hp int32
	var hq, hr, d4, hs, bo, ht, bp, bq, br, bs, bt, hu, d5, d6, d7, d8 int32
	var d9, ea, hv, hw, eb, ec, u, H, cI, I, hx, ed, hy, au, hz, av int32
	var aw, hA, ee, ef, eg, eh, ei, ai, y, z, aj, A, hB, aM, hC, hD int32
	var ej, bu, ek, hE, bv, el, em, bw, bx, by, ax, bz, hF, en, hG, hH int32
	var eo, ep, bA, eq, hI, er, hJ, bB, bC, cJ, cK, hK, hL, hM, hN, hO int32
	var hP, cL, hQ, hR, hS, bD, cM, cN, hT, hU, hV, hW, hX, hY, hZ, h0 int32
	var es, et, h1, h2, eu, h3, h4, h5, h6, h7, h8, h9, cO, ia, ib, ic int32
	var ev, id, cP, ie, J, K, v, D, o, ig, ih, ii, ij, ew, L, cQ int32
	var ik, ex, ey, ak, ay, il, bE, im, in, az, bF, bG, bH, aN, io, ez int32
	var ip, iq, ir, eA, is, it, iu, eB, eC, aA, bI, aO, iv, bJ, iw, ix int32
	var eD, eE, eF, cR, cS, iy, iz, iA, bK, iB, iC, eG, eH, X, iD, aB int32
	var eI, iE, eJ, cT, eK, iF, eL, eM, eN, aP, aQ, aC, iG, iH, iI, iJ int32
	var bL, bM, bN, iK, iL, iM, iN, iO, iP, cU, iQ, iR, iS, bO, cV, cW int32
	var iT, iU, iV, iW, iX, iY, iZ, i0, eO, eP, i1, i2, eQ, i3, i4, i5 int32
	var i6, i7, i8, i9, cX, ja, jb, jc, eR, jd, aD, je, jf, jg, eS, al int32
	var am, aR, Y, q, r, jh, eT, bP, cY, ji, bQ, bR, jj, jk, eU, jl int32
	var jm, eV, jn, cZ, eW, eX, jo, jp, aE, c0, eY, aS, bS, aF, s, jq int32
	var jr, bT, bU, js, eZ, jt, ju, jv, e0, aT, jw, jx, jy, bV, bW, jz int32
	var jA, jB, c1, jC, jD, jE, jF, bX, bY, jG, jH, jI, aU, jJ, jK, e1 int32
	var jL, Z, e2, e3, jM, jN, jO, bZ, aV, jP, e4, jQ, jR, jS, e5, aW int32
	var jT, jU, jV, e6, b0, aG, jW, e7, jX, jY, b1, b2, jZ, j0, b3, j1 int32
	var j2, e8, j3, e9, j4, j5, b4, c2, j6, j7, b5, j8, j9, fa, ka, fb int32
	var kb, fc, fd, fe, b6, ff, kc, c3, fg, kd, b7, b8, b9, c4, ke, fh int32
	var kf, kg, kh, fi, ki, kj, fj, c5, c6, kk, aa, aX, c7, N, ca, O int32
	var kl, cb, km, fk, P, ab, E, kn, ko, kp, kq, c8, kr, cc, ks, kt int32
	var ku, kv, c9, kw, aY, fl, an, fm, kx, ky, ac, Q, kz, kA, kB, kC int32
	var da, kD, cd, kE, kF, kG, kH, fn, R, ad, ae, S, kI, kJ, kK, kL int32
	var ce, cf, cg, kM, kN, kO, kP, kQ, kR, db, kS, kT, kU, ch, dc, dd int32
	var kV, kW, kX, kY, kZ, k0, k1, k2, fo, fp, k3, k4, fq, k5, k6, k7 int32
	var k8, k9, la, lb, de, lc, ld, le, fr, lf, p, lg, lh, li, fs, ft int32
	var fu, fv, aH, lj, df, lk, fw, dg, ll, ci, aZ, fx, lm, dh, fy, ln int32
	var fz, fA, lo, di, fB, lp, fC, dj, lq, fD, fE, lr, ls, dk, dl, dm int32
	var dn, lt, fF, fG, do, dp, dq, cj, fH, lu, fI, lv, lw, a0, a1, fJ int32
	var lx, dr, fK, ly, fL, fM, fN, lz, ds, fO, lA, fP, dt, ck, cl, du int32
	var lB, dv, dw, fQ, dx, lC, lD, cm, lE, lF, lG, fR, fS, lH, fT, B int32
	var lI, e, f, g, h, i, j, k, l, n, lJ, lK, lL, lM, lN, lO int32
	var F, lP, lQ, lR int32
	T = 0
	fU = m.G1
	if fU == 2 {
		goto F
	}
	b = l0
	aI = l1
	t = l2
	cn = T
	co = T
	cp = T
	cq = T
	dy = T
	cr = T
	dz = T
G:
	f9 = m.G1
	if f9 == 2 {
		goto H
	}
	d = T
I:
	gg = m.G1
	if gg == 0 {
		goto J
	}
	U = dy
	cs = dz
K:
	gi = m.G1
	dA = 0
	if base.B2i32(gi == dA)|base.B2i32(d == dA) != 0 {
		goto L
	}
	ct = co
M:
	gl = m.G1
	if gl != 0 {
		goto N
	}
	cu = base.B2i32(ct == -1)
O:
	gm = m.G1
	if gm == 0 {
		goto P
	}
	dB = cp
Q:
	dC = aI
	a2 = cn
	dD = cu
	af = dB
	a3 = cq
	a4 = cr
R:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gn = m.G1
	if gn == 0 {
		goto S
	}
	cv = dC
	a5 = dD
T:
	gq = m.G1
	if gq == 0 {
		goto U
	}
	a6 = cv
V:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(d == 1) != 0 {
		goto W
	}
	a7 = a5
X:
	gw = m.G1
	if gw == 0 {
		goto Y
	}
	dH = a7
Z:
	dI = a6
	V = dH
aa:
	gy = m.G1
	if gy == 0 {
		goto ab
	}
	dN = dI
	dO = a2
	dP = a3
ac:
	x = dN
	ap = dO
	aJ = V
	aq = dP
f:
	gA = m.G1
	if gA == 0 {
		goto ad
	}
	a8 = aJ
ae:
	gC = m.G1
	if gC == 0 {
		goto af
	}
	aK = ap
	a9 = a8
	ag = aq
	ah = a4
ag:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(d == 2) != 0 {
		goto ah
	}
	cy = a9
ai:
	gJ = m.G1
	if gJ == 0 {
		goto aj
	}
	bb = aK
	bc = cy
	bd = af
ak:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(d == 3) != 0 {
		goto al
	}
	be = x
am:
	gO = m.G1
	if gO == 0 {
		goto an
	}
	w = be
	cB = bb
	cC = bc
	G = bd
	ar = ag
	W = ah
o:
	gQ = m.G1
	if gQ == 0 {
		goto ao
	}
	bf = cB
	as = cC
	at = U
ap:
	gR = m.G1
	if gR == 0 {
		goto aq
	}
	bg = bf
	bh = ar
ar:
	gV = m.G1
	if gV == 0 {
		goto as
	}
	bj = w
	aL = bg
	bk = as
	bl = bh
	bm = at
at:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(d == 4) != 0 {
		goto au
	}
	bo = bj
av:
	ht = m.G1
	if ht == 0 {
		goto aw
	}
	bp = bo
	bq = aL
	br = bk
	bs = bl
	bt = bm
ax:
	hu = m.G1
	if hu == 0 {
		goto ay
	}
	d6 = bp
	d7 = bq
	d8 = br
	d9 = bs
	ea = bt
az:
	hv = m.G1
	if hv == 0 {
		goto aA
	}
	eb = d7
aB:
	ec = d6
	u = eb
	H = d8
	cI = d9
	I = ea
aC:
	hx = m.G1
	if hx == 0 {
		goto aD
	}
	eh = ec
	ei = cI
aE:
	ai = eh
	y = u
	z = H
	aj = ei
	A = I
e:
	hB = m.G1
	if hB == 0 {
		goto aF
	}
	bw = ai
	bx = y
	by = z
	ax = aj
	bz = A
i:
	hF = m.G1
	if hF == 0 {
		goto aG
	}
	bB = bw
	bC = bx
	cJ = by
	cK = bz
aH:
	hK = m.G1
	if base.B2i32(hK == 0)|base.B2i32(d == 5) != 0 {
		goto aI
	}
	cP = bB
aJ:
	ie = m.G1
	if ie == 0 {
		goto aK
	}
aL:
	J = cP
	K = bC
	v = cJ
	D = ax
	o = cK
c:
	ig = m.G1
	if ig == 0 {
		goto aM
	}
	L = J
	cQ = K
aN:
	ik = m.G1
	if ik == 0 {
		goto aO
	}
	az = t
	bF = cQ
	bG = v
	bH = D
	aN = W
aP:
	io = m.G1
	if az != 0 {
		goto aQ
	}
	ez = 1
aR:
	if ez != 0 {
		goto aS
	}
	aA = bF
	bI = bG
	aO = bH
aT:
	iv = m.G1
	if iv == 0 {
		goto aU
	}
	bJ = L
aV:
	iw = m.G1
	if iw == 0 {
		goto aW
	}
	cS = bJ
aX:
	iy = m.G1
	if base.B2i32(iy == 0)|base.B2i32(d == 7) != 0 {
		goto aY
	}
	bK = cS
aZ:
	iB = m.G1
	if iB == 0 {
		goto a0
	}
	eG = aA
a1:
	eH = bK
	X = eG
a2:
	iD = m.G1
	if iD == 0 {
		goto a3
	}
	eM = eH
	eN = az
a4:
	aP = eM
	aQ = eN
	aC = X
g:
	iG = m.G1
	if iG == 0 {
		goto a5
	}
	bL = aP
	bM = aQ
	bN = bI
a6:
	iK = m.G1
	if base.B2i32(iK == 0)|base.B2i32(d == 8) != 0 {
		goto a7
	}
	aD = bL
a8:
	je = m.G1
	if je == 0 {
		goto a9
	}
	al = aD
	am = bM
	aR = aC
	Y = bN
	q = aO
	r = aN
h:
	jh = m.G1
	if jh == 0 {
		goto ba
	}
	bP = aR
	cY = G
bb:
	ji = m.G1
	if ji == 0 {
		goto bc
	}
	aS = al
	bS = am
	aF = bP
	s = cY
bd:
	jq = m.G1
	if jq == 0 {
		goto be
	}
	bT = bS
	bU = Y
bf:
	js = m.G1
	if bT != 0 {
		goto bg
	}
	eZ = 1
bh:
	if eZ != 0 {
		goto bi
	}
	aT = bU
bj:
	jw = m.G1
	if jw == 0 {
		goto bk
	}
	bV = aS
	bW = bT
bl:
	jz = m.G1
	if base.B2i32(jz == 0)|base.B2i32(d == 10) != 0 {
		goto bm
	}
	c1 = bV
bn:
	jC = m.G1
	if jC == 0 {
		goto bo
	}
	bX = c1
	bY = bW
bp:
	jG = m.G1
	if base.B2i32(jG == 0)|base.B2i32(d == 11) != 0 {
		goto bq
	}
	aU = bX
br:
	jJ = m.G1
	if jJ == 0 {
		goto bs
	}
	Z = aU
	e2 = bY
	e3 = aT
bt:
	jM = m.G1
	if jM == 0 {
		goto bu
	}
	bZ = e2
	aV = e3
bv:
	jP = m.G1
	if bZ != 0 {
		goto bw
	}
	e4 = 1
bx:
	if e4 != 0 {
		goto by
	}
	aW = aV
bz:
	jT = m.G1
	if jT == 0 {
		goto bA
	}
	b0 = bZ
	aG = aF
bB:
	jW = m.G1
	if jW == 0 {
		goto bC
	}
	b1 = b0
	b2 = aW
bD:
	jZ = m.G1
	if jZ == 0 {
		goto bE
	}
	b3 = b1
bF:
	j1 = m.G1
	if base.B2i32(j1 == 0)|base.B2i32(d == 13) != 0 {
		goto bG
	}
bH:
	e8 = b3
bI:
	j3 = m.G1
	if j3 == 0 {
		goto bJ
	}
	b4 = e8
	c2 = o
bK:
	j6 = m.G1
	if j6 == 0 {
		goto bL
	}
	b5 = b4
bM:
	j8 = m.G1
	if base.B2i32(j8 == 0)|base.B2i32(d == 14) != 0 {
		goto bN
	}
bO:
	fa = b5
bP:
	ka = m.G1
	if ka == 0 {
		goto bQ
	}
	fe = fa
	b6 = b2
	ff = c2
bR:
	kc = m.G1
	if kc == 0 {
		goto bS
	}
	b7 = Z
	b8 = fe
	b9 = aG
	c4 = ff
bT:
	ke = m.G1
	if b8 != 0 {
		goto bU
	}
	fh = 1
bV:
	if fh != 0 {
		goto bW
	}
	c5 = b7
	c6 = b9
bX:
	kk = m.G1
	if kk == 0 {
		goto bY
	}
	aa = c5
	aX = b8
	c7 = c6
	N = b6
	ca = s
	O = c4
p:
	kl = m.G1
	if kl != 0 {
		goto bZ
	}
	cb = base.B2i32(aa&881 == 0)
b0:
	km = m.G1
	if km == 0 {
		goto b1
	}
	P = aX
	ab = cb
	E = ca
b2:
	kn = m.G1
	if kn == 0 {
		goto b3
	}
b4:
	ko = m.G1
	if base.B2i32(ko == 0)|base.B2i32(d == 16) != 0 {
		goto b5
	}
	c8 = aa
b6:
	kr = m.G1
	if kr == 0 {
		R = c8
		ad = P
		ae = ab
		S = E
		goto d
	}
	cc = c8
b7:
	ks = m.G1
	if ks|E == 0 {
		goto b8
	}
	kt = m.G1
	if base.B2i32(kt == 0)|base.B2i32(d == 17) != 0 {
		goto b9
	}
	c9 = cc
ca:
	kw = m.G1
	if kw == 0 {
		R = c9
		ad = P
		ae = ab
		S = E
		goto d
	}
	aY = c9
	fl = P
	an = ab
	fm = E
cb:
	kx = m.G1
	if kx == 0 {
		goto cc
	}
	ac = fl
	Q = fm
cd:
	kz = m.G1
	if kz == 0 {
		goto ce
	}
cf:
	kA = m.G1
	if base.B2i32(kA == 0)|base.B2i32(d == 18) != 0 {
		goto cg
	}
	da = aY
ch:
	kD = m.G1
	if kD == 0 {
		R = da
		ad = ac
		ae = an
		S = Q
		goto d
	}
	cd = da
ci:
	kE = m.G1
	if kE|Q == 0 {
		goto cj
	}
	kF = m.G1
	if base.B2i32(kF == 0)|base.B2i32(d == 19) != 0 {
		goto ck
	}
	fn = cd
cl:
	R = fn
	ad = ac
	ae = an
	S = Q
d:
	kI = m.G1
	if kI == 0 {
		goto cm
	}
	ce = R
	cf = ad
	cg = ae
cn:
	kM = m.G1
	if base.B2i32(kM == 0)|base.B2i32(d == 20) != 0 {
		goto co
	}
	p = ce
cp:
	lg = m.G1
	if lg == 0 {
		goto cq
	}
	dv = p
	dw = cf
	fQ = N
	dx = O
cr:
	lC = m.G1
	if lC == 0 {
		goto cs
	}
	cm = dv
ct:
	lE = m.G1
	if base.B2i32(lE == 0)|base.B2i32(d == 21) != 0 {
		goto cu
	}
	fR = cm
cv:
	fS = fR
cw:
	lH = m.G1
	if lH == 0 {
		goto cx
	}
	fT = dx
cy:
	B = fT
b:
	lI = m.G1
	if lI == 0 {
		goto cz
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX - 40
	fY = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(fY)))
	fZ = *(*int32)(unsafe.Add(a, uint32(C)))
	f0 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	f1 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	f2 = *(*int32)(unsafe.Add(a, uint32(C)+16))
	f3 = *(*int32)(unsafe.Add(a, uint32(C)+20))
	f4 = *(*int32)(unsafe.Add(a, uint32(C)+24))
	f5 = *(*int32)(unsafe.Add(a, uint32(C)+28))
	f6 = *(*int32)(unsafe.Add(a, uint32(C)+32))
	f7 = *(*int32)(unsafe.Add(a, uint32(C)+36))
	f8 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	b = fZ
	aI = f8
	t = f0
	cn = f1
	co = f2
	cp = f3
	cq = f4
	dy = f5
	cr = f6
	dz = f7
	goto G
a:
	lJ = m.G2
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	*(*int32)(unsafe.Add(a, uint32(lK))) = n
	lL = m.G2
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(lL))) = lN + 4
	lO = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(lO)))
	*(*int32)(unsafe.Add(a, uint32(F))) = b
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(F)+36)) = cs
	lP = m.G2
	lQ = m.G2
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	*(*int32)(unsafe.Add(a, uint32(lP))) = lR + 40
	m.StepsLeft = c
	return 0
H:
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc - 4
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	d = gf
	goto I
J:
	gh = *(*int32)(unsafe.Add(a, uint32(b)+64))
	U = 0
	cs = gh
	goto K
L:
	m.StepsLeft = c - 1
	gj = Fn1395(m, b, aI)
	a = m.M
	c = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		e = aI
		f = t
		g = cn
		h = co
		i = cp
		j = cq
		k = U
		l = cr
		n = 0
		goto a
	}
	ct = gj
	goto M
N:
	cu = ct
	goto O
P:
	if cu != 0 {
		B = U
		goto b
	}
	dB = base.B2i32(uint32(aI) < 128)
	goto Q
S:
	dE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	gp = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cv = base.B2i32(uint32(gp) <= uint32(dE))
	a5 = dE
	goto T
U:
	if cv != 0 {
		goto q
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+240)))
	if gr&64 != 0 {
		goto q
	}
	dF = *(*int32)(unsafe.Add(a, uint32(b)+32))
	gs = base.B2i32(uint32(dF) < 2)
	if uint32(dF) < 2 {
		dI = gs
		V = a5
		goto aa
	}
q:
	a6 = -1
	goto V
W:
	m.StepsLeft = c - 1
	gu = Fn1358(m, b)
	a = m.M
	c = m.StepsLeft
	dG = 1
	gv = m.G1
	if gv == dG {
		e = a6
		f = t
		g = a2
		h = a5
		i = af
		j = a3
		k = U
		l = a4
		n = dG
		goto a
	}
	a7 = gu
	goto X
Y:
	if a7 != 0 {
		x = a6
		ap = a2
		aJ = a7
		aq = a3
		goto f
	}
	gx = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dH = gx
	goto Z
ab:
	ao = V + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ao
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	gz = base.B2i32(cw != 13)
	if cw != 13 {
		x = cw
		ap = ao
		aJ = V
		aq = gz
		goto f
	}
	dJ = 13
	dK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cx = base.B2i32(uint32(dK) <= uint32(ao))
	if uint32(dK) <= uint32(ao) {
		x = dJ
		ap = ao
		aJ = V
		aq = cx
		goto f
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	dM = base.B2i32(dL != 10)
	if dL != 10 {
		x = dJ
		ap = dM
		aJ = V
		aq = cx
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = V + 2
	dN = 10
	dO = dM
	dP = cx
	goto ac
ad:
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+240)))
	a8 = gB & 64
	goto ae
af:
	if a8 != 0 {
		w = x
		cB = ap
		cC = a8
		G = af
		ar = aq
		W = a4
		goto o
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	gD = *(*int32)(unsafe.Add(a, uint32(dQ)+48))
	gE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dR = gE - 1
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(dR))))
	aK = dR
	a9 = dQ
	ag = gF
	ah = gD
	goto ag
ah:
	m.StepsLeft = c - 1
	gH = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, ag, 13, a9)
	a = m.M
	c = m.StepsLeft
	gI = m.G1
	if gI == 1 {
		e = x
		f = t
		g = aK
		h = a9
		i = af
		j = ag
		k = U
		l = ah
		n = 2
		goto a
	}
	cy = gH
	goto ai
aj:
	if cy != 0 {
		cA = aK
		goto r
	}
	ba = int32(*(*int8)(unsafe.Add(a, uint32(aK))))
	cz = base.B2i32(ba == 95)
	if ba == 95 {
		cA = cz
		goto r
	}
	gK = base.B2i32(0 <= ba)
	if 0 <= ba {
		w = x
		cB = cz
		cC = gK
		G = af
		ar = ag
		W = ah
		goto o
	}
	cA = cz
r:
	dS = base.B2i32(uint32(x) < 128)
	bb = cA
	bc = dS
	bd = af & dS
	goto ak
al:
	m.StepsLeft = c - 1
	gM = Fn1395(m, b, x)
	a = m.M
	c = m.StepsLeft
	gN = m.G1
	if gN == 1 {
		e = x
		f = t
		g = bb
		h = bc
		i = bd
		j = ag
		k = U
		l = ah
		n = 3
		goto a
	}
	be = gM
	goto am
an:
	gP = base.B2i32(be != -1)
	if be != -1 {
		dC = gP
		a2 = bb
		dD = bc
		af = bd
		a3 = ag
		a4 = ah
		goto R
	}
	B = U
	goto b
ao:
	bf = w - 61
	as = 1
	at = 311
	goto ap
aq:
	switch bf {
	case 0:
		d6 = w
		d7 = bf
		d8 = as
		d9 = ar
		ea = at
		goto az
	case 1:
		goto cA
	case 2:
		goto s
	default:
	}
	gS = base.B2i32(w == -1)
	if w == -1 {
		J = w
		K = gS
		v = as
		D = ar
		o = at
		goto c
	}
	if w == 33 {
		goto s
	}
cA:
	gT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ai = w
	y = gT
	z = as
	aj = ar
	A = at
	goto e
s:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	gU = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bg = dT
	bh = base.B2i32(uint32(gU) <= uint32(dT))
	goto ar
as:
	if bh == 0 {
		goto cB
	}
	cD = bh
cC:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dW + 1
	gW = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*uint8)(unsafe.Add(a, uint32(dW+gW))) = uint8(w)
	dX = 308
	dY = 0
	bi = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	gX = base.B2i32(dZ < bi)
	if dZ < bi {
		J = bi
		K = gX
		v = dY
		D = cD
		o = dX
		goto c
	}
	d0 = bi << 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d0
	gY = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bj = d0
	aL = gY
	bk = dY
	bl = cD
	bm = dX
	goto at
cB:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	dV = base.B2i32(dU == 61)
	if dU == 61 {
		bp = w
		bq = bg
		br = as
		bs = dV
		bt = at
		goto ax
	}
	cD = dV
	goto cC
au:
	g0 = m.G1
	if g0 == 2 {
		goto cD
	}
	bn = aL
	cF = bj
	cG = 1
cE:
	g8 = m.G1
	g9 = m.G1
	if g9 == 2 {
		goto cF
	}
	d1 = 0
cG:
	if base.B2i32(g8 == 0)|base.B2i32(d1 == 0) != 0 {
		goto cH
	}
	d3 = bn
cI:
	hi = m.G1
	if hi == 0 {
		goto cJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	hs = m.G1
	if hs == 1 {
		e = bj
		f = t
		g = aL
		h = bk
		i = G
		j = bl
		k = bm
		l = W
		n = 4
		goto a
	}
	bo = d4
	goto av
cD:
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 - 12
	g4 = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(g4)))
	g5 = *(*int32)(unsafe.Add(a, uint32(cE)))
	g6 = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	g7 = *(*int32)(unsafe.Add(a, uint32(cE)+8))
	bn = g5
	cF = g6
	cG = g7
	goto cE
cK:
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = d2
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn + 4
	ho = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = bn
	*(*int32)(unsafe.Add(a, uint32(cH)+4)) = cF
	*(*int32)(unsafe.Add(a, uint32(cH)+8)) = cG
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr + 12
	d4 = 0
	goto t
cF:
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc - 4
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	d1 = hf
	goto cG
cH:
	d2 = 0
	m.StepsLeft = c - 1
	hg = Fn5844(m, bn, cF, cG, d2)
	a = m.M
	c = m.StepsLeft
	hh = m.G1
	if hh == 1 {
		goto cK
	}
	d3 = hg
	goto cI
cJ:
	d4 = d3
	goto t
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bo
	J = bo
	K = aL
	v = bk
	D = bl
	o = bm
	goto c
ay:
	d5 = base.B2i32(bp != 61)
	if bp != 61 {
		ai = d5
		y = bq
		z = br
		aj = bs
		A = bt
		goto e
	}
	ec = d5
	u = bq
	H = br
	cI = bs
	I = bt
	goto aC
aA:
	hw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	eb = hw
	goto aB
aD:
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	hy = base.B2i32(ed&128 == 0)
	if ed&128 == 0 {
		ai = hy
		y = u
		z = H
		aj = cI
		A = I
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+44))
	hz = base.B2i32(uint32(au) <= uint32(u))
	if uint32(au) <= uint32(u) {
		bw = au
		bx = u
		by = H
		ax = hz
		bz = I
		goto i
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	switch av - 61 {
	case 0:
		goto cL
	case 1:
		ai = au
		y = u
		z = H
		aj = av
		A = I
		goto e
	default:
	}
	eg = base.B2i32(av != 126)
	if av != 126 {
		bw = eg
		bx = u
		by = H
		ax = av
		bz = I
		goto i
	}
	eh = eg
	ei = av
	goto aE
cL:
	aw = u + 1
	hA = base.B2i32(uint32(au) <= uint32(aw))
	if uint32(au) <= uint32(aw) {
		ai = hA
		y = u
		z = H
		aj = aw
		A = I
		goto e
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	ef = base.B2i32(ee != 62)
	if ee != 62 {
		ai = ef
		y = u
		z = H
		aj = aw
		A = I
		goto e
	}
	bw = ef
	bx = u
	by = H
	ax = aw
	bz = I
	goto i
aF:
	aM = y - 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aM
	hC = int32(*(*uint16)(unsafe.Add(a, uint32(b)+240)))
	hD = hC & 65471
	*(*uint16)(unsafe.Add(a, uint32(b)+240)) = uint16(hD)
	ej = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bu = base.B2i32(uint32(aM) <= uint32(ej))
	if uint32(aM) <= uint32(ej) {
		J = aM
		K = y
		v = z
		D = bu
		o = A
		goto c
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	hE = base.B2i32(ek != 10)
	if ek != 10 {
		J = hE
		K = y
		v = z
		D = bu
		o = A
		goto c
	}
	bv = y - 2
	el = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	em = base.B2i32(el != 13)
	if el != 13 {
		J = bv
		K = em
		v = z
		D = bu
		o = A
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bv
	J = bv
	K = em
	v = z
	D = bu
	o = A
	goto c
aG:
	en = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = en + 1
	hG = *(*int32)(unsafe.Add(a, uint32(b)+124))
	hH = 61
	*(*uint8)(unsafe.Add(a, uint32(hG+en))) = uint8(hH)
	eo = 307
	ep = 0
	bA = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	hI = base.B2i32(eq < bA)
	if eq < bA {
		J = bA
		K = hI
		v = ep
		D = ax
		o = eo
		goto c
	}
	er = bA << 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = er
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bB = er
	bC = hJ
	cJ = ep
	cK = eo
	goto aH
aI:
	hL = m.G1
	if hL == 2 {
		goto cM
	}
	bD = bC
	cM = bB
	cN = 1
cN:
	hT = m.G1
	hU = m.G1
	if hU == 2 {
		goto cO
	}
	es = 0
cP:
	if base.B2i32(hT == 0)|base.B2i32(es == 0) != 0 {
		goto cQ
	}
	eu = bD
cR:
	h3 = m.G1
	if h3 == 0 {
		goto cS
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	id = m.G1
	if id == 1 {
		e = bB
		f = t
		g = bC
		h = cJ
		i = G
		j = ax
		k = cK
		l = W
		n = 5
		goto a
	}
	cP = ev
	goto aJ
cM:
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO - 12
	hP = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(hP)))
	hQ = *(*int32)(unsafe.Add(a, uint32(cL)))
	hR = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	hS = *(*int32)(unsafe.Add(a, uint32(cL)+8))
	bD = hQ
	cM = hR
	cN = hS
	goto cN
cT:
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = et
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 + 4
	h9 = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = bD
	*(*int32)(unsafe.Add(a, uint32(cO)+4)) = cM
	*(*int32)(unsafe.Add(a, uint32(cO)+8)) = cN
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic + 12
	ev = 0
	goto u
cO:
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX - 4
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	es = h0
	goto cP
cQ:
	et = 0
	m.StepsLeft = c - 1
	h1 = Fn5844(m, bD, cM, cN, et)
	a = m.M
	c = m.StepsLeft
	h2 = m.G1
	if h2 == 1 {
		goto cT
	}
	eu = h1
	goto cR
cS:
	ev = eu
	goto u
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cP
	goto aL
aM:
	ih = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ii = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ij = 0
	*(*uint8)(unsafe.Add(a, uint32(ih+ii))) = uint8(ij)
	ew = *(*int32)(unsafe.Add(a, uint32(b)+64))
	L = ew
	cQ = ew & 48
	goto aN
aO:
	if cQ == 0 {
		goto cU
	}
cV:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(ay) <= uint32(ak) {
		al = L
		am = t
		aR = ak
		Y = v
		q = ay
		r = W
		goto h
	}
	il = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if il != 58 {
		al = L
		am = t
		aR = ak
		Y = v
		q = ay
		r = W
		goto h
	}
	bE = ak + 1
	if uint32(bE) < uint32(ay) {
		goto cW
	}
cX:
	in = int32(*(*uint8)(unsafe.Add(a, uint32(b)+241)))
	az = base.B2i32(in&1 == 0)
	bF = ak
	bG = 2064
	bH = ay
	aN = bE
	goto aP
cU:
	ex = 0
	ey = base.B2i32(L&1032 == ex) | base.B2i32(t != ex)
	if ey != 0 {
		al = L
		am = t
		aR = ey
		Y = v
		q = D
		r = W
		goto h
	}
	goto cV
cW:
	im = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if im == 58 {
		al = L
		am = t
		aR = ak
		Y = v
		q = ay
		r = bE
		goto h
	}
	goto cX
aQ:
	ez = io
	goto aR
aS:
	ip = m.G1
	if base.B2i32(ip == 0)|base.B2i32(d == 6) != 0 {
		goto cY
	}
	eA = bG
cZ:
	is = m.G1
	if is != 0 {
		goto c0
	}
	it = *(*int32)(unsafe.Add(a, uint32(b)+44))
	iu = *(*int32)(unsafe.Add(a, uint32(b)+40))
	eB = it
	eC = iu
c1:
	aA = eC
	bI = eA
	aO = eB
	goto aT
cY:
	m.StepsLeft = c - 1
	iq = Fn7810(m, b, L, 2064, 10719)
	a = m.M
	c = m.StepsLeft
	ir = m.G1
	if ir == 1 {
		e = L
		f = az
		g = bF
		h = bG
		i = G
		j = bH
		k = o
		l = aN
		n = 6
		goto a
	}
	eA = iq
	goto cZ
c0:
	eB = bH
	eC = bF
	goto c1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bI
	bJ = base.B2i32(uint32(aO) <= uint32(aA))
	goto aV
aW:
	if bJ != 0 {
		cR = bJ
		goto v
	}
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(b)+240)))
	eD = ix & 64
	if eD != 0 {
		cR = eD
		goto v
	}
	eE = *(*int32)(unsafe.Add(a, uint32(b)+32))
	eF = base.B2i32(uint32(eE) < 2)
	if uint32(eE) < 2 {
		eH = eF
		X = aA
		goto a2
	}
	cR = eF
v:
	cS = cR
	goto aX
aY:
	m.StepsLeft = c - 1
	iz = Fn1358(m, b)
	a = m.M
	c = m.StepsLeft
	iA = m.G1
	if iA == 1 {
		e = cS
		f = az
		g = aA
		h = bI
		i = G
		j = aO
		k = o
		l = aN
		n = 7
		goto a
	}
	bK = iz
	goto aZ
a0:
	if bK != 0 {
		aP = bK
		aQ = az
		aC = aA
		goto g
	}
	iC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	eG = iC
	goto a1
a3:
	aB = X + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aB
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	iE = base.B2i32(eI != 13)
	if eI != 13 {
		aP = aB
		aQ = iE
		aC = X
		goto g
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cT = base.B2i32(uint32(eJ) <= uint32(aB))
	if uint32(eJ) <= uint32(aB) {
		aP = aB
		aQ = cT
		aC = X
		goto g
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	iF = base.B2i32(eK != 10)
	if eK != 10 {
		aP = iF
		aQ = cT
		aC = X
		goto g
	}
	eL = X + 2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eL
	eM = eL
	eN = cT
	goto a4
a5:
	iH = *(*int32)(unsafe.Add(a, uint32(b)+104))
	iI = *(*int32)(unsafe.Add(a, uint32(b)+156))
	iJ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bL = iJ
	bM = iH
	bN = iI
	goto a6
a7:
	iL = m.G1
	if iL == 2 {
		goto c2
	}
	bO = bL
	cV = bM
	cW = bN
c3:
	iT = m.G1
	iU = m.G1
	if iU == 2 {
		goto c4
	}
	eO = 0
c5:
	if base.B2i32(iT == 0)|base.B2i32(eO == 0) != 0 {
		goto c6
	}
	eQ = bO
c7:
	i3 = m.G1
	if i3 == 0 {
		goto c8
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	jd = m.G1
	if jd == 1 {
		e = bL
		f = bM
		g = aC
		h = bN
		i = G
		j = aO
		k = o
		l = aN
		n = 8
		goto a
	}
	aD = eR
	goto a8
c2:
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO - 12
	iP = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(iP)))
	iQ = *(*int32)(unsafe.Add(a, uint32(cU)))
	iR = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	iS = *(*int32)(unsafe.Add(a, uint32(cU)+8))
	bO = iQ
	cV = iR
	cW = iS
	goto c3
c9:
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = eP
	i6 = m.G2
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = i8 + 4
	i9 = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = bO
	*(*int32)(unsafe.Add(a, uint32(cX)+4)) = cV
	*(*int32)(unsafe.Add(a, uint32(cX)+8)) = cW
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc + 12
	eR = 0
	goto w
c4:
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX - 4
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	eO = i0
	goto c5
c6:
	eP = 0
	m.StepsLeft = c - 1
	i1 = Fn9993(m, bO, cV, cW, eP)
	a = m.M
	c = m.StepsLeft
	i2 = m.G1
	if i2 == 1 {
		goto c9
	}
	eQ = i1
	goto c7
c8:
	eR = eQ
	goto w
a9:
	jf = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = aD
	if aD&1 != 0 {
		goto da
	}
	m.StepsLeft = c - 1
	jg = Fn10002(m, aD)
	a = m.M
	c = m.StepsLeft
	eS = jg
db:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = eS
	m.StepsLeft = c
	return 313
da:
	eS = aD<<8 | 14
	goto db
ba:
	eT = int32(uint32(al) >> 8)
	bP = (G ^ -1 | eT) & 1
	cY = eT
	goto bb
bc:
	if bP != 0 {
		aa = al
		aX = am
		c7 = bP
		N = Y
		ca = cY
		O = o
		goto p
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if 10 < uint32(bR-2) {
		aE = 0
		goto x
	}
	if 3 <= uint32(bR) {
		goto dc
	}
	eU = 2
dd:
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(bQ+bR-1))))
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(jl)+uint32(_consts[38]))))
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(eV)+uint32(_consts[38]))))
	cZ = jm + (eU + jn)
	if 50 < uint32(cZ) {
		goto j
	}
	if int64(1)<<(uint(base.I64_extend_i32_u(cZ))%64)&1407374883553024 == 0 {
		goto j
	}
	eW = cZ << 3
	eX = int32(*(*int16)(unsafe.Add(a, uint32(eW)+uint32(_consts[39]))))
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(eX)+uint32(_consts[40]))))
	if eV != jo {
		goto j
	}
	m.StepsLeft = c - 1
	jp = Fn12718(m, bQ+1, eX+27859113)
	a = m.M
	c = m.StepsLeft
	if jp == 0 {
		aE = eW + 27858704
		goto x
	}
j:
	aE = 0
x:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	eY = base.B2i32(aE == 0)
	if aE == 0 {
		aa = c0
		aX = am
		c7 = eY
		N = Y
		ca = aE
		O = o
		goto p
	}
	aS = c0
	bS = base.B2i32(c0&128 == 0)
	aF = eY
	s = aE
	goto bd
dc:
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(bQ+2))))
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(jj)+uint32(_consts[38]))))
	eU = bR + jk
	goto dd
be:
	if bS != 0 {
		Z = aS
		e2 = bS
		e3 = Y
		goto bt
	}
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+241)))
	bT = base.B2i32(jr&1 == 0)
	bU = 8
	goto bf
bg:
	eZ = js
	goto bh
bi:
	jt = m.G1
	if base.B2i32(jt == 0)|base.B2i32(d == 9) != 0 {
		goto de
	}
	e0 = bU
df:
	aT = e0
	goto bj
de:
	m.StepsLeft = c - 1
	ju = Fn7810(m, b, aS, 8, 10760)
	a = m.M
	c = m.StepsLeft
	jv = m.G1
	if jv == 1 {
		e = aS
		f = bT
		g = aF
		h = bU
		i = s
		j = q
		k = o
		l = r
		n = 9
		goto a
	}
	e0 = ju
	goto df
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aT
	jx = *(*int32)(unsafe.Add(a, uint32(b)+104))
	jy = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bV = jy
	bW = jx
	goto bl
bm:
	m.StepsLeft = c - 1
	jA = Fn9994(m, bV, bW)
	a = m.M
	c = m.StepsLeft
	jB = m.G1
	if jB == 1 {
		e = bV
		f = bW
		g = aF
		h = aT
		i = s
		j = q
		k = o
		l = r
		n = 10
		goto a
	}
	c1 = jA
	goto bn
bo:
	jD = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = c1
	jE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	jF = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bX = jF
	bY = jE
	goto bp
bq:
	m.StepsLeft = c - 1
	jH = Fn9994(m, bX, bY)
	a = m.M
	c = m.StepsLeft
	jI = m.G1
	if jI == 1 {
		e = bX
		f = bY
		g = aF
		h = aT
		i = s
		j = q
		k = o
		l = r
		n = 11
		goto a
	}
	aU = jH
	goto br
bs:
	if aU&1 != 0 {
		goto dg
	}
	m.StepsLeft = c - 1
	jK = Fn10002(m, aU)
	a = m.M
	c = m.StepsLeft
	e1 = jK
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = e1
	jL = int32(*(*int16)(unsafe.Add(a, uint32(s)+2)))
	m.StepsLeft = c
	return jL
dg:
	e1 = aU<<8 | 14
	goto dh
bu:
	jN = int32(*(*int16)(unsafe.Add(a, uint32(s)+6)))
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+241)))
	bZ = base.B2i32(jO&1 == 0)
	aV = jN
	goto bv
bw:
	e4 = jP
	goto bx
by:
	jQ = m.G1
	if base.B2i32(jQ == 0)|base.B2i32(d == 12) != 0 {
		goto di
	}
	e5 = aV
dj:
	aW = e5
	goto bz
di:
	m.StepsLeft = c - 1
	jR = Fn7810(m, b, Z, aV, 10764)
	a = m.M
	c = m.StepsLeft
	jS = m.G1
	if jS == 1 {
		e = Z
		f = bZ
		g = aF
		h = aV
		i = s
		j = q
		k = o
		l = r
		n = 12
		goto a
	}
	e5 = jR
	goto dj
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW
	if aW&1 != 0 {
		goto dk
	}
dl:
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(s)+2)))
	b0 = base.B2i32(e6 != 281)
	aG = e6
	goto bB
dk:
	jU = int32(*(*uint16)(unsafe.Add(a, uint32(b)+240)))
	jV = jU | 32
	*(*uint16)(unsafe.Add(a, uint32(b)+240)) = uint16(jV)
	goto dl
bC:
	if b0 != 0 {
		fe = b0
		b6 = aW
		ff = o
		goto bR
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	jX = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if e7 != jX {
		jY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+241)))
		b1 = base.B2i32(jY&1 == 0)
		b2 = e7
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -1
	m.StepsLeft = c
	return 284
bE:
	if b1 != 0 {
		e8 = b1
		goto bI
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	b3 = j0
	goto bF
bG:
	m.StepsLeft = c - 1
	Fn7803(m, b, b3, 25245195, 10773)
	a = m.M
	c = m.StepsLeft
	j2 = m.G1
	if j2 == 1 {
		e = Z
		f = b3
		g = aG
		h = b2
		i = s
		j = q
		k = o
		l = r
		n = 13
		goto a
	}
	goto bH
bJ:
	e9 = 282
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if j4&1 != 0 {
		B = e9
		goto b
	}
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+241)))
	b4 = base.B2i32(j5&1 == 0)
	c2 = e9
	goto bK
bL:
	if b4 != 0 {
		fa = b4
		goto bP
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	b5 = j7
	goto bM
bN:
	m.StepsLeft = c - 1
	Fn7803(m, b, b5, 25245121, 10774)
	a = m.M
	c = m.StepsLeft
	j9 = m.G1
	if j9 == 1 {
		e = Z
		f = b5
		g = aG
		h = b2
		i = s
		j = q
		k = c2
		l = r
		n = 14
		goto a
	}
	goto bO
bQ:
	fb = 281
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+92)))
	if kb&1 != 0 {
		goto dm
	}
	fc = fb
dn:
	if Z&32 != 0 {
		goto do
	}
	fd = fc
dp:
	m.StepsLeft = c
	return fd
dm:
	fc = 283
	goto dn
do:
	fd = fb
	goto dp
bS:
	c3 = base.I32_extend16_s(aG)
	if Z&2561 != 0 {
		B = c3
		goto b
	}
	fg = int32(*(*uint16)(unsafe.Add(a, uint32(s)+4)))
	if aG == fg {
		B = c3
		goto b
	}
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+241)))
	b7 = fg
	b8 = base.B2i32(kd&1 == 0)
	b9 = 1025
	c4 = c3
	goto bT
bU:
	fh = ke
	goto bV
bW:
	kf = m.G1
	if base.B2i32(kf == 0)|base.B2i32(d == 15) != 0 {
		goto dq
	}
	fi = b9
dr:
	ki = m.G1
	if ki != 0 {
		goto ds
	}
	kj = int32(*(*uint16)(unsafe.Add(a, uint32(s)+4)))
	fj = kj
dt:
	c5 = fj
	c6 = fi
	goto bX
dq:
	m.StepsLeft = c - 1
	kg = Fn7810(m, b, b6, 1025, 10782)
	a = m.M
	c = m.StepsLeft
	kh = m.G1
	if kh == 1 {
		e = b7
		f = b8
		g = b9
		h = b6
		i = s
		j = q
		k = c4
		l = r
		n = 15
		goto a
	}
	fi = kg
	goto dr
ds:
	fj = b7
	goto dt
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c6
	m.StepsLeft = c
	return base.I32_extend16_s(c5)
bZ:
	cb = c7
	goto b0
b1:
	if cb != 0 {
		aY = aa
		fl = aX
		an = cb
		fm = ca
		goto cb
	}
	fk = int32(*(*uint16)(unsafe.Add(a, uint32(b)+240)))
	P = base.B2i32(aX == 0)
	ab = fk
	E = fk & 256
	goto b2
b3:
	if P != 0 {
		cc = aa
		goto b7
	}
	if E != 0 {
		goto b4
	}
	R = 32
	ad = P
	ae = ab
	S = E
	goto d
b5:
	m.StepsLeft = c - 1
	kp = Fn7810(m, b, aa, 32, 10790)
	a = m.M
	c = m.StepsLeft
	kq = m.G1
	if kq == 1 {
		e = aa
		f = P
		g = ab
		h = N
		i = E
		j = q
		k = O
		l = r
		n = 16
		goto a
	}
	c8 = kp
	goto b6
b8:
	R = 16
	ad = P
	ae = ab
	S = E
	goto d
b9:
	m.StepsLeft = c - 1
	ku = Fn7810(m, b, cc, 16, 10793)
	a = m.M
	c = m.StepsLeft
	kv = m.G1
	if kv == 1 {
		e = cc
		f = P
		g = ab
		h = N
		i = E
		j = q
		k = O
		l = r
		n = 17
		goto a
	}
	c9 = ku
	goto ca
cc:
	ky = int32(*(*uint16)(unsafe.Add(a, uint32(b)+240)))
	ac = base.B2i32(aY != 128)
	Q = ky & 256
	goto cd
ce:
	if ac != 0 {
		cd = aY
		goto ci
	}
	if Q != 0 {
		goto cf
	}
	R = 8
	ad = ac
	ae = an
	S = Q
	goto d
cg:
	m.StepsLeft = c - 1
	kB = Fn7810(m, b, 128, 8, 10797)
	a = m.M
	c = m.StepsLeft
	kC = m.G1
	if kC == 1 {
		e = aY
		f = ac
		g = an
		h = N
		i = Q
		j = q
		k = O
		l = r
		n = 18
		goto a
	}
	da = kB
	goto ch
cj:
	R = 2
	ad = ac
	ae = an
	S = Q
	goto d
ck:
	m.StepsLeft = c - 1
	kG = Fn7810(m, b, cd, 2, 10800)
	a = m.M
	c = m.StepsLeft
	kH = m.G1
	if kH == 1 {
		e = cd
		f = ac
		g = an
		h = N
		i = Q
		j = q
		k = O
		l = r
		n = 19
		goto a
	}
	fn = kG
	goto cl
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	kJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	kK = *(*int32)(unsafe.Add(a, uint32(b)+156))
	kL = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ce = kL
	cf = kJ
	cg = kK
	goto cn
co:
	kN = m.G1
	if kN == 2 {
		goto du
	}
	ch = ce
	dc = cf
	dd = cg
dv:
	kV = m.G1
	kW = m.G1
	if kW == 2 {
		goto dw
	}
	fo = 0
dx:
	if base.B2i32(kV == 0)|base.B2i32(fo == 0) != 0 {
		goto dy
	}
	fq = ch
dz:
	k5 = m.G1
	if k5 == 0 {
		goto dA
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	lf = m.G1
	if lf == 1 {
		e = ce
		f = cf
		g = cg
		h = N
		i = S
		j = q
		k = O
		l = r
		n = 20
		goto a
	}
	p = fr
	goto cp
du:
	kO = m.G2
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = kQ - 12
	kR = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(kR)))
	kS = *(*int32)(unsafe.Add(a, uint32(db)))
	kT = *(*int32)(unsafe.Add(a, uint32(db)+4))
	kU = *(*int32)(unsafe.Add(a, uint32(db)+8))
	ch = kS
	dc = kT
	dd = kU
	goto dv
dB:
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = fp
	k8 = m.G2
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = la + 4
	lb = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(de))) = ch
	*(*int32)(unsafe.Add(a, uint32(de)+4)) = dc
	*(*int32)(unsafe.Add(a, uint32(de)+8)) = dd
	lc = m.G2
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = le + 12
	fr = 0
	goto y
dw:
	kX = m.G2
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kX))) = kZ - 4
	k0 = m.G2
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	fo = k2
	goto dx
dy:
	fp = 0
	m.StepsLeft = c - 1
	k3 = Fn9993(m, ch, dc, dd, fp)
	a = m.M
	c = m.StepsLeft
	k4 = m.G1
	if k4 == 1 {
		goto dB
	}
	fq = k3
	goto dz
dA:
	fr = fq
	goto y
cq:
	lh = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(lh))) = p
	if p&1 != 0 {
		goto dC
	}
	m.StepsLeft = c - 1
	li = Fn10002(m, p)
	a = m.M
	c = m.StepsLeft
	fs = li
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = fs
	if N != 0 {
		goto dE
	}
	aH = O
dF:
	if cs&384 != 0 {
		B = aH
		goto b
	}
	if aH != 307 {
		B = aH
		goto b
	}
	lj = *(*int32)(unsafe.Add(a, uint32(b)+128))
	df = *(*int32)(unsafe.Add(a, uint32(lj)+4))
	if uint32(df) < 2 {
		goto z
	}
	lk = *(*int32)(unsafe.Add(a, uint32(df)+12))
	if lk == 0 {
		goto z
	}
	fw = *(*int32)(unsafe.Add(a, uint32(b+128)))
	dg = *(*int32)(unsafe.Add(a, uint32(fw+4)))
	if 2 <= uint32(dg) {
		goto dG
	}
	fD = dg
dH:
	fE = 0
	if fD != 1 {
		dk = fE
		goto k
	}
	if uint32(p) < 3904 {
		goto A
	}
	if p&14 != 0 {
		goto A
	}
	if 4294967285 < uint32(int32(uint32(p)>>4)-253) {
		dk = fE
		goto k
	}
A:
	lr = *(*int32)(unsafe.Add(a, uint32(b+236)))
	m.StepsLeft = c - 1
	ls = Fn6802(m, p, lr)
	a = m.M
	c = m.StepsLeft
	dl = ls
B:
	if dl != 0 {
		du = aH
		goto C
	}
z:
	dm = 0
	dn = *(*int32)(unsafe.Add(a, uint32(b)+128))
	lt = *(*int32)(unsafe.Add(a, uint32(dn)+8))
	fF = *(*int32)(unsafe.Add(a, uint32(dn)))
	fG = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	if fG == dm {
		goto dI
	}
	do = fF
	dp = lt
	dq = fG
dJ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cj = *(*int32)(unsafe.Add(a, uint32(dq)+12))
	if 2 <= uint32(cj) {
		goto dK
	}
	if cj != 1 {
		a0 = do
		a1 = dq
		goto l
	}
	lv = *(*int32)(unsafe.Add(a, uint32(b)+236))
	m.StepsLeft = c - 1
	lw = Fn8010(m, b, p, lv)
	a = m.M
	c = m.StepsLeft
	ck = lw
m:
	if ck != 0 {
		du = aH
		goto C
	}
	cl = 307
	if uint32(p) < 3904 {
		B = cl
		goto b
	}
	if p&14 != 0 {
		B = cl
		goto b
	}
	if uint32(int32(uint32(p)>>4)-253) < 4294967286 {
		B = cl
		goto b
	}
	du = cl
C:
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+241)))
	dv = 1026
	dw = base.B2i32(lB&1 == 0)
	fQ = df
	dx = du
	goto cr
dC:
	fs = p<<8 | 14
	goto dD
dE:
	ft = 311
	if p&14 != 0 {
		goto dL
	}
	fu = 307
dM:
	if uint32(p) <= 174 {
		goto dN
	}
	fv = fu
dO:
	aH = fv
	goto dF
dL:
	fu = ft
	goto dM
dN:
	fv = ft
	goto dO
k:
	dl = dk
	goto B
dP:
	dk = 1
	goto k
dG:
	ll = *(*int32)(unsafe.Add(a, uint32(fw)))
	ci = dg
	aZ = ll
dQ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(aZ) < 2 {
		goto D
	}
	fx = *(*int32)(unsafe.Add(a, uint32(aZ+4)))
	if fx <= 0 {
		goto D
	}
	lm = *(*int32)(unsafe.Add(a, uint32(aZ)))
	dh = lm
	fy = fx
dR:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ln = *(*int32)(unsafe.Add(a, uint32(dh)))
	if p == ln {
		goto dS
	}
	fz = fy - 1
	if fz != 0 {
		dh = dh + 4
		fy = fz
		goto dR
	}
D:
	fA = *(*int32)(unsafe.Add(a, uint32(ci+4)))
	if 0 < fA {
		goto dT
	}
dU:
	dj = *(*int32)(unsafe.Add(a, uint32(ci+12)))
	lq = *(*int32)(unsafe.Add(a, uint32(aZ+12)))
	if 1 < uint32(dj) {
		ci = dj
		aZ = lq
		goto dQ
	}
	fD = dj
	goto dH
dS:
	dl = 1
	goto B
dT:
	lo = *(*int32)(unsafe.Add(a, uint32(ci)))
	di = 0
	fB = fA
dV:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	lp = *(*int32)(unsafe.Add(a, uint32(di+lo)))
	if lp == p {
		goto dP
	}
	fC = fB - 1
	if fC != 0 {
		di = di + 4
		fB = fC
		goto dV
	}
	goto dU
l:
	if uint32(a0) < 2 {
		goto E
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	if fJ <= 0 {
		goto E
	}
	lx = *(*int32)(unsafe.Add(a, uint32(a0)))
	dr = lx
	fK = fJ
dW:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ly = *(*int32)(unsafe.Add(a, uint32(dr)))
	if p == ly {
		goto dX
	}
	fL = fK - 1
	if fL != 0 {
		dr = dr + 4
		fK = fL
		goto dW
	}
E:
	fM = 0
	if uint32(a1) < 2 {
		dt = fM
		goto n
	}
	fN = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if fN <= 0 {
		dt = fM
		goto n
	}
	lz = *(*int32)(unsafe.Add(a, uint32(a1)))
	ds = 0
	fO = fN
dY:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	lA = *(*int32)(unsafe.Add(a, uint32(ds+lz)))
	if lA == p {
		goto dZ
	}
	fP = fO - 1
	if fP != 0 {
		ds = ds + 4
		fO = fP
		goto dY
	}
	ck = 0
	goto m
dI:
	a0 = fF
	a1 = dm
	goto l
dK:
	fH = *(*int32)(unsafe.Add(a, uint32(do)+12))
	if dp != 0 {
		goto d0
	}
	fI = 0
d1:
	if cj != 0 {
		do = fH
		dp = fI
		dq = cj
		goto dJ
	}
	a0 = fH
	a1 = dm
	goto l
d0:
	lu = *(*int32)(unsafe.Add(a, uint32(dp)+12))
	fI = lu
	goto d1
dX:
	ck = 1
	goto m
n:
	ck = dt
	goto m
dZ:
	dt = 1
	goto n
cs:
	if dw != 0 {
		fS = dv
		goto cw
	}
	lD = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cm = lD
	goto ct
cu:
	m.StepsLeft = c - 1
	lF = Fn7810(m, b, cm, 1026, 10808)
	a = m.M
	c = m.StepsLeft
	lG = m.G1
	if lG == 1 {
		e = cm
		f = dw
		g = cg
		h = fQ
		i = S
		j = q
		k = dx
		l = r
		n = 21
		goto a
	}
	fR = lF
	goto cv
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fS
	fT = 307
	goto cy
cz:
	m.StepsLeft = c
	return B
}
func Fn2053(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aY, cB, cC, cD, cE, cF, aZ, cG, cH, cI, j, bM, l, cJ, cK, cL int32
	var cM, cN, cO, cP, c, cQ, cR, r, cS, bN, cT, bO, cU, cV, a0, cW int32
	var a1, cX, cY, s, cZ, bP, c0, c1, bQ, c2, a2, c3, a3, c4, c5, t int32
	var c6, bR, c7, c8, c9, a4, da, a5, db, bS, a6, dc, dd, de, ax, df int32
	var dg, h, dh, di, dj, dk, dl, dm, a7, dn, do, dp, a8, a9, ay, dq int32
	var dr, ds, dt, du, dv, dw, ba, dx, bT, dy, dz, az, dA, bU, dB, dC int32
	var bV, bW, dD, dE, dF, dG, dH, dI, bb, dJ, dK, dL, bX, dM, n, dN int32
	var dO, bY, dP, dQ, dR, dS, dT, bZ, dU, dV, i, aA, dW, dX, dY, dZ int32
	var d0, d1, d2, aB, d3, b0, d4, b1, b2, d5, u, b3, aC, b4, d6, b5 int32
	var d7, d8, d9, b6, ea, eb, ec, ed, bc, ee, ef, eg, bd, be, eh, ei int32
	var ej, ek, el, em, b7, en, eo, ep, eq, er, es, v, et, eu, ev, w int32
	var ew, ex, ey, ez, x, eA, eB, eC, y, eD, eE, eF, eG, z, eH, eI int32
	var eJ, A, eK, eL, eM, eN, B, eO, eP, eQ, o, eR, b8, eS, eT, eU int32
	var aD, eV, eW, eX, eY, eZ, e0, bf, e1, e2, e3, bg, aE, C, e4, e5 int32
	var e6, e7, e8, e9, fa, aF, fb, b9, fc, fd, aG, fe, ff, ca, fg, bh int32
	var fh, fi, bi, bj, bk, fj, fk, fl, fm, fn, fo, bl, fp, fq, fr, fs int32
	var ft, fu, D, fv, fw, fx, E, fy, fz, fA, fB, F, fC, fD, fE, G int32
	var fF, fG, fH, fI, H, fJ, fK, fL, I, fM, fN, fO, fP, J, fQ, fR int32
	var fS, K, fT, cb, fU, fV, fW, L, fX, fY, fZ, N, f0, cc, f1, f2 int32
	var f3, O, f4, f5, f6, P, f7, cd, f8, f9, ga, Q, gb, gc, gd, R int32
	var ge, ce, gf, gg, gh, S, gi, gj, gk, T, gl, cf, gm, gn, gp, U int32
	var gq, gr, gs, V, gt, cg, gu, gv, gw, W, gx, gy, gz, X, gA, ch int32
	var gB, gC, gD, Y, gE, gF, gG, Z, gH, ci, gI, gJ, gK, aa, gL, gM int32
	var gN, ab, gO, cj, gP, gQ, gR, ac, gS, gT, gU, ad, gV, ck, gW, gX int32
	var gY, ae, gZ, g0, g1, af, g2, cl, g3, g4, g5, ag, g6, g7, g8, ah int32
	var g9, ha, hb, hc, ai, hd, he, hf, aj, hg, cm, hh, hi, hj, ak, hk int32
	var hl, hm, al, hn, ho, hp, hq, am, hr, hs, ht, p, hu, hv, hw, hx int32
	var aH, hy, hz, hA, hB, hC, hD, bm, hE, hF, hG, bn, aI, an, hH, hI int32
	var hJ, hK, hL, hM, hN, aJ, hO, cn, hP, hQ, aK, hR, hS, co, hT, bo int32
	var hU, hV, bp, bq, br, hW, hX, hY, hZ, h0, h1, bs, h2, h3, h4, h5 int32
	var h6, h7, ao, h8, h9, ia, ap, ib, ic, id, ie, aq, ig, ih, ii, ar int32
	var ij, ik, il, im, as, in, io, ip, at, iq, cp, ir, is, it, au, iu int32
	var iv, iw, q, ix, iy, iz, iA, aL, iB, iC, iD, iE, iF, iG, bt, iH int32
	var iI, iJ, bu, aM, av, iK, iL, iM, iN, iO, iP, iQ, aN, iR, cq, iS int32
	var iT, aO, iU, iV, cr, iW, bv, iX, iY, bw, bx, by, iZ, i0, i1, i2 int32
	var i3, i4, bz, i5, i6, i7, i8, i9, ja, aw, jb, jc, jd, k, je, jf int32
	var jg, jh, aP, ji, cs, jj, jk, jl, jm, jn, aQ, jo, jp, jq, jr, bA int32
	var aR, bB, bC, js, jt, ju, jv, jw, jx, jy, bD, jz, ct, jA, jB, bE int32
	var jC, cu, jD, cv, cw, jE, jF, jG, jH, jI, jJ, aS, jK, jL, jM, jN int32
	var jO, jP, aT, jQ, jR, jS, jT, jU, jV, aU, jW, jX, jY, jZ, bF, aV int32
	var bG, bH, j0, j1, j2, j3, j4, j5, j6, bI, j7, cx, j8, j9, bJ, ka int32
	var cy, kb, cz, cA, kc, kd, ke, kf, kg, kh, aW, ki, kj, kk, kl, km int32
	var kn, aX, ko, kp, kq, bK, kr, ks, d, e, f, g, kt, ku, kv, kw int32
	var kx, ky, bL, kz, kA, kB int32
	aY = 0
	cB = m.G1
	if cB == 2 {
		goto r
	}
	j = l0
	bM = aY
	l = aY
s:
	cJ = m.G1
	if cJ == 2 {
		goto t
	}
	c = aY
u:
	cQ = m.G1
	if cQ == 0 {
		goto v
	}
	r = bM
w:
	cS = m.G1
	if r != 0 {
		goto x
	}
	bN = 1
y:
	if bN != 0 {
		goto z
	}
	a1 = r
A:
	cX = m.G1
	if cX == 0 {
		goto B
	}
	s = a1
C:
	cZ = m.G1
	if s != 0 {
		goto D
	}
	bP = 1
E:
	if bP != 0 {
		goto F
	}
	a3 = s
G:
	c4 = m.G1
	if c4 == 0 {
		goto H
	}
	t = a3
I:
	c6 = m.G1
	if t != 0 {
		goto J
	}
	bR = 1
K:
	if bR != 0 {
		goto L
	}
	a5 = t
M:
	db = m.G1
	if db == 0 {
		goto N
	}
	a6 = a5
O:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(c == 3) != 0 {
		goto P
	}
	ax = a6
Q:
	df = m.G1
	if df == 0 {
		goto R
	}
	h = l
S:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(c == 4) != 0 {
		goto T
	}
	n = ax
U:
	dN = m.G1
	if dN == 0 {
		goto V
	}
W:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(c == 5) != 0 {
		goto X
	}
Y:
	er = m.G1
	if er == 0 {
		goto Z
	}
	v = j
aa:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(c == 6) != 0 {
		goto ab
	}
	w = n
ac:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(c == 7) != 0 {
		goto ad
	}
ae:
	ey = m.G1
	if ey == 0 {
		goto af
	}
	x = v
ag:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(c == 8) != 0 {
		goto ah
	}
	y = w
ai:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(c == 9) != 0 {
		goto aj
	}
ak:
	eF = m.G1
	if eF == 0 {
		goto al
	}
	z = x
am:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(c == 10) != 0 {
		goto an
	}
	A = y
ao:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(c == 11) != 0 {
		goto ap
	}
aq:
	eM = m.G1
	if eM == 0 {
		goto ar
	}
	B = z
as:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(c == 12) != 0 {
		goto at
	}
	o = A
au:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(c == 13) != 0 {
		goto av
	}
aw:
	eT = m.G1
	if eT == 0 {
		goto ax
	}
	aD = B
ay:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(c == 14) != 0 {
		goto az
	}
aA:
	ft = m.G1
	if ft == 0 {
		goto aB
	}
	D = aD
aC:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(c == 15) != 0 {
		goto aD
	}
	E = o
aE:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(c == 16) != 0 {
		goto aF
	}
aG:
	fA = m.G1
	if fA == 0 {
		goto aH
	}
	F = D
aI:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(c == 17) != 0 {
		goto aJ
	}
	G = E
aK:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(c == 18) != 0 {
		goto aL
	}
aM:
	fH = m.G1
	if fH == 0 {
		goto aN
	}
	H = F
aO:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(c == 19) != 0 {
		goto aP
	}
	I = G
aQ:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(c == 20) != 0 {
		goto aR
	}
aS:
	fO = m.G1
	if fO == 0 {
		goto aT
	}
	J = H
aU:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(c == 21) != 0 {
		goto aV
	}
	K = I
aW:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(c == 22) != 0 {
		goto aX
	}
aY:
	fV = m.G1
	if fV == 0 {
		goto aZ
	}
	L = J
a0:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(c == 23) != 0 {
		goto a1
	}
	N = K
a2:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(c == 24) != 0 {
		goto a3
	}
a4:
	f2 = m.G1
	if f2 == 0 {
		goto a5
	}
	O = L
a6:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(c == 25) != 0 {
		goto a7
	}
	P = N
a8:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(c == 26) != 0 {
		goto a9
	}
ba:
	f9 = m.G1
	if f9 == 0 {
		goto bb
	}
	Q = O
bc:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(c == 27) != 0 {
		goto bd
	}
	R = P
be:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(c == 28) != 0 {
		goto bf
	}
bg:
	gg = m.G1
	if gg == 0 {
		goto bh
	}
	S = Q
bi:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(c == 29) != 0 {
		goto bj
	}
	T = R
bk:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(c == 30) != 0 {
		goto bl
	}
bm:
	gn = m.G1
	if gn == 0 {
		goto bn
	}
	U = S
bo:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(c == 31) != 0 {
		goto bp
	}
	V = T
bq:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(c == 32) != 0 {
		goto br
	}
bs:
	gv = m.G1
	if gv == 0 {
		goto bt
	}
	W = U
bu:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(c == 33) != 0 {
		goto bv
	}
	X = V
bw:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(c == 34) != 0 {
		goto bx
	}
by:
	gC = m.G1
	if gC == 0 {
		goto bz
	}
	Y = W
bA:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(c == 35) != 0 {
		goto bB
	}
	Z = X
bC:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(c == 36) != 0 {
		goto bD
	}
bE:
	gJ = m.G1
	if gJ == 0 {
		goto bF
	}
	aa = Y
bG:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(c == 37) != 0 {
		goto bH
	}
	ab = Z
bI:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(c == 38) != 0 {
		goto bJ
	}
bK:
	gQ = m.G1
	if gQ == 0 {
		goto bL
	}
	ac = aa
bM:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(c == 39) != 0 {
		goto bN
	}
	ad = ab
bO:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(c == 40) != 0 {
		goto bP
	}
bQ:
	gX = m.G1
	if gX == 0 {
		goto bR
	}
	ae = ac
bS:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(c == 41) != 0 {
		goto bT
	}
	af = ad
bU:
	g2 = m.G1
	if base.B2i32(g2 == 0)|base.B2i32(c == 42) != 0 {
		goto bV
	}
bW:
	g4 = m.G1
	if g4 == 0 {
		goto bX
	}
	ag = ae
bY:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(c == 43) != 0 {
		goto bZ
	}
	ah = af
b0:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(c == 44) != 0 {
		goto b1
	}
b2:
	hb = m.G1
	if hb == 0 {
		goto b3
	}
	ai = ag
b4:
	hd = m.G1
	if base.B2i32(hd == 0)|base.B2i32(c == 45) != 0 {
		goto b5
	}
	aj = ah
b6:
	hg = m.G1
	if base.B2i32(hg == 0)|base.B2i32(c == 46) != 0 {
		goto b7
	}
b8:
	hi = m.G1
	if hi == 0 {
		goto b9
	}
	ak = ai
ca:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(c == 47) != 0 {
		goto cb
	}
	al = aj
cc:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(c == 48) != 0 {
		goto cd
	}
ce:
	hp = m.G1
	if hp == 0 {
		goto cf
	}
	am = ak
cg:
	hr = m.G1
	if base.B2i32(hr == 0)|base.B2i32(c == 49) != 0 {
		goto ch
	}
	p = al
ci:
	hu = m.G1
	if base.B2i32(hu == 0)|base.B2i32(c == 50) != 0 {
		goto cj
	}
ck:
	hw = m.G1
	if hw == 0 {
		goto cl
	}
	aH = am
cm:
	hy = m.G1
	if base.B2i32(hy == 0)|base.B2i32(c == 51) != 0 {
		goto cn
	}
co:
	h6 = m.G1
	if h6 == 0 {
		goto cp
	}
	ao = aH
cq:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(c == 52) != 0 {
		goto cr
	}
	ap = p
cs:
	ib = m.G1
	if base.B2i32(ib == 0)|base.B2i32(c == 53) != 0 {
		goto ct
	}
cu:
	id = m.G1
	if id == 0 {
		goto cv
	}
	aq = ao
cw:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(c == 54) != 0 {
		goto cx
	}
	ar = ap
cy:
	ij = m.G1
	if base.B2i32(ij == 0)|base.B2i32(c == 55) != 0 {
		goto cz
	}
cA:
	il = m.G1
	if il == 0 {
		goto cB
	}
	as = aq
cC:
	in = m.G1
	if base.B2i32(in == 0)|base.B2i32(c == 56) != 0 {
		goto cD
	}
	at = ar
cE:
	iq = m.G1
	if base.B2i32(iq == 0)|base.B2i32(c == 57) != 0 {
		goto cF
	}
cG:
	is = m.G1
	if is == 0 {
		goto cH
	}
	au = as
cI:
	iu = m.G1
	if base.B2i32(iu == 0)|base.B2i32(c == 58) != 0 {
		goto cJ
	}
	q = at
cK:
	ix = m.G1
	if base.B2i32(ix == 0)|base.B2i32(c == 59) != 0 {
		goto cL
	}
cM:
	iz = m.G1
	if iz == 0 {
		goto cN
	}
	aL = au
cO:
	iB = m.G1
	if base.B2i32(iB == 0)|base.B2i32(c == 60) != 0 {
		goto cP
	}
cQ:
	i9 = m.G1
	if i9 == 0 {
		goto cR
	}
	aw = aL
cS:
	jb = m.G1
	if base.B2i32(jb == 0)|base.B2i32(c == 61) != 0 {
		goto cT
	}
	k = q
cU:
	je = m.G1
	if base.B2i32(je == 0)|base.B2i32(c == 62) != 0 {
		goto cV
	}
cW:
	jg = m.G1
	if jg == 0 {
		goto cX
	}
	aP = aw
cY:
	ji = m.G1
	if base.B2i32(ji == 0)|base.B2i32(c == 63) != 0 {
		goto cZ
	}
c0:
	jO = m.G1
	if jO == 0 {
		goto c1
	}
	aT = aP
c2:
	jQ = m.G1
	if base.B2i32(jQ == 0)|base.B2i32(c == 64) != 0 {
		goto c3
	}
c4:
	km = m.G1
	if km == 0 {
		goto c5
	}
	aX = aT
c6:
	ko = m.G1
	if base.B2i32(ko == 0)|base.B2i32(c == 65) != 0 {
		goto c7
	}
	bK = k
c8:
	kr = m.G1
	if base.B2i32(kr == 0)|base.B2i32(c == 66) != 0 {
		goto c9
	}
g:
	m.StepsLeft = b
	return
r:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 12
	cF = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(aZ)))
	cH = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	j = cG
	bM = cI
	l = cH
	goto s
a:
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ku))) = g
	kv = m.G2
	kw = m.G2
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	*(*int32)(unsafe.Add(a, uint32(kv))) = kx + 4
	ky = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = d
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(bL)+8)) = f
	kz = m.G2
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = kB + 12
	m.StepsLeft = b
	return
t:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	c = cP
	goto u
v:
	cR = *(*int32)(unsafe.Add(a, _consts[41]))
	r = cR
	goto w
x:
	bN = cS
	goto y
z:
	cT = m.G1
	bO = 0
	if base.B2i32(cT == bO)|base.B2i32(c == bO) != 0 {
		goto da
	}
	a0 = r
db:
	cW = m.G1
	if cW == 0 {
		goto dc
	}
dd:
	a1 = a0
	goto A
da:
	m.StepsLeft = b - 1
	cU = Fn9994(m, 25245230, 10)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		d = j
		e = r
		f = l
		g = 0
		goto a
	}
	a0 = cU
	goto db
dc:
	*(*int32)(unsafe.Add(a, _consts[41])) = a0
	goto dd
B:
	*(*int32)(unsafe.Add(a, _consts[42])) = a1
	cY = *(*int32)(unsafe.Add(a, _consts[43]))
	s = cY
	goto C
D:
	bP = cZ
	goto E
F:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(c == 1) != 0 {
		goto de
	}
	a2 = s
df:
	c3 = m.G1
	if c3 == 0 {
		goto dg
	}
dh:
	a3 = a2
	goto G
de:
	m.StepsLeft = b - 1
	c1 = Fn9994(m, 25258517, 5)
	a = m.M
	b = m.StepsLeft
	bQ = 1
	c2 = m.G1
	if c2 == bQ {
		d = j
		e = s
		f = l
		g = bQ
		goto a
	}
	a2 = c1
	goto df
dg:
	*(*int32)(unsafe.Add(a, _consts[43])) = a2
	goto dh
H:
	*(*int32)(unsafe.Add(a, _consts[44])) = a3
	c5 = *(*int32)(unsafe.Add(a, _consts[45]))
	t = c5
	goto I
J:
	bR = c6
	goto K
L:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(c == 2) != 0 {
		goto di
	}
	a4 = t
dj:
	da = m.G1
	if da == 0 {
		goto dk
	}
dl:
	a5 = a4
	goto M
di:
	m.StepsLeft = b - 1
	c8 = Fn9994(m, 25275673, 18)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		d = j
		e = t
		f = l
		g = 2
		goto a
	}
	a4 = c8
	goto dj
dk:
	*(*int32)(unsafe.Add(a, _consts[45])) = a4
	goto dl
N:
	m.StepsLeft = b - 1
	bS = Fn10002(m, a5)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[46])) = bS
	a6 = bS
	goto O
P:
	m.StepsLeft = b - 1
	dd = Fn9994(m, 25217991, 6)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		d = j
		e = a6
		f = l
		g = 3
		goto a
	}
	ax = dd
	goto Q
R:
	dg = *(*int32)(unsafe.Add(a, _consts[47]))
	h = dg
	goto S
T:
	di = m.G1
	if di == 2 {
		goto dm
	}
	a8 = j
	a9 = ax
	ay = h
dn:
	dq = m.G1
	if dq == 2 {
		goto do
	}
	ba = 0
dp:
	dx = m.G1
	bT = 0
	if base.B2i32(dx == bT)|base.B2i32(ba == bT) != 0 {
		goto dq
	}
	az = ay
dr:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(ba == 1) != 0 {
		goto ds
	}
dt:
	dC = m.G1
	if dC == 0 {
		goto du
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dM = m.G1
	if dM == 1 {
		d = j
		e = ax
		f = h
		g = 4
		goto a
	}
	n = bX
	goto U
dm:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 12
	dm = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = *(*int32)(unsafe.Add(a, uint32(a7)))
	do = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	a8 = dn
	a9 = do
	ay = dp
	goto dn
i:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = bW
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 4
	dI = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = a8
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = bV
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 12
	bX = 0
	goto h
do:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	ba = dw
	goto dp
dq:
	m.StepsLeft = b - 1
	dy = Fn4437(m, a8, a9, ay)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		bV = ay
		bW = 0
		goto i
	}
	az = dy
	goto dr
ds:
	m.StepsLeft = b - 1
	Fn11119(m, az)
	a = m.M
	b = m.StepsLeft
	bU = 1
	dB = m.G1
	if dB == bU {
		bV = az
		bW = bU
		goto i
	}
	goto dt
du:
	bX = az
	goto h
V:
	*(*int32)(unsafe.Add(a, _consts[48])) = n
	goto W
X:
	bY = 0
	dP = m.G1
	if dP == 2 {
		goto dv
	}
	i = n
	aA = 1283
dw:
	dW = m.G1
	if dW == 2 {
		goto dx
	}
	aB = bY
dy:
	d3 = m.G1
	if d3 != 0 {
		goto dz
	}
	b0 = base.B2i32(i == 0)
dA:
	d4 = m.G1
	if d4 == 0 {
		goto dB
	}
dC:
	d6 = m.G1
	b5 = 0
	if base.B2i32(d6 == b5)|base.B2i32(aB == b5) != 0 {
		goto dD
	}
dE:
	d8 = m.G1
	if d8 == 0 {
		goto j
	}
b:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(aB == 1) != 0 {
		goto dF
	}
dG:
	eb = m.G1
	if eb == 0 {
		goto dH
	}
dI:
	ec = m.G1
	if ec == 0 {
		goto dJ
	}
	bc = i
dK:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(aB == 2) != 0 {
		goto dL
	}
dM:
	eg = m.G1
	if eg == 0 {
		goto dN
	}
j:
	eq = m.G1
	if eq == 1 {
		d = j
		e = n
		f = h
		g = 5
		goto a
	}
	goto Y
dv:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 8
	dT = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(dT)))
	dU = *(*int32)(unsafe.Add(a, uint32(bZ)))
	dV = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	i = dU
	aA = dV
	goto dw
c:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = be
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 4
	em = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = bd
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = aA
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 8
	goto j
dx:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 4
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	aB = d2
	goto dy
dz:
	b0 = bY
	goto dA
dB:
	if b0 != 0 {
		goto b
	}
	if i&3 != 0 {
		goto b
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if b1&31 != 2 {
		goto b
	}
	b2 = 8194
	if b1&b2 == b2 {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(i+68))) = aA
	d5 = *(*int32)(unsafe.Add(a, uint32(i)))
	u = d5
dO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b3 = u | 131072
	if u != b3 {
		goto dP
	}
dQ:
	goto dC
dP:
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	if u == aC {
		goto dR
	}
	b4 = aC
dS:
	*(*int32)(unsafe.Add(a, uint32(i))) = b4
	if aC != u {
		u = aC
		goto dO
	}
	goto dQ
dR:
	b4 = b3
	goto dS
dD:
	m.StepsLeft = b - 1
	Fn4406(m, i, 5032, aA)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		bd = i
		be = 0
		goto c
	}
	goto dE
dF:
	m.StepsLeft = b - 1
	Fn5085(m, i, 2)
	a = m.M
	b = m.StepsLeft
	b6 = 1
	ea = m.G1
	if ea == b6 {
		bd = i
		be = b6
		goto c
	}
	goto dG
dH:
	base.Wasm_trap_unreachable()
	for {
	}
dJ:
	ed = *(*int32)(unsafe.Add(a, _consts[49]))
	bc = ed
	goto dK
dL:
	m.StepsLeft = b - 1
	Fn5082(m, bc, 25192899, 0)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		bd = bc
		be = 2
		goto c
	}
	goto dM
dN:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	es = *(*int32)(unsafe.Add(a, _consts[48]))
	v = es
	goto aa
ab:
	m.StepsLeft = b - 1
	eu = Fn9994(m, 25255280, 10)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		d = v
		e = n
		f = h
		g = 6
		goto a
	}
	w = eu
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn4484(m, v, w, 1284, -1)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		d = v
		e = w
		f = h
		g = 7
		goto a
	}
	goto ae
af:
	ez = *(*int32)(unsafe.Add(a, _consts[48]))
	x = ez
	goto ag
ah:
	m.StepsLeft = b - 1
	eB = Fn9994(m, 25330588, 19)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		d = x
		e = w
		f = h
		g = 8
		goto a
	}
	y = eB
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn4484(m, x, y, 1285, 0)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		d = x
		e = y
		f = h
		g = 9
		goto a
	}
	goto ak
al:
	eG = *(*int32)(unsafe.Add(a, _consts[48]))
	z = eG
	goto am
an:
	m.StepsLeft = b - 1
	eI = Fn9994(m, 25219002, 6)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		d = z
		e = y
		f = h
		g = 10
		goto a
	}
	A = eI
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn4484(m, z, A, 1286, 0)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		d = z
		e = A
		f = h
		g = 11
		goto a
	}
	goto aq
ar:
	eN = *(*int32)(unsafe.Add(a, _consts[48]))
	B = eN
	goto as
at:
	m.StepsLeft = b - 1
	eP = Fn9994(m, 25258517, 5)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		d = B
		e = A
		f = h
		g = 12
		goto a
	}
	o = eP
	goto au
av:
	b8 = 1
	m.StepsLeft = b - 1
	Fn4484(m, B, o, 1287, b8)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == b8 {
		d = B
		e = o
		f = h
		g = 13
		goto a
	}
	goto aw
ax:
	eU = *(*int32)(unsafe.Add(a, _consts[48]))
	aD = eU
	goto ay
az:
	eW = m.G1
	if eW == 2 {
		goto dT
	}
	bg = aD
	aE = 25245256
	C = 25258517
dU:
	e4 = m.G1
	if e4 == 2 {
		goto dV
	}
	aF = 0
dW:
	fb = m.G1
	b9 = 0
	if base.B2i32(fb == b9)|base.B2i32(aF == b9) != 0 {
		goto dX
	}
	aG = aE
dY:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(aF == 1) != 0 {
		goto dZ
	}
	bh = C
d0:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(aF == 2) != 0 {
		goto d1
	}
k:
	fs = m.G1
	if fs == 1 {
		d = aD
		e = o
		f = h
		g = 14
		goto a
	}
	goto aA
dT:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 12
	e0 = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(e0)))
	e1 = *(*int32)(unsafe.Add(a, uint32(bf)))
	e2 = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	bg = e1
	aE = e2
	C = e3
	goto dU
d:
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = bk
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + 4
	fo = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bg
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = bj
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 12
	goto k
dV:
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 - 4
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	aF = fa
	goto dW
dX:
	m.StepsLeft = b - 1
	fc = Fn9995(m, aE)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		bi = aE
		bj = C
		bk = 0
		goto d
	}
	aG = fc
	goto dY
dZ:
	m.StepsLeft = b - 1
	ff = Fn9995(m, C)
	a = m.M
	b = m.StepsLeft
	ca = 1
	fg = m.G1
	if fg == ca {
		bi = aG
		bj = C
		bk = ca
		goto d
	}
	bh = ff
	goto d0
d1:
	m.StepsLeft = b - 1
	Fn11025(m, bg, aG, bh)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		bi = aG
		bj = bh
		bk = 2
		goto d
	}
	goto k
aB:
	fu = *(*int32)(unsafe.Add(a, _consts[48]))
	D = fu
	goto aC
aD:
	m.StepsLeft = b - 1
	fw = Fn9994(m, 25239880, 9)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		d = D
		e = o
		f = h
		g = 15
		goto a
	}
	E = fw
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn4484(m, D, E, 1288, 0)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		d = D
		e = E
		f = h
		g = 16
		goto a
	}
	goto aG
aH:
	fB = *(*int32)(unsafe.Add(a, _consts[48]))
	F = fB
	goto aI
aJ:
	m.StepsLeft = b - 1
	fD = Fn9994(m, 25256438, 10)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		d = F
		e = E
		f = h
		g = 17
		goto a
	}
	G = fD
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn4484(m, F, G, 1289, 0)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		d = F
		e = G
		f = h
		g = 18
		goto a
	}
	goto aM
aN:
	fI = *(*int32)(unsafe.Add(a, _consts[48]))
	H = fI
	goto aO
aP:
	m.StepsLeft = b - 1
	fK = Fn9994(m, 25262822, 11)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		d = H
		e = G
		f = h
		g = 19
		goto a
	}
	I = fK
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn4484(m, H, I, 1290, 0)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		d = H
		e = I
		f = h
		g = 20
		goto a
	}
	goto aS
aT:
	fP = *(*int32)(unsafe.Add(a, _consts[48]))
	J = fP
	goto aU
aV:
	m.StepsLeft = b - 1
	fR = Fn9994(m, 25187786, 11)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		d = J
		e = I
		f = h
		g = 21
		goto a
	}
	K = fR
	goto aW
aX:
	cb = 1
	m.StepsLeft = b - 1
	Fn4484(m, J, K, 1291, cb)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == cb {
		d = J
		e = K
		f = h
		g = 22
		goto a
	}
	goto aY
aZ:
	fW = *(*int32)(unsafe.Add(a, _consts[48]))
	L = fW
	goto a0
a1:
	m.StepsLeft = b - 1
	fY = Fn9994(m, 25249503, 12)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		d = L
		e = K
		f = h
		g = 23
		goto a
	}
	N = fY
	goto a2
a3:
	cc = 1
	m.StepsLeft = b - 1
	Fn4484(m, L, N, 1292, cc)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == cc {
		d = L
		e = N
		f = h
		g = 24
		goto a
	}
	goto a4
a5:
	f3 = *(*int32)(unsafe.Add(a, _consts[48]))
	O = f3
	goto a6
a7:
	m.StepsLeft = b - 1
	f5 = Fn9994(m, 25234817, 9)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		d = O
		e = N
		f = h
		g = 25
		goto a
	}
	P = f5
	goto a8
a9:
	cd = 1
	m.StepsLeft = b - 1
	Fn4484(m, O, P, 1293, cd)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == cd {
		d = O
		e = P
		f = h
		g = 26
		goto a
	}
	goto ba
bb:
	ga = *(*int32)(unsafe.Add(a, _consts[48]))
	Q = ga
	goto bc
bd:
	m.StepsLeft = b - 1
	gc = Fn9994(m, 25169831, 11)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		d = Q
		e = P
		f = h
		g = 27
		goto a
	}
	R = gc
	goto be
bf:
	ce = 1
	m.StepsLeft = b - 1
	Fn4484(m, Q, R, 1294, ce)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == ce {
		d = Q
		e = R
		f = h
		g = 28
		goto a
	}
	goto bg
bh:
	gh = *(*int32)(unsafe.Add(a, _consts[48]))
	S = gh
	goto bi
bj:
	m.StepsLeft = b - 1
	gj = Fn9994(m, 25247209, 10)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		d = S
		e = R
		f = h
		g = 29
		goto a
	}
	T = gj
	goto bk
bl:
	cf = 1
	m.StepsLeft = b - 1
	Fn4484(m, S, T, 1295, cf)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == cf {
		d = S
		e = T
		f = h
		g = 30
		goto a
	}
	goto bm
bn:
	gp = *(*int32)(unsafe.Add(a, _consts[48]))
	U = gp
	goto bo
bp:
	m.StepsLeft = b - 1
	gr = Fn9994(m, 25238849, 12)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == 1 {
		d = U
		e = T
		f = h
		g = 31
		goto a
	}
	V = gr
	goto bq
br:
	cg = 1
	m.StepsLeft = b - 1
	Fn4484(m, U, V, 1296, cg)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == cg {
		d = U
		e = V
		f = h
		g = 32
		goto a
	}
	goto bs
bt:
	gw = *(*int32)(unsafe.Add(a, _consts[48]))
	W = gw
	goto bu
bv:
	m.StepsLeft = b - 1
	gy = Fn9994(m, 25178111, 9)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		d = W
		e = V
		f = h
		g = 33
		goto a
	}
	X = gy
	goto bw
bx:
	ch = 1
	m.StepsLeft = b - 1
	Fn4484(m, W, X, 1297, ch)
	a = m.M
	b = m.StepsLeft
	gB = m.G1
	if gB == ch {
		d = W
		e = X
		f = h
		g = 34
		goto a
	}
	goto by
bz:
	gD = *(*int32)(unsafe.Add(a, _consts[48]))
	Y = gD
	goto bA
bB:
	m.StepsLeft = b - 1
	gF = Fn9994(m, 25233875, 15)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		d = Y
		e = X
		f = h
		g = 35
		goto a
	}
	Z = gF
	goto bC
bD:
	ci = 1
	m.StepsLeft = b - 1
	Fn4484(m, Y, Z, 1298, ci)
	a = m.M
	b = m.StepsLeft
	gI = m.G1
	if gI == ci {
		d = Y
		e = Z
		f = h
		g = 36
		goto a
	}
	goto bE
bF:
	gK = *(*int32)(unsafe.Add(a, _consts[48]))
	aa = gK
	goto bG
bH:
	m.StepsLeft = b - 1
	gM = Fn9994(m, 25219276, 18)
	a = m.M
	b = m.StepsLeft
	gN = m.G1
	if gN == 1 {
		d = aa
		e = Z
		f = h
		g = 37
		goto a
	}
	ab = gM
	goto bI
bJ:
	cj = 1
	m.StepsLeft = b - 1
	Fn4484(m, aa, ab, 1299, cj)
	a = m.M
	b = m.StepsLeft
	gP = m.G1
	if gP == cj {
		d = aa
		e = ab
		f = h
		g = 38
		goto a
	}
	goto bK
bL:
	gR = *(*int32)(unsafe.Add(a, _consts[48]))
	ac = gR
	goto bM
bN:
	m.StepsLeft = b - 1
	gT = Fn9994(m, 25219313, 16)
	a = m.M
	b = m.StepsLeft
	gU = m.G1
	if gU == 1 {
		d = ac
		e = ab
		f = h
		g = 39
		goto a
	}
	ad = gT
	goto bO
bP:
	ck = 1
	m.StepsLeft = b - 1
	Fn4484(m, ac, ad, 1300, ck)
	a = m.M
	b = m.StepsLeft
	gW = m.G1
	if gW == ck {
		d = ac
		e = ad
		f = h
		g = 40
		goto a
	}
	goto bQ
bR:
	gY = *(*int32)(unsafe.Add(a, _consts[48]))
	ae = gY
	goto bS
bT:
	m.StepsLeft = b - 1
	g0 = Fn9994(m, 25219346, 16)
	a = m.M
	b = m.StepsLeft
	g1 = m.G1
	if g1 == 1 {
		d = ae
		e = ad
		f = h
		g = 41
		goto a
	}
	af = g0
	goto bU
bV:
	cl = 1
	m.StepsLeft = b - 1
	Fn4484(m, ae, af, 1301, cl)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == cl {
		d = ae
		e = af
		f = h
		g = 42
		goto a
	}
	goto bW
bX:
	g5 = *(*int32)(unsafe.Add(a, _consts[48]))
	ag = g5
	goto bY
bZ:
	m.StepsLeft = b - 1
	g7 = Fn9994(m, 25174338, 9)
	a = m.M
	b = m.StepsLeft
	g8 = m.G1
	if g8 == 1 {
		d = ag
		e = af
		f = h
		g = 43
		goto a
	}
	ah = g7
	goto b0
b1:
	m.StepsLeft = b - 1
	Fn4484(m, ag, ah, 1302, 2)
	a = m.M
	b = m.StepsLeft
	ha = m.G1
	if ha == 1 {
		d = ag
		e = ah
		f = h
		g = 44
		goto a
	}
	goto b2
b3:
	hc = *(*int32)(unsafe.Add(a, _consts[48]))
	ai = hc
	goto b4
b5:
	m.StepsLeft = b - 1
	he = Fn9994(m, 25339683, 13)
	a = m.M
	b = m.StepsLeft
	hf = m.G1
	if hf == 1 {
		d = ai
		e = ah
		f = h
		g = 45
		goto a
	}
	aj = he
	goto b6
b7:
	cm = 1
	m.StepsLeft = b - 1
	Fn4484(m, ai, aj, 1303, cm)
	a = m.M
	b = m.StepsLeft
	hh = m.G1
	if hh == cm {
		d = ai
		e = aj
		f = h
		g = 46
		goto a
	}
	goto b8
b9:
	hj = *(*int32)(unsafe.Add(a, _consts[48]))
	ak = hj
	goto ca
cb:
	m.StepsLeft = b - 1
	hl = Fn9994(m, 25246944, 5)
	a = m.M
	b = m.StepsLeft
	hm = m.G1
	if hm == 1 {
		d = ak
		e = aj
		f = h
		g = 47
		goto a
	}
	al = hl
	goto cc
cd:
	m.StepsLeft = b - 1
	Fn4484(m, ak, al, 1304, 0)
	a = m.M
	b = m.StepsLeft
	ho = m.G1
	if ho == 1 {
		d = ak
		e = al
		f = h
		g = 48
		goto a
	}
	goto ce
cf:
	hq = *(*int32)(unsafe.Add(a, _consts[48]))
	am = hq
	goto cg
ch:
	m.StepsLeft = b - 1
	hs = Fn9994(m, 25184573, 5)
	a = m.M
	b = m.StepsLeft
	ht = m.G1
	if ht == 1 {
		d = am
		e = al
		f = h
		g = 49
		goto a
	}
	p = hs
	goto ci
cj:
	m.StepsLeft = b - 1
	Fn4484(m, am, p, 1305, 0)
	a = m.M
	b = m.StepsLeft
	hv = m.G1
	if hv == 1 {
		d = am
		e = p
		f = h
		g = 50
		goto a
	}
	goto ck
cl:
	hx = *(*int32)(unsafe.Add(a, _consts[48]))
	aH = hx
	goto cm
cn:
	hz = m.G1
	if hz == 2 {
		goto d2
	}
	bn = aH
	aI = 25221195
	an = 25184573
d3:
	hH = m.G1
	if hH == 2 {
		goto d4
	}
	aJ = 0
d5:
	hO = m.G1
	cn = 0
	if base.B2i32(hO == cn)|base.B2i32(aJ == cn) != 0 {
		goto d6
	}
	aK = aI
d7:
	hR = m.G1
	if base.B2i32(hR == 0)|base.B2i32(aJ == 1) != 0 {
		goto d8
	}
	bo = an
d9:
	hU = m.G1
	if base.B2i32(hU == 0)|base.B2i32(aJ == 2) != 0 {
		goto ea
	}
l:
	h5 = m.G1
	if h5 == 1 {
		d = aH
		e = p
		f = h
		g = 51
		goto a
	}
	goto co
d2:
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC - 12
	hD = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(hD)))
	hE = *(*int32)(unsafe.Add(a, uint32(bm)))
	hF = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	hG = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	bn = hE
	aI = hF
	an = hG
	goto d3
e:
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = br
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 + 4
	h1 = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bn
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = bq
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 + 12
	goto l
d4:
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK - 4
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	aJ = hN
	goto d5
d6:
	m.StepsLeft = b - 1
	hP = Fn9995(m, aI)
	a = m.M
	b = m.StepsLeft
	hQ = m.G1
	if hQ == 1 {
		bp = aI
		bq = an
		br = 0
		goto e
	}
	aK = hP
	goto d7
d8:
	m.StepsLeft = b - 1
	hS = Fn9995(m, an)
	a = m.M
	b = m.StepsLeft
	co = 1
	hT = m.G1
	if hT == co {
		bp = aK
		bq = an
		br = co
		goto e
	}
	bo = hS
	goto d9
ea:
	m.StepsLeft = b - 1
	Fn11025(m, bn, aK, bo)
	a = m.M
	b = m.StepsLeft
	hV = m.G1
	if hV == 1 {
		bp = aK
		bq = bo
		br = 2
		goto e
	}
	goto l
cp:
	h7 = *(*int32)(unsafe.Add(a, _consts[48]))
	ao = h7
	goto cq
cr:
	m.StepsLeft = b - 1
	h9 = Fn9994(m, 25254731, 4)
	a = m.M
	b = m.StepsLeft
	ia = m.G1
	if ia == 1 {
		d = ao
		e = p
		f = h
		g = 52
		goto a
	}
	ap = h9
	goto cs
ct:
	m.StepsLeft = b - 1
	Fn4484(m, ao, ap, 1306, 0)
	a = m.M
	b = m.StepsLeft
	ic = m.G1
	if ic == 1 {
		d = ao
		e = ap
		f = h
		g = 53
		goto a
	}
	goto cu
cv:
	ie = *(*int32)(unsafe.Add(a, _consts[48]))
	aq = ie
	goto cw
cx:
	m.StepsLeft = b - 1
	ih = Fn9994(m, 25328699, 6)
	a = m.M
	b = m.StepsLeft
	ii = m.G1
	if ii == 1 {
		d = aq
		e = ap
		f = h
		g = 54
		goto a
	}
	ar = ih
	goto cy
cz:
	m.StepsLeft = b - 1
	Fn4484(m, aq, ar, 1307, 0)
	a = m.M
	b = m.StepsLeft
	ik = m.G1
	if ik == 1 {
		d = aq
		e = ar
		f = h
		g = 55
		goto a
	}
	goto cA
cB:
	im = *(*int32)(unsafe.Add(a, _consts[48]))
	as = im
	goto cC
cD:
	m.StepsLeft = b - 1
	io = Fn9994(m, 25224573, 8)
	a = m.M
	b = m.StepsLeft
	ip = m.G1
	if ip == 1 {
		d = as
		e = ar
		f = h
		g = 56
		goto a
	}
	at = io
	goto cE
cF:
	cp = 1
	m.StepsLeft = b - 1
	Fn4484(m, as, at, 1308, cp)
	a = m.M
	b = m.StepsLeft
	ir = m.G1
	if ir == cp {
		d = as
		e = at
		f = h
		g = 57
		goto a
	}
	goto cG
cH:
	it = *(*int32)(unsafe.Add(a, _consts[48]))
	au = it
	goto cI
cJ:
	m.StepsLeft = b - 1
	iv = Fn9994(m, 25209476, 6)
	a = m.M
	b = m.StepsLeft
	iw = m.G1
	if iw == 1 {
		d = au
		e = at
		f = h
		g = 58
		goto a
	}
	q = iv
	goto cK
cL:
	m.StepsLeft = b - 1
	Fn4484(m, au, q, 1309, 0)
	a = m.M
	b = m.StepsLeft
	iy = m.G1
	if iy == 1 {
		d = au
		e = q
		f = h
		g = 59
		goto a
	}
	goto cM
cN:
	iA = *(*int32)(unsafe.Add(a, _consts[48]))
	aL = iA
	goto cO
cP:
	iC = m.G1
	if iC == 2 {
		goto eb
	}
	bu = aL
	aM = 25200317
	av = 25209476
ec:
	iK = m.G1
	if iK == 2 {
		goto ed
	}
	aN = 0
ee:
	iR = m.G1
	cq = 0
	if base.B2i32(iR == cq)|base.B2i32(aN == cq) != 0 {
		goto ef
	}
	aO = aM
eg:
	iU = m.G1
	if base.B2i32(iU == 0)|base.B2i32(aN == 1) != 0 {
		goto eh
	}
	bv = av
ei:
	iX = m.G1
	if base.B2i32(iX == 0)|base.B2i32(aN == 2) != 0 {
		goto ej
	}
m:
	i8 = m.G1
	if i8 == 1 {
		d = aL
		e = q
		f = h
		g = 60
		goto a
	}
	goto cQ
eb:
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF - 12
	iG = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(iG)))
	iH = *(*int32)(unsafe.Add(a, uint32(bt)))
	iI = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	iJ = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	bu = iH
	aM = iI
	av = iJ
	goto ec
f:
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = by
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 + 4
	i4 = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bu
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = bx
	i5 = m.G2
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i7 + 12
	goto m
ed:
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN - 4
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	aN = iQ
	goto ee
ef:
	m.StepsLeft = b - 1
	iS = Fn9995(m, aM)
	a = m.M
	b = m.StepsLeft
	iT = m.G1
	if iT == 1 {
		bw = aM
		bx = av
		by = 0
		goto f
	}
	aO = iS
	goto eg
eh:
	m.StepsLeft = b - 1
	iV = Fn9995(m, av)
	a = m.M
	b = m.StepsLeft
	cr = 1
	iW = m.G1
	if iW == cr {
		bw = aO
		bx = av
		by = cr
		goto f
	}
	bv = iV
	goto ei
ej:
	m.StepsLeft = b - 1
	Fn11025(m, bu, aO, bv)
	a = m.M
	b = m.StepsLeft
	iY = m.G1
	if iY == 1 {
		bw = aO
		bx = bv
		by = 2
		goto f
	}
	goto m
cR:
	ja = *(*int32)(unsafe.Add(a, _consts[48]))
	aw = ja
	goto cS
cT:
	m.StepsLeft = b - 1
	jc = Fn9994(m, 25301229, 4)
	a = m.M
	b = m.StepsLeft
	jd = m.G1
	if jd == 1 {
		d = aw
		e = q
		f = h
		g = 61
		goto a
	}
	k = jc
	goto cU
cV:
	m.StepsLeft = b - 1
	Fn4484(m, aw, k, 1310, 0)
	a = m.M
	b = m.StepsLeft
	jf = m.G1
	if jf == 1 {
		d = aw
		e = k
		f = h
		g = 62
		goto a
	}
	goto cW
cX:
	jh = *(*int32)(unsafe.Add(a, _consts[48]))
	aP = jh
	goto cY
cZ:
	cs = 0
	jj = m.G1
	if jj == 2 {
		goto ek
	}
	bA = aP
	aR = 25241641
	bB = 1311
	bC = cs
el:
	js = m.G1
	if js == 2 {
		goto em
	}
	bD = cs
en:
	jz = m.G1
	ct = 0
	if base.B2i32(jz == ct)|base.B2i32(bD == ct) != 0 {
		goto eo
	}
	bE = aR
ep:
	jC = m.G1
	if base.B2i32(jC == 0)|base.B2i32(bD == 1) != 0 {
		goto eq
	}
n:
	jN = m.G1
	if jN == 1 {
		d = aP
		e = k
		f = h
		g = 63
		goto a
	}
	goto c0
ek:
	jk = m.G2
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = jm - 16
	jn = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(jn)))
	jo = *(*int32)(unsafe.Add(a, uint32(aQ)))
	jp = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	jq = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	jr = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	bA = jo
	aR = jp
	bB = jq
	bC = jr
	goto el
o:
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = cw
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI + 4
	jJ = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = bA
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = cv
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = bC
	jK = m.G2
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = jM + 16
	goto n
em:
	jt = m.G2
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = jv - 4
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	bD = jy
	goto en
eo:
	m.StepsLeft = b - 1
	jA = Fn9995(m, aR)
	a = m.M
	b = m.StepsLeft
	jB = m.G1
	if jB == 1 {
		cv = aR
		cw = 0
		goto o
	}
	bE = jA
	goto ep
eq:
	m.StepsLeft = b - 1
	Fn10962(m, bA, bE, bB, bC, 2)
	a = m.M
	b = m.StepsLeft
	cu = 1
	jD = m.G1
	if jD == cu {
		cv = bE
		cw = cu
		goto o
	}
	goto n
c1:
	jP = *(*int32)(unsafe.Add(a, _consts[48]))
	aT = jP
	goto c2
c3:
	jR = m.G1
	if jR == 2 {
		goto er
	}
	bF = aT
	aV = 25241719
	bG = 1312
	bH = 3
es:
	j0 = m.G1
	if j0 == 2 {
		goto et
	}
	bI = 0
eu:
	j7 = m.G1
	cx = 0
	if base.B2i32(j7 == cx)|base.B2i32(bI == cx) != 0 {
		goto ev
	}
	bJ = aV
ew:
	ka = m.G1
	if base.B2i32(ka == 0)|base.B2i32(bI == 1) != 0 {
		goto ex
	}
p:
	kl = m.G1
	if kl == 1 {
		d = aT
		e = k
		f = h
		g = 64
		goto a
	}
	goto c4
er:
	jS = m.G2
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jU - 16
	jV = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(jV)))
	jW = *(*int32)(unsafe.Add(a, uint32(aU)))
	jX = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	jY = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	jZ = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	bF = jW
	aV = jX
	bG = jY
	bH = jZ
	goto es
q:
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = cA
	ke = m.G2
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = kg + 4
	kh = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = bF
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = cz
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = bG
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = bH
	ki = m.G2
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(ki))) = kk + 16
	goto p
et:
	j1 = m.G2
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = j3 - 4
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	bI = j6
	goto eu
ev:
	m.StepsLeft = b - 1
	j8 = Fn9995(m, aV)
	a = m.M
	b = m.StepsLeft
	j9 = m.G1
	if j9 == 1 {
		cz = aV
		cA = 0
		goto q
	}
	bJ = j8
	goto ew
ex:
	m.StepsLeft = b - 1
	Fn10962(m, bF, bJ, bG, bH, 2)
	a = m.M
	b = m.StepsLeft
	cy = 1
	kb = m.G1
	if kb == cy {
		cz = bJ
		cA = cy
		goto q
	}
	goto p
c5:
	kn = *(*int32)(unsafe.Add(a, _consts[48]))
	aX = kn
	goto c6
c7:
	m.StepsLeft = b - 1
	kp = Fn9994(m, 25245241, 9)
	a = m.M
	b = m.StepsLeft
	kq = m.G1
	if kq == 1 {
		d = aX
		e = k
		f = h
		g = 65
		goto a
	}
	bK = kp
	goto c8
c9:
	m.StepsLeft = b - 1
	Fn4484(m, aX, bK, 1313, 0)
	a = m.M
	b = m.StepsLeft
	ks = m.G1
	if ks == 1 {
		d = aX
		e = bK
		f = h
		g = 66
		goto a
	}
	goto g
	goto g
}
func Fn2337(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, is, it, iu, iv, iw, E, ix, iy, iz, iA, iB, iC, iD, iE, iF int32
	var iG, iH, iI, iJ, iK, iL, iM, iN, iO, cw, bI, cx, cy, cz, fM, fN int32
	var cA, cB, fO, cC, cD, cE, eg, cF, cG, cH, cI, iP, iQ, iR, iS, iT int32
	var iU, iV, cJ, iW, fP, eh, ei, ah, iX, ej, b4, cK, dj, dk, dl, cL int32
	var cM, dm, dn, iY, fQ, iZ, i0, i1, fR, i2, i3, bJ, ek, fS, el, i4 int32
	var fT, i5, do, i6, fU, i7, i8, i9, ja, fV, jb, fW, c, fX, b5, A int32
	var B, bK, em, b6, C, en, d, b7, b8, b9, ca, cb, cc, cd, ce, jc int32
	var fY, cN, cf, jd, je, jf, cO, jg, fZ, dp, eo, jh, dq, f0, f1, f2 int32
	var f3, aB, Z, e, ep, aC, eq, ar, ai, be, as, aj, ak, al, am, ji int32
	var jj, jk, I, jl, dr, jm, cP, jn, ds, jo, f4, f5, jp, er, f6, es int32
	var cQ, aD, jq, jr, js, bf, jt, ju, dt, jv, f7, f8, cR, cS, et, jw int32
	var f9, jx, jy, eu, jz, ga, du, gb, gc, gd, ge, gf, ev, ew, jA, gg int32
	var gh, gi, ex, an, ey, J, jB, dv, aa, jC, gj, gk, gl, gm, gn, at int32
	var ay, ab, bg, ez, eA, ac, cg, ch, ci, jD, jE, jF, cj, jG, cT, jH int32
	var gp, dw, eB, jI, gq, gr, gs, gt, eC, dx, jJ, jK, jL, gu, gv, eD int32
	var jM, gw, jN, jO, gx, ao, ap, au, jP, dy, gy, gz, eE, eF, jQ, eG int32
	var jR, jS, jT, jU, jV, gA, jW, jX, ad, dz, jY, jZ, j0, j1, j2, j3 int32
	var j4, gB, j5, j6, dA, gC, j7, j8, gD, dB, j9, gE, ka, eH, eI, eJ int32
	var kb, gF, kc, kd, gG, ke, kf, kg, kh, ki, kj, kk, kl, gH, km, kn int32
	var ko, eK, kp, gI, gJ, az, kq, cU, dC, gK, gL, kr, ks, eL, kt, dD int32
	var gM, dE, eM, cV, cW, ku, kv, kw, gN, dF, kx, cX, ky, gO, eN, cY int32
	var cZ, c0, dG, c1, c2, c3, c4, kz, gP, gQ, dH, gR, gS, gT, gU, gV int32
	var kA, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, eO, kB, g7, g8 int32
	var g9, aE, eP, eQ, aF, ck, bh, bi, aG, aH, bj, bk, bl, bm, kC, dI int32
	var kD, kE, kF, dJ, kG, eR, ha, kH, c5, bn, cl, kI, hb, kJ, kK, kL int32
	var hc, c6, kM, kN, kO, hd, dK, kP, kQ, kR, dL, dM, dN, eS, dO, cm int32
	var dP, dQ, dR, dS, dT, dU, dV, dW, kS, he, hf, dX, N, aI, ae, D int32
	var c7, O, P, Q, R, S, T, U, V, kT, kU, c8, kV, kW, kX, kY int32
	var hg, av, kZ, k0, k1, k2, hh, hi, cn, k3, k4, k5, k6, k7, hj, k8 int32
	var hk, k9, c9, bL, la, hl, lb, lc, ld, le, lf, dY, lg, lh, dZ, li int32
	var lj, lk, eT, ll, lm, hm, ln, lo, hn, ho, hp, hq, d0, lp, lq, da int32
	var lr, ls, lt, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD int32
	var hE, lu, lv, hF, hG, co, bM, bN, bO, bP, aJ, bQ, bR, bS, bT, bU int32
	var bV, bW, bX, lw, hH, hI, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3 int32
	var d1, e4, e5, e6, e7, e8, e9, fa, fb, lx, ly, hJ, fc, hK, fd, fe int32
	var ff, db, fg, hL, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, lz int32
	var d2, hM, hN, hO, aK, cp, aL, aM, aN, aq, aO, aw, aP, aQ, aR, aS int32
	var aT, aU, aV, aW, aX, aY, aZ, lA, lB, dc, lC, hP, lD, lE, lF, hQ int32
	var fs, lG, lH, lI, hR, hS, H, hT, bo, bp, bq, br, bs, G, bt, bu int32
	var bv, bw, bx, by, bz, bA, bB, bC, bD, lJ, lK, lL, hU, lM, hV, lN int32
	var dd, lO, hW, lP, lQ, lR, lS, lT, d3, lU, lV, d4, lW, lX, lY, ft int32
	var lZ, l5, l6, l7, l8, hX, hY, hZ, fu, l9, ma, d5, mb, mc, W, bY int32
	var bE, a0, K, bZ, a1, a2, a3, ax, X, a4, a5, aA, a6, a7, a8, a9 int32
	var ba, md, h0, h1, h2, fv, me, fw, mf, mg, mh, mi, mj, h3, mk, ml int32
	var af, d6, mm, mn, mo, mp, mq, mr, ms, h4, mt, mu, d7, h5, mv, mw int32
	var h6, d8, mx, h7, my, fx, fy, fz, mz, h8, mA, mB, h9, mC, mD, mE int32
	var mF, mG, mH, mI, mJ, ia, mK, mL, mM, fA, mN, bb, mO, fB, mP, mQ int32
	var fC, mR, mS, mT, ag, mU, d9, mV, mW, ea, mX, eb, mY, ib, ec, mZ int32
	var fD, cq, ic, id, ie, ig, fE, ih, ii, ij, fF, ik, il, m0, de, im int32
	var in, cr, m1, m2, m3, cs, m4, fG, fH, m5, io, ed, m6, m7, m8, ee int32
	var m9, ip, na, ct, cu, nb, f, g, h, i, j, k, l, n, o, p int32
	var q, r, s, t, u, v, w, x, y, nc, nd, ne, nf, ng, nh, F int32
	var ni, nj, nk int32
	var nl, df, cv, bF, b0, fI, b1, b2, dg, dh, iq, bG, ef, Y, ir, b3 int64
	var fJ, fK, bc, bH, bd, di, fL, z int64
	_, _, _, _ = lm, ln, l5, l7
	L = 0
	is = m.G1
	if is == 2 {
		goto v
	}
	cw = l0
	bI = l1
	cx = l2
	cy = l3
	cz = l4
	fM = L
	fN = L
	cA = L
	cB = L
	fO = L
	cC = L
	cD = L
	cE = L
	df = 0
	eg = L
	cF = L
	cG = L
	cH = L
	cI = L
w:
	iP = m.G1
	if iP == 2 {
		goto x
	}
	cJ = L
y:
	iW = m.G1
	if iW == 0 {
		goto z
	}
	ei = fN
	ah = fO
A:
	iX = m.G1
	if iX == 0 {
		goto B
	}
	cL = cw
	cM = fM
	dm = ei
	dn = eg
C:
	iY = m.G1
	fQ = 0
	if base.B2i32(iY == fQ)|base.B2i32(cJ == fQ) != 0 {
		goto D
	}
E:
	i0 = m.G1
	if i0 == 0 {
		goto F
	}
G:
	i1 = m.G1
	if base.B2i32(i1 == 0)|base.B2i32(cJ == 1) != 0 {
		goto H
	}
I:
	i3 = m.G1
	if i3 == 0 {
		ct = cM
		cu = ah
		goto b
	}
	bJ = cL
	ek = cM
	fS = dm
	el = dn
J:
	i4 = m.G1
	if i4 == 0 {
		goto K
	}
	do = fS
L:
	i6 = m.G1
	if do != 0 {
		goto M
	}
	fU = 1
N:
	if fU != 0 {
		goto O
	}
P:
	ja = m.G1
	if ja == 0 {
		goto Q
	}
m:
	if bI != 0 {
		goto R
	}
	fV = 25404565
S:
	jb = m.G1
	if jb != 0 {
		goto T
	}
	fW = fV
U:
	c = bJ
	fX = bI
	b5 = cx
	A = cy
	B = cz
	bK = fW
	em = do
	b6 = cA
	C = cJ
	en = cB
	d = ah
	b7 = cC
	b8 = cD
	b9 = cE
	cv = df
	ca = el
	cb = cF
	cc = cG
	cd = cH
	ce = cI
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jc = m.G1
	if jc == 0 {
		goto W
	}
	cN = fX
	cf = em
X:
	jd = m.G1
	if base.B2i32(jd == 0)|base.B2i32(C == 3) != 0 {
		goto Y
	}
	cO = en
Z:
	jg = m.G1
	if jg == 0 {
		goto aa
	}
	dp = cN
	eo = bK
ab:
	jh = m.G1
	if jh == 0 {
		goto ac
	}
	f0 = dp
	f1 = b6
	f2 = b9
	f3 = ca
ad:
	aB = f0
	Z = b5
	e = eo
	ep = cf
	aC = f1
	eq = cO
	ar = b7
	ai = b8
	be = f2
	bF = cv
	as = f3
	aj = cb
	ak = cc
	al = cd
	am = ce
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ji = m.G1
	if base.B2i32(ji == 0)|base.B2i32(C == 4) != 0 {
		goto af
	}
	I = eq
ag:
	jl = m.G1
	if jl != 0 {
		goto ah
	}
	dr = base.B2i32(Z == 0)
ai:
	jm = m.G1
	if jm == 0 {
		goto aj
	}
	cP = dr
ak:
	jn = m.G1
	if jn == 0 {
		goto al
	}
	es = aB
	cQ = cP
	aD = be
	b0 = bF
am:
	jq = m.G1
	if base.B2i32(jq == 0)|base.B2i32(C == 5) != 0 {
		goto an
	}
	bf = aC
ao:
	jt = m.G1
	if jt == 0 {
		goto ap
	}
	dt = es
aq:
	jv = m.G1
	if jv == 0 {
		goto ar
	}
	f7 = dt
	f8 = cQ
as:
	cR = f7
	cS = f8
	et = ar
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jw = m.G1
	if base.B2i32(jw == 0)|base.B2i32(C == 6) != 0 {
		goto au
	}
	eu = et
av:
	jz = m.G1
	if jz == 0 {
		goto aw
	}
	gc = cR
	gd = cS
	ge = eu
ax:
	gf = gc
	ev = gd
	ew = ge
ay:
	jA = m.G1
	if jA == 0 {
		goto az
	}
	gh = gf
aA:
	gi = gh
	ex = ev
	an = bf
	ey = ew
	J = aD
	fI = b0
aB:
	jB = m.G1
	if jB == 0 {
		goto aC
	}
	dv = gi
	aa = as
aD:
	jC = m.G1
	if jC == 0 {
		goto aE
	}
	gl = dv
	gm = ex
	gn = aj
aF:
	at = gl
	ay = Z
	ab = gm
	bg = I
	ez = ey
	eA = ai
	b1 = fI
	ac = gn
	cg = ak
	ch = al
	ci = am
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(C == 7) != 0 {
		goto aH
	}
	cj = eA
aI:
	jG = m.G1
	if jG == 0 {
		goto aJ
	}
	cT = ez
aK:
	jH = m.G1
	if jH == 0 {
		goto aL
	}
	dw = cT
	eB = cj
aM:
	jI = m.G1
	if jI == 0 {
		goto aN
	}
	eC = dw
	dx = eB
aO:
	jJ = m.G1
	if base.B2i32(jJ == 0)|base.B2i32(C == 8) != 0 {
		goto aP
	}
aQ:
	jL = m.G1
	if jL != 0 {
		goto aR
	}
	gu = 27715416
aS:
	gv = eC
	eD = gu
aT:
	jM = m.G1
	if jM == 0 {
		goto aU
	}
	gx = gv
	ao = eD
	ap = ch
	au = ci
aV:
	jP = m.G1
	if jP|ap == 0 {
		goto aW
	}
	eE = gx
	eF = cg
aX:
	jQ = m.G1
	if base.B2i32(jQ == 0)|base.B2i32(C == 9) != 0 {
		goto aY
	}
	gI = eF
aZ:
	gJ = eE
	az = gI
a0:
	kq = m.G1
	if kq == 0 {
		goto a1
	}
	dE = at
	eM = ay
	cV = bg
	cW = gJ
	dg = b1
a2:
	ku = m.G1
	if base.B2i32(ku == 0)|base.B2i32(C == 10) != 0 {
		goto a3
	}
a4:
	kw = m.G1
	if kw == 0 {
		goto a5
	}
	cY = dE
	cZ = eM
	c0 = cV
	dG = cW
	c1 = ao
	dh = dg
	c2 = az
	c3 = ap
	c4 = au
h:
	kz = m.G1
	if kz == 0 {
		goto a6
	}
	gS = cY
	gT = ab
	gU = dG
	gV = ac
a7:
	kA = m.G1
	if kA != 0 {
		goto a8
	}
	gW = J
a9:
	gX = gS
	gY = cZ
	gZ = gT
	g0 = c0
	g1 = gU
	g2 = c1
	iq = dh
	g3 = gV
	g4 = c2
	g5 = c3
	g6 = c4
	eO = gW
ba:
	kB = m.G1
	if kB == 0 {
		goto bb
	}
	g8 = gX
bc:
	g9 = g8
	aE = gY
	eP = eO
	eQ = gZ
	aF = an
	ck = g0
	bh = g1
	bi = g2
	aG = J
	bG = iq
	aH = aa
	bj = g3
	bk = g4
	bl = g5
	bm = g6
bd:
	kC = m.G1
	if kC != 0 {
		goto be
	}
	dI = 1
bf:
	kD = m.G1
	if base.B2i32(kD == 0)|base.B2i32(C == 11) != 0 {
		goto bg
	}
	dJ = eQ
bh:
	kG = m.G1
	if kG == 0 {
		goto bi
	}
	c5 = dI
	bn = eP
	cl = dJ
bj:
	kI = m.G1
	if c5 != 0 {
		goto bk
	}
	hb = 1
bl:
	if hb != 0 {
		goto bm
	}
	c6 = c5
bn:
	kM = m.G1
	if base.B2i32(kM == 0)|base.B2i32(C == 13) != 0 {
		goto bo
	}
bp:
	kO = m.G1
	if kO == 0 {
		goto bq
	}
	dK = ck
br:
	kP = m.G1
	if base.B2i32(kP == 0)|base.B2i32(C == 14) != 0 {
		goto bs
	}
bt:
	kR = m.G1
	if kR == 0 {
		H = c
		hT = c6
		bo = aE
		bp = A
		bq = B
		br = bn
		bs = cl
		G = aF
		bt = C
		bu = dK
		bv = d
		bw = bh
		bx = bi
		by = aG
		bH = bG
		bz = aH
		bA = bj
		bB = bk
		bC = bl
		bD = bm
		goto bu
	}
	dL = c6
	dM = aE
	dN = bn
	eS = cl
	dO = aF
	cm = dK
	dP = bh
	dQ = bi
	dR = aG
	ef = bG
	dS = aH
	dT = bj
	dU = bk
	dV = bl
	dW = bm
n:
	kS = m.G1
	if kS == 0 {
		goto bv
	}
	hf = eS
bw:
	dX = dL
	N = dM
	aI = dN
	ae = hf
	D = dO
	c7 = cm
	O = dP
	P = dQ
	Q = dR
	Y = ef
	R = dS
	S = dT
	T = dU
	U = dV
	V = dW
i:
	kT = m.G1
	if kT == 0 {
		goto bx
	}
	c8 = dX
by:
	kV = m.G1
	if kV|c8 != 0 {
		goto bz
	}
	av = 0
bA:
	kZ = m.G1
	if base.B2i32(kZ == 0)|base.B2i32(C == 16) != 0 {
		goto bB
	}
bC:
	k1 = m.G1
	if k1 == 0 {
		goto bD
	}
	c9 = c8
	bL = aI
bE:
	la = m.G1
	if c9 != 0 {
		goto bF
	}
	hl = 1
bG:
	if hl != 0 {
		goto bH
	}
bI:
	le = m.G1
	if le == 0 {
		goto bJ
	}
	dY = c9
bK:
	lg = m.G1
	if lg == 0 {
		goto bL
	}
	dZ = dY
bM:
	li = m.G1
	if base.B2i32(li == 0)|base.B2i32(C == 18) != 0 {
		goto bN
	}
	eT = dZ
bO:
	ll = m.G1
	if ll == 0 {
		goto bP
	}
	ho = eT
	hp = ae
bQ:
	hq = ho
	d0 = hp
bR:
	lp = m.G1
	if lp == 0 {
		goto bS
	}
	da = hq
bT:
	lr = m.G1
	if base.B2i32(lr == 0)|base.B2i32(C == 19) != 0 {
		goto bU
	}
bV:
	lt = m.G1
	if lt == 0 {
		co = da
		bM = N
		bN = bL
		bO = d0
		bP = D
		aJ = av
		bQ = O
		bR = P
		bS = Q
		b3 = Y
		bT = R
		bU = S
		bV = T
		bW = U
		bX = V
		goto c
	}
	hr = da
	hs = N
	ht = bL
	hu = d0
	hv = D
	hw = av
	hx = O
	hy = P
	hz = Q
	ir = Y
	hA = R
	hB = S
	hC = T
	hD = U
	hE = V
bW:
	lu = m.G1
	if lu == 0 {
		goto bX
	}
	hF = ht
	hG = hw
bY:
	co = hr
	bM = hs
	bN = hF
	bO = hu
	bP = hv
	aJ = hG
	bQ = hx
	bR = hy
	bS = hz
	b3 = ir
	bT = hA
	bU = hB
	bV = hC
	bW = hD
	bX = hE
c:
	lw = m.G1
	if lw == 0 {
		goto bZ
	}
	hI = co
b0:
	eU = c
	eV = hI
	eW = bM
	eX = A
	eY = B
	eZ = bN
	e0 = bO
	e1 = bP
	e2 = C
	e3 = aJ
	d1 = d
	e4 = bQ
	e5 = bR
	e6 = bS
	fJ = b3
	e7 = bT
	e8 = bU
	e9 = bV
	fa = bW
	fb = bX
o:
	lx = m.G1
	if lx == 0 {
		goto b1
	}
	hJ = eZ
b2:
	fc = eU
	hK = eV
	fd = eW
	fe = eX
	ff = eY
	db = hJ
	fg = e0
	hL = e1
	fh = e2
	fi = e3
	fj = d1
	fk = e4
	fl = e5
	fm = e6
	fK = fJ
	fn = e7
	fo = e8
	fp = e9
	fq = fa
	fr = fb
b3:
	lz = m.G1
	if lz == 0 {
		goto b4
	}
	hN = hK
	hO = hL
b5:
	aK = fc
	cp = hN
	aL = fd
	aM = fe
	aN = ff
	aq = db
	aO = fg
	aw = hO
	aP = fh
	aQ = fi
	aR = fj
	aS = fk
	aT = fl
	aU = fm
	bc = fK
	aV = fn
	aW = fo
	aX = fp
	aY = fq
	aZ = fr
d:
	lA = m.G1
	if lA == 0 {
		goto b6
	}
	dc = cp
b7:
	lC = m.G1
	if dc != 0 {
		goto b8
	}
	hP = 1
b9:
	if hP != 0 {
		goto ca
	}
	fs = dc
cb:
	lG = m.G1
	if base.B2i32(lG == 0)|base.B2i32(aP == 21) != 0 {
		goto cc
	}
cd:
	lI = m.G1
	if lI == 0 {
		goto ce
	}
	hS = fs
cf:
	H = aK
	hT = hS
	bo = aL
	bp = aM
	bq = aN
	br = aq
	bs = aO
	G = aw
	bt = aP
	bu = aQ
	bv = aR
	bw = aS
	bx = aT
	by = aU
	bH = bc
	bz = aV
	bA = aW
	bB = aX
	bC = aY
	bD = aZ
bu:
	lJ = m.G1
	if lJ == 0 {
		goto cg
	}
	dd = hT
ch:
	lO = m.G1
	if dd != 0 {
		goto ci
	}
	hW = 1
cj:
	if hW != 0 {
		goto ck
	}
cl:
	lS = m.G1
	if lS == 0 {
		goto cm
	}
	d3 = dd
cn:
	lU = m.G1
	if lU == 0 {
		goto co
	}
	d4 = d3
cp:
	lW = m.G1
	if base.B2i32(lW == 0)|base.B2i32(bt == 23) != 0 {
		goto cq
	}
	ft = br
cr:
	lZ = m.G1
	if lZ == 0 {
		goto cs
	}
	hY = d4
ct:
	hZ = hY
	fu = ft
cu:
	l9 = m.G1
	if l9 == 0 {
		goto cv
	}
	d5 = hZ
cw:
	mb = m.G1
	if base.B2i32(mb == 0)|base.B2i32(bt == 24) != 0 {
		goto cx
	}
cy:
	W = H
	bY = d5
	bE = bo
	a0 = bp
	K = bq
	bZ = fu
	a1 = bs
	a2 = G
	a3 = bt
	ax = bu
	X = bv
	a4 = bw
	a5 = bx
	aA = by
	bd = bH
	a6 = bz
	a7 = bA
	a8 = bB
	a9 = bC
	ba = bD
e:
	md = m.G1
	if md == 0 {
		goto cz
	}
	fv = bY
cA:
	me = m.G1
	if base.B2i32(me == 0)|base.B2i32(a3 == 25) != 0 {
		goto cB
	}
	bb = bZ
cC:
	mO = m.G1
	if mO != 0 {
		goto cD
	}
	fB = base.B2i32(K == 0)
cE:
	mP = m.G1
	if mP == 0 {
		goto cF
	}
	fC = fB
cG:
	mR = m.G1
	if base.B2i32(mR == 0)|base.B2i32(a3 == 26) != 0 {
		goto cH
	}
	ag = fC
cI:
	mU = m.G1
	if mU != 0 {
		goto cJ
	}
	d9 = base.B2i32(ag == 0)
cK:
	mV = m.G1
	if mV == 0 {
		goto cL
	}
	cr = a1
	di = bd
cM:
	m1 = m.G1
	if base.B2i32(m1 == 0)|base.B2i32(a3 == 27) != 0 {
		goto cN
	}
	cs = aA
cO:
	m4 = m.G1
	if m4 == 0 {
		goto cP
	}
	fG = cr
	fH = cs
	fL = di
p:
	m5 = m.G1
	if m5 == 0 {
		goto cQ
	}
	ed = bb
cR:
	m6 = m.G1
	if base.B2i32(m6 == 0)|base.B2i32(a3 == 28) != 0 {
		goto cS
	}
cT:
	m8 = m.G1
	if m8 == 0 {
		ct = ed
		cu = X
		goto b
	}
	ee = ed
q:
	m9 = m.G1
	if m9|K == 0 {
		ct = ee
		cu = X
		goto b
	}
	ip = ee
cU:
	na = m.G1
	if na == 0 {
		goto cV
	}
cW:
	ct = ip
	cu = X
b:
	nb = m.G1
	if nb == 0 {
		goto cX
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iv - 80
	iw = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(iw)))
	ix = *(*int32)(unsafe.Add(a, uint32(E)))
	iy = *(*int32)(unsafe.Add(a, uint32(E)+8))
	iz = *(*int32)(unsafe.Add(a, uint32(E)+12))
	iA = *(*int32)(unsafe.Add(a, uint32(E)+16))
	iB = *(*int32)(unsafe.Add(a, uint32(E)+20))
	iC = *(*int32)(unsafe.Add(a, uint32(E)+24))
	iD = *(*int32)(unsafe.Add(a, uint32(E)+28))
	iE = *(*int32)(unsafe.Add(a, uint32(E)+32))
	iF = *(*int32)(unsafe.Add(a, uint32(E)+36))
	iG = *(*int32)(unsafe.Add(a, uint32(E)+40))
	iH = *(*int32)(unsafe.Add(a, uint32(E)+44))
	iI = *(*int32)(unsafe.Add(a, uint32(E)+48))
	nl = *(*int64)(unsafe.Add(a, uint32(E)+52))
	iJ = *(*int32)(unsafe.Add(a, uint32(E)+60))
	iK = *(*int32)(unsafe.Add(a, uint32(E)+64))
	iL = *(*int32)(unsafe.Add(a, uint32(E)+68))
	iM = *(*int32)(unsafe.Add(a, uint32(E)+72))
	iN = *(*int32)(unsafe.Add(a, uint32(E)+76))
	iO = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cw = ix
	bI = iO
	cx = iy
	cy = iz
	cz = iA
	fM = iB
	fN = iC
	cA = iD
	cB = iF
	fO = iE
	cC = iG
	cD = iI
	cE = iH
	df = nl
	eg = iJ
	cF = iK
	cG = iM
	cH = iL
	cI = iN
	goto w
a:
	nc = m.G2
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	*(*int32)(unsafe.Add(a, uint32(nd))) = y
	ne = m.G2
	nf = m.G2
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	*(*int32)(unsafe.Add(a, uint32(ne))) = ng + 4
	nh = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(nh)))
	*(*int32)(unsafe.Add(a, uint32(F))) = f
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(F)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(F)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(F)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(F)+48)) = r
	*(*int64)(unsafe.Add(a, uint32(F)+52)) = z
	*(*int32)(unsafe.Add(a, uint32(F)+60)) = t
	*(*int32)(unsafe.Add(a, uint32(F)+64)) = u
	*(*int32)(unsafe.Add(a, uint32(F)+68)) = w
	*(*int32)(unsafe.Add(a, uint32(F)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(F)+76)) = x
	ni = m.G2
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(ni))) = nk + 80
	m.StepsLeft = b
	return 0
x:
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS - 4
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	cJ = iV
	goto y
z:
	fP = m.G0
	eh = fP - 32
	m.G0 = eh
	*(*int32)(unsafe.Add(a, uint32(eh)+24)) = 0
	ei = fP
	ah = eh
	goto A
B:
	if cw == 0 {
		goto cY
	}
	ej = 25285412
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(cw)+93)))
	cK = b4 - 109
	switch cK {
	case 0:
		goto cZ
	case 1, 2, 3, 4, 5, 6, 7, 8:
		dj = ej
		dk = b4
		dl = cK
		goto j
	case 9:
		bJ = cw
		ek = ej
		fS = b4
		el = cK
		goto J
	default:
	}
	if b4 != 186 {
		dj = ej
		dk = b4
		dl = cK
		goto j
	}
cZ:
	dj = 25291175
	dk = b4
	dl = cK
j:
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = dj
	cL = ah + 16
	cM = 21
	dm = dk
	dn = dl
	goto C
cY:
	dj = 25316354
	dk = ei
	dl = eg
	goto j
D:
	m.StepsLeft = b - 1
	Fn2268(m, 21, 25215458, cL)
	a = m.M
	b = m.StepsLeft
	iZ = m.G1
	if iZ == 1 {
		f = cL
		g = bI
		h = cx
		i = cy
		j = cz
		k = cM
		l = dm
		n = cA
		o = cB
		p = ah
		q = cC
		r = cD
		s = cE
		z = df
		t = dn
		u = cF
		v = cG
		w = cH
		x = cI
		y = 0
		goto a
	}
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = 25337896
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = 145953
	*(*int32)(unsafe.Add(a, uint32(ah))) = 25261612
	goto G
H:
	m.StepsLeft = b - 1
	Fn2268(m, 21, 25303458, ah)
	a = m.M
	b = m.StepsLeft
	fR = 1
	i2 = m.G1
	if i2 == fR {
		f = cL
		g = bI
		h = cx
		i = cy
		j = cz
		k = cM
		l = dm
		n = cA
		o = cB
		p = ah
		q = cC
		r = cD
		s = cE
		z = df
		t = dn
		u = cF
		v = cG
		w = cH
		x = cI
		y = fR
		goto a
	}
	goto I
K:
	fT = 0
	*(*int32)(unsafe.Add(a, uint32(bJ)+64)) = fT
	i5 = *(*int32)(unsafe.Add(a, uint32(bJ)+312))
	do = base.B2i32(i5 == fT)
	goto L
M:
	fU = i6
	goto N
O:
	i7 = m.G1
	if base.B2i32(i7 == 0)|base.B2i32(cJ == 2) != 0 {
		goto c0
	}
c1:
	i9 = m.G1
	if i9 == 0 {
		goto m
	}
	goto P
c0:
	m.StepsLeft = b - 1
	Fn2354(m, bJ, 0)
	a = m.M
	b = m.StepsLeft
	i8 = m.G1
	if i8 == 1 {
		f = bJ
		g = bI
		h = cx
		i = cy
		j = cz
		k = ek
		l = do
		n = cA
		o = cB
		p = ah
		q = cC
		r = cD
		s = cE
		z = df
		t = el
		u = cF
		v = cG
		w = cH
		x = cI
		y = 2
		goto a
	}
	goto c1
Q:
	*(*int32)(unsafe.Add(a, uint32(bJ)+68)) = -1
	goto m
R:
	fV = bI
	goto S
T:
	fW = ek
	goto U
W:
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	if fY != 0 {
		cN = d + 28
		cf = d + 24
		goto X
	}
	eU = c
	eV = fY
	eW = b5
	eX = A
	eY = B
	eZ = bK
	e0 = em
	e1 = b6
	e2 = C
	e3 = 0
	d1 = d
	e4 = b7
	e5 = b8
	e6 = b9
	fJ = cv
	e7 = ca
	e8 = cb
	e9 = cc
	fa = cd
	fb = ce
	goto o
Y:
	m.StepsLeft = b - 1
	je = Fn2333(m, c, bK, -1, 128, 0, cf, cN)
	a = m.M
	b = m.StepsLeft
	jf = m.G1
	if jf == 1 {
		f = c
		g = cN
		h = b5
		i = A
		j = B
		k = bK
		l = cf
		n = b6
		o = en
		p = d
		q = b7
		r = b8
		s = b9
		z = cv
		t = ca
		u = cb
		v = cc
		w = cd
		x = ce
		y = 3
		goto a
	}
	cO = je
	goto Z
aa:
	if cO != 0 {
		eU = c
		eV = cN
		eW = b5
		eX = A
		eY = B
		eZ = bK
		e0 = cf
		e1 = b6
		e2 = C
		e3 = cO
		d1 = d
		e4 = b7
		e5 = b8
		e6 = b9
		fJ = cv
		e7 = ca
		e8 = cb
		e9 = cc
		fa = cd
		fb = ce
		goto o
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dp = base.B2i32(fZ == 0)
	eo = fZ
	goto ab
ac:
	if dp != 0 {
		hr = dp
		hs = b5
		ht = eo
		hu = cf
		hv = b6
		hw = cO
		hx = b7
		hy = b8
		hz = b9
		ir = cv
		hA = ca
		hB = cb
		hC = cc
		hD = cd
		hE = ce
		goto bW
	}
	dq = 0
	f0 = dq
	f1 = dq
	f2 = dq
	f3 = dq
	goto ad
af:
	m.StepsLeft = b - 1
	jj = Fn2334(m, e)
	a = m.M
	b = m.StepsLeft
	jk = m.G1
	if jk == 1 {
		f = c
		g = aB
		h = Z
		i = A
		j = B
		k = e
		l = ep
		n = aC
		o = eq
		p = d
		q = ar
		r = ai
		s = be
		z = bF
		t = as
		u = aj
		v = ak
		w = al
		x = am
		y = 4
		goto a
	}
	I = jj
	goto ag
ah:
	dr = ep
	goto ai
aj:
	if dr != 0 {
		dL = aB
		dM = Z
		dN = e
		eS = dr
		dO = aC
		cm = I
		dP = ar
		dQ = ai
		dR = be
		ef = bF
		dS = as
		dT = aj
		dU = ak
		dV = al
		dW = am
		goto n
	}
	cP = base.B2i32(I == 100)
	goto ak
al:
	if cP == 0 {
		goto c2
	}
	if aB != 0 {
		gi = aB
		ex = cP
		an = aC
		ey = ar
		J = be
		fI = bF
		goto aB
	}
	f5 = cP
c3:
	if e != 0 {
		goto c4
	}
	er = 0
c5:
	f6 = er<<3 | 4
	es = f6
	cQ = f5
	aD = er
	b0 = base.I64_extend_i32_u(f6)
	goto am
c2:
	ds = base.B2i32(I != 101)
	if I != 101 {
		dX = aB
		N = Z
		aI = e
		ae = ds
		D = aC
		c7 = I
		O = ar
		P = ai
		Q = be
		Y = bF
		R = as
		S = aj
		T = ak
		U = al
		V = am
		goto i
	}
	if aB != 0 {
		dX = aB
		N = Z
		aI = e
		ae = ds
		D = aC
		c7 = I
		O = ar
		P = ai
		Q = be
		Y = bF
		R = as
		S = aj
		T = ak
		U = al
		V = am
		goto i
	}
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+33)))
	f4 = jo & 1
	if f4 != 0 {
		f5 = ds
		goto c3
	}
	dX = f4
	N = Z
	aI = e
	ae = ds
	D = aC
	c7 = I
	O = ar
	P = ai
	Q = be
	Y = bF
	R = as
	S = aj
	T = ak
	U = al
	V = am
	goto i
c4:
	jp = int32(*(*uint16)(unsafe.Add(a, uint32(e)+144)))
	er = jp
	goto c5
an:
	m.StepsLeft = b - 1
	jr = Fn2302(m, c, b0)
	a = m.M
	b = m.StepsLeft
	js = m.G1
	if js == 1 {
		f = c
		g = es
		h = Z
		i = A
		j = B
		k = e
		l = cQ
		n = aC
		o = I
		p = d
		q = ar
		r = ai
		s = aD
		z = b0
		t = as
		u = aj
		v = ak
		w = al
		x = am
		y = 5
		goto a
	}
	bf = jr
	goto ao
ap:
	ju = base.B2i32(bf == 0)
	if bf == 0 {
		fc = c
		hK = ju
		fd = Z
		fe = A
		ff = B
		db = e
		fg = cQ
		hL = bf
		fh = C
		fi = I
		fj = d
		fk = ar
		fl = ai
		fm = aD
		fK = b0
		fn = as
		fo = aj
		fp = ak
		fq = al
		fr = am
		goto b3
	}
	dt = base.B2i32(aD == 0)
	goto aq
ar:
	if dt != 0 {
		gf = dt
		ev = cQ
		ew = ar
		goto ay
	}
	f7 = 0
	f8 = bf
	goto as
au:
	f9 = 0
	m.StepsLeft = b - 1
	jx = Fn2355(m, e, cR, f9, f9)
	a = m.M
	b = m.StepsLeft
	jy = m.G1
	if jy == 1 {
		f = c
		g = cR
		h = Z
		i = A
		j = B
		k = e
		l = cS
		n = bf
		o = I
		p = d
		q = et
		r = ai
		s = aD
		z = b0
		t = as
		u = aj
		v = ak
		w = al
		x = am
		y = 6
		goto a
	}
	eu = jx
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(cS))) = eu
	ga = cS + 4
	du = cR + 1
	gb = base.B2i32(aD != du)
	if aD != du {
		cR = du
		cS = ga
		et = gb
		goto at
	}
	gc = du
	gd = ga
	ge = gb
	goto ax
az:
	gg = base.B2i32(I != 100)
	if I != 100 {
		g9 = gg
		aE = Z
		eP = e
		eQ = ev
		aF = bf
		ck = I
		bh = ew
		bi = ai
		aG = aD
		bG = b0
		aH = as
		bj = aj
		bk = ak
		bl = al
		bm = am
		goto bd
	}
	gh = gg
	goto aA
aC:
	dv = base.B2i32(0 < J)
	aa = an + J<<2
	goto aD
aE:
	gj = 0
	if dv == gj {
		gX = dv
		gY = Z
		gZ = ex
		g0 = I
		g1 = ey
		g2 = ai
		iq = fI
		g3 = aj
		g4 = ak
		g5 = al
		g6 = am
		eO = gj
		goto ba
	}
	gk = 0
	gl = gk
	gm = aa
	gn = gk
	goto aF
aH:
	m.StepsLeft = b - 1
	jE = Fn2356(m, e, at)
	a = m.M
	b = m.StepsLeft
	jF = m.G1
	if jF == 1 {
		f = c
		g = at
		h = ay
		i = A
		j = B
		k = e
		l = ab
		n = an
		o = bg
		p = d
		q = ez
		r = eA
		s = J
		z = b1
		t = aa
		u = ac
		v = cg
		w = ch
		x = ci
		y = 7
		goto a
	}
	cj = jE
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, uint32(ab))) = cj
	cT = base.B2i32(e == 0)
	goto aK
aL:
	if cT != 0 {
		cY = at
		cZ = ay
		c0 = bg
		dG = cT
		c1 = cj
		dh = b1
		c2 = cg
		c3 = ch
		c4 = ci
		goto h
	}
	if cj != 0 {
		cY = at
		cZ = ay
		c0 = bg
		dG = cT
		c1 = cj
		dh = b1
		c2 = cg
		c3 = ch
		c4 = ci
		goto h
	}
	gp = *(*int32)(unsafe.Add(a, uint32(e)+120))
	dw = base.B2i32(gp == 0)
	eB = gp
	goto aM
aN:
	if dw != 0 {
		gs = dw
		goto r
	}
	gq = int32(*(*uint16)(unsafe.Add(a, uint32(e)+144)))
	gr = base.B2i32(uint32(gq) <= uint32(at))
	if uint32(gq) <= uint32(at) {
		gs = gr
		goto r
	}
	gv = gr
	eD = eB + ac
	goto aT
r:
	gt = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(gt)+64)) = 25
	eC = gs
	dx = gt
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn2354(m, dx, 25)
	a = m.M
	b = m.StepsLeft
	jK = m.G1
	if jK == 1 {
		f = c
		g = at
		h = ay
		i = A
		j = B
		k = e
		l = ab
		n = an
		o = bg
		p = d
		q = eC
		r = dx
		s = J
		z = b1
		t = aa
		u = ac
		v = cg
		w = ch
		x = ci
		y = 8
		goto a
	}
	goto aQ
aR:
	gu = dx
	goto aS
aU:
	gw = int32(*(*uint16)(unsafe.Add(a, uint32(eD)+16)))
	jN = *(*int32)(unsafe.Add(a, uint32(e)+36))
	jO = *(*int32)(unsafe.Add(a, uint32(e)))
	gx = gw
	ao = jO
	ap = jN
	au = gw & 63
	goto aV
aW:
	dy = 0
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+83)))
	gz = base.B2i32(gy == dy)
	if gy == dy {
		gJ = gz
		az = dy
		goto a0
	}
	eE = gz
	eF = dy
	goto aX
aY:
	eG = 0
	jR = m.G1
	if jR == 2 {
		goto c6
	}
	ad = ao
	dz = ap
c7:
	jY = m.G1
	if jY == 2 {
		goto c8
	}
	gB = eG
c9:
	j5 = m.G1
	if j5 == 0 {
		goto da
	}
	dA = eG
	gC = eG
db:
	j7 = m.G1
	if j7 == 0 {
		goto dc
	}
	eJ = dz
dd:
	kb = m.G1
	gF = 0
	if base.B2i32(kb == gF)|base.B2i32(gB == gF) != 0 {
		goto de
	}
df:
	kd = m.G1
	if kd == 0 {
		goto dg
	}
	gG = eJ
dh:
	ke = m.G1
	if ke == 0 {
		goto di
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	kp = m.G1
	if kp == 1 {
		f = c
		g = at
		h = ay
		i = A
		j = B
		k = e
		l = ab
		n = an
		o = bg
		p = d
		q = eE
		r = ao
		s = J
		z = b1
		t = aa
		u = ac
		v = eF
		w = ap
		x = au
		y = 9
		goto a
	}
	gI = eK
	goto aZ
c6:
	jS = m.G2
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jU - 8
	jV = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(jV)))
	jW = *(*int32)(unsafe.Add(a, uint32(gA)))
	jX = *(*int32)(unsafe.Add(a, uint32(gA)+4))
	ad = jW
	dz = jX
	goto c7
dj:
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = 0
	ki = m.G2
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(ki))) = kk + 4
	kl = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = ad
	*(*int32)(unsafe.Add(a, uint32(gH)+4)) = eJ
	km = m.G2
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(km))) = ko + 8
	eK = 0
	goto k
c8:
	jZ = m.G2
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j1 - 4
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	gB = j4
	goto c9
da:
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+83)))
	dA = j6
	gC = base.B2i32(dz == 3082)
	goto db
dc:
	if gC|dA&255 == 0 {
		gG = dz
		goto dh
	}
	j8 = base.B2i32(dA&255 == 0)
	if dA&255 == 0 {
		eI = j8
		goto s
	}
	gD = *(*int32)(unsafe.Add(a, uint32(ad)+220))
	if gD != 0 {
		eI = gD
		goto s
	}
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(ad)+320)) = dB
	*(*uint8)(unsafe.Add(a, uint32(ad)+83)) = uint8(dB)
	j9 = *(*int32)(unsafe.Add(a, uint32(ad)+328))
	gE = j9 - 1
	*(*int32)(unsafe.Add(a, uint32(ad)+328)) = gE
	if gE == dB {
		goto dk
	}
	eH = dB
dl:
	*(*uint16)(unsafe.Add(a, uint32(ad)+332)) = uint16(eH)
	eI = eH
s:
	*(*int32)(unsafe.Add(a, uint32(ad)+64)) = 7
	eJ = eI
	goto dd
dk:
	ka = int32(*(*uint16)(unsafe.Add(a, uint32(ad)+334)))
	eH = ka
	goto dl
de:
	m.StepsLeft = b - 1
	Fn2354(m, ad, 7)
	a = m.M
	b = m.StepsLeft
	kc = m.G1
	if kc == 1 {
		goto dj
	}
	goto df
dg:
	eK = 7
	goto k
di:
	kf = *(*int32)(unsafe.Add(a, uint32(ad)+72))
	eK = gG & kf
	goto k
a1:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = az
	b2 = int64(1) << (uint(base.I64_extend_i32_u(au)) % 64) & -6148914691236517206
	cU = base.B2i32(b2 != 0)
	if b2 != 0 {
		cY = at
		cZ = ay
		c0 = bg
		dG = cU
		c1 = ao
		dh = b2
		c2 = az
		c3 = ap
		c4 = au
		goto h
	}
	dC = 100
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+83)))
	if gK != 0 {
		aK = c
		cp = gK
		aL = ay
		aM = A
		aN = B
		aq = e
		aO = ab
		aw = an
		aP = C
		aQ = dC
		aR = d
		aS = cU
		aT = ao
		aU = J
		bc = b2
		aV = aa
		aW = ac
		aX = az
		aY = ap
		aZ = au
		goto d
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+84)))
	if gL != 0 {
		aK = c
		cp = gL
		aL = ay
		aM = A
		aN = B
		aq = e
		aO = ab
		aw = an
		aP = C
		aQ = dC
		aR = d
		aS = cU
		aT = ao
		aU = J
		bc = b2
		aV = aa
		aW = ac
		aX = az
		aY = ap
		aZ = au
		goto d
	}
	kr = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+83)) = uint8(kr)
	ks = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if 0 < ks {
		goto dm
	}
dn:
	eL = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+332)) = uint16(eL)
	kt = *(*int32)(unsafe.Add(a, uint32(c)+328))
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = kt + 1
	dD = *(*int32)(unsafe.Add(a, uint32(c)+288))
	gM = base.B2i32(dD == eL)
	if dD == eL {
		aK = c
		cp = dD
		aL = gM
		aM = A
		aN = B
		aq = e
		aO = ab
		aw = an
		aP = C
		aQ = dC
		aR = d
		aS = cU
		aT = ao
		aU = J
		bc = b2
		aV = aa
		aW = ac
		aX = az
		aY = ap
		aZ = au
		goto d
	}
	dE = dD
	eM = gM
	cV = dC
	cW = cU
	dg = b2
	goto a2
dm:
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = 1
	goto dn
a3:
	m.StepsLeft = b - 1
	Fn2346(m, dE, 25167726, 0)
	a = m.M
	b = m.StepsLeft
	kv = m.G1
	if kv == 1 {
		f = c
		g = dE
		h = eM
		i = A
		j = B
		k = e
		l = ab
		n = an
		o = cV
		p = d
		q = cW
		r = ao
		s = J
		z = dg
		t = aa
		u = ac
		v = az
		w = ap
		x = au
		y = 10
		goto a
	}
	goto a4
a5:
	gN = *(*int32)(unsafe.Add(a, uint32(c)+288))
	*(*int32)(unsafe.Add(a, uint32(gN)+12)) = 7
	dF = *(*int32)(unsafe.Add(a, uint32(gN)+164))
	kx = base.B2i32(dF == 0)
	if dF == 0 {
		aK = c
		cp = dF
		aL = kx
		aM = A
		aN = B
		aq = e
		aO = ab
		aw = an
		aP = C
		aQ = cV
		aR = d
		aS = cW
		aT = ao
		aU = J
		bc = dg
		aV = aa
		aW = ac
		aX = az
		aY = ap
		aZ = au
		goto d
	}
	cX = dF
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cX)+12)) = 7
	ky = *(*int32)(unsafe.Add(a, uint32(cX)+40))
	gO = ky + 1
	*(*int32)(unsafe.Add(a, uint32(cX)+40)) = gO
	eN = *(*int32)(unsafe.Add(a, uint32(cX)+164))
	if eN != 0 {
		cX = eN
		goto do
	}
	aK = c
	cp = eN
	aL = gO
	aM = A
	aN = B
	aq = e
	aO = ab
	aw = an
	aP = C
	aQ = cV
	aR = d
	aS = cW
	aT = ao
	aU = J
	bc = dg
	aV = aa
	aW = ac
	aX = az
	aY = ap
	aZ = au
	goto d
a6:
	gP = ab + 4
	gQ = ac + 40
	dH = cY + 1
	gR = base.B2i32(J != dH)
	if J != dH {
		at = dH
		ay = cZ
		ab = gP
		bg = c0
		ez = gR
		eA = c1
		b1 = dh
		ac = gQ
		cg = c2
		ch = c3
		ci = c4
		goto aG
	}
	gS = dH
	gT = gP
	gU = gR
	gV = gQ
	goto a7
a8:
	gW = e
	goto a9
bb:
	g7 = aa + eO<<2
	*(*int32)(unsafe.Add(a, uint32(g7))) = 0
	g8 = g7
	goto bc
be:
	dI = g9
	goto bf
bg:
	m.StepsLeft = b - 1
	kE = m.T0[aE].(func(*base.Module, int32, int32, int32, int32) int32)(m, A, aG, aH, aF)
	a = m.M
	b = m.StepsLeft
	kF = m.G1
	if kF == 1 {
		f = c
		g = dI
		h = aE
		i = A
		j = B
		k = eP
		l = eQ
		n = aF
		o = ck
		p = d
		q = bh
		r = bi
		s = aG
		z = bG
		t = aH
		u = bj
		v = bk
		w = bl
		x = bm
		y = 11
		goto a
	}
	dJ = kE
	goto bh
bi:
	eR = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ha = base.B2i32(dJ == 0)
	if dJ == 0 {
		dL = dI
		dM = aE
		dN = eR
		eS = ha
		dO = aF
		cm = ck
		dP = bh
		dQ = bi
		dR = aG
		ef = bG
		dS = aH
		dT = bj
		dU = bk
		dV = bl
		dW = bm
		goto n
	}
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(eR)+151)))
	c5 = base.B2i32(kH == 0)
	bn = eR
	cl = ha
	goto bj
bk:
	hb = kI
	goto bl
bm:
	kJ = m.G1
	if base.B2i32(kJ == 0)|base.B2i32(C == 12) != 0 {
		goto dp
	}
	hc = c5
dq:
	c6 = hc
	goto bn
dp:
	m.StepsLeft = b - 1
	kK = Fn2344(m, bn)
	a = m.M
	b = m.StepsLeft
	kL = m.G1
	if kL == 1 {
		f = c
		g = c5
		h = aE
		i = A
		j = B
		k = bn
		l = cl
		n = aF
		o = ck
		p = d
		q = bh
		r = bi
		s = aG
		z = bG
		t = aH
		u = bj
		v = bk
		w = bl
		x = bm
		y = 12
		goto a
	}
	hc = kK
	goto dq
bo:
	m.StepsLeft = b - 1
	Fn2272(m, bn)
	a = m.M
	b = m.StepsLeft
	kN = m.G1
	if kN == 1 {
		f = c
		g = c6
		h = aE
		i = A
		j = B
		k = bn
		l = cl
		n = aF
		o = ck
		p = d
		q = bh
		r = bi
		s = aG
		z = bG
		t = aH
		u = bj
		v = bk
		w = bl
		x = bm
		y = 13
		goto a
	}
	goto bp
bq:
	hd = 4
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = hd
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	dK = hd
	goto br
bs:
	m.StepsLeft = b - 1
	Fn2354(m, c, 4)
	a = m.M
	b = m.StepsLeft
	kQ = m.G1
	if kQ == 1 {
		f = c
		g = c6
		h = aE
		i = A
		j = B
		k = bn
		l = cl
		n = aF
		o = dK
		p = d
		q = bh
		r = bi
		s = aG
		z = bG
		t = aH
		u = bj
		v = bk
		w = bl
		x = bm
		y = 14
		goto a
	}
	goto bt
bv:
	he = base.B2i32(cm == 100)
	if cm == 100 {
		aB = dL
		Z = dM
		e = dN
		ep = he
		aC = dO
		eq = cm
		ar = dP
		ai = dQ
		be = dR
		bF = ef
		as = dS
		aj = dT
		ak = dU
		al = dV
		am = dW
		goto ae
	}
	hf = he
	goto bw
bx:
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+151)))
	c8 = kU
	goto by
bz:
	kW = m.G1
	if base.B2i32(kW == 0)|base.B2i32(C == 15) != 0 {
		goto dr
	}
	hg = c7
ds:
	av = hg
	goto bA
dr:
	m.StepsLeft = b - 1
	kX = Fn2344(m, aI)
	a = m.M
	b = m.StepsLeft
	kY = m.G1
	if kY == 1 {
		f = c
		g = c8
		h = N
		i = A
		j = B
		k = aI
		l = ae
		n = D
		o = c7
		p = d
		q = O
		r = P
		s = Q
		z = Y
		t = R
		u = S
		v = T
		w = U
		x = V
		y = 15
		goto a
	}
	hg = kX
	goto ds
bB:
	m.StepsLeft = b - 1
	Fn2272(m, aI)
	a = m.M
	b = m.StepsLeft
	k0 = m.G1
	if k0 == 1 {
		f = c
		g = c8
		h = N
		i = A
		j = B
		k = aI
		l = ae
		n = D
		o = av
		p = d
		q = O
		r = P
		s = Q
		z = Y
		t = R
		u = S
		v = T
		w = U
		x = V
		y = 16
		goto a
	}
	goto bC
bD:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	k2 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	hh = k2 - 1
dt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hi = 1
	cn = hh + hi
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(k3)+uint32(_consts[50]))))
	if k4&hi != 0 {
		hh = cn
		goto dt
	}
	k5 = base.B2i32(D == 0)
	if D == 0 {
		co = k5
		bM = N
		bN = cn
		bO = ae
		bP = D
		aJ = av
		bQ = O
		bR = P
		bS = Q
		b3 = Y
		bT = R
		bU = S
		bV = T
		bW = U
		bX = V
		goto c
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if uint32(k6) <= uint32(D) {
		goto du
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(k7) <= uint32(D) {
		goto dv
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if !(uint32(D) < uint32(k8)) {
		hk = *(*int32)(unsafe.Add(a, uint32(c)+360))
		*(*int32)(unsafe.Add(a, uint32(D))) = hk
		*(*int32)(unsafe.Add(a, uint32(c)+360)) = D
		co = hk
		bM = N
		bN = cn
		bO = ae
		bP = D
		aJ = av
		bQ = O
		bR = P
		bS = Q
		b3 = Y
		bT = R
		bU = S
		bV = T
		bW = U
		bX = V
		goto c
	}
du:
	k9 = *(*int32)(unsafe.Add(a, uint32(c)+552))
	c9 = base.B2i32(k9 == 0)
	bL = cn
	goto bE
dv:
	hj = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(D))) = hj
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = D
	co = hj
	bM = N
	bN = cn
	bO = ae
	bP = D
	aJ = av
	bQ = O
	bR = P
	bS = Q
	b3 = Y
	bT = R
	bU = S
	bV = T
	bW = U
	bX = V
	goto c
bF:
	hl = la
	goto bG
bH:
	lb = m.G1
	if base.B2i32(lb == 0)|base.B2i32(C == 17) != 0 {
		goto dw
	}
dx:
	ld = m.G1
	if ld == 0 {
		co = c9
		bM = N
		bN = bL
		bO = ae
		bP = D
		aJ = av
		bQ = O
		bR = P
		bS = Q
		b3 = Y
		bT = R
		bU = S
		bV = T
		bW = U
		bX = V
		goto c
	}
	goto bI
dw:
	m.StepsLeft = b - 1
	Fn2274(m, c, D)
	a = m.M
	b = m.StepsLeft
	lc = m.G1
	if lc == 1 {
		f = c
		g = c9
		h = N
		i = A
		j = B
		k = bL
		l = ae
		n = D
		o = av
		p = d
		q = O
		r = P
		s = Q
		z = Y
		t = R
		u = S
		v = T
		w = U
		x = V
		y = 17
		goto a
	}
	goto dx
bJ:
	lf = *(*int32)(unsafe.Add(a, _consts[51]))
	dY = base.B2i32(lf == 0)
	goto bK
bL:
	if dY != 0 {
		hq = dY
		d0 = ae
		goto bR
	}
	lh = *(*int32)(unsafe.Add(a, _consts[52]))
	dZ = lh
	goto bM
bN:
	m.StepsLeft = b - 1
	lj = m.T0[dZ].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	b = m.StepsLeft
	lk = m.G1
	if lk == 1 {
		f = c
		g = dZ
		h = N
		i = A
		j = B
		k = bL
		l = ae
		n = D
		o = av
		p = d
		q = O
		r = P
		s = Q
		z = Y
		t = R
		u = S
		v = T
		w = U
		x = V
		y = 18
		goto a
	}
	eT = lj
	goto bO
bP:
	lm = 28484728
	hm = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = hm - eT
	ln = 28484764
	lo = *(*int32)(unsafe.Add(a, _consts[54]))
	hn = lo - 1
	*(*int32)(unsafe.Add(a, _consts[54])) = hn
	ho = hn
	hp = hm
	goto bQ
bS:
	lq = *(*int32)(unsafe.Add(a, _consts[55]))
	da = lq
	goto bT
bU:
	m.StepsLeft = b - 1
	m.T0[da].(func(*base.Module, int32))(m, D)
	a = m.M
	b = m.StepsLeft
	ls = m.G1
	if ls == 1 {
		f = c
		g = da
		h = N
		i = A
		j = B
		k = bL
		l = d0
		n = D
		o = av
		p = d
		q = O
		r = P
		s = Q
		z = Y
		t = R
		u = S
		v = T
		w = U
		x = V
		y = 19
		goto a
	}
	goto bV
bX:
	lv = *(*int32)(unsafe.Add(a, uint32(d)+28))
	hF = lv
	hG = 0
	goto bY
bZ:
	hH = base.B2i32(aJ == 0)
	if aJ == 0 {
		fX = hH
		b5 = bM
		bK = bN
		em = bO
		b6 = bP
		en = aJ
		b7 = bQ
		b8 = bR
		b9 = bS
		cv = b3
		ca = bT
		cb = bU
		cc = bV
		cd = bW
		ce = bX
		goto V
	}
	hI = hH
	goto b0
b1:
	ly = *(*int32)(unsafe.Add(a, uint32(d1)+24))
	hJ = ly
	goto b2
b4:
	d2 = 0
	hM = base.B2i32(db == d2)
	if db == d2 {
		W = fc
		bY = hM
		bE = fd
		a0 = fe
		K = ff
		bZ = db
		a1 = fg
		a2 = d2
		a3 = fh
		ax = fi
		X = fj
		a4 = fk
		a5 = fl
		aA = fm
		bd = fK
		a6 = fn
		a7 = fo
		a8 = fp
		a9 = fq
		ba = fr
		goto e
	}
	hN = hM
	hO = d2
	goto b5
b6:
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+151)))
	dc = base.B2i32(lB == 0)
	goto b7
b8:
	hP = lC
	goto b9
ca:
	lD = m.G1
	if base.B2i32(lD == 0)|base.B2i32(aP == 20) != 0 {
		goto dy
	}
	hQ = dc
dz:
	fs = hQ
	goto cb
dy:
	m.StepsLeft = b - 1
	lE = Fn2344(m, aq)
	a = m.M
	b = m.StepsLeft
	lF = m.G1
	if lF == 1 {
		f = aK
		g = dc
		h = aL
		i = aM
		j = aN
		k = aq
		l = aO
		n = aw
		o = aQ
		p = aR
		q = aS
		r = aT
		s = aU
		z = bc
		t = aV
		u = aW
		v = aX
		w = aY
		x = aZ
		y = 20
		goto a
	}
	hQ = lE
	goto dz
cc:
	m.StepsLeft = b - 1
	Fn2272(m, aq)
	a = m.M
	b = m.StepsLeft
	lH = m.G1
	if lH == 1 {
		f = aK
		g = fs
		h = aL
		i = aM
		j = aN
		k = aq
		l = aO
		n = aw
		o = aQ
		p = aR
		q = aS
		r = aT
		s = aU
		z = bc
		t = aV
		u = aW
		v = aX
		w = aY
		x = aZ
		y = 21
		goto a
	}
	goto cd
ce:
	hR = base.B2i32(aw == 0)
	if aw == 0 {
		W = aK
		bY = hR
		bE = aL
		a0 = aM
		K = aN
		bZ = aq
		a1 = aO
		a2 = aw
		a3 = aP
		ax = aQ
		X = aR
		a4 = aS
		a5 = aT
		aA = aU
		bd = bc
		a6 = aV
		a7 = aW
		a8 = aX
		a9 = aY
		ba = aZ
		goto e
	}
	hS = hR
	goto cf
cg:
	lK = *(*int32)(unsafe.Add(a, uint32(H)+380))
	if uint32(lK) <= uint32(G) {
		goto dA
	}
	lL = *(*int32)(unsafe.Add(a, uint32(H)+372))
	if uint32(lL) <= uint32(G) {
		goto dB
	}
	lM = *(*int32)(unsafe.Add(a, uint32(H)+376))
	if !(uint32(G) < uint32(lM)) {
		hV = *(*int32)(unsafe.Add(a, uint32(H)+360))
		*(*int32)(unsafe.Add(a, uint32(G))) = hV
		*(*int32)(unsafe.Add(a, uint32(H)+360)) = G
		W = H
		bY = hV
		bE = bo
		a0 = bp
		K = bq
		bZ = br
		a1 = bs
		a2 = G
		a3 = bt
		ax = bu
		X = bv
		a4 = bw
		a5 = bx
		aA = by
		bd = bH
		a6 = bz
		a7 = bA
		a8 = bB
		a9 = bC
		ba = bD
		goto e
	}
dA:
	lN = *(*int32)(unsafe.Add(a, uint32(H)+552))
	dd = base.B2i32(lN == 0)
	goto ch
dB:
	hU = *(*int32)(unsafe.Add(a, uint32(H)+368))
	*(*int32)(unsafe.Add(a, uint32(G))) = hU
	*(*int32)(unsafe.Add(a, uint32(H)+368)) = G
	W = H
	bY = hU
	bE = bo
	a0 = bp
	K = bq
	bZ = br
	a1 = bs
	a2 = G
	a3 = bt
	ax = bu
	X = bv
	a4 = bw
	a5 = bx
	aA = by
	bd = bH
	a6 = bz
	a7 = bA
	a8 = bB
	a9 = bC
	ba = bD
	goto e
ci:
	hW = lO
	goto cj
ck:
	lP = m.G1
	if base.B2i32(lP == 0)|base.B2i32(bt == 22) != 0 {
		goto dC
	}
dD:
	lR = m.G1
	if lR == 0 {
		W = H
		bY = dd
		bE = bo
		a0 = bp
		K = bq
		bZ = br
		a1 = bs
		a2 = G
		a3 = bt
		ax = bu
		X = bv
		a4 = bw
		a5 = bx
		aA = by
		bd = bH
		a6 = bz
		a7 = bA
		a8 = bB
		a9 = bC
		ba = bD
		goto e
	}
	goto cl
dC:
	m.StepsLeft = b - 1
	Fn2274(m, H, G)
	a = m.M
	b = m.StepsLeft
	lQ = m.G1
	if lQ == 1 {
		f = H
		g = dd
		h = bo
		i = bp
		j = bq
		k = br
		l = bs
		n = G
		o = bu
		p = bv
		q = bw
		r = bx
		s = by
		z = bH
		t = bz
		u = bA
		v = bB
		w = bC
		x = bD
		y = 22
		goto a
	}
	goto dD
cm:
	lT = *(*int32)(unsafe.Add(a, _consts[51]))
	d3 = base.B2i32(lT == 0)
	goto cn
co:
	if d3 != 0 {
		hZ = d3
		fu = br
		goto cu
	}
	lV = *(*int32)(unsafe.Add(a, _consts[52]))
	d4 = lV
	goto cp
cq:
	m.StepsLeft = b - 1
	lX = m.T0[d4].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	b = m.StepsLeft
	lY = m.G1
	if lY == 1 {
		f = H
		g = d4
		h = bo
		i = bp
		j = bq
		k = br
		l = bs
		n = G
		o = bu
		p = bv
		q = bw
		r = bx
		s = by
		z = bH
		t = bz
		u = bA
		v = bB
		w = bC
		x = bD
		y = 23
		goto a
	}
	ft = lX
	goto cr
cs:
	l5 = 28484728
	l6 = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = l6 - ft
	l7 = 28484764
	l8 = *(*int32)(unsafe.Add(a, _consts[54]))
	hX = l8 - 1
	*(*int32)(unsafe.Add(a, _consts[54])) = hX
	hY = hX
	goto ct
cv:
	ma = *(*int32)(unsafe.Add(a, _consts[55]))
	d5 = ma
	goto cw
cx:
	m.StepsLeft = b - 1
	m.T0[d5].(func(*base.Module, int32))(m, G)
	a = m.M
	b = m.StepsLeft
	mc = m.G1
	if mc == 1 {
		f = H
		g = d5
		h = bo
		i = bp
		j = bq
		k = fu
		l = bs
		n = G
		o = bu
		p = bv
		q = bw
		r = bx
		s = by
		z = bH
		t = bz
		u = bA
		v = bB
		w = bC
		x = bD
		y = 24
		goto a
	}
	goto cy
cz:
	if ax != 0 {
		h2 = bY
		goto t
	}
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(W)+83)))
	if h0 != 0 {
		h2 = h0
		goto t
	}
	h1 = 0
	if K != 0 {
		ip = h1
		goto cU
	}
	ct = h1
	cu = X
	goto b
t:
	fv = h2
	goto cA
cB:
	fw = 0
	mf = m.G1
	if mf == 2 {
		goto dE
	}
	af = W
	d6 = ax
dF:
	mm = m.G1
	if mm == 2 {
		goto dG
	}
	h4 = fw
dH:
	mt = m.G1
	if mt == 0 {
		goto dI
	}
	d7 = fw
	h5 = fw
dJ:
	mv = m.G1
	if mv == 0 {
		goto dK
	}
	fz = d6
dL:
	mz = m.G1
	h8 = 0
	if base.B2i32(mz == h8)|base.B2i32(h4 == h8) != 0 {
		goto dM
	}
dN:
	mB = m.G1
	if mB == 0 {
		goto dO
	}
	h9 = fz
dP:
	mC = m.G1
	if mC == 0 {
		goto dQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	mN = m.G1
	if mN == 1 {
		f = W
		g = fv
		h = bE
		i = a0
		j = K
		k = bZ
		l = a1
		n = a2
		o = ax
		p = X
		q = a4
		r = a5
		s = aA
		z = bd
		t = a6
		u = a7
		v = a8
		w = a9
		x = ba
		y = 25
		goto a
	}
	bb = fA
	goto cC
dE:
	mg = m.G2
	mh = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	*(*int32)(unsafe.Add(a, uint32(mg))) = mi - 8
	mj = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(mj)))
	mk = *(*int32)(unsafe.Add(a, uint32(h3)))
	ml = *(*int32)(unsafe.Add(a, uint32(h3)+4))
	af = mk
	d6 = ml
	goto dF
dR:
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mF))) = 0
	mG = m.G2
	mH = m.G2
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	*(*int32)(unsafe.Add(a, uint32(mG))) = mI + 4
	mJ = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(mJ)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = af
	*(*int32)(unsafe.Add(a, uint32(ia)+4)) = fz
	mK = m.G2
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	*(*int32)(unsafe.Add(a, uint32(mK))) = mM + 8
	fA = 0
	goto l
dG:
	mn = m.G2
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(mn))) = mp - 4
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	h4 = ms
	goto dH
dI:
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(af)+83)))
	d7 = mu
	h5 = base.B2i32(d6 == 3082)
	goto dJ
dK:
	if h5|d7&255 == 0 {
		h9 = d6
		goto dP
	}
	mw = base.B2i32(d7&255 == 0)
	if d7&255 == 0 {
		fy = mw
		goto u
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(af)+220))
	if h6 != 0 {
		fy = h6
		goto u
	}
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(af)+320)) = d8
	*(*uint8)(unsafe.Add(a, uint32(af)+83)) = uint8(d8)
	mx = *(*int32)(unsafe.Add(a, uint32(af)+328))
	h7 = mx - 1
	*(*int32)(unsafe.Add(a, uint32(af)+328)) = h7
	if h7 == d8 {
		goto dS
	}
	fx = d8
dT:
	*(*uint16)(unsafe.Add(a, uint32(af)+332)) = uint16(fx)
	fy = fx
u:
	*(*int32)(unsafe.Add(a, uint32(af)+64)) = 7
	fz = fy
	goto dL
dS:
	my = int32(*(*uint16)(unsafe.Add(a, uint32(af)+334)))
	fx = my
	goto dT
dM:
	m.StepsLeft = b - 1
	Fn2354(m, af, 7)
	a = m.M
	b = m.StepsLeft
	mA = m.G1
	if mA == 1 {
		goto dR
	}
	goto dN
dO:
	fA = 7
	goto l
dQ:
	mD = *(*int32)(unsafe.Add(a, uint32(af)+72))
	fA = h9 & mD
	goto l
cD:
	fB = fv
	goto cE
cF:
	if fB != 0 {
		ee = bb
		goto q
	}
	mQ = base.B2i32(bb == 0)
	if bb == 0 {
		ee = bb
		goto q
	}
	fC = mQ
	goto cG
cH:
	m.StepsLeft = b - 1
	mS = Fn2357(m, W)
	a = m.M
	b = m.StepsLeft
	mT = m.G1
	if mT == 1 {
		f = W
		g = fC
		h = bE
		i = a0
		j = K
		k = bb
		l = a1
		n = a2
		o = ax
		p = X
		q = a4
		r = a5
		s = aA
		z = bd
		t = a6
		u = a7
		v = a8
		w = a9
		x = ba
		y = 26
		goto a
	}
	ag = mS
	goto cI
cJ:
	d9 = bE
	goto cK
cL:
	if d9 != 0 {
		fG = a1
		fH = aA
		fL = bd
		goto p
	}
	if ag&3 == 0 {
		cq = ag
		goto f
	}
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if mW == 0 {
		goto dU
	}
	ea = ag + 1
	if ea&3 == 0 {
		cq = ea
		goto f
	}
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(ea))))
	if mX == 0 {
		de = ea
		goto g
	}
	eb = ag + 2
	if eb&3 == 0 {
		cq = eb
		goto f
	}
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(eb))))
	if mY == 0 {
		de = eb
		goto g
	}
	ib = 3
	ec = ag + ib
	if ec&ib == 0 {
		cq = ec
		goto f
	}
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(ec))))
	if mZ == 0 {
		de = ec
		goto g
	}
	fD = ag + 4
	if fD&3 != 0 {
		de = fD
		goto g
	}
	cq = fD
f:
	ic = cq - 5
	id = cq - 4
dV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ie = 4
	ig = ic + ie
	fE = id + ie
	ih = *(*int32)(unsafe.Add(a, uint32(fE)))
	ii = -2139062144
	if (16843008-ih|ih)&ii == ii {
		ic = ig
		id = fE
		goto dV
	}
	ij = ig
	fF = fE
dW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ik = 1
	il = ij + ik
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(fF))))
	if m0 != 0 {
		ij = il
		fF = fF + ik
		goto dW
	}
	de = il
g:
	im = de - ag
dX:
	in = im + 1
	cr = in
	di = base.I64_extend_i32_u(in)
	goto cM
dU:
	im = 0
	goto dX
cN:
	m.StepsLeft = b - 1
	m2 = Fn2286(m, di)
	a = m.M
	b = m.StepsLeft
	m3 = m.G1
	if m3 == 1 {
		f = W
		g = ag
		h = d9
		i = a0
		j = K
		k = bb
		l = cr
		n = a2
		o = ax
		p = X
		q = a4
		r = a5
		s = aA
		z = di
		t = a6
		u = a7
		v = a8
		w = a9
		x = ba
		y = 27
		goto a
	}
	cs = m2
	goto cO
cP:
	if cs == 0 {
		fG = cr
		fH = cs
		fL = di
		goto p
	}
	if cr != 0 {
		goto dY
	}
dZ:
	*(*int32)(unsafe.Add(a, uint32(K))) = cs
	ct = bb
	cu = X
	goto b
dY:
	base.MemoryCopy(m, cs, ag, cr)
	goto dZ
cQ:
	io = 7
	*(*int32)(unsafe.Add(a, uint32(W)+64)) = io
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	ed = io
	goto cR
cS:
	m.StepsLeft = b - 1
	Fn2354(m, W, 7)
	a = m.M
	b = m.StepsLeft
	m7 = m.G1
	if m7 == 1 {
		f = W
		g = ag
		h = d9
		i = a0
		j = K
		k = ed
		l = fG
		n = a2
		o = ax
		p = X
		q = a4
		r = a5
		s = fH
		z = fL
		t = a6
		u = a7
		v = a8
		w = a9
		x = ba
		y = 28
		goto a
	}
	goto cT
cV:
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	goto cW
cX:
	m.G0 = cu + 32
	m.StepsLeft = b
	return ct
}
func Fn2397(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, fi, fj, fk, fl, fm, B, fn, fo, fp, fq, fr, fs, ft, fu, fv int32
	var c, H, d, dg, co, ab, cp, f, dh, fw, fx, fy, fz, fA, fB, fC int32
	var g, fD, fE, di, fF, cq, aA, fG, dj, fH, dk, fI, aZ, cr, fJ, dl int32
	var dm, aB, a0, dn, fK, fL, fM, a1, fN, do, fO, fP, dp, a2, dq, dr int32
	var ds, dt, du, dv, dw, dx, fQ, fR, dy, fS, I, aC, cs, fT, a3, fU int32
	var fV, ct, fW, a4, cu, fX, fY, dz, fZ, dA, f0, cv, ac, f1, dB, ad int32
	var a5, f2, f3, a6, f4, f5, a7, f6, f7, f8, cw, f9, ga, dC, gb, gc int32
	var dD, dE, dF, dG, cx, gd, ge, a8, gf, gg, dH, dI, gh, cy, dJ, dK int32
	var aD, a9, aE, e, gi, aF, gj, dL, ba, cz, gk, dM, dN, U, dO, bb int32
	var gl, gm, gn, bc, J, gp, gq, bd, gr, gs, gt, cA, gu, gv, dP, gw int32
	var gx, dQ, dR, dS, dT, be, gy, gz, aG, gA, gB, gC, dU, cB, cC, cD int32
	var dV, gD, dW, bf, D, dX, dY, gE, dZ, E, ae, gF, bg, gG, gH, aH int32
	var gI, gJ, gK, bh, gL, d0, bi, bj, gM, d1, gN, gO, bk, bl, bm, cE int32
	var gP, gQ, gR, d2, af, ag, ah, ai, gS, bn, bo, bp, bq, gT, gU, d3 int32
	var d4, d5, cF, F, d6, br, gV, gW, d7, bs, K, gX, bt, gY, gZ, aI int32
	var g0, g1, g2, cG, g3, d8, cH, g4, g5, bu, g6, g7, g8, d9, cI, bv int32
	var g9, ha, bw, bx, hb, ea, hc, hd, he, by, bz, bA, hf, hg, hh, eb int32
	var cJ, bB, bC, aj, hi, hj, ec, hk, hl, aJ, ak, V, hm, hn, ho, bD int32
	var hp, ed, hq, ee, hr, hs, bE, bF, cK, ht, hu, hv, ef, L, N, O int32
	var P, hw, cL, al, cM, bG, hx, hy, hz, bH, aK, hA, hB, hC, cN, hD int32
	var bI, cO, bJ, hE, hF, hG, bK, bL, bM, cP, bN, hH, hI, hJ, eg, W int32
	var x, u, r, t, hK, hL, aL, hM, hN, hO, eh, hP, hQ, cQ, hR, hS int32
	var hT, hU, ei, hV, ej, hW, bO, cR, hX, hY, X, cS, ek, cT, cU, hZ int32
	var h0, bP, cV, bQ, el, em, en, eo, bR, ep, y, eq, er, h1, am, Y int32
	var h2, aM, h3, h4, h5, an, bS, aN, h6, es, h7, h8, h9, ia, bT, bU int32
	var bV, ib, ic, aO, cW, aP, id, cX, cY, ie, ig, ao, ap, aq, ar, as int32
	var ih, bW, cZ, bX, ii, ij, c0, et, eu, ev, ew, ex, c1, bY, bZ, b0 int32
	var aQ, ik, il, b1, im, in, ey, ez, aR, at, au, io, eA, b2, w, ip int32
	var eB, iq, ir, b3, is, eC, it, iu, b4, b5, iv, eD, iw, ix, eE, c2 int32
	var c3, iy, c4, eF, av, iz, eG, eH, b6, eI, eJ, c5, b7, c6, iA, iB int32
	var iC, eK, aw, Q, R, A, iD, aS, iE, eL, eM, b8, aT, aU, iF, iG int32
	var b9, iH, iI, iJ, aV, iK, eN, eO, eP, eQ, iL, eR, ca, cb, cc, Z int32
	var iM, iN, c7, cd, iO, eS, ce, G, iP, c8, iQ, iR, eT, iS, iT, iU int32
	var cf, cg, aW, ch, iV, eU, iW, iX, c9, iY, iZ, eV, eW, eX, eY, eZ int32
	var e0, i0, e1, i1, ci, da, i2, i3, db, cj, i4, i5, dc, i6, e2, i7 int32
	var i8, e3, dd, i9, ja, jb, de, jc, jd, ax, je, jf, jg, e4, e5, e6 int32
	var jh, h, i, j, k, l, n, o, p, ji, jj, jk, jl, jm, jn, C int32
	var jo, jp, jq int32
	var jr, z, e7, aX, ck, e8, e9, df, fa, s, fb, S, aa, v, fc, fd int64
	var fe, ff, fg, aY, fh, cl, cm, js, ay, cn, az, q int64
	_, _, _, _ = ga, gb, gv, gw
	T = 0
	fi = m.G1
	if fi == 2 {
		goto q
	}
	c = l0
	H = l1
	d = l2
	dg = T
	co = T
	ab = T
	cp = T
	z = 0
	f = T
	dh = T
r:
	fw = m.G1
	if fw == 2 {
		goto s
	}
	g = T
t:
	fD = m.G1
	if fD == 0 {
		goto u
	}
	cq = dg
	aA = dh
v:
	fG = m.G1
	if fG == 0 {
		goto w
	}
	aZ = cq
	cr = co
x:
	fJ = m.G1
	if fJ == 0 {
		goto y
	}
	dl = aZ
	dm = cr
z:
	aB = dl
	a0 = dm
	dn = cp
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fK = m.G1
	if fK == 0 {
		goto B
	}
	a1 = dn
C:
	fN = m.G1
	do = 0
	if base.B2i32(fN == do)|base.B2i32(g == do) != 0 {
		goto D
	}
E:
	fP = m.G1
	if fP == 0 {
		goto F
	}
	ds = aB
	dt = a0
	du = a1
G:
	dv = ds
	dw = dt
	dx = du
H:
	fQ = m.G1
	if fQ == 0 {
		goto I
	}
	I = dv
	aC = dw
	cs = dx
J:
	fT = m.G1
	if fT == 0 {
		goto K
	}
	a4 = I
	cu = cs
L:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(g == 1) != 0 {
		goto M
	}
	dA = a4
N:
	f0 = m.G1
	if f0 == 0 {
		goto O
	}
P:
	cv = dA
	ac = cu
i:
	f1 = m.G1
	if f1 == 0 {
		goto Q
	}
	ad = cv
	a5 = aC
R:
	f2 = m.G1
	if f2 == 0 {
		goto S
	}
	a6 = a5
T:
	f4 = m.G1
	if f4 == 0 {
		goto U
	}
	a7 = a6
V:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(g == 2) != 0 {
		goto W
	}
	cw = a7
X:
	f9 = m.G1
	if f9 == 0 {
		goto Y
	}
	dE = cw
	dF = ac
Z:
	dG = dE
	cx = dF
aa:
	gd = m.G1
	if gd == 0 {
		goto ab
	}
	a8 = dG
ac:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(g == 3) != 0 {
		goto ad
	}
ae:
	dH = a8
	dI = cx
af:
	gh = m.G1
	if gh == 0 {
		goto ag
	}
	aD = ad
	a9 = dH
	aE = ab
	e = dI
ah:
	gi = m.G1
	if gi == 0 {
		goto ai
	}
	aF = a9
aj:
	gj = m.G1
	if gj == 0 {
		goto ak
	}
	ba = H
	cz = aD
al:
	gk = m.G1
	if ba != 0 {
		goto am
	}
	dM = 1
an:
	if dM != 0 {
		goto ao
	}
	cB = ba
	cC = cz
	cD = aF
	dV = aE
ap:
	gD = m.G1
	if gD == 0 {
		goto aq
	}
	bf = cB
	D = cC
	dX = cD
	dY = dV
ar:
	gE = m.G1
	if gE == 0 {
		goto as
	}
	E = dX
	ae = dY
at:
	gF = m.G1
	if gF == 0 {
		goto au
	}
	bg = bf
	aX = z
av:
	gG = m.G1
	if gG == 0 {
		goto aw
	}
	aH = bg
ax:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(g == 6) != 0 {
		goto ay
	}
	bh = ae
az:
	gL = m.G1
	if gL == 0 {
		goto aA
	}
	bk = aH
	bl = D
	bm = E
	cE = bh
aB:
	gP = m.G1
	if base.B2i32(gP == 0)|base.B2i32(g == 7) != 0 {
		goto aC
	}
	d2 = cE
aD:
	af = bk
	ag = bl
	ah = bm
	ai = d2
f:
	gS = m.G1
	if gS == 0 {
		goto aE
	}
	bn = af
	bo = ag
	bp = ah
	bq = ai
	ck = aX
aF:
	gT = m.G1
	if gT == 0 {
		goto aG
	}
	d5 = bp
aH:
	cF = bn
	F = bo
	d6 = d5
	br = bq
	e8 = ck
aI:
	gV = m.G1
	if gV == 0 {
		goto aJ
	}
	bs = cF
	K = d6
	df = e8
aK:
	gX = m.G1
	if gX == 0 {
		goto aL
	}
	bt = bs
	s = df
aM:
	gY = m.G1
	if gY == 0 {
		goto aN
	}
	aI = bt
aO:
	g0 = m.G1
	if base.B2i32(g0 == 0)|base.B2i32(g == 8) != 0 {
		goto aP
	}
	cG = br
aQ:
	g3 = m.G1
	if g3 == 0 {
		cI = aI
		bv = cG
		goto aR
	}
	d8 = aI
	cH = cG
aS:
	g4 = m.G1
	if g4 == 0 {
		goto aT
	}
	bu = d8
aU:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(g == 9) != 0 {
		goto aV
	}
	d9 = cH
aW:
	cI = bu
	bv = d9
aR:
	g9 = m.G1
	if g9 == 0 {
		goto aX
	}
	bw = cI
	bx = bv
aY:
	hb = m.G1
	if hb == 0 {
		goto aZ
	}
	by = bw
	bz = F
	bA = K
a0:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(g == 10) != 0 {
		goto a1
	}
	eb = bx
a2:
	cJ = by
	bB = bz
	bC = bA
	aj = eb
a3:
	hi = m.G1
	if hi == 0 {
		goto a4
	}
	aJ = cJ
	ak = bB
	V = bC
a5:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(g == 11) != 0 {
		goto a6
	}
	bD = aj
a7:
	hp = m.G1
	if hp == 0 {
		goto a8
	}
	bE = aJ
	bF = ak
	cK = bD
a9:
	ht = m.G1
	if base.B2i32(ht == 0)|base.B2i32(g == 12) != 0 {
		goto ba
	}
	ef = cK
bb:
	L = bE
	N = bF
	O = V
	P = ef
	S = s
b:
	hw = m.G1
	if hw == 0 {
		goto bc
	}
	cL = L
	al = N
	cM = O
	bG = P
	aa = S
j:
	hx = m.G1
	if hx == 0 {
		goto bd
	}
	bH = cL
	aK = cM
be:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(g == 13) != 0 {
		goto bf
	}
	cN = bH
bg:
	hD = m.G1
	if hD == 0 {
		goto bh
	}
	bK = cN
	bL = al
	bM = aK
	cP = bG
	bN = e
bi:
	hH = m.G1
	if base.B2i32(hH == 0)|base.B2i32(g == 14) != 0 {
		goto bj
	}
	eg = cP
bk:
	W = bK
	x = bL
	u = bM
	r = eg
	t = bN
	v = aa
c:
	hK = m.G1
	if hK == 0 {
		goto bl
	}
	aL = W
bm:
	hM = m.G1
	if base.B2i32(hM == 0)|base.B2i32(g == 15) != 0 {
		goto bn
	}
bo:
	hO = m.G1
	if hO == 0 {
		goto bp
	}
bq:
	hP = m.G1
	if hP == 0 {
		goto br
	}
	cQ = aL
bs:
	hR = m.G1
	if hR == 0 {
		goto bt
	}
	em = cQ
	en = x
	eo = u
	cm = v
	bR = f
bu:
	ep = em
	y = en
	eq = eo
	er = t
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h1 = m.G1
	if h1 == 0 {
		goto bw
	}
	an = ep
	bS = eq
	aN = er
bx:
	h6 = m.G1
	if h6 == 0 {
		goto by
	}
	bT = an
	bU = y
	bV = bS
bz:
	ib = m.G1
	if base.B2i32(ib == 0)|base.B2i32(g == 16) != 0 {
		goto bA
	}
bB:
	aO = bT
	cW = bU
	aP = bV
k:
	id = m.G1
	if id == 0 {
		goto bC
	}
	cY = cW
bD:
	ie = m.G1
	if ie == 0 {
		goto bE
	}
	ao = aO
	ap = cY
	aq = aP
	ar = aN
	ay = cm
	as = bR
d:
	ih = m.G1
	if ih == 0 {
		goto bF
	}
	ev = ao
	ew = ap
	ex = as
bG:
	c1 = ev
	bY = ew
	bZ = aq
	b0 = ar
	cn = ay
	aQ = ex
l:
	ik = m.G1
	if ik == 0 {
		goto bH
	}
	b1 = c1
bI:
	im = m.G1
	if base.B2i32(im == 0)|base.B2i32(g == 17) != 0 {
		goto bJ
	}
bK:
	ey = b1
	ez = bY
	aR = bZ
	at = b0
	az = cn
	au = aQ
bL:
	io = m.G1
	if io == 0 {
		goto bM
	}
	b2 = ey
	w = ez
bN:
	ip = m.G1
	if ip == 0 {
		goto bO
	}
	b3 = b2
bP:
	is = m.G1
	if is == 0 {
		goto bQ
	}
	b4 = b3
	b5 = aR
bR:
	iv = m.G1
	if base.B2i32(iv == 0)|base.B2i32(g == 18) != 0 {
		goto bS
	}
	eE = b4
bT:
	c2 = eE
	c3 = b5
bU:
	iy = m.G1
	if iy == 0 {
		goto bV
	}
	eF = c2
	av = c3
bW:
	iz = m.G1
	if iz == 0 {
		goto bX
	}
	c5 = eF
	b7 = w
	c6 = r
bY:
	iA = m.G1
	if base.B2i32(iA == 0)|base.B2i32(g == 19) != 0 {
		goto bZ
	}
	eK = c6
b0:
	aw = c5
	Q = b7
	R = av
	A = eK
e:
	iD = m.G1
	if iD != 0 {
		goto b1
	}
	aS = base.B2i32(d == 0)
b2:
	iE = m.G1
	if iE == 0 {
		goto b3
	}
	b8 = aS
	aT = Q
	aU = R
b4:
	iF = m.G1
	if iF == 0 {
		goto b5
	}
	b9 = b8
b6:
	iH = m.G1
	if base.B2i32(iH == 0)|base.B2i32(g == 20) != 0 {
		goto b7
	}
	aV = A
b8:
	iK = m.G1
	if iK == 0 {
		goto b9
	}
	eO = b9
ca:
	eP = eO
	eQ = aV
cb:
	iL = m.G1
	if iL != 0 {
		goto cc
	}
	eR = 0
cd:
	ca = eP
	cb = aT
	cc = aU
	Z = eR
h:
	iM = m.G1
	if iM == 0 {
		goto ce
	}
	c7 = ca
	cd = cb
cf:
	iO = m.G1
	if iO == 0 {
		goto cg
	}
	ce = c7
	G = cc
ch:
	iP = m.G1
	if iP == 0 {
		goto ci
	}
	cf = ce
	cg = d
	aW = cd
	ch = at
cj:
	iV = m.G1
	if base.B2i32(iV == 0)|base.B2i32(g == 21) != 0 {
		goto ck
	}
	c9 = cf
cl:
	iY = m.G1
	if iY == 0 {
		goto cm
	}
	eW = c9
cn:
	eX = eW
	eY = cg
	eZ = aW
	e0 = ch
co:
	i0 = m.G1
	if i0 == 0 {
		goto cp
	}
	ci = eX
	da = G
cq:
	i2 = m.G1
	if i2 == 0 {
		goto cr
	}
	db = eY
	cj = eZ
cs:
	i4 = m.G1
	if i4 == 0 {
		goto ct
	}
	dc = ci
cu:
	i6 = m.G1
	if base.B2i32(i6 == 0)|base.B2i32(g == 22) != 0 {
		goto cv
	}
	e3 = cj
cw:
	dd = e3
cx:
	i9 = m.G1
	if i9 == 0 {
		goto cy
	}
cz:
	de = dd
m:
	jc = m.G1
	if jc == 0 {
		goto cA
	}
cB:
	ax = de
g:
	je = m.G1
	if je != 0 {
		goto cC
	}
	jf = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(jf)
	jg = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(jg)
	if Z != 0 {
		goto cD
	}
	e4 = ax
cE:
	e5 = e4
cF:
	e6 = e5
cG:
	jh = m.G1
	if jh == 0 {
		goto cH
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl - 44
	fm = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(fm)))
	fn = *(*int32)(unsafe.Add(a, uint32(B)))
	fo = *(*int32)(unsafe.Add(a, uint32(B)+8))
	fp = *(*int32)(unsafe.Add(a, uint32(B)+12))
	fq = *(*int32)(unsafe.Add(a, uint32(B)+16))
	fr = *(*int32)(unsafe.Add(a, uint32(B)+20))
	fs = *(*int32)(unsafe.Add(a, uint32(B)+24))
	jr = *(*int64)(unsafe.Add(a, uint32(B)+28))
	ft = *(*int32)(unsafe.Add(a, uint32(B)+36))
	fu = *(*int32)(unsafe.Add(a, uint32(B)+40))
	fv = *(*int32)(unsafe.Add(a, uint32(B)+4))
	c = fn
	H = fv
	d = fo
	dg = fp
	co = fq
	ab = fr
	cp = fs
	z = jr
	f = ft
	dh = fu
	goto r
a:
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = p
	jk = m.G2
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = jm + 4
	jn = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(C))) = c
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(C)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(C)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+40)) = aA
	jo = m.G2
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jq + 44
	m.StepsLeft = b
	return 0
s:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 4
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	g = fC
	goto t
u:
	fE = m.G0
	di = fE - 16
	m.G0 = di
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	cq = base.B2i32(1 < uint32(fF))
	aA = di
	goto v
w:
	if cq == 0 {
		goto cI
	}
	dk = co
cJ:
	fI = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aZ = base.B2i32(fI <= 0)
	cr = dk
	goto x
cI:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	fH = base.B2i32(uint32(dj) < 2)
	if uint32(dj) < 2 {
		e6 = 0
		goto cG
	}
	dk = fH
	goto cJ
y:
	if aZ != 0 {
		dv = aZ
		dw = cr
		dx = cp
		goto H
	}
	dl = 16
	dm = 0
	goto z
B:
	fL = *(*int32)(unsafe.Add(a, uint32(c)+100))
	fM = *(*int32)(unsafe.Add(a, uint32(fL+aB)))
	a1 = fM
	goto C
D:
	m.StepsLeft = b - 1
	Fn2400(m, a1)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		h = H
		i = d
		j = aB
		k = a0
		l = ab
		n = a1
		q = z
		o = f
		p = 0
		goto a
	}
	goto E
F:
	dp = aB + 48
	a2 = a0 + 1
	dq = *(*int32)(unsafe.Add(a, uint32(c)+104))
	dr = base.B2i32(a2 < dq)
	if a2 < dq {
		aB = dp
		a0 = a2
		dn = dr
		goto A
	}
	ds = dp
	dt = a2
	du = dr
	goto G
I:
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	dy = *(*int32)(unsafe.Add(a, uint32(c)+72))
	fS = *(*int32)(unsafe.Add(a, uint32(dy)))
	I = fS
	aC = dy
	cs = base.B2i32(fR == 0)
	goto J
K:
	if cs == 0 {
		goto cK
	}
	fV = base.B2i32(I == 0)
	if I == 0 {
		cv = fV
		ac = I
		goto i
	}
	ct = I
cL:
	fW = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	a4 = fW
	cu = ct
	goto L
cK:
	a3 = 27714136
	fU = base.B2i32(I == a3)
	if I == a3 {
		ct = a3
		goto cL
	}
	cv = fU
	ac = a3
	goto i
M:
	m.StepsLeft = b - 1
	fY = m.T0[a4].(func(*base.Module, int32) int32)(m, aC)
	a = m.M
	b = m.StepsLeft
	dz = 1
	fZ = m.G1
	if fZ == dz {
		h = H
		i = d
		j = a4
		k = aC
		l = ab
		n = cu
		q = z
		o = f
		p = dz
		goto a
	}
	dA = fY
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0
	goto P
Q:
	dB = *(*int32)(unsafe.Add(a, uint32(c)+100))
	ad = dB
	a5 = base.B2i32(dB == 0)
	goto R
S:
	if a5 != 0 {
		dH = a5
		dI = ac
		goto af
	}
	f3 = *(*int32)(unsafe.Add(a, _consts[51]))
	a6 = base.B2i32(f3 == 0)
	goto T
U:
	if a6 != 0 {
		dG = a6
		cx = ac
		goto aa
	}
	f5 = *(*int32)(unsafe.Add(a, _consts[52]))
	a7 = f5
	goto V
W:
	m.StepsLeft = b - 1
	f7 = m.T0[a7].(func(*base.Module, int32) int32)(m, ad)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		h = H
		i = d
		j = ad
		k = a7
		l = ab
		n = ac
		q = z
		o = f
		p = 2
		goto a
	}
	cw = f7
	goto X
Y:
	ga = 28484728
	dC = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = dC - cw
	gb = 28484764
	gc = *(*int32)(unsafe.Add(a, _consts[54]))
	dD = gc - 1
	*(*int32)(unsafe.Add(a, _consts[54])) = dD
	dE = dD
	dF = dC
	goto Z
ab:
	ge = *(*int32)(unsafe.Add(a, _consts[55]))
	a8 = ge
	goto ac
ad:
	m.StepsLeft = b - 1
	m.T0[a8].(func(*base.Module, int32))(m, ad)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		h = H
		i = d
		j = ad
		k = a8
		l = ab
		n = cx
		q = z
		o = f
		p = 3
		goto a
	}
	goto ae
ag:
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cy
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = 0
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+68))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	aD = dK
	a9 = base.B2i32(dK == cy)
	aE = cy
	e = dJ
	goto ah
ai:
	if a9 != 0 {
		W = H
		x = aD
		u = a9
		r = aE
		t = e
		v = z
		goto c
	}
	aF = base.B2i32(aD != 27714136)
	goto aj
ak:
	if aF != 0 {
		bf = H
		D = aD
		dX = aF
		dY = aE
		goto ar
	}
	dL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ba = base.B2i32(dL == 0)
	cz = dL
	goto al
am:
	dM = gk
	goto an
ao:
	dN = ba
	U = cz
	dO = aF
	bb = aE
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gl = m.G1
	if gl == 0 {
		goto cN
	}
	bc = dN
	J = dO
cO:
	gp = m.G1
	if gp == 0 {
		goto cP
	}
	bd = bc
cQ:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(g == 4) != 0 {
		goto cR
	}
	cA = bd
cS:
	gu = m.G1
	if gu == 0 {
		goto cT
	}
	dR = cA
	dS = bb
cU:
	dT = dR
	be = dS
cV:
	gy = m.G1
	if gy == 0 {
		goto cW
	}
	aG = dT
cX:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(g == 5) != 0 {
		goto cY
	}
cZ:
	gC = m.G1
	if gC == 0 {
		goto c0
	}
	dU = U
c1:
	cB = aG
	cC = dU
	cD = J
	dV = be
	goto ap
cN:
	gm = *(*int32)(unsafe.Add(a, uint32(U)))
	gn = *(*int32)(unsafe.Add(a, _consts[51]))
	bc = base.B2i32(gn == 0)
	J = gm
	goto cO
cP:
	if bc != 0 {
		dT = bc
		be = bb
		goto cV
	}
	gq = *(*int32)(unsafe.Add(a, _consts[52]))
	bd = gq
	goto cQ
cR:
	m.StepsLeft = b - 1
	gs = m.T0[bd].(func(*base.Module, int32) int32)(m, U)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == 1 {
		h = bd
		i = d
		j = U
		k = J
		l = bb
		n = e
		q = z
		o = f
		p = 4
		goto a
	}
	cA = gs
	goto cS
cT:
	gv = 28484728
	dP = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = dP - cA
	gw = 28484764
	gx = *(*int32)(unsafe.Add(a, _consts[54]))
	dQ = gx - 1
	*(*int32)(unsafe.Add(a, _consts[54])) = dQ
	dR = dQ
	dS = dP
	goto cU
cW:
	gz = *(*int32)(unsafe.Add(a, _consts[55]))
	aG = gz
	goto cX
cY:
	m.StepsLeft = b - 1
	m.T0[aG].(func(*base.Module, int32))(m, U)
	a = m.M
	b = m.StepsLeft
	gB = m.G1
	if gB == 1 {
		h = aG
		i = d
		j = U
		k = J
		l = be
		n = e
		q = z
		o = f
		p = 5
		goto a
	}
	goto cZ
c0:
	if J != 0 {
		dN = aG
		U = J
		dO = J
		bb = be
		goto cM
	}
	dU = J
	goto c1
aq:
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = dW
	W = cB
	x = cC
	u = cD
	r = dW
	t = e
	v = z
	goto c
as:
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	E = dZ
	ae = dZ - 1
	goto at
au:
	switch ae {
	case 0:
		cF = bf
		F = D
		d6 = E
		br = ae
		e8 = z
		goto aI
	default:
		bn = bf
		bo = D
		bp = E
		bq = ae
		ck = z
		goto aF
	case 2:
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(c)+80))
	bg = base.B2i32(e7 != 0)
	aX = e7
	goto av
aw:
	if bg != 0 {
		gH = *(*int32)(unsafe.Add(a, uint32(D)+16))
		aH = gH
		goto ax
	}
	af = bg
	ag = D
	ah = E
	ai = 0
	goto f
ay:
	m.StepsLeft = b - 1
	gJ = m.T0[aH].(func(*base.Module, int32, int64) int32)(m, e, 0)
	a = m.M
	b = m.StepsLeft
	gK = m.G1
	if gK == 1 {
		h = aH
		i = d
		j = D
		k = E
		l = ae
		n = e
		q = aX
		o = f
		p = 6
		goto a
	}
	bh = gJ
	goto az
aA:
	if bh != 0 {
		af = aH
		ag = D
		ah = E
		ai = bh
		goto f
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if d0 == 0 {
		goto c2
	}
	bi = 0
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	gM = base.B2i32(bj == bi)
	if bj == bi {
		af = gM
		ag = bj
		ah = E
		ai = bi
		goto f
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	gN = *(*int32)(unsafe.Add(a, uint32(d1)))
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+20))
	bk = gO
	bl = bj
	bm = d1
	cE = bi
	goto aB
c2:
	af = d0
	ag = D
	ah = E
	ai = 0
	goto f
aC:
	m.StepsLeft = b - 1
	gQ = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, bm, bl)
	a = m.M
	b = m.StepsLeft
	gR = m.G1
	if gR == 1 {
		h = bk
		i = d
		j = bl
		k = bm
		l = cE
		n = e
		q = aX
		o = f
		p = 7
		goto a
	}
	d2 = gQ
	goto aD
aE:
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 0
	W = af
	x = ag
	u = ah
	r = ai
	t = e
	v = aX
	goto c
aG:
	gU = base.B2i32(4 < uint32(bp))
	if 4 < uint32(bp) {
		cL = bn
		al = bo
		cM = gU
		bG = bq
		aa = ck
		goto j
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	d4 = base.B2i32(d3 == 0)
	if d3 == 0 {
		cL = bn
		al = bo
		cM = d4
		bG = bq
		aa = ck
		goto j
	}
	d5 = d4
	goto aH
aJ:
	if cF == 0 {
		goto c3
	}
	d7 = 1
c4:
	e9 = *(*int64)(unsafe.Add(a, uint32(c)+80))
	bs = base.B2i32(e9 != 0)
	K = d7
	df = e9
	goto aK
c3:
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	d7 = base.B2i32(gW != 0)
	goto c4
aL:
	if bs != 0 {
		fa = *(*int64)(unsafe.Add(a, uint32(c)+176))
		bt = base.B2i32(K|base.B2i32(fa == 0) != 1)
		s = fa
		goto aM
	}
	L = bs
	N = F
	O = K
	P = 0
	S = df
	goto b
aN:
	if bt != 0 {
		d8 = bt
		cH = br
		goto aS
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(F)+16))
	aI = gZ
	goto aO
aP:
	m.StepsLeft = b - 1
	g1 = m.T0[aI].(func(*base.Module, int32, int64) int32)(m, e, 0)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == 1 {
		h = aI
		i = d
		j = F
		k = K
		l = br
		n = e
		q = s
		o = f
		p = 8
		goto a
	}
	cG = g1
	goto aQ
aT:
	g5 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	bu = g5
	goto aU
aV:
	m.StepsLeft = b - 1
	g7 = m.T0[bu].(func(*base.Module, int32, int32, int32, int64) int32)(m, e, 27714224, 28, 0)
	a = m.M
	b = m.StepsLeft
	g8 = m.G1
	if g8 == 1 {
		h = bu
		i = d
		j = F
		k = K
		l = cH
		n = e
		q = s
		o = f
		p = 9
		goto a
	}
	d9 = g7
	goto aW
aX:
	if bv != 0 {
		L = cI
		N = F
		O = K
		P = bv
		S = s
		goto b
	}
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	bw = ha
	bx = 0
	goto aY
aZ:
	if bw != 0 {
		cJ = bw
		bB = F
		bC = K
		aj = bx
		goto a3
	}
	ea = *(*int32)(unsafe.Add(a, uint32(c)+68))
	hc = *(*int32)(unsafe.Add(a, uint32(ea)))
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+20))
	he = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	by = he | 16
	bz = ea
	bA = hd
	goto a0
a1:
	m.StepsLeft = b - 1
	hg = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, bz, by)
	a = m.M
	b = m.StepsLeft
	hh = m.G1
	if hh == 1 {
		h = by
		i = d
		j = bz
		k = bA
		l = bx
		n = e
		q = s
		o = f
		p = 10
		goto a
	}
	eb = hg
	goto a2
a4:
	if aj != 0 {
		L = cJ
		N = bB
		O = bC
		P = aj
		S = s
		goto b
	}
	hj = base.B2i32(s <= 0)
	if s <= 0 {
		L = hj
		N = bB
		O = bC
		P = aj
		S = s
		goto b
	}
	ec = *(*int32)(unsafe.Add(a, uint32(c)+68))
	hk = *(*int32)(unsafe.Add(a, uint32(ec)))
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+24))
	aJ = aA + 8
	ak = ec
	V = hl
	goto a5
a6:
	m.StepsLeft = b - 1
	hn = m.T0[V].(func(*base.Module, int32, int32) int32)(m, ak, aJ)
	a = m.M
	b = m.StepsLeft
	ho = m.G1
	if ho == 1 {
		h = aJ
		i = d
		j = ak
		k = V
		l = aj
		n = e
		q = s
		o = f
		p = 11
		goto a
	}
	bD = hn
	goto a7
a8:
	if bD != 0 {
		L = aJ
		N = ak
		O = V
		P = bD
		S = s
		goto b
	}
	ed = 0
	fb = *(*int64)(unsafe.Add(a, uint32(aA)+8))
	hq = base.B2i32(fb <= s)
	if fb <= s {
		L = hq
		N = ak
		O = V
		P = ed
		S = s
		goto b
	}
	ee = *(*int32)(unsafe.Add(a, uint32(c)+68))
	hr = *(*int32)(unsafe.Add(a, uint32(ee)))
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+16))
	bE = hs
	bF = ee
	cK = ed
	goto a9
ba:
	m.StepsLeft = b - 1
	hu = m.T0[bE].(func(*base.Module, int32, int64) int32)(m, bF, s)
	a = m.M
	b = m.StepsLeft
	hv = m.G1
	if hv == 1 {
		h = bE
		i = d
		j = bF
		k = V
		l = cK
		n = e
		q = s
		o = f
		p = 12
		goto a
	}
	ef = hu
	goto bb
bc:
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 0
	W = L
	x = N
	u = O
	r = P
	t = e
	v = S
	goto c
bd:
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	hz = *(*int32)(unsafe.Add(a, uint32(al)+4))
	bH = hz
	aK = hy
	goto be
bf:
	m.StepsLeft = b - 1
	hB = m.T0[bH].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	hC = m.G1
	if hC == 1 {
		h = bH
		i = d
		j = al
		k = aK
		l = bG
		n = e
		q = aa
		o = f
		p = 13
		goto a
	}
	cN = hB
	goto bg
bh:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = bI
	if aK != 0 {
		W = cN
		x = al
		u = aK
		r = bI
		t = e
		v = aa
		goto c
	}
	cO = *(*int32)(unsafe.Add(a, uint32(c)))
	bJ = *(*int32)(unsafe.Add(a, uint32(cO)+28))
	hE = base.B2i32(bJ == 0)
	if bJ == 0 {
		W = hE
		x = cO
		u = bJ
		r = bI
		t = e
		v = aa
		goto c
	}
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	hG = *(*int32)(unsafe.Add(a, uint32(c)+188))
	bK = hG
	bL = cO
	bM = bJ
	cP = bI
	bN = hF
	goto bi
bj:
	m.StepsLeft = b - 1
	hI = m.T0[bM].(func(*base.Module, int32, int32, int32) int32)(m, bL, bK, bN)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		h = bK
		i = d
		j = bL
		k = bM
		l = cP
		n = bN
		q = aa
		o = f
		p = 14
		goto a
	}
	eg = hI
	goto bk
bl:
	hL = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aL = hL
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn2400(m, aL)
	a = m.M
	b = m.StepsLeft
	hN = m.G1
	if hN == 1 {
		h = aL
		i = d
		j = x
		k = u
		l = r
		n = t
		q = v
		o = f
		p = 15
		goto a
	}
	goto bo
bp:
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = eh
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = eh
	goto bq
br:
	if r != 0 {
		ey = aL
		ez = x
		aR = u
		at = t
		az = v
		au = f
		goto bL
	}
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	cQ = hQ
	goto bs
bt:
	if cQ != 0 {
		bP = u
		cl = v
		goto n
	}
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if hS == 0 {
		bP = u
		cl = v
		goto n
	}
	hT = base.B2i32(d == 0)
	if d == 0 {
		ao = hT
		ap = x
		aq = u
		ar = t
		ay = v
		as = f
		goto d
	}
	hU = *(*int32)(unsafe.Add(a, uint32(c)+64))
	ei = *(*int32)(unsafe.Add(a, uint32(hU)))
	hV = base.B2i32(ei == 0)
	if ei == 0 {
		ao = hV
		ap = x
		aq = u
		ar = t
		ay = v
		as = f
		goto d
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	hW = base.B2i32(uint32(ej) < 3)
	if uint32(ej) < 3 {
		ao = hW
		ap = x
		aq = u
		ar = t
		ay = v
		as = f
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)+228))
	cR = *(*int32)(unsafe.Add(a, uint32(bO)+24))
	if cR < 0 {
		goto c5
	}
	X = cR
c6:
	cS = *(*int32)(unsafe.Add(a, uint32(bO)))
	if cS == 0 {
		goto c7
	}
	ek = cS
	ff = 0
c8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fg = ff + 100
	cT = *(*int32)(unsafe.Add(a, uint32(ek)+40))
	if cT != 0 {
		ek = cT
		ff = fg
		goto c8
	}
	cU = cT
	aY = fg
c9:
	hZ = base.B2i32(X == 0)
	if X == 0 {
		ao = hZ
		ap = cU
		aq = X
		ar = t
		ay = aY
		as = f
		goto d
	}
	fh = base.I64_div_s(aY, base.I64_extend_i32_s(X))
	h0 = base.B2i32(base.I32_wrap_i64(fh) < 25)
	if base.I32_wrap_i64(fh) < 25 {
		ao = h0
		ap = cU
		aq = X
		ar = t
		ay = aY
		as = f
		goto d
	}
	bP = X
	cl = aY
n:
	cV = *(*int32)(unsafe.Add(a, uint32(c)+228))
	bQ = *(*int32)(unsafe.Add(a, uint32(cV)))
	el = base.B2i32(bQ == 0)
	if bQ == 0 {
		c1 = el
		bY = bQ
		bZ = bP
		b0 = t
		cn = cl
		aQ = cV
		goto l
	}
	em = el
	en = bQ
	eo = bP
	cm = cl
	bR = cV
	goto bu
c5:
	hX = *(*int32)(unsafe.Add(a, uint32(bO)+36))
	hY = *(*int32)(unsafe.Add(a, uint32(bO)+32))
	fc = base.I64_div_s(0-base.I64_extend_i32_s(cR)<<10, base.I64_extend_i32_s(hX+hY))
	fd = 1000000000
	if fc < fd {
		goto da
	}
	fe = fd
db:
	X = base.I32_wrap_i64(fe)
	goto c6
da:
	fe = fc
	goto db
c7:
	cU = cS
	aY = 0
	goto c9
bw:
	am = *(*int32)(unsafe.Add(a, uint32(y)+44))
	Y = *(*int32)(unsafe.Add(a, uint32(y)+12))
	h2 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if y == h2 {
		goto dc
	}
dd:
	aM = *(*int32)(unsafe.Add(a, uint32(y)+40))
	if aM == 0 {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(aM)+44)) = am
	if am != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aM
p:
	h4 = int32(*(*uint16)(unsafe.Add(a, uint32(y)+28)))
	h5 = h4&65520 | 1
	*(*uint16)(unsafe.Add(a, uint32(y)+28)) = uint16(h5)
	js = *(*int64)(unsafe.Add(a, uint32(y)+32))
	an = Y
	bS = base.B2i32(js != 0)
	aN = aM
	goto bx
dc:
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = am
	goto dd
o:
	*(*int32)(unsafe.Add(a, uint32(am)+40)) = aM
	goto p
df:
	h3 = 2
	*(*uint8)(unsafe.Add(a, uint32(Y)+41)) = uint8(h3)
	*(*int32)(unsafe.Add(a, uint32(Y))) = 0
	goto p
de:
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = am
	if am == 0 {
		goto df
	}
	goto o
by:
	if bS != 0 {
		aO = an
		cW = y
		aP = bS
		goto k
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(an)+40)))
	h7 = base.B2i32(es == 0)
	if es == 0 {
		aO = an
		cW = y
		aP = h7
		goto k
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(y)))
	h9 = *(*int32)(unsafe.Add(a, _consts[56]))
	ia = *(*int32)(unsafe.Add(a, uint32(an)+52))
	bT = ia
	bU = h8
	bV = h9
	goto bz
bA:
	m.StepsLeft = b - 1
	m.T0[bV].(func(*base.Module, int32, int32, int32))(m, bT, bU, 0)
	a = m.M
	b = m.StepsLeft
	ic = m.G1
	if ic == 1 {
		h = bT
		i = d
		j = bU
		k = bV
		l = r
		n = aN
		q = cm
		o = bR
		p = 16
		goto a
	}
	goto bB
bC:
	cX = *(*int32)(unsafe.Add(a, uint32(bR)))
	if cX != 0 {
		ep = aO
		y = cX
		eq = aP
		er = aN
		goto bv
	}
	cY = cX
	goto bD
bE:
	ig = *(*int32)(unsafe.Add(a, uint32(c)+228))
	c1 = aO
	bY = cY
	bZ = aP
	b0 = aN
	cn = cm
	aQ = ig
	goto l
bF:
	bW = *(*int32)(unsafe.Add(a, uint32(c)+228))
	cZ = *(*int32)(unsafe.Add(a, uint32(bW)))
	if cZ != 0 {
		goto dg
	}
	et = cZ
dh:
	eu = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	*(*int32)(unsafe.Add(a, uint32(bW)+8)) = eu
	ev = eu
	ew = et
	ex = bW
	goto bG
dg:
	bX = cZ
di:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ii = int32(*(*uint16)(unsafe.Add(a, uint32(bX)+28)))
	ij = ii & 65523
	*(*uint16)(unsafe.Add(a, uint32(bX)+28)) = uint16(ij)
	c0 = *(*int32)(unsafe.Add(a, uint32(bX)+40))
	if c0 != 0 {
		bX = c0
		goto di
	}
	et = c0
	goto dh
bH:
	il = *(*int32)(unsafe.Add(a, uint32(c)+28))
	b1 = il
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn2607(m, aQ, b1)
	a = m.M
	b = m.StepsLeft
	in = m.G1
	if in == 1 {
		h = b1
		i = d
		j = bY
		k = bZ
		l = r
		n = b0
		q = cn
		o = aQ
		p = 17
		goto a
	}
	goto bK
bM:
	eA = *(*int32)(unsafe.Add(a, uint32(c)+232))
	b2 = base.B2i32(eA == 0)
	w = eA
	goto bN
bO:
	if b2 != 0 {
		eF = b2
		av = aR
		goto bW
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(w)+44)))
	iq = base.B2i32(eB == 0)
	if eB == 0 {
		aw = iq
		Q = w
		R = aR
		A = r
		goto e
	}
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(w)+43)))
	b3 = ir
	goto bP
bQ:
	if b3 != 0 {
		c2 = b3
		c3 = aR
		goto bU
	}
	eC = *(*int32)(unsafe.Add(a, uint32(w)+4))
	it = *(*int32)(unsafe.Add(a, uint32(eC)))
	iu = *(*int32)(unsafe.Add(a, uint32(it)+56))
	b4 = iu
	b5 = eC
	goto bR
bS:
	eD = 1
	m.StepsLeft = b - 1
	iw = m.T0[b4].(func(*base.Module, int32, int32, int32, int32) int32)(m, b5, 0, eD, 9)
	a = m.M
	b = m.StepsLeft
	ix = m.G1
	if ix == eD {
		h = b4
		i = d
		j = w
		k = b5
		l = r
		n = at
		q = az
		o = au
		p = 18
		goto a
	}
	eE = iw
	goto bT
bV:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(w)+104)) = c4
	*(*uint8)(unsafe.Add(a, uint32(w)+44)) = uint8(c4)
	*(*uint8)(unsafe.Add(a, uint32(w)+47)) = uint8(c4)
	aw = c2
	Q = w
	R = c3
	A = r
	goto e
bX:
	eG = base.B2i32(d == 0)
	if d == 0 {
		aw = eG
		Q = w
		R = av
		A = r
		goto e
	}
	if r != 0 {
		aw = eG
		Q = w
		R = av
		A = r
		goto e
	}
	eH = 0
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eI = *(*int32)(unsafe.Add(a, uint32(c)+36))
	eJ = base.B2i32(uint32(eI) <= uint32(b6))
	if uint32(eI) <= uint32(b6) {
		aw = eJ
		Q = b6
		R = av
		A = eH
		goto e
	}
	c5 = eJ
	b7 = b6
	c6 = eH
	goto bY
bZ:
	m.StepsLeft = b - 1
	iB = Fn2396(m, c, b7)
	a = m.M
	b = m.StepsLeft
	iC = m.G1
	if iC == 1 {
		h = c5
		i = d
		j = b7
		k = av
		l = c6
		n = at
		q = az
		o = au
		p = 19
		goto a
	}
	eK = iB
	goto b0
b1:
	aS = aw
	goto b2
b3:
	if aS != 0 {
		ca = aS
		cb = Q
		cc = R
		Z = A
		goto h
	}
	if A != 0 {
		ca = aS
		cb = Q
		cc = R
		Z = A
		goto h
	}
	eL = *(*int32)(unsafe.Add(a, uint32(c)+64))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	b8 = base.B2i32(eM == 0)
	aT = eL
	aU = eM
	goto b4
b5:
	if b8 != 0 {
		eP = b8
		eQ = A
		goto cb
	}
	iG = *(*int32)(unsafe.Add(a, uint32(aU)+40))
	b9 = iG
	goto b6
b7:
	m.StepsLeft = b - 1
	iI = m.T0[b9].(func(*base.Module, int32, int32, int32) int32)(m, aT, 22, 0)
	a = m.M
	b = m.StepsLeft
	iJ = m.G1
	if iJ == 1 {
		h = b9
		i = d
		j = aT
		k = aU
		l = A
		n = at
		q = az
		o = au
		p = 20
		goto a
	}
	aV = iI
	goto b8
b9:
	eN = base.B2i32(aV != 12)
	if aV != 12 {
		ca = eN
		cb = aT
		cc = aU
		Z = aV
		goto h
	}
	eO = eN
	goto ca
cc:
	eR = eQ
	goto cd
ce:
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	c7 = iN
	cd = 0
	goto cf
cg:
	if c7 != 0 {
		ax = cd
		goto g
	}
	eS = *(*int32)(unsafe.Add(a, uint32(c)+232))
	ce = base.B2i32(eS == 0)
	G = eS
	goto ch
ci:
	if ce != 0 {
		eX = ce
		eY = d
		eZ = cd
		e0 = at
		goto co
	}
	c8 = 0
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(G)+43)))
	if iQ == c8 {
		ax = c8
		goto g
	}
	iR = 0
	*(*uint8)(unsafe.Add(a, uint32(G)+43)) = uint8(iR)
	eT = *(*int32)(unsafe.Add(a, uint32(G)+4))
	iS = *(*int32)(unsafe.Add(a, uint32(eT)))
	iT = *(*int32)(unsafe.Add(a, uint32(iS)+56))
	iU = int32(*(*int16)(unsafe.Add(a, uint32(G)+40)))
	cf = eT
	cg = iU + 3
	aW = c8
	ch = iT
	goto cj
ck:
	eU = 1
	m.StepsLeft = b - 1
	iW = m.T0[ch].(func(*base.Module, int32, int32, int32, int32) int32)(m, cf, cg, eU, 6)
	a = m.M
	b = m.StepsLeft
	iX = m.G1
	if iX == eU {
		h = cf
		i = cg
		j = aW
		k = G
		l = Z
		n = ch
		q = az
		o = au
		p = 21
		goto a
	}
	c9 = iW
	goto cl
cm:
	if c9 != 0 {
		goto dj
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(G)+43)))
	if eV != 0 {
		ax = aW
		goto g
	}
	eW = eV
	goto cn
dj:
	iZ = 1
	*(*uint8)(unsafe.Add(a, uint32(G)+43)) = uint8(iZ)
	ax = aW
	goto g
cp:
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	i1 = *(*int32)(unsafe.Add(a, uint32(e1)))
	ci = i1
	da = e1
	goto cq
cr:
	if ci != 0 {
		i3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
		db = i3
		cj = 0
		goto cs
	}
	de = 0
	goto m
ct:
	if db != 0 {
		dd = cj
		goto cx
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(ci)+32))
	dc = i5
	goto cu
cv:
	e2 = 1
	m.StepsLeft = b - 1
	i7 = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, da, e2)
	a = m.M
	b = m.StepsLeft
	i8 = m.G1
	if i8 == e2 {
		h = dc
		i = db
		j = cj
		k = da
		l = Z
		n = e0
		q = az
		o = au
		p = 22
		goto a
	}
	e3 = i7
	goto cw
cy:
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if ja == 5 {
		de = dd
		goto m
	}
	jb = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(jb)
	goto cz
cA:
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(jd)
	goto cB
cC:
	e5 = ax
	goto cF
cD:
	e4 = Z
	goto cE
cH:
	m.G0 = aA + 16
	m.StepsLeft = b
	return e6
}
func Fn2800(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, fF, fG, fH, fI, fJ, K, fK, fL, fM, fN, fO, fP, fQ, fR, fS int32
	var fT, fU, fV, fW, fX, fY, O, Q, do, dp, dq, dr, aT, ds, an, ao int32
	var ap, aU, aq, ar, as, fZ, f0, f1, f2, f3, f4, f5, h, f6, f7, dt int32
	var du, f8, dv, at, d, J, Z, A, f9, dw, b9, ga, dx, gb, gc, au int32
	var gd, dy, dz, dA, dB, dC, dD, ge, dE, dF, dG, ca, c, aV, g, gf int32
	var aW, aX, gg, dH, gh, gi, e, aY, gj, gk, dI, dJ, gl, gm, gn, gp int32
	var gq, av, aw, T, f, ax, R, i, gr, dK, gs, gt, gu, aZ, gv, gw int32
	var gx, dL, dM, cb, a0, gy, dN, dO, a1, E, cc, gz, a2, gA, gB, gC int32
	var a3, gD, dP, dQ, a4, a5, B, gE, gF, a6, gG, gH, gI, ay, a7, az int32
	var gJ, gK, gL, a8, gM, gN, aA, gO, dR, dS, dT, dU, a9, ba, cd, gP int32
	var ce, gQ, gR, gS, bb, gT, dV, cf, aB, C, gU, gV, bc, H, gW, gX int32
	var gY, gZ, dW, aa, g0, g1, dX, g2, dY, cg, ch, ci, cj, g3, g4, g5 int32
	var bd, g6, dZ, ck, be, g7, d0, bf, D, g8, cl, cm, aC, g9, bg, ha int32
	var d1, d2, d3, d4, bh, bi, hb, d5, hc, hd, he, hf, hg, bj, hh, hi int32
	var hj, hk, d6, aD, cn, d7, hl, hm, hn, ho, hp, hq, hr, bk, I, d8 int32
	var hs, bl, ht, d9, hu, hv, aE, hw, hx, ea, hy, co, hz, eb, hA, hB int32
	var aF, hC, ec, hD, ed, hE, hF, hG, hH, ee, hI, hJ, hK, cp, hL, hM int32
	var bm, hN, ef, hO, cq, cr, hP, hQ, hR, hS, hT, hU, bn, hV, hW, hX int32
	var bo, hY, aG, hZ, cs, ct, h0, h1, h2, h3, h4, h5, eg, ab, h6, h7 int32
	var h8, h9, eh, cu, ia, ib, ac, bp, P, ic, ei, ej, cv, ek, el, bq int32
	var cw, id, ie, ig, cx, ih, ad, cy, ii, em, en, ij, ae, br, ik, eo int32
	var il, im, in, cz, io, cA, ip, iq, ir, ep, cB, aH, is, eq, er, es int32
	var it, iu, bs, bt, iv, iw, ix, et, iy, bu, bv, af, iz, bw, iA, iB int32
	var iC, eu, ev, cC, iD, iE, bx, by, iF, iG, iH, cD, iI, bz, cE, iJ int32
	var ew, iK, G, aI, iL, ex, iM, iN, iO, bA, iP, ey, ez, iQ, iR, iS int32
	var eA, eB, iT, iU, iV, eC, cF, bB, iW, bC, bD, iX, iY, iZ, U, cG int32
	var i0, i1, eD, i2, i3, i4, i5, bE, V, ag, i6, i7, i8, Y, i9, ja int32
	var jb, bF, ah, jc, cH, jd, je, jf, jg, jh, cI, ji, jj, jk, S, eE int32
	var eF, jl, jm, jn, jo, jp, jq, jr, bG, js, jt, ju, bH, ai, jv, eG int32
	var eH, eI, eJ, cJ, cK, jw, eK, jx, jy, cL, jz, aj, cM, W, jA, jB int32
	var bI, jC, jD, eL, jE, bJ, eM, eN, jF, jG, eO, jH, cN, jI, cO, jJ int32
	var jK, jL, eP, eQ, jM, cP, cQ, cR, cS, jN, jO, jP, jQ, jR, jS, cT int32
	var jT, jU, jV, aJ, jW, aK, jX, jY, eR, jZ, bK, bL, j0, j1, j2, cU int32
	var j3, eS, cV, j4, j5, bM, bN, j6, j7, j8, cW, eT, j, eU, eV, ak int32
	var al, am, X, j9, ka, kb, eW, kc, kd, bO, bP, ke, eX, kf, kg, kh int32
	var bQ, ki, eY, bR, kj, kk, bS, kl, km, bT, kn, ko, kp, kq, kr, ks int32
	var kt, ku, cX, kv, kw, kx, ky, kz, kA, kB, eZ, kC, aL, kD, bU, kE int32
	var kF, cY, kG, e0, kH, kI, kJ, kK, kL, kM, e1, kN, kO, kP, kQ, kR int32
	var kS, kT, kU, e2, e3, bV, bW, kV, e4, bX, cZ, c0, e5, bY, kW, e6 int32
	var e7, bZ, aM, aN, kX, aO, kY, aP, e8, kZ, e9, b0, k0, k1, k2, k3 int32
	var fa, c1, aQ, c2, b1, k4, b2, fb, fc, fd, c3, c4, c5, c6, c7, k5 int32
	var fe, c8, k6, k7, k8, b3, k9, ff, fg, c9, b4, b5, b6, la, fh, fi int32
	var lb, fj, lc, fk, fl, aR, ld, le, lf, aS, lg, lh, fm, fn, li, lj int32
	var lk, ll, lm, fo, fp, da, fq, db, dc, dd, de, df, dg, dh, di, dj int32
	var dk, dl, ln, b7, b8, lo, lp, lq, fr, fs, ft, fu, fv, fw, fx, fy int32
	var fz, fA, fB, fC, fD, fE, lr, dm, dn, ls, lt, F, lu, k, l, n int32
	var o, p, q, r, s, t, u, v, w, x, y, z, lv, lw, lx, ly int32
	var lz, lA, L, lB, lC, lD int32
	var lE, lF int64
	N = 0
	fF = m.G1
	if fF == 2 {
		goto u
	}
	O = l0
	Q = l1
	do = N
	dp = N
	dq = N
	dr = N
	aT = N
	ds = N
	an = N
	ao = N
	ap = N
	aU = N
	aq = N
	ar = N
	as = N
v:
	fZ = m.G1
	if fZ == 2 {
		goto w
	}
	h = N
x:
	f6 = m.G1
	if f6 == 0 {
		goto y
	}
	at = do
	d = dp
	J = dq
	Z = dr
	A = ds
z:
	f9 = m.G1
	if f9 == 0 {
		goto A
	}
	b9 = at
B:
	ga = m.G1
	dx = 0
	if base.B2i32(ga == dx)|base.B2i32(h == dx) != 0 {
		goto C
	}
	au = b9
D:
	gd = m.G1
	if gd == 0 {
		goto E
	}
	dA = au
	dB = Z
F:
	dC = dA
	dD = dB
G:
	ge = m.G1
	if ge == 0 {
		goto H
	}
	ca = dC
	c = dD
	aV = aT
	g = aU
I:
	gf = m.G1
	if gf == 0 {
		goto J
	}
	aW = O
	aX = ca
K:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(h == 1) != 0 {
		goto L
	}
M:
	gi = m.G1
	if gi == 0 {
		F = aX
		goto b
	}
	e = aW
	aY = aX
N:
	gj = m.G1
	if gj == 0 {
		goto O
	}
	av = aV
	aw = an
	T = ao
	f = ap
	ax = aq
	R = ar
	i = as
P:
	gr = m.G1
	dK = 0
	if i&base.B2i32(gr == dK) == dK {
		goto Q
	}
	cb = aY
	a0 = aw
R:
	gy = m.G1
	if gy == 0 {
		goto S
	}
	a1 = cb
	E = av
	cc = ax
T:
	gz = m.G1
	if gz == 0 {
		goto U
	}
	a2 = a1
V:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(h == 3) != 0 {
		goto W
	}
X:
	gC = m.G1
	if gC == 0 {
		F = a2
		goto b
	}
	a3 = a2
Y:
	gD = m.G1
	if gD == 0 {
		goto Z
	}
	a4 = Q
	a5 = a0
	B = cc
aa:
	gE = m.G1
	if gE == 0 {
		goto ab
	}
	a6 = a4
ac:
	gG = m.G1
	if gG == 0 {
		goto ad
	}
	ay = a6
	a7 = a3
	az = a5
ae:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(h == 4) != 0 {
		goto af
	}
	a8 = a7
ag:
	gM = m.G1
	if gM == 0 {
		goto ah
	}
	dT = ay
	dU = a8
ai:
	a9 = dT
	ba = dU
	cd = az
l:
	gP = m.G1
	if gP != 0 {
		goto aj
	}
	ce = 0
ak:
	gQ = m.G1
	if base.B2i32(gQ == 0)|base.B2i32(h == 5) != 0 {
		goto al
	}
	bb = ba
am:
	gT = m.G1
	if bb != 0 {
		goto an
	}
	dV = 1
ao:
	if dV == 0 {
		F = bb
		goto b
	}
	cf = a9
	aB = bb
	C = ce
m:
	gU = m.G1
	if gU == 0 {
		goto ap
	}
	bc = cf
	H = T
aq:
	gW = m.G1
	if gW == 0 {
		goto ar
	}
	ci = bc
	cj = aB
as:
	g3 = m.G1
	if base.B2i32(g3 == 0)|base.B2i32(h == 6) != 0 {
		goto at
	}
	bd = cj
au:
	g6 = m.G1
	if bd != 0 {
		goto av
	}
	dZ = 1
aw:
	if dZ == 0 {
		F = bd
		goto b
	}
	ck = ci
	be = bd
n:
	g7 = m.G1
	if g7 == 0 {
		goto ax
	}
	bf = ck
	D = R
ay:
	g8 = m.G1
	if g8 == 0 {
		goto az
	}
	bh = bf
	bi = be
aA:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(h == 7) != 0 {
		goto aB
	}
	aG = bi
aC:
	hZ = m.G1
	if hZ == 0 {
		goto aD
	}
aE:
	cs = bh
	ct = aG
o:
	h0 = m.G1
	if h0 == 0 {
		goto aF
	}
	ac = cs
	bp = ct
	P = J
aG:
	ic = m.G1
	if ic == 0 {
		goto aH
	}
	bq = ac
	cw = bp
aI:
	id = m.G1
	if base.B2i32(id == 0)|base.B2i32(h == 8) != 0 {
		goto aJ
	}
	cx = cw
aK:
	ih = m.G1
	if ih == 0 {
		cB = bq
		aH = cx
		goto p
	}
	ad = bq
	cy = cx
q:
	ii = m.G1
	if ii == 0 {
		goto aL
	}
	ae = ad
	br = cy
aM:
	ik = m.G1
	if ae != 0 {
		goto aN
	}
	eo = 1
aO:
	if eo != 0 {
		goto aP
	}
	cA = br
aQ:
	ip = m.G1
	if base.B2i32(ip == 0)|base.B2i32(h == 10) != 0 {
		goto aR
	}
	ep = cA
aS:
	cB = ae
	aH = ep
p:
	is = m.G1
	if aH != 0 {
		goto aT
	}
	eq = 1
aU:
	if eq == 0 {
		F = aH
		goto b
	}
	er = cB
	es = aH
aV:
	it = m.G1
	if it == 0 {
		goto aW
	}
	bs = er
	bt = es
aX:
	iv = m.G1
	if base.B2i32(iv == 0)|base.B2i32(h == 11) != 0 {
		goto aY
	}
aZ:
	ix = m.G1
	if ix == 0 {
		goto a0
	}
	bu = bs
	bv = bt
	af = P
a1:
	iz = m.G1
	if iz == 0 {
		goto a2
	}
	bw = bu
a3:
	iA = m.G1
	if base.B2i32(iA == 0)|base.B2i32(h == 12) != 0 {
		goto a4
	}
	eu = bv
a5:
	ev = bw
	cC = eu
a6:
	iD = m.G1
	if iD == 0 {
		goto a7
	}
	bx = ev
	by = cC
a8:
	iF = m.G1
	if base.B2i32(iF == 0)|base.B2i32(h == 13) != 0 {
		goto a9
	}
ba:
	iH = m.G1
	if iH == 0 {
		goto bb
	}
	bz = bx
	cE = by
bc:
	iJ = m.G1
	if iJ == 0 {
		goto bd
	}
	G = bz
	aI = cE
be:
	iL = m.G1
	if aI != 0 {
		goto bf
	}
	ex = 1
bg:
	if ex != 0 {
		goto bh
	}
	ez = aI
bi:
	iQ = m.G1
	if iQ == 0 {
		goto bj
	}
	cF = ez
	bB = af
bk:
	iW = m.G1
	if iW == 0 {
		goto bl
	}
	bC = e
	bD = cF
bm:
	iX = m.G1
	if base.B2i32(iX == 0)|base.B2i32(h == 15) != 0 {
		goto bn
	}
bo:
	iZ = m.G1
	if iZ == 0 {
		F = bD
		goto b
	}
	U = bC
	cG = bD
bp:
	i0 = m.G1
	if i0 == 0 {
		goto bq
	}
	bE = cG
	V = bB
	ag = E
br:
	i6 = m.G1
	if base.B2i32(i6 == 0)|base.B2i32(h == 16) != 0 {
		goto bs
	}
	Y = bE
bt:
	i9 = m.G1
	if i9 == 0 {
		goto bu
	}
	bF = A
	ah = H
bv:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(h == 17) != 0 {
		goto bw
	}
	aK = bF
bx:
	jX = m.G1
	if jX == 0 {
		goto by
	}
bz:
	jY = m.G1
	if jY == 0 {
		goto bA
	}
	bK = V
	bL = aK
bB:
	j0 = m.G1
	if base.B2i32(j0 == 0)|base.B2i32(h == 18) != 0 {
		goto bC
	}
	cU = bK
bD:
	j3 = m.G1
	if j3 == 0 {
		goto bE
	}
bF:
	eS = cU
	cV = bL
bG:
	j4 = m.G1
	if j4 == 0 {
		goto bH
	}
	bM = eS
	bN = ag
bI:
	j6 = m.G1
	if base.B2i32(j6 == 0)|base.B2i32(h == 19) != 0 {
		goto bJ
	}
bK:
	j8 = m.G1
	if j8 == 0 {
		goto bL
	}
	eT = Y
bM:
	j = U
	eU = G
	eV = eT
	ak = bM
	al = bN
	am = cV
	X = ah
bN:
	j9 = m.G1
	if j9 == 0 {
		goto bO
	}
	bO = eU
	bP = eV
bP:
	ke = m.G1
	if bO != 0 {
		goto bQ
	}
	eX = 1
bR:
	if eX != 0 {
		goto bS
	}
	bR = bP
bT:
	kj = m.G1
	if kj == 0 {
		goto bU
	}
	bS = bO
bV:
	kl = m.G1
	if kl == 0 {
		goto bW
	}
	bT = bS
bX:
	kn = m.G1
	if base.B2i32(kn == 0)|base.B2i32(h == 21) != 0 {
		goto bY
	}
bZ:
	kT = m.G1
	if kT == 0 {
		goto b0
	}
	bV = bT
	bW = bR
b1:
	kV = m.G1
	if kV == 0 {
		goto b2
	}
	e4 = bW
	bX = ak
b3:
	cZ = bV
	c0 = e4
	e5 = al
	bY = am
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kW = m.G1
	if kW == 0 {
		goto b5
	}
	bZ = cZ
	aM = c0
	aN = e5
b6:
	kX = m.G1
	if kX == 0 {
		goto b7
	}
	b0 = bZ
b8:
	k0 = m.G1
	if base.B2i32(k0 == 0)|base.B2i32(h == 22) != 0 {
		goto b9
	}
ca:
	k2 = m.G1
	if k2 == 0 {
		goto cb
	}
	fa = aM
cc:
	c1 = b0
	aQ = fa
	c2 = aN
	b1 = bY
r:
	k4 = m.G1
	if k4 == 0 {
		goto cd
	}
	fc = c1
	fd = c2
ce:
	c3 = fc
	c4 = aQ
	c5 = bX
	c6 = fd
	c7 = b1
cf:
	k5 = m.G1
	if k5 == 0 {
		goto cg
	}
	c8 = c3
ch:
	k6 = m.G1
	if base.B2i32(k6 == 0)|base.B2i32(h == 23) != 0 {
		goto ci
	}
	b3 = c4
cj:
	k9 = m.G1
	if b3 != 0 {
		goto ck
	}
	ff = 1
cl:
	if ff == 0 {
		F = b3
		goto b
	}
	fg = c8
	c9 = b3
	b4 = c5
	b5 = c6
	b6 = c7
cm:
	la = m.G1
	if la == 0 {
		goto cn
	}
	aR = fg
co:
	ld = m.G1
	if base.B2i32(ld == 0)|base.B2i32(h == 24) != 0 {
		goto cp
	}
	aS = c9
cq:
	lg = m.G1
	lh = m.G1
	if lh != 0 {
		goto cr
	}
	fm = base.B2i32(B == 0)
cs:
	if fm != 0 {
		goto ct
	}
	fn = 1
cu:
	if fn != 0 {
		goto cv
	}
cw:
	lm = m.G1
	if lm == 0 {
		goto cx
	}
	fp = j
	da = aR
	fq = aS
	db = b4
	dc = c
	dd = b5
	de = b6
	df = C
	dg = X
	dh = f
	di = g
	dj = B
	dk = D
	dl = i
cy:
	ln = m.G1
	if ln == 0 {
		goto cz
	}
	b7 = fp
	b8 = fq
cA:
	lo = m.G1
	if base.B2i32(lo == 0)|base.B2i32(h == 26) != 0 {
		goto cB
	}
cC:
	lq = m.G1
	if lq == 0 {
		F = b8
		goto b
	}
	fr = b7
	fs = da
	ft = b8
	fu = db
	fv = dc
	fw = dd
	fx = de
	fy = df
	fz = dg
	fA = dh
	fB = di
	fC = dj
	fD = dk
	fE = dl
cD:
	lr = m.G1
	if lr == 0 {
		goto cE
	}
	dm = fr
	dn = ft
cF:
	ls = m.G1
	if base.B2i32(ls == 0)|base.B2i32(h == 27) != 0 {
		goto cG
	}
cH:
	F = dn
b:
	lu = m.G1
	if lu == 0 {
		goto cI
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 60
	fJ = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fK = *(*int32)(unsafe.Add(a, uint32(K)))
	fL = *(*int32)(unsafe.Add(a, uint32(K)+8))
	fM = *(*int32)(unsafe.Add(a, uint32(K)+12))
	fN = *(*int32)(unsafe.Add(a, uint32(K)+16))
	fO = *(*int32)(unsafe.Add(a, uint32(K)+20))
	fP = *(*int32)(unsafe.Add(a, uint32(K)+24))
	fQ = *(*int32)(unsafe.Add(a, uint32(K)+28))
	fR = *(*int32)(unsafe.Add(a, uint32(K)+32))
	fS = *(*int32)(unsafe.Add(a, uint32(K)+36))
	fT = *(*int32)(unsafe.Add(a, uint32(K)+40))
	fU = *(*int32)(unsafe.Add(a, uint32(K)+44))
	fV = *(*int32)(unsafe.Add(a, uint32(K)+48))
	fW = *(*int32)(unsafe.Add(a, uint32(K)+52))
	fX = *(*int32)(unsafe.Add(a, uint32(K)+56))
	fY = *(*int32)(unsafe.Add(a, uint32(K)+4))
	O = fK
	Q = fY
	do = fL
	dp = fM
	dq = fN
	dr = fO
	aT = fP
	ds = fQ
	an = fR
	ao = fS
	ap = fT
	aU = fU
	aq = fV
	ar = fW
	as = fX
	goto v
a:
	lv = m.G2
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = z
	lx = m.G2
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(lx))) = lz + 4
	lA = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(L))) = k
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(L)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(L)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(L)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(L)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(L)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(L)+48)) = w
	*(*int32)(unsafe.Add(a, uint32(L)+52)) = x
	*(*int32)(unsafe.Add(a, uint32(L)+56)) = y
	lB = m.G2
	lC = m.G2
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	*(*int32)(unsafe.Add(a, uint32(lB))) = lD + 60
	m.StepsLeft = b
	return 0
w:
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 - 4
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	h = f5
	goto x
y:
	f7 = m.G0
	dt = f7 - 112
	m.G0 = dt
	du = *(*int32)(unsafe.Add(a, uint32(O)+8))
	f8 = *(*int32)(unsafe.Add(a, uint32(du)+4))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	at = dv
	d = dt
	J = du
	Z = base.B2i32(dv == 0)
	A = f8
	goto z
A:
	if Z != 0 {
		dC = at
		dD = Z
		goto G
	}
	dw = base.B2i32(uint32(at) < 3)
	if uint32(at) < 3 {
		fp = O
		da = Q
		fq = dw
		db = J
		dc = Z
		dd = aT
		de = A
		df = an
		dg = ao
		dh = ap
		di = aU
		dj = aq
		dk = ar
		dl = as
		goto cy
	}
	b9 = dw
	goto B
C:
	m.StepsLeft = b - 1
	gb = Fn2531(m, O)
	a = m.M
	b = m.StepsLeft
	gc = m.G1
	if gc == 1 {
		k = O
		l = Q
		n = b9
		o = J
		p = Z
		q = aT
		r = A
		s = an
		t = ao
		u = ap
		v = aU
		w = aq
		x = ar
		y = as
		z = 0
		goto a
	}
	au = gb
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = au
	if au != 0 {
		F = au
		goto b
	}
	dy = 0
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if dz != 0 {
		F = dy
		goto b
	}
	dA = dy
	dB = dz
	goto F
H:
	dE = *(*int32)(unsafe.Add(a, uint32(O)+116))
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(dE)+24)))
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(O)+70)))
	ca = dF
	c = dE
	aV = base.B2i32(uint32(dG) < uint32(dF))
	g = dG
	goto I
J:
	if aV != 0 {
		e = O
		aY = ca
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 25337896
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = 84065
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 25228106
	aW = d + 48
	aX = 11
	goto K
L:
	m.StepsLeft = b - 1
	Fn2268(m, 11, 25303458, aW)
	a = m.M
	b = m.StepsLeft
	dH = 1
	gh = m.G1
	if gh == dH {
		k = aW
		l = Q
		n = aX
		o = J
		p = c
		q = aV
		r = A
		s = an
		t = ao
		u = ap
		v = g
		w = aq
		x = ar
		y = as
		z = dH
		goto a
	}
	goto M
O:
	gk = int32(*(*int8)(unsafe.Add(a, uint32(e)+68)))
	dI = *(*int32)(unsafe.Add(a, uint32(c)+64))
	dJ = dI + g<<1
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(dJ))))
	gm = int32(*(*uint16)(unsafe.Add(a, uint32(c)+26)))
	gn = *(*int32)(unsafe.Add(a, uint32(c)+56))
	gp = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(dJ)+1)))
	av = gq
	aw = dI
	T = gm
	f = gk
	ax = gl
	R = gn
	i = base.B2i32(0 <= gp)
	goto P
Q:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(h == 2) != 0 {
		goto cJ
	}
	aZ = aY
cK:
	gv = m.G1
	if gv != 0 {
		goto cL
	}
	if aZ != 0 {
		fr = e
		fs = Q
		ft = aZ
		fu = J
		fv = c
		fw = av
		fx = A
		fy = aw
		fz = T
		fA = f
		fB = g
		fC = ax
		fD = R
		fE = i
		goto cD
	}
	gw = *(*int32)(unsafe.Add(a, uint32(c)+64))
	gx = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	dL = gw
	dM = gx
cM:
	cb = dM
	a0 = dL
	goto R
cJ:
	m.StepsLeft = b - 1
	gt = Fn2843(m, c)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == 1 {
		k = e
		l = Q
		n = aY
		o = J
		p = c
		q = av
		r = A
		s = aw
		t = T
		u = f
		v = g
		w = ax
		x = R
		y = i
		z = 2
		goto a
	}
	aZ = gt
	goto cK
cL:
	dL = aw
	dM = aZ
	goto cM
S:
	dN = ax << 8
	dO = R + T&(dN|av)
	a1 = base.B2i32(uint32(a0+cb&65535) <= uint32(dO))
	E = dO
	cc = dN
	goto T
U:
	if a1 != 0 {
		a3 = a1
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 25337896
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 84072
	*(*int32)(unsafe.Add(a, uint32(d))) = 25228106
	a2 = 11
	goto V
W:
	m.StepsLeft = b - 1
	Fn2268(m, 11, 25303458, d)
	a = m.M
	b = m.StepsLeft
	gB = m.G1
	if gB == 1 {
		k = e
		l = Q
		n = a2
		o = J
		p = c
		q = E
		r = A
		s = a0
		t = T
		u = f
		v = g
		w = cc
		x = R
		y = i
		z = 3
		goto a
	}
	goto X
Z:
	dP = 0
	dQ = Q & 2
	a4 = base.B2i32(dQ == dP)
	a5 = dP
	B = dQ
	goto aa
ab:
	if a4 != 0 {
		cf = a4
		aB = a3
		C = a5
		goto m
	}
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	a6 = base.B2i32(gF == 0)
	goto ac
ad:
	if a6 != 0 {
		a9 = a6
		ba = a3
		cd = a5
		goto l
	}
	gH = *(*int32)(unsafe.Add(a, uint32(c)+76))
	gI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ay = gI
	a7 = gH
	az = 1
	goto ae
af:
	m.StepsLeft = b - 1
	gK = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, c, E)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == 1 {
		k = e
		l = ay
		n = a7
		o = J
		p = c
		q = E
		r = A
		s = az
		t = T
		u = f
		v = g
		w = B
		x = R
		y = i
		z = 4
		goto a
	}
	a8 = gK
	goto ag
ah:
	gN = *(*int32)(unsafe.Add(a, uint32(A)+40))
	aA = base.I32_div_u_s(gN<<1, int32(3))
	gO = base.B2i32(aA < ay+a8+2)
	if aA < ay+a8+2 {
		a9 = gO
		ba = aA
		cd = az
		goto l
	}
	dR = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	dS = base.B2i32(dR != 1)
	if dR != 1 {
		cf = dS
		aB = aA
		C = az
		goto m
	}
	dT = dS
	dU = aA
	goto ai
aj:
	ce = cd
	goto ak
al:
	m.StepsLeft = b - 1
	gR = Fn2723(m, e)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		k = e
		l = a9
		n = ba
		o = J
		p = c
		q = E
		r = A
		s = ce
		t = T
		u = f
		v = g
		w = B
		x = R
		y = i
		z = 5
		goto a
	}
	bb = gR
	goto am
an:
	dV = gT
	goto ao
ap:
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	bc = gV
	H = e + 116
	goto aq
ar:
	if bc != 0 {
		ck = bc
		be = aB
		goto n
	}
	gX = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+50)) = uint16(gX)
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	gZ = gY & 241
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(gZ)
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if dW != 0 {
		cg = dW
		ch = aB
		goto e
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(e)+70)))
	g0 = base.B2i32(aa == 0)
	if aa == 0 {
		cg = g0
		ch = aa
		goto e
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(H)))
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(g1)+8)))
	g2 = base.B2i32(dX == 0)
	if dX == 0 {
		cg = g2
		ch = aa
		goto e
	}
	dY = aa - 1
	*(*uint16)(unsafe.Add(a, uint32(e)+70)) = uint16(dY)
	ck = dY
	be = aa
	goto n
e:
	ci = cg
	cj = ch
	goto as
at:
	m.StepsLeft = b - 1
	g4 = Fn2803(m, e)
	a = m.M
	b = m.StepsLeft
	g5 = m.G1
	if g5 == 1 {
		k = e
		l = ci
		n = cj
		o = J
		p = c
		q = E
		r = A
		s = C
		t = H
		u = f
		v = g
		w = B
		x = R
		y = i
		z = 6
		goto a
	}
	bd = g4
	goto au
av:
	dZ = g6
	goto aw
ax:
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	bf = base.B2i32(d0&32 == 0)
	D = d0
	goto ay
az:
	if bf != 0 {
		cs = bf
		ct = be
		goto o
	}
	cl = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if cl != 0 {
		goto cN
	}
	d1 = cl
cO:
	d2 = D & 223
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(d2)
	d3 = d2
	d4 = d1
cP:
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = 0
	cs = d3
	ct = d4
	goto o
s:
	bh = cm
	bi = aC
	goto aA
cN:
	cm = *(*int32)(unsafe.Add(a, uint32(e)+64))
	aC = cl
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e != aC {
		goto cR
	}
cS:
	bg = *(*int32)(unsafe.Add(a, uint32(aC)+24))
	if bg != 0 {
		aC = bg
		goto cQ
	}
	ha = base.B2i32(e == 0)
	if e == 0 {
		d3 = ha
		d4 = bg
		goto cP
	}
	d1 = bg
	goto cO
cR:
	if cm == 0 {
		goto s
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(aC)+64))
	if g9 == cm {
		goto s
	}
	goto cS
aB:
	d5 = 0
	hc = m.G1
	if hc == 2 {
		goto cT
	}
	d6 = bi
	aD = bh
	cn = e
	d7 = d5
cU:
	hl = m.G1
	if hl == 2 {
		goto cV
	}
	bk = d5
cW:
	I = d6
	d8 = d7
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hs = m.G1
	if hs != 0 {
		goto cY
	}
	bl = base.B2i32(I == cn)
cZ:
	ht = m.G1
	if ht == 0 {
		goto c0
	}
	aE = bl
c1:
	hw = m.G1
	if hw == 0 {
		goto c2
	}
	co = aE
c3:
	hz = m.G1
	eb = 0
	if base.B2i32(hz == eb)|base.B2i32(bk == eb) != 0 {
		goto c4
	}
	aF = co
c5:
	hC = m.G1
	if aF != 0 {
		goto c6
	}
	ec = 1
c7:
	if ec != 0 {
		goto c8
	}
c9:
	hI = m.G1
	if hI == 0 {
		goto da
	}
	cp = aF
db:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(bk == 2) != 0 {
		goto dc
	}
dd:
	bm = cp
f:
	hN = m.G1
	if hN == 0 {
		goto de
	}
df:
	hO = m.G1
	if hO == 0 {
		goto dg
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	hY = m.G1
	if hY == 1 {
		k = e
		l = bh
		n = bi
		o = J
		p = c
		q = E
		r = A
		s = C
		t = H
		u = f
		v = g
		w = B
		x = D
		y = i
		z = 7
		goto a
	}
	aG = bo
	goto aC
cT:
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf - 16
	hg = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(hg)))
	hh = *(*int32)(unsafe.Add(a, uint32(bj)))
	hi = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	hj = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	hk = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	d6 = hh
	aD = hk
	cn = hi
	d7 = hj
	goto cU
g:
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = cr
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT + 4
	hU = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = I
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = cn
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = cq
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX + 16
	bo = 0
	goto d
cV:
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho - 4
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	bk = hr
	goto cW
cY:
	bl = d8
	goto cZ
c0:
	if bl != 0 {
		bm = bl
		goto f
	}
	if aD != 0 {
		goto dh
	}
di:
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	aE = hv
	goto c1
dh:
	d9 = *(*int32)(unsafe.Add(a, uint32(I)+64))
	hu = base.B2i32(d9 != aD)
	if d9 != aD {
		bm = hu
		goto f
	}
	goto di
c2:
	switch aE {
	case 0, 2:
	default:
		cp = aE
		goto db
	}
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	if hx&64 != 0 {
		goto dj
	}
	ea = base.B2i32(aE != 2)
	if ea == 0 {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = 0
dl:
	co = ea
	goto c3
dj:
	bo = 2835
	goto d
dk:
	hy = 0
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(hy)
	goto dl
c4:
	m.StepsLeft = b - 1
	hA = Fn2723(m, I)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == 1 {
		cq = co
		cr = 0
		goto g
	}
	aF = hA
	goto c5
c6:
	ec = hC
	goto c7
c8:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(bk == 1) != 0 {
		goto dm
	}
dn:
	hF = m.G1
	if hF == 0 {
		goto do
	}
	goto c9
dm:
	m.StepsLeft = b - 1
	Fn2724(m, I)
	a = m.M
	b = m.StepsLeft
	ed = 1
	hE = m.G1
	if hE == ed {
		cq = aF
		cr = ed
		goto g
	}
	goto dn
do:
	hG = 3
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(hG)
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	ee = hH & 241
	*(*uint8)(unsafe.Add(a, uint32(I)+1)) = uint8(ee)
	bm = ee
	goto f
da:
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	hK = hJ & 241
	*(*uint8)(unsafe.Add(a, uint32(I)+1)) = uint8(hK)
	bo = aF
	goto d
dc:
	m.StepsLeft = b - 1
	Fn2724(m, I)
	a = m.M
	b = m.StepsLeft
	hM = m.G1
	if hM == 1 {
		cq = cp
		cr = 2
		goto g
	}
	goto dd
de:
	ef = *(*int32)(unsafe.Add(a, uint32(I)+24))
	if ef != 0 {
		I = ef
		d8 = bm
		goto cX
	}
	goto df
dg:
	bo = 0
	goto d
aD:
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = aG
	if aG != 0 {
		F = aG
		goto b
	}
	goto aE
aF:
	h1 = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if h1 != 0 {
		goto h
	}
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+11)))
	if h2 == 0 {
		goto h
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(e)+64))
	lE = *(*int64)(unsafe.Add(a, uint32(e)+32))
	h4 = 0
	*(*uint8)(unsafe.Add(a, uint32(J)+11)) = uint8(h4)
	h5 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(h5)+8))
	if eg != 0 {
		goto dp
	}
h:
	cu = *(*int32)(unsafe.Add(a, uint32(c)+72))
	ia = *(*int32)(unsafe.Add(a, uint32(cu)+20))
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+28)))
	ac = ia
	bp = base.B2i32(ib&4 == 0)
	P = cu
	goto aG
dp:
	ab = eg
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+1)))
	if h6&16 == 0 {
		goto i
	}
	h7 = 1
	*(*uint8)(unsafe.Add(a, uint32(J)+11)) = uint8(h7)
	h8 = *(*int32)(unsafe.Add(a, uint32(ab)+64))
	if h8 != h3 {
		goto i
	}
	lF = *(*int64)(unsafe.Add(a, uint32(ab)+32))
	if lF != lE {
		goto i
	}
	h9 = 1
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(h9)
i:
	eh = *(*int32)(unsafe.Add(a, uint32(ab)+24))
	if eh != 0 {
		ab = eh
		goto dq
	}
	goto h
aH:
	if bp != 0 {
		ad = ac
		cy = bp
		goto q
	}
	ei = *(*int32)(unsafe.Add(a, uint32(ac)+28))
	ej = *(*int32)(unsafe.Add(a, uint32(P)+24))
	cv = base.B2i32(uint32(ei) < uint32(ej))
	if uint32(ei) < uint32(ej) {
		ad = ac
		cy = cv
		goto q
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ac)+104))
	el = base.B2i32(ek == 0)
	if ek == 0 {
		er = el
		es = cv
		goto aV
	}
	bq = el
	cw = cv
	goto aI
aJ:
	m.StepsLeft = b - 1
	ie = Fn2377(m, P)
	a = m.M
	b = m.StepsLeft
	ig = m.G1
	if ig == 1 {
		k = e
		l = bq
		n = cw
		o = P
		p = c
		q = E
		r = A
		s = C
		t = H
		u = f
		v = g
		w = B
		x = D
		y = i
		z = 8
		goto a
	}
	cx = ie
	goto aK
aL:
	em = *(*int32)(unsafe.Add(a, uint32(ad)+44))
	if em != 0 {
		F = em
		goto b
	}
	en = *(*int32)(unsafe.Add(a, uint32(ad)+156))
	ij = *(*int32)(unsafe.Add(a, uint32(ad)+168))
	ae = base.B2i32(uint32(en) <= uint32(ij))
	br = en
	goto aM
aN:
	eo = ik
	goto aO
aP:
	il = m.G1
	if base.B2i32(il == 0)|base.B2i32(h == 9) != 0 {
		goto dr
	}
	cz = br
ds:
	io = m.G1
	if io == 0 {
		cB = ae
		aH = cz
		goto p
	}
	cA = cz
	goto aQ
dr:
	m.StepsLeft = b - 1
	im = Fn2378(m, P)
	a = m.M
	b = m.StepsLeft
	in = m.G1
	if in == 1 {
		k = e
		l = ae
		n = br
		o = P
		p = c
		q = E
		r = A
		s = C
		t = H
		u = f
		v = g
		w = B
		x = D
		y = i
		z = 9
		goto a
	}
	cz = im
	goto ds
aR:
	m.StepsLeft = b - 1
	iq = Fn2379(m, P)
	a = m.M
	b = m.StepsLeft
	ir = m.G1
	if ir == 1 {
		k = e
		l = ae
		n = cA
		o = P
		p = c
		q = E
		r = A
		s = C
		t = H
		u = f
		v = g
		w = B
		x = D
		y = i
		z = 10
		goto a
	}
	ep = iq
	goto aS
aT:
	eq = is
	goto aU
aW:
	iu = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bs = d + 80
	bt = iu
	goto aX
aY:
	m.StepsLeft = b - 1
	m.T0[bt].(func(*base.Module, int32, int32, int32))(m, c, E, bs)
	a = m.M
	b = m.StepsLeft
	iw = m.G1
	if iw == 1 {
		k = e
		l = bs
		n = bt
		o = P
		p = c
		q = E
		r = A
		s = C
		t = H
		u = f
		v = g
		w = B
		x = D
		y = i
		z = 11
		goto a
	}
	goto aZ
a0:
	et = int32(*(*uint16)(unsafe.Add(a, uint32(d)+96)))
	iy = *(*int32)(unsafe.Add(a, uint32(d)+92))
	bu = base.B2i32(et == iy)
	bv = 0
	af = et
	goto a1
a2:
	if bu != 0 {
		ev = bu
		cC = bv
		goto a6
	}
	bw = d + 80
	goto a3
a4:
	m.StepsLeft = b - 1
	iB = Fn2844(m, c, E, bw)
	a = m.M
	b = m.StepsLeft
	iC = m.G1
	if iC == 1 {
		k = e
		l = bw
		n = bv
		o = af
		p = c
		q = E
		r = A
		s = C
		t = H
		u = f
		v = g
		w = B
		x = D
		y = i
		z = 12
		goto a
	}
	eu = iB
	goto a5
a7:
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = cC
	iE = int32(*(*uint16)(unsafe.Add(a, uint32(d)+98)))
	bx = iE
	by = d + 108
	goto a8
a9:
	m.StepsLeft = b - 1
	Fn2845(m, c, g, bx, by)
	a = m.M
	b = m.StepsLeft
	iG = m.G1
	if iG == 1 {
		k = e
		l = bx
		n = by
		o = af
		p = c
		q = E
		r = A
		s = C
		t = H
		u = f
		v = g
		w = B
		x = D
		y = i
		z = 13
		goto a
	}
	goto ba
bb:
	cD = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if cD != 0 {
		F = cD
		goto b
	}
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	bz = iI
	cE = cD
	goto bc
bd:
	if bz != 0 {
		j = e
		eU = bz
		eV = cE
		ak = af
		al = E
		am = A
		X = H
		goto bN
	}
	ew = *(*int32)(unsafe.Add(a, uint32(H)))
	iK = *(*int32)(unsafe.Add(a, uint32(ew)+20))
	G = ew
	aI = base.B2i32(0 <= iK)
	goto be
bf:
	ex = iL
	goto bg
bh:
	iM = m.G1
	if base.B2i32(iM == 0)|base.B2i32(h == 14) != 0 {
		goto dt
	}
	bA = aI
du:
	iP = m.G1
	if bA != 0 {
		goto dv
	}
	ey = 1
dw:
	if ey == 0 {
		F = bA
		goto b
	}
	ez = bA
	goto bi
dt:
	m.StepsLeft = b - 1
	iN = Fn2843(m, G)
	a = m.M
	b = m.StepsLeft
	iO = m.G1
	if iO == 1 {
		k = e
		l = G
		n = aI
		o = af
		p = c
		q = E
		r = A
		s = C
		t = H
		u = f
		v = g
		w = B
		x = D
		y = i
		z = 14
		goto a
	}
	bA = iN
	goto du
dv:
	ey = iP
	goto dw
bj:
	iR = *(*int32)(unsafe.Add(a, uint32(G)+64))
	iS = int32(*(*uint16)(unsafe.Add(a, uint32(G)+24)))
	eA = 1
	eB = iR + iS<<(uint(eA)%32)
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(eB-2))))
	iU = int32(*(*uint16)(unsafe.Add(a, uint32(G)+26)))
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(eB-eA))))
	eC = iU & (iT<<8 | iV)
	cF = eC
	bB = base.B2i32(3 < uint32(eC))
	goto bk
bl:
	if bB != 0 {
		U = e
		cG = cF
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 25337896
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 84163
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 25228106
	bC = d + 16
	bD = 11
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn2268(m, 11, 25303458, bC)
	a = m.M
	b = m.StepsLeft
	iY = m.G1
	if iY == 1 {
		k = bC
		l = G
		n = bD
		o = bB
		p = c
		q = E
		r = A
		s = C
		t = H
		u = f
		v = g
		w = B
		x = D
		y = i
		z = 15
		goto a
	}
	goto bo
bq:
	i1 = int32(*(*int8)(unsafe.Add(a, uint32(U)+68)))
	if f < i1-1 {
		goto dx
	}
	eD = H
dy:
	i2 = *(*int32)(unsafe.Add(a, uint32(eD)))
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+4))
	i4 = *(*int32)(unsafe.Add(a, uint32(G)+56))
	i5 = *(*int32)(unsafe.Add(a, uint32(G)+76))
	bE = i5
	V = i4 + cG
	ag = i3
	goto br
dx:
	eD = f<<2 + U + 124
	goto dy
bs:
	m.StepsLeft = b - 1
	i7 = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, G, V)
	a = m.M
	b = m.StepsLeft
	i8 = m.G1
	if i8 == 1 {
		k = U
		l = G
		n = bE
		o = V
		p = c
		q = ag
		r = A
		s = C
		t = H
		u = f
		v = g
		w = B
		x = D
		y = i
		z = 16
		goto a
	}
	Y = i7
	goto bt
bu:
	ja = *(*int32)(unsafe.Add(a, uint32(A)+84))
	jb = *(*int32)(unsafe.Add(a, uint32(G)+72))
	bF = jb
	ah = ja
	goto bv
bw:
	cH = 0
	jd = m.G1
	if jd == 2 {
		goto dz
	}
	S = bF
	eE = cH
	eF = cH
dA:
	jl = m.G1
	if jl == 2 {
		goto dB
	}
	bG = cH
dC:
	js = m.G1
	if js == 0 {
		goto dD
	}
	bH = eE
	ai = eF
dE:
	jv = m.G1
	if jv == 0 {
		goto dF
	}
	cJ = bH
	cK = ai
dG:
	jw = m.G1
	eK = 0
	if base.B2i32(jw == eK)|base.B2i32(bG == eK) != 0 {
		goto dH
	}
	cL = S
dI:
	jz = m.G1
	if jz == 0 {
		goto dJ
	}
	aj = cL
	cM = cJ
	W = cK
t:
	jA = m.G1
	if jA == 0 {
		goto dK
	}
	bI = cM
dL:
	jC = m.G1
	jD = m.G1
	if jD != 0 {
		goto dM
	}
	if bI != 0 {
		eQ = bI
		goto dN
	}
	eL = *(*int32)(unsafe.Add(a, uint32(W)+156))
	jE = *(*int32)(unsafe.Add(a, uint32(W)+168))
	bJ = eL
	eM = base.B2i32(uint32(eL) <= uint32(jE))
dO:
	if eM != 0 {
		goto dP
	}
	eN = 1
dQ:
	if eN != 0 {
		goto dR
	}
	cO = aj
dS:
	jJ = m.G1
	if base.B2i32(jJ == 0)|base.B2i32(bG == 2) != 0 {
		goto dT
	}
	eP = bJ
dU:
	eQ = eP
dN:
	jM = m.G1
	if jM == 0 {
		goto dV
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	jW = m.G1
	if jW == 1 {
		k = U
		l = G
		n = Y
		o = V
		p = c
		q = ag
		r = bF
		s = C
		t = ah
		u = f
		v = g
		w = B
		x = D
		y = i
		z = 17
		goto a
	}
	aK = aJ
	goto bx
dz:
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg - 12
	jh = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(jh)))
	ji = *(*int32)(unsafe.Add(a, uint32(cI)))
	jj = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	jk = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	S = ji
	eE = jj
	eF = jk
	goto dA
j:
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = cS
	jP = m.G2
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = jR + 4
	jS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cP
	*(*int32)(unsafe.Add(a, uint32(cT)+4)) = cQ
	*(*int32)(unsafe.Add(a, uint32(cT)+8)) = cR
	jT = m.G2
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = jV + 12
	aJ = 0
	goto c
dB:
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo - 4
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	bG = jr
	goto dC
dD:
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(S)+28)))
	ju = *(*int32)(unsafe.Add(a, uint32(S)+20))
	bH = base.B2i32(jt&4 == 0)
	ai = ju
	goto dE
dF:
	if bH != 0 {
		aj = S
		cM = bH
		W = ai
		goto t
	}
	eG = *(*int32)(unsafe.Add(a, uint32(ai)+28))
	eH = *(*int32)(unsafe.Add(a, uint32(S)+24))
	eI = base.B2i32(uint32(eG) < uint32(eH))
	if uint32(eG) < uint32(eH) {
		aj = S
		cM = eI
		W = ai
		goto t
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(ai)+104))
	if eJ != 0 {
		cJ = eI
		cK = eJ
		goto dG
	}
	aJ = 0
	goto c
dH:
	m.StepsLeft = b - 1
	jx = Fn2377(m, S)
	a = m.M
	b = m.StepsLeft
	jy = m.G1
	if jy == 1 {
		cP = S
		cQ = cJ
		cR = cK
		cS = 0
		goto j
	}
	cL = jx
	goto dI
dJ:
	aJ = cL
	goto c
dK:
	jB = *(*int32)(unsafe.Add(a, uint32(W)+44))
	bI = jB
	goto dL
dM:
	bJ = bI
	eM = W
	goto dO
dP:
	eN = jC
	goto dQ
dR:
	jF = m.G1
	if base.B2i32(jF == 0)|base.B2i32(bG == 1) != 0 {
		goto dW
	}
	cN = aj
dX:
	jI = m.G1
	if jI == 0 {
		goto dY
	}
	cO = cN
	goto dS
dW:
	m.StepsLeft = b - 1
	jG = Fn2378(m, aj)
	a = m.M
	b = m.StepsLeft
	eO = 1
	jH = m.G1
	if jH == eO {
		cP = aj
		cQ = bJ
		cR = W
		cS = eO
		goto j
	}
	cN = jG
	goto dX
dY:
	aJ = cN
	goto c
dT:
	m.StepsLeft = b - 1
	jK = Fn2379(m, cO)
	a = m.M
	b = m.StepsLeft
	jL = m.G1
	if jL == 1 {
		cP = cO
		cQ = bJ
		cR = W
		cS = 2
		goto j
	}
	eP = jK
	goto dU
dV:
	aJ = eQ
	goto c
by:
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = aK
	goto bz
bA:
	if aK != 0 {
		eS = V
		cV = aK
		goto bG
	}
	eR = 4
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	bK = Y - base.B2i32(jZ == 2) + eR
	bL = V - eR
	goto bB
bC:
	m.StepsLeft = b - 1
	j1 = Fn2850(m, c, g, bL, bK, ah, ag)
	a = m.M
	b = m.StepsLeft
	j2 = m.G1
	if j2 == 1 {
		k = U
		l = G
		n = Y
		o = bK
		p = c
		q = ag
		r = bL
		s = C
		t = ah
		u = f
		v = g
		w = B
		x = D
		y = i
		z = 18
		goto a
	}
	cU = j1
	goto bD
bE:
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = cU
	goto bF
bH:
	j5 = int32(*(*uint16)(unsafe.Add(a, uint32(G)+24)))
	bM = j5 - 1
	bN = d + 108
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn2845(m, G, bM, Y, bN)
	a = m.M
	b = m.StepsLeft
	j7 = m.G1
	if j7 == 1 {
		k = U
		l = G
		n = Y
		o = bM
		p = c
		q = bN
		r = cV
		s = C
		t = ah
		u = f
		v = g
		w = B
		x = D
		y = i
		z = 19
		goto a
	}
	goto bK
bL:
	cW = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if cW != 0 {
		F = cW
		goto b
	}
	eT = cW
	goto bM
bO:
	ka = *(*int32)(unsafe.Add(a, uint32(j)+20))
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+40))
	eW = kb << 1
	kc = *(*int32)(unsafe.Add(a, uint32(j)+116))
	kd = *(*int32)(unsafe.Add(a, uint32(kc)+20))
	bO = base.B2i32(kd*3 <= eW)
	bP = eW
	goto bP
bQ:
	eX = ke
	goto bR
bS:
	kf = m.G1
	if base.B2i32(kf == 0)|base.B2i32(h == 20) != 0 {
		goto dZ
	}
	bQ = bP
d0:
	ki = m.G1
	if bQ != 0 {
		goto d1
	}
	eY = 1
d2:
	if eY == 0 {
		F = bQ
		goto b
	}
	bR = bQ
	goto bT
dZ:
	m.StepsLeft = b - 1
	kg = Fn2848(m, j)
	a = m.M
	b = m.StepsLeft
	kh = m.G1
	if kh == 1 {
		k = j
		l = bO
		n = bP
		o = ak
		p = c
		q = al
		r = am
		s = C
		t = X
		u = f
		v = g
		w = B
		x = D
		y = i
		z = 20
		goto a
	}
	bQ = kg
	goto d0
d1:
	eY = ki
	goto d2
bU:
	kk = int32(*(*int8)(unsafe.Add(a, uint32(j)+68)))
	bS = base.B2i32(kk <= f)
	goto bV
bW:
	if bS != 0 {
		fg = bS
		c9 = bR
		b4 = ak
		b5 = al
		b6 = am
		goto cm
	}
	km = *(*int32)(unsafe.Add(a, uint32(j)+116))
	bT = km
	goto bX
bY:
	ko = m.G1
	if ko == 2 {
		goto d3
	}
	cX = bT
d4:
	kv = m.G1
	if kv == 2 {
		goto d5
	}
	eZ = 0
d6:
	kC = m.G1
	if kC == 0 {
		goto d7
	}
	cY = cX
d8:
	kG = m.G1
	e0 = 0
	if base.B2i32(kG == e0)|base.B2i32(eZ == e0) != 0 {
		goto d9
	}
k:
	kS = m.G1
	if kS == 1 {
		k = j
		l = bT
		n = bR
		o = ak
		p = c
		q = al
		r = am
		s = C
		t = X
		u = f
		v = g
		w = B
		x = D
		y = i
		z = 21
		goto a
	}
	goto bZ
d3:
	kp = m.G2
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = kr - 4
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	cX = ku
	goto d4
ea:
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = 0
	kK = m.G2
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	e1 = 4
	*(*int32)(unsafe.Add(a, uint32(kK))) = kM + e1
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = cY
	kP = m.G2
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = kR + e1
	goto k
d5:
	kw = m.G2
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = ky - 4
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	eZ = kB
	goto d6
d7:
	aL = *(*int32)(unsafe.Add(a, uint32(cX)+72))
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+28)))
	if kD&32 == 0 {
		cY = aL
		goto d8
	}
	bU = *(*int32)(unsafe.Add(a, uint32(aL)+20))
	kE = *(*int32)(unsafe.Add(a, uint32(bU)+144))
	*(*int32)(unsafe.Add(a, uint32(bU)+144)) = aL
	*(*int32)(unsafe.Add(a, uint32(aL)+16)) = kE
	kF = *(*int32)(unsafe.Add(a, uint32(bU)+128))
	*(*int32)(unsafe.Add(a, uint32(bU)+128)) = kF - 1
	goto k
d9:
	m.StepsLeft = b - 1
	Fn2339(m, cY)
	a = m.M
	b = m.StepsLeft
	kH = m.G1
	if kH == 1 {
		goto ea
	}
	goto k
b0:
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(j)+68)))
	e2 = kU - 1
	*(*uint8)(unsafe.Add(a, uint32(j)+68)) = uint8(e2)
	e3 = base.I32_extend8_s(e2)
	bV = e3
	bW = base.B2i32(e3 <= f)
	goto b1
b2:
	if bW != 0 {
		c3 = bV
		c4 = bW
		c5 = ak
		c6 = al
		c7 = am
		goto cf
	}
	e4 = bV
	bX = j + 120
	goto b3
b5:
	e6 = c0 - 1
	*(*uint8)(unsafe.Add(a, uint32(j)+68)) = uint8(e6)
	e7 = *(*int32)(unsafe.Add(a, uint32(bX+cZ<<2)))
	bZ = e7
	aM = e6
	aN = base.B2i32(e7 == 0)
	goto b6
b7:
	if aN != 0 {
		c1 = bZ
		aQ = aM
		c2 = aN
		b1 = bY
		goto r
	}
	aO = *(*int32)(unsafe.Add(a, uint32(bZ)+72))
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+28)))
	if kY&32 == 0 {
		b0 = aO
		goto b8
	}
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+20))
	e8 = *(*int32)(unsafe.Add(a, uint32(aP)+144))
	*(*int32)(unsafe.Add(a, uint32(aP)+144)) = aO
	*(*int32)(unsafe.Add(a, uint32(aO)+16)) = e8
	kZ = *(*int32)(unsafe.Add(a, uint32(aP)+128))
	e9 = kZ - 1
	*(*int32)(unsafe.Add(a, uint32(aP)+128)) = e9
	c1 = e9
	aQ = aM
	c2 = e8
	b1 = aP
	goto r
b9:
	m.StepsLeft = b - 1
	Fn2339(m, b0)
	a = m.M
	b = m.StepsLeft
	k1 = m.G1
	if k1 == 1 {
		k = j
		l = b0
		n = aM
		o = bX
		p = c
		q = aN
		r = bY
		s = C
		t = X
		u = f
		v = g
		w = B
		x = D
		y = i
		z = 22
		goto a
	}
	goto ca
cb:
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+68)))
	fa = k3
	goto cc
cd:
	b2 = base.I32_extend8_s(aQ)
	fb = base.B2i32(f < b2)
	if f < b2 {
		cZ = b2
		c0 = aQ
		e5 = fb
		bY = b1
		goto b4
	}
	fc = b2
	fd = fb
	goto ce
cg:
	fe = *(*int32)(unsafe.Add(a, uint32(c3<<2+j+120)))
	*(*int32)(unsafe.Add(a, uint32(j)+116)) = fe
	c8 = fe
	goto ch
ci:
	m.StepsLeft = b - 1
	k7 = Fn2848(m, j)
	a = m.M
	b = m.StepsLeft
	k8 = m.G1
	if k8 == 1 {
		k = j
		l = c8
		n = c4
		o = c5
		p = c
		q = c6
		r = c7
		s = C
		t = X
		u = f
		v = g
		w = B
		x = D
		y = i
		z = 23
		goto a
	}
	b3 = k7
	goto cj
ck:
	ff = k9
	goto cl
cn:
	fh = 0
	fi = base.B2i32(C == fh)
	if fi != fh {
		aR = fi
		goto co
	}
	lb = 2
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(lb)
	fj = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	if uint32(fj) <= uint32(g) {
		goto eb
	}
	fk = 1
ec:
	fl = 0
	*(*uint16)(unsafe.Add(a, uint32(j)+50)) = uint16(fl)
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = fk
	F = fl
	goto b
eb:
	lc = fj - 1
	*(*uint16)(unsafe.Add(a, uint32(j)+70)) = uint16(lc)
	fk = -1
	goto ec
cp:
	m.StepsLeft = b - 1
	le = Fn2805(m, j)
	a = m.M
	b = m.StepsLeft
	lf = m.G1
	if lf == 1 {
		k = j
		l = aR
		n = c9
		o = b4
		p = c
		q = b5
		r = b6
		s = C
		t = X
		u = f
		v = g
		w = B
		x = D
		y = i
		z = 24
		goto a
	}
	aS = le
	goto cq
cr:
	fm = aR
	goto cs
ct:
	fn = lg
	goto cu
cv:
	li = m.G1
	if base.B2i32(li == 0)|base.B2i32(h == 25) != 0 {
		goto ed
	}
ee:
	lk = m.G1
	if lk == 0 {
		goto ef
	}
eg:
	goto cw
ed:
	m.StepsLeft = b - 1
	Fn2724(m, j)
	a = m.M
	b = m.StepsLeft
	lj = m.G1
	if lj == 1 {
		k = j
		l = aR
		n = aS
		o = b4
		p = c
		q = b5
		r = b6
		s = C
		t = X
		u = f
		v = g
		w = B
		x = D
		y = i
		z = 25
		goto a
	}
	goto ee
ef:
	ll = 3
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(ll)
	goto eg
cx:
	if aS != 16 {
		goto eh
	}
	fo = 0
ei:
	F = fo
	goto b
eh:
	fo = aS
	goto ei
cz:
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = 25337896
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = 84056
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = 25228106
	b7 = d - -64
	b8 = 11
	goto cA
cB:
	m.StepsLeft = b - 1
	Fn2268(m, 11, 25303458, b7)
	a = m.M
	b = m.StepsLeft
	lp = m.G1
	if lp == 1 {
		k = b7
		l = da
		n = b8
		o = db
		p = dc
		q = dd
		r = de
		s = df
		t = dg
		u = dh
		v = di
		w = dj
		x = dk
		y = dl
		z = 26
		goto a
	}
	goto cC
cE:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 25337896
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 84069
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 25228106
	dm = d + 32
	dn = 11
	goto cF
cG:
	m.StepsLeft = b - 1
	Fn2268(m, 11, 25303458, dm)
	a = m.M
	b = m.StepsLeft
	lt = m.G1
	if lt == 1 {
		k = dm
		l = fs
		n = dn
		o = fu
		p = fv
		q = fw
		r = fx
		s = fy
		t = fz
		u = fA
		v = fB
		w = fC
		x = fD
		y = fE
		z = 27
		goto a
	}
	goto cH
cI:
	m.G0 = d + 112
	m.StepsLeft = b
	return F
}
func Fn3489(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aL, e4, e5, e6, e7, e8, D, e9, fa, fb, fc, fd, fe, ff, fg, fh int32
	var fi, fj, fk, g, c, f, bd, aM, F, aa, ab, dt, be, du, bf, fl int32
	var fm, fn, fo, fp, fq, fr, h, fs, ft, dv, bg, A, fu, fv, aj, N int32
	var fw, bh, fx, U, fy, cm, dw, bi, bj, bk, bl, bm, cn, co, cp, cq int32
	var cr, fz, dx, fA, fB, cs, fC, ct, ak, cu, bn, e, fD, dy, bo, bp int32
	var fE, H, fF, bq, fG, br, fH, dz, bs, fI, cv, al, dA, dB, dC, dD int32
	var cw, dE, dF, dG, cx, dH, dI, fJ, aN, cy, am, bt, fK, bu, fL, bv int32
	var fM, bw, fN, cz, an, dJ, dK, dL, dM, cA, dN, dO, dP, cB, dQ, dR int32
	var fO, aO, dS, dT, cC, ao, bx, cD, fP, dU, dV, fQ, dW, aP, cE, aQ int32
	var dX, fR, aR, by, fS, cF, cG, ap, cH, fT, dY, fU, dZ, fV, cI, aq int32
	var bz, bA, d0, d1, fW, cJ, bB, bC, bD, cK, cL, cM, cN, cO, cP, cQ int32
	var ar, cR, as, t, ac, O, fX, fY, d2, fZ, d, f0, d3, f1, d4, f2 int32
	var f3, V, f4, d5, bE, f5, f6, f7, d6, bF, f8, at, f9, ga, gb, gc int32
	var d7, cS, aS, gd, d8, ge, gf, W, gg, gh, gi, gj, bG, d9, ea, eb int32
	var ec, au, av, aw, gk, ed, gl, gm, ee, cT, bH, P, gn, gp, bI, gq int32
	var gr, gs, y, gt, bJ, gu, ef, gv, gw, cU, gx, eg, eh, ax, gy, aT int32
	var gz, aU, bK, bL, gA, gB, gC, ei, ad, bM, gD, gE, gF, bN, gG, gH int32
	var bO, ae, aV, gI, gJ, aW, gK, ej, gL, gM, gN, gO, gP, cV, gQ, gR int32
	var gS, bP, aX, cW, gT, gU, gV, gW, gX, gY, gZ, cX, g0, ek, g1, g2 int32
	var Q, g3, g4, el, g5, g6, g7, g8, em, en, g9, ha, hb, hc, hd, he int32
	var cY, hf, hg, hh, cZ, hi, X, hj, hk, bQ, hl, hm, hn, u, ho, bR int32
	var hp, eo, hq, hr, c0, hs, ep, eq, ay, ht, bS, er, aY, bT, bU, hu int32
	var hv, hw, af, es, bV, hx, hy, hz, bW, hA, hB, aZ, az, I, hC, hD int32
	var a0, hE, et, hF, hG, hH, hI, hJ, c1, hK, hL, hM, bX, a1, c2, hN int32
	var hO, hP, hQ, hR, hS, hT, c3, hU, eu, hV, hW, R, hX, hY, ev, hZ int32
	var h0, h1, h2, ew, ex, h3, h4, h5, h6, h7, h8, c4, h9, ia, ib, c5 int32
	var ic, c6, id, ey, ag, ie, ez, ig, c7, a2, ih, ii, a3, ij, c8, ik int32
	var il, im, in, io, a4, ip, iq, ir, is, S, B, a5, eA, it, iu, iv int32
	var iw, ix, iy, iz, bY, iA, eB, iB, Y, eC, iC, iD, iE, iF, iG, eD int32
	var iH, iI, aA, iJ, eE, iK, eF, iL, iM, iN, bZ, eG, iO, iP, iQ, c9 int32
	var da, iR, eH, a6, iS, eI, db, dc, dd, de, iT, iU, iV, iW, iX, iY int32
	var a7, iZ, i0, i1, df, i2, dg, i3, b0, b1, i4, dh, eJ, eK, b2, C int32
	var z, i5, i6, eL, i7, i8, eM, T, i9, ja, di, jb, jc, b3, jd, je int32
	var jf, v, jg, eN, jh, ji, eO, b4, jj, jk, jl, dj, b5, dk, jm, jn int32
	var b6, J, a8, jo, jp, b7, jq, jr, js, w, jt, b8, ju, eP, jv, jw int32
	var dl, jx, eQ, eR, dm, jy, eS, b9, aB, jz, ca, jA, jB, cb, jC, jD int32
	var jE, jF, eT, ah, jG, cc, jH, jI, cd, jJ, jK, eU, jL, ce, eV, dn int32
	var do, jM, jN, aC, ai, K, L, G, Z, jO, jP, cf, jQ, jR, jS, x int32
	var jT, cg, jU, eW, jV, jW, dp, jX, eX, eY, aD, jY, a9, eZ, ch, ci int32
	var cj, jZ, j0, j1, aE, dq, ck, j2, j3, cl, j4, j5, ba, bb, bc, j6 int32
	var j7, j8, dr, j9, ka, kb, e0, e1, kc, i, j, k, l, n, o, p int32
	var q, r, s, kd, ke, kf, kg, kh, ki, E, kj, kk, kl, e2 int32
	var aF, aG, aH, km, e3, ds, aI, aJ, aK int64
	aL = 0
	e4 = m.G1
	if e4 == 2 {
		goto H
	}
	g = l0
	c = l1
	f = l2
	bd = l3
	aM = l4
	F = l5
	aa = l6
	ab = l7
	dt = aL
	be = aL
	du = aL
	bf = aL
I:
	fl = m.G1
	if fl == 2 {
		goto J
	}
	h = aL
K:
	fs = m.G1
	if fs == 0 {
		goto L
	}
	bg = dt
	A = du
M:
	fu = m.G1
	if fu == 0 {
		goto N
	}
	cn = bd
	co = aM
	cp = bg
	cq = be
	cr = bf
O:
	fz = m.G1
	dx = 0
	if base.B2i32(fz == dx)|base.B2i32(h == dx) != 0 {
		goto P
	}
	cs = co
Q:
	fC = m.G1
	if fC == 0 {
		e1 = cs
		goto R
	}
	ct = cn
	ak = cs
	cu = cp
	bn = cq
	e = cr
t:
	fD = m.G1
	if fD == 0 {
		goto S
	}
	bo = ct
	bp = cu
T:
	fE = m.G1
	if fE == 0 {
		goto U
	}
	ar = bo
	cR = ak
	as = F
	t = ab
	ac = bp
	O = bn
V:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(h == 1) != 0 {
		goto W
	}
	d = cR
X:
	f0 = m.G1
	if f0 == 0 {
		goto Y
	}
Z:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(h == 2) != 0 {
		goto aa
	}
	V = ar
ab:
	f4 = m.G1
	if f4 == 0 {
		goto ac
	}
	bE = as
ad:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(h == 3) != 0 {
		goto ae
	}
af:
	f7 = m.G1
	if f7 == 0 {
		au = V
		av = bE
		aw = ac
		goto c
	}
	d6 = V
	bF = bE
ag:
	f8 = m.G1
	if f8 == 0 {
		goto ah
	}
	cS = d6
	aS = ac
ai:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(h == 4) != 0 {
		goto aj
	}
	W = cS
ak:
	gg = m.G1
	if gg == 0 {
		goto al
	}
	eb = W
	ec = bF
am:
	au = eb
	av = ec
	aw = aS
c:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(h == 5) != 0 {
		goto an
	}
	ee = aw
ao:
	cT = au
	bH = av
	P = ee
u:
	gn = m.G1
	if gn == 0 {
		goto ap
	}
	bI = cT
aq:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(h == 6) != 0 {
		goto ar
	}
	y = bI
as:
	gt = m.G1
	if gt != 0 {
		goto at
	}
	bJ = base.B2i32(y == 0)
au:
	gu = m.G1
	if gu == 0 {
		goto av
	}
	aU = bJ
	bK = P
	bL = O
aw:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(h == 7) != 0 {
		goto ax
	}
ay:
	gC = m.G1
	if gC == 0 {
		bO = aU
		ae = bK
		aV = bL
		goto h
	}
	ei = aU
	ad = bK
	bM = bL
az:
	gD = m.G1
	if gD == 0 {
		goto aA
	}
	bN = ei
aB:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(h == 8) != 0 {
		goto aC
	}
aD:
	bO = bN
	ae = ad
	aV = bM
h:
	gI = m.G1
	if gI == 0 {
		goto aE
	}
	aW = bO
aF:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(h == 9) != 0 {
		goto aG
	}
	X = aV
aH:
	hj = m.G1
	if hj == 0 {
		goto aI
	}
	bQ = y
aJ:
	hl = m.G1
	if base.B2i32(hl == 0)|base.B2i32(h == 10) != 0 {
		goto aK
	}
	u = bQ
aL:
	ho = m.G1
	if ho != 0 {
		goto aM
	}
	bR = base.B2i32(u == 0)
aN:
	hp = m.G1
	if hp == 0 {
		goto aO
	}
	aY = d
	bT = bR
	bU = ae
aP:
	hu = m.G1
	if base.B2i32(hu == 0)|base.B2i32(h == 11) != 0 {
		goto aQ
	}
aR:
	hw = m.G1
	if hw == 0 {
		aZ = aY
		az = bT
		I = bU
		goto i
	}
	af = aY
	es = bT
	bV = bU
aS:
	hx = m.G1
	if hx == 0 {
		goto aT
	}
	bW = es
aU:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(h == 12) != 0 {
		goto aV
	}
aW:
	aZ = af
	az = bW
	I = bV
i:
	hC = m.G1
	if hC == 0 {
		goto aX
	}
	a0 = aZ
aY:
	hE = m.G1
	if base.B2i32(hE == 0)|base.B2i32(h == 13) != 0 {
		goto aZ
	}
	c6 = X
a0:
	id = m.G1
	if id == 0 {
		b2 = a0
		C = az
		z = c6
		goto v
	}
	ey = a0
	ag = c6
a1:
	ie = m.G1
	if ie == 0 {
		goto a2
	}
	c7 = ey
	a2 = az
a3:
	ih = m.G1
	if ih == 0 {
		goto a4
	}
	a3 = c7
a5:
	ij = m.G1
	if base.B2i32(ij == 0)|base.B2i32(h == 14) != 0 {
		goto a6
	}
	dg = ag
a7:
	i3 = m.G1
	if i3 == 0 {
		b2 = a3
		C = a2
		z = dg
		goto v
	}
	b0 = a3
	b1 = dg
a8:
	i4 = m.G1
	if i4 == 0 {
		goto a9
	}
	eK = b0
ba:
	b2 = eK
	C = a2
	z = b1
v:
	i5 = m.G1
	if i5|f != 0 {
		goto bb
	}
	T = 0
bc:
	i9 = m.G1
	if i9 == 0 {
		goto bd
	}
	di = b2
be:
	jb = m.G1
	if jb == 0 {
		goto bf
	}
	b3 = di
bg:
	jd = m.G1
	if base.B2i32(jd == 0)|base.B2i32(h == 16) != 0 {
		goto bh
	}
	v = b3
bi:
	jg = m.G1
	if jg == 0 {
		goto bj
	}
	b5 = T
	dk = I
bk:
	jm = m.G1
	if base.B2i32(jm == 0)|base.B2i32(h == 17) != 0 {
		goto bl
	}
bm:
	b6 = b5
	J = v
	a8 = dk
j:
	jo = m.G1
	if jo == 0 {
		goto bn
	}
	b7 = b6
bo:
	jq = m.G1
	if base.B2i32(jq == 0)|base.B2i32(h == 18) != 0 {
		goto bp
	}
	w = a8
bq:
	jt = m.G1
	if jt != 0 {
		goto br
	}
	b8 = base.B2i32(w == 0)
bs:
	ju = m.G1
	if ju == 0 {
		goto bt
	}
	b9 = b8
	aB = J
bu:
	jz = m.G1
	if jz == 0 {
		goto bv
	}
	ca = b9
bw:
	jA = m.G1
	if base.B2i32(jA == 0)|base.B2i32(h == 19) != 0 {
		goto bx
	}
by:
	cb = ca
bz:
	jC = m.G1
	if jC == 0 {
		goto bA
	}
bB:
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(h == 20) != 0 {
		goto bC
	}
bD:
	jF = m.G1
	if jF == 0 {
		aC = cb
		ai = aB
		K = C
		L = t
		G = w
		Z = z
		goto b
	}
	eT = cb
	ah = aB
bE:
	jG = m.G1
	if jG != 0 {
		goto bF
	}
	cc = base.B2i32(ah == 0)
bG:
	jH = m.G1
	if jH == 0 {
		goto bH
	}
	cd = cc
bI:
	jJ = m.G1
	if base.B2i32(jJ == 0)|base.B2i32(h == 21) != 0 {
		goto bJ
	}
bK:
	eU = cd
bL:
	jL = m.G1
	if jL == 0 {
		goto bM
	}
	dn = eU
	do = w
bN:
	jM = m.G1
	if base.B2i32(jM == 0)|base.B2i32(h == 22) != 0 {
		goto bO
	}
bP:
	aC = dn
	ai = ah
	K = C
	L = t
	G = do
	Z = z
b:
	jO = m.G1
	if jO == 0 {
		goto bQ
	}
	cf = aC
bR:
	jQ = m.G1
	if base.B2i32(jQ == 0)|base.B2i32(h == 23) != 0 {
		goto bS
	}
	x = ai
bT:
	jT = m.G1
	if jT != 0 {
		goto bU
	}
	cg = base.B2i32(x == 0)
bV:
	jU = m.G1
	if jU == 0 {
		goto bW
	}
	ch = f
	ci = cg
	cj = Z
bX:
	jZ = m.G1
	if base.B2i32(jZ == 0)|base.B2i32(h == 24) != 0 {
		goto bY
	}
bZ:
	j1 = m.G1
	if j1 == 0 {
		ba = ch
		bb = ci
		bc = cj
		goto k
	}
	aE = ch
	dq = ci
	ck = cj
b0:
	j2 = m.G1
	if j2 == 0 {
		goto b1
	}
	cl = dq
b2:
	j4 = m.G1
	if base.B2i32(j4 == 0)|base.B2i32(h == 25) != 0 {
		goto b3
	}
b4:
	ba = aE
	bb = cl
	bc = ck
k:
	j6 = m.G1
	if base.B2i32(j6 == 0)|base.B2i32(h == 26) != 0 {
		goto b5
	}
	dr = c
b6:
	j9 = m.G1
	if base.B2i32(j9 == 0)|base.B2i32(h == 27) != 0 {
		goto b7
	}
	e0 = x
b8:
	e1 = e0
R:
	kc = m.G1
	if kc == 0 {
		goto b9
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 - 48
	e8 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(e8)))
	e9 = *(*int32)(unsafe.Add(a, uint32(D)))
	fa = *(*int32)(unsafe.Add(a, uint32(D)+8))
	fb = *(*int32)(unsafe.Add(a, uint32(D)+12))
	fc = *(*int32)(unsafe.Add(a, uint32(D)+16))
	fd = *(*int32)(unsafe.Add(a, uint32(D)+20))
	fe = *(*int32)(unsafe.Add(a, uint32(D)+24))
	ff = *(*int32)(unsafe.Add(a, uint32(D)+28))
	fg = *(*int32)(unsafe.Add(a, uint32(D)+32))
	fh = *(*int32)(unsafe.Add(a, uint32(D)+36))
	fi = *(*int32)(unsafe.Add(a, uint32(D)+40))
	fj = *(*int32)(unsafe.Add(a, uint32(D)+44))
	fk = *(*int32)(unsafe.Add(a, uint32(D)+4))
	g = e9
	c = fk
	f = fa
	bd = fb
	aM = fc
	F = fd
	aa = fe
	ab = ff
	dt = fg
	be = fh
	du = fi
	bf = fj
	goto I
a:
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = s
	kf = m.G2
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kh + 4
	ki = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(E))) = g
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = aa
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(E)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(E)+40)) = A
	*(*int32)(unsafe.Add(a, uint32(E)+44)) = r
	kj = m.G2
	kk = m.G2
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(kj))) = kl + 48
	m.StepsLeft = b
	return 0
J:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 4
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	h = fr
	goto K
L:
	ft = m.G0
	dv = ft - 80
	m.G0 = dv
	bg = base.B2i32(aM < 0)
	A = dv
	goto M
N:
	if bg != 0 {
		bi = bd
		bj = aM
		bk = bg
		bl = be
		bm = bf
		goto l
	}
	fv = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	aj = fv + aM*12
	N = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+5)))
	fw = base.B2i32(66 < uint32(N))
	if 66 < uint32(N) {
		bi = N
		bj = aj
		bk = fw
		bl = be
		bm = bf
		goto l
	}
	bh = *(*int32)(unsafe.Add(a, uint32(g)))
	fx = *(*int32)(unsafe.Add(a, uint32(F)+4))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(fx+aa*12)+5)))
	fy = base.B2i32(66 < uint32(U))
	if 66 < uint32(U) {
		ct = N
		ak = aj
		cu = U
		bn = fy
		e = bh
		goto t
	}
	cm = base.B2i32(N == 65)
	if N == 65 {
		bi = N
		bj = aj
		bk = U
		bl = cm
		bm = bh
		goto l
	}
	dw = base.B2i32(N != U)
	if N != U {
		ct = dw
		ak = aj
		cu = U
		bn = cm
		e = bh
		goto t
	}
	bi = dw
	bj = aj
	bk = U
	bl = cm
	bm = bh
l:
	cn = bi
	co = bj
	cp = bk
	cq = bl
	cr = bm
	goto O
P:
	m.StepsLeft = b - 1
	fA = Fn2992(m, g, 54, c, f)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		i = c
		j = f
		k = cn
		l = co
		n = F
		o = ab
		p = cp
		q = cq
		r = cr
		s = 0
		goto a
	}
	cs = fA
	goto Q
S:
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(ak)+10)))
	bo = dy
	bp = base.B2i32(dy&512 == 0)
	goto T
U:
	if bp != 0 {
		dW = bo
		aP = ak
		cE = bp
		aQ = bn
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(ak)))
	if H&3 == 0 {
		al = H
		goto d
	}
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if fF == 0 {
		goto ca
	}
	bq = H + 1
	if bq&3 == 0 {
		al = bq
		goto d
	}
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	if fG == 0 {
		aN = bq
		goto e
	}
	br = H + 2
	if br&3 == 0 {
		al = br
		goto d
	}
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if fH == 0 {
		aN = br
		goto e
	}
	dz = 3
	bs = H + dz
	if bs&dz == 0 {
		al = bs
		goto d
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if fI == 0 {
		aN = bs
		goto e
	}
	cv = H + 4
	if cv&3 != 0 {
		aN = cv
		goto e
	}
	al = cv
d:
	dA = al - 5
	dB = al - 4
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dC = 4
	dD = dA + dC
	cw = dB + dC
	dE = *(*int32)(unsafe.Add(a, uint32(cw)))
	dF = -2139062144
	if (16843008-dE|dE)&dF == dF {
		dA = dD
		dB = cw
		goto cb
	}
	dG = dD
	cx = cw
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dH = 1
	dI = dG + dH
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(cx))))
	if fJ != 0 {
		dG = dI
		cx = cx + dH
		goto cc
	}
	aN = dI
e:
	cy = aN - H
cd:
	am = H + cy
	if bo&4 != 0 {
		goto ce
	}
	dT = am
cf:
	cC = dT + 1
	ao = 0
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(ao+cC))))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[57]))))
	if bx == cD {
		goto ch
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+uint32(_consts[58]))))
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+uint32(_consts[58]))))
	fQ = base.B2i32(dU == dV)
	if dU == dV {
		goto x
	}
	aC = fQ
	ai = ao
	K = F
	L = ab
	G = 0
	Z = cC
	goto b
w:
	if ab != 0 {
		cL = dW
		cM = aP
		cN = F
		cO = ab
		cP = cE
		cQ = aQ
		goto m
	}
	dX = int32(*(*int16)(unsafe.Add(a, uint32(F)+32)))
	fR = base.B2i32(aa == dX)
	if aa == dX {
		cL = fR
		cM = aP
		cN = F
		cO = ab
		cP = cE
		cQ = aQ
		goto m
	}
	aR = 0
	by = *(*int32)(unsafe.Add(a, uint32(F)+8))
	fS = base.B2i32(by == aR)
	if by == aR {
		aC = fS
		ai = aP
		K = F
		L = by
		G = aR
		Z = aQ
		goto b
	}
	cF = aP
	cG = F
	ap = by
	cH = aQ
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fT = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	dY = int32(*(*int16)(unsafe.Add(a, uint32(fT))))
	fU = base.B2i32(aa != dY)
	if aa != dY {
		cJ = fU
		bB = cF
		bC = cG
		bD = cH
		goto n
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(ap)+36))
	if dZ != 0 {
		cJ = dZ
		bB = cF
		bC = cG
		bD = cH
		goto n
	}
	fV = *(*int32)(unsafe.Add(a, uint32(ap)+32))
	cI = *(*int32)(unsafe.Add(a, uint32(fV)))
	aq = 0
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(aq+cI))))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+uint32(_consts[57]))))
	if bz == bA {
		goto ck
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+uint32(_consts[58]))))
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+uint32(_consts[58]))))
	fW = base.B2i32(d0 != d1)
	if d0 != d1 {
		cJ = fW
		bB = aq
		bC = cI
		bD = bA
		goto n
	}
cl:
	aq = aq + 1
	goto cj
ca:
	cy = 0
	goto cd
ce:
	bt = am + 1
	if bt&3 == 0 {
		an = bt
		goto f
	}
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	if fK == 0 {
		goto cm
	}
	bu = am + 2
	if bu&3 == 0 {
		an = bu
		goto f
	}
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if fL == 0 {
		aO = bu
		goto g
	}
	e2 = 3
	bv = am + e2
	if bv&e2 == 0 {
		an = bv
		goto f
	}
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	if fM == 0 {
		aO = bv
		goto g
	}
	bw = am + 4
	if bw&3 == 0 {
		an = bw
		goto f
	}
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	if fN == 0 {
		aO = bw
		goto g
	}
	cz = am + 5
	if cz&3 != 0 {
		aO = cz
		goto g
	}
	an = cz
f:
	dJ = an - 5
	dK = an - 4
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dL = 4
	dM = dJ + dL
	cA = dK + dL
	dN = *(*int32)(unsafe.Add(a, uint32(cA)))
	dO = -2139062144
	if (16843008-dN|dN)&dO == dO {
		dJ = dM
		dK = cA
		goto cn
	}
	dP = dM
	cB = cA
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dQ = 1
	dR = dP + dQ
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(cB))))
	if fO != 0 {
		dP = dR
		cB = cB + dQ
		goto co
	}
	aO = dR
g:
	dS = aO - bt
cp:
	dT = cy + (dS + H) + 1
	goto cf
cm:
	dS = 0
	goto cp
x:
	ao = ao + 1
	goto cg
ch:
	fP = base.B2i32(bx == 0)
	if bx == 0 {
		dW = fP
		aP = ao
		cE = cD
		aQ = cC
		goto w
	}
	goto x
m:
	ar = cL
	cR = cM
	as = cN
	t = cO
	ac = cP
	O = cQ
	goto V
cq:
	aC = cJ
	ai = bB
	K = bC
	L = cK
	G = aR
	Z = bD
	goto b
n:
	cK = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	if cK != 0 {
		cF = bB
		cG = bC
		ap = cK
		cH = bD
		goto ci
	}
	goto cq
ck:
	if bz != 0 {
		goto cl
	}
	cL = bz
	cM = aq
	cN = cI
	cO = ap
	cP = aR
	cQ = bA
	goto m
W:
	m.StepsLeft = b - 1
	fY = Fn2302(m, e, 60)
	a = m.M
	b = m.StepsLeft
	d2 = 1
	fZ = m.G1
	if fZ == d2 {
		i = c
		j = f
		k = ar
		l = cR
		n = as
		o = t
		p = ac
		q = O
		r = e
		s = d2
		goto a
	}
	d = fY
	goto X
Y:
	if d != 0 {
		d6 = ar
		bF = as
		goto ag
	}
	d3 = 0
	if c == d3 {
		cT = ar
		bH = as
		P = d3
		goto u
	}
	goto Z
aa:
	d4 = 0
	m.StepsLeft = b - 1
	f2 = Fn3105(m, e, c, d4, d4)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == 1 {
		i = c
		j = f
		k = ar
		l = d
		n = as
		o = t
		p = ac
		q = O
		r = e
		s = 2
		goto a
	}
	V = f2
	goto ab
ac:
	d5 = base.B2i32(V == 0)
	if V == 0 {
		au = V
		av = d5
		aw = ac
		goto c
	}
	bE = d5
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn2275(m, e, V)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		i = c
		j = f
		k = V
		l = d
		n = bE
		o = t
		p = ac
		q = O
		r = e
		s = 3
		goto a
	}
	goto af
ah:
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aF
	*(*int64)(unsafe.Add(a, uint32(d))) = aF
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aF
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aF
	at = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = at
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aF
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aF
	*(*uint8)(unsafe.Add(a, uint32(d)+59)) = uint8(at)
	f9 = 65535
	*(*uint16)(unsafe.Add(a, uint32(d)+34)) = uint16(f9)
	ga = 36
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ga)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 52
	gb = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = gb
	gc = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(d)+55)) = gc
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 1
	d7 = base.B2i32(c == at)
	if c == at {
		cT = d7
		bH = bF
		P = at
		goto u
	}
	cS = d7
	aS = at
	goto ai
aj:
	d8 = 0
	m.StepsLeft = b - 1
	ge = Fn3105(m, e, c, d8, d8)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		i = c
		j = f
		k = cS
		l = d
		n = bF
		o = t
		p = aS
		q = O
		r = e
		s = 4
		goto a
	}
	W = ge
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 1
	gh = base.B2i32(W == 0)
	if W == 0 {
		au = W
		av = gh
		aw = aS
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = W
	gi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(W)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = gi | gj&4194824
	bG = *(*int32)(unsafe.Add(a, uint32(W)+24))
	d9 = base.B2i32(bG <= 0)
	if bG <= 0 {
		au = bG
		av = d9
		aw = aS
		goto c
	}
	ea = bG + 1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ea
	eb = ea
	ec = d9
	goto am
an:
	ed = 0
	m.StepsLeft = b - 1
	gl = Fn3105(m, e, c, ed, ed)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		i = c
		j = f
		k = au
		l = d
		n = av
		o = t
		p = aw
		q = O
		r = e
		s = 5
		goto a
	}
	ee = gl
	goto ao
ap:
	gp = *(*int32)(unsafe.Add(a, uint32(g)))
	bI = gp
	goto aq
ar:
	m.StepsLeft = b - 1
	gr = Fn2302(m, bI, 52)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == 1 {
		i = c
		j = f
		k = bI
		l = d
		n = bH
		o = t
		p = P
		q = O
		r = e
		s = 6
		goto a
	}
	y = gr
	goto as
at:
	bJ = bH
	goto au
av:
	if bJ != 0 {
		ei = bJ
		ad = P
		bM = O
		goto az
	}
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = aG
	*(*int64)(unsafe.Add(a, uint32(y))) = aG
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = aG
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(y)+48)) = ef
	*(*int64)(unsafe.Add(a, uint32(y)+40)) = aG
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = aG
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = aG
	gv = 65535
	*(*uint16)(unsafe.Add(a, uint32(y)+34)) = uint16(gv)
	gw = 173
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(gw)
	cU = 1
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = cU
	if P == ef {
		ax = cU
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = P
	gx = *(*int32)(unsafe.Add(a, uint32(P)+4))
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = gx & 4194824
	eg = *(*int32)(unsafe.Add(a, uint32(P)+24))
	if eg <= 0 {
		ax = cU
		goto y
	}
	eh = eg + 1
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = eh
	ax = eh
y:
	gy = *(*int32)(unsafe.Add(a, uint32(g)))
	aT = *(*int32)(unsafe.Add(a, uint32(gy)+140))
	gz = base.B2i32(ax <= aT)
	if ax <= aT {
		bO = gz
		ae = aT
		aV = ax
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(A)+64)) = aT
	aU = A - -64
	bK = aT
	bL = ax
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn2346(m, g, 25360698, aU)
	a = m.M
	b = m.StepsLeft
	gB = m.G1
	if gB == 1 {
		i = c
		j = f
		k = y
		l = d
		n = aU
		o = t
		p = bK
		q = bL
		r = e
		s = 7
		goto a
	}
	goto ay
aA:
	gE = base.B2i32(ad == 0)
	if ad == 0 {
		bO = gE
		ae = ad
		aV = bM
		goto h
	}
	gF = *(*int32)(unsafe.Add(a, uint32(g)))
	bN = gF
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn2275(m, bN, ad)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == 1 {
		i = c
		j = f
		k = y
		l = d
		n = bN
		o = t
		p = ad
		q = bM
		r = e
		s = 8
		goto a
	}
	goto aD
aE:
	gJ = *(*int32)(unsafe.Add(a, uint32(g)))
	aW = gJ
	goto aF
aG:
	ej = 0
	gL = m.G1
	if gL == 2 {
		goto cr
	}
	bP = aW
	aX = y
	cW = ej
cs:
	gT = m.G1
	if gT == 2 {
		goto ct
	}
	cX = ej
cu:
	g0 = m.G1
	ek = 0
	if base.B2i32(g0 == ek)|base.B2i32(cX == ek) != 0 {
		goto cv
	}
	Q = cW
cw:
	g3 = m.G1
	if g3 == 0 {
		goto cx
	}
cy:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(cX == 1) != 0 {
		goto cz
	}
cA:
	g6 = m.G1
	if g6 == 0 {
		goto cB
	}
cC:
	g7 = m.G1
	if g7 == 0 {
		goto cD
	}
z:
	g8 = m.G1
	if g8 == 0 {
		goto cE
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	hi = m.G1
	if hi == 1 {
		i = c
		j = f
		k = y
		l = d
		n = aW
		o = t
		p = ae
		q = aV
		r = e
		s = 9
		goto a
	}
	X = cZ
	goto aH
cr:
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO - 12
	gP = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(gP)))
	gQ = *(*int32)(unsafe.Add(a, uint32(cV)))
	gR = *(*int32)(unsafe.Add(a, uint32(cV)+8))
	gS = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	bP = gQ
	aX = gS
	cW = gR
	goto cs
A:
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = en
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 4
	he = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = bP
	*(*int32)(unsafe.Add(a, uint32(cY)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(cY)+8)) = em
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 12
	cZ = 0
	goto o
ct:
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW - 4
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	cX = gZ
	goto cu
cv:
	m.StepsLeft = b - 1
	g1 = Fn2302(m, bP, 72)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == 1 {
		em = cW
		en = 0
		goto A
	}
	Q = g1
	goto cw
cx:
	if Q != 0 {
		goto cC
	}
	if aX == 0 {
		goto z
	}
	goto cy
cz:
	m.StepsLeft = b - 1
	Fn2275(m, bP, aX)
	a = m.M
	b = m.StepsLeft
	el = 1
	g5 = m.G1
	if g5 == el {
		em = Q
		en = el
		goto A
	}
	goto cA
cB:
	cZ = Q
	goto o
cD:
	*(*int64)(unsafe.Add(a, uint32(Q)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(Q))) = 17179869185
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = aX
	goto z
cE:
	cZ = Q
	goto o
aI:
	hk = *(*int32)(unsafe.Add(a, uint32(g)))
	bQ = hk
	goto aJ
aK:
	m.StepsLeft = b - 1
	hm = Fn2302(m, bQ, 52)
	a = m.M
	b = m.StepsLeft
	hn = m.G1
	if hn == 1 {
		i = c
		j = f
		k = bQ
		l = d
		n = aW
		o = t
		p = ae
		q = X
		r = e
		s = 10
		goto a
	}
	u = hm
	goto aL
aM:
	bR = aW
	goto aN
aO:
	if bR != 0 {
		af = d
		es = bR
		bV = ae
		goto aS
	}
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = aH
	*(*int64)(unsafe.Add(a, uint32(u))) = aH
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = aH
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(u)+48)) = eo
	*(*int64)(unsafe.Add(a, uint32(u)+40)) = aH
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = aH
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = aH
	hq = 65535
	*(*uint16)(unsafe.Add(a, uint32(u)+34)) = uint16(hq)
	hr = 173
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(hr)
	c0 = 1
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = c0
	if d == eo {
		ay = c0
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = d
	hs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = hs & 4194824
	ep = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if ep <= 0 {
		ay = c0
		goto B
	}
	eq = ep + 1
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = eq
	ay = eq
B:
	ht = *(*int32)(unsafe.Add(a, uint32(g)))
	bS = *(*int32)(unsafe.Add(a, uint32(ht)+140))
	er = base.B2i32(ay <= bS)
	if ay <= bS {
		aZ = bS
		az = er
		I = ay
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(A)+48)) = bS
	aY = A + 48
	bT = er
	bU = ay
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn2346(m, g, 25360698, aY)
	a = m.M
	b = m.StepsLeft
	hv = m.G1
	if hv == 1 {
		i = c
		j = f
		k = u
		l = aY
		n = bT
		o = t
		p = bU
		q = X
		r = e
		s = 11
		goto a
	}
	goto aR
aT:
	hy = base.B2i32(af == 0)
	if af == 0 {
		aZ = af
		az = hy
		I = bV
		goto i
	}
	hz = *(*int32)(unsafe.Add(a, uint32(g)))
	bW = hz
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn2275(m, bW, af)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == 1 {
		i = c
		j = f
		k = u
		l = af
		n = bW
		o = t
		p = bV
		q = X
		r = e
		s = 12
		goto a
	}
	goto aW
aX:
	if X != 0 {
		ey = aZ
		ag = X
		goto a1
	}
	hD = *(*int32)(unsafe.Add(a, uint32(g)))
	a0 = hD
	goto aY
aZ:
	et = 0
	hF = m.G1
	if hF == 2 {
		goto cF
	}
	bX = a0
	a1 = u
	c2 = et
cG:
	hN = m.G1
	if hN == 2 {
		goto cH
	}
	c3 = et
cI:
	hU = m.G1
	eu = 0
	if base.B2i32(hU == eu)|base.B2i32(c3 == eu) != 0 {
		goto cJ
	}
	R = c2
cK:
	hX = m.G1
	if hX == 0 {
		goto cL
	}
cM:
	hY = m.G1
	if base.B2i32(hY == 0)|base.B2i32(c3 == 1) != 0 {
		goto cN
	}
cO:
	h0 = m.G1
	if h0 == 0 {
		goto cP
	}
cQ:
	h1 = m.G1
	if h1 == 0 {
		goto cR
	}
C:
	h2 = m.G1
	if h2 == 0 {
		goto cS
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ic = m.G1
	if ic == 1 {
		i = c
		j = f
		k = u
		l = a0
		n = az
		o = t
		p = I
		q = X
		r = e
		s = 13
		goto a
	}
	c6 = c5
	goto a0
cF:
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI - 12
	hJ = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(hJ)))
	hK = *(*int32)(unsafe.Add(a, uint32(c1)))
	hL = *(*int32)(unsafe.Add(a, uint32(c1)+8))
	hM = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	bX = hK
	a1 = hM
	c2 = hL
	goto cG
D:
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = ex
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 + 4
	h8 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = bX
	*(*int32)(unsafe.Add(a, uint32(c4)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(c4)+8)) = ew
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib + 12
	c5 = 0
	goto p
cH:
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ - 4
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	c3 = hT
	goto cI
cJ:
	m.StepsLeft = b - 1
	hV = Fn2302(m, bX, 72)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == 1 {
		ew = c2
		ex = 0
		goto D
	}
	R = hV
	goto cK
cL:
	if R != 0 {
		goto cQ
	}
	if a1 == 0 {
		goto C
	}
	goto cM
cN:
	m.StepsLeft = b - 1
	Fn2275(m, bX, a1)
	a = m.M
	b = m.StepsLeft
	ev = 1
	hZ = m.G1
	if hZ == ev {
		ew = R
		ex = ev
		goto D
	}
	goto cO
cP:
	c5 = R
	goto p
cR:
	*(*int64)(unsafe.Add(a, uint32(R)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(R))) = 17179869185
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = a1
	goto C
cS:
	c5 = R
	goto p
a2:
	ez = *(*int32)(unsafe.Add(a, uint32(ag)))
	ig = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	c7 = ez
	a2 = base.B2i32(ez < ig)
	goto a3
a4:
	if a2 != 0 {
		b0 = c7
		b1 = ag
		goto a8
	}
	ii = *(*int32)(unsafe.Add(a, uint32(g)))
	a3 = ii
	goto a5
a6:
	c8 = 0
	ik = m.G1
	if ik == 2 {
		goto cT
	}
	S = a3
	B = ag
	a5 = u
	eA = c8
	e3 = 0
cU:
	it = m.G1
	if it == 2 {
		goto cV
	}
	bY = c8
cW:
	iA = m.G1
	if iA == 0 {
		goto cX
	}
	Y = eA
	eC = c8
cY:
	iC = m.G1
	if iC == 0 {
		goto cZ
	}
	ds = e3
c0:
	iG = m.G1
	eD = 0
	if base.B2i32(iG == eD)|base.B2i32(bY == eD) != 0 {
		goto c1
	}
	aA = Y
c2:
	iJ = m.G1
	if aA != 0 {
		goto c3
	}
	eE = 1
c4:
	if eE == 0 {
		a6 = aA
		goto c5
	}
	iK = m.G1
	if base.B2i32(iK == 0)|base.B2i32(bY == 1) != 0 {
		goto c6
	}
c7:
	iM = m.G1
	iN = m.G1
	if iN != 0 {
		goto c8
	}
	bZ = base.B2i32(a5 == 0)
c9:
	if bZ != 0 {
		goto da
	}
	eG = 1
db:
	if eG != 0 {
		goto dc
	}
dd:
	iQ = m.G1
	if iQ == 0 {
		goto de
	}
	c9 = bZ
	da = aA
E:
	iR = m.G1
	if iR != 0 {
		goto df
	}
	eH = c9
dg:
	a6 = eH
c5:
	iS = m.G1
	if iS == 0 {
		goto dh
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	i2 = m.G1
	if i2 == 1 {
		i = c
		j = f
		k = u
		l = a3
		n = a2
		o = t
		p = I
		q = ag
		r = e
		s = 14
		goto a
	}
	dg = df
	goto a7
cT:
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in - 24
	io = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(io)))
	ip = *(*int32)(unsafe.Add(a, uint32(a4)))
	iq = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	ir = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	km = *(*int64)(unsafe.Add(a, uint32(a4)+16))
	is = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	S = ip
	B = is
	a5 = iq
	eA = ir
	e3 = km
	goto cU
r:
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = de
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX + 4
	iY = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = S
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = dc
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = dd
	*(*int64)(unsafe.Add(a, uint32(a7)+16)) = ds
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 + 24
	df = 0
	goto q
cV:
	iu = m.G2
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = iw - 4
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	bY = iz
	goto cW
cX:
	eB = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = eB << 1
	iB = *(*int32)(unsafe.Add(a, uint32(S)+380))
	Y = eB<<5 | 8
	eC = base.B2i32(uint32(iB) <= uint32(B))
	goto cY
cZ:
	if eC != 0 {
		goto s
	}
	iD = *(*int32)(unsafe.Add(a, uint32(S)+372))
	if uint32(iD) <= uint32(B) {
		goto di
	}
	iE = *(*int32)(unsafe.Add(a, uint32(S)+376))
	if uint32(B) < uint32(iE) {
		goto s
	}
	iF = int32(*(*uint16)(unsafe.Add(a, uint32(S)+334)))
	if uint32(Y) <= uint32(iF) {
		c9 = B
		da = Y
		goto E
	}
s:
	ds = base.I64_extend_i32_u(Y)
	goto c0
di:
	if 129 <= uint32(Y) {
		goto s
	}
	c9 = B
	da = Y
	goto E
c1:
	m.StepsLeft = b - 1
	iH = Fn2303(m, S, B, ds)
	a = m.M
	b = m.StepsLeft
	iI = m.G1
	if iI == 1 {
		dc = B
		dd = Y
		de = 0
		goto r
	}
	aA = iH
	goto c2
c3:
	eE = iJ
	goto c4
c6:
	m.StepsLeft = b - 1
	Fn2523(m, S, B)
	a = m.M
	b = m.StepsLeft
	eF = 1
	iL = m.G1
	if iL == eF {
		dc = B
		dd = aA
		de = eF
		goto r
	}
	goto c7
c8:
	bZ = B
	goto c9
da:
	eG = iM
	goto db
dc:
	iO = m.G1
	if base.B2i32(iO == 0)|base.B2i32(bY == 2) != 0 {
		goto dj
	}
dk:
	goto dd
dj:
	m.StepsLeft = b - 1
	Fn2275(m, S, a5)
	a = m.M
	b = m.StepsLeft
	iP = m.G1
	if iP == 1 {
		dc = bZ
		dd = aA
		de = 2
		goto r
	}
	goto dk
de:
	df = 0
	goto q
df:
	eH = da
	goto dg
dh:
	eI = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = eI + 1
	db = a6 + eI<<4
	*(*int32)(unsafe.Add(a, uint32(db+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(db+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(db+8))) = a5
	df = a6
	goto q
a9:
	*(*int32)(unsafe.Add(a, uint32(b1))) = b0 + 1
	dh = b1 + b0<<4
	*(*int32)(unsafe.Add(a, uint32(dh+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(dh+12))) = 0
	eJ = dh + 8
	*(*int32)(unsafe.Add(a, uint32(eJ))) = u
	eK = eJ
	goto ba
bb:
	i6 = m.G1
	if base.B2i32(i6 == 0)|base.B2i32(h == 15) != 0 {
		goto dl
	}
	eM = u
dm:
	T = eM
	goto bc
dl:
	eL = 0
	m.StepsLeft = b - 1
	i7 = Fn3105(m, e, f, eL, eL)
	a = m.M
	b = m.StepsLeft
	i8 = m.G1
	if i8 == 1 {
		i = c
		j = f
		k = u
		l = b2
		n = C
		o = t
		p = I
		q = z
		r = e
		s = 15
		goto a
	}
	eM = i7
	goto dm
bd:
	ja = *(*int32)(unsafe.Add(a, uint32(g)+40))
	di = base.B2i32(ja == 0)
	goto be
bf:
	if di != 0 {
		jc = *(*int32)(unsafe.Add(a, uint32(g)))
		b3 = jc
		goto bg
	}
	b6 = T
	J = T
	a8 = I
	goto j
bh:
	m.StepsLeft = b - 1
	je = Fn2302(m, b3, 59)
	a = m.M
	b = m.StepsLeft
	jf = m.G1
	if jf == 1 {
		i = c
		j = f
		k = T
		l = b3
		n = C
		o = t
		p = I
		q = z
		r = e
		s = 16
		goto a
	}
	v = je
	goto bi
bj:
	if v == 0 {
		goto dn
	}
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = aI
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = aI
	*(*int64)(unsafe.Add(a, uint32(v))) = aI
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = eN
	*(*int64)(unsafe.Add(a, uint32(v)+40)) = aI
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = aI
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = aI
	*(*uint8)(unsafe.Add(a, uint32(v)+58)) = uint8(eN)
	jh = int32(*(*uint16)(unsafe.Add(a, _consts[61])))
	*(*uint16)(unsafe.Add(a, uint32(v)+56)) = uint16(jh)
	ji = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(v)+52)) = ji
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = v + 52
	eO = 1
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = eO
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 8704
	b4 = *(*int32)(unsafe.Add(a, uint32(T)+24))
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = b4 + eO
	jj = 65535
	*(*uint16)(unsafe.Add(a, uint32(v)+34)) = uint16(jj)
	jk = 114
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(jk)
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = T
	jl = *(*int32)(unsafe.Add(a, uint32(g)))
	dj = *(*int32)(unsafe.Add(a, uint32(jl)+140))
	if b4 < dj {
		b6 = dj
		J = v
		a8 = b4
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = dj
	b5 = A + 32
	dk = b4
	goto bk
dn:
	b6 = T
	J = T
	a8 = I
	goto j
bl:
	m.StepsLeft = b - 1
	Fn2346(m, g, 25360698, b5)
	a = m.M
	b = m.StepsLeft
	jn = m.G1
	if jn == 1 {
		i = c
		j = f
		k = b5
		l = v
		n = C
		o = t
		p = dk
		q = z
		r = e
		s = 17
		goto a
	}
	goto bm
bn:
	jp = *(*int32)(unsafe.Add(a, uint32(g)))
	b7 = jp
	goto bo
bp:
	m.StepsLeft = b - 1
	jr = Fn2302(m, b7, 52)
	a = m.M
	b = m.StepsLeft
	js = m.G1
	if js == 1 {
		i = c
		j = f
		k = b7
		l = J
		n = C
		o = t
		p = a8
		q = z
		r = e
		s = 18
		goto a
	}
	w = jr
	goto bq
br:
	b8 = b7
	goto bs
bt:
	if b8 != 0 {
		eT = b8
		ah = J
		goto bE
	}
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = aJ
	*(*int64)(unsafe.Add(a, uint32(w))) = aJ
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = aJ
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(w)+48)) = eP
	*(*int64)(unsafe.Add(a, uint32(w)+40)) = aJ
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = aJ
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = aJ
	jv = 65535
	*(*uint16)(unsafe.Add(a, uint32(w)+34)) = uint16(jv)
	jw = 50
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(jw)
	dl = 1
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = dl
	if J == eP {
		dm = dl
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = J
	jx = *(*int32)(unsafe.Add(a, uint32(J)+4))
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = jx & 4194824
	eQ = *(*int32)(unsafe.Add(a, uint32(J)+24))
	if eQ <= 0 {
		dm = dl
		goto F
	}
	eR = eQ + 1
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = eR
	dm = eR
F:
	jy = *(*int32)(unsafe.Add(a, uint32(g)))
	eS = *(*int32)(unsafe.Add(a, uint32(jy)+140))
	b9 = base.B2i32(dm <= eS)
	aB = eS
	goto bu
bv:
	if b9 != 0 {
		cb = b9
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = aB
	ca = A + 16
	goto bw
bx:
	m.StepsLeft = b - 1
	Fn2346(m, g, 25360698, ca)
	a = m.M
	b = m.StepsLeft
	jB = m.G1
	if jB == 1 {
		i = c
		j = f
		k = ca
		l = aB
		n = C
		o = t
		p = w
		q = z
		r = e
		s = 19
		goto a
	}
	goto by
bA:
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = z
	goto bB
bC:
	m.StepsLeft = b - 1
	Fn3041(m, g, w)
	a = m.M
	b = m.StepsLeft
	jE = m.G1
	if jE == 1 {
		i = c
		j = f
		k = cb
		l = aB
		n = C
		o = t
		p = w
		q = z
		r = e
		s = 20
		goto a
	}
	goto bD
bF:
	cc = eT
	goto bG
bH:
	if cc != 0 {
		eU = cc
		goto bL
	}
	jI = *(*int32)(unsafe.Add(a, uint32(g)))
	cd = jI
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn2275(m, cd, ah)
	a = m.M
	b = m.StepsLeft
	jK = m.G1
	if jK == 1 {
		i = c
		j = f
		k = cd
		l = ah
		n = C
		o = t
		p = w
		q = z
		r = e
		s = 21
		goto a
	}
	goto bK
bM:
	ce = 0
	eV = base.B2i32(z == ce)
	if z == ce {
		aC = eV
		ai = ah
		K = C
		L = t
		G = ce
		Z = z
		goto b
	}
	dn = eV
	do = ce
	goto bN
bO:
	m.StepsLeft = b - 1
	Fn2523(m, e, z)
	a = m.M
	b = m.StepsLeft
	jN = m.G1
	if jN == 1 {
		i = c
		j = f
		k = dn
		l = ah
		n = C
		o = t
		p = do
		q = z
		r = e
		s = 22
		goto a
	}
	goto bP
bQ:
	jP = *(*int32)(unsafe.Add(a, uint32(g)))
	cf = jP
	goto bR
bS:
	m.StepsLeft = b - 1
	jR = Fn2302(m, cf, 52)
	a = m.M
	b = m.StepsLeft
	jS = m.G1
	if jS == 1 {
		i = c
		j = f
		k = cf
		l = ai
		n = K
		o = L
		p = G
		q = Z
		r = e
		s = 23
		goto a
	}
	x = jR
	goto bT
bU:
	cg = cf
	goto bV
bW:
	if cg != 0 {
		aE = f
		dq = cg
		ck = Z
		goto b0
	}
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(x)+32)) = aK
	*(*int64)(unsafe.Add(a, uint32(x))) = aK
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = aK
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(x)+48)) = eW
	*(*int64)(unsafe.Add(a, uint32(x)+40)) = aK
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = aK
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = aK
	jV = 65535
	*(*uint16)(unsafe.Add(a, uint32(x)+34)) = uint16(jV)
	jW = 173
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(jW)
	dp = 1
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = dp
	if f == eW {
		aD = dp
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = f
	jX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = jX & 4194824
	eX = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if eX <= 0 {
		aD = dp
		goto G
	}
	eY = eX + 1
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = eY
	aD = eY
G:
	jY = *(*int32)(unsafe.Add(a, uint32(g)))
	a9 = *(*int32)(unsafe.Add(a, uint32(jY)+140))
	eZ = base.B2i32(aD <= a9)
	if aD <= a9 {
		ba = eZ
		bb = aD
		bc = a9
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a9
	ch = eZ
	ci = aD
	cj = a9
	goto bX
bY:
	m.StepsLeft = b - 1
	Fn2346(m, g, 25360698, A)
	a = m.M
	b = m.StepsLeft
	j0 = m.G1
	if j0 == 1 {
		i = c
		j = ch
		k = ci
		l = x
		n = K
		o = L
		p = G
		q = cj
		r = e
		s = 24
		goto a
	}
	goto bZ
b1:
	if aE == 0 {
		ba = aE
		bb = dq
		bc = ck
		goto k
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(g)))
	cl = j3
	goto b2
b3:
	m.StepsLeft = b - 1
	Fn2275(m, cl, aE)
	a = m.M
	b = m.StepsLeft
	j5 = m.G1
	if j5 == 1 {
		i = c
		j = aE
		k = cl
		l = x
		n = K
		o = L
		p = G
		q = ck
		r = e
		s = 25
		goto a
	}
	goto b4
b5:
	m.StepsLeft = b - 1
	j7 = Fn2992(m, g, 54, c, x)
	a = m.M
	b = m.StepsLeft
	j8 = m.G1
	if j8 == 1 {
		i = c
		j = ba
		k = bb
		l = x
		n = K
		o = L
		p = G
		q = bc
		r = e
		s = 26
		goto a
	}
	dr = j7
	goto b6
b7:
	m.StepsLeft = b - 1
	ka = Fn3038(m, g, dr, G)
	a = m.M
	b = m.StepsLeft
	kb = m.G1
	if kb == 1 {
		i = dr
		j = ba
		k = bb
		l = x
		n = K
		o = L
		p = G
		q = bc
		r = e
		s = 27
		goto a
	}
	e0 = ka
	goto b8
b9:
	m.G0 = A + 80
	m.StepsLeft = b
	return e1
}
func Fn3838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, io, ip, iq, ir, is, r, it, iu, iv, iw, ix, iy, iz, iA, iB int32
	var iC, iD, iE, iF, iG, iH, iI, iJ, ae, i, h, by, g, d, S, bz int32
	var j, fq, ct, dC, fr, ap, fs, aG, n, iK, iL, iM, iN, iO, iP, iQ int32
	var k, iR, ft, iS, iT, fu, fv, dD, iU, fw, dE, bA, iV, dF, aH, aV int32
	var bB, f, iW, iX, bC, iY, fx, iZ, fy, i0, i1, cu, i2, fz, cv, i3 int32
	var i4, fA, i5, cw, i6, fB, dG, dH, i7, fC, fD, dI, dJ, dK, i8, e int32
	var fE, c, i9, fF, dL, dM, fG, fH, ja, cx, V, W, q, jb, fI, jc int32
	var jd, je, jf, cy, jg, cz, jh, dN, dO, fJ, cA, ji, bD, cB, O, Q int32
	var jj, fK, jk, jl, jm, dP, jn, fL, jo, dQ, l, jp, dR, dS, bE, aI int32
	var jq, jr, fM, fN, js, jt, ju, bF, aq, fO, dT, fP, jv, jw, fQ, jx int32
	var fR, jy, jz, fS, bG, fT, fU, fV, jA, fW, dU, jB, X, Y, bH, Z int32
	var aW, jC, fX, jD, jE, jF, cC, jG, fY, fZ, jH, jI, cD, jJ, jK, cE int32
	var jL, jM, jN, aX, jO, jP, jQ, jR, cF, jS, jT, jU, af, jV, jW, jX int32
	var cG, jY, jZ, j0, dV, j1, j2, j3, dW, j4, j5, j6, aY, f0, f1, f2 int32
	var cH, j7, j8, cI, j9, ka, kb, cJ, kc, f3, cK, cL, kd, f4, f5, f6 int32
	var f7, f8, ke, f9, dX, dY, dZ, d0, d1, kf, ga, gb, gc, gd, d2, kg int32
	var kh, ge, gf, d3, d4, d5, gg, cM, bI, ki, gh, kj, gi, kk, kl, gj int32
	var d6, gk, gl, d7, gm, gn, gp, gq, d8, d9, gr, gs, gt, gu, ea, eb int32
	var ec, ed, km, kn, gv, cN, bJ, ee, cO, aZ, bK, ko, a0, kp, gw, ef int32
	var eg, gx, kq, kr, gy, eh, gz, ei, ks, gA, ej, kt, ku, bL, bM, bN int32
	var kv, gB, kw, kx, ky, cP, kz, gC, gD, kA, gE, gF, gG, cQ, ek, cR int32
	var kB, kC, kD, cS, kE, gH, gI, gJ, gK, kF, gL, cT, cU, cV, cW, kG int32
	var bO, bP, R, el, kH, gM, gN, gO, cX, bQ, ar, aJ, kI, kJ, gP, gQ int32
	var kK, kL, kM, bR, as, gR, em, gS, kN, kO, gT, kP, gU, kQ, kR, gV int32
	var a1, kS, gW, en, gX, gY, gZ, g0, g1, eo, ep, g2, eq, er, kT, kU int32
	var bS, cY, es, bT, bU, bV, bW, bX, kV, g3, g4, cZ, bY, g5, g6, bZ int32
	var c0, b0, kW, kX, a2, kY, kZ, k0, g7, g8, et, eu, ev, ew, k1, c1 int32
	var c2, b1, c3, a3, b2, c4, c5, c6, c7, c8, k2, g9, ha, at, ag, au int32
	var av, T, U, ex, o, b3, aw, ah, k3, c9, k4, hb, da, k5, hc, db int32
	var dc, k6, k7, hd, k8, k9, a4, b4, la, he, lb, lc, ld, dd, le, hf int32
	var de, lf, lg, lh, b5, li, lj, hg, df, ey, dg, lk, hh, hi, ll, hj int32
	var ez, eA, eB, lm, eC, b6, b7, b8, ln, ai, aa, eD, hk, hl, hm, eE int32
	var hn, b9, ho, dh, hp, eF, hq, hr, eG, di, hs, ht, hu, hv, hw, hx int32
	var lo, hy, aj, lp, dj, dk, lq, lr, hz, dl, ls, lt, lu, hA, lv, lw int32
	var dm, lx, ak, ly, lz, lA, hB, hC, hD, eH, hE, lB, hF, eI, lC, lD int32
	var lE, dn, hG, eJ, hH, hI, hJ, lF, lG, eK, eL, eM, hK, hL, lH, ca int32
	var eN, cb, cc, cd, ce, lI, lJ, hM, hN, eO, lK, lL, eP, hO, hP, ab int32
	var aK, al, a5, ac, am, a6, a7, ax, a8, a9, an, ay, ba, az, aA, aB int32
	var aC, lM, hQ, hR, hS, hT, bb, cf, aL, hU, eQ, hV, cg, eR, lN, hW int32
	var do, ch, lO, hX, hY, ci, hZ, h0, h1, h2, cj, aM, bc, lP, lQ, aN int32
	var lR, h3, lS, lT, lU, lV, lW, lX, h4, h5, eS, h6, h7, h8, lY, h9 int32
	var ia, eT, eU, eV, eW, lZ, dp, ib, ic, id, aO, bd, be, bf, bg, bh int32
	var bi, bj, bk, bl, bm, aP, bn, bo, bp, aQ, bq, br, l9, ma, mb, mc int32
	var md, eX, eY, eZ, e0, e1, e2, e3, e4, dq, e5, e6, dr, e7, e8, e9 int32
	var fa, fb, fc, me, mf, mg, s, t, u, v, w, x, y, z, A, B int32
	var C, D, E, F, G, H, I, J, mh, mi, mj, mk, ml, mm, K, mn int32
	var mo, mp int32
	var ie, mq, mr, ig, ih, ck, ii, fd, p, ao, fe, P, ff, aR, aS, fg int64
	var ds, dt, aT, aU, du, dv, dw, dx, ij, ik, fh, fi, bs, cl, cm, il int64
	var dy, im, fj, cn, co, dz, dA, bt, bu, dB, in, aD, bv, fk, fl, fm int64
	var fn, cp, cq, cr, cs, aE, aF, bw, bx, fo, fp, L, N int64
	_, _, _, _ = jw, j2, j5, kO
	ad = 0
	ie = 0
	io = m.G1
	if io == 2 {
		goto w
	}
	ae = l0
	i = l1
	h = l2
	by = l3
	g = l4
	d = l5
	S = l6
	bz = l7
	j = l8
	fq = ad
	ct = ad
	dC = ad
	ig = ie
	fr = ad
	ap = ad
	fs = ad
	ih = ie
	aG = ad
	n = ad
x:
	iK = m.G1
	if iK == 2 {
		goto y
	}
	k = ad
z:
	iR = m.G1
	if iR == 0 {
		goto A
	}
	dF = bz
	aH = fq
	aV = dC
	fd = ig
	bB = fr
	f = fs
	p = ih
B:
	iW = m.G1
	if iW == 0 {
		goto C
	}
	bC = dF
	ao = fd
D:
	iY = m.G1
	if bC != 0 {
		goto E
	}
	fx = 1
F:
	if fx != 0 {
		goto G
	}
	cv = bC
H:
	i3 = m.G1
	if base.B2i32(i3 == 0)|base.B2i32(k == 1) != 0 {
		goto I
	}
	cw = aV
J:
	i6 = m.G1
	if cw != 0 {
		goto K
	}
	fB = 1
L:
	if fB == 0 {
		e = ae
		fE = cv
		c = cw
		P = ao
		goto M
	}
	dG = cv
	dH = cw
N:
	i7 = m.G1
	if i7 == 0 {
		goto O
	}
	fD = ae
P:
	dI = fD
	dJ = dG
	dK = dH
	fe = ao
k:
	i8 = m.G1
	if i8 == 0 {
		goto Q
	}
	e = dI
	fE = dJ
	c = dK
	P = fe
M:
	i9 = m.G1
	if i9 == 0 {
		goto R
	}
	cx = by
	V = fE
	W = ct
	q = bB
S:
	jb = m.G1
	if cx != 0 {
		goto T
	}
	fI = 1
U:
	if fI != 0 {
		goto V
	}
W:
	je = m.G1
	if je == 0 {
		goto X
	}
	cy = cx
Y:
	jg = m.G1
	if jg == 0 {
		goto Z
	}
	cz = cy
aa:
	jh = m.G1
	if jh == 0 {
		goto ab
	}
	bD = cz
	cB = aH
	O = ap
	Q = aG
ac:
	jj = m.G1
	if g != 0 {
		goto ad
	}
	fK = 1
ae:
	if jj|fK != 0 {
		goto af
	}
	ga = bD
	gb = S
	gc = V
	gd = cB
	d2 = W
	bs = P
	cl = p
ag:
	kg = m.G1
	if kg == 0 {
		goto ah
	}
	cN = ga
	bJ = gb
	ee = gc
	cO = gd
	aZ = d2
	bK = n
ai:
	ko = m.G1
	if ko == 0 {
		goto aj
	}
	bL = cN
	bM = ee
	bN = cO
ak:
	kv = m.G1
	if bL != 0 {
		goto al
	}
	gB = 1
am:
	if gB != 0 {
		goto an
	}
	gD = bL
ao:
	kA = m.G1
	if kA == 0 {
		goto ap
	}
	cQ = gD
	ek = bM
	cR = aZ
	cm = bs
aq:
	kB = m.G1
	if base.B2i32(kB == 0)|base.B2i32(k == 10) != 0 {
		goto ar
	}
	cS = ek
as:
	kE = m.G1
	if cS != 0 {
		goto at
	}
	gH = 1
au:
	if gH == 0 {
		bO = cQ
		bP = cS
		R = bN
		el = cR
		im = cm
		goto av
	}
	gI = cQ
	gJ = cS
	gK = cR
	il = cm
aw:
	kF = m.G1
	if kF != 0 {
		goto ax
	}
	gL = 7
ay:
	cT = gI
	cU = gL
	cV = bN
	cW = gK
	dy = il
l:
	kG = m.G1
	if kG == 0 {
		goto az
	}
	bO = cT
	bP = cU
	R = cV
	el = cW
	im = dy
av:
	kH = m.G1
	if kH == 0 {
		goto aA
	}
	gX = bJ
	gY = R
	gZ = el
	g0 = bK
aB:
	g1 = bO
	eo = gX
	ep = bP
	g2 = gY
	eq = gZ
	fj = im
	er = g0
aC:
	kT = m.G1
	if kT == 0 {
		goto aD
	}
	bS = g1
	cY = eo
	es = ep
	bT = g2
	bU = eq
	cn = fj
	bV = O
	co = cl
	bW = Q
	bX = er
aE:
	kV = m.G1
	if kV == 0 {
		goto aF
	}
	cZ = h
	bY = cY
	g5 = es
aG:
	g6 = i
	bZ = g5
	c0 = bT
	b0 = q
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kW = m.G1
	if kW == 0 {
		goto aI
	}
	a2 = g6
aJ:
	kY = m.G1
	if base.B2i32(kY == 0)|base.B2i32(k == 11) != 0 {
		goto aK
	}
aL:
	k0 = m.G1
	if k0 == 0 {
		goto aM
	}
	eu = bZ
	ev = c0
	ew = b0
aN:
	k1 = m.G1
	if k1 == 0 {
		aO = e
		bd = a2
		be = cZ
		bf = bS
		bg = g
		bh = d
		bi = bY
		bj = eu
		bk = j
		bl = ev
		bm = bU
		aP = c
		bw = cn
		bn = k
		bo = ew
		bp = bV
		aQ = f
		bx = co
		bq = bW
		br = bX
		goto g
	}
	c1 = a2
	c2 = cZ
	b1 = bS
	c3 = bY
	a3 = eu
	b2 = ev
	c4 = bU
	dz = cn
	c5 = ew
	c6 = bV
	dA = co
	c7 = bW
	c8 = bX
h:
	k2 = m.G1
	if k2 == 0 {
		goto aO
	}
	ha = c4
aP:
	at = c1
	ag = c2
	au = b1
	av = c3
	T = a3
	U = b2
	ex = ha
	bt = dz
	o = c5
	b3 = c6
	bu = dA
	aw = c7
	ah = c8
m:
	k3 = m.G1
	if k3 != 0 {
		goto aQ
	}
	c9 = base.B2i32(T == 0)
aR:
	k4 = m.G1
	if k4 == 0 {
		goto aS
	}
	da = c9
aT:
	k5 = m.G1
	if k5 == 0 {
		goto aU
	}
	db = da
	dc = b3
aV:
	k6 = m.G1
	if k6 == 0 {
		goto aW
	}
	a4 = db
	aD = bt
	b4 = dc
	bv = bu
aX:
	la = m.G1
	if b4 != 0 {
		goto aY
	}
	he = 1
aZ:
	if he != 0 {
		goto a0
	}
	de = b4
a1:
	lf = m.G1
	if base.B2i32(lf == 0)|base.B2i32(k == 13) != 0 {
		goto a2
	}
	b5 = a4
a3:
	li = m.G1
	if li != 0 {
		goto a4
	}
	if b5 == 0 {
		ez = b5
		fm = aD
		eA = de
		fn = bv
		eB = ah
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = b5
	*(*uint32)(unsafe.Add(a, uint32(c)+160)) = uint32(aD)
	lj = *(*int32)(unsafe.Add(a, uint32(c)+156))
	hg = lj
a5:
	df = b5
	fk = aD
	ey = de
	fl = bv
	dg = hg
a6:
	lk = m.G1
	if lk == 0 {
		goto a7
	}
	ez = df
	fm = fk
	eA = ey
	fn = fl
	eB = dg
n:
	lm = m.G1
	if lm == 0 {
		goto a8
	}
a9:
	eC = au
	b6 = ez
	cp = fm
	b7 = eA
	cq = fn
	b8 = eB
o:
	ln = m.G1
	if ln == 0 {
		goto ba
	}
	dj = eC
	dk = av
bb:
	lq = m.G1
	if lq == 0 {
		goto bc
	}
	dl = dj
bd:
	ls = m.G1
	if base.B2i32(ls == 0)|base.B2i32(k == 14) != 0 {
		goto be
	}
bf:
	lu = m.G1
	if lu == 0 {
		eN = dl
		cb = dk
		cc = b6
		cr = cp
		cd = b7
		cs = cq
		ce = b8
		goto p
	}
	hA = dl
bg:
	lv = m.G1
	if lv == 0 {
		goto bh
	}
bi:
	eN = hA
	cb = dk
	cc = b6
	cr = cp
	cd = b7
	cs = cq
	ce = b8
p:
	lI = m.G1
	if lI == 0 {
		goto bj
	}
	hO = eN
	hP = U
bk:
	ab = e
	aK = at
	al = ag
	a5 = hO
	ac = g
	am = d
	a6 = cb
	a7 = T
	ax = j
	a8 = hP
	a9 = cc
	an = c
	aE = cr
	ay = k
	ba = o
	az = cd
	aA = f
	aF = cs
	aB = aw
	aC = ce
c:
	lM = m.G1
	if lM == 0 {
		goto bl
	}
	hS = aK
	hT = a5
	bb = a9
	cf = aB
bm:
	aL = hS
	hU = hT
	eQ = a6
	hV = a7
	cg = a8
	eR = ba
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lN = m.G1
	if lN == 0 {
		goto bo
	}
	do = hU
	ch = hV
bp:
	lO = m.G1
	if lO == 0 {
		goto bq
	}
	ci = do
	hZ = eQ
	h0 = cg
	h1 = eR
br:
	h2 = hZ
	cj = ch
	aM = h0
	bc = h1
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lP = m.G1
	if lP == 0 {
		goto bt
	}
	aN = h2
bu:
	lR = m.G1
	if ac != 0 {
		goto bv
	}
	h3 = 1
bw:
	if h3 != 0 {
		goto bx
	}
by:
	lV = m.G1
	if base.B2i32(lV == 0)|base.B2i32(ay == 16) != 0 {
		goto bz
	}
q:
	lX = m.G1
	if lX == 0 {
		goto bA
	}
	h6 = cj
	h7 = aM
	h8 = bc
bB:
	lY = m.G1
	if lY != 0 {
		goto bC
	}
	h9 = ci
bD:
	ia = ci
	eT = aN
	eU = h6
	eV = h9
	eW = h8
bE:
	lZ = m.G1
	if lZ == 0 {
		goto bF
	}
	ic = aL
	id = ia
bG:
	aO = ab
	bd = ic
	be = al
	bf = id
	bg = ac
	bh = am
	bi = eT
	bj = eU
	bk = ax
	bl = eV
	bm = bb
	aP = an
	bw = aE
	bn = ay
	bo = eW
	bp = az
	aQ = aA
	bx = aF
	bq = cf
	br = aC
g:
	l9 = m.G1
	if l9 == 0 {
		goto bH
	}
bI:
	mb = m.G1
	if base.B2i32(mb == 0)|base.B2i32(bn == 17) != 0 {
		goto bJ
	}
bK:
	md = m.G1
	if md == 0 {
		goto bL
	}
	eX = aO
	eY = bd
	eZ = be
	e0 = bf
	e1 = bg
	e2 = bh
	e3 = bi
	e4 = bj
	dq = bk
	e5 = bl
	e6 = bm
	dr = aP
	fo = bw
	e7 = bn
	e8 = bo
	e9 = bp
	fa = aQ
	fp = bx
	fb = bq
	fc = br
r:
	me = m.G1
	if base.B2i32(me == 0)|base.B2i32(e7 == 18) != 0 {
		goto bM
	}
bN:
	mg = m.G1
	if mg == 0 {
		goto bO
	}
bP:
	m.StepsLeft = b
	return
w:
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir - 84
	is = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(is)))
	it = *(*int32)(unsafe.Add(a, uint32(r)))
	iu = *(*int32)(unsafe.Add(a, uint32(r)+8))
	iv = *(*int32)(unsafe.Add(a, uint32(r)+12))
	iw = *(*int32)(unsafe.Add(a, uint32(r)+16))
	ix = *(*int32)(unsafe.Add(a, uint32(r)+20))
	iy = *(*int32)(unsafe.Add(a, uint32(r)+24))
	iz = *(*int32)(unsafe.Add(a, uint32(r)+28))
	iA = *(*int32)(unsafe.Add(a, uint32(r)+32))
	iB = *(*int32)(unsafe.Add(a, uint32(r)+36))
	iC = *(*int32)(unsafe.Add(a, uint32(r)+40))
	iD = *(*int32)(unsafe.Add(a, uint32(r)+44))
	mq = *(*int64)(unsafe.Add(a, uint32(r)+48))
	iE = *(*int32)(unsafe.Add(a, uint32(r)+56))
	iF = *(*int32)(unsafe.Add(a, uint32(r)+60))
	iG = *(*int32)(unsafe.Add(a, uint32(r)+64))
	mr = *(*int64)(unsafe.Add(a, uint32(r)+68))
	iH = *(*int32)(unsafe.Add(a, uint32(r)+76))
	iI = *(*int32)(unsafe.Add(a, uint32(r)+80))
	iJ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ae = it
	i = iJ
	h = iu
	by = iv
	g = iw
	d = ix
	S = iy
	bz = iz
	j = iA
	fq = iB
	ct = iC
	dC = iD
	ig = mq
	fr = iE
	ap = iF
	fs = iG
	ih = mr
	aG = iH
	n = iI
	goto x
a:
	mh = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	*(*int32)(unsafe.Add(a, uint32(mi))) = J
	mj = m.G2
	mk = m.G2
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	*(*int32)(unsafe.Add(a, uint32(mj))) = ml + 4
	mm = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(K))) = s
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(K)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(K)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(K)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(K)+40)) = C
	*(*int32)(unsafe.Add(a, uint32(K)+44)) = D
	*(*int64)(unsafe.Add(a, uint32(K)+48)) = L
	*(*int32)(unsafe.Add(a, uint32(K)+56)) = E
	*(*int32)(unsafe.Add(a, uint32(K)+60)) = F
	*(*int32)(unsafe.Add(a, uint32(K)+64)) = G
	*(*int64)(unsafe.Add(a, uint32(K)+68)) = N
	*(*int32)(unsafe.Add(a, uint32(K)+76)) = H
	*(*int32)(unsafe.Add(a, uint32(K)+80)) = I
	mn = m.G2
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(mn))) = mp + 84
	m.StepsLeft = b
	return
y:
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN - 4
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	k = iQ
	goto z
A:
	ft = *(*int32)(unsafe.Add(a, uint32(ae)+44))
	if ft != 0 {
		dE = dC
		bA = 0
		goto s
	}
	if S < 0 {
		goto bQ
	}
	dD = *(*int32)(unsafe.Add(a, uint32(S*12+i)+36))
	iU = base.B2i32(dD < bz)
	if dD < bz {
		goto bR
	}
	fw = bz
bS:
	dE = iU
	bA = fw
s:
	ck = 2
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ii = ck << 1
	iV = base.B2i32(ck < base.I64_extend_i32_s(bA))
	if ck < base.I64_extend_i32_s(bA) {
		ck = ii
		goto bT
	}
	dF = iV
	aH = bA
	aV = dE
	fd = ii
	bB = ft
	f = ae + 44
	p = ck
	goto B
bQ:
	iS = *(*int32)(unsafe.Add(a, uint32(i)+24))
	iT = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	fu = 0
	fv = base.B2i32(iT != fu)
	dE = fv
	bA = iS + fv&base.B2i32(h&64 == fu)
	goto s
bR:
	fw = dD
	goto bS
C:
	if bB != 0 {
		dI = ae
		dJ = dF
		dK = aV
		fe = fd
		goto k
	}
	iX = *(*int32)(unsafe.Add(a, _consts[62]))
	bC = iX
	ao = p*104 + p<<2 + 80
	goto D
E:
	fx = iY
	goto F
G:
	iZ = m.G1
	fy = 0
	if base.B2i32(iZ == fy)|base.B2i32(k == fy) != 0 {
		goto bU
	}
	cu = bC
bV:
	i2 = m.G1
	if cu != 0 {
		goto bW
	}
	fz = 1
bX:
	if fz == 0 {
		dG = cu
		dH = aV
		goto N
	}
	cv = cu
	goto H
bU:
	m.StepsLeft = b - 1
	i0 = Fn2280(m)
	a = m.M
	b = m.StepsLeft
	i1 = m.G1
	if i1 == 1 {
		s = ae
		t = i
		u = h
		v = by
		w = g
		x = d
		y = S
		z = bC
		A = j
		B = aH
		C = ct
		D = aV
		L = ao
		E = bB
		F = ap
		G = f
		N = p
		H = aG
		I = n
		J = 0
		goto a
	}
	cu = i0
	goto bV
bW:
	fz = i2
	goto bX
I:
	m.StepsLeft = b - 1
	i4 = Fn2286(m, ao)
	a = m.M
	b = m.StepsLeft
	fA = 1
	i5 = m.G1
	if i5 == fA {
		s = ae
		t = i
		u = h
		v = by
		w = g
		x = d
		y = S
		z = cv
		A = j
		B = aH
		C = ct
		D = aV
		L = ao
		E = bB
		F = ap
		G = f
		N = p
		H = aG
		I = n
		J = fA
		goto a
	}
	cw = i4
	goto J
K:
	fB = i6
	goto L
O:
	fC = base.B2i32(ao <= 0)
	if ao <= 0 {
		dI = fC
		dJ = dG
		dK = dH
		fe = ao
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 7
	fD = fC
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	m.StepsLeft = b
	return
R:
	fF = base.I32_wrap_i64(P)
	if fF != 0 {
		goto bY
	}
bZ:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 1585
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	dL = base.I32_wrap_i64(p)
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = dL
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	dM = 1
	fG = int32(uint32(h)>>(uint(dM)%32)) & dM
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = fG
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = by
	fH = c + 80
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = fH + dL*104
	ja = int32(uint32(h)>>4) & dM
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(ja)
	cx = h & 32
	V = dL
	W = fG
	q = fH
	goto S
bY:
	base.MemoryFill(m, c, int32(0), fF)
	goto bZ
T:
	fI = jb
	goto U
V:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(k == 2) != 0 {
		goto b0
	}
b1:
	goto W
b0:
	m.StepsLeft = b - 1
	Fn3837(m, f, c)
	a = m.M
	b = m.StepsLeft
	jd = m.G1
	if jd == 1 {
		s = e
		t = i
		u = h
		v = cx
		w = g
		x = d
		y = S
		z = V
		A = j
		B = aH
		C = W
		D = c
		L = P
		E = q
		F = ap
		G = f
		N = p
		H = aG
		I = n
		J = 2
		goto a
	}
	goto b1
X:
	jf = *(*int32)(unsafe.Add(a, uint32(f)))
	cy = jf
	goto Y
Z:
	if cy != 0 {
		eX = e
		eY = i
		eZ = h
		e0 = cy
		e1 = g
		e2 = d
		e3 = S
		e4 = V
		dq = j
		e5 = aH
		e6 = W
		dr = c
		fo = P
		e7 = k
		e8 = q
		e9 = ap
		fa = f
		fp = p
		fb = aG
		fc = n
		goto r
	}
	cz = base.B2i32(0 <= S)
	goto aa
ab:
	if cz != 0 {
		bS = cz
		cY = S
		es = V
		bT = aH
		bU = W
		cn = P
		bV = ap
		co = p
		bW = aG
		bX = n
		goto aE
	}
	dN = *(*int32)(unsafe.Add(a, uint32(i)+28))
	dO = 0
	fJ = h & 64
	if fJ != 0 {
		ab = e
		aK = i
		al = h
		a5 = fJ
		ac = g
		am = d
		a6 = S
		a7 = V
		ax = j
		a8 = dO
		a9 = W
		an = c
		aE = P
		ay = k
		ba = q
		az = ap
		aA = f
		aF = p
		aB = dN
		aC = n
		goto c
	}
	cA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ji = base.B2i32(cA == 0)
	if cA == 0 {
		ab = e
		aK = i
		al = h
		a5 = ji
		ac = g
		am = d
		a6 = S
		a7 = V
		ax = j
		a8 = dO
		a9 = W
		an = c
		aE = P
		ay = k
		ba = q
		az = cA
		aA = f
		aF = p
		aB = dN
		aC = n
		goto c
	}
	bD = h & 8
	cB = dO
	O = cA
	Q = dN
	goto ac
ad:
	fK = bD
	goto ae
af:
	jk = m.G1
	if base.B2i32(jk == 0)|base.B2i32(k == 3) != 0 {
		goto b2
	}
	dP = bD
b3:
	jn = m.G1
	if jn == 0 {
		goto b4
	}
	dQ = dP
	l = S
b5:
	jp = m.G1
	if jp == 0 {
		goto b6
	}
	X = dQ
	Y = l
	bH = V
	Z = cB
	aW = W
b7:
	jC = m.G1
	if bH != 0 {
		goto b8
	}
	fX = 1
b9:
	if fX != 0 {
		goto ca
	}
	fZ = bH
cb:
	jH = m.G1
	if jH == 0 {
		goto cc
	}
	cD = fZ
cd:
	jJ = m.G1
	if jJ == 0 {
		goto ce
	}
	cE = cD
cf:
	jL = m.G1
	if base.B2i32(jL == 0)|base.B2i32(k == 5) != 0 {
		goto cg
	}
	aX = cE
ch:
	jO = m.G1
	if jO == 0 {
		goto ci
	}
	cF = aW
	aT = P
	aU = p
cj:
	jS = m.G1
	if base.B2i32(jS == 0)|base.B2i32(k == 6) != 0 {
		goto ck
	}
	af = aX
cl:
	jV = m.G1
	if jV == 0 {
		goto cm
	}
	cG = cF
cn:
	jY = m.G1
	if base.B2i32(jY == 0)|base.B2i32(k == 7) != 0 {
		goto co
	}
	dV = cG
cp:
	j1 = m.G1
	if j1 == 0 {
		goto cq
	}
	f2 = af
	cH = dV
	du = aT
	dv = aU
cr:
	j7 = m.G1
	if j7 == 0 {
		goto cs
	}
	cI = f2
ct:
	j9 = m.G1
	if base.B2i32(j9 == 0)|base.B2i32(k == 8) != 0 {
		goto cu
	}
	cJ = cI
cv:
	kc = m.G1
	if cJ != 0 {
		goto cw
	}
	f3 = 1
cx:
	if f3 == 0 {
		c1 = i
		c2 = h
		b1 = X
		c3 = Y
		a3 = cJ
		b2 = Z
		c4 = cH
		dz = du
		c5 = q
		c6 = O
		dA = dv
		c7 = Q
		c8 = n
		goto h
	}
	cK = cJ
	cL = cH
	dw = du
	dx = dv
i:
	kd = m.G1
	if kd == 0 {
		goto cy
	}
cz:
	f4 = X
	f5 = Y
	f6 = cK
	f7 = Z
	f8 = cL
	ij = dw
	ik = dx
cA:
	ke = m.G1
	if ke != 0 {
		goto cB
	}
	f9 = 0
cC:
	dX = f4
	dY = f5
	dZ = f7
	d0 = f8
	fh = ij
	fi = ik
	d1 = f9
cD:
	kf = m.G1
	if kf == 0 {
		goto cE
	}
	ga = dX
	gb = dY
	gc = d1
	gd = dZ
	d2 = d0
	bs = fh
	cl = fi
	goto ag
b2:
	m.StepsLeft = b - 1
	jl = Fn3848(m, O, g, d)
	a = m.M
	b = m.StepsLeft
	jm = m.G1
	if jm == 1 {
		s = e
		t = i
		u = h
		v = bD
		w = g
		x = d
		y = S
		z = V
		A = j
		B = cB
		C = W
		D = c
		L = P
		E = q
		F = O
		G = f
		N = p
		H = Q
		I = n
		J = 3
		goto a
	}
	dP = jl
	goto b3
b4:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = dP
	fL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	jo = *(*int32)(unsafe.Add(a, uint32(fL)+16))
	dQ = fL
	l = jo
	goto b5
b6:
	if l == 0 {
		goto cF
	}
	dS = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bE = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if bE == 0 {
		goto cG
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l)+16))
	jq = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if jq == 1 {
		goto cH
	}
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(l)+24)))
	bF = aI + (bE ^ -1)
	aq = ju + bF<<1
	if aq <= 127 {
		goto cI
	}
	if 16384 <= uint32(aq) {
		goto cJ
	}
	if bF != 0 {
		goto cK
	}
cL:
	jx = *(*int32)(unsafe.Add(a, uint32(l)+12))
	fR = l + jx
	jy = aq & 127
	*(*uint8)(unsafe.Add(a, uint32(fR)+1)) = uint8(jy)
	jz = int32(uint32(aq)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(fR))) = uint8(jz)
	fS = 2
cM:
	bG = aI + fS - 1
d:
	fT = 0
	*(*uint16)(unsafe.Add(a, uint32(l)+24)) = uint16(fT)
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = fT
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = bG
cG:
	fU = 40
	fV = l + fU
	jA = *(*int32)(unsafe.Add(a, uint32(l)+16))
	fW = jA - dS - fU
	dU = *(*int32)(unsafe.Add(a, uint32(f)))
	if dU != 0 {
		dX = fV
		dY = fW
		dZ = dS
		d0 = dU
		fh = P
		fi = p
		d1 = 0
		goto cD
	}
	jB = *(*int32)(unsafe.Add(a, _consts[62]))
	X = fV
	Y = fW
	bH = jB
	Z = dS
	aW = dU
	goto b7
cF:
	dR = 0
	f4 = dR
	f5 = dR
	f6 = V
	f7 = dR
	f8 = W
	ij = P
	ik = p
	goto cA
cH:
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(l)+24)))
	if jr == 0 {
		bG = aI
		goto d
	}
	fM = 0
	*(*uint8)(unsafe.Add(a, uint32(aI+l))) = uint8(fM)
	fN = aI + 1
	js = int32(*(*uint8)(unsafe.Add(a, uint32(l)+25)))
	if js != fM {
		jt = 0
		*(*uint8)(unsafe.Add(a, uint32(fN+l))) = uint8(jt)
		bG = aI + 2
		goto d
	}
	bG = fN
	goto d
cI:
	*(*uint8)(unsafe.Add(a, uint32(bE+l))) = uint8(aq)
	bG = aI
	goto d
cJ:
	if uint32(aq) < 268435456 {
		goto cN
	}
	fO = 5
cO:
	if uint32(aq) < 2097152 {
		goto cP
	}
	dT = fO
cQ:
	if bF != 0 {
		goto cR
	}
cS:
	jv = *(*int32)(unsafe.Add(a, uint32(l)+12))
	m.StepsLeft = b - 1
	jw = Fn3780(m, l+jv, base.I64_extend_i32_u(aq))
	a = m.M
	b = m.StepsLeft
	fS = dT
	goto cM
cN:
	fO = 4
	goto cO
cP:
	dT = 3
	goto cQ
cR:
	fP = bE + l
	base.MemoryCopy(m, fP+dT, fP+1, bF)
	goto cS
cK:
	fQ = bE + l
	base.MemoryCopy(m, fQ+2, fQ+1, bF)
	goto cL
b8:
	fX = jC
	goto b9
ca:
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(k == 4) != 0 {
		goto cT
	}
	cC = bH
cU:
	jG = m.G1
	if cC != 0 {
		goto cV
	}
	fY = 1
cW:
	if fY == 0 {
		cK = cC
		cL = aW
		dw = P
		dx = p
		goto i
	}
	fZ = cC
	goto cb
cT:
	m.StepsLeft = b - 1
	jE = Fn2280(m)
	a = m.M
	b = m.StepsLeft
	jF = m.G1
	if jF == 1 {
		s = e
		t = i
		u = h
		v = X
		w = g
		x = d
		y = Y
		z = bH
		A = j
		B = Z
		C = aW
		D = c
		L = P
		E = q
		F = O
		G = f
		N = p
		H = Q
		I = n
		J = 4
		goto a
	}
	cC = jE
	goto cU
cV:
	fY = jG
	goto cW
cc:
	jI = *(*int32)(unsafe.Add(a, _consts[51]))
	cD = base.B2i32(jI == 0)
	goto cd
ce:
	if cD != 0 {
		f2 = cD
		cH = aW
		du = P
		dv = p
		goto cr
	}
	jK = *(*int32)(unsafe.Add(a, _consts[63]))
	cE = jK
	goto cf
cg:
	m.StepsLeft = b - 1
	jM = m.T0[cE].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	b = m.StepsLeft
	jN = m.G1
	if jN == 1 {
		s = e
		t = i
		u = h
		v = X
		w = g
		x = d
		y = Y
		z = cE
		A = j
		B = Z
		C = aW
		D = c
		L = P
		E = q
		F = O
		G = f
		N = p
		H = Q
		I = n
		J = 5
		goto a
	}
	aX = jM
	goto ch
ci:
	jP = *(*int32)(unsafe.Add(a, _consts[64]))
	if uint32(jP) <= 11 {
		goto cX
	}
cY:
	ff = *(*int64)(unsafe.Add(a, _consts[65]))
	if ff <= 0 {
		ds = ff
		dt = p
		goto j
	}
	aR = base.I64_extend_i32_s(aX)
	aS = int64(*(*uint32)(unsafe.Add(a, _consts[53])))
	if ff-aR <= aS {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, _consts[66])) = 0
	ds = aS
	dt = aR
j:
	jR = *(*int32)(unsafe.Add(a, _consts[67]))
	cF = jR
	aT = ds
	aU = dt
	goto cj
cX:
	*(*int32)(unsafe.Add(a, _consts[64])) = 12
	goto cY
cZ:
	*(*int32)(unsafe.Add(a, _consts[66])) = 1
	fg = *(*int64)(unsafe.Add(a, _consts[68]))
	if fg == 0 {
		ds = aS
		dt = aR
		goto j
	}
	jQ = base.B2i32(aS < fg-aR)
	if aS < fg-aR {
		ds = aS
		dt = aR
		goto j
	}
	cK = aX
	cL = jQ
	dw = aS
	dx = aR
	goto i
ck:
	m.StepsLeft = b - 1
	jT = m.T0[cF].(func(*base.Module, int32) int32)(m, aX)
	a = m.M
	b = m.StepsLeft
	jU = m.G1
	if jU == 1 {
		s = e
		t = i
		u = h
		v = X
		w = g
		x = d
		y = Y
		z = aX
		A = j
		B = Z
		C = cF
		D = c
		L = aT
		E = q
		F = O
		G = f
		N = aU
		H = Q
		I = n
		J = 6
		goto a
	}
	af = jT
	goto cl
cm:
	jW = base.B2i32(af == 0)
	if af == 0 {
		cK = af
		cL = jW
		dw = aT
		dx = aU
		goto i
	}
	jX = *(*int32)(unsafe.Add(a, _consts[52]))
	cG = jX
	goto cn
co:
	m.StepsLeft = b - 1
	jZ = m.T0[cG].(func(*base.Module, int32) int32)(m, af)
	a = m.M
	b = m.StepsLeft
	j0 = m.G1
	if j0 == 1 {
		s = e
		t = i
		u = h
		v = X
		w = g
		x = d
		y = Y
		z = af
		A = j
		B = Z
		C = cG
		D = c
		L = aT
		E = q
		F = O
		G = f
		N = aU
		H = Q
		I = n
		J = 7
		goto a
	}
	dV = jZ
	goto cp
cq:
	j2 = 28484728
	j3 = *(*int32)(unsafe.Add(a, _consts[53]))
	dW = j3 + dV
	*(*int32)(unsafe.Add(a, _consts[53])) = dW
	j4 = *(*int32)(unsafe.Add(a, _consts[69]))
	if uint32(j4) < uint32(dW) {
		goto c0
	}
c1:
	j5 = 28484764
	j6 = *(*int32)(unsafe.Add(a, _consts[54]))
	aY = j6 + 1
	*(*int32)(unsafe.Add(a, _consts[54])) = aY
	f0 = *(*int32)(unsafe.Add(a, _consts[70]))
	f1 = base.B2i32(uint32(aY) <= uint32(f0))
	if uint32(aY) <= uint32(f0) {
		c1 = i
		c2 = h
		b1 = X
		c3 = Y
		a3 = af
		b2 = Z
		c4 = aY
		dz = aT
		c5 = q
		c6 = f1
		dA = aU
		c7 = Q
		c8 = n
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[70])) = aY
	c1 = i
	c2 = h
	b1 = X
	c3 = Y
	a3 = af
	b2 = Z
	c4 = aY
	dz = aT
	c5 = q
	c6 = f1
	dA = aU
	c7 = Q
	c8 = n
	goto h
c0:
	*(*int32)(unsafe.Add(a, _consts[69])) = dW
	goto c1
cs:
	j8 = *(*int32)(unsafe.Add(a, _consts[67]))
	cI = j8
	goto ct
cu:
	m.StepsLeft = b - 1
	ka = m.T0[cI].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	b = m.StepsLeft
	kb = m.G1
	if kb == 1 {
		s = e
		t = i
		u = h
		v = X
		w = g
		x = d
		y = Y
		z = cI
		A = j
		B = Z
		C = cH
		D = c
		L = du
		E = q
		F = O
		G = f
		N = dv
		H = Q
		I = n
		J = 8
		goto a
	}
	cJ = ka
	goto cv
cw:
	f3 = kc
	goto cx
cy:
	*(*int32)(unsafe.Add(a, uint32(f))) = 7
	goto cz
cB:
	f9 = f6
	goto cC
cE:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	at = i
	ag = h
	au = dX
	av = dY
	T = d1
	U = dZ
	ex = d0
	bt = fh
	o = q
	b3 = O
	bu = fi
	aw = Q
	ah = n
	goto m
ah:
	kh = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if d <= 0 {
		goto c2
	}
	ge = d & 3
	gf = 13
	if 4 <= uint32(d) {
		goto c3
	}
	gm = d
	gn = gf
	gp = n
c4:
	gq = ge
	d8 = gm + g - 1
	d9 = gn
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(d8))))
	gs = d9 ^ (gr ^ d9<<3)
	gt = 1
	gu = gq - gt
	if gu != 0 {
		gq = gu
		d8 = d8 - gt
		d9 = gs
		goto c5
	}
	ea = gs
	eb = gr
	ec = gp
t:
	ed = 0
	km = *(*int32)(unsafe.Add(a, uint32(O)+20))
	kn = base.I32_rem_u_s(ea, kh)
	gv = *(*int32)(unsafe.Add(a, uint32(km+kn<<2)))
	cN = base.B2i32(gv == ed)
	bJ = ed
	ee = ed
	cO = gv
	aZ = eb
	bK = ec
	goto ai
c2:
	ea = 13
	eb = d2
	ec = n
	goto t
c3:
	d3 = g - 4
	d4 = d
	d5 = gf
	gg = d & 2147483644
c6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cM = d4 + d3
	bI = 3
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(cM+bI))))
	gh = ki ^ d5<<(uint(bI)%32) ^ d5
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(cM+2))))
	gi = kj ^ gh<<(uint(bI)%32) ^ gh
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(cM))))
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(cM+1))))
	gj = kl ^ gi<<(uint(bI)%32) ^ gi
	d6 = kk ^ gj<<(uint(bI)%32) ^ gj
	gk = 4
	gl = d4 - gk
	d7 = gg - gk
	if d7 != 0 {
		d4 = gl
		d5 = d6
		gg = d7
		goto c6
	}
	if ge == 0 {
		ea = d6
		eb = d7
		ec = d3
		goto t
	}
	gm = gl
	gn = d6
	gp = d3
	goto c4
aj:
	if cN != 0 {
		cT = cN
		cU = ee
		cV = cO
		cW = aZ
		dy = bs
		goto l
	}
	a0 = cO
c7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kp = *(*int32)(unsafe.Add(a, uint32(a0)+20))
	gw = base.B2i32(d != kp)
	if gw == 0 {
		goto c8
	}
	gA = gw
c9:
	ej = *(*int32)(unsafe.Add(a, uint32(a0)))
	if ej != 0 {
		a0 = ej
		goto c7
	}
	cT = gA
	cU = 0
	cV = ej
	cW = aZ
	dy = bs
	goto l
da:
	kt = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	ku = *(*int32)(unsafe.Add(a, _consts[62]))
	bL = ku
	bM = kt
	bN = a0
	goto ak
c8:
	if d != 0 {
		goto db
	}
dc:
	ei = 0
dd:
	ks = base.B2i32(ei == 0)
	if ei == 0 {
		goto da
	}
	gA = ks
	goto c9
db:
	ef = a0 + 40
	eg = g
	gx = d
de:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(ef))))
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(eg))))
	gy = kq - kr
	if gy != 0 {
		ei = gy
		goto dd
	}
	eh = 1
	gz = gx - eh
	if gz != 0 {
		ef = ef + eh
		eg = eg + eh
		gx = gz
		goto de
	}
	goto dc
al:
	gB = kv
	goto am
an:
	kw = m.G1
	if base.B2i32(kw == 0)|base.B2i32(k == 9) != 0 {
		goto df
	}
	cP = bL
dg:
	kz = m.G1
	if cP != 0 {
		goto dh
	}
	gC = 1
di:
	if gC == 0 {
		gI = cP
		gJ = bM
		gK = aZ
		il = bs
		goto aw
	}
	gD = cP
	goto ao
df:
	m.StepsLeft = b - 1
	kx = Fn2280(m)
	a = m.M
	b = m.StepsLeft
	ky = m.G1
	if ky == 1 {
		s = e
		t = i
		u = h
		v = bL
		w = g
		x = d
		y = bJ
		z = bM
		A = j
		B = bN
		C = aZ
		D = c
		L = bs
		E = q
		F = O
		G = f
		N = cl
		H = Q
		I = bK
		J = 9
		goto a
	}
	cP = kx
	goto dg
dh:
	gC = kz
	goto di
ap:
	gE = d + 40
	gF = bM - gE
	gG = gF + 22
	cQ = gF
	ek = gG
	cR = gE
	cm = base.I64_extend_i32_s(gG)
	goto aq
ar:
	m.StepsLeft = b - 1
	kC = Fn2286(m, cm)
	a = m.M
	b = m.StepsLeft
	kD = m.G1
	if kD == 1 {
		s = e
		t = i
		u = h
		v = cQ
		w = g
		x = d
		y = bJ
		z = ek
		A = j
		B = bN
		C = cR
		D = c
		L = cm
		E = q
		F = O
		G = f
		N = cl
		H = Q
		I = bK
		J = 10
		goto a
	}
	cS = kC
	goto as
at:
	gH = kE
	goto au
ax:
	gL = gJ
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(f))) = cU
	g1 = cT
	eo = bJ
	ep = 0
	g2 = cV
	eq = cW
	fj = dy
	er = bK
	goto aC
aA:
	gM = bP + 12
	gN = 0
	gO = base.B2i32(bO == gN)
	if gO == gN {
		goto dj
	}
dk:
	cX = bP - d - 28
	bQ = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if bQ == 0 {
		goto dl
	}
	if cX != 0 {
		goto dm
	}
	ar = R
dn:
	aJ = *(*int32)(unsafe.Add(a, uint32(R)+16))
	kI = *(*int32)(unsafe.Add(a, uint32(O)))
	if kI == 1 {
		goto do
	}
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(R)+24)))
	bR = aJ + (bQ ^ -1)
	as = kM + bR<<1
	if as <= 127 {
		goto dp
	}
	if 16384 <= uint32(as) {
		goto dq
	}
	if bR != 0 {
		goto dr
	}
ds:
	kP = *(*int32)(unsafe.Add(a, uint32(R)+12))
	gU = ar + kP
	kQ = as & 127
	*(*uint8)(unsafe.Add(a, uint32(gU)+1)) = uint8(kQ)
	kR = int32(uint32(as)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(gU))) = uint8(kR)
	gV = 2
dt:
	a1 = aJ + gV - 1
e:
	kS = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if cX == 0 {
		goto du
	}
dv:
	en = a1 - kS
dw:
	*(*int32)(unsafe.Add(a, uint32(bP))) = gM
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	gX = bO + en
	gY = en
	gZ = cX
	g0 = gO
	goto aB
dj:
	base.MemoryCopy(m, gM, R+el, bO)
	goto dk
dl:
	en = 0
	goto dw
dm:
	ar = cX
	goto dn
do:
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(R)+24)))
	if kJ == 0 {
		a1 = aJ
		goto e
	}
	gP = 0
	*(*uint8)(unsafe.Add(a, uint32(aJ+ar))) = uint8(gP)
	gQ = aJ + 1
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(R)+25)))
	if kK != gP {
		kL = 0
		*(*uint8)(unsafe.Add(a, uint32(gQ+ar))) = uint8(kL)
		a1 = aJ + 2
		goto e
	}
	a1 = gQ
	goto e
dp:
	*(*uint8)(unsafe.Add(a, uint32(bQ+ar))) = uint8(as)
	a1 = aJ
	goto e
dq:
	if uint32(as) < 268435456 {
		goto dx
	}
	gR = 5
dy:
	if uint32(as) < 2097152 {
		goto dz
	}
	em = gR
dA:
	if bR != 0 {
		goto dB
	}
dC:
	kN = *(*int32)(unsafe.Add(a, uint32(R)+12))
	m.StepsLeft = b - 1
	kO = Fn3780(m, ar+kN, base.I64_extend_i32_u(as))
	a = m.M
	b = m.StepsLeft
	gV = em
	goto dt
dx:
	gR = 4
	goto dy
dz:
	em = 3
	goto dA
dB:
	gS = bQ + ar
	base.MemoryCopy(m, gS+em, gS+1, bR)
	goto dC
dr:
	gT = bQ + ar
	base.MemoryCopy(m, gT+2, gT+1, bR)
	goto ds
du:
	gW = 0
	*(*uint16)(unsafe.Add(a, uint32(R)+24)) = uint16(gW)
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = gW
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = a1
	goto dv
aD:
	kU = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = kU | 1
	at = i
	ag = h
	au = g
	av = eo
	T = ep
	U = d
	ex = eq
	bt = fj
	o = q
	b3 = O
	bu = cl
	aw = Q
	ah = er
	goto m
aF:
	if bT <= 0 {
		aO = e
		bd = i
		be = h
		bf = bS
		bg = g
		bh = d
		bi = cY
		bj = es
		bk = j
		bl = bT
		bm = bU
		aP = c
		bw = cn
		bn = k
		bo = q
		bp = bV
		aQ = f
		bx = co
		bq = bW
		br = bX
		goto g
	}
	g3 = 56
	g4 = cY * 12
	cZ = g4
	bY = g4 + i
	g5 = bT*g3 - g3
	goto aG
aI:
	kX = *(*int32)(unsafe.Add(a, uint32(bY)+40))
	a2 = bZ + kX
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn3857(m, e, a2, b0)
	a = m.M
	b = m.StepsLeft
	kZ = m.G1
	if kZ == 1 {
		s = e
		t = a2
		u = cZ
		v = bS
		w = g
		x = d
		y = bY
		z = bZ
		A = j
		B = c0
		C = bU
		D = c
		L = cn
		E = b0
		F = bV
		G = f
		N = co
		H = bW
		I = bX
		J = 11
		goto a
	}
	goto aL
aM:
	g7 = bZ - 56
	g8 = b0 + 104
	et = c0 - 1
	if et != 0 {
		g6 = a2
		bZ = g7
		c0 = et
		b0 = g8
		goto aH
	}
	eu = g7
	ev = et
	ew = g8
	goto aN
aO:
	g9 = b1 + b2
	*(*int32)(unsafe.Add(a, uint32(a3))) = g9
	*(*int64)(unsafe.Add(a, uint32(a3)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	ha = g9
	goto aP
aQ:
	c9 = ex
	goto aR
aS:
	if c9 != 0 {
		eN = au
		cb = av
		cc = c9
		cr = bt
		cd = b3
		cs = bu
		ce = ah
		goto p
	}
	hb = 0
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = hb
	da = base.B2i32(U == hb)
	goto aT
aU:
	if da != 0 {
		eC = au
		b6 = da
		cp = bt
		b7 = b3
		cq = bu
		b8 = ah
		goto o
	}
	hc = *(*int32)(unsafe.Add(a, uint32(c)+160))
	db = hc
	dc = base.B2i32(uint32(hc) < uint32(U))
	goto aV
aW:
	if dc == 0 {
		goto dD
	}
	if db != 0 {
		goto dE
	}
	hd = 64
dF:
	dB = base.I64_extend_i32_s(hd)
dG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	in = dB << 1
	if uint64(dB) < uint64(base.I64_extend_i32_u(U)) {
		dB = in
		goto dG
	}
	k8 = *(*int32)(unsafe.Add(a, _consts[62]))
	k9 = *(*int32)(unsafe.Add(a, uint32(c)+152))
	a4 = k9
	aD = dB
	b4 = k8
	bv = in
	goto aX
dD:
	k7 = *(*int32)(unsafe.Add(a, uint32(c)+152))
	df = k7
	fk = bt
	ey = dc
	fl = bu
	dg = 0
	goto a6
dE:
	hd = db
	goto dF
aY:
	he = la
	goto aZ
a0:
	lb = m.G1
	if base.B2i32(lb == 0)|base.B2i32(k == 12) != 0 {
		goto dH
	}
	dd = b4
dI:
	le = m.G1
	if dd != 0 {
		goto dJ
	}
	hf = 1
dK:
	if hf == 0 {
		ez = a4
		fm = aD
		eA = dd
		fn = bv
		eB = ah
		goto n
	}
	de = dd
	goto a1
dH:
	m.StepsLeft = b - 1
	lc = Fn2280(m)
	a = m.M
	b = m.StepsLeft
	ld = m.G1
	if ld == 1 {
		s = e
		t = at
		u = ag
		v = au
		w = g
		x = d
		y = av
		z = T
		A = j
		B = U
		C = a4
		D = c
		L = aD
		E = o
		F = b4
		G = f
		N = bv
		H = aw
		I = ah
		J = 12
		goto a
	}
	dd = lc
	goto dI
dJ:
	hf = le
	goto dK
a2:
	m.StepsLeft = b - 1
	lg = Fn2289(m, a4, aD)
	a = m.M
	b = m.StepsLeft
	lh = m.G1
	if lh == 1 {
		s = e
		t = at
		u = ag
		v = au
		w = g
		x = d
		y = av
		z = T
		A = j
		B = U
		C = a4
		D = c
		L = aD
		E = o
		F = de
		G = f
		N = bv
		H = aw
		I = ah
		J = 13
		goto a
	}
	b5 = lg
	goto a3
a4:
	hg = ah
	goto a5
a7:
	if U != 0 {
		goto dL
	}
	hi = df
dM:
	ll = *(*int32)(unsafe.Add(a, uint32(c)+156))
	hj = U + ll
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = hj
	eC = hj
	b6 = hi
	cp = fk
	b7 = ey
	cq = fl
	b8 = dg
	goto o
dL:
	hh = df + dg
	base.MemoryCopy(m, hh, au, U)
	hi = hh
	goto dM
a8:
	*(*int32)(unsafe.Add(a, uint32(f))) = 7
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = T
	ai = *(*int32)(unsafe.Add(a, uint32(T)))
	aa = c + 168
	eD = int32(*(*int8)(unsafe.Add(a, uint32(ai))))
	if 0 <= eD {
		goto dN
	}
	hk = 255
	hl = eD & hk
	hm = int32(*(*int8)(unsafe.Add(a, uint32(ai)+1)))
	eE = hm & hk
	if 0 <= hm {
		goto dO
	}
	hn = int32(*(*int8)(unsafe.Add(a, uint32(ai)+2)))
	b9 = (hn&127 | hl<<14) & 2080895
	if 0 <= hn {
		goto dP
	}
	ho = int32(*(*int8)(unsafe.Add(a, uint32(ai)+3)))
	dh = (eE<<14 | ho&127) & 2080895
	if 0 <= ho {
		goto dQ
	}
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+4)))
	eF = hp | b9<<14
	hq = base.I32_extend8_s(hp)
	if 0 <= hq {
		goto dR
	}
	hr = int32(*(*int8)(unsafe.Add(a, uint32(ai)+5)))
	eG = hr&255 | dh<<14
	di = dh | b9<<7
	if 0 <= hr {
		goto dS
	}
	hs = int32(*(*int8)(unsafe.Add(a, uint32(ai)+6)))
	ht = hs&255 | eF<<14
	if 0 <= hs {
		goto dT
	}
	hv = int32(*(*int8)(unsafe.Add(a, uint32(ai)+7)))
	hw = hv&255 | eG<<14
	hx = ht & 2080895
	if 0 <= hv {
		goto dU
	}
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+8)))
	hy = 15
	*(*int64)(unsafe.Add(a, uint32(aa))) = base.I64_extend_i32_u(hw<<8&532709120|(lo|hx<<(uint(hy)%32))) | base.I64_extend_i32_u(int32(uint32(hq)>>3)&hy|di<<4)<<32
	aj = 9
b:
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = base.I64_extend_i32_u(aj)
	lp = *(*int32)(unsafe.Add(a, uint32(T)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = lp
	dj = base.B2i32(ag&2 == 0)
	dk = aa
	goto bb
dN:
	*(*int64)(unsafe.Add(a, uint32(aa))) = base.I64_extend_i32_u(eD) & 255
	aj = 1
	goto b
dO:
	*(*int64)(unsafe.Add(a, uint32(aa))) = base.I64_extend_i32_u(hl<<7&16256 | eE)
	aj = 2
	goto b
dP:
	*(*int64)(unsafe.Add(a, uint32(aa))) = base.I64_extend_i32_u(b9 | eE<<7&16256)
	aj = 3
	goto b
dQ:
	*(*int64)(unsafe.Add(a, uint32(aa))) = base.I64_extend_i32_u(dh | b9<<7)
	aj = 4
	goto b
dR:
	*(*int64)(unsafe.Add(a, uint32(aa))) = base.I64_extend_i32_u(eF|dh<<7) | base.I64_extend_i32_u(int32(uint32(b9)>>18))<<32
	aj = 5
	goto b
dS:
	*(*int64)(unsafe.Add(a, uint32(aa))) = base.I64_extend_i32_u(eG|eF<<7&266354560) | base.I64_extend_i32_u(int32(uint32(di)>>18))<<32
	aj = 6
	goto b
dT:
	hu = 7
	*(*int64)(unsafe.Add(a, uint32(aa))) = base.I64_extend_i32_u(ht&-266354561|eG<<(uint(hu)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(di)>>11))<<32
	aj = hu
	goto b
dU:
	*(*int64)(unsafe.Add(a, uint32(aa))) = base.I64_extend_i32_u(hw&-266354561|hx<<7) | base.I64_extend_i32_u(int32(uint32(di)>>4))<<32
	aj = 8
	goto b
bc:
	if dj != 0 {
		hA = dj
		goto bg
	}
	lr = *(*int32)(unsafe.Add(a, uint32(c)+84))
	hz = lr | 2
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = hz
	dl = hz
	goto bd
be:
	m.StepsLeft = b - 1
	Fn3822(m, e, o)
	a = m.M
	b = m.StepsLeft
	lt = m.G1
	if lt == 1 {
		s = e
		t = at
		u = ag
		v = dl
		w = g
		x = d
		y = dk
		z = T
		A = j
		B = U
		C = b6
		D = c
		L = cp
		E = o
		F = b7
		G = f
		N = cq
		H = aw
		I = b8
		J = 14
		goto a
	}
	goto bf
bh:
	lw = m.G0
	dm = lw - 16
	m.G0 = dm
	lx = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if lx == 0 {
		goto dV
	}
dW:
	m.G0 = dm + 16
	goto bi
dV:
	ak = *(*int32)(unsafe.Add(a, uint32(o)+24))
	ly = *(*int32)(unsafe.Add(a, uint32(e)))
	lz = *(*int32)(unsafe.Add(a, uint32(ly)+68))
	if lz == 1 {
		goto dX
	}
	lD = *(*int32)(unsafe.Add(a, uint32(o)+12))
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	dn = lE + ak
	hG = int32(*(*int8)(unsafe.Add(a, uint32(dn))))
	eJ = hG & 255
	if 0 <= hG {
		goto dY
	}
	hH = int32(*(*int8)(unsafe.Add(a, uint32(dn)+1)))
	hI = hH & 255
	if 0 <= hH {
		goto dZ
	}
	hJ = int32(*(*int8)(unsafe.Add(a, uint32(dn)+2)))
	if 0 <= hJ {
		goto d0
	}
	m.StepsLeft = b - 1
	lF = Fn3813(m, dn, dm+8)
	a = m.M
	b = m.StepsLeft
	lG = *(*int32)(unsafe.Add(a, uint32(dm)+8))
	eK = lF
	eL = lG & 2147483647
u:
	eM = eL
	hK = eK + ak
d1:
	hL = 1
	*(*int32)(unsafe.Add(a, uint32(o)+96)) = int32(uint32(eM) >> (uint(hL) % 32))
	lH = eM & hL
	*(*uint8)(unsafe.Add(a, uint32(o)+100)) = uint8(lH)
	ca = hK
f:
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = base.I64_extend_i32_s(ca)
	goto dW
dX:
	lA = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+100)) = uint8(lA)
	*(*int32)(unsafe.Add(a, uint32(o)+96)) = 1
	hB = *(*int32)(unsafe.Add(a, uint32(o)+52))
	hC = *(*int32)(unsafe.Add(a, uint32(o)+12))
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+8))
	if hB < hD {
		goto d2
	}
	eH = hD
d3:
	if eH <= ak {
		goto d4
	}
	hE = *(*int32)(unsafe.Add(a, uint32(hC)))
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(hE+ak))))
	if lB != 0 {
		goto d5
	}
	hF = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+100)) = uint8(hF)
	eI = ak + hF
	if eH <= eI {
		goto v
	}
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(eI+hE))))
	if lC != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(o)+96)) = 1
	ca = ak + 2
	goto f
d2:
	eH = hB
	goto d3
d4:
	ca = ak
	goto f
d5:
	ca = ak
	goto f
v:
	*(*int32)(unsafe.Add(a, uint32(o)+96)) = 0
	ca = eI
	goto f
dY:
	eM = eJ
	hK = ak + 1
	goto d1
dZ:
	eK = 2
	eL = eJ<<7&16256 | hI
	goto u
d0:
	eK = 3
	eL = hI<<7&16256 | eJ<<14&2080768 | hJ
	goto u
bj:
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+84)))
	hM = 0
	hN = base.B2i32(lJ&2 == hM)
	if hN == hM {
		goto d6
	}
	eO = 1
	lK = *(*int32)(unsafe.Add(a, uint32(e)))
	lL = *(*int32)(unsafe.Add(a, uint32(lK)+68))
	eP = base.B2i32(lL != eO)
	if eP == 0 {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = 1588
	hO = eP
	hP = eO
	goto bk
d6:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = 1586
	ab = e
	aK = at
	al = ag
	a5 = hN
	ac = g
	am = d
	a6 = cb
	a7 = T
	ax = j
	a8 = 1
	a9 = cc
	an = c
	aE = cr
	ay = k
	ba = o
	az = cd
	aA = f
	aF = cs
	aB = aw
	aC = ce
	goto c
d7:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = 1587
	ab = e
	aK = at
	al = ag
	a5 = eP
	ac = g
	am = d
	a6 = cb
	a7 = T
	ax = j
	a8 = eO
	a9 = cc
	an = c
	aE = cr
	ay = k
	ba = o
	az = cd
	aA = f
	aF = cs
	aB = aw
	aC = ce
	goto c
bl:
	if aB <= 0 {
		aO = ab
		bd = aK
		be = al
		bf = a5
		bg = ac
		bh = am
		bi = a6
		bj = a7
		bk = ax
		bl = a8
		bm = a9
		aP = an
		bw = aE
		bn = ay
		bo = ba
		bp = az
		aQ = aA
		bx = aF
		bq = aB
		br = aC
		goto g
	}
	hQ = aK + 32
	hR = aB * 12
	hS = hQ
	hT = hR
	bb = hQ + hR
	cf = an + 80
	goto bm
bo:
	hW = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	do = base.B2i32(hW <= 0)
	ch = hW
	goto bp
bq:
	if do != 0 {
		ia = do
		eT = eQ
		eU = ch
		eV = cg
		eW = eR
		goto bE
	}
	hX = 56
	hY = ch * hX
	ci = ch + cg
	hZ = hY
	h0 = cf + cg*104
	h1 = hY - hX
	goto br
bt:
	lQ = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	aN = bc + lQ
	goto bu
bv:
	h3 = lR
	goto bw
bx:
	lS = m.G1
	if base.B2i32(lS == 0)|base.B2i32(ay == 15) != 0 {
		goto d8
	}
d9:
	lU = m.G1
	if lU == 0 {
		goto q
	}
	goto by
d8:
	m.StepsLeft = b - 1
	Fn3857(m, ab, aN, aM)
	a = m.M
	b = m.StepsLeft
	lT = m.G1
	if lT == 1 {
		s = ab
		t = aL
		u = al
		v = ci
		w = ac
		x = am
		y = aN
		z = cj
		A = ax
		B = aM
		C = bb
		D = an
		L = aE
		E = bc
		F = az
		G = aA
		N = aF
		H = cf
		I = aC
		J = 15
		goto a
	}
	goto d9
bz:
	m.StepsLeft = b - 1
	Fn3831(m, ab, ac, am, al, aN, aM)
	a = m.M
	b = m.StepsLeft
	lW = m.G1
	if lW == 1 {
		s = ab
		t = aL
		u = al
		v = ci
		w = ac
		x = am
		y = aN
		z = cj
		A = ax
		B = aM
		C = bb
		D = an
		L = aE
		E = bc
		F = az
		G = aA
		N = aF
		H = cf
		I = aC
		J = 16
		goto a
	}
	goto q
bA:
	h4 = aM + 104
	h5 = bc - 56
	eS = cj - 1
	if eS != 0 {
		h2 = aN
		cj = eS
		aM = h4
		bc = h5
		goto bs
	}
	h6 = eS
	h7 = h4
	h8 = h5
	goto bB
bC:
	h9 = h7
	goto bD
bF:
	dp = aL + 12
	ib = base.B2i32(uint32(dp) < uint32(bb))
	if uint32(dp) < uint32(bb) {
		aL = dp
		hU = ib
		eQ = eT
		hV = eU
		cg = eV
		eR = eW
		goto bn
	}
	ic = dp
	id = ib
	goto bG
bH:
	ma = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if ma != 0 {
		eX = aO
		eY = bd
		eZ = be
		e0 = bf
		e1 = bg
		e2 = bh
		e3 = bi
		e4 = bj
		dq = bk
		e5 = bl
		e6 = bm
		dr = aP
		fo = bw
		e7 = bn
		e8 = bo
		e9 = bp
		fa = aQ
		fp = bx
		fb = bq
		fc = br
		goto r
	}
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn3846(m, aO, aP)
	a = m.M
	b = m.StepsLeft
	mc = m.G1
	if mc == 1 {
		s = aO
		t = bd
		u = be
		v = bf
		w = bg
		x = bh
		y = bi
		z = bj
		A = bk
		B = bl
		C = bm
		D = aP
		L = bw
		E = bo
		F = bp
		G = aQ
		N = bx
		H = bq
		I = br
		J = 17
		goto a
	}
	goto bK
bL:
	m.StepsLeft = b
	return
bM:
	m.StepsLeft = b - 1
	Fn3785(m, dr)
	a = m.M
	b = m.StepsLeft
	mf = m.G1
	if mf == 1 {
		s = eX
		t = eY
		u = eZ
		v = e0
		w = e1
		x = e2
		y = e3
		z = e4
		A = dq
		B = e5
		C = e6
		D = dr
		L = fo
		E = e8
		F = e9
		G = fa
		N = fp
		H = fb
		I = fc
		J = 18
		goto a
	}
	goto bN
bO:
	*(*int32)(unsafe.Add(a, uint32(dq))) = 0
	goto bP
}
func Fn5617(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, h3, h4, h5, h6, h7, Z, h8, h9, ia, ib, ic, id, ie, ig, ih int32
	var ii, ij, ik, il, im, in, io, ip, iq, ir, is, it, iu, iv, iw, ix int32
	var bT, bg, ae, bh, bU, bi, bj, eM, bV, bW, bX, bY, eN, bZ, b0, eO int32
	var dl, dm, b1, b2, b3, b4, b5, b6, b7, iy, iz, iA, iB, iC, iD, iE int32
	var b8, iF, iG, eP, iH, b9, iI, ca, iJ, eQ, cb, iK, dn, aR, eR, eS int32
	var eT, eU, do, eV, eW, eX, dp, eY, eZ, iL, bk, e0, iM, bl, cc, bm int32
	var iN, e1, e2, iO, iP, iQ, iR, iS, e3, iT, iU, cd, e4, iV, dq, iW int32
	var iX, iY, iZ, i0, i1, i2, i3, e5, i4, i5, dr, i6, e6, i7, i8, ds int32
	var i9, ja, jb, jc, jd, je, e7, jf, jg, jh, e8, ji, dt, jj, jk, bn int32
	var jl, e9, jm, jn, fa, jo, du, jp, ce, jq, fb, fc, fd, fe, ff, fg int32
	var fh, fi, fj, i, e, bo, o, j, k, fk, fl, fm, cf, X, ao, dv int32
	var c, au, av, f, p, g, fn, h, q, r, l, U, s, jr, fo, js int32
	var dw, fp, fq, af, cg, n, fr, aE, jt, fs, ju, ch, jv, ft, jw, jx int32
	var jy, fu, dx, jz, ci, fv, fw, fx, fy, ai, jA, fz, cj, fA, fB, fC int32
	var fD, fE, dy, dz, V, ck, ap, aw, jB, fF, fG, fH, jC, fI, jD, bp int32
	var cl, bq, jE, fJ, jF, dA, jG, fK, fL, jH, dB, cm, dC, aS, ag, dD int32
	var aF, aG, jI, aT, br, fM, jJ, fN, fO, fP, dE, fQ, aU, jK, jL, bs int32
	var aH, jM, dF, fR, jN, jO, cn, jP, jQ, jR, jS, jT, aI, jU, jV, jW int32
	var jX, jY, jZ, j0, dG, aJ, dH, dI, fS, fT, fU, j1, j2, j3, j4, j5 int32
	var j6, j7, fV, j8, dJ, dK, j9, fW, ax, fX, co, fY, ka, kb, dL, kc int32
	var cp, fZ, f0, kd, dM, cq, ke, f1, dN, kf, f2, kg, kh, f3, ki, f4 int32
	var dO, f5, cr, kj, kk, dP, kl, km, kn, ko, kp, kq, kr, aK, ks, kt int32
	var ku, f6, kv, f7, kw, kx, ky, f8, f9, bt, bu, aL, aq, aM, ay, az int32
	var kz, ga, cs, ct, kA, kB, kC, gb, kD, al, ar, bv, aV, aW, am, W int32
	var Y, kE, kF, cu, kG, gc, kH, kI, kJ, kK, kL, gd, kM, kN, bw, ge int32
	var kO, kP, kQ, kR, kS, kT, kU, gf, kV, kW, dQ, kX, gg, kY, kZ, gh int32
	var k0, k1, k2, k3, k4, k5, k6, gi, k7, k8, k9, gj, la, d, lb, gk int32
	var lc, bx, ab, ld, gl, le, gm, lf, lg, gn, ac, lh, li, lj, dR, lk int32
	var ll, lm, aA, ln, aX, lo, lp, gp, by, lq, lr, ls, lt, lu, lv, lw int32
	var dS, lx, ly, lz, cv, dT, dU, lA, lB, lC, lD, lE, lF, lG, dV, lH int32
	var gq, lI, lJ, dW, lK, gr, lL, lM, gs, gt, lN, lO, lP, lQ, lR, lS int32
	var dX, lT, lU, lV, lW, lX, lY, gu, lZ, l7, l8, l9, ma, gv, mb, mc int32
	var bz, gw, md, me, mf, mg, mh, mi, mj, gx, mk, ml, dY, mm, gy, mn int32
	var mo, gz, mp, mq, mr, ms, mt, mu, mv, gA, mw, mx, my, gB, mz, cw int32
	var mA, aB, mB, gC, gD, mC, mD, gE, cx, cy, mE, mF, mG, dZ, mH, cz int32
	var mI, gF, d0, bA, mJ, cA, mK, gG, mL, mM, gH, cB, aY, mN, mO, mP int32
	var bB, mQ, mR, cC, mS, mT, mU, gI, mV, bC, cD, bD, mW, gJ, cE, cF int32
	var mX, gK, d1, mY, mZ, m0, m1, m2, m3, d2, m4, m5, m6, cG, d3, d4 int32
	var m7, m8, m9, na, nb, nc, nd, d5, ne, gL, nf, ng, d6, nh, gM, ni int32
	var nj, gN, gO, nk, nl, nm, nn, no, np, d7, nq, nr, ns, nt, nu, cH int32
	var cI, bE, nv, gP, ah, gQ, bF, nw, nx, cJ, ny, nz, gR, cK, nA, nB int32
	var nC, d8, nD, nE, nF, aC, nG, gS, nH, nI, nJ, gT, aj, bG, nK, gU int32
	var nL, nM, nN, nO, nP, gV, nQ, nR, cL, gW, nS, d9, nT, nU, nV, nW int32
	var nX, nY, nZ, n0, gX, n1, n2, ea, n3, gY, n4, n5, eb, n6, n7, n8 int32
	var n9, oa, ob, gZ, oc, od, oe, g0, of, g1, og, ec, oh, cM, g2, g3 int32
	var g4, g5, g6, cN, ed, g7, ak, cO, an, cP, oi, oj, aZ, ok, g8, ol int32
	var om, on, oo, op, g9, oq, or, cQ, ha, os, ee, ot, ou, ov, ow, ox int32
	var oy, oz, oA, hb, oB, oC, ef, oD, hc, oE, oF, eg, oG, oH, oI, oJ int32
	var oK, oL, hd, oM, oN, oO, he, oP, as, oQ, hf, cR, oR, hg, oS, oT int32
	var oU, oV, oW, eh, oX, oY, oZ, cS, ei, cT, o0, o1, o2, o3, o4, o5 int32
	var o6, ej, o7, hh, o8, o9, cU, pa, hi, pb, pc, hj, hk, pd, pe, pf int32
	var pg, ph, pi, ek, pj, pk, pl, hl, pm, aD, pn, po, aN, pp, pq, pr int32
	var a0, ps, pt, hm, a1, pu, hn, pv, pw, px, bH, py, pz, cV, ho, pA int32
	var pB, pC, hp, cW, pD, hq, hr, pE, pF, el, hs, bI, ht, pG, pH, bJ int32
	var cX, pI, hu, pJ, pK, pL, pM, pN, pO, em, pP, pQ, pR, cY, en, eo int32
	var pS, pT, pU, pV, pW, pX, pY, pZ, hv, hw, p0, p1, hx, p2, p3, p4 int32
	var p5, p6, p7, p8, ep, p9, qa, qb, hy, qc, eq, qd, er, qe, a2, a3 int32
	var a4, a5, a6, qf, qg, cZ, a7, qh, qi, qj, a8, qk, ql, c0, qm, hz int32
	var qn, qo, qp, qq, qr, hA, qs, qt, aO, hB, qu, qv, qw, qx, qy, qz int32
	var qA, hC, qB, qC, es, qD, qE, et, qF, hD, hE, qG, qH, hF, hG, qI int32
	var qJ, qK, qL, qM, qN, qO, hH, qP, qQ, qR, hI, qS, c1, qT, qU, qV int32
	var qW, hJ, hK, c2, qX, eu, c3, c4, c5, c6, c7, c8, c9, qY, hL, qZ int32
	var q0, q1, q2, q3, hM, q4, q5, aP, hN, q6, q7, q8, q9, ra, rb, rc int32
	var hO, rd, re, ev, rf, rg, ew, rh, hP, hQ, ri, rj, hR, hS, rk, rl int32
	var rm, rn, ro, rp, rq, hT, rr, rs, rt, hU, ru, bK, rv, rw, rx, hV int32
	var ry, da, db, bL, bM, bN, bO, bP, bQ, bR, rz, dc, ex, bS, dd, de int32
	var df, dg, dh, di, rA, rB, rC, rD, rE, rF, ey, rG, rH, rI, dj, ez int32
	var eA, rJ, rK, rL, rM, rN, rO, rP, eB, rQ, hW, rR, rS, eC, rT, hX int32
	var rU, rV, hY, hZ, rW, rX, rY, rZ, r0, r1, eD, r2, r3, r4, r5, r6 int32
	var eE, eF, eG, eH, eI, eJ, eK, eL, r7, h0, h1, at, a9, ba, bb, bc int32
	var bd, be, aQ, bf, r8, r9, sa, h2, dk, sb, t, u, v, w, x, y int32
	var z, A, B, C, D, E, F, G, H, I, J, K, L, N, O, P int32
	var Q, R, S, T, sc, sd, se, sf, sg, sh, aa, si, sj, sk int32
	_ = qU
	ad = 0
	h3 = m.G1
	if h3 == 2 {
		goto G
	}
	bT = l0
	bg = l1
	ae = l2
	bh = l3
	bU = l4
	bi = l5
	bj = l6
	eM = ad
	bV = ad
	bW = ad
	bX = ad
	bY = ad
	eN = ad
	bZ = ad
	b0 = ad
	eO = ad
	dl = ad
	dm = ad
	b1 = ad
	b2 = ad
	b3 = ad
	b4 = ad
	b5 = ad
	b6 = ad
	b7 = ad
H:
	iy = m.G1
	if iy == 2 {
		goto I
	}
	b8 = ad
J:
	iF = m.G1
	if iF == 0 {
		goto K
	}
	bl = eM
	cc = eN
	bm = eO
L:
	iN = m.G1
	e1 = 0
	if base.B2i32(iN == e1)|base.B2i32(b8 == e1) != 0 {
		goto M
	}
	dt = dm
N:
	jj = m.G1
	if jj == 0 {
		goto O
	}
	bn = dl
P:
	jl = m.G1
	if bn != 0 {
		goto Q
	}
	e9 = 1
R:
	if e9 != 0 {
		goto S
	}
	ce = bn
T:
	jq = m.G1
	if jq == 0 {
		goto U
	}
	fd = bj
	fe = bl
	ff = bm
	fg = b3
	fh = b4
	fi = b6
	fj = b7
V:
	i = bT
	e = bg
	bo = ae
	o = bh
	j = bU
	k = bi
	fk = fd
	fl = fe
	fm = bV
	cf = bW
	X = b8
	ao = bX
	dv = bY
	c = cc
	au = bZ
	av = b0
	f = ff
	p = ce
	g = dt
	fn = b1
	h = b2
	q = fg
	r = fh
	l = b5
	U = fi
	s = fj
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jr = m.G1
	if jr == 0 {
		goto X
	}
	fp = bo
	fq = fk
	af = fl
	cg = fm
	n = fn
Y:
	fr = fp
	aE = fq
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jt = m.G1
	if jt == 0 {
		goto aa
	}
	ch = fr
ab:
	jv = m.G1
	if cg != 0 {
		goto ac
	}
	ft = 1
ad:
	if ft != 0 {
		goto ae
	}
	dx = ch
af:
	jz = m.G1
	if jz == 0 {
		goto ag
	}
	fw = dx
	fx = aE
ah:
	fy = fw
	ai = fx
ai:
	jA = m.G1
	if jA == 0 {
		goto aj
	}
	V = fy
	ck = cg
	ap = cf
	aw = dv
ak:
	jB = m.G1
	if jB == 0 {
		goto al
	}
	cm = ai
	dC = af
	aS = ck
	ag = ao
	dD = aw
	aF = au
	aG = av
am:
	jI = m.G1
	if jI|cm == 0 {
		goto an
	}
	jO = m.G1
	if base.B2i32(jO == 0)|base.B2i32(X == 3) != 0 {
		goto ao
	}
	f7 = ap
ap:
	kw = m.G1
	if kw == 0 {
		goto aq
	}
	f8 = aF
	f9 = aG
ar:
	bt = cm
	bu = dC
	aL = aS
	aq = f7
	aM = dD
	ay = f8
	az = f9
c:
	kz = m.G1
	if kz == 0 {
		goto as
	}
	cs = bt
	ct = bu
at:
	kA = m.G1
	if base.B2i32(kA == 0)|base.B2i32(X == 4) != 0 {
		goto au
	}
	gb = ct
av:
	kD = m.G1
	if kD == 0 {
		at = cs
		a9 = aL
		ba = aq
		bb = ag
		bc = aM
		bd = ay
		be = az
		aQ = h
		bf = l
		goto b
	}
	al = cs
	ar = gb
	bv = aL
	aV = aq
	aW = ag
	am = aM
	W = ay
	Y = az
d:
	kE = m.G1
	if kE == 0 {
		goto aw
	}
	cu = bv
ax:
	kG = m.G1
	if base.B2i32(kG == 0)|base.B2i32(X == 5) != 0 {
		goto ay
	}
	d = cu
az:
	lb = m.G1
	if lb == 0 {
		goto aA
	}
	bx = aV
	ab = aW
aB:
	ld = m.G1
	if bx != 0 {
		goto aC
	}
	gl = 1
aD:
	if gl != 0 {
		goto aE
	}
	ac = bx
aF:
	lh = m.G1
	if base.B2i32(lh == 0)|base.B2i32(X == 7) != 0 {
		goto aG
	}
	dR = ar
aH:
	lk = m.G1
	if base.B2i32(lk == 0)|base.B2i32(X == 8) != 0 {
		goto aI
	}
	aA = dR
aJ:
	ln = m.G1
	if ln != 0 {
		goto aK
	}
	aX = base.B2i32(aA == 2)
aL:
	lo = m.G1
	if lo == 0 {
		goto aM
	}
	by = al
aN:
	lq = m.G1
	if lq == 0 {
		goto aO
	}
aP:
	lr = m.G1
	if base.B2i32(lr == 0)|base.B2i32(X == 9) != 0 {
		goto aQ
	}
aR:
	lX = m.G1
	if lX == 0 {
		goto aS
	}
aT:
	lY = m.G1
	if base.B2i32(lY == 0)|base.B2i32(X == 10) != 0 {
		goto aU
	}
	cw = by
aV:
	mA = m.G1
	if mA == 0 {
		goto aW
	}
	aB = cw
aX:
	mB = m.G1
	if mB == 0 {
		goto aY
	}
	cx = aA
	cy = aX
aZ:
	mE = m.G1
	if base.B2i32(mE == 0)|base.B2i32(X == 11) != 0 {
		goto a0
	}
	dZ = cx
a1:
	mH = m.G1
	if mH != 0 {
		goto a2
	}
	cz = base.B2i32(dZ != -1)
a3:
	mI = m.G1
	if mI == 0 {
		goto a4
	}
	d0 = cz
	bA = cy
a5:
	mJ = m.G1
	if mJ == 0 {
		goto a6
	}
	cA = d0
a7:
	mK = m.G1
	if mK == 0 {
		goto a8
	}
	cB = cA
	aY = bA
a9:
	mN = m.G1
	if base.B2i32(mN == 0)|base.B2i32(X == 12) != 0 {
		goto ba
	}
	bB = cB
bb:
	mQ = m.G1
	if mQ == 0 {
		goto bc
	}
	cC = aB
bd:
	mS = m.G1
	if base.B2i32(mS == 0)|base.B2i32(X == 13) != 0 {
		goto be
	}
	gI = cC
bf:
	mV = m.G1
	if mV == 0 {
		goto bg
	}
	bC = gI
	cD = bB
	bD = aY
i:
	mW = m.G1
	if mW == 0 {
		goto bh
	}
	gJ = bC
	cE = cD
	cF = bD
bi:
	mX = m.G1
	if mX == 0 {
		goto bj
	}
	d1 = gJ
bk:
	mY = m.G1
	if base.B2i32(mY == 0)|base.B2i32(X == 14) != 0 {
		goto bl
	}
bm:
	nu = m.G1
	if nu == 0 {
		goto bn
	}
	cH = d1
	cI = cE
	bE = cF
bo:
	nv = m.G1
	if nv == 0 {
		goto bp
	}
	ah = cH
	gQ = cI
	bF = bE
bq:
	nw = m.G1
	if nw == 0 {
		goto br
	}
	cJ = gQ
bs:
	ny = m.G1
	if ny == 0 {
		goto bt
	}
	cK = cJ
bu:
	nA = m.G1
	if base.B2i32(nA == 0)|base.B2i32(X == 15) != 0 {
		goto bv
	}
	d8 = cK
bw:
	nD = m.G1
	if base.B2i32(nD == 0)|base.B2i32(X == 16) != 0 {
		goto bx
	}
	aC = d8
by:
	nG = m.G1
	if nG == 0 {
		goto bz
	}
	aj = ab
	bG = bF
bA:
	nK = m.G1
	if base.B2i32(nK == 0)|base.B2i32(X == 17) != 0 {
		goto bB
	}
	g1 = aC
bC:
	og = m.G1
	if og == 0 {
		goto bD
	}
	ak = g1
	cO = ac
	an = bG
	cP = Y
bE:
	oi = m.G1
	if oi == 0 {
		goto bF
	}
	aZ = cO
bG:
	ok = m.G1
	if base.B2i32(ok == 0)|base.B2i32(X == 18) != 0 {
		goto bH
	}
	as = cP
bI:
	oQ = m.G1
	if oQ == 0 {
		goto bJ
	}
	cR = aj
bK:
	oR = m.G1
	if base.B2i32(oR == 0)|base.B2i32(X == 19) != 0 {
		goto bL
	}
	aD = cR
bM:
	pn = m.G1
	if pn == 0 {
		goto bN
	}
	aN = W
bO:
	pp = m.G1
	if base.B2i32(pp == 0)|base.B2i32(X == 20) != 0 {
		goto bP
	}
	a0 = aZ
bQ:
	ps = m.G1
	if ps == 0 {
		goto bR
	}
	a1 = l
bS:
	pu = m.G1
	hn = 0
	if a1&base.B2i32(pu == hn) == hn {
		goto bT
	}
	bI = a0
	ht = aN
bU:
	pG = m.G1
	if pG == 0 {
		goto bV
	}
	bJ = aD
	cX = ht
bW:
	pI = m.G1
	if cX != 0 {
		goto bX
	}
	hu = 1
bY:
	if hu != 0 {
		goto bZ
	}
	er = bJ
b0:
	qe = m.G1
	if qe == 0 {
		goto b1
	}
b2:
	a2 = bI
	a3 = er
	a4 = cX
	a5 = as
	a6 = a1
b3:
	qf = m.G1
	if qf == 0 {
		goto b4
	}
	cZ = ah
	a7 = an
b5:
	qh = m.G1
	if base.B2i32(qh == 0)|base.B2i32(X == 24) != 0 {
		goto b6
	}
	a8 = cZ
b7:
	qk = m.G1
	if qk == 0 {
		goto b8
	}
	c0 = ak
b9:
	qm = m.G1
	if base.B2i32(qm == 0)|base.B2i32(X == 25) != 0 {
		goto ca
	}
	c1 = c0
cb:
	qT = m.G1
	if base.B2i32(qT == 0)|base.B2i32(X == 26) != 0 {
		goto cc
	}
cd:
	qW = m.G1
	if qW != 0 {
		goto ce
	}
	hJ = h
cf:
	hK = c1
	c2 = hJ
cg:
	qX = m.G1
	if qX == 0 {
		goto ch
	}
	eu = a8
	c3 = hK
	c4 = a2
	c5 = a3
	c6 = c2
	c7 = a4
	c8 = a5
	c9 = a6
ci:
	qY = m.G1
	if base.B2i32(qY == 0)|base.B2i32(X == 27) != 0 {
		goto cj
	}
	bK = eu
ck:
	rv = m.G1
	if base.B2i32(rv == 0)|base.B2i32(X == 28) != 0 {
		goto cl
	}
	hV = bK
cm:
	ry = m.G1
	if ry == 0 {
		goto cn
	}
co:
	da = hV
	db = c3
	bL = d
	bM = c4
	bN = c5
	bO = c6
	bP = c7
	bQ = c8
	bR = c9
g:
	rz = m.G1
	if rz == 0 {
		goto cp
	}
	dc = da
	ex = db
	bS = bL
	dd = bM
	de = bN
	df = bO
	dg = bP
	dh = bQ
	di = bR
j:
	rA = m.G1
	if base.B2i32(rA == 0)|base.B2i32(X == 29) != 0 {
		goto cq
	}
cr:
	r6 = m.G1
	if r6 == 0 {
		goto cs
	}
	eE = dc
	eF = bS
	eG = dd
	eH = de
	eI = df
	eJ = dg
	eK = dh
	eL = di
k:
	r7 = m.G1
	if r7 == 0 {
		goto ct
	}
	h0 = eE
	h1 = h
cu:
	at = h0
	a9 = eF
	ba = eG
	bb = eH
	bc = eI
	bd = eJ
	be = eK
	aQ = h1
	bf = eL
b:
	r8 = m.G1
	if r8 == 0 {
		goto cv
	}
cw:
	sa = m.G1
	if sa == 0 {
		goto cx
	}
	h2 = n
cy:
	dk = h2
h:
	sb = m.G1
	if sb == 0 {
		goto cz
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 - 100
	h7 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(h7)))
	h8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	h9 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	ia = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	ib = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	ic = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	id = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	ie = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	ig = *(*int32)(unsafe.Add(a, uint32(Z)+32))
	ih = *(*int32)(unsafe.Add(a, uint32(Z)+36))
	ii = *(*int32)(unsafe.Add(a, uint32(Z)+40))
	ij = *(*int32)(unsafe.Add(a, uint32(Z)+44))
	ik = *(*int32)(unsafe.Add(a, uint32(Z)+48))
	il = *(*int32)(unsafe.Add(a, uint32(Z)+52))
	im = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	in = *(*int32)(unsafe.Add(a, uint32(Z)+60))
	io = *(*int32)(unsafe.Add(a, uint32(Z)+64))
	ip = *(*int32)(unsafe.Add(a, uint32(Z)+68))
	iq = *(*int32)(unsafe.Add(a, uint32(Z)+72))
	ir = *(*int32)(unsafe.Add(a, uint32(Z)+76))
	is = *(*int32)(unsafe.Add(a, uint32(Z)+80))
	it = *(*int32)(unsafe.Add(a, uint32(Z)+84))
	iu = *(*int32)(unsafe.Add(a, uint32(Z)+88))
	iv = *(*int32)(unsafe.Add(a, uint32(Z)+92))
	iw = *(*int32)(unsafe.Add(a, uint32(Z)+96))
	ix = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	bT = h8
	bg = ix
	ae = h9
	bh = ia
	bU = ib
	bi = ic
	bj = id
	eM = ie
	bV = ig
	bW = ih
	bX = ik
	bY = ii
	eN = ij
	bZ = il
	b0 = im
	eO = in
	dl = io
	dm = ip
	b1 = iq
	b2 = ir
	b3 = is
	b4 = it
	b5 = iu
	b6 = iv
	b7 = iw
	goto H
a:
	sc = m.G2
	sd = *(*int32)(unsafe.Add(a, uint32(sc)))
	*(*int32)(unsafe.Add(a, uint32(sd))) = T
	se = m.G2
	sf = m.G2
	sg = *(*int32)(unsafe.Add(a, uint32(sf)))
	*(*int32)(unsafe.Add(a, uint32(se))) = sg + 4
	sh = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(sh)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = t
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(aa)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(aa)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(aa)+32)) = B
	*(*int32)(unsafe.Add(a, uint32(aa)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(aa)+40)) = E
	*(*int32)(unsafe.Add(a, uint32(aa)+44)) = F
	*(*int32)(unsafe.Add(a, uint32(aa)+48)) = D
	*(*int32)(unsafe.Add(a, uint32(aa)+52)) = G
	*(*int32)(unsafe.Add(a, uint32(aa)+56)) = H
	*(*int32)(unsafe.Add(a, uint32(aa)+60)) = I
	*(*int32)(unsafe.Add(a, uint32(aa)+64)) = J
	*(*int32)(unsafe.Add(a, uint32(aa)+68)) = K
	*(*int32)(unsafe.Add(a, uint32(aa)+72)) = L
	*(*int32)(unsafe.Add(a, uint32(aa)+76)) = N
	*(*int32)(unsafe.Add(a, uint32(aa)+80)) = O
	*(*int32)(unsafe.Add(a, uint32(aa)+84)) = P
	*(*int32)(unsafe.Add(a, uint32(aa)+88)) = Q
	*(*int32)(unsafe.Add(a, uint32(aa)+92)) = R
	*(*int32)(unsafe.Add(a, uint32(aa)+96)) = S
	si = m.G2
	sj = m.G2
	sk = *(*int32)(unsafe.Add(a, uint32(sj)))
	*(*int32)(unsafe.Add(a, uint32(si))) = sk + 100
	m.StepsLeft = b
	return 0
I:
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB - 4
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	b8 = iE
	goto J
K:
	iG = m.G0
	eP = iG - 160
	m.G0 = eP
	if ae&3 == 0 {
		aR = ae
		goto e
	}
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if iH == 0 {
		goto cA
	}
	b9 = ae + 1
	if b9&3 == 0 {
		aR = b9
		goto e
	}
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	if iI == 0 {
		bk = b9
		goto f
	}
	ca = ae + 2
	if ca&3 == 0 {
		aR = ca
		goto e
	}
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	if iJ == 0 {
		bk = ca
		goto f
	}
	eQ = 3
	cb = ae + eQ
	if cb&eQ == 0 {
		aR = cb
		goto e
	}
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	if iK == 0 {
		bk = cb
		goto f
	}
	dn = ae + 4
	if dn&3 != 0 {
		bk = dn
		goto f
	}
	aR = dn
e:
	eR = aR - 5
	eS = aR - 4
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eT = 4
	eU = eR + eT
	do = eS + eT
	eV = *(*int32)(unsafe.Add(a, uint32(do)))
	eW = -2139062144
	if (16843008-eV|eV)&eW == eW {
		eR = eU
		eS = do
		goto cB
	}
	eX = eU
	dp = do
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eY = 1
	eZ = eX + eY
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(dp))))
	if iL != 0 {
		eX = eZ
		dp = dp + eY
		goto cC
	}
	bk = eZ
f:
	e0 = bk - ae
cD:
	iM = *(*int32)(unsafe.Add(a, uint32(bg)))
	bl = iM
	cc = eP
	bm = e0
	goto L
cA:
	e0 = 0
	goto cD
M:
	e2 = 0
	iO = m.G1
	if iO == 2 {
		goto cE
	}
	cd = bl
	e4 = e2
cF:
	iV = m.G1
	if iV != 0 {
		goto cG
	}
	dq = 0
cH:
	iW = m.G1
	iX = m.G1
	if iX == 2 {
		goto cI
	}
	e5 = e2
cJ:
	if base.B2i32(iW == 0)|base.B2i32(e5 == 0) != 0 {
		goto cK
	}
	dr = cd
cL:
	i6 = m.G1
	if i6 == 0 {
		goto cM
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ji = m.G1
	if ji == 1 {
		t = bT
		u = bg
		v = ae
		w = bh
		x = bU
		y = bi
		z = bj
		A = bl
		B = bV
		C = bW
		D = bX
		E = bY
		F = cc
		G = bZ
		H = b0
		I = bm
		J = dl
		K = dm
		L = b1
		N = b2
		O = b3
		P = b4
		Q = b5
		R = b6
		S = b7
		T = 0
		goto a
	}
	dt = e8
	goto N
cN:
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = 0
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd + 4
	je = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = cd
	*(*int32)(unsafe.Add(a, uint32(e7)+4)) = dq
	jf = m.G2
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jh + 8
	e8 = 0
	goto l
cE:
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR - 8
	iS = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(iS)))
	iT = *(*int32)(unsafe.Add(a, uint32(e3)))
	iU = *(*int32)(unsafe.Add(a, uint32(e3)+4))
	cd = iT
	e4 = iU
	goto cF
cG:
	dq = e4
	goto cH
cI:
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 - 4
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	e5 = i3
	goto cJ
cK:
	m.StepsLeft = b - 1
	i4 = Fn4607(m, cd)
	a = m.M
	b = m.StepsLeft
	i5 = m.G1
	if i5 == 1 {
		goto cN
	}
	dr = i4
	goto cL
cM:
	if dr < 0 {
		ds = dq
		goto m
	}
	e6 = dr & 16777215
	i7 = *(*int32)(unsafe.Add(a, _consts[71]))
	if i7 <= e6 {
		ds = 0
		goto m
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(e6<<4)+uint32(_consts[72])))
	ds = i8
m:
	e8 = ds
	goto l
O:
	jk = *(*int32)(unsafe.Add(a, _consts[73]))
	bn = jk
	goto P
Q:
	e9 = jl
	goto R
S:
	jm = m.G1
	if base.B2i32(jm == 0)|base.B2i32(b8 == 1) != 0 {
		goto cO
	}
	du = bn
cP:
	jp = m.G1
	if jp == 0 {
		goto cQ
	}
cR:
	ce = du
	goto T
cO:
	m.StepsLeft = b - 1
	jn = Fn9994(m, 25249018, 9)
	a = m.M
	b = m.StepsLeft
	fa = 1
	jo = m.G1
	if jo == fa {
		t = bT
		u = bg
		v = ae
		w = bh
		x = bU
		y = bi
		z = bj
		A = bl
		B = bV
		C = bW
		D = bX
		E = bY
		F = cc
		G = bZ
		H = b0
		I = bm
		J = bn
		K = dt
		L = b1
		N = b2
		O = b3
		P = b4
		Q = b5
		R = b6
		S = b7
		T = fa
		goto a
	}
	du = jn
	goto cP
cQ:
	*(*int32)(unsafe.Add(a, _consts[73])) = du
	goto cR
U:
	fb = base.B2i32(bi != 2)
	fc = ce << 8
	fd = fc
	fe = fb
	ff = ae + bm
	fg = fc | 14
	fh = ce & 1
	fi = fb & base.B2i32(bj != 0)
	fj = bh + 16
	goto V
X:
	fo = 0
	if uint32(f) <= uint32(bo) {
		dk = fo
		goto h
	}
	if g == 0 {
		goto cS
	}
	js = *(*int32)(unsafe.Add(a, uint32(g+68)))
	dw = js & 16777215
cT:
	fp = dw
	fq = bo
	af = bo
	cg = base.B2i32(uint32(dw) < 3)
	n = fo
	goto Y
cS:
	dw = 0
	goto cT
aa:
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	ju = base.B2i32(fs == 47)
	if fs == 47 {
		fy = ju
		ai = aE
		goto ai
	}
	ch = 1
	goto ab
ac:
	ft = jv
	goto ad
ae:
	jw = m.G1
	if base.B2i32(jw == 0)|base.B2i32(X == 2) != 0 {
		goto cU
	}
	fu = ch
cV:
	dx = fu
	goto af
cU:
	m.StepsLeft = b - 1
	jx = Fn4650(m, aE, f, g)
	a = m.M
	b = m.StepsLeft
	jy = m.G1
	if jy == 1 {
		t = i
		u = e
		v = ch
		w = o
		x = j
		y = k
		z = aE
		A = af
		B = cg
		C = cf
		D = ao
		E = dv
		F = c
		G = au
		H = av
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = l
		R = U
		S = s
		T = 2
		goto a
	}
	fu = jx
	goto cV
ag:
	ci = dx + aE
	fv = base.B2i32(uint32(ci) < uint32(f))
	if uint32(ci) < uint32(f) {
		fr = fv
		aE = ci
		goto Z
	}
	fw = fv
	fx = ci
	goto ah
aj:
	fz = ai - af
	if uint32(f) <= uint32(ai) {
		dy = ai
		dz = cf
		goto n
	}
	cj = ai
	fA = f - ai
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	fC = base.B2i32(fB != 47)
	if fB != 47 {
		dy = cj
		dz = fC
		goto n
	}
	fD = 1
	fE = fA - fD
	if fE != 0 {
		cj = cj + fD
		fA = fE
		goto cW
	}
	dy = f
	dz = fC
n:
	V = dy
	ck = fz - 1
	ap = dz
	aw = fz
	goto ak
al:
	switch ck {
	case 0:
		goto cX
	case 1:
	default:
		al = ai
		ar = af
		bv = ck
		aV = ap
		aW = ao
		am = aw
		W = au
		Y = av
		goto d
	}
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	jC = base.B2i32(fH != 46)
	if fH != 46 {
		al = ai
		ar = af
		bv = jC
		aV = ap
		aW = ao
		am = aw
		W = au
		Y = av
		goto d
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(af+1))))
	jD = base.B2i32(fI != 46)
	if fI != 46 {
		al = ai
		ar = af
		bv = jD
		aV = ap
		aW = ao
		am = aw
		W = au
		Y = av
		goto d
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	cl = *(*int32)(unsafe.Add(a, uint32(bp+12)))
	bq = *(*int32)(unsafe.Add(a, uint32(i)))
	jE = base.B2i32(cl <= bq)
	if cl <= bq {
		da = jE
		db = af
		bL = cl
		bM = ap
		bN = ao
		bO = aw
		bP = bq
		bQ = bp
		bR = l
		goto g
	}
	fJ = bp + 16
	if g == 0 {
		goto cY
	}
	jF = *(*int32)(unsafe.Add(a, uint32(g+68)))
	dA = jF & 16777215
cZ:
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+1)))
	fK = 0
	fL = base.B2i32(jG&32 == fK)
	if fL == fK {
		goto c0
	}
	dB = fJ
c1:
	cm = base.B2i32(2 < uint32(dA))
	dC = dA
	aS = dB + cl
	ag = dB + bq
	dD = fL
	aF = bq
	aG = bp
	goto am
cX:
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	fG = base.B2i32(fF == 46)
	if fF == 46 {
		da = ai
		db = af
		bL = fG
		bM = ap
		bN = ao
		bO = aw
		bP = au
		bQ = av
		bR = l
		goto g
	}
	al = ai
	ar = af
	bv = fG
	aV = ap
	aW = ao
	am = aw
	W = au
	Y = av
	goto d
cY:
	dA = 0
	goto cZ
c0:
	jH = *(*int32)(unsafe.Add(a, uint32(fJ)))
	dB = jH
	goto c1
an:
	aT = aS - 1
	br = aS - 2
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fM = 0
	jJ = base.B2i32(uint32(aT) < uint32(ag))
	if uint32(aT) < uint32(ag) {
		bt = aT
		bu = br
		aL = br
		aq = fM
		aM = jJ
		ay = aF
		az = aG
		goto c
	}
	fN = 1
	fO = br - fN
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	dE = base.B2i32(fP == 47)
	if fP == 47 {
		aT = aT - fN
		br = fO
		goto c2
	}
	fQ = fO
	aU = br
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jK = base.B2i32(uint32(aU) < uint32(ag))
	if uint32(aU) < uint32(ag) {
		bt = jK
		bu = fQ
		aL = aU
		aq = fM
		aM = dE
		ay = aF
		az = aG
		goto c
	}
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	bs = aU - 1
	if jL != 47 {
		fQ = bs
		aU = bs
		goto c3
	}
	aH = bs + 1
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jM = base.B2i32(uint32(aH) <= uint32(ag))
	if uint32(aH) <= uint32(ag) {
		bt = aH
		bu = jM
		aL = bs
		aq = aH
		aM = dE
		ay = aF
		az = aG
		goto c
	}
	dF = aH - 1
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(dF))))
	jN = base.B2i32(fR == 47)
	if fR == 47 {
		aH = dF
		goto c4
	}
	bt = dF
	bu = jN
	aL = bs
	aq = aH
	aM = dE
	ay = aF
	az = aG
	goto c
ao:
	cn = 0
	jP = m.G1
	if jP == 2 {
		goto c5
	}
	dG = ag
	aJ = aS
	dH = 1
	dI = g
	fS = cn
	fT = cn
	fU = cn
c6:
	j1 = m.G1
	if j1 == 2 {
		goto c7
	}
	fV = cn
c8:
	j8 = m.G1
	if j8 == 0 {
		goto c9
	}
	dJ = fS
	dK = fT
da:
	j9 = m.G1
	if j9 == 0 {
		goto db
	}
	fW = dK
dc:
	ax = dG
	fX = dJ
	co = fW
	fY = fU
dd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ka = m.G1
	if ka == 0 {
		goto de
	}
	dL = fX
df:
	kc = m.G1
	if kc == 0 {
		goto dg
	}
	dM = dL
	cq = fY
dh:
	ke = m.G1
	if cq != 0 {
		goto di
	}
	f1 = 1
dj:
	dN = 0
	kf = m.G1
	if base.B2i32(kf == dN)|base.B2i32(fV == dN) != 0 {
		goto dk
	}
	f2 = dN
dl:
	if f2 != 0 {
		goto dm
	}
	f3 = dM
dn:
	ki = m.G1
	if ki != 0 {
		goto do
	}
	f4 = f3 + ax
dp:
	dO = co
	f5 = cq
	cr = f4
dq:
	kj = m.G1
	if kj == 0 {
		goto dr
	}
ds:
	dP = dO
o:
	kl = m.G1
	if kl == 0 {
		goto dt
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	kv = m.G1
	if kv == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = cm
		A = dC
		B = aS
		C = ap
		D = ag
		E = dD
		F = c
		G = aF
		H = aG
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = l
		R = U
		S = s
		T = 3
		goto a
	}
	f7 = f6
	goto ap
c5:
	jQ = m.G2
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = jS - 28
	jT = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(jT)))
	jU = *(*int32)(unsafe.Add(a, uint32(aI)))
	jV = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	jW = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	jX = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	jY = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	jZ = *(*int32)(unsafe.Add(a, uint32(aI)+24))
	j0 = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	dG = jU
	aJ = j0
	dH = jV
	dI = jW
	fS = jX
	fT = jY
	fU = jZ
	goto c6
du:
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kn))) = 0
	ko = m.G2
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(ko))) = kq + 4
	kr = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(kr)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = ax
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = dH
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = dI
	*(*int32)(unsafe.Add(a, uint32(aK)+16)) = dM
	*(*int32)(unsafe.Add(a, uint32(aK)+20)) = co
	*(*int32)(unsafe.Add(a, uint32(aK)+24)) = cq
	ks = m.G2
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = ku + 28
	f6 = 0
	goto p
c7:
	j2 = m.G2
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = j4 - 4
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	fV = j7
	goto c8
c9:
	dJ = base.B2i32(uint32(aJ) <= uint32(dG))
	dK = 0
	goto da
db:
	if dJ != 0 {
		dP = dK
		goto o
	}
	fW = 0
	goto dc
de:
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	dL = base.B2i32(kb != 47)
	goto df
dg:
	if dL != 0 {
		dM = 1
		cq = base.B2i32(dH == 0)
		goto dh
	}
	cp = ax + 1
dv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aJ) <= uint32(cp) {
		dP = co
		goto o
	}
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	f0 = cp + 1
	kd = base.B2i32(fZ == 47)
	if fZ == 47 {
		cp = f0
		goto dv
	}
	dO = ax
	f5 = kd
	cr = f0 - 1
	goto dq
di:
	f1 = ke
	goto dj
dk:
	f2 = f1
	goto dl
dm:
	m.StepsLeft = b - 1
	kg = Fn4650(m, ax, aJ, dI)
	a = m.M
	b = m.StepsLeft
	kh = m.G1
	if kh == 1 {
		goto du
	}
	f3 = kg
	goto dn
do:
	f4 = ax
	goto dp
dr:
	kk = base.B2i32(uint32(cr) < uint32(aJ))
	if uint32(cr) < uint32(aJ) {
		ax = cr
		fX = kk
		co = dO
		fY = f5
		goto dd
	}
	goto ds
dt:
	f6 = dP
	goto p
aq:
	kx = *(*int32)(unsafe.Add(a, uint32(e)))
	ky = *(*int32)(unsafe.Add(a, uint32(i)))
	f8 = ky
	f9 = kx
	goto ar
as:
	if aq != 0 {
		goto dw
	}
	ga = 0
dx:
	cs = 0
	ct = ay + ga
	goto at
dw:
	ga = aq - ag
	goto dx
au:
	m.StepsLeft = b - 1
	kB = Fn9524(m, az, ct)
	a = m.M
	b = m.StepsLeft
	kC = m.G1
	if kC == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = cs
		A = ct
		B = aL
		C = aq
		D = ag
		E = aM
		F = c
		G = ay
		H = az
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = l
		R = U
		S = s
		T = 4
		goto a
	}
	gb = kB
	goto av
aw:
	kF = *(*int32)(unsafe.Add(a, uint32(e)))
	cu = kF
	goto ax
ay:
	gc = 0
	kH = m.G1
	if kH == 2 {
		goto dy
	}
	bw = cu
	ge = gc
dz:
	kO = m.G1
	if kO == 2 {
		goto dA
	}
	gf = gc
dB:
	kV = m.G1
	if kV == 0 {
		goto dC
	}
	dQ = ge
dD:
	kX = m.G1
	gg = 0
	if base.B2i32(kX == gg)|base.B2i32(gf == gg) != 0 {
		goto dE
	}
	gh = bw
dF:
	k0 = m.G1
	if k0 == 0 {
		goto dG
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	la = m.G1
	if la == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = al
		A = ar
		B = cu
		C = aV
		D = aW
		E = am
		F = c
		G = W
		H = Y
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = l
		R = U
		S = s
		T = 5
		goto a
	}
	d = gj
	goto az
dy:
	kI = m.G2
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(kI))) = kK - 8
	kL = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(kL)))
	kM = *(*int32)(unsafe.Add(a, uint32(gd)))
	kN = *(*int32)(unsafe.Add(a, uint32(gd)+4))
	bw = kM
	ge = kN
	goto dz
dH:
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = 0
	k3 = m.G2
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(k3))) = k5 + 4
	k6 = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = bw
	*(*int32)(unsafe.Add(a, uint32(gi)+4)) = dQ
	k7 = m.G2
	k8 = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = k9 + 8
	gj = 0
	goto q
dA:
	kP = m.G2
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = kR - 4
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	gf = kU
	goto dB
dC:
	m.StepsLeft = b - 1
	kW = Fn7625(m, bw)
	a = m.M
	b = m.StepsLeft
	dQ = kW
	goto dD
dE:
	m.StepsLeft = b - 1
	kY = Fn9558(m, dQ, bw)
	a = m.M
	b = m.StepsLeft
	kZ = m.G1
	if kZ == 1 {
		goto dH
	}
	gh = kY
	goto dF
dG:
	gj = gh
	goto q
aA:
	gk = *(*int32)(unsafe.Add(a, uint32(d+12)))
	lc = *(*int32)(unsafe.Add(a, uint32(i)))
	bx = base.B2i32(gk <= lc)
	ab = gk
	goto aB
aC:
	gl = ld
	goto aD
aE:
	le = m.G1
	if base.B2i32(le == 0)|base.B2i32(X == 6) != 0 {
		goto dI
	}
	gn = bx
dJ:
	ac = gn
	goto aF
dI:
	gm = 1
	m.StepsLeft = b - 1
	lf = Fn9566(m, d, 25343625, gm)
	a = m.M
	b = m.StepsLeft
	lg = m.G1
	if lg == gm {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = al
		A = ar
		B = d
		C = bx
		D = ab
		E = am
		F = c
		G = W
		H = Y
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = l
		R = U
		S = s
		T = 6
		goto a
	}
	gn = lf
	goto dJ
aG:
	m.StepsLeft = b - 1
	li = Fn9566(m, d, ar, am)
	a = m.M
	b = m.StepsLeft
	lj = m.G1
	if lj == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = al
		A = ar
		B = d
		C = ac
		D = ab
		E = am
		F = c
		G = W
		H = Y
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = l
		R = U
		S = s
		T = 7
		goto a
	}
	dR = li
	goto aH
aI:
	m.StepsLeft = b - 1
	ll = Fn6020(m, j, d)
	a = m.M
	b = m.StepsLeft
	lm = m.G1
	if lm == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = al
		A = dR
		B = d
		C = ac
		D = ab
		E = am
		F = c
		G = W
		H = Y
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = l
		R = U
		S = s
		T = 8
		goto a
	}
	aA = ll
	goto aJ
aK:
	aX = am
	goto aL
aM:
	if aX != 0 {
		aB = al
		goto aX
	}
	if r != 0 {
		goto dK
	}
	m.StepsLeft = b - 1
	lp = Fn10002(m, p)
	a = m.M
	b = m.StepsLeft
	gp = lp
dL:
	by = base.B2i32(gp != aA)
	goto aN
dK:
	gp = q
	goto dL
aO:
	if by != 0 {
		goto aT
	}
	if k != 0 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 32
	dk = -1
	goto h
aQ:
	ls = m.G1
	if ls == 2 {
		goto dM
	}
	cv = 25298756
	dT = 32
	dU = d
dN:
	lA = m.G1
	if lA == 2 {
		goto dO
	}
	dV = 0
dP:
	lH = m.G1
	gq = 0
	if base.B2i32(lH == gq)|base.B2i32(dV == gq) != 0 {
		goto dQ
	}
	dW = cv
dR:
	lK = m.G1
	if base.B2i32(lK == 0)|base.B2i32(dV == 1) != 0 {
		goto dS
	}
dT:
	lM = m.G1
	if lM == 0 {
		goto dU
	}
dV:
	lW = m.G1
	if lW == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = by
		A = aA
		B = d
		C = ac
		D = ab
		E = aX
		F = c
		G = W
		H = Y
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = l
		R = U
		S = s
		T = 9
		goto a
	}
	goto aR
dM:
	lt = m.G2
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lt))) = lv - 12
	lw = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(lw)))
	lx = *(*int32)(unsafe.Add(a, uint32(dS)))
	ly = *(*int32)(unsafe.Add(a, uint32(dS)+4))
	lz = *(*int32)(unsafe.Add(a, uint32(dS)+8))
	cv = lx
	dT = ly
	dU = lz
	goto dN
r:
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = gt
	lP = m.G2
	lQ = m.G2
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	*(*int32)(unsafe.Add(a, uint32(lP))) = lR + 4
	lS = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = gs
	*(*int32)(unsafe.Add(a, uint32(dX)+4)) = dT
	*(*int32)(unsafe.Add(a, uint32(dX)+8)) = dU
	lT = m.G2
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = lV + 12
	goto dV
dO:
	lB = m.G2
	lC = m.G2
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	*(*int32)(unsafe.Add(a, uint32(lB))) = lD - 4
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	dV = lG
	goto dP
dQ:
	m.StepsLeft = b - 1
	lI = Fn5218(m, cv, dT, dU)
	a = m.M
	b = m.StepsLeft
	lJ = m.G1
	if lJ == 1 {
		gs = cv
		gt = 0
		goto r
	}
	dW = lI
	goto dR
dS:
	m.StepsLeft = b - 1
	Fn5256(m, dW)
	a = m.M
	b = m.StepsLeft
	gr = 1
	lL = m.G1
	if lL == gr {
		gs = dW
		gt = gr
		goto r
	}
	goto dT
dU:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	gu = 0
	lZ = m.G1
	if lZ == 2 {
		goto dW
	}
	bz = aA
	gw = gu
dX:
	md = m.G1
	if md == 2 {
		goto dY
	}
	gx = gu
dZ:
	mk = m.G1
	if mk == 0 {
		goto d0
	}
	dY = gw
d1:
	mm = m.G1
	gy = 0
	if base.B2i32(mm == gy)|base.B2i32(gx == gy) != 0 {
		goto d2
	}
	gz = bz
d3:
	mp = m.G1
	if mp == 0 {
		goto d4
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	mz = m.G1
	if mz == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = by
		A = aA
		B = d
		C = ac
		D = ab
		E = aX
		F = c
		G = W
		H = Y
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = l
		R = U
		S = s
		T = 10
		goto a
	}
	cw = gB
	goto aV
dW:
	l7 = m.G2
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = l9 - 8
	ma = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(ma)))
	mb = *(*int32)(unsafe.Add(a, uint32(gv)))
	mc = *(*int32)(unsafe.Add(a, uint32(gv)+4))
	bz = mb
	gw = mc
	goto dX
d5:
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mr))) = 0
	ms = m.G2
	mt = m.G2
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	*(*int32)(unsafe.Add(a, uint32(ms))) = mu + 4
	mv = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(mv)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = bz
	*(*int32)(unsafe.Add(a, uint32(gA)+4)) = dY
	mw = m.G2
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(mw))) = my + 8
	gB = 0
	goto s
dY:
	me = m.G2
	mf = m.G2
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	*(*int32)(unsafe.Add(a, uint32(me))) = mg - 4
	mh = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	gx = mj
	goto dZ
d0:
	m.StepsLeft = b - 1
	ml = Fn7625(m, bz)
	a = m.M
	b = m.StepsLeft
	dY = ml
	goto d1
d2:
	m.StepsLeft = b - 1
	mn = Fn9558(m, dY, bz)
	a = m.M
	b = m.StepsLeft
	mo = m.G1
	if mo == 1 {
		goto d5
	}
	gz = mn
	goto d3
d4:
	gB = gz
	goto s
aW:
	*(*int32)(unsafe.Add(a, uint32(e))) = cw
	da = cw
	db = aA
	bL = d
	bM = ac
	bN = ab
	bO = aX
	bP = W
	bQ = Y
	bR = l
	goto g
aY:
	gC = d + 16
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	mC = base.B2i32(gD&32 == 0)
	if gD&32 == 0 {
		goto d6
	}
	mD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = mD
d7:
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = gE
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = c + 8
	cx = c + 152
	cy = mC
	goto aZ
d6:
	gE = gC
	goto d7
a0:
	m.StepsLeft = b - 1
	mF = Fn10199(m, 2810, cx, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	mG = m.G1
	if mG == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = aB
		A = cx
		B = d
		C = ac
		D = ab
		E = cy
		F = c
		G = W
		H = Y
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = l
		R = U
		S = s
		T = 11
		goto a
	}
	dZ = mF
	goto a1
a2:
	cz = dZ
	goto a3
a4:
	if cz != 0 {
		ah = aB
		gQ = cz
		bF = cy
		goto bq
	}
	gF = *(*int32)(unsafe.Add(a, _consts[0]))
	d0 = gF
	bA = base.B2i32(gF != 44)
	goto a5
a6:
	if bA != 0 {
		gJ = aB
		cE = d0
		cF = bA
		goto bi
	}
	cA = base.B2i32(o == 2)
	goto a7
a8:
	if cA != 0 {
		bC = aB
		cD = cA
		bD = bA
		goto i
	}
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	mL = base.B2i32(gG&32 == 0)
	if gG&32 == 0 {
		goto d8
	}
	mM = *(*int32)(unsafe.Add(a, uint32(s)))
	gH = mM
d9:
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = gH
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = c + 8
	cB = c + 152
	aY = mL
	goto a9
d8:
	gH = s
	goto d9
ba:
	m.StepsLeft = b - 1
	mO = Fn10199(m, 2699, cB, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	mP = m.G1
	if mP == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = aB
		A = cB
		B = d
		C = ac
		D = ab
		E = aY
		F = c
		G = W
		H = Y
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = l
		R = U
		S = s
		T = 12
		goto a
	}
	bB = mO
	goto bb
bc:
	if bB != 0 {
		bC = aB
		cD = bB
		bD = aY
		goto i
	}
	mR = *(*int32)(unsafe.Add(a, uint32(e)))
	cC = mR
	goto bd
be:
	m.StepsLeft = b - 1
	mT = Fn9607(m, cC, o)
	a = m.M
	b = m.StepsLeft
	mU = m.G1
	if mU == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = cC
		A = bB
		B = d
		C = ac
		D = ab
		E = aY
		F = c
		G = W
		H = Y
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = l
		R = U
		S = s
		T = 13
		goto a
	}
	gI = mT
	goto bf
bg:
	at = 1
	a9 = d
	ba = ac
	bb = ab
	bc = aY
	bd = W
	be = Y
	aQ = 0
	bf = l
	goto b
bh:
	if k != 0 {
		cH = bC
		cI = cD
		bE = bD
		goto bo
	}
	eE = bC
	eF = d
	eG = ac
	eH = ab
	eI = bD
	eJ = W
	eK = Y
	eL = l
	goto k
bj:
	gK = base.B2i32(k == 0)
	if k == 0 {
		eE = gK
		eF = d
		eG = ac
		eH = ab
		eI = cF
		eJ = W
		eK = Y
		eL = l
		goto k
	}
	d1 = gK
	goto bk
bl:
	mZ = m.G1
	if mZ == 2 {
		goto ea
	}
	cG = 25298756
	d3 = cE
	d4 = d
eb:
	m7 = m.G1
	if m7 == 2 {
		goto ec
	}
	d5 = 0
ed:
	ne = m.G1
	gL = 0
	if base.B2i32(ne == gL)|base.B2i32(d5 == gL) != 0 {
		goto ee
	}
	d6 = cG
ef:
	nh = m.G1
	if base.B2i32(nh == 0)|base.B2i32(d5 == 1) != 0 {
		goto eg
	}
eh:
	nj = m.G1
	if nj == 0 {
		goto ei
	}
ej:
	nt = m.G1
	if nt == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = d1
		A = cE
		B = d
		C = ac
		D = ab
		E = cF
		F = c
		G = W
		H = Y
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = l
		R = U
		S = s
		T = 14
		goto a
	}
	goto bm
ea:
	m0 = m.G2
	m1 = m.G2
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	*(*int32)(unsafe.Add(a, uint32(m0))) = m2 - 12
	m3 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(m3)))
	m4 = *(*int32)(unsafe.Add(a, uint32(d2)))
	m5 = *(*int32)(unsafe.Add(a, uint32(d2)+4))
	m6 = *(*int32)(unsafe.Add(a, uint32(d2)+8))
	cG = m4
	d3 = m5
	d4 = m6
	goto eb
t:
	nk = m.G2
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	*(*int32)(unsafe.Add(a, uint32(nl))) = gO
	nm = m.G2
	nn = m.G2
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	*(*int32)(unsafe.Add(a, uint32(nm))) = no + 4
	np = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(np)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = gN
	*(*int32)(unsafe.Add(a, uint32(d7)+4)) = d3
	*(*int32)(unsafe.Add(a, uint32(d7)+8)) = d4
	nq = m.G2
	nr = m.G2
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	*(*int32)(unsafe.Add(a, uint32(nq))) = ns + 12
	goto ej
ec:
	m8 = m.G2
	m9 = m.G2
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	*(*int32)(unsafe.Add(a, uint32(m8))) = na - 4
	nb = m.G2
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	d5 = nd
	goto ed
ee:
	m.StepsLeft = b - 1
	nf = Fn5218(m, cG, d3, d4)
	a = m.M
	b = m.StepsLeft
	ng = m.G1
	if ng == 1 {
		gN = cG
		gO = 0
		goto t
	}
	d6 = nf
	goto ef
eg:
	m.StepsLeft = b - 1
	Fn5256(m, d6)
	a = m.M
	b = m.StepsLeft
	gM = 1
	ni = m.G1
	if ni == gM {
		gN = d6
		gO = gM
		goto t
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
bp:
	if U == 0 {
		dc = cH
		ex = cI
		bS = d
		dd = ac
		de = ab
		df = bE
		dg = W
		dh = Y
		di = l
		goto j
	}
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	if gP != 0 {
		dc = gP
		ex = cI
		bS = d
		dd = ac
		de = ab
		df = bE
		dg = W
		dh = Y
		di = l
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	at = 5
	a9 = d
	ba = ac
	bb = ab
	bc = bE
	bd = W
	be = Y
	aQ = h
	bf = l
	goto b
br:
	nx = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cJ = base.B2i32(nx&61440 != 40960)
	goto bs
bt:
	if cJ != 0 {
		eu = ah
		c3 = cJ
		c4 = ac
		c5 = ab
		c6 = bF
		c7 = W
		c8 = Y
		c9 = l
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 2
	if r != 0 {
		goto ek
	}
	m.StepsLeft = b - 1
	nz = Fn10002(m, p)
	a = m.M
	b = m.StepsLeft
	gR = nz
el:
	cK = gR
	goto bu
ek:
	gR = q
	goto el
bv:
	m.StepsLeft = b - 1
	nB = Fn6036(m, j, d, cK)
	a = m.M
	b = m.StepsLeft
	nC = m.G1
	if nC == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = ah
		A = cK
		B = d
		C = ac
		D = ab
		E = bF
		F = c
		G = W
		H = Y
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = l
		R = U
		S = s
		T = 15
		goto a
	}
	d8 = nB
	goto bw
bx:
	m.StepsLeft = b - 1
	nE = Fn5454(m, d, g)
	a = m.M
	b = m.StepsLeft
	nF = m.G1
	if nF == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = ah
		A = d8
		B = d
		C = ac
		D = ab
		E = bF
		F = c
		G = W
		H = Y
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = l
		R = U
		S = s
		T = 16
		goto a
	}
	aC = nE
	goto by
bz:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = aC
	gS = aC + 16
	nH = *(*int32)(unsafe.Add(a, uint32(aC+12)))
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+1)))
	if nI&32 != 0 {
		goto em
	}
	gT = gS
en:
	aj = gT
	bG = nH
	goto bA
em:
	nJ = *(*int32)(unsafe.Add(a, uint32(gS)))
	gT = nJ
	goto en
bB:
	gU = 0
	nL = m.G1
	if nL == 2 {
		goto eo
	}
	cL = aC
	gW = gU
ep:
	nS = m.G1
	if nS != 0 {
		goto eq
	}
	d9 = 0
er:
	nT = m.G1
	nU = m.G1
	if nU == 2 {
		goto es
	}
	gX = gU
et:
	if base.B2i32(nT == 0)|base.B2i32(gX == 0) != 0 {
		goto eu
	}
	ea = cL
ev:
	n3 = m.G1
	if n3 == 0 {
		goto ew
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	of = m.G1
	if of == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = ah
		A = aC
		B = d
		C = ac
		D = aj
		E = bG
		F = c
		G = W
		H = Y
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = l
		R = U
		S = s
		T = 17
		goto a
	}
	g1 = g0
	goto bC
ex:
	n6 = m.G2
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	*(*int32)(unsafe.Add(a, uint32(n7))) = 0
	n8 = m.G2
	n9 = m.G2
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	*(*int32)(unsafe.Add(a, uint32(n8))) = oa + 4
	ob = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(ob)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = cL
	*(*int32)(unsafe.Add(a, uint32(gZ)+4)) = d9
	oc = m.G2
	od = m.G2
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	*(*int32)(unsafe.Add(a, uint32(oc))) = oe + 8
	g0 = 0
	goto u
eo:
	nM = m.G2
	nN = m.G2
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	*(*int32)(unsafe.Add(a, uint32(nM))) = nO - 8
	nP = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(nP)))
	nQ = *(*int32)(unsafe.Add(a, uint32(gV)))
	nR = *(*int32)(unsafe.Add(a, uint32(gV)+4))
	cL = nQ
	gW = nR
	goto ep
eq:
	d9 = gW
	goto er
es:
	nV = m.G2
	nW = m.G2
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	*(*int32)(unsafe.Add(a, uint32(nV))) = nX - 4
	nY = m.G2
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	gX = n0
	goto et
eu:
	m.StepsLeft = b - 1
	n1 = Fn4607(m, cL)
	a = m.M
	b = m.StepsLeft
	n2 = m.G1
	if n2 == 1 {
		goto ex
	}
	ea = n1
	goto ev
ew:
	if ea < 0 {
		eb = d9
		goto v
	}
	gY = ea & 16777215
	n4 = *(*int32)(unsafe.Add(a, _consts[71]))
	if n4 <= gY {
		eb = 0
		goto v
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(gY<<4)+uint32(_consts[72])))
	eb = n5
v:
	g0 = eb
	goto u
bD:
	ec = bG + aj
	oh = base.B2i32(uint32(ec) <= uint32(aj))
	if uint32(ec) <= uint32(aj) {
		cN = aj
		ed = oh
		goto w
	}
	cM = aj
	g2 = bG
ey:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(cM))))
	g4 = base.B2i32(g3 != 47)
	if g3 != 47 {
		cN = cM
		ed = g4
		goto w
	}
	g5 = 1
	g6 = g2 - g5
	if g6 != 0 {
		cM = cM + g5
		g2 = g6
		goto ey
	}
	cN = ec
	ed = g4
w:
	g7 = cN - aj
	ak = cN
	cO = base.B2i32(g7 <= 0)
	an = g7
	cP = ed
	goto bE
bF:
	if cO != 0 {
		a2 = cO
		a3 = aj
		a4 = W
		a5 = cP
		a6 = l
		goto b3
	}
	oj = *(*int32)(unsafe.Add(a, uint32(c)+152))
	aZ = oj
	goto bG
bH:
	g8 = 0
	ol = m.G1
	if ol == 2 {
		goto ez
	}
	cQ = aZ
	ha = g8
eA:
	os = m.G1
	if os != 0 {
		goto eB
	}
	ee = 0
eC:
	ot = m.G1
	ou = m.G1
	if ou == 2 {
		goto eD
	}
	hb = g8
eE:
	if base.B2i32(ot == 0)|base.B2i32(hb == 0) != 0 {
		goto eF
	}
	ef = cQ
eG:
	oD = m.G1
	if oD == 0 {
		goto eH
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	oP = m.G1
	if oP == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = ah
		A = ak
		B = d
		C = aZ
		D = aj
		E = an
		F = c
		G = W
		H = cP
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = l
		R = U
		S = s
		T = 18
		goto a
	}
	as = he
	goto bI
eI:
	oG = m.G2
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	*(*int32)(unsafe.Add(a, uint32(oH))) = 0
	oI = m.G2
	oJ = m.G2
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	*(*int32)(unsafe.Add(a, uint32(oI))) = oK + 4
	oL = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(oL)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = cQ
	*(*int32)(unsafe.Add(a, uint32(hd)+4)) = ee
	oM = m.G2
	oN = m.G2
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	*(*int32)(unsafe.Add(a, uint32(oM))) = oO + 8
	he = 0
	goto x
ez:
	om = m.G2
	on = m.G2
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	*(*int32)(unsafe.Add(a, uint32(om))) = oo - 8
	op = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(op)))
	oq = *(*int32)(unsafe.Add(a, uint32(g9)))
	or = *(*int32)(unsafe.Add(a, uint32(g9)+4))
	cQ = oq
	ha = or
	goto eA
eB:
	ee = ha
	goto eC
eD:
	ov = m.G2
	ow = m.G2
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	*(*int32)(unsafe.Add(a, uint32(ov))) = ox - 4
	oy = m.G2
	oz = *(*int32)(unsafe.Add(a, uint32(oy)))
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	hb = oA
	goto eE
eF:
	m.StepsLeft = b - 1
	oB = Fn4607(m, cQ)
	a = m.M
	b = m.StepsLeft
	oC = m.G1
	if oC == 1 {
		goto eI
	}
	ef = oB
	goto eG
eH:
	if ef < 0 {
		eg = ee
		goto y
	}
	hc = ef & 16777215
	oE = *(*int32)(unsafe.Add(a, _consts[71]))
	if oE <= hc {
		eg = 0
		goto y
	}
	oF = *(*int32)(unsafe.Add(a, uint32(hc<<4)+uint32(_consts[72])))
	eg = oF
y:
	he = eg
	goto x
bJ:
	hf = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = hf
	cR = hf
	goto bK
bL:
	hg = 0
	oS = m.G1
	if oS == 2 {
		goto eJ
	}
	cS = cR
	ei = hg
	cT = an
eK:
	o0 = m.G1
	if o0 == 2 {
		goto eL
	}
	ej = hg
eM:
	o7 = m.G1
	hh = 0
	if base.B2i32(o7 == hh)|base.B2i32(ej == hh) != 0 {
		goto eN
	}
	cU = cT
eO:
	pa = m.G1
	if base.B2i32(pa == 0)|base.B2i32(ej == 1) != 0 {
		goto eP
	}
eQ:
	pc = m.G1
	if pc == 0 {
		goto eR
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	pm = m.G1
	if pm == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = ah
		A = ak
		B = d
		C = aZ
		D = cR
		E = an
		F = c
		G = W
		H = as
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = l
		R = U
		S = s
		T = 19
		goto a
	}
	aD = hl
	goto bM
eJ:
	oT = m.G2
	oU = m.G2
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	*(*int32)(unsafe.Add(a, uint32(oT))) = oV - 12
	oW = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(oW)))
	oX = *(*int32)(unsafe.Add(a, uint32(eh)))
	oY = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	oZ = *(*int32)(unsafe.Add(a, uint32(eh)+8))
	cS = oX
	ei = oY
	cT = oZ
	goto eK
A:
	pd = m.G2
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	*(*int32)(unsafe.Add(a, uint32(pe))) = hk
	pf = m.G2
	pg = m.G2
	ph = *(*int32)(unsafe.Add(a, uint32(pg)))
	*(*int32)(unsafe.Add(a, uint32(pf))) = ph + 4
	pi = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(pi)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = cS
	*(*int32)(unsafe.Add(a, uint32(ek)+4)) = ei
	*(*int32)(unsafe.Add(a, uint32(ek)+8)) = hj
	pj = m.G2
	pk = m.G2
	pl = *(*int32)(unsafe.Add(a, uint32(pk)))
	*(*int32)(unsafe.Add(a, uint32(pj))) = pl + 12
	hl = 0
	goto z
eL:
	o1 = m.G2
	o2 = m.G2
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	*(*int32)(unsafe.Add(a, uint32(o1))) = o3 - 4
	o4 = m.G2
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)))
	ej = o6
	goto eM
eN:
	m.StepsLeft = b - 1
	o8 = Fn9639(m, cS, ei, cT)
	a = m.M
	b = m.StepsLeft
	o9 = m.G1
	if o9 == 1 {
		hj = cT
		hk = 0
		goto A
	}
	cU = o8
	goto eO
eP:
	m.StepsLeft = b - 1
	Fn9619(m, cU, cS)
	a = m.M
	b = m.StepsLeft
	hi = 1
	pb = m.G1
	if pb == hi {
		hj = cU
		hk = hi
		goto A
	}
	goto eQ
eR:
	hl = cU
	goto z
bN:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = aD
	po = *(*int32)(unsafe.Add(a, uint32(e)))
	aN = po
	goto bO
bP:
	m.StepsLeft = b - 1
	pq = Fn4642(m, aN, aD)
	a = m.M
	b = m.StepsLeft
	pr = m.G1
	if pr == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = ah
		A = ak
		B = d
		C = aZ
		D = aD
		E = an
		F = c
		G = aN
		H = as
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = l
		R = U
		S = s
		T = 20
		goto a
	}
	a0 = pq
	goto bQ
bR:
	if a0 == 0 {
		goto eS
	}
	pt = *(*int32)(unsafe.Add(a, uint32(a0+68)))
	hm = pt & 16777215
eT:
	a1 = base.B2i32(hm != 2)
	goto bS
eS:
	hm = 0
	goto eT
bT:
	pv = m.G1
	if base.B2i32(pv == 0)|base.B2i32(X == 21) != 0 {
		goto eU
	}
	bH = a0
eV:
	py = m.G1
	pz = m.G1
	if pz != 0 {
		goto eW
	}
	cV = base.B2i32(bH != 2)
eX:
	if cV != 0 {
		goto eY
	}
	ho = 1
eZ:
	if ho != 0 {
		goto e0
	}
	cW = bH
e1:
	pD = m.G1
	if pD != 0 {
		goto e2
	}
	hq = 0
	if cW < hq {
		el = hq
		goto B
	}
	hr = cW & 16777215
	pE = *(*int32)(unsafe.Add(a, _consts[71]))
	if pE <= hr {
		el = 0
		goto B
	}
	pF = *(*int32)(unsafe.Add(a, uint32(hr<<4)+uint32(_consts[72])))
	el = pF
B:
	hs = el
e3:
	bI = hs
	ht = cV
	goto bU
eU:
	m.StepsLeft = b - 1
	pw = Fn4607(m, aN)
	a = m.M
	b = m.StepsLeft
	px = m.G1
	if px == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = ah
		A = ak
		B = d
		C = a0
		D = aD
		E = an
		F = c
		G = aN
		H = as
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = a1
		R = U
		S = s
		T = 21
		goto a
	}
	bH = pw
	goto eV
eW:
	cV = aN
	goto eX
eY:
	ho = py
	goto eZ
e0:
	pA = m.G1
	if base.B2i32(pA == 0)|base.B2i32(X == 22) != 0 {
		goto e4
	}
	hp = bH
e5:
	cW = hp
	goto e1
e4:
	m.StepsLeft = b - 1
	pB = Fn4607(m, aD)
	a = m.M
	b = m.StepsLeft
	pC = m.G1
	if pC == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = ah
		A = ak
		B = d
		C = bH
		D = aD
		E = an
		F = c
		G = cV
		H = as
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = a1
		R = U
		S = s
		T = 22
		goto a
	}
	hp = pB
	goto e5
e2:
	hs = cW
	goto e3
bV:
	pH = *(*int32)(unsafe.Add(a, uint32(c)+152))
	bJ = pH
	cX = base.B2i32(bI == as)
	goto bW
bX:
	hu = pI
	goto bY
bZ:
	pJ = m.G1
	if base.B2i32(pJ == 0)|base.B2i32(X == 23) != 0 {
		goto e6
	}
	eq = bJ
e7:
	qd = m.G1
	if qd == 0 {
		goto e8
	}
e9:
	er = eq
	goto b0
e6:
	pK = m.G1
	if pK == 2 {
		goto fa
	}
	cY = bJ
	en = as
	eo = bI
fb:
	pS = m.G1
	pT = m.G1
	if pT == 2 {
		goto fc
	}
	hv = 0
fd:
	if base.B2i32(pS == 0)|base.B2i32(hv == 0) != 0 {
		goto fe
	}
	hx = cY
ff:
	p2 = m.G1
	if p2 == 0 {
		goto fg
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	qc = m.G1
	if qc == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = ah
		A = ak
		B = d
		C = bI
		D = bJ
		E = an
		F = c
		G = cX
		H = as
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = a1
		R = U
		S = s
		T = 23
		goto a
	}
	eq = hy
	goto e7
fa:
	pL = m.G2
	pM = m.G2
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	*(*int32)(unsafe.Add(a, uint32(pL))) = pN - 12
	pO = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(pO)))
	pP = *(*int32)(unsafe.Add(a, uint32(em)))
	pQ = *(*int32)(unsafe.Add(a, uint32(em)+4))
	pR = *(*int32)(unsafe.Add(a, uint32(em)+8))
	cY = pP
	en = pQ
	eo = pR
	goto fb
fh:
	p3 = m.G2
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)))
	*(*int32)(unsafe.Add(a, uint32(p4))) = hw
	p5 = m.G2
	p6 = m.G2
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)))
	*(*int32)(unsafe.Add(a, uint32(p5))) = p7 + 4
	p8 = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(p8)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = cY
	*(*int32)(unsafe.Add(a, uint32(ep)+4)) = en
	*(*int32)(unsafe.Add(a, uint32(ep)+8)) = eo
	p9 = m.G2
	qa = m.G2
	qb = *(*int32)(unsafe.Add(a, uint32(qa)))
	*(*int32)(unsafe.Add(a, uint32(p9))) = qb + 12
	hy = 0
	goto C
fc:
	pU = m.G2
	pV = m.G2
	pW = *(*int32)(unsafe.Add(a, uint32(pV)))
	*(*int32)(unsafe.Add(a, uint32(pU))) = pW - 4
	pX = m.G2
	pY = *(*int32)(unsafe.Add(a, uint32(pX)))
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)))
	hv = pZ
	goto fd
fe:
	hw = 0
	m.StepsLeft = b - 1
	p0 = Fn9557(m, cY, en, eo, hw, 2)
	a = m.M
	b = m.StepsLeft
	p1 = m.G1
	if p1 == 1 {
		goto fh
	}
	hx = p0
	goto ff
fg:
	hy = hx
	goto C
e8:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = eq
	goto e9
b1:
	*(*int32)(unsafe.Add(a, uint32(e))) = er
	*(*int32)(unsafe.Add(a, uint32(i))) = an
	goto b2
b4:
	qg = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	cZ = base.B2i32(qg == 0)
	a7 = -1
	goto b5
b6:
	m.StepsLeft = b - 1
	qi = Fn5617(m, i, e, ak, d, j, k, cZ)
	a = m.M
	b = m.StepsLeft
	qj = m.G1
	if qj == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = cZ
		A = ak
		B = d
		C = a2
		D = a3
		E = a7
		F = c
		G = a4
		H = a5
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = a6
		R = U
		S = s
		T = 24
		goto a
	}
	a8 = qi
	goto b7
b8:
	if a8 != 0 {
		hK = ak
		c2 = a7
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 152
	ql = *(*int32)(unsafe.Add(a, uint32(e)))
	c0 = ql
	goto b9
ca:
	hz = 0
	qn = m.G1
	if qn == 2 {
		goto fi
	}
	aO = c0
	hB = hz
fj:
	qu = m.G1
	if qu == 2 {
		goto fk
	}
	hC = hz
fl:
	qB = m.G1
	if qB == 0 {
		goto fm
	}
	es = hB
fn:
	qD = m.G1
	if qD == 0 {
		goto fo
	}
	et = es
fp:
	qF = m.G1
	hD = 0
	if base.B2i32(qF == hD)|base.B2i32(hC == hD) != 0 {
		goto fq
	}
	hF = aO
fr:
	hG = hF
fs:
	qI = m.G1
	if qI == 0 {
		goto ft
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	qS = m.G1
	if qS == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = a8
		A = c0
		B = d
		C = a2
		D = a3
		E = a7
		F = c
		G = a4
		H = a5
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = a6
		R = U
		S = s
		T = 25
		goto a
	}
	c1 = hI
	goto cb
fi:
	qo = m.G2
	qp = m.G2
	qq = *(*int32)(unsafe.Add(a, uint32(qp)))
	*(*int32)(unsafe.Add(a, uint32(qo))) = qq - 8
	qr = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(qr)))
	qs = *(*int32)(unsafe.Add(a, uint32(hA)))
	qt = *(*int32)(unsafe.Add(a, uint32(hA)+4))
	aO = qs
	hB = qt
	goto fj
fu:
	qJ = m.G2
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)))
	*(*int32)(unsafe.Add(a, uint32(qK))) = 0
	qL = m.G2
	qM = m.G2
	qN = *(*int32)(unsafe.Add(a, uint32(qM)))
	*(*int32)(unsafe.Add(a, uint32(qL))) = qN + 4
	qO = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(qO)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = aO
	*(*int32)(unsafe.Add(a, uint32(hH)+4)) = et
	qP = m.G2
	qQ = m.G2
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	*(*int32)(unsafe.Add(a, uint32(qP))) = qR + 8
	hI = 0
	goto D
fk:
	qv = m.G2
	qw = m.G2
	qx = *(*int32)(unsafe.Add(a, uint32(qw)))
	*(*int32)(unsafe.Add(a, uint32(qv))) = qx - 4
	qy = m.G2
	qz = *(*int32)(unsafe.Add(a, uint32(qy)))
	qA = *(*int32)(unsafe.Add(a, uint32(qz)))
	hC = qA
	goto fl
fm:
	qC = *(*int32)(unsafe.Add(a, uint32(aO)))
	es = base.B2i32(qC&18432 == 2048)
	goto fn
fo:
	if es != 0 {
		hG = aO
		goto fs
	}
	m.StepsLeft = b - 1
	qE = Fn7625(m, aO)
	a = m.M
	b = m.StepsLeft
	et = qE
	goto fp
fq:
	hE = 1
	m.StepsLeft = b - 1
	qG = Fn9528(m, et, aO, hE)
	a = m.M
	b = m.StepsLeft
	qH = m.G1
	if qH == hE {
		goto fu
	}
	hF = qG
	goto fr
ft:
	hI = hG
	goto D
cc:
	m.StepsLeft = b - 1
	qU = Fn6036(m, j, d, c1)
	a = m.M
	b = m.StepsLeft
	qV = m.G1
	if qV == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = a8
		A = c1
		B = d
		C = a2
		D = a3
		E = a7
		F = c
		G = a4
		H = a5
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = a6
		R = U
		S = s
		T = 26
		goto a
	}
	goto cd
ce:
	hJ = a7
	goto cf
ch:
	at = base.B2i32(a8 != 0)
	a9 = d
	ba = a2
	bb = a3
	bc = c2
	bd = a4
	be = a5
	aQ = c2
	bf = a6
	goto b
cj:
	hL = 0
	qZ = m.G1
	if qZ == 2 {
		goto fv
	}
	aP = d
	hN = hL
fw:
	q6 = m.G1
	if q6 == 2 {
		goto fx
	}
	hO = hL
fy:
	rd = m.G1
	if rd == 0 {
		goto fz
	}
	ev = hN
fA:
	rf = m.G1
	if rf == 0 {
		goto fB
	}
	ew = ev
fC:
	rh = m.G1
	hP = 0
	if base.B2i32(rh == hP)|base.B2i32(hO == hP) != 0 {
		goto fD
	}
	hR = aP
fE:
	hS = hR
fF:
	rk = m.G1
	if rk == 0 {
		goto fG
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	ru = m.G1
	if ru == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = eu
		A = c3
		B = d
		C = c4
		D = c5
		E = c6
		F = c
		G = c7
		H = c8
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = c9
		R = U
		S = s
		T = 27
		goto a
	}
	bK = hU
	goto ck
fv:
	q0 = m.G2
	q1 = m.G2
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)))
	*(*int32)(unsafe.Add(a, uint32(q0))) = q2 - 8
	q3 = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(q3)))
	q4 = *(*int32)(unsafe.Add(a, uint32(hM)))
	q5 = *(*int32)(unsafe.Add(a, uint32(hM)+4))
	aP = q4
	hN = q5
	goto fw
fH:
	rl = m.G2
	rm = *(*int32)(unsafe.Add(a, uint32(rl)))
	*(*int32)(unsafe.Add(a, uint32(rm))) = 0
	rn = m.G2
	ro = m.G2
	rp = *(*int32)(unsafe.Add(a, uint32(ro)))
	*(*int32)(unsafe.Add(a, uint32(rn))) = rp + 4
	rq = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(rq)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = aP
	*(*int32)(unsafe.Add(a, uint32(hT)+4)) = ew
	rr = m.G2
	rs = m.G2
	rt = *(*int32)(unsafe.Add(a, uint32(rs)))
	*(*int32)(unsafe.Add(a, uint32(rr))) = rt + 8
	hU = 0
	goto E
fx:
	q7 = m.G2
	q8 = m.G2
	q9 = *(*int32)(unsafe.Add(a, uint32(q8)))
	*(*int32)(unsafe.Add(a, uint32(q7))) = q9 - 4
	ra = m.G2
	rb = *(*int32)(unsafe.Add(a, uint32(ra)))
	rc = *(*int32)(unsafe.Add(a, uint32(rb)))
	hO = rc
	goto fy
fz:
	re = *(*int32)(unsafe.Add(a, uint32(aP)))
	ev = base.B2i32(re&18432 == 2048)
	goto fA
fB:
	if ev != 0 {
		hS = aP
		goto fF
	}
	m.StepsLeft = b - 1
	rg = Fn7625(m, aP)
	a = m.M
	b = m.StepsLeft
	ew = rg
	goto fC
fD:
	hQ = 1
	m.StepsLeft = b - 1
	ri = Fn9528(m, ew, aP, hQ)
	a = m.M
	b = m.StepsLeft
	rj = m.G1
	if rj == hQ {
		goto fH
	}
	hR = ri
	goto fE
fG:
	hU = hS
	goto E
cl:
	m.StepsLeft = b - 1
	rw = Fn6036(m, j, bK, bK)
	a = m.M
	b = m.StepsLeft
	rx = m.G1
	if rx == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = bK
		A = c3
		B = d
		C = c4
		D = c5
		E = c6
		F = c
		G = c7
		H = c8
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = c9
		R = U
		S = s
		T = 28
		goto a
	}
	hV = rw
	goto cm
cn:
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	goto co
cp:
	at = 0
	a9 = bL
	ba = bM
	bb = bN
	bc = bO
	bd = bP
	be = bQ
	aQ = h
	bf = bR
	goto b
cq:
	rB = m.G1
	if rB == 2 {
		goto fI
	}
	dj = 25298756
	ez = 44
	eA = bS
fJ:
	rJ = m.G1
	if rJ == 2 {
		goto fK
	}
	eB = 0
fL:
	rQ = m.G1
	hW = 0
	if base.B2i32(rQ == hW)|base.B2i32(eB == hW) != 0 {
		goto fM
	}
	eC = dj
fN:
	rT = m.G1
	if base.B2i32(rT == 0)|base.B2i32(eB == 1) != 0 {
		goto fO
	}
fP:
	rV = m.G1
	if rV == 0 {
		goto fQ
	}
fR:
	r5 = m.G1
	if r5 == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = dc
		A = ex
		B = bS
		C = dd
		D = de
		E = df
		F = c
		G = dg
		H = dh
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = di
		R = U
		S = s
		T = 29
		goto a
	}
	goto cr
fI:
	rC = m.G2
	rD = m.G2
	rE = *(*int32)(unsafe.Add(a, uint32(rD)))
	*(*int32)(unsafe.Add(a, uint32(rC))) = rE - 12
	rF = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(rF)))
	rG = *(*int32)(unsafe.Add(a, uint32(ey)))
	rH = *(*int32)(unsafe.Add(a, uint32(ey)+4))
	rI = *(*int32)(unsafe.Add(a, uint32(ey)+8))
	dj = rG
	ez = rH
	eA = rI
	goto fJ
F:
	rW = m.G2
	rX = *(*int32)(unsafe.Add(a, uint32(rW)))
	*(*int32)(unsafe.Add(a, uint32(rX))) = hZ
	rY = m.G2
	rZ = m.G2
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)))
	*(*int32)(unsafe.Add(a, uint32(rY))) = r0 + 4
	r1 = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(r1)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = hY
	*(*int32)(unsafe.Add(a, uint32(eD)+4)) = ez
	*(*int32)(unsafe.Add(a, uint32(eD)+8)) = eA
	r2 = m.G2
	r3 = m.G2
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)))
	*(*int32)(unsafe.Add(a, uint32(r2))) = r4 + 12
	goto fR
fK:
	rK = m.G2
	rL = m.G2
	rM = *(*int32)(unsafe.Add(a, uint32(rL)))
	*(*int32)(unsafe.Add(a, uint32(rK))) = rM - 4
	rN = m.G2
	rO = *(*int32)(unsafe.Add(a, uint32(rN)))
	rP = *(*int32)(unsafe.Add(a, uint32(rO)))
	eB = rP
	goto fL
fM:
	m.StepsLeft = b - 1
	rR = Fn5218(m, dj, ez, eA)
	a = m.M
	b = m.StepsLeft
	rS = m.G1
	if rS == 1 {
		hY = dj
		hZ = 0
		goto F
	}
	eC = rR
	goto fN
fO:
	m.StepsLeft = b - 1
	Fn5256(m, eC)
	a = m.M
	b = m.StepsLeft
	hX = 1
	rU = m.G1
	if rU == hX {
		hY = eC
		hZ = hX
		goto F
	}
	goto fP
fQ:
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	h0 = 1
	h1 = -1
	goto cu
cv:
	r9 = base.B2i32(at == 0)
	if at == 0 {
		bo = V
		fk = at
		fl = r9
		fm = a9
		cf = ba
		ao = bb
		dv = bc
		au = bd
		av = be
		fn = n
		h = aQ
		l = bf
		goto W
	}
	goto cw
cx:
	if at == 5 {
		dk = n
		goto h
	}
	h2 = aQ
	goto cy
cz:
	m.G0 = c + 160
	m.StepsLeft = b
	return dk
}
func Fn7006(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ak, gw, gx, gy, gz, gA, C, gB, gC, gD, gE, gF, gG, gH, gI, gJ int32
	var gK, gL, gM, c, s, d, W, al, z, aa, dU, v, dV, t, u, gN int32
	var gO, gP, gQ, gR, gS, gT, e, gU, gV, dW, A, w, gW, gX, gY, aZ int32
	var gZ, g0, J, D, g1, g2, dX, co, g3, g4, g5, g6, g7, cp, g8, g9 int32
	var ha, am, dY, dZ, hb, hc, hd, he, hf, hg, hh, cq, hi, hj, hk, a0 int32
	var cr, hl, d0, d1, hm, hn, aC, ho, hp, hq, d2, d3, hr, hs, d4, ht int32
	var d5, d6, hu, d7, d8, hv, hw, hx, hy, hz, hA, cs, hB, hC, hD, d9 int32
	var hE, ct, hF, cu, hG, hH, hI, hJ, hK, hL, ea, hM, a1, hN, hO, hP int32
	var hQ, hR, hS, hT, eb, hU, hV, ec, cv, hW, ed, hX, hY, ee, hZ, h0 int32
	var h1, h2, h3, h4, h5, ef, h6, h7, h8, eg, eh, h9, a2, ia, a3, cw int32
	var ei, a4, ib, ic, ej, ek, cx, a5, id, el, ie, ig, ih, ii, ij, em int32
	var ik, cy, il, im, in, io, ip, iq, ir, cz, is, en, it, iu, a6, iv int32
	var iw, eo, ix, ep, iy, eq, er, iz, iA, iB, iC, iD, iE, es, iF, iG int32
	var iH, et, iI, cA, iJ, eu, cB, iK, cC, a7, iL, cD, iM, iN, iO, iP int32
	var iQ, cE, iR, iS, iT, cF, ev, ew, iU, iV, iW, iX, iY, iZ, i0, ex int32
	var i1, cG, i2, i3, i4, a8, cH, cI, i5, ey, i6, i7, a9, i8, i9, ja int32
	var jb, jc, jd, je, jf, cJ, jg, jh, ji, cK, jj, cL, jk, cM, ba, jl int32
	var jm, jn, jo, jp, jq, jr, js, cN, jt, ju, jv, jw, jx, jy, jz, ez int32
	var jA, cO, eA, bb, jB, eB, jC, jD, eC, jE, jF, jG, jH, jI, jJ, eD int32
	var jK, jL, jM, jN, jO, cP, jP, cQ, jQ, cR, cS, jR, cT, jS, jT, jU int32
	var jV, jW, cU, jX, jY, jZ, cV, eE, eF, j0, j1, j2, j3, j4, j5, j6 int32
	var cW, j7, cX, j8, j9, ka, bc, bd, cY, kb, eG, kc, kd, aD, ke, kf int32
	var kg, eH, eI, kh, ki, eJ, kj, kk, eK, eL, kl, km, kn, ko, kp, kq int32
	var cZ, kr, ks, kt, eM, ku, eN, P, an, kv, eO, eP, c0, c1, kw, eQ int32
	var eR, kx, eS, x, aE, ky, eT, ab, Q, be, kz, kA, kB, X, kC, eU int32
	var kD, kE, kF, eV, kG, kH, c2, c3, kI, kJ, ao, R, S, T, kK, kL int32
	var aF, kM, eW, kN, c4, kO, kP, kQ, kR, kS, c5, kT, kU, kV, c6, eX int32
	var eY, kW, kX, kY, kZ, k0, k1, k2, c7, k3, c8, k4, k5, k6, bf, bg int32
	var c9, k7, eZ, k8, k9, aG, la, lb, lc, e0, e1, ld, le, e2, lf, lg int32
	var e3, e4, lh, li, lj, lk, ll, lm, da, ln, lo, lp, e5, lq, bh, lr int32
	var ls, lt, lu, lv, lw, lx, ly, bi, lz, lA, lB, lC, lD, lE, lF, lG int32
	var e6, lH, lI, lJ, lK, lL, lM, lN, e7, lO, lP, lQ, lR, lS, e8, lT int32
	var G, lU, lV, lW, bj, bk, bl, lX, e9, lY, lZ, aH, l7, bm, fa, aI int32
	var bn, l8, db, bo, bp, bq, br, l9, ma, mb, dc, fb, dd, de, df, mc int32
	var bs, md, me, mf, bt, mg, mh, fc, bu, bv, bw, bx, by, mi, fd, mj int32
	var mk, ap, aq, bz, bA, bB, ml, fe, mm, mn, aJ, mo, ff, dg, fg, mp int32
	var mq, Y, bC, bD, dh, mr, fh, ms, mt, aK, mu, fi, fj, fk, mv, mw int32
	var bE, bF, bG, di, dj, mx, fl, my, mz, aL, mA, fm, fn, mB, K, E int32
	var ac, dk, ad, fo, fp, mC, mD, fq, mE, bH, bI, bJ, mF, fr, mG, mH int32
	var aM, mI, fs, ft, dl, fu, mJ, ar, bK, bL, as, mK, mL, fv, mM, mN int32
	var fw, bM, mO, fx, mP, mQ, at, mR, fy, fz, dm, fA, bN, mS, mT, mU int32
	var bO, mV, mW, fB, fC, fD, fE, dn, mX, mY, mZ, bP, bQ, bR, m0, fF int32
	var m1, m2, au, m3, fG, fH, do, fI, L, H, dp, dq, bS, bT, bU, aN int32
	var aO, m4, bV, fJ, m5, m6, fK, bW, aP, dr, m7, m8, m9, I, na, nb int32
	var fL, fM, fN, ds, nc, fO, dt, du, dv, nd, ne, nf, dw, ng, fP, fQ int32
	var ae, aQ, fR, aR, fS, fT, nh, ni, fU, nj, av, bX, bY, nk, fV, nl int32
	var nm, aw, nn, fW, fX, dx, fY, bZ, b0, b1, no, np, nq, b2, nr, N int32
	var U, V, ax, fZ, ay, b3, aS, aT, aU, ns, b4, nt, f0, nu, nv, nw int32
	var f1, nx, ny, f2, b5, b6, nz, f3, nA, nB, az, nC, f4, f5, dy, b7 int32
	var dz, nD, nE, nF, b8, nG, nH, f6, dA, dB, b9, dC, dD, dE, dF, dG int32
	var dH, dI, nI, f7, f8, f9, ga, aV, ca, aW, dJ, gb, cb, cc, cd, gc int32
	var gd, nJ, ge, nK, gf, gg, ce, cf, cg, ch, nL, gh, nM, nN, aX, nO int32
	var dK, dL, nP, gi, nQ, ci, cj, dM, gj, nR, gk, nS, nT, ck, nU, gl int32
	var gm, nV, Z, nW, f, g, h, i, j, k, l, n, o, p, q, nX int32
	var nY, nZ, n0, n1, n2, F, n3, n4, n5 int32
	var n6, y, n7, gn, gp, gq, dN, aA, gr, cl, af, aY, n8, dO, dP, cm float64
	var cn, dQ, ag, dR, gs, O, B, ah, ai, aB, dS, dT, r float64
	var aj, gt, gu, gv int64
	_, _ = ki, le
	ak = 0
	gw = m.G1
	if gw == 2 {
		goto v
	}
	c = l0
	s = l1
	d = l2
	W = l3
	al = l4
	z = l5
	aa = l6
	dU = ak
	v = ak
	dV = ak
	t = ak
	u = ak
	y = float64(0)
w:
	gN = m.G1
	if gN == 2 {
		goto x
	}
	e = ak
y:
	gU = m.G1
	if gU == 0 {
		goto z
	}
	A = dU
	w = dV
A:
	gW = m.G1
	if gW == 0 {
		goto B
	}
C:
	gX = m.G1
	if gX == 0 {
		goto D
	}
	aZ = al
E:
	gZ = m.G1
	if gZ == 0 {
		goto F
	}
	J = aZ
	D = aa
G:
	g1 = m.G1
	if g1 == 0 {
		goto H
	}
I:
	g2 = m.G1
	dX = 0
	if base.B2i32(g2 == dX)|base.B2i32(e == dX) != 0 {
		goto J
	}
	ct = J
K:
	hF = m.G1
	if hF == 0 {
		P = ct
		an = D
		ag = y
		goto c
	}
	cu = ct
L:
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(e == 1) != 0 {
		goto M
	}
	a2 = cu
N:
	ia = m.G1
	if ia == 0 {
		goto O
	}
	cx = a2
	a5 = D
	aY = y
P:
	id = m.G1
	if base.B2i32(id == 0)|base.B2i32(e == 2) != 0 {
		goto Q
	}
	cA = cx
R:
	iJ = m.G1
	if iJ == 0 {
		P = cA
		an = a5
		ag = aY
		goto c
	}
	eu = cA
	cB = a5
	dP = aY
S:
	iK = m.G1
	if iK == 0 {
		goto T
	}
	cC = eu
	a7 = cB
	cm = dP
U:
	iL = m.G1
	if base.B2i32(iL == 0)|base.B2i32(e == 3) != 0 {
		goto V
	}
	cL = cC
W:
	jk = m.G1
	if jk == 0 {
		P = cL
		an = a7
		ag = cm
		goto c
	}
	cM = cL
	ba = a7
	cn = cm
X:
	jl = m.G1
	if base.B2i32(jl == 0)|base.B2i32(e == 4) != 0 {
		goto Y
	}
	cQ = cM
Z:
	jQ = m.G1
	if jQ == 0 {
		P = cQ
		an = ba
		ag = cn
		goto c
	}
	cR = cQ
	cS = ba
	dQ = cn
aa:
	jR = m.G1
	if base.B2i32(jR == 0)|base.B2i32(e == 5) != 0 {
		goto ab
	}
	eN = cR
ac:
	P = eN
	an = cS
	ag = dQ
c:
	kv = m.G1
	if kv == 0 {
		goto ad
	}
	eP = an
ae:
	c0 = P
	c1 = eP
	dR = ag
af:
	kw = m.G1
	if kw == 0 {
		goto ag
	}
	eQ = c0
	eR = c1
	gs = dR
ah:
	kx = m.G1
	if kx != 0 {
		goto ai
	}
	eS = 6
aj:
	x = eS
	aE = eR
	O = gs
e:
	ky = m.G1
	if ky == 0 {
		goto ak
	}
	ab = z
	Q = aE
	be = A
al:
	kz = m.G1
	if base.B2i32(kz == 0)|base.B2i32(e == 6) != 0 {
		goto am
	}
	X = be
an:
	kC = m.G1
	if X != 0 {
		goto ao
	}
	eU = 1
ap:
	if eU == 0 {
		ao = x
		R = ab
		S = Q
		T = X
		B = O
		goto d
	}
	kD = m.G1
	if base.B2i32(kD == 0)|base.B2i32(e == 7) != 0 {
		goto aq
	}
	eV = ab
ar:
	kG = m.G1
	if kG == 0 {
		goto as
	}
	c3 = eV
at:
	kI = m.G1
	if base.B2i32(kI == 0)|base.B2i32(e == 8) != 0 {
		goto au
	}
av:
	ao = x
	R = c3
	S = Q
	T = X
	B = O
d:
	kK = m.G1
	if kK == 0 {
		goto aw
	}
	aF = ao
ax:
	kM = m.G1
	if aF != 0 {
		goto ay
	}
	eW = 1
az:
	if eW != 0 {
		goto aA
	}
	dc = aF
	fb = R
	dd = S
	de = T
	df = v
aB:
	mc = m.G1
	if mc != 0 {
		goto aC
	}
	bs = 0
aD:
	md = m.G1
	if base.B2i32(md == 0)|base.B2i32(e == 13) != 0 {
		goto aE
	}
	bt = dc
aF:
	mg = m.G1
	if mg == 0 {
		goto aG
	}
	fc = bt
aH:
	bu = fc
	bv = bs
	bw = dd
	bx = de
	by = df
f:
	mi = m.G1
	if mi == 0 {
		goto aI
	}
	ap = bu
	aq = bv
	bz = bw
	bA = bx
	bB = by
aJ:
	ml = m.G1
	if base.B2i32(ml == 0)|base.B2i32(e == 14) != 0 {
		goto aK
	}
	aJ = bz
aL:
	mo = m.G1
	if mo == 0 {
		goto aM
	}
	Y = s
	bC = aJ
	bD = bA
	dh = bB
aN:
	mr = m.G1
	if base.B2i32(mr == 0)|base.B2i32(e == 15) != 0 {
		goto aO
	}
	aK = bC
aP:
	mu = m.G1
	if mu == 0 {
		goto aQ
	}
	bE = d
	bF = ap
	bG = aK
	di = bD
	dj = dh
aR:
	mx = m.G1
	if base.B2i32(mx == 0)|base.B2i32(e == 16) != 0 {
		goto aS
	}
	aL = bE
aT:
	mA = m.G1
	if mA == 0 {
		goto aU
	}
	K = Y
	E = aL
	ac = bF
	dk = aq
	ad = bG
	fo = di
	fp = dj
	ah = B
aV:
	mC = m.G1
	if mC == 0 {
		goto aW
	}
	bH = dk
	bI = fo
	bJ = fp
aX:
	mF = m.G1
	if base.B2i32(mF == 0)|base.B2i32(e == 17) != 0 {
		goto aY
	}
	aM = bI
aZ:
	mI = m.G1
	if mI == 0 {
		goto a0
	}
	ar = aM
	bK = bJ
	bL = t
	as = u
a1:
	mK = m.G1
	if mK == 0 {
		goto a2
	}
	bM = bH
a3:
	mO = m.G1
	if base.B2i32(mO == 0)|base.B2i32(e == 18) != 0 {
		goto a4
	}
	at = bM
a5:
	mR = m.G1
	if mR == 0 {
		goto a6
	}
	bN = at
a7:
	mS = m.G1
	if base.B2i32(mS == 0)|base.B2i32(e == 19) != 0 {
		goto a8
	}
	bO = ar
a9:
	mV = m.G1
	if mV == 0 {
		goto ba
	}
	fB = bO
bb:
	fC = bN
	fD = fB
	fE = bK
	dn = bL
bc:
	mX = m.G1
	if mX == 0 {
		goto bd
	}
	bP = fC
	bQ = fD
	bR = fE
be:
	m0 = m.G1
	if base.B2i32(m0 == 0)|base.B2i32(e == 20) != 0 {
		goto bf
	}
	au = bP
bg:
	m3 = m.G1
	if m3 == 0 {
		goto bh
	}
	L = K
	H = E
	dp = ac
	dq = au
	bS = ad
	bT = bQ
	bU = bR
	aN = dn
	aO = as
	ai = ah
bi:
	m4 = m.G1
	if m4 == 0 {
		goto bj
	}
	bW = dp
	aP = dq
	dr = bS
bk:
	m7 = m.G1
	if base.B2i32(m7 == 0)|base.B2i32(e == 21) != 0 {
		goto bl
	}
	I = bW
bm:
	na = m.G1
	if na == 0 {
		goto bn
	}
	dt = dr
	du = bT
	dv = bU
bo:
	nd = m.G1
	if base.B2i32(nd == 0)|base.B2i32(e == 22) != 0 {
		goto bp
	}
	dw = c
bq:
	ng = m.G1
	if ng == 0 {
		goto br
	}
	ae = dw
	aQ = I
	fR = aP
	aR = dt
	fS = du
	fT = dv
bs:
	nh = m.G1
	if nh == 0 {
		goto bt
	}
	av = fR
	bX = fS
	bY = fT
bu:
	nk = m.G1
	if base.B2i32(nk == 0)|base.B2i32(e == 23) != 0 {
		goto bv
	}
	aw = bX
bw:
	nn = m.G1
	if nn == 0 {
		goto bx
	}
	bZ = bY
	b0 = aN
	b1 = aO
by:
	no = m.G1
	if base.B2i32(no == 0)|base.B2i32(e == 24) != 0 {
		goto bz
	}
	b2 = aw
bA:
	nr = m.G1
	if nr == 0 {
		goto bB
	}
	N = ae
	U = L
	V = H
	ax = aQ
	fZ = av
	ay = aR
	b3 = b2
	aS = bZ
	aT = b0
	aU = b1
	aB = ai
bC:
	ns = m.G1
	if ns != 0 {
		goto bD
	}
	b4 = 0
bE:
	nt = m.G1
	if base.B2i32(nt == 0)|base.B2i32(e == 25) != 0 {
		goto bF
	}
bG:
	nv = m.G1
	if nv == 0 {
		goto bH
	}
	b5 = b4
	b6 = b3
bI:
	nz = m.G1
	if base.B2i32(nz == 0)|base.B2i32(e == 26) != 0 {
		goto bJ
	}
	az = b5
bK:
	nC = m.G1
	if nC == 0 {
		goto bL
	}
	b7 = az
	dz = b6
bM:
	nD = m.G1
	if base.B2i32(nD == 0)|base.B2i32(e == 27) != 0 {
		goto bN
	}
	b8 = dz
bO:
	nG = m.G1
	if nG == 0 {
		goto bP
	}
	f6 = b8
bQ:
	dA = N
	dB = U
	b9 = V
	dC = ax
	dD = b7
	dE = ay
	dF = f6
	dG = aS
	dH = aT
	dI = aU
	dS = aB
j:
	nI = m.G1
	if nI == 0 {
		goto bR
	}
	f8 = dD
	f9 = dF
	ga = dG
bS:
	aV = dA
	ca = dB
	aW = b9
	dJ = dC
	gb = f8
	cb = dE
	cc = f9
	cd = ga
	gc = dH
	gd = dI
	dT = dS
bT:
	nJ = m.G1
	if nJ == 0 {
		goto bU
	}
	ce = dJ
	cf = gb
	cg = gc
	ch = gd
bV:
	nL = m.G1
	if base.B2i32(nL == 0)|base.B2i32(e == 28) != 0 {
		goto bW
	}
	aX = ce
bX:
	nO = m.G1
	if nO == 0 {
		goto bY
	}
	ci = ca
	cj = aW
	dM = aX
	gj = cb
bZ:
	nR = m.G1
	if base.B2i32(nR == 0)|base.B2i32(e == 29) != 0 {
		goto b0
	}
	ck = cj
b1:
	nU = m.G1
	if nU == 0 {
		goto b2
	}
b3:
	Z = cf
b:
	nW = m.G1
	if nW == 0 {
		goto b4
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz - 56
	gA = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(gA)))
	gB = *(*int32)(unsafe.Add(a, uint32(C)))
	gC = *(*int32)(unsafe.Add(a, uint32(C)+8))
	gD = *(*int32)(unsafe.Add(a, uint32(C)+12))
	gE = *(*int32)(unsafe.Add(a, uint32(C)+16))
	gF = *(*int32)(unsafe.Add(a, uint32(C)+20))
	gG = *(*int32)(unsafe.Add(a, uint32(C)+24))
	gH = *(*int32)(unsafe.Add(a, uint32(C)+28))
	gI = *(*int32)(unsafe.Add(a, uint32(C)+32))
	gJ = *(*int32)(unsafe.Add(a, uint32(C)+36))
	gK = *(*int32)(unsafe.Add(a, uint32(C)+40))
	gL = *(*int32)(unsafe.Add(a, uint32(C)+44))
	n6 = *(*float64)(unsafe.Add(a, uint32(C)+48))
	gM = *(*int32)(unsafe.Add(a, uint32(C)+4))
	c = gB
	s = gM
	d = gC
	W = gD
	al = gE
	z = gF
	aa = gG
	dU = gH
	v = gI
	dV = gJ
	t = gK
	u = gL
	y = n6
	goto w
a:
	nX = m.G2
	nY = *(*int32)(unsafe.Add(a, uint32(nX)))
	*(*int32)(unsafe.Add(a, uint32(nY))) = q
	nZ = m.G2
	n0 = m.G2
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	*(*int32)(unsafe.Add(a, uint32(nZ))) = n1 + 4
	n2 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(n2)))
	*(*int32)(unsafe.Add(a, uint32(F))) = f
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(F)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(F)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(F)+44)) = p
	*(*float64)(unsafe.Add(a, uint32(F)+48)) = r
	n3 = m.G2
	n4 = m.G2
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	*(*int32)(unsafe.Add(a, uint32(n3))) = n5 + 56
	m.StepsLeft = b
	return 0
x:
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ - 4
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	e = gT
	goto y
z:
	gV = m.G0
	dW = gV - 112
	m.G0 = dW
	A = al - 1
	w = dW
	goto A
B:
	switch A - 1 {
	case 0:
	case 1:
		N = c
		U = s
		V = d
		ax = al
		fZ = z
		ay = aa
		b3 = A
		aS = v
		aT = t
		aU = u
		aB = y
		goto bC
	default:
		L = s
		H = d
		dp = al
		dq = z
		bS = aa
		bT = A
		bU = v
		aN = t
		aO = u
		ai = y
		goto bi
	}
	goto C
D:
	if aa != 0 {
		K = s
		E = d
		ac = al
		dk = z
		ad = aa
		fo = A
		fp = v
		ah = y
		goto aV
	}
	gY = *(*int32)(unsafe.Add(a, uint32(z)))
	aZ = base.B2i32(gY == 10)
	goto E
F:
	if aZ != 0 {
		ao = aZ
		R = z
		S = aa
		T = A
		B = y
		goto d
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(d)))
	J = 2
	D = int32(uint32(g0)>>8)&127 - 59
	goto G
H:
	switch D {
	case 0:
	case 1:
		cu = J
		goto L
	default:
		c0 = J
		c1 = D
		dR = y
		goto af
	case 4:
		cR = J
		cS = D
		dQ = y
		goto aa
	case 36:
		x = J
		aE = D
		O = y
		goto e
	case 37:
		eQ = J
		eR = D
		gs = y
		goto ah
	case 38:
		eu = J
		cB = D
		dP = y
		goto S
	case 42:
		cC = J
		a7 = D
		cm = y
		goto U
	case 50:
		cM = J
		ba = D
		cn = y
		goto X
	}
	goto I
J:
	co = 0
	g3 = m.G1
	if g3 == 2 {
		goto b5
	}
	am = d
	dY = co
	dZ = co
b6:
	hb = m.G1
	if hb == 2 {
		goto b7
	}
	cq = co
b8:
	hi = m.G1
	if hi == 0 {
		goto b9
	}
	a0 = dY
	cr = dZ
ca:
	hl = m.G1
	d0 = 0
	if base.B2i32(hl == d0)|base.B2i32(cq == d0) != 0 {
		goto cb
	}
	aC = a0
cc:
	ho = m.G1
	hp = m.G1
	if hp != 0 {
		goto cd
	}
	hq = *(*int32)(unsafe.Add(a, uint32(am+28)))
	d2 = base.B2i32(hq == 0)
ce:
	if d2 != 0 {
		goto cf
	}
	d3 = 1
cg:
	if d3 != 0 {
		goto ch
	}
	d6 = aC
ci:
	hu = m.G1
	if hu == 0 {
		goto cj
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	hE = m.G1
	if hE == 1 {
		f = c
		g = s
		h = d
		i = J
		j = z
		k = D
		l = A
		n = v
		o = t
		p = u
		r = y
		q = 0
		goto a
	}
	ct = d9
	goto K
b5:
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 - 12
	g7 = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(g7)))
	g8 = *(*int32)(unsafe.Add(a, uint32(cp)))
	g9 = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	ha = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	am = g8
	dY = ha
	dZ = g9
	goto b6
l:
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = d8
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz + 4
	hA = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = am
	*(*int32)(unsafe.Add(a, uint32(cs)+4)) = d7
	*(*int32)(unsafe.Add(a, uint32(cs)+8)) = cr
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD + 12
	d9 = 0
	goto k
b7:
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he - 4
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	cq = hh
	goto b8
b9:
	hj = *(*int32)(unsafe.Add(a, uint32(am+32)))
	hk = *(*int32)(unsafe.Add(a, uint32(am+24)))
	a0 = hk
	cr = hj
	goto ca
cb:
	d1 = 0
	m.StepsLeft = b - 1
	hm = Fn4253(m, a0, cr, d1)
	a = m.M
	b = m.StepsLeft
	hn = m.G1
	if hn == 1 {
		d7 = a0
		d8 = d1
		goto l
	}
	aC = hm
	goto cc
cd:
	d2 = am
	goto ce
cf:
	d3 = ho
	goto cg
ch:
	hr = m.G1
	if base.B2i32(hr == 0)|base.B2i32(cq == 1) != 0 {
		goto ck
	}
	d5 = aC
cl:
	d6 = d5
	goto ci
ck:
	m.StepsLeft = b - 1
	hs = Fn9158(m, aC)
	a = m.M
	b = m.StepsLeft
	d4 = 1
	ht = m.G1
	if ht == d4 {
		d7 = aC
		d8 = d4
		goto l
	}
	d5 = hs
	goto cl
cj:
	d9 = d6
	goto k
M:
	hH = m.G1
	if hH == 2 {
		goto cm
	}
	a1 = d
	gn = float64(0)
cn:
	hN = m.G1
	if hN == 2 {
		goto co
	}
	eb = 0
cp:
	hU = m.G1
	if hU == 0 {
		goto cq
	}
	cv = a1
	dN = gn
cr:
	hW = m.G1
	ed = 0
	if base.B2i32(hW == ed)|base.B2i32(eb == ed) != 0 {
		goto cs
	}
	ee = cv
ct:
	hZ = m.G1
	if hZ == 0 {
		goto cu
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	eh = 1
	h9 = m.G1
	if h9 == eh {
		f = c
		g = s
		h = d
		i = cu
		j = z
		k = D
		l = A
		n = v
		o = t
		p = u
		r = y
		q = eh
		goto a
	}
	a2 = eg
	goto N
cm:
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK - 12
	hL = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(hL)))
	hM = *(*int32)(unsafe.Add(a, uint32(ea)))
	n7 = *(*float64)(unsafe.Add(a, uint32(ea)+4))
	a1 = hM
	gn = n7
	goto cn
cv:
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = 0
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 + 4
	h5 = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = cv
	*(*float64)(unsafe.Add(a, uint32(ef)+4)) = dN
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 + 12
	eg = 0
	goto m
co:
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ - 4
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	eb = hT
	goto cp
cq:
	hV = *(*int32)(unsafe.Add(a, uint32(a1+24)))
	m.StepsLeft = b - 1
	gp = Fn10585(m, hV, 0)
	a = m.M
	b = m.StepsLeft
	ec = *(*int32)(unsafe.Add(a, uint32(a1+28)))
	if ec != 0 {
		goto cw
	}
	gq = gp
cx:
	cv = ec
	dN = gq
	goto cr
cw:
	gq = base.F64_neg(gp)
	goto cx
cs:
	m.StepsLeft = b - 1
	hX = Fn7437(m, dN)
	a = m.M
	b = m.StepsLeft
	hY = m.G1
	if hY == 1 {
		goto cv
	}
	ee = hX
	goto ct
cu:
	eg = ee
	goto m
O:
	aA = *(*float64)(unsafe.Add(a, uint32(a2+12)))
	a3 = w + 96
	aj = base.I64_reinterpret_f64(aA)
	cw = base.I32_wrap_i64(int64(uint64(aj)>>52)) & 2047
	ei = cw - 1023
	if 1075 <= uint32(cw) {
		goto cy
	}
	if uint32(cw) <= 1022 {
		goto cz
	}
	gt = base.I64_extend_i32_u(ei)
	if aj<<(uint(gt)%64)&4503599627370495 == 0 {
		goto cA
	}
	gu = int64(-4503599627370496) >> (uint(gt) % 64) & aj
	*(*int64)(unsafe.Add(a, uint32(a3))) = gu
	gr = base.F64_sub(aA, base.F64_reinterpret_i64(gu))
cB:
	cl = gr
g:
	a4 = base.F64_ne(cl, float64(0))
	if a4 != 0 {
		P = a2
		an = a4
		ag = y
		goto c
	}
	af = *(*float64)(unsafe.Add(a, uint32(w)+96))
	ib = base.B2i32(base.F64_lt(af, float64(1.073741824e+09)) == 0)
	if base.F64_lt(af, float64(1.073741824e+09)) == 0 {
		ek = ib
		goto n
	}
	ic = base.B2i32(base.F64_ge(af, float64(-1.073741824e+09)) == 0)
	if base.F64_ge(af, float64(-1.073741824e+09)) == 0 {
		ek = ic
		goto n
	}
	ej = 1
	x = base.I32_trunc_sat_f64_s(af)<<(uint(ej)%32) | ej
	aE = a4
	O = af
	goto e
cy:
	*(*float64)(unsafe.Add(a, uint32(a3))) = aA
	if base.B2i32(ei == 1024)&base.B2i32(aj&4503599627370495 != 0) != 0 {
		gr = aA
		goto cB
	}
	cl = base.F64_reinterpret_i64(aj & int64(-9223372036854775807-1))
	goto g
cz:
	*(*int64)(unsafe.Add(a, uint32(a3))) = aj & int64(-9223372036854775807-1)
	cl = aA
	goto g
cA:
	*(*float64)(unsafe.Add(a, uint32(a3))) = aA
	cl = base.F64_reinterpret_i64(aj & int64(-9223372036854775807-1))
	goto g
n:
	cx = ek
	a5 = a4
	aY = af
	goto P
Q:
	el = 0
	ie = m.G1
	if ie == 2 {
		goto cC
	}
	dO = aY
	cy = el
cD:
	il = m.G1
	if il == 2 {
		goto cE
	}
	cz = el
cF:
	is = m.G1
	en = 0
	if base.B2i32(is == en)|base.B2i32(cz == en) != 0 {
		goto cG
	}
	a6 = cy
cH:
	iv = m.G1
	if base.B2i32(iv == 0)|base.B2i32(cz == 1) != 0 {
		goto cI
	}
	ep = a6
cJ:
	iy = m.G1
	if iy == 0 {
		goto cK
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	iI = m.G1
	if iI == 1 {
		f = c
		g = s
		h = d
		i = cx
		j = z
		k = a5
		l = A
		n = v
		o = t
		p = u
		r = aY
		q = 2
		goto a
	}
	cA = et
	goto R
cC:
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii - 12
	ij = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(ij)))
	n8 = *(*float64)(unsafe.Add(a, uint32(em)))
	ik = *(*int32)(unsafe.Add(a, uint32(em)+8))
	dO = n8
	cy = ik
	goto cD
p:
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = er
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD + 4
	iE = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*float64)(unsafe.Add(a, uint32(es))) = dO
	*(*int32)(unsafe.Add(a, uint32(es)+8)) = eq
	iF = m.G2
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = iH + 12
	et = 0
	goto o
cE:
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io - 4
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	cz = ir
	goto cF
cG:
	m.StepsLeft = b - 1
	it = Fn4278(m, dO)
	a = m.M
	b = m.StepsLeft
	iu = m.G1
	if iu == 1 {
		eq = cy
		er = 0
		goto p
	}
	a6 = it
	goto cH
cI:
	m.StepsLeft = b - 1
	iw = Fn4239(m, a6)
	a = m.M
	b = m.StepsLeft
	eo = 1
	ix = m.G1
	if ix == eo {
		eq = a6
		er = eo
		goto p
	}
	ep = iw
	goto cJ
cK:
	et = ep
	goto o
T:
	x = 0
	aE = cB
	O = dP
	goto e
V:
	cD = 0
	iM = m.G1
	if iM == 2 {
		goto cL
	}
	cF = d
	ev = cD
	ew = cD
cM:
	iU = m.G1
	if iU == 2 {
		goto cN
	}
	ex = cD
cO:
	i1 = m.G1
	if i1 == 0 {
		goto cP
	}
	a8 = cF
	cH = ev
	cI = ew
cQ:
	i5 = m.G1
	ey = 0
	if base.B2i32(i5 == ey)|base.B2i32(ex == ey) != 0 {
		goto cR
	}
	a9 = a8
cS:
	i8 = m.G1
	if i8 == 0 {
		goto cT
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	jj = m.G1
	if jj == 1 {
		f = c
		g = s
		h = d
		i = cC
		j = z
		k = a7
		l = A
		n = v
		o = t
		p = u
		r = cm
		q = 3
		goto a
	}
	cL = cK
	goto W
cL:
	iN = m.G2
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iP - 12
	iQ = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(iQ)))
	iR = *(*int32)(unsafe.Add(a, uint32(cE)))
	iS = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	iT = *(*int32)(unsafe.Add(a, uint32(cE)+8))
	cF = iR
	ev = iT
	ew = iS
	goto cM
cU:
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = 0
	jc = m.G2
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = je + 4
	jf = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = a8
	*(*int32)(unsafe.Add(a, uint32(cJ)+4)) = cI
	*(*int32)(unsafe.Add(a, uint32(cJ)+8)) = cH
	jg = m.G2
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = ji + 12
	cK = 0
	goto h
cN:
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX - 4
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	ex = i0
	goto cO
cP:
	cG = *(*int32)(unsafe.Add(a, uint32(cF+24)))
	i2 = *(*int32)(unsafe.Add(a, uint32(cG+12)))
	i3 = *(*int32)(unsafe.Add(a, uint32(cG+8)))
	i4 = *(*int32)(unsafe.Add(a, uint32(cG+4)))
	a8 = i4
	cH = i3
	cI = i2
	goto cQ
cR:
	m.StepsLeft = b - 1
	i6 = Fn9992(m, cI, cH, a8)
	a = m.M
	b = m.StepsLeft
	i7 = m.G1
	if i7 == 1 {
		goto cU
	}
	a9 = i6
	goto cS
cT:
	if a9&1 == 0 {
		m.StepsLeft = b - 1
		i9 = Fn10002(m, a9)
		a = m.M
		b = m.StepsLeft
		cK = i9
		goto h
	}
	cK = a9<<8 | 14
	goto h
Y:
	jm = m.G1
	if jm == 2 {
		goto cV
	}
	cN = d
cW:
	jt = m.G1
	if jt == 2 {
		goto cX
	}
	ez = 0
cY:
	jA = m.G1
	if jA == 0 {
		goto cZ
	}
	bb = cN
c0:
	jB = m.G1
	eB = 0
	if base.B2i32(jB == eB)|base.B2i32(ez == eB) != 0 {
		goto c1
	}
	eC = bb
c2:
	jE = m.G1
	if jE == 0 {
		goto c3
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	jP = m.G1
	if jP == 1 {
		f = c
		g = s
		h = d
		i = cM
		j = z
		k = ba
		l = A
		n = v
		o = t
		p = u
		r = cn
		q = 4
		goto a
	}
	cQ = cP
	goto Z
cV:
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp - 4
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	cN = js
	goto cW
c4:
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = 0
	jH = m.G2
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	eD = 4
	*(*int32)(unsafe.Add(a, uint32(jH))) = jJ + eD
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = bb
	jM = m.G2
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = jO + eD
	cP = 0
	goto i
cX:
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw - 4
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	ez = jz
	goto cY
cZ:
	cO = *(*int32)(unsafe.Add(a, uint32(cN+4)))
	if !(0 <= cO+1073741824) {
		bb = cO
		goto c0
	}
	eA = 1
	cP = cO<<(uint(eA)%32) | eA
	goto i
c1:
	m.StepsLeft = b - 1
	jC = Fn4241(m, bb)
	a = m.M
	b = m.StepsLeft
	jD = m.G1
	if jD == 1 {
		goto c4
	}
	eC = jC
	goto c2
c3:
	cP = eC
	goto i
ab:
	cT = 0
	jS = m.G1
	if jS == 2 {
		goto c5
	}
	cV = d
	eE = cT
	eF = cT
c6:
	j0 = m.G1
	if j0 == 2 {
		goto c7
	}
	cW = cT
c8:
	j7 = m.G1
	if j7 == 0 {
		goto c9
	}
	bc = cV
	bd = eE
	cY = eF
da:
	kb = m.G1
	eG = 0
	if base.B2i32(kb == eG)|base.B2i32(cW == eG) != 0 {
		goto db
	}
	aD = bc
dc:
	ke = m.G1
	kf = m.G1
	if kf != 0 {
		goto dd
	}
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+2)))
	eH = kg & 48
de:
	if eH != 0 {
		goto df
	}
	eI = 1
dg:
	if eI != 0 {
		goto dh
	}
di:
	kk = m.G1
	if kk == 0 {
		goto dj
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ku = m.G1
	if ku == 1 {
		f = c
		g = s
		h = d
		i = cR
		j = z
		k = cS
		l = A
		n = v
		o = t
		p = u
		r = dQ
		q = 5
		goto a
	}
	eN = eM
	goto ac
c5:
	jT = m.G2
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = jV - 12
	jW = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(jW)))
	jX = *(*int32)(unsafe.Add(a, uint32(cU)))
	jY = *(*int32)(unsafe.Add(a, uint32(cU)+8))
	jZ = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	cV = jX
	eE = jZ
	eF = jY
	goto c6
r:
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(km))) = eL
	kn = m.G2
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(kn))) = kp + 4
	kq = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = eK
	*(*int32)(unsafe.Add(a, uint32(cZ)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(cZ)+8)) = cY
	kr = m.G2
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = kt + 12
	eM = 0
	goto q
c7:
	j1 = m.G2
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = j3 - 4
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	cW = j6
	goto c8
c9:
	cX = *(*int32)(unsafe.Add(a, uint32(cV+24)))
	j8 = *(*int32)(unsafe.Add(a, uint32(cX+12)))
	j9 = *(*int32)(unsafe.Add(a, uint32(cX+8)))
	ka = *(*int32)(unsafe.Add(a, uint32(cX+4)))
	bc = ka
	bd = j8
	cY = j9
	goto da
db:
	m.StepsLeft = b - 1
	kc = Fn9713(m, bd, cY, bc)
	a = m.M
	b = m.StepsLeft
	kd = m.G1
	if kd == 1 {
		eK = bc
		eL = 0
		goto r
	}
	aD = kc
	goto dc
dd:
	eH = bd
	goto de
df:
	eI = ke
	goto dg
dh:
	kh = m.G1
	if base.B2i32(kh == 0)|base.B2i32(cW == 1) != 0 {
		goto dk
	}
dl:
	goto di
dk:
	m.StepsLeft = b - 1
	ki = Fn9541(m, aD)
	a = m.M
	b = m.StepsLeft
	eJ = 1
	kj = m.G1
	if kj == eJ {
		eK = aD
		eL = eJ
		goto r
	}
	goto dl
dj:
	eM = aD
	goto q
ad:
	eO = base.B2i32(P != 10)
	if P != 10 {
		x = P
		aE = eO
		O = ag
		goto e
	}
	eP = eO
	goto ae
ag:
	*(*int32)(unsafe.Add(a, uint32(z))) = 10
	ao = c0
	R = z
	S = c1
	T = A
	B = dR
	goto d
ai:
	eS = eQ
	goto aj
ak:
	eT = *(*int32)(unsafe.Add(a, uint32(z)))
	ab = eT + 4
	Q = eT
	be = w + 108
	goto al
am:
	m.StepsLeft = b - 1
	kA = Fn9431(m, ab, x, be)
	a = m.M
	b = m.StepsLeft
	kB = m.G1
	if kB == 1 {
		f = c
		g = s
		h = d
		i = x
		j = ab
		k = Q
		l = be
		n = v
		o = t
		p = u
		r = O
		q = 6
		goto a
	}
	X = kA
	goto an
ao:
	eU = kC
	goto ap
aq:
	m.StepsLeft = b - 1
	kE = Fn9434(m, ab, x, W)
	a = m.M
	b = m.StepsLeft
	kF = m.G1
	if kF == 1 {
		f = c
		g = s
		h = d
		i = x
		j = ab
		k = Q
		l = X
		n = v
		o = t
		p = u
		r = O
		q = 7
		goto a
	}
	eV = kE
	goto ar
as:
	kH = base.B2i32(x == 0)
	if x == 0 {
		ao = x
		R = kH
		S = Q
		T = X
		B = O
		goto d
	}
	c2 = x & 3
	if c2 != 0 {
		ao = x
		R = c2
		S = Q
		T = X
		B = O
		goto d
	}
	c3 = c2
	goto at
au:
	m.StepsLeft = b - 1
	Fn5652(m, Q, x)
	a = m.M
	b = m.StepsLeft
	kJ = m.G1
	if kJ == 1 {
		f = c
		g = s
		h = d
		i = x
		j = c3
		k = Q
		l = X
		n = v
		o = t
		p = u
		r = O
		q = 8
		goto a
	}
	goto av
aw:
	kL = *(*int32)(unsafe.Add(a, uint32(d)))
	aF = base.B2i32(kL&32512 != 16128)
	goto ax
ay:
	eW = kM
	goto az
aA:
	kN = m.G1
	if base.B2i32(kN == 0)|base.B2i32(e == 9) != 0 {
		goto dm
	}
	bh = aF
dn:
	lr = m.G1
	if base.B2i32(lr == 0)|base.B2i32(e == 10) != 0 {
		goto do
	}
	G = R
dp:
	lU = m.G1
	if lU == 0 {
		goto dq
	}
	bj = bh
	bk = S
	bl = T
dr:
	lX = m.G1
	if base.B2i32(lX == 0)|base.B2i32(e == 11) != 0 {
		goto ds
	}
	aH = bj
dt:
	l7 = m.G1
	if l7 == 0 {
		goto du
	}
	bo = aH
	bp = bk
	bq = bl
	br = v
dv:
	l9 = m.G1
	if base.B2i32(l9 == 0)|base.B2i32(e == 12) != 0 {
		goto dw
	}
dx:
	mb = m.G1
	if mb == 0 {
		bu = bo
		bv = G
		bw = bp
		bx = bq
		by = br
		goto f
	}
	dc = bo
	fb = G
	dd = bp
	de = bq
	df = br
	goto aB
dm:
	c4 = 0
	kO = m.G1
	if kO == 2 {
		goto dy
	}
	c6 = d
	eX = c4
	eY = c4
dz:
	kW = m.G1
	if kW == 2 {
		goto dA
	}
	c7 = c4
dB:
	k3 = m.G1
	if k3 == 0 {
		goto dC
	}
	bf = c6
	bg = eX
	c9 = eY
dD:
	k7 = m.G1
	eZ = 0
	if base.B2i32(k7 == eZ)|base.B2i32(c7 == eZ) != 0 {
		goto dE
	}
	aG = bf
dF:
	la = m.G1
	lb = m.G1
	if lb != 0 {
		goto dG
	}
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+2)))
	e0 = lc & 48
dH:
	if e0 != 0 {
		goto dI
	}
	e1 = 1
dJ:
	if e1 != 0 {
		goto dK
	}
dL:
	lg = m.G1
	if lg == 0 {
		goto dM
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	lq = m.G1
	if lq == 1 {
		f = c
		g = s
		h = d
		i = aF
		j = R
		k = S
		l = T
		n = v
		o = t
		p = u
		r = B
		q = 9
		goto a
	}
	bh = e5
	goto dn
dy:
	kP = m.G2
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = kR - 12
	kS = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(kS)))
	kT = *(*int32)(unsafe.Add(a, uint32(c5)))
	kU = *(*int32)(unsafe.Add(a, uint32(c5)+8))
	kV = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	c6 = kT
	eX = kV
	eY = kU
	goto dz
t:
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(li))) = e4
	lj = m.G2
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(lj))) = ll + 4
	lm = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(da))) = e3
	*(*int32)(unsafe.Add(a, uint32(da)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(da)+8)) = c9
	ln = m.G2
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = lp + 12
	e5 = 0
	goto s
dA:
	kX = m.G2
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kX))) = kZ - 4
	k0 = m.G2
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	c7 = k2
	goto dB
dC:
	c8 = *(*int32)(unsafe.Add(a, uint32(c6+24)))
	k4 = *(*int32)(unsafe.Add(a, uint32(c8+12)))
	k5 = *(*int32)(unsafe.Add(a, uint32(c8+8)))
	k6 = *(*int32)(unsafe.Add(a, uint32(c8+4)))
	bf = k6
	bg = k4
	c9 = k5
	goto dD
dE:
	m.StepsLeft = b - 1
	k8 = Fn9713(m, bg, c9, bf)
	a = m.M
	b = m.StepsLeft
	k9 = m.G1
	if k9 == 1 {
		e3 = bf
		e4 = 0
		goto t
	}
	aG = k8
	goto dF
dG:
	e0 = bg
	goto dH
dI:
	e1 = la
	goto dJ
dK:
	ld = m.G1
	if base.B2i32(ld == 0)|base.B2i32(c7 == 1) != 0 {
		goto dN
	}
dO:
	goto dL
dN:
	m.StepsLeft = b - 1
	le = Fn9541(m, aG)
	a = m.M
	b = m.StepsLeft
	e2 = 1
	lf = m.G1
	if lf == e2 {
		e3 = aG
		e4 = e2
		goto t
	}
	goto dO
dM:
	e5 = aG
	goto s
do:
	ls = m.G1
	if ls == 2 {
		goto dP
	}
	bi = bh
dQ:
	lz = m.G1
	lA = m.G1
	if lA == 2 {
		goto dR
	}
	e6 = 0
dS:
	if base.B2i32(lz == 0)|base.B2i32(e6 == 0) != 0 {
		goto dT
	}
dU:
	lI = m.G1
	if lI == 0 {
		goto dV
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	lT = m.G1
	if lT == 1 {
		f = c
		g = s
		h = d
		i = bh
		j = R
		k = S
		l = T
		n = v
		o = t
		p = u
		r = B
		q = 10
		goto a
	}
	G = e8
	goto dp
dP:
	lt = m.G2
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lt))) = lv - 4
	lw = m.G2
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	bi = ly
	goto dQ
dW:
	lJ = m.G2
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	*(*int32)(unsafe.Add(a, uint32(lK))) = 0
	lL = m.G2
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	e7 = 4
	*(*int32)(unsafe.Add(a, uint32(lL))) = lN + e7
	lO = m.G2
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	*(*int32)(unsafe.Add(a, uint32(lP))) = bi
	lQ = m.G2
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = lS + e7
	e8 = 0
	goto u
dR:
	lB = m.G2
	lC = m.G2
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	*(*int32)(unsafe.Add(a, uint32(lB))) = lD - 4
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	e6 = lG
	goto dS
dT:
	m.StepsLeft = b - 1
	Fn8364(m, bi)
	a = m.M
	b = m.StepsLeft
	lH = m.G1
	if lH == 1 {
		goto dW
	}
	goto dU
dV:
	e8 = bi
	goto u
dq:
	lV = *(*int32)(unsafe.Add(a, uint32(d+20)))
	lW = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(w)+80)) = G
	bj = lV
	bk = lW >> 15
	bl = w + 80
	goto dr
ds:
	e9 = 1
	m.StepsLeft = b - 1
	lY = Fn6782(m, c, bk, bj, 7, e9, bl)
	a = m.M
	b = m.StepsLeft
	lZ = m.G1
	if lZ == e9 {
		f = c
		g = s
		h = d
		i = bj
		j = G
		k = bk
		l = bl
		n = v
		o = t
		p = u
		r = B
		q = 11
		goto a
	}
	aH = lY
	goto dt
du:
	bm = aH + 8
	fa = s + 12
	aI = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = aI
	*(*int32)(unsafe.Add(a, uint32(fa))) = aH
	bn = aI + 4
	*(*int32)(unsafe.Add(a, uint32(bn))) = aH
	l8 = base.B2i32(G == 0)
	if G == 0 {
		bu = l8
		bv = G
		bw = bn
		bx = aI
		by = bm
		goto f
	}
	db = G & 3
	if db != 0 {
		bu = db
		bv = G
		bw = bn
		bx = aI
		by = bm
		goto f
	}
	bo = db
	bp = bn
	bq = aI
	br = bm
	goto dv
dw:
	m.StepsLeft = b - 1
	Fn5652(m, c, G)
	a = m.M
	b = m.StepsLeft
	ma = m.G1
	if ma == 1 {
		f = c
		g = s
		h = d
		i = bo
		j = G
		k = bp
		l = bq
		n = br
		o = t
		p = u
		r = B
		q = 12
		goto a
	}
	goto dx
aC:
	bs = fb
	goto aD
aE:
	m.StepsLeft = b - 1
	me = Fn6789(m, c, s, d, 0)
	a = m.M
	b = m.StepsLeft
	mf = m.G1
	if mf == 1 {
		f = c
		g = s
		h = d
		i = dc
		j = bs
		k = dd
		l = de
		n = df
		o = t
		p = u
		r = B
		q = 13
		goto a
	}
	bt = me
	goto aF
aG:
	mh = base.B2i32(bt == 0)
	if bt == 0 {
		Z = bs
		goto b
	}
	fc = mh
	goto aH
aI:
	fd = d + 20
	mj = *(*int32)(unsafe.Add(a, uint32(fd)))
	mk = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(w)+64)) = 3
	ap = fd
	aq = 1
	bz = mj
	bA = mk >> 15
	bB = w - -64
	goto aJ
aK:
	fe = 1
	m.StepsLeft = b - 1
	mm = Fn6782(m, c, bA, bz, 59, fe, bB)
	a = m.M
	b = m.StepsLeft
	mn = m.G1
	if mn == fe {
		f = c
		g = s
		h = d
		i = ap
		j = aq
		k = bz
		l = bA
		n = bB
		o = t
		p = u
		r = B
		q = 14
		goto a
	}
	aJ = mm
	goto aL
aM:
	ff = aJ + 8
	dg = s + 12
	fg = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fg
	*(*int32)(unsafe.Add(a, uint32(dg))) = aJ
	*(*int32)(unsafe.Add(a, uint32(fg+4))) = aJ
	mp = *(*int32)(unsafe.Add(a, uint32(ap)))
	mq = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = dg
	bC = mq >> 15
	bD = mp
	dh = ff
	goto aN
aO:
	fh = 0
	m.StepsLeft = b - 1
	ms = Fn6846(m, c, bC, bD, 141, 3, fh, 9, fh)
	a = m.M
	b = m.StepsLeft
	mt = m.G1
	if mt == 1 {
		f = c
		g = Y
		h = d
		i = ap
		j = aq
		k = bC
		l = bD
		n = dh
		o = t
		p = u
		r = B
		q = 15
		goto a
	}
	aK = ms
	goto aP
aQ:
	fi = aK + 8
	fj = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fj
	*(*int32)(unsafe.Add(a, uint32(Y))) = aK
	fk = fj + 4
	*(*int32)(unsafe.Add(a, uint32(fk))) = aK
	mv = *(*int32)(unsafe.Add(a, uint32(d)))
	mw = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(w)+48)) = W
	bE = mv >> 15
	bF = mw
	bG = w + 48
	di = fk
	dj = fi
	goto aR
aS:
	fl = 1
	m.StepsLeft = b - 1
	my = Fn6782(m, c, bE, bF, 21, fl, bG)
	a = m.M
	b = m.StepsLeft
	mz = m.G1
	if mz == fl {
		f = c
		g = Y
		h = bE
		i = bF
		j = aq
		k = bG
		l = di
		n = dj
		o = t
		p = u
		r = B
		q = 16
		goto a
	}
	aL = my
	goto aT
aU:
	fm = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(aL+8))) = fm
	*(*int32)(unsafe.Add(a, uint32(Y))) = aL
	*(*int32)(unsafe.Add(a, uint32(fm+4))) = aL
	fn = W + 28
	mB = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = mB + 1
	Z = aq
	goto b
aW:
	*(*int32)(unsafe.Add(a, uint32(dk))) = 10
	if E != 0 {
		goto dX
	}
	fq = -1
dY:
	mE = *(*int32)(unsafe.Add(a, uint32(E+20)))
	bH = 0
	bI = fq
	bJ = mE
	goto aX
dX:
	mD = *(*int32)(unsafe.Add(a, uint32(E)))
	fq = mD >> 15
	goto dY
aY:
	fr = 0
	m.StepsLeft = b - 1
	mG = Fn6779(m, c, bI, bJ, 18, fr, fr)
	a = m.M
	b = m.StepsLeft
	mH = m.G1
	if mH == 1 {
		f = c
		g = K
		h = E
		i = ac
		j = bH
		k = ad
		l = bI
		n = bJ
		o = t
		p = u
		r = ah
		q = 17
		goto a
	}
	aM = mG
	goto aZ
a0:
	fs = aM + 8
	ft = K + 12
	dl = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = dl
	*(*int32)(unsafe.Add(a, uint32(ft))) = aM
	fu = dl + 4
	*(*int32)(unsafe.Add(a, uint32(fu))) = aM
	mJ = *(*int32)(unsafe.Add(a, uint32(E+24)))
	ar = mJ
	bK = fu
	bL = dl
	as = fs
	goto a1
a2:
	if ar != 0 {
		bN = bH
		goto a7
	}
	mL = *(*int32)(unsafe.Add(a, uint32(c+8)))
	fv = *(*int32)(unsafe.Add(a, uint32(mL - -64)))
	if fv != 0 {
		goto dZ
	}
	mM = *(*int32)(unsafe.Add(a, uint32(c+4)))
	mN = *(*int32)(unsafe.Add(a, uint32(mM+36)))
	fw = mN
d0:
	bM = fw
	goto a3
dZ:
	fw = fv
	goto d0
a4:
	fx = 0
	m.StepsLeft = b - 1
	mP = Fn6779(m, c, bM, -1, 14, fx, fx)
	a = m.M
	b = m.StepsLeft
	mQ = m.G1
	if mQ == 1 {
		f = c
		g = K
		h = E
		i = ac
		j = bM
		k = ad
		l = ar
		n = bK
		o = bL
		p = as
		r = ah
		q = 18
		goto a
	}
	at = mP
	goto a5
a6:
	fy = at + 8
	fz = K + 12
	dm = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = dm
	*(*int32)(unsafe.Add(a, uint32(fz))) = at
	fA = dm + 4
	*(*int32)(unsafe.Add(a, uint32(fA))) = at
	fC = at
	fD = fA
	fE = dm
	dn = fy
	goto bc
a8:
	m.StepsLeft = b - 1
	mT = Fn6789(m, c, K, ar, 0)
	a = m.M
	b = m.StepsLeft
	mU = m.G1
	if mU == 1 {
		f = c
		g = K
		h = E
		i = ac
		j = bN
		k = ad
		l = ar
		n = bK
		o = bL
		p = as
		r = ah
		q = 19
		goto a
	}
	bO = mT
	goto a9
ba:
	mW = base.B2i32(bO == 0)
	if bO == 0 {
		Z = bN
		goto b
	}
	fB = mW
	goto bb
bd:
	mY = *(*int32)(unsafe.Add(a, uint32(E+20)))
	mZ = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = 0
	bP = mY
	bQ = mZ >> 15
	bR = w + 32
	goto be
bf:
	fF = 1
	m.StepsLeft = b - 1
	m1 = Fn6782(m, c, bQ, bP, 53, fF, bR)
	a = m.M
	b = m.StepsLeft
	m2 = m.G1
	if m2 == fF {
		f = c
		g = K
		h = E
		i = ac
		j = bP
		k = ad
		l = bQ
		n = bR
		o = dn
		p = as
		r = ah
		q = 20
		goto a
	}
	au = m1
	goto bg
bh:
	fG = au + 8
	fH = K + 12
	do = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = do
	*(*int32)(unsafe.Add(a, uint32(fH))) = au
	fI = do + 4
	*(*int32)(unsafe.Add(a, uint32(fI))) = au
	dA = c
	dB = K
	b9 = E
	dC = ac
	dD = au
	dE = ad
	dF = fI
	dG = do
	dH = fG
	dI = as
	dS = ah
	goto j
bj:
	if bS != 0 {
		ae = c
		aQ = dp
		fR = dq
		aR = bS
		fS = bT
		fT = bU
		goto bs
	}
	bV = 0
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	m5 = base.B2i32(fJ&16 == bV)
	if fJ&16 == bV {
		goto d1
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	fK = m6
d2:
	bW = fK + 44
	aP = bV
	dr = m5
	goto bk
d1:
	fK = bV
	goto d2
bl:
	m.StepsLeft = b - 1
	m8 = Fn6783(m, bW, 36)
	a = m.M
	b = m.StepsLeft
	m9 = m.G1
	if m9 == 1 {
		f = c
		g = L
		h = H
		i = bW
		j = aP
		k = dr
		l = bT
		n = bU
		o = aN
		p = aO
		r = ai
		q = 21
		goto a
	}
	I = m8
	goto bm
bn:
	*(*int64)(unsafe.Add(a, uint32(I))) = 1
	nb = *(*int32)(unsafe.Add(a, uint32(c+8)))
	fL = nb + 68
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = fM + 1
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN
	gv = 4294967295
	*(*int64)(unsafe.Add(a, uint32(I+24))) = gv
	*(*int64)(unsafe.Add(a, uint32(I+16))) = gv
	*(*int32)(unsafe.Add(a, uint32(I+12))) = fM
	ds = I + 32
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(ds))))
	fO = nc & 192
	*(*uint8)(unsafe.Add(a, uint32(ds))) = uint8(fO)
	dt = ds
	du = fO
	dv = fN
	goto bo
bp:
	m.StepsLeft = b - 1
	ne = Fn6978(m, c, L, H, W, I)
	a = m.M
	b = m.StepsLeft
	nf = m.G1
	if nf == 1 {
		f = c
		g = L
		h = H
		i = I
		j = aP
		k = dt
		l = du
		n = dv
		o = aN
		p = aO
		r = ai
		q = 22
		goto a
	}
	dw = ne
	goto bq
br:
	if dw == 0 {
		Z = aP
		goto b
	}
	fP = L + 12
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(I+8))) = fQ
	*(*int32)(unsafe.Add(a, uint32(fP))) = I
	*(*int32)(unsafe.Add(a, uint32(fQ+4))) = I
	Z = 1
	goto b
bt:
	if H != 0 {
		goto d3
	}
	fU = -1
d4:
	nj = *(*int32)(unsafe.Add(a, uint32(H+20)))
	av = 0
	bX = fU
	bY = nj
	goto bu
d3:
	ni = *(*int32)(unsafe.Add(a, uint32(H)))
	fU = ni >> 15
	goto d4
bv:
	fV = 0
	m.StepsLeft = b - 1
	nl = Fn6779(m, ae, bX, bY, 14, fV, fV)
	a = m.M
	b = m.StepsLeft
	nm = m.G1
	if nm == 1 {
		f = ae
		g = L
		h = H
		i = aQ
		j = av
		k = aR
		l = bX
		n = bY
		o = aN
		p = aO
		r = ai
		q = 23
		goto a
	}
	aw = nl
	goto bw
bx:
	fW = aw + 8
	fX = L + 12
	dx = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = dx
	*(*int32)(unsafe.Add(a, uint32(fX))) = aw
	fY = dx + 4
	*(*int32)(unsafe.Add(a, uint32(fY))) = aw
	bZ = fY
	b0 = dx
	b1 = fW
	goto by
bz:
	m.StepsLeft = b - 1
	np = Fn6789(m, ae, L, H, 0)
	a = m.M
	b = m.StepsLeft
	nq = m.G1
	if nq == 1 {
		f = ae
		g = L
		h = H
		i = aQ
		j = av
		k = aR
		l = aw
		n = bZ
		o = b0
		p = b1
		r = ai
		q = 24
		goto a
	}
	b2 = np
	goto bA
bB:
	if b2 != 0 {
		dA = ae
		dB = L
		b9 = H
		dC = aQ
		dD = av
		dE = aR
		dF = b2
		dG = bZ
		dH = b0
		dI = b1
		dS = ai
		goto j
	}
	Z = av
	goto b
bD:
	b4 = fZ
	goto bE
bF:
	f0 = 1
	m.StepsLeft = b - 1
	Fn6791(m, N, U, V, f0, 0)
	a = m.M
	b = m.StepsLeft
	nu = m.G1
	if nu == f0 {
		f = N
		g = U
		h = V
		i = ax
		j = b4
		k = ay
		l = b3
		n = aS
		o = aT
		p = aU
		r = aB
		q = 25
		goto a
	}
	goto bG
bH:
	if V != 0 {
		b7 = b4
		dz = b3
		goto bM
	}
	nw = *(*int32)(unsafe.Add(a, uint32(N+8)))
	f1 = *(*int32)(unsafe.Add(a, uint32(nw - -64)))
	if f1 != 0 {
		goto d5
	}
	nx = *(*int32)(unsafe.Add(a, uint32(N+4)))
	ny = *(*int32)(unsafe.Add(a, uint32(nx+36)))
	f2 = ny
d6:
	b5 = f2
	b6 = -1
	goto bI
d5:
	f2 = f1
	goto d6
bJ:
	f3 = 0
	m.StepsLeft = b - 1
	nA = Fn6779(m, N, b5, -1, 14, f3, f3)
	a = m.M
	b = m.StepsLeft
	nB = m.G1
	if nB == 1 {
		f = N
		g = U
		h = V
		i = ax
		j = b5
		k = ay
		l = b6
		n = aS
		o = aT
		p = aU
		r = aB
		q = 26
		goto a
	}
	az = nA
	goto bK
bL:
	f4 = az + 8
	f5 = U + 12
	dy = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = dy
	*(*int32)(unsafe.Add(a, uint32(f5))) = az
	*(*int32)(unsafe.Add(a, uint32(dy+4))) = az
	aV = N
	ca = U
	aW = V
	dJ = ax
	gb = az
	cb = ay
	cc = b6
	cd = 1
	gc = dy
	gd = f4
	dT = aB
	goto bT
bN:
	m.StepsLeft = b - 1
	nE = Fn6789(m, N, U, V, 0)
	a = m.M
	b = m.StepsLeft
	nF = m.G1
	if nF == 1 {
		f = N
		g = U
		h = V
		i = ax
		j = b7
		k = ay
		l = dz
		n = aS
		o = aT
		p = aU
		r = aB
		q = 27
		goto a
	}
	b8 = nE
	goto bO
bP:
	nH = base.B2i32(b8 == 0)
	if b8 == 0 {
		Z = b7
		goto b
	}
	f6 = nH
	goto bQ
bR:
	f7 = *(*int32)(unsafe.Add(a, uint32(b9)))
	f8 = f7
	f9 = f7 >> 15
	ga = 0
	goto bS
bU:
	ge = aW + 20
	nK = *(*int32)(unsafe.Add(a, uint32(ge)))
	if cb != 0 {
		goto d7
	}
	gf = 0
d8:
	gg = 1
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = (gf|dJ)<<(uint(gg)%32) | gg
	ce = w + 16
	cf = 1
	cg = ge
	ch = nK
	goto bV
d7:
	gf = 4
	goto d8
bW:
	gh = 1
	m.StepsLeft = b - 1
	nM = Fn6782(m, aV, cc, ch, 64, gh, ce)
	a = m.M
	b = m.StepsLeft
	nN = m.G1
	if nN == gh {
		f = aV
		g = ca
		h = aW
		i = ce
		j = cf
		k = cb
		l = cc
		n = cd
		o = cg
		p = ch
		r = dT
		q = 28
		goto a
	}
	aX = nM
	goto bX
bY:
	dK = ca + 12
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(aX+8))) = dL
	*(*int32)(unsafe.Add(a, uint32(dK))) = aX
	*(*int32)(unsafe.Add(a, uint32(dL+4))) = aX
	if cd == 0 {
		goto d9
	}
	gi = -1
ea:
	nQ = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(w))) = W
	ci = dK
	cj = nQ
	dM = gi
	gj = dL
	goto bZ
d9:
	nP = *(*int32)(unsafe.Add(a, uint32(aW)))
	gi = nP >> 15
	goto ea
b0:
	gk = 1
	m.StepsLeft = b - 1
	nS = Fn6782(m, aV, dM, cj, 21, gk, w)
	a = m.M
	b = m.StepsLeft
	nT = m.G1
	if nT == gk {
		f = aV
		g = ci
		h = cj
		i = dM
		j = cf
		k = gj
		l = cc
		n = cd
		o = cg
		p = ch
		r = dT
		q = 29
		goto a
	}
	ck = nS
	goto b1
b2:
	gl = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ck+8))) = gl
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck
	*(*int32)(unsafe.Add(a, uint32(gl+4))) = ck
	gm = W + 28
	nV = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = nV + 1
	goto b3
b4:
	m.G0 = w + 112
	m.StepsLeft = b
	return Z
}
func Fn8035(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, jN, jO, jP, jQ, jR, H, jS, jT, jU, jV, jW, jX, jY, jZ, j0 int32
	var j1, j2, j3, j4, j5, j6, j7, e, bW, fb, bX, fc, dh, bY, bZ, b0 int32
	var b1, b2, fd, b3, fe, b4, b5, j8, j9, ka, kb, kc, kd, ke, n, kf int32
	var kg, b6, kh, ki, kj, kk, ff, b7, aF, bd, aG, aW, kl, fg, fh, km int32
	var kn, c, ko, b8, kp, kq, b9, kr, fi, fj, di, f, ks, fk, p, q int32
	var S, Q, be, dj, aH, dk, aI, ar, aJ, kt, ku, kv, bf, kw, ca, kx int32
	var cb, ky, fl, fm, bg, as, at, kz, fn, kA, au, kB, kC, kD, kE, kF int32
	var ad, kG, kH, kI, kJ, kK, kL, kM, kN, kO, V, bh, dl, cc, dm, fo int32
	var fp, fq, dn, kP, kQ, kR, kS, kT, kU, kV, do, kW, kX, fr, kY, kZ int32
	var k0, fs, ft, k1, k2, cd, ce, dp, dq, k3, fu, k4, k5, fv, k6, fw int32
	var k7, k8, fx, k9, la, lb, cf, dr, ds, dt, lc, ld, fy, le, fz, lf int32
	var fA, fB, fC, fD, fE, lg, lh, li, lj, lk, ll, ae, lm, ln, lo, lp int32
	var lq, lr, ls, fF, cg, aX, aK, lt, lu, lv, lw, lx, ly, du, lz, lA int32
	var lB, ch, dv, dw, lC, lD, lE, lF, lG, lH, lI, lJ, fG, fH, lK, lL int32
	var fI, lM, lN, lO, lP, lQ, lR, lS, dx, lT, lU, lV, fJ, lW, aY, lX int32
	var fK, fL, fM, fN, dy, fO, fP, fQ, fR, lY, fS, fT, dz, dA, ci, dB int32
	var aL, dC, lZ, dD, fU, bi, fV, dE, l2, fW, l3, fX, fY, fZ, f0, f1 int32
	var aM, f2, f3, ac, f4, bj, f5, bk, l4, f6, dF, f7, l5, dG, f8, f9 int32
	var ga, bl, cj, bm, bn, l6, gb, l7, av, l8, l9, ma, mb, mc, af, md int32
	var me, mf, mg, mh, mi, mj, mk, ml, W, bo, dH, ck, dI, gc, gd, ge int32
	var dJ, mm, mn, mo, mp, mq, mr, ms, dK, mt, mu, gf, mv, mw, mx, gg int32
	var gh, my, mz, cl, cm, dL, dM, mA, gi, mB, mC, gj, mD, gk, mE, mF int32
	var gl, mG, mH, mI, cn, dN, dO, dP, mJ, mK, gm, mL, gn, mM, gp, gq int32
	var gr, gs, gt, mN, mO, mP, mQ, mR, mS, ag, mT, mU, mV, mW, mX, mY int32
	var mZ, aN, co, m0, m1, m2, m3, m4, m5, dQ, m6, m7, m8, cp, dR, dS int32
	var m9, na, nb, nc, nd, ne, nf, ng, gu, gv, nh, ni, gw, nj, nk, nl int32
	var nm, nn, no, np, dT, nq, nr, ns, gx, nt, aZ, nu, cq, gy, dU, gz int32
	var gA, dV, gB, gC, nv, gD, nw, gE, gF, gG, gH, gI, gJ, cr, cs, ct int32
	var cu, cv, nx, gK, cw, dW, dX, dY, dZ, ny, d, h, gL, d0, d1, gM int32
	var r, k, l, nz, nA, o, cx, L, nB, nC, nD, i, nE, nF, nG, cy int32
	var nH, gN, gO, bp, aw, ah, nI, gP, nJ, ax, nK, nL, nM, nN, nO, ai int32
	var nP, nQ, nR, nS, nT, nU, nV, nW, nX, X, bq, d2, cz, d3, gQ, gR int32
	var gS, d4, nY, nZ, n0, n1, n2, n3, n4, d5, n5, n6, gT, n7, n8, n9 int32
	var gU, gV, oa, ob, cA, cB, d6, d7, oc, gW, od, oe, gX, of, gY, og int32
	var oh, gZ, oi, oj, ok, cC, d8, d9, ea, ol, om, g0, on, g1, oo, g2 int32
	var g3, g4, g5, g6, op, oq, or, os, ot, ou, aj, ov, ow, ox, oy, oz int32
	var oA, oB, g7, cD, a0, aO, oC, oD, oE, oF, oG, oH, eb, oI, oJ, oK int32
	var cE, ec, ed, oL, oM, oN, oO, oP, oQ, oR, oS, g8, g9, oT, oU, ha int32
	var oV, oW, oX, oY, oZ, o0, o1, ee, o2, o3, o4, hb, o5, a1, o6, hc int32
	var hd, he, hf, br, o7, hg, hh, hi, hj, o8, hk, hl, hm, ef, R, cF int32
	var cG, bs, bt, a2, aP, o9, pa, bu, bv, pb, pc, hn, bw, cH, a3, aQ int32
	var ay, pd, pe, pf, pg, ph, pi, eg, pj, pk, pl, cI, eh, ei, pm, pn int32
	var po, pp, pq, pr, ps, pt, ho, hp, pu, pv, hq, pw, px, py, pz, pA int32
	var pB, pC, ej, pD, pE, pF, hr, pG, aR, pH, hs, ht, hu, hv, cJ, hw int32
	var pI, ek, hx, hy, hz, hA, pJ, hB, hC, hD, hE, hF, hG, hH, hI, pK int32
	var hJ, j, N, U, g, T, I, O, P, pL, cK, pM, hK, hL, az, bx int32
	var ak, pN, hM, pO, aA, pP, pQ, pR, pS, pT, al, pU, pV, pW, pX, pY int32
	var pZ, p0, p1, p2, Y, by, el, cL, em, hN, hO, hP, en, p3, p4, p5 int32
	var p6, p7, p8, p9, eo, qa, qb, hQ, qc, qd, qe, hR, hS, qf, qg, cM int32
	var cN, ep, eq, qh, hT, qi, qj, hU, qk, hV, ql, qm, hW, qn, qo, qp int32
	var cO, er, es, et, qq, qr, hX, qs, hY, qt, hZ, h0, h1, h2, h3, qu int32
	var qv, qw, qx, qy, qz, am, qA, qB, qC, qD, qE, qF, qG, h4, a4, cP int32
	var aS, qH, qI, qJ, qK, qL, qM, eu, qN, qO, qP, cQ, ev, ew, qQ, qR int32
	var qS, qT, qU, qV, qW, qX, h5, h6, qY, qZ, h7, q0, q1, q2, q3, q4 int32
	var q5, q6, ex, q7, q8, q9, h8, ra, a5, rb, h9, ia, ib, ic, bz, rc int32
	var id, ie, ig, ih, rd, ii, ij, ik, ey, ez, cR, bA, bB, bC, bD, re int32
	var rf, cS, rg, cT, rh, il, cU, ri, eA, a6, im, in, io, ip, eB, iq int32
	var ir, is, eC, it, iu, rj, bE, aB, eD, rk, cV, iv, iw, ix, iy, cW int32
	var cX, cY, cZ, c0, c1, c2, c3, rl, aC, rm, rn, ro, rp, rq, an, rr int32
	var rs, rt, ru, rv, rw, rx, ry, rz, Z, bF, eE, c4, eF, iz, iA, iB int32
	var eG, rA, rB, rC, rD, rE, rF, rG, eH, rH, rI, iC, rJ, rK, rL, iD int32
	var iE, rM, rN, c5, c6, eI, eJ, rO, iF, rP, rQ, iG, rR, iH, rS, rT int32
	var iI, rU, rV, rW, c7, eK, eL, eM, rX, rY, iJ, rZ, iK, r0, iL, iM int32
	var iN, iO, iP, r1, r2, r3, r4, r5, r6, ao, r7, r8, r9, sa, sb, a7 int32
	var aT, iQ, aU, iR, iS, eN, eO, sc, sd, iT, c8, bG, aV, se, sf, sg int32
	var sh, si, sj, eP, sk, sl, sm, c9, eQ, eR, sn, so, sp, sq, sr, ss int32
	var st, su, iU, iV, sv, sw, iW, sx, sy, sz, sA, sB, sC, sD, eS, sE int32
	var sF, sG, iX, sH, a8, sI, iY, iZ, i0, i1, eT, i2, eU, i3, i4, i5 int32
	var sJ, i6, i7, i8, bH, bI, bJ, bK, bL, bM, bN, bO, sK, i9, ja, jb int32
	var jc, jd, je, jf, jg, jh, sL, ji, aa, aD, bP, da, a9, eV, bQ, bR int32
	var bS, sM, jj, jk, sN, jl, jm, db, ba, bb, sO, jn, sP, aE, sQ, sR int32
	var sS, sT, sU, ap, sV, sW, sX, sY, sZ, s0, s1, s2, s3, ab, bT, eW int32
	var dc, eX, jo, jp, jq, eY, s4, s5, s6, s7, s8, s9, ta, eZ, tb, tc int32
	var jr, td, te, tf, js, jt, tg, th, dd, de, e0, e1, ti, ju, tj, tk int32
	var jv, tl, jw, tm, tn, jx, to, tp, tq, df, e2, e3, e4, tr, ts, jy int32
	var tt, jz, tu, jA, jB, jC, jD, jE, tv, tw, tx, ty, tz, tA, aq, tB int32
	var tC, tD, tE, tF, tG, tH, jF, e5, bU, bc, tI, tJ, tK, tL, tM, tN int32
	var e6, tO, tP, tQ, dg, e7, e8, tR, tS, tT, tU, tV, tW, tX, tY, jG int32
	var jH, tZ, t0, jI, t1, t2, t3, t4, t5, t6, t7, e9, t8, t9, ua, jJ int32
	var ub, bV, uc, jK, jL, fa, jM, ud, ue, s, t, u, v, w, x, y int32
	var z, A, B, C, D, E, F, G, uf, ug, uh, ui, uj, uk, J, ul int32
	var um, un int32
	K = 0
	jN = m.G1
	if jN == 2 {
		goto D
	}
	e = l0
	bW = l1
	fb = K
	bX = K
	fc = K
	dh = K
	bY = K
	bZ = K
	b0 = K
	b1 = K
	b2 = K
	fd = K
	b3 = K
	fe = K
	b4 = K
	b5 = K
E:
	j8 = m.G1
	if j8 == 2 {
		goto F
	}
	n = K
G:
	kf = m.G1
	if kf == 0 {
		goto H
	}
	b7 = bW
	aF = fb
	bd = fc
	aG = fd
	aW = fe
I:
	kl = m.G1
	fg = 0
	if base.B2i32(kl == fg)|base.B2i32(n == fg) != 0 {
		goto J
	}
	c = dh
K:
	ko = m.G1
	if base.B2i32(ko == 0)|base.B2i32(n == 1) != 0 {
		goto L
	}
	b9 = b7
M:
	kr = m.G1
	if kr == 0 {
		goto N
	}
	di = b9
	f = b3
O:
	ks = m.G1
	if ks == 0 {
		goto P
	}
	fk = di
	p = b4
	q = b5
Q:
	S = fk
	Q = aF
	be = bX
	dj = bd
	aH = bY
	dk = bZ
	aI = b0
	ar = b1
	aJ = b2
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kt = m.G1
	if base.B2i32(kt == 0)|base.B2i32(n == 2) != 0 {
		goto S
	}
	bf = dj
T:
	kw = m.G1
	if kw != 0 {
		goto U
	}
	ca = base.B2i32(0 < bf)
V:
	kx = m.G1
	if kx == 0 {
		goto W
	}
	cb = ca
X:
	ky = m.G1
	if ky == 0 {
		goto Y
	}
	bg = be
	as = bf
	at = cb
Z:
	kz = m.G1
	if bg != 0 {
		goto aa
	}
	fn = 1
ab:
	if fn != 0 {
		goto ac
	}
ad:
	lr = m.G1
	if lr == 0 {
		goto ae
	}
	cg = bg
	aX = aH
	aK = aI
af:
	lt = m.G1
	if base.B2i32(lt == 0)|base.B2i32(n == 4) != 0 {
		goto ag
	}
	aY = cg
ah:
	lX = m.G1
	if lX == 0 {
		goto ai
	}
	fS = at
	fT = ar
aj:
	dz = aY
	dA = as
	ci = aX
	dB = fS
	aL = aK
	dC = fT
g:
	lZ = m.G1
	if lZ == 0 {
		goto ak
	}
	fX = S
	fY = dz
	fZ = dA
	f0 = dB
	f1 = dC
al:
	aM = fX
	f2 = Q
	f3 = fY
	ac = fZ
	f4 = ci
	bj = f0
	f5 = f1
	bk = aJ
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l4 = m.G1
	if l4 == 0 {
		goto an
	}
	bl = f2
	cj = f3
	bm = f4
	bn = f5
ao:
	l6 = m.G1
	if bl != 0 {
		goto ap
	}
	gb = 1
aq:
	if gb != 0 {
		goto ar
	}
as:
	mY = m.G1
	if mY == 0 {
		goto at
	}
	aN = bl
	co = cj
au:
	m0 = m.G1
	if base.B2i32(m0 == 0)|base.B2i32(n == 6) != 0 {
		goto av
	}
	aZ = bm
aw:
	nu = m.G1
	if nu == 0 {
		goto ax
	}
	gE = aN
	gF = co
	gG = ac
	gH = bn
	gI = bk
ay:
	gJ = gE
	cr = gF
	cs = gG
	ct = aZ
	cu = gH
	cv = gI
az:
	nx = m.G1
	if nx == 0 {
		goto aA
	}
	dX = aM
	dY = gJ
	dZ = bj
aB:
	ny = m.G1
	if ny == 0 {
		aa = dX
		aD = dY
		bP = cr
		da = cs
		a9 = ct
		eV = dZ
		bQ = aL
		bR = cu
		bS = cv
		goto h
	}
	d = dX
	h = dY
	gL = cr
	d0 = cs
	d1 = ct
	gM = dZ
	r = aL
	k = cu
	l = cv
aC:
	nz = m.G1
	if nz == 0 {
		goto aD
	}
	o = gL
	cx = d0
	L = gM
aE:
	nB = m.G1
	if base.B2i32(nB == 0)|base.B2i32(n == 7) != 0 {
		goto aF
	}
	i = d1
aG:
	nE = m.G1
	if nE == 0 {
		goto aH
	}
	cy = cx
aI:
	nH = m.G1
	if nH == 0 {
		goto aJ
	}
	bp = o
	aw = cy
	ah = r
aK:
	nI = m.G1
	if bp != 0 {
		goto aL
	}
	gP = 1
aM:
	if gP != 0 {
		goto aN
	}
aO:
	oA = m.G1
	if oA == 0 {
		goto aP
	}
	cD = bp
	a0 = i
	aO = l
aQ:
	oC = m.G1
	if base.B2i32(oC == 0)|base.B2i32(n == 9) != 0 {
		goto aR
	}
	a1 = cD
aS:
	o6 = m.G1
	if o6 == 0 {
		goto aT
	}
	hk = d
	hl = ah
	hm = k
aU:
	ef = hk
	R = h
	cF = a1
	cG = aw
	bs = a0
	bt = hl
	a2 = hm
	aP = aO
i:
	o9 = m.G1
	if o9 == 0 {
		goto aV
	}
	bw = ef
	cH = cF
	a3 = cG
	aQ = bs
	ay = bt
aW:
	pd = m.G1
	if base.B2i32(pd == 0)|base.B2i32(n == 10) != 0 {
		goto aX
	}
	aR = cH
aY:
	pH = m.G1
	if pH == 0 {
		goto aZ
	}
	hB = bw
	hC = R
	hD = aR
	hE = a3
	hF = aQ
	hG = ay
	hH = a2
	hI = aP
a0:
	pK = m.G1
	if pK != 0 {
		goto a1
	}
	hJ = 25331112
a2:
	j = hB
	N = hC
	U = hD
	g = hJ
	T = hF
	I = hG
	O = hH
	P = hI
b:
	pL = m.G1
	if pL != 0 {
		goto a3
	}
	cK = base.B2i32(uint32(N) <= uint32(j))
a4:
	pM = m.G1
	if pM == 0 {
		goto a5
	}
	az = N
	bx = cK
	ak = T
a6:
	pN = m.G1
	if bx != 0 {
		goto a7
	}
	hM = 1
a8:
	if hM != 0 {
		goto a9
	}
ba:
	qF = m.G1
	if qF == 0 {
		goto bb
	}
	a4 = bx
	cP = O
	aS = P
bc:
	qH = m.G1
	if base.B2i32(qH == 0)|base.B2i32(n == 12) != 0 {
		goto bd
	}
	a5 = I
be:
	rb = m.G1
	if rb == 0 {
		goto bf
	}
	ii = j
	ij = ak
	ik = cP
bg:
	ey = ii
	ez = az
	cR = a4
	bA = ij
	bB = a5
	bC = ik
	bD = aS
j:
	re = m.G1
	if re == 0 {
		goto bh
	}
	iw = ey
	ix = ez
	iy = cR
bi:
	cW = iw
	cX = ix
	cY = iy
	cZ = g
	c0 = bA
	c1 = bB
	c2 = bC
	c3 = bD
bj:
	rl = m.G1
	if base.B2i32(rl == 0)|base.B2i32(n == 13) != 0 {
		goto bk
	}
bl:
	sb = m.G1
	if sb == 0 {
		bH = cW
		bI = cX
		bJ = cY
		bK = cZ
		bL = c0
		bM = c1
		bN = c2
		bO = c3
		goto c
	}
	a7 = cW
	aT = cX
	iQ = cY
	aU = cZ
	iR = c0
	iS = c1
	eN = c2
	eO = c3
bm:
	sc = m.G1
	if sc == 0 {
		goto bn
	}
	c8 = iQ
	bG = iR
	aV = iS
bo:
	se = m.G1
	if base.B2i32(se == 0)|base.B2i32(n == 14) != 0 {
		goto bp
	}
	a8 = c8
bq:
	sI = m.G1
	if sI == 0 {
		goto br
	}
	i6 = a7
	i7 = aT
	i8 = eN
bs:
	bH = i6
	bI = i7
	bJ = a8
	bK = aU
	bL = bG
	bM = aV
	bN = i8
	bO = eO
c:
	sK = m.G1
	if sK != 0 {
		goto bt
	}
	i9 = L
bu:
	ja = i9
	jb = bI
	jc = bJ
	jd = bK
	je = bL
	jf = bM
	jg = bN
	jh = bO
bv:
	sL = m.G1
	if sL != 0 {
		goto bw
	}
	ji = L
bx:
	aa = ja
	aD = ji
	bP = jc
	da = jd
	a9 = je
	eV = L
	bQ = jf
	bR = jg
	bS = jh
h:
	sM = m.G1
	if sM == 0 {
		goto by
	}
	jk = eV
bz:
	sN = m.G1
	if sN == 0 {
		goto bA
	}
	db = aD
	ba = da
	bb = jk
bB:
	sO = m.G1
	if db != 0 {
		goto bC
	}
	jn = 1
bD:
	if jn != 0 {
		goto bE
	}
bF:
	tG = m.G1
	if tG == 0 {
		goto bG
	}
	e5 = e
	bU = db
	bc = bP
bH:
	tI = m.G1
	if base.B2i32(tI == 0)|base.B2i32(n == 16) != 0 {
		goto bI
	}
	bV = a9
bJ:
	uc = m.G1
	if uc == 0 {
		goto bK
	}
d:
	ue = m.G1
	if ue == 0 {
		goto bL
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	jO = m.G2
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = jQ + -64
	jR = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(jR)))
	jS = *(*int32)(unsafe.Add(a, uint32(H)))
	jT = *(*int32)(unsafe.Add(a, uint32(H)+8))
	jU = *(*int32)(unsafe.Add(a, uint32(H)+12))
	jV = *(*int32)(unsafe.Add(a, uint32(H)+16))
	jW = *(*int32)(unsafe.Add(a, uint32(H)+20))
	jX = *(*int32)(unsafe.Add(a, uint32(H)+24))
	jY = *(*int32)(unsafe.Add(a, uint32(H)+28))
	jZ = *(*int32)(unsafe.Add(a, uint32(H)+32))
	j0 = *(*int32)(unsafe.Add(a, uint32(H)+36))
	j1 = *(*int32)(unsafe.Add(a, uint32(H)+40))
	j2 = *(*int32)(unsafe.Add(a, uint32(H)+44))
	j3 = *(*int32)(unsafe.Add(a, uint32(H)+48))
	j4 = *(*int32)(unsafe.Add(a, uint32(H)+52))
	j5 = *(*int32)(unsafe.Add(a, uint32(H)+56))
	j6 = *(*int32)(unsafe.Add(a, uint32(H)+60))
	j7 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	e = jS
	bW = j7
	fb = jT
	bX = jV
	fc = jU
	dh = jW
	bY = jX
	bZ = jY
	b0 = jZ
	b1 = j0
	b2 = j1
	fd = j2
	b3 = j3
	fe = j4
	b4 = j5
	b5 = j6
	goto E
a:
	uf = m.G2
	ug = *(*int32)(unsafe.Add(a, uint32(uf)))
	*(*int32)(unsafe.Add(a, uint32(ug))) = G
	uh = m.G2
	ui = m.G2
	uj = *(*int32)(unsafe.Add(a, uint32(ui)))
	*(*int32)(unsafe.Add(a, uint32(uh))) = uj + 4
	uk = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(uk)))
	*(*int32)(unsafe.Add(a, uint32(J))) = s
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(J)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(J)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(J)+40)) = C
	*(*int32)(unsafe.Add(a, uint32(J)+44)) = aG
	*(*int32)(unsafe.Add(a, uint32(J)+48)) = D
	*(*int32)(unsafe.Add(a, uint32(J)+52)) = aW
	*(*int32)(unsafe.Add(a, uint32(J)+56)) = E
	*(*int32)(unsafe.Add(a, uint32(J)+60)) = F
	ul = m.G2
	um = m.G2
	un = *(*int32)(unsafe.Add(a, uint32(um)))
	*(*int32)(unsafe.Add(a, uint32(ul))) = un - -64
	m.StepsLeft = b
	return 0
F:
	j9 = m.G2
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = kb - 4
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	n = ke
	goto G
H:
	kg = m.G0
	b6 = kg - 16
	m.G0 = b6
	kh = *(*int32)(unsafe.Add(a, uint32(e+156)))
	ki = *(*int32)(unsafe.Add(a, uint32(bW+8)))
	kj = *(*int32)(unsafe.Add(a, uint32(bW+12)))
	kk = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	*(*uint8)(unsafe.Add(a, uint32(b6)+12)) = uint8(kk)
	ff = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(b6)+8)) = ff
	b7 = ff
	aF = kj
	bd = ki
	aG = b6
	aW = kh
	goto I
J:
	fh = 1
	m.StepsLeft = b - 1
	km = Fn5660(m, fh, 16)
	a = m.M
	b = m.StepsLeft
	kn = m.G1
	if kn == fh {
		s = e
		t = b7
		u = aF
		v = bX
		w = bd
		x = dh
		y = bY
		z = bZ
		A = b0
		B = b1
		C = b2
		D = b3
		E = b4
		F = b5
		G = 0
		goto a
	}
	c = km
	goto K
L:
	b8 = 1
	m.StepsLeft = b - 1
	kp = Fn5660(m, b8, b8)
	a = m.M
	b = m.StepsLeft
	kq = m.G1
	if kq == b8 {
		s = e
		t = b7
		u = aF
		v = bX
		w = bd
		x = c
		y = bY
		z = bZ
		A = b0
		B = b1
		C = b2
		D = b3
		E = b4
		F = b5
		G = b8
		goto a
	}
	b9 = kp
	goto M
N:
	fi = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = fi
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b9
	*(*uint8)(unsafe.Add(a, uint32(b9))) = uint8(fi)
	fj = aF + bd
	di = base.B2i32(uint32(fj) <= uint32(aF))
	f = fj
	goto O
P:
	if di != 0 {
		goto d
	}
	fk = aF
	p = aW + 20
	q = aW + 12
	goto Q
S:
	m.StepsLeft = b - 1
	ku = Fn4651(m, Q, f, aW)
	a = m.M
	b = m.StepsLeft
	kv = m.G1
	if kv == 1 {
		s = e
		t = S
		u = Q
		v = be
		w = dj
		x = c
		y = aH
		z = dk
		A = aI
		B = ar
		C = aJ
		D = f
		E = p
		F = q
		G = 2
		goto a
	}
	bf = ku
	goto T
U:
	ca = dk
	goto V
W:
	if ca != 0 {
		d = S
		h = Q
		gL = be
		d0 = bf
		d1 = aH
		gM = ca
		r = aI
		k = ar
		l = aJ
		goto aC
	}
	cb = base.B2i32(uint32(Q) <= uint32(S))
	goto X
Y:
	if cb != 0 {
		dz = be
		dA = bf
		ci = aH
		dB = cb
		aL = aI
		dC = ar
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	fl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fm = Q - S
	bg = base.B2i32(fl <= fm^2147483647)
	as = fm
	at = fl
	goto Z
aa:
	fn = kz
	goto ab
ac:
	kA = m.G1
	if base.B2i32(kA == 0)|base.B2i32(n == 3) != 0 {
		goto bM
	}
bN:
	lq = m.G1
	if lq == 0 {
		dz = bg
		dA = as
		ci = aH
		dB = at
		aL = aI
		dC = ar
		goto g
	}
	goto ad
bM:
	au = 0
	kB = m.G1
	if kB == 2 {
		goto bO
	}
	V = e
	bh = au
	dl = 25252586
	cc = au
	dm = au
	fo = au
	fp = au
	fq = au
	dn = au
bP:
	kP = m.G1
	if kP == 2 {
		goto bQ
	}
	do = au
bR:
	kW = m.G1
	if kW == 0 {
		goto bS
	}
	cd = bh
	ce = fo
	dp = fp
	dq = fq
bT:
	k3 = m.G1
	fu = 0
	if base.B2i32(k3 == fu)|base.B2i32(do == fu) != 0 {
		goto bU
	}
	fv = cd
bV:
	k6 = m.G1
	if k6 == 0 {
		goto bW
	}
	cf = V
	dr = fv
	ds = dm
	dt = dn
bX:
	lc = m.G1
	if base.B2i32(lc == 0)|base.B2i32(do == 1) != 0 {
		goto bY
	}
	fz = cf
bZ:
	lf = m.G1
	if lf == 0 {
		goto b0
	}
k:
	lp = m.G1
	if lp == 1 {
		s = e
		t = S
		u = Q
		v = bg
		w = as
		x = c
		y = aH
		z = at
		A = aI
		B = ar
		C = aJ
		D = f
		E = p
		F = q
		G = 3
		goto a
	}
	goto bN
bO:
	kC = m.G2
	kD = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(kC))) = kE - 36
	kF = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(kF)))
	kG = *(*int32)(unsafe.Add(a, uint32(ad)))
	kH = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	kI = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	kJ = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	kK = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	kL = *(*int32)(unsafe.Add(a, uint32(ad)+24))
	kM = *(*int32)(unsafe.Add(a, uint32(ad)+28))
	kN = *(*int32)(unsafe.Add(a, uint32(ad)+32))
	kO = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	V = kG
	bh = kO
	dl = kH
	cc = kI
	dm = kJ
	fo = kK
	fp = kL
	fq = kM
	dn = kN
	goto bP
l:
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lh))) = fE
	li = m.G2
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(li))) = lk + 4
	ll = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = fA
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = fB
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = dl
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = cc
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = fC
	*(*int32)(unsafe.Add(a, uint32(ae)+20)) = ce
	*(*int32)(unsafe.Add(a, uint32(ae)+24)) = dp
	*(*int32)(unsafe.Add(a, uint32(ae)+28)) = dq
	*(*int32)(unsafe.Add(a, uint32(ae)+32)) = fD
	lm = m.G2
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(lm))) = lo + 36
	goto k
bQ:
	kQ = m.G2
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	*(*int32)(unsafe.Add(a, uint32(kQ))) = kS - 4
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	do = kV
	goto bR
bS:
	kX = m.G0
	fr = kX - 16
	m.G0 = fr
	if bh != 0 {
		goto b1
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(V+40)))
	k0 = *(*int32)(unsafe.Add(a, uint32(V+36)))
	fs = kZ - k0
	ft = V + 144
b2:
	k1 = *(*int32)(unsafe.Add(a, uint32(ft)))
	k2 = *(*int32)(unsafe.Add(a, uint32(V+180)))
	cd = k2
	ce = fr
	dp = fs
	dq = k1
	goto bT
b1:
	kY = *(*int32)(unsafe.Add(a, uint32(bh+12)))
	fs = kY
	ft = bh + 8
	goto b2
bU:
	m.StepsLeft = b - 1
	k4 = Fn6324(m, cd)
	a = m.M
	b = m.StepsLeft
	k5 = m.G1
	if k5 == 1 {
		fA = V
		fB = cd
		fC = dm
		fD = dn
		fE = 0
		goto l
	}
	fv = k4
	goto bV
bW:
	fw = V + 240
	k7 = int32(*(*uint16)(unsafe.Add(a, uint32(fw))))
	k8 = k7 | 4096
	*(*uint16)(unsafe.Add(a, uint32(fw))) = uint16(k8)
	*(*int32)(unsafe.Add(a, uint32(ce)+12)) = cc
	fx = V + 260
	k9 = *(*int32)(unsafe.Add(a, uint32(fx)))
	la = *(*int32)(unsafe.Add(a, uint32(V+152)))
	lb = *(*int32)(unsafe.Add(a, uint32(V+156)))
	cf = lb
	dr = fx
	ds = k9
	dt = la
	goto bX
bY:
	m.StepsLeft = b - 1
	ld = Fn5081(m, ds, dt, dq, dp, cf, dl, cc)
	a = m.M
	b = m.StepsLeft
	fy = 1
	le = m.G1
	if le == fy {
		fA = cf
		fB = dr
		fC = ds
		fD = dt
		fE = fy
		goto l
	}
	fz = ld
	goto bZ
b0:
	*(*int32)(unsafe.Add(a, uint32(dr))) = fz
	m.G0 = ce + 16
	goto k
ae:
	ls = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fF = as + at
	cg = fF + 1
	aX = fF
	aK = ls
	goto af
ag:
	lu = m.G1
	if lu == 2 {
		goto b3
	}
	ch = aK
	dv = cg
	dw = 1
b4:
	lC = m.G1
	lD = m.G1
	if lD == 2 {
		goto b5
	}
	fG = 0
b6:
	if base.B2i32(lC == 0)|base.B2i32(fG == 0) != 0 {
		goto b7
	}
	fI = ch
b8:
	lM = m.G1
	if lM == 0 {
		goto b9
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	lW = m.G1
	if lW == 1 {
		s = e
		t = S
		u = Q
		v = cg
		w = as
		x = c
		y = aX
		z = at
		A = aK
		B = ar
		C = aJ
		D = f
		E = p
		F = q
		G = 4
		goto a
	}
	aY = fJ
	goto ah
b3:
	lv = m.G2
	lw = m.G2
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	*(*int32)(unsafe.Add(a, uint32(lv))) = lx - 12
	ly = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(ly)))
	lz = *(*int32)(unsafe.Add(a, uint32(du)))
	lA = *(*int32)(unsafe.Add(a, uint32(du)+4))
	lB = *(*int32)(unsafe.Add(a, uint32(du)+8))
	ch = lz
	dv = lA
	dw = lB
	goto b4
ca:
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = fH
	lP = m.G2
	lQ = m.G2
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	*(*int32)(unsafe.Add(a, uint32(lP))) = lR + 4
	lS = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = ch
	*(*int32)(unsafe.Add(a, uint32(dx)+4)) = dv
	*(*int32)(unsafe.Add(a, uint32(dx)+8)) = dw
	lT = m.G2
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = lV + 12
	fJ = 0
	goto m
b5:
	lE = m.G2
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(lE))) = lG - 4
	lH = m.G2
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	fG = lJ
	goto b6
b7:
	fH = 0
	m.StepsLeft = b - 1
	lK = Fn5844(m, ch, dv, dw, fH)
	a = m.M
	b = m.StepsLeft
	lL = m.G1
	if lL == 1 {
		goto ca
	}
	fI = lK
	goto b8
b9:
	fJ = fI
	goto m
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aY
	fK = 0
	fL = base.B2i32(as == fK)
	if fL == fK {
		goto cb
	}
	fQ = fL
cc:
	fR = aY + aX
	lY = 0
	*(*uint8)(unsafe.Add(a, uint32(fR))) = uint8(lY)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aX
	fS = fR
	fT = fQ
	goto aj
cb:
	fM = -1
	if uint32(at+aK) < uint32(S) {
		goto cd
	}
	fN = S - aK
ce:
	if uint32(S) < uint32(aK) {
		goto cf
	}
	dy = fN
cg:
	fO = dy + aY
	if dy == -1 {
		goto ch
	}
	fP = fO
ci:
	base.MemoryCopy(m, aY+at, fP, as)
	fQ = fO
	goto cc
cd:
	fN = fM
	goto ce
cf:
	dy = fM
	goto cg
ch:
	fP = S
	goto ci
ak:
	dD = f - Q
	fU = *(*int32)(unsafe.Add(a, uint32(q)))
	bi = Q + fU
	fV = base.B2i32(uint32(f) < uint32(bi))
	if uint32(f) < uint32(bi) {
		goto cj
	}
	dE = fU
ck:
	l2 = base.B2i32(dE == 0)
	if dE == 0 {
		aa = S
		aD = Q
		bP = fV
		da = bi
		a9 = ci
		eV = l2
		bQ = aL
		bR = dD
		bS = aJ
		goto h
	}
	if uint32(bi) < uint32(f) {
		goto cl
	}
	fW = f
cm:
	l3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fX = Q
	fY = fV
	fZ = l3
	f0 = Q - fW
	f1 = dD
	goto al
cj:
	dE = dD
	goto ck
cl:
	fW = bi
	goto cm
an:
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	dF = int32(uint32(f6) >> 4)
	if uint32(f6) < 160 {
		goto cn
	}
	f7 = dF + 55
co:
	*(*uint8)(unsafe.Add(a, uint32(aG)+10)) = uint8(f7)
	l5 = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	dG = l5 & 15
	f8 = dG | 48
	f9 = dG + 55
	if uint32(dG) < 10 {
		goto cp
	}
	ga = f9
cq:
	*(*uint8)(unsafe.Add(a, uint32(aG)+11)) = uint8(ga)
	bl = base.B2i32(ac < 2147483644)
	cj = f9
	bm = dF
	bn = f8
	goto ao
cn:
	f7 = dF | 48
	goto co
cp:
	ga = f8
	goto cq
ap:
	gb = l6
	goto aq
ar:
	l7 = m.G1
	if base.B2i32(l7 == 0)|base.B2i32(n == 5) != 0 {
		goto cr
	}
cs:
	mX = m.G1
	if mX == 0 {
		gJ = bl
		cr = cj
		cs = ac
		ct = bm
		cu = bn
		cv = bk
		goto az
	}
	goto as
cr:
	av = 0
	l8 = m.G1
	if l8 == 2 {
		goto ct
	}
	W = e
	bo = av
	dH = 25252586
	ck = av
	dI = av
	gc = av
	gd = av
	ge = av
	dJ = av
cu:
	mm = m.G1
	if mm == 2 {
		goto cv
	}
	dK = av
cw:
	mt = m.G1
	if mt == 0 {
		goto cx
	}
	cl = bo
	cm = gc
	dL = gd
	dM = ge
cy:
	mA = m.G1
	gi = 0
	if base.B2i32(mA == gi)|base.B2i32(dK == gi) != 0 {
		goto cz
	}
	gj = cl
cA:
	mD = m.G1
	if mD == 0 {
		goto cB
	}
	cn = W
	dN = gj
	dO = dI
	dP = dJ
cC:
	mJ = m.G1
	if base.B2i32(mJ == 0)|base.B2i32(dK == 1) != 0 {
		goto cD
	}
	gn = cn
cE:
	mM = m.G1
	if mM == 0 {
		goto cF
	}
n:
	mW = m.G1
	if mW == 1 {
		s = e
		t = aM
		u = bl
		v = cj
		w = ac
		x = c
		y = bm
		z = bj
		A = aL
		B = bn
		C = bk
		D = f
		E = p
		F = q
		G = 5
		goto a
	}
	goto cs
ct:
	l9 = m.G2
	ma = m.G2
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	*(*int32)(unsafe.Add(a, uint32(l9))) = mb - 36
	mc = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(mc)))
	md = *(*int32)(unsafe.Add(a, uint32(af)))
	me = *(*int32)(unsafe.Add(a, uint32(af)+8))
	mf = *(*int32)(unsafe.Add(a, uint32(af)+12))
	mg = *(*int32)(unsafe.Add(a, uint32(af)+16))
	mh = *(*int32)(unsafe.Add(a, uint32(af)+20))
	mi = *(*int32)(unsafe.Add(a, uint32(af)+24))
	mj = *(*int32)(unsafe.Add(a, uint32(af)+28))
	mk = *(*int32)(unsafe.Add(a, uint32(af)+32))
	ml = *(*int32)(unsafe.Add(a, uint32(af)+4))
	W = md
	bo = ml
	dH = me
	ck = mf
	dI = mg
	gc = mh
	gd = mi
	ge = mj
	dJ = mk
	goto cu
o:
	mN = m.G2
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	*(*int32)(unsafe.Add(a, uint32(mO))) = gt
	mP = m.G2
	mQ = m.G2
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	*(*int32)(unsafe.Add(a, uint32(mP))) = mR + 4
	mS = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(mS)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = gp
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = gq
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = dH
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = ck
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = gr
	*(*int32)(unsafe.Add(a, uint32(ag)+20)) = cm
	*(*int32)(unsafe.Add(a, uint32(ag)+24)) = dL
	*(*int32)(unsafe.Add(a, uint32(ag)+28)) = dM
	*(*int32)(unsafe.Add(a, uint32(ag)+32)) = gs
	mT = m.G2
	mU = m.G2
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = mV + 36
	goto n
cv:
	mn = m.G2
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(mn))) = mp - 4
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	dK = ms
	goto cw
cx:
	mu = m.G0
	gf = mu - 16
	m.G0 = gf
	if bo != 0 {
		goto cG
	}
	mw = *(*int32)(unsafe.Add(a, uint32(W+40)))
	mx = *(*int32)(unsafe.Add(a, uint32(W+36)))
	gg = mw - mx
	gh = W + 144
cH:
	my = *(*int32)(unsafe.Add(a, uint32(gh)))
	mz = *(*int32)(unsafe.Add(a, uint32(W+180)))
	cl = mz
	cm = gf
	dL = gg
	dM = my
	goto cy
cG:
	mv = *(*int32)(unsafe.Add(a, uint32(bo+12)))
	gg = mv
	gh = bo + 8
	goto cH
cz:
	m.StepsLeft = b - 1
	mB = Fn6324(m, cl)
	a = m.M
	b = m.StepsLeft
	mC = m.G1
	if mC == 1 {
		gp = W
		gq = cl
		gr = dI
		gs = dJ
		gt = 0
		goto o
	}
	gj = mB
	goto cA
cB:
	gk = W + 240
	mE = int32(*(*uint16)(unsafe.Add(a, uint32(gk))))
	mF = mE | 4096
	*(*uint16)(unsafe.Add(a, uint32(gk))) = uint16(mF)
	*(*int32)(unsafe.Add(a, uint32(cm)+12)) = ck
	gl = W + 260
	mG = *(*int32)(unsafe.Add(a, uint32(gl)))
	mH = *(*int32)(unsafe.Add(a, uint32(W+152)))
	mI = *(*int32)(unsafe.Add(a, uint32(W+156)))
	cn = mI
	dN = gl
	dO = mG
	dP = mH
	goto cC
cD:
	m.StepsLeft = b - 1
	mK = Fn5081(m, dO, dP, dM, dL, cn, dH, ck)
	a = m.M
	b = m.StepsLeft
	gm = 1
	mL = m.G1
	if mL == gm {
		gp = cn
		gq = dN
		gr = dO
		gs = dP
		gt = gm
		goto o
	}
	gn = mK
	goto cE
cF:
	*(*int32)(unsafe.Add(a, uint32(dN))) = gn
	m.G0 = cm + 16
	goto n
at:
	mZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aN = mZ
	co = ac + 5
	goto au
av:
	m1 = m.G1
	if m1 == 2 {
		goto cI
	}
	cp = aN
	dR = co
	dS = 1
cJ:
	m9 = m.G1
	na = m.G1
	if na == 2 {
		goto cK
	}
	gu = 0
cL:
	if base.B2i32(m9 == 0)|base.B2i32(gu == 0) != 0 {
		goto cM
	}
	gw = cp
cN:
	nj = m.G1
	if nj == 0 {
		goto cO
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	nt = m.G1
	if nt == 1 {
		s = e
		t = aM
		u = aN
		v = co
		w = ac
		x = c
		y = bm
		z = bj
		A = aL
		B = bn
		C = bk
		D = f
		E = p
		F = q
		G = 6
		goto a
	}
	aZ = gx
	goto aw
cI:
	m2 = m.G2
	m3 = m.G2
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	*(*int32)(unsafe.Add(a, uint32(m2))) = m4 - 12
	m5 = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(m5)))
	m6 = *(*int32)(unsafe.Add(a, uint32(dQ)))
	m7 = *(*int32)(unsafe.Add(a, uint32(dQ)+4))
	m8 = *(*int32)(unsafe.Add(a, uint32(dQ)+8))
	cp = m6
	dR = m7
	dS = m8
	goto cJ
cP:
	nk = m.G2
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	*(*int32)(unsafe.Add(a, uint32(nl))) = gv
	nm = m.G2
	nn = m.G2
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	*(*int32)(unsafe.Add(a, uint32(nm))) = no + 4
	np = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(np)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = cp
	*(*int32)(unsafe.Add(a, uint32(dT)+4)) = dR
	*(*int32)(unsafe.Add(a, uint32(dT)+8)) = dS
	nq = m.G2
	nr = m.G2
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	*(*int32)(unsafe.Add(a, uint32(nq))) = ns + 12
	gx = 0
	goto p
cK:
	nb = m.G2
	nc = m.G2
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	*(*int32)(unsafe.Add(a, uint32(nb))) = nd - 4
	ne = m.G2
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	gu = ng
	goto cL
cM:
	gv = 0
	m.StepsLeft = b - 1
	nh = Fn5844(m, cp, dR, dS, gv)
	a = m.M
	b = m.StepsLeft
	ni = m.G1
	if ni == 1 {
		goto cP
	}
	gw = nh
	goto cN
cO:
	gx = gw
	goto p
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aZ
	cq = ac + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cq
	gy = ac + aZ
	dU = aG + 8
	gz = -1
	if uint32(aN+ac) < uint32(dU) {
		goto cQ
	}
	gA = dU - aN
cR:
	if uint32(aG+8) < uint32(aN) {
		goto cS
	}
	dV = gA
cT:
	gB = aZ + dV
	if dV == -1 {
		goto cU
	}
	gC = gB
cV:
	nv = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = nv
	gD = cq + aZ
	nw = 0
	*(*uint8)(unsafe.Add(a, uint32(gD))) = uint8(nw)
	gE = gD
	gF = cq
	gG = cq
	gH = gB
	gI = gy
	goto ay
cQ:
	gA = gz
	goto cR
cS:
	dV = gz
	goto cT
cU:
	gC = dU
	goto cV
aA:
	gK = 1
	cw = aM + gK
	dW = bj + gK
	if dW != 0 {
		aM = cw
		f2 = cw
		f3 = cr
		ac = cs
		f4 = ct
		bj = dW
		f5 = cu
		bk = cv
		goto am
	}
	dX = cw
	dY = cw
	dZ = dW
	goto aB
aD:
	nA = *(*int32)(unsafe.Add(a, uint32(p)))
	o = nA
	cx = 25373942
	L = h + d0
	goto aE
aF:
	m.StepsLeft = b - 1
	nC = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, h, f, aW)
	a = m.M
	b = m.StepsLeft
	nD = m.G1
	if nD == 1 {
		s = e
		t = d
		u = h
		v = o
		w = cx
		x = c
		y = d1
		z = L
		A = r
		B = k
		C = l
		D = f
		E = p
		F = q
		G = 7
		goto a
	}
	i = nC
	goto aG
aH:
	switch i {
	case 0:
		goto cW
	case 1, 2, 3, 4, 5, 6, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 29, 30, 31, 32, 33, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91:
		goto cX
	case 7:
		goto cY
	case 8:
		goto cZ
	case 9:
		goto c0
	case 10:
		goto c1
	case 11:
		goto c2
	case 12:
		goto c3
	case 13:
		goto c4
	case 27:
		goto c5
	case 34:
		j = d
		N = h
		U = o
		g = cx
		T = i
		I = r
		O = k
		P = l
		goto b
	case 92:
		goto c6
	default:
	}
	nF = base.B2i32(i == 127)
	if i == 127 {
		hB = d
		hC = h
		hD = o
		hE = nF
		hF = i
		hG = r
		hH = k
		hI = l
		goto a0
	}
cX:
	nG = base.B2i32(4294967200 < uint32(i-127))
	if 4294967200 < uint32(i-127) {
		ja = d
		jb = h
		jc = o
		jd = nG
		je = i
		jf = r
		jg = k
		jh = l
		goto bv
	}
	cy = base.B2i32(uint32(d) < uint32(h))
	goto aI
c5:
	j = d
	N = h
	U = o
	g = 25281204
	T = i
	I = r
	O = k
	P = l
	goto b
cY:
	j = d
	N = h
	U = o
	g = 25301234
	T = i
	I = r
	O = k
	P = l
	goto b
cZ:
	j = d
	N = h
	U = o
	g = 25300248
	T = i
	I = r
	O = k
	P = l
	goto b
c2:
	j = d
	N = h
	U = o
	g = 25172668
	T = i
	I = r
	O = k
	P = l
	goto b
c3:
	j = d
	N = h
	U = o
	g = 25253923
	T = i
	I = r
	O = k
	P = l
	goto b
c0:
	j = d
	N = h
	U = o
	g = 25188629
	T = i
	I = r
	O = k
	P = l
	goto b
c4:
	j = d
	N = h
	U = o
	g = 25221216
	T = i
	I = r
	O = k
	P = l
	goto b
c1:
	j = d
	N = h
	U = o
	g = 25237007
	T = i
	I = r
	O = k
	P = l
	goto b
cW:
	j = d
	N = h
	U = o
	g = 25341029
	T = i
	I = r
	O = k
	P = l
	goto b
c6:
	j = d
	N = h
	U = o
	g = 25303768
	T = i
	I = r
	O = k
	P = l
	goto b
aJ:
	if cy != 0 {
		*(*int32)(unsafe.Add(a, uint32(c))) = 0
		gN = *(*int32)(unsafe.Add(a, uint32(c)+8))
		gO = h - d
		bp = base.B2i32(gN <= gO^2147483647)
		aw = gO
		ah = gN
		goto aK
	}
	ef = d
	R = d
	cF = o
	cG = cy
	bs = i
	bt = r
	a2 = k
	aP = l
	goto i
aL:
	gP = nI
	goto aM
aN:
	nJ = m.G1
	if base.B2i32(nJ == 0)|base.B2i32(n == 8) != 0 {
		goto c7
	}
c8:
	oz = m.G1
	if oz == 0 {
		ef = d
		R = h
		cF = bp
		cG = aw
		bs = i
		bt = ah
		a2 = k
		aP = l
		goto i
	}
	goto aO
c7:
	ax = 0
	nK = m.G1
	if nK == 2 {
		goto c9
	}
	X = e
	bq = ax
	d2 = 25252586
	cz = ax
	d3 = ax
	gQ = ax
	gR = ax
	gS = ax
	d4 = ax
da:
	nY = m.G1
	if nY == 2 {
		goto db
	}
	d5 = ax
dc:
	n5 = m.G1
	if n5 == 0 {
		goto dd
	}
	cA = bq
	cB = gQ
	d6 = gR
	d7 = gS
de:
	oc = m.G1
	gW = 0
	if base.B2i32(oc == gW)|base.B2i32(d5 == gW) != 0 {
		goto df
	}
	gX = cA
dg:
	of = m.G1
	if of == 0 {
		goto dh
	}
	cC = X
	d8 = gX
	d9 = d3
	ea = d4
di:
	ol = m.G1
	if base.B2i32(ol == 0)|base.B2i32(d5 == 1) != 0 {
		goto dj
	}
	g1 = cC
dk:
	oo = m.G1
	if oo == 0 {
		goto dl
	}
q:
	oy = m.G1
	if oy == 1 {
		s = e
		t = d
		u = h
		v = bp
		w = aw
		x = c
		y = i
		z = L
		A = ah
		B = k
		C = l
		D = f
		E = p
		F = q
		G = 8
		goto a
	}
	goto c8
c9:
	nL = m.G2
	nM = m.G2
	nN = *(*int32)(unsafe.Add(a, uint32(nM)))
	*(*int32)(unsafe.Add(a, uint32(nL))) = nN - 36
	nO = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(nO)))
	nP = *(*int32)(unsafe.Add(a, uint32(ai)))
	nQ = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	nR = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	nS = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	nT = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	nU = *(*int32)(unsafe.Add(a, uint32(ai)+24))
	nV = *(*int32)(unsafe.Add(a, uint32(ai)+28))
	nW = *(*int32)(unsafe.Add(a, uint32(ai)+32))
	nX = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	X = nP
	bq = nX
	d2 = nQ
	cz = nR
	d3 = nS
	gQ = nT
	gR = nU
	gS = nV
	d4 = nW
	goto da
r:
	op = m.G2
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	*(*int32)(unsafe.Add(a, uint32(oq))) = g6
	or = m.G2
	os = m.G2
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	*(*int32)(unsafe.Add(a, uint32(or))) = ot + 4
	ou = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ou)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = g2
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = g3
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = d2
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = cz
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = g4
	*(*int32)(unsafe.Add(a, uint32(aj)+20)) = cB
	*(*int32)(unsafe.Add(a, uint32(aj)+24)) = d6
	*(*int32)(unsafe.Add(a, uint32(aj)+28)) = d7
	*(*int32)(unsafe.Add(a, uint32(aj)+32)) = g5
	ov = m.G2
	ow = m.G2
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	*(*int32)(unsafe.Add(a, uint32(ov))) = ox + 36
	goto q
db:
	nZ = m.G2
	n0 = m.G2
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	*(*int32)(unsafe.Add(a, uint32(nZ))) = n1 - 4
	n2 = m.G2
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	d5 = n4
	goto dc
dd:
	n6 = m.G0
	gT = n6 - 16
	m.G0 = gT
	if bq != 0 {
		goto dm
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(X+40)))
	n9 = *(*int32)(unsafe.Add(a, uint32(X+36)))
	gU = n8 - n9
	gV = X + 144
dn:
	oa = *(*int32)(unsafe.Add(a, uint32(gV)))
	ob = *(*int32)(unsafe.Add(a, uint32(X+180)))
	cA = ob
	cB = gT
	d6 = gU
	d7 = oa
	goto de
dm:
	n7 = *(*int32)(unsafe.Add(a, uint32(bq+12)))
	gU = n7
	gV = bq + 8
	goto dn
df:
	m.StepsLeft = b - 1
	od = Fn6324(m, cA)
	a = m.M
	b = m.StepsLeft
	oe = m.G1
	if oe == 1 {
		g2 = X
		g3 = cA
		g4 = d3
		g5 = d4
		g6 = 0
		goto r
	}
	gX = od
	goto dg
dh:
	gY = X + 240
	og = int32(*(*uint16)(unsafe.Add(a, uint32(gY))))
	oh = og | 4096
	*(*uint16)(unsafe.Add(a, uint32(gY))) = uint16(oh)
	*(*int32)(unsafe.Add(a, uint32(cB)+12)) = cz
	gZ = X + 260
	oi = *(*int32)(unsafe.Add(a, uint32(gZ)))
	oj = *(*int32)(unsafe.Add(a, uint32(X+152)))
	ok = *(*int32)(unsafe.Add(a, uint32(X+156)))
	cC = ok
	d8 = gZ
	d9 = oi
	ea = oj
	goto di
dj:
	m.StepsLeft = b - 1
	om = Fn5081(m, d9, ea, d7, d6, cC, d2, cz)
	a = m.M
	b = m.StepsLeft
	g0 = 1
	on = m.G1
	if on == g0 {
		g2 = cC
		g3 = d8
		g4 = d9
		g5 = ea
		g6 = g0
		goto r
	}
	g1 = om
	goto dk
dl:
	*(*int32)(unsafe.Add(a, uint32(d8))) = g1
	m.G0 = cB + 16
	goto q
aP:
	oB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g7 = aw + ah
	cD = g7 + 1
	a0 = g7
	aO = oB
	goto aQ
aR:
	oD = m.G1
	if oD == 2 {
		goto do
	}
	cE = aO
	ec = cD
	ed = 1
dp:
	oL = m.G1
	oM = m.G1
	if oM == 2 {
		goto dq
	}
	g8 = 0
dr:
	if base.B2i32(oL == 0)|base.B2i32(g8 == 0) != 0 {
		goto ds
	}
	ha = cE
dt:
	oV = m.G1
	if oV == 0 {
		goto du
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	o5 = m.G1
	if o5 == 1 {
		s = e
		t = d
		u = h
		v = cD
		w = aw
		x = c
		y = a0
		z = L
		A = ah
		B = k
		C = aO
		D = f
		E = p
		F = q
		G = 9
		goto a
	}
	a1 = hb
	goto aS
do:
	oE = m.G2
	oF = m.G2
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	*(*int32)(unsafe.Add(a, uint32(oE))) = oG - 12
	oH = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(oH)))
	oI = *(*int32)(unsafe.Add(a, uint32(eb)))
	oJ = *(*int32)(unsafe.Add(a, uint32(eb)+4))
	oK = *(*int32)(unsafe.Add(a, uint32(eb)+8))
	cE = oI
	ec = oJ
	ed = oK
	goto dp
dv:
	oW = m.G2
	oX = *(*int32)(unsafe.Add(a, uint32(oW)))
	*(*int32)(unsafe.Add(a, uint32(oX))) = g9
	oY = m.G2
	oZ = m.G2
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	*(*int32)(unsafe.Add(a, uint32(oY))) = o0 + 4
	o1 = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(o1)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = cE
	*(*int32)(unsafe.Add(a, uint32(ee)+4)) = ec
	*(*int32)(unsafe.Add(a, uint32(ee)+8)) = ed
	o2 = m.G2
	o3 = m.G2
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	*(*int32)(unsafe.Add(a, uint32(o2))) = o4 + 12
	hb = 0
	goto s
dq:
	oN = m.G2
	oO = m.G2
	oP = *(*int32)(unsafe.Add(a, uint32(oO)))
	*(*int32)(unsafe.Add(a, uint32(oN))) = oP - 4
	oQ = m.G2
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)))
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	g8 = oS
	goto dr
ds:
	g9 = 0
	m.StepsLeft = b - 1
	oT = Fn5844(m, cE, ec, ed, g9)
	a = m.M
	b = m.StepsLeft
	oU = m.G1
	if oU == 1 {
		goto dv
	}
	ha = oT
	goto dt
du:
	hb = ha
	goto s
aT:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a1
	hc = 0
	hd = base.B2i32(aw == hc)
	if hd == hc {
		goto dw
	}
	hh = ah
	hi = hd
dx:
	hj = a1 + a0
	o8 = 0
	*(*uint8)(unsafe.Add(a, uint32(hj))) = uint8(o8)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a0
	hk = hj
	hl = hh
	hm = hi
	goto aU
dw:
	he = -1
	if uint32(ah+aO) < uint32(d) {
		goto dy
	}
	hf = d - aO
dz:
	if uint32(d) < uint32(aO) {
		goto dA
	}
	br = hf
dB:
	o7 = base.B2i32(br == -1)
	if br == -1 {
		goto dC
	}
	hg = br + a1
dD:
	base.MemoryCopy(m, a1+ah, hg, aw)
	hh = br
	hi = o7
	goto dx
dy:
	hf = he
	goto dz
dA:
	br = he
	goto dB
dC:
	hg = d
	goto dD
aV:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	pa = base.B2i32(R == L)
	if R == L {
		bH = pa
		bI = R
		bJ = cF
		bK = cG
		bL = bs
		bM = bt
		bN = a2
		bO = aP
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bv = L - R
	pb = base.B2i32(bv^2147483647 < bu)
	if bv^2147483647 < bu {
		cW = bv
		cX = R
		cY = pb
		cZ = bu
		c0 = bs
		c1 = bt
		c2 = a2
		c3 = aP
		goto bj
	}
	pc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hn = bv + bu
	bw = bv
	cH = hn + 1
	a3 = bu
	aQ = hn
	ay = pc
	goto aW
aX:
	pe = m.G1
	if pe == 2 {
		goto dE
	}
	cI = ay
	eh = cH
	ei = 1
dF:
	pm = m.G1
	pn = m.G1
	if pn == 2 {
		goto dG
	}
	ho = 0
dH:
	if base.B2i32(pm == 0)|base.B2i32(ho == 0) != 0 {
		goto dI
	}
	hq = cI
dJ:
	pw = m.G1
	if pw == 0 {
		goto dK
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	pG = m.G1
	if pG == 1 {
		s = e
		t = bw
		u = R
		v = cH
		w = a3
		x = c
		y = aQ
		z = L
		A = ay
		B = a2
		C = aP
		D = f
		E = p
		F = q
		G = 10
		goto a
	}
	aR = hr
	goto aY
dE:
	pf = m.G2
	pg = m.G2
	ph = *(*int32)(unsafe.Add(a, uint32(pg)))
	*(*int32)(unsafe.Add(a, uint32(pf))) = ph - 12
	pi = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(pi)))
	pj = *(*int32)(unsafe.Add(a, uint32(eg)))
	pk = *(*int32)(unsafe.Add(a, uint32(eg)+4))
	pl = *(*int32)(unsafe.Add(a, uint32(eg)+8))
	cI = pj
	eh = pk
	ei = pl
	goto dF
dL:
	px = m.G2
	py = *(*int32)(unsafe.Add(a, uint32(px)))
	*(*int32)(unsafe.Add(a, uint32(py))) = hp
	pz = m.G2
	pA = m.G2
	pB = *(*int32)(unsafe.Add(a, uint32(pA)))
	*(*int32)(unsafe.Add(a, uint32(pz))) = pB + 4
	pC = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(pC)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = cI
	*(*int32)(unsafe.Add(a, uint32(ej)+4)) = eh
	*(*int32)(unsafe.Add(a, uint32(ej)+8)) = ei
	pD = m.G2
	pE = m.G2
	pF = *(*int32)(unsafe.Add(a, uint32(pE)))
	*(*int32)(unsafe.Add(a, uint32(pD))) = pF + 12
	hr = 0
	goto t
dG:
	po = m.G2
	pp = m.G2
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	*(*int32)(unsafe.Add(a, uint32(po))) = pq - 4
	pr = m.G2
	ps = *(*int32)(unsafe.Add(a, uint32(pr)))
	pt = *(*int32)(unsafe.Add(a, uint32(ps)))
	ho = pt
	goto dH
dI:
	hp = 0
	m.StepsLeft = b - 1
	pu = Fn5844(m, cI, eh, ei, hp)
	a = m.M
	b = m.StepsLeft
	pv = m.G1
	if pv == 1 {
		goto dL
	}
	hq = pu
	goto dJ
dK:
	hr = hq
	goto t
aZ:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aR
	hs = 0
	ht = base.B2i32(bw == hs)
	if ht == hs {
		goto dM
	}
	hx = R
	hy = a3
	hz = ht
dN:
	hA = aR + aQ
	pJ = 0
	*(*uint8)(unsafe.Add(a, uint32(hA))) = uint8(pJ)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aQ
	bH = hA
	bI = hx
	bJ = aR
	bK = hy
	bL = aQ
	bM = ay
	bN = hz
	bO = aP
	goto c
dM:
	hu = -1
	if uint32(a3+ay) < uint32(R) {
		goto dO
	}
	hv = R - ay
dP:
	if uint32(R) < uint32(ay) {
		goto dQ
	}
	cJ = hv
dR:
	hw = aR + cJ
	pI = base.B2i32(cJ == -1)
	if cJ == -1 {
		goto dS
	}
	ek = hw
dT:
	base.MemoryCopy(m, aR+a3, ek, bw)
	hx = ek
	hy = pI
	hz = hw
	goto dN
dO:
	hv = hu
	goto dP
dQ:
	cJ = hu
	goto dR
dS:
	ek = R
	goto dT
a1:
	hJ = hE
	goto a2
a3:
	cK = U
	goto a4
a5:
	if cK != 0 {
		ey = j
		ez = N
		cR = cK
		bA = T
		bB = I
		bC = O
		bD = P
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	hK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hL = N - j
	az = hL
	bx = base.B2i32(hK <= hL^2147483647)
	ak = hK
	goto a6
a7:
	hM = pN
	goto a8
a9:
	pO = m.G1
	if base.B2i32(pO == 0)|base.B2i32(n == 11) != 0 {
		goto dU
	}
dV:
	qE = m.G1
	if qE == 0 {
		ey = j
		ez = az
		cR = bx
		bA = ak
		bB = I
		bC = O
		bD = P
		goto j
	}
	goto ba
dU:
	aA = 0
	pP = m.G1
	if pP == 2 {
		goto dW
	}
	Y = e
	by = aA
	el = 25252586
	cL = aA
	em = aA
	hN = aA
	hO = aA
	hP = aA
	en = aA
dX:
	p3 = m.G1
	if p3 == 2 {
		goto dY
	}
	eo = aA
dZ:
	qa = m.G1
	if qa == 0 {
		goto d0
	}
	cM = by
	cN = hN
	ep = hO
	eq = hP
d1:
	qh = m.G1
	hT = 0
	if base.B2i32(qh == hT)|base.B2i32(eo == hT) != 0 {
		goto d2
	}
	hU = cM
d3:
	qk = m.G1
	if qk == 0 {
		goto d4
	}
	cO = Y
	er = hU
	es = em
	et = en
d5:
	qq = m.G1
	if base.B2i32(qq == 0)|base.B2i32(eo == 1) != 0 {
		goto d6
	}
	hY = cO
d7:
	qt = m.G1
	if qt == 0 {
		goto d8
	}
u:
	qD = m.G1
	if qD == 1 {
		s = e
		t = j
		u = az
		v = bx
		w = g
		x = c
		y = ak
		z = L
		A = I
		B = O
		C = P
		D = f
		E = p
		F = q
		G = 11
		goto a
	}
	goto dV
dW:
	pQ = m.G2
	pR = m.G2
	pS = *(*int32)(unsafe.Add(a, uint32(pR)))
	*(*int32)(unsafe.Add(a, uint32(pQ))) = pS - 36
	pT = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(pT)))
	pU = *(*int32)(unsafe.Add(a, uint32(al)))
	pV = *(*int32)(unsafe.Add(a, uint32(al)+8))
	pW = *(*int32)(unsafe.Add(a, uint32(al)+12))
	pX = *(*int32)(unsafe.Add(a, uint32(al)+16))
	pY = *(*int32)(unsafe.Add(a, uint32(al)+20))
	pZ = *(*int32)(unsafe.Add(a, uint32(al)+24))
	p0 = *(*int32)(unsafe.Add(a, uint32(al)+28))
	p1 = *(*int32)(unsafe.Add(a, uint32(al)+32))
	p2 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	Y = pU
	by = p2
	el = pV
	cL = pW
	em = pX
	hN = pY
	hO = pZ
	hP = p0
	en = p1
	goto dX
v:
	qu = m.G2
	qv = *(*int32)(unsafe.Add(a, uint32(qu)))
	*(*int32)(unsafe.Add(a, uint32(qv))) = h3
	qw = m.G2
	qx = m.G2
	qy = *(*int32)(unsafe.Add(a, uint32(qx)))
	*(*int32)(unsafe.Add(a, uint32(qw))) = qy + 4
	qz = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(qz)))
	*(*int32)(unsafe.Add(a, uint32(am))) = hZ
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = h0
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = el
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = cL
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = h1
	*(*int32)(unsafe.Add(a, uint32(am)+20)) = cN
	*(*int32)(unsafe.Add(a, uint32(am)+24)) = ep
	*(*int32)(unsafe.Add(a, uint32(am)+28)) = eq
	*(*int32)(unsafe.Add(a, uint32(am)+32)) = h2
	qA = m.G2
	qB = m.G2
	qC = *(*int32)(unsafe.Add(a, uint32(qB)))
	*(*int32)(unsafe.Add(a, uint32(qA))) = qC + 36
	goto u
dY:
	p4 = m.G2
	p5 = m.G2
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)))
	*(*int32)(unsafe.Add(a, uint32(p4))) = p6 - 4
	p7 = m.G2
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)))
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)))
	eo = p9
	goto dZ
d0:
	qb = m.G0
	hQ = qb - 16
	m.G0 = hQ
	if by != 0 {
		goto d9
	}
	qd = *(*int32)(unsafe.Add(a, uint32(Y+40)))
	qe = *(*int32)(unsafe.Add(a, uint32(Y+36)))
	hR = qd - qe
	hS = Y + 144
ea:
	qf = *(*int32)(unsafe.Add(a, uint32(hS)))
	qg = *(*int32)(unsafe.Add(a, uint32(Y+180)))
	cM = qg
	cN = hQ
	ep = hR
	eq = qf
	goto d1
d9:
	qc = *(*int32)(unsafe.Add(a, uint32(by+12)))
	hR = qc
	hS = by + 8
	goto ea
d2:
	m.StepsLeft = b - 1
	qi = Fn6324(m, cM)
	a = m.M
	b = m.StepsLeft
	qj = m.G1
	if qj == 1 {
		hZ = Y
		h0 = cM
		h1 = em
		h2 = en
		h3 = 0
		goto v
	}
	hU = qi
	goto d3
d4:
	hV = Y + 240
	ql = int32(*(*uint16)(unsafe.Add(a, uint32(hV))))
	qm = ql | 4096
	*(*uint16)(unsafe.Add(a, uint32(hV))) = uint16(qm)
	*(*int32)(unsafe.Add(a, uint32(cN)+12)) = cL
	hW = Y + 260
	qn = *(*int32)(unsafe.Add(a, uint32(hW)))
	qo = *(*int32)(unsafe.Add(a, uint32(Y+152)))
	qp = *(*int32)(unsafe.Add(a, uint32(Y+156)))
	cO = qp
	er = hW
	es = qn
	et = qo
	goto d5
d6:
	m.StepsLeft = b - 1
	qr = Fn5081(m, es, et, eq, ep, cO, el, cL)
	a = m.M
	b = m.StepsLeft
	hX = 1
	qs = m.G1
	if qs == hX {
		hZ = cO
		h0 = er
		h1 = es
		h2 = et
		h3 = hX
		goto v
	}
	hY = qr
	goto d7
d8:
	*(*int32)(unsafe.Add(a, uint32(er))) = hY
	m.G0 = cN + 16
	goto u
bb:
	qG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h4 = az + ak
	a4 = h4
	cP = h4 + 1
	aS = qG
	goto bc
bd:
	qI = m.G1
	if qI == 2 {
		goto eb
	}
	cQ = aS
	ev = cP
	ew = 1
ec:
	qQ = m.G1
	qR = m.G1
	if qR == 2 {
		goto ed
	}
	h5 = 0
ee:
	if base.B2i32(qQ == 0)|base.B2i32(h5 == 0) != 0 {
		goto ef
	}
	h7 = cQ
eg:
	q0 = m.G1
	if q0 == 0 {
		goto eh
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	ra = m.G1
	if ra == 1 {
		s = e
		t = j
		u = az
		v = a4
		w = g
		x = c
		y = ak
		z = L
		A = I
		B = cP
		C = aS
		D = f
		E = p
		F = q
		G = 12
		goto a
	}
	a5 = h8
	goto be
eb:
	qJ = m.G2
	qK = m.G2
	qL = *(*int32)(unsafe.Add(a, uint32(qK)))
	*(*int32)(unsafe.Add(a, uint32(qJ))) = qL - 12
	qM = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(qM)))
	qN = *(*int32)(unsafe.Add(a, uint32(eu)))
	qO = *(*int32)(unsafe.Add(a, uint32(eu)+4))
	qP = *(*int32)(unsafe.Add(a, uint32(eu)+8))
	cQ = qN
	ev = qO
	ew = qP
	goto ec
ei:
	q1 = m.G2
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)))
	*(*int32)(unsafe.Add(a, uint32(q2))) = h6
	q3 = m.G2
	q4 = m.G2
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)))
	*(*int32)(unsafe.Add(a, uint32(q3))) = q5 + 4
	q6 = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(q6)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = cQ
	*(*int32)(unsafe.Add(a, uint32(ex)+4)) = ev
	*(*int32)(unsafe.Add(a, uint32(ex)+8)) = ew
	q7 = m.G2
	q8 = m.G2
	q9 = *(*int32)(unsafe.Add(a, uint32(q8)))
	*(*int32)(unsafe.Add(a, uint32(q7))) = q9 + 12
	h8 = 0
	goto w
ed:
	qS = m.G2
	qT = m.G2
	qU = *(*int32)(unsafe.Add(a, uint32(qT)))
	*(*int32)(unsafe.Add(a, uint32(qS))) = qU - 4
	qV = m.G2
	qW = *(*int32)(unsafe.Add(a, uint32(qV)))
	qX = *(*int32)(unsafe.Add(a, uint32(qW)))
	h5 = qX
	goto ee
ef:
	h6 = 0
	m.StepsLeft = b - 1
	qY = Fn5844(m, cQ, ev, ew, h6)
	a = m.M
	b = m.StepsLeft
	qZ = m.G1
	if qZ == 1 {
		goto ei
	}
	h7 = qY
	goto eg
eh:
	h8 = h7
	goto w
bf:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a5
	h9 = 0
	ia = base.B2i32(az == h9)
	if ia == h9 {
		goto ej
	}
	ie = ak
	ig = ia
ek:
	ih = a4 + a5
	rd = 0
	*(*uint8)(unsafe.Add(a, uint32(ih))) = uint8(rd)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a4
	ii = ih
	ij = ie
	ik = ig
	goto bg
ej:
	ib = -1
	if uint32(ak+aS) < uint32(j) {
		goto el
	}
	ic = j - aS
em:
	if uint32(j) < uint32(aS) {
		goto en
	}
	bz = ic
eo:
	rc = base.B2i32(bz == -1)
	if bz == -1 {
		goto ep
	}
	id = a5 + bz
eq:
	base.MemoryCopy(m, ak+a5, id, az)
	ie = bz
	ig = rc
	goto ek
el:
	ic = ib
	goto em
en:
	bz = ib
	goto eo
ep:
	id = j
	goto eq
bh:
	if g&3 == 0 {
		a6 = g
		goto e
	}
	rf = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if rf == 0 {
		goto er
	}
	cS = g + 1
	if cS&3 == 0 {
		a6 = cS
		goto e
	}
	rg = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	if rg == 0 {
		bE = cS
		goto f
	}
	cT = g + 2
	if cT&3 == 0 {
		a6 = cT
		goto e
	}
	rh = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	if rh == 0 {
		bE = cT
		goto f
	}
	il = 3
	cU = g + il
	if cU&il == 0 {
		a6 = cU
		goto e
	}
	ri = int32(*(*uint8)(unsafe.Add(a, uint32(cU))))
	if ri == 0 {
		bE = cU
		goto f
	}
	eA = g + 4
	if eA&3 != 0 {
		bE = eA
		goto f
	}
	a6 = eA
e:
	im = a6 - 5
	in = a6 - 4
es:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	io = 4
	ip = im + io
	eB = in + io
	iq = *(*int32)(unsafe.Add(a, uint32(eB)))
	ir = -2139062144
	if (16843008-iq|iq)&ir == ir {
		im = ip
		in = eB
		goto es
	}
	is = ip
	eC = eB
et:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	it = 1
	iu = is + it
	rj = int32(*(*uint8)(unsafe.Add(a, uint32(eC))))
	if rj != 0 {
		is = iu
		eC = eC + it
		goto et
	}
	bE = iu
f:
	aB = bE - g
eu:
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = eD
	rk = base.B2i32(aB == eD)
	if aB == eD {
		bH = aB
		bI = rk
		bJ = cR
		bK = g
		bL = bA
		bM = bB
		bN = bC
		bO = bD
		goto c
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iv = base.B2i32(cV <= aB^2147483647)
	if cV <= aB^2147483647 {
		a7 = aB
		aT = cV
		iQ = iv
		aU = g
		iR = bA
		iS = bB
		eN = bC
		eO = bD
		goto bm
	}
	iw = aB
	ix = cV
	iy = iv
	goto bi
er:
	aB = 0
	goto eu
bk:
	aC = 0
	rm = m.G1
	if rm == 2 {
		goto ev
	}
	Z = e
	bF = aC
	eE = 25252586
	c4 = aC
	eF = aC
	iz = aC
	iA = aC
	iB = aC
	eG = aC
ew:
	rA = m.G1
	if rA == 2 {
		goto ex
	}
	eH = aC
ey:
	rH = m.G1
	if rH == 0 {
		goto ez
	}
	c5 = bF
	c6 = iz
	eI = iA
	eJ = iB
eA:
	rO = m.G1
	iF = 0
	if base.B2i32(rO == iF)|base.B2i32(eH == iF) != 0 {
		goto eB
	}
	iG = c5
eC:
	rR = m.G1
	if rR == 0 {
		goto eD
	}
	c7 = Z
	eK = iG
	eL = eF
	eM = eG
eE:
	rX = m.G1
	if base.B2i32(rX == 0)|base.B2i32(eH == 1) != 0 {
		goto eF
	}
	iK = c7
eG:
	r0 = m.G1
	if r0 == 0 {
		goto eH
	}
x:
	sa = m.G1
	if sa == 1 {
		s = e
		t = cW
		u = cX
		v = cY
		w = cZ
		x = c
		y = c0
		z = L
		A = c1
		B = c2
		C = c3
		D = f
		E = p
		F = q
		G = 13
		goto a
	}
	goto bl
ev:
	rn = m.G2
	ro = m.G2
	rp = *(*int32)(unsafe.Add(a, uint32(ro)))
	*(*int32)(unsafe.Add(a, uint32(rn))) = rp - 36
	rq = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(rq)))
	rr = *(*int32)(unsafe.Add(a, uint32(an)))
	rs = *(*int32)(unsafe.Add(a, uint32(an)+8))
	rt = *(*int32)(unsafe.Add(a, uint32(an)+12))
	ru = *(*int32)(unsafe.Add(a, uint32(an)+16))
	rv = *(*int32)(unsafe.Add(a, uint32(an)+20))
	rw = *(*int32)(unsafe.Add(a, uint32(an)+24))
	rx = *(*int32)(unsafe.Add(a, uint32(an)+28))
	ry = *(*int32)(unsafe.Add(a, uint32(an)+32))
	rz = *(*int32)(unsafe.Add(a, uint32(an)+4))
	Z = rr
	bF = rz
	eE = rs
	c4 = rt
	eF = ru
	iz = rv
	iA = rw
	iB = rx
	eG = ry
	goto ew
y:
	r1 = m.G2
	r2 = *(*int32)(unsafe.Add(a, uint32(r1)))
	*(*int32)(unsafe.Add(a, uint32(r2))) = iP
	r3 = m.G2
	r4 = m.G2
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)))
	*(*int32)(unsafe.Add(a, uint32(r3))) = r5 + 4
	r6 = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(r6)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = iL
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = iM
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = eE
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = c4
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = iN
	*(*int32)(unsafe.Add(a, uint32(ao)+20)) = c6
	*(*int32)(unsafe.Add(a, uint32(ao)+24)) = eI
	*(*int32)(unsafe.Add(a, uint32(ao)+28)) = eJ
	*(*int32)(unsafe.Add(a, uint32(ao)+32)) = iO
	r7 = m.G2
	r8 = m.G2
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)))
	*(*int32)(unsafe.Add(a, uint32(r7))) = r9 + 36
	goto x
ex:
	rB = m.G2
	rC = m.G2
	rD = *(*int32)(unsafe.Add(a, uint32(rC)))
	*(*int32)(unsafe.Add(a, uint32(rB))) = rD - 4
	rE = m.G2
	rF = *(*int32)(unsafe.Add(a, uint32(rE)))
	rG = *(*int32)(unsafe.Add(a, uint32(rF)))
	eH = rG
	goto ey
ez:
	rI = m.G0
	iC = rI - 16
	m.G0 = iC
	if bF != 0 {
		goto eI
	}
	rK = *(*int32)(unsafe.Add(a, uint32(Z+40)))
	rL = *(*int32)(unsafe.Add(a, uint32(Z+36)))
	iD = rK - rL
	iE = Z + 144
eJ:
	rM = *(*int32)(unsafe.Add(a, uint32(iE)))
	rN = *(*int32)(unsafe.Add(a, uint32(Z+180)))
	c5 = rN
	c6 = iC
	eI = iD
	eJ = rM
	goto eA
eI:
	rJ = *(*int32)(unsafe.Add(a, uint32(bF+12)))
	iD = rJ
	iE = bF + 8
	goto eJ
eB:
	m.StepsLeft = b - 1
	rP = Fn6324(m, c5)
	a = m.M
	b = m.StepsLeft
	rQ = m.G1
	if rQ == 1 {
		iL = Z
		iM = c5
		iN = eF
		iO = eG
		iP = 0
		goto y
	}
	iG = rP
	goto eC
eD:
	iH = Z + 240
	rS = int32(*(*uint16)(unsafe.Add(a, uint32(iH))))
	rT = rS | 4096
	*(*uint16)(unsafe.Add(a, uint32(iH))) = uint16(rT)
	*(*int32)(unsafe.Add(a, uint32(c6)+12)) = c4
	iI = Z + 260
	rU = *(*int32)(unsafe.Add(a, uint32(iI)))
	rV = *(*int32)(unsafe.Add(a, uint32(Z+152)))
	rW = *(*int32)(unsafe.Add(a, uint32(Z+156)))
	c7 = rW
	eK = iI
	eL = rU
	eM = rV
	goto eE
eF:
	m.StepsLeft = b - 1
	rY = Fn5081(m, eL, eM, eJ, eI, c7, eE, c4)
	a = m.M
	b = m.StepsLeft
	iJ = 1
	rZ = m.G1
	if rZ == iJ {
		iL = c7
		iM = eK
		iN = eL
		iO = eM
		iP = iJ
		goto y
	}
	iK = rY
	goto eG
eH:
	*(*int32)(unsafe.Add(a, uint32(eK))) = iK
	m.G0 = c6 + 16
	goto x
bn:
	sd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	iT = a7 + aT
	c8 = iT + 1
	bG = iT
	aV = sd
	goto bo
bp:
	sf = m.G1
	if sf == 2 {
		goto eK
	}
	c9 = aV
	eQ = c8
	eR = 1
eL:
	sn = m.G1
	so = m.G1
	if so == 2 {
		goto eM
	}
	iU = 0
eN:
	if base.B2i32(sn == 0)|base.B2i32(iU == 0) != 0 {
		goto eO
	}
	iW = c9
eP:
	sx = m.G1
	if sx == 0 {
		goto eQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	sH = m.G1
	if sH == 1 {
		s = e
		t = a7
		u = aT
		v = c8
		w = aU
		x = c
		y = bG
		z = L
		A = aV
		B = eN
		C = eO
		D = f
		E = p
		F = q
		G = 14
		goto a
	}
	a8 = iX
	goto bq
eK:
	sg = m.G2
	sh = m.G2
	si = *(*int32)(unsafe.Add(a, uint32(sh)))
	*(*int32)(unsafe.Add(a, uint32(sg))) = si - 12
	sj = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(sj)))
	sk = *(*int32)(unsafe.Add(a, uint32(eP)))
	sl = *(*int32)(unsafe.Add(a, uint32(eP)+4))
	sm = *(*int32)(unsafe.Add(a, uint32(eP)+8))
	c9 = sk
	eQ = sl
	eR = sm
	goto eL
eR:
	sy = m.G2
	sz = *(*int32)(unsafe.Add(a, uint32(sy)))
	*(*int32)(unsafe.Add(a, uint32(sz))) = iV
	sA = m.G2
	sB = m.G2
	sC = *(*int32)(unsafe.Add(a, uint32(sB)))
	*(*int32)(unsafe.Add(a, uint32(sA))) = sC + 4
	sD = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(sD)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = c9
	*(*int32)(unsafe.Add(a, uint32(eS)+4)) = eQ
	*(*int32)(unsafe.Add(a, uint32(eS)+8)) = eR
	sE = m.G2
	sF = m.G2
	sG = *(*int32)(unsafe.Add(a, uint32(sF)))
	*(*int32)(unsafe.Add(a, uint32(sE))) = sG + 12
	iX = 0
	goto z
eM:
	sp = m.G2
	sq = m.G2
	sr = *(*int32)(unsafe.Add(a, uint32(sq)))
	*(*int32)(unsafe.Add(a, uint32(sp))) = sr - 4
	ss = m.G2
	st = *(*int32)(unsafe.Add(a, uint32(ss)))
	su = *(*int32)(unsafe.Add(a, uint32(st)))
	iU = su
	goto eN
eO:
	iV = 0
	m.StepsLeft = b - 1
	sv = Fn5844(m, c9, eQ, eR, iV)
	a = m.M
	b = m.StepsLeft
	sw = m.G1
	if sw == 1 {
		goto eR
	}
	iW = sv
	goto eP
eQ:
	iX = iW
	goto z
br:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a8
	iY = 0
	iZ = base.B2i32(a7 == iY)
	if iZ == iY {
		goto eS
	}
	i3 = aT
	i4 = iZ
eT:
	i5 = a8 + bG
	sJ = 0
	*(*uint8)(unsafe.Add(a, uint32(i5))) = uint8(sJ)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bG
	i6 = i5
	i7 = i3
	i8 = i4
	goto bs
eS:
	i0 = -1
	if uint32(aT+aV) < uint32(aU) {
		goto eU
	}
	i1 = aU - aV
eV:
	if uint32(aU) < uint32(aV) {
		goto eW
	}
	eT = i1
eX:
	i2 = a8 + eT
	if eT == -1 {
		goto eY
	}
	eU = i2
eZ:
	base.MemoryCopy(m, aT+a8, eU, a7)
	i3 = eU
	i4 = i2
	goto eT
eU:
	i1 = i0
	goto eV
eW:
	eT = i0
	goto eX
eY:
	eU = aU
	goto eZ
bt:
	i9 = bH
	goto bu
bw:
	ji = jb
	goto bx
by:
	jj = base.B2i32(uint32(aD) < uint32(f))
	if uint32(aD) < uint32(f) {
		S = aa
		Q = aD
		be = bP
		dj = da
		aH = a9
		dk = jj
		aI = bQ
		ar = bR
		aJ = bS
		goto R
	}
	jk = jj
	goto bz
bA:
	if uint32(aD) <= uint32(aa) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	jl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	jm = aD - aa
	db = base.B2i32(jl <= jm^2147483647)
	ba = jm
	bb = jl
	goto bB
bC:
	jn = sO
	goto bD
bE:
	sP = m.G1
	if base.B2i32(sP == 0)|base.B2i32(n == 15) != 0 {
		goto e0
	}
e1:
	tF = m.G1
	if tF == 0 {
		goto d
	}
	goto bF
e0:
	aE = 0
	sQ = m.G1
	if sQ == 2 {
		goto e2
	}
	ab = e
	bT = aE
	eW = 25252586
	dc = aE
	eX = aE
	jo = aE
	jp = aE
	jq = aE
	eY = aE
e3:
	s4 = m.G1
	if s4 == 2 {
		goto e4
	}
	eZ = aE
e5:
	tb = m.G1
	if tb == 0 {
		goto e6
	}
	dd = bT
	de = jo
	e0 = jp
	e1 = jq
e7:
	ti = m.G1
	ju = 0
	if base.B2i32(ti == ju)|base.B2i32(eZ == ju) != 0 {
		goto e8
	}
	jv = dd
e9:
	tl = m.G1
	if tl == 0 {
		goto fa
	}
	df = ab
	e2 = jv
	e3 = eX
	e4 = eY
fb:
	tr = m.G1
	if base.B2i32(tr == 0)|base.B2i32(eZ == 1) != 0 {
		goto fc
	}
	jz = df
fd:
	tu = m.G1
	if tu == 0 {
		goto fe
	}
A:
	tE = m.G1
	if tE == 1 {
		s = e
		t = aa
		u = db
		v = bP
		w = ba
		x = c
		y = a9
		z = bb
		A = bQ
		B = bR
		C = bS
		D = f
		E = p
		F = q
		G = 15
		goto a
	}
	goto e1
e2:
	sR = m.G2
	sS = m.G2
	sT = *(*int32)(unsafe.Add(a, uint32(sS)))
	*(*int32)(unsafe.Add(a, uint32(sR))) = sT - 36
	sU = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(sU)))
	sV = *(*int32)(unsafe.Add(a, uint32(ap)))
	sW = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	sX = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	sY = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	sZ = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	s0 = *(*int32)(unsafe.Add(a, uint32(ap)+24))
	s1 = *(*int32)(unsafe.Add(a, uint32(ap)+28))
	s2 = *(*int32)(unsafe.Add(a, uint32(ap)+32))
	s3 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	ab = sV
	bT = s3
	eW = sW
	dc = sX
	eX = sY
	jo = sZ
	jp = s0
	jq = s1
	eY = s2
	goto e3
B:
	tv = m.G2
	tw = *(*int32)(unsafe.Add(a, uint32(tv)))
	*(*int32)(unsafe.Add(a, uint32(tw))) = jE
	tx = m.G2
	ty = m.G2
	tz = *(*int32)(unsafe.Add(a, uint32(ty)))
	*(*int32)(unsafe.Add(a, uint32(tx))) = tz + 4
	tA = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(tA)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = jA
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = jB
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = eW
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = dc
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = jC
	*(*int32)(unsafe.Add(a, uint32(aq)+20)) = de
	*(*int32)(unsafe.Add(a, uint32(aq)+24)) = e0
	*(*int32)(unsafe.Add(a, uint32(aq)+28)) = e1
	*(*int32)(unsafe.Add(a, uint32(aq)+32)) = jD
	tB = m.G2
	tC = m.G2
	tD = *(*int32)(unsafe.Add(a, uint32(tC)))
	*(*int32)(unsafe.Add(a, uint32(tB))) = tD + 36
	goto A
e4:
	s5 = m.G2
	s6 = m.G2
	s7 = *(*int32)(unsafe.Add(a, uint32(s6)))
	*(*int32)(unsafe.Add(a, uint32(s5))) = s7 - 4
	s8 = m.G2
	s9 = *(*int32)(unsafe.Add(a, uint32(s8)))
	ta = *(*int32)(unsafe.Add(a, uint32(s9)))
	eZ = ta
	goto e5
e6:
	tc = m.G0
	jr = tc - 16
	m.G0 = jr
	if bT != 0 {
		goto ff
	}
	te = *(*int32)(unsafe.Add(a, uint32(ab+40)))
	tf = *(*int32)(unsafe.Add(a, uint32(ab+36)))
	js = te - tf
	jt = ab + 144
fg:
	tg = *(*int32)(unsafe.Add(a, uint32(jt)))
	th = *(*int32)(unsafe.Add(a, uint32(ab+180)))
	dd = th
	de = jr
	e0 = js
	e1 = tg
	goto e7
ff:
	td = *(*int32)(unsafe.Add(a, uint32(bT+12)))
	js = td
	jt = bT + 8
	goto fg
e8:
	m.StepsLeft = b - 1
	tj = Fn6324(m, dd)
	a = m.M
	b = m.StepsLeft
	tk = m.G1
	if tk == 1 {
		jA = ab
		jB = dd
		jC = eX
		jD = eY
		jE = 0
		goto B
	}
	jv = tj
	goto e9
fa:
	jw = ab + 240
	tm = int32(*(*uint16)(unsafe.Add(a, uint32(jw))))
	tn = tm | 4096
	*(*uint16)(unsafe.Add(a, uint32(jw))) = uint16(tn)
	*(*int32)(unsafe.Add(a, uint32(de)+12)) = dc
	jx = ab + 260
	to = *(*int32)(unsafe.Add(a, uint32(jx)))
	tp = *(*int32)(unsafe.Add(a, uint32(ab+152)))
	tq = *(*int32)(unsafe.Add(a, uint32(ab+156)))
	df = tq
	e2 = jx
	e3 = to
	e4 = tp
	goto fb
fc:
	m.StepsLeft = b - 1
	ts = Fn5081(m, e3, e4, e1, e0, df, eW, dc)
	a = m.M
	b = m.StepsLeft
	jy = 1
	tt = m.G1
	if tt == jy {
		jA = df
		jB = e2
		jC = e3
		jD = e4
		jE = jy
		goto B
	}
	jz = ts
	goto fd
fe:
	*(*int32)(unsafe.Add(a, uint32(e2))) = jz
	m.G0 = de + 16
	goto A
bG:
	tH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	jF = ba + bb
	e5 = jF + 1
	bU = jF
	bc = tH
	goto bH
bI:
	tJ = m.G1
	if tJ == 2 {
		goto fh
	}
	dg = bc
	e7 = e5
	e8 = 1
fi:
	tR = m.G1
	tS = m.G1
	if tS == 2 {
		goto fj
	}
	jG = 0
fk:
	if base.B2i32(tR == 0)|base.B2i32(jG == 0) != 0 {
		goto fl
	}
	jI = dg
fm:
	t1 = m.G1
	if t1 == 0 {
		goto fn
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	ub = m.G1
	if ub == 1 {
		s = e5
		t = aa
		u = bU
		v = bc
		w = ba
		x = c
		y = a9
		z = bb
		A = bQ
		B = bR
		C = bS
		D = f
		E = p
		F = q
		G = 16
		goto a
	}
	bV = jJ
	goto bJ
fh:
	tK = m.G2
	tL = m.G2
	tM = *(*int32)(unsafe.Add(a, uint32(tL)))
	*(*int32)(unsafe.Add(a, uint32(tK))) = tM - 12
	tN = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(tN)))
	tO = *(*int32)(unsafe.Add(a, uint32(e6)))
	tP = *(*int32)(unsafe.Add(a, uint32(e6)+4))
	tQ = *(*int32)(unsafe.Add(a, uint32(e6)+8))
	dg = tO
	e7 = tP
	e8 = tQ
	goto fi
fo:
	t2 = m.G2
	t3 = *(*int32)(unsafe.Add(a, uint32(t2)))
	*(*int32)(unsafe.Add(a, uint32(t3))) = jH
	t4 = m.G2
	t5 = m.G2
	t6 = *(*int32)(unsafe.Add(a, uint32(t5)))
	*(*int32)(unsafe.Add(a, uint32(t4))) = t6 + 4
	t7 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(t7)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = dg
	*(*int32)(unsafe.Add(a, uint32(e9)+4)) = e7
	*(*int32)(unsafe.Add(a, uint32(e9)+8)) = e8
	t8 = m.G2
	t9 = m.G2
	ua = *(*int32)(unsafe.Add(a, uint32(t9)))
	*(*int32)(unsafe.Add(a, uint32(t8))) = ua + 12
	jJ = 0
	goto C
fj:
	tT = m.G2
	tU = m.G2
	tV = *(*int32)(unsafe.Add(a, uint32(tU)))
	*(*int32)(unsafe.Add(a, uint32(tT))) = tV - 4
	tW = m.G2
	tX = *(*int32)(unsafe.Add(a, uint32(tW)))
	tY = *(*int32)(unsafe.Add(a, uint32(tX)))
	jG = tY
	goto fk
fl:
	jH = 0
	m.StepsLeft = b - 1
	tZ = Fn5844(m, dg, e7, e8, jH)
	a = m.M
	b = m.StepsLeft
	t0 = m.G1
	if t0 == 1 {
		goto fo
	}
	jI = tZ
	goto fm
fn:
	jJ = jI
	goto C
bK:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bU
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bV
	if ba != 0 {
		goto fp
	}
fq:
	ud = 0
	*(*uint8)(unsafe.Add(a, uint32(bU+bV))) = uint8(ud)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bU
	goto d
fp:
	jK = -1
	if uint32(bc+bb) < uint32(aa) {
		goto fr
	}
	jL = aa - bc
fs:
	if uint32(aa) < uint32(bc) {
		goto ft
	}
	fa = jL
fu:
	if fa == -1 {
		goto fv
	}
	jM = bV + fa
fw:
	base.MemoryCopy(m, bV+bb, jM, ba)
	goto fq
fr:
	jL = jK
	goto fs
ft:
	fa = jK
	goto fu
fv:
	jM = aa
	goto fw
bL:
	m.G0 = aG + 16
	m.StepsLeft = b
	return c
}
func Fn8695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a1, hB, hC, hD, hE, hF, U, hG, hH, hI, hJ, hK, hL, hM, cm, n int32
	var t, B, ec, ed, ee, hN, hO, hP, hQ, hR, hS, hT, d, hU, hV, ef int32
	var eg, a2, a3, I, hW, eh, ei, hX, cn, co, hY, ej, ek, hZ, h0, h1 int32
	var h2, h3, el, h4, h5, cp, cq, h6, h7, h8, h9, ia, ib, ic, id, em int32
	var ie, ig, ih, ii, ij, ik, il, im, en, in, io, ip, iq, ir, e, ar int32
	var is, it, as, eo, iu, y, a4, iv, V, iw, cr, ix, ep, iy, iz, cs int32
	var eq, a5, iA, er, es, ct, at, iB, a6, iC, iD, iE, iF, iG, au, iH int32
	var iI, iJ, iK, iL, ah, a7, et, eu, ev, iM, iN, iO, iP, iQ, iR, iS int32
	var cu, iT, iU, W, ew, av, a8, a9, iV, ex, iW, iX, aw, iY, cv, iZ int32
	var cw, ba, i0, i1, ey, bb, ez, i2, cx, i3, i4, cy, i5, eA, eB, eC int32
	var i6, eD, eE, eF, i7, i8, i9, ja, jb, jc, ax, jd, je, jf, eG, eH int32
	var jg, bc, jh, cz, bd, ji, eI, ay, az, jj, eJ, jk, eK, eL, E, w int32
	var q, jl, be, jm, eM, eN, jn, ai, eO, jo, v, bf, jp, P, jq, cA int32
	var eP, eQ, eR, jr, bg, js, bh, jt, eS, eT, cB, aA, ju, bi, jv, jw int32
	var jx, jy, jz, aB, jA, jB, jC, jD, jE, aj, bj, eU, eV, eW, jF, jG int32
	var jH, jI, jJ, jK, jL, cC, jM, jN, X, eX, aC, bk, bl, jO, eY, jP int32
	var jQ, aD, jR, cD, jS, cE, bm, jT, jU, eZ, bn, e0, jV, cF, jW, jX int32
	var cG, jY, e1, e2, e3, jZ, e4, e5, e6, j0, j1, j2, j3, j4, j5, aE int32
	var j6, j7, j8, e7, j9, aF, ka, cH, cI, kb, cJ, e8, bo, bp, kc, e9 int32
	var kd, fa, fb, F, c, s, ke, bq, kf, br, kg, fc, fd, kh, ki, J int32
	var kj, kk, kl, km, cK, kn, bs, ko, kp, kq, ak, kr, ks, aG, G, kt int32
	var cL, ku, kv, kw, kx, ky, bt, kz, kA, kB, kC, cM, bu, fe, ff, kD int32
	var kE, kF, kG, kH, kI, kJ, fg, kK, kL, cN, fh, cO, cP, kM, fi, fj int32
	var kN, kO, fk, kP, kQ, kR, kS, kT, kU, kV, bv, kW, kX, kY, fl, kZ int32
	var aH, k0, fm, k1, k2, k3, al, k4, fn, cQ, k5, k6, k7, k8, k9, cR int32
	var la, lb, lc, Y, fo, fp, ld, le, lf, lg, lh, li, lj, cS, lk, ll int32
	var fq, cT, bw, lm, ln, bx, lo, fr, lp, lq, cU, lr, ls, by, lt, fs int32
	var lu, lv, cV, lw, ft, fu, fv, fw, lx, ly, lz, lA, lB, lC, cW, lD int32
	var lE, lF, lG, lH, lI, fx, fy, fz, Q, f, C, lJ, cX, lK, bz, lL int32
	var fA, lM, lN, am, H, lO, lP, lQ, lR, cY, lS, cZ, lT, lU, lV, an int32
	var lW, lX, bA, K, lY, c0, c1, lZ, c2, l4, l5, l6, l7, l8, bB, l9 int32
	var ma, mb, mc, c3, bC, fB, fC, md, me, mf, mg, mh, mi, mj, fD, mk int32
	var ml, c4, fE, c5, c6, mm, fF, fG, mn, mo, fH, mp, mq, mr, ms, mt int32
	var mu, mv, bD, mw, mx, my, fI, mz, c7, mA, fJ, fK, c8, mB, mC, mD int32
	var aI, mE, fL, c9, mF, mG, mH, mI, mJ, da, mK, mL, mM, Z, fM, fN int32
	var mN, mO, mP, mQ, mR, mS, mT, db, mU, mV, fO, dc, bE, mW, mX, bF int32
	var mY, fP, mZ, m0, dd, m1, m2, bG, m3, fQ, m4, m5, de, m6, fR, fS int32
	var fT, fU, m7, m8, m9, na, nb, nc, df, nd, ne, nf, ng, fV, nh, fW int32
	var o, L, p, ni, bH, nj, fX, fY, nk, fZ, nl, dg, nm, aJ, nn, dh int32
	var no, bI, np, bJ, nq, f0, f1, di, dj, nr, bK, ns, nt, nu, nv, nw int32
	var aK, nx, ny, nz, nA, nB, ao, bL, f2, f3, f4, nC, nD, nE, nF, nG int32
	var nH, nI, dk, nJ, nK, aa, f5, aL, bM, bN, nL, f6, nM, nN, aM, nO int32
	var dl, nP, dm, bO, nQ, nR, f7, bP, f8, nS, dn, nT, nU, do, nV, f9 int32
	var ga, gb, nW, gc, gd, ge, nX, nY, nZ, n0, n1, n2, aN, n3, n4, n5 int32
	var gf, n6, bQ, n7, n8, gg, n9, gh, oa, gi, ob, gj, N, oc, gk, gl int32
	var ab, od, gm, oe, gn, gp, gq, dp, aO, of, gr, og, oh, oi, bR, oj int32
	var gs, dq, ok, ol, om, on, oo, dr, op, oq, or, ac, gt, gu, os, ot int32
	var ou, ov, ow, ox, oy, ds, oz, oA, gv, dt, bS, oB, oC, bT, oD, gw int32
	var oE, oF, du, oG, oH, bU, oI, gx, oJ, oK, dv, oL, gy, gz, gA, gB int32
	var oM, oN, oO, oP, oQ, oR, dw, oS, oT, oU, oV, oW, bV, oX, oY, oZ int32
	var dx, o0, z, dy, O, o1, o2, bW, o3, o4, o5, aP, o6, gC, o7, bX int32
	var o8, o9, pa, bY, pb, gD, gE, dz, bZ, pc, gF, pd, pe, pf, pg, ph int32
	var pi, pj, R, pk, pl, pm, pn, po, pp, pq, gG, pr, gH, ps, pt, pu int32
	var gI, pv, pw, gJ, gK, px, py, pz, pA, pB, pC, gL, pD, pE, pF, pG int32
	var pH, gM, pI, gN, dA, r, pJ, pK, b0, pL, pM, pN, aQ, pO, gO, pP int32
	var b1, pQ, pR, pS, b2, pT, dB, b3, dC, pU, gP, pV, pW, pX, pY, pZ int32
	var p0, p1, S, p2, p3, p4, p5, p6, p7, p8, gQ, p9, gR, qa, qb, qc int32
	var gS, qd, qe, gT, gU, qf, qg, qh, qi, qj, qk, gV, ql, qm, qn, qo int32
	var qp, gW, qq, gX, u, dD, qr, qs, b4, qt, qu, qv, b5, qw, qx, qy int32
	var b6, qz, qA, qB, b7, qC, qD, qE, gY, gZ, qF, g0, qG, g1, g2, g3 int32
	var ap, b8, dE, qH, qI, qJ, b9, qK, qL, aR, qM, g4, qN, g5, dF, qO int32
	var qP, qQ, qR, qS, dG, qT, qU, qV, ad, g6, g7, qW, qX, qY, qZ, q0 int32
	var q1, q2, dH, q3, q4, g8, dI, ca, q5, q6, cb, q7, g9, q8, q9, dJ int32
	var ra, rb, cc, rc, ha, rd, re, dK, rf, hb, hc, hd, he, rg, rh, ri int32
	var rj, rk, rl, dL, rm, rn, ro, rp, rq, hf, cd, rr, dM, rs, rt, ru int32
	var rv, rw, dN, rx, ry, rz, D, aS, hg, rA, rB, rC, rD, rE, rF, rG int32
	var dO, rH, rI, hh, dP, aT, rJ, hi, rK, rL, rM, hj, rN, rO, dQ, rP int32
	var aq, rQ, rR, dR, rS, rT, hk, dS, rU, hl, hm, rV, rW, rX, rY, rZ int32
	var r0, dT, r1, r2, r3, hn, r4, dU, r5, aU, aV, dV, aW, r6, ce, r7 int32
	var r8, r9, dW, sa, T, x, aX, ae, sb, cf, sc, sd, se, cg, sf, ho int32
	var dX, sg, ch, hp, dY, sh, si, sj, hq, aY, ci, aZ, a0, sk, sl, sm int32
	var dZ, sn, d0, d1, d2, d3, so, d4, sp, hr, d5, sq, sr, ss, st, su int32
	var d6, sv, sw, sx, af, hs, ht, sy, sz, sA, sB, sC, sD, sE, d7, sF int32
	var sG, hu, d8, cj, sH, sI, ck, sJ, hv, sK, sL, d9, sM, sN, cl, sO int32
	var hw, sP, sQ, ea, sR, hx, hy, hz, hA, sS, sT, sU, sV, sW, sX, eb int32
	var sY, sZ, s0, s1, A, s2, g, h, i, j, k, l, s3, s4, s5, s6 int32
	var s7, s8, ag, s9, ta, tb int32
	var tc, td float64
	a1 = 0
	hB = m.G1
	if hB == 2 {
		goto ap
	}
	cm = l0
	n = l1
	t = l2
	B = l3
	ec = a1
	ed = a1
	ee = a1
aq:
	hN = m.G1
	if hN == 2 {
		goto ar
	}
	d = a1
as:
	hU = m.G1
	if hU == 0 {
		goto at
	}
	a2 = ec
	a3 = ed
	I = ee
au:
	hW = m.G1
	if hW == 0 {
		goto av
	}
	cn = cm
	co = a3
aw:
	hY = m.G1
	ej = 0
	if base.B2i32(hY == ej)|base.B2i32(d == ej) != 0 {
		goto ax
	}
ay:
	ir = m.G1
	if ir == 0 {
		goto az
	}
	e = cn
	ar = co
aA:
	is = m.G1
	if is == 0 {
		goto aB
	}
	y = a2
	a4 = ar
aC:
	iv = m.G1
	if iv == 0 {
		goto aD
	}
	at = a4
aE:
	iB = m.G1
	if base.B2i32(iB == 0)|base.B2i32(d == 1) != 0 {
		goto aF
	}
	bc = y
aG:
	jh = m.G1
	if jh == 0 {
		goto aH
	}
	cz = bc
	bd = at
aI:
	ji = m.G1
	if ji == 0 {
		goto aJ
	}
	ay = cz
	az = bd
i:
	jj = m.G1
	if jj != 0 {
		goto aK
	}
	eJ = n + 12
	jk = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eK = eJ
	eL = jk
aL:
	E = eK
	w = az
	q = eL
c:
	jl = m.G1
	if jl != 0 {
		goto aM
	}
	be = base.B2i32(t == 0)
aN:
	jm = m.G1
	if jm == 0 {
		goto aO
	}
	v = be
	bf = w
aP:
	jp = m.G1
	if jp == 0 {
		goto aQ
	}
	aA = bf
aR:
	ju = m.G1
	if base.B2i32(ju == 0)|base.B2i32(d == 2) != 0 {
		goto aS
	}
	aF = v
aT:
	ka = m.G1
	if ka == 0 {
		goto aU
	}
	cH = aF
	cI = aA
aV:
	kb = m.G1
	if kb == 0 {
		goto aW
	}
	e8 = cH
aX:
	bo = e8
	bp = cI
n:
	kc = m.G1
	if kc == 0 {
		goto aY
	}
	fa = bo
	fb = t
aZ:
	F = fa
	c = fb
	s = bp
d:
	ke = m.G1
	if ke != 0 {
		goto a0
	}
	bq = q & 1
a1:
	kf = m.G1
	if kf == 0 {
		goto a2
	}
	br = bq
a3:
	kg = m.G1
	if kg == 0 {
		goto a4
	}
	J = br
a5:
	kj = m.G1
	if kj == 0 {
		goto a6
	}
a7:
	kk = m.G1
	if base.B2i32(kk == 0)|base.B2i32(d == 3) != 0 {
		goto a8
	}
	cK = q
a9:
	kn = m.G1
	if kn == 0 {
		Q = J
		f = cK
		C = s
		goto g
	}
	bs = cK
ba:
	ko = m.G1
	if base.B2i32(ko == 0)|base.B2i32(d == 4) != 0 {
		goto bb
	}
	ak = bs
bc:
	kr = m.G1
	if kr == 0 {
		goto bd
	}
	aG = J
	G = ak
o:
	kt = m.G1
	if base.B2i32(kt == 0)|base.B2i32(d == 5) != 0 {
		goto be
	}
	aH = aG
bf:
	k0 = m.G1
	if aH != 0 {
		goto bg
	}
	fm = 1
bh:
	if fm == 0 {
		Q = aH
		f = G
		C = s
		goto g
	}
	k1 = m.G1
	if base.B2i32(k1 == 0)|base.B2i32(d == 6) != 0 {
		goto bi
	}
	al = aH
bj:
	k4 = m.G1
	if base.B2i32(k4 == 0)|base.B2i32(d == 7) != 0 {
		goto bk
	}
bl:
	lH = m.G1
	if lH == 0 {
		goto bm
	}
	fy = G
	fz = s
bn:
	Q = al
	f = fy
	C = fz
g:
	lJ = m.G1
	if lJ != 0 {
		goto bo
	}
	cX = base.B2i32(c&1 == 0)
bp:
	lK = m.G1
	if lK == 0 {
		goto bq
	}
	bz = cX
br:
	lL = m.G1
	if lL == 0 {
		goto bs
	}
	am = bz
	H = C
bt:
	lO = m.G1
	if lO == 0 {
		goto bu
	}
bv:
	lP = m.G1
	if base.B2i32(lP == 0)|base.B2i32(d == 8) != 0 {
		goto bw
	}
	cY = am
bx:
	lS = m.G1
	if lS == 0 {
		o = cY
		L = c
		p = H
		goto e
	}
	cZ = cY
by:
	lT = m.G1
	if base.B2i32(lT == 0)|base.B2i32(d == 9) != 0 {
		goto bz
	}
	an = cZ
bA:
	lW = m.G1
	if lW == 0 {
		goto bB
	}
	bA = an
	K = H
p:
	lY = m.G1
	if lY == 0 {
		goto bC
	}
	c1 = bA
bD:
	lZ = m.G1
	if base.B2i32(lZ == 0)|base.B2i32(d == 10) != 0 {
		goto bE
	}
	c7 = c1
bF:
	mA = m.G1
	if mA == 0 {
		goto bG
	}
	c8 = c7
bH:
	mB = m.G1
	if base.B2i32(mB == 0)|base.B2i32(d == 11) != 0 {
		goto bI
	}
	aI = c8
bJ:
	mE = m.G1
	if base.B2i32(mE == 0)|base.B2i32(d == 12) != 0 {
		goto bK
	}
bL:
	if aI == 2 {
		goto bM
	}
	fV = aI
bN:
	nh = m.G1
	if nh != 0 {
		goto bO
	}
	fW = fV
bP:
	o = fW
	L = c
	p = K
e:
	ni = m.G1
	if ni != 0 {
		goto bQ
	}
	bH = base.B2i32(f == 0)
bR:
	nj = m.G1
	if nj == 0 {
		goto bS
	}
	dg = bH
bT:
	nm = m.G1
	if nm == 0 {
		goto bU
	}
	dj = dg
bV:
	nr = m.G1
	if base.B2i32(nr == 0)|base.B2i32(d == 13) != 0 {
		goto bW
	}
	bQ = dj
bX:
	n7 = m.G1
	if n7 == 0 {
		goto bY
	}
	gg = bQ
bZ:
	n9 = m.G1
	if n9 == 0 {
		goto b0
	}
	gj = gg
b1:
	N = gj
f:
	oc = m.G1
	if oc == 0 {
		goto b2
	}
	gl = N
b3:
	ab = gl
b4:
	od = m.G1
	if od == 0 {
		goto b5
	}
	aO = o
b6:
	of = m.G1
	if B != 0 {
		goto b7
	}
	gr = 1
b8:
	if gr != 0 {
		goto b9
	}
	bV = f
ca:
	oX = m.G1
	if base.B2i32(oX == 0)|base.B2i32(d == 16) != 0 {
		goto cb
	}
	dx = bV
cc:
	o0 = m.G1
	if o0 == 0 {
		A = dx
		goto b
	}
	z = aO
	dy = ab
	O = dx
t:
	o1 = m.G1
	if o1 == 0 {
		goto cd
	}
	bW = dy
ce:
	o3 = m.G1
	if base.B2i32(o3 == 0)|base.B2i32(d == 17) != 0 {
		goto cf
	}
	aP = bW
cg:
	o6 = m.G1
	if aP != 0 {
		goto ch
	}
	gC = 1
ci:
	if gC == 0 {
		dA = aP
		r = O
		goto u
	}
	o7 = m.G1
	if o7 == 0 {
		goto cj
	}
	bX = aP
ck:
	o8 = m.G1
	if base.B2i32(o8 == 0)|base.B2i32(d == 18) != 0 {
		goto cl
	}
	bY = O
cm:
	pb = m.G1
	if pb == 0 {
		goto cn
	}
	dz = bX
	bZ = bY
co:
	pc = m.G1
	if base.B2i32(pc == 0)|base.B2i32(d == 19) != 0 {
		goto cp
	}
	gN = bZ
cq:
	dA = dz
	r = gN
u:
	pJ = m.G1
	if pJ == 0 {
		goto cr
	}
	b0 = dA
cs:
	pL = m.G1
	if base.B2i32(pL == 0)|base.B2i32(d == 20) != 0 {
		goto ct
	}
	aQ = b0
cu:
	pO = m.G1
	if aQ != 0 {
		goto cv
	}
	gO = 1
cw:
	if gO == 0 {
		u = z
		dD = aQ
		goto v
	}
	pP = m.G1
	if pP == 0 {
		goto cx
	}
	b1 = aQ
cy:
	pQ = m.G1
	if base.B2i32(pQ == 0)|base.B2i32(d == 21) != 0 {
		goto cz
	}
	b2 = z
cA:
	pT = m.G1
	if pT == 0 {
		goto cB
	}
	b3 = b2
	dC = b1
cC:
	pU = m.G1
	if base.B2i32(pU == 0)|base.B2i32(d == 22) != 0 {
		goto cD
	}
	gX = b3
cE:
	u = gX
	dD = dC
v:
	qr = m.G1
	if qr == 0 {
		goto cF
	}
	b4 = dD
cG:
	qt = m.G1
	if base.B2i32(qt == 0)|base.B2i32(d == 23) != 0 {
		goto cH
	}
	b5 = b4
cI:
	qw = m.G1
	if qw == 0 {
		goto cJ
	}
	b6 = b5
cK:
	qz = m.G1
	if base.B2i32(qz == 0)|base.B2i32(d == 24) != 0 {
		goto cL
	}
	b7 = b6
cM:
	qC = m.G1
	if qC == 0 {
		goto cN
	}
	b8 = e
	dE = b7
cO:
	qH = m.G1
	if base.B2i32(qH == 0)|base.B2i32(d == 25) != 0 {
		goto cP
	}
	b9 = dE
cQ:
	qK = m.G1
	if qK == 0 {
		goto cR
	}
	aR = b8
cS:
	qM = m.G1
	if aR != 0 {
		goto cT
	}
	g4 = 1
cU:
	if g4 != 0 {
		goto cV
	}
	cd = b9
cW:
	rr = m.G1
	if base.B2i32(rr == 0)|base.B2i32(d == 27) != 0 {
		goto cX
	}
	dU = r
cY:
	r5 = m.G1
	if r5 == 0 {
		A = dU
		goto b
	}
	aU = aR
	aV = u
	dV = cd
	aW = dU
w:
	r6 = m.G1
	if r6 != 0 {
		goto cZ
	}
	ce = 3
c0:
	r7 = m.G1
	if base.B2i32(r7 == 0)|base.B2i32(d == 28) != 0 {
		goto c1
	}
	dW = aW
c2:
	sa = m.G1
	if sa == 0 {
		aY = aU
		ci = aV
		aZ = ce
		a0 = dW
		goto x
	}
	T = aU
	x = aV
	aX = ce
	ae = dW
j:
	sb = m.G1
	if sb != 0 {
		goto c3
	}
	cf = 3
c4:
	sc = m.G1
	if base.B2i32(sc == 0)|base.B2i32(d == 29) != 0 {
		goto c5
	}
	cg = ae
c6:
	sf = m.G1
	if sf == 0 {
		goto c7
	}
	dY = cf
c8:
	sh = m.G1
	if base.B2i32(sh == 0)|base.B2i32(d == 30) != 0 {
		goto c9
	}
	hq = dY
da:
	aY = T
	ci = x
	aZ = hq
	a0 = cg
x:
	sk = m.G1
	if base.B2i32(sk == 0)|base.B2i32(d == 31) != 0 {
		goto db
	}
	dZ = a0
dc:
	sn = m.G1
	if sn == 0 {
		A = dZ
		goto b
	}
	d0 = aY
	d1 = ci
	d2 = aZ
	d3 = dZ
y:
	so = m.G1
	if so != 0 {
		goto dd
	}
	d4 = 2
de:
	sp = m.G1
	if base.B2i32(sp == 0)|base.B2i32(d == 32) != 0 {
		goto df
	}
dg:
	A = d4
b:
	s2 = m.G1
	if s2 == 0 {
		goto dh
	}
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE - 28
	hF = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(hF)))
	hG = *(*int32)(unsafe.Add(a, uint32(U)))
	hH = *(*int32)(unsafe.Add(a, uint32(U)+8))
	hI = *(*int32)(unsafe.Add(a, uint32(U)+12))
	hJ = *(*int32)(unsafe.Add(a, uint32(U)+16))
	hK = *(*int32)(unsafe.Add(a, uint32(U)+20))
	hL = *(*int32)(unsafe.Add(a, uint32(U)+24))
	hM = *(*int32)(unsafe.Add(a, uint32(U)+4))
	cm = hG
	n = hM
	t = hH
	B = hI
	ec = hJ
	ed = hK
	ee = hL
	goto aq
a:
	s3 = m.G2
	s4 = *(*int32)(unsafe.Add(a, uint32(s3)))
	*(*int32)(unsafe.Add(a, uint32(s4))) = l
	s5 = m.G2
	s6 = m.G2
	s7 = *(*int32)(unsafe.Add(a, uint32(s6)))
	*(*int32)(unsafe.Add(a, uint32(s5))) = s7 + 4
	s8 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(s8)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = g
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(ag)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(ag)+24)) = I
	s9 = m.G2
	ta = m.G2
	tb = *(*int32)(unsafe.Add(a, uint32(ta)))
	*(*int32)(unsafe.Add(a, uint32(s9))) = tb + 28
	m.StepsLeft = b
	return 0
ar:
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ - 4
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	d = hT
	goto as
at:
	hV = m.G0
	ef = hV - 16
	m.G0 = ef
	eg = 2
	a2 = eg
	a3 = base.B2i32(n == eg)
	I = ef
	goto au
av:
	if a3 == 0 {
		goto di
	}
	ei = a3
dj:
	hX = base.B2i32(B == 0)
	if B == 0 {
		A = a2
		goto b
	}
	cn = hX
	co = ei
	goto aw
di:
	eh = base.B2i32(t != 2)
	if t != 2 {
		e = cm
		ar = eh
		goto aA
	}
	ei = eh
	goto dj
ax:
	ek = 2
	hZ = m.G1
	if hZ == ek {
		goto dk
	}
	cp = ek
	cq = 25241853
dl:
	h6 = m.G1
	h7 = m.G1
	if h7 == 2 {
		goto dm
	}
	em = 0
dn:
	if base.B2i32(h6 == 0)|base.B2i32(em == 0) != 0 {
		goto do
	}
dp:
	ig = m.G1
	if ig == 0 {
		goto dq
	}
dr:
	iq = m.G1
	if iq == 1 {
		g = cn
		h = n
		i = t
		j = a2
		k = co
		l = 0
		goto a
	}
	goto ay
dk:
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 - 8
	h3 = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(h3)))
	h4 = *(*int32)(unsafe.Add(a, uint32(el)))
	h5 = *(*int32)(unsafe.Add(a, uint32(el)+4))
	cp = h4
	cq = h5
	goto dl
ds:
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = 0
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il + 4
	im = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(en))) = cp
	*(*int32)(unsafe.Add(a, uint32(en)+4)) = cq
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip + 8
	goto dr
dm:
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia - 4
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	em = id
	goto dn
do:
	m.StepsLeft = b - 1
	Fn5145(m, cp, cq, 25176528)
	a = m.M
	b = m.StepsLeft
	ie = m.G1
	if ie == 1 {
		goto ds
	}
	goto dp
dq:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	if n == 0 {
		E = n
		w = ar
		q = n
		goto c
	}
	if n&3 != 0 {
		E = n
		w = ar
		q = n
		goto c
	}
	it = *(*int32)(unsafe.Add(a, uint32(n)))
	if it&31 != 14 {
		E = n
		w = ar
		q = n
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(n+16)))
	if as == 0 {
		goto z
	}
	if as&3 != 0 {
		goto z
	}
	eo = *(*int32)(unsafe.Add(a, uint32(as)))
	iu = base.B2i32(eo&31 != 4)
	if eo&31 == 4 {
		E = n
		w = iu
		q = n
		goto c
	}
z:
	y = as
	a4 = as & 1
	goto aC
aD:
	if a4 != 0 {
		cr = a4
		goto A
	}
	V = y & 2
	if y == 0 {
		goto B
	}
	if V != 0 {
		goto B
	}
	iw = *(*int32)(unsafe.Add(a, uint32(y)))
	switch iw&31 - 4 {
	case 0:
		cz = y
		bd = V
		goto aI
	default:
	case 6:
		cr = V
		goto A
	case 11:
		goto dt
	}
B:
	iz = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if iz&32 != 0 {
		ct = V
		goto q
	}
	cs = 0
	eq = base.B2i32(base.B2i32(V == cs) != base.B2i32(y == cs))
	if eq == cs {
		E = n
		w = eq
		q = n
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(y+4)))
	iA = *(*int32)(unsafe.Add(a, _consts[78]))
	if a5 == iA {
		ct = a5
		goto q
	}
	er = *(*int32)(unsafe.Add(a, _consts[79]))
	es = base.B2i32(er != a5)
	if er != a5 {
		ct = es
		goto q
	}
	E = n
	w = es
	q = n
	goto c
dt:
	ep = *(*int32)(unsafe.Add(a, uint32(y+12)))
	iy = base.B2i32(ep == 1)
	if ep == 1 {
		ay = iy
		az = V
		goto i
	}
	E = n
	w = V
	q = n
	goto c
A:
	ix = base.B2i32(y == 1)
	if y == 1 {
		ay = ix
		az = cr
		goto i
	}
	E = n
	w = cr
	q = n
	goto c
q:
	at = ct
	goto aE
aF:
	a6 = 0
	iC = m.G1
	if iC == 2 {
		goto du
	}
	ah = y
	a7 = 1
	et = a6
	eu = a6
	ev = a6
dv:
	iM = m.G1
	if iM == 2 {
		goto dw
	}
	cu = a6
dx:
	iT = m.G1
	if iT == 0 {
		goto dy
	}
	av = et
	a8 = eu
	a9 = ev
dz:
	iV = m.G1
	ex = 0
	if base.B2i32(iV == ex)|base.B2i32(cu == ex) != 0 {
		goto dA
	}
	aw = a8
dB:
	iY = m.G1
	if iY != 0 {
		goto dC
	}
	cv = base.B2i32(aw == 0)
dD:
	iZ = m.G1
	if iZ == 0 {
		goto dE
	}
	ez = aw
dF:
	i2 = m.G1
	if base.B2i32(i2 == 0)|base.B2i32(cu == 1) != 0 {
		goto dG
	}
	cy = ah
dH:
	i5 = m.G1
	if i5 != 0 {
		goto dI
	}
	if cy&-3 != 0 {
		goto dJ
	}
	eA = 0
dK:
	eB = eA
dL:
	eC = eB
dM:
	i6 = m.G1
	if i6 == 0 {
		goto dN
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	eH = 1
	jg = m.G1
	if jg == eH {
		g = e
		h = n
		i = t
		j = y
		k = at
		l = eH
		goto a
	}
	bc = eG
	goto aG
du:
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF - 20
	iG = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(iG)))
	iH = *(*int32)(unsafe.Add(a, uint32(au)))
	iI = *(*int32)(unsafe.Add(a, uint32(au)+8))
	iJ = *(*int32)(unsafe.Add(a, uint32(au)+12))
	iK = *(*int32)(unsafe.Add(a, uint32(au)+16))
	iL = *(*int32)(unsafe.Add(a, uint32(au)+4))
	ah = iH
	a7 = iL
	et = iI
	eu = iJ
	ev = iK
	goto dv
D:
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = eF
	i9 = m.G2
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = jb + 4
	jc = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = ah
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = eD
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = eE
	jd = m.G2
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = jf + 20
	eG = 0
	goto C
dw:
	iN = m.G2
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iP - 4
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	cu = iS
	goto dx
dy:
	iU = m.G0
	W = iU - 32
	m.G0 = W
	ew = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(W)+28)) = ew
	*(*int32)(unsafe.Add(a, uint32(W)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(W)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = 303130
	av = W
	a8 = ew
	a9 = W + 8
	goto dz
dA:
	m.StepsLeft = b - 1
	iW = Fn10881(m, a8, ah, 140, a9)
	a = m.M
	b = m.StepsLeft
	iX = m.G1
	if iX == 1 {
		eD = a8
		eE = a9
		eF = 0
		goto D
	}
	aw = iW
	goto dB
dC:
	cv = a9
	goto dD
dE:
	if cv != 0 {
		bb = aw
		goto k
	}
	cw = *(*int32)(unsafe.Add(a, uint32(aw+8)))
	if cw == 0 {
		bb = cw
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(cw+8)))
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if i0&15 != 1 {
		bb = ba
		goto k
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(ba+8)))
	if i1 != 3713 {
		bb = ba
		goto k
	}
	if ah == a7 {
		goto dO
	}
	ey = 0
dP:
	eC = ey
	goto dM
k:
	*(*int32)(unsafe.Add(a, uint32(av))) = a7
	ez = bb
	goto dF
dO:
	ey = 6
	goto dP
dG:
	cx = 1
	m.StepsLeft = b - 1
	i3 = Fn10882(m, ah, 140, cx, av)
	a = m.M
	b = m.StepsLeft
	i4 = m.G1
	if i4 == cx {
		eD = ez
		eE = cv
		eF = cx
		goto D
	}
	cy = i3
	goto dH
dI:
	eB = cy
	goto dL
dJ:
	eA = 6
	goto dK
dN:
	m.G0 = av + 32
	eG = eC
	goto C
aH:
	if bc != 0 {
		ay = bc
		az = at
		goto i
	}
	E = n
	w = at
	q = n
	goto c
aJ:
	tc = *(*float64)(unsafe.Add(a, uint32(cz+12)))
	eI = base.F64_eq(tc, float64(0))
	if eI != 0 {
		ay = eI
		az = bd
		goto i
	}
	E = n
	w = bd
	q = n
	goto c
aK:
	eK = n
	eL = ay
	goto aL
aM:
	be = E
	goto aN
aO:
	if be != 0 {
		F = be
		c = t
		s = w
		goto d
	}
	eM = t & 3
	if eM != 0 {
		F = eM
		c = t
		s = w
		goto d
	}
	eN = *(*int32)(unsafe.Add(a, uint32(t)))
	jn = base.B2i32(eN&31 != 14)
	if eN&31 != 14 {
		F = jn
		c = t
		s = w
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(t+16)))
	if ai == 0 {
		goto E
	}
	if ai&3 != 0 {
		goto E
	}
	eO = *(*int32)(unsafe.Add(a, uint32(ai)))
	jo = base.B2i32(eO&31 == 4)
	if eO&31 == 4 {
		F = ai
		c = t
		s = jo
		goto d
	}
E:
	v = ai
	bf = ai & 1
	goto aP
aQ:
	if bf != 0 {
		cA = bf
		goto F
	}
	P = v & 2
	if v == 0 {
		goto G
	}
	if P != 0 {
		goto G
	}
	jq = *(*int32)(unsafe.Add(a, uint32(v)))
	switch jq&31 - 4 {
	case 0:
		cH = v
		cI = P
		goto aV
	default:
	case 6:
		cA = P
		goto F
	case 11:
		goto dQ
	}
G:
	jr = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if jr&32 != 0 {
		cB = P
		goto H
	}
	bg = 0
	js = base.B2i32(base.B2i32(P == bg) == base.B2i32(v == bg))
	if base.B2i32(P == bg) == base.B2i32(v == bg) {
		F = v
		c = t
		s = js
		goto d
	}
	bh = *(*int32)(unsafe.Add(a, uint32(v+4)))
	jt = *(*int32)(unsafe.Add(a, _consts[78]))
	if bh == jt {
		cB = bh
		goto H
	}
	eS = *(*int32)(unsafe.Add(a, _consts[79]))
	eT = base.B2i32(eS == bh)
	if eS == bh {
		F = v
		c = t
		s = eT
		goto d
	}
	cB = eT
H:
	aA = cB
	goto aR
dQ:
	eQ = *(*int32)(unsafe.Add(a, uint32(v+12)))
	eR = base.B2i32(eQ == 1)
	if eQ == 1 {
		bo = eR
		bp = P
		goto n
	}
	F = eR
	c = t
	s = P
	goto d
F:
	eP = base.B2i32(v == 1)
	if v == 1 {
		bo = eP
		bp = cA
		goto n
	}
	F = eP
	c = t
	s = cA
	goto d
aS:
	bi = 0
	jv = m.G1
	if jv == 2 {
		goto dR
	}
	aj = v
	bj = 1
	eU = bi
	eV = bi
	eW = bi
dS:
	jF = m.G1
	if jF == 2 {
		goto dT
	}
	cC = bi
dU:
	jM = m.G1
	if jM == 0 {
		goto dV
	}
	aC = eU
	bk = eV
	bl = eW
dW:
	jO = m.G1
	eY = 0
	if base.B2i32(jO == eY)|base.B2i32(cC == eY) != 0 {
		goto dX
	}
	aD = bk
dY:
	jR = m.G1
	if jR != 0 {
		goto dZ
	}
	cD = base.B2i32(aD == 0)
d0:
	jS = m.G1
	if jS == 0 {
		goto d1
	}
	e0 = aD
d2:
	jV = m.G1
	if base.B2i32(jV == 0)|base.B2i32(cC == 1) != 0 {
		goto d3
	}
	cG = aj
d4:
	jY = m.G1
	if jY != 0 {
		goto d5
	}
	if cG&-3 != 0 {
		goto d6
	}
	e1 = 0
d7:
	e2 = e1
d8:
	e3 = e2
d9:
	jZ = m.G1
	if jZ == 0 {
		goto ea
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	j9 = m.G1
	if j9 == 1 {
		g = e
		h = v
		i = t
		j = q
		k = aA
		l = 2
		goto a
	}
	aF = e7
	goto aT
dR:
	jw = m.G2
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(jw))) = jy - 20
	jz = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(jz)))
	jA = *(*int32)(unsafe.Add(a, uint32(aB)))
	jB = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	jC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	jD = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	jE = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	aj = jA
	bj = jE
	eU = jB
	eV = jC
	eW = jD
	goto dS
J:
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = e6
	j2 = m.G2
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = j4 + 4
	j5 = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aj
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = e4
	*(*int32)(unsafe.Add(a, uint32(aE)+16)) = e5
	j6 = m.G2
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = j8 + 20
	e7 = 0
	goto I
dT:
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI - 4
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	cC = jL
	goto dU
dV:
	jN = m.G0
	X = jN - 32
	m.G0 = X
	eX = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(X)+28)) = eX
	*(*int32)(unsafe.Add(a, uint32(X)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(X)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = 303130
	aC = X
	bk = eX
	bl = X + 8
	goto dW
dX:
	m.StepsLeft = b - 1
	jP = Fn10881(m, bk, aj, 140, bl)
	a = m.M
	b = m.StepsLeft
	jQ = m.G1
	if jQ == 1 {
		e4 = bk
		e5 = bl
		e6 = 0
		goto J
	}
	aD = jP
	goto dY
dZ:
	cD = bl
	goto d0
d1:
	if cD != 0 {
		bn = aD
		goto l
	}
	cE = *(*int32)(unsafe.Add(a, uint32(aD+8)))
	if cE == 0 {
		bn = cE
		goto l
	}
	bm = *(*int32)(unsafe.Add(a, uint32(cE+8)))
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if jT&15 != 1 {
		bn = bm
		goto l
	}
	jU = *(*int32)(unsafe.Add(a, uint32(bm+8)))
	if jU != 3713 {
		bn = bm
		goto l
	}
	if aj == bj {
		goto eb
	}
	eZ = 0
ec:
	e3 = eZ
	goto d9
l:
	*(*int32)(unsafe.Add(a, uint32(aC))) = bj
	e0 = bn
	goto d2
eb:
	eZ = 6
	goto ec
d3:
	cF = 1
	m.StepsLeft = b - 1
	jW = Fn10882(m, aj, 140, cF, aC)
	a = m.M
	b = m.StepsLeft
	jX = m.G1
	if jX == cF {
		e4 = e0
		e5 = cD
		e6 = cF
		goto J
	}
	cG = jW
	goto d4
d5:
	e2 = cG
	goto d8
d6:
	e1 = 6
	goto d7
ea:
	m.G0 = aC + 32
	e7 = e3
	goto I
aU:
	if aF != 0 {
		bo = aF
		bp = aA
		goto n
	}
	F = aF
	c = t
	s = aA
	goto d
aW:
	td = *(*float64)(unsafe.Add(a, uint32(cH+12)))
	cJ = base.F64_ne(td, float64(0))
	if cJ != 0 {
		F = cJ
		c = t
		s = cI
		goto d
	}
	e8 = cJ
	goto aX
aY:
	e9 = t + 12
	kd = *(*int32)(unsafe.Add(a, uint32(e9)))
	fa = e9
	fb = kd
	goto aZ
a0:
	bq = F
	goto a1
a2:
	if bq != 0 {
		Q = bq
		f = q
		C = s
		goto g
	}
	br = base.B2i32(q == 0)
	goto a3
a4:
	if br != 0 {
		aG = br
		G = q
		goto o
	}
	fc = q & 2
	if fc != 0 {
		aG = fc
		G = q
		goto o
	}
	fd = *(*int32)(unsafe.Add(a, uint32(q)))
	kh = base.B2i32(fd&31 == 10)
	if fd&31 == 10 {
		Q = kh
		f = q
		C = s
		goto g
	}
	ki = *(*int32)(unsafe.Add(a, uint32(q)))
	J = ki&31 - 4
	goto a5
a6:
	switch J {
	case 0:
	case 1:
		bs = q
		goto ba
	default:
		aG = J
		G = q
		goto o
	case 11:
		Q = J
		f = q
		C = s
		goto g
	}
	goto a7
a8:
	m.StepsLeft = b - 1
	kl = Fn8686(m, q)
	a = m.M
	b = m.StepsLeft
	km = m.G1
	if km == 1 {
		g = e
		h = J
		i = c
		j = q
		k = s
		l = 3
		goto a
	}
	cK = kl
	goto a9
bb:
	m.StepsLeft = b - 1
	kp = Fn8696(m, bs, B)
	a = m.M
	b = m.StepsLeft
	kq = m.G1
	if kq == 1 {
		g = e
		h = J
		i = c
		j = bs
		k = s
		l = 4
		goto a
	}
	ak = kp
	goto bc
bd:
	if B != 0 {
		Q = J
		f = ak
		C = s
		goto g
	}
	ks = base.B2i32(ak != 2)
	if ak != 2 {
		Q = ks
		f = ak
		C = s
		goto g
	}
	A = 2
	goto b
be:
	cL = 0
	ku = m.G1
	if ku == 2 {
		goto ed
	}
	cM = G
	bu = 3521
	fe = cL
	ff = cL
ee:
	kD = m.G1
	if kD == 2 {
		goto ef
	}
	fg = cL
eg:
	kK = m.G1
	if kK == 0 {
		goto eh
	}
	cO = fe
	cP = ff
ei:
	kM = m.G1
	fi = 0
	if base.B2i32(kM == fi)|base.B2i32(fg == fi) != 0 {
		goto ej
	}
	fk = bu
ek:
	kP = m.G1
	if kP == 0 {
		goto el
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	kZ = m.G1
	if kZ == 1 {
		g = e
		h = aG
		i = c
		j = G
		k = s
		l = 5
		goto a
	}
	aH = fl
	goto bf
ed:
	kv = m.G2
	kw = m.G2
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	*(*int32)(unsafe.Add(a, uint32(kv))) = kx - 16
	ky = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(ky)))
	kz = *(*int32)(unsafe.Add(a, uint32(bt)))
	kA = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	kB = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	kC = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	cM = kz
	bu = kA
	fe = kC
	ff = kB
	goto ee
em:
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = fj
	kS = m.G2
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(kS))) = kU + 4
	kV = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = cM
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = bu
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = cP
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = cO
	kW = m.G2
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = kY + 16
	fl = 0
	goto K
ef:
	kE = m.G2
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = kG - 4
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	fg = kJ
	goto eg
eh:
	kL = m.G0
	cN = kL - 16
	m.G0 = cN
	fh = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(cN)+12)) = fh
	cO = fh
	cP = cN
	goto ei
ej:
	fj = 0
	m.StepsLeft = b - 1
	kN = Fn10895(m, cO, cM, bu, fj)
	a = m.M
	b = m.StepsLeft
	kO = m.G1
	if kO == 1 {
		goto em
	}
	fk = kN
	goto ek
el:
	m.G0 = cP + 16
	fl = fk
	goto K
bg:
	fm = k0
	goto bh
bi:
	m.StepsLeft = b - 1
	k2 = Fn5298(m, 4179, G, 0)
	a = m.M
	b = m.StepsLeft
	k3 = m.G1
	if k3 == 1 {
		g = e
		h = aH
		i = c
		j = G
		k = s
		l = 6
		goto a
	}
	al = k2
	goto bj
bk:
	fn = 2
	cQ = 0
	k5 = m.G1
	if k5 == fn {
		goto en
	}
	Y = fn
	fo = cQ
	fp = cQ
eo:
	ld = m.G1
	if ld == 2 {
		goto ep
	}
	cS = cQ
eq:
	lk = m.G1
	if lk == 0 {
		goto er
	}
	cT = fo
	bw = fp
es:
	lm = m.G1
	if lm == 0 {
		goto et
	}
	bx = cT
eu:
	lo = m.G1
	fr = 0
	if base.B2i32(lo == fr)|base.B2i32(cS == fr) != 0 {
		goto ev
	}
	cU = bx
ew:
	lr = m.G1
	if lr == 0 {
		goto ex
	}
	by = Y
ey:
	lt = m.G1
	if base.B2i32(lt == 0)|base.B2i32(cS == 1) != 0 {
		goto ez
	}
eA:
	lv = m.G1
	if lv == 0 {
		goto eB
	}
	cV = by
L:
	lw = m.G1
	if lw == 0 {
		goto eC
	}
M:
	lG = m.G1
	if lG == 1 {
		g = e
		h = al
		i = c
		j = G
		k = s
		l = 7
		goto a
	}
	goto bl
en:
	k6 = m.G2
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(k6))) = k8 - 12
	k9 = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(k9)))
	la = *(*int32)(unsafe.Add(a, uint32(cR)))
	lb = *(*int32)(unsafe.Add(a, uint32(cR)+8))
	lc = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	Y = la
	fo = lc
	fp = lb
	goto eo
N:
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(ly))) = fw
	lz = m.G2
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = lB + 4
	lC = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(lC)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = fu
	*(*int32)(unsafe.Add(a, uint32(cW)+4)) = fv
	*(*int32)(unsafe.Add(a, uint32(cW)+8)) = bw
	lD = m.G2
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(lD))) = lF + 12
	goto M
ep:
	le = m.G2
	lf = m.G2
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(le))) = lg - 4
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	cS = lj
	goto eq
er:
	ll = m.G0
	fq = ll - 16
	m.G0 = fq
	cT = base.B2i32(Y == 2)
	bw = fq
	goto es
et:
	if cT != 0 {
		cV = Y
		goto L
	}
	ln = *(*int32)(unsafe.Add(a, _consts[81]))
	bx = ln
	goto eu
ev:
	m.StepsLeft = b - 1
	lp = Fn7644(m, Y, bx)
	a = m.M
	b = m.StepsLeft
	lq = m.G1
	if lq == 1 {
		fu = Y
		fv = bx
		fw = 0
		goto N
	}
	cU = lp
	goto ew
ex:
	if cU != 0 {
		cV = Y
		goto L
	}
	ls = *(*int32)(unsafe.Add(a, _consts[49]))
	by = ls
	goto ey
ez:
	m.StepsLeft = b - 1
	Fn5082(m, by, 25377627, 0)
	a = m.M
	b = m.StepsLeft
	fs = 1
	lu = m.G1
	if lu == fs {
		fu = by
		fv = cU
		fw = fs
		goto N
	}
	goto eA
eB:
	base.Wasm_trap_unreachable()
	for {
	}
eC:
	m.StepsLeft = b - 1
	ft = Fn11141(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = ft
	*(*int32)(unsafe.Add(a, uint32(ft+76))) = cV
	m.G0 = bw + 16
	goto M
bm:
	lI = base.B2i32(al == 2)
	if al == 2 {
		goto eD
	}
	fx = al
eE:
	fy = fx
	fz = lI
	goto bn
eD:
	fx = G
	goto eE
bo:
	cX = Q
	goto bp
bq:
	if cX != 0 {
		bz = base.B2i32(c == 0)
		goto br
	}
	o = c
	L = c
	p = C
	goto e
bs:
	if bz != 0 {
		bA = bz
		K = C
		goto p
	}
	fA = c & 2
	if fA != 0 {
		bA = fA
		K = C
		goto p
	}
	lM = *(*int32)(unsafe.Add(a, uint32(c)))
	if lM&31 != 10 {
		lN = *(*int32)(unsafe.Add(a, uint32(c)))
		am = c
		H = lN&31 - 4
		goto bt
	}
	o = c
	L = c
	p = C
	goto e
bu:
	switch H {
	case 0:
	case 1:
		cZ = am
		goto by
	default:
		bA = am
		K = H
		goto p
	case 11:
		o = am
		L = c
		p = H
		goto e
	}
	goto bv
bw:
	m.StepsLeft = b - 1
	lQ = Fn8686(m, c)
	a = m.M
	b = m.StepsLeft
	lR = m.G1
	if lR == 1 {
		g = e
		h = am
		i = c
		j = f
		k = H
		l = 8
		goto a
	}
	cY = lQ
	goto bx
bz:
	m.StepsLeft = b - 1
	lU = Fn8696(m, c, B)
	a = m.M
	b = m.StepsLeft
	lV = m.G1
	if lV == 1 {
		g = e
		h = cZ
		i = c
		j = f
		k = H
		l = 9
		goto a
	}
	an = lU
	goto bA
bB:
	if B != 0 {
		o = an
		L = c
		p = H
		goto e
	}
	lX = base.B2i32(an != 2)
	if an != 2 {
		o = an
		L = lX
		p = H
		goto e
	}
	A = 2
	goto b
bC:
	c0 = 10
	if c == c0 {
		o = c0
		L = c
		p = K
		goto e
	}
	c1 = c0
	goto bD
bE:
	c2 = 0
	l4 = m.G1
	if l4 == 2 {
		goto eF
	}
	c3 = c
	bC = 3521
	fB = c2
	fC = c2
eG:
	md = m.G1
	if md == 2 {
		goto eH
	}
	fD = c2
eI:
	mk = m.G1
	if mk == 0 {
		goto eJ
	}
	c5 = fB
	c6 = fC
eK:
	mm = m.G1
	fF = 0
	if base.B2i32(mm == fF)|base.B2i32(fD == fF) != 0 {
		goto eL
	}
	fH = bC
eM:
	mp = m.G1
	if mp == 0 {
		goto eN
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	mz = m.G1
	if mz == 1 {
		g = e
		h = c1
		i = c
		j = f
		k = K
		l = 10
		goto a
	}
	c7 = fI
	goto bF
eF:
	l5 = m.G2
	l6 = m.G2
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = l7 - 16
	l8 = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(l8)))
	l9 = *(*int32)(unsafe.Add(a, uint32(bB)))
	ma = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	mb = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	mc = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	c3 = l9
	bC = ma
	fB = mc
	fC = mb
	goto eG
eO:
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mr))) = fG
	ms = m.G2
	mt = m.G2
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	*(*int32)(unsafe.Add(a, uint32(ms))) = mu + 4
	mv = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(mv)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = c3
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = c6
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = c5
	mw = m.G2
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(mw))) = my + 16
	fI = 0
	goto O
eH:
	me = m.G2
	mf = m.G2
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	*(*int32)(unsafe.Add(a, uint32(me))) = mg - 4
	mh = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	fD = mj
	goto eI
eJ:
	ml = m.G0
	c4 = ml - 16
	m.G0 = c4
	fE = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(c4)+12)) = fE
	c5 = fE
	c6 = c4
	goto eK
eL:
	fG = 0
	m.StepsLeft = b - 1
	mn = Fn10895(m, c5, c3, bC, fG)
	a = m.M
	b = m.StepsLeft
	mo = m.G1
	if mo == 1 {
		goto eO
	}
	fH = mn
	goto eM
eN:
	m.G0 = c6 + 16
	fI = fH
	goto O
bG:
	fJ = 0
	fK = base.B2i32(c7 == fJ)
	if fK != fJ {
		c8 = fK
		goto bH
	}
	o = c
	L = c
	p = K
	goto e
bI:
	m.StepsLeft = b - 1
	mC = Fn5298(m, 4179, c, 0)
	a = m.M
	b = m.StepsLeft
	mD = m.G1
	if mD == 1 {
		g = e
		h = c8
		i = c
		j = f
		k = K
		l = 11
		goto a
	}
	aI = mC
	goto bJ
bK:
	fL = 2
	c9 = 0
	mF = m.G1
	if mF == fL {
		goto eP
	}
	Z = fL
	fM = c9
	fN = c9
eQ:
	mN = m.G1
	if mN == 2 {
		goto eR
	}
	db = c9
eS:
	mU = m.G1
	if mU == 0 {
		goto eT
	}
	dc = fM
	bE = fN
eU:
	mW = m.G1
	if mW == 0 {
		goto eV
	}
	bF = dc
eW:
	mY = m.G1
	fP = 0
	if base.B2i32(mY == fP)|base.B2i32(db == fP) != 0 {
		goto eX
	}
	dd = bF
eY:
	m1 = m.G1
	if m1 == 0 {
		goto eZ
	}
	bG = Z
e0:
	m3 = m.G1
	if base.B2i32(m3 == 0)|base.B2i32(db == 1) != 0 {
		goto e1
	}
e2:
	m5 = m.G1
	if m5 == 0 {
		goto e3
	}
	de = bG
P:
	m6 = m.G1
	if m6 == 0 {
		goto e4
	}
Q:
	ng = m.G1
	if ng == 1 {
		g = e
		h = aI
		i = c
		j = f
		k = K
		l = 12
		goto a
	}
	goto bL
eP:
	mG = m.G2
	mH = m.G2
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	*(*int32)(unsafe.Add(a, uint32(mG))) = mI - 12
	mJ = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(mJ)))
	mK = *(*int32)(unsafe.Add(a, uint32(da)))
	mL = *(*int32)(unsafe.Add(a, uint32(da)+8))
	mM = *(*int32)(unsafe.Add(a, uint32(da)+4))
	Z = mK
	fM = mM
	fN = mL
	goto eQ
R:
	m7 = m.G2
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	*(*int32)(unsafe.Add(a, uint32(m8))) = fU
	m9 = m.G2
	na = m.G2
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	*(*int32)(unsafe.Add(a, uint32(m9))) = nb + 4
	nc = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(nc)))
	*(*int32)(unsafe.Add(a, uint32(df))) = fS
	*(*int32)(unsafe.Add(a, uint32(df)+4)) = fT
	*(*int32)(unsafe.Add(a, uint32(df)+8)) = bE
	nd = m.G2
	ne = m.G2
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	*(*int32)(unsafe.Add(a, uint32(nd))) = nf + 12
	goto Q
eR:
	mO = m.G2
	mP = m.G2
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	*(*int32)(unsafe.Add(a, uint32(mO))) = mQ - 4
	mR = m.G2
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	db = mT
	goto eS
eT:
	mV = m.G0
	fO = mV - 16
	m.G0 = fO
	dc = base.B2i32(Z == 2)
	bE = fO
	goto eU
eV:
	if dc != 0 {
		de = Z
		goto P
	}
	mX = *(*int32)(unsafe.Add(a, _consts[81]))
	bF = mX
	goto eW
eX:
	m.StepsLeft = b - 1
	mZ = Fn7644(m, Z, bF)
	a = m.M
	b = m.StepsLeft
	m0 = m.G1
	if m0 == 1 {
		fS = Z
		fT = bF
		fU = 0
		goto R
	}
	dd = mZ
	goto eY
eZ:
	if dd != 0 {
		de = Z
		goto P
	}
	m2 = *(*int32)(unsafe.Add(a, _consts[49]))
	bG = m2
	goto e0
e1:
	m.StepsLeft = b - 1
	Fn5082(m, bG, 25377627, 0)
	a = m.M
	b = m.StepsLeft
	fQ = 1
	m4 = m.G1
	if m4 == fQ {
		fS = bG
		fT = dd
		fU = fQ
		goto R
	}
	goto e2
e3:
	base.Wasm_trap_unreachable()
	for {
	}
e4:
	m.StepsLeft = b - 1
	fR = Fn11141(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bE)+12)) = fR
	*(*int32)(unsafe.Add(a, uint32(fR+76))) = de
	m.G0 = bE + 16
	goto Q
bM:
	fV = c
	goto bN
bO:
	fW = aI
	goto bP
bQ:
	bH = L
	goto bR
bS:
	if bH != 0 {
		N = bH
		goto f
	}
	fX = f & 3
	if fX != 0 {
		N = fX
		goto f
	}
	fY = *(*int32)(unsafe.Add(a, uint32(f)))
	nk = base.B2i32(fY&31 != 15)
	if fY&31 != 15 {
		N = nk
		goto f
	}
	if o == 10 {
		A = f
		goto b
	}
	if o == 0 {
		goto S
	}
	if o&3 != 0 {
		goto S
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(o)))
	nl = base.B2i32(fZ&31 == 4)
	if fZ&31 == 4 {
		N = nl
		goto f
	}
S:
	dg = o & 1
	goto bT
bU:
	if dg != 0 {
		goto T
	}
	aJ = o & 2
	if o == 0 {
		goto U
	}
	if aJ != 0 {
		goto U
	}
	nn = *(*int32)(unsafe.Add(a, uint32(o)))
	switch nn&31 - 10 {
	case 0:
		goto T
	default:
	case 5:
		gg = aJ
		goto bZ
	}
U:
	no = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if no&32 != 0 {
		di = aJ
		goto V
	}
	bI = 0
	np = base.B2i32(base.B2i32(aJ == bI) == base.B2i32(o == bI))
	if base.B2i32(aJ == bI) == base.B2i32(o == bI) {
		N = np
		goto f
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(o+4)))
	nq = *(*int32)(unsafe.Add(a, _consts[78]))
	if bJ == nq {
		di = bJ
		goto V
	}
	f0 = *(*int32)(unsafe.Add(a, _consts[79]))
	f1 = base.B2i32(f0 == bJ)
	if f0 == bJ {
		N = f1
		goto f
	}
	di = f1
V:
	dj = di
	goto bV
T:
	dh = o - 3
	switch dh {
	case 0:
		A = f
		goto b
	default:
		z = o
		dy = dh
		O = f
		goto t
	case 7:
		ab = dh
		goto b4
	}
bW:
	bK = 0
	ns = m.G1
	if ns == 2 {
		goto e5
	}
	ao = o
	bL = 3
	f2 = bK
	f3 = bK
	f4 = bK
e6:
	nC = m.G1
	if nC == 2 {
		goto e7
	}
	dk = bK
e8:
	nJ = m.G1
	if nJ == 0 {
		goto e9
	}
	aL = f2
	bM = f3
	bN = f4
fa:
	nL = m.G1
	f6 = 0
	if base.B2i32(nL == f6)|base.B2i32(dk == f6) != 0 {
		goto fb
	}
	aM = bM
fc:
	nO = m.G1
	if nO != 0 {
		goto fd
	}
	dl = base.B2i32(aM == 0)
fe:
	nP = m.G1
	if nP == 0 {
		goto ff
	}
	f8 = aM
fg:
	nS = m.G1
	if base.B2i32(nS == 0)|base.B2i32(dk == 1) != 0 {
		goto fh
	}
	do = ao
fi:
	nV = m.G1
	if nV != 0 {
		goto fj
	}
	if do&-3 != 0 {
		goto fk
	}
	f9 = 0
fl:
	ga = f9
fm:
	gb = ga
fn:
	nW = m.G1
	if nW == 0 {
		goto fo
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	n6 = m.G1
	if n6 == 1 {
		g = e
		h = o
		i = dj
		j = f
		k = p
		l = 13
		goto a
	}
	bQ = gf
	goto bX
e5:
	nt = m.G2
	nu = m.G2
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	*(*int32)(unsafe.Add(a, uint32(nt))) = nv - 20
	nw = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(nw)))
	nx = *(*int32)(unsafe.Add(a, uint32(aK)))
	ny = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	nz = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	nA = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	nB = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	ao = nx
	bL = nB
	f2 = ny
	f3 = nz
	f4 = nA
	goto e6
X:
	nX = m.G2
	nY = *(*int32)(unsafe.Add(a, uint32(nX)))
	*(*int32)(unsafe.Add(a, uint32(nY))) = ge
	nZ = m.G2
	n0 = m.G2
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	*(*int32)(unsafe.Add(a, uint32(nZ))) = n1 + 4
	n2 = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(n2)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = ao
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = gc
	*(*int32)(unsafe.Add(a, uint32(aN)+16)) = gd
	n3 = m.G2
	n4 = m.G2
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	*(*int32)(unsafe.Add(a, uint32(n3))) = n5 + 20
	gf = 0
	goto W
e7:
	nD = m.G2
	nE = m.G2
	nF = *(*int32)(unsafe.Add(a, uint32(nE)))
	*(*int32)(unsafe.Add(a, uint32(nD))) = nF - 4
	nG = m.G2
	nH = *(*int32)(unsafe.Add(a, uint32(nG)))
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	dk = nI
	goto e8
e9:
	nK = m.G0
	aa = nK - 32
	m.G0 = aa
	f5 = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(aa)+28)) = f5
	*(*int32)(unsafe.Add(a, uint32(aa)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(aa)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 303130
	aL = aa
	bM = f5
	bN = aa + 8
	goto fa
fb:
	m.StepsLeft = b - 1
	nM = Fn10881(m, bM, ao, 140, bN)
	a = m.M
	b = m.StepsLeft
	nN = m.G1
	if nN == 1 {
		gc = bM
		gd = bN
		ge = 0
		goto X
	}
	aM = nM
	goto fc
fd:
	dl = bN
	goto fe
ff:
	if dl != 0 {
		bP = aM
		goto m
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aM+8)))
	if dm == 0 {
		bP = dm
		goto m
	}
	bO = *(*int32)(unsafe.Add(a, uint32(dm+8)))
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	if nQ&15 != 1 {
		bP = bO
		goto m
	}
	nR = *(*int32)(unsafe.Add(a, uint32(bO+8)))
	if nR != 3713 {
		bP = bO
		goto m
	}
	if ao == bL {
		goto fp
	}
	f7 = 0
fq:
	gb = f7
	goto fn
m:
	*(*int32)(unsafe.Add(a, uint32(aL))) = bL
	f8 = bP
	goto fg
fp:
	f7 = 6
	goto fq
fh:
	dn = 1
	m.StepsLeft = b - 1
	nT = Fn10882(m, ao, 140, dn, aL)
	a = m.M
	b = m.StepsLeft
	nU = m.G1
	if nU == dn {
		gc = f8
		gd = dl
		ge = dn
		goto X
	}
	do = nT
	goto fi
fj:
	ga = do
	goto fm
fk:
	f9 = 6
	goto fl
fo:
	m.G0 = aL + 32
	gf = gb
	goto W
bY:
	n8 = base.B2i32(bQ == 0)
	if bQ == 0 {
		N = n8
		goto f
	}
	A = f
	goto b
b0:
	gh = *(*int32)(unsafe.Add(a, uint32(o+12)))
	oa = base.B2i32(gh != 3)
	if gh != 3 {
		N = oa
		goto f
	}
	gi = *(*int32)(unsafe.Add(a, uint32(o+16)))
	ob = base.B2i32(gi == 3)
	if gi == 3 {
		A = f
		goto b
	}
	gj = ob
	goto b1
b2:
	gk = base.B2i32(o != 10)
	if o != 10 {
		z = o
		dy = gk
		O = f
		goto t
	}
	gl = gk
	goto b3
b5:
	gm = f & 1
	if gm != 0 {
		aU = e
		aV = gm
		dV = ab
		aW = f
		goto w
	}
	oe = base.B2i32(f == 0)
	if f == 0 {
		dp = oe
		goto Y
	}
	gn = f & 2
	if gn != 0 {
		dp = gn
		goto Y
	}
	gp = *(*int32)(unsafe.Add(a, uint32(f)))
	gq = base.B2i32(gp&31 == 10)
	if gp&31 == 10 {
		aU = e
		aV = gq
		dV = ab
		aW = f
		goto w
	}
	dp = gq
Y:
	aO = dp
	goto b6
b7:
	gr = of
	goto b8
b9:
	og = m.G1
	if base.B2i32(og == 0)|base.B2i32(d == 14) != 0 {
		goto fr
	}
	bR = f
fs:
	oj = m.G1
	if base.B2i32(oj == 0)|base.B2i32(d == 15) != 0 {
		goto ft
	}
fu:
	oW = m.G1
	if oW == 0 {
		A = bR
		goto b
	}
	bV = bR
	goto ca
fr:
	m.StepsLeft = b - 1
	oh = Fn5298(m, 4180, f, 0)
	a = m.M
	b = m.StepsLeft
	oi = m.G1
	if oi == 1 {
		g = e
		h = aO
		i = ab
		j = f
		k = p
		l = 14
		goto a
	}
	bR = oh
	goto fs
ft:
	gs = 2
	dq = 0
	ok = m.G1
	if ok == gs {
		goto fv
	}
	ac = gs
	gt = dq
	gu = dq
fw:
	os = m.G1
	if os == 2 {
		goto fx
	}
	ds = dq
fy:
	oz = m.G1
	if oz == 0 {
		goto fz
	}
	dt = gt
	bS = gu
fA:
	oB = m.G1
	if oB == 0 {
		goto fB
	}
	bT = dt
fC:
	oD = m.G1
	gw = 0
	if base.B2i32(oD == gw)|base.B2i32(ds == gw) != 0 {
		goto fD
	}
	du = bT
fE:
	oG = m.G1
	if oG == 0 {
		goto fF
	}
	bU = ac
fG:
	oI = m.G1
	if base.B2i32(oI == 0)|base.B2i32(ds == 1) != 0 {
		goto fH
	}
fI:
	oK = m.G1
	if oK == 0 {
		goto fJ
	}
	dv = bU
Z:
	oL = m.G1
	if oL == 0 {
		goto fK
	}
aa:
	oV = m.G1
	if oV == 1 {
		g = e
		h = aO
		i = ab
		j = bR
		k = p
		l = 15
		goto a
	}
	goto fu
fv:
	ol = m.G2
	om = m.G2
	on = *(*int32)(unsafe.Add(a, uint32(om)))
	*(*int32)(unsafe.Add(a, uint32(ol))) = on - 12
	oo = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(oo)))
	op = *(*int32)(unsafe.Add(a, uint32(dr)))
	oq = *(*int32)(unsafe.Add(a, uint32(dr)+8))
	or = *(*int32)(unsafe.Add(a, uint32(dr)+4))
	ac = op
	gt = or
	gu = oq
	goto fw
ab:
	oM = m.G2
	oN = *(*int32)(unsafe.Add(a, uint32(oM)))
	*(*int32)(unsafe.Add(a, uint32(oN))) = gB
	oO = m.G2
	oP = m.G2
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	*(*int32)(unsafe.Add(a, uint32(oO))) = oQ + 4
	oR = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(oR)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = gz
	*(*int32)(unsafe.Add(a, uint32(dw)+4)) = gA
	*(*int32)(unsafe.Add(a, uint32(dw)+8)) = bS
	oS = m.G2
	oT = m.G2
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	*(*int32)(unsafe.Add(a, uint32(oS))) = oU + 12
	goto aa
fx:
	ot = m.G2
	ou = m.G2
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	*(*int32)(unsafe.Add(a, uint32(ot))) = ov - 4
	ow = m.G2
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	oy = *(*int32)(unsafe.Add(a, uint32(ox)))
	ds = oy
	goto fy
fz:
	oA = m.G0
	gv = oA - 16
	m.G0 = gv
	dt = base.B2i32(ac == 2)
	bS = gv
	goto fA
fB:
	if dt != 0 {
		dv = ac
		goto Z
	}
	oC = *(*int32)(unsafe.Add(a, _consts[81]))
	bT = oC
	goto fC
fD:
	m.StepsLeft = b - 1
	oE = Fn7644(m, ac, bT)
	a = m.M
	b = m.StepsLeft
	oF = m.G1
	if oF == 1 {
		gz = ac
		gA = bT
		gB = 0
		goto ab
	}
	du = oE
	goto fE
fF:
	if du != 0 {
		dv = ac
		goto Z
	}
	oH = *(*int32)(unsafe.Add(a, _consts[49]))
	bU = oH
	goto fG
fH:
	m.StepsLeft = b - 1
	Fn5082(m, bU, 25377627, 0)
	a = m.M
	b = m.StepsLeft
	gx = 1
	oJ = m.G1
	if oJ == gx {
		gz = bU
		gA = du
		gB = gx
		goto ab
	}
	goto fI
fJ:
	base.Wasm_trap_unreachable()
	for {
	}
fK:
	m.StepsLeft = b - 1
	gy = Fn11141(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bS)+12)) = gy
	*(*int32)(unsafe.Add(a, uint32(gy+76))) = dv
	m.G0 = bS + 16
	goto aa
cb:
	m.StepsLeft = b - 1
	oY = Fn7668(m, bV, 15, 25241853, 3521)
	a = m.M
	b = m.StepsLeft
	oZ = m.G1
	if oZ == 1 {
		g = e
		h = aO
		i = ab
		j = bV
		k = p
		l = 16
		goto a
	}
	dx = oY
	goto cc
cd:
	o2 = *(*int32)(unsafe.Add(a, _consts[76]))
	bW = o2
	goto ce
cf:
	m.StepsLeft = b - 1
	o4 = Fn7644(m, O, bW)
	a = m.M
	b = m.StepsLeft
	o5 = m.G1
	if o5 == 1 {
		g = e
		h = z
		i = bW
		j = O
		k = p
		l = 17
		goto a
	}
	aP = o4
	goto cg
ch:
	gC = o6
	goto ci
cj:
	if B != 0 {
		dz = aP
		bZ = O
		goto co
	}
	bX = I + 12
	goto ck
cl:
	m.StepsLeft = b - 1
	o9 = Fn5298(m, 4180, O, bX)
	a = m.M
	b = m.StepsLeft
	pa = m.G1
	if pa == 1 {
		g = e
		h = z
		i = bX
		j = O
		k = p
		l = 18
		goto a
	}
	bY = o9
	goto cm
cn:
	gD = *(*int32)(unsafe.Add(a, uint32(I)+12))
	gE = base.B2i32(gD == 0)
	if gD == 0 {
		dA = gE
		r = bY
		goto u
	}
	d0 = e
	d1 = z
	d2 = gE
	d3 = bY
	goto y
cp:
	gF = 0
	pd = m.G1
	if pd == 2 {
		goto fL
	}
	R = bZ
fM:
	pk = m.G1
	if pk == 2 {
		goto fN
	}
	gG = gF
fO:
	pr = m.G1
	if pr != 0 {
		goto fP
	}
	gH = base.B2i32(R == 0)
fQ:
	ps = m.G1
	if ps == 0 {
		goto fR
	}
fS:
	pu = m.G1
	gI = 0
	if base.B2i32(pu == gI)|base.B2i32(gG == gI) != 0 {
		goto fT
	}
	gJ = R
fU:
	gK = gJ
fV:
	px = m.G1
	if px == 0 {
		goto fW
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	pI = m.G1
	if pI == 1 {
		g = e
		h = z
		i = dz
		j = bZ
		k = p
		l = 19
		goto a
	}
	gN = gM
	goto cq
fL:
	pe = m.G2
	pf = m.G2
	pg = *(*int32)(unsafe.Add(a, uint32(pf)))
	*(*int32)(unsafe.Add(a, uint32(pe))) = pg - 4
	ph = m.G2
	pi = *(*int32)(unsafe.Add(a, uint32(ph)))
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	R = pj
	goto fM
fX:
	py = m.G2
	pz = *(*int32)(unsafe.Add(a, uint32(py)))
	*(*int32)(unsafe.Add(a, uint32(pz))) = 0
	pA = m.G2
	pB = m.G2
	pC = *(*int32)(unsafe.Add(a, uint32(pB)))
	gL = 4
	*(*int32)(unsafe.Add(a, uint32(pA))) = pC + gL
	pD = m.G2
	pE = *(*int32)(unsafe.Add(a, uint32(pD)))
	*(*int32)(unsafe.Add(a, uint32(pE))) = R
	pF = m.G2
	pG = m.G2
	pH = *(*int32)(unsafe.Add(a, uint32(pG)))
	*(*int32)(unsafe.Add(a, uint32(pF))) = pH + gL
	gM = 0
	goto ac
fN:
	pl = m.G2
	pm = m.G2
	pn = *(*int32)(unsafe.Add(a, uint32(pm)))
	*(*int32)(unsafe.Add(a, uint32(pl))) = pn - 4
	po = m.G2
	pp = *(*int32)(unsafe.Add(a, uint32(po)))
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	gG = pq
	goto fO
fP:
	gH = gF
	goto fQ
fR:
	if gH != 0 {
		goto ad
	}
	if R&3 != 0 {
		goto ad
	}
	pt = *(*int32)(unsafe.Add(a, uint32(R)))
	if pt&31 == 15 {
		gK = R
		goto fV
	}
ad:
	goto fS
fT:
	m.StepsLeft = b - 1
	pv = Fn7671(m, R, 15, 25241853, 3521)
	a = m.M
	b = m.StepsLeft
	pw = m.G1
	if pw == 1 {
		goto fX
	}
	gJ = pv
	goto fU
fW:
	gM = gK
	goto ac
cr:
	pK = *(*int32)(unsafe.Add(a, _consts[76]))
	b0 = pK
	goto cs
ct:
	m.StepsLeft = b - 1
	pM = Fn7644(m, z, b0)
	a = m.M
	b = m.StepsLeft
	pN = m.G1
	if pN == 1 {
		g = e
		h = z
		i = b0
		j = r
		k = p
		l = 20
		goto a
	}
	aQ = pM
	goto cu
cv:
	gO = pO
	goto cw
cx:
	if B != 0 {
		b3 = z
		dC = aQ
		goto cC
	}
	b1 = I + 12
	goto cy
cz:
	m.StepsLeft = b - 1
	pR = Fn5298(m, 4180, z, b1)
	a = m.M
	b = m.StepsLeft
	pS = m.G1
	if pS == 1 {
		g = e
		h = z
		i = b1
		j = r
		k = p
		l = 21
		goto a
	}
	b2 = pR
	goto cA
cB:
	dB = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if dB != 0 {
		d0 = e
		d1 = b2
		d2 = dB
		d3 = r
		goto y
	}
	u = b2
	dD = dB
	goto v
cD:
	gP = 0
	pV = m.G1
	if pV == 2 {
		goto fY
	}
	S = b3
fZ:
	p2 = m.G1
	if p2 == 2 {
		goto f0
	}
	gQ = gP
f1:
	p9 = m.G1
	if p9 != 0 {
		goto f2
	}
	gR = base.B2i32(S == 0)
f3:
	qa = m.G1
	if qa == 0 {
		goto f4
	}
f5:
	qc = m.G1
	gS = 0
	if base.B2i32(qc == gS)|base.B2i32(gQ == gS) != 0 {
		goto f6
	}
	gT = S
f7:
	gU = gT
f8:
	qf = m.G1
	if qf == 0 {
		goto f9
	}
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	qq = m.G1
	if qq == 1 {
		g = e
		h = b3
		i = dC
		j = r
		k = p
		l = 22
		goto a
	}
	gX = gW
	goto cE
fY:
	pW = m.G2
	pX = m.G2
	pY = *(*int32)(unsafe.Add(a, uint32(pX)))
	*(*int32)(unsafe.Add(a, uint32(pW))) = pY - 4
	pZ = m.G2
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)))
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)))
	S = p1
	goto fZ
ga:
	qg = m.G2
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	*(*int32)(unsafe.Add(a, uint32(qh))) = 0
	qi = m.G2
	qj = m.G2
	qk = *(*int32)(unsafe.Add(a, uint32(qj)))
	gV = 4
	*(*int32)(unsafe.Add(a, uint32(qi))) = qk + gV
	ql = m.G2
	qm = *(*int32)(unsafe.Add(a, uint32(ql)))
	*(*int32)(unsafe.Add(a, uint32(qm))) = S
	qn = m.G2
	qo = m.G2
	qp = *(*int32)(unsafe.Add(a, uint32(qo)))
	*(*int32)(unsafe.Add(a, uint32(qn))) = qp + gV
	gW = 0
	goto ae
f0:
	p3 = m.G2
	p4 = m.G2
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)))
	*(*int32)(unsafe.Add(a, uint32(p3))) = p5 - 4
	p6 = m.G2
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)))
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)))
	gQ = p8
	goto f1
f2:
	gR = gP
	goto f3
f4:
	if gR != 0 {
		goto af
	}
	if S&3 != 0 {
		goto af
	}
	qb = *(*int32)(unsafe.Add(a, uint32(S)))
	if qb&31 == 15 {
		gU = S
		goto f8
	}
af:
	goto f5
f6:
	m.StepsLeft = b - 1
	qd = Fn7671(m, S, 15, 25241853, 3521)
	a = m.M
	b = m.StepsLeft
	qe = m.G1
	if qe == 1 {
		goto ga
	}
	gT = qd
	goto f7
f9:
	gW = gU
	goto ae
cF:
	qs = *(*int32)(unsafe.Add(a, _consts[76]))
	b4 = qs
	goto cG
cH:
	m.StepsLeft = b - 1
	qu = Fn7644(m, r, b4)
	a = m.M
	b = m.StepsLeft
	qv = m.G1
	if qv == 1 {
		g = e
		h = u
		i = b4
		j = r
		k = p
		l = 23
		goto a
	}
	b5 = qu
	goto cI
cJ:
	qx = base.B2i32(b5 == 0)
	if b5 == 0 {
		T = e
		x = u
		aX = qx
		ae = r
		goto j
	}
	qy = *(*int32)(unsafe.Add(a, _consts[76]))
	b6 = qy
	goto cK
cL:
	m.StepsLeft = b - 1
	qA = Fn7644(m, u, b6)
	a = m.M
	b = m.StepsLeft
	qB = m.G1
	if qB == 1 {
		g = e
		h = u
		i = b6
		j = r
		k = p
		l = 24
		goto a
	}
	b7 = qA
	goto cM
cN:
	qD = base.B2i32(b7 == 0)
	if b7 == 0 {
		T = e
		x = u
		aX = qD
		ae = r
		goto j
	}
	if r&1 == 0 {
		goto gb
	}
gc:
	g0 = u & 1
	if g0 != 0 {
		T = e
		x = u
		aX = g0
		ae = r
		goto j
	}
	qG = base.B2i32(u == 0)
	if u == 0 {
		ap = qG
		goto h
	}
	g1 = u & 2
	if g1 != 0 {
		ap = g1
		goto h
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(u)))
	g3 = base.B2i32(g2&31 == 10)
	if g2&31 == 10 {
		T = e
		x = u
		aX = g3
		ae = r
		goto j
	}
	ap = g3
h:
	b8 = I + 12
	dE = ap
	goto cO
gb:
	qE = base.B2i32(r == 0)
	if r == 0 {
		ap = qE
		goto h
	}
	gY = r & 2
	if gY != 0 {
		ap = gY
		goto h
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(r)))
	qF = base.B2i32(gZ&31 != 10)
	if gZ&31 != 10 {
		ap = qF
		goto h
	}
	goto gc
cP:
	m.StepsLeft = b - 1
	qI = Fn5298(m, 4180, r, b8)
	a = m.M
	b = m.StepsLeft
	qJ = m.G1
	if qJ == 1 {
		g = b8
		h = u
		i = dE
		j = r
		k = p
		l = 25
		goto a
	}
	b9 = qI
	goto cQ
cR:
	qL = *(*int32)(unsafe.Add(a, uint32(I)+12))
	aR = base.B2i32(qL == 0)
	goto cS
cT:
	g4 = qM
	goto cU
cV:
	qN = m.G1
	if base.B2i32(qN == 0)|base.B2i32(d == 26) != 0 {
		goto gd
	}
ge:
	rq = m.G1
	if rq != 0 {
		goto gf
	}
	hf = r
gg:
	cd = hf
	goto cW
gd:
	g5 = 2
	dF = 0
	qO = m.G1
	if qO == g5 {
		goto gh
	}
	ad = g5
	g6 = dF
	g7 = dF
gi:
	qW = m.G1
	if qW == 2 {
		goto gj
	}
	dH = dF
gk:
	q3 = m.G1
	if q3 == 0 {
		goto gl
	}
	dI = g6
	ca = g7
gm:
	q5 = m.G1
	if q5 == 0 {
		goto gn
	}
	cb = dI
gp:
	q7 = m.G1
	g9 = 0
	if base.B2i32(q7 == g9)|base.B2i32(dH == g9) != 0 {
		goto gq
	}
	dJ = cb
gr:
	ra = m.G1
	if ra == 0 {
		goto gs
	}
	cc = ad
gt:
	rc = m.G1
	if base.B2i32(rc == 0)|base.B2i32(dH == 1) != 0 {
		goto gu
	}
gv:
	re = m.G1
	if re == 0 {
		goto gw
	}
	dK = cc
ag:
	rf = m.G1
	if rf == 0 {
		goto gx
	}
ah:
	rp = m.G1
	if rp == 1 {
		g = aR
		h = u
		i = b9
		j = r
		k = p
		l = 26
		goto a
	}
	goto ge
gh:
	qP = m.G2
	qQ = m.G2
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	*(*int32)(unsafe.Add(a, uint32(qP))) = qR - 12
	qS = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(qS)))
	qT = *(*int32)(unsafe.Add(a, uint32(dG)))
	qU = *(*int32)(unsafe.Add(a, uint32(dG)+8))
	qV = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	ad = qT
	g6 = qV
	g7 = qU
	goto gi
ai:
	rg = m.G2
	rh = *(*int32)(unsafe.Add(a, uint32(rg)))
	*(*int32)(unsafe.Add(a, uint32(rh))) = he
	ri = m.G2
	rj = m.G2
	rk = *(*int32)(unsafe.Add(a, uint32(rj)))
	*(*int32)(unsafe.Add(a, uint32(ri))) = rk + 4
	rl = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(rl)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = hc
	*(*int32)(unsafe.Add(a, uint32(dL)+4)) = hd
	*(*int32)(unsafe.Add(a, uint32(dL)+8)) = ca
	rm = m.G2
	rn = m.G2
	ro = *(*int32)(unsafe.Add(a, uint32(rn)))
	*(*int32)(unsafe.Add(a, uint32(rm))) = ro + 12
	goto ah
gj:
	qX = m.G2
	qY = m.G2
	qZ = *(*int32)(unsafe.Add(a, uint32(qY)))
	*(*int32)(unsafe.Add(a, uint32(qX))) = qZ - 4
	q0 = m.G2
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)))
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)))
	dH = q2
	goto gk
gl:
	q4 = m.G0
	g8 = q4 - 16
	m.G0 = g8
	dI = base.B2i32(ad == 2)
	ca = g8
	goto gm
gn:
	if dI != 0 {
		dK = ad
		goto ag
	}
	q6 = *(*int32)(unsafe.Add(a, _consts[81]))
	cb = q6
	goto gp
gq:
	m.StepsLeft = b - 1
	q8 = Fn7644(m, ad, cb)
	a = m.M
	b = m.StepsLeft
	q9 = m.G1
	if q9 == 1 {
		hc = ad
		hd = cb
		he = 0
		goto ai
	}
	dJ = q8
	goto gr
gs:
	if dJ != 0 {
		dK = ad
		goto ag
	}
	rb = *(*int32)(unsafe.Add(a, _consts[49]))
	cc = rb
	goto gt
gu:
	m.StepsLeft = b - 1
	Fn5082(m, cc, 25377627, 0)
	a = m.M
	b = m.StepsLeft
	ha = 1
	rd = m.G1
	if rd == ha {
		hc = cc
		hd = dJ
		he = ha
		goto ai
	}
	goto gv
gw:
	base.Wasm_trap_unreachable()
	for {
	}
gx:
	m.StepsLeft = b - 1
	hb = Fn11141(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ca)+12)) = hb
	*(*int32)(unsafe.Add(a, uint32(hb+76))) = dK
	m.G0 = ca + 16
	goto ah
gf:
	hf = b9
	goto gg
cX:
	dM = 0
	rs = m.G1
	if rs == 2 {
		goto gy
	}
	D = cd
	aS = u
	hg = dM
gz:
	rA = m.G1
	if rA == 2 {
		goto gA
	}
	dO = dM
gB:
	rH = m.G1
	if rH == 0 {
		goto gC
	}
	dP = dM
	aT = hg
gD:
	rJ = m.G1
	if rJ != 0 {
		goto gE
	}
	if dP != 0 {
		dS = D
		goto aj
	}
	hi = D & 1
gF:
	rK = m.G1
	if hi|rK == 0 {
		goto gG
	}
gH:
	rM = m.G1
	hj = 0
	if base.B2i32(rM == hj)|base.B2i32(dO == hj) != 0 {
		goto gI
	}
	dQ = D
gJ:
	rP = m.G1
	if rP == 0 {
		dS = dQ
		goto aj
	}
	aq = dQ
r:
	rQ = m.G1
	if rQ == 0 {
		goto gK
	}
gL:
	rR = m.G1
	if base.B2i32(rR == 0)|base.B2i32(dO == 1) != 0 {
		goto gM
	}
	hk = aq
gN:
	dS = hk
aj:
	rU = m.G1
	if rU == 0 {
		goto gO
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	r4 = m.G1
	if r4 == 1 {
		g = aR
		h = u
		i = cd
		j = r
		k = p
		l = 27
		goto a
	}
	dU = hn
	goto cY
gy:
	rt = m.G2
	ru = m.G2
	rv = *(*int32)(unsafe.Add(a, uint32(ru)))
	*(*int32)(unsafe.Add(a, uint32(rt))) = rv - 12
	rw = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(rw)))
	rx = *(*int32)(unsafe.Add(a, uint32(dN)))
	ry = *(*int32)(unsafe.Add(a, uint32(dN)+4))
	rz = *(*int32)(unsafe.Add(a, uint32(dN)+8))
	D = rx
	aS = ry
	hg = rz
	goto gz
al:
	rV = m.G2
	rW = *(*int32)(unsafe.Add(a, uint32(rV)))
	*(*int32)(unsafe.Add(a, uint32(rW))) = hm
	rX = m.G2
	rY = m.G2
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)))
	*(*int32)(unsafe.Add(a, uint32(rX))) = rZ + 4
	r0 = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(r0)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = hl
	*(*int32)(unsafe.Add(a, uint32(dT)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(dT)+8)) = aT
	r1 = m.G2
	r2 = m.G2
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)))
	*(*int32)(unsafe.Add(a, uint32(r1))) = r3 + 12
	hn = 0
	goto ak
gA:
	rB = m.G2
	rC = m.G2
	rD = *(*int32)(unsafe.Add(a, uint32(rC)))
	*(*int32)(unsafe.Add(a, uint32(rB))) = rD - 4
	rE = m.G2
	rF = *(*int32)(unsafe.Add(a, uint32(rE)))
	rG = *(*int32)(unsafe.Add(a, uint32(rF)))
	dO = rG
	goto gB
gC:
	rI = m.G0
	hh = rI - 16
	m.G0 = hh
	dP = base.B2i32(aS == 3)
	aT = hh
	goto gD
gE:
	hi = dP
	goto gF
gG:
	if D == 0 {
		aq = D
		goto r
	}
	if D&2 != 0 {
		aq = D
		goto r
	}
	rL = *(*int32)(unsafe.Add(a, uint32(D)))
	if rL&31 != 10 {
		aq = D
		goto r
	}
	goto gH
gI:
	m.StepsLeft = b - 1
	rN = Fn7500(m, D, aS)
	a = m.M
	b = m.StepsLeft
	rO = m.G1
	if rO == 1 {
		hl = D
		hm = 0
		goto al
	}
	dQ = rN
	goto gJ
gK:
	*(*int32)(unsafe.Add(a, uint32(aT))) = aS
	goto gL
gM:
	dR = 1
	m.StepsLeft = b - 1
	rS = Fn10882(m, aq, 47, dR, aT)
	a = m.M
	b = m.StepsLeft
	rT = m.G1
	if rT == dR {
		hl = aq
		hm = dR
		goto al
	}
	hk = rS
	goto gN
gO:
	m.G0 = aT + 16
	hn = dS
	goto ak
cZ:
	ce = dV
	goto c0
c1:
	m.StepsLeft = b - 1
	r8 = Fn8700(m, aW)
	a = m.M
	b = m.StepsLeft
	r9 = m.G1
	if r9 == 1 {
		g = aU
		h = aV
		i = ce
		j = aW
		k = p
		l = 28
		goto a
	}
	dW = r8
	goto c2
c3:
	cf = aX
	goto c4
c5:
	m.StepsLeft = b - 1
	sd = Fn8700(m, ae)
	a = m.M
	b = m.StepsLeft
	se = m.G1
	if se == 1 {
		g = T
		h = x
		i = cf
		j = ae
		k = p
		l = 29
		goto a
	}
	cg = sd
	goto c6
c7:
	if x == 10 {
		aY = T
		ci = x
		aZ = cf
		a0 = cg
		goto x
	}
	ho = 1
	if x&ho != 0 {
		ch = ho
		goto s
	}
	dX = 0
	if x == dX {
		ch = dX
		goto s
	}
	if x&2 != 0 {
		ch = dX
		goto s
	}
	sg = *(*int32)(unsafe.Add(a, uint32(x)))
	ch = base.B2i32(sg&31 == 10)
s:
	hp = ch | B
	if hp != 0 {
		dY = hp
		goto c8
	}
	A = 2
	goto b
c9:
	m.StepsLeft = b - 1
	si = Fn8700(m, x)
	a = m.M
	b = m.StepsLeft
	sj = m.G1
	if sj == 1 {
		g = T
		h = x
		i = dY
		j = cg
		k = p
		l = 30
		goto a
	}
	hq = si
	goto da
db:
	m.StepsLeft = b - 1
	sl = Fn8665(m, aY, a0, aZ)
	a = m.M
	b = m.StepsLeft
	sm = m.G1
	if sm == 1 {
		g = aY
		h = ci
		i = aZ
		j = a0
		k = p
		l = 31
		goto a
	}
	dZ = sl
	goto dc
dd:
	d4 = d3
	goto de
df:
	hr = 2
	d5 = 0
	sq = m.G1
	if sq == hr {
		goto gP
	}
	af = hr
	hs = d5
	ht = d5
gQ:
	sy = m.G1
	if sy == 2 {
		goto gR
	}
	d7 = d5
gS:
	sF = m.G1
	if sF == 0 {
		goto gT
	}
	d8 = hs
	cj = ht
gU:
	sH = m.G1
	if sH == 0 {
		goto gV
	}
	ck = d8
gW:
	sJ = m.G1
	hv = 0
	if base.B2i32(sJ == hv)|base.B2i32(d7 == hv) != 0 {
		goto gX
	}
	d9 = ck
gY:
	sM = m.G1
	if sM == 0 {
		goto gZ
	}
	cl = af
g0:
	sO = m.G1
	if base.B2i32(sO == 0)|base.B2i32(d7 == 1) != 0 {
		goto g1
	}
g2:
	sQ = m.G1
	if sQ == 0 {
		goto g3
	}
	ea = cl
am:
	sR = m.G1
	if sR == 0 {
		goto g4
	}
an:
	s1 = m.G1
	if s1 == 1 {
		g = d0
		h = d1
		i = d2
		j = d4
		k = p
		l = 32
		goto a
	}
	goto dg
gP:
	sr = m.G2
	ss = m.G2
	st = *(*int32)(unsafe.Add(a, uint32(ss)))
	*(*int32)(unsafe.Add(a, uint32(sr))) = st - 12
	su = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(su)))
	sv = *(*int32)(unsafe.Add(a, uint32(d6)))
	sw = *(*int32)(unsafe.Add(a, uint32(d6)+8))
	sx = *(*int32)(unsafe.Add(a, uint32(d6)+4))
	af = sv
	hs = sx
	ht = sw
	goto gQ
ao:
	sS = m.G2
	sT = *(*int32)(unsafe.Add(a, uint32(sS)))
	*(*int32)(unsafe.Add(a, uint32(sT))) = hA
	sU = m.G2
	sV = m.G2
	sW = *(*int32)(unsafe.Add(a, uint32(sV)))
	*(*int32)(unsafe.Add(a, uint32(sU))) = sW + 4
	sX = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(sX)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = hy
	*(*int32)(unsafe.Add(a, uint32(eb)+4)) = hz
	*(*int32)(unsafe.Add(a, uint32(eb)+8)) = cj
	sY = m.G2
	sZ = m.G2
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)))
	*(*int32)(unsafe.Add(a, uint32(sY))) = s0 + 12
	goto an
gR:
	sz = m.G2
	sA = m.G2
	sB = *(*int32)(unsafe.Add(a, uint32(sA)))
	*(*int32)(unsafe.Add(a, uint32(sz))) = sB - 4
	sC = m.G2
	sD = *(*int32)(unsafe.Add(a, uint32(sC)))
	sE = *(*int32)(unsafe.Add(a, uint32(sD)))
	d7 = sE
	goto gS
gT:
	sG = m.G0
	hu = sG - 16
	m.G0 = hu
	d8 = base.B2i32(af == 2)
	cj = hu
	goto gU
gV:
	if d8 != 0 {
		ea = af
		goto am
	}
	sI = *(*int32)(unsafe.Add(a, _consts[81]))
	ck = sI
	goto gW
gX:
	m.StepsLeft = b - 1
	sK = Fn7644(m, af, ck)
	a = m.M
	b = m.StepsLeft
	sL = m.G1
	if sL == 1 {
		hy = af
		hz = ck
		hA = 0
		goto ao
	}
	d9 = sK
	goto gY
gZ:
	if d9 != 0 {
		ea = af
		goto am
	}
	sN = *(*int32)(unsafe.Add(a, _consts[49]))
	cl = sN
	goto g0
g1:
	m.StepsLeft = b - 1
	Fn5082(m, cl, 25377627, 0)
	a = m.M
	b = m.StepsLeft
	hw = 1
	sP = m.G1
	if sP == hw {
		hy = cl
		hz = d9
		hA = hw
		goto ao
	}
	goto g2
g3:
	base.Wasm_trap_unreachable()
	for {
	}
g4:
	m.StepsLeft = b - 1
	hx = Fn11141(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cj)+12)) = hx
	*(*int32)(unsafe.Add(a, uint32(hx+76))) = ea
	m.G0 = cj + 16
	goto an
dh:
	m.G0 = I + 16
	m.StepsLeft = b
	return A
}
func Fn10507(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, gL, gM, gN, gO, gP, c, gQ, gR, gS, gT, gU, gV, gW, gX, gY int32
	var gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he int32
	var hf, hg, hh, hi, hj, hk, hl, hm, k, aB, cn, aC, co, P, dJ, dK int32
	var dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0 int32
	var d1, d2, d3, d4, d5, d6, d7, d8, d9, hn, ho, hp, hq, hr, hs, ht int32
	var p, hu, hv, Q, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, g int32
	var el, i, n, s, D, R, L, T, an, ao, ap, aq, aD, aE, aF, bi int32
	var bj, bk, bl, cp, cq, cr, cs, ct, f, aG, aH, aI, aJ, aK, E, q int32
	var hw, hx, U, hy, hz, em, aL, bm, bn, aM, cu, hA, en, eo, ep, hB int32
	var cv, hC, eq, cw, cx, bo, cy, cz, N, hD, er, es, cA, et, hE, eu int32
	var ev, hF, cB, ew, hG, aN, ex, ey, cC, cD, V, hH, bp, hI, aO, ar int32
	var as, hJ, hK, ez, cE, cF, hL, eA, cG, cH, cI, cJ, cK, cL, eB, hM int32
	var hN, hO, bq, eC, eD, cM, cN, cO, cP, cQ, hP, br, aP, cR, t, F int32
	var G, H, hQ, bs, eE, hR, bt, aQ, hS, eF, hT, hU, aR, hV, eG, eH int32
	var cS, at, bu, hW, bv, hX, bw, hY, bx, au, hZ, h0, eI, h1, aS, h2 int32
	var eJ, eK, cT, by, bz, h3, eL, eM, eN, cU, bA, aT, h4, aU, h5, h6 int32
	var h7, cV, h8, eO, eP, cW, eQ, cX, h9, bB, ia, ib, ic, aV, id, eR int32
	var eS, aW, r, W, X, Y, Z, aa, ie, ig, ih, ii, ij, aX, eT, eU int32
	var eV, eW, ik, il, eX, eY, eZ, e0, e1, O, h, I, J, u, l, j int32
	var im, in, bC, io, e2, cY, cZ, ip, iq, ir, e3, c0, c1, is, it, iu int32
	var bD, iv, c2, bE, bF, bG, iw, ix, iy, bH, iz, e4, iA, iB, iC, iD int32
	var iE, e5, iF, iG, bI, e6, iH, c3, iI, iJ, iK, iL, iM, iN, iO, iP int32
	var e7, iQ, iR, c4, iS, e8, e9, fa, iT, iU, fb, iV, iW, iX, iY, iZ int32
	var i0, fc, i1, i2, i3, fd, i4, fe, i5, c5, c6, aY, aZ, ff, fg, fh int32
	var fi, c7, c8, fj, bJ, fk, fl, fm, fn, fo, fp, c9, da, bK, i6, fq int32
	var fr, bL, a0, a1, bM, i7, i8, i9, bN, ja, fs, ft, fu, db, dc, dd int32
	var jb, fv, fw, fx, bO, bP, a2, jc, jd, a3, je, fy, de, df, jf, jg int32
	var jh, fz, dg, dh, ji, jj, jk, bQ, jl, di, bR, bS, bT, jm, jn, jo int32
	var bU, jp, fA, jq, jr, js, jt, ju, fB, jv, jw, bV, fC, jx, dj, jy int32
	var jz, jA, jB, jC, jD, jE, jF, fD, jG, jH, dk, jI, fE, fF, fG, jJ int32
	var jK, fH, jL, jM, jN, jO, jP, jQ, fI, jR, jS, jT, fJ, jU, fK, jV int32
	var dl, dm, a4, a5, fL, fM, fN, fO, dn, do, fP, bW, fQ, fR, fS, fT int32
	var fU, fV, dp, dq, bX, jW, fW, fX, bY, av, aw, a6, jX, jY, jZ, bZ int32
	var j0, fY, fZ, f0, f1, f2, j1, j2, j3, f3, dr, ds, a7, a8, f4, f5 int32
	var f6, f7, dt, du, f8, f9, a9, ba, b0, bb, j4, bc, bd, be, j5, j6 int32
	var j7, ab, j8, j9, ka, ga, kb, gb, gc, ac, dv, K, S, b1, kc, b2 int32
	var kd, gd, ge, gf, ax, ad, gg, gh, ke, gi, gj, gk, b3, dw, kf, dx int32
	var kg, kh, ki, kj, kk, ay, kl, km, kn, ko, kp, kq, ae, b4, dy, b5 int32
	var gl, gm, kr, ks, kt, ku, kv, kw, kx, gn, ky, kz, gp, b6, o, kA int32
	var gq, gr, kB, gs, dz, dA, dB, kC, gt, kD, kE, dC, kF, kG, kH, dD int32
	var kI, kJ, kK, kL, kM, kN, kO, az, kP, kQ, kR, gu, kS, gv, kT, b7 int32
	var kU, b8, kV, b9, kW, ca, kX, dE, aA, gw, gx, gy, gz, dF, gA, gB int32
	var gC, dG, gD, gE, kY, bf, gF, cb, af, kZ, k0, k1, cc, k2, k3, cd int32
	var gG, ce, gH, cf, cg, ch, ci, k4, gI, gJ, ag, ah, ai, aj, ak, al int32
	var am, k5, cj, dH, ck, cl, bg, bh, cm, k6, gK, v, w, x, y, z int32
	var A, B, C, k7, k8, k9, la, lb, lc, d, ld, le, lf int32
	var dI, lg, lh int64
	e = 0
	gL = m.G1
	if gL == 2 {
		goto w
	}
	k = l0
	aB = l1
	cn = l2
	aC = l3
	co = l4
	P = l5
	dJ = e
	dK = e
	dL = e
	dM = e
	dN = e
	dO = e
	dP = e
	dQ = e
	dR = e
	dS = e
	dT = e
	dU = e
	dV = e
	dW = e
	dX = e
	dY = e
	dZ = e
	d0 = e
	d1 = e
	d2 = e
	d3 = e
	d4 = e
	d5 = e
	d6 = e
	d7 = e
	d8 = e
	d9 = e
x:
	hn = m.G1
	if hn == 2 {
		goto y
	}
	p = e
z:
	hu = m.G1
	if hu == 0 {
		goto A
	}
	ej = cn
	ek = co
	g = dJ
	el = dK
	i = dL
	n = dM
	s = dO
	D = dQ
	R = dR
	L = dS
	T = dT
	an = dU
	ao = dV
	ap = dW
	aq = dX
	aD = dY
	aE = dZ
	aF = d0
	bi = d1
	bj = d2
	bk = d3
	bl = d4
	cp = d5
	cq = d6
	cr = d7
	cs = d8
	ct = d9
B:
	f = k
	aG = aB
	aH = ej
	aI = aC
	aJ = ek
	aK = el
	E = dN
	q = dP
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hw = m.G1
	if hw == 0 {
		goto C
	}
	U = aI
D:
	hy = m.G1
	if hy == 0 {
		goto E
	}
	br = aG
	aP = aH
	cR = U
	t = aJ
	F = aK
	G = E
	H = q
F:
	hQ = m.G1
	if hQ == 0 {
		goto G
	}
	bt = br
	aQ = cR
H:
	hS = m.G1
	eF = 0
	if base.B2i32(hS == eF)|base.B2i32(p == eF) != 0 {
		goto I
	}
	aR = aP
J:
	hV = m.G1
	if hV == 0 {
		goto K
	}
	eH = bt
L:
	cS = eH
	at = aR
	bu = aQ
i:
	hW = m.G1
	if hW != 0 {
		goto M
	}
	bv = t | base.B2i32(T == 0)
N:
	hX = m.G1
	if hX == 0 {
		goto O
	}
	bx = bv
	au = bu
P:
	hZ = m.G1
	if base.B2i32(hZ == 0)|base.B2i32(p == 1) != 0 {
		goto Q
	}
	aS = at
R:
	h2 = m.G1
	if h2 == 0 {
		goto S
	}
	cT = bx
	by = aS
	bz = au
T:
	h3 = m.G1
	if h3 == 0 {
		goto U
	}
	eN = cT
V:
	cU = eN
	bA = by
	aT = bz
j:
	h4 = m.G1
	if h4 != 0 {
		goto W
	}
	aU = g + 48
X:
	h5 = m.G1
	if base.B2i32(h5 == 0)|base.B2i32(p == 2) != 0 {
		goto Y
	}
	cV = bA
Z:
	h8 = m.G1
	if h8 == 0 {
		aW = aU
		r = cV
		W = aT
		X = t
		Y = F
		Z = G
		aa = H
		goto e
	}
	eO = aU
	eP = cV
	cW = aT
aa:
	eQ = eO
	cX = eP
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h9 = m.G1
	if h9 != 0 {
		goto ac
	}
	bB = g + 48
ad:
	ia = m.G1
	if base.B2i32(ia == 0)|base.B2i32(p == 3) != 0 {
		goto ae
	}
	aV = cX
af:
	id = m.G1
	if id == 0 {
		goto ag
	}
	eS = bB
ah:
	aW = eS
	r = aV
	W = cW
	X = t
	Y = F
	Z = G
	aa = H
e:
	ie = m.G1
	if ie == 0 {
		goto ai
	}
	eZ = aW
	e0 = W
	e1 = X
aj:
	O = eZ
	h = r
	I = e0
	J = e1
	u = Y
	l = Z
	j = aa
b:
	im = m.G1
	if im == 0 {
		goto ak
	}
	bC = O
al:
	io = m.G1
	if io == 0 {
		goto am
	}
	cY = bC
	cZ = I
an:
	ip = m.G1
	if ip == 0 {
		goto ao
	}
	c2 = cY
	bE = cZ
	bF = J
	bG = u
ap:
	iw = m.G1
	if iw == 0 {
		goto aq
	}
	bH = c2
ar:
	iz = m.G1
	if base.B2i32(iz == 0)|base.B2i32(p == 4) != 0 {
		goto as
	}
	fe = bH
at:
	i5 = m.G1
	if i5 != 0 {
		goto au
	}
	c5 = bE
	c6 = 25337284
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c5))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(c6))))
	if aZ != 0 {
		goto aw
	}
	ff = 0
ax:
	if ff == 0 {
		goto ay
	}
	fi = 1
	if uint32((aY-65)&255) < 26 {
		goto az
	}
	c7 = aY
aA:
	if uint32((aZ-65)&255) < 26 {
		goto aB
	}
	c8 = aZ
aC:
	if c7 == c8&255 {
		c5 = c5 + fi
		c6 = c6 + fi
		goto av
	}
	if base.I32_extend8_s(c8) < base.I32_extend8_s(c7) {
		goto aD
	}
	fj = -1
aE:
	bJ = fj
aF:
	if bJ != 0 {
		goto aG
	}
	fk = 25165834
aH:
	if bJ != 0 {
		goto aI
	}
	fl = 25337284
aJ:
	if bJ != 0 {
		goto aK
	}
	fm = 3
aL:
	fn = fk
	fo = fl
	fp = fm
aM:
	c9 = fn
	da = fo
	bK = fp
aN:
	i6 = m.G1
	if i6 == 0 {
		goto aO
	}
	fr = bG
aP:
	bL = bK
	a0 = c9
	a1 = da
	bM = fr
aQ:
	i7 = m.G1
	if base.B2i32(i7 == 0)|base.B2i32(p == 5) != 0 {
		goto aR
	}
	bN = bL
aS:
	ja = m.G1
	if ja == 0 {
		goto aT
	}
	ft = bN
aU:
	fu = ft
	db = a0
	dc = a1
	dd = bM
aV:
	jb = m.G1
	if jb == 0 {
		goto aW
	}
	fw = fu
aX:
	fx = fw
	bO = db
	bP = dc
	a2 = dd
aY:
	jc = m.G1
	if jc == 0 {
		goto aZ
	}
	a3 = fx
a0:
	je = m.G1
	if je == 0 {
		goto a1
	}
	de = a3
	df = bO
a2:
	jf = m.G1
	if jf == 0 {
		goto a3
	}
	di = de
	bR = df
	bS = bP
	bT = a2
a4:
	jm = m.G1
	if jm == 0 {
		goto a5
	}
	bU = di
a6:
	jp = m.G1
	if base.B2i32(jp == 0)|base.B2i32(p == 6) != 0 {
		goto a7
	}
	fK = bU
a8:
	jV = m.G1
	if jV != 0 {
		goto a9
	}
	dl = bR
	dm = 25337284
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(dl))))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(dm))))
	if a5 != 0 {
		goto bb
	}
	fL = 0
bc:
	if fL == 0 {
		goto bd
	}
	fO = 1
	if uint32((a4-65)&255) < 26 {
		goto be
	}
	dn = a4
bf:
	if uint32((a5-65)&255) < 26 {
		goto bg
	}
	do = a5
bh:
	if dn == do&255 {
		dl = dl + fO
		dm = dm + fO
		goto ba
	}
	if base.I32_extend8_s(do) < base.I32_extend8_s(dn) {
		goto bi
	}
	fP = -1
bj:
	bW = fP
bk:
	if bW != 0 {
		goto bl
	}
	fQ = 25165834
bm:
	if bW != 0 {
		goto bn
	}
	fR = 25337284
bo:
	if bW != 0 {
		goto bp
	}
	fS = 3
bq:
	fT = fQ
	fU = fR
	fV = fS
br:
	dp = fT
	dq = fU
	bX = fV
bs:
	jW = m.G1
	if jW == 0 {
		goto bt
	}
	fX = bT
bu:
	bY = dp
	av = bX
	aw = dq
	a6 = fX
bv:
	jX = m.G1
	if base.B2i32(jX == 0)|base.B2i32(p == 7) != 0 {
		goto bw
	}
	bZ = bY
bx:
	j0 = m.G1
	if j0 == 0 {
		goto by
	}
	fZ = bZ
	f0 = av
	f1 = aw
	f2 = a6
bz:
	j1 = m.G1
	if j1 == 0 {
		goto bA
	}
	a9 = fZ
	ba = f0
	b0 = f1
	bb = f2
bB:
	j4 = m.G1
	if j4 == 0 {
		goto bC
	}
	bc = b0
	bd = l
	be = j
bD:
	j5 = m.G1
	if base.B2i32(j5 == 0)|base.B2i32(p == 8) != 0 {
		goto bE
	}
	ab = bb
bF:
	j8 = m.G1
	if j8 == 0 {
		goto bG
	}
	gb = a9
	gc = bd
bH:
	ac = gb
	dv = bc
	K = ab
	S = gc
	b1 = be
bI:
	kc = m.G1
	if kc != 0 {
		goto bJ
	}
	b2 = ac & 3
bK:
	kd = m.G1
	if kd == 0 {
		goto bL
	}
	ge = b2
	gf = dv
bM:
	ax = ac
	ad = ge
	gg = gf
	gh = b1
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ke = m.G1
	if ke == 0 {
		goto bO
	}
	b3 = gg
	dw = gh
bP:
	kf = m.G1
	if base.B2i32(kf == 0)|base.B2i32(p == 9) != 0 {
		goto bQ
	}
	gv = b3
bR:
	kT = m.G1
	if kT == 0 {
		goto bS
	}
	cb = gv
	af = dw
bT:
	kZ = m.G1
	if base.B2i32(kZ == 0)|base.B2i32(p == 10) != 0 {
		goto bU
	}
	cc = cb
bV:
	k2 = m.G1
	if k2 == 0 {
		goto bW
	}
	cf = ax
	cg = ad
	ch = cc
	ci = af
k:
	k4 = m.G1
	if k4 == 0 {
		goto bX
	}
	gJ = f
bY:
	ag = gJ
	ah = cf
	ai = cg
	aj = ch
	ak = K
	al = S
	am = ci
c:
	k5 = m.G1
	if k5 == 0 {
		goto bZ
	}
	cj = ag
	dH = ah
	ck = ai
	cl = aj
	bg = ak
	bh = al
	cm = am
l:
	k6 = m.G1
	if k6 == 0 {
		goto b0
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO - 132
	gP = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(gP)))
	gQ = *(*int32)(unsafe.Add(a, uint32(c)))
	gR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gU = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gV = *(*int32)(unsafe.Add(a, uint32(c)+24))
	gW = *(*int32)(unsafe.Add(a, uint32(c)+28))
	gX = *(*int32)(unsafe.Add(a, uint32(c)+32))
	gY = *(*int32)(unsafe.Add(a, uint32(c)+36))
	gZ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	g1 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	g2 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	g3 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	g4 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	g5 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	g6 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	g7 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	g9 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	ha = *(*int32)(unsafe.Add(a, uint32(c)+84))
	hb = *(*int32)(unsafe.Add(a, uint32(c)+88))
	hc = *(*int32)(unsafe.Add(a, uint32(c)+92))
	hd = *(*int32)(unsafe.Add(a, uint32(c)+96))
	he = *(*int32)(unsafe.Add(a, uint32(c)+100))
	hf = *(*int32)(unsafe.Add(a, uint32(c)+104))
	hg = *(*int32)(unsafe.Add(a, uint32(c)+108))
	hh = *(*int32)(unsafe.Add(a, uint32(c)+112))
	hi = *(*int32)(unsafe.Add(a, uint32(c)+116))
	hj = *(*int32)(unsafe.Add(a, uint32(c)+120))
	hk = *(*int32)(unsafe.Add(a, uint32(c)+124))
	hl = *(*int32)(unsafe.Add(a, uint32(c)+128))
	hm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = gQ
	aB = hm
	cn = gR
	aC = gS
	co = gT
	P = gU
	dJ = gV
	dK = gW
	dL = gX
	dM = gY
	dN = gZ
	dO = g0
	dP = g1
	dQ = g2
	dR = g3
	dS = g4
	dT = g5
	dU = g6
	dV = g7
	dW = g8
	dX = g9
	dY = ha
	dZ = hb
	d0 = hc
	d1 = hd
	d2 = he
	d3 = hf
	d4 = hg
	d5 = hh
	d6 = hi
	d7 = hj
	d8 = hk
	d9 = hl
	goto x
a:
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = C
	k9 = m.G2
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(k9))) = lb + 4
	lc = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = R
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = T
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = an
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = ao
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = ap
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = aq
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = aD
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = aE
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = aF
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = bi
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = bj
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = bk
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = bl
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = cp
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = cq
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = cr
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = cs
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = ct
	ld = m.G2
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(ld))) = lf + 132
	m.StepsLeft = b
	return 0
y:
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq - 4
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	p = ht
	goto z
A:
	hv = m.G0
	Q = hv - 1072
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(k+4))) = 1
	ea = 262144
	eb = Q + 15
	if aC != 0 {
		goto b1
	}
	ec = eb
b2:
	ed = Q + 15
	if aB != 0 {
		goto b3
	}
	ee = ed
b4:
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = Q + 15
	ef = Q + 8
	if aB != 0 {
		goto b5
	}
	eg = ef
b6:
	if P&131072 != 0 {
		goto b7
	}
	eh = 4
b8:
	if aC != 0 {
		goto b9
	}
	ei = Q + 8
ca:
	ej = ef
	ek = ed
	g = Q
	el = eb
	i = ei
	n = ec
	s = k + 72
	D = eg
	R = k + 36
	L = ee
	T = P & ea
	an = k + 60
	ao = k + 48
	ap = k + 16
	aq = k + 20
	aD = k + 32
	aE = k + 40
	aF = k + 88
	bi = k + 80
	bj = k + 92
	bk = k + 68
	bl = k + 52
	cp = eh
	cq = P | ea
	cr = P | 131072
	cs = P&-393217 | 131072
	ct = k + 76
	goto B
b1:
	ec = co
	goto b2
b3:
	ee = cn
	goto b4
b5:
	eg = aB
	goto b6
b7:
	eh = 3
	goto b8
b9:
	ei = aC
	goto ca
C:
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = 0
	dI = 0
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = dI
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = dI
	*(*int64)(unsafe.Add(a, uint32(s))) = dI
	hx = *(*int32)(unsafe.Add(a, uint32(an)))
	U = hx
	goto D
E:
	if U == 0 {
		goto cb
	}
	ey = 1
	cC = *(*int32)(unsafe.Add(a, uint32(ao)))
	cD = cC + U*24
	V = *(*int32)(unsafe.Add(a, uint32(cD-16)))
	hH = base.B2i32(V == 0)
	if V == 0 {
		cM = cD
		cN = U
		cO = ey
		cP = hH
		cQ = q
		goto h
	}
	bp = *(*int32)(unsafe.Add(a, uint32(cD-12)))
	hI = base.B2i32(bp == V)
	if bp == V {
		cM = bp
		cN = U
		cO = ey
		cP = hI
		cQ = q
		goto h
	}
	aO = bp - V
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	as = n - ar
	if aO <= as {
		goto cc
	}
	if n != ar {
		goto cd
	}
	ez = U
	cE = cC
ce:
	*(*int32)(unsafe.Add(a, uint32(i))) = n
	cF = cE + ez*24 - 16
	hL = *(*int32)(unsafe.Add(a, uint32(cF)))
	eA = as + hL
	*(*int32)(unsafe.Add(a, uint32(cF))) = eA
	cG = eA
	cH = cF
	cI = aO
	cJ = cE
	cK = as
	cL = ar
m:
	eB = 2
	*(*int32)(unsafe.Add(a, uint32(s))) = eB
	O = cG
	h = eB
	I = cH
	J = cI
	u = cJ
	l = cK
	j = cL
	goto b
h:
	hP = *(*int32)(unsafe.Add(a, uint32(aD)))
	br = base.B2i32(hP == 0)
	aP = cM
	cR = cN
	t = cO
	F = cC
	G = cP
	H = cQ
	goto F
cc:
	if aO != 0 {
		goto cf
	}
cg:
	hM = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aO + hM
	hN = *(*int32)(unsafe.Add(a, uint32(ao)))
	hO = *(*int32)(unsafe.Add(a, uint32(an)))
	bq = hN + hO*24
	eC = *(*int32)(unsafe.Add(a, uint32(bq-20)))
	*(*int32)(unsafe.Add(a, uint32(bq-12))) = eC
	eD = bq - 16
	*(*int32)(unsafe.Add(a, uint32(eD))) = eC
	cM = eD
	cN = bq
	cO = 0
	cP = as
	cQ = ar
	goto h
cb:
	hz = *(*int32)(unsafe.Add(a, uint32(aD)))
	if hz == 0 {
		goto n
	}
	em = *(*int32)(unsafe.Add(a, uint32(aE)))
	aL = *(*int32)(unsafe.Add(a, uint32(R)))
	if em == aL {
		goto n
	}
	bm = em - aL
	bn = *(*int32)(unsafe.Add(a, uint32(i)))
	aM = n - bn
	cu = base.B2i32(bm <= aM)
	if cu == 0 {
		goto ch
	}
	eo = 0
	ep = base.B2i32(bm == eo)
	if ep == eo {
		goto ci
	}
cj:
	hB = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = hB + bm
	cv = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = cv
	*(*int32)(unsafe.Add(a, uint32(R))) = cv
	hC = base.B2i32(T == 0)
	if T != 0 {
		eq = 5
		*(*int32)(unsafe.Add(a, uint32(s))) = eq
		O = hC
		h = eq
		I = cv
		J = ep
		u = cu
		l = E
		j = q
		goto b
	}
n:
	cw = *(*int32)(unsafe.Add(a, uint32(i)))
	cx = n - cw
	bo = *(*int32)(unsafe.Add(a, uint32(D)))
	cy = L - bo
	cz = base.B2i32(cx < cy)
	if cx < cy {
		goto ck
	}
	N = cy
cl:
	if T == 0 {
		goto o
	}
	hD = base.B2i32(N == 0)
	if N == 0 {
		goto o
	}
	er = 1
	*(*int32)(unsafe.Add(a, uint32(D))) = bo + er
	es = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	cA = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = cA + er
	*(*uint8)(unsafe.Add(a, uint32(cA))) = uint8(es)
	et = 5
	*(*int32)(unsafe.Add(a, uint32(s))) = et
	O = cA
	h = et
	I = es
	J = hD
	u = cz
	l = E
	j = q
	goto b
ch:
	if bn == n {
		goto p
	}
	if aM == 0 {
		goto p
	}
	base.MemoryCopy(m, bn, aL, aM)
p:
	*(*int32)(unsafe.Add(a, uint32(i))) = n
	hA = *(*int32)(unsafe.Add(a, uint32(R)))
	en = aM + hA
	*(*int32)(unsafe.Add(a, uint32(R))) = en
	cG = en
	cH = aL
	cI = aM
	cJ = cu
	cK = E
	cL = q
	goto m
ci:
	base.MemoryCopy(m, bn, aL, bm)
	goto cj
ck:
	N = cx
	goto cl
o:
	hE = base.B2i32(N == 0)
	if N == 0 {
		goto cm
	}
	eu = 0
	ev = base.B2i32(N == eu)
	if ev == eu {
		goto cn
	}
co:
	hF = *(*int32)(unsafe.Add(a, uint32(i)))
	cB = ev
	ew = hF
cp:
	*(*int32)(unsafe.Add(a, uint32(i))) = ew + N
	hG = *(*int32)(unsafe.Add(a, uint32(D)))
	aN = N + hG
	*(*int32)(unsafe.Add(a, uint32(D))) = aN
	ex = base.B2i32(aN != L)
	if aN != L {
		cG = ex
		cH = aN
		cI = cB
		cJ = cz
		cK = E
		cL = q
		goto m
	}
	aW = ex
	r = cp
	W = aN
	X = cB
	Y = cz
	Z = E
	aa = q
	goto e
cm:
	cB = hE
	ew = cw
	goto cp
cn:
	base.MemoryCopy(m, cw, bo, N)
	goto co
cd:
	if as != 0 {
		goto cq
	}
cr:
	hJ = *(*int32)(unsafe.Add(a, uint32(ao)))
	hK = *(*int32)(unsafe.Add(a, uint32(an)))
	ez = hK
	cE = hJ
	goto ce
cq:
	base.MemoryCopy(m, ar, V, as)
	goto cr
cf:
	base.MemoryCopy(m, ar, V, aO)
	goto cg
G:
	if br != 0 {
		cS = br
		at = aP
		bu = cR
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(aE)))
	eE = *(*int32)(unsafe.Add(a, uint32(R)))
	hR = base.B2i32(bs == eE)
	if bs == eE {
		cS = hR
		at = aP
		bu = bs
		goto i
	}
	bt = g + 48
	aQ = bs
	goto H
I:
	m.StepsLeft = b - 1
	hT = Fn10508(m, f, R, aQ, i, n, cs, bt)
	a = m.M
	b = m.StepsLeft
	hU = m.G1
	if hU == 1 {
		v = bt
		w = aP
		x = aQ
		y = t
		z = F
		A = G
		B = H
		C = 0
		goto a
	}
	aR = hT
	goto J
K:
	eG = base.B2i32(aR != 3)
	if aR != 3 {
		aW = eG
		r = aR
		W = aQ
		X = t
		Y = F
		Z = G
		aa = H
		goto e
	}
	eH = eG
	goto L
M:
	bv = cS
	goto N
O:
	if bv != 0 {
		cT = bv
		by = at
		bz = bu
		goto T
	}
	bw = *(*int32)(unsafe.Add(a, uint32(D)))
	hY = base.B2i32(L == bw)
	if L == bw {
		cU = hY
		bA = at
		aT = bw
		goto j
	}
	bx = g + 48
	au = bw
	goto P
Q:
	m.StepsLeft = b - 1
	h0 = Fn10508(m, f, D, au, i, n, cr, bx)
	a = m.M
	b = m.StepsLeft
	eI = 1
	h1 = m.G1
	if h1 == eI {
		v = bx
		w = at
		x = au
		y = t
		z = F
		A = G
		B = H
		C = eI
		goto a
	}
	aS = h0
	goto R
S:
	eJ = base.B2i32(aS != 3)
	if aS != 3 {
		aW = eJ
		r = aS
		W = au
		X = t
		Y = F
		Z = G
		aa = H
		goto e
	}
	eK = 5
	*(*int32)(unsafe.Add(a, uint32(s))) = eK
	O = eJ
	h = eK
	I = au
	J = t
	u = F
	l = G
	j = H
	goto b
U:
	if T != 0 {
		cU = cT
		bA = by
		aT = bz
		goto j
	}
	eL = *(*int32)(unsafe.Add(a, uint32(an)))
	eM = base.B2i32(eL != 1)
	if eL != 1 {
		eO = eM
		eP = by
		cW = bz
		goto aa
	}
	eN = eM
	goto V
W:
	aU = cU
	goto X
Y:
	m.StepsLeft = b - 1
	h6 = Fn10508(m, f, D, L, i, n, P, aU)
	a = m.M
	b = m.StepsLeft
	h7 = m.G1
	if h7 == 1 {
		v = aU
		w = bA
		x = aT
		y = t
		z = F
		A = G
		B = H
		C = 2
		goto a
	}
	cV = h6
	goto Z
ac:
	bB = eQ
	goto ad
ae:
	m.StepsLeft = b - 1
	ib = Fn10508(m, f, D, L, i, n, cq, bB)
	a = m.M
	b = m.StepsLeft
	ic = m.G1
	if ic == 1 {
		v = bB
		w = cX
		x = cW
		y = t
		z = F
		A = G
		B = H
		C = 3
		goto a
	}
	aV = ib
	goto af
ag:
	eR = base.B2i32(aV == 5)
	if aV == 5 {
		eQ = eR
		cX = aV
		goto ab
	}
	eS = eR
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(s))) = r
	ig = base.B2i32(6 < uint32(r))
	if 6 < uint32(r) {
		O = ig
		h = r
		I = W
		J = X
		u = Y
		l = Z
		j = aa
		goto b
	}
	ih = base.B2i32(int32(1)<<(uint(r)%32)&67 == 0)
	if int32(1)<<(uint(r)%32)&67 == 0 {
		O = ih
		h = r
		I = W
		J = X
		u = Y
		l = Z
		j = aa
		goto b
	}
	ii = *(*int32)(unsafe.Add(a, uint32(ao)))
	ij = *(*int32)(unsafe.Add(a, uint32(g)+48))
	aX = *(*int32)(unsafe.Add(a, uint32(ii+ij*24)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = aX
	eT = *(*int32)(unsafe.Add(a, uint32(aX)))
	lg = *(*int64)(unsafe.Add(a, uint32(eT)))
	*(*int64)(unsafe.Add(a, uint32(bi))) = lg
	eU = 36
	eV = aX + eU
	eW = *(*int32)(unsafe.Add(a, uint32(eT+eU)))
	ik = base.B2i32(eW < 9)
	if eW < 9 {
		goto cs
	}
	il = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = il
ct:
	*(*int32)(unsafe.Add(a, uint32(aF))) = eX
	eY = aX + 28
	lh = *(*int64)(unsafe.Add(a, uint32(eY)))
	*(*int64)(unsafe.Add(a, uint32(bj))) = lh
	eZ = eY
	e0 = aX
	e1 = ik
	goto aj
cs:
	eX = eV
	goto ct
ak:
	switch h {
	case 0, 6:
	case 1:
		fx = O
		bO = I
		bP = J
		a2 = u
		goto aY
	default:
		ag = f
		ah = O
		ai = I
		aj = J
		ak = u
		al = l
		am = j
		goto c
	}
	in = *(*int32)(unsafe.Add(a, uint32(f)))
	bC = base.B2i32(in&15 != 2)
	goto al
am:
	if bC != 0 {
		fu = bC
		db = I
		dc = J
		dd = u
		goto aV
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(ap)))
	cY = base.B2i32(e2 == 0)
	cZ = e2
	goto an
ao:
	if cY == 0 {
		goto cu
	}
	e3 = 25404565
	c0 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if c0 == 0 {
		bD = e3
		goto q
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	is = *(*int32)(unsafe.Add(a, uint32(c1+44)))
	if is == 2 {
		goto cv
	}
	iu = *(*int32)(unsafe.Add(a, uint32(c1+4)))
	bD = iu
q:
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	c2 = c0
	bE = bD
	bF = e3
	bG = iv
	goto ap
cu:
	iq = *(*int32)(unsafe.Add(a, uint32(f+28)))
	ir = *(*int32)(unsafe.Add(a, uint32(aq)))
	bL = ir
	a0 = cZ
	a1 = iq
	bM = u
	goto aQ
cv:
	it = *(*int32)(unsafe.Add(a, uint32(c1)))
	bD = it
	goto q
aq:
	if bG != 0 {
		ix = *(*int32)(unsafe.Add(a, uint32(c2)))
		iy = *(*int32)(unsafe.Add(a, uint32(ix+4)))
		bH = iy
		goto ar
	}
	c9 = 25331427
	da = bF
	bK = 1
	goto aN
as:
	e4 = 0
	iA = m.G1
	if iA == 2 {
		goto cw
	}
	bI = bH
	e6 = e4
cx:
	iH = m.G1
	if iH != 0 {
		goto cy
	}
	c3 = 0
cz:
	iI = m.G1
	iJ = m.G1
	if iJ == 2 {
		goto cA
	}
	e7 = e4
cB:
	if base.B2i32(iI == 0)|base.B2i32(e7 == 0) != 0 {
		goto cC
	}
	c4 = bI
cD:
	iS = m.G1
	if iS == 0 {
		goto cE
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	i4 = m.G1
	if i4 == 1 {
		v = bH
		w = h
		x = bE
		y = bF
		z = bG
		A = l
		B = j
		C = 4
		goto a
	}
	fe = fd
	goto at
cF:
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = 0
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ + 4
	i0 = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = bI
	*(*int32)(unsafe.Add(a, uint32(fc)+4)) = c3
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 + 8
	fd = 0
	goto r
cw:
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD - 8
	iE = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(iE)))
	iF = *(*int32)(unsafe.Add(a, uint32(e5)))
	iG = *(*int32)(unsafe.Add(a, uint32(e5)+4))
	bI = iF
	e6 = iG
	goto cx
cy:
	c3 = e6
	goto cz
cA:
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM - 4
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	e7 = iP
	goto cB
cC:
	m.StepsLeft = b - 1
	iQ = Fn4608(m, bI)
	a = m.M
	b = m.StepsLeft
	iR = m.G1
	if iR == 1 {
		goto cF
	}
	c4 = iQ
	goto cD
cE:
	e8 = 0
	if e8 < c4 {
		goto cG
	}
	e9 = e8
cH:
	fa = e9 & 16777215
	iT = *(*int32)(unsafe.Add(a, _consts[71]))
	if fa < iT {
		goto cI
	}
	fb = c3
cJ:
	fd = fb
	goto r
cG:
	e9 = c4
	goto cH
cI:
	iU = *(*int32)(unsafe.Add(a, uint32(fa<<4)+uint32(_consts[72])))
	fb = iU
	goto cJ
au:
	fn = bE
	fo = bF
	fp = fe
	goto aM
aw:
	ff = aY
	goto ax
ay:
	if aZ&255 != 0 {
		goto cK
	}
	fg = 0
cL:
	if aY != 0 {
		goto cM
	}
	fh = fg
cN:
	bJ = fh
	goto aF
cK:
	fg = -1
	goto cL
cM:
	fh = 1
	goto cN
az:
	c7 = aY | 32
	goto aA
aB:
	c8 = aZ | 32
	goto aC
aD:
	fj = 1
	goto aE
aG:
	fk = 25331427
	goto aH
aI:
	fl = 25317792
	goto aJ
aK:
	fm = 1
	goto aL
aO:
	*(*int32)(unsafe.Add(a, uint32(bl))) = 0
	*(*int32)(unsafe.Add(a, uint32(f+28))) = da
	fq = f + 24
	*(*int32)(unsafe.Add(a, uint32(fq))) = bK
	*(*int32)(unsafe.Add(a, uint32(aq))) = bK
	*(*int32)(unsafe.Add(a, uint32(ap))) = c9
	fr = fq
	goto aP
aR:
	m.StepsLeft = b - 1
	i8 = Fn10509(m, f, a0, bL, a1)
	a = m.M
	b = m.StepsLeft
	i9 = m.G1
	if i9 == 1 {
		v = bL
		w = h
		x = a0
		y = a1
		z = bM
		A = l
		B = j
		C = 5
		goto a
	}
	bN = i8
	goto aS
aT:
	fs = base.B2i32(bN != -1)
	if bN != -1 {
		aG = fs
		aH = h
		aI = a0
		aJ = a1
		aK = bM
		E = l
		q = j
		goto d
	}
	ft = fs
	goto aU
aW:
	fv = base.B2i32(h != 1)
	if h != 1 {
		ag = f
		ah = fv
		ai = db
		aj = dc
		ak = dd
		al = l
		am = j
		goto c
	}
	fw = fv
	goto aX
aZ:
	jd = *(*int32)(unsafe.Add(a, uint32(f)))
	a3 = jd&240 - 32
	goto a0
a1:
	switch a3 {
	case 0:
	default:
		ag = f
		ah = a3
		ai = bO
		aj = bP
		ak = a2
		al = l
		am = j
		goto c
	case 16:
		fZ = a3
		f0 = bO
		f1 = bP
		f2 = a2
		goto bz
	}
	fy = *(*int32)(unsafe.Add(a, uint32(ap)))
	de = fy
	df = base.B2i32(fy == 0)
	goto a2
a3:
	if df == 0 {
		goto cO
	}
	fz = 25404565
	dg = *(*int32)(unsafe.Add(a, uint32(bk)))
	if dg == 0 {
		bQ = fz
		goto s
	}
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	ji = *(*int32)(unsafe.Add(a, uint32(dh+44)))
	if ji == 2 {
		goto cP
	}
	jk = *(*int32)(unsafe.Add(a, uint32(dh+4)))
	bQ = jk
s:
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	di = dg
	bR = bQ
	bS = fz
	bT = jl
	goto a4
cO:
	jg = *(*int32)(unsafe.Add(a, uint32(f+28)))
	jh = *(*int32)(unsafe.Add(a, uint32(aq)))
	bY = de
	av = jh
	aw = jg
	a6 = a2
	goto bv
cP:
	jj = *(*int32)(unsafe.Add(a, uint32(dh)))
	bQ = jj
	goto s
a5:
	if bT != 0 {
		jn = *(*int32)(unsafe.Add(a, uint32(di)))
		jo = *(*int32)(unsafe.Add(a, uint32(jn+4)))
		bU = jo
		goto a6
	}
	dp = 25331427
	dq = bS
	bX = 1
	goto bs
a7:
	fA = 0
	jq = m.G1
	if jq == 2 {
		goto cQ
	}
	bV = bU
	fC = fA
cR:
	jx = m.G1
	if jx != 0 {
		goto cS
	}
	dj = 0
cT:
	jy = m.G1
	jz = m.G1
	if jz == 2 {
		goto cU
	}
	fD = fA
cV:
	if base.B2i32(jy == 0)|base.B2i32(fD == 0) != 0 {
		goto cW
	}
	dk = bV
cX:
	jI = m.G1
	if jI == 0 {
		goto cY
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	jU = m.G1
	if jU == 1 {
		v = bU
		w = h
		x = bR
		y = bS
		z = bT
		A = l
		B = j
		C = 6
		goto a
	}
	fK = fJ
	goto a8
cZ:
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = 0
	jN = m.G2
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = jP + 4
	jQ = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = bV
	*(*int32)(unsafe.Add(a, uint32(fI)+4)) = dj
	jR = m.G2
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = jT + 8
	fJ = 0
	goto t
cQ:
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt - 8
	ju = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(ju)))
	jv = *(*int32)(unsafe.Add(a, uint32(fB)))
	jw = *(*int32)(unsafe.Add(a, uint32(fB)+4))
	bV = jv
	fC = jw
	goto cR
cS:
	dj = fC
	goto cT
cU:
	jA = m.G2
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jC - 4
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	fD = jF
	goto cV
cW:
	m.StepsLeft = b - 1
	jG = Fn4608(m, bV)
	a = m.M
	b = m.StepsLeft
	jH = m.G1
	if jH == 1 {
		goto cZ
	}
	dk = jG
	goto cX
cY:
	fE = 0
	if fE < dk {
		goto c0
	}
	fF = fE
c1:
	fG = fF & 16777215
	jJ = *(*int32)(unsafe.Add(a, _consts[71]))
	if fG < jJ {
		goto c2
	}
	fH = dj
c3:
	fJ = fH
	goto t
c0:
	fF = dk
	goto c1
c2:
	jK = *(*int32)(unsafe.Add(a, uint32(fG<<4)+uint32(_consts[72])))
	fH = jK
	goto c3
a9:
	fT = fK
	fU = bS
	fV = bR
	goto br
bb:
	fL = a4
	goto bc
bd:
	if a5&255 != 0 {
		goto c4
	}
	fM = 0
c5:
	if a4 != 0 {
		goto c6
	}
	fN = fM
c7:
	bW = fN
	goto bk
c4:
	fM = -1
	goto c5
c6:
	fN = 1
	goto c7
be:
	dn = a4 | 32
	goto bf
bg:
	do = a5 | 32
	goto bh
bi:
	fP = 1
	goto bj
bl:
	fQ = 25331427
	goto bm
bn:
	fR = 25317792
	goto bo
bp:
	fS = 1
	goto bq
bt:
	*(*int32)(unsafe.Add(a, uint32(bl))) = 0
	*(*int32)(unsafe.Add(a, uint32(f+28))) = dq
	fW = f + 24
	*(*int32)(unsafe.Add(a, uint32(fW))) = bX
	*(*int32)(unsafe.Add(a, uint32(aq))) = bX
	*(*int32)(unsafe.Add(a, uint32(ap))) = dp
	fX = fW
	goto bu
bw:
	m.StepsLeft = b - 1
	jY = Fn10509(m, f, bY, av, aw)
	a = m.M
	b = m.StepsLeft
	jZ = m.G1
	if jZ == 1 {
		v = bY
		w = h
		x = av
		y = aw
		z = a6
		A = l
		B = j
		C = 7
		goto a
	}
	bZ = jY
	goto bx
by:
	fY = base.B2i32(bZ != -1)
	if bZ != -1 {
		aG = fY
		aH = h
		aI = av
		aJ = aw
		aK = a6
		E = l
		q = j
		goto d
	}
	ag = f
	ah = fY
	ai = av
	aj = aw
	ak = a6
	al = l
	am = j
	goto c
bA:
	j2 = *(*int32)(unsafe.Add(a, uint32(bj)))
	j3 = *(*int32)(unsafe.Add(a, uint32(aF)))
	f3 = *(*int32)(unsafe.Add(a, uint32(bi)))
	dr = f3
	ds = 25325883
c8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(dr))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(ds))))
	if a8 != 0 {
		goto c9
	}
	f4 = 0
da:
	if f4 == 0 {
		goto db
	}
	f7 = 1
	if uint32((a7-65)&255) < 26 {
		goto dc
	}
	dt = a7
dd:
	if uint32((a8-65)&255) < 26 {
		goto de
	}
	du = a8
df:
	if dt == du&255 {
		dr = dr + f7
		ds = ds + f7
		goto c8
	}
	if base.I32_extend8_s(du) < base.I32_extend8_s(dt) {
		goto dg
	}
	f8 = -1
dh:
	f9 = f8
di:
	a9 = j2
	ba = f3
	b0 = f9
	bb = j3
	goto bB
c9:
	f4 = a7
	goto da
db:
	if a8&255 != 0 {
		goto dj
	}
	f5 = 0
dk:
	if a7 != 0 {
		goto dl
	}
	f6 = f5
dm:
	f9 = f6
	goto di
dj:
	f5 = -1
	goto dk
dl:
	f6 = 1
	goto dm
dc:
	dt = a7 | 32
	goto dd
de:
	du = a8 | 32
	goto df
dg:
	f8 = 1
	goto dh
bC:
	if b0 != 0 {
		bc = g + 48
		bd = g + 44
		be = g + 40
		goto bD
	}
	ac = a9
	dv = b0
	K = bb
	S = 1
	b1 = j
	goto bI
bE:
	m.StepsLeft = b - 1
	j6 = Fn10510(m, ba, 25325883, bb, a9, bc, 1024, bd, be)
	a = m.M
	b = m.StepsLeft
	j7 = m.G1
	if j7 == 1 {
		v = a9
		w = h
		x = ba
		y = bc
		z = bb
		A = bd
		B = be
		C = 8
		goto a
	}
	ab = j6
	goto bF
bG:
	j9 = base.B2i32(ab == 0)
	if ab == 0 {
		ag = f
		ah = j9
		ai = ba
		aj = bc
		ak = ab
		al = bd
		am = be
		goto c
	}
	if g+48 == ab {
		goto dn
	}
	ka = *(*int32)(unsafe.Add(a, uint32(aF)))
	ga = base.B2i32(ab == ka)
do:
	kb = *(*int32)(unsafe.Add(a, uint32(g)+44))
	gb = kb
	gc = ga
	goto bH
dn:
	ga = 1
	goto do
bJ:
	b2 = ba
	goto bK
bL:
	if b2 != 0 {
		cf = ac
		cg = b2
		ch = dv
		ci = b1
		goto k
	}
	gd = base.B2i32(uint32(ac) < 4)
	if uint32(ac) < 4 {
		cj = f
		dH = ac
		ck = K
		cl = gd
		bg = K
		bh = S
		cm = b1
		goto l
	}
	ge = K
	gf = gd
	goto bM
bO:
	gi = *(*int32)(unsafe.Add(a, uint32(ad)))
	gj = 16711935
	gk = base.I32_rotr(gi&gj, int32(8))
	*(*int32)(unsafe.Add(a, uint32(g))) = gk | base.I32_rotr(gi, int32(24))&gj
	b3 = g + 16
	dw = gk
	goto bP
bQ:
	dx = 0
	kg = m.G1
	if kg == 2 {
		goto dp
	}
	ae = b3
	b4 = 16
	dy = 25333581
	b5 = g
	gl = dx
	gm = dx
dq:
	kr = m.G1
	if kr == 2 {
		goto dr
	}
	gn = dx
ds:
	ky = m.G1
	if ky == 0 {
		goto dt
	}
	b6 = gl
	o = gm
du:
	kA = m.G1
	if kA == 0 {
		goto dv
	}
	dA = b4
	dB = b6
dw:
	kC = m.G1
	gt = 0
	if base.B2i32(kC == gt)|base.B2i32(gn == gt) != 0 {
		goto dx
	}
	dC = dB
dy:
	kF = m.G1
	if kF == 0 {
		goto dz
	}
dA:
	dD = dC
u:
	kI = m.G1
	if kI == 0 {
		goto dB
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	kS = m.G1
	if kS == 1 {
		v = ax
		w = h
		x = ad
		y = b3
		z = K
		A = S
		B = dw
		C = 9
		goto a
	}
	gv = gu
	goto bR
dp:
	kh = m.G2
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = kj - 24
	kk = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(kk)))
	kl = *(*int32)(unsafe.Add(a, uint32(ay)))
	km = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	kn = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	ko = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	kp = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	kq = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	ae = kl
	b4 = km
	dy = kn
	b5 = ko
	gl = kq
	gm = kp
	goto dq
dC:
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = 0
	kL = m.G2
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	*(*int32)(unsafe.Add(a, uint32(kL))) = kN + 4
	kO = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(az))) = ae
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = dA
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = dy
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = b5
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(az)+20)) = dB
	kP = m.G2
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = kR + 24
	gu = 0
	goto v
dr:
	ks = m.G2
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = ku - 4
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	gn = kx
	goto ds
dt:
	kz = m.G0
	gp = kz - 32
	m.G0 = gp
	b6 = base.B2i32(ae == 0)
	o = gp
	goto du
dv:
	if b6 == 0 {
		goto dD
	}
	gr = b6
dE:
	*(*int32)(unsafe.Add(a, uint32(o))) = b5
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ae
	kB = 520
	*(*uint16)(unsafe.Add(a, uint32(o)+12)) = uint16(kB)
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 4462
	gs = 0
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = gs
	if ae != 0 {
		goto dF
	}
	dz = gs
dG:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = dz
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = dz
	dA = o + 4
	dB = gr
	goto dw
dD:
	gq = -1
	if b4 <= 0 {
		dD = gq
		goto u
	}
	gr = gq
	goto dE
dF:
	dz = b4 - 1
	goto dG
dx:
	m.StepsLeft = b - 1
	kD = Fn9408(m, dA, dy, b5)
	a = m.M
	b = m.StepsLeft
	kE = m.G1
	if kE == 1 {
		goto dC
	}
	dC = kD
	goto dy
dz:
	if ae == 0 {
		dD = dC
		goto u
	}
	kG = *(*int32)(unsafe.Add(a, uint32(o)+4))
	kH = 0
	*(*uint8)(unsafe.Add(a, uint32(kG))) = uint8(kH)
	goto dA
dB:
	m.G0 = o + 32
	gu = dD
	goto v
bS:
	b7 = g + 16
	if b7&3 == 0 {
		aA = b7
		goto f
	}
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	if kU == 0 {
		goto dH
	}
	b8 = g + 17
	if b8&3 == 0 {
		aA = b8
		goto f
	}
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	if kV == 0 {
		bf = b8
		goto g
	}
	b9 = g + 18
	if b9&3 == 0 {
		aA = b9
		goto f
	}
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	if kW == 0 {
		bf = b9
		goto g
	}
	ca = g + 19
	if ca&3 == 0 {
		aA = ca
		goto f
	}
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	if kX == 0 {
		bf = ca
		goto g
	}
	dE = g + 20
	if dE&3 != 0 {
		bf = dE
		goto g
	}
	aA = dE
f:
	gw = aA - 5
	gx = aA - 4
dI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gy = 4
	gz = gw + gy
	dF = gx + gy
	gA = *(*int32)(unsafe.Add(a, uint32(dF)))
	gB = -2139062144
	if (16843008-gA|gA)&gB == gB {
		gw = gz
		gx = dF
		goto dI
	}
	gC = gz
	dG = dF
dJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gD = 1
	gE = gC + gD
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(dG))))
	if kY != 0 {
		gC = gE
		dG = dG + gD
		goto dJ
	}
	bf = gE
g:
	gF = bf - b7
dK:
	cb = g + 16
	af = gF
	goto bT
dH:
	gF = 0
	goto dK
bU:
	m.StepsLeft = b - 1
	k0 = Fn10509(m, f, cb, af, 25317792)
	a = m.M
	b = m.StepsLeft
	k1 = m.G1
	if k1 == 1 {
		v = ax
		w = h
		x = ad
		y = cb
		z = K
		A = S
		B = af
		C = 10
		goto a
	}
	cc = k0
	goto bV
bW:
	k3 = base.B2i32(cc == -1)
	if cc == -1 {
		cf = ax
		cg = ad
		ch = k3
		ci = af
		goto k
	}
	cd = 4
	gG = ad + cd
	ce = ax - cd
	gH = base.B2i32(uint32(ce) < uint32(cd))
	if uint32(ce) < uint32(cd) {
		cj = f
		dH = ce
		ck = gG
		cl = gH
		bg = K
		bh = S
		cm = af
		goto l
	}
	ax = ce
	ad = gG
	gg = gH
	gh = af
	goto bN
bX:
	if S != 0 {
		ag = f
		ah = cf
		ai = cg
		aj = ch
		ak = K
		al = S
		am = ci
		goto c
	}
	gI = *(*int32)(unsafe.Add(a, uint32(g)+40))
	m.StepsLeft = b - 1
	Fn5846(m, K, gI)
	a = m.M
	b = m.StepsLeft
	gJ = gI
	goto bY
bZ:
	m.G0 = g + 1072
	m.StepsLeft = b
	return h
b0:
	if bh != 0 {
		f = cj
		aG = dH
		aH = h
		aI = ck
		aJ = cl
		aK = bg
		E = bh
		q = cm
		goto d
	}
	gK = *(*int32)(unsafe.Add(a, uint32(g)+40))
	m.StepsLeft = b - 1
	Fn5846(m, bg, gK)
	a = m.M
	b = m.StepsLeft
	f = cj
	aG = gK
	aH = h
	aI = ck
	aJ = cl
	aK = bg
	E = bh
	q = cm
	goto d
}
func Fn10547(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, lb, lc, ld, le, lf, C, lg, lh, li, lj, lk, ll, lm, ln, lo int32
	var lp, lq, lr, ls, aa, Z, d, dO, gC, L, N, aG, O, P, Q, R int32
	var S, lt, lu, lv, lw, lx, ly, lz, e, lA, lB, gD, c, lC, gE, bP int32
	var lD, lE, lF, lG, lH, bQ, lI, lJ, lK, lL, ab, aH, bd, gF, lM, lN int32
	var lO, lP, lQ, lR, lS, dP, lT, aI, lU, lV, gG, gH, gI, bR, bS, lW int32
	var dQ, gJ, lX, gK, lY, lZ, l3, gL, l4, gM, bT, bU, l5, l6, dR, l7 int32
	var gN, l8, l9, gO, gP, gQ, gR, ma, mb, mc, md, me, mf, bV, mg, mh int32
	var mi, gS, mj, bW, mk, bX, ml, mm, bY, mn, gT, mo, mp, mq, mr, ms int32
	var mt, mu, ac, mv, mw, mx, my, mz, mA, mB, gU, mC, gV, mD, mE, mF int32
	var gW, mG, mH, gX, gY, mI, mJ, mK, mL, mM, mN, gZ, mO, mP, mQ, mR int32
	var mS, g0, g1, mT, u, mU, g2, be, mV, bZ, mW, mX, mY, mZ, m0, b0 int32
	var m1, m2, m3, m4, ad, aJ, bf, g3, m5, m6, m7, m8, m9, na, nb, dS int32
	var nc, aK, nd, ne, g4, g5, g6, b1, b2, nf, dT, g7, ng, g8, nh, ni int32
	var nj, g9, nk, ha, b3, b4, nl, nm, dU, nn, hb, no, np, hc, hd, he int32
	var hf, nq, nr, ns, nt, nu, nv, b5, nw, nx, ny, hg, nz, b6, nA, hh int32
	var hi, hj, nB, hk, hl, dV, aL, nC, nD, nE, x, nF, hm, hn, dW, nG int32
	var dX, b7, dY, nH, nI, nJ, dZ, nK, d0, ho, hp, hq, hr, w, y, z int32
	var hs, ht, bg, A, ae, G, v, nL, hu, hv, hw, nM, hx, b8, b9, nN int32
	var hy, ca, nO, hz, nP, nQ, nR, nS, nT, nU, nV, af, nW, nX, nY, nZ int32
	var n0, n1, n2, hA, n3, hB, n4, n5, n6, hC, n7, n8, hD, hE, n9, oa int32
	var ob, oc, od, oe, hF, of, og, oh, oi, oj, hG, ok, D, ol, cb, om int32
	var hH, hI, d1, on, d2, oo, hJ, cc, d3, op, oq, or, aM, os, ap, ot int32
	var hK, hL, ou, ov, bh, hM, cd, ce, ow, d4, ox, oy, oz, oA, oB, hN int32
	var oC, oD, cf, hO, oE, oF, oG, oH, oI, oJ, oK, hP, oL, hQ, aq, hR int32
	var oM, oN, oO, hS, oP, oQ, d5, oR, hT, oS, oT, oU, oV, oW, oX, oY int32
	var hU, oZ, o0, o1, hV, o2, cg, o3, hW, o4, o5, o6, o7, o8, hX, o9 int32
	var pa, ar, hY, pb, pc, pd, pe, pf, pg, ph, hZ, pi, pj, d6, pk, pl int32
	var d7, pm, h0, h1, pn, po, h2, h3, pp, pq, pr, ps, pt, pu, pv, h4 int32
	var pw, px, py, h5, pz, d8, pA, ch, ci, pB, cj, pC, pD, pE, pF, pG int32
	var d9, pH, pI, pJ, bi, h6, h7, pK, pL, pM, pN, pO, pP, pQ, bj, pR int32
	var pS, h8, h9, as, ia, bk, pT, pU, pV, ib, pW, pX, ea, pY, ck, pZ int32
	var bl, p0, p1, ic, p2, cl, p3, id, p4, cm, p5, p6, p7, eb, p8, ec int32
	var p9, qa, qb, cn, co, cp, qc, qd, qe, qf, qg, qh, ed, qi, qj, qk int32
	var ie, ql, ee, qm, ig, ef, qn, qo, ih, ag, ah, qp, ii, cq, qq, qr int32
	var qs, aN, qt, at, qu, ij, ik, qv, qw, bm, il, cr, cs, qx, eg, qy int32
	var qz, qA, qB, qC, im, qD, qE, ct, in, qF, qG, qH, qI, qJ, qK, qL int32
	var io, qM, ip, au, iq, qN, qO, qP, ir, qQ, qR, eh, qS, is, qT, qU int32
	var qV, qW, qX, qY, qZ, it, q0, q1, q2, iu, q3, cu, q4, iv, q5, q6 int32
	var q7, q8, q9, iw, ra, rb, av, ix, rc, rd, re, rf, rg, rh, ri, iy int32
	var rj, rk, ei, rl, rm, ej, rn, iz, iA, ro, rp, iB, iC, rq, rr, rs int32
	var rt, ru, rv, rw, iD, rx, ry, rz, iE, rA, ek, rB, bn, cv, rC, cw int32
	var rD, rE, rF, rG, rH, el, rI, rJ, rK, bo, iF, iG, rL, rM, rN, rO int32
	var rP, rQ, rR, bp, rS, rT, iH, iI, aw, iJ, bq, rU, rV, rW, iK, rX int32
	var rY, em, rZ, cx, r0, br, r1, r2, iL, r3, cy, r4, iM, r5, cz, r6 int32
	var r7, r8, en, r9, eo, sa, sb, sc, cA, cB, cC, sd, se, sf, sg, sh int32
	var si, ep, sj, sk, sl, iN, sm, eq, sn, iO, iP, cD, so, iQ, sp, iR int32
	var iS, er, es, et, sq, eu, cE, sr, cF, ss, st, su, sv, sw, ev, sx int32
	var sy, sz, bs, iT, iU, sA, sB, sC, sD, sE, sF, sG, bt, sH, sI, iV int32
	var iW, ax, iX, bu, sJ, sK, sL, iY, sM, sN, ew, sO, cG, sP, bv, sQ int32
	var sR, iZ, sS, cH, sT, i0, sU, cI, sV, sW, sX, ex, sY, ey, sZ, s0 int32
	var s1, cJ, cK, cL, s2, s3, s4, s5, s6, s7, ez, s8, s9, ta, i1, tb int32
	var i2, ay, eA, B, H, I, tc, td, te, E, ai, tf, i3, tg, th, ti int32
	var cM, tj, i4, bw, tk, cN, tl, tm, tn, to, tp, bx, tq, tr, ts, tt int32
	var tu, eB, cO, i5, eC, i6, tv, tw, tx, ty, tz, tA, tB, eD, tC, i7 int32
	var eE, eF, eG, tD, i8, tE, tF, aO, tG, i9, tH, tI, ja, eH, tJ, jb int32
	var tK, tL, jc, jd, je, tM, tN, tO, tP, tQ, tR, by, tS, tT, tU, jf int32
	var tV, cP, tW, tX, bz, tY, jg, tZ, t0, t1, t2, t3, eI, t4, t5, t6 int32
	var eJ, eK, jh, t7, t8, t9, ua, ub, uc, ud, eL, ue, uf, bA, ug, cQ int32
	var cR, uh, ji, ui, uj, jj, uk, cS, ul, eM, um, un, jk, uo, jl, jm int32
	var up, uq, ur, us, ut, uu, eN, uv, uw, ux, jn, uy, cT, uz, uA, uB int32
	var uC, uD, uE, uF, uG, eO, uH, uI, uJ, uK, uL, uM, uN, uO, jo, uP int32
	var uQ, uR, uS, uT, uU, uV, jp, uW, uX, uY, uZ, u0, u1, u2, aj, bB int32
	var aP, u3, cU, u4, u5, u6, cV, u7, jq, jr, js, jt, ju, u8, u9, va int32
	var vb, jv, jw, vc, vd, jx, jy, jz, jA, jB, jC, eP, eQ, eR, eS, eT int32
	var eU, eV, ve, bC, jD, jE, eW, eX, eY, eZ, e0, cW, vf, vg, vh, jF int32
	var cX, e1, e2, aQ, az, e3, e4, e5, e6, T, e7, e8, e9, fa, vi, aR int32
	var aS, U, ak, V, W, X, Y, vj, vk, vl, cY, vm, vn, vo, vp, vq int32
	var cZ, vr, vs, vt, vu, al, aT, bD, jG, vv, vw, vx, vy, vz, vA, vB int32
	var fb, vC, aU, vD, vE, jH, jI, jJ, c0, c1, vF, fc, jK, vG, jL, vH int32
	var vI, vJ, jM, vK, jN, c2, c3, vL, vM, fd, vN, jO, vO, vP, jP, jQ int32
	var jR, jS, vQ, vR, vS, vT, vU, vV, c4, vW, vX, vY, jT, vZ, c5, v0 int32
	var v1, v2, v3, v4, c6, aV, am, an, v5, v6, v7, aA, v8, c7, v9, wa int32
	var wb, wc, wd, c8, we, wf, wg, wh, ao, aW, bE, jU, wi, wj, wk, wl int32
	var wm, wn, wo, fe, wp, aX, wq, wr, jV, jW, jX, c9, da, ws, ff, jY int32
	var wt, jZ, wu, wv, ww, j0, wx, j1, db, dc, wy, wz, fg, wA, j2, wB int32
	var wC, j3, j4, j5, j6, wD, wE, wF, wG, wH, wI, dd, wJ, wK, wL, j7 int32
	var wM, fh, wN, aY, wO, bF, wP, j8, wQ, aZ, wR, wS, wT, wU, wV, a0 int32
	var wW, wX, wY, wZ, w0, w1, J, j9, fi, ka, kb, kc, w2, w3, w4, w5 int32
	var w6, w7, w8, kd, w9, xa, xb, ke, kf, kg, xc, fj, kh, fk, xd, ki int32
	var kj, de, bG, fl, kk, xe, xf, xg, fm, xh, kl, xi, xj, xk, km, kn int32
	var xl, fn, ko, xm, xn, xo, kp, xp, xq, xr, xs, xt, xu, xv, xw, a1 int32
	var xx, xy, xz, xA, xB, xC, df, xD, xE, xF, dg, fo, xG, aB, kq, bH int32
	var kr, dh, di, dj, dk, dl, dm, dn, xH, xI, xJ, a2, a3, xK, xL, xM int32
	var ks, xN, xO, xP, do, xQ, kt, ku, xR, xS, fp, kv, fq, xT, xU, dp int32
	var xV, xW, dq, xX, xY, xZ, dr, x0, kw, kx, x1, x2, fr, ky, kz, x3 int32
	var kA, x4, kB, fs, ft, kC, x5, kD, fu, fv, fw, fx, fy, fz, fA, fB int32
	var fC, fD, x6, x7, ds, x8, x9, ya, kE, fE, fF, fG, fH, fI, fJ, fK int32
	var fL, fM, fN, yb, yc, dt, yd, ye, yf, kF, fO, fP, fQ, fR, fS, fT int32
	var fU, fV, fW, fX, yg, yh, du, yi, yj, yk, fY, dv, aC, a4, aD, a5 int32
	var a6, a7, a8, a9, ba, yl, dw, ym, dx, yn, yo, yp, yq, yr, bI, ys int32
	var yt, yu, yv, yw, fZ, dy, kG, f0, kH, yx, yy, yz, yA, yB, yC, yD int32
	var f1, yE, kI, f2, f3, f4, yF, kJ, yG, yH, bb, yI, kK, yJ, yK, kL int32
	var f5, yL, kM, yM, yN, kN, kO, kP, yO, yP, yQ, yR, yS, yT, bJ, yU int32
	var yV, yW, kQ, yX, dz, yY, yZ, bK, y0, kR, y1, y2, y3, y4, y5, f6 int32
	var y6, y7, y8, f7, f8, kS, y9, za, zb, zc, zd, ze, zf, f9, zg, zh int32
	var bL, zi, dA, dB, zj, kT, zk, zl, kU, zm, dC, zn, ga, zo, zp, kV int32
	var zq, kW, kX, zr, zs, zt, zu, zv, zw, gb, zx, zy, zz, kY, zA, dD int32
	var zB, zC, zD, zE, zF, zG, zH, zI, gc, zJ, zK, zL, zM, zN, zO, zP int32
	var zQ, kZ, zR, zS, zT, zU, zV, zW, zX, k0, zY, zZ, z0, z1, z2, z3 int32
	var z4, k1, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, z5, z6, dE, z7 int32
	var z8, z9, gn, dF, gp, dG, aE, dH, gq, gr, gs, gt, gu, gv, gw, Aa int32
	var k2, Ab, Ac, Ad, Ae, Af, dI, Ag, Ah, Ai, Aj, bc, gx, gy, gz, Ak int32
	var Al, Am, An, Ao, Ap, Aq, bM, Ar, k3, As, At, aF, Au, k4, Av, Aw int32
	var k5, Ax, Ay, k6, Az, AA, dJ, AB, AC, AD, k7, AE, dK, dL, dM, AF int32
	var AG, AH, AI, AJ, AK, dN, AL, AM, AN, k8, AO, gA, AP, AQ, AR, AS int32
	var AT, AU, AV, AW, AX, gB, AY, AZ, A0, A1, A2, A3, A4, A5, k9, A6 int32
	var A7, A8, A9, Ba, Bb, Bc, la, Bd, Be, Bf, Bg, Bh, Bi, Bj, f, g int32
	var h, i, j, k, l, n, o, p, q, r, s, t, Bk, Bl, Bm, Bn int32
	var Bo, Bp, F, Bq, Br, Bs int32
	var bN, bO int64
	K = 0
	lb = m.G1
	if lb == 2 {
		goto Z
	}
	aa = l0
	Z = l1
	d = l2
	dO = K
	gC = K
	L = K
	N = K
	aG = K
	O = K
	P = K
	Q = K
	R = K
	S = K
aa:
	lt = m.G1
	if lt == 2 {
		goto ab
	}
	e = K
ac:
	lA = m.G1
	if lA == 0 {
		goto ad
	}
	c = gC
ae:
	lC = m.G1
	gE = 0
	if base.B2i32(lC == gE)|base.B2i32(e == gE) != 0 {
		goto af
	}
	bW = dO
ag:
	mk = m.G1
	if mk == 0 {
		goto ah
	}
	bX = bW
ai:
	ml = m.G1
	if ml == 0 {
		goto aj
	}
	bY = bX
ak:
	mn = m.G1
	if base.B2i32(mn == 0)|base.B2i32(e == 1) != 0 {
		goto al
	}
	u = aG
am:
	mU = m.G1
	if mU == 0 {
		goto an
	}
	be = bY
ao:
	mV = m.G1
	if base.B2i32(mV == 0)|base.B2i32(e == 2) != 0 {
		goto ap
	}
	b6 = aa
aq:
	nA = m.G1
	if nA == 0 {
		goto ar
	}
	dV = b6
	aL = Z
as:
	nC = m.G1
	if base.B2i32(nC == 0)|base.B2i32(e == 3) != 0 {
		goto at
	}
	x = dV
au:
	nF = m.G1
	if nF == 0 {
		goto av
	}
	b7 = aL
	dY = be
aw:
	nH = m.G1
	if base.B2i32(nH == 0)|base.B2i32(e == 4) != 0 {
		goto ax
	}
	dZ = b7
ay:
	nK = m.G1
	if nK == 0 {
		goto az
	}
	ho = dZ
	hp = P
	hq = Q
	hr = R
	w = S
aA:
	y = x
	z = ho
	hs = dY
	ht = L
	bg = N
	A = O
	ae = hp
	G = hq
	v = hr
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nL = m.G1
	if nL == 0 {
		goto aC
	}
	b8 = hs
	b9 = ht
aD:
	nN = m.G1
	if nN == 0 {
		goto aE
	}
	ca = b8
aF:
	nO = m.G1
	if base.B2i32(nO == 0)|base.B2i32(e == 5) != 0 {
		goto aG
	}
	D = b9
aH:
	ol = m.G1
	if ol != 0 {
		goto aI
	}
	cb = base.B2i32(D == 2)
aJ:
	om = m.G1
	if om == 0 {
		goto aK
	}
	cc = cb
	d3 = bg
aL:
	op = m.G1
	if base.B2i32(op == 0)|base.B2i32(e == 6) != 0 {
		goto aM
	}
	aM = cc
aN:
	os = m.G1
	if os != 0 {
		goto aO
	}
	ap = base.B2i32(aM < 0)
aP:
	ot = m.G1
	if ot == 0 {
		goto aQ
	}
	cd = aM
	ce = ae
aR:
	ow = m.G1
	if base.B2i32(ow == 0)|base.B2i32(e == 7) != 0 {
		goto aS
	}
	cg = cd
aT:
	o3 = m.G1
	if base.B2i32(o3 == 0)|base.B2i32(e == 8) != 0 {
		goto aU
	}
	d8 = cg
aV:
	pA = m.G1
	if pA == 0 {
		goto aW
	}
	ch = d8
	ci = ce
aX:
	pB = m.G1
	if base.B2i32(pB == 0)|base.B2i32(e == 9) != 0 {
		goto aY
	}
	ee = ch
aZ:
	qm = m.G1
	if qm == 0 {
		ag = ee
		ah = ci
		goto a0
	}
	ig = ee
	ef = ci
a1:
	qn = m.G1
	if qn == 0 {
		goto a2
	}
	ih = ig
a3:
	ag = ih
	ah = ef
a0:
	qp = m.G1
	if qp == 0 {
		goto a4
	}
	cq = D
a5:
	qq = m.G1
	if base.B2i32(qq == 0)|base.B2i32(e == 10) != 0 {
		goto a6
	}
	aN = cq
a7:
	qt = m.G1
	if qt != 0 {
		goto a8
	}
	at = base.B2i32(aN < 0)
a9:
	qu = m.G1
	if qu == 0 {
		goto ba
	}
	cr = aN
	cs = G
bb:
	qx = m.G1
	if base.B2i32(qx == 0)|base.B2i32(e == 11) != 0 {
		goto bc
	}
	cu = cr
bd:
	q4 = m.G1
	if base.B2i32(q4 == 0)|base.B2i32(e == 12) != 0 {
		goto be
	}
	ek = cu
bf:
	rB = m.G1
	if rB == 0 {
		goto bg
	}
	bn = ek
	cv = cs
bh:
	rC = m.G1
	if base.B2i32(rC == 0)|base.B2i32(e == 13) != 0 {
		goto bi
	}
	eq = at
bj:
	sn = m.G1
	if sn == 0 {
		ay = ag
		eA = bn
		B = eq
		H = ah
		I = cv
		goto j
	}
	iO = bn
	iP = eq
	cD = cv
bk:
	so = m.G1
	if so == 0 {
		goto bl
	}
	iR = ag
	iS = iO
	er = iP
	es = ah
	et = cD
bm:
	sq = m.G1
	if sq == 0 {
		goto bn
	}
	eu = iR
	cE = iS
bo:
	sr = m.G1
	if base.B2i32(sr == 0)|base.B2i32(e == 14) != 0 {
		goto bp
	}
	i2 = er
bq:
	ay = eu
	eA = cE
	B = i2
	H = es
	I = et
j:
	tc = m.G1
	if tc == 0 {
		goto br
	}
	E = eA
	ai = A
bs:
	tf = m.G1
	if ai != 0 {
		goto bt
	}
	i3 = 1
bu:
	if i3 != 0 {
		goto bv
	}
	aj = y
	bB = z
	aP = ay
bw:
	u3 = m.G1
	if u3 == 0 {
		goto bx
	}
	cU = ai
by:
	u4 = m.G1
	if base.B2i32(u4 == 0)|base.B2i32(e == 19) != 0 {
		goto bz
	}
	cV = cU
bA:
	u7 = m.G1
	if u7 == 0 {
		goto bB
	}
	jy = aP
	jz = E
	jA = B
	jB = cV
	jC = v
bC:
	eP = aj
	eQ = bB
	eR = jy
	eS = jz
	eT = jA
	eU = jB
	eV = jC
bD:
	ve = m.G1
	if ve == 0 {
		goto bE
	}
	bC = eP
	jD = eQ
	jE = eR
	eW = eS
	eX = eT
	eY = eU
	eZ = H
	e0 = I
	cW = eV
bF:
	vf = m.G1
	if vf == 0 {
		goto bG
	}
	aQ = bC
	az = jD
	e3 = jE
	e4 = eW
	e5 = eX
	e6 = u
	T = eY
	e7 = eZ
	e8 = e0
	e9 = cW
	fa = w
k:
	vi = m.G1
	if vi == 0 {
		goto bH
	}
	aR = e3
	aS = e4
	U = e5
	ak = e6
	V = e7
	W = e8
	X = e9
	Y = fa
bI:
	vj = m.G1
	if base.B2i32(vj == 0)|base.B2i32(e == 20) != 0 {
		goto bJ
	}
bK:
	vl = m.G1
	if base.B2i32(vl == 0)|base.B2i32(e == 21) != 0 {
		goto bL
	}
	c5 = aQ
bM:
	v0 = m.G1
	if v0 == 0 {
		goto bN
	}
	c6 = c5
	aV = az
	am = aR
	an = aS
bO:
	v5 = m.G1
	if base.B2i32(v5 == 0)|base.B2i32(e == 22) != 0 {
		goto bP
	}
	aA = c6
bQ:
	v8 = m.G1
	if base.B2i32(v8 == 0)|base.B2i32(e == 23) != 0 {
		goto bR
	}
	fh = ak
bS:
	wN = m.G1
	if wN != 0 {
		goto bT
	}
	aY = base.B2i32(fh == 0)
bU:
	wO = m.G1
	if wO == 0 {
		goto bV
	}
	bF = aV
bW:
	wP = m.G1
	if bF != 0 {
		goto bX
	}
	j8 = 1
bY:
	if j8 != 0 {
		goto bZ
	}
b0:
	xB = m.G1
	if xB == 0 {
		goto b1
	}
	df = aA
b2:
	xD = m.G1
	if base.B2i32(xD == 0)|base.B2i32(e == 25) != 0 {
		goto b3
	}
b4:
	xF = m.G1
	if xF == 0 {
		goto b5
	}
	dg = df
	fo = bF
b6:
	xG = m.G1
	if xG|dg == 0 {
		gn = dg
		dF = fo
		gp = d
		dG = am
		aE = c
		dH = an
		gq = U
		gr = aY
		gs = T
		gt = V
		gu = W
		gv = X
		gw = Y
		goto b7
	}
	aB = dg
	kq = fo
	bH = am
	kr = an
	dh = U
	di = aY
	dj = T
	dk = V
	dl = W
	dm = X
	dn = Y
b8:
	xH = m.G1
	if xH == 0 {
		goto b9
	}
	a2 = kq
	a3 = kr
ca:
	xK = m.G1
	if xK|a3 == 0 {
		goto cb
	}
	xM = m.G1
	if a2 != 0 {
		goto cc
	}
	ks = 1
cd:
	if ks != 0 {
		goto ce
	}
	fq = a2
cf:
	xT = m.G1
	if xT == 0 {
		goto cg
	}
	dp = bH
ch:
	xV = m.G1
	if xV == 0 {
		goto ci
	}
	dq = dp
cj:
	xX = m.G1
	if base.B2i32(xX == 0)|base.B2i32(e == 27) != 0 {
		goto ck
	}
	dr = dq
cl:
	x0 = m.G1
	if x0 == 0 {
		goto cm
	}
	ky = dr
cn:
	kz = ky
co:
	x3 = m.G1
	if x3 == 0 {
		goto cp
	}
	kB = a3
cq:
	fs = fq
	ft = kz
	kC = kB
cr:
	x5 = m.G1
	if x5 == 0 {
		goto cs
	}
	kD = aB
	fu = fs
	fv = ft
	fw = kC
	fx = dh
	fy = di
	fz = dj
	fA = dk
	fB = dl
	fC = dm
	fD = dn
ct:
	x6 = m.G1
	if x6 == 0 {
		goto cu
	}
	ds = kD
cv:
	x8 = m.G1
	if base.B2i32(x8 == 0)|base.B2i32(e == 28) != 0 {
		goto cw
	}
cx:
	ya = m.G1
	if ya == 0 {
		goto cy
	}
	kE = ds
	fE = fu
	fF = fv
	fG = fw
	fH = fx
	fI = fy
	fJ = fz
	fK = fA
	fL = fB
	fM = fC
	fN = fD
cz:
	yb = m.G1
	if yb == 0 {
		goto cA
	}
	dt = kE
cB:
	yd = m.G1
	if base.B2i32(yd == 0)|base.B2i32(e == 29) != 0 {
		goto cC
	}
cD:
	yf = m.G1
	if yf == 0 {
		goto cE
	}
	kF = dt
	fO = fE
	fP = fF
	fQ = fG
	fR = fH
	fS = fI
	fT = fJ
	fU = fK
	fV = fL
	fW = fM
	fX = fN
cF:
	yg = m.G1
	if yg == 0 {
		goto cG
	}
	du = kF
cH:
	yi = m.G1
	if base.B2i32(yi == 0)|base.B2i32(e == 30) != 0 {
		goto cI
	}
cJ:
	yk = m.G1
	if yk == 0 {
		goto cK
	}
	fY = du
	dv = fO
	aC = fP
	a4 = fQ
	aD = fR
	a5 = fS
	a6 = fT
	a7 = fU
	a8 = fV
	a9 = fW
	ba = fX
l:
	yl = m.G1
	if yl == 0 {
		goto cL
	}
	dw = fY
cM:
	ym = m.G1
	if base.B2i32(ym == 0)|base.B2i32(e == 31) != 0 {
		goto cN
	}
	dz = dw
cO:
	yY = m.G1
	if yY == 0 {
		goto cP
	}
	bK = dv
cQ:
	y0 = m.G1
	if base.B2i32(y0 == 0)|base.B2i32(e == 32) != 0 {
		goto cR
	}
	dD = dz
cS:
	zB = m.G1
	if base.B2i32(zB == 0)|base.B2i32(e == 33) != 0 {
		goto cT
	}
cU:
	z4 = m.G1
	if z4 == 0 {
		goto cV
	}
	k1 = dD
	gd = bK
	ge = aC
	gf = a4
	gg = aD
	gh = a5
	gi = a6
	gj = a7
	gk = a8
	gl = a9
	gm = ba
cW:
	z5 = m.G1
	if z5 == 0 {
		goto cX
	}
	dE = k1
cY:
	z7 = m.G1
	if base.B2i32(z7 == 0)|base.B2i32(e == 34) != 0 {
		goto cZ
	}
c0:
	z9 = m.G1
	if z9 == 0 {
		goto c1
	}
	gn = dE
	dF = gd
	gp = d
	dG = ge
	aE = c
	dH = gf
	gq = gg
	gr = gh
	gs = gi
	gt = gj
	gu = gk
	gv = gl
	gw = gm
b7:
	Aa = m.G1
	if base.B2i32(Aa == 0)|base.B2i32(e == 35) != 0 {
		goto c2
	}
	gA = gn
c3:
	AP = m.G1
	if AP == 0 {
		goto c4
	}
c5:
	AQ = m.G1
	if base.B2i32(AQ == 0)|base.B2i32(e == 36) != 0 {
		goto c6
	}
c7:
	Bj = m.G1
	if Bj == 0 {
		goto c8
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	lc = m.G2
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = le - 52
	lf = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(lf)))
	lg = *(*int32)(unsafe.Add(a, uint32(C)))
	lh = *(*int32)(unsafe.Add(a, uint32(C)+8))
	li = *(*int32)(unsafe.Add(a, uint32(C)+12))
	lj = *(*int32)(unsafe.Add(a, uint32(C)+16))
	lk = *(*int32)(unsafe.Add(a, uint32(C)+20))
	ll = *(*int32)(unsafe.Add(a, uint32(C)+24))
	lm = *(*int32)(unsafe.Add(a, uint32(C)+28))
	ln = *(*int32)(unsafe.Add(a, uint32(C)+32))
	lo = *(*int32)(unsafe.Add(a, uint32(C)+36))
	lp = *(*int32)(unsafe.Add(a, uint32(C)+40))
	lq = *(*int32)(unsafe.Add(a, uint32(C)+44))
	lr = *(*int32)(unsafe.Add(a, uint32(C)+48))
	ls = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aa = lg
	Z = ls
	d = lh
	dO = li
	gC = lj
	L = lk
	N = ll
	aG = lm
	O = ln
	P = lo
	Q = lp
	R = lq
	S = lr
	goto aa
a:
	Bk = m.G2
	Bl = *(*int32)(unsafe.Add(a, uint32(Bk)))
	*(*int32)(unsafe.Add(a, uint32(Bl))) = t
	Bm = m.G2
	Bn = m.G2
	Bo = *(*int32)(unsafe.Add(a, uint32(Bn)))
	*(*int32)(unsafe.Add(a, uint32(Bm))) = Bo + 4
	Bp = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(Bp)))
	*(*int32)(unsafe.Add(a, uint32(F))) = f
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(F)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(F)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(F)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(F)+48)) = s
	Bq = m.G2
	Br = m.G2
	Bs = *(*int32)(unsafe.Add(a, uint32(Br)))
	*(*int32)(unsafe.Add(a, uint32(Bq))) = Bs + 52
	m.StepsLeft = b
	return 0
ab:
	lu = m.G2
	lv = m.G2
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	*(*int32)(unsafe.Add(a, uint32(lu))) = lw - 4
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	e = lz
	goto ac
ad:
	lB = m.G0
	gD = lB - 80
	m.G0 = gD
	c = gD
	goto ae
af:
	bP = 0
	lD = m.G1
	if lD == 2 {
		goto c9
	}
	ab = d
	aH = 27873168
	bd = bP
	gF = bP
da:
	lM = m.G1
	if lM == 2 {
		goto db
	}
	dP = bP
dc:
	lT = m.G1
	if lT != 0 {
		goto dd
	}
	aI = base.B2i32(ab == 0)
de:
	lU = m.G1
	if lU == 0 {
		goto df
	}
	gI = bP
	bR = bd
	bS = aI
dg:
	lW = m.G1
	if lW == 0 {
		goto dh
	}
di:
	lX = m.G1
	gK = 0
	if base.B2i32(lX == gK)|base.B2i32(dP == gK) != 0 {
		goto dj
	}
dk:
	lZ = m.G1
	if lZ == 0 {
		goto dl
	}
dm:
	l3 = m.G1
	if l3 == 0 {
		goto dn
	}
	bT = bR
	bU = bS
f:
	l5 = m.G1
	if l5 == 0 {
		goto do
	}
	dR = aH
dp:
	l7 = m.G1
	if base.B2i32(l7 == 0)|base.B2i32(dP == 1) != 0 {
		goto dq
	}
dr:
	l9 = m.G1
	if l9 == 0 {
		goto ds
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	mj = m.G1
	if mj == 1 {
		f = aa
		g = Z
		h = d
		i = dO
		j = c
		k = L
		l = N
		n = aG
		o = O
		p = P
		q = Q
		r = R
		s = S
		t = 0
		goto a
	}
	bW = gS
	goto ag
c9:
	lE = m.G2
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(lE))) = lG - 16
	lH = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(lH)))
	lI = *(*int32)(unsafe.Add(a, uint32(bQ)))
	lJ = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	lK = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	lL = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	ab = lI
	aH = lJ
	bd = lL
	gF = lK
	goto da
n:
	ma = m.G2
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	*(*int32)(unsafe.Add(a, uint32(mb))) = gR
	mc = m.G2
	md = m.G2
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	*(*int32)(unsafe.Add(a, uint32(mc))) = me + 4
	mf = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(mf)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = ab
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = gO
	*(*int32)(unsafe.Add(a, uint32(bV)+8)) = gQ
	*(*int32)(unsafe.Add(a, uint32(bV)+12)) = gP
	mg = m.G2
	mh = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	*(*int32)(unsafe.Add(a, uint32(mg))) = mi + 16
	gS = 0
	goto m
db:
	lN = m.G2
	lO = m.G2
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	*(*int32)(unsafe.Add(a, uint32(lN))) = lP - 4
	lQ = m.G2
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	dP = lS
	goto dc
dd:
	aI = gF
	goto de
df:
	if aI != 0 {
		bT = bd
		bU = aI
		goto f
	}
	if ab&3 != 0 {
		bT = bd
		bU = aI
		goto f
	}
	lV = *(*int32)(unsafe.Add(a, uint32(ab)))
	if lV&31 != 12 {
		bT = bd
		bU = aI
		goto f
	}
	gG = *(*int32)(unsafe.Add(a, uint32(ab+16)))
	gH = gG & -2
	gI = gH
	bR = gG
	bS = gH
	goto dg
dh:
	dQ = gI
dt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aH == dQ {
		goto dm
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(dQ+52)))
	if gJ != 0 {
		dQ = gJ
		goto dt
	}
	goto di
dj:
	m.StepsLeft = b - 1
	Fn5122(m, bS, aH)
	a = m.M
	b = m.StepsLeft
	lY = m.G1
	if lY == 1 {
		gO = aH
		gP = bR
		gQ = bS
		gR = 0
		goto n
	}
	goto dk
dl:
	base.Wasm_trap_unreachable()
	for {
	}
dn:
	gL = ab + 20
	if bR&1 != 0 {
		goto du
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(gL)))
	gM = l4
dv:
	gS = gM
	goto m
du:
	gM = gL
	goto dv
do:
	l6 = *(*int32)(unsafe.Add(a, uint32(aH)))
	dR = l6
	goto dp
dq:
	m.StepsLeft = b - 1
	Fn5123(m, ab, dR)
	a = m.M
	b = m.StepsLeft
	gN = 1
	l8 = m.G1
	if l8 == gN {
		gO = dR
		gP = bT
		gQ = bU
		gR = gN
		goto n
	}
	goto dr
ds:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	if bW != 0 {
		kD = aa
		fu = Z
		fv = bW
		fw = L
		fx = N
		fy = aG
		fz = O
		fA = P
		fB = Q
		fC = R
		fD = S
		goto ct
	}
	bX = base.B2i32(aa != 1)
	goto ai
aj:
	if bX != 0 {
		aQ = aa
		az = Z
		e3 = bX
		e4 = L
		e5 = N
		e6 = aG
		T = O
		e7 = P
		e8 = Q
		e9 = R
		fa = S
		goto k
	}
	mm = *(*int32)(unsafe.Add(a, uint32(Z)))
	bY = mm
	goto ak
al:
	gT = 0
	mo = m.G1
	if mo == 2 {
		goto dw
	}
	ac = bY
dx:
	mv = m.G1
	if mv == 2 {
		goto dy
	}
	gU = gT
dz:
	mC = m.G1
	if mC != 0 {
		goto dA
	}
	gV = base.B2i32(ac == 0)
dB:
	mD = m.G1
	if mD == 0 {
		goto dC
	}
dD:
	mF = m.G1
	gW = 0
	if base.B2i32(mF == gW)|base.B2i32(gU == gW) != 0 {
		goto dE
	}
	gX = ac
dF:
	gY = gX
dG:
	mI = m.G1
	if mI == 0 {
		goto dH
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	g1 = 1
	mT = m.G1
	if mT == g1 {
		f = aa
		g = Z
		h = d
		i = bY
		j = c
		k = L
		l = N
		n = aG
		o = O
		p = P
		q = Q
		r = R
		s = S
		t = g1
		goto a
	}
	u = g0
	goto am
dw:
	mp = m.G2
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mp))) = mr - 4
	ms = m.G2
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	ac = mu
	goto dx
dI:
	mJ = m.G2
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	*(*int32)(unsafe.Add(a, uint32(mK))) = 0
	mL = m.G2
	mM = m.G2
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	gZ = 4
	*(*int32)(unsafe.Add(a, uint32(mL))) = mN + gZ
	mO = m.G2
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	*(*int32)(unsafe.Add(a, uint32(mP))) = ac
	mQ = m.G2
	mR = m.G2
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	*(*int32)(unsafe.Add(a, uint32(mQ))) = mS + gZ
	g0 = 0
	goto o
dy:
	mw = m.G2
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(mw))) = my - 4
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	gU = mB
	goto dz
dA:
	gV = gT
	goto dB
dC:
	if gV != 0 {
		goto p
	}
	if ac&3 != 0 {
		goto p
	}
	mE = *(*int32)(unsafe.Add(a, uint32(ac)))
	if mE&31 == 7 {
		gY = ac
		goto dG
	}
p:
	goto dD
dE:
	m.StepsLeft = b - 1
	mG = Fn7671(m, ac, 7, 25170098, 3361)
	a = m.M
	b = m.StepsLeft
	mH = m.G1
	if mH == 1 {
		goto dI
	}
	gX = mG
	goto dF
dH:
	g0 = gY
	goto o
an:
	g2 = base.B2i32(u == 2)
	if u == 2 {
		aQ = aa
		az = Z
		e3 = g2
		e4 = L
		e5 = N
		e6 = u
		T = O
		e7 = P
		e8 = Q
		e9 = R
		fa = S
		goto k
	}
	be = g2
	goto ao
ap:
	bZ = 0
	mW = m.G1
	if mW == 2 {
		goto dJ
	}
	ad = d
	aJ = 27873168
	bf = bZ
	g3 = bZ
dK:
	m5 = m.G1
	if m5 == 2 {
		goto dL
	}
	dS = bZ
dM:
	nc = m.G1
	if nc != 0 {
		goto dN
	}
	aK = base.B2i32(ad == 0)
dO:
	nd = m.G1
	if nd == 0 {
		goto dP
	}
	g6 = bZ
	b1 = bf
	b2 = aK
dQ:
	nf = m.G1
	if nf == 0 {
		goto dR
	}
dS:
	ng = m.G1
	g8 = 0
	if base.B2i32(ng == g8)|base.B2i32(dS == g8) != 0 {
		goto dT
	}
dU:
	ni = m.G1
	if ni == 0 {
		goto dV
	}
dW:
	nj = m.G1
	if nj == 0 {
		goto dX
	}
	b3 = b1
	b4 = b2
g:
	nl = m.G1
	if nl == 0 {
		goto dY
	}
	dU = aJ
dZ:
	nn = m.G1
	if base.B2i32(nn == 0)|base.B2i32(dS == 1) != 0 {
		goto d0
	}
d1:
	np = m.G1
	if np == 0 {
		goto d2
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	nz = m.G1
	if nz == 1 {
		f = aa
		g = Z
		h = d
		i = be
		j = c
		k = L
		l = N
		n = u
		o = O
		p = P
		q = Q
		r = R
		s = S
		t = 2
		goto a
	}
	b6 = hg
	goto aq
dJ:
	mX = m.G2
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(mX))) = mZ - 16
	m0 = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(m0)))
	m1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	m2 = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	m3 = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	m4 = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	ad = m1
	aJ = m2
	bf = m4
	g3 = m3
	goto dK
r:
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(nr))) = hf
	ns = m.G2
	nt = m.G2
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	*(*int32)(unsafe.Add(a, uint32(ns))) = nu + 4
	nv = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(nv)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = ad
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = hc
	*(*int32)(unsafe.Add(a, uint32(b5)+8)) = he
	*(*int32)(unsafe.Add(a, uint32(b5)+12)) = hd
	nw = m.G2
	nx = m.G2
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	*(*int32)(unsafe.Add(a, uint32(nw))) = ny + 16
	hg = 0
	goto q
dL:
	m6 = m.G2
	m7 = m.G2
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	*(*int32)(unsafe.Add(a, uint32(m6))) = m8 - 4
	m9 = m.G2
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	dS = nb
	goto dM
dN:
	aK = g3
	goto dO
dP:
	if aK != 0 {
		b3 = bf
		b4 = aK
		goto g
	}
	if ad&3 != 0 {
		b3 = bf
		b4 = aK
		goto g
	}
	ne = *(*int32)(unsafe.Add(a, uint32(ad)))
	if ne&31 != 12 {
		b3 = bf
		b4 = aK
		goto g
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(ad+16)))
	g5 = g4 & -2
	g6 = g5
	b1 = g4
	b2 = g5
	goto dQ
dR:
	dT = g6
d3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aJ == dT {
		goto dW
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(dT+52)))
	if g7 != 0 {
		dT = g7
		goto d3
	}
	goto dS
dT:
	m.StepsLeft = b - 1
	Fn5122(m, b2, aJ)
	a = m.M
	b = m.StepsLeft
	nh = m.G1
	if nh == 1 {
		hc = aJ
		hd = b1
		he = b2
		hf = 0
		goto r
	}
	goto dU
dV:
	base.Wasm_trap_unreachable()
	for {
	}
dX:
	g9 = ad + 20
	if b1&1 != 0 {
		goto d4
	}
	nk = *(*int32)(unsafe.Add(a, uint32(g9)))
	ha = nk
d5:
	hg = ha
	goto q
d4:
	ha = g9
	goto d5
dY:
	nm = *(*int32)(unsafe.Add(a, uint32(aJ)))
	dU = nm
	goto dZ
d0:
	m.StepsLeft = b - 1
	Fn5123(m, ad, dU)
	a = m.M
	b = m.StepsLeft
	hb = 1
	no = m.G1
	if no == hb {
		hc = dU
		hd = b3
		he = b4
		hf = hb
		goto r
	}
	goto d1
d2:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	if b6 != 0 {
		kE = b6
		fE = Z
		fF = be
		fG = L
		fH = N
		fI = u
		fJ = O
		fK = P
		fL = Q
		fM = R
		fN = S
		goto cz
	}
	hh = *(*int32)(unsafe.Add(a, uint32(u)))
	if hh&8192 != 0 {
		goto d6
	}
	hj = u + 12
	nB = *(*int32)(unsafe.Add(a, uint32(hj)))
	hk = hj
	hl = nB
d7:
	dV = hk
	aL = hl
	goto as
d6:
	hi = int32(uint32(hh) >> 15)
	hk = hi
	hl = hi & 127
	goto d7
at:
	m.StepsLeft = b - 1
	nD = Fn5821(m, 108)
	a = m.M
	b = m.StepsLeft
	nE = m.G1
	if nE == 1 {
		f = dV
		g = aL
		h = d
		i = be
		j = c
		k = L
		l = N
		n = u
		o = O
		p = P
		q = Q
		r = R
		s = S
		t = 3
		goto a
	}
	x = nD
	goto au
av:
	hm = 25404565
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = hm
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = hm
	bN = 0
	*(*int64)(unsafe.Add(a, uint32(x))) = bN
	hn = 0
	*(*int32)(unsafe.Add(a, uint32(x)+52)) = hn
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = bN
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = bN
	*(*int64)(unsafe.Add(a, uint32(x)+32)) = bN
	*(*int64)(unsafe.Add(a, uint32(x)+40)) = bN
	*(*int32)(unsafe.Add(a, uint32(x)+60)) = hn
	dW = 1
	nG = base.B2i32(dW < aL)
	if dW < aL {
		goto d8
	}
	dX = dW
d9:
	*(*int32)(unsafe.Add(a, uint32(x)+56)) = dX
	b7 = dX
	dY = nG
	goto aw
d8:
	dX = aL
	goto d9
ax:
	m.StepsLeft = b - 1
	nI = Fn5745(m, b7, 24)
	a = m.M
	b = m.StepsLeft
	nJ = m.G1
	if nJ == 1 {
		f = x
		g = b7
		h = d
		i = dY
		j = c
		k = L
		l = N
		n = u
		o = O
		p = P
		q = Q
		r = R
		s = S
		t = 4
		goto a
	}
	dZ = nI
	goto ay
az:
	bO = 0
	*(*int64)(unsafe.Add(a, uint32(x)+76)) = bO
	*(*int64)(unsafe.Add(a, uint32(x)+84)) = bO
	*(*int64)(unsafe.Add(a, uint32(x)+92)) = bO
	*(*int64)(unsafe.Add(a, uint32(x)+100)) = bO
	*(*int32)(unsafe.Add(a, uint32(x)+72)) = 3
	*(*int64)(unsafe.Add(a, uint32(x)+64)) = bO
	*(*int32)(unsafe.Add(a, uint32(x)+48)) = dZ
	*(*int32)(unsafe.Add(a, uint32(d+20))) = x
	d0 = 0
	ho = d0
	hp = d0
	hq = d0
	hr = 1
	w = u + 12
	goto aA
aC:
	hu = *(*int32)(unsafe.Add(a, uint32(u)))
	hv = 0
	hw = base.B2i32(hu&8192 == hv)
	if hw == hv {
		goto ea
	}
	nM = *(*int32)(unsafe.Add(a, uint32(w)))
	hx = nM
eb:
	b8 = base.B2i32(hx <= z)
	b9 = hw
	goto aD
ea:
	hx = int32(uint32(hu)>>15) & 127
	goto eb
aE:
	if b8 != 0 {
		bC = y
		jD = z
		jE = b8
		eW = b9
		eX = bg
		eY = A
		eZ = ae
		e0 = G
		cW = v
		goto bF
	}
	m.StepsLeft = b - 1
	hy = Fn4040(m, u, z)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = hy
	ca = hy
	goto aF
aG:
	hz = 0
	nP = m.G1
	if nP == 2 {
		goto ec
	}
	af = ca
ed:
	nW = m.G1
	if nW == 2 {
		goto ee
	}
	hA = hz
ef:
	n3 = m.G1
	if n3 != 0 {
		goto eg
	}
	hB = base.B2i32(af == 0)
eh:
	n4 = m.G1
	if n4 == 0 {
		goto ei
	}
ej:
	n6 = m.G1
	hC = 0
	if base.B2i32(n6 == hC)|base.B2i32(hA == hC) != 0 {
		goto ek
	}
	hD = af
el:
	hE = hD
em:
	n9 = m.G1
	if n9 == 0 {
		goto en
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ok = m.G1
	if ok == 1 {
		f = y
		g = z
		h = d
		i = ca
		j = c
		k = b9
		l = bg
		n = u
		o = A
		p = ae
		q = G
		r = v
		s = w
		t = 5
		goto a
	}
	D = hG
	goto aH
ec:
	nQ = m.G2
	nR = m.G2
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	*(*int32)(unsafe.Add(a, uint32(nQ))) = nS - 4
	nT = m.G2
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	af = nV
	goto ed
eo:
	oa = m.G2
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	*(*int32)(unsafe.Add(a, uint32(ob))) = 0
	oc = m.G2
	od = m.G2
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	hF = 4
	*(*int32)(unsafe.Add(a, uint32(oc))) = oe + hF
	of = m.G2
	og = *(*int32)(unsafe.Add(a, uint32(of)))
	*(*int32)(unsafe.Add(a, uint32(og))) = af
	oh = m.G2
	oi = m.G2
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	*(*int32)(unsafe.Add(a, uint32(oh))) = oj + hF
	hG = 0
	goto s
ee:
	nX = m.G2
	nY = m.G2
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	*(*int32)(unsafe.Add(a, uint32(nX))) = nZ - 4
	n0 = m.G2
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)))
	hA = n2
	goto ef
eg:
	hB = hz
	goto eh
ei:
	if hB != 0 {
		goto t
	}
	if af&3 != 0 {
		goto t
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(af)))
	if n5&31 == 7 {
		hE = af
		goto em
	}
t:
	goto ej
ek:
	m.StepsLeft = b - 1
	n7 = Fn7671(m, af, 7, 25170098, 3361)
	a = m.M
	b = m.StepsLeft
	n8 = m.G1
	if n8 == 1 {
		goto eo
	}
	hD = n7
	goto el
en:
	hG = hE
	goto s
aI:
	cb = ca
	goto aJ
aK:
	if cb != 0 {
		iR = cb
		iS = D
		er = bg
		es = ae
		et = G
		goto bm
	}
	hH = *(*int32)(unsafe.Add(a, uint32(D)))
	hI = 0
	d1 = base.B2i32(hH&8192 == hI)
	if d1 == hI {
		goto ep
	}
	on = *(*int32)(unsafe.Add(a, uint32(D+12)))
	d2 = on
eq:
	oo = base.B2i32(d2 != 2)
	if d2 != 2 {
		kF = y
		fO = z
		fP = oo
		fQ = D
		fR = d1
		fS = u
		fT = A
		fU = ae
		fV = G
		fW = v
		fX = w
		goto cF
	}
	m.StepsLeft = b - 1
	hJ = Fn4040(m, D, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = hJ
	cc = hJ
	d3 = d1
	goto aL
ep:
	d2 = int32(uint32(hH)>>15) & 127
	goto eq
aM:
	m.StepsLeft = b - 1
	oq = Fn4605(m, cc)
	a = m.M
	b = m.StepsLeft
	or = m.G1
	if or == 1 {
		f = y
		g = z
		h = d
		i = cc
		j = c
		k = D
		l = d3
		n = u
		o = A
		p = ae
		q = G
		r = v
		s = w
		t = 6
		goto a
	}
	aM = oq
	goto aN
aO:
	ap = d3
	goto aP
aQ:
	if ap == 0 {
		goto er
	}
	hM = ae
es:
	cd = c + 72
	ce = hM
	goto aR
er:
	hK = 0
	if aM < hK {
		bh = hK
		goto u
	}
	hL = aM & 16777215
	ou = *(*int32)(unsafe.Add(a, _consts[71]))
	if ou <= hL {
		bh = 0
		goto u
	}
	ov = *(*int32)(unsafe.Add(a, uint32(hL<<4)+uint32(_consts[72])))
	bh = ov
u:
	if bh != 0 {
		ig = aM
		ef = bh
		goto a1
	}
	hM = bh
	goto es
aS:
	d4 = 0
	ox = m.G1
	if ox == 2 {
		goto et
	}
	cf = cd
	hO = d4
eu:
	oE = m.G1
	if oE == 2 {
		goto ev
	}
	hP = d4
ew:
	oL = m.G1
	if oL == 0 {
		goto ex
	}
	aq = hO
	hR = d4
ey:
	oM = m.G1
	if oM == 0 {
		goto ez
	}
eA:
	oO = m.G1
	hS = 0
	if base.B2i32(oO == hS)|base.B2i32(hP == hS) != 0 {
		goto eB
	}
	d5 = aq
eC:
	oR = m.G1
	if oR == 0 {
		goto eD
	}
eE:
	hT = d5
eF:
	oS = m.G1
	if oS == 0 {
		goto eG
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	o2 = m.G1
	if o2 == 1 {
		f = y
		g = z
		h = d
		i = cd
		j = c
		k = D
		l = ap
		n = u
		o = A
		p = ce
		q = G
		r = v
		s = w
		t = 7
		goto a
	}
	cg = hV
	goto aT
et:
	oy = m.G2
	oz = m.G2
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	*(*int32)(unsafe.Add(a, uint32(oy))) = oA - 8
	oB = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(oB)))
	oC = *(*int32)(unsafe.Add(a, uint32(hN)))
	oD = *(*int32)(unsafe.Add(a, uint32(hN)+4))
	cf = oC
	hO = oD
	goto eu
eH:
	oT = m.G2
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	*(*int32)(unsafe.Add(a, uint32(oU))) = 0
	oV = m.G2
	oW = m.G2
	oX = *(*int32)(unsafe.Add(a, uint32(oW)))
	*(*int32)(unsafe.Add(a, uint32(oV))) = oX + 4
	oY = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(oY)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = cf
	*(*int32)(unsafe.Add(a, uint32(hU)+4)) = aq
	oZ = m.G2
	o0 = m.G2
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	*(*int32)(unsafe.Add(a, uint32(oZ))) = o1 + 8
	hV = 0
	goto v
ev:
	oF = m.G2
	oG = m.G2
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	*(*int32)(unsafe.Add(a, uint32(oF))) = oH - 4
	oI = m.G2
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	hP = oK
	goto ew
ex:
	hQ = *(*int32)(unsafe.Add(a, uint32(cf)))
	aq = hQ
	hR = base.B2i32(hQ == 0)
	goto ey
ez:
	if hR != 0 {
		goto w
	}
	if aq&3 != 0 {
		goto w
	}
	oN = *(*int32)(unsafe.Add(a, uint32(aq)))
	if oN&31 == 5 {
		hT = aq
		goto eF
	}
w:
	goto eA
eB:
	m.StepsLeft = b - 1
	oP = Fn7668(m, aq, 5, 25250751, 3377)
	a = m.M
	b = m.StepsLeft
	oQ = m.G1
	if oQ == 1 {
		goto eH
	}
	d5 = oP
	goto eC
eD:
	*(*int32)(unsafe.Add(a, uint32(cf))) = d5
	goto eE
eG:
	hV = hT
	goto v
aU:
	hW = 0
	o4 = m.G1
	if o4 == 2 {
		goto eI
	}
	ar = cg
	hY = hW
eJ:
	pb = m.G1
	if pb == 2 {
		goto eK
	}
	hZ = hW
eL:
	pi = m.G1
	if pi == 0 {
		goto eM
	}
	d6 = hY
eN:
	pk = m.G1
	if pk == 0 {
		goto eO
	}
	d7 = d6
eP:
	pm = m.G1
	h0 = 0
	if base.B2i32(pm == h0)|base.B2i32(hZ == h0) != 0 {
		goto eQ
	}
	h2 = ar
eR:
	h3 = h2
eS:
	pp = m.G1
	if pp == 0 {
		goto eT
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	pz = m.G1
	if pz == 1 {
		f = y
		g = z
		h = d
		i = cg
		j = c
		k = D
		l = ap
		n = u
		o = A
		p = ce
		q = G
		r = v
		s = w
		t = 8
		goto a
	}
	d8 = h5
	goto aV
eI:
	o5 = m.G2
	o6 = m.G2
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	*(*int32)(unsafe.Add(a, uint32(o5))) = o7 - 8
	o8 = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(o8)))
	o9 = *(*int32)(unsafe.Add(a, uint32(hX)))
	pa = *(*int32)(unsafe.Add(a, uint32(hX)+4))
	ar = o9
	hY = pa
	goto eJ
eU:
	pq = m.G2
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	*(*int32)(unsafe.Add(a, uint32(pr))) = 0
	ps = m.G2
	pt = m.G2
	pu = *(*int32)(unsafe.Add(a, uint32(pt)))
	*(*int32)(unsafe.Add(a, uint32(ps))) = pu + 4
	pv = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(pv)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = ar
	*(*int32)(unsafe.Add(a, uint32(h4)+4)) = d7
	pw = m.G2
	px = m.G2
	py = *(*int32)(unsafe.Add(a, uint32(px)))
	*(*int32)(unsafe.Add(a, uint32(pw))) = py + 8
	h5 = 0
	goto x
eK:
	pc = m.G2
	pd = m.G2
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	*(*int32)(unsafe.Add(a, uint32(pc))) = pe - 4
	pf = m.G2
	pg = *(*int32)(unsafe.Add(a, uint32(pf)))
	ph = *(*int32)(unsafe.Add(a, uint32(pg)))
	hZ = ph
	goto eL
eM:
	pj = *(*int32)(unsafe.Add(a, uint32(ar)))
	d6 = base.B2i32(pj&18432 == 2048)
	goto eN
eO:
	if d6 != 0 {
		h3 = ar
		goto eS
	}
	m.StepsLeft = b - 1
	pl = Fn7625(m, ar)
	a = m.M
	b = m.StepsLeft
	d7 = pl
	goto eP
eQ:
	h1 = 1
	m.StepsLeft = b - 1
	pn = Fn9528(m, d7, ar, h1)
	a = m.M
	b = m.StepsLeft
	po = m.G1
	if po == h1 {
		goto eU
	}
	h2 = pn
	goto eR
eT:
	h5 = h3
	goto x
aW:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = d8
	ch = c + 72
	ci = 0
	goto aX
aY:
	cj = 0
	pC = m.G1
	if pC == 2 {
		goto eV
	}
	bi = ch
	h6 = cj
	h7 = cj
eW:
	pK = m.G1
	if pK == 2 {
		goto eX
	}
	bj = cj
eY:
	pR = m.G1
	if pR == 0 {
		goto eZ
	}
	as = h6
	ia = cj
	bk = h7
e0:
	pT = m.G1
	if pT == 0 {
		goto e1
	}
e2:
	pV = m.G1
	ib = 0
	if base.B2i32(pV == ib)|base.B2i32(bj == ib) != 0 {
		goto e3
	}
	ea = as
e4:
	pY = m.G1
	if pY == 0 {
		goto e5
	}
e6:
	ck = ea
e7:
	pZ = m.G1
	if pZ != 0 {
		goto e8
	}
	bl = bk + 12
e9:
	p0 = m.G1
	if base.B2i32(p0 == 0)|base.B2i32(bj == 1) != 0 {
		goto fa
	}
	cl = ck
fb:
	p3 = m.G1
	if p3 == 0 {
		goto fc
	}
	cm = cl
fd:
	p5 = m.G1
	if base.B2i32(p5 == 0)|base.B2i32(bj == 2) != 0 {
		goto fe
	}
ff:
	p7 = m.G1
	if p7 == 0 {
		goto fg
	}
	eb = cm
fh:
	p8 = m.G1
	if p8 == 0 {
		goto fi
	}
	ec = eb
fj:
	p9 = m.G1
	if base.B2i32(p9 == 0)|base.B2i32(bj == 3) != 0 {
		goto fk
	}
fl:
	qb = m.G1
	if qb == 0 {
		goto fm
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ql = m.G1
	if ql == 1 {
		f = y
		g = z
		h = d
		i = ch
		j = c
		k = D
		l = ap
		n = u
		o = A
		p = ci
		q = G
		r = v
		s = w
		t = 9
		goto a
	}
	ee = ie
	goto aZ
eV:
	pD = m.G2
	pE = m.G2
	pF = *(*int32)(unsafe.Add(a, uint32(pE)))
	*(*int32)(unsafe.Add(a, uint32(pD))) = pF - 12
	pG = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(pG)))
	pH = *(*int32)(unsafe.Add(a, uint32(d9)))
	pI = *(*int32)(unsafe.Add(a, uint32(d9)+4))
	pJ = *(*int32)(unsafe.Add(a, uint32(d9)+8))
	bi = pH
	h6 = pI
	h7 = pJ
	goto eW
b:
	qc = m.G2
	qd = *(*int32)(unsafe.Add(a, uint32(qc)))
	*(*int32)(unsafe.Add(a, uint32(qd))) = cp
	qe = m.G2
	qf = m.G2
	qg = *(*int32)(unsafe.Add(a, uint32(qf)))
	*(*int32)(unsafe.Add(a, uint32(qe))) = qg + 4
	qh = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(qh)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = cn
	*(*int32)(unsafe.Add(a, uint32(ed)+4)) = co
	*(*int32)(unsafe.Add(a, uint32(ed)+8)) = bk
	qi = m.G2
	qj = m.G2
	qk = *(*int32)(unsafe.Add(a, uint32(qj)))
	*(*int32)(unsafe.Add(a, uint32(qi))) = qk + 12
	ie = 0
	goto y
eX:
	pL = m.G2
	pM = m.G2
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	*(*int32)(unsafe.Add(a, uint32(pL))) = pN - 4
	pO = m.G2
	pP = *(*int32)(unsafe.Add(a, uint32(pO)))
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)))
	bj = pQ
	goto eY
eZ:
	pS = m.G0
	h8 = pS - 16
	m.G0 = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(bi)))
	as = h9
	ia = base.B2i32(h9 == 0)
	bk = h8
	goto e0
e1:
	if ia != 0 {
		goto z
	}
	if as&3 != 0 {
		goto z
	}
	pU = *(*int32)(unsafe.Add(a, uint32(as)))
	if pU&31 == 5 {
		ck = as
		goto e7
	}
z:
	goto e2
e3:
	m.StepsLeft = b - 1
	pW = Fn7668(m, as, 5, 25250751, 3377)
	a = m.M
	b = m.StepsLeft
	pX = m.G1
	if pX == 1 {
		cn = bi
		co = as
		cp = 0
		goto b
	}
	ea = pW
	goto e4
e5:
	*(*int32)(unsafe.Add(a, uint32(bi))) = ea
	goto e6
e8:
	bl = bi
	goto e9
fa:
	m.StepsLeft = b - 1
	p1 = Fn9626(m, ck, bl)
	a = m.M
	b = m.StepsLeft
	ic = 1
	p2 = m.G1
	if p2 == ic {
		cn = bl
		co = ck
		cp = ic
		goto b
	}
	cl = p1
	goto fb
fc:
	if cl != 0 {
		eb = cl
		goto fh
	}
	id = *(*int32)(unsafe.Add(a, _consts[82]))
	p4 = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	if p4 != 0 {
		ec = id
		goto fj
	}
	cm = id
	goto fd
fe:
	m.StepsLeft = b - 1
	Fn5082(m, cm, 25258118, 0)
	a = m.M
	b = m.StepsLeft
	p6 = m.G1
	if p6 == 1 {
		cn = bl
		co = cm
		cp = 2
		goto b
	}
	goto ff
fg:
	base.Wasm_trap_unreachable()
	for {
	}
fi:
	m.G0 = bk + 16
	ie = eb
	goto y
fk:
	m.StepsLeft = b - 1
	Fn5082(m, ec, 25221088, 0)
	a = m.M
	b = m.StepsLeft
	qa = m.G1
	if qa == 1 {
		cn = bl
		co = ec
		cp = 3
		goto b
	}
	goto fl
fm:
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	qo = *(*int32)(unsafe.Add(a, uint32(ef+4)))
	ih = qo
	goto a3
a4:
	m.StepsLeft = b - 1
	ii = Fn4040(m, D, 1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ii
	cq = ii
	goto a5
a6:
	m.StepsLeft = b - 1
	qr = Fn4605(m, cq)
	a = m.M
	b = m.StepsLeft
	qs = m.G1
	if qs == 1 {
		f = y
		g = z
		h = d
		i = ag
		j = c
		k = cq
		l = ap
		n = u
		o = A
		p = ah
		q = G
		r = v
		s = w
		t = 10
		goto a
	}
	aN = qr
	goto a7
a8:
	at = ap
	goto a9
ba:
	if at == 0 {
		goto fn
	}
	il = G
fo:
	cr = c + 68
	cs = il
	goto bb
fn:
	ij = 0
	if aN < ij {
		bm = ij
		goto A
	}
	ik = aN & 16777215
	qv = *(*int32)(unsafe.Add(a, _consts[71]))
	if qv <= ik {
		bm = 0
		goto A
	}
	qw = *(*int32)(unsafe.Add(a, uint32(ik<<4)+uint32(_consts[72])))
	bm = qw
A:
	if bm != 0 {
		iO = aN
		iP = at
		cD = bm
		goto bk
	}
	il = bm
	goto fo
bc:
	eg = 0
	qy = m.G1
	if qy == 2 {
		goto fp
	}
	ct = cr
	in = eg
fq:
	qF = m.G1
	if qF == 2 {
		goto fr
	}
	io = eg
fs:
	qM = m.G1
	if qM == 0 {
		goto ft
	}
	au = in
	iq = eg
fu:
	qN = m.G1
	if qN == 0 {
		goto fv
	}
fw:
	qP = m.G1
	ir = 0
	if base.B2i32(qP == ir)|base.B2i32(io == ir) != 0 {
		goto fx
	}
	eh = au
fy:
	qS = m.G1
	if qS == 0 {
		goto fz
	}
fA:
	is = eh
fB:
	qT = m.G1
	if qT == 0 {
		goto fC
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	q3 = m.G1
	if q3 == 1 {
		f = y
		g = z
		h = d
		i = ag
		j = c
		k = cr
		l = at
		n = u
		o = A
		p = ah
		q = cs
		r = v
		s = w
		t = 11
		goto a
	}
	cu = iu
	goto bd
fp:
	qz = m.G2
	qA = m.G2
	qB = *(*int32)(unsafe.Add(a, uint32(qA)))
	*(*int32)(unsafe.Add(a, uint32(qz))) = qB - 8
	qC = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(qC)))
	qD = *(*int32)(unsafe.Add(a, uint32(im)))
	qE = *(*int32)(unsafe.Add(a, uint32(im)+4))
	ct = qD
	in = qE
	goto fq
fD:
	qU = m.G2
	qV = *(*int32)(unsafe.Add(a, uint32(qU)))
	*(*int32)(unsafe.Add(a, uint32(qV))) = 0
	qW = m.G2
	qX = m.G2
	qY = *(*int32)(unsafe.Add(a, uint32(qX)))
	*(*int32)(unsafe.Add(a, uint32(qW))) = qY + 4
	qZ = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(qZ)))
	*(*int32)(unsafe.Add(a, uint32(it))) = ct
	*(*int32)(unsafe.Add(a, uint32(it)+4)) = au
	q0 = m.G2
	q1 = m.G2
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)))
	*(*int32)(unsafe.Add(a, uint32(q0))) = q2 + 8
	iu = 0
	goto B
fr:
	qG = m.G2
	qH = m.G2
	qI = *(*int32)(unsafe.Add(a, uint32(qH)))
	*(*int32)(unsafe.Add(a, uint32(qG))) = qI - 4
	qJ = m.G2
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)))
	qL = *(*int32)(unsafe.Add(a, uint32(qK)))
	io = qL
	goto fs
ft:
	ip = *(*int32)(unsafe.Add(a, uint32(ct)))
	au = ip
	iq = base.B2i32(ip == 0)
	goto fu
fv:
	if iq != 0 {
		goto C
	}
	if au&3 != 0 {
		goto C
	}
	qO = *(*int32)(unsafe.Add(a, uint32(au)))
	if qO&31 == 5 {
		is = au
		goto fB
	}
C:
	goto fw
fx:
	m.StepsLeft = b - 1
	qQ = Fn7668(m, au, 5, 25250751, 3377)
	a = m.M
	b = m.StepsLeft
	qR = m.G1
	if qR == 1 {
		goto fD
	}
	eh = qQ
	goto fy
fz:
	*(*int32)(unsafe.Add(a, uint32(ct))) = eh
	goto fA
fC:
	iu = is
	goto B
be:
	iv = 0
	q5 = m.G1
	if q5 == 2 {
		goto fE
	}
	av = cu
	ix = iv
fF:
	rc = m.G1
	if rc == 2 {
		goto fG
	}
	iy = iv
fH:
	rj = m.G1
	if rj == 0 {
		goto fI
	}
	ei = ix
fJ:
	rl = m.G1
	if rl == 0 {
		goto fK
	}
	ej = ei
fL:
	rn = m.G1
	iz = 0
	if base.B2i32(rn == iz)|base.B2i32(iy == iz) != 0 {
		goto fM
	}
	iB = av
fN:
	iC = iB
fO:
	rq = m.G1
	if rq == 0 {
		goto fP
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	rA = m.G1
	if rA == 1 {
		f = y
		g = z
		h = d
		i = ag
		j = c
		k = cu
		l = at
		n = u
		o = A
		p = ah
		q = cs
		r = v
		s = w
		t = 12
		goto a
	}
	ek = iE
	goto bf
fE:
	q6 = m.G2
	q7 = m.G2
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)))
	*(*int32)(unsafe.Add(a, uint32(q6))) = q8 - 8
	q9 = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(q9)))
	ra = *(*int32)(unsafe.Add(a, uint32(iw)))
	rb = *(*int32)(unsafe.Add(a, uint32(iw)+4))
	av = ra
	ix = rb
	goto fF
fQ:
	rr = m.G2
	rs = *(*int32)(unsafe.Add(a, uint32(rr)))
	*(*int32)(unsafe.Add(a, uint32(rs))) = 0
	rt = m.G2
	ru = m.G2
	rv = *(*int32)(unsafe.Add(a, uint32(ru)))
	*(*int32)(unsafe.Add(a, uint32(rt))) = rv + 4
	rw = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(rw)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = av
	*(*int32)(unsafe.Add(a, uint32(iD)+4)) = ej
	rx = m.G2
	ry = m.G2
	rz = *(*int32)(unsafe.Add(a, uint32(ry)))
	*(*int32)(unsafe.Add(a, uint32(rx))) = rz + 8
	iE = 0
	goto D
fG:
	rd = m.G2
	re = m.G2
	rf = *(*int32)(unsafe.Add(a, uint32(re)))
	*(*int32)(unsafe.Add(a, uint32(rd))) = rf - 4
	rg = m.G2
	rh = *(*int32)(unsafe.Add(a, uint32(rg)))
	ri = *(*int32)(unsafe.Add(a, uint32(rh)))
	iy = ri
	goto fH
fI:
	rk = *(*int32)(unsafe.Add(a, uint32(av)))
	ei = base.B2i32(rk&18432 == 2048)
	goto fJ
fK:
	if ei != 0 {
		iC = av
		goto fO
	}
	m.StepsLeft = b - 1
	rm = Fn7625(m, av)
	a = m.M
	b = m.StepsLeft
	ej = rm
	goto fL
fM:
	iA = 1
	m.StepsLeft = b - 1
	ro = Fn9528(m, ej, av, iA)
	a = m.M
	b = m.StepsLeft
	rp = m.G1
	if rp == iA {
		goto fQ
	}
	iB = ro
	goto fN
fP:
	iE = iC
	goto D
bg:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ek
	bn = c + 68
	cv = 0
	goto bh
bi:
	cw = 0
	rD = m.G1
	if rD == 2 {
		goto fR
	}
	bo = bn
	iF = cw
	iG = cw
fS:
	rL = m.G1
	if rL == 2 {
		goto fT
	}
	bp = cw
fU:
	rS = m.G1
	if rS == 0 {
		goto fV
	}
	aw = iF
	iJ = cw
	bq = iG
fW:
	rU = m.G1
	if rU == 0 {
		goto fX
	}
fY:
	rW = m.G1
	iK = 0
	if base.B2i32(rW == iK)|base.B2i32(bp == iK) != 0 {
		goto fZ
	}
	em = aw
f0:
	rZ = m.G1
	if rZ == 0 {
		goto f1
	}
f2:
	cx = em
f3:
	r0 = m.G1
	if r0 != 0 {
		goto f4
	}
	br = bq + 12
f5:
	r1 = m.G1
	if base.B2i32(r1 == 0)|base.B2i32(bp == 1) != 0 {
		goto f6
	}
	cy = cx
f7:
	r4 = m.G1
	if r4 == 0 {
		goto f8
	}
	cz = cy
f9:
	r6 = m.G1
	if base.B2i32(r6 == 0)|base.B2i32(bp == 2) != 0 {
		goto ga
	}
gb:
	r8 = m.G1
	if r8 == 0 {
		goto gc
	}
	en = cz
gd:
	r9 = m.G1
	if r9 == 0 {
		goto ge
	}
	eo = en
gf:
	sa = m.G1
	if base.B2i32(sa == 0)|base.B2i32(bp == 3) != 0 {
		goto gg
	}
gh:
	sc = m.G1
	if sc == 0 {
		goto gi
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	sm = m.G1
	if sm == 1 {
		f = y
		g = z
		h = d
		i = ag
		j = c
		k = bn
		l = at
		n = u
		o = A
		p = ah
		q = cv
		r = v
		s = w
		t = 13
		goto a
	}
	eq = iN
	goto bj
fR:
	rE = m.G2
	rF = m.G2
	rG = *(*int32)(unsafe.Add(a, uint32(rF)))
	*(*int32)(unsafe.Add(a, uint32(rE))) = rG - 12
	rH = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(rH)))
	rI = *(*int32)(unsafe.Add(a, uint32(el)))
	rJ = *(*int32)(unsafe.Add(a, uint32(el)+4))
	rK = *(*int32)(unsafe.Add(a, uint32(el)+8))
	bo = rI
	iF = rJ
	iG = rK
	goto fS
c:
	sd = m.G2
	se = *(*int32)(unsafe.Add(a, uint32(sd)))
	*(*int32)(unsafe.Add(a, uint32(se))) = cC
	sf = m.G2
	sg = m.G2
	sh = *(*int32)(unsafe.Add(a, uint32(sg)))
	*(*int32)(unsafe.Add(a, uint32(sf))) = sh + 4
	si = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(si)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = cA
	*(*int32)(unsafe.Add(a, uint32(ep)+4)) = cB
	*(*int32)(unsafe.Add(a, uint32(ep)+8)) = bq
	sj = m.G2
	sk = m.G2
	sl = *(*int32)(unsafe.Add(a, uint32(sk)))
	*(*int32)(unsafe.Add(a, uint32(sj))) = sl + 12
	iN = 0
	goto E
fT:
	rM = m.G2
	rN = m.G2
	rO = *(*int32)(unsafe.Add(a, uint32(rN)))
	*(*int32)(unsafe.Add(a, uint32(rM))) = rO - 4
	rP = m.G2
	rQ = *(*int32)(unsafe.Add(a, uint32(rP)))
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)))
	bp = rR
	goto fU
fV:
	rT = m.G0
	iH = rT - 16
	m.G0 = iH
	iI = *(*int32)(unsafe.Add(a, uint32(bo)))
	aw = iI
	iJ = base.B2i32(iI == 0)
	bq = iH
	goto fW
fX:
	if iJ != 0 {
		goto F
	}
	if aw&3 != 0 {
		goto F
	}
	rV = *(*int32)(unsafe.Add(a, uint32(aw)))
	if rV&31 == 5 {
		cx = aw
		goto f3
	}
F:
	goto fY
fZ:
	m.StepsLeft = b - 1
	rX = Fn7668(m, aw, 5, 25250751, 3377)
	a = m.M
	b = m.StepsLeft
	rY = m.G1
	if rY == 1 {
		cA = bo
		cB = aw
		cC = 0
		goto c
	}
	em = rX
	goto f0
f1:
	*(*int32)(unsafe.Add(a, uint32(bo))) = em
	goto f2
f4:
	br = bo
	goto f5
f6:
	m.StepsLeft = b - 1
	r2 = Fn9626(m, cx, br)
	a = m.M
	b = m.StepsLeft
	iL = 1
	r3 = m.G1
	if r3 == iL {
		cA = br
		cB = cx
		cC = iL
		goto c
	}
	cy = r2
	goto f7
f8:
	if cy != 0 {
		en = cy
		goto gd
	}
	iM = *(*int32)(unsafe.Add(a, _consts[82]))
	r5 = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	if r5 != 0 {
		eo = iM
		goto gf
	}
	cz = iM
	goto f9
ga:
	m.StepsLeft = b - 1
	Fn5082(m, cz, 25258118, 0)
	a = m.M
	b = m.StepsLeft
	r7 = m.G1
	if r7 == 1 {
		cA = br
		cB = cz
		cC = 2
		goto c
	}
	goto gb
gc:
	base.Wasm_trap_unreachable()
	for {
	}
ge:
	m.G0 = bq + 16
	iN = en
	goto E
gg:
	m.StepsLeft = b - 1
	Fn5082(m, eo, 25221088, 0)
	a = m.M
	b = m.StepsLeft
	sb = m.G1
	if sb == 1 {
		cA = br
		cB = eo
		cC = 3
		goto c
	}
	goto gh
gi:
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	iQ = cD + 4
	sp = *(*int32)(unsafe.Add(a, uint32(iQ)))
	ay = ag
	eA = iQ
	B = sp
	H = ah
	I = cD
	goto j
bn:
	eu = 25404565
	cE = c + 76
	goto bo
bp:
	cF = 0
	ss = m.G1
	if ss == 2 {
		goto gj
	}
	bs = cE
	iT = cF
	iU = cF
gk:
	sA = m.G1
	if sA == 2 {
		goto gl
	}
	bt = cF
gm:
	sH = m.G1
	if sH == 0 {
		goto gn
	}
	ax = iT
	iX = cF
	bu = iU
gp:
	sJ = m.G1
	if sJ == 0 {
		goto gq
	}
gr:
	sL = m.G1
	iY = 0
	if base.B2i32(sL == iY)|base.B2i32(bt == iY) != 0 {
		goto gs
	}
	ew = ax
gt:
	sO = m.G1
	if sO == 0 {
		goto gu
	}
gv:
	cG = ew
gw:
	sP = m.G1
	if sP != 0 {
		goto gx
	}
	bv = bu + 12
gy:
	sQ = m.G1
	if base.B2i32(sQ == 0)|base.B2i32(bt == 1) != 0 {
		goto gz
	}
	cH = cG
gA:
	sT = m.G1
	if sT == 0 {
		goto gB
	}
	cI = cH
gC:
	sV = m.G1
	if base.B2i32(sV == 0)|base.B2i32(bt == 2) != 0 {
		goto gD
	}
gE:
	sX = m.G1
	if sX == 0 {
		goto gF
	}
	ex = cI
gG:
	sY = m.G1
	if sY == 0 {
		goto gH
	}
	ey = ex
gI:
	sZ = m.G1
	if base.B2i32(sZ == 0)|base.B2i32(bt == 3) != 0 {
		goto gJ
	}
gK:
	s1 = m.G1
	if s1 == 0 {
		goto gL
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	tb = m.G1
	if tb == 1 {
		f = y
		g = z
		h = d
		i = eu
		j = c
		k = cE
		l = er
		n = u
		o = A
		p = es
		q = et
		r = v
		s = w
		t = 14
		goto a
	}
	i2 = i1
	goto bq
gj:
	st = m.G2
	su = m.G2
	sv = *(*int32)(unsafe.Add(a, uint32(su)))
	*(*int32)(unsafe.Add(a, uint32(st))) = sv - 12
	sw = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(sw)))
	sx = *(*int32)(unsafe.Add(a, uint32(ev)))
	sy = *(*int32)(unsafe.Add(a, uint32(ev)+4))
	sz = *(*int32)(unsafe.Add(a, uint32(ev)+8))
	bs = sx
	iT = sy
	iU = sz
	goto gk
d:
	s2 = m.G2
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)))
	*(*int32)(unsafe.Add(a, uint32(s3))) = cL
	s4 = m.G2
	s5 = m.G2
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)))
	*(*int32)(unsafe.Add(a, uint32(s4))) = s6 + 4
	s7 = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(s7)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = cJ
	*(*int32)(unsafe.Add(a, uint32(ez)+4)) = cK
	*(*int32)(unsafe.Add(a, uint32(ez)+8)) = bu
	s8 = m.G2
	s9 = m.G2
	ta = *(*int32)(unsafe.Add(a, uint32(s9)))
	*(*int32)(unsafe.Add(a, uint32(s8))) = ta + 12
	i1 = 0
	goto G
gl:
	sB = m.G2
	sC = m.G2
	sD = *(*int32)(unsafe.Add(a, uint32(sC)))
	*(*int32)(unsafe.Add(a, uint32(sB))) = sD - 4
	sE = m.G2
	sF = *(*int32)(unsafe.Add(a, uint32(sE)))
	sG = *(*int32)(unsafe.Add(a, uint32(sF)))
	bt = sG
	goto gm
gn:
	sI = m.G0
	iV = sI - 16
	m.G0 = iV
	iW = *(*int32)(unsafe.Add(a, uint32(bs)))
	ax = iW
	iX = base.B2i32(iW == 0)
	bu = iV
	goto gp
gq:
	if iX != 0 {
		goto H
	}
	if ax&3 != 0 {
		goto H
	}
	sK = *(*int32)(unsafe.Add(a, uint32(ax)))
	if sK&31 == 5 {
		cG = ax
		goto gw
	}
H:
	goto gr
gs:
	m.StepsLeft = b - 1
	sM = Fn7668(m, ax, 5, 25250751, 3377)
	a = m.M
	b = m.StepsLeft
	sN = m.G1
	if sN == 1 {
		cJ = bs
		cK = ax
		cL = 0
		goto d
	}
	ew = sM
	goto gt
gu:
	*(*int32)(unsafe.Add(a, uint32(bs))) = ew
	goto gv
gx:
	bv = bs
	goto gy
gz:
	m.StepsLeft = b - 1
	sR = Fn9626(m, cG, bv)
	a = m.M
	b = m.StepsLeft
	iZ = 1
	sS = m.G1
	if sS == iZ {
		cJ = bv
		cK = cG
		cL = iZ
		goto d
	}
	cH = sR
	goto gA
gB:
	if cH != 0 {
		ex = cH
		goto gG
	}
	i0 = *(*int32)(unsafe.Add(a, _consts[82]))
	sU = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	if sU != 0 {
		ey = i0
		goto gI
	}
	cI = i0
	goto gC
gD:
	m.StepsLeft = b - 1
	Fn5082(m, cI, 25258118, 0)
	a = m.M
	b = m.StepsLeft
	sW = m.G1
	if sW == 1 {
		cJ = bv
		cK = cI
		cL = 2
		goto d
	}
	goto gE
gF:
	base.Wasm_trap_unreachable()
	for {
	}
gH:
	m.G0 = bu + 16
	i1 = ex
	goto G
gJ:
	m.StepsLeft = b - 1
	Fn5082(m, ey, 25221088, 0)
	a = m.M
	b = m.StepsLeft
	s0 = m.G1
	if s0 == 1 {
		cJ = bv
		cK = ey
		cL = 3
		goto d
	}
	goto gK
gL:
	base.Wasm_trap_unreachable()
	for {
	}
br:
	td = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	te = *(*int32)(unsafe.Add(a, uint32(y)+60))
	E = te
	ai = td
	goto bs
bt:
	i3 = tf
	goto bu
bv:
	tg = m.G1
	if base.B2i32(tg == 0)|base.B2i32(e == 15) != 0 {
		goto gM
	}
	cM = ay
gN:
	tj = m.G1
	if tj == 0 {
		goto gO
	}
	bw = cM
gP:
	tk = m.G1
	if base.B2i32(tk == 0)|base.B2i32(e == 16) != 0 {
		goto gQ
	}
	cP = y
gR:
	tW = m.G1
	if tW == 0 {
		goto gS
	}
	bz = z
gT:
	tY = m.G1
	if base.B2i32(tY == 0)|base.B2i32(e == 17) != 0 {
		goto gU
	}
	cT = cP
gV:
	uz = m.G1
	if base.B2i32(uz == 0)|base.B2i32(e == 18) != 0 {
		goto gW
	}
gX:
	u2 = m.G1
	if u2 == 0 {
		goto gY
	}
	aj = cT
	bB = bz
	aP = bw
	goto bw
gM:
	m.StepsLeft = b - 1
	th = Fn10504(m, y, ay, B, E)
	a = m.M
	b = m.StepsLeft
	ti = m.G1
	if ti == 1 {
		f = y
		g = z
		h = d
		i = ay
		j = c
		k = E
		l = B
		n = u
		o = ai
		p = H
		q = I
		r = v
		s = w
		t = 15
		goto a
	}
	cM = th
	goto gN
gO:
	i4 = base.B2i32(cM != -1)
	if cM != -1 {
		eP = y
		eQ = z
		eR = i4
		eS = E
		eT = B
		eU = ai
		eV = v
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	bw = i4
	goto gP
gQ:
	cN = 0
	tl = m.G1
	if tl == 2 {
		goto gZ
	}
	eB = 25207736
	cO = c
	i5 = cN
	eC = cN
	i6 = cN
g0:
	tv = m.G1
	if tv == 2 {
		goto g1
	}
	eD = cN
g2:
	tC = m.G1
	if tC == 0 {
		goto g3
	}
	eF = i5
	eG = i6
g4:
	tD = m.G1
	i8 = 0
	if base.B2i32(tD == i8)|base.B2i32(eD == i8) != 0 {
		goto g5
	}
	aO = eF
g6:
	tG = m.G1
	if tG == 0 {
		goto g7
	}
	eH = eC
g8:
	tJ = m.G1
	if base.B2i32(tJ == 0)|base.B2i32(eD == 1) != 0 {
		goto g9
	}
ha:
	tL = m.G1
	if tL == 0 {
		goto hb
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	tV = m.G1
	if tV == 1 {
		f = y
		g = z
		h = d
		i = bw
		j = c
		k = E
		l = B
		n = u
		o = ai
		p = H
		q = I
		r = v
		s = w
		t = 16
		goto a
	}
	cP = jf
	goto gR
gZ:
	tm = m.G2
	tn = m.G2
	to = *(*int32)(unsafe.Add(a, uint32(tn)))
	*(*int32)(unsafe.Add(a, uint32(tm))) = to - 20
	tp = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(tp)))
	tq = *(*int32)(unsafe.Add(a, uint32(bx)))
	tr = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	ts = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	tt = *(*int32)(unsafe.Add(a, uint32(bx)+16))
	tu = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	eB = tq
	cO = tu
	i5 = tr
	eC = ts
	i6 = tt
	goto g0
J:
	tM = m.G2
	tN = *(*int32)(unsafe.Add(a, uint32(tM)))
	*(*int32)(unsafe.Add(a, uint32(tN))) = je
	tO = m.G2
	tP = m.G2
	tQ = *(*int32)(unsafe.Add(a, uint32(tP)))
	*(*int32)(unsafe.Add(a, uint32(tO))) = tQ + 4
	tR = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(tR)))
	*(*int32)(unsafe.Add(a, uint32(by))) = eB
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = cO
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = jc
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = jd
	*(*int32)(unsafe.Add(a, uint32(by)+16)) = eG
	tS = m.G2
	tT = m.G2
	tU = *(*int32)(unsafe.Add(a, uint32(tT)))
	*(*int32)(unsafe.Add(a, uint32(tS))) = tU + 20
	jf = 0
	goto I
g1:
	tw = m.G2
	tx = m.G2
	ty = *(*int32)(unsafe.Add(a, uint32(tx)))
	*(*int32)(unsafe.Add(a, uint32(tw))) = ty - 4
	tz = m.G2
	tA = *(*int32)(unsafe.Add(a, uint32(tz)))
	tB = *(*int32)(unsafe.Add(a, uint32(tA)))
	eD = tB
	goto g2
g3:
	i7 = m.G0
	eE = i7 - 16
	m.G0 = eE
	*(*int32)(unsafe.Add(a, uint32(eE)+12)) = cO
	eF = i7
	eG = eE
	goto g4
g5:
	m.StepsLeft = b - 1
	tE = Fn9559(m, 120)
	a = m.M
	b = m.StepsLeft
	tF = m.G1
	if tF == 1 {
		jc = eF
		jd = eC
		je = 0
		goto J
	}
	aO = tE
	goto g6
g7:
	i9 = aO + 16
	tH = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+1)))
	if tH&32 != 0 {
		goto hc
	}
	ja = i9
hd:
	eH = ja
	goto g8
hc:
	tI = *(*int32)(unsafe.Add(a, uint32(i9)))
	ja = tI
	goto hd
g9:
	m.StepsLeft = b - 1
	Fn9410(m, aO, eH, eB, cO)
	a = m.M
	b = m.StepsLeft
	jb = 1
	tK = m.G1
	if tK == jb {
		jc = aO
		jd = eH
		je = jb
		goto J
	}
	goto ha
hb:
	m.G0 = eG + 16
	jf = aO
	goto I
gS:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = c + 72
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = c + 68
	tX = *(*int32)(unsafe.Add(a, _consts[82]))
	bz = tX
	goto gT
gU:
	jg = 0
	tZ = m.G1
	if tZ == 2 {
		goto he
	}
	eJ = bz
	eK = cP
	jh = jg
hf:
	t7 = m.G1
	if t7 == 2 {
		goto hg
	}
	eL = jg
hh:
	ue = m.G1
	if ue == 0 {
		goto hi
	}
	cQ = eK
	cR = jh
hj:
	uh = m.G1
	ji = 0
	if base.B2i32(uh == ji)|base.B2i32(eL == ji) != 0 {
		goto hk
	}
	jj = cQ
hl:
	uk = m.G1
	if uk != 0 {
		goto hm
	}
	cS = cR + 8
hn:
	ul = m.G1
	if base.B2i32(ul == 0)|base.B2i32(eL == 1) != 0 {
		goto ho
	}
	jk = cS
hp:
	uo = m.G1
	if uo == 0 {
		goto hq
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	uy = m.G1
	if uy == 1 {
		f = cP
		g = bz
		h = d
		i = bw
		j = c
		k = E
		l = B
		n = u
		o = ai
		p = H
		q = I
		r = v
		s = w
		t = 17
		goto a
	}
	cT = jn
	goto gV
he:
	t0 = m.G2
	t1 = m.G2
	t2 = *(*int32)(unsafe.Add(a, uint32(t1)))
	*(*int32)(unsafe.Add(a, uint32(t0))) = t2 - 12
	t3 = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(t3)))
	t4 = *(*int32)(unsafe.Add(a, uint32(eI)))
	t5 = *(*int32)(unsafe.Add(a, uint32(eI)+8))
	t6 = *(*int32)(unsafe.Add(a, uint32(eI)+4))
	eJ = t4
	eK = t6
	jh = t5
	goto hf
L:
	up = m.G2
	uq = *(*int32)(unsafe.Add(a, uint32(up)))
	*(*int32)(unsafe.Add(a, uint32(uq))) = jm
	ur = m.G2
	us = m.G2
	ut = *(*int32)(unsafe.Add(a, uint32(us)))
	*(*int32)(unsafe.Add(a, uint32(ur))) = ut + 4
	uu = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(uu)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eJ
	*(*int32)(unsafe.Add(a, uint32(eN)+4)) = jl
	*(*int32)(unsafe.Add(a, uint32(eN)+8)) = cR
	uv = m.G2
	uw = m.G2
	ux = *(*int32)(unsafe.Add(a, uint32(uw)))
	*(*int32)(unsafe.Add(a, uint32(uv))) = ux + 12
	jn = 0
	goto K
hg:
	t8 = m.G2
	t9 = m.G2
	ua = *(*int32)(unsafe.Add(a, uint32(t9)))
	*(*int32)(unsafe.Add(a, uint32(t8))) = ua - 4
	ub = m.G2
	uc = *(*int32)(unsafe.Add(a, uint32(ub)))
	ud = *(*int32)(unsafe.Add(a, uint32(uc)))
	eL = ud
	goto hh
hi:
	uf = m.G0
	bA = uf - 16
	m.G0 = bA
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = eK
	m.StepsLeft = b - 1
	ug = Fn11141(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = ug
	cQ = bA + 8
	cR = bA
	goto hj
hk:
	m.StepsLeft = b - 1
	ui = Fn9616(m, cQ)
	a = m.M
	b = m.StepsLeft
	uj = m.G1
	if uj == 1 {
		jl = cQ
		jm = 0
		goto L
	}
	jj = ui
	goto hl
hm:
	cS = jj
	goto hn
ho:
	eM = 1
	m.StepsLeft = b - 1
	um = Fn7659(m, eM, cS, eJ)
	a = m.M
	b = m.StepsLeft
	un = m.G1
	if un == eM {
		jl = cS
		jm = eM
		goto L
	}
	jk = um
	goto hp
hq:
	m.G0 = cR + 16
	jn = jk
	goto K
gW:
	uA = m.G1
	if uA == 2 {
		goto hr
	}
	eO = cT
hs:
	uH = m.G1
	uI = m.G1
	if uI == 2 {
		goto ht
	}
	jo = 0
hu:
	if base.B2i32(uH == 0)|base.B2i32(jo == 0) != 0 {
		goto hv
	}
hw:
	uQ = m.G1
	if uQ == 0 {
		goto hx
	}
hy:
	u1 = m.G1
	if u1 == 1 {
		f = cT
		g = bz
		h = d
		i = bw
		j = c
		k = E
		l = B
		n = u
		o = ai
		p = H
		q = I
		r = v
		s = w
		t = 18
		goto a
	}
	goto gX
hr:
	uB = m.G2
	uC = m.G2
	uD = *(*int32)(unsafe.Add(a, uint32(uC)))
	*(*int32)(unsafe.Add(a, uint32(uB))) = uD - 4
	uE = m.G2
	uF = *(*int32)(unsafe.Add(a, uint32(uE)))
	uG = *(*int32)(unsafe.Add(a, uint32(uF)))
	eO = uG
	goto hs
hz:
	uR = m.G2
	uS = *(*int32)(unsafe.Add(a, uint32(uR)))
	*(*int32)(unsafe.Add(a, uint32(uS))) = 0
	uT = m.G2
	uU = m.G2
	uV = *(*int32)(unsafe.Add(a, uint32(uU)))
	jp = 4
	*(*int32)(unsafe.Add(a, uint32(uT))) = uV + jp
	uW = m.G2
	uX = *(*int32)(unsafe.Add(a, uint32(uW)))
	*(*int32)(unsafe.Add(a, uint32(uX))) = eO
	uY = m.G2
	uZ = m.G2
	u0 = *(*int32)(unsafe.Add(a, uint32(uZ)))
	*(*int32)(unsafe.Add(a, uint32(uY))) = u0 + jp
	goto hy
ht:
	uJ = m.G2
	uK = m.G2
	uL = *(*int32)(unsafe.Add(a, uint32(uK)))
	*(*int32)(unsafe.Add(a, uint32(uJ))) = uL - 4
	uM = m.G2
	uN = *(*int32)(unsafe.Add(a, uint32(uM)))
	uO = *(*int32)(unsafe.Add(a, uint32(uN)))
	jo = uO
	goto hu
hv:
	m.StepsLeft = b - 1
	Fn5280(m, eO, 6, 10)
	a = m.M
	b = m.StepsLeft
	uP = m.G1
	if uP == 1 {
		goto hz
	}
	goto hw
hx:
	base.Wasm_trap_unreachable()
	for {
	}
gY:
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aj
	cU = c + 56
	goto by
bz:
	m.StepsLeft = b - 1
	u5 = Fn10502(m, aP, B, 4951, cU)
	a = m.M
	b = m.StepsLeft
	u6 = m.G1
	if u6 == 1 {
		f = aj
		g = bB
		h = d
		i = aP
		j = c
		k = E
		l = B
		n = u
		o = cU
		p = H
		q = I
		r = v
		s = w
		t = 19
		goto a
	}
	cV = u5
	goto bA
bB:
	if cV == -1 {
		fY = aj
		dv = bB
		aC = aP
		a4 = E
		aD = B
		a5 = u
		a6 = cV
		a7 = H
		a8 = I
		a9 = v
		ba = w
		goto l
	}
	jq = *(*int32)(unsafe.Add(a, uint32(c)+64))
	jr = base.B2i32(jq == -1)
	if jq == -1 {
		fY = aj
		dv = bB
		aC = aP
		a4 = E
		aD = B
		a5 = u
		a6 = jr
		a7 = H
		a8 = I
		a9 = v
		ba = w
		goto l
	}
	js = *(*int32)(unsafe.Add(a, uint32(aj)+48))
	jt = 0
	ju = base.B2i32(v == jt)
	if ju == jt {
		goto hA
	}
hB:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = I
	vb = *(*int32)(unsafe.Add(a, uint32(aj)+60))
	jv = 24
	jw = vb * jv
	vc = *(*int32)(unsafe.Add(a, uint32(jw+js-jv)))
	vd = *(*int32)(unsafe.Add(a, uint32(vc)))
	jx = *(*int32)(unsafe.Add(a, uint32(vd+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = jx
	jy = jx
	jz = jw
	jA = ju
	jB = jr
	jC = 0
	goto bC
hA:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = H
	u8 = *(*int32)(unsafe.Add(a, uint32(E*24+js)))
	u9 = *(*int32)(unsafe.Add(a, uint32(u8)))
	va = *(*int32)(unsafe.Add(a, uint32(u9)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = va
	goto hB
bE:
	y = eP
	z = eQ + 1
	hs = eR
	ht = eS
	bg = eT
	A = eU
	ae = H
	G = I
	v = eV
	goto aB
bG:
	if cW == 0 {
		goto hC
	}
	jF = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = jF
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = jF
	cX = 25404565
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cX
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = cX
	e1 = cX
	e2 = cX
hD:
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = e2
	*(*int32)(unsafe.Add(a, uint32(bC)+8)) = e1
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 2
	aB = bC
	kq = e2
	bH = e1
	kr = eW
	dh = eX
	di = u
	dj = eY
	dk = eZ
	dl = e0
	dm = cW
	dn = w
	goto b8
hC:
	vg = *(*int32)(unsafe.Add(a, uint32(c)+48))
	vh = *(*int32)(unsafe.Add(a, uint32(c)+44))
	e1 = vg
	e2 = vh
	goto hD
bH:
	aR = c + 76
	aS = c + 72
	U = c + 44
	ak = c + 48
	V = c + 40
	W = c + 36
	X = c + 68
	Y = c + 56
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn10571(m, aQ, az, aR, aS, ak, U, V, W, X, Y)
	a = m.M
	b = m.StepsLeft
	vk = m.G1
	if vk == 1 {
		f = aQ
		g = az
		h = d
		i = aR
		j = c
		k = aS
		l = U
		n = ak
		o = T
		p = V
		q = W
		r = X
		s = Y
		t = 20
		goto a
	}
	goto bK
bL:
	cY = 0
	vm = m.G1
	if vm == 2 {
		goto hE
	}
	al = d
	aT = 27873168
	bD = cY
	jG = cY
hF:
	vv = m.G1
	if vv == 2 {
		goto hG
	}
	fb = cY
hH:
	vC = m.G1
	if vC != 0 {
		goto hI
	}
	aU = base.B2i32(al == 0)
hJ:
	vD = m.G1
	if vD == 0 {
		goto hK
	}
	jJ = cY
	c0 = bD
	c1 = aU
hL:
	vF = m.G1
	if vF == 0 {
		goto hM
	}
hN:
	vG = m.G1
	jL = 0
	if base.B2i32(vG == jL)|base.B2i32(fb == jL) != 0 {
		goto hO
	}
hP:
	vI = m.G1
	if vI == 0 {
		goto hQ
	}
hR:
	vJ = m.G1
	if vJ == 0 {
		goto hS
	}
	c2 = c0
	c3 = c1
h:
	vL = m.G1
	if vL == 0 {
		goto hT
	}
	fd = aT
hU:
	vN = m.G1
	if base.B2i32(vN == 0)|base.B2i32(fb == 1) != 0 {
		goto hV
	}
hW:
	vP = m.G1
	if vP == 0 {
		goto hX
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	vZ = m.G1
	if vZ == 1 {
		f = aQ
		g = az
		h = d
		i = aR
		j = c
		k = aS
		l = U
		n = ak
		o = T
		p = V
		q = W
		r = X
		s = Y
		t = 21
		goto a
	}
	c5 = jT
	goto bM
hE:
	vn = m.G2
	vo = m.G2
	vp = *(*int32)(unsafe.Add(a, uint32(vo)))
	*(*int32)(unsafe.Add(a, uint32(vn))) = vp - 16
	vq = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(vq)))
	vr = *(*int32)(unsafe.Add(a, uint32(cZ)))
	vs = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	vt = *(*int32)(unsafe.Add(a, uint32(cZ)+8))
	vu = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	al = vr
	aT = vs
	bD = vu
	jG = vt
	goto hF
N:
	vQ = m.G2
	vR = *(*int32)(unsafe.Add(a, uint32(vQ)))
	*(*int32)(unsafe.Add(a, uint32(vR))) = jS
	vS = m.G2
	vT = m.G2
	vU = *(*int32)(unsafe.Add(a, uint32(vT)))
	*(*int32)(unsafe.Add(a, uint32(vS))) = vU + 4
	vV = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(vV)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = al
	*(*int32)(unsafe.Add(a, uint32(c4)+4)) = jP
	*(*int32)(unsafe.Add(a, uint32(c4)+8)) = jR
	*(*int32)(unsafe.Add(a, uint32(c4)+12)) = jQ
	vW = m.G2
	vX = m.G2
	vY = *(*int32)(unsafe.Add(a, uint32(vX)))
	*(*int32)(unsafe.Add(a, uint32(vW))) = vY + 16
	jT = 0
	goto M
hG:
	vw = m.G2
	vx = m.G2
	vy = *(*int32)(unsafe.Add(a, uint32(vx)))
	*(*int32)(unsafe.Add(a, uint32(vw))) = vy - 4
	vz = m.G2
	vA = *(*int32)(unsafe.Add(a, uint32(vz)))
	vB = *(*int32)(unsafe.Add(a, uint32(vA)))
	fb = vB
	goto hH
hI:
	aU = jG
	goto hJ
hK:
	if aU != 0 {
		c2 = bD
		c3 = aU
		goto h
	}
	if al&3 != 0 {
		c2 = bD
		c3 = aU
		goto h
	}
	vE = *(*int32)(unsafe.Add(a, uint32(al)))
	if vE&31 != 12 {
		c2 = bD
		c3 = aU
		goto h
	}
	jH = *(*int32)(unsafe.Add(a, uint32(al+16)))
	jI = jH & -2
	jJ = jI
	c0 = jH
	c1 = jI
	goto hL
hM:
	fc = jJ
hY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aT == fc {
		goto hR
	}
	jK = *(*int32)(unsafe.Add(a, uint32(fc+52)))
	if jK != 0 {
		fc = jK
		goto hY
	}
	goto hN
hO:
	m.StepsLeft = b - 1
	Fn5122(m, c1, aT)
	a = m.M
	b = m.StepsLeft
	vH = m.G1
	if vH == 1 {
		jP = aT
		jQ = c0
		jR = c1
		jS = 0
		goto N
	}
	goto hP
hQ:
	base.Wasm_trap_unreachable()
	for {
	}
hS:
	jM = al + 20
	if c0&1 != 0 {
		goto hZ
	}
	vK = *(*int32)(unsafe.Add(a, uint32(jM)))
	jN = vK
h0:
	jT = jN
	goto M
hZ:
	jN = jM
	goto h0
hT:
	vM = *(*int32)(unsafe.Add(a, uint32(aT)))
	fd = vM
	goto hU
hV:
	m.StepsLeft = b - 1
	Fn5123(m, al, fd)
	a = m.M
	b = m.StepsLeft
	jO = 1
	vO = m.G1
	if vO == jO {
		jP = fd
		jQ = c2
		jR = c3
		jS = jO
		goto N
	}
	goto hW
hX:
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	if c5 != 0 {
		k1 = c5
		gd = az
		ge = aR
		gf = aS
		gg = U
		gh = ak
		gi = T
		gj = V
		gk = W
		gl = X
		gm = Y
		goto cW
	}
	v1 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	v2 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	v3 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	v4 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	c6 = v4
	aV = v2
	am = v1
	an = v3
	goto bO
bP:
	m.StepsLeft = b - 1
	v6 = Fn10528(m, am, aV, an, c6)
	a = m.M
	b = m.StepsLeft
	v7 = m.G1
	if v7 == 1 {
		f = c6
		g = aV
		h = d
		i = am
		j = c
		k = an
		l = U
		n = ak
		o = T
		p = V
		q = W
		r = X
		s = Y
		t = 22
		goto a
	}
	aA = v6
	goto bQ
bR:
	c7 = 0
	v9 = m.G1
	if v9 == 2 {
		goto h1
	}
	ao = d
	aW = 27873168
	bE = c7
	jU = c7
h2:
	wi = m.G1
	if wi == 2 {
		goto h3
	}
	fe = c7
h4:
	wp = m.G1
	if wp != 0 {
		goto h5
	}
	aX = base.B2i32(ao == 0)
h6:
	wq = m.G1
	if wq == 0 {
		goto h7
	}
	jX = c7
	c9 = bE
	da = aX
h8:
	ws = m.G1
	if ws == 0 {
		goto h9
	}
ia:
	wt = m.G1
	jZ = 0
	if base.B2i32(wt == jZ)|base.B2i32(fe == jZ) != 0 {
		goto ib
	}
ic:
	wv = m.G1
	if wv == 0 {
		goto id
	}
ie:
	ww = m.G1
	if ww == 0 {
		goto ig
	}
	db = c9
	dc = da
i:
	wy = m.G1
	if wy == 0 {
		goto ih
	}
	fg = aW
ii:
	wA = m.G1
	if base.B2i32(wA == 0)|base.B2i32(fe == 1) != 0 {
		goto ij
	}
ik:
	wC = m.G1
	if wC == 0 {
		goto il
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	wM = m.G1
	if wM == 1 {
		f = aA
		g = aV
		h = d
		i = am
		j = c
		k = an
		l = U
		n = ak
		o = T
		p = V
		q = W
		r = X
		s = Y
		t = 23
		goto a
	}
	fh = j7
	goto bS
h1:
	wa = m.G2
	wb = m.G2
	wc = *(*int32)(unsafe.Add(a, uint32(wb)))
	*(*int32)(unsafe.Add(a, uint32(wa))) = wc - 16
	wd = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(wd)))
	we = *(*int32)(unsafe.Add(a, uint32(c8)))
	wf = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	wg = *(*int32)(unsafe.Add(a, uint32(c8)+8))
	wh = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	ao = we
	aW = wf
	bE = wh
	jU = wg
	goto h2
P:
	wD = m.G2
	wE = *(*int32)(unsafe.Add(a, uint32(wD)))
	*(*int32)(unsafe.Add(a, uint32(wE))) = j6
	wF = m.G2
	wG = m.G2
	wH = *(*int32)(unsafe.Add(a, uint32(wG)))
	*(*int32)(unsafe.Add(a, uint32(wF))) = wH + 4
	wI = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(wI)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = ao
	*(*int32)(unsafe.Add(a, uint32(dd)+4)) = j3
	*(*int32)(unsafe.Add(a, uint32(dd)+8)) = j5
	*(*int32)(unsafe.Add(a, uint32(dd)+12)) = j4
	wJ = m.G2
	wK = m.G2
	wL = *(*int32)(unsafe.Add(a, uint32(wK)))
	*(*int32)(unsafe.Add(a, uint32(wJ))) = wL + 16
	j7 = 0
	goto O
h3:
	wj = m.G2
	wk = m.G2
	wl = *(*int32)(unsafe.Add(a, uint32(wk)))
	*(*int32)(unsafe.Add(a, uint32(wj))) = wl - 4
	wm = m.G2
	wn = *(*int32)(unsafe.Add(a, uint32(wm)))
	wo = *(*int32)(unsafe.Add(a, uint32(wn)))
	fe = wo
	goto h4
h5:
	aX = jU
	goto h6
h7:
	if aX != 0 {
		db = bE
		dc = aX
		goto i
	}
	if ao&3 != 0 {
		db = bE
		dc = aX
		goto i
	}
	wr = *(*int32)(unsafe.Add(a, uint32(ao)))
	if wr&31 != 12 {
		db = bE
		dc = aX
		goto i
	}
	jV = *(*int32)(unsafe.Add(a, uint32(ao+16)))
	jW = jV & -2
	jX = jW
	c9 = jV
	da = jW
	goto h8
h9:
	ff = jX
im:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aW == ff {
		goto ie
	}
	jY = *(*int32)(unsafe.Add(a, uint32(ff+52)))
	if jY != 0 {
		ff = jY
		goto im
	}
	goto ia
ib:
	m.StepsLeft = b - 1
	Fn5122(m, da, aW)
	a = m.M
	b = m.StepsLeft
	wu = m.G1
	if wu == 1 {
		j3 = aW
		j4 = c9
		j5 = da
		j6 = 0
		goto P
	}
	goto ic
id:
	base.Wasm_trap_unreachable()
	for {
	}
ig:
	j0 = ao + 20
	if c9&1 != 0 {
		goto in
	}
	wx = *(*int32)(unsafe.Add(a, uint32(j0)))
	j1 = wx
io:
	j7 = j1
	goto O
in:
	j1 = j0
	goto io
ih:
	wz = *(*int32)(unsafe.Add(a, uint32(aW)))
	fg = wz
	goto ii
ij:
	m.StepsLeft = b - 1
	Fn5123(m, ao, fg)
	a = m.M
	b = m.StepsLeft
	j2 = 1
	wB = m.G1
	if wB == j2 {
		j3 = fg
		j4 = db
		j5 = dc
		j6 = j2
		goto P
	}
	goto ik
il:
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	aY = fh
	goto bU
bV:
	if aY != 0 {
		dg = aA
		fo = aV
		goto b6
	}
	bF = base.B2i32(aA == 0)
	goto bW
bX:
	j8 = wP
	goto bY
bZ:
	wQ = m.G1
	if base.B2i32(wQ == 0)|base.B2i32(e == 24) != 0 {
		goto ip
	}
iq:
	goto b0
ip:
	aZ = 0
	wR = m.G1
	if wR == 2 {
		goto ir
	}
	J = aA
	j9 = aZ
	fi = aZ
	ka = aZ
	kb = aZ
	kc = aZ
is:
	w2 = m.G1
	if w2 == 2 {
		goto it
	}
	kd = aZ
iu:
	w9 = m.G1
	if w9 == 0 {
		goto iv
	}
	fj = j9
	kh = fi
	fk = kc
iw:
	xd = m.G1
	if xd == 0 {
		goto ix
	}
	ki = fj
	kj = kh
	de = kb
iy:
	bG = ki
	fl = kj
	kk = ka
iz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xe = m.G1
	if xe == 0 {
		goto iA
	}
	fm = kk
iB:
	xh = m.G1
	kl = 0
	if base.B2i32(xh == kl)|base.B2i32(kd == kl) != 0 {
		goto iC
	}
iD:
	xj = m.G1
	if xj == 0 {
		goto iE
	}
Q:
	xn = m.G1
	if xn == 0 {
		goto iF
	}
R:
	xA = m.G1
	if xA == 1 {
		f = aA
		g = bF
		h = d
		i = am
		j = c
		k = an
		l = U
		n = aY
		o = T
		p = V
		q = W
		r = X
		s = Y
		t = 24
		goto a
	}
	goto iq
ir:
	wS = m.G2
	wT = m.G2
	wU = *(*int32)(unsafe.Add(a, uint32(wT)))
	*(*int32)(unsafe.Add(a, uint32(wS))) = wU - 24
	wV = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(wV)))
	wW = *(*int32)(unsafe.Add(a, uint32(a0)))
	wX = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	wY = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	wZ = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	w0 = *(*int32)(unsafe.Add(a, uint32(a0)+20))
	w1 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	J = wW
	j9 = w1
	fi = wX
	ka = wY
	kb = wZ
	kc = w0
	goto is
iG:
	xr = m.G2
	xs = *(*int32)(unsafe.Add(a, uint32(xr)))
	*(*int32)(unsafe.Add(a, uint32(xs))) = 0
	xt = m.G2
	xu = m.G2
	xv = *(*int32)(unsafe.Add(a, uint32(xu)))
	*(*int32)(unsafe.Add(a, uint32(xt))) = xv + 4
	xw = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(xw)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = J
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = fl
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = fm
	*(*int32)(unsafe.Add(a, uint32(a1)+16)) = de
	*(*int32)(unsafe.Add(a, uint32(a1)+20)) = fk
	xx = m.G2
	xy = m.G2
	xz = *(*int32)(unsafe.Add(a, uint32(xy)))
	*(*int32)(unsafe.Add(a, uint32(xx))) = xz + 24
	goto R
it:
	w3 = m.G2
	w4 = m.G2
	w5 = *(*int32)(unsafe.Add(a, uint32(w4)))
	*(*int32)(unsafe.Add(a, uint32(w3))) = w5 - 4
	w6 = m.G2
	w7 = *(*int32)(unsafe.Add(a, uint32(w6)))
	w8 = *(*int32)(unsafe.Add(a, uint32(w7)))
	kd = w8
	goto iu
iv:
	xa = *(*int32)(unsafe.Add(a, uint32(J+52)))
	if xa != 0 {
		goto iH
	}
	kf = fi
iI:
	kg = J + 60
	xc = *(*int32)(unsafe.Add(a, uint32(kg)))
	fj = base.B2i32(xc <= 0)
	kh = kf
	fk = kg
	goto iw
iH:
	xb = *(*int32)(unsafe.Add(a, uint32(J+16)))
	ke = *(*int32)(unsafe.Add(a, uint32(J+24)))
	m.StepsLeft = b - 1
	Fn5846(m, xb, ke)
	a = m.M
	b = m.StepsLeft
	kf = ke
	goto iI
ix:
	if fj != 0 {
		goto Q
	}
	ki = 16
	kj = 0
	de = J + 48
	goto iy
iA:
	xf = *(*int32)(unsafe.Add(a, uint32(de)))
	xg = *(*int32)(unsafe.Add(a, uint32(xf+bG-16)))
	fm = xg
	goto iB
iC:
	m.StepsLeft = b - 1
	Fn10506(m, fm)
	a = m.M
	b = m.StepsLeft
	xi = m.G1
	if xi == 1 {
		goto iG
	}
	goto iD
iE:
	xk = *(*int32)(unsafe.Add(a, uint32(de)))
	km = xk + bG
	kn = *(*int32)(unsafe.Add(a, uint32(km-12)))
	xl = *(*int32)(unsafe.Add(a, uint32(km)))
	m.StepsLeft = b - 1
	Fn5846(m, kn, xl-kn)
	a = m.M
	b = m.StepsLeft
	fn = fl + 1
	ko = *(*int32)(unsafe.Add(a, uint32(fk)))
	xm = base.B2i32(fn < ko)
	if fn < ko {
		bG = bG + 24
		fl = fn
		kk = xm
		goto iz
	}
	goto Q
iF:
	xo = *(*int32)(unsafe.Add(a, uint32(J+44)))
	kp = *(*int32)(unsafe.Add(a, uint32(J+32)))
	m.StepsLeft = b - 1
	Fn5846(m, kp, xo-kp)
	a = m.M
	b = m.StepsLeft
	xp = *(*int32)(unsafe.Add(a, uint32(J+48)))
	xq = *(*int32)(unsafe.Add(a, uint32(J+56)))
	m.StepsLeft = b - 1
	Fn5846(m, xp, xq*24)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5846(m, J, 108)
	a = m.M
	b = m.StepsLeft
	goto R
b1:
	xC = *(*int32)(unsafe.Add(a, _consts[49]))
	df = xC
	goto b2
b3:
	m.StepsLeft = b - 1
	Fn5082(m, df, 25286156, 0)
	a = m.M
	b = m.StepsLeft
	xE = m.G1
	if xE == 1 {
		f = df
		g = bF
		h = d
		i = am
		j = c
		k = an
		l = U
		n = aY
		o = T
		p = V
		q = W
		r = X
		s = Y
		t = 25
		goto a
	}
	goto b4
b5:
	base.Wasm_trap_unreachable()
	for {
	}
b9:
	xI = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	xJ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	a2 = xJ
	a3 = xI
	goto ca
cb:
	xL = *(*int32)(unsafe.Add(a, uint32(c)+36))
	fs = a2
	ft = xL
	kC = a3
	goto cr
cc:
	ks = xM
	goto cd
ce:
	xN = m.G1
	if base.B2i32(xN == 0)|base.B2i32(e == 26) != 0 {
		goto iJ
	}
	do = a2
iK:
	xQ = m.G1
	if xQ != 0 {
		goto iL
	}
	kt = 0
	if do < kt {
		fp = kt
		goto S
	}
	ku = do & 16777215
	xR = *(*int32)(unsafe.Add(a, _consts[71]))
	if xR <= ku {
		fp = 0
		goto S
	}
	xS = *(*int32)(unsafe.Add(a, uint32(ku<<4)+uint32(_consts[72])))
	fp = xS
S:
	kv = fp
iM:
	fq = kv
	goto cf
iJ:
	m.StepsLeft = b - 1
	xO = Fn4624(m, bH)
	a = m.M
	b = m.StepsLeft
	xP = m.G1
	if xP == 1 {
		f = aB
		g = a2
		h = d
		i = bH
		j = c
		k = a3
		l = dh
		n = di
		o = dj
		p = dk
		q = dl
		r = dm
		s = dn
		t = 26
		goto a
	}
	do = xO
	goto iK
iL:
	kv = do
	goto iM
cg:
	xU = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dp = xU
	goto ch
ci:
	if dp != 0 {
		kz = dp
		goto co
	}
	xW = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dq = xW
	goto cj
ck:
	m.StepsLeft = b - 1
	xY = Fn4624(m, dq)
	a = m.M
	b = m.StepsLeft
	xZ = m.G1
	if xZ == 1 {
		f = aB
		g = fq
		h = d
		i = dq
		j = c
		k = a3
		l = dh
		n = di
		o = dj
		p = dk
		q = dl
		r = dm
		s = dn
		t = 27
		goto a
	}
	dr = xY
	goto cl
cm:
	kw = 0
	if dr < kw {
		fr = kw
		goto T
	}
	kx = dr & 16777215
	x1 = *(*int32)(unsafe.Add(a, _consts[71]))
	if x1 <= kx {
		fr = 0
		goto T
	}
	x2 = *(*int32)(unsafe.Add(a, uint32(kx<<4)+uint32(_consts[72])))
	fr = x2
T:
	ky = fr
	goto cn
cp:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = c + 76
	kA = c + 72
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = kA
	x4 = *(*int32)(unsafe.Add(a, uint32(kA)))
	kB = x4
	goto cq
cs:
	*(*int32)(unsafe.Add(a, uint32(aB+104))) = ft
	*(*int32)(unsafe.Add(a, uint32(aB+100))) = fs
	*(*int32)(unsafe.Add(a, uint32(d+20))) = aB
	m.G0 = c + 80
	m.StepsLeft = b
	return d
cu:
	x7 = *(*int32)(unsafe.Add(a, _consts[49]))
	ds = x7
	goto cv
cw:
	m.StepsLeft = b - 1
	Fn5082(m, ds, 25286156, 0)
	a = m.M
	b = m.StepsLeft
	x9 = m.G1
	if x9 == 1 {
		f = ds
		g = fu
		h = d
		i = fv
		j = c
		k = fw
		l = fx
		n = fy
		o = fz
		p = fA
		q = fB
		r = fC
		s = fD
		t = 28
		goto a
	}
	goto cx
cy:
	base.Wasm_trap_unreachable()
	for {
	}
cA:
	yc = *(*int32)(unsafe.Add(a, _consts[49]))
	dt = yc
	goto cB
cC:
	m.StepsLeft = b - 1
	Fn5082(m, dt, 25286156, 0)
	a = m.M
	b = m.StepsLeft
	ye = m.G1
	if ye == 1 {
		f = dt
		g = fE
		h = d
		i = fF
		j = c
		k = fG
		l = fH
		n = fI
		o = fJ
		p = fK
		q = fL
		r = fM
		s = fN
		t = 29
		goto a
	}
	goto cD
cE:
	base.Wasm_trap_unreachable()
	for {
	}
cG:
	yh = *(*int32)(unsafe.Add(a, _consts[82]))
	du = yh
	goto cH
cI:
	m.StepsLeft = b - 1
	Fn5082(m, du, 25246456, 0)
	a = m.M
	b = m.StepsLeft
	yj = m.G1
	if yj == 1 {
		f = du
		g = fO
		h = d
		i = fP
		j = c
		k = fQ
		l = fR
		n = fS
		o = fT
		p = fU
		q = fV
		r = fW
		s = fX
		t = 30
		goto a
	}
	goto cJ
cK:
	base.Wasm_trap_unreachable()
	for {
	}
cL:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aC
	dw = c + 16
	goto cM
cN:
	dx = 0
	yn = m.G1
	if yn == 2 {
		goto iN
	}
	fZ = 25202654
	dy = dw
	kG = dx
	f0 = dx
	kH = dx
iO:
	yx = m.G1
	if yx == 2 {
		goto iP
	}
	f1 = dx
iQ:
	yE = m.G1
	if yE == 0 {
		goto iR
	}
	f3 = kG
	f4 = kH
iS:
	yF = m.G1
	kJ = 0
	if base.B2i32(yF == kJ)|base.B2i32(f1 == kJ) != 0 {
		goto iT
	}
	bb = f3
iU:
	yI = m.G1
	if yI == 0 {
		goto iV
	}
	f5 = f0
iW:
	yL = m.G1
	if base.B2i32(yL == 0)|base.B2i32(f1 == 1) != 0 {
		goto iX
	}
iY:
	yN = m.G1
	if yN == 0 {
		goto iZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	yX = m.G1
	if yX == 1 {
		f = dw
		g = dv
		h = d
		i = aC
		j = c
		k = a4
		l = aD
		n = a5
		o = a6
		p = a7
		q = a8
		r = a9
		s = ba
		t = 31
		goto a
	}
	dz = kQ
	goto cO
iN:
	yo = m.G2
	yp = m.G2
	yq = *(*int32)(unsafe.Add(a, uint32(yp)))
	*(*int32)(unsafe.Add(a, uint32(yo))) = yq - 20
	yr = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(yr)))
	ys = *(*int32)(unsafe.Add(a, uint32(bI)))
	yt = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	yu = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	yv = *(*int32)(unsafe.Add(a, uint32(bI)+16))
	yw = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	fZ = ys
	dy = yw
	kG = yt
	f0 = yu
	kH = yv
	goto iO
V:
	yO = m.G2
	yP = *(*int32)(unsafe.Add(a, uint32(yO)))
	*(*int32)(unsafe.Add(a, uint32(yP))) = kP
	yQ = m.G2
	yR = m.G2
	yS = *(*int32)(unsafe.Add(a, uint32(yR)))
	*(*int32)(unsafe.Add(a, uint32(yQ))) = yS + 4
	yT = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(yT)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = fZ
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = dy
	*(*int32)(unsafe.Add(a, uint32(bJ)+8)) = kN
	*(*int32)(unsafe.Add(a, uint32(bJ)+12)) = kO
	*(*int32)(unsafe.Add(a, uint32(bJ)+16)) = f4
	yU = m.G2
	yV = m.G2
	yW = *(*int32)(unsafe.Add(a, uint32(yV)))
	*(*int32)(unsafe.Add(a, uint32(yU))) = yW + 20
	kQ = 0
	goto U
iP:
	yy = m.G2
	yz = m.G2
	yA = *(*int32)(unsafe.Add(a, uint32(yz)))
	*(*int32)(unsafe.Add(a, uint32(yy))) = yA - 4
	yB = m.G2
	yC = *(*int32)(unsafe.Add(a, uint32(yB)))
	yD = *(*int32)(unsafe.Add(a, uint32(yC)))
	f1 = yD
	goto iQ
iR:
	kI = m.G0
	f2 = kI - 16
	m.G0 = f2
	*(*int32)(unsafe.Add(a, uint32(f2)+12)) = dy
	f3 = kI
	f4 = f2
	goto iS
iT:
	m.StepsLeft = b - 1
	yG = Fn9559(m, 120)
	a = m.M
	b = m.StepsLeft
	yH = m.G1
	if yH == 1 {
		kN = f3
		kO = f0
		kP = 0
		goto V
	}
	bb = yG
	goto iU
iV:
	kK = bb + 16
	yJ = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+1)))
	if yJ&32 != 0 {
		goto i0
	}
	kL = kK
i1:
	f5 = kL
	goto iW
i0:
	yK = *(*int32)(unsafe.Add(a, uint32(kK)))
	kL = yK
	goto i1
iX:
	m.StepsLeft = b - 1
	Fn9410(m, bb, f5, fZ, dy)
	a = m.M
	b = m.StepsLeft
	kM = 1
	yM = m.G1
	if yM == kM {
		kN = bb
		kO = f5
		kP = kM
		goto V
	}
	goto iY
iZ:
	m.G0 = f4 + 16
	kQ = bb
	goto U
cP:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = c + 72
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = c + 68
	yZ = *(*int32)(unsafe.Add(a, _consts[82]))
	bK = yZ
	goto cQ
cR:
	kR = 0
	y1 = m.G1
	if y1 == 2 {
		goto i2
	}
	f7 = bK
	f8 = dz
	kS = kR
i3:
	y9 = m.G1
	if y9 == 2 {
		goto i4
	}
	f9 = kR
i5:
	zg = m.G1
	if zg == 0 {
		goto i6
	}
	dA = f8
	dB = kS
i7:
	zj = m.G1
	kT = 0
	if base.B2i32(zj == kT)|base.B2i32(f9 == kT) != 0 {
		goto i8
	}
	kU = dA
i9:
	zm = m.G1
	if zm != 0 {
		goto ja
	}
	dC = dB + 8
jb:
	zn = m.G1
	if base.B2i32(zn == 0)|base.B2i32(f9 == 1) != 0 {
		goto jc
	}
	kV = dC
jd:
	zq = m.G1
	if zq == 0 {
		goto je
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	zA = m.G1
	if zA == 1 {
		f = dz
		g = bK
		h = d
		i = aC
		j = c
		k = a4
		l = aD
		n = a5
		o = a6
		p = a7
		q = a8
		r = a9
		s = ba
		t = 32
		goto a
	}
	dD = kY
	goto cS
i2:
	y2 = m.G2
	y3 = m.G2
	y4 = *(*int32)(unsafe.Add(a, uint32(y3)))
	*(*int32)(unsafe.Add(a, uint32(y2))) = y4 - 12
	y5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(y5)))
	y6 = *(*int32)(unsafe.Add(a, uint32(f6)))
	y7 = *(*int32)(unsafe.Add(a, uint32(f6)+8))
	y8 = *(*int32)(unsafe.Add(a, uint32(f6)+4))
	f7 = y6
	f8 = y8
	kS = y7
	goto i3
X:
	zr = m.G2
	zs = *(*int32)(unsafe.Add(a, uint32(zr)))
	*(*int32)(unsafe.Add(a, uint32(zs))) = kX
	zt = m.G2
	zu = m.G2
	zv = *(*int32)(unsafe.Add(a, uint32(zu)))
	*(*int32)(unsafe.Add(a, uint32(zt))) = zv + 4
	zw = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(zw)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = f7
	*(*int32)(unsafe.Add(a, uint32(gb)+4)) = kW
	*(*int32)(unsafe.Add(a, uint32(gb)+8)) = dB
	zx = m.G2
	zy = m.G2
	zz = *(*int32)(unsafe.Add(a, uint32(zy)))
	*(*int32)(unsafe.Add(a, uint32(zx))) = zz + 12
	kY = 0
	goto W
i4:
	za = m.G2
	zb = m.G2
	zc = *(*int32)(unsafe.Add(a, uint32(zb)))
	*(*int32)(unsafe.Add(a, uint32(za))) = zc - 4
	zd = m.G2
	ze = *(*int32)(unsafe.Add(a, uint32(zd)))
	zf = *(*int32)(unsafe.Add(a, uint32(ze)))
	f9 = zf
	goto i5
i6:
	zh = m.G0
	bL = zh - 16
	m.G0 = bL
	*(*int32)(unsafe.Add(a, uint32(bL)+8)) = f8
	m.StepsLeft = b - 1
	zi = Fn11141(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bL)+12)) = zi
	dA = bL + 8
	dB = bL
	goto i7
i8:
	m.StepsLeft = b - 1
	zk = Fn9616(m, dA)
	a = m.M
	b = m.StepsLeft
	zl = m.G1
	if zl == 1 {
		kW = dA
		kX = 0
		goto X
	}
	kU = zk
	goto i9
ja:
	dC = kU
	goto jb
jc:
	ga = 1
	m.StepsLeft = b - 1
	zo = Fn7659(m, ga, dC, f7)
	a = m.M
	b = m.StepsLeft
	zp = m.G1
	if zp == ga {
		kW = dC
		kX = ga
		goto X
	}
	kV = zo
	goto jd
je:
	m.G0 = dB + 16
	kY = kV
	goto W
cT:
	zC = m.G1
	if zC == 2 {
		goto jf
	}
	gc = dD
jg:
	zJ = m.G1
	zK = m.G1
	if zK == 2 {
		goto jh
	}
	kZ = 0
ji:
	if base.B2i32(zJ == 0)|base.B2i32(kZ == 0) != 0 {
		goto jj
	}
jk:
	zS = m.G1
	if zS == 0 {
		goto jl
	}
jm:
	z3 = m.G1
	if z3 == 1 {
		f = dD
		g = bK
		h = d
		i = aC
		j = c
		k = a4
		l = aD
		n = a5
		o = a6
		p = a7
		q = a8
		r = a9
		s = ba
		t = 33
		goto a
	}
	goto cU
jf:
	zD = m.G2
	zE = m.G2
	zF = *(*int32)(unsafe.Add(a, uint32(zE)))
	*(*int32)(unsafe.Add(a, uint32(zD))) = zF - 4
	zG = m.G2
	zH = *(*int32)(unsafe.Add(a, uint32(zG)))
	zI = *(*int32)(unsafe.Add(a, uint32(zH)))
	gc = zI
	goto jg
jn:
	zT = m.G2
	zU = *(*int32)(unsafe.Add(a, uint32(zT)))
	*(*int32)(unsafe.Add(a, uint32(zU))) = 0
	zV = m.G2
	zW = m.G2
	zX = *(*int32)(unsafe.Add(a, uint32(zW)))
	k0 = 4
	*(*int32)(unsafe.Add(a, uint32(zV))) = zX + k0
	zY = m.G2
	zZ = *(*int32)(unsafe.Add(a, uint32(zY)))
	*(*int32)(unsafe.Add(a, uint32(zZ))) = gc
	z0 = m.G2
	z1 = m.G2
	z2 = *(*int32)(unsafe.Add(a, uint32(z1)))
	*(*int32)(unsafe.Add(a, uint32(z0))) = z2 + k0
	goto jm
jh:
	zL = m.G2
	zM = m.G2
	zN = *(*int32)(unsafe.Add(a, uint32(zM)))
	*(*int32)(unsafe.Add(a, uint32(zL))) = zN - 4
	zO = m.G2
	zP = *(*int32)(unsafe.Add(a, uint32(zO)))
	zQ = *(*int32)(unsafe.Add(a, uint32(zP)))
	kZ = zQ
	goto ji
jj:
	m.StepsLeft = b - 1
	Fn5280(m, gc, 6, 10)
	a = m.M
	b = m.StepsLeft
	zR = m.G1
	if zR == 1 {
		goto jn
	}
	goto jk
jl:
	base.Wasm_trap_unreachable()
	for {
	}
cV:
	base.Wasm_trap_unreachable()
	for {
	}
cX:
	z6 = *(*int32)(unsafe.Add(a, _consts[49]))
	dE = z6
	goto cY
cZ:
	m.StepsLeft = b - 1
	Fn5082(m, dE, 25286156, 0)
	a = m.M
	b = m.StepsLeft
	z8 = m.G1
	if z8 == 1 {
		f = dE
		g = gd
		h = d
		i = ge
		j = c
		k = gf
		l = gg
		n = gh
		o = gi
		p = gj
		q = gk
		r = gl
		s = gm
		t = 34
		goto a
	}
	goto c0
c1:
	base.Wasm_trap_unreachable()
	for {
	}
c2:
	k2 = 0
	Ab = m.G1
	if Ab == 2 {
		goto jo
	}
	bc = dG
	gx = dF
	gy = dH
	gz = k2
jp:
	Ak = m.G1
	if Ak == 2 {
		goto jq
	}
	bM = k2
jr:
	Ar = m.G1
	k3 = 0
	if base.B2i32(Ar == k3)|base.B2i32(bM == k3) != 0 {
		goto js
	}
	aF = gz
jt:
	Au = m.G1
	if base.B2i32(Au == 0)|base.B2i32(bM == 1) != 0 {
		goto ju
	}
jv:
	Aw = m.G1
	if base.B2i32(Aw == 0)|base.B2i32(bM == 2) != 0 {
		goto jw
	}
	k6 = bc
jx:
	Az = m.G1
	if Az == 0 {
		goto jy
	}
	dJ = k6
jz:
	AB = m.G1
	if base.B2i32(AB == 0)|base.B2i32(bM == 3) != 0 {
		goto jA
	}
	k7 = dJ
jB:
	AE = m.G1
	if AE == 0 {
		goto jC
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	AO = m.G1
	if AO == 1 {
		f = gn
		g = dF
		h = gp
		i = dG
		j = aE
		k = dH
		l = gq
		n = gr
		o = gs
		p = gt
		q = gu
		r = gv
		s = gw
		t = 35
		goto a
	}
	gA = k8
	goto c3
jo:
	Ac = m.G2
	Ad = m.G2
	Ae = *(*int32)(unsafe.Add(a, uint32(Ad)))
	*(*int32)(unsafe.Add(a, uint32(Ac))) = Ae - 16
	Af = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(Af)))
	Ag = *(*int32)(unsafe.Add(a, uint32(dI)))
	Ah = *(*int32)(unsafe.Add(a, uint32(dI)+8))
	Ai = *(*int32)(unsafe.Add(a, uint32(dI)+12))
	Aj = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	bc = Ag
	gx = Aj
	gy = Ah
	gz = Ai
	goto jp
e:
	AF = m.G2
	AG = *(*int32)(unsafe.Add(a, uint32(AF)))
	*(*int32)(unsafe.Add(a, uint32(AG))) = dM
	AH = m.G2
	AI = m.G2
	AJ = *(*int32)(unsafe.Add(a, uint32(AI)))
	*(*int32)(unsafe.Add(a, uint32(AH))) = AJ + 4
	AK = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(AK)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dK
	*(*int32)(unsafe.Add(a, uint32(dN)+4)) = gx
	*(*int32)(unsafe.Add(a, uint32(dN)+8)) = gy
	*(*int32)(unsafe.Add(a, uint32(dN)+12)) = dL
	AL = m.G2
	AM = m.G2
	AN = *(*int32)(unsafe.Add(a, uint32(AM)))
	*(*int32)(unsafe.Add(a, uint32(AL))) = AN + 16
	k8 = 0
	goto Y
jq:
	Al = m.G2
	Am = m.G2
	An = *(*int32)(unsafe.Add(a, uint32(Am)))
	*(*int32)(unsafe.Add(a, uint32(Al))) = An - 4
	Ao = m.G2
	Ap = *(*int32)(unsafe.Add(a, uint32(Ao)))
	Aq = *(*int32)(unsafe.Add(a, uint32(Ap)))
	bM = Aq
	goto jr
js:
	m.StepsLeft = b - 1
	As = Fn9551(m, 25367509, 26)
	a = m.M
	b = m.StepsLeft
	At = m.G1
	if At == 1 {
		dK = bc
		dL = gz
		dM = 0
		goto e
	}
	aF = As
	goto jt
ju:
	m.StepsLeft = b - 1
	Fn10524(m, bc, gx, gy, aF)
	a = m.M
	b = m.StepsLeft
	k4 = 1
	Av = m.G1
	if Av == k4 {
		dK = bc
		dL = aF
		dM = k4
		goto e
	}
	goto jv
jw:
	k5 = 1
	m.StepsLeft = b - 1
	Ax = Fn9566(m, aF, 25367469, k5)
	a = m.M
	b = m.StepsLeft
	Ay = m.G1
	if Ay == k5 {
		dK = bc
		dL = aF
		dM = 2
		goto e
	}
	k6 = Ax
	goto jx
jy:
	AA = *(*int32)(unsafe.Add(a, _consts[83]))
	dJ = AA
	goto jz
jA:
	m.StepsLeft = b - 1
	AC = Fn5086(m, dJ, aF)
	a = m.M
	b = m.StepsLeft
	AD = m.G1
	if AD == 1 {
		dK = dJ
		dL = aF
		dM = 3
		goto e
	}
	k7 = AC
	goto jB
jC:
	k8 = k7
	goto Y
c4:
	*(*int32)(unsafe.Add(a, uint32(aE)+52)) = aE + 76
	*(*int32)(unsafe.Add(a, uint32(aE)+52)) = aE + 72
	goto c5
c6:
	AR = m.G1
	if AR == 2 {
		goto jD
	}
	gB = gA
jE:
	AY = m.G1
	AZ = m.G1
	if AZ == 2 {
		goto jF
	}
	k9 = 0
jG:
	if base.B2i32(AY == 0)|base.B2i32(k9 == 0) != 0 {
		goto jH
	}
jI:
	A7 = m.G1
	if A7 == 0 {
		goto jJ
	}
jK:
	Bi = m.G1
	if Bi == 1 {
		f = gA
		g = dF
		h = gp
		i = dG
		j = aE
		k = dH
		l = gq
		n = gr
		o = gs
		p = gt
		q = gu
		r = gv
		s = gw
		t = 36
		goto a
	}
	goto c7
jD:
	AS = m.G2
	AT = m.G2
	AU = *(*int32)(unsafe.Add(a, uint32(AT)))
	*(*int32)(unsafe.Add(a, uint32(AS))) = AU - 4
	AV = m.G2
	AW = *(*int32)(unsafe.Add(a, uint32(AV)))
	AX = *(*int32)(unsafe.Add(a, uint32(AW)))
	gB = AX
	goto jE
jL:
	A8 = m.G2
	A9 = *(*int32)(unsafe.Add(a, uint32(A8)))
	*(*int32)(unsafe.Add(a, uint32(A9))) = 0
	Ba = m.G2
	Bb = m.G2
	Bc = *(*int32)(unsafe.Add(a, uint32(Bb)))
	la = 4
	*(*int32)(unsafe.Add(a, uint32(Ba))) = Bc + la
	Bd = m.G2
	Be = *(*int32)(unsafe.Add(a, uint32(Bd)))
	*(*int32)(unsafe.Add(a, uint32(Be))) = gB
	Bf = m.G2
	Bg = m.G2
	Bh = *(*int32)(unsafe.Add(a, uint32(Bg)))
	*(*int32)(unsafe.Add(a, uint32(Bf))) = Bh + la
	goto jK
jF:
	A0 = m.G2
	A1 = m.G2
	A2 = *(*int32)(unsafe.Add(a, uint32(A1)))
	*(*int32)(unsafe.Add(a, uint32(A0))) = A2 - 4
	A3 = m.G2
	A4 = *(*int32)(unsafe.Add(a, uint32(A3)))
	A5 = *(*int32)(unsafe.Add(a, uint32(A4)))
	k9 = A5
	goto jG
jH:
	m.StepsLeft = b - 1
	Fn5280(m, gB, 6, 10)
	a = m.M
	b = m.StepsLeft
	A6 = m.G1
	if A6 == 1 {
		goto jL
	}
	goto jI
jJ:
	base.Wasm_trap_unreachable()
	for {
	}
c8:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11272(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, h9, ia, ib, ic, id, j, ie, ig, ih, ii, ij, ik, il, im, in int32
	var io, ip, iq, ir, is, it, iu, iv, iw, h, k, g, af, E, ai, fE int32
	var fF, fG, fH, fI, fJ, fK, bu, dC, bv, bw, l, ix, iy, iz, iA, iB int32
	var iC, iD, B, iE, fL, fM, dD, fN, iF, fO, iG, fP, fQ, fR, fS, bZ int32
	var bx, dE, dF, aj, u, by, iH, iI, fT, iJ, fU, iK, iL, iM, c, b0 int32
	var d, bz, b1, iN, fV, iO, iP, fW, fX, iQ, iR, b2, b3, iS, fY, iT int32
	var b4, b5, iU, b6, dG, iV, fZ, f0, iW, f1, f2, f3, a9, i, e, p int32
	var n, q, r, iX, iY, iZ, i0, i1, f4, f5, i2, f6, f7, b7, aI, b8 int32
	var i3, f8, i4, i5, dH, i6, f9, ga, i7, i8, gb, gc, i9, ja, jb, jc int32
	var jd, bA, gd, b9, ge, je, gf, gg, jf, ca, C, gh, gi, gj, jg, jh int32
	var ji, jj, dI, dJ, t, cb, v, w, jk, jl, jm, ab, x, jn, jo, ba int32
	var aJ, gk, jp, dK, gl, bB, dL, gm, jq, gn, cc, gp, gq, gr, gs, gt int32
	var gu, jr, js, gv, F, bb, bc, as, dM, jt, gw, ju, dN, dO, dP, bC int32
	var jv, jw, aK, cd, bd, aL, gx, dQ, jx, dR, gy, jy, bD, bE, dS, bF int32
	var jz, gz, ce, jA, gA, gB, gC, gD, at, bG, dT, ac, cf, aM, bH, be int32
	var jB, aN, jC, bI, dU, jD, jE, gE, gF, dV, jF, au, av, aw, ax, aO int32
	var aP, jG, jH, jI, cg, jJ, bJ, dW, gG, jK, gH, ch, gI, gJ, aQ, ay int32
	var aR, aS, aT, jL, jM, az, jN, dX, jO, jP, gK, jQ, ci, jR, bK, dY int32
	var gL, jS, gM, cj, gN, gO, gP, gQ, ck, cl, cm, cn, bL, co, cp, cq int32
	var cr, jT, gR, gS, bf, bg, bh, bi, bj, bk, bl, bm, bn, jU, cs, dZ int32
	var ct, gT, jV, jW, jX, d0, d1, d2, gU, gV, bo, gW, gX, d3, gY, d4 int32
	var d5, gZ, g0, g1, jY, g2, jZ, g3, j0, g4, d6, d7, d8, d9, ea, eb int32
	var ec, ed, ee, ef, eg, eh, ei, ej, ek, el, j1, g5, j2, j3, j4, j5 int32
	var j6, j7, j8, g6, j9, ka, kb, kc, kd, ke, kf, g7, kg, kh, g8, g9 int32
	var em, ki, ha, hb, kj, kk, kl, km, kn, ko, kp, hc, kq, kr, ks, kt int32
	var ku, kv, kw, cu, cv, hd, en, eo, ep, bM, cw, eq, er, es, et, eu int32
	var ev, ew, ex, kx, ky, cx, kz, kA, kB, bN, ey, cy, cz, cA, cB, bO int32
	var bP, bQ, bR, cC, cD, cE, cF, cG, cH, kC, kD, cI, kE, kF, kG, ez int32
	var eA, eB, eC, eD, eE, cJ, eF, eG, eH, eI, eJ, eK, eL, eM, eN, kH int32
	var he, kI, kJ, kK, kL, kM, hf, kN, kO, eO, hg, kP, kQ, kR, kS, kT int32
	var kU, kV, hh, kW, kX, cK, kY, eP, eQ, kZ, hi, k0, k1, k2, k3, k4 int32
	var k5, k6, k7, hj, k8, k9, la, lb, lc, eR, cL, eS, eT, eU, cM, eV int32
	var eW, eX, eY, eZ, e0, e1, e2, e3, e4, ld, hk, hl, hm, cN, cO, cP int32
	var bS, cQ, bT, cR, cS, cT, cU, cV, cW, cX, cY, le, e5, hn, lf, ho int32
	var cZ, hp, hq, hr, c0, bU, c1, c2, c3, c4, c5, bV, c6, c7, c8, c9 int32
	var da, db, dc, dd, lg, hs, ht, aU, aV, ak, aW, aA, aX, aY, aZ, ad int32
	var al, a0, a1, a2, a3, a4, a5, lh, e6, hu, hv, bp, hw, hx, e7, hy int32
	var hz, hA, e8, hB, hC, hD, li, hE, lj, hF, lk, a6, am, y, z, bq int32
	var s, an, ao, ap, aB, ae, aC, aD, aE, aF, aG, ll, hG, lm, bW, ln int32
	var de, lo, bX, lp, df, lq, dg, lr, e9, ls, lt, lu, dh, di, dj, dk int32
	var lv, lw, lx, hH, fa, ag, br, bs, ly, hI, lz, hJ, hK, hL, fb, fc int32
	var fd, lA, hM, hN, hO, hP, hQ, bt, hR, fe, lB, hS, lC, lD, lE, lF int32
	var dl, dm, dn, do, dp, lG, lH, lI, ff, lJ, hT, hU, hV, fg, fh, hW int32
	var lK, hX, hY, fi, fj, fk, fl, fm, fn, lL, fo, fp, fq, fr, hZ, h0 int32
	var lM, lN, lO, h1, lP, G, H, I, J, K, L, N, O, P, Q, R int32
	var S, T, U, V, W, X, Y, lQ, lR, lS, lT, lU, lV, o, lW, lX int32
	var lY int32
	var h2, lZ, l6, fs, dq, h3, ft, fu, bY, dr, ah, f, h4, h5, D, h6 int64
	var aq, ds, dt, h7, du, l7, fv, fw, fx, fy, fz, dv, dw, fA, fB, fC int64
	var fD, dx, dy, dz, dA, a7, a8, dB, h8, ar, aH, Z, aa int64
	A = 0
	h2 = 0
	h9 = m.G1
	if h9 == 2 {
		goto r
	}
	h = l0
	k = l1
	g = l2
	af = l3
	E = l4
	ai = l5
	fE = A
	fF = A
	fG = A
	fH = A
	fI = A
	fJ = A
	fK = A
	fs = h2
	bu = A
	dC = A
	bv = A
	bw = A
	dq = h2
	l = A
s:
	ix = m.G1
	if ix == 2 {
		goto t
	}
	B = A
u:
	iE = m.G1
	if iE == 0 {
		goto v
	}
	bZ = fE
	bx = fF
	dE = fG
	dF = fH
	aj = fI
	u = fJ
	by = fK
w:
	iH = m.G1
	if iH == 0 {
		goto x
	}
	c = bZ
	b0 = bx
	d = dE
	bz = dF
	fu = fs
	b1 = dC
y:
	iN = m.G1
	if iN == 0 {
		goto z
	}
	b2 = b0
	b3 = bz
A:
	iS = m.G1
	fY = 0
	if base.B2i32(iS == fY)|base.B2i32(B == fY) != 0 {
		goto B
	}
C:
	b4 = b2
	b5 = b3
e:
	iU = m.G1
	if iU == 0 {
		goto D
	}
	a9 = b4
	i = b5
	e = by
	ah = fu
	p = bu
	n = b1
	q = bv
	r = bw
	f = dq
E:
	iX = m.G1
	if iX == 0 {
		goto F
	}
	b7 = af
	aI = a9
	b8 = aj
G:
	i3 = m.G1
	if base.B2i32(i3 == 0)|base.B2i32(B == 1) != 0 {
		goto H
	}
I:
	i5 = m.G1
	if i5 == 0 {
		goto J
	}
	C = b7
	gh = ai
	gi = aI
	gj = b8
K:
	jg = m.G1
	if jg == 0 {
		goto L
	}
	t = E
	cb = gh
	v = gi
	w = gj
	D = ah
M:
	jk = m.G1
	if base.B2i32(jk == 0)|base.B2i32(B == 2) != 0 {
		goto N
	}
O:
	jm = m.G1
	if jm == 0 {
		goto P
	}
	gq = C
	gr = t
	gs = cb
	gt = v
	gu = w
	h6 = D
Q:
	jr = m.G1
	if jr != 0 {
		goto R
	}
	js = *(*int32)(unsafe.Add(a, uint32(c+12)))
	gv = js
S:
	F = gq
	bb = gr
	bc = gt
	as = gu
	aq = h6
	dM = gv
T:
	jt = m.G1
	if jt == 0 {
		goto U
	}
	at = k
	bG = dM
	dT = bc
	ac = p
	cf = n
	aM = q
	bH = r
	be = l
V:
	jB = m.G1
	if jB == 0 {
		goto W
	}
	au = bb
	av = bG
	aw = dT
	ax = i
	aO = as
	aP = cf
X:
	jG = m.G1
	if base.B2i32(jG == 0)|base.B2i32(B == 3) != 0 {
		goto Y
	}
Z:
	jI = m.G1
	if jI == 0 {
		goto aa
	}
	gJ = au
	aQ = av
	ay = aw
	aR = ax
	aS = aO
	aT = aP
ab:
	jL = m.G1
	if jL == 0 {
		goto ac
	}
	az = gJ
ad:
	jN = m.G1
	if base.B2i32(jN == 0)|base.B2i32(B == 4) != 0 {
		goto ae
	}
af:
	jP = m.G1
	if jP == 0 {
		goto ag
	}
	gO = h
	gP = at
	gQ = c
ah:
	ck = gO
	cl = gP
	cm = az
	cn = aQ
	bL = gQ
	co = ay
	cp = aR
	cq = aS
	cr = aT
f:
	jT = m.G1
	if jT == 0 {
		goto ai
	}
	gS = ck
aj:
	bf = gS
	bg = cl
	bh = cm
	bi = cn
	bj = bL
	bk = co
	bl = cp
	bm = cq
	bn = cr
c:
	jU = m.G1
	if jU == 0 {
		goto ak
	}
	d6 = bf
	d7 = bg
	d8 = F
	d9 = bh
	ea = bi
	eb = bj
	ec = bk
	ed = d
	ee = bl
	ef = bm
	eg = e
	fw = aq
	eh = ac
	ei = bn
	ej = aM
	ek = bH
	fx = f
	el = be
al:
	j1 = m.G1
	if base.B2i32(j1 == 0)|base.B2i32(B == 5) != 0 {
		goto am
	}
an:
	kw = m.G1
	if kw == 0 {
		goto ao
	}
	cu = d6
	cv = d7
	hd = d8
	en = d9
	eo = ea
	ep = eb
	bM = ec
	cw = ed
	eq = ee
	er = ef
	es = eg
	fy = fw
	et = eh
	eu = ei
	ev = ej
	ew = ek
	fz = fx
	ex = el
ap:
	kx = m.G1
	if kx == 0 {
		goto aq
	}
	cx = hd
ar:
	kz = m.G1
	if base.B2i32(kz == 0)|base.B2i32(B == 6) != 0 {
		goto as
	}
at:
	kB = m.G1
	if kB == 0 {
		goto au
	}
	bN = cu
	ey = cv
	cy = cx
	cz = en
	cA = eo
	cB = ep
	bO = bM
	bP = cw
	bQ = eq
	bR = er
	cC = es
	dv = fy
	cD = et
	cE = eu
	cF = ev
	cG = ew
	dw = fz
	cH = ex
j:
	kC = m.G1
	if kC == 0 {
		goto av
	}
	cI = ey
aw:
	kE = m.G1
	if base.B2i32(kE == 0)|base.B2i32(B == 7) != 0 {
		goto ax
	}
ay:
	kG = m.G1
	if kG == 0 {
		goto az
	}
	ez = bN
	eA = cI
	eB = cy
	eC = cz
	eD = cA
	eE = cB
	cJ = bO
	eF = bP
	eG = bQ
	eH = bR
	eI = cC
	fA = dv
	eJ = cD
	eK = cE
	eL = cF
	eM = cG
	fB = dw
	eN = cH
aA:
	kH = m.G1
	if base.B2i32(kH == 0)|base.B2i32(B == 8) != 0 {
		goto aB
	}
aC:
	lc = m.G1
	if lc == 0 {
		goto aD
	}
	eR = ez
	cL = eA
	eS = eB
	eT = eC
	eU = eD
	cM = eE
	eV = cJ
	eW = eF
	eX = eG
	eY = eH
	eZ = eI
	fC = fA
	e0 = eJ
	e1 = eK
	e2 = eL
	e3 = eM
	fD = fB
	e4 = eN
aE:
	ld = m.G1
	if ld == 0 {
		goto aF
	}
	hk = cM
aG:
	hl = eR
	hm = cL
	cN = eS
	cO = eT
	cP = eU
	bS = hk
	cQ = eV
	bT = eW
	cR = eX
	cS = eY
	cT = eZ
	dx = fC
	cU = e0
	cV = e1
	cW = e2
	cX = e3
	dy = fD
	cY = e4
aH:
	le = m.G1
	if le == 0 {
		goto aI
	}
	hq = hl
	hr = hm
aJ:
	c0 = hq
	bU = hr
	c1 = cN
	c2 = cO
	c3 = cP
	c4 = bS
	c5 = cQ
	bV = bT
	c6 = cR
	c7 = cS
	c8 = cT
	dz = dx
	c9 = cU
	da = cV
	db = cW
	dc = cX
	dA = dy
	dd = cY
g:
	lg = m.G1
	if lg == 0 {
		goto aK
	}
	ht = c0
aL:
	aU = ht
	aV = bU
	ak = c1
	aW = c2
	aA = c3
	aX = c4
	aY = c5
	aZ = bV
	ad = c6
	al = c7
	a0 = c8
	a7 = dz
	a1 = c9
	a2 = da
	a3 = db
	a4 = dc
	a8 = dA
	a5 = dd
b:
	lh = m.G1
	if lh == 0 {
		goto aM
	}
	a6 = aU
	am = aV
	y = ak
	z = aW
	bq = aA
	s = aX
	an = aY
	ao = aZ
	ap = ad
	aB = al
	ae = a0
	ar = a7
	aC = a1
	aD = a2
	aE = a3
	aF = a4
	aH = a8
	aG = a5
d:
	ll = m.G1
	if ll == 0 {
		goto aN
	}
	bW = bq
aO:
	ln = m.G1
	if ln == 0 {
		goto aP
	}
	de = a6
aQ:
	lo = m.G1
	if lo == 0 {
		goto aR
	}
	dh = de
	di = am
	dj = g
	dk = an
aS:
	lv = m.G1
	if base.B2i32(lv == 0)|base.B2i32(B == 9) != 0 {
		goto aT
	}
	hH = di
aU:
	fa = dh
	ag = hH
	br = dj
	bs = dk
k:
	ly = m.G1
	if ly == 0 {
		goto aV
	}
	hL = fa
	fb = ag
	fc = br
	fd = bs
aW:
	lA = m.G1
	if lA == 0 {
		goto aX
	}
	hO = hL
	hP = fb
aY:
	hQ = hO
	bt = hP
	hR = fc
	fe = fd
aZ:
	lB = m.G1
	if lB == 0 {
		goto a0
	}
	dl = hQ
	dm = bt
	dn = hR
	do = y
	dp = z
a1:
	lG = m.G1
	if base.B2i32(lG == 0)|base.B2i32(B == 10) != 0 {
		goto a2
	}
	ff = dm
a3:
	lJ = m.G1
	if lJ == 0 {
		goto a4
	}
	hT = dl
	hU = ff
	hV = dn
	fg = do
	fh = dp
	hW = fe
a5:
	lK = m.G1
	if lK == 0 {
		goto a6
	}
	hY = hT
a7:
	fi = hY
	fj = hU
	fk = hV
	fl = fg
	fm = fh
	fn = hW
l:
	lL = m.G1
	if lL == 0 {
		goto a8
	}
	fo = fi
	fp = fj
	fq = fk
	fr = fl
	hZ = fm
	h0 = fn
a9:
	lM = m.G1
	if base.B2i32(lM == 0)|base.B2i32(B == 11) != 0 {
		goto ba
	}
	h1 = s
bb:
	lP = m.G1
	if lP == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic - 88
	id = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(id)))
	ie = *(*int32)(unsafe.Add(a, uint32(j)))
	ig = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ih = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ii = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ij = *(*int32)(unsafe.Add(a, uint32(j)+20))
	ik = *(*int32)(unsafe.Add(a, uint32(j)+24))
	il = *(*int32)(unsafe.Add(a, uint32(j)+28))
	im = *(*int32)(unsafe.Add(a, uint32(j)+32))
	in = *(*int32)(unsafe.Add(a, uint32(j)+36))
	io = *(*int32)(unsafe.Add(a, uint32(j)+40))
	ip = *(*int32)(unsafe.Add(a, uint32(j)+44))
	iq = *(*int32)(unsafe.Add(a, uint32(j)+48))
	lZ = *(*int64)(unsafe.Add(a, uint32(j)+52))
	ir = *(*int32)(unsafe.Add(a, uint32(j)+60))
	is = *(*int32)(unsafe.Add(a, uint32(j)+64))
	it = *(*int32)(unsafe.Add(a, uint32(j)+68))
	iu = *(*int32)(unsafe.Add(a, uint32(j)+72))
	l6 = *(*int64)(unsafe.Add(a, uint32(j)+76))
	iv = *(*int32)(unsafe.Add(a, uint32(j)+84))
	iw = *(*int32)(unsafe.Add(a, uint32(j)+4))
	h = ie
	k = iw
	g = ig
	af = ih
	E = ii
	ai = ij
	fE = ik
	fF = il
	fG = im
	fH = in
	fI = io
	fJ = ip
	fK = iq
	fs = lZ
	bu = ir
	dC = is
	bv = it
	bw = iu
	dq = l6
	l = iv
	goto s
a:
	lQ = m.G2
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	*(*int32)(unsafe.Add(a, uint32(lR))) = Y
	lS = m.G2
	lT = m.G2
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	*(*int32)(unsafe.Add(a, uint32(lS))) = lU + 4
	lV = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(lV)))
	*(*int32)(unsafe.Add(a, uint32(o))) = G
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = O
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = P
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = Q
	*(*int32)(unsafe.Add(a, uint32(o)+40)) = R
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = S
	*(*int64)(unsafe.Add(a, uint32(o)+52)) = Z
	*(*int32)(unsafe.Add(a, uint32(o)+60)) = T
	*(*int32)(unsafe.Add(a, uint32(o)+64)) = U
	*(*int32)(unsafe.Add(a, uint32(o)+68)) = V
	*(*int32)(unsafe.Add(a, uint32(o)+72)) = W
	*(*int64)(unsafe.Add(a, uint32(o)+76)) = aa
	*(*int32)(unsafe.Add(a, uint32(o)+84)) = X
	lW = m.G2
	lX = m.G2
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int32)(unsafe.Add(a, uint32(lW))) = lY + 88
	m.StepsLeft = b
	return 0
t:
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA - 4
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	B = iD
	goto u
v:
	fL = m.G0
	fM = 4
	dD = *(*int32)(unsafe.Add(a, uint32(g+fM)))
	fN = 8
	iF = *(*int32)(unsafe.Add(a, uint32(dD+fN)))
	fO = 2
	iG = *(*int32)(unsafe.Add(a, uint32(dD+fM)))
	fP = iG << (uint(fO) % 32)
	fQ = 28
	fR = iF<<(uint(fO)%32) + af + fP + fQ
	fS = *(*int32)(unsafe.Add(a, uint32(h+fN)))
	bZ = base.B2i32(uint32(fS-fQ) <= uint32(fR))
	bx = dD
	dE = fP
	dF = fR
	aj = fL
	u = fL
	by = fS
	goto w
x:
	if bZ != 0 {
		d6 = h
		d7 = k
		d8 = af
		d9 = E
		ea = ai
		eb = bZ
		ec = bx
		ed = dE
		ee = dF
		ef = aj
		eg = by
		fw = fs
		eh = bu
		ei = dC
		ej = bv
		ek = bw
		fx = dq
		el = l
		goto al
	}
	iI = *(*int32)(unsafe.Add(a, uint32(k+4)))
	h3 = *(*int64)(unsafe.Add(a, uint32(bx+16)))
	fT = base.I32_wrap_i64(h3)
	ft = h3 & 1
	iJ = base.B2i32(ft == 0)
	if ft == 0 {
		goto bd
	}
	fU = bx + 17
be:
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(fU)+1)))
	iL = *(*int32)(unsafe.Add(a, uint32(k)))
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	c = iM
	b0 = iK & 16
	d = iI
	bz = fT
	fu = ft
	b1 = iJ
	goto y
bd:
	fU = fT
	goto be
z:
	if b0 != 0 {
		b4 = b0
		b5 = bz
		goto e
	}
	fV = *(*int32)(unsafe.Add(a, uint32(k+8)))
	iO = base.B2i32(fV == 0)
	if fV == 0 {
		b4 = iO
		b5 = bz
		goto e
	}
	if c&1 != 0 {
		goto bf
	}
	iP = *(*int32)(unsafe.Add(a, uint32(c+12)))
	fW = iP
bg:
	fX = fW & 1280
	if fX != 0 {
		b4 = fX
		b5 = bz
		goto e
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(by)))
	iR = *(*int32)(unsafe.Add(a, uint32(d+8)))
	b2 = iR
	b3 = iQ
	goto A
bf:
	fW = int32(uint32(c) >> 4)
	goto bg
B:
	m.StepsLeft = b - 1
	Fn11287(m, b2, g, b3)
	a = m.M
	b = m.StepsLeft
	iT = m.G1
	if iT == 1 {
		G = h
		H = k
		I = g
		J = af
		K = E
		L = ai
		N = c
		O = b2
		P = d
		Q = b3
		R = aj
		S = by
		Z = fu
		T = bu
		U = b1
		V = bv
		W = bw
		aa = dq
		X = l
		Y = 0
		goto a
	}
	goto C
D:
	b6 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	bY = *(*int64)(unsafe.Add(a, uint32(b6+16)))
	dr = bY & 1
	dG = c & 1
	if dG != 0 {
		goto bh
	}
	iV = *(*int32)(unsafe.Add(a, uint32(c+12)))
	fZ = iV
bi:
	if fZ&64 != 0 {
		goto bj
	}
	f0 = base.I32_wrap_i64(bY)
	iW = base.B2i32(dr == 0)
	if dr == 0 {
		goto bk
	}
	f1 = b6 + 17
bl:
	f2 = int32(*(*uint16)(unsafe.Add(a, uint32(f1))))
	f3 = f2 & 24958
	a9 = b6
	i = f0
	e = dG
	ah = dr
	p = f3
	n = f2
	q = iW
	r = base.B2i32(f3 == 0)
	f = bY
	goto E
bh:
	fZ = int32(uint32(c) >> 4)
	goto bi
bj:
	a6 = h
	am = k
	y = af
	z = E
	bq = ai
	s = c
	an = b6
	ao = d
	ap = base.I32_wrap_i64(bY)
	aB = aj
	ae = dG
	ar = dr
	aC = bu
	aD = b1
	aE = bv
	aF = bw
	aH = bY
	aG = l
	goto d
bk:
	f1 = f0
	goto bl
F:
	if r == 0 {
		goto bm
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(h+8)))
	f4 = base.I32_wrap_i64(ah)
	if f4 == 0 {
		goto bn
	}
	f6 = f4
	f7 = int32(uint32(i) >> 24)
bo:
	b7 = i1
	aI = f7
	b8 = f6
	goto G
bm:
	iY = base.B2i32(p == 2)
	if p == 2 {
		C = af
		gh = iY
		gi = a9
		gj = aj
		goto K
	}
	iZ = base.B2i32(n&24700 != 16)
	if n&24700 != 16 {
		a6 = h
		am = k
		y = af
		z = E
		bq = iZ
		s = c
		an = a9
		ao = d
		ap = i
		aB = aj
		ae = e
		ar = ah
		aC = p
		aD = n
		aE = q
		aF = r
		aH = f
		aG = l
		goto d
	}
	i0 = base.B2i32(e == 0)
	if e == 0 {
		gq = af
		gr = E
		gs = i0
		gt = a9
		gu = aj
		h6 = ah
		goto Q
	}
	F = af
	bb = E
	bc = a9
	as = aj
	aq = ah
	dM = int32(uint32(c) >> 4)
	goto T
bn:
	f5 = i + 8
	i2 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f6 = f5
	f7 = i2
	goto bo
H:
	m.StepsLeft = b - 1
	Fn11260(m, b7, k, c, aI)
	a = m.M
	b = m.StepsLeft
	f8 = 1
	i4 = m.G1
	if i4 == f8 {
		G = h
		H = k
		I = g
		J = b7
		K = E
		L = ai
		N = c
		O = aI
		P = d
		Q = i
		R = b8
		S = e
		Z = ah
		T = p
		U = n
		V = q
		W = r
		aa = f
		X = l
		Y = f8
		goto a
	}
	goto I
J:
	dH = *(*int32)(unsafe.Add(a, uint32(k+16)))
	i6 = base.B2i32(aI != dH)
	if aI != dH {
		cu = h
		cv = dH
		hd = i6
		en = E
		eo = ai
		ep = c
		bM = aI
		cw = d
		eq = i
		er = b8
		es = e
		fy = ah
		et = p
		eu = n
		ev = q
		ew = r
		fz = f
		ex = l
		goto ap
	}
	if e == 0 {
		goto bp
	}
	if c&528 != 0 {
		goto bq
	}
	ga = int32(uint32(c) >> 4)
br:
	if ga&4 != 0 {
		goto m
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	gb = 786432
	if i8&gb != gb {
		goto m
	}
	m.G0 = u
	m.StepsLeft = b
	return 0
bp:
	f9 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if f9&8225 == 0 {
		ga = f9
		goto br
	}
	m.G0 = u
	m.StepsLeft = b
	return 0
bq:
	m.G0 = u
	m.StepsLeft = b
	return 0
m:
	gc = *(*int32)(unsafe.Add(a, uint32(g+4)))
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(gc+85))))
	if i9&2 == 0 {
		goto n
	}
	ja = *(*int32)(unsafe.Add(a, _consts[84]))
	if ja != 0 {
		goto n
	}
	jb = *(*int32)(unsafe.Add(a, uint32(gc)))
	jc = *(*int32)(unsafe.Add(a, uint32(jb+4)))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = jc
	jd = *(*int32)(unsafe.Add(a, uint32(d)))
	bA = jd
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gd = bA | 524288
	if bA != gd {
		goto bt
	}
bu:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = 5116
	m.G0 = u
	m.StepsLeft = b
	return 0
n:
	if e != 0 {
		goto bv
	}
	je = *(*int32)(unsafe.Add(a, uint32(c+12)))
	gf = je
bw:
	if gf&128 != 0 {
		goto bx
	}
	gg = 5118
	if 3 < E {
		ca = gg
		goto h
	}
	if 5 < ai {
		ca = gg
		goto h
	}
	jf = *(*int32)(unsafe.Add(a, uint32(E*24+ai<<2)+uint32(_consts[85])))
	ca = jf
h:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = ca
	m.G0 = u
	m.StepsLeft = b
	return 0
bt:
	b9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if bA == b9 {
		goto by
	}
	ge = b9
bz:
	*(*int32)(unsafe.Add(a, uint32(d))) = ge
	if b9 != bA {
		bA = b9
		goto bs
	}
	goto bu
by:
	ge = gd
	goto bz
bv:
	gf = int32(uint32(c) >> 4)
	goto bw
bx:
	ca = 5117
	goto h
L:
	jh = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if base.I32_wrap_i64(ah) == 0 {
		goto bA
	}
	h4 = int64(uint64(f) >> 56)
	dI = int32(uint32(i) >> 24)
	h5 = h4
	dJ = base.I32_wrap_i64(h4)
bB:
	t = dJ
	cb = jh
	v = dI
	w = dJ + dI
	D = h5
	goto M
bA:
	ji = *(*int32)(unsafe.Add(a, uint32(i+8)))
	jj = *(*int32)(unsafe.Add(a, uint32(i+12)))
	dI = ji
	h5 = ah
	dJ = jj
	goto bB
N:
	m.StepsLeft = b - 1
	Fn11260(m, cb, k, c, w)
	a = m.M
	b = m.StepsLeft
	jl = m.G1
	if jl == 1 {
		G = h
		H = k
		I = g
		J = C
		K = t
		L = cb
		N = c
		O = v
		P = d
		Q = i
		R = w
		S = e
		Z = D
		T = p
		U = n
		V = q
		W = r
		aa = f
		X = l
		Y = 2
		goto a
	}
	goto O
P:
	ab = *(*int32)(unsafe.Add(a, uint32(k+16)))
	x = ab - v
	jn = base.B2i32(x < 0)
	if x < 0 {
		bN = h
		ey = jn
		cy = C
		cz = t
		cA = x
		cB = c
		bO = v
		bP = d
		bQ = ab
		bR = w
		cC = e
		dv = D
		cD = p
		cE = n
		cF = q
		cG = r
		dw = f
		cH = l
		goto j
	}
	jo = base.B2i32(t < x)
	if t < x {
		bN = h
		ey = jo
		cy = C
		cz = t
		cA = x
		cB = c
		bO = v
		bP = d
		bQ = ab
		bR = w
		cC = e
		dv = D
		cD = p
		cE = n
		cF = q
		cG = r
		dw = f
		cH = l
		goto j
	}
	if e == 0 {
		goto bC
	}
	dK = c & 528
	gl = base.B2i32(c&2048 == 0)
	if c&2048 == 0 {
		eR = gl
		cL = dK
		eS = C
		eT = t
		eU = x
		cM = c
		eV = v
		eW = d
		eX = ab
		eY = w
		eZ = e
		fC = D
		e0 = p
		e1 = n
		e2 = q
		e3 = r
		fD = f
		e4 = l
		goto aE
	}
	if dK != 0 {
		aU = gl
		aV = dK
		ak = C
		aW = t
		aA = x
		aX = c
		aY = v
		aZ = d
		ad = ab
		al = w
		a0 = e
		a7 = D
		a1 = p
		a2 = n
		a3 = q
		a4 = r
		a8 = f
		a5 = l
		goto b
	}
	bB = int32(uint32(c) >> 4)
bD:
	dL = 5119
	gm = bB & 4
	if gm != 0 {
		c0 = gm
		bU = dL
		c1 = C
		c2 = t
		c3 = x
		c4 = bB
		c5 = v
		bV = d
		c6 = ab
		c7 = w
		c8 = e
		dz = D
		c9 = p
		da = n
		db = q
		dc = r
		dA = f
		dd = l
		goto g
	}
	jq = *(*int32)(unsafe.Add(a, uint32(d+8)))
	gn = *(*int32)(unsafe.Add(a, uint32(jq)))
	cc = 786432
	gp = base.B2i32(gn&cc == cc)
	if gn&cc == cc {
		aU = gp
		aV = dL
		ak = C
		aW = t
		aA = x
		aX = bB
		aY = v
		aZ = d
		ad = ab
		al = w
		a0 = e
		a7 = D
		a1 = p
		a2 = n
		a3 = q
		a4 = r
		a8 = f
		a5 = l
		goto b
	}
	c0 = gp
	bU = dL
	c1 = C
	c2 = t
	c3 = x
	c4 = bB
	c5 = v
	bV = d
	c6 = ab
	c7 = w
	c8 = e
	dz = D
	c9 = p
	da = n
	db = q
	dc = r
	dA = f
	dd = l
	goto g
bC:
	ba = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aJ = ba & 8225
	if ba&128 == 0 {
		goto bE
	}
	jp = base.B2i32(aJ == 0)
	if aJ == 0 {
		bB = ba
		goto bD
	}
	aU = jp
	aV = aJ
	ak = C
	aW = t
	aA = x
	aX = ba
	aY = v
	aZ = d
	ad = ab
	al = w
	a0 = e
	a7 = D
	a1 = p
	a2 = n
	a3 = q
	a4 = r
	a8 = f
	a5 = l
	goto b
bE:
	gk = base.B2i32(aJ == 0)
	if aJ == 0 {
		hl = gk
		hm = aJ
		cN = C
		cO = t
		cP = x
		bS = ba
		cQ = v
		bT = d
		cR = ab
		cS = w
		cT = e
		dx = D
		cU = p
		cV = n
		cW = q
		cX = r
		dy = f
		cY = l
		goto aH
	}
	aU = gk
	aV = aJ
	ak = C
	aW = t
	aA = x
	aX = ba
	aY = v
	aZ = d
	ad = ab
	al = w
	a0 = e
	a7 = D
	a1 = p
	a2 = n
	a3 = q
	a4 = r
	a8 = f
	a5 = l
	goto b
R:
	gv = gs
	goto S
U:
	gw = dM & 1
	if gw != 0 {
		a6 = h
		am = k
		y = F
		z = bb
		bq = gw
		s = c
		an = bc
		ao = d
		ap = i
		aB = as
		ae = e
		ar = aq
		aC = p
		aD = n
		aE = q
		aF = r
		aH = f
		aG = l
		goto d
	}
	if q == 0 {
		goto bF
	}
	dN = *(*int32)(unsafe.Add(a, uint32(k+16)))
	dO = *(*int32)(unsafe.Add(a, uint32(i+8)))
	dP = 0
	bC = i + 24
	if bC == dP {
		aK = dO
		cd = dN
		bd = bC
		aL = dP
		goto i
	}
	jv = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if jv&48 == 0 {
		aK = dO
		cd = dN
		bd = bC
		aL = dP
		goto i
	}
	jw = *(*int32)(unsafe.Add(a, uint32(bC)))
	aK = dO
	cd = dN
	bd = bC
	aL = jw
i:
	gx = 1
	if e == 0 {
		goto bG
	}
bH:
	gy = 0
	bD = gy
	bE = gx
	dS = gy
o:
	bF = cd - (dS + aK)
	if bF < 0 {
		a6 = h
		am = k
		y = F
		z = bb
		bq = aK
		s = c
		an = bc
		ao = d
		ap = i
		aB = as
		ae = e
		ar = aq
		aC = bF
		aD = bd
		aE = bD
		aF = aL
		aH = f
		aG = bE
		goto d
	}
	if base.I32_wrap_i64(aq) == 0 {
		goto bI
	}
	gz = base.I32_wrap_i64(int64(uint64(f) >> 56))
bJ:
	if gz < bF {
		a6 = h
		am = k
		y = F
		z = bb
		bq = aK
		s = c
		an = bc
		ao = d
		ap = i
		aB = as
		ae = e
		ar = aq
		aC = bF
		aD = bd
		aE = bD
		aF = aL
		aH = f
		aG = bE
		goto d
	}
	ds = *(*int64)(unsafe.Add(a, uint32(bc+16)))
	ce = base.I32_wrap_i64(ds)
	if ce&1 == 0 {
		goto bK
	}
	gA = 255
	gB = base.I32_wrap_i64(int64(uint64(ds)>>56)) + int32(uint32(ce)>>24) + base.I32_wrap_i64(int64(uint64(ds)>>32))&gA + int32(uint32(ce)>>10)&1 + base.I32_wrap_i64(int64(uint64(ds)>>48))&gA
bL:
	gC = 2
	gD = F + gB<<(uint(gC)%32)
	at = gD - aL<<(uint(gC)%32)
	bG = aK
	dT = gD
	ac = bF
	cf = bd
	aM = bD
	bH = aL
	be = bE
	goto V
bF:
	ju = *(*int32)(unsafe.Add(a, uint32(k+16)))
	aK = int32(uint32(i) >> 24)
	cd = ju
	bd = n
	aL = base.I32_wrap_i64(int64(uint64(f)>>48)) & 255
	goto i
bM:
	jy = *(*int32)(unsafe.Add(a, uint32(dR)))
	bD = dR
	bE = 0
	dS = jy
	goto o
bG:
	dQ = 0
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
	if jx&32 == dQ {
		bD = dQ
		bE = gx
		dS = dQ
		goto o
	}
	dR = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if dR != 0 {
		goto bM
	}
	goto bH
bI:
	jz = *(*int32)(unsafe.Add(a, uint32(i+12)))
	gz = jz
	goto bJ
bK:
	jA = *(*int32)(unsafe.Add(a, uint32(ce+32)))
	gB = jA
	goto bL
W:
	if be != 0 {
		gJ = bb
		aQ = bG
		ay = dT
		aR = i
		aS = as
		aT = cf
		goto ab
	}
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	jC = base.B2i32(1073741824 <= uint32(aN))
	if 1073741824 <= uint32(aN) {
		ez = h
		eA = at
		eB = F
		eC = jC
		eD = bG
		eE = c
		cJ = aN
		eF = d
		eG = i
		eH = as
		eI = e
		fA = aq
		eJ = ac
		eK = cf
		eL = aM
		eM = bH
		fB = f
		eN = be
		goto aA
	}
	bI = aN << 2
	dU = as - (bI+15)&-16
	m.G0 = dU
	jD = base.B2i32(aN == 0)
	if aN == 0 {
		dV = jD
		goto p
	}
	jE = base.B2i32(bI == 0)
	if bI == 0 {
		dV = jE
		goto p
	}
	gE = 2
	gF = ac << (uint(gE) % 32)
	base.MemoryCopy(m, dU, gF+(bG<<(uint(gE)%32)+F), bI)
	dV = gF
p:
	jF = *(*int32)(unsafe.Add(a, uint32(d+8)))
	au = aM + 8
	av = jF
	aw = aN
	ax = dU
	aO = dV
	aP = bI
	goto X
Y:
	m.StepsLeft = b - 1
	Fn11293(m, h, g, av, ax, aw, au, at)
	a = m.M
	b = m.StepsLeft
	jH = m.G1
	if jH == 1 {
		G = h
		H = at
		I = g
		J = F
		K = au
		L = av
		N = c
		O = aw
		P = d
		Q = ax
		R = aO
		S = e
		Z = aq
		T = ac
		U = aP
		V = aM
		W = bH
		aa = f
		X = be
		Y = 3
		goto a
	}
	goto Z
aa:
	if e == 0 {
		goto bN
	}
	bJ = int32(uint32(c) >> 4)
bO:
	dW = 5120
	gG = bJ & 4
	if gG != 0 {
		ck = gG
		cl = bJ
		cm = au
		cn = av
		bL = dW
		co = aw
		cp = ax
		cq = aO
		cr = aP
		goto f
	}
	jK = *(*int32)(unsafe.Add(a, uint32(d+8)))
	gH = *(*int32)(unsafe.Add(a, uint32(jK)))
	ch = 786432
	gI = base.B2i32(gH&ch != ch)
	if gH&ch != ch {
		ck = gI
		cl = bJ
		cm = au
		cn = av
		bL = dW
		co = aw
		cp = ax
		cq = aO
		cr = aP
		goto f
	}
	bf = gI
	bg = bJ
	bh = au
	bi = av
	bj = dW
	bk = aw
	bl = ax
	bm = aO
	bn = aP
	goto c
bN:
	cg = *(*int32)(unsafe.Add(a, uint32(c+12)))
	jJ = base.B2i32(cg&8192 == 0)
	if cg&8192 == 0 {
		bJ = cg
		goto bO
	}
	bf = jJ
	bg = cg
	bh = au
	bi = av
	bj = c
	bk = aw
	bl = ax
	bm = aO
	bn = aP
	goto c
ac:
	jM = *(*int32)(unsafe.Add(a, uint32(d+8)))
	az = jM
	goto ad
ae:
	dX = 0
	m.StepsLeft = b - 1
	Fn11293(m, h, g, az, dX, dX, dX, at)
	a = m.M
	b = m.StepsLeft
	jO = m.G1
	if jO == 1 {
		G = h
		H = at
		I = g
		J = F
		K = az
		L = aQ
		N = c
		O = ay
		P = d
		Q = aR
		R = aS
		S = e
		Z = aq
		T = ac
		U = aT
		V = aM
		W = bH
		aa = f
		X = be
		Y = 4
		goto a
	}
	goto af
ag:
	gK = *(*int32)(unsafe.Add(a, uint32(ay)))
	jQ = base.B2i32(gK != 1)
	if gK != 1 {
		bf = jQ
		bg = at
		bh = az
		bi = aQ
		bj = c
		bk = ay
		bl = aR
		bm = aS
		bn = aT
		goto c
	}
	if e == 0 {
		goto bP
	}
	bK = int32(uint32(c) >> 4)
bQ:
	dY = 5121
	gL = bK & 4
	if gL != 0 {
		ck = gL
		cl = bK
		cm = az
		cn = aQ
		bL = dY
		co = ay
		cp = aR
		cq = aS
		cr = aT
		goto f
	}
	jS = *(*int32)(unsafe.Add(a, uint32(d+8)))
	gM = *(*int32)(unsafe.Add(a, uint32(jS)))
	cj = 786432
	gN = base.B2i32(gM&cj == cj)
	if gM&cj == cj {
		bf = gN
		bg = bK
		bh = az
		bi = aQ
		bj = dY
		bk = ay
		bl = aR
		bm = aS
		bn = aT
		goto c
	}
	gO = gN
	gP = bK
	gQ = dY
	goto ah
bP:
	ci = *(*int32)(unsafe.Add(a, uint32(c+12)))
	jR = base.B2i32(ci&8192 == 0)
	if ci&8192 == 0 {
		bK = ci
		goto bQ
	}
	bf = jR
	bg = ci
	bh = az
	bi = aQ
	bj = c
	bk = ay
	bl = aR
	bm = aS
	bn = aT
	goto c
ai:
	gR = d + 12
	*(*int32)(unsafe.Add(a, uint32(gR))) = bL
	gS = gR
	goto aj
ak:
	cs = *(*int32)(unsafe.Add(a, uint32(g+4)))
	dZ = 0
	dt = *(*int64)(unsafe.Add(a, uint32(cs+16)))
	ct = base.I32_wrap_i64(dt)
	h7 = dt & 1
	if h7 == 0 {
		goto bR
	}
	gT = cs + 17
bS:
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(gT))))
	if jV&2 != 0 {
		goto bT
	}
	g4 = dZ
bU:
	m.G0 = u
	m.StepsLeft = b
	return g4
bR:
	gT = ct
	goto bS
bT:
	if h7 == 0 {
		goto bV
	}
	d0 = int32(uint32(ct) >> 24)
	d1 = base.I32_wrap_i64(int64(uint64(dt) >> 56))
bW:
	d2 = d1 - ac
	if 0 < d2 {
		goto bX
	}
	fv = dt
bY:
	g1 = base.I32_wrap_i64(fv)
	if g1&1 == 0 {
		goto bZ
	}
	g2 = base.I32_wrap_i64(int64(uint64(fv) >> 56))
b0:
	jZ = *(*int32)(unsafe.Add(a, uint32(cs)))
	g3 = 2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ+(g2^-1)<<(uint(g3)%32)+ac<<(uint(g3)%32))))
	g4 = j0
	goto bU
bV:
	jW = *(*int32)(unsafe.Add(a, uint32(ct+8)))
	jX = *(*int32)(unsafe.Add(a, uint32(ct+12)))
	d0 = jW
	d1 = jX
	goto bW
bX:
	gU = d2 & 7
	if uint32(ac-d1) <= 4294967288 {
		goto b1
	}
	gY = dZ
b2:
	d4 = 2
	d5 = F + (d0<<(uint(d4)%32) + gY<<(uint(d4)%32) + ac<<(uint(d4)%32))
	gZ = gU
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(d5))) = 2
	g0 = gZ - 1
	if g0 != 0 {
		d5 = d5 + 4
		gZ = g0
		goto b3
	}
b4:
	l7 = *(*int64)(unsafe.Add(a, uint32(cs+16)))
	fv = l7
	goto bY
b1:
	gV = 2
	bo = F + d0<<(uint(gV)%32) + ac<<(uint(gV)%32)
	gW = dZ
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	du = 8589934594
	*(*int64)(unsafe.Add(a, uint32(bo))) = du
	*(*int64)(unsafe.Add(a, uint32(bo+24))) = du
	*(*int64)(unsafe.Add(a, uint32(bo+16))) = du
	gX = 8
	*(*int64)(unsafe.Add(a, uint32(bo+gX))) = du
	d3 = gW - gX
	if 0-d2&2147483640 != d3 {
		bo = bo + 32
		gW = d3
		goto b5
	}
	if gU == 0 {
		goto b4
	}
	gY = 0 - d3
	goto b2
bZ:
	jY = *(*int32)(unsafe.Add(a, uint32(g1+12)))
	g2 = jY
	goto b0
am:
	g5 = 0
	j2 = m.G1
	if j2 == 2 {
		goto b6
	}
	g6 = g5
b7:
	j9 = m.G1
	if j9 == 2 {
		goto b8
	}
	g7 = g5
b9:
	kg = m.G1
	if kg == 0 {
		goto ca
	}
	em = g6
cb:
	ki = m.G1
	ha = 0
	if base.B2i32(ki == ha)|base.B2i32(g7 == ha) != 0 {
		goto cc
	}
cd:
	kk = m.G1
	if kk == 0 {
		goto ce
	}
cf:
	kv = m.G1
	if kv == 1 {
		G = d6
		H = d7
		I = g
		J = d8
		K = d9
		L = ea
		N = eb
		O = ec
		P = ed
		Q = ee
		R = ef
		S = eg
		Z = fw
		T = eh
		U = ei
		V = ej
		W = ek
		aa = fx
		X = el
		Y = 5
		goto a
	}
	goto an
b6:
	j3 = m.G2
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = j5 - 4
	j6 = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	g6 = j8
	goto b7
cg:
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(km))) = 0
	kn = m.G2
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	hc = 4
	*(*int32)(unsafe.Add(a, uint32(kn))) = kp + hc
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = em
	ks = m.G2
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = ku + hc
	goto cf
b8:
	ka = m.G2
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = kc - 4
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	g7 = kf
	goto b9
ca:
	kh = m.G0
	g8 = kh - 16
	m.G0 = g8
	g9 = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(g8)+12)) = g9
	em = g9
	goto cb
cc:
	hb = 1
	m.StepsLeft = b - 1
	Fn10840(m, em, hb)
	a = m.M
	b = m.StepsLeft
	kj = m.G1
	if kj == hb {
		goto cg
	}
	goto cd
ce:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	ky = *(*int32)(unsafe.Add(a, uint32(cw+8)))
	cx = ky
	goto ar
as:
	m.StepsLeft = b - 1
	Fn11297(m, cu, g, cx, cv, bM, bM)
	a = m.M
	b = m.StepsLeft
	kA = m.G1
	if kA == 1 {
		G = cu
		H = cv
		I = g
		J = cx
		K = en
		L = eo
		N = ep
		O = bM
		P = cw
		Q = eq
		R = er
		S = es
		Z = fy
		T = et
		U = eu
		V = ev
		W = ew
		aa = fz
		X = ex
		Y = 6
		goto a
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	kD = *(*int32)(unsafe.Add(a, uint32(bP+8)))
	cI = kD
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn11297(m, bN, g, cI, bQ, bO, bR)
	a = m.M
	b = m.StepsLeft
	kF = m.G1
	if kF == 1 {
		G = bN
		H = cI
		I = g
		J = cy
		K = cz
		L = cA
		N = cB
		O = bO
		P = bP
		Q = bQ
		R = bR
		S = cC
		Z = dv
		T = cD
		U = cE
		V = cF
		W = cG
		aa = dw
		X = cH
		Y = 7
		goto a
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	he = 0
	kI = m.G1
	if kI == 2 {
		goto ch
	}
	eO = 4
	hg = he
ci:
	kP = m.G1
	if kP == 2 {
		goto cj
	}
	hh = he
ck:
	kW = m.G1
	if kW == 0 {
		goto cl
	}
	eP = eO
	eQ = hg
cm:
	kZ = m.G1
	hi = 0
	if base.B2i32(kZ == hi)|base.B2i32(hh == hi) != 0 {
		goto cn
	}
co:
	k1 = m.G1
	if k1 == 0 {
		goto cp
	}
cq:
	lb = m.G1
	if lb == 1 {
		G = ez
		H = eA
		I = g
		J = eB
		K = eC
		L = eD
		N = eE
		O = cJ
		P = eF
		Q = eG
		R = eH
		S = eI
		Z = fA
		T = eJ
		U = eK
		V = eL
		W = eM
		aa = fB
		X = eN
		Y = 8
		goto a
	}
	goto aC
ch:
	kJ = m.G2
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = kL - 8
	kM = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(kM)))
	kN = *(*int32)(unsafe.Add(a, uint32(hf)))
	kO = *(*int32)(unsafe.Add(a, uint32(hf)+4))
	eO = kN
	hg = kO
	goto ci
cr:
	k2 = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k3))) = 0
	k4 = m.G2
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = k6 + 4
	k7 = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = eP
	*(*int32)(unsafe.Add(a, uint32(hj)+4)) = eQ
	k8 = m.G2
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = la + 8
	goto cq
cj:
	kQ = m.G2
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	*(*int32)(unsafe.Add(a, uint32(kQ))) = kS - 4
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	hh = kV
	goto ck
cl:
	kX = m.G0
	cK = kX - 16
	m.G0 = cK
	*(*int32)(unsafe.Add(a, uint32(cK))) = eO
	*(*int32)(unsafe.Add(a, uint32(cK)+4)) = cJ
	kY = *(*int32)(unsafe.Add(a, _consts[82]))
	eP = kY
	eQ = cK
	goto cm
cn:
	m.StepsLeft = b - 1
	Fn5082(m, eP, 25350337, eQ)
	a = m.M
	b = m.StepsLeft
	k0 = m.G1
	if k0 == 1 {
		goto cr
	}
	goto co
cp:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	if cL != 0 {
		aU = eR
		aV = cL
		ak = eS
		aW = eT
		aA = eU
		aX = cM
		aY = eV
		aZ = eW
		ad = eX
		al = eY
		a0 = eZ
		a7 = fC
		a1 = e0
		a2 = e1
		a3 = e2
		a4 = e3
		a8 = fD
		a5 = e4
		goto b
	}
	hk = int32(uint32(cM) >> 4)
	goto aG
aI:
	e5 = 5122
	hn = bS & 4
	if hn != 0 {
		c0 = hn
		bU = e5
		c1 = cN
		c2 = cO
		c3 = cP
		c4 = bS
		c5 = cQ
		bV = bT
		c6 = cR
		c7 = cS
		c8 = cT
		dz = dx
		c9 = cU
		da = cV
		db = cW
		dc = cX
		dA = dy
		dd = cY
		goto g
	}
	lf = *(*int32)(unsafe.Add(a, uint32(bT+8)))
	ho = *(*int32)(unsafe.Add(a, uint32(lf)))
	cZ = 786432
	hp = base.B2i32(ho&cZ == cZ)
	if ho&cZ == cZ {
		aU = hp
		aV = e5
		ak = cN
		aW = cO
		aA = cP
		aX = bS
		aY = cQ
		aZ = bT
		ad = cR
		al = cS
		a0 = cT
		a7 = dx
		a1 = cU
		a2 = cV
		a3 = cW
		a4 = cX
		a8 = dy
		a5 = cY
		goto b
	}
	hq = hp
	hr = e5
	goto aJ
aK:
	hs = bV + 12
	*(*int32)(unsafe.Add(a, uint32(hs))) = bU
	ht = hs
	goto aL
aM:
	e6 = al - ad
	if e6 <= 0 {
		goto q
	}
	hu = e6 & 7
	hv = 0
	if uint32(ad-al) <= 4294967288 {
		goto cs
	}
	hy = hv
ct:
	hz = 2
	hA = hu
	e8 = ak + (hy<<(uint(hz)%32) + ad<<(uint(hz)%32))
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(e8))) = 2
	hB = hA - 1
	if hB != 0 {
		hA = hB
		e8 = e8 + 4
		goto cu
	}
q:
	hC = *(*int32)(unsafe.Add(a, uint32(g+4)))
	h8 = *(*int64)(unsafe.Add(a, uint32(hC+16)))
	hD = base.I32_wrap_i64(h8)
	if hD&1 == 0 {
		goto cv
	}
	hE = base.I32_wrap_i64(int64(uint64(h8) >> 56))
cw:
	lj = *(*int32)(unsafe.Add(a, uint32(hC)))
	hF = 2
	lk = *(*int32)(unsafe.Add(a, uint32(lj+(hE^-1)<<(uint(hF)%32)+aA<<(uint(hF)%32))))
	m.G0 = u
	m.StepsLeft = b
	return lk
cs:
	bp = ak + ad<<2
	hw = hv
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = 8589934594
	*(*int64)(unsafe.Add(a, uint32(bp))) = dB
	*(*int64)(unsafe.Add(a, uint32(bp+24))) = dB
	*(*int64)(unsafe.Add(a, uint32(bp+16))) = dB
	hx = 8
	*(*int64)(unsafe.Add(a, uint32(bp+hx))) = dB
	e7 = hw + hx
	if e7 != e6&2147483640 {
		bp = bp + 32
		hw = e7
		goto cx
	}
	if hu == 0 {
		goto q
	}
	hy = e7
	goto ct
cv:
	li = *(*int32)(unsafe.Add(a, uint32(hD+12)))
	hE = li
	goto cw
aN:
	if ar == 0 {
		goto cy
	}
	hG = an + 17
cz:
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(hG)+1)))
	bW = base.B2i32(lm&32 == 0)
	goto aO
cy:
	hG = ap
	goto cz
aP:
	if bW != 0 {
		fo = a6
		fp = am
		fq = g
		fr = y
		hZ = z
		h0 = an
		goto a9
	}
	de = base.B2i32(ae == 0)
	goto aQ
aR:
	if de == 0 {
		goto cA
	}
	bX = *(*int32)(unsafe.Add(a, uint32(s+12)))
	lp = base.B2i32(bX&8192 == 0)
	if bX&8192 == 0 {
		hL = lp
		fb = am
		fc = g
		fd = bX
		goto aW
	}
	df = *(*int32)(unsafe.Add(a, uint32(s+16)))
	lq = *(*int32)(unsafe.Add(a, uint32(am)))
	dg = *(*int32)(unsafe.Add(a, uint32(lq+8)))
	if dg&1 != 0 {
		goto cB
	}
	lr = *(*int32)(unsafe.Add(a, uint32(dg+16)))
	e9 = lr
cC:
	ls = base.B2i32(e9 == df)
	if e9 == df {
		fa = ls
		ag = dg
		br = df
		bs = bX
		goto k
	}
	lt = *(*int32)(unsafe.Add(a, uint32(s+4)))
	lu = *(*int32)(unsafe.Add(a, uint32(s+8)))
	dh = lu
	di = lt
	dj = df
	dk = bX
	goto aS
cA:
	fa = de
	ag = s
	br = g
	bs = an
	goto k
cB:
	e9 = int32(uint32(dg)>>1) & 7
	goto cC
aT:
	m.StepsLeft = b - 1
	lw = Fn11299(m, dh, dk, dj, di)
	a = m.M
	b = m.StepsLeft
	lx = m.G1
	if lx == 1 {
		G = dh
		H = di
		I = dj
		J = y
		K = z
		L = bW
		N = s
		O = dk
		P = ao
		Q = ap
		R = aB
		S = ae
		Z = ar
		T = aC
		U = aD
		V = aE
		W = aF
		aa = aH
		X = aG
		Y = 9
		goto a
	}
	hH = lw
	goto aU
aV:
	if ag&1 != 0 {
		goto cD
	}
	lz = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+2)))
	hJ = lz & 4
	if hJ != 0 {
		hQ = hJ
		bt = ag
		hR = br
		fe = bs
		goto aZ
	}
	hK = y + z<<2 - 4
	*(*int32)(unsafe.Add(a, uint32(hK))) = ag
	if ae != 0 {
		fi = hK
		fj = ag
		fk = br
		fl = y
		fm = z
		fn = bs
		goto l
	}
	m.G0 = u
	m.StepsLeft = b
	return 0
cD:
	hI = y + z<<2 - 4
	*(*int32)(unsafe.Add(a, uint32(hI))) = ag
	if ae != 0 {
		fi = hI
		fj = ag
		fk = br
		fl = y
		fm = z
		fn = bs
		goto l
	}
	m.G0 = u
	m.StepsLeft = b
	return 0
aX:
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	hN = base.B2i32(hM&4 == 0)
	if hM&4 == 0 {
		hT = hN
		hU = fb
		hV = fc
		fg = y
		fh = z
		hW = fd
		goto a5
	}
	hO = hN
	hP = s
	goto aY
a0:
	hS = 4
	lC = *(*int32)(unsafe.Add(a, uint32(bt+8)))
	lD = *(*int32)(unsafe.Add(a, uint32(bt+12)))
	lE = *(*int32)(unsafe.Add(a, uint32(bt+16)))
	lF = *(*int32)(unsafe.Add(a, uint32(bt+hS)))
	dl = y + z<<2 - hS
	dm = lF
	dn = lC
	do = lD
	dp = lE
	goto a1
a2:
	m.StepsLeft = b - 1
	lH = Fn11299(m, dn, do, dp, dm)
	a = m.M
	b = m.StepsLeft
	lI = m.G1
	if lI == 1 {
		G = dl
		H = dm
		I = dn
		J = do
		K = dp
		L = bW
		N = s
		O = fe
		P = ao
		Q = ap
		R = aB
		S = ae
		Z = ar
		T = aC
		U = aD
		V = aE
		W = aF
		aa = aH
		X = aG
		Y = 10
		goto a
	}
	ff = lH
	goto a3
a4:
	*(*int32)(unsafe.Add(a, uint32(dl))) = ff
	m.G0 = u
	m.StepsLeft = b
	return 0
a6:
	hX = fg + fh<<2 - 4
	*(*int32)(unsafe.Add(a, uint32(hX))) = s
	hY = hX
	goto a7
a8:
	*(*int32)(unsafe.Add(a, uint32(ao+12))) = 5123
	m.G0 = u
	m.StepsLeft = b
	return 0
ba:
	m.StepsLeft = b - 1
	lN = Fn11301(m, fo, fq, fp, s, fr, 0)
	a = m.M
	b = m.StepsLeft
	lO = m.G1
	if lO == 1 {
		G = fo
		H = fp
		I = fq
		J = fr
		K = hZ
		L = bW
		N = s
		O = h0
		P = ao
		Q = ap
		R = aB
		S = ae
		Z = ar
		T = aC
		U = aD
		V = aE
		W = aF
		aa = aH
		X = aG
		Y = 11
		goto a
	}
	h1 = lN
	goto bb
bc:
	m.G0 = u
	m.StepsLeft = b
	return h1
}
func Fn12100(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, gL, gM, gN, gO, gP, h, gQ, gR, gS, gT, gU, gV, gW, gX, gY int32
	var gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he int32
	var hf, hg, hh, d, el, em, cH, cI, cJ, cK, cL, en, cM, cN, cO, cP int32
	var cQ, eo, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, hi int32
	var hj, hk, hl, hm, hn, ho, r, hp, hq, bv, ep, eq, er, b, c4, am int32
	var a5, hr, es, hs, ht, et, f, j, k, l, n, o, p, q, s, t int32
	var u, v, w, x, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, hu, eE int32
	var c5, c6, aa, ab, aN, ac, ad, ae, af, ag, hv, eF, Z, a6, hw, hx int32
	var hy, eG, hz, c7, hA, hB, bw, a7, c8, hC, eH, hD, hE, eI, c9, eJ int32
	var eK, da, db, dc, hF, hG, hH, bx, eL, eM, eN, by, a8, e, hI, a9 int32
	var hJ, eO, dd, ah, de, df, dg, dh, di, dj, hK, hL, bz, hM, hN, eP int32
	var eQ, hO, eR, eS, hP, eT, eU, hQ, eV, eW, aS, bA, ba, aT, an, ao int32
	var ap, aq, hR, dk, hS, hT, hU, hV, hW, ar, hX, hY, hZ, h0, h1, h2 int32
	var h3, h4, h5, bB, dl, dm, dn, do, dp, dq, dr, eX, h6, h7, h8, h9 int32
	var ia, ib, ic, eY, id, eZ, aO, e0, ie, ig, ds, e1, e2, bC, ih, e3 int32
	var ii, ij, e4, ai, ik, il, im, in, io, ip, iq, ir, as, is, it, iu int32
	var e5, iv, at, iw, ix, iy, iz, bb, dt, e6, du, e7, bc, bD, bE, iA int32
	var iB, iC, dv, dw, dx, dy, dz, dA, bd, aU, iD, e8, iE, e9, fa, fb int32
	var iF, dB, dC, fc, fd, fe, ff, fg, dD, iG, fh, iH, fi, fj, iI, fk int32
	var iJ, aV, aW, bF, aX, aY, aZ, a0, iK, dE, iL, iM, iN, iO, iP, au int32
	var iQ, iR, iS, iT, iU, iV, iW, iX, iY, bG, dF, dG, dH, dI, dJ, dK int32
	var dL, fl, iZ, i0, i1, i2, i3, i4, i5, fm, i6, fn, aP, fo, i7, i8 int32
	var dM, fp, fq, bH, i9, fr, ja, jb, fs, aj, jc, jd, je, jf, jg, jh int32
	var ji, jj, av, jk, jl, jm, ft, jn, bI, jo, jp, jq, jr, fu, fv, be int32
	var fw, fx, fy, fz, js, fA, fB, jt, fC, fD, fE, ju, fF, fG, bJ, bK int32
	var bL, bM, bN, bO, bP, bQ, jv, dN, jw, jx, jy, jz, jA, aw, jB, jC int32
	var jD, jE, jF, jG, jH, jI, jJ, bR, dO, dP, dQ, dR, dS, dT, dU, fH int32
	var jK, jL, jM, jN, jO, jP, jQ, fI, jR, fJ, aQ, fK, jS, jT, dV, fL int32
	var fM, bS, jU, fN, jV, jW, fO, ak, jX, jY, jZ, j0, j1, j2, j3, j4 int32
	var ax, j5, j6, j7, fP, j8, ay, j9, ka, fQ, fR, kb, fS, fT, kc, fU int32
	var fV, kd, fW, fX, a1, bT, bf, a2, az, aA, aB, aC, ke, dW, kf, kg int32
	var kh, ki, kj, aD, kk, kl, km, kn, ko, kp, kq, kr, ks, bU, dX, dY int32
	var dZ, d0, d1, d2, d3, fY, kt, ku, kv, kw, kx, ky, kz, fZ, kA, f0 int32
	var aR, f1, kB, kC, d4, f2, f3, bV, kD, f4, kE, kF, f5, al, kG, kH int32
	var kI, kJ, kK, kL, kM, kN, aE, kO, kP, kQ, f6, kR, aF, kS, kT, kU int32
	var kV, d5, f7, bW, bg, a3, kW, f8, bX, kX, kY, kZ, k0, f9, bh, k1 int32
	var ga, bi, bY, k2, gb, gc, bZ, k3, k4, gd, ge, k5, gf, b0, bj, bk int32
	var bl, bm, bn, bo, bp, bq, k6, gg, gh, gi, gj, d6, aG, aH, aI, aJ int32
	var aK, aL, aM, k7, k8, b1, k9, a4, b2, la, d7, lb, lc, br, ld, le int32
	var lf, gk, b3, lg, b4, lh, bs, li, lj, lk, gl, ll, gm, lm, bt, bu int32
	var b5, ln, lo, lp, gn, gp, gq, gr, gs, gt, gu, gv, gw, lq, gx, gy int32
	var b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, lr, ls, lt, gz, d8, d9 int32
	var ea, gA, eb, ec, ed, ee, ef, lu, gB, lv, cg, ch, lw, lx, ly, gC int32
	var gD, eg, eh, ei, ci, cj, ck, cl, cm, cn, co, lz, cp, cq, cr, lA int32
	var lB, lC, ej, lD, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, lE int32
	var gE, lF, lG, lH, lI, lJ, lK, lL, gF, lM, lN, lO, lP, lQ, lR, lS int32
	var gG, lT, lU, ek, lV, gH, gI, lW, lX, lY, lZ, l1, l2, l3, l4, gJ int32
	var l5, l6, l7, l8, l9, ma, mb, y, z, A, B, C, D, E, F, G int32
	var H, I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X int32
	var Y, mc, md, me, mf, mg, mh, i, mi, mj, mk int32
	var ml, gK, mm, cD, mn, mo, mp, mq, mr, ms, mt, mu, cE, mv, mw, mx int64
	var my, mz, mA, mB, mC, cF, mD, mE, mF, mG, mH, mI, mJ, mK, cG, mL int64
	var mM, mN, mO, mP, mQ, mR, mS, mT int64
	_ = lW
	g = 0
	gL = m.G1
	if gL == 2 {
		goto p
	}
	d = l0
	el = g
	em = g
	cH = g
	cI = g
	cJ = g
	cK = g
	cL = g
	en = g
	cM = g
	cN = g
	cO = g
	cP = g
	cQ = g
	eo = g
	cR = g
	cS = g
	cT = g
	cU = g
	cV = g
	cW = g
	cX = g
	cY = g
	cZ = g
	c0 = g
	c1 = g
	c2 = g
	c3 = g
q:
	hi = m.G1
	if hi == 2 {
		goto r
	}
	r = g
s:
	hp = m.G1
	if hp == 0 {
		goto t
	}
	b = el
	c4 = em
	am = en
	a5 = eo
u:
	hr = m.G1
	es = 0
	if base.B2i32(hr == es)|base.B2i32(r == es) != 0 {
		goto v
	}
w:
	ht = m.G1
	if ht == 0 {
		goto x
	}
	et = cK
	f = cM
	j = cQ
	k = cR
	l = cS
	n = cT
	o = cU
	p = cV
	q = cW
	s = cY
	t = cZ
	u = c0
	v = c1
	w = c2
	x = c3
y:
	eu = c4
	ev = cH
	ew = cI
	ex = cJ
	ey = et
	ez = cL
	eA = cN
	eB = cO
	eC = cP
	eD = cX
z:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	hu = m.G1
	if hu != 0 {
		goto A
	}
	eE = 0
B:
	c5 = eu
	c6 = ev
	aa = eE
	ab = ex
	aN = ey
	ac = ez
	ad = eA
	ae = eB
	af = eC
	ag = eD
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	hv = m.G1
	if hv == 0 {
		goto C
	}
	Z = c5
	a6 = c6
D:
	hw = m.G1
	if hw == 0 {
		goto E
	}
	bw = Z
	a7 = a6
	c8 = aN
F:
	hC = m.G1
	if base.B2i32(hC == 0)|base.B2i32(r == 1) != 0 {
		goto G
	}
H:
	hE = m.G1
	if hE == 0 {
		goto I
	}
	eJ = bw
	eK = a7
	da = c8
J:
	db = eJ
	dc = eK
K:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	hF = m.G1
	if base.B2i32(hF == 0)|base.B2i32(r == 2) != 0 {
		goto L
	}
M:
	hH = m.G1
	if hH == 0 {
		goto N
	}
	eM = db
	eN = dc
O:
	by = eM
	a8 = eN
	e = da
e:
	hI = m.G1
	if hI != 0 {
		goto P
	}
	a9 = by - 154
Q:
	hJ = m.G1
	if hJ == 0 {
		goto R
	}
S:
	eO = a9
	dd = a8
	ah = aa
	de = ab
	df = ac
	dg = ad
	dh = ae
	di = af
	dj = ag
T:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	hK = m.G1
	if hK == 0 {
		goto U
	}
	bz = eO
V:
	hM = m.G1
	if hM == 0 {
		goto W
	}
	aS = bz
	bA = dd
	ba = de
	aT = df
	an = dg
	ao = dh
	ap = di
	aq = dj
X:
	hR = m.G1
	if base.B2i32(hR == 0)|base.B2i32(r == 3) != 0 {
		goto Y
	}
	at = bA
Z:
	iw = m.G1
	if iw == 0 {
		goto aa
	}
ab:
	ix = m.G1
	if base.B2i32(ix == 0)|base.B2i32(r == 4) != 0 {
		goto ac
	}
ad:
	iz = m.G1
	if iz == 0 {
		goto ae
	}
	bc = aS
	bD = ba
	bE = aT
af:
	iA = m.G1
	if base.B2i32(iA == 0)|base.B2i32(r == 5) != 0 {
		goto ag
	}
ah:
	iC = m.G1
	if iC == 0 {
		b0 = bc
		bj = at
		bk = ah
		bl = bD
		bm = bE
		bn = an
		bo = ao
		bp = ap
		bq = aq
		goto b
	}
	dv = bc
	dw = at
	dx = bD
	dy = bE
	dz = an
	dA = ao
	bd = ap
	aU = aq
ai:
	iD = m.G1
	if iD == 0 {
		goto aj
	}
	aV = dv
	aW = dw
	bF = ah
	aX = dx
	aY = dy
	aZ = dz
	a0 = dA
ak:
	iK = m.G1
	if base.B2i32(iK == 0)|base.B2i32(r == 6) != 0 {
		goto al
	}
	bI = bF
am:
	jo = m.G1
	if jo == 0 {
		goto an
	}
ao:
	jp = m.G1
	if base.B2i32(jp == 0)|base.B2i32(r == 7) != 0 {
		goto ap
	}
aq:
	jr = m.G1
	if jr == 0 {
		b0 = aV
		bj = aW
		bk = bI
		bl = aX
		bm = aY
		bn = aZ
		bo = a0
		bp = bd
		bq = aU
		goto b
	}
	fu = aV
	fv = aW
	be = bI
	fw = aX
	fx = aY
	fy = aZ
	fz = a0
ar:
	js = m.G1
	if js == 0 {
		goto as
	}
	bJ = fu
	bK = fv
	bL = be
	bM = fw
	bN = fx
	bO = fy
	bP = fz
	bQ = bd
at:
	jv = m.G1
	if base.B2i32(jv == 0)|base.B2i32(r == 8) != 0 {
		goto au
	}
	ay = bM
av:
	j9 = m.G1
	if j9 == 0 {
		goto aw
	}
	a1 = bJ
	bT = bK
	bf = bL
	a2 = bN
	az = bO
	aA = bP
	aB = bQ
	aC = aU
ax:
	ke = m.G1
	if base.B2i32(ke == 0)|base.B2i32(r == 9) != 0 {
		goto ay
	}
	aF = bT
az:
	kS = m.G1
	if kS == 0 {
		goto aA
	}
aB:
	kT = m.G1
	if base.B2i32(kT == 0)|base.B2i32(r == 10) != 0 {
		goto aC
	}
aD:
	kV = m.G1
	if kV == 0 {
		goto aE
	}
	bW = a1
	bg = bf
	a3 = a2
aF:
	kW = m.G1
	if kW == 0 {
		goto aG
	}
	bX = bW
aH:
	kX = m.G1
	if base.B2i32(kX == 0)|base.B2i32(r == 11) != 0 {
		goto aI
	}
aJ:
	kZ = m.G1
	if kZ == 0 {
		goto aK
	}
	f9 = bX
aL:
	bh = f9
aM:
	k1 = m.G1
	if k1 == 0 {
		goto aN
	}
	bi = bg
	bY = ay
aO:
	k2 = m.G1
	if k2 == 0 {
		goto aP
	}
	bZ = bh
aQ:
	k3 = m.G1
	if base.B2i32(k3 == 0)|base.B2i32(r == 12) != 0 {
		goto aR
	}
aS:
	gd = bZ
	ge = aF
aT:
	k5 = m.G1
	if k5 != 0 {
		goto aU
	}
	gf = 0
aV:
	b0 = gd
	bj = ge
	bk = gf
	bl = bY
	bm = a3
	bn = az
	bo = aA
	bp = aB
	bq = aC
b:
	k6 = m.G1
	if k6 == 0 {
		goto aW
	}
	gi = b0
aX:
	gj = gi
	d6 = bj
	aG = bk
	aH = bl
	aI = bm
	aJ = bn
	aK = bo
	aL = bp
	aM = bq
aY:
	k7 = m.G1
	if k7 == 0 {
		goto aZ
	}
	b1 = gj
a0:
	k9 = m.G1
	if k9 == 0 {
		goto a1
	}
	a4 = b1
	b2 = d6
a2:
	la = m.G1
	if base.B2i32(la == 0)|base.B2i32(r == 13) != 0 {
		goto a3
	}
	br = b2
a4:
	ld = m.G1
	if base.B2i32(ld == 0)|base.B2i32(r == 14) != 0 {
		goto a5
	}
a6:
	lf = m.G1
	if lf == 0 {
		goto a7
	}
	gk = a4
	b3 = br
a8:
	lg = m.G1
	if lg != 0 {
		goto a9
	}
	b4 = base.B2i32(aG == 0)
ba:
	lh = m.G1
	if lh == 0 {
		goto bb
	}
	bs = b4
bc:
	li = m.G1
	if base.B2i32(li == 0)|base.B2i32(r == 15) != 0 {
		goto bd
	}
be:
	lk = m.G1
	if lk == 0 {
		eu = bs
		ev = b3
		ew = aG
		ex = aH
		ey = e
		ez = aI
		eA = aJ
		eB = aK
		eC = aL
		eD = aM
		goto z
	}
	gl = bs
bf:
	ll = m.G1
	if ll == 0 {
		goto bg
	}
	bt = gl
	bu = b3
	b5 = aG
bh:
	ln = m.G1
	if base.B2i32(ln == 0)|base.B2i32(r == 16) != 0 {
		goto bi
	}
bj:
	lp = m.G1
	if lp == 0 {
		goto bk
	}
	gn = bt
	gp = bu
	gq = b5
	gr = aH
	gs = aI
	gt = aJ
	gu = aK
	gv = aL
	gw = aM
bl:
	lq = m.G1
	if lq == 0 {
		goto bm
	}
	gy = gn
bn:
	b6 = gy
	b7 = gp
	b8 = gq
	b9 = gr
	ca = e
	cb = gs
	cc = gt
	cd = gu
	ce = gv
	cf = gw
bo:
	lr = m.G1
	if base.B2i32(lr == 0)|base.B2i32(r == 17) != 0 {
		goto bp
	}
bq:
	lt = m.G1
	if lt == 0 {
		eg = b6
		eh = b7
		ei = b8
		ci = b9
		cj = ca
		ck = cb
		cl = cc
		cm = cd
		cn = ce
		co = cf
		goto f
	}
	gz = b6
	d8 = b7
	d9 = b8
	ea = b9
	gA = ca
	eb = cb
	ec = cc
	ed = cd
	ee = ce
	ef = cf
br:
	lu = m.G1
	if lu == 0 {
		goto bs
	}
	cg = gz
	ch = gA
bt:
	lw = m.G1
	if base.B2i32(lw == 0)|base.B2i32(r == 18) != 0 {
		goto bu
	}
bv:
	ly = m.G1
	if ly == 0 {
		goto bw
	}
	gD = cg
bx:
	eg = gD
	eh = d8
	ei = d9
	ci = ea
	cj = ch
	ck = eb
	cl = ec
	cm = ed
	cn = ee
	co = ef
f:
	lz = m.G1
	if lz == 0 {
		goto by
	}
	cp = eg
	cq = eh
	cr = ei
bz:
	lA = m.G1
	if base.B2i32(lA == 0)|base.B2i32(r == 19) != 0 {
		goto bA
	}
	ej = d
bB:
	lD = m.G1
	if lD == 0 {
		goto bC
	}
	cs = ej
	ct = cp
	cu = cq
	cv = cr
	cw = ci
	cx = cj
	cy = ck
	cz = cl
	cA = cm
	cB = cn
	cC = co
c:
	lE = m.G1
	if base.B2i32(lE == 0)|base.B2i32(r == 20) != 0 {
		goto bD
	}
bE:
	mb = m.G1
	if mb == 0 {
		goto bF
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO - 112
	gP = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(gP)))
	gQ = *(*int32)(unsafe.Add(a, uint32(h)))
	gR = *(*int32)(unsafe.Add(a, uint32(h)+8))
	gS = *(*int32)(unsafe.Add(a, uint32(h)+16))
	gT = *(*int32)(unsafe.Add(a, uint32(h)+20))
	gU = *(*int32)(unsafe.Add(a, uint32(h)+24))
	gV = *(*int32)(unsafe.Add(a, uint32(h)+28))
	gW = *(*int32)(unsafe.Add(a, uint32(h)+32))
	gX = *(*int32)(unsafe.Add(a, uint32(h)+36))
	gY = *(*int32)(unsafe.Add(a, uint32(h)+40))
	gZ = *(*int32)(unsafe.Add(a, uint32(h)+44))
	g0 = *(*int32)(unsafe.Add(a, uint32(h)+48))
	g1 = *(*int32)(unsafe.Add(a, uint32(h)+52))
	g2 = *(*int32)(unsafe.Add(a, uint32(h)+56))
	g3 = *(*int32)(unsafe.Add(a, uint32(h)+60))
	g4 = *(*int32)(unsafe.Add(a, uint32(h)+64))
	g5 = *(*int32)(unsafe.Add(a, uint32(h)+68))
	g6 = *(*int32)(unsafe.Add(a, uint32(h)+72))
	g7 = *(*int32)(unsafe.Add(a, uint32(h)+76))
	g8 = *(*int32)(unsafe.Add(a, uint32(h)+80))
	g9 = *(*int32)(unsafe.Add(a, uint32(h)+84))
	ha = *(*int32)(unsafe.Add(a, uint32(h)+88))
	hb = *(*int32)(unsafe.Add(a, uint32(h)+92))
	hc = *(*int32)(unsafe.Add(a, uint32(h)+96))
	hd = *(*int32)(unsafe.Add(a, uint32(h)+100))
	he = *(*int32)(unsafe.Add(a, uint32(h)+104))
	hf = *(*int32)(unsafe.Add(a, uint32(h)+108))
	hg = *(*int32)(unsafe.Add(a, uint32(h)+12))
	hh = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = gQ
	el = hh
	em = gR
	cH = hg
	cI = gS
	cJ = gT
	cK = gU
	cL = gV
	en = gW
	cM = gX
	cN = gY
	cO = gZ
	cP = g0
	cQ = g1
	eo = g2
	cR = g3
	cS = g4
	cT = g5
	cU = g6
	cV = g7
	cW = g8
	cX = g9
	cY = ha
	cZ = hb
	c0 = hc
	c1 = hd
	c2 = he
	c3 = hf
	goto q
a:
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(md))) = Y
	me = m.G2
	mf = m.G2
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	*(*int32)(unsafe.Add(a, uint32(me))) = mg + 4
	mh = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(mh)))
	*(*int32)(unsafe.Add(a, uint32(i))) = y
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = am
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = G
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = a5
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = K
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = L
	*(*int32)(unsafe.Add(a, uint32(i)+68)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+72)) = O
	*(*int32)(unsafe.Add(a, uint32(i)+76)) = P
	*(*int32)(unsafe.Add(a, uint32(i)+80)) = Q
	*(*int32)(unsafe.Add(a, uint32(i)+84)) = R
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = S
	*(*int32)(unsafe.Add(a, uint32(i)+92)) = T
	*(*int32)(unsafe.Add(a, uint32(i)+96)) = U
	*(*int32)(unsafe.Add(a, uint32(i)+100)) = V
	*(*int32)(unsafe.Add(a, uint32(i)+104)) = W
	*(*int32)(unsafe.Add(a, uint32(i)+108)) = X
	mi = m.G2
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	*(*int32)(unsafe.Add(a, uint32(mi))) = mk + 112
	m.StepsLeft = c
	return 0
r:
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl - 4
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	r = ho
	goto s
t:
	hq = m.G0
	bv = hq - 240
	m.G0 = bv
	ep = d + 204
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(bv)+208)) = eq
	er = d + 196
	ml = *(*int64)(unsafe.Add(a, uint32(er)))
	*(*int64)(unsafe.Add(a, uint32(bv)+200)) = ml
	b = bv
	c4 = eq
	am = er
	a5 = ep
	goto u
v:
	m.StepsLeft = c - 1
	Fn11984(m, d)
	a = m.M
	c = m.StepsLeft
	hs = m.G1
	if hs == 1 {
		y = d
		z = c4
		A = cH
		B = cI
		C = cJ
		D = cK
		E = cL
		F = cM
		G = cN
		H = cO
		I = cP
		J = cQ
		K = cR
		L = cS
		N = cT
		O = cU
		P = cV
		Q = cW
		R = cX
		S = cY
		T = cZ
		U = c0
		V = c1
		W = c2
		X = c3
		Y = 0
		goto a
	}
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	gK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gK
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gK
	et = d + 28
	f = d + 416
	j = d + 172
	k = d + 276
	l = d + 4
	n = d + 156
	o = d + 200
	p = d + 420
	q = d + 477
	s = d + 192
	t = d + 184
	u = d + 188
	v = d + 456
	w = 27883772
	x = d + 336
	goto y
A:
	eE = ew
	goto B
C:
	eF = *(*int32)(unsafe.Add(a, uint32(am)))
	Z = eF
	a6 = eF - 155
	goto D
E:
	switch a6 {
	case 0:
		goto bG
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		by = Z
		a8 = a6
		e = aN
		goto e
	case 12:
		eJ = Z
		eK = a6
		da = aN
		goto J
	default:
	}
	hx = base.B2i32(Z != 1)
	if Z != 1 {
		by = Z
		a8 = hx
		e = aN
		goto e
	}
bG:
	hy = *(*int32)(unsafe.Add(a, uint32(am)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = hy
	mm = *(*int64)(unsafe.Add(a, uint32(am)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = mm
	eG = base.B2i32(Z == 155)
	if Z == 155 {
		b6 = Z
		b7 = eG
		b8 = aa
		b9 = ab
		ca = aN
		cb = ac
		cc = ad
		cd = ae
		ce = af
		cf = ag
		goto bo
	}
	hz = base.B2i32(Z != 1)
	if Z != 1 {
		gz = hz
		d8 = eG
		d9 = aa
		ea = ab
		gA = aN
		eb = ac
		ec = ad
		ed = ae
		ee = af
		ef = ag
		goto br
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	hA = *(*int32)(unsafe.Add(a, uint32(d+172)))
	hB = *(*int32)(unsafe.Add(a, uint32(b)+208))
	bw = c7 - hA
	a7 = hB - c7
	c8 = c7
	goto F
G:
	m.StepsLeft = c - 1
	Fn11679(m, l, k, bw, a7, 179)
	a = m.M
	c = m.StepsLeft
	eH = 1
	hD = m.G1
	if hD == eH {
		y = d
		z = bw
		A = a7
		B = aa
		C = ab
		D = c8
		E = ac
		F = f
		G = ad
		H = ae
		I = af
		J = j
		K = k
		L = l
		N = n
		O = o
		P = p
		Q = q
		R = ag
		S = s
		T = t
		U = u
		V = v
		W = w
		X = x
		Y = eH
		goto a
	}
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	eI = d + 192
	c9 = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c9
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c9
	eg = eI
	eh = a7
	ei = aa
	ci = ab
	cj = c9
	ck = ac
	cl = ad
	cm = ae
	cn = af
	co = ag
	goto f
L:
	m.StepsLeft = c - 1
	Fn11984(m, d)
	a = m.M
	c = m.StepsLeft
	hG = m.G1
	if hG == 1 {
		y = d
		z = db
		A = dc
		B = aa
		C = ab
		D = da
		E = ac
		F = f
		G = ad
		H = ae
		I = af
		J = j
		K = k
		L = l
		N = n
		O = o
		P = p
		Q = q
		R = ag
		S = s
		T = t
		U = u
		V = v
		W = w
		X = x
		Y = 2
		goto a
	}
	goto M
N:
	bx = *(*int32)(unsafe.Add(a, uint32(am)))
	eL = base.B2i32(bx == 167)
	if bx == 167 {
		db = bx
		dc = eL
		goto K
	}
	eM = bx
	eN = eL
	goto O
P:
	a9 = by
	goto Q
R:
	switch a9 {
	case 0:
	case 1:
		gn = a9
		gp = a8
		gq = aa
		gr = ab
		gs = ac
		gt = ad
		gu = ae
		gv = af
		gw = ag
		goto bl
	default:
		gj = a9
		d6 = a8
		aG = aa
		aH = ab
		aI = ac
		aJ = ad
		aK = ae
		aL = af
		aM = ag
		goto aY
	}
	goto S
U:
	hL = *(*int32)(unsafe.Add(a, uint32(b)+176))
	bz = base.B2i32(hL == 0)
	goto V
W:
	if bz != 0 {
		dv = bz
		dw = dd
		dx = de
		dy = df
		dz = dg
		dA = dh
		bd = di
		aU = dj
		goto ai
	}
	hN = *(*int32)(unsafe.Add(a, uint32(e)))
	eP = 1
	eQ = hN + eP
	*(*int32)(unsafe.Add(a, uint32(e))) = eQ
	hO = *(*int32)(unsafe.Add(a, uint32(a5)))
	eR = *(*int32)(unsafe.Add(a, uint32(o)))
	eS = hO - eR
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eS
	hP = *(*int32)(unsafe.Add(a, uint32(j)))
	eT = eR - hP
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eT
	cD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = eS
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cD
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	hQ = *(*int32)(unsafe.Add(a, uint32(d)))
	mn = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = mn
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cD
	mo = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = mo
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cD
	mp = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = mp
	if eU == eP {
		goto bH
	}
	eV = 0
bI:
	if eU == 255 {
		goto bJ
	}
	eW = eV
bK:
	aS = eW
	bA = eQ
	ba = hQ
	aT = b + 152
	an = b + 144
	ao = b + 136
	ap = b + 128
	aq = b + 120
	goto X
bH:
	eV = 18
	goto bI
bJ:
	eW = 32
	goto bK
Y:
	dk = 0
	hS = m.G1
	if hS == 2 {
		goto bL
	}
	bB = ba
	dl = bA
	dm = aS
	dn = aT
	do = an
	dp = ao
	dq = ap
	dr = aq
	eX = dk
bM:
	h6 = m.G1
	if h6 == 2 {
		goto bN
	}
	eY = dk
bO:
	id = m.G1
	if id == 0 {
		goto bP
	}
	aO = eX
	e0 = dk
bQ:
	ie = m.G1
	if ie == 0 {
		goto bR
	}
bS:
	ih = m.G1
	e3 = 0
	if base.B2i32(ih == e3)|base.B2i32(eY == e3) != 0 {
		goto bT
	}
	e4 = aO
bU:
	ai = e4
bV:
	ik = m.G1
	if ik == 0 {
		goto bW
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	iv = m.G1
	if iv == 1 {
		y = d
		z = aS
		A = bA
		B = ah
		C = ba
		D = e
		E = aT
		F = f
		G = an
		H = ao
		I = ap
		J = j
		K = k
		L = l
		N = n
		O = o
		P = p
		Q = q
		R = aq
		S = s
		T = t
		U = u
		V = v
		W = w
		X = x
		Y = 3
		goto a
	}
	at = e5
	goto Z
bL:
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV - 36
	hW = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(hW)))
	hX = *(*int32)(unsafe.Add(a, uint32(ar)))
	hY = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	hZ = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	h0 = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	h1 = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	h2 = *(*int32)(unsafe.Add(a, uint32(ar)+24))
	h3 = *(*int32)(unsafe.Add(a, uint32(ar)+28))
	h4 = *(*int32)(unsafe.Add(a, uint32(ar)+32))
	h5 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	bB = hX
	dl = h5
	dm = hY
	dn = hZ
	do = h0
	dp = h1
	dq = h2
	dr = h3
	eX = h4
	goto bM
bX:
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(in))) = 0
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq + 4
	ir = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(as))) = bB
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = dl
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = dm
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = dn
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = do
	*(*int32)(unsafe.Add(a, uint32(as)+20)) = dp
	*(*int32)(unsafe.Add(a, uint32(as)+24)) = dq
	*(*int32)(unsafe.Add(a, uint32(as)+28)) = dr
	*(*int32)(unsafe.Add(a, uint32(as)+32)) = aO
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu + 36
	e5 = 0
	goto g
bN:
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 - 4
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	eY = ic
	goto bO
bP:
	eZ = *(*int32)(unsafe.Add(a, uint32(bB)))
	aO = eZ
	e0 = base.B2i32(eZ == 0)
	goto bQ
bR:
	if e0 != 0 {
		goto h
	}
	ig = *(*int32)(unsafe.Add(a, uint32(aO+4)))
	ds = *(*int32)(unsafe.Add(a, uint32(aO+8)))
	e1 = ig - ds
	e2 = aO + ds
	bC = (-12 - e2) & 3
	if uint32(e1) < uint32(bC) {
		goto h
	}
	if !(uint32(e1-bC) < 48) {
		*(*int32)(unsafe.Add(a, uint32(aO+8))) = bC + ds + 48
		ai = bC + (e2 + 12)
		goto bV
	}
h:
	goto bS
bT:
	m.StepsLeft = c - 1
	ii = Fn11613(m, bB, 48, 4)
	a = m.M
	c = m.StepsLeft
	ij = m.G1
	if ij == 1 {
		goto bX
	}
	e4 = ii
	goto bU
bW:
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = dl
	*(*uint16)(unsafe.Add(a, uint32(ai)+2)) = uint16(dm)
	il = 142
	*(*uint16)(unsafe.Add(a, uint32(ai))) = uint16(il)
	mq = *(*int64)(unsafe.Add(a, uint32(dr)))
	*(*int64)(unsafe.Add(a, uint32(ai)+40)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(dq)))
	*(*int64)(unsafe.Add(a, uint32(ai)+32)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(dp)))
	*(*int64)(unsafe.Add(a, uint32(ai)+24)) = ms
	mt = *(*int64)(unsafe.Add(a, uint32(do)))
	*(*int64)(unsafe.Add(a, uint32(ai)+16)) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(dn)))
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = mu
	e5 = ai
	goto g
aa:
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = 27891944
	goto ab
ac:
	m.StepsLeft = c - 1
	Fn11984(m, d)
	a = m.M
	c = m.StepsLeft
	iy = m.G1
	if iy == 1 {
		y = d
		z = aS
		A = at
		B = ah
		C = ba
		D = e
		E = aT
		F = f
		G = an
		H = ao
		I = ap
		J = j
		K = k
		L = l
		N = n
		O = o
		P = p
		Q = q
		R = aq
		S = s
		T = t
		U = u
		V = v
		W = w
		X = x
		Y = 4
		goto a
	}
	goto ad
ae:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bb == -1 {
		cs = d
		ct = aS
		cu = at
		cv = ah
		cw = bb
		cx = e
		cy = aT
		cz = an
		cA = ao
		cB = ap
		cC = aq
		goto c
	}
	dt = *(*int32)(unsafe.Add(a, uint32(b)+180))
	e6 = 0
	du = base.B2i32(dt&31 == e6)
	if du != e6 {
		bc = b + 176
		bD = bb
		bE = du
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dt + 4
	e7 = bb + 1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = e7
	b0 = e7
	bj = at
	bk = ah
	bl = bb
	bm = du
	bn = an
	bo = ao
	bp = ap
	bq = aq
	goto b
ag:
	m.StepsLeft = c - 1
	Fn11721(m, n, bc, at)
	a = m.M
	c = m.StepsLeft
	iB = m.G1
	if iB == 1 {
		y = d
		z = bc
		A = at
		B = ah
		C = bD
		D = e
		E = bE
		F = f
		G = an
		H = ao
		I = ap
		J = j
		K = k
		L = l
		N = n
		O = o
		P = p
		Q = q
		R = aq
		S = s
		T = t
		U = u
		V = v
		W = w
		X = x
		Y = 5
		goto a
	}
	goto ah
aj:
	if ah != 0 {
		fu = dv
		fv = dw
		be = ah
		fw = dx
		fx = dy
		fy = dz
		fz = dA
		goto ar
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if e8 != 0 {
		goto bY
	}
	fa = 0
	fb = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if fb == fa {
		goto bZ
	}
	iF = *(*int32)(unsafe.Add(a, uint32(f)))
	dB = iF
	dC = fb - 1
b0:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fc = int32(*(*int8)(unsafe.Add(a, uint32(dB))))
	fd = 0
	if fc < fd {
		goto b1
	}
	fe = 1
	if dC != 0 {
		dB = dB + fe
		dC = dC - fe
		goto b0
	}
b1:
	ff = base.B2i32(fd <= fc)
b2:
	if ff != 0 {
		goto b3
	}
	fg = fa
b4:
	dD = fg
i:
	iG = *(*int32)(unsafe.Add(a, uint32(e)))
	fh = iG + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = fh
	iH = *(*int32)(unsafe.Add(a, uint32(a5)))
	fi = *(*int32)(unsafe.Add(a, uint32(o)))
	fj = iH - fi
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fj
	iI = *(*int32)(unsafe.Add(a, uint32(j)))
	fk = fi - iI
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fk
	cE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = fj
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = fk
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cE
	iJ = *(*int32)(unsafe.Add(a, uint32(d)))
	mv = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = mv
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cE
	mw = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = mw
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cE
	mx = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b))) = mx
	aV = dD | 2
	aW = iJ
	bF = fh
	aX = b + 32
	aY = b + 24
	aZ = b + 16
	a0 = b + 8
	goto ak
bY:
	if e8 == 27883760 {
		dD = 4
		goto i
	}
	iE = *(*int32)(unsafe.Add(a, uint32(x)))
	if w == iE {
		goto b5
	}
	e9 = 0
b6:
	dD = e9
	goto i
b5:
	e9 = 8
	goto b6
bZ:
	ff = 1
	goto b2
b3:
	fg = 16
	goto b4
al:
	dE = 0
	iL = m.G1
	if iL == 2 {
		goto b7
	}
	bG = aW
	dF = bF
	dG = aV
	dH = aX
	dI = aY
	dJ = aZ
	dK = a0
	dL = b
	fl = dE
b8:
	iZ = m.G1
	if iZ == 2 {
		goto b9
	}
	fm = dE
ca:
	i6 = m.G1
	if i6 == 0 {
		goto cb
	}
	aP = fl
	fo = dE
cc:
	i7 = m.G1
	if i7 == 0 {
		goto cd
	}
ce:
	i9 = m.G1
	fr = 0
	if base.B2i32(i9 == fr)|base.B2i32(fm == fr) != 0 {
		goto cf
	}
	fs = aP
cg:
	aj = fs
ch:
	jc = m.G1
	if jc == 0 {
		goto ci
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	jn = m.G1
	if jn == 1 {
		y = d
		z = aV
		A = aW
		B = bF
		C = aX
		D = e
		E = aY
		F = f
		G = aZ
		H = a0
		I = bd
		J = j
		K = k
		L = l
		N = n
		O = o
		P = p
		Q = q
		R = aU
		S = s
		T = t
		U = u
		V = v
		W = w
		X = x
		Y = 6
		goto a
	}
	bI = ft
	goto am
b7:
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO - 36
	iP = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(iP)))
	iQ = *(*int32)(unsafe.Add(a, uint32(au)))
	iR = *(*int32)(unsafe.Add(a, uint32(au)+8))
	iS = *(*int32)(unsafe.Add(a, uint32(au)+12))
	iT = *(*int32)(unsafe.Add(a, uint32(au)+16))
	iU = *(*int32)(unsafe.Add(a, uint32(au)+20))
	iV = *(*int32)(unsafe.Add(a, uint32(au)+24))
	iW = *(*int32)(unsafe.Add(a, uint32(au)+28))
	iX = *(*int32)(unsafe.Add(a, uint32(au)+32))
	iY = *(*int32)(unsafe.Add(a, uint32(au)+4))
	bG = iQ
	dF = iY
	dG = iR
	dH = iS
	dI = iT
	dJ = iU
	dK = iV
	dL = iW
	fl = iX
	goto b8
cj:
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = 0
	jg = m.G2
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = ji + 4
	jj = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(av))) = bG
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = dF
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = dG
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = dH
	*(*int32)(unsafe.Add(a, uint32(av)+16)) = dI
	*(*int32)(unsafe.Add(a, uint32(av)+20)) = dJ
	*(*int32)(unsafe.Add(a, uint32(av)+24)) = dK
	*(*int32)(unsafe.Add(a, uint32(av)+28)) = dL
	*(*int32)(unsafe.Add(a, uint32(av)+32)) = aP
	jk = m.G2
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = jm + 36
	ft = 0
	goto j
b9:
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 - 4
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	fm = i5
	goto ca
cb:
	fn = *(*int32)(unsafe.Add(a, uint32(bG)))
	aP = fn
	fo = base.B2i32(fn == 0)
	goto cc
cd:
	if fo != 0 {
		goto k
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(aP+4)))
	dM = *(*int32)(unsafe.Add(a, uint32(aP+8)))
	fp = i8 - dM
	fq = aP + dM
	bH = (-12 - fq) & 3
	if uint32(fp) < uint32(bH) {
		goto k
	}
	if !(uint32(fp-bH) < 48) {
		*(*int32)(unsafe.Add(a, uint32(aP+8))) = bH + dM + 48
		aj = bH + (fq + 12)
		goto ch
	}
k:
	goto ce
cf:
	m.StepsLeft = c - 1
	ja = Fn11613(m, bG, 48, 4)
	a = m.M
	c = m.StepsLeft
	jb = m.G1
	if jb == 1 {
		goto cj
	}
	fs = ja
	goto cg
ci:
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = dF
	*(*uint16)(unsafe.Add(a, uint32(aj)+2)) = uint16(dG)
	jd = 144
	*(*uint16)(unsafe.Add(a, uint32(aj))) = uint16(jd)
	my = *(*int64)(unsafe.Add(a, uint32(dL)))
	*(*int64)(unsafe.Add(a, uint32(aj)+40)) = my
	mz = *(*int64)(unsafe.Add(a, uint32(dK)))
	*(*int64)(unsafe.Add(a, uint32(aj)+32)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(dJ)))
	*(*int64)(unsafe.Add(a, uint32(aj)+24)) = mA
	mB = *(*int64)(unsafe.Add(a, uint32(dI)))
	*(*int64)(unsafe.Add(a, uint32(aj)+16)) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(dH)))
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = mC
	ft = aj
	goto j
an:
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = 27891944
	goto ao
ap:
	m.StepsLeft = c - 1
	Fn11984(m, d)
	a = m.M
	c = m.StepsLeft
	jq = m.G1
	if jq == 1 {
		y = d
		z = aV
		A = aW
		B = bI
		C = aX
		D = e
		E = aY
		F = f
		G = aZ
		H = a0
		I = bd
		J = j
		K = k
		L = l
		N = n
		O = o
		P = p
		Q = q
		R = aU
		S = s
		T = t
		U = u
		V = v
		W = w
		X = x
		Y = 7
		goto a
	}
	goto aq
as:
	fA = *(*int32)(unsafe.Add(a, uint32(be+24)))
	fB = *(*int32)(unsafe.Add(a, uint32(be+28)))
	jt = *(*int32)(unsafe.Add(a, uint32(e)))
	fC = 1
	fD = jt + fC
	*(*int32)(unsafe.Add(a, uint32(e))) = fD
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fB
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fA
	cF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = fB
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = fA
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cF
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	ju = *(*int32)(unsafe.Add(a, uint32(d)))
	mD = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = mD
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cF
	mE = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = mE
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cF
	mF = *(*int64)(unsafe.Add(a, uint32(be+40)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = mF
	if fE == fC {
		goto ck
	}
	fF = 0
cl:
	if fE == 255 {
		goto cm
	}
	fG = fF
cn:
	bJ = fG
	bK = ju
	bL = b + 112
	bM = fD
	bN = b + 104
	bO = b + 96
	bP = b + 88
	bQ = b + 80
	goto at
ck:
	fF = 18
	goto cl
cm:
	fG = 32
	goto cn
au:
	dN = 0
	jw = m.G1
	if jw == 2 {
		goto co
	}
	bR = bK
	dO = bM
	dP = bJ
	dQ = bL
	dR = bN
	dS = bO
	dT = bP
	dU = bQ
	fH = dN
cp:
	jK = m.G1
	if jK == 2 {
		goto cq
	}
	fI = dN
cr:
	jR = m.G1
	if jR == 0 {
		goto cs
	}
	aQ = fH
	fK = dN
ct:
	jS = m.G1
	if jS == 0 {
		goto cu
	}
cv:
	jU = m.G1
	fN = 0
	if base.B2i32(jU == fN)|base.B2i32(fI == fN) != 0 {
		goto cw
	}
	fO = aQ
cx:
	ak = fO
cy:
	jX = m.G1
	if jX == 0 {
		goto cz
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	j8 = m.G1
	if j8 == 1 {
		y = d
		z = bJ
		A = bK
		B = bL
		C = bM
		D = e
		E = bN
		F = f
		G = bO
		H = bP
		I = bQ
		J = j
		K = k
		L = l
		N = n
		O = o
		P = p
		Q = q
		R = aU
		S = s
		T = t
		U = u
		V = v
		W = w
		X = x
		Y = 8
		goto a
	}
	ay = fP
	goto av
co:
	jx = m.G2
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = jz - 36
	jA = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(jA)))
	jB = *(*int32)(unsafe.Add(a, uint32(aw)))
	jC = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	jD = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	jE = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	jF = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	jG = *(*int32)(unsafe.Add(a, uint32(aw)+24))
	jH = *(*int32)(unsafe.Add(a, uint32(aw)+28))
	jI = *(*int32)(unsafe.Add(a, uint32(aw)+32))
	jJ = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	bR = jB
	dO = jJ
	dP = jC
	dQ = jD
	dR = jE
	dS = jF
	dT = jG
	dU = jH
	fH = jI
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
	ax = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = bR
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = dO
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = dP
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = dQ
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = dR
	*(*int32)(unsafe.Add(a, uint32(ax)+20)) = dS
	*(*int32)(unsafe.Add(a, uint32(ax)+24)) = dT
	*(*int32)(unsafe.Add(a, uint32(ax)+28)) = dU
	*(*int32)(unsafe.Add(a, uint32(ax)+32)) = aQ
	j5 = m.G2
	j6 = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(j5))) = j7 + 36
	fP = 0
	goto l
cq:
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN - 4
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	fI = jQ
	goto cr
cs:
	fJ = *(*int32)(unsafe.Add(a, uint32(bR)))
	aQ = fJ
	fK = base.B2i32(fJ == 0)
	goto ct
cu:
	if fK != 0 {
		goto m
	}
	jT = *(*int32)(unsafe.Add(a, uint32(aQ+4)))
	dV = *(*int32)(unsafe.Add(a, uint32(aQ+8)))
	fL = jT - dV
	fM = aQ + dV
	bS = (-12 - fM) & 3
	if uint32(fL) < uint32(bS) {
		goto m
	}
	if !(uint32(fL-bS) < 48) {
		*(*int32)(unsafe.Add(a, uint32(aQ+8))) = bS + dV + 48
		ak = bS + (fM + 12)
		goto cy
	}
m:
	goto cv
cw:
	m.StepsLeft = c - 1
	jV = Fn11613(m, bR, 48, 4)
	a = m.M
	c = m.StepsLeft
	jW = m.G1
	if jW == 1 {
		goto cA
	}
	fO = jV
	goto cx
cz:
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = dO
	*(*uint16)(unsafe.Add(a, uint32(ak)+2)) = uint16(dP)
	jY = 142
	*(*uint16)(unsafe.Add(a, uint32(ak))) = uint16(jY)
	mG = *(*int64)(unsafe.Add(a, uint32(dU)))
	*(*int64)(unsafe.Add(a, uint32(ak)+40)) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(dT)))
	*(*int64)(unsafe.Add(a, uint32(ak)+32)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(dS)))
	*(*int64)(unsafe.Add(a, uint32(ak)+24)) = mI
	mJ = *(*int64)(unsafe.Add(a, uint32(dR)))
	*(*int64)(unsafe.Add(a, uint32(ak)+16)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(dQ)))
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = mK
	fP = ak
	goto l
aw:
	ka = *(*int32)(unsafe.Add(a, uint32(e)))
	fQ = 1
	fR = ka + fQ
	*(*int32)(unsafe.Add(a, uint32(e))) = fR
	kb = *(*int32)(unsafe.Add(a, uint32(a5)))
	fS = *(*int32)(unsafe.Add(a, uint32(o)))
	fT = kb - fS
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fT
	kc = *(*int32)(unsafe.Add(a, uint32(j)))
	fU = fS - kc
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fU
	cG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = fT
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = fU
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cG
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	kd = *(*int32)(unsafe.Add(a, uint32(d)))
	mL = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = mL
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cG
	mM = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = mM
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cG
	mN = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = mN
	if fV == fQ {
		goto cB
	}
	fW = 0
cC:
	if fV == 255 {
		goto cD
	}
	fX = fW
cE:
	a1 = fX
	bT = kd
	bf = fR
	a2 = b + 72
	az = b - -64
	aA = b + 56
	aB = b + 48
	aC = b + 40
	goto ax
cB:
	fW = 18
	goto cC
cD:
	fX = 32
	goto cE
ay:
	dW = 0
	kf = m.G1
	if kf == 2 {
		goto cF
	}
	bU = bT
	dX = bf
	dY = a1
	dZ = a2
	d0 = az
	d1 = aA
	d2 = aB
	d3 = aC
	fY = dW
cG:
	kt = m.G1
	if kt == 2 {
		goto cH
	}
	fZ = dW
cI:
	kA = m.G1
	if kA == 0 {
		goto cJ
	}
	aR = fY
	f1 = dW
cK:
	kB = m.G1
	if kB == 0 {
		goto cL
	}
cM:
	kD = m.G1
	f4 = 0
	if base.B2i32(kD == f4)|base.B2i32(fZ == f4) != 0 {
		goto cN
	}
	f5 = aR
cO:
	al = f5
cP:
	kG = m.G1
	if kG == 0 {
		goto cQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	kR = m.G1
	if kR == 1 {
		y = d
		z = a1
		A = bT
		B = bf
		C = ay
		D = e
		E = a2
		F = f
		G = az
		H = aA
		I = aB
		J = j
		K = k
		L = l
		N = n
		O = o
		P = p
		Q = q
		R = aC
		S = s
		T = t
		U = u
		V = v
		W = w
		X = x
		Y = 9
		goto a
	}
	aF = f6
	goto az
cF:
	kg = m.G2
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = ki - 36
	kj = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(kj)))
	kk = *(*int32)(unsafe.Add(a, uint32(aD)))
	kl = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	km = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	kn = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	ko = *(*int32)(unsafe.Add(a, uint32(aD)+20))
	kp = *(*int32)(unsafe.Add(a, uint32(aD)+24))
	kq = *(*int32)(unsafe.Add(a, uint32(aD)+28))
	kr = *(*int32)(unsafe.Add(a, uint32(aD)+32))
	ks = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	bU = kk
	dX = ks
	dY = kl
	dZ = km
	d0 = kn
	d1 = ko
	d2 = kp
	d3 = kq
	fY = kr
	goto cG
cR:
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = 0
	kK = m.G2
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = kM + 4
	kN = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = bU
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = dX
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = dY
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = dZ
	*(*int32)(unsafe.Add(a, uint32(aE)+16)) = d0
	*(*int32)(unsafe.Add(a, uint32(aE)+20)) = d1
	*(*int32)(unsafe.Add(a, uint32(aE)+24)) = d2
	*(*int32)(unsafe.Add(a, uint32(aE)+28)) = d3
	*(*int32)(unsafe.Add(a, uint32(aE)+32)) = aR
	kO = m.G2
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = kQ + 36
	f6 = 0
	goto n
cH:
	ku = m.G2
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(ku))) = kw - 4
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	fZ = kz
	goto cI
cJ:
	f0 = *(*int32)(unsafe.Add(a, uint32(bU)))
	aR = f0
	f1 = base.B2i32(f0 == 0)
	goto cK
cL:
	if f1 != 0 {
		goto o
	}
	kC = *(*int32)(unsafe.Add(a, uint32(aR+4)))
	d4 = *(*int32)(unsafe.Add(a, uint32(aR+8)))
	f2 = kC - d4
	f3 = aR + d4
	bV = (-12 - f3) & 3
	if uint32(f2) < uint32(bV) {
		goto o
	}
	if !(uint32(f2-bV) < 48) {
		*(*int32)(unsafe.Add(a, uint32(aR+8))) = bV + d4 + 48
		al = bV + (f3 + 12)
		goto cP
	}
o:
	goto cM
cN:
	m.StepsLeft = c - 1
	kE = Fn11613(m, bU, 48, 4)
	a = m.M
	c = m.StepsLeft
	kF = m.G1
	if kF == 1 {
		goto cR
	}
	f5 = kE
	goto cO
cQ:
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = dX
	*(*uint16)(unsafe.Add(a, uint32(al)+2)) = uint16(dY)
	kH = 142
	*(*uint16)(unsafe.Add(a, uint32(al))) = uint16(kH)
	mO = *(*int64)(unsafe.Add(a, uint32(d3)))
	*(*int64)(unsafe.Add(a, uint32(al)+40)) = mO
	mP = *(*int64)(unsafe.Add(a, uint32(d2)))
	*(*int64)(unsafe.Add(a, uint32(al)+32)) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(d1)))
	*(*int64)(unsafe.Add(a, uint32(al)+24)) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(d0)))
	*(*int64)(unsafe.Add(a, uint32(al)+16)) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(dZ)))
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = mS
	f6 = al
	goto n
aA:
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = 27891944
	goto aB
aC:
	m.StepsLeft = c - 1
	Fn11984(m, d)
	a = m.M
	c = m.StepsLeft
	kU = m.G1
	if kU == 1 {
		y = d
		z = a1
		A = aF
		B = bf
		C = ay
		D = e
		E = a2
		F = f
		G = az
		H = aA
		I = aB
		J = j
		K = k
		L = l
		N = n
		O = o
		P = p
		Q = q
		R = aC
		S = s
		T = t
		U = u
		V = v
		W = w
		X = x
		Y = 10
		goto a
	}
	goto aD
aE:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if d5 == -1 {
		cs = d
		ct = a1
		cu = aF
		cv = d5
		cw = ay
		cx = e
		cy = a2
		cz = az
		cA = aA
		cB = aB
		cC = aC
		goto c
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	bW = f7
	bg = d5
	a3 = base.B2i32(f7&31 == 0)
	goto aF
aG:
	if a3 != 0 {
		bX = b + 176
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bW + 4
	f8 = bg + 1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = f8
	bh = f8
	goto aM
aI:
	m.StepsLeft = c - 1
	Fn11721(m, n, bX, ay)
	a = m.M
	c = m.StepsLeft
	kY = m.G1
	if kY == 1 {
		y = d
		z = bX
		A = aF
		B = bg
		C = ay
		D = e
		E = a3
		F = f
		G = az
		H = aA
		I = aB
		J = j
		K = k
		L = l
		N = n
		O = o
		P = p
		Q = q
		R = aC
		S = s
		T = t
		U = u
		V = v
		W = w
		X = x
		Y = 11
		goto a
	}
	goto aJ
aK:
	k0 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	f9 = k0
	goto aL
aN:
	if bh == -1 {
		cs = d
		ct = bh
		cu = aF
		cv = bg
		cw = ay
		cx = e
		cy = a3
		cz = az
		cA = aA
		cB = aB
		cC = aC
		goto c
	}
	ga = *(*int32)(unsafe.Add(a, uint32(b)+180))
	bi = ga
	bY = base.B2i32(ga&31 == 0)
	goto aO
aP:
	if bY != 0 {
		bZ = b + 176
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = aF
	gb = bi + 4
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = gb
	gc = bh + 1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = gc
	gd = gc
	ge = gb
	goto aT
aR:
	m.StepsLeft = c - 1
	Fn11721(m, n, bZ, aF)
	a = m.M
	c = m.StepsLeft
	k4 = m.G1
	if k4 == 1 {
		y = d
		z = bZ
		A = aF
		B = bi
		C = bY
		D = e
		E = a3
		F = f
		G = az
		H = aA
		I = aB
		J = j
		K = k
		L = l
		N = n
		O = o
		P = p
		Q = q
		R = aC
		S = s
		T = t
		U = u
		V = v
		W = w
		X = x
		Y = 12
		goto a
	}
	goto aS
aU:
	gf = bi
	goto aV
aW:
	gg = *(*int32)(unsafe.Add(a, uint32(am)))
	gh = base.B2i32(gg == 154)
	if gg == 154 {
		eO = gh
		dd = bj
		ah = bk
		de = bl
		df = bm
		dg = bn
		dh = bo
		di = bp
		dj = bq
		goto T
	}
	gi = gh
	goto aX
aZ:
	k8 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	b1 = base.B2i32(k8 == 0)
	goto a0
a1:
	if b1 != 0 {
		gk = b1
		b3 = d6
		goto a8
	}
	a4 = b + 184
	b2 = b + 176
	goto a2
a3:
	d7 = 0
	m.StepsLeft = c - 1
	lb = Fn12161(m, d, d7, d7, b2, d7)
	a = m.M
	c = m.StepsLeft
	lc = m.G1
	if lc == 1 {
		y = d
		z = a4
		A = b2
		B = aG
		C = aH
		D = e
		E = aI
		F = f
		G = aJ
		H = aK
		I = aL
		J = j
		K = k
		L = l
		N = n
		O = o
		P = p
		Q = q
		R = aM
		S = s
		T = t
		U = u
		V = v
		W = w
		X = x
		Y = 13
		goto a
	}
	br = lb
	goto a4
a5:
	m.StepsLeft = c - 1
	Fn12154(m, d, a4, br)
	a = m.M
	c = m.StepsLeft
	le = m.G1
	if le == 1 {
		y = d
		z = a4
		A = br
		B = aG
		C = aH
		D = e
		E = aI
		F = f
		G = aJ
		H = aK
		I = aL
		J = j
		K = k
		L = l
		N = n
		O = o
		P = p
		Q = q
		R = aM
		S = s
		T = t
		U = u
		V = v
		W = w
		X = x
		Y = 14
		goto a
	}
	goto a6
a7:
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 0
	c5 = a4
	c6 = br
	aa = aG
	ab = aH
	aN = e
	ac = aI
	ad = aJ
	ae = aK
	af = aL
	ag = aM
	goto d
a9:
	b4 = gk
	goto ba
bb:
	if b4 != 0 {
		gl = b4
		goto bf
	}
	bs = b + 184
	goto bc
bd:
	m.StepsLeft = c - 1
	Fn12154(m, d, bs, aG)
	a = m.M
	c = m.StepsLeft
	lj = m.G1
	if lj == 1 {
		y = d
		z = bs
		A = b3
		B = aG
		C = aH
		D = e
		E = aI
		F = f
		G = aJ
		H = aK
		I = aL
		J = j
		K = k
		L = l
		N = n
		O = o
		P = p
		Q = q
		R = aM
		S = s
		T = t
		U = u
		V = v
		W = w
		X = x
		Y = 15
		goto a
	}
	goto be
bg:
	gm = *(*int32)(unsafe.Add(a, uint32(s)))
	lm = *(*int32)(unsafe.Add(a, uint32(j)))
	bt = gm
	bu = gm - lm
	b5 = 0
	goto bh
bi:
	m.StepsLeft = c - 1
	Fn11679(m, l, k, bu, 0, 178)
	a = m.M
	c = m.StepsLeft
	lo = m.G1
	if lo == 1 {
		y = d
		z = bt
		A = bu
		B = b5
		C = aH
		D = e
		E = aI
		F = f
		G = aJ
		H = aK
		I = aL
		J = j
		K = k
		L = l
		N = n
		O = o
		P = p
		Q = q
		R = aM
		S = s
		T = t
		U = u
		V = v
		W = w
		X = x
		Y = 16
		goto a
	}
	goto bj
bk:
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	*(*int32)(unsafe.Add(a, uint32(u))) = bt
	c5 = bt
	c6 = bu
	aa = b5
	ab = aH
	aN = e
	ac = aI
	ad = aJ
	ae = aK
	af = aL
	ag = aM
	goto d
bm:
	gx = *(*int32)(unsafe.Add(a, uint32(am)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gx
	mT = *(*int64)(unsafe.Add(a, uint32(am)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = mT
	gy = gx
	goto bn
bp:
	m.StepsLeft = c - 1
	Fn11984(m, d)
	a = m.M
	c = m.StepsLeft
	ls = m.G1
	if ls == 1 {
		y = d
		z = b6
		A = b7
		B = b8
		C = b9
		D = ca
		E = cb
		F = f
		G = cc
		H = cd
		I = ce
		J = j
		K = k
		L = l
		N = n
		O = o
		P = p
		Q = q
		R = cf
		S = s
		T = t
		U = u
		V = v
		W = w
		X = x
		Y = 17
		goto a
	}
	goto bq
bs:
	gB = *(*int32)(unsafe.Add(a, uint32(d+192)))
	lv = *(*int32)(unsafe.Add(a, uint32(d+172)))
	cg = gB - lv
	ch = gB
	goto bt
bu:
	m.StepsLeft = c - 1
	Fn11679(m, l, k, cg, 0, 179)
	a = m.M
	c = m.StepsLeft
	lx = m.G1
	if lx == 1 {
		y = d
		z = cg
		A = d8
		B = d9
		C = ea
		D = ch
		E = eb
		F = f
		G = ec
		H = ed
		I = ee
		J = j
		K = k
		L = l
		N = n
		O = o
		P = p
		Q = q
		R = ef
		S = s
		T = t
		U = u
		V = v
		W = w
		X = x
		Y = 18
		goto a
	}
	goto bv
bw:
	*(*int32)(unsafe.Add(a, uint32(d+184))) = 0
	gC = d + 188
	*(*int32)(unsafe.Add(a, uint32(gC))) = ch
	gD = gC
	goto bx
by:
	cp = b + 200
	cq = b + 184
	cr = b + 160
	goto bz
bA:
	m.StepsLeft = c - 1
	lB = Fn12155(m, d, cp, cq, cr)
	a = m.M
	c = m.StepsLeft
	lC = m.G1
	if lC == 1 {
		y = d
		z = cp
		A = cq
		B = cr
		C = ci
		D = cj
		E = ck
		F = f
		G = cl
		H = cm
		I = cn
		J = j
		K = k
		L = l
		N = n
		O = o
		P = p
		Q = q
		R = co
		S = s
		T = t
		U = u
		V = v
		W = w
		X = x
		Y = 19
		goto a
	}
	ej = lB
	goto bB
bC:
	m.G0 = b + 240
	m.StepsLeft = c
	return ej
bD:
	gE = 0
	lF = m.G1
	if lF == 2 {
		goto cS
	}
	gF = gE
cT:
	lM = m.G1
	if lM == 2 {
		goto cU
	}
	gG = gE
cV:
	lT = m.G1
	if lT == 0 {
		goto cW
	}
	ek = gF
cX:
	lV = m.G1
	gH = 0
	if base.B2i32(lV == gH)|base.B2i32(gG == gH) != 0 {
		goto cY
	}
cZ:
	lY = m.G1
	if lY == 0 {
		goto c0
	}
c1:
	ma = m.G1
	if ma == 1 {
		y = cs
		z = ct
		A = cu
		B = cv
		C = cw
		D = cx
		E = cy
		F = f
		G = cz
		H = cA
		I = cB
		J = j
		K = k
		L = l
		N = n
		O = o
		P = p
		Q = q
		R = cC
		S = s
		T = t
		U = u
		V = v
		W = w
		X = x
		Y = 20
		goto a
	}
	goto bE
cS:
	lG = m.G2
	lH = m.G2
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	*(*int32)(unsafe.Add(a, uint32(lG))) = lI - 4
	lJ = m.G2
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	gF = lL
	goto cT
c2:
	lZ = m.G2
	l1 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	l2 = m.G2
	l3 = m.G2
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	gJ = 4
	*(*int32)(unsafe.Add(a, uint32(l2))) = l4 + gJ
	l5 = m.G2
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = ek
	l7 = m.G2
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = l9 + gJ
	goto c1
cU:
	lN = m.G2
	lO = m.G2
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	*(*int32)(unsafe.Add(a, uint32(lN))) = lP - 4
	lQ = m.G2
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	gG = lS
	goto cV
cW:
	lU = *(*int32)(unsafe.Add(a, _consts[86]))
	ek = lU
	goto cX
cY:
	gI = 1
	m.StepsLeft = c - 1
	lW = Fn12683(m, 25393709, 33, gI, ek)
	a = m.M
	c = m.StepsLeft
	lX = m.G1
	if lX == gI {
		goto c2
	}
	goto cZ
c0:
	m.StepsLeft = c - 1
	Fn12530(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12336(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, gD, gE, gF, gG, gH, A, gI, gJ, gK, gL, gM, gN, gO, gP, gQ int32
	var gR, gS, gT, gU, e, d, bR, aC, J, y, bS, dE, aD, aE, bT, aF int32
	var r, gV, gW, gX, gY, gZ, g0, g1, f, g2, g3, bU, g4, aG, c, g5 int32
	var dF, dG, g6, g7, g8, g9, ha, dH, hb, hc, aH, dI, hd, he, hf, hg int32
	var hh, hi, hj, dJ, hk, hl, bV, hm, dK, hn, ho, dL, hp, hq, hr, hs int32
	var ht, hu, hv, dM, hw, hx, hy, dN, hz, w, hA, dO, bW, aI, hB, dP int32
	var D, dQ, dR, aJ, aK, hC, hD, hE, aL, hF, aM, aN, hG, hH, hI, hJ int32
	var hK, hL, bX, hM, hN, hO, aO, bY, bZ, hP, hQ, hR, hS, hT, hU, hV int32
	var hW, dS, dT, hX, hY, dU, hZ, h0, h1, h2, h3, h4, h5, b0, h6, h7 int32
	var h8, dV, dW, h9, O, ia, ib, ab, dX, ic, id, ie, dY, dZ, ig, ih int32
	var d0, aP, ii, aQ, aR, K, ij, ik, il, im, in, io, b1, ip, iq, ir int32
	var aS, b2, b3, is, it, iu, iv, iw, ix, iy, iz, d1, d2, iA, iB, d3 int32
	var iC, iD, iE, iF, iG, iH, iI, b4, iJ, iK, iL, d4, iM, ac, iN, iO int32
	var ad, d5, iP, iQ, iR, d6, V, iS, iT, aT, aU, iU, d7, iV, iW, iX int32
	var iY, iZ, b5, i0, i1, i2, aV, b6, b7, i3, i4, i5, i6, i7, i8, i9 int32
	var ja, d8, d9, jb, jc, ea, jd, je, jf, jg, jh, ji, jj, b8, jk, jl int32
	var jm, eb, jn, P, jo, jp, ae, ec, jq, jr, js, ed, b9, jt, ju, jv int32
	var ca, jw, cb, ee, ef, cc, cd, W, Q, jx, jy, af, eg, jz, jA, jB int32
	var eh, ei, jC, ej, jD, ce, cf, L, jE, jF, aW, jG, aX, aY, jH, jI int32
	var jJ, jK, jL, jM, cg, jN, jO, jP, aZ, ch, ci, jQ, jR, jS, jT, jU int32
	var jV, jW, jX, ek, el, jY, jZ, em, j0, j1, j2, j3, j4, j5, j6, cj int32
	var j7, j8, j9, en, ka, ag, kb, eo, ck, kc, kd, ke, ep, a0, a1, kf int32
	var kg, a2, kh, eq, ki, kj, kk, kl, km, er, kn, ko, a3, es, kp, kq int32
	var kr, ks, kt, ku, kv, et, kw, kx, cl, ky, eu, kz, kA, ev, kB, kC int32
	var kD, kE, kF, kG, kH, ew, kI, kJ, kK, ex, kL, t, kM, ey, cm, a4 int32
	var kN, ez, s, cn, X, Y, a5, kO, eA, kP, kQ, kR, kS, kT, kU, kV int32
	var co, kW, kX, kY, kZ, k0, k1, k2, eB, k3, eC, cp, eD, k4, eE, k5 int32
	var eF, k6, k7, k8, k9, la, lb, lc, ld, le, eG, lf, lg, lh, li, lj int32
	var eH, lk, a6, ll, cq, lm, ln, lo, lp, lq, cr, lr, ls, lt, ah, eI int32
	var eJ, lu, lv, lw, lx, ly, lz, lA, eK, lB, lC, lD, cs, ct, lE, eL int32
	var eM, lF, lG, eN, lH, lI, lJ, lK, lL, lM, lN, cu, lO, lP, lQ, eO int32
	var lR, cv, lS, lT, lU, a7, x, lV, cw, lW, lX, lY, lZ, l6, a8, l7 int32
	var l8, l9, ma, cx, a9, cy, eP, mb, mc, md, me, mf, mg, mh, cz, mi int32
	var mj, ba, mk, ml, bb, mm, eQ, eR, mn, mo, ai, mp, mq, mr, cA, cB int32
	var ms, mt, eS, mu, eT, mv, eU, eV, eW, eX, mw, mx, my, mz, mA, mB int32
	var bc, mC, mD, mE, eY, mF, bd, mG, mH, mI, z, mJ, mK, mL, be, mM int32
	var bf, bg, mN, mO, mP, mQ, mR, mS, cC, mT, mU, mV, bh, cD, cE, mW int32
	var mX, mY, mZ, m0, m1, m2, m3, eZ, e0, m4, m5, e1, m6, m7, m8, m9 int32
	var na, nb, nc, cF, nd, ne, nf, e2, ng, E, nh, ni, aj, e3, nj, nk int32
	var nl, e4, e5, nm, e6, nn, no, N, np, cG, cH, nq, nr, ns, bi, nt int32
	var e7, nu, cI, cJ, nv, nw, nx, bj, ny, e8, nz, cK, cL, nA, nB, nC int32
	var bk, nD, e9, nE, cM, cN, nF, nG, nH, bl, nI, fa, nJ, cO, cP, nK int32
	var fb, nL, nM, cQ, nN, F, nO, nP, nQ, bm, bn, nR, nS, nT, nU, nV int32
	var nW, cR, nX, nY, nZ, bo, cS, cT, n0, n1, n2, n3, n4, n5, n6, n7 int32
	var fc, fd, n8, n9, fe, oa, ob, oc, od, oe, of, og, cU, oh, oi, oj int32
	var ff, ok, R, ol, om, ak, fg, on, oo, op, fh, cV, oq, or, os, cW int32
	var ot, cX, fi, fj, bp, al, am, an, ou, ov, ao, fk, ow, ox, oy, fl int32
	var fm, oz, oA, bq, oB, fn, oC, oD, oE, oF, oG, fo, oH, oI, br, fp int32
	var oJ, oK, oL, oM, oN, oO, oP, fq, oQ, oR, cY, oS, fr, oT, oU, fs int32
	var oV, oW, oX, oY, oZ, o0, o1, ft, o2, o3, o4, fu, o5, u, o6, fv int32
	var cZ, bs, o7, fw, v, c0, Z, aa, bt, G, o8, fx, o9, pa, pb, pc int32
	var pd, pe, pf, c1, pg, ph, pi, pj, pk, pl, pm, fy, pn, fz, c2, fA int32
	var po, fB, pp, fC, pq, pr, ps, pt, pu, pv, pw, px, py, fD, pz, pA int32
	var pB, pC, pD, fE, pE, bu, pF, c3, pG, pH, pI, pJ, pK, c4, pL, pM int32
	var pN, ap, fF, fG, pO, pP, pQ, pR, pS, pT, pU, fH, pV, pW, pX, c5 int32
	var c6, pY, fI, fJ, pZ, p0, fK, p1, p2, p3, p4, p5, p6, p7, c7, p8 int32
	var p9, qa, fL, qb, c8, qc, qd, qe, bv, B, qf, c9, qg, qh, qi, qj int32
	var qk, bw, ql, qm, qn, qo, da, bx, db, fM, qp, qq, qr, qs, qt, qu int32
	var qv, dc, qw, qx, by, qy, qz, bz, qA, fN, fO, qB, qC, aq, qD, qE int32
	var qF, dd, de, qG, qH, fP, qI, fQ, qJ, fR, fS, fT, fU, qK, qL, qM int32
	var qN, qO, qP, bA, qQ, qR, qS, fV, qT, bB, qU, qV, qW, H, qX, qY int32
	var qZ, bC, q0, bD, bE, q1, q2, q3, q4, q5, q6, df, q7, q8, q9, bF int32
	var dg, dh, ra, rb, rc, rd, re, rf, rg, rh, fW, fX, ri, rj, fY, rk int32
	var rl, rm, rn, ro, rp, rq, di, rr, rs, rt, fZ, ru, S, rv, rw, ar int32
	var f0, rx, ry, rz, f1, f2, rA, f3, rB, rC, bG, rD, f4, f5, f6, f7 int32
	var bH, bI, rE, rF, rG, dj, rH, bJ, T, rI, rJ, rK, bK, bL, rL, rM int32
	var rN, rO, rP, rQ, dk, rR, rS, rT, bM, dl, dm, rU, rV, rW, rX, rY int32
	var rZ, r0, r1, f8, f9, r2, r3, ga, r4, r5, r6, r7, r8, r9, sa, dn int32
	var sb, sc, sd, gb, se, U, sf, sg, as, gc, sh, si, sj, gd, do, sk int32
	var sl, sm, dp, sn, dq, ge, gf, at, au, av, aw, ax, so, sp, ay, gg int32
	var sq, sr, ss, gh, gi, st, gj, gk, az, dr, su, sv, sw, sx, sy, sz int32
	var ds, sA, sB, sC, bN, dt, du, sD, sE, sF, sG, sH, sI, sJ, sK, gl int32
	var gm, sL, sM, gn, sN, sO, sP, sQ, sR, sS, sT, dv, sU, sV, sW, gp int32
	var sX, aA, sY, sZ, aB, gq, s0, s1, s2, gr, gs, s3, gt, gu, dw, bO int32
	var dx, dy, dz, dA, dB, s4, s5, bP, bQ, s6, s7, s8, gv, gw, gx, dC int32
	var gy, gz, gA, gB, gC, s9, ta, dD, tb, tc, td, g, h, i, j, k int32
	var l, n, o, p, q, te, tf, tg, th, ti, tj, C, tk, tl, tm int32
	var tn, to, tp, tq, tr, ts int64
	I = 0
	gD = m.G1
	if gD == 2 {
		goto z
	}
	e = l0
	d = l1
	bR = l2
	aC = l3
	J = l4
	y = l5
	bS = I
	dE = I
	aD = I
	aE = I
	bT = I
	aF = I
	r = I
A:
	gV = m.G1
	if gV == 2 {
		goto B
	}
	f = I
C:
	g2 = m.G1
	if g2 == 0 {
		goto D
	}
	aG = bR
	c = dE
E:
	g5 = m.G1
	dF = 0
	if base.B2i32(g5 == dF)|base.B2i32(f == dF) != 0 {
		goto F
	}
	w = bT
G:
	hA = m.G1
	if hA == 0 {
		goto H
	}
	bW = aG
	aI = bS
I:
	hB = m.G1
	if aI != 0 {
		goto J
	}
	dP = 1
K:
	if dP != 0 {
		goto L
	}
	ef = bW
	cc = aI
	cd = aD
	W = aE
	Q = aF
M:
	jx = m.G1
	jy = m.G1
	if jy != 0 {
		goto N
	}
	af = base.B2i32(y == 0)
O:
	if af != 0 {
		goto P
	}
	eg = 1
Q:
	if eg != 0 {
		goto R
	}
	ei = af
S:
	jC = m.G1
	if jC == 0 {
		goto T
	}
	ce = ei
	cf = cc
	L = cd
U:
	jE = m.G1
	if jE == 0 {
		goto V
	}
	aX = ce
	aY = cf
W:
	jH = m.G1
	if base.B2i32(jH == 0)|base.B2i32(f == 9) != 0 {
		goto X
	}
	ag = aX
Y:
	kb = m.G1
	if kb == 0 {
		goto Z
	}
	ck = aY
aa:
	kc = m.G1
	if base.B2i32(kc == 0)|base.B2i32(f == 10) != 0 {
		goto ab
	}
	ep = ck
ac:
	a0 = ag
	a1 = ep
c:
	kf = m.G1
	if kf == 0 {
		goto ad
	}
	a2 = a0
ae:
	kh = m.G1
	if base.B2i32(kh == 0)|base.B2i32(f == 11) != 0 {
		goto af
	}
	t = W
ag:
	kM = m.G1
	if kM == 0 {
		goto ah
	}
	cm = a2
	a4 = a1
ai:
	kN = m.G1
	if a4 != 0 {
		goto aj
	}
	ez = 1
ak:
	if ez != 0 {
		goto al
	}
	fj = cm
	bp = a4
	al = L
	am = w
	an = Q
am:
	ou = m.G1
	ov = m.G1
	if ov != 0 {
		goto an
	}
	ao = base.B2i32(y == 0)
ao:
	if ao != 0 {
		goto ap
	}
	fk = 1
aq:
	if fk != 0 {
		goto ar
	}
	fm = ao
as:
	oz = m.G1
	if oz == 0 {
		goto at
	}
	bq = fm
au:
	oB = m.G1
	if base.B2i32(oB == 0)|base.B2i32(f == 27) != 0 {
		goto av
	}
	u = t
aw:
	o6 = m.G1
	if o6 == 0 {
		goto ax
	}
	cZ = bq
	bs = bp
ay:
	o7 = m.G1
	if bs != 0 {
		goto az
	}
	fw = 1
aA:
	if fw != 0 {
		goto aB
	}
	gf = cZ
	at = bs
	au = al
	av = am
	aw = an
	ax = r
aC:
	so = m.G1
	sp = m.G1
	if sp != 0 {
		goto aD
	}
	ay = base.B2i32(y == 0)
aE:
	if ay != 0 {
		goto aF
	}
	gg = 1
aG:
	if gg != 0 {
		goto aH
	}
	gi = ay
aI:
	st = m.G1
	if st == 0 {
		goto aJ
	}
	az = d
	dr = gi
aK:
	su = m.G1
	if base.B2i32(su == 0)|base.B2i32(f == 39) != 0 {
		goto aL
	}
	aA = dr
aM:
	sY = m.G1
	sZ = m.G1
	if sZ != 0 {
		goto aN
	}
	aB = base.B2i32(y == 0)
aO:
	if aB != 0 {
		goto aP
	}
	gq = 1
aQ:
	if gq != 0 {
		goto aR
	}
	gs = aB
aS:
	s3 = m.G1
	if s3 == 0 {
		goto aT
	}
	gt = gs
	gu = az
	dw = aA
	bO = at
	dx = au
	dy = u
	dz = av
	dA = aw
	dB = ax
aU:
	s4 = m.G1
	if s4 == 0 {
		goto aV
	}
	bP = gt
	bQ = gu
aW:
	s6 = m.G1
	if base.B2i32(s6 == 0)|base.B2i32(f == 41) != 0 {
		goto aX
	}
aY:
	s8 = m.G1
	if s8 == 0 {
		goto aZ
	}
	gv = bP
	gw = bQ
	gx = dw
	dC = bO
	gy = dx
	gz = dy
	gA = dz
	gB = dA
	gC = dB
a0:
	s9 = m.G1
	if s9 == 0 {
		goto a1
	}
	dD = gv
a2:
	tb = m.G1
	if base.B2i32(tb == 0)|base.B2i32(f == 42) != 0 {
		goto a3
	}
a4:
	td = m.G1
	if td == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG - 52
	gH = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(gH)))
	gI = *(*int32)(unsafe.Add(a, uint32(A)))
	gJ = *(*int32)(unsafe.Add(a, uint32(A)+8))
	gK = *(*int32)(unsafe.Add(a, uint32(A)+12))
	gL = *(*int32)(unsafe.Add(a, uint32(A)+16))
	gM = *(*int32)(unsafe.Add(a, uint32(A)+20))
	gN = *(*int32)(unsafe.Add(a, uint32(A)+24))
	gO = *(*int32)(unsafe.Add(a, uint32(A)+28))
	gP = *(*int32)(unsafe.Add(a, uint32(A)+32))
	gQ = *(*int32)(unsafe.Add(a, uint32(A)+36))
	gR = *(*int32)(unsafe.Add(a, uint32(A)+40))
	gS = *(*int32)(unsafe.Add(a, uint32(A)+44))
	gT = *(*int32)(unsafe.Add(a, uint32(A)+48))
	gU = *(*int32)(unsafe.Add(a, uint32(A)+4))
	e = gI
	d = gU
	bR = gJ
	aC = gK
	J = gL
	y = gM
	bS = gN
	dE = gO
	aD = gP
	aE = gQ
	bT = gR
	aF = gS
	r = gT
	goto A
a:
	te = m.G2
	tf = *(*int32)(unsafe.Add(a, uint32(te)))
	*(*int32)(unsafe.Add(a, uint32(tf))) = q
	tg = m.G2
	th = m.G2
	ti = *(*int32)(unsafe.Add(a, uint32(th)))
	*(*int32)(unsafe.Add(a, uint32(tg))) = ti + 4
	tj = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(tj)))
	*(*int32)(unsafe.Add(a, uint32(C))) = g
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+44)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+48)) = p
	tk = m.G2
	tl = m.G2
	tm = *(*int32)(unsafe.Add(a, uint32(tl)))
	*(*int32)(unsafe.Add(a, uint32(tk))) = tm + 52
	m.StepsLeft = b
	return 0
B:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 4
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	f = g1
	goto C
D:
	g3 = m.G0
	bU = g3 - 96
	m.G0 = bU
	*(*int32)(unsafe.Add(a, uint32(bU)+32)) = bR
	g4 = *(*int32)(unsafe.Add(a, uint32(d+244)))
	aG = g4
	c = bU
	goto E
F:
	dG = 0
	g6 = m.G1
	if g6 == 2 {
		goto a6
	}
	aH = aG
	dI = dG
a7:
	hd = m.G1
	if hd == 2 {
		goto a8
	}
	dJ = dG
a9:
	hk = m.G1
	if hk == 0 {
		goto ba
	}
	bV = dI
bb:
	hm = m.G1
	dK = 0
	if base.B2i32(hm == dK)|base.B2i32(dJ == dK) != 0 {
		goto bc
	}
	dL = aH
bd:
	hp = m.G1
	if hp == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	hz = m.G1
	if hz == 1 {
		g = e
		h = d
		i = aG
		j = bS
		k = aD
		l = aE
		n = bT
		o = aF
		p = r
		q = 0
		goto a
	}
	w = dN
	goto G
a6:
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 - 8
	ha = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(ha)))
	hb = *(*int32)(unsafe.Add(a, uint32(dH)))
	hc = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	aH = hb
	dI = hc
	goto a7
bf:
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = 0
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu + 4
	hv = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = aH
	*(*int32)(unsafe.Add(a, uint32(dM)+4)) = bV
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy + 8
	dN = 0
	goto d
a8:
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg - 4
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	dJ = hj
	goto a9
ba:
	hl = *(*int32)(unsafe.Add(a, _consts[87]))
	bV = hl
	goto bb
bc:
	m.StepsLeft = b - 1
	hn = Fn4010(m, bV, aH)
	a = m.M
	b = m.StepsLeft
	ho = m.G1
	if ho == 1 {
		goto bf
	}
	dL = hn
	goto bd
be:
	dN = dL
	goto d
H:
	dO = *(*int32)(unsafe.Add(a, uint32(d+248)))
	bW = dO
	aI = base.B2i32(dO == 0)
	goto I
J:
	dP = hB
	goto K
L:
	D = bW
	dQ = aI
	dR = aD
	aJ = aE
	aK = aF
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hC = m.G1
	if hC == 0 {
		goto bh
	}
	aM = dQ
	aN = dR
bi:
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(f == 1) != 0 {
		goto bj
	}
	O = aN
bk:
	ia = m.G1
	ib = m.G1
	if ib != 0 {
		goto bl
	}
	ab = base.B2i32(y == 0)
bm:
	if ab != 0 {
		goto bn
	}
	dX = 1
bo:
	if dX != 0 {
		goto bp
	}
	dZ = ab
bq:
	ig = m.G1
	if ig == 0 {
		goto br
	}
	aQ = dZ
	aR = aJ
	K = aK
bs:
	ij = m.G1
	if base.B2i32(ij == 0)|base.B2i32(f == 3) != 0 {
		goto bt
	}
	ac = aQ
bu:
	iN = m.G1
	iO = m.G1
	if iO != 0 {
		goto bv
	}
	ad = base.B2i32(y == 0)
bw:
	if ad != 0 {
		goto bx
	}
	d5 = 1
by:
	if d5 != 0 {
		goto bz
	}
	V = ad
bA:
	iS = m.G1
	if iS == 0 {
		goto bB
	}
	aT = ac
	aU = O
bC:
	iU = m.G1
	if base.B2i32(iU == 0)|base.B2i32(f == 5) != 0 {
		goto bD
	}
	P = aU
bE:
	jo = m.G1
	jp = m.G1
	if jp != 0 {
		goto bF
	}
	ae = base.B2i32(y == 0)
bG:
	if ae != 0 {
		goto bH
	}
	ec = 1
bI:
	if ec != 0 {
		goto bJ
	}
	b9 = ae
bK:
	jt = m.G1
	if base.B2i32(jt == 0)|base.B2i32(f == 7) != 0 {
		goto bL
	}
	ca = b9
bM:
	jw = m.G1
	if jw == 0 {
		goto bN
	}
	ee = D
bO:
	ef = ee
	cc = ca
	cd = P
	W = V
	Q = K
	goto M
bh:
	tn = *(*int64)(unsafe.Add(a, uint32(D+4)))
	*(*int64)(unsafe.Add(a, uint32(c+88))) = tn
	to = *(*int64)(unsafe.Add(a, uint32(D+12)))
	*(*int64)(unsafe.Add(a, uint32(c+80))) = to
	hD = *(*int32)(unsafe.Add(a, uint32(c)+88))
	hE = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = J
	aL = 1
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = hE<<(uint(aL)%32) | aL
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = hD<<(uint(aL)%32) | aL
	hF = *(*int32)(unsafe.Add(a, _consts[88]))
	aM = c - -64
	aN = hF
	goto bi
bj:
	hH = m.G1
	if hH == 2 {
		goto bP
	}
	aO = 3
	bY = aM
	bZ = aN
bQ:
	hP = m.G1
	hQ = m.G1
	if hQ == 2 {
		goto bR
	}
	dS = 0
bS:
	if base.B2i32(hP == 0)|base.B2i32(dS == 0) != 0 {
		goto bT
	}
	dU = aO
bU:
	hZ = m.G1
	if hZ == 0 {
		goto bV
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dW = 1
	h9 = m.G1
	if h9 == dW {
		g = e
		h = d
		i = D
		j = aM
		k = aN
		l = aJ
		n = w
		o = aK
		p = r
		q = dW
		goto a
	}
	O = dV
	goto bk
bP:
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK - 12
	hL = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(hL)))
	hM = *(*int32)(unsafe.Add(a, uint32(bX)))
	hN = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	hO = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	aO = hM
	bY = hN
	bZ = hO
	goto bQ
bW:
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = dT
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 + 4
	h5 = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = aO
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = bY
	*(*int32)(unsafe.Add(a, uint32(b0)+8)) = bZ
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 + 12
	dV = 0
	goto e
bR:
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT - 4
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	dS = hW
	goto bS
bT:
	dT = 0
	m.StepsLeft = b - 1
	hX = Fn7658(m, aO, bY, bZ, dT)
	a = m.M
	b = m.StepsLeft
	hY = m.G1
	if hY == 1 {
		goto bW
	}
	dU = hX
	goto bU
bV:
	dV = dU
	goto e
bl:
	ab = aM
	goto bm
bn:
	dX = ia
	goto bo
bp:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(f == 2) != 0 {
		goto bX
	}
	dY = ab
bY:
	dZ = dY
	goto bq
bX:
	m.StepsLeft = b - 1
	id = Fn7648(m, O)
	a = m.M
	b = m.StepsLeft
	ie = m.G1
	if ie == 1 {
		g = e
		h = d
		i = D
		j = ab
		k = O
		l = aJ
		n = w
		o = aK
		p = r
		q = 2
		goto a
	}
	dY = id
	goto bY
br:
	ih = *(*int32)(unsafe.Add(a, uint32(c)+80))
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = J
	aP = 1
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = d0<<(uint(aP)%32) | aP
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ih<<(uint(aP)%32) | aP
	ii = *(*int32)(unsafe.Add(a, _consts[88]))
	aQ = c - -64
	aR = ii
	K = d0
	goto bs
bt:
	ik = m.G1
	if ik == 2 {
		goto bZ
	}
	aS = 3
	b2 = aQ
	b3 = aR
b0:
	is = m.G1
	it = m.G1
	if it == 2 {
		goto b1
	}
	d1 = 0
b2:
	if base.B2i32(is == 0)|base.B2i32(d1 == 0) != 0 {
		goto b3
	}
	d3 = aS
b4:
	iC = m.G1
	if iC == 0 {
		goto b5
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	iM = m.G1
	if iM == 1 {
		g = e
		h = d
		i = D
		j = aQ
		k = O
		l = aR
		n = w
		o = K
		p = r
		q = 3
		goto a
	}
	ac = d4
	goto bu
bZ:
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in - 12
	io = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(io)))
	ip = *(*int32)(unsafe.Add(a, uint32(b1)))
	iq = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	ir = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	aS = ip
	b2 = iq
	b3 = ir
	goto b0
b6:
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = d2
	iF = m.G2
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = iH + 4
	iI = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = aS
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = b2
	*(*int32)(unsafe.Add(a, uint32(b4)+8)) = b3
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL + 12
	d4 = 0
	goto f
b1:
	iu = m.G2
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = iw - 4
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	d1 = iz
	goto b2
b3:
	d2 = 0
	m.StepsLeft = b - 1
	iA = Fn7658(m, aS, b2, b3, d2)
	a = m.M
	b = m.StepsLeft
	iB = m.G1
	if iB == 1 {
		goto b6
	}
	d3 = iA
	goto b4
b5:
	d4 = d3
	goto f
bv:
	ad = aR
	goto bw
bx:
	d5 = iN
	goto by
bz:
	iP = m.G1
	if base.B2i32(iP == 0)|base.B2i32(f == 4) != 0 {
		goto b7
	}
	d6 = ad
b8:
	V = d6
	goto bA
b7:
	m.StepsLeft = b - 1
	iQ = Fn7648(m, ac)
	a = m.M
	b = m.StepsLeft
	iR = m.G1
	if iR == 1 {
		g = e
		h = d
		i = D
		j = ac
		k = O
		l = ad
		n = w
		o = K
		p = r
		q = 4
		goto a
	}
	d6 = iQ
	goto b8
bB:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = O
	iT = *(*int32)(unsafe.Add(a, _consts[89]))
	aT = c - -64
	aU = iT
	goto bC
bD:
	d7 = 2
	iV = m.G1
	if iV == d7 {
		goto b9
	}
	aV = d7
	b6 = aT
	b7 = aU
ca:
	i3 = m.G1
	i4 = m.G1
	if i4 == 2 {
		goto cb
	}
	d8 = 0
cc:
	if base.B2i32(i3 == 0)|base.B2i32(d8 == 0) != 0 {
		goto cd
	}
	ea = aV
ce:
	jd = m.G1
	if jd == 0 {
		goto cf
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	jn = m.G1
	if jn == 1 {
		g = e
		h = d
		i = D
		j = aT
		k = aU
		l = V
		n = w
		o = K
		p = r
		q = 5
		goto a
	}
	P = eb
	goto bE
b9:
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY - 12
	iZ = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	i0 = *(*int32)(unsafe.Add(a, uint32(b5)))
	i1 = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	i2 = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	aV = i0
	b6 = i1
	b7 = i2
	goto ca
cg:
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = d9
	jg = m.G2
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = ji + 4
	jj = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = aV
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = b6
	*(*int32)(unsafe.Add(a, uint32(b8)+8)) = b7
	jk = m.G2
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = jm + 12
	eb = 0
	goto g
cb:
	i5 = m.G2
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i7 - 4
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	d8 = ja
	goto cc
cd:
	d9 = 0
	m.StepsLeft = b - 1
	jb = Fn7658(m, aV, b6, b7, d9)
	a = m.M
	b = m.StepsLeft
	jc = m.G1
	if jc == 1 {
		goto cg
	}
	ea = jb
	goto ce
cf:
	eb = ea
	goto g
bF:
	ae = aT
	goto bG
bH:
	ec = jo
	goto bI
bJ:
	jq = m.G1
	if base.B2i32(jq == 0)|base.B2i32(f == 6) != 0 {
		goto ch
	}
	ed = ae
ci:
	b9 = ed
	goto bK
ch:
	m.StepsLeft = b - 1
	jr = Fn7648(m, P)
	a = m.M
	b = m.StepsLeft
	js = m.G1
	if js == 1 {
		g = e
		h = d
		i = D
		j = ae
		k = P
		l = V
		n = w
		o = K
		p = r
		q = 6
		goto a
	}
	ed = jr
	goto ci
bL:
	m.StepsLeft = b - 1
	ju = Fn4030(m, w, P)
	a = m.M
	b = m.StepsLeft
	jv = m.G1
	if jv == 1 {
		g = e
		h = d
		i = D
		j = b9
		k = P
		l = V
		n = w
		o = K
		p = r
		q = 7
		goto a
	}
	ca = ju
	goto bM
bN:
	cb = *(*int32)(unsafe.Add(a, uint32(D)))
	if cb != 0 {
		D = cb
		dQ = ca
		dR = P
		aJ = V
		aK = K
		goto bg
	}
	ee = cb
	goto bO
N:
	af = ef
	goto O
P:
	eg = jx
	goto Q
R:
	jz = m.G1
	if base.B2i32(jz == 0)|base.B2i32(f == 8) != 0 {
		goto cj
	}
	eh = af
ck:
	ei = eh
	goto S
cj:
	m.StepsLeft = b - 1
	jA = Fn7648(m, w)
	a = m.M
	b = m.StepsLeft
	jB = m.G1
	if jB == 1 {
		g = e
		h = d
		i = af
		j = cc
		k = cd
		l = W
		n = w
		o = Q
		p = r
		q = 8
		goto a
	}
	eh = jA
	goto ck
T:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = w
	ej = d + 260
	jD = *(*int32)(unsafe.Add(a, uint32(ej)))
	ce = d + 256
	cf = ej
	L = jD
	goto U
V:
	if L != 0 {
		jF = *(*int32)(unsafe.Add(a, uint32(ce)))
		aW = 1
		*(*int32)(unsafe.Add(a, uint32(c)+72)) = L<<(uint(aW)%32) | aW
		*(*int32)(unsafe.Add(a, uint32(c)+64)) = J
		*(*int32)(unsafe.Add(a, uint32(c)+68)) = jF<<(uint(aW)%32) | aW
		jG = *(*int32)(unsafe.Add(a, _consts[88]))
		aX = c - -64
		aY = jG
		goto W
	}
	a0 = 2
	a1 = cf
	goto c
X:
	jI = m.G1
	if jI == 2 {
		goto cl
	}
	aZ = 3
	ch = aX
	ci = aY
cm:
	jQ = m.G1
	jR = m.G1
	if jR == 2 {
		goto cn
	}
	ek = 0
co:
	if base.B2i32(jQ == 0)|base.B2i32(ek == 0) != 0 {
		goto cp
	}
	em = aZ
cq:
	j0 = m.G1
	if j0 == 0 {
		goto cr
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ka = m.G1
	if ka == 1 {
		g = e
		h = d
		i = aX
		j = aY
		k = L
		l = W
		n = w
		o = Q
		p = r
		q = 9
		goto a
	}
	ag = en
	goto Y
cl:
	jJ = m.G2
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = jL - 12
	jM = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(jM)))
	jN = *(*int32)(unsafe.Add(a, uint32(cg)))
	jO = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	jP = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	aZ = jN
	ch = jO
	ci = jP
	goto cm
cs:
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = el
	j3 = m.G2
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = j5 + 4
	j6 = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = aZ
	*(*int32)(unsafe.Add(a, uint32(cj)+4)) = ch
	*(*int32)(unsafe.Add(a, uint32(cj)+8)) = ci
	j7 = m.G2
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = j9 + 12
	en = 0
	goto h
cn:
	jS = m.G2
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jU - 4
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	ek = jX
	goto co
cp:
	el = 0
	m.StepsLeft = b - 1
	jY = Fn7658(m, aZ, ch, ci, el)
	a = m.M
	b = m.StepsLeft
	jZ = m.G1
	if jZ == 1 {
		goto cs
	}
	em = jY
	goto cq
cr:
	en = em
	goto h
Z:
	eo = base.B2i32(y == 0)
	if y == 0 {
		a0 = ag
		a1 = eo
		goto c
	}
	ck = eo
	goto aa
ab:
	m.StepsLeft = b - 1
	kd = Fn7648(m, ag)
	a = m.M
	b = m.StepsLeft
	ke = m.G1
	if ke == 1 {
		g = e
		h = d
		i = ag
		j = ck
		k = L
		l = W
		n = w
		o = Q
		p = r
		q = 10
		goto a
	}
	ep = kd
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = a0
	kg = *(*int32)(unsafe.Add(a, uint32(d+276)))
	a2 = kg
	goto ae
af:
	eq = 0
	ki = m.G1
	if ki == 2 {
		goto ct
	}
	a3 = a2
	es = eq
cu:
	kp = m.G1
	if kp == 2 {
		goto cv
	}
	et = eq
cw:
	kw = m.G1
	if kw == 0 {
		goto cx
	}
	cl = es
cy:
	ky = m.G1
	eu = 0
	if base.B2i32(ky == eu)|base.B2i32(et == eu) != 0 {
		goto cz
	}
	ev = a3
cA:
	kB = m.G1
	if kB == 0 {
		goto cB
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	kL = m.G1
	if kL == 1 {
		g = e
		h = d
		i = a2
		j = a1
		k = L
		l = W
		n = w
		o = Q
		p = r
		q = 11
		goto a
	}
	t = ex
	goto ag
ct:
	kj = m.G2
	kk = m.G2
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(kj))) = kl - 8
	km = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(km)))
	kn = *(*int32)(unsafe.Add(a, uint32(er)))
	ko = *(*int32)(unsafe.Add(a, uint32(er)+4))
	a3 = kn
	es = ko
	goto cu
cC:
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = 0
	kE = m.G2
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = kG + 4
	kH = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = a3
	*(*int32)(unsafe.Add(a, uint32(ew)+4)) = cl
	kI = m.G2
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(kI))) = kK + 8
	ex = 0
	goto i
cv:
	kq = m.G2
	kr = m.G2
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	*(*int32)(unsafe.Add(a, uint32(kq))) = ks - 4
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	et = kv
	goto cw
cx:
	kx = *(*int32)(unsafe.Add(a, _consts[87]))
	cl = kx
	goto cy
cz:
	m.StepsLeft = b - 1
	kz = Fn4010(m, cl, a3)
	a = m.M
	b = m.StepsLeft
	kA = m.G1
	if kA == 1 {
		goto cC
	}
	ev = kz
	goto cA
cB:
	ex = ev
	goto i
ah:
	ey = *(*int32)(unsafe.Add(a, uint32(d+280)))
	cm = ey
	a4 = base.B2i32(ey == 0)
	goto ai
aj:
	ez = kN
	goto ak
al:
	s = cm
	cn = a4
	X = L
	Y = w
	a5 = Q
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kO = m.G1
	if base.B2i32(kO == 0)|base.B2i32(f == 12) != 0 {
		goto cE
	}
	a6 = cn
cF:
	ll = m.G1
	if base.B2i32(ll == 0)|base.B2i32(f == 13) != 0 {
		goto cG
	}
	cv = a6
cH:
	lS = m.G1
	if lS == 0 {
		goto cI
	}
	a7 = cv
	x = a5
cJ:
	lV = m.G1
	if base.B2i32(lV == 0)|base.B2i32(f == 14) != 0 {
		goto cK
	}
	bd = a7
cL:
	mG = m.G1
	if base.B2i32(mG == 0)|base.B2i32(f == 15) != 0 {
		goto cM
	}
	z = Y
cN:
	mJ = m.G1
	if mJ == 0 {
		goto cO
	}
	bf = bd
	bg = X
cP:
	mN = m.G1
	if base.B2i32(mN == 0)|base.B2i32(f == 16) != 0 {
		goto cQ
	}
	E = bg
cR:
	nh = m.G1
	ni = m.G1
	if ni != 0 {
		goto cS
	}
	aj = base.B2i32(y == 0)
cT:
	if aj != 0 {
		goto cU
	}
	e3 = 1
cV:
	if e3 != 0 {
		goto cW
	}
	e5 = aj
cX:
	nm = m.G1
	if nm == 0 {
		goto cY
	}
	N = e5
cZ:
	np = m.G1
	if np == 0 {
		goto c0
	}
	cH = N
c1:
	nq = m.G1
	if base.B2i32(nq == 0)|base.B2i32(f == 18) != 0 {
		goto c2
	}
	bi = cH
c3:
	nt = m.G1
	if nt == 0 {
		goto c4
	}
	e7 = bi
c5:
	nu = m.G1
	if nu == 0 {
		goto c6
	}
	cJ = e7
c7:
	nv = m.G1
	if base.B2i32(nv == 0)|base.B2i32(f == 19) != 0 {
		goto c8
	}
	bj = cJ
c9:
	ny = m.G1
	if ny == 0 {
		goto da
	}
	e8 = bj
db:
	nz = m.G1
	if nz == 0 {
		goto dc
	}
	cL = e8
dd:
	nA = m.G1
	if base.B2i32(nA == 0)|base.B2i32(f == 20) != 0 {
		goto de
	}
	bk = cL
df:
	nD = m.G1
	if nD == 0 {
		goto dg
	}
	e9 = bk
dh:
	nE = m.G1
	if nE == 0 {
		goto di
	}
	cN = e9
dj:
	nF = m.G1
	if base.B2i32(nF == 0)|base.B2i32(f == 21) != 0 {
		goto dk
	}
	bl = cN
dl:
	nI = m.G1
	if nI == 0 {
		goto dm
	}
	fa = bl
dn:
	nJ = m.G1
	if nJ == 0 {
		goto do
	}
	cP = fa
dp:
	nK = m.G1
	if base.B2i32(nK == 0)|base.B2i32(f == 22) != 0 {
		goto dq
	}
	cQ = cP
dr:
	nN = m.G1
	if nN == 0 {
		goto ds
	}
dt:
	F = cQ
b:
	nO = m.G1
	if nO == 0 {
		goto du
	}
	bm = F
	bn = E
dv:
	nR = m.G1
	if base.B2i32(nR == 0)|base.B2i32(f == 23) != 0 {
		goto dw
	}
	R = bn
dx:
	ol = m.G1
	om = m.G1
	if om != 0 {
		goto dy
	}
	ak = base.B2i32(y == 0)
dz:
	if ak != 0 {
		goto dA
	}
	fg = 1
dB:
	if fg != 0 {
		goto dC
	}
	cV = ak
dD:
	oq = m.G1
	if base.B2i32(oq == 0)|base.B2i32(f == 25) != 0 {
		goto dE
	}
	cW = cV
dF:
	ot = m.G1
	if ot == 0 {
		goto dG
	}
	fi = s
dH:
	fj = fi
	bp = cW
	al = R
	am = z
	an = x
	goto am
cE:
	eA = 0
	kP = m.G1
	if kP == 2 {
		goto dI
	}
	co = s
dJ:
	kW = m.G1
	if kW == 2 {
		goto dK
	}
	eB = eA
dL:
	k3 = m.G1
	if k3 != 0 {
		goto dM
	}
	eC = *(*int32)(unsafe.Add(a, uint32(co+12)))
	cp = eC
	eD = base.B2i32(uint32(eC) < 331)
dN:
	k4 = m.G1
	eE = 0
	if eD&base.B2i32(k4 == eE) == eE {
		goto dO
	}
dP:
	k8 = m.G1
	if k8 == 0 {
		goto dQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	lk = m.G1
	if lk == 1 {
		g = e
		h = d
		i = s
		j = cn
		k = X
		l = t
		n = Y
		o = a5
		p = r
		q = 12
		goto a
	}
	a6 = eH
	goto cF
dI:
	kQ = m.G2
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	*(*int32)(unsafe.Add(a, uint32(kQ))) = kS - 4
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	co = kV
	goto dJ
dR:
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = 0
	lc = m.G2
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	eG = 4
	*(*int32)(unsafe.Add(a, uint32(lc))) = le + eG
	lf = m.G2
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = cp
	lh = m.G2
	li = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(lh))) = lj + eG
	eH = 0
	goto j
dK:
	kX = m.G2
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kX))) = kZ - 4
	k0 = m.G2
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	eB = k2
	goto dL
dM:
	cp = co
	eD = eA
	goto dN
dO:
	k5 = m.G1
	eF = 0
	if base.B2i32(k5 == eF)|base.B2i32(eB == eF) != 0 {
		goto dS
	}
dT:
	k7 = m.G1
	if k7 == 0 {
		goto dU
	}
	goto dP
dS:
	m.StepsLeft = b - 1
	Fn12587(m, 25373691, 25299365, 2071, 25267776)
	a = m.M
	b = m.StepsLeft
	k6 = m.G1
	if k6 == 1 {
		goto dR
	}
	goto dT
dU:
	base.Wasm_trap_unreachable()
	for {
	}
dQ:
	k9 = *(*int32)(unsafe.Add(a, uint32(cp<<2)+uint32(_consts[90])))
	eH = k9
	goto j
cG:
	cq = 0
	lm = m.G1
	if lm == 2 {
		goto dV
	}
	ah = a6
	eI = cq
	eJ = cq
dW:
	lu = m.G1
	if lu == 2 {
		goto dX
	}
	eK = cq
dY:
	lB = m.G1
	if lB == 0 {
		goto dZ
	}
	cs = eI
	ct = eJ
d0:
	lE = m.G1
	eL = 0
	if base.B2i32(lE == eL)|base.B2i32(eK == eL) != 0 {
		goto d1
	}
	eN = ah
d2:
	lH = m.G1
	if lH == 0 {
		goto d3
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	lR = m.G1
	if lR == 1 {
		g = e
		h = d
		i = s
		j = a6
		k = X
		l = t
		n = Y
		o = a5
		p = r
		q = 13
		goto a
	}
	cv = eO
	goto cH
dV:
	ln = m.G2
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = lp - 12
	lq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(lq)))
	lr = *(*int32)(unsafe.Add(a, uint32(cr)))
	ls = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	lt = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	ah = lr
	eI = lt
	eJ = ls
	goto dW
d4:
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lJ))) = eM
	lK = m.G2
	lL = m.G2
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	*(*int32)(unsafe.Add(a, uint32(lK))) = lM + 4
	lN = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = ah
	*(*int32)(unsafe.Add(a, uint32(cu)+4)) = ct
	*(*int32)(unsafe.Add(a, uint32(cu)+8)) = cs
	lO = m.G2
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = lQ + 12
	eO = 0
	goto k
dX:
	lv = m.G2
	lw = m.G2
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	*(*int32)(unsafe.Add(a, uint32(lv))) = lx - 4
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	eK = lA
	goto dY
dZ:
	m.StepsLeft = b - 1
	lC = Fn12725(m, ah)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	lD = Fn4659(m)
	a = m.M
	b = m.StepsLeft
	cs = lC
	ct = lD
	goto d0
d1:
	eM = 0
	m.StepsLeft = b - 1
	lF = Fn9993(m, ah, cs, ct, eM)
	a = m.M
	b = m.StepsLeft
	lG = m.G1
	if lG == 1 {
		goto d4
	}
	eN = lF
	goto d2
d3:
	eO = eN
	goto k
cI:
	m.StepsLeft = b - 1
	lT = Fn10002(m, cv)
	a = m.M
	b = m.StepsLeft
	lU = *(*int32)(unsafe.Add(a, uint32(s+16)))
	a7 = lU
	x = lT
	goto cJ
cK:
	cw = 0
	lW = m.G1
	if lW == 2 {
		goto d5
	}
	cx = a7
	a9 = aC
	cy = cw
	eP = cw
d6:
	mb = m.G1
	if mb == 2 {
		goto d7
	}
	cz = cw
d8:
	mi = m.G1
	if mi == 0 {
		goto d9
	}
	ba = eP
ea:
	mk = m.G1
	if mk == 0 {
		goto eb
	}
	bb = cx
ec:
	mm = m.G1
	eQ = 0
	if base.B2i32(mm == eQ)|base.B2i32(cz == eQ) != 0 {
		goto ed
	}
ee:
	mo = m.G1
	if mo == 0 {
		goto ef
	}
	ai = bb
eg:
	mp = m.G1
	if mp == 0 {
		goto eh
	}
	cA = cy
	cB = ba
ei:
	ms = m.G1
	if base.B2i32(ms == 0)|base.B2i32(cz == 1) != 0 {
		goto ej
	}
	eT = ai
ek:
	mv = m.G1
	if mv == 0 {
		goto el
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	mF = m.G1
	if mF == 1 {
		g = e
		h = d
		i = s
		j = a7
		k = X
		l = t
		n = Y
		o = x
		p = r
		q = 14
		goto a
	}
	bd = eY
	goto cL
d5:
	lX = m.G2
	lY = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	*(*int32)(unsafe.Add(a, uint32(lX))) = lZ - 16
	l6 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(l6)))
	l7 = *(*int32)(unsafe.Add(a, uint32(a8)))
	l8 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	l9 = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	ma = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	cx = l7
	a9 = l8
	cy = ma
	eP = l9
	goto d6
m:
	mw = m.G2
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	*(*int32)(unsafe.Add(a, uint32(mx))) = eX
	my = m.G2
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	*(*int32)(unsafe.Add(a, uint32(my))) = mA + 4
	mB = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(mB)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = eU
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(bc)+8)) = eW
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = eV
	mC = m.G2
	mD = m.G2
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	*(*int32)(unsafe.Add(a, uint32(mC))) = mE + 16
	eY = 0
	goto l
d7:
	mc = m.G2
	md = m.G2
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	*(*int32)(unsafe.Add(a, uint32(mc))) = me - 4
	mf = m.G2
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	cz = mh
	goto d8
d9:
	mj = *(*int32)(unsafe.Add(a, uint32(a9+12)))
	ba = base.B2i32(mj == 1)
	goto ea
eb:
	if ba != 0 {
		ai = cx
		goto eg
	}
	ml = *(*int32)(unsafe.Add(a, _consts[82]))
	bb = ml
	goto ec
ed:
	eR = 0
	m.StepsLeft = b - 1
	Fn5082(m, bb, 25235538, eR)
	a = m.M
	b = m.StepsLeft
	mn = m.G1
	if mn == 1 {
		eU = bb
		eV = cy
		eW = ba
		eX = eR
		goto m
	}
	goto ee
ef:
	base.Wasm_trap_unreachable()
	for {
	}
eh:
	mq = *(*int32)(unsafe.Add(a, _consts[78]))
	m.StepsLeft = b - 1
	mr = Fn12725(m, ai)
	a = m.M
	b = m.StepsLeft
	cA = mr
	cB = mq
	goto ei
ej:
	m.StepsLeft = b - 1
	mt = Fn9521(m, cB, ai, cA, a9)
	a = m.M
	b = m.StepsLeft
	eS = 1
	mu = m.G1
	if mu == eS {
		eU = ai
		eV = cA
		eW = cB
		eX = eS
		goto m
	}
	eT = mt
	goto ek
el:
	eY = eT
	goto l
cM:
	m.StepsLeft = b - 1
	mH = Fn7648(m, bd)
	a = m.M
	b = m.StepsLeft
	mI = m.G1
	if mI == 1 {
		g = e
		h = d
		i = s
		j = bd
		k = X
		l = t
		n = Y
		o = x
		p = r
		q = 15
		goto a
	}
	z = mH
	goto cN
cO:
	tp = *(*int64)(unsafe.Add(a, uint32(s+4)))
	*(*int64)(unsafe.Add(a, uint32(c+88))) = tp
	mK = *(*int32)(unsafe.Add(a, uint32(c)+88))
	tq = *(*int64)(unsafe.Add(a, uint32(s+4)))
	*(*int64)(unsafe.Add(a, uint32(c+80))) = tq
	mL = *(*int32)(unsafe.Add(a, uint32(c)+84))
	be = 1
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = mK<<(uint(be)%32) | be
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = mL<<(uint(be)%32) | be
	mM = *(*int32)(unsafe.Add(a, _consts[88]))
	bf = c - -64
	bg = mM
	goto cP
cQ:
	mO = m.G1
	if mO == 2 {
		goto em
	}
	bh = 3
	cD = bf
	cE = bg
en:
	mW = m.G1
	mX = m.G1
	if mX == 2 {
		goto eo
	}
	eZ = 0
ep:
	if base.B2i32(mW == 0)|base.B2i32(eZ == 0) != 0 {
		goto eq
	}
	e1 = bh
er:
	m6 = m.G1
	if m6 == 0 {
		goto es
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ng = m.G1
	if ng == 1 {
		g = e
		h = d
		i = s
		j = bf
		k = bg
		l = t
		n = z
		o = x
		p = r
		q = 16
		goto a
	}
	E = e2
	goto cR
em:
	mP = m.G2
	mQ = m.G2
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	*(*int32)(unsafe.Add(a, uint32(mP))) = mR - 12
	mS = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(mS)))
	mT = *(*int32)(unsafe.Add(a, uint32(cC)))
	mU = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	mV = *(*int32)(unsafe.Add(a, uint32(cC)+8))
	bh = mT
	cD = mU
	cE = mV
	goto en
et:
	m7 = m.G2
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	*(*int32)(unsafe.Add(a, uint32(m8))) = e0
	m9 = m.G2
	na = m.G2
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	*(*int32)(unsafe.Add(a, uint32(m9))) = nb + 4
	nc = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(nc)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = bh
	*(*int32)(unsafe.Add(a, uint32(cF)+4)) = cD
	*(*int32)(unsafe.Add(a, uint32(cF)+8)) = cE
	nd = m.G2
	ne = m.G2
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	*(*int32)(unsafe.Add(a, uint32(nd))) = nf + 12
	e2 = 0
	goto n
eo:
	mY = m.G2
	mZ = m.G2
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	*(*int32)(unsafe.Add(a, uint32(mY))) = m0 - 4
	m1 = m.G2
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	eZ = m3
	goto ep
eq:
	e0 = 0
	m.StepsLeft = b - 1
	m4 = Fn7658(m, bh, cD, cE, e0)
	a = m.M
	b = m.StepsLeft
	m5 = m.G1
	if m5 == 1 {
		goto et
	}
	e1 = m4
	goto er
es:
	e2 = e1
	goto n
cS:
	aj = bf
	goto cT
cU:
	e3 = nh
	goto cV
cW:
	nj = m.G1
	if base.B2i32(nj == 0)|base.B2i32(f == 17) != 0 {
		goto eu
	}
	e4 = aj
ev:
	e5 = e4
	goto cX
eu:
	m.StepsLeft = b - 1
	nk = Fn7648(m, E)
	a = m.M
	b = m.StepsLeft
	nl = m.G1
	if nl == 1 {
		g = e
		h = d
		i = s
		j = aj
		k = E
		l = t
		n = z
		o = x
		p = r
		q = 17
		goto a
	}
	e4 = nk
	goto ev
cY:
	e6 = 12
	nn = *(*int32)(unsafe.Add(a, uint32(s+e6)))
	no = int32(*(*uint8)(unsafe.Add(a, uint32(nn*e6)+uint32(_consts[91]))))
	N = no
	goto cZ
c0:
	switch N {
	case 0:
	case 1:
		e7 = N
		goto c5
	case 2:
		e8 = N
		goto db
	case 3:
		e9 = N
		goto dh
	case 4:
		fa = N
		goto dn
	default:
		gt = e
		gu = d
		dw = s
		bO = N
		dx = E
		dy = t
		dz = z
		dA = x
		dB = r
		goto aU
	}
	cG = *(*int32)(unsafe.Add(a, _consts[92]))
	if cG != 0 {
		F = cG
		goto b
	}
	cH = cG
	goto c1
c2:
	m.StepsLeft = b - 1
	nr = Fn9994(m, 25171643, 6)
	a = m.M
	b = m.StepsLeft
	ns = m.G1
	if ns == 1 {
		g = e
		h = d
		i = s
		j = cH
		k = E
		l = t
		n = z
		o = x
		p = r
		q = 18
		goto a
	}
	bi = nr
	goto c3
c4:
	*(*int32)(unsafe.Add(a, _consts[92])) = bi
	F = bi
	goto b
c6:
	cI = *(*int32)(unsafe.Add(a, _consts[93]))
	if cI != 0 {
		F = cI
		goto b
	}
	cJ = cI
	goto c7
c8:
	m.StepsLeft = b - 1
	nw = Fn9994(m, 25179893, 8)
	a = m.M
	b = m.StepsLeft
	nx = m.G1
	if nx == 1 {
		g = e
		h = d
		i = s
		j = cJ
		k = E
		l = t
		n = z
		o = x
		p = r
		q = 19
		goto a
	}
	bj = nw
	goto c9
da:
	*(*int32)(unsafe.Add(a, _consts[93])) = bj
	F = bj
	goto b
dc:
	cK = *(*int32)(unsafe.Add(a, _consts[94]))
	if cK != 0 {
		F = cK
		goto b
	}
	cL = cK
	goto dd
de:
	m.StepsLeft = b - 1
	nB = Fn9994(m, 25293620, 4)
	a = m.M
	b = m.StepsLeft
	nC = m.G1
	if nC == 1 {
		g = e
		h = d
		i = s
		j = cL
		k = E
		l = t
		n = z
		o = x
		p = r
		q = 20
		goto a
	}
	bk = nB
	goto df
dg:
	*(*int32)(unsafe.Add(a, _consts[94])) = bk
	F = bk
	goto b
di:
	cM = *(*int32)(unsafe.Add(a, _consts[95]))
	if cM != 0 {
		F = cM
		goto b
	}
	cN = cM
	goto dj
dk:
	m.StepsLeft = b - 1
	nG = Fn9994(m, 25245200, 5)
	a = m.M
	b = m.StepsLeft
	nH = m.G1
	if nH == 1 {
		g = e
		h = d
		i = s
		j = cN
		k = E
		l = t
		n = z
		o = x
		p = r
		q = 21
		goto a
	}
	bl = nG
	goto dl
dm:
	*(*int32)(unsafe.Add(a, _consts[95])) = bl
	F = bl
	goto b
do:
	cO = *(*int32)(unsafe.Add(a, _consts[96]))
	if cO != 0 {
		F = cO
		goto b
	}
	cP = cO
	goto dp
dq:
	fb = 22
	m.StepsLeft = b - 1
	nL = Fn9994(m, 25166605, fb)
	a = m.M
	b = m.StepsLeft
	nM = m.G1
	if nM == 1 {
		g = e
		h = d
		i = s
		j = cP
		k = E
		l = t
		n = z
		o = x
		p = r
		q = fb
		goto a
	}
	cQ = nL
	goto dr
ds:
	*(*int32)(unsafe.Add(a, _consts[96])) = cQ
	goto dt
du:
	m.StepsLeft = b - 1
	nP = Fn10002(m, F)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = nP
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = x
	nQ = *(*int32)(unsafe.Add(a, _consts[97]))
	bm = c - -64
	bn = nQ
	goto dv
dw:
	nS = m.G1
	if nS == 2 {
		goto ew
	}
	bo = 4
	cS = bm
	cT = bn
ex:
	n0 = m.G1
	n1 = m.G1
	if n1 == 2 {
		goto ey
	}
	fc = 0
ez:
	if base.B2i32(n0 == 0)|base.B2i32(fc == 0) != 0 {
		goto eA
	}
	fe = bo
eB:
	oa = m.G1
	if oa == 0 {
		goto eC
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ok = m.G1
	if ok == 1 {
		g = e
		h = d
		i = s
		j = bm
		k = bn
		l = t
		n = z
		o = x
		p = r
		q = 23
		goto a
	}
	R = ff
	goto dx
ew:
	nT = m.G2
	nU = m.G2
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	*(*int32)(unsafe.Add(a, uint32(nT))) = nV - 12
	nW = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(nW)))
	nX = *(*int32)(unsafe.Add(a, uint32(cR)))
	nY = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	nZ = *(*int32)(unsafe.Add(a, uint32(cR)+8))
	bo = nX
	cS = nY
	cT = nZ
	goto ex
eD:
	ob = m.G2
	oc = *(*int32)(unsafe.Add(a, uint32(ob)))
	*(*int32)(unsafe.Add(a, uint32(oc))) = fd
	od = m.G2
	oe = m.G2
	of = *(*int32)(unsafe.Add(a, uint32(oe)))
	*(*int32)(unsafe.Add(a, uint32(od))) = of + 4
	og = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(og)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = bo
	*(*int32)(unsafe.Add(a, uint32(cU)+4)) = cS
	*(*int32)(unsafe.Add(a, uint32(cU)+8)) = cT
	oh = m.G2
	oi = m.G2
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	*(*int32)(unsafe.Add(a, uint32(oh))) = oj + 12
	ff = 0
	goto o
ey:
	n2 = m.G2
	n3 = m.G2
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	*(*int32)(unsafe.Add(a, uint32(n2))) = n4 - 4
	n5 = m.G2
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	fc = n7
	goto ez
eA:
	fd = 0
	m.StepsLeft = b - 1
	n8 = Fn7658(m, bo, cS, cT, fd)
	a = m.M
	b = m.StepsLeft
	n9 = m.G1
	if n9 == 1 {
		goto eD
	}
	fe = n8
	goto eB
eC:
	ff = fe
	goto o
dy:
	ak = bm
	goto dz
dA:
	fg = ol
	goto dB
dC:
	on = m.G1
	if base.B2i32(on == 0)|base.B2i32(f == 24) != 0 {
		goto eE
	}
	fh = ak
eF:
	cV = fh
	goto dD
eE:
	m.StepsLeft = b - 1
	oo = Fn7648(m, R)
	a = m.M
	b = m.StepsLeft
	op = m.G1
	if op == 1 {
		g = e
		h = d
		i = s
		j = ak
		k = R
		l = t
		n = z
		o = x
		p = r
		q = 24
		goto a
	}
	fh = oo
	goto eF
dE:
	m.StepsLeft = b - 1
	or = Fn4030(m, t, R)
	a = m.M
	b = m.StepsLeft
	os = m.G1
	if os == 1 {
		g = e
		h = d
		i = s
		j = cV
		k = R
		l = t
		n = z
		o = x
		p = r
		q = 25
		goto a
	}
	cW = or
	goto dF
dG:
	cX = *(*int32)(unsafe.Add(a, uint32(s)))
	if cX != 0 {
		s = cX
		cn = cW
		X = R
		Y = z
		a5 = x
		goto cD
	}
	fi = cX
	goto dH
an:
	ao = fj
	goto ao
ap:
	fk = ou
	goto aq
ar:
	ow = m.G1
	if base.B2i32(ow == 0)|base.B2i32(f == 26) != 0 {
		goto eG
	}
	fl = ao
eH:
	fm = fl
	goto as
eG:
	m.StepsLeft = b - 1
	ox = Fn7648(m, t)
	a = m.M
	b = m.StepsLeft
	oy = m.G1
	if oy == 1 {
		g = e
		h = d
		i = ao
		j = bp
		k = al
		l = t
		n = am
		o = an
		p = r
		q = 26
		goto a
	}
	fl = ox
	goto eH
at:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = t
	oA = *(*int32)(unsafe.Add(a, uint32(d+264)))
	bq = oA
	goto au
av:
	fn = 0
	oC = m.G1
	if oC == 2 {
		goto eI
	}
	br = bq
	fp = fn
eJ:
	oJ = m.G1
	if oJ == 2 {
		goto eK
	}
	fq = fn
eL:
	oQ = m.G1
	if oQ == 0 {
		goto eM
	}
	cY = fp
eN:
	oS = m.G1
	fr = 0
	if base.B2i32(oS == fr)|base.B2i32(fq == fr) != 0 {
		goto eO
	}
	fs = br
eP:
	oV = m.G1
	if oV == 0 {
		goto eQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	o5 = m.G1
	if o5 == 1 {
		g = e
		h = d
		i = bq
		j = bp
		k = al
		l = t
		n = am
		o = an
		p = r
		q = 27
		goto a
	}
	u = fu
	goto aw
eI:
	oD = m.G2
	oE = m.G2
	oF = *(*int32)(unsafe.Add(a, uint32(oE)))
	*(*int32)(unsafe.Add(a, uint32(oD))) = oF - 8
	oG = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(oG)))
	oH = *(*int32)(unsafe.Add(a, uint32(fo)))
	oI = *(*int32)(unsafe.Add(a, uint32(fo)+4))
	br = oH
	fp = oI
	goto eJ
eR:
	oW = m.G2
	oX = *(*int32)(unsafe.Add(a, uint32(oW)))
	*(*int32)(unsafe.Add(a, uint32(oX))) = 0
	oY = m.G2
	oZ = m.G2
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	*(*int32)(unsafe.Add(a, uint32(oY))) = o0 + 4
	o1 = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(o1)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = br
	*(*int32)(unsafe.Add(a, uint32(ft)+4)) = cY
	o2 = m.G2
	o3 = m.G2
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	*(*int32)(unsafe.Add(a, uint32(o2))) = o4 + 8
	fu = 0
	goto p
eK:
	oK = m.G2
	oL = m.G2
	oM = *(*int32)(unsafe.Add(a, uint32(oL)))
	*(*int32)(unsafe.Add(a, uint32(oK))) = oM - 4
	oN = m.G2
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	oP = *(*int32)(unsafe.Add(a, uint32(oO)))
	fq = oP
	goto eL
eM:
	oR = *(*int32)(unsafe.Add(a, _consts[87]))
	cY = oR
	goto eN
eO:
	m.StepsLeft = b - 1
	oT = Fn4010(m, cY, br)
	a = m.M
	b = m.StepsLeft
	oU = m.G1
	if oU == 1 {
		goto eR
	}
	fs = oT
	goto eP
eQ:
	fu = fs
	goto p
ax:
	fv = *(*int32)(unsafe.Add(a, uint32(d+268)))
	cZ = fv
	bs = base.B2i32(fv == 0)
	goto ay
az:
	fw = o7
	goto aA
aB:
	v = cZ
	c0 = bs
	Z = al
	aa = am
	bt = an
	G = r
eS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o8 = m.G1
	if base.B2i32(o8 == 0)|base.B2i32(f == 28) != 0 {
		goto eT
	}
	bu = c0
eU:
	pF = m.G1
	if base.B2i32(pF == 0)|base.B2i32(f == 29) != 0 {
		goto eV
	}
	c8 = bu
eW:
	qc = m.G1
	if qc == 0 {
		goto eX
	}
	bv = c8
	B = bt
eY:
	qf = m.G1
	if base.B2i32(qf == 0)|base.B2i32(f == 30) != 0 {
		goto eZ
	}
	bB = bv
e0:
	qU = m.G1
	if base.B2i32(qU == 0)|base.B2i32(f == 31) != 0 {
		goto e1
	}
	H = aa
e2:
	qX = m.G1
	if qX == 0 {
		goto e3
	}
	bD = bB
	bE = Z
e4:
	q1 = m.G1
	if base.B2i32(q1 == 0)|base.B2i32(f == 32) != 0 {
		goto e5
	}
	S = bE
e6:
	rv = m.G1
	rw = m.G1
	if rw != 0 {
		goto e7
	}
	ar = base.B2i32(y == 0)
e8:
	if ar != 0 {
		goto e9
	}
	f0 = 1
fa:
	if f0 != 0 {
		goto fb
	}
	f2 = ar
fc:
	rA = m.G1
	if rA == 0 {
		goto fd
	}
	bG = f2
fe:
	rD = m.G1
	if rD == 0 {
		goto ff
	}
	bH = bG
	bI = G
fg:
	rE = m.G1
	if base.B2i32(rE == 0)|base.B2i32(f == 34) != 0 {
		goto fh
	}
	dj = bH
fi:
	rH = m.G1
	if rH == 0 {
		goto fj
	}
fk:
	bJ = dj
	T = bI
q:
	rI = m.G1
	if rI == 0 {
		goto fl
	}
	bK = bJ
	bL = S
fm:
	rL = m.G1
	if base.B2i32(rL == 0)|base.B2i32(f == 35) != 0 {
		goto fn
	}
	U = bL
fo:
	sf = m.G1
	sg = m.G1
	if sg != 0 {
		goto fp
	}
	as = base.B2i32(y == 0)
fq:
	if as != 0 {
		goto fr
	}
	gc = 1
fs:
	if gc != 0 {
		goto ft
	}
	do = as
fu:
	sk = m.G1
	if base.B2i32(sk == 0)|base.B2i32(f == 37) != 0 {
		goto fv
	}
	dp = do
fw:
	sn = m.G1
	if sn == 0 {
		goto fx
	}
	ge = v
fy:
	gf = ge
	at = dp
	au = U
	av = H
	aw = B
	ax = T
	goto aC
eT:
	fx = 0
	o9 = m.G1
	if o9 == 2 {
		goto fz
	}
	c1 = v
fA:
	pg = m.G1
	if pg == 2 {
		goto fB
	}
	fy = fx
fC:
	pn = m.G1
	if pn != 0 {
		goto fD
	}
	fz = *(*int32)(unsafe.Add(a, uint32(c1+12)))
	c2 = fz
	fA = base.B2i32(uint32(fz) < 331)
fE:
	po = m.G1
	fB = 0
	if fA&base.B2i32(po == fB) == fB {
		goto fF
	}
fG:
	ps = m.G1
	if ps == 0 {
		goto fH
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	pE = m.G1
	if pE == 1 {
		g = e
		h = d
		i = v
		j = c0
		k = Z
		l = u
		n = aa
		o = bt
		p = G
		q = 28
		goto a
	}
	bu = fE
	goto eU
fz:
	pa = m.G2
	pb = m.G2
	pc = *(*int32)(unsafe.Add(a, uint32(pb)))
	*(*int32)(unsafe.Add(a, uint32(pa))) = pc - 4
	pd = m.G2
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	pf = *(*int32)(unsafe.Add(a, uint32(pe)))
	c1 = pf
	goto fA
fI:
	pu = m.G2
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	*(*int32)(unsafe.Add(a, uint32(pv))) = 0
	pw = m.G2
	px = m.G2
	py = *(*int32)(unsafe.Add(a, uint32(px)))
	fD = 4
	*(*int32)(unsafe.Add(a, uint32(pw))) = py + fD
	pz = m.G2
	pA = *(*int32)(unsafe.Add(a, uint32(pz)))
	*(*int32)(unsafe.Add(a, uint32(pA))) = c2
	pB = m.G2
	pC = m.G2
	pD = *(*int32)(unsafe.Add(a, uint32(pC)))
	*(*int32)(unsafe.Add(a, uint32(pB))) = pD + fD
	fE = 0
	goto r
fB:
	ph = m.G2
	pi = m.G2
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	*(*int32)(unsafe.Add(a, uint32(ph))) = pj - 4
	pk = m.G2
	pl = *(*int32)(unsafe.Add(a, uint32(pk)))
	pm = *(*int32)(unsafe.Add(a, uint32(pl)))
	fy = pm
	goto fC
fD:
	c2 = c1
	fA = fx
	goto fE
fF:
	pp = m.G1
	fC = 0
	if base.B2i32(pp == fC)|base.B2i32(fy == fC) != 0 {
		goto fJ
	}
fK:
	pr = m.G1
	if pr == 0 {
		goto fL
	}
	goto fG
fJ:
	m.StepsLeft = b - 1
	Fn12587(m, 25373691, 25299365, 2071, 25267776)
	a = m.M
	b = m.StepsLeft
	pq = m.G1
	if pq == 1 {
		goto fI
	}
	goto fK
fL:
	base.Wasm_trap_unreachable()
	for {
	}
fH:
	pt = *(*int32)(unsafe.Add(a, uint32(c2<<2)+uint32(_consts[90])))
	fE = pt
	goto r
eV:
	c3 = 0
	pG = m.G1
	if pG == 2 {
		goto fM
	}
	ap = bu
	fF = c3
	fG = c3
fN:
	pO = m.G1
	if pO == 2 {
		goto fO
	}
	fH = c3
fP:
	pV = m.G1
	if pV == 0 {
		goto fQ
	}
	c5 = fF
	c6 = fG
fR:
	pY = m.G1
	fI = 0
	if base.B2i32(pY == fI)|base.B2i32(fH == fI) != 0 {
		goto fS
	}
	fK = ap
fT:
	p1 = m.G1
	if p1 == 0 {
		goto fU
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	qb = m.G1
	if qb == 1 {
		g = e
		h = d
		i = v
		j = bu
		k = Z
		l = u
		n = aa
		o = bt
		p = G
		q = 29
		goto a
	}
	c8 = fL
	goto eW
fM:
	pH = m.G2
	pI = m.G2
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)))
	*(*int32)(unsafe.Add(a, uint32(pH))) = pJ - 12
	pK = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(pK)))
	pL = *(*int32)(unsafe.Add(a, uint32(c4)))
	pM = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	pN = *(*int32)(unsafe.Add(a, uint32(c4)+8))
	ap = pL
	fF = pN
	fG = pM
	goto fN
fV:
	p2 = m.G2
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)))
	*(*int32)(unsafe.Add(a, uint32(p3))) = fJ
	p4 = m.G2
	p5 = m.G2
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)))
	*(*int32)(unsafe.Add(a, uint32(p4))) = p6 + 4
	p7 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(p7)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = ap
	*(*int32)(unsafe.Add(a, uint32(c7)+4)) = c6
	*(*int32)(unsafe.Add(a, uint32(c7)+8)) = c5
	p8 = m.G2
	p9 = m.G2
	qa = *(*int32)(unsafe.Add(a, uint32(p9)))
	*(*int32)(unsafe.Add(a, uint32(p8))) = qa + 12
	fL = 0
	goto s
fO:
	pP = m.G2
	pQ = m.G2
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)))
	*(*int32)(unsafe.Add(a, uint32(pP))) = pR - 4
	pS = m.G2
	pT = *(*int32)(unsafe.Add(a, uint32(pS)))
	pU = *(*int32)(unsafe.Add(a, uint32(pT)))
	fH = pU
	goto fP
fQ:
	m.StepsLeft = b - 1
	pW = Fn12725(m, ap)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	pX = Fn4659(m)
	a = m.M
	b = m.StepsLeft
	c5 = pW
	c6 = pX
	goto fR
fS:
	fJ = 0
	m.StepsLeft = b - 1
	pZ = Fn9993(m, ap, c5, c6, fJ)
	a = m.M
	b = m.StepsLeft
	p0 = m.G1
	if p0 == 1 {
		goto fV
	}
	fK = pZ
	goto fT
fU:
	fL = fK
	goto s
eX:
	m.StepsLeft = b - 1
	qd = Fn10002(m, c8)
	a = m.M
	b = m.StepsLeft
	qe = *(*int32)(unsafe.Add(a, uint32(v+16)))
	bv = qe
	B = qd
	goto eY
eZ:
	c9 = 0
	qg = m.G1
	if qg == 2 {
		goto fW
	}
	da = bv
	bx = aC
	db = c9
	fM = c9
fX:
	qp = m.G1
	if qp == 2 {
		goto fY
	}
	dc = c9
fZ:
	qw = m.G1
	if qw == 0 {
		goto f0
	}
	by = fM
f1:
	qy = m.G1
	if qy == 0 {
		goto f2
	}
	bz = da
f3:
	qA = m.G1
	fN = 0
	if base.B2i32(qA == fN)|base.B2i32(dc == fN) != 0 {
		goto f4
	}
f5:
	qC = m.G1
	if qC == 0 {
		goto f6
	}
	aq = bz
f7:
	qD = m.G1
	if qD == 0 {
		goto f8
	}
	dd = db
	de = by
f9:
	qG = m.G1
	if base.B2i32(qG == 0)|base.B2i32(dc == 1) != 0 {
		goto ga
	}
	fQ = aq
gb:
	qJ = m.G1
	if qJ == 0 {
		goto gc
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	qT = m.G1
	if qT == 1 {
		g = e
		h = d
		i = v
		j = bv
		k = Z
		l = u
		n = aa
		o = B
		p = G
		q = 30
		goto a
	}
	bB = fV
	goto e0
fW:
	qh = m.G2
	qi = m.G2
	qj = *(*int32)(unsafe.Add(a, uint32(qi)))
	*(*int32)(unsafe.Add(a, uint32(qh))) = qj - 16
	qk = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(qk)))
	ql = *(*int32)(unsafe.Add(a, uint32(bw)))
	qm = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	qn = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	qo = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	da = ql
	bx = qm
	db = qo
	fM = qn
	goto fX
u:
	qK = m.G2
	qL = *(*int32)(unsafe.Add(a, uint32(qK)))
	*(*int32)(unsafe.Add(a, uint32(qL))) = fU
	qM = m.G2
	qN = m.G2
	qO = *(*int32)(unsafe.Add(a, uint32(qN)))
	*(*int32)(unsafe.Add(a, uint32(qM))) = qO + 4
	qP = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(qP)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = fR
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = fT
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = fS
	qQ = m.G2
	qR = m.G2
	qS = *(*int32)(unsafe.Add(a, uint32(qR)))
	*(*int32)(unsafe.Add(a, uint32(qQ))) = qS + 16
	fV = 0
	goto t
fY:
	qq = m.G2
	qr = m.G2
	qs = *(*int32)(unsafe.Add(a, uint32(qr)))
	*(*int32)(unsafe.Add(a, uint32(qq))) = qs - 4
	qt = m.G2
	qu = *(*int32)(unsafe.Add(a, uint32(qt)))
	qv = *(*int32)(unsafe.Add(a, uint32(qu)))
	dc = qv
	goto fZ
f0:
	qx = *(*int32)(unsafe.Add(a, uint32(bx+12)))
	by = base.B2i32(qx == 1)
	goto f1
f2:
	if by != 0 {
		aq = da
		goto f7
	}
	qz = *(*int32)(unsafe.Add(a, _consts[82]))
	bz = qz
	goto f3
f4:
	fO = 0
	m.StepsLeft = b - 1
	Fn5082(m, bz, 25235538, fO)
	a = m.M
	b = m.StepsLeft
	qB = m.G1
	if qB == 1 {
		fR = bz
		fS = db
		fT = by
		fU = fO
		goto u
	}
	goto f5
f6:
	base.Wasm_trap_unreachable()
	for {
	}
f8:
	qE = *(*int32)(unsafe.Add(a, _consts[78]))
	m.StepsLeft = b - 1
	qF = Fn12725(m, aq)
	a = m.M
	b = m.StepsLeft
	dd = qF
	de = qE
	goto f9
ga:
	m.StepsLeft = b - 1
	qH = Fn9521(m, de, aq, dd, bx)
	a = m.M
	b = m.StepsLeft
	fP = 1
	qI = m.G1
	if qI == fP {
		fR = aq
		fS = dd
		fT = de
		fU = fP
		goto u
	}
	fQ = qH
	goto gb
gc:
	fV = fQ
	goto t
e1:
	m.StepsLeft = b - 1
	qV = Fn7648(m, bB)
	a = m.M
	b = m.StepsLeft
	qW = m.G1
	if qW == 1 {
		g = e
		h = d
		i = v
		j = bB
		k = Z
		l = u
		n = aa
		o = B
		p = G
		q = 31
		goto a
	}
	H = qV
	goto e2
e3:
	tr = *(*int64)(unsafe.Add(a, uint32(v+4)))
	*(*int64)(unsafe.Add(a, uint32(c+88))) = tr
	qY = *(*int32)(unsafe.Add(a, uint32(c)+88))
	ts = *(*int64)(unsafe.Add(a, uint32(v+4)))
	*(*int64)(unsafe.Add(a, uint32(c+80))) = ts
	qZ = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bC = 1
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = qY<<(uint(bC)%32) | bC
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = qZ<<(uint(bC)%32) | bC
	q0 = *(*int32)(unsafe.Add(a, _consts[88]))
	bD = c - -64
	bE = q0
	goto e4
e5:
	q2 = m.G1
	if q2 == 2 {
		goto gd
	}
	bF = 3
	dg = bD
	dh = bE
ge:
	ra = m.G1
	rb = m.G1
	if rb == 2 {
		goto gf
	}
	fW = 0
gg:
	if base.B2i32(ra == 0)|base.B2i32(fW == 0) != 0 {
		goto gh
	}
	fY = bF
gi:
	rk = m.G1
	if rk == 0 {
		goto gj
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ru = m.G1
	if ru == 1 {
		g = e
		h = d
		i = v
		j = bD
		k = bE
		l = u
		n = H
		o = B
		p = G
		q = 32
		goto a
	}
	S = fZ
	goto e6
gd:
	q3 = m.G2
	q4 = m.G2
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)))
	*(*int32)(unsafe.Add(a, uint32(q3))) = q5 - 12
	q6 = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(q6)))
	q7 = *(*int32)(unsafe.Add(a, uint32(df)))
	q8 = *(*int32)(unsafe.Add(a, uint32(df)+4))
	q9 = *(*int32)(unsafe.Add(a, uint32(df)+8))
	bF = q7
	dg = q8
	dh = q9
	goto ge
gk:
	rl = m.G2
	rm = *(*int32)(unsafe.Add(a, uint32(rl)))
	*(*int32)(unsafe.Add(a, uint32(rm))) = fX
	rn = m.G2
	ro = m.G2
	rp = *(*int32)(unsafe.Add(a, uint32(ro)))
	*(*int32)(unsafe.Add(a, uint32(rn))) = rp + 4
	rq = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(rq)))
	*(*int32)(unsafe.Add(a, uint32(di))) = bF
	*(*int32)(unsafe.Add(a, uint32(di)+4)) = dg
	*(*int32)(unsafe.Add(a, uint32(di)+8)) = dh
	rr = m.G2
	rs = m.G2
	rt = *(*int32)(unsafe.Add(a, uint32(rs)))
	*(*int32)(unsafe.Add(a, uint32(rr))) = rt + 12
	fZ = 0
	goto v
gf:
	rc = m.G2
	rd = m.G2
	re = *(*int32)(unsafe.Add(a, uint32(rd)))
	*(*int32)(unsafe.Add(a, uint32(rc))) = re - 4
	rf = m.G2
	rg = *(*int32)(unsafe.Add(a, uint32(rf)))
	rh = *(*int32)(unsafe.Add(a, uint32(rg)))
	fW = rh
	goto gg
gh:
	fX = 0
	m.StepsLeft = b - 1
	ri = Fn7658(m, bF, dg, dh, fX)
	a = m.M
	b = m.StepsLeft
	rj = m.G1
	if rj == 1 {
		goto gk
	}
	fY = ri
	goto gi
gj:
	fZ = fY
	goto v
e7:
	ar = bD
	goto e8
e9:
	f0 = rv
	goto fa
fb:
	rx = m.G1
	if base.B2i32(rx == 0)|base.B2i32(f == 33) != 0 {
		goto gl
	}
	f1 = ar
gm:
	f2 = f1
	goto fc
gl:
	m.StepsLeft = b - 1
	ry = Fn7648(m, S)
	a = m.M
	b = m.StepsLeft
	rz = m.G1
	if rz == 1 {
		g = e
		h = d
		i = v
		j = ar
		k = S
		l = u
		n = H
		o = B
		p = G
		q = 33
		goto a
	}
	f1 = ry
	goto gm
fd:
	f3 = 12
	rB = *(*int32)(unsafe.Add(a, uint32(v+f3)))
	rC = int32(*(*uint8)(unsafe.Add(a, uint32(rB*f3)+uint32(_consts[91]))))
	bG = rC
	goto fe
ff:
	switch bG {
	case 0:
		goto gn
	case 1:
		goto gp
	default:
		gv = e
		gw = d
		gx = v
		dC = bG
		gy = S
		gz = u
		gA = H
		gB = B
		gC = G
		goto a0
	}
w:
	bH = f7
	bI = f6
	goto fg
gp:
	f5 = *(*int32)(unsafe.Add(a, _consts[98]))
	if f5 != 0 {
		bJ = f5
		T = G
		goto q
	}
	f6 = 28519960
	f7 = 25262621
	goto w
gn:
	f4 = *(*int32)(unsafe.Add(a, _consts[99]))
	if f4 != 0 {
		bJ = f4
		T = G
		goto q
	}
	f6 = 28519956
	f7 = 25182872
	goto w
fh:
	m.StepsLeft = b - 1
	rF = Fn9994(m, bH, 7)
	a = m.M
	b = m.StepsLeft
	rG = m.G1
	if rG == 1 {
		g = e
		h = d
		i = v
		j = bH
		k = S
		l = u
		n = H
		o = B
		p = bI
		q = 34
		goto a
	}
	dj = rF
	goto fi
fj:
	*(*int32)(unsafe.Add(a, uint32(bI))) = dj
	goto fk
fl:
	m.StepsLeft = b - 1
	rJ = Fn10002(m, bJ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = rJ
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = B
	rK = *(*int32)(unsafe.Add(a, _consts[100]))
	bK = c - -64
	bL = rK
	goto fm
fn:
	rM = m.G1
	if rM == 2 {
		goto gq
	}
	bM = 4
	dl = bK
	dm = bL
gr:
	rU = m.G1
	rV = m.G1
	if rV == 2 {
		goto gs
	}
	f8 = 0
gt:
	if base.B2i32(rU == 0)|base.B2i32(f8 == 0) != 0 {
		goto gu
	}
	ga = bM
gv:
	r4 = m.G1
	if r4 == 0 {
		goto gw
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	se = m.G1
	if se == 1 {
		g = e
		h = d
		i = v
		j = bK
		k = bL
		l = u
		n = H
		o = B
		p = T
		q = 35
		goto a
	}
	U = gb
	goto fo
gq:
	rN = m.G2
	rO = m.G2
	rP = *(*int32)(unsafe.Add(a, uint32(rO)))
	*(*int32)(unsafe.Add(a, uint32(rN))) = rP - 12
	rQ = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(rQ)))
	rR = *(*int32)(unsafe.Add(a, uint32(dk)))
	rS = *(*int32)(unsafe.Add(a, uint32(dk)+4))
	rT = *(*int32)(unsafe.Add(a, uint32(dk)+8))
	bM = rR
	dl = rS
	dm = rT
	goto gr
gx:
	r5 = m.G2
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)))
	*(*int32)(unsafe.Add(a, uint32(r6))) = f9
	r7 = m.G2
	r8 = m.G2
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)))
	*(*int32)(unsafe.Add(a, uint32(r7))) = r9 + 4
	sa = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(sa)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = bM
	*(*int32)(unsafe.Add(a, uint32(dn)+4)) = dl
	*(*int32)(unsafe.Add(a, uint32(dn)+8)) = dm
	sb = m.G2
	sc = m.G2
	sd = *(*int32)(unsafe.Add(a, uint32(sc)))
	*(*int32)(unsafe.Add(a, uint32(sb))) = sd + 12
	gb = 0
	goto x
gs:
	rW = m.G2
	rX = m.G2
	rY = *(*int32)(unsafe.Add(a, uint32(rX)))
	*(*int32)(unsafe.Add(a, uint32(rW))) = rY - 4
	rZ = m.G2
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)))
	r1 = *(*int32)(unsafe.Add(a, uint32(r0)))
	f8 = r1
	goto gt
gu:
	f9 = 0
	m.StepsLeft = b - 1
	r2 = Fn7658(m, bM, dl, dm, f9)
	a = m.M
	b = m.StepsLeft
	r3 = m.G1
	if r3 == 1 {
		goto gx
	}
	ga = r2
	goto gv
gw:
	gb = ga
	goto x
fp:
	as = bK
	goto fq
fr:
	gc = sf
	goto fs
ft:
	sh = m.G1
	if base.B2i32(sh == 0)|base.B2i32(f == 36) != 0 {
		goto gy
	}
	gd = as
gz:
	do = gd
	goto fu
gy:
	m.StepsLeft = b - 1
	si = Fn7648(m, U)
	a = m.M
	b = m.StepsLeft
	sj = m.G1
	if sj == 1 {
		g = e
		h = d
		i = v
		j = as
		k = U
		l = u
		n = H
		o = B
		p = T
		q = 36
		goto a
	}
	gd = si
	goto gz
fv:
	m.StepsLeft = b - 1
	sl = Fn4030(m, u, U)
	a = m.M
	b = m.StepsLeft
	sm = m.G1
	if sm == 1 {
		g = e
		h = d
		i = v
		j = do
		k = U
		l = u
		n = H
		o = B
		p = T
		q = 37
		goto a
	}
	dp = sl
	goto fw
fx:
	dq = *(*int32)(unsafe.Add(a, uint32(v)))
	if dq != 0 {
		v = dq
		c0 = dp
		Z = U
		aa = H
		bt = B
		G = T
		goto eS
	}
	ge = dq
	goto fy
aD:
	ay = gf
	goto aE
aF:
	gg = so
	goto aG
aH:
	sq = m.G1
	if base.B2i32(sq == 0)|base.B2i32(f == 38) != 0 {
		goto gA
	}
	gh = ay
gB:
	gi = gh
	goto aI
gA:
	m.StepsLeft = b - 1
	sr = Fn7648(m, u)
	a = m.M
	b = m.StepsLeft
	ss = m.G1
	if ss == 1 {
		g = e
		h = d
		i = ay
		j = at
		k = au
		l = u
		n = av
		o = aw
		p = ax
		q = 38
		goto a
	}
	gh = sr
	goto gB
aJ:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = u
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(d+484))))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = J
	if gj != 0 {
		goto gC
	}
	gk = 0
gD:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = gk
	az = c + 32
	dr = gj
	goto aK
gC:
	gk = 6
	goto gD
aL:
	sv = m.G1
	if sv == 2 {
		goto gE
	}
	bN = 7
	dt = az
	du = e
gF:
	sD = m.G1
	sE = m.G1
	if sE == 2 {
		goto gG
	}
	gl = 0
gH:
	if base.B2i32(sD == 0)|base.B2i32(gl == 0) != 0 {
		goto gI
	}
	gn = bN
gJ:
	sN = m.G1
	if sN == 0 {
		goto gK
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	sX = m.G1
	if sX == 1 {
		g = e
		h = az
		i = dr
		j = at
		k = au
		l = u
		n = av
		o = aw
		p = ax
		q = 39
		goto a
	}
	aA = gp
	goto aM
gE:
	sw = m.G2
	sx = m.G2
	sy = *(*int32)(unsafe.Add(a, uint32(sx)))
	*(*int32)(unsafe.Add(a, uint32(sw))) = sy - 12
	sz = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(sz)))
	sA = *(*int32)(unsafe.Add(a, uint32(ds)))
	sB = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	sC = *(*int32)(unsafe.Add(a, uint32(ds)+8))
	bN = sA
	dt = sB
	du = sC
	goto gF
gL:
	sO = m.G2
	sP = *(*int32)(unsafe.Add(a, uint32(sO)))
	*(*int32)(unsafe.Add(a, uint32(sP))) = gm
	sQ = m.G2
	sR = m.G2
	sS = *(*int32)(unsafe.Add(a, uint32(sR)))
	*(*int32)(unsafe.Add(a, uint32(sQ))) = sS + 4
	sT = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(sT)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = bN
	*(*int32)(unsafe.Add(a, uint32(dv)+4)) = dt
	*(*int32)(unsafe.Add(a, uint32(dv)+8)) = du
	sU = m.G2
	sV = m.G2
	sW = *(*int32)(unsafe.Add(a, uint32(sV)))
	*(*int32)(unsafe.Add(a, uint32(sU))) = sW + 12
	gp = 0
	goto y
gG:
	sF = m.G2
	sG = m.G2
	sH = *(*int32)(unsafe.Add(a, uint32(sG)))
	*(*int32)(unsafe.Add(a, uint32(sF))) = sH - 4
	sI = m.G2
	sJ = *(*int32)(unsafe.Add(a, uint32(sI)))
	sK = *(*int32)(unsafe.Add(a, uint32(sJ)))
	gl = sK
	goto gH
gI:
	gm = 0
	m.StepsLeft = b - 1
	sL = Fn7658(m, bN, dt, du, gm)
	a = m.M
	b = m.StepsLeft
	sM = m.G1
	if sM == 1 {
		goto gL
	}
	gn = sL
	goto gJ
gK:
	gp = gn
	goto y
aN:
	aB = e
	goto aO
aP:
	gq = sY
	goto aQ
aR:
	s0 = m.G1
	if base.B2i32(s0 == 0)|base.B2i32(f == 40) != 0 {
		goto gM
	}
	gr = aB
gN:
	gs = gr
	goto aS
gM:
	m.StepsLeft = b - 1
	s1 = Fn7648(m, aA)
	a = m.M
	b = m.StepsLeft
	s2 = m.G1
	if s2 == 1 {
		g = aB
		h = az
		i = aA
		j = at
		k = au
		l = u
		n = av
		o = aw
		p = ax
		q = 40
		goto a
	}
	gr = s1
	goto gN
aT:
	m.G0 = c + 96
	m.StepsLeft = b
	return aA
aV:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bO
	s5 = *(*int32)(unsafe.Add(a, _consts[101]))
	bP = s5
	bQ = c + 16
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn5082(m, bP, 25173126, bQ)
	a = m.M
	b = m.StepsLeft
	s7 = m.G1
	if s7 == 1 {
		g = bP
		h = bQ
		i = dw
		j = bO
		k = dx
		l = dy
		n = dz
		o = dA
		p = dB
		q = 41
		goto a
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	*(*int32)(unsafe.Add(a, uint32(c))) = dC
	ta = *(*int32)(unsafe.Add(a, _consts[101]))
	dD = ta
	goto a2
a3:
	m.StepsLeft = b - 1
	Fn5082(m, dD, 25173126, c)
	a = m.M
	b = m.StepsLeft
	tc = m.G1
	if tc == 1 {
		g = dD
		h = gw
		i = gx
		j = dC
		k = gy
		l = gz
		n = gA
		o = gB
		p = gC
		q = 42
		goto a
	}
	goto a4
a5:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12357(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, e7, e8, e9, fa, fb, G, fc, fd, fe, ff, fg, fh, fi, fj, fk int32
	var fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, K, c, d, cq, cr, cs int32
	var ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, B, fv, fw, fx int32
	var fy, fz, fA, fB, f, fC, cF, cG, cH, ao, cI, cJ, cK, cL, cM, bU int32
	var bV, bW, O, bX, P, bY, bZ, b0, b1, b2, fD, cN, fE, cO, aZ, aA int32
	var a0, fF, fG, cP, Q, R, S, T, U, V, W, X, cQ, A, cR, cS int32
	var fH, cT, fI, a1, C, D, fJ, cU, cV, fK, fL, a2, fM, a3, fN, b3 int32
	var fO, fP, a4, fQ, aF, fR, cW, fS, cX, fT, fU, a5, fV, fW, a6, fX int32
	var cY, fY, fZ, a7, f0, cZ, b4, f1, c0, f2, f3, a8, f4, f5, a9, f6 int32
	var c1, f7, f8, ba, f9, c2, b5, ga, c3, gb, gc, bb, gd, ge, bc, gf int32
	var c4, gg, gh, bd, gi, c5, b6, gj, c6, gk, gl, be, gm, gn, bf, gp int32
	var c7, gq, gr, bg, gs, c8, b7, gt, c9, gu, gv, bh, gw, gx, bi, gy int32
	var da, gz, gA, bj, gB, db, b8, gC, dc, gD, gE, bk, gF, gG, bl, gH int32
	var dd, gI, gJ, bm, gK, de, aE, gL, bn, df, dg, dh, di, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, gM, dj, bo, dk, dl, bp, bq, gN int32
	var br, gO, dm, gP, gQ, bs, gR, bt, gS, dn, gT, gU, bu, gV, bv, gW int32
	var do, dp, dq, dr, ds, dt, du, dv, dw, am, dx, dy, ac, dz, dA, dB int32
	var dC, dD, dE, gX, aC, gY, b9, dF, dG, dH, ap, dI, dJ, ad, ae, af int32
	var ab, ag, ah, ai, aj, ak, dK, F, dL, gZ, dM, g0, ca, H, g1, g2 int32
	var g3, bw, g4, aR, g5, dN, g6, dO, g7, g8, bx, g9, dP, dQ, ha, by int32
	var hb, aS, hc, dR, hd, dS, he, hf, bz, hg, dT, dU, hh, hi, aT, hj int32
	var dV, hk, dW, hl, hm, bA, hn, dX, cb, ho, aU, hp, dY, hq, dZ, hr int32
	var hs, bB, ht, d0, d1, cc, hu, d2, hv, hw, bC, hx, d3, d4, cd, hy int32
	var d5, hz, hA, bD, hB, d6, d7, ce, hC, d8, hD, hE, bE, hF, d9, aV int32
	var hG, bF, ea, bG, bH, hH, eb, bI, ec, cf, cg, ch, hI, hJ, hK, bJ int32
	var hL, ed, ee, ef, eg, eh, ei, al, aq, ej, ek, el, em, en, eo, ep int32
	var eq, er, es, hM, aD, hN, et, eu, ev, ew, ex, aB, ey, ez, ar, as int32
	var at, au, av, aw, ax, ay, an, az, eA, E, eB, hO, eC, hP, ci, N int32
	var hQ, hR, hS, bK, hT, aW, hU, eD, hV, eE, hW, hX, bL, hY, eF, cj int32
	var hZ, aX, h0, eG, h1, eH, h2, h3, bM, h4, eI, ck, h5, aY, h6, eJ int32
	var h7, eK, h8, h9, bN, ia, eL, eM, cl, ib, eN, ic, id, bO, ie, eO int32
	var eP, cm, ig, eQ, ih, ii, bP, ij, eR, eS, cn, ik, eT, il, im, bQ int32
	var in, eU, eV, co, io, eW, ip, iq, bR, ir, eX, bS, is, bT, eY, eZ int32
	var e0, it, e1, cp, iu, e2, e, iv, g, h, i, j, k, l, n, o int32
	var p, q, r, s, t, u, v, w, x, iw, ix, iy, iz, iA, iB, I int32
	var iC, iD, iE int32
	var e3, iF, iG, Y, Z, e4, e5, e6, L, J, y, z int64
	aa = 0
	e3 = 0
	e7 = m.G1
	if e7 == 2 {
		goto f
	}
	K = l0
	c = l1
	d = l2
	cq = l3
	cr = aa
	cs = aa
	ct = aa
	cu = aa
	cv = aa
	cw = aa
	cx = aa
	cy = aa
	cz = aa
	cA = aa
	cB = aa
	cC = aa
	cD = aa
	cE = aa
	Y = e3
	Z = e3
	B = aa
g:
	fv = m.G1
	if fv == 2 {
		goto h
	}
	f = aa
i:
	fC = m.G1
	if fC == 0 {
		goto j
	}
	cH = cq
	ao = cw
	cI = cx
	cJ = cz
k:
	cK = cH
	cL = cr
	cM = cs
	bU = ct
	bV = cu
	bW = cv
	O = cI
	bX = cy
	P = cJ
	bY = cA
	bZ = cB
	b0 = cC
	b1 = cD
	b2 = cE
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fD = m.G1
	if fD == 0 {
		goto m
	}
	aZ = cK
	aA = cL
	a0 = cM
n:
	fF = m.G1
	if fF == 0 {
		goto o
	}
	cP = aA
	Q = bU
	R = bV
	S = bX
	T = bY
	U = bZ
	V = b0
	W = b1
	X = b2
p:
	cQ = aZ
	A = cP
	cR = a0
	cS = bW
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fH = m.G1
	if fH == 0 {
		goto r
	}
	a1 = cQ
	C = cR
	D = cS
s:
	fJ = m.G1
	cU = 0
	if base.B2i32(fJ == cU)|base.B2i32(f == cU) != 0 {
		goto t
	}
	a2 = a1
u:
	fM = m.G1
	if fM == 0 {
		goto v
	}
	a3 = a2
w:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(f == 1) != 0 {
		goto x
	}
	a4 = a3
y:
	fQ = m.G1
	if fQ == 0 {
		goto z
	}
	aF = a4
A:
	fR = m.G1
	if aF != 0 {
		goto B
	}
	cW = 1
C:
	if cW == 0 {
		aE = aF
		goto c
	}
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(f == 2) != 0 {
		goto D
	}
	a5 = aF
E:
	fV = m.G1
	if fV == 0 {
		goto F
	}
	a6 = a5
G:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(f == 3) != 0 {
		goto H
	}
	a7 = a6
I:
	f0 = m.G1
	if f0 == 0 {
		goto J
	}
	b4 = a7
K:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(f == 4) != 0 {
		goto L
	}
	a8 = b4
M:
	f4 = m.G1
	if f4 == 0 {
		goto N
	}
	a9 = a8
O:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(f == 5) != 0 {
		goto P
	}
	ba = a9
Q:
	f9 = m.G1
	if f9 == 0 {
		goto R
	}
	b5 = ba
S:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(f == 6) != 0 {
		goto T
	}
	bb = b5
U:
	gd = m.G1
	if gd == 0 {
		goto V
	}
	bc = bb
W:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(f == 7) != 0 {
		goto X
	}
	bd = bc
Y:
	gi = m.G1
	if gi == 0 {
		goto Z
	}
	b6 = bd
aa:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(f == 8) != 0 {
		goto ab
	}
	be = b6
ac:
	gm = m.G1
	if gm == 0 {
		goto ad
	}
	bf = be
ae:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(f == 9) != 0 {
		goto af
	}
	bg = bf
ag:
	gs = m.G1
	if gs == 0 {
		goto ah
	}
	b7 = bg
ai:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(f == 10) != 0 {
		goto aj
	}
	bh = b7
ak:
	gw = m.G1
	if gw == 0 {
		goto al
	}
	bi = bh
am:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(f == 11) != 0 {
		goto an
	}
	bj = bi
ao:
	gB = m.G1
	if gB == 0 {
		goto ap
	}
	b8 = bj
aq:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(f == 12) != 0 {
		goto ar
	}
	bk = b8
as:
	gF = m.G1
	if gF == 0 {
		goto at
	}
	bl = bk
au:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(f == 13) != 0 {
		goto av
	}
	bm = bl
aw:
	gK = m.G1
	if bm != 0 {
		goto ax
	}
	de = 1
ay:
	if de == 0 {
		e = bm
		goto a
	}
	aE = bm
c:
	gL = m.G1
	if gL == 0 {
		goto az
	}
	dg = aE
	dh = A
aA:
	di = dg
	aG = dh
	aH = C
	aI = Q
	aJ = R
	aK = D
	aL = S
	aM = T
	aN = U
	aO = V
	aP = W
	aQ = X
aB:
	gM = m.G1
	if gM == 0 {
		goto aC
	}
	dl = di
	bp = O
	bq = P
aD:
	gN = m.G1
	if gN == 0 {
		goto aE
	}
	br = dl
aF:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(f == 14) != 0 {
		goto aG
	}
	bs = br
aH:
	gR = m.G1
	if gR == 0 {
		goto aI
	}
	bt = bs
aJ:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(f == 15) != 0 {
		goto aK
	}
	bu = bt
aL:
	gV = m.G1
	if gV == 0 {
		goto aM
	}
	do = K
	dp = bu
	dq = aJ
	dr = aL
aN:
	ds = do
	dt = dp
	du = aG
	dv = aH
	dw = aI
	am = dq
	dx = aK
	dy = bp
	ac = dr
	dz = bq
	dA = aM
	dB = aN
	dC = aO
	dD = aP
	dE = aQ
	e4 = Y
	e5 = Z
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gX = m.G1
	if gX == 0 {
		goto aP
	}
	ap = ds
	dI = dt
	dJ = du
	ad = dw
	ae = dx
	af = dy
	ab = dz
	ag = dA
	ah = dB
	ai = dC
	aj = dD
	ak = dE
	L = e4
	J = e5
aQ:
	dK = dI
	F = dJ
	dL = dv
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gZ = m.G1
	if gZ == 0 {
		goto aS
	}
	ca = dK
	H = dL
aT:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(f == 16) != 0 {
		goto aU
	}
	bw = ca
aV:
	g4 = m.G1
	if g4 == 0 {
		goto aW
	}
	aR = bw
aX:
	g5 = m.G1
	if aR != 0 {
		goto aY
	}
	dN = 1
aZ:
	if dN != 0 {
		goto a0
	}
	dQ = aR
a1:
	ha = m.G1
	if ha != 0 {
		goto a2
	}
	by = base.B2i32(L != 0)
a3:
	hb = m.G1
	if hb == 0 {
		goto a4
	}
	aS = by
a5:
	hc = m.G1
	if aS != 0 {
		goto a6
	}
	dR = 1
a7:
	if dR != 0 {
		goto a8
	}
	dU = aS
a9:
	hh = m.G1
	if hh == 0 {
		goto ba
	}
	aT = dU
bb:
	hj = m.G1
	if aT != 0 {
		goto bc
	}
	dV = 1
bd:
	if dV != 0 {
		goto be
	}
	cb = aT
bf:
	ho = m.G1
	if ho == 0 {
		goto bg
	}
	aU = cb
bh:
	hp = m.G1
	if aU != 0 {
		goto bi
	}
	dY = 1
bj:
	if dY != 0 {
		goto bk
	}
	cc = aU
bl:
	hu = m.G1
	if base.B2i32(hu == 0)|base.B2i32(f == 21) != 0 {
		goto bm
	}
	bC = cc
bn:
	hx = m.G1
	if hx == 0 {
		goto bo
	}
	d4 = bC
bp:
	cd = d4
bq:
	hy = m.G1
	if base.B2i32(hy == 0)|base.B2i32(f == 22) != 0 {
		goto br
	}
	bD = cd
bs:
	hB = m.G1
	if hB == 0 {
		goto bt
	}
	d7 = bD
bu:
	ce = d7
bv:
	hC = m.G1
	if base.B2i32(hC == 0)|base.B2i32(f == 23) != 0 {
		goto bw
	}
	bE = ce
bx:
	hF = m.G1
	if bE != 0 {
		goto by
	}
	d9 = 1
bz:
	if d9 == 0 {
		e = bE
		goto a
	}
	aV = bE
d:
	hG = m.G1
	if hG == 0 {
		goto bA
	}
	bG = aV
	bH = F
bB:
	hH = m.G1
	if hH == 0 {
		goto bC
	}
	cf = ap
	cg = am
	ch = ac
bD:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(f == 24) != 0 {
		goto bE
	}
	bJ = bG
bF:
	hL = m.G1
	if hL == 0 {
		goto bG
	}
	ed = ad
	ee = cg
bH:
	ef = cf
	eg = bJ
	eh = bH
	ei = H
	al = ed
	aq = ee
	ej = ae
	ek = af
	el = ch
	em = ab
	en = ag
	eo = ah
	ep = ai
	eq = aj
	er = ak
	es = B
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hM = m.G1
	if hM == 0 {
		goto bJ
	}
	aB = ef
	ey = eg
	ez = eh
	ar = ej
	as = ek
	at = el
	au = em
	av = en
	aw = eo
	ax = ep
	ay = eq
	an = er
	az = es
bK:
	eA = ey
	E = ez
	eB = ei
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hO = m.G1
	if hO == 0 {
		goto bM
	}
	ci = eA
	N = eB
bN:
	hQ = m.G1
	if base.B2i32(hQ == 0)|base.B2i32(f == 25) != 0 {
		goto bO
	}
	bK = ci
bP:
	hT = m.G1
	if hT == 0 {
		goto bQ
	}
	aW = bK
bR:
	hU = m.G1
	if aW != 0 {
		goto bS
	}
	eD = 1
bT:
	if eD != 0 {
		goto bU
	}
	cj = aW
bV:
	hZ = m.G1
	if hZ == 0 {
		goto bW
	}
	aX = cj
bX:
	h0 = m.G1
	if aX != 0 {
		goto bY
	}
	eG = 1
bZ:
	if eG != 0 {
		goto b0
	}
	ck = aX
b1:
	h5 = m.G1
	if h5 == 0 {
		goto b2
	}
	aY = ck
b3:
	h6 = m.G1
	if aY != 0 {
		goto b4
	}
	eJ = 1
b5:
	if eJ != 0 {
		goto b6
	}
	cl = aY
b7:
	ib = m.G1
	if base.B2i32(ib == 0)|base.B2i32(f == 29) != 0 {
		goto b8
	}
	bO = cl
b9:
	ie = m.G1
	if ie == 0 {
		goto ca
	}
	eP = bO
cb:
	cm = eP
cc:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(f == 30) != 0 {
		goto cd
	}
	bP = cm
ce:
	ij = m.G1
	if ij == 0 {
		goto cf
	}
	eS = bP
cg:
	cn = eS
ch:
	ik = m.G1
	if base.B2i32(ik == 0)|base.B2i32(f == 31) != 0 {
		goto ci
	}
	bQ = cn
cj:
	in = m.G1
	if in == 0 {
		goto ck
	}
	eV = bQ
cl:
	co = eV
cm:
	io = m.G1
	if base.B2i32(io == 0)|base.B2i32(f == 32) != 0 {
		goto cn
	}
	bR = co
co:
	ir = m.G1
	if bR != 0 {
		goto cp
	}
	eX = 1
cq:
	if eX == 0 {
		e = bR
		goto a
	}
	bS = bR
e:
	is = m.G1
	if is == 0 {
		goto cr
	}
	eZ = bS
	e0 = E
cs:
	it = m.G1
	if it == 0 {
		goto ct
	}
	e2 = eZ
cu:
	e = e2
a:
	iv = m.G1
	if iv == 0 {
		goto cv
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 92
	fb = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(fb)))
	fc = *(*int32)(unsafe.Add(a, uint32(G)))
	fd = *(*int32)(unsafe.Add(a, uint32(G)+8))
	fe = *(*int32)(unsafe.Add(a, uint32(G)+12))
	ff = *(*int32)(unsafe.Add(a, uint32(G)+16))
	fg = *(*int32)(unsafe.Add(a, uint32(G)+20))
	fh = *(*int32)(unsafe.Add(a, uint32(G)+24))
	fi = *(*int32)(unsafe.Add(a, uint32(G)+28))
	fj = *(*int32)(unsafe.Add(a, uint32(G)+32))
	fk = *(*int32)(unsafe.Add(a, uint32(G)+36))
	fl = *(*int32)(unsafe.Add(a, uint32(G)+40))
	fm = *(*int32)(unsafe.Add(a, uint32(G)+44))
	fn = *(*int32)(unsafe.Add(a, uint32(G)+48))
	fo = *(*int32)(unsafe.Add(a, uint32(G)+52))
	fp = *(*int32)(unsafe.Add(a, uint32(G)+56))
	fq = *(*int32)(unsafe.Add(a, uint32(G)+60))
	fr = *(*int32)(unsafe.Add(a, uint32(G)+64))
	fs = *(*int32)(unsafe.Add(a, uint32(G)+68))
	iF = *(*int64)(unsafe.Add(a, uint32(G)+72))
	iG = *(*int64)(unsafe.Add(a, uint32(G)+80))
	ft = *(*int32)(unsafe.Add(a, uint32(G)+88))
	fu = *(*int32)(unsafe.Add(a, uint32(G)+4))
	K = fc
	c = fu
	d = fd
	cq = fe
	cr = ff
	cs = fg
	ct = fh
	cu = fi
	cv = fj
	cw = fk
	cx = fl
	cy = fm
	cz = fn
	cA = fo
	cB = fp
	cC = fq
	cD = fr
	cE = fs
	Y = iF
	Z = iG
	B = ft
	goto g
b:
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = x
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA + 4
	iB = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(I))) = g
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(I)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(I)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(I)+36)) = ao
	*(*int32)(unsafe.Add(a, uint32(I)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(I)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(I)+48)) = q
	*(*int32)(unsafe.Add(a, uint32(I)+52)) = r
	*(*int32)(unsafe.Add(a, uint32(I)+56)) = s
	*(*int32)(unsafe.Add(a, uint32(I)+60)) = t
	*(*int32)(unsafe.Add(a, uint32(I)+64)) = u
	*(*int32)(unsafe.Add(a, uint32(I)+68)) = v
	*(*int64)(unsafe.Add(a, uint32(I)+72)) = y
	*(*int64)(unsafe.Add(a, uint32(I)+80)) = z
	*(*int32)(unsafe.Add(a, uint32(I)+88)) = w
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE + 92
	m.StepsLeft = b
	return 0
h:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 4
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	f = fB
	goto i
j:
	cF = m.G0
	cG = cF - 16
	m.G0 = cG
	cH = cF
	ao = cG
	cI = 0
	cJ = 27897528
	goto k
m:
	cN = O * 20
	fE = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[102])))
	cO = fE & 7
	aZ = cO
	aA = cN
	a0 = base.B2i32(cO == 0)
	goto n
o:
	if a0 != 0 {
		di = aZ
		aG = aA
		aH = a0
		aI = bU
		aJ = bV
		aK = bW
		aL = bX
		aM = bY
		aN = bZ
		aO = b0
		aP = b1
		aQ = b2
		goto aB
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[103])))
	cP = 0
	Q = aA + 27897536
	R = fG
	S = aZ << 2
	T = aA + 27897548
	U = aA + 27897544
	V = aA + 27897540
	W = aA + 27897532
	X = aA + 27897528
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = R
	cT = A + P
	fI = *(*int32)(unsafe.Add(a, uint32(cT)))
	a1 = ao + 12
	C = fI
	D = cT
	goto s
t:
	cV = 1
	m.StepsLeft = b - 1
	fK = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, C, a1, cV, d)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == cV {
		g = K
		h = a1
		i = A
		j = C
		k = Q
		l = R
		n = D
		o = O
		p = S
		q = P
		r = T
		s = U
		t = V
		u = W
		v = X
		y = Y
		z = Z
		w = B
		x = 0
		goto b
	}
	a2 = fK
	goto u
v:
	if a2 != 0 {
		e = a2
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = C
	a3 = ao + 12
	goto w
x:
	b3 = 1
	m.StepsLeft = b - 1
	fO = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, R, a3, b3, d)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == b3 {
		g = K
		h = a3
		i = A
		j = C
		k = Q
		l = R
		n = D
		o = O
		p = S
		q = P
		r = T
		s = U
		t = V
		u = W
		v = X
		y = Y
		z = Z
		w = B
		x = b3
		goto b
	}
	a4 = fO
	goto y
z:
	if a4 != 0 {
		e = a4
		goto a
	}
	aF = base.B2i32(A == 0)
	goto A
B:
	cW = fR
	goto C
D:
	cX = 1
	m.StepsLeft = b - 1
	fT = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, C, X, cX, d)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == cX {
		g = K
		h = aF
		i = A
		j = C
		k = Q
		l = R
		n = D
		o = O
		p = S
		q = P
		r = T
		s = U
		t = V
		u = W
		v = X
		y = Y
		z = Z
		w = B
		x = 2
		goto b
	}
	a5 = fT
	goto E
F:
	if a5 != 0 {
		e = a5
		goto a
	}
	fW = *(*int32)(unsafe.Add(a, uint32(X)))
	a6 = fW
	goto G
H:
	cY = 1
	m.StepsLeft = b - 1
	fY = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, a6, D, cY, d)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == cY {
		g = K
		h = a6
		i = A
		j = C
		k = Q
		l = R
		n = D
		o = O
		p = S
		q = P
		r = T
		s = U
		t = V
		u = W
		v = X
		y = Y
		z = Z
		w = B
		x = 3
		goto b
	}
	a7 = fY
	goto I
J:
	if a7 != 0 {
		e = a7
		goto a
	}
	cZ = base.B2i32(A == 4)
	if A == 4 {
		aE = cZ
		goto c
	}
	b4 = cZ
	goto K
L:
	c0 = 1
	m.StepsLeft = b - 1
	f2 = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, C, W, c0, d)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == c0 {
		g = K
		h = b4
		i = A
		j = C
		k = Q
		l = R
		n = D
		o = O
		p = S
		q = P
		r = T
		s = U
		t = V
		u = W
		v = X
		y = Y
		z = Z
		w = B
		x = 4
		goto b
	}
	a8 = f2
	goto M
N:
	if a8 != 0 {
		e = a8
		goto a
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(W)))
	a9 = f5
	goto O
P:
	c1 = 1
	m.StepsLeft = b - 1
	f7 = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, a9, D, c1, d)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == c1 {
		g = K
		h = a9
		i = A
		j = C
		k = Q
		l = R
		n = D
		o = O
		p = S
		q = P
		r = T
		s = U
		t = V
		u = W
		v = X
		y = Y
		z = Z
		w = B
		x = 5
		goto b
	}
	ba = f7
	goto Q
R:
	if ba != 0 {
		e = ba
		goto a
	}
	c2 = base.B2i32(A == 8)
	if A == 8 {
		aE = c2
		goto c
	}
	b5 = c2
	goto S
T:
	c3 = 1
	m.StepsLeft = b - 1
	gb = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, C, Q, c3, d)
	a = m.M
	b = m.StepsLeft
	gc = m.G1
	if gc == c3 {
		g = K
		h = b5
		i = A
		j = C
		k = Q
		l = R
		n = D
		o = O
		p = S
		q = P
		r = T
		s = U
		t = V
		u = W
		v = X
		y = Y
		z = Z
		w = B
		x = 6
		goto b
	}
	bb = gb
	goto U
V:
	if bb != 0 {
		e = bb
		goto a
	}
	ge = *(*int32)(unsafe.Add(a, uint32(Q)))
	bc = ge
	goto W
X:
	c4 = 1
	m.StepsLeft = b - 1
	gg = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, bc, D, c4, d)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == c4 {
		g = K
		h = bc
		i = A
		j = C
		k = Q
		l = R
		n = D
		o = O
		p = S
		q = P
		r = T
		s = U
		t = V
		u = W
		v = X
		y = Y
		z = Z
		w = B
		x = 7
		goto b
	}
	bd = gg
	goto Y
Z:
	if bd != 0 {
		e = bd
		goto a
	}
	c5 = base.B2i32(A == 12)
	if A == 12 {
		aE = c5
		goto c
	}
	b6 = c5
	goto aa
ab:
	c6 = 1
	m.StepsLeft = b - 1
	gk = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, C, V, c6, d)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == c6 {
		g = K
		h = b6
		i = A
		j = C
		k = Q
		l = R
		n = D
		o = O
		p = S
		q = P
		r = T
		s = U
		t = V
		u = W
		v = X
		y = Y
		z = Z
		w = B
		x = 8
		goto b
	}
	be = gk
	goto ac
ad:
	if be != 0 {
		e = be
		goto a
	}
	gn = *(*int32)(unsafe.Add(a, uint32(V)))
	bf = gn
	goto ae
af:
	c7 = 1
	m.StepsLeft = b - 1
	gq = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, bf, D, c7, d)
	a = m.M
	b = m.StepsLeft
	gr = m.G1
	if gr == c7 {
		g = K
		h = bf
		i = A
		j = C
		k = Q
		l = R
		n = D
		o = O
		p = S
		q = P
		r = T
		s = U
		t = V
		u = W
		v = X
		y = Y
		z = Z
		w = B
		x = 9
		goto b
	}
	bg = gq
	goto ag
ah:
	if bg != 0 {
		e = bg
		goto a
	}
	c8 = base.B2i32(A == 16)
	if A == 16 {
		aE = c8
		goto c
	}
	b7 = c8
	goto ai
aj:
	c9 = 1
	m.StepsLeft = b - 1
	gu = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, C, U, c9, d)
	a = m.M
	b = m.StepsLeft
	gv = m.G1
	if gv == c9 {
		g = K
		h = b7
		i = A
		j = C
		k = Q
		l = R
		n = D
		o = O
		p = S
		q = P
		r = T
		s = U
		t = V
		u = W
		v = X
		y = Y
		z = Z
		w = B
		x = 10
		goto b
	}
	bh = gu
	goto ak
al:
	if bh != 0 {
		e = bh
		goto a
	}
	gx = *(*int32)(unsafe.Add(a, uint32(U)))
	bi = gx
	goto am
an:
	da = 1
	m.StepsLeft = b - 1
	gz = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, bi, D, da, d)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == da {
		g = K
		h = bi
		i = A
		j = C
		k = Q
		l = R
		n = D
		o = O
		p = S
		q = P
		r = T
		s = U
		t = V
		u = W
		v = X
		y = Y
		z = Z
		w = B
		x = 11
		goto b
	}
	bj = gz
	goto ao
ap:
	if bj != 0 {
		e = bj
		goto a
	}
	db = base.B2i32(A == 20)
	if A == 20 {
		aE = db
		goto c
	}
	b8 = db
	goto aq
ar:
	dc = 1
	m.StepsLeft = b - 1
	gD = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, C, T, dc, d)
	a = m.M
	b = m.StepsLeft
	gE = m.G1
	if gE == dc {
		g = K
		h = b8
		i = A
		j = C
		k = Q
		l = R
		n = D
		o = O
		p = S
		q = P
		r = T
		s = U
		t = V
		u = W
		v = X
		y = Y
		z = Z
		w = B
		x = 12
		goto b
	}
	bk = gD
	goto as
at:
	if bk != 0 {
		e = bk
		goto a
	}
	gG = *(*int32)(unsafe.Add(a, uint32(T)))
	bl = gG
	goto au
av:
	dd = 1
	m.StepsLeft = b - 1
	gI = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, bl, D, dd, d)
	a = m.M
	b = m.StepsLeft
	gJ = m.G1
	if gJ == dd {
		g = K
		h = bl
		i = A
		j = C
		k = Q
		l = R
		n = D
		o = O
		p = S
		q = P
		r = T
		s = U
		t = V
		u = W
		v = X
		y = Y
		z = Z
		w = B
		x = 13
		goto b
	}
	bm = gI
	goto aw
ax:
	de = gK
	goto ay
az:
	bn = A + 4
	df = base.B2i32(S != bn)
	if S != bn {
		cQ = df
		A = bn
		cR = C
		cS = D
		goto q
	}
	dg = df
	dh = bn
	goto aA
aC:
	dj = P + 20
	bo = O + 1
	dk = base.B2i32(bo != 1470)
	if bo != 1470 {
		cK = dk
		cL = aG
		cM = aH
		bU = aI
		bV = aJ
		bW = aK
		O = bo
		bX = aL
		P = dj
		bY = aM
		bZ = aN
		b0 = aO
		b1 = aP
		b2 = aQ
		goto l
	}
	dl = dk
	bp = bo
	bq = dj
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = 105
	br = ao + 12
	goto aF
aG:
	dm = 1
	m.StepsLeft = b - 1
	gP = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, 73, br, dm, d)
	a = m.M
	b = m.StepsLeft
	gQ = m.G1
	if gQ == dm {
		g = K
		h = br
		i = aG
		j = aH
		k = aI
		l = aJ
		n = aK
		o = bp
		p = aL
		q = bq
		r = aM
		s = aN
		t = aO
		u = aP
		v = aQ
		y = Y
		z = Z
		w = B
		x = 14
		goto b
	}
	bs = gP
	goto aH
aI:
	if bs != 0 {
		e = bs
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = 73
	bt = ao + 12
	goto aJ
aK:
	dn = 1
	m.StepsLeft = b - 1
	gT = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, 105, bt, dn, d)
	a = m.M
	b = m.StepsLeft
	gU = m.G1
	if gU == dn {
		g = K
		h = bt
		i = aG
		j = aH
		k = aI
		l = aJ
		n = aK
		o = bp
		p = aL
		q = bq
		r = aM
		s = aN
		t = aO
		u = aP
		v = aQ
		y = Y
		z = Z
		w = B
		x = 15
		goto b
	}
	bu = gT
	goto aL
aM:
	if bu != 0 {
		e = bu
		goto a
	}
	bv = 0
	gW = base.B2i32(K&1073741824 == bv)
	if K&1073741824 == bv {
		e = bv
		goto a
	}
	do = gW
	dp = bv
	dq = 27926956
	dr = 0
	goto aN
aP:
	aC = ac * 24
	gY = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[104])))
	b9 = gY & 7
	dF = 1
	if uint32(dF) < uint32(b9) {
		goto cw
	}
	dG = dF
cx:
	dH = ac & 536870911
	e6 = int64(1) << (uint(base.I64_extend_i32_u(dH)) % 64)
	ap = aC + 27926968
	dI = b9
	dJ = 0
	ad = aC + 27926964
	ae = aC + 27926944
	af = base.B2i32(dH == 6)
	ab = dG << 2
	ag = aC + 27926976
	ah = aC + 27926980
	ai = aC + 27926972
	aj = aC + 27926960
	ak = aC + 27926956
	L = e6 & 540431957423390527
	J = e6 & 36028794880032896
	goto aQ
cw:
	dG = b9
	goto cx
aS:
	dM = F + am
	g0 = *(*int32)(unsafe.Add(a, uint32(dM)))
	ca = dM
	H = g0
	goto aT
aU:
	m.StepsLeft = b - 1
	g2 = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, H, ae, 2, d)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		g = ap
		h = ca
		i = F
		j = H
		k = ad
		l = am
		n = ae
		o = af
		p = ac
		q = ab
		r = ag
		s = ah
		t = ai
		u = aj
		v = ak
		y = L
		z = J
		w = B
		x = 16
		goto b
	}
	bw = g2
	goto aV
aW:
	if bw != 0 {
		e = bw
		goto a
	}
	aR = base.B2i32(F == 0)
	goto aX
aY:
	dN = g5
	goto aZ
a0:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(f == 17) != 0 {
		goto cy
	}
	bx = aR
cz:
	g9 = m.G1
	if bx != 0 {
		goto cA
	}
	dP = 1
cB:
	if dP == 0 {
		e = bx
		goto a
	}
	dQ = bx
	goto a1
cy:
	dO = 1
	m.StepsLeft = b - 1
	g7 = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, H, ak, dO, d)
	a = m.M
	b = m.StepsLeft
	g8 = m.G1
	if g8 == dO {
		g = ap
		h = aR
		i = F
		j = H
		k = ad
		l = am
		n = ae
		o = af
		p = ac
		q = ab
		r = ag
		s = ah
		t = ai
		u = aj
		v = ak
		y = L
		z = J
		w = B
		x = 17
		goto b
	}
	bx = g7
	goto cz
cA:
	dP = g9
	goto cB
a2:
	by = dQ
	goto a3
a4:
	if by != 0 {
		aV = by
		goto d
	}
	aS = base.B2i32(F == 4)
	goto a5
a6:
	dR = hc
	goto a7
a8:
	hd = m.G1
	if base.B2i32(hd == 0)|base.B2i32(f == 18) != 0 {
		goto cC
	}
	bz = aS
cD:
	hg = m.G1
	if bz != 0 {
		goto cE
	}
	dT = 1
cF:
	if dT == 0 {
		e = bz
		goto a
	}
	dU = bz
	goto a9
cC:
	dS = 1
	m.StepsLeft = b - 1
	he = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, H, aj, dS, d)
	a = m.M
	b = m.StepsLeft
	hf = m.G1
	if hf == dS {
		g = ap
		h = aS
		i = F
		j = H
		k = ad
		l = am
		n = ae
		o = af
		p = ac
		q = ab
		r = ag
		s = ah
		t = ai
		u = aj
		v = ak
		y = L
		z = J
		w = B
		x = 18
		goto b
	}
	bz = he
	goto cD
cE:
	dT = hg
	goto cF
ba:
	hi = base.B2i32(J != 0)
	if J != 0 {
		aV = hi
		goto d
	}
	aT = base.B2i32(F == 8)
	goto bb
bc:
	dV = hj
	goto bd
be:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(f == 19) != 0 {
		goto cG
	}
	bA = aT
cH:
	hn = m.G1
	if bA != 0 {
		goto cI
	}
	dX = 1
cJ:
	if dX == 0 {
		e = bA
		goto a
	}
	cb = bA
	goto bf
cG:
	dW = 1
	m.StepsLeft = b - 1
	hl = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, H, ad, dW, d)
	a = m.M
	b = m.StepsLeft
	hm = m.G1
	if hm == dW {
		g = ap
		h = aT
		i = F
		j = H
		k = ad
		l = am
		n = ae
		o = af
		p = ac
		q = ab
		r = ag
		s = ah
		t = ai
		u = aj
		v = ak
		y = L
		z = J
		w = B
		x = 19
		goto b
	}
	bA = hl
	goto cH
cI:
	dX = hn
	goto cJ
bg:
	if af != 0 {
		aV = cb
		goto d
	}
	aU = base.B2i32(F == 12)
	goto bh
bi:
	dY = hp
	goto bj
bk:
	hq = m.G1
	if base.B2i32(hq == 0)|base.B2i32(f == 20) != 0 {
		goto cK
	}
	bB = aU
cL:
	ht = m.G1
	if ht == 0 {
		goto cM
	}
	d1 = bB
cN:
	cc = d1
	goto bl
cK:
	dZ = 1
	m.StepsLeft = b - 1
	hr = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, H, ap, dZ, d)
	a = m.M
	b = m.StepsLeft
	hs = m.G1
	if hs == dZ {
		g = ap
		h = aU
		i = F
		j = H
		k = ad
		l = am
		n = ae
		o = af
		p = ac
		q = ab
		r = ag
		s = ah
		t = ai
		u = aj
		v = ak
		y = L
		z = J
		w = B
		x = 20
		goto b
	}
	bB = hr
	goto cL
cM:
	if bB != 0 {
		e = bB
		goto a
	}
	d0 = base.B2i32(F == 16)
	if F == 16 {
		cd = d0
		goto bq
	}
	d1 = d0
	goto cN
bm:
	d2 = 1
	m.StepsLeft = b - 1
	hv = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, H, ai, d2, d)
	a = m.M
	b = m.StepsLeft
	hw = m.G1
	if hw == d2 {
		g = ap
		h = cc
		i = F
		j = H
		k = ad
		l = am
		n = ae
		o = af
		p = ac
		q = ab
		r = ag
		s = ah
		t = ai
		u = aj
		v = ak
		y = L
		z = J
		w = B
		x = 21
		goto b
	}
	bC = hv
	goto bn
bo:
	if bC != 0 {
		e = bC
		goto a
	}
	d3 = base.B2i32(F == 20)
	if F == 20 {
		ce = d3
		goto bv
	}
	d4 = d3
	goto bp
br:
	d5 = 1
	m.StepsLeft = b - 1
	hz = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, H, ag, d5, d)
	a = m.M
	b = m.StepsLeft
	hA = m.G1
	if hA == d5 {
		g = ap
		h = cd
		i = F
		j = H
		k = ad
		l = am
		n = ae
		o = af
		p = ac
		q = ab
		r = ag
		s = ah
		t = ai
		u = aj
		v = ak
		y = L
		z = J
		w = B
		x = 22
		goto b
	}
	bD = hz
	goto bs
bt:
	if bD != 0 {
		e = bD
		goto a
	}
	d6 = base.B2i32(F == 24)
	if F == 24 {
		aV = d6
		goto d
	}
	d7 = d6
	goto bu
bw:
	d8 = 1
	m.StepsLeft = b - 1
	hD = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, H, ah, d8, d)
	a = m.M
	b = m.StepsLeft
	hE = m.G1
	if hE == d8 {
		g = ap
		h = ce
		i = F
		j = H
		k = ad
		l = am
		n = ae
		o = af
		p = ac
		q = ab
		r = ag
		s = ah
		t = ai
		u = aj
		v = ak
		y = L
		z = J
		w = B
		x = 23
		goto b
	}
	bE = hD
	goto bx
by:
	d9 = hF
	goto bz
bA:
	bF = F + 4
	ea = base.B2i32(ab != bF)
	if ab != bF {
		dK = ea
		F = bF
		dL = H
		goto aR
	}
	bG = ea
	bH = bF
	goto bB
bC:
	eb = am + 24
	bI = ac + 1
	ec = base.B2i32(bI != 58)
	if bI != 58 {
		ds = ec
		dt = bG
		du = bH
		dv = H
		dw = ad
		am = eb
		dx = ae
		dy = af
		ac = bI
		dz = ab
		dA = ag
		dB = ah
		dC = ai
		dD = aj
		dE = ak
		e4 = L
		e5 = J
		goto aO
	}
	cf = ec
	cg = eb
	ch = bI
	goto bD
bE:
	m.StepsLeft = b - 1
	hJ = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, 304, 27928336, 2, d)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == 1 {
		g = cf
		h = bG
		i = bH
		j = H
		k = ad
		l = cg
		n = ae
		o = af
		p = ch
		q = ab
		r = ag
		s = ah
		t = ai
		u = aj
		v = ak
		y = L
		z = J
		w = B
		x = 24
		goto b
	}
	bJ = hJ
	goto bF
bG:
	if bJ != 0 {
		e = bJ
		goto a
	}
	ed = 0
	ee = 27928384
	goto bH
bJ:
	aD = al * 28
	hN = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[105])))
	et = hN & 7
	eu = 1
	if uint32(eu) < uint32(et) {
		goto cO
	}
	ev = eu
cP:
	ew = 5
	ex = al & 13
	aB = aD + 27928400
	ey = ex
	ez = 0
	ar = aD + 27928368
	as = aD + 27928388
	at = ex - ew
	au = al&1073741823 - ew
	av = aD + 27928408
	aw = aD + 27928404
	ax = aD + 27928396
	ay = aD + 27928384
	an = ev << 2
	az = aD + 27928392
	goto bK
cO:
	ev = et
	goto cP
bM:
	eC = E + aq
	hP = *(*int32)(unsafe.Add(a, uint32(eC)))
	ci = eC
	N = hP
	goto bN
bO:
	m.StepsLeft = b - 1
	hR = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, N, ar, 3, d)
	a = m.M
	b = m.StepsLeft
	hS = m.G1
	if hS == 1 {
		g = aB
		h = ci
		i = E
		j = N
		k = al
		l = aq
		n = ar
		o = as
		p = at
		q = au
		r = av
		s = aw
		t = ax
		u = ay
		v = an
		y = L
		z = J
		w = az
		x = 25
		goto b
	}
	bK = hR
	goto bP
bQ:
	if bK != 0 {
		e = bK
		goto a
	}
	aW = base.B2i32(E == 0)
	goto bR
bS:
	eD = hU
	goto bT
bU:
	hV = m.G1
	if base.B2i32(hV == 0)|base.B2i32(f == 26) != 0 {
		goto cQ
	}
	bL = aW
cR:
	hY = m.G1
	if bL != 0 {
		goto cS
	}
	eF = 1
cT:
	if eF == 0 {
		e = bL
		goto a
	}
	cj = bL
	goto bV
cQ:
	eE = 1
	m.StepsLeft = b - 1
	hW = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, N, ay, eE, d)
	a = m.M
	b = m.StepsLeft
	hX = m.G1
	if hX == eE {
		g = aB
		h = aW
		i = E
		j = N
		k = al
		l = aq
		n = ar
		o = as
		p = at
		q = au
		r = av
		s = aw
		t = ax
		u = ay
		v = an
		y = L
		z = J
		w = az
		x = 26
		goto b
	}
	bL = hW
	goto cR
cS:
	eF = hY
	goto cT
bW:
	switch au {
	case 0, 3:
	default:
		bS = cj
		goto e
	}
	aX = base.B2i32(E == 4)
	goto bX
bY:
	eG = h0
	goto bZ
b0:
	h1 = m.G1
	if base.B2i32(h1 == 0)|base.B2i32(f == 27) != 0 {
		goto cU
	}
	bM = aX
cV:
	h4 = m.G1
	if bM != 0 {
		goto cW
	}
	eI = 1
cX:
	if eI == 0 {
		e = bM
		goto a
	}
	ck = bM
	goto b1
cU:
	eH = 1
	m.StepsLeft = b - 1
	h2 = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, N, as, eH, d)
	a = m.M
	b = m.StepsLeft
	h3 = m.G1
	if h3 == eH {
		g = aB
		h = aX
		i = E
		j = N
		k = al
		l = aq
		n = ar
		o = as
		p = at
		q = au
		r = av
		s = aw
		t = ax
		u = ay
		v = an
		y = L
		z = J
		w = az
		x = 27
		goto b
	}
	bM = h2
	goto cV
cW:
	eI = h4
	goto cX
b2:
	switch at {
	case 0, 3:
		bS = ck
		goto e
	default:
	}
	aY = base.B2i32(E == 8)
	goto b3
b4:
	eJ = h6
	goto b5
b6:
	h7 = m.G1
	if base.B2i32(h7 == 0)|base.B2i32(f == 28) != 0 {
		goto cY
	}
	bN = aY
cZ:
	ia = m.G1
	if ia == 0 {
		goto c0
	}
	eM = bN
c1:
	cl = eM
	goto b7
cY:
	eK = 1
	m.StepsLeft = b - 1
	h8 = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, N, az, eK, d)
	a = m.M
	b = m.StepsLeft
	h9 = m.G1
	if h9 == eK {
		g = aB
		h = aY
		i = E
		j = N
		k = al
		l = aq
		n = ar
		o = as
		p = at
		q = au
		r = av
		s = aw
		t = ax
		u = ay
		v = an
		y = L
		z = J
		w = az
		x = 28
		goto b
	}
	bN = h8
	goto cZ
c0:
	if bN != 0 {
		e = bN
		goto a
	}
	eL = base.B2i32(E == 12)
	if E == 12 {
		cm = eL
		goto cc
	}
	eM = eL
	goto c1
b8:
	eN = 1
	m.StepsLeft = b - 1
	ic = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, N, ax, eN, d)
	a = m.M
	b = m.StepsLeft
	id = m.G1
	if id == eN {
		g = aB
		h = cl
		i = E
		j = N
		k = al
		l = aq
		n = ar
		o = as
		p = at
		q = au
		r = av
		s = aw
		t = ax
		u = ay
		v = an
		y = L
		z = J
		w = az
		x = 29
		goto b
	}
	bO = ic
	goto b9
ca:
	if bO != 0 {
		e = bO
		goto a
	}
	eO = base.B2i32(E == 16)
	if E == 16 {
		cn = eO
		goto ch
	}
	eP = eO
	goto cb
cd:
	eQ = 1
	m.StepsLeft = b - 1
	ih = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, N, aB, eQ, d)
	a = m.M
	b = m.StepsLeft
	ii = m.G1
	if ii == eQ {
		g = aB
		h = cm
		i = E
		j = N
		k = al
		l = aq
		n = ar
		o = as
		p = at
		q = au
		r = av
		s = aw
		t = ax
		u = ay
		v = an
		y = L
		z = J
		w = az
		x = 30
		goto b
	}
	bP = ih
	goto ce
cf:
	if bP != 0 {
		e = bP
		goto a
	}
	eR = base.B2i32(E == 20)
	if E == 20 {
		co = eR
		goto cm
	}
	eS = eR
	goto cg
ci:
	eT = 1
	m.StepsLeft = b - 1
	il = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, N, aw, eT, d)
	a = m.M
	b = m.StepsLeft
	im = m.G1
	if im == eT {
		g = aB
		h = cn
		i = E
		j = N
		k = al
		l = aq
		n = ar
		o = as
		p = at
		q = au
		r = av
		s = aw
		t = ax
		u = ay
		v = an
		y = L
		z = J
		w = az
		x = 31
		goto b
	}
	bQ = il
	goto cj
ck:
	if bQ != 0 {
		e = bQ
		goto a
	}
	eU = base.B2i32(E == 24)
	if E == 24 {
		bS = eU
		goto e
	}
	eV = eU
	goto cl
cn:
	eW = 1
	m.StepsLeft = b - 1
	ip = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, N, av, eW, d)
	a = m.M
	b = m.StepsLeft
	iq = m.G1
	if iq == eW {
		g = aB
		h = co
		i = E
		j = N
		k = al
		l = aq
		n = ar
		o = as
		p = at
		q = au
		r = av
		s = aw
		t = ax
		u = ay
		v = an
		y = L
		z = J
		w = az
		x = 32
		goto b
	}
	bR = ip
	goto co
cp:
	eX = ir
	goto cq
cr:
	bT = E + 4
	eY = base.B2i32(an != bT)
	if an != bT {
		eA = eY
		E = bT
		eB = N
		goto bL
	}
	eZ = eY
	e0 = bT
	goto cs
ct:
	e1 = 0
	cp = al + 1
	iu = base.B2i32(cp != 14)
	if cp != 14 {
		ef = iu
		eg = e1
		eh = e0
		ei = N
		al = cp
		aq = aq + 28
		ej = ar
		ek = as
		el = at
		em = au
		en = av
		eo = aw
		ep = ax
		eq = ay
		er = an
		es = az
		goto bI
	}
	e2 = e1
	goto cu
cv:
	m.G0 = ao + 16
	m.StepsLeft = b
	return e
}
