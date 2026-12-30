package p69

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p59"
	"unsafe"
)

func Fn105(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aL, j4, j5, j6, j7, j8, an, j9, ka, kb, kc, kd, ke, kf, kg, kh int32
	var ki, kj, kk, dT, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, kl int32
	var km, kn, ko, kp, kq, kr, gT, ks, kt, bg, cn, gU, ku, gV, gW, gX int32
	var gY, gZ, az, aA, aB, aC, bB, aD, p, g0, aM, aE, aq, aF, aG, kv int32
	var co, kw, g1, aU, bh, kx, g2, ar, ky, kz, kA, kB, kC, n, kD, kE int32
	var kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, kP, kQ, kR, kS, aV, dU int32
	var cp, bC, bD, bE, bF, dV, aH, bG, cq, aW, g3, bH, bI, g4, kT, kU int32
	var kV, kW, kX, kY, kZ, bJ, k0, k1, k2, g5, g6, cr, bK, bL, k3, g7 int32
	var bM, k4, k5, k6, k7, k8, bN, k9, la, lb, lc, ld, cs, g8, g9, ha int32
	var hb, le, lf, lg, lh, li, lj, lk, ct, ll, lm, hc, hd, he, dW, ln int32
	var lo, bO, bP, bQ, cu, lp, hf, cv, lq, hg, lr, ls, bR, lt, hh, bi int32
	var hi, lu, hj, cw, lv, lw, hk, lx, bj, ly, dX, lz, hl, lA, lB, dY int32
	var lC, lD, hm, lE, dZ, d0, d1, d2, lF, lG, lH, lI, lJ, lK, bS, lL int32
	var lM, lN, hn, lO, aX, lP, lQ, cx, lR, lS, ho, lT, hp, lU, hq, lV int32
	var lW, d3, cy, d4, d5, lX, hr, hs, q, r, s, t, u, d6, ht, aY int32
	var v, f, hu, w, x, cz, d7, y, z, i, A, g, B, C, D, E int32
	var j, F, k, l, G, H, lY, lZ, d8, d, l5, cA, d9, hv, ea, hw int32
	var cB, l6, aN, hx, l7, hy, bT, hz, hA, bU, l8, hB, bV, hC, hD, bW int32
	var l9, eb, bX, hE, hF, bY, ma, hG, hH, as, at, aO, mb, cC, ec, mc int32
	var hI, hJ, hK, hL, ed, ee, cD, bk, bl, cE, hM, md, hN, hO, hP, aI int32
	var hQ, me, ef, hR, hS, aw, e, c, au, ao, mf, mg, mh, mi, mj, mk int32
	var ml, mm, mn, eg, mo, eh, mp, cF, mq, cG, mr, hT, hU, h, bm, cH int32
	var ms, hV, ei, mt, mu, mv, mw, mx, my, ej, mz, mA, mB, ek, el, em int32
	var mC, mD, mE, mF, mG, mH, mI, mJ, hW, hX, mK, mL, mM, mN, mO, mP int32
	var mQ, mR, en, mS, mT, mU, mV, mW, hY, mX, bZ, mY, hZ, mZ, m0, eo int32
	var m1, ep, m2, eq, m3, er, m4, b0, h0, h1, h2, es, et, m5, m6, m7 int32
	var m8, m9, na, eu, nb, nc, nd, ev, ew, ex, ne, nf, ng, nh, ni, nj int32
	var nk, nl, h3, h4, nm, nn, no, np, nq, nr, ns, nt, ey, nu, nv, nw int32
	var nx, ny, bn, bo, nz, b1, h5, nA, h6, h7, h8, nB, nC, h9, ia, ib int32
	var ic, bp, ez, id, eA, eB, nD, eC, eD, nE, nF, nG, ie, ig, ih, ii int32
	var ij, ik, nH, nI, il, im, in, io, ip, nJ, iq, cI, bq, b2, b3, br int32
	var nK, ir, av, aZ, ax, a0, nL, cJ, nM, eE, b4, nN, nO, nP, nQ, nR int32
	var nS, nT, eF, nU, nV, nW, eG, eH, eI, nX, nY, nZ, n0, n1, n2, n3 int32
	var n4, is, it, n5, n6, n7, n8, n9, oa, ob, oc, eJ, od, oe, of, og int32
	var oh, oi, oj, ok, ol, om, on, eK, oo, op, oq, eL, eM, eN, or, os int32
	var ot, ou, ov, ow, ox, oy, iu, iv, oz, oA, oB, oC, oD, oE, oF, oG int32
	var eO, oH, oI, oJ, oK, oL, oM, oN, oO, oP, oQ, oR, eP, oS, oT, oU int32
	var eQ, eR, eS, oV, oW, oX, oY, oZ, o0, o1, o2, iw, ix, o3, o4, o5 int32
	var o6, o7, o8, o9, pa, eT, pb, pc, pd, pe, pf, eU, pg, ph, eV, eW int32
	var pi, pj, pk, pl, pm, pn, eX, po, pp, pq, eY, eZ, e0, pr, ps, pt int32
	var pu, pv, pw, px, py, iy, iz, pz, pA, pB, pC, pD, pE, pF, pG, e1 int32
	var pH, pI, pJ, pK, pL, e2, cK, b5, bs, cL, cM, pM, cN, iA, iB, e3 int32
	var cO, e4, e5, e6, e7, pN, pO, pP, pQ, pR, pS, e8, pT, pU, pV, e9 int32
	var fa, fb, pW, pX, pY, pZ, p0, p1, p2, p3, iC, iD, p4, p5, p6, p7 int32
	var p8, p9, qa, qb, fc, qc, qd, qe, qf, qg, fd, cP, fe, ff, fg, fh int32
	var qh, qi, qj, qk, ql, qm, fi, qn, qo, qp, fj, fk, fl, qq, qr, qs int32
	var qt, qu, qv, qw, qx, iE, iF, qy, qz, qA, qB, qC, qD, qE, qF, fm int32
	var qG, qH, qI, qJ, qK, fn, fo, fp, fq, cQ, fr, qL, qM, qN, qO, qP int32
	var qQ, fs, qR, qS, qT, ft, fu, fv, qU, qV, qW, qX, qY, qZ, q0, q1 int32
	var iG, iH, q2, q3, q4, q5, q6, q7, q8, q9, fw, ra, rb, rc, rd, re int32
	var fx, fy, fz, cR, fA, fB, rf, rg, rh, ri, rj, rk, fC, rl, rm, rn int32
	var fD, fE, fF, ro, rp, rq, rr, rs, rt, ru, rv, iI, iJ, rw, rx, ry int32
	var rz, rA, rB, rC, rD, fG, rE, rF, rG, rH, rI, aP, aJ, aK, aQ, aR int32
	var aS, rJ, iK, iL, cS, cT, cU, cV, cW, bt, fH, cX, cY, cZ, c0, c1 int32
	var c2, c3, c4, c5, c6, bu, c7, c8, c9, da, db, dc, dd, de, df, dg int32
	var dh, di, rK, iM, iN, a1, a2, a3, a4, a5, b6, b7, bv, a6, fI, b8 int32
	var b9, a7, ca, cb, ay, a8, cc, a9, cd, ba, bw, bb, bc, ce, bx, cf int32
	var cg, by, bd, rL, dj, rM, rN, rO, iO, rP, ch, iP, rQ, fJ, rR, rS int32
	var rT, rU, rV, fK, rW, rX, rY, fL, iQ, fM, rZ, r0, r1, r2, r3, r4 int32
	var r5, dk, r6, r7, ci, dl, fN, r8, iR, iS, r9, sa, cj, sb, dm, sc int32
	var fO, fP, sd, iT, se, sf, be, sg, sh, si, sj, sk, fQ, sl, fR, fS int32
	var fT, sm, sn, so, sp, sq, sr, fU, ss, st, su, iU, sv, fV, sw, fW int32
	var sx, iV, sy, iW, iX, sz, sA, sB, sC, sD, sE, sF, sG, dn, sH, sI int32
	var sJ, sK, sL, sM, sN, sO, iY, sP, sQ, iZ, sR, sS, sT, sU, sV, sW int32
	var i0, sX, sY, sZ, s0, s1, i1, s2, i2, i3, s3, I, J, K, L, N int32
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, s4, s5, s6, s7, s8, s9, o int32
	var ta, tb, tc, do, dp, dq, dr, ds, fX, dt, du, dv, dw, dx, dy, fY int32
	var fZ, td, dz, i4, f0, f1, f2, f3, f4, f5, i5, f6, f7, f8, f9, te int32
	var i6, dA, dB, dC, dD, dE, ck, cl, i7, ga, bz, dF, dG, dH, tf, i8 int32
	var i9, ja, jb, jc, gb, dI, gc, gd, ge, gf, gg, jd, gh, gi, gj, gk int32
	var gl, tg, je, jf, jg, aT, dJ, dK, cm, dL, dM, dN, gm, gn, dO, dP int32
	var dQ, dR, th, bA, bf, jh, ti, gp, ji, jj, jk, jl, jm, jn, jo, jp int32
	var gq, jq, jr, js, jt, gr, gs, ju, gt, jv, jw, jx, jy, tj, dS, gu int32
	var gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, tk, tl, tm, tn, to int32
	var tp, jz, tq, tr, gG, gH, ts, tt, tu, tv, tw, tx, ty, tz, jA, jB int32
	var tA, tB, tC, tD, tE, tF, tG, tH, jC, tI, tJ, tK, jD, tL, tM, jE int32
	var jF, jG, jH, jI, jJ, jK, jL, jM, jN, jO, jP, jQ, tN, jR, jS, jT int32
	var jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, tO, tP, tQ, tR, tS, tT int32
	var ap, tU, tV, tW int32
	aL = 0
	j4 = m.G1
	if j4 == 2 {
		goto x
	}
	dT = l0
	gI = l1
	gJ = l2
	gK = l3
	gL = l4
	gM = aL
	gN = aL
	gO = aL
	gP = aL
	gQ = aL
	gR = aL
	gS = aL
y:
	kl = m.G1
	if kl == 2 {
		goto z
	}
	gT = aL
A:
	ks = m.G1
	if ks == 0 {
		goto B
	}
	gV = gM
	gW = gN
	gX = gQ
	gY = gR
	gZ = gS
C:
	az = dT
	aA = gI
	aB = gJ
	aC = gK
	bB = gL
	aD = gV
	p = gW
	g0 = gO
	aM = gP
	aE = gX
	aq = gY
	aF = gZ
	aG = gT
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kv = m.G1
	if kv != 0 {
		goto E
	}
	co = base.B2i32(aq == 92)
F:
	kw = m.G1
	if kw == 0 {
		goto G
	}
	aU = bB
	bh = co
H:
	kx = m.G1
	g2 = 0
	if base.B2i32(kx == g2)|base.B2i32(aG == g2) != 0 {
		goto I
	}
	dz = az
	i4 = aA
	f0 = aB
	f1 = aC
	f2 = aU
	f3 = aD
	f4 = p
	f5 = bh
	i5 = aM
	f6 = aE
	f7 = aq
	f8 = aF
	f9 = aG
J:
	te = m.G1
	if te == 0 {
		goto K
	}
	dA = dz
	dB = i4
	dC = f0
	dD = f1
	dE = f2
	ck = f3
	cl = f4
	i7 = f5
	ga = i5
	bz = f6
	dF = f7
	dG = f8
	dH = f9
L:
	tf = m.G1
	if tf == 0 {
		goto M
	}
	gb = dA
	dI = dB
	gc = dC
	gd = dD
	ge = dE
	gf = ck
	gg = cl
	jd = i7
	gh = ga
	gi = bz
	gj = dF
	gk = dG
	gl = dH
N:
	tg = m.G1
	if tg == 0 {
		goto O
	}
	jg = jd
P:
	aT = gb
	dJ = dI
	dK = gc
	cm = gd
	dL = ge
	dM = gf
	dN = gg
	gm = jg
	gn = gh
	dO = gi
	dP = gj
	dQ = gk
	dR = gl
i:
	th = m.G1
	if th == 0 {
		goto Q
	}
	jl = dJ
	jm = dM
	jn = gm
	jo = gn
	jp = dP
R:
	gq = aT
	jq = jl
	jr = dK
	js = cm
	jt = dL
	gr = jm
	gs = dN
	ju = jn
	gt = jo
	jv = dO
	jw = jp
	jx = dQ
	jy = dR
S:
	tj = m.G1
	if tj == 0 {
		goto T
	}
	dS = gq
	gu = jq
	gv = jr
	gw = js
	gx = jt
	gy = gr
	gz = gs
	gA = ju
	gB = gt
	gC = jv
	gD = jw
	gE = jx
	gF = jy
U:
	tk = m.G1
	if base.B2i32(tk == 0)|base.B2i32(gF == 1) != 0 {
		goto V
	}
W:
	tM = m.G1
	if tM == 0 {
		goto X
	}
	jE = dS
	jF = gu
	jG = gv
	jH = gw
	jI = gx
	jJ = gy
	jK = gz
	jL = gA
	jM = gB
	jN = gC
	jO = gD
	jP = gE
	jQ = gF
Y:
	tN = m.G1
	if tN == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	j5 = m.G2
	j6 = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(j5))) = j7 - 48
	j8 = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(j8)))
	j9 = *(*int32)(unsafe.Add(a, uint32(an)))
	ka = *(*int32)(unsafe.Add(a, uint32(an)+8))
	kb = *(*int32)(unsafe.Add(a, uint32(an)+12))
	kc = *(*int32)(unsafe.Add(a, uint32(an)+16))
	kd = *(*int32)(unsafe.Add(a, uint32(an)+20))
	ke = *(*int32)(unsafe.Add(a, uint32(an)+24))
	kf = *(*int32)(unsafe.Add(a, uint32(an)+28))
	kg = *(*int32)(unsafe.Add(a, uint32(an)+32))
	kh = *(*int32)(unsafe.Add(a, uint32(an)+36))
	ki = *(*int32)(unsafe.Add(a, uint32(an)+40))
	kj = *(*int32)(unsafe.Add(a, uint32(an)+44))
	kk = *(*int32)(unsafe.Add(a, uint32(an)+4))
	dT = j9
	gI = kk
	gJ = ka
	gK = kb
	gL = kc
	gM = kd
	gN = ke
	gO = kf
	gP = kh
	gQ = kg
	gR = ki
	gS = kj
	goto y
j:
	tO = m.G2
	tP = *(*int32)(unsafe.Add(a, uint32(tO)))
	*(*int32)(unsafe.Add(a, uint32(tP))) = j3
	tQ = m.G2
	tR = m.G2
	tS = *(*int32)(unsafe.Add(a, uint32(tR)))
	*(*int32)(unsafe.Add(a, uint32(tQ))) = tS + 4
	tT = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(tT)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = jR
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = jS
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = jT
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = jU
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = jV
	*(*int32)(unsafe.Add(a, uint32(ap)+20)) = jW
	*(*int32)(unsafe.Add(a, uint32(ap)+24)) = jX
	*(*int32)(unsafe.Add(a, uint32(ap)+28)) = jY
	*(*int32)(unsafe.Add(a, uint32(ap)+32)) = j0
	*(*int32)(unsafe.Add(a, uint32(ap)+36)) = jZ
	*(*int32)(unsafe.Add(a, uint32(ap)+40)) = j1
	*(*int32)(unsafe.Add(a, uint32(ap)+44)) = j2
	tU = m.G2
	tV = m.G2
	tW = *(*int32)(unsafe.Add(a, uint32(tV)))
	*(*int32)(unsafe.Add(a, uint32(tU))) = tW + 48
	m.StepsLeft = b
	return 0
z:
	km = m.G2
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(km))) = ko - 4
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	gT = kr
	goto A
B:
	kt = m.G0
	bg = kt - 80
	m.G0 = bg
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = cn
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = cn
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = bg + 16
	gU = *(*int32)(unsafe.Add(a, uint32(dT)+12))
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(gU))))
	gV = gU
	gW = bg
	gX = cn
	gY = ku
	gZ = cn
	goto C
E:
	co = g0
	goto F
G:
	if co != 0 {
		dA = az
		dB = aA
		dC = aB
		dD = aC
		dE = bB
		ck = aD
		cl = p
		i7 = co
		ga = aM
		bz = aE
		dF = aq
		dG = aF
		dH = aG
		goto L
	}
	g1 = base.B2i32(aq != 34)
	if aq != 34 {
		gb = az
		dI = aA
		gc = aB
		gd = aC
		ge = bB
		gf = aD
		gg = p
		jd = g1
		gh = aM
		gi = aE
		gj = aq
		gk = aF
		gl = aG
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = aE
	if bB != 0 {
		goto aa
	}
ab:
	aU = p + 4
	bh = g1
	goto H
aa:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = p + 16
	goto ab
I:
	ar = 0
	ky = m.G1
	if ky == 2 {
		goto ac
	}
	aV = aC
	dU = aB
	cp = ar
	bC = az
	bD = ar
	bE = ar
	bF = ar
	dV = ar
	aH = aD
	bG = aU
	cq = ar
	aW = aA
	g3 = ar
	bH = ar
	bI = ar
	g4 = ar
ad:
	kT = m.G1
	if kT == 2 {
		goto ae
	}
	bJ = ar
af:
	k0 = m.G1
	if k0 == 0 {
		goto ag
	}
	cr = dU
	bK = g3
	bL = g4
ah:
	k3 = m.G1
	g7 = 0
	if base.B2i32(k3 == g7)|base.B2i32(bJ == g7) != 0 {
		goto ai
	}
	aX = dV
aj:
	lP = m.G1
	if lP == 0 {
		goto ak
	}
	cx = cr
al:
	lR = m.G1
	if base.B2i32(lR == 0)|base.B2i32(bJ == 1) != 0 {
		goto am
	}
	hp = cx
an:
	lU = m.G1
	if lU == 0 {
		goto ao
	}
	cy = hp
	d4 = cp
	d5 = cq
ap:
	lX = m.G1
	if lX == 0 {
		goto aq
	}
	hr = bH
	hs = bI
ar:
	q = az
	r = aA
	s = aB
	t = aC
	u = aU
	d6 = aV
	ht = cy
	aY = d4
	v = aD
	f = bC
	hu = bD
	w = bJ
	x = p
	cz = bE
	d7 = bF
	y = aX
	z = bh
	i = aH
	A = aM
	g = bG
	B = aE
	C = d5
	D = aq
	E = aF
	j = aW
	F = bK
	k = hr
	l = hs
	G = bL
	H = aG
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lY = m.G1
	if lY == 0 {
		goto at
	}
	d8 = d6
	d = hu
au:
	l5 = m.G1
	if l5 == 0 {
		goto av
	}
	aw = d8
	e = ht
	c = aY
	au = cz
	ao = d7
aw:
	mf = m.G1
	if mf == 0 {
		goto ax
	}
	h = aw
	bm = au
	cH = ao
ay:
	ms = m.G1
	if ms == 0 {
		goto az
	}
	ei = cH
aA:
	mt = m.G1
	if base.B2i32(mt == 0)|base.B2i32(w == 2) != 0 {
		goto aB
	}
aC:
	mW = m.G1
	if mW == 0 {
		goto aD
	}
	hY = ei
aE:
	mX = m.G1
	if mX == 0 {
		goto aF
	}
	es = bm
	et = hY
aG:
	m5 = m.G1
	if base.B2i32(m5 == 0)|base.B2i32(w == 3) != 0 {
		goto aH
	}
aI:
	ny = m.G1
	if ny == 0 {
		goto aJ
	}
	bn = es
	bo = et
aK:
	nz = m.G1
	if nz == 0 {
		goto aL
	}
	ib = e
	ic = d
aM:
	bp = h
	ez = ib
	id = ic
	eA = bn
	eB = bo
aN:
	nD = m.G1
	if nD == 0 {
		goto aO
	}
	ig = bp
	ih = ez
	ii = id
	ij = eA
	ik = eB
aP:
	nH = m.G1
	if nH == 0 {
		goto aQ
	}
aR:
	il = ig
	im = ih
	in = ii
	io = ij
	ip = ik
aS:
	nJ = m.G1
	if nJ != 0 {
		goto aT
	}
	iq = 1
aU:
	cI = il
	bq = im
	b2 = io
	b3 = ip
	br = iq
e:
	nK = m.G1
	if nK == 0 {
		goto aV
	}
	ir = cI
	av = bq
	aZ = br
	ax = b2
	a0 = b3
aW:
	nL = m.G1
	if nL != 0 {
		goto aX
	}
	cJ = base.B2i32(31 < uint32(ax))
aY:
	nM = m.G1
	if nM == 0 {
		goto aZ
	}
	b4 = cJ
a0:
	nN = m.G1
	if nN == 0 {
		goto a1
	}
a2:
	nO = m.G1
	if base.B2i32(nO == 0)|base.B2i32(w == 4) != 0 {
		goto a3
	}
a4:
	oh = m.G1
	if oh == 0 {
		goto a5
	}
a6:
	oi = m.G1
	if base.B2i32(oi == 0)|base.B2i32(w == 5) != 0 {
		goto a7
	}
a8:
	oL = m.G1
	if oL == 0 {
		goto a9
	}
ba:
	oM = m.G1
	if base.B2i32(oM == 0)|base.B2i32(w == 6) != 0 {
		goto bb
	}
bc:
	pf = m.G1
	if pf == 0 {
		goto bd
	}
	eU = b4
k:
	pg = m.G1
	if pg == 0 {
		goto be
	}
	eW = eU
bf:
	pi = m.G1
	if base.B2i32(pi == 0)|base.B2i32(w == 7) != 0 {
		goto bg
	}
bh:
	pL = m.G1
	if pL == 0 {
		goto bi
	}
	e2 = eW
	cK = av
	b5 = c
	bs = aZ
	cL = ax
	cM = a0
l:
	pM = m.G1
	if pM == 0 {
		goto bj
	}
	e3 = e2
	cO = cK
	e4 = b5
	e5 = bs
	e6 = cL
	e7 = cM
bk:
	pN = m.G1
	if base.B2i32(pN == 0)|base.B2i32(w == 8) != 0 {
		goto bl
	}
bm:
	qg = m.G1
	if qg == 0 {
		goto bn
	}
	fd = e3
	cP = cO
	fe = e4
	ff = e5
	fg = e6
	fh = e7
bo:
	qh = m.G1
	if base.B2i32(qh == 0)|base.B2i32(w == 9) != 0 {
		goto bp
	}
bq:
	qK = m.G1
	if qK == 0 {
		goto br
	}
	fn = fd
	fo = cP
	fp = fe
	fq = ff
	cQ = fg
	fr = fh
bs:
	qL = m.G1
	if base.B2i32(qL == 0)|base.B2i32(w == 10) != 0 {
		goto bt
	}
bu:
	re = m.G1
	if re == 0 {
		goto bv
	}
	fx = fn
	fy = fo
	fz = fp
	cR = fq
	fA = cQ
	fB = fr
bw:
	rf = m.G1
	if base.B2i32(rf == 0)|base.B2i32(w == 11) != 0 {
		goto bx
	}
by:
	rI = m.G1
	if rI == 0 {
		goto bz
	}
	aP = fx
	aJ = fy
	aK = fz
	aQ = cR
	aR = fA
	aS = fB
b:
	rJ = m.G1
	if rJ == 0 {
		goto bA
	}
	iK = aP
	iL = aK
bB:
	cS = q
	cT = r
	cU = s
	cV = t
	cW = u
	bt = iK
	fH = aJ
	cX = iL
	cY = v
	cZ = f
	c0 = aQ
	c1 = w
	c2 = x
	c3 = aR
	c4 = aS
	c5 = y
	c6 = z
	bu = i
	c7 = A
	c8 = g
	c9 = B
	da = C
	db = D
	dc = E
	dd = j
	de = F
	df = k
	dg = l
	dh = G
	di = H
m:
	rK = m.G1
	if rK == 0 {
		goto bC
	}
	iN = fH
bD:
	a1 = cS
	a2 = cT
	a3 = cU
	a4 = cV
	a5 = cW
	b6 = bt
	b7 = iN
	bv = cX
	a6 = cY
	fI = cZ
	b8 = c0
	b9 = c1
	a7 = c2
	ca = c3
	cb = c4
	ay = c5
	a8 = c6
	cc = bu
	a9 = c7
	cd = c8
	ba = c9
	bw = da
	bb = db
	bc = dc
	ce = dd
	bx = de
	cf = df
	cg = dg
	by = dh
	bd = di
n:
	rL = m.G1
	if rL != 0 {
		goto bE
	}
	dj = bv - bw
bF:
	rM = m.G1
	if base.B2i32(rM == 0)|base.B2i32(b9 == 12) != 0 {
		goto bG
	}
bH:
	rO = m.G1
	iO = 1
	rP = m.G1
	if rP != 0 {
		goto bI
	}
	ch = base.B2i32(bx&iO == 0)
bJ:
	if ch != 0 {
		goto bK
	}
	iP = iO
bL:
	if iP != 0 {
		goto bM
	}
	fW = ch
bN:
	sx = m.G1
	iV = 1
	sy = m.G1
	if sy != 0 {
		goto bO
	}
	iW = base.B2i32(by&iV == 0)
bP:
	if iW != 0 {
		goto bQ
	}
	iX = iV
bR:
	if iX != 0 {
		goto bS
	}
	i3 = ay
bT:
	s3 = m.G1
	if s3 == 0 {
		do = a1
		dp = a2
		dq = a3
		dr = a4
		ds = a5
		fX = a6
		dt = a7
		du = a8
		dv = a9
		dw = ba
		dx = bb
		dy = bc
		fY = bd
		fZ = i3
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	td = m.G1
	if td == 1 {
		jR = do
		jS = dp
		jT = dq
		jU = dr
		jV = ds
		jW = fX
		jX = dt
		jY = du
		jZ = dv
		j0 = dw
		j1 = dx
		j2 = dy
		j3 = 0
		goto j
	}
	dz = do
	i4 = dp
	f0 = dq
	f1 = dr
	f2 = ds
	f3 = fZ
	f4 = dt
	f5 = du
	i5 = dv
	f6 = dw
	f7 = dx
	f8 = dy
	f9 = fY
	goto J
ac:
	kz = m.G2
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = kB + -64
	kC = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(kC)))
	kD = *(*int32)(unsafe.Add(a, uint32(n)))
	kE = *(*int32)(unsafe.Add(a, uint32(n)+8))
	kF = *(*int32)(unsafe.Add(a, uint32(n)+12))
	kG = *(*int32)(unsafe.Add(a, uint32(n)+16))
	kH = *(*int32)(unsafe.Add(a, uint32(n)+20))
	kI = *(*int32)(unsafe.Add(a, uint32(n)+24))
	kJ = *(*int32)(unsafe.Add(a, uint32(n)+28))
	kK = *(*int32)(unsafe.Add(a, uint32(n)+32))
	kL = *(*int32)(unsafe.Add(a, uint32(n)+36))
	kM = *(*int32)(unsafe.Add(a, uint32(n)+44))
	kN = *(*int32)(unsafe.Add(a, uint32(n)+48))
	kO = *(*int32)(unsafe.Add(a, uint32(n)+52))
	kP = *(*int32)(unsafe.Add(a, uint32(n)+56))
	kQ = *(*int32)(unsafe.Add(a, uint32(n)+60))
	kR = *(*int32)(unsafe.Add(a, uint32(n)+4))
	kS = *(*int32)(unsafe.Add(a, uint32(n)+40))
	aV = kE
	dU = kG
	cp = kI
	bC = kD
	bD = kJ
	bE = kK
	bF = kL
	dV = kS
	aH = kF
	bG = kH
	cq = kM
	aW = kR
	g3 = kN
	bH = kQ
	bI = kO
	g4 = kP
	goto ad
a:
	s4 = m.G2
	s5 = *(*int32)(unsafe.Add(a, uint32(s4)))
	*(*int32)(unsafe.Add(a, uint32(s5))) = am
	s6 = m.G2
	s7 = m.G2
	s8 = *(*int32)(unsafe.Add(a, uint32(s7)))
	*(*int32)(unsafe.Add(a, uint32(s6))) = s8 + 4
	s9 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(s9)))
	*(*int32)(unsafe.Add(a, uint32(o))) = S
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = T
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = V
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = W
	*(*int32)(unsafe.Add(a, uint32(o)+40)) = X
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = ad
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = ah
	*(*int32)(unsafe.Add(a, uint32(o)+52)) = aj
	*(*int32)(unsafe.Add(a, uint32(o)+56)) = ak
	*(*int32)(unsafe.Add(a, uint32(o)+60)) = ai
	ta = m.G2
	tb = m.G2
	tc = *(*int32)(unsafe.Add(a, uint32(tb)))
	*(*int32)(unsafe.Add(a, uint32(ta))) = tc - -64
	do = I
	dp = J
	dq = K
	dr = L
	ds = N
	fX = R
	dt = U
	du = Y
	dv = aa
	dw = ac
	dx = ae
	dy = af
	fY = al
	fZ = 0
	goto f
ae:
	kU = m.G2
	kV = m.G2
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(kU))) = kW - 4
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	bJ = kZ
	goto af
ag:
	if dU == 0 {
		goto bU
	}
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+22)))
	g5 = k2
	g6 = 1
bV:
	cr = aH - aV
	bK = g5
	bL = g6
	goto ah
bU:
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+23)))
	g5 = 0
	g6 = k1
	goto bV
ai:
	bM = 0
	k4 = m.G1
	if k4 == 2 {
		goto bW
	}
	cs = cr
	g8 = bM
	g9 = bM
	ha = bM
	hb = bM
bX:
	le = m.G1
	if le == 2 {
		goto bY
	}
	ct = bM
bZ:
	ll = m.G1
	if ll == 0 {
		goto b0
	}
	bO = g8
	bP = g9
	bQ = ha
	cu = hb
b1:
	lp = m.G1
	if lp == 0 {
		goto b2
	}
	cv = cs
b3:
	lq = m.G1
	hg = 0
	if base.B2i32(lq == hg)|base.B2i32(ct == hg) != 0 {
		goto b4
	}
	bR = bO
b5:
	lt = m.G1
	if lt == 0 {
		goto b6
	}
	bi = cv
	hi = bR
b7:
	lu = m.G1
	if lu == 0 {
		goto b8
	}
	cw = hi
b9:
	lv = m.G1
	if base.B2i32(lv == 0)|base.B2i32(ct == 1) != 0 {
		goto ca
	}
	bj = cw
cb:
	ly = m.G1
	if ly == 0 {
		goto cc
	}
	dX = bP
cd:
	lz = m.G1
	if base.B2i32(lz == 0)|base.B2i32(ct == 2) != 0 {
		goto ce
	}
	dY = bi
cf:
	lC = m.G1
	if lC == 0 {
		goto cg
	}
ch:
	hm = bj
ci:
	lE = m.G1
	if lE == 0 {
		goto cj
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	lO = m.G1
	if lO == 1 {
		I = az
		J = aA
		K = aB
		L = aC
		N = aU
		O = aV
		P = cr
		Q = cp
		R = aD
		S = bC
		T = bD
		U = p
		V = bE
		W = bF
		X = dV
		Y = bh
		Z = aH
		aa = aM
		ab = bG
		ac = aE
		ad = cq
		ae = aq
		af = aF
		ag = aW
		ah = bK
		ai = bH
		aj = bI
		ak = bL
		al = aG
		am = 0
		goto a
	}
	aX = hn
	goto aj
bW:
	k5 = m.G2
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k5))) = k7 - 20
	k8 = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(k8)))
	k9 = *(*int32)(unsafe.Add(a, uint32(bN)))
	la = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	lb = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	lc = *(*int32)(unsafe.Add(a, uint32(bN)+16))
	ld = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	cs = k9
	g8 = ld
	g9 = la
	ha = lb
	hb = lc
	goto bX
g:
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(lG))) = d2
	lH = m.G2
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lH))) = lJ + 4
	lK = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = dZ
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = d0
	*(*int32)(unsafe.Add(a, uint32(bS)+8)) = d1
	*(*int32)(unsafe.Add(a, uint32(bS)+12)) = bQ
	*(*int32)(unsafe.Add(a, uint32(bS)+16)) = cu
	lL = m.G2
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(lL))) = lN + 20
	hn = 0
	goto o
bY:
	lf = m.G2
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = lh - 4
	li = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	ct = lk
	goto bZ
b0:
	lm = m.G0
	hc = lm - 16
	m.G0 = hc
	hd = cs + 17
	he = 24
	if uint32(he) < uint32(hd) {
		goto ck
	}
	dW = he
cl:
	m.StepsLeft = b - 1
	ln = Fn4579(m, dW)
	a = m.M
	b = m.StepsLeft
	lo = *(*int32)(unsafe.Add(a, _consts[0]))
	bO = base.B2i32(ln == 0)
	bP = dW
	bQ = hc
	cu = lo
	goto b1
ck:
	dW = hd
	goto cl
b2:
	if bO != 0 {
		bi = cs
		hi = bO
		goto b7
	}
	hf = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bQ)+8)) = hf
	cv = hf
	goto b3
b4:
	m.StepsLeft = b - 1
	lr = Fn4462(m, cv, cu, 5, bP)
	a = m.M
	b = m.StepsLeft
	ls = m.G1
	if ls == 1 {
		dZ = cv
		d0 = bO
		d1 = bP
		d2 = 0
		goto g
	}
	bR = lr
	goto b5
b6:
	hh = 0
	*(*uint8)(unsafe.Add(a, uint32(bR+16))) = uint8(hh)
	*(*int32)(unsafe.Add(a, uint32(bR+12))) = hh
	hm = bR
	goto ci
b8:
	hj = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bQ)+12)) = hj
	cw = hj
	goto b9
ca:
	m.StepsLeft = b - 1
	lw = Fn4462(m, cw, cu, 8197, 24)
	a = m.M
	b = m.StepsLeft
	hk = 1
	lx = m.G1
	if lx == hk {
		dZ = bi
		d0 = cw
		d1 = bP
		d2 = hk
		goto g
	}
	bj = lw
	goto cb
cc:
	*(*int32)(unsafe.Add(a, uint32(bj+20))) = bi
	*(*int64)(unsafe.Add(a, uint32(bj+12))) = 0
	dX = bj + 16
	goto cd
ce:
	hl = 1
	m.StepsLeft = b - 1
	lA = Fn4617(m, bi, hl)
	a = m.M
	b = m.StepsLeft
	lB = m.G1
	if lB == hl {
		dZ = bi
		d0 = bj
		d1 = dX
		d2 = 2
		goto g
	}
	dY = lA
	goto cf
cg:
	*(*int32)(unsafe.Add(a, uint32(dX))) = dY
	lD = 0
	*(*uint8)(unsafe.Add(a, uint32(dY))) = uint8(lD)
	goto ch
cj:
	m.G0 = bQ + 16
	hn = hm
	goto o
ak:
	lQ = *(*int32)(unsafe.Add(a, _consts[2]))
	cx = lQ
	goto al
am:
	m.StepsLeft = b - 1
	lS = Fn3597(m, aX, cx)
	a = m.M
	b = m.StepsLeft
	ho = 1
	lT = m.G1
	if lT == ho {
		I = az
		J = aA
		K = aB
		L = aC
		N = aU
		O = aV
		P = cx
		Q = cp
		R = aD
		S = bC
		T = bD
		U = p
		V = bE
		W = bF
		X = aX
		Y = bh
		Z = aH
		aa = aM
		ab = bG
		ac = aE
		ad = cq
		ae = aq
		af = aF
		ag = aW
		ah = bK
		ai = bH
		aj = bI
		ak = bL
		al = aG
		am = ho
		goto a
	}
	hp = lS
	goto an
ao:
	hq = aX + 16
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+1)))
	if lV&32 != 0 {
		goto cm
	}
	d3 = hq
cn:
	cy = base.B2i32(uint32(aH) <= uint32(aV))
	d4 = d3
	d5 = d3
	goto ap
cm:
	lW = *(*int32)(unsafe.Add(a, uint32(hq)))
	d3 = lW
	goto cn
aq:
	if cy != 0 {
		a1 = az
		a2 = aA
		a3 = aB
		a4 = aC
		a5 = aU
		b6 = aV
		b7 = cy
		bv = d4
		a6 = aD
		fI = bC
		b8 = bD
		b9 = bJ
		a7 = p
		ca = bE
		cb = bF
		ay = aX
		a8 = bh
		cc = aH
		a9 = aM
		cd = bG
		ba = aE
		bw = d5
		bb = aq
		bc = aF
		ce = aW
		bx = bK
		cf = bH
		cg = bI
		by = bL
		bd = aG
		goto n
	}
	hr = aH - 4
	hs = aH - 6
	goto ar
at:
	lZ = *(*int32)(unsafe.Add(a, uint32(g)))
	d8 = lZ - 1
	d = d6
	goto au
av:
	cA = d8
	d9 = d7
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cA == -1 {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cA
	hv = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = hv + 4
	ea = *(*int32)(unsafe.Add(a, uint32(hv)))
	hw = base.B2i32(uint32(ea) < uint32(d))
	if uint32(ea) < uint32(d) {
		cA = cA - 1
		d9 = hw
		goto co
	}
	aI = ea
	hQ = hw
cq:
	me = base.B2i32(aI == 0)
	if aI == 0 {
		e2 = me
		cK = aI
		b5 = aY
		bs = d
		cL = cz
		cM = hQ
		goto l
	}
	if uint32(d) < uint32(aI) {
		goto cr
	}
	hR = aY
cs:
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+1)))
	aw = aI + 1
	e = aI
	c = hR
	au = hS
	ao = hS - 34
	goto aw
cp:
	cB = *(*int32)(unsafe.Add(a, uint32(g)+8))
	l6 = base.B2i32(cB == 0)
	if cB == 0 {
		e2 = cB
		cK = l6
		b5 = aY
		bs = d
		cL = cz
		cM = d9
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = cB - 1
	aN = i - d
	hx = 0
	if d&3 == hx {
		goto p
	}
	if aN == 0 {
		goto p
	}
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if l7 == 92 {
		goto ct
	}
	hy = 1
	bT = aN - hy
	hz = 0
	hA = base.B2i32(bT != hz)
	bU = d + hy
	if bU&3 == hz {
		as = bU
		at = bT
		aO = hA
		goto c
	}
	if bT == 0 {
		as = bU
		at = bT
		aO = hA
		goto c
	}
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	if l8 == 92 {
		bk = bU
		bl = bT
		goto d
	}
	hB = 2
	bV = aN - hB
	hC = 0
	hD = base.B2i32(bV != hC)
	bW = d + hB
	if bW&3 == hC {
		as = bW
		at = bV
		aO = hD
		goto c
	}
	if bV == 0 {
		as = bW
		at = bV
		aO = hD
		goto c
	}
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	if l9 == 92 {
		bk = bW
		bl = bV
		goto d
	}
	eb = 3
	bX = aN - eb
	hE = 0
	hF = base.B2i32(bX != hE)
	bY = d + eb
	if bY&eb == hE {
		as = bY
		at = bX
		aO = hF
		goto c
	}
	if bX == 0 {
		as = bY
		at = bX
		aO = hF
		goto c
	}
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	if ma == 92 {
		bk = bY
		bl = bX
		goto d
	}
	hG = 4
	hH = aN - hG
	as = d + hG
	at = hH
	aO = base.B2i32(hH != 0)
c:
	if aO == 0 {
		goto q
	}
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if mb == 92 {
		ee = as
		cD = at
		goto r
	}
	if uint32(at) < 4 {
		ee = as
		cD = at
		goto r
	}
	cC = as
	ec = at
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mc = *(*int32)(unsafe.Add(a, uint32(cC)))
	hI = mc ^ 1549556828
	hJ = -2139062144
	if (16843008-hI|hI)&hJ != hJ {
		bk = cC
		bl = ec
		goto d
	}
	hK = 4
	hL = cC + hK
	ed = ec - hK
	if 3 < uint32(ed) {
		cC = hL
		ec = ed
		goto cu
	}
	ee = hL
	cD = ed
r:
	if cD == 0 {
		goto q
	}
	bk = ee
	bl = cD
d:
	cE = bk
	hM = bl
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	md = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	if 92 == md {
		goto cw
	}
	hN = 1
	hO = hM - hN
	if hO != 0 {
		cE = cE + hN
		hM = hO
		goto cv
	}
q:
	hP = 0
cx:
	aI = hP
	hQ = d9
	goto cq
p:
	as = d
	at = aN
	aO = base.B2i32(aN != hx)
	goto c
ct:
	bk = d
	bl = aN
	goto d
cw:
	hP = cE
	goto cx
cr:
	ef = aI - d
	if ef != 0 {
		goto cy
	}
cz:
	hR = ef + aY
	goto cs
cy:
	base.MemoryCopy(m, aY, d, ef)
	goto cz
ax:
	switch ao {
	case 0, 13:
		cS = q
		cT = r
		cU = s
		cV = t
		cW = u
		bt = aw
		fH = e
		cX = c
		cY = v
		cZ = f
		c0 = d
		c1 = w
		c2 = x
		c3 = au
		c4 = ao
		c5 = y
		c6 = z
		bu = i
		c7 = A
		c8 = g
		c9 = B
		da = C
		db = D
		dc = E
		dd = j
		de = F
		df = k
		dg = l
		dh = G
		di = H
		goto m
	default:
		ir = aw
		av = e
		aZ = d
		ax = au
		a0 = ao
		goto aW
	case 58:
		goto cA
	case 64:
		goto cB
	case 68:
		goto cC
	case 76:
		goto cD
	case 80:
		goto cE
	case 82:
		goto cF
	case 83:
	}
	mm = base.B2i32(uint32(k) < uint32(e+2))
	if uint32(k) < uint32(e+2) {
		e3 = mm
		cO = e
		e4 = c
		e5 = d
		e6 = au
		e7 = ao
		goto bk
	}
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	eg = int32(*(*int8)(unsafe.Add(a, uint32(mn)+uint32(_consts[3]))))
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	eh = int32(*(*int8)(unsafe.Add(a, uint32(mo)+uint32(_consts[3]))))
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	cF = int32(*(*int8)(unsafe.Add(a, uint32(mp)+uint32(_consts[3]))))
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	cG = int32(*(*int8)(unsafe.Add(a, uint32(mq)+uint32(_consts[3]))))
	mr = base.B2i32(eg|(eh|(cF|cG)) < 0)
	if eg|(eh|(cF|cG)) < 0 {
		fd = cF
		cP = e
		fe = c
		ff = d
		fg = cG
		fh = mr
		goto bo
	}
	hT = eg | (cG<<12 | cF<<8 | eh<<4)
	hU = hT & 64512
	h = hT
	bm = hU
	cH = base.B2i32(hU == 55296)
	goto ay
cC:
	ml = 12
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ml)
	aP = aw
	aJ = e
	aK = c
	aQ = d
	aR = au
	aS = ao
	goto b
cB:
	mk = 8
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(mk)
	aP = aw
	aJ = e
	aK = c
	aQ = d
	aR = au
	aS = ao
	goto b
cF:
	mj = 9
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(mj)
	aP = aw
	aJ = e
	aK = c
	aQ = d
	aR = au
	aS = ao
	goto b
cE:
	mi = 13
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(mi)
	aP = aw
	aJ = e
	aK = c
	aQ = d
	aR = au
	aS = ao
	goto b
cD:
	mh = 10
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(mh)
	aP = aw
	aJ = e
	aK = c
	aQ = d
	aR = au
	aS = ao
	goto b
cA:
	mg = 92
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(mg)
	aP = aw
	aJ = e
	aK = c
	aQ = d
	aR = au
	aS = ao
	goto b
az:
	if cH != 0 {
		hY = cH
		goto aE
	}
	hV = base.B2i32(bm != 56320)
	if bm != 56320 {
		bn = bm
		bo = hV
		goto aK
	}
	ei = hV
	goto aA
aB:
	mu = m.G1
	if mu == 2 {
		goto cG
	}
	ek = 16812831
	el = f
	em = d
cH:
	mC = m.G1
	mD = m.G1
	if mD == 2 {
		goto cI
	}
	hW = 0
cJ:
	if base.B2i32(mC == 0)|base.B2i32(hW == 0) != 0 {
		goto cK
	}
cL:
	mL = m.G1
	if mL == 0 {
		goto cM
	}
cN:
	mV = m.G1
	if mV == 1 {
		I = q
		J = r
		K = s
		L = t
		N = u
		O = h
		P = e
		Q = c
		R = v
		S = f
		T = d
		U = x
		V = bm
		W = ei
		X = y
		Y = z
		Z = i
		aa = A
		ab = g
		ac = B
		ad = C
		ae = D
		af = E
		ag = j
		ah = F
		ai = k
		aj = l
		ak = G
		al = H
		am = 2
		goto a
	}
	goto aC
cG:
	mv = m.G2
	mw = m.G2
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	*(*int32)(unsafe.Add(a, uint32(mv))) = mx - 12
	my = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(my)))
	mz = *(*int32)(unsafe.Add(a, uint32(ej)))
	mA = *(*int32)(unsafe.Add(a, uint32(ej)+4))
	mB = *(*int32)(unsafe.Add(a, uint32(ej)+8))
	ek = mz
	el = mA
	em = mB
	goto cH
cO:
	mM = m.G2
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	*(*int32)(unsafe.Add(a, uint32(mN))) = hX
	mO = m.G2
	mP = m.G2
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	*(*int32)(unsafe.Add(a, uint32(mO))) = mQ + 4
	mR = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(mR)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ek
	*(*int32)(unsafe.Add(a, uint32(en)+4)) = el
	*(*int32)(unsafe.Add(a, uint32(en)+8)) = em
	mS = m.G2
	mT = m.G2
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	*(*int32)(unsafe.Add(a, uint32(mS))) = mU + 12
	goto cN
cI:
	mE = m.G2
	mF = m.G2
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	*(*int32)(unsafe.Add(a, uint32(mE))) = mG - 4
	mH = m.G2
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	hW = mJ
	goto cJ
cK:
	hX = 0
	m.StepsLeft = b - 1
	Fn115(m, ek, el, em, hX)
	a = m.M
	b = m.StepsLeft
	mK = m.G1
	if mK == 1 {
		goto cO
	}
	goto cL
cM:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	bZ = e + 6
	mY = base.B2i32(uint32(l) < uint32(bZ))
	if uint32(l) < uint32(bZ) {
		h2 = mY
		goto s
	}
	hZ = int32(*(*uint16)(unsafe.Add(a, uint32(bZ))))
	mZ = base.B2i32(hZ != 30044)
	if hZ != 30044 {
		h2 = mZ
		goto s
	}
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+11)))
	eo = int32(*(*int8)(unsafe.Add(a, uint32(m0)+uint32(_consts[3]))))
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	ep = int32(*(*int8)(unsafe.Add(a, uint32(m1)+uint32(_consts[3]))))
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	eq = int32(*(*int8)(unsafe.Add(a, uint32(m2)+uint32(_consts[3]))))
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	er = int32(*(*int8)(unsafe.Add(a, uint32(m3)+uint32(_consts[3]))))
	m4 = base.B2i32(eo|(ep|(eq|er)) < 0)
	if eo|(ep|(eq|er)) < 0 {
		fn = h
		fo = e
		fp = c
		fq = d
		cQ = bZ
		fr = m4
		goto bs
	}
	b0 = eo | (er<<12 | eq<<8 | ep<<4)
	h0 = base.B2i32(b0&64512 != 56320)
	if b0&64512 != 56320 {
		fx = h
		fy = e
		fz = c
		cR = d
		fA = b0
		fB = h0
		goto bw
	}
	h1 = h << 10 & 1047552
	bp = h1 | b0&1023 + 65536
	ez = e + 11
	id = h1
	eA = b0
	eB = h0
	goto aN
s:
	es = bZ
	et = h2
	goto aG
aH:
	m6 = m.G1
	if m6 == 2 {
		goto cP
	}
	ev = 16812770
	ew = f
	ex = d
cQ:
	ne = m.G1
	nf = m.G1
	if nf == 2 {
		goto cR
	}
	h3 = 0
cS:
	if base.B2i32(ne == 0)|base.B2i32(h3 == 0) != 0 {
		goto cT
	}
cU:
	nn = m.G1
	if nn == 0 {
		goto cV
	}
cW:
	nx = m.G1
	if nx == 1 {
		I = q
		J = r
		K = s
		L = t
		N = u
		O = h
		P = e
		Q = c
		R = v
		S = f
		T = d
		U = x
		V = es
		W = et
		X = y
		Y = z
		Z = i
		aa = A
		ab = g
		ac = B
		ad = C
		ae = D
		af = E
		ag = j
		ah = F
		ai = k
		aj = l
		ak = G
		al = H
		am = 3
		goto a
	}
	goto aI
cP:
	m7 = m.G2
	m8 = m.G2
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	*(*int32)(unsafe.Add(a, uint32(m7))) = m9 - 12
	na = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(na)))
	nb = *(*int32)(unsafe.Add(a, uint32(eu)))
	nc = *(*int32)(unsafe.Add(a, uint32(eu)+4))
	nd = *(*int32)(unsafe.Add(a, uint32(eu)+8))
	ev = nb
	ew = nc
	ex = nd
	goto cQ
cX:
	no = m.G2
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(np))) = h4
	nq = m.G2
	nr = m.G2
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	*(*int32)(unsafe.Add(a, uint32(nq))) = ns + 4
	nt = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(nt)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = ev
	*(*int32)(unsafe.Add(a, uint32(ey)+4)) = ew
	*(*int32)(unsafe.Add(a, uint32(ey)+8)) = ex
	nu = m.G2
	nv = m.G2
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	*(*int32)(unsafe.Add(a, uint32(nu))) = nw + 12
	goto cW
cR:
	ng = m.G2
	nh = m.G2
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	*(*int32)(unsafe.Add(a, uint32(ng))) = ni - 4
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	h3 = nl
	goto cS
cT:
	h4 = 0
	m.StepsLeft = b - 1
	Fn115(m, ev, ew, ex, h4)
	a = m.M
	b = m.StepsLeft
	nm = m.G1
	if nm == 1 {
		goto cX
	}
	goto cU
cV:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	b1 = e + 5
	h5 = base.B2i32(127 < uint32(h))
	if h5 == 0 {
		goto cY
	}
	if uint32(h) <= 2047 {
		goto cZ
	}
	if uint32(h) <= 65535 {
		goto c0
	}
	ia = base.B2i32(2097151 < uint32(h))
	if 2097151 < uint32(h) {
		ig = h
		ih = b1
		ii = ia
		ij = bn
		ik = bo
		goto aP
	}
	ib = b1
	ic = ia
	goto aM
cY:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(h)
	il = h
	im = b1
	in = h5
	io = bn
	ip = bo
	goto aS
cZ:
	nA = h&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(nA)
	h6 = int32(uint32(h)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(h6)
	cI = h6
	bq = b1
	b2 = bn
	b3 = bo
	br = 2
	goto e
c0:
	h7 = 63
	h8 = 128
	nB = h&h7 | h8
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(nB)
	nC = int32(uint32(h)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(nC)
	h9 = int32(uint32(h)>>6)&h7 | h8
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(h9)
	cI = h9
	bq = b1
	b2 = bn
	b3 = bo
	br = 3
	goto e
aO:
	eC = 63
	eD = 128
	nE = bp&eC | eD
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(nE)
	nF = int32(uint32(bp)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(nF)
	nG = int32(uint32(bp)>>6)&eC | eD
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(nG)
	ie = int32(uint32(bp)>>12)&eC | eD
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(ie)
	cI = ie
	bq = ez
	b2 = eA
	b3 = eB
	br = 4
	goto e
aQ:
	nI = 63
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(nI)
	goto aR
aT:
	iq = in
	goto aU
aV:
	cS = q
	cT = r
	cU = s
	cV = t
	cW = u
	bt = bq + 1
	fH = bq
	cX = c + br
	cY = v
	cZ = f
	c0 = br
	c1 = w
	c2 = x
	c3 = b2
	c4 = b3
	c5 = y
	c6 = z
	bu = i
	c7 = A
	c8 = g
	c9 = B
	da = C
	db = D
	dc = E
	dd = j
	de = F
	df = k
	dg = l
	dh = G
	di = H
	goto m
aX:
	cJ = ir
	goto aY
aZ:
	if cJ != 0 {
		eU = cJ
		goto k
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(j)+20)))
	if eE != 0 {
		eU = eE
		goto k
	}
	b4 = eE
	goto a0
a1:
	switch ax {
	case 0:
		goto a6
	default:
		goto ba
	case 10:
	}
	goto a2
a3:
	nP = m.G1
	if nP == 2 {
		goto c1
	}
	eG = 16816825
	eH = f
	eI = av
c2:
	nX = m.G1
	nY = m.G1
	if nY == 2 {
		goto c3
	}
	is = 0
c4:
	if base.B2i32(nX == 0)|base.B2i32(is == 0) != 0 {
		goto c5
	}
c6:
	n6 = m.G1
	if n6 == 0 {
		goto c7
	}
c8:
	og = m.G1
	if og == 1 {
		I = q
		J = r
		K = s
		L = t
		N = u
		O = b4
		P = av
		Q = c
		R = v
		S = f
		T = aZ
		U = x
		V = ax
		W = a0
		X = y
		Y = z
		Z = i
		aa = A
		ab = g
		ac = B
		ad = C
		ae = D
		af = E
		ag = j
		ah = F
		ai = k
		aj = l
		ak = G
		al = H
		am = 4
		goto a
	}
	goto a4
c1:
	nQ = m.G2
	nR = m.G2
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	*(*int32)(unsafe.Add(a, uint32(nQ))) = nS - 12
	nT = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(nT)))
	nU = *(*int32)(unsafe.Add(a, uint32(eF)))
	nV = *(*int32)(unsafe.Add(a, uint32(eF)+4))
	nW = *(*int32)(unsafe.Add(a, uint32(eF)+8))
	eG = nU
	eH = nV
	eI = nW
	goto c2
c9:
	n7 = m.G2
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	*(*int32)(unsafe.Add(a, uint32(n8))) = it
	n9 = m.G2
	oa = m.G2
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	*(*int32)(unsafe.Add(a, uint32(n9))) = ob + 4
	oc = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(oc)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eG
	*(*int32)(unsafe.Add(a, uint32(eJ)+4)) = eH
	*(*int32)(unsafe.Add(a, uint32(eJ)+8)) = eI
	od = m.G2
	oe = m.G2
	of = *(*int32)(unsafe.Add(a, uint32(oe)))
	*(*int32)(unsafe.Add(a, uint32(od))) = of + 12
	goto c8
c3:
	nZ = m.G2
	n0 = m.G2
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	*(*int32)(unsafe.Add(a, uint32(nZ))) = n1 - 4
	n2 = m.G2
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	is = n4
	goto c4
c5:
	it = 0
	m.StepsLeft = b - 1
	Fn115(m, eG, eH, eI, it)
	a = m.M
	b = m.StepsLeft
	n5 = m.G1
	if n5 == 1 {
		goto c9
	}
	goto c6
c7:
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	oj = m.G1
	if oj == 2 {
		goto da
	}
	eL = 16816880
	eM = f
	eN = av
db:
	or = m.G1
	os = m.G1
	if os == 2 {
		goto dc
	}
	iu = 0
dd:
	if base.B2i32(or == 0)|base.B2i32(iu == 0) != 0 {
		goto de
	}
df:
	oA = m.G1
	if oA == 0 {
		goto dg
	}
dh:
	oK = m.G1
	if oK == 1 {
		I = q
		J = r
		K = s
		L = t
		N = u
		O = b4
		P = av
		Q = c
		R = v
		S = f
		T = aZ
		U = x
		V = ax
		W = a0
		X = y
		Y = z
		Z = i
		aa = A
		ab = g
		ac = B
		ad = C
		ae = D
		af = E
		ag = j
		ah = F
		ai = k
		aj = l
		ak = G
		al = H
		am = 5
		goto a
	}
	goto a8
da:
	ok = m.G2
	ol = m.G2
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	*(*int32)(unsafe.Add(a, uint32(ok))) = om - 12
	on = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(on)))
	oo = *(*int32)(unsafe.Add(a, uint32(eK)))
	op = *(*int32)(unsafe.Add(a, uint32(eK)+4))
	oq = *(*int32)(unsafe.Add(a, uint32(eK)+8))
	eL = oo
	eM = op
	eN = oq
	goto db
di:
	oB = m.G2
	oC = *(*int32)(unsafe.Add(a, uint32(oB)))
	*(*int32)(unsafe.Add(a, uint32(oC))) = iv
	oD = m.G2
	oE = m.G2
	oF = *(*int32)(unsafe.Add(a, uint32(oE)))
	*(*int32)(unsafe.Add(a, uint32(oD))) = oF + 4
	oG = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(oG)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eL
	*(*int32)(unsafe.Add(a, uint32(eO)+4)) = eM
	*(*int32)(unsafe.Add(a, uint32(eO)+8)) = eN
	oH = m.G2
	oI = m.G2
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	*(*int32)(unsafe.Add(a, uint32(oH))) = oJ + 12
	goto dh
dc:
	ot = m.G2
	ou = m.G2
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	*(*int32)(unsafe.Add(a, uint32(ot))) = ov - 4
	ow = m.G2
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	oy = *(*int32)(unsafe.Add(a, uint32(ox)))
	iu = oy
	goto dd
de:
	iv = 0
	m.StepsLeft = b - 1
	Fn115(m, eL, eM, eN, iv)
	a = m.M
	b = m.StepsLeft
	oz = m.G1
	if oz == 1 {
		goto di
	}
	goto df
dg:
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	oN = m.G1
	if oN == 2 {
		goto dj
	}
	eQ = 16816740
	eR = f
	eS = av
dk:
	oV = m.G1
	oW = m.G1
	if oW == 2 {
		goto dl
	}
	iw = 0
dm:
	if base.B2i32(oV == 0)|base.B2i32(iw == 0) != 0 {
		goto dn
	}
do:
	o4 = m.G1
	if o4 == 0 {
		goto dp
	}
dq:
	pe = m.G1
	if pe == 1 {
		I = q
		J = r
		K = s
		L = t
		N = u
		O = b4
		P = av
		Q = c
		R = v
		S = f
		T = aZ
		U = x
		V = ax
		W = a0
		X = y
		Y = z
		Z = i
		aa = A
		ab = g
		ac = B
		ad = C
		ae = D
		af = E
		ag = j
		ah = F
		ai = k
		aj = l
		ak = G
		al = H
		am = 6
		goto a
	}
	goto bc
dj:
	oO = m.G2
	oP = m.G2
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	*(*int32)(unsafe.Add(a, uint32(oO))) = oQ - 12
	oR = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(oR)))
	oS = *(*int32)(unsafe.Add(a, uint32(eP)))
	oT = *(*int32)(unsafe.Add(a, uint32(eP)+4))
	oU = *(*int32)(unsafe.Add(a, uint32(eP)+8))
	eQ = oS
	eR = oT
	eS = oU
	goto dk
dr:
	o5 = m.G2
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)))
	*(*int32)(unsafe.Add(a, uint32(o6))) = ix
	o7 = m.G2
	o8 = m.G2
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)))
	*(*int32)(unsafe.Add(a, uint32(o7))) = o9 + 4
	pa = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(pa)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eQ
	*(*int32)(unsafe.Add(a, uint32(eT)+4)) = eR
	*(*int32)(unsafe.Add(a, uint32(eT)+8)) = eS
	pb = m.G2
	pc = m.G2
	pd = *(*int32)(unsafe.Add(a, uint32(pc)))
	*(*int32)(unsafe.Add(a, uint32(pb))) = pd + 12
	goto dq
dl:
	oX = m.G2
	oY = m.G2
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)))
	*(*int32)(unsafe.Add(a, uint32(oX))) = oZ - 4
	o0 = m.G2
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)))
	iw = o2
	goto dm
dn:
	ix = 0
	m.StepsLeft = b - 1
	Fn115(m, eQ, eR, eS, ix)
	a = m.M
	b = m.StepsLeft
	o3 = m.G1
	if o3 == 1 {
		goto dr
	}
	goto do
dp:
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	base.Wasm_trap_unreachable()
	for {
	}
be:
	ph = int32(*(*uint8)(unsafe.Add(a, uint32(j)+21)))
	eV = base.B2i32(ph != 1)
	if eV != 0 {
		eW = eV
		goto bf
	}
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ax)
	aP = eV
	aJ = av
	aK = c
	aQ = aZ
	aR = ax
	aS = a0
	goto b
bg:
	pj = m.G1
	if pj == 2 {
		goto ds
	}
	eY = 16816786
	eZ = f
	e0 = av
dt:
	pr = m.G1
	ps = m.G1
	if ps == 2 {
		goto du
	}
	iy = 0
dv:
	if base.B2i32(pr == 0)|base.B2i32(iy == 0) != 0 {
		goto dw
	}
dx:
	pA = m.G1
	if pA == 0 {
		goto dy
	}
dz:
	pK = m.G1
	if pK == 1 {
		I = q
		J = r
		K = s
		L = t
		N = u
		O = eW
		P = av
		Q = c
		R = v
		S = f
		T = aZ
		U = x
		V = ax
		W = a0
		X = y
		Y = z
		Z = i
		aa = A
		ab = g
		ac = B
		ad = C
		ae = D
		af = E
		ag = j
		ah = F
		ai = k
		aj = l
		ak = G
		al = H
		am = 7
		goto a
	}
	goto bh
ds:
	pk = m.G2
	pl = m.G2
	pm = *(*int32)(unsafe.Add(a, uint32(pl)))
	*(*int32)(unsafe.Add(a, uint32(pk))) = pm - 12
	pn = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(pn)))
	po = *(*int32)(unsafe.Add(a, uint32(eX)))
	pp = *(*int32)(unsafe.Add(a, uint32(eX)+4))
	pq = *(*int32)(unsafe.Add(a, uint32(eX)+8))
	eY = po
	eZ = pp
	e0 = pq
	goto dt
dA:
	pB = m.G2
	pC = *(*int32)(unsafe.Add(a, uint32(pB)))
	*(*int32)(unsafe.Add(a, uint32(pC))) = iz
	pD = m.G2
	pE = m.G2
	pF = *(*int32)(unsafe.Add(a, uint32(pE)))
	*(*int32)(unsafe.Add(a, uint32(pD))) = pF + 4
	pG = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(pG)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = eY
	*(*int32)(unsafe.Add(a, uint32(e1)+4)) = eZ
	*(*int32)(unsafe.Add(a, uint32(e1)+8)) = e0
	pH = m.G2
	pI = m.G2
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)))
	*(*int32)(unsafe.Add(a, uint32(pH))) = pJ + 12
	goto dz
du:
	pt = m.G2
	pu = m.G2
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	*(*int32)(unsafe.Add(a, uint32(pt))) = pv - 4
	pw = m.G2
	px = *(*int32)(unsafe.Add(a, uint32(pw)))
	py = *(*int32)(unsafe.Add(a, uint32(px)))
	iy = py
	goto dv
dw:
	iz = 0
	m.StepsLeft = b - 1
	Fn115(m, eY, eZ, e0, iz)
	a = m.M
	b = m.StepsLeft
	pz = m.G1
	if pz == 1 {
		goto dA
	}
	goto dx
dy:
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	cN = i - bs
	iA = 0
	iB = base.B2i32(cN == iA)
	if iB == iA {
		goto dB
	}
dC:
	a1 = q
	a2 = r
	a3 = s
	a4 = t
	a5 = u
	b6 = cN
	b7 = cK
	bv = cN + b5
	a6 = v
	fI = iB
	b8 = bs
	b9 = w
	a7 = x
	ca = cL
	cb = cM
	ay = y
	a8 = z
	cc = i
	a9 = A
	cd = g
	ba = B
	bw = C
	bb = D
	bc = E
	ce = j
	bx = F
	cf = k
	cg = l
	by = G
	bd = H
	goto n
dB:
	base.MemoryCopy(m, b5, bs, cN)
	goto dC
bl:
	pO = m.G1
	if pO == 2 {
		goto dD
	}
	e9 = 16812865
	fa = f
	fb = cO
dE:
	pW = m.G1
	pX = m.G1
	if pX == 2 {
		goto dF
	}
	iC = 0
dG:
	if base.B2i32(pW == 0)|base.B2i32(iC == 0) != 0 {
		goto dH
	}
dI:
	p5 = m.G1
	if p5 == 0 {
		goto dJ
	}
dK:
	qf = m.G1
	if qf == 1 {
		I = q
		J = r
		K = s
		L = t
		N = u
		O = e3
		P = cO
		Q = e4
		R = v
		S = f
		T = e5
		U = x
		V = e6
		W = e7
		X = y
		Y = z
		Z = i
		aa = A
		ab = g
		ac = B
		ad = C
		ae = D
		af = E
		ag = j
		ah = F
		ai = k
		aj = l
		ak = G
		al = H
		am = 8
		goto a
	}
	goto bm
dD:
	pP = m.G2
	pQ = m.G2
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)))
	*(*int32)(unsafe.Add(a, uint32(pP))) = pR - 12
	pS = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(pS)))
	pT = *(*int32)(unsafe.Add(a, uint32(e8)))
	pU = *(*int32)(unsafe.Add(a, uint32(e8)+4))
	pV = *(*int32)(unsafe.Add(a, uint32(e8)+8))
	e9 = pT
	fa = pU
	fb = pV
	goto dE
dL:
	p6 = m.G2
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)))
	*(*int32)(unsafe.Add(a, uint32(p7))) = iD
	p8 = m.G2
	p9 = m.G2
	qa = *(*int32)(unsafe.Add(a, uint32(p9)))
	*(*int32)(unsafe.Add(a, uint32(p8))) = qa + 4
	qb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(qb)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = e9
	*(*int32)(unsafe.Add(a, uint32(fc)+4)) = fa
	*(*int32)(unsafe.Add(a, uint32(fc)+8)) = fb
	qc = m.G2
	qd = m.G2
	qe = *(*int32)(unsafe.Add(a, uint32(qd)))
	*(*int32)(unsafe.Add(a, uint32(qc))) = qe + 12
	goto dK
dF:
	pY = m.G2
	pZ = m.G2
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)))
	*(*int32)(unsafe.Add(a, uint32(pY))) = p0 - 4
	p1 = m.G2
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)))
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)))
	iC = p3
	goto dG
dH:
	iD = 0
	m.StepsLeft = b - 1
	Fn115(m, e9, fa, fb, iD)
	a = m.M
	b = m.StepsLeft
	p4 = m.G1
	if p4 == 1 {
		goto dL
	}
	goto dI
dJ:
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	qi = m.G1
	if qi == 2 {
		goto dM
	}
	fj = 16812865
	fk = f
	fl = cP
dN:
	qq = m.G1
	qr = m.G1
	if qr == 2 {
		goto dO
	}
	iE = 0
dP:
	if base.B2i32(qq == 0)|base.B2i32(iE == 0) != 0 {
		goto dQ
	}
dR:
	qz = m.G1
	if qz == 0 {
		goto dS
	}
dT:
	qJ = m.G1
	if qJ == 1 {
		I = q
		J = r
		K = s
		L = t
		N = u
		O = fd
		P = cP
		Q = fe
		R = v
		S = f
		T = ff
		U = x
		V = fg
		W = fh
		X = y
		Y = z
		Z = i
		aa = A
		ab = g
		ac = B
		ad = C
		ae = D
		af = E
		ag = j
		ah = F
		ai = k
		aj = l
		ak = G
		al = H
		am = 9
		goto a
	}
	goto bq
dM:
	qj = m.G2
	qk = m.G2
	ql = *(*int32)(unsafe.Add(a, uint32(qk)))
	*(*int32)(unsafe.Add(a, uint32(qj))) = ql - 12
	qm = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(qm)))
	qn = *(*int32)(unsafe.Add(a, uint32(fi)))
	qo = *(*int32)(unsafe.Add(a, uint32(fi)+4))
	qp = *(*int32)(unsafe.Add(a, uint32(fi)+8))
	fj = qn
	fk = qo
	fl = qp
	goto dN
dU:
	qA = m.G2
	qB = *(*int32)(unsafe.Add(a, uint32(qA)))
	*(*int32)(unsafe.Add(a, uint32(qB))) = iF
	qC = m.G2
	qD = m.G2
	qE = *(*int32)(unsafe.Add(a, uint32(qD)))
	*(*int32)(unsafe.Add(a, uint32(qC))) = qE + 4
	qF = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(qF)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fj
	*(*int32)(unsafe.Add(a, uint32(fm)+4)) = fk
	*(*int32)(unsafe.Add(a, uint32(fm)+8)) = fl
	qG = m.G2
	qH = m.G2
	qI = *(*int32)(unsafe.Add(a, uint32(qH)))
	*(*int32)(unsafe.Add(a, uint32(qG))) = qI + 12
	goto dT
dO:
	qs = m.G2
	qt = m.G2
	qu = *(*int32)(unsafe.Add(a, uint32(qt)))
	*(*int32)(unsafe.Add(a, uint32(qs))) = qu - 4
	qv = m.G2
	qw = *(*int32)(unsafe.Add(a, uint32(qv)))
	qx = *(*int32)(unsafe.Add(a, uint32(qw)))
	iE = qx
	goto dP
dQ:
	iF = 0
	m.StepsLeft = b - 1
	Fn115(m, fj, fk, fl, iF)
	a = m.M
	b = m.StepsLeft
	qy = m.G1
	if qy == 1 {
		goto dU
	}
	goto dR
dS:
	base.Wasm_trap_unreachable()
	for {
	}
br:
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	qM = m.G1
	if qM == 2 {
		goto dV
	}
	ft = 16812865
	fu = f
	fv = cQ
dW:
	qU = m.G1
	qV = m.G1
	if qV == 2 {
		goto dX
	}
	iG = 0
dY:
	if base.B2i32(qU == 0)|base.B2i32(iG == 0) != 0 {
		goto dZ
	}
d0:
	q3 = m.G1
	if q3 == 0 {
		goto d1
	}
d2:
	rd = m.G1
	if rd == 1 {
		I = q
		J = r
		K = s
		L = t
		N = u
		O = fn
		P = fo
		Q = fp
		R = v
		S = f
		T = fq
		U = x
		V = cQ
		W = fr
		X = y
		Y = z
		Z = i
		aa = A
		ab = g
		ac = B
		ad = C
		ae = D
		af = E
		ag = j
		ah = F
		ai = k
		aj = l
		ak = G
		al = H
		am = 10
		goto a
	}
	goto bu
dV:
	qN = m.G2
	qO = m.G2
	qP = *(*int32)(unsafe.Add(a, uint32(qO)))
	*(*int32)(unsafe.Add(a, uint32(qN))) = qP - 12
	qQ = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(qQ)))
	qR = *(*int32)(unsafe.Add(a, uint32(fs)))
	qS = *(*int32)(unsafe.Add(a, uint32(fs)+4))
	qT = *(*int32)(unsafe.Add(a, uint32(fs)+8))
	ft = qR
	fu = qS
	fv = qT
	goto dW
d3:
	q4 = m.G2
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)))
	*(*int32)(unsafe.Add(a, uint32(q5))) = iH
	q6 = m.G2
	q7 = m.G2
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)))
	*(*int32)(unsafe.Add(a, uint32(q6))) = q8 + 4
	q9 = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(q9)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = ft
	*(*int32)(unsafe.Add(a, uint32(fw)+4)) = fu
	*(*int32)(unsafe.Add(a, uint32(fw)+8)) = fv
	ra = m.G2
	rb = m.G2
	rc = *(*int32)(unsafe.Add(a, uint32(rb)))
	*(*int32)(unsafe.Add(a, uint32(ra))) = rc + 12
	goto d2
dX:
	qW = m.G2
	qX = m.G2
	qY = *(*int32)(unsafe.Add(a, uint32(qX)))
	*(*int32)(unsafe.Add(a, uint32(qW))) = qY - 4
	qZ = m.G2
	q0 = *(*int32)(unsafe.Add(a, uint32(qZ)))
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)))
	iG = q1
	goto dY
dZ:
	iH = 0
	m.StepsLeft = b - 1
	Fn115(m, ft, fu, fv, iH)
	a = m.M
	b = m.StepsLeft
	q2 = m.G1
	if q2 == 1 {
		goto d3
	}
	goto d0
d1:
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	rg = m.G1
	if rg == 2 {
		goto d4
	}
	fD = 16812802
	fE = f
	fF = cR
d5:
	ro = m.G1
	rp = m.G1
	if rp == 2 {
		goto d6
	}
	iI = 0
d7:
	if base.B2i32(ro == 0)|base.B2i32(iI == 0) != 0 {
		goto d8
	}
d9:
	rx = m.G1
	if rx == 0 {
		goto ea
	}
eb:
	rH = m.G1
	if rH == 1 {
		I = q
		J = r
		K = s
		L = t
		N = u
		O = fx
		P = fy
		Q = fz
		R = v
		S = f
		T = cR
		U = x
		V = fA
		W = fB
		X = y
		Y = z
		Z = i
		aa = A
		ab = g
		ac = B
		ad = C
		ae = D
		af = E
		ag = j
		ah = F
		ai = k
		aj = l
		ak = G
		al = H
		am = 11
		goto a
	}
	goto by
d4:
	rh = m.G2
	ri = m.G2
	rj = *(*int32)(unsafe.Add(a, uint32(ri)))
	*(*int32)(unsafe.Add(a, uint32(rh))) = rj - 12
	rk = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(rk)))
	rl = *(*int32)(unsafe.Add(a, uint32(fC)))
	rm = *(*int32)(unsafe.Add(a, uint32(fC)+4))
	rn = *(*int32)(unsafe.Add(a, uint32(fC)+8))
	fD = rl
	fE = rm
	fF = rn
	goto d5
ec:
	ry = m.G2
	rz = *(*int32)(unsafe.Add(a, uint32(ry)))
	*(*int32)(unsafe.Add(a, uint32(rz))) = iJ
	rA = m.G2
	rB = m.G2
	rC = *(*int32)(unsafe.Add(a, uint32(rB)))
	*(*int32)(unsafe.Add(a, uint32(rA))) = rC + 4
	rD = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(rD)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fD
	*(*int32)(unsafe.Add(a, uint32(fG)+4)) = fE
	*(*int32)(unsafe.Add(a, uint32(fG)+8)) = fF
	rE = m.G2
	rF = m.G2
	rG = *(*int32)(unsafe.Add(a, uint32(rF)))
	*(*int32)(unsafe.Add(a, uint32(rE))) = rG + 12
	goto eb
d6:
	rq = m.G2
	rr = m.G2
	rs = *(*int32)(unsafe.Add(a, uint32(rr)))
	*(*int32)(unsafe.Add(a, uint32(rq))) = rs - 4
	rt = m.G2
	ru = *(*int32)(unsafe.Add(a, uint32(rt)))
	rv = *(*int32)(unsafe.Add(a, uint32(ru)))
	iI = rv
	goto d7
d8:
	iJ = 0
	m.StepsLeft = b - 1
	Fn115(m, fD, fE, fF, iJ)
	a = m.M
	b = m.StepsLeft
	rw = m.G1
	if rw == 1 {
		goto ec
	}
	goto d9
ea:
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	iK = aJ + 2
	iL = aK + 1
	goto bB
bC:
	iM = base.B2i32(uint32(bt) < uint32(bu))
	if uint32(bt) < uint32(bu) {
		q = cS
		r = cT
		s = cU
		t = cV
		u = cW
		d6 = bt
		ht = iM
		aY = cX
		v = cY
		f = cZ
		hu = c0
		w = c1
		x = c2
		cz = c3
		d7 = c4
		y = c5
		z = c6
		i = bu
		A = c7
		g = c8
		B = c9
		C = da
		D = db
		E = dc
		j = dd
		F = de
		k = df
		l = dg
		G = dh
		H = di
		goto as
	}
	iN = iM
	goto bD
bE:
	dj = fI
	goto bF
bG:
	m.StepsLeft = b - 1
	Fn7561(m, ay, dj)
	a = m.M
	b = m.StepsLeft
	rN = m.G1
	if rN == 1 {
		I = a1
		J = a2
		K = a3
		L = a4
		N = a5
		O = b6
		P = b7
		Q = bv
		R = a6
		S = dj
		T = b8
		U = a7
		V = ca
		W = cb
		X = ay
		Y = a8
		Z = cc
		aa = a9
		ab = cd
		ac = ba
		ad = bw
		ae = bb
		af = bc
		ag = ce
		ah = bx
		ai = cf
		aj = cg
		ak = by
		al = bd
		am = 12
		goto a
	}
	goto bH
bI:
	ch = dj
	goto bJ
bK:
	iP = rO
	goto bL
bM:
	rQ = m.G1
	if base.B2i32(rQ == 0)|base.B2i32(b9 == 13) != 0 {
		goto ed
	}
	fV = ch
ee:
	sw = m.G1
	if sw == 0 {
		do = a1
		dp = a2
		dq = a3
		dr = a4
		ds = a5
		fX = a6
		dt = a7
		du = a8
		dv = a9
		dw = ba
		dx = bb
		dy = bc
		fY = bd
		fZ = fV
		goto f
	}
	fW = fV
	goto bN
ed:
	fJ = 0
	rR = m.G1
	if rR == 2 {
		goto ef
	}
	fL = ay
	iQ = fJ
	fM = fJ
eg:
	rZ = m.G1
	if rZ == 2 {
		goto eh
	}
	dk = fJ
ei:
	r6 = m.G1
	if r6 == 0 {
		goto ej
	}
	dl = fL
	fN = iQ
ek:
	r8 = m.G1
	iR = 0
	if base.B2i32(r8 == iR)|base.B2i32(dk == iR) != 0 {
		goto el
	}
	cj = dl
em:
	sb = m.G1
	if sb != 0 {
		goto en
	}
	dm = base.B2i32(cj&1 == 0)
eo:
	sc = m.G1
	if sc == 0 {
		goto ep
	}
	fP = cj
eq:
	sd = m.G1
	if base.B2i32(sd == 0)|base.B2i32(dk == 1) != 0 {
		goto er
	}
es:
	sf = m.G1
	if sf == 0 {
		goto et
	}
	be = fP
eu:
	sg = m.G1
	if sg == 0 {
		goto ev
	}
ew:
	si = m.G1
	if base.B2i32(si == 0)|base.B2i32(dk == 2) != 0 {
		goto ex
	}
ey:
	sk = m.G1
	if sk == 0 {
		goto ez
	}
	fQ = be
t:
	sl = m.G1
	if sl == 0 {
		goto eA
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	sv = m.G1
	if sv == 1 {
		I = a1
		J = a2
		K = a3
		L = a4
		N = a5
		O = b6
		P = b7
		Q = bv
		R = a6
		S = ch
		T = b8
		U = a7
		V = ca
		W = cb
		X = ay
		Y = a8
		Z = cc
		aa = a9
		ab = cd
		ac = ba
		ad = bw
		ae = bb
		af = bc
		ag = ce
		ah = bx
		ai = cf
		aj = cg
		ak = by
		al = bd
		am = 13
		goto a
	}
	fV = iU
	goto ee
ef:
	rS = m.G2
	rT = m.G2
	rU = *(*int32)(unsafe.Add(a, uint32(rT)))
	*(*int32)(unsafe.Add(a, uint32(rS))) = rU - 12
	rV = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(rV)))
	rW = *(*int32)(unsafe.Add(a, uint32(fK)))
	rX = *(*int32)(unsafe.Add(a, uint32(fK)+8))
	rY = *(*int32)(unsafe.Add(a, uint32(fK)+4))
	fL = rW
	iQ = rY
	fM = rX
	goto eg
h:
	sm = m.G2
	sn = *(*int32)(unsafe.Add(a, uint32(sm)))
	*(*int32)(unsafe.Add(a, uint32(sn))) = fT
	so = m.G2
	sp = m.G2
	sq = *(*int32)(unsafe.Add(a, uint32(sp)))
	*(*int32)(unsafe.Add(a, uint32(so))) = sq + 4
	sr = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(sr)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fR
	*(*int32)(unsafe.Add(a, uint32(fU)+4)) = fN
	*(*int32)(unsafe.Add(a, uint32(fU)+8)) = fS
	ss = m.G2
	st = m.G2
	su = *(*int32)(unsafe.Add(a, uint32(st)))
	*(*int32)(unsafe.Add(a, uint32(ss))) = su + 12
	iU = 0
	goto u
eh:
	r0 = m.G2
	r1 = m.G2
	r2 = *(*int32)(unsafe.Add(a, uint32(r1)))
	*(*int32)(unsafe.Add(a, uint32(r0))) = r2 - 4
	r3 = m.G2
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)))
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)))
	dk = r5
	goto ei
ej:
	r7 = m.G0
	ci = r7 - 16
	m.G0 = ci
	*(*int32)(unsafe.Add(a, uint32(ci)+12)) = fL
	*(*int32)(unsafe.Add(a, uint32(ci)+8)) = 0
	dl = ci + 8 | 1
	fN = ci
	goto ek
el:
	iS = 1
	m.StepsLeft = b - 1
	r9 = Fn7513(m, 18691688, dl, iS)
	a = m.M
	b = m.StepsLeft
	sa = m.G1
	if sa == iS {
		fR = dl
		fS = fM
		fT = 0
		goto h
	}
	cj = r9
	goto em
en:
	dm = fM
	goto eo
ep:
	if dm != 0 {
		be = cj
		goto eu
	}
	fO = *(*int32)(unsafe.Add(a, uint32(cj&-2)))
	if fO&255 == 14 {
		fQ = fO
		goto t
	}
	fP = fO
	goto eq
er:
	m.StepsLeft = b - 1
	Fn4013(m, 16847113, 0)
	a = m.M
	b = m.StepsLeft
	iT = 1
	se = m.G1
	if se == iT {
		fR = fP
		fS = dm
		fT = iT
		goto h
	}
	goto es
et:
	base.Wasm_trap_unreachable()
	for {
	}
ev:
	if be == 0 {
		goto v
	}
	if be&2 != 0 {
		goto v
	}
	sh = *(*int32)(unsafe.Add(a, uint32(be)))
	if sh&31 == 20 {
		fQ = be
		goto t
	}
v:
	goto ew
ex:
	m.StepsLeft = b - 1
	Fn4013(m, 16847113, 0)
	a = m.M
	b = m.StepsLeft
	sj = m.G1
	if sj == 1 {
		fR = be
		fS = dm
		fT = 2
		goto h
	}
	goto ey
ez:
	base.Wasm_trap_unreachable()
	for {
	}
eA:
	m.G0 = fN + 16
	iU = fQ
	goto u
bO:
	iW = fW
	goto bP
bQ:
	iX = sx
	goto bR
bS:
	sz = m.G1
	if base.B2i32(sz == 0)|base.B2i32(b9 == 14) != 0 {
		goto eB
	}
	i2 = ay
eC:
	i3 = i2
	goto bT
eB:
	sA = m.G1
	if sA == 2 {
		goto eD
	}
	dn = ay
eE:
	sH = m.G1
	sI = m.G1
	if sI == 2 {
		goto eF
	}
	iY = 0
eG:
	if base.B2i32(sH == 0)|base.B2i32(iY == 0) != 0 {
		goto eH
	}
	iZ = dn
eI:
	sR = m.G1
	if sR == 0 {
		goto eJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	s2 = m.G1
	if s2 == 1 {
		I = a1
		J = a2
		K = a3
		L = a4
		N = a5
		O = b6
		P = b7
		Q = bv
		R = a6
		S = fW
		T = b8
		U = a7
		V = ca
		W = cb
		X = ay
		Y = a8
		Z = cc
		aa = a9
		ab = cd
		ac = ba
		ad = bw
		ae = bb
		af = bc
		ag = ce
		ah = bx
		ai = cf
		aj = cg
		ak = by
		al = bd
		am = 14
		goto a
	}
	i2 = i1
	goto eC
eD:
	sB = m.G2
	sC = m.G2
	sD = *(*int32)(unsafe.Add(a, uint32(sC)))
	*(*int32)(unsafe.Add(a, uint32(sB))) = sD - 4
	sE = m.G2
	sF = *(*int32)(unsafe.Add(a, uint32(sE)))
	sG = *(*int32)(unsafe.Add(a, uint32(sF)))
	dn = sG
	goto eE
eK:
	sS = m.G2
	sT = *(*int32)(unsafe.Add(a, uint32(sS)))
	*(*int32)(unsafe.Add(a, uint32(sT))) = 0
	sU = m.G2
	sV = m.G2
	sW = *(*int32)(unsafe.Add(a, uint32(sV)))
	i0 = 4
	*(*int32)(unsafe.Add(a, uint32(sU))) = sW + i0
	sX = m.G2
	sY = *(*int32)(unsafe.Add(a, uint32(sX)))
	*(*int32)(unsafe.Add(a, uint32(sY))) = dn
	sZ = m.G2
	s0 = m.G2
	s1 = *(*int32)(unsafe.Add(a, uint32(s0)))
	*(*int32)(unsafe.Add(a, uint32(sZ))) = s1 + i0
	i1 = 0
	goto w
eF:
	sJ = m.G2
	sK = m.G2
	sL = *(*int32)(unsafe.Add(a, uint32(sK)))
	*(*int32)(unsafe.Add(a, uint32(sJ))) = sL - 4
	sM = m.G2
	sN = *(*int32)(unsafe.Add(a, uint32(sM)))
	sO = *(*int32)(unsafe.Add(a, uint32(sN)))
	iY = sO
	goto eG
eH:
	m.StepsLeft = b - 1
	sP = Fn7526(m, dn)
	a = m.M
	b = m.StepsLeft
	sQ = m.G1
	if sQ == 1 {
		goto eK
	}
	iZ = sP
	goto eI
eJ:
	i1 = iZ
	goto w
K:
	i6 = *(*int32)(unsafe.Add(a, uint32(dz)+12))
	gq = dz
	jq = i6
	jr = f0
	js = f1
	jt = f2
	gr = f3
	gs = f4
	ju = f5
	gt = i6 + 1
	jv = f6
	jw = f7
	jx = f8
	jy = f9
	goto S
M:
	i8 = base.B2i32(15 < uint32(bz))
	if i8 != 0 {
		jc = 1
		aT = dA
		dJ = dB
		dK = dC
		cm = dD
		dL = dE
		dM = ck + jc
		dN = cl
		gm = i8
		gn = ga
		dO = bz
		dP = dF
		dQ = dG + jc
		dR = dH
		goto i
	}
	i9 = cl + 16
	ja = i9 + bz<<2
	*(*int32)(unsafe.Add(a, uint32(ja))) = ck
	jb = 1
	aT = dA
	dJ = dB
	dK = dC
	cm = dD
	dL = dE
	dM = ck + jb
	dN = cl
	gm = ja
	gn = i9
	dO = bz + jb
	dP = dF
	dQ = dG
	dR = dH
	goto i
O:
	je = int32(*(*uint8)(unsafe.Add(a, uint32(dI)+20)))
	jf = base.B2i32(je == 0)
	if je == 0 {
		dS = gb
		gu = dI
		gv = gc
		gw = gd
		gx = ge
		gy = gf
		gz = gg
		gA = jf
		gB = gh
		gC = gi
		gD = gj
		gE = gk
		gF = gl
		goto U
	}
	jg = jf
	goto P
Q:
	bA = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	bf = dM + 1
	jh = dP
eL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = bf
	ti = base.B2i32(uint32(bA) <= uint32(bf))
	if uint32(bA) <= uint32(bf) {
		goto eM
	}
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	ji = bf + 1
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(gp)+uint32(_consts[4]))))
	if jj == 0 {
		bf = ji
		jh = gp
		goto eL
	}
	jE = aT
	jF = dJ
	jG = dK
	jH = cm
	jI = dL
	jJ = ji
	jK = dN
	jL = jj
	jM = bA
	jN = dO
	jO = gp
	jP = dQ
	jQ = dR
	goto Y
eM:
	*(*int32)(unsafe.Add(a, uint32(aT)+296)) = cm - 1
	jk = bA - base.B2i32(uint32(bA) < uint32(bf))
	*(*int32)(unsafe.Add(a, uint32(aT)+300)) = jk
	jl = jk
	jm = 10
	jn = ti
	jo = bA
	jp = jh
	goto R
T:
	*(*int32)(unsafe.Add(a, uint32(gq)+12)) = gt
	m.G0 = gs + 80
	m.StepsLeft = b
	return gr
V:
	tl = m.G1
	if tl == 2 {
		goto eN
	}
	gG = 16816740
	gH = dS
eO:
	ts = m.G1
	tt = m.G1
	if tt == 2 {
		goto eP
	}
	jA = 0
eQ:
	if base.B2i32(ts == 0)|base.B2i32(jA == 0) != 0 {
		goto eR
	}
eS:
	tB = m.G1
	if tB == 0 {
		goto eT
	}
eU:
	jD = 1
	tL = m.G1
	if tL == jD {
		jR = dS
		jS = gu
		jT = gv
		jU = gw
		jV = gx
		jW = gy
		jX = gz
		jY = gA
		jZ = gB
		j0 = gC
		j1 = gD
		j2 = gE
		j3 = jD
		goto j
	}
	goto W
eN:
	tm = m.G2
	tn = m.G2
	to = *(*int32)(unsafe.Add(a, uint32(tn)))
	*(*int32)(unsafe.Add(a, uint32(tm))) = to - 8
	tp = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(tp)))
	tq = *(*int32)(unsafe.Add(a, uint32(jz)))
	tr = *(*int32)(unsafe.Add(a, uint32(jz)+4))
	gG = tq
	gH = tr
	goto eO
eV:
	tC = m.G2
	tD = *(*int32)(unsafe.Add(a, uint32(tC)))
	*(*int32)(unsafe.Add(a, uint32(tD))) = jB
	tE = m.G2
	tF = m.G2
	tG = *(*int32)(unsafe.Add(a, uint32(tF)))
	*(*int32)(unsafe.Add(a, uint32(tE))) = tG + 4
	tH = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(tH)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = gG
	*(*int32)(unsafe.Add(a, uint32(jC)+4)) = gH
	tI = m.G2
	tJ = m.G2
	tK = *(*int32)(unsafe.Add(a, uint32(tJ)))
	*(*int32)(unsafe.Add(a, uint32(tI))) = tK + 8
	goto eU
eP:
	tu = m.G2
	tv = m.G2
	tw = *(*int32)(unsafe.Add(a, uint32(tv)))
	*(*int32)(unsafe.Add(a, uint32(tu))) = tw - 4
	tx = m.G2
	ty = *(*int32)(unsafe.Add(a, uint32(tx)))
	tz = *(*int32)(unsafe.Add(a, uint32(ty)))
	jA = tz
	goto eQ
eR:
	jB = 0
	m.StepsLeft = b - 1
	Fn104(m, gG, gH, jB)
	a = m.M
	b = m.StepsLeft
	tA = m.G1
	if tA == 1 {
		goto eV
	}
	goto eS
eT:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	az = jE
	aA = jF
	aB = jG
	aC = jH
	bB = jI
	aD = jJ - 1
	p = jK
	g0 = jL
	aM = jM
	aE = jN
	aq = jO
	aF = jP
	aG = jQ
	goto D
}
func Fn713(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var q, dA, dB, dC, dD, dE, l, dF, dG, dH, dI, dJ, dK, dL, dM, dN int32
	var dO, dP, dQ, c, b, Q, h, aP, bN, bO, aQ, aR, aS, aT, aU, dR int32
	var dS, dT, dU, dV, dW, dX, J, dY, dZ, bP, d0, d, R, d1, bQ, d2 int32
	var bR, d3, d4, al, d5, d6, bS, bT, d7, p, bU, d8, bV, d9, bW, ea int32
	var eb, ec, bX, ed, bY, ee, bZ, am, A, an, r, S, s, ao, ap, ef int32
	var eg, b0, aV, eh, b1, aW, aX, t, K, ei, ej, b2, ek, aq, el, em int32
	var o, en, eo, b3, ep, eq, b4, er, aY, es, b5, aZ, T, U, ar, V int32
	var et, eu, ev, as, ew, B, b6, b7, b8, b9, ca, ex, ey, ez, cb, cc int32
	var a0, a1, eA, cd, a2, W, C, a3, X, D, eB, eC, eD, a4, eE, E int32
	var eF, ce, eG, eH, cf, a5, eI, cg, a6, at, a7, au, eJ, eK, eL, av int32
	var eM, eN, ch, ci, a8, a9, cj, ba, bb, eO, bc, eP, ck, cl, Y, cm int32
	var i, bd, H, g, eQ, cn, eR, co, cp, aw, cq, be, ax, cr, bf, bg int32
	var bh, ay, cs, az, aA, ct, F, eS, aB, eT, aC, eU, cu, aD, eV, bi int32
	var L, cv, cw, cx, cy, bj, cz, cA, cB, bk, cC, cD, eW, Z, N, eX int32
	var aE, eY, aF, eZ, cE, aG, e0, bl, O, cF, cG, cH, cI, bm, cJ, cK int32
	var cL, bn, cM, cN, e1, aa, aH, cO, bo, cP, cQ, ab, cR, e2, e3, e4 int32
	var cS, cT, cU, e5, cV, cW, cX, bp, bq, br, bs, bt, cY, bu, e6, bv int32
	var aI, bw, bx, by, bz, bA, e7, e8, cZ, c0, c1, c2, f, j, aJ, I int32
	var u, k, ac, e9, aK, c3, fa, c4, fb, bB, c5, fc, fd, fe, bC, bD int32
	var ff, c6, fg, c7, fh, fi, fj, fk, fl, fm, c8, fn, c9, fo, da, fp int32
	var db, fq, dc, dd, fr, de, df, dg, bE, bF, dh, fs, di, ft, fu, fv int32
	var fw, dj, fx, dk, dl, dm, dn, aL, aM, aN, bG, aO, fy, bH, bI, bJ int32
	var bK, bL, fz, do, dp, dq, G, v, w, x, y, fA, bM, fB, dr, z int32
	var fC, ad, ae, af, ag, ah, ai, aj, ak, fD, fE, fF, fG, fH, fI, n int32
	var fJ, fK, fL int32
	var P, fM, fN, ds, fO, fP, fQ, fR, dt, fS, fT, fU, du, fV, fW, dv int64
	var fX, fY, dw, fZ, dx, f0, dy, f1, dz, f2, f3, f4, f5, f6 int64
	q = 0
	dA = m.G1
	if dA == 2 {
		goto q
	}
	c = l0
	b = l1
	Q = l2
	h = l3
	aP = q
	bN = q
	bO = q
	aQ = q
	aR = q
	aS = q
	aT = q
	aU = q
r:
	dR = m.G1
	if dR == 2 {
		goto s
	}
	J = q
t:
	dY = m.G1
	if dY == 0 {
		goto u
	}
	d = bN
	R = bO
v:
	d1 = m.G1
	if R != 0 {
		goto w
	}
	bQ = 1
x:
	if bQ != 0 {
		goto y
	}
	bT = R
z:
	d7 = m.G1
	if d7 == 0 {
		goto A
	}
	A = aP
	an = bT
	r = aQ
	S = aR
	s = aS
	ao = aT
	ap = aU
B:
	ef = m.G1
	if ef == 0 {
		goto C
	}
	aW = A
	aX = an
	t = ao
	K = ap
D:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(J == 1) != 0 {
		goto E
	}
	aq = aX
F:
	el = m.G1
	if el == 0 {
		goto G
	}
	aZ = aW
	T = aq
	U = r
	ar = S
	V = K
H:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(J == 2) != 0 {
		goto I
	}
	as = aZ
J:
	ew = m.G1
	if ew == 0 {
		goto K
	}
	B = as
	b6 = T
	b7 = U
	b8 = ar
	b9 = t
	ca = V
L:
	ex = m.G1
	if ex == 0 {
		goto M
	}
	a2 = B
	W = b6
	C = b7
	a3 = b8
	X = b9
	D = ca
N:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(J == 3) != 0 {
		goto O
	}
	a4 = a2
P:
	eE = m.G1
	if eE == 0 {
		goto Q
	}
	a6 = a4
	at = W
	a7 = a3
	au = X
R:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(J == 4) != 0 {
		goto S
	}
	av = a6
T:
	eM = m.G1
	if eM == 0 {
		goto U
	}
	ch = av
V:
	ci = ch
	a8 = at
	a9 = C
	cj = a7
	ba = au
	bb = D
W:
	eO = m.G1
	if eO == 0 {
		goto X
	}
	ck = ci
	cl = cj
Y:
	Y = ck
	cm = a8
	i = a9
	bd = cl
	H = ba
	g = bb
Z:
	eQ = m.G1
	if eQ != 0 {
		goto aa
	}
	if i == 0 {
		goto ab
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if eR != 0 {
		goto ac
	}
	if i != 0 {
		goto ad
	}
ae:
	if g != 0 {
		bv = Y
		aI = g
		bw = i
		bx = bd
		by = s
		bz = H
		bA = g
		goto j
	}
	cV = 0
	cW = cV
	cX = cV
af:
	bp = Y
	bq = i
	br = cW
	bs = s
	bt = H
	cY = g
	bu = cX
ag:
	e6 = m.G1
	if e6 == 0 {
		goto ah
	}
	bv = bp
	aI = bu
	bw = bq
	bx = br
	by = bs
	bz = bt
	bA = cY
j:
	e7 = m.G1
	if e7 == 0 {
		goto ai
	}
	c0 = bx
	c1 = by
	c2 = bA
aj:
	f = bv
	j = aI
	aJ = bw
	I = c0
	u = c1
	k = bz
	ac = c2
h:
	e9 = m.G1
	if e9 == 0 {
		goto ak
	}
	dl = h
	dm = j
	dn = aJ
al:
	aL = dl
	aM = dm
	aN = dn
	bG = k
	aO = ac
k:
	fy = m.G1
	if fy == 0 {
		goto am
	}
	bH = aL
	bI = aM
	bJ = aN
	bK = bG
	bL = aO
l:
	fz = m.G1
	if fz == 0 {
		goto an
	}
	dp = bI
	dq = bJ
ao:
	G = bH
	v = dp
	w = dq
	x = bK
	y = bL
b:
	fA = m.G1
	if fA == 0 {
		goto ap
	}
aq:
	bM = G
m:
	fB = m.G1
	if fB != 0 {
		goto ar
	}
	dr = 0
as:
	z = dr
a:
	fC = m.G1
	if fC == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 48
	dE = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = *(*int32)(unsafe.Add(a, uint32(l)))
	dG = *(*int32)(unsafe.Add(a, uint32(l)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dI = *(*int32)(unsafe.Add(a, uint32(l)+16))
	dJ = *(*int32)(unsafe.Add(a, uint32(l)+20))
	dK = *(*int32)(unsafe.Add(a, uint32(l)+24))
	dL = *(*int32)(unsafe.Add(a, uint32(l)+28))
	dM = *(*int32)(unsafe.Add(a, uint32(l)+32))
	dN = *(*int32)(unsafe.Add(a, uint32(l)+36))
	dO = *(*int32)(unsafe.Add(a, uint32(l)+40))
	dP = *(*int32)(unsafe.Add(a, uint32(l)+44))
	dQ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c = dF
	b = dQ
	Q = dG
	h = dH
	aP = dI
	bN = dJ
	bO = dK
	aQ = dL
	aR = dM
	aS = dN
	aT = dO
	aU = dP
	goto r
c:
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = ak
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 4
	fI = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = ae
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = af
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = ag
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = ah
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = ai
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = aj
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 48
	m.StepsLeft = e
	return 0
s:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	J = dX
	goto t
u:
	dZ = m.G0
	bP = dZ + -64
	m.G0 = bP
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+156))
	d = bP
	R = d0
	goto v
w:
	bQ = d1
	goto x
y:
	d2 = m.G1
	bR = 0
	if base.B2i32(d2 == bR)|base.B2i32(J == bR) != 0 {
		goto au
	}
	al = R
av:
	d5 = m.G1
	if d5 == 0 {
		goto aw
	}
	bS = al
ax:
	bT = bS
	goto z
au:
	m.StepsLeft = e - 1
	d3 = Fn974(m, c)
	a = m.M
	e = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		ad = aP
		ae = R
		af = aQ
		ag = aR
		ah = aS
		ai = aT
		aj = aU
		ak = 0
		goto c
	}
	al = d3
	goto av
aw:
	d6 = base.B2i32(al == 0)
	if al == 0 {
		bM = h
		goto m
	}
	bS = d6
	goto ax
A:
	p = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if p == 0 {
		bM = h
		goto m
	}
	bU = *(*int32)(unsafe.Add(a, uint32(p)))
	if bU != 18 {
		bZ = *(*int32)(unsafe.Add(a, uint32(p)+24))
		*(*int32)(unsafe.Add(a, uint32(d)+24)) = bZ
		ds = *(*int64)(unsafe.Add(a, uint32(p)+16))
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = ds
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = ds
		*(*int32)(unsafe.Add(a, uint32(d)+40)) = bZ
		am = 0
		A = p
		an = am
		r = bU - 19
		S = am
		s = 1
		ao = am
		ap = am
		goto B
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+200))
	bV = d8 - 4
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = bV
	d9 = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = d9
	*(*int32)(unsafe.Add(a, uint32(b))) = 5
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bW
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = P
	ea = *(*int32)(unsafe.Add(a, uint32(p)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ea
	fM = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(p)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = fN
	eb = *(*int32)(unsafe.Add(a, uint32(p)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ec
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = bW
	bX = 1
	ed = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = ed + bX
	bY = *(*int32)(unsafe.Add(a, uint32(c)+144))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = bY + 40
	ee = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = base.B2i32(ee == 2)
	z = bX
	goto a
C:
	switch r {
	case 0:
	case 1:
		B = A
		b6 = an
		b7 = r
		b8 = S
		b9 = ao
		ca = ap
		goto L
	default:
		f = A
		j = an
		aJ = r
		I = S
		u = s
		k = ao
		ac = ap
		goto h
	}
	eg = *(*int32)(unsafe.Add(a, uint32(A)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(A)+36))
	fO = *(*int64)(unsafe.Add(a, uint32(A)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = A + 40
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = aV
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = aV
	eh = *(*int32)(unsafe.Add(a, uint32(c)+152))
	b1 = eh + 1
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = b1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = fO
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = b0
	aW = b1
	aX = b0
	t = eg
	K = aV
	goto D
E:
	m.StepsLeft = e - 1
	ej = Fn974(m, c)
	a = m.M
	e = m.StepsLeft
	b2 = 1
	ek = m.G1
	if ek == b2 {
		ad = aW
		ae = aX
		af = r
		ag = S
		ah = s
		ai = t
		aj = K
		ak = b2
		goto c
	}
	aq = ej
	goto F
G:
	em = base.B2i32(aq == 0)
	if aq == 0 {
		bH = h
		bI = em
		bJ = r
		bK = t
		bL = K
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+144))
	en = base.B2i32(o == 0)
	if o == 0 {
		bH = h
		bI = en
		bJ = r
		bK = t
		bL = K
		goto l
	}
	eo = *(*int32)(unsafe.Add(a, uint32(o)))
	if eo == 20 {
		ep = *(*int32)(unsafe.Add(a, uint32(o)+8))
		eq = *(*int32)(unsafe.Add(a, uint32(o)+4))
		b4 = *(*int32)(unsafe.Add(a, uint32(o)+36))
		fP = *(*int64)(unsafe.Add(a, uint32(o)+28))
		er = *(*int32)(unsafe.Add(a, uint32(o)+24))
		fQ = *(*int64)(unsafe.Add(a, uint32(o)+16))
		aY = 0
		*(*int32)(unsafe.Add(a, uint32(c)+128)) = aY
		*(*int32)(unsafe.Add(a, uint32(c)+144)) = o + 40
		*(*int32)(unsafe.Add(a, uint32(c)+156)) = aY
		es = *(*int32)(unsafe.Add(a, uint32(c)+152))
		b5 = es + 1
		*(*int32)(unsafe.Add(a, uint32(c)+152)) = b5
		*(*int64)(unsafe.Add(a, uint32(d))) = fQ
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = er
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = fP
		*(*int32)(unsafe.Add(a, uint32(d)+24)) = b4
		aZ = b5
		T = aY
		U = eq
		ar = b4
		V = ep
		goto H
	}
	b3 = 0
	bp = o
	bq = r
	br = b3
	bs = 1
	bt = t
	cY = K
	bu = b3
	goto ag
I:
	m.StepsLeft = e - 1
	eu = Fn974(m, c)
	a = m.M
	e = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		ad = aZ
		ae = T
		af = U
		ag = ar
		ah = s
		ai = t
		aj = V
		ak = 2
		goto c
	}
	as = eu
	goto J
K:
	if as != 0 {
		ci = as
		a8 = T
		a9 = U
		cj = ar
		ba = t
		bb = V
		goto W
	}
	G = h
	v = T
	w = U
	x = t
	y = V
	goto b
M:
	ey = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ez = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(B)+36))
	fR = *(*int64)(unsafe.Add(a, uint32(B)+28))
	cc = B + 16
	a0 = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	dt = *(*int64)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = B + 40
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = a1
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = a1
	eA = *(*int32)(unsafe.Add(a, uint32(c)+152))
	cd = eA + 1
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = cd
	*(*int64)(unsafe.Add(a, uint32(d))) = dt
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = dt
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = a0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = fR
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = cb
	a2 = cd
	W = a1
	C = ez
	a3 = cb
	X = a0
	D = ey
	goto N
O:
	m.StepsLeft = e - 1
	eC = Fn974(m, c)
	a = m.M
	e = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		ad = a2
		ae = W
		af = C
		ag = a3
		ah = s
		ai = X
		aj = D
		ak = 3
		goto c
	}
	a4 = eC
	goto P
Q:
	if a4 == 0 {
		aL = h
		aM = W
		aN = C
		bG = X
		aO = D
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+144))
	eF = base.B2i32(E == 0)
	if E == 0 {
		aL = h
		aM = W
		aN = C
		bG = X
		aO = D
		goto k
	}
	ce = *(*int32)(unsafe.Add(a, uint32(E)))
	eG = base.B2i32(ce != 19)
	if ce != 19 {
		Y = E
		cm = eG
		i = C
		bd = eF
		H = 0
		g = D
		goto Z
	}
	eH = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(E)+36))
	fS = *(*int64)(unsafe.Add(a, uint32(E)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = E + 40
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = a5
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = a5
	eI = *(*int32)(unsafe.Add(a, uint32(c)+152))
	cg = eI + 1
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = cg
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = fS
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = cf
	a6 = cg
	at = a5
	a7 = cf
	au = eH
	goto R
S:
	m.StepsLeft = e - 1
	eK = Fn974(m, c)
	a = m.M
	e = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		ad = a6
		ae = at
		af = C
		ag = a7
		ah = s
		ai = au
		aj = D
		ak = 4
		goto c
	}
	av = eK
	goto T
U:
	eN = base.B2i32(av == 0)
	if av == 0 {
		G = h
		v = at
		w = C
		x = au
		y = D
		goto b
	}
	ch = eN
	goto V
X:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+144))
	eP = base.B2i32(bc == 0)
	if bc == 0 {
		G = h
		v = a8
		w = a9
		x = ba
		y = bb
		goto b
	}
	ck = bc
	cl = eP
	goto Y
aa:
	cW = bd
	cX = cm
	goto af
ab:
	cn = 0
	f = Y
	j = cn
	aJ = i
	I = cn
	u = s
	k = H
	ac = g
	goto h
ac:
	co = *(*int32)(unsafe.Add(a, uint32(c)+220))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+228))
	if co != cp {
		goto ay
	}
az:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 16885435
	*(*int32)(unsafe.Add(a, uint32(c))) = 4
	fT = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = fT
	e2 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = e2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16880060
	fU = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = fU
	e3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e3
	G = h
	v = 0
	w = i
	x = H
	y = g
	goto b
aA:
	if N != 0 {
		goto aB
	}
aC:
	if aH != 0 {
		goto aD
	}
	cT = N
aE:
	cU = ab + cO
	e5 = 0
	*(*uint8)(unsafe.Add(a, uint32(cU))) = uint8(e5)
	if i != 0 {
		goto aF
	}
aG:
	if g != 0 {
		goto aH
	}
aI:
	bv = Y
	aI = ab
	bw = i
	bx = cU
	by = cT
	bz = H
	bA = g
	goto j
ay:
	aw = co
aJ:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	cq = *(*int32)(unsafe.Add(a, uint32(aw)))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	if ax == 0 {
		az = be
		aA = ax
		goto i
	}
	if be != ax {
		az = be
		aA = ax
		goto i
	}
	cr = 1
	bf = cq + cr
	bg = i + cr
aK:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	if ay == 0 {
		az = bh
		aA = ay
		goto i
	}
	cs = 1
	if bh == ay {
		bf = bf + cs
		bg = bg + cs
		goto aK
	}
	az = bh
	aA = ay
i:
	if aA-az == 0 {
		goto aL
	}
	cR = aw + 8
	if cp != cR {
		aw = cR
		goto aJ
	}
	goto az
aL:
	ct = aw + 4
	F = *(*int32)(unsafe.Add(a, uint32(ct)))
	if F&3 == 0 {
		L = F
		goto d
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if eS == 0 {
		goto aM
	}
	aB = F + 1
	if aB&3 == 0 {
		L = aB
		goto d
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if eT == 0 {
		Z = aB
		goto e
	}
	aC = F + 2
	if aC&3 == 0 {
		L = aC
		goto d
	}
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if eU == 0 {
		Z = aC
		goto e
	}
	cu = 3
	aD = F + cu
	if aD&cu == 0 {
		L = aD
		goto d
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if eV == 0 {
		Z = aD
		goto e
	}
	bi = F + 4
	if bi&3 != 0 {
		Z = bi
		goto e
	}
	L = bi
d:
	cv = L - 5
	cw = L - 4
aN:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	cx = 4
	cy = cv + cx
	bj = cw + cx
	cz = *(*int32)(unsafe.Add(a, uint32(bj)))
	cA = -2139062144
	if (16843008-cz|cz)&cA == cA {
		cv = cy
		cw = bj
		goto aN
	}
	cB = cy
	bk = bj
aO:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	cC = 1
	cD = cB + cC
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if eW != 0 {
		cB = cD
		bk = bk + cC
		goto aO
	}
	Z = cD
e:
	N = Z - F
aP:
	if g&3 == 0 {
		O = g
		goto f
	}
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if eX == 0 {
		goto aQ
	}
	aE = g + 1
	if aE&3 == 0 {
		O = aE
		goto f
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if eY == 0 {
		aa = aE
		goto g
	}
	aF = g + 2
	if aF&3 == 0 {
		O = aF
		goto f
	}
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if eZ == 0 {
		aa = aF
		goto g
	}
	cE = 3
	aG = g + cE
	if aG&cE == 0 {
		O = aG
		goto f
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if e0 == 0 {
		aa = aG
		goto g
	}
	bl = g + 4
	if bl&3 != 0 {
		aa = bl
		goto g
	}
	O = bl
f:
	cF = O - 5
	cG = O - 4
aR:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	cH = 4
	cI = cF + cH
	bm = cG + cH
	cJ = *(*int32)(unsafe.Add(a, uint32(bm)))
	cK = -2139062144
	if (16843008-cJ|cJ)&cK == cK {
		cF = cI
		cG = bm
		goto aR
	}
	cL = cI
	bn = bm
aS:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	cM = 1
	cN = cL + cM
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if e1 != 0 {
		cL = cN
		bn = bn + cM
		goto aS
	}
	aa = cN
g:
	aH = aa - g
aT:
	cO = N + aH
	bo = 1
	cP = cO + bo
	if uint32(cP) <= uint32(bo) {
		goto aU
	}
	cQ = cP
aV:
	m.StepsLeft = e - 1
	ab = Fn9848(m, cQ)
	a = m.M
	e = m.StepsLeft
	if ab != 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	G = h
	v = 0
	w = i
	x = H
	y = g
	goto b
aM:
	N = 0
	goto aP
aQ:
	aH = 0
	goto aT
aU:
	cQ = bo
	goto aV
aB:
	e4 = *(*int32)(unsafe.Add(a, uint32(ct)))
	base.MemoryCopy(m, ab, e4, N)
	goto aC
aD:
	cS = ab + N
	base.MemoryCopy(m, cS, g, aH)
	cT = cS
	goto aE
aF:
	m.StepsLeft = e - 1
	Fn9849(m, i)
	a = m.M
	e = m.StepsLeft
	goto aG
aH:
	m.StepsLeft = e - 1
	Fn9849(m, g)
	a = m.M
	e = m.StepsLeft
	goto aI
ad:
	m.StepsLeft = e - 1
	Fn9849(m, i)
	a = m.M
	e = m.StepsLeft
	goto ae
ah:
	f = bp
	j = bu
	aJ = bq
	I = br
	u = bs
	k = bt
	ac = 0
	goto h
ai:
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	cZ = 0
	c0 = 1
	c1 = base.B2i32(e8 == cZ)
	c2 = cZ
	goto aj
ak:
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if h == 0 {
		goto aW
	}
	if aK == 14 {
		c3 = *(*int32)(unsafe.Add(a, uint32(f)+36))
		du = *(*int64)(unsafe.Add(a, uint32(f)+28))
		*(*int32)(unsafe.Add(a, uint32(c)+204)) = 10
		*(*int32)(unsafe.Add(a, uint32(b))) = 7
		fV = *(*int64)(unsafe.Add(a, uint32(d)+32))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = fV
		fa = *(*int32)(unsafe.Add(a, uint32(d)+40))
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = fa
		*(*int64)(unsafe.Add(a, uint32(b)+44)) = du
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = c3
		c4 = 1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = c4
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
		*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
		*(*int32)(unsafe.Add(a, uint32(d)+24)) = c3
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = du
		z = c4
		goto a
	}
aW:
	switch aK - 10 {
	case 0:
		goto aX
	default:
	case 2:
		goto aY
	case 11:
		goto aZ
	}
	if Q == 0 {
		goto n
	}
	if aK != 7 {
		goto n
	}
	db = *(*int32)(unsafe.Add(a, uint32(f)+36))
	dy = *(*int64)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = 8
	*(*int32)(unsafe.Add(a, uint32(b))) = 7
	f1 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f1
	fq = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fq
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = dy
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = db
	dc = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = db
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = dy
	z = dc
	goto a
aY:
	da = *(*int32)(unsafe.Add(a, uint32(f)+36))
	dx = *(*int64)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = 19
	*(*int32)(unsafe.Add(a, uint32(b))) = 9
	f0 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f0
	fp = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fp
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = dx
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = da
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = dx
	z = 1
	goto a
aX:
	c9 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	dw = *(*int64)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = 14
	*(*int32)(unsafe.Add(a, uint32(b))) = 7
	fZ = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fZ
	fo = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = dw
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c9
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = c9
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = dw
	z = 1
	goto a
aZ:
	fb = *(*int32)(unsafe.Add(a, uint32(f)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = fb
	fW = *(*int64)(unsafe.Add(a, uint32(f)+28))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = fW
	bB = 1
	c5 = 0
	fc = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if (I^-1)&base.B2i32(fc == bB) != 0 {
		bC = c5
		bD = bB
		goto o
	}
	if I == 0 {
		goto p
	}
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if fd != 33 {
		goto p
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if fe == 0 {
		bC = c5
		bD = 1
		goto o
	}
p:
	bC = I ^ 1
	bD = 0
o:
	ff = *(*int32)(unsafe.Add(a, uint32(c)+200))
	c6 = ff - 4
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = c6
	fg = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = fg
	*(*int32)(unsafe.Add(a, uint32(b))) = 6
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c7
	dv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = dv
	fX = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fX
	fh = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fh
	fY = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = fY
	fi = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fi
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	fj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fk
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bD
	fl = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fl
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = c7
	fm = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = fm + 1
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+144))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = c8 + 40
	fn = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = base.B2i32(fn == 2)
	z = bB
	goto a
n:
	if Q == 0 {
		goto a0
	}
	if aK == 8 {
		dd = *(*int32)(unsafe.Add(a, uint32(f)+36))
		dz = *(*int64)(unsafe.Add(a, uint32(f)+28))
		*(*int32)(unsafe.Add(a, uint32(c)+204)) = 11
		*(*int32)(unsafe.Add(a, uint32(b))) = 9
		f2 = *(*int64)(unsafe.Add(a, uint32(d)+32))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = f2
		fr = *(*int32)(unsafe.Add(a, uint32(d)+40))
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = fr
		*(*int64)(unsafe.Add(a, uint32(b)+44)) = dz
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = dd
		de = 1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = de
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
		*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
		*(*int32)(unsafe.Add(a, uint32(d)+24)) = dd
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = dz
		z = de
		goto a
	}
a0:
	df = 0
	dg = base.B2i32(k == df) & (I ^ -1)
	if dg == df {
		goto a1
	}
	fw = *(*int32)(unsafe.Add(a, uint32(f)+24))
	f5 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	if Q != 0 {
		goto a2
	}
	dj = 16885345
a3:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dj
	*(*int32)(unsafe.Add(a, uint32(c))) = 4
	f6 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f6
	fx = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = fx
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16789976
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f5
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = fw
	dk = 0
	dl = dg
	dm = dk
	dn = dk
	goto al
a1:
	bE = 1
	m.StepsLeft = e - 1
	bF = Fn9848(m, bE)
	a = m.M
	e = m.StepsLeft
	if bF != 0 {
		dh = 0
		*(*uint8)(unsafe.Add(a, uint32(bF))) = uint8(dh)
		fs = *(*int32)(unsafe.Add(a, uint32(c)+200))
		di = fs - 4
		*(*int32)(unsafe.Add(a, uint32(c)+200)) = di
		ft = *(*int32)(unsafe.Add(a, uint32(di)))
		*(*int32)(unsafe.Add(a, uint32(c)+204)) = ft
		*(*int32)(unsafe.Add(a, uint32(b))) = 6
		f3 = *(*int64)(unsafe.Add(a, uint32(d)+32))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = f3
		fu = *(*int32)(unsafe.Add(a, uint32(d)+40))
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = fu
		f4 = *(*int64)(unsafe.Add(a, uint32(d)+16))
		*(*int64)(unsafe.Add(a, uint32(b)+44)) = f4
		fv = *(*int32)(unsafe.Add(a, uint32(d)+24))
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = fv
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = 4294967296
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = dh
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = bF
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
		z = bE
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	G = bE
	v = j
	w = 0
	x = k
	y = ac
	goto b
a2:
	dj = 16885392
	goto a3
am:
	G = aL
	v = aM
	w = aN
	x = 0
	y = aO
	goto b
an:
	do = 0
	dp = do
	dq = do
	goto ao
ap:
	if x != 0 {
		goto a4
	}
a5:
	if w != 0 {
		goto a6
	}
a7:
	if y != 0 {
		goto a8
	}
a9:
	if v != 0 {
		goto ba
	}
bb:
	goto aq
a4:
	m.StepsLeft = e - 1
	Fn9849(m, x)
	a = m.M
	e = m.StepsLeft
	goto a5
a6:
	m.StepsLeft = e - 1
	Fn9849(m, w)
	a = m.M
	e = m.StepsLeft
	goto a7
a8:
	m.StepsLeft = e - 1
	Fn9849(m, y)
	a = m.M
	e = m.StepsLeft
	goto a9
ba:
	m.StepsLeft = e - 1
	Fn9849(m, v)
	a = m.M
	e = m.StepsLeft
	goto bb
ar:
	dr = bM
	goto as
at:
	m.G0 = d - -64
	m.StepsLeft = e
	return z
}
func Fn741(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, i1, i2, i3, i4, i5, N, i6, i7, i8, i9, ja, jb, jc, jd, je int32
	var jf, jg, jh, ji, jj, jk, g, fs, ft, a1, a2, J, a3, a4, fu, a5 int32
	var aA, P, K, T, a6, jl, jm, jn, jo, jp, jq, jr, h, js, jt, fv int32
	var fw, ci, c, e, ju, fx, fy, jv, jw, jx, jy, fz, fA, dM, an, aq int32
	var d, f, i, jz, a7, fB, dN, dO, dP, jA, fC, jB, jC, fD, U, jD int32
	var fE, jE, a8, jF, fF, a9, jG, jH, fG, cj, dQ, j, jI, fH, fI, fJ int32
	var jJ, ba, ar, bb, jK, jL, jM, fK, jN, fL, dR, jO, ck, jP, jQ, jR int32
	var jS, fM, dS, jT, fN, bc, bd, jU, cl, jV, dT, fO, be, fP, fQ, fR int32
	var jW, fS, fT, dU, cm, k, n, jX, jY, jZ, cn, j0, fU, fV, fW, fX int32
	var F, fY, fZ, G, o, f0, I, j1, aB, f1, j2, j3, f2, Q, aC, j4 int32
	var j5, f3, j6, f4, j7, j8, f5, j9, co, as, ka, dV, kb, kc, kd, ke int32
	var kf, f6, kg, kh, cp, f7, ki, kj, kk, kl, km, kn, ko, f8, kp, f9 int32
	var at, ga, kq, kr, ks, gb, kt, ku, dW, kv, gc, kw, kx, ky, kz, kA int32
	var kB, kC, gd, kD, kE, kF, ge, kG, gf, kH, cq, kI, dX, kJ, kK, kL int32
	var kM, kN, gg, kO, kP, cr, gh, kQ, kR, kS, kT, kU, kV, kW, gi, kX int32
	var gj, au, gk, kY, kZ, k0, gl, k1, k2, dY, k3, gm, k4, k5, k6, k7 int32
	var k8, k9, la, gn, lb, lc, ld, gp, le, gq, lf, lg, cs, lh, gr, li int32
	var lj, lk, ll, lm, dZ, ln, lo, lp, aD, d0, d1, lq, lr, ls, lt, lu int32
	var lv, lw, d2, lx, ly, lz, gs, gt, d3, gu, gv, d4, lA, gw, lB, lC int32
	var d5, lD, lE, d6, lF, lG, gx, lH, gy, lI, gz, gA, lJ, lK, lL, lM int32
	var lN, lO, d7, lP, lQ, lR, gB, lS, d8, lT, lU, ct, lV, gC, lW, lX int32
	var lY, lZ, l1, d9, l2, l3, l4, aE, ea, eb, l5, l6, l7, l8, l9, ma int32
	var mb, ec, mc, md, me, gD, gE, ed, gF, gG, ee, mf, gH, mg, mh, ef int32
	var mi, mj, eg, mk, ml, gI, mm, gJ, mn, gK, gL, mo, mp, mq, mr, ms int32
	var mt, eh, mu, mv, mw, gM, mx, ei, my, cu, mz, cv, mA, mB, mC, mD int32
	var mE, ej, mF, mG, mH, bf, gN, gO, mI, mJ, mK, mL, mM, mN, mO, bg int32
	var mP, mQ, gP, gQ, av, gR, bh, mR, mS, mT, gS, mU, mV, ek, mW, cw int32
	var mX, bi, mY, mZ, gT, m0, cx, m1, gU, m2, cy, m3, m4, m5, el, m6 int32
	var em, m7, m8, m9, cz, cA, cB, na, nb, nc, nd, ne, nf, en, ng, nh int32
	var ni, gV, nj, eo, nk, cC, cD, nl, cE, nm, nn, no, np, nq, ep, nr int32
	var ns, nt, bj, gW, gX, nu, nv, nw, nx, ny, nz, nA, bk, nB, nC, gY int32
	var gZ, aw, g0, bl, nD, nE, nF, g1, nG, nH, eq, nI, cF, nJ, bm, nK int32
	var nL, g2, nM, cG, nN, g3, nO, cH, nP, nQ, nR, er, nS, es, nT, nU int32
	var nV, cI, cJ, cK, nW, nX, nY, nZ, n0, n1, et, n2, n3, n4, g4, n5 int32
	var cL, n6, g5, g6, cM, g7, g8, g9, ha, hb, bn, R, bo, ae, bp, af int32
	var ag, ah, n7, hc, n8, hd, he, n9, aF, ax, H, ay, oa, ob, oc, od int32
	var oe, of, aG, og, oh, oi, oj, ok, ol, aH, eu, aI, hf, hg, cN, om int32
	var on, oo, op, oq, or, os, bq, ot, ou, cO, hh, cP, br, ov, hi, bs int32
	var ev, ow, ew, ex, X, hj, aJ, cQ, V, cR, W, hk, ey, S, L, ox int32
	var cS, oy, cT, oz, hl, cU, oA, ez, aK, hm, hn, ho, hp, eA, hq, hr int32
	var hs, eB, ht, hu, oB, bt, eC, eD, Y, hv, Z, oC, hw, oD, eE, hx int32
	var hy, ai, hz, aj, bu, hA, hB, hC, hD, hE, hF, hG, hH, hI, oE, hJ int32
	var hK, aL, aM, aa, eF, oF, cV, oG, cW, oH, hL, cX, oI, eG, aN, hM int32
	var hN, hO, hP, eH, hQ, hR, hS, eI, hT, hU, oJ, bv, eJ, eK, ab, hV int32
	var ac, oK, hW, oL, eL, hX, hY, ak, hZ, al, bw, h0, h1, h2, h3, h4 int32
	var h5, h6, h7, h8, oM, h9, ia, aO, aP, ad, eM, oN, eN, ao, oO, eO int32
	var am, eP, eQ, eR, ib, cY, cZ, eS, ic, id, ie, ig, ih, ii, ij, oP int32
	var ik, il, oQ, oR, oS, oT, oU, oV, oW, im, oX, oY, oZ, o0, o1, o2 int32
	var o3, in, o4, o5, aQ, eT, o6, io, o7, o8, o9, pa, pb, pc, pd, pe int32
	var ip, pf, pg, ph, pi, pj, pk, pl, eU, eV, pm, iq, pn, po, pp, pq int32
	var pr, ps, pt, ir, pu, pv, pw, px, py, pz, pA, is, pB, pC, aR, eW int32
	var pD, it, pE, pF, pG, pH, pI, pJ, pK, pL, iu, pM, pN, pO, pP, pQ int32
	var iv, pR, pS, eX, eY, eZ, e0, e1, pT, iw, pU, pV, pW, pX, pY, pZ int32
	var p0, ix, p1, p2, p3, p4, p5, p6, p7, iy, p8, p9, aS, e2, qa, iz int32
	var qb, qc, qd, qe, qf, qg, qh, qi, iA, qj, qk, ql, qm, qn, qo, qp int32
	var e3, e4, e5, e6, e7, qq, iB, qr, qs, qt, qu, qv, qw, qx, iC, qy int32
	var qz, qA, qB, qC, qD, qE, iD, qF, qG, aT, e8, qH, iE, qI, qJ, qK int32
	var qL, qM, qN, qO, qP, iF, qQ, qR, qS, qT, qU, qV, qW, c0, c1, c2 int32
	var c3, c4, qX, iG, az, ap, aU, aV, aW, qY, bx, iH, iI, e9, iJ, c5 int32
	var qZ, c6, c7, c8, c9, da, db, q0, q1, q2, q3, q4, q5, aX, q6, q7 int32
	var q8, iK, q9, dc, ra, rb, dd, rc, rd, re, de, rf, rg, by, bz, bA int32
	var bB, bC, bD, bE, bF, bG, aY, bH, bI, bJ, bK, bL, bM, rh, ri, rj int32
	var bN, bO, bP, bQ, bR, bS, bT, aZ, bU, bV, bW, bX, bY, bZ, b0, b1 int32
	var rk, rl, rm, df, dg, dh, di, dj, dk, dl, dm, b2, dn, do, dp, dq int32
	var dr, ds, dt, rn, ro, rp, b3, a0, b4, b5, b6, b7, b8, b9, ca, cb int32
	var cc, cd, ce, cf, cg, ch, rq, rr, rs, fa, du, dv, dw, dx, dy, dz int32
	var dA, dB, dC, dD, dE, dF, dG, dH, dI, rt, ru, dJ, rv, rw, rx, iL int32
	var fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, ry int32
	var rz, dK, rA, rB, rC, iM, iN, dL, iO, iP, iQ, iR, iS, iT, iU, iV int32
	var fq, iW, iX, iY, iZ, rD, rE, rF, fr, rG, rH, rI, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, rJ, rK, rL, rM int32
	var rN, rO, O, rP, rQ, rR int32
	var rS, i0 int64
	_, _, _, _, _, _, _, _ = oC, oD, oK, oL, o7, pE, qb, qI
	l = 0
	i1 = m.G1
	if i1 == 2 {
		goto Q
	}
	g = l0
	fs = l
	ft = l
	a1 = l
	a2 = l
	J = l
	a3 = l
	a4 = l
	fu = l
	a5 = l
	aA = l
	P = l
	K = l
	T = l
	a6 = l
R:
	jl = m.G1
	if jl == 2 {
		goto S
	}
	h = l
T:
	js = m.G1
	if js == 0 {
		goto U
	}
	ci = fs
	c = ft
	e = fu
V:
	ju = m.G1
	if ju == 0 {
		goto W
	}
	dM = ci
	an = a1
	aq = a2
	d = a3
	f = a4
	i = a6
X:
	jz = m.G1
	if jz == 0 {
		goto Y
	}
	dO = dM
	dP = a5
Z:
	jA = m.G1
	fC = 0
	if base.B2i32(jA == fC)|base.B2i32(h == fC) != 0 {
		goto aa
	}
ab:
	jC = m.G1
	if jC == 0 {
		goto ac
	}
	fD = dO
	U = dP
ad:
	jD = m.G1
	if jD == 0 {
		goto ae
	}
	cj = fD
	dQ = aq
	j = aA
af:
	jI = m.G1
	if jI == 0 {
		goto ag
	}
	ba = cj
	ar = an
	bb = dQ
ah:
	jK = m.G1
	if jK|bb != 0 {
		goto ai
	}
	dR = ba >> 1
aj:
	jO = m.G1
	if jO == 0 {
		goto ak
	}
	ck = dR
al:
	jP = m.G1
	if jP|ck != 0 {
		goto am
	}
	dS = ar >> 1
an:
	jT = m.G1
	if jT == 0 {
		goto ao
	}
ap:
	fN = dS
	bc = ar
	bd = bb
aq:
	jU = m.G1
	if jU != 0 {
		goto ar
	}
	cl = f & -3
as:
	jV = m.G1
	if jV == 0 {
		goto at
	}
	dU = cl
	cm = bd
	k = P
	n = T
au:
	jX = m.G1
	if base.B2i32(jX == 0)|base.B2i32(h == 3) != 0 {
		goto av
	}
	cn = bc
aw:
	j0 = m.G1
	if j0 == 0 {
		goto ax
	}
	fW = dU
	fX = cm
	F = U
	fY = K
ay:
	fZ = fW
	G = cn
	o = fX
	f0 = J
	I = fY
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j1 = m.G1
	if j1 == 0 {
		goto aA
	}
	co = fZ
	as = f0
aB:
	ka = m.G1
	if base.B2i32(ka == 0)|base.B2i32(h == 4) != 0 {
		goto aC
	}
	gf = co
aD:
	kH = m.G1
	if kH != 0 {
		goto aE
	}
	cq = c + 12
aF:
	kI = m.G1
	if base.B2i32(kI == 0)|base.B2i32(h == 5) != 0 {
		goto aG
	}
	gq = cq
aH:
	lf = m.G1
	if lf == 0 {
		goto aI
	}
	cs = gq
aJ:
	lh = m.G1
	if base.B2i32(lh == 0)|base.B2i32(h == 6) != 0 {
		goto aK
	}
	d8 = cs
aL:
	lT = m.G1
	if lT == 0 {
		goto aM
	}
	ct = d8
aN:
	lV = m.G1
	if base.B2i32(lV == 0)|base.B2i32(h == 7) != 0 {
		goto aO
	}
	ei = ct
aP:
	my = m.G1
	if my == 0 {
		goto aQ
	}
	cu = ei
aR:
	mz = m.G1
	if base.B2i32(mz == 0)|base.B2i32(h == 8) != 0 {
		goto aS
	}
	eo = cu
aT:
	nk = m.G1
	if nk == 0 {
		goto aU
	}
	cC = eo
	cD = as
aV:
	nl = m.G1
	if base.B2i32(nl == 0)|base.B2i32(h == 9) != 0 {
		goto aW
	}
	cL = cD
aX:
	n6 = m.G1
	if n6 == 0 {
		goto aY
	}
	g8 = cC
	g9 = G
	ha = o
	hb = I
aZ:
	bn = g8
	R = g9
	bo = ha
	ae = cL
	bp = F
	af = k
	ag = hb
	ah = n
f:
	n7 = m.G1
	if n7 == 0 {
		goto a0
	}
	aF = g
	ax = bn
	H = bo
	ay = bp
a1:
	oa = m.G1
	if base.B2i32(oa == 0)|base.B2i32(h == 10) != 0 {
		goto a2
	}
	dc = aF
a3:
	ra = m.G1
	if ra == 0 {
		goto a4
	}
	dd = dc
a5:
	rc = m.G1
	if base.B2i32(rc == 0)|base.B2i32(h == 11) != 0 {
		goto a6
	}
	de = dd
a7:
	rf = m.G1
	if rf == 0 {
		goto a8
	}
	by = de
	bz = ax
	bA = c
	bB = h
	bC = R
	bD = H
	bE = ae
	bF = d
	bG = f
	aY = e
	bH = ay
	bI = j
	bJ = af
	bK = ag
	bL = ah
	bM = i
o:
	rh = m.G1
	if base.B2i32(rh == 0)|base.B2i32(bB == 12) != 0 {
		goto a9
	}
ba:
	rj = m.G1
	if rj == 0 {
		goto bb
	}
	bN = by
	bO = bz
	bP = bA
	bQ = bB
	bR = bC
	bS = bD
	bT = bE
	aZ = bF
	bU = bG
	bV = aY
	bW = bH
	bX = bI
	bY = bJ
	bZ = bK
	b0 = bL
	b1 = bM
p:
	rk = m.G1
	if base.B2i32(rk == 0)|base.B2i32(bQ == 13) != 0 {
		goto bc
	}
bd:
	rm = m.G1
	if rm == 0 {
		goto be
	}
	df = bN
	dg = bO
	dh = bP
	di = bQ
	dj = bR
	dk = bS
	dl = bT
	dm = aZ
	b2 = bU
	dn = bV
	do = bW
	dp = bX
	dq = bY
	dr = bZ
	ds = b0
	dt = b1
v:
	rn = m.G1
	if base.B2i32(rn == 0)|base.B2i32(di == 14) != 0 {
		goto bf
	}
bg:
	rp = m.G1
	if rp == 0 {
		goto bh
	}
	b3 = df
	a0 = dg
	b4 = dh
	b5 = di
	b6 = dj
	b7 = dk
	b8 = dl
	b9 = dm
	ca = b2
	cb = dn
	cc = do
	cd = dp
	ce = dq
	cf = dr
	cg = ds
	ch = dt
q:
	rq = m.G1
	if base.B2i32(rq == 0)|base.B2i32(b5 == 15) != 0 {
		goto bi
	}
bj:
	rs = m.G1
	if rs == 0 {
		goto bk
	}
	fa = b3
	du = a0
	dv = b4
	dw = b5
	dx = b6
	dy = b7
	dz = b8
	dA = b9
	dB = ca
	dC = cb
	dD = cc
	dE = cd
	dF = ce
	dG = cf
	dH = cg
	dI = ch
w:
	rt = m.G1
	if rt == 0 {
		goto bl
	}
	dJ = fa
bm:
	rv = m.G1
	if base.B2i32(rv == 0)|base.B2i32(dw == 16) != 0 {
		goto bn
	}
bo:
	rx = m.G1
	if rx == 0 {
		goto bp
	}
	iL = dJ
	fb = du
	fc = dv
	fd = dw
	fe = dx
	ff = dy
	fg = dz
	fh = dA
	fi = dB
	fj = dC
	fk = dD
	fl = dE
	fm = dF
	fn = dG
	fo = dH
	fp = dI
bq:
	ry = m.G1
	if ry == 0 {
		goto br
	}
	dK = iL
bs:
	rA = m.G1
	if base.B2i32(rA == 0)|base.B2i32(fd == 17) != 0 {
		goto bt
	}
bu:
	rC = m.G1
	if rC == 0 {
		goto bv
	}
	iM = dK
	iN = fb
	dL = fc
	iO = fd
	iP = fe
	iQ = ff
	iR = fg
	iS = fh
	iT = fi
	iU = fj
	iV = fk
	fq = fl
	iW = fm
	iX = fn
	iY = fo
	iZ = fp
bw:
	rD = m.G1
	if rD == 0 {
		goto bx
	}
	fr = iM
by:
	rG = m.G1
	if base.B2i32(rG == 0)|base.B2i32(iO == 18) != 0 {
		goto bz
	}
bA:
	rI = m.G1
	if rI == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 - 60
	i5 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(i5)))
	i6 = *(*int32)(unsafe.Add(a, uint32(N)))
	i7 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	i8 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	i9 = *(*int32)(unsafe.Add(a, uint32(N)+16))
	ja = *(*int32)(unsafe.Add(a, uint32(N)+20))
	jb = *(*int32)(unsafe.Add(a, uint32(N)+24))
	jc = *(*int32)(unsafe.Add(a, uint32(N)+28))
	jd = *(*int32)(unsafe.Add(a, uint32(N)+32))
	je = *(*int32)(unsafe.Add(a, uint32(N)+36))
	jf = *(*int32)(unsafe.Add(a, uint32(N)+40))
	jg = *(*int32)(unsafe.Add(a, uint32(N)+44))
	jh = *(*int32)(unsafe.Add(a, uint32(N)+48))
	ji = *(*int32)(unsafe.Add(a, uint32(N)+52))
	jj = *(*int32)(unsafe.Add(a, uint32(N)+56))
	jk = *(*int32)(unsafe.Add(a, uint32(N)+4))
	g = i6
	fs = jk
	ft = i7
	a1 = i8
	a2 = i9
	J = jb
	a3 = ja
	a4 = jc
	fu = jd
	a5 = je
	aA = jf
	P = jg
	K = jh
	T = ji
	a6 = jj
	goto R
a:
	rJ = m.G2
	rK = *(*int32)(unsafe.Add(a, uint32(rJ)))
	*(*int32)(unsafe.Add(a, uint32(rK))) = E
	rL = m.G2
	rM = m.G2
	rN = *(*int32)(unsafe.Add(a, uint32(rM)))
	*(*int32)(unsafe.Add(a, uint32(rL))) = rN + 4
	rO = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(rO)))
	*(*int32)(unsafe.Add(a, uint32(O))) = p
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(O)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(O)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(O)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(O)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(O)+40)) = z
	*(*int32)(unsafe.Add(a, uint32(O)+44)) = A
	*(*int32)(unsafe.Add(a, uint32(O)+48)) = B
	*(*int32)(unsafe.Add(a, uint32(O)+52)) = C
	*(*int32)(unsafe.Add(a, uint32(O)+56)) = D
	rP = m.G2
	rQ = m.G2
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)))
	*(*int32)(unsafe.Add(a, uint32(rP))) = rR + 60
	m.StepsLeft = b
	return 0
S:
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo - 4
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	h = jr
	goto T
U:
	jt = m.G0
	fv = jt - 80
	m.G0 = fv
	fw = *(*int32)(unsafe.Add(a, uint32(g)))
	ci = base.B2i32(fw == 0)
	c = fv
	e = fw
	goto V
W:
	if ci != 0 {
		by = g
		bz = ci
		bA = c
		bB = h
		bC = a1
		bD = a2
		bE = J
		bF = a3
		bG = a4
		aY = e
		bH = a5
		bI = aA
		bJ = P
		bK = K
		bL = T
		bM = a6
		goto o
	}
	fx = e & 3
	if fx != 0 {
		by = g
		bz = fx
		bA = c
		bB = h
		bC = a1
		bD = a2
		bE = J
		bF = a3
		bG = a4
		aY = e
		bH = a5
		bI = aA
		bJ = P
		bK = K
		bL = T
		bM = a6
		goto o
	}
	fy = *(*int32)(unsafe.Add(a, uint32(e)))
	jv = base.B2i32(fy&31 != 12)
	if fy&31 != 12 {
		by = g
		bz = jv
		bA = c
		bB = h
		bC = a1
		bD = a2
		bE = J
		bF = a3
		bG = a4
		aY = e
		bH = a5
		bI = aA
		bJ = P
		bK = K
		bL = T
		bM = a6
		goto o
	}
	jw = *(*int32)(unsafe.Add(a, uint32(g)+12))
	jx = *(*int32)(unsafe.Add(a, uint32(g)+8))
	jy = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fA = fz & -2
	dM = fA
	an = fz
	aq = fA
	d = jy
	f = jx
	i = jw
	goto X
Y:
	a7 = dM
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fB = base.B2i32(a7 == 17218296)
	if a7 == 17218296 {
		fD = a7
		U = fB
		goto ad
	}
	dN = *(*int32)(unsafe.Add(a, uint32(a7)+52))
	if dN != 0 {
		a7 = dN
		goto bC
	}
	dO = dN
	dP = fB
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn4019(m, aq, 17218296)
	a = m.M
	b = m.StepsLeft
	jB = m.G1
	if jB == 1 {
		p = g
		q = dO
		r = c
		s = an
		t = aq
		u = J
		v = d
		w = f
		x = e
		y = dP
		z = aA
		A = P
		B = K
		C = T
		D = i
		E = 0
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	fE = e + 20
	if an&1 == 0 {
		goto bD
	}
	a8 = fE
bE:
	jF = base.B2i32(d == 0)
	if d == 0 {
		bN = g
		bO = jF
		bP = c
		bQ = h
		bR = an
		bS = aq
		bT = J
		aZ = d
		bU = f
		bV = e
		bW = U
		bX = a8
		bY = P
		bZ = K
		b0 = T
		b1 = i
		goto p
	}
	fF = d & 3
	if fF != 0 {
		bN = g
		bO = fF
		bP = c
		bQ = h
		bR = an
		bS = aq
		bT = J
		aZ = d
		bU = f
		bV = e
		bW = U
		bX = a8
		bY = P
		bZ = K
		b0 = T
		b1 = i
		goto p
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a9&31 != 7 {
		bN = g
		bO = a9
		bP = c
		bQ = h
		bR = an
		bS = aq
		bT = J
		aZ = d
		bU = f
		bV = e
		bW = U
		bX = a8
		bY = P
		bZ = K
		b0 = T
		b1 = i
		goto p
	}
	jG = base.B2i32(a9&8192 == 0)
	if a9&8192 == 0 {
		goto bF
	}
	fG = int32(uint32(a9)>>15) & 127
bG:
	cj = base.B2i32(fG <= 0)
	dQ = jG
	j = a8
	goto af
bD:
	jE = *(*int32)(unsafe.Add(a, uint32(fE)))
	a8 = jE
	goto bE
bF:
	jH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fG = jH
	goto bG
ag:
	if cj != 0 {
		fN = cj
		bc = an
		bd = dQ
		goto aq
	}
	fH = 0
	m.StepsLeft = b - 1
	fI = Fn3087(m, d, fH)
	a = m.M
	b = m.StepsLeft
	fJ = 1
	m.StepsLeft = b - 1
	jJ = Fn3087(m, d, fJ)
	a = m.M
	b = m.StepsLeft
	ba = fI
	ar = jJ
	bb = base.B2i32(fI&fJ == fH)
	goto ah
ai:
	jL = m.G1
	if base.B2i32(jL == 0)|base.B2i32(h == 1) != 0 {
		goto bH
	}
	fL = ba
bI:
	dR = fL
	goto aj
bH:
	m.StepsLeft = b - 1
	jM = Fn5901(m, ba)
	a = m.M
	b = m.StepsLeft
	fK = 1
	jN = m.G1
	if jN == fK {
		p = g
		q = ba
		r = c
		s = ar
		t = bb
		u = J
		v = d
		w = f
		x = e
		y = U
		z = j
		A = P
		B = K
		C = T
		D = i
		E = fK
		goto a
	}
	fL = jM
	goto bI
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dR
	ck = base.B2i32(ar&1 == 0)
	goto al
am:
	jQ = m.G1
	if base.B2i32(jQ == 0)|base.B2i32(h == 2) != 0 {
		goto bJ
	}
	fM = ck
bK:
	dS = fM
	goto an
bJ:
	m.StepsLeft = b - 1
	jR = Fn5901(m, ar)
	a = m.M
	b = m.StepsLeft
	jS = m.G1
	if jS == 1 {
		p = g
		q = ck
		r = c
		s = ar
		t = bb
		u = J
		v = d
		w = f
		x = e
		y = U
		z = j
		A = P
		B = K
		C = T
		D = i
		E = 2
		goto a
	}
	fM = jR
	goto bK
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dS
	goto ap
ar:
	cl = fN
	goto as
at:
	if cl == 0 {
		goto bL
	}
	dT = *(*int32)(unsafe.Add(a, _consts[5]))
	fO = f & 3
	if fO != 0 {
		df = g
		dg = fO
		dh = c
		di = h
		dj = bc
		dk = bd
		dl = J
		dm = d
		b2 = f
		dn = e
		do = U
		dp = j
		dq = P
		dr = K
		ds = dT
		dt = i
		goto v
	}
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	if be&31 != 7 {
		df = g
		dg = be
		dh = c
		di = h
		dj = bc
		dk = bd
		dl = J
		dm = d
		b2 = f
		dn = e
		do = U
		dp = j
		dq = P
		dr = K
		ds = dT
		dt = i
		goto v
	}
	fP = 0
	fQ = base.B2i32(be&8192 == fP)
	if fQ == fP {
		goto bM
	}
	jW = *(*int32)(unsafe.Add(a, uint32(f)+12))
	fS = be
	fT = jW
bN:
	dU = fS
	cm = fQ
	k = fT
	n = dT
	goto au
bL:
	bn = cl
	R = 0
	bo = bd
	ae = J
	bp = U
	af = P
	ag = K
	ah = T
	goto f
bM:
	fR = int32(uint32(be) >> 15)
	fS = fR
	fT = fR & 127
	goto bN
av:
	m.StepsLeft = b - 1
	jY = Fn4475(m, k, 8)
	a = m.M
	b = m.StepsLeft
	jZ = m.G1
	if jZ == 1 {
		p = g
		q = dU
		r = c
		s = bc
		t = cm
		u = J
		v = d
		w = f
		x = e
		y = U
		z = j
		A = k
		B = K
		C = n
		D = i
		E = 3
		goto a
	}
	cn = jY
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = cn
	fU = base.B2i32(k <= 0)
	if k <= 0 {
		bn = fU
		R = cn
		bo = cm
		ae = J
		bp = U
		af = k
		ag = K
		ah = n
		goto f
	}
	fV = 0
	fW = fU
	fX = fV
	F = f + 12
	fY = fV
	goto ay
aA:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if aB&8192 == 0 {
		goto bO
	}
	if uint32(int32(uint32(aB)>>15)&127) <= uint32(o) {
		bn = F
		R = G
		bo = o
		ae = aB
		bp = F
		af = k
		ag = I
		ah = n
		goto f
	}
	f2 = F
bP:
	Q = *(*int32)(unsafe.Add(a, uint32(f2+I)))
	if Q == 0 {
		b3 = g
		a0 = Q
		b4 = c
		b5 = h
		b6 = G
		b7 = o
		b8 = aB
		b9 = d
		ca = f
		cb = e
		cc = F
		cd = j
		ce = k
		cf = I
		cg = n
		ch = i
		goto q
	}
	if Q&3 != 0 {
		b3 = g
		a0 = Q
		b4 = c
		b5 = h
		b6 = G
		b7 = o
		b8 = aB
		b9 = d
		ca = f
		cb = e
		cc = F
		cd = j
		ce = k
		cf = I
		cg = n
		ch = i
		goto q
	}
	aC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aC&31 != 7 {
		b3 = g
		a0 = Q
		b4 = c
		b5 = h
		b6 = G
		b7 = o
		b8 = aC
		b9 = d
		ca = f
		cb = e
		cc = F
		cd = j
		ce = k
		cf = I
		cg = n
		ch = i
		goto q
	}
	if aC&8192 == 0 {
		goto bQ
	}
	if aC&4128768 == 0 {
		fa = g
		du = Q
		dv = c
		dw = h
		dx = G
		dy = o
		dz = aC
		dA = d
		dB = f
		dC = e
		dD = F
		dE = j
		dF = k
		dG = I
		dH = n
		dI = i
		goto w
	}
	f3 = Q + 12
bR:
	j6 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j6
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+1)))
	j7 = base.B2i32(f4&32 == 0)
	if f4&32 == 0 {
		goto bS
	}
	f5 = Q + 12
bT:
	j9 = *(*int32)(unsafe.Add(a, uint32(f5)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j9
	co = c + 24
	as = j7
	goto aB
bO:
	f1 = *(*int32)(unsafe.Add(a, uint32(F)))
	j2 = base.B2i32(f1 <= o)
	if f1 <= o {
		bn = j2
		R = G
		bo = o
		ae = aB
		bp = F
		af = k
		ag = I
		ah = n
		goto f
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	f2 = j3
	goto bP
bQ:
	j4 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if j4 < 2 {
		fa = g
		du = Q
		dv = c
		dw = h
		dx = G
		dy = o
		dz = aC
		dA = d
		dB = f
		dC = e
		dD = F
		dE = j
		dF = k
		dG = I
		dH = n
		dI = i
		goto w
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	f3 = j5
	goto bR
bS:
	j8 = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	f5 = j8
	goto bT
aC:
	dV = 0
	kb = m.G1
	if kb == 2 {
		goto bU
	}
	cp = co
	f7 = dV
bV:
	ki = m.G1
	if ki == 2 {
		goto bW
	}
	f8 = dV
bX:
	kp = m.G1
	if kp == 0 {
		goto bY
	}
	at = f7
	ga = dV
bZ:
	kq = m.G1
	if kq == 0 {
		goto b0
	}
b1:
	ks = m.G1
	gb = 0
	if base.B2i32(ks == gb)|base.B2i32(f8 == gb) != 0 {
		goto b2
	}
	dW = at
b3:
	kv = m.G1
	if kv == 0 {
		goto b4
	}
b5:
	gc = dW
b6:
	kw = m.G1
	if kw == 0 {
		goto b7
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	kG = m.G1
	if kG == 1 {
		p = g
		q = co
		r = c
		s = G
		t = o
		u = as
		v = d
		w = f
		x = e
		y = F
		z = j
		A = k
		B = I
		C = n
		D = i
		E = 4
		goto a
	}
	gf = ge
	goto aD
bU:
	kc = m.G2
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = ke - 8
	kf = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(kf)))
	kg = *(*int32)(unsafe.Add(a, uint32(f6)))
	kh = *(*int32)(unsafe.Add(a, uint32(f6)+4))
	cp = kg
	f7 = kh
	goto bV
b8:
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(ky))) = 0
	kz = m.G2
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = kB + 4
	kC = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = cp
	*(*int32)(unsafe.Add(a, uint32(gd)+4)) = at
	kD = m.G2
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = kF + 8
	ge = 0
	goto x
bW:
	kj = m.G2
	kk = m.G2
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(kj))) = kl - 4
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	f8 = ko
	goto bX
bY:
	f9 = *(*int32)(unsafe.Add(a, uint32(cp)))
	at = f9
	ga = base.B2i32(f9 == 0)
	goto bZ
b0:
	if ga != 0 {
		goto y
	}
	if at&3 != 0 {
		goto y
	}
	kr = *(*int32)(unsafe.Add(a, uint32(at)))
	if kr&31 == 5 {
		gc = at
		goto b6
	}
y:
	goto b1
b2:
	m.StepsLeft = b - 1
	kt = Fn6094(m, at, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	ku = m.G1
	if ku == 1 {
		goto b8
	}
	dW = kt
	goto b3
b4:
	*(*int32)(unsafe.Add(a, uint32(cp))) = dW
	goto b5
b7:
	ge = gc
	goto x
aE:
	cq = gf
	goto aF
aG:
	dX = 0
	kJ = m.G1
	if kJ == 2 {
		goto b9
	}
	cr = cq
	gh = dX
ca:
	kQ = m.G1
	if kQ == 2 {
		goto cb
	}
	gi = dX
cc:
	kX = m.G1
	if kX == 0 {
		goto cd
	}
	au = gh
	gk = dX
ce:
	kY = m.G1
	if kY == 0 {
		goto cf
	}
cg:
	k0 = m.G1
	gl = 0
	if base.B2i32(k0 == gl)|base.B2i32(gi == gl) != 0 {
		goto ch
	}
	dY = au
ci:
	k3 = m.G1
	if k3 == 0 {
		goto cj
	}
ck:
	gm = dY
cl:
	k4 = m.G1
	if k4 == 0 {
		goto cm
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	le = m.G1
	if le == 1 {
		p = g
		q = cq
		r = c
		s = G
		t = o
		u = as
		v = d
		w = f
		x = e
		y = F
		z = j
		A = k
		B = I
		C = n
		D = i
		E = 5
		goto a
	}
	gq = gp
	goto aH
b9:
	kK = m.G2
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = kM - 8
	kN = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(kN)))
	kO = *(*int32)(unsafe.Add(a, uint32(gg)))
	kP = *(*int32)(unsafe.Add(a, uint32(gg)+4))
	cr = kO
	gh = kP
	goto ca
cn:
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k6))) = 0
	k7 = m.G2
	k8 = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = k9 + 4
	la = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = cr
	*(*int32)(unsafe.Add(a, uint32(gn)+4)) = au
	lb = m.G2
	lc = m.G2
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = ld + 8
	gp = 0
	goto z
cb:
	kR = m.G2
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = kT - 4
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	gi = kW
	goto cc
cd:
	gj = *(*int32)(unsafe.Add(a, uint32(cr)))
	au = gj
	gk = base.B2i32(gj == 0)
	goto ce
cf:
	if gk != 0 {
		goto A
	}
	if au&3 != 0 {
		goto A
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(au)))
	if kZ&31 == 5 {
		gm = au
		goto cl
	}
A:
	goto cg
ch:
	m.StepsLeft = b - 1
	k1 = Fn6094(m, au, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	k2 = m.G1
	if k2 == 1 {
		goto cn
	}
	dY = k1
	goto ci
cj:
	*(*int32)(unsafe.Add(a, uint32(cr))) = dY
	goto ck
cm:
	gp = gm
	goto z
aI:
	lg = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cs = lg
	goto aJ
aK:
	gr = 0
	li = m.G1
	if li == 2 {
		goto co
	}
	aD = cs
	d0 = n
	d1 = gr
cp:
	lq = m.G1
	if lq == 2 {
		goto cq
	}
	d2 = gr
cr:
	lx = m.G1
	ly = m.G1
	if ly != 0 {
		goto cs
	}
	lz = *(*int32)(unsafe.Add(a, uint32(aD)))
	gs = 127
	gt = int32(uint32(lz)>>22) & gs
	d3 = gt
	gu = base.B2i32(gt != gs)
ct:
	if gu != 0 {
		goto cu
	}
	gv = 1
cv:
	d4 = 0
	lA = m.G1
	if base.B2i32(lA == d4)|base.B2i32(d2 == d4) != 0 {
		goto cw
	}
	gw = d4
cx:
	if gw != 0 {
		goto cy
	}
	d5 = d3
cz:
	lD = m.G1
	if lD == 0 {
		goto cA
	}
	d6 = d5
cB:
	lF = m.G1
	if base.B2i32(lF == 0)|base.B2i32(d2 == 1) != 0 {
		goto cC
	}
	gy = aD
cD:
	lI = m.G1
	if lI == 0 {
		goto cE
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	lS = m.G1
	if lS == 1 {
		p = g
		q = cs
		r = c
		s = G
		t = o
		u = as
		v = d
		w = f
		x = e
		y = F
		z = j
		A = k
		B = I
		C = n
		D = i
		E = 6
		goto a
	}
	d8 = gB
	goto aL
co:
	lj = m.G2
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(lj))) = ll - 12
	lm = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(lm)))
	ln = *(*int32)(unsafe.Add(a, uint32(dZ)))
	lo = *(*int32)(unsafe.Add(a, uint32(dZ)+8))
	lp = *(*int32)(unsafe.Add(a, uint32(dZ)+4))
	aD = ln
	d0 = lp
	d1 = lo
	goto cp
C:
	lJ = m.G2
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	*(*int32)(unsafe.Add(a, uint32(lK))) = gA
	lL = m.G2
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(lL))) = lN + 4
	lO = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(lO)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = aD
	*(*int32)(unsafe.Add(a, uint32(d7)+4)) = d0
	*(*int32)(unsafe.Add(a, uint32(d7)+8)) = gz
	lP = m.G2
	lQ = m.G2
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	*(*int32)(unsafe.Add(a, uint32(lP))) = lR + 12
	gB = 0
	goto B
cq:
	lr = m.G2
	ls = m.G2
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(lr))) = lt - 4
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	d2 = lw
	goto cr
cs:
	d3 = d1
	gu = d1
	goto ct
cu:
	gv = lx
	goto cv
cw:
	gw = gv
	goto cx
cy:
	m.StepsLeft = b - 1
	lB = Fn3568(m, aD)
	a = m.M
	b = m.StepsLeft
	lC = m.G1
	if lC == 1 {
		gz = d3
		gA = 0
		goto C
	}
	d5 = lB
	goto cz
cA:
	m.StepsLeft = b - 1
	lE = Fn3575(m, d5)
	a = m.M
	b = m.StepsLeft
	d6 = lE
	goto cB
cC:
	m.StepsLeft = b - 1
	lG = Fn7556(m, aD, d6, d0, 0, 2)
	a = m.M
	b = m.StepsLeft
	gx = 1
	lH = m.G1
	if lH == gx {
		gz = d6
		gA = gx
		goto C
	}
	gy = lG
	goto cD
cE:
	gB = gy
	goto B
aM:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d8
	lU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ct = lU
	goto aN
aO:
	gC = 0
	lW = m.G1
	if lW == 2 {
		goto cF
	}
	aE = ct
	ea = n
	eb = gC
cG:
	l5 = m.G1
	if l5 == 2 {
		goto cH
	}
	ec = gC
cI:
	mc = m.G1
	md = m.G1
	if md != 0 {
		goto cJ
	}
	me = *(*int32)(unsafe.Add(a, uint32(aE)))
	gD = 127
	gE = int32(uint32(me)>>22) & gD
	ed = gE
	gF = base.B2i32(gE != gD)
cK:
	if gF != 0 {
		goto cL
	}
	gG = 1
cM:
	ee = 0
	mf = m.G1
	if base.B2i32(mf == ee)|base.B2i32(ec == ee) != 0 {
		goto cN
	}
	gH = ee
cO:
	if gH != 0 {
		goto cP
	}
	ef = ed
cQ:
	mi = m.G1
	if mi == 0 {
		goto cR
	}
	eg = ef
cS:
	mk = m.G1
	if base.B2i32(mk == 0)|base.B2i32(ec == 1) != 0 {
		goto cT
	}
	gJ = aE
cU:
	mn = m.G1
	if mn == 0 {
		goto cV
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	mx = m.G1
	if mx == 1 {
		p = g
		q = ct
		r = c
		s = G
		t = o
		u = as
		v = d
		w = f
		x = e
		y = F
		z = j
		A = k
		B = I
		C = n
		D = i
		E = 7
		goto a
	}
	ei = gM
	goto aP
cF:
	lX = m.G2
	lY = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	*(*int32)(unsafe.Add(a, uint32(lX))) = lZ - 12
	l1 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	l2 = *(*int32)(unsafe.Add(a, uint32(d9)))
	l3 = *(*int32)(unsafe.Add(a, uint32(d9)+8))
	l4 = *(*int32)(unsafe.Add(a, uint32(d9)+4))
	aE = l2
	ea = l4
	eb = l3
	goto cG
E:
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(mp))) = gL
	mq = m.G2
	mr = m.G2
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	*(*int32)(unsafe.Add(a, uint32(mq))) = ms + 4
	mt = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(mt)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = aE
	*(*int32)(unsafe.Add(a, uint32(eh)+4)) = ea
	*(*int32)(unsafe.Add(a, uint32(eh)+8)) = gK
	mu = m.G2
	mv = m.G2
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	*(*int32)(unsafe.Add(a, uint32(mu))) = mw + 12
	gM = 0
	goto D
cH:
	l6 = m.G2
	l7 = m.G2
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = l8 - 4
	l9 = m.G2
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	ec = mb
	goto cI
cJ:
	ed = eb
	gF = eb
	goto cK
cL:
	gG = mc
	goto cM
cN:
	gH = gG
	goto cO
cP:
	m.StepsLeft = b - 1
	mg = Fn3568(m, aE)
	a = m.M
	b = m.StepsLeft
	mh = m.G1
	if mh == 1 {
		gK = ed
		gL = 0
		goto E
	}
	ef = mg
	goto cQ
cR:
	m.StepsLeft = b - 1
	mj = Fn3575(m, ef)
	a = m.M
	b = m.StepsLeft
	eg = mj
	goto cS
cT:
	m.StepsLeft = b - 1
	ml = Fn7556(m, aE, eg, ea, 0, 2)
	a = m.M
	b = m.StepsLeft
	gI = 1
	mm = m.G1
	if mm == gI {
		gK = eg
		gL = gI
		goto E
	}
	gJ = ml
	goto cU
cV:
	gM = gJ
	goto D
aQ:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ei
	cu = c + 24
	goto aR
aS:
	cv = 0
	mA = m.G1
	if mA == 2 {
		goto cW
	}
	bf = cu
	gN = cv
	gO = cv
cX:
	mI = m.G1
	if mI == 2 {
		goto cY
	}
	bg = cv
cZ:
	mP = m.G1
	if mP == 0 {
		goto c0
	}
	av = gN
	gR = cv
	bh = gO
c1:
	mR = m.G1
	if mR == 0 {
		goto c2
	}
c3:
	mT = m.G1
	gS = 0
	if base.B2i32(mT == gS)|base.B2i32(bg == gS) != 0 {
		goto c4
	}
	ek = av
c5:
	mW = m.G1
	if mW == 0 {
		goto c6
	}
c7:
	cw = ek
c8:
	mX = m.G1
	if mX != 0 {
		goto c9
	}
	bi = bh + 12
da:
	mY = m.G1
	if base.B2i32(mY == 0)|base.B2i32(bg == 1) != 0 {
		goto db
	}
	cx = cw
dc:
	m1 = m.G1
	if m1 == 0 {
		goto dd
	}
	cy = cx
de:
	m3 = m.G1
	if base.B2i32(m3 == 0)|base.B2i32(bg == 2) != 0 {
		goto df
	}
dg:
	m5 = m.G1
	if m5 == 0 {
		goto dh
	}
	el = cy
di:
	m6 = m.G1
	if m6 == 0 {
		goto dj
	}
	em = el
dk:
	m7 = m.G1
	if base.B2i32(m7 == 0)|base.B2i32(bg == 3) != 0 {
		goto dl
	}
dm:
	m9 = m.G1
	if m9 == 0 {
		goto dn
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	nj = m.G1
	if nj == 1 {
		p = g
		q = cu
		r = c
		s = G
		t = o
		u = as
		v = d
		w = f
		x = e
		y = F
		z = j
		A = k
		B = I
		C = n
		D = i
		E = 8
		goto a
	}
	eo = gV
	goto aT
cW:
	mB = m.G2
	mC = m.G2
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	*(*int32)(unsafe.Add(a, uint32(mB))) = mD - 12
	mE = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(mE)))
	mF = *(*int32)(unsafe.Add(a, uint32(ej)))
	mG = *(*int32)(unsafe.Add(a, uint32(ej)+4))
	mH = *(*int32)(unsafe.Add(a, uint32(ej)+8))
	bf = mF
	gN = mG
	gO = mH
	goto cX
g:
	na = m.G2
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	*(*int32)(unsafe.Add(a, uint32(nb))) = cB
	nc = m.G2
	nd = m.G2
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	*(*int32)(unsafe.Add(a, uint32(nc))) = ne + 4
	nf = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(nf)))
	*(*int32)(unsafe.Add(a, uint32(en))) = cz
	*(*int32)(unsafe.Add(a, uint32(en)+4)) = cA
	*(*int32)(unsafe.Add(a, uint32(en)+8)) = bh
	ng = m.G2
	nh = m.G2
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	*(*int32)(unsafe.Add(a, uint32(ng))) = ni + 12
	gV = 0
	goto F
cY:
	mJ = m.G2
	mK = m.G2
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	*(*int32)(unsafe.Add(a, uint32(mJ))) = mL - 4
	mM = m.G2
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	bg = mO
	goto cZ
c0:
	mQ = m.G0
	gP = mQ - 16
	m.G0 = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(bf)))
	av = gQ
	gR = base.B2i32(gQ == 0)
	bh = gP
	goto c1
c2:
	if gR != 0 {
		goto G
	}
	if av&3 != 0 {
		goto G
	}
	mS = *(*int32)(unsafe.Add(a, uint32(av)))
	if mS&31 == 5 {
		cw = av
		goto c8
	}
G:
	goto c3
c4:
	m.StepsLeft = b - 1
	mU = Fn6094(m, av, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	mV = m.G1
	if mV == 1 {
		cz = bf
		cA = av
		cB = 0
		goto g
	}
	ek = mU
	goto c5
c6:
	*(*int32)(unsafe.Add(a, uint32(bf))) = ek
	goto c7
c9:
	bi = bf
	goto da
db:
	m.StepsLeft = b - 1
	mZ = Fn7614(m, cw, bi)
	a = m.M
	b = m.StepsLeft
	gT = 1
	m0 = m.G1
	if m0 == gT {
		cz = bi
		cA = cw
		cB = gT
		goto g
	}
	cx = mZ
	goto dc
dd:
	if cx != 0 {
		el = cx
		goto di
	}
	gU = *(*int32)(unsafe.Add(a, _consts[6]))
	m2 = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	if m2 != 0 {
		em = gU
		goto dk
	}
	cy = gU
	goto de
df:
	m.StepsLeft = b - 1
	Fn3993(m, cy, 16868051, 0)
	a = m.M
	b = m.StepsLeft
	m4 = m.G1
	if m4 == 1 {
		cz = bi
		cA = cy
		cB = 2
		goto g
	}
	goto dg
dh:
	base.Wasm_trap_unreachable()
	for {
	}
dj:
	m.G0 = bh + 16
	gV = el
	goto F
dl:
	m.StepsLeft = b - 1
	Fn3993(m, em, 16831979, 0)
	a = m.M
	b = m.StepsLeft
	m8 = m.G1
	if m8 == 1 {
		cz = bi
		cA = em
		cB = 3
		goto g
	}
	goto dm
dn:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	*(*int32)(unsafe.Add(a, uint32(G))) = eo
	cC = G + 4
	cD = c + 12
	goto aV
aW:
	cE = 0
	nm = m.G1
	if nm == 2 {
		goto do
	}
	bj = cD
	gW = cE
	gX = cE
dp:
	nu = m.G1
	if nu == 2 {
		goto dq
	}
	bk = cE
dr:
	nB = m.G1
	if nB == 0 {
		goto ds
	}
	aw = gW
	g0 = cE
	bl = gX
dt:
	nD = m.G1
	if nD == 0 {
		goto du
	}
dv:
	nF = m.G1
	g1 = 0
	if base.B2i32(nF == g1)|base.B2i32(bk == g1) != 0 {
		goto dw
	}
	eq = aw
dx:
	nI = m.G1
	if nI == 0 {
		goto dy
	}
dz:
	cF = eq
dA:
	nJ = m.G1
	if nJ != 0 {
		goto dB
	}
	bm = bl + 12
dC:
	nK = m.G1
	if base.B2i32(nK == 0)|base.B2i32(bk == 1) != 0 {
		goto dD
	}
	cG = cF
dE:
	nN = m.G1
	if nN == 0 {
		goto dF
	}
	cH = cG
dG:
	nP = m.G1
	if base.B2i32(nP == 0)|base.B2i32(bk == 2) != 0 {
		goto dH
	}
dI:
	nR = m.G1
	if nR == 0 {
		goto dJ
	}
	er = cH
dK:
	nS = m.G1
	if nS == 0 {
		goto dL
	}
	es = er
dM:
	nT = m.G1
	if base.B2i32(nT == 0)|base.B2i32(bk == 3) != 0 {
		goto dN
	}
dO:
	nV = m.G1
	if nV == 0 {
		goto dP
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	n5 = m.G1
	if n5 == 1 {
		p = g
		q = cC
		r = c
		s = G
		t = o
		u = cD
		v = d
		w = f
		x = e
		y = F
		z = j
		A = k
		B = I
		C = n
		D = i
		E = 9
		goto a
	}
	cL = g4
	goto aX
do:
	nn = m.G2
	no = m.G2
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(nn))) = np - 12
	nq = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(nq)))
	nr = *(*int32)(unsafe.Add(a, uint32(ep)))
	ns = *(*int32)(unsafe.Add(a, uint32(ep)+4))
	nt = *(*int32)(unsafe.Add(a, uint32(ep)+8))
	bj = nr
	gW = ns
	gX = nt
	goto dp
h:
	nW = m.G2
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	*(*int32)(unsafe.Add(a, uint32(nX))) = cK
	nY = m.G2
	nZ = m.G2
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	*(*int32)(unsafe.Add(a, uint32(nY))) = n0 + 4
	n1 = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(n1)))
	*(*int32)(unsafe.Add(a, uint32(et))) = cI
	*(*int32)(unsafe.Add(a, uint32(et)+4)) = cJ
	*(*int32)(unsafe.Add(a, uint32(et)+8)) = bl
	n2 = m.G2
	n3 = m.G2
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	*(*int32)(unsafe.Add(a, uint32(n2))) = n4 + 12
	g4 = 0
	goto H
dq:
	nv = m.G2
	nw = m.G2
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	*(*int32)(unsafe.Add(a, uint32(nv))) = nx - 4
	ny = m.G2
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	bk = nA
	goto dr
ds:
	nC = m.G0
	gY = nC - 16
	m.G0 = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(bj)))
	aw = gZ
	g0 = base.B2i32(gZ == 0)
	bl = gY
	goto dt
du:
	if g0 != 0 {
		goto I
	}
	if aw&3 != 0 {
		goto I
	}
	nE = *(*int32)(unsafe.Add(a, uint32(aw)))
	if nE&31 == 5 {
		cF = aw
		goto dA
	}
I:
	goto dv
dw:
	m.StepsLeft = b - 1
	nG = Fn6094(m, aw, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	nH = m.G1
	if nH == 1 {
		cI = bj
		cJ = aw
		cK = 0
		goto h
	}
	eq = nG
	goto dx
dy:
	*(*int32)(unsafe.Add(a, uint32(bj))) = eq
	goto dz
dB:
	bm = bj
	goto dC
dD:
	m.StepsLeft = b - 1
	nL = Fn7614(m, cF, bm)
	a = m.M
	b = m.StepsLeft
	g2 = 1
	nM = m.G1
	if nM == g2 {
		cI = bm
		cJ = cF
		cK = g2
		goto h
	}
	cG = nL
	goto dE
dF:
	if cG != 0 {
		er = cG
		goto dK
	}
	g3 = *(*int32)(unsafe.Add(a, _consts[6]))
	nO = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	if nO != 0 {
		es = g3
		goto dM
	}
	cH = g3
	goto dG
dH:
	m.StepsLeft = b - 1
	Fn3993(m, cH, 16868051, 0)
	a = m.M
	b = m.StepsLeft
	nQ = m.G1
	if nQ == 1 {
		cI = bm
		cJ = cH
		cK = 2
		goto h
	}
	goto dI
dJ:
	base.Wasm_trap_unreachable()
	for {
	}
dL:
	m.G0 = bl + 16
	g4 = er
	goto H
dN:
	m.StepsLeft = b - 1
	Fn3993(m, es, 16831979, 0)
	a = m.M
	b = m.StepsLeft
	nU = m.G1
	if nU == 1 {
		cI = bm
		cJ = es
		cK = 3
		goto h
	}
	goto dO
dP:
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(cC))) = cL
	g5 = I + 4
	g6 = G + 8
	cM = o + 1
	g7 = base.B2i32(k != cM)
	if k != cM {
		fZ = g7
		G = g6
		o = cM
		f0 = cL
		I = g5
		goto az
	}
	g8 = g7
	g9 = g6
	ha = cM
	hb = g5
	goto aZ
a0:
	hc = *(*int32)(unsafe.Add(a, uint32(d)))
	if hc&8192 != 0 {
		goto dQ
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	hd = n8
dR:
	if 0 < hd {
		goto dS
	}
	he = 0
dT:
	n9 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aF = n9
	ax = he
	H = c + 24
	ay = base.B2i32(i != 0)
	goto a1
dQ:
	hd = int32(uint32(hc)>>15) & 127
	goto dR
dS:
	he = c + 16
	goto dT
a2:
	ob = m.G1
	if ob == 2 {
		goto dU
	}
	aH = ax
	eu = l
	aI = l
	hf = l
	hg = l
	cN = l
dV:
	om = m.G1
	if om == 2 {
		goto dW
	}
	bq = l
dX:
	ot = m.G1
	if ot == 0 {
		goto dY
	}
	cP = hf
	br = hg
dZ:
	ov = m.G1
	if ov|cP == 0 {
		goto d0
	}
	oP = m.G1
	ik = 0
	if base.B2i32(oP == ik)|base.B2i32(bq == ik) != 0 {
		goto d1
	}
d2:
	pl = m.G1
	if pl == 0 {
		goto d3
	}
	eU = eu
	eV = cP
d4:
	pm = m.G1
	if base.B2i32(pm == 0)|base.B2i32(bq == 1) != 0 {
		goto d5
	}
d6:
	pS = m.G1
	if pS == 0 {
		goto d7
	}
	eX = aH
	eY = eU
	eZ = aI
	e0 = eV
	e1 = cN
d8:
	pT = m.G1
	if base.B2i32(pT == 0)|base.B2i32(bq == 2) != 0 {
		goto d9
	}
ea:
	qp = m.G1
	if qp == 0 {
		goto eb
	}
	e3 = eX
	e4 = eY
	e5 = eZ
	e6 = e0
	e7 = e1
ec:
	qq = m.G1
	if base.B2i32(qq == 0)|base.B2i32(bq == 3) != 0 {
		goto ed
	}
ee:
	qW = m.G1
	if qW == 0 {
		goto ef
	}
	c0 = e3
	c1 = e4
	c2 = e5
	c3 = e6
	c4 = e7
r:
	qX = m.G1
	if qX != 0 {
		goto eg
	}
	iG = 0
eh:
	az = c0
	ap = c1
	aU = iG
	aV = c3
	aW = c4
i:
	qY = m.G1
	if qY == 0 {
		goto ei
	}
	iJ = az
ej:
	c5 = iJ
s:
	qZ = m.G1
	if qZ == 0 {
		goto ek
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	q9 = m.G1
	if q9 == 1 {
		p = aF
		q = ax
		r = c
		s = R
		t = H
		u = ae
		v = d
		w = f
		x = e
		y = ay
		z = j
		A = af
		B = ag
		C = ah
		D = i
		E = 10
		goto a
	}
	dc = iK
	goto a3
dU:
	oc = m.G2
	od = m.G2
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	*(*int32)(unsafe.Add(a, uint32(oc))) = oe - 24
	of = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(of)))
	og = *(*int32)(unsafe.Add(a, uint32(aG)))
	oh = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	oi = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	oj = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	ok = *(*int32)(unsafe.Add(a, uint32(aG)+20))
	ol = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	aH = og
	eu = oh
	aI = oi
	hf = ol
	hg = oj
	cN = ok
	goto dV
j:
	q0 = m.G2
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)))
	*(*int32)(unsafe.Add(a, uint32(q1))) = db
	q2 = m.G2
	q3 = m.G2
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)))
	*(*int32)(unsafe.Add(a, uint32(q2))) = q4 + 4
	q5 = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(q5)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = c6
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = c7
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = c8
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = c9
	*(*int32)(unsafe.Add(a, uint32(aX)+16)) = br
	*(*int32)(unsafe.Add(a, uint32(aX)+20)) = da
	q6 = m.G2
	q7 = m.G2
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)))
	*(*int32)(unsafe.Add(a, uint32(q6))) = q8 + 24
	iK = 0
	goto J
dW:
	on = m.G2
	oo = m.G2
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	*(*int32)(unsafe.Add(a, uint32(on))) = op - 4
	oq = m.G2
	or = *(*int32)(unsafe.Add(a, uint32(oq)))
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	bq = os
	goto dX
dY:
	ou = m.G0
	cO = ou - 16
	m.G0 = cO
	hh = 0
	*(*int32)(unsafe.Add(a, uint32(cO)+8)) = hh
	*(*int64)(unsafe.Add(a, uint32(cO))) = 0
	cP = base.B2i32(H == hh)
	br = cO
	goto dZ
d0:
	hi = base.B2i32(R == aF)
	if hi == 0 {
		goto el
	}
em:
	ew = 0
	if aH != 0 {
		goto en
	}
	X = ew
eo:
	hj = 0
	if hi == hj {
		goto ep
	}
	ih = hj
	ii = ew
eq:
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(H)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = 3
	i0 = *(*int64)(unsafe.Add(a, uint32(br)))
	*(*int64)(unsafe.Add(a, uint32(H)+32)) = i0
	ij = *(*int32)(unsafe.Add(a, uint32(br)+8))
	*(*int32)(unsafe.Add(a, uint32(H)+40)) = ij
	*(*int64)(unsafe.Add(a, uint32(H)+44)) = i0
	*(*int32)(unsafe.Add(a, uint32(H)+52)) = ij
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = ay
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ih
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = ii
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = X
	c5 = 1
	goto s
el:
	bs = 0
	ev = base.B2i32(aF != bs)
	ow = base.B2i32(ev&base.B2i32(R != bs) == bs)
	if ev&base.B2i32(R != bs) == bs {
		eU = ev
		eV = ow
		goto d4
	}
	goto em
en:
	m.StepsLeft = b - 1
	ex = Fn9848(m, 8)
	a = m.M
	b = m.StepsLeft
	if ex != 0 {
		rS = *(*int64)(unsafe.Add(a, uint32(aH)))
		*(*int64)(unsafe.Add(a, uint32(ex))) = rS
		X = ex
		goto eo
	}
	c5 = 0
	goto s
ep:
	aJ = 0
	m.StepsLeft = b - 1
	cQ = Fn9848(m, 128)
	a = m.M
	b = m.StepsLeft
	if cQ == aJ {
		goto er
	}
	V = cQ
	cR = aF
	W = cQ
	hk = aI
	ey = cQ + 128
es:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(cR)))
	if S == 0 {
		eX = V
		eY = W
		eZ = hk
		e0 = aJ
		e1 = X
		goto d8
	}
	L = *(*int32)(unsafe.Add(a, uint32(cR+4)))
	if L == 0 {
		e3 = V
		e4 = W
		e5 = L
		e6 = aJ
		e7 = X
		goto ec
	}
	if S&3 == 0 {
		aK = S
		goto k
	}
	ox = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if ox == 0 {
		goto et
	}
	cS = S + 1
	if cS&3 == 0 {
		aK = cS
		goto k
	}
	oy = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	if oy == 0 {
		bt = cS
		goto l
	}
	cT = S + 2
	if cT&3 == 0 {
		aK = cT
		goto k
	}
	oz = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	if oz == 0 {
		bt = cT
		goto l
	}
	hl = 3
	cU = S + hl
	if cU&hl == 0 {
		aK = cU
		goto k
	}
	oA = int32(*(*uint8)(unsafe.Add(a, uint32(cU))))
	if oA == 0 {
		bt = cU
		goto l
	}
	ez = S + 4
	if ez&3 != 0 {
		bt = ez
		goto l
	}
	aK = ez
k:
	hm = aK - 5
	hn = aK - 4
eu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ho = 4
	hp = hm + ho
	eA = hn + ho
	hq = *(*int32)(unsafe.Add(a, uint32(eA)))
	hr = -2139062144
	if (16843008-hq|hq)&hr == hr {
		hm = hp
		hn = eA
		goto eu
	}
	hs = hp
	eB = eA
ev:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ht = 1
	hu = hs + ht
	oB = int32(*(*uint8)(unsafe.Add(a, uint32(eB))))
	if oB != 0 {
		hs = hu
		eB = eB + ht
		goto ev
	}
	bt = hu
l:
	eC = bt - S
ew:
	if eC != 0 {
		goto ex
	}
ey:
	aa = 1
b:
	eF = aa
K:
	if eF == 0 {
		c0 = V
		c1 = W
		c2 = L
		c3 = aJ
		c4 = X
		goto r
	}
	if L&3 == 0 {
		aN = L
		goto m
	}
	oF = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if oF == 0 {
		goto ez
	}
	cV = L + 1
	if cV&3 == 0 {
		aN = cV
		goto m
	}
	oG = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	if oG == 0 {
		bv = cV
		goto n
	}
	cW = L + 2
	if cW&3 == 0 {
		aN = cW
		goto m
	}
	oH = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
	if oH == 0 {
		bv = cW
		goto n
	}
	hL = 3
	cX = L + hL
	if cX&hL == 0 {
		aN = cX
		goto m
	}
	oI = int32(*(*uint8)(unsafe.Add(a, uint32(cX))))
	if oI == 0 {
		bv = cX
		goto n
	}
	eG = L + 4
	if eG&3 != 0 {
		bv = eG
		goto n
	}
	aN = eG
m:
	hM = aN - 5
	hN = aN - 4
eA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hO = 4
	hP = hM + hO
	eH = hN + hO
	hQ = *(*int32)(unsafe.Add(a, uint32(eH)))
	hR = -2139062144
	if (16843008-hQ|hQ)&hR == hR {
		hM = hP
		hN = eH
		goto eA
	}
	hS = hP
	eI = eH
eB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hT = 1
	hU = hS + hT
	oJ = int32(*(*uint8)(unsafe.Add(a, uint32(eI))))
	if oJ != 0 {
		hS = hU
		eI = eI + hT
		goto eB
	}
	bv = hU
n:
	eJ = bv - L
eC:
	if eJ != 0 {
		goto eD
	}
eE:
	ad = 1
c:
	eM = ad
L:
	if eM == 0 {
		c0 = V
		c1 = W
		c2 = L
		c3 = aJ
		c4 = X
		goto r
	}
	m.StepsLeft = b - 1
	oN = Fn9840(m, S)
	a = m.M
	b = m.StepsLeft
	eN = oN + 1
	m.StepsLeft = b - 1
	ao = Fn9848(m, eN)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		goto M
	}
	if eN == 0 {
		goto M
	}
	base.MemoryCopy(m, ao, S, eN)
M:
	m.StepsLeft = b - 1
	oO = Fn9840(m, L)
	a = m.M
	b = m.StepsLeft
	eO = oO + 1
	m.StepsLeft = b - 1
	am = Fn9848(m, eO)
	a = m.M
	b = m.StepsLeft
	if am == 0 {
		goto N
	}
	if eO == 0 {
		goto N
	}
	base.MemoryCopy(m, am, L, eO)
N:
	if ao == 0 {
		goto eF
	}
	if am == 0 {
		goto eG
	}
	if V == ey {
		goto eH
	}
	cZ = V
	eS = W
	ic = ey
eI:
	*(*int32)(unsafe.Add(a, uint32(cZ)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(cZ))) = ao
	id = 8
	ie = cZ + id
	ig = cR + id
	if R != ig {
		V = ie
		cR = ig
		W = eS
		hk = am
		ey = ic
		goto es
	}
	ih = ie
	ii = eS
	goto eq
er:
	c0 = 0
	c1 = ew
	c2 = aI
	c3 = aJ
	c4 = X
	goto r
et:
	eC = 0
	goto ew
ex:
	eD = S + eC
	Y = S
eJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hv = int32(*(*int8)(unsafe.Add(a, uint32(Y))))
	if hv < 0 {
		goto eK
	}
	hA = Y + 1
	if uint32(hA) <= uint32(eD) {
		aM = hA
		goto d
	}
	eF = 0
	goto K
d:
	if uint32(aM) < uint32(eD) {
		Y = aM
		goto eJ
	}
	goto ey
eL:
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+1)))
	if hB&192 != 128 {
		aa = aj
		goto b
	}
	hC = hz << 6
	if ai == 2 {
		aL = hC
		goto t
	}
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+2)))
	if hD&192 != 128 {
		aa = aj
		goto b
	}
	hE = (hB&63 | hC) << 6
	if ai == 3 {
		aL = hE
		goto t
	}
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+3)))
	if hF&192 != 128 {
		aa = aj
		goto b
	}
	hG = (hD&63 | hE) << 6
	if ai == 4 {
		aL = hG
		goto t
	}
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+4)))
	if hH&192 != 128 {
		aa = aj
		goto b
	}
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+5)))
	if hI&192 != 128 {
		aa = aj
		goto b
	}
	oE = int32(*(*int8)(unsafe.Add(a, uint32(Y)+6)))
	if -65 < oE {
		aa = aj
		goto b
	}
	hJ = 63
	hK = 6
	aL = (hI&hJ | (hH<<(uint(hK)%32)&4032 | (hF&hJ|hG)<<12)) << (uint(hK) % 32)
t:
	if ai != 2 {
		goto O
	}
	if uint32(aL) <= 127 {
		goto O
	}
	aM = bu
	goto d
eK:
	Z = hv & 255
	if Z&224 != 192 {
		goto eM
	}
	ai = 2
	hz = Z & 31
eN:
	aj = 0
	bu = Y + ai
	if uint32(eD) < uint32(bu) {
		aa = aj
		goto b
	}
	if 2 <= uint32(ai) {
		goto eL
	}
	aM = bu
	goto d
eM:
	oC = base.B2i32(Z&248 == 240)
	if Z&248 == 240 {
		goto eO
	}
	hw = 0
eP:
	oD = base.B2i32(Z&240 == 224)
	if Z&240 == 224 {
		goto eQ
	}
	eE = hw
eR:
	if Z&240 == 224 {
		goto eS
	}
	if Z&248 == 240 {
		goto eT
	}
	hx = 0
eU:
	hy = hx
eV:
	if eE != 0 {
		ai = eE
		hz = hy
		goto eN
	}
	eF = 0
	goto K
eO:
	hw = 4
	goto eP
eQ:
	eE = 3
	goto eR
eS:
	hy = Z & 15
	goto eV
eT:
	hx = Z & 7
	goto eU
O:
	if ai != 3 {
		goto eW
	}
	if !(uint32(aL) <= 2047) {
		aM = bu
		goto d
	}
eW:
	if ai != 4 {
		aa = aj
		goto b
	}
	if uint32(aL) < 65536 {
		aa = aj
		goto b
	}
	aM = bu
	goto d
ez:
	eJ = 0
	goto eC
eD:
	eK = L + eJ
	ab = L
eX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hV = int32(*(*int8)(unsafe.Add(a, uint32(ab))))
	if hV < 0 {
		goto eY
	}
	h0 = ab + 1
	if uint32(h0) <= uint32(eK) {
		aP = h0
		goto e
	}
	eM = 0
	goto L
e:
	if uint32(aP) < uint32(eK) {
		ab = aP
		goto eX
	}
	goto eE
eZ:
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+1)))
	if h1&192 != 128 {
		ad = al
		goto c
	}
	h2 = hZ << 6
	if ak == 2 {
		aO = h2
		goto u
	}
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+2)))
	if h3&192 != 128 {
		ad = al
		goto c
	}
	h4 = (h1&63 | h2) << 6
	if ak == 3 {
		aO = h4
		goto u
	}
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+3)))
	if h5&192 != 128 {
		ad = al
		goto c
	}
	h6 = (h3&63 | h4) << 6
	if ak == 4 {
		aO = h6
		goto u
	}
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+4)))
	if h7&192 != 128 {
		ad = al
		goto c
	}
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+5)))
	if h8&192 != 128 {
		ad = al
		goto c
	}
	oM = int32(*(*int8)(unsafe.Add(a, uint32(ab)+6)))
	if -65 < oM {
		ad = al
		goto c
	}
	h9 = 63
	ia = 6
	aO = (h8&h9 | (h7<<(uint(ia)%32)&4032 | (h5&h9|h6)<<12)) << (uint(ia) % 32)
u:
	if ak != 2 {
		goto P
	}
	if uint32(aO) <= 127 {
		goto P
	}
	aP = bw
	goto e
eY:
	ac = hV & 255
	if ac&224 != 192 {
		goto e0
	}
	ak = 2
	hZ = ac & 31
e1:
	al = 0
	bw = ab + ak
	if uint32(eK) < uint32(bw) {
		ad = al
		goto c
	}
	if 2 <= uint32(ak) {
		goto eZ
	}
	aP = bw
	goto e
e0:
	oK = base.B2i32(ac&248 == 240)
	if ac&248 == 240 {
		goto e2
	}
	hW = 0
e3:
	oL = base.B2i32(ac&240 == 224)
	if ac&240 == 224 {
		goto e4
	}
	eL = hW
e5:
	if ac&240 == 224 {
		goto e6
	}
	if ac&248 == 240 {
		goto e7
	}
	hX = 0
e8:
	hY = hX
e9:
	if eL != 0 {
		ak = eL
		hZ = hY
		goto e1
	}
	eM = 0
	goto L
e2:
	hW = 4
	goto e3
e4:
	eL = 3
	goto e5
e6:
	hY = ac & 15
	goto e9
e7:
	hX = ac & 7
	goto e8
P:
	if ak != 3 {
		goto fa
	}
	if !(uint32(aO) <= 2047) {
		aP = bw
		goto e
	}
fa:
	if ak != 4 {
		ad = al
		goto c
	}
	if uint32(aO) < 65536 {
		ad = al
		goto c
	}
	aP = bw
	goto e
eF:
	az = V
	ap = W
	aU = am
	aV = ao
	aW = X
	goto i
eG:
	az = V
	ap = W
	aU = am
	aV = ao
	aW = X
	goto i
eH:
	eP = V - W
	if 1073741822 < eP {
		goto fb
	}
	eQ = 1
	eR = eP << (uint(eQ) % 32)
	if uint32(eQ) < uint32(eR) {
		goto fc
	}
	ib = eQ
fd:
	m.StepsLeft = b - 1
	cY = Fn9851(m, W, ib)
	a = m.M
	b = m.StepsLeft
	if cY == 0 {
		goto fe
	}
	cZ = eP + cY
	eS = cY
	ic = eR + cY
	goto eI
fb:
	az = V
	ap = W
	aU = am
	aV = ao
	aW = X
	goto i
fc:
	ib = eR
	goto fd
fe:
	az = V
	ap = W
	aU = am
	aV = ao
	aW = X
	goto i
d1:
	il = 0
	oQ = m.G1
	if oQ == 2 {
		goto ff
	}
	im = il
fg:
	oX = m.G1
	if oX == 2 {
		goto fh
	}
	in = il
fi:
	o4 = m.G1
	if o4 == 0 {
		goto fj
	}
	eT = im
fk:
	o6 = m.G1
	io = 0
	if base.B2i32(o6 == io)|base.B2i32(in == io) != 0 {
		goto fl
	}
fm:
	o9 = m.G1
	if o9 == 0 {
		goto fn
	}
fo:
	pk = m.G1
	if pk == 1 {
		c6 = aH
		c7 = eu
		c8 = aI
		c9 = cP
		da = cN
		db = 0
		goto j
	}
	goto d2
ff:
	oR = m.G2
	oS = m.G2
	oT = *(*int32)(unsafe.Add(a, uint32(oS)))
	*(*int32)(unsafe.Add(a, uint32(oR))) = oT - 4
	oU = m.G2
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	oW = *(*int32)(unsafe.Add(a, uint32(oV)))
	im = oW
	goto fg
fp:
	pa = m.G2
	pb = *(*int32)(unsafe.Add(a, uint32(pa)))
	*(*int32)(unsafe.Add(a, uint32(pb))) = 0
	pc = m.G2
	pd = m.G2
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	ip = 4
	*(*int32)(unsafe.Add(a, uint32(pc))) = pe + ip
	pf = m.G2
	pg = *(*int32)(unsafe.Add(a, uint32(pf)))
	*(*int32)(unsafe.Add(a, uint32(pg))) = eT
	ph = m.G2
	pi = m.G2
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	*(*int32)(unsafe.Add(a, uint32(ph))) = pj + ip
	goto fo
fh:
	oY = m.G2
	oZ = m.G2
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	*(*int32)(unsafe.Add(a, uint32(oY))) = o0 - 4
	o1 = m.G2
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)))
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	in = o3
	goto fi
fj:
	o5 = m.G0
	aQ = o5 - 16
	m.G0 = aQ
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = 720
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = 16864804
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = 16908871
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 16789877
	eT = aQ
	goto fk
fl:
	m.StepsLeft = b - 1
	o7 = Fn9809(m, 18694048, 17011899, eT)
	a = m.M
	b = m.StepsLeft
	o8 = m.G1
	if o8 == 1 {
		goto fp
	}
	goto fm
fn:
	base.Wasm_trap_unreachable()
	for {
	}
d3:
	base.Wasm_trap_unreachable()
	for {
	}
d5:
	iq = 0
	pn = m.G1
	if pn == 2 {
		goto fq
	}
	ir = iq
fr:
	pu = m.G1
	if pu == 2 {
		goto fs
	}
	is = iq
ft:
	pB = m.G1
	if pB == 0 {
		goto fu
	}
	eW = ir
fv:
	pD = m.G1
	it = 0
	if base.B2i32(pD == it)|base.B2i32(is == it) != 0 {
		goto fw
	}
fx:
	pG = m.G1
	if pG == 0 {
		goto fy
	}
fz:
	iv = 1
	pR = m.G1
	if pR == iv {
		c6 = aH
		c7 = eU
		c8 = aI
		c9 = eV
		da = cN
		db = iv
		goto j
	}
	goto d6
fq:
	po = m.G2
	pp = m.G2
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	*(*int32)(unsafe.Add(a, uint32(po))) = pq - 4
	pr = m.G2
	ps = *(*int32)(unsafe.Add(a, uint32(pr)))
	pt = *(*int32)(unsafe.Add(a, uint32(ps)))
	ir = pt
	goto fr
fA:
	pH = m.G2
	pI = *(*int32)(unsafe.Add(a, uint32(pH)))
	*(*int32)(unsafe.Add(a, uint32(pI))) = 0
	pJ = m.G2
	pK = m.G2
	pL = *(*int32)(unsafe.Add(a, uint32(pK)))
	iu = 4
	*(*int32)(unsafe.Add(a, uint32(pJ))) = pL + iu
	pM = m.G2
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	*(*int32)(unsafe.Add(a, uint32(pN))) = eW
	pO = m.G2
	pP = m.G2
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)))
	*(*int32)(unsafe.Add(a, uint32(pO))) = pQ + iu
	goto fz
fs:
	pv = m.G2
	pw = m.G2
	px = *(*int32)(unsafe.Add(a, uint32(pw)))
	*(*int32)(unsafe.Add(a, uint32(pv))) = px - 4
	py = m.G2
	pz = *(*int32)(unsafe.Add(a, uint32(py)))
	pA = *(*int32)(unsafe.Add(a, uint32(pz)))
	is = pA
	goto ft
fu:
	pC = m.G0
	aR = pC - 16
	m.G0 = aR
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = 722
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = 16864804
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = 16908871
	*(*int32)(unsafe.Add(a, uint32(aR))) = 16968287
	eW = aR
	goto fv
fw:
	m.StepsLeft = b - 1
	pE = Fn9809(m, 18694048, 17011899, eW)
	a = m.M
	b = m.StepsLeft
	pF = m.G1
	if pF == 1 {
		goto fA
	}
	goto fx
fy:
	base.Wasm_trap_unreachable()
	for {
	}
d7:
	base.Wasm_trap_unreachable()
	for {
	}
d9:
	iw = 0
	pU = m.G1
	if pU == 2 {
		goto fB
	}
	ix = iw
fC:
	p1 = m.G1
	if p1 == 2 {
		goto fD
	}
	iy = iw
fE:
	p8 = m.G1
	if p8 == 0 {
		goto fF
	}
	e2 = ix
fG:
	qa = m.G1
	iz = 0
	if base.B2i32(qa == iz)|base.B2i32(iy == iz) != 0 {
		goto fH
	}
fI:
	qd = m.G1
	if qd == 0 {
		goto fJ
	}
fK:
	qo = m.G1
	if qo == 1 {
		c6 = eX
		c7 = eY
		c8 = eZ
		c9 = e0
		da = e1
		db = 2
		goto j
	}
	goto ea
fB:
	pV = m.G2
	pW = m.G2
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	*(*int32)(unsafe.Add(a, uint32(pV))) = pX - 4
	pY = m.G2
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)))
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)))
	ix = p0
	goto fC
fL:
	qe = m.G2
	qf = *(*int32)(unsafe.Add(a, uint32(qe)))
	*(*int32)(unsafe.Add(a, uint32(qf))) = 0
	qg = m.G2
	qh = m.G2
	qi = *(*int32)(unsafe.Add(a, uint32(qh)))
	iA = 4
	*(*int32)(unsafe.Add(a, uint32(qg))) = qi + iA
	qj = m.G2
	qk = *(*int32)(unsafe.Add(a, uint32(qj)))
	*(*int32)(unsafe.Add(a, uint32(qk))) = e2
	ql = m.G2
	qm = m.G2
	qn = *(*int32)(unsafe.Add(a, uint32(qm)))
	*(*int32)(unsafe.Add(a, uint32(ql))) = qn + iA
	goto fK
fD:
	p2 = m.G2
	p3 = m.G2
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)))
	*(*int32)(unsafe.Add(a, uint32(p2))) = p4 - 4
	p5 = m.G2
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)))
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)))
	iy = p7
	goto fE
fF:
	p9 = m.G0
	aS = p9 - 16
	m.G0 = aS
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = 738
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = 16864804
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = 16908871
	*(*int32)(unsafe.Add(a, uint32(aS))) = 16880026
	e2 = aS
	goto fG
fH:
	m.StepsLeft = b - 1
	qb = Fn9809(m, 18694048, 17011899, e2)
	a = m.M
	b = m.StepsLeft
	qc = m.G1
	if qc == 1 {
		goto fL
	}
	goto fI
fJ:
	base.Wasm_trap_unreachable()
	for {
	}
eb:
	base.Wasm_trap_unreachable()
	for {
	}
ed:
	iB = 0
	qr = m.G1
	if qr == 2 {
		goto fM
	}
	iC = iB
fN:
	qy = m.G1
	if qy == 2 {
		goto fO
	}
	iD = iB
fP:
	qF = m.G1
	if qF == 0 {
		goto fQ
	}
	e8 = iC
fR:
	qH = m.G1
	iE = 0
	if base.B2i32(qH == iE)|base.B2i32(iD == iE) != 0 {
		goto fS
	}
fT:
	qK = m.G1
	if qK == 0 {
		goto fU
	}
fV:
	qV = m.G1
	if qV == 1 {
		c6 = e3
		c7 = e4
		c8 = e5
		c9 = e6
		da = e7
		db = 3
		goto j
	}
	goto ee
fM:
	qs = m.G2
	qt = m.G2
	qu = *(*int32)(unsafe.Add(a, uint32(qt)))
	*(*int32)(unsafe.Add(a, uint32(qs))) = qu - 4
	qv = m.G2
	qw = *(*int32)(unsafe.Add(a, uint32(qv)))
	qx = *(*int32)(unsafe.Add(a, uint32(qw)))
	iC = qx
	goto fN
fW:
	qL = m.G2
	qM = *(*int32)(unsafe.Add(a, uint32(qL)))
	*(*int32)(unsafe.Add(a, uint32(qM))) = 0
	qN = m.G2
	qO = m.G2
	qP = *(*int32)(unsafe.Add(a, uint32(qO)))
	iF = 4
	*(*int32)(unsafe.Add(a, uint32(qN))) = qP + iF
	qQ = m.G2
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	*(*int32)(unsafe.Add(a, uint32(qR))) = e8
	qS = m.G2
	qT = m.G2
	qU = *(*int32)(unsafe.Add(a, uint32(qT)))
	*(*int32)(unsafe.Add(a, uint32(qS))) = qU + iF
	goto fV
fO:
	qz = m.G2
	qA = m.G2
	qB = *(*int32)(unsafe.Add(a, uint32(qA)))
	*(*int32)(unsafe.Add(a, uint32(qz))) = qB - 4
	qC = m.G2
	qD = *(*int32)(unsafe.Add(a, uint32(qC)))
	qE = *(*int32)(unsafe.Add(a, uint32(qD)))
	iD = qE
	goto fP
fQ:
	qG = m.G0
	aT = qG - 16
	m.G0 = aT
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = 739
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = 16864804
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = 16908871
	*(*int32)(unsafe.Add(a, uint32(aT))) = 16782169
	e8 = aT
	goto fR
fS:
	m.StepsLeft = b - 1
	qI = Fn9809(m, 18694048, 17011899, e8)
	a = m.M
	b = m.StepsLeft
	qJ = m.G1
	if qJ == 1 {
		goto fW
	}
	goto fT
fU:
	base.Wasm_trap_unreachable()
	for {
	}
ef:
	base.Wasm_trap_unreachable()
	for {
	}
eg:
	iG = c2
	goto eh
ei:
	if aW != 0 {
		goto fX
	}
fY:
	if az != ap {
		goto fZ
	}
f0:
	if ap != 0 {
		goto f1
	}
f2:
	if aV != 0 {
		goto f3
	}
f4:
	e9 = 0
	if aU == e9 {
		c5 = e9
		goto s
	}
	m.StepsLeft = b - 1
	Fn9849(m, aU)
	a = m.M
	b = m.StepsLeft
	iJ = e9
	goto ej
fX:
	m.StepsLeft = b - 1
	Fn9849(m, aW)
	a = m.M
	b = m.StepsLeft
	goto fY
fZ:
	bx = az - 8
f5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iH = *(*int32)(unsafe.Add(a, uint32(bx+4)))
	iI = *(*int32)(unsafe.Add(a, uint32(bx)))
	if iI != 0 {
		goto f6
	}
f7:
	if iH != 0 {
		goto f8
	}
f9:
	if bx != ap {
		bx = bx - 8
		goto f5
	}
	goto f0
f6:
	m.StepsLeft = b - 1
	Fn9849(m, iI)
	a = m.M
	b = m.StepsLeft
	goto f7
f8:
	m.StepsLeft = b - 1
	Fn9849(m, iH)
	a = m.M
	b = m.StepsLeft
	goto f9
f1:
	m.StepsLeft = b - 1
	Fn9849(m, ap)
	a = m.M
	b = m.StepsLeft
	goto f2
f3:
	m.StepsLeft = b - 1
	Fn9849(m, aV)
	a = m.M
	b = m.StepsLeft
	goto f4
ek:
	m.G0 = br + 16
	iK = c5
	goto J
a4:
	rb = base.B2i32(dc == 0)
	if dc == 0 {
		iL = rb
		fb = ax
		fc = c
		fd = h
		fe = R
		ff = H
		fg = ae
		fh = d
		fi = f
		fj = e
		fk = ay
		fl = j
		fm = af
		fn = ag
		fo = ah
		fp = i
		goto bq
	}
	dd = c + 24
	goto a5
a6:
	m.StepsLeft = b - 1
	rd = Fn587(m, j, dd)
	a = m.M
	b = m.StepsLeft
	re = m.G1
	if re == 1 {
		p = dd
		q = ax
		r = c
		s = R
		t = H
		u = ae
		v = d
		w = f
		x = e
		y = ay
		z = j
		A = af
		B = ag
		C = ah
		D = i
		E = 11
		goto a
	}
	de = rd
	goto a7
a8:
	rg = base.B2i32(de == 0)
	if de == 0 {
		iM = rg
		iN = ax
		dL = c
		iO = h
		iP = R
		iQ = H
		iR = ae
		iS = d
		iT = f
		iU = e
		iV = ay
		fq = j
		iW = af
		iX = ag
		iY = ah
		iZ = i
		goto bw
	}
	m.G0 = c + 80
	m.StepsLeft = b
	return e
a9:
	m.StepsLeft = b - 1
	Fn4020(m, aY, 16826116)
	a = m.M
	b = m.StepsLeft
	ri = m.G1
	if ri == 1 {
		p = by
		q = bz
		r = bA
		s = bC
		t = bD
		u = bE
		v = bF
		w = bG
		x = aY
		y = bH
		z = bI
		A = bJ
		B = bK
		C = bL
		D = bM
		E = 12
		goto a
	}
	goto ba
bb:
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	m.StepsLeft = b - 1
	Fn3996(m, aZ, 7)
	a = m.M
	b = m.StepsLeft
	rl = m.G1
	if rl == 1 {
		p = bN
		q = bO
		r = bP
		s = bR
		t = bS
		u = bT
		v = aZ
		w = bU
		x = bV
		y = bW
		z = bX
		A = bY
		B = bZ
		C = b0
		D = b1
		E = 13
		goto a
	}
	goto bd
be:
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	m.StepsLeft = b - 1
	Fn3996(m, b2, 7)
	a = m.M
	b = m.StepsLeft
	ro = m.G1
	if ro == 1 {
		p = df
		q = dg
		r = dh
		s = dj
		t = dk
		u = dl
		v = dm
		w = b2
		x = dn
		y = do
		z = dp
		A = dq
		B = dr
		C = ds
		D = dt
		E = 14
		goto a
	}
	goto bg
bh:
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	m.StepsLeft = b - 1
	Fn3996(m, a0, 7)
	a = m.M
	b = m.StepsLeft
	rr = m.G1
	if rr == 1 {
		p = b3
		q = a0
		r = b4
		s = b6
		t = b7
		u = b8
		v = b9
		w = ca
		x = cb
		y = cc
		z = cd
		A = ce
		B = cf
		C = cg
		D = ch
		E = 15
		goto a
	}
	goto bj
bk:
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	ru = *(*int32)(unsafe.Add(a, _consts[7]))
	dJ = ru
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn3993(m, dJ, 16949339, 0)
	a = m.M
	b = m.StepsLeft
	rw = m.G1
	if rw == 1 {
		p = dJ
		q = du
		r = dv
		s = dx
		t = dy
		u = dz
		v = dA
		w = dB
		x = dC
		y = dD
		z = dE
		A = dF
		B = dG
		C = dH
		D = dI
		E = 16
		goto a
	}
	goto bo
bp:
	base.Wasm_trap_unreachable()
	for {
	}
br:
	rz = *(*int32)(unsafe.Add(a, _consts[7]))
	dK = rz
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn3993(m, dK, 16789466, 0)
	a = m.M
	b = m.StepsLeft
	rB = m.G1
	if rB == 1 {
		p = dK
		q = fb
		r = fc
		s = fe
		t = ff
		u = fg
		v = fh
		w = fi
		x = fj
		y = fk
		z = fl
		A = fm
		B = fn
		C = fo
		D = fp
		E = 17
		goto a
	}
	goto bu
bv:
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	rE = *(*int32)(unsafe.Add(a, uint32(fq)+4))
	*(*int32)(unsafe.Add(a, uint32(dL))) = rE
	rF = *(*int32)(unsafe.Add(a, _consts[7]))
	fr = rF
	goto by
bz:
	m.StepsLeft = b - 1
	Fn3993(m, fr, 16819710, dL)
	a = m.M
	b = m.StepsLeft
	rH = m.G1
	if rH == 1 {
		p = fr
		q = iN
		r = dL
		s = iP
		t = iQ
		u = iR
		v = iS
		w = iT
		x = iU
		y = iV
		z = fq
		A = iW
		B = iX
		C = iY
		D = iZ
		E = 18
		goto a
	}
	goto bA
bB:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn765(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var v, dY, dZ, d0, d1, d2, q, d3, d4, d5, d6, d7, d8, d9, ea, eb int32
	var b, r, b4, a3, as, Q, R, b5, a4, ec, ed, ee, ef, eg, eh, ei int32
	var at, ej, ek, b6, el, au, c, em, b7, b8, en, b9, ca, eo, ep, av int32
	var S, a5, f, eq, aw, er, es, et, cb, cc, cd, w, a6, ce, eu, x int32
	var T, ev, U, ew, ex, ey, ez, a7, a8, ax, a9, eA, eB, eC, ay, V int32
	var W, B, C, eD, cf, eE, eF, az, eG, eH, cg, aA, aB, ch, ci, cj int32
	var ck, cl, cm, cn, eI, aC, aD, X, n, o, eJ, l, D, eK, eL, co int32
	var ba, eM, cp, eN, bb, cq, eO, cr, eP, eQ, bc, eR, bd, cs, eS, ct int32
	var cu, cv, cw, cx, cy, eT, eU, aE, aF, aG, aH, aI, eV, Y, Z, aa int32
	var ab, H, eW, I, E, J, eX, eY, aJ, cz, cA, cB, be, bf, bg, eZ int32
	var aK, bh, bi, bj, e0, e1, e2, cC, cD, cE, bk, h, bl, i, ac, e3 int32
	var bm, e4, e5, cF, y, bn, e6, cG, e7, cH, cI, e8, e9, fa, aL, bo int32
	var bp, bq, fb, fc, fd, aM, ad, K, ae, L, fe, ff, cJ, fg, aN, fh int32
	var fi, aO, br, bs, cK, cL, cM, aP, aQ, aR, aS, aT, fj, fk, cN, cO int32
	var af, bt, ag, bu, fl, g, N, aU, cP, p, bv, s, bw, bx, ah, cQ int32
	var fm, fn, cR, t, by, bz, cS, cT, bA, cU, cV, bB, cW, ai, aj, cX int32
	var cY, cZ, c0, fo, F, aV, aW, fp, fq, fr, bC, fs, c1, ft, bD, c2 int32
	var fu, fv, fw, aX, fx, c3, c4, c5, c6, fy, c7, c8, fz, G, O, ak int32
	var e, aY, bE, fA, fB, fC, fD, fE, fF, fG, z, fH, c9, fI, bF, fJ int32
	var da, db, fK, fL, dc, dd, bG, de, fM, df, fN, al, am, dg, dh, di int32
	var fO, bH, bI, bJ, dj, bK, bL, dk, an, ao, ap, dl, dm, dn, do, dp int32
	var dq, dr, ds, dt, du, dv, dw, dx, fP, dy, dz, dA, dB, dC, dD, fQ int32
	var fR, bM, dE, dF, dG, dH, fS, fT, dI, dJ, dK, dL, dM, fU, bN, dN int32
	var fV, fW, bO, dO, bP, dP, bQ, dQ, dR, bR, bS, fX, dS, fY, fZ, f0 int32
	var f1, f2, f3, f4, dT, f5, f6, f7, f8, f9, ga, gb, dU, gc, gd, P int32
	var bT, ge, dV, gf, gg, gh, gi, gj, gk, gl, gm, dW, gn, gp, gq, gr int32
	var gs, gt, gu, A, aZ, a0, a1, a2, gv, gw, j, k, gx, dX, aq, ar int32
	var gy, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, gz, gA, gB, gC, gD int32
	var gE, u, gF, gG, gH int32
	_, _ = fx, gf
	v = 0
	dY = m.G1
	if dY == 2 {
		goto v
	}
	b = l0
	r = l1
	b4 = v
	a3 = v
	as = v
	Q = v
	R = v
	b5 = v
	a4 = v
w:
	ec = m.G1
	if ec == 2 {
		goto x
	}
	at = v
y:
	ej = m.G1
	if ej == 0 {
		goto z
	}
	au = b4
	c = b5
A:
	em = m.G1
	if em == 0 {
		goto B
	}
	av = au
	S = a3
	a5 = as
	f = a4
C:
	eq = m.G1
	if eq == 0 {
		goto D
	}
	aw = av
E:
	er = m.G1
	if er == 0 {
		goto F
	}
	cb = a5
G:
	cc = aw
	cd = S
	w = cb
	a6 = Q
	ce = R
H:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	eu = m.G1
	if eu == 0 {
		goto I
	}
	ay = cc
	V = cd
	W = w
	B = a6
	C = ce
J:
	eD = m.G1
	cf = 0
	if base.B2i32(eD == cf)|base.B2i32(at == cf) != 0 {
		goto K
	}
	az = ay
L:
	eG = m.G1
	if eG == 0 {
		goto M
	}
	cl = az
	cm = V
	cn = W
N:
	eI = m.G1
	if eI == 0 {
		goto O
	}
P:
	aC = cl
	aD = cm
	X = cn
	n = B
	o = C
g:
	eJ = m.G1
	if eJ == 0 {
		goto Q
	}
	cu = aC
	cv = aD
	cw = X
	cx = n
	cy = o
R:
	eT = m.G1
	if eT == 0 {
		goto S
	}
	aE = cu
	aF = cv
	aG = cw
	aH = cx
	aI = cy
h:
	eV = m.G1
	if eV == 0 {
		goto T
	}
U:
	Y = aE
	Z = aF
	aa = aG
	ab = aH
	H = aI
d:
	eW = m.G1
	if eW == 0 {
		goto V
	}
	aK = Y
	bh = Z
	bi = aa
	bj = ab
W:
	e0 = m.G1
	if e0 == 0 {
		goto X
	}
	cC = aK
	cD = bh
	cE = bj
Y:
	bk = cC
	h = cD
	bl = bi
	i = cE
	ac = H
Z:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	e3 = m.G1
	if e3 != 0 {
		goto aa
	}
	bm = bk & 1
ab:
	e4 = m.G1
	if e4 == 0 {
		goto ac
	}
	y = bm
	bn = bl
ad:
	e6 = m.G1
	if e6 == 0 {
		goto ae
	}
	aM = y
	ad = h
	K = bn
	ae = i
	L = ac
af:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(at == 1) != 0 {
		goto ag
	}
	aN = aM
ah:
	fh = m.G1
	if fh == 0 {
		goto ai
	}
	cK = aN
	cL = ad
	cM = ae
aj:
	aP = cK
	aQ = cL
	aR = K
	aS = cM
	aT = L
i:
	fj = m.G1
	if fj == 0 {
		goto ak
	}
	cN = aQ
al:
	cO = aP
	af = cN
	bt = aR
	ag = aS
	bu = aT
am:
	fl = m.G1
	if fl == 0 {
		goto an
	}
	do = cO
	dp = af
	dq = bt
	dr = ag
	ds = bu
ao:
	dt = do
	du = dp
	dv = dq
	dw = dr
	dx = ds
ap:
	fP = m.G1
	if fP == 0 {
		goto aq
	}
	dz = dt
	dA = du
	dB = dv
	dC = dw
	dD = dx
ar:
	fQ = m.G1
	if fQ == 0 {
		goto as
	}
	bM = dz
	dE = dA
	dF = dB
	dG = dC
	dH = dD
at:
	fS = m.G1
	if fS == 0 {
		goto au
	}
	dI = bM
	dJ = dE
	dK = dF
	dL = dG
	dM = dH
av:
	fU = m.G1
	if fU == 0 {
		goto aw
	}
	bO = b
	dO = r
	bP = dI
	dP = dJ
	bQ = dK
	dQ = dL
	dR = dM
	bR = c
	bS = f
ax:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(at == 2) != 0 {
		goto ay
	}
az:
	gu = m.G1
	if gu == 0 {
		goto aA
	}
	A = bO
	aZ = bP
	a0 = bQ
	a1 = bR
	a2 = bS
j:
	gv = m.G1
	if gv == 0 {
		goto aB
	}
aC:
	j = a1
	k = a2
a:
	gx = m.G1
	if gx != 0 {
		goto aD
	}
	dX = 0
aE:
	aq = j
	ar = dX
e:
	gy = m.G1
	if gy == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 36
	d2 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(d2)))
	d3 = *(*int32)(unsafe.Add(a, uint32(q)))
	d4 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	d6 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	d7 = *(*int32)(unsafe.Add(a, uint32(q)+20))
	d8 = *(*int32)(unsafe.Add(a, uint32(q)+24))
	d9 = *(*int32)(unsafe.Add(a, uint32(q)+28))
	ea = *(*int32)(unsafe.Add(a, uint32(q)+32))
	eb = *(*int32)(unsafe.Add(a, uint32(q)+4))
	b = d3
	r = eb
	b4 = d4
	a3 = d5
	as = d6
	Q = d7
	R = d8
	b5 = d9
	a4 = ea
	goto w
k:
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = b3
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD + 4
	gE = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(u))) = bU
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bW
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bX
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = bY
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = bZ
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = b0
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = b1
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = b2
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH + 36
	m.StepsLeft = d
	return 0
x:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	at = ei
	goto y
z:
	ek = m.G0
	b6 = ek - 16
	m.G0 = b6
	el = *(*int32)(unsafe.Add(a, uint32(b)+44))
	au = base.B2i32(el == 0)
	c = b6
	goto A
B:
	if au != 0 {
		bO = b
		dO = r
		bP = au
		dP = a3
		bQ = as
		dQ = Q
		dR = R
		bR = c
		bS = a4
		goto ax
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if b7 == 0 {
		b9 = as
		goto o
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	en = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if b8 != en {
		b9 = b8
		goto o
	}
	aq = c
	ar = 1
	goto e
o:
	ca = 1
	eo = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(r) <= uint32(eo) {
		aq = c
		ar = ca
		goto e
	}
	ep = *(*int32)(unsafe.Add(a, uint32(b)+104))
	av = b7
	S = ep
	a5 = b9
	f = ca
	goto C
D:
	if S != 0 {
		Y = av
		Z = S
		aa = a5
		ab = Q
		H = R
		goto d
	}
	aw = base.B2i32(av == 0)
	goto E
F:
	if aw != 0 {
		et = *(*int32)(unsafe.Add(a, uint32(b)+100))
		cb = et
		goto G
	}
	es = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aC = aw
	aD = S
	X = es
	n = Q
	o = R
	goto g
I:
	x = *(*int32)(unsafe.Add(a, uint32(b)+96))
	T = w - x
	ev = base.B2i32(2 < T)
	if 2 < T {
		aC = ev
		aD = x
		X = w
		n = a6
		o = T
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	if x != U {
		goto aG
	}
	ew = *(*int32)(unsafe.Add(a, uint32(b)+92))
aH:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if base.B2i32(w == ew) != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
		goto aH
	}
aG:
	if uint32(w) <= uint32(x) {
		a7 = x
		a8 = w
		ax = U
		goto p
	}
	if uint32(x) <= uint32(U) {
		a7 = x
		a8 = w
		ax = U
		goto p
	}
	if T != 0 {
		goto aI
	}
aJ:
	ex = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ez = *(*int32)(unsafe.Add(a, uint32(b)+88))
	a7 = ex
	a8 = ey
	ax = ez
p:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ax
	a9 = a8 + (ax - a7)
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a9
	eA = *(*int32)(unsafe.Add(a, uint32(b)+48))
	eB = *(*int32)(unsafe.Add(a, uint32(b)+92))
	eC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ay = a9
	V = eA
	W = eB - a9
	B = c + 8
	C = eC
	goto J
aI:
	base.MemoryCopy(m, U, x, T)
	goto aJ
K:
	m.StepsLeft = d - 1
	eE = m.T0[C].(func(*base.Module, int32, int32, int32, int32) int32)(m, V, ay, W, B)
	a = m.M
	d = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		bU = b
		bV = r
		bW = ay
		bX = V
		bY = W
		bZ = B
		b0 = C
		b1 = c
		b2 = f
		b3 = 0
		goto k
	}
	az = eE
	goto L
M:
	eH = base.B2i32(az == 0)
	if az == 0 {
		cu = eH
		cv = V
		cw = W
		cx = B
		cy = C
		goto R
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aB = cg + aA
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aB
	ch = 0
	ci = base.B2i32(cg == ch)
	if ci != ch {
		cl = ci
		cm = aA
		cn = aB
		goto N
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ck = base.B2i32(cj == 0)
	if cj == 0 {
		cc = ck
		cd = aA
		w = aB
		a6 = B
		ce = C
		goto H
	}
	aC = ck
	aD = aA
	X = aB
	n = B
	o = C
	goto g
O:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 1
	goto P
Q:
	l = *(*int32)(unsafe.Add(a, uint32(b)+96))
	D = X - l
	eK = base.B2i32(D < 2)
	if D < 2 {
		aE = l
		aF = D
		aG = eK
		aH = n
		aI = o
		goto h
	}
	eL = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	co = base.B2i32(eL != 65279)
	if co == 0 {
		goto aK
	}
	eN = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	bb = base.B2i32(eN != 65534)
	if bb == 0 {
		goto aL
	}
	eP = base.B2i32(D == 2)
	if D == 2 {
		aE = l
		aF = eP
		aG = bb
		aH = n
		aI = o
		goto h
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(l+2))))
	bc = eQ ^ 191
	eR = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	bd = bc | (eR ^ 48111)
	if bd != 0 {
		aE = l
		aF = bd
		aG = bc
		aH = n
		aI = o
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	cs = 3
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l + cs
	eS = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ct = eS + cs
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ct
	Y = ct
	Z = bd
	aa = bc
	ab = n
	H = o
	goto d
aK:
	ba = 2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l + ba
	eM = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cp = eM + ba
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cp
	Y = cp
	Z = D
	aa = co
	ab = n
	H = o
	goto d
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 3
	cq = 2
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l + cq
	eO = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cr = eO + cq
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cr
	Y = cr
	Z = D
	aa = bb
	ab = n
	H = o
	goto d
S:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16824198
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	eU = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eU
	j = c
	k = f
	goto a
T:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	goto U
V:
	I = *(*int32)(unsafe.Add(a, uint32(b)+80))
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	J = *(*int32)(unsafe.Add(a, uint32(b)+68))
	eX = base.B2i32(uint32(E) <= uint32(J))
	if uint32(E) <= uint32(J) {
		be = eX
		goto q
	}
	eY = base.B2i32(uint32(I) <= uint32(E))
	if uint32(I) <= uint32(E) {
		be = eY
		goto q
	}
	aJ = I - E
	cz = 0
	cA = base.B2i32(aJ == cz)
	if cA == cz {
		goto aM
	}
aN:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cB + aJ
	bf = aJ
	bg = cA
r:
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aK = base.B2i32(uint32(r) <= uint32(eZ))
	bh = bf
	bi = J
	bj = bg
	goto W
q:
	if E != I {
		bf = I
		bg = be
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	bf = I
	bg = be
	goto r
aM:
	base.MemoryCopy(m, J, E, aJ)
	goto aN
X:
	if aK != 0 {
		dt = aK
		du = bh
		dv = bi
		dw = bj
		dx = H
		goto ap
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cC = 0
	cD = e2
	cE = e1
	goto Y
aa:
	bm = bk
	goto ab
ac:
	if bm == 0 {
		goto aO
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	cF = *(*int32)(unsafe.Add(a, uint32(b)+88))
	y = cF
	bn = base.B2i32(h != cF)
	goto ad
aO:
	e5 = base.B2i32(h != i)
	if h != i {
		cO = e5
		af = h
		bt = bl
		ag = i
		bu = ac
		goto am
	}
	goto aP
ae:
	if bn == 0 {
		goto aQ
	}
aR:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cH != 0 {
		aP = y
		aQ = h
		aR = cH
		aS = i
		aT = ac
		goto i
	}
	if uint32(h) <= uint32(y) {
		aL = y
		bo = h
		bp = i
		goto s
	}
	if uint32(i) <= uint32(h) {
		aL = y
		bo = h
		bp = i
		goto s
	}
	cI = i - h
	if cI != 0 {
		goto aS
	}
aT:
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	fa = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aL = e9
	bo = fa
	bp = e8
s:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aL
	bq = bp + (aL - bo)
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bq
	fb = *(*int32)(unsafe.Add(a, uint32(b)+48))
	fc = *(*int32)(unsafe.Add(a, uint32(b)+92))
	fd = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aM = bq
	ad = fb
	K = fc - bq
	ae = c + 12
	L = fd
	goto af
aQ:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+92))
	e7 = base.B2i32(i == cG)
	if i == cG {
		aP = y
		aQ = h
		aR = e7
		aS = i
		aT = ac
		goto i
	}
	goto aR
aS:
	base.MemoryCopy(m, y, h, cI)
	goto aT
ag:
	m.StepsLeft = d - 1
	ff = m.T0[L].(func(*base.Module, int32, int32, int32, int32) int32)(m, ad, aM, K, ae)
	a = m.M
	d = m.StepsLeft
	cJ = 1
	fg = m.G1
	if fg == cJ {
		bU = b
		bV = r
		bW = aM
		bX = ad
		bY = K
		bZ = ae
		b0 = L
		b1 = c
		b2 = f
		b3 = cJ
		goto k
	}
	aN = ff
	goto ah
ai:
	fi = base.B2i32(aN == 0)
	if aN == 0 {
		dz = fi
		dA = ad
		dB = K
		dC = ae
		dD = L
		goto ar
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	br = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bs = aO + br
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bs
	if aO != 0 {
		aP = aO
		aQ = br
		aR = K
		aS = bs
		aT = L
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 1
	cK = aO
	cL = br
	cM = bs
	goto aj
ak:
	fk = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cN = fk
	goto al
an:
	if af != ag {
		goto aU
	}
	bJ = af
	dj = bt
	bK = ag
	bL = bu
aV:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dk != 0 {
		dI = dk
		dJ = bJ
		dK = dj
		dL = bK
		dM = bL
		goto av
	}
	an = bJ
	ao = bK
	ap = bL
l:
	dl = 1
	dm = *(*int32)(unsafe.Add(a, uint32(b)+84))
	dn = base.B2i32(uint32(dm) < uint32(r))
	if uint32(dm) < uint32(r) {
		bk = dl
		h = an
		bl = dn
		i = ao
		ac = ap
		goto Z
	}
	do = dl
	dp = an
	dq = dn
	dr = ao
	ds = ap
	goto ao
aU:
	g = af
	N = ag
aW:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	aU = N - g
	cP = 0
	p = *(*int32)(unsafe.Add(a, uint32(b)+104))
	switch p - 1 {
	case 0:
		goto aX
	case 1, 2:
		goto aY
	default:
		e = cP
		aY = cP
		bE = p
	}
t:
	fA = base.B2i32(65535 < uint32(e))
	if 65535 < uint32(e) {
		z = bE
		goto b
	}
	fB = base.B2i32(uint32(e-57344) < 8190)
	if uint32(e-57344) < 8190 {
		z = fB
		goto b
	}
	fC = base.B2i32(uint32(e-160) < 55136)
	if uint32(e-160) < 55136 {
		z = fC
		goto b
	}
	fD = base.B2i32(e == 133)
	if e == 133 {
		z = fD
		goto b
	}
	fE = base.B2i32(uint32(e-32) < 95)
	if uint32(e-32) < 95 {
		z = fE
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16896452
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	fF = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fF
	j = c
	k = f
	goto a
aZ:
	bJ = bH
	dj = di
	bK = bI
	bL = am
	goto aV
c:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+80))
	dh = 1
	di = dg + dh
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = di
	*(*uint8)(unsafe.Add(a, uint32(dg))) = uint8(al)
	fO = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fO + dh
	bH = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bH != bI {
		g = bH
		N = bI
		goto aW
	}
	goto aZ
b:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g + aY
	fH = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fH + aY
	if uint32(e) <= 127 {
		al = e
		am = z
		goto c
	}
	if uint32(e) <= 2047 {
		goto a0
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bF + 1
	if fA == 0 {
		goto a1
	}
	fL = int32(uint32(e)>>18) - 16
	*(*uint8)(unsafe.Add(a, uint32(bF))) = uint8(fL)
	dc = *(*int32)(unsafe.Add(a, uint32(b)+80))
	dd = 1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dc + dd
	bG = 63
	de = 128
	fM = int32(uint32(e)>>12)&bG | de
	*(*uint8)(unsafe.Add(a, uint32(dc))) = uint8(fM)
	df = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = df + dd
	fN = int32(uint32(e)>>6)&bG | de
	*(*uint8)(unsafe.Add(a, uint32(df))) = uint8(fN)
	al = e&bG | -128
	am = z
	goto c
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g + O
	fG = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fG + O
	al = G
	am = ak
	goto c
m:
	if 13 < uint32(G) {
		e = G
		aY = O
		bE = ak
		goto t
	}
	if int32(1)<<(uint(G)%32)&9728 != 0 {
		goto a2
	}
	e = G
	aY = O
	bE = ak
	goto t
aY:
	if uint32(aU) <= 1 {
		goto a3
	}
	bC = 2
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(g+base.B2i32(p == bC)))))
	c1 = fs << 8
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(g+base.B2i32(p != bC)))))
	bD = c1 | ft
	c2 = c1 & 64512
	if c2 != 55296 {
		goto a4
	}
	if uint32(aU) <= 3 {
		goto a5
	}
	aX = 2
	fx = base.B2i32(p != aX)
	if p != aX {
		goto a6
	}
	c3 = 3
a7:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c3+g))))
	c5 = c4 << 8
	if p != aX {
		goto a8
	}
	c6 = 2
a9:
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(g+c6))))
	c7 = c5 | fy
	if c4&252 != 220 {
		goto ba
	}
	G = bD<<10&1047552 | c7&1023 + 65536
	O = 4
	ak = c5
	goto m
aX:
	bv = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	s = bv & 255
	bw = base.B2i32(0 <= bv)
	if 0 <= bv {
		F = s
		aV = 1
		aW = bw
		goto f
	}
	if s&224 != 192 {
		goto bb
	}
	if 1 < uint32(aU) {
		goto bc
	}
	cQ = bw
bd:
	fm = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if fm == 0 {
		an = g
		ao = N
		ap = cQ
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16889243
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	fn = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fn
	j = c
	k = f
	goto a
f:
	if base.B2i32(F&8386560 != 55296)&base.B2i32(uint32(F) <= 1114111) != 0 {
		G = F
		O = aV
		ak = aW
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16828005
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	fp = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fp
	j = c
	k = f
	goto a
n:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if bz&192 != 128 {
		goto be
	}
	cS = by << 6
	cT = cS | bz&63
	if t == 2 {
		ai = cS
		aj = cT
		goto u
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if bA&192 != 128 {
		goto bf
	}
	cU = cT << 6
	cV = cU | bA&63
	if t == 3 {
		ai = cU
		aj = cV
		goto u
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	if bB&192 != 128 {
		goto bg
	}
	cW = cV << 6
	ai = cW
	aj = cW | bB&63
u:
	cX = 2
	if base.B2i32(t == cX)&base.B2i32(127 < uint32(ai)) != 0 {
		F = aj
		aV = cX
		aW = t
		goto f
	}
	cY = 3
	if base.B2i32(t == cY)&base.B2i32(2047 < uint32(ai)) != 0 {
		F = aj
		aV = cY
		aW = t
		goto f
	}
	cZ = 4
	c0 = base.B2i32(t != cZ)
	if base.B2i32(c0 == 0)&base.B2i32(65535 < uint32(ai)) != 0 {
		F = aj
		aV = cZ
		aW = c0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16889520
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	fo = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fo
	j = c
	k = f
	goto a
bh:
	if s&248 == 240 {
		goto bi
	}
	cR = 0
bj:
	t = ah
	by = cR
	goto n
bc:
	t = 2
	by = s & 31
	goto n
bb:
	bx = s & 240
	if bx == 224 {
		goto bk
	}
	if s&248 != 240 {
		bM = s
		dE = g
		dF = bx
		dG = N
		dH = bw
		goto at
	}
	ah = 4
bl:
	if uint32(aU) < uint32(ah) {
		cQ = ah
		goto bd
	}
	if bx != 224 {
		goto bh
	}
	t = ah
	by = s & 15
	goto n
bk:
	ah = 3
	goto bl
bi:
	cR = s & 7
	goto bj
be:
	A = b
	aZ = 1
	a0 = bz
	a1 = c
	a2 = f
	goto j
bf:
	A = b
	aZ = 2
	a0 = bA
	a1 = c
	a2 = f
	goto j
bg:
	A = b
	aZ = 3
	a0 = bB
	a1 = c
	a2 = f
	goto j
a3:
	fq = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if fq == 0 {
		an = g
		ao = N
		ap = p
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16828129
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	fr = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fr
	j = c
	k = f
	goto a
a4:
	if c2 != 56320 {
		G = bD
		O = bC
		ak = p
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16910686
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	fu = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fu
	j = c
	k = f
	goto a
a5:
	fv = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if fv == 0 {
		an = g
		ao = N
		ap = p
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16825802
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	fw = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fw
	j = c
	k = f
	goto a
a6:
	c3 = aX
	goto a7
a8:
	c6 = 3
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c7
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16910688
	c8 = 2
	*(*int32)(unsafe.Add(a, uint32(b))) = c8
	fz = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fz + c8
	j = c
	k = f
	goto a
a0:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c9 + 1
	fI = int32(uint32(e)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(c9))) = uint8(fI)
	al = e&63 | -128
	am = z
	goto c
a1:
	fJ = int32(uint32(e)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(bF))) = uint8(fJ)
	da = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = da + 1
	db = 63
	fK = int32(uint32(e)>>6)&db | 128
	*(*uint8)(unsafe.Add(a, uint32(da))) = uint8(fK)
	al = e&db | -128
	am = z
	goto c
aq:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if uint32(dy) < 2147483647 {
		aq = c
		ar = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dy
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16858833
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	j = c
	k = f
	goto a
as:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16824198
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	fR = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fR
	j = c
	k = f
	goto a
au:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16795324
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	fT = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fT
	j = c
	k = f
	goto a
aw:
	bN = 1
	dN = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dN + bN
	fV = 0
	*(*uint8)(unsafe.Add(a, uint32(dN))) = uint8(fV)
	fW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fW + bN
	aq = c
	ar = bN
	goto e
ay:
	dS = 0
	fY = m.G1
	if fY == 2 {
		goto bm
	}
	dT = dS
bn:
	f5 = m.G1
	if f5 == 2 {
		goto bo
	}
	dU = dS
bp:
	gc = m.G1
	if gc == 0 {
		goto bq
	}
	bT = dT
br:
	ge = m.G1
	dV = 0
	if base.B2i32(ge == dV)|base.B2i32(dU == dV) != 0 {
		goto bs
	}
bt:
	gh = m.G1
	if gh == 0 {
		goto bu
	}
bv:
	gt = m.G1
	if gt == 1 {
		bU = bO
		bV = dO
		bW = bP
		bX = dP
		bY = bQ
		bZ = dQ
		b0 = dR
		b1 = bR
		b2 = bS
		b3 = 2
		goto k
	}
	goto az
bm:
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 - 4
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	dT = f4
	goto bn
bw:
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = 0
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	dW = 4
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + dW
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = bT
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + dW
	goto bv
bo:
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 - 4
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	dU = gb
	goto bp
bq:
	gd = m.G0
	P = gd - 16
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = 146
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = 16829827
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = 16908740
	*(*int32)(unsafe.Add(a, uint32(P))) = 16828709
	bT = P
	goto br
bs:
	m.StepsLeft = d - 1
	gf = Fn9809(m, 18694048, 17011899, bT)
	a = m.M
	d = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		goto bw
	}
	goto bt
bu:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = a0
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 16795256
	*(*int32)(unsafe.Add(a, uint32(A))) = 2
	gw = *(*int32)(unsafe.Add(a, uint32(A)+108))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = aZ + gw
	goto aC
aD:
	dX = k
	goto aE
aF:
	m.G0 = aq + 16
	m.StepsLeft = d
	return ar
}
func Fn1075(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, hP, hQ, hR, hS, hT, n, hU, hV, hW, hX, hY, hZ, h0, h1, h2 int32
	var h3, h4, h5, h6, h7, h8, h9, W, e, c4, c5, eC, c6, eD, c7, eE int32
	var c8, eF, c9, eG, da, ab, I, ia, ib, ic, id, ie, ig, ih, j, ii int32
	var eH, eI, ij, ik, il, N, db, h, aY, X, im, bX, dc, in, dd, bY int32
	var de, io, eJ, eK, ip, iq, ir, is, it, eL, iu, iv, bZ, eM, iw, df int32
	var ix, iy, iz, iA, iB, iC, iD, iE, eN, iF, iG, dg, iH, eO, iI, iJ int32
	var dh, iK, iL, iM, iN, iO, iP, eP, iQ, iR, iS, eQ, iT, eR, eS, eT int32
	var eU, d, iU, di, aZ, dj, dk, eV, iV, iW, b0, dl, ax, J, k, g int32
	var i, f, iX, eW, iY, b1, b2, iZ, i0, i1, a0, a1, i2, eX, i3, eY int32
	var i4, i5, i6, i7, i8, eZ, i9, ja, b3, e0, jb, dm, jc, jd, je, jf int32
	var jg, jh, ji, jj, e1, jk, jl, dn, jm, e2, jn, jo, do, jp, jq, jr int32
	var js, jt, ju, e3, jv, jw, jx, e4, e5, jy, e6, b4, jz, jA, jB, a2 int32
	var jC, jD, e7, e8, e9, dp, K, jE, jF, fa, jG, fb, jH, jI, a3, fc int32
	var fd, jJ, fe, dq, dr, a4, b5, a5, b6, a6, jK, ff, jL, b7, jM, jN int32
	var jO, jP, jQ, b8, jR, jS, jT, jU, b9, ds, dt, fg, jV, jW, jX, jY int32
	var jZ, j0, j1, fh, j2, j3, j4, du, dv, j5, fi, j6, j7, fj, j8, j9 int32
	var ka, kb, kc, kd, ke, ca, kf, kg, kh, fk, ki, dw, kj, cb, kk, kl int32
	var km, dx, kn, ak, a7, dy, aE, l, ac, ko, kp, a8, kq, cc, fl, kr int32
	var fm, fn, fo, ks, kt, fp, O, cd, aF, P, ku, kv, kw, ce, a9, kx int32
	var fq, cf, fr, dz, cg, dA, ky, fs, kz, kA, kB, kC, kD, ft, kE, kF int32
	var ch, fu, kG, dB, kH, kI, kJ, kK, kL, kM, kN, kO, fv, kP, kQ, dC int32
	var kR, fw, kS, kT, dD, kU, kV, kW, kX, kY, kZ, fx, k0, k1, k2, fy int32
	var k3, fz, ba, ci, cj, k4, k5, k6, bb, k7, k8, fA, fB, fC, dE, ay int32
	var dF, dG, bc, k9, Y, ck, al, la, fD, bd, fE, fF, be, lb, fG, bf int32
	var fH, fI, bg, lc, dH, bh, fJ, fK, bi, ld, fL, fM, Q, R, am, le int32
	var cl, dI, lf, fN, fO, fP, fQ, dJ, dK, cm, aG, aH, cn, fR, lg, fS int32
	var fT, co, dL, lh, fU, li, cp, dM, cq, fV, lj, lk, dN, dO, ll, dP int32
	var lm, dQ, bj, bk, bl, an, bm, cr, ln, fW, lo, cs, lp, lq, lr, ls int32
	var lt, ct, lu, lv, lw, lx, cu, dR, dS, fX, ly, lz, lA, lB, lC, lD int32
	var lE, fY, lF, lG, lH, dT, dU, lI, fZ, lJ, lK, f0, lL, lM, lN, lO int32
	var lP, lQ, lR, cv, lS, lT, lU, f1, lV, dV, lW, cw, lX, cx, lY, lZ int32
	var l2, f2, f3, bn, l3, f4, f5, cy, l4, f6, f7, aI, f8, f9, bo, ad int32
	var ae, ga, bp, bq, l5, gb, az, H, gc, gd, l6, l7, l8, ge, af, ao int32
	var gf, l9, gg, br, gh, gi, bs, ma, gj, bt, gk, gl, bu, mb, dW, bv int32
	var gm, gn, bw, mc, gp, gq, S, T, ap, md, cz, dX, me, gr, gs, gt int32
	var gu, dY, dZ, cA, aJ, aK, cB, gv, mf, gw, gx, cC, G, d0, mg, mh int32
	var mi, aA, mj, mk, gy, d1, gz, ml, cD, mm, gA, d2, gB, mn, gC, mo int32
	var gD, mp, gE, gF, gG, gH, bx, by, Z, bz, aL, mq, gI, gJ, mr, gK int32
	var d3, d4, bA, cE, bB, cF, bC, ms, gL, mt, cG, mu, mv, mw, mx, my int32
	var cH, mz, mA, mB, mC, cI, d5, d6, gM, mD, mE, mF, mG, mH, mI, mJ int32
	var gN, mK, mL, mM, d7, d8, mN, gO, mO, mP, gP, mQ, mR, mS, mT, mU int32
	var mV, mW, cJ, mX, mY, mZ, gQ, m0, d9, m1, cK, m2, m3, m4, ea, m5 int32
	var ag, gR, c, U, o, gS, L, bD, aB, bE, m6, gT, m7, aq, cL, m8 int32
	var eb, m9, na, nb, gU, aC, aa, gV, gW, nc, gX, nd, ne, gY, ec, ed int32
	var gZ, nf, ng, g0, ee, g1, g2, bF, aM, nh, g3, ni, nj, nk, cM, nl int32
	var g4, nm, g5, ef, nn, cN, g6, eg, eh, no, g7, g8, g9, ha, np, hb int32
	var nq, nr, cO, ei, ar, hc, hd, cP, he, ej, ek, hf, ns, el, hg, hh int32
	var hi, em, en, aN, aO, nt, aP, hj, nu, nv, hk, nw, hl, hm, eo, hn int32
	var ho, hp, hq, hr, hs, as, ht, aQ, at, au, hu, cQ, V, cR, hv, nx int32
	var av, ny, aR, ep, cS, nz, nA, hw, eq, nB, nC, cT, nD, cU, er, es int32
	var bG, bH, bI, bJ, nE, nF, nG, aw, nH, hx, nI, hy, hz, hA, bK, bL int32
	var bM, bN, bO, bP, bQ, bR, bS, nJ, hB, bT, bU, bV, ah, aS, aT, aU int32
	var aD, aV, aW, aX, nK, nL, et, hC, nM, hD, cV, nN, eu, cW, cX, cY int32
	var ev, ew, hE, hF, nO, cZ, nP, nQ, nR, nS, nT, c0, nU, nV, nW, nX int32
	var c1, ex, ey, hG, nY, nZ, n0, n1, n2, n3, n4, hH, n5, n6, n7, ez int32
	var eA, n8, hI, n9, oa, hJ, ob, oc, od, oe, of, og, oh, c2, oi, oj int32
	var ok, hK, ol, eB, om, c3, on, oo, op, hL, ai, aj, oq, hM, hN, or int32
	var os, hO, ot, bW, ou, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, ov, ow, ox, oy, oz, oA, E, oB, oC, oD int32
	F = 0
	hP = m.G1
	if hP == 2 {
		goto H
	}
	W = l0
	e = l1
	c4 = F
	c5 = F
	eC = F
	c6 = F
	eD = F
	c7 = F
	eE = F
	c8 = F
	eF = F
	c9 = F
	eG = F
	da = F
	ab = F
	I = F
I:
	ia = m.G1
	if ia == 2 {
		goto J
	}
	j = F
K:
	ii = m.G1
	if ii == 0 {
		goto L
	}
	N = eC
	db = eD
	h = eE
	aY = eF
	X = eG
M:
	im = m.G1
	if im == 0 {
		goto N
	}
	dd = c4
	bY = c6
	de = db
O:
	io = m.G1
	eJ = 0
	if base.B2i32(io == eJ)|base.B2i32(j == eJ) != 0 {
		goto P
	}
	eR = aY
Q:
	eS = dd
	eT = bY
	eU = de
	d = eR
R:
	iU = m.G1
	if iU == 0 {
		goto S
	}
	dl = eS
	ax = c5
	J = eU
	k = c7
	g = c8
	i = c9
	f = da
T:
	iX = m.G1
	if iX == 0 {
		goto U
	}
	b1 = dl
	b2 = eT
V:
	iZ = m.G1
	if iZ == 0 {
		goto W
	}
	a0 = b1
	a1 = b2
X:
	i2 = m.G1
	if a1 != 0 {
		goto Y
	}
	eX = 1
Z:
	if eX != 0 {
		goto aa
	}
	b4 = a1
ab:
	jz = m.G1
	if base.B2i32(jz == 0)|base.B2i32(j == 2) != 0 {
		goto ac
	}
	a2 = b4
ad:
	jC = m.G1
	if jC == 0 {
		goto ae
	}
	e8 = a0
	e9 = a2
af:
	dp = e8
	K = e9
l:
	jE = m.G1
	if jE == 0 {
		goto ag
	}
	a4 = W
	b5 = dp
	a5 = ax
	b6 = N
	a6 = J
ah:
	jK = m.G1
	if a6 != 0 {
		goto ai
	}
	ff = 1
aj:
	if ff != 0 {
		goto ak
	}
	cb = b5
al:
	kk = m.G1
	if base.B2i32(kk == 0)|base.B2i32(j == 4) != 0 {
		goto am
	}
	dx = cb
an:
	kn = m.G1
	if kn == 0 {
		ai = dx
		aj = K
		goto b
	}
	ak = a4
	a7 = dx
	dy = a5
	aE = b6
	l = K
	ac = a6
m:
	ko = m.G1
	if ko == 0 {
		goto ao
	}
	a8 = dy
ap:
	kq = m.G1
	if kq == 0 {
		goto aq
	}
	O = a7
	cd = a8
	aF = aE
	P = ab
ar:
	ku = m.G1
	if ku == 0 {
		goto as
	}
	ce = cd
	a9 = k
at:
	kx = m.G1
	if kx == 0 {
		goto au
	}
	dz = ce
	cg = h
	dA = I
av:
	ky = m.G1
	if base.B2i32(ky == 0)|base.B2i32(j == 5) != 0 {
		goto aw
	}
	fz = dz
ax:
	ba = fz
	ci = cg
	cj = dA
n:
	k4 = m.G1
	if base.B2i32(k4 == 0)|base.B2i32(j == 6) != 0 {
		goto ay
	}
	bb = ba
az:
	k7 = m.G1
	if k7 == 0 {
		goto aA
	}
	fB = l
	fC = a9
aB:
	dE = bb
	ay = fB
	dF = fC
	dG = ci
	bc = cj
o:
	k9 = m.G1
	if k9 == 0 {
		goto aC
	}
	bj = ak
	bk = dE
	bl = aF
	an = ay
	bm = dF
	cr = dG
aD:
	ln = m.G1
	if bm != 0 {
		goto aE
	}
	fW = 1
aF:
	if fW != 0 {
		goto aG
	}
	cw = O
aH:
	lX = m.G1
	if lX != 0 {
		goto aI
	}
	cx = cw + (P - bj)
aJ:
	lY = m.G1
	if base.B2i32(lY == 0)|base.B2i32(j == 8) != 0 {
		goto aK
	}
	f2 = cw
aL:
	f3 = cx
	bn = f2
aM:
	l3 = m.G1
	if l3 == 0 {
		goto aN
	}
	aI = f3
	f8 = bn
	f9 = bk
	bo = bl
	ad = an
	ae = bm
	ga = cr
	bp = P
	bq = bc
aO:
	l5 = m.G1
	if l5 == 0 {
		goto aP
	}
	gb = f8
	az = ga
aQ:
	H = gb
	gc = f9
	gd = ac
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l6 = m.G1
	if l6 == 0 {
		goto aS
	}
	G = gc
	d0 = gd
aT:
	mg = m.G1
	if base.B2i32(mg == 0)|base.B2i32(j == 9) != 0 {
		goto aU
	}
	aA = H
aV:
	mj = m.G1
	if mj == 0 {
		goto aW
	}
	d1 = d0
aX:
	gz = 0
	ml = m.G1
	if ml == gz {
		bx = aI
		by = G
		Z = ad
		bz = d1
		aL = gz
		goto g
	}
	cD = d1
aY:
	mm = m.G1
	if mm != 0 {
		goto aZ
	}
	gA = 1
	d2 = G + gA
	gB = 0
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+8)))
	gC = mn & gA
	if gC == gB {
		bx = gC
		by = G
		Z = d2
		bz = cD
		aL = gB
		goto g
	}
	mo = base.B2i32(uint32(G) <= uint32(ae))
	if uint32(G) <= uint32(ae) {
		bx = mo
		by = G
		Z = d2
		bz = cD
		aL = -1
		goto g
	}
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(G-1))))
	mp = base.B2i32(gD == 13)
	if gD == 13 {
		goto a0
	}
	gE = -1
a1:
	gF = mp
	gG = d2
	gH = gE
a2:
	bx = gF
	by = G
	Z = gG
	bz = cD
	aL = gH
g:
	mq = m.G1
	if mq == 0 {
		goto a3
	}
	bA = bx
	cE = aL
	bB = by
	cF = bo
	bC = bz
a4:
	ms = m.G1
	if bC != 0 {
		goto a5
	}
	gL = 1
a6:
	if gL != 0 {
		goto a7
	}
	cK = cE
a8:
	m2 = m.G1
	if base.B2i32(m2 == 0)|base.B2i32(j == 11) != 0 {
		goto a9
	}
	ea = cK
ba:
	m5 = m.G1
	if m5 == 0 {
		ai = ea
		aj = Z
		goto b
	}
	ag = bA
	gR = ea
	c = bB
	U = cF
	o = Z
	gS = bC
	L = ae
	bD = az
	aB = bp
	bE = bq
bb:
	m6 = m.G1
	if m6 == 0 {
		goto bc
	}
	aq = gR
	cL = gS
bd:
	m8 = m.G1
	if m8 == 0 {
		goto be
	}
	eb = cL
bf:
	m9 = m.G1
	if m9 == 0 {
		goto bg
	}
	gU = aq
	aC = eb
bh:
	aa = gU
	gV = bD
	gW = bE
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nc = m.G1
	if nc == 0 {
		goto bj
	}
	bF = gV
	aM = gW
bk:
	nh = m.G1
	if bF != 0 {
		goto bl
	}
	g3 = 1
bm:
	if g3 == 0 {
		ef = bF
		goto p
	}
	ni = m.G1
	if base.B2i32(ni == 0)|base.B2i32(j == 12) != 0 {
		goto bn
	}
	cM = bF
bo:
	nl = m.G1
	if nl == 0 {
		goto bp
	}
	ef = cM
p:
	nn = m.G1
	if nn == 0 {
		goto bq
	}
	eg = aa
	eh = ef
br:
	no = m.G1
	if no == 0 {
		bK = eg
		bL = U
		bM = aC
		bN = eh
		bO = g
		bP = i
		bQ = f
		bR = aB
		bS = aM
		goto h
	}
	g7 = eg
	g8 = aC
	g9 = eh
	ha = aM
bs:
	np = m.G1
	if np == 0 {
		goto bt
	}
	hq = g7
	hr = U
	hs = g8
	as = g9
	ht = g
	aQ = i
	at = aB
	au = ha
bu:
	hu = hq
	cQ = hr
	V = hs
	cR = ht
	hv = f
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nx = m.G1
	if nx == 0 {
		goto bw
	}
	bG = hu
	bH = cQ
	bI = cR
	bJ = hv
bx:
	nE = m.G1
	if base.B2i32(nE == 0)|base.B2i32(j == 13) != 0 {
		goto by
	}
	aw = V
bz:
	nH = m.G1
	if nH == 0 {
		goto bA
	}
	hA = bG
bB:
	bK = hA
	bL = bH
	bM = aw
	bN = as
	bO = bI
	bP = aQ
	bQ = bJ
	bR = at
	bS = au
h:
	nJ = m.G1
	if nJ != 0 {
		goto bC
	}
	hB = 0
bD:
	bT = ag
	bU = bK
	bV = bL
	ah = o
	aS = bM
	aT = bN
	aU = bO
	aD = hB
	aV = bQ
	aW = bR
	aX = bS
i:
	nK = m.G1
	nL = m.G1
	if nL != 0 {
		goto bE
	}
	et = ah - (L + aD)
	hC = *(*int32)(unsafe.Add(a, uint32(e)))
	nM = *(*int32)(unsafe.Add(a, uint32(hC)+12))
	hD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cV = nM - hD
	nN = base.B2i32(et < cV)
	if et < cV {
		goto bF
	}
	eu = cV
bG:
	cW = hC
	cX = eu
	cY = hD
	ev = cV
	ew = nN
	hE = base.B2i32(0 < eu)
bH:
	if hE != 0 {
		goto bI
	}
	hF = 1
bJ:
	if hF != 0 {
		goto bK
	}
	c3 = cX
bL:
	on = m.G1
	if base.B2i32(on == 0)|base.B2i32(j == 15) != 0 {
		goto bM
	}
	hL = c3
bN:
	ai = hL
	aj = ah
b:
	oq = m.G1
	if oq == 0 {
		goto bO
	}
bP:
	bW = ai
j:
	ou = m.G1
	if ou == 0 {
		goto bQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS + -64
	hT = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(hT)))
	hU = *(*int32)(unsafe.Add(a, uint32(n)))
	hV = *(*int32)(unsafe.Add(a, uint32(n)+8))
	hW = *(*int32)(unsafe.Add(a, uint32(n)+12))
	hX = *(*int32)(unsafe.Add(a, uint32(n)+16))
	hY = *(*int32)(unsafe.Add(a, uint32(n)+20))
	hZ = *(*int32)(unsafe.Add(a, uint32(n)+24))
	h0 = *(*int32)(unsafe.Add(a, uint32(n)+28))
	h1 = *(*int32)(unsafe.Add(a, uint32(n)+32))
	h2 = *(*int32)(unsafe.Add(a, uint32(n)+36))
	h3 = *(*int32)(unsafe.Add(a, uint32(n)+40))
	h4 = *(*int32)(unsafe.Add(a, uint32(n)+44))
	h5 = *(*int32)(unsafe.Add(a, uint32(n)+48))
	h6 = *(*int32)(unsafe.Add(a, uint32(n)+52))
	h7 = *(*int32)(unsafe.Add(a, uint32(n)+56))
	h8 = *(*int32)(unsafe.Add(a, uint32(n)+60))
	h9 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	W = hU
	e = h9
	c4 = hV
	c5 = hW
	eC = hX
	c6 = hZ
	eD = hY
	c7 = h0
	eE = h1
	c8 = h2
	eF = h3
	c9 = h4
	eG = h5
	da = h6
	ab = h7
	I = h8
	goto I
a:
	ov = m.G2
	ow = *(*int32)(unsafe.Add(a, uint32(ov)))
	*(*int32)(unsafe.Add(a, uint32(ow))) = D
	ox = m.G2
	oy = m.G2
	oz = *(*int32)(unsafe.Add(a, uint32(oy)))
	*(*int32)(unsafe.Add(a, uint32(ox))) = oz + 4
	oA = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(oA)))
	*(*int32)(unsafe.Add(a, uint32(E))) = p
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(E)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(E)+40)) = y
	*(*int32)(unsafe.Add(a, uint32(E)+44)) = z
	*(*int32)(unsafe.Add(a, uint32(E)+48)) = X
	*(*int32)(unsafe.Add(a, uint32(E)+52)) = A
	*(*int32)(unsafe.Add(a, uint32(E)+56)) = B
	*(*int32)(unsafe.Add(a, uint32(E)+60)) = C
	oB = m.G2
	oC = m.G2
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	*(*int32)(unsafe.Add(a, uint32(oB))) = oD - -64
	m.StepsLeft = b
	return 0
J:
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id - 4
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	j = ih
	goto K
L:
	eH = m.G0
	eI = eH - 1024
	m.G0 = eI
	ij = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ik = *(*int32)(unsafe.Add(a, uint32(W)+4))
	il = *(*int32)(unsafe.Add(a, uint32(W)))
	N = il
	db = eH
	h = ik
	aY = ij
	X = eI
	goto M
N:
	if aY != 0 {
		eS = c4
		eT = c6
		eU = db
		d = aY
		goto R
	}
	bX = 2
	dc = *(*int32)(unsafe.Add(a, uint32(e)))
	in = base.B2i32(dc == bX)
	if dc == bX {
		bW = bX
		goto j
	}
	dd = bX
	bY = dc
	de = in
	goto O
P:
	eK = 0
	ip = m.G1
	if ip == 2 {
		goto bR
	}
	bZ = bY
	eM = eK
bS:
	iw = m.G1
	if iw != 0 {
		goto bT
	}
	df = 0
bU:
	ix = m.G1
	iy = m.G1
	if iy == 2 {
		goto bV
	}
	eN = eK
bW:
	if base.B2i32(ix == 0)|base.B2i32(eN == 0) != 0 {
		goto bX
	}
	dg = bZ
bY:
	iH = m.G1
	if iH == 0 {
		goto bZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	iT = m.G1
	if iT == 1 {
		p = W
		q = dd
		r = c5
		s = N
		t = bY
		u = de
		v = c7
		w = h
		x = c8
		y = aY
		z = c9
		A = da
		B = ab
		C = I
		D = 0
		goto a
	}
	eR = eQ
	goto Q
b0:
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = 0
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO + 4
	iP = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = bZ
	*(*int32)(unsafe.Add(a, uint32(eP)+4)) = df
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS + 8
	eQ = 0
	goto q
bR:
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is - 8
	it = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(it)))
	iu = *(*int32)(unsafe.Add(a, uint32(eL)))
	iv = *(*int32)(unsafe.Add(a, uint32(eL)+4))
	bZ = iu
	eM = iv
	goto bS
bT:
	df = eM
	goto bU
bV:
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB - 4
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	eN = iE
	goto bW
bX:
	m.StepsLeft = b - 1
	iF = Fn3568(m, bZ)
	a = m.M
	b = m.StepsLeft
	iG = m.G1
	if iG == 1 {
		goto b0
	}
	dg = iF
	goto bY
bZ:
	if dg < 0 {
		dh = df
		goto r
	}
	eO = dg & 16777215
	iI = *(*int32)(unsafe.Add(a, _consts[8]))
	if iI <= eO {
		dh = 0
		goto r
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(eO<<4)+uint32(_consts[9])))
	dh = iJ
r:
	eQ = dh
	goto q
S:
	di = 2
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if aZ == di {
		bW = di
		goto j
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dj <= dk {
		bW = di
		goto j
	}
	eV = aZ + 16
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+1)))
	if iV&32 != 0 {
		goto b1
	}
	b0 = eV
b2:
	dl = base.B2i32(N == 2)
	ax = aZ
	J = b0 + dj
	k = b0 + dk
	g = b0
	i = dj
	f = dk
	goto T
b1:
	iW = *(*int32)(unsafe.Add(a, uint32(eV)))
	b0 = iW
	goto b2
U:
	if dl == 0 {
		goto b3
	}
b4:
	b1 = base.B2i32(h <= 0)
	b2 = J
	goto V
b3:
	eW = *(*int32)(unsafe.Add(a, uint32(N)+12))
	iY = base.B2i32(eW == 0)
	if eW == 0 {
		ak = W
		a7 = iY
		dy = ax
		aE = N
		l = J
		ac = J
		goto m
	}
	goto b4
W:
	if b1 != 0 {
		dp = b1
		K = b2
		goto l
	}
	i0 = base.B2i32(uint32(i-f) <= uint32(h))
	if uint32(i-f) <= uint32(h) {
		dp = i0
		K = b2
		goto l
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a0 = k + h
	a1 = i1
	goto X
Y:
	eX = i2
	goto Z
aa:
	i3 = m.G1
	if base.B2i32(i3 == 0)|base.B2i32(j == 1) != 0 {
		goto b5
	}
	e6 = a1
b6:
	b4 = e6
	goto ab
b5:
	eY = 0
	i4 = m.G1
	if i4 == 2 {
		goto b7
	}
	b3 = ax
	e0 = eY
b8:
	jb = m.G1
	if jb != 0 {
		goto b9
	}
	dm = 0
ca:
	jc = m.G1
	jd = m.G1
	if jd == 2 {
		goto cb
	}
	e1 = eY
cc:
	if base.B2i32(jc == 0)|base.B2i32(e1 == 0) != 0 {
		goto cd
	}
	dn = b3
ce:
	jm = m.G1
	if jm == 0 {
		goto cf
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	e5 = 1
	jy = m.G1
	if jy == e5 {
		p = W
		q = a0
		r = ax
		s = N
		t = a1
		u = J
		v = k
		w = h
		x = g
		y = d
		z = i
		A = f
		B = ab
		C = I
		D = e5
		goto a
	}
	e6 = e4
	goto b6
cg:
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = 0
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt + 4
	ju = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = b3
	*(*int32)(unsafe.Add(a, uint32(e3)+4)) = dm
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx + 8
	e4 = 0
	goto s
b7:
	i5 = m.G2
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i7 - 8
	i8 = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(i8)))
	i9 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	ja = *(*int32)(unsafe.Add(a, uint32(eZ)+4))
	b3 = i9
	e0 = ja
	goto b8
b9:
	dm = e0
	goto ca
cb:
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg - 4
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	e1 = jj
	goto cc
cd:
	m.StepsLeft = b - 1
	jk = Fn3568(m, b3)
	a = m.M
	b = m.StepsLeft
	jl = m.G1
	if jl == 1 {
		goto cg
	}
	dn = jk
	goto ce
cf:
	if dn < 0 {
		do = dm
		goto t
	}
	e2 = dn & 16777215
	jn = *(*int32)(unsafe.Add(a, _consts[8]))
	if jn <= e2 {
		do = 0
		goto t
	}
	jo = *(*int32)(unsafe.Add(a, uint32(e2<<4)+uint32(_consts[9])))
	do = jo
t:
	e4 = do
	goto s
ac:
	m.StepsLeft = b - 1
	jA = Fn7104(m, b4, k, a0, J)
	a = m.M
	b = m.StepsLeft
	jB = m.G1
	if jB == 1 {
		p = W
		q = a0
		r = ax
		s = N
		t = b4
		u = J
		v = k
		w = h
		x = g
		y = d
		z = i
		A = f
		B = ab
		C = I
		D = 2
		goto a
	}
	a2 = jA
	goto ad
ae:
	jD = base.B2i32(uint32(J) < uint32(a2))
	if uint32(J) < uint32(a2) {
		goto ch
	}
	e7 = a2
ci:
	e8 = jD
	e9 = e7
	goto af
ch:
	e7 = J
	goto ci
ag:
	jF = base.B2i32(N != 2)
	if N != 2 {
		ak = W
		a7 = jF
		dy = ax
		aE = N
		l = K
		ac = J
		goto m
	}
	fa = 0
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(W)+8)))
	if jG&1 == fa {
		a3 = fa
		goto k
	}
	if uint32(K) <= uint32(k) {
		a3 = 0
		goto k
	}
	fb = K - 1
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(fb))))
	if jH != 10 {
		a3 = 0
		goto k
	}
	if uint32(k) < uint32(fb) {
		goto cj
	}
ck:
	a3 = -1
k:
	fc = a3 + (K - k)
	fd = *(*int32)(unsafe.Add(a, uint32(e)))
	jJ = *(*int32)(unsafe.Add(a, uint32(fd)+12))
	fe = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dq = jJ - fe
	if fc < dq {
		goto cl
	}
	dr = dq
cm:
	a4 = fd
	b5 = dr
	a5 = fe
	b6 = dq
	a6 = base.B2i32(0 < dr)
	goto ah
cj:
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(K-2))))
	if jI == 13 {
		a3 = -2
		goto k
	}
	goto ck
cl:
	dr = fc
	goto cm
ai:
	ff = jK
	goto aj
ak:
	jL = m.G1
	if base.B2i32(jL == 0)|base.B2i32(j == 3) != 0 {
		goto cn
	}
	dw = b5
co:
	kj = m.G1
	if kj == 0 {
		ai = dw
		aj = K
		goto b
	}
	cb = dw
	goto al
cn:
	b7 = 0
	jM = m.G1
	if jM == 2 {
		goto cp
	}
	b9 = b7
	ds = b7
	dt = d
	fg = b7
cq:
	jV = m.G1
	if jV == 2 {
		goto cr
	}
	fh = b7
cs:
	j2 = m.G1
	if j2 == 0 {
		goto ct
	}
	du = dt
	dv = fg
cu:
	j5 = m.G1
	fi = 0
	if base.B2i32(j5 == fi)|base.B2i32(fh == fi) != 0 {
		goto cv
	}
	fj = b9
cw:
	j8 = m.G1
	if j8 == 0 {
		goto cx
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ki = m.G1
	if ki == 1 {
		p = a4
		q = b5
		r = a5
		s = b6
		t = K
		u = a6
		v = k
		w = h
		x = g
		y = d
		z = i
		A = f
		B = ab
		C = I
		D = 3
		goto a
	}
	dw = fk
	goto co
cp:
	jN = m.G2
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = jP - 16
	jQ = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(jQ)))
	jR = *(*int32)(unsafe.Add(a, uint32(b8)))
	jS = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	jT = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	jU = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	b9 = jR
	ds = jS
	dt = jT
	fg = jU
	goto cq
cy:
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = 0
	kb = m.G2
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = kd + 4
	ke = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = b9
	*(*int32)(unsafe.Add(a, uint32(ca)+4)) = ds
	*(*int32)(unsafe.Add(a, uint32(ca)+8)) = du
	*(*int32)(unsafe.Add(a, uint32(ca)+12)) = dv
	kf = m.G2
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kh + 16
	fk = 0
	goto u
cr:
	jW = m.G2
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = jY - 4
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	fh = j1
	goto cs
ct:
	j3 = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	j4 = Fn3564(m, dt)
	a = m.M
	b = m.StepsLeft
	du = j4
	dv = j3
	goto cu
cv:
	m.StepsLeft = b - 1
	j6 = Fn7552(m, dv, b9, ds, du)
	a = m.M
	b = m.StepsLeft
	j7 = m.G1
	if j7 == 1 {
		goto cy
	}
	fj = j6
	goto cw
cx:
	fk = fj
	goto u
am:
	m.StepsLeft = b - 1
	kl = Fn1076(m, a4, a5, cb, d)
	a = m.M
	b = m.StepsLeft
	km = m.G1
	if km == 1 {
		p = a4
		q = cb
		r = a5
		s = b6
		t = K
		u = a6
		v = k
		w = h
		x = g
		y = d
		z = i
		A = f
		B = ab
		C = I
		D = 4
		goto a
	}
	dx = kl
	goto an
ao:
	kp = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	a8 = kp
	goto ap
aq:
	switch a8 {
	case 0:
	case 1:
		aI = ak
		f8 = a7
		f9 = a8
		bo = aE
		ad = l
		ae = k
		ga = h
		bp = ab
		bq = I
		goto aO
	default:
		ag = ak
		gR = a7
		c = a8
		U = aE
		o = l
		gS = ac
		L = k
		bD = h
		aB = ab
		bE = I
		goto bb
	}
	cc = 0
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fl = cc + k
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(fl))))
	if kr != 10 {
		goto cA
	}
	fm = cc + 1
	if l != k+fm {
		cc = fm
		goto cz
	}
	fn = *(*int32)(unsafe.Add(a, uint32(e)))
	fo = fn + 16
	ks = int32(*(*uint8)(unsafe.Add(a, uint32(fn)+1)))
	if ks&32 != 0 {
		goto cB
	}
	fp = fo
cC:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l - fp
	bW = 2
	goto j
cA:
	O = cc
	cd = base.B2i32(h <= 0)
	aF = fl
	P = g + f
	goto ar
cB:
	kt = *(*int32)(unsafe.Add(a, uint32(fo)))
	fp = kt
	goto cC
as:
	if cd != 0 {
		dE = cd
		ay = l
		dF = k
		dG = h
		bc = I
		goto o
	}
	kv = base.B2i32(uint32(l-P-O) <= uint32(h))
	if uint32(l-P-O) <= uint32(h) {
		dE = kv
		ay = l
		dF = k
		dG = h
		bc = I
		goto o
	}
	kw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ce = kw
	a9 = g + (h + f) + O
	goto at
au:
	if ce != 0 {
		ba = ce
		ci = h
		cj = I
		goto n
	}
	fq = 0
	cf = *(*int32)(unsafe.Add(a, uint32(e)))
	fr = base.B2i32(cf == 2)
	if cf == 2 {
		ba = fq
		ci = cf
		cj = fr
		goto n
	}
	dz = fq
	cg = cf
	dA = fr
	goto av
aw:
	fs = 0
	kz = m.G1
	if kz == 2 {
		goto cD
	}
	ch = cg
	fu = fs
cE:
	kG = m.G1
	if kG != 0 {
		goto cF
	}
	dB = 0
cG:
	kH = m.G1
	kI = m.G1
	if kI == 2 {
		goto cH
	}
	fv = fs
cI:
	if base.B2i32(kH == 0)|base.B2i32(fv == 0) != 0 {
		goto cJ
	}
	dC = ch
cK:
	kR = m.G1
	if kR == 0 {
		goto cL
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	k3 = m.G1
	if k3 == 1 {
		p = ak
		q = O
		r = dz
		s = aF
		t = l
		u = ac
		v = a9
		w = cg
		x = g
		y = d
		z = i
		A = f
		B = P
		C = dA
		D = 5
		goto a
	}
	fz = fy
	goto ax
cM:
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(kV))) = 0
	kW = m.G2
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = kY + 4
	kZ = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(kZ)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = ch
	*(*int32)(unsafe.Add(a, uint32(fx)+4)) = dB
	k0 = m.G2
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = k2 + 8
	fy = 0
	goto v
cD:
	kA = m.G2
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = kC - 8
	kD = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(kD)))
	kE = *(*int32)(unsafe.Add(a, uint32(ft)))
	kF = *(*int32)(unsafe.Add(a, uint32(ft)+4))
	ch = kE
	fu = kF
	goto cE
cF:
	dB = fu
	goto cG
cH:
	kJ = m.G2
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = kL - 4
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	fv = kO
	goto cI
cJ:
	m.StepsLeft = b - 1
	kP = Fn3568(m, ch)
	a = m.M
	b = m.StepsLeft
	kQ = m.G1
	if kQ == 1 {
		goto cM
	}
	dC = kP
	goto cK
cL:
	if dC < 0 {
		dD = dB
		goto w
	}
	fw = dC & 16777215
	kS = *(*int32)(unsafe.Add(a, _consts[8]))
	if kS <= fw {
		dD = 0
		goto w
	}
	kT = *(*int32)(unsafe.Add(a, uint32(fw<<4)+uint32(_consts[9])))
	dD = kT
w:
	fy = dD
	goto v
ay:
	m.StepsLeft = b - 1
	k5 = Fn7104(m, ba, aF, a9, l)
	a = m.M
	b = m.StepsLeft
	k6 = m.G1
	if k6 == 1 {
		p = ak
		q = O
		r = ba
		s = aF
		t = l
		u = ac
		v = a9
		w = ci
		x = g
		y = d
		z = i
		A = f
		B = P
		C = cj
		D = 6
		goto a
	}
	bb = k5
	goto az
aA:
	k8 = base.B2i32(uint32(l) < uint32(bb))
	if uint32(l) < uint32(bb) {
		goto cN
	}
	fA = bb
cO:
	fB = fA
	fC = k8
	goto aB
cN:
	fA = l
	goto cO
aC:
	Y = aF
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ck = 0
	al = ay - Y
	if Y&3 == ck {
		goto x
	}
	if al == 0 {
		goto x
	}
	la = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if la == 10 {
		goto cQ
	}
	fD = 1
	bd = al - fD
	fE = 0
	fF = base.B2i32(bd != fE)
	be = Y + fD
	if be&3 == fE {
		Q = be
		R = bd
		am = fF
		goto c
	}
	if bd == 0 {
		Q = be
		R = bd
		am = fF
		goto c
	}
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if lb == 10 {
		aG = be
		aH = bd
		goto e
	}
	fG = 2
	bf = al - fG
	fH = 0
	fI = base.B2i32(bf != fH)
	bg = Y + fG
	if bg&3 == fH {
		Q = bg
		R = bf
		am = fI
		goto c
	}
	if bf == 0 {
		Q = bg
		R = bf
		am = fI
		goto c
	}
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if lc == 10 {
		aG = bg
		aH = bf
		goto e
	}
	dH = 3
	bh = al - dH
	fJ = 0
	fK = base.B2i32(bh != fJ)
	bi = Y + dH
	if bi&dH == fJ {
		Q = bi
		R = bh
		am = fK
		goto c
	}
	if bh == 0 {
		Q = bi
		R = bh
		am = fK
		goto c
	}
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if ld == 10 {
		aG = bi
		aH = bh
		goto e
	}
	fL = 4
	fM = al - fL
	Q = Y + fL
	R = fM
	am = base.B2i32(fM != 0)
c:
	if am == 0 {
		goto y
	}
	le = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if le == 10 {
		dK = Q
		cm = R
		goto z
	}
	if uint32(R) < 4 {
		dK = Q
		cm = R
		goto z
	}
	cl = Q
	dI = R
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lf = *(*int32)(unsafe.Add(a, uint32(cl)))
	fN = lf ^ 168430090
	fO = -2139062144
	if (16843008-fN|fN)&fO != fO {
		aG = cl
		aH = dI
		goto e
	}
	fP = 4
	fQ = cl + fP
	dJ = dI - fP
	if 3 < uint32(dJ) {
		cl = fQ
		dI = dJ
		goto cR
	}
	dK = fQ
	cm = dJ
z:
	if cm == 0 {
		goto y
	}
	aG = dK
	aH = cm
e:
	cn = aG
	fR = aH
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	if 10 == lg {
		goto cT
	}
	fS = 1
	fT = fR - fS
	if fT != 0 {
		cn = cn + fS
		fR = fT
		goto cS
	}
y:
	co = 0
cU:
	if co == 0 {
		cp = ay
		dM = ck
		goto A
	}
	dL = co + 1
	if uint32(ay) <= uint32(dL) {
		cp = ay
		dM = ck
		goto A
	}
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(dL))))
	if lh != 10 {
		Y = dL
		goto cP
	}
	fU = 2
	li = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+8)))
	cp = co + fU
	dM = li << 1 & fU
A:
	cq = *(*int32)(unsafe.Add(a, uint32(e)))
	fV = cq + 16
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+1)))
	if lj&32 != 0 {
		goto cV
	}
	dN = fV
cW:
	dO = cp - dM - P - O
	ll = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	dP = ll + dN - P - O
	lm = base.B2i32(dO < dP)
	if dO < dP {
		goto cX
	}
	dQ = dP
cY:
	bj = dN
	bk = dQ
	bl = cq
	an = cp
	bm = base.B2i32(0 < dQ)
	cr = lm
	goto aD
x:
	Q = Y
	R = al
	am = base.B2i32(al != ck)
	goto c
cQ:
	aG = Y
	aH = al
	goto e
cT:
	co = cn
	goto cU
cV:
	lk = *(*int32)(unsafe.Add(a, uint32(fV)))
	dN = lk
	goto cW
cX:
	dQ = dO
	goto cY
aE:
	fW = ln
	goto aF
aG:
	lo = m.G1
	if base.B2i32(lo == 0)|base.B2i32(j == 7) != 0 {
		goto cZ
	}
	dV = O
c0:
	lW = m.G1
	if lW == 0 {
		f3 = bj
		bn = dV
		goto aM
	}
	cw = dV
	goto aH
cZ:
	cs = 0
	lp = m.G1
	if lp == 2 {
		goto c1
	}
	cu = cs
	dR = cs
	dS = d
	fX = cs
c2:
	ly = m.G1
	if ly == 2 {
		goto c3
	}
	fY = cs
c4:
	lF = m.G1
	if lF == 0 {
		goto c5
	}
	dT = dS
	dU = fX
c6:
	lI = m.G1
	fZ = 0
	if base.B2i32(lI == fZ)|base.B2i32(fY == fZ) != 0 {
		goto c7
	}
	f0 = cu
c8:
	lL = m.G1
	if lL == 0 {
		goto c9
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	lV = m.G1
	if lV == 1 {
		p = bj
		q = O
		r = bk
		s = bl
		t = an
		u = ac
		v = bm
		w = cr
		x = g
		y = d
		z = i
		A = f
		B = P
		C = bc
		D = 7
		goto a
	}
	dV = f1
	goto c0
c1:
	lq = m.G2
	lr = m.G2
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(lq))) = ls - 16
	lt = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(lt)))
	lu = *(*int32)(unsafe.Add(a, uint32(ct)))
	lv = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	lw = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	lx = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	cu = lu
	dR = lv
	dS = lw
	fX = lx
	goto c2
da:
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(lN))) = 0
	lO = m.G2
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = lQ + 4
	lR = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cu
	*(*int32)(unsafe.Add(a, uint32(cv)+4)) = dR
	*(*int32)(unsafe.Add(a, uint32(cv)+8)) = dT
	*(*int32)(unsafe.Add(a, uint32(cv)+12)) = dU
	lS = m.G2
	lT = m.G2
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	*(*int32)(unsafe.Add(a, uint32(lS))) = lU + 16
	f1 = 0
	goto B
c3:
	lz = m.G2
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = lB - 4
	lC = m.G2
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	fY = lE
	goto c4
c5:
	lG = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	lH = Fn3564(m, dS)
	a = m.M
	b = m.StepsLeft
	dT = lH
	dU = lG
	goto c6
c7:
	m.StepsLeft = b - 1
	lJ = Fn7552(m, dU, cu, dR, dT)
	a = m.M
	b = m.StepsLeft
	lK = m.G1
	if lK == 1 {
		goto da
	}
	f0 = lJ
	goto c8
c9:
	f1 = f0
	goto B
aI:
	cx = bj
	goto aJ
aK:
	m.StepsLeft = b - 1
	lZ = Fn1076(m, bl, cx, bk, d)
	a = m.M
	b = m.StepsLeft
	l2 = m.G1
	if l2 == 1 {
		p = cx
		q = cw
		r = bk
		s = bl
		t = an
		u = ac
		v = bm
		w = cr
		x = g
		y = d
		z = i
		A = f
		B = P
		C = bc
		D = 8
		goto a
	}
	f2 = lZ
	goto aL
aN:
	if uint32(ac) <= uint32(an) {
		ai = bn
		aj = an
		goto b
	}
	f4 = g + i
	f5 = f4 - an
	cy = an
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l4 = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
	if l4 != 10 {
		ai = bn
		aj = cy
		goto b
	}
	f6 = 1
	f7 = f5 - f6
	if f7 != 0 {
		f5 = f7
		cy = cy + f6
		goto db
	}
	ai = bn
	aj = f4
	goto b
aP:
	gb = ae
	az = bo + 16
	goto aQ
aS:
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+1)))
	if l7&32 != 0 {
		goto dc
	}
	ge = az
dd:
	af = int32(*(*int8)(unsafe.Add(a, uint32(ge))))
	ao = ad - H
	gf = 0
	if H&3 == gf {
		goto C
	}
	if ao == 0 {
		goto C
	}
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if l9 == af&255 {
		goto de
	}
	gg = 1
	br = ao - gg
	gh = 0
	gi = base.B2i32(br != gh)
	bs = H + gg
	if bs&3 == gh {
		S = bs
		T = br
		ap = gi
		goto d
	}
	if br == 0 {
		S = bs
		T = br
		ap = gi
		goto d
	}
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if ma == af&255 {
		aJ = bs
		aK = br
		goto f
	}
	gj = 2
	bt = ao - gj
	gk = 0
	gl = base.B2i32(bt != gk)
	bu = H + gj
	if bu&3 == gk {
		S = bu
		T = bt
		ap = gl
		goto d
	}
	if bt == 0 {
		S = bu
		T = bt
		ap = gl
		goto d
	}
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if mb == af&255 {
		aJ = bu
		aK = bt
		goto f
	}
	dW = 3
	bv = ao - dW
	gm = 0
	gn = base.B2i32(bv != gm)
	bw = H + dW
	if bw&dW == gm {
		S = bw
		T = bv
		ap = gn
		goto d
	}
	if bv == 0 {
		S = bw
		T = bv
		ap = gn
		goto d
	}
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	if mc == af&255 {
		aJ = bw
		aK = bv
		goto f
	}
	gp = 4
	gq = ao - gp
	S = H + gp
	T = gq
	ap = base.B2i32(gq != 0)
d:
	if ap == 0 {
		goto D
	}
	md = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if md == af&255 {
		dZ = S
		cA = T
		goto E
	}
	if uint32(T) < 4 {
		dZ = S
		cA = T
		goto E
	}
	cz = S
	dX = T
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	me = *(*int32)(unsafe.Add(a, uint32(cz)))
	gr = me ^ af&255*16843009
	gs = -2139062144
	if (16843008-gr|gr)&gs != gs {
		aJ = cz
		aK = dX
		goto f
	}
	gt = 4
	gu = cz + gt
	dY = dX - gt
	if 3 < uint32(dY) {
		cz = gu
		dX = dY
		goto df
	}
	dZ = gu
	cA = dY
E:
	if cA == 0 {
		goto D
	}
	aJ = dZ
	aK = cA
f:
	cB = aJ
	gv = aK
dg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(cB))))
	if af&255 == mf {
		goto dh
	}
	gw = 1
	gx = gv - gw
	if gx != 0 {
		cB = cB + gw
		gv = gx
		goto dg
	}
D:
	cC = 0
di:
	if cC == 0 {
		bx = aI
		by = cC
		Z = ad
		bz = af
		aL = 0
		goto g
	}
	G = cC
	d0 = af
	goto aT
dc:
	l8 = *(*int32)(unsafe.Add(a, uint32(az)))
	ge = l8
	goto dd
C:
	S = H
	T = ao
	ap = base.B2i32(ao != gf)
	goto d
de:
	aJ = H
	aK = ao
	goto f
dh:
	cC = cB
	goto di
aU:
	m.StepsLeft = b - 1
	mh = Fn7104(m, d, H, G, ad)
	a = m.M
	b = m.StepsLeft
	mi = m.G1
	if mi == 1 {
		p = aI
		q = H
		r = G
		s = bo
		t = ad
		u = d0
		v = ae
		w = az
		x = g
		y = d
		z = i
		A = f
		B = bp
		C = bq
		D = 9
		goto a
	}
	aA = mh
	goto aV
aW:
	mk = base.B2i32(aA == G)
	if aA == G {
		cD = mk
		goto aY
	}
	gy = base.B2i32(uint32(aA) < uint32(ad))
	if uint32(aA) < uint32(ad) {
		H = aA
		gc = G
		gd = gy
		goto aR
	}
	d1 = gy
	goto aX
aZ:
	gF = aI
	gG = ad
	gH = aA
	goto a2
a0:
	gE = -2
	goto a1
a3:
	gI = Z + (aL - ae)
	gJ = *(*int32)(unsafe.Add(a, uint32(e)))
	mr = *(*int32)(unsafe.Add(a, uint32(gJ)+12))
	gK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	d3 = mr - gK
	if gI < d3 {
		goto dj
	}
	d4 = d3
dk:
	bA = gJ
	cE = d4
	bB = gK
	cF = d3
	bC = base.B2i32(0 < d4)
	goto a4
dj:
	d4 = gI
	goto dk
a5:
	gL = ms
	goto a6
a7:
	mt = m.G1
	if base.B2i32(mt == 0)|base.B2i32(j == 10) != 0 {
		goto dl
	}
	d9 = cE
dm:
	m1 = m.G1
	if m1 == 0 {
		ai = d9
		aj = Z
		goto b
	}
	cK = d9
	goto a8
dl:
	cG = 0
	mu = m.G1
	if mu == 2 {
		goto dn
	}
	cI = cG
	d5 = cG
	d6 = d
	gM = cG
do:
	mD = m.G1
	if mD == 2 {
		goto dp
	}
	gN = cG
dq:
	mK = m.G1
	if mK == 0 {
		goto dr
	}
	d7 = d6
	d8 = gM
ds:
	mN = m.G1
	gO = 0
	if base.B2i32(mN == gO)|base.B2i32(gN == gO) != 0 {
		goto dt
	}
	gP = cI
du:
	mQ = m.G1
	if mQ == 0 {
		goto dv
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m0 = m.G1
	if m0 == 1 {
		p = bA
		q = cE
		r = bB
		s = cF
		t = Z
		u = bC
		v = ae
		w = az
		x = g
		y = d
		z = i
		A = f
		B = bp
		C = bq
		D = 10
		goto a
	}
	d9 = gQ
	goto dm
dn:
	mv = m.G2
	mw = m.G2
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	*(*int32)(unsafe.Add(a, uint32(mv))) = mx - 16
	my = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(my)))
	mz = *(*int32)(unsafe.Add(a, uint32(cH)))
	mA = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	mB = *(*int32)(unsafe.Add(a, uint32(cH)+8))
	mC = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	cI = mz
	d5 = mA
	d6 = mB
	gM = mC
	goto do
dw:
	mR = m.G2
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	*(*int32)(unsafe.Add(a, uint32(mS))) = 0
	mT = m.G2
	mU = m.G2
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = mV + 4
	mW = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(mW)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cI
	*(*int32)(unsafe.Add(a, uint32(cJ)+4)) = d5
	*(*int32)(unsafe.Add(a, uint32(cJ)+8)) = d7
	*(*int32)(unsafe.Add(a, uint32(cJ)+12)) = d8
	mX = m.G2
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(mX))) = mZ + 16
	gQ = 0
	goto F
dp:
	mE = m.G2
	mF = m.G2
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	*(*int32)(unsafe.Add(a, uint32(mE))) = mG - 4
	mH = m.G2
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	gN = mJ
	goto dq
dr:
	mL = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	mM = Fn3564(m, d6)
	a = m.M
	b = m.StepsLeft
	d7 = mM
	d8 = mL
	goto ds
dt:
	m.StepsLeft = b - 1
	mO = Fn7552(m, d8, cI, d5, d7)
	a = m.M
	b = m.StepsLeft
	mP = m.G1
	if mP == 1 {
		goto dw
	}
	gP = mO
	goto du
dv:
	gQ = gP
	goto F
a9:
	m.StepsLeft = b - 1
	m3 = Fn1076(m, bA, bB, cK, d)
	a = m.M
	b = m.StepsLeft
	m4 = m.G1
	if m4 == 1 {
		p = bA
		q = cK
		r = bB
		s = cF
		t = Z
		u = bC
		v = ae
		w = az
		x = g
		y = d
		z = i
		A = f
		B = bp
		C = bq
		D = 11
		goto a
	}
	ea = m3
	goto ba
bc:
	gT = o - L
	m7 = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+8)))
	aq = gT
	cL = base.B2i32(gT+m7&1 <= c)
	goto bd
be:
	if cL != 0 {
		bK = aq
		bL = U
		bM = cL
		bN = bD
		bO = g
		bP = i
		bQ = f
		bR = aB
		bS = bE
		goto h
	}
	eb = base.B2i32(aq < 1024)
	goto bf
bg:
	if eb == 0 {
		goto dx
	}
dy:
	nb = base.B2i32(uint32(o) < uint32(c+L))
	if uint32(o) < uint32(c+L) {
		bK = aq
		bL = U
		bM = nb
		bN = bD
		bO = g
		bP = i
		bQ = f
		bR = aB
		bS = bE
		goto h
	}
	gU = L
	aC = U + 16
	goto bh
dx:
	na = base.B2i32(aq != c)
	if aq != c {
		g7 = aq
		g8 = na
		g9 = bD
		ha = bE
		goto bs
	}
	goto dy
bj:
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(U)+1)))
	nd = base.B2i32(gX&32 == 0)
	if gX&32 == 0 {
		goto dz
	}
	ne = *(*int32)(unsafe.Add(a, uint32(aC)))
	gY = ne
dA:
	if c != 0 {
		goto dB
	}
dC:
	g2 = 0
dD:
	bF = g2
	aM = nd
	goto bk
dz:
	gY = aC
	goto dA
dB:
	ec = aa
	ed = gY
	gZ = c
dE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(ec))))
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(ed))))
	g0 = nf - ng
	if g0 != 0 {
		g2 = g0
		goto dD
	}
	ee = 1
	g1 = gZ - ee
	if g1 != 0 {
		ec = ec + ee
		ed = ed + ee
		gZ = g1
		goto dE
	}
	goto dC
bl:
	g3 = nh
	goto bm
bn:
	m.StepsLeft = b - 1
	nj = Fn7109(m, d, L, aa, o)
	a = m.M
	b = m.StepsLeft
	nk = m.G1
	if nk == 1 {
		p = ag
		q = aa
		r = c
		s = U
		t = o
		u = aC
		v = L
		w = bF
		x = g
		y = d
		z = i
		A = f
		B = aB
		C = aM
		D = 12
		goto a
	}
	cM = nj
	goto bo
bp:
	g4 = base.B2i32(aa != cM)
	if aa != cM {
		ef = g4
		goto p
	}
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+8)))
	g5 = 0 - nm&1
	bT = g5
	bU = aa
	bV = U
	ah = aa + c
	aS = aC
	aT = g4
	aU = g
	aD = c & g5
	aV = f
	aW = aB
	aX = aM
	goto i
bq:
	cN = aa + 1
	g6 = base.B2i32(uint32(c+cN) <= uint32(o))
	if uint32(c+cN) <= uint32(o) {
		aa = cN
		gV = g6
		gW = aM
		goto bi
	}
	eg = cN
	eh = g6
	goto br
bt:
	hb = U + 16
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(U)+1)))
	if nq&32 != 0 {
		goto dF
	}
	cO = hb
dG:
	ei = -1024
dH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = ei + X
	*(*int32)(unsafe.Add(a, uint32(ar+1052))) = c
	*(*int32)(unsafe.Add(a, uint32(ar+1048))) = c
	*(*int32)(unsafe.Add(a, uint32(ar+1044))) = c
	*(*int32)(unsafe.Add(a, uint32(ar+1040))) = c
	*(*int32)(unsafe.Add(a, uint32(ar+1036))) = c
	*(*int32)(unsafe.Add(a, uint32(ar+1032))) = c
	*(*int32)(unsafe.Add(a, uint32(ar+1028))) = c
	*(*int32)(unsafe.Add(a, uint32(ar+1024))) = c
	hc = ei + 32
	if hc != 0 {
		ei = hc
		goto dH
	}
	hd = c - 2
	cP = c - 1
	he = cP & 3
	if he != 0 {
		goto dI
	}
	em = cP
	en = cO
dJ:
	if 3 <= uint32(hd) {
		goto dK
	}
	hn = em
	ho = en
dL:
	hp = 0
	hq = hn
	hr = ho
	hs = L
	as = cO - 1
	ht = hd
	aQ = hp
	at = base.B2i32(c <= hp)
	au = cP
	goto bu
dF:
	nr = *(*int32)(unsafe.Add(a, uint32(hb)))
	cO = nr
	goto dG
dI:
	ej = cP
	ek = cO
	hf = he
dM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(ek))))
	*(*int32)(unsafe.Add(a, uint32(X+ns<<2))) = ej
	el = 1
	hg = ej - el
	hh = ek + el
	hi = hf - el
	if hi != 0 {
		ej = hg
		ek = hh
		hf = hi
		goto dM
	}
	em = hg
	en = hh
	goto dJ
dK:
	aN = em
	aO = en
dN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	aP = 2
	*(*int32)(unsafe.Add(a, uint32(X+nt<<(uint(aP)%32)))) = aN
	hj = 1
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(aO+hj))))
	*(*int32)(unsafe.Add(a, uint32(X+nu<<(uint(aP)%32)))) = aN - hj
	nv = int32(*(*uint8)(unsafe.Add(a, uint32(aO+aP))))
	*(*int32)(unsafe.Add(a, uint32(X+nv<<(uint(aP)%32)))) = aN - aP
	hk = 3
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(aO+hk))))
	*(*int32)(unsafe.Add(a, uint32(X+nw<<(uint(aP)%32)))) = aN - hk
	hl = 4
	hm = aO + hl
	eo = aN - hl
	if eo != 0 {
		aN = eo
		aO = hm
		goto dN
	}
	hn = eo
	ho = hm
	goto dL
bw:
	av = o - V
	ny = base.B2i32(av < c)
	if av < c {
		bT = ag
		bU = ny
		bV = cQ
		ah = o
		aS = V
		aT = as
		aU = cR
		aD = aQ
		aV = av
		aW = at
		aX = au
		goto i
	}
	if at != 0 {
		cU = c
		er = cQ
		es = cR
		goto dO
	}
	aR = au
dP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ep = V + aR
	cS = c
dQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(ep))))
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(cS+as))))
	if nz != nA {
		goto dR
	}
	hw = 1
	eq = cS - hw
	if 0 < eq {
		ep = ep - hw
		cS = eq
		goto dQ
	}
	cU = aR - c + 1
	er = eq
	es = aR
dO:
	if cU < 0 {
		bK = cU
		bL = er
		bM = V
		bN = as
		bO = es
		bP = aQ
		bQ = av
		bR = at
		bS = au
		goto h
	}
	bG = cU + V
	bH = er
	bI = es
	bJ = av
	goto bx
dS:
	bT = ag
	bU = nD
	bV = cS
	ah = o
	aS = V
	aT = as
	aU = cT
	aD = aQ
	aV = av
	aW = at
	aX = au
	goto i
dR:
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(V+aR))))
	nC = *(*int32)(unsafe.Add(a, uint32(X+nB<<2)))
	cT = aR + nC
	nD = base.B2i32(cT < av)
	if cT < av {
		aR = cT
		goto dP
	}
	goto dS
by:
	m.StepsLeft = b - 1
	nF = Fn7104(m, d, V, bG, o)
	a = m.M
	b = m.StepsLeft
	nG = m.G1
	if nG == 1 {
		p = ag
		q = bG
		r = c
		s = bH
		t = o
		u = V
		v = L
		w = as
		x = bI
		y = d
		z = aQ
		A = bJ
		B = at
		C = au
		D = 13
		goto a
	}
	aw = nF
	goto bz
bA:
	hx = base.B2i32(bG != aw)
	if hx == 0 {
		goto dT
	}
	hz = base.B2i32(uint32(aw) < uint32(o))
	if uint32(aw) < uint32(o) {
		hu = hz
		cQ = bH
		V = aw
		cR = bI
		hv = bJ
		goto bv
	}
	hA = hz
	goto bB
dT:
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+8)))
	hy = 0 - nI&1
	bT = hy
	bU = hx
	bV = bH
	ah = c + aw
	aS = aw
	aT = as
	aU = bI
	aD = c & hy
	aV = bJ
	aW = at
	aX = au
	goto i
bC:
	hB = bP
	goto bD
bE:
	cW = bT
	cX = bU
	cY = c
	ev = bV
	ew = aS
	hE = aS
	goto bH
bF:
	eu = et
	goto bG
bI:
	hF = nK
	goto bJ
bK:
	nO = m.G1
	if base.B2i32(nO == 0)|base.B2i32(j == 14) != 0 {
		goto dU
	}
	eB = cX
dV:
	om = m.G1
	if om == 0 {
		ai = eB
		aj = ah
		goto b
	}
	c3 = eB
	goto bL
dU:
	cZ = 0
	nP = m.G1
	if nP == 2 {
		goto dW
	}
	c1 = cZ
	ex = cZ
	ey = d
	hG = cZ
dX:
	nY = m.G1
	if nY == 2 {
		goto dY
	}
	hH = cZ
dZ:
	n5 = m.G1
	if n5 == 0 {
		goto d0
	}
	ez = ey
	eA = hG
d1:
	n8 = m.G1
	hI = 0
	if base.B2i32(n8 == hI)|base.B2i32(hH == hI) != 0 {
		goto d2
	}
	hJ = c1
d3:
	ob = m.G1
	if ob == 0 {
		goto d4
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	ol = m.G1
	if ol == 1 {
		p = cW
		q = cX
		r = cY
		s = ev
		t = ah
		u = ew
		v = L
		w = aT
		x = aU
		y = d
		z = aD
		A = aV
		B = aW
		C = aX
		D = 14
		goto a
	}
	eB = hK
	goto dV
dW:
	nQ = m.G2
	nR = m.G2
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	*(*int32)(unsafe.Add(a, uint32(nQ))) = nS - 16
	nT = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(nT)))
	nU = *(*int32)(unsafe.Add(a, uint32(c0)))
	nV = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	nW = *(*int32)(unsafe.Add(a, uint32(c0)+8))
	nX = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	c1 = nU
	ex = nV
	ey = nW
	hG = nX
	goto dX
d5:
	oc = m.G2
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	*(*int32)(unsafe.Add(a, uint32(od))) = 0
	oe = m.G2
	of = m.G2
	og = *(*int32)(unsafe.Add(a, uint32(of)))
	*(*int32)(unsafe.Add(a, uint32(oe))) = og + 4
	oh = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(oh)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c1
	*(*int32)(unsafe.Add(a, uint32(c2)+4)) = ex
	*(*int32)(unsafe.Add(a, uint32(c2)+8)) = ez
	*(*int32)(unsafe.Add(a, uint32(c2)+12)) = eA
	oi = m.G2
	oj = m.G2
	ok = *(*int32)(unsafe.Add(a, uint32(oj)))
	*(*int32)(unsafe.Add(a, uint32(oi))) = ok + 16
	hK = 0
	goto G
dY:
	nZ = m.G2
	n0 = m.G2
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	*(*int32)(unsafe.Add(a, uint32(nZ))) = n1 - 4
	n2 = m.G2
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	hH = n4
	goto dZ
d0:
	n6 = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	n7 = Fn3564(m, ey)
	a = m.M
	b = m.StepsLeft
	ez = n7
	eA = n6
	goto d1
d2:
	m.StepsLeft = b - 1
	n9 = Fn7552(m, eA, c1, ex, ez)
	a = m.M
	b = m.StepsLeft
	oa = m.G1
	if oa == 1 {
		goto d5
	}
	hJ = n9
	goto d3
d4:
	hK = hJ
	goto G
bM:
	m.StepsLeft = b - 1
	oo = Fn1076(m, cW, cY, c3, d)
	a = m.M
	b = m.StepsLeft
	op = m.G1
	if op == 1 {
		p = cW
		q = c3
		r = cY
		s = ev
		t = ah
		u = ew
		v = L
		w = aT
		x = aU
		y = d
		z = aD
		A = aV
		B = aW
		C = aX
		D = 15
		goto a
	}
	hL = oo
	goto bN
bO:
	hM = *(*int32)(unsafe.Add(a, uint32(e)))
	hN = hM + 16
	or = int32(*(*uint8)(unsafe.Add(a, uint32(hM)+1)))
	if or&32 != 0 {
		goto d6
	}
	hO = hN
d7:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aj - hO
	ot = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ot + 1
	goto bP
d6:
	os = *(*int32)(unsafe.Add(a, uint32(hN)))
	hO = os
	goto d7
bQ:
	m.G0 = X + 1024
	m.StepsLeft = b
	return bW
}
func Fn1883(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var as, gy, gz, gA, gB, gC, I, gD, gE, gF, gG, gH, gI, gJ, gK, gL int32
	var gM, gN, gO, aN, c3, c, f, e, ei, ej, ek, bX, bg, bh, el, gP int32
	var gQ, gR, gS, gT, gU, gV, h, gW, gX, c4, bi, em, gY, gZ, c5, en int32
	var aO, aP, bY, bZ, d, g0, c6, c7, eo, ak, ep, bj, c8, g1, J, eq int32
	var er, es, aB, aQ, et, c9, da, db, dc, dd, de, df, g2, b0, bk, bl int32
	var aR, dg, bm, bn, g3, eu, g4, g5, aS, g6, ev, b1, b2, g7, g8, ew int32
	var g9, ex, ha, hb, b3, b4, hc, hd, he, aT, dh, b5, ey, ez, aU, di int32
	var aV, hf, at, aW, eA, b6, hg, eB, bo, eC, hh, eD, eE, eF, eG, eH int32
	var eI, eJ, ab, y, b7, i, z, b8, b9, B, hi, ah, aX, dj, ae, ca int32
	var hj, hk, hl, g, hm, hn, aY, ho, eK, eL, cb, hp, eM, hq, hr, hs int32
	var ht, hu, eN, hv, aZ, hw, hx, hy, hz, hA, hB, hC, eO, hD, hE, hF int32
	var eP, eQ, dk, hG, eR, hH, hI, hJ, hK, hL, hM, hN, hO, hP, eS, hQ int32
	var hR, hS, hT, hU, cc, hV, cd, hW, al, ce, hX, hY, dl, eT, bp, dm int32
	var hZ, dn, do, dp, dq, eU, h0, eV, eW, h1, h2, eX, h3, h4, eY, cf int32
	var h5, a0, bq, br, h6, eZ, h7, e0, h8, h9, ia, ib, ic, e1, id, a1 int32
	var ie, ig, ih, ii, ij, ik, il, e2, im, in, io, e3, e4, dr, ip, e5 int32
	var iq, ir, is, it, iu, iv, iw, ix, iy, e6, iz, iA, iB, iC, iD, iE int32
	var iF, aC, au, av, iG, e7, ds, iH, e8, iI, iJ, iK, iL, iM, cg, iN int32
	var iO, iP, iQ, dt, du, bs, e9, iR, iS, iT, iU, iV, iW, iX, fa, iY int32
	var iZ, dv, dw, i0, fb, i1, i2, fc, i3, i4, i5, i6, i7, i8, i9, ch int32
	var ja, jb, jc, fd, jd, am, je, fe, bt, jf, ff, jg, jh, fg, ji, jj int32
	var jk, jl, jm, fh, fi, fj, fk, fl, jn, jo, a2, aw, K, L, N, jp int32
	var ci, jq, jr, cj, fm, ck, C, js, fn, cl, jt, fo, ju, jv, fp, jw int32
	var fq, jx, fr, jy, fs, ft, dx, jz, cm, jA, fu, jB, ai, aj, jC, dy int32
	var fv, a3, cn, jD, fw, fx, fy, co, cp, dz, jE, jF, jG, dA, jH, a4 int32
	var bu, cq, an, dB, dC, ao, ap, jI, aq, ax, jJ, jK, jL, a5, jM, bv int32
	var fz, dD, D, jN, dE, jO, jP, jQ, jR, jS, dF, jT, jU, jV, ac, dG int32
	var fA, jW, jX, jY, jZ, j0, j1, j2, fB, j3, j4, j5, fC, fD, cr, bw int32
	var fE, fF, j6, fG, j7, j8, dH, j9, ka, kb, kc, kd, fH, dI, ke, fI int32
	var fJ, kf, kg, kh, ki, kj, kk, kl, km, dJ, kn, ko, kp, kq, kr, dK int32
	var ks, bx, cs, kt, ku, kv, by, dL, dM, aD, aE, bz, aF, aG, kw, kx int32
	var ky, af, kz, fK, kA, a6, bA, kB, fL, kC, kD, kE, kF, kG, aH, bB int32
	var dN, ct, aI, bC, cu, bD, kH, kI, kJ, ar, kK, a7, cv, kL, cw, kM int32
	var cx, kN, cy, kO, dO, a8, fM, fN, fO, fP, dP, fQ, fR, fS, dQ, fT int32
	var fU, kP, bE, fV, fW, fX, fY, fZ, cz, a9, aJ, ba, kQ, kR, kS, ay int32
	var kT, f0, f1, f2, dR, dS, f3, f4, dT, f5, f6, f7, dU, kU, f8, dV int32
	var dW, f9, ga, gb, kV, gc, gd, ge, gf, dX, cA, cB, cC, cD, kW, kX int32
	var kY, dY, kZ, bF, bb, bc, bd, bG, dZ, bH, bI, gg, bJ, bK, bL, bM int32
	var k0, bN, k1, k2, k3, aK, k4, k5, k6, k7, cE, k8, k9, O, P, Q int32
	var R, E, F, S, T, G, U, V, W, H, la, cF, cG, cH, cI, cJ int32
	var cK, cL, cM, cN, cO, cP, cQ, cR, lb, gh, X, gi, d0, d1, d2, cS int32
	var d3, d4, cT, d5, d6, d7, cU, lc, ld, bO, le, lf, lg, lh, gj, li int32
	var d8, cV, lj, lk, ll, gk, d9, bP, lm, ea, gl, bQ, ln, lo, lp, gm int32
	var cW, cX, lq, j, k, l, n, o, p, q, r, s, t, u, v, w int32
	var lr, ls, lt, lu, lv, lw, Y, lx, ly, lz, gn int32
	var lA, be, cY, gp, ad, lB, gq, bR, lC, eb, bS, gr, gs, gt, gu, lD int64
	var aL, lE, ec, az, ed, Z, gv, ag, gw, A, aA, lF, bf, ee, ef, gx int64
	var eg, cZ, aM, c0, c1, bT, bU, aa, c2, eh, x int64
	var bV, bW, lG float64
	as = 0
	gy = m.G1
	if gy == 2 {
		goto B
	}
	aN = l0
	c3 = l1
	c = l2
	f = l3
	e = l4
	ei = as
	ej = as
	ek = as
	bX = as
	bg = as
	bh = as
	el = as
	be = 0
C:
	gP = m.G1
	if gP == 2 {
		goto D
	}
	h = as
E:
	gW = m.G1
	if gW == 0 {
		goto F
	}
	aO = c3
	aP = ei
	bY = ej
	bZ = ek
	d = el
G:
	g0 = m.G1
	if g0 == 0 {
		goto H
	}
	b0 = aO
	bk = aP
	bl = bY
	aR = bZ
	dg = bX
	bm = bg
	bn = bh
I:
	g3 = m.G1
	eu = 0
	if base.B2i32(g3 == eu)|base.B2i32(h == eu) != 0 {
		goto J
	}
	aS = dg
K:
	g6 = m.G1
	if g6 == 0 {
		goto L
	}
	b1 = aN
	b2 = b0
M:
	g7 = m.G1
	if base.B2i32(g7 == 0)|base.B2i32(h == 1) != 0 {
		goto N
	}
	ex = b1
O:
	ha = m.G1
	if ha == 0 {
		goto P
	}
	b3 = ex
	b4 = b2
Q:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(h == 2) != 0 {
		goto R
	}
S:
	he = m.G1
	if he == 0 {
		cW = aS
		cX = d
		goto i
	}
	aT = b3
	dh = b4
	b5 = bk
	ey = bl
	ez = aR
	aU = aS
	di = bm
	aV = bn
T:
	hf = m.G1
	if hf == 0 {
		goto U
	}
	eF = dh
	eG = b5
	eH = ey
	eI = ez
	eJ = di
	gp = be
V:
	ab = aT
	y = eF
	b7 = eG
	i = eH
	z = eI
	b8 = aU
	b9 = eJ
	B = aV
	ad = gp
j:
	hi = m.G1
	if hi == 0 {
		goto W
	}
	dj = b7
	ae = b8
	ca = b9
X:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(h == 3) != 0 {
		goto Y
	}
	g = dj
Z:
	hm = m.G1
	if hm == 0 {
		goto aa
	}
	aY = ca
ab:
	ho = m.G1
	if ho == 0 {
		goto ac
	}
	cb = ab
	bR = ad
ad:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(h == 4) != 0 {
		goto ae
	}
af:
	hU = m.G1
	if hU == 0 {
		a2 = cb
		aw = y
		K = z
		L = aY
		N = B
		Z = bR
		goto d
	}
	cc = cb
	bS = bR
ag:
	hV = m.G1
	if hV != 0 {
		goto ah
	}
	cd = base.B2i32(i&255 != 156)
ai:
	hW = m.G1
	if hW == 0 {
		goto aj
	}
	a0 = cc
	bq = cd
	br = B
	aL = bS
ak:
	h6 = m.G1
	if a0 != 0 {
		goto al
	}
	eZ = 1
am:
	if eZ != 0 {
		goto an
	}
ao:
	iE = m.G1
	if iE == 0 {
		goto ap
	}
	aC = a0
	au = bq
	av = br
	az = aL
l:
	iG = m.G1
	if iG == 0 {
		goto aq
	}
	ds = y
ar:
	iH = m.G1
	if base.B2i32(iH == 0)|base.B2i32(h == 6) != 0 {
		goto as
	}
	am = ds
at:
	je = m.G1
	if je == 0 {
		goto au
	}
	bt = z
av:
	jf = m.G1
	if base.B2i32(jf == 0)|base.B2i32(h == 7) != 0 {
		goto aw
	}
	fg = aC
ax:
	ji = m.G1
	if ji == 0 {
		goto ay
	}
	fh = fg
	fi = am
	fj = bt
	fk = au
	fl = av
	ed = az
az:
	jn = m.G1
	if jn == 0 {
		goto aA
	}
aB:
	a2 = fh
	aw = fi
	K = fj
	L = fk
	N = fl
	Z = ed
d:
	jp = m.G1
	if jp != 0 {
		goto aC
	}
	ci = base.B2i32(f != 65)
aD:
	jq = m.G1
	if jq == 0 {
		goto aE
	}
	ck = ci
	C = aw
aF:
	js = m.G1
	if js == 0 {
		goto aG
	}
	cl = ck
aH:
	jt = m.G1
	if base.B2i32(jt == 0)|base.B2i32(h == 8) != 0 {
		goto aI
	}
aJ:
	jv = m.G1
	if jv == 0 {
		ai = cl
		aj = C
		A = Z
		goto c
	}
	fp = cl
aK:
	jw = m.G1
	if jw == 0 {
		goto aL
	}
	ft = fp
	dx = C
aM:
	jz = m.G1
	if jz != 0 {
		goto aN
	}
	cm = base.I32_extend8_s(f)
aO:
	jA = m.G1
	if base.B2i32(jA == 0)|base.B2i32(h == 9) != 0 {
		goto aP
	}
aQ:
	ai = cm
	aj = dx
	A = Z
c:
	jC = m.G1
	if jC == 0 {
		goto aR
	}
	co = ai
	cp = aj
	dz = ae
aS:
	jE = m.G1
	if base.B2i32(jE == 0)|base.B2i32(h == 10) != 0 {
		goto aT
	}
	dA = dz
aU:
	jH = m.G1
	if jH == 0 {
		O = co
		P = cp
		Q = c
		R = f
		E = e
		F = g
		S = i
		T = K
		G = dA
		U = h
		V = L
		W = N
		H = d
		aa = A
		goto b
	}
	a4 = co
	bu = cp
	cq = g
	an = i
	dB = K
	dC = dA
	ao = L
	ap = N
	aA = A
m:
	jI = m.G1
	if jI == 0 {
		goto aV
	}
	aq = dB
	ax = dC
aW:
	jJ = m.G1
	if base.B2i32(jJ == 0)|base.B2i32(h == 11) != 0 {
		goto aX
	}
	a5 = bu
aY:
	jM = m.G1
	if jM == 0 {
		goto aZ
	}
	dD = a4
	D = cq
a0:
	jN = m.G1
	if base.B2i32(jN == 0)|base.B2i32(h == 12) != 0 {
		goto a1
	}
a2:
	kr = m.G1
	if kr == 0 {
		goto a3
	}
	bx = dD
	cs = a5
	cZ = aA
a4:
	kt = m.G1
	if base.B2i32(kt == 0)|base.B2i32(h == 13) != 0 {
		goto a5
	}
a6:
	kv = m.G1
	if kv == 0 {
		O = bx
		P = cs
		Q = c
		R = f
		E = e
		F = D
		S = an
		T = aq
		G = ax
		U = h
		V = ao
		W = ap
		H = d
		aa = cZ
		goto b
	}
	by = bx
	dL = cs
	dM = D
	aD = an
	aE = aq
	bz = ax
	aF = ao
	aG = ap
	aM = cZ
a7:
	kw = m.G1
	if base.B2i32(kw == 0)|base.B2i32(h == 14) != 0 {
		goto a8
	}
	af = dM
a9:
	kz = m.G1
	if kz == 0 {
		goto ba
	}
	a6 = by
	bA = dL
bb:
	kB = m.G1
	if a6 != 0 {
		goto bc
	}
	fL = 1
bd:
	if fL != 0 {
		goto be
	}
bf:
	kF = m.G1
	if kF == 0 {
		goto bg
	}
	aH = a6
	bB = bA
	dN = af
	ct = aD
	aI = aE
	bC = bz
	cu = aF
	bD = aG
	c0 = aM
bh:
	kH = m.G1
	if base.B2i32(kH == 0)|base.B2i32(h == 16) != 0 {
		goto bi
	}
	ar = dN
bj:
	kK = m.G1
	if kK == 0 {
		goto bk
	}
	cz = bB
	a9 = f
	aJ = ct
	ba = cu
	c1 = c0
bl:
	kQ = m.G1
	if base.B2i32(kQ == 0)|base.B2i32(h == 17) != 0 {
		goto bm
	}
	ay = bD
bn:
	kT = m.G1
	if kT == 0 {
		goto bo
	}
	dX = aH
	cA = cz
	cB = aJ
	cC = aI
	cD = bC
	bT = c1
bp:
	kW = m.G1
	if base.B2i32(kW == 0)|base.B2i32(h == 18) != 0 {
		goto bq
	}
	dY = dX
br:
	kZ = m.G1
	if kZ == 0 {
		goto bs
	}
	bF = dY
	bb = cA
	bc = c
	bd = a9
	bG = e
	dZ = ar
	bH = cB
	bI = cC
	gg = cD
	bJ = h
	bK = ba
	bL = ay
	bM = d
	bU = bT
bt:
	k0 = m.G1
	if k0 != 0 {
		goto bu
	}
	bN = 0
bv:
	k1 = m.G1
	if base.B2i32(k1 == 0)|base.B2i32(bJ == 19) != 0 {
		goto bw
	}
	aK = dZ
bx:
	k4 = m.G1
	if k4 == 0 {
		goto by
	}
	cE = bF
bz:
	k8 = m.G1
	if base.B2i32(k8 == 0)|base.B2i32(bJ == 20) != 0 {
		goto bA
	}
bB:
	O = cE
	P = bb
	Q = bc
	R = bd
	E = bG
	F = aK
	S = bH
	T = bI
	G = bN
	U = bJ
	V = bK
	W = bL
	H = bM
	aa = bU
b:
	la = m.G1
	if la == 0 {
		goto bC
	}
	cF = O
	cG = P
	cH = Q
	cI = R
	cJ = E
	cK = F
	cL = S
	cM = T
	cN = G
	cO = U
	cP = V
	cQ = W
	cR = H
	c2 = aa
k:
	lb = m.G1
	if lb != 0 {
		goto bD
	}
	gh = 0
bE:
	X = cF
	gi = cG
	d0 = cH
	d1 = cI
	d2 = cJ
	cS = gh
	d3 = cL
	d4 = cM
	cT = cN
	d5 = cO
	d6 = cP
	d7 = cQ
	cU = cR
	eh = c2
bF:
	lc = m.G1
	if lc == 0 {
		goto bG
	}
	bO = gi
bH:
	le = m.G1
	if le == 0 {
		goto bI
	}
	cV = bO
bJ:
	lj = m.G1
	if base.B2i32(lj == 0)|base.B2i32(d5 == 21) != 0 {
		goto bK
	}
bL:
	ll = m.G1
	if ll == 0 {
		goto bM
	}
	gl = cV
bN:
	bQ = gl
f:
	ln = m.G1
	if base.B2i32(ln == 0)|base.B2i32(d5 == 22) != 0 {
		goto bO
	}
bP:
	lp = m.G1
	if lp != 0 {
		goto bQ
	}
	gm = 7
bR:
	cW = gm
	cX = cU
i:
	lq = m.G1
	if lq == 0 {
		goto bS
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB - 56
	gC = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(gC)))
	gD = *(*int32)(unsafe.Add(a, uint32(I)))
	gE = *(*int32)(unsafe.Add(a, uint32(I)+8))
	gF = *(*int32)(unsafe.Add(a, uint32(I)+12))
	gG = *(*int32)(unsafe.Add(a, uint32(I)+16))
	gH = *(*int32)(unsafe.Add(a, uint32(I)+20))
	gI = *(*int32)(unsafe.Add(a, uint32(I)+24))
	lA = *(*int64)(unsafe.Add(a, uint32(I)+28))
	gJ = *(*int32)(unsafe.Add(a, uint32(I)+36))
	gK = *(*int32)(unsafe.Add(a, uint32(I)+40))
	gL = *(*int32)(unsafe.Add(a, uint32(I)+44))
	gM = *(*int32)(unsafe.Add(a, uint32(I)+48))
	gN = *(*int32)(unsafe.Add(a, uint32(I)+52))
	gO = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aN = gD
	c3 = gO
	c = gE
	f = gF
	e = gG
	ei = gH
	ej = gI
	ek = gJ
	bX = gK
	bg = gL
	bh = gN
	el = gM
	be = lA
	goto C
a:
	lr = m.G2
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = w
	lt = m.G2
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lt))) = lv + 4
	lw = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(lw)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = j
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(Y)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(Y)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(Y)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(Y)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(Y)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(Y)+48)) = v
	*(*int32)(unsafe.Add(a, uint32(Y)+52)) = u
	lx = m.G2
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(lx))) = lz + 56
	m.StepsLeft = b
	return 0
D:
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS - 4
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	h = gV
	goto E
F:
	gX = m.G0
	c4 = gX - 32
	m.G0 = c4
	*(*int32)(unsafe.Add(a, uint32(c4)+28)) = 0
	bi = c3
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	switch em - 173 {
	case 0, 8:
		goto bU
	default:
		c5 = em
	case 3:
		goto bV
	}
bW:
	en = c5 & 255
	aO = bi
	aP = en
	bY = c5
	bZ = base.B2i32(en == 174)
	d = c4
	goto G
bV:
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+2)))
	c5 = gZ
	goto bW
bU:
	gY = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	bi = gY
	goto bT
H:
	if bZ != 0 {
		aT = aN
		dh = aO
		b5 = aP
		ey = bY
		ez = bZ
		aU = bX
		di = bg
		aV = bh
		goto T
	}
	if aP != 36 {
		goto bX
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(c6))))
	if c7 == 0 {
		goto bY
	}
	eo = 0
	ak = 67
	ep = c7
	bj = c6 + 1
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c8 = 66
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(ep&255)+uint32(_consts[10]))))
	J = g1 | eo<<8
	if J <= 1668050785 {
		goto b0
	}
	if J == 1668050786 {
		aB = c8
		aQ = ak
		goto e
	}
	if J == 1952807028 {
		aB = c8
		aQ = ak
		goto e
	}
n:
	eq = base.B2i32(J != 1718382433)
	er = eq & base.B2i32(J != 1919246700)
	if er&base.B2i32(J != 1685026146) != 0 {
		goto o
	}
	if ak&255 != 67 {
		goto o
	}
	aB = 69
	aQ = ak
e:
	et = bj + 1
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if c9 != 0 {
		eo = J
		ak = aB
		ep = c9
		bj = et
		goto bZ
	}
	da = bj
	db = J
	dc = aB
	dd = c9
	de = aQ
	df = et
p:
	g2 = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	b0 = g2
	bk = da
	bl = db
	aR = dc
	dg = dd
	bm = de
	bn = df
	goto I
bX:
	ab = aN
	y = aO
	b7 = aP
	i = bY
	z = 17013876
	b8 = bX
	b9 = bg
	B = bh
	ad = 1
	goto j
bY:
	da = aP
	db = c6
	dc = 67
	dd = c7
	de = bg
	df = bh
	goto p
b1:
	switch ak&255 - 67 {
	case 0, 2:
		aB = 65
		aQ = ak
		goto e
	default:
		goto n
	}
b0:
	if J == 1651273570 {
		goto b1
	}
	if J != 1667785074 {
		goto n
	}
	aB = c8
	aQ = ak
	goto e
o:
	es = base.B2i32(J&16777215 != 6909556)
	if J&16777215 != 6909556 {
		aB = ak
		aQ = es
		goto e
	}
	da = bj
	db = J
	dc = 68
	dd = eq
	de = es
	df = er
	goto p
J:
	m.StepsLeft = b - 1
	g4 = Fn1883(m, aN, b0, c, 65, e)
	a = m.M
	b = m.StepsLeft
	g5 = m.G1
	if g5 == 1 {
		j = aN
		k = b0
		l = c
		n = f
		o = e
		p = bk
		q = bl
		r = aR
		s = dg
		t = bm
		u = bn
		v = d
		x = be
		w = 0
		goto a
	}
	aS = g4
	goto K
L:
	ev = *(*int32)(unsafe.Add(a, uint32(e)))
	if ev == 0 {
		cW = aS
		cX = d
		goto i
	}
	b1 = aR & 255
	b2 = ev
	goto M
N:
	m.StepsLeft = b - 1
	g8 = Fn2045(m, b2, b1, c)
	a = m.M
	b = m.StepsLeft
	ew = 1
	g9 = m.G1
	if g9 == ew {
		j = b1
		k = b2
		l = c
		n = f
		o = e
		p = bk
		q = bl
		r = aR
		s = aS
		t = bm
		u = bn
		v = d
		x = be
		w = ew
		goto a
	}
	ex = g8
	goto O
P:
	hb = *(*int32)(unsafe.Add(a, uint32(e)))
	b3 = hb
	b4 = base.I32_extend8_s(f)
	goto Q
R:
	m.StepsLeft = b - 1
	Fn2044(m, b3, b4, c)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == 1 {
		j = b3
		k = b4
		l = c
		n = f
		o = e
		p = bk
		q = bl
		r = aR
		s = aS
		t = bm
		u = bn
		v = d
		x = be
		w = 2
		goto a
	}
	goto S
U:
	at = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	eA = aW - 154
	switch eA {
	case 0, 2:
	default:
		a4 = aT
		bu = at
		cq = b5
		an = aW
		dB = eA
		dC = aU
		ao = di
		ap = aV
		aA = be
		goto m
	}
	b6 = 16958676
	cY = -1
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(at)+5)))
	eB = hg & 8
	if eB != 0 {
		ab = aT
		y = at
		b7 = b5
		i = aW
		z = b6
		b8 = aU
		b9 = eB
		B = aV
		ad = cY
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, uint32(at)+8))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	hh = base.B2i32(eC != 48)
	if eC != 48 {
		ab = aT
		y = at
		b7 = bo
		i = aW
		z = b6
		b8 = aU
		b9 = hh
		B = aV
		ad = cY
		goto j
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+1)))
	eE = base.B2i32(eD&223 == 88)
	if eD&223 == 88 {
		a4 = aT
		bu = at
		cq = bo
		an = aW
		dB = b6
		dC = aU
		ao = eE
		ap = aV
		aA = cY
		goto m
	}
	eF = at
	eG = bo
	eH = aW
	eI = b6
	eJ = eE
	gp = cY
	goto V
W:
	ah = 0
	aX = i&255 - 118
	switch aX {
	case 0, 36, 38:
	default:
		O = ab
		P = y
		Q = c
		R = f
		E = e
		F = ah
		S = i
		T = z
		G = ah
		U = h
		V = aX
		W = B
		H = d
		aa = ad
		goto b
	case 4:
		by = ab
		dL = y
		dM = ah
		aD = i
		aE = z
		bz = ah
		aF = aX
		aG = B
		aM = ad
		goto a7
	case 37:
		aH = ab
		bB = y
		dN = ah
		ct = i
		aI = z
		bC = ah
		cu = aX
		bD = B
		c0 = ad
		goto bh
	case 53:
		bF = ab
		bb = y
		bc = c
		bd = f
		bG = e
		dZ = ah
		bH = i
		bI = z
		gg = ah
		bJ = h
		bK = aX
		bL = B
		bM = d
		bU = ad
		goto bt
	}
	dj = ah
	ae = ah
	ca = aX
	goto X
Y:
	m.StepsLeft = b - 1
	hk = Fn1739(m, ab)
	a = m.M
	b = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		j = ab
		k = y
		l = c
		n = f
		o = e
		p = dj
		q = i
		r = z
		s = ae
		t = ca
		u = B
		v = d
		x = ad
		w = 3
		goto a
	}
	g = hk
	goto Z
aa:
	if g == 0 {
		cF = ab
		cG = y
		cH = c
		cI = f
		cJ = e
		cK = g
		cL = i
		cM = z
		cN = ae
		cO = h
		cP = ca
		cQ = B
		cR = d
		c2 = ad
		goto k
	}
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(y)+5)))
	aY = base.B2i32(hn&8 == 0)
	goto ab
ac:
	if aY != 0 {
		cc = ab
		bS = ad
		goto ag
	}
	lB = int64(*(*int32)(unsafe.Add(a, uint32(y)+8)))
	gq = lB * ad
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	eL = base.B2i32(eK&144 == 0)
	if eK&144 == 0 {
		fh = eL
		fi = y
		fj = z
		fk = aY
		fl = B
		ed = gq
		goto az
	}
	cb = eL
	bR = gq
	goto ad
ae:
	eM = 0
	hq = m.G1
	if hq == 2 {
		goto b2
	}
	aZ = g
	eb = bR
b3:
	hw = m.G1
	if hw == 2 {
		goto b4
	}
	eO = eM
b5:
	hD = m.G1
	hE = m.G1
	if hE != 0 {
		goto b6
	}
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+17)))
	eP = base.B2i32(hF&144 == 0)
b7:
	if eP != 0 {
		goto b8
	}
	eQ = 1
b9:
	dk = 0
	hG = m.G1
	if base.B2i32(hG == dk)|base.B2i32(eO == dk) != 0 {
		goto ca
	}
	eR = dk
cb:
	if eR != 0 {
		goto cc
	}
cd:
	hI = m.G1
	if hI == 0 {
		goto ce
	}
q:
	hT = m.G1
	if hT == 1 {
		j = cb
		k = y
		l = c
		n = f
		o = e
		p = g
		q = i
		r = z
		s = ae
		t = aY
		u = B
		v = d
		x = bR
		w = 4
		goto a
	}
	goto af
b2:
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht - 12
	hu = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(hu)))
	hv = *(*int32)(unsafe.Add(a, uint32(eN)))
	lC = *(*int64)(unsafe.Add(a, uint32(eN)+4))
	aZ = hv
	eb = lC
	goto b3
cf:
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = 0
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO + 4
	hP = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = aZ
	*(*int64)(unsafe.Add(a, uint32(eS)+4)) = eb
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS + 12
	goto q
b4:
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz - 4
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	eO = hC
	goto b5
b6:
	eP = eM
	goto b7
b8:
	eQ = hD
	goto b9
ca:
	eR = eQ
	goto cb
cc:
	m.StepsLeft = b - 1
	Fn1730(m, aZ)
	a = m.M
	b = m.StepsLeft
	hH = m.G1
	if hH == 1 {
		goto cf
	}
	goto cd
ce:
	hJ = 4
	*(*uint16)(unsafe.Add(a, uint32(aZ)+16)) = uint16(hJ)
	*(*int64)(unsafe.Add(a, uint32(aZ))) = eb
	goto q
ah:
	cd = aY
	goto ai
aj:
	if cd != 0 {
		aC = cc
		au = cd
		av = B
		az = bS
		goto l
	}
	al = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ce = d + 16
	gr = 0
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if hX != 48 {
		goto r
	}
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(al)+1)))
	if hY|32 != 120 {
		goto r
	}
	dl = 1
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eT = 1
	bp = dl + eT
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(al+dl+eT))))
	if dm == 48 {
		dl = bp
		goto cg
	}
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(dm)+uint32(_consts[11]))))
	if hZ&8 == 0 {
		goto ch
	}
	dn = dm
	do = bp
	gs = gr
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dp = 1
	gt = base.I64_extend_i32_u((int32(uint32(base.I32_extend8_s(dn<<(uint(dp)%32)))>>7)&9+dn)&15) | gs<<4
	dq = do + dp
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(al+do+dp))))
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(eU)+uint32(_consts[11]))))
	if h0&8 != 0 {
		dn = eU
		do = dq
		gs = gt
		goto ci
	}
	eV = dq
	gu = gt
	eW = al + dq
cj:
	*(*int64)(unsafe.Add(a, uint32(ce))) = gu
	if 16 < eV-bp {
		eY = 2
		goto s
	}
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(eW))))
	cf = base.B2i32(h1 != 0)
ck:
	if cf != 0 {
		aC = cc
		au = cf
		av = ce
		az = bS
		goto l
	}
	lD = *(*int64)(unsafe.Add(a, uint32(d)+16))
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	a0 = base.B2i32(h5&144 == 0)
	bq = cf
	br = ce
	aL = lD * bS
	goto ak
s:
	cf = eY
	goto ck
r:
	m.StepsLeft = b - 1
	h2 = Fn9845(m, al, 16946245)
	a = m.M
	b = m.StepsLeft
	eX = h2 & 1073741823
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(al+eX))))
	m.StepsLeft = b - 1
	h4 = Fn1838(m, al, ce, eX+base.B2i32(h3 != 0), 1)
	a = m.M
	b = m.StepsLeft
	eY = h4
	goto s
ch:
	eV = bp
	gu = gr
	eW = al + bp
	goto cj
al:
	eZ = h6
	goto am
an:
	h7 = m.G1
	if base.B2i32(h7 == 0)|base.B2i32(h == 5) != 0 {
		goto cl
	}
cm:
	iD = m.G1
	if iD == 0 {
		a2 = a0
		aw = y
		K = z
		L = bq
		N = br
		Z = aL
		goto d
	}
	goto ao
cl:
	e0 = 0
	h8 = m.G1
	if h8 == 2 {
		goto cn
	}
	a1 = g
	ec = aL
co:
	ie = m.G1
	if ie == 2 {
		goto cp
	}
	e2 = e0
cq:
	im = m.G1
	in = m.G1
	if in != 0 {
		goto cr
	}
	io = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+17)))
	e3 = base.B2i32(io&144 == 0)
cs:
	if e3 != 0 {
		goto ct
	}
	e4 = 1
cu:
	dr = 0
	ip = m.G1
	if base.B2i32(ip == dr)|base.B2i32(e2 == dr) != 0 {
		goto cv
	}
	e5 = dr
cw:
	if e5 != 0 {
		goto cx
	}
cy:
	ir = m.G1
	if ir == 0 {
		goto cz
	}
t:
	iC = m.G1
	if iC == 1 {
		j = a0
		k = y
		l = c
		n = f
		o = e
		p = g
		q = i
		r = z
		s = ae
		t = bq
		u = br
		v = d
		x = aL
		w = 5
		goto a
	}
	goto cm
cn:
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib - 12
	ic = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(ic)))
	id = *(*int32)(unsafe.Add(a, uint32(e1)))
	lE = *(*int64)(unsafe.Add(a, uint32(e1)+4))
	a1 = id
	ec = lE
	goto co
cA:
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = 0
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix + 4
	iy = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = a1
	*(*int64)(unsafe.Add(a, uint32(e6)+4)) = ec
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB + 12
	goto t
cp:
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii - 4
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	e2 = il
	goto cq
cr:
	e3 = e0
	goto cs
ct:
	e4 = im
	goto cu
cv:
	e5 = e4
	goto cw
cx:
	m.StepsLeft = b - 1
	Fn1730(m, a1)
	a = m.M
	b = m.StepsLeft
	iq = m.G1
	if iq == 1 {
		goto cA
	}
	goto cy
cz:
	is = 4
	*(*uint16)(unsafe.Add(a, uint32(a1)+16)) = uint16(is)
	*(*int64)(unsafe.Add(a, uint32(a1))) = ec
	goto t
ap:
	iF = 4
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(iF)
	*(*int64)(unsafe.Add(a, uint32(g))) = aL
	a2 = a0
	aw = y
	K = z
	L = bq
	N = br
	Z = aL
	goto d
aq:
	e7 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e7
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	ds = e7
	goto ar
as:
	e8 = 0
	iI = m.G1
	if iI == 2 {
		goto cB
	}
	dt = aC
	du = 16811799
	bs = d
	e9 = e8
cC:
	iR = m.G1
	if iR == 2 {
		goto cD
	}
	fa = e8
cE:
	iY = m.G1
	if iY == 0 {
		goto cF
	}
	dw = e9
cG:
	i0 = m.G1
	fb = 0
	if base.B2i32(i0 == fb)|base.B2i32(fa == fb) != 0 {
		goto cH
	}
	fc = bs
cI:
	i3 = m.G1
	if i3 == 0 {
		goto cJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	jd = m.G1
	if jd == 1 {
		j = aC
		k = ds
		l = c
		n = f
		o = e
		p = g
		q = i
		r = z
		s = ae
		t = au
		u = av
		v = d
		x = az
		w = 6
		goto a
	}
	am = fd
	goto at
cB:
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL - 16
	iM = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(iM)))
	iN = *(*int32)(unsafe.Add(a, uint32(cg)))
	iO = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	iP = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	iQ = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	dt = iN
	du = iO
	bs = iP
	e9 = iQ
	goto cC
cK:
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = 0
	i6 = m.G2
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = i8 + 4
	i9 = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = dt
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = du
	*(*int32)(unsafe.Add(a, uint32(ch)+8)) = bs
	*(*int32)(unsafe.Add(a, uint32(ch)+12)) = dw
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc + 16
	fd = 0
	goto u
cD:
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU - 4
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	fa = iX
	goto cE
cF:
	iZ = m.G0
	dv = iZ - 16
	m.G0 = dv
	*(*int32)(unsafe.Add(a, uint32(dv)+12)) = bs
	dw = dv
	goto cG
cH:
	m.StepsLeft = b - 1
	i1 = Fn1740(m, dt, du, bs)
	a = m.M
	b = m.StepsLeft
	i2 = m.G1
	if i2 == 1 {
		goto cK
	}
	fc = i1
	goto cI
cJ:
	m.G0 = dw + 16
	fd = fc
	goto u
au:
	fe = base.B2i32(am == 0)
	if am == 0 {
		X = aC
		gi = am
		d0 = c
		d1 = f
		d2 = e
		cS = g
		d3 = i
		d4 = fe
		cT = ae
		d5 = h
		d6 = au
		d7 = av
		cU = d
		eh = az
		goto bF
	}
	bt = fe
	goto av
aw:
	ff = 1
	m.StepsLeft = b - 1
	jg = Fn1729(m, g, am, -1, ff, 1149)
	a = m.M
	b = m.StepsLeft
	jh = m.G1
	if jh == ff {
		j = aC
		k = am
		l = c
		n = f
		o = e
		p = g
		q = i
		r = bt
		s = ae
		t = au
		u = av
		v = d
		x = az
		w = 7
		goto a
	}
	fg = jg
	goto ax
ay:
	jj = base.B2i32(i&255 != 154)
	if i&255 != 154 {
		a2 = jj
		aw = am
		K = bt
		L = au
		N = av
		Z = az
		goto d
	}
	jk = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	jl = Fn1919(m, jk, g)
	a = m.M
	b = m.StepsLeft
	jm = 8
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(jm)
	a2 = jl
	aw = am
	K = bt
	L = au
	N = av
	Z = az
	goto d
aA:
	jo = 4
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(jo)
	*(*int64)(unsafe.Add(a, uint32(g))) = ed
	goto aB
aC:
	ci = a2
	goto aD
aE:
	if ci != 0 {
		ft = ci
		dx = aw
		goto aM
	}
	jr = base.B2i32(i&255 != 156)
	if i&255 != 156 {
		ai = jr
		aj = aw
		A = Z
		goto c
	}
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(g)+16)))
	fm = cj & 4
	if fm != 0 {
		ai = fm
		aj = cj
		A = Z
		goto c
	}
	ck = cj & 40
	C = cj
	goto aF
aG:
	if ck != 0 {
		fp = ck
		goto aK
	}
	fn = base.B2i32(C&2 == 0)
	if C&2 == 0 {
		ai = fn
		aj = C
		A = Z
		goto c
	}
	cl = fn
	goto aH
aI:
	fo = 1
	m.StepsLeft = b - 1
	Fn1836(m, g, fo)
	a = m.M
	b = m.StepsLeft
	ju = m.G1
	if ju == fo {
		j = cl
		k = C
		l = c
		n = f
		o = e
		p = g
		q = i
		r = K
		s = ae
		t = L
		u = N
		v = d
		x = Z
		w = 8
		goto a
	}
	goto aJ
aL:
	if C&32 == 0 {
		goto cL
	}
	gw = Z
cM:
	fs = C&62016 | 4
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(fs)
	ai = fs
	aj = C
	A = gw
	goto c
cL:
	gv = int64(-9223372036854775807 - 1)
	bV = *(*float64)(unsafe.Add(a, uint32(g)))
	if base.F64_lt(bV, float64(-9.223372036854775e+18)) == 0 {
		goto cN
	}
	ag = gv
cO:
	jx = base.B2i32(ag == 9223372036854775807)
	if ag == 9223372036854775807 {
		ai = jx
		aj = C
		A = ag
		goto c
	}
	fr = base.F64_ne(base.F64_convert_i64_s(ag), bV)
	if fr != 0 {
		ai = fr
		aj = C
		A = ag
		goto c
	}
	if base.I64_reinterpret_f64(bV) < 0 {
		goto cP
	}
cQ:
	*(*int64)(unsafe.Add(a, uint32(g))) = ag
	gw = ag
	goto cM
cN:
	fq = base.F64_gt(bV, float64(9.223372036854775e+18))
	if fq != 0 {
		ai = fq
		aj = C
		A = gv
		goto c
	}
	ag = base.I64_trunc_sat_f64_s(bV)
	goto cO
cP:
	jy = base.B2i32(ag == 0)
	if ag == 0 {
		ai = jy
		aj = C
		A = ag
		goto c
	}
	goto cQ
aN:
	cm = ft
	goto aO
aP:
	fu = 1
	m.StepsLeft = b - 1
	Fn2044(m, g, cm, fu)
	a = m.M
	b = m.StepsLeft
	jB = m.G1
	if jB == fu {
		j = cm
		k = dx
		l = c
		n = f
		o = e
		p = g
		q = i
		r = K
		s = ae
		t = L
		u = N
		v = d
		x = Z
		w = 9
		goto a
	}
	goto aQ
aR:
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(g)+16)))
	if dy&44 != 0 {
		goto cR
	}
	a3 = dy
cS:
	cn = 0
	jD = base.B2i32(c == 1)
	if c == 1 {
		O = jD
		P = a3
		Q = c
		R = f
		E = e
		F = g
		S = i
		T = K
		G = cn
		U = h
		V = L
		W = N
		H = d
		aa = A
		goto b
	}
	fw = a3 & 2
	if fw == 0 {
		goto cT
	}
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(g)+18)))
	fy = base.B2i32(c == fx)
	if c == fx {
		O = fy
		P = a3
		Q = c
		R = f
		E = e
		F = g
		S = i
		T = K
		G = cn
		U = h
		V = L
		W = N
		H = d
		aa = A
		goto b
	}
	co = fy
	cp = a3
	dz = cn
	goto aS
cR:
	fv = dy & 65533
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(fv)
	a3 = fv
	goto cS
cT:
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(c)
	O = fw
	P = a3
	Q = c
	R = f
	E = e
	F = g
	S = i
	T = K
	G = cn
	U = h
	V = L
	W = N
	H = d
	aa = A
	goto b
aT:
	m.StepsLeft = b - 1
	jF = Fn1803(m, g, c)
	a = m.M
	b = m.StepsLeft
	jG = m.G1
	if jG == 1 {
		j = co
		k = cp
		l = c
		n = f
		o = e
		p = g
		q = i
		r = K
		s = dz
		t = L
		u = N
		v = d
		x = A
		w = 10
		goto a
	}
	dA = jF
	goto aU
aV:
	aq = d + 28
	ax = 0
	goto aW
aX:
	m.StepsLeft = b - 1
	jK = Fn1883(m, a4, bu, c, f, aq)
	a = m.M
	b = m.StepsLeft
	jL = m.G1
	if jL == 1 {
		j = a4
		k = bu
		l = c
		n = f
		o = e
		p = cq
		q = an
		r = aq
		s = ax
		t = ao
		u = ap
		v = d
		x = aA
		w = 11
		goto a
	}
	a5 = jK
	goto aY
aZ:
	bv = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if a5 != 0 {
		O = a4
		P = a5
		Q = c
		R = f
		E = e
		F = bv
		S = an
		T = aq
		G = ax
		U = h
		V = ao
		W = ap
		H = d
		aa = aA
		goto b
	}
	fz = base.B2i32(bv == 0)
	if bv == 0 {
		O = fz
		P = a5
		Q = c
		R = f
		E = e
		F = bv
		S = an
		T = aq
		G = ax
		U = h
		V = ao
		W = ap
		H = d
		aa = aA
		goto b
	}
	dD = fz
	D = bv
	goto a0
a1:
	dE = 0
	jO = m.G1
	if jO == 2 {
		goto cU
	}
	ac = D
	dG = dE
	fA = dE
cV:
	jW = m.G1
	if jW == 2 {
		goto cW
	}
	fB = dE
cX:
	j3 = m.G1
	j4 = m.G1
	if j4 != 0 {
		goto cY
	}
	j5 = m.G0
	fC = j5 - 16
	m.G0 = fC
	fD = int32(*(*uint16)(unsafe.Add(a, uint32(ac)+16)))
	cr = fD
	bw = fC
	fE = fD & 45
cZ:
	if fE != 0 {
		goto c0
	}
	fF = 1
c1:
	if fF != 0 {
		goto c2
	}
	fJ = cr
c3:
	kf = m.G1
	if kf == 0 {
		goto c4
	}
v:
	kq = m.G1
	if kq == 1 {
		j = dD
		k = a5
		l = c
		n = f
		o = e
		p = D
		q = an
		r = aq
		s = ax
		t = ao
		u = ap
		v = d
		x = aA
		w = 12
		goto a
	}
	goto a2
cU:
	jP = m.G2
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = jR - 12
	jS = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(jS)))
	jT = *(*int32)(unsafe.Add(a, uint32(dF)))
	jU = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	jV = *(*int32)(unsafe.Add(a, uint32(dF)+8))
	ac = jT
	dG = jU
	fA = jV
	goto cV
c5:
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(ki))) = 0
	kj = m.G2
	kk = m.G2
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(kj))) = kl + 4
	km = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = ac
	*(*int32)(unsafe.Add(a, uint32(dJ)+4)) = cr
	*(*int32)(unsafe.Add(a, uint32(dJ)+8)) = bw
	kn = m.G2
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(kn))) = kp + 12
	goto v
cW:
	jX = m.G2
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = jZ - 4
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	fB = j2
	goto cX
cY:
	cr = dG
	bw = fA
	fE = dG
	goto cZ
c0:
	fF = j3
	goto c1
c2:
	j6 = m.G1
	fG = 0
	if base.B2i32(j6 == fG)|base.B2i32(fB == fG) != 0 {
		goto c6
	}
	dH = cr
c7:
	j9 = m.G1
	if j9 != 0 {
		goto c8
	}
	if dH&2 != 0 {
		goto w
	}
	ka = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	kb = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+18)))
	m.StepsLeft = b - 1
	kd = Fn1838(m, ka, bw+8, kb, kc)
	a = m.M
	b = m.StepsLeft
	if 1 < kd {
		goto w
	}
	lF = *(*int64)(unsafe.Add(a, uint32(bw)+8))
	ee = lF
x:
	*(*int64)(unsafe.Add(a, uint32(ac))) = ee
	dI = 4
y:
	ke = int32(*(*uint16)(unsafe.Add(a, uint32(ac)+16)))
	fI = ke&-3520 | dI
c9:
	fJ = fI
	goto c3
c6:
	m.StepsLeft = b - 1
	j7 = Fn1837(m, ac, ac)
	a = m.M
	b = m.StepsLeft
	j8 = m.G1
	if j8 == 1 {
		goto c5
	}
	dH = j7
	goto c7
c8:
	fI = dH
	goto c9
w:
	bW = *(*float64)(unsafe.Add(a, uint32(ac)))
	if base.F64_lt(bW, float64(-9.223372036854775e+18)) != 0 {
		bf = int64(-9223372036854775807 - 1)
		goto z
	}
	if base.F64_gt(bW, float64(9.223372036854775e+18)) != 0 {
		bf = 9223372036854775807
		goto z
	}
	bf = base.I64_trunc_sat_f64_s(bW)
z:
	if base.F64_eq(bW, float64(0)) != 0 {
		ee = bf
		goto x
	}
	fH = 8
	if uint64(bf-2251799813685248) < 18442240474082181120 {
		dI = fH
		goto y
	}
	if base.I64_reinterpret_f64(bW) != base.I64_reinterpret_f64(base.F64_convert_i64_s(bf)) {
		dI = fH
		goto y
	}
	ee = bf
	goto x
c4:
	kg = fJ & 64493
	*(*uint16)(unsafe.Add(a, uint32(ac)+16)) = uint16(kg)
	m.G0 = bw + 16
	goto v
a3:
	dK = int32(*(*uint16)(unsafe.Add(a, uint32(D)+16)))
	if dK&8 != 0 {
		goto da
	}
	ef = *(*int64)(unsafe.Add(a, uint32(D)))
	if ef == int64(-9223372036854775807-1) {
		goto db
	}
	gx = 0 - ef
	*(*int64)(unsafe.Add(a, uint32(D))) = gx
	eg = gx
A:
	bx = base.I32_extend8_s(f)
	cs = dK
	cZ = eg
	goto a4
da:
	lG = *(*float64)(unsafe.Add(a, uint32(D)))
	*(*float64)(unsafe.Add(a, uint32(D))) = base.F64_neg(lG)
	eg = aA
	goto A
db:
	*(*int64)(unsafe.Add(a, uint32(D))) = 4890909195324358656
	ks = dK&62016 | 8
	*(*uint16)(unsafe.Add(a, uint32(D)+16)) = uint16(ks)
	eg = ef
	goto A
a5:
	m.StepsLeft = b - 1
	Fn2044(m, D, bx, c)
	a = m.M
	b = m.StepsLeft
	ku = m.G1
	if ku == 1 {
		j = bx
		k = cs
		l = c
		n = f
		o = e
		p = D
		q = an
		r = aq
		s = ax
		t = ao
		u = ap
		v = d
		x = cZ
		w = 13
		goto a
	}
	goto a6
a8:
	m.StepsLeft = b - 1
	kx = Fn1739(m, by)
	a = m.M
	b = m.StepsLeft
	ky = m.G1
	if ky == 1 {
		j = by
		k = dL
		l = c
		n = f
		o = e
		p = dM
		q = aD
		r = aE
		s = bz
		t = aF
		u = aG
		v = d
		x = aM
		w = 14
		goto a
	}
	af = kx
	goto a9
ba:
	fK = base.B2i32(af == 0)
	if af == 0 {
		cF = by
		cG = fK
		cH = c
		cI = f
		cJ = e
		cK = af
		cL = aD
		cM = aE
		cN = bz
		cO = h
		cP = aF
		cQ = aG
		cR = d
		c2 = aM
		goto k
	}
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(af)+17)))
	a6 = base.B2i32(kA&144 == 0)
	bA = fK
	goto bb
bc:
	fL = kB
	goto bd
be:
	kC = m.G1
	if base.B2i32(kC == 0)|base.B2i32(h == 15) != 0 {
		goto dc
	}
dd:
	kE = m.G1
	if kE == 0 {
		goto de
	}
	goto bf
dc:
	m.StepsLeft = b - 1
	Fn1730(m, af)
	a = m.M
	b = m.StepsLeft
	kD = m.G1
	if kD == 1 {
		j = a6
		k = bA
		l = c
		n = f
		o = e
		p = af
		q = aD
		r = aE
		s = bz
		t = aF
		u = aG
		v = d
		x = aM
		w = 15
		goto a
	}
	goto dd
de:
	O = a6
	P = bA
	Q = c
	R = f
	E = e
	F = af
	S = aD
	T = aE
	G = 0
	U = h
	V = aF
	W = aG
	H = d
	aa = aM
	goto b
bg:
	kG = 1
	*(*uint16)(unsafe.Add(a, uint32(af)+16)) = uint16(kG)
	O = a6
	P = bA
	Q = c
	R = f
	E = e
	F = af
	S = aD
	T = aE
	G = 0
	U = h
	V = aF
	W = aG
	H = d
	aa = aM
	goto b
bi:
	m.StepsLeft = b - 1
	kI = Fn1739(m, aH)
	a = m.M
	b = m.StepsLeft
	kJ = m.G1
	if kJ == 1 {
		j = aH
		k = bB
		l = c
		n = f
		o = e
		p = dN
		q = ct
		r = aI
		s = bC
		t = cu
		u = bD
		v = d
		x = c0
		w = 16
		goto a
	}
	ar = kI
	goto bj
bk:
	if ar == 0 {
		cF = aH
		cG = bB
		cH = c
		cI = f
		cJ = e
		cK = ar
		cL = ct
		cM = aI
		cN = bC
		cO = h
		cP = cu
		cQ = bD
		cR = d
		c2 = c0
		goto k
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	cv = a7 + 2
	if cv&3 == 0 {
		a8 = cv
		goto g
	}
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(cv))))
	if kL == 0 {
		goto df
	}
	gn = 3
	cw = a7 + gn
	if cw&gn == 0 {
		a8 = cw
		goto g
	}
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(cw))))
	if kM == 0 {
		bE = cw
		goto h
	}
	cx = a7 + 4
	if cx&3 == 0 {
		a8 = cx
		goto g
	}
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(cx))))
	if kN == 0 {
		bE = cx
		goto h
	}
	cy = a7 + 5
	if cy&3 == 0 {
		a8 = cy
		goto g
	}
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
	if kO == 0 {
		bE = cy
		goto h
	}
	dO = a7 + 6
	if dO&3 != 0 {
		bE = dO
		goto h
	}
	a8 = dO
g:
	fM = a8 - 5
	fN = a8 - 4
dg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fO = 4
	fP = fM + fO
	dP = fN + fO
	fQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	fR = -2139062144
	if (16843008-fQ|fQ)&fR == fR {
		fM = fP
		fN = dP
		goto dg
	}
	fS = fP
	dQ = dP
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fT = 1
	fU = fS + fT
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(dQ))))
	if kP != 0 {
		fS = fU
		dQ = dQ + fT
		goto dh
	}
	bE = fU
h:
	fV = bE - cv
di:
	fW = fV & 1073741823
	fX = 1
	fY = base.I32_div_s(fW-fX, int32(2))
	fZ = fY + fX
	cz = fZ
	a9 = fY
	aJ = fW
	ba = a7
	c1 = base.I64_extend_i32_u(fZ)
	goto bl
df:
	fV = 0
	goto di
bm:
	m.StepsLeft = b - 1
	kR = Fn1684(m, aH, c1)
	a = m.M
	b = m.StepsLeft
	kS = m.G1
	if kS == 1 {
		j = aH
		k = cz
		l = c
		n = a9
		o = e
		p = ar
		q = aJ
		r = aI
		s = bC
		t = ba
		u = bD
		v = d
		x = c1
		w = 17
		goto a
	}
	ay = kR
	goto bn
bo:
	f0 = 0
	f1 = base.B2i32(ay == f0)
	if f1 == f0 {
		goto dj
	}
	gc = f1
	gd = cz
	ge = aJ
	gf = aI
dk:
	dX = gc
	cA = gd
	cB = ge
	cC = gf
	cD = 0
	bT = base.I64_extend_i32_u(a9)
	goto bp
dj:
	f2 = 0
	if 3 <= uint32(aJ) {
		goto dl
	}
	dW = f2
	f9 = aJ
	ga = aI
dm:
	gb = dW + ay
	kV = 0
	*(*uint8)(unsafe.Add(a, uint32(gb))) = uint8(kV)
	gc = gb
	gd = dW
	ge = f9
	gf = ga
	goto dk
dl:
	dR = f2
	dS = 0
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f3 = dS + ba
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(f3+3))))
	dT = 1
	f5 = 7
	f6 = 9
	f7 = 2
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(f3+f7))))
	kU = (int32(uint32(base.I32_extend8_s(f4<<(uint(dT)%32)))>>(uint(f5)%32))&f6+f4)&15 | (int32(uint32(base.I32_extend8_s(dU<<(uint(dT)%32)))>>(uint(f5)%32))&f6+dU)<<4
	*(*uint8)(unsafe.Add(a, uint32(dR+ay))) = uint8(kU)
	f8 = dR + dT
	dV = dS + f7
	if dV < aJ-2 {
		dR = f8
		dS = dV
		goto dn
	}
	dW = f8
	f9 = dV
	ga = dU
	goto dm
bq:
	m.StepsLeft = b - 1
	kX = Fn1729(m, ar, ay, bT, 0, 1149)
	a = m.M
	b = m.StepsLeft
	kY = m.G1
	if kY == 1 {
		j = dX
		k = cA
		l = c
		n = a9
		o = e
		p = ar
		q = cB
		r = cC
		s = cD
		t = ba
		u = ay
		v = d
		x = bT
		w = 18
		goto a
	}
	dY = kX
	goto br
bs:
	*(*uint8)(unsafe.Add(a, uint32(ar)+18)) = uint8(c)
	O = dY
	P = cA
	Q = c
	R = a9
	E = e
	F = ar
	S = cB
	T = cC
	G = cD
	U = h
	V = ba
	W = ay
	H = d
	aa = bT
	goto b
bu:
	bN = gg
	goto bv
bw:
	m.StepsLeft = b - 1
	k2 = Fn1739(m, bF)
	a = m.M
	b = m.StepsLeft
	k3 = m.G1
	if k3 == 1 {
		j = bF
		k = bb
		l = bc
		n = bd
		o = bG
		p = dZ
		q = bH
		r = bI
		s = bN
		t = bK
		u = bL
		v = bM
		x = bU
		w = 19
		goto a
	}
	aK = k2
	goto bx
by:
	if aK != 0 {
		k5 = 4
		*(*uint16)(unsafe.Add(a, uint32(aK)+16)) = uint16(k5)
		k6 = *(*int32)(unsafe.Add(a, uint32(bb)+8))
		k7 = int32(*(*uint8)(unsafe.Add(a, uint32(k6)+4)))
		*(*int64)(unsafe.Add(a, uint32(aK))) = base.I64_extend_i32_u(base.B2i32(k7 == 0))
		cE = base.I32_extend8_s(bd)
		goto bz
	}
	O = bF
	P = bb
	Q = bc
	R = bd
	E = bG
	F = 0
	S = bH
	T = bI
	G = bN
	U = bJ
	V = bK
	W = bL
	H = bM
	aa = bU
	goto b
bA:
	m.StepsLeft = b - 1
	Fn2044(m, aK, cE, bc)
	a = m.M
	b = m.StepsLeft
	k9 = m.G1
	if k9 == 1 {
		j = cE
		k = bb
		l = bc
		n = bd
		o = bG
		p = aK
		q = bH
		r = bI
		s = bN
		t = bK
		u = bL
		v = bM
		x = bU
		w = 20
		goto a
	}
	goto bB
bC:
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	cW = G
	cX = H
	goto i
bD:
	gh = cK
	goto bE
bG:
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(X)+83)))
	bO = ld
	goto bH
bI:
	if bO != 0 {
		bQ = bO
		goto f
	}
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(X)+84)))
	if lf != 0 {
		bQ = bO
		goto f
	}
	lg = 1
	*(*uint8)(unsafe.Add(a, uint32(X)+83)) = uint8(lg)
	lh = *(*int32)(unsafe.Add(a, uint32(X)+220))
	if 0 < lh {
		goto do
	}
dp:
	gj = 0
	*(*uint16)(unsafe.Add(a, uint32(X)+332)) = uint16(gj)
	li = *(*int32)(unsafe.Add(a, uint32(X)+328))
	*(*int32)(unsafe.Add(a, uint32(X)+328)) = li + 1
	d8 = *(*int32)(unsafe.Add(a, uint32(X)+288))
	if d8 == gj {
		bQ = d8
		goto f
	}
	cV = d8
	goto bJ
do:
	*(*int32)(unsafe.Add(a, uint32(X)+320)) = 1
	goto dp
bK:
	m.StepsLeft = b - 1
	Fn1725(m, cV, 16779118, 0)
	a = m.M
	b = m.StepsLeft
	lk = m.G1
	if lk == 1 {
		j = X
		k = cV
		l = d0
		n = d1
		o = d2
		p = cS
		q = d3
		r = d4
		s = cT
		t = d6
		u = d7
		v = cU
		x = eh
		w = 21
		goto a
	}
	goto bL
bM:
	gk = *(*int32)(unsafe.Add(a, uint32(X)+288))
	*(*int32)(unsafe.Add(a, uint32(gk)+12)) = 7
	d9 = *(*int32)(unsafe.Add(a, uint32(gk)+164))
	if d9 == 0 {
		bQ = d9
		goto f
	}
	bP = d9
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bP)+12)) = 7
	lm = *(*int32)(unsafe.Add(a, uint32(bP)+40))
	*(*int32)(unsafe.Add(a, uint32(bP)+40)) = lm + 1
	ea = *(*int32)(unsafe.Add(a, uint32(bP)+164))
	if ea != 0 {
		bP = ea
		goto dq
	}
	gl = ea
	goto bN
bO:
	m.StepsLeft = b - 1
	Fn1787(m, cS)
	a = m.M
	b = m.StepsLeft
	lo = m.G1
	if lo == 1 {
		j = X
		k = bQ
		l = d0
		n = d1
		o = d2
		p = cS
		q = d3
		r = d4
		s = cT
		t = d6
		u = d7
		v = cU
		x = eh
		w = 22
		goto a
	}
	goto bP
bQ:
	gm = cT
	goto bR
bS:
	m.G0 = cX + 32
	m.StepsLeft = b
	return cW
}
func Fn2354(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, fb, fc, fd, fe, ff, i, fg, fh, fi, fj, fk, fl, fm, fn, fo int32
	var fp, fq, fr, fs, ft, e, g, aa, O, U, cL, cM, cN, bG, cO, bH int32
	var bI, cP, aN, fu, fv, fw, fx, fy, fz, fA, t, fB, fC, cQ, cR, bJ int32
	var f, P, fD, cS, cT, fE, fF, bK, aO, aP, fG, cU, ao, cV, cW, fH int32
	var cX, fI, bL, cY, aQ, aR, ab, cZ, c0, c1, aS, c2, c3, c4, c5, bM int32
	var bN, ap, c6, fJ, c7, fK, aT, V, fL, c8, c9, aq, da, aU, fM, fN int32
	var aV, fO, db, fP, fQ, aW, fR, fS, dc, aX, dd, de, df, dg, dh, aY int32
	var aZ, a0, fT, bO, bP, fU, bQ, di, dj, dk, dl, dm, fV, dn, do, dp int32
	var fW, dq, dr, bR, W, ac, ad, u, v, fX, fY, fZ, a1, bS, f0, ds int32
	var ar, dt, a2, f1, f2, a3, f3, f4, du, f5, bT, f6, dv, bU, dw, dx int32
	var dy, dz, dA, o, a4, k, f7, f8, f9, ga, gb, gc, a5, gd, ge, gf int32
	var gg, as, ae, dB, dC, gh, gi, gj, gk, gl, gm, gn, dD, gp, gq, dE int32
	var dF, dG, w, Q, dH, dI, dJ, gr, dK, dL, dM, dN, gs, gt, gu, gv int32
	var a6, dO, gw, dP, gx, gy, gz, bV, gA, dQ, gB, gC, gD, gE, dR, af int32
	var gF, gG, gH, gI, gJ, gK, gL, a7, gM, gN, gO, dS, gP, bW, gQ, at int32
	var gR, dT, gS, ag, gT, gU, gV, gW, gX, r, gY, gZ, g0, g1, g2, g3 int32
	var g4, g5, g6, g7, g8, dU, bX, l, X, bY, dV, a8, dW, bZ, b0, dX int32
	var g9, ha, hb, hc, hd, he, hf, ah, hg, hh, dY, hi, dZ, hj, a9, x int32
	var ai, ba, hk, d0, d1, d2, b1, aj, bb, R, ak, hl, d3, hm, hn, c int32
	var ho, hp, hq, d4, bc, hr, hs, bd, ht, d5, hu, hv, hw, hx, hy, b2 int32
	var hz, hA, hB, be, au, b3, hC, hD, hE, hF, hG, hH, hI, b4, hJ, d6 int32
	var hK, hL, y, hM, hN, d7, hO, hP, hQ, hR, d8, d9, hS, hT, hU, hV int32
	var hW, hX, b5, hY, hZ, h0, b6, ea, h1, b7, h2, Y, h3, eb, h4, b8 int32
	var av, h5, h6, aw, h7, b9, h8, h9, ia, ib, ic, ax, id, ie, ig, ih int32
	var z, n, ay, ec, ii, ij, ik, il, im, in, io, bf, ip, ed, iq, S int32
	var ee, ir, is, it, iu, iv, ef, iw, ix, al, iy, eg, iz, eh, iA, iB int32
	var iC, bg, ei, iD, iE, iF, ca, cb, iG, ej, az, iH, ek, cc, cd, ce int32
	var cf, iI, iJ, iK, iL, iM, iN, aA, iO, iP, iQ, cg, iR, ch, iS, bh int32
	var bi, iT, ci, el, em, en, eo, bj, bk, bl, iU, bm, ep, eq, er, es int32
	var cj, aB, bn, bo, bp, iV, et, eu, ev, ck, ew, cl, cm, cn, iW, co int32
	var ex, iX, cp, am, cq, bq, br, bs, iY, iZ, cr, bt, i0, ey, cs, ct int32
	var bu, i1, i2, i3, i4, i5, ez, bv, cu, i6, cv, cw, eA, eB, eC, eD int32
	var eE, i7, i8, bw, i9, aC, aD, aE, aF, aG, aH, aI, aJ, ja, jb, jc int32
	var jd, je, jf, s, jg, jh, ji, eF, jj, bx, jk, jl, eG, eH, jm, jn int32
	var eI, eJ, Z, h, eK, cx, cy, cz, jo, jp, by, jq, eL, jr, js, A int32
	var jt, eM, eN, T, ju, jv, cA, jw, cB, eO, eP, jx, eQ, eR, jy, jz int32
	var eS, eT, jA, bz, cC, jB, bA, bB, cD, jC, jD, jE, p, jF, jG, bC int32
	var jH, jI, jJ, eU, jK, eV, eW, jL, aK, jM, jN, jO, bD, aL, jP, jQ int32
	var jR, eX, jS, eY, eZ, e0, cE, jT, cF, e1, cG, cH, jU, jV, e2, jW int32
	var bE, aM, jX, jY, jZ, bF, j0, cI, e3, j1, e4, e5, e6, j2, e7, e8 int32
	var e9, j3, j4, cJ, j5, j6, q, j7, B, C, D, E, F, G, H, I int32
	var J, K, L, N, j8, j9, ka, kb, kc, kd, j, ke, kf, kg int32
	var an, kh, fa, cK int64
	_, _ = gB, i2
	d = 0
	fb = m.G1
	if fb == 2 {
		goto w
	}
	e = l0
	g = l1
	aa = l2
	O = l3
	U = l4
	cL = d
	cM = d
	cN = d
	bG = d
	cO = d
	bH = d
	bI = d
	cP = d
	aN = d
x:
	fu = m.G1
	if fu == 2 {
		goto y
	}
	t = d
z:
	fB = m.G1
	if fB == 0 {
		goto A
	}
	bJ = cL
	f = cN
	P = cO
B:
	fD = m.G1
	if fD == 0 {
		goto C
	}
	bK = bJ
	aO = cM
	aP = cP
D:
	fG = m.G1
	if fG == 0 {
		goto E
	}
	c1 = bK
	aS = aO
	c2 = bG
	c3 = bH
	c4 = bI
F:
	c5 = c1
	bM = c2
	bN = c3
	ap = c4
	c6 = aN
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fJ = m.G1
	if fJ == 0 {
		goto H
	}
	aT = c5
	V = c6
I:
	fL = m.G1
	if fL == 0 {
		goto J
	}
	c8 = aT
	c9 = bN
K:
	aq = c8
	da = bM
	aU = c9
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fM = m.G1
	if fM == 0 {
		goto M
	}
	aV = da
N:
	fO = m.G1
	db = 0
	if base.B2i32(fO == db)|base.B2i32(t == db) != 0 {
		goto O
	}
	aW = aV
P:
	fR = m.G1
	if fR == 0 {
		goto Q
	}
	df = aq
	dg = aW
	dh = aU
R:
	aY = df
	aZ = dg
	a0 = dh
S:
	fT = m.G1
	if fT == 0 {
		goto T
	}
	bP = ap
U:
	fU = m.G1
	if fU == 0 {
		bR = aY
		W = aS
		ac = aZ
		ad = a0
		u = bP
		v = V
		goto l
	}
	bQ = aY
	di = aS
	dj = aZ
	dk = a0
	dl = bP
	dm = V
V:
	fV = m.G1
	if fV == 0 {
		goto W
	}
	dq = di
	dr = dj
X:
	bR = bQ
	W = dq
	ac = dr
	ad = dk
	u = dl
	v = dm
l:
	fX = m.G1
	if fX == 0 {
		goto Y
	}
	a1 = bR
	bS = P
Z:
	f0 = m.G1
	if f0 == 0 {
		goto aa
	}
	ds = bS
ab:
	ar = aa
	dt = a1
	a2 = ds
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f1 = m.G1
	if f1 == 0 {
		goto ad
	}
	a3 = dt
ae:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(t == 1) != 0 {
		goto af
	}
	bT = a3
ag:
	f6 = m.G1
	if f6 == 0 {
		goto ah
	}
	dy = ar
	dz = bT
	dA = a2
ai:
	o = dy
	a4 = dz
	k = dA
aj:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(t == 2) != 0 {
		goto ak
	}
	bW = O
al:
	gQ = m.G1
	if gQ == 0 {
		goto am
	}
	at = bW
an:
	gR = m.G1
	if at != 0 {
		goto ao
	}
	dT = 1
ap:
	if dT != 0 {
		goto aq
	}
	eH = at
ar:
	jm = m.G1
	if jm == 0 {
		goto as
	}
	eJ = eH
	Z = ac
at:
	h = g
	eK = eJ
	cx = a4
	cy = W
	cz = ad
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jo = m.G1
	if jo == 0 {
		goto av
	}
	by = eK
aw:
	jq = m.G1
	if base.B2i32(jq == 0)|base.B2i32(t == 4) != 0 {
		goto ax
	}
	A = cz
ay:
	jt = m.G1
	if jt == 0 {
		goto az
	}
	bA = by
	bB = cx
	cD = cy
aA:
	jC = m.G1
	if base.B2i32(jC == 0)|base.B2i32(t == 5) != 0 {
		goto aB
	}
	p = cD
aC:
	jF = m.G1
	if jF == 0 {
		goto aD
	}
	bC = bA
aE:
	jH = m.G1
	if jH == 0 {
		goto aF
	}
	bD = bC
	aL = bB
aG:
	jP = m.G1
	if base.B2i32(jP == 0)|base.B2i32(t == 6) != 0 {
		goto aH
	}
	eX = bD
aI:
	jS = m.G1
	if jS == 0 {
		goto aJ
	}
	e0 = eX
	cE = aL
aK:
	jT = m.G1
	if jT == 0 {
		goto aL
	}
	e1 = e0
aM:
	cG = e1
	cH = cE
m:
	jU = m.G1
	if jU == 0 {
		goto aN
	}
	bE = cG
	aM = cH
aO:
	jX = m.G1
	if base.B2i32(jX == 0)|base.B2i32(t == 7) != 0 {
		goto aP
	}
	bF = bE
aQ:
	j0 = m.G1
	if j0 == 0 {
		goto aR
	}
	e3 = h
aS:
	j1 = m.G1
	if j1 == 0 {
		goto aT
	}
	e4 = e3
	e5 = bF
	e6 = aM
aU:
	j2 = m.G1
	if j2|p == 0 {
		q = k
		goto a
	}
	e7 = e4
	e8 = e5
	e9 = e6
aV:
	j3 = m.G1
	if j3 == 0 {
		goto aW
	}
	cJ = e
aX:
	j5 = m.G1
	if base.B2i32(j5 == 0)|base.B2i32(t == 8) != 0 {
		goto aY
	}
aZ:
	q = k
a:
	j7 = m.G1
	if j7 == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 56
	ff = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ff)))
	fg = *(*int32)(unsafe.Add(a, uint32(i)))
	fh = *(*int32)(unsafe.Add(a, uint32(i)+8))
	fi = *(*int32)(unsafe.Add(a, uint32(i)+12))
	fj = *(*int32)(unsafe.Add(a, uint32(i)+16))
	fk = *(*int32)(unsafe.Add(a, uint32(i)+20))
	fl = *(*int32)(unsafe.Add(a, uint32(i)+24))
	fm = *(*int32)(unsafe.Add(a, uint32(i)+28))
	fn = *(*int32)(unsafe.Add(a, uint32(i)+32))
	fo = *(*int32)(unsafe.Add(a, uint32(i)+36))
	fp = *(*int32)(unsafe.Add(a, uint32(i)+40))
	fq = *(*int32)(unsafe.Add(a, uint32(i)+44))
	fr = *(*int32)(unsafe.Add(a, uint32(i)+48))
	fs = *(*int32)(unsafe.Add(a, uint32(i)+52))
	ft = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e = fg
	g = ft
	aa = fh
	O = fi
	U = fj
	cL = fk
	cM = fl
	cN = fm
	bG = fn
	cO = fo
	bH = fp
	bI = fq
	cP = fr
	aN = fs
	goto x
b:
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = N
	ka = m.G2
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = kc + 4
	kd = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(j))) = B
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = H
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = I
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = J
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = K
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = aP
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = L
	ke = m.G2
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = kg + 56
	m.StepsLeft = b
	return 0
y:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 4
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	t = fA
	goto z
A:
	fC = m.G0
	cQ = fC + -64
	m.G0 = cQ
	cR = 0
	bJ = base.B2i32(aa == cR)
	f = cQ
	P = cR
	goto B
C:
	if bJ != 0 {
		q = P
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if cS&33562624 != 0 {
		q = P
		goto a
	}
	cT = U*48 + O + 8
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(cT)+12)))
	if fE&80 != 0 {
		q = P
		goto a
	}
	fF = *(*int32)(unsafe.Add(a, uint32(g)+44))
	bK = cS
	aO = base.B2i32(fF == 0)
	aP = cT
	goto D
E:
	if aO != 0 {
		bQ = bK
		di = aO
		dj = bG
		dk = bH
		dl = bI
		dm = aN
		goto V
	}
	cU = 0
	ao = g
	cV = cU
	cW = cU
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fH = *(*int32)(unsafe.Add(a, uint32(ao)+60))
	if fH != 0 {
		goto a2
	}
	cX = 1
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+4)))
	if fI&cX != 0 {
		goto a3
	}
	bL = cV
a4:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	aQ = base.B2i32(cY != 136) & base.B2i32(cY != 139)
	if aQ != 0 {
		goto a5
	}
	aR = bL
a6:
	if aQ != 0 {
		goto a7
	}
	ab = cW
a8:
	cZ = *(*int32)(unsafe.Add(a, uint32(ao)+44))
	if cZ != 0 {
		ao = cZ
		cV = aR
		cW = ab
		goto a1
	}
	c0 = base.B2i32(ab == 0)
	if ab == 0 {
		bR = c0
		W = aR
		ac = aQ
		ad = ab
		u = bL
		v = aN
		goto l
	}
	c1 = c0
	aS = aR
	c2 = aQ
	c3 = ab
	c4 = g
	goto F
a2:
	q = 0
	goto a
a3:
	bL = cX
	goto a4
a5:
	aR = 1
	goto a6
a7:
	ab = 1
	goto a8
H:
	c7 = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	fK = *(*int32)(unsafe.Add(a, uint32(c7)))
	aT = base.B2i32(fK <= 0)
	V = c7
	goto I
J:
	if aT != 0 {
		aY = aT
		aZ = bM
		a0 = bN
		goto S
	}
	c8 = V + 8
	c9 = 0
	goto K
M:
	fN = *(*int32)(unsafe.Add(a, uint32(aq)))
	aV = fN
	goto N
O:
	m.StepsLeft = b - 1
	fP = Fn1882(m, e, aV)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		B = e
		C = g
		D = aa
		E = O
		F = aq
		G = aS
		H = aV
		I = P
		J = aU
		K = ap
		L = V
		N = 0
		goto b
	}
	aW = fP
	goto P
Q:
	if aW == 0 {
		goto a9
	}
	fS = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	if fS != 1164 {
		q = 0
		goto a
	}
a9:
	dc = aq + 16
	aX = aU + 1
	dd = *(*int32)(unsafe.Add(a, uint32(V)))
	de = base.B2i32(aX < dd)
	if aX < dd {
		aq = dc
		da = de
		aU = aX
		goto L
	}
	df = dc
	dg = de
	dh = aX
	goto R
T:
	bO = *(*int32)(unsafe.Add(a, uint32(ap)+44))
	if bO != 0 {
		c5 = aY
		bM = aZ
		bN = a0
		ap = bO
		c6 = V
		goto G
	}
	bP = bO
	goto U
W:
	dn = *(*int32)(unsafe.Add(a, uint32(g)+60))
	do = 0
	dp = base.B2i32(dn == do)
	if dp == do {
		goto ba
	}
bb:
	dq = bQ & 1
	dr = dp
	goto X
ba:
	fW = *(*int32)(unsafe.Add(a, uint32(dn)+8))
	if fW == 0 {
		q = P
		goto a
	}
	goto bb
Y:
	fY = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if fY != 0 {
		q = P
		goto a
	}
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	a1 = base.B2i32(fZ != 44)
	bS = 0
	goto Z
aa:
	if a1 != 0 {
		o = aa
		a4 = a1
		k = bS
		goto aj
	}
	ds = 0
	goto ab
ad:
	f2 = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	a3 = f2
	goto ae
af:
	m.StepsLeft = b - 1
	f4 = Fn2354(m, e, g, a3, O, U)
	a = m.M
	b = m.StepsLeft
	du = 1
	f5 = m.G1
	if f5 == du {
		B = e
		C = g
		D = ar
		E = O
		F = a3
		G = W
		H = ac
		I = a2
		J = ad
		K = u
		L = v
		N = du
		goto b
	}
	bT = f4
	goto ag
ah:
	dv = bT + a2
	bU = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	dx = base.B2i32(dw == 44)
	if dw == 44 {
		ar = bU
		dt = dx
		a2 = dv
		goto ac
	}
	dy = bU
	dz = dx
	dA = dv
	goto ai
ak:
	f8 = m.G1
	if f8 == 2 {
		goto bc
	}
	as = O
	ae = o
	dB = d
	dC = d
bd:
	gh = m.G1
	if gh == 2 {
		goto be
	}
	dD = d
bf:
	gp = m.G1
	if gp == 0 {
		goto bg
	}
	w = dB
	Q = dC
	dH = d
	dI = d
	dJ = d
bh:
	gr = m.G1
	if gr == 0 {
		goto bi
	}
	bV = as
bj:
	gA = m.G1
	dQ = 0
	if base.B2i32(gA == dQ)|base.B2i32(dD == dQ) != 0 {
		goto bk
	}
bl:
	gD = m.G1
	if gD == 0 {
		goto bm
	}
	dR = Q
bn:
	af = dR
c:
	gF = m.G1
	if gF == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gP = m.G1
	if gP == 1 {
		B = e
		C = g
		D = o
		E = O
		F = a4
		G = W
		H = ac
		I = k
		J = ad
		K = u
		L = v
		N = 2
		goto b
	}
	bW = dS
	goto al
bc:
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb - 16
	gc = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(gc)))
	gd = *(*int32)(unsafe.Add(a, uint32(a5)))
	ge = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	gf = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	gg = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	as = ge
	ae = gd
	dB = gf
	dC = gg
	goto bd
bp:
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = 0
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK + 4
	gL = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = ae
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = Q
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + 16
	dS = 0
	goto n
be:
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk - 4
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	dD = gn
	goto bf
bg:
	gq = m.G0
	dE = gq - 32
	m.G0 = dE
	dF = U*48 + as
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(dF+20))))
	w = dE
	Q = 0
	dH = dG & 64
	dI = dF
	dJ = dG
	goto bh
bi:
	if dH != 0 {
		af = Q
		goto c
	}
	dK = 8
	dL = dI + dK
	dM = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	dN = dM & 1
	if dJ&dK != 0 {
		goto bq
	}
	if dN != 0 {
		af = Q
		goto c
	}
br:
	if dM&3 == 0 {
		goto e
	}
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(as)+20)))
	if gu&64 == 0 {
		goto e
	}
	if U <= 0 {
		goto e
	}
	gv = *(*int32)(unsafe.Add(a, uint32(ae)+36))
	a6 = as + 20
	dO = U
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gw = *(*int32)(unsafe.Add(a, uint32(a6+4)))
	if gv != gw {
		goto bt
	}
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if gx&64 != 0 {
		af = Q
		goto c
	}
e:
	gy = *(*int32)(unsafe.Add(a, uint32(dL)+16))
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = gy
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 1239
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 1162
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 0
	gz = 3
	*(*uint16)(unsafe.Add(a, uint32(w)+24)) = uint16(gz)
	bV = w + 4
	goto bj
bq:
	if dN == 0 {
		af = Q
		goto c
	}
	gs = *(*int32)(unsafe.Add(a, uint32(ae)+36))
	gt = *(*int32)(unsafe.Add(a, uint32(dL)+16))
	if gs == gt {
		goto br
	}
	af = Q
	goto c
bt:
	dP = dO - 1
	if dP != 0 {
		a6 = a6 + 48
		dO = dP
		goto bs
	}
	goto e
bk:
	m.StepsLeft = b - 1
	gB = Fn1844(m, bV, ae)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		goto bp
	}
	goto bl
bm:
	gE = int32(*(*uint16)(unsafe.Add(a, uint32(w)+24)))
	dR = gE
	goto bn
bo:
	m.G0 = w + 32
	dS = af
	goto n
am:
	if bW == 0 {
		q = k
		goto a
	}
	at = base.B2i32(W == 0)
	goto an
ao:
	dT = gR
	goto ap
aq:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(t == 3) != 0 {
		goto bu
	}
	bx = at
bv:
	jk = m.G1
	if jk == 0 {
		goto bw
	}
	eG = bx
bx:
	eH = eG
	goto ar
bu:
	ag = 0
	gT = m.G1
	if gT == 2 {
		goto by
	}
	dU = ag
	bX = ag
	l = e
	X = aP
	bY = ag
	dV = ag
	a8 = o
	dW = ag
	bZ = d
	b0 = d
	dX = d
bz:
	g9 = m.G1
	if g9 == 2 {
		goto bA
	}
	ah = ag
bB:
	hg = m.G1
	if hg == 0 {
		goto bC
	}
	a9 = dU
	x = dV
	ai = dW
	ba = dX
bD:
	hk = m.G1
	if hk == 0 {
		goto bE
	}
	d1 = bX
	d2 = bZ
bF:
	b1 = a9
	aj = d1
	bb = bY
	R = d2
	ak = b0
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hl = m.G1
	d3 = 0
	if base.B2i32(hl == d3)|base.B2i32(ah == d3) != 0 {
		goto bH
	}
	c = b1
bI:
	ho = m.G1
	if ho == 0 {
		goto bJ
	}
	bc = bb
bK:
	hr = m.G1
	if hr == 0 {
		goto bL
	}
	bd = aj
bM:
	ht = m.G1
	if base.B2i32(ht == 0)|base.B2i32(ah == 1) != 0 {
		goto bN
	}
	b7 = bd
bO:
	h2 = m.G1
	if h2 == 0 {
		bj = b7
		bk = bc
		bl = ak
		goto o
	}
	Y = b7
bP:
	h3 = m.G1
	if h3 == 0 {
		goto bQ
	}
	b8 = bc
	av = ak
bR:
	h5 = m.G1
	if h5 == 0 {
		goto bS
	}
	aw = b8
bT:
	h7 = m.G1
	if base.B2i32(h7 == 0)|base.B2i32(ah == 2) != 0 {
		goto bU
	}
	ch = Y
bV:
	iS = m.G1
	if iS == 0 {
		bj = ch
		bk = aw
		bl = av
		goto o
	}
	bh = ch
	bi = aw
bW:
	iT = m.G1
	if iT == 0 {
		goto bX
	}
	en = bi
	eo = av
bY:
	bj = bh
	bk = en
	bl = eo
o:
	iU = m.G1
	if iU == 0 {
		goto bZ
	}
	er = c
	es = R
b0:
	cj = er
	aB = bj
	bn = bk
	bo = es
	bp = bl
b1:
	iV = m.G1
	if iV == 0 {
		goto b2
	}
	ck = cj
	ew = aB
	cl = bn
	cm = bo
	cn = bp
b3:
	iW = m.G1
	if iW == 0 {
		goto b4
	}
	cp = ck
	am = ew
	cq = X
	bq = cl
	br = cm
	bs = cn
p:
	iY = m.G1
	if iY == 0 {
		goto b5
	}
	cr = cp
	bt = cq
b6:
	i0 = m.G1
	if i0 == 0 {
		goto b7
	}
	ct = cr
	bu = l
b8:
	i1 = m.G1
	if base.B2i32(i1 == 0)|base.B2i32(ah == 3) != 0 {
		goto b9
	}
ca:
	i4 = m.G1
	if i4 == 0 {
		goto cb
	}
	ez = ct
cc:
	bv = ez
	cu = bu
q:
	i6 = m.G1
	if i6|am == 0 {
		bw = bv
		goto f
	}
	cv = bv
	cw = am
	eA = cu
	eB = bt
	eC = bq
	eD = br
	eE = bs
cd:
	i7 = m.G1
	if base.B2i32(i7 == 0)|base.B2i32(ah == 4) != 0 {
		goto ce
	}
cf:
	bw = cv
f:
	i9 = m.G1
	if i9 == 0 {
		goto cg
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	jj = m.G1
	if jj == 1 {
		B = e
		C = g
		D = o
		E = at
		F = a4
		G = W
		H = ac
		I = k
		J = ad
		K = u
		L = v
		N = 3
		goto b
	}
	bx = eF
	goto bv
by:
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW - 44
	gX = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(gX)))
	gY = *(*int32)(unsafe.Add(a, uint32(r)))
	gZ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	g0 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	g1 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	g2 = *(*int32)(unsafe.Add(a, uint32(r)+24))
	g3 = *(*int32)(unsafe.Add(a, uint32(r)+28))
	g4 = *(*int32)(unsafe.Add(a, uint32(r)+32))
	g5 = *(*int32)(unsafe.Add(a, uint32(r)+36))
	g6 = *(*int32)(unsafe.Add(a, uint32(r)+40))
	g7 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g8 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	dU = g0
	bX = g8
	l = gY
	X = gZ
	bY = g1
	dV = g2
	a8 = g7
	dW = g3
	bZ = g4
	b0 = g5
	dX = g6
	goto bz
d:
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = aJ
	jc = m.G2
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = je + 4
	jf = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = aD
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = aG
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = ai
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = aH
	*(*int32)(unsafe.Add(a, uint32(s)+36)) = aI
	*(*int32)(unsafe.Add(a, uint32(s)+40)) = ba
	jg = m.G2
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = ji + 44
	eF = 0
	goto r
bA:
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc - 4
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	ah = hf
	goto bB
bC:
	hh = m.G0
	dY = hh - 32
	m.G0 = dY
	hi = *(*int32)(unsafe.Add(a, uint32(l)))
	dZ = *(*int32)(unsafe.Add(a, uint32(X)+8))
	hj = int32(*(*int16)(unsafe.Add(a, uint32(dZ)+34)))
	a9 = base.B2i32(hj <= 0)
	x = dY
	ai = hi
	ba = dZ
	goto bD
bE:
	if a9 != 0 {
		ck = a9
		ew = bX
		cl = bY
		cm = bZ
		cn = b0
		goto b3
	}
	d0 = 0
	d1 = d0
	d2 = d0
	goto bF
bH:
	m.StepsLeft = b - 1
	hm = Fn1684(m, ai, 52)
	a = m.M
	b = m.StepsLeft
	hn = m.G1
	if hn == 1 {
		aC = b1
		aD = aj
		aE = l
		aF = X
		aG = bb
		aH = R
		aI = ak
		aJ = 0
		goto d
	}
	c = hm
	goto bI
bJ:
	if c == 0 {
		cj = c
		aB = aj
		bn = bb
		bo = R
		bp = ak
		goto b1
	}
	an = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = an
	*(*int64)(unsafe.Add(a, uint32(c))) = an
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = an
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = an
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = an
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = an
	hp = 65535
	*(*uint16)(unsafe.Add(a, uint32(c)+34)) = uint16(hp)
	hq = 168
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(hq)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+32)) = uint16(R)
	d4 = *(*int32)(unsafe.Add(a, uint32(X)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ba
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d4
	bc = d4
	goto bK
bL:
	if aj != 0 {
		Y = aj
		goto bP
	}
	hs = *(*int32)(unsafe.Add(a, uint32(l)))
	bd = hs
	goto bM
bN:
	d5 = 0
	hu = m.G1
	if hu == 2 {
		goto ch
	}
	be = bd
	au = c
	b3 = d5
ci:
	hC = m.G1
	if hC == 2 {
		goto cj
	}
	b4 = d5
ck:
	hJ = m.G1
	d6 = 0
	if base.B2i32(hJ == d6)|base.B2i32(b4 == d6) != 0 {
		goto cl
	}
	y = b3
cm:
	hM = m.G1
	if hM == 0 {
		goto cn
	}
co:
	hN = m.G1
	if base.B2i32(hN == 0)|base.B2i32(b4 == 1) != 0 {
		goto cp
	}
cq:
	hP = m.G1
	if hP == 0 {
		goto cr
	}
cs:
	hQ = m.G1
	if hQ == 0 {
		goto ct
	}
s:
	hR = m.G1
	if hR == 0 {
		goto cu
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ea = 1
	h1 = m.G1
	if h1 == ea {
		aC = c
		aD = bd
		aE = l
		aF = X
		aG = bc
		aH = R
		aI = ak
		aJ = ea
		goto d
	}
	b7 = b6
	goto bO
ch:
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx - 12
	hy = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(hy)))
	hz = *(*int32)(unsafe.Add(a, uint32(b2)))
	hA = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	hB = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	be = hz
	au = hB
	b3 = hA
	goto ci
t:
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = d9
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW + 4
	hX = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = be
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(b5)+8)) = d8
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 + 12
	b6 = 0
	goto g
cj:
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF - 4
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	b4 = hI
	goto ck
cl:
	m.StepsLeft = b - 1
	hK = Fn1684(m, be, 72)
	a = m.M
	b = m.StepsLeft
	hL = m.G1
	if hL == 1 {
		d8 = b3
		d9 = 0
		goto t
	}
	y = hK
	goto cm
cn:
	if y != 0 {
		goto cs
	}
	if au == 0 {
		goto s
	}
	goto co
cp:
	m.StepsLeft = b - 1
	Fn1664(m, be, au)
	a = m.M
	b = m.StepsLeft
	d7 = 1
	hO = m.G1
	if hO == d7 {
		d8 = y
		d9 = d7
		goto t
	}
	goto cq
cr:
	b6 = y
	goto g
ct:
	*(*int64)(unsafe.Add(a, uint32(y)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(y))) = 17179869185
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = au
	goto s
cu:
	b6 = y
	goto g
bQ:
	eb = *(*int32)(unsafe.Add(a, uint32(Y)))
	h4 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	b8 = eb
	av = base.B2i32(eb < h4)
	goto bR
bS:
	if av != 0 {
		bh = Y
		bi = b8
		goto bW
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(l)))
	aw = h6
	goto bT
bU:
	b9 = 0
	h8 = m.G1
	if h8 == 2 {
		goto cv
	}
	z = aw
	n = Y
	ay = c
	ec = b9
	fa = 0
cw:
	ii = m.G1
	if ii == 2 {
		goto cx
	}
	bf = b9
cy:
	ip = m.G1
	if ip == 0 {
		goto cz
	}
	S = ec
	ee = b9
cA:
	ir = m.G1
	if ir == 0 {
		goto cB
	}
	cK = fa
cC:
	iv = m.G1
	ef = 0
	if base.B2i32(iv == ef)|base.B2i32(bf == ef) != 0 {
		goto cD
	}
	al = S
cE:
	iy = m.G1
	if al != 0 {
		goto cF
	}
	eg = 1
cG:
	if eg == 0 {
		az = al
		goto cH
	}
	iz = m.G1
	if base.B2i32(iz == 0)|base.B2i32(bf == 1) != 0 {
		goto cI
	}
cJ:
	iB = m.G1
	iC = m.G1
	if iC != 0 {
		goto cK
	}
	bg = base.B2i32(ay == 0)
cL:
	if bg != 0 {
		goto cM
	}
	ei = 1
cN:
	if ei != 0 {
		goto cO
	}
cP:
	iF = m.G1
	if iF == 0 {
		goto cQ
	}
	ca = bg
	cb = al
u:
	iG = m.G1
	if iG != 0 {
		goto cR
	}
	ej = ca
cS:
	az = ej
cH:
	iH = m.G1
	if iH == 0 {
		goto cT
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	iR = m.G1
	if iR == 1 {
		aC = c
		aD = Y
		aE = l
		aF = X
		aG = aw
		aH = R
		aI = av
		aJ = 2
		goto d
	}
	ch = cg
	goto bV
cv:
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib - 24
	ic = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(ic)))
	id = *(*int32)(unsafe.Add(a, uint32(ax)))
	ie = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	ig = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	kh = *(*int64)(unsafe.Add(a, uint32(ax)+16))
	ih = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	z = id
	n = ih
	ay = ie
	ec = ig
	fa = kh
	goto cw
i:
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = cf
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM + 4
	iN = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = z
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = cd
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = ce
	*(*int64)(unsafe.Add(a, uint32(aA)+16)) = cK
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ + 24
	cg = 0
	goto h
cx:
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il - 4
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	bf = io
	goto cy
cz:
	ed = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ed << 1
	iq = *(*int32)(unsafe.Add(a, uint32(z)+380))
	S = ed<<5 | 8
	ee = base.B2i32(uint32(iq) <= uint32(n))
	goto cA
cB:
	if ee != 0 {
		goto j
	}
	is = *(*int32)(unsafe.Add(a, uint32(z)+372))
	if uint32(is) <= uint32(n) {
		goto cU
	}
	it = *(*int32)(unsafe.Add(a, uint32(z)+376))
	if uint32(n) < uint32(it) {
		goto j
	}
	iu = int32(*(*uint16)(unsafe.Add(a, uint32(z)+334)))
	if uint32(S) <= uint32(iu) {
		ca = n
		cb = S
		goto u
	}
j:
	cK = base.I64_extend_i32_u(S)
	goto cC
cU:
	if 129 <= uint32(S) {
		goto j
	}
	ca = n
	cb = S
	goto u
cD:
	m.StepsLeft = b - 1
	iw = Fn1685(m, z, n, cK)
	a = m.M
	b = m.StepsLeft
	ix = m.G1
	if ix == 1 {
		cd = n
		ce = S
		cf = 0
		goto i
	}
	al = iw
	goto cE
cF:
	eg = iy
	goto cG
cI:
	m.StepsLeft = b - 1
	Fn1864(m, z, n)
	a = m.M
	b = m.StepsLeft
	eh = 1
	iA = m.G1
	if iA == eh {
		cd = n
		ce = al
		cf = eh
		goto i
	}
	goto cJ
cK:
	bg = n
	goto cL
cM:
	ei = iB
	goto cN
cO:
	iD = m.G1
	if base.B2i32(iD == 0)|base.B2i32(bf == 2) != 0 {
		goto cV
	}
cW:
	goto cP
cV:
	m.StepsLeft = b - 1
	Fn1664(m, z, ay)
	a = m.M
	b = m.StepsLeft
	iE = m.G1
	if iE == 1 {
		cd = bg
		ce = al
		cf = 2
		goto i
	}
	goto cW
cQ:
	cg = 0
	goto h
cR:
	ej = cb
	goto cS
cT:
	ek = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = ek + 1
	cc = az + ek<<4
	*(*int32)(unsafe.Add(a, uint32(cc+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(cc+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(cc+8))) = ay
	cg = az
	goto h
bX:
	*(*int32)(unsafe.Add(a, uint32(bh))) = bi + 1
	ci = bh + bi<<4
	*(*int32)(unsafe.Add(a, uint32(ci+20))) = 0
	el = ci + 12
	*(*int64)(unsafe.Add(a, uint32(el))) = 0
	em = ci + 8
	*(*int32)(unsafe.Add(a, uint32(em))) = c
	en = em
	eo = el
	goto bY
bZ:
	bm = R + 1
	ep = int32(*(*int16)(unsafe.Add(a, uint32(ba)+34)))
	eq = base.B2i32(bm < ep)
	if bm < ep {
		b1 = eq
		aj = bj
		bb = bk
		R = bm
		ak = bl
		goto bG
	}
	er = eq
	es = bm
	goto b0
b2:
	et = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+83)))
	eu = base.B2i32(et == 0)
	if et == 0 {
		cp = cj
		am = aB
		cq = eu
		bq = bn
		br = bo
		bs = bp
		goto p
	}
	ev = 0
	if aB != 0 {
		cv = ev
		cw = aB
		eA = l
		eB = eu
		eC = bn
		eD = bo
		eE = bp
		goto cd
	}
	bw = ev
	goto f
b4:
	co = 0
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+83)))
	iX = base.B2i32(ex == co)
	if ex == co {
		cp = ck
		am = co
		cq = iX
		bq = cl
		br = cm
		bs = cn
		goto p
	}
	bw = 0
	goto f
b5:
	iZ = *(*int32)(unsafe.Add(a, uint32(l)+40))
	cr = 0
	bt = iZ
	goto b6
b7:
	if bt != 0 {
		bv = cr
		cu = l
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = am
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = ey
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 1223
	cs = 1
	*(*uint16)(unsafe.Add(a, uint32(x)+24)) = uint16(cs)
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = l
	if a8 == ey {
		bv = cs
		cu = l
		goto q
	}
	ct = cs
	bu = x + 4
	goto b8
b9:
	m.StepsLeft = b - 1
	i2 = Fn1844(m, bu, a8)
	a = m.M
	b = m.StepsLeft
	i3 = m.G1
	if i3 == 1 {
		aC = ct
		aD = am
		aE = bu
		aF = bt
		aG = bq
		aH = br
		aI = bs
		aJ = 3
		goto d
	}
	goto ca
cb:
	i5 = int32(*(*uint16)(unsafe.Add(a, uint32(x)+24)))
	ez = i5
	goto cc
ce:
	m.StepsLeft = b - 1
	Fn1864(m, ai, cw)
	a = m.M
	b = m.StepsLeft
	i8 = m.G1
	if i8 == 1 {
		aC = cv
		aD = cw
		aE = eA
		aF = eB
		aG = eC
		aH = eD
		aI = eE
		aJ = 4
		goto d
	}
	goto cf
cg:
	m.G0 = x + 32
	eF = bw
	goto r
bw:
	jl = base.B2i32(bx == 0)
	if bx == 0 {
		q = k
		goto a
	}
	eG = jl
	goto bx
as:
	jn = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eI = jn | 16777216
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = eI
	eJ = eI
	Z = k + 1
	goto at
av:
	jp = *(*int32)(unsafe.Add(a, uint32(e)))
	by = jp
	goto aw
ax:
	eL = 0
	m.StepsLeft = b - 1
	jr = Fn2311(m, by, o, eL, eL)
	a = m.M
	b = m.StepsLeft
	js = m.G1
	if js == 1 {
		B = e
		C = h
		D = o
		E = by
		F = cx
		G = cy
		H = Z
		I = k
		J = cz
		K = u
		L = v
		N = 4
		goto b
	}
	A = jr
	goto ay
az:
	eM = -1
	eN = 1
	if A != 0 {
		goto cX
	}
cY:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = 0
	eT = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = eT
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = eT
	jA = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = jA
	bz = h
cZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = *(*int32)(unsafe.Add(a, uint32(bz)+44))
	if cC != 0 {
		bz = cC
		goto cZ
	}
	jB = *(*int32)(unsafe.Add(a, uint32(bz)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = jB
	bA = f + 8
	bB = cC
	cD = bz
	goto aA
cX:
	T = A
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ju = *(*int32)(unsafe.Add(a, uint32(T)+4))
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = ju & -4
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	switch jv - 168 {
	case 0:
	default:
	case 4:
		goto c1
	}
k:
	jz = *(*int32)(unsafe.Add(a, uint32(T)+12))
	m.StepsLeft = b - 1
	Fn2349(m, jz, eM, eN)
	a = m.M
	b = m.StepsLeft
	eS = *(*int32)(unsafe.Add(a, uint32(T)+16))
	if eS != 0 {
		T = eS
		goto c0
	}
	goto cY
c1:
	cA = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if cA == 0 {
		goto k
	}
	jw = *(*int32)(unsafe.Add(a, uint32(cA)))
	if jw <= 0 {
		goto k
	}
	cB = 8
	eO = cA
	eP = 0
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jx = *(*int32)(unsafe.Add(a, uint32(cB+eO)))
	m.StepsLeft = b - 1
	Fn2349(m, jx, eM, eN)
	a = m.M
	b = m.StepsLeft
	eQ = eP + 1
	eR = *(*int32)(unsafe.Add(a, uint32(T)+20))
	jy = *(*int32)(unsafe.Add(a, uint32(eR)))
	if eQ < jy {
		cB = cB + 16
		eO = eR
		eP = eQ
		goto c2
	}
	goto k
aB:
	m.StepsLeft = b - 1
	jD = Fn2520(m, bA, A)
	a = m.M
	b = m.StepsLeft
	jE = m.G1
	if jE == 1 {
		B = e
		C = h
		D = o
		E = bA
		F = bB
		G = cD
		H = Z
		I = k
		J = A
		K = u
		L = v
		N = 5
		goto b
	}
	p = jD
	goto aC
aD:
	jG = *(*int32)(unsafe.Add(a, uint32(e)+40))
	bC = jG
	goto aE
aF:
	if bC != 0 {
		e0 = bC
		cE = bB
		goto aK
	}
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if jI != 50 {
		goto v
	}
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(p)+5)))
	if jJ&16 == 0 {
		goto v
	}
	eU = *(*int32)(unsafe.Add(a, uint32(p)+20))
	jK = *(*int32)(unsafe.Add(a, uint32(eU)+4))
	eV = 32
	*(*int32)(unsafe.Add(a, uint32(eU)+4)) = jK | eV
	eW = *(*int32)(unsafe.Add(a, uint32(o)+20))
	jL = *(*int32)(unsafe.Add(a, uint32(eW)+4))
	*(*int32)(unsafe.Add(a, uint32(eW)+4)) = jL | eV
v:
	aK = *(*int32)(unsafe.Add(a, uint32(h)+60))
	jM = base.B2i32(aK == 0)
	if aK == 0 {
		cG = jM
		cH = aK
		goto m
	}
	jN = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = jN
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = 1223
	jO = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+56)) = uint16(jO)
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = e
	bD = f + 36
	aL = aK
	goto aG
aH:
	m.StepsLeft = b - 1
	jQ = Fn1844(m, bD, p)
	a = m.M
	b = m.StepsLeft
	jR = m.G1
	if jR == 1 {
		B = e
		C = h
		D = o
		E = bD
		F = aL
		G = p
		H = Z
		I = k
		J = A
		K = u
		L = v
		N = 6
		goto b
	}
	eX = jQ
	goto aI
aJ:
	eY = int32(*(*uint16)(unsafe.Add(a, uint32(f)+56)))
	eZ = base.B2i32(eY == 0)
	if eY == 0 {
		e7 = h
		e8 = eZ
		e9 = aL
		goto aV
	}
	cG = eZ
	cH = aL
	goto m
aL:
	cF = *(*int32)(unsafe.Add(a, uint32(h)+60))
	if cF != 0 {
		e4 = h
		e5 = cF
		e6 = cE
		goto aU
	}
	e1 = cF
	goto aM
aN:
	jV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e2 = jV&8 + h
	jW = *(*int32)(unsafe.Add(a, uint32(e2)+28))
	bE = jW
	aM = e2
	goto aO
aP:
	m.StepsLeft = b - 1
	jY = Fn2268(m, e, bE, p)
	a = m.M
	b = m.StepsLeft
	jZ = m.G1
	if jZ == 1 {
		B = e
		C = h
		D = o
		E = bE
		F = aM
		G = p
		H = Z
		I = k
		J = A
		K = u
		L = v
		N = 7
		goto b
	}
	bF = jY
	goto aQ
aR:
	*(*int32)(unsafe.Add(a, uint32(aM)+28)) = bF
	cI = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if cI != 0 {
		h = cI
		eK = bF
		cx = aM
		cy = p
		cz = A
		goto au
	}
	e3 = cI
	goto aS
aT:
	q = Z
	goto a
aW:
	j4 = *(*int32)(unsafe.Add(a, uint32(e)))
	cJ = j4
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn1664(m, cJ, p)
	a = m.M
	b = m.StepsLeft
	j6 = m.G1
	if j6 == 1 {
		B = cJ
		C = e7
		D = o
		E = e8
		F = e9
		G = p
		H = Z
		I = k
		J = A
		K = u
		L = v
		N = 8
		goto b
	}
	goto aZ
a0:
	m.G0 = f - -64
	m.StepsLeft = b
	return q
}
func Fn2372(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, eL, eM, eN, eO, eP, g, eQ, eR, eS, eT, eU, eV, eW, eX, eY int32
	var eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, d, Z, ce, cf int32
	var cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv int32
	var cw, fb, fc, fd, fe, ff, fg, fh, s, fi, cx, fj, fk, fl, b, cy int32
	var cz, ag, cA, cB, cC, bJ, cD, r, aI, bK, bL, aJ, bM, aK, cE, a5 int32
	var aL, aM, bN, aN, fm, fn, cF, fo, cG, ad, a6, a7, ah, fp, ai, cH int32
	var cI, fq, cJ, cK, fr, cL, cM, cN, a8, cO, fs, cP, ft, fu, fv, cQ int32
	var cR, cS, fw, aO, a9, j, e, aa, ba, o, fx, cT, fy, cU, bO, fz int32
	var fA, bP, fB, bb, fC, cV, fD, aP, cW, cX, bQ, bR, p, fE, q, fF int32
	var cY, cZ, bc, bd, aj, c0, c1, c2, c3, c4, fG, fH, c5, fI, be, ak int32
	var al, am, aQ, fJ, c6, fK, fL, c7, fM, bS, fN, bf, fO, c8, an, c9 int32
	var da, db, bT, fP, bg, dc, dd, de, df, bU, bh, bV, bi, bj, t, u int32
	var fQ, fR, bk, fS, dg, fT, dh, di, fU, dj, dk, fV, dl, bl, bW, v int32
	var fW, bX, dm, dn, aR, ae, ao, do, dp, dq, fX, fY, dr, fZ, bm, aS int32
	var aT, f0, ds, f1, f2, f3, bY, f4, bn, f5, dt, ap, du, dv, dw, dx int32
	var f6, dy, f7, bo, aU, aq, f8, dz, f9, ga, gb, bZ, gc, bp, gd, dA int32
	var ar, dB, dC, dD, dE, b0, ge, dF, dG, bq, dH, dI, dJ, dK, dL, b1 int32
	var br, bs, bt, bu, gf, gg, aV, gh, dM, dN, dO, dP, bv, bw, bx, ab int32
	var w, x, y, gi, dQ, gj, gk, gl, aW, as, aX, gm, dR, gn, gp, gq int32
	var b2, gr, b3, gs, dS, aY, dT, dU, dV, dW, dX, gt, dY, gu, gv, f int32
	var l, by, gw, dZ, gx, gy, gz, d0, gA, d1, gB, af, gC, d2, gD, gE int32
	var gF, gG, gH, bz, gI, gJ, bA, gK, gL, gM, b4, gN, gO, d3, gP, gQ int32
	var d4, d5, d6, d7, bB, gR, gS, aZ, gT, gU, gV, d8, d9, gW, gX, gY int32
	var b5, ea, eb, gZ, ec, ed, ee, at, au, av, g0, bC, g1, g2, g3, bD int32
	var a0, a1, a2, g4, ef, g5, g6, g7, b6, g8, bE, g9, eg, aw, eh, ei int32
	var ej, ek, ax, ha, ay, hb, el, em, hc, b7, az, hd, aA, he, hf, en int32
	var eo, ep, eq, er, es, aB, aC, aD, aE, P, Q, R, S, T, U, V int32
	var W, X, Y, hg, hh, hi, hj, et, eu, hk, aF, a3, ac, a4, hl, ev int32
	var hm, hn, ho, b8, hp, ew, hq, ex, aG, ey, ez, eA, eB, eC, hr, eD int32
	var hs, ht, n, k, b9, hu, hv, hw, hx, hy, hz, hA, hB, bF, hC, eE int32
	var hD, hE, hF, hG, hH, bG, hI, hJ, bH, hK, hL, hM, ca, hN, hO, hP int32
	var hQ, hR, eF, eG, bI, eH, hS, hT, cb, hU, hV, hW, eI, hX, hY, hZ int32
	var cc, h0, eJ, aH, h1, cd, eK, h2, z, A, B, C, D, E, F, G int32
	var H, I, J, K, L, N, O, h3, h4, h5, h6, h7, h8, h, h9, ia int32
	var ib int32
	_, _, _, _ = gO, gP, hO, hQ
	i = 0
	eL = m.G1
	if eL == 2 {
		goto h
	}
	d = l0
	Z = l1
	ce = i
	cf = i
	cg = i
	ch = i
	ci = i
	cj = i
	ck = i
	cl = i
	cm = i
	cn = i
	co = i
	cp = i
	cq = i
	cr = i
	cs = i
	ct = i
	cu = i
	cv = i
	cw = i
i:
	fb = m.G1
	if fb == 2 {
		goto j
	}
	s = i
k:
	fi = m.G1
	if fi == 0 {
		goto l
	}
	b = ch
	cy = ci
	cz = cj
	ag = cp
	cA = cq
m:
	cB = ce
	cC = cf
	bJ = cg
	cD = cy
	r = cz
	aI = ck
	bK = cl
	bL = cm
	aJ = cn
	bM = co
	aK = cA
	cE = cr
	a5 = cs
	aL = ct
	aM = cu
	bN = cv
	aN = cw
n:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fm = m.G1
	if fm == 0 {
		goto o
	}
	ad = cB
	a6 = cC
	a7 = cD
	ah = cE
p:
	fp = m.G1
	if fp == 0 {
		goto q
	}
	aO = a6
	a9 = bJ
	j = a7
	e = bK
	aa = bL
	ba = bM
	o = bN
r:
	fx = m.G1
	if aO != 0 {
		goto s
	}
	cT = 1
t:
	if cT != 0 {
		goto u
	}
	bb = ba
v:
	fC = m.G1
	if fC == 0 {
		goto w
	}
	cW = aO
	cX = a9
x:
	bQ = cW
	bR = cX
	p = bb
y:
	fE = m.G1
	if fE != 0 {
		goto z
	}
	q = base.B2i32(j <= 0)
A:
	fF = m.G1
	if fF == 0 {
		goto B
	}
	cZ = ad
	bc = aL
	bd = aN
C:
	aj = cZ
	c0 = bQ
	c1 = bR
	c2 = aI
	c3 = aJ
	c4 = aM
D:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fG = m.G1
	if fG == 0 {
		goto E
	}
	be = c0
	ak = c1
	al = c2
	am = c3
	aQ = c4
F:
	fJ = m.G1
	if aQ != 0 {
		goto G
	}
	c6 = 1
H:
	if c6 != 0 {
		goto I
	}
	bf = be
J:
	fO = m.G1
	if fO == 0 {
		goto K
	}
	c9 = bf
	da = aQ
L:
	db = c9
	bT = da
M:
	fP = m.G1
	if fP == 0 {
		goto N
	}
	dd = aj
	de = db
O:
	df = dd
	bU = de
	bh = ak
	bV = al
	bi = am
	bj = bc
	t = bT
	u = bd
P:
	fQ = m.G1
	if fQ == 0 {
		goto Q
	}
	bk = df
R:
	fS = m.G1
	if fS == 0 {
		goto S
	}
	bl = bk
	bW = bU
	v = bV
T:
	fW = m.G1
	if fW == 0 {
		goto U
	}
	dm = bl
	dn = bW
	aR = bj
V:
	ae = dm
	ao = dn
	do = bh
	dp = aa
	dq = bi
W:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fX = m.G1
	if fX == 0 {
		goto X
	}
	bm = do
	aS = dp
	aT = dq
Y:
	f0 = m.G1
	if aS != 0 {
		goto Z
	}
	ds = 1
aa:
	if ds != 0 {
		goto ab
	}
	bn = bm
ac:
	f5 = m.G1
	if f5 == 0 {
		goto ad
	}
	du = bn
	dv = aS
ae:
	dw = du
	dx = dv
af:
	f6 = m.G1
	if f6 == 0 {
		goto ag
	}
	bo = dw
	aU = dx
	aq = aT
ah:
	f8 = m.G1
	if aU != 0 {
		goto ai
	}
	dz = 1
aj:
	if dz != 0 {
		goto ak
	}
	bp = bo
al:
	gd = m.G1
	if gd == 0 {
		goto am
	}
	dC = bp
	dD = aU
an:
	dE = dC
	b0 = dD
ao:
	ge = m.G1
	if ge == 0 {
		goto ap
	}
	dI = ae
	dJ = ao
	dK = dE
aq:
	dL = dI
	b1 = dJ
	br = dK
	bs = b0
	bt = aq
	bu = aR
ar:
	gf = m.G1
	if gf == 0 {
		goto as
	}
	dO = dL
	dP = b1
at:
	bv = dO
	bw = dP
	bx = br
	ab = v
	w = bs
	x = bt
	y = bu
f:
	gi = m.G1
	if gi == 0 {
		goto au
	}
	aW = bv
	as = bw
	aX = bx
av:
	gm = m.G1
	if aX != 0 {
		goto aw
	}
	dR = 1
ax:
	if dR != 0 {
		goto ay
	}
	b3 = aW
az:
	gs = m.G1
	if gs == 0 {
		goto aA
	}
	dT = as
	dU = aX
aB:
	dV = b3
	dW = dT
	dX = dU
aC:
	gt = m.G1
	if gt == 0 {
		goto aD
	}
	f = dV
	l = dW
	by = dX
aE:
	gw = m.G1
	if gw == 0 {
		goto aF
	}
	af = by
aG:
	gC = m.G1
	if af != 0 {
		goto aH
	}
	d2 = 1
aI:
	if d2 != 0 {
		goto aJ
	}
aK:
	gG = m.G1
	if gG == 0 {
		goto aL
	}
	bz = l
aM:
	gI = m.G1
	if gI == 0 {
		goto aN
	}
	bA = bz
aO:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(s == 6) != 0 {
		goto aP
	}
	b4 = bA
aQ:
	gN = m.G1
	if gN == 0 {
		goto aR
	}
	d5 = b4
	d6 = af
aS:
	d7 = d5
	bB = d6
aT:
	gR = m.G1
	if gR == 0 {
		goto aU
	}
	aZ = d7
aV:
	gT = m.G1
	if base.B2i32(gT == 0)|base.B2i32(s == 7) != 0 {
		goto aW
	}
aX:
	gV = m.G1
	if gV == 0 {
		at = f
		au = aZ
		av = bB
		goto b
	}
	d8 = aZ
	d9 = bB
aY:
	gW = m.G1
	if gW == 0 {
		goto aZ
	}
	ec = f
	ed = d8
	ee = d9
a0:
	at = ec
	au = ed
	av = ee
b:
	g0 = m.G1
	if g0 == 0 {
		goto a1
	}
	bD = at
	a0 = au
	a1 = av
	a2 = ab
a2:
	g4 = m.G1
	if a2 != 0 {
		goto a3
	}
	ef = 1
a4:
	if ef != 0 {
		goto a5
	}
	bE = bD
a6:
	g9 = m.G1
	if g9 == 0 {
		goto a7
	}
	ei = bE
	ej = a2
a8:
	ek = ei
	ax = ej
a9:
	ha = m.G1
	if ha == 0 {
		goto ba
	}
	eq = ek
	er = a0
	es = a1
bb:
	aB = eq
	aC = er
	aD = es
	aE = j
	P = ax
	Q = e
	R = w
	S = x
	T = p
	U = q
	V = y
	W = t
	X = o
	Y = u
c:
	hg = m.G1
	if hg == 0 {
		goto bc
	}
	aF = aB
	a3 = aC
	ac = aD
	a4 = aE
bd:
	hl = m.G1
	if a4 != 0 {
		goto be
	}
	ev = 1
bf:
	if ev != 0 {
		goto bg
	}
	ew = a4
bh:
	hq = m.G1
	if hq == 0 {
		goto bi
	}
	ez = aF
	eA = ew
bj:
	eB = ez
	eC = eA
bk:
	hr = m.G1
	if hr == 0 {
		goto bl
	}
	n = eB
	k = a3
	b9 = eC
bm:
	hu = m.G1
	if hu == 0 {
		goto bn
	}
	bF = b9
bo:
	hC = m.G1
	if bF != 0 {
		goto bp
	}
	eE = 1
bq:
	if eE != 0 {
		goto br
	}
bs:
	hG = m.G1
	if hG == 0 {
		goto bt
	}
	bG = bF
bu:
	hI = m.G1
	if hI == 0 {
		goto bv
	}
	bH = bG
bw:
	hK = m.G1
	if base.B2i32(hK == 0)|base.B2i32(s == 11) != 0 {
		goto bx
	}
	ca = k
by:
	hN = m.G1
	if hN == 0 {
		goto bz
	}
	eG = bH
bA:
	bI = ca
	eH = eG
bB:
	hS = m.G1
	if hS == 0 {
		goto bC
	}
	cb = eH
bD:
	hU = m.G1
	if base.B2i32(hU == 0)|base.B2i32(s == 12) != 0 {
		goto bE
	}
bF:
	hW = m.G1
	if hW == 0 {
		aH = bI
		goto d
	}
	eI = bI
bG:
	hX = m.G1
	if hX == 0 {
		goto bH
	}
	eJ = eI
bI:
	aH = eJ
d:
	h1 = m.G1
	if h1 == 0 {
		goto bJ
	}
e:
	m.StepsLeft = c
	return
h:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 84
	eP = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(eP)))
	eQ = *(*int32)(unsafe.Add(a, uint32(g)))
	eR = *(*int32)(unsafe.Add(a, uint32(g)+8))
	eS = *(*int32)(unsafe.Add(a, uint32(g)+12))
	eT = *(*int32)(unsafe.Add(a, uint32(g)+16))
	eU = *(*int32)(unsafe.Add(a, uint32(g)+20))
	eV = *(*int32)(unsafe.Add(a, uint32(g)+24))
	eW = *(*int32)(unsafe.Add(a, uint32(g)+28))
	eX = *(*int32)(unsafe.Add(a, uint32(g)+32))
	eY = *(*int32)(unsafe.Add(a, uint32(g)+36))
	eZ = *(*int32)(unsafe.Add(a, uint32(g)+40))
	e0 = *(*int32)(unsafe.Add(a, uint32(g)+44))
	e1 = *(*int32)(unsafe.Add(a, uint32(g)+48))
	e2 = *(*int32)(unsafe.Add(a, uint32(g)+52))
	e3 = *(*int32)(unsafe.Add(a, uint32(g)+56))
	e4 = *(*int32)(unsafe.Add(a, uint32(g)+60))
	e5 = *(*int32)(unsafe.Add(a, uint32(g)+64))
	e6 = *(*int32)(unsafe.Add(a, uint32(g)+68))
	e7 = *(*int32)(unsafe.Add(a, uint32(g)+72))
	e8 = *(*int32)(unsafe.Add(a, uint32(g)+76))
	e9 = *(*int32)(unsafe.Add(a, uint32(g)+80))
	fa = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = eQ
	Z = fa
	ce = eR
	cf = eS
	cg = eT
	ch = eU
	ci = eV
	cj = eW
	ck = eX
	cl = eY
	cm = eZ
	cn = e0
	co = e1
	cp = e2
	cq = e3
	cr = e4
	cs = e5
	ct = e6
	cu = e7
	cv = e8
	cw = e9
	goto i
a:
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = O
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 + 4
	h8 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = ag
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = aK
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = ah
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+76)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+80)) = N
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib + 84
	m.StepsLeft = c
	return
j:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 4
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	s = fh
	goto k
l:
	cx = *(*int32)(unsafe.Add(a, uint32(Z)+40))
	fj = base.B2i32(cx <= 0)
	if cx <= 0 {
		goto e
	}
	fk = *(*int32)(unsafe.Add(a, uint32(Z)+36))
	fl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b = fl
	cy = fj
	cz = fk
	ag = d + 132
	cA = 0
	goto m
o:
	fn = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if fn != 0 {
		goto e
	}
	cF = *(*int32)(unsafe.Add(a, uint32(r)))
	fo = *(*int32)(unsafe.Add(a, uint32(cF)+20))
	cG = *(*int32)(unsafe.Add(a, uint32(r)+16))
	ad = cG
	a6 = cF
	a7 = base.B2i32(cG < 0)
	ah = fo
	goto p
q:
	if a7 != 0 {
		aB = ad
		aC = a6
		aD = bJ
		aE = a7
		P = aI
		Q = bK
		R = bL
		S = aJ
		T = bM
		U = a5
		V = aL
		W = aM
		X = bN
		Y = aN
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	cH = base.B2i32(ai != 1)
	if cH == 0 {
		goto bK
	}
	cL = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if ai <= cL {
		goto bL
	}
	cN = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ai + cN
	a8 = cN + 1
g:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(r)+20)))
	if cO != 0 {
		goto bM
	}
	cQ = cO
	cR = 0
bN:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fw = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aO = base.B2i32(cS < fw)
	a9 = cQ
	j = ai
	e = a8
	aa = cR
	ba = cS
	o = cH
	goto r
bK:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if cI != 0 {
		cK = cI - 1
		*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(cK)
		fr = *(*int32)(unsafe.Add(a, uint32(ag+cK&255<<2)))
		a8 = fr
		goto g
	}
	fq = *(*int32)(unsafe.Add(a, uint32(d)+48))
	cJ = fq + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cJ
	a8 = cJ
	goto g
bL:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = cL - ai
	cM = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = cM + ai
	a8 = cM
	goto g
bM:
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(r)+21)))
	cP = base.B2i32(fs == 0)
	ft = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+20))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	cQ = cP
	cR = cP + fv
	goto bN
s:
	cT = fx
	goto t
u:
	fy = m.G1
	cU = 0
	if base.B2i32(fy == cU)|base.B2i32(s == cU) != 0 {
		goto bO
	}
	bP = ba
bP:
	fB = m.G1
	if fB == 0 {
		bQ = aO
		bR = a9
		p = bP
		goto y
	}
	bb = bP
	goto v
bO:
	bO = 0
	m.StepsLeft = c - 1
	fz = Fn1858(m, b, 35, ad, bO, bO)
	a = m.M
	c = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		z = ad
		A = aO
		B = a9
		C = j
		D = aI
		E = e
		F = aa
		G = aJ
		H = ba
		I = a5
		J = aL
		K = aM
		L = o
		N = aN
		O = bO
		goto a
	}
	bP = fz
	goto bP
w:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bb + 1
	cV = bb * 20
	fD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aP = cV + fD
	*(*int32)(unsafe.Add(a, uint32(aP)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(aP)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(aP))) = 35
	cW = aP
	cX = cV
	goto x
z:
	q = a5
	goto A
B:
	if q != 0 {
		df = ad
		bU = bQ
		bh = bR
		bV = aI
		bi = aJ
		bj = aL
		t = aM
		u = aN
		goto P
	}
	cY = 1
	cZ = j
	bc = aa - cY
	bd = e - cY
	goto C
E:
	fH = *(*int32)(unsafe.Add(a, uint32(r)+16))
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fI = *(*int32)(unsafe.Add(a, uint32(b)+112))
	be = c5
	ak = aj + bd
	al = aj + bc
	am = fH
	aQ = base.B2i32(c5 < fI)
	goto F
G:
	c6 = fJ
	goto H
I:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(s == 1) != 0 {
		goto bQ
	}
	bS = be
bR:
	fN = m.G1
	if fN == 0 {
		db = bS
		bT = aQ
		goto M
	}
	bf = bS
	goto J
bQ:
	m.StepsLeft = c - 1
	fL = Fn1858(m, b, 95, am, al, ak)
	a = m.M
	c = m.StepsLeft
	c7 = 1
	fM = m.G1
	if fM == c7 {
		z = aj
		A = be
		B = ak
		C = j
		D = al
		E = e
		F = aa
		G = am
		H = p
		I = q
		J = bc
		K = aQ
		L = o
		N = bd
		O = c7
		goto a
	}
	bS = fL
	goto bR
K:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bf + 1
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	an = c8 + bf*20
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(an))) = 95
	c9 = an
	da = c8
	goto L
N:
	bg = aj - 1
	dc = base.B2i32(0 < bg)
	if 0 < bg {
		aj = bg
		c0 = dc
		c1 = ak
		c2 = al
		c3 = am
		c4 = bT
		goto D
	}
	dd = bg
	de = dc
	goto O
Q:
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(r)+22)))
	bk = base.B2i32(fR == 0)
	goto R
S:
	if bk != 0 {
		bv = bk
		bw = bU
		bx = bh
		ab = bV
		w = aa
		x = bi
		y = bj
		goto f
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if dg == 0 {
		goto bS
	}
	di = dg - 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(di)
	fU = *(*int32)(unsafe.Add(a, uint32(ag+di&255<<2)))
	dj = fU
bT:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(r)+20)))
	if dk != 0 {
		goto bU
	}
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(r)+21)))
	dl = base.B2i32(fV == 0)
bV:
	bl = dl
	bW = dk
	v = dj
	goto T
bS:
	fT = *(*int32)(unsafe.Add(a, uint32(d)+48))
	dh = fT + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dh
	dj = dh
	goto bT
bU:
	dl = 0
	goto bV
U:
	if q != 0 {
		dL = bl
		b1 = bW
		br = bh
		bs = aa
		bt = bi
		bu = bj
		goto ar
	}
	bX = 1
	dm = bl + aa + j<<(uint(bX)%32) - bX
	dn = j
	aR = e - bX
	goto V
X:
	fY = *(*int32)(unsafe.Add(a, uint32(r)+16))
	dr = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bm = dr
	aS = base.B2i32(dr < fZ)
	aT = fY
	goto Y
Z:
	ds = f0
	goto aa
ab:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(s == 2) != 0 {
		goto bW
	}
	bY = bm
bX:
	f4 = m.G1
	if f4 == 0 {
		dw = bY
		dx = aS
		goto af
	}
	bn = bY
	goto ac
bW:
	m.StepsLeft = c - 1
	f2 = Fn1858(m, b, 95, aT, ae, v)
	a = m.M
	c = m.StepsLeft
	f3 = m.G1
	if f3 == 1 {
		z = ae
		A = ao
		B = bm
		C = j
		D = v
		E = e
		F = aS
		G = aT
		H = p
		I = q
		J = aR
		K = t
		L = o
		N = u
		O = 2
		goto a
	}
	bY = f2
	goto bX
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bn + 1
	dt = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ap = dt + bn*20
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(ap))) = 95
	du = ap
	dv = dt
	goto ae
ag:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+108))
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bo = dy
	aU = base.B2i32(dy < f7)
	aq = ao + aR
	goto ah
ai:
	dz = f8
	goto aj
ak:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(s == 3) != 0 {
		goto bY
	}
	bZ = bo
bZ:
	gc = m.G1
	if gc == 0 {
		dE = bZ
		b0 = aU
		goto ao
	}
	bp = bZ
	goto al
bY:
	m.StepsLeft = c - 1
	ga = Fn1858(m, b, 186, v, aq, 0)
	a = m.M
	c = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		z = ae
		A = ao
		B = bo
		C = j
		D = v
		E = e
		F = aU
		G = aq
		H = p
		I = q
		J = aR
		K = t
		L = o
		N = u
		O = 3
		goto a
	}
	bZ = ga
	goto bZ
am:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bp + 1
	dA = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ar = dA + bp*20
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = dB
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = dB
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(ar))) = 186
	dC = ar
	dD = dA
	goto an
ap:
	dF = 1
	dG = ae - dF
	bq = ao - dF
	dH = base.B2i32(0 < bq)
	if 0 < bq {
		ae = dG
		ao = bq
		do = dH
		dp = b0
		dq = aq
		goto W
	}
	dI = dG
	dJ = bq
	dK = dH
	goto aq
as:
	gg = base.B2i32(v == 0)
	if v == 0 {
		bv = gg
		bw = b1
		bx = br
		ab = v
		w = bs
		x = bt
		y = bu
		goto f
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	gh = base.B2i32(7 < uint32(aV))
	if 7 < uint32(aV) {
		bv = aV
		bw = gh
		bx = br
		ab = v
		w = bs
		x = bt
		y = bu
		goto f
	}
	dM = aV + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(dM)
	dN = ag + aV<<2
	*(*int32)(unsafe.Add(a, uint32(dN))) = v
	dO = dN
	dP = dM
	goto at
au:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	gj = *(*int32)(unsafe.Add(a, uint32(b)+112))
	gk = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	gl = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	aW = gk + (aK + gl)
	as = dQ
	aX = base.B2i32(dQ < gj)
	goto av
aw:
	dR = gm
	goto ax
ay:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(s == 4) != 0 {
		goto b0
	}
	b2 = aW
b1:
	gr = m.G1
	if gr == 0 {
		dV = b2
		dW = as
		dX = aX
		goto aC
	}
	b3 = b2
	goto az
b0:
	m.StepsLeft = c - 1
	gp = Fn1858(m, b, 166, 0, e, aW)
	a = m.M
	c = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		z = aW
		A = as
		B = aX
		C = j
		D = ab
		E = e
		F = w
		G = x
		H = p
		I = q
		J = y
		K = t
		L = o
		N = u
		O = 4
		goto a
	}
	b2 = gp
	goto b1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = as + 1
	dS = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aY = dS + as*20
	*(*int32)(unsafe.Add(a, uint32(aY)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = b3
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(aY))) = 166
	dT = aY
	dU = dS
	goto aB
aD:
	dY = *(*int32)(unsafe.Add(a, uint32(b)))
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(dY)+83)))
	gv = *(*int32)(unsafe.Add(a, uint32(r)+4))
	f = gv
	l = dY
	by = base.B2i32(gu == 0)
	goto aE
aF:
	if by != 0 {
		d8 = l
		d9 = by
		goto aY
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	gx = base.B2i32(dZ&16 == 0)
	if dZ&16 == 0 {
		at = f
		au = l
		av = gx
		goto b
	}
	gy = *(*int32)(unsafe.Add(a, uint32(l)+380))
	if uint32(gy) <= uint32(f) {
		goto b2
	}
	gz = *(*int32)(unsafe.Add(a, uint32(l)+372))
	if uint32(gz) <= uint32(f) {
		goto b3
	}
	gA = *(*int32)(unsafe.Add(a, uint32(l)+376))
	if !(uint32(f) < uint32(gA)) {
		d1 = *(*int32)(unsafe.Add(a, uint32(l)+360))
		*(*int32)(unsafe.Add(a, uint32(f))) = d1
		*(*int32)(unsafe.Add(a, uint32(l)+360)) = f
		at = f
		au = l
		av = d1
		goto b
	}
b2:
	gB = *(*int32)(unsafe.Add(a, uint32(l)+552))
	af = base.B2i32(gB == 0)
	goto aG
b3:
	d0 = *(*int32)(unsafe.Add(a, uint32(l)+368))
	*(*int32)(unsafe.Add(a, uint32(f))) = d0
	*(*int32)(unsafe.Add(a, uint32(l)+368)) = f
	at = f
	au = l
	av = d0
	goto b
aH:
	d2 = gC
	goto aI
aJ:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(s == 5) != 0 {
		goto b4
	}
b5:
	gF = m.G1
	if gF == 0 {
		at = f
		au = l
		av = af
		goto b
	}
	goto aK
b4:
	m.StepsLeft = c - 1
	Fn1663(m, l, f)
	a = m.M
	c = m.StepsLeft
	gE = m.G1
	if gE == 1 {
		z = f
		A = l
		B = af
		C = j
		D = ab
		E = e
		F = w
		G = x
		H = p
		I = q
		J = y
		K = t
		L = o
		N = u
		O = 5
		goto a
	}
	goto b5
aL:
	gH = *(*int32)(unsafe.Add(a, _consts[12]))
	bz = base.B2i32(gH == 0)
	goto aM
aN:
	if bz != 0 {
		d7 = bz
		bB = af
		goto aT
	}
	gJ = *(*int32)(unsafe.Add(a, _consts[13]))
	bA = gJ
	goto aO
aP:
	m.StepsLeft = c - 1
	gL = m.T0[bA].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	c = m.StepsLeft
	gM = m.G1
	if gM == 1 {
		z = f
		A = bA
		B = af
		C = j
		D = ab
		E = e
		F = w
		G = x
		H = p
		I = q
		J = y
		K = t
		L = o
		N = u
		O = 6
		goto a
	}
	b4 = gL
	goto aQ
aR:
	gO = 18699368
	d3 = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = d3 - b4
	gP = 18699404
	gQ = *(*int32)(unsafe.Add(a, _consts[15]))
	d4 = gQ - 1
	*(*int32)(unsafe.Add(a, _consts[15])) = d4
	d5 = d4
	d6 = d3
	goto aS
aU:
	gS = *(*int32)(unsafe.Add(a, _consts[16]))
	aZ = gS
	goto aV
aW:
	m.StepsLeft = c - 1
	m.T0[aZ].(func(*base.Module, int32))(m, f)
	a = m.M
	c = m.StepsLeft
	gU = m.G1
	if gU == 1 {
		z = f
		A = aZ
		B = bB
		C = j
		D = ab
		E = e
		F = w
		G = x
		H = p
		I = q
		J = y
		K = t
		L = o
		N = u
		O = 7
		goto a
	}
	goto aX
aZ:
	gX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	gY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	b5 = gX + gY*20
	ea = b5 - 4
	*(*int32)(unsafe.Add(a, uint32(ea))) = f
	eb = b5 - 19
	gZ = 248
	*(*uint8)(unsafe.Add(a, uint32(eb))) = uint8(gZ)
	ec = eb
	ed = b5
	ee = ea
	goto a0
a1:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if 0 < bC {
		goto b6
	}
b7:
	g2 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bD = bC
	a0 = p + 1
	a1 = g2
	a2 = base.B2i32(bC < g3)
	goto a2
b6:
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*uint16)(unsafe.Add(a, uint32(g1+bC*20-18))) = uint16(j)
	goto b7
a3:
	ef = g4
	goto a4
a5:
	g5 = m.G1
	if base.B2i32(g5 == 0)|base.B2i32(s == 8) != 0 {
		goto b8
	}
	b6 = bD
b9:
	g8 = m.G1
	if g8 == 0 {
		ek = b6
		ax = a2
		goto a9
	}
	bE = b6
	goto a6
b8:
	m.StepsLeft = c - 1
	g6 = Fn1858(m, b, 39, a1, a0, 0)
	a = m.M
	c = m.StepsLeft
	g7 = m.G1
	if g7 == 1 {
		z = bD
		A = a0
		B = a1
		C = j
		D = a2
		E = e
		F = w
		G = x
		H = p
		I = q
		J = y
		K = t
		L = o
		N = u
		O = 8
		goto a
	}
	b6 = g6
	goto b9
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bE + 1
	eg = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aw = eg + bE*20
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(aw)+16)) = eh
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = eh
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(aw))) = 39
	ei = aw
	ej = eg
	goto a8
ba:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+108))
	hb = *(*int32)(unsafe.Add(a, uint32(b)))
	el = int32(*(*uint8)(unsafe.Add(a, uint32(hb)+83)))
	if el == 0 {
		goto ca
	}
	b7 = 18699784
	az = el
cb:
	*(*int32)(unsafe.Add(a, uint32(b7)+8)) = ay
	if o == 0 {
		goto cc
	}
	eo = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ep = base.B2i32(j <= eo)
	if j <= eo {
		aB = ep
		aC = ay
		aD = az
		aE = j
		P = ax
		Q = e
		R = w
		S = x
		T = p
		U = q
		V = y
		W = t
		X = o
		Y = u
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = j
	eq = ep
	er = ay
	es = az
	goto bb
ca:
	em = p * 20
	hc = *(*int32)(unsafe.Add(a, uint32(b)+104))
	b7 = em + hc
	az = em
	goto cb
cc:
	hd = base.B2i32(e == 0)
	if e == 0 {
		aB = b7
		aC = ay
		aD = az
		aE = hd
		P = ax
		Q = e
		R = w
		S = x
		T = p
		U = q
		V = y
		W = t
		X = o
		Y = u
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	he = base.B2i32(7 < uint32(aA))
	if 7 < uint32(aA) {
		aB = aA
		aC = ay
		aD = az
		aE = he
		P = ax
		Q = e
		R = w
		S = x
		T = p
		U = q
		V = y
		W = t
		X = o
		Y = u
		goto c
	}
	hf = aA + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(hf)
	en = ag + aA<<2
	*(*int32)(unsafe.Add(a, uint32(en))) = e
	aB = aA
	aC = ay
	aD = az
	aE = en
	P = ax
	Q = e
	R = w
	S = x
	T = p
	U = q
	V = y
	W = t
	X = o
	Y = u
	goto c
bc:
	hh = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	hi = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	if ah != 0 {
		goto cd
	}
	et = 0
ce:
	eu = *(*int32)(unsafe.Add(a, uint32(b)+108))
	hk = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aF = eu
	a3 = aK + hh + hi
	ac = et
	a4 = base.B2i32(eu < hk)
	goto bd
cd:
	hj = *(*int32)(unsafe.Add(a, uint32(ah)))
	et = hj
	goto ce
be:
	ev = hl
	goto bf
bg:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(s == 9) != 0 {
		goto cf
	}
	b8 = a4
cg:
	hp = m.G1
	if hp == 0 {
		eB = aF
		eC = b8
		goto bk
	}
	ew = b8
	goto bh
cf:
	m.StepsLeft = c - 1
	hn = Fn1858(m, b, 169, a3, ac, 0)
	a = m.M
	c = m.StepsLeft
	ho = m.G1
	if ho == 1 {
		z = aF
		A = a3
		B = ac
		C = a4
		D = P
		E = Q
		F = R
		G = S
		H = T
		I = U
		J = V
		K = W
		L = X
		N = Y
		O = 9
		goto a
	}
	b8 = hn
	goto cg
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aF + 1
	ex = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aG = ex + aF*20
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = ey
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = ey
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(aG))) = 169
	ez = aG
	eA = ex
	goto bj
bl:
	eD = *(*int32)(unsafe.Add(a, uint32(b)))
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(eD)+83)))
	ht = *(*int32)(unsafe.Add(a, uint32(r)+4))
	n = ht
	k = eD
	b9 = base.B2i32(hs == 0)
	goto bm
bn:
	if b9 != 0 {
		eI = k
		goto bG
	}
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if hv&16 == 0 {
		aH = k
		goto d
	}
	hw = *(*int32)(unsafe.Add(a, uint32(k)+380))
	if uint32(hw) <= uint32(n) {
		goto ch
	}
	hx = *(*int32)(unsafe.Add(a, uint32(k)+372))
	if uint32(hx) <= uint32(n) {
		goto ci
	}
	hz = *(*int32)(unsafe.Add(a, uint32(k)+376))
	if !(uint32(n) < uint32(hz)) {
		hA = *(*int32)(unsafe.Add(a, uint32(k)+360))
		*(*int32)(unsafe.Add(a, uint32(n))) = hA
		*(*int32)(unsafe.Add(a, uint32(k)+360)) = n
		aH = k
		goto d
	}
ch:
	hB = *(*int32)(unsafe.Add(a, uint32(k)+552))
	bF = base.B2i32(hB == 0)
	goto bo
ci:
	hy = *(*int32)(unsafe.Add(a, uint32(k)+368))
	*(*int32)(unsafe.Add(a, uint32(n))) = hy
	*(*int32)(unsafe.Add(a, uint32(k)+368)) = n
	aH = k
	goto d
bp:
	eE = hC
	goto bq
br:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(s == 10) != 0 {
		goto cj
	}
ck:
	hF = m.G1
	if hF == 0 {
		aH = k
		goto d
	}
	goto bs
cj:
	m.StepsLeft = c - 1
	Fn1663(m, k, n)
	a = m.M
	c = m.StepsLeft
	hE = m.G1
	if hE == 1 {
		z = n
		A = k
		B = ac
		C = bF
		D = P
		E = Q
		F = R
		G = S
		H = T
		I = U
		J = V
		K = W
		L = X
		N = Y
		O = 10
		goto a
	}
	goto ck
bt:
	hH = *(*int32)(unsafe.Add(a, _consts[12]))
	bG = base.B2i32(hH == 0)
	goto bu
bv:
	if bG != 0 {
		bI = k
		eH = bG
		goto bB
	}
	hJ = *(*int32)(unsafe.Add(a, _consts[13]))
	bH = hJ
	goto bw
bx:
	m.StepsLeft = c - 1
	hL = m.T0[bH].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	c = m.StepsLeft
	hM = m.G1
	if hM == 1 {
		z = n
		A = k
		B = ac
		C = bH
		D = P
		E = Q
		F = R
		G = S
		H = T
		I = U
		J = V
		K = W
		L = X
		N = Y
		O = 11
		goto a
	}
	ca = hL
	goto by
bz:
	hO = 18699368
	hP = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = hP - ca
	hQ = 18699404
	hR = *(*int32)(unsafe.Add(a, _consts[15]))
	eF = hR - 1
	*(*int32)(unsafe.Add(a, _consts[15])) = eF
	eG = eF
	goto bA
bC:
	hT = *(*int32)(unsafe.Add(a, _consts[16]))
	cb = hT
	goto bD
bE:
	m.StepsLeft = c - 1
	m.T0[cb].(func(*base.Module, int32))(m, n)
	a = m.M
	c = m.StepsLeft
	hV = m.G1
	if hV == 1 {
		z = n
		A = bI
		B = ac
		C = cb
		D = P
		E = Q
		F = R
		G = S
		H = T
		I = U
		J = V
		K = W
		L = X
		N = Y
		O = 12
		goto a
	}
	goto bF
bH:
	hY = *(*int32)(unsafe.Add(a, uint32(b)+104))
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cc = hY + hZ*20
	*(*int32)(unsafe.Add(a, uint32(cc-4))) = n
	h0 = 248
	*(*uint8)(unsafe.Add(a, uint32(cc-19))) = uint8(h0)
	eJ = cc
	goto bI
bJ:
	cd = aK + 1
	eK = *(*int32)(unsafe.Add(a, uint32(Z)+40))
	h2 = base.B2i32(cd < eK)
	if cd < eK {
		cB = n
		cC = aH
		bJ = ac
		cD = h2
		r = r + 24
		aI = P
		bK = Q
		bL = R
		aJ = S
		bM = T
		aK = cd
		cE = ah
		a5 = U
		aL = V
		aM = W
		bN = X
		aN = Y
		goto n
	}
	goto e
	goto e
}
func Fn2463(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, ej, ek, el, em, en, y, eo, ep, eq, er, es, et, eu, ev, ew int32
	var ex, D, d, cd, ce, ac, cf, cg, ch, aL, O, ey, ez, eA, eB, eC int32
	var eD, eE, i, eF, eG, ci, eH, bx, by, g, eI, eJ, eK, cj, aM, aN int32
	var c, ad, eL, eM, aO, eN, ck, ae, eO, eP, eQ, eR, eS, E, eT, eU int32
	var eV, eW, eX, eY, eZ, F, bz, aP, af, cl, cm, bA, e0, e1, e2, e3 int32
	var e4, e5, e6, bB, e7, e8, cn, e9, bC, aQ, fa, fb, aR, fc, co, fd int32
	var fe, bD, ff, fg, cp, fh, aS, bE, bF, fi, fj, cq, fk, fl, fm, cr int32
	var cs, ct, cu, cv, fn, fo, fp, fq, fr, fs, G, ft, fu, fv, fw, fx int32
	var fy, fz, cw, fA, aT, aU, ag, ah, fB, cx, fC, fD, cy, fE, cz, fF int32
	var fG, aV, fH, fI, ai, cA, fJ, e, cB, bG, f, fK, fL, bH, cC, fM int32
	var aj, P, ak, fN, cD, fO, cE, fP, fQ, aW, fR, cF, fS, cG, cH, cI int32
	var al, cJ, cK, cL, cM, cN, cO, am, an, ao, fT, fU, aX, bI, fV, cP int32
	var fW, ap, aY, fX, cQ, fY, bJ, fZ, f0, bK, f1, aZ, f2, cR, cS, aq int32
	var f3, cT, cU, cV, bL, a0, j, a1, f4, f5, cW, a2, f6, a3, f7, f8 int32
	var f9, ga, gb, H, gc, gd, ge, gf, gg, gh, gi, I, bM, a4, ar, cX int32
	var cY, bN, gj, gk, gl, gm, gn, gp, gq, bO, gr, gs, cZ, gt, bP, a5 int32
	var gu, gv, a6, gw, c0, gx, gy, bQ, gz, gA, c1, gB, a7, bR, bS, gC int32
	var gD, c2, gE, gF, gG, c3, c4, c5, c6, c7, gH, gI, gJ, gK, gL, gM int32
	var J, gN, gO, gP, gQ, gR, gS, c8, gT, gU, bT, c9, da, db, a8, as int32
	var z, Q, gV, gW, gX, dc, gY, dd, de, df, gZ, at, R, K, g0, dg int32
	var g1, g2, g3, bU, g4, dh, g5, di, au, dj, dk, a9, g6, g7, dl, g8 int32
	var av, S, g9, dm, ha, dn, hb, hc, bV, hd, do, he, dp, dq, aw, dr int32
	var ds, dt, du, ba, bb, x, hf, dv, bc, T, hg, bd, hh, dw, hi, hj int32
	var L, C, hk, hl, hm, u, hn, dx, ho, hp, hq, dy, hr, hs, be, ht int32
	var hu, hv, dz, bW, ax, hw, hx, hy, dA, hz, dB, dC, bX, ay, hA, hB int32
	var az, hC, hD, hE, h, hF, hG, bf, hH, hI, hJ, w, hK, hL, hM, hN int32
	var dD, bY, hO, bZ, hP, hQ, hR, aA, U, hS, hT, hU, v, hV, dE, hW int32
	var hX, hY, bg, dF, dG, dH, b0, dI, b1, hZ, bh, dJ, aB, aC, h0, h1 int32
	var aD, dK, bi, bj, h2, h3, h4, dL, bk, b2, b3, h5, h6, bl, h7, h8 int32
	var dM, dN, dO, dP, h9, dQ, b4, b5, bm, b6, ia, b7, b8, aE, V, ib int32
	var dR, bn, bo, ic, id, ie, b9, ig, ih, ii, dS, ij, dT, ik, il, im int32
	var dU, dV, in, bp, N, bq, io, ip, br, iq, ir, bs, ca, is, bt, aF int32
	var it, iu, iv, dW, iw, dX, dY, dZ, d0, d1, ix, d2, iy, aG, W, iz int32
	var d3, iA, d4, iB, iC, cb, iD, d5, iE, d6, aH, d7, d8, X, aI, iF int32
	var iG, iH, iI, d9, iJ, bu, bv, bw, ea, eb, iK, ec, iL, iM, ed, iN int32
	var cc, iO, ee, iP, aJ, iQ, ef, aK, iR, k, l, n, o, p, q, r int32
	var s, t, iS, iT, iU, iV, iW, iX, A, iY, iZ, i0 int32
	var eg, eh, Y, Z, aa, ab, ei int64
	_, _ = fj, gD
	B = 0
	ej = m.G1
	if ej == 2 {
		goto p
	}
	D = l0
	d = l1
	cd = B
	ce = B
	ac = B
	cf = B
	cg = B
	ch = B
	aL = B
	O = B
q:
	ey = m.G1
	if ey == 2 {
		goto r
	}
	i = B
s:
	eF = m.G1
	if eF == 0 {
		goto t
	}
	bx = cd
	by = ce
	g = ch
u:
	eI = m.G1
	if eI == 0 {
		goto v
	}
	aM = bx
	aN = by
	c = cf
	ad = cg
w:
	eL = m.G1
	if eL == 0 {
		goto x
	}
	aO = aM
y:
	eN = m.G1
	ck = 0
	if base.B2i32(eN == ck)|base.B2i32(i == ck) != 0 {
		goto z
	}
A:
	fx = m.G1
	if fx == 0 {
		goto B
	}
	aT = D
	aU = aO
	ag = aN
	ah = ad
C:
	fB = m.G1
	if aU != 0 {
		goto D
	}
	cx = 1
E:
	if cx != 0 {
		goto F
	}
	aV = aT
G:
	fH = m.G1
	if fH == 0 {
		goto H
	}
	e = aV
	cB = aU
	bG = ag
	f = ah
I:
	fK = m.G1
	if fK == 0 {
		goto J
	}
	aj = cB
	P = bG
	ak = aL
K:
	fN = m.G1
	if aj != 0 {
		goto L
	}
	cD = 1
M:
	if cD != 0 {
		goto N
	}
	cF = aj
O:
	fS = m.G1
	if fS == 0 {
		goto P
	}
	cK = cF
	cL = P
	cM = ac
	cN = O
Q:
	cO = cK
	am = cL
	an = cM
	ao = cN
R:
	fT = m.G1
	if fT == 0 {
		goto S
	}
	aX = cO
	bI = ak
T:
	fV = m.G1
	if fV == 0 {
		goto U
	}
	ap = aX
	aY = bI
V:
	fX = m.G1
	if ap != 0 {
		goto W
	}
	cQ = 1
X:
	if cQ != 0 {
		goto Y
	}
	aZ = aY
Z:
	f2 = m.G1
	if f2 == 0 {
		goto aa
	}
	cT = ap
	cU = am
	cV = ao
ab:
	bL = cT
	a0 = cU
	j = aZ
	a1 = cV
h:
	f4 = m.G1
	if f4 == 0 {
		goto ac
	}
	a2 = bL
ad:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(i == 4) != 0 {
		goto ae
	}
af:
	gR = m.G1
	if gR == 0 {
		goto ag
	}
	a8 = a2
	as = a0
	z = an
	Q = a1
ah:
	gV = m.G1
	if gV == 0 {
		goto ai
	}
	at = a8
	R = as
	K = Q
aj:
	g0 = m.G1
	if at != 0 {
		goto ak
	}
	dg = 1
al:
	if dg != 0 {
		goto am
	}
	dh = at
an:
	g5 = m.G1
	if g5 == 0 {
		goto ao
	}
	dj = dh
	dk = R
	a9 = K
ap:
	g6 = m.G1
	if g6 == 0 {
		goto aq
	}
	av = dj
	S = dk
ar:
	g9 = m.G1
	if av != 0 {
		goto as
	}
	dm = 1
at:
	if dm != 0 {
		goto au
	}
	do = av
av:
	he = m.G1
	if he == 0 {
		goto aw
	}
	ds = do
	dt = S
	du = a9
ax:
	ba = ds
	bb = dt
	x = du
d:
	hf = m.G1
	if hf == 0 {
		goto ay
	}
	bc = ba
	T = bb
az:
	hg = m.G1
	if hg == 0 {
		goto aA
	}
	L = bc
	C = z
aB:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(i == 7) != 0 {
		goto aC
	}
	u = T
aD:
	hn = m.G1
	if hn == 0 {
		goto aE
	}
aF:
	hq = m.G1
	if base.B2i32(hq == 0)|base.B2i32(i == 8) != 0 {
		goto aG
	}
	be = L
aH:
	ht = m.G1
	if base.B2i32(ht == 0)|base.B2i32(i == 9) != 0 {
		goto aI
	}
	dz = u
aJ:
	bW = be
	ax = dz
aK:
	hw = m.G1
	if base.B2i32(hw == 0)|base.B2i32(i == 10) != 0 {
		goto aL
	}
	dA = bW
aM:
	hz = m.G1
	if hz == 0 {
		goto aN
	}
	dC = dA
	bX = ax
	ay = C
aO:
	hA = m.G1
	if hA == 0 {
		goto aP
	}
	az = dC
aQ:
	hC = m.G1
	if base.B2i32(hC == 0)|base.B2i32(i == 11) != 0 {
		goto aR
	}
	h = bX
aS:
	hF = m.G1
	if hF == 0 {
		goto aT
	}
	bf = az
aU:
	hH = m.G1
	if base.B2i32(hH == 0)|base.B2i32(i == 12) != 0 {
		goto aV
	}
	w = ay
aW:
	hK = m.G1
	if hK == 0 {
		goto aX
	}
	dD = bf
	bY = w
aY:
	hO = m.G1
	if hO == 0 {
		goto aZ
	}
	aA = dD
	U = x
a0:
	hS = m.G1
	if base.B2i32(hS == 0)|base.B2i32(i == 13) != 0 {
		goto a1
	}
	v = bY
a2:
	hV = m.G1
	if hV != 0 {
		goto a3
	}
	if v == 0 {
		dL = aA
		bk = h
		b2 = v
		b3 = U
		goto a4
	}
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = ab
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = ab
	*(*int64)(unsafe.Add(a, uint32(v))) = ab
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = ab
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = dE
	*(*int64)(unsafe.Add(a, uint32(v)+40)) = ab
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = 1
	hW = 65535
	*(*uint16)(unsafe.Add(a, uint32(v)+34)) = uint16(hW)
	hX = 149
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(hX)
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = h
	hY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = hY & 4194824
	bg = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if bg <= dE {
		bh = aA
		dJ = bg
		aB = v
		aC = U
		goto a5
	}
	dF = bg
	dG = bg + 1
a6:
	dH = dF
	b0 = v
	dI = U
	b1 = dG
a7:
	hZ = m.G1
	if hZ == 0 {
		goto a8
	}
a9:
	bh = b1
	dJ = dH
	aB = b0
	aC = dI
a5:
	h0 = m.G1
	if h0 == 0 {
		goto ba
	}
	bi = bh
	bj = dJ
bb:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(i == 14) != 0 {
		goto bc
	}
bd:
	h4 = m.G1
	if h4 == 0 {
		b4 = bi
		b5 = bj
		bm = aB
		b6 = aC
		goto i
	}
	dL = bi
	bk = bj
	b2 = aB
	b3 = aC
a4:
	h5 = m.G1
	if h5 == 0 {
		goto be
	}
	bl = dL
bf:
	h7 = m.G1
	if base.B2i32(h7 == 0)|base.B2i32(i == 15) != 0 {
		goto bg
	}
bh:
	dM = bl
	dN = bk
	dO = b2
	dP = b3
bi:
	h9 = m.G1
	if h9 != 0 {
		goto bj
	}
	dQ = 0
bk:
	b4 = dM
	b5 = dN
	bm = dQ
	b6 = dP
i:
	ia = m.G1
	if ia == 0 {
		goto bl
	}
bm:
	b7 = b4
	b8 = b5
	aE = bm
	V = b6
j:
	ib = m.G1
	if ib == 0 {
		goto bn
	}
	bn = b7
	bo = b8
bo:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(i == 16) != 0 {
		goto bp
	}
	b9 = bn
bq:
	ig = m.G1
	if ig == 0 {
		goto br
	}
	bp = b9
	N = bo
	bq = aE
bs:
	io = m.G1
	if io == 0 {
		goto bt
	}
	br = bp
bu:
	iq = m.G1
	if iq == 0 {
		goto bv
	}
	bt = br
	aF = f
bw:
	it = m.G1
	if base.B2i32(it == 0)|base.B2i32(i == 17) != 0 {
		goto bx
	}
	dW = bt
by:
	iw = m.G1
	if iw == 0 {
		goto bz
	}
	dZ = dW
bA:
	d0 = dZ
	d1 = aF
bB:
	ix = m.G1
	if ix == 0 {
		goto bC
	}
	aG = d0
	W = d1
bD:
	iz = m.G1
	if aG != 0 {
		goto bE
	}
	d3 = 1
bF:
	if d3 != 0 {
		goto bG
	}
	d5 = aG
bH:
	iE = m.G1
	if iE == 0 {
		goto bI
	}
	d7 = d5
	d8 = W
bJ:
	X = d7
	aI = d8
b:
	iF = m.G1
	iG = m.G1
	if iG != 0 {
		goto bK
	}
	iH = *(*int32)(unsafe.Add(a, uint32(d)+44))
	iI = *(*int32)(unsafe.Add(a, uint32(d)+48))
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	iJ = *(*int32)(unsafe.Add(a, uint32(c)+112))
	bu = d9
	bv = iH
	bw = iI
	ea = base.B2i32(d9 < iJ)
bL:
	if ea != 0 {
		goto bM
	}
	eb = 1
bN:
	if eb != 0 {
		goto bO
	}
	cc = bu
bP:
	iO = m.G1
	if iO == 0 {
		goto bQ
	}
k:
	iQ = m.G1
	if iQ == 0 {
		goto bR
	}
bS:
	aK = N
c:
	iR = m.G1
	if iR == 0 {
		goto bT
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 40
	en = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(en)))
	eo = *(*int32)(unsafe.Add(a, uint32(y)))
	ep = *(*int32)(unsafe.Add(a, uint32(y)+8))
	eq = *(*int32)(unsafe.Add(a, uint32(y)+12))
	er = *(*int32)(unsafe.Add(a, uint32(y)+16))
	es = *(*int32)(unsafe.Add(a, uint32(y)+20))
	et = *(*int32)(unsafe.Add(a, uint32(y)+24))
	eu = *(*int32)(unsafe.Add(a, uint32(y)+28))
	ev = *(*int32)(unsafe.Add(a, uint32(y)+32))
	ew = *(*int32)(unsafe.Add(a, uint32(y)+36))
	ex = *(*int32)(unsafe.Add(a, uint32(y)+4))
	D = eo
	d = ex
	cd = ep
	ce = eq
	ac = er
	cf = es
	cg = et
	ch = eu
	aL = ev
	O = ew
	goto q
a:
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = t
	iU = m.G2
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = iW + 4
	iX = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(A))) = k
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(A)+36)) = s
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 + 40
	m.StepsLeft = b
	return 0
r:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 4
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	i = eE
	goto s
t:
	eG = m.G0
	ci = eG - 96
	m.G0 = ci
	eH = *(*int32)(unsafe.Add(a, uint32(D)+40))
	bx = eH
	by = 0
	g = ci
	goto u
v:
	if bx != 0 {
		aK = by
		goto c
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(D)+8))
	eK = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aM = base.B2i32(cj&33554432 == 0)
	aN = cj
	c = eJ
	ad = eK
	goto w
x:
	if aM != 0 {
		e = D
		cB = aM
		bG = aN
		f = ad
		goto I
	}
	eM = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = eM
	aO = g + 32
	goto y
z:
	ae = 0
	eO = m.G1
	if eO == 2 {
		goto bU
	}
	F = D
	bz = ae
	aP = 16906143
	af = aO
	cl = ae
	cm = ae
	bA = ae
bV:
	e0 = m.G1
	if e0 == 2 {
		goto bW
	}
	bB = ae
bX:
	e7 = m.G1
	if e7 == 0 {
		goto bY
	}
	bC = cl
	aQ = cm
bZ:
	fa = m.G1
	if fa == 0 {
		goto b0
	}
	aR = bC
b1:
	fc = m.G1
	co = 0
	if base.B2i32(fc == co)|base.B2i32(bB == co) != 0 {
		goto b2
	}
	bD = af
b3:
	ff = m.G1
	if ff == 0 {
		goto b4
	}
	aS = aP
	bE = aR
	bF = bA
b5:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(bB == 1) != 0 {
		goto b6
	}
b7:
	fl = m.G1
	if fl == 0 {
		goto b8
	}
e:
	fm = m.G1
	if fm == 0 {
		goto b9
	}
l:
	fw = m.G1
	if fw == 1 {
		k = D
		l = d
		n = aO
		o = aN
		p = ac
		q = ad
		r = aL
		s = O
		t = 0
		goto a
	}
	goto A
bU:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 28
	eS = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(eS)))
	eT = *(*int32)(unsafe.Add(a, uint32(E)))
	eU = *(*int32)(unsafe.Add(a, uint32(E)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(E)+12))
	eW = *(*int32)(unsafe.Add(a, uint32(E)+16))
	eX = *(*int32)(unsafe.Add(a, uint32(E)+20))
	eY = *(*int32)(unsafe.Add(a, uint32(E)+24))
	eZ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	F = eT
	bz = eZ
	aP = eU
	af = eV
	cl = eW
	cm = eX
	bA = eY
	goto bV
m:
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = cv
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 4
	fs = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(G))) = F
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = cr
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = cs
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = ct
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = aQ
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = cu
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 28
	goto l
bW:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 4
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	bB = e6
	goto bX
bY:
	e8 = m.G0
	cn = e8 - 16
	m.G0 = cn
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+241)))
	bC = base.B2i32(e9 != 2)
	aQ = cn
	goto bZ
b0:
	if bC != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = af
	fb = *(*int32)(unsafe.Add(a, uint32(F)))
	aR = fb
	goto b1
b2:
	m.StepsLeft = b - 1
	fd = Fn1740(m, aR, aP, af)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		cr = aP
		cs = af
		ct = aR
		cu = bA
		cv = 0
		goto m
	}
	bD = fd
	goto b3
b4:
	fg = *(*int32)(unsafe.Add(a, uint32(F)+252))
	cp = *(*int32)(unsafe.Add(a, uint32(F)+8))
	fh = *(*int32)(unsafe.Add(a, uint32(cp)+108))
	aS = fh
	bE = cp
	bF = fg
	goto b5
b6:
	m.StepsLeft = b - 1
	fj = Fn2289(m, bE, 192, aS, bF, 0, bD, -7)
	a = m.M
	b = m.StepsLeft
	cq = 1
	fk = m.G1
	if fk == cq {
		cr = aS
		cs = bD
		ct = bE
		cu = bF
		cv = cq
		goto m
	}
	goto b7
b8:
	if bz == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(F)+252)) = aS
	goto e
b9:
	m.G0 = aQ + 16
	goto l
B:
	fy = *(*int32)(unsafe.Add(a, uint32(d)+44))
	fz = *(*int32)(unsafe.Add(a, uint32(d)+48))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+108))
	fA = *(*int32)(unsafe.Add(a, uint32(c)+112))
	aT = cw
	aU = base.B2i32(cw < fA)
	ag = fy
	ah = fz
	goto C
D:
	cx = fB
	goto E
F:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(i == 1) != 0 {
		goto ca
	}
	cz = aT
cb:
	fF = m.G1
	if fF == 0 {
		goto cc
	}
	aV = cz
	goto G
ca:
	m.StepsLeft = b - 1
	fD = Fn1858(m, c, 10, ah, ag, 0)
	a = m.M
	b = m.StepsLeft
	cy = 1
	fE = m.G1
	if fE == cy {
		k = aT
		l = d
		n = aU
		o = ag
		p = ac
		q = ah
		r = aL
		s = O
		t = cy
		goto a
	}
	cz = fD
	goto cb
cc:
	fG = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aK = fG
	goto c
H:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aV + 1
	fI = *(*int32)(unsafe.Add(a, uint32(c)+104))
	ai = fI + aV*20
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = cA
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = cA
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(ai))) = 10
	fJ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aK = fJ
	goto c
J:
	fL = *(*int32)(unsafe.Add(a, uint32(e)+48))
	bH = fL + 1
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = bH
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bH
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bG | 33554432
	cC = *(*int32)(unsafe.Add(a, uint32(c)+108))
	fM = *(*int32)(unsafe.Add(a, uint32(c)+112))
	aj = base.B2i32(cC < fM)
	P = cC
	ak = bH
	goto K
L:
	cD = fN
	goto M
N:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(i == 2) != 0 {
		goto cd
	}
	aW = aj
ce:
	fR = m.G1
	if fR == 0 {
		goto cf
	}
	cF = aW
	goto O
cd:
	cE = 0
	m.StepsLeft = b - 1
	fP = Fn1858(m, c, 75, cE, ak, cE)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		k = e
		l = d
		n = aj
		o = P
		p = ac
		q = f
		r = ak
		s = O
		t = 2
		goto a
	}
	aW = fP
	goto ce
cf:
	cO = aW
	am = P
	an = aW + 1
	ao = O
	goto R
P:
	cG = P + 1
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(c)+104))
	cI = P * 20
	al = cH + cI
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = cJ
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = cJ
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(al))) = 75
	cK = cH
	cL = al
	cM = cG
	cN = cI
	goto Q
S:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = an
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	aX = fU & 64
	bI = 0
	goto T
U:
	if aX != 0 {
		bL = aX
		a0 = am
		j = bI
		a1 = ao
		goto h
	}
	cP = *(*int32)(unsafe.Add(a, uint32(c)+108))
	fW = *(*int32)(unsafe.Add(a, uint32(c)+112))
	ap = base.B2i32(cP < fW)
	aY = cP
	goto V
W:
	cQ = fX
	goto X
Y:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(i == 3) != 0 {
		goto cg
	}
	bK = aY
ch:
	f1 = m.G1
	if f1 == 0 {
		bL = ap
		a0 = am
		j = bK
		a1 = ao
		goto h
	}
	aZ = bK
	goto Z
cg:
	bJ = 0
	m.StepsLeft = b - 1
	fZ = Fn1858(m, c, 15, bJ, bJ, bJ)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		k = e
		l = d
		n = ap
		o = am
		p = an
		q = f
		r = aY
		s = ao
		t = 3
		goto a
	}
	bK = fZ
	goto ch
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aZ + 1
	cR = *(*int32)(unsafe.Add(a, uint32(c)+104))
	cS = aZ * 20
	aq = cR + cS
	eg = 0
	*(*int64)(unsafe.Add(a, uint32(aq)+1)) = eg
	f3 = 15
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(f3)
	*(*int64)(unsafe.Add(a, uint32(aq)+9)) = eg
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = 0
	cT = cR
	cU = aq
	cV = cS
	goto ab
ac:
	f5 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = f5
	if j != 0 {
		goto ci
	}
	cW = 16988671
cj:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = cW
	a2 = g + 16
	goto ad
ci:
	cW = 17013876
	goto cj
ae:
	a3 = 0
	f7 = m.G1
	if f7 == 2 {
		goto ck
	}
	I = e
	bM = 1
	a4 = 16906122
	ar = a2
	cX = a3
	cY = a3
	bN = a3
cl:
	gj = m.G1
	if gj == 2 {
		goto cm
	}
	bO = a3
cn:
	gr = m.G1
	if gr == 0 {
		goto co
	}
	bP = cX
	a5 = cY
cp:
	gu = m.G1
	if gu == 0 {
		goto cq
	}
	a6 = bP
cr:
	gw = m.G1
	c0 = 0
	if base.B2i32(gw == c0)|base.B2i32(bO == c0) != 0 {
		goto cs
	}
	bQ = ar
ct:
	gz = m.G1
	if gz == 0 {
		goto cu
	}
	a7 = a4
	bR = a6
	bS = bN
cv:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(bO == 1) != 0 {
		goto cw
	}
cx:
	gF = m.G1
	if gF == 0 {
		goto cy
	}
f:
	gG = m.G1
	if gG == 0 {
		goto cz
	}
n:
	gQ = m.G1
	if gQ == 1 {
		k = e
		l = d
		n = a2
		o = a0
		p = an
		q = f
		r = j
		s = a1
		t = 4
		goto a
	}
	goto af
ck:
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga - 28
	gb = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(gb)))
	gc = *(*int32)(unsafe.Add(a, uint32(H)))
	gd = *(*int32)(unsafe.Add(a, uint32(H)+8))
	ge = *(*int32)(unsafe.Add(a, uint32(H)+12))
	gf = *(*int32)(unsafe.Add(a, uint32(H)+16))
	gg = *(*int32)(unsafe.Add(a, uint32(H)+20))
	gh = *(*int32)(unsafe.Add(a, uint32(H)+24))
	gi = *(*int32)(unsafe.Add(a, uint32(H)+4))
	I = gc
	bM = gi
	a4 = gd
	ar = ge
	cX = gf
	cY = gg
	bN = gh
	goto cl
o:
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = c7
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + 4
	gM = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(J))) = I
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = c3
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = c4
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = c5
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = a5
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = c6
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + 28
	goto n
cm:
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm - 4
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	bO = gq
	goto cn
co:
	gs = m.G0
	cZ = gs - 16
	m.G0 = cZ
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(I)+241)))
	bP = base.B2i32(gt != 2)
	a5 = cZ
	goto cp
cq:
	if bP != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = ar
	gv = *(*int32)(unsafe.Add(a, uint32(I)))
	a6 = gv
	goto cr
cs:
	m.StepsLeft = b - 1
	gx = Fn1740(m, a6, a4, ar)
	a = m.M
	b = m.StepsLeft
	gy = m.G1
	if gy == 1 {
		c3 = a4
		c4 = ar
		c5 = a6
		c6 = bN
		c7 = 0
		goto o
	}
	bQ = gx
	goto ct
cu:
	gA = *(*int32)(unsafe.Add(a, uint32(I)+252))
	c1 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	gB = *(*int32)(unsafe.Add(a, uint32(c1)+108))
	a7 = gB
	bR = c1
	bS = gA
	goto cv
cw:
	m.StepsLeft = b - 1
	gD = Fn2289(m, bR, 192, a7, bS, 0, bQ, -7)
	a = m.M
	b = m.StepsLeft
	c2 = 1
	gE = m.G1
	if gE == c2 {
		c3 = a7
		c4 = bQ
		c5 = bR
		c6 = bS
		c7 = c2
		goto o
	}
	goto cx
cy:
	if bM == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(I)+252)) = a7
	goto f
cz:
	m.G0 = a5 + 16
	goto n
ag:
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	c8 = base.B2i32(gS != 139)
	if c8 == 0 {
		goto cA
	}
	bT = 1
cB:
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	da = c9 + bT
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = da
	eh = 0
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = eh
	*(*int64)(unsafe.Add(a, uint32(g)+56)) = eh
	db = c9 + 1
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = db
	a8 = c8
	as = bT
	z = db
	Q = da
	goto ah
cA:
	gT = *(*int32)(unsafe.Add(a, uint32(f)+20))
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	bT = gU
	goto cB
ai:
	if a8 != 0 {
		dj = a8
		dk = as
		a9 = Q
		goto ap
	}
	gW = 8
	*(*uint8)(unsafe.Add(a, uint32(g)+40)) = uint8(gW)
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if gX&1 == 0 {
		goto g
	}
	dc = *(*int32)(unsafe.Add(a, uint32(f)+52))
	if dc == 0 {
		goto g
	}
	gY = *(*int32)(unsafe.Add(a, uint32(dc)+16))
	if gY == 0 {
		goto g
	}
	dd = as + Q
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = dd
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = Q + 1
	de = dd
cC:
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = as
	df = *(*int32)(unsafe.Add(a, uint32(c)+108))
	gZ = *(*int32)(unsafe.Add(a, uint32(c)+112))
	at = base.B2i32(df < gZ)
	R = df
	K = de
	goto aj
g:
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = z
	de = Q
	goto cC
ak:
	dg = g0
	goto al
am:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(i == 5) != 0 {
		goto cD
	}
	bU = at
cE:
	g4 = m.G1
	if g4 == 0 {
		ba = bU
		bb = R
		x = K
		goto d
	}
	dh = bU
	goto an
cD:
	m.StepsLeft = b - 1
	g2 = Fn1858(m, c, 76, 0, z, K)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		k = e
		l = d
		n = at
		o = R
		p = z
		q = f
		r = j
		s = K
		t = 5
		goto a
	}
	bU = g2
	goto cE
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = R + 1
	di = *(*int32)(unsafe.Add(a, uint32(c)+104))
	au = di + R*20
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(au))) = 76
	ba = di
	bb = au
	x = K
	goto d
aq:
	g7 = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+40)) = uint8(g7)
	dl = *(*int32)(unsafe.Add(a, uint32(c)+108))
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	av = base.B2i32(dl < g8)
	S = dl
	goto ar
as:
	dm = g9
	goto at
au:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(i == 6) != 0 {
		goto cF
	}
	bV = av
cG:
	hd = m.G1
	if hd == 0 {
		ba = bV
		bb = S
		x = a9
		goto d
	}
	do = bV
	goto av
cF:
	dn = 0
	m.StepsLeft = b - 1
	hb = Fn1858(m, c, 72, dn, z, dn)
	a = m.M
	b = m.StepsLeft
	hc = m.G1
	if hc == 1 {
		k = e
		l = d
		n = av
		o = S
		p = z
		q = f
		r = j
		s = a9
		t = 6
		goto a
	}
	bV = hb
	goto cG
aw:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = S + 1
	dp = *(*int32)(unsafe.Add(a, uint32(c)+104))
	dq = S * 20
	aw = dp + dq
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(aw)+16)) = dr
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = dr
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(aw))) = 72
	ds = dp
	dt = aw
	du = dq
	goto ax
ay:
	dv = *(*int32)(unsafe.Add(a, uint32(f)+52))
	bc = base.B2i32(dv == 0)
	T = dv
	goto az
aA:
	if bc != 0 {
		dC = bc
		bX = T
		ay = z
		goto aO
	}
	bd = *(*int32)(unsafe.Add(a, uint32(T)+12))
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+5)))
	if hh&8 != 0 {
		goto cH
	}
cI:
	hj = *(*int32)(unsafe.Add(a, uint32(e)))
	L = hj
	C = bd
	goto aB
cH:
	dw = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	hi = base.B2i32(uint32(dw) < 2)
	if uint32(dw) < 2 {
		b7 = hi
		b8 = T
		aE = bd
		V = x
		goto j
	}
	goto cI
aC:
	m.StepsLeft = b - 1
	hl = Fn1684(m, L, 52)
	a = m.M
	b = m.StepsLeft
	hm = m.G1
	if hm == 1 {
		k = e
		l = d
		n = L
		o = T
		p = C
		q = f
		r = j
		s = x
		t = 7
		goto a
	}
	u = hl
	goto aD
aE:
	dx = 0
	if u == dx {
		bW = L
		ax = dx
		goto aK
	}
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = Y
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = Y
	*(*int64)(unsafe.Add(a, uint32(u))) = Y
	*(*int32)(unsafe.Add(a, uint32(u)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(u)+40)) = Y
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = Y
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = Y
	ho = 65535
	*(*uint16)(unsafe.Add(a, uint32(u)+34)) = uint16(ho)
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 545261568
	hp = 17308
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(hp)
	goto aF
aG:
	dy = 0
	m.StepsLeft = b - 1
	hr = Fn2311(m, L, C, dy, dy)
	a = m.M
	b = m.StepsLeft
	hs = m.G1
	if hs == 1 {
		k = e
		l = d
		n = L
		o = u
		p = C
		q = f
		r = j
		s = x
		t = 8
		goto a
	}
	be = hr
	goto aH
aI:
	m.StepsLeft = b - 1
	hu = Fn2231(m, e, 53, be, u)
	a = m.M
	b = m.StepsLeft
	hv = m.G1
	if hv == 1 {
		k = e
		l = d
		n = be
		o = u
		p = C
		q = f
		r = j
		s = x
		t = 9
		goto a
	}
	dz = hu
	goto aJ
aL:
	m.StepsLeft = b - 1
	hx = Fn2333(m, e, 1211, C)
	a = m.M
	b = m.StepsLeft
	hy = m.G1
	if hy == 1 {
		k = e
		l = d
		n = bW
		o = ax
		p = C
		q = f
		r = j
		s = x
		t = 10
		goto a
	}
	dA = hx
	goto aM
aN:
	dB = *(*int32)(unsafe.Add(a, uint32(f)+52))
	*(*int32)(unsafe.Add(a, uint32(dB)+12)) = ax
	b7 = dB
	b8 = ax
	aE = C
	V = x
	goto j
aP:
	hB = *(*int32)(unsafe.Add(a, uint32(e)))
	az = hB
	goto aQ
aR:
	m.StepsLeft = b - 1
	hD = Fn1684(m, az, 52)
	a = m.M
	b = m.StepsLeft
	hE = m.G1
	if hE == 1 {
		k = e
		l = d
		n = az
		o = bX
		p = ay
		q = f
		r = j
		s = x
		t = 11
		goto a
	}
	h = hD
	goto aS
aT:
	if h != 0 {
		dD = az
		bY = ay
		goto aY
	}
	hG = *(*int32)(unsafe.Add(a, uint32(e)))
	bf = hG
	goto aU
aV:
	m.StepsLeft = b - 1
	hI = Fn1684(m, bf, 52)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		k = e
		l = d
		n = bf
		o = h
		p = ay
		q = f
		r = j
		s = x
		t = 12
		goto a
	}
	w = hI
	goto aW
aX:
	hL = base.B2i32(w == 0)
	if w == 0 {
		dM = hL
		dN = h
		dO = w
		dP = x
		goto bi
	}
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = Z
	*(*int64)(unsafe.Add(a, uint32(w))) = Z
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = Z
	*(*int32)(unsafe.Add(a, uint32(w)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(w)+40)) = Z
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = Z
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = Z
	hM = 65535
	*(*uint16)(unsafe.Add(a, uint32(w)+34)) = uint16(hM)
	hN = 149
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(hN)
	dH = h
	b0 = w
	dI = x
	b1 = 1
	goto a7
aZ:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = aa
	*(*int64)(unsafe.Add(a, uint32(h))) = aa
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = aa
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = aa
	bZ = 1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bZ
	hP = 65535
	*(*uint16)(unsafe.Add(a, uint32(h)+34)) = uint16(hP)
	hQ = 156
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(hQ)
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 276826112
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = bZ
	hR = *(*int32)(unsafe.Add(a, uint32(e)))
	aA = bZ
	U = hR
	goto a0
a1:
	m.StepsLeft = b - 1
	hT = Fn1684(m, U, 52)
	a = m.M
	b = m.StepsLeft
	hU = m.G1
	if hU == 1 {
		k = e
		l = d
		n = aA
		o = h
		p = bY
		q = f
		r = j
		s = U
		t = 13
		goto a
	}
	v = hT
	goto a2
a3:
	dF = h
	dG = aA
	goto a6
a8:
	*(*int32)(unsafe.Add(a, uint32(b0)+24)) = b1
	goto a9
ba:
	h1 = *(*int32)(unsafe.Add(a, uint32(e)))
	aD = *(*int32)(unsafe.Add(a, uint32(h1)+140))
	dK = base.B2i32(bh <= aD)
	if bh <= aD {
		b4 = dK
		b5 = aD
		bm = aB
		b6 = aC
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	bi = dK
	bj = aD
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn1725(m, e, 16970054, g)
	a = m.M
	b = m.StepsLeft
	h3 = m.G1
	if h3 == 1 {
		k = e
		l = d
		n = bi
		o = bj
		p = aB
		q = f
		r = j
		s = aC
		t = 14
		goto a
	}
	goto bd
be:
	h6 = *(*int32)(unsafe.Add(a, uint32(e)))
	bl = h6
	goto bf
bg:
	m.StepsLeft = b - 1
	Fn1664(m, bl, bk)
	a = m.M
	b = m.StepsLeft
	h8 = m.G1
	if h8 == 1 {
		k = e
		l = d
		n = bl
		o = bk
		p = b2
		q = f
		r = j
		s = b3
		t = 15
		goto a
	}
	goto bh
bj:
	dQ = dO
	goto bk
bl:
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = bm
	goto bm
bn:
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = dR
	bn = g + 40
	bo = dR
	goto bo
bp:
	m.StepsLeft = b - 1
	id = Fn2240(m, e, f, bn)
	a = m.M
	b = m.StepsLeft
	ie = m.G1
	if ie == 1 {
		k = e
		l = d
		n = bn
		o = bo
		p = aE
		q = f
		r = j
		s = V
		t = 16
		goto a
	}
	b9 = id
	goto bq
br:
	if b9 != 0 {
		goto cJ
	}
	dS = *(*int32)(unsafe.Add(a, uint32(g)+44))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = dS
	if j != 0 {
		goto cK
	}
	dV = aE
cL:
	in = int32(*(*uint8)(unsafe.Add(a, uint32(g)+40)))
	bp = base.B2i32(in != 8)
	N = dS
	bq = dV
	goto bs
cJ:
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(ih)
	ii = 182
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ii)
	aK = bo
	goto c
cK:
	ij = *(*int32)(unsafe.Add(a, uint32(c)+108))
	dT = 18699784
	ik = *(*int32)(unsafe.Add(a, uint32(c)))
	il = int32(*(*uint8)(unsafe.Add(a, uint32(ik)+83)))
	if il != 0 {
		goto cM
	}
	im = *(*int32)(unsafe.Add(a, uint32(c)+104))
	dU = im + j*20
cN:
	*(*int32)(unsafe.Add(a, uint32(dU)+8)) = ij
	dV = dT
	goto cL
cM:
	dU = dT
	goto cN
bt:
	if bp != 0 {
		X = bp
		aI = f
		goto b
	}
	ip = *(*int32)(unsafe.Add(a, uint32(f)+44))
	br = ip
	goto bu
bv:
	if br != 0 {
		d0 = br
		d1 = f
		goto bB
	}
	ir = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bs = *(*int32)(unsafe.Add(a, uint32(ir)+8))
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(g)+92)) = ca
	ei = 0
	*(*int64)(unsafe.Add(a, uint32(g)+84)) = ei
	*(*int64)(unsafe.Add(a, uint32(g)+76)) = ei
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = 1225
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = e
	is = base.B2i32(bs == ca)
	if bs == ca {
		X = is
		aI = bs
		goto b
	}
	bt = g + 68
	aF = bs
	goto bw
bx:
	m.StepsLeft = b - 1
	iu = Fn1844(m, bt, aF)
	a = m.M
	b = m.StepsLeft
	iv = m.G1
	if iv == 1 {
		k = e
		l = d
		n = bt
		o = N
		p = bq
		q = aF
		r = j
		s = V
		t = 17
		goto a
	}
	dW = iu
	goto by
bz:
	dX = int32(*(*uint16)(unsafe.Add(a, uint32(g)+88)))
	dY = base.B2i32(dX == 0)
	if dX == 0 {
		X = dY
		aI = aF
		goto b
	}
	dZ = dY
	goto bA
bC:
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	iy = *(*int32)(unsafe.Add(a, uint32(c)+112))
	aG = base.B2i32(d2 < iy)
	W = d2
	goto bD
bE:
	d3 = iz
	goto bF
bG:
	iA = m.G1
	if base.B2i32(iA == 0)|base.B2i32(i == 18) != 0 {
		goto cO
	}
	cb = aG
cP:
	iD = m.G1
	if iD == 0 {
		X = cb
		aI = W
		goto b
	}
	d5 = cb
	goto bH
cO:
	d4 = 0
	m.StepsLeft = b - 1
	iB = Fn1858(m, c, 184, N, d4, d4)
	a = m.M
	b = m.StepsLeft
	iC = m.G1
	if iC == 1 {
		k = e
		l = d
		n = aG
		o = N
		p = bq
		q = W
		r = j
		s = V
		t = 18
		goto a
	}
	cb = iB
	goto cP
bI:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = W + 1
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aH = d6 + W*20
	*(*int32)(unsafe.Add(a, uint32(aH)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(aH)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(aH))) = 184
	d7 = d6
	d8 = aH
	goto bJ
bK:
	bu = d
	bv = aI
	bw = j
	ea = X
	goto bL
bM:
	eb = iF
	goto bN
bO:
	iK = m.G1
	if base.B2i32(iK == 0)|base.B2i32(i == 19) != 0 {
		goto cQ
	}
	ed = bu
cR:
	iN = m.G1
	if iN == 0 {
		goto k
	}
	cc = ed
	goto bP
cQ:
	ec = 1
	m.StepsLeft = b - 1
	iL = Fn1858(m, c, 68, bw, bv, ec)
	a = m.M
	b = m.StepsLeft
	iM = m.G1
	if iM == ec {
		k = e
		l = bu
		n = X
		o = N
		p = bq
		q = bv
		r = bw
		s = V
		t = 19
		goto a
	}
	ed = iL
	goto cR
bQ:
	ee = 1
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = cc + ee
	iP = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aJ = iP + cc*20
	*(*int32)(unsafe.Add(a, uint32(aJ)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = ee
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = bv
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 68
	goto k
bR:
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ef
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(ef)
	goto bS
bT:
	m.G0 = g + 96
	m.StepsLeft = b
	return aK
}
func Fn2544(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var O, gn, gp, gq, gr, gs, x, gt, gu, gv, gw, gx, gy, gz, gA, gB int32
	var gC, gD, gE, gF, gG, aj, cs, ct, a0, cu, dX, dY, dZ, d0, C, d1 int32
	var aa, D, E, gH, gI, gJ, gK, gL, gM, gN, e, gO, gP, d2, d3, d4 int32
	var gQ, b, cv, gR, d5, gS, gT, gU, d6, cw, gV, gW, d7, cx, d8, cy int32
	var cz, d9, gX, a1, gY, gZ, ea, eb, V, d, f, a2, ak, ab, y, as int32
	var at, g0, ec, ed, g1, g2, g3, g4, g5, a3, g6, g7, g8, g9, cA, cB int32
	var a4, ee, ha, hb, hc, hd, he, hf, hg, ef, hh, hi, cC, cD, hj, eg int32
	var hk, hl, hm, hn, ho, hp, hq, hr, a5, hs, ht, hu, hv, hw, a6, hx int32
	var cE, hy, hz, hA, eh, hB, a7, ei, ej, hC, au, a8, cF, av, aw, hD int32
	var ax, hE, hF, hG, hH, hI, hJ, a9, hK, hL, hM, ac, cG, ba, hN, hO int32
	var hP, hQ, hR, hS, hT, hU, hV, ek, hW, hX, ay, hY, el, hZ, h0, h1 int32
	var h2, h3, h4, h5, h6, h7, bb, h8, h9, ia, em, ib, ic, cH, id, ie int32
	var cI, ig, en, eo, ep, eq, bc, ih, ii, az, bd, ij, er, ik, il, im int32
	var in, io, be, ip, iq, ir, is, cJ, cK, bf, es, it, iu, iv, iw, ix int32
	var iy, iz, et, iA, iB, cL, cM, iC, eu, iD, iE, iF, iG, iH, iI, iJ int32
	var iK, bg, iL, iM, iN, iO, iP, ev, ew, cN, ex, iQ, ey, ez, iR, cO int32
	var aA, u, aB, t, A, iS, aC, iT, eA, iU, iV, iW, iX, iY, bh, iZ int32
	var i0, i1, ad, cP, bi, i2, i3, i4, i5, i6, i7, i8, i9, ja, eB, jb int32
	var jc, aD, jd, eC, je, jf, jg, jh, ji, jj, jk, jl, jm, bj, jn, jo int32
	var jp, jq, jr, cQ, js, eD, eE, jt, eF, eG, eH, cR, ju, bk, jv, jw int32
	var eI, jx, jy, jz, cS, eJ, bl, aE, aF, jA, eK, jB, jC, jD, jE, jF int32
	var bm, jG, jH, jI, jJ, cT, cU, bn, eL, jK, jL, jM, jN, jO, jP, jQ int32
	var eM, jR, jS, cV, cW, jT, eN, jU, jV, jW, jX, jY, jZ, j0, j1, bo int32
	var j2, j3, j4, j5, j6, j7, eO, eP, al, eQ, am, eR, eS, eT, j8, j9 int32
	var eU, ka, kb, kc, cX, eV, eW, kd, bp, cY, aG, an, ke, aH, kf, kg int32
	var kh, ki, kj, kk, bq, kl, km, kn, ae, cZ, br, ko, kp, kq, kr, ks int32
	var kt, ku, kv, kw, eX, kx, ky, aI, kz, eY, kA, kB, kC, kD, kE, kF int32
	var kG, kH, kI, bs, kJ, kK, kL, kM, kN, c0, kO, kP, c1, kQ, eZ, e0 int32
	var e1, e2, bt, kR, e3, bu, aJ, kS, e4, kT, kU, kV, kW, kX, bv, kY int32
	var kZ, k0, k1, c2, c3, bw, e5, k2, k3, k4, k5, k6, k7, k8, e6, k9 int32
	var la, c4, c5, lb, e7, lc, ld, le, lf, lg, lh, li, lj, bx, lk, ll int32
	var lm, ln, lo, e8, by, e9, fa, fb, fc, c6, c7, c8, W, X, Y, lp int32
	var fd, c9, bz, ao, lq, lr, bA, bB, ls, lt, lu, lv, fe, ff, da, db int32
	var bC, lw, bD, lx, ly, bE, bF, lz, lA, fg, fh, lB, fi, fj, lC, dc int32
	var ap, aq, lD, aK, lE, lF, lG, lH, lI, lJ, bG, lK, lL, lM, af, dd int32
	var bH, lN, lO, lP, lQ, lR, lS, lT, lU, lV, fk, lW, lX, aL, lY, fl int32
	var lZ, l5, l6, l7, l8, l9, ma, mb, mc, bI, md, me, mf, mg, mh, de int32
	var mi, mj, fm, mk, F, fn, bJ, aM, P, Q, R, S, T, ml, bK, mm int32
	var mn, bL, ag, mo, fo, mp, mq, mr, ms, mt, bM, mu, mv, mw, mx, df int32
	var dg, bN, fp, my, mz, mA, mB, mC, mD, mE, fq, mF, mG, dh, di, mH int32
	var fr, mI, mJ, mK, mL, mM, mN, mO, mP, bO, mQ, mR, mS, mT, mU, bP int32
	var bQ, mV, bR, mW, aN, aO, mX, fs, mY, mZ, m0, m1, m2, bS, m3, m4 int32
	var m5, m6, dj, dk, bT, ft, m7, m8, m9, na, nb, nc, nd, fu, ne, nf int32
	var dl, dm, ng, fv, nh, ni, nj, nk, nl, nm, nn, no, bU, np, nq, nr int32
	var ns, nt, dn, fw, nu, fx, fy, fz, fA, do, dp, ar, nv, aP, aQ, nw int32
	var fB, nx, ny, nz, nA, nB, bV, nC, nD, nE, nF, dq, dr, bW, fC, nG int32
	var nH, nI, nJ, nK, nL, nM, fD, nN, nO, ds, dt, nP, fE, nQ, nR, nS int32
	var nT, nU, nV, nW, nX, bX, nY, nZ, n0, n1, n2, aR, bY, aS, bZ, n3 int32
	var n4, fF, fG, n5, du, aT, b0, n6, aU, n7, n8, n9, oa, ob, oc, b1 int32
	var od, oe, of, ah, dv, b2, og, oh, oi, oj, ok, ol, om, on, oo, fH int32
	var op, oq, aV, or, fI, os, ot, ou, ov, ow, ox, oy, oz, oA, b3, oB int32
	var oC, oD, oE, oF, dw, oG, fJ, b4, fK, fL, fM, fN, oH, oI, fO, oJ int32
	var fP, b5, b6, b7, dx, oK, fQ, oL, oM, oN, oO, oP, b8, oQ, oR, oS int32
	var oT, dy, dz, b9, fR, oU, oV, oW, oX, oY, oZ, o0, fS, o1, o2, dA int32
	var dB, o3, fT, o4, o5, o6, o7, o8, o9, pa, pb, ca, pc, pd, pe, pf int32
	var ai, G, H, v, I, J, K, L, N, pg, ph, cb, pi, cc, pj, dC int32
	var pk, pl, pm, pn, po, cd, pp, pq, pr, ps, dD, dE, ce, fU, pt, pu int32
	var pv, pw, px, py, pz, fV, pA, pB, dF, dG, pC, fW, pD, pE, pF, pG int32
	var pH, pI, pJ, pK, cf, pL, pM, pN, pO, fX, pP, fY, w, cg, pQ, U int32
	var pR, pS, pT, pU, pV, pW, pX, pY, pZ, p0, p1, p2, ch, p3, p4, ci int32
	var p5, p6, p7, dH, p8, p9, qa, qb, qc, fZ, f0, f1, dI, qd, qe, cj int32
	var qf, qg, aW, aX, aY, qh, qi, f2, ck, dJ, qj, qk, dK, f3, ql, qm int32
	var f4, cl, qn, dL, qo, qp, qq, qr, qs, cm, qt, qu, qv, B, f5, f6 int32
	var qw, qx, qy, qz, qA, qB, qC, cn, qD, f7, aZ, co, qE, f8, qF, f9 int32
	var qG, qH, dM, qI, dN, qJ, qK, ga, qL, gb, Z, qM, qN, qO, gc, qP int32
	var qQ, qR, qS, qT, gd, ge, qU, qV, qW, dO, dP, qX, qY, qZ, q0, q1 int32
	var q2, cp, q3, q4, q5, dQ, q6, dR, q7, cq, q8, q9, gf, gg, ra, rb int32
	var g, h, i, j, k, l, n, o, p, q, r, s, rc, rd, re, rf int32
	var rg, rh, z, ri, rj, rk int32
	var rl, gh, dS, rm, gi, dT, rn, gj, dU, ro, gk, dV, rp, gl, dW, rq int64
	var rr, rs, rt, gm, ru, cr int64
	_, _ = p9, qb
	O = 0
	gn = m.G1
	if gn == 2 {
		goto D
	}
	aj = l0
	cs = l1
	ct = l2
	a0 = l3
	cu = l4
	dX = O
	dY = O
	dZ = O
	d0 = O
	C = O
	d1 = O
	aa = O
	D = O
	E = O
E:
	gH = m.G1
	if gH == 2 {
		goto F
	}
	e = O
G:
	gO = m.G1
	if gO == 0 {
		goto H
	}
	b = dX
	cv = dY
I:
	gR = m.G1
	if gR == 0 {
		goto J
	}
	V = aj
	d = cs
	f = ct
	a2 = a0
	ak = cu
	ab = cv
	y = dZ
	as = d0
	at = d1
K:
	g0 = m.G1
	ec = 0
	if base.B2i32(g0 == ec)|base.B2i32(e == ec) != 0 {
		goto L
	}
M:
	hw = m.G1
	if hw != 0 {
		goto N
	}
	a6 = V & 1280
O:
	hx = m.G1
	if hx == 0 {
		goto P
	}
	au = V
	a8 = a6
	cF = ak
	av = ab
	aw = as
Q:
	hD = m.G1
	if hD == 0 {
		goto R
	}
	ax = cF
S:
	hE = m.G1
	if base.B2i32(hE == 0)|base.B2i32(e == 1) != 0 {
		goto T
	}
U:
	ic = m.G1
	if ic == 0 {
		eq = ax
		bc = av
		goto V
	}
	cH = ax
W:
	id = m.G1
	if id == 0 {
		goto X
	}
	eo = cH
	ep = av
Y:
	eq = eo
	bc = ep
V:
	ih = m.G1
	if ih == 0 {
		goto Z
	}
	az = a8
	bd = eq
aa:
	ij = m.G1
	if base.B2i32(ij == 0)|base.B2i32(e == 2) != 0 {
		goto ab
	}
ac:
	iP = m.G1
	if iP == 0 {
		goto ad
	}
	cO = au
	aA = az
	u = bd
	aB = bc
	t = aw
	A = aa
ae:
	iS = m.G1
	if iS == 0 {
		goto af
	}
	aC = cO
ag:
	iT = m.G1
	if base.B2i32(iT == 0)|base.B2i32(e == 3) != 0 {
		goto ah
	}
ai:
	jr = m.G1
	if jr == 0 {
		eH = aC
		cR = aA
		goto aj
	}
	cQ = aC
ak:
	js = m.G1
	if js == 0 {
		goto al
	}
	eF = cQ
	eG = aA
am:
	eH = eF
	cR = eG
aj:
	ju = m.G1
	if ju != 0 {
		goto an
	}
	bk = base.B2i32(t == 0)
ao:
	jv = m.G1
	if jv == 0 {
		goto ap
	}
	bl = bk
	aE = cR
	aF = aB
aq:
	jA = m.G1
	if base.B2i32(jA == 0)|base.B2i32(e == 4) != 0 {
		goto ar
	}
as:
	j6 = m.G1
	if j6 == 0 {
		goto at
	}
	eO = bl
	eP = aF
au:
	al = eO
	eQ = aE
	am = eP
	eR = C
	eS = D
	eT = E
av:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	j8 = m.G1
	if j8 == 0 {
		goto aw
	}
	bp = eQ
	cY = eR
	aG = eS
	an = eT
ax:
	ke = m.G1
	if ke == 0 {
		goto ay
	}
	aH = cY
az:
	kf = m.G1
	if base.B2i32(kf == 0)|base.B2i32(e == 5) != 0 {
		goto aA
	}
aB:
	kN = m.G1
	if kN == 0 {
		e2 = aH
		bt = aG
		goto aC
	}
	c0 = aH
aD:
	kO = m.G1
	if kO == 0 {
		goto aE
	}
	e0 = c0
	e1 = aG
aF:
	e2 = e0
	bt = e1
aC:
	kR = m.G1
	if kR == 0 {
		goto aG
	}
	bu = bp
	aJ = e2
aH:
	kS = m.G1
	if base.B2i32(kS == 0)|base.B2i32(e == 6) != 0 {
		goto aI
	}
aJ:
	lo = m.G1
	if lo == 0 {
		goto aK
	}
	fa = al
	fb = bu
	fc = am
aL:
	c6 = fa
	c7 = fb
	c8 = fc
	W = aJ
	X = bt
	Y = an
i:
	lp = m.G1
	if lp == 0 {
		goto aM
	}
	c9 = c6
	bz = c7
	ao = c8
aN:
	lq = m.G1
	if lq == 0 {
		goto aO
	}
	bA = c9
	bB = bz
aP:
	ls = m.G1
	if base.B2i32(ls == 0)|base.B2i32(e == 7) != 0 {
		goto aQ
	}
aR:
	lu = m.G1
	if lu == 0 {
		goto aS
	}
	fe = bA
	ff = ao
aT:
	da = fe
	db = bB
	bC = ff
aU:
	lw = m.G1
	if lw != 0 {
		goto aV
	}
	bD = base.B2i32(da&16 == 0)
aW:
	lx = m.G1
	if lx == 0 {
		goto aX
	}
	bE = bD
	bF = db
aY:
	lz = m.G1
	if base.B2i32(lz == 0)|base.B2i32(e == 8) != 0 {
		goto aZ
	}
a0:
	fg = bE
	fh = bF
a1:
	lB = m.G1
	if lB == 0 {
		goto a2
	}
	dc = fg
	ap = fh
	aq = bC
a3:
	lD = m.G1
	if lD == 0 {
		goto a4
	}
	aK = dc
a5:
	lE = m.G1
	if base.B2i32(lE == 0)|base.B2i32(e == 9) != 0 {
		goto a6
	}
a7:
	mh = m.G1
	if mh == 0 {
		ai = aK
		G = ap
		H = u
		v = aq
		I = t
		J = W
		K = A
		L = X
		N = Y
		goto b
	}
	de = aK
a8:
	mi = m.G1
	if mi == 0 {
		goto a9
	}
	F = de
	fn = ap
	bJ = u
	aM = aq
	P = t
	Q = W
	R = A
	S = X
	T = Y
ba:
	ml = m.G1
	if ml != 0 {
		goto bb
	}
	bK = base.B2i32(F&256 == 0)
bc:
	mm = m.G1
	if mm == 0 {
		goto bd
	}
	bL = bK
	ag = bJ
be:
	mo = m.G1
	if base.B2i32(mo == 0)|base.B2i32(e == 10) != 0 {
		goto bf
	}
bg:
	mU = m.G1
	if mU == 0 {
		goto bh
	}
	bP = bL
	bQ = aM
bi:
	mV = m.G1
	if mV == 0 {
		goto bj
	}
	bR = bP
bk:
	mW = m.G1
	if mW == 0 {
		goto bl
	}
	aN = F
	aO = bR
bm:
	mX = m.G1
	if base.B2i32(mX == 0)|base.B2i32(e == 11) != 0 {
		goto bn
	}
bo:
	nt = m.G1
	if nt == 0 {
		goto bp
	}
	dn = aN
	fw = aO
bq:
	nu = m.G1
	if nu == 0 {
		goto br
	}
	fz = dn
	fA = bQ
bs:
	do = fz
	dp = fw
	ar = fA
j:
	nv = m.G1
	if nv == 0 {
		goto bt
	}
	aP = do
	aQ = dp
bu:
	nw = m.G1
	if base.B2i32(nw == 0)|base.B2i32(e == 12) != 0 {
		goto bv
	}
bw:
	n2 = m.G1
	if n2 == 0 {
		ai = aP
		G = aQ
		H = ag
		v = ar
		I = P
		J = Q
		K = R
		L = S
		N = T
		goto b
	}
	aR = aP
	bY = aQ
	aS = ag
	bZ = ar
k:
	n3 = m.G1
	if n3 == 0 {
		goto bx
	}
	du = aR
	aT = bY
	b0 = bZ
by:
	n6 = m.G1
	if n6 == 0 {
		goto bz
	}
	aU = du
bA:
	n7 = m.G1
	if base.B2i32(n7 == 0)|base.B2i32(e == 13) != 0 {
		goto bB
	}
bC:
	oF = m.G1
	if oF == 0 {
		fM = aU
		fN = aT
		goto bD
	}
	dw = aU
bE:
	oG = m.G1
	if oG == 0 {
		goto bF
	}
	fK = dw
	fL = aT
bG:
	fM = fK
	fN = fL
bD:
	oH = m.G1
	if oH == 0 {
		goto bH
	}
	b5 = fM
	b6 = fN
	b7 = aS
	dx = b0
bI:
	oK = m.G1
	if base.B2i32(oK == 0)|base.B2i32(e == 14) != 0 {
		goto bJ
	}
bK:
	ai = b5
	G = b6
	H = b7
	v = dx
	I = P
	J = Q
	K = R
	L = S
	N = T
b:
	pg = m.G1
	if pg == 0 {
		goto bL
	}
	cb = ai
bM:
	pi = m.G1
	if pi == 0 {
		goto bN
	}
	cc = cb
bO:
	pj = m.G1
	if base.B2i32(pj == 0)|base.B2i32(e == 15) != 0 {
		goto bP
	}
bQ:
	fX = cc
bR:
	pP = m.G1
	if pP == 0 {
		goto bS
	}
	w = fX
	cg = f
bT:
	pQ = m.G1
	if pQ == 0 {
		goto bU
	}
	U = cg
bV:
	pR = m.G1
	if pR == 0 {
		goto bW
	}
bX:
	pY = m.G1
	if base.B2i32(pY == 0)|base.B2i32(e == 16) != 0 {
		goto bY
	}
bZ:
	p0 = m.G1
	if p0 == 0 {
		aW = d
		aX = U
		aY = v
		goto c
	}
l:
	p1 = m.G1
	if p1 == 0 {
		goto b0
	}
	ch = d
b1:
	p3 = m.G1
	if p3 == 0 {
		goto b2
	}
	ci = ch
b3:
	p5 = m.G1
	if base.B2i32(p5 == 0)|base.B2i32(e == 17) != 0 {
		goto b4
	}
	dH = v
b5:
	p8 = m.G1
	if p8 == 0 {
		goto b6
	}
	f0 = ci
b7:
	f1 = f0
	dI = dH
b8:
	qd = m.G1
	if qd == 0 {
		goto b9
	}
	cj = f1
ca:
	qf = m.G1
	if base.B2i32(qf == 0)|base.B2i32(e == 18) != 0 {
		goto cb
	}
cc:
	aW = cj
	aX = U
	aY = dI
c:
	qh = m.G1
	if qh == 0 {
		goto cd
	}
	ck = w
	dJ = aW
ce:
	qj = m.G1
	if qj == 0 {
		goto cf
	}
	cl = ck
cg:
	qn = m.G1
	if base.B2i32(qn == 0)|base.B2i32(e == 19) != 0 {
		goto ch
	}
	dR = cl
ci:
	q7 = m.G1
	if q7 == 0 {
		gg = dR
		goto cj
	}
	cq = dR
d:
	q8 = m.G1
	if q8 == 0 {
		goto ck
	}
	gf = cq
cl:
	gg = gf
cj:
	ra = m.G1
	if ra == 0 {
		goto cm
	}
e:
	rb = m.G1
	if rb == 0 {
		goto cn
	}
co:
	m.StepsLeft = c
	return
D:
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr - 56
	gs = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(gs)))
	gt = *(*int32)(unsafe.Add(a, uint32(x)))
	gu = *(*int32)(unsafe.Add(a, uint32(x)+8))
	gv = *(*int32)(unsafe.Add(a, uint32(x)+12))
	gw = *(*int32)(unsafe.Add(a, uint32(x)+16))
	gx = *(*int32)(unsafe.Add(a, uint32(x)+20))
	gy = *(*int32)(unsafe.Add(a, uint32(x)+24))
	gz = *(*int32)(unsafe.Add(a, uint32(x)+28))
	gA = *(*int32)(unsafe.Add(a, uint32(x)+32))
	gB = *(*int32)(unsafe.Add(a, uint32(x)+36))
	gC = *(*int32)(unsafe.Add(a, uint32(x)+40))
	gD = *(*int32)(unsafe.Add(a, uint32(x)+44))
	gE = *(*int32)(unsafe.Add(a, uint32(x)+48))
	gF = *(*int32)(unsafe.Add(a, uint32(x)+52))
	gG = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aj = gt
	cs = gG
	ct = gu
	a0 = gv
	cu = gw
	dX = gx
	dY = gy
	dZ = gz
	d0 = gA
	C = gB
	d1 = gC
	aa = gD
	D = gE
	E = gF
	goto E
a:
	rc = m.G2
	rd = *(*int32)(unsafe.Add(a, uint32(rc)))
	*(*int32)(unsafe.Add(a, uint32(rd))) = s
	re = m.G2
	rf = m.G2
	rg = *(*int32)(unsafe.Add(a, uint32(rf)))
	*(*int32)(unsafe.Add(a, uint32(re))) = rg + 4
	rh = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(rh)))
	*(*int32)(unsafe.Add(a, uint32(z))) = g
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+40)) = at
	*(*int32)(unsafe.Add(a, uint32(z)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+48)) = q
	*(*int32)(unsafe.Add(a, uint32(z)+52)) = r
	ri = m.G2
	rj = m.G2
	rk = *(*int32)(unsafe.Add(a, uint32(rj)))
	*(*int32)(unsafe.Add(a, uint32(ri))) = rk + 56
	m.StepsLeft = c
	return
F:
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK - 4
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	e = gN
	goto G
H:
	gP = m.G0
	d2 = gP - 256
	m.G0 = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(aj)+112))
	if d3 != 0 {
		goto cp
	}
	d4 = aj
cq:
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(d4)+241)))
	b = d2
	cv = base.B2i32(gQ != 2)
	goto I
cp:
	d4 = d3
	goto cq
J:
	if cv != 0 {
		goto e
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	gS = *(*int32)(unsafe.Add(a, uint32(d5)))
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(gS)+83)))
	if gT == 0 {
		goto cr
	}
	d6 = 18699784
cs:
	cw = *(*int32)(unsafe.Add(a, uint32(aj)))
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(cw)+83)))
	if gV != 0 {
		goto e
	}
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+68)))
	d7 = 48
	cx = ct + gW*d7 + 8
	d8 = 1
	cy = *(*int32)(unsafe.Add(a, uint32(a0)+88))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+40))
	d9 = cz & d7
	if d9 != 0 {
		a1 = d8
		goto m
	}
	if cz&1024 == 0 {
		goto ct
	}
cu:
	a1 = base.B2i32(cu&3 != 0)
m:
	gY = 256
	*(*uint16)(unsafe.Add(a, uint32(b)+252)) = uint16(gY)
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4294967296000000100
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cw
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(cx)+15)))
	if a1 != 0 {
		goto cv
	}
	ea = 16925380
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cx
	if gZ&4 != 0 {
		goto cx
	}
	eb = 17013876
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = b + 128
	V = cz
	d = cw
	f = cx
	a2 = b + 232
	ak = b + 112
	ab = a1
	y = cy
	as = d9
	at = d6
	goto K
cr:
	gU = *(*int32)(unsafe.Add(a, uint32(d5)+104))
	d6 = gU + cs*20
	goto cs
ct:
	gX = int32(*(*uint16)(unsafe.Add(a, uint32(cy)+24)))
	if gX != 0 {
		a1 = d8
		goto m
	}
	goto cu
cv:
	ea = 16927591
	goto cw
cx:
	eb = 16918108
	goto cy
L:
	ed = 0
	g1 = m.G1
	if g1 == 2 {
		goto cz
	}
	cA = a2
	cB = 16811861
	a4 = ak
	ee = ed
cA:
	ha = m.G1
	if ha == 2 {
		goto cB
	}
	ef = ed
cC:
	hh = m.G1
	if hh == 0 {
		goto cD
	}
	cD = ee
cE:
	hj = m.G1
	eg = 0
	if base.B2i32(hj == eg)|base.B2i32(ef == eg) != 0 {
		goto cF
	}
cG:
	hl = m.G1
	if hl == 0 {
		goto cH
	}
n:
	hv = m.G1
	if hv == 1 {
		g = V
		h = d
		i = f
		j = a2
		k = ak
		l = ab
		n = as
		o = C
		p = aa
		q = D
		r = E
		s = 0
		goto a
	}
	goto M
cz:
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 - 16
	g5 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g6 = *(*int32)(unsafe.Add(a, uint32(a3)))
	g7 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	g8 = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	g9 = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	cA = g6
	cB = g7
	a4 = g8
	ee = g9
	goto cA
cI:
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = 0
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq + 4
	hr = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = cA
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = cB
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = cD
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu + 16
	goto n
cB:
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd - 4
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	ef = hg
	goto cC
cD:
	hi = m.G0
	cC = hi - 16
	m.G0 = cC
	*(*int32)(unsafe.Add(a, uint32(cC)+12)) = a4
	cD = cC
	goto cE
cF:
	m.StepsLeft = c - 1
	Fn1673(m, cA, cB, a4)
	a = m.M
	c = m.StepsLeft
	hk = m.G1
	if hk == 1 {
		goto cI
	}
	goto cG
cH:
	m.G0 = cD + 16
	goto n
N:
	a6 = a2
	goto O
P:
	if a6 != 0 {
		F = V
		fn = a6
		bJ = ak
		aM = ab
		P = as
		Q = C
		R = aa
		S = D
		T = E
		goto ba
	}
	cE = *(*int32)(unsafe.Add(a, uint32(y)+32))
	hy = *(*int32)(unsafe.Add(a, uint32(f)+8))
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(hy)+28)))
	if hz&128 != 0 {
		goto cJ
	}
cK:
	if V&131072 != 0 {
		a7 = 16914481
		goto f
	}
	if V&16384 != 0 {
		a7 = 16914514
		goto f
	}
	if V&67108928 != 0 {
		goto cL
	}
	eh = 16815023
cM:
	a7 = eh
f:
	ei = *(*int32)(unsafe.Add(a, uint32(b)+248))
	ej = ei + 7
	hC = *(*int32)(unsafe.Add(a, uint32(b)+240))
	au = a7
	a8 = cE
	cF = ej
	av = ei
	aw = base.B2i32(uint32(ej) < uint32(hC))
	goto Q
cN:
	hB = base.B2i32(ab == 0)
	if ab == 0 {
		ai = hB
		G = cE
		H = ak
		v = ab
		I = as
		J = C
		K = aa
		L = D
		N = E
		goto b
	}
	a7 = 16914028
	goto f
cJ:
	hA = int32(*(*uint16)(unsafe.Add(a, uint32(cE)+55)))
	if hA&3 == 2 {
		goto cN
	}
	goto cK
cL:
	eh = 16815014
	goto cM
R:
	if aw != 0 {
		cH = cF
		goto W
	}
	ax = b + 232
	goto S
T:
	hF = m.G1
	if hF == 2 {
		goto cO
	}
	ac = ax
	cG = 16988621
	ba = 7
	gh = 0
cP:
	hN = m.G1
	if hN != 0 {
		goto cQ
	}
	dS = base.I64_extend_i32_s(ba)
cR:
	hO = m.G1
	hP = m.G1
	if hP == 2 {
		goto cS
	}
	ek = 0
cT:
	if base.B2i32(hO == 0)|base.B2i32(ek == 0) != 0 {
		goto cU
	}
	ay = ba
cV:
	hY = m.G1
	el = 0
	if base.B2i32(hY == el)&base.B2i32(el < ay) != 0 {
		goto cW
	}
o:
	em = 1
	ib = m.G1
	if ib == em {
		g = au
		h = d
		i = f
		j = a8
		k = ax
		l = av
		n = aw
		o = C
		p = aa
		q = D
		r = E
		s = em
		goto a
	}
	goto U
cO:
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI - 20
	hJ = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(hJ)))
	hK = *(*int32)(unsafe.Add(a, uint32(a9)))
	hL = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	rl = *(*int64)(unsafe.Add(a, uint32(a9)+12))
	hM = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	ac = hK
	cG = hM
	ba = hL
	gh = rl
	goto cP
cX:
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = 0
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 + 4
	h7 = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = ac
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = cG
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = ba
	*(*int64)(unsafe.Add(a, uint32(bb)+12)) = dS
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia + 20
	goto o
cQ:
	dS = gh
	goto cR
cS:
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS - 4
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	ek = hV
	goto cT
cU:
	m.StepsLeft = c - 1
	hW = Fn1678(m, ac, dS)
	a = m.M
	c = m.StepsLeft
	hX = m.G1
	if hX == 1 {
		goto cX
	}
	ay = hW
	goto cV
cW:
	if ay != 0 {
		goto cY
	}
cZ:
	h1 = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = ay + h1
	goto o
cY:
	hZ = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	h0 = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	base.MemoryCopy(m, hZ+h0, cG, ay)
	goto cZ
X:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cH
	ie = *(*int32)(unsafe.Add(a, uint32(b)+236))
	cI = av + ie
	ig = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(cI)+3)) = ig
	en = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(cI))) = en
	eo = en
	ep = cI
	goto Y
Z:
	ii = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ii
	az = b + 232
	bd = b + 32
	goto aa
ab:
	er = 0
	ik = m.G1
	if ik == 2 {
		goto c0
	}
	cJ = az
	cK = au
	bf = bd
	es = er
c1:
	it = m.G1
	if it == 2 {
		goto c2
	}
	et = er
c3:
	iA = m.G1
	if iA == 0 {
		goto c4
	}
	cM = es
c5:
	iC = m.G1
	eu = 0
	if base.B2i32(iC == eu)|base.B2i32(et == eu) != 0 {
		goto c6
	}
c7:
	iE = m.G1
	if iE == 0 {
		goto c8
	}
p:
	iO = m.G1
	if iO == 1 {
		g = au
		h = d
		i = f
		j = az
		k = bd
		l = bc
		n = aw
		o = C
		p = aa
		q = D
		r = E
		s = 2
		goto a
	}
	goto ac
c0:
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in - 16
	io = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(io)))
	ip = *(*int32)(unsafe.Add(a, uint32(be)))
	iq = *(*int32)(unsafe.Add(a, uint32(be)+4))
	ir = *(*int32)(unsafe.Add(a, uint32(be)+8))
	is = *(*int32)(unsafe.Add(a, uint32(be)+12))
	cJ = ip
	cK = iq
	bf = ir
	es = is
	goto c1
c9:
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = 0
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ + 4
	iK = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = cJ
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = cK
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = cM
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN + 16
	goto p
c2:
	iu = m.G2
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = iw - 4
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	et = iz
	goto c3
c4:
	iB = m.G0
	cL = iB - 16
	m.G0 = cL
	*(*int32)(unsafe.Add(a, uint32(cL)+12)) = bf
	cM = cL
	goto c5
c6:
	m.StepsLeft = c - 1
	Fn1673(m, cJ, cK, bf)
	a = m.M
	c = m.StepsLeft
	iD = m.G1
	if iD == 1 {
		goto c9
	}
	goto c7
c8:
	m.G0 = cM + 16
	goto p
ad:
	ev = int32(*(*uint16)(unsafe.Add(a, uint32(y)+46)))
	ew = *(*int32)(unsafe.Add(a, uint32(y)+32))
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(y)+24)))
	if cN == 0 {
		goto da
	}
db:
	ey = *(*int32)(unsafe.Add(a, uint32(b)+248))
	ez = ey + 2
	iR = *(*int32)(unsafe.Add(a, uint32(b)+240))
	cO = ey
	aA = base.B2i32(uint32(ez) < uint32(iR))
	u = ew
	aB = ez
	t = cN
	A = ev
	goto ae
da:
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(y)+40)))
	iQ = base.B2i32(ex&48 == 0)
	if ex&48 == 0 {
		ai = iQ
		G = az
		H = ew
		v = bc
		I = cN
		J = C
		K = ev
		L = D
		N = E
		goto b
	}
	goto db
af:
	if aA != 0 {
		cQ = cO
		goto ak
	}
	aC = b + 232
	goto ag
ah:
	eA = 2
	iU = m.G1
	if iU == eA {
		goto dc
	}
	ad = aC
	cP = 16976910
	bi = eA
	gi = 0
dd:
	i2 = m.G1
	if i2 != 0 {
		goto de
	}
	dT = base.I64_extend_i32_s(bi)
df:
	i3 = m.G1
	i4 = m.G1
	if i4 == 2 {
		goto dg
	}
	eB = 0
dh:
	if base.B2i32(i3 == 0)|base.B2i32(eB == 0) != 0 {
		goto di
	}
	aD = bi
dj:
	jd = m.G1
	eC = 0
	if base.B2i32(jd == eC)&base.B2i32(eC < aD) != 0 {
		goto dk
	}
q:
	jq = m.G1
	if jq == 1 {
		g = aC
		h = d
		i = f
		j = aA
		k = u
		l = aB
		n = t
		o = C
		p = A
		q = D
		r = E
		s = 3
		goto a
	}
	goto ai
dc:
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX - 20
	iY = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(iY)))
	iZ = *(*int32)(unsafe.Add(a, uint32(bh)))
	i0 = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	rm = *(*int64)(unsafe.Add(a, uint32(bh)+12))
	i1 = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	ad = iZ
	cP = i1
	bi = i0
	gi = rm
	goto dd
dl:
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = 0
	jj = m.G2
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = jl + 4
	jm = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = ad
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = cP
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = bi
	*(*int64)(unsafe.Add(a, uint32(bj)+12)) = dT
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp + 20
	goto q
de:
	dT = gi
	goto df
dg:
	i5 = m.G2
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i7 - 4
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	eB = ja
	goto dh
di:
	m.StepsLeft = c - 1
	jb = Fn1678(m, ad, dT)
	a = m.M
	c = m.StepsLeft
	jc = m.G1
	if jc == 1 {
		goto dl
	}
	aD = jb
	goto dj
dk:
	if aD != 0 {
		goto dm
	}
dn:
	jg = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = aD + jg
	goto q
dm:
	je = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	jf = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	base.MemoryCopy(m, je+jf, cP, aD)
	goto dn
al:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aB
	eD = *(*int32)(unsafe.Add(a, uint32(b)+236))
	eE = eD + cQ
	jt = 10272
	*(*uint16)(unsafe.Add(a, uint32(eE))) = uint16(jt)
	eF = eE
	eG = eD
	goto am
an:
	bk = eH
	goto ao
ap:
	if bk != 0 {
		c6 = bk
		c7 = cR
		c8 = aB
		W = C
		X = D
		Y = E
		goto i
	}
	jw = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eI = int32(*(*uint16)(unsafe.Add(a, uint32(jw))))
	switch eI - 65534 {
	case 0:
		cS = 16941015
		goto r
	case 1:
		goto do
	default:
	}
	jx = *(*int32)(unsafe.Add(a, uint32(u)+12))
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+4))
	jz = *(*int32)(unsafe.Add(a, uint32(jy+base.I32_extend16_s(eI)*12)))
	cS = jz
r:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cS
	if A != 0 {
		goto dp
	}
	eJ = 16940553
dq:
	bl = b + 232
	aE = eJ
	aF = b + 16
	goto aq
do:
	cS = 16894864
	goto r
dp:
	eJ = 16962475
	goto dq
ar:
	eK = 0
	jB = m.G1
	if jB == 2 {
		goto dr
	}
	cT = bl
	cU = aE
	bn = aF
	eL = eK
ds:
	jK = m.G1
	if jK == 2 {
		goto dt
	}
	eM = eK
du:
	jR = m.G1
	if jR == 0 {
		goto dv
	}
	cW = eL
dw:
	jT = m.G1
	eN = 0
	if base.B2i32(jT == eN)|base.B2i32(eM == eN) != 0 {
		goto dx
	}
dy:
	jV = m.G1
	if jV == 0 {
		goto dz
	}
s:
	j5 = m.G1
	if j5 == 1 {
		g = bl
		h = d
		i = f
		j = aE
		k = u
		l = aF
		n = t
		o = C
		p = A
		q = D
		r = E
		s = 4
		goto a
	}
	goto as
dr:
	jC = m.G2
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jE - 16
	jF = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(jF)))
	jG = *(*int32)(unsafe.Add(a, uint32(bm)))
	jH = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	jI = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	jJ = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	cT = jG
	cU = jH
	bn = jI
	eL = jJ
	goto ds
dA:
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = 0
	jY = m.G2
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = j0 + 4
	j1 = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = cT
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = cU
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = cW
	j2 = m.G2
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = j4 + 16
	goto s
dt:
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN - 4
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	eM = jQ
	goto du
dv:
	jS = m.G0
	cV = jS - 16
	m.G0 = cV
	*(*int32)(unsafe.Add(a, uint32(cV)+12)) = bn
	cW = cV
	goto dw
dx:
	m.StepsLeft = c - 1
	Fn1673(m, cT, cU, bn)
	a = m.M
	c = m.StepsLeft
	jU = m.G1
	if jU == 1 {
		goto dA
	}
	goto dy
dz:
	m.G0 = cW + 16
	goto s
at:
	j7 = base.B2i32(t == 1)
	if t == 1 {
		c6 = j7
		c7 = aE
		c8 = aF
		W = C
		X = D
		Y = E
		goto i
	}
	eO = 2
	eP = 1
	goto au
aw:
	j9 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eU = int32(*(*uint16)(unsafe.Add(a, uint32(j9+al))))
	switch eU - 65534 {
	case 0:
		cX = 16941015
		goto t
	case 1:
		goto dB
	default:
	}
	ka = *(*int32)(unsafe.Add(a, uint32(u)+12))
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+4))
	kc = *(*int32)(unsafe.Add(a, uint32(kb+base.I32_extend16_s(eU)*12)))
	cX = kc
t:
	eV = *(*int32)(unsafe.Add(a, uint32(b)+248))
	eW = eV + 5
	kd = *(*int32)(unsafe.Add(a, uint32(b)+240))
	bp = cX
	cY = eV
	aG = eW
	an = base.B2i32(uint32(eW) < uint32(kd))
	goto ax
dB:
	cX = 16894864
	goto t
ay:
	if an != 0 {
		c0 = cY
		goto aD
	}
	aH = b + 232
	goto az
aA:
	kg = m.G1
	if kg == 2 {
		goto dC
	}
	ae = aH
	cZ = 16988665
	br = 5
	gj = 0
dD:
	ko = m.G1
	if ko != 0 {
		goto dE
	}
	dU = base.I64_extend_i32_s(br)
dF:
	kp = m.G1
	kq = m.G1
	if kq == 2 {
		goto dG
	}
	eX = 0
dH:
	if base.B2i32(kp == 0)|base.B2i32(eX == 0) != 0 {
		goto dI
	}
	aI = br
dJ:
	kz = m.G1
	eY = 0
	if base.B2i32(kz == eY)&base.B2i32(eY < aI) != 0 {
		goto dK
	}
u:
	kM = m.G1
	if kM == 1 {
		g = al
		h = d
		i = f
		j = bp
		k = u
		l = am
		n = t
		o = aH
		p = A
		q = aG
		r = an
		s = 5
		goto a
	}
	goto aB
dC:
	kh = m.G2
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = kj - 20
	kk = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(kk)))
	kl = *(*int32)(unsafe.Add(a, uint32(bq)))
	km = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	rn = *(*int64)(unsafe.Add(a, uint32(bq)+12))
	kn = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	ae = kl
	cZ = kn
	br = km
	gj = rn
	goto dD
dL:
	kD = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = 0
	kF = m.G2
	kG = m.G2
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	*(*int32)(unsafe.Add(a, uint32(kF))) = kH + 4
	kI = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = ae
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = cZ
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = br
	*(*int64)(unsafe.Add(a, uint32(bs)+12)) = dU
	kJ = m.G2
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = kL + 20
	goto u
dE:
	dU = gj
	goto dF
dG:
	kr = m.G2
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = kt - 4
	ku = m.G2
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	eX = kw
	goto dH
dI:
	m.StepsLeft = c - 1
	kx = Fn1678(m, ae, dU)
	a = m.M
	c = m.StepsLeft
	ky = m.G1
	if ky == 1 {
		goto dL
	}
	aI = kx
	goto dJ
dK:
	if aI != 0 {
		goto dM
	}
dN:
	kC = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = aI + kC
	goto u
dM:
	kA = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	kB = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	base.MemoryCopy(m, kA+kB, cZ, aI)
	goto dN
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aG
	kP = *(*int32)(unsafe.Add(a, uint32(b)+236))
	c1 = kP + c0
	kQ = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	*(*uint8)(unsafe.Add(a, uint32(c1)+4)) = uint8(kQ)
	eZ = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(c1))) = eZ
	e0 = c1
	e1 = eZ
	goto aF
aG:
	*(*int32)(unsafe.Add(a, uint32(b))) = bp
	if uint32(am) < uint32(A) {
		goto dO
	}
	e3 = 16940553
dP:
	bu = b + 232
	aJ = e3
	goto aH
dO:
	e3 = 16962475
	goto dP
aI:
	e4 = 0
	kT = m.G1
	if kT == 2 {
		goto dQ
	}
	c2 = bu
	c3 = aJ
	bw = b
	e5 = e4
dR:
	k2 = m.G1
	if k2 == 2 {
		goto dS
	}
	e6 = e4
dT:
	k9 = m.G1
	if k9 == 0 {
		goto dU
	}
	c5 = e5
dV:
	lb = m.G1
	e7 = 0
	if base.B2i32(lb == e7)|base.B2i32(e6 == e7) != 0 {
		goto dW
	}
dX:
	ld = m.G1
	if ld == 0 {
		goto dY
	}
v:
	ln = m.G1
	if ln == 1 {
		g = al
		h = d
		i = f
		j = bu
		k = u
		l = am
		n = t
		o = aJ
		p = A
		q = bt
		r = an
		s = 6
		goto a
	}
	goto aJ
dQ:
	kU = m.G2
	kV = m.G2
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(kU))) = kW - 16
	kX = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(kX)))
	kY = *(*int32)(unsafe.Add(a, uint32(bv)))
	kZ = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	k0 = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	k1 = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	c2 = kY
	c3 = kZ
	bw = k0
	e5 = k1
	goto dR
dZ:
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = 0
	lg = m.G2
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = li + 4
	lj = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = c2
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = c3
	*(*int32)(unsafe.Add(a, uint32(bx)+8)) = bw
	*(*int32)(unsafe.Add(a, uint32(bx)+12)) = c5
	lk = m.G2
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = lm + 16
	goto v
dS:
	k3 = m.G2
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(k3))) = k5 - 4
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	e6 = k8
	goto dT
dU:
	la = m.G0
	c4 = la - 16
	m.G0 = c4
	*(*int32)(unsafe.Add(a, uint32(c4)+12)) = bw
	c5 = c4
	goto dV
dW:
	m.StepsLeft = c - 1
	Fn1673(m, c2, c3, bw)
	a = m.M
	c = m.StepsLeft
	lc = m.G1
	if lc == 1 {
		goto dZ
	}
	goto dX
dY:
	m.G0 = c5 + 16
	goto v
aK:
	e8 = al + 2
	by = am + 1
	e9 = base.B2i32(t != by)
	if t != by {
		al = e8
		eQ = e9
		am = by
		eR = aJ
		eS = bt
		eT = an
		goto av
	}
	fa = e8
	fb = e9
	fc = by
	goto aL
aM:
	fd = *(*int32)(unsafe.Add(a, uint32(y)+40))
	c9 = fd
	bz = base.B2i32(fd&32 == 0)
	ao = t
	goto aN
aO:
	if bz != 0 {
		da = c9
		db = bz
		bC = ao
		goto aU
	}
	lr = int32(*(*uint16)(unsafe.Add(a, uint32(y)+26)))
	bA = b + 232
	bB = lr
	goto aP
aQ:
	m.StepsLeft = c - 1
	Fn2584(m, bA, u, bB, ao, ao, 16942009)
	a = m.M
	c = m.StepsLeft
	lt = m.G1
	if lt == 1 {
		g = bA
		h = d
		i = f
		j = bB
		k = u
		l = ao
		n = t
		o = W
		p = A
		q = X
		r = Y
		s = 7
		goto a
	}
	goto aR
aS:
	lv = *(*int32)(unsafe.Add(a, uint32(y)+40))
	fe = lv
	ff = 1
	goto aT
aV:
	bD = da
	goto aW
aX:
	if bD != 0 {
		fg = bD
		fh = db
		goto a1
	}
	ly = int32(*(*uint16)(unsafe.Add(a, uint32(y)+28)))
	bE = b + 232
	bF = ly
	goto aY
aZ:
	m.StepsLeft = c - 1
	Fn2584(m, bE, u, bF, t, bC, 16942983)
	a = m.M
	c = m.StepsLeft
	lA = m.G1
	if lA == 1 {
		g = bE
		h = d
		i = f
		j = bF
		k = u
		l = bC
		n = t
		o = W
		p = A
		q = X
		r = Y
		s = 8
		goto a
	}
	goto a0
a2:
	fi = *(*int32)(unsafe.Add(a, uint32(b)+248))
	fj = fi + 1
	lC = *(*int32)(unsafe.Add(a, uint32(b)+240))
	dc = fi
	ap = base.B2i32(uint32(fj) < uint32(lC))
	aq = fj
	goto a3
a4:
	if ap != 0 {
		de = dc
		goto a8
	}
	aK = b + 232
	goto a5
a6:
	lF = m.G1
	if lF == 2 {
		goto d0
	}
	af = aK
	dd = 16976825
	bH = 1
	gk = 0
d1:
	lN = m.G1
	if lN != 0 {
		goto d2
	}
	dV = base.I64_extend_i32_s(bH)
d3:
	lO = m.G1
	lP = m.G1
	if lP == 2 {
		goto d4
	}
	fk = 0
d5:
	if base.B2i32(lO == 0)|base.B2i32(fk == 0) != 0 {
		goto d6
	}
	aL = bH
d7:
	lY = m.G1
	fl = 0
	if base.B2i32(lY == fl)&base.B2i32(fl < aL) != 0 {
		goto d8
	}
w:
	mg = m.G1
	if mg == 1 {
		g = aK
		h = d
		i = f
		j = ap
		k = u
		l = aq
		n = t
		o = W
		p = A
		q = X
		r = Y
		s = 9
		goto a
	}
	goto a7
d0:
	lG = m.G2
	lH = m.G2
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	*(*int32)(unsafe.Add(a, uint32(lG))) = lI - 20
	lJ = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(lJ)))
	lK = *(*int32)(unsafe.Add(a, uint32(bG)))
	lL = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	ro = *(*int64)(unsafe.Add(a, uint32(bG)+12))
	lM = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	af = lK
	dd = lM
	bH = lL
	gk = ro
	goto d1
d9:
	l7 = m.G2
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(l8))) = 0
	l9 = m.G2
	ma = m.G2
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	*(*int32)(unsafe.Add(a, uint32(l9))) = mb + 4
	mc = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = af
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = dd
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = bH
	*(*int64)(unsafe.Add(a, uint32(bI)+12)) = dV
	md = m.G2
	me = m.G2
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	*(*int32)(unsafe.Add(a, uint32(md))) = mf + 20
	goto w
d2:
	dV = gk
	goto d3
d4:
	lQ = m.G2
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = lS - 4
	lT = m.G2
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	fk = lV
	goto d5
d6:
	m.StepsLeft = c - 1
	lW = Fn1678(m, af, dV)
	a = m.M
	c = m.StepsLeft
	lX = m.G1
	if lX == 1 {
		goto d9
	}
	aL = lW
	goto d7
d8:
	if aL != 0 {
		goto ea
	}
eb:
	l6 = *(*int32)(unsafe.Add(a, uint32(af)+16))
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = aL + l6
	goto w
ea:
	lZ = *(*int32)(unsafe.Add(a, uint32(af)+4))
	l5 = *(*int32)(unsafe.Add(a, uint32(af)+16))
	base.MemoryCopy(m, lZ+l5, dd, aL)
	goto eb
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aq
	mj = *(*int32)(unsafe.Add(a, uint32(b)+236))
	fm = mj + de
	mk = 41
	*(*uint8)(unsafe.Add(a, uint32(fm))) = uint8(mk)
	ai = fm
	G = ap
	H = u
	v = aq
	I = t
	J = W
	K = A
	L = X
	N = Y
	goto b
bb:
	bK = fn
	goto bc
bd:
	if bK != 0 {
		aR = F
		bY = bK
		aS = bJ
		bZ = aM
		goto k
	}
	mn = base.B2i32(F&15 == 0)
	if F&15 == 0 {
		aR = F
		bY = mn
		aS = bJ
		bZ = aM
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 16894864
	bL = b + 232
	ag = b + 96
	goto be
bf:
	fo = 0
	mp = m.G1
	if mp == 2 {
		goto ec
	}
	df = bL
	dg = 16812383
	bN = ag
	fp = fo
ed:
	my = m.G1
	if my == 2 {
		goto ee
	}
	fq = fo
ef:
	mF = m.G1
	if mF == 0 {
		goto eg
	}
	di = fp
eh:
	mH = m.G1
	fr = 0
	if base.B2i32(mH == fr)|base.B2i32(fq == fr) != 0 {
		goto ei
	}
ej:
	mJ = m.G1
	if mJ == 0 {
		goto ek
	}
x:
	mT = m.G1
	if mT == 1 {
		g = F
		h = d
		i = f
		j = bL
		k = ag
		l = aM
		n = P
		o = Q
		p = R
		q = S
		r = T
		s = 10
		goto a
	}
	goto bg
ec:
	mq = m.G2
	mr = m.G2
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	*(*int32)(unsafe.Add(a, uint32(mq))) = ms - 16
	mt = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(mt)))
	mu = *(*int32)(unsafe.Add(a, uint32(bM)))
	mv = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	mw = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	mx = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	df = mu
	dg = mv
	bN = mw
	fp = mx
	goto ed
el:
	mK = m.G2
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	*(*int32)(unsafe.Add(a, uint32(mL))) = 0
	mM = m.G2
	mN = m.G2
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	*(*int32)(unsafe.Add(a, uint32(mM))) = mO + 4
	mP = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(mP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = df
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = dg
	*(*int32)(unsafe.Add(a, uint32(bO)+8)) = bN
	*(*int32)(unsafe.Add(a, uint32(bO)+12)) = di
	mQ = m.G2
	mR = m.G2
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	*(*int32)(unsafe.Add(a, uint32(mQ))) = mS + 16
	goto x
ee:
	mz = m.G2
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	*(*int32)(unsafe.Add(a, uint32(mz))) = mB - 4
	mC = m.G2
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	fq = mE
	goto ef
eg:
	mG = m.G0
	dh = mG - 16
	m.G0 = dh
	*(*int32)(unsafe.Add(a, uint32(dh)+12)) = bN
	di = dh
	goto eh
ei:
	m.StepsLeft = c - 1
	Fn1673(m, df, dg, bN)
	a = m.M
	c = m.StepsLeft
	mI = m.G1
	if mI == 1 {
		goto el
	}
	goto ej
ek:
	m.G0 = di + 16
	goto x
bh:
	bP = F & 5
	bQ = 61
	goto bi
bj:
	if bP != 0 {
		do = F
		dp = bP
		ar = bQ
		goto j
	}
	bR = base.B2i32(P != 48)
	goto bk
bl:
	if bR != 0 {
		dn = F
		fw = bR
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 16894864
	aN = b + 232
	aO = b + 80
	goto bm
bn:
	fs = 0
	mY = m.G1
	if mY == 2 {
		goto em
	}
	dj = aN
	dk = 16815137
	bT = aO
	ft = fs
en:
	m7 = m.G1
	if m7 == 2 {
		goto eo
	}
	fu = fs
ep:
	ne = m.G1
	if ne == 0 {
		goto eq
	}
	dm = ft
er:
	ng = m.G1
	fv = 0
	if base.B2i32(ng == fv)|base.B2i32(fu == fv) != 0 {
		goto es
	}
et:
	ni = m.G1
	if ni == 0 {
		goto eu
	}
y:
	ns = m.G1
	if ns == 1 {
		g = aN
		h = d
		i = f
		j = aO
		k = ag
		l = bQ
		n = P
		o = Q
		p = R
		q = S
		r = T
		s = 11
		goto a
	}
	goto bo
em:
	mZ = m.G2
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = m1 - 16
	m2 = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(m2)))
	m3 = *(*int32)(unsafe.Add(a, uint32(bS)))
	m4 = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	m5 = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	m6 = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	dj = m3
	dk = m4
	bT = m5
	ft = m6
	goto en
ev:
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(nk))) = 0
	nl = m.G2
	nm = m.G2
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	*(*int32)(unsafe.Add(a, uint32(nl))) = nn + 4
	no = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = dj
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = dk
	*(*int32)(unsafe.Add(a, uint32(bU)+8)) = bT
	*(*int32)(unsafe.Add(a, uint32(bU)+12)) = dm
	np = m.G2
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(np))) = nr + 16
	goto y
eo:
	m8 = m.G2
	m9 = m.G2
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	*(*int32)(unsafe.Add(a, uint32(m8))) = na - 4
	nb = m.G2
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	fu = nd
	goto ep
eq:
	nf = m.G0
	dl = nf - 16
	m.G0 = dl
	*(*int32)(unsafe.Add(a, uint32(dl)+12)) = bT
	dm = dl
	goto er
es:
	m.StepsLeft = c - 1
	Fn1673(m, dj, dk, bT)
	a = m.M
	c = m.StepsLeft
	nh = m.G1
	if nh == 1 {
		goto ev
	}
	goto et
eu:
	m.G0 = dm + 16
	goto y
bp:
	do = aN
	dp = aO
	ar = 60
	goto j
br:
	fx = dn & 32
	if fx != 0 {
		goto ew
	}
	fy = 60
ex:
	fz = fx
	fA = fy
	goto bs
ew:
	fy = 62
	goto ex
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	aP = b + 232
	aQ = b - -64
	goto bu
bv:
	fB = 0
	nx = m.G1
	if nx == 2 {
		goto ey
	}
	dq = aP
	dr = 16971387
	bW = aQ
	fC = fB
ez:
	nG = m.G1
	if nG == 2 {
		goto eA
	}
	fD = fB
eB:
	nN = m.G1
	if nN == 0 {
		goto eC
	}
	dt = fC
eD:
	nP = m.G1
	fE = 0
	if base.B2i32(nP == fE)|base.B2i32(fD == fE) != 0 {
		goto eE
	}
eF:
	nR = m.G1
	if nR == 0 {
		goto eG
	}
z:
	n1 = m.G1
	if n1 == 1 {
		g = aP
		h = d
		i = f
		j = aQ
		k = ag
		l = ar
		n = P
		o = Q
		p = R
		q = S
		r = T
		s = 12
		goto a
	}
	goto bw
ey:
	ny = m.G2
	nz = m.G2
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	*(*int32)(unsafe.Add(a, uint32(ny))) = nA - 16
	nB = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(nB)))
	nC = *(*int32)(unsafe.Add(a, uint32(bV)))
	nD = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	nE = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	nF = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	dq = nC
	dr = nD
	bW = nE
	fC = nF
	goto ez
eH:
	nS = m.G2
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	*(*int32)(unsafe.Add(a, uint32(nT))) = 0
	nU = m.G2
	nV = m.G2
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	*(*int32)(unsafe.Add(a, uint32(nU))) = nW + 4
	nX = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(nX)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = dq
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = dr
	*(*int32)(unsafe.Add(a, uint32(bX)+8)) = bW
	*(*int32)(unsafe.Add(a, uint32(bX)+12)) = dt
	nY = m.G2
	nZ = m.G2
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	*(*int32)(unsafe.Add(a, uint32(nY))) = n0 + 16
	goto z
eA:
	nH = m.G2
	nI = m.G2
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	*(*int32)(unsafe.Add(a, uint32(nH))) = nJ - 4
	nK = m.G2
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	fD = nM
	goto eB
eC:
	nO = m.G0
	ds = nO - 16
	m.G0 = ds
	*(*int32)(unsafe.Add(a, uint32(ds)+12)) = bW
	dt = ds
	goto eD
eE:
	m.StepsLeft = c - 1
	Fn1673(m, dq, dr, bW)
	a = m.M
	c = m.StepsLeft
	nQ = m.G1
	if nQ == 1 {
		goto eH
	}
	goto eF
eG:
	m.G0 = dt + 16
	goto z
bx:
	n4 = base.B2i32(aR&1024 == 0)
	if aR&1024 == 0 {
		ai = n4
		G = bY
		H = aS
		v = bZ
		I = P
		J = Q
		K = R
		L = S
		N = T
		goto b
	}
	fF = *(*int32)(unsafe.Add(a, uint32(b)+248))
	fG = fF + 21
	n5 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	du = fF
	aT = base.B2i32(uint32(fG) < uint32(n5))
	b0 = fG
	goto by
bz:
	if aT != 0 {
		dw = du
		goto bE
	}
	aU = b + 232
	goto bA
bB:
	n8 = m.G1
	if n8 == 2 {
		goto eI
	}
	ah = aU
	dv = 16988250
	b2 = 21
	gl = 0
eJ:
	og = m.G1
	if og != 0 {
		goto eK
	}
	dW = base.I64_extend_i32_s(b2)
eL:
	oh = m.G1
	oi = m.G1
	if oi == 2 {
		goto eM
	}
	fH = 0
eN:
	if base.B2i32(oh == 0)|base.B2i32(fH == 0) != 0 {
		goto eO
	}
	aV = b2
eP:
	or = m.G1
	fI = 0
	if base.B2i32(or == fI)&base.B2i32(fI < aV) != 0 {
		goto eQ
	}
A:
	oE = m.G1
	if oE == 1 {
		g = aU
		h = d
		i = f
		j = aT
		k = aS
		l = b0
		n = P
		o = Q
		p = R
		q = S
		r = T
		s = 13
		goto a
	}
	goto bC
eI:
	n9 = m.G2
	oa = m.G2
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	*(*int32)(unsafe.Add(a, uint32(n9))) = ob - 20
	oc = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(oc)))
	od = *(*int32)(unsafe.Add(a, uint32(b1)))
	oe = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	rp = *(*int64)(unsafe.Add(a, uint32(b1)+12))
	of = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	ah = od
	dv = of
	b2 = oe
	gl = rp
	goto eJ
eR:
	ov = m.G2
	ow = *(*int32)(unsafe.Add(a, uint32(ov)))
	*(*int32)(unsafe.Add(a, uint32(ow))) = 0
	ox = m.G2
	oy = m.G2
	oz = *(*int32)(unsafe.Add(a, uint32(oy)))
	*(*int32)(unsafe.Add(a, uint32(ox))) = oz + 4
	oA = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(oA)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = ah
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = dv
	*(*int32)(unsafe.Add(a, uint32(b3)+8)) = b2
	*(*int64)(unsafe.Add(a, uint32(b3)+12)) = dW
	oB = m.G2
	oC = m.G2
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	*(*int32)(unsafe.Add(a, uint32(oB))) = oD + 20
	goto A
eK:
	dW = gl
	goto eL
eM:
	oj = m.G2
	ok = m.G2
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	*(*int32)(unsafe.Add(a, uint32(oj))) = ol - 4
	om = m.G2
	on = *(*int32)(unsafe.Add(a, uint32(om)))
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	fH = oo
	goto eN
eO:
	m.StepsLeft = c - 1
	op = Fn1678(m, ah, dW)
	a = m.M
	c = m.StepsLeft
	oq = m.G1
	if oq == 1 {
		goto eR
	}
	aV = op
	goto eP
eQ:
	if aV != 0 {
		goto eS
	}
eT:
	ou = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = aV + ou
	goto A
eS:
	os = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ot = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	base.MemoryCopy(m, os+ot, dv, aV)
	goto eT
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b0
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+236))
	b4 = fJ + dw
	rq = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(b4)+13)) = rq
	rr = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(b4)+8)) = rr
	rs = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(b4))) = rs
	fK = b4
	fL = fJ
	goto bG
bH:
	oI = int32(*(*uint8)(unsafe.Add(a, uint32(y)+28)))
	fO = *(*int32)(unsafe.Add(a, uint32(y)+24))
	oJ = *(*int32)(unsafe.Add(a, uint32(y)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = oJ
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fO
	if oI&4 != 0 {
		goto eU
	}
	fP = 16812001
eV:
	b5 = fP
	b6 = b + 232
	b7 = b + 48
	dx = fO
	goto bI
eU:
	fP = 16811912
	goto eV
bJ:
	fQ = 0
	oL = m.G1
	if oL == 2 {
		goto eW
	}
	dy = b6
	dz = b5
	b9 = b7
	fR = fQ
eX:
	oU = m.G1
	if oU == 2 {
		goto eY
	}
	fS = fQ
eZ:
	o1 = m.G1
	if o1 == 0 {
		goto e0
	}
	dB = fR
e1:
	o3 = m.G1
	fT = 0
	if base.B2i32(o3 == fT)|base.B2i32(fS == fT) != 0 {
		goto e2
	}
e3:
	o5 = m.G1
	if o5 == 0 {
		goto e4
	}
B:
	pf = m.G1
	if pf == 1 {
		g = b5
		h = d
		i = f
		j = b6
		k = b7
		l = dx
		n = P
		o = Q
		p = R
		q = S
		r = T
		s = 14
		goto a
	}
	goto bK
eW:
	oM = m.G2
	oN = m.G2
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	*(*int32)(unsafe.Add(a, uint32(oM))) = oO - 16
	oP = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(oP)))
	oQ = *(*int32)(unsafe.Add(a, uint32(b8)))
	oR = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	oS = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	oT = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	dy = oQ
	dz = oR
	b9 = oS
	fR = oT
	goto eX
e5:
	o6 = m.G2
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	*(*int32)(unsafe.Add(a, uint32(o7))) = 0
	o8 = m.G2
	o9 = m.G2
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	*(*int32)(unsafe.Add(a, uint32(o8))) = pa + 4
	pb = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(pb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = dy
	*(*int32)(unsafe.Add(a, uint32(ca)+4)) = dz
	*(*int32)(unsafe.Add(a, uint32(ca)+8)) = b9
	*(*int32)(unsafe.Add(a, uint32(ca)+12)) = dB
	pc = m.G2
	pd = m.G2
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	*(*int32)(unsafe.Add(a, uint32(pc))) = pe + 16
	goto B
eY:
	oV = m.G2
	oW = m.G2
	oX = *(*int32)(unsafe.Add(a, uint32(oW)))
	*(*int32)(unsafe.Add(a, uint32(oV))) = oX - 4
	oY = m.G2
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)))
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	fS = o0
	goto eZ
e0:
	o2 = m.G0
	dA = o2 - 16
	m.G0 = dA
	*(*int32)(unsafe.Add(a, uint32(dA)+12)) = b9
	dB = dA
	goto e1
e2:
	m.StepsLeft = c - 1
	Fn1673(m, dy, dz, b9)
	a = m.M
	c = m.StepsLeft
	o4 = m.G1
	if o4 == 1 {
		goto e5
	}
	goto e3
e4:
	m.G0 = dB + 16
	goto B
bL:
	ph = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	cb = base.B2i32(ph&8 == 0)
	goto bM
bN:
	if cb != 0 {
		fX = cb
		goto bR
	}
	cc = b + 232
	goto bO
bP:
	dC = 0
	pk = m.G1
	if pk == 2 {
		goto e6
	}
	dD = cc
	dE = 16924436
	ce = dC
	fU = dC
e7:
	pt = m.G1
	if pt == 2 {
		goto e8
	}
	fV = dC
e9:
	pA = m.G1
	if pA == 0 {
		goto fa
	}
	dG = fU
fb:
	pC = m.G1
	fW = 0
	if base.B2i32(pC == fW)|base.B2i32(fV == fW) != 0 {
		goto fc
	}
fd:
	pE = m.G1
	if pE == 0 {
		goto fe
	}
C:
	pO = m.G1
	if pO == 1 {
		g = cc
		h = d
		i = f
		j = G
		k = H
		l = v
		n = I
		o = J
		p = K
		q = L
		r = N
		s = 15
		goto a
	}
	goto bQ
e6:
	pl = m.G2
	pm = m.G2
	pn = *(*int32)(unsafe.Add(a, uint32(pm)))
	*(*int32)(unsafe.Add(a, uint32(pl))) = pn - 16
	po = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(po)))
	pp = *(*int32)(unsafe.Add(a, uint32(cd)))
	pq = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	pr = *(*int32)(unsafe.Add(a, uint32(cd)+8))
	ps = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	dD = pp
	dE = pq
	ce = pr
	fU = ps
	goto e7
ff:
	pF = m.G2
	pG = *(*int32)(unsafe.Add(a, uint32(pF)))
	*(*int32)(unsafe.Add(a, uint32(pG))) = 0
	pH = m.G2
	pI = m.G2
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)))
	*(*int32)(unsafe.Add(a, uint32(pH))) = pJ + 4
	pK = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(pK)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = dD
	*(*int32)(unsafe.Add(a, uint32(cf)+4)) = dE
	*(*int32)(unsafe.Add(a, uint32(cf)+8)) = ce
	*(*int32)(unsafe.Add(a, uint32(cf)+12)) = dG
	pL = m.G2
	pM = m.G2
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	*(*int32)(unsafe.Add(a, uint32(pL))) = pN + 16
	goto C
e8:
	pu = m.G2
	pv = m.G2
	pw = *(*int32)(unsafe.Add(a, uint32(pv)))
	*(*int32)(unsafe.Add(a, uint32(pu))) = pw - 4
	px = m.G2
	py = *(*int32)(unsafe.Add(a, uint32(px)))
	pz = *(*int32)(unsafe.Add(a, uint32(py)))
	fV = pz
	goto e9
fa:
	pB = m.G0
	dF = pB - 16
	m.G0 = dF
	*(*int32)(unsafe.Add(a, uint32(dF)+12)) = ce
	dG = dF
	goto fb
fc:
	m.StepsLeft = c - 1
	Fn1673(m, dD, dE, ce)
	a = m.M
	c = m.StepsLeft
	pD = m.G1
	if pD == 1 {
		goto ff
	}
	goto fd
fe:
	m.G0 = dG + 16
	goto C
bS:
	fY = *(*int32)(unsafe.Add(a, uint32(at)+16))
	w = fY
	cg = base.B2i32(fY == 0)
	goto bT
bU:
	if cg != 0 {
		aW = d
		aX = cg
		aY = v
		goto c
	}
	U = base.B2i32(d == 0)
	goto bV
bW:
	if U != 0 {
		goto l
	}
	pS = *(*int32)(unsafe.Add(a, uint32(d)+380))
	if uint32(pS) <= uint32(w) {
		goto fg
	}
	pT = *(*int32)(unsafe.Add(a, uint32(d)+372))
	if uint32(pT) <= uint32(w) {
		goto fh
	}
	pV = *(*int32)(unsafe.Add(a, uint32(d)+376))
	if !(uint32(w) < uint32(pV)) {
		pW = *(*int32)(unsafe.Add(a, uint32(d)+360))
		*(*int32)(unsafe.Add(a, uint32(w))) = pW
		*(*int32)(unsafe.Add(a, uint32(d)+360)) = w
		aW = d
		aX = U
		aY = v
		goto c
	}
fg:
	pX = *(*int32)(unsafe.Add(a, uint32(d)+552))
	if pX == 0 {
		goto l
	}
	goto bX
fh:
	pU = *(*int32)(unsafe.Add(a, uint32(d)+368))
	*(*int32)(unsafe.Add(a, uint32(w))) = pU
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = w
	aW = d
	aX = U
	aY = v
	goto c
bY:
	m.StepsLeft = c - 1
	Fn1663(m, d, w)
	a = m.M
	c = m.StepsLeft
	pZ = m.G1
	if pZ == 1 {
		g = w
		h = d
		i = U
		j = G
		k = H
		l = v
		n = I
		o = J
		p = K
		q = L
		r = N
		s = 16
		goto a
	}
	goto bZ
b0:
	p2 = *(*int32)(unsafe.Add(a, _consts[12]))
	ch = base.B2i32(p2 == 0)
	goto b1
b2:
	if ch != 0 {
		f1 = ch
		dI = v
		goto b8
	}
	p4 = *(*int32)(unsafe.Add(a, _consts[13]))
	ci = p4
	goto b3
b4:
	m.StepsLeft = c - 1
	p6 = m.T0[ci].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	c = m.StepsLeft
	p7 = m.G1
	if p7 == 1 {
		g = w
		h = ci
		i = U
		j = G
		k = H
		l = v
		n = I
		o = J
		p = K
		q = L
		r = N
		s = 17
		goto a
	}
	dH = p6
	goto b5
b6:
	p9 = 18699368
	qa = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = qa - dH
	qb = 18699404
	qc = *(*int32)(unsafe.Add(a, _consts[15]))
	fZ = qc - 1
	*(*int32)(unsafe.Add(a, _consts[15])) = fZ
	f0 = fZ
	goto b7
b9:
	qe = *(*int32)(unsafe.Add(a, _consts[16]))
	cj = qe
	goto ca
cb:
	m.StepsLeft = c - 1
	m.T0[cj].(func(*base.Module, int32))(m, w)
	a = m.M
	c = m.StepsLeft
	qg = m.G1
	if qg == 1 {
		g = w
		h = cj
		i = U
		j = G
		k = H
		l = dI
		n = I
		o = J
		p = K
		q = L
		r = N
		s = 18
		goto a
	}
	goto cc
cd:
	qi = 249
	*(*uint8)(unsafe.Add(a, uint32(at)+1)) = uint8(qi)
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	ck = f2
	dJ = base.B2i32(f2 == 0)
	goto ce
cf:
	if dJ != 0 {
		cq = ck
		goto d
	}
	qk = *(*int32)(unsafe.Add(a, uint32(b)+248))
	dK = 0
	*(*uint8)(unsafe.Add(a, uint32(qk+ck))) = uint8(dK)
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	ql = base.B2i32(f3 == dK)
	if f3 == dK {
		cq = ql
		goto d
	}
	qm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+253)))
	f4 = qm & 4
	if f4 != 0 {
		cq = f4
		goto d
	}
	cl = b + 232
	goto cg
ch:
	dL = 0
	qo = m.G1
	if qo == 2 {
		goto fi
	}
	B = cl
	f5 = dL
	f6 = dL
	gm = 0
fj:
	qw = m.G1
	if qw == 2 {
		goto fk
	}
	cn = dL
fl:
	qD = m.G1
	if qD == 0 {
		goto fm
	}
	aZ = f5
	co = f6
	cr = gm
fn:
	qE = m.G1
	if co != 0 {
		goto fo
	}
	f8 = 1
fp:
	if f8 != 0 {
		goto fq
	}
	dN = aZ
fr:
	qJ = m.G1
	if base.B2i32(qJ == 0)|base.B2i32(cn == 1) != 0 {
		goto fs
	}
	gb = dN
ft:
	Z = gb
fu:
	qM = m.G1
	qN = m.G1
	if qN != 0 {
		goto fv
	}
	if Z != 0 {
		goto fw
	}
	qS = 7
	*(*uint8)(unsafe.Add(a, uint32(B)+20)) = uint8(qS)
	qT = *(*int32)(unsafe.Add(a, uint32(B)+12))
	gd = base.B2i32(qT == 0)
fx:
	if gd != 0 {
		goto fy
	}
	ge = 1
fz:
	if ge != 0 {
		goto fA
	}
fB:
	qW = m.G1
	if qW == 0 {
		goto fC
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	q6 = m.G1
	if q6 == 1 {
		g = cl
		h = dJ
		i = aX
		j = G
		k = H
		l = aY
		n = I
		o = J
		p = K
		q = L
		r = N
		s = 19
		goto a
	}
	dR = dQ
	goto ci
fi:
	qp = m.G2
	qq = m.G2
	qr = *(*int32)(unsafe.Add(a, uint32(qq)))
	*(*int32)(unsafe.Add(a, uint32(qp))) = qr - 20
	qs = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(qs)))
	qt = *(*int32)(unsafe.Add(a, uint32(cm)))
	qu = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	rt = *(*int64)(unsafe.Add(a, uint32(cm)+12))
	qv = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	B = qt
	f5 = qv
	f6 = qu
	gm = rt
	goto fj
h:
	qX = m.G2
	qY = *(*int32)(unsafe.Add(a, uint32(qX)))
	*(*int32)(unsafe.Add(a, uint32(qY))) = dP
	qZ = m.G2
	q0 = m.G2
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)))
	*(*int32)(unsafe.Add(a, uint32(qZ))) = q1 + 4
	q2 = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(q2)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = B
	*(*int32)(unsafe.Add(a, uint32(cp)+4)) = dO
	*(*int32)(unsafe.Add(a, uint32(cp)+8)) = co
	*(*int64)(unsafe.Add(a, uint32(cp)+12)) = cr
	q3 = m.G2
	q4 = m.G2
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)))
	*(*int32)(unsafe.Add(a, uint32(q3))) = q5 + 20
	dQ = 0
	goto g
fk:
	qx = m.G2
	qy = m.G2
	qz = *(*int32)(unsafe.Add(a, uint32(qy)))
	*(*int32)(unsafe.Add(a, uint32(qx))) = qz - 4
	qA = m.G2
	qB = *(*int32)(unsafe.Add(a, uint32(qA)))
	qC = *(*int32)(unsafe.Add(a, uint32(qB)))
	cn = qC
	goto fl
fm:
	f7 = *(*int32)(unsafe.Add(a, uint32(B)))
	ru = int64(*(*uint32)(unsafe.Add(a, uint32(B)+16)))
	aZ = f7
	co = base.B2i32(f7 == 0)
	cr = ru + 1
	goto fn
fo:
	f8 = qE
	goto fp
fq:
	qF = m.G1
	f9 = 0
	if base.B2i32(qF == f9)|base.B2i32(cn == f9) != 0 {
		goto fD
	}
	dM = aZ
fE:
	qI = m.G1
	if qI == 0 {
		Z = dM
		goto fu
	}
	dN = dM
	goto fr
fD:
	m.StepsLeft = c - 1
	qG = Fn1684(m, aZ, cr)
	a = m.M
	c = m.StepsLeft
	qH = m.G1
	if qH == 1 {
		dO = aZ
		dP = 0
		goto h
	}
	dM = qG
	goto fE
fs:
	m.StepsLeft = c - 1
	qK = Fn1669(m, cr)
	a = m.M
	c = m.StepsLeft
	ga = 1
	qL = m.G1
	if qL == ga {
		dO = dN
		dP = ga
		goto h
	}
	gb = qK
	goto ft
fv:
	gd = co
	goto fx
fw:
	qO = *(*int32)(unsafe.Add(a, uint32(B)+16))
	gc = qO + 1
	if gc != 0 {
		goto fF
	}
fG:
	qQ = int32(*(*uint8)(unsafe.Add(a, uint32(B)+21)))
	qR = qQ | 4
	*(*uint8)(unsafe.Add(a, uint32(B)+21)) = uint8(qR)
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = Z
	dQ = Z
	goto g
fF:
	qP = *(*int32)(unsafe.Add(a, uint32(B)+4))
	base.MemoryCopy(m, Z, qP, gc)
	goto fG
fy:
	ge = qM
	goto fz
fA:
	qU = m.G1
	if base.B2i32(qU == 0)|base.B2i32(cn == 2) != 0 {
		goto fH
	}
fI:
	goto fB
fH:
	m.StepsLeft = c - 1
	Fn1680(m, B)
	a = m.M
	c = m.StepsLeft
	qV = m.G1
	if qV == 1 {
		dO = Z
		dP = 2
		goto h
	}
	goto fI
fC:
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = Z
	dQ = Z
	goto g
ck:
	q9 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	gf = q9
	goto cl
cm:
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = gg
	goto e
cn:
	m.G0 = b + 256
	goto co
}
func Fn3389(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, g8, g9, ha, hb, hc, F, hd, he, hf, hg, hh, hi, hj, hk, hl int32
	var hm, hn, ho, hp, g, d, P, S, dJ, dK, bV, dL, aY, x, aZ, a0 int32
	var y, hq, hr, hs, ht, hu, hv, hw, f, hx, dM, dN, bW, at, w, hy int32
	var dO, dP, hz, hA, c, hB, hC, bX, hD, a1, u, hE, bY, dQ, bZ, a2 int32
	var hF, hG, hH, hI, hJ, hK, hL, hM, a3, hN, hO, hP, hQ, hR, hS, hT int32
	var hU, dR, hV, hW, dS, hX, hY, hZ, h0, h1, h2, dT, h3, h4, h5, h6 int32
	var h7, dU, dV, h8, b0, h9, b1, dW, ia, ib, ic, id, ie, dX, a4, J int32
	var z, A, ig, ih, ii, b2, ij, ik, il, im, a5, in, io, ip, dY, iq int32
	var dZ, ir, is, it, d0, iu, b3, a6, iv, d1, au, a7, iw, d2, ix, a8 int32
	var iy, iz, iA, iB, iC, b4, iD, iE, iF, X, b5, b6, iG, iH, iI, iJ int32
	var iK, iL, iM, b7, iN, d3, iO, iP, Y, iQ, b8, iR, b9, d4, d5, d6 int32
	var d7, d8, d9, ea, eb, a9, ec, iS, ca, iT, iU, ed, iV, iW, ee, ef int32
	var eg, eh, iX, iY, iZ, i0, i1, i2, cb, i3, i4, i5, ei, i6, ej, ba int32
	var i7, ek, am, i8, i9, bb, ja, cc, jb, jc, jd, je, jf, cd, jg, jh int32
	var ji, Z, ce, cf, jj, jk, jl, jm, jn, jo, jp, cg, jq, el, jr, js int32
	var aa, jt, ch, ju, ci, em, en, eo, ep, eq, er, es, et, bc, eu, jv int32
	var cj, jw, jx, ev, jy, jz, ew, ex, ey, ez, jA, jB, jC, jD, jE, jF int32
	var ck, jG, jH, jI, eA, jJ, bd, jK, be, jL, jM, eB, eC, jN, jO, jP int32
	var eD, av, aw, jQ, eE, jR, jS, jT, L, jU, jV, N, bf, jW, cl, cm int32
	var jX, jY, cn, jZ, co, j0, eF, cp, j1, cq, eG, cr, eH, j2, bg, j3 int32
	var cs, j4, j5, eI, ax, j6, j7, j8, eJ, eK, eL, eM, j9, eN, eO, ct int32
	var cu, cv, ka, ay, kb, kc, kd, ke, kf, az, kg, kh, ki, kj, kk, cw int32
	var aA, eP, eQ, eR, kl, km, kn, ko, kp, kq, kr, bh, ks, kt, eS, ku int32
	var ab, cx, kv, aB, kw, cy, eT, kx, cz, cA, bi, eU, ky, bj, aC, kz int32
	var eV, kA, kB, cB, kC, bk, eW, kD, bl, kE, kF, eX, kG, eY, eZ, kH int32
	var kI, kJ, kK, kL, kM, cC, cD, cE, kN, kO, kP, kQ, kR, kS, aD, kT int32
	var kU, kV, kW, e0, e1, aE, kX, kY, kZ, cF, T, k0, e2, k1, k2, bm int32
	var k3, cG, k4, k5, k6, k7, k8, cH, k9, la, lb, ac, cI, cJ, lc, ld int32
	var le, lf, lg, lh, li, cK, lj, e3, lk, ll, ad, lm, cL, ln, cM, e4 int32
	var e5, e6, e7, e8, e9, fa, fb, bn, fc, lo, cN, lp, lq, fd, lr, ls int32
	var fe, ff, fg, fh, lt, lu, lv, lw, lx, ly, cO, lz, lA, lB, fi, lC int32
	var bo, lD, bp, lE, lF, cP, fj, lG, fk, fl, fm, fn, an, cQ, lH, fo int32
	var ao, aF, lI, fp, lJ, lK, lL, cR, lM, bq, lN, lO, fq, br, lP, lQ int32
	var lR, lS, lT, bs, lU, lV, lW, lX, U, cS, cT, cU, lY, lZ, l4, l5 int32
	var l6, l7, l8, bt, l9, fr, fs, ma, mb, ae, mc, ft, md, fu, me, fv int32
	var cV, af, mf, mg, fw, mh, fx, mi, cW, mj, cX, fy, fz, fA, fB, fC int32
	var fD, fE, fF, bu, fG, cY, mk, fH, ml, mm, fI, mn, mo, cZ, c0, c1 int32
	var c2, c3, mp, mq, mr, ms, mt, mu, bv, mv, mw, mx, fJ, my, fK, O int32
	var mz, mA, c4, c5, mB, mC, bw, bx, mD, c6, by, aG, mE, c7, c8, mF int32
	var mG, c9, mH, mI, mJ, fL, mK, mL, da, fM, mM, ap, fN, mN, mO, fO int32
	var fP, mP, fQ, fR, fS, C, D, E, fT, fU, B, bz, bA, aH, V, mQ int32
	var fV, e, bB, mR, fW, mS, fX, fY, aI, Q, bC, mT, mU, aJ, ag, mV int32
	var mW, mX, bD, mY, mZ, aK, m0, m1, m2, bE, bF, m3, m4, m5, m6, m7 int32
	var m8, fZ, m9, na, bG, aL, nb, nc, nd, ne, nf, ng, nh, db, f0, ni int32
	var nj, f1, f2, dc, nk, f3, nl, nm, nn, f4, f5, no, f6, np, f7, nq int32
	var nr, ns, nt, nu, nv, f8, nw, nx, ny, nz, aM, aN, aq, nA, f9, nB int32
	var nC, v, nD, nE, dd, nF, de, df, nG, nH, nI, nJ, nK, nL, nM, nN int32
	var bH, nO, nP, nQ, nR, nS, nT, nU, nV, ga, nW, nX, gb, nY, nZ, n0 int32
	var n1, n2, n3, gc, n4, n5, n6, n7, n8, gd, n9, dg, oa, dh, ob, oc int32
	var od, oe, ge, of, bI, ar, G, H, og, oh, oi, di, oj, ok, ol, om int32
	var bJ, on, oo, op, gf, oq, or, os, gg, ot, gh, bK, aO, ou, ov, aP int32
	var ow, gi, ox, bL, oy, oz, oA, oB, oC, dj, oD, oE, oF, ah, dk, dl int32
	var oG, oH, oI, oJ, oK, oL, oM, dm, oN, gj, oO, oP, ai, oQ, dn, oR int32
	var do, gk, gl, gm, gn, gp, gq, gr, gs, bM, gt, oS, dp, oT, oU, gu int32
	var oV, oW, gv, gw, gx, gy, oX, oY, oZ, o0, o1, o2, dq, o3, o4, o5 int32
	var gz, o6, bN, o7, aj, o8, o9, bO, pa, dr, pb, pc, pd, pe, pf, ds int32
	var pg, ph, pi, ak, dt, du, pj, pk, pl, pm, pn, po, pp, dv, pq, gA int32
	var pr, ps, al, pt, dw, pu, dx, gB, gC, gD, gE, gF, gG, gH, gI, bP int32
	var gJ, pv, dy, pw, px, gK, py, pz, gL, gM, gN, gO, pA, pB, pC, pD int32
	var pE, pF, dz, pG, pH, pI, gP, pJ, bQ, pK, aQ, pL, pM, pN, gQ, gR int32
	var pO, gS, gT, dA, dB, pP, pQ, dC, aR, bR, pR, dD, dE, pS, pT, aS int32
	var pU, dF, bS, as, pV, dG, dH, pW, pX, bT, pY, pZ, R, gU, bU, p0 int32
	var W, gV, gW, p1, gX, gY, gZ, g0, aT, aU, aV, aW, aX, p2, dI, g1 int32
	var p3, p4, h, i, j, k, l, n, o, p, q, r, s, t, p5, p6 int32
	var p7, p8, p9, qa, I, qb, qc, qd int32
	var g2, g3, qe, g4, g5, g6, g7 int64
	_, _ = kF, kK
	K = 0
	g8 = m.G1
	if g8 == 2 {
		goto O
	}
	g = l0
	d = l1
	P = l2
	S = l3
	dJ = K
	dK = K
	bV = K
	dL = K
	aY = K
	x = K
	aZ = K
	a0 = K
	y = K
P:
	hq = m.G1
	if hq == 2 {
		goto Q
	}
	f = K
R:
	hx = m.G1
	if hx == 0 {
		goto S
	}
	bW = dJ
	at = dK
	w = dL
T:
	hy = m.G1
	dO = 0
	if base.B2i32(hy == dO)|base.B2i32(f == dO) != 0 {
		goto U
	}
	c = bV
V:
	hB = m.G1
	if hB == 0 {
		goto W
	}
	a1 = bW
	u = at
X:
	hE = m.G1
	if hE == 0 {
		goto Y
	}
	bZ = a1
	a2 = aY
Z:
	hF = m.G1
	if base.B2i32(hF == 0)|base.B2i32(f == 1) != 0 {
		goto aa
	}
	b0 = bZ
ab:
	h9 = m.G1
	if h9 == 0 {
		goto ac
	}
ad:
	b1 = b0
	dW = a2
ae:
	ia = m.G1
	if ia == 0 {
		goto af
	}
	a4 = b1
	J = dW
	z = aZ
	A = a0
ag:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(f == 2) != 0 {
		goto ah
	}
	b2 = a4
ai:
	ij = m.G1
	if base.B2i32(ij == 0)|base.B2i32(f == 3) != 0 {
		goto aj
	}
ak:
	il = m.G1
	if il == 0 {
		goto al
	}
	a5 = b2
am:
	in = m.G1
	if base.B2i32(in == 0)|base.B2i32(f == 4) != 0 {
		goto an
	}
	dY = a5
ao:
	iq = m.G1
	if iq == 0 {
		goto ap
	}
	b3 = S
	a6 = dY
aq:
	iv = m.G1
	if iv == 0 {
		goto ar
	}
	au = b3
	a7 = a6
as:
	iw = m.G1
	if au != 0 {
		goto at
	}
	d2 = 1
au:
	if d2 != 0 {
		goto av
	}
	ba = a7
aw:
	i7 = m.G1
	if i7 == 0 {
		goto ax
	}
	ek = au
	am = ba
ay:
	i8 = m.G1
	if i8 == 0 {
		goto az
	}
	bb = ek
aA:
	ja = m.G1
	if base.B2i32(ja == 0)|base.B2i32(f == 6) != 0 {
		goto aB
	}
	bd = bb
aC:
	jK = m.G1
	if jK == 0 {
		goto aD
	}
	be = bd
aE:
	jL = m.G1
	if base.B2i32(jL == 0)|base.B2i32(f == 7) != 0 {
		goto aF
	}
aG:
	eB = be
	eC = am
aH:
	jN = m.G1
	if jN == 0 {
		goto aI
	}
	av = eB
	aw = eC
aJ:
	jQ = m.G1
	if av != 0 {
		goto aK
	}
	eE = 1
aL:
	if eE != 0 {
		goto aM
	}
	e0 = av
	e1 = aw
	aE = J
aN:
	kX = m.G1
	if kX == 0 {
		goto aO
	}
	cF = e0
	T = e1
aP:
	k0 = m.G1
	if k0|cF == 0 {
		goto aQ
	}
	k1 = m.G1
	if k1 == 0 {
		goto aR
	}
	bm = cF
aS:
	k3 = m.G1
	if base.B2i32(k3 == 0)|base.B2i32(f == 11) != 0 {
		goto aT
	}
	bo = bm
aU:
	lD = m.G1
	if lD == 0 {
		goto aV
	}
	bp = aE
aW:
	lE = m.G1
	if base.B2i32(lE == 0)|base.B2i32(f == 12) != 0 {
		goto aX
	}
aY:
	cP = bo
	fj = bp
aZ:
	lG = m.G1
	if lG != 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cP
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+78)))
	fl = fk
	fm = fk & -3
a1:
	fn = fl
	an = fj
	cQ = fm
a2:
	lH = m.G1
	if lH == 0 {
		goto a3
	}
	ao = fn
	aF = cQ
a4:
	lI = m.G1
	if ao != 0 {
		goto a5
	}
	fp = 1
a6:
	if fp != 0 {
		goto a7
	}
	bq = aF
a8:
	lN = m.G1
	if lN|u == 0 {
		goto a9
	}
	lO = m.G1
	if base.B2i32(lO == 0)|base.B2i32(f == 14) != 0 {
		goto ba
	}
	fK = bq
bb:
	O = fK
bc:
	mz = m.G1
	if mz == 0 {
		goto bd
	}
	c5 = ao
be:
	mB = m.G1
	if base.B2i32(mB == 0)|base.B2i32(f == 15) != 0 {
		goto bf
	}
bg:
	bw = c5
	bx = O
e:
	mD = m.G1
	if mD == 0 {
		goto bh
	}
	by = bw
	aG = bx
bi:
	mE = m.G1
	if mE == 0 {
		goto bj
	}
	c8 = by
bk:
	mF = m.G1
	if base.B2i32(mF == 0)|base.B2i32(f == 16) != 0 {
		goto bl
	}
bm:
	c9 = c8
k:
	mH = m.G1
	if mH == 0 {
		goto bn
	}
	da = d
	fM = c9
bo:
	mM = m.G1
	if mM == 0 {
		goto bp
	}
	fQ = g
	fR = da
	fS = fM
	C = an
	D = z
	E = A
bq:
	fT = fQ
	fU = fR
	B = fS
	bz = aG
	bA = u
	aH = x
	V = y
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mQ = m.G1
	if mQ == 0 {
		goto bs
	}
	e = fT
	bB = fU
bt:
	mR = m.G1
	if mR == 0 {
		goto bu
	}
	aI = bB
	Q = bz
	bC = bA
bv:
	mT = m.G1
	if mT == 0 {
		goto bw
	}
	aJ = bC
	ag = aH
bx:
	mV = m.G1
	if base.B2i32(mV == 0)|base.B2i32(f == 17) != 0 {
		goto by
	}
	bD = aI
bz:
	mY = m.G1
	if mY == 0 {
		goto bA
	}
	bE = bD
	bF = aJ
bB:
	m3 = m.G1
	if base.B2i32(m3 == 0)|base.B2i32(f == 18) != 0 {
		goto bC
	}
bD:
	aM = bE
	aN = bF
	aq = ag
f:
	nA = m.G1
	if base.B2i32(nA == 0)|base.B2i32(f == 19) != 0 {
		goto bE
	}
	v = aM
bF:
	nD = m.G1
	if nD == 0 {
		goto bG
	}
	dd = aN
bH:
	nF = m.G1
	if nF|dd == 0 {
		goto bI
	}
	df = dd
bJ:
	nG = m.G1
	if base.B2i32(nG == 0)|base.B2i32(f == 20) != 0 {
		goto bK
	}
	dg = df
bL:
	oa = m.G1
	if oa == 0 {
		goto bM
	}
bN:
	dh = dg
bO:
	ob = m.G1
	if ob == 0 {
		goto bP
	}
	bI = Q
	ar = dh
	G = aq
	H = V
bQ:
	og = m.G1
	if base.B2i32(og == 0)|base.B2i32(f == 21) != 0 {
		goto bR
	}
	di = bI
bS:
	oj = m.G1
	if base.B2i32(oj == 0)|base.B2i32(f == 22) != 0 {
		goto bT
	}
bU:
	ol = m.G1
	if ol == 0 {
		goto bV
	}
	bJ = di
bW:
	on = m.G1
	if base.B2i32(on == 0)|base.B2i32(f == 23) != 0 {
		goto bX
	}
	gf = bJ
bY:
	oq = m.G1
	if oq == 0 {
		goto bZ
	}
	bK = gf
	aO = ar
b0:
	ou = m.G1
	if ou == 0 {
		goto b1
	}
	aP = bK
b2:
	ow = m.G1
	if aP != 0 {
		goto b3
	}
	gi = 1
b4:
	if gi != 0 {
		goto b5
	}
	aj = aP
b6:
	o8 = m.G1
	if o8 == 0 {
		goto b7
	}
	bO = aO
b8:
	pa = m.G1
	if base.B2i32(pa == 0)|base.B2i32(f == 25) != 0 {
		goto b9
	}
	bQ = bO
ca:
	pK = m.G1
	if pK == 0 {
		goto cb
	}
	aQ = bQ
cc:
	pL = m.G1
	if base.B2i32(pL == 0)|base.B2i32(f == 26) != 0 {
		goto cd
	}
ce:
	pN = m.G1
	if pN == 0 {
		dA = aj
		dB = aQ
		goto l
	}
	gQ = aj
	gR = aQ
cf:
	pO = m.G1
	if pO == 0 {
		goto cg
	}
	gT = gQ
ch:
	dA = gT
	dB = gR
l:
	pP = m.G1
	if pP == 0 {
		goto ci
	}
	aR = dA
	bR = dB
cj:
	pR = m.G1
	if pR == 0 {
		goto ck
	}
	dE = bR
cl:
	pS = m.G1
	if base.B2i32(pS == 0)|base.B2i32(f == 27) != 0 {
		goto cm
	}
cn:
	aS = dE
m:
	pU = m.G1
	if pU == 0 {
		goto co
	}
	bS = v
	as = aR
cp:
	pV = m.G1
	if pV == 0 {
		goto cq
	}
	dH = bS
cr:
	pW = m.G1
	if base.B2i32(pW == 0)|base.B2i32(f == 28) != 0 {
		goto cs
	}
ct:
	bT = dH
n:
	pY = m.G1
	if pY == 0 {
		goto cu
	}
	gX = bT
	gY = as
	gZ = aS
	g0 = G
cv:
	aT = gX
	aU = gY
	aV = gZ
	aW = g0
	aX = H
b:
	p2 = m.G1
	if p2 == 0 {
		goto cw
	}
c:
	p4 = m.G1
	if p4 == 0 {
		goto cx
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb - 52
	hc = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(hc)))
	hd = *(*int32)(unsafe.Add(a, uint32(F)))
	he = *(*int32)(unsafe.Add(a, uint32(F)+8))
	hf = *(*int32)(unsafe.Add(a, uint32(F)+12))
	hg = *(*int32)(unsafe.Add(a, uint32(F)+16))
	hh = *(*int32)(unsafe.Add(a, uint32(F)+20))
	hi = *(*int32)(unsafe.Add(a, uint32(F)+24))
	hj = *(*int32)(unsafe.Add(a, uint32(F)+28))
	hk = *(*int32)(unsafe.Add(a, uint32(F)+32))
	hl = *(*int32)(unsafe.Add(a, uint32(F)+36))
	hm = *(*int32)(unsafe.Add(a, uint32(F)+40))
	hn = *(*int32)(unsafe.Add(a, uint32(F)+44))
	ho = *(*int32)(unsafe.Add(a, uint32(F)+48))
	hp = *(*int32)(unsafe.Add(a, uint32(F)+4))
	g = hd
	d = hp
	P = he
	S = hf
	dJ = hg
	dK = hh
	bV = hi
	dL = hj
	aY = hk
	x = hl
	aZ = hm
	a0 = hn
	y = ho
	goto P
a:
	p5 = m.G2
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)))
	*(*int32)(unsafe.Add(a, uint32(p6))) = t
	p7 = m.G2
	p8 = m.G2
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)))
	*(*int32)(unsafe.Add(a, uint32(p7))) = p9 + 4
	qa = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(qa)))
	*(*int32)(unsafe.Add(a, uint32(I))) = h
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(I)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(I)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(I)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(I)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(I)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(I)+48)) = s
	qb = m.G2
	qc = m.G2
	qd = *(*int32)(unsafe.Add(a, uint32(qc)))
	*(*int32)(unsafe.Add(a, uint32(qb))) = qd + 52
	m.StepsLeft = b
	return 0
Q:
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht - 4
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	f = hw
	goto R
S:
	dM = m.G0
	dN = dM - 16
	m.G0 = dN
	bW = dM
	at = 0
	w = dN
	goto T
U:
	dP = 1
	m.StepsLeft = b - 1
	hz = Fn4475(m, dP, 80)
	a = m.M
	b = m.StepsLeft
	hA = m.G1
	if hA == dP {
		h = g
		i = d
		j = S
		k = bW
		l = at
		n = bV
		o = aY
		p = x
		q = aZ
		r = a0
		s = y
		t = 0
		goto a
	}
	c = hz
	goto V
W:
	if d == 0 {
		bX = at
		goto o
	}
	if d&3 != 0 {
		bX = at
		goto o
	}
	hC = *(*int32)(unsafe.Add(a, uint32(d)))
	bX = base.B2i32(hC&31 == 3)
o:
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	a1 = base.B2i32(hD&1 == 0)
	u = bX
	goto X
Y:
	if a1 == 0 {
		goto cy
	}
	dQ = a1
cz:
	bZ = dQ
	a2 = d + 96
	goto Z
cy:
	bY = *(*int32)(unsafe.Add(a, uint32(d+96)))
	if bY != 0 {
		b1 = bY
		dW = aY
		goto ae
	}
	dQ = bY
	goto cz
aa:
	hG = m.G1
	if hG == 2 {
		goto cA
	}
	a3 = 1
cB:
	hN = m.G1
	hO = m.G1
	if hO == 2 {
		goto cC
	}
	dR = 0
cD:
	if base.B2i32(hN == 0)|base.B2i32(dR == 0) != 0 {
		goto cE
	}
	dS = a3
cF:
	hX = m.G1
	if hX == 0 {
		goto cG
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	dV = 1
	h8 = m.G1
	if h8 == dV {
		h = g
		i = d
		j = S
		k = bZ
		l = u
		n = c
		o = a2
		p = x
		q = aZ
		r = a0
		s = y
		t = dV
		goto a
	}
	b0 = dU
	goto ab
cA:
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ - 4
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	a3 = hM
	goto cB
cH:
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = 0
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	dT = 4
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 + dT
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = a3
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 + dT
	dU = 0
	goto p
cC:
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR - 4
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	dR = hU
	goto cD
cE:
	m.StepsLeft = b - 1
	hV = Fn7452(m, 18082736, a3)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == 1 {
		goto cH
	}
	dS = hV
	goto cF
cG:
	dU = dS
	goto p
ac:
	*(*int32)(unsafe.Add(a, uint32(a2))) = b0
	goto ad
af:
	ib = *(*int32)(unsafe.Add(a, uint32(b1+12)))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = d
	ic = *(*int32)(unsafe.Add(a, uint32(P)))
	id = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if id&1 != 0 {
		goto cI
	}
	dX = 0
cJ:
	a4 = dX
	J = ib
	z = ic
	A = w + 8
	goto ag
cI:
	ie = *(*int32)(unsafe.Add(a, uint32(d+96)))
	dX = ie
	goto cJ
ah:
	m.StepsLeft = b - 1
	ih = Fn7477(m, a4, z, 1815, A)
	a = m.M
	b = m.StepsLeft
	ii = m.G1
	if ii == 1 {
		h = g
		i = d
		j = S
		k = a4
		l = u
		n = c
		o = J
		p = x
		q = z
		r = A
		s = y
		t = 2
		goto a
	}
	b2 = ih
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn4544(m, d)
	a = m.M
	b = m.StepsLeft
	ik = m.G1
	if ik == 1 {
		h = g
		i = d
		j = S
		k = b2
		l = u
		n = c
		o = J
		p = x
		q = z
		r = A
		s = y
		t = 3
		goto a
	}
	goto ak
al:
	im = *(*int32)(unsafe.Add(a, uint32(P+68)))
	a5 = im
	goto am
an:
	m.StepsLeft = b - 1
	io = Fn7467(m, a5, d, 0)
	a = m.M
	b = m.StepsLeft
	ip = m.G1
	if ip == 1 {
		h = g
		i = d
		j = S
		k = a5
		l = u
		n = c
		o = J
		p = x
		q = z
		r = A
		s = y
		t = 4
		goto a
	}
	dY = io
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(S))) = base.B2i32(J == 0)
	dZ = 4
	ir = *(*int32)(unsafe.Add(a, uint32(g+dZ)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ir
	is = int32(*(*uint8)(unsafe.Add(a, uint32(c)+78)))
	it = is | dZ
	*(*uint8)(unsafe.Add(a, uint32(c)+78)) = uint8(it)
	d0 = g + 16
	iu = *(*int32)(unsafe.Add(a, uint32(d0)))
	b3 = d0
	a6 = iu
	goto aq
ar:
	if a6 != 0 {
		ek = b3
		am = a6
		goto ay
	}
	d1 = 0
	au = base.B2i32(u == d1)
	a7 = d1
	goto as
at:
	d2 = iw
	goto au
av:
	ix = m.G1
	if base.B2i32(ix == 0)|base.B2i32(f == 5) != 0 {
		goto cK
	}
	ej = a7
cL:
	ba = ej
	goto aw
cK:
	a8 = 0
	iy = m.G1
	if iy == 2 {
		goto cM
	}
	X = a8
	b5 = a8
	b6 = a8
cN:
	iG = m.G1
	if iG == 2 {
		goto cO
	}
	b7 = a8
cP:
	iN = m.G1
	d3 = 0
	if base.B2i32(iN == d3)|base.B2i32(b7 == d3) != 0 {
		goto cQ
	}
	Y = b6
cR:
	iQ = m.G1
	if iQ == 0 {
		goto cS
	}
	b8 = b5
cT:
	iR = m.G1
	if iR == 0 {
		goto cU
	}
	a9 = X
	ec = b8
cV:
	iS = m.G1
	if base.B2i32(iS == 0)|base.B2i32(b7 == 1) != 0 {
		goto cW
	}
	ed = a9
cX:
	iV = m.G1
	if iV == 0 {
		goto cY
	}
q:
	iW = m.G1
	if iW == 0 {
		goto cZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	i6 = m.G1
	if i6 == 1 {
		h = g
		i = d
		j = au
		k = a7
		l = u
		n = c
		o = J
		p = x
		q = z
		r = A
		s = y
		t = 5
		goto a
	}
	ej = ei
	goto cL
cM:
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB - 12
	iC = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(iC)))
	iD = *(*int32)(unsafe.Add(a, uint32(b4)))
	iE = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	iF = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	X = iD
	b5 = iE
	b6 = iF
	goto cN
s:
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = eh
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 + 4
	i2 = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = ee
	*(*int32)(unsafe.Add(a, uint32(cb)+4)) = ef
	*(*int32)(unsafe.Add(a, uint32(cb)+8)) = eg
	i3 = m.G2
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i5 + 12
	ei = 0
	goto r
cO:
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ - 4
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	b7 = iM
	goto cP
cQ:
	m.StepsLeft = b - 1
	iO = Fn4592(m, 16)
	a = m.M
	b = m.StepsLeft
	iP = m.G1
	if iP == 1 {
		ee = X
		ef = b5
		eg = b6
		eh = 0
		goto s
	}
	Y = iO
	goto cR
cS:
	g2 = 0
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = g2
	*(*int64)(unsafe.Add(a, uint32(Y))) = g2
	b8 = base.B2i32(X <= 0)
	goto cT
cU:
	if b8 != 0 {
		goto q
	}
	b9 = 2
	d4 = 3
	d5 = int32(uint32(X) >> (uint(d4) % 32))
	d6 = d5 | int32(uint32(int32(uint32(X)>>(uint(b9)%32))|X|d5)>>(uint(b9)%32))
	d7 = 4
	d8 = d6 | int32(uint32(d6)>>(uint(d7)%32))
	d9 = d8 | int32(uint32(d8)>>8)
	ea = int32(uint32(d9) >> 16)
	eb = (d9|ea)<<(uint(b9)%32) + d7
	*(*int32)(unsafe.Add(a, uint32(Y))) = eb
	a9 = eb << (uint(d4) % 32)
	ec = ea
	goto cV
cW:
	ca = 1
	m.StepsLeft = b - 1
	iT = Fn4475(m, ca, a9)
	a = m.M
	b = m.StepsLeft
	iU = m.G1
	if iU == ca {
		ee = a9
		ef = ec
		eg = Y
		eh = ca
		goto s
	}
	ed = iT
	goto cX
cY:
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = ed
	goto q
cZ:
	ei = Y
	goto r
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ba
	eB = au
	eC = ba
	goto aH
az:
	i9 = *(*int32)(unsafe.Add(a, uint32(am+4)))
	bb = i9
	goto aA
aB:
	cc = 0
	jb = m.G1
	if jb == 2 {
		goto c0
	}
	Z = bb
	ce = cc
	cf = cc
c1:
	jj = m.G1
	if jj == 2 {
		goto c2
	}
	cg = cc
c3:
	jq = m.G1
	el = 0
	if base.B2i32(jq == el)|base.B2i32(cg == el) != 0 {
		goto c4
	}
	aa = cf
c5:
	jt = m.G1
	if jt == 0 {
		goto c6
	}
	ch = ce
c7:
	ju = m.G1
	if ju == 0 {
		goto c8
	}
	bc = Z
	eu = ch
c9:
	jv = m.G1
	if base.B2i32(jv == 0)|base.B2i32(cg == 1) != 0 {
		goto da
	}
	ev = bc
db:
	jy = m.G1
	if jy == 0 {
		goto dc
	}
t:
	jz = m.G1
	if jz == 0 {
		goto dd
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	jJ = m.G1
	if jJ == 1 {
		h = g
		i = d
		j = bb
		k = am
		l = u
		n = c
		o = J
		p = x
		q = z
		r = A
		s = y
		t = 6
		goto a
	}
	bd = eA
	goto aC
c0:
	jc = m.G2
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = je - 12
	jf = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(jf)))
	jg = *(*int32)(unsafe.Add(a, uint32(cd)))
	jh = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	ji = *(*int32)(unsafe.Add(a, uint32(cd)+8))
	Z = jg
	ce = jh
	cf = ji
	goto c1
v:
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = ez
	jC = m.G2
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jE + 4
	jF = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = ew
	*(*int32)(unsafe.Add(a, uint32(ck)+4)) = ex
	*(*int32)(unsafe.Add(a, uint32(ck)+8)) = ey
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI + 12
	eA = 0
	goto u
c2:
	jk = m.G2
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = jm - 4
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	cg = jp
	goto c3
c4:
	m.StepsLeft = b - 1
	jr = Fn4592(m, 16)
	a = m.M
	b = m.StepsLeft
	js = m.G1
	if js == 1 {
		ew = Z
		ex = ce
		ey = cf
		ez = 0
		goto v
	}
	aa = jr
	goto c5
c6:
	g3 = 0
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = g3
	*(*int64)(unsafe.Add(a, uint32(aa))) = g3
	ch = base.B2i32(Z <= 0)
	goto c7
c8:
	if ch != 0 {
		goto t
	}
	ci = 2
	em = 3
	en = int32(uint32(Z) >> (uint(em) % 32))
	eo = en | int32(uint32(int32(uint32(Z)>>(uint(ci)%32))|Z|en)>>(uint(ci)%32))
	ep = 4
	eq = eo | int32(uint32(eo)>>(uint(ep)%32))
	er = eq | int32(uint32(eq)>>8)
	es = int32(uint32(er) >> 16)
	et = (er|es)<<(uint(ci)%32) + ep
	*(*int32)(unsafe.Add(a, uint32(aa))) = et
	bc = et << (uint(em) % 32)
	eu = es
	goto c9
da:
	cj = 1
	m.StepsLeft = b - 1
	jw = Fn4475(m, cj, bc)
	a = m.M
	b = m.StepsLeft
	jx = m.G1
	if jx == cj {
		ew = bc
		ex = eu
		ey = aa
		ez = cj
		goto v
	}
	ev = jw
	goto db
dc:
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = ev
	goto t
dd:
	eA = aa
	goto u
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bd
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = bd
	be = w + 8
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn7978(m, am, 1816, be)
	a = m.M
	b = m.StepsLeft
	jM = m.G1
	if jM == 1 {
		h = g
		i = d
		j = be
		k = am
		l = u
		n = c
		o = J
		p = x
		q = z
		r = A
		s = y
		t = 7
		goto a
	}
	goto aG
aI:
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+78)))
	jP = jO & 247
	*(*uint8)(unsafe.Add(a, uint32(c)+78)) = uint8(jP)
	eD = *(*int32)(unsafe.Add(a, uint32(g+8)))
	av = base.B2i32(eD == 0)
	aw = eD
	goto aJ
aK:
	eE = jQ
	goto aL
aM:
	jR = m.G1
	if base.B2i32(jR == 0)|base.B2i32(f == 8) != 0 {
		goto de
	}
	L = aw
df:
	jU = m.G1
	if jU == 0 {
		goto dg
	}
	N = av
	bf = J
dh:
	jW = m.G1
	if jW == 0 {
		goto di
	}
	cm = bf
dj:
	jX = m.G1
	if base.B2i32(jX == 0)|base.B2i32(f == 9) != 0 {
		goto dk
	}
dl:
	cn = cm
w:
	jZ = m.G1
	if jZ == 0 {
		goto dm
	}
	cu = L
	cv = cn
dn:
	ka = m.G1
	if base.B2i32(ka == 0)|base.B2i32(f == 10) != 0 {
		goto do
	}
dp:
	e0 = N
	e1 = cu
	aE = cv
	goto aN
de:
	m.StepsLeft = b - 1
	jS = Fn4958(m, aw)
	a = m.M
	b = m.StepsLeft
	jT = m.G1
	if jT == 1 {
		h = g
		i = d
		j = av
		k = aw
		l = u
		n = c
		o = J
		p = x
		q = z
		r = A
		s = y
		t = 8
		goto a
	}
	L = jS
	goto df
dg:
	jV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L
	N = jV
	bf = base.B2i32(L == 0)
	goto dh
di:
	if bf != 0 {
		cn = bf
		goto w
	}
	cl = L & 3
	if cl != 0 {
		cn = cl
		goto w
	}
	cm = cl
	goto dj
dk:
	m.StepsLeft = b - 1
	Fn4467(m, d, L)
	a = m.M
	b = m.StepsLeft
	jY = m.G1
	if jY == 1 {
		h = g
		i = d
		j = N
		k = L
		l = u
		n = c
		o = cm
		p = x
		q = z
		r = A
		s = y
		t = 9
		goto a
	}
	goto dl
dm:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = co
	j0 = base.B2i32(N == co)
	if N == co {
		ct = L
		goto x
	}
	eF = base.B2i32(N == L)
	if N == L {
		ct = eF
		goto x
	}
	cp = 0
	j1 = m.G0
	cq = j1 - 16
	m.G0 = cq
	eG = *(*int32)(unsafe.Add(a, _consts[24]))
	if eG == cp {
		goto dq
	}
	bg = eG
dr:
	if bg != 0 {
		goto ds
	}
dt:
	cs = bg
y:
	m.StepsLeft = b - 1
	j4 = Fn4448(m, cs)
	a = m.M
	b = m.StepsLeft
	eI = j4
du:
	ax = *(*int32)(unsafe.Add(a, uint32(N&-65536)))
	j6 = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if j6 != 0 {
		goto dv
	}
dw:
	qe = *(*int64)(unsafe.Add(a, uint32(ax+8)))
	j8 = *(*int32)(unsafe.Add(a, uint32(ax+4)))
	eJ = base.I32_wrap_i64(int64(uint64(qe*base.I64_extend_i32_u(N-j8)) >> 48))
	eK = int32(1) << (uint(eJ) % 32)
	eL = ax + int32(uint32(eJ)>>3)&8188 + 1596
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	if eK&eM == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(eL))) = eM & int32(int64(eK)^int64(int32(-1)))
	j9 = *(*int32)(unsafe.Add(a, uint32(ax+36)))
	eN = j9 + 512
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	if eO == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(eN))) = eO - 1
g:
	m.G0 = cq + 16
	ct = eF
x:
	cu = ct
	cv = j0
	goto dn
dx:
	j5 = *(*int32)(unsafe.Add(a, uint32(bg+328)))
	eI = j5
	goto du
dq:
	cr = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(cq)+12)) = cr
	if cr == 0 {
		cs = cp
		goto y
	}
	eH = *(*int32)(unsafe.Add(a, uint32(cr+28)))
	if eH == 0 {
		cs = cp
		goto y
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(eH+12)))
	bg = j2
	goto dr
ds:
	j3 = *(*int32)(unsafe.Add(a, _consts[26]))
	if j3 == 0 {
		goto dx
	}
	goto dt
dv:
	j7 = *(*int32)(unsafe.Add(a, uint32(ax+36)))
	if j7 != eI {
		goto g
	}
	goto dw
do:
	ay = 0
	kb = m.G1
	if kb == 2 {
		goto dy
	}
	cw = d
	aA = c
	eP = ay
	eQ = ay
	eR = ay
dz:
	kl = m.G1
	if kl == 2 {
		goto dA
	}
	bh = ay
dB:
	ks = m.G1
	if ks == 0 {
		goto dC
	}
	ab = eP
	cx = eQ
dD:
	kv = m.G1
	if kv == 0 {
		goto dE
	}
	cA = cx
	bi = eR
	eU = ay
dF:
	ky = m.G1
	if ky == 0 {
		goto dG
	}
	bj = cA
	aC = bi
dH:
	kz = m.G1
	eV = 0
	if base.B2i32(kz == eV)|base.B2i32(bh == eV) != 0 {
		goto dI
	}
	cB = bj
dJ:
	kC = m.G1
	if kC == 0 {
		eY = cB
		eZ = aC
		goto dK
	}
	bk = cB
	eW = aC
dL:
	kD = m.G1
	if kD != 0 {
		goto dM
	}
	bl = ab + 15
dN:
	kE = m.G1
	if base.B2i32(kE == 0)|base.B2i32(bh == 1) != 0 {
		goto dO
	}
dP:
	eY = bk
	eZ = bl
dK:
	kH = m.G1
	if kH == 0 {
		goto dQ
	}
dR:
	kJ = m.G1
	if base.B2i32(kJ == 0)|base.B2i32(bh == 2) != 0 {
		goto dS
	}
d:
	kM = m.G1
	if kM == 0 {
		goto dT
	}
z:
	kW = m.G1
	if kW == 1 {
		h = g
		i = d
		j = N
		k = cu
		l = u
		n = c
		o = cv
		p = x
		q = z
		r = A
		s = y
		t = 10
		goto a
	}
	goto dp
dy:
	kc = m.G2
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = ke - 20
	kf = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(kf)))
	kg = *(*int32)(unsafe.Add(a, uint32(az)))
	kh = *(*int32)(unsafe.Add(a, uint32(az)+4))
	ki = *(*int32)(unsafe.Add(a, uint32(az)+8))
	kj = *(*int32)(unsafe.Add(a, uint32(az)+12))
	kk = *(*int32)(unsafe.Add(a, uint32(az)+16))
	cw = kg
	aA = kh
	eP = kk
	eQ = ki
	eR = kj
	goto dz
h:
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = cE
	kP = m.G2
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = kR + 4
	kS = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = cw
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = cC
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = cD
	*(*int32)(unsafe.Add(a, uint32(aD)+16)) = ab
	kT = m.G2
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(kT))) = kV + 20
	goto z
dA:
	km = m.G2
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(km))) = ko - 4
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	bh = kr
	goto dB
dC:
	kt = m.G0
	eS = kt - 16
	m.G0 = eS
	ku = *(*int32)(unsafe.Add(a, uint32(aA+12)))
	ab = eS
	cx = ku
	goto dD
dE:
	if cx != 0 {
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(aA+8)))
	if aB == 0 {
		goto d
	}
	kw = 0
	*(*uint8)(unsafe.Add(a, uint32(ab)+15)) = uint8(kw)
	if aB&3 != 0 {
		goto i
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aB)))
	if cy&31 != 26 {
		goto i
	}
	if cy&127002 == 53274 {
		goto i
	}
	if cy&131072 != 0 {
		goto dU
	}
	eT = 1610612736
dV:
	cz = eT
dW:
	cA = cz
	bi = aB
	eU = base.B2i32(cz&67108864 == 0)
	goto dF
i:
	kx = *(*int32)(unsafe.Add(a, uint32(aB+8)))
	cz = kx
	goto dW
dU:
	eT = 1879048193
	goto dV
dG:
	if eU != 0 {
		bk = cA
		eW = bi
		goto dL
	}
	bj = bi + 12
	aC = ab + 15
	goto dH
dI:
	m.StepsLeft = b - 1
	kA = Fn7480(m, bj, 4666, aC)
	a = m.M
	b = m.StepsLeft
	kB = m.G1
	if kB == 1 {
		cC = bj
		cD = aC
		cE = 0
		goto h
	}
	cB = kA
	goto dJ
dM:
	bl = eW
	goto dN
dO:
	m.StepsLeft = b - 1
	kF = Fn7412(m, bk, 4667, bl)
	a = m.M
	b = m.StepsLeft
	eX = 1
	kG = m.G1
	if kG == eX {
		cC = bk
		cD = bl
		cE = eX
		goto h
	}
	goto dP
dQ:
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+15)))
	if kI != 1 {
		goto d
	}
	goto dR
dS:
	m.StepsLeft = b - 1
	kK = Fn8470(m, cw, aA)
	a = m.M
	b = m.StepsLeft
	kL = m.G1
	if kL == 1 {
		cC = eY
		cD = eZ
		cE = 2
		goto h
	}
	goto d
dT:
	m.G0 = ab + 16
	goto z
aO:
	kY = *(*int32)(unsafe.Add(a, uint32(g+20)))
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(g+78))))
	cF = base.B2i32(kZ&2 == 0)
	T = kY
	goto aP
aQ:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = T
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+78)))
	fn = e2
	an = aE
	cQ = e2 | 2
	goto a2
aR:
	if T != 0 {
		k2 = *(*int32)(unsafe.Add(a, uint32(T+4)))
		bm = k2
		goto aS
	}
	cP = 0
	fj = aE
	goto aZ
aT:
	cG = 0
	k4 = m.G1
	if k4 == 2 {
		goto dX
	}
	ac = bm
	cI = cG
	cJ = cG
dY:
	lc = m.G1
	if lc == 2 {
		goto dZ
	}
	cK = cG
d0:
	lj = m.G1
	e3 = 0
	if base.B2i32(lj == e3)|base.B2i32(cK == e3) != 0 {
		goto d1
	}
	ad = cJ
d2:
	lm = m.G1
	if lm == 0 {
		goto d3
	}
	cL = cI
d4:
	ln = m.G1
	if ln == 0 {
		goto d5
	}
	bn = ac
	fc = cL
d6:
	lo = m.G1
	if base.B2i32(lo == 0)|base.B2i32(cK == 1) != 0 {
		goto d7
	}
	fd = bn
d8:
	lr = m.G1
	if lr == 0 {
		goto d9
	}
A:
	ls = m.G1
	if ls == 0 {
		goto ea
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	lC = m.G1
	if lC == 1 {
		h = g
		i = d
		j = bm
		k = T
		l = u
		n = c
		o = aE
		p = x
		q = z
		r = A
		s = y
		t = 11
		goto a
	}
	bo = fi
	goto aU
dX:
	k5 = m.G2
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k5))) = k7 - 12
	k8 = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(k8)))
	k9 = *(*int32)(unsafe.Add(a, uint32(cH)))
	la = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	lb = *(*int32)(unsafe.Add(a, uint32(cH)+8))
	ac = k9
	cI = la
	cJ = lb
	goto dY
C:
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(lu))) = fh
	lv = m.G2
	lw = m.G2
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	*(*int32)(unsafe.Add(a, uint32(lv))) = lx + 4
	ly = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = fe
	*(*int32)(unsafe.Add(a, uint32(cO)+4)) = ff
	*(*int32)(unsafe.Add(a, uint32(cO)+8)) = fg
	lz = m.G2
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = lB + 12
	fi = 0
	goto B
dZ:
	ld = m.G2
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(ld))) = lf - 4
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	cK = li
	goto d0
d1:
	m.StepsLeft = b - 1
	lk = Fn4592(m, 16)
	a = m.M
	b = m.StepsLeft
	ll = m.G1
	if ll == 1 {
		fe = ac
		ff = cI
		fg = cJ
		fh = 0
		goto C
	}
	ad = lk
	goto d2
d3:
	g4 = 0
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = g4
	*(*int64)(unsafe.Add(a, uint32(ad))) = g4
	cL = base.B2i32(ac <= 0)
	goto d4
d5:
	if cL != 0 {
		goto A
	}
	cM = 2
	e4 = 3
	e5 = int32(uint32(ac) >> (uint(e4) % 32))
	e6 = e5 | int32(uint32(int32(uint32(ac)>>(uint(cM)%32))|ac|e5)>>(uint(cM)%32))
	e7 = 4
	e8 = e6 | int32(uint32(e6)>>(uint(e7)%32))
	e9 = e8 | int32(uint32(e8)>>8)
	fa = int32(uint32(e9) >> 16)
	fb = (e9|fa)<<(uint(cM)%32) + e7
	*(*int32)(unsafe.Add(a, uint32(ad))) = fb
	bn = fb << (uint(e4) % 32)
	fc = fa
	goto d6
d7:
	cN = 1
	m.StepsLeft = b - 1
	lp = Fn4475(m, cN, bn)
	a = m.M
	b = m.StepsLeft
	lq = m.G1
	if lq == cN {
		fe = bn
		ff = fc
		fg = ad
		fh = cN
		goto C
	}
	fd = lp
	goto d8
d9:
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = fd
	goto A
ea:
	fi = ad
	goto B
aV:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = bo
	bp = w + 8
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn7978(m, T, 1817, bp)
	a = m.M
	b = m.StepsLeft
	lF = m.G1
	if lF == 1 {
		h = g
		i = d
		j = bo
		k = T
		l = u
		n = c
		o = bp
		p = x
		q = z
		r = A
		s = y
		t = 12
		goto a
	}
	goto aY
a0:
	fl = cP
	fm = T
	goto a1
a3:
	*(*uint8)(unsafe.Add(a, uint32(c)+78)) = uint8(cQ)
	fo = *(*int32)(unsafe.Add(a, uint32(g+32)))
	ao = base.B2i32(fo == 0)
	aF = fo
	goto a4
a5:
	fp = lI
	goto a6
a7:
	lJ = m.G1
	if base.B2i32(lJ == 0)|base.B2i32(f == 13) != 0 {
		goto eb
	}
	cR = aF
ec:
	lM = m.G1
	if lM == 0 {
		O = cR
		goto bc
	}
	bq = cR
	goto a8
eb:
	m.StepsLeft = b - 1
	lK = Fn7998(m, aF)
	a = m.M
	b = m.StepsLeft
	lL = m.G1
	if lL == 1 {
		h = g
		i = d
		j = ao
		k = aF
		l = u
		n = c
		o = an
		p = x
		q = z
		r = A
		s = y
		t = 13
		goto a
	}
	cR = lK
	goto ec
a9:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	bw = ao
	bx = bq
	goto e
ba:
	fq = 2
	br = 0
	lP = m.G1
	if lP == fq {
		goto ed
	}
	U = fq
	cS = br
	cT = br
	cU = br
ee:
	lY = m.G1
	if lY == 2 {
		goto ef
	}
	bt = br
eg:
	l9 = m.G1
	fr = 0
	if base.B2i32(l9 == fr)|base.B2i32(bt == fr) != 0 {
		goto eh
	}
	ae = cU
ei:
	mc = m.G1
	if mc == 0 {
		goto ej
	}
	cV = cS
	af = cT
ek:
	mf = m.G1
	if base.B2i32(mf == 0)|base.B2i32(bt == 1) != 0 {
		goto el
	}
	fx = cV
em:
	mi = m.G1
	if mi == 0 {
		goto en
	}
	cW = fx
eo:
	mj = m.G1
	if mj == 0 {
		goto ep
	}
	bu = U
	fG = cW
	cY = af
eq:
	mk = m.G1
	if base.B2i32(mk == 0)|base.B2i32(bt == 2) != 0 {
		goto er
	}
	fI = bu
es:
	mn = m.G1
	if mn == 0 {
		goto et
	}
D:
	mo = m.G1
	if mo == 0 {
		goto eu
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	my = m.G1
	if my == 1 {
		h = g
		i = d
		j = ao
		k = bq
		l = u
		n = c
		o = an
		p = x
		q = z
		r = A
		s = y
		t = 14
		goto a
	}
	fK = fJ
	goto bb
ed:
	lQ = m.G2
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = lS - 16
	lT = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(lT)))
	lU = *(*int32)(unsafe.Add(a, uint32(bs)))
	lV = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	lW = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	lX = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	U = lU
	cS = lX
	cT = lV
	cU = lW
	goto ee
j:
	mp = m.G2
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	*(*int32)(unsafe.Add(a, uint32(mq))) = c3
	mr = m.G2
	ms = m.G2
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	*(*int32)(unsafe.Add(a, uint32(mr))) = mt + 4
	mu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(mu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = cZ
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = c0
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = c1
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = c2
	mv = m.G2
	mw = m.G2
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	*(*int32)(unsafe.Add(a, uint32(mv))) = mx + 16
	fJ = 0
	goto E
ef:
	lZ = m.G2
	l4 = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(lZ))) = l5 - 4
	l6 = m.G2
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	bt = l8
	goto eg
eh:
	fs = 0
	m.StepsLeft = b - 1
	ma = Fn4473(m, fs, 16, 18084128)
	a = m.M
	b = m.StepsLeft
	mb = m.G1
	if mb == 1 {
		cZ = U
		c0 = cS
		c1 = cT
		c2 = cU
		c3 = fs
		goto j
	}
	ae = ma
	goto ei
ej:
	ft = ae + 20
	md = int32(*(*uint8)(unsafe.Add(a, uint32(ae+16))))
	fu = md & 1
	if fu != 0 {
		goto ev
	}
	me = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = me
ew:
	cV = fu
	af = fv
	goto ek
ev:
	fv = ft
	goto ew
el:
	m.StepsLeft = b - 1
	mg = Fn6631(m, ae)
	a = m.M
	b = m.StepsLeft
	fw = 1
	mh = m.G1
	if mh == fw {
		cZ = U
		c0 = cV
		c1 = af
		c2 = ae
		c3 = fw
		goto j
	}
	fx = mg
	goto em
en:
	g5 = 0
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = g5
	*(*int64)(unsafe.Add(a, uint32(af))) = g5
	cW = base.B2i32(U <= 0)
	goto eo
ep:
	if cW != 0 {
		goto D
	}
	cX = 2
	fy = 3
	fz = int32(uint32(U) >> (uint(fy) % 32))
	fA = fz | int32(uint32(int32(uint32(U)>>(uint(cX)%32))|U|fz)>>(uint(cX)%32))
	fB = 4
	fC = fA | int32(uint32(fA)>>(uint(fB)%32))
	fD = fC | int32(uint32(fC)>>8)
	fE = int32(uint32(fD) >> 16)
	fF = (fD|fE)<<(uint(cX)%32) + fB
	*(*int32)(unsafe.Add(a, uint32(af))) = fF
	bu = fF << (uint(fy) % 32)
	fG = fE
	cY = af + 12
	goto eq
er:
	fH = 1
	m.StepsLeft = b - 1
	ml = Fn4475(m, fH, bu)
	a = m.M
	b = m.StepsLeft
	mm = m.G1
	if mm == fH {
		cZ = bu
		c0 = fG
		c1 = cY
		c2 = ae
		c3 = 2
		goto j
	}
	fI = ml
	goto es
et:
	*(*int32)(unsafe.Add(a, uint32(cY))) = fI
	goto D
eu:
	fJ = ae
	goto E
bd:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = O
	mA = base.B2i32(O == 0)
	if O == 0 {
		bw = mA
		bx = O
		goto e
	}
	c4 = O & 3
	if c4 != 0 {
		bw = c4
		bx = O
		goto e
	}
	c5 = c4
	goto be
bf:
	m.StepsLeft = b - 1
	Fn4467(m, d, O)
	a = m.M
	b = m.StepsLeft
	mC = m.G1
	if mC == 1 {
		h = g
		i = d
		j = c5
		k = O
		l = u
		n = c
		o = an
		p = x
		q = z
		r = A
		s = y
		t = 15
		goto a
	}
	goto bg
bh:
	c6 = *(*int32)(unsafe.Add(a, uint32(g+44)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = c6
	by = base.B2i32(c6 == 0)
	aG = c6
	goto bi
bj:
	if by != 0 {
		c9 = by
		goto k
	}
	c7 = aG & 3
	if c7 != 0 {
		c9 = c7
		goto k
	}
	c8 = c7
	goto bk
bl:
	m.StepsLeft = b - 1
	Fn4467(m, d, aG)
	a = m.M
	b = m.StepsLeft
	mG = m.G1
	if mG == 1 {
		h = g
		i = d
		j = c8
		k = aG
		l = u
		n = c
		o = an
		p = x
		q = z
		r = A
		s = y
		t = 16
		goto a
	}
	goto bm
bn:
	mI = *(*int32)(unsafe.Add(a, uint32(g+56)))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = mI
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(g+78))))
	fL = mJ & 1
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+78)))
	mL = fL | mK&254
	*(*uint8)(unsafe.Add(a, uint32(c)+78)) = uint8(mL)
	da = base.B2i32(u == 0)
	fM = fL
	goto bo
bp:
	if da != 0 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g+40)))
	switch ap {
	case 0, 6:
		goto c
	default:
	}
	fN = ap + 12
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+2)))
	if mN&4 != 0 {
		goto ex
	}
	fO = fN
ey:
	fP = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	mP = base.B2i32(fP == 0)
	if fP == 0 {
		goto c
	}
	fQ = mP
	fR = ap
	fS = 0
	C = fO
	D = ap + 4
	E = P + 68
	goto bq
ex:
	mO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fO = mO
	goto ey
bs:
	fV = *(*int32)(unsafe.Add(a, uint32(C+B<<2)))
	e = fV
	bB = base.B2i32(fV == 0)
	goto bt
bu:
	if bB != 0 {
		aT = bB
		aU = bz
		aV = bA
		aW = aH
		aX = V
		goto b
	}
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	mS = base.B2i32(fW&1 == 0)
	if fW&1 == 0 {
		aT = mS
		aU = bz
		aV = bA
		aW = aH
		aX = V
		goto b
	}
	fX = e + 96
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	aI = fY
	Q = fX
	bC = base.B2i32(fY == 0)
	goto bv
bw:
	if bC != 0 {
		aM = aI
		aN = bC
		aq = aH
		goto f
	}
	mU = *(*int32)(unsafe.Add(a, uint32(P)))
	aJ = mU
	ag = w + 8
	goto bx
by:
	m.StepsLeft = b - 1
	mW = Fn7464(m, aI, aJ, ag)
	a = m.M
	b = m.StepsLeft
	mX = m.G1
	if mX == 1 {
		h = e
		i = aI
		j = B
		k = Q
		l = aJ
		n = c
		o = C
		p = ag
		q = D
		r = E
		s = V
		t = 17
		goto a
	}
	bD = mW
	goto bz
bA:
	mZ = base.B2i32(bD == 0)
	if bD == 0 {
		aM = mZ
		aN = aJ
		aq = ag
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(w)+8))
	m0 = base.B2i32(aK == 0)
	if aK == 0 {
		aM = aK
		aN = m0
		aq = ag
		goto f
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(aK+24)))
	m2 = *(*int32)(unsafe.Add(a, uint32(aK+28)))
	bE = m2
	bF = m1
	goto bB
bC:
	m4 = m.G1
	if m4 == 2 {
		goto ez
	}
	bG = bE
	aL = bF
eA:
	nb = m.G1
	if nb == 2 {
		goto eB
	}
	db = 0
eC:
	f0 = 1
	ni = m.G1
	nj = m.G1
	if nj != 0 {
		goto eD
	}
	f1 = aL
eE:
	if f1 != 0 {
		goto eF
	}
	f2 = ni
eG:
	dc = 0
	nk = m.G1
	if base.B2i32(nk == dc)|base.B2i32(db == dc) != 0 {
		goto eH
	}
	f3 = dc
eI:
	if f3 != 0 {
		goto eJ
	}
eK:
	nm = m.G1
	nn = m.G1
	if nn != 0 {
		goto eL
	}
	f4 = base.B2i32(bG == 0)
eM:
	if f4 != 0 {
		goto eN
	}
	f5 = 1
eO:
	if f5 != 0 {
		goto eP
	}
F:
	nz = m.G1
	if nz == 1 {
		h = e
		i = bE
		j = B
		k = Q
		l = bF
		n = c
		o = C
		p = ag
		q = D
		r = E
		s = V
		t = 18
		goto a
	}
	goto bD
ez:
	m5 = m.G2
	m6 = m.G2
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	*(*int32)(unsafe.Add(a, uint32(m5))) = m7 - 8
	m8 = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(m8)))
	m9 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	na = *(*int32)(unsafe.Add(a, uint32(fZ)+4))
	bG = na
	aL = m9
	goto eA
G:
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(nr))) = f7
	ns = m.G2
	nt = m.G2
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	*(*int32)(unsafe.Add(a, uint32(ns))) = nu + 4
	nv = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(nv)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = aL
	*(*int32)(unsafe.Add(a, uint32(f8)+4)) = bG
	nw = m.G2
	nx = m.G2
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	*(*int32)(unsafe.Add(a, uint32(nw))) = ny + 8
	goto F
eB:
	nc = m.G2
	nd = m.G2
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	*(*int32)(unsafe.Add(a, uint32(nc))) = ne - 4
	nf = m.G2
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	db = nh
	goto eC
eD:
	f1 = f0
	goto eE
eF:
	f2 = f0
	goto eG
eH:
	f3 = f2
	goto eI
eJ:
	m.StepsLeft = b - 1
	Fn7992(m, aL, 4717)
	a = m.M
	b = m.StepsLeft
	nl = m.G1
	if nl == 1 {
		f7 = 0
		goto G
	}
	goto eK
eL:
	f4 = aL
	goto eM
eN:
	f5 = nm
	goto eO
eP:
	no = m.G1
	if base.B2i32(no == 0)|base.B2i32(db == 1) != 0 {
		goto eQ
	}
eR:
	goto F
eQ:
	m.StepsLeft = b - 1
	Fn7992(m, bG, 4718)
	a = m.M
	b = m.StepsLeft
	f6 = 1
	np = m.G1
	if np == f6 {
		f7 = f6
		goto G
	}
	goto eR
bE:
	f9 = 1
	m.StepsLeft = b - 1
	nB = Fn4475(m, f9, 80)
	a = m.M
	b = m.StepsLeft
	nC = m.G1
	if nC == f9 {
		h = e
		i = aM
		j = B
		k = Q
		l = aN
		n = c
		o = C
		p = aq
		q = D
		r = E
		s = V
		t = 19
		goto a
	}
	v = nB
	goto bF
bG:
	*(*int32)(unsafe.Add(a, uint32(v))) = P
	nE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	dd = base.B2i32(nE&1 == 0)
	goto bH
bI:
	de = *(*int32)(unsafe.Add(a, uint32(Q)))
	if de != 0 {
		dh = de
		goto bO
	}
	df = de
	goto bJ
bK:
	nH = m.G1
	if nH == 2 {
		goto eS
	}
	bH = 1
eT:
	nO = m.G1
	nP = m.G1
	if nP == 2 {
		goto eU
	}
	ga = 0
eV:
	if base.B2i32(nO == 0)|base.B2i32(ga == 0) != 0 {
		goto eW
	}
	gb = bH
eX:
	nY = m.G1
	if nY == 0 {
		goto eY
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	n9 = m.G1
	if n9 == 1 {
		h = e
		i = v
		j = B
		k = Q
		l = df
		n = c
		o = C
		p = aq
		q = D
		r = E
		s = V
		t = 20
		goto a
	}
	dg = gd
	goto bL
eS:
	nI = m.G2
	nJ = m.G2
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	*(*int32)(unsafe.Add(a, uint32(nI))) = nK - 4
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	nN = *(*int32)(unsafe.Add(a, uint32(nM)))
	bH = nN
	goto eT
eZ:
	nZ = m.G2
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	*(*int32)(unsafe.Add(a, uint32(n0))) = 0
	n1 = m.G2
	n2 = m.G2
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	gc = 4
	*(*int32)(unsafe.Add(a, uint32(n1))) = n3 + gc
	n4 = m.G2
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	*(*int32)(unsafe.Add(a, uint32(n5))) = bH
	n6 = m.G2
	n7 = m.G2
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	*(*int32)(unsafe.Add(a, uint32(n6))) = n8 + gc
	gd = 0
	goto H
eU:
	nQ = m.G2
	nR = m.G2
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	*(*int32)(unsafe.Add(a, uint32(nQ))) = nS - 4
	nT = m.G2
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	ga = nV
	goto eV
eW:
	m.StepsLeft = b - 1
	nW = Fn7452(m, 18082736, bH)
	a = m.M
	b = m.StepsLeft
	nX = m.G1
	if nX == 1 {
		goto eZ
	}
	gb = nW
	goto eX
eY:
	gd = gb
	goto H
bM:
	*(*int32)(unsafe.Add(a, uint32(Q))) = dg
	goto bN
bP:
	oc = *(*int32)(unsafe.Add(a, uint32(dh+12)))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = e
	od = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if od&1 != 0 {
		goto e0
	}
	ge = 0
e1:
	of = *(*int32)(unsafe.Add(a, uint32(P)))
	bI = of
	ar = ge
	G = oc
	H = w + 8
	goto bQ
e0:
	oe = *(*int32)(unsafe.Add(a, uint32(Q)))
	ge = oe
	goto e1
bR:
	m.StepsLeft = b - 1
	oh = Fn7477(m, ar, bI, 1815, H)
	a = m.M
	b = m.StepsLeft
	oi = m.G1
	if oi == 1 {
		h = e
		i = v
		j = B
		k = bI
		l = ar
		n = c
		o = C
		p = G
		q = D
		r = E
		s = H
		t = 21
		goto a
	}
	di = oh
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn4544(m, e)
	a = m.M
	b = m.StepsLeft
	ok = m.G1
	if ok == 1 {
		h = e
		i = v
		j = B
		k = di
		l = ar
		n = c
		o = C
		p = G
		q = D
		r = E
		s = H
		t = 22
		goto a
	}
	goto bU
bV:
	om = *(*int32)(unsafe.Add(a, uint32(E)))
	bJ = om
	goto bW
bX:
	m.StepsLeft = b - 1
	oo = Fn7467(m, bJ, e, 0)
	a = m.M
	b = m.StepsLeft
	op = m.G1
	if op == 1 {
		h = e
		i = v
		j = B
		k = bJ
		l = ar
		n = c
		o = C
		p = G
		q = D
		r = E
		s = H
		t = 23
		goto a
	}
	gf = oo
	goto bY
bZ:
	or = *(*int32)(unsafe.Add(a, uint32(e+20)))
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = or
	os = int32(*(*uint8)(unsafe.Add(a, uint32(e+94))))
	gg = os & 12
	ot = int32(*(*uint8)(unsafe.Add(a, uint32(v)+78)))
	gh = gg | ot&243
	*(*uint8)(unsafe.Add(a, uint32(v)+78)) = uint8(gh)
	bK = base.B2i32(gg != 4)
	aO = gh
	goto b0
b1:
	if bK != 0 {
		gQ = bK
		gR = aO
		goto cf
	}
	ov = *(*int32)(unsafe.Add(a, uint32(e+32)))
	aP = ov
	goto b2
b3:
	gi = ow
	goto b4
b5:
	ox = m.G1
	if base.B2i32(ox == 0)|base.B2i32(f == 24) != 0 {
		goto e2
	}
	bN = aP
e3:
	o7 = m.G1
	if o7 == 0 {
		goto e4
	}
	aj = bN
	goto b6
e2:
	bL = 0
	oy = m.G1
	if oy == 2 {
		goto e5
	}
	ah = bL
	dk = bL
	dl = bL
e6:
	oG = m.G1
	if oG == 2 {
		goto e7
	}
	dm = bL
e8:
	oN = m.G1
	gj = 0
	if base.B2i32(oN == gj)|base.B2i32(dm == gj) != 0 {
		goto e9
	}
	ai = dl
fa:
	oQ = m.G1
	if oQ == 0 {
		goto fb
	}
	dn = dk
fc:
	oR = m.G1
	if oR == 0 {
		goto fd
	}
	bM = ah
	gt = dn
fe:
	oS = m.G1
	if base.B2i32(oS == 0)|base.B2i32(dm == 1) != 0 {
		goto ff
	}
	gu = bM
fg:
	oV = m.G1
	if oV == 0 {
		goto fh
	}
I:
	oW = m.G1
	if oW == 0 {
		goto fi
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	o6 = m.G1
	if o6 == 1 {
		h = e
		i = v
		j = B
		k = aP
		l = aO
		n = c
		o = C
		p = G
		q = D
		r = E
		s = H
		t = 24
		goto a
	}
	bN = gz
	goto e3
e5:
	oz = m.G2
	oA = m.G2
	oB = *(*int32)(unsafe.Add(a, uint32(oA)))
	*(*int32)(unsafe.Add(a, uint32(oz))) = oB - 12
	oC = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(oC)))
	oD = *(*int32)(unsafe.Add(a, uint32(dj)))
	oE = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	oF = *(*int32)(unsafe.Add(a, uint32(dj)+8))
	ah = oD
	dk = oE
	dl = oF
	goto e6
K:
	oX = m.G2
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	*(*int32)(unsafe.Add(a, uint32(oY))) = gy
	oZ = m.G2
	o0 = m.G2
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	*(*int32)(unsafe.Add(a, uint32(oZ))) = o1 + 4
	o2 = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(o2)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = gv
	*(*int32)(unsafe.Add(a, uint32(dq)+4)) = gw
	*(*int32)(unsafe.Add(a, uint32(dq)+8)) = gx
	o3 = m.G2
	o4 = m.G2
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	*(*int32)(unsafe.Add(a, uint32(o3))) = o5 + 12
	gz = 0
	goto J
e7:
	oH = m.G2
	oI = m.G2
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	*(*int32)(unsafe.Add(a, uint32(oH))) = oJ - 4
	oK = m.G2
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	oM = *(*int32)(unsafe.Add(a, uint32(oL)))
	dm = oM
	goto e8
e9:
	m.StepsLeft = b - 1
	oO = Fn4592(m, 16)
	a = m.M
	b = m.StepsLeft
	oP = m.G1
	if oP == 1 {
		gv = ah
		gw = dk
		gx = dl
		gy = 0
		goto K
	}
	ai = oO
	goto fa
fb:
	g6 = 0
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = g6
	*(*int64)(unsafe.Add(a, uint32(ai))) = g6
	dn = base.B2i32(ah <= 0)
	goto fc
fd:
	if dn != 0 {
		goto I
	}
	do = 2
	gk = 3
	gl = int32(uint32(ah) >> (uint(gk) % 32))
	gm = gl | int32(uint32(int32(uint32(ah)>>(uint(do)%32))|ah|gl)>>(uint(do)%32))
	gn = 4
	gp = gm | int32(uint32(gm)>>(uint(gn)%32))
	gq = gp | int32(uint32(gp)>>8)
	gr = int32(uint32(gq) >> 16)
	gs = (gq|gr)<<(uint(do)%32) + gn
	*(*int32)(unsafe.Add(a, uint32(ai))) = gs
	bM = gs << (uint(gk) % 32)
	gt = gr
	goto fe
ff:
	dp = 1
	m.StepsLeft = b - 1
	oT = Fn4475(m, dp, bM)
	a = m.M
	b = m.StepsLeft
	oU = m.G1
	if oU == dp {
		gv = bM
		gw = gt
		gx = ai
		gy = dp
		goto K
	}
	gu = oT
	goto fg
fh:
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = gu
	goto I
fi:
	gz = ai
	goto J
e4:
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = bN
	dA = bN
	dB = aO
	goto l
b7:
	o9 = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	bO = o9
	goto b8
b9:
	dr = 0
	pb = m.G1
	if pb == 2 {
		goto fj
	}
	ak = bO
	dt = dr
	du = dr
fk:
	pj = m.G1
	if pj == 2 {
		goto fl
	}
	dv = dr
fm:
	pq = m.G1
	gA = 0
	if base.B2i32(pq == gA)|base.B2i32(dv == gA) != 0 {
		goto fn
	}
	al = du
fo:
	pt = m.G1
	if pt == 0 {
		goto fp
	}
	dw = dt
fq:
	pu = m.G1
	if pu == 0 {
		goto fr
	}
	bP = ak
	gJ = dw
fs:
	pv = m.G1
	if base.B2i32(pv == 0)|base.B2i32(dv == 1) != 0 {
		goto ft
	}
	gK = bP
fu:
	py = m.G1
	if py == 0 {
		goto fv
	}
L:
	pz = m.G1
	if pz == 0 {
		goto fw
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	pJ = m.G1
	if pJ == 1 {
		h = e
		i = v
		j = B
		k = aj
		l = bO
		n = c
		o = C
		p = G
		q = D
		r = E
		s = H
		t = 25
		goto a
	}
	bQ = gP
	goto ca
fj:
	pc = m.G2
	pd = m.G2
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	*(*int32)(unsafe.Add(a, uint32(pc))) = pe - 12
	pf = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(pf)))
	pg = *(*int32)(unsafe.Add(a, uint32(ds)))
	ph = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	pi = *(*int32)(unsafe.Add(a, uint32(ds)+8))
	ak = pg
	dt = ph
	du = pi
	goto fk
N:
	pA = m.G2
	pB = *(*int32)(unsafe.Add(a, uint32(pA)))
	*(*int32)(unsafe.Add(a, uint32(pB))) = gO
	pC = m.G2
	pD = m.G2
	pE = *(*int32)(unsafe.Add(a, uint32(pD)))
	*(*int32)(unsafe.Add(a, uint32(pC))) = pE + 4
	pF = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(pF)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = gL
	*(*int32)(unsafe.Add(a, uint32(dz)+4)) = gM
	*(*int32)(unsafe.Add(a, uint32(dz)+8)) = gN
	pG = m.G2
	pH = m.G2
	pI = *(*int32)(unsafe.Add(a, uint32(pH)))
	*(*int32)(unsafe.Add(a, uint32(pG))) = pI + 12
	gP = 0
	goto M
fl:
	pk = m.G2
	pl = m.G2
	pm = *(*int32)(unsafe.Add(a, uint32(pl)))
	*(*int32)(unsafe.Add(a, uint32(pk))) = pm - 4
	pn = m.G2
	po = *(*int32)(unsafe.Add(a, uint32(pn)))
	pp = *(*int32)(unsafe.Add(a, uint32(po)))
	dv = pp
	goto fm
fn:
	m.StepsLeft = b - 1
	pr = Fn4592(m, 16)
	a = m.M
	b = m.StepsLeft
	ps = m.G1
	if ps == 1 {
		gL = ak
		gM = dt
		gN = du
		gO = 0
		goto N
	}
	al = pr
	goto fo
fp:
	g7 = 0
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = g7
	*(*int64)(unsafe.Add(a, uint32(al))) = g7
	dw = base.B2i32(ak <= 0)
	goto fq
fr:
	if dw != 0 {
		goto L
	}
	dx = 2
	gB = 3
	gC = int32(uint32(ak) >> (uint(gB) % 32))
	gD = gC | int32(uint32(int32(uint32(ak)>>(uint(dx)%32))|ak|gC)>>(uint(dx)%32))
	gE = 4
	gF = gD | int32(uint32(gD)>>(uint(gE)%32))
	gG = gF | int32(uint32(gF)>>8)
	gH = int32(uint32(gG) >> 16)
	gI = (gG|gH)<<(uint(dx)%32) + gE
	*(*int32)(unsafe.Add(a, uint32(al))) = gI
	bP = gI << (uint(gB) % 32)
	gJ = gH
	goto fs
ft:
	dy = 1
	m.StepsLeft = b - 1
	pw = Fn4475(m, dy, bP)
	a = m.M
	b = m.StepsLeft
	px = m.G1
	if px == dy {
		gL = bP
		gM = gJ
		gN = al
		gO = dy
		goto N
	}
	gK = pw
	goto fu
fv:
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = gK
	goto L
fw:
	gP = al
	goto M
cb:
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = bQ
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = bQ
	aQ = w + 8
	goto cc
cd:
	m.StepsLeft = b - 1
	Fn7978(m, aj, 1816, aQ)
	a = m.M
	b = m.StepsLeft
	pM = m.G1
	if pM == 1 {
		h = e
		i = v
		j = B
		k = aj
		l = aQ
		n = c
		o = C
		p = G
		q = D
		r = E
		s = H
		t = 26
		goto a
	}
	goto ce
cg:
	gS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = gS
	gT = gS
	goto ch
ci:
	pQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = pQ
	dC = *(*int32)(unsafe.Add(a, uint32(e+60)))
	*(*int32)(unsafe.Add(a, uint32(v)+44)) = dC
	aR = dC
	bR = base.B2i32(dC == 0)
	goto cj
ck:
	if bR != 0 {
		aS = bR
		goto m
	}
	dD = aR & 3
	if dD != 0 {
		aS = dD
		goto m
	}
	dE = dD
	goto cl
cm:
	m.StepsLeft = b - 1
	Fn4467(m, e, aR)
	a = m.M
	b = m.StepsLeft
	pT = m.G1
	if pT == 1 {
		h = e
		i = v
		j = B
		k = aR
		l = dE
		n = c
		o = C
		p = G
		q = D
		r = E
		s = H
		t = 27
		goto a
	}
	goto cn
co:
	dF = *(*int32)(unsafe.Add(a, uint32(e+68)))
	*(*int32)(unsafe.Add(a, uint32(v)+52)) = dF
	bS = base.B2i32(dF == 0)
	as = dF
	goto cp
cq:
	if bS != 0 {
		bT = bS
		goto n
	}
	dG = as & 3
	if dG != 0 {
		bT = dG
		goto n
	}
	dH = dG
	goto cr
cs:
	m.StepsLeft = b - 1
	Fn4467(m, e, as)
	a = m.M
	b = m.StepsLeft
	pX = m.G1
	if pX == 1 {
		h = e
		i = dH
		j = B
		k = as
		l = aS
		n = c
		o = C
		p = G
		q = D
		r = E
		s = H
		t = 28
		goto a
	}
	goto ct
cu:
	if G != 0 {
		aT = bT
		aU = as
		aV = aS
		aW = G
		aX = H
		goto b
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(e)))
	R = pZ
	gU = G
fx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = R & -16385
	p0 = base.B2i32(bU == R)
	if bU == R {
		aT = R
		aU = p0
		aV = bU
		aW = gU
		aX = H
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	gV = base.B2i32(W == R)
	if W == R {
		goto fy
	}
	gW = W
fz:
	*(*int32)(unsafe.Add(a, uint32(e))) = gW
	p1 = base.B2i32(R != W)
	if R != W {
		R = W
		gU = gV
		goto fx
	}
	gX = W
	gY = W
	gZ = p1
	g0 = gV
	goto cv
fy:
	gW = bU
	goto fz
cw:
	dI = B + 1
	g1 = *(*int32)(unsafe.Add(a, uint32(D)))
	p3 = base.B2i32(uint32(dI) < uint32(g1))
	if uint32(dI) < uint32(g1) {
		fT = p3
		fU = aT
		B = dI
		bz = aU
		bA = aV
		aH = aW
		V = aX
		goto br
	}
	goto c
cx:
	m.G0 = w + 16
	m.StepsLeft = b
	return c
}
func Fn5549(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, dQ, dR, dS, dT, dU, y, dV, dW, dX, dY, dZ, d0, d1, d2, d3 int32
	var d4, d5, d6, d7, d8, d9, ea, eb, ec, x, d, c, B, Q, h, az int32
	var z, T, f, bx, ci, by, cj, bz, bA, bB, aA, ed, ee, ef, eg, eh int32
	var ei, ej, g, ek, el, ck, aB, e, em, en, cl, cm, eo, cn, co, cp int32
	var aC, aD, H, ab, aE, N, ep, cq, cr, eq, er, ac, es, bC, cs, et int32
	var eu, C, aF, aG, J, ev, bD, ew, ex, ad, ey, ct, cu, ez, eA, eB int32
	var aH, aI, aJ, eC, cv, eD, eE, ae, eF, cw, eG, eH, aK, aL, aM, eI int32
	var cx, eJ, eK, af, eL, cy, cz, cA, eM, eN, eO, aN, aO, bE, eP, cB int32
	var eQ, eR, ag, eS, cC, eT, eU, aP, U, V, eV, cD, eW, eX, ah, eY int32
	var bF, eZ, e0, aQ, aR, ai, aS, e1, cE, e2, e3, bG, e4, cF, cG, cH int32
	var bH, bI, bJ, bK, e5, e6, cI, e7, aT, aU, aV, e8, cJ, e9, fa, cK int32
	var fb, cL, W, cM, cN, D, cO, E, bL, fc, cP, bM, bN, cQ, cR, fd int32
	var cS, cT, fe, ff, aW, aX, aY, aj, F, G, fg, cU, fh, fi, ak, fj int32
	var cV, cW, fk, fl, fm, al, am, bO, aZ, fn, cX, fo, fp, fq, bP, fr int32
	var X, fs, ft, fu, cY, a0, bQ, a1, fv, cZ, fw, fx, an, fy, bR, c0 int32
	var c1, fz, fA, O, a2, ao, a3, fB, c2, c3, fC, fD, ap, fE, c4, c5 int32
	var a4, bS, fF, fG, fH, a5, a6, a7, fI, c6, fJ, fK, aq, fL, bT, c7 int32
	var c8, c9, da, a8, K, a9, fM, fN, ar, db, fO, dc, fP, fQ, fR, fS int32
	var fT, bU, fU, fV, fW, ba, R, dd, fX, fY, fZ, f0, f1, f2, f3, bb int32
	var f4, f5, bV, I, f6, de, bW, f7, df, f8, f9, bc, ga, gb, gc, bd int32
	var gd, ge, dg, gf, bX, gg, be, bY, gh, gi, gj, dh, gk, bZ, b0, b1 int32
	var gl, gm, gn, gp, gq, gr, b2, gs, gt, gu, di, gv, bf, gw, bg, gx int32
	var gy, dj, dk, gz, gA, dl, gB, bh, bi, bj, bk, gC, dm, dn, gD, gE int32
	var as, gF, b3, do, dp, dq, gG, gH, gI, gJ, Y, at, bl, au, P, gK int32
	var dr, gL, gM, gN, b4, gO, bm, gP, b5, ds, gQ, gR, Z, gS, dt, b6 int32
	var bn, b7, b8, gT, gU, du, dv, bo, bp, bq, b9, gV, dw, gW, gX, av int32
	var gY, ca, cb, dx, dy, dz, dA, dB, dC, dD, cc, cd, gZ, dE, g0, g1 int32
	var aa, br, bs, g2, dF, g3, g4, aw, g5, ce, dG, g6, dH, dI, S, bt int32
	var bu, cf, bv, g7, dJ, g8, g9, ax, ha, cg, hb, hc, bw, ch, dK, hd int32
	var dL, he, hf, ay, hg, dM, dN, dO, dP, hh, i, j, k, l, n, o int32
	var p, q, r, s, t, u, v, w, hi, hj, hk, hl, hm, hn, A, ho int32
	var hp, hq int32
	L = 0
	dQ = m.G1
	if dQ == 2 {
		goto e
	}
	x = l0
	d = l1
	c = l2
	B = l3
	Q = l4
	h = l5
	az = l6
	z = l7
	T = l8
	f = l9
	bx = L
	ci = L
	by = L
	cj = L
	bz = L
	bA = L
	bB = L
	aA = L
f:
	ed = m.G1
	if ed == 2 {
		goto g
	}
	g = L
h:
	ek = m.G1
	if ek == 0 {
		goto i
	}
	aB = ci
	e = cj
j:
	em = m.G1
	if em == 0 {
		goto k
	}
	aC = bx
	aD = aB
	H = by
	ab = bz
	aE = bA
	N = bB
l:
	ep = m.G1
	cq = 0
	if base.B2i32(ep == cq)|base.B2i32(g == cq) != 0 {
		goto m
	}
	ac = aD
n:
	es = m.G1
	if es == 0 {
		goto o
	}
	C = aC
	aF = ac
	aG = aE
	J = aA
p:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(g == 1) != 0 {
		goto q
	}
	ad = aF
r:
	ey = m.G1
	if ey == 0 {
		goto s
	}
	aH = ad
	aI = ab
	aJ = aG
t:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(g == 2) != 0 {
		goto u
	}
	ae = aH
v:
	eF = m.G1
	if eF == 0 {
		goto w
	}
	aK = ae
	aL = aI
	aM = aJ
x:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(g == 3) != 0 {
		goto y
	}
	af = aK
z:
	eL = m.G1
	if eL == 0 {
		goto A
	}
	aN = af
	aO = aL
	bE = aM
B:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(g == 4) != 0 {
		goto C
	}
	ag = aN
D:
	eS = m.G1
	if eS == 0 {
		goto E
	}
	aP = ag
	U = aO
	V = bE
F:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(g == 5) != 0 {
		goto G
	}
	ah = aP
H:
	eY = m.G1
	if eY == 0 {
		goto I
	}
	aQ = C
	aR = ah
	ai = H
	aS = N
J:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(g == 6) != 0 {
		goto K
	}
	bG = aQ
L:
	e4 = m.G1
	if e4 == 0 {
		W = bG
		cM = ai
		cN = U
		D = V
		cO = aS
		E = J
		bL = Q
		goto M
	}
	cF = bG
	cG = aR
	cH = ai
	bH = U
	bI = V
	bJ = aS
	bK = J
N:
	e5 = m.G1
	if e5 == 0 {
		goto O
	}
	aT = cF
	aU = cG
	aV = cH
P:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(g == 7) != 0 {
		goto Q
	}
	cK = aT
R:
	fb = m.G1
	if fb != 0 {
		goto S
	}
	cL = B
T:
	W = cK
	cM = aV
	cN = bH
	D = bI
	cO = bJ
	E = bK
	bL = cL
M:
	fc = m.G1
	if fc == 0 {
		goto U
	}
	aW = B
	aX = W
	aY = bL
	aj = cM
	F = cN
	G = cO
V:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(g == 8) != 0 {
		goto W
	}
	ak = aW
X:
	fj = m.G1
	if fj == 0 {
		goto Y
	}
	al = ak
	am = aX
	bO = aY
	aZ = aj
Z:
	fn = m.G1
	if al != 0 {
		goto aa
	}
	cX = 1
ab:
	if cX != 0 {
		goto ac
	}
	X = al
ad:
	fs = m.G1
	if fs == 0 {
		goto ae
	}
	a0 = X
	bQ = bO
	a1 = aZ
af:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(g == 10) != 0 {
		goto ag
	}
	an = am
ah:
	fy = m.G1
	if fy == 0 {
		goto ai
	}
	O = a0
	a2 = an
	ao = bQ
	a3 = a1
aj:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(g == 11) != 0 {
		goto ak
	}
	ap = a2
al:
	fE = m.G1
	if fE == 0 {
		goto am
	}
	a4 = ap
	bS = a3
an:
	fF = m.G1
	if fF == 0 {
		goto ao
	}
	a5 = a4
	a6 = ao
	a7 = bS
ap:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(g == 12) != 0 {
		goto aq
	}
	aq = a5
ar:
	fL = m.G1
	if fL == 0 {
		goto as
	}
	c8 = O
	c9 = a7
at:
	da = c8
	a8 = aq
	K = a6
	a9 = c9
au:
	fM = m.G1
	fN = m.G1
	if fN != 0 {
		goto av
	}
	ar = base.B2i32(z == 0)
aw:
	if ar != 0 {
		goto ax
	}
	db = 1
ay:
	if db != 0 {
		goto az
	}
	dj = ar
	dk = z
aA:
	gz = m.G1
	if gz == 0 {
		goto aB
	}
	bh = dj
	bi = dk
	bj = a8
	bk = a9
aC:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(g == 15) != 0 {
		goto aD
	}
	as = bj
aE:
	gF = m.G1
	if gF == 0 {
		goto aF
	}
	Y = bh
	at = h
	bl = bi
	au = as
	P = bk
aG:
	gK = m.G1
	if au != 0 {
		goto aH
	}
	dr = 1
aI:
	if dr != 0 {
		goto aJ
	}
	bm = au
aK:
	gP = m.G1
	if base.B2i32(gP == 0)|base.B2i32(g == 17) != 0 {
		goto aL
	}
	Z = bm
aM:
	gS = m.G1
	if gS == 0 {
		goto aN
	}
	bn = Y
	b7 = at
	b8 = bl
aO:
	gT = m.G1
	if gT == 0 {
		goto aP
	}
	bo = bn
	bp = b7
	bq = b8
	b9 = Z
aQ:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(g == 18) != 0 {
		goto aR
	}
	av = bo
aS:
	gY = m.G1
	if gY == 0 {
		goto aT
	}
	dy = bp
	dz = f
	dA = b9
aU:
	dB = av
	dC = dy
	dD = bq
	cc = dz
	cd = dA
aV:
	gZ = m.G1
	if gZ == 0 {
		goto aW
	}
	aa = dB
	br = dC
	bs = dD
aX:
	g2 = m.G1
	if base.B2i32(g2 == 0)|base.B2i32(g == 19) != 0 {
		goto aY
	}
	aw = cd
aZ:
	g5 = m.G1
	if g5 == 0 {
		goto a0
	}
	S = d
	bt = br
	bu = bs
	cf = cc
	bv = aw
a1:
	g7 = m.G1
	if base.B2i32(g7 == 0)|base.B2i32(g == 20) != 0 {
		goto a2
	}
	ax = bv
a3:
	ha = m.G1
	if ha == 0 {
		goto a4
	}
	bw = c
	ch = aa
	dK = cf
a5:
	hd = m.G1
	if base.B2i32(hd == 0)|base.B2i32(g == 21) != 0 {
		goto a6
	}
	ay = bw
a7:
	hg = m.G1
	if hg == 0 {
		goto a8
	}
a9:
	m.StepsLeft = b
	return
e:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 72
	dU = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dU)))
	dV = *(*int32)(unsafe.Add(a, uint32(y)))
	dW = *(*int32)(unsafe.Add(a, uint32(y)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dY = *(*int32)(unsafe.Add(a, uint32(y)+16))
	dZ = *(*int32)(unsafe.Add(a, uint32(y)+20))
	d0 = *(*int32)(unsafe.Add(a, uint32(y)+24))
	d1 = *(*int32)(unsafe.Add(a, uint32(y)+28))
	d2 = *(*int32)(unsafe.Add(a, uint32(y)+32))
	d3 = *(*int32)(unsafe.Add(a, uint32(y)+36))
	d4 = *(*int32)(unsafe.Add(a, uint32(y)+40))
	d5 = *(*int32)(unsafe.Add(a, uint32(y)+44))
	d6 = *(*int32)(unsafe.Add(a, uint32(y)+48))
	d7 = *(*int32)(unsafe.Add(a, uint32(y)+52))
	d8 = *(*int32)(unsafe.Add(a, uint32(y)+56))
	d9 = *(*int32)(unsafe.Add(a, uint32(y)+60))
	ea = *(*int32)(unsafe.Add(a, uint32(y)+64))
	eb = *(*int32)(unsafe.Add(a, uint32(y)+68))
	ec = *(*int32)(unsafe.Add(a, uint32(y)+4))
	x = dV
	d = ec
	c = dW
	B = dX
	Q = dY
	h = dZ
	az = d0
	z = d1
	T = d2
	f = d3
	bx = d4
	ci = d5
	by = d6
	cj = d7
	bz = d8
	bA = d9
	bB = ea
	aA = eb
	goto f
a:
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = w
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm + 4
	hn = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(A))) = x
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = az
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = T
	*(*int32)(unsafe.Add(a, uint32(A)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(A)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(A)+44)) = q
	*(*int32)(unsafe.Add(a, uint32(A)+48)) = r
	*(*int32)(unsafe.Add(a, uint32(A)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(A)+56)) = s
	*(*int32)(unsafe.Add(a, uint32(A)+60)) = t
	*(*int32)(unsafe.Add(a, uint32(A)+64)) = u
	*(*int32)(unsafe.Add(a, uint32(A)+68)) = v
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq + 72
	m.StepsLeft = b
	return
g:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 4
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	g = ej
	goto h
i:
	el = m.G0
	ck = el - 208
	m.G0 = ck
	aB = base.B2i32(f == 0)
	e = ck
	goto j
k:
	if aB != 0 {
		cF = bx
		cG = aB
		cH = by
		bH = bz
		bI = bA
		bJ = bB
		bK = aA
		goto N
	}
	if c != 0 {
		goto ba
	}
	cl = -1
bb:
	cm = c + 20
	eo = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = 1
	co = T << (uint(cn) % 32)
	cp = co | cn
	*(*int32)(unsafe.Add(a, uint32(e)+176)) = cp
	aC = cl
	aD = eo
	H = cm
	ab = cp
	aE = e + 176
	N = co
	goto l
ba:
	en = *(*int32)(unsafe.Add(a, uint32(c)))
	cl = en >> 15
	goto bb
m:
	cr = 1
	m.StepsLeft = b - 1
	eq = Fn5417(m, x, aC, aD, 59, cr, aE)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == cr {
		i = d
		j = c
		k = B
		l = h
		n = z
		o = f
		p = aC
		q = aD
		r = H
		s = ab
		t = aE
		u = N
		v = aA
		w = 0
		goto a
	}
	ac = eq
	goto n
o:
	bC = d + 12
	cs = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(ac+8))) = cs
	*(*int32)(unsafe.Add(a, uint32(bC))) = ac
	*(*int32)(unsafe.Add(a, uint32(cs+4))) = ac
	et = *(*int32)(unsafe.Add(a, uint32(c)))
	eu = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(e)+160)) = B
	C = bC
	aF = et >> 15
	aG = eu
	J = e + 160
	goto p
q:
	bD = 1
	m.StepsLeft = b - 1
	ew = Fn5417(m, x, aF, aG, 82, bD, J)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == bD {
		i = d
		j = c
		k = B
		l = h
		n = z
		o = f
		p = C
		q = aF
		r = H
		s = ab
		t = aG
		u = N
		v = J
		w = bD
		goto a
	}
	ad = ew
	goto r
s:
	ct = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(ad+8))) = ct
	*(*int32)(unsafe.Add(a, uint32(C))) = ad
	*(*int32)(unsafe.Add(a, uint32(ct+4))) = ad
	cu = B + 28
	ez = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = ez + 1
	eA = *(*int32)(unsafe.Add(a, uint32(H)))
	eB = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = ab
	aH = eA
	aI = eB >> 15
	aJ = e + 144
	goto t
u:
	cv = 1
	m.StepsLeft = b - 1
	eD = Fn5417(m, x, aI, aH, 59, cv, aJ)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == cv {
		i = d
		j = c
		k = B
		l = h
		n = z
		o = f
		p = C
		q = aH
		r = H
		s = aI
		t = aJ
		u = N
		v = J
		w = 2
		goto a
	}
	ae = eD
	goto v
w:
	cw = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(ae+8))) = cw
	*(*int32)(unsafe.Add(a, uint32(C))) = ae
	*(*int32)(unsafe.Add(a, uint32(cw+4))) = ae
	eG = *(*int32)(unsafe.Add(a, uint32(c)))
	eH = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = h
	aK = eG >> 15
	aL = eH
	aM = e + 128
	goto x
y:
	cx = 1
	m.StepsLeft = b - 1
	eJ = Fn5417(m, x, aK, aL, 15, cx, aM)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == cx {
		i = d
		j = c
		k = B
		l = h
		n = z
		o = f
		p = C
		q = aK
		r = H
		s = aL
		t = aM
		u = N
		v = J
		w = 3
		goto a
	}
	af = eJ
	goto z
A:
	cy = af + 8
	cz = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cz
	*(*int32)(unsafe.Add(a, uint32(C))) = af
	*(*int32)(unsafe.Add(a, uint32(cz+4))) = af
	cA = h + 28
	eM = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = eM + 1
	eN = *(*int32)(unsafe.Add(a, uint32(H)))
	eO = *(*int32)(unsafe.Add(a, uint32(c)))
	aN = eO >> 15
	aO = eN
	bE = cy
	goto B
C:
	cB = 0
	m.StepsLeft = b - 1
	eQ = Fn5414(m, x, aN, aO, 9, cB, cB)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		i = d
		j = c
		k = B
		l = h
		n = z
		o = f
		p = C
		q = aN
		r = H
		s = aO
		t = bE
		u = N
		v = J
		w = 4
		goto a
	}
	ag = eQ
	goto D
E:
	cC = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(ag+8))) = cC
	*(*int32)(unsafe.Add(a, uint32(C))) = ag
	*(*int32)(unsafe.Add(a, uint32(cC+4))) = ag
	eT = *(*int32)(unsafe.Add(a, uint32(H)))
	eU = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = N - 1
	aP = eT
	U = eU >> 15
	V = e + 112
	goto F
G:
	cD = 1
	m.StepsLeft = b - 1
	eW = Fn5417(m, x, U, aP, 59, cD, V)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == cD {
		i = d
		j = c
		k = B
		l = h
		n = z
		o = f
		p = C
		q = aP
		r = H
		s = U
		t = V
		u = N
		v = J
		w = 5
		goto a
	}
	ah = eW
	goto H
I:
	bF = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(ah+8))) = bF
	*(*int32)(unsafe.Add(a, uint32(C))) = ah
	*(*int32)(unsafe.Add(a, uint32(bF+4))) = ah
	eZ = *(*int32)(unsafe.Add(a, uint32(H)))
	e0 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = Q
	aQ = eZ
	aR = e0 >> 15
	ai = e + 96
	aS = bF
	goto J
K:
	cE = 1
	m.StepsLeft = b - 1
	e2 = Fn5417(m, x, aR, aQ, 23, cE, ai)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == cE {
		i = d
		j = c
		k = B
		l = h
		n = z
		o = f
		p = aQ
		q = aR
		r = ai
		s = U
		t = V
		u = aS
		v = J
		w = 6
		goto a
	}
	bG = e2
	goto L
O:
	if c != 0 {
		goto bc
	}
	cI = -1
bd:
	e7 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = B
	aT = cI
	aU = e + 192
	aV = e7
	goto P
bc:
	e6 = *(*int32)(unsafe.Add(a, uint32(c)))
	cI = e6 >> 15
	goto bd
Q:
	cJ = 1
	m.StepsLeft = b - 1
	e9 = Fn5417(m, x, aT, aV, 23, cJ, aU)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == cJ {
		i = d
		j = c
		k = B
		l = h
		n = z
		o = f
		p = aT
		q = aU
		r = aV
		s = bH
		t = bI
		u = bJ
		v = bK
		w = 7
		goto a
	}
	cK = e9
	goto R
S:
	cL = aU
	goto T
U:
	cP = 8
	bM = d + 12
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(W+cP))) = bN
	cQ = 4
	*(*int32)(unsafe.Add(a, uint32(bN+cQ))) = W
	*(*int32)(unsafe.Add(a, uint32(bM))) = B
	*(*int32)(unsafe.Add(a, uint32(B+cP))) = W
	cR = bL + 28
	fd = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = fd + 1
	*(*int32)(unsafe.Add(a, uint32(cR))) = cS
	*(*int32)(unsafe.Add(a, uint32(W+cQ))) = B
	cT = c + 20
	fe = *(*int32)(unsafe.Add(a, uint32(cT)))
	ff = *(*int32)(unsafe.Add(a, uint32(c)))
	aW = ff >> 15
	aX = cT
	aY = fe
	aj = bM
	F = cS
	G = bN
	goto V
W:
	cU = 0
	m.StepsLeft = b - 1
	fh = Fn5414(m, x, aW, aY, 18, cU, cU)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		i = d
		j = c
		k = aW
		l = h
		n = z
		o = f
		p = aX
		q = aY
		r = aj
		s = F
		t = D
		u = G
		v = E
		w = 8
		goto a
	}
	ak = fh
	goto X
Y:
	cV = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak+8))) = cV
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	cW = cV + 4
	*(*int32)(unsafe.Add(a, uint32(cW))) = ak
	fk = *(*int32)(unsafe.Add(a, uint32(c)))
	fl = *(*int32)(unsafe.Add(a, uint32(aX)))
	fm = *(*int32)(unsafe.Add(a, _consts[27]))
	al = fm
	am = fl
	bO = cW
	aZ = fk
	goto Z
aa:
	cX = fn
	goto ab
ac:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(g == 9) != 0 {
		goto be
	}
	bP = al
bf:
	fr = m.G1
	if fr == 0 {
		goto bg
	}
bh:
	X = bP
	goto ad
be:
	m.StepsLeft = b - 1
	fp = Fn7939(m, 16796987, 11)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		i = d
		j = c
		k = al
		l = h
		n = z
		o = f
		p = am
		q = bO
		r = aZ
		s = F
		t = D
		u = G
		v = E
		w = 9
		goto a
	}
	bP = fp
	goto bf
bg:
	*(*int32)(unsafe.Add(a, _consts[27])) = bP
	goto bh
ae:
	ft = base.B2i32(X&1 == 0)
	if X&1 == 0 {
		goto bi
	}
	cY = X<<8 | 14
bj:
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = cY
	a0 = e + 80
	bQ = ft
	a1 = aZ >> 15
	goto af
bi:
	m.StepsLeft = b - 1
	fu = Fn7945(m, X)
	a = m.M
	b = m.StepsLeft
	cY = fu
	goto bj
ag:
	cZ = 1
	m.StepsLeft = b - 1
	fw = Fn5417(m, x, a1, am, 7, cZ, a0)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == cZ {
		i = d
		j = c
		k = a0
		l = h
		n = z
		o = f
		p = am
		q = bQ
		r = a1
		s = F
		t = D
		u = G
		v = E
		w = 10
		goto a
	}
	an = fw
	goto ah
ai:
	bR = d + 12
	c0 = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(an+8))) = c0
	*(*int32)(unsafe.Add(a, uint32(bR))) = an
	*(*int32)(unsafe.Add(a, uint32(c0+4))) = an
	c1 = c + 20
	fz = *(*int32)(unsafe.Add(a, uint32(c1)))
	fA = *(*int32)(unsafe.Add(a, uint32(c)))
	O = bR
	a2 = fA >> 15
	ao = c1
	a3 = fz
	goto aj
ak:
	c2 = 0
	c3 = 1
	m.StepsLeft = b - 1
	fC = Fn5455(m, x, a2, a3, 157, 3, c2, c3, c2)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == c3 {
		i = d
		j = c
		k = O
		l = h
		n = z
		o = f
		p = a2
		q = ao
		r = a3
		s = F
		t = D
		u = G
		v = E
		w = 11
		goto a
	}
	ap = fC
	goto al
am:
	c4 = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(ap+8))) = c4
	*(*int32)(unsafe.Add(a, uint32(O))) = ap
	c5 = c4 + 4
	*(*int32)(unsafe.Add(a, uint32(c5))) = ap
	a4 = base.B2i32(f == 0)
	bS = c5
	goto an
ao:
	if a4 != 0 {
		da = O
		a8 = a4
		K = ao
		a9 = bS
		goto au
	}
	fG = *(*int32)(unsafe.Add(a, uint32(ao)))
	fH = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = T<<1 + 3
	a5 = fG
	a6 = fH >> 15
	a7 = e - -64
	goto ap
aq:
	c6 = 1
	m.StepsLeft = b - 1
	fJ = Fn5417(m, x, a6, a5, 60, c6, a7)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == c6 {
		i = d
		j = c
		k = O
		l = h
		n = z
		o = f
		p = a5
		q = a6
		r = a7
		s = F
		t = D
		u = G
		v = E
		w = 12
		goto a
	}
	aq = fJ
	goto ar
as:
	bT = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(aq+8))) = bT
	*(*int32)(unsafe.Add(a, uint32(O))) = aq
	c7 = bT + 4
	*(*int32)(unsafe.Add(a, uint32(c7))) = aq
	c8 = c7
	c9 = bT
	goto at
av:
	ar = da
	goto aw
ax:
	db = fM
	goto ay
az:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(g == 13) != 0 {
		goto bk
	}
	bf = ar
bl:
	gw = m.G1
	if gw != 0 {
		goto bm
	}
	bg = T + 1
bn:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(g == 14) != 0 {
		goto bo
	}
bp:
	dj = bf
	dk = bg
	goto aA
bk:
	dc = 0
	fP = m.G1
	if fP == 2 {
		goto bq
	}
	ba = 16796963
	R = 35
	dd = dc
br:
	fX = m.G1
	if fX == 2 {
		goto bs
	}
	bb = dc
bt:
	f4 = m.G1
	if f4 == 0 {
		goto bu
	}
	I = dd
bv:
	f6 = m.G1
	if f6 == 0 {
		goto bw
	}
	bW = ba
bx:
	f7 = m.G1
	df = 0
	if base.B2i32(f7 == df)|base.B2i32(bb == df) != 0 {
		goto by
	}
bz:
	f9 = m.G1
	if f9 == 0 {
		goto bA
	}
	bc = bW
c:
	ga = m.G1
	if ga == 0 {
		goto bB
	}
	bd = bc
bC:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(bb == 1) != 0 {
		goto bD
	}
	bX = bd
bE:
	gg = m.G1
	if gg == 0 {
		goto bF
	}
	be = bX
	bY = R
bG:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(bb == 2) != 0 {
		goto bH
	}
	dh = be
bI:
	gk = m.G1
	if gk == 0 {
		goto bJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	gv = m.G1
	if gv == 1 {
		i = d
		j = c
		k = ar
		l = h
		n = z
		o = f
		p = a8
		q = K
		r = a9
		s = F
		t = D
		u = G
		v = E
		w = 13
		goto a
	}
	bf = di
	goto bl
bq:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 12
	fT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fU = *(*int32)(unsafe.Add(a, uint32(bU)))
	fV = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	fW = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	ba = fU
	R = fW
	dd = fV
	goto br
b:
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = b1
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + 4
	gr = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = bZ
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = b0
	*(*int32)(unsafe.Add(a, uint32(b2)+8)) = I
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu + 12
	di = 0
	goto d
bs:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 4
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	bb = f3
	goto bt
bu:
	f5 = m.G0
	bV = f5 - 32
	m.G0 = bV
	*(*int32)(unsafe.Add(a, uint32(bV)+12)) = 1610612736
	I = bV
	goto bv
bw:
	if ba != 0 {
		bc = ba
		goto c
	}
	de = 17013876
	if R == 0 {
		bc = de
		goto c
	}
	bW = de
	goto bx
by:
	m.StepsLeft = b - 1
	Fn4017(m, 16908895, 755, 16820388, 16952126)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		bZ = bW
		b0 = R
		b1 = 0
		goto b
	}
	goto bz
bA:
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = bc
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = R
	gb = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = gb
	gc = 0
	*(*uint16)(unsafe.Add(a, uint32(I)+30)) = uint16(gc)
	bd = I + 4
	goto bC
bD:
	m.StepsLeft = b - 1
	ge = Fn7529(m, bd)
	a = m.M
	b = m.StepsLeft
	dg = 1
	gf = m.G1
	if gf == dg {
		bZ = bd
		b0 = R
		b1 = dg
		goto b
	}
	bX = ge
	goto bE
bF:
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = bX
	be = I + 4
	bY = I + 30
	goto bG
bH:
	m.StepsLeft = b - 1
	gi = Fn7513(m, 18726576, be, bY)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == 1 {
		bZ = be
		b0 = bY
		b1 = 2
		goto b
	}
	dh = gi
	goto bI
bJ:
	m.G0 = I + 32
	di = dh
	goto d
bm:
	bg = z
	goto bn
bo:
	m.StepsLeft = b - 1
	Fn5552(m, x, d, c, bf, bg)
	a = m.M
	b = m.StepsLeft
	gy = m.G1
	if gy == 1 {
		i = d
		j = c
		k = bf
		l = h
		n = bg
		o = f
		p = a8
		q = K
		r = a9
		s = F
		t = D
		u = G
		v = E
		w = 14
		goto a
	}
	goto bp
aB:
	gA = *(*int32)(unsafe.Add(a, uint32(c)))
	dl = c + 20
	gB = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = h
	bh = gA >> 15
	bi = e + 48
	bj = gB
	bk = dl
	goto aC
aD:
	dm = 15
	dn = 1
	m.StepsLeft = b - 1
	gD = Fn5417(m, x, bh, bj, dm, dn, bi)
	a = m.M
	b = m.StepsLeft
	gE = m.G1
	if gE == dn {
		i = d
		j = c
		k = bh
		l = h
		n = bi
		o = f
		p = bj
		q = K
		r = bk
		s = F
		t = D
		u = G
		v = E
		w = dm
		goto a
	}
	as = gD
	goto aE
aF:
	b3 = d + 12
	do = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(as+8))) = do
	*(*int32)(unsafe.Add(a, uint32(b3))) = as
	dp = do + 4
	*(*int32)(unsafe.Add(a, uint32(dp))) = as
	dq = h + 28
	gG = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = gG + 1
	gH = *(*int32)(unsafe.Add(a, uint32(bk)))
	gI = *(*int32)(unsafe.Add(a, _consts[28]))
	gJ = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = b3
	at = gJ >> 15
	bl = dp
	au = gI
	P = gH
	goto aG
aH:
	dr = gK
	goto aI
aJ:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(g == 16) != 0 {
		goto bK
	}
	b4 = au
bL:
	gO = m.G1
	if gO == 0 {
		goto bM
	}
bN:
	bm = b4
	goto aK
bK:
	m.StepsLeft = b - 1
	gM = Fn7939(m, 16796987, 11)
	a = m.M
	b = m.StepsLeft
	gN = m.G1
	if gN == 1 {
		i = d
		j = c
		k = Y
		l = at
		n = bl
		o = f
		p = au
		q = K
		r = P
		s = F
		t = D
		u = G
		v = E
		w = 16
		goto a
	}
	b4 = gM
	goto bL
bM:
	*(*int32)(unsafe.Add(a, _consts[28])) = b4
	goto bN
aL:
	b5 = 1
	ds = 0
	m.StepsLeft = b - 1
	gQ = Fn5455(m, x, at, P, bm, b5, ds, b5, ds)
	a = m.M
	b = m.StepsLeft
	gR = m.G1
	if gR == b5 {
		i = d
		j = c
		k = Y
		l = at
		n = bl
		o = f
		p = bm
		q = K
		r = P
		s = F
		t = D
		u = G
		v = E
		w = 17
		goto a
	}
	Z = gQ
	goto aM
aN:
	dt = Z + 8
	b6 = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = b6
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z
	*(*int32)(unsafe.Add(a, uint32(b6+4))) = Z
	bn = base.B2i32(f == 0)
	b7 = b6
	b8 = dt
	goto aO
aP:
	if bn != 0 {
		dB = bn
		dC = b7
		dD = b8
		cc = f
		cd = Z
		goto aV
	}
	gU = *(*int32)(unsafe.Add(a, uint32(c+20)))
	du = *(*int32)(unsafe.Add(a, uint32(c)))
	dv = 1
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = T<<(uint(dv)%32) | dv
	bo = gU
	bp = du >> 15
	bq = e + 32
	b9 = du
	goto aQ
aR:
	dw = 1
	m.StepsLeft = b - 1
	gW = Fn5417(m, x, bp, bo, 60, dw, bq)
	a = m.M
	b = m.StepsLeft
	gX = m.G1
	if gX == dw {
		i = d
		j = c
		k = bo
		l = bp
		n = bq
		o = f
		p = b9
		q = K
		r = P
		s = F
		t = D
		u = G
		v = E
		w = 18
		goto a
	}
	av = gW
	goto aS
aT:
	ca = d + 12
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(av+8))) = cb
	*(*int32)(unsafe.Add(a, uint32(ca))) = av
	dx = cb + 4
	*(*int32)(unsafe.Add(a, uint32(dx))) = av
	dy = dx
	dz = cb
	dA = ca
	goto aU
aW:
	dE = c + 20
	g0 = *(*int32)(unsafe.Add(a, uint32(dE)))
	g1 = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = dE
	br = g1 >> 15
	bs = g0
	goto aX
aY:
	dF = 0
	m.StepsLeft = b - 1
	g3 = Fn5414(m, x, br, bs, 18, dF, dF)
	a = m.M
	b = m.StepsLeft
	g4 = m.G1
	if g4 == 1 {
		i = d
		j = c
		k = aa
		l = br
		n = bs
		o = cc
		p = cd
		q = K
		r = P
		s = F
		t = D
		u = G
		v = E
		w = 19
		goto a
	}
	aw = g3
	goto aZ
a0:
	ce = d + 12
	dG = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(aw+8))) = dG
	*(*int32)(unsafe.Add(a, uint32(ce))) = aw
	*(*int32)(unsafe.Add(a, uint32(dG+4))) = aw
	g6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	dH = *(*int32)(unsafe.Add(a, uint32(c)))
	dI = 15
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = dI
	S = ce
	bt = dH >> (uint(dI) % 32)
	bu = e + 16
	cf = dH
	bv = g6
	goto a1
a2:
	dJ = 1
	m.StepsLeft = b - 1
	g8 = Fn5417(m, x, bt, bv, 66, dJ, bu)
	a = m.M
	b = m.StepsLeft
	g9 = m.G1
	if g9 == dJ {
		i = S
		j = c
		k = aa
		l = bt
		n = bu
		o = cf
		p = bv
		q = K
		r = P
		s = F
		t = D
		u = G
		v = E
		w = 20
		goto a
	}
	ax = g8
	goto a3
a4:
	cg = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(ax+8))) = cg
	*(*int32)(unsafe.Add(a, uint32(S))) = ax
	*(*int32)(unsafe.Add(a, uint32(cg+4))) = ax
	hb = *(*int32)(unsafe.Add(a, uint32(c)))
	hc = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	bw = hb >> 15
	ch = hc
	dK = cg
	goto a5
a6:
	dL = 1
	m.StepsLeft = b - 1
	he = Fn5417(m, x, bw, ch, 15, dL, e)
	a = m.M
	b = m.StepsLeft
	hf = m.G1
	if hf == dL {
		i = S
		j = bw
		k = ch
		l = bt
		n = bu
		o = dK
		p = ax
		q = K
		r = P
		s = F
		t = D
		u = G
		v = E
		w = 21
		goto a
	}
	ay = he
	goto a7
a8:
	dM = 8
	dN = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(ay+dM))) = dN
	dO = 4
	*(*int32)(unsafe.Add(a, uint32(dN+dO))) = ay
	*(*int32)(unsafe.Add(a, uint32(S))) = Q
	*(*int32)(unsafe.Add(a, uint32(Q+dM))) = ay
	dP = az + 28
	hh = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = hh + 1
	*(*int32)(unsafe.Add(a, uint32(ay+dO))) = Q
	m.G0 = e + 208
	goto a9
}
func Fn6447(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, gH, gI, gJ, gK, gL, O, gM, gN, gO, gP, gQ, gR, gS, gT, gU int32
	var gV, gW, gX, gY, a6, eq, er, W, ab, ac, E, F, es, ai, z, A int32
	var B, gZ, g0, g1, g2, g3, g4, g5, d, g6, g7, et, eu, ev, g8, g9 int32
	var bY, ew, a7, a8, a9, c, ha, ex, X, aD, ey, ez, eA, hb, hc, bZ int32
	var hd, eB, he, hf, hg, eC, hh, b0, eD, eE, hi, x, b1, ad, hj, eF int32
	var eG, hk, hl, hm, hn, ho, b2, hp, hq, hr, ba, ao, eH, hs, ht, hu int32
	var hv, hw, hx, hy, bb, hz, hA, b3, P, hB, eI, b4, hC, eJ, hD, hE int32
	var bc, hF, hG, hH, bd, hI, hJ, eK, hK, b5, hL, be, b6, hM, hN, hO int32
	var eL, hP, b7, b8, b9, hQ, hR, hS, hT, hU, hV, ca, hW, hX, hY, eM int32
	var hZ, t, h0, bf, h1, eN, eO, h2, eP, eQ, cb, bg, bh, h3, aE, eR int32
	var cc, cd, ce, h4, eS, h5, h6, eT, eU, h7, cf, eV, h8, cg, h9, ch int32
	var ap, y, ci, ia, ib, ic, C, id, ie, bi, ig, ih, ii, eW, eX, bj int32
	var cj, ck, bk, ij, aF, eY, cl, cm, cn, ik, il, im, eZ, e0, in, io int32
	var co, e1, ip, e2, e3, e4, e5, ag, cp, e6, bl, aG, aH, aI, aJ, iq int32
	var e7, ir, e8, bm, bn, at, is, e9, it, cq, cr, cs, ct, iu, au, iv int32
	var iw, ix, iy, iz, aK, iA, iB, iC, iD, iE, fa, fb, fc, fd, cu, iF int32
	var iG, iH, iI, iJ, iK, iL, bo, iM, iN, cv, cw, iO, cx, ae, cy, bp int32
	var iP, fe, ff, iQ, iR, iS, iT, iU, cz, iV, iW, iX, cA, cB, cC, iY int32
	var iZ, i0, i1, i2, i3, i4, fg, i5, bq, i6, fh, i7, i8, fi, i9, ja int32
	var jb, jc, jd, je, jf, cD, jg, jh, ji, fj, jj, Y, jk, br, jl, jm int32
	var fk, jn, jo, jp, fl, fm, cE, jq, jr, js, fn, jt, fo, cF, fp, fq int32
	var ju, fr, cG, jv, jw, fs, ft, jx, cH, cI, cJ, cK, jy, jz, jA, jB int32
	var jC, jD, aL, jE, jF, jG, fu, jH, fv, fw, S, jI, fx, jJ, bs, aq int32
	var jK, jL, jM, aj, jN, fy, jO, jP, jQ, fz, jR, aM, cL, ah, T, U int32
	var V, jS, fA, jT, jU, jV, jW, jX, cM, jY, jZ, j0, cN, cO, cP, j1 int32
	var j2, j3, j4, j5, j6, j7, fB, j8, bt, j9, fC, ka, kb, fD, kc, kd int32
	var ke, kf, kg, kh, ki, cQ, kj, kk, kl, fE, km, u, kn, ko, kp, kq int32
	var kr, ks, kt, ku, bu, kv, kw, kx, ky, kz, kA, kB, fF, kC, kD, kE int32
	var fG, kF, kG, kH, kI, kJ, kK, fH, kL, kM, kN, kO, kP, kQ, kR, aN int32
	var av, kS, aO, kT, fI, cR, cS, fJ, bv, ak, al, am, kU, cT, cU, kV int32
	var kW, cV, kX, bw, kY, cW, cX, kZ, k0, k1, k2, k3, aw, k4, k5, k6 int32
	var k7, k8, k9, bx, cY, cZ, c0, c1, c2, la, lb, lc, ld, le, lf, lg int32
	var lh, fK, c3, li, lj, fL, lk, ll, lm, ln, lo, lp, lq, ax, lr, ls int32
	var lt, fM, lu, Z, lv, lw, c4, by, lx, ly, lz, fN, c5, c6, c7, c8 int32
	var c9, da, db, dc, lA, fO, lB, dd, de, df, dg, bz, dh, di, dj, dk int32
	var lC, fP, lD, lE, lF, lG, lH, fQ, lI, lJ, dl, fR, lK, lL, lM, lN int32
	var lO, lP, lQ, fS, lR, lS, bA, lT, dm, dn, lU, fT, lV, lW, lX, lY int32
	var lZ, l1, l2, l3, fU, l4, l5, l6, l7, l8, bB, do, dp, dq, dr, ds int32
	var dt, du, dv, l9, ma, mb, ay, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var aY, mc, md, me, fV, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG int32
	var mf, mg, bC, mh, mi, mj, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5 int32
	var f6, f7, mk, f8, f9, ga, gb, aZ, af, az, aA, aa, D, G, H, I int32
	var J, K, L, ml, mm, bD, mn, dH, mo, mp, mq, mr, ms, a0, mt, mu int32
	var mv, mw, mx, dI, dJ, bE, gc, gd, my, mz, mA, mB, mC, mD, mE, ge int32
	var mF, mG, dK, gf, mH, mI, mJ, dL, dM, mK, gg, mL, mM, gh, mN, mO int32
	var mP, mQ, mR, mS, mT, a1, mU, mV, mW, gi, mX, v, mY, gj, mZ, m0 int32
	var dN, w, bF, m1, dO, dP, m2, m3, dQ, m4, dR, bG, an, m5, dS, dT int32
	var m6, m7, dU, m8, gk, m9, bH, bI, na, nb, nc, nd, ne, nf, gl, ng int32
	var nh, dV, bJ, ni, nj, nk, nl, nm, nn, no, gm, np, gn, gp, bK, nq int32
	var nr, gq, ns, nt, nu, nv, nw, nx, ny, gr, nz, nA, nB, nC, nD, nE int32
	var gs, a2, bL, nF, dW, dX, nG, nH, bM, nI, bN, nJ, gt, dY, a3, bO int32
	var a4, nK, dZ, d0, nL, nM, nN, nO, gu, aB, bP, nP, gv, nQ, nR, d1 int32
	var d2, a5, nS, aC, nT, gw, nU, nV, nW, nX, nY, d3, nZ, n0, n1, bQ int32
	var ar, gx, n2, n3, n4, n5, n6, n7, n8, bR, n9, oa, d4, Q, ob, gy int32
	var d5, oc, gz, od, oe, bS, of, og, oh, bT, oi, oj, gA, ok, d6, ol int32
	var bU, d7, om, on, oo, gB, op, d8, d9, ea, oq, or, os, ot, ou, ov int32
	var eb, ow, ox, oy, gC, oz, bV, oA, bW, oB, oC, oD, as, oE, bX, oF int32
	var oG, oH, oI, oJ, gD, gE, gF, gG, oK, ec, ed, ee, ef, eg, eh, ei int32
	var ej, ek, el, em, en, eo, oL, oM, ep, oN, oO, oP, e, f, g, h int32
	var i, j, k, l, n, o, p, q, r, s, oQ, oR, oS, oT, oU, oV int32
	var R, oW, oX, oY int32
	N = 0
	gH = m.G1
	if gH == 2 {
		goto A
	}
	a6 = l0
	eq = N
	er = N
	W = N
	ab = N
	ac = N
	E = N
	F = N
	es = N
	ai = N
	z = N
	A = N
	B = N
B:
	gZ = m.G1
	if gZ == 2 {
		goto C
	}
	d = N
D:
	g6 = m.G1
	if g6 == 0 {
		goto E
	}
	a7 = a6
	a8 = eq
	a9 = er
	c = es
F:
	ha = m.G1
	if ha == 0 {
		goto G
	}
	x = a7
	b1 = a8
	ad = a9
H:
	hj = m.G1
	eF = 0
	if base.B2i32(hj == eF)|base.B2i32(d == eF) != 0 {
		goto I
	}
	t = ai
J:
	h0 = m.G1
	if h0 != 0 {
		goto K
	}
	bf = base.B2i32(x == 0)
L:
	h1 = m.G1
	if h1 == 0 {
		goto M
	}
	cb = bf
	bg = ab
	bh = ac
N:
	h3 = m.G1
	if h3 == 0 {
		goto O
	}
	cd = cb
	ce = W
P:
	h4 = m.G1
	if base.B2i32(h4 == 0)|base.B2i32(d == 1) != 0 {
		goto Q
	}
R:
	h6 = m.G1
	if h6 == 0 {
		goto S
	}
	eT = cd
	eU = ce
T:
	h7 = m.G1
	if h7 == 0 {
		goto U
	}
	ch = eT
	ap = eU
	y = bg
	ci = bh
V:
	ia = m.G1
	if base.B2i32(ia == 0)|base.B2i32(d == 2) != 0 {
		goto W
	}
	C = ci
X:
	id = m.G1
	if id == 0 {
		goto Y
	}
	bi = ch
Z:
	ig = m.G1
	if ig == 0 {
		goto aa
	}
	bj = x
	cj = bi
	ck = ad
	bk = E
ab:
	ij = m.G1
	if ij == 0 {
		goto ac
	}
	cm = ck
	cn = F
ad:
	ik = m.G1
	if base.B2i32(ik == 0)|base.B2i32(d == 3) != 0 {
		goto ae
	}
af:
	im = m.G1
	if im == 0 {
		goto ag
	}
	eZ = cm
	e0 = cn
ah:
	in = m.G1
	if in == 0 {
		goto ai
	}
	e2 = bj
	e3 = eZ
	e4 = ap
aj:
	e5 = e2
	ag = cj
	cp = e3
	e6 = e4
	bl = bk
	aG = e0
	aH = z
	aI = A
	aJ = B
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iq = m.G1
	if iq == 0 {
		goto al
	}
	bm = e5
	bn = cp
	at = e6
am:
	is = m.G1
	if at != 0 {
		goto an
	}
	e9 = 1
ao:
	if e9 != 0 {
		goto ap
	}
	fN = bm
	c5 = ag
	c6 = bn
	c7 = at
	c8 = bl
	c9 = aG
	da = aH
	db = aI
	dc = aJ
aq:
	lA = m.G1
	if lA == 0 {
		goto ar
	}
	dd = fN
	de = c5
	df = c6
	dg = c7
	bz = c8
	dh = c9
	di = da
	dj = db
	dk = dc
as:
	lC = m.G1
	if base.B2i32(lC == 0)|base.B2i32(d == 11) != 0 {
		goto at
	}
au:
	l8 = m.G1
	if l8 == 0 {
		goto av
	}
	bB = dd
	do = de
	dp = df
	dq = dg
	dr = bz
	ds = dh
	dt = di
	du = dj
	dv = dk
aw:
	l9 = m.G1
	if base.B2i32(l9 == 0)|base.B2i32(d == 12) != 0 {
		goto ax
	}
ay:
	mb = m.G1
	if mb == 0 {
		goto az
	}
	ay = bB
	aP = do
	aQ = dp
	aR = dq
	aS = y
	aT = C
	aU = dr
	aV = ds
	aW = dt
	aX = du
	aY = dv
e:
	mc = m.G1
	if base.B2i32(mc == 0)|base.B2i32(d == 13) != 0 {
		goto aA
	}
aB:
	me = m.G1
	if me == 0 {
		goto aC
	}
	fV = ay
	dw = aP
	dx = aQ
	dy = aR
	dz = aS
	dA = aT
	dB = aU
	dC = aV
	dD = t
	dE = aW
	dF = aX
	dG = aY
aD:
	mf = m.G1
	if mf == 0 {
		goto aE
	}
	bC = fV
aF:
	mh = m.G1
	if base.B2i32(mh == 0)|base.B2i32(d == 14) != 0 {
		goto aG
	}
aH:
	mj = m.G1
	if mj == 0 {
		goto aI
	}
	fW = bC
	fX = dw
	fY = dx
	fZ = dy
	f0 = dz
	f1 = dA
	f2 = dB
	f3 = dC
	f4 = dD
	f5 = dE
	f6 = dF
	f7 = dG
aJ:
	mk = m.G1
	if mk == 0 {
		goto aK
	}
	f9 = fX
	ga = f0
	gb = f1
aL:
	aZ = fW
	af = f9
	az = fY
	aA = fZ
	aa = ga
	D = gb
	G = f2
	H = f3
	I = f4
	J = f5
	K = f6
	L = f7
c:
	ml = m.G1
	if ml == 0 {
		goto aM
	}
	bD = aZ
aN:
	mn = m.G1
	if base.B2i32(mn == 0)|base.B2i32(d == 15) != 0 {
		goto aO
	}
	v = bD
aP:
	mY = m.G1
	if mY == 0 {
		goto aQ
	}
	w = az
	bF = aA
aR:
	m1 = m.G1
	if m1 == 0 {
		goto aS
	}
	dP = bF
aT:
	m2 = m.G1
	if base.B2i32(m2 == 0)|base.B2i32(d == 16) != 0 {
		goto aU
	}
aV:
	dQ = dP
j:
	m4 = m.G1
	if m4 == 0 {
		goto aW
	}
	bG = dQ
	an = aa
aX:
	m5 = m.G1
	if m5 == 0 {
		goto aY
	}
	dT = bG
aZ:
	m6 = m.G1
	if base.B2i32(m6 == 0)|base.B2i32(d == 17) != 0 {
		goto a0
	}
a1:
	dU = dT
k:
	m8 = m.G1
	if m8 == 0 {
		goto a2
	}
	bH = af
	bI = dU
a3:
	na = m.G1
	if base.B2i32(na == 0)|base.B2i32(d == 18) != 0 {
		goto a4
	}
a5:
	nD = m.G1
	if nD == 0 {
		goto a6
	}
	a2 = bH
	bL = bI
a7:
	nF = m.G1
	if nF == 0 {
		goto a8
	}
	dX = bL
a9:
	nG = m.G1
	if base.B2i32(nG == 0)|base.B2i32(d == 19) != 0 {
		goto ba
	}
bb:
	bM = dX
l:
	nI = m.G1
	if nI != 0 {
		goto bc
	}
	bN = base.B2i32(D == 0)
bd:
	nJ = m.G1
	if nJ == 0 {
		goto be
	}
	a3 = bN
	bO = bM
	a4 = an
bf:
	nK = m.G1
	if nK == 0 {
		goto bg
	}
	d0 = bO
bh:
	nL = m.G1
	if base.B2i32(nL == 0)|base.B2i32(d == 20) != 0 {
		goto bi
	}
bj:
	nN = m.G1
	if nN == 0 {
		goto bk
	}
	gu = a3
bl:
	aB = gu
	bP = d0
m:
	nP = m.G1
	if nP == 0 {
		goto bm
	}
	d1 = aB
	d2 = bP
	a5 = a4
bn:
	nS = m.G1
	if nS != 0 {
		goto bo
	}
	aC = w + 16
bp:
	nT = m.G1
	if base.B2i32(nT == 0)|base.B2i32(d == 21) != 0 {
		goto bq
	}
	bV = d2
br:
	oA = m.G1
	if oA != 0 {
		goto bs
	}
	bW = c + 15
bt:
	oB = m.G1
	if base.B2i32(oB == 0)|base.B2i32(d == 22) != 0 {
		goto bu
	}
	as = bW
bv:
	oE = m.G1
	if oE == 0 {
		goto bw
	}
	bX = bV
bx:
	oF = m.G1
	if oF == 0 {
		goto by
	}
bz:
	oG = m.G1
	if base.B2i32(oG == 0)|base.B2i32(d == 23) != 0 {
		goto bA
	}
f:
	oI = m.G1
	if oI == 0 {
		goto bB
	}
bC:
	gD = as
	gE = bX
	gF = a5
	gG = aC
bD:
	oK = m.G1
	if oK == 0 {
		goto bE
	}
	ec = v
	ed = gD
	ee = w
	ef = gE
	eg = gF
	eh = gG
	ei = G
	ej = H
	ek = c
	el = I
	em = J
	en = K
	eo = L
n:
	oL = m.G1
	if oL == 0 {
		goto bF
	}
	ep = ec
bG:
	oN = m.G1
	if base.B2i32(oN == 0)|base.B2i32(d == 24) != 0 {
		goto bH
	}
bI:
	oP = m.G1
	if oP == 0 {
		goto bJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK - 52
	gL = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(gL)))
	gM = *(*int32)(unsafe.Add(a, uint32(O)))
	gN = *(*int32)(unsafe.Add(a, uint32(O)+8))
	gO = *(*int32)(unsafe.Add(a, uint32(O)+12))
	gP = *(*int32)(unsafe.Add(a, uint32(O)+16))
	gQ = *(*int32)(unsafe.Add(a, uint32(O)+20))
	gR = *(*int32)(unsafe.Add(a, uint32(O)+24))
	gS = *(*int32)(unsafe.Add(a, uint32(O)+28))
	gT = *(*int32)(unsafe.Add(a, uint32(O)+32))
	gU = *(*int32)(unsafe.Add(a, uint32(O)+36))
	gV = *(*int32)(unsafe.Add(a, uint32(O)+40))
	gW = *(*int32)(unsafe.Add(a, uint32(O)+44))
	gX = *(*int32)(unsafe.Add(a, uint32(O)+48))
	gY = *(*int32)(unsafe.Add(a, uint32(O)+4))
	a6 = gM
	eq = gY
	er = gN
	W = gO
	ab = gP
	ac = gQ
	E = gR
	F = gS
	es = gT
	ai = gU
	z = gV
	A = gW
	B = gX
	goto B
a:
	oQ = m.G2
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)))
	*(*int32)(unsafe.Add(a, uint32(oR))) = s
	oS = m.G2
	oT = m.G2
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	*(*int32)(unsafe.Add(a, uint32(oS))) = oU + 4
	oV = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(oV)))
	*(*int32)(unsafe.Add(a, uint32(R))) = e
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(R)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(R)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(R)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(R)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(R)+44)) = q
	*(*int32)(unsafe.Add(a, uint32(R)+48)) = r
	oW = m.G2
	oX = m.G2
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	*(*int32)(unsafe.Add(a, uint32(oW))) = oY + 52
	m.StepsLeft = b
	return 0
C:
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 - 4
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	d = g5
	goto D
E:
	g7 = m.G0
	et = 16
	eu = g7 - et
	m.G0 = eu
	ev = a6 + 20
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(a6+et))))
	if g8&1 == 0 {
		goto bK
	}
	bY = ev
bL:
	ew = int32(*(*uint16)(unsafe.Add(a, uint32(bY))))
	a7 = ew
	a8 = ew & 1024
	a9 = bY
	c = eu
	goto F
bK:
	g9 = *(*int32)(unsafe.Add(a, uint32(ev)))
	bY = g9
	goto bL
G:
	if a8 != 0 {
		fV = a7
		dw = a8
		dx = a9
		dy = W
		dz = ab
		dA = ac
		dB = E
		dC = F
		dD = ai
		dE = z
		dF = A
		dG = B
		goto aD
	}
	ex = a7
	X = a9
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = ex & 255
	ey = base.B2i32(aD == 3)
	if aD == 3 {
		goto bN
	}
	switch aD {
	case 0:
		goto bO
	case 1:
	case 2:
		ec = aD
		ed = ey
		ee = X
		ef = W
		eg = ab
		eh = ac
		ei = E
		ej = F
		ek = c
		el = ai
		em = z
		en = A
		eo = B
		goto n
	default:
		fW = aD
		fX = ey
		fY = X
		fZ = W
		f0 = ab
		f1 = ac
		f2 = E
		f3 = F
		f4 = ai
		f5 = z
		f6 = A
		f7 = B
		goto aJ
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(X+12)))
	eD = *(*int32)(unsafe.Add(a, uint32(b0+8)))
	eE = base.B2i32(eD != 3545)
	if eD != 3545 {
		ec = b0
		ed = eE
		ee = X
		ef = W
		eg = ab
		eh = ac
		ei = E
		ej = F
		ek = c
		el = ai
		em = z
		en = A
		eo = B
		goto n
	}
	hi = *(*int32)(unsafe.Add(a, uint32(b0+12)))
	x = hi
	b1 = eE
	ad = X
	goto H
bN:
	ez = *(*int32)(unsafe.Add(a, uint32(X+4)))
	eA = ez + 20
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(ez+16))))
	if hb&1 == 0 {
		goto bP
	}
	bZ = eA
bQ:
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	ex = hd
	X = bZ
	goto bM
bP:
	hc = *(*int32)(unsafe.Add(a, uint32(eA)))
	bZ = hc
	goto bQ
bO:
	eB = 4
	he = *(*int32)(unsafe.Add(a, uint32(X+eB)))
	hf = *(*int32)(unsafe.Add(a, uint32(X+12)))
	hg = *(*int32)(unsafe.Add(a, uint32(X+8)))
	eC = hg + eB
	hh = *(*int32)(unsafe.Add(a, uint32(eC)))
	aZ = eC
	af = hh
	az = X
	aA = W
	aa = he
	D = hf
	G = E
	H = F
	I = ai
	J = z
	K = A
	L = B
	goto c
I:
	eG = 0
	hk = m.G1
	if hk == 2 {
		goto bR
	}
	ba = 16941042
	ao = 12
	eH = eG
bS:
	hs = m.G1
	if hs == 2 {
		goto bT
	}
	bb = eG
bU:
	hz = m.G1
	if hz == 0 {
		goto bV
	}
	P = eH
bW:
	hB = m.G1
	if hB == 0 {
		goto bX
	}
	b4 = ba
bY:
	hC = m.G1
	eJ = 0
	if base.B2i32(hC == eJ)|base.B2i32(bb == eJ) != 0 {
		goto bZ
	}
b0:
	hE = m.G1
	if hE == 0 {
		goto b1
	}
	bc = b4
o:
	hF = m.G1
	if hF == 0 {
		goto b2
	}
	bd = bc
b3:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(bb == 1) != 0 {
		goto b4
	}
	b5 = bd
b5:
	hL = m.G1
	if hL == 0 {
		goto b6
	}
	be = b5
	b6 = ao
b7:
	hM = m.G1
	if base.B2i32(hM == 0)|base.B2i32(bb == 2) != 0 {
		goto b8
	}
	eL = be
b9:
	hP = m.G1
	if hP == 0 {
		goto ca
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	hZ = m.G1
	if hZ == 1 {
		e = x
		f = b1
		g = ad
		h = W
		i = ab
		j = ac
		k = E
		l = F
		n = c
		o = ai
		p = z
		q = A
		r = B
		s = 0
		goto a
	}
	t = eM
	goto J
bR:
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn - 12
	ho = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(ho)))
	hp = *(*int32)(unsafe.Add(a, uint32(b2)))
	hq = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	hr = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	ba = hp
	ao = hr
	eH = hq
	goto bS
g:
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = b9
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU + 4
	hV = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = b7
	*(*int32)(unsafe.Add(a, uint32(ca)+4)) = b8
	*(*int32)(unsafe.Add(a, uint32(ca)+8)) = P
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY + 12
	eM = 0
	goto p
bT:
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv - 4
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	bb = hy
	goto bU
bV:
	hA = m.G0
	b3 = hA - 32
	m.G0 = b3
	*(*int32)(unsafe.Add(a, uint32(b3)+12)) = 1610612736
	P = b3
	goto bW
bX:
	if ba != 0 {
		bc = ba
		goto o
	}
	eI = 17013876
	if ao == 0 {
		bc = eI
		goto o
	}
	b4 = eI
	goto bY
bZ:
	m.StepsLeft = b - 1
	Fn4017(m, 16908895, 755, 16820388, 16952126)
	a = m.M
	b = m.StepsLeft
	hD = m.G1
	if hD == 1 {
		b7 = b4
		b8 = ao
		b9 = 0
		goto g
	}
	goto b0
b1:
	base.Wasm_trap_unreachable()
	for {
	}
b2:
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = ao
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = bc
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = ao
	hG = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = hG
	hH = 0
	*(*uint16)(unsafe.Add(a, uint32(P)+30)) = uint16(hH)
	bd = P + 4
	goto b3
b4:
	m.StepsLeft = b - 1
	hJ = Fn7529(m, bd)
	a = m.M
	b = m.StepsLeft
	eK = 1
	hK = m.G1
	if hK == eK {
		b7 = bd
		b8 = ao
		b9 = eK
		goto g
	}
	b5 = hJ
	goto b5
b6:
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = b5
	be = P + 4
	b6 = P + 30
	goto b7
b8:
	m.StepsLeft = b - 1
	hN = Fn7513(m, 18726576, be, b6)
	a = m.M
	b = m.StepsLeft
	hO = m.G1
	if hO == 1 {
		b7 = be
		b8 = b6
		b9 = 2
		goto g
	}
	eL = hN
	goto b9
ca:
	m.G0 = P + 32
	eM = eL
	goto p
K:
	bf = b1
	goto L
M:
	if bf != 0 {
		ay = x
		aP = bf
		aQ = ad
		aR = W
		aS = ab
		aT = ac
		aU = E
		aV = F
		aW = z
		aX = A
		aY = B
		goto e
	}
	eN = x & 3
	if eN != 0 {
		ay = x
		aP = eN
		aQ = ad
		aR = W
		aS = ab
		aT = ac
		aU = E
		aV = F
		aW = z
		aX = A
		aY = B
		goto e
	}
	eO = *(*int32)(unsafe.Add(a, uint32(x)))
	h2 = base.B2i32(eO&31 != 12)
	if eO&31 != 12 {
		ay = x
		aP = h2
		aQ = ad
		aR = W
		aS = ab
		aT = ac
		aU = E
		aV = F
		aW = z
		aX = A
		aY = B
		goto e
	}
	eP = *(*int32)(unsafe.Add(a, uint32(x+16)))
	eQ = eP & -2
	cb = eQ
	bg = eP
	bh = eQ
	goto N
O:
	aE = cb
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eR = base.B2i32(aE == 18074624)
	if aE == 18074624 {
		eT = aE
		eU = eR
		goto T
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aE+52)))
	if cc != 0 {
		aE = cc
		goto cb
	}
	cd = cc
	ce = eR
	goto P
Q:
	m.StepsLeft = b - 1
	Fn4019(m, bh, 18074624)
	a = m.M
	b = m.StepsLeft
	eS = 1
	h5 = m.G1
	if h5 == eS {
		e = x
		f = cd
		g = ad
		h = ce
		i = bg
		j = bh
		k = E
		l = F
		n = c
		o = t
		p = z
		q = A
		r = B
		s = eS
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	cf = x + 20
	eV = bg & 1
	if eV == 0 {
		goto cc
	}
	cg = cf
cd:
	h9 = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = cg
	ap = cf
	y = h9
	ci = eV
	goto V
cc:
	h8 = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = h8
	goto cd
W:
	m.StepsLeft = b - 1
	ib = Fn6431(m, x)
	a = m.M
	b = m.StepsLeft
	ic = m.G1
	if ic == 1 {
		e = x
		f = ch
		g = ad
		h = ap
		i = y
		j = ci
		k = E
		l = F
		n = c
		o = t
		p = z
		q = A
		r = B
		s = 2
		goto a
	}
	C = ib
	goto X
Y:
	ie = *(*int32)(unsafe.Add(a, uint32(x)))
	bi = base.B2i32(ie&31 != 12)
	goto Z
aa:
	if bi != 0 {
		bB = x
		do = bi
		dp = ad
		dq = ap
		dr = E
		ds = F
		dt = z
		du = A
		dv = B
		goto aw
	}
	ih = *(*int32)(unsafe.Add(a, uint32(ad+8)))
	ii = *(*int32)(unsafe.Add(a, uint32(ih+4)))
	eW = *(*int32)(unsafe.Add(a, uint32(x+16)))
	eX = eW & -2
	bj = eW
	cj = ii
	ck = eX
	bk = eX
	goto ab
ac:
	aF = ck
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eY = base.B2i32(aF == 18074624)
	if aF == 18074624 {
		eZ = aF
		e0 = eY
		goto ah
	}
	cl = *(*int32)(unsafe.Add(a, uint32(aF+52)))
	if cl != 0 {
		aF = cl
		goto ce
	}
	cm = cl
	cn = eY
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn4019(m, bk, 18074624)
	a = m.M
	b = m.StepsLeft
	il = m.G1
	if il == 1 {
		e = bj
		f = cj
		g = cm
		h = ap
		i = y
		j = C
		k = bk
		l = cn
		n = c
		o = t
		p = z
		q = A
		r = B
		s = 3
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	if bj&1 == 0 {
		goto cf
	}
	co = ap
cg:
	e1 = co + 16
	ip = *(*int32)(unsafe.Add(a, uint32(e1)))
	e2 = e1
	e3 = ip
	e4 = co
	goto aj
cf:
	io = *(*int32)(unsafe.Add(a, uint32(ap)))
	co = io
	goto cg
al:
	e7 = *(*int32)(unsafe.Add(a, uint32(cp+8)))
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(e7))))
	e8 = ir & 15
	bm = e8
	bn = e7
	at = base.B2i32(e8 == 6)
	goto am
an:
	e9 = is
	goto ao
ap:
	it = m.G1
	if it|bm == 0 {
		goto ch
	}
	cs = bm
	ct = bn
ci:
	iu = m.G1
	if base.B2i32(iu == 0)|base.B2i32(d == 4) != 0 {
		goto cj
	}
	fv = ct
ck:
	fw = cs
	S = fv
cl:
	jI = m.G1
	if jI == 0 {
		goto cm
	}
	bs = fw
	aq = bl
cn:
	jK = m.G1
	if base.B2i32(jK == 0)|base.B2i32(d == 5) != 0 {
		goto co
	}
	aj = at
cp:
	jN = m.G1
	if jN == 0 {
		goto cq
	}
	aM = bs
	cL = ag
	ah = aG
	T = aH
	U = aI
	V = aJ
cr:
	jS = m.G1
	if base.B2i32(jS == 0)|base.B2i32(d == 6) != 0 {
		goto cs
	}
	u = cL
ct:
	kn = m.G1
	if base.B2i32(kn == 0)|base.B2i32(d == 7) != 0 {
		goto cu
	}
cv:
	kR = m.G1
	if kR == 0 {
		goto cw
	}
	bv = aM
	ak = aj
	al = aq
	am = ah
cx:
	kU = m.G1
	if kU == 0 {
		goto cy
	}
	cU = bv
cz:
	kV = m.G1
	if base.B2i32(kV == 0)|base.B2i32(d == 8) != 0 {
		goto cA
	}
cB:
	cV = cU
q:
	kX = m.G1
	if kX != 0 {
		goto cC
	}
	bw = u + 4
cD:
	kY = m.G1
	if base.B2i32(kY == 0)|base.B2i32(d == 9) != 0 {
		goto cE
	}
	Z = S
cF:
	lv = m.G1
	if lv == 0 {
		goto cG
	}
	by = bw
cH:
	lx = m.G1
	if base.B2i32(lx == 0)|base.B2i32(d == 10) != 0 {
		goto cI
	}
cJ:
	lz = m.G1
	if lz == 0 {
		aZ = by
		af = u
		az = Z
		aA = ak
		aa = y
		D = C
		G = al
		H = am
		I = t
		J = T
		K = U
		L = V
		goto c
	}
	fN = by
	c5 = u
	c6 = Z
	c7 = ak
	c8 = al
	c9 = am
	da = T
	db = U
	dc = V
	goto aq
ch:
	cq = bn + 12
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	if cr != 0 {
		fw = cq
		S = cr
		goto cl
	}
	cs = cq
	ct = cr
	goto ci
cj:
	au = 0
	iv = m.G1
	if iv == 2 {
		goto cK
	}
	fa = au
	fb = au
	fc = au
	fd = au
	cu = au
cL:
	iF = m.G1
	if iF == 2 {
		goto cM
	}
	bo = au
cN:
	iM = m.G1
	if iM == 0 {
		goto cO
	}
	cx = fa
	ae = fb
	cy = fc
	bp = fd
cP:
	iP = m.G1
	fe = 0
	if base.B2i32(iP == fe)|base.B2i32(bo == fe) != 0 {
		goto cQ
	}
	Y = cx
cR:
	jk = m.G1
	if jk != 0 {
		goto cS
	}
	br = base.B2i32(ae == 0)
cT:
	jl = m.G1
	if jl == 0 {
		goto cU
	}
cV:
	jm = m.G1
	if base.B2i32(jm == 0)|base.B2i32(bo == 1) != 0 {
		goto cW
	}
cX:
	jo = m.G1
	if jo == 0 {
		cE = ae
		goto r
	}
cY:
	jp = m.G1
	if jp == 0 {
		goto cZ
	}
	fm = ae
c0:
	cE = fm
r:
	jq = m.G1
	jr = m.G1
	if jr != 0 {
		goto c1
	}
	js = 2
	*(*uint8)(unsafe.Add(a, uint32(Y+16))) = uint8(js)
	fn = 0
	*(*int32)(unsafe.Add(a, uint32(Y+12))) = fn
	jt = *(*int32)(unsafe.Add(a, uint32(bp+28)))
	fo = *(*int32)(unsafe.Add(a, uint32(jt+156)))
	cF = fo
	fp = base.B2i32(fo == fn)
c2:
	if fp != 0 {
		goto c3
	}
	fq = 1
c4:
	if fq != 0 {
		goto c5
	}
	ft = Y
c6:
	jx = m.G1
	if jx == 0 {
		goto c7
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	jH = m.G1
	if jH == 1 {
		e = cs
		f = ag
		g = ct
		h = at
		i = y
		j = C
		k = bl
		l = aG
		n = c
		o = t
		p = aH
		q = aI
		r = aJ
		s = 4
		goto a
	}
	fv = fu
	goto ck
cK:
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy - 20
	iz = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(iz)))
	iA = *(*int32)(unsafe.Add(a, uint32(aK)))
	iB = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	iC = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	iD = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	iE = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	fa = iA
	fb = iE
	fc = iB
	fd = iC
	cu = iD
	goto cL
h:
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = cK
	jA = m.G2
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jC + 4
	jD = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = cH
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = cI
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = cy
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = bp
	*(*int32)(unsafe.Add(a, uint32(aL)+16)) = cJ
	jE = m.G2
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = jG + 20
	fu = 0
	goto s
cM:
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI - 4
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	bo = iL
	goto cN
cO:
	iN = m.G0
	cv = iN - 16
	m.G0 = cv
	cw = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(cv)+12)) = cw
	iO = *(*int32)(unsafe.Add(a, _consts[29]))
	cx = cw
	ae = iO
	cy = cv
	bp = cw
	goto cP
cQ:
	ff = 2
	iQ = m.G1
	if iQ == ff {
		goto c8
	}
	cA = 1
	cB = ff
	cC = 20
c9:
	iY = m.G1
	if iY == 2 {
		goto da
	}
	fg = 0
db:
	i5 = m.G1
	if i5 == 0 {
		goto dc
	}
	bq = cA
dd:
	i6 = m.G1
	fh = 0
	if base.B2i32(i6 == fh)|base.B2i32(fg == fh) != 0 {
		goto de
	}
	fi = bq
df:
	i9 = m.G1
	if i9 == 0 {
		goto dg
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	jj = m.G1
	if jj == 1 {
		cH = cx
		cI = ae
		cJ = cu
		cK = 0
		goto h
	}
	Y = fj
	goto cR
c8:
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT - 12
	iU = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(iU)))
	iV = *(*int32)(unsafe.Add(a, uint32(cz)))
	iW = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	iX = *(*int32)(unsafe.Add(a, uint32(cz)+8))
	cA = iV
	cB = iW
	cC = iX
	goto c9
dh:
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = 0
	jc = m.G2
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = je + 4
	jf = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = bq
	*(*int32)(unsafe.Add(a, uint32(cD)+4)) = cB
	*(*int32)(unsafe.Add(a, uint32(cD)+8)) = cC
	jg = m.G2
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = ji + 12
	fj = 0
	goto t
da:
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 - 4
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	fg = i4
	goto db
dc:
	bq = cA<<12 | 0 | 26
	goto dd
de:
	m.StepsLeft = b - 1
	i7 = Fn4463(m, cB, bq, cC)
	a = m.M
	b = m.StepsLeft
	i8 = m.G1
	if i8 == 1 {
		goto dh
	}
	fi = i7
	goto df
dg:
	fj = fi
	goto t
cS:
	br = cu
	goto cT
cU:
	if br != 0 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(Y+8))) = ae
	if ae&3 != 0 {
		cE = ae
		goto r
	}
	goto cV
cW:
	m.StepsLeft = b - 1
	Fn4467(m, Y, ae)
	a = m.M
	b = m.StepsLeft
	fk = 1
	jn = m.G1
	if jn == fk {
		cH = Y
		cI = ae
		cJ = br
		cK = fk
		goto h
	}
	goto cX
cZ:
	fl = Y + 8
	*(*int32)(unsafe.Add(a, uint32(fl))) = 0
	fm = fl
	goto c0
c1:
	cF = cE
	fp = bp
	goto c2
c3:
	fq = jq
	goto c4
c5:
	ju = m.G1
	if base.B2i32(ju == 0)|base.B2i32(bo == 2) != 0 {
		goto di
	}
	fs = Y
dj:
	ft = fs
	goto c6
di:
	fr = 2
	cG = 0
	m.StepsLeft = b - 1
	jv = Fn8590(m, cF, fr, cG, Y, cG, cG)
	a = m.M
	b = m.StepsLeft
	jw = m.G1
	if jw == 1 {
		cH = Y
		cI = cF
		cJ = br
		cK = fr
		goto h
	}
	fs = jv
	goto dj
c7:
	m.G0 = cy + 16
	fu = ft
	goto s
cm:
	fx = ag + 16
	jJ = *(*int32)(unsafe.Add(a, uint32(fx)))
	bs = jJ
	aq = fx
	goto cn
co:
	m.StepsLeft = b - 1
	jL = Fn4537(m, bs, 4)
	a = m.M
	b = m.StepsLeft
	jM = m.G1
	if jM == 1 {
		e = bs
		f = ag
		g = S
		h = at
		i = y
		j = C
		k = aq
		l = aG
		n = c
		o = t
		p = aH
		q = aI
		r = aJ
		s = 5
		goto a
	}
	aj = jL
	goto cp
cq:
	fy = ag + 12
	jO = *(*int32)(unsafe.Add(a, uint32(fy)))
	jP = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	jQ = *(*int32)(unsafe.Add(a, uint32(aq)))
	fz = ag + 4
	jR = *(*int32)(unsafe.Add(a, uint32(fz)))
	aM = jO
	cL = fz
	ah = jR
	T = fy
	U = jP
	V = jQ
	goto cr
cs:
	fA = 0
	jT = m.G1
	if jT == 2 {
		goto dk
	}
	cN = fA
	cO = ah
	cP = 20
dl:
	j1 = m.G1
	if j1 == 2 {
		goto dm
	}
	fB = fA
dn:
	j8 = m.G1
	if j8 == 0 {
		goto do
	}
	bt = cN
dp:
	j9 = m.G1
	fC = 0
	if base.B2i32(j9 == fC)|base.B2i32(fB == fC) != 0 {
		goto dq
	}
	fD = bt
dr:
	kc = m.G1
	if kc == 0 {
		goto ds
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	km = m.G1
	if km == 1 {
		e = aM
		f = cL
		g = S
		h = aj
		i = y
		j = C
		k = aq
		l = ah
		n = c
		o = t
		p = T
		q = U
		r = V
		s = 6
		goto a
	}
	u = fE
	goto ct
dk:
	jU = m.G2
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(jU))) = jW - 12
	jX = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(jX)))
	jY = *(*int32)(unsafe.Add(a, uint32(cM)))
	jZ = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	j0 = *(*int32)(unsafe.Add(a, uint32(cM)+8))
	cN = jY
	cO = jZ
	cP = j0
	goto dl
dt:
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = 0
	kf = m.G2
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kh + 4
	ki = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = bt
	*(*int32)(unsafe.Add(a, uint32(cQ)+4)) = cO
	*(*int32)(unsafe.Add(a, uint32(cQ)+8)) = cP
	kj = m.G2
	kk = m.G2
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(kj))) = kl + 12
	fE = 0
	goto u
dm:
	j2 = m.G2
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = j4 - 4
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	fB = j7
	goto dn
do:
	bt = cN<<12 | 0 | 26
	goto dp
dq:
	m.StepsLeft = b - 1
	ka = Fn4463(m, cO, bt, cP)
	a = m.M
	b = m.StepsLeft
	kb = m.G1
	if kb == 1 {
		goto dt
	}
	fD = ka
	goto dr
ds:
	fE = fD
	goto u
cu:
	ko = m.G1
	if ko == 2 {
		goto du
	}
	bu = u
dv:
	kv = m.G1
	if kv == 2 {
		goto dw
	}
	fF = 0
dx:
	kC = m.G1
	if kC == 0 {
		goto dy
	}
dz:
	kE = m.G1
	fG = 0
	if base.B2i32(kE == fG)|base.B2i32(fF == fG) != 0 {
		goto dA
	}
b:
	kQ = m.G1
	if kQ == 1 {
		e = aM
		f = u
		g = S
		h = aj
		i = y
		j = C
		k = aq
		l = ah
		n = c
		o = t
		p = T
		q = U
		r = V
		s = 7
		goto a
	}
	goto cv
du:
	kp = m.G2
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = kr - 4
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	bu = ku
	goto dv
dB:
	kG = m.G2
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	*(*int32)(unsafe.Add(a, uint32(kH))) = 0
	kI = m.G2
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	fH = 4
	*(*int32)(unsafe.Add(a, uint32(kI))) = kK + fH
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = bu
	kN = m.G2
	kO = m.G2
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(kN))) = kP + fH
	goto b
dw:
	kw = m.G2
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = ky - 4
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	fF = kB
	goto dx
dy:
	if ah == 0 {
		goto b
	}
	if bu == ah {
		goto b
	}
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+3)))
	if kD&2 == 0 {
		goto b
	}
	goto dz
dA:
	m.StepsLeft = b - 1
	Fn4477(m, bu)
	a = m.M
	b = m.StepsLeft
	kF = m.G1
	if kF == 1 {
		goto dB
	}
	goto b
cw:
	*(*int32)(unsafe.Add(a, uint32(u+16))) = V
	*(*int32)(unsafe.Add(a, uint32(u+12))) = aj
	aN = aj + (U - aM)
	*(*int32)(unsafe.Add(a, uint32(u+8))) = aN
	*(*int32)(unsafe.Add(a, uint32(aN+4))) = u
	av = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741824 <= uint32(av) {
		dd = aN
		de = u
		df = S
		dg = aj
		bz = av
		dh = ah
		di = T
		dj = U
		dk = V
		goto as
	}
	kS = base.B2i32(av == 0)
	if av == 0 {
		cR = av
		cS = kS
		goto v
	}
	aO = av << 2
	kT = base.B2i32(aO == 0)
	if aO == 0 {
		cR = aO
		cS = kT
		goto v
	}
	fI = *(*int32)(unsafe.Add(a, uint32(T)))
	base.MemoryCopy(m, aj, fI, aO)
	cR = aO
	cS = fI
v:
	fJ = aN - 8
	*(*int32)(unsafe.Add(a, uint32(fJ))) = S
	*(*int32)(unsafe.Add(a, uint32(aN+4))) = u
	bv = base.B2i32(S == 0)
	ak = fJ
	al = cR
	am = cS
	goto cx
cy:
	if bv != 0 {
		cV = bv
		goto q
	}
	cT = S & 3
	if cT != 0 {
		cV = cT
		goto q
	}
	cU = cT
	goto cz
cA:
	m.StepsLeft = b - 1
	Fn4467(m, u, S)
	a = m.M
	b = m.StepsLeft
	kW = m.G1
	if kW == 1 {
		e = cU
		f = u
		g = S
		h = ak
		i = y
		j = C
		k = al
		l = am
		n = c
		o = t
		p = T
		q = U
		r = V
		s = 8
		goto a
	}
	goto cB
cC:
	bw = cV
	goto cD
cE:
	cW = 2
	cX = 0
	kZ = m.G1
	if kZ == cW {
		goto dC
	}
	bx = cW
	cY = t
	cZ = t
	c0 = cW
	c1 = cX
	c2 = cX
dD:
	la = m.G1
	lb = m.G1
	if lb == 2 {
		goto dE
	}
	fK = cX
dF:
	if base.B2i32(la == 0)|base.B2i32(fK == 0) != 0 {
		goto dG
	}
	fL = bx
dH:
	lk = m.G1
	if lk == 0 {
		goto dI
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	lu = m.G1
	if lu == 1 {
		e = bw
		f = u
		g = S
		h = ak
		i = y
		j = C
		k = al
		l = am
		n = c
		o = t
		p = T
		q = U
		r = V
		s = 9
		goto a
	}
	Z = fM
	goto cF
dC:
	k0 = m.G2
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = k2 - 24
	k3 = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(k3)))
	k4 = *(*int32)(unsafe.Add(a, uint32(aw)))
	k5 = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	k6 = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	k7 = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	k8 = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	k9 = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	bx = k4
	cY = k5
	cZ = k6
	c0 = k7
	c1 = k8
	c2 = k9
	goto dD
dJ:
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lm))) = c3
	ln = m.G2
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = lp + 4
	lq = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(lq)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = bx
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = cY
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = cZ
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = c0
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = c1
	*(*int32)(unsafe.Add(a, uint32(ax)+20)) = c2
	lr = m.G2
	ls = m.G2
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(lr))) = lt + 24
	fM = 0
	goto w
dE:
	lc = m.G2
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = le - 4
	lf = m.G2
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	fK = lh
	goto dF
dG:
	c3 = 0
	m.StepsLeft = b - 1
	li = Fn5656(m, bx, cY, cZ, c0, c3, c1, c3, c2, 18691296, 2)
	a = m.M
	b = m.StepsLeft
	lj = m.G1
	if lj == 1 {
		goto dJ
	}
	fL = li
	goto dH
dI:
	fM = fL
	goto w
cG:
	*(*int32)(unsafe.Add(a, uint32(bw))) = Z
	lw = base.B2i32(Z == 0)
	if Z == 0 {
		aZ = lw
		af = u
		az = Z
		aA = ak
		aa = y
		D = C
		G = al
		H = am
		I = t
		J = T
		K = U
		L = V
		goto c
	}
	c4 = Z & 3
	if c4 != 0 {
		aZ = c4
		af = u
		az = Z
		aA = ak
		aa = y
		D = C
		G = al
		H = am
		I = t
		J = T
		K = U
		L = V
		goto c
	}
	by = c4
	goto cH
cI:
	m.StepsLeft = b - 1
	Fn4467(m, u, Z)
	a = m.M
	b = m.StepsLeft
	ly = m.G1
	if ly == 1 {
		e = by
		f = u
		g = Z
		h = ak
		i = y
		j = C
		k = al
		l = am
		n = c
		o = t
		p = T
		q = U
		r = V
		s = 10
		goto a
	}
	goto cJ
ar:
	fO = c6 + 8
	lB = *(*int32)(unsafe.Add(a, uint32(fO)))
	e5 = fO
	ag = c5
	cp = lB
	e6 = c7
	bl = c8
	aG = c9
	aH = da
	aI = db
	aJ = dc
	goto ak
at:
	fP = 0
	lD = m.G1
	if lD == 2 {
		goto dK
	}
	dl = 4
	fR = fP
dL:
	lK = m.G1
	if lK == 2 {
		goto dM
	}
	fS = fP
dN:
	lR = m.G1
	if lR == 0 {
		goto dO
	}
	dm = dl
	dn = fR
dP:
	lU = m.G1
	fT = 0
	if base.B2i32(lU == fT)|base.B2i32(fS == fT) != 0 {
		goto dQ
	}
dR:
	lW = m.G1
	if lW == 0 {
		goto dS
	}
dT:
	l7 = m.G1
	if l7 == 1 {
		e = dd
		f = de
		g = df
		h = dg
		i = y
		j = C
		k = bz
		l = dh
		n = c
		o = t
		p = di
		q = dj
		r = dk
		s = 11
		goto a
	}
	goto au
dK:
	lE = m.G2
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(lE))) = lG - 8
	lH = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(lH)))
	lI = *(*int32)(unsafe.Add(a, uint32(fQ)))
	lJ = *(*int32)(unsafe.Add(a, uint32(fQ)+4))
	dl = lI
	fR = lJ
	goto dL
dU:
	lX = m.G2
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int32)(unsafe.Add(a, uint32(lY))) = 0
	lZ = m.G2
	l1 = m.G2
	l2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(lZ))) = l2 + 4
	l3 = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = dm
	*(*int32)(unsafe.Add(a, uint32(fU)+4)) = dn
	l4 = m.G2
	l5 = m.G2
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = l6 + 8
	goto dT
dM:
	lL = m.G2
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(lL))) = lN - 4
	lO = m.G2
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	fS = lQ
	goto dN
dO:
	lS = m.G0
	bA = lS - 16
	m.G0 = bA
	*(*int32)(unsafe.Add(a, uint32(bA))) = dl
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = bz
	lT = *(*int32)(unsafe.Add(a, _consts[6]))
	dm = lT
	dn = bA
	goto dP
dQ:
	m.StepsLeft = b - 1
	Fn3993(m, dm, 16959708, dn)
	a = m.M
	b = m.StepsLeft
	lV = m.G1
	if lV == 1 {
		goto dU
	}
	goto dR
dS:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	m.StepsLeft = b - 1
	Fn4020(m, bB, 16892237)
	a = m.M
	b = m.StepsLeft
	ma = m.G1
	if ma == 1 {
		e = bB
		f = do
		g = dp
		h = dq
		i = y
		j = C
		k = dr
		l = ds
		n = c
		o = t
		p = dt
		q = du
		r = dv
		s = 12
		goto a
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	m.StepsLeft = b - 1
	Fn4020(m, ay, 16892237)
	a = m.M
	b = m.StepsLeft
	md = m.G1
	if md == 1 {
		e = ay
		f = aP
		g = aQ
		h = aR
		i = aS
		j = aT
		k = aU
		l = aV
		n = c
		o = t
		p = aW
		q = aX
		r = aY
		s = 13
		goto a
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	mg = *(*int32)(unsafe.Add(a, _consts[6]))
	bC = mg
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn3993(m, bC, 16907447, 0)
	a = m.M
	b = m.StepsLeft
	mi = m.G1
	if mi == 1 {
		e = bC
		f = dw
		g = dx
		h = dy
		i = dz
		j = dA
		k = dB
		l = dC
		n = c
		o = dD
		p = dE
		q = dF
		r = dG
		s = 14
		goto a
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	f8 = 0
	f9 = f8
	ga = 10
	gb = f8
	goto aL
aM:
	mm = *(*int32)(unsafe.Add(a, _consts[30]))
	bD = mm
	goto aN
aO:
	dH = 0
	mo = m.G1
	if mo == 2 {
		goto dV
	}
	dI = bD
	dJ = 28
	bE = 18074560
	gc = dH
	gd = dH
dW:
	my = m.G1
	if my == 2 {
		goto dX
	}
	ge = dH
dY:
	mF = m.G1
	if mF == 0 {
		goto dZ
	}
	dL = gc
	dM = gd
d0:
	mK = m.G1
	gg = 0
	if base.B2i32(mK == gg)|base.B2i32(ge == gg) != 0 {
		goto d1
	}
	gh = bE
d2:
	mN = m.G1
	if mN == 0 {
		goto d3
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	mX = m.G1
	if mX == 1 {
		e = bD
		f = af
		g = az
		h = aA
		i = aa
		j = D
		k = G
		l = H
		n = c
		o = I
		p = J
		q = K
		r = L
		s = 15
		goto a
	}
	v = gi
	goto aP
dV:
	mp = m.G2
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mp))) = mr - 20
	ms = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(ms)))
	mt = *(*int32)(unsafe.Add(a, uint32(a0)))
	mu = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	mv = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	mw = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	mx = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	dI = mt
	dJ = mu
	bE = mv
	gc = mx
	gd = mw
	goto dW
d4:
	mO = m.G2
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	*(*int32)(unsafe.Add(a, uint32(mP))) = 0
	mQ = m.G2
	mR = m.G2
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	*(*int32)(unsafe.Add(a, uint32(mQ))) = mS + 4
	mT = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(mT)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = dI
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = dJ
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = bE
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = dM
	*(*int32)(unsafe.Add(a, uint32(a1)+16)) = dL
	mU = m.G2
	mV = m.G2
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	*(*int32)(unsafe.Add(a, uint32(mU))) = mW + 20
	gi = 0
	goto x
dX:
	mz = m.G2
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	*(*int32)(unsafe.Add(a, uint32(mz))) = mB - 4
	mC = m.G2
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	ge = mE
	goto dY
dZ:
	mG = m.G0
	dK = mG - 16
	m.G0 = dK
	gf = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(dK)+12)) = gf
	mH = *(*int32)(unsafe.Add(a, uint32(gf+28)))
	mI = *(*int32)(unsafe.Add(a, uint32(mH+12)))
	mJ = *(*int32)(unsafe.Add(a, uint32(mI+328)))
	dL = mJ
	dM = dK
	goto d0
d1:
	m.StepsLeft = b - 1
	mL = Fn4474(m, dL, dI, dJ, bE)
	a = m.M
	b = m.StepsLeft
	mM = m.G1
	if mM == 1 {
		goto d4
	}
	gh = mL
	goto d2
d3:
	m.G0 = dM + 16
	gi = gh
	goto x
aQ:
	gj = v + 20
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(v+16))))
	if mZ&1 == 0 {
		goto d5
	}
	dN = gj
d6:
	*(*int32)(unsafe.Add(a, uint32(dN+4))) = aa
	w = dN
	bF = base.B2i32(aa == 0)
	goto aR
d5:
	m0 = *(*int32)(unsafe.Add(a, uint32(gj)))
	dN = m0
	goto d6
aS:
	if bF != 0 {
		dQ = bF
		goto j
	}
	dO = aa & 3
	if dO != 0 {
		dQ = dO
		goto j
	}
	dP = dO
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn4467(m, v, aa)
	a = m.M
	b = m.StepsLeft
	m3 = m.G1
	if m3 == 1 {
		e = v
		f = af
		g = w
		h = dP
		i = aa
		j = D
		k = G
		l = H
		n = c
		o = I
		p = J
		q = K
		r = L
		s = 16
		goto a
	}
	goto aV
aW:
	dR = *(*int32)(unsafe.Add(a, uint32(af+4)))
	*(*int32)(unsafe.Add(a, uint32(w+12))) = dR
	bG = base.B2i32(dR == 0)
	an = dR
	goto aX
aY:
	if bG != 0 {
		dU = bG
		goto k
	}
	dS = an & 3
	if dS != 0 {
		dU = dS
		goto k
	}
	dT = dS
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn4467(m, v, an)
	a = m.M
	b = m.StepsLeft
	m7 = m.G1
	if m7 == 1 {
		e = v
		f = af
		g = w
		h = dT
		i = an
		j = D
		k = G
		l = H
		n = c
		o = I
		p = J
		q = K
		r = L
		s = 17
		goto a
	}
	goto a1
a2:
	gk = af + 8
	m9 = *(*int32)(unsafe.Add(a, uint32(gk)))
	bH = gk
	bI = m9
	goto a3
a4:
	nb = m.G1
	if nb == 2 {
		goto d7
	}
	dV = v
	bJ = bI
d8:
	ni = m.G1
	if ni == 2 {
		goto d9
	}
	gm = 0
ea:
	np = m.G1
	if np == 0 {
		goto eb
	}
	gp = w
	bK = bJ
ec:
	nq = m.G1
	if nq == 0 {
		goto ed
	}
ee:
	nr = m.G1
	gq = 0
	if base.B2i32(nr == gq)|base.B2i32(gm == gq) != 0 {
		goto ef
	}
d:
	nC = m.G1
	if nC == 1 {
		e = v
		f = bH
		g = w
		h = bI
		i = an
		j = D
		k = G
		l = H
		n = c
		o = I
		p = J
		q = K
		r = L
		s = 18
		goto a
	}
	goto a5
d7:
	nc = m.G2
	nd = m.G2
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	*(*int32)(unsafe.Add(a, uint32(nc))) = ne - 8
	nf = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(nf)))
	ng = *(*int32)(unsafe.Add(a, uint32(gl)))
	nh = *(*int32)(unsafe.Add(a, uint32(gl)+4))
	dV = ng
	bJ = nh
	goto d8
eg:
	nt = m.G2
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	*(*int32)(unsafe.Add(a, uint32(nu))) = 0
	nv = m.G2
	nw = m.G2
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	*(*int32)(unsafe.Add(a, uint32(nv))) = nx + 4
	ny = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(ny)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = dV
	*(*int32)(unsafe.Add(a, uint32(gr)+4)) = bK
	nz = m.G2
	nA = m.G2
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	*(*int32)(unsafe.Add(a, uint32(nz))) = nB + 8
	goto d
d9:
	nj = m.G2
	nk = m.G2
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	*(*int32)(unsafe.Add(a, uint32(nj))) = nl - 4
	nm = m.G2
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	gm = no
	goto ea
eb:
	*(*int32)(unsafe.Add(a, uint32(w+8))) = bJ
	gn = *(*int32)(unsafe.Add(a, uint32(bJ+4)))
	gp = base.B2i32(gn == 0)
	bK = gn
	goto ec
ed:
	if gp != 0 {
		goto d
	}
	if bK&3 != 0 {
		goto d
	}
	goto ee
ef:
	m.StepsLeft = b - 1
	Fn4467(m, dV, bK)
	a = m.M
	b = m.StepsLeft
	ns = m.G1
	if ns == 1 {
		goto eg
	}
	goto d
a6:
	nE = *(*int32)(unsafe.Add(a, uint32(bH)))
	gs = *(*int32)(unsafe.Add(a, uint32(nE+4)))
	a2 = gs
	bL = base.B2i32(gs == 0)
	goto a7
a8:
	if bL != 0 {
		bM = bL
		goto l
	}
	dW = a2 & 3
	if dW != 0 {
		bM = dW
		goto l
	}
	dX = dW
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn4467(m, v, a2)
	a = m.M
	b = m.StepsLeft
	nH = m.G1
	if nH == 1 {
		e = v
		f = a2
		g = w
		h = dX
		i = an
		j = D
		k = G
		l = H
		n = c
		o = I
		p = J
		q = K
		r = L
		s = 19
		goto a
	}
	goto bb
bc:
	bN = a2
	goto bd
be:
	if bN != 0 {
		d1 = bN
		d2 = bM
		a5 = an
		goto bn
	}
	gt = *(*int32)(unsafe.Add(a, uint32(D+4)))
	dY = *(*int32)(unsafe.Add(a, uint32(gt+28)))
	*(*int32)(unsafe.Add(a, uint32(w+16))) = dY
	a3 = gt
	bO = base.B2i32(dY == 0)
	a4 = dY
	goto bf
bg:
	if bO != 0 {
		aB = a3
		bP = bO
		goto m
	}
	dZ = a4 & 3
	if dZ != 0 {
		aB = a3
		bP = dZ
		goto m
	}
	d0 = dZ
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn4467(m, v, a4)
	a = m.M
	b = m.StepsLeft
	nM = m.G1
	if nM == 1 {
		e = v
		f = a3
		g = w
		h = d0
		i = a4
		j = D
		k = G
		l = H
		n = c
		o = I
		p = J
		q = K
		r = L
		s = 20
		goto a
	}
	goto bj
bk:
	nO = *(*int32)(unsafe.Add(a, uint32(D+4)))
	gu = nO
	goto bl
bm:
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(aB+84))))
	nQ = *(*int32)(unsafe.Add(a, uint32(aB+36)))
	*(*int32)(unsafe.Add(a, uint32(w+20))) = nQ
	nR = int32(uint32(gv)>>6) & 1
	*(*uint8)(unsafe.Add(a, uint32(w+24))) = uint8(nR)
	gD = aB
	gE = bP
	gF = gv
	gG = D
	goto bD
bo:
	aC = D
	goto bp
bq:
	gw = 0
	nU = m.G1
	if nU == 2 {
		goto eh
	}
	bQ = 16966472
	ar = 9
	gx = gw
ei:
	n2 = m.G1
	if n2 == 2 {
		goto ej
	}
	bR = gw
ek:
	n9 = m.G1
	if n9 == 0 {
		goto el
	}
	Q = gx
em:
	ob = m.G1
	if ob == 0 {
		goto en
	}
	d5 = bQ
eo:
	oc = m.G1
	gz = 0
	if base.B2i32(oc == gz)|base.B2i32(bR == gz) != 0 {
		goto ep
	}
eq:
	oe = m.G1
	if oe == 0 {
		goto er
	}
	bS = d5
y:
	of = m.G1
	if of == 0 {
		goto es
	}
	bT = bS
et:
	oi = m.G1
	if base.B2i32(oi == 0)|base.B2i32(bR == 1) != 0 {
		goto eu
	}
	d6 = bT
ev:
	ol = m.G1
	if ol == 0 {
		goto ew
	}
	bU = d6
	d7 = ar
ex:
	om = m.G1
	if base.B2i32(om == 0)|base.B2i32(bR == 2) != 0 {
		goto ey
	}
	gB = bU
ez:
	op = m.G1
	if op == 0 {
		goto eA
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	oz = m.G1
	if oz == 1 {
		e = v
		f = d1
		g = w
		h = d2
		i = a5
		j = aC
		k = G
		l = H
		n = c
		o = I
		p = J
		q = K
		r = L
		s = 21
		goto a
	}
	bV = gC
	goto br
eh:
	nV = m.G2
	nW = m.G2
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	*(*int32)(unsafe.Add(a, uint32(nV))) = nX - 12
	nY = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(nY)))
	nZ = *(*int32)(unsafe.Add(a, uint32(d3)))
	n0 = *(*int32)(unsafe.Add(a, uint32(d3)+8))
	n1 = *(*int32)(unsafe.Add(a, uint32(d3)+4))
	bQ = nZ
	ar = n1
	gx = n0
	goto ei
i:
	oq = m.G2
	or = *(*int32)(unsafe.Add(a, uint32(oq)))
	*(*int32)(unsafe.Add(a, uint32(or))) = ea
	os = m.G2
	ot = m.G2
	ou = *(*int32)(unsafe.Add(a, uint32(ot)))
	*(*int32)(unsafe.Add(a, uint32(os))) = ou + 4
	ov = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ov)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = d8
	*(*int32)(unsafe.Add(a, uint32(eb)+4)) = d9
	*(*int32)(unsafe.Add(a, uint32(eb)+8)) = Q
	ow = m.G2
	ox = m.G2
	oy = *(*int32)(unsafe.Add(a, uint32(ox)))
	*(*int32)(unsafe.Add(a, uint32(ow))) = oy + 12
	gC = 0
	goto z
ej:
	n3 = m.G2
	n4 = m.G2
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	*(*int32)(unsafe.Add(a, uint32(n3))) = n5 - 4
	n6 = m.G2
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	bR = n8
	goto ek
el:
	oa = m.G0
	d4 = oa - 32
	m.G0 = d4
	*(*int32)(unsafe.Add(a, uint32(d4)+12)) = 1610612736
	Q = d4
	goto em
en:
	if bQ != 0 {
		bS = bQ
		goto y
	}
	gy = 17013876
	if ar == 0 {
		bS = gy
		goto y
	}
	d5 = gy
	goto eo
ep:
	m.StepsLeft = b - 1
	Fn4017(m, 16908895, 755, 16820388, 16952126)
	a = m.M
	b = m.StepsLeft
	od = m.G1
	if od == 1 {
		d8 = d5
		d9 = ar
		ea = 0
		goto i
	}
	goto eq
er:
	base.Wasm_trap_unreachable()
	for {
	}
es:
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = ar
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = bS
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = ar
	og = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = og
	oh = 0
	*(*uint16)(unsafe.Add(a, uint32(Q)+30)) = uint16(oh)
	bT = Q + 4
	goto et
eu:
	m.StepsLeft = b - 1
	oj = Fn7529(m, bT)
	a = m.M
	b = m.StepsLeft
	gA = 1
	ok = m.G1
	if ok == gA {
		d8 = bT
		d9 = ar
		ea = gA
		goto i
	}
	d6 = oj
	goto ev
ew:
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = d6
	bU = Q + 4
	d7 = Q + 30
	goto ex
ey:
	m.StepsLeft = b - 1
	on = Fn7513(m, 18726576, bU, d7)
	a = m.M
	b = m.StepsLeft
	oo = m.G1
	if oo == 1 {
		d8 = bU
		d9 = d7
		ea = 2
		goto i
	}
	gB = on
	goto ez
eA:
	m.G0 = Q + 32
	gC = gB
	goto z
bs:
	bW = d1
	goto bt
bu:
	m.StepsLeft = b - 1
	oC = Fn5648(m, bV, 2, bW)
	a = m.M
	b = m.StepsLeft
	oD = m.G1
	if oD == 1 {
		e = v
		f = bW
		g = w
		h = bV
		i = a5
		j = aC
		k = G
		l = H
		n = c
		o = I
		p = J
		q = K
		r = L
		s = 22
		goto a
	}
	as = oC
	goto bv
bw:
	*(*int32)(unsafe.Add(a, uint32(aC))) = as
	bX = base.B2i32(as == 0)
	goto bx
by:
	if bX != 0 {
		goto f
	}
	if as&3 != 0 {
		goto f
	}
	goto bz
bA:
	m.StepsLeft = b - 1
	Fn4467(m, v, as)
	a = m.M
	b = m.StepsLeft
	oH = m.G1
	if oH == 1 {
		e = v
		f = as
		g = w
		h = bX
		i = a5
		j = aC
		k = G
		l = H
		n = c
		o = I
		p = J
		q = K
		r = L
		s = 23
		goto a
	}
	goto f
bB:
	*(*int32)(unsafe.Add(a, uint32(w+20))) = 1
	oJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	*(*uint8)(unsafe.Add(a, uint32(w+24))) = uint8(oJ)
	goto bC
bE:
	m.G0 = c + 16
	m.StepsLeft = b
	return v
bF:
	oM = *(*int32)(unsafe.Add(a, _consts[6]))
	ep = oM
	goto bG
bH:
	m.StepsLeft = b - 1
	Fn3993(m, ep, 16907380, 0)
	a = m.M
	b = m.StepsLeft
	oO = m.G1
	if oO == 1 {
		e = ep
		f = ed
		g = ee
		h = ef
		i = eg
		j = eh
		k = ei
		l = ej
		n = ek
		o = el
		p = em
		q = en
		r = eo
		s = 24
		goto a
	}
	goto bI
bJ:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6663(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ak, gE, gF, gG, gH, gI, ag, gJ, gK, gL, gM, gN, gO, gP, gQ, gR int32
	var gS, c, d, ef, bN, bO, eg, eh, a4, ax, z, gT, gU, gV, gW, gX int32
	var gY, gZ, f, g0, g1, ei, ej, c0, e, s, g2, g3, bP, g4, ek, g5 int32
	var g6, c1, g7, a5, g8, el, g9, bQ, B, ha, bl, hb, c2, hc, hd, he int32
	var hf, hg, em, hh, hi, en, c3, hj, hk, hl, hm, hn, ho, hp, c4, hq int32
	var hr, bR, hs, eo, ht, hu, al, hv, hw, c5, hx, hy, ep, hz, hA, hB int32
	var eq, er, es, hC, hD, hE, hF, hG, hH, et, hI, hJ, hK, eu, ev, hL int32
	var ay, hM, hN, c6, ew, hO, bS, c7, hP, ex, hQ, hR, hS, hT, hU, hV int32
	var hW, bT, hX, hY, hZ, h0, h1, h2, h3, h4, ey, ez, h5, h6, eA, h7 int32
	var h8, h9, ia, ib, ic, eB, id, ie, ig, ih, ii, eC, ij, c8, ik, eD int32
	var il, eE, eF, bU, a6, P, Q, im, eG, in, io, c9, ip, iq, bV, ir int32
	var is, bW, it, iu, eH, iv, eI, da, az, iw, ix, eJ, iy, bX, iz, db int32
	var iA, iB, iC, iD, iE, bY, iF, iG, iH, iI, am, bm, bZ, eK, iJ, iK int32
	var iL, iM, iN, iO, iP, dc, iQ, iR, eL, aF, eM, iS, iT, iU, iV, iW int32
	var iX, eN, eO, iY, iZ, i0, dd, i1, de, i2, i3, eP, eQ, i4, i5, i6 int32
	var i7, i8, i9, b0, ja, jb, jc, jd, je, df, jf, eR, eS, dg, V, jg int32
	var W, jh, eT, aA, eU, eV, aB, aG, X, an, dh, ji, jj, jk, eW, eX int32
	var eY, jl, bn, b1, jm, jn, jo, a7, jp, jq, jr, eZ, js, b2, bo, jt int32
	var ju, jv, b3, b4, b5, b6, b7, b8, b9, jw, di, jx, jy, jz, jA, jB int32
	var a8, jC, jD, jE, jF, jG, jH, ca, dj, dk, dl, e0, e1, jI, jJ, jK int32
	var jL, jM, jN, jO, dm, jP, jQ, dn, aC, do, jR, e2, jS, jT, dp, jU int32
	var jV, dq, jW, jX, e3, jY, jZ, e4, e5, j0, j1, j2, j3, j4, j5, a9 int32
	var j6, j7, j8, j9, ka, kb, kc, dr, bp, bq, br, bs, bt, bu, kd, e6 int32
	var ke, kf, kg, kh, ki, ds, kj, kk, kl, cb, dt, e7, km, kn, ko, kp int32
	var kq, kr, ks, du, kt, ku, bv, dv, kv, cc, ba, kw, cd, kx, e8, ky int32
	var kz, e9, kA, dw, kB, fa, kC, kD, kE, fb, fc, kF, kG, kH, kI, kJ int32
	var kK, dx, kL, kM, kN, fd, kO, ce, kP, fe, ff, fg, dy, ad, fh, ae int32
	var af, kQ, fi, dz, kR, bb, kS, cf, cg, kT, kU, ch, dA, bc, ah, kV int32
	var ci, fj, fk, fl, fm, fn, bw, bd, kW, kX, cj, kY, kZ, k0, ck, k1 int32
	var cl, fo, fp, dB, bx, by, k2, fq, k3, k4, k5, k6, k7, dC, k8, k9 int32
	var la, cm, dD, fr, lb, lc, ld, le, lf, lg, lh, dE, li, lj, bz, dF int32
	var lk, cn, be, ll, co, lm, fs, ln, lo, ft, lp, dG, lq, fu, lr, ls int32
	var lt, fv, fw, lu, lv, lw, lx, ly, lz, dH, lA, lB, lC, fx, lD, cp int32
	var lE, fy, fz, aH, aI, aJ, aK, aL, aM, lF, lG, cq, lH, lI, lJ, cr int32
	var lK, lL, cs, lM, lN, lO, ct, lP, fA, fB, aN, aO, aP, aQ, aR, aS int32
	var lQ, lR, cu, lS, lT, lU, cv, lV, lW, cw, lX, lY, lZ, cx, l2, fC int32
	var fD, aT, aU, aV, aW, aX, aY, l3, l4, cy, l5, l6, l7, cz, l8, l9 int32
	var cA, ma, mb, mc, cB, md, fE, fF, bA, fG, dI, fH, Y, Z, me, mf int32
	var mg, bB, dJ, fI, fJ, fK, fL, fM, fN, aD, aZ, bf, ai, mh, mi, cC int32
	var mj, mk, ml, dK, mm, cD, mn, fO, fP, dL, mo, bC, mp, mq, mr, ms int32
	var mt, bD, mu, mv, mw, mx, my, bg, fQ, dM, fR, dN, mz, mA, mB, mC int32
	var mD, mE, mF, dO, mG, mH, fS, mI, cE, bh, mJ, fT, mK, mL, bE, mM int32
	var fU, mN, fV, fW, mO, dP, dQ, dR, mP, mQ, mR, cF, mS, fX, mT, mU int32
	var fY, mV, fZ, f0, f1, f2, mW, mX, mY, mZ, m0, m1, bF, m2, m3, m4 int32
	var f3, m5, bG, m6, m7, m8, f4, m9, f5, na, cG, ao, bH, nb, nc, nd int32
	var a0, ne, nf, cH, ng, f6, nh, ni, nj, nk, nl, dS, nm, nn, no, a1 int32
	var a2, f7, np, nq, nr, ns, nt, nu, nv, cI, nw, f8, bi, nx, cJ, dT int32
	var ny, f9, nz, nA, aa, nB, ga, nC, nD, gb, nE, nF, cK, nG, nH, gc int32
	var nI, gd, dU, nJ, nK, ge, nL, dV, nM, gf, gg, nN, nO, nP, gh, cL int32
	var nQ, dW, dX, dY, dZ, nR, nS, nT, nU, nV, nW, d0, nX, nY, nZ, gi int32
	var n0, bj, n1, n2, cM, n3, n4, n5, bI, n6, gj, bJ, n7, n8, n9, cN int32
	var d1, d2, cO, cP, oa, gk, d3, d4, d5, ob, ab, ac, gl, ap, aq, ar int32
	var U, cQ, as, at, au, oc, od, cR, oe, of, og, d6, oh, cS, oi, oj int32
	var ok, a3, aE, ol, gm, om, on, oo, op, oq, or, gn, cT, os, gp, cU int32
	var ot, ou, ov, d7, gq, w, t, T, R, C, S, u, A, D, E, F int32
	var ow, ox, cV, oy, gr, oz, oA, bK, bk, bL, oB, gs, oC, oD, oE, gt int32
	var oF, bM, gu, oG, oH, d8, d9, gv, oI, ea, oJ, oK, oL, gw, eb, cW int32
	var cX, oM, oN, cY, oO, oP, oQ, ec, oR, x, y, G, H, I, J, v int32
	var K, L, N, O, oS, ed, gx, gy, ee, cZ, oT, oU, oV, gz, oW, gA int32
	var oX, gB, gC, av, aw, oY, g, h, i, j, k, l, n, o, p, q int32
	var r, oZ, o0, o1, o2, o3, o4, aj, o5, o6, o7 int32
	var gD int64
	_, _ = hy, jX
	ak = 0
	gE = m.G1
	if gE == 2 {
		goto F
	}
	c = l0
	d = l1
	ef = ak
	bN = ak
	bO = ak
	eg = ak
	eh = ak
	a4 = ak
	ax = ak
	z = ak
G:
	gT = m.G1
	if gT == 2 {
		goto H
	}
	f = ak
I:
	g0 = m.G1
	if g0 == 0 {
		goto J
	}
	c0 = ef
	e = eg
	s = eh
K:
	g2 = m.G1
	if g2 == 0 {
		goto L
	}
	bP = c0
M:
	g4 = m.G1
	ek = 0
	if base.B2i32(g4 == ek)|base.B2i32(f == ek) != 0 {
		goto N
	}
	c1 = bP
O:
	g7 = m.G1
	if g7 != 0 {
		goto P
	}
	a5 = c1 - 1
Q:
	g8 = m.G1
	if g8 == 0 {
		goto R
	}
	bQ = bN
	B = bO
S:
	ha = m.G1
	if ha == 0 {
		goto T
	}
	bl = bQ
U:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(f == 1) != 0 {
		goto V
	}
	ay = a4
W:
	hM = m.G1
	if hM == 0 {
		goto X
	}
	bS = a5
	c7 = bl
Y:
	hP = m.G1
	if base.B2i32(hP == 0)|base.B2i32(f == 2) != 0 {
		goto Z
	}
	c8 = ax
aa:
	ik = m.G1
	if ik == 0 {
		goto ab
	}
	eE = bS
	eF = c7
ac:
	bU = eE
	a6 = eF
	P = ay
	Q = c8
i:
	im = m.G1
	if base.B2i32(im == 0)|base.B2i32(f == 3) != 0 {
		goto ad
	}
	c9 = bU
ae:
	ip = m.G1
	if ip == 0 {
		goto af
	}
	bV = c9
ag:
	ir = m.G1
	if ir == 0 {
		goto ah
	}
	bW = bV
ai:
	it = m.G1
	if base.B2i32(it == 0)|base.B2i32(f == 4) != 0 {
		goto aj
	}
ak:
	eH = bW
al:
	iv = m.G1
	if iv == 0 {
		goto am
	}
	da = eH
	az = a6
an:
	iw = m.G1
	if iw == 0 {
		goto ao
	}
	bX = da
ap:
	iz = m.G1
	if base.B2i32(iz == 0)|base.B2i32(f == 5) != 0 {
		goto aq
	}
ar:
	je = m.G1
	if je == 0 {
		goto as
	}
	eR = bX
	eS = az
at:
	dg = eR
	V = eS
j:
	jg = m.G1
	if jg != 0 {
		goto au
	}
	W = V&31 - 1
av:
	jh = m.G1
	if jh == 0 {
		goto aw
	}
	aA = W
	eU = B
	eV = P
	aB = z
ax:
	aG = V
	X = eU
	an = eV
	dh = Q
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ji = m.G1
	if ji == 0 {
		goto az
	}
	bn = aG
	b1 = dh
aA:
	jm = m.G1
	if base.B2i32(jm == 0)|base.B2i32(f == 6) != 0 {
		goto aB
	}
	a7 = b1
aC:
	jp = m.G1
	if jp|a7 == 0 {
		goto aD
	}
	jr = m.G1
	if jr == 0 {
		goto aE
	}
	b2 = aA
	bo = s
aF:
	jt = m.G1
	if base.B2i32(jt == 0)|base.B2i32(f == 7) != 0 {
		goto aG
	}
aH:
	jv = m.G1
	if jv == 0 {
		x = c
		y = d
		G = b2
		H = bn
		I = f
		J = X
		v = e
		K = bo
		L = an
		N = a7
		O = aB
		goto b
	}
	b3 = b2
	b4 = bn
	b5 = X
	b6 = bo
	b7 = an
	b8 = a7
	b9 = aB
aI:
	jw = m.G1
	if base.B2i32(jw == 0)|base.B2i32(f == 8) != 0 {
		goto aJ
	}
aK:
	ka = m.G1
	if base.B2i32(ka == 0)|base.B2i32(f == 9) != 0 {
		goto aL
	}
aM:
	kc = m.G1
	if kc == 0 {
		goto aN
	}
	dr = b3
	bp = b4
	bq = b5
	br = b6
	bs = b7
	bt = b8
	bu = b9
aO:
	kd = m.G1
	if base.B2i32(kd == 0)|base.B2i32(f == 10) != 0 {
		goto aP
	}
	ce = dr
aQ:
	kP = m.G1
	if kP == 0 {
		goto aR
	}
	ff = ce
	fg = bp
	dy = bq
	ad = br
	fh = bs
	ae = bt
	af = bu
aS:
	kQ = m.G1
	if kQ == 0 {
		goto aT
	}
	ch = ff
	dA = fg
	bc = dy
	ah = fh
aU:
	kV = m.G1
	if kV == 0 {
		goto aV
	}
	fk = ch
	fl = dA
	fm = bc
aW:
	fn = fk
	bw = fl
	bd = fm
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kW = m.G1
	if kW == 0 {
		goto aY
	}
	cj = fn
aZ:
	kY = m.G1
	if base.B2i32(kY == 0)|base.B2i32(f == 11) != 0 {
		goto a0
	}
	ck = cj
a1:
	k1 = m.G1
	if k1 == 0 {
		goto a2
	}
	dB = ck
	bx = bw
	by = bd
a3:
	k2 = m.G1
	if base.B2i32(k2 == 0)|base.B2i32(f == 12) != 0 {
		goto a4
	}
	cp = dB
a5:
	lE = m.G1
	if lE == 0 {
		goto a6
	}
	fz = cp
	aH = bx
	aI = by
	aJ = ad
	aK = ah
	aL = ae
	aM = af
a7:
	lF = m.G1
	if lF == 0 {
		goto a8
	}
	cq = fz
a9:
	lH = m.G1
	if base.B2i32(lH == 0)|base.B2i32(f == 13) != 0 {
		goto ba
	}
	cr = cq
bb:
	lK = m.G1
	if lK == 0 {
		goto bc
	}
	cs = cr
bd:
	lM = m.G1
	if base.B2i32(lM == 0)|base.B2i32(f == 14) != 0 {
		goto be
	}
	ct = cs
bf:
	lP = m.G1
	if lP == 0 {
		goto bg
	}
	fB = ct
	aN = aH
	aO = aI
	aP = aJ
	aQ = aK
	aR = aL
	aS = aM
bh:
	lQ = m.G1
	if lQ == 0 {
		goto bi
	}
	cu = fB
bj:
	lS = m.G1
	if base.B2i32(lS == 0)|base.B2i32(f == 15) != 0 {
		goto bk
	}
	cv = cu
bl:
	lV = m.G1
	if lV == 0 {
		goto bm
	}
	cw = cv
bn:
	lX = m.G1
	if base.B2i32(lX == 0)|base.B2i32(f == 16) != 0 {
		goto bo
	}
	cx = cw
bp:
	l2 = m.G1
	if l2 == 0 {
		goto bq
	}
	fD = cx
	aT = aN
	aU = aO
	aV = aP
	aW = aQ
	aX = aR
	aY = aS
br:
	l3 = m.G1
	if l3 == 0 {
		goto bs
	}
	cy = fD
bt:
	l5 = m.G1
	if base.B2i32(l5 == 0)|base.B2i32(f == 17) != 0 {
		goto bu
	}
	cz = cy
bv:
	l8 = m.G1
	if l8 == 0 {
		goto bw
	}
	cA = cz
bx:
	ma = m.G1
	if base.B2i32(ma == 0)|base.B2i32(f == 18) != 0 {
		goto by
	}
	cB = cA
bz:
	md = m.G1
	if md == 0 {
		goto bA
	}
	fF = cB
	bA = aT
	fG = aU
	dI = aV
	fH = aW
	Y = aX
	Z = aY
bB:
	me = m.G1
	if me == 0 {
		goto bC
	}
	fJ = fF
	fK = bA
	fL = fG
	fM = fH
bD:
	fN = fJ
	aD = fK
	aZ = fL
	bf = dI
	ai = fM
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mh = m.G1
	if mh == 0 {
		goto bF
	}
	cC = fN
bG:
	mj = m.G1
	if base.B2i32(mj == 0)|base.B2i32(f == 19) != 0 {
		goto bH
	}
	dK = cC
bI:
	mm = m.G1
	if mm != 0 {
		goto bJ
	}
	cD = base.B2i32(dK == 0)
bK:
	mn = m.G1
	if mn == 0 {
		goto bL
	}
	dL = cD
bM:
	mo = m.G1
	if base.B2i32(mo == 0)|base.B2i32(f == 20) != 0 {
		goto bN
	}
	bG = bf
bO:
	m6 = m.G1
	if m6 == 0 {
		goto bP
	}
	cG = dL
	ao = aD
	bH = bG
bQ:
	nb = m.G1
	if base.B2i32(nb == 0)|base.B2i32(f == 21) != 0 {
		goto bR
	}
	a0 = aZ
bS:
	ne = m.G1
	if ne == 0 {
		goto bT
	}
	cH = cG
bU:
	ng = m.G1
	if base.B2i32(ng == 0)|base.B2i32(f == 22) != 0 {
		goto bV
	}
	bj = bH
bW:
	n1 = m.G1
	if n1 == 0 {
		goto bX
	}
	cM = cH
bY:
	n3 = m.G1
	if base.B2i32(n3 == 0)|base.B2i32(f == 23) != 0 {
		goto bZ
	}
	bI = ai
b0:
	n6 = m.G1
	if n6 == 0 {
		goto b1
	}
	bJ = cM
b2:
	n7 = m.G1
	if base.B2i32(n7 == 0)|base.B2i32(f == 24) != 0 {
		goto b3
	}
b4:
	n9 = m.G1
	if n9 == 0 {
		x = c
		y = d
		G = bJ
		H = ao
		I = f
		J = a0
		v = e
		K = bj
		L = bI
		N = Y
		O = Z
		goto b
	}
	cN = bJ
	d1 = ao
	d2 = a0
	cO = bj
	cP = bI
b5:
	oa = m.G1
	if oa == 0 {
		goto b6
	}
	d4 = d1
	d5 = d2
b7:
	ob = m.G1
	if ob == 0 {
		w = c
		t = d
		T = cN
		R = d4
		C = f
		S = d5
		u = e
		A = cO
		D = cP
		E = Y
		F = Z
		goto c
	}
	ab = c
	ac = d
	gl = cN
	ap = d4
	aq = f
	ar = d5
	U = e
	cQ = cO
	as = cP
	at = Y
	au = Z
b8:
	oc = m.G1
	if oc == 0 {
		goto b9
	}
	cR = gl
ca:
	oe = m.G1
	if base.B2i32(oe == 0)|base.B2i32(aq == 25) != 0 {
		goto cb
	}
	d6 = cR
cc:
	oh = m.G1
	if oh != 0 {
		goto cd
	}
	cS = base.B2i32(d6 == 0)
ce:
	oi = m.G1
	if oi == 0 {
		goto cf
	}
	a3 = cS
	aE = cQ
cg:
	ol = m.G1
	if a3 != 0 {
		goto ch
	}
	gm = 1
ci:
	if gm != 0 {
		goto cj
	}
ck:
	op = m.G1
	if base.B2i32(op == 0)|base.B2i32(aq == 27) != 0 {
		goto cl
	}
cm:
	or = m.G1
	if or == 0 {
		x = ab
		y = ac
		G = a3
		H = ap
		I = aq
		J = ar
		v = U
		K = aE
		L = as
		N = at
		O = au
		goto b
	}
	gn = a3
	cT = aE
cn:
	os = m.G1
	if os == 0 {
		goto co
	}
	cU = gn
cp:
	ot = m.G1
	if base.B2i32(ot == 0)|base.B2i32(aq == 28) != 0 {
		goto cq
	}
cr:
	ov = m.G1
	if ov == 0 {
		goto cs
	}
	gq = cU
ct:
	w = ab
	t = ac
	T = gq
	R = ap
	C = aq
	S = ar
	u = U
	A = cT
	D = as
	E = at
	F = au
c:
	ow = m.G1
	if ow == 0 {
		goto cu
	}
	cV = T
cv:
	oy = m.G1
	if oy == 0 {
		goto cw
	}
	bK = cV
	bk = R
	bL = S
cx:
	oB = m.G1
	if bK != 0 {
		goto cy
	}
	gs = 1
cz:
	if gs != 0 {
		goto cA
	}
	ea = bK
cB:
	oJ = m.G1
	if base.B2i32(oJ == 0)|base.B2i32(C == 30) != 0 {
		goto cC
	}
	gw = ea
cD:
	eb = gw
	cW = bk
	cX = bL
k:
	oM = m.G1
	if oM == 0 {
		goto cE
	}
	cY = eb
cF:
	oO = m.G1
	if base.B2i32(oO == 0)|base.B2i32(C == 31) != 0 {
		goto cG
	}
	ec = cY
cH:
	oR = m.G1
	if base.B2i32(oR == 0)&base.B2i32(ec != 2) != 0 {
		av = u
		aw = A
		goto d
	}
	x = w
	y = t
	G = ec
	H = cW
	I = C
	J = cX
	v = u
	K = A
	L = D
	N = E
	O = F
b:
	oS = m.G1
	if oS == 0 {
		goto cI
	}
	ee = H
	cZ = K
cJ:
	oT = m.G1
	if base.B2i32(oT == 0)|base.B2i32(I == 32) != 0 {
		goto cK
	}
	gz = x
cL:
	oW = m.G1
	if oW == 0 {
		goto cM
	}
	gC = cZ
cN:
	av = v
	aw = gC
d:
	oY = m.G1
	if oY == 0 {
		goto cO
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH - 40
	gI = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(gI)))
	gJ = *(*int32)(unsafe.Add(a, uint32(ag)))
	gK = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	gL = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	gM = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	gN = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	gO = *(*int32)(unsafe.Add(a, uint32(ag)+24))
	gP = *(*int32)(unsafe.Add(a, uint32(ag)+28))
	gQ = *(*int32)(unsafe.Add(a, uint32(ag)+32))
	gR = *(*int32)(unsafe.Add(a, uint32(ag)+36))
	gS = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	c = gJ
	d = gS
	ef = gK
	bN = gL
	bO = gM
	eg = gN
	eh = gO
	a4 = gP
	ax = gQ
	z = gR
	goto G
a:
	oZ = m.G2
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	*(*int32)(unsafe.Add(a, uint32(o0))) = r
	o1 = m.G2
	o2 = m.G2
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	*(*int32)(unsafe.Add(a, uint32(o1))) = o3 + 4
	o4 = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(o4)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = g
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(aj)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(aj)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(aj)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(aj)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(aj)+36)) = q
	o5 = m.G2
	o6 = m.G2
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	*(*int32)(unsafe.Add(a, uint32(o5))) = o7 + 40
	m.StepsLeft = b
	return 0
H:
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW - 4
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	f = gZ
	goto I
J:
	g1 = m.G0
	ei = g1 - 48
	m.G0 = ei
	ej = 0
	c0 = base.B2i32(c == ej)
	e = ei
	s = ej
	goto K
L:
	if c0 != 0 {
		av = e
		aw = s
		goto d
	}
	if c&3 != 0 {
		av = e
		aw = s
		goto d
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(d)))
	bP = g3
	goto M
N:
	m.StepsLeft = b - 1
	g5 = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == 1 {
		g = c
		h = d
		i = bP
		j = bN
		k = bO
		l = e
		n = s
		o = a4
		p = ax
		q = z
		r = 0
		goto a
	}
	c1 = g5
	goto O
P:
	a5 = c1
	goto Q
R:
	switch a5 {
	case 0:
		av = e
		aw = s
		goto d
	case 1:
		x = c
		y = d
		G = a5
		H = bN
		I = f
		J = bO
		v = e
		K = s
		L = a4
		N = ax
		O = z
		goto b
	default:
	}
	el = d + 8
	g9 = *(*int32)(unsafe.Add(a, uint32(el)))
	bQ = g9
	B = el
	goto S
T:
	if bQ != 0 {
		bU = a5
		a6 = bQ
		P = a4
		Q = ax
		goto i
	}
	bl = d + 12
	goto U
V:
	c2 = 0
	hc = m.G1
	if hc == 2 {
		goto cP
	}
	en = c2
	c3 = c2
cQ:
	hj = m.G1
	if hj == 2 {
		goto cR
	}
	c4 = c2
cS:
	hq = m.G1
	if hq == 0 {
		goto cT
	}
	bR = en
cU:
	hs = m.G1
	eo = 0
	if base.B2i32(hs == eo)|base.B2i32(c4 == eo) != 0 {
		goto cV
	}
	al = bR
cW:
	hv = m.G1
	if hv == 0 {
		goto cX
	}
	c5 = c3
cY:
	hx = m.G1
	if base.B2i32(hx == 0)|base.B2i32(c4 == 1) != 0 {
		goto cZ
	}
c0:
	hA = m.G1
	if hA == 0 {
		goto c1
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ev = 1
	hL = m.G1
	if hL == ev {
		g = c
		h = d
		i = a5
		j = bl
		k = B
		l = e
		n = s
		o = a4
		p = ax
		q = z
		r = ev
		goto a
	}
	ay = eu
	goto W
cP:
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf - 8
	hg = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(hg)))
	hh = *(*int32)(unsafe.Add(a, uint32(em)))
	hi = *(*int32)(unsafe.Add(a, uint32(em)+4))
	en = hh
	c3 = hi
	goto cQ
m:
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = es
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG + 4
	hH = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(et))) = eq
	*(*int32)(unsafe.Add(a, uint32(et)+4)) = er
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK + 8
	eu = 0
	goto l
cR:
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm - 4
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	c4 = hp
	goto cS
cT:
	hr = *(*int32)(unsafe.Add(a, _consts[31]))
	bR = hr
	goto cU
cV:
	m.StepsLeft = b - 1
	ht = Fn4463(m, bR, 8, 40)
	a = m.M
	b = m.StepsLeft
	hu = m.G1
	if hu == 1 {
		eq = bR
		er = c3
		es = 0
		goto m
	}
	al = ht
	goto cW
cX:
	*(*int64)(unsafe.Add(a, uint32(al+12))) = 2
	hw = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = hw | 16777216
	c5 = al + 16
	goto cY
cZ:
	m.StepsLeft = b - 1
	hy = Fn7450(m, c5, 17968592, 0)
	a = m.M
	b = m.StepsLeft
	ep = 1
	hz = m.G1
	if hz == ep {
		eq = al
		er = c5
		es = ep
		goto m
	}
	goto c0
c1:
	hB = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = hB | 32768
	m.StepsLeft = b - 1
	Fn4469(m)
	a = m.M
	b = m.StepsLeft
	eu = al
	goto l
X:
	*(*int32)(unsafe.Add(a, uint32(bl))) = ay
	if ay == 0 {
		goto n
	}
	if ay&3 != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(ay+4))) = 0
n:
	hN = *(*int32)(unsafe.Add(a, uint32(bl)))
	c6 = hN + 16
	*(*int32)(unsafe.Add(a, uint32(B))) = c6
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(d+28))))
	hO = base.B2i32(ew != 1)
	if ew != 1 {
		bU = hO
		a6 = c6
		P = ay
		Q = ax
		goto i
	}
	bS = d + 24
	c7 = c6
	goto Y
Z:
	ex = 0
	hQ = m.G1
	if hQ == 2 {
		goto c2
	}
	bT = ex
c3:
	hX = m.G1
	hY = m.G1
	if hY == 2 {
		goto c4
	}
	ey = ex
c5:
	if base.B2i32(hX == 0)|base.B2i32(ey == 0) != 0 {
		goto c6
	}
	eA = bT
c7:
	h7 = m.G1
	if h7 == 0 {
		goto c8
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ij = m.G1
	if ij == 1 {
		g = c
		h = d
		i = bS
		j = c7
		k = B
		l = e
		n = s
		o = ay
		p = ax
		q = z
		r = 2
		goto a
	}
	c8 = eC
	goto aa
c2:
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT - 4
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	bT = hW
	goto c3
c9:
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ez
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	eB = 4
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic + eB
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = bT
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii + eB
	eC = 0
	goto o
c4:
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 - 4
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	ey = h4
	goto c5
c6:
	ez = 0
	m.StepsLeft = b - 1
	h5 = Fn3063(m, ez, bT)
	a = m.M
	b = m.StepsLeft
	h6 = m.G1
	if h6 == 1 {
		goto c9
	}
	eA = h5
	goto c7
c8:
	eC = eA
	goto o
ab:
	*(*int32)(unsafe.Add(a, uint32(bS))) = c8
	eD = d + 8
	il = *(*int32)(unsafe.Add(a, uint32(eD)))
	eE = eD
	eF = il
	goto ac
ad:
	eG = 1
	m.StepsLeft = b - 1
	in = Fn7467(m, a6, c, eG)
	a = m.M
	b = m.StepsLeft
	io = m.G1
	if io == eG {
		g = c
		h = d
		i = bU
		j = a6
		k = B
		l = e
		n = s
		o = P
		p = Q
		q = z
		r = 3
		goto a
	}
	c9 = in
	goto ae
af:
	if c9 != 0 {
		av = e
		aw = s
		goto d
	}
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(d+29))))
	bV = iq
	goto ag
ah:
	if bV != 0 {
		eH = bV
		goto al
	}
	is = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bW = is
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn4467(m, bW, c)
	a = m.M
	b = m.StepsLeft
	iu = m.G1
	if iu == 1 {
		g = c
		h = d
		i = bW
		j = a6
		k = B
		l = e
		n = s
		o = P
		p = Q
		q = z
		r = 4
		goto a
	}
	goto ak
am:
	eI = *(*int32)(unsafe.Add(a, uint32(c)))
	da = base.B2i32(eI&31 != 26)
	az = eI
	goto an
ao:
	if da == 0 {
		goto da
	}
db:
	eJ = *(*int32)(unsafe.Add(a, uint32(c+8)))
	iy = base.B2i32(eJ&67633150 == 0)
	if eJ&67633150 == 0 {
		dg = iy
		V = az
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = 0
	bX = e + 36
	goto ap
da:
	ix = base.B2i32(az&127002 != 53274)
	if az&127002 != 53274 {
		dg = ix
		V = az
		goto j
	}
	goto db
aq:
	db = 0
	iA = m.G1
	if iA == 2 {
		goto dc
	}
	am = c
	bm = 3722
	bZ = bX
	eK = db
dd:
	iJ = m.G1
	if iJ == 2 {
		goto de
	}
	dc = db
df:
	iQ = m.G1
	if iQ == 0 {
		goto dg
	}
	aF = eK
	eM = db
dh:
	iS = m.G1
	if iS == 0 {
		goto di
	}
dj:
	iX = m.G1
	eN = 0
	if base.B2i32(iX == eN)|base.B2i32(dc == eN) != 0 {
		goto dk
	}
dl:
	iZ = m.G1
	if iZ == 0 {
		goto p
	}
q:
	i0 = m.G1
	if i0 == 0 {
		goto dm
	}
	dd = bm
dn:
	i1 = m.G1
	if base.B2i32(i1 == 0)|base.B2i32(dc == 1) != 0 {
		goto do
	}
p:
	i3 = m.G1
	if i3 == 0 {
		goto dp
	}
r:
	jd = m.G1
	if jd == 1 {
		g = c
		h = d
		i = bX
		j = az
		k = B
		l = e
		n = s
		o = P
		p = Q
		q = z
		r = 5
		goto a
	}
	goto ar
dc:
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD - 16
	iE = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(iE)))
	iF = *(*int32)(unsafe.Add(a, uint32(bY)))
	iG = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	iH = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	iI = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	am = iF
	bm = iG
	bZ = iH
	eK = iI
	goto dd
s:
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = eQ
	i6 = m.G2
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = i8 + 4
	i9 = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = am
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = eP
	*(*int32)(unsafe.Add(a, uint32(b0)+8)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b0)+12)) = aF
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc + 16
	goto r
de:
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM - 4
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	dc = iP
	goto df
dg:
	iR = m.G0
	eL = iR - 16
	m.G0 = eL
	aF = eL
	eM = base.B2i32(am == 0)
	goto dh
di:
	if eM != 0 {
		goto e
	}
	if am&3 != 0 {
		goto e
	}
	iT = *(*int32)(unsafe.Add(a, uint32(am)))
	if iT&30 != 2 {
		goto e
	}
	gD = *(*int64)(unsafe.Add(a, uint32(am+80)))
	if gD == 0 {
		goto dq
	}
	m.StepsLeft = b - 1
	iW = Fn3400(m, gD)
	a = m.M
	b = m.StepsLeft
	if iW == 0 {
		goto q
	}
e:
	goto dj
dq:
	iU = *(*int32)(unsafe.Add(a, _consts[24]))
	if iU != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	iV = Fn6638(m)
	a = m.M
	b = m.StepsLeft
	if iV != 0 {
		goto e
	}
	goto q
dk:
	eO = 1
	m.StepsLeft = b - 1
	Fn8493(m, am, bm, bZ, eO)
	a = m.M
	b = m.StepsLeft
	iY = m.G1
	if iY == eO {
		eP = bm
		eQ = 0
		goto s
	}
	goto dl
dm:
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = bZ
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = am
	dd = aF + 4
	goto dn
do:
	de = 1
	m.StepsLeft = b - 1
	Fn8493(m, am, 4672, dd, de)
	a = m.M
	b = m.StepsLeft
	i2 = m.G1
	if i2 == de {
		eP = dd
		eQ = de
		goto s
	}
	goto p
dp:
	m.G0 = aF + 16
	goto r
as:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(e)+36)))
	if df != 0 {
		x = c
		y = d
		G = df
		H = az
		I = f
		J = B
		v = e
		K = s
		L = P
		N = Q
		O = z
		goto b
	}
	jf = *(*int32)(unsafe.Add(a, uint32(c)))
	eR = df
	eS = jf
	goto at
au:
	W = dg
	goto av
aw:
	switch W {
	case 0, 3, 4, 5, 9, 19:
		w = c
		t = d
		T = W
		R = V
		C = f
		S = B
		u = e
		A = s
		D = P
		E = Q
		F = z
		goto c
	default:
		b3 = W
		b4 = V
		b5 = B
		b6 = s
		b7 = P
		b8 = Q
		b9 = z
		goto aI
	case 6:
	case 7:
		ab = c
		ac = d
		gl = W
		ap = V
		aq = f
		ar = B
		U = e
		cQ = s
		as = P
		at = Q
		au = z
		goto b8
	case 8:
		fF = W
		bA = V
		fG = B
		dI = s
		fH = P
		Y = Q
		Z = z
		goto bB
	case 11:
		ff = W
		fg = V
		dy = B
		ad = s
		fh = P
		ae = Q
		af = z
		goto aS
	case 12:
		fD = W
		aT = V
		aU = B
		aV = s
		aW = P
		aX = Q
		aY = z
		goto br
	case 13:
		fz = W
		aH = V
		aI = B
		aJ = s
		aK = P
		aL = Q
		aM = z
		goto a7
	case 14:
		fB = W
		aN = V
		aO = B
		aP = s
		aQ = P
		aR = Q
		aS = z
		goto bh
	case 25:
		dr = W
		bp = V
		bq = B
		br = s
		bs = P
		bt = Q
		bu = z
		goto aO
	}
	eT = 0
	aA = c + 12
	eU = eT
	eV = eT
	aB = c + 20
	goto ax
az:
	if aG&8192 == 0 {
		goto dr
	}
	eW = base.B2i32(uint32(int32(uint32(aG)>>15)&127) <= uint32(X))
	if uint32(int32(uint32(aG)>>15)&127) <= uint32(X) {
		w = c
		t = d
		T = aA
		R = eW
		C = f
		S = X
		u = e
		A = s
		D = an
		E = aA
		F = aB
		goto c
	}
	eX = eW
	eY = aA
ds:
	jl = *(*int32)(unsafe.Add(a, uint32(an+eY)))
	bn = eX
	b1 = jl
	goto aA
dr:
	jj = *(*int32)(unsafe.Add(a, uint32(aA)))
	if jj <= X {
		w = c
		t = d
		T = aA
		R = aG
		C = f
		S = X
		u = e
		A = s
		D = an
		E = dh
		F = aB
		goto c
	}
	jk = *(*int32)(unsafe.Add(a, uint32(aB)))
	eX = aG
	eY = jk
	goto ds
aB:
	m.StepsLeft = b - 1
	jn = Fn6663(m, b1, d)
	a = m.M
	b = m.StepsLeft
	jo = m.G1
	if jo == 1 {
		g = c
		h = d
		i = aA
		j = bn
		k = X
		l = e
		n = s
		o = an
		p = b1
		q = aB
		r = 6
		goto a
	}
	a7 = jn
	goto aC
aD:
	jq = *(*int32)(unsafe.Add(a, uint32(c)))
	aG = jq
	X = X + 1
	an = an + 4
	dh = a7
	goto ay
aE:
	eZ = d + 16
	js = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	b2 = eZ
	bo = js
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn6657(m, bo, 16894106, e)
	a = m.M
	b = m.StepsLeft
	ju = m.G1
	if ju == 1 {
		g = c
		h = d
		i = b2
		j = bn
		k = X
		l = e
		n = bo
		o = an
		p = a7
		q = aB
		r = 7
		goto a
	}
	goto aH
aJ:
	di = 0
	jx = m.G1
	if jx == 2 {
		goto dt
	}
	ca = c
	dj = 16908646
	dk = 2088
	dl = 16780670
	e0 = di
	e1 = di
du:
	jI = m.G1
	if jI == 2 {
		goto dv
	}
	dm = di
dw:
	jP = m.G1
	if jP == 0 {
		goto dx
	}
	aC = e0
	do = e1
dy:
	jR = m.G1
	e2 = 0
	if base.B2i32(jR == e2)|base.B2i32(dm == e2) != 0 {
		goto dz
	}
	dp = ca
dA:
	jU = m.G1
	if jU == 0 {
		goto dB
	}
	dq = dp
dC:
	jW = m.G1
	if base.B2i32(jW == 0)|base.B2i32(dm == 1) != 0 {
		goto dD
	}
dE:
	jZ = m.G1
	if jZ == 0 {
		goto dF
	}
t:
	j9 = m.G1
	if j9 == 1 {
		g = c
		h = d
		i = b3
		j = b4
		k = b5
		l = e
		n = b6
		o = b7
		p = b8
		q = b9
		r = 8
		goto a
	}
	goto aK
dt:
	jy = m.G2
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = jA - 24
	jB = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(jB)))
	jC = *(*int32)(unsafe.Add(a, uint32(a8)))
	jD = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	jE = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	jF = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	jG = *(*int32)(unsafe.Add(a, uint32(a8)+20))
	jH = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	ca = jC
	dj = jH
	dk = jD
	dl = jE
	e0 = jF
	e1 = jG
	goto du
u:
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = e5
	j2 = m.G2
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = j4 + 4
	j5 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = e4
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = dj
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = dk
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = dl
	*(*int32)(unsafe.Add(a, uint32(a9)+16)) = aC
	*(*int32)(unsafe.Add(a, uint32(a9)+20)) = do
	j6 = m.G2
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = j8 + 24
	goto t
dv:
	jJ = m.G2
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = jL - 4
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	dm = jO
	goto dw
dx:
	jQ = m.G0
	dn = jQ - 272
	m.G0 = dn
	aC = dn
	do = dn + 16
	goto dy
dz:
	m.StepsLeft = b - 1
	jS = Fn4603(m, do, 256, ca)
	a = m.M
	b = m.StepsLeft
	jT = m.G1
	if jT == 1 {
		e4 = ca
		e5 = 0
		goto u
	}
	dp = jS
	goto dA
dB:
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = dp
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = dk
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = dj
	*(*int32)(unsafe.Add(a, uint32(aC))) = dl
	jV = *(*int32)(unsafe.Add(a, _consts[32]))
	dq = jV
	goto dC
dD:
	m.StepsLeft = b - 1
	jX = Fn9809(m, dq, 17000293, aC)
	a = m.M
	b = m.StepsLeft
	e3 = 1
	jY = m.G1
	if jY == e3 {
		e4 = dq
		e5 = e3
		goto u
	}
	goto dE
dF:
	m.G0 = aC + 272
	goto t
aL:
	m.StepsLeft = b - 1
	Fn4013(m, 16882714, 0)
	a = m.M
	b = m.StepsLeft
	kb = m.G1
	if kb == 1 {
		g = c
		h = d
		i = b3
		j = b4
		k = b5
		l = e
		n = b6
		o = b7
		p = b8
		q = b9
		r = 9
		goto a
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	e6 = 0
	ke = m.G1
	if ke == 2 {
		goto dG
	}
	cb = c
	dt = d
	e7 = e6
dH:
	km = m.G1
	if km == 2 {
		goto dI
	}
	du = e6
dJ:
	kt = m.G1
	if kt == 0 {
		goto dK
	}
	cc = dt
	ba = e7
dL:
	kw = m.G1
	if kw == 0 {
		goto dM
	}
	cd = cc
dN:
	kx = m.G1
	e8 = 0
	if base.B2i32(kx == e8)|base.B2i32(du == e8) != 0 {
		goto dO
	}
dP:
	kz = m.G1
	if kz == 0 {
		goto v
	}
	e9 = cd
dQ:
	kA = m.G1
	if kA != 0 {
		goto dR
	}
	dw = ba + 4
dS:
	kB = m.G1
	if base.B2i32(kB == 0)|base.B2i32(du == 1) != 0 {
		goto dT
	}
v:
	kD = m.G1
	if kD == 0 {
		goto dU
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	kO = m.G1
	if kO == 1 {
		g = c
		h = d
		i = dr
		j = bp
		k = bq
		l = e
		n = br
		o = bs
		p = bt
		q = bu
		r = 10
		goto a
	}
	ce = fd
	goto aQ
dG:
	kf = m.G2
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kh - 12
	ki = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(ki)))
	kj = *(*int32)(unsafe.Add(a, uint32(ds)))
	kk = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	kl = *(*int32)(unsafe.Add(a, uint32(ds)+8))
	cb = kj
	dt = kk
	e7 = kl
	goto dH
x:
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kG))) = fc
	kH = m.G2
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(kH))) = kJ + 4
	kK = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = cb
	*(*int32)(unsafe.Add(a, uint32(dx)+4)) = fb
	*(*int32)(unsafe.Add(a, uint32(dx)+8)) = ba
	kL = m.G2
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	*(*int32)(unsafe.Add(a, uint32(kL))) = kN + 12
	fd = 0
	goto w
dI:
	kn = m.G2
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(kn))) = kp - 4
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	du = ks
	goto dJ
dK:
	ku = m.G0
	bv = ku - 16
	m.G0 = bv
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = dv
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = dt
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = dv
	m.StepsLeft = b - 1
	kv = Fn9084(m)
	a = m.M
	b = m.StepsLeft
	cc = base.B2i32(kv == dv)
	ba = bv
	goto dL
dM:
	if cc != 0 {
		e9 = cc
		goto dQ
	}
	cd = ba + 4
	goto dN
dO:
	m.StepsLeft = b - 1
	Fn4596(m, cb, 3755, cd)
	a = m.M
	b = m.StepsLeft
	ky = m.G1
	if ky == 1 {
		fb = cd
		fc = 0
		goto x
	}
	goto dP
dR:
	dw = e9
	goto dS
dT:
	m.StepsLeft = b - 1
	Fn4594(m, cb, 3755, dw)
	a = m.M
	b = m.StepsLeft
	fa = 1
	kC = m.G1
	if kC == fa {
		fb = dw
		fc = fa
		goto x
	}
	goto v
dU:
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+4)))
	m.G0 = ba + 16
	fd = kE
	goto w
aR:
	fe = base.B2i32(ce == 0)
	if ce == 0 {
		w = c
		t = d
		T = fe
		R = bp
		C = f
		S = bq
		u = e
		A = br
		D = bs
		E = bt
		F = bu
		goto c
	}
	x = c
	y = d
	G = fe
	H = bp
	I = f
	J = bq
	v = e
	K = br
	L = bs
	N = bt
	O = bu
	goto b
aT:
	fi = c + 20
	dz = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if dz&1 == 0 {
		goto dV
	}
	bb = fi
dW:
	kS = base.B2i32(bb == 0)
	if bb == 0 {
		w = c
		t = d
		T = kS
		R = dz
		C = f
		S = dy
		u = e
		A = ad
		D = bb
		E = ae
		F = af
		goto c
	}
	cf = dz & -2
	cg = *(*int32)(unsafe.Add(a, uint32(cf+4)))
	kT = base.B2i32(cg == 0)
	if cg == 0 {
		w = c
		t = d
		T = kT
		R = cf
		C = f
		S = cg
		u = e
		A = ad
		D = bb
		E = ae
		F = af
		goto c
	}
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(cf+61))))
	ch = base.B2i32(kU&64 == 0)
	dA = cf
	bc = cg
	ah = bb
	goto aU
dV:
	kR = *(*int32)(unsafe.Add(a, uint32(fi)))
	bb = kR
	goto dW
aV:
	if ch != 0 {
		dB = ch
		bx = dA
		by = bc
		goto a3
	}
	ci = *(*int32)(unsafe.Add(a, uint32(bc)))
	fj = base.B2i32(ci == -1)
	if ci == -1 {
		w = c
		t = d
		T = fj
		R = ci
		C = f
		S = bc
		u = e
		A = ad
		D = ah
		E = ae
		F = af
		goto c
	}
	fk = fj
	fl = ci
	fm = bc + 4
	goto aW
aY:
	kX = *(*int32)(unsafe.Add(a, uint32(bw+ah)))
	cj = kX
	goto aZ
a0:
	m.StepsLeft = b - 1
	kZ = Fn6663(m, cj, d)
	a = m.M
	b = m.StepsLeft
	k0 = m.G1
	if k0 == 1 {
		g = c
		h = d
		i = cj
		j = bw
		k = bd
		l = e
		n = ad
		o = ah
		p = ae
		q = af
		r = 11
		goto a
	}
	ck = kZ
	goto a1
a2:
	if ck != 0 {
		x = c
		y = d
		G = ck
		H = bw
		I = f
		J = bd
		v = e
		K = ad
		L = ah
		N = ae
		O = af
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, uint32(bd)))
	fo = bd + 4
	fp = base.B2i32(cl == -1)
	if cl == -1 {
		w = c
		t = d
		T = fp
		R = cl
		C = f
		S = fo
		u = e
		A = ad
		D = ah
		E = ae
		F = af
		goto c
	}
	fn = fp
	bw = cl
	bd = fo
	goto aX
a4:
	fq = 0
	k3 = m.G1
	if k3 == 2 {
		goto dX
	}
	cm = c
	dD = d
	fr = fq
dY:
	lb = m.G1
	if lb == 2 {
		goto dZ
	}
	dE = fq
d0:
	li = m.G1
	if li == 0 {
		goto d1
	}
	cn = dD
	be = fr
d2:
	ll = m.G1
	if ll == 0 {
		goto d3
	}
	co = cn
d4:
	lm = m.G1
	fs = 0
	if base.B2i32(lm == fs)|base.B2i32(dE == fs) != 0 {
		goto d5
	}
d6:
	lo = m.G1
	if lo == 0 {
		goto y
	}
	ft = co
d7:
	lp = m.G1
	if lp != 0 {
		goto d8
	}
	dG = be + 4
d9:
	lq = m.G1
	if base.B2i32(lq == 0)|base.B2i32(dE == 1) != 0 {
		goto ea
	}
y:
	ls = m.G1
	if ls == 0 {
		goto eb
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	lD = m.G1
	if lD == 1 {
		g = c
		h = d
		i = dB
		j = bx
		k = by
		l = e
		n = ad
		o = ah
		p = ae
		q = af
		r = 12
		goto a
	}
	cp = fx
	goto a5
dX:
	k4 = m.G2
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = k6 - 12
	k7 = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(k7)))
	k8 = *(*int32)(unsafe.Add(a, uint32(dC)))
	k9 = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	la = *(*int32)(unsafe.Add(a, uint32(dC)+8))
	cm = k8
	dD = k9
	fr = la
	goto dY
A:
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lv))) = fw
	lw = m.G2
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = ly + 4
	lz = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(lz)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = cm
	*(*int32)(unsafe.Add(a, uint32(dH)+4)) = fv
	*(*int32)(unsafe.Add(a, uint32(dH)+8)) = be
	lA = m.G2
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = lC + 12
	fx = 0
	goto z
dZ:
	lc = m.G2
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = le - 4
	lf = m.G2
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	dE = lh
	goto d0
d1:
	lj = m.G0
	bz = lj - 16
	m.G0 = bz
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = dF
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = dD
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = dF
	m.StepsLeft = b - 1
	lk = Fn9084(m)
	a = m.M
	b = m.StepsLeft
	cn = base.B2i32(lk == dF)
	be = bz
	goto d2
d3:
	if cn != 0 {
		ft = cn
		goto d7
	}
	co = be + 4
	goto d4
d5:
	m.StepsLeft = b - 1
	Fn4596(m, cm, 3755, co)
	a = m.M
	b = m.StepsLeft
	ln = m.G1
	if ln == 1 {
		fv = co
		fw = 0
		goto A
	}
	goto d6
d8:
	dG = ft
	goto d9
ea:
	m.StepsLeft = b - 1
	Fn4594(m, cm, 3755, dG)
	a = m.M
	b = m.StepsLeft
	fu = 1
	lr = m.G1
	if lr == fu {
		fv = dG
		fw = fu
		goto A
	}
	goto y
eb:
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(be)+4)))
	m.G0 = be + 16
	fx = lt
	goto z
a6:
	fy = base.B2i32(cp == 0)
	if cp == 0 {
		w = c
		t = d
		T = fy
		R = bx
		C = f
		S = by
		u = e
		A = ad
		D = ah
		E = ae
		F = af
		goto c
	}
	x = c
	y = d
	G = fy
	H = bx
	I = f
	J = by
	v = e
	K = ad
	L = ah
	N = ae
	O = af
	goto b
a8:
	lG = *(*int32)(unsafe.Add(a, uint32(c+12)))
	cq = lG
	goto a9
ba:
	m.StepsLeft = b - 1
	lI = Fn6663(m, cq, d)
	a = m.M
	b = m.StepsLeft
	lJ = m.G1
	if lJ == 1 {
		g = c
		h = d
		i = cq
		j = aH
		k = aI
		l = e
		n = aJ
		o = aK
		p = aL
		q = aM
		r = 13
		goto a
	}
	cr = lI
	goto bb
bc:
	if cr != 0 {
		x = c
		y = d
		G = cr
		H = aH
		I = f
		J = aI
		v = e
		K = aJ
		L = aK
		N = aL
		O = aM
		goto b
	}
	lL = *(*int32)(unsafe.Add(a, uint32(c+16)))
	cs = lL
	goto bd
be:
	m.StepsLeft = b - 1
	lN = Fn6663(m, cs, d)
	a = m.M
	b = m.StepsLeft
	lO = m.G1
	if lO == 1 {
		g = c
		h = d
		i = cs
		j = aH
		k = aI
		l = e
		n = aJ
		o = aK
		p = aL
		q = aM
		r = 14
		goto a
	}
	ct = lN
	goto bf
bg:
	fA = base.B2i32(ct == 0)
	if ct == 0 {
		w = c
		t = d
		T = fA
		R = aH
		C = f
		S = aI
		u = e
		A = aJ
		D = aK
		E = aL
		F = aM
		goto c
	}
	x = c
	y = d
	G = fA
	H = aH
	I = f
	J = aI
	v = e
	K = aJ
	L = aK
	N = aL
	O = aM
	goto b
bi:
	lR = *(*int32)(unsafe.Add(a, uint32(c+12)))
	cu = lR
	goto bj
bk:
	m.StepsLeft = b - 1
	lT = Fn6663(m, cu, d)
	a = m.M
	b = m.StepsLeft
	lU = m.G1
	if lU == 1 {
		g = c
		h = d
		i = cu
		j = aN
		k = aO
		l = e
		n = aP
		o = aQ
		p = aR
		q = aS
		r = 15
		goto a
	}
	cv = lT
	goto bl
bm:
	if cv != 0 {
		x = c
		y = d
		G = cv
		H = aN
		I = f
		J = aO
		v = e
		K = aP
		L = aQ
		N = aR
		O = aS
		goto b
	}
	lW = *(*int32)(unsafe.Add(a, uint32(c+16)))
	cw = lW
	goto bn
bo:
	m.StepsLeft = b - 1
	lY = Fn6663(m, cw, d)
	a = m.M
	b = m.StepsLeft
	lZ = m.G1
	if lZ == 1 {
		g = c
		h = d
		i = cw
		j = aN
		k = aO
		l = e
		n = aP
		o = aQ
		p = aR
		q = aS
		r = 16
		goto a
	}
	cx = lY
	goto bp
bq:
	fC = base.B2i32(cx == 0)
	if cx == 0 {
		w = c
		t = d
		T = fC
		R = aN
		C = f
		S = aO
		u = e
		A = aP
		D = aQ
		E = aR
		F = aS
		goto c
	}
	x = c
	y = d
	G = fC
	H = aN
	I = f
	J = aO
	v = e
	K = aP
	L = aQ
	N = aR
	O = aS
	goto b
bs:
	l4 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	cy = l4
	goto bt
bu:
	m.StepsLeft = b - 1
	l6 = Fn6663(m, cy, d)
	a = m.M
	b = m.StepsLeft
	l7 = m.G1
	if l7 == 1 {
		g = c
		h = d
		i = cy
		j = aT
		k = aU
		l = e
		n = aV
		o = aW
		p = aX
		q = aY
		r = 17
		goto a
	}
	cz = l6
	goto bv
bw:
	if cz != 0 {
		x = c
		y = d
		G = cz
		H = aT
		I = f
		J = aU
		v = e
		K = aV
		L = aW
		N = aX
		O = aY
		goto b
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	cA = l9
	goto bx
by:
	m.StepsLeft = b - 1
	mb = Fn6663(m, cA, d)
	a = m.M
	b = m.StepsLeft
	mc = m.G1
	if mc == 1 {
		g = c
		h = d
		i = cA
		j = aT
		k = aU
		l = e
		n = aV
		o = aW
		p = aX
		q = aY
		r = 18
		goto a
	}
	cB = mb
	goto bz
bA:
	fE = base.B2i32(cB == 0)
	if cB == 0 {
		w = c
		t = d
		T = fE
		R = aT
		C = f
		S = aU
		u = e
		A = aV
		D = aW
		E = aX
		F = aY
		goto c
	}
	x = c
	y = d
	G = fE
	H = aT
	I = f
	J = aU
	v = e
	K = aV
	L = aW
	N = aX
	O = aY
	goto b
bC:
	if bA&1040384 != 0 {
		goto ec
	}
	mf = *(*int32)(unsafe.Add(a, uint32(c+16)))
	mg = *(*int32)(unsafe.Add(a, uint32(c+20)))
	bB = mf
	dJ = mg
ed:
	fI = base.B2i32(bB <= 0)
	if bB <= 0 {
		w = c
		t = d
		T = fI
		R = bA
		C = f
		S = bB
		u = e
		A = dI
		D = dJ
		E = Y
		F = Z
		goto c
	}
	fJ = fI
	fK = 0
	fL = bB
	fM = dJ
	goto bD
ec:
	bB = int32(uint32(bA)>>13) & 127
	dJ = c + 16
	goto ed
bF:
	mi = *(*int32)(unsafe.Add(a, uint32(aD+ai)))
	cC = mi
	goto bG
bH:
	m.StepsLeft = b - 1
	mk = Fn6663(m, cC, d)
	a = m.M
	b = m.StepsLeft
	ml = m.G1
	if ml == 1 {
		g = c
		h = d
		i = cC
		j = aD
		k = aZ
		l = e
		n = bf
		o = ai
		p = Y
		q = Z
		r = 19
		goto a
	}
	dK = mk
	goto bI
bJ:
	cD = dK
	goto bK
bL:
	if cD != 0 {
		cN = cD
		d1 = aD
		d2 = aZ
		cO = bf
		cP = ai
		goto b5
	}
	fO = *(*int32)(unsafe.Add(a, uint32(d+16)))
	fP = base.B2i32(fO == 0)
	if fO == 0 {
		x = c
		y = d
		G = fP
		H = aD
		I = f
		J = aZ
		v = e
		K = bf
		L = ai
		N = Y
		O = Z
		goto b
	}
	dL = fP
	goto bM
bN:
	bC = 0
	mp = m.G1
	if mp == 2 {
		goto ee
	}
	bg = c
	fQ = bC
	dM = bC
	fR = bC
	dN = bC
ef:
	mz = m.G1
	if mz == 2 {
		goto eg
	}
	dO = bC
eh:
	mG = m.G1
	if mG == 0 {
		goto ei
	}
	cE = fQ
	bh = fR
ej:
	mJ = m.G1
	fT = 0
	if base.B2i32(mJ == fT)|base.B2i32(dO == fT) != 0 {
		goto ek
	}
	bE = dM
el:
	mM = m.G1
	if mM == 0 {
		goto em
	}
	dQ = cE
	dR = dN
en:
	mP = m.G1
	if mP == 0 {
		goto eo
	}
	cF = bE
ep:
	mS = m.G1
	if base.B2i32(mS == 0)|base.B2i32(dO == 1) != 0 {
		goto eq
	}
er:
	mU = m.G1
	if mU == 0 {
		goto es
	}
	fY = cF
et:
	mV = m.G1
	if mV == 0 {
		goto eu
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	m5 = m.G1
	if m5 == 1 {
		g = c
		h = d
		i = dL
		j = aD
		k = aZ
		l = e
		n = bf
		o = ai
		p = Y
		q = Z
		r = 20
		goto a
	}
	bG = f3
	goto bO
ee:
	mq = m.G2
	mr = m.G2
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	*(*int32)(unsafe.Add(a, uint32(mq))) = ms - 20
	mt = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(mt)))
	mu = *(*int32)(unsafe.Add(a, uint32(bD)))
	mv = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	mw = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	mx = *(*int32)(unsafe.Add(a, uint32(bD)+16))
	my = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	bg = mu
	fQ = mv
	dM = my
	fR = mw
	dN = mx
	goto ef
C:
	mW = m.G2
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	*(*int32)(unsafe.Add(a, uint32(mX))) = f2
	mY = m.G2
	mZ = m.G2
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	*(*int32)(unsafe.Add(a, uint32(mY))) = m0 + 4
	m1 = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(m1)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bg
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = fZ
	*(*int32)(unsafe.Add(a, uint32(bF)+8)) = f0
	*(*int32)(unsafe.Add(a, uint32(bF)+12)) = bh
	*(*int32)(unsafe.Add(a, uint32(bF)+16)) = f1
	m2 = m.G2
	m3 = m.G2
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	*(*int32)(unsafe.Add(a, uint32(m2))) = m4 + 20
	f3 = 0
	goto B
eg:
	mA = m.G2
	mB = m.G2
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	*(*int32)(unsafe.Add(a, uint32(mA))) = mC - 4
	mD = m.G2
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	dO = mF
	goto eh
ei:
	mH = m.G0
	fS = mH - 16
	m.G0 = fS
	m.StepsLeft = b - 1
	mI = Fn6057(m, bg)
	a = m.M
	b = m.StepsLeft
	cE = mI
	bh = fS
	goto ej
ek:
	m.StepsLeft = b - 1
	mK = Fn7872(m, cE)
	a = m.M
	b = m.StepsLeft
	mL = m.G1
	if mL == 1 {
		fZ = cE
		f0 = dM
		f1 = dN
		f2 = 0
		goto C
	}
	bE = mK
	goto el
em:
	fU = *(*int32)(unsafe.Add(a, uint32(bg)))
	if fU&1040384 != 0 {
		goto ev
	}
	mN = *(*int32)(unsafe.Add(a, uint32(bg+16)))
	fV = mN
ew:
	fW = *(*int32)(unsafe.Add(a, uint32(bE)))
	if fW&8192 != 0 {
		goto ex
	}
	mO = *(*int32)(unsafe.Add(a, uint32(bE+12)))
	dP = mO
ey:
	dQ = dP
	dR = base.B2i32(fV == dP)
	goto en
ev:
	fV = int32(uint32(fU)>>13) & 127
	goto ew
ex:
	dP = int32(uint32(fW)>>15) & 127
	goto ey
eo:
	if dR != 0 {
		fY = bE
		goto et
	}
	mQ = *(*int32)(unsafe.Add(a, _consts[33]))
	m.StepsLeft = b - 1
	mR = Fn7875(m, bg)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = mR
	*(*int32)(unsafe.Add(a, uint32(bh))) = dQ
	cF = mQ
	goto ep
eq:
	m.StepsLeft = b - 1
	Fn3993(m, cF, 16965048, bh)
	a = m.M
	b = m.StepsLeft
	fX = 1
	mT = m.G1
	if mT == fX {
		fZ = dQ
		f0 = cF
		f1 = dR
		f2 = fX
		goto C
	}
	goto er
es:
	base.Wasm_trap_unreachable()
	for {
	}
eu:
	m.G0 = bh + 16
	f3 = fY
	goto B
bP:
	m7 = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+1)))
	if m7&32 != 0 {
		goto ez
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(bG+20)))
	f4 = m8
eA:
	m9 = *(*int32)(unsafe.Add(a, uint32(f4+aD)))
	f5 = d + 16
	na = *(*int32)(unsafe.Add(a, uint32(f5)))
	cG = m9
	ao = na
	bH = f5
	goto bQ
ez:
	f4 = bG + 12
	goto eA
bR:
	m.StepsLeft = b - 1
	nc = Fn6653(m, cG, ao)
	a = m.M
	b = m.StepsLeft
	nd = m.G1
	if nd == 1 {
		g = c
		h = d
		i = cG
		j = ao
		k = aZ
		l = e
		n = bH
		o = ai
		p = Y
		q = Z
		r = 21
		goto a
	}
	a0 = nc
	goto bS
bT:
	nf = *(*int32)(unsafe.Add(a, uint32(bH)))
	cH = nf
	goto bU
bV:
	f6 = 0
	nh = m.G1
	if nh == 2 {
		goto eB
	}
	a1 = c
	a2 = cH
	f7 = f6
eC:
	np = m.G1
	if np == 2 {
		goto eD
	}
	cI = f6
eE:
	nw = m.G1
	if nw == 0 {
		goto eF
	}
	cJ = a1
	dT = f7
eG:
	ny = m.G1
	f9 = 0
	if base.B2i32(ny == f9)|base.B2i32(cI == f9) != 0 {
		goto eH
	}
	aa = cJ
eI:
	nB = m.G1
	if nB == 0 {
		goto eJ
	}
	cK = dT
eK:
	nG = m.G1
	if nG == 0 {
		goto eL
	}
	dU = a2
eM:
	nJ = m.G1
	if base.B2i32(nJ == 0)|base.B2i32(cI == 1) != 0 {
		goto eN
	}
	dV = dU
eO:
	nM = m.G1
	if dV != 0 {
		goto eP
	}
	gf = 1
eQ:
	if gf == 0 {
		cL = aa
		goto g
	}
	gg = dV
eR:
	nN = m.G1
	if base.B2i32(nN == 0)|base.B2i32(cI == 2) != 0 {
		goto eS
	}
	gh = aa
eT:
	cL = gh
g:
	nQ = m.G1
	if nQ == 0 {
		goto eU
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	n0 = m.G1
	if n0 == 1 {
		g = c
		h = d
		i = cH
		j = ao
		k = a0
		l = e
		n = bH
		o = ai
		p = Y
		q = Z
		r = 22
		goto a
	}
	bj = gi
	goto bW
eB:
	ni = m.G2
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(ni))) = nk - 12
	nl = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(nl)))
	nm = *(*int32)(unsafe.Add(a, uint32(dS)))
	nn = *(*int32)(unsafe.Add(a, uint32(dS)+8))
	no = *(*int32)(unsafe.Add(a, uint32(dS)+4))
	a1 = nm
	a2 = no
	f7 = nn
	goto eC
h:
	nR = m.G2
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	*(*int32)(unsafe.Add(a, uint32(nS))) = dZ
	nT = m.G2
	nU = m.G2
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	*(*int32)(unsafe.Add(a, uint32(nT))) = nV + 4
	nW = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(nW)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = dW
	*(*int32)(unsafe.Add(a, uint32(d0)+4)) = dX
	*(*int32)(unsafe.Add(a, uint32(d0)+8)) = dY
	nX = m.G2
	nY = m.G2
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	*(*int32)(unsafe.Add(a, uint32(nX))) = nZ + 12
	gi = 0
	goto D
eD:
	nq = m.G2
	nr = m.G2
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	*(*int32)(unsafe.Add(a, uint32(nq))) = ns - 4
	nt = m.G2
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	cI = nv
	goto eE
eF:
	if a1 == 0 {
		goto E
	}
	if a1&3 != 0 {
		goto E
	}
	bi = a1 + 4
f:
	nx = *(*int32)(unsafe.Add(a, uint32(bi)))
	cJ = nx
	dT = bi
	goto eG
E:
	switch a1 {
	case 0:
		bi = 18725124
		goto f
	default:
	case 2:
		goto eV
	case 6:
		goto eW
	}
	if a1&1 != 0 {
		goto eX
	}
	f8 = 18726620
eY:
	bi = f8
	goto f
eW:
	bi = 18725120
	goto f
eV:
	bi = 18725116
	goto f
eX:
	f8 = 18725052
	goto eY
eH:
	m.StepsLeft = b - 1
	nz = Fn8438(m, cJ)
	a = m.M
	b = m.StepsLeft
	nA = m.G1
	if nA == 1 {
		dW = cJ
		dX = a2
		dY = dT
		dZ = 0
		goto h
	}
	aa = nz
	goto eI
eJ:
	ga = aa + 16
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+1)))
	if nC&32 != 0 {
		goto eZ
	}
	gb = ga
e0:
	nE = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	m.StepsLeft = b - 1
	nF = Fn9830(m, gb, 0, nE)
	a = m.M
	b = m.StepsLeft
	cK = nF
	goto eK
eZ:
	nD = *(*int32)(unsafe.Add(a, uint32(ga)))
	gb = nD
	goto e0
eL:
	if cK != 0 {
		gg = a2
		goto eR
	}
	m.StepsLeft = b - 1
	nH = Fn9084(m)
	a = m.M
	b = m.StepsLeft
	if nH == 0 {
		goto e1
	}
	gd = a2
e2:
	dU = gd
	goto eM
e1:
	if a2 == 0 {
		cL = aa
		goto g
	}
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(a2+17))))
	nI = base.B2i32(gc != 1)
	if gc != 1 {
		cL = aa
		goto g
	}
	gd = nI
	goto e2
eN:
	m.StepsLeft = b - 1
	nK = Fn7542(m, aa)
	a = m.M
	b = m.StepsLeft
	ge = 1
	nL = m.G1
	if nL == ge {
		dW = aa
		dX = dU
		dY = cK
		dZ = ge
		goto h
	}
	dV = nK
	goto eO
eP:
	gf = nM
	goto eQ
eS:
	m.StepsLeft = b - 1
	nO = Fn7659(m, aa)
	a = m.M
	b = m.StepsLeft
	nP = m.G1
	if nP == 1 {
		dW = aa
		dX = gg
		dY = cK
		dZ = 2
		goto h
	}
	gh = nO
	goto eT
eU:
	gi = cL
	goto D
bX:
	n2 = *(*int32)(unsafe.Add(a, _consts[34]))
	cM = n2
	goto bY
bZ:
	m.StepsLeft = b - 1
	n4 = Fn6075(m, c, cM)
	a = m.M
	b = m.StepsLeft
	n5 = m.G1
	if n5 == 1 {
		g = c
		h = d
		i = cM
		j = ao
		k = a0
		l = e
		n = bj
		o = ai
		p = Y
		q = Z
		r = 23
		goto a
	}
	bI = n4
	goto b0
b1:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bj
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = a0
	if bI != 0 {
		goto e3
	}
	gj = 17013876
e4:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = gj
	bJ = e + 16
	goto b2
e3:
	gj = 16960936
	goto e4
b3:
	m.StepsLeft = b - 1
	Fn6657(m, ao, 16819668, bJ)
	a = m.M
	b = m.StepsLeft
	n8 = m.G1
	if n8 == 1 {
		g = c
		h = d
		i = bJ
		j = ao
		k = a0
		l = e
		n = bj
		o = bI
		p = Y
		q = Z
		r = 24
		goto a
	}
	goto b4
b6:
	gk = d1 + 4
	d3 = d2 - 1
	if d3 != 0 {
		fN = cN
		aD = gk
		aZ = d3
		bf = cO
		ai = cP
		goto bE
	}
	d4 = gk
	d5 = d3
	goto b7
b9:
	od = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	cR = od
	goto ca
cb:
	m.StepsLeft = b - 1
	of = Fn6663(m, cR, ac)
	a = m.M
	b = m.StepsLeft
	og = m.G1
	if og == 1 {
		g = ab
		h = ac
		i = cR
		j = ap
		k = ar
		l = U
		n = cQ
		o = as
		p = at
		q = au
		r = 25
		goto a
	}
	d6 = of
	goto cc
cd:
	cS = d6
	goto ce
cf:
	if cS != 0 {
		gn = cS
		cT = cQ
		goto cn
	}
	oj = *(*int32)(unsafe.Add(a, uint32(ac+16)))
	ok = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+1)))
	a3 = base.B2i32(ok&64 == 0)
	aE = oj
	goto cg
ch:
	gm = ol
	goto ci
cj:
	om = m.G1
	if base.B2i32(om == 0)|base.B2i32(aq == 26) != 0 {
		goto e5
	}
e6:
	oo = m.G1
	if oo == 0 {
		x = ab
		y = ac
		G = a3
		H = ap
		I = aq
		J = ar
		v = U
		K = aE
		L = as
		N = at
		O = au
		goto b
	}
	goto ck
e5:
	m.StepsLeft = b - 1
	Fn6657(m, aE, 16907354, 0)
	a = m.M
	b = m.StepsLeft
	on = m.G1
	if on == 1 {
		g = ab
		h = ac
		i = a3
		j = ap
		k = ar
		l = U
		n = aE
		o = as
		p = at
		q = au
		r = 26
		goto a
	}
	goto e6
cl:
	m.StepsLeft = b - 1
	Fn6657(m, aE, 16867326, 0)
	a = m.M
	b = m.StepsLeft
	oq = m.G1
	if oq == 1 {
		g = ab
		h = ac
		i = a3
		j = ap
		k = ar
		l = U
		n = aE
		o = as
		p = at
		q = au
		r = 27
		goto a
	}
	goto cm
co:
	gp = 0
	*(*int32)(unsafe.Add(a, uint32(U)+44)) = gp
	*(*int32)(unsafe.Add(a, uint32(U)+40)) = ac
	*(*int32)(unsafe.Add(a, uint32(U)+36)) = gp
	cU = U + 36
	goto cp
cq:
	m.StepsLeft = b - 1
	Fn4734(m, ab, 3723, cU)
	a = m.M
	b = m.StepsLeft
	ou = m.G1
	if ou == 1 {
		g = ab
		h = ac
		i = cU
		j = ap
		k = ar
		l = U
		n = cT
		o = as
		p = at
		q = au
		r = 28
		goto a
	}
	goto cr
cs:
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(U)+36)))
	if d7 != 0 {
		x = ab
		y = ac
		G = d7
		H = ap
		I = aq
		J = ar
		v = U
		K = cT
		L = as
		N = at
		O = au
		goto b
	}
	gq = d7
	goto ct
cu:
	ox = int32(*(*uint8)(unsafe.Add(a, uint32(t+28))))
	cV = base.B2i32(ox != 1)
	goto cv
cw:
	if cV != 0 {
		eb = cV
		cW = R
		cX = S
		goto k
	}
	gr = t + 24
	oz = *(*int32)(unsafe.Add(a, uint32(gr)))
	oA = int32(*(*uint8)(unsafe.Add(a, uint32(t+29))))
	bK = base.B2i32(oA != 1)
	bk = oz
	bL = gr
	goto cx
cy:
	gs = oB
	goto cz
cA:
	oC = m.G1
	if base.B2i32(oC == 0)|base.B2i32(C == 29) != 0 {
		goto e7
	}
	gt = bK
e8:
	oF = m.G1
	if oF == 0 {
		goto e9
	}
	ea = gt
	goto cB
e7:
	m.StepsLeft = b - 1
	oD = Fn3077(m, bk, 2)
	a = m.M
	b = m.StepsLeft
	oE = m.G1
	if oE == 1 {
		g = w
		h = t
		i = bK
		j = bk
		k = bL
		l = u
		n = A
		o = D
		p = E
		q = F
		r = 29
		goto a
	}
	gt = oD
	goto e8
e9:
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(u)+36)) = bM
	gu = *(*int32)(unsafe.Add(a, uint32(bM)))
	if gu&8192 != 0 {
		goto fa
	}
	oG = *(*int32)(unsafe.Add(a, uint32(bM+12)))
	oH = *(*int32)(unsafe.Add(a, uint32(bM+20)))
	d8 = oG
	d9 = oH
fb:
	*(*int32)(unsafe.Add(a, uint32(d9+d8<<2-4))) = w
	gv = u + 36
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = gv
	oI = *(*int32)(unsafe.Add(a, uint32(gv)))
	eb = oI
	cW = d9
	cX = d8
	goto k
fa:
	d8 = int32(uint32(gu)>>15) & 127
	d9 = bM + 12
	goto fb
cC:
	m.StepsLeft = b - 1
	oK = Fn3077(m, bk, w)
	a = m.M
	b = m.StepsLeft
	oL = m.G1
	if oL == 1 {
		g = w
		h = t
		i = ea
		j = bk
		k = bL
		l = u
		n = A
		o = D
		p = E
		q = F
		r = 30
		goto a
	}
	gw = oK
	goto cD
cE:
	oN = *(*int32)(unsafe.Add(a, uint32(t+4)))
	cY = oN
	goto cF
cG:
	m.StepsLeft = b - 1
	oP = m.T0[cY].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	b = m.StepsLeft
	oQ = m.G1
	if oQ == 1 {
		g = w
		h = t
		i = cY
		j = cW
		k = cX
		l = u
		n = A
		o = D
		p = E
		q = F
		r = 31
		goto a
	}
	ec = oP
	goto cH
cI:
	ed = 1
	gx = *(*int32)(unsafe.Add(a, uint32(y+16)))
	if gx == 0 {
		av = v
		aw = ed
		goto d
	}
	gy = *(*int32)(unsafe.Add(a, uint32(gx+12)))
	if gy == 0 {
		av = v
		aw = ed
		goto d
	}
	ee = gy
	cZ = ed
	goto cJ
cK:
	m.StepsLeft = b - 1
	oU = Fn7464(m, ee, x, 0)
	a = m.M
	b = m.StepsLeft
	oV = m.G1
	if oV == 1 {
		g = x
		h = y
		i = G
		j = ee
		k = J
		l = v
		n = cZ
		o = L
		p = N
		q = O
		r = 32
		goto a
	}
	gz = oU
	goto cL
cM:
	if gz == 0 {
		av = v
		aw = cZ
		goto d
	}
	gA = 16
	oX = *(*int32)(unsafe.Add(a, uint32(y+gA)))
	gB = 1
	*(*uint8)(unsafe.Add(a, uint32(oX+gA))) = uint8(gB)
	gC = gB
	goto cN
cO:
	m.G0 = av + 48
	m.StepsLeft = b
	return aw
}
func Fn7086(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, fr, fs, ft, fu, fv, u, fw, fx, fy, fz, fA, fB, fC, fD, fE int32
	var fF, fG, fH, q, e, cK, cL, X, E, z, h, V, F, A, B, fI int32
	var fJ, fK, fL, fM, fN, fO, C, fP, fQ, v, r, fR, cM, aM, bg, cN int32
	var bT, fS, fT, bh, fU, cO, fV, fW, aN, fX, cP, bU, bV, bW, bX, bY int32
	var bZ, b0, cQ, fY, cR, cS, cT, cU, fZ, cV, al, b1, aO, cW, bi, f0 int32
	var f1, bj, f2, f3, cX, f4, aP, f5, bk, b2, bl, aQ, cY, cZ, c0, c1 int32
	var c2, b3, c3, c4, b4, f6, c5, s, c6, c7, b5, c8, f7, c9, bm, aR int32
	var f8, b6, da, b7, f9, db, dc, b8, dd, ga, aS, aT, bn, aU, Y, gb int32
	var de, gc, gd, ge, df, gf, dg, gg, dh, di, dj, bo, am, gh, dk, bp int32
	var b9, ca, aV, gi, dl, dm, bq, br, dn, bs, Z, ad, ae, do, an, gj int32
	var dp, gk, bt, aW, gl, dq, gm, gn, gp, dr, G, gq, ds, dt, du, dv int32
	var bu, dw, cb, dx, ao, ap, dy, dz, dA, dB, bv, gr, cc, cd, ce, cf int32
	var bw, bx, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, D, aX, dM, dN int32
	var W, dO, dP, gs, aY, dQ, dR, dS, cg, aZ, dT, dU, dV, dW, dX, dY int32
	var dZ, d0, d1, d2, d3, gt, ch, ci, cj, d4, d5, d6, d7, d8, d9, ea int32
	var eb, ec, ed, ee, ef, eg, eh, ei, gu, aq, by, ej, ek, ck, ar, cl int32
	var as, cm, cn, co, cp, gv, el, gw, at, bz, gx, gy, gz, gA, af, gB int32
	var em, en, eo, aa, ep, eq, gC, bA, bB, er, es, t, o, ag, et, eu int32
	var cq, au, w, av, aw, ax, ay, gD, ev, a0, bC, gE, ew, gF, cr, a1 int32
	var gG, gH, gI, gJ, bD, gK, gL, ex, az, p, gM, gN, a2, aA, gO, gP int32
	var ey, cs, a3, ez, ct, eA, gQ, eB, bE, eC, gR, gS, bF, a4, bG, gT int32
	var gU, gV, ab, gW, bH, gX, a5, bI, gY, gZ, g0, aB, g1, g2, g3, eD int32
	var eE, eF, eG, g4, cu, cv, cw, cx, cy, g5, bJ, aC, cz, eH, eI, eJ int32
	var g6, cA, g7, eK, g8, a6, a7, cB, a8, g9, ha, hb, cC, hc, d, bK int32
	var eL, eM, eN, eO, eP, ah, eQ, eR, eS, eT, hd, he, eU, hf, hg, bL int32
	var aD, cD, a9, hh, hi, hj, f, hk, hl, hm, hn, ho, hp, eV, hq, ai int32
	var bM, hr, eW, eX, bN, hs, ht, eY, hu, aE, hv, hw, eZ, hx, e0, i int32
	var j, g, k, l, n, hy, aF, aG, aj, ba, bO, aH, hz, hA, e1, e2 int32
	var bb, aI, bc, bd, be, hB, e3, e4, e5, e6, e7, hC, bf, cE, e8, e9 int32
	var fa, hD, cF, hE, hF, fb, hG, fc, bP, fd, fe, ff, fg, hH, fh, hI int32
	var hJ, cG, bQ, bR, hK, hL, hM, hN, fi, aJ, hO, bS, cH, cI, cJ, hP int32
	var fj, fk, ac, ak, aK, aL, hQ, fl, fm, fn, fo, fp, c, hR, fq, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, hS, hT, hU, hV int32
	var hW, hX, x, hY, hZ, h0 int32
	y = 0
	fr = m.G1
	if fr == 2 {
		goto m
	}
	q = l0
	e = l1
	cK = y
	cL = y
	X = y
	E = y
	z = y
	h = y
	V = y
	F = y
	A = y
	B = y
n:
	fI = m.G1
	if fI == 2 {
		goto o
	}
	C = y
p:
	fP = m.G1
	if fP == 0 {
		goto q
	}
	v = cK
	r = cL
r:
	fR = m.G1
	if fR == 0 {
		goto s
	}
	cM = v
t:
	aM = q
	bg = cM
	cN = r
	bT = X
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fS = m.G1
	if fS == 0 {
		goto v
	}
	bh = cN
w:
	fU = m.G1
	cO = 0
	if base.B2i32(fU == cO)|base.B2i32(C == cO) != 0 {
		goto x
	}
	aN = bh
y:
	fX = m.G1
	if fX == 0 {
		goto z
	}
	bY = aM
	bZ = bg
	b0 = aN
	cQ = bT
A:
	fY = m.G1
	if fY == 0 {
		i = bY
		j = e
		g = bZ
		k = b0
		l = E
		n = h
		goto b
	}
	cR = bY
	cS = bZ
	cT = b0
	cU = cQ
B:
	fZ = m.G1
	if fZ != 0 {
		goto C
	}
	cV = 0
D:
	al = cR
	b1 = cS
	aO = cV
	cW = cU
	bi = E
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f0 = m.G1
	if f0 == 0 {
		goto F
	}
	bj = cW
G:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(C == 1) != 0 {
		goto H
	}
	aP = b1
I:
	f5 = m.G1
	if f5 == 0 {
		goto J
	}
	c2 = al
	b3 = aP
	c3 = aO
	c4 = bj
	b4 = bi
K:
	f6 = m.G1
	if f6 == 0 {
		goto L
	}
	s = c2
	c6 = b3
	c7 = c3
	b5 = c4
	c8 = b4
M:
	f7 = m.G1
	if f7 == 0 {
		goto N
	}
	bm = c7
	aR = c8
O:
	f8 = m.G1
	if f8 == 0 {
		goto P
	}
	aS = e
	aT = c6
	bn = bm
	aU = b5
	Y = V
Q:
	gb = m.G1
	if aS != 0 {
		goto R
	}
	de = 1
S:
	if de != 0 {
		goto T
	}
	dj = aS
	bo = aT
	am = bn
U:
	gh = m.G1
	if gh == 0 {
		goto V
	}
	bp = dj
	b9 = aR
	ca = h
	aV = F
W:
	gi = m.G1
	if gi == 0 {
		goto X
	}
	dl = aU
	dm = ca
	bq = A
	br = B
Y:
	dn = bp
	bs = bo
	Z = am
	ad = dl
	ae = b9
	do = z
	an = dm
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gj = m.G1
	if gj == 0 {
		goto aa
	}
	bt = dn
	aW = do
ab:
	gl = m.G1
	if aW != 0 {
		goto ac
	}
	dq = 1
ad:
	if dq != 0 {
		goto ae
	}
	G = bt
af:
	gq = m.G1
	if gq == 0 {
		goto ag
	}
	dD = G
	dE = bs
	dF = Z
	dG = ad
	dH = ae
	dI = aW
	dJ = an
ah:
	dK = dD
	dL = dE
	D = dF
	aX = dG
	dM = dH
	dN = dI
	W = dJ
	dO = bq
	dP = br
ai:
	gs = m.G1
	if gs == 0 {
		goto aj
	}
	aZ = s
	dT = dK
	dU = dL
	dV = D
	dW = aX
	dX = dM
	dY = dN
	dZ = W
	d0 = Y
	d1 = aV
	d2 = dO
	d3 = dP
ak:
	gt = m.G1
	if gt == 0 {
		goto al
	}
	d7 = aZ
	d8 = dT
	d9 = dU
	ea = dV
	eb = dW
	ec = dX
	ed = dY
	ee = dZ
	ef = d0
	eg = d1
	eh = d2
	ei = d3
am:
	gu = m.G1
	if gu == 0 {
		goto an
	}
	aq = d7
	by = d8
	ej = d9
	ek = ea
	ck = eb
	ar = ec
	cl = ed
	as = ee
	cm = ef
	cn = eg
	co = eh
	cp = ei
ao:
	gv = m.G1
	if gv == 0 {
		goto ap
	}
	at = ej
	bz = ek
aq:
	gx = m.G1
	if gx|at == 0 {
		goto ar
	}
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(C == 4) != 0 {
		goto as
	}
	af = at
at:
	gB = m.G1
	if gB == 0 {
		goto au
	}
	en = by
	eo = bz
av:
	aa = en
	ep = af
	eq = eo
aw:
	gC = m.G1
	if gC == 0 {
		goto ax
	}
	t = aq
	o = aa
	ag = ep
	et = eq
	eu = ck
	cq = ar
	au = cl
	w = as
	av = cm
	aw = cn
	ax = co
	ay = cp
ay:
	gD = m.G1
	if gD == 0 {
		goto az
	}
	a0 = et
	bC = eu
aA:
	gE = m.G1
	if gE == 0 {
		goto aB
	}
	cr = bC
	a1 = cq
aC:
	gG = m.G1
	if gG|a1 == 0 {
		goto aD
	}
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(C == 5) != 0 {
		goto aE
	}
	bD = a1
aF:
	gK = m.G1
	if gK == 0 {
		goto aG
	}
	ex = a0
aH:
	az = ex
	p = bD
aI:
	gM = m.G1
	if gM == 0 {
		goto aJ
	}
	a2 = az
	aA = cr
aK:
	gO = m.G1
	if gO == 0 {
		goto aL
	}
	bF = t
	a4 = ag
	bG = a2
aM:
	gT = m.G1
	if base.B2i32(gT == 0)|base.B2i32(C == 6) != 0 {
		goto aN
	}
	ab = bG
aO:
	gW = m.G1
	if gW == 0 {
		goto aP
	}
	a5 = bF
	bI = aA
aQ:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(C == 7) != 0 {
		goto aR
	}
	aB = a4
aS:
	g1 = m.G1
	if g1 == 0 {
		goto aT
	}
	eD = a5
	eE = aB
	eF = ab
	eG = bI
aU:
	g4 = m.G1
	if g4 == 0 {
		c = p + 7
		goto a
	}
	cu = eD
	cv = o
	cw = eE
	cx = eF
	cy = eG
i:
	g5 = m.G1
	if g5 == 0 {
		c = p + 17
		goto a
	}
	bJ = cu
	aC = cv
	cz = cw
	eH = cx
	eI = cy
	eJ = p
aV:
	g6 = m.G1
	if g6 == 0 {
		goto aW
	}
	a6 = bJ
	a7 = eH
	cB = eI
	a8 = eJ
aX:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(C == 8) != 0 {
		goto aY
	}
	cC = cz
aZ:
	hc = m.G1
	if hc == 0 {
		goto a0
	}
	d = a6
	bK = aC
	eL = cC
	eM = a7
	eN = cB
	eO = a8
	eP = au
	ah = w
	eQ = av
	eR = aw
	eS = ax
	eT = ay
a1:
	hd = m.G1
	if hd == 0 {
		goto a2
	}
	bL = eL
	aD = eM
	cD = eN
	a9 = eO
a3:
	hh = m.G1
	if base.B2i32(hh == 0)|base.B2i32(C == 9) != 0 {
		goto a4
	}
	f = bL
a5:
	hk = m.G1
	if hk == 0 {
		goto a6
	}
	i = d
	j = bK
	g = f
	k = aD
	l = a9
	n = ah
b:
	hy = m.G1
	if hy == 0 {
		goto a7
	}
	aF = i
	aG = j
	aj = g
	ba = k
	bO = l
	aH = n
j:
	hz = m.G1
	if hz == 0 {
		goto a8
	}
	bb = aF
	aI = aG
	bc = aj
	bd = ba
	be = aH
f:
	hB = m.G1
	if hB == 0 {
		c = aI + 10
		goto a
	}
	e3 = bb
	e4 = aI
	e5 = bc
	e6 = bd
	e7 = be
a9:
	hC = m.G1
	if hC == 0 {
		goto ba
	}
	bf = e3
	cE = e4
	e8 = e5
	e9 = e6
	fa = e7
bb:
	hD = m.G1
	if hD == 0 {
		goto bc
	}
	bP = bf
	fd = cE
	fe = e8
	ff = e9
	fg = fa
bd:
	hH = m.G1
	if hH == 0 {
		goto be
	}
	bS = bP
	cH = fe
	cI = ff
	cJ = fg
k:
	hP = m.G1
	if hP == 0 {
		goto bf
	}
	fk = cH
bg:
	ac = bS
	ak = fk
	aK = cI
	aL = cJ
d:
	hQ = m.G1
	if hQ != 0 {
		goto bh
	}
	fl = ak + 4
	if uint32(ac-11) < 3 {
		goto bi
	}
	fm = ak
bj:
	fn = 7
	if ac&fn == fn {
		goto bk
	}
	fo = fm
bl:
	fp = aK + aL + fo
bm:
	c = fp
a:
	hR = m.G1
	if hR == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 48
	fv = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(fv)))
	fw = *(*int32)(unsafe.Add(a, uint32(u)))
	fx = *(*int32)(unsafe.Add(a, uint32(u)+8))
	fy = *(*int32)(unsafe.Add(a, uint32(u)+12))
	fz = *(*int32)(unsafe.Add(a, uint32(u)+16))
	fA = *(*int32)(unsafe.Add(a, uint32(u)+20))
	fB = *(*int32)(unsafe.Add(a, uint32(u)+24))
	fC = *(*int32)(unsafe.Add(a, uint32(u)+28))
	fD = *(*int32)(unsafe.Add(a, uint32(u)+32))
	fE = *(*int32)(unsafe.Add(a, uint32(u)+36))
	fF = *(*int32)(unsafe.Add(a, uint32(u)+40))
	fG = *(*int32)(unsafe.Add(a, uint32(u)+44))
	fH = *(*int32)(unsafe.Add(a, uint32(u)+4))
	q = fw
	e = fH
	cK = fx
	cL = fy
	X = fz
	E = fA
	z = fB
	h = fC
	V = fD
	F = fE
	A = fF
	B = fG
	goto n
c:
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = U
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW + 4
	hX = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(x))) = H
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = P
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = Q
	*(*int32)(unsafe.Add(a, uint32(x)+36)) = R
	*(*int32)(unsafe.Add(a, uint32(x)+40)) = S
	*(*int32)(unsafe.Add(a, uint32(x)+44)) = T
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 + 48
	m.StepsLeft = b
	return 0
o:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 4
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	C = fO
	goto p
q:
	fQ = *(*int32)(unsafe.Add(a, uint32(q)))
	v = -6
	r = fQ
	goto r
s:
	switch r {
	case 0:
		s = q
		c6 = v
		c7 = r
		b5 = X
		c8 = E
		goto M
	case 1:
		bP = q
		fd = e
		fe = v
		ff = r
		fg = h
		goto bd
	case 2, 3:
		d7 = q
		d8 = e
		d9 = v
		ea = r
		eb = X
		ec = E
		ed = z
		ee = h
		ef = V
		eg = F
		eh = A
		ei = B
		goto am
	case 4:
		bf = q
		cE = e
		e8 = v
		e9 = r
		fa = h
		goto bb
	case 5:
		d = q
		bK = e
		eL = v
		eM = r
		eN = X
		eO = E
		eP = z
		ah = h
		eQ = V
		eR = F
		eS = A
		eT = B
		goto a1
	case 6:
		t = q
		o = e
		ag = v
		et = r
		eu = X
		cq = E
		au = z
		w = h
		av = V
		aw = F
		ax = A
		ay = B
		goto ay
	case 7:
		aq = q
		by = e
		ej = v
		ek = r
		ck = X
		ar = E
		cl = z
		as = h
		cm = V
		cn = F
		co = A
		cp = B
		goto ao
	case 8:
	case 9:
		cR = q
		cS = v
		cT = r
		cU = X
		goto B
	case 10:
		e3 = q
		e4 = e
		e5 = v
		e6 = r
		e7 = h
		goto a9
	default:
		i = q
		j = e
		g = v
		k = r
		l = E
		n = h
		goto b
	}
	cM = 0
	goto t
v:
	fT = *(*int32)(unsafe.Add(a, uint32(aM+4)))
	bh = fT
	goto w
x:
	m.StepsLeft = b - 1
	fV = Fn7086(m, bh, e)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		H = aM
		I = e
		J = bg
		K = bh
		L = bT
		N = E
		O = z
		P = h
		Q = V
		R = F
		S = A
		T = B
		U = 0
		goto c
	}
	aN = fV
	goto y
z:
	cP = 0
	bU = base.B2i32(cP <= aN)
	if bU == cP {
		goto bo
	}
	bV = bg + aN
	bW = base.B2i32(bV <= 536870911)
	if bW == 0 {
		goto bp
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aM+8)))
	if bX != 0 {
		aM = bX
		bg = bV
		cN = bW
		bT = bU
		goto u
	}
	bY = bX
	bZ = bV
	b0 = bW
	cQ = bU
	goto A
bo:
	m.StepsLeft = b
	return aN
bp:
	m.StepsLeft = b
	return -226
C:
	cV = cT
	goto D
F:
	f1 = *(*int32)(unsafe.Add(a, uint32(al+4)))
	bj = f1
	goto G
H:
	m.StepsLeft = b - 1
	f3 = Fn7086(m, bj, e)
	a = m.M
	b = m.StepsLeft
	cX = 1
	f4 = m.G1
	if f4 == cX {
		H = al
		I = e
		J = b1
		K = aO
		L = bj
		N = bi
		O = z
		P = h
		Q = V
		R = F
		S = A
		T = B
		U = cX
		goto c
	}
	aP = f3
	goto I
J:
	if aP < 0 {
		i = al
		j = e
		g = aP
		k = aO
		l = bi
		n = h
		goto b
	}
	bk = aP + aO
	b2 = bk + 10
	bl = *(*int32)(unsafe.Add(a, uint32(al+8)))
	if bl != 0 {
		goto bq
	}
	aQ = bk
br:
	cY = 0
	cZ = base.B2i32(bl == cY)
	if cZ == cY {
		goto bs
	}
	c1 = cZ
bt:
	c2 = bl
	b3 = bk
	c3 = b2
	c4 = c1
	b4 = aQ
	goto K
bq:
	aQ = b2
	goto br
bs:
	c0 = base.B2i32(aQ <= 536870911)
	if aQ <= 536870911 {
		al = bl
		b1 = bk
		aO = b2
		cW = c0
		bi = aQ
		goto E
	}
	c1 = c0
	goto bt
L:
	if 536870911 < b4 {
		goto bu
	}
	c5 = b3
bv:
	m.StepsLeft = b
	return c5
bu:
	c5 = -226
	goto bv
N:
	c9 = *(*int32)(unsafe.Add(a, uint32(s+12)))
	bm = base.B2i32(c9&1 == 0)
	aR = c9
	goto O
P:
	if bm == 0 {
		goto bw
	}
	db = *(*int32)(unsafe.Add(a, uint32(s+4)))
	dc = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if uint32(dc) <= uint32(db) {
		goto bx
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(e+60)))
	dd = *(*int32)(unsafe.Add(a, uint32(b8+8)))
	ga = *(*int32)(unsafe.Add(a, uint32(b8+12)))
	aS = base.B2i32(dd == ga)
	aT = dc
	bn = dd
	aU = db
	Y = b8
	goto Q
bw:
	b6 = *(*int32)(unsafe.Add(a, uint32(s+8)))
	da = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if uint32(b6) <= uint32(da) {
		goto by
	}
	b7 = b6 - da
	f9 = base.B2i32(uint32(b7) <= 536870911)
	if uint32(b7) <= 536870911 {
		aZ = b7
		dT = f9
		dU = b6
		dV = bm
		dW = b5
		dX = aR
		dY = z
		dZ = h
		d0 = V
		d1 = F
		d2 = A
		d3 = B
		goto ak
	}
	m.StepsLeft = b
	return -226
by:
	m.StepsLeft = b
	return 0
bx:
	m.StepsLeft = b
	return 0
R:
	de = gb
	goto S
T:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(C == 2) != 0 {
		goto bz
	}
	df = bn
bA:
	gf = m.G1
	if gf != 0 {
		goto bB
	}
	dg = s + 8
	gg = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = dg
	di = gg
bC:
	dj = dh
	bo = di
	am = df
	goto U
bz:
	m.StepsLeft = b - 1
	gd = Fn7102(m, aU, aT, Y)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		H = s
		I = aS
		J = aT
		K = bn
		L = aU
		N = aR
		O = z
		P = h
		Q = Y
		R = F
		S = A
		T = B
		U = 2
		goto c
	}
	df = gd
	goto bA
bB:
	dh = aS
	di = aT
	goto bC
V:
	dk = am + aU
	bp = base.B2i32(uint32(dk) < uint32(bo))
	b9 = dk
	ca = 0
	aV = aR & 2
	goto W
X:
	if bp != 0 {
		dl = am
		dm = 0
		bq = Y + 12
		br = Y + 8
		goto Y
	}
	dK = bp
	dL = bo
	D = am
	aX = am
	dM = b9
	dN = z
	W = ca
	dO = A
	dP = B
	goto ai
aa:
	dp = *(*int32)(unsafe.Add(a, uint32(br)))
	gk = *(*int32)(unsafe.Add(a, uint32(bq)))
	bt = dp
	aW = base.B2i32(dp == gk)
	goto ab
ac:
	dq = gl
	goto ad
ae:
	gm = m.G1
	if base.B2i32(gm == 0)|base.B2i32(C == 3) != 0 {
		goto bD
	}
	dr = bt
bE:
	G = dr
	goto af
bD:
	m.StepsLeft = b - 1
	gn = Fn7102(m, ae, bs, Y)
	a = m.M
	b = m.StepsLeft
	gp = m.G1
	if gp == 1 {
		H = s
		I = bt
		J = bs
		K = Z
		L = ad
		N = ae
		O = aW
		P = an
		Q = Y
		R = aV
		S = bq
		T = br
		U = 3
		goto c
	}
	dr = gn
	goto bE
ag:
	ds = 0
	if base.B2i32(aV == ds)&base.B2i32(G != ad) == ds {
		goto bF
	}
	du = -226
	if 536870911 < uint32(Z) {
		i = s
		j = G
		g = du
		k = Z
		l = ae
		n = an
		goto b
	}
	dv = ad - 1
	bu = base.I32_div_u_s(dv+Z, ad)
	switch dv {
	case 0:
		goto bG
	case 1:
		goto bH
	case 2:
		goto bI
	default:
		ao = 5
		ap = 13
	}
g:
	dy = ao + 4
	if uint32(ap-11) < 3 {
		goto bJ
	}
	dz = ao
bK:
	dA = 7
	if ap&dA == dA {
		goto bL
	}
	dB = dz
bM:
	bv = Z + an + dB
	gr = base.B2i32(536870911 < bv)
	if 536870911 < bv {
		i = s
		j = G
		g = du
		k = G
		l = ae
		n = bv
		goto b
	}
	cc = G
	cd = G
	ce = gr
	cf = bv
bN:
	bw = *(*int32)(unsafe.Add(a, uint32(s+8)))
	bx = G + ae
	dC = base.B2i32(uint32(bx) < uint32(bw))
	if uint32(bx) < uint32(bw) {
		dn = dC
		bs = bw
		Z = cc
		ad = cd
		ae = bx
		do = ce
		an = cf
		goto Z
	}
	dD = dC
	dE = bw
	dF = cc
	dG = cd
	dH = bx
	dI = ce
	dJ = cf
	goto ah
bF:
	dt = G + Z
	if dt <= 536870911 {
		cc = dt
		cd = ad
		ce = aW
		cf = an
		goto bN
	}
	m.StepsLeft = b
	return -226
l:
	if cb == 13 {
		goto bO
	}
	dx = 1
bP:
	ao = dx
	ap = cb
	goto g
bI:
	ao = 1
	ap = 12
	goto g
bH:
	if uint32(bu-1) < 3 {
		goto bQ
	}
	ao = 1
	ap = 11
	goto g
bG:
	dw = 1
	if !(uint32(bu-dw) < 5) {
		ao = dw
		ap = 7
		goto g
	}
	cb = bu + 1
	goto l
bQ:
	cb = bu + 7
	goto l
bO:
	dx = 5
	goto bP
bJ:
	dz = dy
	goto bK
bL:
	dB = dy
	goto bM
aj:
	if 536870911 < uint32(D) {
		goto bR
	}
	aY = base.I32_div_u_s(D+aX-1, aX)
	if aV != 0 {
		goto bS
	}
	dS = 5
	switch aX - 1 {
	case 0:
		goto bT
	case 1:
		goto bU
	case 2:
		goto bV
	default:
		ac = 13
		ak = dS
		aK = D
		aL = W
		goto d
	}
bR:
	m.StepsLeft = b
	return -226
bS:
	dQ = 1
	if aY == dQ {
		goto bW
	}
	dR = 15
bX:
	ac = dR
	ak = dQ
	aK = D
	aL = W
	goto d
bW:
	dR = 14
	goto bX
bV:
	ac = 12
	ak = 1
	aK = D
	aL = W
	goto d
bU:
	if uint32(aY-1) < 3 {
		goto bY
	}
	ac = 11
	ak = 1
	aK = D
	aL = W
	goto d
bT:
	cg = 1
	if !(uint32(aY-cg) < 5) {
		ac = 7
		ak = cg
		aK = D
		aL = W
		goto d
	}
	bS = aY + 1
	cH = cg
	cI = D
	cJ = W
	goto k
bY:
	bS = aY + 7
	cH = dS
	cI = D
	cJ = W
	goto k
al:
	ch = 5
	ci = 1
	if uint32(ch) <= uint32(aZ-ci) {
		goto bZ
	}
	cj = aZ + ci
b0:
	if uint32(cj-11) < 3 {
		goto b1
	}
	d4 = ci
b2:
	d5 = 7
	if cj&d5 == d5 {
		goto b3
	}
	d6 = d4
b4:
	c = d6 + aZ
	goto a
bZ:
	cj = 7
	goto b0
b1:
	d4 = ch
	goto b2
b3:
	d6 = ch
	goto b4
an:
	m.StepsLeft = b
	return 1
ap:
	el = aq + 8
	gw = *(*int32)(unsafe.Add(a, uint32(el)))
	at = gw
	bz = el
	goto aq
ar:
	aa = 0
	ep = at
	eq = bz
	goto aw
as:
	m.StepsLeft = b - 1
	gz = Fn7086(m, at, by)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == 1 {
		H = aq
		I = by
		J = at
		K = bz
		L = ck
		N = ar
		O = cl
		P = as
		Q = cm
		R = cn
		S = co
		T = cp
		U = 4
		goto c
	}
	af = gz
	goto at
au:
	em = base.B2i32(af < 0)
	if af < 0 {
		i = aq
		j = af
		g = af
		k = em
		l = ar
		n = as
		goto b
	}
	en = af
	eo = em
	goto av
ax:
	bA = 1
	bB = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	er = base.B2i32(base.I32_popcnt(bB) != bA)
	if base.I32_popcnt(bB) != bA {
		i = bB
		j = aa
		g = bA
		k = er
		l = ar
		n = as
		goto b
	}
	es = base.I32_ctz(bB) - 10
	switch es {
	case 0:
		goto b5
	case 1:
		goto b6
	case 2:
		goto b7
	case 3:
	default:
		i = es
		j = aa
		g = bA
		k = er
		l = ar
		n = as
		goto b
	}
	c = aa + 10
	goto a
b7:
	c = aa + 5
	goto a
b6:
	c = aa + 6
	goto a
b5:
	c = aa + 2
	goto a
az:
	ev = *(*int32)(unsafe.Add(a, uint32(t+8)))
	a0 = ev
	bC = base.B2i32(ev == 2)
	goto aA
aB:
	if bC != 0 {
		bJ = t
		aC = o
		cz = ag
		eH = a0
		eI = bC
		eJ = cq
		goto aV
	}
	ew = t + 24
	gF = *(*int32)(unsafe.Add(a, uint32(ew)))
	cr = ew
	a1 = gF
	goto aC
aD:
	az = a0
	p = 0
	goto aI
aE:
	m.StepsLeft = b - 1
	gI = Fn7086(m, a1, o)
	a = m.M
	b = m.StepsLeft
	gJ = m.G1
	if gJ == 1 {
		H = t
		I = o
		J = ag
		K = a0
		L = cr
		N = a1
		O = au
		P = w
		Q = av
		R = aw
		S = ax
		T = ay
		U = 5
		goto c
	}
	bD = gI
	goto aF
aG:
	if !(bD < 0) {
		gL = *(*int32)(unsafe.Add(a, uint32(t+8)))
		ex = gL
		goto aH
	}
	m.StepsLeft = b
	return bD
aJ:
	gN = base.B2i32(base.I32_popcnt(az) != 1)
	if base.I32_popcnt(az) != 1 {
		i = t
		j = o
		g = ag
		k = az
		l = p
		n = w
		goto b
	}
	a2 = base.I32_ctz(az)
	aA = gN
	goto aK
aL:
	switch a2 {
	case 0:
		goto b8
	default:
		i = t
		j = o
		g = ag
		k = a2
		l = p
		n = w
		goto b
	case 2:
		goto b9
	case 3:
	case 4:
		eD = t
		eE = ag
		eF = a2
		eG = aA
		goto aU
	}
	eB = -11
	bE = *(*int32)(unsafe.Add(a, uint32(t+24)))
	eC = *(*int32)(unsafe.Add(a, uint32(bE)))
	gR = base.B2i32(eC != 9)
	if eC != 9 {
		i = bE
		j = o
		g = eB
		k = gR
		l = p
		n = w
		goto b
	}
	gS = *(*int32)(unsafe.Add(a, uint32(bE+4)))
	bF = bE
	a4 = eB
	bG = gS
	goto aM
b9:
	c = p + 2
	goto a
b8:
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(t+5))))
	ey = 0
	cs = base.B2i32(gP&1 == ey)
	if cs != ey {
		c = p + 6
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(o+40)))
	ez = *(*int32)(unsafe.Add(a, uint32(t+12)))
	ct = base.B2i32(31 < ez)
	if ct == 0 {
		goto ca
	}
	gQ = base.B2i32(a3&1 == 0)
	if a3&1 == 0 {
		cu = gQ
		cv = ct
		cw = a3
		cx = cs
		cy = aA
		goto i
	}
cb:
	c = p + 17
	goto a
ca:
	eA = int32(uint32(a3)>>(uint(ez)%32)) & 1
	if eA != 0 {
		goto cb
	}
	cu = eA
	cv = ct
	cw = a3
	cx = cs
	cy = aA
	goto i
aN:
	m.StepsLeft = b - 1
	gU = Fn7086(m, bG, o)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		H = bF
		I = o
		J = a4
		K = bG
		L = aA
		N = p
		O = au
		P = w
		Q = av
		R = aw
		S = ax
		T = ay
		U = 6
		goto c
	}
	ab = gU
	goto aO
aP:
	if ab < 0 {
		goto cc
	}
	bH = *(*int32)(unsafe.Add(a, uint32(bF+8)))
	if bH == 0 {
		i = bH
		j = o
		g = a4
		k = ab
		l = p
		n = w
		goto b
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bH+4)))
	a5 = bH
	bI = gX
	goto aQ
cc:
	m.StepsLeft = b
	return ab
aR:
	m.StepsLeft = b - 1
	gZ = Fn7086(m, bI, o)
	a = m.M
	b = m.StepsLeft
	g0 = m.G1
	if g0 == 1 {
		H = a5
		I = o
		J = a4
		K = ab
		L = bI
		N = p
		O = au
		P = w
		Q = av
		R = aw
		S = ax
		T = ay
		U = 7
		goto c
	}
	aB = gZ
	goto aS
aT:
	g2 = base.B2i32(aB < 0)
	if aB < 0 {
		i = a5
		j = g2
		g = aB
		k = ab
		l = p
		n = w
		goto b
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(a5+8)))
	if g3 == 0 {
		c = aB + (ab + 12)
		goto a
	}
	m.StepsLeft = b
	return -124
aW:
	cA = aC + 52
	g7 = *(*int32)(unsafe.Add(a, uint32(cA)))
	eK = *(*int32)(unsafe.Add(a, uint32(bJ+16)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = eK
	g8 = *(*int32)(unsafe.Add(a, uint32(bJ+24)))
	a6 = g8
	a7 = cA
	cB = eK
	a8 = g7
	goto aX
aY:
	m.StepsLeft = b - 1
	ha = Fn7086(m, a6, aC)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == 1 {
		H = a6
		I = aC
		J = cz
		K = a7
		L = cB
		N = a8
		O = au
		P = w
		Q = av
		R = aw
		S = ax
		T = ay
		U = 8
		goto c
	}
	cC = ha
	goto aZ
a0:
	*(*int32)(unsafe.Add(a, uint32(a7))) = a8
	i = a6
	j = aC
	g = cC
	k = a7
	l = a8
	n = w
	goto b
a2:
	he = *(*int32)(unsafe.Add(a, uint32(d+24)))
	eU = d + 8
	hf = *(*int32)(unsafe.Add(a, uint32(eU)))
	hg = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bL = hf
	aD = hg
	cD = he
	a9 = eU
	goto a3
a4:
	m.StepsLeft = b - 1
	hi = Fn7086(m, bL, bK)
	a = m.M
	b = m.StepsLeft
	hj = m.G1
	if hj == 1 {
		H = d
		I = bK
		J = bL
		K = aD
		L = cD
		N = a9
		O = eP
		P = ah
		Q = eQ
		R = eR
		S = eS
		T = eT
		U = 9
		goto c
	}
	f = hi
	goto a5
a6:
	hl = base.B2i32(f < 0)
	if f < 0 {
		i = d
		j = hl
		g = f
		k = aD
		l = a9
		n = ah
		goto b
	}
	hm = *(*int32)(unsafe.Add(a, uint32(a9)))
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	if hn != 3 {
		goto h
	}
	ho = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if ho == 0 {
		goto h
	}
	if aD != -1 {
		goto h
	}
	hp = *(*int32)(unsafe.Add(a, uint32(d+12)))
	eV = f * hp
	hq = *(*int32)(unsafe.Add(a, uint32(d+32)))
	if hq != 0 {
		c = eV + 2
		goto a
	}
	c = eV + 1
	goto a
h:
	if cD != 0 {
		goto cd
	}
	ai = f
ce:
	if aD == -1 {
		goto cf
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if aE != 0 {
		goto cg
	}
ch:
	hv = *(*int32)(unsafe.Add(a, uint32(d+36)))
	if hv == 0 {
		goto ci
	}
	c = f + 5
	goto a
cd:
	ai = f + 6
	goto ce
cg:
	hw = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if hw == 0 {
		goto cj
	}
	eZ = f + 5
	if 2 <= aE {
		goto ck
	}
cl:
	e0 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	c = eZ*(aE-e0) + e0*f
	goto a
cf:
	bM = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if 2 <= bM {
		goto cm
	}
cn:
	eW = f * bM
	if bM == 1 {
		goto co
	}
	eX = eW
cp:
	if 50 < uint32(f) {
		goto cq
	}
	bN = eW
cr:
	hs = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if hs != 0 {
		goto cs
	}
	c = ai + bN + 10
	goto a
ct:
	eY = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if eY == 0 {
		goto ch
	}
	hu = *(*int32)(unsafe.Add(a, uint32(d+20)))
	aF = d
	aG = ai
	aj = f
	ba = eY
	bO = base.B2i32(hu == 0)
	aH = ah
	goto j
cm:
	hr = base.I32_div_u_s(int32(50), bM)
	if uint32(hr) < uint32(f) {
		goto ct
	}
	goto cn
co:
	eX = 5
	goto cp
cq:
	bN = eX
	goto cr
cs:
	ht = *(*int32)(unsafe.Add(a, uint32(d+32)))
	if ht != 0 {
		c = ai + bN + 11
		goto a
	}
	c = ai + bN + 10
	goto a
ci:
	m.StepsLeft = b
	return 0
cj:
	aF = d
	aG = ai
	aj = f
	ba = aE
	bO = 1
	aH = ah
	goto j
ck:
	hx = base.I32_div_u_s(int32(50), aE)
	if uint32(hx) < uint32(eZ) {
		bb = d
		aI = ai
		bc = f
		bd = aE
		be = ah
		goto f
	}
	goto cl
a7:
	m.StepsLeft = b
	return g
a8:
	hA = base.B2i32(ba != 1)
	if ba != 1 {
		bb = aF
		aI = aG
		bc = aj
		bd = hA
		be = aH
		goto f
	}
	e1 = base.B2i32(bO == 0)
	if bO == 0 {
		bb = aF
		aI = aG
		bc = aj
		bd = e1
		be = aH
		goto f
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	if e2 != 0 {
		bb = e2
		aI = aG
		bc = aj
		bd = e1
		be = aH
		goto f
	}
	c = aj + 10
	goto a
ba:
	m.StepsLeft = b
	return 5
bc:
	cF = *(*int32)(unsafe.Add(a, uint32(bf+8)))
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(bf+5))))
	if hE&32 != 0 {
		c = cF<<1 + 13
		goto a
	}
	if cF != 1 {
		c = cF<<1 + 5
		goto a
	}
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(cE+52))))
	if hF&1 != 0 {
		goto cu
	}
	fb = 3
	hG = *(*int32)(unsafe.Add(a, uint32(bf+12)))
	if hG < fb {
		goto cv
	}
	fc = fb
cw:
	m.StepsLeft = b
	return fc
cu:
	m.StepsLeft = b
	return 3
cv:
	fc = 1
	goto cw
be:
	fh = *(*int32)(unsafe.Add(a, uint32(bP+40)))
	if fh == 0 {
		goto cx
	}
	hI = *(*int32)(unsafe.Add(a, uint32(fd+60)))
	hJ = *(*int32)(unsafe.Add(a, uint32(hI+12)))
	if 1 < hJ {
		goto cy
	}
	cG = 0
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = 40
	bR = bP + cG
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(bR+8))))
	if hK != 0 {
		aJ = bQ
		goto e
	}
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(bR+9))))
	if hL != 0 {
		aJ = bQ
		goto e
	}
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(bR+10))))
	if hM != 0 {
		aJ = bQ
		goto e
	}
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(bR+11))))
	if hN != 0 {
		aJ = bQ
		goto e
	}
	fi = cG + 4
	if fi != 32 {
		cG = fi
		goto cz
	}
	aJ = 8
e:
	hO = *(*int32)(unsafe.Add(a, uint32(fh+4)))
	c = aJ + hO
	goto a
cx:
	m.StepsLeft = b
	return 33
cy:
	aJ = 8
	goto e
bf:
	if bS == 13 {
		goto cA
	}
	fj = 1
cB:
	fk = fj
	goto bg
cA:
	fj = 5
	goto cB
bh:
	fp = ac
	goto bm
bi:
	fm = fl
	goto bj
bk:
	fo = fl
	goto bl
bn:
	if 536870911 < c {
		goto cC
	}
	fq = c
cD:
	m.StepsLeft = b
	return fq
cC:
	fq = -226
	goto cD
}
func Fn7635(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, hG, hH, hI, hJ, hK, f, hL, hM, hN, hO, hP, hQ, hR, hS, hT int32
	var hU, hV, hW, hX, hY, hZ, h0, z, ah, c, cz, eu, ai, aj, L, ak int32
	var az, al, G, ev, am, A, B, h1, h2, h3, h4, h5, h6, h7, d, h8 int32
	var h9, cA, an, W, ia, ew, aA, ib, ic, id, ie, ig, aB, ih, ii, ij int32
	var ik, il, H, ex, ey, cB, cC, im, in, io, ip, iq, ir, is, bg, it int32
	var ez, bh, bi, iu, eA, iv, eB, iw, ix, Q, iy, bj, cD, bk, bl, iz int32
	var eC, eD, bm, bn, iA, eE, iB, iC, eF, iD, eG, cE, iE, iF, eH, iG int32
	var eI, eJ, cF, cG, iH, iI, iJ, iK, eK, X, iL, eL, cH, cI, cJ, cK int32
	var cL, iM, iN, iO, iP, iQ, iR, aC, iS, iT, iU, iV, iW, bo, iX, iY int32
	var aD, aE, iZ, aF, i0, i1, i2, i3, i4, Y, i5, i6, i7, i8, i9, ja int32
	var jb, cM, aG, cN, eM, eN, bp, bq, jc, jd, je, jf, jg, jh, ji, br int32
	var jj, jk, eO, bs, bt, jl, jm, bu, jn, eP, eQ, jo, jp, aH, jq, eR int32
	var bv, jr, eS, js, eT, jt, ao, ju, eU, jv, eV, cO, cP, jw, jx, jy int32
	var cQ, jz, cR, cS, cT, cU, cV, jA, jB, jC, jD, jE, jF, Z, jG, jH int32
	var jI, eW, eX, jJ, cW, jK, eY, aI, eZ, jL, cX, cY, cZ, c0, c1, c2 int32
	var jM, e0, jN, jO, jP, jQ, jR, e1, jS, jT, c3, e2, jU, jV, jW, jX int32
	var jY, jZ, j0, e3, j1, j2, bw, j3, c4, c5, j4, e4, j5, j6, j7, j8 int32
	var j9, ka, kb, kc, e5, kd, ke, kf, kg, kh, c6, c7, ap, bx, ki, e6 int32
	var e7, e8, e9, by, aq, fa, aa, bz, fb, fc, aJ, kj, fd, C, c8, kk int32
	var kl, bA, fe, ar, bB, ff, fg, fh, fi, fj, km, fk, aK, bC, kn, fl int32
	var c9, ko, fm, da, db, dc, bD, dd, de, kp, kq, kr, fn, fo, fp, fq int32
	var fr, ks, fs, df, dg, dh, di, dj, dk, dl, kt, ft, dm, fu, fv, ku int32
	var fw, D, E, dn, do, aL, dp, aM, g, F, e, kv, aN, kw, kx, ky int32
	var kz, kA, aO, kB, kC, kD, kE, kF, I, fx, fy, dq, dr, kG, kH, kI int32
	var kJ, kK, kL, kM, bE, kN, fz, bF, bG, kO, fA, kP, fB, kQ, kR, R int32
	var kS, bH, ds, bI, bJ, kT, fC, fD, bK, bL, kU, fE, kV, kW, fF, kX int32
	var fG, dt, kY, kZ, fH, k0, fI, fJ, du, dv, k1, k2, k3, k4, fK, ab int32
	var k5, fL, dw, dx, dy, dz, dA, k6, k7, k8, k9, la, lb, aP, lc, ld int32
	var le, lf, lg, fM, bM, bN, bO, lh, fN, fO, bP, bQ, li, fP, lj, lk int32
	var ll, fQ, bR, lm, fR, fS, ln, lo, dB, fT, lp, fU, fV, fW, fX, J int32
	var lq, fY, bS, aQ, lr, fZ, aR, f0, f1, ls, dC, f2, lt, lu, f3, lv int32
	var bT, ac, bU, bV, bW, lw, bX, f4, dD, f5, f6, as, K, bY, lx, dE int32
	var f7, dF, dG, f8, ly, dH, f9, lz, lA, dI, ga, dJ, bZ, aS, aT, lB int32
	var b0, lC, lD, lE, lF, lG, b1, lH, lI, lJ, lK, ad, gb, gc, gd, lL int32
	var lM, lN, lO, lP, lQ, lR, b2, lS, lT, ge, lU, dK, N, lV, gf, b3 int32
	var lW, gg, dL, lX, gh, lY, lZ, b4, l3, l4, gi, l5, dM, l6, gj, gk int32
	var l7, l8, l9, dN, dO, dP, ma, mb, mc, md, me, mf, b5, mg, mh, mi int32
	var gl, mj, aU, mk, b6, ml, dQ, gm, mm, dR, gn, gp, mn, mo, gq, aV int32
	var mp, gr, dS, mq, gs, aW, gt, aX, gu, gv, mr, gw, ms, gx, mt, dT int32
	var aY, aZ, a0, a1, a2, mu, gy, gz, b7, b8, mv, gA, mw, mx, my, gB int32
	var b9, mz, gC, gD, mA, mB, dU, gE, mC, gF, gG, gH, dV, mD, ca, cb int32
	var mE, mF, mG, dW, mH, cc, cd, ce, cf, a3, a4, cg, O, P, mI, gI int32
	var gJ, mJ, gK, dX, dY, gL, mK, gM, gN, gO, gP, gQ, at, ae, S, gR int32
	var T, gS, au, mL, mM, mN, av, aw, mO, mP, mQ, mR, af, mS, a5, mT int32
	var mU, mV, mW, gT, dZ, mX, a6, gU, mY, gV, mZ, m0, a7, ax, gW, gX int32
	var a8, ay, m1, gY, gZ, g0, g1, ch, g2, d0, d1, d2, d3, d4, d5, d6 int32
	var d7, d8, m2, m3, ci, m4, m5, m6, d9, ea, eb, ec, ed, ee, ef, eg int32
	var eh, ei, m7, m8, m9, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, na int32
	var hd, nb, nc, he, hf, hg, ej, a9, hh, cj, ag, ck, cl, ba, cm, cn int32
	var nd, co, ne, nf, hi, hj, cp, cq, ng, hk, nh, ni, nj, hl, cr, nk int32
	var hm, hn, nl, nm, ek, U, nn, no, ho, hp, hq, cs, ct, np, hr, hs int32
	var el, bb, cu, nq, nr, ht, cv, bc, hu, hv, bd, ns, nt, nu, be, V int32
	var nv, bf, nw, nx, ny, nz, hw, cw, nA, hx, em, en, nB, hy, hz, eo int32
	var ep, nC, nD, nE, eq, cx, nF, hA, hB, er, nG, nH, es, nI, cy, nJ int32
	var nK, et, nL, hC, hD, hE, nM, h, i, j, k, l, n, o, p, q int32
	var r, s, t, u, v, w, nN, nO, nP, nQ, nR, nS, x, nT, nU, nV int32
	var hF int64
	y = 0
	hG = m.G1
	if hG == 2 {
		goto G
	}
	z = l0
	ah = l1
	c = l2
	cz = y
	eu = y
	ai = y
	aj = y
	L = y
	ak = y
	az = y
	al = y
	G = y
	ev = y
	am = y
	A = y
	B = y
H:
	h1 = m.G1
	if h1 == 2 {
		goto I
	}
	d = y
J:
	h8 = m.G1
	if h8 == 0 {
		goto K
	}
	an = eu
	W = ev
L:
	ia = m.G1
	ew = 0
	if base.B2i32(ia == ew)|base.B2i32(d == ew) != 0 {
		goto M
	}
N:
	iW = m.G1
	if iW != 0 {
		goto O
	}
	bo = base.B2i32(uint32(z) < 256)
P:
	iX = m.G1
	if iX == 0 {
		goto Q
	}
	aD = bo
	aE = an
R:
	iZ = m.G1
	if base.B2i32(iZ == 0)|base.B2i32(d == 1) != 0 {
		goto S
	}
	cW = al
T:
	jK = m.G1
	if jK == 0 {
		c6 = aD
		c7 = aE
		ap = cW
		bx = am
		goto p
	}
	eY = aD
	aI = aE
	eZ = cW
U:
	jL = m.G1
	if jL == 0 {
		goto V
	}
	c0 = eY
	c1 = aI
	c2 = eZ
W:
	jM = m.G1
	if base.B2i32(jM == 0)|base.B2i32(d == 2) != 0 {
		goto X
	}
Y:
	kh = m.G1
	if kh == 0 {
		goto Z
	}
	c6 = c0
	c7 = c1
	ap = c2
	bx = am
p:
	ki = m.G1
	if ki == 0 {
		goto aa
	}
	e7 = c7
	e8 = ai
	e9 = az
ab:
	by = z
	aq = ah
	fa = c6
	aa = e7
	bz = e8
	fb = aj
	fc = ak
	aJ = e9
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kj = m.G1
	if kj == 0 {
		goto ad
	}
	C = fa
	c8 = fc
ae:
	kk = m.G1
	if kk == 0 {
		goto af
	}
	db = by
	dc = aq
	bD = aa
	dd = fb
	de = c8
ag:
	kp = m.G1
	if base.B2i32(kp == 0)|base.B2i32(d == 3) != 0 {
		goto ah
	}
ai:
	kr = m.G1
	if kr == 0 {
		goto aj
	}
	fn = db
	fo = dc
	fp = bD
	fq = dd
	fr = de
ak:
	ks = m.G1
	if ks != 0 {
		goto al
	}
	fs = aJ + 1
am:
	df = fn
	dg = fo
	dh = C
	di = fp
	dj = fq
	dk = fr
	dl = fs
an:
	kt = m.G1
	if kt == 0 {
		goto ao
	}
	fu = di
	fv = bz
ap:
	ku = m.G1
	if ku != 0 {
		goto aq
	}
	fw = 1
ar:
	D = df
	E = dg
	dn = dh
	do = fu
	aL = fv
	dp = dj
	aM = dk
	g = dl
	F = ap
	e = fw
as:
	kv = m.G1
	if base.B2i32(kv == 0)|base.B2i32(d == 4) != 0 {
		goto at
	}
au:
	lg = m.G1
	if lg == 0 {
		goto av
	}
	bM = dn
	bN = do
	bO = dp
aw:
	lh = m.G1
	if lh == 0 {
		goto ax
	}
	bP = bM
	bQ = bN
ay:
	li = m.G1
	if bP != 0 {
		goto az
	}
	fP = 1
aA:
	if fP != 0 {
		goto aB
	}
	bR = bQ
aC:
	lm = m.G1
	if lm == 0 {
		goto aD
	}
	fU = bR
	fV = bO
aE:
	fW = bP
	fX = fU
	J = fV
aF:
	lq = m.G1
	if lq == 0 {
		goto aG
	}
	bS = fW
	aQ = fX
aH:
	lr = m.G1
	if lr == 0 {
		goto aI
	}
	ac = bS
	bU = aQ
	bV = aL
	bW = aM
aJ:
	lw = m.G1
	if lw == 0 {
		goto aK
	}
	as = ac
	K = bU
	bY = bV
aL:
	lx = m.G1
	if lx == 0 {
		goto aM
	}
	dJ = as
	bZ = bY
	aS = L
	aT = bW
aN:
	lB = m.G1
	if base.B2i32(lB == 0)|base.B2i32(d == 6) != 0 {
		goto aO
	}
	aU = J
aP:
	mk = m.G1
	if mk == 0 {
		goto aQ
	}
	aW = dJ
	gt = bZ
	aX = aU
	gu = aS
	gv = aT
aR:
	mr = m.G1
	if mr == 0 {
		goto aS
	}
	dT = gt
	aY = gu
	aZ = gv
	a0 = G
	a1 = A
	a2 = B
aT:
	mu = m.G1
	if mu == 0 {
		goto aU
	}
	b7 = aW
	b8 = dT
aV:
	mv = m.G1
	if b8 != 0 {
		goto aW
	}
	gA = 1
aX:
	if gA != 0 {
		goto aY
	}
	b9 = b7
aZ:
	mz = m.G1
	if mz == 0 {
		goto a0
	}
	gF = b9
	gG = b8
a1:
	gH = gF
	dV = gG
a2:
	mD = m.G1
	if mD == 0 {
		goto a3
	}
	ca = gH
	cb = dV
a4:
	mE = m.G1
	if base.B2i32(mE == 0)|base.B2i32(d == 8) != 0 {
		goto a5
	}
	dW = ca
a6:
	mH = m.G1
	if mH == 0 {
		goto a7
	}
a8:
	cc = dW
	cd = K
	ce = cb
	cf = aX
	a3 = aY
	a4 = aZ
	cg = a0
	O = a1
	P = a2
f:
	mI = m.G1
	if mI == 0 {
		goto a9
	}
	gM = cc
	gN = cd
	gO = ce
	gP = cf
	gQ = a4
	at = cg
ba:
	ae = gM
	S = gN
	gR = gO
	T = gP
	gS = a3
	au = gQ
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mL = m.G1
	if mL == 0 {
		goto bc
	}
	av = gR
	aw = gS
bd:
	mO = m.G1
	if mO == 0 {
		goto be
	}
bf:
	mP = m.G1
	if base.B2i32(mP == 0)|base.B2i32(d == 9) != 0 {
		goto bg
	}
	af = av
bh:
	mS = m.G1
	if mS == 0 {
		goto bi
	}
	a5 = aw
bj:
	mT = m.G1
	if mT|a5 != 0 {
		goto bk
	}
	dZ = af >> 1
bl:
	mX = m.G1
	if mX == 0 {
		goto bm
	}
	a6 = dZ
	gU = a5
bn:
	mY = m.G1
	if mY == 0 {
		goto bo
	}
	gW = a6
	gX = gU
bp:
	a8 = gW
	ay = gX
g:
	m1 = m.G1
	if m1 == 0 {
		goto bq
	}
	d0 = ae
	d1 = S
	d2 = a8
	d3 = T
	d4 = ay
	d5 = au
	d6 = at
	d7 = O
	d8 = P
br:
	m2 = m.G1
	if m2 == 0 {
		goto bs
	}
	ci = D
bt:
	m4 = m.G1
	if base.B2i32(m4 == 0)|base.B2i32(d == 11) != 0 {
		goto bu
	}
bv:
	m6 = m.G1
	if m6 == 0 {
		goto bw
	}
	d9 = ci
	ea = d0
	eb = d1
	ec = d2
	ed = d3
	ee = d4
	ef = d5
	eg = d6
	eh = d7
	ei = d8
bx:
	m7 = m.G1
	if base.B2i32(m7 == 0)|base.B2i32(d == 12) != 0 {
		goto by
	}
bz:
	m9 = m.G1
	if m9 == 0 {
		goto bA
	}
	g3 = d9
	g4 = ea
	g5 = eb
	g6 = ec
	g7 = ed
	g8 = ee
	g9 = ef
	ha = eg
	hb = eh
	hc = ei
bB:
	na = m.G1
	if na == 0 {
		goto bC
	}
	he = g4
	hf = g5
	hg = g6
bD:
	ej = g3
	a9 = he
	hh = hf
	cj = hg
	ag = g7
	ck = g8
	cl = g9
	ba = ha
	cm = hb
	cn = hc
bE:
	nd = m.G1
	if nd == 0 {
		goto bF
	}
	co = hh
bG:
	ne = m.G1
	if ne == 0 {
		goto bH
	}
	cp = a9
	cq = co
bI:
	ng = m.G1
	if cp != 0 {
		goto bJ
	}
	hk = 1
bK:
	if hk != 0 {
		goto bL
	}
	cr = cq
bM:
	nk = m.G1
	if nk == 0 {
		goto bN
	}
	hp = cp
	hq = cr
bO:
	cs = hp
	ct = hq
h:
	np = m.G1
	if np == 0 {
		goto bP
	}
	el = cs
	bb = ct
	cu = cj
bQ:
	nq = m.G1
	if nq == 0 {
		goto bR
	}
	ht = el
bS:
	cv = ej
	bc = E
	hu = ht
	hv = bb
	bd = F
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ns = m.G1
	if ns == 0 {
		goto bU
	}
	be = hu
	V = hv
bV:
	nv = m.G1
	if nv == 0 {
		goto bW
	}
	bf = be
bX:
	nw = m.G1
	if nw|bf != 0 {
		goto bY
	}
	cw = V >> 1
bZ:
	nA = m.G1
	if nA == 0 {
		goto b0
	}
	em = bf
	en = cw
b1:
	nB = m.G1
	if nB == 0 {
		goto b2
	}
	eo = em
	ep = en
b3:
	nC = m.G1
	if base.B2i32(nC == 0)|base.B2i32(d == 15) != 0 {
		goto b4
	}
b5:
	nE = m.G1
	if nE == 0 {
		goto b6
	}
	eq = eo
	cx = ep
q:
	nF = m.G1
	if nF == 0 {
		goto b7
	}
b8:
	er = cx
r:
	nG = m.G1
	if nG == 0 {
		goto b9
	}
	es = er
ca:
	nI = m.G1
	if nI|es&532676608 == 0 {
		goto s
	}
	cy = es
i:
	nJ = m.G1
	if nJ == 0 {
		goto cb
	}
s:
	nK = m.G1
	if nK == 0 {
		goto cc
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ + -64
	hK = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(hK)))
	hL = *(*int32)(unsafe.Add(a, uint32(f)))
	hM = *(*int32)(unsafe.Add(a, uint32(f)+8))
	hN = *(*int32)(unsafe.Add(a, uint32(f)+12))
	hO = *(*int32)(unsafe.Add(a, uint32(f)+16))
	hP = *(*int32)(unsafe.Add(a, uint32(f)+20))
	hQ = *(*int32)(unsafe.Add(a, uint32(f)+24))
	hR = *(*int32)(unsafe.Add(a, uint32(f)+28))
	hS = *(*int32)(unsafe.Add(a, uint32(f)+32))
	hT = *(*int32)(unsafe.Add(a, uint32(f)+36))
	hU = *(*int32)(unsafe.Add(a, uint32(f)+40))
	hV = *(*int32)(unsafe.Add(a, uint32(f)+44))
	hW = *(*int32)(unsafe.Add(a, uint32(f)+48))
	hX = *(*int32)(unsafe.Add(a, uint32(f)+52))
	hY = *(*int32)(unsafe.Add(a, uint32(f)+56))
	hZ = *(*int32)(unsafe.Add(a, uint32(f)+60))
	h0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	z = hL
	ah = h0
	c = hM
	cz = hN
	eu = hO
	ai = hP
	aj = hQ
	L = hR
	ak = hS
	az = hT
	al = hU
	G = hV
	ev = hW
	am = hX
	A = hY
	B = hZ
	goto H
a:
	nN = m.G2
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	*(*int32)(unsafe.Add(a, uint32(nO))) = w
	nP = m.G2
	nQ = m.G2
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	*(*int32)(unsafe.Add(a, uint32(nP))) = nR + 4
	nS = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(nS)))
	*(*int32)(unsafe.Add(a, uint32(x))) = h
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(x)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(x)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(x)+48)) = W
	*(*int32)(unsafe.Add(a, uint32(x)+52)) = t
	*(*int32)(unsafe.Add(a, uint32(x)+56)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+60)) = v
	nT = m.G2
	nU = m.G2
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	*(*int32)(unsafe.Add(a, uint32(nT))) = nV - -64
	m.StepsLeft = b
	return 0
I:
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 - 4
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	d = h7
	goto J
K:
	h9 = m.G0
	cA = h9 - 16
	m.G0 = cA
	an = cA
	W = cA
	goto L
M:
	aA = 0
	ib = m.G1
	if ib == 2 {
		goto cd
	}
	H = c
	ex = aA
	ey = aA
	cB = aA
	cC = aA
ce:
	im = m.G1
	if im == 2 {
		goto cf
	}
	bg = aA
cg:
	it = m.G1
	if it == 0 {
		goto ch
	}
	bh = ex
	bi = ey
ci:
	iu = m.G1
	if bi != 0 {
		goto cj
	}
	eA = 1
ck:
	if eA == 0 {
		X = bh
		goto b
	}
	iv = m.G1
	eB = 0
	if base.B2i32(iv == eB)|base.B2i32(bg == eB) != 0 {
		goto cl
	}
cm:
	ix = m.G1
	if ix == 0 {
		goto cn
	}
	bj = bh
	cD = bi
	bk = cB
	bl = cC
co:
	iz = m.G1
	if iz == 0 {
		goto cp
	}
	bm = bj
	bn = cD
cq:
	iA = m.G1
	if bn != 0 {
		goto cr
	}
	eE = 1
cs:
	if eE != 0 {
		goto ct
	}
	cE = bm
cu:
	iE = m.G1
	if iE == 0 {
		goto cv
	}
	eI = cE
	eJ = bn
cw:
	cF = eI
	cG = eJ
cx:
	iH = m.G1
	if base.B2i32(iH == 0)|base.B2i32(bg == 2) != 0 {
		goto cy
	}
cz:
	iJ = m.G1
	if iJ == 0 {
		goto cA
	}
	eK = cF
cB:
	X = eK
b:
	iL = m.G1
	eL = 3145728
	if base.B2i32(iL == 0)&base.B2i32(X&eL == eL) != 0 {
		goto cC
	}
t:
	iV = m.G1
	if iV == 1 {
		h = z
		i = ah
		j = cz
		k = an
		l = ai
		n = aj
		o = L
		p = ak
		q = az
		r = al
		s = G
		t = am
		u = A
		v = B
		w = 0
		goto a
	}
	goto N
cd:
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie - 20
	ig = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(ig)))
	ih = *(*int32)(unsafe.Add(a, uint32(aB)))
	ii = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	ij = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	ik = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	il = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	H = ih
	ex = il
	ey = ii
	cB = ik
	cC = ij
	goto ce
j:
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = cL
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ + 4
	iR = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = H
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = cH
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = cI
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = cK
	*(*int32)(unsafe.Add(a, uint32(aC)+16)) = cJ
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU + 20
	goto t
cf:
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip - 4
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	bg = is
	goto cg
ch:
	ez = *(*int32)(unsafe.Add(a, uint32(H)))
	bh = ez
	bi = base.B2i32(ez&1074288640 == 0)
	goto ci
cj:
	eA = iu
	goto ck
cl:
	m.StepsLeft = b - 1
	Fn7531(m, H)
	a = m.M
	b = m.StepsLeft
	iw = m.G1
	if iw == 1 {
		cH = bh
		cI = bi
		cJ = cB
		cK = cC
		cL = 0
		goto j
	}
	goto cm
cn:
	Q = *(*int32)(unsafe.Add(a, uint32(H)))
	if Q&8192 == 0 {
		X = Q
		goto b
	}
	if H == 0 {
		X = Q
		goto b
	}
	if H&3 != 0 {
		X = Q
		goto b
	}
	if Q&1073745920 == 0 {
		X = Q
		goto b
	}
	iy = *(*int32)(unsafe.Add(a, uint32(H+12)))
	bj = Q
	cD = 1
	bk = base.B2i32(uint32(Q&532676608) < 12582912)
	bl = iy
	goto co
cp:
	if bk != 0 {
		cF = bj
		cG = cD
		goto cx
	}
	eC = 127
	eD = int32(uint32(bj)>>22) & eC
	bm = eD
	bn = base.B2i32(eD != eC)
	goto cq
cr:
	eE = iA
	goto cs
ct:
	iB = m.G1
	if base.B2i32(iB == 0)|base.B2i32(bg == 1) != 0 {
		goto cD
	}
	eG = bm
cE:
	cE = eG
	goto cu
cD:
	m.StepsLeft = b - 1
	iC = Fn3568(m, H)
	a = m.M
	b = m.StepsLeft
	eF = 1
	iD = m.G1
	if iD == eF {
		cH = bm
		cI = bn
		cJ = bk
		cK = bl
		cL = eF
		goto j
	}
	eG = iC
	goto cE
cv:
	m.StepsLeft = b - 1
	iF = Fn3575(m, cE)
	a = m.M
	b = m.StepsLeft
	eH = iF + 12
	iG = *(*int32)(unsafe.Add(a, uint32(eH)))
	eI = eH
	eJ = iG
	goto cw
cy:
	m.StepsLeft = b - 1
	Fn7521(m, H, bl, 0, cG)
	a = m.M
	b = m.StepsLeft
	iI = m.G1
	if iI == 1 {
		cH = cF
		cI = cG
		cJ = bk
		cK = bl
		cL = 2
		goto j
	}
	goto cz
cA:
	iK = *(*int32)(unsafe.Add(a, uint32(H)))
	eK = iK
	goto cB
cC:
	*(*int32)(unsafe.Add(a, uint32(H))) = X & -3145729
	goto t
O:
	bo = cz
	goto P
Q:
	if bo != 0 {
		eY = bo
		aI = an
		eZ = al
		goto U
	}
	iY = base.B2i32(1073741824 <= uint32(z))
	if 1073741824 <= uint32(z) {
		c0 = iY
		c1 = an
		c2 = al
		goto W
	}
	aD = z << 2
	aE = an + 12
	goto R
S:
	aF = 0
	i0 = m.G1
	if i0 == 2 {
		goto cF
	}
	cM = aE
	aG = aD
	cN = 1
	eM = aF
	eN = aF
	bp = aF
	bq = aF
cG:
	jc = m.G1
	if jc == 2 {
		goto cH
	}
	br = aF
cI:
	jj = m.G1
	if jj == 0 {
		goto cJ
	}
	bs = eM
	bt = eN
cK:
	jl = m.G1
	if jl == 0 {
		goto cL
	}
	bu = cM
cM:
	jn = m.G1
	eP = 0
	if base.B2i32(jn == eP)|base.B2i32(br == eP) != 0 {
		goto cN
	}
cO:
	jp = m.G1
	if jp == 0 {
		goto cP
	}
	aH = bu
cQ:
	jq = m.G1
	if jq == 0 {
		goto cR
	}
	bv = bs
cS:
	jr = m.G1
	if base.B2i32(jr == 0)|base.B2i32(br == 1) != 0 {
		goto cT
	}
	ao = bv
cU:
	ju = m.G1
	if ju == 0 {
		goto cV
	}
	cO = bp
	cP = bq
cW:
	jw = m.G1
	if base.B2i32(jw == 0)|base.B2i32(br == 2) != 0 {
		goto cX
	}
	cQ = aH
cY:
	jz = m.G1
	if jz == 0 {
		goto cZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	eX = 1
	jJ = m.G1
	if jJ == eX {
		h = z
		i = ah
		j = aD
		k = aE
		l = ai
		n = aj
		o = L
		p = ak
		q = az
		r = al
		s = G
		t = am
		u = A
		v = B
		w = eX
		goto a
	}
	cW = eW
	goto T
cF:
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 - 28
	i4 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(i4)))
	i5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	i6 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	i7 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	i8 = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	i9 = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	ja = *(*int32)(unsafe.Add(a, uint32(Y)+24))
	jb = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	cM = i5
	aG = jb
	cN = i6
	eM = i7
	eN = i8
	bp = i9
	bq = ja
	goto cG
k:
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = cV
	jC = m.G2
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jE + 4
	jF = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = cR
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = cN
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = cS
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = bt
	*(*int32)(unsafe.Add(a, uint32(Z)+20)) = cT
	*(*int32)(unsafe.Add(a, uint32(Z)+24)) = cU
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI + 28
	eW = 0
	goto u
cH:
	jd = m.G2
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = jf - 4
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	br = ji
	goto cI
cJ:
	jk = m.G0
	eO = jk - 16
	m.G0 = eO
	bs = base.B2i32(0 <= aG)
	bt = eO
	goto cK
cL:
	if bs != 0 {
		aH = cM
		goto cQ
	}
	jm = *(*int32)(unsafe.Add(a, _consts[6]))
	bu = jm
	goto cM
cN:
	eQ = 0
	m.StepsLeft = b - 1
	Fn3993(m, bu, 16966520, eQ)
	a = m.M
	b = m.StepsLeft
	jo = m.G1
	if jo == 1 {
		cR = bu
		cS = bs
		cT = bp
		cU = bq
		cV = eQ
		goto k
	}
	goto cO
cP:
	base.Wasm_trap_unreachable()
	for {
	}
cR:
	eR = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = eR
	bv = eR
	goto cS
cT:
	eS = 0
	m.StepsLeft = b - 1
	js = Fn4459(m, bv, eS, 32794, 1610612736, eS, 16)
	a = m.M
	b = m.StepsLeft
	eT = 1
	jt = m.G1
	if jt == eT {
		cR = aH
		cS = bv
		cT = bp
		cU = bq
		cV = eT
		goto k
	}
	ao = js
	goto cU
cV:
	m.StepsLeft = b - 1
	Fn4469(m)
	a = m.M
	b = m.StepsLeft
	eU = ao + 12
	jv = 0
	*(*uint8)(unsafe.Add(a, uint32(eU))) = uint8(jv)
	eV = ao + 4
	*(*int64)(unsafe.Add(a, uint32(eV))) = 0
	*(*int32)(unsafe.Add(a, uint32(aH))) = ao
	cO = eU
	cP = eV
	goto cW
cX:
	m.StepsLeft = b - 1
	jx = Fn4592(m, aG)
	a = m.M
	b = m.StepsLeft
	jy = m.G1
	if jy == 1 {
		cR = aH
		cS = ao
		cT = cO
		cU = cP
		cV = 2
		goto k
	}
	cQ = jx
	goto cY
cZ:
	*(*int32)(unsafe.Add(a, uint32(ao+8))) = aG
	*(*int32)(unsafe.Add(a, uint32(cP))) = cQ
	*(*uint8)(unsafe.Add(a, uint32(cO))) = uint8(cN)
	m.G0 = bt + 16
	eW = cQ
	goto u
V:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = cX
	cY = (z<<2 + 15) & -16
	cZ = aI - cY
	m.G0 = cZ
	if z != 0 {
		c6 = cY
		c7 = aI
		ap = cZ
		bx = cX
		goto p
	}
	D = z
	E = ah
	dn = cY
	do = aI
	aL = ai
	dp = aj
	aM = ak
	g = 0
	F = cZ
	e = cX
	goto as
X:
	e0 = 0
	jN = m.G1
	if jN == 2 {
		goto c0
	}
	c3 = z
	e2 = e0
c1:
	jU = m.G1
	if jU == 2 {
		goto c2
	}
	e3 = e0
c3:
	j1 = m.G1
	if j1 == 0 {
		goto c4
	}
	c4 = c3
	c5 = e2
c5:
	j4 = m.G1
	e4 = 0
	if base.B2i32(j4 == e4)|base.B2i32(e3 == e4) != 0 {
		goto c6
	}
c7:
	j6 = m.G1
	if j6 == 0 {
		goto c8
	}
c9:
	kg = m.G1
	if kg == 1 {
		h = z
		i = ah
		j = c0
		k = c1
		l = ai
		n = aj
		o = L
		p = ak
		q = az
		r = c2
		s = G
		t = am
		u = A
		v = B
		w = 2
		goto a
	}
	goto Y
c0:
	jO = m.G2
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = jQ - 8
	jR = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(jR)))
	jS = *(*int32)(unsafe.Add(a, uint32(e1)))
	jT = *(*int32)(unsafe.Add(a, uint32(e1)+4))
	c3 = jS
	e2 = jT
	goto c1
da:
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = 0
	j9 = m.G2
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = kb + 4
	kc = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = c4
	*(*int32)(unsafe.Add(a, uint32(e5)+4)) = c5
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf + 8
	goto c9
c2:
	jV = m.G2
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = jX - 4
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	e3 = j0
	goto c3
c4:
	j2 = m.G0
	bw = j2 - 16
	m.G0 = bw
	*(*int32)(unsafe.Add(a, uint32(bw))) = c3
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = 4
	j3 = *(*int32)(unsafe.Add(a, _consts[6]))
	c4 = j3
	c5 = bw
	goto c5
c6:
	m.StepsLeft = b - 1
	Fn3993(m, c4, 16959708, c5)
	a = m.M
	b = m.StepsLeft
	j5 = m.G1
	if j5 == 1 {
		goto da
	}
	goto c7
c8:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	e6 = 0
	e7 = e6
	e8 = z
	e9 = e6
	goto ab
ad:
	fd = *(*int32)(unsafe.Add(a, uint32(aq+aa)))
	C = fd
	c8 = base.B2i32(fd == 0)
	goto ae
af:
	if c8 != 0 {
		goto v
	}
	if C&3 != 0 {
		goto v
	}
	kl = *(*int32)(unsafe.Add(a, uint32(C)))
	ar = kl & 31
db:
	*(*int32)(unsafe.Add(a, uint32(aa+ap))) = ar
	bB = ar - 5
	switch bB {
	case 0:
		goto dc
	default:
		fh = aq
		fi = ar
		fj = bB
	case 5, 16:
		fn = by
		fo = aq
		fp = aa
		fq = ar
		fr = bB
		goto ak
	}
dd:
	km = *(*int32)(unsafe.Add(a, _consts[33]))
	if C == 0 {
		goto w
	}
	if C&3 != 0 {
		goto w
	}
	aK = C + 4
d:
	bC = *(*int32)(unsafe.Add(a, uint32(aK)))
	if bC == 0 {
		goto de
	}
	kn = int32(*(*uint16)(unsafe.Add(a, uint32(bC))))
	if kn&8220 != 0 {
		goto df
	}
	fm = bC
dg:
	da = fm
dh:
	*(*int32)(unsafe.Add(a, uint32(W))) = da
	db = da
	dc = fh
	bD = km
	dd = fi
	de = fj
	goto ag
di:
	fg = *(*int32)(unsafe.Add(a, uint32(bA<<2)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(aa+ap))) = fg
	fh = fg
	fi = bA
	fj = fe
	goto dd
v:
	bA = base.I32_rotl(C, int32(31))
	if uint32(bA) <= 5 {
		goto dj
	}
dk:
	ar = C&1 | 20
	goto db
dj:
	fe = int32(base.Ui32(int32(43))>>(uint(bA)%32)) & 1
	if fe != 0 {
		goto di
	}
	goto dk
dc:
	ff = *(*int32)(unsafe.Add(a, uint32(C+12)))
	df = by
	dg = aq
	dh = ff
	di = aa
	dj = ar
	dk = bB
	dl = aJ + ff
	goto an
w:
	switch C {
	case 0:
		aK = 18725124
		goto d
	default:
	case 2:
		goto dl
	case 6:
		goto dm
	}
	if C&1 != 0 {
		goto dn
	}
	fk = 18726620
do:
	aK = fk
	goto d
dm:
	aK = 18725120
	goto d
dl:
	aK = 18725116
	goto d
dn:
	fk = 18725052
	goto do
de:
	da = 0
	goto dh
df:
	fl = bC
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(fl+20)))
	ko = int32(*(*uint16)(unsafe.Add(a, uint32(c9))))
	if ko&8220 != 0 {
		fl = c9
		goto dp
	}
	fm = c9
	goto dg
ah:
	m.StepsLeft = b - 1
	Fn3993(m, bD, 16963766, W)
	a = m.M
	b = m.StepsLeft
	kq = m.G1
	if kq == 1 {
		h = db
		i = dc
		j = C
		k = bD
		l = bz
		n = dd
		o = L
		p = de
		q = aJ
		r = ap
		s = G
		t = bx
		u = A
		v = B
		w = 3
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	fs = aJ
	goto am
ao:
	ft = di + 4
	dm = bz - 1
	if dm != 0 {
		by = df
		aq = dg
		fa = dh
		aa = ft
		bz = dm
		fb = dj
		fc = dk
		aJ = dl
		goto ac
	}
	fu = ft
	fv = dm
	goto ap
aq:
	fw = bx
	goto ar
at:
	aN = 0
	kw = m.G1
	if kw == 2 {
		goto dq
	}
	I = c
	fx = aN
	fy = aN
	dq = aN
	dr = aN
dr:
	kG = m.G1
	if kG == 2 {
		goto ds
	}
	bE = aN
dt:
	kN = m.G1
	if kN == 0 {
		goto du
	}
	bF = fx
	bG = fy
dv:
	kO = m.G1
	if bG != 0 {
		goto dw
	}
	fA = 1
dx:
	if fA == 0 {
		ab = bF
		goto c
	}
	kP = m.G1
	fB = 0
	if base.B2i32(kP == fB)|base.B2i32(bE == fB) != 0 {
		goto dy
	}
dz:
	kR = m.G1
	if kR == 0 {
		goto dA
	}
	bH = bF
	ds = bG
	bI = dq
	bJ = dr
dB:
	kT = m.G1
	if kT == 0 {
		goto dC
	}
	bK = bH
	bL = ds
dD:
	kU = m.G1
	if bL != 0 {
		goto dE
	}
	fE = 1
dF:
	if fE != 0 {
		goto dG
	}
	dt = bK
dH:
	kY = m.G1
	if kY == 0 {
		goto dI
	}
	fI = dt
	fJ = bL
dJ:
	du = fI
	dv = fJ
dK:
	k1 = m.G1
	if base.B2i32(k1 == 0)|base.B2i32(bE == 2) != 0 {
		goto dL
	}
dM:
	k3 = m.G1
	if k3 == 0 {
		goto dN
	}
	fK = du
dO:
	ab = fK
c:
	k5 = m.G1
	fL = 3145728
	if base.B2i32(k5 == 0)&base.B2i32(ab&fL == fL) != 0 {
		goto dP
	}
x:
	lf = m.G1
	if lf == 1 {
		h = D
		i = E
		j = dn
		k = do
		l = aL
		n = dp
		o = L
		p = aM
		q = g
		r = F
		s = G
		t = e
		u = A
		v = B
		w = 4
		goto a
	}
	goto au
dq:
	kx = m.G2
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = kz - 20
	kA = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(kA)))
	kB = *(*int32)(unsafe.Add(a, uint32(aO)))
	kC = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	kD = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	kE = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	kF = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	I = kB
	fx = kF
	fy = kC
	dq = kE
	dr = kD
	goto dr
l:
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = dA
	k8 = m.G2
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = la + 4
	lb = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = I
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = dw
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = dx
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = dz
	*(*int32)(unsafe.Add(a, uint32(aP)+16)) = dy
	lc = m.G2
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = le + 20
	goto x
ds:
	kH = m.G2
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(kH))) = kJ - 4
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	bE = kM
	goto dt
du:
	fz = *(*int32)(unsafe.Add(a, uint32(I)))
	bF = fz
	bG = base.B2i32(fz&1074288640 == 0)
	goto dv
dw:
	fA = kO
	goto dx
dy:
	m.StepsLeft = b - 1
	Fn7531(m, I)
	a = m.M
	b = m.StepsLeft
	kQ = m.G1
	if kQ == 1 {
		dw = bF
		dx = bG
		dy = dq
		dz = dr
		dA = 0
		goto l
	}
	goto dz
dA:
	R = *(*int32)(unsafe.Add(a, uint32(I)))
	if R&8192 == 0 {
		ab = R
		goto c
	}
	if I == 0 {
		ab = R
		goto c
	}
	if I&3 != 0 {
		ab = R
		goto c
	}
	if R&1073745920 == 0 {
		ab = R
		goto c
	}
	kS = *(*int32)(unsafe.Add(a, uint32(I+12)))
	bH = R
	ds = 1
	bI = base.B2i32(uint32(R&532676608) < 12582912)
	bJ = kS
	goto dB
dC:
	if bI != 0 {
		du = bH
		dv = ds
		goto dK
	}
	fC = 127
	fD = int32(uint32(bH)>>22) & fC
	bK = fD
	bL = base.B2i32(fD != fC)
	goto dD
dE:
	fE = kU
	goto dF
dG:
	kV = m.G1
	if base.B2i32(kV == 0)|base.B2i32(bE == 1) != 0 {
		goto dQ
	}
	fG = bK
dR:
	dt = fG
	goto dH
dQ:
	m.StepsLeft = b - 1
	kW = Fn3568(m, I)
	a = m.M
	b = m.StepsLeft
	fF = 1
	kX = m.G1
	if kX == fF {
		dw = bK
		dx = bL
		dy = bI
		dz = bJ
		dA = fF
		goto l
	}
	fG = kW
	goto dR
dI:
	m.StepsLeft = b - 1
	kZ = Fn3575(m, dt)
	a = m.M
	b = m.StepsLeft
	fH = kZ + 12
	k0 = *(*int32)(unsafe.Add(a, uint32(fH)))
	fI = fH
	fJ = k0
	goto dJ
dL:
	m.StepsLeft = b - 1
	Fn7521(m, I, bJ, 0, dv)
	a = m.M
	b = m.StepsLeft
	k2 = m.G1
	if k2 == 1 {
		dw = du
		dx = dv
		dy = bI
		dz = bJ
		dA = 2
		goto l
	}
	goto dM
dN:
	k4 = *(*int32)(unsafe.Add(a, uint32(I)))
	fK = k4
	goto dO
dP:
	*(*int32)(unsafe.Add(a, uint32(I))) = ab & -3145729
	goto x
av:
	fM = *(*int32)(unsafe.Add(a, uint32(c)))
	bM = base.B2i32(uint32(fM&532676608) < 12582912)
	bN = fM
	bO = 1
	goto aw
ax:
	if bM != 0 {
		fW = bM
		fX = bN
		J = bO
		goto aF
	}
	fN = 127
	fO = int32(uint32(bN)>>22) & fN
	bP = base.B2i32(fO != fN)
	bQ = fO
	goto ay
az:
	fP = li
	goto aA
aB:
	lj = m.G1
	if base.B2i32(lj == 0)|base.B2i32(d == 5) != 0 {
		goto dS
	}
	fQ = bQ
dT:
	bR = fQ
	goto aC
dS:
	m.StepsLeft = b - 1
	lk = Fn3568(m, c)
	a = m.M
	b = m.StepsLeft
	ll = m.G1
	if ll == 1 {
		h = D
		i = E
		j = bP
		k = bQ
		l = aL
		n = bO
		o = L
		p = aM
		q = g
		r = F
		s = G
		t = e
		u = A
		v = B
		w = 5
		goto a
	}
	fQ = lk
	goto dT
aD:
	fR = 0
	if bR < fR {
		dB = fR
		goto y
	}
	fS = bR & 16777215
	ln = *(*int32)(unsafe.Add(a, _consts[8]))
	if ln <= fS {
		dB = 0
		goto y
	}
	lo = *(*int32)(unsafe.Add(a, uint32(fS<<4)+uint32(_consts[9])))
	dB = lo
y:
	fT = dB + 12
	lp = *(*int32)(unsafe.Add(a, uint32(fT)))
	fU = fT
	fV = lp
	goto aE
aG:
	fY = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bS = base.B2i32(g^2147483647 < fY)
	aQ = fY
	goto aH
aI:
	if bS != 0 {
		d0 = bS
		d1 = aQ
		d2 = aL
		d3 = J
		d4 = L
		d5 = aM
		d6 = G
		d7 = A
		d8 = B
		goto br
	}
	fZ = aQ + g
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	f0 = aR & 8192
	if f0 == 0 {
		goto dU
	}
	if aR&1073745920 != 0 {
		bT = aQ
		goto z
	}
	lv = *(*int32)(unsafe.Add(a, uint32(c+20)))
	bT = lv
z:
	ac = fZ
	bU = bT
	bV = base.B2i32(fZ <= bT)
	bW = f0
	goto aJ
dU:
	if c == 0 {
		goto e
	}
	if c&3 != 0 {
		goto e
	}
	if aR&31 != 26 {
		goto e
	}
	if aR&118810 == 53274 {
		goto e
	}
	if aR&131072 != 0 {
		goto dV
	}
	f1 = 1610612736
dW:
	dC = f1
dX:
	f2 = 66584576
	if dC&f2 != f2 {
		goto dY
	}
	lt = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	lu = int32(*(*uint16)(unsafe.Add(a, uint32(lt+16))))
	f3 = lu
dZ:
	bT = f3 - J - 16
	goto z
e:
	ls = *(*int32)(unsafe.Add(a, uint32(c+8)))
	dC = ls
	goto dX
dV:
	f1 = 1879048193
	goto dW
dY:
	f3 = int32(uint32(dC)>>17)&508 + 12
	goto dZ
aK:
	if bV != 0 {
		cc = ac
		cd = bU
		ce = bV
		cf = J
		a3 = L
		a4 = bW
		cg = G
		O = A
		P = B
		goto f
	}
	if 1073741822 < ac {
		goto d0
	}
	bX = bU
d1:
	if bX < ac {
		goto d2
	}
	f5 = bX
d3:
	f6 = *(*int32)(unsafe.Add(a, uint32(c)))
	as = f6
	K = f5
	bY = f6 & 8192
	goto aL
d0:
	bX = ac
	goto d1
d2:
	f4 = bX
d4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dD = J + f4<<1
	if dD < ac {
		f4 = dD
		goto d4
	}
	f5 = dD
	goto d3
aM:
	if bY != 0 {
		aW = as
		gt = bY
		aX = J
		gu = L
		gv = bW
		goto aR
	}
	dE = K + J
	f7 = 0
	dF = c & 3
	dG = base.B2i32(c == f7) | base.B2i32(dF != f7)
	if dG != 0 {
		goto m
	}
	if as&31 != 26 {
		goto m
	}
	if as&118810 == 53274 {
		goto m
	}
	if as&131072 != 0 {
		goto d5
	}
	f8 = 1610612736
d6:
	dH = f8
d7:
	f9 = 66584576
	if dH&f9 != f9 {
		goto d8
	}
	lz = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	lA = int32(*(*uint16)(unsafe.Add(a, uint32(lz+16))))
	dI = lA
d9:
	ga = base.B2i32(dE <= dI-16)
	if dE <= dI-16 {
		cc = ga
		cd = K
		ce = dG
		cf = J
		a3 = dE
		a4 = dF
		cg = G
		O = A
		P = B
		goto f
	}
	dJ = ga
	bZ = dG
	aS = c + 16
	aT = dF
	goto aN
m:
	ly = *(*int32)(unsafe.Add(a, uint32(c+8)))
	dH = ly
	goto d7
d5:
	f8 = 1879048193
	goto d6
d8:
	dI = int32(uint32(dH)>>17)&508 + 12
	goto d9
aO:
	b0 = 0
	lC = m.G1
	if lC == 2 {
		goto ea
	}
	ad = K
	gb = b0
	gc = b0
	gd = b0
eb:
	lL = m.G1
	if lL == 2 {
		goto ec
	}
	b2 = b0
ed:
	lS = m.G1
	if lS == 0 {
		goto ee
	}
	dK = gb
	N = gc
	hF = 0
ef:
	lV = m.G1
	if lV == 0 {
		goto eg
	}
	dL = gd
eh:
	lX = m.G1
	gh = 0
	if base.B2i32(lX == gh)|base.B2i32(b2 == gh) != 0 {
		goto ei
	}
ej:
	lZ = m.G1
	if lZ == 0 {
		goto ek
	}
	b4 = dL
el:
	l3 = m.G1
	if base.B2i32(l3 == 0)|base.B2i32(b2 == 1) != 0 {
		goto em
	}
	dM = ad
en:
	l6 = m.G1
	if l6 == 0 {
		goto eo
	}
	gj = dM
	gk = b4
ep:
	l7 = m.G1
	if base.B2i32(l7 == 0)|base.B2i32(b2 == 2) != 0 {
		goto eq
	}
er:
	l9 = m.G1
	if l9 == 0 {
		goto es
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	mj = m.G1
	if mj == 1 {
		h = D
		i = E
		j = dJ
		k = K
		l = bZ
		n = J
		o = aS
		p = aT
		q = g
		r = F
		s = G
		t = e
		u = A
		v = B
		w = 6
		goto a
	}
	aU = gl
	goto aP
ea:
	lD = m.G2
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(lD))) = lF - 16
	lG = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(lG)))
	lH = *(*int32)(unsafe.Add(a, uint32(b1)))
	lI = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	lJ = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	lK = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	ad = lH
	gb = lK
	gc = lI
	gd = lJ
	goto eb
n:
	ma = m.G2
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	*(*int32)(unsafe.Add(a, uint32(mb))) = dP
	mc = m.G2
	md = m.G2
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	*(*int32)(unsafe.Add(a, uint32(mc))) = me + 4
	mf = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(mf)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = dN
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(b5)+8)) = dO
	*(*int32)(unsafe.Add(a, uint32(b5)+12)) = dK
	mg = m.G2
	mh = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	*(*int32)(unsafe.Add(a, uint32(mg))) = mi + 16
	gl = 0
	goto A
ec:
	lM = m.G2
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(lM))) = lO - 4
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	b2 = lR
	goto ed
ee:
	lT = m.G0
	ge = lT - 32
	m.G0 = ge
	lU = *(*int32)(unsafe.Add(a, _consts[6]))
	dK = lU
	N = ge
	hF = base.I64_extend_i32_u(ad)
	goto ef
eg:
	gf = base.I32_wrap_i64(hF)
	b3 = J + gf
	if uint32(gf) <= uint32(b3) {
		b4 = b3
		goto el
	}
	m.StepsLeft = b - 1
	lW = Fn4450(m)
	a = m.M
	b = m.StepsLeft
	if lW != 0 {
		gj = ad
		gk = b3
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(N+16))) = -1
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = J
	gg = 1
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = gg
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(N))) = gg
	dL = b3
	goto eh
ei:
	m.StepsLeft = b - 1
	Fn4451(m, dK, 16891142, N)
	a = m.M
	b = m.StepsLeft
	lY = m.G1
	if lY == 1 {
		dN = ad
		dO = dL
		dP = 0
		goto n
	}
	goto ej
ek:
	base.Wasm_trap_unreachable()
	for {
	}
em:
	m.StepsLeft = b - 1
	l4 = Fn4592(m, b4)
	a = m.M
	b = m.StepsLeft
	gi = 1
	l5 = m.G1
	if l5 == gi {
		dN = ad
		dO = b4
		dP = gi
		goto n
	}
	dM = l4
	goto en
eo:
	m.G0 = N + 32
	gl = dM
	goto A
eq:
	m.StepsLeft = b - 1
	Fn4452(m)
	a = m.M
	b = m.StepsLeft
	l8 = m.G1
	if l8 == 1 {
		dN = gj
		dO = gk
		dP = 2
		goto n
	}
	goto er
es:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b6&8192 != 0 {
		goto et
	}
	dQ = aS
eu:
	if bZ != 0 {
		goto o
	}
	if b6&31 != 26 {
		goto o
	}
	if b6&127002 == 53274 {
		goto o
	}
	if b6&131072 != 0 {
		goto ev
	}
	gm = 1610612736
ew:
	dR = gm
ex:
	gn = *(*int32)(unsafe.Add(a, uint32(c+12)))
	gp = 66584576
	if dR&gp != gp {
		goto ey
	}
	mn = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	mo = int32(*(*uint16)(unsafe.Add(a, uint32(mn+16))))
	gq = mo
ez:
	aV = gq - 16
	mp = base.B2i32(aV == 0)
	if aV == 0 {
		dS = mp
		goto B
	}
	gr = base.B2i32(aV == 0)
	if aV == 0 {
		dS = gr
		goto B
	}
	base.MemoryCopy(m, aU, dQ, aV)
	dS = gr
B:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = gn
	*(*int32)(unsafe.Add(a, uint32(c+16))) = aU
	if c == 0 {
		goto C
	}
	if aT != 0 {
		goto C
	}
	mq = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = mq&-405505 | 8192
C:
	gs = c + 20
	*(*int32)(unsafe.Add(a, uint32(gs))) = K
	cc = gs
	cd = K
	ce = gn
	cf = aU
	a3 = dQ
	a4 = aT
	cg = dS
	O = A
	P = B
	goto f
et:
	ml = *(*int32)(unsafe.Add(a, uint32(aS)))
	dQ = ml
	goto eu
o:
	mm = *(*int32)(unsafe.Add(a, uint32(c+8)))
	dR = mm
	goto ex
ev:
	gm = 1879048193
	goto ew
ey:
	gq = int32(uint32(dR)>>17)&508 + 12
	goto ez
aS:
	gw = c + 20
	ms = *(*int32)(unsafe.Add(a, uint32(gw)))
	gx = c + 16
	mt = *(*int32)(unsafe.Add(a, uint32(gx)))
	dT = 1
	aY = ms
	aZ = gw
	a0 = gx
	a1 = mt
	a2 = base.B2i32(uint32(aW&532676608) < 12582912)
	goto aT
aU:
	if a2 != 0 {
		gH = aW
		dV = dT
		goto a2
	}
	gy = 127
	gz = int32(uint32(aW)>>22) & gy
	b7 = gz
	b8 = base.B2i32(gz != gy)
	goto aV
aW:
	gA = mv
	goto aX
aY:
	mw = m.G1
	if base.B2i32(mw == 0)|base.B2i32(d == 7) != 0 {
		goto eA
	}
	gB = b7
eB:
	b9 = gB
	goto aZ
eA:
	m.StepsLeft = b - 1
	mx = Fn3568(m, c)
	a = m.M
	b = m.StepsLeft
	my = m.G1
	if my == 1 {
		h = D
		i = E
		j = b7
		k = K
		l = b8
		n = aX
		o = aY
		p = aZ
		q = g
		r = F
		s = a0
		t = e
		u = a1
		v = a2
		w = 7
		goto a
	}
	gB = mx
	goto eB
a0:
	gC = 0
	if b9 < gC {
		dU = gC
		goto D
	}
	gD = b9 & 16777215
	mA = *(*int32)(unsafe.Add(a, _consts[8]))
	if mA <= gD {
		dU = 0
		goto D
	}
	mB = *(*int32)(unsafe.Add(a, uint32(gD<<4)+uint32(_consts[9])))
	dU = mB
D:
	gE = dU + 12
	mC = *(*int32)(unsafe.Add(a, uint32(gE)))
	gF = gE
	gG = mC
	goto a1
a3:
	ca = K + aX
	cb = dV + aY
	goto a4
a5:
	m.StepsLeft = b - 1
	mF = Fn4610(m, a1, ca, cb)
	a = m.M
	b = m.StepsLeft
	mG = m.G1
	if mG == 1 {
		h = D
		i = E
		j = ca
		k = K
		l = cb
		n = aX
		o = aY
		p = aZ
		q = g
		r = F
		s = a0
		t = e
		u = a1
		v = a2
		w = 8
		goto a
	}
	dW = mF
	goto a6
a7:
	*(*int32)(unsafe.Add(a, uint32(aZ))) = K
	*(*int32)(unsafe.Add(a, uint32(a0))) = dW
	goto a8
a9:
	gI = c + 16
	gJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if gJ&8192 != 0 {
		goto eC
	}
	gK = gI
eD:
	dX = c + 12
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	gL = gK + dY
	mK = base.B2i32(e == 0)
	if e == 0 {
		ej = D
		a9 = gJ
		hh = mK
		cj = dY
		ag = gL
		ck = a3
		cl = a4
		ba = dX
		cm = O
		cn = P
		goto bE
	}
	gM = F
	gN = E
	gO = dY
	gP = gL
	gQ = D
	at = dX
	goto ba
eC:
	mJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = mJ
	goto eD
bc:
	mM = *(*int32)(unsafe.Add(a, uint32(ae)))
	mN = *(*int32)(unsafe.Add(a, uint32(S)))
	av = mN
	aw = mM - 5
	goto bd
be:
	switch aw {
	case 0:
		a6 = av
		gU = aw
		goto bn
	default:
		d9 = D
		ea = ae
		eb = S
		ec = av
		ed = T
		ee = aw
		ef = au
		eg = at
		eh = O
		ei = P
		goto bx
	case 5, 16:
	}
	goto bf
bg:
	m.StepsLeft = b - 1
	mQ = Fn5960(m, av, 511)
	a = m.M
	b = m.StepsLeft
	mR = m.G1
	if mR == 1 {
		h = D
		i = E
		j = ae
		k = S
		l = av
		n = T
		o = aw
		p = au
		q = g
		r = F
		s = at
		t = e
		u = O
		v = P
		w = 9
		goto a
	}
	af = mQ
	goto bh
bi:
	*(*int32)(unsafe.Add(a, uint32(S))) = af
	a5 = base.B2i32(af&1 == 0)
	goto bj
bk:
	mU = m.G1
	if base.B2i32(mU == 0)|base.B2i32(d == 10) != 0 {
		goto eE
	}
	gT = af
eF:
	dZ = gT
	goto bl
eE:
	m.StepsLeft = b - 1
	mV = Fn5901(m, af)
	a = m.M
	b = m.StepsLeft
	mW = m.G1
	if mW == 1 {
		h = D
		i = E
		j = ae
		k = S
		l = af
		n = T
		o = a5
		p = au
		q = g
		r = F
		s = at
		t = e
		u = O
		v = P
		w = 10
		goto a
	}
	gT = mV
	goto eF
bm:
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(dZ)
	a8 = 1
	ay = a5
	goto g
bo:
	gV = a6 + 16
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+1)))
	if mZ&32 != 0 {
		goto eG
	}
	a7 = gV
eH:
	ax = *(*int32)(unsafe.Add(a, uint32(a6+12)))
	if ax == 0 {
		a8 = ax
		ay = a7
		goto g
	}
	if ax == 0 {
		a8 = ax
		ay = a7
		goto g
	}
	base.MemoryCopy(m, T, a7, ax)
	gW = ax
	gX = a7
	goto bp
eG:
	m0 = *(*int32)(unsafe.Add(a, uint32(gV)))
	a7 = m0
	goto eH
bq:
	gY = 4
	gZ = S + gY
	g0 = ae + gY
	g1 = a8 + T
	ch = au - 1
	g2 = base.B2i32(ch == 0)
	if ch == 0 {
		g3 = D
		g4 = g0
		g5 = gZ
		g6 = g2
		g7 = g1
		g8 = ay
		g9 = ch
		ha = at
		hb = O
		hc = P
		goto bB
	}
	ae = g0
	S = gZ
	gR = g2
	T = g1
	gS = ay
	au = ch
	goto bb
bs:
	m3 = *(*int32)(unsafe.Add(a, _consts[6]))
	ci = m3
	goto bt
bu:
	m.StepsLeft = b - 1
	Fn3993(m, ci, 16862524, 0)
	a = m.M
	b = m.StepsLeft
	m5 = m.G1
	if m5 == 1 {
		h = ci
		i = E
		j = d0
		k = d1
		l = d2
		n = d3
		o = d4
		p = d5
		q = g
		r = F
		s = d6
		t = e
		u = d7
		v = d8
		w = 11
		goto a
	}
	goto bv
bw:
	base.Wasm_trap_unreachable()
	for {
	}
by:
	m.StepsLeft = b - 1
	Fn4013(m, 16898328, 0)
	a = m.M
	b = m.StepsLeft
	m8 = m.G1
	if m8 == 1 {
		h = d9
		i = E
		j = ea
		k = eb
		l = ec
		n = ed
		o = ee
		p = ef
		q = g
		r = F
		s = eg
		t = e
		u = eh
		v = ei
		w = 12
		goto a
	}
	goto bz
bA:
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	hd = c + 12
	nb = *(*int32)(unsafe.Add(a, uint32(hd)))
	nc = *(*int32)(unsafe.Add(a, uint32(c)))
	he = nc
	hf = hd
	hg = nb
	goto bD
bF:
	*(*int32)(unsafe.Add(a, uint32(ba))) = cj + g
	co = base.B2i32(12582911 < uint32(a9&532676608))
	goto bG
bH:
	if co != 0 {
		hi = 127
		hj = int32(uint32(a9)>>22) & hi
		cp = base.B2i32(hj != hi)
		cq = hj
		goto bI
	}
	nf = 0
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(nf)
	cs = a9
	ct = co
	goto h
bJ:
	hk = ng
	goto bK
bL:
	nh = m.G1
	if base.B2i32(nh == 0)|base.B2i32(d == 13) != 0 {
		goto eI
	}
	hl = cq
eJ:
	cr = hl
	goto bM
eI:
	m.StepsLeft = b - 1
	ni = Fn3568(m, c)
	a = m.M
	b = m.StepsLeft
	nj = m.G1
	if nj == 1 {
		h = ej
		i = E
		j = cp
		k = cq
		l = cj
		n = ag
		o = ck
		p = cl
		q = g
		r = F
		s = ba
		t = e
		u = cm
		v = cn
		w = 13
		goto a
	}
	hl = ni
	goto eJ
bN:
	hm = 0
	if cr < hm {
		ek = hm
		goto E
	}
	hn = cr & 16777215
	nl = *(*int32)(unsafe.Add(a, _consts[8]))
	if nl <= hn {
		ek = 0
		goto E
	}
	nm = *(*int32)(unsafe.Add(a, uint32(hn<<4)+uint32(_consts[9])))
	ek = nm
E:
	U = *(*int32)(unsafe.Add(a, uint32(ek+12)))
	nn = 0
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(nn)
	no = base.B2i32(U < 2)
	if U < 2 {
		cs = no
		ct = U
		goto h
	}
	ho = base.B2i32(U == 0)
	if U == 0 {
		cs = ho
		ct = U
		goto h
	}
	base.MemoryFill(m, ag, int32(0), U)
	hp = ho
	hq = U
	goto bO
bP:
	hr = *(*int32)(unsafe.Add(a, uint32(c)))
	hs = hr & 3145728
	el = hs
	bb = hr
	cu = base.B2i32(hs == 2097152)
	goto bQ
bR:
	if cu != 0 {
		es = bb
		goto ca
	}
	if el != 1048576 {
		cy = bb
		goto i
	}
	nr = base.B2i32(e == 0)
	if e == 0 {
		cy = bb
		goto i
	}
	ht = nr
	goto bS
bU:
	nt = *(*int32)(unsafe.Add(a, uint32(bc)))
	nu = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = nu - 5
	V = nt
	goto bV
bW:
	switch be {
	case 0:
		em = be
		en = V
		goto b1
	default:
		eo = be
		ep = V
		goto b3
	case 5, 16:
	}
	bf = base.B2i32(V&1 == 0)
	goto bX
bY:
	nx = m.G1
	if base.B2i32(nx == 0)|base.B2i32(d == 14) != 0 {
		goto eK
	}
	hw = V
eL:
	cw = hw
	goto bZ
eK:
	m.StepsLeft = b - 1
	ny = Fn5901(m, V)
	a = m.M
	b = m.StepsLeft
	nz = m.G1
	if nz == 1 {
		h = cv
		i = bc
		j = bf
		k = V
		l = cu
		n = ag
		o = ck
		p = cl
		q = g
		r = bd
		s = ba
		t = e
		u = cm
		v = cn
		w = 14
		goto a
	}
	hw = ny
	goto eL
b0:
	hx = base.B2i32(127 < uint32(cw))
	if 127 < uint32(cw) {
		er = hx
		goto r
	}
	eq = bf
	cx = hx
	goto q
b2:
	hy = *(*int32)(unsafe.Add(a, uint32(en)))
	hz = base.B2i32(hy&3145728 == 1048576)
	if hy&3145728 == 1048576 {
		eq = em
		cx = hz
		goto q
	}
	er = hz
	goto r
b4:
	m.StepsLeft = b - 1
	Fn4013(m, 16898328, 0)
	a = m.M
	b = m.StepsLeft
	nD = m.G1
	if nD == 1 {
		h = cv
		i = bc
		j = eo
		k = ep
		l = cu
		n = ag
		o = ck
		p = cl
		q = g
		r = bd
		s = ba
		t = e
		u = cm
		v = cn
		w = 15
		goto a
	}
	goto b5
b6:
	base.Wasm_trap_unreachable()
	for {
	}
b7:
	hA = 4
	hB = cv - 1
	if hB != 0 {
		cv = hB
		bc = bc + hA
		hu = eq
		hv = cx
		bd = bd + hA
		goto bT
	}
	goto b8
b9:
	nH = *(*int32)(unsafe.Add(a, uint32(c)))
	cy = nH
	goto i
cb:
	*(*int32)(unsafe.Add(a, uint32(c))) = cy & -3145729
	goto s
cc:
	et = W + 12
	nL = *(*int32)(unsafe.Add(a, uint32(et)))
	if nL == 0 {
		goto F
	}
	hC = *(*int32)(unsafe.Add(a, uint32(et)))
	hD = 0
	*(*int32)(unsafe.Add(a, uint32(et))) = hD
	if hC == hD {
		goto F
	}
	hE = hC + 4
	nM = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int64)(unsafe.Add(a, uint32(hE))) = 0
	m.StepsLeft = b - 1
	Fn4615(m, nM)
	a = m.M
	b = m.StepsLeft
F:
	m.G0 = W + 16
	m.StepsLeft = b
	return c
}
func Fn8281(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, jt, ju, jv, jw, jx, E, jy, jz, jA, jB, jC, jD, jE, jF, jG int32
	var jH, ax, fG, e, J, fH, R, F, ay, ah, bi, jI, jJ, jK, jL, jM int32
	var jN, jO, g, jP, jQ, fI, az, c, jR, fJ, jS, fK, aA, jT, jU, jV int32
	var jW, jX, aB, jY, jZ, j0, j1, j2, K, aC, aD, fL, fM, j3, j4, j5 int32
	var j6, j7, j8, j9, bj, ka, kb, fN, ai, aE, kc, kd, fO, fP, da, aF int32
	var aG, ke, bk, db, dc, kf, fQ, kg, kh, fR, ki, fS, kj, bl, kk, aH int32
	var aI, aJ, kl, fT, km, kn, fU, fV, fW, ko, kp, kq, dd, kr, ks, kt int32
	var de, df, dg, dh, ku, kv, kw, kx, ky, kz, aK, kA, kB, kC, fX, kD int32
	var d, kE, bm, aL, kF, kG, fY, kH, fZ, kI, f0, bn, w, kJ, W, f1 int32
	var di, dj, f2, f3, f4, f5, bo, bp, aM, dk, kK, dl, kL, kM, kN, kO int32
	var kP, dm, kQ, kR, kS, aN, f6, f7, kT, kU, kV, kW, kX, kY, kZ, f8 int32
	var k0, f9, k1, bq, br, k2, ga, dn, k3, k4, X, k5, do, gb, k6, gc int32
	var gd, k7, k8, k9, la, lb, lc, dp, ld, le, lf, ge, lg, dq, lh, dr int32
	var bs, aj, aO, li, lj, lk, ll, lm, ln, lo, lp, Y, lq, lr, ls, lt int32
	var lu, lv, lw, gf, lx, gg, ly, ds, lz, gh, gi, lA, lB, lC, lD, lE int32
	var lF, lG, gj, lH, lI, lJ, lK, lL, dt, lM, du, lN, ak, lO, bt, lP int32
	var dv, lQ, lR, lS, lT, lU, bu, lV, lW, lX, lY, al, Z, gk, gl, lZ int32
	var l3, l4, l5, l6, l7, l8, aP, l9, ma, gm, A, bv, mb, gn, mc, gp int32
	var md, me, dw, mf, G, mg, aQ, mh, mi, mj, mk, gq, ml, dx, mm, aR int32
	var mn, bw, bx, mo, mp, mq, mr, ms, by, mt, gr, mu, mv, gs, dy, mw int32
	var bz, bA, bB, bC, mx, my, mz, mA, mB, mC, bD, mD, mE, mF, gt, mG int32
	var dz, mH, gu, dA, mI, dB, mJ, dC, mK, mL, mM, mN, mO, bE, mP, mQ int32
	var mR, mS, am, aa, gv, gw, mT, mU, mV, mW, mX, mY, mZ, aS, m0, m1 int32
	var gx, B, bF, m2, gy, m3, gz, m4, m5, dD, m6, H, m7, aT, m8, m9 int32
	var na, nb, gA, nc, dE, nd, aU, ne, bG, bH, nf, ng, nh, ni, nj, bI int32
	var nk, gB, nl, nm, gC, dF, nn, bJ, bK, bL, bM, no, np, nq, nr, ns int32
	var nt, bN, nu, nv, nw, gD, nx, gE, an, x, ao, f, ny, nz, bO, bP int32
	var bQ, nA, nB, nC, nD, gF, gG, gH, gI, gJ, ab, bR, u, bS, nE, dG int32
	var gK, gL, gM, gN, aV, dH, nF, dI, nG, nH, nI, nJ, nK, dJ, nL, nM int32
	var nN, aW, gO, gP, nO, nP, nQ, nR, nS, nT, nU, gQ, nV, gR, nW, bT int32
	var bU, nX, gS, dK, nY, nZ, ac, n0, dL, gT, n1, gU, gV, n2, n3, n4 int32
	var n5, n6, n7, dM, n8, n9, oa, gW, ob, dN, oc, dO, gX, od, gY, bV int32
	var bW, oe, gZ, of, og, g0, dP, t, oh, oi, bX, g1, g2, oj, ok, ol int32
	var g3, om, on, g4, dQ, oo, g5, op, aX, bY, oq, g6, or, dR, os, ot int32
	var ou, ov, ow, dS, ox, oy, oz, bZ, ap, g7, oA, oB, oC, oD, oE, oF int32
	var oG, g8, oH, oI, g9, aq, oJ, ha, oK, oL, S, oM, hb, hc, oN, oO int32
	var dT, hd, b0, dU, aY, dV, he, hf, oP, dW, oQ, hg, dX, oR, oS, oT int32
	var oU, oV, oW, dY, oX, oY, oZ, hh, o0, v, o1, o2, b1, o3, o4, dZ int32
	var hi, o5, hj, hk, hl, hm, hn, aZ, a0, ho, hp, ar, hq, b2, T, o6 int32
	var b3, o7, o8, o9, pa, pb, b4, pc, pd, pe, pf, b5, d0, hr, hs, pg int32
	var ph, pi, pj, pk, pl, pm, ht, pn, po, pp, d1, d2, pq, hu, pr, ps int32
	var hv, pt, pu, pv, pw, px, py, pz, b6, pA, pB, pC, hw, pD, as, pE int32
	var hx, pF, pG, d3, b7, pH, a1, pI, pJ, pK, pL, pM, L, pN, pO, pP int32
	var pQ, pR, pS, pT, pU, pV, a2, d4, d5, d6, d7, d8, hy, d9, ea, pW int32
	var pX, pY, pZ, p0, p1, p2, eb, p3, p4, ec, U, p5, hz, p6, p7, ed int32
	var p8, hA, hB, ad, hC, ee, ef, eg, p9, qa, eh, ei, ej, b8, ek, el int32
	var qb, qc, hD, qd, hE, qe, hF, hG, hH, hI, qf, qg, qh, qi, qj, qk int32
	var N, ql, qm, qn, hJ, qo, em, qp, hK, en, eo, ep, qq, b9, qr, eq int32
	var qs, qt, qu, qv, qw, ca, qx, qy, qz, qA, cb, er, hL, hM, qB, qC int32
	var qD, qE, qF, qG, qH, hN, qI, qJ, qK, es, et, qL, hO, qM, qN, hP int32
	var qO, qP, qQ, qR, qS, qT, qU, cc, qV, qW, qX, hQ, qY, hR, s, cd int32
	var V, O, qZ, q0, q1, q2, q3, q4, q5, q6, hS, q7, q8, ce, eu, q9 int32
	var ra, rb, rc, rd, re, rf, rg, hT, rh, ri, hU, rj, rk, rl, rm, rn int32
	var ro, rp, hV, rq, rr, rs, hW, rt, cf, ru, cg, rv, hX, hY, rw, rx int32
	var ry, ch, ci, rz, rA, rB, rC, rD, rE, ev, rF, rG, rH, cj, ew, ck int32
	var rI, rJ, rK, rL, rM, rN, rO, ex, rP, hZ, rQ, rR, rS, h0, rT, rU int32
	var h1, rV, rW, rX, rY, rZ, r0, ey, r1, r2, r3, h2, r4, h3, r5, r6 int32
	var r7, cl, a3, r8, r9, sa, sb, sc, sd, ez, se, sf, sg, cm, eA, cn int32
	var sh, si, sj, sk, sl, sm, sn, eB, so, h4, sp, sq, sr, h5, ss, st int32
	var h6, su, sv, sw, sx, sy, sz, eC, sA, sB, sC, h7, sD, eD, sE, co int32
	var at, sF, sG, cp, sH, sI, sJ, sK, sL, sM, eE, sN, sO, sP, cq, eF int32
	var cr, sQ, sR, sS, sT, sU, sV, sW, eG, sX, h8, sY, sZ, s0, h9, s1 int32
	var s2, ia, s3, s4, s5, s6, s7, s8, eH, s9, ta, tb, ib, tc, ic, td int32
	var te, cs, tf, tg, th, ti, tj, tk, eI, tl, tm, tn, ct, eJ, cu, to int32
	var tp, tq, tr, ts, tt, tu, eK, tv, id, tw, tx, ty, ie, tz, tA, ig int32
	var tB, tC, tD, tE, tF, tG, eL, tH, tI, tJ, ih, tK, ii, eM, cv, tL int32
	var cw, tM, ij, tN, ik, eN, il, im, tO, in, io, tP, a4, cx, a5, cy int32
	var tQ, eO, tR, tS, tT, tU, tV, cz, tW, tX, tY, tZ, cA, eP, ip, iq int32
	var t0, t1, t2, t3, t4, t5, t6, ir, t7, t8, t9, eQ, eR, ua, is, ub int32
	var uc, it, ud, ue, uf, ug, uh, ui, uj, cB, uk, ul, um, iu, un, cC int32
	var uo, up, uq, ur, us, ut, eS, uu, uv, uw, cD, eT, cE, ux, uy, uz int32
	var uA, uB, uC, uD, eU, uE, iv, uF, uG, uH, iw, uI, uJ, ix, uK, uL int32
	var uM, uN, uO, uP, eV, uQ, uR, uS, iy, uT, iz, iA, cF, eW, y, uU int32
	var uV, a6, uW, ae, uX, a7, uY, uZ, u0, u1, u2, a8, u3, u4, u5, u6 int32
	var u7, P, a9, ba, iB, iC, u8, u9, va, vb, vc, vd, ve, cG, vf, vg int32
	var iD, au, bb, vh, vi, iE, iF, eX, bc, bd, vj, cH, eY, eZ, vk, iG int32
	var vl, vm, iH, vn, iI, vo, cI, vp, be, bf, bg, vq, iJ, vr, vs, iK int32
	var iL, iM, vt, vu, vv, e0, vw, vx, vy, e1, e2, e3, e4, vz, vA, vB int32
	var vC, vD, vE, bh, vF, vG, vH, iN, vI, C, vJ, iO, cJ, D, vK, cK int32
	var vL, av, vM, vN, vO, vP, e5, vQ, e6, vR, vS, vT, e7, vU, e8, vV int32
	var vW, vX, iP, cL, vY, iQ, vZ, iR, iS, iT, af, v0, cM, ag, v1, v2 int32
	var v3, v4, cN, v5, v6, v7, v8, v9, wa, iU, wb, wc, cO, e9, wd, we int32
	var wf, wg, wh, wi, wj, wk, iV, wl, wm, iW, wn, wo, wp, wq, wr, ws int32
	var wt, iX, wu, wv, ww, iY, wx, fa, wy, cP, wz, wA, cQ, wB, wC, wD int32
	var wE, wF, wG, wH, wI, cR, wJ, wK, wL, wM, wN, wO, wP, wQ, iZ, i0 int32
	var i1, wR, wS, i2, wT, wU, wV, wW, wX, wY, i3, wZ, w0, w1, w2, w3 int32
	var i4, w4, i5, i6, cS, w5, w6, cT, w7, w8, w9, xa, xb, xc, fb, xd int32
	var xe, xf, cU, fc, cV, xg, xh, xi, xj, xk, xl, xm, fd, xn, i7, xo int32
	var xp, xq, i8, xr, xs, i9, xt, xu, xv, xw, xx, xy, fe, xz, xA, xB int32
	var ja, xC, jb, jc, cW, cX, jd, cY, xD, je, cZ, z, xE, jf, xF, jg int32
	var xG, ff, fg, fh, xH, fi, xI, xJ, xK, xL, xM, c0, xN, xO, xP, xQ int32
	var c1, fj, fk, fl, xR, xS, xT, xU, xV, xW, xX, xY, jh, ji, xZ, x0 int32
	var jj, x1, x2, x3, x4, x5, x6, x7, c2, x8, x9, ya, jk, yb, jl, c3 int32
	var aw, yc, yd, c4, ye, yf, yg, yh, yi, yj, fm, yk, yl, ym, c5, fn int32
	var c6, yn, yo, yp, yq, yr, ys, yt, fo, yu, jm, yv, yw, yx, jn, yy int32
	var yz, jo, yA, yB, yC, yD, yE, yF, fp, yG, yH, yI, jp, yJ, jq, yK int32
	var c7, fq, fr, fs, ft, fu, fv, fw, fx, yL, jr, yM, yN, fy, c8, fz int32
	var fA, fB, fC, c9, fD, fE, yO, js, yP, fF, yQ, yR, yS, h, i, j int32
	var k, l, n, o, p, q, r, yT, yU, yV, yW, yX, yY, I, yZ, y0 int32
	var y1 int32
	var y2 int64
	_, _, _, _, _, _, _ = rS, sr, s0, ty, uH, xq, yx
	Q = 0
	jt = m.G1
	if jt == 2 {
		goto af
	}
	ax = l0
	fG = l1
	e = l2
	J = Q
	fH = Q
	R = Q
	F = Q
	ay = Q
	ah = Q
	bi = Q
ag:
	jI = m.G1
	if jI == 2 {
		goto ah
	}
	g = Q
ai:
	jP = m.G1
	if jP == 0 {
		goto aj
	}
	az = fG
	c = fH
ak:
	jR = m.G1
	if az != 0 {
		goto al
	}
	fJ = 1
am:
	if fJ != 0 {
		goto an
	}
	c7 = ax
	fq = az
	fr = e
	fs = J
	ft = R
	fu = F
	fv = ay
	fw = ah
	fx = bi
ao:
	yL = m.G1
	if base.B2i32(yL == 0)|base.B2i32(g == 31) != 0 {
		goto ap
	}
aq:
	yN = m.G1
	if yN == 0 {
		goto ar
	}
	fy = c7
	c8 = fq
	fz = fr
	fA = fs
	fB = ft
	fC = fu
	c9 = fv
	fD = fw
	fE = fx
s:
	yO = m.G1
	if yO == 0 {
		goto as
	}
	fF = fy
at:
	yQ = m.G1
	if base.B2i32(yQ == 0)|base.B2i32(g == 32) != 0 {
		goto au
	}
av:
	yS = m.G1
	if yS == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw - 40
	jx = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(jx)))
	jy = *(*int32)(unsafe.Add(a, uint32(E)))
	jz = *(*int32)(unsafe.Add(a, uint32(E)+8))
	jA = *(*int32)(unsafe.Add(a, uint32(E)+12))
	jB = *(*int32)(unsafe.Add(a, uint32(E)+16))
	jC = *(*int32)(unsafe.Add(a, uint32(E)+20))
	jD = *(*int32)(unsafe.Add(a, uint32(E)+24))
	jE = *(*int32)(unsafe.Add(a, uint32(E)+28))
	jF = *(*int32)(unsafe.Add(a, uint32(E)+32))
	jG = *(*int32)(unsafe.Add(a, uint32(E)+36))
	jH = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ax = jy
	fG = jH
	e = jz
	J = jA
	fH = jB
	R = jC
	F = jD
	ay = jE
	ah = jF
	bi = jG
	goto ag
a:
	yT = m.G2
	yU = *(*int32)(unsafe.Add(a, uint32(yT)))
	*(*int32)(unsafe.Add(a, uint32(yU))) = r
	yV = m.G2
	yW = m.G2
	yX = *(*int32)(unsafe.Add(a, uint32(yW)))
	*(*int32)(unsafe.Add(a, uint32(yV))) = yX + 4
	yY = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(yY)))
	*(*int32)(unsafe.Add(a, uint32(I))) = h
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(I)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(I)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(I)+36)) = q
	yZ = m.G2
	y0 = m.G2
	y1 = *(*int32)(unsafe.Add(a, uint32(y0)))
	*(*int32)(unsafe.Add(a, uint32(yZ))) = y1 + 40
	m.StepsLeft = b
	return 0
ah:
	jJ = m.G2
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = jL - 4
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	g = jO
	goto ai
aj:
	jQ = m.G0
	fI = jQ - 96
	m.G0 = fI
	az = base.B2i32(2 <= uint32(ax))
	c = fI
	goto ak
al:
	fJ = jR
	goto am
an:
	jS = m.G1
	fK = 0
	if base.B2i32(jS == fK)|base.B2i32(g == fK) != 0 {
		goto ax
	}
	d = bi
ay:
	kE = m.G1
	if kE == 0 {
		goto az
	}
	bm = ax
	aL = az
aA:
	kF = m.G1
	if base.B2i32(kF == 0)|base.B2i32(g == 1) != 0 {
		goto aB
	}
	fZ = bm
aC:
	kI = m.G1
	if kI == 0 {
		goto aD
	}
	bn = fZ
	w = ay
aE:
	kJ = m.G1
	if kJ == 0 {
		goto aF
	}
	bo = bn
	bp = aL
	aM = R
	dk = ah
aG:
	kK = m.G1
	if base.B2i32(kK == 0)|base.B2i32(g == 2) != 0 {
		goto aH
	}
	dq = dk
aI:
	lh = m.G1
	if lh == 0 {
		an = bo
		x = bp
		ao = aM
		f = dq
		goto b
	}
	dr = bo
	bs = bp
	aj = aM
	aO = dq
aJ:
	li = m.G1
	if base.B2i32(li == 0)|base.B2i32(g == 3) != 0 {
		goto aK
	}
	du = dr
aL:
	lN = m.G1
	if lN != 0 {
		goto aM
	}
	ak = base.B2i32(du == 0)
aN:
	lO = m.G1
	if lO == 0 {
		goto aO
	}
	bt = bs
aP:
	lP = m.G1
	if base.B2i32(lP == 0)|base.B2i32(g == 4) != 0 {
		goto aQ
	}
	dz = aO
aR:
	mH = m.G1
	if mH == 0 {
		an = ak
		x = bt
		ao = aj
		f = dz
		goto b
	}
	gu = bt
	dA = dz
aS:
	mI = m.G1
	if mI != 0 {
		goto aT
	}
	dB = 1900
aU:
	mJ = m.G1
	if base.B2i32(mJ == 0)|base.B2i32(g == 5) != 0 {
		goto aV
	}
	gE = dA
aW:
	an = ak
	x = dB
	ao = aj
	f = gE
b:
	ny = m.G1
	if ny == 0 {
		goto aX
	}
	bO = an
	bP = J
	bQ = ao
aY:
	nA = m.G1
	if base.B2i32(nA == 0)|base.B2i32(g == 6) != 0 {
		goto aZ
	}
a0:
	nC = m.G1
	if nC == 0 {
		goto a1
	}
	ab = bO
	bR = bP
	u = bQ
	bS = F
a2:
	nE = m.G1
	if nE == 0 {
		goto a3
	}
	aV = bR
	dH = bS
a4:
	nF = m.G1
	if base.B2i32(nF == 0)|base.B2i32(g == 7) != 0 {
		goto a5
	}
	dN = dH
a6:
	oc = m.G1
	if oc == 0 {
		dP = aV
		t = dN
		goto t
	}
	dO = aV
	gX = dN
a7:
	od = m.G1
	if od == 0 {
		goto a8
	}
	bV = dO
	bW = gX
a9:
	oe = m.G1
	if base.B2i32(oe == 0)|base.B2i32(g == 8) != 0 {
		goto ba
	}
	g0 = bW
bb:
	dP = bV
	t = g0
t:
	oh = m.G1
	if oh == 0 {
		goto bc
	}
	aX = ab
	bY = dP
bd:
	oq = m.G1
	if aX != 0 {
		goto be
	}
	g6 = 1
bf:
	if g6 != 0 {
		goto bg
	}
	hK = aX
	en = x
	eo = bY
	ep = w
bh:
	qq = m.G1
	if qq != 0 {
		goto bi
	}
	b9 = c + 83
bj:
	qr = m.G1
	if base.B2i32(qr == 0)|base.B2i32(g == 12) != 0 {
		goto bk
	}
	hR = b9
bl:
	s = hR
	cd = en
	V = eo
	O = ep
bm:
	qZ = m.G1
	if base.B2i32(qZ == 0)|base.B2i32(g == 13) != 0 {
		goto bn
	}
bo:
	q1 = m.G1
	if base.B2i32(q1 == 0)|base.B2i32(g == 14) != 0 {
		goto bp
	}
	cf = cd
bq:
	ru = m.G1
	if ru == 0 {
		goto br
	}
	cg = cf
bs:
	rv = m.G1
	if rv == 0 {
		goto bt
	}
	ch = cg
	ci = V
bu:
	rz = m.G1
	if base.B2i32(rz == 0)|base.B2i32(g == 15) != 0 {
		goto bv
	}
	h3 = ch
bw:
	r5 = m.G1
	if r5 == 0 {
		goto bx
	}
	cl = h3
	a3 = ci
by:
	r8 = m.G1
	if base.B2i32(r8 == 0)|base.B2i32(g == 16) != 0 {
		goto bz
	}
	eD = cl
bA:
	sE = m.G1
	if sE == 0 {
		eM = eD
		cv = a3
		goto u
	}
	co = eD
	at = a3
g:
	sF = m.G1
	if sF == 0 {
		goto bB
	}
	cp = co
bC:
	sH = m.G1
	if base.B2i32(sH == 0)|base.B2i32(g == 17) != 0 {
		goto bD
	}
	ic = cp
bE:
	td = m.G1
	if td == 0 {
		goto bF
	}
	cs = ic
bG:
	tf = m.G1
	if base.B2i32(tf == 0)|base.B2i32(g == 18) != 0 {
		goto bH
	}
	ii = cs
bI:
	eM = ii
	cv = at
u:
	tL = m.G1
	if tL != 0 {
		goto bJ
	}
	cw = base.B2i32(u == 0)
bK:
	tM = m.G1
	if tM == 0 {
		goto bL
	}
	a4 = cw
	cx = cv
	a5 = u
	cy = O
bM:
	tQ = m.G1
	if base.B2i32(tQ == 0)|base.B2i32(g == 19) != 0 {
		goto bN
	}
	cC = cx
bO:
	uo = m.G1
	if base.B2i32(uo == 0)|base.B2i32(g == 20) != 0 {
		goto bP
	}
	iz = a4
bQ:
	iA = iz
	cF = cC
	eW = a5
	y = cy
bR:
	uU = m.G1
	if uU == 0 {
		goto bS
	}
	a6 = iA
bT:
	uW = m.G1
	if uW == 0 {
		goto bU
	}
	ae = eW
bV:
	uX = m.G1
	if base.B2i32(uX == 0)|base.B2i32(g == 21) != 0 {
		goto bW
	}
	C = t
bX:
	vJ = m.G1
	if vJ == 0 {
		goto bY
	}
	cJ = a6
	D = cF
bZ:
	vK = m.G1
	if vK == 0 {
		goto b0
	}
	cK = cJ
b1:
	vL = m.G1
	if vL == 0 {
		goto b2
	}
	av = cK
b3:
	vM = m.G1
	if vM == 0 {
		goto b4
	}
b5:
	vN = m.G1
	if base.B2i32(vN == 0)|base.B2i32(g == 22) != 0 {
		goto b6
	}
	e5 = av
b7:
	vQ = m.G1
	if vQ == 0 {
		cL = e5
		goto h
	}
	e6 = e5
b8:
	vR = m.G1
	if base.B2i32(vR == 0)|base.B2i32(g == 23) != 0 {
		goto b9
	}
	e7 = e6
ca:
	vU = m.G1
	if vU == 0 {
		cL = e7
		goto h
	}
	e8 = e7
cb:
	vV = m.G1
	if base.B2i32(vV == 0)|base.B2i32(g == 24) != 0 {
		goto cc
	}
	iP = e8
cd:
	cL = iP
h:
	vY = m.G1
	if vY == 0 {
		goto ce
	}
	iR = cL
	iS = ae
cf:
	iT = iR
	af = iS
cg:
	v0 = m.G1
	if v0 == 0 {
		goto ch
	}
	cM = iT
	ag = e
ci:
	v1 = m.G1
	if base.B2i32(v1 == 0)|base.B2i32(g == 25) != 0 {
		goto cj
	}
ck:
	v3 = m.G1
	if v3 == 0 {
		goto cl
	}
	cN = cM
cm:
	v5 = m.G1
	if base.B2i32(v5 == 0)|base.B2i32(g == 26) != 0 {
		goto cn
	}
	fa = cN
co:
	wy = m.G1
	if wy != 0 {
		goto cp
	}
	cP = base.B2i32(fa == 0)
cq:
	wz = m.G1
	if wz == 0 {
		goto cr
	}
	cQ = cP
cs:
	wB = m.G1
	if base.B2i32(wB == 0)|base.B2i32(g == 27) != 0 {
		goto ct
	}
	i5 = af
cu:
	i6 = cQ
	cS = i5
cv:
	w5 = m.G1
	if w5 == 0 {
		goto cw
	}
	cT = i6
cx:
	w7 = m.G1
	if base.B2i32(w7 == 0)|base.B2i32(g == 28) != 0 {
		goto cy
	}
	jb = cT
cz:
	jc = jb
	cW = ag
	cX = D
	jd = cS
	cY = C
cA:
	xD = m.G1
	if xD == 0 {
		goto cB
	}
	cZ = jc
	z = jd
cC:
	xE = m.G1
	if xE == 0 {
		goto cD
	}
	fh = cZ
cE:
	xH = m.G1
	if base.B2i32(xH == 0)|base.B2i32(g == 29) != 0 {
		goto cF
	}
	jl = z
cG:
	c3 = fh
	aw = jl
i:
	yc = m.G1
	if yc == 0 {
		goto cH
	}
	c4 = c3
cI:
	ye = m.G1
	if base.B2i32(ye == 0)|base.B2i32(g == 30) != 0 {
		goto cJ
	}
	jq = c4
cK:
	yK = m.G1
	if yK == 0 {
		goto cL
	}
	c7 = s
	fq = jq
	fr = cW
	fs = cX
	ft = aw
	fu = cY
	fv = y
	fw = f
	fx = d
	goto ao
ax:
	aA = 0
	jT = m.G1
	if jT == 2 {
		goto cM
	}
	K = e
	aC = aA
	aD = aA
	fL = aA
	fM = aA
cN:
	j3 = m.G1
	if j3 == 2 {
		goto cO
	}
	bj = aA
cP:
	ka = m.G1
	if ka == 0 {
		goto cQ
	}
	ai = fL
	aE = fM
cR:
	kc = m.G1
	if kc == 0 {
		goto cS
	}
	da = aC
	aF = aD
	aG = ai
cT:
	ke = m.G1
	if ke == 0 {
		goto cU
	}
	dc = da
cV:
	kf = m.G1
	fQ = 0
	if base.B2i32(kf == fQ)|base.B2i32(bj == fQ) != 0 {
		goto cW
	}
cX:
	kh = m.G1
	if kh == 0 {
		goto cY
	}
	fR = dc
cZ:
	ki = m.G1
	if ki == 0 {
		goto c0
	}
	aH = fR
	aI = aF
	aJ = aG
j:
	kl = m.G1
	if base.B2i32(kl == 0)|base.B2i32(bj == 1) != 0 {
		goto c1
	}
c2:
	kn = m.G1
	if kn == 0 {
		goto c3
	}
	fU = aH
	fV = aI
	fW = aJ
c4:
	ko = m.G1
	if ko == 0 {
		goto c5
	}
	dd = fU
c6:
	kr = m.G1
	if base.B2i32(kr == 0)|base.B2i32(bj == 2) != 0 {
		goto c7
	}
c8:
	kt = m.G1
	if kt == 0 {
		goto c9
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	kD = m.G1
	if kD == 1 {
		h = ax
		i = az
		j = e
		k = J
		l = R
		n = F
		o = ay
		p = ah
		q = bi
		r = 0
		goto a
	}
	d = fX
	goto ay
cM:
	jU = m.G2
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(jU))) = jW - 20
	jX = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(jX)))
	jY = *(*int32)(unsafe.Add(a, uint32(aB)))
	jZ = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	j0 = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	j1 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	j2 = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	K = jY
	aC = jZ
	aD = j2
	fL = j0
	fM = j1
	goto cN
k:
	ku = m.G2
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	*(*int32)(unsafe.Add(a, uint32(kv))) = dh
	kw = m.G2
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = ky + 4
	kz = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = K
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = de
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = dg
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = aE
	*(*int32)(unsafe.Add(a, uint32(aK)+16)) = df
	kA = m.G2
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = kC + 20
	fX = 0
	goto v
cO:
	j4 = m.G2
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = j6 - 4
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	bj = j9
	goto cP
cQ:
	kb = m.G0
	fN = kb - 16
	m.G0 = fN
	ai = base.B2i32(K == 0)
	aE = fN
	goto cR
cS:
	if ai != 0 {
		aH = aC
		aI = aD
		aJ = ai
		goto j
	}
	if K&3 != 0 {
		aH = aC
		aI = aD
		aJ = ai
		goto j
	}
	kd = *(*int32)(unsafe.Add(a, uint32(K)))
	if kd&31 != 12 {
		aH = aC
		aI = aD
		aJ = ai
		goto j
	}
	fO = *(*int32)(unsafe.Add(a, uint32(K+16)))
	fP = fO & -2
	da = fP
	aF = fO
	aG = fP
	goto cT
cU:
	bk = da
da:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bk == 18085776 {
		fR = bk
		goto cZ
	}
	db = *(*int32)(unsafe.Add(a, uint32(bk+52)))
	if db != 0 {
		bk = db
		goto da
	}
	dc = db
	goto cV
cW:
	m.StepsLeft = b - 1
	Fn4019(m, aG, 18085776)
	a = m.M
	b = m.StepsLeft
	kg = m.G1
	if kg == 1 {
		de = dc
		df = aF
		dg = aG
		dh = 0
		goto k
	}
	goto cX
cY:
	base.Wasm_trap_unreachable()
	for {
	}
c0:
	fS = K + 20
	if aF&1 == 0 {
		goto db
	}
	bl = fS
dc:
	kk = int32(*(*uint16)(unsafe.Add(a, uint32(bl+28))))
	if kk&14336 == 6144 {
		fU = bl
		fV = aF
		fW = aG
		goto c4
	}
	m.G0 = aE + 16
	fX = bl
	goto v
db:
	kj = *(*int32)(unsafe.Add(a, uint32(fS)))
	bl = kj
	goto dc
c1:
	m.StepsLeft = b - 1
	Fn4020(m, K, 16877298)
	a = m.M
	b = m.StepsLeft
	fT = 1
	km = m.G1
	if km == fT {
		de = aH
		df = aI
		dg = aJ
		dh = fT
		goto k
	}
	goto c2
c3:
	base.Wasm_trap_unreachable()
	for {
	}
c5:
	kp = *(*int32)(unsafe.Add(a, _consts[33]))
	m.StepsLeft = b - 1
	kq = Fn6057(m, K)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aE))) = kq
	dd = kp
	goto c6
c7:
	m.StepsLeft = b - 1
	Fn3993(m, dd, 16996176, aE)
	a = m.M
	b = m.StepsLeft
	ks = m.G1
	if ks == 1 {
		de = dd
		df = fV
		dg = fW
		dh = 2
		goto k
	}
	goto c8
c9:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	y2 = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = y2
	bm = c + 32
	aL = c + 56
	goto aA
aB:
	m.StepsLeft = b - 1
	kG = Fn8222(m, bm, aL)
	a = m.M
	b = m.StepsLeft
	fY = 1
	kH = m.G1
	if kH == fY {
		h = bm
		i = aL
		j = e
		k = J
		l = R
		n = F
		o = ay
		p = ah
		q = d
		r = fY
		goto a
	}
	fZ = kG
	goto aC
aD:
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bn = base.B2i32(f0&1 == 0)
	w = f0
	goto aE
aF:
	if bn != 0 {
		dr = bn
		bs = aL
		aj = R
		aO = ah
		goto aJ
	}
	W = w >> 1
	if 67436 <= W {
		goto dd
	}
	f1 = 2
	if 1899 < W {
		goto de
	}
	di = 1900
	dj = di - W
	f2 = 0
	f3 = base.B2i32(f2 <= W-1073743725)
	if f3 == f2 {
		goto df
	}
	bo = f3
	bp = di
	aM = dj
	dk = f1
	goto aG
dd:
	an = W
	x = 67435
	ao = R
	f = w - 134870
	goto b
de:
	an = W
	x = W
	ao = R
	f = f1
	goto b
df:
	f4 = 1
	f5 = dj << (uint(f4) % 32)
	an = f5
	x = di
	ao = dj
	f = f5 | f4
	goto b
aH:
	dl = 0
	kL = m.G1
	if kL == 2 {
		goto dg
	}
	aN = aM
	f6 = dl
	f7 = dl
dh:
	kT = m.G1
	if kT == 2 {
		goto di
	}
	f8 = dl
dj:
	k0 = m.G1
	if k0 == 0 {
		goto dk
	}
	bq = f6
	br = f7
dl:
	k2 = m.G1
	ga = 0
	if base.B2i32(k2 == ga)|base.B2i32(f8 == ga) != 0 {
		goto dm
	}
	X = bq
dn:
	k5 = m.G1
	if k5 == 0 {
		goto do
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	lg = m.G1
	if lg == 1 {
		h = bo
		i = bp
		j = e
		k = J
		l = aM
		n = F
		o = w
		p = dk
		q = d
		r = 2
		goto a
	}
	dq = ge
	goto aI
dg:
	kM = m.G2
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = kO - 12
	kP = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(kP)))
	kQ = *(*int32)(unsafe.Add(a, uint32(dm)))
	kR = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	kS = *(*int32)(unsafe.Add(a, uint32(dm)+8))
	aN = kQ
	f6 = kR
	f7 = kS
	goto dh
dp:
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = 0
	k9 = m.G2
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(k9))) = lb + 4
	lc = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = aN
	*(*int32)(unsafe.Add(a, uint32(dp)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(dp)+8)) = br
	ld = m.G2
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(ld))) = lf + 12
	ge = 0
	goto w
di:
	kU = m.G2
	kV = m.G2
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(kU))) = kW - 4
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	f8 = kZ
	goto dj
dk:
	f9 = aN >> 31
	k1 = *(*int32)(unsafe.Add(a, _consts[36]))
	bq = k1
	br = f9 ^ aN - f9
	goto dl
dm:
	dn = 1
	m.StepsLeft = b - 1
	k3 = Fn3252(m, bq, dn, dn)
	a = m.M
	b = m.StepsLeft
	k4 = m.G1
	if k4 == dn {
		goto dp
	}
	X = k3
	goto dn
do:
	do = *(*int32)(unsafe.Add(a, uint32(X)))
	if do&16384 != 0 {
		goto dq
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(X+16)))
	*(*int32)(unsafe.Add(a, uint32(k6))) = br
	gc = do
	gd = 1
dr:
	*(*int32)(unsafe.Add(a, uint32(X+12))) = gd
	if aN < 0 {
		goto ds
	}
dt:
	ge = X
	goto w
dq:
	gb = do&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(X))) = gb
	gc = gb
	gd = br
	goto dr
ds:
	*(*int32)(unsafe.Add(a, uint32(X))) = gc & -8193
	goto dt
aK:
	lj = m.G1
	if lj == 2 {
		goto du
	}
	Y = w
dv:
	lq = m.G1
	if lq == 2 {
		goto dw
	}
	gf = 0
dx:
	lx = m.G1
	if lx == 0 {
		goto dy
	}
	ds = Y
dz:
	lz = m.G1
	gh = 0
	if base.B2i32(lz == gh)|base.B2i32(gf == gh) != 0 {
		goto dA
	}
dB:
	lB = m.G1
	if lB == 0 {
		goto dC
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	lM = m.G1
	if lM == 1 {
		h = dr
		i = bs
		j = e
		k = J
		l = aj
		n = F
		o = w
		p = aO
		q = d
		r = 3
		goto a
	}
	du = dt
	goto aL
du:
	lk = m.G2
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = lm - 4
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	Y = lp
	goto dv
dD:
	lC = m.G2
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	*(*int32)(unsafe.Add(a, uint32(lD))) = gi
	lE = m.G2
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	gj = 4
	*(*int32)(unsafe.Add(a, uint32(lE))) = lG + gj
	lH = m.G2
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	*(*int32)(unsafe.Add(a, uint32(lI))) = ds
	lJ = m.G2
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lJ))) = lL + gj
	dt = 0
	goto l
dw:
	lr = m.G2
	ls = m.G2
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(lr))) = lt - 4
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	gf = lw
	goto dx
dy:
	if Y&1 != 0 {
		goto dE
	}
	if Y == 0 {
		goto m
	}
	if Y&2 != 0 {
		goto m
	}
	gg = *(*int32)(unsafe.Add(a, uint32(Y)))
	if gg&31 != 10 {
		goto m
	}
	dt = int32(uint32(gg&8192) >> 13)
	goto l
dE:
	dt = base.B2i32(1 < Y)
	goto l
m:
	ly = *(*int32)(unsafe.Add(a, _consts[33]))
	ds = ly
	goto dz
dA:
	gi = 0
	m.StepsLeft = b - 1
	Fn3993(m, ds, 16829718, gi)
	a = m.M
	b = m.StepsLeft
	lA = m.G1
	if lA == 1 {
		goto dD
	}
	goto dB
dC:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	ak = du
	goto aN
aO:
	if ak != 0 {
		gu = bs
		dA = aO
		goto aS
	}
	bt = 67435
	goto aP
aQ:
	dv = 0
	lQ = m.G1
	if lQ == 2 {
		goto dF
	}
	al = w
	Z = 134871
	gk = dv
	gl = dv
dG:
	lZ = m.G1
	if lZ == 2 {
		goto dH
	}
	aP = dv
dI:
	l9 = m.G1
	if l9 == 0 {
		goto dJ
	}
	A = gk
	bv = gl
dK:
	mb = m.G1
	if bv != 0 {
		goto dL
	}
	gn = 1
dM:
	if gn != 0 {
		goto dN
	}
	G = al
dO:
	mg = m.G1
	if mg != 0 {
		goto dP
	}
	aQ = base.B2i32(G == 0)
dQ:
	mh = m.G1
	if mh == 0 {
		goto dR
	}
dS:
	mj = m.G1
	if base.B2i32(mj == 0)|base.B2i32(aP == 1) != 0 {
		goto dT
	}
	dx = G
dU:
	mm = m.G1
	if mm == 0 {
		dy = dx
		goto x
	}
	aR = dx
n:
	mn = m.G1
	if mn == 0 {
		goto dV
	}
	bw = aR
	bx = Z
dW:
	mo = m.G1
	if base.B2i32(mo == 0)|base.B2i32(aP == 2) != 0 {
		goto dX
	}
dY:
	mq = m.G1
	if mq == 0 {
		goto dZ
	}
	by = bw
d0:
	mt = m.G1
	if base.B2i32(mt == 0)|base.B2i32(aP == 3) != 0 {
		goto d1
	}
	gs = by
d2:
	dy = gs
x:
	mw = m.G1
	if mw == 0 {
		goto d3
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	mG = m.G1
	if mG == 1 {
		h = ak
		i = bt
		j = e
		k = J
		l = aj
		n = F
		o = w
		p = aO
		q = d
		r = 4
		goto a
	}
	dz = gt
	goto aR
dF:
	lR = m.G2
	lS = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(lR))) = lT - 16
	lU = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(lU)))
	lV = *(*int32)(unsafe.Add(a, uint32(bu)))
	lW = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	lX = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	lY = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	al = lV
	Z = lY
	gk = lW
	gl = lX
	goto dG
c:
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(my))) = bC
	mz = m.G2
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	*(*int32)(unsafe.Add(a, uint32(mz))) = mB + 4
	mC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(mC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bz
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = bB
	mD = m.G2
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mD))) = mF + 16
	gt = 0
	goto y
dH:
	l3 = m.G2
	l4 = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = l5 - 4
	l6 = m.G2
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	aP = l8
	goto dI
dJ:
	ma = m.G0
	gm = ma - 16
	m.G0 = gm
	A = gm
	bv = base.B2i32(al&1 == 0)
	goto dK
dL:
	gn = mb
	goto dM
dN:
	mc = m.G1
	gp = 0
	if base.B2i32(mc == gp)|base.B2i32(aP == gp) != 0 {
		goto d4
	}
	dw = al
d5:
	mf = m.G1
	if mf == 0 {
		dy = dw
		goto x
	}
	G = dw
	goto dO
d4:
	m.StepsLeft = b - 1
	md = Fn5919(m, al, Z)
	a = m.M
	b = m.StepsLeft
	me = m.G1
	if me == 1 {
		bz = al
		bA = Z
		bB = bv
		bC = 0
		goto c
	}
	dw = md
	goto d5
dP:
	aQ = bv
	goto dQ
dR:
	if aQ != 0 {
		aR = G
		goto n
	}
	if G&2 != 0 {
		aR = G
		goto n
	}
	mi = *(*int32)(unsafe.Add(a, uint32(G)))
	if mi&31 != 10 {
		aR = G
		goto n
	}
	goto dS
dT:
	m.StepsLeft = b - 1
	mk = Fn3314(m, G, Z)
	a = m.M
	b = m.StepsLeft
	gq = 1
	ml = m.G1
	if ml == gq {
		bz = G
		bA = Z
		bB = aQ
		bC = gq
		goto c
	}
	dx = mk
	goto dU
dV:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = Z
	bw = A + 12
	bx = A + 8
	goto dW
dX:
	m.StepsLeft = b - 1
	Fn5883(m, bw, bx)
	a = m.M
	b = m.StepsLeft
	mp = m.G1
	if mp == 1 {
		bz = bw
		bA = bx
		bB = aQ
		bC = 2
		goto c
	}
	goto dY
dZ:
	mr = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(A))) = mr
	ms = *(*int32)(unsafe.Add(a, uint32(A)+12))
	by = ms
	goto d0
d1:
	gr = 1
	m.StepsLeft = b - 1
	mu = Fn8625(m, by, 45, gr, A)
	a = m.M
	b = m.StepsLeft
	mv = m.G1
	if mv == gr {
		bz = by
		bA = bx
		bB = aQ
		bC = 3
		goto c
	}
	gs = mu
	goto d2
d3:
	m.G0 = A + 16
	gt = dy
	goto y
aT:
	dB = gu
	goto aU
aV:
	dC = 0
	mK = m.G1
	if mK == 2 {
		goto d6
	}
	am = 3801
	aa = w
	gv = dC
	gw = dC
d7:
	mT = m.G1
	if mT == 2 {
		goto d8
	}
	aS = dC
d9:
	m0 = m.G1
	if m0 == 0 {
		goto ea
	}
	B = gv
	bF = gw
eb:
	m2 = m.G1
	if bF != 0 {
		goto ec
	}
	gy = 1
ed:
	if gy != 0 {
		goto ee
	}
	H = am
ef:
	m7 = m.G1
	if m7 != 0 {
		goto eg
	}
	aT = base.B2i32(H == 0)
eh:
	m8 = m.G1
	if m8 == 0 {
		goto ei
	}
ej:
	na = m.G1
	if base.B2i32(na == 0)|base.B2i32(aS == 1) != 0 {
		goto ek
	}
	dE = H
el:
	nd = m.G1
	if nd == 0 {
		dF = dE
		goto z
	}
	aU = dE
o:
	ne = m.G1
	if ne == 0 {
		goto em
	}
	bG = aU
	bH = aa
en:
	nf = m.G1
	if base.B2i32(nf == 0)|base.B2i32(aS == 2) != 0 {
		goto eo
	}
ep:
	nh = m.G1
	if nh == 0 {
		goto eq
	}
	bI = bG
er:
	nk = m.G1
	if base.B2i32(nk == 0)|base.B2i32(aS == 3) != 0 {
		goto es
	}
	gC = bI
et:
	dF = gC
z:
	nn = m.G1
	if nn == 0 {
		goto eu
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	nx = m.G1
	if nx == 1 {
		h = ak
		i = dB
		j = e
		k = J
		l = aj
		n = F
		o = w
		p = dA
		q = d
		r = 5
		goto a
	}
	gE = gD
	goto aW
d6:
	mL = m.G2
	mM = m.G2
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	*(*int32)(unsafe.Add(a, uint32(mL))) = mN - 16
	mO = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(mO)))
	mP = *(*int32)(unsafe.Add(a, uint32(bE)))
	mQ = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	mR = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	mS = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	am = mP
	aa = mS
	gv = mQ
	gw = mR
	goto d7
d:
	no = m.G2
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(np))) = bM
	nq = m.G2
	nr = m.G2
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	*(*int32)(unsafe.Add(a, uint32(nq))) = ns + 4
	nt = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(nt)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bJ
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = bK
	*(*int32)(unsafe.Add(a, uint32(bN)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(bN)+12)) = bL
	nu = m.G2
	nv = m.G2
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	*(*int32)(unsafe.Add(a, uint32(nu))) = nw + 16
	gD = 0
	goto A
d8:
	mU = m.G2
	mV = m.G2
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	*(*int32)(unsafe.Add(a, uint32(mU))) = mW - 4
	mX = m.G2
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	aS = mZ
	goto d9
ea:
	m1 = m.G0
	gx = m1 - 16
	m.G0 = gx
	B = gx
	bF = base.B2i32(am&1 == 0)
	goto eb
ec:
	gy = m2
	goto ed
ee:
	m3 = m.G1
	gz = 0
	if base.B2i32(m3 == gz)|base.B2i32(aS == gz) != 0 {
		goto ev
	}
	dD = am
ew:
	m6 = m.G1
	if m6 == 0 {
		dF = dD
		goto z
	}
	H = dD
	goto ef
ev:
	m.StepsLeft = b - 1
	m4 = Fn5919(m, am, aa)
	a = m.M
	b = m.StepsLeft
	m5 = m.G1
	if m5 == 1 {
		bJ = am
		bK = aa
		bL = bF
		bM = 0
		goto d
	}
	dD = m4
	goto ew
eg:
	aT = bF
	goto eh
ei:
	if aT != 0 {
		aU = H
		goto o
	}
	if H&2 != 0 {
		aU = H
		goto o
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if m9&31 != 10 {
		aU = H
		goto o
	}
	goto ej
ek:
	m.StepsLeft = b - 1
	nb = Fn3314(m, H, aa)
	a = m.M
	b = m.StepsLeft
	gA = 1
	nc = m.G1
	if nc == gA {
		bJ = H
		bK = aa
		bL = aT
		bM = gA
		goto d
	}
	dE = nb
	goto el
em:
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aU
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = aa
	bG = B + 12
	bH = B + 8
	goto en
eo:
	m.StepsLeft = b - 1
	Fn5883(m, bG, bH)
	a = m.M
	b = m.StepsLeft
	ng = m.G1
	if ng == 1 {
		bJ = bG
		bK = bH
		bL = aT
		bM = 2
		goto d
	}
	goto ep
eq:
	ni = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(B))) = ni
	nj = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bI = nj
	goto er
es:
	gB = 1
	m.StepsLeft = b - 1
	nl = Fn8625(m, bI, 45, gB, B)
	a = m.M
	b = m.StepsLeft
	nm = m.G1
	if nm == gB {
		bJ = bI
		bK = bH
		bL = aT
		bM = 3
		goto d
	}
	gC = nl
	goto et
eu:
	m.G0 = B + 16
	gD = dF
	goto A
aX:
	nz = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bO = nz
	bP = c + 48
	bQ = c + 52
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn8300(m, bO, 3, bP, bQ)
	a = m.M
	b = m.StepsLeft
	nB = m.G1
	if nB == 1 {
		h = bO
		i = x
		j = e
		k = bP
		l = bQ
		n = F
		o = w
		p = f
		q = d
		r = 6
		goto a
	}
	goto a0
a1:
	nD = *(*int32)(unsafe.Add(a, uint32(c)+48))
	gF = 1
	gG = nD >> (uint(gF) % 32)
	gH = 1000
	gI = base.I32_div_s(gG, gH)
	gJ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ab = gI
	bR = gJ
	u = gG - gI*gH
	bS = base.B2i32(gJ&gF == 0)
	goto a2
a3:
	if bS != 0 {
		dO = bR
		gX = bS
		goto a7
	}
	dG = u + bR>>1
	gK = 0
	gL = base.B2i32(dG+1073741824 < gK)
	if gL != gK {
		aV = dG
		dH = gL
		goto a4
	}
	gM = 1
	gN = dG << (uint(gM) % 32)
	dP = gN
	t = gN | gM
	goto t
a5:
	dI = 0
	nG = m.G1
	if nG == 2 {
		goto ex
	}
	aW = aV
	gO = dI
	gP = dI
ey:
	nO = m.G1
	if nO == 2 {
		goto ez
	}
	gQ = dI
eA:
	nV = m.G1
	if nV == 0 {
		goto eB
	}
	bT = gO
	bU = gP
eC:
	nX = m.G1
	gS = 0
	if base.B2i32(nX == gS)|base.B2i32(gQ == gS) != 0 {
		goto eD
	}
	ac = bT
eE:
	n0 = m.G1
	if n0 == 0 {
		goto eF
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	ob = m.G1
	if ob == 1 {
		h = ab
		i = x
		j = e
		k = aV
		l = u
		n = dH
		o = w
		p = f
		q = d
		r = 7
		goto a
	}
	dN = gW
	goto a6
ex:
	nH = m.G2
	nI = m.G2
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	*(*int32)(unsafe.Add(a, uint32(nH))) = nJ - 12
	nK = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(nK)))
	nL = *(*int32)(unsafe.Add(a, uint32(dJ)))
	nM = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	nN = *(*int32)(unsafe.Add(a, uint32(dJ)+8))
	aW = nL
	gO = nM
	gP = nN
	goto ey
eG:
	n2 = m.G2
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	*(*int32)(unsafe.Add(a, uint32(n3))) = 0
	n4 = m.G2
	n5 = m.G2
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	*(*int32)(unsafe.Add(a, uint32(n4))) = n6 + 4
	n7 = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(n7)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = aW
	*(*int32)(unsafe.Add(a, uint32(dM)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(dM)+8)) = bU
	n8 = m.G2
	n9 = m.G2
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	*(*int32)(unsafe.Add(a, uint32(n8))) = oa + 12
	gW = 0
	goto B
ez:
	nP = m.G2
	nQ = m.G2
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	*(*int32)(unsafe.Add(a, uint32(nP))) = nR - 4
	nS = m.G2
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	gQ = nU
	goto eA
eB:
	gR = aW >> 31
	nW = *(*int32)(unsafe.Add(a, _consts[36]))
	bT = nW
	bU = gR ^ aW - gR
	goto eC
eD:
	dK = 1
	m.StepsLeft = b - 1
	nY = Fn3252(m, bT, dK, dK)
	a = m.M
	b = m.StepsLeft
	nZ = m.G1
	if nZ == dK {
		goto eG
	}
	ac = nY
	goto eE
eF:
	dL = *(*int32)(unsafe.Add(a, uint32(ac)))
	if dL&16384 != 0 {
		goto eH
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(ac+16)))
	*(*int32)(unsafe.Add(a, uint32(n1))) = bU
	gU = dL
	gV = 1
eI:
	*(*int32)(unsafe.Add(a, uint32(ac+12))) = gV
	if aW < 0 {
		goto eJ
	}
eK:
	gW = ac
	goto B
eH:
	gT = dL&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(ac))) = gT
	gU = gT
	gV = bU
	goto eI
eJ:
	*(*int32)(unsafe.Add(a, uint32(ac))) = gU & -8193
	goto eK
a8:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dO
	gY = 1
	bV = u<<(uint(gY)%32) | gY
	bW = c + 16
	goto a9
ba:
	gZ = 1
	m.StepsLeft = b - 1
	of = Fn8625(m, bV, 43, gZ, bW)
	a = m.M
	b = m.StepsLeft
	og = m.G1
	if og == gZ {
		h = ab
		i = x
		j = e
		k = bV
		l = u
		n = bW
		o = w
		p = f
		q = d
		r = 8
		goto a
	}
	g0 = of
	goto bb
bc:
	oi = int32(*(*uint16)(unsafe.Add(a, uint32(d+28))))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+72))
	g1 = 8
	g2 = int32(uint32(bX)>>(uint(g1)%32)) & 992
	oj = g2 | int32(uint32(bX)>>18)&31
	*(*uint8)(unsafe.Add(a, uint32(c)+83)) = uint8(oj)
	*(*uint8)(unsafe.Add(a, uint32(c)+87)) = uint8(ab)
	ok = int32(uint32(ab) >> (uint(g1) % 32))
	*(*uint8)(unsafe.Add(a, uint32(c)+88)) = uint8(ok)
	ol = int32(*(*uint16)(unsafe.Add(a, uint32(c)+76)))
	g3 = bX<<3&-67108864 | ol&63<<20 | ab
	om = int32(uint32(g3) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(c)+90)) = uint8(om)
	on = int32(uint32(g3) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(c)+89)) = uint8(on)
	if oi&14336 == 2048 {
		goto eL
	}
	g4 = -2147483648
eM:
	dQ = bX<<1&15360 - 1024 | (x<<14 - 31129600 | g4)
	oo = int32(uint32(dQ) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(c)+86)) = uint8(oo)
	g5 = int32(uint32(dQ) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(c)+85)) = uint8(g5)
	op = int32(uint32(dQ|g2) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(c)+84)) = uint8(op)
	aX = base.B2i32(f == 2)
	bY = g5
	goto bd
eL:
	g4 = -1073741824
	goto eM
be:
	g6 = oq
	goto bf
bg:
	or = m.G1
	if base.B2i32(or == 0)|base.B2i32(g == 9) != 0 {
		goto eN
	}
	v = bY
eO:
	o1 = m.G1
	if o1 == 0 {
		goto eP
	}
	b2 = aX
	T = w
eQ:
	o6 = m.G1
	if base.B2i32(o6 == 0)|base.B2i32(g == 10) != 0 {
		goto eR
	}
	as = b2
eS:
	pE = m.G1
	if pE == 0 {
		goto eT
	}
	b7 = x
eU:
	pH = m.G1
	if base.B2i32(pH == 0)|base.B2i32(g == 11) != 0 {
		goto eV
	}
	em = b7
eW:
	qp = m.G1
	if qp == 0 {
		s = as
		cd = em
		V = v
		O = T
		goto bm
	}
	hK = as
	en = em
	eo = v
	ep = T
	goto bh
eN:
	dR = 0
	os = m.G1
	if os == 2 {
		goto eX
	}
	bZ = f
	ap = dR
	g7 = dR
eY:
	oA = m.G1
	if oA == 2 {
		goto eZ
	}
	g8 = dR
e0:
	oH = m.G1
	if oH == 0 {
		goto e1
	}
	aq = g7
e2:
	oJ = m.G1
	ha = 0
	if base.B2i32(oJ == ha)|base.B2i32(g8 == ha) != 0 {
		goto e3
	}
	S = bZ
e4:
	oM = m.G1
	if oM == 0 {
		goto e5
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	o0 = m.G1
	if o0 == 1 {
		h = aX
		i = x
		j = e
		k = bY
		l = u
		n = t
		o = w
		p = f
		q = d
		r = 9
		goto a
	}
	v = hh
	goto eO
eX:
	ot = m.G2
	ou = m.G2
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	*(*int32)(unsafe.Add(a, uint32(ot))) = ov - 12
	ow = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(ow)))
	ox = *(*int32)(unsafe.Add(a, uint32(dS)))
	oy = *(*int32)(unsafe.Add(a, uint32(dS)+8))
	oz = *(*int32)(unsafe.Add(a, uint32(dS)+4))
	bZ = ox
	ap = oz
	g7 = oy
	goto eY
e6:
	oR = m.G2
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	*(*int32)(unsafe.Add(a, uint32(oS))) = 0
	oT = m.G2
	oU = m.G2
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	*(*int32)(unsafe.Add(a, uint32(oT))) = oV + 4
	oW = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(oW)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = bZ
	*(*int32)(unsafe.Add(a, uint32(dY)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(dY)+8)) = aq
	oX = m.G2
	oY = m.G2
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)))
	*(*int32)(unsafe.Add(a, uint32(oX))) = oZ + 12
	hh = 0
	goto C
eZ:
	oB = m.G2
	oC = m.G2
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	*(*int32)(unsafe.Add(a, uint32(oB))) = oD - 4
	oE = m.G2
	oF = *(*int32)(unsafe.Add(a, uint32(oE)))
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	g8 = oG
	goto e0
e1:
	oI = m.G0
	g9 = oI - 16
	m.G0 = g9
	aq = g9
	goto e2
e3:
	m.StepsLeft = b - 1
	oK = Fn6098(m, bZ)
	a = m.M
	b = m.StepsLeft
	oL = m.G1
	if oL == 1 {
		goto e6
	}
	S = oK
	goto e4
e5:
	if S&1 != 0 {
		goto e7
	}
	hc = *(*int32)(unsafe.Add(a, uint32(S)))
	if hc&16384 == 0 {
		goto e8
	}
	dT = S + 12
	hd = int32(uint32(hc)>>15) & 511
e9:
	b0 = dT
	dU = hd<<2 + dT
fa:
	aY = dU
	dV = b0 - dU
fb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aY) <= uint32(b0) {
		goto fc
	}
	he = 4
	hf = aY - he
	oP = *(*int32)(unsafe.Add(a, uint32(hf)))
	if oP == 0 {
		aY = hf
		dV = dV + he
		goto fb
	}
fc:
	if aY == b0 {
		goto fd
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(aY-4)))
	hg = base.I32_clz(oQ)
	if ap != 0 {
		goto fe
	}
ff:
	dX = 0 - (dV + int32(uint32(hg)>>3))
D:
	m.G0 = aq + 16
	hh = dX
	goto C
e7:
	hb = S >> 31
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = S>>1 ^ hb - hb
	b0 = aq + 12
	dU = aq + 16
	goto fa
e8:
	oN = *(*int32)(unsafe.Add(a, uint32(S+16)))
	oO = *(*int32)(unsafe.Add(a, uint32(S+12)))
	dT = oN
	hd = oO
	goto e9
fd:
	dW = 0
	if ap == dW {
		dX = dW
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	dX = dW
	goto D
fe:
	*(*int32)(unsafe.Add(a, uint32(ap))) = hg & 7
	goto ff
eP:
	o2 = base.B2i32(v < 0)
	if v < 0 {
		fy = o2
		c8 = x
		fz = e
		fA = v
		fB = u
		fC = t
		c9 = w
		fD = f
		fE = d
		goto s
	}
	b1 = c + 91
	if v == 0 {
		goto fg
	}
	if uint32(v) <= 122 {
		goto fh
	}
	if uint32(v) <= 4294967172 {
		goto fi
	}
	o5 = v - 5
	*(*uint8)(unsafe.Add(a, uint32(b1))) = uint8(o5)
	ar = 1
p:
	if ar < 0 {
		fy = ar
		c8 = x
		fz = e
		fA = v
		fB = u
		fC = t
		c9 = w
		fD = f
		fE = d
		goto s
	}
	hq = ar + 8
	b2 = hq + v
	T = hq
	goto eQ
fg:
	o3 = 0
	*(*uint8)(unsafe.Add(a, uint32(b1))) = uint8(o3)
	ar = 1
	goto p
fh:
	o4 = v + 5
	*(*uint8)(unsafe.Add(a, uint32(b1))) = uint8(o4)
	ar = 1
	goto p
E:
	*(*uint8)(unsafe.Add(a, uint32(b1))) = uint8(hp)
	ar = ho + 1
	goto p
e:
	ho = a0
	hp = 0 - a0
	goto E
f:
	ho = aZ
	hp = aZ
	goto E
fj:
	hj = 2
	*(*uint8)(unsafe.Add(a, uint32(c+93))) = uint8(hi)
	hk = v >> 16
	switch hk + 1 {
	case 0:
		a0 = hj
		goto e
	case 1:
		aZ = hj
		goto f
	default:
	}
	hl = 3
	*(*uint8)(unsafe.Add(a, uint32(c+94))) = uint8(hk)
	hm = v >> 24
	switch hm + 1 {
	case 0:
		a0 = hl
		goto e
	case 1:
		aZ = hl
		goto f
	default:
	}
	hn = 4
	*(*uint8)(unsafe.Add(a, uint32(c+95))) = uint8(hm)
	if v < 0 {
		a0 = hn
		goto e
	}
	aZ = hn
	goto f
fi:
	dZ = 1
	*(*uint8)(unsafe.Add(a, uint32(c+92))) = uint8(v)
	hi = v >> 8
	switch hi + dZ {
	case 0:
		a0 = dZ
		goto e
	case 1:
		aZ = dZ
		goto f
	default:
		goto fj
	}
eR:
	b3 = 0
	o7 = m.G1
	if o7 == 2 {
		goto fk
	}
	b5 = b3
	d0 = b2
	hr = b3
	hs = b3
fl:
	pg = m.G1
	if pg == 2 {
		goto fm
	}
	ht = b3
fn:
	pn = m.G1
	if pn == 0 {
		goto fo
	}
	d1 = hr
	d2 = hs
fp:
	pq = m.G1
	hu = 0
	if base.B2i32(pq == hu)|base.B2i32(ht == hu) != 0 {
		goto fq
	}
	hv = b5
fr:
	pt = m.G1
	if pt == 0 {
		goto fs
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	pD = m.G1
	if pD == 1 {
		h = b2
		i = x
		j = e
		k = v
		l = u
		n = t
		o = T
		p = f
		q = d
		r = 10
		goto a
	}
	as = hw
	goto eS
fk:
	o8 = m.G2
	o9 = m.G2
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	*(*int32)(unsafe.Add(a, uint32(o8))) = pa - 16
	pb = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(pb)))
	pc = *(*int32)(unsafe.Add(a, uint32(b4)))
	pd = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	pe = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	pf = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	b5 = pc
	d0 = pd
	hr = pf
	hs = pe
	goto fl
ft:
	pu = m.G2
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	*(*int32)(unsafe.Add(a, uint32(pv))) = 0
	pw = m.G2
	px = m.G2
	py = *(*int32)(unsafe.Add(a, uint32(px)))
	*(*int32)(unsafe.Add(a, uint32(pw))) = py + 4
	pz = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(pz)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b5
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = d0
	*(*int32)(unsafe.Add(a, uint32(b6)+8)) = d2
	*(*int32)(unsafe.Add(a, uint32(b6)+12)) = d1
	pA = m.G2
	pB = m.G2
	pC = *(*int32)(unsafe.Add(a, uint32(pB)))
	*(*int32)(unsafe.Add(a, uint32(pA))) = pC + 16
	hw = 0
	goto F
fm:
	ph = m.G2
	pi = m.G2
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	*(*int32)(unsafe.Add(a, uint32(ph))) = pj - 4
	pk = m.G2
	pl = *(*int32)(unsafe.Add(a, uint32(pk)))
	pm = *(*int32)(unsafe.Add(a, uint32(pl)))
	ht = pm
	goto fn
fo:
	po = *(*int32)(unsafe.Add(a, _consts[37]))
	pp = *(*int32)(unsafe.Add(a, _consts[0]))
	d1 = pp
	d2 = po
	goto fp
fq:
	m.StepsLeft = b - 1
	pr = Fn7527(m, d1, b5, d0, d2)
	a = m.M
	b = m.StepsLeft
	ps = m.G1
	if ps == 1 {
		goto ft
	}
	hv = pr
	goto fr
fs:
	hw = hv
	goto F
eT:
	hx = as + 16
	pF = int32(*(*uint8)(unsafe.Add(a, uint32(as)+1)))
	if pF&32 != 0 {
		goto fu
	}
	d3 = hx
fv:
	if T != 0 {
		goto fw
	}
fx:
	b7 = d3 + T
	goto eU
fu:
	pG = *(*int32)(unsafe.Add(a, uint32(hx)))
	d3 = pG
	goto fv
fw:
	base.MemoryCopy(m, d3, c+83, T)
	goto fx
eV:
	a1 = 0
	pI = m.G1
	if pI == 2 {
		goto fy
	}
	a2 = f
	d4 = b7
	d5 = v
	d6 = 1
	d7 = a1
	d8 = 34
	hy = a1
	d9 = a1
	ea = a1
fz:
	pW = m.G1
	if pW == 2 {
		goto fA
	}
	eb = a1
fB:
	p3 = m.G1
	if p3 == 0 {
		goto fC
	}
	U = hy
fD:
	p5 = m.G1
	hz = 0
	if base.B2i32(p5 == hz)|base.B2i32(eb == hz) != 0 {
		goto fE
	}
	ed = a2
fF:
	p8 = m.G1
	if p8 == 0 {
		goto fG
	}
	b8 = ed
	ek = d9
	el = ea
fH:
	qb = m.G1
	if base.B2i32(qb == 0)|base.B2i32(eb == 1) != 0 {
		goto fI
	}
	hE = b8
fJ:
	qe = m.G1
	if qe == 0 {
		goto fK
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	qo = m.G1
	if qo == 1 {
		h = as
		i = b7
		j = e
		k = v
		l = u
		n = t
		o = T
		p = f
		q = d
		r = 11
		goto a
	}
	em = hJ
	goto eW
fy:
	pJ = m.G2
	pK = m.G2
	pL = *(*int32)(unsafe.Add(a, uint32(pK)))
	*(*int32)(unsafe.Add(a, uint32(pJ))) = pL - 36
	pM = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(pM)))
	pN = *(*int32)(unsafe.Add(a, uint32(L)))
	pO = *(*int32)(unsafe.Add(a, uint32(L)+8))
	pP = *(*int32)(unsafe.Add(a, uint32(L)+12))
	pQ = *(*int32)(unsafe.Add(a, uint32(L)+16))
	pR = *(*int32)(unsafe.Add(a, uint32(L)+20))
	pS = *(*int32)(unsafe.Add(a, uint32(L)+24))
	pT = *(*int32)(unsafe.Add(a, uint32(L)+28))
	pU = *(*int32)(unsafe.Add(a, uint32(L)+32))
	pV = *(*int32)(unsafe.Add(a, uint32(L)+4))
	a2 = pN
	d4 = pV
	d5 = pO
	d6 = pP
	d7 = pQ
	d8 = pR
	hy = pS
	d9 = pT
	ea = pU
	goto fz
H:
	qf = m.G2
	qg = *(*int32)(unsafe.Add(a, uint32(qf)))
	*(*int32)(unsafe.Add(a, uint32(qg))) = hI
	qh = m.G2
	qi = m.G2
	qj = *(*int32)(unsafe.Add(a, uint32(qi)))
	*(*int32)(unsafe.Add(a, uint32(qh))) = qj + 4
	qk = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(qk)))
	*(*int32)(unsafe.Add(a, uint32(N))) = hF
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = d4
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = d5
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = d6
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = d7
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = d8
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = U
	*(*int32)(unsafe.Add(a, uint32(N)+28)) = hG
	*(*int32)(unsafe.Add(a, uint32(N)+32)) = hH
	ql = m.G2
	qm = m.G2
	qn = *(*int32)(unsafe.Add(a, uint32(qm)))
	*(*int32)(unsafe.Add(a, uint32(ql))) = qn + 36
	hJ = 0
	goto G
fA:
	pX = m.G2
	pY = m.G2
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)))
	*(*int32)(unsafe.Add(a, uint32(pX))) = pZ - 4
	p0 = m.G2
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)))
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)))
	eb = p2
	goto fB
fC:
	p4 = m.G0
	ec = p4 - 16
	m.G0 = ec
	*(*int32)(unsafe.Add(a, uint32(ec)+12)) = a2
	U = ec
	goto fD
fE:
	m.StepsLeft = b - 1
	p6 = Fn6098(m, a2)
	a = m.M
	b = m.StepsLeft
	p7 = m.G1
	if p7 == 1 {
		hF = a2
		hG = d9
		hH = ea
		hI = 0
		goto H
	}
	ed = p6
	goto fF
fG:
	hA = U + 12
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = hA
	*(*int32)(unsafe.Add(a, uint32(hA))) = ed
	hB = 1
	ad = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if ad&hB != 0 {
		goto fL
	}
	ef = *(*int32)(unsafe.Add(a, uint32(ad)))
	if ef&8192 != 0 {
		goto fM
	}
	eg = -1
fN:
	if ef&16384 == 0 {
		goto fO
	}
	eh = int32(uint32(ef)>>15) & 511
	ei = eg
	ej = ad + 12
I:
	b8 = ej
	ek = eh
	el = ei
	goto fH
fL:
	hC = 1
	ee = ad >> 31
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = ad>>(uint(hC)%32) ^ ee - ee
	eh = hB
	ei = ee | hC
	ej = U + 8
	goto I
fM:
	eg = 1
	goto fN
fO:
	p9 = *(*int32)(unsafe.Add(a, uint32(ad+12)))
	qa = *(*int32)(unsafe.Add(a, uint32(ad+16)))
	eh = p9
	ei = eg
	ej = qa
	goto I
fI:
	m.StepsLeft = b - 1
	qc = Fn3272(m, el, b8, ek, d4, d5, d6, d7, d8)
	a = m.M
	b = m.StepsLeft
	hD = 1
	qd = m.G1
	if qd == hD {
		hF = b8
		hG = ek
		hH = el
		hI = hD
		goto H
	}
	hE = qc
	goto fJ
fK:
	m.G0 = U + 16
	hJ = hE
	goto G
bi:
	b9 = hK
	goto bj
bk:
	eq = 0
	qs = m.G1
	if qs == 2 {
		goto fP
	}
	cb = b9
	er = 8
	hL = eq
	hM = eq
fQ:
	qB = m.G1
	if qB == 2 {
		goto fR
	}
	hN = eq
fS:
	qI = m.G1
	if qI == 0 {
		goto fT
	}
	es = hL
	et = hM
fU:
	qL = m.G1
	hO = 0
	if base.B2i32(qL == hO)|base.B2i32(hN == hO) != 0 {
		goto fV
	}
	hP = cb
fW:
	qO = m.G1
	if qO == 0 {
		goto fX
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	qY = m.G1
	if qY == 1 {
		h = b9
		i = en
		j = e
		k = eo
		l = u
		n = t
		o = ep
		p = f
		q = d
		r = 12
		goto a
	}
	hR = hQ
	goto bl
fP:
	qt = m.G2
	qu = m.G2
	qv = *(*int32)(unsafe.Add(a, uint32(qu)))
	*(*int32)(unsafe.Add(a, uint32(qt))) = qv - 16
	qw = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(qw)))
	qx = *(*int32)(unsafe.Add(a, uint32(ca)))
	qy = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	qz = *(*int32)(unsafe.Add(a, uint32(ca)+8))
	qA = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	cb = qx
	er = qy
	hL = qA
	hM = qz
	goto fQ
fY:
	qP = m.G2
	qQ = *(*int32)(unsafe.Add(a, uint32(qP)))
	*(*int32)(unsafe.Add(a, uint32(qQ))) = 0
	qR = m.G2
	qS = m.G2
	qT = *(*int32)(unsafe.Add(a, uint32(qS)))
	*(*int32)(unsafe.Add(a, uint32(qR))) = qT + 4
	qU = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(qU)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = cb
	*(*int32)(unsafe.Add(a, uint32(cc)+4)) = er
	*(*int32)(unsafe.Add(a, uint32(cc)+8)) = et
	*(*int32)(unsafe.Add(a, uint32(cc)+12)) = es
	qV = m.G2
	qW = m.G2
	qX = *(*int32)(unsafe.Add(a, uint32(qW)))
	*(*int32)(unsafe.Add(a, uint32(qV))) = qX + 16
	hQ = 0
	goto J
fR:
	qC = m.G2
	qD = m.G2
	qE = *(*int32)(unsafe.Add(a, uint32(qD)))
	*(*int32)(unsafe.Add(a, uint32(qC))) = qE - 4
	qF = m.G2
	qG = *(*int32)(unsafe.Add(a, uint32(qF)))
	qH = *(*int32)(unsafe.Add(a, uint32(qG)))
	hN = qH
	goto fS
fT:
	qJ = *(*int32)(unsafe.Add(a, _consts[37]))
	qK = *(*int32)(unsafe.Add(a, _consts[0]))
	es = qK
	et = qJ
	goto fU
fV:
	m.StepsLeft = b - 1
	qM = Fn7527(m, es, cb, er, et)
	a = m.M
	b = m.StepsLeft
	qN = m.G1
	if qN == 1 {
		goto fY
	}
	hP = qM
	goto fW
fX:
	hQ = hP
	goto J
bn:
	m.StepsLeft = b - 1
	Fn8509(m, s, e)
	a = m.M
	b = m.StepsLeft
	q0 = m.G1
	if q0 == 1 {
		h = s
		i = cd
		j = e
		k = V
		l = u
		n = t
		o = O
		p = f
		q = d
		r = 13
		goto a
	}
	goto bo
bp:
	q2 = m.G1
	if q2 == 2 {
		goto fZ
	}
	ce = t
	eu = 1
f0:
	q9 = m.G1
	ra = m.G1
	if ra == 2 {
		goto f1
	}
	hT = 0
f2:
	if base.B2i32(q9 == 0)|base.B2i32(hT == 0) != 0 {
		goto f3
	}
	hU = ce
f4:
	rj = m.G1
	if rj == 0 {
		goto f5
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	rt = m.G1
	if rt == 1 {
		h = s
		i = cd
		j = e
		k = V
		l = u
		n = t
		o = O
		p = f
		q = d
		r = 14
		goto a
	}
	cf = hW
	goto bq
fZ:
	q3 = m.G2
	q4 = m.G2
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)))
	*(*int32)(unsafe.Add(a, uint32(q3))) = q5 - 8
	q6 = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(q6)))
	q7 = *(*int32)(unsafe.Add(a, uint32(hS)))
	q8 = *(*int32)(unsafe.Add(a, uint32(hS)+4))
	ce = q7
	eu = q8
	goto f0
f6:
	rk = m.G2
	rl = *(*int32)(unsafe.Add(a, uint32(rk)))
	*(*int32)(unsafe.Add(a, uint32(rl))) = 0
	rm = m.G2
	rn = m.G2
	ro = *(*int32)(unsafe.Add(a, uint32(rn)))
	*(*int32)(unsafe.Add(a, uint32(rm))) = ro + 4
	rp = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(rp)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = ce
	*(*int32)(unsafe.Add(a, uint32(hV)+4)) = eu
	rq = m.G2
	rr = m.G2
	rs = *(*int32)(unsafe.Add(a, uint32(rr)))
	*(*int32)(unsafe.Add(a, uint32(rq))) = rs + 8
	hW = 0
	goto K
f1:
	rb = m.G2
	rc = m.G2
	rd = *(*int32)(unsafe.Add(a, uint32(rc)))
	*(*int32)(unsafe.Add(a, uint32(rb))) = rd - 4
	re = m.G2
	rf = *(*int32)(unsafe.Add(a, uint32(re)))
	rg = *(*int32)(unsafe.Add(a, uint32(rf)))
	hT = rg
	goto f2
f3:
	m.StepsLeft = b - 1
	rh = Fn3123(m, ce, eu)
	a = m.M
	b = m.StepsLeft
	ri = m.G1
	if ri == 1 {
		goto f6
	}
	hU = rh
	goto f4
f5:
	hW = hU
	goto K
br:
	if cf != 0 {
		eM = cf
		cv = V
		goto u
	}
	cg = base.B2i32(t == 0)
	goto bs
bt:
	if cg != 0 {
		co = cg
		at = V
		goto g
	}
	hX = t & 3
	if hX != 0 {
		co = hX
		at = V
		goto g
	}
	hY = *(*int32)(unsafe.Add(a, uint32(t)))
	rw = base.B2i32(hY&31 != 15)
	if hY&31 != 15 {
		co = rw
		at = V
		goto g
	}
	rx = *(*int32)(unsafe.Add(a, uint32(t+12)))
	ry = *(*int32)(unsafe.Add(a, _consts[38]))
	ch = ry
	ci = rx
	goto bu
bv:
	rA = m.G1
	if rA == 2 {
		goto f7
	}
	cj = s
	ew = ch
	ck = ci
f8:
	rI = m.G1
	if rI == 2 {
		goto f9
	}
	ex = 0
ga:
	rP = m.G1
	hZ = 0
	if base.B2i32(rP == hZ)|base.B2i32(ex == hZ) != 0 {
		goto gb
	}
gc:
	rR = m.G1
	if base.B2i32(rR == 0)|base.B2i32(ex == 1) != 0 {
		goto gd
	}
ge:
	rU = m.G1
	if rU == 0 {
		goto gf
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	r4 = m.G1
	if r4 == 1 {
		h = s
		i = ch
		j = e
		k = ci
		l = u
		n = t
		o = O
		p = f
		q = d
		r = 15
		goto a
	}
	h3 = h2
	goto bw
f7:
	rB = m.G2
	rC = m.G2
	rD = *(*int32)(unsafe.Add(a, uint32(rC)))
	*(*int32)(unsafe.Add(a, uint32(rB))) = rD - 12
	rE = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(rE)))
	rF = *(*int32)(unsafe.Add(a, uint32(ev)))
	rG = *(*int32)(unsafe.Add(a, uint32(ev)+4))
	rH = *(*int32)(unsafe.Add(a, uint32(ev)+8))
	cj = rF
	ew = rG
	ck = rH
	goto f8
M:
	rV = m.G2
	rW = *(*int32)(unsafe.Add(a, uint32(rV)))
	*(*int32)(unsafe.Add(a, uint32(rW))) = h1
	rX = m.G2
	rY = m.G2
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)))
	*(*int32)(unsafe.Add(a, uint32(rX))) = rZ + 4
	r0 = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(r0)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = cj
	*(*int32)(unsafe.Add(a, uint32(ey)+4)) = ew
	*(*int32)(unsafe.Add(a, uint32(ey)+8)) = ck
	r1 = m.G2
	r2 = m.G2
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)))
	*(*int32)(unsafe.Add(a, uint32(r1))) = r3 + 12
	h2 = 0
	goto L
f9:
	rJ = m.G2
	rK = m.G2
	rL = *(*int32)(unsafe.Add(a, uint32(rK)))
	*(*int32)(unsafe.Add(a, uint32(rJ))) = rL - 4
	rM = m.G2
	rN = *(*int32)(unsafe.Add(a, uint32(rM)))
	rO = *(*int32)(unsafe.Add(a, uint32(rN)))
	ex = rO
	goto ga
gb:
	m.StepsLeft = b - 1
	Fn8498(m, cj)
	a = m.M
	b = m.StepsLeft
	rQ = m.G1
	if rQ == 1 {
		h1 = 0
		goto M
	}
	goto gc
gd:
	m.StepsLeft = b - 1
	rS = Fn8501(m, cj, ew, ck)
	a = m.M
	b = m.StepsLeft
	h0 = 1
	rT = m.G1
	if rT == h0 {
		h1 = h0
		goto M
	}
	goto ge
gf:
	h2 = ck
	goto L
bx:
	r6 = *(*int32)(unsafe.Add(a, uint32(t+16)))
	r7 = *(*int32)(unsafe.Add(a, _consts[39]))
	cl = r7
	a3 = r6
	goto by
bz:
	r9 = m.G1
	if r9 == 2 {
		goto gg
	}
	cm = s
	eA = cl
	cn = a3
gh:
	sh = m.G1
	if sh == 2 {
		goto gi
	}
	eB = 0
gj:
	so = m.G1
	h4 = 0
	if base.B2i32(so == h4)|base.B2i32(eB == h4) != 0 {
		goto gk
	}
gl:
	sq = m.G1
	if base.B2i32(sq == 0)|base.B2i32(eB == 1) != 0 {
		goto gm
	}
gn:
	st = m.G1
	if st == 0 {
		goto gp
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	sD = m.G1
	if sD == 1 {
		h = s
		i = cl
		j = e
		k = a3
		l = u
		n = t
		o = O
		p = f
		q = d
		r = 16
		goto a
	}
	eD = h7
	goto bA
gg:
	sa = m.G2
	sb = m.G2
	sc = *(*int32)(unsafe.Add(a, uint32(sb)))
	*(*int32)(unsafe.Add(a, uint32(sa))) = sc - 12
	sd = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(sd)))
	se = *(*int32)(unsafe.Add(a, uint32(ez)))
	sf = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	sg = *(*int32)(unsafe.Add(a, uint32(ez)+8))
	cm = se
	eA = sf
	cn = sg
	goto gh
O:
	su = m.G2
	sv = *(*int32)(unsafe.Add(a, uint32(su)))
	*(*int32)(unsafe.Add(a, uint32(sv))) = h6
	sw = m.G2
	sx = m.G2
	sy = *(*int32)(unsafe.Add(a, uint32(sx)))
	*(*int32)(unsafe.Add(a, uint32(sw))) = sy + 4
	sz = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(sz)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = cm
	*(*int32)(unsafe.Add(a, uint32(eC)+4)) = eA
	*(*int32)(unsafe.Add(a, uint32(eC)+8)) = cn
	sA = m.G2
	sB = m.G2
	sC = *(*int32)(unsafe.Add(a, uint32(sB)))
	*(*int32)(unsafe.Add(a, uint32(sA))) = sC + 12
	h7 = 0
	goto N
gi:
	si = m.G2
	sj = m.G2
	sk = *(*int32)(unsafe.Add(a, uint32(sj)))
	*(*int32)(unsafe.Add(a, uint32(si))) = sk - 4
	sl = m.G2
	sm = *(*int32)(unsafe.Add(a, uint32(sl)))
	sn = *(*int32)(unsafe.Add(a, uint32(sm)))
	eB = sn
	goto gj
gk:
	m.StepsLeft = b - 1
	Fn8498(m, cm)
	a = m.M
	b = m.StepsLeft
	sp = m.G1
	if sp == 1 {
		h6 = 0
		goto O
	}
	goto gl
gm:
	m.StepsLeft = b - 1
	sr = Fn8501(m, cm, eA, cn)
	a = m.M
	b = m.StepsLeft
	h5 = 1
	ss = m.G1
	if ss == h5 {
		h6 = h5
		goto O
	}
	goto gn
gp:
	h7 = cn
	goto N
bB:
	sG = *(*int32)(unsafe.Add(a, _consts[38]))
	cp = sG
	goto bC
bD:
	sI = m.G1
	if sI == 2 {
		goto gq
	}
	cq = s
	eF = cp
	cr = t
gr:
	sQ = m.G1
	if sQ == 2 {
		goto gs
	}
	eG = 0
gt:
	sX = m.G1
	h8 = 0
	if base.B2i32(sX == h8)|base.B2i32(eG == h8) != 0 {
		goto gu
	}
gv:
	sZ = m.G1
	if base.B2i32(sZ == 0)|base.B2i32(eG == 1) != 0 {
		goto gw
	}
gx:
	s2 = m.G1
	if s2 == 0 {
		goto gy
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	tc = m.G1
	if tc == 1 {
		h = s
		i = cp
		j = e
		k = at
		l = u
		n = t
		o = O
		p = f
		q = d
		r = 17
		goto a
	}
	ic = ib
	goto bE
gq:
	sJ = m.G2
	sK = m.G2
	sL = *(*int32)(unsafe.Add(a, uint32(sK)))
	*(*int32)(unsafe.Add(a, uint32(sJ))) = sL - 12
	sM = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(sM)))
	sN = *(*int32)(unsafe.Add(a, uint32(eE)))
	sO = *(*int32)(unsafe.Add(a, uint32(eE)+4))
	sP = *(*int32)(unsafe.Add(a, uint32(eE)+8))
	cq = sN
	eF = sO
	cr = sP
	goto gr
Q:
	s3 = m.G2
	s4 = *(*int32)(unsafe.Add(a, uint32(s3)))
	*(*int32)(unsafe.Add(a, uint32(s4))) = ia
	s5 = m.G2
	s6 = m.G2
	s7 = *(*int32)(unsafe.Add(a, uint32(s6)))
	*(*int32)(unsafe.Add(a, uint32(s5))) = s7 + 4
	s8 = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(s8)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = cq
	*(*int32)(unsafe.Add(a, uint32(eH)+4)) = eF
	*(*int32)(unsafe.Add(a, uint32(eH)+8)) = cr
	s9 = m.G2
	ta = m.G2
	tb = *(*int32)(unsafe.Add(a, uint32(ta)))
	*(*int32)(unsafe.Add(a, uint32(s9))) = tb + 12
	ib = 0
	goto P
gs:
	sR = m.G2
	sS = m.G2
	sT = *(*int32)(unsafe.Add(a, uint32(sS)))
	*(*int32)(unsafe.Add(a, uint32(sR))) = sT - 4
	sU = m.G2
	sV = *(*int32)(unsafe.Add(a, uint32(sU)))
	sW = *(*int32)(unsafe.Add(a, uint32(sV)))
	eG = sW
	goto gt
gu:
	m.StepsLeft = b - 1
	Fn8498(m, cq)
	a = m.M
	b = m.StepsLeft
	sY = m.G1
	if sY == 1 {
		ia = 0
		goto Q
	}
	goto gv
gw:
	m.StepsLeft = b - 1
	s0 = Fn8501(m, cq, eF, cr)
	a = m.M
	b = m.StepsLeft
	h9 = 1
	s1 = m.G1
	if s1 == h9 {
		ia = h9
		goto Q
	}
	goto gx
gy:
	ib = cr
	goto P
bF:
	te = *(*int32)(unsafe.Add(a, _consts[39]))
	cs = te
	goto bG
bH:
	tg = m.G1
	if tg == 2 {
		goto gz
	}
	ct = s
	eJ = cs
	cu = 3
gA:
	to = m.G1
	if to == 2 {
		goto gB
	}
	eK = 0
gC:
	tv = m.G1
	id = 0
	if base.B2i32(tv == id)|base.B2i32(eK == id) != 0 {
		goto gD
	}
gE:
	tx = m.G1
	if base.B2i32(tx == 0)|base.B2i32(eK == 1) != 0 {
		goto gF
	}
gG:
	tA = m.G1
	if tA == 0 {
		goto gH
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	tK = m.G1
	if tK == 1 {
		h = s
		i = cs
		j = e
		k = at
		l = u
		n = t
		o = O
		p = f
		q = d
		r = 18
		goto a
	}
	ii = ih
	goto bI
gz:
	th = m.G2
	ti = m.G2
	tj = *(*int32)(unsafe.Add(a, uint32(ti)))
	*(*int32)(unsafe.Add(a, uint32(th))) = tj - 12
	tk = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(tk)))
	tl = *(*int32)(unsafe.Add(a, uint32(eI)))
	tm = *(*int32)(unsafe.Add(a, uint32(eI)+4))
	tn = *(*int32)(unsafe.Add(a, uint32(eI)+8))
	ct = tl
	eJ = tm
	cu = tn
	goto gA
S:
	tB = m.G2
	tC = *(*int32)(unsafe.Add(a, uint32(tB)))
	*(*int32)(unsafe.Add(a, uint32(tC))) = ig
	tD = m.G2
	tE = m.G2
	tF = *(*int32)(unsafe.Add(a, uint32(tE)))
	*(*int32)(unsafe.Add(a, uint32(tD))) = tF + 4
	tG = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(tG)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = ct
	*(*int32)(unsafe.Add(a, uint32(eL)+4)) = eJ
	*(*int32)(unsafe.Add(a, uint32(eL)+8)) = cu
	tH = m.G2
	tI = m.G2
	tJ = *(*int32)(unsafe.Add(a, uint32(tI)))
	*(*int32)(unsafe.Add(a, uint32(tH))) = tJ + 12
	ih = 0
	goto R
gB:
	tp = m.G2
	tq = m.G2
	tr = *(*int32)(unsafe.Add(a, uint32(tq)))
	*(*int32)(unsafe.Add(a, uint32(tp))) = tr - 4
	ts = m.G2
	tt = *(*int32)(unsafe.Add(a, uint32(ts)))
	tu = *(*int32)(unsafe.Add(a, uint32(tt)))
	eK = tu
	goto gC
gD:
	m.StepsLeft = b - 1
	Fn8498(m, ct)
	a = m.M
	b = m.StepsLeft
	tw = m.G1
	if tw == 1 {
		ig = 0
		goto S
	}
	goto gE
gF:
	m.StepsLeft = b - 1
	ty = Fn8501(m, ct, eJ, cu)
	a = m.M
	b = m.StepsLeft
	ie = 1
	tz = m.G1
	if tz == ie {
		ig = ie
		goto S
	}
	goto gG
gH:
	ih = cu
	goto R
bJ:
	cw = eM
	goto bK
bL:
	if cw != 0 {
		iA = cw
		cF = cv
		eW = u
		y = O
		goto bR
	}
	ij = base.I32_extend16_s(u)
	tN = base.I32_div_s(ij, int32(100))
	ik = 4
	eN = 10
	il = base.I32_div_s(ij, eN)
	im = base.I32_rem_s(base.I32_extend8_s(il), eN)
	tO = tN<<(uint(ik)%32) | im
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(tO)
	in = (u - il*eN) << (uint(ik) % 32)
	*(*uint8)(unsafe.Add(a, uint32(c)+45)) = uint8(in)
	if in&240 != 0 {
		goto gI
	}
	io = 1
gJ:
	tP = *(*int32)(unsafe.Add(a, _consts[40]))
	a4 = tP
	cx = c + 44
	a5 = io
	cy = im
	goto bM
gI:
	io = 2
	goto gJ
bN:
	eO = 0
	tR = m.G1
	if tR == 2 {
		goto gK
	}
	cA = cx
	eP = a5
	ip = eO
	iq = eO
gL:
	t0 = m.G1
	if t0 == 2 {
		goto gM
	}
	ir = eO
gN:
	t7 = m.G1
	if t7 == 0 {
		goto gO
	}
	eQ = ip
	eR = iq
gP:
	ua = m.G1
	is = 0
	if base.B2i32(ua == is)|base.B2i32(ir == is) != 0 {
		goto gQ
	}
	it = cA
gR:
	ud = m.G1
	if ud == 0 {
		goto gS
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	un = m.G1
	if un == 1 {
		h = s
		i = a4
		j = e
		k = cx
		l = a5
		n = t
		o = cy
		p = f
		q = d
		r = 19
		goto a
	}
	cC = iu
	goto bO
gK:
	tS = m.G2
	tT = m.G2
	tU = *(*int32)(unsafe.Add(a, uint32(tT)))
	*(*int32)(unsafe.Add(a, uint32(tS))) = tU - 16
	tV = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(tV)))
	tW = *(*int32)(unsafe.Add(a, uint32(cz)))
	tX = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	tY = *(*int32)(unsafe.Add(a, uint32(cz)+8))
	tZ = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	cA = tW
	eP = tX
	ip = tZ
	iq = tY
	goto gL
gT:
	ue = m.G2
	uf = *(*int32)(unsafe.Add(a, uint32(ue)))
	*(*int32)(unsafe.Add(a, uint32(uf))) = 0
	ug = m.G2
	uh = m.G2
	ui = *(*int32)(unsafe.Add(a, uint32(uh)))
	*(*int32)(unsafe.Add(a, uint32(ug))) = ui + 4
	uj = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(uj)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cA
	*(*int32)(unsafe.Add(a, uint32(cB)+4)) = eP
	*(*int32)(unsafe.Add(a, uint32(cB)+8)) = eR
	*(*int32)(unsafe.Add(a, uint32(cB)+12)) = eQ
	uk = m.G2
	ul = m.G2
	um = *(*int32)(unsafe.Add(a, uint32(ul)))
	*(*int32)(unsafe.Add(a, uint32(uk))) = um + 16
	iu = 0
	goto T
gM:
	t1 = m.G2
	t2 = m.G2
	t3 = *(*int32)(unsafe.Add(a, uint32(t2)))
	*(*int32)(unsafe.Add(a, uint32(t1))) = t3 - 4
	t4 = m.G2
	t5 = *(*int32)(unsafe.Add(a, uint32(t4)))
	t6 = *(*int32)(unsafe.Add(a, uint32(t5)))
	ir = t6
	goto gN
gO:
	t8 = *(*int32)(unsafe.Add(a, _consts[37]))
	t9 = *(*int32)(unsafe.Add(a, _consts[0]))
	eQ = t9
	eR = t8
	goto gP
gQ:
	m.StepsLeft = b - 1
	ub = Fn7527(m, eQ, cA, eP, eR)
	a = m.M
	b = m.StepsLeft
	uc = m.G1
	if uc == 1 {
		goto gT
	}
	it = ub
	goto gR
gS:
	iu = it
	goto T
bP:
	up = m.G1
	if up == 2 {
		goto gU
	}
	cD = s
	eT = a4
	cE = cC
gV:
	ux = m.G1
	if ux == 2 {
		goto gW
	}
	eU = 0
gX:
	uE = m.G1
	iv = 0
	if base.B2i32(uE == iv)|base.B2i32(eU == iv) != 0 {
		goto gY
	}
gZ:
	uG = m.G1
	if base.B2i32(uG == 0)|base.B2i32(eU == 1) != 0 {
		goto g0
	}
g1:
	uJ = m.G1
	if uJ == 0 {
		goto g2
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	uT = m.G1
	if uT == 1 {
		h = s
		i = a4
		j = e
		k = cC
		l = a5
		n = t
		o = cy
		p = f
		q = d
		r = 20
		goto a
	}
	iz = iy
	goto bQ
gU:
	uq = m.G2
	ur = m.G2
	us = *(*int32)(unsafe.Add(a, uint32(ur)))
	*(*int32)(unsafe.Add(a, uint32(uq))) = us - 12
	ut = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(ut)))
	uu = *(*int32)(unsafe.Add(a, uint32(eS)))
	uv = *(*int32)(unsafe.Add(a, uint32(eS)+4))
	uw = *(*int32)(unsafe.Add(a, uint32(eS)+8))
	cD = uu
	eT = uv
	cE = uw
	goto gV
V:
	uK = m.G2
	uL = *(*int32)(unsafe.Add(a, uint32(uK)))
	*(*int32)(unsafe.Add(a, uint32(uL))) = ix
	uM = m.G2
	uN = m.G2
	uO = *(*int32)(unsafe.Add(a, uint32(uN)))
	*(*int32)(unsafe.Add(a, uint32(uM))) = uO + 4
	uP = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(uP)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = cD
	*(*int32)(unsafe.Add(a, uint32(eV)+4)) = eT
	*(*int32)(unsafe.Add(a, uint32(eV)+8)) = cE
	uQ = m.G2
	uR = m.G2
	uS = *(*int32)(unsafe.Add(a, uint32(uR)))
	*(*int32)(unsafe.Add(a, uint32(uQ))) = uS + 12
	iy = 0
	goto U
gW:
	uy = m.G2
	uz = m.G2
	uA = *(*int32)(unsafe.Add(a, uint32(uz)))
	*(*int32)(unsafe.Add(a, uint32(uy))) = uA - 4
	uB = m.G2
	uC = *(*int32)(unsafe.Add(a, uint32(uB)))
	uD = *(*int32)(unsafe.Add(a, uint32(uC)))
	eU = uD
	goto gX
gY:
	m.StepsLeft = b - 1
	Fn8498(m, cD)
	a = m.M
	b = m.StepsLeft
	uF = m.G1
	if uF == 1 {
		ix = 0
		goto V
	}
	goto gZ
g0:
	m.StepsLeft = b - 1
	uH = Fn8501(m, cD, eT, cE)
	a = m.M
	b = m.StepsLeft
	iw = 1
	uI = m.G1
	if uI == iw {
		ix = iw
		goto V
	}
	goto g1
g2:
	iy = cE
	goto U
bS:
	uV = int32(*(*uint16)(unsafe.Add(a, uint32(d+28))))
	a6 = base.B2i32(uV&14336 == 2048)
	goto bT
bU:
	if a6 != 0 {
		jc = a6
		cW = e
		cX = cF
		jd = eW
		cY = t
		goto cA
	}
	ae = 1
	goto bV
bW:
	a7 = 0
	uY = m.G1
	if uY == 2 {
		goto g3
	}
	P = e
	a9 = a7
	ba = a7
	iB = a7
	iC = a7
g4:
	u8 = m.G1
	if u8 == 2 {
		goto g5
	}
	cG = a7
g6:
	vf = m.G1
	if vf == 0 {
		goto g7
	}
	au = iB
	bb = iC
g8:
	vh = m.G1
	if vh == 0 {
		goto g9
	}
	eX = a9
	bc = ba
	bd = au
ha:
	vj = m.G1
	if vj == 0 {
		goto hb
	}
	eZ = eX
hc:
	vk = m.G1
	iG = 0
	if base.B2i32(vk == iG)|base.B2i32(cG == iG) != 0 {
		goto hd
	}
he:
	vm = m.G1
	if vm == 0 {
		goto hf
	}
	iH = eZ
hg:
	vn = m.G1
	if vn == 0 {
		goto hh
	}
	be = iH
	bf = bc
	bg = bd
q:
	vq = m.G1
	if base.B2i32(vq == 0)|base.B2i32(cG == 1) != 0 {
		goto hi
	}
hj:
	vs = m.G1
	if vs == 0 {
		goto hk
	}
	iK = be
	iL = bf
	iM = bg
hl:
	vt = m.G1
	if vt == 0 {
		goto hm
	}
	e0 = iK
hn:
	vw = m.G1
	if base.B2i32(vw == 0)|base.B2i32(cG == 2) != 0 {
		goto ho
	}
hp:
	vy = m.G1
	if vy == 0 {
		goto hq
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	vI = m.G1
	if vI == 1 {
		h = s
		i = a6
		j = e
		k = cF
		l = ae
		n = t
		o = y
		p = f
		q = d
		r = 21
		goto a
	}
	C = iN
	goto bX
g3:
	uZ = m.G2
	u0 = m.G2
	u1 = *(*int32)(unsafe.Add(a, uint32(u0)))
	*(*int32)(unsafe.Add(a, uint32(uZ))) = u1 - 20
	u2 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(u2)))
	u3 = *(*int32)(unsafe.Add(a, uint32(a8)))
	u4 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	u5 = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	u6 = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	u7 = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	P = u3
	a9 = u4
	ba = u7
	iB = u5
	iC = u6
	goto g4
r:
	vz = m.G2
	vA = *(*int32)(unsafe.Add(a, uint32(vz)))
	*(*int32)(unsafe.Add(a, uint32(vA))) = e4
	vB = m.G2
	vC = m.G2
	vD = *(*int32)(unsafe.Add(a, uint32(vC)))
	*(*int32)(unsafe.Add(a, uint32(vB))) = vD + 4
	vE = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(vE)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = P
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = e1
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = e3
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = bb
	*(*int32)(unsafe.Add(a, uint32(bh)+16)) = e2
	vF = m.G2
	vG = m.G2
	vH = *(*int32)(unsafe.Add(a, uint32(vG)))
	*(*int32)(unsafe.Add(a, uint32(vF))) = vH + 20
	iN = 0
	goto W
g5:
	u9 = m.G2
	va = m.G2
	vb = *(*int32)(unsafe.Add(a, uint32(va)))
	*(*int32)(unsafe.Add(a, uint32(u9))) = vb - 4
	vc = m.G2
	vd = *(*int32)(unsafe.Add(a, uint32(vc)))
	ve = *(*int32)(unsafe.Add(a, uint32(vd)))
	cG = ve
	goto g6
g7:
	vg = m.G0
	iD = vg - 16
	m.G0 = iD
	au = base.B2i32(P == 0)
	bb = iD
	goto g8
g9:
	if au != 0 {
		be = a9
		bf = ba
		bg = au
		goto q
	}
	if P&3 != 0 {
		be = a9
		bf = ba
		bg = au
		goto q
	}
	vi = *(*int32)(unsafe.Add(a, uint32(P)))
	if vi&31 != 12 {
		be = a9
		bf = ba
		bg = au
		goto q
	}
	iE = *(*int32)(unsafe.Add(a, uint32(P+16)))
	iF = iE & -2
	eX = iF
	bc = iE
	bd = iF
	goto ha
hb:
	cH = eX
hr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cH == 18085776 {
		iH = cH
		goto hg
	}
	eY = *(*int32)(unsafe.Add(a, uint32(cH+52)))
	if eY != 0 {
		cH = eY
		goto hr
	}
	eZ = eY
	goto hc
hd:
	m.StepsLeft = b - 1
	Fn4019(m, bd, 18085776)
	a = m.M
	b = m.StepsLeft
	vl = m.G1
	if vl == 1 {
		e1 = eZ
		e2 = bc
		e3 = bd
		e4 = 0
		goto r
	}
	goto he
hf:
	base.Wasm_trap_unreachable()
	for {
	}
hh:
	iI = P + 20
	if bc&1 == 0 {
		goto hs
	}
	cI = iI
ht:
	vp = int32(*(*uint16)(unsafe.Add(a, uint32(cI+28))))
	if vp&14336 == 6144 {
		iK = cI
		iL = bc
		iM = bd
		goto hl
	}
	m.G0 = bb + 16
	iN = cI
	goto W
hs:
	vo = *(*int32)(unsafe.Add(a, uint32(iI)))
	cI = vo
	goto ht
hi:
	m.StepsLeft = b - 1
	Fn4020(m, P, 16877298)
	a = m.M
	b = m.StepsLeft
	iJ = 1
	vr = m.G1
	if vr == iJ {
		e1 = be
		e2 = bf
		e3 = bg
		e4 = iJ
		goto r
	}
	goto hj
hk:
	base.Wasm_trap_unreachable()
	for {
	}
hm:
	vu = *(*int32)(unsafe.Add(a, _consts[33]))
	m.StepsLeft = b - 1
	vv = Fn6057(m, P)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bb))) = vv
	e0 = vu
	goto hn
ho:
	m.StepsLeft = b - 1
	Fn3993(m, e0, 16996176, bb)
	a = m.M
	b = m.StepsLeft
	vx = m.G1
	if vx == 1 {
		e1 = e0
		e2 = iL
		e3 = iM
		e4 = 2
		goto r
	}
	goto hp
hq:
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	iO = int32(*(*uint16)(unsafe.Add(a, uint32(C+28))))
	cJ = base.B2i32(iO&14336 == 2048)
	D = iO
	goto bZ
b0:
	if cJ != 0 {
		iT = cJ
		af = ae
		goto cg
	}
	cK = D & 16384
	goto b1
b2:
	if cK != 0 {
		cL = cK
		goto h
	}
	av = int32(uint32(D)>>11)&7 - 1
	goto b3
b4:
	switch av {
	case 0:
	case 1:
		e6 = av
		goto b8
	default:
		e8 = av
		goto cb
	}
	goto b5
b6:
	m.StepsLeft = b - 1
	vO = Fn8215(m, e)
	a = m.M
	b = m.StepsLeft
	vP = m.G1
	if vP == 1 {
		h = s
		i = av
		j = e
		k = D
		l = ae
		n = C
		o = y
		p = f
		q = d
		r = 22
		goto a
	}
	e5 = vO
	goto b7
b9:
	m.StepsLeft = b - 1
	vS = Fn8232(m, e)
	a = m.M
	b = m.StepsLeft
	vT = m.G1
	if vT == 1 {
		h = s
		i = e6
		j = e
		k = D
		l = ae
		n = C
		o = y
		p = f
		q = d
		r = 23
		goto a
	}
	e7 = vS
	goto ca
cc:
	m.StepsLeft = b - 1
	vW = Fn8233(m, e)
	a = m.M
	b = m.StepsLeft
	vX = m.G1
	if vX == 1 {
		h = s
		i = e8
		j = e
		k = D
		l = ae
		n = C
		o = y
		p = f
		q = d
		r = 24
		goto a
	}
	iP = vW
	goto cd
ce:
	iQ = C + 16
	vZ = *(*int32)(unsafe.Add(a, uint32(iQ)))
	iR = iQ
	iS = vZ
	goto cf
ch:
	cM = c + 44
	ag = c + 40
	goto ci
cj:
	m.StepsLeft = b - 1
	Fn8300(m, af, 3, cM, ag)
	a = m.M
	b = m.StepsLeft
	v2 = m.G1
	if v2 == 1 {
		h = s
		i = cM
		j = ag
		k = D
		l = af
		n = C
		o = y
		p = f
		q = d
		r = 25
		goto a
	}
	goto ck
cl:
	v4 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cN = v4
	goto cm
cn:
	v6 = m.G1
	if v6 == 2 {
		goto hu
	}
	cO = cN
	e9 = 1
hv:
	wd = m.G1
	we = m.G1
	if we == 2 {
		goto hw
	}
	iV = 0
hx:
	if base.B2i32(wd == 0)|base.B2i32(iV == 0) != 0 {
		goto hy
	}
	iW = cO
hz:
	wn = m.G1
	if wn == 0 {
		goto hA
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	wx = m.G1
	if wx == 1 {
		h = s
		i = cN
		j = ag
		k = D
		l = af
		n = C
		o = y
		p = f
		q = d
		r = 26
		goto a
	}
	fa = iY
	goto co
hu:
	v7 = m.G2
	v8 = m.G2
	v9 = *(*int32)(unsafe.Add(a, uint32(v8)))
	*(*int32)(unsafe.Add(a, uint32(v7))) = v9 - 8
	wa = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(wa)))
	wb = *(*int32)(unsafe.Add(a, uint32(iU)))
	wc = *(*int32)(unsafe.Add(a, uint32(iU)+4))
	cO = wb
	e9 = wc
	goto hv
hB:
	wo = m.G2
	wp = *(*int32)(unsafe.Add(a, uint32(wo)))
	*(*int32)(unsafe.Add(a, uint32(wp))) = 0
	wq = m.G2
	wr = m.G2
	ws = *(*int32)(unsafe.Add(a, uint32(wr)))
	*(*int32)(unsafe.Add(a, uint32(wq))) = ws + 4
	wt = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(wt)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = cO
	*(*int32)(unsafe.Add(a, uint32(iX)+4)) = e9
	wu = m.G2
	wv = m.G2
	ww = *(*int32)(unsafe.Add(a, uint32(wv)))
	*(*int32)(unsafe.Add(a, uint32(wu))) = ww + 8
	iY = 0
	goto X
hw:
	wf = m.G2
	wg = m.G2
	wh = *(*int32)(unsafe.Add(a, uint32(wg)))
	*(*int32)(unsafe.Add(a, uint32(wf))) = wh - 4
	wi = m.G2
	wj = *(*int32)(unsafe.Add(a, uint32(wi)))
	wk = *(*int32)(unsafe.Add(a, uint32(wj)))
	iV = wk
	goto hx
hy:
	m.StepsLeft = b - 1
	wl = Fn3123(m, cO, e9)
	a = m.M
	b = m.StepsLeft
	wm = m.G1
	if wm == 1 {
		goto hB
	}
	iW = wl
	goto hz
hA:
	iY = iW
	goto X
cp:
	cP = fa
	goto cq
cr:
	if cP != 0 {
		i6 = cP
		cS = af
		goto cv
	}
	wA = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cQ = wA
	goto cs
ct:
	wC = m.G1
	if wC == 2 {
		goto hC
	}
	cR = cQ
hD:
	wJ = m.G1
	wK = m.G1
	if wK == 2 {
		goto hE
	}
	iZ = 0
hF:
	if base.B2i32(wJ == 0)|base.B2i32(iZ == 0) != 0 {
		goto hG
	}
	i2 = cR
hH:
	wT = m.G1
	if wT == 0 {
		goto hI
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	w4 = m.G1
	if w4 == 1 {
		h = s
		i = cQ
		j = ag
		k = D
		l = af
		n = C
		o = y
		p = f
		q = d
		r = 27
		goto a
	}
	i5 = i4
	goto cu
hC:
	wD = m.G2
	wE = m.G2
	wF = *(*int32)(unsafe.Add(a, uint32(wE)))
	*(*int32)(unsafe.Add(a, uint32(wD))) = wF - 4
	wG = m.G2
	wH = *(*int32)(unsafe.Add(a, uint32(wG)))
	wI = *(*int32)(unsafe.Add(a, uint32(wH)))
	cR = wI
	goto hD
hJ:
	wU = m.G2
	wV = *(*int32)(unsafe.Add(a, uint32(wU)))
	*(*int32)(unsafe.Add(a, uint32(wV))) = i0
	wW = m.G2
	wX = m.G2
	wY = *(*int32)(unsafe.Add(a, uint32(wX)))
	i3 = 4
	*(*int32)(unsafe.Add(a, uint32(wW))) = wY + i3
	wZ = m.G2
	w0 = *(*int32)(unsafe.Add(a, uint32(wZ)))
	*(*int32)(unsafe.Add(a, uint32(w0))) = cR
	w1 = m.G2
	w2 = m.G2
	w3 = *(*int32)(unsafe.Add(a, uint32(w2)))
	*(*int32)(unsafe.Add(a, uint32(w1))) = w3 + i3
	i4 = 0
	goto Y
hE:
	wL = m.G2
	wM = m.G2
	wN = *(*int32)(unsafe.Add(a, uint32(wM)))
	*(*int32)(unsafe.Add(a, uint32(wL))) = wN - 4
	wO = m.G2
	wP = *(*int32)(unsafe.Add(a, uint32(wO)))
	wQ = *(*int32)(unsafe.Add(a, uint32(wP)))
	iZ = wQ
	goto hF
hG:
	i0 = 0
	i1 = 1
	m.StepsLeft = b - 1
	wR = Fn6101(m, cR, i0, i1)
	a = m.M
	b = m.StepsLeft
	wS = m.G1
	if wS == i1 {
		goto hJ
	}
	i2 = wR
	goto hH
hI:
	i4 = i2
	goto Y
cw:
	w6 = *(*int32)(unsafe.Add(a, _consts[41]))
	cT = w6
	goto cx
cy:
	w8 = m.G1
	if w8 == 2 {
		goto hK
	}
	cU = s
	fc = cT
	cV = cS
hL:
	xg = m.G1
	if xg == 2 {
		goto hM
	}
	fd = 0
hN:
	xn = m.G1
	i7 = 0
	if base.B2i32(xn == i7)|base.B2i32(fd == i7) != 0 {
		goto hO
	}
hP:
	xp = m.G1
	if base.B2i32(xp == 0)|base.B2i32(fd == 1) != 0 {
		goto hQ
	}
hR:
	xs = m.G1
	if xs == 0 {
		goto hS
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	xC = m.G1
	if xC == 1 {
		h = s
		i = cT
		j = ag
		k = D
		l = cS
		n = C
		o = y
		p = f
		q = d
		r = 28
		goto a
	}
	jb = ja
	goto cz
hK:
	w9 = m.G2
	xa = m.G2
	xb = *(*int32)(unsafe.Add(a, uint32(xa)))
	*(*int32)(unsafe.Add(a, uint32(w9))) = xb - 12
	xc = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(xc)))
	xd = *(*int32)(unsafe.Add(a, uint32(fb)))
	xe = *(*int32)(unsafe.Add(a, uint32(fb)+4))
	xf = *(*int32)(unsafe.Add(a, uint32(fb)+8))
	cU = xd
	fc = xe
	cV = xf
	goto hL
aa:
	xt = m.G2
	xu = *(*int32)(unsafe.Add(a, uint32(xt)))
	*(*int32)(unsafe.Add(a, uint32(xu))) = i9
	xv = m.G2
	xw = m.G2
	xx = *(*int32)(unsafe.Add(a, uint32(xw)))
	*(*int32)(unsafe.Add(a, uint32(xv))) = xx + 4
	xy = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(xy)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = cU
	*(*int32)(unsafe.Add(a, uint32(fe)+4)) = fc
	*(*int32)(unsafe.Add(a, uint32(fe)+8)) = cV
	xz = m.G2
	xA = m.G2
	xB = *(*int32)(unsafe.Add(a, uint32(xA)))
	*(*int32)(unsafe.Add(a, uint32(xz))) = xB + 12
	ja = 0
	goto Z
hM:
	xh = m.G2
	xi = m.G2
	xj = *(*int32)(unsafe.Add(a, uint32(xi)))
	*(*int32)(unsafe.Add(a, uint32(xh))) = xj - 4
	xk = m.G2
	xl = *(*int32)(unsafe.Add(a, uint32(xk)))
	xm = *(*int32)(unsafe.Add(a, uint32(xl)))
	fd = xm
	goto hN
hO:
	m.StepsLeft = b - 1
	Fn8498(m, cU)
	a = m.M
	b = m.StepsLeft
	xo = m.G1
	if xo == 1 {
		i9 = 0
		goto aa
	}
	goto hP
hQ:
	m.StepsLeft = b - 1
	xq = Fn8501(m, cU, fc, cV)
	a = m.M
	b = m.StepsLeft
	i8 = 1
	xr = m.G1
	if xr == i8 {
		i9 = i8
		goto aa
	}
	goto hR
hS:
	ja = cV
	goto Z
cB:
	je = *(*int32)(unsafe.Add(a, uint32(d+20)))
	cZ = base.B2i32(je == 2)
	z = je
	goto cC
cD:
	if cZ != 0 {
		c3 = cZ
		aw = z
		goto i
	}
	jf = z & 1
	if jf != 0 {
		c3 = jf
		aw = z
		goto i
	}
	xF = base.B2i32(z == 0)
	if z == 0 {
		fg = xF
		goto ab
	}
	jg = z & 2
	if jg != 0 {
		fg = jg
		goto ab
	}
	xG = *(*int32)(unsafe.Add(a, uint32(z)))
	ff = xG&31 - 5
	switch ff {
	case 0, 5:
		c3 = ff
		aw = z
		goto i
	default:
		fg = ff
	}
ab:
	fh = fg
	goto cE
cF:
	fi = 0
	xI = m.G1
	if xI == 2 {
		goto hT
	}
	c1 = z
	fj = 3761
	fk = fi
	fl = fi
hU:
	xR = m.G1
	xS = m.G1
	if xS == 2 {
		goto hV
	}
	jh = fi
hW:
	if base.B2i32(xR == 0)|base.B2i32(jh == 0) != 0 {
		goto hX
	}
	jj = c1
hY:
	x1 = m.G1
	if x1 == 0 {
		goto hZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	yb = m.G1
	if yb == 1 {
		h = s
		i = fh
		j = cW
		k = cX
		l = z
		n = cY
		o = y
		p = f
		q = d
		r = 29
		goto a
	}
	jl = jk
	goto cG
hT:
	xJ = m.G2
	xK = m.G2
	xL = *(*int32)(unsafe.Add(a, uint32(xK)))
	*(*int32)(unsafe.Add(a, uint32(xJ))) = xL - 16
	xM = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(xM)))
	xN = *(*int32)(unsafe.Add(a, uint32(c0)))
	xO = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	xP = *(*int32)(unsafe.Add(a, uint32(c0)+8))
	xQ = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	c1 = xN
	fj = xO
	fk = xP
	fl = xQ
	goto hU
h0:
	x2 = m.G2
	x3 = *(*int32)(unsafe.Add(a, uint32(x2)))
	*(*int32)(unsafe.Add(a, uint32(x3))) = 0
	x4 = m.G2
	x5 = m.G2
	x6 = *(*int32)(unsafe.Add(a, uint32(x5)))
	*(*int32)(unsafe.Add(a, uint32(x4))) = x6 + 4
	x7 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(x7)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c1
	*(*int32)(unsafe.Add(a, uint32(c2)+4)) = fj
	*(*int32)(unsafe.Add(a, uint32(c2)+8)) = fk
	*(*int32)(unsafe.Add(a, uint32(c2)+12)) = fl
	x8 = m.G2
	x9 = m.G2
	ya = *(*int32)(unsafe.Add(a, uint32(x9)))
	*(*int32)(unsafe.Add(a, uint32(x8))) = ya + 16
	jk = 0
	goto ac
hV:
	xT = m.G2
	xU = m.G2
	xV = *(*int32)(unsafe.Add(a, uint32(xU)))
	*(*int32)(unsafe.Add(a, uint32(xT))) = xV - 4
	xW = m.G2
	xX = *(*int32)(unsafe.Add(a, uint32(xW)))
	xY = *(*int32)(unsafe.Add(a, uint32(xX)))
	jh = xY
	goto hW
hX:
	ji = 1
	m.StepsLeft = b - 1
	xZ = Fn8649(m, c1, fj, fk, fl, ji)
	a = m.M
	b = m.StepsLeft
	x0 = m.G1
	if x0 == ji {
		goto h0
	}
	jj = xZ
	goto hY
hZ:
	jk = jj
	goto ac
cH:
	yd = *(*int32)(unsafe.Add(a, _consts[42]))
	c4 = yd
	goto cI
cJ:
	yf = m.G1
	if yf == 2 {
		goto h1
	}
	c5 = s
	fn = c4
	c6 = aw
h2:
	yn = m.G1
	if yn == 2 {
		goto h3
	}
	fo = 0
h4:
	yu = m.G1
	jm = 0
	if base.B2i32(yu == jm)|base.B2i32(fo == jm) != 0 {
		goto h5
	}
h6:
	yw = m.G1
	if base.B2i32(yw == 0)|base.B2i32(fo == 1) != 0 {
		goto h7
	}
h8:
	yz = m.G1
	if yz == 0 {
		goto h9
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	yJ = m.G1
	if yJ == 1 {
		h = s
		i = c4
		j = cW
		k = cX
		l = aw
		n = cY
		o = y
		p = f
		q = d
		r = 30
		goto a
	}
	jq = jp
	goto cK
h1:
	yg = m.G2
	yh = m.G2
	yi = *(*int32)(unsafe.Add(a, uint32(yh)))
	*(*int32)(unsafe.Add(a, uint32(yg))) = yi - 12
	yj = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(yj)))
	yk = *(*int32)(unsafe.Add(a, uint32(fm)))
	yl = *(*int32)(unsafe.Add(a, uint32(fm)+4))
	ym = *(*int32)(unsafe.Add(a, uint32(fm)+8))
	c5 = yk
	fn = yl
	c6 = ym
	goto h2
ae:
	yA = m.G2
	yB = *(*int32)(unsafe.Add(a, uint32(yA)))
	*(*int32)(unsafe.Add(a, uint32(yB))) = jo
	yC = m.G2
	yD = m.G2
	yE = *(*int32)(unsafe.Add(a, uint32(yD)))
	*(*int32)(unsafe.Add(a, uint32(yC))) = yE + 4
	yF = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(yF)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = c5
	*(*int32)(unsafe.Add(a, uint32(fp)+4)) = fn
	*(*int32)(unsafe.Add(a, uint32(fp)+8)) = c6
	yG = m.G2
	yH = m.G2
	yI = *(*int32)(unsafe.Add(a, uint32(yH)))
	*(*int32)(unsafe.Add(a, uint32(yG))) = yI + 12
	jp = 0
	goto ad
h3:
	yo = m.G2
	yp = m.G2
	yq = *(*int32)(unsafe.Add(a, uint32(yp)))
	*(*int32)(unsafe.Add(a, uint32(yo))) = yq - 4
	yr = m.G2
	ys = *(*int32)(unsafe.Add(a, uint32(yr)))
	yt = *(*int32)(unsafe.Add(a, uint32(ys)))
	fo = yt
	goto h4
h5:
	m.StepsLeft = b - 1
	Fn8498(m, c5)
	a = m.M
	b = m.StepsLeft
	yv = m.G1
	if yv == 1 {
		jo = 0
		goto ae
	}
	goto h6
h7:
	m.StepsLeft = b - 1
	yx = Fn8501(m, c5, fn, c6)
	a = m.M
	b = m.StepsLeft
	jn = 1
	yy = m.G1
	if yy == jn {
		jo = jn
		goto ae
	}
	goto h8
h9:
	jp = c6
	goto ad
cL:
	m.G0 = c + 96
	m.StepsLeft = b
	return s
ap:
	jr = 1
	m.StepsLeft = b - 1
	Fn8601(m, c7, 0, jr)
	a = m.M
	b = m.StepsLeft
	yM = m.G1
	if yM == jr {
		h = c7
		i = fq
		j = fr
		k = fs
		l = ft
		n = fu
		o = fv
		p = fw
		q = fx
		r = 31
		goto a
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c9
	if c8 == 1900 {
		goto ia
	}
	js = 16862800
ib:
	*(*int32)(unsafe.Add(a, uint32(c))) = js
	yP = *(*int32)(unsafe.Add(a, _consts[6]))
	fF = yP
	goto at
ia:
	js = 16849505
	goto ib
au:
	m.StepsLeft = b - 1
	Fn3993(m, fF, 16936960, c)
	a = m.M
	b = m.StepsLeft
	yR = m.G1
	if yR == 1 {
		h = fF
		i = c8
		j = fz
		k = fA
		l = fB
		n = fC
		o = c9
		p = fD
		q = fE
		r = 32
		goto a
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8310(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, en, eo, ep, eq, er, G, es, et, eu, ev, ew, ex, ey, ez, o int32
	var d, c, bL, cU, cV, w, cW, eA, eB, eC, eD, eE, eF, eG, e, eH int32
	var eI, cX, bM, eJ, eK, H, aT, q, eL, eM, X, eN, cY, eO, cZ, eP int32
	var eQ, bN, eR, Y, eS, eT, bO, c0, eU, eV, eW, Z, bP, eX, c1, eY int32
	var eZ, c2, e0, bQ, e1, aa, e2, e3, S, e4, e5, aU, e6, bR, c3, c4 int32
	var bS, bT, aV, e7, e8, e9, T, fa, bU, c5, ab, fb, fc, aW, aX, aY int32
	var ac, fd, c6, fe, ff, fg, fh, fi, ad, fj, fk, fl, fm, fn, aZ, bV int32
	var bW, bX, bY, fo, fp, fq, fr, fs, ft, fu, fv, c7, c8, fw, fx, c9 int32
	var fy, fz, fA, fB, fC, fD, fE, ae, fF, fG, fH, da, fI, af, fJ, db int32
	var dc, x, u, n, y, fK, fL, fM, fN, fO, bZ, b0, ag, a0, fP, dd int32
	var fQ, fR, fS, ah, fT, fU, fV, fW, fX, ai, fY, fZ, f0, f1, f2, C int32
	var aj, ak, de, df, f3, f4, f5, f6, f7, f8, f9, a1, ga, gb, dg, U int32
	var al, gc, gd, dh, di, b1, am, an, ge, a2, b2, b3, gf, dj, gg, gh int32
	var dk, gi, dl, gj, a3, gk, ao, ap, aq, gl, dm, gm, gn, dn, do, dp int32
	var gp, gq, gr, b4, gs, gt, gu, b5, b6, b7, b8, gv, gw, gx, gy, gz int32
	var gA, ar, gB, gC, gD, dq, gE, r, gF, dr, a4, b9, gG, gH, gI, ds int32
	var K, a5, gJ, gK, ca, cb, gL, gM, a6, gN, dt, du, a7, a8, gO, a9 int32
	var gP, dv, gQ, dw, gR, dx, as, ba, gS, cc, cd, gT, gU, ce, gV, dy int32
	var at, bb, gW, cf, cg, gX, gY, ch, gZ, dz, au, bc, g0, ci, cj, g1 int32
	var g2, ck, g3, dA, av, bd, g4, g5, g6, g7, cl, g8, dB, cm, z, g9 int32
	var ha, hb, aw, hc, dC, hd, he, hf, I, hg, hh, hi, be, L, bf, hj int32
	var dD, hk, hl, hm, hn, ho, ax, hp, hq, hr, hs, ht, bg, cn, co, cp int32
	var cq, hu, hv, hw, hx, hy, hz, hA, hB, dE, dF, hC, hD, dG, hE, hF int32
	var hG, hH, hI, hJ, hK, ay, hL, hM, hN, dH, hO, N, hP, dI, bh, hQ int32
	var hR, hS, bi, hT, dJ, bj, bk, bl, bm, bn, hU, dK, hV, hW, hX, hY int32
	var hZ, dL, h0, h1, cr, dM, h2, h3, h4, h5, h6, h7, h8, dN, h9, ia int32
	var cs, ib, ct, cu, ic, dO, id, ie, ig, ih, ii, ij, ik, il, dP, im int32
	var in, io, ip, iq, bo, cv, az, cw, cx, ir, cy, bp, is, it, iu, dQ int32
	var v, dR, p, s, bq, t, iv, br, iw, bs, ix, iy, iz, dS, O, bt int32
	var iA, iB, cz, cA, iC, iD, bu, iE, iF, iG, dT, dU, bv, D, iH, dV int32
	var cB, iI, dW, iJ, dX, iK, dY, aA, bw, iL, cC, cD, iM, iN, cE, iO int32
	var dZ, aB, bx, iP, cF, cG, iQ, iR, cH, iS, d0, aC, by, iT, cI, cJ int32
	var iU, iV, cK, iW, d1, aD, bz, iX, cL, cM, iY, iZ, cN, i0, cO, i1 int32
	var d2, E, d3, d4, i2, d5, i3, i4, d6, A, aE, i5, d7, i6, i7, i8 int32
	var bA, i9, ja, jb, d8, P, V, jc, jd, je, jf, d9, jg, jh, ji, jj int32
	var jk, cP, jl, jm, jn, B, bB, cQ, jo, jp, jq, jr, js, jt, ju, W int32
	var jv, ea, jw, jx, F, jy, aF, jz, cR, aG, jA, eb, jB, ec, jC, jD int32
	var jE, jF, aH, jG, ed, jH, jI, bC, jJ, jK, jL, jM, bD, jN, jO, jP int32
	var aI, aJ, aK, jQ, jR, jS, jT, jU, jV, cS, jW, jX, jY, ee, jZ, cT int32
	var j0, bE, aL, j1, j2, j3, ef, Q, aM, j4, j5, j6, j7, j8, j9, aN int32
	var aO, aP, aQ, aR, aS, ka, bF, bG, bH, bI, bJ, bK, kb, kc, kd, f int32
	var g, h, i, j, k, l, ke, kf, kg, kh, ki, kj, J, kk, kl, km int32
	var eg, eh, kn, ko, kp, kq, ei, ej, kr, ks, ek, el, em int64
	_ = j8
	R = 0
	en = m.G1
	if en == 2 {
		goto D
	}
	o = l0
	d = l1
	c = l2
	bL = R
	cU = R
	cV = R
	w = R
	cW = R
E:
	eA = m.G1
	if eA == 2 {
		goto F
	}
	e = R
G:
	eH = m.G1
	if eH == 0 {
		goto H
	}
	H = cU
	aT = cV
	q = cW
I:
	eL = m.G1
	if eL == 0 {
		goto J
	}
	X = bL
K:
	eN = m.G1
	if X != 0 {
		goto L
	}
	cY = 1
M:
	if cY != 0 {
		goto N
	}
	Y = X
O:
	eS = m.G1
	if eS == 0 {
		goto P
	}
	Z = Y
	bP = aT
Q:
	eX = m.G1
	if Z != 0 {
		goto R
	}
	c1 = 1
S:
	if c1 != 0 {
		goto T
	}
	aa = Z
U:
	e2 = m.G1
	if e2 == 0 {
		goto V
	}
	bS = aa
	bT = H
	aV = bP
W:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(e == 2) != 0 {
		goto X
	}
	T = bT
Y:
	fa = m.G1
	if fa == 0 {
		goto Z
	}
	aW = bS
	aX = T
	aY = aV
	ac = w
aa:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(e == 3) != 0 {
		goto ab
	}
	af = aY
ac:
	fJ = m.G1
	if fJ == 0 {
		goto ad
	}
	dc = aW
ae:
	x = dc
	u = aX
	n = af
	y = ac
b:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(e == 4) != 0 {
		goto af
	}
ag:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(e == 5) != 0 {
		goto ah
	}
ai:
	fO = m.G1
	if fO == 0 {
		goto aj
	}
	ag = x
	a0 = y
ak:
	fP = m.G1
	if ag != 0 {
		goto al
	}
	dd = 1
am:
	if dd != 0 {
		goto an
	}
ao:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(e == 7) != 0 {
		goto ap
	}
	r = ag
aq:
	gF = m.G1
	if gF == 0 {
		goto ar
	}
	a4 = u
	b9 = a0
as:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(e == 8) != 0 {
		goto at
	}
au:
	gI = m.G1
	if gI == 0 {
		goto av
	}
	K = a4
	a5 = b9
aw:
	gJ = m.G1
	if gJ == 0 {
		goto ax
	}
	cb = a5
ay:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(e == 9) != 0 {
		goto az
	}
aA:
	a6 = cb
h:
	gN = m.G1
	if gN == 0 {
		goto aB
	}
	a7 = K
	a8 = a6
aC:
	gO = m.G1
	if gO == 0 {
		goto aD
	}
	a9 = a7
aE:
	gP = m.G1
	if base.B2i32(gP == 0)|base.B2i32(e == 10) != 0 {
		goto aF
	}
aG:
	dw = a9
aH:
	gR = m.G1
	if gR == 0 {
		goto aI
	}
	as = dw
	ba = a8
aJ:
	gS = m.G1
	if gS == 0 {
		goto aK
	}
	cd = ba
aL:
	gT = m.G1
	if base.B2i32(gT == 0)|base.B2i32(e == 11) != 0 {
		goto aM
	}
aN:
	ce = cd
p:
	gV = m.G1
	if gV == 0 {
		goto aO
	}
	at = as
	bb = ce
aP:
	gW = m.G1
	if gW == 0 {
		goto aQ
	}
	cg = bb
aR:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(e == 12) != 0 {
		goto aS
	}
aT:
	ch = cg
q:
	gZ = m.G1
	if gZ == 0 {
		goto aU
	}
	au = at
	bc = ch
aV:
	g0 = m.G1
	if g0 == 0 {
		goto aW
	}
	cj = bc
aX:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(e == 13) != 0 {
		goto aY
	}
aZ:
	ck = cj
r:
	g3 = m.G1
	if g3 == 0 {
		goto a0
	}
	av = au
	bd = ck
a1:
	g4 = m.G1
	if g4 == 0 {
		goto a2
	}
a3:
	g5 = m.G1
	if base.B2i32(g5 == 0)|base.B2i32(e == 14) != 0 {
		goto a4
	}
i:
	g7 = m.G1
	if g7 == 0 {
		goto a5
	}
	cm = av
	z = bd
a6:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(e == 15) != 0 {
		goto a7
	}
	aw = cm
a8:
	hc = m.G1
	if aw != 0 {
		goto a9
	}
	dC = 1
ba:
	if dC == 0 {
		aN = d
		aO = c
		aP = r
		aQ = aw
		aR = n
		aS = z
		goto d
	}
	hd = m.G1
	if base.B2i32(hd == 0)|base.B2i32(e == 16) != 0 {
		goto bb
	}
	I = aw
bc:
	hg = m.G1
	if hg == 0 {
		goto bd
	}
	be = d
	L = r
	bf = n
be:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(e == 17) != 0 {
		goto bf
	}
	N = be
bg:
	hP = m.G1
	if hP == 0 {
		goto bh
	}
	bh = bf
bi:
	hQ = m.G1
	if base.B2i32(hQ == 0)|base.B2i32(e == 18) != 0 {
		goto bj
	}
	bi = N
bk:
	hT = m.G1
	if bi != 0 {
		goto bl
	}
	dJ = 1
bm:
	if dJ == 0 {
		aN = bi
		aO = c
		aP = L
		aQ = I
		aR = bh
		aS = z
		goto d
	}
	bj = bi
	bk = L
	bl = I
	bm = bh
	bn = z
s:
	hU = m.G1
	if base.B2i32(hU == 0)|base.B2i32(e == 19) != 0 {
		goto bn
	}
bo:
	iq = m.G1
	if iq == 0 {
		goto bp
	}
	bo = bj
	cv = bk
	az = bl
	cw = bm
	cx = bn
bq:
	ir = m.G1
	if ir == 0 {
		goto br
	}
	bp = c
bs:
	is = m.G1
	if base.B2i32(is == 0)|base.B2i32(e == 20) != 0 {
		goto bt
	}
	dQ = bp
bu:
	v = bo
	dR = dQ
	p = cv
	s = az
	bq = cw
	t = cx
bv:
	iv = m.G1
	if iv != 0 {
		goto bw
	}
	br = base.B2i32(s != 10)
bx:
	iw = m.G1
	if iw == 0 {
		goto by
	}
	bs = br
bz:
	ix = m.G1
	if base.B2i32(ix == 0)|base.B2i32(e == 21) != 0 {
		goto bA
	}
bB:
	iz = m.G1
	if iz == 0 {
		goto bC
	}
	O = bs
	bt = bq
bD:
	iA = m.G1
	if iA == 0 {
		goto bE
	}
	cA = bt
bF:
	iC = m.G1
	if base.B2i32(iC == 0)|base.B2i32(e == 22) != 0 {
		goto bG
	}
bH:
	bu = cA
j:
	iE = m.G1
	if iE == 0 {
		goto bI
	}
	bv = O
	D = bu
bJ:
	iH = m.G1
	if iH == 0 {
		goto bK
	}
	cB = bv
bL:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(e == 23) != 0 {
		goto bM
	}
bN:
	dX = cB
bO:
	iK = m.G1
	if iK == 0 {
		goto bP
	}
	aA = v
	bw = dX
bQ:
	iL = m.G1
	if iL == 0 {
		goto bR
	}
	cD = bw
bS:
	iM = m.G1
	if base.B2i32(iM == 0)|base.B2i32(e == 24) != 0 {
		goto bT
	}
bU:
	cE = cD
t:
	iO = m.G1
	if iO == 0 {
		goto bV
	}
	aB = aA
	bx = cE
bW:
	iP = m.G1
	if iP == 0 {
		goto bX
	}
	cG = bx
bY:
	iQ = m.G1
	if base.B2i32(iQ == 0)|base.B2i32(e == 25) != 0 {
		goto bZ
	}
b0:
	cH = cG
u:
	iS = m.G1
	if iS == 0 {
		goto b1
	}
	aC = aB
	by = cH
b2:
	iT = m.G1
	if iT == 0 {
		goto b3
	}
	cJ = by
b4:
	iU = m.G1
	if base.B2i32(iU == 0)|base.B2i32(e == 26) != 0 {
		goto b5
	}
b6:
	cK = cJ
v:
	iW = m.G1
	if iW == 0 {
		goto b7
	}
	aD = aC
	bz = cK
b8:
	iX = m.G1
	if iX == 0 {
		goto b9
	}
	cM = bz
ca:
	iY = m.G1
	if base.B2i32(iY == 0)|base.B2i32(e == 27) != 0 {
		goto cb
	}
cc:
	cN = cM
w:
	i0 = m.G1
	if i0 == 0 {
		goto cd
	}
	E = aD
	d3 = cN
	d4 = D
ce:
	i2 = m.G1
	if i2 == 0 {
		goto cf
	}
	A = d3
	aE = d4
cg:
	i5 = m.G1
	if aE != 0 {
		goto ch
	}
	d7 = 1
ci:
	if d7 != 0 {
		goto cj
	}
	bE = E
	aL = aE
ck:
	j1 = m.G1
	if base.B2i32(j1 == 0)|base.B2i32(e == 32) != 0 {
		goto cl
	}
cm:
	j3 = m.G1
	if j3 == 0 {
		goto cn
	}
	Q = bE
	aM = A
co:
	j4 = m.G1
	if j4 == 0 {
		goto cp
	}
cq:
	j5 = m.G1
	if base.B2i32(j5 == 0)|base.B2i32(e == 33) != 0 {
		goto cr
	}
e:
	j7 = m.G1
	if base.B2i32(j7 == 0)|base.B2i32(e == 34) != 0 {
		goto cs
	}
ct:
	aN = Q
	aO = aM
	aP = p
	aQ = s
	aR = aL
	aS = t
d:
	ka = m.G1
	if ka == 0 {
		goto cu
	}
	bF = aN
	bG = aO
	bH = aP
	bI = aQ
	bJ = aR
	bK = aS
k:
	kb = m.G1
	if base.B2i32(kb == 0)|base.B2i32(e == 35) != 0 {
		goto cv
	}
cw:
	kd = m.G1
	if kd == 0 {
		goto cx
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 32
	er = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(er)))
	es = *(*int32)(unsafe.Add(a, uint32(G)))
	et = *(*int32)(unsafe.Add(a, uint32(G)+8))
	eu = *(*int32)(unsafe.Add(a, uint32(G)+12))
	ev = *(*int32)(unsafe.Add(a, uint32(G)+16))
	ew = *(*int32)(unsafe.Add(a, uint32(G)+20))
	ex = *(*int32)(unsafe.Add(a, uint32(G)+24))
	ey = *(*int32)(unsafe.Add(a, uint32(G)+28))
	ez = *(*int32)(unsafe.Add(a, uint32(G)+4))
	o = es
	d = ez
	c = et
	bL = eu
	cU = ew
	cV = ev
	w = ex
	cW = ey
	goto E
a:
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = l
	kg = m.G2
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = ki + 4
	kj = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(J))) = o
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = q
	kk = m.G2
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = km + 32
	m.StepsLeft = b
	return 0
F:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 4
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	e = eG
	goto G
H:
	eI = m.G0
	cX = eI + -64
	m.G0 = cX
	bM = 2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bM
	eJ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+20)))
	eK = eJ | 1536
	*(*uint16)(unsafe.Add(a, uint32(d)+20)) = uint16(eK)
	H = bM
	aT = base.B2i32(c != bM)
	q = cX
	goto I
J:
	if aT != 0 {
		eM = *(*int32)(unsafe.Add(a, _consts[43]))
		X = eM
		goto K
	}
	x = bL
	u = H
	n = 2
	y = w
	goto b
L:
	cY = eN
	goto M
N:
	eO = m.G1
	cZ = 0
	if base.B2i32(eO == cZ)|base.B2i32(e == cZ) != 0 {
		goto cy
	}
	bN = X
cz:
	eR = m.G1
	if eR == 0 {
		goto cA
	}
cB:
	Y = bN
	goto O
cy:
	m.StepsLeft = b - 1
	eP = Fn7939(m, 16787386, 3)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		f = d
		g = c
		h = X
		i = H
		j = aT
		k = w
		l = 0
		goto a
	}
	bN = eP
	goto cz
cA:
	*(*int32)(unsafe.Add(a, _consts[43])) = bN
	goto cB
P:
	if Y&1 != 0 {
		goto cC
	}
	m.StepsLeft = b - 1
	eT = Fn7945(m, Y)
	a = m.M
	b = m.StepsLeft
	bO = eT
cD:
	c0 = base.B2i32(bO != c)
	if c0 == 0 {
		goto cE
	}
	eW = *(*int32)(unsafe.Add(a, _consts[44]))
	Z = eW
	bP = c0
	goto Q
cC:
	bO = Y<<8 | 14
	goto cD
cE:
	eU = int32(*(*uint16)(unsafe.Add(a, uint32(d)+20)))
	eV = eU&63999 | 512
	*(*uint16)(unsafe.Add(a, uint32(d)+20)) = uint16(eV)
	x = bO
	u = H
	n = 2
	y = w
	goto b
R:
	c1 = eX
	goto S
T:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(e == 1) != 0 {
		goto cF
	}
	bQ = Z
cG:
	e1 = m.G1
	if e1 == 0 {
		goto cH
	}
cI:
	aa = bQ
	goto U
cF:
	m.StepsLeft = b - 1
	eZ = Fn7939(m, 16891376, 3)
	a = m.M
	b = m.StepsLeft
	c2 = 1
	e0 = m.G1
	if e0 == c2 {
		f = d
		g = c
		h = Z
		i = H
		j = bP
		k = w
		l = c2
		goto a
	}
	bQ = eZ
	goto cG
cH:
	*(*int32)(unsafe.Add(a, _consts[44])) = bQ
	goto cI
V:
	if aa&1 != 0 {
		goto cJ
	}
	m.StepsLeft = b - 1
	e3 = Fn7945(m, aa)
	a = m.M
	b = m.StepsLeft
	S = e3
cK:
	if c == S {
		goto cL
	}
	if c&1 != 0 {
		c3 = S
		c4 = H
		goto x
	}
	aU = 2
	if c == 0 {
		goto cM
	}
	if c&2 != 0 {
		goto cN
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(c)))
	bR = e6&31 - 5
	switch bR {
	case 0, 5:
		c3 = bR
		c4 = aU
		goto x
	default:
		x = bR
		u = aU
		n = c
		y = w
		goto b
	}
cJ:
	S = aa<<8 | 14
	goto cK
cL:
	e4 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+20)))
	e5 = e4 & 63999
	*(*uint16)(unsafe.Add(a, uint32(d)+20)) = uint16(e5)
	x = S
	u = H
	n = 2
	y = w
	goto b
x:
	bS = c3
	bT = c4
	aV = 2
	goto W
cM:
	x = S
	u = aU
	n = c
	y = w
	goto b
cN:
	x = S
	u = aU
	n = c
	y = w
	goto b
X:
	m.StepsLeft = b - 1
	e8 = Fn8217(m, c)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		f = d
		g = c
		h = bS
		i = bT
		j = aV
		k = w
		l = 2
		goto a
	}
	T = e8
	goto Y
Z:
	if T != 2 {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(q)+60)) = c
	if o == 0 {
		goto y
	}
	if o&3 != 0 {
		goto y
	}
	ab = o + 4
f:
	fb = *(*int32)(unsafe.Add(a, uint32(ab)))
	fc = *(*int32)(unsafe.Add(a, _consts[45]))
	aW = fc
	aX = 2
	aY = fb
	ac = q + 60
	goto aa
cO:
	if T == 10 {
		goto cP
	}
	bU = T
cQ:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bU
	x = bU
	u = T
	n = aV
	y = w
	goto b
cP:
	bU = 1
	goto cQ
y:
	switch o {
	case 0:
		ab = 18725124
		goto f
	default:
	case 2:
		goto cR
	case 6:
		goto cS
	}
	if o&1 != 0 {
		goto cT
	}
	c5 = 18726620
cU:
	ab = c5
	goto f
cS:
	ab = 18725120
	goto f
cR:
	ab = 18725116
	goto f
cT:
	c5 = 18725052
	goto cU
ab:
	c6 = 2
	fe = m.G1
	if fe == c6 {
		goto cV
	}
	aZ = aY
	bV = aW
	bW = 1
	bX = ac
	bY = c6
cW:
	fo = m.G1
	fp = m.G1
	if fp == 2 {
		goto cX
	}
	c7 = 0
cY:
	if base.B2i32(fo == 0)|base.B2i32(c7 == 0) != 0 {
		goto cZ
	}
	c9 = aZ
c0:
	fy = m.G1
	if fy == 0 {
		goto c1
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	fI = m.G1
	if fI == 1 {
		f = d
		g = c
		h = aW
		i = aX
		j = aY
		k = ac
		l = 3
		goto a
	}
	af = da
	goto ac
cV:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 20
	fi = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(fi)))
	fj = *(*int32)(unsafe.Add(a, uint32(ad)))
	fk = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	fm = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	fn = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	aZ = fj
	bV = fk
	bW = fl
	bX = fm
	bY = fn
	goto cW
c2:
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = c8
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 4
	fE = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = aZ
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = bW
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = bX
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = bY
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 20
	da = 0
	goto z
cX:
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs - 4
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	c7 = fv
	goto cY
cZ:
	c8 = 0
	m.StepsLeft = b - 1
	fw = Fn8637(m, aZ, bV, bW, bX, bY, c8)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		goto c2
	}
	c9 = fw
	goto c0
c1:
	da = c9
	goto z
ad:
	db = base.B2i32(af == 2)
	if af == 2 {
		bj = d
		bk = db
		bl = aX
		bm = af
		bn = ac
		goto s
	}
	dc = db
	goto ae
af:
	m.StepsLeft = b - 1
	Fn8322(m, d)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		f = d
		g = c
		h = x
		i = u
		j = n
		k = y
		l = 4
		goto a
	}
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn8327(m, d)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		f = d
		g = c
		h = x
		i = u
		j = n
		k = y
		l = 5
		goto a
	}
	goto ai
aj:
	if o == 0 {
		bF = d
		bG = c
		bH = x
		bI = u
		bJ = n
		bK = y
		goto k
	}
	if o&3 != 0 {
		bF = d
		bG = c
		bH = x
		bI = u
		bJ = n
		bK = y
		goto k
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(o)))
	b0 = bZ & 2048
	if b0 != 0 {
		bF = d
		bG = c
		bH = bZ
		bI = u
		bJ = n
		bK = b0
		goto k
	}
	ag = base.B2i32(bZ&16415 != 16389)
	a0 = b0
	goto ak
al:
	dd = fP
	goto am
an:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(e == 6) != 0 {
		goto c3
	}
c4:
	goto ao
c3:
	m.StepsLeft = b - 1
	Fn7564(m, o)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		f = d
		g = c
		h = ag
		i = u
		j = n
		k = a0
		l = 6
		goto a
	}
	goto c4
ap:
	ah = 0
	fT = m.G1
	if fT == 2 {
		goto c5
	}
	C = o
	aj = ah
	ak = ah
	de = ah
	df = ah
c6:
	f3 = m.G1
	if f3 == 2 {
		goto c7
	}
	a1 = ah
c8:
	ga = m.G1
	if ga == 0 {
		goto c9
	}
	U = de
	al = df
da:
	gc = m.G1
	if gc == 0 {
		goto db
	}
	b1 = aj
	am = ak
	an = U
dc:
	ge = m.G1
	if ge == 0 {
		goto dd
	}
	b3 = b1
de:
	gf = m.G1
	dj = 0
	if base.B2i32(gf == dj)|base.B2i32(a1 == dj) != 0 {
		goto df
	}
dg:
	gh = m.G1
	if gh == 0 {
		goto dh
	}
	dk = b3
di:
	gi = m.G1
	if gi == 0 {
		goto dj
	}
	ao = dk
	ap = am
	aq = an
l:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(a1 == 1) != 0 {
		goto dk
	}
dl:
	gn = m.G1
	if gn == 0 {
		goto dm
	}
	dn = ao
	do = ap
	dp = aq
dn:
	gp = m.G1
	if gp == 0 {
		goto do
	}
	b4 = dn
dp:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(a1 == 2) != 0 {
		goto dq
	}
dr:
	gu = m.G1
	if gu == 0 {
		goto ds
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	gE = m.G1
	if gE == 1 {
		f = d
		g = c
		h = ag
		i = u
		j = n
		k = a0
		l = 7
		goto a
	}
	r = dq
	goto aq
c5:
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW - 20
	fX = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(fX)))
	fY = *(*int32)(unsafe.Add(a, uint32(ai)))
	fZ = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	f1 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	f2 = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	C = fY
	aj = fZ
	ak = f2
	de = f0
	df = f1
	goto c6
m:
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = b8
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 4
	gA = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = C
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = b5
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = b7
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = b6
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD + 20
	dq = 0
	goto A
c7:
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 - 4
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	a1 = f9
	goto c8
c9:
	gb = m.G0
	dg = gb - 16
	m.G0 = dg
	U = base.B2i32(C == 0)
	al = dg
	goto da
db:
	if U != 0 {
		ao = aj
		ap = ak
		aq = U
		goto l
	}
	if C&3 != 0 {
		ao = aj
		ap = ak
		aq = U
		goto l
	}
	gd = *(*int32)(unsafe.Add(a, uint32(C)))
	if gd&31 != 12 {
		ao = aj
		ap = ak
		aq = U
		goto l
	}
	dh = *(*int32)(unsafe.Add(a, uint32(C+16)))
	di = dh & -2
	b1 = di
	am = dh
	an = di
	goto dc
dd:
	a2 = b1
dt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a2 == 18085776 {
		dk = a2
		goto di
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(a2+52)))
	if b2 != 0 {
		a2 = b2
		goto dt
	}
	b3 = b2
	goto de
df:
	m.StepsLeft = b - 1
	Fn4019(m, an, 18085776)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		b5 = b3
		b6 = am
		b7 = an
		b8 = 0
		goto m
	}
	goto dg
dh:
	base.Wasm_trap_unreachable()
	for {
	}
dj:
	dl = C + 20
	if am&1 == 0 {
		goto du
	}
	a3 = dl
dv:
	gk = int32(*(*uint16)(unsafe.Add(a, uint32(a3+28))))
	if gk&14336 != 6144 {
		dn = a3
		do = am
		dp = an
		goto dn
	}
	m.G0 = al + 16
	dq = a3
	goto A
du:
	gj = *(*int32)(unsafe.Add(a, uint32(dl)))
	a3 = gj
	goto dv
dk:
	m.StepsLeft = b - 1
	Fn4020(m, C, 16877298)
	a = m.M
	b = m.StepsLeft
	dm = 1
	gm = m.G1
	if gm == dm {
		b5 = ao
		b6 = ap
		b7 = aq
		b8 = dm
		goto m
	}
	goto dl
dm:
	base.Wasm_trap_unreachable()
	for {
	}
do:
	gq = *(*int32)(unsafe.Add(a, _consts[33]))
	m.StepsLeft = b - 1
	gr = Fn6057(m, C)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(al))) = gr
	b4 = gq
	goto dp
dq:
	m.StepsLeft = b - 1
	Fn3993(m, b4, 16996195, al)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == 1 {
		b5 = b4
		b6 = do
		b7 = dp
		b8 = 2
		goto m
	}
	goto dr
ds:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	dr = base.B2i32(n == 2)
	if n == 2 {
		v = d
		dR = c
		p = r
		s = u
		bq = n
		t = dr
		goto bv
	}
	a4 = q + 48
	b9 = dr
	goto as
at:
	m.StepsLeft = b - 1
	Fn8288(m, a4, d)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == 1 {
		f = d
		g = c
		h = r
		i = a4
		j = n
		k = b9
		l = 8
		goto a
	}
	goto au
av:
	eg = *(*int64)(unsafe.Add(a, uint32(q)+48))
	*(*int64)(unsafe.Add(a, uint32(r))) = eg
	ds = base.I32_wrap_i64(eg)
	K = ds
	a5 = ds & 1
	goto aw
ax:
	if a5 != 0 {
		a6 = a5
		goto h
	}
	gK = base.B2i32(K == 0)
	if K == 0 {
		a6 = gK
		goto h
	}
	ca = K & 2
	if ca != 0 {
		a6 = ca
		goto h
	}
	cb = ca
	goto ay
az:
	m.StepsLeft = b - 1
	Fn4467(m, o, K)
	a = m.M
	b = m.StepsLeft
	gM = m.G1
	if gM == 1 {
		f = d
		g = c
		h = r
		i = K
		j = n
		k = cb
		l = 9
		goto a
	}
	goto aA
aB:
	eh = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = eh
	kn = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = ko
	dt = base.I32_wrap_i64(eh)
	du = 6291456
	a7 = dt
	a8 = base.B2i32(dt&du != du)
	goto aC
aD:
	if a8 != 0 {
		dw = a7
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(q)+40)) = a7 & -8126465
	a9 = q + 24
	goto aE
aF:
	dv = 1
	m.StepsLeft = b - 1
	Fn8321(m, a9, dv)
	a = m.M
	b = m.StepsLeft
	gQ = m.G1
	if gQ == dv {
		f = d
		g = c
		h = r
		i = a9
		j = n
		k = a8
		l = 10
		goto a
	}
	goto aG
aI:
	kp = *(*int64)(unsafe.Add(a, uint32(q)+40))
	*(*int64)(unsafe.Add(a, uint32(r+24))) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(q)+32))
	*(*int64)(unsafe.Add(a, uint32(r+16))) = kq
	ei = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(r+8))) = ei
	dx = base.I32_wrap_i64(ei)
	as = dx
	ba = base.B2i32(dx == 0)
	goto aJ
aK:
	if ba != 0 {
		ce = ba
		goto p
	}
	cc = as & 3
	if cc != 0 {
		ce = cc
		goto p
	}
	cd = cc
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn4467(m, o, as)
	a = m.M
	b = m.StepsLeft
	gU = m.G1
	if gU == 1 {
		f = d
		g = c
		h = r
		i = as
		j = n
		k = cd
		l = 11
		goto a
	}
	goto aN
aO:
	dy = *(*int32)(unsafe.Add(a, uint32(r+12)))
	at = dy
	bb = base.B2i32(dy == 0)
	goto aP
aQ:
	if bb != 0 {
		ch = bb
		goto q
	}
	cf = at & 3
	if cf != 0 {
		ch = cf
		goto q
	}
	cg = cf
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn4467(m, o, at)
	a = m.M
	b = m.StepsLeft
	gY = m.G1
	if gY == 1 {
		f = d
		g = c
		h = r
		i = at
		j = n
		k = cg
		l = 12
		goto a
	}
	goto aT
aU:
	dz = *(*int32)(unsafe.Add(a, uint32(r+16)))
	au = dz
	bc = base.B2i32(dz == 0)
	goto aV
aW:
	if bc != 0 {
		ck = bc
		goto r
	}
	ci = au & 3
	if ci != 0 {
		ck = ci
		goto r
	}
	cj = ci
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn4467(m, o, au)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == 1 {
		f = d
		g = c
		h = r
		i = au
		j = n
		k = cj
		l = 13
		goto a
	}
	goto aZ
a0:
	dA = *(*int32)(unsafe.Add(a, uint32(r+20)))
	av = dA
	bd = base.B2i32(dA == 0)
	goto a1
a2:
	if bd != 0 {
		goto i
	}
	if av&3 != 0 {
		goto i
	}
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn4467(m, o, av)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == 1 {
		f = d
		g = c
		h = r
		i = av
		j = n
		k = bd
		l = 14
		goto a
	}
	goto i
a5:
	cl = r + 28
	g8 = int32(*(*uint16)(unsafe.Add(a, uint32(cl))))
	dB = g8&34815 | 16384
	*(*uint16)(unsafe.Add(a, uint32(cl))) = uint16(dB)
	cm = cl
	z = dB
	goto a6
a7:
	m.StepsLeft = b - 1
	ha = Fn8216(m, n, o)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == 1 {
		f = d
		g = c
		h = r
		i = cm
		j = n
		k = z
		l = 15
		goto a
	}
	aw = ha
	goto a8
a9:
	dC = hc
	goto ba
bb:
	m.StepsLeft = b - 1
	he = Fn8217(m, n)
	a = m.M
	b = m.StepsLeft
	hf = m.G1
	if hf == 1 {
		f = d
		g = c
		h = r
		i = aw
		j = n
		k = z
		l = 16
		goto a
	}
	I = he
	goto bc
bd:
	if I != 2 {
		bo = d
		cv = r
		az = I
		cw = n
		cx = z
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(q)+60)) = n
	hh = *(*int32)(unsafe.Add(a, _consts[45]))
	hi = *(*int32)(unsafe.Add(a, uint32(o+4)))
	be = hi
	L = q + 60
	bf = hh
	goto be
bf:
	dD = 2
	hk = m.G1
	if hk == dD {
		goto dw
	}
	bg = be
	cn = bf
	co = 1
	cp = L
	cq = dD
dx:
	hu = m.G1
	hv = m.G1
	if hv == 2 {
		goto dy
	}
	dE = 0
dz:
	if base.B2i32(hu == 0)|base.B2i32(dE == 0) != 0 {
		goto dA
	}
	dG = bg
dB:
	hE = m.G1
	if hE == 0 {
		goto dC
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	hO = m.G1
	if hO == 1 {
		f = be
		g = c
		h = L
		i = I
		j = bf
		k = z
		l = 17
		goto a
	}
	N = dH
	goto bg
dw:
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn - 20
	ho = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(ho)))
	hp = *(*int32)(unsafe.Add(a, uint32(ax)))
	hq = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	hr = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	hs = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	ht = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	bg = hp
	cn = hq
	co = hr
	cp = hs
	cq = ht
	goto dx
dD:
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = dF
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ + 4
	hK = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = bg
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = cn
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = co
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = cp
	*(*int32)(unsafe.Add(a, uint32(ay)+16)) = cq
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN + 20
	dH = 0
	goto B
dy:
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy - 4
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	dE = hB
	goto dz
dA:
	dF = 0
	m.StepsLeft = b - 1
	hC = Fn8637(m, bg, cn, co, cp, cq, dF)
	a = m.M
	b = m.StepsLeft
	hD = m.G1
	if hD == 1 {
		goto dD
	}
	dG = hC
	goto dB
dC:
	dH = dG
	goto B
bh:
	dI = base.B2i32(N == 2)
	if N == 2 {
		bj = N
		bk = L
		bl = I
		bm = dI
		bn = z
		goto s
	}
	bh = dI
	goto bi
bj:
	m.StepsLeft = b - 1
	hR = Fn8216(m, N, o)
	a = m.M
	b = m.StepsLeft
	hS = m.G1
	if hS == 1 {
		f = N
		g = c
		h = L
		i = I
		j = bh
		k = z
		l = 18
		goto a
	}
	bi = hR
	goto bk
bl:
	dJ = hT
	goto bm
bn:
	dK = 0
	hV = m.G1
	if hV == 2 {
		goto dE
	}
	cr = c
	dM = dK
dF:
	h2 = m.G1
	if h2 == 2 {
		goto dG
	}
	dN = dK
dH:
	h9 = m.G1
	if h9 == 0 {
		goto dI
	}
	ct = cr
	cu = dM
dJ:
	ic = m.G1
	dO = 0
	if base.B2i32(ic == dO)|base.B2i32(dN == dO) != 0 {
		goto dK
	}
dL:
	ie = m.G1
	if ie == 0 {
		goto dM
	}
dN:
	ip = m.G1
	if ip == 1 {
		f = bj
		g = c
		h = bk
		i = bl
		j = bm
		k = bn
		l = 19
		goto a
	}
	goto bo
dE:
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY - 8
	hZ = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(hZ)))
	h0 = *(*int32)(unsafe.Add(a, uint32(dL)))
	h1 = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	cr = h0
	dM = h1
	goto dF
dO:
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = 0
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik + 4
	il = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = ct
	*(*int32)(unsafe.Add(a, uint32(dP)+4)) = cu
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io + 8
	goto dN
dG:
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 - 4
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	dN = h8
	goto dH
dI:
	ia = m.G0
	cs = ia - 16
	m.G0 = cs
	*(*int32)(unsafe.Add(a, uint32(cs))) = cr
	ib = *(*int32)(unsafe.Add(a, _consts[6]))
	ct = ib
	cu = cs
	goto dJ
dK:
	m.StepsLeft = b - 1
	Fn3993(m, ct, 16996517, cu)
	a = m.M
	b = m.StepsLeft
	id = m.G1
	if id == 1 {
		goto dO
	}
	goto dL
dM:
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	base.Wasm_trap_unreachable()
	for {
	}
br:
	if az == 10 {
		goto dP
	}
	cy = az
dQ:
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = cy
	bp = cy
	goto bs
dP:
	cy = 1
	goto dQ
bt:
	m.StepsLeft = b - 1
	it = Fn8219(m, bp)
	a = m.M
	b = m.StepsLeft
	iu = m.G1
	if iu == 1 {
		f = bo
		g = bp
		h = cv
		i = az
		j = cw
		k = cx
		l = 20
		goto a
	}
	dQ = it
	goto bu
bw:
	br = dR
	goto bx
by:
	if br != 0 {
		E = v
		d3 = br
		d4 = bq
		goto ce
	}
	bs = q + 16
	goto bz
bA:
	m.StepsLeft = b - 1
	Fn8288(m, bs, v)
	a = m.M
	b = m.StepsLeft
	iy = m.G1
	if iy == 1 {
		f = v
		g = bs
		h = p
		i = s
		j = bq
		k = t
		l = 21
		goto a
	}
	goto bB
bC:
	ej = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(p))) = ej
	dS = base.I32_wrap_i64(ej)
	O = dS
	bt = dS & 1
	goto bD
bE:
	if bt != 0 {
		bu = bt
		goto j
	}
	iB = base.B2i32(O == 0)
	if O == 0 {
		bu = iB
		goto j
	}
	cz = O & 2
	if cz != 0 {
		bu = cz
		goto j
	}
	cA = cz
	goto bF
bG:
	m.StepsLeft = b - 1
	Fn4467(m, o, O)
	a = m.M
	b = m.StepsLeft
	iD = m.G1
	if iD == 1 {
		f = v
		g = O
		h = p
		i = s
		j = cA
		k = t
		l = 22
		goto a
	}
	goto bH
bI:
	iF = int32(*(*uint16)(unsafe.Add(a, uint32(v)+20)))
	iG = iF & 63999
	*(*uint16)(unsafe.Add(a, uint32(v)+20)) = uint16(iG)
	dT = *(*int32)(unsafe.Add(a, uint32(v)+16))
	dU = 6291456
	bv = dT
	D = base.B2i32(dT&dU != dU)
	goto bJ
bK:
	if D != 0 {
		dX = bv
		goto bO
	}
	dV = bv & -8126465
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = dV
	cB = dV
	goto bL
bM:
	dW = 1
	m.StepsLeft = b - 1
	Fn8321(m, v, dW)
	a = m.M
	b = m.StepsLeft
	iJ = m.G1
	if iJ == dW {
		f = v
		g = cB
		h = p
		i = s
		j = D
		k = t
		l = 23
		goto a
	}
	goto bN
bP:
	kr = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(p+24))) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(p+16))) = ks
	ek = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(p+8))) = ek
	dY = base.I32_wrap_i64(ek)
	aA = dY
	bw = base.B2i32(dY == 0)
	goto bQ
bR:
	if bw != 0 {
		cE = bw
		goto t
	}
	cC = aA & 3
	if cC != 0 {
		cE = cC
		goto t
	}
	cD = cC
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn4467(m, o, aA)
	a = m.M
	b = m.StepsLeft
	iN = m.G1
	if iN == 1 {
		f = aA
		g = cD
		h = p
		i = s
		j = D
		k = t
		l = 24
		goto a
	}
	goto bU
bV:
	dZ = *(*int32)(unsafe.Add(a, uint32(p+12)))
	aB = dZ
	bx = base.B2i32(dZ == 0)
	goto bW
bX:
	if bx != 0 {
		cH = bx
		goto u
	}
	cF = aB & 3
	if cF != 0 {
		cH = cF
		goto u
	}
	cG = cF
	goto bY
bZ:
	m.StepsLeft = b - 1
	Fn4467(m, o, aB)
	a = m.M
	b = m.StepsLeft
	iR = m.G1
	if iR == 1 {
		f = aB
		g = cG
		h = p
		i = s
		j = D
		k = t
		l = 25
		goto a
	}
	goto b0
b1:
	d0 = *(*int32)(unsafe.Add(a, uint32(p+16)))
	aC = d0
	by = base.B2i32(d0 == 0)
	goto b2
b3:
	if by != 0 {
		cK = by
		goto v
	}
	cI = aC & 3
	if cI != 0 {
		cK = cI
		goto v
	}
	cJ = cI
	goto b4
b5:
	m.StepsLeft = b - 1
	Fn4467(m, o, aC)
	a = m.M
	b = m.StepsLeft
	iV = m.G1
	if iV == 1 {
		f = aC
		g = cJ
		h = p
		i = s
		j = D
		k = t
		l = 26
		goto a
	}
	goto b6
b7:
	d1 = *(*int32)(unsafe.Add(a, uint32(p+20)))
	aD = d1
	bz = base.B2i32(d1 == 0)
	goto b8
b9:
	if bz != 0 {
		cN = bz
		goto w
	}
	cL = aD & 3
	if cL != 0 {
		cN = cL
		goto w
	}
	cM = cL
	goto ca
cb:
	m.StepsLeft = b - 1
	Fn4467(m, o, aD)
	a = m.M
	b = m.StepsLeft
	iZ = m.G1
	if iZ == 1 {
		f = aD
		g = cM
		h = p
		i = s
		j = D
		k = t
		l = 27
		goto a
	}
	goto cc
cd:
	cO = p + 28
	i1 = int32(*(*uint16)(unsafe.Add(a, uint32(cO))))
	d2 = i1&34815 | 18432
	*(*uint16)(unsafe.Add(a, uint32(cO))) = uint16(d2)
	aN = cO
	aO = d2
	aP = p
	aQ = s
	aR = D
	aS = t
	goto d
cf:
	d5 = p + 28
	i3 = int32(*(*uint16)(unsafe.Add(a, uint32(d5))))
	i4 = i3 & 34815
	*(*uint16)(unsafe.Add(a, uint32(d5))) = uint16(i4)
	d6 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	A = d6
	aE = base.B2i32(d6 == 2)
	goto cg
ch:
	d7 = i5
	goto ci
cj:
	i6 = m.G1
	if base.B2i32(i6 == 0)|base.B2i32(e == 28) != 0 {
		goto dR
	}
dS:
	i8 = m.G1
	if i8 == 0 {
		goto dT
	}
	bA = aE
dU:
	i9 = m.G1
	if base.B2i32(i9 == 0)|base.B2i32(e == 29) != 0 {
		goto dV
	}
dW:
	jb = m.G1
	if jb == 0 {
		goto dX
	}
	P = E
	V = bA
dY:
	jc = m.G1
	if jc == 0 {
		goto dZ
	}
d0:
	jd = m.G1
	if base.B2i32(jd == 0)|base.B2i32(e == 30) != 0 {
		goto d1
	}
g:
	jf = m.G1
	if base.B2i32(jf == 0)|base.B2i32(e == 31) != 0 {
		goto d2
	}
	cT = P
d3:
	j0 = m.G1
	if j0 == 0 {
		aN = cT
		aO = A
		aP = p
		aQ = s
		aR = V
		aS = t
		goto d
	}
	bE = cT
	aL = V
	goto ck
dR:
	m.StepsLeft = b - 1
	Fn8319(m, E, A, -1)
	a = m.M
	b = m.StepsLeft
	i7 = m.G1
	if i7 == 1 {
		f = E
		g = A
		h = p
		i = s
		j = aE
		k = t
		l = 28
		goto a
	}
	goto dS
dT:
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 2
	bA = q + 8
	goto dU
dV:
	m.StepsLeft = b - 1
	Fn8288(m, bA, E)
	a = m.M
	b = m.StepsLeft
	ja = m.G1
	if ja == 1 {
		f = E
		g = A
		h = p
		i = s
		j = bA
		k = t
		l = 29
		goto a
	}
	goto dW
dX:
	el = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(p))) = el
	d8 = base.I32_wrap_i64(el)
	P = d8
	V = d8 & 1
	goto dY
dZ:
	if V != 0 {
		goto g
	}
	if P == 0 {
		goto g
	}
	if P&2 != 0 {
		goto g
	}
	goto d0
d1:
	m.StepsLeft = b - 1
	Fn4467(m, o, P)
	a = m.M
	b = m.StepsLeft
	je = m.G1
	if je == 1 {
		f = P
		g = A
		h = p
		i = s
		j = V
		k = t
		l = 30
		goto a
	}
	goto g
d2:
	d9 = 0
	jg = m.G1
	if jg == 2 {
		goto d4
	}
	B = o
	bB = A
	cQ = d9
d5:
	jo = m.G1
	if jo == 2 {
		goto d6
	}
	W = d9
d7:
	jv = m.G1
	ea = 0
	if base.B2i32(jv == ea)|base.B2i32(W == ea) != 0 {
		goto d8
	}
	F = bB
d9:
	jy = m.G1
	if jy != 0 {
		goto ea
	}
	aF = base.B2i32(B == 0)
eb:
	jz = m.G1
	if jz == 0 {
		goto ec
	}
	aG = aF
ed:
	jA = m.G1
	if aG != 0 {
		goto ee
	}
	eb = 1
ef:
	if eb != 0 {
		goto eg
	}
eh:
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(W == 2) != 0 {
		goto ei
	}
	aH = aG
ej:
	jG = m.G1
	if jG == 0 {
		goto ek
	}
	bC = aH
el:
	jJ = m.G1
	if jJ == 0 {
		goto em
	}
en:
	jK = m.G1
	if base.B2i32(jK == 0)|base.B2i32(W == 3) != 0 {
		goto eo
	}
n:
	jM = m.G1
	if jM == 0 {
		goto ep
	}
	bD = bC
o:
	jN = m.G1
	if base.B2i32(jN == 0)|base.B2i32(W == 4) != 0 {
		goto eq
	}
er:
	jP = m.G1
	if jP == 0 {
		goto es
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	jZ = m.G1
	if jZ == 1 {
		f = P
		g = A
		h = p
		i = s
		j = V
		k = t
		l = 31
		goto a
	}
	cT = ee
	goto d3
d4:
	jh = m.G2
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = jj - 12
	jk = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(jk)))
	jl = *(*int32)(unsafe.Add(a, uint32(cP)))
	jm = *(*int32)(unsafe.Add(a, uint32(cP)+8))
	jn = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	B = jl
	bB = jn
	cQ = jm
	goto d5
c:
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = aK
	jS = m.G2
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jU + 4
	jV = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = B
	*(*int32)(unsafe.Add(a, uint32(cS)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(cS)+8)) = aJ
	jW = m.G2
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = jY + 12
	ee = 0
	goto C
d6:
	jp = m.G2
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = jr - 4
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	W = ju
	goto d7
d8:
	m.StepsLeft = b - 1
	jw = Fn8226(m, bB)
	a = m.M
	b = m.StepsLeft
	jx = m.G1
	if jx == 1 {
		aI = bB
		aJ = cQ
		aK = 0
		goto c
	}
	F = jw
	goto d9
ea:
	aF = cQ
	goto eb
ec:
	if aF != 0 {
		bD = aF
		goto o
	}
	if B&3 != 0 {
		bD = aF
		goto o
	}
	cR = *(*int32)(unsafe.Add(a, uint32(B)))
	if cR&2048 != 0 {
		bD = cR
		goto o
	}
	aG = base.B2i32(cR&16415 != 16389)
	goto ed
ee:
	eb = jA
	goto ef
eg:
	jB = m.G1
	if base.B2i32(jB == 0)|base.B2i32(W == 1) != 0 {
		goto et
	}
eu:
	goto eh
et:
	m.StepsLeft = b - 1
	Fn7564(m, B)
	a = m.M
	b = m.StepsLeft
	ec = 1
	jC = m.G1
	if jC == ec {
		aI = F
		aJ = aG
		aK = ec
		goto c
	}
	goto eu
ei:
	m.StepsLeft = b - 1
	jE = Fn8214(m, B)
	a = m.M
	b = m.StepsLeft
	jF = m.G1
	if jF == 1 {
		aI = F
		aJ = aG
		aK = 2
		goto c
	}
	aH = jE
	goto ej
ek:
	*(*int32)(unsafe.Add(a, uint32(aH+20))) = 2
	*(*int32)(unsafe.Add(a, uint32(aH+16))) = F
	ed = aH + 28
	jH = int32(*(*uint16)(unsafe.Add(a, uint32(ed))))
	jI = jH&34815 | 4096
	*(*uint16)(unsafe.Add(a, uint32(ed))) = uint16(jI)
	bC = base.B2i32(F == 0)
	goto el
em:
	if bC != 0 {
		goto n
	}
	if F&3 != 0 {
		goto n
	}
	goto en
eo:
	m.StepsLeft = b - 1
	Fn4467(m, B, F)
	a = m.M
	b = m.StepsLeft
	jL = m.G1
	if jL == 1 {
		aI = F
		aJ = bC
		aK = 3
		goto c
	}
	goto n
ep:
	ee = B
	goto C
eq:
	m.StepsLeft = b - 1
	Fn4103(m, B)
	a = m.M
	b = m.StepsLeft
	jO = m.G1
	if jO == 1 {
		aI = F
		aJ = bD
		aK = 4
		goto c
	}
	goto er
es:
	base.Wasm_trap_unreachable()
	for {
	}
cl:
	m.StepsLeft = b - 1
	Fn8289(m, q, bE)
	a = m.M
	b = m.StepsLeft
	j2 = m.G1
	if j2 == 1 {
		f = bE
		g = A
		h = p
		i = s
		j = aL
		k = t
		l = 32
		goto a
	}
	goto cm
cn:
	em = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(p))) = em
	ef = base.I32_wrap_i64(em)
	Q = ef
	aM = ef & 1
	goto co
cp:
	if aM != 0 {
		goto e
	}
	if Q == 0 {
		goto e
	}
	if Q&2 != 0 {
		goto e
	}
	goto cq
cr:
	m.StepsLeft = b - 1
	Fn4467(m, o, Q)
	a = m.M
	b = m.StepsLeft
	j6 = m.G1
	if j6 == 1 {
		f = Q
		g = aM
		h = p
		i = s
		j = aL
		k = t
		l = 33
		goto a
	}
	goto e
cs:
	m.StepsLeft = b - 1
	j8 = Fn8233(m, o)
	a = m.M
	b = m.StepsLeft
	j9 = m.G1
	if j9 == 1 {
		f = Q
		g = aM
		h = p
		i = s
		j = aL
		k = t
		l = 34
		goto a
	}
	goto ct
cu:
	m.G0 = q - -64
	m.StepsLeft = b
	return o
cv:
	m.StepsLeft = b - 1
	Fn4103(m, o)
	a = m.M
	b = m.StepsLeft
	kc = m.G1
	if kc == 1 {
		f = bF
		g = bG
		h = bH
		i = bI
		j = bJ
		k = bK
		l = 35
		goto a
	}
	goto cw
cx:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8523(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, hy, hz, hA, hB, hC, F, hD, hE, hF, hG, hH, hI, hJ, hK, hL int32
	var c, d, w, d6, d7, x, y, aa, z, hM, hN, hO, hP, hQ, hR, hS int32
	var e, hT, hU, d8, G, o, hV, hW, hX, cq, cr, d9, ea, hY, hZ, h0 int32
	var h1, cs, eb, ec, h2, h3, ed, a9, ba, bb, h4, ee, ct, h5, ef, h6 int32
	var h7, h8, bc, h9, bd, ia, aw, ib, ic, id, ie, ig, be, ih, ii, ij int32
	var ik, bf, eg, eh, ei, il, im, in, io, ip, iq, ir, ej, is, it, cu int32
	var ek, el, em, en, eo, iu, bg, iv, ep, bh, eq, bi, iw, er, ix, es int32
	var et, eu, ev, ew, iy, cv, cw, iz, ex, iA, iB, iC, iD, iE, iF, iG int32
	var iH, bj, iI, iJ, iK, ey, iL, ez, iM, eA, iN, eB, aj, A, ab, ax int32
	var ay, iO, eC, iP, cx, iQ, iR, iS, iT, iU, eD, iV, iW, eE, eF, iX int32
	var iY, iZ, i0, i1, i2, i3, eG, i4, i5, eH, i6, bk, bl, i7, i8, eI int32
	var bm, i9, eJ, ja, jb, eK, cy, jc, jd, je, jf, jg, jh, ji, eL, jj int32
	var jk, jl, eM, jm, N, jn, jo, jp, jq, jr, js, eN, bn, p, jt, ju int32
	var az, q, jv, eO, jw, bo, jx, jy, jz, jA, jB, cz, jC, jD, jE, ac int32
	var cA, cB, jF, jG, jH, jI, jJ, jK, jL, cC, jM, eP, jN, jO, ad, jP int32
	var cD, jQ, cE, eQ, eR, eS, eT, eU, eV, eW, eX, bp, eY, jR, cF, jS int32
	var jT, eZ, jU, jV, e0, e1, e2, e3, jW, jX, jY, jZ, j0, j1, cG, j2 int32
	var j3, j4, e4, j5, B, j6, j7, aA, j8, e5, j9, cH, ka, kb, kc, kd int32
	var ke, e6, kf, kg, e7, e8, kh, ki, kj, kk, kl, km, kn, e9, ko, kp int32
	var fa, kq, bq, br, kr, ks, fb, bs, kt, fc, ku, kv, fd, cI, kw, kx int32
	var ky, kz, kA, kB, kC, fe, kD, kE, kF, ff, kG, O, kH, kI, kJ, kK int32
	var kL, kM, fg, cJ, ak, kN, fh, cK, kO, fi, kP, kQ, C, kR, kS, kT int32
	var kU, kV, kW, cL, kX, kY, kZ, cM, aB, cN, k0, k1, k2, k3, k4, k5 int32
	var k6, fj, k7, fk, cO, k8, fl, k9, la, lb, lc, ld, le, lf, lg, cP int32
	var lh, li, lj, fm, lk, cQ, ll, lm, fn, ln, lo, lp, ae, lq, al, lr int32
	var ls, lt, lu, lv, bt, lw, lx, ly, lz, am, fo, fp, fq, lA, lB, lC int32
	var lD, lE, lF, lG, fr, lH, lI, cR, bu, lJ, lK, fs, ft, fu, fv, bv int32
	var cS, cT, fw, lL, bw, lM, lN, fx, aC, bx, lO, fy, lP, fz, lQ, lR int32
	var cU, lS, fA, lT, lU, lV, fB, cV, lW, lX, lY, lZ, l3, l4, l5, by int32
	var l6, l7, l8, fC, l9, H, ma, bz, mb, cW, cX, mc, md, aD, me, bA int32
	var mf, mg, mh, mi, mj, aE, mk, ml, mm, mn, mo, an, fD, fE, fF, cY int32
	var mp, mq, mr, ms, mt, mu, mv, cZ, mw, mx, fG, my, mz, bB, aF, af int32
	var mA, bC, mB, fH, mC, fI, mD, fJ, mE, fK, mF, c0, bD, mG, c1, mH int32
	var mI, aG, mJ, fL, mK, mL, mM, mN, mO, mP, mQ, fM, fN, fO, mR, mS int32
	var mT, mU, mV, mW, aH, mX, mY, mZ, m0, m1, fP, c2, bE, m2, fQ, bF int32
	var m3, ao, m4, m5, m6, m7, m8, bG, m9, na, nb, nc, ap, fR, fS, fT int32
	var nd, ne, nf, ng, nh, ni, nj, fU, nk, nl, c3, bH, nm, nn, fV, fW int32
	var fX, fY, bI, c4, c5, fZ, no, bJ, np, nq, f0, aI, bK, nr, f1, ns int32
	var f2, nt, nu, c6, nv, f3, nw, nx, ny, f4, c7, nz, nA, nB, nC, nD int32
	var nE, nF, bL, nG, nH, nI, f5, nJ, c8, nK, bM, bN, nL, nM, f6, ag int32
	var D, nN, nO, bO, nP, nQ, c9, nR, f7, nS, bP, nT, nU, nV, nW, aJ int32
	var nX, nY, bQ, nZ, n0, n1, r, n2, da, n3, s, aK, n4, bR, n5, db int32
	var aL, n6, dc, f8, n7, n8, dd, f9, n9, oa, de, ga, ob, oc, gb, bS int32
	var od, df, gc, aM, oe, of, og, aq, oh, bT, oi, oj, ok, aN, ol, bU int32
	var om, bV, on, oo, op, gd, ge, u, oq, gf, aO, v, or, bW, os, dg int32
	var aP, ot, dh, gg, ou, ov, di, gh, ow, ox, dj, gi, oy, oz, gj, bX int32
	var oA, dk, gk, ar, oB, gl, oC, oD, oE, oF, oG, gm, oH, oI, aQ, gn int32
	var oJ, oK, oL, oM, oN, oO, oP, gp, oQ, oR, dl, oS, gq, oT, oU, gr int32
	var oV, oW, oX, oY, oZ, o0, o1, gs, o2, o3, o4, gt, o5, P, o6, o7 int32
	var o8, o9, dm, pa, pb, pc, pd, pe, dn, pf, pg, ph, do, I, gu, pi int32
	var pj, pk, pl, pm, pn, po, dp, pp, pq, dq, gv, bY, pr, ps, pt, gw int32
	var pu, pv, dr, pw, bZ, px, py, gx, pz, gy, pA, gz, gA, pB, pC, pD int32
	var pE, pF, pG, ds, pH, pI, pJ, gB, pK, aR, pL, pM, pN, aS, pO, pP int32
	var pQ, ah, Q, pR, pS, pT, pU, pV, pW, pX, gC, pY, pZ, b0, aT, p0 int32
	var p1, p2, p3, p4, p5, p6, aU, p7, b1, p8, dt, aV, p9, du, gD, qa int32
	var qb, dv, gE, qc, qd, dw, gF, qe, qf, gG, b2, qg, dx, gH, dy, qh int32
	var gI, gJ, qi, qj, qk, ql, qm, gK, qn, qo, aW, gL, qp, qq, qr, qs int32
	var qt, qu, qv, gM, qw, qx, dz, qy, gN, qz, qA, gO, qB, qC, qD, qE int32
	var qF, qG, qH, gP, qI, qJ, qK, gQ, qL, R, qM, qN, gR, qO, qP, dA int32
	var qQ, qR, qS, qT, qU, dB, qV, qW, qX, dC, J, gS, qY, qZ, q0, q1 int32
	var q2, q3, q4, dD, q5, q6, dE, gT, b3, q7, q8, q9, gU, ra, rb, dF int32
	var rc, dG, rd, re, gV, rf, rg, gW, gX, rh, ri, rj, rk, rl, rm, dH int32
	var rn, ro, rp, rq, rr, rs, rt, gY, ru, b4, b5, rv, rw, rx, ry, rz int32
	var rA, gZ, rB, rC, rD, g0, rE, b6, rF, rG, rH, rI, rJ, rK, S, rL int32
	var rM, rN, rO, rP, rQ, rR, rS, b7, E, g1, as, aX, g2, ai, dI, rT int32
	var rU, rV, rW, rX, rY, rZ, b8, r0, r1, g3, r2, dJ, aY, r3, g4, dK int32
	var r4, g5, dL, r5, r6, r7, r8, r9, g6, sa, sb, g7, g8, sc, sd, se int32
	var sf, sg, sh, si, g9, sj, sk, ha, sl, b9, ca, sm, sn, hb, cb, so int32
	var hc, sp, sq, hd, dM, sr, ss, st, su, sv, sw, sx, he, sy, sz, sA int32
	var hf, sB, K, sC, sD, sE, sF, hg, at, cc, sG, dN, sH, cd, aZ, a0 int32
	var sI, sJ, hh, sK, ce, sL, hi, sM, hj, hk, cf, au, cg, ch, sN, hl int32
	var hm, hn, ho, dO, dP, dQ, a1, sO, dR, sP, sQ, sR, sS, hp, sT, sU int32
	var dS, dT, dU, dV, dW, sV, sW, sX, sY, sZ, s0, T, s1, s2, s3, s4 int32
	var U, V, W, X, Y, Z, s5, hq, ci, cj, ck, cl, cm, cn, s6, s7 int32
	var a2, s8, s9, ta, tb, tc, td, te, tf, co, tg, th, ti, tj, tk, tl int32
	var tm, tn, hr, to, tp, hs, tq, tr, ts, tt, tu, tv, ht, tw, tx, ty int32
	var tz, tA, hu, tB, cp, tC, tD, tE, tF, av, a3, a4, a5, a6, a7, a8 int32
	var tG, tH, tI, dX, dY, dZ, d0, d1, d2, d3, tJ, tK, d4, tL, tM, tN int32
	var f, g, h, i, j, k, l, n, tO, tP, tQ, tR, tS, tT, L, tU int32
	var tV, tW int32
	var hv, tX, hw, hx, tY, tZ, t0, d5 int64
	_, _, _, _, _, _, _ = mH, mI, mM, mO, o7, qN, re
	t = 0
	hy = m.G1
	if hy == 2 {
		goto ad
	}
	c = l0
	d = l1
	w = l2
	d6 = t
	d7 = t
	x = t
	y = t
	aa = t
	z = t
ae:
	hM = m.G1
	if hM == 2 {
		goto af
	}
	e = t
ag:
	hT = m.G1
	if hT == 0 {
		goto ah
	}
	G = d6
	o = d7
ai:
	hV = m.G1
	if hV == 0 {
		goto aj
	}
	ba = G
	bb = aa
ak:
	h4 = m.G1
	if ba != 0 {
		goto al
	}
	ee = 1
am:
	ct = 0
	h5 = m.G1
	if base.B2i32(h5 == ct)|base.B2i32(e == ct) != 0 {
		goto an
	}
	ef = ct
ao:
	if ef != 0 {
		goto ap
	}
aq:
	h7 = m.G1
	if h7 == 0 {
		goto ar
	}
	bc = ba
as:
	h9 = m.G1
	if h9 == 0 {
		goto at
	}
	bd = bc
au:
	ia = m.G1
	if base.B2i32(ia == 0)|base.B2i32(e == 1) != 0 {
		goto av
	}
aw:
	ez = bd
ax:
	iM = m.G1
	if iM == 0 {
		goto ay
	}
	aj = ez
	A = x
	ab = y
	ax = bb
	ay = z
az:
	iO = m.G1
	if ay != 0 {
		goto aA
	}
	eC = 1
aB:
	if eC == 0 {
		bn = aj
		p = ay
		goto i
	}
	iP = m.G1
	if base.B2i32(iP == 0)|base.B2i32(e == 2) != 0 {
		goto aC
	}
	N = ay
aD:
	jn = m.G1
	if jn == 0 {
		goto aE
	}
aF:
	jq = m.G1
	if base.B2i32(jq == 0)|base.B2i32(e == 3) != 0 {
		goto aG
	}
	eN = aj
aH:
	bn = eN
	p = N
i:
	jt = m.G1
	if jt == 0 {
		goto aI
	}
	az = bn
	q = ax
aJ:
	jv = m.G1
	if az != 0 {
		goto aK
	}
	eO = 1
aL:
	if eO != 0 {
		goto aM
	}
	fP = az
	c2 = A
	bE = ab
aN:
	m2 = m.G1
	if m2 == 0 {
		goto aO
	}
	bF = fP
aP:
	m3 = m.G1
	if base.B2i32(m3 == 0)|base.B2i32(e == 13) != 0 {
		goto aQ
	}
	c8 = bF
aR:
	nK = m.G1
	if nK == 0 {
		goto aS
	}
	bM = c8
	bN = c2
aT:
	nL = m.G1
	if base.B2i32(nL == 0)|base.B2i32(e == 14) != 0 {
		goto aU
	}
aV:
	f6 = bM
	ag = bN
	D = bE
aW:
	nN = m.G1
	if nN == 0 {
		goto aX
	}
	bP = f6
aY:
	nT = m.G1
	if base.B2i32(nT == 0)|base.B2i32(e == 15) != 0 {
		goto aZ
	}
a0:
	nV = m.G1
	if nV == 0 {
		goto a1
	}
	aJ = bP
a2:
	nX = m.G1
	if nX == 0 {
		goto a3
	}
	bQ = aJ
a4:
	nZ = m.G1
	if base.B2i32(nZ == 0)|base.B2i32(e == 16) != 0 {
		goto a5
	}
	r = q
a6:
	n2 = m.G1
	if n2 == 0 {
		goto a7
	}
	s = bQ
	aK = ag
a8:
	n4 = m.G1
	if n4 == 0 {
		goto a9
	}
	aM = c
ba:
	oe = m.G1
	if base.B2i32(oe == 0)|base.B2i32(e == 17) != 0 {
		goto bb
	}
bc:
	og = m.G1
	if og == 0 {
		U = aM
		V = d
		W = s
		X = aK
		Y = D
		Z = r
		goto b
	}
	aq = aM
bd:
	oh = m.G1
	if oh != 0 {
		goto be
	}
	bT = o + 60
bf:
	oi = m.G1
	if base.B2i32(oi == 0)|base.B2i32(e == 18) != 0 {
		goto bg
	}
	aN = D
bh:
	ol = m.G1
	if ol != 0 {
		goto bi
	}
	bU = base.B2i32(aN != 2)
bj:
	om = m.G1
	if om == 0 {
		goto bk
	}
	bV = bU
bl:
	on = m.G1
	if base.B2i32(on == 0)|base.B2i32(e == 19) != 0 {
		goto bm
	}
	gd = aN
bn:
	ge = bV
	u = gd
bo:
	oq = m.G1
	if oq == 0 {
		goto bp
	}
	aO = aq
	v = ge
bq:
	or = m.G1
	if or == 0 {
		goto br
	}
	ar = d
bs:
	oB = m.G1
	if base.B2i32(oB == 0)|base.B2i32(e == 20) != 0 {
		goto bt
	}
	P = aO
bu:
	o6 = m.G1
	if base.B2i32(o6 == 0)|base.B2i32(e == 21) != 0 {
		goto bv
	}
bw:
	o9 = m.G1
	if base.B2i32(o9 == 0)|base.B2i32(e == 22) != 0 {
		goto bx
	}
	aR = ar
by:
	pL = m.G1
	if base.B2i32(pL == 0)|base.B2i32(e == 23) != 0 {
		goto bz
	}
	aS = P
bA:
	pO = m.G1
	if base.B2i32(pO == 0)|base.B2i32(e == 24) != 0 {
		goto bB
	}
bC:
	pQ = m.G1
	if pQ == 0 {
		U = aS
		V = aR
		W = s
		X = v
		Y = u
		Z = r
		goto b
	}
	ah = aS
	Q = aR
j:
	pR = m.G1
	if pR == 0 {
		goto bD
	}
bE:
	pS = m.G1
	if base.B2i32(pS == 0)|base.B2i32(e == 25) != 0 {
		goto bF
	}
	b6 = ah
bG:
	rF = m.G1
	if base.B2i32(rF == 0)|base.B2i32(e == 26) != 0 {
		goto bH
	}
bI:
	U = b6
	V = Q
	W = s
	X = v
	Y = u
	Z = r
b:
	s5 = m.G1
	if s5 == 0 {
		goto bJ
	}
	hq = U
	ci = V
	cj = W
	ck = X
	cl = Y
	cm = Z
	cn = p
bK:
	s6 = m.G1
	if s6 == 0 {
		goto bL
	}
	a2 = hq
bM:
	s8 = m.G1
	if base.B2i32(s8 == 0)|base.B2i32(e == 27) != 0 {
		goto bN
	}
	cp = ci
bO:
	tC = m.G1
	if tC == 0 {
		goto bP
	}
bQ:
	tD = m.G1
	if base.B2i32(tD == 0)|base.B2i32(e == 28) != 0 {
		goto bR
	}
bS:
	tF = m.G1
	if tF == 0 {
		goto bT
	}
	av = a2
	a3 = cp
	a4 = cj
	a5 = ck
	a6 = cl
	a7 = cm
	a8 = cn
e:
	tG = m.G1
	if base.B2i32(tG == 0)|base.B2i32(e == 29) != 0 {
		goto bU
	}
bV:
	tI = m.G1
	if tI == 0 {
		goto bW
	}
	dX = av
	dY = a3
	dZ = a4
	d0 = a5
	d1 = a6
	d2 = a7
	d3 = a8
k:
	tJ = m.G1
	if tJ == 0 {
		goto bX
	}
	d4 = dX
bY:
	tL = m.G1
	if base.B2i32(tL == 0)|base.B2i32(e == 30) != 0 {
		goto bZ
	}
b0:
	tN = m.G1
	if tN == 0 {
		goto b1
	}
	m.StepsLeft = b
	return
ad:
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB - 36
	hC = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(hC)))
	hD = *(*int32)(unsafe.Add(a, uint32(F)))
	hE = *(*int32)(unsafe.Add(a, uint32(F)+8))
	hF = *(*int32)(unsafe.Add(a, uint32(F)+12))
	hG = *(*int32)(unsafe.Add(a, uint32(F)+16))
	hH = *(*int32)(unsafe.Add(a, uint32(F)+20))
	hI = *(*int32)(unsafe.Add(a, uint32(F)+24))
	hJ = *(*int32)(unsafe.Add(a, uint32(F)+28))
	hK = *(*int32)(unsafe.Add(a, uint32(F)+32))
	hL = *(*int32)(unsafe.Add(a, uint32(F)+4))
	c = hD
	d = hL
	w = hE
	d6 = hF
	d7 = hG
	x = hH
	y = hI
	aa = hJ
	z = hK
	goto ae
a:
	tO = m.G2
	tP = *(*int32)(unsafe.Add(a, uint32(tO)))
	*(*int32)(unsafe.Add(a, uint32(tP))) = n
	tQ = m.G2
	tR = m.G2
	tS = *(*int32)(unsafe.Add(a, uint32(tR)))
	*(*int32)(unsafe.Add(a, uint32(tQ))) = tS + 4
	tT = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(tT)))
	*(*int32)(unsafe.Add(a, uint32(L))) = f
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(L)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(L)+32)) = l
	tU = m.G2
	tV = m.G2
	tW = *(*int32)(unsafe.Add(a, uint32(tV)))
	*(*int32)(unsafe.Add(a, uint32(tU))) = tW + 36
	m.StepsLeft = b
	return
af:
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP - 4
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	e = hS
	goto ag
ah:
	hU = m.G0
	d8 = hU - 80
	m.G0 = d8
	G = base.B2i32(c == 2)
	o = d8
	goto ai
aj:
	if G != 0 {
		hq = c
		ci = d
		cj = G
		ck = x
		cl = y
		cm = aa
		cn = z
		goto bK
	}
	hv = *(*int64)(unsafe.Add(a, uint32(c+80)))
	if hv == 0 {
		goto b2
	}
	h1 = m.G0
	cs = h1 - 16
	m.G0 = cs
	eb = *(*int32)(unsafe.Add(a, _consts[24]))
	if eb != 0 {
		goto b3
	}
	ec = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(cs)+12)) = ec
	h2 = *(*int32)(unsafe.Add(a, uint32(ec+28)))
	h3 = *(*int32)(unsafe.Add(a, uint32(h2+12)))
	ed = h3
b4:
	tX = *(*int64)(unsafe.Add(a, uint32(ed+8)))
	m.G0 = cs + 16
	if base.B2i32(hv == tX) == 0 {
		dX = c
		dY = d
		dZ = G
		d0 = x
		d1 = y
		d2 = aa
		d3 = z
		goto k
	}
l:
	if c == 0 {
		av = c
		a3 = d
		a4 = G
		a5 = x
		a6 = y
		a7 = aa
		a8 = z
		goto e
	}
	if c&3 != 0 {
		av = c
		a3 = d
		a4 = G
		a5 = x
		a6 = y
		a7 = aa
		a8 = z
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a9&2048 != 0 {
		av = c
		a3 = d
		a4 = G
		a5 = x
		a6 = y
		a7 = a9
		a8 = z
		goto e
	}
	ba = base.B2i32(a9&16415 != 16389)
	bb = a9
	goto ak
b2:
	hW = *(*int32)(unsafe.Add(a, _consts[24]))
	if hW != 0 {
		goto l
	}
	hX = m.G0
	cq = 16
	cr = hX - cq
	m.G0 = cr
	d9 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(cr)+12)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(d9+28)))
	hY = *(*int32)(unsafe.Add(a, uint32(ea+12)))
	hZ = *(*int32)(unsafe.Add(a, uint32(ea+cq)))
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ+32)))
	m.G0 = cr + cq
	if h0 == hY {
		goto l
	}
	dX = c
	dY = d
	dZ = G
	d0 = x
	d1 = y
	d2 = aa
	d3 = z
	goto k
b3:
	ed = eb
	goto b4
al:
	ee = h4
	goto am
an:
	ef = ee
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn7564(m, c)
	a = m.M
	b = m.StepsLeft
	h6 = m.G1
	if h6 == 1 {
		f = c
		g = d
		h = ba
		i = x
		j = y
		k = bb
		l = z
		n = 0
		goto a
	}
	goto aq
ar:
	hw = 0
	*(*int64)(unsafe.Add(a, uint32(o)+72)) = hw
	*(*int64)(unsafe.Add(a, uint32(o)+64)) = hw
	h8 = *(*int32)(unsafe.Add(a, _consts[24]))
	bc = h8
	goto as
at:
	if bc != 0 {
		ez = bc
		goto ax
	}
	bd = o + 60
	goto au
av:
	aw = 0
	ib = m.G1
	if ib == 2 {
		goto b5
	}
	bf = bd
	eg = aw
	eh = aw
	ei = aw
b6:
	il = m.G1
	if il == 2 {
		goto b7
	}
	ej = aw
b8:
	is = m.G1
	if is == 0 {
		goto b9
	}
	ep = aw
	bh = eg
	eq = eh
	bi = ei
ca:
	iw = m.G1
	if iw == 0 {
		goto cb
	}
	cw = eq
cc:
	iz = m.G1
	ex = 0
	if base.B2i32(iz == ex)|base.B2i32(ej == ex) != 0 {
		goto cd
	}
m:
	iB = m.G1
	if iB == 0 {
		goto ce
	}
n:
	ey = 1
	iL = m.G1
	if iL == ey {
		f = c
		g = d
		h = bd
		i = x
		j = y
		k = bb
		l = z
		n = ey
		goto a
	}
	goto aw
b5:
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie - 16
	ig = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(ig)))
	ih = *(*int32)(unsafe.Add(a, uint32(be)))
	ii = *(*int32)(unsafe.Add(a, uint32(be)+4))
	ij = *(*int32)(unsafe.Add(a, uint32(be)+8))
	ik = *(*int32)(unsafe.Add(a, uint32(be)+12))
	bf = ih
	eg = ik
	eh = ii
	ei = ij
	goto b6
cf:
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = 0
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG + 4
	iH = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bf
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = cw
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = bh
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK + 16
	goto n
b7:
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io - 4
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	ej = ir
	goto b8
b9:
	it = m.G0
	cu = it - 16
	m.G0 = cu
	ek = *(*int32)(unsafe.Add(a, _consts[46]))
	el = *(*int32)(unsafe.Add(a, _consts[24]))
	if el != 0 {
		bg = el
		goto o
	}
	em = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(cu)+8)) = em
	en = 0
	eo = *(*int32)(unsafe.Add(a, uint32(em+28)))
	if eo == en {
		bg = en
		goto o
	}
	iu = *(*int32)(unsafe.Add(a, uint32(eo+12)))
	bg = iu
o:
	iv = *(*int32)(unsafe.Add(a, uint32(ek+44)))
	ep = base.B2i32(bg != iv)
	bh = cu
	eq = bg
	bi = ek
	goto ca
cb:
	if ep == 0 {
		goto cg
	}
	et = *(*int32)(unsafe.Add(a, _consts[24]))
	if et != 0 {
		cv = et
		goto p
	}
	eu = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = eu
	ev = 0
	ew = *(*int32)(unsafe.Add(a, uint32(eu+28)))
	if ew == ev {
		cv = ev
		goto p
	}
	iy = *(*int32)(unsafe.Add(a, uint32(ew+12)))
	cv = iy
p:
	cw = cv
	goto cc
cg:
	er = bi + 48
	ix = *(*int32)(unsafe.Add(a, uint32(er)))
	es = ix + 1
	*(*int32)(unsafe.Add(a, uint32(er))) = es
	*(*int32)(unsafe.Add(a, uint32(bf))) = es
	goto m
cd:
	m.StepsLeft = b - 1
	Fn9086(m, cw, bi, bf)
	a = m.M
	b = m.StepsLeft
	iA = m.G1
	if iA == 1 {
		goto cf
	}
	goto m
ce:
	m.G0 = bh + 16
	goto n
ay:
	eA = 0
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	eB = c + 16
	aj = eB
	A = eB
	ab = base.B2i32(w == eA)
	ax = base.B2i32(w&3 != eA)
	ay = iN & 64
	goto az
aA:
	eC = iO
	goto aB
aC:
	cx = 0
	iQ = m.G1
	if iQ == 2 {
		goto ch
	}
	eE = cx
	eF = cx
ci:
	iX = m.G1
	if iX == 2 {
		goto cj
	}
	eG = cx
ck:
	i4 = m.G1
	if i4 == 0 {
		goto cl
	}
	bk = eE
	bl = eF
cm:
	i7 = m.G1
	if i7 == 0 {
		goto cn
	}
	bm = bk
co:
	i9 = m.G1
	eJ = 0
	if base.B2i32(i9 == eJ)|base.B2i32(eG == eJ) != 0 {
		goto cp
	}
	eK = bm
cq:
	cy = eK
q:
	jc = m.G1
	if jc == 0 {
		goto cr
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	jm = m.G1
	if jm == 1 {
		f = c
		g = d
		h = aj
		i = A
		j = ab
		k = ax
		l = ay
		n = 2
		goto a
	}
	N = eM
	goto aD
ch:
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT - 8
	iU = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(iU)))
	iV = *(*int32)(unsafe.Add(a, uint32(eD)))
	iW = *(*int32)(unsafe.Add(a, uint32(eD)+4))
	eE = iV
	eF = iW
	goto ci
cs:
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(je))) = 0
	jf = m.G2
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jh + 4
	ji = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = bm
	*(*int32)(unsafe.Add(a, uint32(eL)+4)) = bl
	jj = m.G2
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = jl + 8
	eM = 0
	goto r
cj:
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 - 4
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	eG = i3
	goto ck
cl:
	i5 = m.G0
	eH = i5 - 16
	m.G0 = eH
	i6 = *(*int32)(unsafe.Add(a, _consts[47]))
	bk = i6
	bl = eH
	goto cm
cn:
	if bk == 0 {
		goto ct
	}
	i8 = *(*int32)(unsafe.Add(a, _consts[48]))
	if i8 == 0 {
		cy = bk
		goto q
	}
	eI = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = eI
	bm = eI
	goto co
ct:
	cy = 18709248
	goto q
cp:
	m.StepsLeft = b - 1
	ja = Fn8865(m, bm)
	a = m.M
	b = m.StepsLeft
	jb = m.G1
	if jb == 1 {
		goto cs
	}
	eK = ja
	goto cq
cr:
	m.G0 = bl + 16
	eM = cy
	goto r
aE:
	if N == 0 {
		goto s
	}
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(N+72))))
	if jo != 0 {
		goto s
	}
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(N+73))))
	if jp != 1 {
		bn = aj
		p = N
		goto i
	}
s:
	goto aF
aG:
	m.StepsLeft = b - 1
	jr = Fn3392(m, c, N)
	a = m.M
	b = m.StepsLeft
	js = m.G1
	if js == 1 {
		f = c
		g = d
		h = aj
		i = A
		j = ab
		k = ax
		l = N
		n = 3
		goto a
	}
	eN = jr
	goto aH
aI:
	ju = *(*int32)(unsafe.Add(a, uint32(bn+20)))
	az = ju
	q = ab | ax
	goto aJ
aK:
	eO = jv
	goto aL
aM:
	jw = m.G1
	if base.B2i32(jw == 0)|base.B2i32(e == 4) != 0 {
		goto cu
	}
	B = ab
cv:
	j6 = m.G1
	if j6 == 0 {
		goto cw
	}
	aA = az
cx:
	j8 = m.G1
	if aA != 0 {
		goto cy
	}
	e5 = 1
cz:
	if e5 == 0 {
		cJ = aA
		ak = A
		goto t
	}
	j9 = m.G1
	if base.B2i32(j9 == 0)|base.B2i32(e == 5) != 0 {
		goto cA
	}
	O = aA
cB:
	kH = m.G1
	if kH == 0 {
		goto cC
	}
cD:
	kK = m.G1
	if base.B2i32(kK == 0)|base.B2i32(e == 6) != 0 {
		goto cE
	}
	fg = A
cF:
	cJ = O
	ak = fg
t:
	kN = m.G1
	if kN == 0 {
		goto cG
	}
	cK = cJ
cH:
	kO = m.G1
	if base.B2i32(kO == 0)|base.B2i32(e == 7) != 0 {
		goto cI
	}
	C = cK
cJ:
	kR = m.G1
	if base.B2i32(kR == 0)|base.B2i32(e == 8) != 0 {
		goto cK
	}
	cQ = ak
cL:
	ll = m.G1
	if ll == 0 {
		goto cM
	}
cN:
	lm = m.G1
	if q != 0 {
		goto cO
	}
	fn = 1
cP:
	if fn != 0 {
		goto cQ
	}
cR:
	lp = m.G1
	if lp != 0 {
		goto cS
	}
	ae = C + 4
cT:
	lq = m.G1
	if base.B2i32(lq == 0)|base.B2i32(e == 10) != 0 {
		goto cU
	}
	H = B
cV:
	ma = m.G1
	if ma == 0 {
		goto cW
	}
	bz = C
cX:
	mb = m.G1
	if mb == 0 {
		goto cY
	}
	cX = bz
cZ:
	mc = m.G1
	if base.B2i32(mc == 0)|base.B2i32(e == 11) != 0 {
		goto c0
	}
c1:
	aD = cX
u:
	me = m.G1
	if base.B2i32(me == 0)|base.B2i32(e == 12) != 0 {
		goto c2
	}
c3:
	m1 = m.G1
	if m1 == 0 {
		f6 = aD
		ag = ae
		D = H
		goto aW
	}
	fP = aD
	c2 = ae
	bE = H
	goto aN
cu:
	bo = 0
	jx = m.G1
	if jx == 2 {
		goto c4
	}
	ac = bo
	cA = bo
	cB = bo
c5:
	jF = m.G1
	if jF == 2 {
		goto c6
	}
	cC = bo
c7:
	jM = m.G1
	eP = 0
	if base.B2i32(jM == eP)|base.B2i32(cC == eP) != 0 {
		goto c8
	}
	ad = cB
c9:
	jP = m.G1
	if jP == 0 {
		goto da
	}
	cD = cA
db:
	jQ = m.G1
	if jQ == 0 {
		goto dc
	}
	bp = ac
	eY = cD
dd:
	jR = m.G1
	if base.B2i32(jR == 0)|base.B2i32(cC == 1) != 0 {
		goto de
	}
	eZ = bp
df:
	jU = m.G1
	if jU == 0 {
		goto dg
	}
v:
	jV = m.G1
	if jV == 0 {
		goto dh
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	j5 = m.G1
	if j5 == 1 {
		f = c
		g = d
		h = az
		i = A
		j = ab
		k = q
		l = p
		n = 4
		goto a
	}
	B = e4
	goto cv
c4:
	jy = m.G2
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = jA - 12
	jB = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(jB)))
	jC = *(*int32)(unsafe.Add(a, uint32(cz)))
	jD = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	jE = *(*int32)(unsafe.Add(a, uint32(cz)+8))
	ac = jC
	cA = jD
	cB = jE
	goto c5
x:
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = e3
	jY = m.G2
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = j0 + 4
	j1 = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = e0
	*(*int32)(unsafe.Add(a, uint32(cG)+4)) = e1
	*(*int32)(unsafe.Add(a, uint32(cG)+8)) = e2
	j2 = m.G2
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = j4 + 12
	e4 = 0
	goto w
c6:
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI - 4
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	cC = jL
	goto c7
c8:
	m.StepsLeft = b - 1
	jN = Fn4592(m, 16)
	a = m.M
	b = m.StepsLeft
	jO = m.G1
	if jO == 1 {
		e0 = ac
		e1 = cA
		e2 = cB
		e3 = 0
		goto x
	}
	ad = jN
	goto c9
da:
	hx = 0
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = hx
	*(*int64)(unsafe.Add(a, uint32(ad))) = hx
	cD = base.B2i32(ac <= 0)
	goto db
dc:
	if cD != 0 {
		goto v
	}
	cE = 2
	eQ = 3
	eR = int32(uint32(ac) >> (uint(eQ) % 32))
	eS = eR | int32(uint32(int32(uint32(ac)>>(uint(cE)%32))|ac|eR)>>(uint(cE)%32))
	eT = 4
	eU = eS | int32(uint32(eS)>>(uint(eT)%32))
	eV = eU | int32(uint32(eU)>>8)
	eW = int32(uint32(eV) >> 16)
	eX = (eV|eW)<<(uint(cE)%32) + eT
	*(*int32)(unsafe.Add(a, uint32(ad))) = eX
	bp = eX << (uint(eQ) % 32)
	eY = eW
	goto dd
de:
	cF = 1
	m.StepsLeft = b - 1
	jS = Fn4475(m, cF, bp)
	a = m.M
	b = m.StepsLeft
	jT = m.G1
	if jT == cF {
		e0 = bp
		e1 = eY
		e2 = ad
		e3 = cF
		goto x
	}
	eZ = jS
	goto df
dg:
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = eZ
	goto v
dh:
	e4 = ad
	goto w
cw:
	j7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aA = j7 & 64
	goto cx
cy:
	e5 = j8
	goto cz
cA:
	cH = 0
	ka = m.G1
	if ka == 2 {
		goto di
	}
	e7 = cH
	e8 = cH
dj:
	kh = m.G1
	if kh == 2 {
		goto dk
	}
	e9 = cH
dl:
	ko = m.G1
	if ko == 0 {
		goto dm
	}
	bq = e7
	br = e8
dn:
	kr = m.G1
	if kr == 0 {
		goto do
	}
	bs = bq
dp:
	kt = m.G1
	fc = 0
	if base.B2i32(kt == fc)|base.B2i32(e9 == fc) != 0 {
		goto dq
	}
	fd = bs
dr:
	cI = fd
y:
	kw = m.G1
	if kw == 0 {
		goto ds
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	kG = m.G1
	if kG == 1 {
		f = c
		g = d
		h = aA
		i = A
		j = B
		k = q
		l = p
		n = 5
		goto a
	}
	O = ff
	goto cB
di:
	kb = m.G2
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = kd - 8
	ke = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(ke)))
	kf = *(*int32)(unsafe.Add(a, uint32(e6)))
	kg = *(*int32)(unsafe.Add(a, uint32(e6)+4))
	e7 = kf
	e8 = kg
	goto dj
dt:
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(ky))) = 0
	kz = m.G2
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = kB + 4
	kC = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = bs
	*(*int32)(unsafe.Add(a, uint32(fe)+4)) = br
	kD = m.G2
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = kF + 8
	ff = 0
	goto z
dk:
	ki = m.G2
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(ki))) = kk - 4
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	e9 = kn
	goto dl
dm:
	kp = m.G0
	fa = kp - 16
	m.G0 = fa
	kq = *(*int32)(unsafe.Add(a, _consts[47]))
	bq = kq
	br = fa
	goto dn
do:
	if bq == 0 {
		goto du
	}
	ks = *(*int32)(unsafe.Add(a, _consts[48]))
	if ks == 0 {
		cI = bq
		goto y
	}
	fb = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = fb
	bs = fb
	goto dp
du:
	cI = 18709248
	goto y
dq:
	m.StepsLeft = b - 1
	ku = Fn8865(m, bs)
	a = m.M
	b = m.StepsLeft
	kv = m.G1
	if kv == 1 {
		goto dt
	}
	fd = ku
	goto dr
ds:
	m.G0 = br + 16
	ff = cI
	goto z
cC:
	if O == 0 {
		goto A
	}
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(O+72))))
	if kI != 0 {
		goto A
	}
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(O+73))))
	if kJ != 1 {
		cJ = O
		ak = A
		goto t
	}
A:
	goto cD
cE:
	m.StepsLeft = b - 1
	kL = Fn3392(m, c, O)
	a = m.M
	b = m.StepsLeft
	kM = m.G1
	if kM == 1 {
		f = c
		g = d
		h = O
		i = A
		j = B
		k = q
		l = p
		n = 6
		goto a
	}
	fg = kL
	goto cF
cG:
	fh = ak + 20
	*(*int32)(unsafe.Add(a, uint32(fh))) = B
	cK = fh
	goto cH
cI:
	fi = 1
	m.StepsLeft = b - 1
	kP = Fn4475(m, fi, 16)
	a = m.M
	b = m.StepsLeft
	kQ = m.G1
	if kQ == fi {
		f = c
		g = d
		h = cK
		i = ak
		j = B
		k = q
		l = p
		n = 7
		goto a
	}
	C = kP
	goto cJ
cK:
	kS = m.G1
	if kS == 2 {
		goto dv
	}
	cM = B
	aB = d
	cN = C
dw:
	k0 = m.G1
	if k0 == 2 {
		goto dx
	}
	fj = 0
dy:
	k7 = m.G1
	if k7 == 0 {
		goto dz
	}
	cO = aB
dA:
	k8 = m.G1
	fl = 0
	if base.B2i32(k8 == fl)|base.B2i32(fj == fl) != 0 {
		goto dB
	}
dC:
	la = m.G1
	if la == 0 {
		goto dD
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	lk = m.G1
	if lk == 1 {
		f = c
		g = d
		h = C
		i = ak
		j = B
		k = q
		l = p
		n = 8
		goto a
	}
	cQ = fm
	goto cL
dv:
	kT = m.G2
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(kT))) = kV - 12
	kW = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(kW)))
	kX = *(*int32)(unsafe.Add(a, uint32(cL)))
	kY = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	kZ = *(*int32)(unsafe.Add(a, uint32(cL)+8))
	cM = kX
	aB = kY
	cN = kZ
	goto dw
dE:
	lb = m.G2
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = 0
	ld = m.G2
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(ld))) = lf + 4
	lg = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cM
	*(*int32)(unsafe.Add(a, uint32(cP)+4)) = cO
	*(*int32)(unsafe.Add(a, uint32(cP)+8)) = cN
	lh = m.G2
	li = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(lh))) = lj + 12
	fm = 0
	goto B
dx:
	k1 = m.G2
	k2 = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = k3 - 4
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	fj = k6
	goto dy
dz:
	if 174 < uint32(aB) {
		goto dF
	}
	fk = aB
dG:
	cO = fk
	goto dA
dF:
	fk = int32(uint32(aB) >> 4)
	goto dG
dB:
	m.StepsLeft = b - 1
	Fn7976(m, cM, cO, cN)
	a = m.M
	b = m.StepsLeft
	k9 = m.G1
	if k9 == 1 {
		goto dE
	}
	goto dC
dD:
	fm = 1
	goto B
cM:
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	goto cN
cO:
	fn = lm
	goto cP
cQ:
	ln = m.G1
	if base.B2i32(ln == 0)|base.B2i32(e == 9) != 0 {
		goto dH
	}
dI:
	goto cR
dH:
	m.StepsLeft = b - 1
	Fn4467(m, c, w)
	a = m.M
	b = m.StepsLeft
	lo = m.G1
	if lo == 1 {
		f = c
		g = d
		h = C
		i = cQ
		j = B
		k = q
		l = p
		n = 9
		goto a
	}
	goto dI
cS:
	ae = cQ
	goto cT
cU:
	al = 0
	lr = m.G1
	if lr == 2 {
		goto dJ
	}
	am = ae
	fo = al
	fp = al
	fq = al
dK:
	lA = m.G1
	if lA == 2 {
		goto dL
	}
	fr = al
dM:
	lH = m.G1
	if lH == 0 {
		goto dN
	}
	fv = al
	bv = fo
	cS = fp
	cT = fq
	fw = al
dO:
	lL = m.G1
	if lL == 0 {
		goto dP
	}
	aC = bv
	bx = cT
dQ:
	lO = m.G1
	if aC != 0 {
		goto dR
	}
	fy = 1
dS:
	if fy != 0 {
		goto dT
	}
	fA = aC
dU:
	lT = m.G1
	if lT == 0 {
		goto dV
	}
	fB = fA
dW:
	cV = fB
C:
	lW = m.G1
	if lW == 0 {
		goto dX
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	l9 = m.G1
	if l9 == 1 {
		f = c
		g = d
		h = C
		i = ae
		j = B
		k = q
		l = p
		n = 10
		goto a
	}
	H = fC
	goto cV
dJ:
	ls = m.G2
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = lu - 16
	lv = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(lv)))
	lw = *(*int32)(unsafe.Add(a, uint32(bt)))
	lx = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	ly = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	lz = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	am = lw
	fo = ly
	fp = lz
	fq = lx
	goto dK
dY:
	lX = m.G2
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int32)(unsafe.Add(a, uint32(lY))) = 0
	lZ = m.G2
	l3 = m.G2
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(lZ))) = l4 + 4
	l5 = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(by))) = am
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = cS
	l6 = m.G2
	l7 = m.G2
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = l8 + 16
	fC = 0
	goto D
dL:
	lB = m.G2
	lC = m.G2
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	*(*int32)(unsafe.Add(a, uint32(lB))) = lD - 4
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	fr = lG
	goto dM
dN:
	lI = m.G0
	cR = lI - 16
	m.G0 = cR
	bu = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(cR)+12)) = bu
	lJ = *(*int32)(unsafe.Add(a, uint32(bu)))
	lK = *(*int32)(unsafe.Add(a, uint32(bu+4)))
	fs = 2
	ft = lJ + lK<<(uint(fs)%32)
	fu = *(*int32)(unsafe.Add(a, uint32(bu+8)))
	fv = ft
	bv = fs
	cS = cR
	cT = fu
	fw = base.B2i32(uint32(ft) <= uint32(fu))
	goto dO
dP:
	if fw == 0 {
		goto dZ
	}
d0:
	if am == 0 {
		cV = bv
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	cV = bv
	goto C
d1:
	aC = base.B2i32(am == 0)
	bx = bw
	goto dQ
dZ:
	bw = cT
d2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lM = *(*int32)(unsafe.Add(a, uint32(bw+16)))
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(lM))))
	if lN&128 == 0 {
		goto d1
	}
	fx = bw + 28
	if uint32(fx) < uint32(fv) {
		bw = fx
		goto d2
	}
	goto d0
dR:
	fy = lO
	goto dS
dT:
	lP = m.G1
	fz = 0
	if base.B2i32(lP == fz)|base.B2i32(fr == fz) != 0 {
		goto d3
	}
	cU = aC
d4:
	lS = m.G1
	if lS == 0 {
		goto d5
	}
d6:
	fA = cU
	goto dU
d3:
	m.StepsLeft = b - 1
	lQ = Fn9045(m, bx)
	a = m.M
	b = m.StepsLeft
	lR = m.G1
	if lR == 1 {
		goto dY
	}
	cU = lQ
	goto d4
d5:
	*(*int32)(unsafe.Add(a, uint32(am))) = cU
	goto d6
dV:
	lU = *(*int32)(unsafe.Add(a, uint32(bx+8)))
	m.StepsLeft = b - 1
	lV = Fn5667(m, lU)
	a = m.M
	b = m.StepsLeft
	fB = lV
	goto dW
dX:
	m.G0 = cS + 16
	fC = cV
	goto D
cW:
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = H
	bz = base.B2i32(H == 0)
	goto cX
cY:
	if bz != 0 {
		aD = bz
		goto u
	}
	cW = H & 3
	if cW != 0 {
		aD = cW
		goto u
	}
	cX = cW
	goto cZ
c0:
	m.StepsLeft = b - 1
	Fn4467(m, c, H)
	a = m.M
	b = m.StepsLeft
	md = m.G1
	if md == 1 {
		f = c
		g = d
		h = cX
		i = ae
		j = H
		k = q
		l = p
		n = 11
		goto a
	}
	goto c1
c2:
	bA = 0
	mf = m.G1
	if mf == 2 {
		goto d7
	}
	an = d
	fD = c
	fE = bA
	fF = bA
	cY = bA
d8:
	mp = m.G1
	if mp == 2 {
		goto d9
	}
	cZ = bA
ea:
	mw = m.G1
	if mw == 0 {
		goto eb
	}
	bB = fD
	aF = fE
	af = fF
ec:
	mA = m.G1
	if mA == 0 {
		goto ed
	}
	bC = bB
ee:
	mB = m.G1
	fH = 0
	if base.B2i32(mB == fH)|base.B2i32(cZ == fH) != 0 {
		goto ef
	}
eg:
	fI = bC
eh:
	mD = m.G1
	if mD == 0 {
		goto ei
	}
	c0 = fI
	bD = cY
ej:
	mG = m.G1
	if mG == 0 {
		goto ek
	}
	aG = c0
el:
	mJ = m.G1
	if base.B2i32(mJ == 0)|base.B2i32(cZ == 1) != 0 {
		goto em
	}
en:
	mL = m.G1
	if mL == 0 {
		goto eo
	}
c:
	mP = m.G1
	if mP == 0 {
		goto ep
	}
E:
	m0 = m.G1
	if m0 == 1 {
		f = c
		g = d
		h = aD
		i = ae
		j = H
		k = q
		l = p
		n = 12
		goto a
	}
	goto c3
d7:
	mg = m.G2
	mh = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	*(*int32)(unsafe.Add(a, uint32(mg))) = mi - 20
	mj = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(mj)))
	mk = *(*int32)(unsafe.Add(a, uint32(aE)))
	ml = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	mm = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	mn = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	mo = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	an = mk
	fD = ml
	fE = mo
	fF = mm
	cY = mn
	goto d8
F:
	mR = m.G2
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	*(*int32)(unsafe.Add(a, uint32(mS))) = fO
	mT = m.G2
	mU = m.G2
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = mV + 4
	mW = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(mW)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = an
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = fM
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = fN
	*(*int32)(unsafe.Add(a, uint32(aH)+16)) = aF
	mX = m.G2
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(mX))) = mZ + 20
	goto E
d9:
	mq = m.G2
	mr = m.G2
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	*(*int32)(unsafe.Add(a, uint32(mq))) = ms - 4
	mt = m.G2
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	cZ = mv
	goto ea
eb:
	mx = m.G0
	fG = mx - 16
	m.G0 = fG
	my = *(*int32)(unsafe.Add(a, _consts[46]))
	mz = *(*int32)(unsafe.Add(a, _consts[24]))
	bB = mz
	aF = my
	af = fG
	goto ec
ed:
	if bB != 0 {
		fI = bB
		goto eh
	}
	bC = af + 8
	goto ee
ef:
	m.StepsLeft = b - 1
	Fn9085(m, bC)
	a = m.M
	b = m.StepsLeft
	mC = m.G1
	if mC == 1 {
		fM = bC
		fN = cY
		fO = 0
		goto F
	}
	goto eg
ei:
	fJ = aF + 740
	mE = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = mE + 1
	fK = aF + 720
	m.StepsLeft = b - 1
	mF = Fn7974(m, fK, an, af+12)
	a = m.M
	b = m.StepsLeft
	c0 = base.B2i32(mF == 0)
	bD = fK
	goto ej
ek:
	if c0 != 0 {
		goto c
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if c1&1 == 0 {
		aG = c1
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(c1&-2))) = 0
	mH = 18728144
	tY = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, _consts[49])) = tY + 1
	m.StepsLeft = b - 1
	mI = Fn7977(m, bD, an)
	a = m.M
	b = m.StepsLeft
	goto c
em:
	m.StepsLeft = b - 1
	Fn7505(m, aG, 4712)
	a = m.M
	b = m.StepsLeft
	fL = 1
	mK = m.G1
	if mK == fL {
		fM = aG
		fN = bD
		fO = fL
		goto F
	}
	goto en
eo:
	mM = 18728144
	tZ = *(*int64)(unsafe.Add(a, _consts[49]))
	t0 = int64(*(*uint32)(unsafe.Add(a, uint32(aG+12))))
	*(*int64)(unsafe.Add(a, _consts[49])) = tZ + t0
	mN = *(*int32)(unsafe.Add(a, uint32(aF+736)))
	if mN == an {
		goto c
	}
	m.StepsLeft = b - 1
	mO = Fn7977(m, bD, an)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn7496(m, aG)
	a = m.M
	b = m.StepsLeft
	goto c
ep:
	mQ = *(*int32)(unsafe.Add(a, _consts[24]))
	if mQ == 0 {
		goto eq
	}
er:
	m.G0 = af + 16
	goto E
eq:
	m.StepsLeft = b - 1
	Fn9088(m, af+8)
	a = m.M
	b = m.StepsLeft
	goto er
aO:
	d5 = 0
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = d5
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = d5
	fQ = 0
	*(*int32)(unsafe.Add(a, uint32(o)+56)) = fQ
	*(*int64)(unsafe.Add(a, uint32(o)+48)) = d5
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = w
	*(*int32)(unsafe.Add(a, uint32(o)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = fQ
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = c
	bF = o + 56
	goto aP
aQ:
	ao = 0
	m4 = m.G1
	if m4 == 2 {
		goto es
	}
	ap = bF
	fR = ao
	fS = ao
	fT = ao
et:
	nd = m.G1
	if nd == 2 {
		goto eu
	}
	fU = ao
ev:
	nk = m.G1
	if nk == 0 {
		goto ew
	}
	fY = ao
	bI = fR
	c4 = fS
	c5 = fT
	fZ = ao
ex:
	no = m.G1
	if no == 0 {
		goto ey
	}
	aI = bI
	bK = c5
ez:
	nr = m.G1
	if aI != 0 {
		goto eA
	}
	f1 = 1
eB:
	if f1 != 0 {
		goto eC
	}
	f3 = aI
eD:
	nw = m.G1
	if nw == 0 {
		goto eE
	}
	f4 = f3
eF:
	c7 = f4
G:
	nz = m.G1
	if nz == 0 {
		goto eG
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	nJ = m.G1
	if nJ == 1 {
		f = c
		g = d
		h = bF
		i = c2
		j = bE
		k = q
		l = p
		n = 13
		goto a
	}
	c8 = f5
	goto aR
es:
	m5 = m.G2
	m6 = m.G2
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	*(*int32)(unsafe.Add(a, uint32(m5))) = m7 - 16
	m8 = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(m8)))
	m9 = *(*int32)(unsafe.Add(a, uint32(bG)))
	na = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	nb = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	nc = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	ap = m9
	fR = nb
	fS = nc
	fT = na
	goto et
eH:
	nA = m.G2
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	*(*int32)(unsafe.Add(a, uint32(nB))) = 0
	nC = m.G2
	nD = m.G2
	nE = *(*int32)(unsafe.Add(a, uint32(nD)))
	*(*int32)(unsafe.Add(a, uint32(nC))) = nE + 4
	nF = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(nF)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = ap
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = bK
	*(*int32)(unsafe.Add(a, uint32(bL)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(bL)+12)) = c4
	nG = m.G2
	nH = m.G2
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	*(*int32)(unsafe.Add(a, uint32(nG))) = nI + 16
	f5 = 0
	goto H
eu:
	ne = m.G2
	nf = m.G2
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	*(*int32)(unsafe.Add(a, uint32(ne))) = ng - 4
	nh = m.G2
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	fU = nj
	goto ev
ew:
	nl = m.G0
	c3 = nl - 16
	m.G0 = c3
	bH = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(c3)+12)) = bH
	nm = *(*int32)(unsafe.Add(a, uint32(bH)))
	nn = *(*int32)(unsafe.Add(a, uint32(bH+4)))
	fV = 2
	fW = nm + nn<<(uint(fV)%32)
	fX = *(*int32)(unsafe.Add(a, uint32(bH+8)))
	fY = fW
	bI = fV
	c4 = c3
	c5 = fX
	fZ = base.B2i32(uint32(fW) <= uint32(fX))
	goto ex
ey:
	if fZ == 0 {
		goto eI
	}
eJ:
	if ap == 0 {
		c7 = bI
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	c7 = bI
	goto G
eK:
	aI = base.B2i32(ap == 0)
	bK = bJ
	goto ez
eI:
	bJ = c5
eL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	np = *(*int32)(unsafe.Add(a, uint32(bJ+16)))
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(np))))
	if nq&128 == 0 {
		goto eK
	}
	f0 = bJ + 28
	if uint32(f0) < uint32(fY) {
		bJ = f0
		goto eL
	}
	goto eJ
eA:
	f1 = nr
	goto eB
eC:
	ns = m.G1
	f2 = 0
	if base.B2i32(ns == f2)|base.B2i32(fU == f2) != 0 {
		goto eM
	}
	c6 = aI
eN:
	nv = m.G1
	if nv == 0 {
		goto eO
	}
eP:
	f3 = c6
	goto eD
eM:
	m.StepsLeft = b - 1
	nt = Fn9045(m, bK)
	a = m.M
	b = m.StepsLeft
	nu = m.G1
	if nu == 1 {
		goto eH
	}
	c6 = nt
	goto eN
eO:
	*(*int32)(unsafe.Add(a, uint32(ap))) = c6
	goto eP
eE:
	nx = *(*int32)(unsafe.Add(a, uint32(bK+8)))
	m.StepsLeft = b - 1
	ny = Fn5667(m, nx)
	a = m.M
	b = m.StepsLeft
	f4 = ny
	goto eF
eG:
	m.G0 = c4 + 16
	f5 = c7
	goto H
aS:
	*(*int32)(unsafe.Add(a, uint32(o)+52)) = c8
	bM = o + 16
	bN = o - -64
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn8524(m, bM, 0, bN)
	a = m.M
	b = m.StepsLeft
	nM = m.G1
	if nM == 1 {
		f = c
		g = d
		h = bM
		i = bN
		j = bE
		k = q
		l = p
		n = 14
		goto a
	}
	goto aV
aX:
	nO = *(*int32)(unsafe.Add(a, _consts[24]))
	if nO == 0 {
		goto eQ
	}
eR:
	bP = o - -64
	goto aY
eQ:
	bO = *(*int32)(unsafe.Add(a, _consts[46]))
	nP = *(*int32)(unsafe.Add(a, uint32(bO+184)))
	nQ = *(*int32)(unsafe.Add(a, uint32(bO+44)))
	if nP == nQ {
	}
	c9 = bO + 48
	nR = *(*int32)(unsafe.Add(a, uint32(c9)))
	f7 = nR - 1
	*(*int32)(unsafe.Add(a, uint32(c9))) = f7
	*(*int32)(unsafe.Add(a, uint32(o+60))) = f7
	nS = *(*int32)(unsafe.Add(a, uint32(c9)))
	if nS == 0 {
		goto eS
	}
eT:
	goto eR
eS:
	*(*int32)(unsafe.Add(a, uint32(bO+44))) = 0
	goto eT
aZ:
	m.StepsLeft = b - 1
	Fn8525(m, bP)
	a = m.M
	b = m.StepsLeft
	nU = m.G1
	if nU == 1 {
		f = c
		g = d
		h = bP
		i = ag
		j = D
		k = q
		l = p
		n = 15
		goto a
	}
	goto a0
a1:
	nW = *(*int32)(unsafe.Add(a, _consts[29]))
	aJ = q | base.B2i32(nW == 0)
	goto a2
a3:
	if aJ != 0 {
		U = c
		V = d
		W = aJ
		X = ag
		Y = D
		Z = q
		goto b
	}
	nY = *(*int32)(unsafe.Add(a, uint32(w)))
	if nY&30 != 2 {
		U = c
		V = d
		W = aJ
		X = ag
		Y = D
		Z = q
		goto b
	}
	bQ = o + 16
	goto a4
a5:
	m.StepsLeft = b - 1
	n0 = Fn8424(m, w, bQ)
	a = m.M
	b = m.StepsLeft
	n1 = m.G1
	if n1 == 1 {
		f = c
		g = d
		h = bQ
		i = ag
		j = D
		k = q
		l = p
		n = 16
		goto a
	}
	r = n0
	goto a6
a7:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if da&1&base.B2i32(r != 2) != 0 {
		U = c
		V = d
		W = da
		X = ag
		Y = D
		Z = r
		goto b
	}
	n3 = *(*int32)(unsafe.Add(a, _consts[29]))
	s = da
	aK = base.B2i32(n3 != c)
	goto a8
a9:
	if aK != 0 {
		aq = c
		goto bd
	}
	bR = 0
	n5 = m.G0
	db = n5 - 16
	if 174 < uint32(d) {
		goto eU
	}
	aL = d
eV:
	if aL == 0 {
		df = bR
		goto I
	}
	n6 = *(*int32)(unsafe.Add(a, _consts[50]))
	if uint32(n6) <= uint32(aL) {
		df = bR
		goto I
	}
	dc = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(db)+12)) = dc
	f8 = dc + 20
	n7 = int32(*(*uint8)(unsafe.Add(a, uint32(dc+16))))
	if n7&1 == 0 {
		goto eW
	}
	dd = f8
eX:
	f9 = int32(uint32(aL) >> 9)
	n9 = *(*int32)(unsafe.Add(a, uint32(dd)))
	if uint32(n9) <= uint32(f9) {
		bS = bR
		goto J
	}
	oa = *(*int32)(unsafe.Add(a, uint32(dd+4)))
	de = *(*int32)(unsafe.Add(a, uint32(oa+f9<<2)))
	if de == 0 {
		bS = bR
		goto J
	}
	ga = de + 20
	ob = int32(*(*uint8)(unsafe.Add(a, uint32(de+16))))
	if ob&1 != 0 {
		goto eY
	}
	oc = *(*int32)(unsafe.Add(a, uint32(ga)))
	gb = oc
eZ:
	bS = gb + aL&511<<3 + 8
J:
	*(*int32)(unsafe.Add(a, uint32(db)+8)) = db + 12
	if bS == 0 {
		goto e0
	}
	od = *(*int32)(unsafe.Add(a, uint32(bS+4)))
	df = od
I:
	gc = df
e1:
	aM = gc
	goto ba
eU:
	aL = int32(uint32(d) >> 4)
	goto eV
eW:
	n8 = *(*int32)(unsafe.Add(a, uint32(f8)))
	dd = n8
	goto eX
eY:
	gb = ga
	goto eZ
e0:
	gc = 0
	goto e1
bb:
	m.StepsLeft = b - 1
	Fn8526(m, w, aM)
	a = m.M
	b = m.StepsLeft
	of = m.G1
	if of == 1 {
		f = aM
		g = d
		h = s
		i = aK
		j = D
		k = r
		l = p
		n = 17
		goto a
	}
	goto bc
be:
	bT = aK
	goto bf
bg:
	m.StepsLeft = b - 1
	oj = Fn8424(m, aq, bT)
	a = m.M
	b = m.StepsLeft
	ok = m.G1
	if ok == 1 {
		f = aq
		g = d
		h = s
		i = bT
		j = D
		k = r
		l = p
		n = 18
		goto a
	}
	aN = oj
	goto bh
bi:
	bU = bT
	goto bj
bk:
	if bU != 0 {
		ge = bU
		u = aN
		goto bo
	}
	bV = o + 15
	goto bl
bm:
	m.StepsLeft = b - 1
	oo = Fn8430(m, aq, bV, 4644)
	a = m.M
	b = m.StepsLeft
	op = m.G1
	if op == 1 {
		f = aq
		g = d
		h = s
		i = bV
		j = aN
		k = r
		l = p
		n = 19
		goto a
	}
	gd = oo
	goto bn
bp:
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(o)+60)))
	aO = gf
	v = base.B2i32(gf != 1)
	goto bq
br:
	if v != 0 {
		ah = aO
		Q = d
		goto j
	}
	if s&1 != 0 {
		ah = aO
		Q = d
		goto j
	}
	bW = 0
	os = m.G0
	dg = os - 16
	if 174 < uint32(d) {
		goto e2
	}
	aP = d
e3:
	if aP == 0 {
		dk = bW
		goto K
	}
	ot = *(*int32)(unsafe.Add(a, _consts[50]))
	if uint32(ot) <= uint32(aP) {
		dk = bW
		goto K
	}
	dh = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(dg)+12)) = dh
	gg = dh + 20
	ou = int32(*(*uint8)(unsafe.Add(a, uint32(dh+16))))
	if ou&1 == 0 {
		goto e4
	}
	di = gg
e5:
	gh = int32(uint32(aP) >> 9)
	ow = *(*int32)(unsafe.Add(a, uint32(di)))
	if uint32(ow) <= uint32(gh) {
		bX = bW
		goto L
	}
	ox = *(*int32)(unsafe.Add(a, uint32(di+4)))
	dj = *(*int32)(unsafe.Add(a, uint32(ox+gh<<2)))
	if dj == 0 {
		bX = bW
		goto L
	}
	gi = dj + 20
	oy = int32(*(*uint8)(unsafe.Add(a, uint32(dj+16))))
	if oy&1 != 0 {
		goto e6
	}
	oz = *(*int32)(unsafe.Add(a, uint32(gi)))
	gj = oz
e7:
	bX = gj + aP&511<<3 + 8
L:
	*(*int32)(unsafe.Add(a, uint32(dg)+8)) = dg + 12
	if bX == 0 {
		goto e8
	}
	oA = *(*int32)(unsafe.Add(a, uint32(bX+4)))
	dk = oA
K:
	gk = dk
e9:
	ar = gk
	goto bs
e2:
	aP = int32(uint32(d) >> 4)
	goto e3
e4:
	ov = *(*int32)(unsafe.Add(a, uint32(gg)))
	di = ov
	goto e5
e6:
	gj = gi
	goto e7
e8:
	gk = 0
	goto e9
bt:
	gl = 0
	oC = m.G1
	if oC == 2 {
		goto fa
	}
	aQ = u
	gn = gl
fb:
	oJ = m.G1
	if oJ == 2 {
		goto fc
	}
	gp = gl
fd:
	oQ = m.G1
	if oQ == 0 {
		goto fe
	}
	dl = gn
ff:
	oS = m.G1
	gq = 0
	if base.B2i32(oS == gq)|base.B2i32(gp == gq) != 0 {
		goto fg
	}
	gr = aQ
fh:
	oV = m.G1
	if oV == 0 {
		goto fi
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	o5 = m.G1
	if o5 == 1 {
		f = aO
		g = ar
		h = s
		i = v
		j = u
		k = r
		l = p
		n = 20
		goto a
	}
	P = gt
	goto bu
fa:
	oD = m.G2
	oE = m.G2
	oF = *(*int32)(unsafe.Add(a, uint32(oE)))
	*(*int32)(unsafe.Add(a, uint32(oD))) = oF - 8
	oG = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(oG)))
	oH = *(*int32)(unsafe.Add(a, uint32(gm)))
	oI = *(*int32)(unsafe.Add(a, uint32(gm)+4))
	aQ = oH
	gn = oI
	goto fb
fj:
	oW = m.G2
	oX = *(*int32)(unsafe.Add(a, uint32(oW)))
	*(*int32)(unsafe.Add(a, uint32(oX))) = 0
	oY = m.G2
	oZ = m.G2
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	*(*int32)(unsafe.Add(a, uint32(oY))) = o0 + 4
	o1 = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(o1)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = aQ
	*(*int32)(unsafe.Add(a, uint32(gs)+4)) = dl
	o2 = m.G2
	o3 = m.G2
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	*(*int32)(unsafe.Add(a, uint32(o2))) = o4 + 8
	gt = 0
	goto M
fc:
	oK = m.G2
	oL = m.G2
	oM = *(*int32)(unsafe.Add(a, uint32(oL)))
	*(*int32)(unsafe.Add(a, uint32(oK))) = oM - 4
	oN = m.G2
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	oP = *(*int32)(unsafe.Add(a, uint32(oO)))
	gp = oP
	goto fd
fe:
	m.StepsLeft = b - 1
	oR = Fn6057(m, aQ)
	a = m.M
	b = m.StepsLeft
	dl = oR
	goto ff
fg:
	m.StepsLeft = b - 1
	oT = Fn7557(m, dl, aQ)
	a = m.M
	b = m.StepsLeft
	oU = m.G1
	if oU == 1 {
		goto fj
	}
	gr = oT
	goto fh
fi:
	gt = gr
	goto M
bv:
	m.StepsLeft = b - 1
	o7 = Fn7565(m, P, 16945407, 2)
	a = m.M
	b = m.StepsLeft
	o8 = m.G1
	if o8 == 1 {
		f = P
		g = ar
		h = s
		i = v
		j = u
		k = r
		l = p
		n = 21
		goto a
	}
	goto bw
bx:
	dm = 0
	pa = m.G1
	if pa == 2 {
		goto fk
	}
	do = P
	I = ar
	gu = dm
fl:
	pi = m.G1
	if pi == 2 {
		goto fm
	}
	dp = dm
fn:
	pp = m.G1
	if pp == 0 {
		goto fo
	}
	gv = dm
	bY = gu
fp:
	pr = m.G1
	if pr == 0 {
		goto fq
	}
fr:
	pt = m.G1
	gw = 0
	if base.B2i32(pt == gw)|base.B2i32(dp == gw) != 0 {
		goto fs
	}
	dr = I
ft:
	pw = m.G1
	if pw == 0 {
		goto fu
	}
fv:
	bZ = dr
fw:
	px = m.G1
	if base.B2i32(px == 0)|base.B2i32(dp == 1) != 0 {
		goto fx
	}
	gy = bZ
fy:
	pA = m.G1
	if pA == 0 {
		goto fz
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	pK = m.G1
	if pK == 1 {
		f = P
		g = ar
		h = s
		i = v
		j = u
		k = r
		l = p
		n = 22
		goto a
	}
	aR = gB
	goto by
fk:
	pb = m.G2
	pc = m.G2
	pd = *(*int32)(unsafe.Add(a, uint32(pc)))
	*(*int32)(unsafe.Add(a, uint32(pb))) = pd - 12
	pe = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(pe)))
	pf = *(*int32)(unsafe.Add(a, uint32(dn)))
	pg = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	ph = *(*int32)(unsafe.Add(a, uint32(dn)+8))
	do = pf
	I = pg
	gu = ph
	goto fl
O:
	pB = m.G2
	pC = *(*int32)(unsafe.Add(a, uint32(pB)))
	*(*int32)(unsafe.Add(a, uint32(pC))) = gA
	pD = m.G2
	pE = m.G2
	pF = *(*int32)(unsafe.Add(a, uint32(pE)))
	*(*int32)(unsafe.Add(a, uint32(pD))) = pF + 4
	pG = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(pG)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = do
	*(*int32)(unsafe.Add(a, uint32(ds)+4)) = gz
	*(*int32)(unsafe.Add(a, uint32(ds)+8)) = bY
	pH = m.G2
	pI = m.G2
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)))
	*(*int32)(unsafe.Add(a, uint32(pH))) = pJ + 12
	gB = 0
	goto N
fm:
	pj = m.G2
	pk = m.G2
	pl = *(*int32)(unsafe.Add(a, uint32(pk)))
	*(*int32)(unsafe.Add(a, uint32(pj))) = pl - 4
	pm = m.G2
	pn = *(*int32)(unsafe.Add(a, uint32(pm)))
	po = *(*int32)(unsafe.Add(a, uint32(pn)))
	dp = po
	goto fn
fo:
	pq = m.G0
	dq = pq - 16
	m.G0 = dq
	*(*int32)(unsafe.Add(a, uint32(dq)+12)) = I
	gv = base.B2i32(I == 0)
	bY = dq
	goto fp
fq:
	if gv != 0 {
		goto P
	}
	if I&3 != 0 {
		goto P
	}
	ps = *(*int32)(unsafe.Add(a, uint32(I)))
	if ps&31 == 5 {
		bZ = I
		goto fw
	}
P:
	goto fr
fs:
	m.StepsLeft = b - 1
	pu = Fn6094(m, I, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	pv = m.G1
	if pv == 1 {
		gz = I
		gA = 0
		goto O
	}
	dr = pu
	goto ft
fu:
	*(*int32)(unsafe.Add(a, uint32(bY)+12)) = dr
	goto fv
fx:
	m.StepsLeft = b - 1
	py = Fn7633(m, do, bZ)
	a = m.M
	b = m.StepsLeft
	gx = 1
	pz = m.G1
	if pz == gx {
		gz = bZ
		gA = gx
		goto O
	}
	gy = py
	goto fy
fz:
	m.G0 = bY + 16
	gB = gy
	goto N
bz:
	m.StepsLeft = b - 1
	pM = Fn7526(m, P)
	a = m.M
	b = m.StepsLeft
	pN = m.G1
	if pN == 1 {
		f = P
		g = aR
		h = s
		i = v
		j = u
		k = r
		l = p
		n = 23
		goto a
	}
	aS = pM
	goto bA
bB:
	m.StepsLeft = b - 1
	Fn8526(m, w, aS)
	a = m.M
	b = m.StepsLeft
	pP = m.G1
	if pP == 1 {
		f = aS
		g = aR
		h = s
		i = v
		j = u
		k = r
		l = p
		n = 24
		goto a
	}
	goto bC
bD:
	if r != 2 {
		U = ah
		V = Q
		W = s
		X = v
		Y = u
		Z = r
		goto b
	}
	if ah != 0 {
		U = ah
		V = Q
		W = s
		X = v
		Y = u
		Z = r
		goto b
	}
	goto bE
bF:
	pT = m.G1
	if pT == 2 {
		goto fA
	}
	b0 = u
	aT = Q
fB:
	p0 = m.G1
	if p0 == 2 {
		goto fC
	}
	aU = t
fD:
	p7 = m.G1
	if p7 == 0 {
		goto fE
	}
	dy = aT
fF:
	qh = m.G1
	gI = 0
	if base.B2i32(qh == gI)|base.B2i32(aU == gI) != 0 {
		goto fG
	}
	R = b0
fH:
	qM = m.G1
	if base.B2i32(qM == 0)|base.B2i32(aU == 1) != 0 {
		goto fI
	}
fJ:
	qP = m.G1
	if base.B2i32(qP == 0)|base.B2i32(aU == 2) != 0 {
		goto fK
	}
fL:
	rr = m.G1
	if base.B2i32(rr == 0)|base.B2i32(aU == 3) != 0 {
		goto fM
	}
	gY = R
fN:
	ru = m.G1
	if ru == 0 {
		g0 = gY
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	rE = m.G1
	if rE == 1 {
		f = ah
		g = Q
		h = s
		i = v
		j = u
		k = r
		l = p
		n = 25
		goto a
	}
	b6 = g0
	goto bG
fA:
	pU = m.G2
	pV = m.G2
	pW = *(*int32)(unsafe.Add(a, uint32(pV)))
	*(*int32)(unsafe.Add(a, uint32(pU))) = pW - 8
	pX = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(pX)))
	pY = *(*int32)(unsafe.Add(a, uint32(gC)))
	pZ = *(*int32)(unsafe.Add(a, uint32(gC)+4))
	b0 = pY
	aT = pZ
	goto fB
d:
	rv = m.G2
	rw = *(*int32)(unsafe.Add(a, uint32(rv)))
	*(*int32)(unsafe.Add(a, uint32(rw))) = b5
	rx = m.G2
	ry = m.G2
	rz = *(*int32)(unsafe.Add(a, uint32(ry)))
	*(*int32)(unsafe.Add(a, uint32(rx))) = rz + 4
	rA = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(rA)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = b4
	*(*int32)(unsafe.Add(a, uint32(gZ)+4)) = dy
	rB = m.G2
	rC = m.G2
	rD = *(*int32)(unsafe.Add(a, uint32(rC)))
	*(*int32)(unsafe.Add(a, uint32(rB))) = rD + 8
	g0 = 0
	goto Q
fC:
	p1 = m.G2
	p2 = m.G2
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)))
	*(*int32)(unsafe.Add(a, uint32(p1))) = p3 - 4
	p4 = m.G2
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)))
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)))
	aU = p6
	goto fD
fE:
	b1 = 0
	p8 = m.G0
	dt = p8 - 16
	if 174 < uint32(aT) {
		goto fO
	}
	aV = aT
fP:
	if aV == 0 {
		dx = b1
		goto R
	}
	p9 = *(*int32)(unsafe.Add(a, _consts[50]))
	if uint32(p9) <= uint32(aV) {
		dx = b1
		goto R
	}
	du = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(dt)+12)) = du
	gD = du + 20
	qa = int32(*(*uint8)(unsafe.Add(a, uint32(du+16))))
	if qa&1 == 0 {
		goto fQ
	}
	dv = gD
fR:
	gE = int32(uint32(aV) >> 9)
	qc = *(*int32)(unsafe.Add(a, uint32(dv)))
	if uint32(qc) <= uint32(gE) {
		b2 = b1
		goto S
	}
	qd = *(*int32)(unsafe.Add(a, uint32(dv+4)))
	dw = *(*int32)(unsafe.Add(a, uint32(qd+gE<<2)))
	if dw == 0 {
		b2 = b1
		goto S
	}
	gF = dw + 20
	qe = int32(*(*uint8)(unsafe.Add(a, uint32(dw+16))))
	if qe&1 != 0 {
		goto fS
	}
	qf = *(*int32)(unsafe.Add(a, uint32(gF)))
	gG = qf
fT:
	b2 = gG + aV&511<<3 + 8
S:
	*(*int32)(unsafe.Add(a, uint32(dt)+8)) = dt + 12
	if b2 == 0 {
		goto fU
	}
	qg = *(*int32)(unsafe.Add(a, uint32(b2+4)))
	dx = qg
R:
	gH = dx
fV:
	dy = gH
	goto fF
fO:
	aV = int32(uint32(aT) >> 4)
	goto fP
fQ:
	qb = *(*int32)(unsafe.Add(a, uint32(gD)))
	dv = qb
	goto fR
fS:
	gG = gF
	goto fT
fU:
	gH = 0
	goto fV
fG:
	gJ = 0
	qi = m.G1
	if qi == 2 {
		goto fW
	}
	aW = b0
	gL = gJ
fX:
	qp = m.G1
	if qp == 2 {
		goto fY
	}
	gM = gJ
fZ:
	qw = m.G1
	if qw == 0 {
		goto f0
	}
	dz = gL
f1:
	qy = m.G1
	gN = 0
	if base.B2i32(qy == gN)|base.B2i32(gM == gN) != 0 {
		goto f2
	}
	gO = aW
f3:
	qB = m.G1
	if qB == 0 {
		goto f4
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	qL = m.G1
	if qL == 1 {
		b4 = b0
		b5 = 0
		goto d
	}
	R = gQ
	goto fH
fW:
	qj = m.G2
	qk = m.G2
	ql = *(*int32)(unsafe.Add(a, uint32(qk)))
	*(*int32)(unsafe.Add(a, uint32(qj))) = ql - 8
	qm = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(qm)))
	qn = *(*int32)(unsafe.Add(a, uint32(gK)))
	qo = *(*int32)(unsafe.Add(a, uint32(gK)+4))
	aW = qn
	gL = qo
	goto fX
f5:
	qC = m.G2
	qD = *(*int32)(unsafe.Add(a, uint32(qC)))
	*(*int32)(unsafe.Add(a, uint32(qD))) = 0
	qE = m.G2
	qF = m.G2
	qG = *(*int32)(unsafe.Add(a, uint32(qF)))
	*(*int32)(unsafe.Add(a, uint32(qE))) = qG + 4
	qH = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(qH)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = aW
	*(*int32)(unsafe.Add(a, uint32(gP)+4)) = dz
	qI = m.G2
	qJ = m.G2
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)))
	*(*int32)(unsafe.Add(a, uint32(qI))) = qK + 8
	gQ = 0
	goto T
fY:
	qq = m.G2
	qr = m.G2
	qs = *(*int32)(unsafe.Add(a, uint32(qr)))
	*(*int32)(unsafe.Add(a, uint32(qq))) = qs - 4
	qt = m.G2
	qu = *(*int32)(unsafe.Add(a, uint32(qt)))
	qv = *(*int32)(unsafe.Add(a, uint32(qu)))
	gM = qv
	goto fZ
f0:
	m.StepsLeft = b - 1
	qx = Fn6057(m, aW)
	a = m.M
	b = m.StepsLeft
	dz = qx
	goto f1
f2:
	m.StepsLeft = b - 1
	qz = Fn7557(m, dz, aW)
	a = m.M
	b = m.StepsLeft
	qA = m.G1
	if qA == 1 {
		goto f5
	}
	gO = qz
	goto f3
f4:
	gQ = gO
	goto T
fI:
	m.StepsLeft = b - 1
	qN = Fn7565(m, R, 16945407, 2)
	a = m.M
	b = m.StepsLeft
	gR = 1
	qO = m.G1
	if qO == gR {
		b4 = R
		b5 = gR
		goto d
	}
	goto fJ
fK:
	dA = 0
	qQ = m.G1
	if qQ == 2 {
		goto f6
	}
	dC = R
	J = dy
	gS = dA
f7:
	qY = m.G1
	if qY == 2 {
		goto f8
	}
	dD = dA
f9:
	q5 = m.G1
	if q5 == 0 {
		goto ga
	}
	gT = dA
	b3 = gS
gb:
	q7 = m.G1
	if q7 == 0 {
		goto gc
	}
gd:
	q9 = m.G1
	gU = 0
	if base.B2i32(q9 == gU)|base.B2i32(dD == gU) != 0 {
		goto ge
	}
	dF = J
gf:
	rc = m.G1
	if rc == 0 {
		goto gg
	}
gh:
	dG = dF
gi:
	rd = m.G1
	if base.B2i32(rd == 0)|base.B2i32(dD == 1) != 0 {
		goto gj
	}
gk:
	rg = m.G1
	if rg == 0 {
		goto gl
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	rq = m.G1
	if rq == 1 {
		b4 = R
		b5 = 2
		goto d
	}
	goto fL
f6:
	qR = m.G2
	qS = m.G2
	qT = *(*int32)(unsafe.Add(a, uint32(qS)))
	*(*int32)(unsafe.Add(a, uint32(qR))) = qT - 12
	qU = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(qU)))
	qV = *(*int32)(unsafe.Add(a, uint32(dB)))
	qW = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	qX = *(*int32)(unsafe.Add(a, uint32(dB)+8))
	dC = qV
	J = qW
	gS = qX
	goto f7
V:
	rh = m.G2
	ri = *(*int32)(unsafe.Add(a, uint32(rh)))
	*(*int32)(unsafe.Add(a, uint32(ri))) = gX
	rj = m.G2
	rk = m.G2
	rl = *(*int32)(unsafe.Add(a, uint32(rk)))
	*(*int32)(unsafe.Add(a, uint32(rj))) = rl + 4
	rm = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(rm)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dC
	*(*int32)(unsafe.Add(a, uint32(dH)+4)) = gW
	*(*int32)(unsafe.Add(a, uint32(dH)+8)) = b3
	rn = m.G2
	ro = m.G2
	rp = *(*int32)(unsafe.Add(a, uint32(ro)))
	*(*int32)(unsafe.Add(a, uint32(rn))) = rp + 12
	goto U
f8:
	qZ = m.G2
	q0 = m.G2
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)))
	*(*int32)(unsafe.Add(a, uint32(qZ))) = q1 - 4
	q2 = m.G2
	q3 = *(*int32)(unsafe.Add(a, uint32(q2)))
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)))
	dD = q4
	goto f9
ga:
	q6 = m.G0
	dE = q6 - 16
	m.G0 = dE
	*(*int32)(unsafe.Add(a, uint32(dE)+12)) = J
	gT = base.B2i32(J == 0)
	b3 = dE
	goto gb
gc:
	if gT != 0 {
		goto W
	}
	if J&3 != 0 {
		goto W
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if q8&31 == 5 {
		dG = J
		goto gi
	}
W:
	goto gd
ge:
	m.StepsLeft = b - 1
	ra = Fn6094(m, J, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	rb = m.G1
	if rb == 1 {
		gW = J
		gX = 0
		goto V
	}
	dF = ra
	goto gf
gg:
	*(*int32)(unsafe.Add(a, uint32(b3)+12)) = dF
	goto gh
gj:
	m.StepsLeft = b - 1
	re = Fn7633(m, dC, dG)
	a = m.M
	b = m.StepsLeft
	gV = 1
	rf = m.G1
	if rf == gV {
		gW = dG
		gX = gV
		goto V
	}
	goto gk
gl:
	m.G0 = b3 + 16
	goto U
fM:
	m.StepsLeft = b - 1
	rs = Fn7526(m, R)
	a = m.M
	b = m.StepsLeft
	rt = m.G1
	if rt == 1 {
		b4 = R
		b5 = 3
		goto d
	}
	gY = rs
	goto fN
bH:
	rG = m.G1
	if rG == 2 {
		goto gm
	}
	b7 = 0
	E = w
	g1 = t
	as = b6
	aX = t
	g2 = t
	ai = t
	dI = t
gn:
	rT = m.G1
	if rT == 2 {
		goto gp
	}
	b8 = t
gq:
	r0 = m.G1
	if r0 == 0 {
		goto gr
	}
	dJ = g1
	aY = g2
gs:
	r3 = m.G1
	if r3 == 0 {
		goto gt
	}
	dK = dJ
gu:
	r4 = m.G1
	g5 = 0
	if base.B2i32(r4 == g5)|base.B2i32(b8 == g5) != 0 {
		goto gv
	}
	K = b7
gw:
	sC = m.G1
	if sC == 0 {
		goto gx
	}
	at = dK
	cc = aX
gy:
	sG = m.G1
	if sG == 0 {
		goto gz
	}
	cd = K
	aZ = cc
	a0 = ai
gA:
	sI = m.G1
	if base.B2i32(sI == 0)|base.B2i32(b8 == 1) != 0 {
		goto gB
	}
	ce = cd
gC:
	sL = m.G1
	if sL == 0 {
		goto gD
	}
	hj = ce
	hk = at
gE:
	cf = hj
	au = hk
	cg = aZ
	ch = a0
f:
	sN = m.G1
	if sN != 0 {
		goto gF
	}
	hl = E + 16
	if au != 0 {
		goto gG
	}
	hm = hl
gH:
	hn = hl
	ho = hm
gI:
	dO = hn
	dP = cg
	dQ = ch
	a1 = ho
X:
	sO = m.G1
	if sO == 0 {
		goto gJ
	}
	dR = dO
gK:
	sP = m.G1
	if sP == 0 {
		goto gL
	}
gM:
	sQ = m.G1
	if base.B2i32(sQ == 0)|base.B2i32(b8 == 2) != 0 {
		goto gN
	}
g:
	sS = m.G1
	if sS == 0 {
		goto gO
	}
Y:
	s4 = m.G1
	if s4 == 1 {
		f = b6
		g = Q
		h = s
		i = v
		j = u
		k = r
		l = p
		n = 26
		goto a
	}
	goto bI
gm:
	rH = m.G2
	rI = m.G2
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)))
	*(*int32)(unsafe.Add(a, uint32(rH))) = rJ - 32
	rK = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(rK)))
	rL = *(*int32)(unsafe.Add(a, uint32(S)))
	rM = *(*int32)(unsafe.Add(a, uint32(S)+8))
	rN = *(*int32)(unsafe.Add(a, uint32(S)+16))
	rO = *(*int32)(unsafe.Add(a, uint32(S)+20))
	rP = *(*int32)(unsafe.Add(a, uint32(S)+24))
	rQ = *(*int32)(unsafe.Add(a, uint32(S)+28))
	rR = *(*int32)(unsafe.Add(a, uint32(S)+4))
	rS = *(*int32)(unsafe.Add(a, uint32(S)+12))
	b7 = rS
	E = rL
	g1 = rN
	as = rR
	aX = rP
	g2 = rO
	ai = rQ
	dI = rM
	goto gn
h:
	sV = m.G2
	sW = *(*int32)(unsafe.Add(a, uint32(sV)))
	*(*int32)(unsafe.Add(a, uint32(sW))) = dW
	sX = m.G2
	sY = m.G2
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)))
	*(*int32)(unsafe.Add(a, uint32(sX))) = sZ + 4
	s0 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(s0)))
	*(*int32)(unsafe.Add(a, uint32(T))) = E
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = dI
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = dS
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = dT
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = aY
	*(*int32)(unsafe.Add(a, uint32(T)+24)) = dU
	*(*int32)(unsafe.Add(a, uint32(T)+28)) = dV
	s1 = m.G2
	s2 = m.G2
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)))
	*(*int32)(unsafe.Add(a, uint32(s1))) = s3 + 32
	goto Y
gp:
	rU = m.G2
	rV = m.G2
	rW = *(*int32)(unsafe.Add(a, uint32(rV)))
	*(*int32)(unsafe.Add(a, uint32(rU))) = rW - 4
	rX = m.G2
	rY = *(*int32)(unsafe.Add(a, uint32(rX)))
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)))
	b8 = rZ
	goto gq
gr:
	r1 = m.G0
	g3 = r1 - 16
	m.G0 = g3
	r2 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+2)))
	dJ = base.B2i32(r2&1 == 0)
	aY = g3
	goto gs
gt:
	if dJ == 0 {
		goto gP
	}
gQ:
	dO = b7
	dP = aX
	dQ = ai
	a1 = E + 16
	goto X
gR:
	dK = g4
	goto gu
gP:
	g4 = *(*int32)(unsafe.Add(a, uint32(E+96)))
	if g4 != 0 {
		goto gR
	}
	goto gQ
gv:
	dL = 0
	r5 = m.G1
	if r5 == 2 {
		goto gS
	}
	g7 = dL
	g8 = dL
gT:
	sc = m.G1
	if sc == 2 {
		goto gU
	}
	g9 = dL
gV:
	sj = m.G1
	if sj == 0 {
		goto gW
	}
	b9 = g7
	ca = g8
gX:
	sm = m.G1
	if sm == 0 {
		goto gY
	}
	cb = b9
gZ:
	so = m.G1
	hc = 0
	if base.B2i32(so == hc)|base.B2i32(g9 == hc) != 0 {
		goto g0
	}
	hd = cb
g1:
	dM = hd
Z:
	sr = m.G1
	if sr == 0 {
		goto g2
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	sB = m.G1
	if sB == 1 {
		dS = b7
		dT = dK
		dU = aX
		dV = ai
		dW = 0
		goto h
	}
	K = hf
	goto gw
gS:
	r6 = m.G2
	r7 = m.G2
	r8 = *(*int32)(unsafe.Add(a, uint32(r7)))
	*(*int32)(unsafe.Add(a, uint32(r6))) = r8 - 8
	r9 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(r9)))
	sa = *(*int32)(unsafe.Add(a, uint32(g6)))
	sb = *(*int32)(unsafe.Add(a, uint32(g6)+4))
	g7 = sa
	g8 = sb
	goto gT
g3:
	ss = m.G2
	st = *(*int32)(unsafe.Add(a, uint32(ss)))
	*(*int32)(unsafe.Add(a, uint32(st))) = 0
	su = m.G2
	sv = m.G2
	sw = *(*int32)(unsafe.Add(a, uint32(sv)))
	*(*int32)(unsafe.Add(a, uint32(su))) = sw + 4
	sx = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(sx)))
	*(*int32)(unsafe.Add(a, uint32(he))) = cb
	*(*int32)(unsafe.Add(a, uint32(he)+4)) = ca
	sy = m.G2
	sz = m.G2
	sA = *(*int32)(unsafe.Add(a, uint32(sz)))
	*(*int32)(unsafe.Add(a, uint32(sy))) = sA + 8
	hf = 0
	goto aa
gU:
	sd = m.G2
	se = m.G2
	sf = *(*int32)(unsafe.Add(a, uint32(se)))
	*(*int32)(unsafe.Add(a, uint32(sd))) = sf - 4
	sg = m.G2
	sh = *(*int32)(unsafe.Add(a, uint32(sg)))
	si = *(*int32)(unsafe.Add(a, uint32(sh)))
	g9 = si
	goto gV
gW:
	sk = m.G0
	ha = sk - 16
	m.G0 = ha
	sl = *(*int32)(unsafe.Add(a, _consts[47]))
	b9 = sl
	ca = ha
	goto gX
gY:
	if b9 == 0 {
		goto g4
	}
	sn = *(*int32)(unsafe.Add(a, _consts[48]))
	if sn == 0 {
		dM = b9
		goto Z
	}
	hb = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ca)+12)) = hb
	cb = hb
	goto gZ
g4:
	dM = 18709248
	goto Z
g0:
	m.StepsLeft = b - 1
	sp = Fn8865(m, cb)
	a = m.M
	b = m.StepsLeft
	sq = m.G1
	if sq == 1 {
		goto g3
	}
	hd = sp
	goto g1
g2:
	m.G0 = ca + 16
	hf = dM
	goto aa
gx:
	if K == 0 {
		goto ab
	}
	sD = int32(*(*uint8)(unsafe.Add(a, uint32(K+72))))
	if sD != 0 {
		goto ab
	}
	sE = int32(*(*uint8)(unsafe.Add(a, uint32(K+73))))
	if sE == 0 {
		dO = K
		dP = aX
		dQ = ai
		a1 = E + 16
		goto X
	}
ab:
	sF = int32(*(*uint8)(unsafe.Add(a, uint32(E)+2)))
	hg = 0
	at = hg
	cc = base.B2i32(sF&1 == hg)
	goto gy
gz:
	if cc != 0 {
		cf = K
		au = at
		cg = cc
		ch = ai
		goto f
	}
	dN = *(*int32)(unsafe.Add(a, uint32(E+96)))
	if dN == 0 {
		cf = K
		au = at
		cg = dN
		ch = ai
		goto f
	}
	sH = *(*int32)(unsafe.Add(a, uint32(K)))
	cd = sH
	aZ = dN
	a0 = aY + 12
	goto gA
gB:
	m.StepsLeft = b - 1
	sJ = Fn7464(m, aZ, cd, a0)
	a = m.M
	b = m.StepsLeft
	hh = 1
	sK = m.G1
	if sK == hh {
		dS = cd
		dT = at
		dU = aZ
		dV = a0
		dW = hh
		goto h
	}
	ce = sJ
	goto gC
gD:
	hi = base.B2i32(ce == 0)
	if ce == 0 {
		cf = hi
		au = at
		cg = aZ
		ch = a0
		goto f
	}
	sM = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	hj = hi
	hk = sM
	goto gE
gF:
	hn = cf
	ho = au
	goto gI
gG:
	hm = au
	goto gH
gJ:
	*(*int32)(unsafe.Add(a, uint32(a1+56))) = as
	dR = base.B2i32(as == 0)
	goto gK
gL:
	if dR != 0 {
		goto g
	}
	if as&3 != 0 {
		goto g
	}
	goto gM
gN:
	m.StepsLeft = b - 1
	Fn4467(m, E, as)
	a = m.M
	b = m.StepsLeft
	sR = m.G1
	if sR == 1 {
		dS = dR
		dT = a1
		dU = dP
		dV = dQ
		dW = 2
		goto h
	}
	goto g
gO:
	hp = a1 + 78
	sT = int32(*(*uint8)(unsafe.Add(a, uint32(hp))))
	sU = dI | sT&254
	*(*uint8)(unsafe.Add(a, uint32(hp))) = uint8(sU)
	m.G0 = aY + 16
	goto Y
bJ:
	m.G0 = o + 80
	m.StepsLeft = b
	return
bL:
	s7 = *(*int32)(unsafe.Add(a, _consts[33]))
	a2 = s7
	goto bM
bN:
	s9 = m.G1
	if s9 == 2 {
		goto g5
	}
	co = ci
g6:
	tg = m.G1
	th = m.G1
	if th == 2 {
		goto g7
	}
	hr = 0
g8:
	if base.B2i32(tg == 0)|base.B2i32(hr == 0) != 0 {
		goto g9
	}
	hs = co
ha:
	tq = m.G1
	if tq == 0 {
		goto hb
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	tB = m.G1
	if tB == 1 {
		f = a2
		g = ci
		h = cj
		i = ck
		j = cl
		k = cm
		l = cn
		n = 27
		goto a
	}
	cp = hu
	goto bO
g5:
	ta = m.G2
	tb = m.G2
	tc = *(*int32)(unsafe.Add(a, uint32(tb)))
	*(*int32)(unsafe.Add(a, uint32(ta))) = tc - 4
	td = m.G2
	te = *(*int32)(unsafe.Add(a, uint32(td)))
	tf = *(*int32)(unsafe.Add(a, uint32(te)))
	co = tf
	goto g6
hc:
	tr = m.G2
	ts = *(*int32)(unsafe.Add(a, uint32(tr)))
	*(*int32)(unsafe.Add(a, uint32(ts))) = 0
	tt = m.G2
	tu = m.G2
	tv = *(*int32)(unsafe.Add(a, uint32(tu)))
	ht = 4
	*(*int32)(unsafe.Add(a, uint32(tt))) = tv + ht
	tw = m.G2
	tx = *(*int32)(unsafe.Add(a, uint32(tw)))
	*(*int32)(unsafe.Add(a, uint32(tx))) = co
	ty = m.G2
	tz = m.G2
	tA = *(*int32)(unsafe.Add(a, uint32(tz)))
	*(*int32)(unsafe.Add(a, uint32(ty))) = tA + ht
	hu = 0
	goto ac
g7:
	ti = m.G2
	tj = m.G2
	tk = *(*int32)(unsafe.Add(a, uint32(tj)))
	*(*int32)(unsafe.Add(a, uint32(ti))) = tk - 4
	tl = m.G2
	tm = *(*int32)(unsafe.Add(a, uint32(tl)))
	tn = *(*int32)(unsafe.Add(a, uint32(tm)))
	hr = tn
	goto g8
g9:
	m.StepsLeft = b - 1
	to = Fn7674(m, co)
	a = m.M
	b = m.StepsLeft
	tp = m.G1
	if tp == 1 {
		goto hc
	}
	hs = to
	goto ha
hb:
	hu = hs
	goto ac
bP:
	*(*int32)(unsafe.Add(a, uint32(o))) = cp
	goto bQ
bR:
	m.StepsLeft = b - 1
	Fn3993(m, a2, 16995268, o)
	a = m.M
	b = m.StepsLeft
	tE = m.G1
	if tE == 1 {
		f = a2
		g = cp
		h = cj
		i = ck
		j = cl
		k = cm
		l = cn
		n = 28
		goto a
	}
	goto bS
bT:
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	m.StepsLeft = b - 1
	Fn4103(m, av)
	a = m.M
	b = m.StepsLeft
	tH = m.G1
	if tH == 1 {
		f = av
		g = a3
		h = a4
		i = a5
		j = a6
		k = a7
		l = a8
		n = 29
		goto a
	}
	goto bV
bW:
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	tK = *(*int32)(unsafe.Add(a, _consts[52]))
	d4 = tK
	goto bY
bZ:
	m.StepsLeft = b - 1
	Fn3993(m, d4, 16820968, 0)
	a = m.M
	b = m.StepsLeft
	tM = m.G1
	if tM == 1 {
		f = d4
		g = dY
		h = dZ
		i = d0
		j = d1
		k = d2
		l = d3
		n = 30
		goto a
	}
	goto b0
b1:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8666(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, i0, i1, i2, i3, i4, A, i5, i6, i7, i8, i9, ja, jb, jc, jd int32
	var je, d, r, eB, bk, aE, eC, z, E, f, g, jf, jg, jh, ji, jj int32
	var jk, jl, e, jm, jn, eD, aF, jo, cO, eE, cP, eF, jp, bl, jq, cQ int32
	var jr, js, bm, bn, jt, ju, jv, jw, jx, bo, jy, jz, eG, jA, ak, cR int32
	var c, jB, jC, bp, jD, bq, jE, eH, aG, jF, jG, jH, jI, jJ, br, jK int32
	var jL, jM, jN, bs, eI, eJ, eK, jO, jP, jQ, jR, jS, jT, jU, eL, jV int32
	var jW, cS, eM, eN, eO, eP, eQ, jX, bt, jY, eR, bu, eS, bv, jZ, eT int32
	var j0, eU, eV, eW, eX, eY, j1, cT, cU, j2, eZ, j3, j4, j5, j6, j7 int32
	var j8, j9, ka, bw, kb, kc, kd, ke, e0, kf, kg, kh, bx, ki, cV, e1 int32
	var kj, e2, u, aH, by, kk, e3, kl, cW, km, kn, ko, kp, kq, e4, kr int32
	var ks, e5, e6, kt, ku, kv, kw, kx, ky, kz, e7, kA, kB, e8, kC, bz int32
	var bA, kD, kE, e9, bB, kF, fa, kG, kH, fb, cX, kI, kJ, kK, kL, kM int32
	var kN, kO, fc, kP, kQ, kR, fd, fe, kS, F, kT, kU, ff, fg, fh, cY int32
	var cZ, c0, c1, kV, kW, kX, fi, c2, bC, aa, kY, bD, c3, kZ, al, k0 int32
	var aI, k1, k2, k3, fj, k4, k5, fk, k6, bE, bF, fl, k7, fm, k8, k9 int32
	var fn, la, c4, fo, fp, lb, fq, lc, ld, bG, c5, le, am, lf, aJ, lg int32
	var lh, li, fr, lj, lk, fs, ll, bH, bI, ft, lm, fu, ln, lo, fv, lp int32
	var c6, fw, fx, lq, fy, lr, ls, lt, bJ, aK, lu, fz, lv, c7, lw, lx int32
	var ly, lz, lA, fA, lB, lC, fB, fC, lD, lE, lF, lG, lH, lI, lJ, fD int32
	var lK, lL, fE, lM, bK, bL, lN, lO, fF, bM, lP, fG, lQ, lR, fH, c8 int32
	var lS, lT, lU, lV, lW, lX, lY, fI, lZ, l2, l3, fJ, l4, G, l5, l6 int32
	var fK, fL, fM, c9, da, db, dc, l7, l8, l9, fN, bN, dd, de, ma, mb int32
	var mc, bO, Q, ab, md, fO, me, df, mf, mg, mh, mi, mj, fP, mk, ml int32
	var fQ, fR, mm, mn, mo, mp, mq, mr, ms, fS, mt, mu, fT, mv, bP, bQ int32
	var mw, mx, fU, bR, my, fV, mz, mA, fW, dg, mB, mC, mD, mE, mF, mG int32
	var mH, fX, mI, mJ, mK, fY, mL, H, mM, mN, fZ, f0, f1, dh, di, dj int32
	var dk, mO, mP, mQ, f2, aL, aM, aN, mR, bS, mS, mT, mU, mV, mW, aO int32
	var mX, mY, mZ, m0, m1, dl, bT, an, f3, f4, m2, m3, m4, m5, m6, m7 int32
	var m8, dm, m9, na, f5, f6, dn, ao, bU, nb, nc, nd, f7, ne, f8, nf int32
	var f9, ng, nh, R, ni, nj, do, nk, ga, nl, nm, gb, gc, nn, no, np int32
	var gd, ge, gf, nq, nr, ns, nt, nu, nv, aP, nw, nx, ny, nz, nA, gg int32
	var nB, dp, nC, bV, nD, nE, nF, nG, nH, aQ, nI, nJ, nK, nL, nM, dq int32
	var bW, ap, gh, gi, nN, nO, nP, nQ, nR, nS, nT, dr, nU, nV, gj, gk int32
	var ds, aq, bX, nW, nX, nY, gl, nZ, gm, n0, gn, n1, n2, S, n3, n4 int32
	var dt, n5, gp, n6, n7, gq, gr, n8, n9, oa, gs, gt, gu, ob, oc, od int32
	var oe, of, og, aR, oh, oi, oj, ok, ol, du, T, y, w, x, om, bY int32
	var on, oo, op, ar, oq, bZ, or, os, b0, ot, gv, ou, ac, aS, ov, ow int32
	var dv, ox, oy, oz, oA, oB, gw, oC, oD, gx, gy, oE, oF, oG, oH, oI int32
	var oJ, oK, gz, oL, oM, gA, oN, b1, b2, oO, oP, gB, b3, oQ, gC, oR int32
	var oS, gD, dw, oT, oU, oV, oW, oX, oY, oZ, gE, o0, o1, o2, gF, o3 int32
	var I, o4, o5, gG, dx, dy, dz, o6, o7, o8, gH, dA, as, b4, o9, aT int32
	var pa, gI, dB, gJ, pb, pc, dC, dD, b5, gK, gL, gM, gN, gO, dE, gP int32
	var gQ, gR, dF, gS, dG, gT, gU, pd, b6, pe, b7, gV, gW, gX, s, gY int32
	var gZ, pf, aU, pg, ph, g0, g1, pi, pj, t, dH, b8, pk, g2, pl, g3 int32
	var pm, dI, b9, pn, g4, dJ, po, dK, pp, pq, pr, ps, pt, g5, pu, pv int32
	var g6, g7, pw, px, py, pz, pA, pB, pC, g8, pD, pE, g9, pF, ca, cb int32
	var pG, pH, ha, cc, pI, hb, pJ, pK, hc, dL, pL, pM, pN, pO, pP, pQ int32
	var pR, hd, pS, pT, pU, he, pV, J, pW, pX, pY, pZ, hf, at, cd, p0 int32
	var ce, p1, p2, cf, aV, aW, p3, p4, p5, cg, p6, hg, p7, hh, hi, au int32
	var ch, ci, cj, p8, hj, hk, hl, hm, dM, dN, dO, ck, p9, hn, qa, ho int32
	var hp, dP, ad, U, B, qb, hq, qc, qd, dQ, qe, cl, qf, qg, qh, qi int32
	var aX, hr, qj, hs, qk, ql, dR, qm, cm, qn, qo, ht, qp, hu, cn, aY int32
	var qq, qr, qs, ae, qt, hv, af, ag, av, V, ah, dS, hw, qu, aZ, qv int32
	var qw, hx, hy, hz, hA, qx, hB, hC, qy, ai, dT, qz, hD, qA, qB, dU int32
	var qC, a0, qD, qE, qF, a1, a2, a3, a4, a5, a6, a7, a8, qG, a9, hE int32
	var dV, dW, co, hF, hG, hH, hI, hJ, dX, hK, hL, dY, hM, hN, dZ, hO int32
	var hP, qH, d0, d1, cp, hQ, hR, d2, hS, hT, d3, d4, d5, hU, hV, hW int32
	var d6, d7, d8, hX, hY, hZ, qI, h0, qJ, h1, qK, h2, qL, cq, d9, ea int32
	var eb, ec, ed, ee, ef, qM, qN, h3, W, eg, h4, eh, ba, bb, bc, bd int32
	var qO, cr, ei, be, qP, qQ, cs, ct, qR, qS, cu, cv, cw, qT, qU, qV int32
	var h5, qW, aw, qX, qY, h6, h7, h8, ax, cx, ay, K, L, N, O, P int32
	var qZ, q0, h9, q1, v, cy, q2, q3, ej, q4, q5, q6, q7, q8, ia, q9 int32
	var ra, ib, ic, rb, rc, rd, re, rf, rg, rh, id, ri, rj, ie, rk, cz int32
	var cA, rl, rm, ig, cB, rn, ih, ro, rp, ii, ek, rq, rr, rs, rt, ru int32
	var rv, rw, ij, rx, ry, rz, ik, rA, X, rB, rC, il, el, em, en, rD int32
	var rE, rF, im, eo, cC, rG, rH, rI, az, cD, rJ, rK, ep, rL, rM, rN int32
	var rO, rP, in, rQ, rR, io, ip, rS, rT, rU, rV, rW, rX, rY, iq, rZ int32
	var r0, ir, r1, cE, cF, r2, r3, is, cG, r4, it, r5, r6, iu, eq, r7 int32
	var r8, r9, sa, sb, sc, sd, iv, se, sf, sg, iw, sh, aj, si, sj, sk int32
	var sl, sm, sn, ix, bf, so, cH, sp, sq, sr, ss, st, bg, su, sv, sw int32
	var sx, sy, er, cI, aA, iy, iz, sz, sA, sB, sC, sD, sE, sF, es, sG int32
	var sH, iA, iB, et, aB, cJ, sI, sJ, sK, iC, sL, iD, sM, iE, sN, sO int32
	var Y, sP, sQ, eu, sR, iF, sS, sT, iG, iH, sU, sV, sW, iI, iJ, iK int32
	var sX, sY, sZ, s0, s1, s2, bh, s3, s4, s5, s6, s7, s8, ev, s9, cK int32
	var ta, tb, tc, td, te, bi, tf, tg, th, ti, tj, ew, cL, aC, iL, iM int32
	var tk, tl, tm, tn, to, tp, tq, ex, tr, ts, iN, iO, ey, aD, cM, tt int32
	var tu, tv, iP, tw, iQ, tx, iR, ty, tz, Z, tA, tB, ez, tC, iS, tD int32
	var tE, iT, iU, tF, tG, tH, iV, iW, iX, tI, tJ, tK, tL, tM, tN, bj int32
	var tO, tP, tQ, tR, tS, iY, tT, tU, cN, tV, tW, eA, tX, iZ, tY, tZ int32
	var h, i, j, k, l, n, o, p, q, t0, t1, t2, t3, t4, t5, C int32
	var t6, t7, t8 int32
	var t9 int64
	_, _, _, _, _, _, _, _ = k5, ld, lk, ls, no, n9, sV, tG
	D = 0
	i0 = m.G1
	if i0 == 2 {
		goto ap
	}
	d = l0
	r = l1
	eB = D
	bk = D
	aE = D
	eC = D
	z = D
	E = D
	f = D
	g = D
aq:
	jf = m.G1
	if jf == 2 {
		goto ar
	}
	e = D
as:
	jm = m.G1
	if jm == 0 {
		goto at
	}
	cR = eB
	c = eC
au:
	jB = m.G1
	if jB == 0 {
		goto av
	}
	bp = cR
aw:
	jD = m.G1
	if jD == 0 {
		goto ax
	}
	bq = bp
ay:
	jE = m.G1
	eH = 0
	if base.B2i32(jE == eH)|base.B2i32(e == eH) != 0 {
		goto az
	}
aA:
	e0 = bq
aB:
	kf = m.G1
	if kf == 0 {
		goto aC
	}
	bx = e0
aD:
	ki = m.G1
	if ki == 0 {
		goto aE
	}
	u = bx
	aH = bk
	by = aE
aF:
	kk = m.G1
	if aH != 0 {
		goto aG
	}
	e3 = 1
aH:
	if e3 == 0 {
		c2 = aH
		bC = by
		aa = E
		goto q
	}
	kl = m.G1
	if base.B2i32(kl == 0)|base.B2i32(e == 1) != 0 {
		goto aI
	}
	F = aH
aJ:
	kT = m.G1
	if kT == 0 {
		goto aK
	}
	c0 = by
	c1 = E
aL:
	kV = m.G1
	if base.B2i32(kV == 0)|base.B2i32(e == 2) != 0 {
		goto aM
	}
	fi = c0
aN:
	c2 = F
	bC = fi
	aa = c1
q:
	kY = m.G1
	if kY == 0 {
		goto aO
	}
	bJ = c2
	aK = bC
aP:
	lu = m.G1
	if aK != 0 {
		goto aQ
	}
	fz = 1
aR:
	if fz == 0 {
		bN = bJ
		dd = aK
		de = aa
		goto r
	}
	lv = m.G1
	if base.B2i32(lv == 0)|base.B2i32(e == 3) != 0 {
		goto aS
	}
	G = aK
aT:
	l5 = m.G1
	if l5 == 0 {
		goto aU
	}
	db = bJ
	dc = aa
aV:
	l7 = m.G1
	if base.B2i32(l7 == 0)|base.B2i32(e == 4) != 0 {
		goto aW
	}
	fN = db
aX:
	bN = fN
	dd = G
	de = dc
r:
	ma = m.G1
	if ma == 0 {
		goto aY
	}
	bO = bN
	Q = dd
	ab = de
aZ:
	md = m.G1
	if ab != 0 {
		goto a0
	}
	fO = 1
a1:
	if fO == 0 {
		aL = bO
		aM = z
		aN = ab
		goto s
	}
	me = m.G1
	if base.B2i32(me == 0)|base.B2i32(e == 5) != 0 {
		goto a2
	}
	H = z
a3:
	mM = m.G1
	if mM == 0 {
		goto a4
	}
	dj = bO
	dk = ab
a5:
	mO = m.G1
	if base.B2i32(mO == 0)|base.B2i32(e == 6) != 0 {
		goto a6
	}
	f2 = dj
a7:
	aL = f2
	aM = H
	aN = dk
s:
	mR = m.G1
	if base.B2i32(mR == 0)|base.B2i32(e == 7) != 0 {
		goto a8
	}
a9:
	nA = m.G1
	if nA == 0 {
		goto ba
	}
	dp = aL
bb:
	nC = m.G1
	if base.B2i32(nC == 0)|base.B2i32(e == 8) != 0 {
		goto bc
	}
bd:
	ol = m.G1
	if ol == 0 {
		goto b
	}
	du = u
	T = dp
	y = Q
	w = aM
	x = aN
t:
	om = m.G1
	if om != 0 {
		goto be
	}
	bY = c + 16
bf:
	on = m.G1
	if base.B2i32(on == 0)|base.B2i32(e == 9) != 0 {
		goto bg
	}
	ar = d
bh:
	oq = m.G1
	if oq != 0 {
		goto bi
	}
	bZ = base.B2i32(ar == 0)
bj:
	or = m.G1
	if or == 0 {
		goto bk
	}
	b0 = bZ
bl:
	ot = m.G1
	if ot == 0 {
		goto bm
	}
	ac = ar
	aS = b0
bn:
	ov = m.G1
	if ov|aS == 0 {
		dA = aS
		as = T
		b4 = ac + 16
		goto u
	}
	ow = m.G1
	if base.B2i32(ow == 0)|base.B2i32(e == 10) != 0 {
		goto bo
	}
	I = aS
bp:
	o4 = m.G1
	if o4 == 0 {
		goto bq
	}
	dz = T
br:
	o6 = m.G1
	if base.B2i32(o6 == 0)|base.B2i32(e == 11) != 0 {
		goto bs
	}
	gH = ac
bt:
	dA = I
	as = dz
	b4 = gH
u:
	o9 = m.G1
	if o9 == 0 {
		goto bu
	}
	gW = b4
	gX = dA
bv:
	s = gW
	gY = gX
	gZ = as
bw:
	pf = m.G1
	if pf == 0 {
		goto bx
	}
	t = gY
	dH = gZ
	b8 = y
by:
	pk = m.G1
	if pk == 0 {
		goto bz
	}
	dI = dH
	b9 = b8
bA:
	pn = m.G1
	if pn == 0 {
		goto bB
	}
	dJ = dI
bC:
	po = m.G1
	if base.B2i32(po == 0)|base.B2i32(e == 12) != 0 {
		goto bD
	}
	J = b9
bE:
	pW = m.G1
	if pW == 0 {
		goto bF
	}
	at = dJ
	cd = x
bG:
	p0 = m.G1
	if p0 == 0 {
		goto bH
	}
	cf = J
	aV = w
	aW = cd
bI:
	p3 = m.G1
	if base.B2i32(p3 == 0)|base.B2i32(e == 13) != 0 {
		goto bJ
	}
	cg = cf
bK:
	p6 = m.G1
	if p6 == 0 {
		goto bL
	}
	hh = at
	hi = cg
bM:
	au = hh
	ch = hi
	ci = aV
	cj = aW
i:
	p8 = m.G1
	if p8 != 0 {
		goto bN
	}
	hj = t + 16
	if au != 0 {
		goto bO
	}
	hk = hj
bP:
	hl = hj
	hm = hk
bQ:
	dM = hl
	dN = ci
	dO = cj
	ck = hm
v:
	p9 = m.G1
	if p9 != 0 {
		goto bR
	}
	hn = ck + 44
	qa = *(*int32)(unsafe.Add(a, uint32(hn)))
	ho = hn
	hp = qa
bS:
	dP = ho
	ad = dN
	U = dO
	B = hp
bT:
	qb = m.G1
	if base.B2i32(qb == 0)|base.B2i32(e == 14) != 0 {
		goto bU
	}
	dQ = dP
bV:
	qe = m.G1
	if qe == 0 {
		goto bW
	}
	cl = dQ
bX:
	qf = m.G1
	if base.B2i32(qf == 0)|base.B2i32(e == 15) != 0 {
		goto bY
	}
bZ:
	qh = m.G1
	qi = m.G1
	if qi != 0 {
		goto b0
	}
	aX = base.B2i32(t == B)
b1:
	if aX != 0 {
		goto b2
	}
	hr = 1
b3:
	if hr != 0 {
		goto b4
	}
	ht = aX
b5:
	qp = m.G1
	if qp == 0 {
		goto b6
	}
	cn = ht
	aY = B
b7:
	qq = m.G1
	if base.B2i32(qq == 0)|base.B2i32(e == 18) != 0 {
		goto b8
	}
b9:
	qs = m.G1
	if qs == 0 {
		goto ca
	}
	hv = t
	af = ad
	ag = U
	av = g
cb:
	V = hv
	ah = cn
	dS = aY
	hw = f
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qu = m.G1
	if qu == 0 {
		goto cd
	}
	ai = dS
	dT = hw
ce:
	qz = m.G1
	if base.B2i32(qz == 0)|base.B2i32(e == 19) != 0 {
		goto cf
	}
	dU = dT
cg:
	qC = m.G1
	if qC == 0 {
		goto ch
	}
	a0 = dU
ci:
	qD = m.G1
	if base.B2i32(qD == 0)|base.B2i32(e == 20) != 0 {
		goto cj
	}
ck:
	qF = m.G1
	if qF == 0 {
		goto cl
	}
	a1 = s
	a2 = V
	a3 = ah
	a4 = ai
	a5 = af
	a6 = ag
	a7 = a0
	a8 = av
h:
	qG = m.G1
	if qG == 0 {
		goto cm
	}
	cq = a1
	d9 = a2
	ea = a3
	eb = a4
	ec = a5
	ed = a6
	ee = a7
	ef = a8
w:
	qM = m.G1
	if qM == 0 {
		goto cn
	}
	h3 = d9
co:
	W = cq
	eg = h3
	h4 = ea
	eh = eb
	ba = ec
	bb = ed
	bc = ee
	bd = ef
cp:
	qO = m.G1
	if qO == 0 {
		goto cq
	}
	cu = eg
	cv = h4
	cw = eh
cr:
	qT = m.G1
	if base.B2i32(qT == 0)|base.B2i32(e == 21) != 0 {
		goto cs
	}
	h5 = cu
ct:
	qW = m.G1
	if qW == 0 {
		goto cu
	}
	h7 = h5
	h8 = cv
cv:
	ax = W
	cx = h7
	ay = h8
	K = cw
	L = ba
	N = bb
	O = bc
	P = bd
j:
	qZ = m.G1
	if qZ == 0 {
		goto cw
	}
	v = ax
	cy = cx
cx:
	q2 = m.G1
	if q2|cy == 0 {
		eo = ay
		cC = v + 16
		goto x
	}
	q3 = m.G1
	if base.B2i32(q3 == 0)|base.B2i32(e == 22) != 0 {
		goto cy
	}
	X = cy
cz:
	rB = m.G1
	if rB == 0 {
		goto cA
	}
	en = ay
cB:
	rD = m.G1
	if base.B2i32(rD == 0)|base.B2i32(e == 23) != 0 {
		goto cC
	}
	im = X
cD:
	eo = en
	cC = im
x:
	rG = m.G1
	if rG == 0 {
		goto cE
	}
	az = cC
	cD = eo
cF:
	rJ = m.G1
	if rJ|cD == 0 {
		bf = v + 16
		goto y
	}
	rK = m.G1
	if base.B2i32(rK == 0)|base.B2i32(e == 24) != 0 {
		goto cG
	}
	aj = cD
cH:
	si = m.G1
	if si == 0 {
		goto cI
	}
cJ:
	sl = m.G1
	if base.B2i32(sl == 0)|base.B2i32(e == 25) != 0 {
		goto cK
	}
	ix = aj
cL:
	bf = ix
y:
	so = m.G1
	if base.B2i32(so == 0)|base.B2i32(e == 26) != 0 {
		goto cM
	}
cN:
	s7 = m.G1
	if s7 == 0 {
		goto cO
	}
	ev = az
cP:
	s9 = m.G1
	if base.B2i32(s9 == 0)|base.B2i32(e == 27) != 0 {
		goto cQ
	}
b:
	tS = m.G1
	if tS == 0 {
		goto cR
	}
k:
	tZ = m.G1
	if tZ == 0 {
		goto cS
	}
cT:
	m.StepsLeft = b
	return
ap:
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 - 40
	i4 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(i4)))
	i5 = *(*int32)(unsafe.Add(a, uint32(A)))
	i6 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	i7 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	i8 = *(*int32)(unsafe.Add(a, uint32(A)+16))
	i9 = *(*int32)(unsafe.Add(a, uint32(A)+20))
	ja = *(*int32)(unsafe.Add(a, uint32(A)+24))
	jb = *(*int32)(unsafe.Add(a, uint32(A)+28))
	jc = *(*int32)(unsafe.Add(a, uint32(A)+32))
	jd = *(*int32)(unsafe.Add(a, uint32(A)+36))
	je = *(*int32)(unsafe.Add(a, uint32(A)+4))
	d = i5
	r = je
	eB = i6
	bk = i7
	aE = i8
	eC = i9
	z = ja
	E = jb
	f = jc
	g = jd
	goto aq
a:
	t0 = m.G2
	t1 = *(*int32)(unsafe.Add(a, uint32(t0)))
	*(*int32)(unsafe.Add(a, uint32(t1))) = q
	t2 = m.G2
	t3 = m.G2
	t4 = *(*int32)(unsafe.Add(a, uint32(t3)))
	*(*int32)(unsafe.Add(a, uint32(t2))) = t4 + 4
	t5 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(t5)))
	*(*int32)(unsafe.Add(a, uint32(C))) = h
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+36)) = p
	t6 = m.G2
	t7 = m.G2
	t8 = *(*int32)(unsafe.Add(a, uint32(t7)))
	*(*int32)(unsafe.Add(a, uint32(t6))) = t8 + 40
	m.StepsLeft = b
	return
ar:
	jg = m.G2
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = ji - 4
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	e = jl
	goto as
at:
	jn = m.G0
	eD = jn - 48
	m.G0 = eD
	aF = 0
	jo = m.G0
	cO = jo - 16
	m.G0 = cO
	if d == aF {
		ak = aF
		goto g
	}
	if d&3 != 0 {
		ak = aF
		goto g
	}
	eE = *(*int32)(unsafe.Add(a, _consts[24]))
	if eE == 0 {
		goto cU
	}
	bl = eE
cV:
	if bl != 0 {
		goto cW
	}
cX:
	cQ = bl
z:
	m.StepsLeft = b - 1
	jr = Fn4448(m, cQ)
	a = m.M
	b = m.StepsLeft
	bm = jr
cY:
	bn = 0
	jt = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if jt == bn {
		goto A
	}
	ju = *(*int32)(unsafe.Add(a, uint32(d&-65536)))
	jv = *(*int32)(unsafe.Add(a, uint32(ju+36)))
	if jv == bm {
		goto A
	}
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(bm+16))))
	if jw&128 == 0 {
		ak = bn
		goto g
	}
A:
	jx = *(*int32)(unsafe.Add(a, uint32(bm+1340)))
	if jx == 0 {
		ak = bn
		goto g
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d&-65536)))
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(bo+28))))
	if jy&1 == 0 {
		ak = bn
		goto g
	}
	t9 = *(*int64)(unsafe.Add(a, uint32(bo+8)))
	jz = *(*int32)(unsafe.Add(a, uint32(bo+4)))
	eG = base.I32_wrap_i64(int64(uint64(t9*base.I64_extend_i32_u(d-jz)) >> 48))
	jA = *(*int32)(unsafe.Add(a, uint32(bo+int32(uint32(eG)>>3)&8188+316)))
	ak = int32(uint32(jA^-1)>>(uint(eG)%32)) & 1
g:
	m.G0 = cO + 16
	cR = ak
	c = eD
	goto au
cZ:
	js = *(*int32)(unsafe.Add(a, uint32(bl+328)))
	bm = js
	goto cY
cU:
	cP = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(cO)+12)) = cP
	if cP == 0 {
		cQ = aF
		goto z
	}
	eF = *(*int32)(unsafe.Add(a, uint32(cP+28)))
	if eF == 0 {
		cQ = aF
		goto z
	}
	jp = *(*int32)(unsafe.Add(a, uint32(eF+12)))
	bl = jp
	goto cV
cW:
	jq = *(*int32)(unsafe.Add(a, _consts[26]))
	if jq == 0 {
		goto cZ
	}
	goto cX
av:
	if cR != 0 {
		goto k
	}
	jC = *(*int32)(unsafe.Add(a, _consts[24]))
	bp = jC
	goto aw
ax:
	if bp != 0 {
		e0 = bp
		goto aB
	}
	bq = c + 28
	goto ay
az:
	aG = 0
	jF = m.G1
	if jF == 2 {
		goto c0
	}
	bs = bq
	eI = aG
	eJ = aG
	eK = aG
c1:
	jO = m.G1
	if jO == 2 {
		goto c2
	}
	eL = aG
c3:
	jV = m.G1
	if jV == 0 {
		goto c4
	}
	eR = aG
	bu = eI
	eS = eJ
	bv = eK
c5:
	jZ = m.G1
	if jZ == 0 {
		goto c6
	}
	cU = eS
c7:
	j2 = m.G1
	eZ = 0
	if base.B2i32(j2 == eZ)|base.B2i32(eL == eZ) != 0 {
		goto c8
	}
B:
	j4 = m.G1
	if j4 == 0 {
		goto c9
	}
C:
	ke = m.G1
	if ke == 1 {
		h = d
		i = bq
		j = bk
		k = aE
		l = z
		n = E
		o = f
		p = g
		q = 0
		goto a
	}
	goto aA
c0:
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI - 16
	jJ = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(jJ)))
	jK = *(*int32)(unsafe.Add(a, uint32(br)))
	jL = *(*int32)(unsafe.Add(a, uint32(br)+4))
	jM = *(*int32)(unsafe.Add(a, uint32(br)+8))
	jN = *(*int32)(unsafe.Add(a, uint32(br)+12))
	bs = jK
	eI = jN
	eJ = jL
	eK = jM
	goto c1
da:
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = 0
	j7 = m.G2
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = j9 + 4
	ka = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = bs
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = cU
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = bv
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = bu
	kb = m.G2
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = kd + 16
	goto C
c2:
	jP = m.G2
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = jR - 4
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	eL = jU
	goto c3
c4:
	jW = m.G0
	cS = jW - 16
	m.G0 = cS
	eM = *(*int32)(unsafe.Add(a, _consts[46]))
	eN = *(*int32)(unsafe.Add(a, _consts[24]))
	if eN != 0 {
		bt = eN
		goto D
	}
	eO = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(cS)+8)) = eO
	eP = 0
	eQ = *(*int32)(unsafe.Add(a, uint32(eO+28)))
	if eQ == eP {
		bt = eP
		goto D
	}
	jX = *(*int32)(unsafe.Add(a, uint32(eQ+12)))
	bt = jX
D:
	jY = *(*int32)(unsafe.Add(a, uint32(eM+44)))
	eR = base.B2i32(bt != jY)
	bu = cS
	eS = bt
	bv = eM
	goto c5
c6:
	if eR == 0 {
		goto db
	}
	eV = *(*int32)(unsafe.Add(a, _consts[24]))
	if eV != 0 {
		cT = eV
		goto E
	}
	eW = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = eW
	eX = 0
	eY = *(*int32)(unsafe.Add(a, uint32(eW+28)))
	if eY == eX {
		cT = eX
		goto E
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(eY+12)))
	cT = j1
E:
	cU = cT
	goto c7
db:
	eT = bv + 48
	j0 = *(*int32)(unsafe.Add(a, uint32(eT)))
	eU = j0 + 1
	*(*int32)(unsafe.Add(a, uint32(eT))) = eU
	*(*int32)(unsafe.Add(a, uint32(bs))) = eU
	goto B
c8:
	m.StepsLeft = b - 1
	Fn9086(m, cU, bv, bs)
	a = m.M
	b = m.StepsLeft
	j3 = m.G1
	if j3 == 1 {
		goto da
	}
	goto B
c9:
	m.G0 = bu + 16
	goto C
aC:
	kg = *(*int32)(unsafe.Add(a, _consts[24]))
	if kg == 0 {
	}
	kh = *(*int32)(unsafe.Add(a, uint32(d+56)))
	bx = kh
	goto aD
aE:
	if bx != 0 {
		du = bx
		T = bk
		y = aE
		w = z
		x = E
		goto t
	}
	cV = *(*int32)(unsafe.Add(a, uint32(d)))
	if d == 0 {
		goto l
	}
	if d&3 != 0 {
		goto l
	}
	if cV&31 != 28 {
		goto l
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(d - -64)))
	kj = base.B2i32(e1 == 2)
	if e1 == 2 {
		du = kj
		T = cV
		y = aE
		w = z
		x = E
		goto t
	}
l:
	e2 = d + 16
	u = e2
	aH = cV & 16384
	by = e2
	goto aF
aG:
	e3 = kk
	goto aH
aI:
	cW = 0
	km = m.G1
	if km == 2 {
		goto dc
	}
	e5 = cW
	e6 = cW
dd:
	kt = m.G1
	if kt == 2 {
		goto de
	}
	e7 = cW
df:
	kA = m.G1
	if kA == 0 {
		goto dg
	}
	bz = e5
	bA = e6
dh:
	kD = m.G1
	if kD == 0 {
		goto di
	}
	bB = bz
dj:
	kF = m.G1
	fa = 0
	if base.B2i32(kF == fa)|base.B2i32(e7 == fa) != 0 {
		goto dk
	}
	fb = bB
dl:
	cX = fb
F:
	kI = m.G1
	if kI == 0 {
		goto dm
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	fe = 1
	kS = m.G1
	if kS == fe {
		h = d
		i = u
		j = aH
		k = by
		l = z
		n = E
		o = f
		p = g
		q = fe
		goto a
	}
	F = fd
	goto aJ
dc:
	kn = m.G2
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(kn))) = kp - 8
	kq = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(kq)))
	kr = *(*int32)(unsafe.Add(a, uint32(e4)))
	ks = *(*int32)(unsafe.Add(a, uint32(e4)+4))
	e5 = kr
	e6 = ks
	goto dd
dn:
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = 0
	kL = m.G2
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	*(*int32)(unsafe.Add(a, uint32(kL))) = kN + 4
	kO = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = bB
	*(*int32)(unsafe.Add(a, uint32(fc)+4)) = bA
	kP = m.G2
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = kR + 8
	fd = 0
	goto G
de:
	ku = m.G2
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(ku))) = kw - 4
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	e7 = kz
	goto df
dg:
	kB = m.G0
	e8 = kB - 16
	m.G0 = e8
	kC = *(*int32)(unsafe.Add(a, _consts[47]))
	bz = kC
	bA = e8
	goto dh
di:
	if bz == 0 {
		goto do
	}
	kE = *(*int32)(unsafe.Add(a, _consts[48]))
	if kE == 0 {
		cX = bz
		goto F
	}
	e9 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = e9
	bB = e9
	goto dj
do:
	cX = 18709248
	goto F
dk:
	m.StepsLeft = b - 1
	kG = Fn8865(m, bB)
	a = m.M
	b = m.StepsLeft
	kH = m.G1
	if kH == 1 {
		goto dn
	}
	fb = kG
	goto dl
dm:
	m.G0 = bA + 16
	fd = cX
	goto G
aK:
	kU = base.B2i32(F == 0)
	if F == 0 {
		cY = kU
		cZ = E
		goto H
	}
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(F+72))))
	if ff != 0 {
		cY = ff
		cZ = E
		goto H
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(F+73))))
	fh = base.B2i32(fg != 1)
	if fg != 1 {
		c2 = F
		bC = u
		aa = fh
		goto q
	}
	cY = u
	cZ = fh
H:
	c0 = cY
	c1 = cZ
	goto aL
aM:
	m.StepsLeft = b - 1
	kW = Fn3392(m, d, F)
	a = m.M
	b = m.StepsLeft
	kX = m.G1
	if kX == 1 {
		h = d
		i = u
		j = F
		k = c0
		l = z
		n = c1
		o = f
		p = g
		q = 2
		goto a
	}
	fi = kW
	goto aN
aO:
	bD = *(*int32)(unsafe.Add(a, uint32(bC+28)))
	c3 = 0
	kZ = m.G0
	al = kZ - 16
	m.G0 = al
	if bD == c3 {
		goto I
	}
	m.StepsLeft = b - 1
	k0 = Fn7987(m, bD, r, al+8)
	a = m.M
	b = m.StepsLeft
	if k0 == 0 {
		goto I
	}
	aI = *(*int32)(unsafe.Add(a, uint32(al)+8))
	k1 = *(*int32)(unsafe.Add(a, uint32(aI+8)))
	k2 = *(*int32)(unsafe.Add(a, uint32(k1+16)))
	if k2 != 2 {
		goto J
	}
	k3 = *(*int32)(unsafe.Add(a, _consts[46]))
	fj = k3 + 652
	m.StepsLeft = b - 1
	k4 = Fn7974(m, fj, r, al+12)
	a = m.M
	b = m.StepsLeft
	if k4 == 0 {
		goto J
	}
	m.StepsLeft = b - 1
	k5 = Fn7977(m, fj, r)
	a = m.M
	b = m.StepsLeft
	fk = *(*int32)(unsafe.Add(a, uint32(al)+12))
	k6 = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = k6 | 8388608
J:
	bE = *(*int32)(unsafe.Add(a, uint32(aI+4)))
	if bE <= 0 {
		goto m
	}
	if bE != 1 {
		goto dp
	}
	fo = c3
dq:
	fp = 12
	lb = *(*int32)(unsafe.Add(a, uint32(aI+fp+fo*fp)))
	fq = lb + 4
	lc = *(*int32)(unsafe.Add(a, uint32(fq)))
	if lc == 10 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(fq))) = 10
m:
	m.StepsLeft = b - 1
	Fn4615(m, aI)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ld = Fn7993(m, bD, r)
	a = m.M
	b = m.StepsLeft
I:
	m.G0 = al + 16
	bG = *(*int32)(unsafe.Add(a, uint32(d+44)))
	if bD != bG {
		goto dr
	}
ds:
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	bJ = u
	aK = lt & 64
	goto aP
dp:
	bF = aI + 24
	fl = c3
dt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(bF-12)))
	fm = k7 + 4
	k8 = *(*int32)(unsafe.Add(a, uint32(fm)))
	if k8 != 10 {
		goto du
	}
dv:
	k9 = *(*int32)(unsafe.Add(a, uint32(bF)))
	fn = k9 + 4
	la = *(*int32)(unsafe.Add(a, uint32(fn)))
	if la != 10 {
		goto dw
	}
dx:
	c4 = fl + 2
	if bE&2147483646 != c4 {
		bF = bF + 24
		fl = c4
		goto dt
	}
	if bE&1 == 0 {
		goto m
	}
	fo = c4
	goto dq
du:
	*(*int32)(unsafe.Add(a, uint32(fm))) = 10
	goto dv
dw:
	*(*int32)(unsafe.Add(a, uint32(fn))) = 10
	goto dx
dr:
	c5 = 0
	le = m.G0
	am = le - 16
	m.G0 = am
	if bG == c5 {
		goto K
	}
	m.StepsLeft = b - 1
	lf = Fn7987(m, bG, r, am+8)
	a = m.M
	b = m.StepsLeft
	if lf == 0 {
		goto K
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(am)+8))
	lg = *(*int32)(unsafe.Add(a, uint32(aJ+8)))
	lh = *(*int32)(unsafe.Add(a, uint32(lg+16)))
	if lh != 2 {
		goto L
	}
	li = *(*int32)(unsafe.Add(a, _consts[46]))
	fr = li + 652
	m.StepsLeft = b - 1
	lj = Fn7974(m, fr, r, am+12)
	a = m.M
	b = m.StepsLeft
	if lj == 0 {
		goto L
	}
	m.StepsLeft = b - 1
	lk = Fn7977(m, fr, r)
	a = m.M
	b = m.StepsLeft
	fs = *(*int32)(unsafe.Add(a, uint32(am)+12))
	ll = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = ll | 8388608
L:
	bH = *(*int32)(unsafe.Add(a, uint32(aJ+4)))
	if bH <= 0 {
		goto n
	}
	if bH != 1 {
		goto dy
	}
	fw = c5
dz:
	fx = 12
	lq = *(*int32)(unsafe.Add(a, uint32(aJ+fx+fw*fx)))
	fy = lq + 4
	lr = *(*int32)(unsafe.Add(a, uint32(fy)))
	if lr == 10 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(fy))) = 10
n:
	m.StepsLeft = b - 1
	Fn4615(m, aJ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ls = Fn7993(m, bG, r)
	a = m.M
	b = m.StepsLeft
K:
	m.G0 = am + 16
	goto ds
dy:
	bI = aJ + 24
	ft = c5
dA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lm = *(*int32)(unsafe.Add(a, uint32(bI-12)))
	fu = lm + 4
	ln = *(*int32)(unsafe.Add(a, uint32(fu)))
	if ln != 10 {
		goto dB
	}
dC:
	lo = *(*int32)(unsafe.Add(a, uint32(bI)))
	fv = lo + 4
	lp = *(*int32)(unsafe.Add(a, uint32(fv)))
	if lp != 10 {
		goto dD
	}
dE:
	c6 = ft + 2
	if bH&2147483646 != c6 {
		bI = bI + 24
		ft = c6
		goto dA
	}
	if bH&1 == 0 {
		goto n
	}
	fw = c6
	goto dz
dB:
	*(*int32)(unsafe.Add(a, uint32(fu))) = 10
	goto dC
dD:
	*(*int32)(unsafe.Add(a, uint32(fv))) = 10
	goto dE
aQ:
	fz = lu
	goto aR
aS:
	c7 = 0
	lw = m.G1
	if lw == 2 {
		goto dF
	}
	fB = c7
	fC = c7
dG:
	lD = m.G1
	if lD == 2 {
		goto dH
	}
	fD = c7
dI:
	lK = m.G1
	if lK == 0 {
		goto dJ
	}
	bK = fB
	bL = fC
dK:
	lN = m.G1
	if lN == 0 {
		goto dL
	}
	bM = bK
dM:
	lP = m.G1
	fG = 0
	if base.B2i32(lP == fG)|base.B2i32(fD == fG) != 0 {
		goto dN
	}
	fH = bM
dO:
	c8 = fH
M:
	lS = m.G1
	if lS == 0 {
		goto dP
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	l4 = m.G1
	if l4 == 1 {
		h = d
		i = u
		j = bJ
		k = aK
		l = z
		n = aa
		o = f
		p = g
		q = 3
		goto a
	}
	G = fJ
	goto aT
dF:
	lx = m.G2
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(lx))) = lz - 8
	lA = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(lA)))
	lB = *(*int32)(unsafe.Add(a, uint32(fA)))
	lC = *(*int32)(unsafe.Add(a, uint32(fA)+4))
	fB = lB
	fC = lC
	goto dG
dQ:
	lT = m.G2
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	*(*int32)(unsafe.Add(a, uint32(lU))) = 0
	lV = m.G2
	lW = m.G2
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	*(*int32)(unsafe.Add(a, uint32(lV))) = lX + 4
	lY = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(lY)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = bM
	*(*int32)(unsafe.Add(a, uint32(fI)+4)) = bL
	lZ = m.G2
	l2 = m.G2
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(lZ))) = l3 + 8
	fJ = 0
	goto N
dH:
	lE = m.G2
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(lE))) = lG - 4
	lH = m.G2
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	fD = lJ
	goto dI
dJ:
	lL = m.G0
	fE = lL - 16
	m.G0 = fE
	lM = *(*int32)(unsafe.Add(a, _consts[47]))
	bK = lM
	bL = fE
	goto dK
dL:
	if bK == 0 {
		goto dR
	}
	lO = *(*int32)(unsafe.Add(a, _consts[48]))
	if lO == 0 {
		c8 = bK
		goto M
	}
	fF = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bL)+12)) = fF
	bM = fF
	goto dM
dR:
	c8 = 18709248
	goto M
dN:
	m.StepsLeft = b - 1
	lQ = Fn8865(m, bM)
	a = m.M
	b = m.StepsLeft
	lR = m.G1
	if lR == 1 {
		goto dQ
	}
	fH = lQ
	goto dO
dP:
	m.G0 = bL + 16
	fJ = c8
	goto N
aU:
	l6 = base.B2i32(G == 0)
	if G == 0 {
		c9 = l6
		da = aa
		goto O
	}
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(G+72))))
	if fK != 0 {
		c9 = fK
		da = aa
		goto O
	}
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(G+73))))
	fM = base.B2i32(fL != 1)
	if fL != 1 {
		bN = u
		dd = G
		de = fM
		goto r
	}
	c9 = u
	da = fM
O:
	db = c9
	dc = da
	goto aV
aW:
	m.StepsLeft = b - 1
	l8 = Fn3392(m, d, G)
	a = m.M
	b = m.StepsLeft
	l9 = m.G1
	if l9 == 1 {
		h = d
		i = u
		j = db
		k = G
		l = z
		n = dc
		o = f
		p = g
		q = 4
		goto a
	}
	fN = l8
	goto aX
aY:
	mb = *(*int32)(unsafe.Add(a, uint32(bN+24)))
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	bO = u
	Q = mb
	ab = mc & 64
	goto aZ
a0:
	fO = md
	goto a1
a2:
	df = 0
	mf = m.G1
	if mf == 2 {
		goto dS
	}
	fQ = df
	fR = df
dT:
	mm = m.G1
	if mm == 2 {
		goto dU
	}
	fS = df
dV:
	mt = m.G1
	if mt == 0 {
		goto dW
	}
	bP = fQ
	bQ = fR
dX:
	mw = m.G1
	if mw == 0 {
		goto dY
	}
	bR = bP
dZ:
	my = m.G1
	fV = 0
	if base.B2i32(my == fV)|base.B2i32(fS == fV) != 0 {
		goto d0
	}
	fW = bR
d1:
	dg = fW
P:
	mB = m.G1
	if mB == 0 {
		goto d2
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	mL = m.G1
	if mL == 1 {
		h = d
		i = u
		j = bO
		k = Q
		l = z
		n = ab
		o = f
		p = g
		q = 5
		goto a
	}
	H = fY
	goto a3
dS:
	mg = m.G2
	mh = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	*(*int32)(unsafe.Add(a, uint32(mg))) = mi - 8
	mj = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(mj)))
	mk = *(*int32)(unsafe.Add(a, uint32(fP)))
	ml = *(*int32)(unsafe.Add(a, uint32(fP)+4))
	fQ = mk
	fR = ml
	goto dT
d3:
	mC = m.G2
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	*(*int32)(unsafe.Add(a, uint32(mD))) = 0
	mE = m.G2
	mF = m.G2
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	*(*int32)(unsafe.Add(a, uint32(mE))) = mG + 4
	mH = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(mH)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = bR
	*(*int32)(unsafe.Add(a, uint32(fX)+4)) = bQ
	mI = m.G2
	mJ = m.G2
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	*(*int32)(unsafe.Add(a, uint32(mI))) = mK + 8
	fY = 0
	goto Q
dU:
	mn = m.G2
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(mn))) = mp - 4
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	fS = ms
	goto dV
dW:
	mu = m.G0
	fT = mu - 16
	m.G0 = fT
	mv = *(*int32)(unsafe.Add(a, _consts[47]))
	bP = mv
	bQ = fT
	goto dX
dY:
	if bP == 0 {
		goto d4
	}
	mx = *(*int32)(unsafe.Add(a, _consts[48]))
	if mx == 0 {
		dg = bP
		goto P
	}
	fU = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bQ)+12)) = fU
	bR = fU
	goto dZ
d4:
	dg = 18709248
	goto P
d0:
	m.StepsLeft = b - 1
	mz = Fn8865(m, bR)
	a = m.M
	b = m.StepsLeft
	mA = m.G1
	if mA == 1 {
		goto d3
	}
	fW = mz
	goto d1
d2:
	m.G0 = bQ + 16
	fY = dg
	goto Q
a4:
	mN = base.B2i32(H == 0)
	if H == 0 {
		dh = mN
		di = ab
		goto R
	}
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(H+72))))
	if fZ != 0 {
		dh = fZ
		di = ab
		goto R
	}
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(H+73))))
	f1 = base.B2i32(f0 != 1)
	if f0 != 1 {
		aL = u
		aM = H
		aN = f1
		goto s
	}
	dh = u
	di = f1
R:
	dj = dh
	dk = di
	goto a5
a6:
	m.StepsLeft = b - 1
	mP = Fn3392(m, d, H)
	a = m.M
	b = m.StepsLeft
	mQ = m.G1
	if mQ == 1 {
		h = d
		i = u
		j = dj
		k = Q
		l = H
		n = dk
		o = f
		p = g
		q = 6
		goto a
	}
	f2 = mP
	goto a7
a8:
	bS = 0
	mS = m.G1
	if mS == 2 {
		goto d5
	}
	dl = d
	bT = aL
	an = r
	f3 = bS
	f4 = bS
d6:
	m2 = m.G1
	if m2 == 2 {
		goto d7
	}
	dm = bS
d8:
	m9 = m.G1
	if m9 == 0 {
		goto d9
	}
	dn = bS
	ao = f3
	bU = f4
ea:
	nb = m.G1
	if nb == 0 {
		goto eb
	}
	f7 = dn
ec:
	ne = m.G1
	if f7 != 0 {
		goto ed
	}
	f8 = 1
ee:
	if f8 != 0 {
		goto ef
	}
	gb = an
	gc = ao
eg:
	nn = m.G1
	if nn == 0 {
		goto eh
	}
c:
	np = m.G1
	if np == 0 {
		goto ei
	}
S:
	nz = m.G1
	if nz == 1 {
		h = d
		i = u
		j = aL
		k = Q
		l = aM
		n = aN
		o = f
		p = g
		q = 7
		goto a
	}
	goto a9
d5:
	mT = m.G2
	mU = m.G2
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = mV - 20
	mW = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(mW)))
	mX = *(*int32)(unsafe.Add(a, uint32(aO)))
	mY = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	mZ = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	m0 = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	m1 = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	dl = mX
	bT = mY
	an = mZ
	f3 = m0
	f4 = m1
	goto d6
T:
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(nr))) = gf
	ns = m.G2
	nt = m.G2
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	*(*int32)(unsafe.Add(a, uint32(ns))) = nu + 4
	nv = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(nv)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = dl
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = gd
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = ge
	*(*int32)(unsafe.Add(a, uint32(aP)+16)) = bU
	nw = m.G2
	nx = m.G2
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	*(*int32)(unsafe.Add(a, uint32(nw))) = ny + 20
	goto S
d7:
	m3 = m.G2
	m4 = m.G2
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	*(*int32)(unsafe.Add(a, uint32(m3))) = m5 - 4
	m6 = m.G2
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	dm = m8
	goto d8
d9:
	na = m.G0
	f5 = na - 16
	m.G0 = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(bT+24)))
	dn = base.B2i32(f6 == 0)
	ao = f6
	bU = f5
	goto ea
eb:
	if dn != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	nc = Fn7987(m, ao, an, bU+12)
	a = m.M
	b = m.StepsLeft
	if nc == 0 {
		goto c
	}
	nd = *(*int32)(unsafe.Add(a, _consts[24]))
	f7 = nd
	goto ec
ed:
	f8 = ne
	goto ee
ef:
	nf = m.G1
	f9 = 0
	if base.B2i32(nf == f9)|base.B2i32(dm == f9) != 0 {
		goto ej
	}
	R = ao
ek:
	ni = m.G1
	if ni == 0 {
		goto el
	}
	do = an
em:
	nk = m.G1
	if base.B2i32(nk == 0)|base.B2i32(dm == 1) != 0 {
		goto en
	}
eo:
	nm = m.G1
	if nm == 0 {
		goto c
	}
	gb = do
	gc = R
	goto eg
ej:
	m.StepsLeft = b - 1
	ng = Fn7998(m, ao)
	a = m.M
	b = m.StepsLeft
	nh = m.G1
	if nh == 1 {
		gd = an
		ge = ao
		gf = 0
		goto T
	}
	R = ng
	goto ek
el:
	m.StepsLeft = b - 1
	nj = Fn7993(m, R, an)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bT+24))) = R
	if R == 0 {
		goto c
	}
	if R&3 != 0 {
		goto c
	}
	do = nj
	goto em
en:
	m.StepsLeft = b - 1
	Fn4467(m, dl, R)
	a = m.M
	b = m.StepsLeft
	ga = 1
	nl = m.G1
	if nl == ga {
		gd = do
		ge = R
		gf = ga
		goto T
	}
	goto eo
eh:
	m.StepsLeft = b - 1
	no = Fn7993(m, gc, gb)
	a = m.M
	b = m.StepsLeft
	goto c
ei:
	m.G0 = bU + 16
	goto S
ba:
	gg = *(*int32)(unsafe.Add(a, uint32(d+40)))
	nB = base.B2i32(Q == gg)
	if Q == gg {
		goto b
	}
	dp = nB
	goto bb
bc:
	bV = 0
	nD = m.G1
	if nD == 2 {
		goto ep
	}
	dq = d
	bW = u
	ap = r
	gh = bV
	gi = bV
eq:
	nN = m.G1
	if nN == 2 {
		goto er
	}
	dr = bV
es:
	nU = m.G1
	if nU == 0 {
		goto et
	}
	ds = bV
	aq = gh
	bX = gi
eu:
	nW = m.G1
	if nW == 0 {
		goto ev
	}
	gl = ds
ew:
	nZ = m.G1
	if gl != 0 {
		goto ex
	}
	gm = 1
ey:
	if gm != 0 {
		goto ez
	}
	gq = ap
	gr = aq
eA:
	n8 = m.G1
	if n8 == 0 {
		goto eB
	}
d:
	oa = m.G1
	if oa == 0 {
		goto eC
	}
U:
	ok = m.G1
	if ok == 1 {
		h = d
		i = u
		j = dp
		k = Q
		l = aM
		n = aN
		o = f
		p = g
		q = 8
		goto a
	}
	goto bd
ep:
	nE = m.G2
	nF = m.G2
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	*(*int32)(unsafe.Add(a, uint32(nE))) = nG - 20
	nH = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(nH)))
	nI = *(*int32)(unsafe.Add(a, uint32(aQ)))
	nJ = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	nK = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	nL = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	nM = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	dq = nI
	bW = nJ
	ap = nK
	gh = nL
	gi = nM
	goto eq
V:
	ob = m.G2
	oc = *(*int32)(unsafe.Add(a, uint32(ob)))
	*(*int32)(unsafe.Add(a, uint32(oc))) = gu
	od = m.G2
	oe = m.G2
	of = *(*int32)(unsafe.Add(a, uint32(oe)))
	*(*int32)(unsafe.Add(a, uint32(od))) = of + 4
	og = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(og)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = dq
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = bW
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = gs
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = gt
	*(*int32)(unsafe.Add(a, uint32(aR)+16)) = bX
	oh = m.G2
	oi = m.G2
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	*(*int32)(unsafe.Add(a, uint32(oh))) = oj + 20
	goto U
er:
	nO = m.G2
	nP = m.G2
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	*(*int32)(unsafe.Add(a, uint32(nO))) = nQ - 4
	nR = m.G2
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	dr = nT
	goto es
et:
	nV = m.G0
	gj = nV - 16
	m.G0 = gj
	gk = *(*int32)(unsafe.Add(a, uint32(bW+24)))
	ds = base.B2i32(gk == 0)
	aq = gk
	bX = gj
	goto eu
ev:
	if ds != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	nX = Fn7987(m, aq, ap, bX+12)
	a = m.M
	b = m.StepsLeft
	if nX == 0 {
		goto d
	}
	nY = *(*int32)(unsafe.Add(a, _consts[24]))
	gl = nY
	goto ew
ex:
	gm = nZ
	goto ey
ez:
	n0 = m.G1
	gn = 0
	if base.B2i32(n0 == gn)|base.B2i32(dr == gn) != 0 {
		goto eD
	}
	S = aq
eE:
	n3 = m.G1
	if n3 == 0 {
		goto eF
	}
	dt = ap
eG:
	n5 = m.G1
	if base.B2i32(n5 == 0)|base.B2i32(dr == 1) != 0 {
		goto eH
	}
eI:
	n7 = m.G1
	if n7 == 0 {
		goto d
	}
	gq = dt
	gr = S
	goto eA
eD:
	m.StepsLeft = b - 1
	n1 = Fn7998(m, aq)
	a = m.M
	b = m.StepsLeft
	n2 = m.G1
	if n2 == 1 {
		gs = ap
		gt = aq
		gu = 0
		goto V
	}
	S = n1
	goto eE
eF:
	m.StepsLeft = b - 1
	n4 = Fn7993(m, S, ap)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bW+24))) = S
	if S == 0 {
		goto d
	}
	if S&3 != 0 {
		goto d
	}
	dt = n4
	goto eG
eH:
	m.StepsLeft = b - 1
	Fn4467(m, dq, S)
	a = m.M
	b = m.StepsLeft
	gp = 1
	n6 = m.G1
	if n6 == gp {
		gs = dt
		gt = S
		gu = gp
		goto V
	}
	goto eI
eB:
	m.StepsLeft = b - 1
	n9 = Fn7993(m, gr, gq)
	a = m.M
	b = m.StepsLeft
	goto d
eC:
	m.G0 = bX + 16
	goto U
be:
	bY = du
	goto bf
bg:
	m.StepsLeft = b - 1
	oo = Fn8669(m, d, r, bY, 0)
	a = m.M
	b = m.StepsLeft
	op = m.G1
	if op == 1 {
		h = d
		i = bY
		j = T
		k = y
		l = w
		n = x
		o = f
		p = g
		q = 9
		goto a
	}
	ar = oo
	goto bh
bi:
	bZ = bY
	goto bj
bk:
	if bZ != 0 {
		a1 = ar
		a2 = bZ
		a3 = T
		a4 = y
		a5 = w
		a6 = x
		a7 = f
		a8 = g
		goto h
	}
	os = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	b0 = os
	goto bl
bm:
	if b0 != 0 {
		s = ar
		gY = b0
		gZ = T
		goto bw
	}
	gv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ou = int32(*(*uint8)(unsafe.Add(a, uint32(gv)+1)))
	ac = gv
	aS = base.B2i32(ou&64 == 0)
	goto bn
bo:
	dv = 0
	ox = m.G1
	if ox == 2 {
		goto eJ
	}
	gx = dv
	gy = dv
eK:
	oE = m.G1
	if oE == 2 {
		goto eL
	}
	gz = dv
eM:
	oL = m.G1
	if oL == 0 {
		goto eN
	}
	b1 = gx
	b2 = gy
eO:
	oO = m.G1
	if oO == 0 {
		goto eP
	}
	b3 = b1
eQ:
	oQ = m.G1
	gC = 0
	if base.B2i32(oQ == gC)|base.B2i32(gz == gC) != 0 {
		goto eR
	}
	gD = b3
eS:
	dw = gD
W:
	oT = m.G1
	if oT == 0 {
		goto eT
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	o3 = m.G1
	if o3 == 1 {
		h = ac
		i = aS
		j = T
		k = y
		l = w
		n = x
		o = f
		p = g
		q = 10
		goto a
	}
	I = gF
	goto bp
eJ:
	oy = m.G2
	oz = m.G2
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	*(*int32)(unsafe.Add(a, uint32(oy))) = oA - 8
	oB = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(oB)))
	oC = *(*int32)(unsafe.Add(a, uint32(gw)))
	oD = *(*int32)(unsafe.Add(a, uint32(gw)+4))
	gx = oC
	gy = oD
	goto eK
eU:
	oU = m.G2
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	*(*int32)(unsafe.Add(a, uint32(oV))) = 0
	oW = m.G2
	oX = m.G2
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	*(*int32)(unsafe.Add(a, uint32(oW))) = oY + 4
	oZ = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(oZ)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = b3
	*(*int32)(unsafe.Add(a, uint32(gE)+4)) = b2
	o0 = m.G2
	o1 = m.G2
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)))
	*(*int32)(unsafe.Add(a, uint32(o0))) = o2 + 8
	gF = 0
	goto X
eL:
	oF = m.G2
	oG = m.G2
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	*(*int32)(unsafe.Add(a, uint32(oF))) = oH - 4
	oI = m.G2
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	gz = oK
	goto eM
eN:
	oM = m.G0
	gA = oM - 16
	m.G0 = gA
	oN = *(*int32)(unsafe.Add(a, _consts[47]))
	b1 = oN
	b2 = gA
	goto eO
eP:
	if b1 == 0 {
		goto eV
	}
	oP = *(*int32)(unsafe.Add(a, _consts[48]))
	if oP == 0 {
		dw = b1
		goto W
	}
	gB = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b2)+12)) = gB
	b3 = gB
	goto eQ
eV:
	dw = 18709248
	goto W
eR:
	m.StepsLeft = b - 1
	oR = Fn8865(m, b3)
	a = m.M
	b = m.StepsLeft
	oS = m.G1
	if oS == 1 {
		goto eU
	}
	gD = oR
	goto eS
eT:
	m.G0 = b2 + 16
	gF = dw
	goto X
bq:
	o5 = base.B2i32(I == 0)
	if I == 0 {
		dy = o5
		goto o
	}
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(I+72))))
	if gG != 0 {
		dy = gG
		goto o
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(I+73))))
	if dx != 0 {
		dy = dx
		goto o
	}
	dA = I
	as = dx
	b4 = ac + 16
	goto u
o:
	dz = dy
	goto br
bs:
	m.StepsLeft = b - 1
	o7 = Fn3392(m, ac, I)
	a = m.M
	b = m.StepsLeft
	o8 = m.G1
	if o8 == 1 {
		h = ac
		i = I
		j = dz
		k = y
		l = w
		n = x
		o = f
		p = g
		q = 11
		goto a
	}
	gH = o7
	goto bt
bu:
	aT = *(*int32)(unsafe.Add(a, uint32(b4+24)))
	pa = base.B2i32(aT == 0)
	if aT == 0 {
		a1 = aT
		a2 = pa
		a3 = as
		a4 = y
		a5 = w
		a6 = x
		a7 = f
		a8 = g
		goto h
	}
	gI = c + 32
	dB = 0
	gJ = aT + 20
	pb = int32(*(*uint8)(unsafe.Add(a, uint32(aT+16))))
	if pb&1 == dB {
		goto eW
	}
	dC = gJ
eX:
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	if dD <= 0 {
		b6 = dB
		goto Y
	}
	if 174 < uint32(r) {
		goto eY
	}
	b5 = r
eZ:
	gK = *(*int32)(unsafe.Add(a, uint32(dC+12)))
	gL = 2
	gM = gK + dD<<(uint(gL)%32)
	gN = 1
	gO = dD - gN
	dE = b5 & gO
	gP = *(*int32)(unsafe.Add(a, uint32(gM+dE<<(uint(gL)%32))))
	if b5 != int32(uint32(gP)>>(uint(gN)%32)) {
		goto e0
	}
	gU = dE
e1:
	pd = *(*int32)(unsafe.Add(a, uint32(gK+gU<<2)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = pd
	b6 = 1
Y:
	pe = base.B2i32(b6 == 0)
	if b6 == 0 {
		a1 = pe
		a2 = gI
		a3 = as
		a4 = y
		a5 = w
		a6 = x
		a7 = f
		a8 = g
		goto h
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	gV = base.B2i32(b7 == 0)
	if b7 == 0 {
		a1 = b7
		a2 = gV
		a3 = as
		a4 = y
		a5 = w
		a6 = x
		a7 = f
		a8 = g
		goto h
	}
	gW = b7
	gX = gV
	goto bv
eW:
	pc = *(*int32)(unsafe.Add(a, uint32(gJ)))
	dC = pc
	goto eX
eY:
	b5 = int32(uint32(r) >> 4)
	goto eZ
e0:
	gQ = dE
	gR = gP
	dF = 1
e2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gR&1 == 0 {
		b6 = dB
		goto Y
	}
	gS = 1
	dG = (gQ + dF) & gO
	gT = *(*int32)(unsafe.Add(a, uint32(gM+dG<<2)))
	if b5 != int32(uint32(gT)>>(uint(gS)%32)) {
		gQ = dG
		gR = gT
		dF = dF + gS
		goto e2
	}
	gU = dG
	goto e1
bx:
	aU = *(*int32)(unsafe.Add(a, uint32(s)))
	pg = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if pg == 0 {
		goto e3
	}
e4:
	g0 = aU & 2097152
	if g0 != 0 {
		W = s
		eg = aU
		h4 = g0
		eh = y
		ba = w
		bb = x
		bc = f
		bd = g
		goto cp
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(s+8)))
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(g1))))
	pj = *(*int32)(unsafe.Add(a, uint32(s+16)))
	t = pj
	dH = g1
	b8 = base.B2i32(pi&15 != 11)
	goto by
e3:
	ph = base.B2i32(aU&4194304 == 0)
	if aU&4194304 == 0 {
		ax = s
		cx = aU
		ay = ph
		K = y
		L = w
		N = x
		O = f
		P = g
		goto j
	}
	goto e4
bz:
	if b8 == 0 {
		goto e5
	}
	g3 = b8
e6:
	pm = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	dI = base.B2i32(pm&1 == 0)
	b9 = g3
	goto bA
e5:
	g2 = *(*int32)(unsafe.Add(a, uint32(dH+8)))
	pl = base.B2i32(g2 == 0)
	if g2 == 0 {
		dP = pl
		ad = w
		U = x
		B = t
		goto bT
	}
	g3 = t
	goto e6
bB:
	if dI == 0 {
		goto e7
	}
e8:
	dM = b9
	dN = w
	dO = x
	ck = t + 16
	goto v
e9:
	dJ = g4
	goto bC
e7:
	g4 = *(*int32)(unsafe.Add(a, uint32(t+96)))
	if g4 != 0 {
		goto e9
	}
	goto e8
bD:
	dK = 0
	pp = m.G1
	if pp == 2 {
		goto fa
	}
	g6 = dK
	g7 = dK
fb:
	pw = m.G1
	if pw == 2 {
		goto fc
	}
	g8 = dK
fd:
	pD = m.G1
	if pD == 0 {
		goto fe
	}
	ca = g6
	cb = g7
ff:
	pG = m.G1
	if pG == 0 {
		goto fg
	}
	cc = ca
fh:
	pI = m.G1
	hb = 0
	if base.B2i32(pI == hb)|base.B2i32(g8 == hb) != 0 {
		goto fi
	}
	hc = cc
fj:
	dL = hc
Z:
	pL = m.G1
	if pL == 0 {
		goto fk
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	pV = m.G1
	if pV == 1 {
		h = s
		i = t
		j = dJ
		k = b9
		l = w
		n = x
		o = f
		p = g
		q = 12
		goto a
	}
	J = he
	goto bE
fa:
	pq = m.G2
	pr = m.G2
	ps = *(*int32)(unsafe.Add(a, uint32(pr)))
	*(*int32)(unsafe.Add(a, uint32(pq))) = ps - 8
	pt = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(pt)))
	pu = *(*int32)(unsafe.Add(a, uint32(g5)))
	pv = *(*int32)(unsafe.Add(a, uint32(g5)+4))
	g6 = pu
	g7 = pv
	goto fb
fl:
	pM = m.G2
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	*(*int32)(unsafe.Add(a, uint32(pN))) = 0
	pO = m.G2
	pP = m.G2
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)))
	*(*int32)(unsafe.Add(a, uint32(pO))) = pQ + 4
	pR = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(pR)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = cc
	*(*int32)(unsafe.Add(a, uint32(hd)+4)) = cb
	pS = m.G2
	pT = m.G2
	pU = *(*int32)(unsafe.Add(a, uint32(pT)))
	*(*int32)(unsafe.Add(a, uint32(pS))) = pU + 8
	he = 0
	goto aa
fc:
	px = m.G2
	py = m.G2
	pz = *(*int32)(unsafe.Add(a, uint32(py)))
	*(*int32)(unsafe.Add(a, uint32(px))) = pz - 4
	pA = m.G2
	pB = *(*int32)(unsafe.Add(a, uint32(pA)))
	pC = *(*int32)(unsafe.Add(a, uint32(pB)))
	g8 = pC
	goto fd
fe:
	pE = m.G0
	g9 = pE - 16
	m.G0 = g9
	pF = *(*int32)(unsafe.Add(a, _consts[47]))
	ca = pF
	cb = g9
	goto ff
fg:
	if ca == 0 {
		goto fm
	}
	pH = *(*int32)(unsafe.Add(a, _consts[48]))
	if pH == 0 {
		dL = ca
		goto Z
	}
	ha = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(cb)+12)) = ha
	cc = ha
	goto fh
fm:
	dL = 18709248
	goto Z
fi:
	m.StepsLeft = b - 1
	pJ = Fn8865(m, cc)
	a = m.M
	b = m.StepsLeft
	pK = m.G1
	if pK == 1 {
		goto fl
	}
	hc = pJ
	goto fj
fk:
	m.G0 = cb + 16
	he = dL
	goto aa
bF:
	if J == 0 {
		goto ab
	}
	pX = int32(*(*uint8)(unsafe.Add(a, uint32(J+72))))
	if pX != 0 {
		goto ab
	}
	pY = int32(*(*uint8)(unsafe.Add(a, uint32(J+73))))
	if pY == 0 {
		dM = J
		dN = w
		dO = x
		ck = t + 16
		goto v
	}
ab:
	pZ = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	hf = 0
	at = hf
	cd = base.B2i32(pZ&1 == hf)
	goto bG
bH:
	if cd != 0 {
		au = at
		ch = J
		ci = w
		cj = cd
		goto i
	}
	ce = *(*int32)(unsafe.Add(a, uint32(t+96)))
	p1 = base.B2i32(ce == 0)
	if ce == 0 {
		au = at
		ch = J
		ci = ce
		cj = p1
		goto i
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(J)))
	cf = p2
	aV = ce
	aW = c + 32
	goto bI
bJ:
	m.StepsLeft = b - 1
	p4 = Fn7464(m, aV, cf, aW)
	a = m.M
	b = m.StepsLeft
	p5 = m.G1
	if p5 == 1 {
		h = s
		i = t
		j = at
		k = cf
		l = aV
		n = aW
		o = f
		p = g
		q = 13
		goto a
	}
	cg = p4
	goto bK
bL:
	hg = base.B2i32(cg == 0)
	if cg == 0 {
		au = at
		ch = hg
		ci = aV
		cj = aW
		goto i
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	hh = p7
	hi = hg
	goto bM
bN:
	hl = ch
	hm = au
	goto bQ
bO:
	hk = au
	goto bP
bR:
	ho = ck
	hp = dM
	goto bS
bU:
	hq = 1
	m.StepsLeft = b - 1
	qc = Fn8670(m, s, hq)
	a = m.M
	b = m.StepsLeft
	qd = m.G1
	if qd == hq {
		h = s
		i = t
		j = dP
		k = B
		l = ad
		n = U
		o = f
		p = g
		q = 14
		goto a
	}
	dQ = qc
	goto bV
bW:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = dQ
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = B
	cl = c + 32
	goto bX
bY:
	m.StepsLeft = b - 1
	Fn3393(m, B, 4715, cl)
	a = m.M
	b = m.StepsLeft
	qg = m.G1
	if qg == 1 {
		h = s
		i = t
		j = cl
		k = B
		l = ad
		n = U
		o = f
		p = g
		q = 15
		goto a
	}
	goto bZ
b0:
	aX = cl
	goto b1
b2:
	hr = qh
	goto b3
b4:
	qj = m.G1
	if base.B2i32(qj == 0)|base.B2i32(e == 16) != 0 {
		goto fn
	}
	dR = aX
fo:
	qm = m.G1
	if qm == 0 {
		goto fp
	}
	cm = dR
fq:
	qn = m.G1
	if base.B2i32(qn == 0)|base.B2i32(e == 17) != 0 {
		goto fr
	}
fs:
	ht = cm
	goto b5
fn:
	hs = 1
	m.StepsLeft = b - 1
	qk = Fn8670(m, s, hs)
	a = m.M
	b = m.StepsLeft
	ql = m.G1
	if ql == hs {
		h = s
		i = t
		j = aX
		k = B
		l = ad
		n = U
		o = f
		p = g
		q = 16
		goto a
	}
	dR = qk
	goto fo
fp:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = dR
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = t
	cm = c + 32
	goto fq
fr:
	m.StepsLeft = b - 1
	Fn3393(m, t, 4715, cm)
	a = m.M
	b = m.StepsLeft
	qo = m.G1
	if qo == 1 {
		h = s
		i = t
		j = cm
		k = B
		l = ad
		n = U
		o = f
		p = g
		q = 17
		goto a
	}
	goto fs
b6:
	hu = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = hu
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
	cn = hu
	aY = c + 16
	goto b7
b8:
	m.StepsLeft = b - 1
	Fn3393(m, t, 4716, aY)
	a = m.M
	b = m.StepsLeft
	qr = m.G1
	if qr == 1 {
		h = s
		i = t
		j = cn
		k = aY
		l = ad
		n = U
		o = f
		p = g
		q = 18
		goto a
	}
	goto b9
ca:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ae
	qt = base.B2i32(ae == 0)
	if ae == 0 {
		cq = s
		d9 = qt
		ea = cn
		eb = aY
		ec = ae
		ed = U
		ee = f
		ef = g
		goto w
	}
	hv = 0
	af = ae
	ag = ae + 12
	av = ae + 20
	goto cb
cd:
	aZ = *(*int32)(unsafe.Add(a, uint32(af)))
	if aZ&8192 == 0 {
		goto ft
	}
	hx = base.B2i32(uint32(V) < uint32(int32(uint32(aZ)>>15)&127))
	if uint32(V) < uint32(int32(uint32(aZ)>>15)&127) {
		hB = ag
		hC = hx
		goto ac
	}
	hy = ag
	hz = hx
fu:
	hA = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = hA
	qx = *(*int32)(unsafe.Add(a, uint32(hA)))
	cq = s
	d9 = qx
	ea = ah
	eb = hy
	ec = af
	ed = ag
	ee = hz
	ef = av
	goto w
ac:
	qy = *(*int32)(unsafe.Add(a, uint32(ah+hB)))
	ai = qy
	dT = hC
	goto ce
ft:
	qv = *(*int32)(unsafe.Add(a, uint32(af+12)))
	if qv <= V {
		hy = dS
		hz = aZ
		goto fu
	}
	qw = *(*int32)(unsafe.Add(a, uint32(av)))
	hB = qw
	hC = aZ
	goto ac
cf:
	hD = 1
	m.StepsLeft = b - 1
	qA = Fn8670(m, s, hD)
	a = m.M
	b = m.StepsLeft
	qB = m.G1
	if qB == hD {
		h = s
		i = V
		j = ah
		k = ai
		l = af
		n = ag
		o = dT
		p = av
		q = 19
		goto a
	}
	dU = qA
	goto cg
ch:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = dU
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ai
	a0 = c + 32
	goto ci
cj:
	m.StepsLeft = b - 1
	Fn3393(m, ai, 4715, a0)
	a = m.M
	b = m.StepsLeft
	qE = m.G1
	if qE == 1 {
		h = s
		i = V
		j = ah
		k = ai
		l = af
		n = ag
		o = a0
		p = av
		q = 20
		goto a
	}
	goto ck
cl:
	V = V + 1
	ah = ah + 4
	dS = ai
	hw = a0
	goto cc
cm:
	a9 = *(*int32)(unsafe.Add(a, _consts[46]))
	hE = a9 + 652
	dV = 0
	dW = *(*int32)(unsafe.Add(a, uint32(hE)))
	if dW <= dV {
		d0 = dV
		goto ad
	}
	if 174 < uint32(r) {
		goto fv
	}
	co = r
fw:
	hF = *(*int32)(unsafe.Add(a, uint32(a9+664)))
	hG = 2
	hH = hF + dW<<(uint(hG)%32)
	hI = 1
	hJ = dW - hI
	dX = co & hJ
	hK = *(*int32)(unsafe.Add(a, uint32(hH+dX<<(uint(hG)%32))))
	if co != int32(uint32(hK)>>(uint(hI)%32)) {
		goto fx
	}
	hP = dX
fy:
	qH = *(*int32)(unsafe.Add(a, uint32(hF+hP<<2)))
	*(*int32)(unsafe.Add(a, uint32(c+32))) = qH
	d0 = 1
ad:
	if d0 == 0 {
		goto b
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(hE)))
	if d1 <= 0 {
		goto ae
	}
	if 174 < uint32(r) {
		goto fz
	}
	cp = r
fA:
	hQ = *(*int32)(unsafe.Add(a, uint32(a9+664)))
	hR = 2
	d2 = hQ + d1<<(uint(hR)%32)
	hS = 1
	hT = d1 - hS
	d3 = cp & hT
	d4 = *(*int32)(unsafe.Add(a, uint32(d2+d3<<(uint(hR)%32))))
	if cp != int32(uint32(d4)>>(uint(hS)%32)) {
		goto fB
	}
	d8 = d3
	hX = d4
fC:
	hY = d2 + d8<<2
	if hX&1 == 0 {
		goto fD
	}
fE:
	h0 = a9 + 656
	qJ = *(*int32)(unsafe.Add(a, uint32(h0)))
	h1 = 1
	*(*int32)(unsafe.Add(a, uint32(h0))) = qJ - h1
	*(*int32)(unsafe.Add(a, uint32(hQ+d8<<2))) = 0
	qK = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = qK & h1
ae:
	h2 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	qL = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = qL | 8388608
	goto b
fv:
	co = int32(uint32(r) >> 4)
	goto fw
fx:
	hL = dX
	dY = 1
	hM = hK
fF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if hM&1 == 0 {
		d0 = dV
		goto ad
	}
	hN = 1
	dZ = (hL + dY) & hJ
	hO = *(*int32)(unsafe.Add(a, uint32(hH+dZ<<2)))
	if co != int32(uint32(hO)>>(uint(hN)%32)) {
		hL = dZ
		dY = dY + hN
		hM = hO
		goto fF
	}
	hP = dZ
	goto fy
fz:
	cp = int32(uint32(r) >> 4)
	goto fA
fB:
	d5 = 1
	hU = d3
	hV = d4
fG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if hV&1 == 0 {
		goto ae
	}
	hW = 1
	d6 = (d5 + hU) & hT
	d7 = *(*int32)(unsafe.Add(a, uint32(d2+d6<<2)))
	if cp != int32(uint32(d7)>>(uint(hW)%32)) {
		d5 = d5 + hW
		hU = d6
		hV = d7
		goto fG
	}
	d8 = d6
	hX = d7
	goto fC
fD:
	hZ = a9 + 660
	qI = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = qI - 1
	goto fE
cn:
	qN = *(*int32)(unsafe.Add(a, uint32(cq)))
	h3 = qN
	goto co
cq:
	*(*int32)(unsafe.Add(a, uint32(W))) = eg | 8388608
	cr = *(*int32)(unsafe.Add(a, uint32(W+8)))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	if ei&15 != 11 {
		cs = ei
		ct = eh
		goto af
	}
	be = *(*int32)(unsafe.Add(a, uint32(cr+8)))
	if be == 0 {
		cs = ei
		ct = be
		goto af
	}
	qP = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = qP | 8388608
	qQ = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	cs = qQ
	ct = be
af:
	qR = base.B2i32(cs&16 == 0)
	if cs&16 == 0 {
		ax = W
		cx = qR
		ay = cr
		K = ct
		L = ba
		N = bb
		O = bc
		P = bd
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	qS = *(*int32)(unsafe.Add(a, _consts[46]))
	cu = qS + 668
	cv = c + 32
	cw = ct
	goto cr
cs:
	m.StepsLeft = b - 1
	qU = Fn7477(m, cu, W, 4696, cv)
	a = m.M
	b = m.StepsLeft
	qV = m.G1
	if qV == 1 {
		h = W
		i = cu
		j = cv
		k = cw
		l = ba
		n = bb
		o = bc
		p = bd
		q = 21
		goto a
	}
	h5 = qU
	goto ct
cu:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+32))
	qX = base.B2i32(aw == 0)
	if aw == 0 {
		ax = W
		cx = aw
		ay = qX
		K = cw
		L = ba
		N = bb
		O = bc
		P = bd
		goto j
	}
	qY = *(*int32)(unsafe.Add(a, uint32(aw)))
	h6 = qY | 8388608
	*(*int32)(unsafe.Add(a, uint32(aw))) = h6
	h7 = aw
	h8 = h6
	goto cv
cw:
	q0 = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+2)))
	if q0&32 == 0 {
		goto b
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(ax+4)))
	q1 = int32(*(*uint8)(unsafe.Add(a, uint32(h9)+1)))
	v = h9
	cy = base.B2i32(q1&64 == 0)
	goto cx
cy:
	ej = 0
	q4 = m.G1
	if q4 == 2 {
		goto fH
	}
	ib = ej
	ic = ej
fI:
	rb = m.G1
	if rb == 2 {
		goto fJ
	}
	id = ej
fK:
	ri = m.G1
	if ri == 0 {
		goto fL
	}
	cz = ib
	cA = ic
fM:
	rl = m.G1
	if rl == 0 {
		goto fN
	}
	cB = cz
fO:
	rn = m.G1
	ih = 0
	if base.B2i32(rn == ih)|base.B2i32(id == ih) != 0 {
		goto fP
	}
	ii = cB
fQ:
	ek = ii
ag:
	rq = m.G1
	if rq == 0 {
		goto fR
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	rA = m.G1
	if rA == 1 {
		h = v
		i = cy
		j = ay
		k = K
		l = L
		n = N
		o = O
		p = P
		q = 22
		goto a
	}
	X = ik
	goto cz
fH:
	q5 = m.G2
	q6 = m.G2
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)))
	*(*int32)(unsafe.Add(a, uint32(q5))) = q7 - 8
	q8 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(q8)))
	q9 = *(*int32)(unsafe.Add(a, uint32(ia)))
	ra = *(*int32)(unsafe.Add(a, uint32(ia)+4))
	ib = q9
	ic = ra
	goto fI
fS:
	rr = m.G2
	rs = *(*int32)(unsafe.Add(a, uint32(rr)))
	*(*int32)(unsafe.Add(a, uint32(rs))) = 0
	rt = m.G2
	ru = m.G2
	rv = *(*int32)(unsafe.Add(a, uint32(ru)))
	*(*int32)(unsafe.Add(a, uint32(rt))) = rv + 4
	rw = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(rw)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = cB
	*(*int32)(unsafe.Add(a, uint32(ij)+4)) = cA
	rx = m.G2
	ry = m.G2
	rz = *(*int32)(unsafe.Add(a, uint32(ry)))
	*(*int32)(unsafe.Add(a, uint32(rx))) = rz + 8
	ik = 0
	goto ah
fJ:
	rc = m.G2
	rd = m.G2
	re = *(*int32)(unsafe.Add(a, uint32(rd)))
	*(*int32)(unsafe.Add(a, uint32(rc))) = re - 4
	rf = m.G2
	rg = *(*int32)(unsafe.Add(a, uint32(rf)))
	rh = *(*int32)(unsafe.Add(a, uint32(rg)))
	id = rh
	goto fK
fL:
	rj = m.G0
	ie = rj - 16
	m.G0 = ie
	rk = *(*int32)(unsafe.Add(a, _consts[47]))
	cz = rk
	cA = ie
	goto fM
fN:
	if cz == 0 {
		goto fT
	}
	rm = *(*int32)(unsafe.Add(a, _consts[48]))
	if rm == 0 {
		ek = cz
		goto ag
	}
	ig = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(cA)+12)) = ig
	cB = ig
	goto fO
fT:
	ek = 18709248
	goto ag
fP:
	m.StepsLeft = b - 1
	ro = Fn8865(m, cB)
	a = m.M
	b = m.StepsLeft
	rp = m.G1
	if rp == 1 {
		goto fS
	}
	ii = ro
	goto fQ
fR:
	m.G0 = cA + 16
	ik = ek
	goto ah
cA:
	rC = base.B2i32(X == 0)
	if X == 0 {
		em = rC
		goto p
	}
	il = int32(*(*uint8)(unsafe.Add(a, uint32(X+72))))
	if il != 0 {
		em = il
		goto p
	}
	el = int32(*(*uint8)(unsafe.Add(a, uint32(X+73))))
	if el != 0 {
		em = el
		goto p
	}
	eo = el
	cC = v + 16
	goto x
p:
	en = em
	goto cB
cC:
	m.StepsLeft = b - 1
	rE = Fn3392(m, v, X)
	a = m.M
	b = m.StepsLeft
	rF = m.G1
	if rF == 1 {
		h = v
		i = X
		j = en
		k = K
		l = L
		n = N
		o = O
		p = P
		q = 23
		goto a
	}
	im = rE
	goto cD
cE:
	rH = *(*int32)(unsafe.Add(a, uint32(cC+24)))
	rI = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	az = rH
	cD = base.B2i32(rI&64 == 0)
	goto cF
cG:
	ep = 0
	rL = m.G1
	if rL == 2 {
		goto fU
	}
	io = ep
	ip = ep
fV:
	rS = m.G1
	if rS == 2 {
		goto fW
	}
	iq = ep
fX:
	rZ = m.G1
	if rZ == 0 {
		goto fY
	}
	cE = io
	cF = ip
fZ:
	r2 = m.G1
	if r2 == 0 {
		goto f0
	}
	cG = cE
f1:
	r4 = m.G1
	it = 0
	if base.B2i32(r4 == it)|base.B2i32(iq == it) != 0 {
		goto f2
	}
	iu = cG
f3:
	eq = iu
ai:
	r7 = m.G1
	if r7 == 0 {
		goto f4
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	sh = m.G1
	if sh == 1 {
		h = v
		i = az
		j = cD
		k = K
		l = L
		n = N
		o = O
		p = P
		q = 24
		goto a
	}
	aj = iw
	goto cH
fU:
	rM = m.G2
	rN = m.G2
	rO = *(*int32)(unsafe.Add(a, uint32(rN)))
	*(*int32)(unsafe.Add(a, uint32(rM))) = rO - 8
	rP = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(rP)))
	rQ = *(*int32)(unsafe.Add(a, uint32(in)))
	rR = *(*int32)(unsafe.Add(a, uint32(in)+4))
	io = rQ
	ip = rR
	goto fV
f5:
	r8 = m.G2
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)))
	*(*int32)(unsafe.Add(a, uint32(r9))) = 0
	sa = m.G2
	sb = m.G2
	sc = *(*int32)(unsafe.Add(a, uint32(sb)))
	*(*int32)(unsafe.Add(a, uint32(sa))) = sc + 4
	sd = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(sd)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = cG
	*(*int32)(unsafe.Add(a, uint32(iv)+4)) = cF
	se = m.G2
	sf = m.G2
	sg = *(*int32)(unsafe.Add(a, uint32(sf)))
	*(*int32)(unsafe.Add(a, uint32(se))) = sg + 8
	iw = 0
	goto aj
fW:
	rT = m.G2
	rU = m.G2
	rV = *(*int32)(unsafe.Add(a, uint32(rU)))
	*(*int32)(unsafe.Add(a, uint32(rT))) = rV - 4
	rW = m.G2
	rX = *(*int32)(unsafe.Add(a, uint32(rW)))
	rY = *(*int32)(unsafe.Add(a, uint32(rX)))
	iq = rY
	goto fX
fY:
	r0 = m.G0
	ir = r0 - 16
	m.G0 = ir
	r1 = *(*int32)(unsafe.Add(a, _consts[47]))
	cE = r1
	cF = ir
	goto fZ
f0:
	if cE == 0 {
		goto f6
	}
	r3 = *(*int32)(unsafe.Add(a, _consts[48]))
	if r3 == 0 {
		eq = cE
		goto ai
	}
	is = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(cF)+12)) = is
	cG = is
	goto f1
f6:
	eq = 18709248
	goto ai
f2:
	m.StepsLeft = b - 1
	r5 = Fn8865(m, cG)
	a = m.M
	b = m.StepsLeft
	r6 = m.G1
	if r6 == 1 {
		goto f5
	}
	iu = r5
	goto f3
f4:
	m.G0 = cF + 16
	iw = eq
	goto aj
cI:
	if aj == 0 {
		goto ak
	}
	sj = int32(*(*uint8)(unsafe.Add(a, uint32(aj+72))))
	if sj != 0 {
		goto ak
	}
	sk = int32(*(*uint8)(unsafe.Add(a, uint32(aj+73))))
	if sk == 0 {
		bf = v + 16
		goto y
	}
ak:
	goto cJ
cK:
	m.StepsLeft = b - 1
	sm = Fn3392(m, v, aj)
	a = m.M
	b = m.StepsLeft
	sn = m.G1
	if sn == 1 {
		h = v
		i = az
		j = aj
		k = K
		l = L
		n = N
		o = O
		p = P
		q = 25
		goto a
	}
	ix = sm
	goto cL
cM:
	cH = 0
	sp = m.G1
	if sp == 2 {
		goto f7
	}
	er = v
	cI = bf
	aA = r
	iy = cH
	iz = cH
f8:
	sz = m.G1
	if sz == 2 {
		goto f9
	}
	es = cH
ga:
	sG = m.G1
	if sG == 0 {
		goto gb
	}
	et = cH
	aB = iy
	cJ = iz
gc:
	sI = m.G1
	if sI == 0 {
		goto gd
	}
	iC = et
ge:
	sL = m.G1
	if iC != 0 {
		goto gf
	}
	iD = 1
gg:
	if iD != 0 {
		goto gh
	}
	iG = aA
	iH = aB
gi:
	sU = m.G1
	if sU == 0 {
		goto gj
	}
e:
	sW = m.G1
	if sW == 0 {
		goto gk
	}
al:
	s6 = m.G1
	if s6 == 1 {
		h = v
		i = az
		j = bf
		k = K
		l = L
		n = N
		o = O
		p = P
		q = 26
		goto a
	}
	goto cN
f7:
	sq = m.G2
	sr = m.G2
	ss = *(*int32)(unsafe.Add(a, uint32(sr)))
	*(*int32)(unsafe.Add(a, uint32(sq))) = ss - 20
	st = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(st)))
	su = *(*int32)(unsafe.Add(a, uint32(bg)))
	sv = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	sw = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	sx = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	sy = *(*int32)(unsafe.Add(a, uint32(bg)+16))
	er = su
	cI = sv
	aA = sw
	iy = sx
	iz = sy
	goto f8
am:
	sX = m.G2
	sY = *(*int32)(unsafe.Add(a, uint32(sX)))
	*(*int32)(unsafe.Add(a, uint32(sY))) = iK
	sZ = m.G2
	s0 = m.G2
	s1 = *(*int32)(unsafe.Add(a, uint32(s0)))
	*(*int32)(unsafe.Add(a, uint32(sZ))) = s1 + 4
	s2 = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(s2)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = er
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = cI
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = iI
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = iJ
	*(*int32)(unsafe.Add(a, uint32(bh)+16)) = cJ
	s3 = m.G2
	s4 = m.G2
	s5 = *(*int32)(unsafe.Add(a, uint32(s4)))
	*(*int32)(unsafe.Add(a, uint32(s3))) = s5 + 20
	goto al
f9:
	sA = m.G2
	sB = m.G2
	sC = *(*int32)(unsafe.Add(a, uint32(sB)))
	*(*int32)(unsafe.Add(a, uint32(sA))) = sC - 4
	sD = m.G2
	sE = *(*int32)(unsafe.Add(a, uint32(sD)))
	sF = *(*int32)(unsafe.Add(a, uint32(sE)))
	es = sF
	goto ga
gb:
	sH = m.G0
	iA = sH - 16
	m.G0 = iA
	iB = *(*int32)(unsafe.Add(a, uint32(cI+24)))
	et = base.B2i32(iB == 0)
	aB = iB
	cJ = iA
	goto gc
gd:
	if et != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	sJ = Fn7987(m, aB, aA, cJ+12)
	a = m.M
	b = m.StepsLeft
	if sJ == 0 {
		goto e
	}
	sK = *(*int32)(unsafe.Add(a, _consts[24]))
	iC = sK
	goto ge
gf:
	iD = sL
	goto gg
gh:
	sM = m.G1
	iE = 0
	if base.B2i32(sM == iE)|base.B2i32(es == iE) != 0 {
		goto gl
	}
	Y = aB
gm:
	sP = m.G1
	if sP == 0 {
		goto gn
	}
	eu = aA
gp:
	sR = m.G1
	if base.B2i32(sR == 0)|base.B2i32(es == 1) != 0 {
		goto gq
	}
gr:
	sT = m.G1
	if sT == 0 {
		goto e
	}
	iG = eu
	iH = Y
	goto gi
gl:
	m.StepsLeft = b - 1
	sN = Fn7998(m, aB)
	a = m.M
	b = m.StepsLeft
	sO = m.G1
	if sO == 1 {
		iI = aA
		iJ = aB
		iK = 0
		goto am
	}
	Y = sN
	goto gm
gn:
	m.StepsLeft = b - 1
	sQ = Fn7993(m, Y, aA)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cI+24))) = Y
	if Y == 0 {
		goto e
	}
	if Y&3 != 0 {
		goto e
	}
	eu = sQ
	goto gp
gq:
	m.StepsLeft = b - 1
	Fn4467(m, er, Y)
	a = m.M
	b = m.StepsLeft
	iF = 1
	sS = m.G1
	if sS == iF {
		iI = eu
		iJ = Y
		iK = iF
		goto am
	}
	goto gr
gj:
	m.StepsLeft = b - 1
	sV = Fn7993(m, iH, iG)
	a = m.M
	b = m.StepsLeft
	goto e
gk:
	m.G0 = cJ + 16
	goto al
cO:
	s8 = *(*int32)(unsafe.Add(a, uint32(v+40)))
	if az == s8 {
		goto b
	}
	ev = v + 16
	goto cP
cQ:
	cK = 0
	ta = m.G1
	if ta == 2 {
		goto gs
	}
	ew = v
	cL = ev
	aC = r
	iL = cK
	iM = cK
gt:
	tk = m.G1
	if tk == 2 {
		goto gu
	}
	ex = cK
gv:
	tr = m.G1
	if tr == 0 {
		goto gw
	}
	ey = cK
	aD = iL
	cM = iM
gx:
	tt = m.G1
	if tt == 0 {
		goto gy
	}
	iP = ey
gz:
	tw = m.G1
	if iP != 0 {
		goto gA
	}
	iQ = 1
gB:
	if iQ != 0 {
		goto gC
	}
	iT = aC
	iU = aD
gD:
	tF = m.G1
	if tF == 0 {
		goto gE
	}
f:
	tH = m.G1
	if tH == 0 {
		goto gF
	}
an:
	tR = m.G1
	if tR == 1 {
		h = v
		i = ev
		j = bf
		k = K
		l = L
		n = N
		o = O
		p = P
		q = 27
		goto a
	}
	goto b
gs:
	tb = m.G2
	tc = m.G2
	td = *(*int32)(unsafe.Add(a, uint32(tc)))
	*(*int32)(unsafe.Add(a, uint32(tb))) = td - 20
	te = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(te)))
	tf = *(*int32)(unsafe.Add(a, uint32(bi)))
	tg = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	th = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	ti = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	tj = *(*int32)(unsafe.Add(a, uint32(bi)+16))
	ew = tf
	cL = tg
	aC = th
	iL = ti
	iM = tj
	goto gt
ao:
	tI = m.G2
	tJ = *(*int32)(unsafe.Add(a, uint32(tI)))
	*(*int32)(unsafe.Add(a, uint32(tJ))) = iX
	tK = m.G2
	tL = m.G2
	tM = *(*int32)(unsafe.Add(a, uint32(tL)))
	*(*int32)(unsafe.Add(a, uint32(tK))) = tM + 4
	tN = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(tN)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = ew
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = cL
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = iV
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = iW
	*(*int32)(unsafe.Add(a, uint32(bj)+16)) = cM
	tO = m.G2
	tP = m.G2
	tQ = *(*int32)(unsafe.Add(a, uint32(tP)))
	*(*int32)(unsafe.Add(a, uint32(tO))) = tQ + 20
	goto an
gu:
	tl = m.G2
	tm = m.G2
	tn = *(*int32)(unsafe.Add(a, uint32(tm)))
	*(*int32)(unsafe.Add(a, uint32(tl))) = tn - 4
	to = m.G2
	tp = *(*int32)(unsafe.Add(a, uint32(to)))
	tq = *(*int32)(unsafe.Add(a, uint32(tp)))
	ex = tq
	goto gv
gw:
	ts = m.G0
	iN = ts - 16
	m.G0 = iN
	iO = *(*int32)(unsafe.Add(a, uint32(cL+24)))
	ey = base.B2i32(iO == 0)
	aD = iO
	cM = iN
	goto gx
gy:
	if ey != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	tu = Fn7987(m, aD, aC, cM+12)
	a = m.M
	b = m.StepsLeft
	if tu == 0 {
		goto f
	}
	tv = *(*int32)(unsafe.Add(a, _consts[24]))
	iP = tv
	goto gz
gA:
	iQ = tw
	goto gB
gC:
	tx = m.G1
	iR = 0
	if base.B2i32(tx == iR)|base.B2i32(ex == iR) != 0 {
		goto gG
	}
	Z = aD
gH:
	tA = m.G1
	if tA == 0 {
		goto gI
	}
	ez = aC
gJ:
	tC = m.G1
	if base.B2i32(tC == 0)|base.B2i32(ex == 1) != 0 {
		goto gK
	}
gL:
	tE = m.G1
	if tE == 0 {
		goto f
	}
	iT = ez
	iU = Z
	goto gD
gG:
	m.StepsLeft = b - 1
	ty = Fn7998(m, aD)
	a = m.M
	b = m.StepsLeft
	tz = m.G1
	if tz == 1 {
		iV = aC
		iW = aD
		iX = 0
		goto ao
	}
	Z = ty
	goto gH
gI:
	m.StepsLeft = b - 1
	tB = Fn7993(m, Z, aC)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cL+24))) = Z
	if Z == 0 {
		goto f
	}
	if Z&3 != 0 {
		goto f
	}
	ez = tB
	goto gJ
gK:
	m.StepsLeft = b - 1
	Fn4467(m, ew, Z)
	a = m.M
	b = m.StepsLeft
	iS = 1
	tD = m.G1
	if tD == iS {
		iV = ez
		iW = Z
		iX = iS
		goto ao
	}
	goto gL
gE:
	m.StepsLeft = b - 1
	tG = Fn7993(m, iU, iT)
	a = m.M
	b = m.StepsLeft
	goto f
gF:
	m.G0 = cM + 16
	goto an
cR:
	iY = *(*int32)(unsafe.Add(a, _consts[46]))
	tT = int32(*(*uint8)(unsafe.Add(a, uint32(iY)+uint32(_consts[54]))))
	if tT == 1 {
		goto gM
	}
gN:
	tU = *(*int32)(unsafe.Add(a, _consts[24]))
	if tU != 0 {
		goto k
	}
	cN = *(*int32)(unsafe.Add(a, _consts[46]))
	tV = *(*int32)(unsafe.Add(a, uint32(cN+184)))
	tW = *(*int32)(unsafe.Add(a, uint32(cN+44)))
	if tV == tW {
	}
	eA = cN + 48
	tX = *(*int32)(unsafe.Add(a, uint32(eA)))
	iZ = tX - 1
	*(*int32)(unsafe.Add(a, uint32(eA))) = iZ
	*(*int32)(unsafe.Add(a, uint32(c+28))) = iZ
	tY = *(*int32)(unsafe.Add(a, uint32(eA)))
	if tY == 0 {
		goto gO
	}
gP:
	goto k
gM:
	base.MemoryFill(m, iY+744, int32(0), int32(4093))
	goto gN
gO:
	*(*int32)(unsafe.Add(a, uint32(cN+44))) = 0
	goto gP
cS:
	m.G0 = c + 48
	goto cT
}
func Fn9242(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, gd, ge, gf, gg, gh, N, gi, gj, gk, gl, gm, gn, gp, gq, gr int32
	var gs, gt, gu, gv, gw, gx, gy, gz, gA, g, d, F, eh, ei, aG, ej int32
	var aY, aZ, aH, aI, aJ, aK, aL, aM, bk, aN, aO, gB, gC, gD, gE, gF int32
	var gG, gH, h, gI, gJ, ek, el, bl, ah, c, gK, em, cz, i, gL, en int32
	var gM, gN, e, gO, bm, eo, cA, ep, eq, er, es, f, et, j, k, eu int32
	var ev, aP, T, aQ, ab, aR, G, J, gP, ew, ex, gQ, gR, aS, H, gS int32
	var cB, aT, cC, aU, gT, gU, ey, ez, eA, cD, bn, cE, gV, eB, bo, cF int32
	var bp, bq, gW, br, cG, eC, gX, bs, gY, gZ, a0, cH, g0, eD, bt, cI int32
	var bu, bv, g1, bw, cJ, eE, g2, a1, a2, g3, g4, g5, eF, g6, g7, bx int32
	var cK, eG, eH, by, a3, cL, g8, eI, bz, cM, bA, bB, g9, bC, cN, eJ int32
	var ha, bD, hb, hc, a4, cO, hd, eK, bE, cP, bF, bG, he, bH, cQ, eL int32
	var hf, bI, hg, hh, hi, eM, hj, hk, cR, eN, hl, hm, eO, hn, ho, a5 int32
	var V, W, X, a6, ac, hp, eP, hq, hr, hs, ht, eQ, ax, ai, hu, hv int32
	var hw, hx, hy, hz, hA, eR, hB, hC, bJ, hD, eS, bK, hE, hF, hG, eT int32
	var hH, hI, eU, eV, a7, eW, eX, eY, hJ, bL, a8, cS, hK, eZ, bM, cT int32
	var bN, bO, hL, bP, cU, e0, hM, bQ, hN, hO, a9, cV, hP, e1, bR, cW int32
	var bS, bT, hQ, bU, cX, e2, hR, bV, hS, hT, hU, e3, hV, hW, cY, e4 int32
	var hX, hY, e5, hZ, h0, ba, Y, Z, aa, bb, ad, h1, h2, h3, h4, h5 int32
	var e6, ay, aj, h6, h7, h8, h9, ia, ib, ic, e7, id, ie, bW, ig, e8 int32
	var bX, ih, ii, ij, e9, ik, il, fa, fb, cZ, fc, fd, fe, ff, im, fg int32
	var az, bY, bZ, b0, aA, at, aB, aC, aD, in, c0, bc, io, c1, c2, c3 int32
	var c4, c5, bd, c6, c7, c8, c9, da, ip, iq, ir, b1, b2, is, it, db int32
	var dc, dd, b3, de, df, dg, dh, di, dj, dk, iu, fh, dl, b4, b5, b6 int32
	var b7, b8, b9, ca, au, cb, iv, iw, ix, iy, cc, cd, iz, iA, iB, fi int32
	var fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, iC, ft, fu, L, ak, fv int32
	var af, ag, fw, fx, O, al, R, K, iD, fy, iE, iF, I, be, bf, iG int32
	var iH, iI, iJ, iK, fz, iL, U, aE, iM, iN, iO, iP, iQ, iR, iS, iT int32
	var iU, ce, iV, fA, iW, iX, fB, iY, iZ, i0, bg, am, av, S, aw, i1 int32
	var i2, i3, i4, i5, i6, aV, i7, i8, i9, ja, jb, jc, jd, je, fC, fD int32
	var fE, an, dm, dn, ae, ao, do, dp, dq, jf, jg, jh, fF, fG, ji, jj int32
	var jk, jl, jm, bh, ap, aq, ar, as, jn, jo, jp, jq, jr, js, aF, jt int32
	var ju, jv, jw, jx, jy, jz, fH, dr, ds, fI, jA, dt, du, dv, dw, dx int32
	var dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, jB, fJ int32
	var jC, jD, jE, jF, jG, jH, jI, fK, jJ, jK, jL, jM, jN, jO, jP, fL int32
	var jQ, jR, aW, dM, jS, fM, jT, jU, jV, jW, jX, jY, jZ, j0, fN, j1 int32
	var j2, j3, j4, j5, j6, j7, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW int32
	var dX, dY, dZ, d0, d1, d2, d3, d4, d5, j8, fO, j9, ka, kb, kc, kd int32
	var ke, kf, fP, kg, kh, ki, kj, kk, kl, km, fQ, kn, ko, d6, kp, fR int32
	var fS, kq, kr, ks, kt, ku, kv, kw, kx, fT, ky, kz, kA, kB, kC, kD int32
	var kE, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct int32
	var cu, cv, cw, cx, kF, fU, kG, kH, kI, kJ, kK, kL, kM, fV, kN, kO int32
	var kP, kQ, kR, kS, kT, fW, kU, kV, aX, d7, kW, fX, kX, kY, kZ, k0 int32
	var k1, k2, k3, k4, fY, k5, k6, k7, k8, k9, la, lb, d8, d9, ea, fZ int32
	var f0, eb, f1, ec, f2, cy, f3, ed, f4, f5, f6, f7, f8, f9, ga, lc int32
	var gb, ld, ee, ef, eg, le, gc, bi, bj, lf, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, lg, lh, li int32
	var lj, lk, ll, P, lm, ln, lo int32
	var lp, lq, lr int64
	_, _, _, _, _, _, _, _, _ = gW, g1, g9, he, hL, hQ, jT, kq, kX
	Q = 0
	gd = m.G1
	if gd == 2 {
		goto h
	}
	g = l0
	d = l1
	F = l2
	eh = Q
	ei = Q
	aG = Q
	ej = Q
	aY = Q
	aZ = Q
	aH = Q
	aI = Q
	aJ = Q
	aK = Q
	aL = Q
	aM = Q
	bk = Q
	aN = Q
	aO = Q
i:
	gB = m.G1
	if gB == 2 {
		goto j
	}
	h = Q
k:
	gI = m.G1
	if gI == 0 {
		goto l
	}
	bl = eh
	ah = ei
	c = ej
m:
	gK = m.G1
	if gK == 0 {
		goto n
	}
	cz = bl
	i = bk
o:
	gL = m.G1
	en = 0
	if base.B2i32(gL == en)|base.B2i32(h == en) != 0 {
		goto p
	}
	e = aZ
q:
	gO = m.G1
	if gO == 0 {
		goto r
	}
	ep = cz
	eq = aY
	er = aI
	es = aK
	f = aL
	et = aM
	j = aN
	k = aO
s:
	eu = ep
	ev = ah
	aP = aG
	T = eq
	aQ = aH
	ab = er
	aR = aJ
	G = es
	J = et
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gP = m.G1
	if gP == 0 {
		goto u
	}
	aS = eu
	H = ev
v:
	gS = m.G1
	if gS == 0 {
		goto w
	}
	a5 = aS
	V = aP
	W = T
	X = aQ
	a6 = ab
	ac = aR
x:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(h == 1) != 0 {
		goto y
	}
z:
	hr = m.G1
	if base.B2i32(hr == 0)|base.B2i32(h == 2) != 0 {
		goto A
	}
B:
	ht = m.G1
	if ht == 0 {
		goto C
	}
	ax = a5
	ai = a6
D:
	hu = m.G1
	if base.B2i32(hu == 0)|base.B2i32(h == 3) != 0 {
		goto E
	}
F:
	hw = m.G1
	if base.B2i32(hw == 0)|base.B2i32(h == 4) != 0 {
		goto G
	}
H:
	hy = m.G1
	if base.B2i32(hy == 0)|base.B2i32(h == 5) != 0 {
		goto I
	}
J:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(h == 6) != 0 {
		goto K
	}
	bJ = ax
L:
	hD = m.G1
	if hD == 0 {
		goto M
	}
	bK = bJ
N:
	hE = m.G1
	if base.B2i32(hE == 0)|base.B2i32(h == 7) != 0 {
		goto O
	}
P:
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(h == 8) != 0 {
		goto Q
	}
R:
	hI = m.G1
	if hI == 0 {
		goto S
	}
	eU = bK
	eV = V
	a7 = W
	eW = X
	eX = ai
	eY = ac
T:
	hJ = m.G1
	if hJ == 0 {
		goto U
	}
	ba = eU
	Y = eV
	Z = a7
	aa = eW
	bb = eX
	ad = eY
V:
	h1 = m.G1
	if base.B2i32(h1 == 0)|base.B2i32(h == 9) != 0 {
		goto W
	}
X:
	h3 = m.G1
	if base.B2i32(h3 == 0)|base.B2i32(h == 10) != 0 {
		goto Y
	}
Z:
	h5 = m.G1
	if h5 == 0 {
		goto aa
	}
	ay = ba
	aj = bb
ab:
	h6 = m.G1
	if base.B2i32(h6 == 0)|base.B2i32(h == 11) != 0 {
		goto ac
	}
ad:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(h == 12) != 0 {
		goto ae
	}
af:
	ia = m.G1
	if base.B2i32(ia == 0)|base.B2i32(h == 13) != 0 {
		goto ag
	}
ah:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(h == 14) != 0 {
		goto ai
	}
	bW = ay
aj:
	ig = m.G1
	if ig == 0 {
		goto ak
	}
	bX = bW
al:
	ih = m.G1
	if base.B2i32(ih == 0)|base.B2i32(h == 15) != 0 {
		goto am
	}
an:
	ij = m.G1
	if base.B2i32(ij == 0)|base.B2i32(h == 16) != 0 {
		goto ao
	}
ap:
	il = m.G1
	if il == 0 {
		goto aq
	}
	fa = bX
	fb = Y
	cZ = Z
	fc = aa
	fd = aj
	fe = ad
ar:
	if G != 0 {
		goto as
	}
	ff = cZ
at:
	im = m.G1
	if im != 0 {
		goto au
	}
	fg = ff
av:
	az = fa
	bY = H
	bZ = fb
	b0 = cZ
	aA = fc
	at = fd
	aB = fe
	aC = fg
	aD = J
c:
	in = m.G1
	if in == 0 {
		goto aw
	}
	bc = b0
ax:
	io = m.G1
	if io == 0 {
		goto ay
	}
	c3 = az
	c4 = bY
	c5 = bZ
	bd = bc
	c6 = aA
	c7 = at
	c8 = aB
	c9 = aC
	da = aD
az:
	ip = m.G1
	if ip == 0 {
		goto aA
	}
	b1 = g
	b2 = F
aB:
	is = m.G1
	if base.B2i32(is == 0)|base.B2i32(h == 17) != 0 {
		goto aC
	}
aD:
	db = b1
	dc = b2
	dd = c3
	b3 = c4
	de = c5
	df = bd
	dg = c6
	dh = c7
	di = c8
	dj = c9
	dk = da
d:
	iu = m.G1
	if iu == 0 {
		goto aE
	}
	fh = db
	dl = dc
	b4 = dd
	b5 = b3
	b6 = de
	b7 = df
	b8 = dg
	b9 = dh
	ca = di
	au = dj
	cb = dk
aF:
	iv = m.G1
	if iv == 0 {
		goto aG
	}
	cc = fh
	cd = dl
aH:
	iz = m.G1
	if base.B2i32(iz == 0)|base.B2i32(h == 18) != 0 {
		goto aI
	}
aJ:
	iB = m.G1
	if iB == 0 {
		goto aK
	}
	fi = cc
	fj = cd
	fk = b4
	fl = b5
	fm = b6
	fn = b7
	fo = b8
	fp = b9
	fq = ca
	fr = au
	fs = cb
aL:
	iC = m.G1
	if iC == 0 {
		goto aM
	}
	ft = fl
	fu = fm
aN:
	L = fi
	ak = fj
	fv = fk
	af = ft
	ag = fu
	fw = fn
	fx = fo
	O = fp
	al = fq
	R = fr
	K = fs
aO:
	iD = m.G1
	if iD == 0 {
		goto aP
	}
	I = fv
	be = fw
	bf = fx
aQ:
	iG = m.G1
	if base.B2i32(iG == 0)|base.B2i32(h == 19) != 0 {
		goto aR
	}
aS:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(h == 20) != 0 {
		goto aT
	}
aU:
	iK = m.G1
	if iK == 0 {
		goto aV
	}
	U = be
	aE = bf
aW:
	iM = m.G1
	if base.B2i32(iM == 0)|base.B2i32(h == 21) != 0 {
		goto aX
	}
aY:
	iO = m.G1
	if base.B2i32(iO == 0)|base.B2i32(h == 22) != 0 {
		goto aZ
	}
a0:
	iQ = m.G1
	if base.B2i32(iQ == 0)|base.B2i32(h == 23) != 0 {
		goto a1
	}
a2:
	iS = m.G1
	if base.B2i32(iS == 0)|base.B2i32(h == 24) != 0 {
		goto a3
	}
	ce = aE
a4:
	iV = m.G1
	if iV == 0 {
		goto a5
	}
	bg = ak
	am = af
	av = ag
	S = ce
	aw = al
a6:
	i1 = m.G1
	if base.B2i32(i1 == 0)|base.B2i32(h == 25) != 0 {
		goto a7
	}
a8:
	i3 = m.G1
	if base.B2i32(i3 == 0)|base.B2i32(h == 26) != 0 {
		goto a9
	}
ba:
	i5 = m.G1
	if i5 == 0 {
		goto bb
	}
	aV = bg
bc:
	i7 = m.G1
	if base.B2i32(i7 == 0)|base.B2i32(h == 27) != 0 {
		goto bd
	}
be:
	i9 = m.G1
	if base.B2i32(i9 == 0)|base.B2i32(h == 28) != 0 {
		goto bf
	}
bg:
	jb = m.G1
	if base.B2i32(jb == 0)|base.B2i32(h == 29) != 0 {
		goto bh
	}
bi:
	jd = m.G1
	if jd == 0 {
		goto bj
	}
	fC = aV
	fD = am
	fE = av
	an = R
bk:
	dm = L
	dn = fC
	ae = fD
	ao = fE
	do = U
	dp = O
	dq = aw
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jf = m.G1
	if base.B2i32(jf == 0)|base.B2i32(h == 30) != 0 {
		goto bm
	}
bn:
	jh = m.G1
	if jh == 0 {
		goto bo
	}
	bh = dm
	ap = dn
	aq = do
	ar = dp
	as = dq
bp:
	jn = m.G1
	if base.B2i32(jn == 0)|base.B2i32(h == 31) != 0 {
		goto bq
	}
br:
	jp = m.G1
	if base.B2i32(jp == 0)|base.B2i32(h == 32) != 0 {
		goto bs
	}
bt:
	jr = m.G1
	if jr == 0 {
		goto bu
	}
	aF = bh
bv:
	jt = m.G1
	if base.B2i32(jt == 0)|base.B2i32(h == 33) != 0 {
		goto bw
	}
bx:
	jv = m.G1
	if base.B2i32(jv == 0)|base.B2i32(h == 34) != 0 {
		goto by
	}
bz:
	jx = m.G1
	if base.B2i32(jx == 0)|base.B2i32(h == 35) != 0 {
		goto bA
	}
bB:
	jz = m.G1
	if jz == 0 {
		goto bC
	}
	ds = ae
	fI = ao
bD:
	jA = m.G1
	if jA == 0 {
		ee = ds
		ef = c
		eg = e
		goto e
	}
	dt = aF
	du = d
	dv = ap
	dw = I
	dx = h
	dy = ds
	dz = fI
	dA = c
	dB = aq
	dC = e
	dD = S
	dE = ar
	dF = as
	dG = an
	dH = f
	dI = K
	dJ = i
	dK = j
	dL = k
bE:
	jB = m.G1
	if base.B2i32(jB == 0)|base.B2i32(dx == 36) != 0 {
		goto bF
	}
bG:
	j7 = m.G1
	if j7 == 0 {
		goto bH
	}
	dN = dt
	dO = du
	dP = dv
	dQ = dw
	dR = dx
	dS = dy
	dT = dz
	dU = dA
	dV = dB
	dW = dC
	dX = dD
	dY = dE
	dZ = dF
	d0 = dG
	d1 = dH
	d2 = dI
	d3 = dJ
	d4 = dK
	d5 = dL
bI:
	j8 = m.G1
	if base.B2i32(j8 == 0)|base.B2i32(dR == 37) != 0 {
		goto bJ
	}
bK:
	kE = m.G1
	if kE == 0 {
		goto bL
	}
	cf = dN
	cg = dO
	ch = dP
	ci = dQ
	cj = dR
	ck = dS
	cl = dT
	cm = dU
	cn = dV
	co = dW
	cp = dX
	cq = dY
	cr = dZ
	cs = d0
	ct = d1
	cu = d2
	cv = d3
	cw = d4
	cx = d5
f:
	kF = m.G1
	if base.B2i32(kF == 0)|base.B2i32(cj == 38) != 0 {
		goto bM
	}
bN:
	lb = m.G1
	if lb == 0 {
		goto bO
	}
	d8 = cf
	d9 = cg
	ea = ch
	fZ = ci
	f0 = cj
	eb = ck
	f1 = cl
	ec = cm
	f2 = cn
	cy = co
	f3 = cp
	ed = cq
	f4 = cr
	f5 = cs
	f6 = ct
	f7 = cu
	f8 = cv
	f9 = cw
	ga = cx
bP:
	lc = m.G1
	if base.B2i32(lc == 0)|base.B2i32(f0 == 39) != 0 {
		goto bQ
	}
bR:
	ee = eb
	ef = ec
	eg = cy
e:
	le = m.G1
	if le == 0 {
		goto bS
	}
	gc = ee
bT:
	bi = gc
	bj = ef
b:
	lf = m.G1
	if lf == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg - 72
	gh = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(gh)))
	gi = *(*int32)(unsafe.Add(a, uint32(N)))
	gj = *(*int32)(unsafe.Add(a, uint32(N)+8))
	gk = *(*int32)(unsafe.Add(a, uint32(N)+12))
	gl = *(*int32)(unsafe.Add(a, uint32(N)+16))
	gm = *(*int32)(unsafe.Add(a, uint32(N)+20))
	gn = *(*int32)(unsafe.Add(a, uint32(N)+24))
	gp = *(*int32)(unsafe.Add(a, uint32(N)+28))
	gq = *(*int32)(unsafe.Add(a, uint32(N)+32))
	gr = *(*int32)(unsafe.Add(a, uint32(N)+36))
	gs = *(*int32)(unsafe.Add(a, uint32(N)+40))
	gt = *(*int32)(unsafe.Add(a, uint32(N)+44))
	gu = *(*int32)(unsafe.Add(a, uint32(N)+48))
	gv = *(*int32)(unsafe.Add(a, uint32(N)+52))
	gw = *(*int32)(unsafe.Add(a, uint32(N)+56))
	gx = *(*int32)(unsafe.Add(a, uint32(N)+60))
	gy = *(*int32)(unsafe.Add(a, uint32(N)+64))
	gz = *(*int32)(unsafe.Add(a, uint32(N)+68))
	gA = *(*int32)(unsafe.Add(a, uint32(N)+4))
	g = gi
	d = gA
	F = gj
	eh = gk
	ei = gl
	aG = gm
	ej = gn
	aY = gp
	aZ = gq
	aH = gr
	aI = gs
	aJ = gt
	aK = gu
	aL = gw
	aM = gx
	bk = gv
	aN = gy
	aO = gz
	goto i
a:
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lh))) = E
	li = m.G2
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(li))) = lk + 4
	ll = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(P))) = l
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(P)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(P)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(P)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(P)+40)) = w
	*(*int32)(unsafe.Add(a, uint32(P)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(P)+48)) = y
	*(*int32)(unsafe.Add(a, uint32(P)+52)) = B
	*(*int32)(unsafe.Add(a, uint32(P)+56)) = z
	*(*int32)(unsafe.Add(a, uint32(P)+60)) = A
	*(*int32)(unsafe.Add(a, uint32(P)+64)) = C
	*(*int32)(unsafe.Add(a, uint32(P)+68)) = D
	lm = m.G2
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(lm))) = lo + 72
	m.StepsLeft = b
	return 0
j:
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE - 4
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	h = gH
	goto k
l:
	gJ = m.G0
	ek = gJ - 32
	m.G0 = ek
	el = *(*int32)(unsafe.Add(a, uint32(g+276)))
	bl = base.B2i32(el == 0)
	ah = el
	c = ek
	goto m
n:
	if bl != 0 {
		dt = g
		du = d
		dv = F
		dw = bl
		dx = h
		dy = ah
		dz = aG
		dA = c
		dB = aY
		dC = aZ
		dD = aH
		dE = aI
		dF = aJ
		dG = aK
		dH = aL
		dI = aM
		dJ = bk
		dK = aN
		dL = aO
		goto bE
	}
	em = base.B2i32(268435456 <= uint32(ah))
	if 268435456 <= uint32(ah) {
		dN = g
		dO = d
		dP = F
		dQ = em
		dR = h
		dS = ah
		dT = aG
		dU = c
		dV = aY
		dW = aZ
		dX = aH
		dY = aI
		dZ = aJ
		d0 = aK
		d1 = aL
		d2 = aM
		d3 = bk
		d4 = aN
		d5 = aO
		goto bI
	}
	cz = em
	i = ah << 4
	goto o
p:
	m.StepsLeft = b - 1
	gM = Fn4592(m, i)
	a = m.M
	b = m.StepsLeft
	gN = m.G1
	if gN == 1 {
		l = g
		n = d
		o = F
		p = cz
		q = ah
		r = aG
		s = c
		t = aY
		u = aZ
		v = aH
		w = aI
		x = aJ
		y = aK
		z = aL
		A = aM
		B = i
		C = aN
		D = aO
		E = 0
		goto a
	}
	e = gM
	goto q
r:
	bm = *(*int32)(unsafe.Add(a, uint32(g+280)))
	eo = base.B2i32(bm == 0)
	if bm == 0 {
		cf = g
		cg = d
		ch = F
		ci = eo
		cj = h
		ck = ah
		cl = aG
		cm = c
		cn = bm
		co = e
		cp = aH
		cq = aI
		cr = aJ
		cs = aK
		ct = aL
		cu = aM
		cv = i
		cw = aN
		cx = aO
		goto f
	}
	cA = 0
	ep = eo
	eq = bm
	er = cA
	es = cA
	f = g + 380
	et = cA
	j = e - 16
	k = g + 388
	goto s
u:
	ew = c + 8
	lp = *(*int64)(unsafe.Add(a, uint32(T+4)))
	*(*int64)(unsafe.Add(a, uint32(ew))) = lp
	ex = 12
	gQ = *(*int32)(unsafe.Add(a, uint32(T+ex)))
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(gQ*ex)+uint32(_consts[55]))))
	aS = ew
	H = gR
	goto v
w:
	switch H {
	case 0:
		goto bV
	case 1:
	case 2:
		c3 = aS
		c4 = H
		c5 = aP
		bd = T
		c6 = aQ
		c7 = ab
		c8 = aR
		c9 = G
		da = J
		goto az
	case 3:
		eU = aS
		eV = aP
		a7 = T
		eW = aQ
		eX = ab
		eY = aR
		goto T
	case 4:
		fa = aS
		fb = aP
		cZ = T
		fc = aQ
		fd = ab
		fe = aR
		goto ar
	default:
		az = aS
		bY = H
		bZ = aP
		b0 = T
		aA = aQ
		at = ab
		aB = aR
		aC = G
		aD = J
		goto c
	}
	by = c + 24
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cL = 0
	g8 = *(*int32)(unsafe.Add(a, uint32(f)))
	eI = *(*int32)(unsafe.Add(a, uint32(f+8)))
	bz = cL
	cM = g8 - 1
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = int32(uint32(cM-bz)>>1) + bz
	bB = *(*int32)(unsafe.Add(a, uint32(eI+bA<<2)))
	if a3 == bB {
		goto bX
	}
	g9 = base.B2i32(uint32(bB) < uint32(a3))
	if uint32(bB) < uint32(a3) {
		goto bY
	}
	bC = bz
bZ:
	if uint32(bB) < uint32(a3) {
		goto b0
	}
	cN = bA - 1
b1:
	if uint32(bC) <= uint32(cN) {
		bz = bC
		cM = cN
		goto bW
	}
	eJ = bC - 1
	*(*int32)(unsafe.Add(a, uint32(by))) = eJ + cL
	ha = *(*int32)(unsafe.Add(a, uint32(eI+eJ<<2)))
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = a3 - ha
b2:
	bD = c + 16
	hb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a4 = hb + hc
	cO = 0
	hd = *(*int32)(unsafe.Add(a, uint32(f)))
	eK = *(*int32)(unsafe.Add(a, uint32(f+8)))
	bE = cO
	cP = hd - 1
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = int32(uint32(cP-bE)>>1) + bE
	bG = *(*int32)(unsafe.Add(a, uint32(eK+bF<<2)))
	if a4 == bG {
		goto b4
	}
	he = base.B2i32(uint32(bG) < uint32(a4))
	if uint32(bG) < uint32(a4) {
		goto b5
	}
	bH = bE
b6:
	if uint32(bG) < uint32(a4) {
		goto b7
	}
	cQ = bF - 1
b8:
	if uint32(bH) <= uint32(cQ) {
		bE = bH
		cP = cQ
		goto b3
	}
	eL = bH - 1
	*(*int32)(unsafe.Add(a, uint32(bD))) = eL + cO
	hf = *(*int32)(unsafe.Add(a, uint32(eK+eL<<2)))
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = a4 - hf
b9:
	bI = *(*int32)(unsafe.Add(a, uint32(c)+24))
	hg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if bI == hg {
		goto ca
	}
	hi = *(*int32)(unsafe.Add(a, uint32(g+388)))
	eM = hi + bI<<2
	hj = *(*int32)(unsafe.Add(a, uint32(eM+4)))
	hk = *(*int32)(unsafe.Add(a, uint32(eM)))
	cR = hj + (hk ^ -1)
cb:
	eN = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = eN
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cR + base.B2i32(cR == eN)
	hl = *(*int32)(unsafe.Add(a, uint32(T+20)))
	hm = *(*int32)(unsafe.Add(a, uint32(T+16)))
	eO = g + 356
	hn = *(*int32)(unsafe.Add(a, uint32(eO)))
	ho = *(*int32)(unsafe.Add(a, uint32(g+360)))
	a5 = bI
	V = hl
	W = hm
	X = ho
	a6 = hn
	ac = eO
	goto x
bV:
	cB = 0
	aT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ab == cB {
		cD = cB
		goto g
	}
	cC = ab
	aU = j + ab<<4
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gT = *(*int32)(unsafe.Add(a, uint32(aU)))
	gU = *(*int32)(unsafe.Add(a, uint32(gT+4)))
	if uint32(gU) < uint32(aT) {
		goto cd
	}
	ey = 16
	ez = aU + ey
	lq = *(*int64)(unsafe.Add(a, uint32(aU)+8))
	*(*int64)(unsafe.Add(a, uint32(ez)+8)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(aU)))
	*(*int64)(unsafe.Add(a, uint32(ez))) = lr
	eA = cC - 1
	if eA != 0 {
		cC = eA
		aU = aU - ey
		goto cc
	}
	cD = cB
g:
	bn = c + 24
	cE = 0
	gV = *(*int32)(unsafe.Add(a, uint32(f)))
	eB = *(*int32)(unsafe.Add(a, uint32(f+8)))
	bo = cE
	cF = gV - 1
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = int32(uint32(cF-bo)>>1) + bo
	bq = *(*int32)(unsafe.Add(a, uint32(eB+bp<<2)))
	if aT == bq {
		goto cf
	}
	gW = base.B2i32(uint32(bq) < uint32(aT))
	if uint32(bq) < uint32(aT) {
		goto cg
	}
	br = bo
ch:
	if uint32(bq) < uint32(aT) {
		goto ci
	}
	cG = bp - 1
cj:
	if uint32(br) <= uint32(cG) {
		bo = br
		cF = cG
		goto ce
	}
	eC = br - 1
	*(*int32)(unsafe.Add(a, uint32(bn))) = eC + cE
	gX = *(*int32)(unsafe.Add(a, uint32(eB+eC<<2)))
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = aT - gX
ck:
	bs = c + 16
	gY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a0 = gY + gZ
	cH = 0
	g0 = *(*int32)(unsafe.Add(a, uint32(f)))
	eD = *(*int32)(unsafe.Add(a, uint32(f+8)))
	bt = cH
	cI = g0 - 1
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = int32(uint32(cI-bt)>>1) + bt
	bv = *(*int32)(unsafe.Add(a, uint32(eD+bu<<2)))
	if a0 == bv {
		goto cm
	}
	g1 = base.B2i32(uint32(bv) < uint32(a0))
	if uint32(bv) < uint32(a0) {
		goto cn
	}
	bw = bt
co:
	if uint32(bv) < uint32(a0) {
		goto cp
	}
	cJ = bu - 1
cq:
	if uint32(bw) <= uint32(cJ) {
		bt = bw
		cI = cJ
		goto cl
	}
	eE = bw - 1
	*(*int32)(unsafe.Add(a, uint32(bs))) = eE + cH
	g2 = *(*int32)(unsafe.Add(a, uint32(eD+eE<<2)))
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = a0 - g2
cr:
	a1 = e + cD<<4
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	g3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if a2 == g3 {
		goto cs
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(k)))
	eF = g5 + a2<<2
	g6 = *(*int32)(unsafe.Add(a, uint32(eF+4)))
	g7 = *(*int32)(unsafe.Add(a, uint32(eF)))
	bx = g6 + (g7 ^ -1)
ct:
	cK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = cK
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(a1))) = T
	eG = base.B2i32(bx == cK) + bx
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = eG
	if ab != 0 {
		goto cu
	}
	eH = a2
cv:
	az = a2
	bY = a1
	bZ = bx
	b0 = T
	aA = eG
	at = ab + 1
	aB = cK
	aC = G
	aD = eH
	goto c
cd:
	cD = cC
	goto g
cf:
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(bn))) = cE + bp
	goto ck
cg:
	br = bp + 1
	goto ch
ci:
	cG = cF
	goto cj
cm:
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(bs))) = cH + bu
	goto cr
cn:
	bw = bu + 1
	goto co
cp:
	cJ = cI
	goto cq
cs:
	g4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bx = g4
	goto ct
cu:
	eH = J
	goto cv
bX:
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(by))) = cL + bA
	goto b2
bY:
	bC = bA + 1
	goto bZ
b0:
	cN = cM
	goto b1
b4:
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(bD))) = cO + bF
	goto b9
b5:
	bH = bF + 1
	goto b6
b7:
	cQ = cP
	goto b8
ca:
	hh = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cR = hh
	goto cb
y:
	m.StepsLeft = b - 1
	Fn9192(m, d, a6, X)
	a = m.M
	b = m.StepsLeft
	eP = 1
	hq = m.G1
	if hq == eP {
		l = g
		n = d
		o = F
		p = a5
		q = H
		r = V
		s = c
		t = W
		u = e
		v = X
		w = a6
		x = ac
		y = G
		z = f
		A = J
		B = i
		C = j
		D = k
		E = eP
		goto a
	}
	goto z
A:
	m.StepsLeft = b - 1
	Fn9198(m, d, 58)
	a = m.M
	b = m.StepsLeft
	hs = m.G1
	if hs == 1 {
		l = g
		n = d
		o = F
		p = a5
		q = H
		r = V
		s = c
		t = W
		u = e
		v = X
		w = a6
		x = ac
		y = G
		z = f
		A = J
		B = i
		C = j
		D = k
		E = 2
		goto a
	}
	goto B
C:
	eQ = *(*int32)(unsafe.Add(a, uint32(g+452)))
	ax = a5 + eQ
	ai = eQ
	goto D
E:
	m.StepsLeft = b - 1
	Fn9197(m, d, ax, 0)
	a = m.M
	b = m.StepsLeft
	hv = m.G1
	if hv == 1 {
		l = g
		n = d
		o = F
		p = ax
		q = H
		r = V
		s = c
		t = W
		u = e
		v = X
		w = ai
		x = ac
		y = G
		z = f
		A = J
		B = i
		C = j
		D = k
		E = 3
		goto a
	}
	goto F
G:
	m.StepsLeft = b - 1
	Fn9192(m, d, 16993965, 2)
	a = m.M
	b = m.StepsLeft
	hx = m.G1
	if hx == 1 {
		l = g
		n = d
		o = F
		p = ax
		q = H
		r = V
		s = c
		t = W
		u = e
		v = X
		w = ai
		x = ac
		y = G
		z = f
		A = J
		B = i
		C = j
		D = k
		E = 4
		goto a
	}
	goto H
I:
	m.StepsLeft = b - 1
	Fn9192(m, d, W, V)
	a = m.M
	b = m.StepsLeft
	hz = m.G1
	if hz == 1 {
		l = g
		n = d
		o = F
		p = ax
		q = H
		r = V
		s = c
		t = W
		u = e
		v = X
		w = ai
		x = ac
		y = G
		z = f
		A = J
		B = i
		C = j
		D = k
		E = 5
		goto a
	}
	goto J
K:
	eR = 1
	m.StepsLeft = b - 1
	hB = Fn9243(m, g, eR, e)
	a = m.M
	b = m.StepsLeft
	hC = m.G1
	if hC == eR {
		l = g
		n = d
		o = F
		p = ax
		q = H
		r = V
		s = c
		t = W
		u = e
		v = X
		w = ai
		x = ac
		y = G
		z = f
		A = J
		B = i
		C = j
		D = k
		E = 6
		goto a
	}
	bJ = hB
	goto L
M:
	eS = base.B2i32(bJ == 0)
	if bJ == 0 {
		db = g
		dc = F
		dd = eS
		b3 = H
		de = V
		df = W
		dg = X
		dh = ai
		di = ac
		dj = G
		dk = J
		goto d
	}
	bK = eS
	goto N
O:
	m.StepsLeft = b - 1
	Fn9198(m, d, 10)
	a = m.M
	b = m.StepsLeft
	hF = m.G1
	if hF == 1 {
		l = g
		n = d
		o = F
		p = bK
		q = H
		r = V
		s = c
		t = W
		u = e
		v = X
		w = ai
		x = ac
		y = G
		z = f
		A = J
		B = i
		C = j
		D = k
		E = 7
		goto a
	}
	goto P
Q:
	eT = 1
	m.StepsLeft = b - 1
	Fn9244(m, g, d, F, eT, e, 0)
	a = m.M
	b = m.StepsLeft
	hH = m.G1
	if hH == eT {
		l = g
		n = d
		o = F
		p = bK
		q = H
		r = V
		s = c
		t = W
		u = e
		v = X
		w = ai
		x = ac
		y = G
		z = f
		A = J
		B = i
		C = j
		D = k
		E = 8
		goto a
	}
	goto R
S:
	m.StepsLeft = b - 1
	Fn4615(m, e)
	a = m.M
	b = m.StepsLeft
	bi = H
	bj = c
	goto b
U:
	bL = c + 24
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cS = 0
	hK = *(*int32)(unsafe.Add(a, uint32(f)))
	eZ = *(*int32)(unsafe.Add(a, uint32(f+8)))
	bM = cS
	cT = hK - 1
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = int32(uint32(cT-bM)>>1) + bM
	bO = *(*int32)(unsafe.Add(a, uint32(eZ+bN<<2)))
	if a8 == bO {
		goto cx
	}
	hL = base.B2i32(uint32(bO) < uint32(a8))
	if uint32(bO) < uint32(a8) {
		goto cy
	}
	bP = bM
cz:
	if uint32(bO) < uint32(a8) {
		goto cA
	}
	cU = bN - 1
cB:
	if uint32(bP) <= uint32(cU) {
		bM = bP
		cT = cU
		goto cw
	}
	e0 = bP - 1
	*(*int32)(unsafe.Add(a, uint32(bL))) = e0 + cS
	hM = *(*int32)(unsafe.Add(a, uint32(eZ+e0<<2)))
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = a8 - hM
cC:
	bQ = c + 16
	hN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a9 = hN + hO
	cV = 0
	hP = *(*int32)(unsafe.Add(a, uint32(f)))
	e1 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	bR = cV
	cW = hP - 1
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = int32(uint32(cW-bR)>>1) + bR
	bT = *(*int32)(unsafe.Add(a, uint32(e1+bS<<2)))
	if a9 == bT {
		goto cE
	}
	hQ = base.B2i32(uint32(bT) < uint32(a9))
	if uint32(bT) < uint32(a9) {
		goto cF
	}
	bU = bR
cG:
	if uint32(bT) < uint32(a9) {
		goto cH
	}
	cX = bS - 1
cI:
	if uint32(bU) <= uint32(cX) {
		bR = bU
		cW = cX
		goto cD
	}
	e2 = bU - 1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = e2 + cV
	hR = *(*int32)(unsafe.Add(a, uint32(e1+e2<<2)))
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = a9 - hR
cJ:
	bV = *(*int32)(unsafe.Add(a, uint32(c)+24))
	hS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if bV == hS {
		goto cK
	}
	hU = *(*int32)(unsafe.Add(a, uint32(g+388)))
	e3 = hU + bV<<2
	hV = *(*int32)(unsafe.Add(a, uint32(e3+4)))
	hW = *(*int32)(unsafe.Add(a, uint32(e3)))
	cY = hV + (hW ^ -1)
cL:
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e4
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(e))) = a7
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cY + base.B2i32(cY == e4)
	hX = *(*int32)(unsafe.Add(a, uint32(a7+20)))
	hY = *(*int32)(unsafe.Add(a, uint32(a7+16)))
	e5 = g + 356
	hZ = *(*int32)(unsafe.Add(a, uint32(e5)))
	h0 = *(*int32)(unsafe.Add(a, uint32(g+360)))
	ba = bV
	Y = hX
	Z = hY
	aa = h0
	bb = hZ
	ad = e5
	goto V
cx:
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(bL))) = cS + bN
	goto cC
cy:
	bP = bN + 1
	goto cz
cA:
	cU = cT
	goto cB
cE:
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(bQ))) = cV + bS
	goto cJ
cF:
	bU = bS + 1
	goto cG
cH:
	cX = cW
	goto cI
cK:
	hT = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cY = hT
	goto cL
W:
	m.StepsLeft = b - 1
	Fn9192(m, d, bb, aa)
	a = m.M
	b = m.StepsLeft
	h2 = m.G1
	if h2 == 1 {
		l = g
		n = d
		o = F
		p = ba
		q = H
		r = Y
		s = c
		t = Z
		u = e
		v = aa
		w = bb
		x = ad
		y = G
		z = f
		A = J
		B = i
		C = j
		D = k
		E = 9
		goto a
	}
	goto X
Y:
	m.StepsLeft = b - 1
	Fn9198(m, d, 58)
	a = m.M
	b = m.StepsLeft
	h4 = m.G1
	if h4 == 1 {
		l = g
		n = d
		o = F
		p = ba
		q = H
		r = Y
		s = c
		t = Z
		u = e
		v = aa
		w = bb
		x = ad
		y = G
		z = f
		A = J
		B = i
		C = j
		D = k
		E = 10
		goto a
	}
	goto Z
aa:
	e6 = *(*int32)(unsafe.Add(a, uint32(g+452)))
	ay = ba + e6
	aj = e6
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn9197(m, d, ay, 0)
	a = m.M
	b = m.StepsLeft
	h7 = m.G1
	if h7 == 1 {
		l = g
		n = d
		o = F
		p = ay
		q = H
		r = Y
		s = c
		t = Z
		u = e
		v = aa
		w = aj
		x = ad
		y = G
		z = f
		A = J
		B = i
		C = j
		D = k
		E = 11
		goto a
	}
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn9192(m, d, 16993965, 2)
	a = m.M
	b = m.StepsLeft
	h9 = m.G1
	if h9 == 1 {
		l = g
		n = d
		o = F
		p = ay
		q = H
		r = Y
		s = c
		t = Z
		u = e
		v = aa
		w = aj
		x = ad
		y = G
		z = f
		A = J
		B = i
		C = j
		D = k
		E = 12
		goto a
	}
	goto af
ag:
	m.StepsLeft = b - 1
	Fn9192(m, d, Z, Y)
	a = m.M
	b = m.StepsLeft
	ib = m.G1
	if ib == 1 {
		l = g
		n = d
		o = F
		p = ay
		q = H
		r = Y
		s = c
		t = Z
		u = e
		v = aa
		w = aj
		x = ad
		y = G
		z = f
		A = J
		B = i
		C = j
		D = k
		E = 13
		goto a
	}
	goto ah
ai:
	e7 = 1
	m.StepsLeft = b - 1
	id = Fn9243(m, g, e7, e)
	a = m.M
	b = m.StepsLeft
	ie = m.G1
	if ie == e7 {
		l = g
		n = d
		o = F
		p = ay
		q = H
		r = Y
		s = c
		t = Z
		u = e
		v = aa
		w = aj
		x = ad
		y = G
		z = f
		A = J
		B = i
		C = j
		D = k
		E = 14
		goto a
	}
	bW = id
	goto aj
ak:
	e8 = base.B2i32(bW == 0)
	if bW == 0 {
		db = g
		dc = F
		dd = e8
		b3 = H
		de = Y
		df = Z
		dg = aa
		dh = aj
		di = ad
		dj = G
		dk = J
		goto d
	}
	bX = e8
	goto al
am:
	m.StepsLeft = b - 1
	Fn9198(m, d, 10)
	a = m.M
	b = m.StepsLeft
	ii = m.G1
	if ii == 1 {
		l = g
		n = d
		o = F
		p = bX
		q = H
		r = Y
		s = c
		t = Z
		u = e
		v = aa
		w = aj
		x = ad
		y = G
		z = f
		A = J
		B = i
		C = j
		D = k
		E = 15
		goto a
	}
	goto an
ao:
	e9 = 1
	m.StepsLeft = b - 1
	Fn9244(m, g, d, F, e9, e, 0)
	a = m.M
	b = m.StepsLeft
	ik = m.G1
	if ik == e9 {
		l = g
		n = d
		o = F
		p = bX
		q = H
		r = Y
		s = c
		t = Z
		u = e
		v = aa
		w = aj
		x = ad
		y = G
		z = f
		A = J
		B = i
		C = j
		D = k
		E = 16
		goto a
	}
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn4615(m, e)
	a = m.M
	b = m.StepsLeft
	bi = H
	bj = c
	goto b
as:
	ff = G
	goto at
au:
	fg = G
	goto av
aw:
	c0 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if c0 != 0 {
		eu = az
		ev = bY
		aP = bZ
		T = c0
		aQ = aA
		ab = at
		aR = aB
		G = aC
		J = aD
		goto t
	}
	bc = c0
	goto ax
ay:
	c1 = 17004043
	c2 = 20
	switch at {
	case 0:
		fh = g
		dl = F
		b4 = az
		b5 = c1
		b6 = c2
		b7 = bc
		b8 = aA
		b9 = at
		ca = aB
		au = aC
		cb = aD
		goto aF
	case 1:
		fi = g
		fj = F
		fk = az
		fl = c1
		fm = c2
		fn = bc
		fo = aA
		fp = at
		fq = aB
		fr = aC
		fs = aD
		goto aL
	default:
		L = g
		ak = F
		fv = az
		af = c1
		ag = c2
		fw = bc
		fx = aA
		O = at
		al = aB
		R = aC
		K = aD
		goto aO
	}
aA:
	iq = *(*int32)(unsafe.Add(a, uint32(bd+20)))
	ir = *(*int32)(unsafe.Add(a, uint32(bd+16)))
	b1 = ir
	b2 = iq
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn9192(m, d, b1, b2)
	a = m.M
	b = m.StepsLeft
	it = m.G1
	if it == 1 {
		l = b1
		n = d
		o = b2
		p = c3
		q = c4
		r = c5
		s = c
		t = bd
		u = e
		v = c6
		w = c7
		x = c8
		y = c9
		z = f
		A = da
		B = i
		C = j
		D = k
		E = 17
		goto a
	}
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn4615(m, e)
	a = m.M
	b = m.StepsLeft
	bi = b3
	bj = c
	goto b
aG:
	iw = base.B2i32(au == 0)
	if au == 0 {
		cf = iw
		cg = d
		ch = dl
		ci = b4
		cj = h
		ck = b5
		cl = b6
		cm = c
		cn = b7
		co = e
		cp = b8
		cq = b9
		cr = ca
		cs = au
		ct = f
		cu = cb
		cv = i
		cw = j
		cx = k
		goto f
	}
	ix = *(*int32)(unsafe.Add(a, uint32(au+20)))
	iy = *(*int32)(unsafe.Add(a, uint32(au+16)))
	cc = iy
	cd = ix
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn9192(m, d, cc, cd)
	a = m.M
	b = m.StepsLeft
	iA = m.G1
	if iA == 1 {
		l = cc
		n = d
		o = cd
		p = b4
		q = b5
		r = b6
		s = c
		t = b7
		u = e
		v = b8
		w = b9
		x = ca
		y = au
		z = f
		A = cb
		B = i
		C = j
		D = k
		E = 18
		goto a
	}
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn4615(m, e)
	a = m.M
	b = m.StepsLeft
	bi = 4
	bj = c
	goto b
aM:
	ft = 17004064
	fu = 19
	goto aN
aP:
	fy = L + 356
	iE = *(*int32)(unsafe.Add(a, uint32(fy)))
	iF = *(*int32)(unsafe.Add(a, uint32(L+360)))
	I = fy
	be = iF
	bf = iE
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn9192(m, d, bf, be)
	a = m.M
	b = m.StepsLeft
	iH = m.G1
	if iH == 1 {
		l = L
		n = d
		o = ak
		p = I
		q = af
		r = ag
		s = c
		t = be
		u = e
		v = bf
		w = O
		x = al
		y = R
		z = f
		A = K
		B = i
		C = j
		D = k
		E = 19
		goto a
	}
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn9198(m, d, 58)
	a = m.M
	b = m.StepsLeft
	iJ = m.G1
	if iJ == 1 {
		l = L
		n = d
		o = ak
		p = I
		q = af
		r = ag
		s = c
		t = be
		u = e
		v = bf
		w = O
		x = al
		y = R
		z = f
		A = K
		B = i
		C = j
		D = k
		E = 20
		goto a
	}
	goto aU
aV:
	fz = L + 452
	iL = *(*int32)(unsafe.Add(a, uint32(fz)))
	U = fz
	aE = K + iL
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn9197(m, d, aE, 0)
	a = m.M
	b = m.StepsLeft
	iN = m.G1
	if iN == 1 {
		l = L
		n = d
		o = ak
		p = I
		q = af
		r = ag
		s = c
		t = U
		u = e
		v = aE
		w = O
		x = al
		y = R
		z = f
		A = K
		B = i
		C = j
		D = k
		E = 21
		goto a
	}
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn9192(m, d, 16993965, 2)
	a = m.M
	b = m.StepsLeft
	iP = m.G1
	if iP == 1 {
		l = L
		n = d
		o = ak
		p = I
		q = af
		r = ag
		s = c
		t = U
		u = e
		v = aE
		w = O
		x = al
		y = R
		z = f
		A = K
		B = i
		C = j
		D = k
		E = 22
		goto a
	}
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn9192(m, d, af, ag)
	a = m.M
	b = m.StepsLeft
	iR = m.G1
	if iR == 1 {
		l = L
		n = d
		o = ak
		p = I
		q = af
		r = ag
		s = c
		t = U
		u = e
		v = aE
		w = O
		x = al
		y = R
		z = f
		A = K
		B = i
		C = j
		D = k
		E = 23
		goto a
	}
	goto a2
a3:
	m.StepsLeft = b - 1
	iT = Fn9243(m, L, O, e)
	a = m.M
	b = m.StepsLeft
	iU = m.G1
	if iU == 1 {
		l = L
		n = d
		o = ak
		p = I
		q = af
		r = ag
		s = c
		t = U
		u = e
		v = aE
		w = O
		x = al
		y = R
		z = f
		A = K
		B = i
		C = j
		D = k
		E = 24
		goto a
	}
	ce = iT
	goto a4
a5:
	if ce != 0 {
		d8 = L
		d9 = d
		ea = ak
		fZ = I
		f0 = h
		eb = af
		f1 = ag
		ec = c
		f2 = U
		cy = e
		f3 = ce
		ed = O
		f4 = al
		f5 = R
		f6 = f
		f7 = K
		f8 = i
		f9 = j
		ga = k
		goto bP
	}
	fA = *(*int32)(unsafe.Add(a, uint32(e)))
	iW = *(*int32)(unsafe.Add(a, uint32(fA+16)))
	iX = *(*int32)(unsafe.Add(a, uint32(fA+20)))
	fB = 4
	iY = *(*int32)(unsafe.Add(a, uint32(e+fB)))
	iZ = *(*int32)(unsafe.Add(a, uint32(I)))
	i0 = *(*int32)(unsafe.Add(a, uint32(I+fB)))
	bg = iZ
	am = iX
	av = iW
	S = i0
	aw = iY
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn9192(m, d, bg, S)
	a = m.M
	b = m.StepsLeft
	i2 = m.G1
	if i2 == 1 {
		l = L
		n = d
		o = bg
		p = I
		q = am
		r = av
		s = c
		t = U
		u = e
		v = S
		w = O
		x = aw
		y = R
		z = f
		A = K
		B = i
		C = j
		D = k
		E = 25
		goto a
	}
	goto a8
a9:
	m.StepsLeft = b - 1
	Fn9198(m, d, 58)
	a = m.M
	b = m.StepsLeft
	i4 = m.G1
	if i4 == 1 {
		l = L
		n = d
		o = bg
		p = I
		q = am
		r = av
		s = c
		t = U
		u = e
		v = S
		w = O
		x = aw
		y = R
		z = f
		A = K
		B = i
		C = j
		D = k
		E = 26
		goto a
	}
	goto ba
bb:
	i6 = *(*int32)(unsafe.Add(a, uint32(U)))
	aV = aw + i6
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn9197(m, d, aV, 0)
	a = m.M
	b = m.StepsLeft
	i8 = m.G1
	if i8 == 1 {
		l = L
		n = d
		o = aV
		p = I
		q = am
		r = av
		s = c
		t = U
		u = e
		v = S
		w = O
		x = aw
		y = R
		z = f
		A = K
		B = i
		C = j
		D = k
		E = 27
		goto a
	}
	goto be
bf:
	m.StepsLeft = b - 1
	Fn9192(m, d, 16993965, 2)
	a = m.M
	b = m.StepsLeft
	ja = m.G1
	if ja == 1 {
		l = L
		n = d
		o = aV
		p = I
		q = am
		r = av
		s = c
		t = U
		u = e
		v = S
		w = O
		x = aw
		y = R
		z = f
		A = K
		B = i
		C = j
		D = k
		E = 28
		goto a
	}
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn9192(m, d, av, am)
	a = m.M
	b = m.StepsLeft
	jc = m.G1
	if jc == 1 {
		l = L
		n = d
		o = aV
		p = I
		q = am
		r = av
		s = c
		t = U
		u = e
		v = S
		w = O
		x = aw
		y = R
		z = f
		A = K
		B = i
		C = j
		D = k
		E = 29
		goto a
	}
	goto bi
bj:
	je = base.B2i32(O == 1)
	if O == 1 {
		ee = am
		ef = c
		eg = e
		goto e
	}
	fC = je
	fD = e + 20
	fE = O - 1
	an = L + 452
	goto bk
bm:
	m.StepsLeft = b - 1
	Fn9198(m, d, 10)
	a = m.M
	b = m.StepsLeft
	jg = m.G1
	if jg == 1 {
		l = dm
		n = d
		o = dn
		p = I
		q = ae
		r = ao
		s = c
		t = do
		u = e
		v = S
		w = dp
		x = dq
		y = an
		z = f
		A = K
		B = i
		C = j
		D = k
		E = 30
		goto a
	}
	goto bn
bo:
	fF = 4
	fG = *(*int32)(unsafe.Add(a, uint32(ae-fF)))
	ji = *(*int32)(unsafe.Add(a, uint32(fG+20)))
	jj = *(*int32)(unsafe.Add(a, uint32(fG+16)))
	jk = *(*int32)(unsafe.Add(a, uint32(ae)))
	jl = *(*int32)(unsafe.Add(a, uint32(I)))
	jm = *(*int32)(unsafe.Add(a, uint32(I+fF)))
	bh = jl
	ap = jm
	aq = jj
	ar = jk
	as = ji
	goto bp
bq:
	m.StepsLeft = b - 1
	Fn9192(m, d, bh, ap)
	a = m.M
	b = m.StepsLeft
	jo = m.G1
	if jo == 1 {
		l = bh
		n = d
		o = ap
		p = I
		q = ae
		r = ao
		s = c
		t = aq
		u = e
		v = S
		w = ar
		x = as
		y = an
		z = f
		A = K
		B = i
		C = j
		D = k
		E = 31
		goto a
	}
	goto br
bs:
	m.StepsLeft = b - 1
	Fn9198(m, d, 58)
	a = m.M
	b = m.StepsLeft
	jq = m.G1
	if jq == 1 {
		l = bh
		n = d
		o = ap
		p = I
		q = ae
		r = ao
		s = c
		t = aq
		u = e
		v = S
		w = ar
		x = as
		y = an
		z = f
		A = K
		B = i
		C = j
		D = k
		E = 32
		goto a
	}
	goto bt
bu:
	js = *(*int32)(unsafe.Add(a, uint32(an)))
	aF = ar + js
	goto bv
bw:
	m.StepsLeft = b - 1
	Fn9197(m, d, aF, 0)
	a = m.M
	b = m.StepsLeft
	ju = m.G1
	if ju == 1 {
		l = aF
		n = d
		o = ap
		p = I
		q = ae
		r = ao
		s = c
		t = aq
		u = e
		v = S
		w = ar
		x = as
		y = an
		z = f
		A = K
		B = i
		C = j
		D = k
		E = 33
		goto a
	}
	goto bx
by:
	m.StepsLeft = b - 1
	Fn9192(m, d, 16993965, 2)
	a = m.M
	b = m.StepsLeft
	jw = m.G1
	if jw == 1 {
		l = aF
		n = d
		o = ap
		p = I
		q = ae
		r = ao
		s = c
		t = aq
		u = e
		v = S
		w = ar
		x = as
		y = an
		z = f
		A = K
		B = i
		C = j
		D = k
		E = 34
		goto a
	}
	goto bz
bA:
	m.StepsLeft = b - 1
	Fn9192(m, d, aq, as)
	a = m.M
	b = m.StepsLeft
	jy = m.G1
	if jy == 1 {
		l = aF
		n = d
		o = ap
		p = I
		q = ae
		r = ao
		s = c
		t = aq
		u = e
		v = S
		w = ar
		x = as
		y = an
		z = f
		A = K
		B = i
		C = j
		D = k
		E = 35
		goto a
	}
	goto bB
bC:
	fH = ae + 16
	dr = ao - 1
	if dr != 0 {
		dm = aF
		dn = ap
		ae = fH
		ao = dr
		do = aq
		dp = ar
		dq = as
		goto bl
	}
	ds = fH
	fI = dr
	goto bD
bF:
	fJ = 0
	jC = m.G1
	if jC == 2 {
		goto cM
	}
	fK = fJ
cN:
	jJ = m.G1
	if jJ == 2 {
		goto cO
	}
	fL = fJ
cP:
	jQ = m.G1
	if jQ == 0 {
		goto cQ
	}
	dM = fK
cR:
	jS = m.G1
	fM = 0
	if base.B2i32(jS == fM)|base.B2i32(fL == fM) != 0 {
		goto cS
	}
cT:
	jV = m.G1
	if jV == 0 {
		goto cU
	}
cV:
	j6 = m.G1
	if j6 == 1 {
		l = dt
		n = du
		o = dv
		p = dw
		q = dy
		r = dz
		s = dA
		t = dB
		u = dC
		v = dD
		w = dE
		x = dF
		y = dG
		z = dH
		A = dI
		B = dJ
		C = dK
		D = dL
		E = 36
		goto a
	}
	goto bG
cM:
	jD = m.G2
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = jF - 4
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	fK = jI
	goto cN
cW:
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = 0
	jY = m.G2
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	fN = 4
	*(*int32)(unsafe.Add(a, uint32(jY))) = j0 + fN
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = dM
	j3 = m.G2
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = j5 + fN
	goto cV
cO:
	jK = m.G2
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = jM - 4
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	fL = jP
	goto cP
cQ:
	jR = m.G0
	aW = jR - 16
	m.G0 = aW
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = 486
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = 16798885
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = 16908568
	*(*int32)(unsafe.Add(a, uint32(aW))) = 16951823
	dM = aW
	goto cR
cS:
	m.StepsLeft = b - 1
	jT = Fn9809(m, 18694048, 17011899, dM)
	a = m.M
	b = m.StepsLeft
	jU = m.G1
	if jU == 1 {
		goto cW
	}
	goto cT
cU:
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	fO = 0
	j9 = m.G1
	if j9 == 2 {
		goto cX
	}
	fP = fO
cY:
	kg = m.G1
	if kg == 2 {
		goto cZ
	}
	fQ = fO
c0:
	kn = m.G1
	if kn == 0 {
		goto c1
	}
	d6 = fP
c2:
	kp = m.G1
	fR = 0
	if base.B2i32(kp == fR)|base.B2i32(fQ == fR) != 0 {
		goto c3
	}
c4:
	ks = m.G1
	if ks == 0 {
		goto c5
	}
c6:
	kD = m.G1
	if kD == 1 {
		l = dN
		n = dO
		o = dP
		p = dQ
		q = dS
		r = dT
		s = dU
		t = dV
		u = dW
		v = dX
		w = dY
		x = dZ
		y = d0
		z = d1
		A = d2
		B = d3
		C = d4
		D = d5
		E = 37
		goto a
	}
	goto bK
cX:
	ka = m.G2
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = kc - 4
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	fP = kf
	goto cY
c7:
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ku))) = 0
	kv = m.G2
	kw = m.G2
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	fT = 4
	*(*int32)(unsafe.Add(a, uint32(kv))) = kx + fT
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = d6
	kA = m.G2
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = kC + fT
	goto c6
cZ:
	kh = m.G2
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = kj - 4
	kk = m.G2
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	fQ = km
	goto c0
c1:
	ko = *(*int32)(unsafe.Add(a, _consts[32]))
	d6 = ko
	goto c2
c3:
	fS = 1
	m.StepsLeft = b - 1
	kq = Fn9814(m, 17003065, 33, fS, d6)
	a = m.M
	b = m.StepsLeft
	kr = m.G1
	if kr == fS {
		goto c7
	}
	goto c4
c5:
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	fU = 0
	kG = m.G1
	if kG == 2 {
		goto c8
	}
	fV = fU
c9:
	kN = m.G1
	if kN == 2 {
		goto da
	}
	fW = fU
db:
	kU = m.G1
	if kU == 0 {
		goto dc
	}
	d7 = fV
dd:
	kW = m.G1
	fX = 0
	if base.B2i32(kW == fX)|base.B2i32(fW == fX) != 0 {
		goto de
	}
df:
	kZ = m.G1
	if kZ == 0 {
		goto dg
	}
dh:
	la = m.G1
	if la == 1 {
		l = cf
		n = cg
		o = ch
		p = ci
		q = ck
		r = cl
		s = cm
		t = cn
		u = co
		v = cp
		w = cq
		x = cr
		y = cs
		z = ct
		A = cu
		B = cv
		C = cw
		D = cx
		E = 38
		goto a
	}
	goto bN
c8:
	kH = m.G2
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(kH))) = kJ - 4
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	fV = kM
	goto c9
di:
	k0 = m.G2
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = 0
	k2 = m.G2
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	fY = 4
	*(*int32)(unsafe.Add(a, uint32(k2))) = k4 + fY
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k6))) = d7
	k7 = m.G2
	k8 = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = k9 + fY
	goto dh
da:
	kO = m.G2
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = kQ - 4
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	fW = kT
	goto db
dc:
	kV = m.G0
	aX = kV - 16
	m.G0 = aX
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = 563
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = 16798885
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = 16908568
	*(*int32)(unsafe.Add(a, uint32(aX))) = 16972377
	d7 = aX
	goto dd
de:
	m.StepsLeft = b - 1
	kX = Fn9809(m, 18694048, 17011899, d7)
	a = m.M
	b = m.StepsLeft
	kY = m.G1
	if kY == 1 {
		goto di
	}
	goto df
dg:
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	gb = 1
	m.StepsLeft = b - 1
	Fn9244(m, d8, d9, ea, ed, cy, gb)
	a = m.M
	b = m.StepsLeft
	ld = m.G1
	if ld == gb {
		l = d8
		n = d9
		o = ea
		p = fZ
		q = eb
		r = f1
		s = ec
		t = f2
		u = cy
		v = f3
		w = ed
		x = f4
		y = f5
		z = f6
		A = f7
		B = f8
		C = f9
		D = ga
		E = 39
		goto a
	}
	goto bR
bS:
	m.StepsLeft = b - 1
	Fn4615(m, eg)
	a = m.M
	b = m.StepsLeft
	gc = 0
	goto bT
bU:
	m.G0 = bj + 32
	m.StepsLeft = b
	return bi
}
func Fn9422(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, cz, cA, cB, cC, cD, g, cE, cF, cG, cH, cI, cJ, cK, cL, cM int32
	var cN, cO, cP, b, f, bv, bw, bx, by, bz, bA, bB, aJ, aK, aL, cQ int32
	var cR, cS, cT, cU, cV, cW, k, cX, cY, bC, bD, bE, bF, cZ, bG, c0 int32
	var C, D, ae, aM, l, P, G, c1, c2, bH, c3, af, ag, ah, ai, c4 int32
	var bI, c5, c6, c7, c8, c9, aj, da, db, dc, dd, ak, aN, aO, aP, de int32
	var df, dg, dh, di, dj, dk, dl, bJ, bK, dm, dn, bL, do, dp, dq, dr int32
	var ds, dt, du, al, dv, dw, dx, bM, dy, aQ, dz, bN, dA, dB, bO, bP int32
	var bQ, Q, aR, bR, h, R, S, n, dC, aS, dD, dE, bS, bT, dF, am int32
	var dG, dH, dI, T, U, bU, dJ, dK, aT, dL, an, bV, ao, aU, aV, aW int32
	var aX, dM, dN, bW, dO, aY, dP, ap, V, d, aq, H, dQ, aZ, dR, dS int32
	var bX, a0, W, a1, dT, dU, dV, bY, ar, o, dW, bZ, X, Y, I, b0 int32
	var a2, dX, dY, as, dZ, b1, d0, d1, d2, d3, d4, at, d5, d6, d7, d8 int32
	var au, a3, a4, a5, d9, ea, eb, ec, ed, ee, ef, eg, b2, eh, ei, b3 int32
	var ej, ek, el, em, en, eo, ep, av, eq, er, es, b4, et, Z, eu, ev int32
	var aa, b5, ew, b6, b7, ex, ey, aw, b8, b9, ca, cb, a6, ax, ay, az int32
	var ez, eA, cc, eB, a7, eC, cd, ce, cf, a8, a9, eD, eE, eF, E, eG int32
	var ba, aA, eH, eI, aB, bb, aC, eJ, eK, eL, eM, eN, eO, bc, eP, eQ int32
	var eR, bd, J, be, eS, eT, eU, eV, eW, eX, eY, eZ, cg, ch, e0, e1 int32
	var ci, e2, e3, e4, e5, e6, e7, e8, bf, e9, fa, fb, fc, fd, p, ab int32
	var K, cj, bg, bh, bi, bj, fe, ff, fg, aD, fh, fi, ck, fj, cl, fk int32
	var fl, aE, aF, fm, fn, fo, fp, fq, fr, ac, fs, ft, fu, fv, fw, aG int32
	var cm, bk, bl, bm, fx, fy, fz, fA, fB, fC, fD, cn, fE, co, F, cp int32
	var fF, fG, bn, cq, cr, aH, fH, cs, fI, fJ, ct, L, fK, fL, fM, fN int32
	var fO, fP, fQ, fR, ad, fS, fT, fU, cu, fV, N, fW, bo, aI, fX, fY int32
	var bp, cv, bq, fZ, f0, f1, f2, f3, f4, br, f5, f6, f7, bs, O, bt int32
	var f8, f9, ga, gb, gc, gd, ge, gf, cw, cx, gg, gh, cy, gi, gj, gk int32
	var gl, gm, gn, gp, bu, gq, gr, gs, gt, j, gu, q, r, s, t, u int32
	var v, w, x, y, z, A, B, gv, gw, gx, gy, gz, gA, i, gB, gC int32
	var gD int32
	var gE, gF int64
	e = 0
	cz = m.G1
	if cz == 2 {
		goto k
	}
	b = l0
	f = l1
	bv = e
	bw = e
	bx = e
	by = e
	bz = e
	bA = e
	bB = e
	aJ = e
	aK = e
	aL = e
l:
	cQ = m.G1
	if cQ == 2 {
		goto m
	}
	k = e
n:
	cX = m.G1
	if cX == 0 {
		goto o
	}
	C = bv
	D = bw
	ae = bx
	aM = by
	l = bz
	P = bA
	G = bB
p:
	c1 = m.G1
	if c1 == 0 {
		goto q
	}
	af = aM
	ag = aJ
	ah = aK
	ai = aL
r:
	c4 = m.G1
	bI = 0
	if base.B2i32(c4 == bI)|base.B2i32(k == bI) != 0 {
		goto s
	}
	aQ = af
t:
	dz = m.G1
	if dz == 0 {
		goto u
	}
	bO = C
	bP = D
	bQ = ag
v:
	Q = bO
	aR = bP
	bR = ae
	h = aQ
	R = bQ
	S = ah
	n = ai
w:
	dC = m.G1
	if dC != 0 {
		goto x
	}
	aS = base.B2i32(aR-Q != 2)
y:
	dD = m.G1
	if dD == 0 {
		goto z
	}
	ao = Q
	aU = aS
	aV = bR
	aW = P
	aX = G
A:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(k == 1) != 0 {
		goto B
	}
	aY = ao
C:
	dP = m.G1
	if dP == 0 {
		j = aY
		goto a
	}
	ap = aY
	V = aU
	d = aV
	aq = aW
	H = aX
c:
	dQ = m.G1
	if dQ == 0 {
		goto D
	}
	a0 = ap
	W = V
	a1 = aq
E:
	dT = m.G1
	if dT == 0 {
		goto F
	}
	ar = a0
	o = a1
G:
	dW = m.G1
	if dW == 0 {
		goto H
	}
	bZ = ar
	X = H
	Y = R
I:
	I = bZ
	b0 = W
	a2 = S
J:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dX = m.G1
	if dX == 0 {
		goto K
	}
	as = b0
L:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(k == 2) != 0 {
		goto M
	}
	Z = as
N:
	eu = m.G1
	ev = m.G1
	if ev != 0 {
		goto O
	}
	aa = base.B2i32(Z == 0)
P:
	if aa != 0 {
		goto Q
	}
	b5 = 1
R:
	if b5 != 0 {
		goto S
	}
T:
	ey = m.G1
	if ey == 0 {
		goto U
	}
	b9 = I
	ca = Z
V:
	cb = b9
	a6 = ca
	ax = X
	ay = Y
	az = aa
W:
	ez = m.G1
	if ez == 0 {
		goto X
	}
	a8 = cb
	a9 = a6
Y:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(k == 4) != 0 {
		goto Z
	}
	E = a8
aa:
	eG = m.G1
	if eG == 0 {
		goto ab
	}
	aB = b
	bb = f
	aC = a9
ac:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(k == 5) != 0 {
		goto ad
	}
ae:
	fd = m.G1
	if fd == 0 {
		j = E
		goto a
	}
	p = aB
	ab = bb
	K = E
	cj = aC
	bg = o
	bh = ax
	bi = ay
	bj = az
af:
	fe = m.G1
	if fe == 0 {
		goto ag
	}
	aE = K
	aF = cj
ah:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(k == 6) != 0 {
		goto ai
	}
	N = aE
aj:
	fW = m.G1
	if fW == 0 {
		goto ak
	}
	bp = p
	cv = ab
	bq = aF
al:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(k == 7) != 0 {
		goto am
	}
an:
	j = N
a:
	gu = m.G1
	if gu == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 48
	cD = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(g)))
	cF = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cI = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cJ = *(*int32)(unsafe.Add(a, uint32(g)+24))
	cK = *(*int32)(unsafe.Add(a, uint32(g)+28))
	cL = *(*int32)(unsafe.Add(a, uint32(g)+32))
	cM = *(*int32)(unsafe.Add(a, uint32(g)+36))
	cN = *(*int32)(unsafe.Add(a, uint32(g)+40))
	cO = *(*int32)(unsafe.Add(a, uint32(g)+44))
	cP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b = cE
	f = cP
	bv = cF
	bw = cG
	bx = cH
	by = cI
	bz = cJ
	bA = cK
	bB = cL
	aJ = cM
	aK = cN
	aL = cO
	goto l
b:
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = B
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 4
	gA = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = A
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD + 48
	m.StepsLeft = c
	return 0
m:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	k = cW
	goto n
o:
	cY = m.G0
	bC = cY - 16
	m.G0 = bC
	bD = f + 4
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = b + 32
	cZ = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = f + 8
	c0 = *(*int32)(unsafe.Add(a, uint32(bG)))
	C = bE
	D = c0
	ae = bG
	aM = base.B2i32(bE != cZ)
	l = bC
	P = bD
	G = bF
	goto p
q:
	if aM != 0 {
		goto ap
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if c2 == D {
		bH = b + 40
		c3 = *(*int32)(unsafe.Add(a, uint32(bH)))
		Q = C
		aR = D
		bR = bH
		h = c3
		R = aJ
		S = aK
		n = aL
		goto w
	}
ap:
	af = b + 4
	ag = b + 40
	ah = b + 364
	ai = D - C
	goto r
s:
	c5 = m.G1
	if c5 == 2 {
		goto aq
	}
	ak = af
	aN = ah
	aO = C
	aP = ai
ar:
	de = m.G1
	df = m.G1
	if df == 2 {
		goto as
	}
	bJ = 0
at:
	if base.B2i32(de == 0)|base.B2i32(bJ == 0) != 0 {
		goto au
	}
	bL = ak
av:
	do = m.G1
	if do == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dy = m.G1
	if dy == 1 {
		q = b
		r = f
		s = C
		t = D
		u = ae
		v = af
		w = P
		x = G
		y = ag
		z = ah
		A = ai
		B = 0
		goto b
	}
	aQ = bM
	goto t
aq:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 16
	c9 = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = *(*int32)(unsafe.Add(a, uint32(aj)))
	db = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	ak = da
	aN = db
	aO = dc
	aP = dd
	goto ar
ax:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = bK
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 4
	du = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(al))) = ak
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = aP
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 16
	bM = 0
	goto e
as:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	bJ = dl
	goto at
au:
	bK = 0
	m.StepsLeft = c - 1
	dm = Fn9221(m, ak, aN, aO, aP, bK)
	a = m.M
	c = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		goto ax
	}
	bL = dm
	goto av
aw:
	bM = bL
	goto e
u:
	*(*int32)(unsafe.Add(a, uint32(ag))) = aQ
	bN = b + 36
	*(*int32)(unsafe.Add(a, uint32(bN))) = D
	*(*int32)(unsafe.Add(a, uint32(G))) = C
	dA = *(*int32)(unsafe.Add(a, uint32(ae)))
	dB = *(*int32)(unsafe.Add(a, uint32(P)))
	bO = dB
	bP = dA
	bQ = bN
	goto v
x:
	aS = aR
	goto y
z:
	if aS != 0 {
		goto d
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if dE != 95 {
		goto d
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(Q+1))))
	if bS == 48 {
		goto d
	}
	if base.B2i32(uint32((bS-48)&255) < 10) != 0 {
		bT = b + 288
		dF = *(*int32)(unsafe.Add(a, uint32(bT)))
		ap = bT
		V = 1
		d = dF
		aq = P
		H = G
		goto c
	}
d:
	am = 0
	dG = *(*int32)(unsafe.Add(a, uint32(b+308)))
	if uint32(h) < uint32(dG) {
		goto ay
	}
	T = am
az:
	U = *(*int32)(unsafe.Add(a, uint32(b+288)))
	bU = *(*int32)(unsafe.Add(a, uint32(U+12)))
	dJ = base.B2i32(uint32(T) < uint32(bU))
	if uint32(T) < uint32(bU) {
		ap = T
		V = am
		d = U
		aq = dJ
		H = G
		goto c
	}
	dK = *(*int32)(unsafe.Add(a, uint32(U+8)))
	aT = *(*int32)(unsafe.Add(a, uint32(b+292)))
	dL = *(*int32)(unsafe.Add(a, uint32(aT+T*24+16)))
	an = dK - dL
	bV = base.B2i32(an == -1)
	if an == -1 {
		ap = an
		V = am
		d = U
		aq = bV
		H = aT
		goto c
	}
	ao = an
	aU = am
	aV = U
	aW = bV
	aX = aT
	goto A
ay:
	dH = *(*int32)(unsafe.Add(a, uint32(b+304)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH+h<<2)))
	T = dI
	goto az
B:
	m.StepsLeft = c - 1
	dN = Fn9519(m, b, f, h, ao)
	a = m.M
	c = m.StepsLeft
	bW = 1
	dO = m.G1
	if dO == bW {
		q = b
		r = f
		s = ao
		t = aU
		u = aV
		v = h
		w = aW
		x = aX
		y = R
		z = S
		A = n
		B = bW
		goto b
	}
	aY = dN
	goto C
D:
	aZ = 0
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(d+30))))
	if dR != 0 {
		j = aZ
		goto a
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(d+28))))
	bX = dS & 16
	if bX != 0 {
		j = aZ
		goto a
	}
	a0 = aZ
	W = base.B2i32(V == 0)
	a1 = bX
	goto E
F:
	if W != 0 {
		p = b
		ab = f
		K = a0
		cj = W
		bg = a1
		bh = H
		bi = R
		bj = S
		goto af
	}
	dU = *(*int32)(unsafe.Add(a, uint32(f+4)))
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(dU+1))))
	bY = (dV - 48) & 255
	ar = base.B2i32(bY == 0)
	o = bY
	goto G
H:
	if ar != 0 {
		cb = ar
		a6 = W
		ax = H
		ay = R
		az = S
		goto W
	}
	bZ = 1
	X = b + 364
	Y = b + 4
	goto I
K:
	dY = *(*int32)(unsafe.Add(a, uint32(I&255<<2)+uint32(_consts[56])))
	as = dY
	goto L
M:
	b1 = 2
	d0 = m.G1
	if d0 == b1 {
		goto aA
	}
	au = Y
	a3 = X
	a4 = as
	a5 = b1
aB:
	d9 = m.G1
	ea = m.G1
	if ea == 2 {
		goto aC
	}
	b2 = 0
aD:
	if base.B2i32(d9 == 0)|base.B2i32(b2 == 0) != 0 {
		goto aE
	}
	b3 = au
aF:
	ej = m.G1
	if ej == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	et = m.G1
	if et == 1 {
		q = b
		r = f
		s = I
		t = as
		u = d
		v = h
		w = o
		x = X
		y = Y
		z = a2
		A = n
		B = 2
		goto b
	}
	Z = b4
	goto N
aA:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 16
	d4 = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(d4)))
	d5 = *(*int32)(unsafe.Add(a, uint32(at)))
	d6 = *(*int32)(unsafe.Add(a, uint32(at)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(at)+8))
	d8 = *(*int32)(unsafe.Add(a, uint32(at)+12))
	au = d5
	a3 = d6
	a4 = d7
	a5 = d8
	goto aB
aH:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = 0
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(av))) = au
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = a5
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 16
	b4 = 0
	goto f
aC:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 4
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	b2 = eg
	goto aD
aE:
	m.StepsLeft = c - 1
	eh = Fn9221(m, au, a3, a4, a5, 2)
	a = m.M
	c = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		goto aH
	}
	b3 = eh
	goto aF
aG:
	b4 = b3
	goto f
O:
	aa = a2
	goto P
Q:
	b5 = eu
	goto R
S:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(k == 3) != 0 {
		goto aI
	}
aJ:
	goto T
aI:
	b6 = 0
	b7 = 1
	m.StepsLeft = c - 1
	Fn9364(m, b, Z, b6, b6, b7)
	a = m.M
	c = m.StepsLeft
	ex = m.G1
	if ex == b7 {
		q = b
		r = f
		s = I
		t = Z
		u = d
		v = h
		w = o
		x = X
		y = Y
		z = aa
		A = n
		B = 3
		goto b
	}
	goto aJ
U:
	aw = I + 1
	b8 = base.B2i32(uint32(aw&255) <= uint32(o))
	if uint32(aw&255) <= uint32(o) {
		I = aw
		b0 = b8
		a2 = aa
		goto J
	}
	b9 = aw
	ca = b8
	goto V
X:
	eA = *(*int32)(unsafe.Add(a, uint32(b+196)))
	cc = base.B2i32(eA == 54)
	if cc == 0 {
		goto aK
	}
	ce = cc
	cf = a6
aL:
	a8 = ce
	a9 = cf
	goto Y
aK:
	eB = *(*int32)(unsafe.Add(a, uint32(b+288)))
	a7 = eB + 28
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	cd = eC | 64
	*(*uint8)(unsafe.Add(a, uint32(a7))) = uint8(cd)
	ce = a7
	cf = cd
	goto aL
Z:
	m.StepsLeft = c - 1
	eE = Fn9519(m, b, f, h, 0)
	a = m.M
	c = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		q = b
		r = f
		s = a8
		t = a9
		u = d
		v = h
		w = o
		x = ax
		y = ay
		z = az
		A = n
		B = 4
		goto b
	}
	E = eE
	goto aa
ab:
	ba = d + 16
	aA = *(*int32)(unsafe.Add(a, uint32(ba)))
	eH = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if !(uint32(aA) < uint32(eH)) {
		aB = b + 16
		bb = aA
		aC = ba
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = aA + 1
	eI = *(*int32)(unsafe.Add(a, uint32(d+24)))
	*(*int32)(unsafe.Add(a, uint32(eI+aA<<2))) = E
	j = E
	goto a
ad:
	eK = m.G1
	if eK == 2 {
		goto aM
	}
	bd = aB
	J = aC
	be = E
aN:
	eS = m.G1
	eT = m.G1
	if eT == 2 {
		goto aO
	}
	cg = 0
aP:
	if base.B2i32(eS == 0)|base.B2i32(cg == 0) != 0 {
		goto aQ
	}
aR:
	e1 = m.G1
	if e1 == 0 {
		goto aS
	}
g:
	fc = m.G1
	if fc == 1 {
		q = aB
		r = bb
		s = E
		t = aC
		u = d
		v = h
		w = o
		x = ax
		y = ay
		z = az
		A = n
		B = 5
		goto b
	}
	goto ae
aM:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 12
	eO = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(eO)))
	eP = *(*int32)(unsafe.Add(a, uint32(bc)))
	eQ = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	bd = eP
	J = eQ
	be = eR
	goto aN
aT:
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = 0
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 4
	e8 = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bd
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = be
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 12
	goto g
aO:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 4
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	cg = eZ
	goto aP
aQ:
	ch = 1
	m.StepsLeft = c - 1
	Fn9252(m, bd, J, ch)
	a = m.M
	c = m.StepsLeft
	e0 = m.G1
	if e0 == ch {
		goto aT
	}
	goto aR
aS:
	ci = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ci + 1
	e2 = *(*int32)(unsafe.Add(a, uint32(J+8)))
	*(*int32)(unsafe.Add(a, uint32(e2+ci<<2))) = be
	goto g
ag:
	ff = *(*int32)(unsafe.Add(a, uint32(p+472)))
	if uint32(ff) < 2 {
		j = K
		goto a
	}
	fg = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	aD = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	if fg-aD != 2 {
		j = K
		goto a
	}
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if fh != 105 {
		j = K
		goto a
	}
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(aD+1))))
	if fi != 116 {
		j = K
		goto a
	}
	ck = p + 28
	fj = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = fj + 1
	*(*int32)(unsafe.Add(a, uint32(ck))) = cl
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 2
	fk = *(*int32)(unsafe.Add(a, uint32(p+172)))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aD - fk
	fl = *(*int32)(unsafe.Add(a, uint32(p)))
	gE = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(l))) = gE
	aE = cl
	aF = fl
	goto ah
ai:
	fn = m.G1
	if fn == 2 {
		goto aU
	}
	aG = aF
	cm = e
	bk = aE
	bl = l
	bm = e
aV:
	fx = m.G1
	if fx == 2 {
		goto aW
	}
	cn = e
aX:
	fE = m.G1
	if fE == 0 {
		goto aY
	}
	F = cm
	cp = e
aZ:
	fF = m.G1
	if fF == 0 {
		goto a0
	}
a1:
	fH = m.G1
	cs = 0
	if base.B2i32(fH == cs)|base.B2i32(cn == cs) != 0 {
		goto a2
	}
	ct = F
a3:
	L = ct
a4:
	fK = m.G1
	if fK == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fV = m.G1
	if fV == 1 {
		q = p
		r = ab
		s = aE
		t = aF
		u = d
		v = h
		w = bg
		x = bh
		y = bi
		z = bj
		A = n
		B = 6
		goto b
	}
	N = cu
	goto aj
aU:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 20
	fr = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(fr)))
	fs = *(*int32)(unsafe.Add(a, uint32(ac)))
	ft = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	fu = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	fv = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	fw = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	aG = fs
	cm = fv
	bk = fw
	bl = fu
	bm = ft
	goto aV
a6:
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = 0
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 4
	fR = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aG
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = bl
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = F
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 20
	cu = 0
	goto h
aW:
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA - 4
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	cn = fD
	goto aX
aY:
	co = *(*int32)(unsafe.Add(a, uint32(aG)))
	F = co
	cp = base.B2i32(co == 0)
	goto aZ
a0:
	if cp != 0 {
		goto i
	}
	fG = *(*int32)(unsafe.Add(a, uint32(F+4)))
	bn = *(*int32)(unsafe.Add(a, uint32(F+8)))
	cq = fG - bn
	cr = F + bn
	aH = (-12 - cr) & 3
	if uint32(cq) < uint32(aH) {
		goto i
	}
	if !(uint32(cq-aH) < 16) {
		*(*int32)(unsafe.Add(a, uint32(F+8))) = aH + bn + 16
		L = aH + (cr + 12)
		goto a4
	}
i:
	goto a1
a2:
	m.StepsLeft = c - 1
	fI = Fn9182(m, aG, 16, 4)
	a = m.M
	c = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		goto a6
	}
	ct = fI
	goto a3
a5:
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = bk
	*(*uint16)(unsafe.Add(a, uint32(L)+2)) = uint16(bm)
	fL = 89
	*(*uint16)(unsafe.Add(a, uint32(L))) = uint16(fL)
	gF = *(*int64)(unsafe.Add(a, uint32(bl)))
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = gF
	cu = L
	goto h
ak:
	bo = d + 16
	aI = *(*int32)(unsafe.Add(a, uint32(bo)))
	fX = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if !(uint32(aI) < uint32(fX)) {
		bp = p + 16
		cv = aI
		bq = bo
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = aI + 1
	fY = *(*int32)(unsafe.Add(a, uint32(d+24)))
	*(*int32)(unsafe.Add(a, uint32(fY+aI<<2))) = N
	j = N
	goto a
am:
	f0 = m.G1
	if f0 == 2 {
		goto a7
	}
	bs = bp
	O = bq
	bt = N
a8:
	f8 = m.G1
	f9 = m.G1
	if f9 == 2 {
		goto a9
	}
	cw = 0
ba:
	if base.B2i32(f8 == 0)|base.B2i32(cw == 0) != 0 {
		goto bb
	}
bc:
	gh = m.G1
	if gh == 0 {
		goto bd
	}
j:
	gt = m.G1
	if gt == 1 {
		q = bp
		r = cv
		s = N
		t = bq
		u = d
		v = h
		w = bg
		x = bh
		y = bi
		z = bj
		A = n
		B = 7
		goto b
	}
	goto an
a7:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 12
	f4 = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(f4)))
	f5 = *(*int32)(unsafe.Add(a, uint32(br)))
	f6 = *(*int32)(unsafe.Add(a, uint32(br)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(br)+8))
	bs = f5
	O = f6
	bt = f7
	goto a8
be:
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = 0
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 4
	gp = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bs
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = bt
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 12
	goto j
a9:
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc - 4
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	cw = gf
	goto ba
bb:
	cx = 1
	m.StepsLeft = c - 1
	Fn9252(m, bs, O, cx)
	a = m.M
	c = m.StepsLeft
	gg = m.G1
	if gg == cx {
		goto be
	}
	goto bc
bd:
	cy = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = cy + 1
	gi = *(*int32)(unsafe.Add(a, uint32(O+8)))
	*(*int32)(unsafe.Add(a, uint32(gi+cy<<2))) = bt
	goto j
ao:
	m.G0 = l + 16
	m.StepsLeft = c
	return j
}
func Fn9668(m *base.Module, l0 int32) {
	base.Wasm_trap_unreachable()
	for {
	}
}
