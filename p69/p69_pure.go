package p69

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p59"
	"unsafe"
)

func Fn99(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	ln = Fn4548(m, dW)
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
	lr = Fn4431(m, cv, cu, 5, bP)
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
	lw = Fn4431(m, cw, cu, 8197, 24)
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
	lA = Fn4586(m, bi, hl)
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
	lS = Fn3566(m, aX, cx)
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
	ek = 16812564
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
	Fn109(m, ek, el, em, hX)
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
	ev = 16812503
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
	Fn109(m, ev, ew, ex, h4)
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
	eG = 16816558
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
	Fn109(m, eG, eH, eI, it)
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
	eL = 16816613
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
	Fn109(m, eL, eM, eN, iv)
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
	eQ = 16816473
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
	Fn109(m, eQ, eR, eS, ix)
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
	eY = 16816519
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
	Fn109(m, eY, eZ, e0, iz)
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
	e9 = 16812598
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
	Fn109(m, e9, fa, fb, iD)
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
	fj = 16812598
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
	Fn109(m, fj, fk, fl, iF)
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
	ft = 16812598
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
	Fn109(m, ft, fu, fv, iH)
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
	fD = 16812535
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
	Fn109(m, fD, fE, fF, iJ)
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
	Fn7530(m, ay, dj)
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
	r9 = Fn7482(m, 18697976, dl, iS)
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
	Fn3982(m, 16846666, 0)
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
	Fn3982(m, 16846666, 0)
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
	sP = Fn7495(m, dn)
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
	gG = 16816473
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
	Fn98(m, gG, gH, jB)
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
func Fn440(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, ho, hp, hq, hr, hs, w, ht, hu, hv, hw, hx, hy, hz, hA, hB int32
	var hC, hD, hE, hF, X, I, J, A, x, da, eH, bB, am, P, eI, K int32
	var eJ, hG, hH, hI, hJ, hK, hL, hM, c, hN, hO, bC, eK, bD, z, D int32
	var hP, eL, eM, eN, db, hQ, aK, bE, hR, eO, hS, eP, hT, hU, dc, hV int32
	var bF, hW, eQ, hX, eR, hY, eS, Q, bG, eT, hZ, eU, dd, aL, h0, bH int32
	var h1, an, E, eV, eW, aM, bI, eX, h2, h3, bJ, eY, h4, bK, bL, bM int32
	var Y, eZ, e0, h5, h6, e1, bN, ao, aN, de, bO, ap, aO, h7, aq, Z int32
	var aP, e2, e3, e4, e5, df, e6, ar, e7, h8, aQ, bP, e8, h9, dg, ia int32
	var dh, bQ, bR, di, e9, fa, bS, aR, bT, dj, bU, bV, ib, dk, ic, id int32
	var ie, ig, ih, bW, ii, ij, ik, il, bX, dl, fb, fc, im, in, io, ip int32
	var iq, ir, is, fd, it, iu, iv, dm, dn, iw, fe, ix, iy, ff, iz, iA int32
	var iB, iC, iD, iE, iF, bY, iG, iH, iI, fg, iJ, do, iK, bZ, b0, b1 int32
	var b2, b3, b4, iL, fh, fi, fj, B, aS, R, as, S, at, T, aT, U int32
	var iM, fk, fl, fm, iN, fn, iO, iP, dp, b5, dq, dr, aa, F, ds, r int32
	var b6, iQ, fo, iR, b7, iS, fp, iT, iU, fq, fr, fs, iV, aU, b8, b9 int32
	var ft, iW, aV, dt, aW, au, ca, fu, fv, fw, cb, iX, du, av, fx, cc int32
	var iY, fy, dv, fz, dw, fA, fB, fC, aw, cd, aX, ab, V, ac, ax, ce int32
	var iZ, dx, cf, i0, ay, i1, i2, i3, i4, i5, ad, i6, i7, i8, i9, ja int32
	var jb, jc, dy, aY, dz, fD, fE, cg, ch, jd, je, jf, jg, jh, ji, jj int32
	var ci, jk, jl, fF, cj, ck, jm, jn, cl, jo, fG, fH, jp, jq, aZ, jr int32
	var fI, cm, js, fJ, jt, fK, ju, az, jv, fL, jw, fM, dA, dB, jx, jy int32
	var jz, dC, jA, dD, dE, dF, dG, dH, jB, jC, jD, jE, jF, jG, ae, jH int32
	var jI, jJ, fN, jK, fO, aA, a0, a1, jL, fP, jM, dI, jN, cn, jO, jP int32
	var jQ, jR, jS, a2, jT, jU, jV, jW, jX, co, cp, a3, fQ, fR, jY, jZ int32
	var j0, j1, j2, j3, j4, dJ, j5, j6, dK, fS, dL, dM, j7, fT, fU, j8 int32
	var j9, a4, ka, dN, kb, kc, fV, kd, ke, kf, fW, fX, fY, fZ, kg, kh int32
	var ki, kj, kk, kl, a5, km, kn, ko, f0, kp, a6, kq, dO, kr, f1, f2 int32
	var f3, ks, kt, a7, ku, f4, kv, kw, kx, dP, ky, dQ, kz, kA, cq, kB int32
	var kC, kD, f5, s, cr, af, W, t, u, q, v, C, kE, cs, kF, kG int32
	var a8, kH, f6, kI, kJ, kK, dR, kL, dS, kM, kN, ct, kO, kP, kQ, f7 int32
	var f8, kR, cu, kS, f9, kT, kU, cv, a9, kV, dT, ba, cw, kW, ga, gb int32
	var cx, kX, cy, dU, kY, gc, dV, dW, gd, ge, cz, bb, cA, L, aB, kZ int32
	var dX, cB, k0, aC, k1, k2, k3, k4, k5, ag, k6, k7, k8, k9, la, lb int32
	var lc, dY, bc, dZ, gf, gg, cC, cD, ld, le, lf, lg, lh, li, lj, cE int32
	var lk, ll, gh, cF, cG, lm, ln, cH, lo, gi, gj, lp, lq, bd, lr, gk int32
	var cI, ls, gl, lt, gm, lu, aD, lv, gn, lw, gp, d0, d1, lx, ly, lz int32
	var d2, lA, d3, d4, d5, d6, d7, lB, lC, lD, lE, lF, lG, ah, lH, lI int32
	var lJ, gq, lK, gr, aE, gs, be, lL, gt, gu, gv, lM, d8, bf, lN, cJ int32
	var lO, lP, lQ, lR, lS, bg, lT, lU, lV, lW, lX, cK, cL, bh, gw, gx int32
	var lY, lZ, l5, l6, l7, l8, l9, d9, ma, mb, ea, gy, eb, ec, mc, gz int32
	var gA, md, me, bi, mf, ed, mg, mh, gB, mi, mj, mk, gC, gD, gE, gF int32
	var ml, mm, mn, mo, mp, mq, bj, mr, ms, mt, gG, mu, bk, mv, ee, mw int32
	var gH, gI, gJ, mx, my, bl, mz, gK, mA, mB, mC, ef, mD, eg, mE, mF int32
	var cM, mG, mH, mI, gL, cN, aF, ai, aj, N, G, mJ, cO, mK, gM, mL int32
	var mM, cP, cQ, gN, cR, bm, mN, gO, gP, eh, cS, ei, mO, gQ, ej, ek int32
	var gR, gS, bn, cT, O, cU, aG, mP, gT, cV, mQ, aH, mR, mS, mT, mU int32
	var mV, ak, mW, mX, mY, mZ, m0, m1, m2, el, bo, em, gU, gV, cW, cX int32
	var m3, m4, m5, m6, m7, m8, m9, cY, na, nb, gW, cZ, c0, nc, nd, c1 int32
	var ne, gX, gY, nf, ng, bp, nh, gZ, c2, ni, g0, nj, g1, nk, aI, nl int32
	var g2, nm, g3, en, eo, nn, no, np, ep, nq, eq, er, es, et, eu, nr int32
	var ns, nt, nu, nv, nw, al, nx, ny, nz, g4, nA, g5, aJ, bq, nB, g6 int32
	var nC, ev, nD, c3, nE, nF, nG, nH, nI, br, nJ, nK, nL, nM, nN, c4 int32
	var c5, bs, g7, g8, nO, nP, nQ, nR, nS, nT, nU, ew, nV, nW, ex, g9 int32
	var ey, ez, nX, ha, hb, nY, nZ, bt, n0, eA, n1, n2, hc, n3, n4, n5 int32
	var hd, he, hf, hg, n6, n7, n8, n9, oa, ob, bu, oc, od, oe, hh, of int32
	var bv, og, eB, oh, hi, hj, hk, oi, oj, bw, ok, hl, ol, om, on, eC int32
	var oo, eD, op, oq, c6, or, os, ot, hm, c7, c8, bx, by, bz, ou, c9 int32
	var ov, ow, bA, ox, hn, oy, oz, oA, eE, oB, eF, oC, oD, eG, oE, oF int32
	var oG, oH, d, e, f, g, h, i, j, k, l, n, o, p, oI, oJ int32
	var oK, oL, oM, oN, y, oO, oP, oQ int32
	_ = oF
	H = 0
	ho = m.G1
	if ho == 2 {
		goto J
	}
	X = l0
	I = l1
	J = l2
	A = l3
	x = l4
	da = H
	eH = H
	bB = H
	am = H
	P = H
	eI = H
	K = H
	eJ = H
K:
	hG = m.G1
	if hG == 2 {
		goto L
	}
	c = H
M:
	hN = m.G1
	if hN == 0 {
		goto N
	}
	bD = eH
	z = eI
	D = eJ
O:
	hP = m.G1
	if hP == 0 {
		goto P
	}
	aK = da
	bE = bD
Q:
	hR = m.G1
	if aK != 0 {
		goto R
	}
	eO = 1
S:
	if eO != 0 {
		goto T
	}
	bF = aK
U:
	hW = m.G1
	if base.B2i32(hW == 0)|base.B2i32(c == 1) != 0 {
		goto V
	}
	eS = J
W:
	Q = eS
	bG = bF
	eT = bE
X:
	hZ = m.G1
	if hZ == 0 {
		goto Y
	}
	dd = eT
	aL = bB
Z:
	h0 = m.G1
	if h0 == 0 {
		goto aa
	}
	bN = I
	ao = Q
	aN = A
	de = bG
	bO = dd
	ap = aL
	aO = am
ab:
	h7 = m.G1
	if h7 == 0 {
		goto ac
	}
	bS = bN
	aR = ao
	bT = de
	dj = bO
	bU = P
	bV = K
ad:
	ib = m.G1
	if base.B2i32(ib == 0)|base.B2i32(c == 2) != 0 {
		goto ae
	}
	do = dj
af:
	iK = m.G1
	if iK == 0 {
		goto ag
	}
	bZ = bS
	b0 = aR
	b1 = bT
	b2 = do
	b3 = bU
	b4 = bV
c:
	iL = m.G1
	if iL == 0 {
		goto ah
	}
	fh = bZ
	fi = aN
	fj = b2
ai:
	B = fh
	aS = b0
	R = fi
	as = b1
	S = fj
	at = ap
	T = aO
	aT = b3
	U = b4
b:
	iM = m.G1
	if iM == 0 {
		goto aj
	}
	aa = B
	F = aS
	ds = R
	r = S
	b6 = at
ak:
	iQ = m.G1
	if iQ == 0 {
		goto al
	}
	aw = aa
	cd = F
	aX = ds
	ab = as
	V = b6
	ac = T
	ax = aT
	ce = U
am:
	iZ = m.G1
	if iZ == 0 {
		goto an
	}
	cf = ce
ao:
	i0 = m.G1
	if base.B2i32(i0 == 0)|base.B2i32(c == 3) != 0 {
		goto ap
	}
	fO = aX
aq:
	aA = fO
	a0 = cf
	a1 = D
ar:
	jL = m.G1
	if jL == 0 {
		goto as
	}
	dI = cd
at:
	jN = m.G1
	if base.B2i32(jN == 0)|base.B2i32(c == 4) != 0 {
		goto au
	}
	a6 = aA
av:
	kq = m.G1
	if kq == 0 {
		goto aw
	}
	a7 = dI
ax:
	ku = m.G1
	if a7 != 0 {
		goto ay
	}
	f4 = 1
az:
	if f4 != 0 {
		goto aA
	}
	dQ = a7
aB:
	kz = m.G1
	if kz == 0 {
		goto aC
	}
	cq = dQ
aD:
	kB = m.G1
	if base.B2i32(kB == 0)|base.B2i32(c == 6) != 0 {
		goto aE
	}
	f5 = cq
aF:
	s = aw
	cr = f5
	af = a6
	W = ab
	t = V
	u = ac
	q = ax
	v = a0
	C = a1
d:
	kE = m.G1
	if kE != 0 {
		goto aG
	}
	cs = base.B2i32(x == 0)
aH:
	kF = m.G1
	if kF == 0 {
		goto aI
	}
	a8 = cs
aJ:
	kH = m.G1
	if a8 != 0 {
		goto aK
	}
	f6 = 1
aL:
	if f6 != 0 {
		goto aM
	}
	dS = a8
aN:
	kM = m.G1
	if kM == 0 {
		goto aO
	}
	ct = dS
aP:
	kO = m.G1
	if base.B2i32(kO == 0)|base.B2i32(c == 8) != 0 {
		goto aQ
	}
	f7 = ct
aR:
	f8 = f7
aS:
	kR = m.G1
	if kR != 0 {
		goto aT
	}
	cu = base.B2i32(r == 2)
aU:
	kS = m.G1
	if kS == 0 {
		goto aV
	}
	cz = cu
	bb = af
	cA = x
	L = W
	aB = r
aW:
	kZ = m.G1
	if kZ == 0 {
		goto aX
	}
	cB = cA
aY:
	k0 = m.G1
	if base.B2i32(k0 == 0)|base.B2i32(c == 9) != 0 {
		goto aZ
	}
	gr = bb
a0:
	aE = gr
	gs = cB
	be = C
a1:
	lL = m.G1
	if lL == 0 {
		goto a2
	}
	d8 = cz
	bf = gs
a3:
	lN = m.G1
	if base.B2i32(lN == 0)|base.B2i32(c == 10) != 0 {
		goto a4
	}
	bk = aE
a5:
	mv = m.G1
	if mv == 0 {
		goto a6
	}
	bl = d8
a7:
	mz = m.G1
	if bl != 0 {
		goto a8
	}
	gK = 1
a9:
	if gK != 0 {
		goto ba
	}
	eg = bl
bb:
	mE = m.G1
	if mE == 0 {
		goto bc
	}
	cM = eg
bd:
	mG = m.G1
	if base.B2i32(mG == 0)|base.B2i32(c == 12) != 0 {
		goto be
	}
	gL = cM
bf:
	cN = gL
	aF = bk
	ai = bf
	aj = L
	N = aB
	G = be
e:
	mJ = m.G1
	if mJ != 0 {
		goto bg
	}
	cO = base.B2i32(s == 2)
bh:
	mK = m.G1
	if mK == 0 {
		goto bi
	}
	bn = s
	cT = cO
	O = aF
	cU = ai
	aG = aj
bj:
	mP = m.G1
	if mP == 0 {
		goto bk
	}
	cV = cU
bl:
	mQ = m.G1
	if base.B2i32(mQ == 0)|base.B2i32(c == 13) != 0 {
		goto bm
	}
	g5 = bn
bn:
	aJ = g5
	bq = cV
bo:
	nB = m.G1
	if nB == 0 {
		goto bp
	}
	ev = cT
bq:
	nD = m.G1
	if base.B2i32(nD == 0)|base.B2i32(c == 14) != 0 {
		goto br
	}
	bv = aJ
bs:
	og = m.G1
	if og == 0 {
		goto bt
	}
	bw = ev
bu:
	ok = m.G1
	if bw != 0 {
		goto bv
	}
	hl = 1
bw:
	if hl != 0 {
		goto bx
	}
	eD = bw
by:
	op = m.G1
	if op == 0 {
		goto bz
	}
	c6 = eD
bA:
	or = m.G1
	if base.B2i32(or == 0)|base.B2i32(c == 16) != 0 {
		goto bB
	}
	hm = bv
bC:
	c7 = hm
	c8 = c6
	bx = O
	by = bq
	bz = aG
f:
	ou = m.G1
	if ou != 0 {
		goto bD
	}
	c9 = base.B2i32(q == 2)
bE:
	ov = m.G1
	if ov == 0 {
		goto bF
	}
	bA = c8
bG:
	ox = m.G1
	if bA != 0 {
		goto bH
	}
	hn = 1
bI:
	if hn != 0 {
		goto bJ
	}
	eF = bA
bK:
	oC = m.G1
	if oC == 0 {
		goto bL
	}
	eG = c9
bM:
	oE = m.G1
	if base.B2i32(oE == 0)|base.B2i32(c == 18) != 0 {
		goto bN
	}
k:
	oH = m.G1
	if oH == 0 {
		goto bO
	}
bP:
	m.StepsLeft = b
	return
J:
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr - 52
	hs = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(hs)))
	ht = *(*int32)(unsafe.Add(a, uint32(w)))
	hu = *(*int32)(unsafe.Add(a, uint32(w)+8))
	hv = *(*int32)(unsafe.Add(a, uint32(w)+12))
	hw = *(*int32)(unsafe.Add(a, uint32(w)+16))
	hx = *(*int32)(unsafe.Add(a, uint32(w)+20))
	hy = *(*int32)(unsafe.Add(a, uint32(w)+24))
	hz = *(*int32)(unsafe.Add(a, uint32(w)+28))
	hA = *(*int32)(unsafe.Add(a, uint32(w)+32))
	hB = *(*int32)(unsafe.Add(a, uint32(w)+36))
	hC = *(*int32)(unsafe.Add(a, uint32(w)+40))
	hD = *(*int32)(unsafe.Add(a, uint32(w)+44))
	hE = *(*int32)(unsafe.Add(a, uint32(w)+48))
	hF = *(*int32)(unsafe.Add(a, uint32(w)+4))
	X = ht
	I = hF
	J = hu
	A = hv
	x = hw
	da = hx
	eH = hy
	bB = hz
	am = hA
	P = hB
	eI = hC
	K = hD
	eJ = hE
	goto K
a:
	oI = m.G2
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	*(*int32)(unsafe.Add(a, uint32(oJ))) = p
	oK = m.G2
	oL = m.G2
	oM = *(*int32)(unsafe.Add(a, uint32(oL)))
	*(*int32)(unsafe.Add(a, uint32(oK))) = oM + 4
	oN = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(oN)))
	*(*int32)(unsafe.Add(a, uint32(y))) = X
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+40)) = z
	*(*int32)(unsafe.Add(a, uint32(y)+44)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+48)) = o
	oO = m.G2
	oP = m.G2
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	*(*int32)(unsafe.Add(a, uint32(oO))) = oQ + 52
	m.StepsLeft = b
	return
L:
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ - 4
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	c = hM
	goto M
N:
	hO = m.G0
	bC = hO - 16
	m.G0 = bC
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = eK
	bD = base.B2i32(J == eK)
	z = bC
	D = bC
	goto O
P:
	if bD != 0 {
		db = bD
		goto l
	}
	eL = J & 3
	if eL != 0 {
		db = eL
		goto l
	}
	eM = *(*int32)(unsafe.Add(a, uint32(J)))
	eN = base.B2i32(eM&31 == 5)
	if eM&31 == 5 {
		Q = J
		bG = da
		eT = eN
		goto X
	}
	db = eN
l:
	hQ = *(*int32)(unsafe.Add(a, _consts[5]))
	aK = hQ
	bE = db
	goto Q
R:
	eO = hR
	goto S
T:
	hS = m.G1
	eP = 0
	if base.B2i32(hS == eP)|base.B2i32(c == eP) != 0 {
		goto bQ
	}
	dc = aK
bR:
	hV = m.G1
	if hV == 0 {
		goto bS
	}
bT:
	bF = dc
	goto U
bQ:
	m.StepsLeft = b - 1
	hT = Fn7908(m, 16810978, 4)
	a = m.M
	b = m.StepsLeft
	hU = m.G1
	if hU == 1 {
		d = I
		e = J
		f = A
		g = x
		h = aK
		i = bE
		j = bB
		k = am
		l = P
		n = K
		o = D
		p = 0
		goto a
	}
	dc = hT
	goto bR
bS:
	*(*int32)(unsafe.Add(a, _consts[5])) = dc
	goto bT
V:
	eQ = 0
	m.StepsLeft = b - 1
	hX = Fn8594(m, J, bF, eQ, eQ)
	a = m.M
	b = m.StepsLeft
	eR = 1
	hY = m.G1
	if hY == eR {
		d = I
		e = J
		f = A
		g = x
		h = bF
		i = bE
		j = bB
		k = am
		l = P
		n = K
		o = D
		p = eR
		goto a
	}
	eS = hX
	goto W
Y:
	eU = 2
	dd = base.B2i32(I == eU)
	aL = eU
	goto Z
aa:
	if dd == 0 {
		goto bU
	}
	bH = 2
	h1 = base.B2i32(A == bH)
	if A == bH {
		B = Q
		aS = A
		R = bH
		as = h1
		S = bH
		at = aL
		T = am
		aT = P
		U = K
		goto b
	}
	an = Q
	E = A
	eV = aL
	eW = am
bV:
	aM = 2
	bI = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if aM < bI {
		goto bW
	}
	if bI <= 0 {
		goto bX
	}
	eX = E + 16
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	if h2&32 != 0 {
		goto bY
	}
	bJ = eX
bZ:
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	h4 = base.B2i32(eY != 39)
	if eY != 39 {
		B = an
		aS = h4
		R = aM
		as = bJ
		S = E
		at = an
		T = E
		aT = P
		U = K
		goto b
	}
	bK = aM
	bL = bJ
	bM = an
	Y = E
g:
	eZ = Y + 16
	e0 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+1)))
	if h5&32 != 0 {
		goto b0
	}
	e1 = eZ
b1:
	bN = e0
	ao = e1
	aN = bK
	de = bL
	bO = base.B2i32(e0 <= 0)
	ap = bM
	aO = Y
	goto ab
bU:
	if Q == 2 {
		goto b2
	}
	if A == 2 {
		an = I
		E = Q
		eV = Q
		eW = I
		goto bV
	}
	bK = A
	bL = bG
	bM = Q
	Y = I
	goto g
b2:
	bK = A
	bL = bG
	bM = aL
	Y = I
	goto g
bW:
	bK = aM
	bL = bI
	bM = an
	Y = E
	goto g
bX:
	B = an
	aS = E
	R = aM
	as = bI
	S = E
	at = eV
	T = eW
	aT = P
	U = K
	goto b
bY:
	h3 = *(*int32)(unsafe.Add(a, uint32(eX)))
	bJ = h3
	goto bZ
b0:
	h6 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = h6
	goto b1
ac:
	if bO != 0 {
		bZ = bN
		b0 = ao
		b1 = de
		b2 = bO
		b3 = P
		b4 = K
		goto c
	}
	aq = bN + ao
	Z = ao
	aP = ao
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	e3 = e2 - 43
	switch e3 {
	case 0, 2:
		goto b4
	default:
	}
	if 245 < uint32((e2-58)&255) {
		ar = Z
		goto m
	}
	e4 = 1
	e5 = aP + e4
	df = Z + e4
	e6 = base.B2i32(uint32(aq) <= uint32(df))
	if e6 == 0 {
		Z = df
		aP = e5
		goto b3
	}
	bZ = e6
	b0 = df
	b1 = e5
	b2 = e3
	b3 = aq
	b4 = K
	goto c
m:
	e7 = 0
	h8 = base.B2i32(uint32(aq) <= uint32(ar))
	if uint32(aq) <= uint32(ar) {
		dh = e7
		bQ = aq
		bR = h8
		goto n
	}
	aQ = aq - ar
	bP = e7
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(bP+ar))))
	h9 = base.B2i32(9 < uint32((e8-48)&255))
	if 9 < uint32((e8-48)&255) {
		dh = bP
		bQ = aQ
		bR = h9
		goto n
	}
	dg = bP + 1
	ia = base.B2i32(aQ != dg)
	if aQ != dg {
		bP = dg
		goto b5
	}
	dh = aQ
	bQ = aQ
	bR = ia
n:
	di = dh + ar
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(di))))
	fa = base.B2i32(e9 == 0)
	if e9 == 0 {
		bZ = di
		b0 = Z
		b1 = aP
		b2 = fa
		b3 = bQ
		b4 = bR
		goto c
	}
	bS = di - aP
	aR = Z
	bT = aP
	dj = fa
	bU = bQ
	bV = bR
	goto ad
b4:
	ar = Z + 1
	goto m
ae:
	dk = 0
	ic = m.G1
	if ic == 2 {
		goto b6
	}
	bX = aR
	dl = bS
	fb = dk
	fc = dk
b7:
	im = m.G1
	if im == 2 {
		goto b8
	}
	fd = dk
b9:
	it = m.G1
	if it == 0 {
		goto ca
	}
	dm = fb
	dn = fc
cb:
	iw = m.G1
	fe = 0
	if base.B2i32(iw == fe)|base.B2i32(fd == fe) != 0 {
		goto cc
	}
	ff = bX
cd:
	iz = m.G1
	if iz == 0 {
		goto ce
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	iJ = m.G1
	if iJ == 1 {
		d = bS
		e = aR
		f = aN
		g = x
		h = bT
		i = dj
		j = ap
		k = aO
		l = bU
		n = bV
		o = D
		p = 2
		goto a
	}
	do = fg
	goto af
b6:
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig - 16
	ih = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(ih)))
	ii = *(*int32)(unsafe.Add(a, uint32(bW)))
	ij = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	ik = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	il = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	bX = ii
	dl = ij
	fb = il
	fc = ik
	goto b7
cf:
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = 0
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE + 4
	iF = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = bX
	*(*int32)(unsafe.Add(a, uint32(bY)+4)) = dl
	*(*int32)(unsafe.Add(a, uint32(bY)+8)) = dn
	*(*int32)(unsafe.Add(a, uint32(bY)+12)) = dm
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI + 16
	fg = 0
	goto o
b8:
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip - 4
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	fd = is
	goto b9
ca:
	iu = *(*int32)(unsafe.Add(a, _consts[6]))
	iv = *(*int32)(unsafe.Add(a, _consts[0]))
	dm = iv
	dn = iu
	goto cb
cc:
	m.StepsLeft = b - 1
	ix = Fn7496(m, dm, bX, dl, dn)
	a = m.M
	b = m.StepsLeft
	iy = m.G1
	if iy == 1 {
		goto cf
	}
	ff = ix
	goto cd
ce:
	fg = ff
	goto o
ag:
	B = ap
	aS = aR
	R = aN
	as = bT
	S = do
	at = ap
	T = aO
	aT = bU
	U = bV
	goto b
ah:
	fh = ap
	fi = aO
	fj = aN
	goto ai
aj:
	if B == 2 {
		goto cg
	}
	fk = B + 16
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	fm = base.B2i32(fl&32 == 0)
	if fl&32 == 0 {
		goto ch
	}
	iN = *(*int32)(unsafe.Add(a, uint32(fk)))
	fn = iN
ci:
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(fn))))
	if iO == 39 {
		goto p
	}
	iP = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if 3 <= iP {
		goto p
	}
	dp = R
	b5 = S
	dq = B
	dr = fm
q:
	aa = dp
	F = b5
	ds = base.B2i32(b5 == 2)
	r = dq
	b6 = dr
	goto ak
cg:
	dp = R
	b5 = S
	dq = 2
	dr = at
	goto q
p:
	dp = B
	b5 = R
	dq = S
	dr = fm
	goto q
ch:
	fn = fk
	goto ci
al:
	if ds != 0 {
		fq = as
		goto r
	}
	fo = F + 16
	iR = *(*int32)(unsafe.Add(a, uint32(F)))
	b7 = iR & 8192
	if b7 != 0 {
		goto cj
	}
	fp = fo
ck:
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(fp))))
	if iT == 39 {
		goto cl
	}
	iU = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if iU <= 2 {
		fq = b7
		goto r
	}
	aU = aa
	b8 = F
	b9 = b7
s:
	ft = b8 + 16
	if b9 != 0 {
		goto cm
	}
	aV = ft
cn:
	dt = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	if dt <= 0 {
		goto co
	}
	aW = aV + dt
	au = aV
	ca = 0 - aV
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	switch fu - 43 {
	case 0, 2:
		goto cq
	default:
	}
	if 245 < uint32((fu-58)&255) {
		goto cr
	}
	fv = 1
	fw = ca - fv
	cb = au + fv
	iX = base.B2i32(uint32(cb) < uint32(aW))
	if uint32(cb) < uint32(aW) {
		au = cb
		ca = fw
		goto cp
	}
	s = aU
	cr = cb
	af = iX
	W = fw
	t = aW
	u = T
	q = 2
	v = U
	C = D
	goto d
r:
	fr = 2
	fs = base.B2i32(aa != fr)
	if fs == 0 {
		goto cs
	}
	iV = *(*int32)(unsafe.Add(a, uint32(aa)))
	aU = F
	b8 = aa
	b9 = iV & 8192
	goto s
cj:
	iS = *(*int32)(unsafe.Add(a, uint32(fo)))
	fp = iS
	goto ck
cl:
	aU = aa
	b8 = F
	b9 = b7
	goto s
cs:
	s = F
	cr = F
	af = fs
	W = fq
	t = b6
	u = T
	q = fr
	v = U
	C = D
	goto d
cm:
	iW = *(*int32)(unsafe.Add(a, uint32(ft)))
	aV = iW
	goto cn
co:
	s = aU
	cr = aV
	af = dt
	W = b9
	t = b6
	u = T
	q = 2
	v = U
	C = D
	goto d
t:
	if uint32(av) < uint32(aW) {
		goto ct
	}
	dw = av
	fA = du
cu:
	fB = ca + dw
	fC = fB + 1
	aw = aU
	cd = au
	aX = fC
	ab = ca
	V = fB
	ac = dw
	ax = fA
	ce = base.B2i32(1023 < uint32(fC))
	goto am
cq:
	du = 0
	av = au + 1
	goto t
cr:
	du = 2
	av = au
	goto t
ct:
	fx = aW - av
	cc = 0
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(cc+av))))
	if 9 < uint32((iY-48)&255) {
		dv = cc
		goto cw
	}
	fy = cc + 1
	if fx != fy {
		cc = fy
		goto cv
	}
	dv = fx
cw:
	if uint32(dv) <= 2 {
		goto cx
	}
	fz = 0
cy:
	dw = dv + av
	fA = fz
	goto cu
cx:
	fz = du
	goto cy
an:
	if ce != 0 {
		cf = z + 12
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = 0
	dx = D - (aX+15)&-16
	m.G0 = dx
	aA = dx
	a0 = ce
	a1 = dx
	goto ar
ap:
	ay = 0
	i1 = m.G1
	if i1 == 2 {
		goto cz
	}
	dy = cf
	aY = aX
	dz = ay
	fD = ay
	fE = ay
	cg = ay
	ch = ay
cA:
	jd = m.G1
	if jd == 2 {
		goto cB
	}
	ci = ay
cC:
	jk = m.G1
	if jk == 0 {
		goto cD
	}
	cj = fD
	ck = fE
cE:
	jm = m.G1
	if jm == 0 {
		goto cF
	}
	cl = dy
cG:
	jo = m.G1
	fG = 0
	if base.B2i32(jo == fG)|base.B2i32(ci == fG) != 0 {
		goto cH
	}
cI:
	jq = m.G1
	if jq == 0 {
		goto cJ
	}
	aZ = cl
cK:
	jr = m.G1
	if jr == 0 {
		goto cL
	}
	cm = cj
cM:
	js = m.G1
	if base.B2i32(js == 0)|base.B2i32(ci == 1) != 0 {
		goto cN
	}
	az = cm
cO:
	jv = m.G1
	if jv == 0 {
		goto cP
	}
	dA = cg
	dB = ch
cQ:
	jx = m.G1
	if base.B2i32(jx == 0)|base.B2i32(ci == 2) != 0 {
		goto cR
	}
	dC = aZ
cS:
	jA = m.G1
	if jA == 0 {
		goto cT
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	jK = m.G1
	if jK == 1 {
		d = aw
		e = cd
		f = aX
		g = x
		h = ab
		i = r
		j = V
		k = ac
		l = ax
		n = cf
		o = D
		p = 3
		goto a
	}
	fO = fN
	goto aq
cz:
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 - 28
	i5 = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(i5)))
	i6 = *(*int32)(unsafe.Add(a, uint32(ad)))
	i7 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	i8 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	i9 = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	ja = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	jb = *(*int32)(unsafe.Add(a, uint32(ad)+24))
	jc = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	dy = i6
	aY = jc
	dz = i7
	fD = i8
	fE = i9
	cg = ja
	ch = jb
	goto cA
h:
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = dH
	jD = m.G2
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = jF + 4
	jG = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = dD
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = dz
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = dE
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = ck
	*(*int32)(unsafe.Add(a, uint32(ae)+20)) = dF
	*(*int32)(unsafe.Add(a, uint32(ae)+24)) = dG
	jH = m.G2
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = jJ + 28
	fN = 0
	goto u
cB:
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg - 4
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	ci = jj
	goto cC
cD:
	jl = m.G0
	fF = jl - 16
	m.G0 = fF
	cj = base.B2i32(0 <= aY)
	ck = fF
	goto cE
cF:
	if cj != 0 {
		aZ = dy
		goto cK
	}
	jn = *(*int32)(unsafe.Add(a, _consts[7]))
	cl = jn
	goto cG
cH:
	fH = 0
	m.StepsLeft = b - 1
	Fn3962(m, cl, 16964780, fH)
	a = m.M
	b = m.StepsLeft
	jp = m.G1
	if jp == 1 {
		dD = cl
		dE = cj
		dF = cg
		dG = ch
		dH = fH
		goto h
	}
	goto cI
cJ:
	base.Wasm_trap_unreachable()
	for {
	}
cL:
	fI = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ck)+12)) = fI
	cm = fI
	goto cM
cN:
	fJ = 0
	m.StepsLeft = b - 1
	jt = Fn4428(m, cm, fJ, 32794, 1610612736, fJ, 16)
	a = m.M
	b = m.StepsLeft
	fK = 1
	ju = m.G1
	if ju == fK {
		dD = aZ
		dE = cm
		dF = cg
		dG = ch
		dH = fK
		goto h
	}
	az = jt
	goto cO
cP:
	m.StepsLeft = b - 1
	Fn4438(m)
	a = m.M
	b = m.StepsLeft
	fL = az + 12
	jw = 0
	*(*uint8)(unsafe.Add(a, uint32(fL))) = uint8(jw)
	fM = az + 4
	*(*int64)(unsafe.Add(a, uint32(fM))) = 0
	*(*int32)(unsafe.Add(a, uint32(aZ))) = az
	dA = fL
	dB = fM
	goto cQ
cR:
	m.StepsLeft = b - 1
	jy = Fn4561(m, aY)
	a = m.M
	b = m.StepsLeft
	jz = m.G1
	if jz == 1 {
		dD = aZ
		dE = az
		dF = dA
		dG = dB
		dH = 2
		goto h
	}
	dC = jy
	goto cS
cT:
	*(*int32)(unsafe.Add(a, uint32(az+8))) = aY
	*(*int32)(unsafe.Add(a, uint32(dB))) = dC
	*(*uint8)(unsafe.Add(a, uint32(dA))) = uint8(dz)
	m.G0 = ck + 16
	fN = dC
	goto u
as:
	if V != 0 {
		goto cU
	}
cV:
	fP = ab + (aA + ac)
	jM = 0
	*(*uint8)(unsafe.Add(a, uint32(fP))) = uint8(jM)
	dI = fP
	goto at
cU:
	base.MemoryCopy(m, aA, cd, V)
	goto cV
au:
	cn = 0
	jO = m.G1
	if jO == 2 {
		goto cW
	}
	co = aA
	cp = 10
	a3 = cn
	fQ = cn
	fR = cn
cX:
	jY = m.G1
	if jY == 2 {
		goto cY
	}
	dJ = cn
cZ:
	j5 = m.G1
	if j5 == 0 {
		goto c0
	}
	dL = fQ
	dM = fR
c1:
	j7 = m.G1
	fT = 0
	if base.B2i32(j7 == fT)|base.B2i32(dJ == fT) != 0 {
		goto c2
	}
	a4 = cp
c3:
	ka = m.G1
	if ka != 0 {
		goto c4
	}
	dN = base.B2i32(a3 == 0)
c5:
	kb = m.G1
	if kb == 0 {
		goto c6
	}
c7:
	kc = m.G1
	if base.B2i32(kc == 0)|base.B2i32(dJ == 1) != 0 {
		goto c8
	}
c9:
	ke = m.G1
	if ke == 0 {
		goto da
	}
v:
	kf = m.G1
	if kf == 0 {
		goto db
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	kp = m.G1
	if kp == 1 {
		d = aw
		e = dI
		f = aA
		g = x
		h = ab
		i = r
		j = V
		k = ac
		l = ax
		n = a0
		o = a1
		p = 4
		goto a
	}
	a6 = f0
	goto av
cW:
	jP = m.G2
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = jR - 20
	jS = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(jS)))
	jT = *(*int32)(unsafe.Add(a, uint32(a2)))
	jU = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	jV = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	jW = *(*int32)(unsafe.Add(a, uint32(a2)+16))
	jX = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	co = jT
	cp = jX
	a3 = jU
	fQ = jV
	fR = jW
	goto cX
x:
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = fZ
	ki = m.G2
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(ki))) = kk + 4
	kl = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = co
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = fX
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = fY
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = dL
	*(*int32)(unsafe.Add(a, uint32(a5)+16)) = dM
	km = m.G2
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(km))) = ko + 20
	f0 = 0
	goto w
cY:
	jZ = m.G2
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j1 - 4
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	dJ = j4
	goto cZ
c0:
	j6 = m.G0
	dK = j6 - 16
	m.G0 = dK
	if a3 != 0 {
		goto dc
	}
	fS = dK + 12
dd:
	dL = dK
	dM = fS
	goto c1
dc:
	fS = 0
	goto dd
c2:
	fU = 0
	m.StepsLeft = b - 1
	j8 = Fn3250(m, co, -1, dM, fU, cp, 7)
	a = m.M
	b = m.StepsLeft
	j9 = m.G1
	if j9 == 1 {
		fX = cp
		fY = a3
		fZ = fU
		goto x
	}
	a4 = j8
	goto c3
c4:
	dN = a3
	goto c5
c6:
	if dN != 0 {
		goto v
	}
	if a4 != 2 {
		goto v
	}
	goto c7
c8:
	m.StepsLeft = b - 1
	Fn4010(m, co)
	a = m.M
	b = m.StepsLeft
	fV = 1
	kd = m.G1
	if kd == fV {
		fX = a4
		fY = dN
		fZ = fV
		goto x
	}
	goto c9
da:
	base.Wasm_trap_unreachable()
	for {
	}
db:
	m.G0 = dL + 16
	if a4 == 2 {
		goto de
	}
	fW = a4
df:
	f0 = fW
	goto w
de:
	fW = 1
	goto df
aw:
	dO = z + 12
	kr = *(*int32)(unsafe.Add(a, uint32(dO)))
	if kr == 0 {
		goto y
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(dO)))
	f2 = 0
	*(*int32)(unsafe.Add(a, uint32(dO))) = f2
	if f1 == f2 {
		goto y
	}
	f3 = f1 + 4
	ks = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int64)(unsafe.Add(a, uint32(f3))) = 0
	m.StepsLeft = b - 1
	Fn4584(m, ks)
	a = m.M
	b = m.StepsLeft
y:
	kt = *(*int32)(unsafe.Add(a, _consts[8]))
	a7 = kt
	goto ax
ay:
	f4 = ku
	goto az
aA:
	kv = m.G1
	if base.B2i32(kv == 0)|base.B2i32(c == 5) != 0 {
		goto dg
	}
	dP = a7
dh:
	ky = m.G1
	if ky == 0 {
		goto di
	}
dj:
	dQ = dP
	goto aB
dg:
	m.StepsLeft = b - 1
	kw = Fn7908(m, 16831751, 4)
	a = m.M
	b = m.StepsLeft
	kx = m.G1
	if kx == 1 {
		d = aw
		e = a7
		f = a6
		g = x
		h = ab
		i = r
		j = V
		k = ac
		l = ax
		n = a0
		o = a1
		p = 5
		goto a
	}
	dP = kw
	goto dh
di:
	*(*int32)(unsafe.Add(a, _consts[8])) = dP
	goto dj
aC:
	m.StepsLeft = b - 1
	kA = Fn7914(m, dQ)
	a = m.M
	b = m.StepsLeft
	cq = kA
	goto aD
aE:
	m.StepsLeft = b - 1
	kC = Fn4744(m, X, cq, a6)
	a = m.M
	b = m.StepsLeft
	kD = m.G1
	if kD == 1 {
		d = aw
		e = cq
		f = a6
		g = x
		h = ab
		i = r
		j = V
		k = ac
		l = ax
		n = a0
		o = a1
		p = 6
		goto a
	}
	f5 = kC
	goto aF
aG:
	cs = cr
	goto aH
aI:
	if cs != 0 {
		f8 = cs
		goto aS
	}
	kG = *(*int32)(unsafe.Add(a, _consts[9]))
	a8 = kG
	goto aJ
aK:
	f6 = kH
	goto aL
aM:
	kI = m.G1
	if base.B2i32(kI == 0)|base.B2i32(c == 7) != 0 {
		goto dk
	}
	dR = a8
dl:
	kL = m.G1
	if kL == 0 {
		goto dm
	}
dn:
	dS = dR
	goto aN
dk:
	m.StepsLeft = b - 1
	kJ = Fn7908(m, 16907716, 3)
	a = m.M
	b = m.StepsLeft
	kK = m.G1
	if kK == 1 {
		d = s
		e = a8
		f = af
		g = x
		h = W
		i = r
		j = t
		k = u
		l = q
		n = v
		o = C
		p = 7
		goto a
	}
	dR = kJ
	goto dl
dm:
	*(*int32)(unsafe.Add(a, _consts[9])) = dR
	goto dn
aO:
	m.StepsLeft = b - 1
	kN = Fn7914(m, dS)
	a = m.M
	b = m.StepsLeft
	ct = kN
	goto aP
aQ:
	m.StepsLeft = b - 1
	kP = Fn4744(m, X, ct, 6)
	a = m.M
	b = m.StepsLeft
	kQ = m.G1
	if kQ == 1 {
		d = s
		e = ct
		f = af
		g = x
		h = W
		i = r
		j = t
		k = u
		l = q
		n = v
		o = C
		p = 8
		goto a
	}
	f7 = kP
	goto aR
aT:
	cu = f8
	goto aU
aV:
	if cu != 0 {
		cN = cu
		aF = af
		ai = x
		aj = W
		N = r
		G = C
		goto e
	}
	f9 = r + 16
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if kT&32 != 0 {
		goto do
	}
	cv = f9
dp:
	a9 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	kV = base.B2i32(a9 <= 0)
	if a9 <= 0 {
		cN = cv
		aF = a9
		ai = kV
		aj = W
		N = r
		G = C
		goto e
	}
	dT = cv + a9
	ba = cv
	cw = a9
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if 245 < uint32((kW-58)&255) {
		goto dr
	}
	ga = 1
	gb = cw - ga
	cx = ba + ga
	kX = base.B2i32(uint32(cx) < uint32(dT))
	if uint32(cx) < uint32(dT) {
		ba = cx
		cw = gb
		goto dq
	}
	cN = cx
	aF = gb
	ai = kX
	aj = dT
	N = r
	G = C
	goto e
do:
	kU = *(*int32)(unsafe.Add(a, uint32(f9)))
	cv = kU
	goto dp
dr:
	cy = 0
	dU = cw
ds:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(ba+cy))))
	if 9 < uint32((kY-48)&255) {
		dW = cy
		gd = dU
		goto dt
	}
	gc = 1
	dV = dU - gc
	if dV != 0 {
		cy = cy + gc
		dU = dV
		goto ds
	}
	dW = cw
	gd = dV
dt:
	ge = dW + 1
	cz = ba
	bb = ge
	cA = base.B2i32(1023 < uint32(ge))
	L = dW
	aB = gd
	goto aW
aX:
	if cA != 0 {
		cB = z + 12
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = 0
	dX = C - (bb+15)&-16
	m.G0 = dX
	aE = dX
	gs = cA
	be = dX
	goto a1
aZ:
	aC = 0
	k1 = m.G1
	if k1 == 2 {
		goto du
	}
	dY = cB
	bc = bb
	dZ = aC
	gf = aC
	gg = aC
	cC = aC
	cD = aC
dv:
	ld = m.G1
	if ld == 2 {
		goto dw
	}
	cE = aC
dx:
	lk = m.G1
	if lk == 0 {
		goto dy
	}
	cF = gf
	cG = gg
dz:
	lm = m.G1
	if lm == 0 {
		goto dA
	}
	cH = dY
dB:
	lo = m.G1
	gi = 0
	if base.B2i32(lo == gi)|base.B2i32(cE == gi) != 0 {
		goto dC
	}
dD:
	lq = m.G1
	if lq == 0 {
		goto dE
	}
	bd = cH
dF:
	lr = m.G1
	if lr == 0 {
		goto dG
	}
	cI = cF
dH:
	ls = m.G1
	if base.B2i32(ls == 0)|base.B2i32(cE == 1) != 0 {
		goto dI
	}
	aD = cI
dJ:
	lv = m.G1
	if lv == 0 {
		goto dK
	}
	d0 = cC
	d1 = cD
dL:
	lx = m.G1
	if base.B2i32(lx == 0)|base.B2i32(cE == 2) != 0 {
		goto dM
	}
	d2 = bd
dN:
	lA = m.G1
	if lA == 0 {
		goto dO
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	lK = m.G1
	if lK == 1 {
		d = s
		e = cz
		f = bb
		g = cB
		h = L
		i = aB
		j = t
		k = u
		l = q
		n = v
		o = C
		p = 9
		goto a
	}
	gr = gq
	goto a0
du:
	k2 = m.G2
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = k4 - 28
	k5 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(k5)))
	k6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	k7 = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	k8 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	k9 = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	la = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	lb = *(*int32)(unsafe.Add(a, uint32(ag)+24))
	lc = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	dY = k6
	bc = lc
	dZ = k7
	gf = k8
	gg = k9
	cC = la
	cD = lb
	goto dv
i:
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lC))) = d7
	lD = m.G2
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(lD))) = lF + 4
	lG = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = d3
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = dZ
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = d4
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = cG
	*(*int32)(unsafe.Add(a, uint32(ah)+20)) = d5
	*(*int32)(unsafe.Add(a, uint32(ah)+24)) = d6
	lH = m.G2
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lH))) = lJ + 28
	gq = 0
	goto z
dw:
	le = m.G2
	lf = m.G2
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(le))) = lg - 4
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	cE = lj
	goto dx
dy:
	ll = m.G0
	gh = ll - 16
	m.G0 = gh
	cF = base.B2i32(0 <= bc)
	cG = gh
	goto dz
dA:
	if cF != 0 {
		bd = dY
		goto dF
	}
	ln = *(*int32)(unsafe.Add(a, _consts[7]))
	cH = ln
	goto dB
dC:
	gj = 0
	m.StepsLeft = b - 1
	Fn3962(m, cH, 16964780, gj)
	a = m.M
	b = m.StepsLeft
	lp = m.G1
	if lp == 1 {
		d3 = cH
		d4 = cF
		d5 = cC
		d6 = cD
		d7 = gj
		goto i
	}
	goto dD
dE:
	base.Wasm_trap_unreachable()
	for {
	}
dG:
	gk = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(cG)+12)) = gk
	cI = gk
	goto dH
dI:
	gl = 0
	m.StepsLeft = b - 1
	lt = Fn4428(m, cI, gl, 32794, 1610612736, gl, 16)
	a = m.M
	b = m.StepsLeft
	gm = 1
	lu = m.G1
	if lu == gm {
		d3 = bd
		d4 = cI
		d5 = cC
		d6 = cD
		d7 = gm
		goto i
	}
	aD = lt
	goto dJ
dK:
	m.StepsLeft = b - 1
	Fn4438(m)
	a = m.M
	b = m.StepsLeft
	gn = aD + 12
	lw = 0
	*(*uint8)(unsafe.Add(a, uint32(gn))) = uint8(lw)
	gp = aD + 4
	*(*int64)(unsafe.Add(a, uint32(gp))) = 0
	*(*int32)(unsafe.Add(a, uint32(bd))) = aD
	d0 = gn
	d1 = gp
	goto dL
dM:
	m.StepsLeft = b - 1
	ly = Fn4561(m, bc)
	a = m.M
	b = m.StepsLeft
	lz = m.G1
	if lz == 1 {
		d3 = bd
		d4 = aD
		d5 = d0
		d6 = d1
		d7 = 2
		goto i
	}
	d2 = ly
	goto dN
dO:
	*(*int32)(unsafe.Add(a, uint32(aD+8))) = bc
	*(*int32)(unsafe.Add(a, uint32(d1))) = d2
	*(*uint8)(unsafe.Add(a, uint32(d0))) = uint8(dZ)
	m.G0 = cG + 16
	gq = d2
	goto z
a2:
	gt = 0
	gu = base.B2i32(L == gt)
	if gu == gt {
		goto dP
	}
dQ:
	gv = aE + L
	lM = 0
	*(*uint8)(unsafe.Add(a, uint32(gv))) = uint8(lM)
	d8 = gv
	bf = gu
	goto a3
dP:
	base.MemoryCopy(m, aE, cz, L)
	goto dQ
a4:
	cJ = 0
	lO = m.G1
	if lO == 2 {
		goto dR
	}
	cK = aE
	cL = 10
	bh = cJ
	gw = cJ
	gx = cJ
dS:
	lY = m.G1
	if lY == 2 {
		goto dT
	}
	d9 = cJ
dU:
	ma = m.G1
	if ma == 0 {
		goto dV
	}
	eb = gw
	ec = gx
dW:
	mc = m.G1
	gz = 0
	if base.B2i32(mc == gz)|base.B2i32(d9 == gz) != 0 {
		goto dX
	}
	bi = cL
dY:
	mf = m.G1
	if mf != 0 {
		goto dZ
	}
	ed = base.B2i32(bh == 0)
d0:
	mg = m.G1
	if mg == 0 {
		goto d1
	}
d2:
	mh = m.G1
	if base.B2i32(mh == 0)|base.B2i32(d9 == 1) != 0 {
		goto d3
	}
d4:
	mj = m.G1
	if mj == 0 {
		goto d5
	}
A:
	mk = m.G1
	if mk == 0 {
		goto d6
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	mu = m.G1
	if mu == 1 {
		d = s
		e = d8
		f = aE
		g = bf
		h = L
		i = aB
		j = t
		k = u
		l = q
		n = v
		o = be
		p = 10
		goto a
	}
	bk = gG
	goto a5
dR:
	lP = m.G2
	lQ = m.G2
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	*(*int32)(unsafe.Add(a, uint32(lP))) = lR - 20
	lS = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(lS)))
	lT = *(*int32)(unsafe.Add(a, uint32(bg)))
	lU = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	lV = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	lW = *(*int32)(unsafe.Add(a, uint32(bg)+16))
	lX = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	cK = lT
	cL = lX
	bh = lU
	gw = lV
	gx = lW
	goto dS
C:
	ml = m.G2
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = gF
	mn = m.G2
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(mn))) = mp + 4
	mq = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = cK
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = gD
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = gE
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = eb
	*(*int32)(unsafe.Add(a, uint32(bj)+16)) = ec
	mr = m.G2
	ms = m.G2
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	*(*int32)(unsafe.Add(a, uint32(mr))) = mt + 20
	gG = 0
	goto B
dT:
	lZ = m.G2
	l5 = m.G2
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(lZ))) = l6 - 4
	l7 = m.G2
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	d9 = l9
	goto dU
dV:
	mb = m.G0
	ea = mb - 16
	m.G0 = ea
	if bh != 0 {
		goto d7
	}
	gy = ea + 12
d8:
	eb = ea
	ec = gy
	goto dW
d7:
	gy = 0
	goto d8
dX:
	gA = 0
	m.StepsLeft = b - 1
	md = Fn3250(m, cK, -1, ec, gA, cL, 7)
	a = m.M
	b = m.StepsLeft
	me = m.G1
	if me == 1 {
		gD = cL
		gE = bh
		gF = gA
		goto C
	}
	bi = md
	goto dY
dZ:
	ed = bh
	goto d0
d1:
	if ed != 0 {
		goto A
	}
	if bi != 2 {
		goto A
	}
	goto d2
d3:
	m.StepsLeft = b - 1
	Fn4010(m, cK)
	a = m.M
	b = m.StepsLeft
	gB = 1
	mi = m.G1
	if mi == gB {
		gD = bi
		gE = ed
		gF = gB
		goto C
	}
	goto d4
d5:
	base.Wasm_trap_unreachable()
	for {
	}
d6:
	m.G0 = eb + 16
	if bi == 2 {
		goto d9
	}
	gC = bi
ea:
	gG = gC
	goto B
d9:
	gC = 1
	goto ea
a6:
	ee = z + 12
	mw = *(*int32)(unsafe.Add(a, uint32(ee)))
	if mw == 0 {
		goto D
	}
	gH = *(*int32)(unsafe.Add(a, uint32(ee)))
	gI = 0
	*(*int32)(unsafe.Add(a, uint32(ee))) = gI
	if gH == gI {
		goto D
	}
	gJ = gH + 4
	mx = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int64)(unsafe.Add(a, uint32(gJ))) = 0
	m.StepsLeft = b - 1
	Fn4584(m, mx)
	a = m.M
	b = m.StepsLeft
D:
	my = *(*int32)(unsafe.Add(a, _consts[10]))
	bl = my
	goto a7
a8:
	gK = mz
	goto a9
ba:
	mA = m.G1
	if base.B2i32(mA == 0)|base.B2i32(c == 11) != 0 {
		goto eb
	}
	ef = bl
ec:
	mD = m.G1
	if mD == 0 {
		goto ed
	}
ee:
	eg = ef
	goto bb
eb:
	m.StepsLeft = b - 1
	mB = Fn7908(m, 16837712, 3)
	a = m.M
	b = m.StepsLeft
	mC = m.G1
	if mC == 1 {
		d = s
		e = bl
		f = bk
		g = bf
		h = L
		i = aB
		j = t
		k = u
		l = q
		n = v
		o = be
		p = 11
		goto a
	}
	ef = mB
	goto ec
ed:
	*(*int32)(unsafe.Add(a, _consts[10])) = ef
	goto ee
bc:
	m.StepsLeft = b - 1
	mF = Fn7914(m, eg)
	a = m.M
	b = m.StepsLeft
	cM = mF
	goto bd
be:
	m.StepsLeft = b - 1
	mH = Fn4744(m, X, cM, bk)
	a = m.M
	b = m.StepsLeft
	mI = m.G1
	if mI == 1 {
		d = s
		e = cM
		f = bk
		g = bf
		h = L
		i = aB
		j = t
		k = u
		l = q
		n = v
		o = be
		p = 12
		goto a
	}
	gL = mH
	goto bf
bg:
	cO = cN
	goto bh
bi:
	if cO != 0 {
		c7 = s
		c8 = cO
		bx = aF
		by = ai
		bz = aj
		goto f
	}
	gM = s + 16
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if mL&32 != 0 {
		goto ef
	}
	cP = gM
eg:
	cQ = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if cQ <= 0 {
		c7 = cQ
		c8 = cP
		bx = aF
		by = ai
		bz = aj
		goto f
	}
	gN = cQ + cP
	cR = cQ
	bm = cP
eh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if 245 < uint32((mN-58)&255) {
		goto ei
	}
	gO = 1
	gP = cR - gO
	eh = bm + gO
	if uint32(eh) < uint32(gN) {
		cR = gP
		bm = eh
		goto eh
	}
	c7 = gP
	c8 = eh
	bx = gN
	by = ai
	bz = aj
	goto f
ef:
	mM = *(*int32)(unsafe.Add(a, uint32(gM)))
	cP = mM
	goto eg
ei:
	cS = 0
	ei = cR
ej:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(bm+cS))))
	if 9 < uint32((mO-48)&255) {
		ek = cS
		gR = ei
		goto ek
	}
	gQ = 1
	ej = ei - gQ
	if ej != 0 {
		cS = cS + gQ
		ei = ej
		goto ej
	}
	ek = cR
	gR = ej
ek:
	gS = ek + 1
	bn = gS
	cT = bm
	O = ek
	cU = base.B2i32(1023 < uint32(gS))
	aG = gR
	goto bj
bk:
	if cU != 0 {
		cV = z + 12
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = 0
	gT = G - (bn+15)&-16
	m.G0 = gT
	aJ = gT
	bq = cU
	goto bo
bm:
	aH = 0
	mR = m.G1
	if mR == 2 {
		goto el
	}
	el = cV
	bo = bn
	em = aH
	gU = aH
	gV = aH
	cW = aH
	cX = aH
em:
	m3 = m.G1
	if m3 == 2 {
		goto en
	}
	cY = aH
eo:
	na = m.G1
	if na == 0 {
		goto ep
	}
	cZ = gU
	c0 = gV
eq:
	nc = m.G1
	if nc == 0 {
		goto er
	}
	c1 = el
es:
	ne = m.G1
	gX = 0
	if base.B2i32(ne == gX)|base.B2i32(cY == gX) != 0 {
		goto et
	}
eu:
	ng = m.G1
	if ng == 0 {
		goto ev
	}
	bp = c1
ew:
	nh = m.G1
	if nh == 0 {
		goto ex
	}
	c2 = cZ
ey:
	ni = m.G1
	if base.B2i32(ni == 0)|base.B2i32(cY == 1) != 0 {
		goto ez
	}
	aI = c2
eA:
	nl = m.G1
	if nl == 0 {
		goto eB
	}
	en = cW
	eo = cX
eC:
	nn = m.G1
	if base.B2i32(nn == 0)|base.B2i32(cY == 2) != 0 {
		goto eD
	}
	ep = bp
eE:
	nq = m.G1
	if nq == 0 {
		goto eF
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	nA = m.G1
	if nA == 1 {
		d = bn
		e = cT
		f = O
		g = cV
		h = aG
		i = N
		j = t
		k = u
		l = q
		n = v
		o = G
		p = 13
		goto a
	}
	g5 = g4
	goto bn
el:
	mS = m.G2
	mT = m.G2
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	*(*int32)(unsafe.Add(a, uint32(mS))) = mU - 28
	mV = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(mV)))
	mW = *(*int32)(unsafe.Add(a, uint32(ak)))
	mX = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	mY = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	mZ = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	m0 = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	m1 = *(*int32)(unsafe.Add(a, uint32(ak)+24))
	m2 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	el = mW
	bo = m2
	em = mX
	gU = mY
	gV = mZ
	cW = m0
	cX = m1
	goto em
j:
	nr = m.G2
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	*(*int32)(unsafe.Add(a, uint32(ns))) = eu
	nt = m.G2
	nu = m.G2
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	*(*int32)(unsafe.Add(a, uint32(nt))) = nv + 4
	nw = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(nw)))
	*(*int32)(unsafe.Add(a, uint32(al))) = eq
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = em
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = er
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = c0
	*(*int32)(unsafe.Add(a, uint32(al)+20)) = es
	*(*int32)(unsafe.Add(a, uint32(al)+24)) = et
	nx = m.G2
	ny = m.G2
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	*(*int32)(unsafe.Add(a, uint32(nx))) = nz + 28
	g4 = 0
	goto E
en:
	m4 = m.G2
	m5 = m.G2
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	*(*int32)(unsafe.Add(a, uint32(m4))) = m6 - 4
	m7 = m.G2
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	cY = m9
	goto eo
ep:
	nb = m.G0
	gW = nb - 16
	m.G0 = gW
	cZ = base.B2i32(0 <= bo)
	c0 = gW
	goto eq
er:
	if cZ != 0 {
		bp = el
		goto ew
	}
	nd = *(*int32)(unsafe.Add(a, _consts[7]))
	c1 = nd
	goto es
et:
	gY = 0
	m.StepsLeft = b - 1
	Fn3962(m, c1, 16964780, gY)
	a = m.M
	b = m.StepsLeft
	nf = m.G1
	if nf == 1 {
		eq = c1
		er = cZ
		es = cW
		et = cX
		eu = gY
		goto j
	}
	goto eu
ev:
	base.Wasm_trap_unreachable()
	for {
	}
ex:
	gZ = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(c0)+12)) = gZ
	c2 = gZ
	goto ey
ez:
	g0 = 0
	m.StepsLeft = b - 1
	nj = Fn4428(m, c2, g0, 32794, 1610612736, g0, 16)
	a = m.M
	b = m.StepsLeft
	g1 = 1
	nk = m.G1
	if nk == g1 {
		eq = bp
		er = c2
		es = cW
		et = cX
		eu = g1
		goto j
	}
	aI = nj
	goto eA
eB:
	m.StepsLeft = b - 1
	Fn4438(m)
	a = m.M
	b = m.StepsLeft
	g2 = aI + 12
	nm = 0
	*(*uint8)(unsafe.Add(a, uint32(g2))) = uint8(nm)
	g3 = aI + 4
	*(*int64)(unsafe.Add(a, uint32(g3))) = 0
	*(*int32)(unsafe.Add(a, uint32(bp))) = aI
	en = g2
	eo = g3
	goto eC
eD:
	m.StepsLeft = b - 1
	no = Fn4561(m, bo)
	a = m.M
	b = m.StepsLeft
	np = m.G1
	if np == 1 {
		eq = bp
		er = aI
		es = en
		et = eo
		eu = 2
		goto j
	}
	ep = no
	goto eE
eF:
	*(*int32)(unsafe.Add(a, uint32(aI+8))) = bo
	*(*int32)(unsafe.Add(a, uint32(eo))) = ep
	*(*uint8)(unsafe.Add(a, uint32(en))) = uint8(em)
	m.G0 = c0 + 16
	g4 = ep
	goto E
bp:
	if O != 0 {
		goto eG
	}
eH:
	g6 = aJ + O
	nC = 0
	*(*uint8)(unsafe.Add(a, uint32(g6))) = uint8(nC)
	ev = g6
	goto bq
eG:
	base.MemoryCopy(m, aJ, cT, O)
	goto eH
br:
	c3 = 0
	nE = m.G1
	if nE == 2 {
		goto eI
	}
	c4 = aJ
	c5 = 10
	bs = c3
	g7 = c3
	g8 = c3
eJ:
	nO = m.G1
	if nO == 2 {
		goto eK
	}
	ew = c3
eL:
	nV = m.G1
	if nV == 0 {
		goto eM
	}
	ey = g7
	ez = g8
eN:
	nX = m.G1
	ha = 0
	if base.B2i32(nX == ha)|base.B2i32(ew == ha) != 0 {
		goto eO
	}
	bt = c5
eP:
	n0 = m.G1
	if n0 != 0 {
		goto eQ
	}
	eA = base.B2i32(bs == 0)
eR:
	n1 = m.G1
	if n1 == 0 {
		goto eS
	}
eT:
	n2 = m.G1
	if base.B2i32(n2 == 0)|base.B2i32(ew == 1) != 0 {
		goto eU
	}
eV:
	n4 = m.G1
	if n4 == 0 {
		goto eW
	}
F:
	n5 = m.G1
	if n5 == 0 {
		goto eX
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	of = m.G1
	if of == 1 {
		d = aJ
		e = ev
		f = O
		g = bq
		h = aG
		i = N
		j = t
		k = u
		l = q
		n = v
		o = G
		p = 14
		goto a
	}
	bv = hh
	goto bs
eI:
	nF = m.G2
	nG = m.G2
	nH = *(*int32)(unsafe.Add(a, uint32(nG)))
	*(*int32)(unsafe.Add(a, uint32(nF))) = nH - 20
	nI = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(nI)))
	nJ = *(*int32)(unsafe.Add(a, uint32(br)))
	nK = *(*int32)(unsafe.Add(a, uint32(br)+8))
	nL = *(*int32)(unsafe.Add(a, uint32(br)+12))
	nM = *(*int32)(unsafe.Add(a, uint32(br)+16))
	nN = *(*int32)(unsafe.Add(a, uint32(br)+4))
	c4 = nJ
	c5 = nN
	bs = nK
	g7 = nL
	g8 = nM
	goto eJ
H:
	n6 = m.G2
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	*(*int32)(unsafe.Add(a, uint32(n7))) = hg
	n8 = m.G2
	n9 = m.G2
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	*(*int32)(unsafe.Add(a, uint32(n8))) = oa + 4
	ob = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(ob)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = c4
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = he
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = hf
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = ey
	*(*int32)(unsafe.Add(a, uint32(bu)+16)) = ez
	oc = m.G2
	od = m.G2
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	*(*int32)(unsafe.Add(a, uint32(oc))) = oe + 20
	hh = 0
	goto G
eK:
	nP = m.G2
	nQ = m.G2
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	*(*int32)(unsafe.Add(a, uint32(nP))) = nR - 4
	nS = m.G2
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	ew = nU
	goto eL
eM:
	nW = m.G0
	ex = nW - 16
	m.G0 = ex
	if bs != 0 {
		goto eY
	}
	g9 = ex + 12
eZ:
	ey = ex
	ez = g9
	goto eN
eY:
	g9 = 0
	goto eZ
eO:
	hb = 0
	m.StepsLeft = b - 1
	nY = Fn3250(m, c4, -1, ez, hb, c5, 7)
	a = m.M
	b = m.StepsLeft
	nZ = m.G1
	if nZ == 1 {
		he = c5
		hf = bs
		hg = hb
		goto H
	}
	bt = nY
	goto eP
eQ:
	eA = bs
	goto eR
eS:
	if eA != 0 {
		goto F
	}
	if bt != 2 {
		goto F
	}
	goto eT
eU:
	m.StepsLeft = b - 1
	Fn4010(m, c4)
	a = m.M
	b = m.StepsLeft
	hc = 1
	n3 = m.G1
	if n3 == hc {
		he = bt
		hf = eA
		hg = hc
		goto H
	}
	goto eV
eW:
	base.Wasm_trap_unreachable()
	for {
	}
eX:
	m.G0 = ey + 16
	if bt == 2 {
		goto e0
	}
	hd = bt
e1:
	hh = hd
	goto G
e0:
	hd = 1
	goto e1
bt:
	eB = z + 12
	oh = *(*int32)(unsafe.Add(a, uint32(eB)))
	if oh == 0 {
		goto I
	}
	hi = *(*int32)(unsafe.Add(a, uint32(eB)))
	hj = 0
	*(*int32)(unsafe.Add(a, uint32(eB))) = hj
	if hi == hj {
		goto I
	}
	hk = hi + 4
	oi = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int64)(unsafe.Add(a, uint32(hk))) = 0
	m.StepsLeft = b - 1
	Fn4584(m, oi)
	a = m.M
	b = m.StepsLeft
I:
	oj = *(*int32)(unsafe.Add(a, _consts[11]))
	bw = oj
	goto bu
bv:
	hl = ok
	goto bw
bx:
	ol = m.G1
	if base.B2i32(ol == 0)|base.B2i32(c == 15) != 0 {
		goto e2
	}
	eC = bw
e3:
	oo = m.G1
	if oo == 0 {
		goto e4
	}
e5:
	eD = eC
	goto by
e2:
	m.StepsLeft = b - 1
	om = Fn7908(m, 16781470, 4)
	a = m.M
	b = m.StepsLeft
	on = m.G1
	if on == 1 {
		d = bv
		e = bw
		f = O
		g = bq
		h = aG
		i = N
		j = t
		k = u
		l = q
		n = v
		o = G
		p = 15
		goto a
	}
	eC = om
	goto e3
e4:
	*(*int32)(unsafe.Add(a, _consts[11])) = eC
	goto e5
bz:
	m.StepsLeft = b - 1
	oq = Fn7914(m, eD)
	a = m.M
	b = m.StepsLeft
	c6 = oq
	goto bA
bB:
	m.StepsLeft = b - 1
	os = Fn4744(m, X, c6, bv)
	a = m.M
	b = m.StepsLeft
	ot = m.G1
	if ot == 1 {
		d = bv
		e = c6
		f = O
		g = bq
		h = aG
		i = N
		j = t
		k = u
		l = q
		n = v
		o = G
		p = 16
		goto a
	}
	hm = os
	goto bC
bD:
	c9 = c7
	goto bE
bF:
	if c9 != 0 {
		goto k
	}
	ow = *(*int32)(unsafe.Add(a, _consts[12]))
	bA = ow
	goto bG
bH:
	hn = ox
	goto bI
bJ:
	oy = m.G1
	if base.B2i32(oy == 0)|base.B2i32(c == 17) != 0 {
		goto e6
	}
	eE = bA
e7:
	oB = m.G1
	if oB == 0 {
		goto e8
	}
e9:
	eF = eE
	goto bK
e6:
	m.StepsLeft = b - 1
	oz = Fn7908(m, 16833378, 5)
	a = m.M
	b = m.StepsLeft
	oA = m.G1
	if oA == 1 {
		d = c9
		e = bA
		f = bx
		g = by
		h = bz
		i = N
		j = t
		k = u
		l = q
		n = v
		o = G
		p = 17
		goto a
	}
	eE = oz
	goto e7
e8:
	*(*int32)(unsafe.Add(a, _consts[12])) = eE
	goto e9
bL:
	m.StepsLeft = b - 1
	oD = Fn7914(m, eF)
	a = m.M
	b = m.StepsLeft
	eG = oD
	goto bM
bN:
	m.StepsLeft = b - 1
	oF = Fn4744(m, X, eG, q)
	a = m.M
	b = m.StepsLeft
	oG = m.G1
	if oG == 1 {
		d = eG
		e = eF
		f = bx
		g = by
		h = bz
		i = N
		j = t
		k = u
		l = q
		n = v
		o = G
		p = 18
		goto a
	}
	goto k
bO:
	m.G0 = z + 16
	goto bP
}
func Fn693(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, gh, gi, gj, gk, gl, D, gm, gn, gp, gq, gr, gs, gt, gu, c int32
	var Z, aT, ea, J, t, e, eb, gv, gw, gx, gy, gz, gA, gB, f, gC int32
	var ec, ed, aU, aV, gD, ee, ef, cG, cH, u, gE, eg, aW, bz, gF, aa int32
	var gG, eh, ei, gH, gI, aX, gJ, cI, ej, ek, el, gK, bA, em, bB, gL int32
	var bC, bD, aY, aZ, gM, gN, en, gO, cJ, gP, bE, cK, eo, a0, cL, gQ int32
	var ab, bF, ep, eq, er, es, K, L, ac, ad, ae, gR, et, eu, ev, ew int32
	var bG, af, gS, ex, ey, cM, cN, v, gT, ez, a1, bH, gU, ag, gV, eA int32
	var gW, gX, a2, gY, cO, eB, eC, eD, gZ, bI, eE, bJ, g0, bK, bL, a3 int32
	var a4, g1, g2, g3, cP, g4, bM, cQ, eF, a5, cR, g5, ah, bN, eG, eH int32
	var eI, eJ, N, O, ai, aj, ak, g6, cS, g7, g8, eK, eL, eM, bO, al int32
	var g9, eN, eO, cT, cU, w, ha, eP, a6, bP, hb, am, hc, eQ, hd, he int32
	var a7, hf, cV, eR, eS, eT, hg, bQ, eU, bR, hh, bS, bT, a8, a9, hi int32
	var hj, hk, cW, hl, bU, cX, eV, ba, cY, hm, an, bV, eW, eX, eY, eZ int32
	var P, Q, ao, ap, aq, hn, e0, E, cZ, e1, bW, ar, ho, bX, hp, e2 int32
	var as, bY, hq, e3, bb, bZ, hr, x, hs, e4, ht, hu, R, hv, b0, hw int32
	var S, e5, c0, e6, hx, b1, c1, c2, c3, hy, hz, hA, at, bc, e7, e8 int32
	var b2, hB, b3, hC, b4, b5, hD, hE, hF, e9, b6, c4, c5, c6, c7, hG int32
	var fa, fb, F, au, b7, bd, be, hH, bf, hI, c8, hJ, hK, hL, hM, hN int32
	var av, hO, hP, hQ, hR, hS, hT, T, b8, c9, b9, fc, fd, hU, hV, hW int32
	var hX, hY, hZ, h0, fe, h1, h2, ff, ca, r, h3, fg, fh, h4, fi, da int32
	var db, dc, h5, fj, h6, h7, dd, h8, h9, ia, de, ib, ic, id, ie, ig int32
	var ih, ii, aw, ij, ik, il, fk, im, cb, in, io, d, p, bg, fl, bh int32
	var y, ip, df, iq, ir, fm, fn, is, fo, fp, dg, z, dh, it, fq, bi int32
	var cc, iu, ax, iv, fr, iw, ix, bj, iy, cd, iz, fs, ft, iA, ce, fu int32
	var cf, iB, cg, ch, bk, bl, iC, iD, iE, di, iF, ci, dj, fv, dk, bm int32
	var iG, ay, cj, fw, fx, fy, fz, az, bn, aA, A, B, iH, fA, bo, fB int32
	var bp, iI, dl, iJ, iK, fC, ck, iL, dm, fD, iM, iN, dn, fE, iO, iP int32
	var do, fF, iQ, iR, fG, cl, iS, dp, dq, cm, dr, s, ds, iT, iU, iV int32
	var fH, fI, dt, du, U, iW, fJ, cn, bq, iX, co, iY, fK, iZ, i0, V int32
	var i1, aB, dv, aC, cp, fL, i2, cq, dw, dx, dy, dz, dA, i3, i4, i5 int32
	var br, fM, fN, bs, fO, fP, i6, cr, fQ, cs, fR, dB, dC, dD, ct, i7 int32
	var i8, i9, fS, aD, W, X, aE, aF, aG, ja, fT, jb, q, cu, cv, cw int32
	var aH, C, Y, jc, fU, fV, dE, dF, G, jd, fW, bt, cx, je, aI, jf int32
	var fX, jg, jh, cy, ji, fY, fZ, f0, jj, dG, f1, dH, cz, cA, bu, bv int32
	var jk, jl, jm, jn, cB, dI, bw, dJ, jo, aJ, dK, f2, f3, aK, aL, bx int32
	var by, jp, f4, jq, f5, aM, aN, aO, aP, aQ, aR, aS, jr, f6, dL, dM int32
	var dN, dO, dP, dQ, js, jt, cC, ju, jv, jw, f7, dR, dS, dT, dU, dV int32
	var dW, jx, jy, cD, jz, jA, jB, f8, dX, dY, dZ, d0, d1, d2, jC, jD int32
	var cE, jE, jF, jG, f9, d3, d4, d5, d6, d7, d8, jH, jI, cF, jJ, jK int32
	var jL, ga, gb, gc, gd, ge, gf, gg, jM, jN, d9, jO, jP, jQ, g, h int32
	var i, j, k, l, n, o, jR, jS, jT, jU, jV, jW, H, jX, jY, jZ int32
	var j0, j1, j2 int64
	_ = jl
	I = 0
	gh = m.G1
	if gh == 2 {
		goto r
	}
	c = l0
	Z = l1
	aT = I
	ea = I
	J = I
	t = I
	e = I
	eb = I
s:
	gv = m.G1
	if gv == 2 {
		goto t
	}
	f = I
u:
	gC = m.G1
	if gC == 0 {
		goto v
	}
	aU = ea
	aV = eb
w:
	gD = m.G1
	if gD == 0 {
		goto x
	}
	cG = Z
	cH = aT
	u = aU
y:
	gE = m.G1
	if gE == 0 {
		goto z
	}
	aW = cG
	bz = cH
A:
	gF = m.G1
	if gF == 0 {
		goto B
	}
	aa = J
C:
	gG = m.G1
	eh = 0
	if base.B2i32(gG == eh)|base.B2i32(f == eh) != 0 {
		goto D
	}
	aX = aW
E:
	gJ = m.G1
	if gJ == 0 {
		goto F
	}
	ek = aX
	el = aa
G:
	gK = m.G1
	if gK == 0 {
		goto H
	}
	bC = ek
	bD = bz
	aY = el
	aZ = t
I:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(f == 1) != 0 {
		goto J
	}
	cJ = u
K:
	gP = m.G1
	if gP == 0 {
		K = bC
		L = bD
		ac = cJ
		ad = aY
		ae = aZ
		goto c
	}
	bE = bC
	cK = bD
	eo = cJ
	a0 = aY
	cL = aZ
L:
	gQ = m.G1
	if gQ == 0 {
		goto M
	}
	eq = bE
	er = cK
	es = eo
N:
	K = eq
	L = er
	ac = es
	ad = a0
	ae = cL
c:
	gR = m.G1
	if gR == 0 {
		goto O
	}
	eu = K
	ev = L
	ew = ac
	bG = ad
	af = ae
P:
	gS = m.G1
	if gS == 0 {
		goto Q
	}
	cM = eu
	cN = ev
	v = ew
R:
	gT = m.G1
	if gT == 0 {
		goto S
	}
	a1 = cM
	bH = cN
T:
	gU = m.G1
	if gU == 0 {
		goto U
	}
	ag = bG
V:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(f == 2) != 0 {
		goto W
	}
	a2 = a1
X:
	gY = m.G1
	if gY == 0 {
		goto Y
	}
	eC = a2
	eD = ag
Z:
	gZ = m.G1
	if gZ == 0 {
		goto aa
	}
	bK = eC
	bL = bH
	a3 = eD
	a4 = af
ab:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(f == 3) != 0 {
		goto ac
	}
	cP = v
ad:
	g4 = m.G1
	if g4 == 0 {
		N = bK
		O = bL
		ai = cP
		aj = a3
		ak = a4
		goto d
	}
	bM = bK
	cQ = bL
	eF = cP
	a5 = a3
	cR = a4
ae:
	g5 = m.G1
	if g5 == 0 {
		goto af
	}
	eH = bM
	eI = cQ
	eJ = eF
ag:
	N = eH
	O = eI
	ai = eJ
	aj = a5
	ak = cR
d:
	g6 = m.G1
	if g6 == 0 {
		goto ah
	}
	eK = N
	eL = O
	eM = ai
	bO = aj
	al = ak
ai:
	g9 = m.G1
	if g9 == 0 {
		goto aj
	}
	cT = eK
	cU = eL
	w = eM
ak:
	ha = m.G1
	if ha == 0 {
		goto al
	}
	a6 = cT
	bP = cU
am:
	hb = m.G1
	if hb == 0 {
		goto an
	}
	am = bO
ao:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(f == 4) != 0 {
		goto ap
	}
	a7 = a6
aq:
	hf = m.G1
	if hf == 0 {
		goto ar
	}
	eS = a7
	eT = am
as:
	hg = m.G1
	if hg == 0 {
		goto at
	}
	bS = eS
	bT = bP
	a8 = eT
	a9 = al
au:
	hi = m.G1
	if base.B2i32(hi == 0)|base.B2i32(f == 5) != 0 {
		goto av
	}
	cW = w
aw:
	hl = m.G1
	if hl == 0 {
		P = bS
		Q = bT
		ao = cW
		ap = a8
		aq = a9
		goto e
	}
	bU = bS
	cX = bT
	eV = cW
	ba = a8
	cY = a9
ax:
	hm = m.G1
	if hm == 0 {
		goto ay
	}
	eX = bU
	eY = cX
	eZ = eV
az:
	P = eX
	Q = eY
	ao = eZ
	ap = ba
	aq = cY
e:
	hn = m.G1
	if hn == 0 {
		goto aA
	}
	E = P
	cZ = Q
	e1 = ao
	bW = ap
	ar = aq
aB:
	ho = m.G1
	if ho != 0 {
		goto aC
	}
	bX = base.B2i32(E&1 == 0)
aD:
	hp = m.G1
	if hp == 0 {
		goto aE
	}
	as = cZ
	bY = bX
aF:
	hq = m.G1
	if hq == 0 {
		goto aG
	}
	bb = bY
	bZ = bW
aH:
	hr = m.G1
	if hr == 0 {
		goto aI
	}
	x = bZ
aJ:
	hs = m.G1
	if base.B2i32(hs == 0)|base.B2i32(f == 6) != 0 {
		goto aK
	}
	R = bb
aL:
	hv = m.G1
	if hv == 0 {
		goto aM
	}
	b1 = c
	c1 = as
	c2 = R
	c3 = ar
aN:
	hy = m.G1
	if base.B2i32(hy == 0)|base.B2i32(f == 7) != 0 {
		goto aO
	}
aP:
	hA = m.G1
	if hA == 0 {
		goto aQ
	}
	at = b1
	bc = c1
	e7 = c2
	e8 = x
	b2 = c3
aR:
	hB = m.G1
	if hB == 0 {
		goto aS
	}
	b4 = e7
	b5 = e8
aT:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(f == 8) != 0 {
		goto aU
	}
	e9 = b4
aV:
	b6 = at
	c4 = bc
	c5 = e9
	c6 = b5
	c7 = b2
k:
	hG = m.G1
	if hG == 0 {
		goto aW
	}
	fb = c4
aX:
	F = b6
	au = fb
	b7 = c5
	bd = c6
	be = c7
l:
	hH = m.G1
	if hH == 0 {
		goto aY
	}
	bf = E
aZ:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(f == 9) != 0 {
		goto a0
	}
	cb = b7
a1:
	in = m.G1
	if in == 0 {
		goto a2
	}
	d = F
	p = bf
	bg = au
	fl = cb
	bh = bd
	y = be
a3:
	ip = m.G1
	if ip != 0 {
		goto a4
	}
	df = base.B2i32(p&254 == 14)
a5:
	iq = m.G1
	if iq == 0 {
		goto a6
	}
	dg = bg
	z = df
	dh = bh
a7:
	it = m.G1
	if it == 0 {
		goto a8
	}
	bi = dg
	cc = dh
a9:
	iu = m.G1
	if iu == 0 {
		goto ba
	}
	ax = e
bb:
	iv = m.G1
	if base.B2i32(iv == 0)|base.B2i32(f == 10) != 0 {
		goto bc
	}
	bj = bi
bd:
	iy = m.G1
	if iy == 0 {
		goto be
	}
	fs = bj
	ft = ax
bf:
	iA = m.G1
	if iA == 0 {
		goto bg
	}
	cg = fs
	ch = cc
	bk = y
	bl = ft
bh:
	iC = m.G1
	if base.B2i32(iC == 0)|base.B2i32(f == 11) != 0 {
		goto bi
	}
	di = z
bj:
	iF = m.G1
	if iF == 0 {
		az = cg
		bn = di
		aA = ch
		A = bk
		B = bl
		goto f
	}
	ci = cg
	dj = di
	fv = ch
	dk = bk
	bm = bl
bk:
	iG = m.G1
	if iG == 0 {
		goto bl
	}
	fx = ci
	fy = dj
	fz = fv
bm:
	az = fx
	bn = fy
	aA = fz
	A = dk
	B = bm
f:
	iH = m.G1
	if iH == 0 {
		goto bn
	}
	cm = p
	dr = az
	s = bn
	ds = aA
bo:
	iT = m.G1
	if base.B2i32(iT == 0)|base.B2i32(f == 12) != 0 {
		goto bp
	}
bq:
	iV = m.G1
	if iV == 0 {
		goto br
	}
	dt = cm
	du = dr
	U = ds
bs:
	iW = m.G1
	if iW == 0 {
		goto bt
	}
	cn = dt
	bq = du
bu:
	iX = m.G1
	if iX == 0 {
		goto bv
	}
	co = cn
bw:
	iY = m.G1
	if base.B2i32(iY == 0)|base.B2i32(f == 13) != 0 {
		goto bx
	}
	V = U
by:
	i1 = m.G1
	if i1 == 0 {
		goto bz
	}
	cq = d
	dw = co
	dx = bq
	dy = V
	dz = A
	dA = B
bA:
	i3 = m.G1
	if base.B2i32(i3 == 0)|base.B2i32(f == 14) != 0 {
		goto bB
	}
bC:
	i5 = m.G1
	if i5 == 0 {
		goto bD
	}
	br = cq
	fM = dw
	fN = dx
	bs = dy
	fO = dz
	fP = dA
bE:
	i6 = m.G1
	if i6 == 0 {
		goto bF
	}
	dB = fM
	dC = fN
	dD = fO
	ct = fP
bG:
	i7 = m.G1
	if base.B2i32(i7 == 0)|base.B2i32(f == 15) != 0 {
		goto bH
	}
	fS = bs
bI:
	aD = br
	W = dB
	X = dC
	aE = fS
	aF = dD
	aG = ct
g:
	ja = m.G1
	if ja == 0 {
		goto bJ
	}
	q = aD
	cu = W
	cv = X
	cw = s
	aH = aE
	C = aF
	Y = aG
i:
	jc = m.G1
	if jc == 0 {
		goto bK
	}
	dE = cu
	dF = cv
	G = cw
bL:
	jd = m.G1
	if jd == 0 {
		goto bM
	}
	bt = dE
	cx = dF
bN:
	je = m.G1
	if je == 0 {
		goto bO
	}
	aI = aH
bP:
	jf = m.G1
	if base.B2i32(jf == 0)|base.B2i32(f == 16) != 0 {
		goto bQ
	}
	cy = bt
bR:
	ji = m.G1
	if ji == 0 {
		goto bS
	}
	fZ = cy
	f0 = aI
bT:
	jj = m.G1
	if jj == 0 {
		goto bU
	}
	cz = fZ
	cA = cx
	bu = f0
	bv = C
bV:
	jk = m.G1
	if base.B2i32(jk == 0)|base.B2i32(f == 17) != 0 {
		goto bW
	}
bX:
	jn = m.G1
	if jn == 0 {
		aK = cz
		aL = cA
		bx = bu
		by = bv
		goto h
	}
	cB = cz
	dI = cA
	bw = bu
	dJ = bv
bY:
	jo = m.G1
	if jo == 0 {
		goto bZ
	}
	f2 = cB
	f3 = dI
b0:
	aK = f2
	aL = f3
	bx = bw
	by = dJ
h:
	jp = m.G1
	if jp == 0 {
		goto b1
	}
	f5 = q
b2:
	aM = f5
	aN = aK
	aO = aL
	aP = G
	aQ = bx
	aR = by
	aS = Y
b:
	jr = m.G1
	if jr == 0 {
		goto b3
	}
	f6 = aM
	dL = aN
	dM = aO
	dN = aP
	dO = aQ
	dP = aR
	dQ = aS
b4:
	js = m.G1
	if js == 0 {
		goto b5
	}
	cC = f6
b6:
	ju = m.G1
	if base.B2i32(ju == 0)|base.B2i32(f == 18) != 0 {
		goto b7
	}
b8:
	jw = m.G1
	if jw == 0 {
		goto b9
	}
	f7 = cC
	dR = dL
	dS = dM
	dT = dN
	dU = dO
	dV = dP
	dW = dQ
ca:
	jx = m.G1
	if jx == 0 {
		goto cb
	}
	cD = f7
cc:
	jz = m.G1
	if base.B2i32(jz == 0)|base.B2i32(f == 19) != 0 {
		goto cd
	}
ce:
	jB = m.G1
	if jB == 0 {
		goto cf
	}
	f8 = cD
	dX = dR
	dY = dS
	dZ = dT
	d0 = dU
	d1 = dV
	d2 = dW
cg:
	jC = m.G1
	if jC == 0 {
		goto ch
	}
	cE = f8
ci:
	jE = m.G1
	if base.B2i32(jE == 0)|base.B2i32(f == 20) != 0 {
		goto cj
	}
ck:
	jG = m.G1
	if jG == 0 {
		goto cl
	}
	f9 = cE
	d3 = dX
	d4 = dY
	d5 = dZ
	d6 = d0
	d7 = d1
	d8 = d2
cm:
	jH = m.G1
	if jH == 0 {
		goto cn
	}
	cF = f9
co:
	jJ = m.G1
	if base.B2i32(jJ == 0)|base.B2i32(f == 21) != 0 {
		goto cp
	}
cq:
	jL = m.G1
	if jL == 0 {
		goto cr
	}
	ga = cF
	gb = d3
	gc = d4
	gd = d5
	ge = d6
	gf = d7
	gg = d8
cs:
	jM = m.G1
	if jM == 0 {
		goto ct
	}
	d9 = ga
cu:
	jO = m.G1
	if base.B2i32(jO == 0)|base.B2i32(f == 22) != 0 {
		goto cv
	}
cw:
	jQ = m.G1
	if jQ == 0 {
		goto cx
	}
	m.StepsLeft = b
	return
r:
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk - 32
	gl = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(gl)))
	gm = *(*int32)(unsafe.Add(a, uint32(D)))
	gn = *(*int32)(unsafe.Add(a, uint32(D)+8))
	gp = *(*int32)(unsafe.Add(a, uint32(D)+12))
	gq = *(*int32)(unsafe.Add(a, uint32(D)+16))
	gr = *(*int32)(unsafe.Add(a, uint32(D)+20))
	gs = *(*int32)(unsafe.Add(a, uint32(D)+24))
	gt = *(*int32)(unsafe.Add(a, uint32(D)+28))
	gu = *(*int32)(unsafe.Add(a, uint32(D)+4))
	c = gm
	Z = gu
	aT = gn
	ea = gq
	J = gp
	t = gr
	e = gs
	eb = gt
	goto s
a:
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = o
	jT = m.G2
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = jV + 4
	jW = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(H))) = g
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = aV
	jX = m.G2
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = jZ + 32
	m.StepsLeft = b
	return
t:
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy - 4
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	f = gB
	goto u
v:
	ec = m.G0
	ed = ec - 16
	m.G0 = ed
	aU = ec
	aV = ed
	goto w
x:
	switch Z {
	case 0:
		eu = Z
		ev = aT
		ew = aU
		bG = J
		af = t
		goto P
	default:
		E = Z
		cZ = aT
		e1 = aU
		bW = J
		ar = t
		goto aB
	case 2:
		eK = Z
		eL = aT
		eM = aU
		bO = J
		al = t
		goto ai
	case 6:
	}
	ee = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ef = ee + 4
	cG = ef
	cH = base.B2i32(4096 <= uint32(ef))
	u = ee
	goto y
z:
	if cH != 0 {
		eg = *(*int32)(unsafe.Add(a, uint32(c)+12))
		aW = eg
		bz = base.B2i32(eg == 0)
		goto A
	}
	K = cG
	L = u
	ac = u
	ad = J
	ae = t
	goto c
B:
	if bz != 0 {
		ek = aW
		el = J
		goto G
	}
	aa = c + 56
	goto C
D:
	ei = 1
	m.StepsLeft = b - 1
	gH = Fn9797(m, aa, ei, u, aW)
	a = m.M
	b = m.StepsLeft
	gI = m.G1
	if gI == ei {
		g = c
		h = aW
		i = bz
		j = u
		k = aa
		l = t
		n = e
		o = 0
		goto a
	}
	aX = gH
	goto E
F:
	cI = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ej = base.B2i32(uint32(aX) < uint32(cI))
	if uint32(aX) < uint32(cI) {
		bE = aX
		cK = cI
		eo = ej
		a0 = aa
		cL = t
		goto L
	}
	K = 4
	L = 0
	ac = ej
	ad = aa
	ae = t
	goto c
H:
	bA = 0
	em = 4
	bB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gL = base.B2i32(bB == bA)
	if bB == bA {
		K = em
		L = bA
		ac = u
		ad = bB
		ae = gL
		goto c
	}
	bC = em
	bD = bA
	aY = bB
	aZ = c + 56
	goto I
J:
	m.StepsLeft = b - 1
	gN = Fn7534(m, aY, aZ, u)
	a = m.M
	b = m.StepsLeft
	en = 1
	gO = m.G1
	if gO == en {
		g = c
		h = bC
		i = bD
		j = u
		k = aY
		l = aZ
		n = e
		o = en
		goto a
	}
	cJ = gN
	goto K
M:
	ab = cK - bE
	if ab != 0 {
		goto cy
	}
cz:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ab
	bF = ab + 4
	ep = base.B2i32(4096 <= uint32(bF))
	if 4096 <= uint32(bF) {
		f6 = c
		dL = bF
		dM = ab
		dN = ep
		dO = a0
		dP = cL
		dQ = e
		goto b4
	}
	eq = bF
	er = ab
	es = ep
	goto N
cy:
	base.MemoryCopy(m, a0, bE+a0, ab)
	goto cz
O:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = K
	et = c + L
	*(*int32)(unsafe.Add(a, uint32(et)+56)) = 1702195828
	aM = et
	aN = K
	aO = L
	aP = ac
	aQ = ad
	aR = ae
	aS = e
	goto b
Q:
	ex = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ey = ex + 5
	cM = ey
	cN = base.B2i32(4096 <= uint32(ey))
	v = ex
	goto R
S:
	if cN != 0 {
		ez = *(*int32)(unsafe.Add(a, uint32(c)+12))
		a1 = ez
		bH = base.B2i32(ez == 0)
		goto T
	}
	N = cM
	O = v
	ai = v
	aj = bG
	ak = af
	goto d
U:
	if bH != 0 {
		eC = a1
		eD = bG
		goto Z
	}
	ag = c + 56
	goto V
W:
	eA = 1
	m.StepsLeft = b - 1
	gW = Fn9797(m, ag, eA, v, a1)
	a = m.M
	b = m.StepsLeft
	gX = m.G1
	if gX == eA {
		g = c
		h = a1
		i = bH
		j = v
		k = ag
		l = af
		n = e
		o = 2
		goto a
	}
	a2 = gW
	goto X
Y:
	cO = *(*int32)(unsafe.Add(a, uint32(c)+52))
	eB = base.B2i32(uint32(a2) < uint32(cO))
	if uint32(a2) < uint32(cO) {
		bM = a2
		cQ = cO
		eF = eB
		a5 = ag
		cR = af
		goto ae
	}
	N = 5
	O = 0
	ai = eB
	aj = ag
	ak = af
	goto d
aa:
	bI = 0
	eE = 5
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g0 = base.B2i32(bJ == bI)
	if bJ == bI {
		N = eE
		O = bI
		ai = v
		aj = bJ
		ak = g0
		goto d
	}
	bK = eE
	bL = bI
	a3 = bJ
	a4 = c + 56
	goto ab
ac:
	m.StepsLeft = b - 1
	g2 = Fn7534(m, a3, a4, v)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		g = c
		h = bK
		i = bL
		j = v
		k = a3
		l = a4
		n = e
		o = 3
		goto a
	}
	cP = g2
	goto ad
af:
	ah = cQ - bM
	if ah != 0 {
		goto cA
	}
cB:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ah
	bN = ah + 5
	eG = base.B2i32(4096 <= uint32(bN))
	if 4096 <= uint32(bN) {
		f7 = c
		dR = bN
		dS = ah
		dT = eG
		dU = a5
		dV = cR
		dW = e
		goto ca
	}
	eH = bN
	eI = ah
	eJ = eG
	goto ag
cA:
	base.MemoryCopy(m, a5, bM+a5, ah)
	goto cB
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = N
	cS = c + O
	g7 = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	*(*uint8)(unsafe.Add(a, uint32(cS)+60)) = uint8(g7)
	g8 = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(cS)+56)) = g8
	aM = cS
	aN = N
	aO = O
	aP = ai
	aQ = aj
	aR = ak
	aS = e
	goto b
aj:
	eN = *(*int32)(unsafe.Add(a, uint32(c)+52))
	eO = eN + 4
	cT = eO
	cU = base.B2i32(4096 <= uint32(eO))
	w = eN
	goto ak
al:
	if cU != 0 {
		eP = *(*int32)(unsafe.Add(a, uint32(c)+12))
		a6 = eP
		bP = base.B2i32(eP == 0)
		goto am
	}
	P = cT
	Q = w
	ao = w
	ap = bO
	aq = al
	goto e
an:
	if bP != 0 {
		eS = a6
		eT = bO
		goto as
	}
	am = c + 56
	goto ao
ap:
	eQ = 1
	m.StepsLeft = b - 1
	hd = Fn9797(m, am, eQ, w, a6)
	a = m.M
	b = m.StepsLeft
	he = m.G1
	if he == eQ {
		g = c
		h = a6
		i = bP
		j = w
		k = am
		l = al
		n = e
		o = 4
		goto a
	}
	a7 = hd
	goto aq
ar:
	cV = *(*int32)(unsafe.Add(a, uint32(c)+52))
	eR = base.B2i32(uint32(a7) < uint32(cV))
	if uint32(a7) < uint32(cV) {
		bU = a7
		cX = cV
		eV = eR
		ba = am
		cY = al
		goto ax
	}
	P = 4
	Q = 0
	ao = eR
	ap = am
	aq = al
	goto e
at:
	bQ = 0
	eU = 4
	bR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hh = base.B2i32(bR == bQ)
	if bR == bQ {
		P = eU
		Q = bQ
		ao = w
		ap = bR
		aq = hh
		goto e
	}
	bS = eU
	bT = bQ
	a8 = bR
	a9 = c + 56
	goto au
av:
	m.StepsLeft = b - 1
	hj = Fn7534(m, a8, a9, w)
	a = m.M
	b = m.StepsLeft
	hk = m.G1
	if hk == 1 {
		g = c
		h = bS
		i = bT
		j = w
		k = a8
		l = a9
		n = e
		o = 5
		goto a
	}
	cW = hj
	goto aw
ay:
	an = cX - bU
	if an != 0 {
		goto cC
	}
cD:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = an
	bV = an + 4
	eW = base.B2i32(4096 <= uint32(bV))
	if 4096 <= uint32(bV) {
		f8 = c
		dX = bV
		dY = an
		dZ = eW
		d0 = ba
		d1 = cY
		d2 = e
		goto cg
	}
	eX = bV
	eY = an
	eZ = eW
	goto az
cC:
	base.MemoryCopy(m, ba, bU+ba, an)
	goto cD
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = P
	e0 = c + Q
	*(*int32)(unsafe.Add(a, uint32(e0)+56)) = 1819047278
	aM = e0
	aN = P
	aO = Q
	aP = ao
	aQ = ap
	aR = aq
	aS = e
	goto b
aC:
	bX = e1
	goto aD
aE:
	if bX != 0 {
		d = c
		p = E
		bg = cZ
		fl = bX
		bh = bW
		y = ar
		goto a3
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	as = e2
	bY = base.B2i32(4294963199 < uint32(e2-4084))
	goto aF
aG:
	if bY != 0 {
		F = c
		au = as
		b7 = bY
		bd = bW
		be = ar
		goto l
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bb = e3
	bZ = base.B2i32(e3 == 0)
	goto aH
aI:
	if bZ != 0 {
		at = c
		bc = as
		e7 = bb
		e8 = bZ
		b2 = ar
		goto aR
	}
	x = c + 56
	goto aJ
aK:
	e4 = 1
	m.StepsLeft = b - 1
	ht = Fn9797(m, x, e4, as, bb)
	a = m.M
	b = m.StepsLeft
	hu = m.G1
	if hu == e4 {
		g = c
		h = E
		i = as
		j = bb
		k = x
		l = ar
		n = e
		o = 6
		goto a
	}
	R = ht
	goto aL
aM:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	hw = base.B2i32(uint32(b0) <= uint32(R))
	if uint32(b0) <= uint32(R) {
		b6 = c
		c4 = b0
		c5 = R
		c6 = x
		c7 = hw
		goto k
	}
	S = b0 - R
	e5 = 0
	c0 = base.B2i32(S == e5)
	if c0 == e5 {
		goto cE
	}
cF:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = S
	e6 = base.B2i32(4294963199 < uint32(S-4084))
	if 4294963199 < uint32(S-4084) {
		F = c
		au = S
		b7 = e6
		bd = x
		be = c0
		goto l
	}
	hx = *(*int32)(unsafe.Add(a, _consts[15]))
	b1 = hx
	c1 = S
	c2 = e6
	c3 = c0
	goto aN
cE:
	base.MemoryCopy(m, x, R+x, S)
	goto cF
aO:
	m.StepsLeft = b - 1
	Fn3962(m, b1, 16829612, 0)
	a = m.M
	b = m.StepsLeft
	hz = m.G1
	if hz == 1 {
		g = b1
		h = E
		i = c1
		j = c2
		k = x
		l = c3
		n = e
		o = 7
		goto a
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	b3 = *(*int32)(unsafe.Add(a, uint32(at)+8))
	hC = base.B2i32(b3 == 0)
	if b3 == 0 {
		b6 = at
		c4 = bc
		c5 = b3
		c6 = hC
		c7 = b2
		goto k
	}
	b4 = b3
	b5 = at + 56
	goto aT
aU:
	m.StepsLeft = b - 1
	hE = Fn7534(m, b4, b5, bc)
	a = m.M
	b = m.StepsLeft
	hF = m.G1
	if hF == 1 {
		g = at
		h = E
		i = bc
		j = b4
		k = b5
		l = b2
		n = e
		o = 8
		goto a
	}
	e9 = hE
	goto aV
aW:
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(b6)+52)) = fa
	fb = fa
	goto aX
aY:
	*(*int32)(unsafe.Add(a, uint32(aV))) = E >> 1
	bf = F + au + 56
	goto aZ
a0:
	c8 = 0
	hJ = m.G1
	if hJ == 2 {
		goto cG
	}
	T = bf
	b8 = 12
	c9 = 16894050
	b9 = aV
	fc = c8
	fd = c8
cH:
	hU = m.G1
	if hU == 2 {
		goto cI
	}
	fe = c8
cJ:
	h1 = m.G1
	if h1 == 0 {
		goto cK
	}
	ca = fc
	r = fd
cL:
	h3 = m.G1
	if h3 == 0 {
		goto cM
	}
	db = b8
	dc = ca
cN:
	h5 = m.G1
	fj = 0
	if base.B2i32(h5 == fj)|base.B2i32(fe == fj) != 0 {
		goto cO
	}
	dd = dc
cP:
	h8 = m.G1
	if h8 == 0 {
		goto cQ
	}
cR:
	de = dd
m:
	ib = m.G1
	if ib == 0 {
		goto cS
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	im = m.G1
	if im == 1 {
		g = F
		h = bf
		i = au
		j = b7
		k = bd
		l = be
		n = e
		o = 9
		goto a
	}
	cb = fk
	goto a1
cG:
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM - 24
	hN = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(hN)))
	hO = *(*int32)(unsafe.Add(a, uint32(av)))
	hP = *(*int32)(unsafe.Add(a, uint32(av)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(av)+8))
	hR = *(*int32)(unsafe.Add(a, uint32(av)+12))
	hS = *(*int32)(unsafe.Add(a, uint32(av)+16))
	hT = *(*int32)(unsafe.Add(a, uint32(av)+20))
	T = hO
	b8 = hP
	c9 = hQ
	b9 = hR
	fc = hT
	fd = hS
	goto cH
cT:
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(id))) = 0
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih + 4
	ii = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = T
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = db
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = c9
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = b9
	*(*int32)(unsafe.Add(a, uint32(aw)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(aw)+20)) = dc
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il + 24
	fk = 0
	goto n
cI:
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX - 4
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	fe = h0
	goto cJ
cK:
	h2 = m.G0
	ff = h2 - 32
	m.G0 = ff
	ca = base.B2i32(T == 0)
	r = ff
	goto cL
cM:
	if ca == 0 {
		goto cU
	}
	fh = ca
cV:
	*(*int32)(unsafe.Add(a, uint32(r))) = b9
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = T
	h4 = 520
	*(*uint16)(unsafe.Add(a, uint32(r)+12)) = uint16(h4)
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = 4132
	fi = 0
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = fi
	if T != 0 {
		goto cW
	}
	da = fi
cX:
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = da
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = da
	db = r + 4
	dc = fh
	goto cN
cU:
	fg = -1
	if b8 <= 0 {
		de = fg
		goto m
	}
	fh = fg
	goto cV
cW:
	da = b8 - 1
	goto cX
cO:
	m.StepsLeft = b - 1
	h6 = Fn7412(m, db, c9, b9)
	a = m.M
	b = m.StepsLeft
	h7 = m.G1
	if h7 == 1 {
		goto cT
	}
	dd = h6
	goto cP
cQ:
	if T == 0 {
		de = dd
		goto m
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ia = 0
	*(*uint8)(unsafe.Add(a, uint32(h9))) = uint8(ia)
	goto cR
cS:
	m.G0 = r + 32
	fk = de
	goto n
a2:
	io = *(*int32)(unsafe.Add(a, uint32(F)+52))
	*(*int32)(unsafe.Add(a, uint32(F)+52)) = cb + io
	aM = F
	aN = bf
	aO = au
	aP = cb
	aQ = bd
	aR = be
	aS = e
	goto b
a4:
	df = fl
	goto a5
a6:
	if df == 0 {
		goto cY
	}
cZ:
	fo = *(*int32)(unsafe.Add(a, uint32(d)+52))
	fp = fo + 26
	dg = fp
	z = fo
	dh = base.B2i32(4096 <= uint32(fp))
	goto a7
cY:
	ir = base.B2i32(p == 0)
	if p == 0 {
		q = d
		cu = p
		cv = bg
		cw = ir
		aH = bh
		C = y
		Y = e
		goto i
	}
	fm = p & 2
	if fm != 0 {
		q = d
		cu = p
		cv = bg
		cw = fm
		aH = bh
		C = y
		Y = e
		goto i
	}
	fn = *(*int32)(unsafe.Add(a, uint32(p)))
	is = base.B2i32(fn&31 != 20)
	if fn&31 != 20 {
		q = d
		cu = p
		cv = bg
		cw = is
		aH = bh
		C = y
		Y = e
		goto i
	}
	goto cZ
a8:
	if dh != 0 {
		fq = *(*int32)(unsafe.Add(a, uint32(d)+12))
		bi = fq
		cc = base.B2i32(fq == 0)
		goto a9
	}
	az = dg
	bn = z
	aA = z
	A = y
	B = e
	goto f
ba:
	if cc != 0 {
		fs = bi
		ft = e
		goto bf
	}
	ax = d + 56
	goto bb
bc:
	fr = 1
	m.StepsLeft = b - 1
	iw = Fn9797(m, ax, fr, z, bi)
	a = m.M
	b = m.StepsLeft
	ix = m.G1
	if ix == fr {
		g = d
		h = p
		i = bi
		j = z
		k = cc
		l = y
		n = ax
		o = 10
		goto a
	}
	bj = iw
	goto bd
be:
	cd = *(*int32)(unsafe.Add(a, uint32(d)+52))
	iz = base.B2i32(uint32(bj) < uint32(cd))
	if uint32(bj) < uint32(cd) {
		ci = bj
		dj = cd
		fv = iz
		dk = y
		bm = ax
		goto bk
	}
	az = 26
	bn = cd
	aA = 0
	A = y
	B = ax
	goto f
bg:
	ce = 0
	fu = 26
	cf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	iB = base.B2i32(cf == ce)
	if cf == ce {
		az = fu
		bn = z
		aA = ce
		A = iB
		B = cf
		goto f
	}
	cg = fu
	ch = ce
	bk = d + 56
	bl = cf
	goto bh
bi:
	m.StepsLeft = b - 1
	iD = Fn7534(m, bl, bk, z)
	a = m.M
	b = m.StepsLeft
	iE = m.G1
	if iE == 1 {
		g = d
		h = p
		i = cg
		j = z
		k = ch
		l = bk
		n = bl
		o = 11
		goto a
	}
	di = iD
	goto bj
bl:
	ay = dj - ci
	if ay != 0 {
		goto c0
	}
c1:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ay
	cj = ay + 26
	fw = base.B2i32(4096 <= uint32(cj))
	if 4096 <= uint32(cj) {
		f9 = d
		d3 = p
		d4 = cj
		d5 = fw
		d6 = ay
		d7 = dk
		d8 = bm
		goto cm
	}
	fx = cj
	fy = fw
	fz = ay
	goto bm
c0:
	base.MemoryCopy(m, bm, ci+bm, ay)
	goto c1
bn:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = az
	fA = d + 56
	bo = aA + fA
	fB = int32(*(*uint16)(unsafe.Add(a, _consts[16])))
	*(*uint16)(unsafe.Add(a, uint32(bo)+24)) = uint16(fB)
	j0 = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(bo)+16)) = j0
	j1 = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(bo)+8)) = j1
	j2 = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(bo))) = j2
	bp = 0
	iI = m.G0
	dl = iI - 16
	if p == bp {
		goto j
	}
	if p&3 != 0 {
		goto j
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if iJ&31 != 20 {
		goto j
	}
	iK = *(*int32)(unsafe.Add(a, uint32(p+16)))
	dq = iK
o:
	cm = dq
	dr = bo
	s = fA
	ds = fB
	goto bo
j:
	if 44799 < uint32(p) {
		goto c2
	}
	fC = 8
c3:
	ck = int32(uint32(p) >> (uint(fC) % 32))
	if ck == 0 {
		dp = bp
		goto p
	}
	iL = *(*int32)(unsafe.Add(a, _consts[20]))
	if uint32(iL) <= uint32(ck) {
		dp = bp
		goto p
	}
	dm = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(dl)+12)) = dm
	fD = dm + 20
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(dm+16))))
	if iM&1 == 0 {
		goto c4
	}
	dn = fD
c5:
	fE = int32(uint32(ck) >> 9)
	iO = *(*int32)(unsafe.Add(a, uint32(dn)))
	if uint32(iO) <= uint32(fE) {
		cl = bp
		goto q
	}
	iP = *(*int32)(unsafe.Add(a, uint32(dn+4)))
	do = *(*int32)(unsafe.Add(a, uint32(iP+fE<<2)))
	if do == 0 {
		cl = bp
		goto q
	}
	fF = do + 20
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(do+16))))
	if iQ&1 != 0 {
		goto c6
	}
	iR = *(*int32)(unsafe.Add(a, uint32(fF)))
	fG = iR
c7:
	cl = fG + ck&511<<3 + 8
q:
	*(*int32)(unsafe.Add(a, uint32(dl)+8)) = dl + 12
	if cl == 0 {
		goto c8
	}
	iS = *(*int32)(unsafe.Add(a, uint32(cl+4)))
	dp = iS
p:
	dq = dp
	goto o
c2:
	fC = 12
	goto c3
c4:
	iN = *(*int32)(unsafe.Add(a, uint32(fD)))
	dn = iN
	goto c5
c6:
	fG = fF
	goto c7
c8:
	dq = 0
	goto o
bp:
	m.StepsLeft = b - 1
	Fn700(m, d, cm)
	a = m.M
	b = m.StepsLeft
	iU = m.G1
	if iU == 1 {
		g = d
		h = cm
		i = dr
		j = s
		k = ds
		l = A
		n = B
		o = 12
		goto a
	}
	goto bq
br:
	fH = *(*int32)(unsafe.Add(a, uint32(d)+52))
	fI = fH + 1
	dt = fI
	du = base.B2i32(4096 <= uint32(fI))
	U = fH
	goto bs
bt:
	if du != 0 {
		fJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
		cn = base.B2i32(fJ == 0)
		bq = fJ
		goto bu
	}
	aD = d
	W = dt
	X = U
	aE = U
	aF = A
	aG = B
	goto g
bv:
	if cn != 0 {
		br = d
		fM = cn
		fN = bq
		bs = U
		fO = A
		fP = B
		goto bE
	}
	co = 1
	goto bw
bx:
	fK = 1
	m.StepsLeft = b - 1
	iZ = Fn9797(m, s, fK, U, bq)
	a = m.M
	b = m.StepsLeft
	i0 = m.G1
	if i0 == fK {
		g = d
		h = co
		i = bq
		j = s
		k = U
		l = A
		n = B
		o = 13
		goto a
	}
	V = iZ
	goto by
bz:
	aB = *(*int32)(unsafe.Add(a, uint32(d)+52))
	dv = base.B2i32(uint32(aB) <= uint32(V))
	if uint32(aB) <= uint32(V) {
		aD = d
		W = co
		X = 0
		aE = V
		aF = dv
		aG = aB
		goto g
	}
	aC = aB - V
	if aC != 0 {
		goto c9
	}
da:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = aC
	cp = aC + 1
	fL = base.B2i32(uint32(cp) < 4096)
	if uint32(cp) < 4096 {
		aD = d
		W = cp
		X = aC
		aE = fL
		aF = dv
		aG = aB
		goto g
	}
	i2 = *(*int32)(unsafe.Add(a, _consts[15]))
	cq = i2
	dw = cp
	dx = aC
	dy = fL
	dz = dv
	dA = aB
	goto bA
c9:
	base.MemoryCopy(m, s, s+V, aC)
	goto da
bB:
	m.StepsLeft = b - 1
	Fn3962(m, cq, 16829612, 0)
	a = m.M
	b = m.StepsLeft
	i4 = m.G1
	if i4 == 1 {
		g = cq
		h = dw
		i = dx
		j = s
		k = dy
		l = dz
		n = dA
		o = 14
		goto a
	}
	goto bC
bD:
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	cr = 0
	fQ = 1
	cs = *(*int32)(unsafe.Add(a, uint32(br)+8))
	fR = base.B2i32(cs == cr)
	if cs == cr {
		aD = br
		W = fQ
		X = cr
		aE = bs
		aF = fR
		aG = cs
		goto g
	}
	dB = fQ
	dC = cr
	dD = fR
	ct = cs
	goto bG
bH:
	m.StepsLeft = b - 1
	i8 = Fn7534(m, ct, s, bs)
	a = m.M
	b = m.StepsLeft
	i9 = m.G1
	if i9 == 1 {
		g = br
		h = dB
		i = dC
		j = s
		k = bs
		l = dD
		n = ct
		o = 15
		goto a
	}
	fS = i8
	goto bI
bJ:
	*(*int32)(unsafe.Add(a, uint32(aD)+52)) = W
	fT = X + s
	jb = 125
	*(*uint8)(unsafe.Add(a, uint32(fT))) = uint8(jb)
	aM = fT
	aN = W
	aO = X
	aP = s
	aQ = aE
	aR = aF
	aS = aG
	goto b
bK:
	fU = *(*int32)(unsafe.Add(a, uint32(q)+52))
	fV = fU + 2
	dE = fV
	dF = base.B2i32(4096 <= uint32(fV))
	G = fU
	goto bL
bM:
	if dF != 0 {
		fW = *(*int32)(unsafe.Add(a, uint32(q)+12))
		bt = fW
		cx = base.B2i32(fW == 0)
		goto bN
	}
	aK = dE
	aL = G
	bx = aH
	by = C
	goto h
bO:
	if cx != 0 {
		fZ = bt
		f0 = aH
		goto bT
	}
	aI = q + 56
	goto bP
bQ:
	fX = 1
	m.StepsLeft = b - 1
	jg = Fn9797(m, aI, fX, G, bt)
	a = m.M
	b = m.StepsLeft
	jh = m.G1
	if jh == fX {
		g = q
		h = bt
		i = cx
		j = G
		k = aI
		l = C
		n = Y
		o = 16
		goto a
	}
	cy = jg
	goto bR
bS:
	fY = *(*int32)(unsafe.Add(a, uint32(q)+52))
	if uint32(cy) < uint32(fY) {
		cB = cy
		dI = fY
		bw = aI
		dJ = C
		goto bY
	}
	aK = 2
	aL = 0
	bx = aI
	by = C
	goto h
bU:
	dG = 0
	f1 = 2
	dH = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if dH == dG {
		aK = f1
		aL = dG
		bx = dH
		by = C
		goto h
	}
	cz = f1
	cA = dG
	bu = dH
	bv = q + 56
	goto bV
bW:
	m.StepsLeft = b - 1
	jl = Fn7534(m, bu, bv, G)
	a = m.M
	b = m.StepsLeft
	jm = m.G1
	if jm == 1 {
		g = q
		h = cz
		i = cA
		j = G
		k = bu
		l = bv
		n = Y
		o = 17
		goto a
	}
	goto bX
bZ:
	aJ = dI - cB
	if aJ != 0 {
		goto db
	}
dc:
	*(*int32)(unsafe.Add(a, uint32(q)+52)) = aJ
	dK = aJ + 2
	if 4096 <= uint32(dK) {
		ga = q
		gb = dK
		gc = aJ
		gd = G
		ge = bw
		gf = dJ
		gg = Y
		goto cs
	}
	f2 = dK
	f3 = aJ
	goto b0
db:
	base.MemoryCopy(m, bw, cB+bw, aJ)
	goto dc
b1:
	*(*int32)(unsafe.Add(a, uint32(q)+52)) = aK
	f4 = q + aL
	jq = 32123
	*(*uint16)(unsafe.Add(a, uint32(f4)+56)) = uint16(jq)
	f5 = f4
	goto b2
b3:
	m.G0 = aV + 16
	m.StepsLeft = b
	return
b5:
	jt = *(*int32)(unsafe.Add(a, _consts[15]))
	cC = jt
	goto b6
b7:
	m.StepsLeft = b - 1
	Fn3962(m, cC, 16829612, 0)
	a = m.M
	b = m.StepsLeft
	jv = m.G1
	if jv == 1 {
		g = cC
		h = dL
		i = dM
		j = dN
		k = dO
		l = dP
		n = dQ
		o = 18
		goto a
	}
	goto b8
b9:
	base.Wasm_trap_unreachable()
	for {
	}
cb:
	jy = *(*int32)(unsafe.Add(a, _consts[15]))
	cD = jy
	goto cc
cd:
	m.StepsLeft = b - 1
	Fn3962(m, cD, 16829612, 0)
	a = m.M
	b = m.StepsLeft
	jA = m.G1
	if jA == 1 {
		g = cD
		h = dR
		i = dS
		j = dT
		k = dU
		l = dV
		n = dW
		o = 19
		goto a
	}
	goto ce
cf:
	base.Wasm_trap_unreachable()
	for {
	}
ch:
	jD = *(*int32)(unsafe.Add(a, _consts[15]))
	cE = jD
	goto ci
cj:
	m.StepsLeft = b - 1
	Fn3962(m, cE, 16829612, 0)
	a = m.M
	b = m.StepsLeft
	jF = m.G1
	if jF == 1 {
		g = cE
		h = dX
		i = dY
		j = dZ
		k = d0
		l = d1
		n = d2
		o = 20
		goto a
	}
	goto ck
cl:
	base.Wasm_trap_unreachable()
	for {
	}
cn:
	jI = *(*int32)(unsafe.Add(a, _consts[15]))
	cF = jI
	goto co
cp:
	m.StepsLeft = b - 1
	Fn3962(m, cF, 16829612, 0)
	a = m.M
	b = m.StepsLeft
	jK = m.G1
	if jK == 1 {
		g = cF
		h = d3
		i = d4
		j = d5
		k = d6
		l = d7
		n = d8
		o = 21
		goto a
	}
	goto cq
cr:
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	jN = *(*int32)(unsafe.Add(a, _consts[15]))
	d9 = jN
	goto cu
cv:
	m.StepsLeft = b - 1
	Fn3962(m, d9, 16829612, 0)
	a = m.M
	b = m.StepsLeft
	jP = m.G1
	if jP == 1 {
		g = d9
		h = gb
		i = gc
		j = gd
		k = ge
		l = gf
		n = gg
		o = 22
		goto a
	}
	goto cw
cx:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn735(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, i9, ja, jb, jc, jd, N, je, jf, jg, jh, ji, jj, jk, jl, jm int32
	var jn, jo, jp, jq, jr, js, g, fw, fx, a1, a2, J, a3, a4, fy, a5 int32
	var aA, P, K, T, a6, jt, ju, jv, jw, jx, jy, jz, h, jA, jB, fz int32
	var fA, ci, c, e, jC, fB, fC, jD, jE, jF, jG, fD, fE, dN, an, aq int32
	var d, f, i, jH, a7, fF, dO, dP, dQ, jI, fG, jJ, jK, fH, U, jL int32
	var fI, jM, a8, jN, fJ, a9, jO, jP, fK, cj, dR, j, jQ, fL, jR, jS int32
	var fM, dS, fN, jT, ck, fO, fP, jU, jV, fQ, dT, fR, jW, dU, ba, ar int32
	var bb, jX, jY, jZ, fS, j0, fT, dV, j1, cl, j2, j3, j4, j5, fU, dW int32
	var j6, fV, bc, bd, j7, cm, j8, dX, fW, be, fX, fY, fZ, j9, f0, f1 int32
	var dY, cn, k, n, ka, kb, kc, co, kd, f2, f3, f4, f5, F, f6, f7 int32
	var G, o, f8, I, ke, aB, f9, kf, kg, ga, Q, aC, kh, ki, gb, kj int32
	var gc, kk, kl, gd, km, cp, as, kn, dZ, ko, kp, kq, kr, ks, ge, kt int32
	var ku, cq, gf, kv, kw, kx, ky, kz, kA, kB, gg, kC, gh, at, gi, kD int32
	var kE, kF, gj, kG, kH, d0, kI, gk, kJ, kK, kL, kM, kN, kO, kP, gl int32
	var kQ, kR, kS, gm, kT, gn, kU, cr, kV, d1, kW, kX, kY, kZ, k0, gp int32
	var k1, k2, cs, gq, k3, k4, k5, k6, k7, k8, k9, gr, la, gs, au, gt int32
	var lb, lc, ld, gu, le, lf, d2, lg, gv, lh, li, lj, lk, ll, lm, ln int32
	var gw, lo, lp, lq, gx, lr, gy, ls, lt, ct, lu, gz, lv, lw, lx, ly int32
	var lz, d3, lA, lB, lC, aD, d4, d5, lD, lE, lF, lG, lH, lI, lJ, d6 int32
	var lK, lL, lM, gA, gB, d7, gC, gD, d8, lN, gE, lO, lP, d9, lQ, lR int32
	var ea, lS, lT, gF, lU, gG, lV, gH, gI, lW, lX, lY, lZ, l1, l2, eb int32
	var l3, l4, l5, gJ, l6, ec, l7, l8, cu, l9, gK, ma, mb, mc, md, me int32
	var ed, mf, mg, mh, aE, ee, ef, mi, mj, mk, ml, mm, mn, mo, eg, mp int32
	var mq, mr, gL, gM, eh, gN, gO, ei, ms, gP, mt, mu, ej, mv, mw, ek int32
	var mx, my, gQ, mz, gR, mA, gS, gT, mB, mC, mD, mE, mF, mG, el, mH int32
	var mI, mJ, gU, mK, em, mL, cv, mM, cw, mN, mO, mP, mQ, mR, en, mS int32
	var mT, mU, bf, gV, gW, mV, mW, mX, mY, mZ, m0, m1, bg, m2, m3, gX int32
	var gY, av, gZ, bh, m4, m5, m6, g0, m7, m8, eo, m9, cx, na, bi, nb int32
	var nc, g1, nd, cy, ne, g2, nf, cz, ng, nh, ni, ep, nj, eq, nk, nl int32
	var nm, cA, cB, cC, nn, no, np, nq, nr, ns, er, nt, nu, nv, g3, nw int32
	var es, nx, cD, cE, ny, cF, nz, nA, nB, nC, nD, et, nE, nF, nG, bj int32
	var g4, g5, nH, nI, nJ, nK, nL, nM, nN, bk, nO, nP, g6, g7, aw, g8 int32
	var bl, nQ, nR, nS, g9, nT, nU, eu, nV, cG, nW, bm, nX, nY, ha, nZ int32
	var cH, n0, hb, n1, cI, n2, n3, n4, ev, n5, ew, n6, n7, n8, cJ, cK int32
	var cL, n9, oa, ob, oc, od, oe, ex, of, og, oh, hc, oi, cM, oj, hd int32
	var he, cN, hf, hg, hh, hi, hj, bn, R, bo, ae, bp, af, ag, ah, ok int32
	var hk, ol, hl, hm, om, aF, ax, H, ay, on, oo, op, oq, or, os, aG int32
	var ot, ou, ov, ow, ox, oy, aH, ey, aI, hn, ho, cO, oz, oA, oB, oC int32
	var oD, oE, oF, bq, oG, oH, cP, hp, cQ, br, oI, hq, bs, ez, oJ, eA int32
	var eB, X, hr, aJ, cR, V, cS, W, hs, eC, S, L, oK, cT, oL, cU int32
	var oM, ht, cV, oN, eD, aK, hu, hv, hw, hx, eE, hy, hz, hA, eF, hB int32
	var hC, oO, bt, eG, eH, Y, hD, Z, oP, hE, oQ, eI, hF, hG, ai, hH int32
	var aj, bu, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, oR, hR, hS, aL, aM int32
	var aa, eJ, oS, cW, oT, cX, oU, hT, cY, oV, eK, aN, hU, hV, hW, hX int32
	var eL, hY, hZ, h0, eM, h1, h2, oW, bv, eN, eO, ab, h3, ac, oX, h4 int32
	var oY, eP, h5, h6, ak, h7, al, bw, h8, h9, ia, ib, ic, id, ie, ig int32
	var ih, oZ, ii, ij, aO, aP, ad, eQ, o0, eR, ao, o1, eS, am, eT, eU int32
	var eV, ik, cZ, c0, eW, il, im, in, io, ip, iq, ir, o2, is, it, o3 int32
	var o4, o5, o6, o7, o8, o9, iu, pa, pb, pc, pd, pe, pf, pg, iv, ph int32
	var pi, aQ, eX, pj, iw, pk, pl, pm, pn, po, pp, pq, pr, ix, ps, pt int32
	var pu, pv, pw, px, py, eY, eZ, pz, iy, pA, pB, pC, pD, pE, pF, pG int32
	var iz, pH, pI, pJ, pK, pL, pM, pN, iA, pO, pP, aR, e0, pQ, iB, pR int32
	var pS, pT, pU, pV, pW, pX, pY, iC, pZ, p0, p1, p2, p3, iD, p4, p5 int32
	var e1, e2, e3, e4, e5, p6, iE, p7, p8, p9, qa, qb, qc, qd, iF, qe int32
	var qf, qg, qh, qi, qj, qk, iG, ql, qm, aS, e6, qn, iH, qo, qp, qq int32
	var qr, qs, qt, qu, qv, iI, qw, qx, qy, qz, qA, qB, qC, e7, e8, e9 int32
	var fa, fb, qD, iJ, qE, qF, qG, qH, qI, qJ, qK, iK, qL, qM, qN, qO int32
	var qP, qQ, qR, iL, qS, qT, aT, fc, qU, iM, qV, qW, qX, qY, qZ, q0 int32
	var q1, q2, iN, q3, q4, q5, q6, q7, q8, q9, c1, c2, c3, c4, c5, ra int32
	var iO, az, ap, aU, aV, aW, rb, bx, iP, iQ, fd, iR, c6, rc, c7, c8 int32
	var c9, da, db, dc, rd, re, rf, rg, rh, ri, aX, rj, rk, rl, iS, rm int32
	var dd, rn, ro, de, rp, rq, rr, df, rs, rt, by, bz, bA, bB, bC, bD int32
	var bE, bF, bG, aY, bH, bI, bJ, bK, bL, bM, ru, rv, rw, bN, bO, bP int32
	var bQ, bR, bS, bT, aZ, bU, bV, bW, bX, bY, bZ, b0, b1, rx, ry, rz int32
	var dg, dh, di, dj, dk, dl, dm, dn, b2, do, dp, dq, dr, ds, dt, du int32
	var rA, rB, rC, b3, a0, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce int32
	var cf, cg, ch, rD, rE, rF, fe, dv, dw, dx, dy, dz, dA, dB, dC, dD int32
	var dE, dF, dG, dH, dI, dJ, rG, rH, dK, rI, rJ, rK, iT, ff, fg, fh int32
	var fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, rL, rM, dL, rN int32
	var rO, rP, iU, iV, dM, iW, iX, iY, iZ, i0, i1, i2, i3, fu, i4, i5 int32
	var i6, i7, rQ, rR, rS, fv, rT, rU, rV, p, q, r, s, t, u, v int32
	var w, x, y, z, A, B, C, D, E, rW, rX, rY, rZ, r0, r1, O int32
	var r2, r3, r4 int32
	var r5, i8 int64
	_, _, _, _, _, _, _, _ = oP, oQ, oX, oY, pk, pR, qo, qV
	l = 0
	i9 = m.G1
	if i9 == 2 {
		goto S
	}
	g = l0
	fw = l
	fx = l
	a1 = l
	a2 = l
	J = l
	a3 = l
	a4 = l
	fy = l
	a5 = l
	aA = l
	P = l
	K = l
	T = l
	a6 = l
T:
	jt = m.G1
	if jt == 2 {
		goto U
	}
	h = l
V:
	jA = m.G1
	if jA == 0 {
		goto W
	}
	ci = fw
	c = fx
	e = fy
X:
	jC = m.G1
	if jC == 0 {
		goto Y
	}
	dN = ci
	an = a1
	aq = a2
	d = a3
	f = a4
	i = a6
Z:
	jH = m.G1
	if jH == 0 {
		goto aa
	}
	dP = dN
	dQ = a5
ab:
	jI = m.G1
	fG = 0
	if base.B2i32(jI == fG)|base.B2i32(h == fG) != 0 {
		goto ac
	}
ad:
	jK = m.G1
	if jK == 0 {
		goto ae
	}
	fH = dP
	U = dQ
af:
	jL = m.G1
	if jL == 0 {
		goto ag
	}
	cj = fH
	dR = aq
	j = aA
ah:
	jQ = m.G1
	if jQ == 0 {
		goto ai
	}
	ba = cj
	ar = an
	bb = dR
aj:
	jX = m.G1
	if jX|bb != 0 {
		goto ak
	}
	dV = ba >> 1
al:
	j1 = m.G1
	if j1 == 0 {
		goto am
	}
	cl = dV
an:
	j2 = m.G1
	if j2|cl != 0 {
		goto ao
	}
	dW = ar >> 1
ap:
	j6 = m.G1
	if j6 == 0 {
		goto aq
	}
ar:
	fV = dW
	bc = ar
	bd = bb
as:
	j7 = m.G1
	if j7 != 0 {
		goto at
	}
	cm = f & -3
au:
	j8 = m.G1
	if j8 == 0 {
		goto av
	}
	dY = cm
	cn = bd
	k = P
	n = T
aw:
	ka = m.G1
	if base.B2i32(ka == 0)|base.B2i32(h == 3) != 0 {
		goto ax
	}
	co = bc
ay:
	kd = m.G1
	if kd == 0 {
		goto az
	}
	f4 = dY
	f5 = cn
	F = U
	f6 = K
aA:
	f7 = f4
	G = co
	o = f5
	f8 = J
	I = f6
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ke = m.G1
	if ke == 0 {
		goto aC
	}
	cp = f7
	as = f8
aD:
	kn = m.G1
	if base.B2i32(kn == 0)|base.B2i32(h == 4) != 0 {
		goto aE
	}
	gn = cp
aF:
	kU = m.G1
	if kU != 0 {
		goto aG
	}
	cr = c + 12
aH:
	kV = m.G1
	if base.B2i32(kV == 0)|base.B2i32(h == 5) != 0 {
		goto aI
	}
	gy = cr
aJ:
	ls = m.G1
	if ls == 0 {
		goto aK
	}
	ct = gy
aL:
	lu = m.G1
	if base.B2i32(lu == 0)|base.B2i32(h == 6) != 0 {
		goto aM
	}
	ec = ct
aN:
	l7 = m.G1
	if l7 == 0 {
		goto aO
	}
	cu = ec
aP:
	l9 = m.G1
	if base.B2i32(l9 == 0)|base.B2i32(h == 7) != 0 {
		goto aQ
	}
	em = cu
aR:
	mL = m.G1
	if mL == 0 {
		goto aS
	}
	cv = em
aT:
	mM = m.G1
	if base.B2i32(mM == 0)|base.B2i32(h == 8) != 0 {
		goto aU
	}
	es = cv
aV:
	nx = m.G1
	if nx == 0 {
		goto aW
	}
	cD = es
	cE = as
aX:
	ny = m.G1
	if base.B2i32(ny == 0)|base.B2i32(h == 9) != 0 {
		goto aY
	}
	cM = cE
aZ:
	oj = m.G1
	if oj == 0 {
		goto a0
	}
	hg = cD
	hh = G
	hi = o
	hj = I
a1:
	bn = hg
	R = hh
	bo = hi
	ae = cM
	bp = F
	af = k
	ag = hj
	ah = n
f:
	ok = m.G1
	if ok == 0 {
		goto a2
	}
	aF = g
	ax = bn
	H = bo
	ay = bp
a3:
	on = m.G1
	if base.B2i32(on == 0)|base.B2i32(h == 10) != 0 {
		goto a4
	}
	dd = aF
a5:
	rn = m.G1
	if rn == 0 {
		goto a6
	}
	de = dd
a7:
	rp = m.G1
	if base.B2i32(rp == 0)|base.B2i32(h == 11) != 0 {
		goto a8
	}
	df = de
a9:
	rs = m.G1
	if rs == 0 {
		goto ba
	}
	by = df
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
	ru = m.G1
	if base.B2i32(ru == 0)|base.B2i32(bB == 12) != 0 {
		goto bb
	}
bc:
	rw = m.G1
	if rw == 0 {
		goto bd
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
	rx = m.G1
	if base.B2i32(rx == 0)|base.B2i32(bQ == 13) != 0 {
		goto be
	}
bf:
	rz = m.G1
	if rz == 0 {
		goto bg
	}
	dg = bN
	dh = bO
	di = bP
	dj = bQ
	dk = bR
	dl = bS
	dm = bT
	dn = aZ
	b2 = bU
	do = bV
	dp = bW
	dq = bX
	dr = bY
	ds = bZ
	dt = b0
	du = b1
v:
	rA = m.G1
	if base.B2i32(rA == 0)|base.B2i32(dj == 14) != 0 {
		goto bh
	}
bi:
	rC = m.G1
	if rC == 0 {
		goto bj
	}
	b3 = dg
	a0 = dh
	b4 = di
	b5 = dj
	b6 = dk
	b7 = dl
	b8 = dm
	b9 = dn
	ca = b2
	cb = do
	cc = dp
	cd = dq
	ce = dr
	cf = ds
	cg = dt
	ch = du
q:
	rD = m.G1
	if base.B2i32(rD == 0)|base.B2i32(b5 == 15) != 0 {
		goto bk
	}
bl:
	rF = m.G1
	if rF == 0 {
		goto bm
	}
	fe = b3
	dv = a0
	dw = b4
	dx = b5
	dy = b6
	dz = b7
	dA = b8
	dB = b9
	dC = ca
	dD = cb
	dE = cc
	dF = cd
	dG = ce
	dH = cf
	dI = cg
	dJ = ch
w:
	rG = m.G1
	if rG == 0 {
		goto bn
	}
	dK = fe
bo:
	rI = m.G1
	if base.B2i32(rI == 0)|base.B2i32(dx == 16) != 0 {
		goto bp
	}
bq:
	rK = m.G1
	if rK == 0 {
		goto br
	}
	iT = dK
	ff = dv
	fg = dw
	fh = dx
	fi = dy
	fj = dz
	fk = dA
	fl = dB
	fm = dC
	fn = dD
	fo = dE
	fp = dF
	fq = dG
	fr = dH
	fs = dI
	ft = dJ
bs:
	rL = m.G1
	if rL == 0 {
		goto bt
	}
	dL = iT
bu:
	rN = m.G1
	if base.B2i32(rN == 0)|base.B2i32(fh == 17) != 0 {
		goto bv
	}
bw:
	rP = m.G1
	if rP == 0 {
		goto bx
	}
	iU = dL
	iV = ff
	dM = fg
	iW = fh
	iX = fi
	iY = fj
	iZ = fk
	i0 = fl
	i1 = fm
	i2 = fn
	i3 = fo
	fu = fp
	i4 = fq
	i5 = fr
	i6 = fs
	i7 = ft
by:
	rQ = m.G1
	if rQ == 0 {
		goto bz
	}
	fv = iU
bA:
	rT = m.G1
	if base.B2i32(rT == 0)|base.B2i32(iW == 18) != 0 {
		goto bB
	}
bC:
	rV = m.G1
	if rV == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc - 60
	jd = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(jd)))
	je = *(*int32)(unsafe.Add(a, uint32(N)))
	jf = *(*int32)(unsafe.Add(a, uint32(N)+8))
	jg = *(*int32)(unsafe.Add(a, uint32(N)+12))
	jh = *(*int32)(unsafe.Add(a, uint32(N)+16))
	ji = *(*int32)(unsafe.Add(a, uint32(N)+20))
	jj = *(*int32)(unsafe.Add(a, uint32(N)+24))
	jk = *(*int32)(unsafe.Add(a, uint32(N)+28))
	jl = *(*int32)(unsafe.Add(a, uint32(N)+32))
	jm = *(*int32)(unsafe.Add(a, uint32(N)+36))
	jn = *(*int32)(unsafe.Add(a, uint32(N)+40))
	jo = *(*int32)(unsafe.Add(a, uint32(N)+44))
	jp = *(*int32)(unsafe.Add(a, uint32(N)+48))
	jq = *(*int32)(unsafe.Add(a, uint32(N)+52))
	jr = *(*int32)(unsafe.Add(a, uint32(N)+56))
	js = *(*int32)(unsafe.Add(a, uint32(N)+4))
	g = je
	fw = js
	fx = jf
	a1 = jg
	a2 = jh
	J = jj
	a3 = ji
	a4 = jk
	fy = jl
	a5 = jm
	aA = jn
	P = jo
	K = jp
	T = jq
	a6 = jr
	goto T
a:
	rW = m.G2
	rX = *(*int32)(unsafe.Add(a, uint32(rW)))
	*(*int32)(unsafe.Add(a, uint32(rX))) = E
	rY = m.G2
	rZ = m.G2
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)))
	*(*int32)(unsafe.Add(a, uint32(rY))) = r0 + 4
	r1 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(r1)))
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
	r2 = m.G2
	r3 = m.G2
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)))
	*(*int32)(unsafe.Add(a, uint32(r2))) = r4 + 60
	m.StepsLeft = b
	return 0
U:
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw - 4
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	h = jz
	goto V
W:
	jB = m.G0
	fz = jB - 80
	m.G0 = fz
	fA = *(*int32)(unsafe.Add(a, uint32(g)))
	ci = base.B2i32(fA == 0)
	c = fz
	e = fA
	goto X
Y:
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
	fB = e & 3
	if fB != 0 {
		by = g
		bz = fB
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
	fC = *(*int32)(unsafe.Add(a, uint32(e)))
	jD = base.B2i32(fC&31 != 12)
	if fC&31 != 12 {
		by = g
		bz = jD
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
	jE = *(*int32)(unsafe.Add(a, uint32(g)+12))
	jF = *(*int32)(unsafe.Add(a, uint32(g)+8))
	jG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fE = fD & -2
	dN = fE
	an = fD
	aq = fE
	d = jG
	f = jF
	i = jE
	goto Z
aa:
	a7 = dN
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fF = base.B2i32(a7 == 17216376)
	if a7 == 17216376 {
		fH = a7
		U = fF
		goto af
	}
	dO = *(*int32)(unsafe.Add(a, uint32(a7)+52))
	if dO != 0 {
		a7 = dO
		goto bE
	}
	dP = dO
	dQ = fF
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn3988(m, aq, 17216376)
	a = m.M
	b = m.StepsLeft
	jJ = m.G1
	if jJ == 1 {
		p = g
		q = dP
		r = c
		s = an
		t = aq
		u = J
		v = d
		w = f
		x = e
		y = dQ
		z = aA
		A = P
		B = K
		C = T
		D = i
		E = 0
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	fI = e + 20
	if an&1 == 0 {
		goto bF
	}
	a8 = fI
bG:
	jN = base.B2i32(d == 0)
	if d == 0 {
		bN = g
		bO = jN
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
	fJ = d & 3
	if fJ != 0 {
		bN = g
		bO = fJ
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
	jO = base.B2i32(a9&8192 == 0)
	if a9&8192 == 0 {
		goto bH
	}
	fK = int32(uint32(a9)>>15) & 127
bI:
	cj = base.B2i32(fK <= 0)
	dR = jO
	j = a8
	goto ah
bF:
	jM = *(*int32)(unsafe.Add(a, uint32(fI)))
	a8 = jM
	goto bG
bH:
	jP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fK = jP
	goto bI
ai:
	if cj != 0 {
		fV = cj
		bc = an
		bd = dR
		goto as
	}
	fL = *(*int32)(unsafe.Add(a, uint32(d)))
	if fL&8192 != 0 {
		goto bJ
	}
	jR = *(*int32)(unsafe.Add(a, uint32(d+20)))
	jS = *(*int32)(unsafe.Add(a, uint32(d+12)))
	fM = jR
	dS = jS
bK:
	fN = 2
	if dS == 0 {
		ck = fN
		goto x
	}
	if dS <= 0 {
		ck = fN
		goto x
	}
	jT = *(*int32)(unsafe.Add(a, uint32(fM+0)))
	ck = jT
x:
	fO = 1
	fP = *(*int32)(unsafe.Add(a, uint32(d)))
	if fP&8192 != 0 {
		goto bL
	}
	jU = *(*int32)(unsafe.Add(a, uint32(d+20)))
	jV = *(*int32)(unsafe.Add(a, uint32(d+12)))
	fQ = jU
	dT = jV
bM:
	fR = 2
	if dT == 0 {
		dU = fR
		goto y
	}
	if dT <= fO {
		dU = fR
		goto y
	}
	jW = *(*int32)(unsafe.Add(a, uint32(fQ+4)))
	dU = jW
y:
	ba = ck
	ar = dU
	bb = base.B2i32(ck&fO == 0)
	goto aj
bJ:
	fM = d + 12
	dS = int32(uint32(fL)>>15) & 127
	goto bK
bL:
	fQ = d + 12
	dT = int32(uint32(fP)>>15) & 127
	goto bM
ak:
	jY = m.G1
	if base.B2i32(jY == 0)|base.B2i32(h == 1) != 0 {
		goto bN
	}
	fT = ba
bO:
	dV = fT
	goto al
bN:
	m.StepsLeft = b - 1
	jZ = Fn5870(m, ba)
	a = m.M
	b = m.StepsLeft
	fS = 1
	j0 = m.G1
	if j0 == fS {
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
		E = fS
		goto a
	}
	fT = jZ
	goto bO
am:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dV
	cl = base.B2i32(ar&1 == 0)
	goto an
ao:
	j3 = m.G1
	if base.B2i32(j3 == 0)|base.B2i32(h == 2) != 0 {
		goto bP
	}
	fU = cl
bQ:
	dW = fU
	goto ap
bP:
	m.StepsLeft = b - 1
	j4 = Fn5870(m, ar)
	a = m.M
	b = m.StepsLeft
	j5 = m.G1
	if j5 == 1 {
		p = g
		q = cl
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
	fU = j4
	goto bQ
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dW
	goto ar
at:
	cm = fV
	goto au
av:
	if cm == 0 {
		goto bR
	}
	dX = *(*int32)(unsafe.Add(a, _consts[22]))
	fW = f & 3
	if fW != 0 {
		dg = g
		dh = fW
		di = c
		dj = h
		dk = bc
		dl = bd
		dm = J
		dn = d
		b2 = f
		do = e
		dp = U
		dq = j
		dr = P
		ds = K
		dt = dX
		du = i
		goto v
	}
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	if be&31 != 7 {
		dg = g
		dh = be
		di = c
		dj = h
		dk = bc
		dl = bd
		dm = J
		dn = d
		b2 = f
		do = e
		dp = U
		dq = j
		dr = P
		ds = K
		dt = dX
		du = i
		goto v
	}
	fX = 0
	fY = base.B2i32(be&8192 == fX)
	if fY == fX {
		goto bS
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	f0 = be
	f1 = j9
bT:
	dY = f0
	cn = fY
	k = f1
	n = dX
	goto aw
bR:
	bn = cm
	R = 0
	bo = bd
	ae = J
	bp = U
	af = P
	ag = K
	ah = T
	goto f
bS:
	fZ = int32(uint32(be) >> 15)
	f0 = fZ
	f1 = fZ & 127
	goto bT
ax:
	m.StepsLeft = b - 1
	kb = Fn4444(m, k, 8)
	a = m.M
	b = m.StepsLeft
	kc = m.G1
	if kc == 1 {
		p = g
		q = dY
		r = c
		s = bc
		t = cn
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
	co = kb
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = co
	f2 = base.B2i32(k <= 0)
	if k <= 0 {
		bn = f2
		R = co
		bo = cn
		ae = J
		bp = U
		af = k
		ag = K
		ah = n
		goto f
	}
	f3 = 0
	f4 = f2
	f5 = f3
	F = f + 12
	f6 = f3
	goto aA
aC:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if aB&8192 == 0 {
		goto bU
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
	ga = F
bV:
	Q = *(*int32)(unsafe.Add(a, uint32(ga+I)))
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
		goto bW
	}
	if aC&4128768 == 0 {
		fe = g
		dv = Q
		dw = c
		dx = h
		dy = G
		dz = o
		dA = aC
		dB = d
		dC = f
		dD = e
		dE = F
		dF = j
		dG = k
		dH = I
		dI = n
		dJ = i
		goto w
	}
	gb = Q + 12
bX:
	kj = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = kj
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+1)))
	kk = base.B2i32(gc&32 == 0)
	if gc&32 == 0 {
		goto bY
	}
	gd = Q + 12
bZ:
	km = *(*int32)(unsafe.Add(a, uint32(gd)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = km
	cp = c + 24
	as = kk
	goto aD
bU:
	f9 = *(*int32)(unsafe.Add(a, uint32(F)))
	kf = base.B2i32(f9 <= o)
	if f9 <= o {
		bn = kf
		R = G
		bo = o
		ae = aB
		bp = F
		af = k
		ag = I
		ah = n
		goto f
	}
	kg = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ga = kg
	goto bV
bW:
	kh = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if kh < 2 {
		fe = g
		dv = Q
		dw = c
		dx = h
		dy = G
		dz = o
		dA = aC
		dB = d
		dC = f
		dD = e
		dE = F
		dF = j
		dG = k
		dH = I
		dI = n
		dJ = i
		goto w
	}
	ki = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	gb = ki
	goto bX
bY:
	kl = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	gd = kl
	goto bZ
aE:
	dZ = 0
	ko = m.G1
	if ko == 2 {
		goto b0
	}
	cq = cp
	gf = dZ
b1:
	kv = m.G1
	if kv == 2 {
		goto b2
	}
	gg = dZ
b3:
	kC = m.G1
	if kC == 0 {
		goto b4
	}
	at = gf
	gi = dZ
b5:
	kD = m.G1
	if kD == 0 {
		goto b6
	}
b7:
	kF = m.G1
	gj = 0
	if base.B2i32(kF == gj)|base.B2i32(gg == gj) != 0 {
		goto b8
	}
	d0 = at
b9:
	kI = m.G1
	if kI == 0 {
		goto ca
	}
cb:
	gk = d0
cc:
	kJ = m.G1
	if kJ == 0 {
		goto cd
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	kT = m.G1
	if kT == 1 {
		p = g
		q = cp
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
	gn = gm
	goto aF
b0:
	kp = m.G2
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = kr - 8
	ks = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(ks)))
	kt = *(*int32)(unsafe.Add(a, uint32(ge)))
	ku = *(*int32)(unsafe.Add(a, uint32(ge)+4))
	cq = kt
	gf = ku
	goto b1
ce:
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(kL))) = 0
	kM = m.G2
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = kO + 4
	kP = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = cq
	*(*int32)(unsafe.Add(a, uint32(gl)+4)) = at
	kQ = m.G2
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	*(*int32)(unsafe.Add(a, uint32(kQ))) = kS + 8
	gm = 0
	goto z
b2:
	kw = m.G2
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = ky - 4
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	gg = kB
	goto b3
b4:
	gh = *(*int32)(unsafe.Add(a, uint32(cq)))
	at = gh
	gi = base.B2i32(gh == 0)
	goto b5
b6:
	if gi != 0 {
		goto A
	}
	if at&3 != 0 {
		goto A
	}
	kE = *(*int32)(unsafe.Add(a, uint32(at)))
	if kE&31 == 5 {
		gk = at
		goto cc
	}
A:
	goto b7
b8:
	m.StepsLeft = b - 1
	kG = Fn6063(m, at, 5, 16860276, 3377)
	a = m.M
	b = m.StepsLeft
	kH = m.G1
	if kH == 1 {
		goto ce
	}
	d0 = kG
	goto b9
ca:
	*(*int32)(unsafe.Add(a, uint32(cq))) = d0
	goto cb
cd:
	gm = gk
	goto z
aG:
	cr = gn
	goto aH
aI:
	d1 = 0
	kW = m.G1
	if kW == 2 {
		goto cf
	}
	cs = cr
	gq = d1
cg:
	k3 = m.G1
	if k3 == 2 {
		goto ch
	}
	gr = d1
ci:
	la = m.G1
	if la == 0 {
		goto cj
	}
	au = gq
	gt = d1
ck:
	lb = m.G1
	if lb == 0 {
		goto cl
	}
cm:
	ld = m.G1
	gu = 0
	if base.B2i32(ld == gu)|base.B2i32(gr == gu) != 0 {
		goto cn
	}
	d2 = au
co:
	lg = m.G1
	if lg == 0 {
		goto cp
	}
cq:
	gv = d2
cr:
	lh = m.G1
	if lh == 0 {
		goto cs
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	lr = m.G1
	if lr == 1 {
		p = g
		q = cr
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
	gy = gx
	goto aJ
cf:
	kX = m.G2
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kX))) = kZ - 8
	k0 = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(k0)))
	k1 = *(*int32)(unsafe.Add(a, uint32(gp)))
	k2 = *(*int32)(unsafe.Add(a, uint32(gp)+4))
	cs = k1
	gq = k2
	goto cg
ct:
	li = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(lj))) = 0
	lk = m.G2
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = lm + 4
	ln = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = cs
	*(*int32)(unsafe.Add(a, uint32(gw)+4)) = au
	lo = m.G2
	lp = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = lq + 8
	gx = 0
	goto B
ch:
	k4 = m.G2
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = k6 - 4
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	gr = k9
	goto ci
cj:
	gs = *(*int32)(unsafe.Add(a, uint32(cs)))
	au = gs
	gt = base.B2i32(gs == 0)
	goto ck
cl:
	if gt != 0 {
		goto C
	}
	if au&3 != 0 {
		goto C
	}
	lc = *(*int32)(unsafe.Add(a, uint32(au)))
	if lc&31 == 5 {
		gv = au
		goto cr
	}
C:
	goto cm
cn:
	m.StepsLeft = b - 1
	le = Fn6063(m, au, 5, 16860276, 3377)
	a = m.M
	b = m.StepsLeft
	lf = m.G1
	if lf == 1 {
		goto ct
	}
	d2 = le
	goto co
cp:
	*(*int32)(unsafe.Add(a, uint32(cs))) = d2
	goto cq
cs:
	gx = gv
	goto B
aK:
	lt = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ct = lt
	goto aL
aM:
	gz = 0
	lv = m.G1
	if lv == 2 {
		goto cu
	}
	aD = ct
	d4 = n
	d5 = gz
cv:
	lD = m.G1
	if lD == 2 {
		goto cw
	}
	d6 = gz
cx:
	lK = m.G1
	lL = m.G1
	if lL != 0 {
		goto cy
	}
	lM = *(*int32)(unsafe.Add(a, uint32(aD)))
	gA = 127
	gB = int32(uint32(lM)>>22) & gA
	d7 = gB
	gC = base.B2i32(gB != gA)
cz:
	if gC != 0 {
		goto cA
	}
	gD = 1
cB:
	d8 = 0
	lN = m.G1
	if base.B2i32(lN == d8)|base.B2i32(d6 == d8) != 0 {
		goto cC
	}
	gE = d8
cD:
	if gE != 0 {
		goto cE
	}
	d9 = d7
cF:
	lQ = m.G1
	if lQ == 0 {
		goto cG
	}
	ea = d9
cH:
	lS = m.G1
	if base.B2i32(lS == 0)|base.B2i32(d6 == 1) != 0 {
		goto cI
	}
	gG = aD
cJ:
	lV = m.G1
	if lV == 0 {
		goto cK
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	l6 = m.G1
	if l6 == 1 {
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
		E = 6
		goto a
	}
	ec = gJ
	goto aN
cu:
	lw = m.G2
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = ly - 12
	lz = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(lz)))
	lA = *(*int32)(unsafe.Add(a, uint32(d3)))
	lB = *(*int32)(unsafe.Add(a, uint32(d3)+8))
	lC = *(*int32)(unsafe.Add(a, uint32(d3)+4))
	aD = lA
	d4 = lC
	d5 = lB
	goto cv
E:
	lW = m.G2
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	*(*int32)(unsafe.Add(a, uint32(lX))) = gI
	lY = m.G2
	lZ = m.G2
	l1 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	*(*int32)(unsafe.Add(a, uint32(lY))) = l1 + 4
	l2 = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = aD
	*(*int32)(unsafe.Add(a, uint32(eb)+4)) = d4
	*(*int32)(unsafe.Add(a, uint32(eb)+8)) = gH
	l3 = m.G2
	l4 = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = l5 + 12
	gJ = 0
	goto D
cw:
	lE = m.G2
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(lE))) = lG - 4
	lH = m.G2
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	d6 = lJ
	goto cx
cy:
	d7 = d5
	gC = d5
	goto cz
cA:
	gD = lK
	goto cB
cC:
	gE = gD
	goto cD
cE:
	m.StepsLeft = b - 1
	lO = Fn3537(m, aD)
	a = m.M
	b = m.StepsLeft
	lP = m.G1
	if lP == 1 {
		gH = d7
		gI = 0
		goto E
	}
	d9 = lO
	goto cF
cG:
	m.StepsLeft = b - 1
	lR = Fn3544(m, d9)
	a = m.M
	b = m.StepsLeft
	ea = lR
	goto cH
cI:
	m.StepsLeft = b - 1
	lT = Fn7525(m, aD, ea, d4, 0, 2)
	a = m.M
	b = m.StepsLeft
	gF = 1
	lU = m.G1
	if lU == gF {
		gH = ea
		gI = gF
		goto E
	}
	gG = lT
	goto cJ
cK:
	gJ = gG
	goto D
aO:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ec
	l8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cu = l8
	goto aP
aQ:
	gK = 0
	ma = m.G1
	if ma == 2 {
		goto cL
	}
	aE = cu
	ee = n
	ef = gK
cM:
	mi = m.G1
	if mi == 2 {
		goto cN
	}
	eg = gK
cO:
	mp = m.G1
	mq = m.G1
	if mq != 0 {
		goto cP
	}
	mr = *(*int32)(unsafe.Add(a, uint32(aE)))
	gL = 127
	gM = int32(uint32(mr)>>22) & gL
	eh = gM
	gN = base.B2i32(gM != gL)
cQ:
	if gN != 0 {
		goto cR
	}
	gO = 1
cS:
	ei = 0
	ms = m.G1
	if base.B2i32(ms == ei)|base.B2i32(eg == ei) != 0 {
		goto cT
	}
	gP = ei
cU:
	if gP != 0 {
		goto cV
	}
	ej = eh
cW:
	mv = m.G1
	if mv == 0 {
		goto cX
	}
	ek = ej
cY:
	mx = m.G1
	if base.B2i32(mx == 0)|base.B2i32(eg == 1) != 0 {
		goto cZ
	}
	gR = aE
c0:
	mA = m.G1
	if mA == 0 {
		goto c1
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	mK = m.G1
	if mK == 1 {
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
		E = 7
		goto a
	}
	em = gU
	goto aR
cL:
	mb = m.G2
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(mb))) = md - 12
	me = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(me)))
	mf = *(*int32)(unsafe.Add(a, uint32(ed)))
	mg = *(*int32)(unsafe.Add(a, uint32(ed)+8))
	mh = *(*int32)(unsafe.Add(a, uint32(ed)+4))
	aE = mf
	ee = mh
	ef = mg
	goto cM
G:
	mB = m.G2
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	*(*int32)(unsafe.Add(a, uint32(mC))) = gT
	mD = m.G2
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mD))) = mF + 4
	mG = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(mG)))
	*(*int32)(unsafe.Add(a, uint32(el))) = aE
	*(*int32)(unsafe.Add(a, uint32(el)+4)) = ee
	*(*int32)(unsafe.Add(a, uint32(el)+8)) = gS
	mH = m.G2
	mI = m.G2
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	*(*int32)(unsafe.Add(a, uint32(mH))) = mJ + 12
	gU = 0
	goto F
cN:
	mj = m.G2
	mk = m.G2
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	*(*int32)(unsafe.Add(a, uint32(mj))) = ml - 4
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	eg = mo
	goto cO
cP:
	eh = ef
	gN = ef
	goto cQ
cR:
	gO = mp
	goto cS
cT:
	gP = gO
	goto cU
cV:
	m.StepsLeft = b - 1
	mt = Fn3537(m, aE)
	a = m.M
	b = m.StepsLeft
	mu = m.G1
	if mu == 1 {
		gS = eh
		gT = 0
		goto G
	}
	ej = mt
	goto cW
cX:
	m.StepsLeft = b - 1
	mw = Fn3544(m, ej)
	a = m.M
	b = m.StepsLeft
	ek = mw
	goto cY
cZ:
	m.StepsLeft = b - 1
	my = Fn7525(m, aE, ek, ee, 0, 2)
	a = m.M
	b = m.StepsLeft
	gQ = 1
	mz = m.G1
	if mz == gQ {
		gS = ek
		gT = gQ
		goto G
	}
	gR = my
	goto c0
c1:
	gU = gR
	goto F
aS:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = em
	cv = c + 24
	goto aT
aU:
	cw = 0
	mN = m.G1
	if mN == 2 {
		goto c2
	}
	bf = cv
	gV = cw
	gW = cw
c3:
	mV = m.G1
	if mV == 2 {
		goto c4
	}
	bg = cw
c5:
	m2 = m.G1
	if m2 == 0 {
		goto c6
	}
	av = gV
	gZ = cw
	bh = gW
c7:
	m4 = m.G1
	if m4 == 0 {
		goto c8
	}
c9:
	m6 = m.G1
	g0 = 0
	if base.B2i32(m6 == g0)|base.B2i32(bg == g0) != 0 {
		goto da
	}
	eo = av
db:
	m9 = m.G1
	if m9 == 0 {
		goto dc
	}
dd:
	cx = eo
de:
	na = m.G1
	if na != 0 {
		goto df
	}
	bi = bh + 12
dg:
	nb = m.G1
	if base.B2i32(nb == 0)|base.B2i32(bg == 1) != 0 {
		goto dh
	}
	cy = cx
di:
	ne = m.G1
	if ne == 0 {
		goto dj
	}
	cz = cy
dk:
	ng = m.G1
	if base.B2i32(ng == 0)|base.B2i32(bg == 2) != 0 {
		goto dl
	}
dm:
	ni = m.G1
	if ni == 0 {
		goto dn
	}
	ep = cz
do:
	nj = m.G1
	if nj == 0 {
		goto dp
	}
	eq = ep
dq:
	nk = m.G1
	if base.B2i32(nk == 0)|base.B2i32(bg == 3) != 0 {
		goto dr
	}
ds:
	nm = m.G1
	if nm == 0 {
		goto dt
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	nw = m.G1
	if nw == 1 {
		p = g
		q = cv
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
	es = g3
	goto aV
c2:
	mO = m.G2
	mP = m.G2
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	*(*int32)(unsafe.Add(a, uint32(mO))) = mQ - 12
	mR = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(mR)))
	mS = *(*int32)(unsafe.Add(a, uint32(en)))
	mT = *(*int32)(unsafe.Add(a, uint32(en)+4))
	mU = *(*int32)(unsafe.Add(a, uint32(en)+8))
	bf = mS
	gV = mT
	gW = mU
	goto c3
g:
	nn = m.G2
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	*(*int32)(unsafe.Add(a, uint32(no))) = cC
	np = m.G2
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(np))) = nr + 4
	ns = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(ns)))
	*(*int32)(unsafe.Add(a, uint32(er))) = cA
	*(*int32)(unsafe.Add(a, uint32(er)+4)) = cB
	*(*int32)(unsafe.Add(a, uint32(er)+8)) = bh
	nt = m.G2
	nu = m.G2
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	*(*int32)(unsafe.Add(a, uint32(nt))) = nv + 12
	g3 = 0
	goto H
c4:
	mW = m.G2
	mX = m.G2
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	*(*int32)(unsafe.Add(a, uint32(mW))) = mY - 4
	mZ = m.G2
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	bg = m1
	goto c5
c6:
	m3 = m.G0
	gX = m3 - 16
	m.G0 = gX
	gY = *(*int32)(unsafe.Add(a, uint32(bf)))
	av = gY
	gZ = base.B2i32(gY == 0)
	bh = gX
	goto c7
c8:
	if gZ != 0 {
		goto I
	}
	if av&3 != 0 {
		goto I
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(av)))
	if m5&31 == 5 {
		cx = av
		goto de
	}
I:
	goto c9
da:
	m.StepsLeft = b - 1
	m7 = Fn6063(m, av, 5, 16860276, 3377)
	a = m.M
	b = m.StepsLeft
	m8 = m.G1
	if m8 == 1 {
		cA = bf
		cB = av
		cC = 0
		goto g
	}
	eo = m7
	goto db
dc:
	*(*int32)(unsafe.Add(a, uint32(bf))) = eo
	goto dd
df:
	bi = bf
	goto dg
dh:
	m.StepsLeft = b - 1
	nc = Fn7583(m, cx, bi)
	a = m.M
	b = m.StepsLeft
	g1 = 1
	nd = m.G1
	if nd == g1 {
		cA = bi
		cB = cx
		cC = g1
		goto g
	}
	cy = nc
	goto di
dj:
	if cy != 0 {
		ep = cy
		goto do
	}
	g2 = *(*int32)(unsafe.Add(a, _consts[7]))
	nf = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	if nf != 0 {
		eq = g2
		goto dq
	}
	cz = g2
	goto dk
dl:
	m.StepsLeft = b - 1
	Fn3962(m, cz, 16867534, 0)
	a = m.M
	b = m.StepsLeft
	nh = m.G1
	if nh == 1 {
		cA = bi
		cB = cz
		cC = 2
		goto g
	}
	goto dm
dn:
	base.Wasm_trap_unreachable()
	for {
	}
dp:
	m.G0 = bh + 16
	g3 = ep
	goto H
dr:
	m.StepsLeft = b - 1
	Fn3962(m, eq, 16831703, 0)
	a = m.M
	b = m.StepsLeft
	nl = m.G1
	if nl == 1 {
		cA = bi
		cB = eq
		cC = 3
		goto g
	}
	goto ds
dt:
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(G))) = es
	cD = G + 4
	cE = c + 12
	goto aX
aY:
	cF = 0
	nz = m.G1
	if nz == 2 {
		goto du
	}
	bj = cE
	g4 = cF
	g5 = cF
dv:
	nH = m.G1
	if nH == 2 {
		goto dw
	}
	bk = cF
dx:
	nO = m.G1
	if nO == 0 {
		goto dy
	}
	aw = g4
	g8 = cF
	bl = g5
dz:
	nQ = m.G1
	if nQ == 0 {
		goto dA
	}
dB:
	nS = m.G1
	g9 = 0
	if base.B2i32(nS == g9)|base.B2i32(bk == g9) != 0 {
		goto dC
	}
	eu = aw
dD:
	nV = m.G1
	if nV == 0 {
		goto dE
	}
dF:
	cG = eu
dG:
	nW = m.G1
	if nW != 0 {
		goto dH
	}
	bm = bl + 12
dI:
	nX = m.G1
	if base.B2i32(nX == 0)|base.B2i32(bk == 1) != 0 {
		goto dJ
	}
	cH = cG
dK:
	n0 = m.G1
	if n0 == 0 {
		goto dL
	}
	cI = cH
dM:
	n2 = m.G1
	if base.B2i32(n2 == 0)|base.B2i32(bk == 2) != 0 {
		goto dN
	}
dO:
	n4 = m.G1
	if n4 == 0 {
		goto dP
	}
	ev = cI
dQ:
	n5 = m.G1
	if n5 == 0 {
		goto dR
	}
	ew = ev
dS:
	n6 = m.G1
	if base.B2i32(n6 == 0)|base.B2i32(bk == 3) != 0 {
		goto dT
	}
dU:
	n8 = m.G1
	if n8 == 0 {
		goto dV
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	oi = m.G1
	if oi == 1 {
		p = g
		q = cD
		r = c
		s = G
		t = o
		u = cE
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
	cM = hc
	goto aZ
du:
	nA = m.G2
	nB = m.G2
	nC = *(*int32)(unsafe.Add(a, uint32(nB)))
	*(*int32)(unsafe.Add(a, uint32(nA))) = nC - 12
	nD = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(nD)))
	nE = *(*int32)(unsafe.Add(a, uint32(et)))
	nF = *(*int32)(unsafe.Add(a, uint32(et)+4))
	nG = *(*int32)(unsafe.Add(a, uint32(et)+8))
	bj = nE
	g4 = nF
	g5 = nG
	goto dv
h:
	n9 = m.G2
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	*(*int32)(unsafe.Add(a, uint32(oa))) = cL
	ob = m.G2
	oc = m.G2
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	*(*int32)(unsafe.Add(a, uint32(ob))) = od + 4
	oe = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(oe)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = cJ
	*(*int32)(unsafe.Add(a, uint32(ex)+4)) = cK
	*(*int32)(unsafe.Add(a, uint32(ex)+8)) = bl
	of = m.G2
	og = m.G2
	oh = *(*int32)(unsafe.Add(a, uint32(og)))
	*(*int32)(unsafe.Add(a, uint32(of))) = oh + 12
	hc = 0
	goto J
dw:
	nI = m.G2
	nJ = m.G2
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	*(*int32)(unsafe.Add(a, uint32(nI))) = nK - 4
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	nN = *(*int32)(unsafe.Add(a, uint32(nM)))
	bk = nN
	goto dx
dy:
	nP = m.G0
	g6 = nP - 16
	m.G0 = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(bj)))
	aw = g7
	g8 = base.B2i32(g7 == 0)
	bl = g6
	goto dz
dA:
	if g8 != 0 {
		goto K
	}
	if aw&3 != 0 {
		goto K
	}
	nR = *(*int32)(unsafe.Add(a, uint32(aw)))
	if nR&31 == 5 {
		cG = aw
		goto dG
	}
K:
	goto dB
dC:
	m.StepsLeft = b - 1
	nT = Fn6063(m, aw, 5, 16860276, 3377)
	a = m.M
	b = m.StepsLeft
	nU = m.G1
	if nU == 1 {
		cJ = bj
		cK = aw
		cL = 0
		goto h
	}
	eu = nT
	goto dD
dE:
	*(*int32)(unsafe.Add(a, uint32(bj))) = eu
	goto dF
dH:
	bm = bj
	goto dI
dJ:
	m.StepsLeft = b - 1
	nY = Fn7583(m, cG, bm)
	a = m.M
	b = m.StepsLeft
	ha = 1
	nZ = m.G1
	if nZ == ha {
		cJ = bm
		cK = cG
		cL = ha
		goto h
	}
	cH = nY
	goto dK
dL:
	if cH != 0 {
		ev = cH
		goto dQ
	}
	hb = *(*int32)(unsafe.Add(a, _consts[7]))
	n1 = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	if n1 != 0 {
		ew = hb
		goto dS
	}
	cI = hb
	goto dM
dN:
	m.StepsLeft = b - 1
	Fn3962(m, cI, 16867534, 0)
	a = m.M
	b = m.StepsLeft
	n3 = m.G1
	if n3 == 1 {
		cJ = bm
		cK = cI
		cL = 2
		goto h
	}
	goto dO
dP:
	base.Wasm_trap_unreachable()
	for {
	}
dR:
	m.G0 = bl + 16
	hc = ev
	goto J
dT:
	m.StepsLeft = b - 1
	Fn3962(m, ew, 16831703, 0)
	a = m.M
	b = m.StepsLeft
	n7 = m.G1
	if n7 == 1 {
		cJ = bm
		cK = ew
		cL = 3
		goto h
	}
	goto dU
dV:
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	*(*int32)(unsafe.Add(a, uint32(cD))) = cM
	hd = I + 4
	he = G + 8
	cN = o + 1
	hf = base.B2i32(k != cN)
	if k != cN {
		f7 = hf
		G = he
		o = cN
		f8 = cM
		I = hd
		goto aB
	}
	hg = hf
	hh = he
	hi = cN
	hj = hd
	goto a1
a2:
	hk = *(*int32)(unsafe.Add(a, uint32(d)))
	if hk&8192 != 0 {
		goto dW
	}
	ol = *(*int32)(unsafe.Add(a, uint32(d)+12))
	hl = ol
dX:
	if 0 < hl {
		goto dY
	}
	hm = 0
dZ:
	om = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aF = om
	ax = hm
	H = c + 24
	ay = base.B2i32(i != 0)
	goto a3
dW:
	hl = int32(uint32(hk)>>15) & 127
	goto dX
dY:
	hm = c + 16
	goto dZ
a4:
	oo = m.G1
	if oo == 2 {
		goto d0
	}
	aH = ax
	ey = l
	aI = l
	hn = l
	ho = l
	cO = l
d1:
	oz = m.G1
	if oz == 2 {
		goto d2
	}
	bq = l
d3:
	oG = m.G1
	if oG == 0 {
		goto d4
	}
	cQ = hn
	br = ho
d5:
	oI = m.G1
	if oI|cQ == 0 {
		goto d6
	}
	o2 = m.G1
	is = 0
	if base.B2i32(o2 == is)|base.B2i32(bq == is) != 0 {
		goto d7
	}
d8:
	py = m.G1
	if py == 0 {
		goto d9
	}
	eY = ey
	eZ = cQ
ea:
	pz = m.G1
	if base.B2i32(pz == 0)|base.B2i32(bq == 1) != 0 {
		goto eb
	}
ec:
	p5 = m.G1
	if p5 == 0 {
		goto ed
	}
	e1 = aH
	e2 = eY
	e3 = aI
	e4 = eZ
	e5 = cO
ee:
	p6 = m.G1
	if base.B2i32(p6 == 0)|base.B2i32(bq == 2) != 0 {
		goto ef
	}
eg:
	qC = m.G1
	if qC == 0 {
		goto eh
	}
	e7 = e1
	e8 = e2
	e9 = e3
	fa = e4
	fb = e5
ei:
	qD = m.G1
	if base.B2i32(qD == 0)|base.B2i32(bq == 3) != 0 {
		goto ej
	}
ek:
	q9 = m.G1
	if q9 == 0 {
		goto el
	}
	c1 = e7
	c2 = e8
	c3 = e9
	c4 = fa
	c5 = fb
r:
	ra = m.G1
	if ra != 0 {
		goto em
	}
	iO = 0
en:
	az = c1
	ap = c2
	aU = iO
	aV = c4
	aW = c5
i:
	rb = m.G1
	if rb == 0 {
		goto eo
	}
	iR = az
ep:
	c6 = iR
s:
	rc = m.G1
	if rc == 0 {
		goto eq
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	rm = m.G1
	if rm == 1 {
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
	dd = iS
	goto a5
d0:
	op = m.G2
	oq = m.G2
	or = *(*int32)(unsafe.Add(a, uint32(oq)))
	*(*int32)(unsafe.Add(a, uint32(op))) = or - 24
	os = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(os)))
	ot = *(*int32)(unsafe.Add(a, uint32(aG)))
	ou = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	ov = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	ow = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	ox = *(*int32)(unsafe.Add(a, uint32(aG)+20))
	oy = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	aH = ot
	ey = ou
	aI = ov
	hn = oy
	ho = ow
	cO = ox
	goto d1
j:
	rd = m.G2
	re = *(*int32)(unsafe.Add(a, uint32(rd)))
	*(*int32)(unsafe.Add(a, uint32(re))) = dc
	rf = m.G2
	rg = m.G2
	rh = *(*int32)(unsafe.Add(a, uint32(rg)))
	*(*int32)(unsafe.Add(a, uint32(rf))) = rh + 4
	ri = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(ri)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = c7
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = c8
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = c9
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = da
	*(*int32)(unsafe.Add(a, uint32(aX)+16)) = br
	*(*int32)(unsafe.Add(a, uint32(aX)+20)) = db
	rj = m.G2
	rk = m.G2
	rl = *(*int32)(unsafe.Add(a, uint32(rk)))
	*(*int32)(unsafe.Add(a, uint32(rj))) = rl + 24
	iS = 0
	goto L
d2:
	oA = m.G2
	oB = m.G2
	oC = *(*int32)(unsafe.Add(a, uint32(oB)))
	*(*int32)(unsafe.Add(a, uint32(oA))) = oC - 4
	oD = m.G2
	oE = *(*int32)(unsafe.Add(a, uint32(oD)))
	oF = *(*int32)(unsafe.Add(a, uint32(oE)))
	bq = oF
	goto d3
d4:
	oH = m.G0
	cP = oH - 16
	m.G0 = cP
	hp = 0
	*(*int32)(unsafe.Add(a, uint32(cP)+8)) = hp
	*(*int64)(unsafe.Add(a, uint32(cP))) = 0
	cQ = base.B2i32(H == hp)
	br = cP
	goto d5
d6:
	hq = base.B2i32(R == aF)
	if hq == 0 {
		goto er
	}
es:
	eA = 0
	if aH != 0 {
		goto et
	}
	X = eA
eu:
	hr = 0
	if hq == hr {
		goto ev
	}
	ip = hr
	iq = eA
ew:
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(H)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = 3
	i8 = *(*int64)(unsafe.Add(a, uint32(br)))
	*(*int64)(unsafe.Add(a, uint32(H)+32)) = i8
	ir = *(*int32)(unsafe.Add(a, uint32(br)+8))
	*(*int32)(unsafe.Add(a, uint32(H)+40)) = ir
	*(*int64)(unsafe.Add(a, uint32(H)+44)) = i8
	*(*int32)(unsafe.Add(a, uint32(H)+52)) = ir
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = ay
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ip
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = iq
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = X
	c6 = 1
	goto s
er:
	bs = 0
	ez = base.B2i32(aF != bs)
	oJ = base.B2i32(ez&base.B2i32(R != bs) == bs)
	if ez&base.B2i32(R != bs) == bs {
		eY = ez
		eZ = oJ
		goto ea
	}
	goto es
et:
	m.StepsLeft = b - 1
	eB = Fn9833(m, 8)
	a = m.M
	b = m.StepsLeft
	if eB != 0 {
		r5 = *(*int64)(unsafe.Add(a, uint32(aH)))
		*(*int64)(unsafe.Add(a, uint32(eB))) = r5
		X = eB
		goto eu
	}
	c6 = 0
	goto s
ev:
	aJ = 0
	m.StepsLeft = b - 1
	cR = Fn9833(m, 128)
	a = m.M
	b = m.StepsLeft
	if cR == aJ {
		goto ex
	}
	V = cR
	cS = aF
	W = cR
	hs = aI
	eC = cR + 128
ey:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(cS)))
	if S == 0 {
		e1 = V
		e2 = W
		e3 = hs
		e4 = aJ
		e5 = X
		goto ee
	}
	L = *(*int32)(unsafe.Add(a, uint32(cS+4)))
	if L == 0 {
		e7 = V
		e8 = W
		e9 = L
		fa = aJ
		fb = X
		goto ei
	}
	if S&3 == 0 {
		aK = S
		goto k
	}
	oK = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if oK == 0 {
		goto ez
	}
	cT = S + 1
	if cT&3 == 0 {
		aK = cT
		goto k
	}
	oL = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	if oL == 0 {
		bt = cT
		goto l
	}
	cU = S + 2
	if cU&3 == 0 {
		aK = cU
		goto k
	}
	oM = int32(*(*uint8)(unsafe.Add(a, uint32(cU))))
	if oM == 0 {
		bt = cU
		goto l
	}
	ht = 3
	cV = S + ht
	if cV&ht == 0 {
		aK = cV
		goto k
	}
	oN = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	if oN == 0 {
		bt = cV
		goto l
	}
	eD = S + 4
	if eD&3 != 0 {
		bt = eD
		goto l
	}
	aK = eD
k:
	hu = aK - 5
	hv = aK - 4
eA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hw = 4
	hx = hu + hw
	eE = hv + hw
	hy = *(*int32)(unsafe.Add(a, uint32(eE)))
	hz = -2139062144
	if (16843008-hy|hy)&hz == hz {
		hu = hx
		hv = eE
		goto eA
	}
	hA = hx
	eF = eE
eB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hB = 1
	hC = hA + hB
	oO = int32(*(*uint8)(unsafe.Add(a, uint32(eF))))
	if oO != 0 {
		hA = hC
		eF = eF + hB
		goto eB
	}
	bt = hC
l:
	eG = bt - S
eC:
	if eG != 0 {
		goto eD
	}
eE:
	aa = 1
b:
	eJ = aa
M:
	if eJ == 0 {
		c1 = V
		c2 = W
		c3 = L
		c4 = aJ
		c5 = X
		goto r
	}
	if L&3 == 0 {
		aN = L
		goto m
	}
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if oS == 0 {
		goto eF
	}
	cW = L + 1
	if cW&3 == 0 {
		aN = cW
		goto m
	}
	oT = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
	if oT == 0 {
		bv = cW
		goto n
	}
	cX = L + 2
	if cX&3 == 0 {
		aN = cX
		goto m
	}
	oU = int32(*(*uint8)(unsafe.Add(a, uint32(cX))))
	if oU == 0 {
		bv = cX
		goto n
	}
	hT = 3
	cY = L + hT
	if cY&hT == 0 {
		aN = cY
		goto m
	}
	oV = int32(*(*uint8)(unsafe.Add(a, uint32(cY))))
	if oV == 0 {
		bv = cY
		goto n
	}
	eK = L + 4
	if eK&3 != 0 {
		bv = eK
		goto n
	}
	aN = eK
m:
	hU = aN - 5
	hV = aN - 4
eG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hW = 4
	hX = hU + hW
	eL = hV + hW
	hY = *(*int32)(unsafe.Add(a, uint32(eL)))
	hZ = -2139062144
	if (16843008-hY|hY)&hZ == hZ {
		hU = hX
		hV = eL
		goto eG
	}
	h0 = hX
	eM = eL
eH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h1 = 1
	h2 = h0 + h1
	oW = int32(*(*uint8)(unsafe.Add(a, uint32(eM))))
	if oW != 0 {
		h0 = h2
		eM = eM + h1
		goto eH
	}
	bv = h2
n:
	eN = bv - L
eI:
	if eN != 0 {
		goto eJ
	}
eK:
	ad = 1
c:
	eQ = ad
N:
	if eQ == 0 {
		c1 = V
		c2 = W
		c3 = L
		c4 = aJ
		c5 = X
		goto r
	}
	m.StepsLeft = b - 1
	o0 = Fn9825(m, S)
	a = m.M
	b = m.StepsLeft
	eR = o0 + 1
	m.StepsLeft = b - 1
	ao = Fn9833(m, eR)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		goto O
	}
	if eR == 0 {
		goto O
	}
	base.MemoryCopy(m, ao, S, eR)
O:
	m.StepsLeft = b - 1
	o1 = Fn9825(m, L)
	a = m.M
	b = m.StepsLeft
	eS = o1 + 1
	m.StepsLeft = b - 1
	am = Fn9833(m, eS)
	a = m.M
	b = m.StepsLeft
	if am == 0 {
		goto P
	}
	if eS == 0 {
		goto P
	}
	base.MemoryCopy(m, am, L, eS)
P:
	if ao == 0 {
		goto eL
	}
	if am == 0 {
		goto eM
	}
	if V == eC {
		goto eN
	}
	c0 = V
	eW = W
	il = eC
eO:
	*(*int32)(unsafe.Add(a, uint32(c0)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(c0))) = ao
	im = 8
	in = c0 + im
	io = cS + im
	if R != io {
		V = in
		cS = io
		W = eW
		hs = am
		eC = il
		goto ey
	}
	ip = in
	iq = eW
	goto ew
ex:
	c1 = 0
	c2 = eA
	c3 = aI
	c4 = aJ
	c5 = X
	goto r
ez:
	eG = 0
	goto eC
eD:
	eH = S + eG
	Y = S
eP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hD = int32(*(*int8)(unsafe.Add(a, uint32(Y))))
	if hD < 0 {
		goto eQ
	}
	hI = Y + 1
	if uint32(hI) <= uint32(eH) {
		aM = hI
		goto d
	}
	eJ = 0
	goto M
d:
	if uint32(aM) < uint32(eH) {
		Y = aM
		goto eP
	}
	goto eE
eR:
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+1)))
	if hJ&192 != 128 {
		aa = aj
		goto b
	}
	hK = hH << 6
	if ai == 2 {
		aL = hK
		goto t
	}
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+2)))
	if hL&192 != 128 {
		aa = aj
		goto b
	}
	hM = (hJ&63 | hK) << 6
	if ai == 3 {
		aL = hM
		goto t
	}
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+3)))
	if hN&192 != 128 {
		aa = aj
		goto b
	}
	hO = (hL&63 | hM) << 6
	if ai == 4 {
		aL = hO
		goto t
	}
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+4)))
	if hP&192 != 128 {
		aa = aj
		goto b
	}
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+5)))
	if hQ&192 != 128 {
		aa = aj
		goto b
	}
	oR = int32(*(*int8)(unsafe.Add(a, uint32(Y)+6)))
	if -65 < oR {
		aa = aj
		goto b
	}
	hR = 63
	hS = 6
	aL = (hQ&hR | (hP<<(uint(hS)%32)&4032 | (hN&hR|hO)<<12)) << (uint(hS) % 32)
t:
	if ai != 2 {
		goto Q
	}
	if uint32(aL) <= 127 {
		goto Q
	}
	aM = bu
	goto d
eQ:
	Z = hD & 255
	if Z&224 != 192 {
		goto eS
	}
	ai = 2
	hH = Z & 31
eT:
	aj = 0
	bu = Y + ai
	if uint32(eH) < uint32(bu) {
		aa = aj
		goto b
	}
	if 2 <= uint32(ai) {
		goto eR
	}
	aM = bu
	goto d
eS:
	oP = base.B2i32(Z&248 == 240)
	if Z&248 == 240 {
		goto eU
	}
	hE = 0
eV:
	oQ = base.B2i32(Z&240 == 224)
	if Z&240 == 224 {
		goto eW
	}
	eI = hE
eX:
	if Z&240 == 224 {
		goto eY
	}
	if Z&248 == 240 {
		goto eZ
	}
	hF = 0
e0:
	hG = hF
e1:
	if eI != 0 {
		ai = eI
		hH = hG
		goto eT
	}
	eJ = 0
	goto M
eU:
	hE = 4
	goto eV
eW:
	eI = 3
	goto eX
eY:
	hG = Z & 15
	goto e1
eZ:
	hF = Z & 7
	goto e0
Q:
	if ai != 3 {
		goto e2
	}
	if !(uint32(aL) <= 2047) {
		aM = bu
		goto d
	}
e2:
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
eF:
	eN = 0
	goto eI
eJ:
	eO = L + eN
	ab = L
e3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h3 = int32(*(*int8)(unsafe.Add(a, uint32(ab))))
	if h3 < 0 {
		goto e4
	}
	h8 = ab + 1
	if uint32(h8) <= uint32(eO) {
		aP = h8
		goto e
	}
	eQ = 0
	goto N
e:
	if uint32(aP) < uint32(eO) {
		ab = aP
		goto e3
	}
	goto eK
e5:
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+1)))
	if h9&192 != 128 {
		ad = al
		goto c
	}
	ia = h7 << 6
	if ak == 2 {
		aO = ia
		goto u
	}
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+2)))
	if ib&192 != 128 {
		ad = al
		goto c
	}
	ic = (h9&63 | ia) << 6
	if ak == 3 {
		aO = ic
		goto u
	}
	id = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+3)))
	if id&192 != 128 {
		ad = al
		goto c
	}
	ie = (ib&63 | ic) << 6
	if ak == 4 {
		aO = ie
		goto u
	}
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+4)))
	if ig&192 != 128 {
		ad = al
		goto c
	}
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+5)))
	if ih&192 != 128 {
		ad = al
		goto c
	}
	oZ = int32(*(*int8)(unsafe.Add(a, uint32(ab)+6)))
	if -65 < oZ {
		ad = al
		goto c
	}
	ii = 63
	ij = 6
	aO = (ih&ii | (ig<<(uint(ij)%32)&4032 | (id&ii|ie)<<12)) << (uint(ij) % 32)
u:
	if ak != 2 {
		goto R
	}
	if uint32(aO) <= 127 {
		goto R
	}
	aP = bw
	goto e
e4:
	ac = h3 & 255
	if ac&224 != 192 {
		goto e6
	}
	ak = 2
	h7 = ac & 31
e7:
	al = 0
	bw = ab + ak
	if uint32(eO) < uint32(bw) {
		ad = al
		goto c
	}
	if 2 <= uint32(ak) {
		goto e5
	}
	aP = bw
	goto e
e6:
	oX = base.B2i32(ac&248 == 240)
	if ac&248 == 240 {
		goto e8
	}
	h4 = 0
e9:
	oY = base.B2i32(ac&240 == 224)
	if ac&240 == 224 {
		goto fa
	}
	eP = h4
fb:
	if ac&240 == 224 {
		goto fc
	}
	if ac&248 == 240 {
		goto fd
	}
	h5 = 0
fe:
	h6 = h5
ff:
	if eP != 0 {
		ak = eP
		h7 = h6
		goto e7
	}
	eQ = 0
	goto N
e8:
	h4 = 4
	goto e9
fa:
	eP = 3
	goto fb
fc:
	h6 = ac & 15
	goto ff
fd:
	h5 = ac & 7
	goto fe
R:
	if ak != 3 {
		goto fg
	}
	if !(uint32(aO) <= 2047) {
		aP = bw
		goto e
	}
fg:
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
eL:
	az = V
	ap = W
	aU = am
	aV = ao
	aW = X
	goto i
eM:
	az = V
	ap = W
	aU = am
	aV = ao
	aW = X
	goto i
eN:
	eT = V - W
	if 1073741822 < eT {
		goto fh
	}
	eU = 1
	eV = eT << (uint(eU) % 32)
	if uint32(eU) < uint32(eV) {
		goto fi
	}
	ik = eU
fj:
	m.StepsLeft = b - 1
	cZ = Fn9836(m, W, ik)
	a = m.M
	b = m.StepsLeft
	if cZ == 0 {
		goto fk
	}
	c0 = eT + cZ
	eW = cZ
	il = eV + cZ
	goto eO
fh:
	az = V
	ap = W
	aU = am
	aV = ao
	aW = X
	goto i
fi:
	ik = eV
	goto fj
fk:
	az = V
	ap = W
	aU = am
	aV = ao
	aW = X
	goto i
d7:
	it = 0
	o3 = m.G1
	if o3 == 2 {
		goto fl
	}
	iu = it
fm:
	pa = m.G1
	if pa == 2 {
		goto fn
	}
	iv = it
fo:
	ph = m.G1
	if ph == 0 {
		goto fp
	}
	eX = iu
fq:
	pj = m.G1
	iw = 0
	if base.B2i32(pj == iw)|base.B2i32(iv == iw) != 0 {
		goto fr
	}
fs:
	pm = m.G1
	if pm == 0 {
		goto ft
	}
fu:
	px = m.G1
	if px == 1 {
		c7 = aH
		c8 = ey
		c9 = aI
		da = cQ
		db = cO
		dc = 0
		goto j
	}
	goto d8
fl:
	o4 = m.G2
	o5 = m.G2
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)))
	*(*int32)(unsafe.Add(a, uint32(o4))) = o6 - 4
	o7 = m.G2
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)))
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)))
	iu = o9
	goto fm
fv:
	pn = m.G2
	po = *(*int32)(unsafe.Add(a, uint32(pn)))
	*(*int32)(unsafe.Add(a, uint32(po))) = 0
	pp = m.G2
	pq = m.G2
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	ix = 4
	*(*int32)(unsafe.Add(a, uint32(pp))) = pr + ix
	ps = m.G2
	pt = *(*int32)(unsafe.Add(a, uint32(ps)))
	*(*int32)(unsafe.Add(a, uint32(pt))) = eX
	pu = m.G2
	pv = m.G2
	pw = *(*int32)(unsafe.Add(a, uint32(pv)))
	*(*int32)(unsafe.Add(a, uint32(pu))) = pw + ix
	goto fu
fn:
	pb = m.G2
	pc = m.G2
	pd = *(*int32)(unsafe.Add(a, uint32(pc)))
	*(*int32)(unsafe.Add(a, uint32(pb))) = pd - 4
	pe = m.G2
	pf = *(*int32)(unsafe.Add(a, uint32(pe)))
	pg = *(*int32)(unsafe.Add(a, uint32(pf)))
	iv = pg
	goto fo
fp:
	pi = m.G0
	aQ = pi - 16
	m.G0 = aQ
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = 720
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = 16864300
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = 16908092
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 16789843
	eX = aQ
	goto fq
fr:
	m.StepsLeft = b - 1
	pk = Fn9792(m, 18700336, 17010044, eX)
	a = m.M
	b = m.StepsLeft
	pl = m.G1
	if pl == 1 {
		goto fv
	}
	goto fs
ft:
	base.Wasm_trap_unreachable()
	for {
	}
d9:
	base.Wasm_trap_unreachable()
	for {
	}
eb:
	iy = 0
	pA = m.G1
	if pA == 2 {
		goto fw
	}
	iz = iy
fx:
	pH = m.G1
	if pH == 2 {
		goto fy
	}
	iA = iy
fz:
	pO = m.G1
	if pO == 0 {
		goto fA
	}
	e0 = iz
fB:
	pQ = m.G1
	iB = 0
	if base.B2i32(pQ == iB)|base.B2i32(iA == iB) != 0 {
		goto fC
	}
fD:
	pT = m.G1
	if pT == 0 {
		goto fE
	}
fF:
	iD = 1
	p4 = m.G1
	if p4 == iD {
		c7 = aH
		c8 = eY
		c9 = aI
		da = eZ
		db = cO
		dc = iD
		goto j
	}
	goto ec
fw:
	pB = m.G2
	pC = m.G2
	pD = *(*int32)(unsafe.Add(a, uint32(pC)))
	*(*int32)(unsafe.Add(a, uint32(pB))) = pD - 4
	pE = m.G2
	pF = *(*int32)(unsafe.Add(a, uint32(pE)))
	pG = *(*int32)(unsafe.Add(a, uint32(pF)))
	iz = pG
	goto fx
fG:
	pU = m.G2
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	*(*int32)(unsafe.Add(a, uint32(pV))) = 0
	pW = m.G2
	pX = m.G2
	pY = *(*int32)(unsafe.Add(a, uint32(pX)))
	iC = 4
	*(*int32)(unsafe.Add(a, uint32(pW))) = pY + iC
	pZ = m.G2
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)))
	*(*int32)(unsafe.Add(a, uint32(p0))) = e0
	p1 = m.G2
	p2 = m.G2
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)))
	*(*int32)(unsafe.Add(a, uint32(p1))) = p3 + iC
	goto fF
fy:
	pI = m.G2
	pJ = m.G2
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)))
	*(*int32)(unsafe.Add(a, uint32(pI))) = pK - 4
	pL = m.G2
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	iA = pN
	goto fz
fA:
	pP = m.G0
	aR = pP - 16
	m.G0 = aR
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = 722
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = 16864300
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = 16908092
	*(*int32)(unsafe.Add(a, uint32(aR))) = 16966547
	e0 = aR
	goto fB
fC:
	m.StepsLeft = b - 1
	pR = Fn9792(m, 18700336, 17010044, e0)
	a = m.M
	b = m.StepsLeft
	pS = m.G1
	if pS == 1 {
		goto fG
	}
	goto fD
fE:
	base.Wasm_trap_unreachable()
	for {
	}
ed:
	base.Wasm_trap_unreachable()
	for {
	}
ef:
	iE = 0
	p7 = m.G1
	if p7 == 2 {
		goto fH
	}
	iF = iE
fI:
	qe = m.G1
	if qe == 2 {
		goto fJ
	}
	iG = iE
fK:
	ql = m.G1
	if ql == 0 {
		goto fL
	}
	e6 = iF
fM:
	qn = m.G1
	iH = 0
	if base.B2i32(qn == iH)|base.B2i32(iG == iH) != 0 {
		goto fN
	}
fO:
	qq = m.G1
	if qq == 0 {
		goto fP
	}
fQ:
	qB = m.G1
	if qB == 1 {
		c7 = e1
		c8 = e2
		c9 = e3
		da = e4
		db = e5
		dc = 2
		goto j
	}
	goto eg
fH:
	p8 = m.G2
	p9 = m.G2
	qa = *(*int32)(unsafe.Add(a, uint32(p9)))
	*(*int32)(unsafe.Add(a, uint32(p8))) = qa - 4
	qb = m.G2
	qc = *(*int32)(unsafe.Add(a, uint32(qb)))
	qd = *(*int32)(unsafe.Add(a, uint32(qc)))
	iF = qd
	goto fI
fR:
	qr = m.G2
	qs = *(*int32)(unsafe.Add(a, uint32(qr)))
	*(*int32)(unsafe.Add(a, uint32(qs))) = 0
	qt = m.G2
	qu = m.G2
	qv = *(*int32)(unsafe.Add(a, uint32(qu)))
	iI = 4
	*(*int32)(unsafe.Add(a, uint32(qt))) = qv + iI
	qw = m.G2
	qx = *(*int32)(unsafe.Add(a, uint32(qw)))
	*(*int32)(unsafe.Add(a, uint32(qx))) = e6
	qy = m.G2
	qz = m.G2
	qA = *(*int32)(unsafe.Add(a, uint32(qz)))
	*(*int32)(unsafe.Add(a, uint32(qy))) = qA + iI
	goto fQ
fJ:
	qf = m.G2
	qg = m.G2
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	*(*int32)(unsafe.Add(a, uint32(qf))) = qh - 4
	qi = m.G2
	qj = *(*int32)(unsafe.Add(a, uint32(qi)))
	qk = *(*int32)(unsafe.Add(a, uint32(qj)))
	iG = qk
	goto fK
fL:
	qm = m.G0
	aS = qm - 16
	m.G0 = aS
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = 738
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = 16864300
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = 16908092
	*(*int32)(unsafe.Add(a, uint32(aS))) = 16879461
	e6 = aS
	goto fM
fN:
	m.StepsLeft = b - 1
	qo = Fn9792(m, 18700336, 17010044, e6)
	a = m.M
	b = m.StepsLeft
	qp = m.G1
	if qp == 1 {
		goto fR
	}
	goto fO
fP:
	base.Wasm_trap_unreachable()
	for {
	}
eh:
	base.Wasm_trap_unreachable()
	for {
	}
ej:
	iJ = 0
	qE = m.G1
	if qE == 2 {
		goto fS
	}
	iK = iJ
fT:
	qL = m.G1
	if qL == 2 {
		goto fU
	}
	iL = iJ
fV:
	qS = m.G1
	if qS == 0 {
		goto fW
	}
	fc = iK
fX:
	qU = m.G1
	iM = 0
	if base.B2i32(qU == iM)|base.B2i32(iL == iM) != 0 {
		goto fY
	}
fZ:
	qX = m.G1
	if qX == 0 {
		goto f0
	}
f1:
	q8 = m.G1
	if q8 == 1 {
		c7 = e7
		c8 = e8
		c9 = e9
		da = fa
		db = fb
		dc = 3
		goto j
	}
	goto ek
fS:
	qF = m.G2
	qG = m.G2
	qH = *(*int32)(unsafe.Add(a, uint32(qG)))
	*(*int32)(unsafe.Add(a, uint32(qF))) = qH - 4
	qI = m.G2
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)))
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)))
	iK = qK
	goto fT
f2:
	qY = m.G2
	qZ = *(*int32)(unsafe.Add(a, uint32(qY)))
	*(*int32)(unsafe.Add(a, uint32(qZ))) = 0
	q0 = m.G2
	q1 = m.G2
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)))
	iN = 4
	*(*int32)(unsafe.Add(a, uint32(q0))) = q2 + iN
	q3 = m.G2
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)))
	*(*int32)(unsafe.Add(a, uint32(q4))) = fc
	q5 = m.G2
	q6 = m.G2
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)))
	*(*int32)(unsafe.Add(a, uint32(q5))) = q7 + iN
	goto f1
fU:
	qM = m.G2
	qN = m.G2
	qO = *(*int32)(unsafe.Add(a, uint32(qN)))
	*(*int32)(unsafe.Add(a, uint32(qM))) = qO - 4
	qP = m.G2
	qQ = *(*int32)(unsafe.Add(a, uint32(qP)))
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	iL = qR
	goto fV
fW:
	qT = m.G0
	aT = qT - 16
	m.G0 = aT
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = 739
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = 16864300
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = 16908092
	*(*int32)(unsafe.Add(a, uint32(aT))) = 16782151
	fc = aT
	goto fX
fY:
	m.StepsLeft = b - 1
	qV = Fn9792(m, 18700336, 17010044, fc)
	a = m.M
	b = m.StepsLeft
	qW = m.G1
	if qW == 1 {
		goto f2
	}
	goto fZ
f0:
	base.Wasm_trap_unreachable()
	for {
	}
el:
	base.Wasm_trap_unreachable()
	for {
	}
em:
	iO = c3
	goto en
eo:
	if aW != 0 {
		goto f3
	}
f4:
	if az != ap {
		goto f5
	}
f6:
	if ap != 0 {
		goto f7
	}
f8:
	if aV != 0 {
		goto f9
	}
ga:
	fd = 0
	if aU == fd {
		c6 = fd
		goto s
	}
	m.StepsLeft = b - 1
	Fn9834(m, aU)
	a = m.M
	b = m.StepsLeft
	iR = fd
	goto ep
f3:
	m.StepsLeft = b - 1
	Fn9834(m, aW)
	a = m.M
	b = m.StepsLeft
	goto f4
f5:
	bx = az - 8
gb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iP = *(*int32)(unsafe.Add(a, uint32(bx+4)))
	iQ = *(*int32)(unsafe.Add(a, uint32(bx)))
	if iQ != 0 {
		goto gc
	}
gd:
	if iP != 0 {
		goto ge
	}
gf:
	if bx != ap {
		bx = bx - 8
		goto gb
	}
	goto f6
gc:
	m.StepsLeft = b - 1
	Fn9834(m, iQ)
	a = m.M
	b = m.StepsLeft
	goto gd
ge:
	m.StepsLeft = b - 1
	Fn9834(m, iP)
	a = m.M
	b = m.StepsLeft
	goto gf
f7:
	m.StepsLeft = b - 1
	Fn9834(m, ap)
	a = m.M
	b = m.StepsLeft
	goto f8
f9:
	m.StepsLeft = b - 1
	Fn9834(m, aV)
	a = m.M
	b = m.StepsLeft
	goto ga
eq:
	m.G0 = br + 16
	iS = c6
	goto L
a6:
	ro = base.B2i32(dd == 0)
	if dd == 0 {
		iT = ro
		ff = ax
		fg = c
		fh = h
		fi = R
		fj = H
		fk = ae
		fl = d
		fm = f
		fn = e
		fo = ay
		fp = j
		fq = af
		fr = ag
		fs = ah
		ft = i
		goto bs
	}
	de = c + 24
	goto a7
a8:
	m.StepsLeft = b - 1
	rq = Fn581(m, j, de)
	a = m.M
	b = m.StepsLeft
	rr = m.G1
	if rr == 1 {
		p = de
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
	df = rq
	goto a9
ba:
	rt = base.B2i32(df == 0)
	if df == 0 {
		iU = rt
		iV = ax
		dM = c
		iW = h
		iX = R
		iY = H
		iZ = ae
		i0 = d
		i1 = f
		i2 = e
		i3 = ay
		fu = j
		i4 = af
		i5 = ag
		i6 = ah
		i7 = i
		goto by
	}
	m.G0 = c + 80
	m.StepsLeft = b
	return e
bb:
	m.StepsLeft = b - 1
	Fn3989(m, aY, 16825840)
	a = m.M
	b = m.StepsLeft
	rv = m.G1
	if rv == 1 {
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
	goto bc
bd:
	base.Wasm_trap_unreachable()
	for {
	}
be:
	m.StepsLeft = b - 1
	Fn3965(m, aZ, 7)
	a = m.M
	b = m.StepsLeft
	ry = m.G1
	if ry == 1 {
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
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	m.StepsLeft = b - 1
	Fn3965(m, b2, 7)
	a = m.M
	b = m.StepsLeft
	rB = m.G1
	if rB == 1 {
		p = dg
		q = dh
		r = di
		s = dk
		t = dl
		u = dm
		v = dn
		w = b2
		x = do
		y = dp
		z = dq
		A = dr
		B = ds
		C = dt
		D = du
		E = 14
		goto a
	}
	goto bi
bj:
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	m.StepsLeft = b - 1
	Fn3965(m, a0, 7)
	a = m.M
	b = m.StepsLeft
	rE = m.G1
	if rE == 1 {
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
	goto bl
bm:
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	rH = *(*int32)(unsafe.Add(a, _consts[23]))
	dK = rH
	goto bo
bp:
	m.StepsLeft = b - 1
	Fn3962(m, dK, 16947618, 0)
	a = m.M
	b = m.StepsLeft
	rJ = m.G1
	if rJ == 1 {
		p = dK
		q = dv
		r = dw
		s = dy
		t = dz
		u = dA
		v = dB
		w = dC
		x = dD
		y = dE
		z = dF
		A = dG
		B = dH
		C = dI
		D = dJ
		E = 16
		goto a
	}
	goto bq
br:
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	rM = *(*int32)(unsafe.Add(a, _consts[23]))
	dL = rM
	goto bu
bv:
	m.StepsLeft = b - 1
	Fn3962(m, dL, 16789432, 0)
	a = m.M
	b = m.StepsLeft
	rO = m.G1
	if rO == 1 {
		p = dL
		q = ff
		r = fg
		s = fi
		t = fj
		u = fk
		v = fl
		w = fm
		x = fn
		y = fo
		z = fp
		A = fq
		B = fr
		C = fs
		D = ft
		E = 17
		goto a
	}
	goto bw
bx:
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	rR = *(*int32)(unsafe.Add(a, uint32(fu)+4))
	*(*int32)(unsafe.Add(a, uint32(dM))) = rR
	rS = *(*int32)(unsafe.Add(a, _consts[23]))
	fv = rS
	goto bA
bB:
	m.StepsLeft = b - 1
	Fn3962(m, fv, 16819443, dM)
	a = m.M
	b = m.StepsLeft
	rU = m.G1
	if rU == 1 {
		p = fv
		q = iV
		r = dM
		s = iX
		t = iY
		u = iZ
		v = i0
		w = i1
		x = i2
		y = i3
		z = fu
		A = i4
		B = i5
		C = i6
		D = i7
		E = 18
		goto a
	}
	goto bC
bD:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn977(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	aC = Fn9833(m, 16)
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
	ec = Fn9833(m, aI)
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
	eb = Fn9836(m, aH, aI)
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
	el = Fn759(m, b, cj)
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
	ey = Fn9833(m, aS)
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
	ex = Fn9836(m, aR, aS)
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
	eH = Fn759(m, b, 3)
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
	aX = 16795130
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
	K = 16795161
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
	K = 16795230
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
	eU = Fn9833(m, bt)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16925687
	if Y != 0 {
		goto bw
	}
	c1 = 16862480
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
	eT = Fn9836(m, bs, bt)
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
	c1 = 16865220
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
	e6 = Fn9833(m, by)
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
	e5 = Fn9836(m, bx, by)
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
	fn = Fn759(m, b, dp)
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
	du = 16862480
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
	du = 16865220
	goto bQ
aj:
	dw = b
	goto am
ak:
	m.StepsLeft = c - 1
	Fn9834(m, dv)
	a = m.M
	c = m.StepsLeft
	goto al
ao:
	m.G0 = dx + 16
	m.StepsLeft = c
	return dy
}
func Fn1068(m *base.Module, l0 int32, l1 int32) int32 {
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
	iF = Fn3537(m, bZ)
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
	iI = *(*int32)(unsafe.Add(a, _consts[24]))
	if iI <= eO {
		dh = 0
		goto r
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(eO<<4)+uint32(_consts[25])))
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
	jk = Fn3537(m, b3)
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
	jn = *(*int32)(unsafe.Add(a, _consts[24]))
	if jn <= e2 {
		do = 0
		goto t
	}
	jo = *(*int32)(unsafe.Add(a, uint32(e2<<4)+uint32(_consts[25])))
	do = jo
t:
	e4 = do
	goto s
ac:
	m.StepsLeft = b - 1
	jA = Fn7073(m, b4, k, a0, J)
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
	j4 = Fn3533(m, dt)
	a = m.M
	b = m.StepsLeft
	du = j4
	dv = j3
	goto cu
cv:
	m.StepsLeft = b - 1
	j6 = Fn7521(m, dv, b9, ds, du)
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
	kl = Fn1069(m, a4, a5, cb, d)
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
	kP = Fn3537(m, ch)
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
	kS = *(*int32)(unsafe.Add(a, _consts[24]))
	if kS <= fw {
		dD = 0
		goto w
	}
	kT = *(*int32)(unsafe.Add(a, uint32(fw<<4)+uint32(_consts[25])))
	dD = kT
w:
	fy = dD
	goto v
ay:
	m.StepsLeft = b - 1
	k5 = Fn7073(m, ba, aF, a9, l)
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
	lH = Fn3533(m, dS)
	a = m.M
	b = m.StepsLeft
	dT = lH
	dU = lG
	goto c6
c7:
	m.StepsLeft = b - 1
	lJ = Fn7521(m, dU, cu, dR, dT)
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
	lZ = Fn1069(m, bl, cx, bk, d)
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
	mh = Fn7073(m, d, H, G, ad)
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
	mM = Fn3533(m, d6)
	a = m.M
	b = m.StepsLeft
	d7 = mM
	d8 = mL
	goto ds
dt:
	m.StepsLeft = b - 1
	mO = Fn7521(m, d8, cI, d5, d7)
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
	m3 = Fn1069(m, bA, bB, cK, d)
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
	nj = Fn7078(m, d, L, aa, o)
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
	nF = Fn7073(m, d, V, bG, o)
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
	n7 = Fn3533(m, ey)
	a = m.M
	b = m.StepsLeft
	ez = n7
	eA = n6
	goto d1
d2:
	m.StepsLeft = b - 1
	n9 = Fn7521(m, eA, c1, ex, ez)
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
	oo = Fn1069(m, cW, cY, c3, d)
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
func Fn1748(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, eg, eh, ei, ej, ek, t, el, em, en, eo, ep, eq, er, es, et int32
	var k, b4, cI, cJ, ae, v, l, cK, w, eu, ev, ew, ex, ey, ez, eA int32
	var x, eB, cL, cM, a2, c, o, eC, b5, eD, af, a3, eE, cN, eF, eG int32
	var eH, a4, n, eI, cO, eJ, eK, a5, eL, cP, eM, f, a6, eN, eO, b6 int32
	var eP, eQ, a7, S, C, eR, eS, eT, eU, eV, eW, ag, eX, eY, eZ, e0 int32
	var e1, ah, cQ, cR, cS, cT, e2, e3, e4, e5, e6, e7, e8, cU, e9, fa int32
	var b7, cV, fb, ai, D, b8, fc, fd, cW, cX, fe, a8, b9, ca, ff, cY int32
	var fg, fh, aj, fi, fj, cZ, c0, c1, ak, fk, fl, fm, fn, fo, fp, fq int32
	var al, fr, fs, ft, c2, c3, fu, a9, fv, cb, c4, p, ba, fw, bb, bc int32
	var cc, bd, be, fx, fy, fz, c5, am, bf, bg, bh, bi, fA, y, cd, an int32
	var c6, ce, fB, cf, c7, ao, ap, T, U, V, W, fC, c8, fD, fE, fF int32
	var aq, fG, c9, da, bj, cg, ch, ci, cj, ck, fH, fI, bk, fJ, fK, fL int32
	var bl, bm, bn, bo, bp, bq, br, bs, fM, db, dc, e, dd, de, bt, bu int32
	var df, ar, as, fN, at, cl, bv, q, X, fO, fP, fQ, au, av, aw, dg int32
	var ax, z, cm, bw, r, fR, dh, cn, fS, Y, s, co, Z, bx, di, dj int32
	var fT, ay, cp, dk, by, cq, cr, dl, fU, cs, dm, bz, dn, fV, do, az int32
	var aA, aB, aC, fW, aD, bA, bB, bC, bD, fX, dp, fY, bE, fZ, f0, f1 int32
	var f2, f3, i, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, dq, dr, h int32
	var ds, dt, du, dv, dw, dx, ct, ge, gf, gg, gh, gi, gj, gk, aa, gl int32
	var gm, bF, cu, aE, cv, dy, cw, bG, dz, dA, cx, dB, dC, dD, gn, dE int32
	var dF, dG, cy, bH, dH, bI, dI, gp, gq, gr, gs, dJ, dK, cz, cA, gt int32
	var cB, gu, dL, cC, dM, gv, gw, bJ, bK, ab, aF, g, bL, A, E, ac int32
	var gx, dN, gy, gz, bM, gA, gB, dO, gC, gD, bN, bO, bP, gE, gF, dP int32
	var gG, bQ, gH, dQ, dR, gI, gJ, bR, bS, aG, gK, gL, gM, bT, gN, gO int32
	var gP, gQ, bU, bV, gR, gS, gT, aH, gU, dS, dT, gV, bW, dU, dV, dW int32
	var dX, dY, cD, dZ, bX, bY, aI, gW, gX, d0, gY, cE, bZ, gZ, g0, b0 int32
	var g1, g2, g3, d1, g4, g5, d2, d3, b1, cF, g6, cG, g7, g8, d4, aJ int32
	var g9, aK, aL, aM, aN, aO, aP, aQ, aR, aS, ha, hb, hc, hd, he, hf int32
	var j, hg, hh, hi, d5, hj, aT, hk, hl, d6, hm, hn, d7, d8, d9, ad int32
	var F, aU, aV, aW, aX, ho, hp, hq, ea, hr, hs, ht, hu, eb, cH, hv int32
	var ec, hw, b2, hx, G, H, I, J, K, L, N, O, P, hy, hz, hA int32
	var hB, hC, hD, u, hE, hF, hG int32
	var ed, Q, B, ee, hH, hI, ef, b3, hJ, aY, R, hK, aZ, hL, hM, a0 int64
	var a1 int64
	d = 0
	ed = 0
	eg = m.G1
	if eg == 2 {
		goto o
	}
	k = l0
	b4 = d
	cI = d
	cJ = d
	ae = d
	v = d
	l = d
	cK = d
	w = d
p:
	eu = m.G1
	if eu == 2 {
		goto q
	}
	x = d
r:
	eB = m.G1
	if eB == 0 {
		goto s
	}
	a2 = cI
	c = cJ
	o = cK
t:
	eC = m.G1
	if eC == 0 {
		goto u
	}
	af = b4
	a3 = a2
v:
	eE = m.G1
	if eE == 0 {
		goto w
	}
	a4 = a3
	n = ae
x:
	eI = m.G1
	cO = 0
	if base.B2i32(eI == cO)|base.B2i32(x == cO) != 0 {
		goto y
	}
	a5 = af
z:
	eL = m.G1
	if eL == 0 {
		goto A
	}
	f = a5
	a6 = a4
B:
	eN = m.G1
	if eN == 0 {
		goto C
	}
	a7 = a6
	S = v
	C = w
D:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(x == 1) != 0 {
		goto E
	}
	a9 = f
F:
	fv = m.G1
	if fv == 0 {
		goto G
	}
	bb = a9
	bc = a7
	cc = S
	bd = l
	be = o
H:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(x == 2) != 0 {
		goto I
	}
	c5 = bb
J:
	am = c5
	bf = bc
	bg = cc
	bh = bd
	bi = be
K:
	fA = m.G1
	if fA == 0 {
		goto L
	}
	y = am
	cd = bf
	an = bg
	c6 = bh
	ce = bi
M:
	fB = m.G1
	if fB == 0 {
		goto N
	}
	c7 = cd
O:
	ao = y
	ap = c7
	T = an
	U = c6
	V = ce
	W = C
h:
	fC = m.G1
	if fC == 0 {
		goto P
	}
Q:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(x == 3) != 0 {
		goto R
	}
	aq = ao
S:
	fG = m.G1
	if fG == 0 {
		goto T
	}
	da = ap
U:
	bj = aq
	cg = da
	ch = T
	ci = U
	cj = V
	ck = W
V:
	fH = m.G1
	if fH == 0 {
		goto W
	}
	bk = k
X:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(x == 4) != 0 {
		goto Y
	}
Z:
	fL = m.G1
	if fL == 0 {
		goto aa
	}
	bl = bk
	bm = bj
	bn = cg
	bo = n
	bp = ch
	bq = ci
	br = cj
	bs = ck
i:
	fM = m.G1
	if fM == 0 {
		goto ab
	}
	dc = br
ac:
	e = bl
	dd = bm
	de = bn
	bt = bo
	bu = bp
	df = bq
	ar = dc
	as = bs
ad:
	fN = m.G1
	if fN == 0 {
		goto ae
	}
	ax = dd
	z = de
	cm = bt
	bw = bu
	r = df
af:
	fR = m.G1
	if fR == 0 {
		goto ag
	}
	aD = ax
	bA = cm
	bB = bw
	bC = r
	bD = as
ah:
	fX = m.G1
	if aD != 0 {
		goto ai
	}
	dp = 1
aj:
	if dp != 0 {
		goto ak
	}
	d6 = aD
al:
	hm = m.G1
	if hm == 0 {
		goto am
	}
	d8 = d6
	d9 = z
an:
	ad = d8
	F = d9
	aU = bA
	aV = bB
	aW = bC
	aX = bD
c:
	ho = m.G1
	if ho != 0 {
		goto ao
	}
	hp = F | 4
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(hp)
	hq = *(*int32)(unsafe.Add(a, uint32(c)+104))
	ea = base.B2i32(0 < hq)
ap:
	hr = m.G1
	if ea|hr != 0 {
		goto aq
	}
	cH = 0
ar:
	hv = m.G1
	if hv == 0 {
		goto as
	}
at:
	b2 = cH
j:
	hx = m.G1
	if hx == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 36
	ek = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ek)))
	el = *(*int32)(unsafe.Add(a, uint32(t)))
	em = *(*int32)(unsafe.Add(a, uint32(t)+8))
	en = *(*int32)(unsafe.Add(a, uint32(t)+12))
	eo = *(*int32)(unsafe.Add(a, uint32(t)+16))
	ep = *(*int32)(unsafe.Add(a, uint32(t)+20))
	eq = *(*int32)(unsafe.Add(a, uint32(t)+24))
	er = *(*int32)(unsafe.Add(a, uint32(t)+28))
	es = *(*int32)(unsafe.Add(a, uint32(t)+32))
	et = *(*int32)(unsafe.Add(a, uint32(t)+4))
	k = el
	b4 = et
	cI = em
	cJ = en
	ae = eo
	v = ep
	l = eq
	cK = er
	w = es
	goto p
a:
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = P
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC + 4
	hD = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(u))) = G
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = N
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = O
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG + 36
	m.StepsLeft = b
	return 0
q:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 4
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	x = eA
	goto r
s:
	cL = *(*int32)(unsafe.Add(a, uint32(k)+20))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(cL)+17)))
	a2 = base.B2i32(cM != 2)
	c = cL
	o = cM
	goto t
u:
	if a2 != 0 {
		e = k
		dd = b4
		de = a2
		bt = ae
		bu = v
		df = l
		ar = o
		as = w
		goto ad
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if b5 != 0 {
		b2 = b5
		goto j
	}
	eD = *(*int32)(unsafe.Add(a, uint32(c)+232))
	af = b5
	a3 = eD
	goto v
w:
	if a3 != 0 {
		bl = k
		bm = af
		bn = a3
		bo = ae
		bp = v
		bq = l
		br = o
		bs = w
		goto i
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	eF = base.B2i32(cN == 2)
	if cN == 2 {
		bl = k
		bm = af
		bn = eF
		bo = ae
		bp = v
		bq = l
		br = o
		bs = w
		goto i
	}
	eG = *(*int32)(unsafe.Add(a, uint32(c)))
	eH = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a4 = eH
	n = eG
	goto x
y:
	m.StepsLeft = b - 1
	eJ = Fn1910(m, a4)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		G = k
		H = af
		I = a4
		J = n
		K = v
		L = l
		N = o
		O = w
		P = 0
		goto a
	}
	a5 = eJ
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = a5
	if a5 != 0 {
		cP = *(*int32)(unsafe.Add(a, uint32(c)+68))
		eM = *(*int32)(unsafe.Add(a, uint32(cP)))
		f = cP
		a6 = eM
		goto B
	}
	m.StepsLeft = b
	return 7
C:
	if a6 != 0 {
		ao = f
		ap = a6
		T = v
		U = l
		V = o
		W = w
		goto h
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	b6 = base.B2i32(eO != 4)
	if b6 != 0 {
		eP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
		eQ = *(*int32)(unsafe.Add(a, _consts[26]))
		a7 = b6
		S = eP
		C = eQ
		goto D
	}
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = Q
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = Q
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = Q
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = Q
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = Q
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 1020
	*(*int32)(unsafe.Add(a, uint32(f))) = 17927000
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = -1
	ao = f
	ap = b6
	T = v
	U = l
	V = o
	W = w
	goto h
E:
	eS = m.G1
	if eS == 2 {
		goto av
	}
	ah = c
	cQ = d
	cR = d
	cS = d
	cT = d
aw:
	e2 = m.G1
	if e2 == 2 {
		goto ax
	}
	cU = d
ay:
	e9 = m.G1
	if e9 == 0 {
		goto az
	}
	ai = cQ
	D = cR
	b8 = cT
aA:
	fc = m.G1
	if fc == 0 {
		goto aB
	}
	a8 = ah
	b9 = cS
	ca = b8
aC:
	ff = m.G1
	cY = 0
	if base.B2i32(ff == cY)|base.B2i32(cU == cY) != 0 {
		goto aD
	}
	aj = a8
aE:
	fi = m.G1
	if fi == 0 {
		goto aF
	}
	c1 = D
aG:
	ak = c1
d:
	fk = m.G1
	if fk == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	c3 = 1
	fu = m.G1
	if fu == c3 {
		G = k
		H = f
		I = a7
		J = n
		K = S
		L = l
		N = o
		O = C
		P = c3
		goto a
	}
	a9 = c2
	goto F
av:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 20
	eW = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(eW)))
	eX = *(*int32)(unsafe.Add(a, uint32(ag)))
	eY = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	e0 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	e1 = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	ah = eX
	cQ = eZ
	cR = e0
	cS = e1
	cT = eY
	goto aw
aI:
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = 0
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 4
	fq = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(al))) = a8
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = ca
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = b9
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 20
	c2 = 0
	goto k
ax:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 4
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	cU = e8
	goto ay
az:
	fa = m.G0
	b7 = fa - 16
	m.G0 = b7
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b7)+12)) = cV
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+12)))
	ai = b7
	D = cV
	b8 = fb
	goto aA
aB:
	if b8 != 0 {
		ak = D
		goto d
	}
	fd = *(*int32)(unsafe.Add(a, uint32(ah)+28))
	if fd == 0 {
		ak = D
		goto d
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ah)+64))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	if cX == 0 {
		ak = D
		goto d
	}
	fe = *(*int32)(unsafe.Add(a, uint32(cX)+40))
	a8 = cW
	b9 = ai + 12
	ca = fe
	goto aC
aD:
	m.StepsLeft = b - 1
	fg = m.T0[ca].(func(*base.Module, int32, int32, int32) int32)(m, a8, 20, b9)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		goto aI
	}
	aj = fg
	goto aE
aF:
	if aj == 12 {
		ak = D
		goto d
	}
	fj = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if fj != 0 {
		goto aJ
	}
	cZ = aj
aK:
	if aj != 0 {
		goto aL
	}
	c0 = cZ
aM:
	c1 = c0
	goto aG
aJ:
	cZ = 1032
	goto aK
aL:
	c0 = aj
	goto aM
aH:
	m.G0 = ai + 16
	c2 = ak
	goto k
G:
	if a9 != 0 {
		am = a9
		bf = a7
		bg = S
		bh = l
		bi = o
		goto K
	}
	if S != 0 {
		goto aN
	}
	cb = 2054
aO:
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+188))
	p = *(*int32)(unsafe.Add(a, uint32(c)+68))
	B = 0
	*(*int64)(unsafe.Add(a, uint32(p)+56)) = B
	*(*int64)(unsafe.Add(a, uint32(p)+48)) = B
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = B
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = B
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = B
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(p))) = B
	if S != 0 {
		goto aP
	}
	ba = 0
aQ:
	if ba != 0 {
		y = p
		cd = cb
		an = ba
		c6 = l
		ce = c4
		goto M
	}
	fw = *(*int32)(unsafe.Add(a, uint32(n)+24))
	bb = p
	bc = cb
	cc = ba
	bd = fw
	be = c4
	goto H
aN:
	cb = 4126
	goto aO
aP:
	ba = C
	goto aQ
I:
	m.StepsLeft = b - 1
	fy = m.T0[bd].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, n, be, bb, bc, 0)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		G = k
		H = bb
		I = bc
		J = n
		K = cc
		L = bd
		N = be
		O = C
		P = 2
		goto a
	}
	c5 = fy
	goto J
L:
	if am != 0 {
		bj = am
		cg = bf
		ch = bg
		ci = bh
		cj = bi
		ck = C
		goto V
	}
	ao = am
	ap = bf
	T = bg
	U = bh
	V = bi
	W = C
	goto h
N:
	*(*int32)(unsafe.Add(a, uint32(y)+56)) = ce
	*(*int32)(unsafe.Add(a, uint32(y)+48)) = cd
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(y))) = 17927000
	*(*int32)(unsafe.Add(a, uint32(y)+52)) = n
	if an <= 0 {
		goto aR
	}
	cf = an
aS:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = cf
	c7 = cf
	goto O
aR:
	cf = 1020
	goto aS
P:
	ee = 0
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = ee
	c8 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(c8)
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c8
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = ee
	goto Q
R:
	m.StepsLeft = b - 1
	fE = Fn1995(m, c)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		G = k
		H = ao
		I = ap
		J = n
		K = T
		L = U
		N = V
		O = W
		P = 3
		goto a
	}
	aq = fE
	goto S
T:
	c9 = base.B2i32(aq == 0)
	if aq == 0 {
		bl = k
		bm = aq
		bn = c9
		bo = n
		bp = T
		bq = U
		br = V
		bs = W
		goto i
	}
	da = c9
	goto U
W:
	fI = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bk = fI
	goto X
Y:
	m.StepsLeft = b - 1
	Fn1766(m, bk)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		G = bk
		H = bj
		I = cg
		J = n
		K = ch
		L = ci
		N = cj
		O = ck
		P = 4
		goto a
	}
	goto Z
aa:
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	m.StepsLeft = b
	return bj
ab:
	db = 3
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(db)
	dc = db
	goto ac
ae:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(e)+28)))
	if at&17 == 0 {
		goto aT
	}
	cl = at & 65519
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(cl)
	if at&1 == 0 {
		au = cl
		av = bt
		aw = bu
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 0
	bv = cl ^ 3
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(bv)
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = X
	if X != 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = e
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(q)+40)))
	if fO == 0 {
		goto l
	}
	fP = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+41)) = uint8(fP)
l:
	*(*int32)(unsafe.Add(a, uint32(q))) = e
	if at&8 != 0 {
		au = bv
		av = q
		aw = X
		goto e
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if fQ != 0 {
		au = bv
		av = q
		aw = X
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = e
	au = bv
	av = q
	aw = X
e:
	dg = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ax = dg
	z = au
	cm = av
	bw = aw
	r = base.B2i32(dg == 0)
	goto af
aT:
	au = at
	av = bt
	aw = bu
	goto e
aU:
	*(*int32)(unsafe.Add(a, uint32(X)+44)) = e
	goto l
ag:
	if r != 0 {
		ad = ax
		F = z
		aU = cm
		aV = bw
		aW = r
		aX = as
		goto c
	}
	dh = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cn = dh - 1
	fS = *(*int32)(unsafe.Add(a, uint32(ax)))
	if uint32(fS) <= uint32(cn) {
		az = cn
		aA = bw
		aB = r
		aC = as
		goto f
	}
	Y = ax
	s = cn
	co = as
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if Z == 0 {
		goto aW
	}
	bx = base.I32_div_u_s(s, Z)
	di = s - bx*Z
	dj = *(*int32)(unsafe.Add(a, uint32(bx<<2+Y)+12))
	if dj != 0 {
		Y = dj
		s = di
		co = bx
		goto aV
	}
	az = di
	aA = Z
	aB = r
	aC = bx
f:
	fW = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aD = base.B2i32(uint32(fW) < uint32(dh))
	bA = az
	bB = aA
	bC = aB
	bD = aC
	goto ah
aW:
	fT = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 4001 <= uint32(fT) {
		goto aX
	}
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s)>>3)+Y)+12)))
	do = int32(uint32(fV)>>(uint(s&7)%32)) & 1
	if do != 0 {
		ad = do
		F = z
		aU = s
		aV = Z
		aW = r
		aX = co
		goto c
	}
	az = s
	aA = Z
	aB = r
	aC = co
	goto f
aX:
	ay = Y + 12
	cp = base.I32_rem_u_s(s, int32(125))
	dk = *(*int32)(unsafe.Add(a, uint32(ay+cp<<2)))
	if dk == 0 {
		az = s
		aA = cp
		aB = r
		aC = ay
		goto f
	}
	by = s + 1
	cq = dk
	cr = cp
	dl = r
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fU = base.B2i32(cq == by)
	if cq == by {
		ad = fU
		F = z
		aU = by
		aV = cr
		aW = dl
		aX = ay
		goto c
	}
	cs = cr + 1
	dm = base.B2i32(cs == 125)
	if cs == 125 {
		goto aZ
	}
	bz = cs
a0:
	dn = *(*int32)(unsafe.Add(a, uint32(ay+bz<<2)))
	if dn != 0 {
		cq = dn
		cr = bz
		dl = dm
		goto aY
	}
	az = by
	aA = bz
	aB = dm
	aC = ay
	goto f
aZ:
	bz = 0
	goto a0
ai:
	dp = fX
	goto aj
ak:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(x == 5) != 0 {
		goto a1
	}
	aT = aD
a2:
	hk = m.G1
	if hk == 0 {
		goto a3
	}
	d6 = aT
	goto al
a1:
	bE = 0
	fZ = m.G1
	if fZ == 2 {
		goto a4
	}
	dq = bE
	dr = bE
	h = e
	ds = d
	dt = bE
	du = d
	dv = d
	dw = d
	dx = d
	ct = d
	ef = ed
	b3 = ed
a5:
	ge = m.G1
	if ge == 2 {
		goto a6
	}
	aa = bE
a7:
	gl = m.G1
	if gl == 0 {
		goto a8
	}
	bJ = dq
	bK = dr
	ab = ds
	aF = dt
	g = du
	bL = dv
	A = dw
	E = dx
	ac = ct
	aY = ef
a9:
	gx = m.G1
	dN = 0
	if base.B2i32(gx == dN)|base.B2i32(aa == dN) != 0 {
		goto ba
	}
	bM = bJ
bb:
	gA = m.G1
	if gA == 0 {
		goto bc
	}
	bN = bM
	bO = bK
	bP = bL
	R = aY
bd:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(aa == 1) != 0 {
		goto be
	}
	bQ = bN
bf:
	gH = m.G1
	if gH == 0 {
		goto bg
	}
	bR = bQ
	bS = bO
	aG = bP
	aZ = b3
bh:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(aa == 2) != 0 {
		goto bi
	}
	bT = bR
bj:
	gN = m.G1
	if gN == 0 {
		goto bk
	}
	bU = bT
	bV = bS
bl:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(aa == 3) != 0 {
		goto bm
	}
	aH = bU
bn:
	gU = m.G1
	if gU == 0 {
		goto bo
	}
	bW = bV
	dU = ab
	dV = A
	dW = E
	dX = ac
bp:
	dY = h
	cD = dU
	dZ = aG
	bX = dV
	bY = dW
	aI = dX
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gW = m.G1
	if gW == 0 {
		goto br
	}
	cE = dY
	bZ = dZ
bs:
	gZ = m.G1
	if gZ == 0 {
		goto bt
	}
	b0 = cE
bu:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(aa == 4) != 0 {
		goto bv
	}
	d1 = b0
bw:
	g4 = m.G1
	if g4 == 0 {
		goto bx
	}
	d2 = bY
	d3 = aI
by:
	b1 = d2
	cF = d3
bz:
	g6 = m.G1
	if g6 == 0 {
		goto bA
	}
bB:
	g8 = m.G1
	if g8 != 0 {
		goto bC
	}
	d4 = aH | cF
bD:
	aJ = d4
g:
	g9 = m.G1
	if g9 == 0 {
		goto bE
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	hj = m.G1
	if hj == 1 {
		G = e
		H = aD
		I = z
		J = bA
		K = bB
		L = bC
		N = ar
		O = bD
		P = 5
		goto a
	}
	aT = d5
	goto a2
a4:
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 - 56
	f3 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(f3)))
	f4 = *(*int32)(unsafe.Add(a, uint32(i)))
	f5 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	f6 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	f7 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	f8 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	f9 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	ga = *(*int32)(unsafe.Add(a, uint32(i)+28))
	gb = *(*int32)(unsafe.Add(a, uint32(i)+32))
	gc = *(*int32)(unsafe.Add(a, uint32(i)+36))
	hH = *(*int64)(unsafe.Add(a, uint32(i)+40))
	hI = *(*int64)(unsafe.Add(a, uint32(i)+48))
	gd = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dq = gd
	dr = f7
	h = f4
	ds = f5
	dt = gc
	du = f6
	dv = f8
	dw = f9
	dx = ga
	ct = gb
	ef = hH
	b3 = hI
	goto a5
b:
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = aS
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he + 4
	hf = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aM
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = aL
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = aO
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = aP
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = aQ
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = aR
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = aF
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = a0
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = a1
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi + 56
	d5 = 0
	goto m
a6:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 4
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	aa = gk
	goto a7
a8:
	gm = m.G0
	bF = gm - 16
	m.G0 = bF
	cu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cv = *(*int32)(unsafe.Add(a, uint32(aE)+52))
	hJ = *(*int64)(unsafe.Add(a, uint32(aE)+80))
	dy = *(*int32)(unsafe.Add(a, uint32(aE)+168))
	cw = dy - 200
	if cw <= 0 {
		cz = cv
		cA = ct
		goto n
	}
	bG = dy - 201
	dz = base.I32_div_u_s(bG, int32(200))
	dA = 3
	if dz&dA != dA {
		goto bF
	}
	dG = cw
	cy = cv
bG:
	if uint32(bG) < 600 {
		cz = cy
		cA = bG
		goto n
	}
	bH = dG - 600
	dH = cy
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = bH + cu
	dI = 600
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(bI+dI))))
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(bI+200))))
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(bI+400))))
	dJ = gq + (gr + (dH + gp + gs))
	dK = 800
	if dK < bH+dI {
		bH = bH - dK
		dH = dJ
		goto bH
	}
	cz = dJ
	cA = bG
n:
	gt = int32(*(*uint16)(unsafe.Add(a, uint32(h)+28)))
	cB = 8
	gu = gt | cB
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(gu)
	dL = *(*int32)(unsafe.Add(a, uint32(aE)+68))
	cC = *(*int32)(unsafe.Add(a, uint32(h)+24))
	dM = 16711935
	*(*int32)(unsafe.Add(a, uint32(bF)+8)) = base.I32_rotr(cC&dM, cB) | base.I32_rotr(cC, int32(24))&dM
	gv = *(*int32)(unsafe.Add(a, uint32(dL)))
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+12))
	bJ = dL
	bK = gw
	ab = cC
	aF = bF
	g = aE
	bL = bF + cB
	A = cz
	E = cu
	ac = cA
	aY = hJ
	goto a9
bF:
	cx = cw
	dB = (dz + 1) & 3
	dC = cv
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dD = cx - 200
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(cx+cu))))
	dE = dC + gn
	dF = dB - 1
	if dF != 0 {
		cx = dD
		dB = dF
		dC = dE
		goto bI
	}
	dG = dD
	cy = dE
	goto bG
ba:
	m.StepsLeft = b - 1
	gy = m.T0[bK].(func(*base.Module, int32, int32, int32, int64) int32)(m, bJ, bL, 4, aY)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		aK = bJ
		aL = bK
		aM = h
		aN = ab
		aO = bL
		aP = A
		aQ = E
		aR = ac
		a0 = aY
		a1 = b3
		aS = 0
		goto b
	}
	bM = gy
	goto bb
bc:
	if bM != 0 {
		aJ = bM
		goto g
	}
	gB = *(*int32)(unsafe.Add(a, uint32(g)+168))
	dO = *(*int32)(unsafe.Add(a, uint32(g)+68))
	gC = *(*int32)(unsafe.Add(a, uint32(dO)))
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+12))
	bN = dO
	bO = gD
	bP = gB
	R = aY + 4
	goto bd
be:
	m.StepsLeft = b - 1
	gF = m.T0[bO].(func(*base.Module, int32, int32, int32, int64) int32)(m, bN, E, bP, R)
	a = m.M
	b = m.StepsLeft
	dP = 1
	gG = m.G1
	if gG == dP {
		aK = bN
		aL = bO
		aM = h
		aN = ab
		aO = bP
		aP = A
		aQ = E
		aR = ac
		a0 = R
		a1 = b3
		aS = dP
		goto b
	}
	bQ = gF
	goto bf
bg:
	if bQ != 0 {
		aJ = bQ
		goto g
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(g)+68))
	hK = *(*int64)(unsafe.Add(a, uint32(g)+168))
	dR = 16711935
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = base.I32_rotr(A, int32(24))&dR | base.I32_rotr(A&dR, int32(8))
	gI = *(*int32)(unsafe.Add(a, uint32(dQ)))
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)+12))
	bR = dQ
	bS = gJ
	aG = aF + 12
	aZ = R + hK
	goto bh
bi:
	m.StepsLeft = b - 1
	gL = m.T0[bS].(func(*base.Module, int32, int32, int32, int64) int32)(m, bR, aG, 4, aZ)
	a = m.M
	b = m.StepsLeft
	gM = m.G1
	if gM == 1 {
		aK = bR
		aL = bS
		aM = h
		aN = ab
		aO = aG
		aP = A
		aQ = E
		aR = ac
		a0 = R
		a1 = aZ
		aS = 2
		goto b
	}
	bT = gL
	goto bj
bk:
	if bT != 0 {
		aJ = bT
		goto g
	}
	gO = *(*int32)(unsafe.Add(a, uint32(g)+48))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = gO + 1
	hL = *(*int64)(unsafe.Add(a, uint32(g)+80))
	hM = *(*int64)(unsafe.Add(a, uint32(g)+168))
	*(*int64)(unsafe.Add(a, uint32(g)+80)) = hL + hM + 8
	gP = *(*int32)(unsafe.Add(a, uint32(h)+24))
	gQ = *(*int32)(unsafe.Add(a, uint32(g)+60))
	bU = gQ
	bV = gP
	goto bl
bm:
	m.StepsLeft = b - 1
	gS = Fn1911(m, bU, bV)
	a = m.M
	b = m.StepsLeft
	gT = m.G1
	if gT == 1 {
		aK = bU
		aL = bV
		aM = h
		aN = ab
		aO = aG
		aP = A
		aQ = E
		aR = ac
		a0 = R
		a1 = aZ
		aS = 3
		goto b
	}
	aH = gS
	goto bn
bo:
	dS = *(*int32)(unsafe.Add(a, uint32(g)+104))
	if dS <= 0 {
		aJ = aH
		goto g
	}
	dT = 0
	gV = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bW = gV
	dU = dT
	dV = 16
	dW = dS
	dX = dT
	goto bp
br:
	gX = *(*int32)(unsafe.Add(a, uint32(g)+100))
	d0 = bX + gX
	gY = *(*int32)(unsafe.Add(a, uint32(d0+4)))
	cE = d0
	bZ = base.B2i32(uint32(gY) < uint32(bW))
	goto bs
bt:
	if bZ != 0 {
		b1 = bY
		cF = aI
		goto bz
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(cE)))
	b0 = g0
	goto bu
bv:
	m.StepsLeft = b - 1
	g2 = Fn1911(m, b0, bW)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		aK = aH
		aL = bW
		aM = b0
		aN = cD
		aO = bZ
		aP = bX
		aQ = bY
		aR = aI
		a0 = R
		a1 = aZ
		aS = 4
		goto b
	}
	d1 = g2
	goto bw
bx:
	g5 = *(*int32)(unsafe.Add(a, uint32(g)+104))
	d2 = g5
	d3 = d1 | aI
	goto by
bA:
	cG = cD + 1
	g7 = base.B2i32(cG < b1)
	if cG < b1 {
		dY = g7
		cD = cG
		dZ = bZ
		bX = bX + 48
		bY = b1
		aI = cF
		goto bq
	}
	goto bB
bC:
	d4 = aH
	goto bD
bE:
	m.G0 = aF + 16
	d5 = aJ
	goto m
a3:
	if aT != 0 {
		b2 = aT
		goto j
	}
	hl = int32(*(*uint16)(unsafe.Add(a, uint32(e)+28)))
	ad = aT
	F = hl
	aU = bA
	aV = bB
	aW = bC
	aX = bD
	goto c
am:
	hn = base.B2i32(ar == 4)
	if ar == 4 {
		goto bJ
	}
	d7 = z | 8
bK:
	d8 = hn
	d9 = d7
	goto an
bJ:
	d7 = z
	goto bK
ao:
	ea = F
	goto ap
aq:
	hs = m.G1
	if base.B2i32(hs == 0)|base.B2i32(x == 6) != 0 {
		goto bL
	}
	eb = ad
bM:
	cH = eb
	goto ar
bL:
	m.StepsLeft = b - 1
	ht = Fn1746(m, e)
	a = m.M
	b = m.StepsLeft
	hu = m.G1
	if hu == 1 {
		G = e
		H = ad
		I = F
		J = aU
		K = aV
		L = aW
		N = ar
		O = aX
		P = 6
		goto a
	}
	eb = ht
	goto bM
as:
	ec = *(*int32)(unsafe.Add(a, uint32(e)+24))
	hw = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(ec) <= uint32(hw) {
		b2 = cH
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ec
	goto at
au:
	m.StepsLeft = b
	return b2
}
func Fn1876(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(ep&255)+uint32(_consts[27]))))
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
	z = 17012021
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
	g4 = Fn1876(m, aN, b0, c, 65, e)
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
	g8 = Fn2038(m, b2, b1, c)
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
	Fn2037(m, b3, b4, c)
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
	b6 = 16956942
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
	hk = Fn1732(m, ab)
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
	Fn1723(m, aZ)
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
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(dm)+uint32(_consts[28]))))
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
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(eU)+uint32(_consts[28]))))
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
	h2 = Fn9830(m, al, 16944554)
	a = m.M
	b = m.StepsLeft
	eX = h2 & 1073741823
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(al+eX))))
	m.StepsLeft = b - 1
	h4 = Fn1831(m, al, ce, eX+base.B2i32(h3 != 0), 1)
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
	Fn1723(m, a1)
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
	du = 16811532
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
	i1 = Fn1733(m, dt, du, bs)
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
	jg = Fn1722(m, g, am, -1, ff, 1140)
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
	jl = Fn1912(m, jk, g)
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
	Fn1829(m, g, fo)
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
	Fn2037(m, g, cm, fu)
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
	jF = Fn1796(m, g, c)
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
	jK = Fn1876(m, a4, bu, c, f, aq)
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
	kd = Fn1831(m, ka, bw+8, kb, kc)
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
	j7 = Fn1830(m, ac, ac)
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
	Fn2037(m, D, bx, c)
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
	kx = Fn1732(m, by)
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
	Fn1723(m, af)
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
	kI = Fn1732(m, aH)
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
	kR = Fn1677(m, aH, c1)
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
	kX = Fn1722(m, ar, ay, bT, 0, 1140)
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
	k2 = Fn1732(m, bF)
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
	Fn2037(m, aK, cE, bc)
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
	Fn1718(m, cV, 16779097, 0)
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
	Fn1780(m, cS)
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
func Fn2186(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, fr, fs, ft, fu, fv, G, fw, fx, fy, fz, fA, fB, fC, fD, fE int32
	var fF, fG, B, y, H, C, dh, di, dj, bV, bW, bX, bY, fH, fI, fJ int32
	var fK, fL, fM, fN, i, fO, fP, dk, fQ, dl, dm, f, c, L, fR, a0 int32
	var dn, ax, an, bZ, b0, fS, fT, b1, bj, b2, do, fU, dp, Y, a1, dq int32
	var dr, fV, ds, dt, b3, fW, fX, fY, du, dv, dw, ao, fZ, dx, f0, dy int32
	var f1, dz, f2, f3, f4, f5, b4, b5, a2, f6, b6, f7, b7, b8, dA, Z int32
	var bk, bl, bm, bn, bo, bp, bq, b9, ca, cb, cc, cd, ce, cf, f8, dB int32
	var dC, f9, ga, dD, gb, cg, D, E, h, d, g, e, gc, J, gd, ge int32
	var gf, br, gg, dE, gh, dF, gi, gj, gk, gl, ch, gm, gn, gp, bs, gq int32
	var dG, gr, dH, gs, gt, gu, gv, gw, dI, gx, ay, gy, gz, gA, gB, gC int32
	var gD, gE, dJ, gF, gG, gH, dK, dL, ci, gI, dM, gJ, gK, gL, gM, gN int32
	var gO, gP, gQ, gR, dN, gS, gT, gU, gV, gW, gX, gY, cj, gZ, g0, g1 int32
	var bt, g2, dO, g3, dP, g4, g5, g6, g7, g8, dQ, g9, az, ha, hb, hc int32
	var hd, he, hf, hg, dR, hh, hi, hj, dS, dT, ck, hk, dU, hl, hm, hn int32
	var ho, hp, hq, hr, hs, ht, dV, hu, hv, hw, hx, hy, hz, hA, dW, hB int32
	var a3, aA, dX, bu, a4, a5, dY, dZ, hC, hD, cl, cm, hE, d0, d1, cn int32
	var d2, hF, d3, d4, hG, bv, co, bw, N, a6, bx, hH, hI, by, hJ, d5 int32
	var hK, d6, hL, hM, hN, hO, hP, d7, hQ, aB, hR, hS, hT, hU, hV, hW int32
	var hX, d8, hY, hZ, h0, d9, ea, cp, h1, eb, h2, h3, h4, h5, h6, h7 int32
	var h8, h9, ia, ec, ib, ic, id, ie, ig, ih, ii, V, ij, ed, ee, ik int32
	var bz, ap, il, ef, eg, eh, bA, im, in, io, W, ip, ei, ej, iq, ir int32
	var cq, cr, is, it, iu, iv, ek, el, cs, aa, iw, ix, bB, iy, em, iz int32
	var iA, iB, iC, iD, iE, iF, ct, en, aC, cu, O, iG, a7, bC, eo, cv int32
	var aq, P, iH, iI, iJ, w, iK, ep, iL, ab, bD, iM, iN, iO, eq, iP int32
	var er, es, et, bE, iQ, iR, iS, cw, iT, iU, bF, iV, iW, bG, iX, iY int32
	var iZ, cx, i0, i1, i2, i3, i4, eu, ev, ew, cy, i5, i6, bH, i7, i8 int32
	var aD, bI, i9, cz, ja, bJ, ar, jb, ex, jc, jd, je, jf, jg, jh, ji int32
	var ey, ez, cA, cB, cC, jj, jk, bK, bL, jl, eA, jm, jn, eB, a8, bM int32
	var eC, aE, jo, eD, aF, R, jp, eE, jq, jr, js, cD, jt, cE, ju, jv int32
	var jw, eF, K, jx, eG, eH, F, aG, eI, aH, cF, cG, cH, z, eJ, eK int32
	var eL, jy, cI, eM, eN, eO, jz, jA, bN, cJ, cK, jB, jC, eP, jD, as int32
	var at, cL, eQ, eR, cM, cN, eS, cO, eT, eU, eV, eW, eX, jE, bO, cP int32
	var cQ, cR, cS, cT, jF, eY, jG, jH, cU, cV, aI, a9, ba, bb, au, av int32
	var jI, jJ, eZ, jK, jL, bP, jM, jN, jO, cW, jP, jQ, jR, bQ, bc, jS int32
	var jT, jU, e0, jV, bR, jW, e1, jX, jY, aJ, aK, aL, aM, aN, aO, aP int32
	var aQ, jZ, e2, j0, j1, j2, j3, j4, e3, j5, j6, aR, cX, j7, j8, j9 int32
	var ka, kb, kc, kd, cY, ke, kf, e4, kg, bd, e5, e6, kh, e7, ki, kj int32
	var kk, kl, km, cZ, kn, e8, ko, Q, c0, kp, kq, kr, ks, e9, kt, fa int32
	var c1, ku, fb, kv, kw, fc, fd, be, kx, fe, ff, fg, fh, ky, kz, kA int32
	var kB, kC, kD, fi, kE, kF, kG, kH, kI, ac, ad, ae, X, af, ag, ah int32
	var ai, kJ, kK, fj, kL, kM, kN, j, k, l, n, o, p, q, r, s int32
	var t, kO, kP, kQ, kR, kS, kT, I, kU, kV, kW int32
	var kX, aS, bf, fk, bS, c2, A, kY, c3, kZ, c4, fl, bT, c5, aT, c6 int64
	var aj, fm, fn, k0, bg, k1, c7, c8, aU, c9, bU, S, da, fo, ak, bh int64
	var aw, aV, al, u int64
	var k2, x, db, dc, dd, de, df, fp, fq, k3, aW, T, k4, aX, dg, aY float64
	var bi, aZ, am, v float64
	_, _, _, _ = hF, i1, i3, kL
	U = 0
	fr = m.G1
	if fr == 2 {
		goto A
	}
	B = l0
	y = l1
	H = l2
	C = l3
	dh = U
	di = U
	dj = U
	bV = U
	bW = U
	bX = U
	bY = U
	aS = 0
	x = float64(0)
B:
	fH = m.G1
	if fH == 2 {
		goto C
	}
	i = U
D:
	fO = m.G1
	if fO == 0 {
		goto E
	}
	dm = U
	f = dh
	c = di
	L = dj
F:
	fR = m.G1
	if fR == 0 {
		goto G
	}
	b9 = B
	ca = y
	cb = L
	cc = bV
	cd = bW
	ce = bX
	cf = bY
	c2 = aS
H:
	f8 = m.G1
	dB = 0
	if base.B2i32(f8 == dB)|base.B2i32(i == dB) != 0 {
		goto I
	}
	dD = b9
J:
	gb = m.G1
	if gb == 0 {
		goto b
	}
	cg = dD
	D = ca
	E = cb
	h = cc
	d = cd
	g = ce
	e = cf
	A = c2
n:
	gc = m.G1
	if gc != 0 {
		goto K
	}
	J = h & 15
L:
	gd = m.G1
	if gd == 0 {
		goto M
	}
	br = J
N:
	gg = m.G1
	if br != 0 {
		goto O
	}
	dE = 1
P:
	if dE != 0 {
		goto Q
	}
R:
	gk = m.G1
	if gk == 0 {
		goto S
	}
	ch = br
T:
	gm = m.G1
	if gm == 0 {
		goto U
	}
	bs = ch
V:
	gq = m.G1
	if bs != 0 {
		goto W
	}
	dG = 1
X:
	if dG != 0 {
		goto Y
	}
Z:
	gX = m.G1
	if gX == 0 {
		goto aa
	}
	cj = bs
ab:
	gZ = m.G1
	if gZ == 0 {
		goto ac
	}
	bt = cj
ad:
	g2 = m.G1
	if bt != 0 {
		goto ae
	}
	dO = 1
af:
	if dO != 0 {
		goto ag
	}
ah:
	hz = m.G1
	if hz == 0 {
		goto ai
	}
	dW = bt
aj:
	hB = m.G1
	if hB == 0 {
		goto ak
	}
	bw = dW
	N = D
	a6 = C
	bx = E
al:
	hH = m.G1
	if hH == 0 {
		goto am
	}
	by = bw
	bg = A
an:
	hJ = m.G1
	if by != 0 {
		goto ao
	}
	d5 = 1
ap:
	if d5 != 0 {
		goto aq
	}
ar:
	ih = m.G1
	if ih == 0 {
		goto as
	}
	V = by
	c8 = bg
at:
	ij = m.G1
	if ij == 0 {
		goto au
	}
	bz = a6
	ap = bx
av:
	il = m.G1
	if il == 0 {
		goto aw
	}
	bA = bz
	aU = c8
ax:
	im = m.G1
	if base.B2i32(im == 0)|base.B2i32(i == 5) != 0 {
		goto ay
	}
	W = f
az:
	ip = m.G1
	if ip == 0 {
		goto aA
	}
	cq = V
	cr = bA
aB:
	is = m.G1
	if base.B2i32(is == 0)|base.B2i32(i == 6) != 0 {
		goto aC
	}
aD:
	iu = m.G1
	if iu == 0 {
		goto aE
	}
	ek = W
aF:
	el = cq
	cs = cr
	aa = ek
	c9 = aU
aG:
	iw = m.G1
	if iw == 0 {
		goto aH
	}
	bB = el
	aW = x
aI:
	iy = m.G1
	if bB != 0 {
		goto aJ
	}
	em = 1
aK:
	if em != 0 {
		goto aL
	}
aM:
	iC = m.G1
	if iC == 0 {
		goto aN
	}
o:
	iE = m.G1
	if iE == 0 {
		goto aO
	}
	ct = bB
	en = N
	aC = cs
	cu = aa
	O = ap
	bU = c9
	T = aW
aP:
	iG = m.G1
	if iG == 0 {
		goto aQ
	}
	cv = ct
	aq = en
	P = cu
	S = bU
aR:
	iH = m.G1
	if base.B2i32(iH == 0)|base.B2i32(i == 8) != 0 {
		goto aS
	}
	w = cv
aT:
	iK = m.G1
	if iK == 0 {
		goto aU
	}
	ab = aq
	bD = aC
aV:
	iM = m.G1
	if iM == 0 {
		goto aW
	}
	bE = bD
aX:
	iQ = m.G1
	if base.B2i32(iQ == 0)|base.B2i32(i == 9) != 0 {
		goto aY
	}
aZ:
	iS = m.G1
	if iS == 0 {
		aD = bE
		bI = P
		goto j
	}
	cw = bE
p:
	iT = m.G1
	if iT == 0 {
		goto a0
	}
	bF = cw
a1:
	iV = m.G1
	if iV == 0 {
		goto a2
	}
	bG = bF
a3:
	iX = m.G1
	if base.B2i32(iX == 0)|base.B2i32(i == 10) != 0 {
		goto a4
	}
	cx = P
a5:
	i0 = m.G1
	if i0 == 0 {
		goto a6
	}
	ev = bG
a7:
	ew = ev
	cy = cx
a8:
	i5 = m.G1
	if i5 == 0 {
		goto a9
	}
	bH = ew
ba:
	i7 = m.G1
	if base.B2i32(i7 == 0)|base.B2i32(i == 11) != 0 {
		goto bb
	}
bc:
	aD = bH
	bI = cy
j:
	i9 = m.G1
	if i9 == 0 {
		goto bd
	}
	bJ = w
	ar = bI
	aX = T
be:
	jb = m.G1
	if bJ != 0 {
		goto bf
	}
	ex = 1
bg:
	if ex != 0 {
		goto bh
	}
bi:
	jf = m.G1
	if jf == 0 {
		goto bj
	}
q:
	jh = m.G1
	if jh == 0 {
		goto bk
	}
	ey = bJ
	ez = ab
	cA = aD
	cB = ar
	cC = O
	da = S
	dg = aX
bl:
	jj = m.G1
	if jj == 0 {
		goto bm
	}
	bK = ey
	bL = ez
bn:
	jl = m.G1
	if base.B2i32(jl == 0)|base.B2i32(i == 13) != 0 {
		goto bo
	}
bp:
	jn = m.G1
	if jn == 0 {
		goto b
	}
	eB = bK
	a8 = bL
	bM = cA
	eC = cB
	aE = cC
	fo = da
	aY = dg
bq:
	jo = m.G1
	if jo == 0 {
		goto br
	}
	aF = eB
	R = eC
	ak = fo
bs:
	jp = m.G1
	if aF != 0 {
		goto bt
	}
	eE = 1
bu:
	if eE != 0 {
		goto bv
	}
	cE = bM
bw:
	ju = m.G1
	if base.B2i32(ju == 0)|base.B2i32(i == 15) != 0 {
		goto bx
	}
	eF = cE
by:
	K = eF
bz:
	jx = m.G1
	if jx == 0 {
		goto bA
	}
	bO = aF
	cP = a8
	cQ = aE
	cR = h
	cS = g
	cT = e
bB:
	jF = m.G1
	if base.B2i32(jF == 0)|base.B2i32(i == 16) != 0 {
		goto bC
	}
bD:
	jH = m.G1
	if jH == 0 {
		goto b
	}
	cU = bO
	cV = cP
	aI = K
	a9 = R
	ba = cQ
	bb = cR
	au = cS
	av = cT
	bh = ak
	bi = aY
bE:
	jI = m.G1
	if jI == 0 {
		goto bF
	}
	bP = cU
bG:
	jM = m.G1
	if base.B2i32(jM == 0)|base.B2i32(i == 17) != 0 {
		goto bH
	}
bI:
	jO = m.G1
	if jO == 0 {
		goto b
	}
	cW = bP
r:
	jP = m.G1
	if jP == 0 {
		goto bJ
	}
	bQ = cW
	bc = cV
bK:
	jS = m.G1
	if base.B2i32(jS == 0)|base.B2i32(i == 18) != 0 {
		goto bL
	}
	e0 = bQ
bM:
	jV = m.G1
	if jV != 0 {
		goto bN
	}
	bR = c + 16
bO:
	jW = m.G1
	if base.B2i32(jW == 0)|base.B2i32(i == 19) != 0 {
		goto bP
	}
bQ:
	jY = m.G1
	if jY == 0 {
		goto b
	}
	aJ = bR
	aK = bc
	aL = aI
	aM = a9
	aN = ba
	aO = bb
	aP = au
	aQ = av
	aV = bh
	aZ = bi
g:
	jZ = m.G1
	if base.B2i32(jZ == 0)|base.B2i32(i == 20) != 0 {
		goto bR
	}
bS:
	kI = m.G1
	if kI == 0 {
		goto b
	}
	ac = aJ
	ad = aK
	ae = aL
	X = aM
	af = aN
	ag = aO
	ah = aP
	ai = aQ
	al = aV
	am = aZ
c:
	kJ = m.G1
	if kJ == 0 {
		goto bT
	}
bU:
	kK = m.G1
	if base.B2i32(kK == 0)|base.B2i32(i == 21) != 0 {
		goto bV
	}
b:
	kN = m.G1
	if kN == 0 {
		goto bW
	}
bX:
	m.StepsLeft = b
	return
A:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 60
	fv = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(fv)))
	fw = *(*int32)(unsafe.Add(a, uint32(G)))
	fx = *(*int32)(unsafe.Add(a, uint32(G)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(G)+8))
	fz = *(*int32)(unsafe.Add(a, uint32(G)+12))
	fA = *(*int32)(unsafe.Add(a, uint32(G)+16))
	fB = *(*int32)(unsafe.Add(a, uint32(G)+20))
	fC = *(*int32)(unsafe.Add(a, uint32(G)+24))
	fD = *(*int32)(unsafe.Add(a, uint32(G)+28))
	kX = *(*int64)(unsafe.Add(a, uint32(G)+32))
	fE = *(*int32)(unsafe.Add(a, uint32(G)+40))
	fF = *(*int32)(unsafe.Add(a, uint32(G)+44))
	k2 = *(*float64)(unsafe.Add(a, uint32(G)+48))
	fG = *(*int32)(unsafe.Add(a, uint32(G)+56))
	B = fw
	y = fx
	H = fy
	C = fz
	dh = fA
	di = fB
	dj = fC
	bV = fG
	bW = fD
	bX = fE
	bY = fF
	aS = kX
	x = k2
	goto B
a:
	kO = m.G2
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = t
	kQ = m.G2
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	*(*int32)(unsafe.Add(a, uint32(kQ))) = kS + 4
	kT = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(I))) = j
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(I)+28)) = q
	*(*int64)(unsafe.Add(a, uint32(I)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(I)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(I)+44)) = s
	*(*float64)(unsafe.Add(a, uint32(I)+48)) = v
	*(*int32)(unsafe.Add(a, uint32(I)+56)) = p
	kU = m.G2
	kV = m.G2
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(kU))) = kW + 60
	m.StepsLeft = b
	return
C:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 4
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	i = fN
	goto D
E:
	fP = m.G0
	dk = fP - 208
	m.G0 = dk
	fQ = *(*int32)(unsafe.Add(a, uint32(H)))
	dl = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dm = base.B2i32(uint32(dl) <= uint32(y))
	f = fQ
	c = dk
	L = dl
	goto F
G:
	if dm != 0 {
		bk = B
		bl = y
		bm = L
		bn = bV
		bo = bW
		bp = bX
		bq = bY
		bS = aS
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	dn = *(*int32)(unsafe.Add(a, uint32(B)))
	ax = dn + y
	an = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	bZ = int32(uint32(an) >> 4)
	if 192 <= uint32(an) {
		goto bY
	}
	b1 = bZ
	bj = 1
bZ:
	bf = base.I64_extend_i32_u(bj) + (base.I64_extend_i32_u(y) + base.I64_extend_i32_u(b1)&255)
	b2 = base.B2i32(uint64(bf) <= uint64(base.I64_extend_i32_u(L)))
	if b2 == 0 {
		goto b0
	}
b1:
	dp = b1 & 255
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dp
	cg = dp
	D = b2
	E = L
	h = an
	d = a0
	g = bj
	e = ax
	A = bf
	goto n
h:
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = 1
	b9 = bk
	ca = bl
	cb = bm
	cc = bn
	cd = bo
	ce = bp
	cf = bq
	c2 = bS
	goto H
b2:
	Y = c + 12
	a1 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	switch bZ - 13 {
	case 0:
		goto b3
	case 1:
		goto b4
	default:
	}
	du = y + 8
	if uint32(a1) <= uint32(du) {
		goto b5
	}
	dw = *(*int32)(unsafe.Add(a, uint32(B)))
	ao = dw + y
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(ao+1))))
	if fZ != 0 {
		goto b6
	}
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(ao+2))))
	if f0 != 0 {
		goto b7
	}
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(ao+3))))
	if f1 != 0 {
		goto b8
	}
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(ao+4))))
	if f2 != 0 {
		b7 = 0
		b8 = 0
		goto s
	}
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(ao+6))))
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(ao+5))))
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(ao+7))))
	b4 = f3<<16 | f4<<24 | f5<<8
	b5 = du + dw
	a2 = 9
t:
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	b6 = b4 | f6
	fk = base.I64_extend_i32_u(a2) + (base.I64_extend_i32_u(b6) + base.I64_extend_i32_u(y))
	if uint64(fk) <= uint64(base.I64_extend_i32_u(a1)) {
		b7 = a2
		b8 = b6
		goto s
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(B)+40))
	if uint64(base.I64_extend_i32_u(a1-f7)) < uint64(fk) {
		goto k
	}
	b7 = a2
	b8 = b6
s:
	*(*int32)(unsafe.Add(a, uint32(Y))) = b8
	Z = b7
f:
	if Z != 0 {
		cg = B
		D = y
		E = Y
		h = an
		d = a0
		g = Z
		e = ax
		A = aS
		goto n
	}
	bk = B
	bl = y
	bm = Y
	bn = an
	bo = a0
	bp = Z
	bq = ax
	bS = aS
	goto h
bY:
	if bZ != 12 {
		goto b2
	}
	b0 = y + 1
	fS = base.B2i32(uint32(L) <= uint32(b0))
	if uint32(L) <= uint32(b0) {
		bk = B
		bl = y
		bm = L
		bn = an
		bo = a0
		bp = fS
		bq = ax
		bS = aS
		goto h
	}
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(b0+dn))))
	b1 = fT
	bj = 2
	goto bZ
b0:
	do = *(*int32)(unsafe.Add(a, uint32(B)+40))
	fU = base.B2i32(uint64(base.I64_extend_i32_u(L-do)) < uint64(bf))
	if uint64(base.I64_extend_i32_u(L-do)) < uint64(bf) {
		bk = fU
		bl = b2
		bm = L
		bn = an
		bo = a0
		bp = bj
		bq = ax
		bS = bf
		goto h
	}
	goto b1
k:
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(Y))) = dA
	Z = dA
	goto f
b4:
	ds = y + 4
	if uint32(a1) <= uint32(ds) {
		goto k
	}
	dt = *(*int32)(unsafe.Add(a, uint32(B)))
	b3 = dt + y
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(b3+2))))
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(b3+1))))
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(b3+3))))
	b4 = fW<<16 | fX<<24 | fY<<8
	b5 = ds + dt
	a2 = 5
	goto t
b3:
	dq = y + 2
	if uint32(a1) <= uint32(dq) {
		goto k
	}
	dr = *(*int32)(unsafe.Add(a, uint32(B)))
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(y+dr+1))))
	b4 = fV << 8
	b5 = dr + dq
	a2 = 3
	goto t
b5:
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(Y))) = dv
	Z = dv
	goto f
b6:
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(Y))) = dx
	Z = dx
	goto f
b7:
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(Y))) = dy
	Z = dy
	goto f
b8:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(Y))) = dz
	Z = dz
	goto f
I:
	dC = 1
	m.StepsLeft = b - 1
	f9 = Fn1722(m, f, 16922704, -1, dC, -1)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == dC {
		j = b9
		k = ca
		l = C
		n = f
		o = cb
		p = cc
		q = cd
		r = ce
		s = cf
		u = c2
		v = x
		t = 0
		goto a
	}
	dD = f9
	goto J
K:
	J = cg
	goto L
M:
	switch J {
	case 0:
	case 1:
		ch = J
		goto T
	case 2:
		cj = J
		goto ab
	case 3, 4:
		dW = J
		goto aj
	case 5, 6:
		ct = J
		en = D
		aC = C
		cu = f
		O = E
		bU = A
		T = x
		goto aP
	case 7, 10:
		ey = J
		ez = D
		cA = C
		cB = f
		cC = E
		da = A
		dg = x
		goto bl
	case 8, 9:
		eB = J
		a8 = D
		bM = C
		eC = f
		aE = E
		fo = A
		aY = x
		goto bq
	case 11, 12:
		cU = J
		cV = D
		aI = C
		a9 = f
		ba = E
		bb = h
		au = g
		av = e
		bh = A
		bi = x
		goto bE
	default:
		ac = J
		ad = D
		ae = C
		X = f
		af = E
		ag = h
		ah = g
		ai = e
		al = A
		am = x
		goto c
	}
	ge = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ge != 0 {
		ac = J
		ad = D
		ae = C
		X = f
		af = E
		ag = h
		ah = g
		ai = e
		al = A
		am = x
		goto c
	}
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	br = base.B2i32(gf&144 == 0)
	goto N
O:
	dE = gg
	goto P
Q:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(i == 1) != 0 {
		goto b9
	}
ca:
	gj = m.G1
	if gj == 0 {
		goto b
	}
	goto R
b9:
	m.StepsLeft = b - 1
	Fn1723(m, f)
	a = m.M
	b = m.StepsLeft
	dF = 1
	gi = m.G1
	if gi == dF {
		j = br
		k = D
		l = C
		n = f
		o = E
		p = h
		q = d
		r = g
		s = e
		u = A
		v = x
		t = dF
		goto a
	}
	goto ca
S:
	gl = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(gl)
	goto b
U:
	gn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if gn != 0 {
		ac = ch
		ad = D
		ae = C
		X = f
		af = E
		ag = h
		ah = g
		ai = e
		al = A
		am = x
		goto c
	}
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	bs = base.B2i32(gp&144 == 0)
	goto V
W:
	dG = gq
	goto X
Y:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(i == 2) != 0 {
		goto cb
	}
cc:
	gW = m.G1
	if gW == 0 {
		goto b
	}
	goto Z
cb:
	dH = 0
	gs = m.G1
	if gs == 2 {
		goto cd
	}
	ay = f
	c3 = 1
ce:
	gy = m.G1
	if gy == 2 {
		goto cf
	}
	dJ = dH
cg:
	gF = m.G1
	gG = m.G1
	if gG != 0 {
		goto ch
	}
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+17)))
	dK = base.B2i32(gH&144 == 0)
ci:
	if dK != 0 {
		goto cj
	}
	dL = 1
ck:
	ci = 0
	gI = m.G1
	if base.B2i32(gI == ci)|base.B2i32(dJ == ci) != 0 {
		goto cl
	}
	dM = ci
cm:
	if dM != 0 {
		goto cn
	}
co:
	gK = m.G1
	if gK == 0 {
		goto cp
	}
u:
	gV = m.G1
	if gV == 1 {
		j = bs
		k = D
		l = C
		n = f
		o = E
		p = h
		q = d
		r = g
		s = e
		u = A
		v = x
		t = 2
		goto a
	}
	goto cc
cd:
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv - 12
	gw = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(gw)))
	gx = *(*int32)(unsafe.Add(a, uint32(dI)))
	kY = *(*int64)(unsafe.Add(a, uint32(dI)+4))
	ay = gx
	c3 = kY
	goto ce
cq:
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = 0
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 4
	gR = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = ay
	*(*int64)(unsafe.Add(a, uint32(dN)+4)) = c3
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU + 12
	goto u
cf:
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB - 4
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	dJ = gE
	goto cg
ch:
	dK = dH
	goto ci
cj:
	dL = gF
	goto ck
cl:
	dM = dL
	goto cm
cn:
	m.StepsLeft = b - 1
	Fn1723(m, ay)
	a = m.M
	b = m.StepsLeft
	gJ = m.G1
	if gJ == 1 {
		goto cq
	}
	goto co
cp:
	gL = 4
	*(*uint16)(unsafe.Add(a, uint32(ay)+16)) = uint16(gL)
	*(*int64)(unsafe.Add(a, uint32(ay))) = c3
	goto u
aa:
	gY = 4
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(gY)
	*(*int64)(unsafe.Add(a, uint32(f))) = 1
	goto b
ac:
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g0 != 0 {
		ac = cj
		ad = D
		ae = C
		X = f
		af = E
		ag = h
		ah = g
		ai = e
		al = A
		am = x
		goto c
	}
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	bt = base.B2i32(g1&144 == 0)
	goto ad
ae:
	dO = g2
	goto af
ag:
	g3 = m.G1
	if base.B2i32(g3 == 0)|base.B2i32(i == 3) != 0 {
		goto cr
	}
cs:
	hy = m.G1
	if hy == 0 {
		goto b
	}
	goto ah
cr:
	dP = 0
	g4 = m.G1
	if g4 == 2 {
		goto ct
	}
	az = f
	c4 = 0
cu:
	ha = m.G1
	if ha == 2 {
		goto cv
	}
	dR = dP
cw:
	hh = m.G1
	hi = m.G1
	if hi != 0 {
		goto cx
	}
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(az)+17)))
	dS = base.B2i32(hj&144 == 0)
cy:
	if dS != 0 {
		goto cz
	}
	dT = 1
cA:
	ck = 0
	hk = m.G1
	if base.B2i32(hk == ck)|base.B2i32(dR == ck) != 0 {
		goto cB
	}
	dU = ck
cC:
	if dU != 0 {
		goto cD
	}
cE:
	hm = m.G1
	if hm == 0 {
		goto cF
	}
v:
	hx = m.G1
	if hx == 1 {
		j = bt
		k = D
		l = C
		n = f
		o = E
		p = h
		q = d
		r = g
		s = e
		u = A
		v = x
		t = 3
		goto a
	}
	goto cs
ct:
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 - 12
	g8 = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(g8)))
	g9 = *(*int32)(unsafe.Add(a, uint32(dQ)))
	kZ = *(*int64)(unsafe.Add(a, uint32(dQ)+4))
	az = g9
	c4 = kZ
	goto cu
cG:
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = 0
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs + 4
	ht = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = az
	*(*int64)(unsafe.Add(a, uint32(dV)+4)) = c4
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw + 12
	goto v
cv:
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd - 4
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	dR = hg
	goto cw
cx:
	dS = dP
	goto cy
cz:
	dT = hh
	goto cA
cB:
	dU = dT
	goto cC
cD:
	m.StepsLeft = b - 1
	Fn1723(m, az)
	a = m.M
	b = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		goto cG
	}
	goto cE
cF:
	hn = 4
	*(*uint16)(unsafe.Add(a, uint32(az)+16)) = uint16(hn)
	*(*int64)(unsafe.Add(a, uint32(az))) = c4
	goto v
ai:
	hA = 4
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(hA)
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto b
ak:
	a3 = g + e
	aA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dX = c + 144
	fl = 0
	if aA == 0 {
		goto cH
	}
	bu = 2
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	a5 = base.B2i32(a4 == 43) | base.B2i32(a4 == 45)
	dY = a5 | bu
	if uint32(aA) <= uint32(dY) {
		goto l
	}
	dZ = a3 + a5
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(dZ))))
	if hC != 48 {
		goto l
	}
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(dZ)+1)))
	if hD|32 != 120 {
		goto l
	}
	bT = fl
	cl = dY
	db = float64(1)
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(a3+cl))))
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+uint32(_consts[28]))))
	if hE&8 == 0 {
		bv = bu
		goto i
	}
	if 1152921504606846976 <= uint64(bT) {
		goto cJ
	}
	c5 = base.I64_extend_i32_u((int32(uint32(base.I32_extend8_s(cm<<1))>>7)&9+cm)&15) | bT<<4
	dc = db
cK:
	d0 = cl + 1
	if uint32(d0) < uint32(aA) {
		bT = c5
		cl = d0
		db = dc
		goto cI
	}
	aj = c5
	df = dc
cL:
	if base.F64_gt(df, float64(1)) == 0 {
		goto cM
	}
cN:
	fp = base.F64_mul(df, base.F64_convert_i64_u(aj))
	if a4 != 45 {
		goto cO
	}
	fq = base.F64_neg(fp)
cP:
	*(*float64)(unsafe.Add(a, uint32(dX))) = fq
	co = 1
w:
	bw = aA
	N = a3
	a6 = co
	bx = dX
	goto al
cH:
	co = 2
	goto w
i:
	co = bv
	goto w
l:
	if uint32(aA) <= uint32(a5) {
		bv = bu
		goto i
	}
	d1 = aA - a5
	aT = fl
	cn = a3 + a5
	dd = float64(1)
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	if uint32((d2-58)&255) < 246 {
		bv = bu
		goto i
	}
	hF = base.B2i32(uint64(aT) < 1152921504606846976)
	if uint64(aT) < 1152921504606846976 {
		goto cR
	}
	de = base.F64_mul(dd, float64(10))
cS:
	if uint64(aT) < 1152921504606846976 {
		goto cT
	}
	c6 = aT
cU:
	d3 = 1
	d4 = d1 - d3
	if d4 != 0 {
		d1 = d4
		aT = c6
		cn = cn + d3
		dd = de
		goto cQ
	}
	aj = c6
	df = de
	goto cL
cJ:
	c5 = bT
	dc = base.F64_mul(db, float64(16))
	goto cK
cR:
	de = dd
	goto cS
cT:
	c6 = aT*10 + base.I64_extend_i32_u(d2)&255 - 48
	goto cU
x:
	if aj == int64(-9223372036854775807-1) {
		goto cV
	}
	fm = 0 - aj
cW:
	if a4 != 45 {
		goto cX
	}
	fn = fm
cY:
	*(*int64)(unsafe.Add(a, uint32(c+16))) = fn
	bv = 0
	goto i
cM:
	hG = base.B2i32(a4 != 45)
	if 0 <= aj {
		goto x
	}
	if hG|base.B2i32(aj != int64(-9223372036854775807-1)) == 0 {
		goto x
	}
	goto cN
cO:
	fq = fp
	goto cP
cV:
	fm = aj
	goto cW
cX:
	fn = aj
	goto cY
am:
	switch a6 {
	case 0:
	case 1:
		V = bw
		c8 = A
		goto at
	default:
		ac = bw
		ad = N
		ae = a6
		X = f
		af = bx
		ag = h
		ah = g
		ai = e
		al = A
		am = x
		goto c
	}
	k0 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	by = base.B2i32(hI&144 == 0)
	bg = k0
	goto an
ao:
	d5 = hJ
	goto ap
aq:
	hK = m.G1
	if base.B2i32(hK == 0)|base.B2i32(i == 4) != 0 {
		goto cZ
	}
c0:
	ig = m.G1
	if ig == 0 {
		goto b
	}
	goto ar
cZ:
	d6 = 0
	hL = m.G1
	if hL == 2 {
		goto c1
	}
	aB = f
	c7 = bg
c2:
	hR = m.G1
	if hR == 2 {
		goto c3
	}
	d8 = d6
c4:
	hY = m.G1
	hZ = m.G1
	if hZ != 0 {
		goto c5
	}
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+17)))
	d9 = base.B2i32(h0&144 == 0)
c6:
	if d9 != 0 {
		goto c7
	}
	ea = 1
c8:
	cp = 0
	h1 = m.G1
	if base.B2i32(h1 == cp)|base.B2i32(d8 == cp) != 0 {
		goto c9
	}
	eb = cp
da:
	if eb != 0 {
		goto db
	}
dc:
	h3 = m.G1
	if h3 == 0 {
		goto dd
	}
y:
	ie = m.G1
	if ie == 1 {
		j = by
		k = N
		l = a6
		n = f
		o = bx
		p = h
		q = d
		r = g
		s = e
		u = bg
		v = x
		t = 4
		goto a
	}
	goto c0
c1:
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO - 12
	hP = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(hP)))
	hQ = *(*int32)(unsafe.Add(a, uint32(d7)))
	k1 = *(*int64)(unsafe.Add(a, uint32(d7)+4))
	aB = hQ
	c7 = k1
	goto c2
de:
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = 0
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 + 4
	ia = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = aB
	*(*int64)(unsafe.Add(a, uint32(ec)+4)) = c7
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id + 12
	goto y
c3:
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU - 4
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	d8 = hX
	goto c4
c5:
	d9 = d6
	goto c6
c7:
	ea = hY
	goto c8
c9:
	eb = ea
	goto da
db:
	m.StepsLeft = b - 1
	Fn1723(m, aB)
	a = m.M
	b = m.StepsLeft
	h2 = m.G1
	if h2 == 1 {
		goto de
	}
	goto dc
dd:
	h4 = 4
	*(*uint16)(unsafe.Add(a, uint32(aB)+16)) = uint16(h4)
	*(*int64)(unsafe.Add(a, uint32(aB))) = c7
	goto y
as:
	ii = 4
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(ii)
	*(*int64)(unsafe.Add(a, uint32(f))) = bg
	goto b
au:
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	ee = base.B2i32(ed == 45) | base.B2i32(ed == 43) + N
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(ee))))
	bz = base.B2i32(ik != 48)
	ap = ee
	goto av
aw:
	if bz == 0 {
		goto df
	}
	eh = bz
dg:
	bA = eh
	aU = base.I64_extend_i32_s(V) + 1
	goto ax
df:
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+1)))
	eg = base.B2i32(ef|32 == 120)
	if ef|32 == 120 {
		el = V
		cs = eg
		aa = f
		c9 = c8
		goto aG
	}
	eh = eg
	goto dg
ay:
	m.StepsLeft = b - 1
	in = Fn1677(m, d, aU)
	a = m.M
	b = m.StepsLeft
	io = m.G1
	if io == 1 {
		j = V
		k = N
		l = bA
		n = f
		o = ap
		p = h
		q = d
		r = g
		s = e
		u = aU
		v = x
		t = 5
		goto a
	}
	W = in
	goto az
aA:
	if W == 0 {
		aJ = V
		aK = N
		aL = bA
		aM = W
		aN = ap
		aO = h
		aP = g
		aQ = e
		aV = aU
		aZ = x
		goto g
	}
	ei = 0
	ej = base.B2i32(V == ei)
	if ej == ei {
		goto dh
	}
di:
	iq = 0
	*(*uint8)(unsafe.Add(a, uint32(V+W))) = uint8(iq)
	m.StepsLeft = b - 1
	ir = Fn1912(m, W, c+144)
	a = m.M
	b = m.StepsLeft
	cq = ir
	cr = ej
	goto aB
dh:
	base.MemoryCopy(m, W, N, V)
	goto di
aC:
	m.StepsLeft = b - 1
	Fn1679(m, d, W)
	a = m.M
	b = m.StepsLeft
	it = m.G1
	if it == 1 {
		j = cq
		k = N
		l = cr
		n = W
		o = ap
		p = h
		q = d
		r = g
		s = e
		u = aU
		v = x
		t = 6
		goto a
	}
	goto aD
aE:
	iv = *(*int32)(unsafe.Add(a, uint32(H)))
	ek = iv
	goto aF
aH:
	k3 = *(*float64)(unsafe.Add(a, uint32(c)+144))
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+17)))
	bB = base.B2i32(ix&144 == 0)
	aW = k3
	goto aI
aJ:
	em = iy
	goto aK
aL:
	iz = m.G1
	if base.B2i32(iz == 0)|base.B2i32(i == 7) != 0 {
		goto dj
	}
dk:
	iB = m.G1
	if iB == 0 {
		goto o
	}
	goto aM
dj:
	m.StepsLeft = b - 1
	Fn1723(m, aa)
	a = m.M
	b = m.StepsLeft
	iA = m.G1
	if iA == 1 {
		j = bB
		k = N
		l = cs
		n = aa
		o = ap
		p = h
		q = d
		r = g
		s = e
		u = c9
		v = aW
		t = 7
		goto a
	}
	goto dk
aN:
	iD = 1
	*(*uint16)(unsafe.Add(a, uint32(aa)+16)) = uint16(iD)
	goto o
aO:
	if base.F64_ne(aW, aW) != 0 {
		goto b
	}
	iF = 8
	*(*uint16)(unsafe.Add(a, uint32(aa)+16)) = uint16(iF)
	*(*float64)(unsafe.Add(a, uint32(aa))) = aW
	goto b
aQ:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a7 == 0 {
		ac = ct
		ad = a7
		ae = aC
		X = cu
		af = O
		ag = h
		ah = g
		ai = e
		al = bU
		am = T
		goto c
	}
	bC = g + e
	eo = base.B2i32(bC == 0)
	if bC == 0 {
		aJ = eo
		aK = a7
		aL = aC
		aM = bC
		aN = O
		aO = h
		aP = g
		aQ = e
		aV = bU
		aZ = T
		goto g
	}
	cv = eo
	aq = a7
	P = bC
	S = base.I64_extend_i32_s(a7) + 1
	goto aR
aS:
	m.StepsLeft = b - 1
	iI = Fn1677(m, d, S)
	a = m.M
	b = m.StepsLeft
	iJ = m.G1
	if iJ == 1 {
		j = cv
		k = aq
		l = aC
		n = P
		o = O
		p = h
		q = d
		r = g
		s = e
		u = S
		v = T
		t = 8
		goto a
	}
	w = iI
	goto aT
aU:
	if w == 0 {
		aJ = w
		aK = aq
		aL = aC
		aM = P
		aN = O
		aO = h
		aP = g
		aQ = e
		aV = S
		aZ = T
		goto g
	}
	if aq != 0 {
		goto dl
	}
dm:
	ep = 0
	*(*uint8)(unsafe.Add(a, uint32(w+aq))) = uint8(ep)
	m.StepsLeft = b - 1
	iL = Fn1912(m, w, c+16)
	a = m.M
	b = m.StepsLeft
	ab = iL
	bD = base.B2i32(d == ep)
	goto aV
dl:
	base.MemoryCopy(m, w, P, aq)
	goto dm
aW:
	if bD != 0 {
		cw = bD
		goto p
	}
	iN = *(*int32)(unsafe.Add(a, uint32(d)+380))
	if uint32(iN) <= uint32(w) {
		goto dn
	}
	iO = *(*int32)(unsafe.Add(a, uint32(d)+372))
	if uint32(iO) <= uint32(w) {
		goto do
	}
	iP = *(*int32)(unsafe.Add(a, uint32(d)+376))
	if !(uint32(w) < uint32(iP)) {
		er = *(*int32)(unsafe.Add(a, uint32(d)+360))
		*(*int32)(unsafe.Add(a, uint32(w))) = er
		*(*int32)(unsafe.Add(a, uint32(d)+360)) = w
		aD = er
		bI = P
		goto j
	}
dn:
	es = *(*int32)(unsafe.Add(a, uint32(d)+552))
	et = base.B2i32(es == 0)
	if es == 0 {
		cw = et
		goto p
	}
	bE = et
	goto aX
do:
	eq = *(*int32)(unsafe.Add(a, uint32(d)+368))
	*(*int32)(unsafe.Add(a, uint32(w))) = eq
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = w
	aD = eq
	bI = P
	goto j
aY:
	m.StepsLeft = b - 1
	Fn1656(m, d, w)
	a = m.M
	b = m.StepsLeft
	iR = m.G1
	if iR == 1 {
		j = w
		k = ab
		l = bE
		n = P
		o = O
		p = h
		q = d
		r = g
		s = e
		u = S
		v = T
		t = 9
		goto a
	}
	goto aZ
a0:
	iU = *(*int32)(unsafe.Add(a, _consts[29]))
	bF = base.B2i32(iU == 0)
	goto a1
a2:
	if bF != 0 {
		ew = bF
		cy = P
		goto a8
	}
	iW = *(*int32)(unsafe.Add(a, _consts[30]))
	bG = iW
	goto a3
a4:
	m.StepsLeft = b - 1
	iY = m.T0[bG].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	b = m.StepsLeft
	iZ = m.G1
	if iZ == 1 {
		j = w
		k = ab
		l = bG
		n = P
		o = O
		p = h
		q = d
		r = g
		s = e
		u = S
		v = T
		t = 10
		goto a
	}
	cx = iY
	goto a5
a6:
	i1 = 18705640
	i2 = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = i2 - cx
	i3 = 18705676
	i4 = *(*int32)(unsafe.Add(a, _consts[32]))
	eu = i4 - 1
	*(*int32)(unsafe.Add(a, _consts[32])) = eu
	ev = eu
	goto a7
a9:
	i6 = *(*int32)(unsafe.Add(a, _consts[33]))
	bH = i6
	goto ba
bb:
	m.StepsLeft = b - 1
	m.T0[bH].(func(*base.Module, int32))(m, w)
	a = m.M
	b = m.StepsLeft
	i8 = m.G1
	if i8 == 1 {
		j = w
		k = ab
		l = bH
		n = cy
		o = O
		p = h
		q = d
		r = g
		s = e
		u = S
		v = T
		t = 11
		goto a
	}
	goto bc
bd:
	cz = *(*int32)(unsafe.Add(a, uint32(H)))
	if ab <= 0 {
		ac = w
		ad = ab
		ae = aD
		X = cz
		af = O
		ag = h
		ah = g
		ai = e
		al = S
		am = T
		goto c
	}
	k4 = *(*float64)(unsafe.Add(a, uint32(c)+16))
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(cz)+17)))
	bJ = base.B2i32(ja&144 == 0)
	ar = cz
	aX = k4
	goto be
bf:
	ex = jb
	goto bg
bh:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(i == 12) != 0 {
		goto dp
	}
dq:
	je = m.G1
	if je == 0 {
		goto q
	}
	goto bi
dp:
	m.StepsLeft = b - 1
	Fn1723(m, ar)
	a = m.M
	b = m.StepsLeft
	jd = m.G1
	if jd == 1 {
		j = bJ
		k = ab
		l = aD
		n = ar
		o = O
		p = h
		q = d
		r = g
		s = e
		u = S
		v = aX
		t = 12
		goto a
	}
	goto dq
bj:
	jg = 1
	*(*uint16)(unsafe.Add(a, uint32(ar)+16)) = uint16(jg)
	goto q
bk:
	if base.F64_ne(aX, aX) != 0 {
		goto b
	}
	ji = 8
	*(*uint16)(unsafe.Add(a, uint32(ar)+16)) = uint16(ji)
	*(*float64)(unsafe.Add(a, uint32(ar))) = aX
	goto b
bm:
	jk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bK = g + e
	bL = jk
	goto bn
bo:
	eA = 1
	m.StepsLeft = b - 1
	Fn1793(m, H, bK, bL, eA, -1)
	a = m.M
	b = m.StepsLeft
	jm = m.G1
	if jm == eA {
		j = bK
		k = bL
		l = cA
		n = cB
		o = cC
		p = h
		q = d
		r = g
		s = e
		u = da
		v = dg
		t = 13
		goto a
	}
	goto bp
br:
	eD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aF = base.B2i32(d == 0)
	R = eD
	ak = base.I64_extend_i32_u(eD) + 1
	goto bs
bt:
	eE = jp
	goto bu
bv:
	jq = m.G1
	if base.B2i32(jq == 0)|base.B2i32(i == 14) != 0 {
		goto dr
	}
	cD = bM
ds:
	jt = m.G1
	if jt == 0 {
		K = cD
		goto bz
	}
	cE = cD
	goto bw
dr:
	m.StepsLeft = b - 1
	jr = Fn1677(m, d, ak)
	a = m.M
	b = m.StepsLeft
	js = m.G1
	if js == 1 {
		j = aF
		k = a8
		l = bM
		n = R
		o = aE
		p = h
		q = d
		r = g
		s = e
		u = ak
		v = aY
		t = 14
		goto a
	}
	cD = jr
	goto ds
bx:
	m.StepsLeft = b - 1
	jv = Fn1662(m, ak)
	a = m.M
	b = m.StepsLeft
	jw = m.G1
	if jw == 1 {
		j = aF
		k = a8
		l = cE
		n = R
		o = aE
		p = h
		q = d
		r = g
		s = e
		u = ak
		v = aY
		t = 15
		goto a
	}
	eF = jv
	goto by
bA:
	if K == 0 {
		aJ = aF
		aK = a8
		aL = K
		aM = R
		aN = aE
		aO = h
		aP = g
		aQ = e
		aV = ak
		aZ = aY
		goto g
	}
	eG = 0
	if R != 0 {
		goto dt
	}
	cO = eG
	eT = aE
	eU = h
	eV = g
	eW = e
du:
	eX = cO + K
	jE = 0
	*(*uint8)(unsafe.Add(a, uint32(eX))) = uint8(jE)
	bO = cO
	cP = eX
	cQ = eT
	cR = eU
	cS = eV
	cT = eW
	goto bB
dt:
	eH = g + e
	F = eG
	aG = 0
	eI = h
	aH = e
dv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = aG + eH
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(cF))))
	if cG == 92 {
		goto dw
	}
	*(*uint8)(unsafe.Add(a, uint32(F+K))) = uint8(cG)
	cL = F + 1
	eQ = aG
	eR = cG
	cM = eI
	cN = aH
dx:
	eS = eQ + 1
	if uint32(eS) < uint32(R) {
		F = cL
		aG = eS
		eI = cM
		aH = cN
		goto dv
	}
	cO = cL
	eT = eR
	eU = cM
	eV = eH
	eW = cN
	goto du
dw:
	m.StepsLeft = b - 1
	cH = Fn2198(m, cF, R-aG, c+16)
	a = m.M
	b = m.StepsLeft
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if z == 0 {
		goto dy
	}
	if 127 < uint32(z) {
		goto dz
	}
m:
	*(*uint8)(unsafe.Add(a, uint32(F+K))) = uint8(z)
	as = F + 1
	at = aH
d:
	cL = as
	eQ = aG + cH - 1
	eR = z
	cM = cH
	cN = at
	goto dx
dz:
	if uint32(z) <= 2047 {
		goto dA
	}
	if uint32(z) <= 65535 {
		goto dB
	}
	if z == 629145 {
		as = F
		at = aH
		goto d
	}
	bN = F + K
	cJ = 63
	cK = 128
	jB = z&cJ | cK
	*(*uint8)(unsafe.Add(a, uint32(bN+3))) = uint8(jB)
	jC = int32(uint32(z)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(bN))) = uint8(jC)
	eP = int32(uint32(z)>>6)&cJ | cK
	*(*uint8)(unsafe.Add(a, uint32(bN+2))) = uint8(eP)
	jD = int32(uint32(z)>>12)&cJ | cK
	*(*uint8)(unsafe.Add(a, uint32(bN+1))) = uint8(jD)
	as = F + 4
	at = eP
	goto d
dy:
	if aG+cH != R {
		goto m
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(cF+1))))
	switch eJ - 10 {
	case 0, 3:
		as = F
		at = aH
		goto d
	case 1, 2:
		goto m
	default:
	}
	if eJ != 226 {
		goto m
	}
	as = F
	at = aH
	goto d
dA:
	eK = F + K
	eL = z&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(eK+1))) = uint8(eL)
	jy = int32(uint32(z)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(eK))) = uint8(jy)
	as = F + 2
	at = eL
	goto d
dB:
	cI = F + K
	eM = 63
	eN = 128
	eO = z&eM | eN
	*(*uint8)(unsafe.Add(a, uint32(cI+2))) = uint8(eO)
	jz = int32(uint32(z)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(cI))) = uint8(jz)
	jA = int32(uint32(z)>>6)&eM | eN
	*(*uint8)(unsafe.Add(a, uint32(cI+1))) = uint8(jA)
	as = F + 3
	at = eO
	goto d
bC:
	eY = 1
	m.StepsLeft = b - 1
	Fn1793(m, H, K, bO, eY, 1140)
	a = m.M
	b = m.StepsLeft
	jG = m.G1
	if jG == eY {
		j = bO
		k = cP
		l = K
		n = R
		o = cQ
		p = cR
		q = d
		r = cS
		s = cT
		u = ak
		v = aY
		t = 16
		goto a
	}
	goto bD
bF:
	switch aI {
	case 0:
		goto dC
	default:
		cW = cU
		goto r
	case 2:
	}
dD:
	jL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bP = au + jL
	goto bG
dC:
	jJ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(jJ)+8)))
	jK = base.B2i32(eZ&16 == 0)
	if eZ&16 == 0 {
		cW = jK
		goto r
	}
	goto dD
bH:
	m.StepsLeft = b - 1
	Fn1793(m, H, av, bP, 0, -1)
	a = m.M
	b = m.StepsLeft
	jN = m.G1
	if jN == 1 {
		j = bP
		k = cV
		l = aI
		n = a9
		o = ba
		p = bb
		q = d
		r = au
		s = av
		u = bh
		v = bi
		t = 17
		goto a
	}
	goto bI
bJ:
	jQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = aw
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = aw
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = aw
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = aw
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = aw
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = jQ + au
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = av
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = H
	jR = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+40)) = uint16(jR)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aw
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 100
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 42
	bQ = c + 144
	bc = c + 16
	goto bK
bL:
	m.StepsLeft = b - 1
	jT = Fn2208(m, bQ, 0, bc)
	a = m.M
	b = m.StepsLeft
	jU = m.G1
	if jU == 1 {
		j = bQ
		k = bc
		l = aI
		n = a9
		o = ba
		p = bb
		q = d
		r = au
		s = av
		u = bh
		v = bi
		t = 18
		goto a
	}
	e0 = jT
	goto bM
bN:
	bR = e0
	goto bO
bP:
	e1 = 0
	m.StepsLeft = b - 1
	Fn2209(m, bR, e1, e1)
	a = m.M
	b = m.StepsLeft
	jX = m.G1
	if jX == 1 {
		j = bR
		k = bc
		l = aI
		n = a9
		o = ba
		p = bb
		q = d
		r = au
		s = av
		u = bh
		v = bi
		t = 19
		goto a
	}
	goto bQ
bR:
	e2 = 0
	j0 = m.G1
	if j0 == 2 {
		goto dE
	}
	aR = H
	cX = e2
dF:
	j7 = m.G1
	if j7 == 2 {
		goto dG
	}
	cY = e2
dH:
	ke = m.G1
	kf = m.G1
	if kf != 0 {
		goto dI
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aR)))
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(e4)+17)))
	bd = e4
	e5 = base.B2i32(kg&144 == 0)
dJ:
	if e5 != 0 {
		goto dK
	}
	e6 = 1
dL:
	if e6 != 0 {
		goto dM
	}
dN:
	kl = m.G1
	if kl == 0 {
		goto dO
	}
dP:
	cZ = bd
dQ:
	kn = m.G1
	if kn == 0 {
		goto dR
	}
	Q = aR
	c0 = cZ
dS:
	kp = m.G1
	if kp == 0 {
		goto dT
	}
	c1 = c0
dU:
	ku = m.G1
	if base.B2i32(ku == 0)|base.B2i32(cY == 1) != 0 {
		goto dV
	}
dW:
	kw = m.G1
	if kw == 0 {
		goto dX
	}
e:
	kH = m.G1
	if kH == 1 {
		j = aJ
		k = aK
		l = aL
		n = aM
		o = aN
		p = aO
		q = d
		r = aP
		s = aQ
		u = aV
		v = aZ
		t = 20
		goto a
	}
	goto bS
dE:
	j1 = m.G2
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = j3 - 8
	j4 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(j4)))
	j5 = *(*int32)(unsafe.Add(a, uint32(e3)))
	j6 = *(*int32)(unsafe.Add(a, uint32(e3)+4))
	aR = j5
	cX = j6
	goto dF
z:
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = fh
	kA = m.G2
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = kC + 4
	kD = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = ff
	*(*int32)(unsafe.Add(a, uint32(fi)+4)) = fg
	kE = m.G2
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = kG + 8
	goto e
dG:
	j8 = m.G2
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = ka - 4
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	cY = kd
	goto dH
dI:
	bd = cX
	e5 = cX
	goto dJ
dK:
	e6 = ke
	goto dL
dM:
	kh = m.G1
	e7 = 0
	if base.B2i32(kh == e7)|base.B2i32(cY == e7) != 0 {
		goto dY
	}
dZ:
	kj = m.G1
	if kj == 0 {
		goto d0
	}
	goto dN
dY:
	m.StepsLeft = b - 1
	Fn1723(m, bd)
	a = m.M
	b = m.StepsLeft
	ki = m.G1
	if ki == 1 {
		ff = aR
		fg = bd
		fh = 0
		goto z
	}
	goto dZ
d0:
	kk = *(*int32)(unsafe.Add(a, uint32(aR)))
	cZ = kk
	goto dQ
dO:
	km = 1
	*(*uint16)(unsafe.Add(a, uint32(bd)+16)) = uint16(km)
	goto dP
dR:
	*(*int32)(unsafe.Add(a, uint32(aR)+20)) = 7
	e8 = *(*int32)(unsafe.Add(a, uint32(cZ)+20))
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(e8)+83)))
	Q = e8
	c0 = ko
	goto dS
dT:
	if c0 != 0 {
		goto e
	}
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+84)))
	if kq != 0 {
		goto e
	}
	kr = 1
	*(*uint8)(unsafe.Add(a, uint32(Q)+83)) = uint8(kr)
	ks = *(*int32)(unsafe.Add(a, uint32(Q)+220))
	if 0 < ks {
		goto d1
	}
d2:
	e9 = 0
	*(*uint16)(unsafe.Add(a, uint32(Q)+332)) = uint16(e9)
	kt = *(*int32)(unsafe.Add(a, uint32(Q)+328))
	*(*int32)(unsafe.Add(a, uint32(Q)+328)) = kt + 1
	fa = *(*int32)(unsafe.Add(a, uint32(Q)+288))
	if fa == e9 {
		goto e
	}
	c1 = fa
	goto dU
d1:
	*(*int32)(unsafe.Add(a, uint32(Q)+320)) = 1
	goto d2
dV:
	m.StepsLeft = b - 1
	Fn1718(m, c1, 16779097, 0)
	a = m.M
	b = m.StepsLeft
	fb = 1
	kv = m.G1
	if kv == fb {
		ff = Q
		fg = c1
		fh = fb
		goto z
	}
	goto dW
dX:
	fc = *(*int32)(unsafe.Add(a, uint32(Q)+288))
	*(*int32)(unsafe.Add(a, uint32(fc)+12)) = 7
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+164))
	if fd == 0 {
		goto e
	}
	be = fd
d3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = 7
	kx = *(*int32)(unsafe.Add(a, uint32(be)+40))
	*(*int32)(unsafe.Add(a, uint32(be)+40)) = kx + 1
	fe = *(*int32)(unsafe.Add(a, uint32(be)+164))
	if fe != 0 {
		be = fe
		goto d3
	}
	goto e
bT:
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = 1
	goto bU
bV:
	fj = 1
	m.StepsLeft = b - 1
	kL = Fn1722(m, X, 16922704, -1, fj, -1)
	a = m.M
	b = m.StepsLeft
	kM = m.G1
	if kM == fj {
		j = ac
		k = ad
		l = ae
		n = X
		o = af
		p = ag
		q = d
		r = ah
		s = ai
		u = al
		v = am
		t = 21
		goto a
	}
	goto b
bW:
	m.G0 = c + 208
	goto bX
}
func Fn2347(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	fP = Fn1875(m, e, aV)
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
	if fS != 1155 {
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
	f4 = Fn2347(m, e, g, a3, O, U)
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
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 1230
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 1153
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
	gB = Fn1837(m, bV, ae)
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
	hm = Fn1677(m, ai, 52)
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
	hK = Fn1677(m, be, 72)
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
	Fn1657(m, be, au)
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
	iw = Fn1678(m, z, n, cK)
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
	Fn1857(m, z, n)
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
	Fn1657(m, z, ay)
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
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 1214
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
	i2 = Fn1837(m, bu, a8)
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
	Fn1857(m, ai, cw)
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
	jr = Fn2304(m, by, o, eL, eL)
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
	Fn2342(m, jz, eM, eN)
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
	Fn2342(m, jx, eM, eN)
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
	jD = Fn2513(m, bA, A)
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
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = 1214
	jO = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+56)) = uint16(jO)
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = e
	bD = f + 36
	aL = aK
	goto aG
aH:
	m.StepsLeft = b - 1
	jQ = Fn1837(m, bD, p)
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
	jY = Fn2261(m, e, bE, p)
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
	Fn1657(m, cJ, p)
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
func Fn2456(m *base.Module, l0 int32, l1 int32) int32 {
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
	aP = 16905407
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
	fd = Fn1733(m, aR, aP, af)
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
	fj = Fn2282(m, bE, 192, aS, bF, 0, bD, -7)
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
	fD = Fn1851(m, c, 10, ah, ag, 0)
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
	fP = Fn1851(m, c, 75, cE, ak, cE)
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
	fZ = Fn1851(m, c, 15, bJ, bJ, bJ)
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
	cW = 16986816
cj:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = cW
	a2 = g + 16
	goto ad
ci:
	cW = 17012021
	goto cj
ae:
	a3 = 0
	f7 = m.G1
	if f7 == 2 {
		goto ck
	}
	I = e
	bM = 1
	a4 = 16905386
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
	gx = Fn1733(m, a6, a4, ar)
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
	gD = Fn2282(m, bR, 192, a7, bS, 0, bQ, -7)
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
	g2 = Fn1851(m, c, 76, 0, z, K)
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
	hb = Fn1851(m, c, 72, dn, z, dn)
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
	hl = Fn1677(m, L, 52)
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
	hr = Fn2304(m, L, C, dy, dy)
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
	hu = Fn2224(m, e, 53, be, u)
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
	hx = Fn2326(m, e, 1202, C)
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
	hD = Fn1677(m, az, 52)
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
	hI = Fn1677(m, bf, 52)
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
	hT = Fn1677(m, U, 52)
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
	Fn1718(m, e, 16968314, g)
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
	Fn1657(m, bl, bk)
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
	id = Fn2233(m, e, f, bn)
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
	dT = 18706056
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
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = 1216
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
	iu = Fn1837(m, bt, aF)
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
	iB = Fn1851(m, c, 184, N, d4, d4)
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
	iL = Fn1851(m, c, 68, bw, bv, ec)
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
func Fn5518(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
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
	eq = Fn5386(m, x, aC, aD, 59, cr, aE)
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
	ew = Fn5386(m, x, aF, aG, 82, bD, J)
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
	eD = Fn5386(m, x, aI, aH, 59, cv, aJ)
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
	eJ = Fn5386(m, x, aK, aL, 15, cx, aM)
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
	eQ = Fn5383(m, x, aN, aO, 9, cB, cB)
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
	eW = Fn5386(m, x, U, aP, 59, cD, V)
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
	e2 = Fn5386(m, x, aR, aQ, 23, cE, ai)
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
	e9 = Fn5386(m, x, aT, aV, 23, cJ, aU)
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
	fh = Fn5383(m, x, aW, aY, 18, cU, cU)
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
	fm = *(*int32)(unsafe.Add(a, _consts[34]))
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
	fp = Fn7908(m, 16796932, 11)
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
	*(*int32)(unsafe.Add(a, _consts[34])) = bP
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
	fu = Fn7914(m, X)
	a = m.M
	b = m.StepsLeft
	cY = fu
	goto bj
ag:
	cZ = 1
	m.StepsLeft = b - 1
	fw = Fn5386(m, x, a1, am, 7, cZ, a0)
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
	fC = Fn5424(m, x, a2, a3, 157, 3, c2, c3, c2)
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
	fJ = Fn5386(m, x, a6, a5, 60, c6, a7)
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
	ba = 16796908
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
	de = 17012021
	if R == 0 {
		bc = de
		goto c
	}
	bW = de
	goto bx
by:
	m.StepsLeft = b - 1
	Fn3986(m, 16908116, 755, 16820121, 16950392)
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
	ge = Fn7498(m, bd)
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
	gi = Fn7482(m, 18732848, be, bY)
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
	Fn5521(m, x, d, c, bf, bg)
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
	gD = Fn5386(m, x, bh, bj, dm, dn, bi)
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
	gI = *(*int32)(unsafe.Add(a, _consts[35]))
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
	gM = Fn7908(m, 16796932, 11)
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
	*(*int32)(unsafe.Add(a, _consts[35])) = b4
	goto bN
aL:
	b5 = 1
	ds = 0
	m.StepsLeft = b - 1
	gQ = Fn5424(m, x, at, P, bm, b5, ds, b5, ds)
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
	gW = Fn5386(m, x, bp, bo, 60, dw, bq)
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
	g3 = Fn5383(m, x, br, bs, 18, dF, dF)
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
	g8 = Fn5386(m, x, bt, bv, 66, dJ, bu)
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
	he = Fn5386(m, x, bw, ch, 15, dL, e)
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
func Fn5585(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, dw, dx, dy, dz, dA, r, dB, dC, dD, dE, dF, dG, dH, dI, dJ int32
	var dK, dL, dM, dN, dO, dP, dQ, dR, dS, o, d, X, A, s, R, I int32
	var av, t, Y, S, ca, cb, cc, cd, ce, cf, cg, dT, dU, dV, dW, dX int32
	var dY, dZ, e, d0, d1, aw, D, ch, w, ax, Z, B, ci, d2, a8, a9 int32
	var d3, cj, ay, aa, ba, bb, ck, cl, bc, d4, cm, bd, az, be, d5, bf int32
	var cn, d6, bg, aA, d7, co, aB, bh, aC, aD, d8, aE, bi, cp, d9, cq int32
	var cr, ab, ac, ad, ea, bj, aF, aG, p, q, c, bk, eb, cs, ct, cu int32
	var aH, E, T, ec, cv, cw, ed, ee, ae, ef, bl, cx, aI, u, eg, bm int32
	var eh, ei, af, ej, cy, cz, ek, aJ, el, cA, em, en, ag, eo, bn, aK int32
	var bo, ep, cB, eq, er, ah, es, cC, bp, et, cD, bq, br, eu, cE, ev int32
	var ew, U, ex, bs, aL, ai, ey, cF, ez, eA, J, eB, cG, aM, eC, cH int32
	var eD, eE, bt, eF, bu, bv, cI, bw, eG, aN, eH, cJ, eI, eJ, cK, eK int32
	var cL, cM, K, cN, bx, eL, cO, by, cP, cQ, bz, eM, cR, L, bA, x int32
	var eN, cS, eO, eP, aj, eQ, bB, cT, eR, bC, ak, aO, eS, cU, eT, eU int32
	var eV, bD, eW, al, eX, eY, bE, aP, bF, eZ, cV, e0, e1, V, e2, bG int32
	var bH, cW, bI, z, bJ, e3, cX, cY, e4, e5, N, e6, bK, aQ, aR, e7 int32
	var aS, e8, cZ, e9, fa, am, fb, bL, c0, c1, c2, c3, an, ao, fc, fd int32
	var ap, c4, fe, c5, ff, fg, fh, fi, fj, bM, fk, fl, fm, aT, O, c6 int32
	var fn, fo, fp, fq, fr, fs, ft, aU, fu, fv, bN, y, fw, c7, bO, fx int32
	var c8, fy, fz, aV, fA, fB, fC, aW, fD, fE, c9, fF, bP, fG, aX, bQ int32
	var fH, fI, fJ, da, fK, bR, bS, bT, fL, fM, fN, fO, fP, fQ, bU, fR int32
	var fS, fT, db, fU, aY, fV, aZ, fW, fX, F, G, fY, a0, fZ, dc, dd int32
	var f0, f1, aq, f2, bV, bW, de, f3, df, f4, a1, ar, H, a2, f5, dg int32
	var f6, f7, f8, bX, f9, a3, ga, bY, dh, gb, gc, P, gd, bZ, a4, a5 int32
	var ge, di, a6, gf, dj, gg, gh, as, gi, b0, b1, dk, dl, dm, dn, b2 int32
	var b3, b4, b5, gj, do, gk, gl, W, gm, b6, b7, a7, Q, b8, gn, dp int32
	var gp, gq, at, gr, b9, dq, gs, dr, gt, gu, au, gv, ds, dt, du, dv int32
	var gw, f, g, h, i, j, k, l, n, gx, gy, gz, gA, gB, gC, v int32
	var gD, gE, gF int32
	_ = d8
	C = 0
	dw = m.G1
	if dw == 2 {
		goto g
	}
	o = l0
	d = l1
	X = l2
	A = l3
	s = l4
	R = l5
	I = l6
	av = l7
	t = l8
	Y = l9
	S = l10
	ca = C
	cb = C
	cc = C
	cd = C
	ce = C
	cf = C
	cg = C
h:
	dT = m.G1
	if dT == 2 {
		goto i
	}
	e = C
j:
	d0 = m.G1
	if d0 == 0 {
		goto k
	}
	bj = ca
	aF = cb
	aG = cc
	p = cd
	q = ce
	c = cf
	bk = cg
l:
	eb = m.G1
	if eb == 0 {
		goto m
	}
	aH = bj
	E = aG
	T = bk
n:
	ec = m.G1
	cv = 0
	if base.B2i32(ec == cv)|base.B2i32(e == cv) != 0 {
		goto o
	}
	ae = aH
p:
	ef = m.G1
	if ef == 0 {
		goto q
	}
	aI = ae
	u = aF
r:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(e == 1) != 0 {
		goto s
	}
	af = aI
t:
	ej = m.G1
	if ej == 0 {
		goto u
	}
	aJ = af
v:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(e == 2) != 0 {
		goto w
	}
	ag = aJ
x:
	eo = m.G1
	if eo == 0 {
		goto y
	}
	aK = ag
	bo = T
z:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(e == 3) != 0 {
		goto A
	}
	ah = aK
B:
	es = m.G1
	if es == 0 {
		goto C
	}
	bq = ah
	br = bo
D:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(e == 4) != 0 {
		goto E
	}
	U = bq
F:
	ex = m.G1
	if ex == 0 {
		goto G
	}
	aL = E
	ai = br
H:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(e == 5) != 0 {
		goto I
	}
	J = U
J:
	eB = m.G1
	if eB == 0 {
		goto K
	}
	aM = aL
L:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(e == 6) != 0 {
		goto M
	}
	bt = u
N:
	eF = m.G1
	if eF == 0 {
		cM = J
		K = bt
		cN = ai
		bx = I
		goto O
	}
	bu = J
	bv = bt
	cI = aM
	bw = ai
P:
	eG = m.G1
	if eG == 0 {
		goto Q
	}
	aN = cI
R:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(e == 7) != 0 {
		goto S
	}
	cK = bv
T:
	eK = m.G1
	if eK != 0 {
		goto U
	}
	cL = s
V:
	cM = bu
	K = cK
	cN = bw
	bx = cL
O:
	eL = m.G1
	if eL == 0 {
		goto W
	}
	L = cM
	bA = bx
	x = cN
X:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(e == 8) != 0 {
		goto Y
	}
	aj = K
Z:
	eQ = m.G1
	if eQ == 0 {
		goto aa
	}
	bC = s
	ak = aj
	aO = bA
ab:
	eS = m.G1
	if ak != 0 {
		goto ac
	}
	cU = 1
ad:
	if cU != 0 {
		goto ae
	}
	al = ak
af:
	eX = m.G1
	if eX == 0 {
		goto ag
	}
	aP = bC
	bF = al
ah:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(e == 10) != 0 {
		goto ai
	}
	V = L
aj:
	e2 = m.G1
	if e2 == 0 {
		goto ak
	}
	bI = aP
	z = bF
	bJ = aO
al:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(e == 11) != 0 {
		goto am
	}
	N = V
an:
	e6 = m.G1
	if e6 == 0 {
		goto ao
	}
	aQ = bI
	aR = bJ
ap:
	e7 = m.G1
	if e7 == 0 {
		goto aq
	}
	aS = aQ
ar:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(e == 12) != 0 {
		goto as
	}
	am = N
at:
	fb = m.G1
	if fb == 0 {
		goto au
	}
	c1 = aS
	c2 = aR
av:
	c3 = c1
	an = am
	ao = c2
aw:
	fc = m.G1
	fd = m.G1
	if fd != 0 {
		goto ax
	}
	ap = base.B2i32(t == 0)
ay:
	if ap != 0 {
		goto az
	}
	c4 = 1
aA:
	if c4 != 0 {
		goto aB
	}
	F = ap
	G = t
aC:
	fY = m.G1
	if fY == 0 {
		goto aD
	}
	a0 = d
aE:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(e == 15) != 0 {
		goto aF
	}
	aq = an
aG:
	f2 = m.G1
	if f2 == 0 {
		goto aH
	}
	a1 = a0
	ar = aq
	H = z
	a2 = ao
aI:
	f5 = m.G1
	if ar != 0 {
		goto aJ
	}
	dg = 1
aK:
	if dg != 0 {
		goto aL
	}
	a3 = ar
aM:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(e == 17) != 0 {
		goto aN
	}
	P = a3
aO:
	gd = m.G1
	if gd == 0 {
		goto aP
	}
	a4 = a1
	a5 = a2
aQ:
	ge = m.G1
	if ge == 0 {
		goto aR
	}
	a6 = a4
aS:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(e == 18) != 0 {
		goto aT
	}
	as = H
aU:
	gi = m.G1
	if gi == 0 {
		goto aV
	}
	dl = a6
	dm = P
	dn = a5
aW:
	b2 = dl
	b3 = dm
	b4 = as
	b5 = dn
aX:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(e == 19) != 0 {
		goto aY
	}
	W = b3
aZ:
	gm = m.G1
	if gm == 0 {
		goto a0
	}
	a7 = b2
	Q = b4
	b8 = b5
a1:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(e == 20) != 0 {
		goto a2
	}
	at = W
a3:
	gr = m.G1
	if gr == 0 {
		goto a4
	}
	dq = b8
a5:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(e == 21) != 0 {
		goto a6
	}
	au = p
a7:
	gv = m.G1
	if gv == 0 {
		goto a8
	}
a9:
	m.StepsLeft = b
	return
g:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 72
	dA = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = *(*int32)(unsafe.Add(a, uint32(r)))
	dC = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dE = *(*int32)(unsafe.Add(a, uint32(r)+16))
	dF = *(*int32)(unsafe.Add(a, uint32(r)+20))
	dG = *(*int32)(unsafe.Add(a, uint32(r)+24))
	dH = *(*int32)(unsafe.Add(a, uint32(r)+28))
	dI = *(*int32)(unsafe.Add(a, uint32(r)+32))
	dJ = *(*int32)(unsafe.Add(a, uint32(r)+36))
	dK = *(*int32)(unsafe.Add(a, uint32(r)+40))
	dL = *(*int32)(unsafe.Add(a, uint32(r)+44))
	dM = *(*int32)(unsafe.Add(a, uint32(r)+48))
	dN = *(*int32)(unsafe.Add(a, uint32(r)+52))
	dO = *(*int32)(unsafe.Add(a, uint32(r)+56))
	dP = *(*int32)(unsafe.Add(a, uint32(r)+60))
	dQ = *(*int32)(unsafe.Add(a, uint32(r)+64))
	dR = *(*int32)(unsafe.Add(a, uint32(r)+68))
	dS = *(*int32)(unsafe.Add(a, uint32(r)+4))
	o = dB
	d = dS
	X = dC
	A = dD
	s = dE
	R = dF
	I = dG
	av = dH
	t = dI
	Y = dJ
	S = dK
	ca = dL
	cb = dM
	cc = dN
	cd = dO
	ce = dP
	cf = dQ
	cg = dR
	goto h
a:
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = n
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 4
	gC = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(v))) = o
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = av
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(v)+36)) = Y
	*(*int32)(unsafe.Add(a, uint32(v)+40)) = S
	*(*int32)(unsafe.Add(a, uint32(v)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+52)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+56)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+60)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(v)+68)) = l
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + 72
	m.StepsLeft = b
	return
i:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 4
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	e = dZ
	goto j
k:
	d1 = m.G0
	aw = d1 - 208
	m.G0 = aw
	D = *(*int32)(unsafe.Add(a, uint32(d - -64)))
	ch = 8
	w = *(*int32)(unsafe.Add(a, uint32(X+ch)))
	ax = *(*int32)(unsafe.Add(a, uint32(d+60)))
	Z = *(*int32)(unsafe.Add(a, uint32(ax+ch)))
	B = *(*int32)(unsafe.Add(a, uint32(d+112)))
	ci = Z + B<<2
	d2 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if uint32(d2) <= uint32(w) {
		goto ba
	}
	cm = B - 8
	if uint32(B) < uint32(cm) {
		goto bb
	}
	bd = cm
bc:
	az = B
	be = ci - 4
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d5 = base.B2i32(uint32(az) <= uint32(bd))
	if uint32(az) <= uint32(bd) {
		bg = d5
		goto c
	}
	bf = az - 1
	cn = *(*int32)(unsafe.Add(a, uint32(be)))
	d6 = base.B2i32(uint32(w) < uint32(cn))
	if uint32(w) < uint32(cn) {
		az = bf
		be = be - 4
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(d+112))) = bf
	ab = w
	ac = d6
	ad = bf + D
b:
	ea = *(*int32)(unsafe.Add(a, uint32(X+4)))
	bj = ab
	aF = ac
	aG = base.B2i32(Y == 0)
	p = ad
	q = ea
	c = aw
	bk = D
	goto l
c:
	aA = aw + 200
	d7 = *(*int32)(unsafe.Add(a, uint32(ax)))
	co = *(*int32)(unsafe.Add(a, uint32(ax+8)))
	aB = 0
	bh = d7 - 1
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = int32(uint32(bh-aB)>>1) + aB
	aD = *(*int32)(unsafe.Add(a, uint32(co+aC<<2)))
	if w == aD {
		goto bf
	}
	d8 = base.B2i32(uint32(aD) < uint32(w))
	if uint32(aD) < uint32(w) {
		goto bg
	}
	aE = aB
bh:
	if uint32(aD) < uint32(w) {
		goto bi
	}
	bi = aC - 1
bj:
	if uint32(aE) <= uint32(bi) {
		aB = aE
		bh = bi
		goto be
	}
	cp = aE - 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cp + D
	d9 = *(*int32)(unsafe.Add(a, uint32(co+cp<<2)))
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = w - d9
bk:
	cq = *(*int32)(unsafe.Add(a, uint32(aw)+200))
	cr = cq - D
	*(*int32)(unsafe.Add(a, uint32(d+112))) = cr
	ab = cr
	ac = bg
	ad = cq
	goto b
ba:
	a8 = *(*int32)(unsafe.Add(a, uint32(ax)))
	a9 = B + 1
	if uint32(a9) < uint32(a8) {
		goto bl
	}
bm:
	ab = w
	ac = Z
	ad = B + D
	goto b
bn:
	cj = B + 9
	if uint32(cj) < uint32(a8) {
		goto bo
	}
	ay = a8
bp:
	if uint32(ay) <= uint32(a9) {
		bg = Z
		goto c
	}
	aa = B
	ba = B<<2 + Z + 4
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if uint32(w) < uint32(bb) {
		goto br
	}
	ck = base.B2i32(w != bb)
	if ck == 0 {
		goto bs
	}
	bc = aa + 1
	d4 = base.B2i32(bc != ay-1)
	if bc != ay-1 {
		aa = bc
		ba = ba + 4
		goto bq
	}
	bg = d4
	goto c
bl:
	d3 = *(*int32)(unsafe.Add(a, uint32(a9<<2+Z)))
	if uint32(d3) <= uint32(w) {
		goto bn
	}
	goto bm
bo:
	ay = cj
	goto bp
br:
	*(*int32)(unsafe.Add(a, uint32(d+112))) = aa
	ab = w
	ac = bb
	ad = aa + D
	goto b
bs:
	cl = aa + 1
	*(*int32)(unsafe.Add(a, uint32(d+112))) = cl
	ab = w
	ac = ck
	ad = cl + D
	goto b
bb:
	bd = 0
	goto bc
bf:
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(aA))) = D + aC
	goto bk
bg:
	aE = aC + 1
	goto bh
bi:
	bi = bh
	goto bj
m:
	if aG != 0 {
		bu = bj
		bv = aF
		cI = aG
		bw = bk
		goto P
	}
	cs = 1
	ct = S << (uint(cs) % 32)
	cu = ct | cs
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = cu
	aH = c + 176
	E = ct
	T = cu
	goto n
o:
	cw = 1
	m.StepsLeft = b - 1
	ed = Fn5386(m, o, p, q, 59, cw, aH)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == cw {
		f = d
		g = s
		h = t
		i = aH
		j = aF
		k = E
		l = T
		n = 0
		goto a
	}
	ae = ed
	goto p
q:
	bl = A + 12
	cx = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(ae+8))) = cx
	*(*int32)(unsafe.Add(a, uint32(bl))) = ae
	*(*int32)(unsafe.Add(a, uint32(cx+4))) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = s
	aI = c + 160
	u = bl
	goto r
s:
	bm = 1
	m.StepsLeft = b - 1
	eh = Fn5386(m, o, p, q, 82, bm, aI)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == bm {
		f = d
		g = s
		h = t
		i = aI
		j = u
		k = E
		l = T
		n = bm
		goto a
	}
	af = eh
	goto t
u:
	cy = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(af+8))) = cy
	*(*int32)(unsafe.Add(a, uint32(u))) = af
	*(*int32)(unsafe.Add(a, uint32(cy+4))) = af
	cz = s + 28
	ek = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = ek + 1
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = T
	aJ = c + 144
	goto v
w:
	cA = 1
	m.StepsLeft = b - 1
	em = Fn5386(m, o, p, q, 59, cA, aJ)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == cA {
		f = d
		g = s
		h = t
		i = aJ
		j = u
		k = E
		l = T
		n = 2
		goto a
	}
	ag = em
	goto x
y:
	bn = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(ag+8))) = bn
	*(*int32)(unsafe.Add(a, uint32(u))) = ag
	*(*int32)(unsafe.Add(a, uint32(bn+4))) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = R
	aK = c + 128
	bo = bn
	goto z
A:
	cB = 1
	m.StepsLeft = b - 1
	eq = Fn5386(m, o, p, q, 15, cB, aK)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == cB {
		f = d
		g = s
		h = t
		i = aK
		j = u
		k = E
		l = bo
		n = 3
		goto a
	}
	ah = eq
	goto B
C:
	cC = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(ah+8))) = cC
	*(*int32)(unsafe.Add(a, uint32(u))) = ah
	*(*int32)(unsafe.Add(a, uint32(cC+4))) = ah
	bp = R + 28
	et = *(*int32)(unsafe.Add(a, uint32(bp)))
	cD = et + 1
	*(*int32)(unsafe.Add(a, uint32(bp))) = cD
	bq = bp
	br = cD
	goto D
E:
	cE = 0
	m.StepsLeft = b - 1
	ev = Fn5383(m, o, p, q, 9, cE, cE)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		f = d
		g = s
		h = t
		i = bq
		j = u
		k = E
		l = br
		n = 4
		goto a
	}
	U = ev
	goto F
G:
	bs = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(U+8))) = bs
	*(*int32)(unsafe.Add(a, uint32(u))) = U
	*(*int32)(unsafe.Add(a, uint32(bs+4))) = U
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = E - 1
	aL = c + 112
	ai = bs
	goto H
I:
	cF = 1
	m.StepsLeft = b - 1
	ez = Fn5386(m, o, p, q, 59, cF, aL)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == cF {
		f = d
		g = s
		h = t
		i = U
		j = u
		k = aL
		l = ai
		n = 5
		goto a
	}
	J = ez
	goto J
K:
	cG = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(J+8))) = cG
	*(*int32)(unsafe.Add(a, uint32(u))) = J
	*(*int32)(unsafe.Add(a, uint32(cG+4))) = J
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = I
	aM = c + 96
	goto L
M:
	cH = 1
	m.StepsLeft = b - 1
	eD = Fn5386(m, o, p, q, 23, cH, aM)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == cH {
		f = d
		g = s
		h = t
		i = J
		j = u
		k = aM
		l = ai
		n = 6
		goto a
	}
	bt = eD
	goto N
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = s
	aN = c + 192
	goto R
S:
	cJ = 1
	m.StepsLeft = b - 1
	eI = Fn5386(m, o, p, q, 23, cJ, aN)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == cJ {
		f = d
		g = s
		h = t
		i = bu
		j = bv
		k = aN
		l = bw
		n = 7
		goto a
	}
	cK = eI
	goto T
U:
	cL = aN
	goto V
W:
	cO = 8
	by = A + 12
	cP = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(K+cO))) = cP
	cQ = 4
	*(*int32)(unsafe.Add(a, uint32(cP+cQ))) = K
	*(*int32)(unsafe.Add(a, uint32(by))) = s
	*(*int32)(unsafe.Add(a, uint32(s+cO))) = K
	bz = bx + 28
	eM = *(*int32)(unsafe.Add(a, uint32(bz)))
	cR = eM + 1
	*(*int32)(unsafe.Add(a, uint32(bz))) = cR
	*(*int32)(unsafe.Add(a, uint32(K+cQ))) = s
	L = by
	bA = bz
	x = cR
	goto X
Y:
	cS = 0
	m.StepsLeft = b - 1
	eO = Fn5383(m, o, p, q, 18, cS, cS)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		f = d
		g = s
		h = t
		i = L
		j = K
		k = bA
		l = x
		n = 8
		goto a
	}
	aj = eO
	goto Z
aa:
	bB = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(aj+8))) = bB
	*(*int32)(unsafe.Add(a, uint32(L))) = aj
	cT = bB + 4
	*(*int32)(unsafe.Add(a, uint32(cT))) = aj
	eR = *(*int32)(unsafe.Add(a, _consts[36]))
	bC = cT
	ak = eR
	aO = bB
	goto ab
ac:
	cU = eS
	goto ad
ae:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(e == 9) != 0 {
		goto bt
	}
	bD = ak
bu:
	eW = m.G1
	if eW == 0 {
		goto bv
	}
bw:
	al = bD
	goto af
bt:
	m.StepsLeft = b - 1
	eU = Fn7908(m, 16796932, 11)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		f = d
		g = bC
		h = t
		i = L
		j = ak
		k = aO
		l = x
		n = 9
		goto a
	}
	bD = eU
	goto bu
bv:
	*(*int32)(unsafe.Add(a, _consts[36])) = bD
	goto bw
ag:
	if al&1 != 0 {
		goto bx
	}
	m.StepsLeft = b - 1
	eY = Fn7914(m, al)
	a = m.M
	b = m.StepsLeft
	bE = eY
by:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = bE
	aP = c + 80
	bF = bE
	goto ah
bx:
	bE = al<<8 | 14
	goto by
ai:
	cV = 1
	m.StepsLeft = b - 1
	e0 = Fn5386(m, o, p, q, 7, cV, aP)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == cV {
		f = d
		g = aP
		h = t
		i = L
		j = bF
		k = aO
		l = x
		n = 10
		goto a
	}
	V = e0
	goto aj
ak:
	bG = A + 12
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(V+8))) = bH
	*(*int32)(unsafe.Add(a, uint32(bG))) = V
	cW = bH + 4
	*(*int32)(unsafe.Add(a, uint32(cW))) = V
	bI = cW
	z = bG
	bJ = bH
	goto al
am:
	cX = 0
	cY = 1
	m.StepsLeft = b - 1
	e4 = Fn5424(m, o, p, q, 157, 3, cX, cY, cX)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == cY {
		f = d
		g = bI
		h = t
		i = V
		j = z
		k = bJ
		l = x
		n = 11
		goto a
	}
	N = e4
	goto an
ao:
	bK = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(N+8))) = bK
	*(*int32)(unsafe.Add(a, uint32(z))) = N
	*(*int32)(unsafe.Add(a, uint32(bK+4))) = N
	aQ = base.B2i32(Y == 0)
	aR = bK
	goto ap
aq:
	if aQ != 0 {
		c3 = aQ
		an = N
		ao = aR
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = S<<1 + 3
	aS = c - -64
	goto ar
as:
	cZ = 1
	m.StepsLeft = b - 1
	e9 = Fn5386(m, o, p, q, 60, cZ, aS)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == cZ {
		f = d
		g = aS
		h = t
		i = N
		j = z
		k = aR
		l = x
		n = 12
		goto a
	}
	am = e9
	goto at
au:
	bL = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(am+8))) = bL
	*(*int32)(unsafe.Add(a, uint32(z))) = am
	c0 = bL + 4
	*(*int32)(unsafe.Add(a, uint32(c0))) = am
	c1 = c0
	c2 = bL
	goto av
ax:
	ap = c3
	goto ay
az:
	c4 = fc
	goto aA
aB:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(e == 13) != 0 {
		goto bz
	}
	aY = ap
bA:
	fV = m.G1
	if fV != 0 {
		goto bB
	}
	aZ = S + 1
bC:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(e == 14) != 0 {
		goto bD
	}
bE:
	F = aY
	G = aZ
	goto aC
bz:
	c5 = 0
	ff = m.G1
	if ff == 2 {
		goto bF
	}
	aT = 16796908
	O = 35
	c6 = c5
bG:
	fn = m.G1
	if fn == 2 {
		goto bH
	}
	aU = c5
bI:
	fu = m.G1
	if fu == 0 {
		goto bJ
	}
	y = c6
bK:
	fw = m.G1
	if fw == 0 {
		goto bL
	}
	bO = aT
bM:
	fx = m.G1
	c8 = 0
	if base.B2i32(fx == c8)|base.B2i32(aU == c8) != 0 {
		goto bN
	}
bO:
	fz = m.G1
	if fz == 0 {
		goto bP
	}
	aV = bO
e:
	fA = m.G1
	if fA == 0 {
		goto bQ
	}
	aW = aV
bR:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(aU == 1) != 0 {
		goto bS
	}
	bP = aW
bT:
	fG = m.G1
	if fG == 0 {
		goto bU
	}
	aX = bP
	bQ = O
bV:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(aU == 2) != 0 {
		goto bW
	}
	da = aX
bX:
	fK = m.G1
	if fK == 0 {
		goto bY
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	fU = m.G1
	if fU == 1 {
		f = d
		g = ap
		h = t
		i = an
		j = z
		k = ao
		l = x
		n = 13
		goto a
	}
	aY = db
	goto bA
bF:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 12
	fj = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(fj)))
	fk = *(*int32)(unsafe.Add(a, uint32(bM)))
	fl = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	fm = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	aT = fk
	O = fm
	c6 = fl
	goto bG
d:
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = bT
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 4
	fQ = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bR
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = bS
	*(*int32)(unsafe.Add(a, uint32(bU)+8)) = y
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 12
	db = 0
	goto f
bH:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 4
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	aU = ft
	goto bI
bJ:
	fv = m.G0
	bN = fv - 32
	m.G0 = bN
	*(*int32)(unsafe.Add(a, uint32(bN)+12)) = 1610612736
	y = bN
	goto bK
bL:
	if aT != 0 {
		aV = aT
		goto e
	}
	c7 = 17012021
	if O == 0 {
		aV = c7
		goto e
	}
	bO = c7
	goto bM
bN:
	m.StepsLeft = b - 1
	Fn3986(m, 16908116, 755, 16820121, 16950392)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		bR = bO
		bS = O
		bT = 0
		goto d
	}
	goto bO
bP:
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = aV
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = O
	fB = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = fB
	fC = 0
	*(*uint16)(unsafe.Add(a, uint32(y)+30)) = uint16(fC)
	aW = y + 4
	goto bR
bS:
	m.StepsLeft = b - 1
	fE = Fn7498(m, aW)
	a = m.M
	b = m.StepsLeft
	c9 = 1
	fF = m.G1
	if fF == c9 {
		bR = aW
		bS = O
		bT = c9
		goto d
	}
	bP = fE
	goto bT
bU:
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = bP
	aX = y + 4
	bQ = y + 30
	goto bV
bW:
	m.StepsLeft = b - 1
	fI = Fn7482(m, 18732848, aX, bQ)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		bR = aX
		bS = bQ
		bT = 2
		goto d
	}
	da = fI
	goto bX
bY:
	m.G0 = y + 32
	db = da
	goto f
bB:
	aZ = t
	goto bC
bD:
	m.StepsLeft = b - 1
	Fn5589(m, o, d, X, A, aY, aZ)
	a = m.M
	b = m.StepsLeft
	fX = m.G1
	if fX == 1 {
		f = d
		g = aY
		h = aZ
		i = an
		j = z
		k = ao
		l = x
		n = 14
		goto a
	}
	goto bE
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = R
	a0 = c + 48
	goto aE
aF:
	dc = 15
	dd = 1
	m.StepsLeft = b - 1
	f0 = Fn5386(m, o, p, q, dc, dd, a0)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == dd {
		f = a0
		g = F
		h = G
		i = an
		j = z
		k = ao
		l = x
		n = dc
		goto a
	}
	aq = f0
	goto aG
aH:
	bV = A + 12
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(aq+8))) = bW
	*(*int32)(unsafe.Add(a, uint32(bV))) = aq
	*(*int32)(unsafe.Add(a, uint32(bW+4))) = aq
	de = R + 28
	f3 = *(*int32)(unsafe.Add(a, uint32(de)))
	df = f3 + 1
	*(*int32)(unsafe.Add(a, uint32(de))) = df
	f4 = *(*int32)(unsafe.Add(a, _consts[37]))
	a1 = df
	ar = f4
	H = bV
	a2 = bW
	goto aI
aJ:
	dg = f5
	goto aK
aL:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(e == 16) != 0 {
		goto bZ
	}
	bX = ar
b0:
	f9 = m.G1
	if f9 == 0 {
		goto b1
	}
b2:
	a3 = bX
	goto aM
bZ:
	m.StepsLeft = b - 1
	f7 = Fn7908(m, 16796932, 11)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		f = a1
		g = F
		h = G
		i = ar
		j = H
		k = a2
		l = x
		n = 16
		goto a
	}
	bX = f7
	goto b0
b1:
	*(*int32)(unsafe.Add(a, _consts[37])) = bX
	goto b2
aN:
	bY = 1
	dh = 0
	m.StepsLeft = b - 1
	gb = Fn5424(m, o, p, q, a3, bY, dh, bY, dh)
	a = m.M
	b = m.StepsLeft
	gc = m.G1
	if gc == bY {
		f = a1
		g = F
		h = G
		i = a3
		j = H
		k = a2
		l = x
		n = 17
		goto a
	}
	P = gb
	goto aO
aP:
	bZ = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(P+8))) = bZ
	*(*int32)(unsafe.Add(a, uint32(H))) = P
	*(*int32)(unsafe.Add(a, uint32(bZ+4))) = P
	a4 = base.B2i32(Y == 0)
	a5 = bZ
	goto aQ
aR:
	if a4 != 0 {
		b2 = a4
		b3 = P
		b4 = H
		b5 = a5
		goto aX
	}
	di = 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = S<<(uint(di)%32) | di
	a6 = c + 32
	goto aS
aT:
	dj = 1
	m.StepsLeft = b - 1
	gg = Fn5386(m, o, p, q, 60, dj, a6)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == dj {
		f = a6
		g = F
		h = G
		i = P
		j = H
		k = a5
		l = x
		n = 18
		goto a
	}
	as = gg
	goto aU
aV:
	b0 = A + 12
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(as+8))) = b1
	*(*int32)(unsafe.Add(a, uint32(b0))) = as
	dk = b1 + 4
	*(*int32)(unsafe.Add(a, uint32(dk))) = as
	dl = dk
	dm = b0
	dn = b1
	goto aW
aY:
	do = 0
	m.StepsLeft = b - 1
	gk = Fn5383(m, o, p, q, 18, do, do)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		f = b2
		g = F
		h = G
		i = b3
		j = b4
		k = b5
		l = x
		n = 19
		goto a
	}
	W = gk
	goto aZ
a0:
	b6 = A + 12
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(W+8))) = b7
	*(*int32)(unsafe.Add(a, uint32(b6))) = W
	*(*int32)(unsafe.Add(a, uint32(b7+4))) = W
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 15
	a7 = c + 16
	Q = b6
	b8 = b7
	goto a1
a2:
	dp = 1
	m.StepsLeft = b - 1
	gp = Fn5386(m, o, p, q, 66, dp, a7)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == dp {
		f = a7
		g = F
		h = G
		i = W
		j = Q
		k = b8
		l = x
		n = 20
		goto a
	}
	at = gp
	goto a3
a4:
	b9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(at+8))) = b9
	*(*int32)(unsafe.Add(a, uint32(Q))) = at
	*(*int32)(unsafe.Add(a, uint32(b9+4))) = at
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	dq = b9
	goto a5
a6:
	dr = 1
	m.StepsLeft = b - 1
	gt = Fn5386(m, o, p, q, 15, dr, c)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == dr {
		f = a7
		g = F
		h = G
		i = at
		j = Q
		k = dq
		l = x
		n = 21
		goto a
	}
	au = gt
	goto a7
a8:
	ds = 8
	dt = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(au+ds))) = dt
	du = 4
	*(*int32)(unsafe.Add(a, uint32(dt+du))) = au
	*(*int32)(unsafe.Add(a, uint32(Q))) = I
	*(*int32)(unsafe.Add(a, uint32(I+ds))) = au
	dv = av + 28
	gw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = gw + 1
	*(*int32)(unsafe.Add(a, uint32(au+du))) = I
	m.G0 = c + 208
	goto a9
}
func Fn6416(m *base.Module, l0 int32) int32 {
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
	eE = base.B2i32(eD != 3522)
	if eD != 3522 {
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
	ba = 16939343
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
	eI = 17012021
	if ao == 0 {
		bc = eI
		goto o
	}
	b4 = eI
	goto bY
bZ:
	m.StepsLeft = b - 1
	Fn3986(m, 16908116, 755, 16820121, 16950392)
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
	hJ = Fn7498(m, bd)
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
	hN = Fn7482(m, 18732848, be, b6)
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
	eR = base.B2i32(aE == 18068064)
	if aE == 18068064 {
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
	Fn3988(m, bh, 18068064)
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
	ib = Fn6400(m, x)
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
	eY = base.B2i32(aF == 18068064)
	if aF == 18068064 {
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
	Fn3988(m, bk, 18068064)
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
	iO = *(*int32)(unsafe.Add(a, _consts[38]))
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
	i7 = Fn4432(m, cB, bq, cC)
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
	Fn4436(m, Y, ae)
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
	jv = Fn8559(m, cF, fr, cG, Y, cG, cG)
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
	jL = Fn4506(m, bs, 4)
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
	ka = Fn4432(m, cO, bt, cP)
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
	Fn4446(m, bu)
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
	Fn4436(m, u, S)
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
	li = Fn5625(m, bx, cY, cZ, c0, c3, c1, c3, c2, 18697584, 2)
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
	Fn4436(m, u, Z)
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
	lT = *(*int32)(unsafe.Add(a, _consts[7]))
	dm = lT
	dn = bA
	goto dP
dQ:
	m.StepsLeft = b - 1
	Fn3962(m, dm, 16957968, dn)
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
	Fn3989(m, bB, 16891610)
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
	Fn3989(m, ay, 16891610)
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
	mg = *(*int32)(unsafe.Add(a, _consts[7]))
	bC = mg
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn3962(m, bC, 16906711, 0)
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
	mm = *(*int32)(unsafe.Add(a, _consts[39]))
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
	bE = 18068000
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
	mL = Fn4443(m, dL, dI, dJ, bE)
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
	Fn4436(m, v, aa)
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
	Fn4436(m, v, an)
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
	Fn4436(m, dV, bK)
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
	Fn4436(m, v, a2)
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
	Fn4436(m, v, a4)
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
	bQ = 16964732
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
	gy = 17012021
	if ar == 0 {
		bS = gy
		goto y
	}
	d5 = gy
	goto eo
ep:
	m.StepsLeft = b - 1
	Fn3986(m, 16908116, 755, 16820121, 16950392)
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
	oj = Fn7498(m, bT)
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
	on = Fn7482(m, 18732848, bU, d7)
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
	oC = Fn5617(m, bV, 2, bW)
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
	Fn4436(m, v, as)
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
	oM = *(*int32)(unsafe.Add(a, _consts[7]))
	ep = oM
	goto bG
bH:
	m.StepsLeft = b - 1
	Fn3962(m, ep, 16906644, 0)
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
func Fn6632(m *base.Module, l0 int32, l1 int32) int32 {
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
	hr = *(*int32)(unsafe.Add(a, _consts[40]))
	bR = hr
	goto cU
cV:
	m.StepsLeft = b - 1
	ht = Fn4432(m, bR, 8, 40)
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
	hy = Fn7419(m, c5, 17962032, 0)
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
	Fn4438(m)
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
	h5 = Fn3032(m, ez, bT)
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
	in = Fn7436(m, a6, c, eG)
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
	Fn4436(m, bW, c)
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
	bm = 3699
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
	iW = Fn3369(m, gD)
	a = m.M
	b = m.StepsLeft
	if iW == 0 {
		goto q
	}
e:
	goto dj
dq:
	iU = *(*int32)(unsafe.Add(a, _consts[41]))
	if iU != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	iV = Fn6607(m)
	a = m.M
	b = m.StepsLeft
	if iV != 0 {
		goto e
	}
	goto q
dk:
	eO = 1
	m.StepsLeft = b - 1
	Fn8462(m, am, bm, bZ, eO)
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
	Fn8462(m, am, 4649, dd, de)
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
	jn = Fn6632(m, b1, d)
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
	Fn6626(m, bo, 16893479, e)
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
	dj = 16907867
	dk = 2088
	dl = 16780649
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
	jS = Fn4572(m, do, 256, ca)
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
	jV = *(*int32)(unsafe.Add(a, _consts[42]))
	dq = jV
	goto dC
dD:
	m.StepsLeft = b - 1
	jX = Fn9792(m, dq, 16998438, aC)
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
	Fn3982(m, 16882142, 0)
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
	kv = Fn9052(m)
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
	Fn4565(m, cb, 3732, cd)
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
	Fn4563(m, cb, 3732, dw)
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
	kZ = Fn6632(m, cj, d)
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
	lk = Fn9052(m)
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
	Fn4565(m, cm, 3732, co)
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
	Fn4563(m, cm, 3732, dG)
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
	lI = Fn6632(m, cq, d)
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
	lN = Fn6632(m, cs, d)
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
	lT = Fn6632(m, cu, d)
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
	lY = Fn6632(m, cw, d)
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
	l6 = Fn6632(m, cy, d)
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
	mb = Fn6632(m, cA, d)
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
	mk = Fn6632(m, cC, d)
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
	mI = Fn6026(m, bg)
	a = m.M
	b = m.StepsLeft
	cE = mI
	bh = fS
	goto ej
ek:
	m.StepsLeft = b - 1
	mK = Fn7841(m, cE)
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
	mQ = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	mR = Fn7844(m, bg)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = mR
	*(*int32)(unsafe.Add(a, uint32(bh))) = dQ
	cF = mQ
	goto ep
eq:
	m.StepsLeft = b - 1
	Fn3962(m, cF, 16963308, bh)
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
	nc = Fn6622(m, cG, ao)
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
		bi = 18731348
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
	f8 = 18732892
eY:
	bi = f8
	goto f
eW:
	bi = 18731344
	goto f
eV:
	bi = 18731340
	goto f
eX:
	f8 = 18731276
	goto eY
eH:
	m.StepsLeft = b - 1
	nz = Fn8407(m, cJ)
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
	nF = Fn9815(m, gb, 0, nE)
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
	nH = Fn9052(m)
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
	nK = Fn7511(m, aa)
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
	nO = Fn7628(m, aa)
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
	n2 = *(*int32)(unsafe.Add(a, _consts[44]))
	cM = n2
	goto bY
bZ:
	m.StepsLeft = b - 1
	n4 = Fn6044(m, c, cM)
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
	gj = 17012021
e4:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = gj
	bJ = e + 16
	goto b2
e3:
	gj = 16959196
	goto e4
b3:
	m.StepsLeft = b - 1
	Fn6626(m, ao, 16819401, bJ)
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
	of = Fn6632(m, cR, ac)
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
	Fn6626(m, aE, 16906618, 0)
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
	Fn6626(m, aE, 16866809, 0)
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
	Fn4703(m, ab, 3700, cU)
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
	oD = Fn3046(m, bk, 2)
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
	oK = Fn3046(m, bk, w)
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
	oU = Fn7433(m, ee, x, 0)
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
func Fn7055(m *base.Module, l0 int32, l1 int32) int32 {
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
	fV = Fn7055(m, bh, e)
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
	f3 = Fn7055(m, bj, e)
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
	gd = Fn7071(m, aU, aT, Y)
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
	gn = Fn7071(m, ae, bs, Y)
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
	gz = Fn7055(m, at, by)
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
	gI = Fn7055(m, a1, o)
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
	gU = Fn7055(m, bG, o)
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
	gZ = Fn7055(m, bI, o)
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
	ha = Fn7055(m, a6, aC)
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
	hi = Fn7055(m, bL, bK)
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
func Fn7604(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn7500(m, H)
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
	iC = Fn3537(m, H)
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
	iF = Fn3544(m, cE)
	a = m.M
	b = m.StepsLeft
	eH = iF + 12
	iG = *(*int32)(unsafe.Add(a, uint32(eH)))
	eI = eH
	eJ = iG
	goto cw
cy:
	m.StepsLeft = b - 1
	Fn7490(m, H, bl, 0, cG)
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
	jm = *(*int32)(unsafe.Add(a, _consts[7]))
	bu = jm
	goto cM
cN:
	eQ = 0
	m.StepsLeft = b - 1
	Fn3962(m, bu, 16964780, eQ)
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
	js = Fn4428(m, bv, eS, 32794, 1610612736, eS, 16)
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
	Fn4438(m)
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
	jx = Fn4561(m, aG)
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
	j3 = *(*int32)(unsafe.Add(a, _consts[7]))
	c4 = j3
	c5 = bw
	goto c5
c6:
	m.StepsLeft = b - 1
	Fn3962(m, c4, 16957968, c5)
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
	km = *(*int32)(unsafe.Add(a, _consts[43]))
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
	fg = *(*int32)(unsafe.Add(a, uint32(bA<<2)+uint32(_consts[45])))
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
		aK = 18731348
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
	fk = 18732892
do:
	aK = fk
	goto d
dm:
	aK = 18731344
	goto d
dl:
	aK = 18731340
	goto d
dn:
	fk = 18731276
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
	Fn3962(m, bD, 16962026, W)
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
	Fn7500(m, I)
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
	kW = Fn3537(m, I)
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
	kZ = Fn3544(m, dt)
	a = m.M
	b = m.StepsLeft
	fH = kZ + 12
	k0 = *(*int32)(unsafe.Add(a, uint32(fH)))
	fI = fH
	fJ = k0
	goto dJ
dL:
	m.StepsLeft = b - 1
	Fn7490(m, I, bJ, 0, dv)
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
	lk = Fn3537(m, c)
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
	ln = *(*int32)(unsafe.Add(a, _consts[24]))
	if ln <= fS {
		dB = 0
		goto y
	}
	lo = *(*int32)(unsafe.Add(a, uint32(fS<<4)+uint32(_consts[25])))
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
	lU = *(*int32)(unsafe.Add(a, _consts[7]))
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
	lW = Fn4419(m)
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
	Fn4420(m, dK, 16890515, N)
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
	l4 = Fn4561(m, b4)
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
	Fn4421(m)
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
	mx = Fn3537(m, c)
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
	mA = *(*int32)(unsafe.Add(a, _consts[24]))
	if mA <= gD {
		dU = 0
		goto D
	}
	mB = *(*int32)(unsafe.Add(a, uint32(gD<<4)+uint32(_consts[25])))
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
	mF = Fn4579(m, a1, ca, cb)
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
	mQ = Fn5929(m, av, 511)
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
	mV = Fn5870(m, af)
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
	m3 = *(*int32)(unsafe.Add(a, _consts[7]))
	ci = m3
	goto bt
bu:
	m.StepsLeft = b - 1
	Fn3962(m, ci, 16862026, 0)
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
	Fn3982(m, 16897638, 0)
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
	ni = Fn3537(m, c)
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
	nl = *(*int32)(unsafe.Add(a, _consts[24]))
	if nl <= hn {
		ek = 0
		goto E
	}
	nm = *(*int32)(unsafe.Add(a, uint32(hn<<4)+uint32(_consts[25])))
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
	ny = Fn5870(m, V)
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
	Fn3982(m, 16897638, 0)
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
	Fn4584(m, nM)
	a = m.M
	b = m.StepsLeft
F:
	m.G0 = W + 16
	m.StepsLeft = b
	return c
}
func Fn7617(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, h0, h1, h2, h3, h4, v, h5, h6, h7, h8, h9, ia, ib, ic, id int32
	var ie, ig, ih, q, a9, o, ak, al, S, eO, aD, eP, eQ, O, H, ii int32
	var ij, ik, il, im, in, io, d, ip, eR, c2, iq, c3, c, aE, ir, eS int32
	var is, eT, it, iu, c4, iv, D, iw, eU, T, ba, ix, eV, eW, eX, c5 int32
	var c6, iy, iz, eY, iA, c7, iB, bb, c8, iC, iD, iE, E, iF, eZ, bc int32
	var bd, iG, e0, e1, be, bf, iH, e2, iI, iJ, iK, e3, bg, iL, e4, e5 int32
	var e6, iM, iN, c9, iO, iP, iQ, e7, bh, bi, bj, iR, iS, iT, da, iU int32
	var iV, e8, e9, fa, fb, bk, iW, db, aF, iX, fc, fd, F, aG, bl, iY int32
	var fe, ff, bm, bn, iZ, fg, i0, i1, i2, fh, bo, i3, fi, fj, fk, i4 int32
	var i5, dc, i6, i7, fl, i8, bp, bq, br, i9, ja, jb, dd, jc, jd, fm int32
	var fn, fo, de, fp, je, fq, am, fr, df, aH, jf, fs, bs, p, jg, bt int32
	var ft, jh, fu, ji, jj, fv, aI, fw, jk, jl, fx, aJ, fy, fz, jm, fA int32
	var fB, fC, fD, U, V, dg, dh, jn, jo, bu, bv, jp, fE, jq, jr, an int32
	var js, jt, fF, di, ju, jv, jw, dj, jx, bw, ao, jy, fG, fH, fI, fJ int32
	var jz, aK, bx, dk, w, jA, jB, ap, P, jC, aq, jD, jE, fK, fL, jF int32
	var ar, jG, fM, jH, fN, fO, jI, jJ, fP, by, dl, fQ, jK, fR, dm, dn int32
	var jL, do, dp, fS, fT, dq, bz, fU, jM, fV, fW, bA, jN, fX, fY, fZ int32
	var dr, as, bB, aL, u, jO, aM, jP, jQ, jR, jS, jT, at, jU, jV, jW int32
	var jX, jY, jZ, ds, au, bC, f0, bD, bE, j0, j1, j2, j3, j4, j5, j6 int32
	var aN, j7, j8, bF, bG, W, j9, f1, ka, kb, f2, kc, kd, bH, ke, f3 int32
	var kf, kg, dt, f4, kh, ki, f5, f6, kj, bI, bJ, bK, kk, kl, km, aO int32
	var kn, du, ko, kp, bL, kq, kr, ks, bM, kt, f7, bN, bO, bP, bQ, bR int32
	var ku, kv, kw, kx, ky, kz, av, kA, kB, kC, f8, kD, X, kE, aP, kF int32
	var kG, kH, kI, kJ, aw, kK, kL, kM, kN, kO, kP, dv, ax, bS, f9, bT int32
	var bU, kQ, kR, kS, kT, kU, kV, kW, aQ, kX, kY, bV, bW, Y, kZ, ga int32
	var k0, k1, gb, k2, k3, bX, k4, gc, k5, k6, dw, gd, k7, k8, ge, gf int32
	var k9, bY, bZ, b0, la, lb, lc, aR, ld, dx, le, lf, b1, lg, lh, li int32
	var b2, lj, gg, b3, b4, b5, b6, b7, lk, ll, lm, ln, lo, lp, ay, lq int32
	var lr, ls, gh, lt, Z, lu, b8, lv, lw, lx, gi, dy, dz, ly, gj, gk int32
	var aa, aS, I, gl, b9, lz, gm, gn, lA, gp, dA, lB, gq, lC, lD, lE int32
	var lF, lG, ca, lH, lI, lJ, lK, dB, dC, aT, gr, lL, lM, lN, lO, lP int32
	var lQ, lR, gs, lS, lT, dD, dE, lU, gt, lV, lW, gu, lX, lY, lZ, l5 int32
	var l6, l7, l8, cb, l9, ma, mb, gv, mc, cc, md, me, mf, dF, mg, cd int32
	var gw, gx, gy, gz, gA, mh, ab, ce, dG, x, C, mi, mj, mk, cf, ml int32
	var mm, mn, dH, mo, cg, ch, mp, mq, mr, Q, ms, gB, gC, J, ci, mt int32
	var gD, mu, mv, cj, mw, mx, gE, ac, gF, my, ck, mz, gG, mA, mB, mC int32
	var mD, mE, dI, mF, mG, mH, cl, dJ, dK, mI, mJ, mK, mL, mM, mN, mO int32
	var mP, gH, gI, mQ, mR, gJ, mS, mT, mU, mV, mW, mX, mY, dL, mZ, m0 int32
	var m1, gK, m2, cm, m3, m4, m5, cn, m6, gL, m7, dM, m8, m9, na, nb int32
	var nc, co, nd, ne, nf, ng, cp, dN, dO, dP, nh, ni, nj, nk, nl, nm int32
	var nn, no, gM, gN, np, nq, gO, nr, ns, nt, nu, nv, nw, nx, cq, ny int32
	var nz, nA, gP, nB, aU, nC, cr, nD, gQ, nE, nF, cs, nG, gR, nH, ad int32
	var s, K, ae, r, t, R, nI, nJ, nK, az, nL, gS, gT, nM, gU, dQ int32
	var ct, nN, dR, nO, nP, nQ, nR, nS, cu, nT, nU, nV, nW, cv, dS, dT int32
	var dU, nX, nY, nZ, n0, n1, n2, n3, n4, gV, gW, n5, n6, gX, n7, n8 int32
	var n9, oa, ob, oc, od, cw, oe, of, og, gY, oh, L, oi, oj, cx, ok int32
	var ol, om, gZ, G, aV, dV, on, cy, oo, op, oq, or, os, aW, ot, ou int32
	var ov, ow, ox, af, y, g0, g1, cz, oy, oz, oA, oB, oC, oD, oE, cA int32
	var oF, dW, aX, oG, cB, oH, g2, g3, g4, dX, dY, oI, g5, oJ, oK, cC int32
	var oL, oM, oN, g6, oO, dZ, oP, aA, g7, oQ, g8, g9, d0, ha, oR, cD int32
	var d1, d2, oS, oT, oU, hb, oV, hc, oW, oX, d3, hd, oY, oZ, d4, o0 int32
	var he, hf, aY, o1, d5, d6, d7, d8, d9, o2, o3, o4, o5, o6, o7, aZ int32
	var o8, o9, pa, cE, pb, cF, pc, hg, pd, cG, pe, cH, pf, pg, ph, pi int32
	var pj, a0, pk, pl, pm, pn, po, ag, z, hh, hi, cI, pp, pq, pr, ps int32
	var pt, pu, pv, cJ, pw, ea, a1, px, cK, py, hj, hk, hl, eb, ec, pz int32
	var hm, pA, pB, cL, pC, pD, pE, hn, pF, ed, pG, aB, ho, pH, hp, hq int32
	var ee, hr, pI, cM, ef, eg, pJ, pK, pL, hs, pM, ht, pN, pO, eh, hu int32
	var pP, pQ, ei, pR, hv, hw, a2, pS, ej, ek, el, em, en, pT, pU, pV int32
	var pW, pX, pY, a3, pZ, p0, p1, cN, p2, cO, p3, hx, eo, ep, p4, eq int32
	var p5, p6, p7, p8, p9, cP, qa, qb, qc, qd, cQ, er, es, et, qe, qf int32
	var qg, qh, qi, qj, qk, ql, hy, hz, qm, qn, hA, qo, qp, qq, qr, qs int32
	var qt, qu, cR, qv, qw, qx, hB, qy, hC, cS, ah, qz, qA, qB, eu, qC int32
	var ai, cT, qD, hD, hE, hF, ev, ew, qE, qF, qG, ex, qH, a4, hG, qI int32
	var qJ, cU, hH, qK, cV, qL, qM, qN, qO, qP, a5, qQ, qR, qS, qT, qU int32
	var aj, A, hI, hJ, cW, qV, qW, qX, qY, qZ, q0, q1, cX, q2, ey, a6 int32
	var q3, cY, q4, hK, hL, hM, ez, eA, q5, hN, q6, q7, cZ, q8, q9, ra int32
	var hO, rb, eB, rc, aC, hP, rd, hQ, hR, eC, hS, re, c0, eD, eE, rf int32
	var rg, rh, hT, ri, hU, rj, rk, eF, hV, rl, rm, eG, rn, hW, hX, a7 int32
	var ro, eH, eI, eJ, eK, eL, rp, rq, rr, rs, rt, ru, a8, rv, rw, rx int32
	var c1, ry, hY, rz, hZ, rA, eM, eN, rB, rC, e, f, g, h, i, j int32
	var k, l, n, rD, rE, rF, rG, rH, rI, B, rJ, rK, rL int32
	N = 0
	h0 = m.G1
	if h0 == 2 {
		goto H
	}
	q = l0
	a9 = l1
	o = l2
	ak = l3
	al = l4
	S = N
	eO = N
	aD = N
	eP = N
	eQ = N
	O = N
	H = N
I:
	ii = m.G1
	if ii == 2 {
		goto J
	}
	d = N
K:
	ip = m.G1
	if ip == 0 {
		goto L
	}
	c3 = eO
	c = eP
	aE = eQ
M:
	ir = m.G1
	if aE != 0 {
		goto N
	}
	eS = 1
O:
	if eS != 0 {
		goto P
	}
	D = aE
Q:
	iw = m.G1
	if iw == 0 {
		goto R
	}
	T = a9
	ba = c3
S:
	ix = m.G1
	if ix == 0 {
		goto T
	}
	c6 = ba
U:
	iy = m.G1
	if base.B2i32(iy == 0)|base.B2i32(d == 1) != 0 {
		goto V
	}
	c7 = T
W:
	iB = m.G1
	if iB == 0 {
		goto X
	}
Y:
	bb = c7
	c8 = c6
Z:
	iC = m.G1
	if base.B2i32(iC == 0)|base.B2i32(d == 2) != 0 {
		goto aa
	}
	E = c8
ab:
	iF = m.G1
	if iF == 0 {
		goto ac
	}
	bc = bb
	bd = aD
ad:
	iG = m.G1
	if iG == 0 {
		goto ae
	}
	be = bc
	bf = bd
af:
	iH = m.G1
	if be != 0 {
		goto ag
	}
	e2 = 1
ah:
	if e2 != 0 {
		goto ai
	}
	bg = bf
aj:
	iL = m.G1
	if iL == 0 {
		goto ak
	}
	bh = be
	bi = S
	bj = bg
al:
	iR = m.G1
	if base.B2i32(iR == 0)|base.B2i32(d == 4) != 0 {
		goto am
	}
	da = bj
an:
	iU = m.G1
	if iU == 0 {
		goto ao
	}
	e9 = bh
ap:
	fa = e9
	fb = bi
	bk = da
aq:
	iW = m.G1
	if iW == 0 {
		goto ar
	}
	db = fa
	aF = fb
as:
	iX = m.G1
	if iX == 0 {
		goto at
	}
	F = db
	aG = bk
	bl = O
au:
	iY = m.G1
	if iY == 0 {
		goto av
	}
	bm = aF
	bn = bl
aw:
	iZ = m.G1
	if bm != 0 {
		goto ax
	}
	fg = 1
ay:
	if fg != 0 {
		goto az
	}
	bo = bn
aA:
	i3 = m.G1
	if i3 == 0 {
		goto aB
	}
	bp = bm
	bq = aG
	br = bo
aC:
	i9 = m.G1
	if base.B2i32(i9 == 0)|base.B2i32(d == 6) != 0 {
		goto aD
	}
	dd = bq
aE:
	jc = m.G1
	if jc == 0 {
		goto aF
	}
	fn = bp
aG:
	fo = fn
	de = dd
	fp = br
aH:
	je = m.G1
	if je != 0 {
		goto aI
	}
	fq = base.B2i32(de == 1048576)
aJ:
	am = fq
	fr = fo
	df = de
	aH = fp
aK:
	jf = m.G1
	if jf == 0 {
		goto aL
	}
	bs = fr
	p = H
aM:
	jg = m.G1
	if jg == 0 {
		goto aN
	}
	fB = am
	fC = bs
	fD = df
	U = D
aO:
	V = fB
	dg = fC
	dh = fD
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jn = m.G1
	if jn == 0 {
		goto aP
	}
	bu = dg
	bv = dh
aQ:
	jp = m.G1
	if base.B2i32(jp == 0)|base.B2i32(d == 7) != 0 {
		goto aR
	}
	an = bv
aS:
	js = m.G1
	if js == 0 {
		goto aT
	}
	di = bu
aU:
	ju = m.G1
	if base.B2i32(ju == 0)|base.B2i32(d == 8) != 0 {
		goto aV
	}
	dj = di
aW:
	jx = m.G1
	if jx == 0 {
		goto aX
	}
	fH = V
	fI = dj
	fJ = an
aY:
	jz = m.G1
	if jz == 0 {
		goto b
	}
	aK = fH
	bx = fI
	dk = fJ
	w = U
p:
	jA = m.G1
	if jA == 0 {
		goto aZ
	}
	dr = aK
	as = bx
	bB = E
	aL = dk
	u = aH
a0:
	jO = m.G1
	if base.B2i32(jO == 0)|base.B2i32(d == 9) != 0 {
		goto a1
	}
	X = dr
a2:
	kE = m.G1
	if base.B2i32(kE == 0)|base.B2i32(d == 10) != 0 {
		goto a3
	}
	Z = aL
a4:
	lu = m.G1
	if lu != 0 {
		goto a5
	}
	b8 = base.B2i32(X&1 == 0)
a6:
	lv = m.G1
	if lv == 0 {
		goto a7
	}
	gj = X
	gk = as
	aa = b8
	aS = w
a8:
	I = gj
	gl = gk
	b9 = Z
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lz = m.G1
	if lz == 0 {
		goto ba
	}
	dA = gl
bb:
	lB = m.G1
	if base.B2i32(lB == 0)|base.B2i32(d == 11) != 0 {
		goto bc
	}
	cc = dA
bd:
	md = m.G1
	if base.B2i32(md == 0)|base.B2i32(d == 12) != 0 {
		goto be
	}
	dF = cc
bf:
	mg = m.G1
	if mg == 0 {
		goto bg
	}
	gy = I
	gz = dF
	gA = b9
bh:
	mh = m.G1
	if mh == 0 {
		goto b
	}
	ab = gy
	ce = gz
	dG = aa
	x = gA
	C = aS
q:
	mi = m.G1
	if mi == 0 {
		goto bi
	}
	cf = dG
bj:
	ml = m.G1
	if base.B2i32(ml == 0)|base.B2i32(d == 13) != 0 {
		goto bk
	}
	dH = cf
bl:
	mo = m.G1
	if mo == 0 {
		goto bm
	}
	cg = ce
	ch = dH
bn:
	mp = m.G1
	if base.B2i32(mp == 0)|base.B2i32(d == 14) != 0 {
		goto bo
	}
	Q = ch
bp:
	ms = m.G1
	if ms == 0 {
		goto bq
	}
	J = o
	ci = cg
br:
	mt = m.G1
	if base.B2i32(mt == 0)|base.B2i32(d == 15) != 0 {
		goto bs
	}
	cj = ci
bt:
	mw = m.G1
	if mw == 0 {
		goto bu
	}
	gE = cj
bv:
	ac = ab
	gF = gE
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	my = m.G1
	if my == 0 {
		goto bx
	}
	ck = gF
by:
	mz = m.G1
	if base.B2i32(mz == 0)|base.B2i32(d == 16) != 0 {
		goto bz
	}
	cm = ck
bA:
	m3 = m.G1
	if base.B2i32(m3 == 0)|base.B2i32(d == 17) != 0 {
		goto bB
	}
	cn = cm
bC:
	m6 = m.G1
	if cn != 0 {
		goto bD
	}
	gL = 1
bE:
	if gL == 0 {
		goto b
	}
	m7 = m.G1
	if base.B2i32(m7 == 0)|base.B2i32(d == 18) != 0 {
		goto bF
	}
	aU = ac
bG:
	nC = m.G1
	if nC == 0 {
		goto bH
	}
	cr = cn
bI:
	nD = m.G1
	if base.B2i32(nD == 0)|base.B2i32(d == 19) != 0 {
		goto bJ
	}
	cs = cr
bK:
	nG = m.G1
	if cs != 0 {
		goto bL
	}
	gR = 1
bM:
	if gR == 0 {
		ac = aU
		gF = cs
		goto bw
	}
	nH = m.G1
	if nH == 0 {
		goto b
	}
	ad = aU
	s = J
	K = cs
	ae = Q
	r = x
	t = C
	R = u
c:
	nI = m.G1
	if base.B2i32(nI == 0)|base.B2i32(d == 20) != 0 {
		goto bN
	}
	az = ad
bO:
	nL = m.G1
	if nL == 0 {
		goto bP
	}
	dQ = az
	ct = ae
bQ:
	nN = m.G1
	if base.B2i32(nN == 0)|base.B2i32(d == 21) != 0 {
		goto bR
	}
	L = R
bS:
	oi = m.G1
	if oi == 0 {
		goto bT
	}
	cx = dQ
bU:
	ok = m.G1
	if base.B2i32(ok == 0)|base.B2i32(d == 22) != 0 {
		goto bV
	}
	gZ = cx
bW:
	G = gZ
	aV = K
	dV = ct
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	on = m.G1
	if base.B2i32(on == 0)|base.B2i32(d == 23) != 0 {
		goto bY
	}
	cF = dV
bZ:
	pc = m.G1
	if cF != 0 {
		goto b0
	}
	hg = 1
b1:
	if hg == 0 {
		goto b
	}
	pd = m.G1
	if pd == 0 {
		goto b2
	}
	cG = cF
b3:
	pe = m.G1
	if base.B2i32(pe == 0)|base.B2i32(d == 24) != 0 {
		goto b4
	}
	cO = aV
b5:
	p3 = m.G1
	if cO != 0 {
		goto b6
	}
	hx = 1
b7:
	if hx == 0 {
		cS = cO
		ah = cG
		goto b8
	}
	eo = cO
	ep = cG
b9:
	p4 = m.G1
	if base.B2i32(p4 == 0)|base.B2i32(d == 25) != 0 {
		goto ca
	}
	hC = ep
cb:
	cS = eo
	ah = hC
b8:
	qz = m.G1
	if base.B2i32(qz == 0)|base.B2i32(d == 26) != 0 {
		goto cc
	}
	eu = G
cd:
	qC = m.G1
	if qC == 0 {
		goto ce
	}
	ai = eu
	cT = ah
cf:
	qD = m.G1
	if qD == 0 {
		goto cg
	}
	ew = cT
ch:
	qE = m.G1
	if base.B2i32(qE == 0)|base.B2i32(d == 27) != 0 {
		goto ci
	}
	ex = ai
cj:
	qH = m.G1
	if qH == 0 {
		goto ck
	}
cl:
	a4 = ex
	hG = ew
cm:
	qI = m.G1
	qJ = m.G1
	if qJ != 0 {
		goto cn
	}
	cU = base.B2i32(s == 0)
co:
	if cU != 0 {
		goto cp
	}
	hH = 1
cq:
	if hH != 0 {
		goto cr
	}
cs:
	rA = m.G1
	if rA == 0 {
		goto ct
	}
b:
	rC = m.G1
	if rC == 0 {
		goto cu
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 - 48
	h4 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(h4)))
	h5 = *(*int32)(unsafe.Add(a, uint32(v)))
	h6 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	h7 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	h8 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	h9 = *(*int32)(unsafe.Add(a, uint32(v)+20))
	ia = *(*int32)(unsafe.Add(a, uint32(v)+24))
	ib = *(*int32)(unsafe.Add(a, uint32(v)+28))
	ic = *(*int32)(unsafe.Add(a, uint32(v)+32))
	id = *(*int32)(unsafe.Add(a, uint32(v)+36))
	ie = *(*int32)(unsafe.Add(a, uint32(v)+40))
	ig = *(*int32)(unsafe.Add(a, uint32(v)+44))
	ih = *(*int32)(unsafe.Add(a, uint32(v)+4))
	q = h5
	a9 = ih
	o = h6
	ak = h7
	al = h8
	S = h9
	eO = ia
	aD = ib
	eP = ic
	eQ = id
	O = ie
	H = ig
	goto I
a:
	rD = m.G2
	rE = *(*int32)(unsafe.Add(a, uint32(rD)))
	*(*int32)(unsafe.Add(a, uint32(rE))) = n
	rF = m.G2
	rG = m.G2
	rH = *(*int32)(unsafe.Add(a, uint32(rG)))
	*(*int32)(unsafe.Add(a, uint32(rF))) = rH + 4
	rI = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(rI)))
	*(*int32)(unsafe.Add(a, uint32(B))) = q
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(B)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+44)) = l
	rJ = m.G2
	rK = m.G2
	rL = *(*int32)(unsafe.Add(a, uint32(rK)))
	*(*int32)(unsafe.Add(a, uint32(rJ))) = rL + 48
	m.StepsLeft = b
	return 0
J:
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il - 4
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	d = io
	goto K
L:
	eR = m.G0
	c2 = eR - 80
	m.G0 = c2
	*(*int32)(unsafe.Add(a, uint32(c2)+48)) = a9
	iq = *(*int32)(unsafe.Add(a, _consts[46]))
	c3 = eR
	c = c2
	aE = iq
	goto M
N:
	eS = ir
	goto O
P:
	is = m.G1
	eT = 0
	if base.B2i32(is == eT)|base.B2i32(d == eT) != 0 {
		goto cv
	}
	c4 = aE
cw:
	iv = m.G1
	if iv == 0 {
		goto cx
	}
cy:
	D = c4
	goto Q
cv:
	m.StepsLeft = b - 1
	it = Fn7908(m, 16907684, 4)
	a = m.M
	b = m.StepsLeft
	iu = m.G1
	if iu == 1 {
		e = a9
		f = o
		g = S
		h = c3
		i = aD
		j = aE
		k = O
		l = H
		n = 0
		goto a
	}
	c4 = it
	goto cw
cx:
	*(*int32)(unsafe.Add(a, _consts[46])) = c4
	goto cy
R:
	eU = *(*int32)(unsafe.Add(a, uint32(c)+48))
	T = eU
	ba = base.B2i32(eU == 0)
	goto S
T:
	if ba != 0 {
		c5 = ba
		goto r
	}
	eV = T & 3
	if eV != 0 {
		c5 = eV
		goto r
	}
	eW = *(*int32)(unsafe.Add(a, uint32(T)))
	eX = base.B2i32(eW&31 == 5)
	if eW&31 == 5 {
		bb = T
		c8 = eX
		goto Z
	}
	c5 = eX
r:
	c6 = c5
	goto U
V:
	m.StepsLeft = b - 1
	iz = Fn6063(m, T, 5, 16860276, 3377)
	a = m.M
	b = m.StepsLeft
	eY = 1
	iA = m.G1
	if iA == eY {
		e = T
		f = o
		g = S
		h = c6
		i = aD
		j = D
		k = O
		l = H
		n = eY
		goto a
	}
	c7 = iz
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c7
	goto Y
aa:
	m.StepsLeft = b - 1
	iD = Fn3571(m, q, bb)
	a = m.M
	b = m.StepsLeft
	iE = m.G1
	if iE == 1 {
		e = bb
		f = o
		g = S
		h = c8
		i = aD
		j = D
		k = O
		l = H
		n = 2
		goto a
	}
	E = iD
	goto ab
ac:
	eZ = *(*int32)(unsafe.Add(a, uint32(q)))
	bc = eZ
	bd = eZ & 3145728
	goto ad
ae:
	if bd != 0 {
		fa = bc
		fb = S
		bk = bd
		goto aq
	}
	e0 = 127
	e1 = int32(uint32(bc)>>22) & e0
	be = base.B2i32(e1 != e0)
	bf = e1
	goto af
ag:
	e2 = iH
	goto ah
ai:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(d == 3) != 0 {
		goto cz
	}
	e3 = bf
cA:
	bg = e3
	goto aj
cz:
	m.StepsLeft = b - 1
	iJ = Fn3537(m, q)
	a = m.M
	b = m.StepsLeft
	iK = m.G1
	if iK == 1 {
		e = be
		f = o
		g = S
		h = E
		i = bf
		j = D
		k = O
		l = H
		n = 3
		goto a
	}
	e3 = iJ
	goto cA
ak:
	e4 = q + 16
	e5 = 0
	if bg < e5 {
		c9 = e5
		goto s
	}
	e6 = bg & 16777215
	iM = *(*int32)(unsafe.Add(a, _consts[24]))
	if iM <= e6 {
		c9 = 0
		goto s
	}
	iN = *(*int32)(unsafe.Add(a, uint32(e6<<4)+uint32(_consts[25])))
	c9 = iN
s:
	iO = *(*int32)(unsafe.Add(a, uint32(q+12)))
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if iP&32 != 0 {
		goto cB
	}
	e7 = e4
cC:
	bh = e7
	bi = iO
	bj = c9
	goto al
cB:
	iQ = *(*int32)(unsafe.Add(a, uint32(e4)))
	e7 = iQ
	goto cC
am:
	m.StepsLeft = b - 1
	iS = Fn7509(m, bh, bi, bj)
	a = m.M
	b = m.StepsLeft
	iT = m.G1
	if iT == 1 {
		e = bh
		f = o
		g = bi
		h = E
		i = bj
		j = D
		k = O
		l = H
		n = 4
		goto a
	}
	da = iS
	goto an
ao:
	iV = *(*int32)(unsafe.Add(a, uint32(q)))
	e8 = da | iV&-3145729
	*(*int32)(unsafe.Add(a, uint32(q))) = e8
	e9 = e8
	goto ap
ar:
	db = 0
	aF = base.B2i32(bk != 1048576)
	goto as
at:
	if aF != 0 {
		am = db
		fr = aF
		df = bk
		aH = O
		goto aK
	}
	fc = *(*int32)(unsafe.Add(a, uint32(c)+48))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	F = fc
	aG = fd & 3145728
	bl = fd
	goto au
av:
	if aG != 0 {
		fo = aF
		de = aG
		fp = bl
		goto aH
	}
	fe = 127
	ff = int32(uint32(bl)>>22) & fe
	bm = base.B2i32(ff != fe)
	bn = ff
	goto aw
ax:
	fg = iZ
	goto ay
az:
	i0 = m.G1
	if base.B2i32(i0 == 0)|base.B2i32(d == 5) != 0 {
		goto cD
	}
	fh = bn
cE:
	bo = fh
	goto aA
cD:
	m.StepsLeft = b - 1
	i1 = Fn3537(m, F)
	a = m.M
	b = m.StepsLeft
	i2 = m.G1
	if i2 == 1 {
		e = F
		f = o
		g = bm
		h = E
		i = aG
		j = D
		k = bn
		l = H
		n = 5
		goto a
	}
	fh = i1
	goto cE
aB:
	fi = F + 16
	fj = 0
	if bo < fj {
		dc = fj
		goto t
	}
	fk = bo & 16777215
	i4 = *(*int32)(unsafe.Add(a, _consts[24]))
	if i4 <= fk {
		dc = 0
		goto t
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(fk<<4)+uint32(_consts[25])))
	dc = i5
t:
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	if i6&32 != 0 {
		goto cF
	}
	fl = fi
cG:
	i8 = *(*int32)(unsafe.Add(a, uint32(F+12)))
	bp = i8
	bq = fl
	br = dc
	goto aC
cF:
	i7 = *(*int32)(unsafe.Add(a, uint32(fi)))
	fl = i7
	goto cG
aD:
	m.StepsLeft = b - 1
	ja = Fn7509(m, bq, bp, br)
	a = m.M
	b = m.StepsLeft
	jb = m.G1
	if jb == 1 {
		e = F
		f = o
		g = bp
		h = E
		i = bq
		j = D
		k = br
		l = H
		n = 6
		goto a
	}
	dd = ja
	goto aE
aF:
	jd = *(*int32)(unsafe.Add(a, uint32(F)))
	fm = dd | jd&-3145729
	*(*int32)(unsafe.Add(a, uint32(F))) = fm
	fn = fm
	goto aG
aI:
	fq = F
	goto aJ
aL:
	fs = *(*int32)(unsafe.Add(a, uint32(q+12)))
	bs = base.B2i32(fs != 1)
	p = fs
	goto aM
aN:
	if bs != 0 {
		aK = am
		bx = bs
		dk = df
		w = D
		goto p
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ft = *(*int32)(unsafe.Add(a, uint32(bt+12)))
	jh = base.B2i32(base.B2i32(ft == 1)&am == 0)
	if base.B2i32(ft == 1)&am == 0 {
		aK = am
		bx = jh
		dk = bt
		w = D
		goto p
	}
	fu = q + 16
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if ji&32 != 0 {
		goto cH
	}
	fv = fu
cI:
	aI = int32(*(*int8)(unsafe.Add(a, uint32(fv))))
	*(*uint8)(unsafe.Add(a, uint32(c)+52)) = uint8(aI)
	fw = bt + 16
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+1)))
	if jk&32 != 0 {
		goto cJ
	}
	fx = fw
cK:
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(fx))))
	if aJ < aI {
		goto b
	}
	fy = 0
	fz = base.B2i32(o == fy)
	if fz == fy {
		goto cL
	}
	fA = fz
cM:
	fB = aI
	fC = fA
	fD = aJ
	U = aJ & 255
	goto aO
cH:
	jj = *(*int32)(unsafe.Add(a, uint32(fu)))
	fv = jj
	goto cI
cJ:
	jl = *(*int32)(unsafe.Add(a, uint32(fw)))
	fx = jl
	goto cK
cL:
	jm = base.B2i32(aI == aJ)
	if aI == aJ {
		goto b
	}
	fA = jm
	goto cM
aP:
	jo = *(*int32)(unsafe.Add(a, _consts[0]))
	bu = jo
	bv = c + 52
	goto aQ
aR:
	fE = 1
	m.StepsLeft = b - 1
	jq = Fn7496(m, bu, bv, fE, E)
	a = m.M
	b = m.StepsLeft
	jr = m.G1
	if jr == fE {
		e = V
		f = o
		g = bu
		h = E
		i = bv
		j = U
		k = aH
		l = p
		n = 7
		goto a
	}
	an = jq
	goto aS
aT:
	jt = *(*int32)(unsafe.Add(a, uint32(an)))
	fF = jt&-3145729 | 1048576
	*(*int32)(unsafe.Add(a, uint32(an))) = fF
	di = fF
	goto aU
aV:
	m.StepsLeft = b - 1
	jv = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, an, al)
	a = m.M
	b = m.StepsLeft
	jw = m.G1
	if jw == 1 {
		e = V
		f = o
		g = di
		h = E
		i = an
		j = U
		k = aH
		l = p
		n = 8
		goto a
	}
	dj = jv
	goto aW
aX:
	if dj != 0 {
		goto b
	}
	bw = base.B2i32(U == V&255)
	if bw&base.B2i32(o == 0) != 0 {
		goto b
	}
	ao = V + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+52)) = uint8(ao)
	jy = base.B2i32(o == 0)
	if o == 0 {
		V = ao
		dg = jy
		dh = bw
		goto o
	}
	fG = base.B2i32(U != ao&255)
	if U != ao&255 {
		V = ao
		dg = fG
		dh = bw
		goto o
	}
	fH = ao
	fI = fG
	fJ = bw
	goto aY
aZ:
	if aK == 0 {
		goto cN
	}
	ap = q + 16
	P = *(*int32)(unsafe.Add(a, uint32(c)+48))
	jC = *(*int32)(unsafe.Add(a, uint32(q)))
	aq = jC & 8192
	jD = base.B2i32(aq == 0)
	if aq == 0 {
		goto cO
	}
	jE = *(*int32)(unsafe.Add(a, uint32(ap)))
	fK = jE
cP:
	fL = int32(*(*int8)(unsafe.Add(a, uint32(fK))))
	jF = base.B2i32(uint32(fL-58) < 4294967286)
	if uint32(fL-58) < 4294967286 {
		ad = ap
		s = o
		K = jD
		ae = jF
		r = P
		t = w
		R = aq
		goto c
	}
	ar = P + 16
	jG = *(*int32)(unsafe.Add(a, uint32(P)))
	fM = jG & 8192
	if fM != 0 {
		goto cQ
	}
	fN = ar
cR:
	fO = int32(*(*int8)(unsafe.Add(a, uint32(fN))))
	jI = base.B2i32(uint32(fO-58) < 4294967286)
	if uint32(fO-58) < 4294967286 {
		ad = ap
		s = o
		K = jI
		ae = ar
		r = P
		t = w
		R = aq
		goto c
	}
	if aq != 0 {
		goto cS
	}
	fP = ap
cT:
	if 0 < p {
		goto cU
	}
	dn = aq
cV:
	if fM != 0 {
		goto cW
	}
	do = ar
cX:
	dp = *(*int32)(unsafe.Add(a, uint32(P+12)))
	fS = 0
	fT = base.B2i32(dp <= fS)
	if fT == fS {
		goto cY
	}
	fX = dp
	fY = fT
	fZ = do
cZ:
	dr = fX
	as = fY
	bB = fZ
	aL = P
	u = dn
	goto a0
cN:
	jB = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ad = aK
	s = o
	K = bx
	ae = E
	r = jB
	t = w
	R = aH
	goto c
cO:
	fK = ap
	goto cP
cQ:
	jH = *(*int32)(unsafe.Add(a, uint32(ar)))
	fN = jH
	goto cR
cS:
	jJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	fP = jJ
	goto cT
cU:
	by = fP
	dl = p + 1
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fQ = int32(*(*int8)(unsafe.Add(a, uint32(by))))
	jK = base.B2i32(uint32(fQ-58) < 4294967286)
	if uint32(fQ-58) < 4294967286 {
		ad = by
		s = o
		K = jK
		ae = ar
		r = P
		t = w
		R = dl
		goto c
	}
	fR = 1
	dm = dl - fR
	if 2 <= dm {
		by = by + fR
		dl = dm
		goto c0
	}
	dn = dm
	goto cV
cW:
	jL = *(*int32)(unsafe.Add(a, uint32(ar)))
	do = jL
	goto cX
cY:
	dq = dp + 1
	bz = do
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fU = int32(*(*int8)(unsafe.Add(a, uint32(bz))))
	jM = base.B2i32(uint32(fU-58) < 4294967286)
	if uint32(fU-58) < 4294967286 {
		ad = dq
		s = o
		K = jM
		ae = bz
		r = P
		t = w
		R = dn
		goto c
	}
	fV = 1
	fW = bz + fV
	bA = dq - fV
	jN = base.B2i32(2 <= bA)
	if 2 <= bA {
		dq = bA
		bz = fW
		goto c1
	}
	fX = bA
	fY = jN
	fZ = fW
	goto cZ
a1:
	aM = 0
	jP = m.G1
	if jP == 2 {
		goto c2
	}
	ds = q
	au = 10
	bC = aM
	f0 = aM
	bD = aM
	bE = aM
c3:
	j0 = m.G1
	if j0 == 2 {
		goto c4
	}
	aN = aM
c5:
	j7 = m.G1
	if j7 == 0 {
		goto c6
	}
	bG = ds
	W = f0
c7:
	j9 = m.G1
	f1 = 0
	if base.B2i32(j9 == f1)|base.B2i32(aN == f1) != 0 {
		goto c8
	}
	f2 = bG
c9:
	kc = m.G1
	if kc == 0 {
		goto da
	}
	bH = f2
db:
	ke = m.G1
	if base.B2i32(ke == 0)|base.B2i32(aN == 1) != 0 {
		goto dc
	}
dd:
	kg = m.G1
	if kg == 0 {
		goto de
	}
	bI = bH
	bJ = bD
	bK = bE
df:
	kk = m.G1
	if base.B2i32(kk == 0)|base.B2i32(aN == 2) != 0 {
		goto dg
	}
	aO = bI
dh:
	kn = m.G1
	if kn != 0 {
		goto di
	}
	du = base.B2i32(bC == 0)
dj:
	ko = m.G1
	if ko == 0 {
		goto dk
	}
	bL = aO
dl:
	kq = m.G1
	if base.B2i32(kq == 0)|base.B2i32(aN == 3) != 0 {
		goto dm
	}
dn:
	ks = m.G1
	if ks == 0 {
		goto do
	}
	bM = bL
u:
	kt = m.G1
	if kt == 0 {
		goto dp
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	kD = m.G1
	if kD == 1 {
		e = dr
		f = o
		g = as
		h = bB
		i = aL
		j = w
		k = u
		l = p
		n = 9
		goto a
	}
	X = f8
	goto a2
c2:
	jQ = m.G2
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = jS - 24
	jT = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(jT)))
	jU = *(*int32)(unsafe.Add(a, uint32(at)))
	jV = *(*int32)(unsafe.Add(a, uint32(at)+8))
	jW = *(*int32)(unsafe.Add(a, uint32(at)+12))
	jX = *(*int32)(unsafe.Add(a, uint32(at)+16))
	jY = *(*int32)(unsafe.Add(a, uint32(at)+20))
	jZ = *(*int32)(unsafe.Add(a, uint32(at)+4))
	ds = jU
	au = jZ
	bC = jV
	f0 = jW
	bD = jX
	bE = jY
	goto c3
d:
	ku = m.G2
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	*(*int32)(unsafe.Add(a, uint32(kv))) = bR
	kw = m.G2
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = ky + 4
	kz = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(av))) = bN
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = bC
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(av)+16)) = bP
	*(*int32)(unsafe.Add(a, uint32(av)+20)) = bQ
	kA = m.G2
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = kC + 24
	f8 = 0
	goto v
c4:
	j1 = m.G2
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = j3 - 4
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	aN = j6
	goto c5
c6:
	j8 = m.G0
	bF = j8 - 16
	m.G0 = bF
	*(*int32)(unsafe.Add(a, uint32(bF)+12)) = ds
	bG = bF + 12
	W = bF
	goto c7
c8:
	m.StepsLeft = b - 1
	ka = Fn7575(m, bG)
	a = m.M
	b = m.StepsLeft
	kb = m.G1
	if kb == 1 {
		bN = bG
		bO = au
		bP = bD
		bQ = bE
		bR = 0
		goto d
	}
	f2 = ka
	goto c9
da:
	kd = *(*int32)(unsafe.Add(a, uint32(W)+12))
	bH = kd
	goto db
dc:
	m.StepsLeft = b - 1
	Fn7579(m, bH)
	a = m.M
	b = m.StepsLeft
	f3 = 1
	kf = m.G1
	if kf == f3 {
		bN = bH
		bO = au
		bP = bD
		bQ = bE
		bR = f3
		goto d
	}
	goto dd
de:
	dt = *(*int32)(unsafe.Add(a, uint32(W)+12))
	f4 = dt + 16
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(dt)+1)))
	if kh&32 != 0 {
		goto dq
	}
	f5 = f4
dr:
	if bC != 0 {
		goto ds
	}
	f6 = W + 8
dt:
	kj = *(*int32)(unsafe.Add(a, uint32(dt+12)))
	bI = kj
	bJ = f5
	bK = f6
	goto df
dq:
	ki = *(*int32)(unsafe.Add(a, uint32(f4)))
	f5 = ki
	goto dr
ds:
	f6 = 0
	goto dt
dg:
	m.StepsLeft = b - 1
	kl = Fn3250(m, bJ, bI, bK, 0, au, 7)
	a = m.M
	b = m.StepsLeft
	km = m.G1
	if km == 1 {
		bN = bI
		bO = au
		bP = bJ
		bQ = bK
		bR = 2
		goto d
	}
	aO = kl
	goto dh
di:
	du = au
	goto dj
dk:
	if du != 0 {
		bM = aO
		goto u
	}
	if aO != 2 {
		bM = aO
		goto u
	}
	kp = *(*int32)(unsafe.Add(a, uint32(W)+12))
	bL = kp
	goto dl
dm:
	m.StepsLeft = b - 1
	Fn3255(m, bL)
	a = m.M
	b = m.StepsLeft
	kr = m.G1
	if kr == 1 {
		bN = bL
		bO = du
		bP = bJ
		bQ = bK
		bR = 3
		goto d
	}
	goto dn
do:
	base.Wasm_trap_unreachable()
	for {
	}
dp:
	m.G0 = W + 16
	if bM == 2 {
		goto du
	}
	f7 = bM
dv:
	f8 = f7
	goto v
du:
	f7 = 1
	goto dv
a3:
	aP = 0
	kF = m.G1
	if kF == 2 {
		goto dw
	}
	dv = aL
	ax = 10
	bS = aP
	f9 = aP
	bT = aP
	bU = aP
dx:
	kQ = m.G1
	if kQ == 2 {
		goto dy
	}
	aQ = aP
dz:
	kX = m.G1
	if kX == 0 {
		goto dA
	}
	bW = dv
	Y = f9
dB:
	kZ = m.G1
	ga = 0
	if base.B2i32(kZ == ga)|base.B2i32(aQ == ga) != 0 {
		goto dC
	}
	gb = bW
dD:
	k2 = m.G1
	if k2 == 0 {
		goto dE
	}
	bX = gb
dF:
	k4 = m.G1
	if base.B2i32(k4 == 0)|base.B2i32(aQ == 1) != 0 {
		goto dG
	}
dH:
	k6 = m.G1
	if k6 == 0 {
		goto dI
	}
	bY = bX
	bZ = bT
	b0 = bU
dJ:
	la = m.G1
	if base.B2i32(la == 0)|base.B2i32(aQ == 2) != 0 {
		goto dK
	}
	aR = bY
dL:
	ld = m.G1
	if ld != 0 {
		goto dM
	}
	dx = base.B2i32(bS == 0)
dN:
	le = m.G1
	if le == 0 {
		goto dO
	}
	b1 = aR
dP:
	lg = m.G1
	if base.B2i32(lg == 0)|base.B2i32(aQ == 3) != 0 {
		goto dQ
	}
dR:
	li = m.G1
	if li == 0 {
		goto dS
	}
	b2 = b1
w:
	lj = m.G1
	if lj == 0 {
		goto dT
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	lt = m.G1
	if lt == 1 {
		e = X
		f = o
		g = as
		h = bB
		i = aL
		j = w
		k = u
		l = p
		n = 10
		goto a
	}
	Z = gh
	goto a4
dw:
	kG = m.G2
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(kG))) = kI - 24
	kJ = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(kJ)))
	kK = *(*int32)(unsafe.Add(a, uint32(aw)))
	kL = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	kM = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	kN = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	kO = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	kP = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	dv = kK
	ax = kP
	bS = kL
	f9 = kM
	bT = kN
	bU = kO
	goto dx
e:
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(ll))) = b7
	lm = m.G2
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(lm))) = lo + 4
	lp = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = b3
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = b4
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = bS
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(ay)+16)) = b5
	*(*int32)(unsafe.Add(a, uint32(ay)+20)) = b6
	lq = m.G2
	lr = m.G2
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(lq))) = ls + 24
	gh = 0
	goto x
dy:
	kR = m.G2
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = kT - 4
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	aQ = kW
	goto dz
dA:
	kY = m.G0
	bV = kY - 16
	m.G0 = bV
	*(*int32)(unsafe.Add(a, uint32(bV)+12)) = dv
	bW = bV + 12
	Y = bV
	goto dB
dC:
	m.StepsLeft = b - 1
	k0 = Fn7575(m, bW)
	a = m.M
	b = m.StepsLeft
	k1 = m.G1
	if k1 == 1 {
		b3 = bW
		b4 = ax
		b5 = bT
		b6 = bU
		b7 = 0
		goto e
	}
	gb = k0
	goto dD
dE:
	k3 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	bX = k3
	goto dF
dG:
	m.StepsLeft = b - 1
	Fn7579(m, bX)
	a = m.M
	b = m.StepsLeft
	gc = 1
	k5 = m.G1
	if k5 == gc {
		b3 = bX
		b4 = ax
		b5 = bT
		b6 = bU
		b7 = gc
		goto e
	}
	goto dH
dI:
	dw = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	gd = dw + 16
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(dw)+1)))
	if k7&32 != 0 {
		goto dU
	}
	ge = gd
dV:
	if bS != 0 {
		goto dW
	}
	gf = Y + 8
dX:
	k9 = *(*int32)(unsafe.Add(a, uint32(dw+12)))
	bY = k9
	bZ = ge
	b0 = gf
	goto dJ
dU:
	k8 = *(*int32)(unsafe.Add(a, uint32(gd)))
	ge = k8
	goto dV
dW:
	gf = 0
	goto dX
dK:
	m.StepsLeft = b - 1
	lb = Fn3250(m, bZ, bY, b0, 0, ax, 7)
	a = m.M
	b = m.StepsLeft
	lc = m.G1
	if lc == 1 {
		b3 = bY
		b4 = ax
		b5 = bZ
		b6 = b0
		b7 = 2
		goto e
	}
	aR = lb
	goto dL
dM:
	dx = ax
	goto dN
dO:
	if dx != 0 {
		b2 = aR
		goto w
	}
	if aR != 2 {
		b2 = aR
		goto w
	}
	lf = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	b1 = lf
	goto dP
dQ:
	m.StepsLeft = b - 1
	Fn3255(m, b1)
	a = m.M
	b = m.StepsLeft
	lh = m.G1
	if lh == 1 {
		b3 = b1
		b4 = dx
		b5 = bZ
		b6 = b0
		b7 = 3
		goto e
	}
	goto dR
dS:
	base.Wasm_trap_unreachable()
	for {
	}
dT:
	m.G0 = Y + 16
	if b2 == 2 {
		goto dY
	}
	gg = b2
dZ:
	gh = gg
	goto x
dY:
	gg = 1
	goto dZ
a5:
	b8 = bB
	goto a6
a7:
	if b8 != 0 {
		ab = X
		ce = as
		dG = b8
		x = Z
		C = w
		goto q
	}
	lw = base.B2i32(Z&1 == 0)
	if Z&1 == 0 {
		ab = X
		ce = as
		dG = lw
		x = Z
		C = w
		goto q
	}
	lx = *(*int32)(unsafe.Add(a, _consts[47]))
	gi = 1
	dy = X >> (uint(gi) % 32)
	dz = Z >> (uint(gi) % 32)
	ly = base.B2i32(dz < dy)
	if dz < dy {
		goto b
	}
	gj = dy
	gk = ly
	aa = dz
	aS = lx
	goto a8
ba:
	gm = 0
	gn = base.B2i32(o == gm)
	if gn == gm {
		goto d0
	}
	gp = gn
d1:
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = I
	dA = gp
	goto bb
d0:
	lA = base.B2i32(I == aa)
	if I == aa {
		goto b
	}
	gp = lA
	goto d1
bc:
	gq = 0
	lC = m.G1
	if lC == 2 {
		goto d2
	}
	dB = aS
	dC = 16893351
	aT = c
	gr = gq
d3:
	lL = m.G1
	if lL == 2 {
		goto d4
	}
	gs = gq
d5:
	lS = m.G1
	if lS == 0 {
		goto d6
	}
	dE = gr
d7:
	lU = m.G1
	gt = 0
	if base.B2i32(lU == gt)|base.B2i32(gs == gt) != 0 {
		goto d8
	}
	gu = aT
d9:
	lX = m.G1
	if lX == 0 {
		goto ea
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	mc = m.G1
	if mc == 1 {
		e = I
		f = o
		g = dA
		h = aa
		i = b9
		j = aS
		k = u
		l = p
		n = 11
		goto a
	}
	cc = gv
	goto bd
d2:
	lD = m.G2
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(lD))) = lF - 16
	lG = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(lG)))
	lH = *(*int32)(unsafe.Add(a, uint32(ca)))
	lI = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	lJ = *(*int32)(unsafe.Add(a, uint32(ca)+8))
	lK = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	dB = lH
	dC = lI
	aT = lJ
	gr = lK
	goto d3
eb:
	lY = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	*(*int32)(unsafe.Add(a, uint32(lZ))) = 0
	l5 = m.G2
	l6 = m.G2
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = l7 + 4
	l8 = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = dB
	*(*int32)(unsafe.Add(a, uint32(cb)+4)) = dC
	*(*int32)(unsafe.Add(a, uint32(cb)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(cb)+12)) = dE
	l9 = m.G2
	ma = m.G2
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	*(*int32)(unsafe.Add(a, uint32(l9))) = mb + 16
	gv = 0
	goto y
d4:
	lM = m.G2
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(lM))) = lO - 4
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	gs = lR
	goto d5
d6:
	lT = m.G0
	dD = lT - 16
	m.G0 = dD
	*(*int32)(unsafe.Add(a, uint32(dD)+12)) = aT
	dE = dD
	goto d7
d8:
	m.StepsLeft = b - 1
	lV = Fn7408(m, dB, dC, aT)
	a = m.M
	b = m.StepsLeft
	lW = m.G1
	if lW == 1 {
		goto eb
	}
	gu = lV
	goto d9
ea:
	m.G0 = dE + 16
	gv = gu
	goto y
be:
	m.StepsLeft = b - 1
	me = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, cc, al)
	a = m.M
	b = m.StepsLeft
	mf = m.G1
	if mf == 1 {
		e = I
		f = o
		g = cc
		h = aa
		i = b9
		j = aS
		k = u
		l = p
		n = 12
		goto a
	}
	dF = me
	goto bf
bg:
	if dF != 0 {
		goto b
	}
	cd = base.B2i32(I == aa)
	gw = I + 1
	gx = base.B2i32(cd == 0)
	if cd == 0 {
		I = gw
		gl = gx
		b9 = cd
		goto a9
	}
	gy = gw
	gz = gx
	gA = cd
	goto bh
bi:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = -1065345019
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = 18790481920
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 16903484
	mj = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = mj
	mk = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+78)) = uint16(mk)
	cf = c + 52
	goto bj
bk:
	m.StepsLeft = b - 1
	mm = Fn7498(m, cf)
	a = m.M
	b = m.StepsLeft
	mn = m.G1
	if mn == 1 {
		e = ab
		f = o
		g = ce
		h = cf
		i = x
		j = C
		k = u
		l = p
		n = 13
		goto a
	}
	dH = mm
	goto bl
bm:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = dH
	cg = c + 78
	ch = c + 52
	goto bn
bo:
	m.StepsLeft = b - 1
	mq = Fn7482(m, 18732848, ch, cg)
	a = m.M
	b = m.StepsLeft
	mr = m.G1
	if mr == 1 {
		e = ab
		f = o
		g = cg
		h = ch
		i = x
		j = C
		k = u
		l = p
		n = 14
		goto a
	}
	Q = mq
	goto bp
bq:
	gB = 1
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = p<<(uint(gB)%32) | gB
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = x
	if o != 0 {
		goto ec
	}
	gC = 138
ed:
	J = gC
	ci = c + 32
	goto br
ec:
	gC = 60
	goto ed
bs:
	gD = 1
	m.StepsLeft = b - 1
	mu = Fn8594(m, ab, J, gD, ci)
	a = m.M
	b = m.StepsLeft
	mv = m.G1
	if mv == gD {
		e = ab
		f = J
		g = ci
		h = Q
		i = x
		j = C
		k = u
		l = p
		n = 15
		goto a
	}
	cj = mu
	goto bt
bu:
	mx = base.B2i32(cj == 0)
	if cj == 0 {
		goto b
	}
	gE = mx
	goto bv
bx:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ac
	ck = c + 40
	goto by
bz:
	gG = 2
	mA = m.G1
	if mA == gG {
		goto ee
	}
	cl = gG
	dJ = ck
	dK = Q
ef:
	mI = m.G1
	mJ = m.G1
	if mJ == 2 {
		goto eg
	}
	gH = 0
eh:
	if base.B2i32(mI == 0)|base.B2i32(gH == 0) != 0 {
		goto ei
	}
	gJ = cl
ej:
	mS = m.G1
	if mS == 0 {
		goto ek
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	m2 = m.G1
	if m2 == 1 {
		e = ac
		f = J
		g = ck
		h = Q
		i = x
		j = C
		k = u
		l = p
		n = 16
		goto a
	}
	cm = gK
	goto bA
ee:
	mB = m.G2
	mC = m.G2
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	*(*int32)(unsafe.Add(a, uint32(mB))) = mD - 12
	mE = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(mE)))
	mF = *(*int32)(unsafe.Add(a, uint32(dI)))
	mG = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	mH = *(*int32)(unsafe.Add(a, uint32(dI)+8))
	cl = mF
	dJ = mG
	dK = mH
	goto ef
el:
	mT = m.G2
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	*(*int32)(unsafe.Add(a, uint32(mU))) = gI
	mV = m.G2
	mW = m.G2
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	*(*int32)(unsafe.Add(a, uint32(mV))) = mX + 4
	mY = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = cl
	*(*int32)(unsafe.Add(a, uint32(dL)+4)) = dJ
	*(*int32)(unsafe.Add(a, uint32(dL)+8)) = dK
	mZ = m.G2
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = m1 + 12
	gK = 0
	goto z
eg:
	mK = m.G2
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	*(*int32)(unsafe.Add(a, uint32(mK))) = mM - 4
	mN = m.G2
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	gH = mP
	goto eh
ei:
	gI = 0
	m.StepsLeft = b - 1
	mQ = Fn7404(m, cl, dJ, dK, gI)
	a = m.M
	b = m.StepsLeft
	mR = m.G1
	if mR == 1 {
		goto el
	}
	gJ = mQ
	goto ej
ek:
	gK = gJ
	goto z
bB:
	m.StepsLeft = b - 1
	m4 = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, cm, al)
	a = m.M
	b = m.StepsLeft
	m5 = m.G1
	if m5 == 1 {
		e = ac
		f = J
		g = cm
		h = Q
		i = x
		j = C
		k = u
		l = p
		n = 17
		goto a
	}
	cn = m4
	goto bC
bD:
	gL = m6
	goto bE
bF:
	dM = 0
	m8 = m.G1
	if m8 == 2 {
		goto em
	}
	cp = ac
	dN = C
	dO = dM
	dP = dM
en:
	nh = m.G1
	ni = m.G1
	if ni == 2 {
		goto eo
	}
	gM = dM
ep:
	if base.B2i32(nh == 0)|base.B2i32(gM == 0) != 0 {
		goto eq
	}
	gO = cp
er:
	nr = m.G1
	if nr == 0 {
		goto es
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	nB = m.G1
	if nB == 1 {
		e = ac
		f = J
		g = cn
		h = Q
		i = x
		j = C
		k = u
		l = p
		n = 18
		goto a
	}
	aU = gP
	goto bG
em:
	m9 = m.G2
	na = m.G2
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	*(*int32)(unsafe.Add(a, uint32(m9))) = nb - 16
	nc = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(nc)))
	nd = *(*int32)(unsafe.Add(a, uint32(co)))
	ne = *(*int32)(unsafe.Add(a, uint32(co)+4))
	nf = *(*int32)(unsafe.Add(a, uint32(co)+8))
	ng = *(*int32)(unsafe.Add(a, uint32(co)+12))
	cp = nd
	dN = ne
	dO = nf
	dP = ng
	goto en
et:
	ns = m.G2
	nt = *(*int32)(unsafe.Add(a, uint32(ns)))
	*(*int32)(unsafe.Add(a, uint32(nt))) = 0
	nu = m.G2
	nv = m.G2
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	*(*int32)(unsafe.Add(a, uint32(nu))) = nw + 4
	nx = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(nx)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cp
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = dN
	*(*int32)(unsafe.Add(a, uint32(cq)+8)) = dO
	*(*int32)(unsafe.Add(a, uint32(cq)+12)) = dP
	ny = m.G2
	nz = m.G2
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	*(*int32)(unsafe.Add(a, uint32(ny))) = nA + 16
	gP = 0
	goto A
eo:
	nj = m.G2
	nk = m.G2
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	*(*int32)(unsafe.Add(a, uint32(nj))) = nl - 4
	nm = m.G2
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	gM = no
	goto ep
eq:
	gN = 1
	m.StepsLeft = b - 1
	np = Fn8618(m, cp, dN, dO, dP, gN)
	a = m.M
	b = m.StepsLeft
	nq = m.G1
	if nq == gN {
		goto et
	}
	gO = np
	goto er
es:
	gP = gO
	goto A
bH:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = x
	cr = c + 16
	goto bI
bJ:
	gQ = 1
	m.StepsLeft = b - 1
	nE = Fn8594(m, aU, J, gQ, cr)
	a = m.M
	b = m.StepsLeft
	nF = m.G1
	if nF == gQ {
		e = aU
		f = J
		g = cr
		h = Q
		i = x
		j = C
		k = u
		l = p
		n = 19
		goto a
	}
	cs = nE
	goto bK
bL:
	gR = nG
	goto bM
bN:
	m.StepsLeft = b - 1
	nJ = Fn7609(m, q, r)
	a = m.M
	b = m.StepsLeft
	nK = m.G1
	if nK == 1 {
		e = ad
		f = s
		g = K
		h = ae
		i = r
		j = t
		k = R
		l = p
		n = 20
		goto a
	}
	az = nJ
	goto bO
bP:
	if 0 < az {
		goto b
	}
	gS = 0
	gT = base.B2i32(s == gS)
	if gT == gS {
		goto eu
	}
	gU = az
ev:
	dQ = gU
	ct = gT
	goto bQ
eu:
	nM = base.B2i32(az == 0)
	if az == 0 {
		goto b
	}
	gU = nM
	goto ev
bR:
	dR = 0
	nO = m.G1
	if nO == 2 {
		goto ew
	}
	cv = r
	dS = t
	dT = dR
	dU = dR
ex:
	nX = m.G1
	nY = m.G1
	if nY == 2 {
		goto ey
	}
	gV = dR
ez:
	if base.B2i32(nX == 0)|base.B2i32(gV == 0) != 0 {
		goto eA
	}
	gX = cv
eB:
	n7 = m.G1
	if n7 == 0 {
		goto eC
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	oh = m.G1
	if oh == 1 {
		e = dQ
		f = s
		g = K
		h = ct
		i = r
		j = t
		k = R
		l = p
		n = 21
		goto a
	}
	L = gY
	goto bS
ew:
	nP = m.G2
	nQ = m.G2
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	*(*int32)(unsafe.Add(a, uint32(nP))) = nR - 16
	nS = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(nS)))
	nT = *(*int32)(unsafe.Add(a, uint32(cu)))
	nU = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	nV = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	nW = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	cv = nT
	dS = nU
	dT = nV
	dU = nW
	goto ex
eD:
	n8 = m.G2
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	*(*int32)(unsafe.Add(a, uint32(n9))) = 0
	oa = m.G2
	ob = m.G2
	oc = *(*int32)(unsafe.Add(a, uint32(ob)))
	*(*int32)(unsafe.Add(a, uint32(oa))) = oc + 4
	od = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(od)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cv
	*(*int32)(unsafe.Add(a, uint32(cw)+4)) = dS
	*(*int32)(unsafe.Add(a, uint32(cw)+8)) = dT
	*(*int32)(unsafe.Add(a, uint32(cw)+12)) = dU
	oe = m.G2
	of = m.G2
	og = *(*int32)(unsafe.Add(a, uint32(of)))
	*(*int32)(unsafe.Add(a, uint32(oe))) = og + 16
	gY = 0
	goto B
ey:
	nZ = m.G2
	n0 = m.G2
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	*(*int32)(unsafe.Add(a, uint32(nZ))) = n1 - 4
	n2 = m.G2
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	gV = n4
	goto ez
eA:
	gW = 1
	m.StepsLeft = b - 1
	n5 = Fn8618(m, cv, dS, dT, dU, gW)
	a = m.M
	b = m.StepsLeft
	n6 = m.G1
	if n6 == gW {
		goto eD
	}
	gX = n5
	goto eB
eC:
	gY = gX
	goto B
bT:
	oj = *(*int32)(unsafe.Add(a, _consts[0]))
	cx = oj
	goto bU
bV:
	m.StepsLeft = b - 1
	ol = Fn7526(m, cx, q)
	a = m.M
	b = m.StepsLeft
	om = m.G1
	if om == 1 {
		e = cx
		f = s
		g = K
		h = ct
		i = r
		j = t
		k = L
		l = p
		n = 22
		goto a
	}
	gZ = ol
	goto bW
bY:
	cy = 0
	oo = m.G1
	if oo == 2 {
		goto eE
	}
	af = G
	y = L
	g0 = cy
	g1 = cy
	cz = cy
eF:
	oy = m.G1
	if oy == 2 {
		goto eG
	}
	cA = cy
eH:
	oF = m.G1
	if oF == 0 {
		goto eI
	}
	dW = g0
	aX = g1
eJ:
	oG = m.G1
	if oG == 0 {
		goto eK
	}
	cB = dW
eL:
	oH = m.G1
	if oH == 0 {
		goto eM
	}
	dY = cB
eN:
	oI = m.G1
	g5 = 0
	if base.B2i32(oI == g5)|base.B2i32(cA == g5) != 0 {
		goto eO
	}
	cC = dY
eP:
	oL = m.G1
	if oL|cC == 0 {
		goto eQ
	}
	oM = m.G1
	if base.B2i32(oM == 0)|base.B2i32(cA == 1) != 0 {
		goto eR
	}
	dZ = af
eS:
	oP = m.G1
	if oP == 0 {
		goto eT
	}
	aA = dZ
	g7 = cC
eU:
	oQ = m.G1
	if oQ == 0 {
		goto eV
	}
	cD = g7
	d1 = aX
	d2 = cz
eW:
	oS = m.G1
	if base.B2i32(oS == 0)|base.B2i32(cA == 2) != 0 {
		goto eX
	}
	hb = d1
eY:
	oV = m.G1
	if oV == 0 {
		goto eZ
	}
	hf = cD
e0:
	aY = hf
f:
	o1 = m.G1
	if o1 == 0 {
		goto e1
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	pb = m.G1
	if pb == 1 {
		e = G
		f = s
		g = aV
		h = dV
		i = r
		j = t
		k = L
		l = p
		n = 23
		goto a
	}
	cF = cE
	goto bZ
eE:
	op = m.G2
	oq = m.G2
	or = *(*int32)(unsafe.Add(a, uint32(oq)))
	*(*int32)(unsafe.Add(a, uint32(op))) = or - 20
	os = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(os)))
	ot = *(*int32)(unsafe.Add(a, uint32(aW)))
	ou = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	ov = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	ow = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	ox = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	af = ot
	y = ox
	g0 = ou
	g1 = ov
	cz = ow
	goto eF
l:
	o2 = m.G2
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	*(*int32)(unsafe.Add(a, uint32(o3))) = d9
	o4 = m.G2
	o5 = m.G2
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)))
	*(*int32)(unsafe.Add(a, uint32(o4))) = o6 + 4
	o7 = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(o7)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = d5
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = d6
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = d7
	*(*int32)(unsafe.Add(a, uint32(aZ)+16)) = d8
	o8 = m.G2
	o9 = m.G2
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	*(*int32)(unsafe.Add(a, uint32(o8))) = pa + 20
	cE = 0
	goto g
eG:
	oz = m.G2
	oA = m.G2
	oB = *(*int32)(unsafe.Add(a, uint32(oA)))
	*(*int32)(unsafe.Add(a, uint32(oz))) = oB - 4
	oC = m.G2
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	oE = *(*int32)(unsafe.Add(a, uint32(oD)))
	cA = oE
	goto eH
eI:
	dW = 6
	aX = base.B2i32(af == y)
	goto eJ
eK:
	if aX != 0 {
		aY = dW
		goto f
	}
	cB = base.B2i32(y == 0)
	goto eL
eM:
	if cB != 0 {
		dX = cB
		goto C
	}
	g2 = y & 3
	if g2 != 0 {
		dX = g2
		goto C
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(y)))
	g4 = base.B2i32(g3&31 == 5)
	if g3&31 == 5 {
		aA = af
		g7 = g4
		goto eU
	}
	dX = g4
C:
	dY = dX
	goto eN
eO:
	m.StepsLeft = b - 1
	oJ = Fn8703(m, y, 3377)
	a = m.M
	b = m.StepsLeft
	oK = m.G1
	if oK == 1 {
		d5 = af
		d6 = dY
		d7 = aX
		d8 = cz
		d9 = 0
		goto l
	}
	cC = oJ
	goto eP
eQ:
	cE = 0
	goto g
eR:
	m.StepsLeft = b - 1
	oN = Fn3092(m, y, af)
	a = m.M
	b = m.StepsLeft
	g6 = 1
	oO = m.G1
	if oO == g6 {
		d5 = af
		d6 = cC
		d7 = aX
		d8 = cz
		d9 = g6
		goto l
	}
	dZ = oN
	goto eS
eT:
	cE = dZ
	goto g
eV:
	g8 = 0
	g9 = 12
	d0 = *(*int32)(unsafe.Add(a, uint32(aA+g9)))
	ha = *(*int32)(unsafe.Add(a, uint32(y+g9)))
	oR = base.B2i32(d0 != ha)
	if d0 != ha {
		aY = g8
		goto f
	}
	cD = g8
	d1 = oR
	d2 = d0
	goto eW
eX:
	m.StepsLeft = b - 1
	oT = Fn7608(m, aA, y)
	a = m.M
	b = m.StepsLeft
	oU = m.G1
	if oU == 1 {
		d5 = aA
		d6 = cD
		d7 = d1
		d8 = d2
		d9 = 2
		goto l
	}
	hb = oT
	goto eY
eZ:
	if hb == 0 {
		aY = cD
		goto f
	}
	hc = aA + 16
	oW = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+1)))
	if oW&32 != 0 {
		goto e2
	}
	d3 = hc
e3:
	hd = y + 16
	oY = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if oY&32 != 0 {
		goto e4
	}
	d4 = hd
e5:
	if d4 == d3 {
		aY = 6
		goto f
	}
	m.StepsLeft = b - 1
	o0 = Fn9625(m, d3, d4, d2)
	a = m.M
	b = m.StepsLeft
	if o0 != 0 {
		goto e6
	}
	he = 6
e7:
	hf = he
	goto e0
e2:
	oX = *(*int32)(unsafe.Add(a, uint32(hc)))
	d3 = oX
	goto e3
e4:
	oZ = *(*int32)(unsafe.Add(a, uint32(hd)))
	d4 = oZ
	goto e5
e6:
	he = 0
	goto e7
e1:
	cE = aY
	goto g
b0:
	hg = pc
	goto b1
b2:
	if s != 0 {
		eo = aV
		ep = cF
		goto b9
	}
	cG = 2
	goto b3
b4:
	cH = 0
	pf = m.G1
	if pf == 2 {
		goto e8
	}
	ag = G
	z = r
	hh = cH
	hi = cH
	cI = cH
e9:
	pp = m.G1
	if pp == 2 {
		goto fa
	}
	cJ = cH
fb:
	pw = m.G1
	if pw == 0 {
		goto fc
	}
	ea = hh
	a1 = hi
fd:
	px = m.G1
	if px == 0 {
		goto fe
	}
	cK = ea
ff:
	py = m.G1
	if py == 0 {
		goto fg
	}
	ec = cK
fh:
	pz = m.G1
	hm = 0
	if base.B2i32(pz == hm)|base.B2i32(cJ == hm) != 0 {
		goto fi
	}
	cL = ec
fj:
	pC = m.G1
	if pC|cL == 0 {
		goto fk
	}
	pD = m.G1
	if base.B2i32(pD == 0)|base.B2i32(cJ == 1) != 0 {
		goto fl
	}
	ed = ag
fm:
	pG = m.G1
	if pG == 0 {
		goto fn
	}
	aB = ed
	ho = cL
fo:
	pH = m.G1
	if pH == 0 {
		goto fp
	}
	cM = ho
	ef = a1
	eg = cI
fq:
	pJ = m.G1
	if base.B2i32(pJ == 0)|base.B2i32(cJ == 2) != 0 {
		goto fr
	}
	hs = ef
fs:
	pM = m.G1
	if pM == 0 {
		goto ft
	}
	hw = cM
fu:
	a2 = hw
h:
	pS = m.G1
	if pS == 0 {
		goto fv
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	p2 = m.G1
	if p2 == 1 {
		e = G
		f = s
		g = aV
		h = cG
		i = r
		j = t
		k = L
		l = p
		n = 24
		goto a
	}
	cO = cN
	goto b5
e8:
	pg = m.G2
	ph = m.G2
	pi = *(*int32)(unsafe.Add(a, uint32(ph)))
	*(*int32)(unsafe.Add(a, uint32(pg))) = pi - 20
	pj = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(pj)))
	pk = *(*int32)(unsafe.Add(a, uint32(a0)))
	pl = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	pm = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	pn = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	po = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	ag = pk
	z = po
	hh = pl
	hi = pm
	cI = pn
	goto e9
m:
	pT = m.G2
	pU = *(*int32)(unsafe.Add(a, uint32(pT)))
	*(*int32)(unsafe.Add(a, uint32(pU))) = en
	pV = m.G2
	pW = m.G2
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	*(*int32)(unsafe.Add(a, uint32(pV))) = pX + 4
	pY = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(pY)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = ej
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = ek
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = el
	*(*int32)(unsafe.Add(a, uint32(a3)+16)) = em
	pZ = m.G2
	p0 = m.G2
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)))
	*(*int32)(unsafe.Add(a, uint32(pZ))) = p1 + 20
	cN = 0
	goto i
fa:
	pq = m.G2
	pr = m.G2
	ps = *(*int32)(unsafe.Add(a, uint32(pr)))
	*(*int32)(unsafe.Add(a, uint32(pq))) = ps - 4
	pt = m.G2
	pu = *(*int32)(unsafe.Add(a, uint32(pt)))
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	cJ = pv
	goto fb
fc:
	ea = 6
	a1 = base.B2i32(ag == z)
	goto fd
fe:
	if a1 != 0 {
		a2 = ea
		goto h
	}
	cK = base.B2i32(z == 0)
	goto ff
fg:
	if cK != 0 {
		eb = cK
		goto D
	}
	hj = z & 3
	if hj != 0 {
		eb = hj
		goto D
	}
	hk = *(*int32)(unsafe.Add(a, uint32(z)))
	hl = base.B2i32(hk&31 == 5)
	if hk&31 == 5 {
		aB = ag
		ho = hl
		goto fo
	}
	eb = hl
D:
	ec = eb
	goto fh
fi:
	m.StepsLeft = b - 1
	pA = Fn8703(m, z, 3377)
	a = m.M
	b = m.StepsLeft
	pB = m.G1
	if pB == 1 {
		ej = ag
		ek = ec
		el = a1
		em = cI
		en = 0
		goto m
	}
	cL = pA
	goto fj
fk:
	cN = 0
	goto i
fl:
	m.StepsLeft = b - 1
	pE = Fn3092(m, z, ag)
	a = m.M
	b = m.StepsLeft
	hn = 1
	pF = m.G1
	if pF == hn {
		ej = ag
		ek = cL
		el = a1
		em = cI
		en = hn
		goto m
	}
	ed = pE
	goto fm
fn:
	cN = ed
	goto i
fp:
	hp = 0
	hq = 12
	ee = *(*int32)(unsafe.Add(a, uint32(aB+hq)))
	hr = *(*int32)(unsafe.Add(a, uint32(z+hq)))
	pI = base.B2i32(ee != hr)
	if ee != hr {
		a2 = hp
		goto h
	}
	cM = hp
	ef = pI
	eg = ee
	goto fq
fr:
	m.StepsLeft = b - 1
	pK = Fn7608(m, aB, z)
	a = m.M
	b = m.StepsLeft
	pL = m.G1
	if pL == 1 {
		ej = aB
		ek = cM
		el = ef
		em = eg
		en = 2
		goto m
	}
	hs = pK
	goto fs
ft:
	if hs == 0 {
		a2 = cM
		goto h
	}
	ht = aB + 16
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+1)))
	if pN&32 != 0 {
		goto fw
	}
	eh = ht
fx:
	hu = z + 16
	pP = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if pP&32 != 0 {
		goto fy
	}
	ei = hu
fz:
	if ei == eh {
		a2 = 6
		goto h
	}
	m.StepsLeft = b - 1
	pR = Fn9625(m, eh, ei, eg)
	a = m.M
	b = m.StepsLeft
	if pR != 0 {
		goto fA
	}
	hv = 6
fB:
	hw = hv
	goto fu
fw:
	pO = *(*int32)(unsafe.Add(a, uint32(ht)))
	eh = pO
	goto fx
fy:
	pQ = *(*int32)(unsafe.Add(a, uint32(hu)))
	ei = pQ
	goto fz
fA:
	hv = 0
	goto fB
fv:
	cN = a2
	goto i
b6:
	hx = p3
	goto b7
ca:
	eq = 0
	p5 = m.G1
	if p5 == 2 {
		goto fC
	}
	cQ = G
	er = t
	es = eq
	et = eq
fD:
	qe = m.G1
	qf = m.G1
	if qf == 2 {
		goto fE
	}
	hy = eq
fF:
	if base.B2i32(qe == 0)|base.B2i32(hy == 0) != 0 {
		goto fG
	}
	hA = cQ
fH:
	qo = m.G1
	if qo == 0 {
		goto fI
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	qy = m.G1
	if qy == 1 {
		e = G
		f = s
		g = eo
		h = ep
		i = r
		j = t
		k = L
		l = p
		n = 25
		goto a
	}
	hC = hB
	goto cb
fC:
	p6 = m.G2
	p7 = m.G2
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)))
	*(*int32)(unsafe.Add(a, uint32(p6))) = p8 - 16
	p9 = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(p9)))
	qa = *(*int32)(unsafe.Add(a, uint32(cP)))
	qb = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	qc = *(*int32)(unsafe.Add(a, uint32(cP)+8))
	qd = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	cQ = qa
	er = qb
	es = qc
	et = qd
	goto fD
fJ:
	qp = m.G2
	qq = *(*int32)(unsafe.Add(a, uint32(qp)))
	*(*int32)(unsafe.Add(a, uint32(qq))) = 0
	qr = m.G2
	qs = m.G2
	qt = *(*int32)(unsafe.Add(a, uint32(qs)))
	*(*int32)(unsafe.Add(a, uint32(qr))) = qt + 4
	qu = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(qu)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cQ
	*(*int32)(unsafe.Add(a, uint32(cR)+4)) = er
	*(*int32)(unsafe.Add(a, uint32(cR)+8)) = es
	*(*int32)(unsafe.Add(a, uint32(cR)+12)) = et
	qv = m.G2
	qw = m.G2
	qx = *(*int32)(unsafe.Add(a, uint32(qw)))
	*(*int32)(unsafe.Add(a, uint32(qv))) = qx + 16
	hB = 0
	goto E
fE:
	qg = m.G2
	qh = m.G2
	qi = *(*int32)(unsafe.Add(a, uint32(qh)))
	*(*int32)(unsafe.Add(a, uint32(qg))) = qi - 4
	qj = m.G2
	qk = *(*int32)(unsafe.Add(a, uint32(qj)))
	ql = *(*int32)(unsafe.Add(a, uint32(qk)))
	hy = ql
	goto fF
fG:
	hz = 1
	m.StepsLeft = b - 1
	qm = Fn8618(m, cQ, er, es, et, hz)
	a = m.M
	b = m.StepsLeft
	qn = m.G1
	if qn == hz {
		goto fJ
	}
	hA = qm
	goto fH
fI:
	hB = hA
	goto E
cc:
	m.StepsLeft = b - 1
	qA = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, G, al)
	a = m.M
	b = m.StepsLeft
	qB = m.G1
	if qB == 1 {
		e = G
		f = s
		g = cS
		h = ah
		i = r
		j = t
		k = L
		l = p
		n = 26
		goto a
	}
	eu = qA
	goto cd
ce:
	if eu != 0 {
		goto b
	}
	if ah == 2 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ah
	ai = ah
	cT = base.B2i32(ah == 0)
	goto cf
cg:
	if cT != 0 {
		ev = cT
		goto F
	}
	hD = ai & 3
	if hD != 0 {
		ev = hD
		goto F
	}
	hE = *(*int32)(unsafe.Add(a, uint32(ai)))
	hF = base.B2i32(hE&31 == 5)
	if hE&31 == 5 {
		a4 = ai
		hG = hF
		goto cm
	}
	ev = hF
F:
	ew = ev
	goto ch
ci:
	m.StepsLeft = b - 1
	qF = Fn6063(m, ai, 5, 16860276, 3377)
	a = m.M
	b = m.StepsLeft
	qG = m.G1
	if qG == 1 {
		e = ai
		f = s
		g = cS
		h = ew
		i = r
		j = t
		k = L
		l = p
		n = 27
		goto a
	}
	ex = qF
	goto cj
ck:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ex
	goto cl
cn:
	cU = hG
	goto co
cp:
	hH = qI
	goto cq
cr:
	qK = m.G1
	if base.B2i32(qK == 0)|base.B2i32(d == 28) != 0 {
		goto fK
	}
	hY = cU
fL:
	rz = m.G1
	if hY != 0 {
		goto fM
	}
	hZ = 1
fN:
	if hZ == 0 {
		goto b
	}
	goto cs
fK:
	cV = 0
	qL = m.G1
	if qL == 2 {
		goto fO
	}
	aj = a4
	A = r
	hI = cV
	hJ = cV
	cW = cV
fP:
	qV = m.G1
	if qV == 2 {
		goto fQ
	}
	cX = cV
fR:
	q2 = m.G1
	if q2 == 0 {
		goto fS
	}
	ey = hI
	a6 = hJ
fT:
	q3 = m.G1
	if q3 == 0 {
		goto fU
	}
	cY = ey
fV:
	q4 = m.G1
	if q4 == 0 {
		goto fW
	}
	eA = cY
fX:
	q5 = m.G1
	hN = 0
	if base.B2i32(q5 == hN)|base.B2i32(cX == hN) != 0 {
		goto fY
	}
	cZ = eA
fZ:
	q8 = m.G1
	if q8|cZ == 0 {
		goto f0
	}
	q9 = m.G1
	if base.B2i32(q9 == 0)|base.B2i32(cX == 1) != 0 {
		goto f1
	}
	eB = aj
f2:
	rc = m.G1
	if rc == 0 {
		goto f3
	}
	aC = eB
	hP = cZ
f4:
	rd = m.G1
	if rd == 0 {
		goto f5
	}
	c0 = hP
	eD = a6
	eE = cW
f6:
	rf = m.G1
	if base.B2i32(rf == 0)|base.B2i32(cX == 2) != 0 {
		goto f7
	}
	hT = eD
f8:
	ri = m.G1
	if ri == 0 {
		goto f9
	}
	hX = c0
ga:
	a7 = hX
j:
	ro = m.G1
	if ro == 0 {
		goto gb
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ry = m.G1
	if ry == 1 {
		e = a4
		f = s
		g = cS
		h = cU
		i = r
		j = t
		k = L
		l = p
		n = 28
		goto a
	}
	hY = c1
	goto fL
fO:
	qM = m.G2
	qN = m.G2
	qO = *(*int32)(unsafe.Add(a, uint32(qN)))
	*(*int32)(unsafe.Add(a, uint32(qM))) = qO - 20
	qP = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(qP)))
	qQ = *(*int32)(unsafe.Add(a, uint32(a5)))
	qR = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	qS = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	qT = *(*int32)(unsafe.Add(a, uint32(a5)+16))
	qU = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	aj = qQ
	A = qU
	hI = qR
	hJ = qS
	cW = qT
	goto fP
n:
	rp = m.G2
	rq = *(*int32)(unsafe.Add(a, uint32(rp)))
	*(*int32)(unsafe.Add(a, uint32(rq))) = eL
	rr = m.G2
	rs = m.G2
	rt = *(*int32)(unsafe.Add(a, uint32(rs)))
	*(*int32)(unsafe.Add(a, uint32(rr))) = rt + 4
	ru = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(ru)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = eH
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = eI
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = eJ
	*(*int32)(unsafe.Add(a, uint32(a8)+16)) = eK
	rv = m.G2
	rw = m.G2
	rx = *(*int32)(unsafe.Add(a, uint32(rw)))
	*(*int32)(unsafe.Add(a, uint32(rv))) = rx + 20
	c1 = 0
	goto k
fQ:
	qW = m.G2
	qX = m.G2
	qY = *(*int32)(unsafe.Add(a, uint32(qX)))
	*(*int32)(unsafe.Add(a, uint32(qW))) = qY - 4
	qZ = m.G2
	q0 = *(*int32)(unsafe.Add(a, uint32(qZ)))
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)))
	cX = q1
	goto fR
fS:
	ey = 6
	a6 = base.B2i32(aj == A)
	goto fT
fU:
	if a6 != 0 {
		a7 = ey
		goto j
	}
	cY = base.B2i32(A == 0)
	goto fV
fW:
	if cY != 0 {
		ez = cY
		goto G
	}
	hK = A & 3
	if hK != 0 {
		ez = hK
		goto G
	}
	hL = *(*int32)(unsafe.Add(a, uint32(A)))
	hM = base.B2i32(hL&31 == 5)
	if hL&31 == 5 {
		aC = aj
		hP = hM
		goto f4
	}
	ez = hM
G:
	eA = ez
	goto fX
fY:
	m.StepsLeft = b - 1
	q6 = Fn8703(m, A, 3377)
	a = m.M
	b = m.StepsLeft
	q7 = m.G1
	if q7 == 1 {
		eH = aj
		eI = eA
		eJ = a6
		eK = cW
		eL = 0
		goto n
	}
	cZ = q6
	goto fZ
f0:
	c1 = 0
	goto k
f1:
	m.StepsLeft = b - 1
	ra = Fn3092(m, A, aj)
	a = m.M
	b = m.StepsLeft
	hO = 1
	rb = m.G1
	if rb == hO {
		eH = aj
		eI = cZ
		eJ = a6
		eK = cW
		eL = hO
		goto n
	}
	eB = ra
	goto f2
f3:
	c1 = eB
	goto k
f5:
	hQ = 0
	hR = 12
	eC = *(*int32)(unsafe.Add(a, uint32(aC+hR)))
	hS = *(*int32)(unsafe.Add(a, uint32(A+hR)))
	re = base.B2i32(eC != hS)
	if eC != hS {
		a7 = hQ
		goto j
	}
	c0 = hQ
	eD = re
	eE = eC
	goto f6
f7:
	m.StepsLeft = b - 1
	rg = Fn7608(m, aC, A)
	a = m.M
	b = m.StepsLeft
	rh = m.G1
	if rh == 1 {
		eH = aC
		eI = c0
		eJ = eD
		eK = eE
		eL = 2
		goto n
	}
	hT = rg
	goto f8
f9:
	if hT == 0 {
		a7 = c0
		goto j
	}
	hU = aC + 16
	rj = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+1)))
	if rj&32 != 0 {
		goto gc
	}
	eF = hU
gd:
	hV = A + 16
	rl = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	if rl&32 != 0 {
		goto ge
	}
	eG = hV
gf:
	if eG == eF {
		a7 = 6
		goto j
	}
	m.StepsLeft = b - 1
	rn = Fn9625(m, eF, eG, eE)
	a = m.M
	b = m.StepsLeft
	if rn != 0 {
		goto gg
	}
	hW = 6
gh:
	hX = hW
	goto ga
gc:
	rk = *(*int32)(unsafe.Add(a, uint32(hU)))
	eF = rk
	goto gd
ge:
	rm = *(*int32)(unsafe.Add(a, uint32(hV)))
	eG = rm
	goto gf
gg:
	hW = 0
	goto gh
gb:
	c1 = a7
	goto k
fM:
	hZ = rz
	goto fN
ct:
	eM = *(*int32)(unsafe.Add(a, uint32(a4+12)))
	if eM == 0 {
		goto b
	}
	eN = *(*int32)(unsafe.Add(a, uint32(r+12)))
	rB = base.B2i32(eM <= eN)
	if eM <= eN {
		G = a4
		aV = eN
		dV = rB
		goto bX
	}
	goto b
cu:
	m.G0 = c + 80
	m.StepsLeft = b
	return q
}
func Fn8250(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if bk == 18079216 {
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
	Fn3988(m, aG, 18079216)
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
	Fn3989(m, K, 16876733)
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
	kp = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	kq = Fn6026(m, K)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aE))) = kq
	dd = kp
	goto c6
c7:
	m.StepsLeft = b - 1
	Fn3962(m, dd, 16994321, aE)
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
	kG = Fn8191(m, bm, aL)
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
	k1 = *(*int32)(unsafe.Add(a, _consts[48]))
	bq = k1
	br = f9 ^ aN - f9
	goto dl
dm:
	dn = 1
	m.StepsLeft = b - 1
	k3 = Fn3221(m, bq, dn, dn)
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
	ly = *(*int32)(unsafe.Add(a, _consts[43]))
	ds = ly
	goto dz
dA:
	gi = 0
	m.StepsLeft = b - 1
	Fn3962(m, ds, 16829442, gi)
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
	md = Fn5888(m, al, Z)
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
	mk = Fn3283(m, G, Z)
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
	Fn5852(m, bw, bx)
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
	mu = Fn8594(m, by, 45, gr, A)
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
	m4 = Fn5888(m, am, aa)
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
	nb = Fn3283(m, H, aa)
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
	Fn5852(m, bG, bH)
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
	nl = Fn8594(m, bI, 45, gB, B)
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
	Fn8269(m, bO, 3, bP, bQ)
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
	nW = *(*int32)(unsafe.Add(a, _consts[48]))
	bT = nW
	bU = gR ^ aW - gR
	goto eC
eD:
	dK = 1
	m.StepsLeft = b - 1
	nY = Fn3221(m, bT, dK, dK)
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
	of = Fn8594(m, bV, 43, gZ, bW)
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
	oK = Fn6067(m, bZ)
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
	po = *(*int32)(unsafe.Add(a, _consts[6]))
	pp = *(*int32)(unsafe.Add(a, _consts[0]))
	d1 = pp
	d2 = po
	goto fp
fq:
	m.StepsLeft = b - 1
	pr = Fn7496(m, d1, b5, d0, d2)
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
	p6 = Fn6067(m, a2)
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
	qc = Fn3241(m, el, b8, ek, d4, d5, d6, d7, d8)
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
	qJ = *(*int32)(unsafe.Add(a, _consts[6]))
	qK = *(*int32)(unsafe.Add(a, _consts[0]))
	es = qK
	et = qJ
	goto fU
fV:
	m.StepsLeft = b - 1
	qM = Fn7496(m, es, cb, er, et)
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
	Fn8478(m, s, e)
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
	rh = Fn3092(m, ce, eu)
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
	ry = *(*int32)(unsafe.Add(a, _consts[49]))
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
	Fn8467(m, cj)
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
	rS = Fn8470(m, cj, ew, ck)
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
	r7 = *(*int32)(unsafe.Add(a, _consts[50]))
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
	Fn8467(m, cm)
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
	sr = Fn8470(m, cm, eA, cn)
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
	sG = *(*int32)(unsafe.Add(a, _consts[49]))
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
	Fn8467(m, cq)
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
	s0 = Fn8470(m, cq, eF, cr)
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
	te = *(*int32)(unsafe.Add(a, _consts[50]))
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
	Fn8467(m, ct)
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
	ty = Fn8470(m, ct, eJ, cu)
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
	tP = *(*int32)(unsafe.Add(a, _consts[51]))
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
	t8 = *(*int32)(unsafe.Add(a, _consts[6]))
	t9 = *(*int32)(unsafe.Add(a, _consts[0]))
	eQ = t9
	eR = t8
	goto gP
gQ:
	m.StepsLeft = b - 1
	ub = Fn7496(m, eQ, cA, eP, eR)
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
	Fn8467(m, cD)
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
	uH = Fn8470(m, cD, eT, cE)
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
	if cH == 18079216 {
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
	Fn3988(m, bd, 18079216)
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
	Fn3989(m, P, 16876733)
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
	vu = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	vv = Fn6026(m, P)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bb))) = vv
	e0 = vu
	goto hn
ho:
	m.StepsLeft = b - 1
	Fn3962(m, e0, 16994321, bb)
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
	vO = Fn8184(m, e)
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
	vS = Fn8201(m, e)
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
	vW = Fn8202(m, e)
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
	Fn8269(m, af, 3, cM, ag)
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
	wl = Fn3092(m, cO, e9)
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
	wR = Fn6070(m, cR, i0, i1)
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
	w6 = *(*int32)(unsafe.Add(a, _consts[52]))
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
	Fn8467(m, cU)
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
	xq = Fn8470(m, cU, fc, cV)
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
	xZ = Fn8618(m, c1, fj, fk, fl, ji)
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
	yd = *(*int32)(unsafe.Add(a, _consts[53]))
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
	Fn8467(m, c5)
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
	yx = Fn8470(m, c5, fn, c6)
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
	Fn8570(m, c7, 0, jr)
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
	js = 16862302
ib:
	*(*int32)(unsafe.Add(a, uint32(c))) = js
	yP = *(*int32)(unsafe.Add(a, _consts[7]))
	fF = yP
	goto at
ia:
	js = 16849047
	goto ib
au:
	m.StepsLeft = b - 1
	Fn3962(m, fF, 16935247, c)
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
func Fn8256(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, iF, iG, iH, iI, iJ, E, iK, iL, iM, iN, iO, iP, iQ, iR, iS int32
	var iT, iU, iV, d, y, w, fM, fN, d0, fO, d1, d2, br, fP, d3, iW int32
	var iX, iY, iZ, i0, i1, i2, f, i3, i4, fQ, d4, fR, fS, i5, d5, i6 int32
	var fT, fU, bs, d6, d7, L, d8, i7, i8, fV, i9, ja, jb, jc, jd, je int32
	var fW, fX, jf, aN, d9, jg, ea, aO, jh, eb, aP, ji, ec, aQ, jj, ed int32
	var aR, jk, ee, bt, ef, jl, fY, fZ, f0, f1, f2, f3, f4, f5, eg, bu int32
	var V, B, u, c, e, x, aS, ab, jm, f6, f7, f8, eh, jn, f9, bv int32
	var jo, jp, jq, jr, js, am, jt, ju, jv, jw, jx, jy, ei, an, bw, ga int32
	var bx, by, jz, jA, jB, jC, jD, jE, jF, aT, jG, jH, bz, bA, ac, jI int32
	var gb, jJ, jK, gc, jL, jM, bB, jN, gd, jO, jP, ej, ge, jQ, jR, gf int32
	var gg, jS, bC, bD, bE, jT, jU, jV, aU, jW, ek, jX, jY, bF, jZ, j0 int32
	var j1, bG, j2, gh, bH, bI, bJ, bK, bL, j3, j4, j5, j6, j7, j8, ao int32
	var j9, ka, kb, gi, kc, el, kd, aV, ke, kf, gj, kg, gk, em, kh, aW int32
	var bM, ki, gl, kj, kk, kl, en, km, gm, gn, gp, gq, eo, kn, ep, ko int32
	var gr, ad, eq, N, ap, kp, bN, kq, gs, gt, gu, er, kr, bO, ks, kt int32
	var ku, kv, kw, aq, kx, ky, kz, kA, kB, kC, es, ar, bP, gv, bQ, bR int32
	var kD, kE, kF, kG, kH, kI, kJ, aX, kK, kL, bS, bT, ae, kM, gw, kN int32
	var kO, gx, kP, kQ, bU, kR, gy, kS, kT, et, gz, kU, kV, gA, gB, kW int32
	var bV, bW, bX, kX, kY, kZ, aY, k0, eu, k1, k2, bY, k3, k4, k5, bZ int32
	var k6, gC, b0, b1, b2, b3, b4, k7, k8, k9, la, lb, lc, as, ld, le int32
	var lf, gD, lg, gE, b5, W, lh, aZ, li, lj, lk, ll, gF, a0, lm, ln int32
	var gG, gH, ev, ew, v, lo, gI, ex, lp, lq, lr, gJ, b6, at, au, ls int32
	var b7, lt, gK, gL, gM, ey, lu, b8, lv, lw, lx, ly, lz, av, lA, lB int32
	var lC, lD, lE, lF, ez, aw, b9, gN, ca, cb, lG, lH, lI, lJ, lK, lL int32
	var lM, a1, lN, lO, cc, cd, af, lP, gO, lQ, lR, gP, lS, lT, ce, lU int32
	var gQ, lV, lW, eA, gR, lX, lY, gS, gT, lZ, cf, cg, ch, l3, l4, l5 int32
	var a2, l6, eB, l7, l8, ci, l9, ma, mb, cj, mc, gU, ck, cl, cm, cn int32
	var co, md, me, mf, mg, mh, mi, ax, mj, mk, ml, gV, mm, gW, cp, Q int32
	var mn, cq, mo, mp, mq, mr, gX, ay, ms, gY, gZ, g0, g1, eC, A, g2 int32
	var mt, eD, mu, g3, X, a3, z, mv, cr, mw, g4, g5, g6, eE, mx, cs int32
	var my, mz, mA, mB, mC, az, mD, mE, mF, mG, mH, mI, eF, aA, ct, g7 int32
	var cu, cv, mJ, mK, mL, mM, mN, mO, mP, a4, mQ, mR, cw, cx, ag, mS int32
	var g8, mT, mU, g9, mV, mW, cy, mX, ha, mY, mZ, eG, hb, m0, m1, hc int32
	var hd, m2, cz, cA, cB, m3, m4, m5, a5, m6, eH, m7, m8, cC, m9, na int32
	var nb, cD, nc, he, cE, cF, cG, cH, cI, nd, ne, nf, ng, nh, ni, aB int32
	var nj, nk, nl, hf, nm, hg, cJ, R, nn, a6, no, np, nq, nr, hh, a7 int32
	var ns, nt, hi, hj, C, D, F, nu, cK, nv, nw, eI, aC, nx, cL, ny int32
	var hk, hl, hm, eJ, nz, cM, nA, nB, nC, nD, nE, aD, nF, nG, nH, nI int32
	var nJ, nK, eK, aE, cN, hn, cO, cP, nL, nM, nN, nO, nP, nQ, nR, a8 int32
	var nS, nT, cQ, cR, ah, nU, ho, nV, nW, hp, nX, nY, cS, nZ, hq, n0 int32
	var n1, eL, hr, n2, n3, hs, ht, n4, cT, cU, cV, n5, n6, n7, a9, n8 int32
	var eM, n9, oa, cW, ob, oc, od, cX, oe, hu, cY, cZ, c0, c1, c2, of int32
	var og, oh, oi, oj, ok, aF, ol, om, on, hv, oo, hw, c3, S, op, c4 int32
	var oq, or, os, ot, hx, ba, ou, hy, hz, eN, hA, T, ov, eO, ow, ox int32
	var c5, c6, oy, hB, hC, hD, eP, oz, c7, oA, oB, oC, oD, oE, aG, oF int32
	var oG, oH, oI, oJ, oK, eQ, aH, c8, hE, c9, da, oL, oM, oN, oO, oP int32
	var oQ, oR, bb, oS, oT, db, dc, ai, oU, hF, oV, oW, hG, oX, oY, dd int32
	var oZ, hH, o0, o1, eR, hI, o2, o3, hJ, hK, o4, de, df, dg, o5, o6 int32
	var o7, bc, o8, eS, o9, pa, dh, pb, pc, pd, di, pe, hL, dj, dk, dl int32
	var dm, dn, pf, pg, ph, pi, pj, pk, aI, pl, pm, pn, hM, po, hN, bd int32
	var I, pp, pq, pr, be, ps, aJ, pt, hO, hP, eT, pu, hQ, pv, pw, px int32
	var py, pz, eU, pA, hR, pB, pC, pD, pE, pF, pG, pH, hS, pI, hT, pJ int32
	var do, pK, hU, hV, pL, pM, U, pN, hW, hX, hY, pO, hZ, pP, pQ, pR int32
	var pS, pT, pU, pV, eV, pW, pX, pY, eW, pZ, eX, p0, O, p1, dp, p2 int32
	var h0, h1, h2, dq, p3, p4, p5, eY, p6, aK, bf, p7, p8, h3, p9, qa int32
	var h4, Y, dr, qb, ds, qc, eZ, h5, dt, du, h6, h7, h8, h9, ia, e0 int32
	var e1, e2, qd, e3, qe, qf, qg, qh, qi, dv, qj, qk, ql, qm, J, Z int32
	var ib, ic, qn, qo, qp, qq, qr, qs, qt, bg, qu, qv, e4, dw, dx, qw int32
	var id, ie, ig, e5, qx, ih, qy, qz, e6, qA, P, dy, qB, bh, qC, qD int32
	var dz, qE, e7, qF, qG, e8, qH, aj, qI, qJ, qK, e9, qL, qM, qN, ii int32
	var fa, qO, dA, dB, dC, dD, qP, qQ, qR, qS, qT, qU, dE, qV, qW, qX int32
	var ij, qY, ik, fb, fc, fd, K, qZ, q0, q1, q2, aL, fe, ff, bi, bj int32
	var bk, ak, q3, il, q4, im, bl, dF, q5, q6, q7, fg, q8, q9, ra, rb int32
	var in, bm, dG, dH, dI, dJ, dK, rc, rd, re, rf, bn, dL, dM, dN, dO int32
	var dP, dQ, dR, dS, dT, rg, io, rh, ri, ip, fh, fi, fj, fk, fl, fm int32
	var fn, fo, fp, rj, rk, dU, rl, rm, rn, iq, fq, fr, fs, ft, fu, fv int32
	var fw, fx, fy, ro, rp, dV, rq, rr, rs, ir, fz, fA, fB, fC, fD, fE int32
	var fF, fG, fH, rt, ru, dW, rv, rw, rx, is, it, iu, iv, iw, ix, iy int32
	var iz, iA, iB, ry, rz, fI, rA, rB, rC, g, h, i, j, k, l, n int32
	var o, p, q, r, rD, rE, rF, rG, rH, rI, G, rJ, rK, rL int32
	var rM, s, dX, bo, rN, rO, al, iC, iD, aa, bp, aM, bq, dY, dZ, fJ int64
	var fK, fL, iE, t int64
	H = 0
	iF = m.G1
	if iF == 2 {
		goto M
	}
	d = l0
	y = l1
	w = l2
	fM = H
	fN = H
	d0 = H
	fO = H
	d1 = H
	d2 = H
	br = H
	fP = H
	d3 = H
	s = 0
N:
	iW = m.G1
	if iW == 2 {
		goto O
	}
	f = H
P:
	i3 = m.G1
	if i3 == 0 {
		goto Q
	}
	bs = fM
	d6 = fN
	d7 = fO
	L = fP
	d8 = H
R:
	i7 = m.G1
	if i7 == 0 {
		goto S
	}
	bu = y
	V = bs
	B = d6
	u = d0
	c = d7
	e = d1
	x = d2
	aS = br
	ab = d3
T:
	jm = m.G1
	if jm == 0 {
		goto U
	}
	eh = bu
V:
	jn = m.G1
	f9 = 0
	if base.B2i32(jn == f9)|base.B2i32(f == f9) != 0 {
		goto W
	}
	el = eh
X:
	kd = m.G1
	if kd == 0 {
		em = el
		goto Y
	}
	aV = el
j:
	ke = m.G1
	if base.B2i32(ke == 0)|base.B2i32(f == 1) != 0 {
		goto Z
	}
	gk = aV
aa:
	em = gk
Y:
	kh = m.G1
	if kh == 0 {
		goto ab
	}
	aW = em
	bM = V
ac:
	ki = m.G1
	if aW != 0 {
		goto ad
	}
	gl = 1
ae:
	if gl != 0 {
		goto af
	}
	gq = aW
	eo = bM
ag:
	kn = m.G1
	if kn == 0 {
		goto ah
	}
	ad = gq
	eq = eo
	N = aS
	ap = ab
ai:
	kp = m.G1
	if kp == 0 {
		goto aj
	}
	bN = eq
ak:
	kq = m.G1
	if kq == 0 {
		goto al
	}
	er = bN
am:
	kr = m.G1
	if base.B2i32(kr == 0)|base.B2i32(f == 3) != 0 {
		goto an
	}
	gE = B
ao:
	b5 = er
	W = gE
k:
	lh = m.G1
	if lh != 0 {
		goto ap
	}
	aZ = base.B2i32(W&1 == 0)
aq:
	li = m.G1
	if aZ|li != 0 {
		goto ar
	}
	a0 = W >> 1
as:
	lm = m.G1
	if lm == 0 {
		goto at
	}
	gG = aZ
	gH = ap
au:
	ev = gG
	ew = a0
	v = gH
av:
	lo = m.G1
	if lo == 0 {
		goto aw
	}
	ex = ev
ax:
	lp = m.G1
	if base.B2i32(lp == 0)|base.B2i32(f == 5) != 0 {
		goto ay
	}
az:
	lr = m.G1
	if lr == 0 {
		goto aA
	}
	b6 = ad
	at = ex
	au = ew
aB:
	ls = m.G1
	if ls == 0 {
		goto aC
	}
	b7 = b6
aD:
	lt = m.G1
	if lt == 0 {
		goto aE
	}
	ey = b7
aF:
	lu = m.G1
	if base.B2i32(lu == 0)|base.B2i32(f == 6) != 0 {
		goto aG
	}
	gW = x
aH:
	cp = ey
	Q = gW
l:
	mn = m.G1
	if mn != 0 {
		goto aI
	}
	cq = base.B2i32(Q&1 == 0)
aJ:
	mo = m.G1
	if cq|mo != 0 {
		goto aK
	}
	ay = Q >> 1
aL:
	ms = m.G1
	if ms == 0 {
		goto aM
	}
	gZ = au
	g0 = N
aN:
	g1 = ay
	eC = gZ
	A = Q
	g2 = g0
aO:
	mt = m.G1
	if mt == 0 {
		goto aP
	}
	X = g1
	a3 = eC
	z = g2
aQ:
	mv = m.G1
	if mv == 0 {
		goto aR
	}
	cr = at
aS:
	mw = m.G1
	if mw == 0 {
		goto aT
	}
	eE = cr
aU:
	mx = m.G1
	if base.B2i32(mx == 0)|base.B2i32(f == 8) != 0 {
		goto aV
	}
	hg = u
aW:
	cJ = eE
	R = hg
m:
	nn = m.G1
	if nn != 0 {
		goto aX
	}
	a6 = base.B2i32(R&1 == 0)
aY:
	no = m.G1
	if a6|no != 0 {
		goto aZ
	}
	a7 = R >> 1
a0:
	ns = m.G1
	if ns == 0 {
		goto a1
	}
	hi = a6
	hj = a7
a2:
	C = hi
	D = hj
	F = R
a3:
	nu = m.G1
	if nu == 0 {
		goto a4
	}
	cK = d
a5:
	nv = m.G1
	if nv == 0 {
		goto a6
	}
	eI = cK
	aC = X
a7:
	nx = m.G1
	if nx == 0 {
		goto a8
	}
	cL = eI
a9:
	ny = m.G1
	if ny == 0 {
		goto ba
	}
	eJ = cL
bb:
	nz = m.G1
	if base.B2i32(nz == 0)|base.B2i32(f == 10) != 0 {
		goto bc
	}
	hw = e
bd:
	c3 = eJ
	S = hw
n:
	op = m.G1
	if op != 0 {
		goto be
	}
	c4 = base.B2i32(S&1 == 0)
bf:
	oq = m.G1
	if c4|oq != 0 {
		goto bg
	}
	ba = S >> 1
bh:
	ou = m.G1
	if ou == 0 {
		goto bi
	}
	hz = aC
bj:
	eN = ba
	hA = hz
	T = S
bk:
	ov = m.G1
	if ov == 0 {
		goto bl
	}
	c5 = eN
	c6 = hA
bm:
	oy = m.G1
	if oy == 0 {
		goto bn
	}
	eP = c5
bo:
	oz = m.G1
	if base.B2i32(oz == 0)|base.B2i32(f == 12) != 0 {
		goto bp
	}
	hN = c
bq:
	bd = eP
	I = hN
o:
	pp = m.G1
	if base.B2i32(pp == 0)|base.B2i32(f == 13) != 0 {
		goto br
	}
	be = bd
bs:
	ps = m.G1
	if ps != 0 {
		goto bt
	}
	aJ = base.B2i32(be&1 == 0)
bu:
	pt = m.G1
	if pt == 0 {
		goto bv
	}
	eT = be
	bo = s
bw:
	pu = m.G1
	if base.B2i32(pu == 0)|base.B2i32(f == 14) != 0 {
		goto bx
	}
	eX = eT
by:
	p0 = m.G1
	if p0 == 0 {
		Y = eX
		dr = aJ
		aM = bo
		goto p
	}
	O = eX
	bp = bo
bz:
	p1 = m.G1
	if p1 != 0 {
		goto bA
	}
	dp = base.B2i32(O == 0)
bB:
	p2 = m.G1
	if p2 == 0 {
		goto bC
	}
	dq = dp
bD:
	p3 = m.G1
	if base.B2i32(p3 == 0)|base.B2i32(f == 15) != 0 {
		goto bE
	}
	eY = O
bF:
	p6 = m.G1
	if p6 == 0 {
		Y = eY
		dr = dq
		aM = bp
		goto p
	}
	aK = eY
	bf = dq
q:
	p7 = m.G1
	if p7 == 0 {
		goto bG
	}
bH:
	p8 = m.G1
	if base.B2i32(p8 == 0)|base.B2i32(f == 16) != 0 {
		goto bI
	}
	h4 = aK
bJ:
	Y = h4
	dr = bf
	aM = bp
p:
	qb = m.G1
	if qb != 0 {
		goto bK
	}
	ds = base.B2i32(Y&1 == 0)
bL:
	qc = m.G1
	if qc == 0 {
		goto bM
	}
	e0 = ds
	e1 = C
	e2 = D
bN:
	qd = m.G1
	if base.B2i32(qd == 0)|base.B2i32(f == 17) != 0 {
		goto bO
	}
	ik = Y
bP:
	fb = e0
	fc = e1
	fd = e2
	K = ik
bQ:
	qZ = m.G1
	if qZ == 0 {
		goto bR
	}
	fe = K
	ff = fb
	bi = fc
	bj = fd
	bk = I
	ak = T
	bq = aM
u:
	q3 = m.G1
	if q3 == 0 {
		goto bS
	}
	bl = fe
	dF = ff
bT:
	q5 = m.G1
	if base.B2i32(q5 == 0)|base.B2i32(f == 18) != 0 {
		goto bU
	}
	fg = dF
bV:
	q8 = m.G1
	if q8 == 0 {
		goto bW
	}
	in = bl
bX:
	bm = in
	dG = fg
	dH = bi
	dI = bj
	dJ = bk
	dK = ak
	dY = bq
v:
	rc = m.G1
	if rc == 0 {
		goto bY
	}
bZ:
	rd = m.G1
	if base.B2i32(rd == 0)|base.B2i32(f == 19) != 0 {
		goto b0
	}
b1:
	rf = m.G1
	if rf == 0 {
		goto b2
	}
	bn = bm
	dL = dG
	dM = dH
	dN = dI
	dO = F
	dP = dJ
	dQ = dK
	dR = A
	dS = z
	dT = v
	dZ = dY
w:
	rg = m.G1
	if base.B2i32(rg == 0)|base.B2i32(f == 20) != 0 {
		goto b3
	}
b4:
	ri = m.G1
	if ri == 0 {
		goto b5
	}
	ip = bn
	fh = dL
	fi = dM
	fj = dN
	fk = dO
	fl = dP
	fm = dQ
	fn = dR
	fo = dS
	fp = dT
	fJ = dZ
b6:
	rj = m.G1
	if rj == 0 {
		goto b7
	}
	dU = ip
b8:
	rl = m.G1
	if base.B2i32(rl == 0)|base.B2i32(f == 21) != 0 {
		goto b9
	}
ca:
	rn = m.G1
	if rn == 0 {
		goto cb
	}
	iq = dU
	fq = fh
	fr = fi
	fs = fj
	ft = fk
	fu = fl
	fv = fm
	fw = fn
	fx = fo
	fy = fp
	fK = fJ
cc:
	ro = m.G1
	if ro == 0 {
		goto cd
	}
	dV = iq
ce:
	rq = m.G1
	if base.B2i32(rq == 0)|base.B2i32(f == 22) != 0 {
		goto cf
	}
cg:
	rs = m.G1
	if rs == 0 {
		goto ch
	}
	ir = dV
	fz = fq
	fA = fr
	fB = fs
	fC = ft
	fD = fu
	fE = fv
	fF = fw
	fG = fx
	fH = fy
	fL = fK
ci:
	rt = m.G1
	if rt == 0 {
		goto cj
	}
	dW = ir
ck:
	rv = m.G1
	if base.B2i32(rv == 0)|base.B2i32(f == 23) != 0 {
		goto cl
	}
cm:
	rx = m.G1
	if rx == 0 {
		goto cn
	}
	is = dW
	it = fz
	iu = fA
	iv = fB
	iw = fC
	ix = fD
	iy = fE
	iz = fF
	iA = fG
	iB = fH
	iE = fL
co:
	ry = m.G1
	if ry == 0 {
		goto cp
	}
	fI = is
cq:
	rA = m.G1
	if base.B2i32(rA == 0)|base.B2i32(f == 24) != 0 {
		goto cr
	}
cs:
	rC = m.G1
	if rC == 0 {
		goto ct
	}
	m.StepsLeft = b
	return
M:
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI - 56
	iJ = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iK = *(*int32)(unsafe.Add(a, uint32(E)))
	iL = *(*int32)(unsafe.Add(a, uint32(E)+8))
	iM = *(*int32)(unsafe.Add(a, uint32(E)+12))
	iN = *(*int32)(unsafe.Add(a, uint32(E)+16))
	iO = *(*int32)(unsafe.Add(a, uint32(E)+20))
	iP = *(*int32)(unsafe.Add(a, uint32(E)+24))
	iQ = *(*int32)(unsafe.Add(a, uint32(E)+28))
	iR = *(*int32)(unsafe.Add(a, uint32(E)+32))
	iS = *(*int32)(unsafe.Add(a, uint32(E)+36))
	iT = *(*int32)(unsafe.Add(a, uint32(E)+40))
	iU = *(*int32)(unsafe.Add(a, uint32(E)+44))
	rM = *(*int64)(unsafe.Add(a, uint32(E)+48))
	iV = *(*int32)(unsafe.Add(a, uint32(E)+4))
	d = iK
	y = iV
	w = iL
	fM = iM
	fN = iN
	d0 = iO
	fO = iP
	d1 = iQ
	d2 = iR
	br = iS
	fP = iT
	d3 = iU
	s = rM
	goto N
a:
	rD = m.G2
	rE = *(*int32)(unsafe.Add(a, uint32(rD)))
	*(*int32)(unsafe.Add(a, uint32(rE))) = r
	rF = m.G2
	rG = m.G2
	rH = *(*int32)(unsafe.Add(a, uint32(rG)))
	*(*int32)(unsafe.Add(a, uint32(rF))) = rH + 4
	rI = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(rI)))
	*(*int32)(unsafe.Add(a, uint32(G))) = g
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(G)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(G)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(G)+40)) = L
	*(*int32)(unsafe.Add(a, uint32(G)+44)) = q
	*(*int64)(unsafe.Add(a, uint32(G)+48)) = t
	rJ = m.G2
	rK = m.G2
	rL = *(*int32)(unsafe.Add(a, uint32(rK)))
	*(*int32)(unsafe.Add(a, uint32(rJ))) = rL + 56
	m.StepsLeft = b
	return
O:
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ - 4
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	f = i2
	goto P
Q:
	i4 = m.G0
	fQ = 16
	d4 = i4 - fQ
	m.G0 = d4
	fR = 1
	*(*int32)(unsafe.Add(a, uint32(w))) = fR
	fS = w + fQ
	i5 = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = i5 & -536870912
	d5 = w + 20
	i6 = int32(*(*uint16)(unsafe.Add(a, uint32(d5))))
	fT = i6 & -2048
	*(*uint16)(unsafe.Add(a, uint32(d5))) = uint16(fT)
	*(*int64)(unsafe.Add(a, uint32(w+4))) = 8589934593
	fU = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(w+12))) = fU
	*(*int32)(unsafe.Add(a, uint32(d4)+12)) = fR
	bs = base.B2i32(d != 10)
	d6 = d5
	d7 = fU
	L = d4
	d8 = fT
	goto R
S:
	if bs == 0 {
		goto cu
	}
	if d <= 0 {
		bn = d
		dL = y
		dM = bs
		dN = d6
		dO = d0
		dP = d7
		dQ = d1
		dR = d2
		dS = br
		dT = d3
		dZ = s
		goto w
	}
	fW = 1
	fX = 2
	if d != fW {
		goto cv
	}
	aN = fW
	d9 = fX
cw:
	if uint32(d) <= uint32(aN) {
		ea = fX
		aO = aN
		goto cx
	}
	jg = *(*int32)(unsafe.Add(a, uint32(aN<<2+y)))
	ea = jg
	aO = aN + 1
cx:
	if uint32(d) <= uint32(aO) {
		goto cy
	}
	jh = *(*int32)(unsafe.Add(a, uint32(aO<<2+y)))
	eb = jh
	aP = aO + 1
cz:
	if uint32(d) <= uint32(aP) {
		goto cA
	}
	ji = *(*int32)(unsafe.Add(a, uint32(aP<<2+y)))
	ec = ji
	aQ = aP + 1
cB:
	if uint32(d) <= uint32(aQ) {
		goto cC
	}
	jj = *(*int32)(unsafe.Add(a, uint32(aQ<<2+y)))
	ed = jj
	aR = aQ + 1
cD:
	if uint32(d) <= uint32(aR) {
		goto cE
	}
	jk = *(*int32)(unsafe.Add(a, uint32(aR<<2+y)))
	ee = jk
	bt = aR + 1
cF:
	ef = base.B2i32(uint32(bt) < uint32(d))
	if bt+ef != d {
		bn = d
		dL = y
		dM = bt
		dN = ea
		dO = ec
		dP = ee
		dQ = ed
		dR = eb
		dS = ef
		dT = d9
		dZ = s
		goto w
	}
	jl = *(*int32)(unsafe.Add(a, uint32(y)))
	fY = ea
	fZ = ec
	f0 = ee
	f1 = ed
	f2 = eb
	f3 = ef
	f4 = d9
	f5 = d8 | 1984
	eg = jl
cG:
	*(*uint16)(unsafe.Add(a, uint32(w+20))) = uint16(f5)
	bu = base.B2i32(eg == 0)
	V = eg
	B = fY
	u = fZ
	c = f0
	e = f1
	x = f2
	aS = f3
	ab = f4
	goto T
cu:
	i8 = *(*int32)(unsafe.Add(a, uint32(y+32)))
	if i8&-3 != 0 {
		goto cH
	}
	fV = 0
cI:
	i9 = *(*int32)(unsafe.Add(a, uint32(y+4)))
	ja = *(*int32)(unsafe.Add(a, uint32(y+8)))
	jb = *(*int32)(unsafe.Add(a, uint32(y+12)))
	jc = *(*int32)(unsafe.Add(a, uint32(y+16)))
	jd = *(*int32)(unsafe.Add(a, uint32(y)))
	je = *(*int32)(unsafe.Add(a, uint32(y+20)))
	fY = jb
	fZ = i9
	f0 = 2
	f1 = jd
	f2 = ja
	f3 = br
	f4 = jc
	f5 = d8 | fV
	eg = je
	goto cG
cH:
	fV = 512
	goto cI
cv:
	jf = *(*int32)(unsafe.Add(a, uint32(y+4)))
	aN = 2
	d9 = jf
	goto cw
cy:
	eb = 2
	aP = aO
	goto cz
cA:
	ec = 2
	aQ = aP
	goto cB
cC:
	ed = 2
	aR = aQ
	goto cD
cE:
	ee = 2
	bt = aR
	goto cF
U:
	if bu != 0 {
		aV = bu
		goto j
	}
	f6 = V & 3
	if f6 != 0 {
		aV = f6
		goto j
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(V)))
	f8 = base.B2i32(f7&31 != 5)
	if f7&31 != 5 {
		aV = f8
		goto j
	}
	eh = f8
	goto V
W:
	bv = 0
	jo = m.G1
	if jo == 2 {
		goto cJ
	}
	ei = V
	an = 10
	bw = 1
	ga = bv
	bx = bv
	by = bv
cK:
	jz = m.G1
	if jz == 2 {
		goto cL
	}
	aT = bv
cM:
	jG = m.G1
	if jG == 0 {
		goto cN
	}
	bA = ei
	ac = ga
cO:
	jI = m.G1
	gb = 0
	if base.B2i32(jI == gb)|base.B2i32(aT == gb) != 0 {
		goto cP
	}
	gc = bA
cQ:
	jL = m.G1
	if jL == 0 {
		goto cR
	}
	bB = gc
cS:
	jN = m.G1
	if base.B2i32(jN == 0)|base.B2i32(aT == 1) != 0 {
		goto cT
	}
cU:
	jP = m.G1
	if jP == 0 {
		goto cV
	}
	bC = bB
	bD = bx
	bE = by
cW:
	jT = m.G1
	if base.B2i32(jT == 0)|base.B2i32(aT == 2) != 0 {
		goto cX
	}
	aU = bC
cY:
	jW = m.G1
	if jW != 0 {
		goto cZ
	}
	ek = base.B2i32(bw == 0)
c0:
	jX = m.G1
	if jX == 0 {
		goto c1
	}
	bF = aU
c2:
	jZ = m.G1
	if base.B2i32(jZ == 0)|base.B2i32(aT == 3) != 0 {
		goto c3
	}
c4:
	j1 = m.G1
	if j1 == 0 {
		goto c5
	}
	bG = bF
x:
	j2 = m.G1
	if j2 == 0 {
		goto c6
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	kc = m.G1
	if kc == 1 {
		g = d
		h = eh
		i = V
		j = B
		k = u
		l = c
		n = e
		o = x
		p = aS
		q = ab
		t = s
		r = 0
		goto a
	}
	el = gi
	goto X
cJ:
	jp = m.G2
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = jr - 24
	js = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(js)))
	jt = *(*int32)(unsafe.Add(a, uint32(am)))
	ju = *(*int32)(unsafe.Add(a, uint32(am)+8))
	jv = *(*int32)(unsafe.Add(a, uint32(am)+12))
	jw = *(*int32)(unsafe.Add(a, uint32(am)+16))
	jx = *(*int32)(unsafe.Add(a, uint32(am)+20))
	jy = *(*int32)(unsafe.Add(a, uint32(am)+4))
	ei = jt
	an = jy
	bw = ju
	ga = jv
	bx = jw
	by = jx
	goto cK
b:
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = bL
	j5 = m.G2
	j6 = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(j5))) = j7 + 4
	j8 = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = bH
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = bw
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = bJ
	*(*int32)(unsafe.Add(a, uint32(ao)+20)) = bK
	j9 = m.G2
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = kb + 24
	gi = 0
	goto y
cL:
	jA = m.G2
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jC - 4
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	aT = jF
	goto cM
cN:
	jH = m.G0
	bz = jH - 16
	m.G0 = bz
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = ei
	bA = bz + 12
	ac = bz
	goto cO
cP:
	m.StepsLeft = b - 1
	jJ = Fn7575(m, bA)
	a = m.M
	b = m.StepsLeft
	jK = m.G1
	if jK == 1 {
		bH = bA
		bI = an
		bJ = bx
		bK = by
		bL = 0
		goto b
	}
	gc = jJ
	goto cQ
cR:
	jM = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	bB = jM
	goto cS
cT:
	m.StepsLeft = b - 1
	Fn7579(m, bB)
	a = m.M
	b = m.StepsLeft
	gd = 1
	jO = m.G1
	if jO == gd {
		bH = bB
		bI = an
		bJ = bx
		bK = by
		bL = gd
		goto b
	}
	goto cU
cV:
	ej = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ge = ej + 16
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(ej)+1)))
	if jQ&32 != 0 {
		goto c7
	}
	gf = ge
c8:
	if bw != 0 {
		goto c9
	}
	gg = ac + 8
da:
	jS = *(*int32)(unsafe.Add(a, uint32(ej+12)))
	bC = jS
	bD = gf
	bE = gg
	goto cW
c7:
	jR = *(*int32)(unsafe.Add(a, uint32(ge)))
	gf = jR
	goto c8
c9:
	gg = 0
	goto da
cX:
	m.StepsLeft = b - 1
	jU = Fn3250(m, bD, bC, bE, 0, an, 7)
	a = m.M
	b = m.StepsLeft
	jV = m.G1
	if jV == 1 {
		bH = bC
		bI = an
		bJ = bD
		bK = bE
		bL = 2
		goto b
	}
	aU = jU
	goto cY
cZ:
	ek = an
	goto c0
c1:
	if ek != 0 {
		bG = aU
		goto x
	}
	if aU != 2 {
		bG = aU
		goto x
	}
	jY = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	bF = jY
	goto c2
c3:
	m.StepsLeft = b - 1
	Fn3255(m, bF)
	a = m.M
	b = m.StepsLeft
	j0 = m.G1
	if j0 == 1 {
		bH = bF
		bI = ek
		bJ = bD
		bK = bE
		bL = 3
		goto b
	}
	goto c4
c5:
	base.Wasm_trap_unreachable()
	for {
	}
c6:
	m.G0 = ac + 16
	if bG == 2 {
		goto db
	}
	gh = bG
dc:
	gi = gh
	goto y
db:
	gh = 1
	goto dc
Z:
	m.StepsLeft = b - 1
	kf = Fn6067(m, V)
	a = m.M
	b = m.StepsLeft
	gj = 1
	kg = m.G1
	if kg == gj {
		g = d
		h = aV
		i = V
		j = B
		k = u
		l = c
		n = e
		o = x
		p = aS
		q = ab
		t = s
		r = gj
		goto a
	}
	gk = kf
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(w))) = em
	aW = base.B2i32(ab == 2)
	bM = 512
	goto ac
ad:
	gl = ki
	goto ae
af:
	kj = m.G1
	if base.B2i32(kj == 0)|base.B2i32(f == 2) != 0 {
		goto dd
	}
	en = aW
de:
	km = m.G1
	if km != 0 {
		goto df
	}
	gm = en << 9
	gn = gm
	gp = gm & 7680
dg:
	gq = gn
	eo = gp
	goto ag
dd:
	m.StepsLeft = b - 1
	kk = Fn8281(m, ab)
	a = m.M
	b = m.StepsLeft
	kl = m.G1
	if kl == 1 {
		g = d
		h = aW
		i = bM
		j = B
		k = u
		l = c
		n = e
		o = x
		p = aS
		q = ab
		t = s
		r = 2
		goto a
	}
	en = kk
	goto de
df:
	gn = en
	gp = bM
	goto dg
ah:
	ep = w + 16
	ko = *(*int32)(unsafe.Add(a, uint32(ep)))
	gr = ko&-7681 | eo
	*(*int32)(unsafe.Add(a, uint32(ep))) = gr
	ad = ep
	eq = gr
	N = base.B2i32(B == 2)
	ap = 8192
	goto ai
aj:
	if N != 0 {
		ev = eq
		ew = B
		v = ap
		goto av
	}
	bN = base.B2i32(B == 0)
	goto ak
al:
	if bN != 0 {
		b5 = bN
		W = B
		goto k
	}
	gs = B & 3
	if gs != 0 {
		b5 = gs
		W = B
		goto k
	}
	gt = *(*int32)(unsafe.Add(a, uint32(B)))
	gu = base.B2i32(gt&31 != 5)
	if gt&31 != 5 {
		b5 = gu
		W = B
		goto k
	}
	er = gu
	goto am
an:
	bO = 0
	ks = m.G1
	if ks == 2 {
		goto dh
	}
	es = B
	ar = 10
	bP = 1
	gv = bO
	bQ = bO
	bR = bO
di:
	kD = m.G1
	if kD == 2 {
		goto dj
	}
	aX = bO
dk:
	kK = m.G1
	if kK == 0 {
		goto dl
	}
	bT = es
	ae = gv
dm:
	kM = m.G1
	gw = 0
	if base.B2i32(kM == gw)|base.B2i32(aX == gw) != 0 {
		goto dn
	}
	gx = bT
do:
	kP = m.G1
	if kP == 0 {
		goto dp
	}
	bU = gx
dq:
	kR = m.G1
	if base.B2i32(kR == 0)|base.B2i32(aX == 1) != 0 {
		goto dr
	}
ds:
	kT = m.G1
	if kT == 0 {
		goto dt
	}
	bV = bU
	bW = bQ
	bX = bR
du:
	kX = m.G1
	if base.B2i32(kX == 0)|base.B2i32(aX == 2) != 0 {
		goto dv
	}
	aY = bV
dw:
	k0 = m.G1
	if k0 != 0 {
		goto dx
	}
	eu = base.B2i32(bP == 0)
dy:
	k1 = m.G1
	if k1 == 0 {
		goto dz
	}
	bY = aY
dA:
	k3 = m.G1
	if base.B2i32(k3 == 0)|base.B2i32(aX == 3) != 0 {
		goto dB
	}
dC:
	k5 = m.G1
	if k5 == 0 {
		goto dD
	}
	bZ = bY
z:
	k6 = m.G1
	if k6 == 0 {
		goto dE
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	lg = m.G1
	if lg == 1 {
		g = d
		h = ad
		i = er
		j = B
		k = u
		l = c
		n = e
		o = x
		p = N
		q = ap
		t = s
		r = 3
		goto a
	}
	gE = gD
	goto ao
dh:
	kt = m.G2
	ku = m.G2
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	*(*int32)(unsafe.Add(a, uint32(kt))) = kv - 24
	kw = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(kw)))
	kx = *(*int32)(unsafe.Add(a, uint32(aq)))
	ky = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	kz = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	kA = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	kB = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	kC = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	es = kx
	ar = kC
	bP = ky
	gv = kz
	bQ = kA
	bR = kB
	goto di
c:
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = b4
	k9 = m.G2
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(k9))) = lb + 4
	lc = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(as))) = b0
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = b1
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = bP
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = b2
	*(*int32)(unsafe.Add(a, uint32(as)+20)) = b3
	ld = m.G2
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(ld))) = lf + 24
	gD = 0
	goto A
dj:
	kE = m.G2
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = kG - 4
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	aX = kJ
	goto dk
dl:
	kL = m.G0
	bS = kL - 16
	m.G0 = bS
	*(*int32)(unsafe.Add(a, uint32(bS)+12)) = es
	bT = bS + 12
	ae = bS
	goto dm
dn:
	m.StepsLeft = b - 1
	kN = Fn7575(m, bT)
	a = m.M
	b = m.StepsLeft
	kO = m.G1
	if kO == 1 {
		b0 = bT
		b1 = ar
		b2 = bQ
		b3 = bR
		b4 = 0
		goto c
	}
	gx = kN
	goto do
dp:
	kQ = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	bU = kQ
	goto dq
dr:
	m.StepsLeft = b - 1
	Fn7579(m, bU)
	a = m.M
	b = m.StepsLeft
	gy = 1
	kS = m.G1
	if kS == gy {
		b0 = bU
		b1 = ar
		b2 = bQ
		b3 = bR
		b4 = gy
		goto c
	}
	goto ds
dt:
	et = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	gz = et + 16
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(et)+1)))
	if kU&32 != 0 {
		goto dF
	}
	gA = gz
dG:
	if bP != 0 {
		goto dH
	}
	gB = ae + 8
dI:
	kW = *(*int32)(unsafe.Add(a, uint32(et+12)))
	bV = kW
	bW = gA
	bX = gB
	goto du
dF:
	kV = *(*int32)(unsafe.Add(a, uint32(gz)))
	gA = kV
	goto dG
dH:
	gB = 0
	goto dI
dv:
	m.StepsLeft = b - 1
	kY = Fn3250(m, bW, bV, bX, 0, ar, 7)
	a = m.M
	b = m.StepsLeft
	kZ = m.G1
	if kZ == 1 {
		b0 = bV
		b1 = ar
		b2 = bW
		b3 = bX
		b4 = 2
		goto c
	}
	aY = kY
	goto dw
dx:
	eu = ar
	goto dy
dz:
	if eu != 0 {
		bZ = aY
		goto z
	}
	if aY != 2 {
		bZ = aY
		goto z
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	bY = k2
	goto dA
dB:
	m.StepsLeft = b - 1
	Fn3255(m, bY)
	a = m.M
	b = m.StepsLeft
	k4 = m.G1
	if k4 == 1 {
		b0 = bY
		b1 = eu
		b2 = bW
		b3 = bX
		b4 = 3
		goto c
	}
	goto dC
dD:
	base.Wasm_trap_unreachable()
	for {
	}
dE:
	m.G0 = ae + 16
	if bZ == 2 {
		goto dJ
	}
	gC = bZ
dK:
	gD = gC
	goto A
dJ:
	gC = 1
	goto dK
ap:
	aZ = b5
	goto aq
ar:
	lj = m.G1
	if base.B2i32(lj == 0)|base.B2i32(f == 4) != 0 {
		goto dL
	}
	gF = W
dM:
	a0 = gF
	goto as
dL:
	m.StepsLeft = b - 1
	lk = Fn5870(m, W)
	a = m.M
	b = m.StepsLeft
	ll = m.G1
	if ll == 1 {
		g = d
		h = ad
		i = aZ
		j = W
		k = u
		l = c
		n = e
		o = x
		p = N
		q = ap
		t = s
		r = 4
		goto a
	}
	gF = lk
	goto dM
at:
	if 32 <= uint32(a0) {
		ip = d
		fh = ad
		fi = aZ
		fj = a0
		fk = u
		fl = c
		fm = e
		fn = x
		fo = N
		fp = ap
		fJ = s
		goto b6
	}
	ln = *(*int32)(unsafe.Add(a, uint32(w+16)))
	gG = ln
	gH = a0 << 13
	goto au
aw:
	gI = v | ev&-253953
	*(*int32)(unsafe.Add(a, uint32(ad))) = gI
	ex = gI
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn8296(m, w)
	a = m.M
	b = m.StepsLeft
	lq = m.G1
	if lq == 1 {
		g = d
		h = ad
		i = ex
		j = ew
		k = u
		l = c
		n = e
		o = x
		p = N
		q = v
		t = s
		r = 5
		goto a
	}
	goto az
aA:
	gJ = 0
	b6 = base.B2i32(x == 2)
	at = gJ
	au = gJ
	goto aB
aC:
	if b6 != 0 {
		g1 = b6
		eC = au
		A = x
		g2 = N
		goto aO
	}
	b7 = base.B2i32(x == 0)
	goto aD
aE:
	if b7 != 0 {
		cp = b7
		Q = x
		goto l
	}
	gK = x & 3
	if gK != 0 {
		cp = gK
		Q = x
		goto l
	}
	gL = *(*int32)(unsafe.Add(a, uint32(x)))
	gM = base.B2i32(gL&31 != 5)
	if gL&31 != 5 {
		cp = gM
		Q = x
		goto l
	}
	ey = gM
	goto aF
aG:
	b8 = 0
	lv = m.G1
	if lv == 2 {
		goto dN
	}
	ez = x
	aw = 10
	b9 = 1
	gN = b8
	ca = b8
	cb = b8
dO:
	lG = m.G1
	if lG == 2 {
		goto dP
	}
	a1 = b8
dQ:
	lN = m.G1
	if lN == 0 {
		goto dR
	}
	cd = ez
	af = gN
dS:
	lP = m.G1
	gO = 0
	if base.B2i32(lP == gO)|base.B2i32(a1 == gO) != 0 {
		goto dT
	}
	gP = cd
dU:
	lS = m.G1
	if lS == 0 {
		goto dV
	}
	ce = gP
dW:
	lU = m.G1
	if base.B2i32(lU == 0)|base.B2i32(a1 == 1) != 0 {
		goto dX
	}
dY:
	lW = m.G1
	if lW == 0 {
		goto dZ
	}
	cf = ce
	cg = ca
	ch = cb
d0:
	l3 = m.G1
	if base.B2i32(l3 == 0)|base.B2i32(a1 == 2) != 0 {
		goto d1
	}
	a2 = cf
d2:
	l6 = m.G1
	if l6 != 0 {
		goto d3
	}
	eB = base.B2i32(b9 == 0)
d4:
	l7 = m.G1
	if l7 == 0 {
		goto d5
	}
	ci = a2
d6:
	l9 = m.G1
	if base.B2i32(l9 == 0)|base.B2i32(a1 == 3) != 0 {
		goto d7
	}
d8:
	mb = m.G1
	if mb == 0 {
		goto d9
	}
	cj = ci
B:
	mc = m.G1
	if mc == 0 {
		goto ea
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	mm = m.G1
	if mm == 1 {
		g = d
		h = ey
		i = at
		j = au
		k = u
		l = c
		n = e
		o = x
		p = N
		q = v
		t = s
		r = 6
		goto a
	}
	gW = gV
	goto aH
dN:
	lw = m.G2
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = ly - 24
	lz = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(lz)))
	lA = *(*int32)(unsafe.Add(a, uint32(av)))
	lB = *(*int32)(unsafe.Add(a, uint32(av)+8))
	lC = *(*int32)(unsafe.Add(a, uint32(av)+12))
	lD = *(*int32)(unsafe.Add(a, uint32(av)+16))
	lE = *(*int32)(unsafe.Add(a, uint32(av)+20))
	lF = *(*int32)(unsafe.Add(a, uint32(av)+4))
	ez = lA
	aw = lF
	b9 = lB
	gN = lC
	ca = lD
	cb = lE
	goto dO
d:
	md = m.G2
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	*(*int32)(unsafe.Add(a, uint32(me))) = co
	mf = m.G2
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mf))) = mh + 4
	mi = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(mi)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = ck
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = cl
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = b9
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = cm
	*(*int32)(unsafe.Add(a, uint32(ax)+20)) = cn
	mj = m.G2
	mk = m.G2
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	*(*int32)(unsafe.Add(a, uint32(mj))) = ml + 24
	gV = 0
	goto C
dP:
	lH = m.G2
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lH))) = lJ - 4
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	a1 = lM
	goto dQ
dR:
	lO = m.G0
	cc = lO - 16
	m.G0 = cc
	*(*int32)(unsafe.Add(a, uint32(cc)+12)) = ez
	cd = cc + 12
	af = cc
	goto dS
dT:
	m.StepsLeft = b - 1
	lQ = Fn7575(m, cd)
	a = m.M
	b = m.StepsLeft
	lR = m.G1
	if lR == 1 {
		ck = cd
		cl = aw
		cm = ca
		cn = cb
		co = 0
		goto d
	}
	gP = lQ
	goto dU
dV:
	lT = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ce = lT
	goto dW
dX:
	m.StepsLeft = b - 1
	Fn7579(m, ce)
	a = m.M
	b = m.StepsLeft
	gQ = 1
	lV = m.G1
	if lV == gQ {
		ck = ce
		cl = aw
		cm = ca
		cn = cb
		co = gQ
		goto d
	}
	goto dY
dZ:
	eA = *(*int32)(unsafe.Add(a, uint32(af)+12))
	gR = eA + 16
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(eA)+1)))
	if lX&32 != 0 {
		goto eb
	}
	gS = gR
ec:
	if b9 != 0 {
		goto ed
	}
	gT = af + 8
ee:
	lZ = *(*int32)(unsafe.Add(a, uint32(eA+12)))
	cf = lZ
	cg = gS
	ch = gT
	goto d0
eb:
	lY = *(*int32)(unsafe.Add(a, uint32(gR)))
	gS = lY
	goto ec
ed:
	gT = 0
	goto ee
d1:
	m.StepsLeft = b - 1
	l4 = Fn3250(m, cg, cf, ch, 0, aw, 7)
	a = m.M
	b = m.StepsLeft
	l5 = m.G1
	if l5 == 1 {
		ck = cf
		cl = aw
		cm = cg
		cn = ch
		co = 2
		goto d
	}
	a2 = l4
	goto d2
d3:
	eB = aw
	goto d4
d5:
	if eB != 0 {
		cj = a2
		goto B
	}
	if a2 != 2 {
		cj = a2
		goto B
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ci = l8
	goto d6
d7:
	m.StepsLeft = b - 1
	Fn3255(m, ci)
	a = m.M
	b = m.StepsLeft
	ma = m.G1
	if ma == 1 {
		ck = ci
		cl = eB
		cm = cg
		cn = ch
		co = 3
		goto d
	}
	goto d8
d9:
	base.Wasm_trap_unreachable()
	for {
	}
ea:
	m.G0 = af + 16
	if cj == 2 {
		goto ef
	}
	gU = cj
eg:
	gV = gU
	goto C
ef:
	gU = 1
	goto eg
aI:
	cq = cp
	goto aJ
aK:
	mp = m.G1
	if base.B2i32(mp == 0)|base.B2i32(f == 7) != 0 {
		goto eh
	}
	gX = cq
ei:
	ay = gX
	goto aL
eh:
	m.StepsLeft = b - 1
	mq = Fn5870(m, Q)
	a = m.M
	b = m.StepsLeft
	mr = m.G1
	if mr == 1 {
		g = d
		h = cq
		i = at
		j = au
		k = u
		l = c
		n = e
		o = Q
		p = N
		q = v
		t = s
		r = 7
		goto a
	}
	gX = mq
	goto ei
aM:
	gY = base.B2i32(32 <= uint32(ay))
	if 32 <= uint32(ay) {
		iq = d
		fq = ay
		fr = at
		fs = au
		ft = u
		fu = c
		fv = e
		fw = Q
		fx = gY
		fy = v
		fK = s
		goto cc
	}
	gZ = ay << 18
	g0 = gY
	goto aN
aP:
	eD = w + 16
	mu = *(*int32)(unsafe.Add(a, uint32(eD)))
	g3 = mu&-8126465 | eC
	*(*int32)(unsafe.Add(a, uint32(eD))) = g3
	X = eD
	a3 = g3
	z = base.B2i32(u == 2)
	goto aQ
aR:
	if z != 0 {
		C = at
		D = a3
		F = u
		goto a3
	}
	cr = base.B2i32(u == 0)
	goto aS
aT:
	if cr != 0 {
		cJ = cr
		R = u
		goto m
	}
	g4 = u & 3
	if g4 != 0 {
		cJ = g4
		R = u
		goto m
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(u)))
	g6 = base.B2i32(g5&31 != 5)
	if g5&31 != 5 {
		cJ = g6
		R = u
		goto m
	}
	eE = g6
	goto aU
aV:
	cs = 0
	my = m.G1
	if my == 2 {
		goto ej
	}
	eF = u
	aA = 10
	ct = 1
	g7 = cs
	cu = cs
	cv = cs
ek:
	mJ = m.G1
	if mJ == 2 {
		goto el
	}
	a4 = cs
em:
	mQ = m.G1
	if mQ == 0 {
		goto en
	}
	cx = eF
	ag = g7
eo:
	mS = m.G1
	g8 = 0
	if base.B2i32(mS == g8)|base.B2i32(a4 == g8) != 0 {
		goto ep
	}
	g9 = cx
eq:
	mV = m.G1
	if mV == 0 {
		goto er
	}
	cy = g9
es:
	mX = m.G1
	if base.B2i32(mX == 0)|base.B2i32(a4 == 1) != 0 {
		goto et
	}
eu:
	mZ = m.G1
	if mZ == 0 {
		goto ev
	}
	cz = cy
	cA = cu
	cB = cv
ew:
	m3 = m.G1
	if base.B2i32(m3 == 0)|base.B2i32(a4 == 2) != 0 {
		goto ex
	}
	a5 = cz
ey:
	m6 = m.G1
	if m6 != 0 {
		goto ez
	}
	eH = base.B2i32(ct == 0)
eA:
	m7 = m.G1
	if m7 == 0 {
		goto eB
	}
	cC = a5
eC:
	m9 = m.G1
	if base.B2i32(m9 == 0)|base.B2i32(a4 == 3) != 0 {
		goto eD
	}
eE:
	nb = m.G1
	if nb == 0 {
		goto eF
	}
	cD = cC
D:
	nc = m.G1
	if nc == 0 {
		goto eG
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	nm = m.G1
	if nm == 1 {
		g = d
		h = X
		i = eE
		j = a3
		k = u
		l = c
		n = e
		o = A
		p = z
		q = v
		t = s
		r = 8
		goto a
	}
	hg = hf
	goto aW
ej:
	mz = m.G2
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	*(*int32)(unsafe.Add(a, uint32(mz))) = mB - 24
	mC = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(mC)))
	mD = *(*int32)(unsafe.Add(a, uint32(az)))
	mE = *(*int32)(unsafe.Add(a, uint32(az)+8))
	mF = *(*int32)(unsafe.Add(a, uint32(az)+12))
	mG = *(*int32)(unsafe.Add(a, uint32(az)+16))
	mH = *(*int32)(unsafe.Add(a, uint32(az)+20))
	mI = *(*int32)(unsafe.Add(a, uint32(az)+4))
	eF = mD
	aA = mI
	ct = mE
	g7 = mF
	cu = mG
	cv = mH
	goto ek
e:
	nd = m.G2
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	*(*int32)(unsafe.Add(a, uint32(ne))) = cI
	nf = m.G2
	ng = m.G2
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	*(*int32)(unsafe.Add(a, uint32(nf))) = nh + 4
	ni = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(ni)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = cE
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = cF
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = ct
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(aB)+16)) = cG
	*(*int32)(unsafe.Add(a, uint32(aB)+20)) = cH
	nj = m.G2
	nk = m.G2
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	*(*int32)(unsafe.Add(a, uint32(nj))) = nl + 24
	hf = 0
	goto E
el:
	mK = m.G2
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	*(*int32)(unsafe.Add(a, uint32(mK))) = mM - 4
	mN = m.G2
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	a4 = mP
	goto em
en:
	mR = m.G0
	cw = mR - 16
	m.G0 = cw
	*(*int32)(unsafe.Add(a, uint32(cw)+12)) = eF
	cx = cw + 12
	ag = cw
	goto eo
ep:
	m.StepsLeft = b - 1
	mT = Fn7575(m, cx)
	a = m.M
	b = m.StepsLeft
	mU = m.G1
	if mU == 1 {
		cE = cx
		cF = aA
		cG = cu
		cH = cv
		cI = 0
		goto e
	}
	g9 = mT
	goto eq
er:
	mW = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	cy = mW
	goto es
et:
	m.StepsLeft = b - 1
	Fn7579(m, cy)
	a = m.M
	b = m.StepsLeft
	ha = 1
	mY = m.G1
	if mY == ha {
		cE = cy
		cF = aA
		cG = cu
		cH = cv
		cI = ha
		goto e
	}
	goto eu
ev:
	eG = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	hb = eG + 16
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(eG)+1)))
	if m0&32 != 0 {
		goto eH
	}
	hc = hb
eI:
	if ct != 0 {
		goto eJ
	}
	hd = ag + 8
eK:
	m2 = *(*int32)(unsafe.Add(a, uint32(eG+12)))
	cz = m2
	cA = hc
	cB = hd
	goto ew
eH:
	m1 = *(*int32)(unsafe.Add(a, uint32(hb)))
	hc = m1
	goto eI
eJ:
	hd = 0
	goto eK
ex:
	m.StepsLeft = b - 1
	m4 = Fn3250(m, cA, cz, cB, 0, aA, 7)
	a = m.M
	b = m.StepsLeft
	m5 = m.G1
	if m5 == 1 {
		cE = cz
		cF = aA
		cG = cA
		cH = cB
		cI = 2
		goto e
	}
	a5 = m4
	goto ey
ez:
	eH = aA
	goto eA
eB:
	if eH != 0 {
		cD = a5
		goto D
	}
	if a5 != 2 {
		cD = a5
		goto D
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	cC = m8
	goto eC
eD:
	m.StepsLeft = b - 1
	Fn3255(m, cC)
	a = m.M
	b = m.StepsLeft
	na = m.G1
	if na == 1 {
		cE = cC
		cF = eH
		cG = cA
		cH = cB
		cI = 3
		goto e
	}
	goto eE
eF:
	base.Wasm_trap_unreachable()
	for {
	}
eG:
	m.G0 = ag + 16
	if cD == 2 {
		goto eL
	}
	he = cD
eM:
	hf = he
	goto E
eL:
	he = 1
	goto eM
aX:
	a6 = cJ
	goto aY
aZ:
	np = m.G1
	if base.B2i32(np == 0)|base.B2i32(f == 9) != 0 {
		goto eN
	}
	hh = a3
eO:
	a7 = hh
	goto a0
eN:
	m.StepsLeft = b - 1
	nq = Fn5870(m, R)
	a = m.M
	b = m.StepsLeft
	nr = m.G1
	if nr == 1 {
		g = d
		h = X
		i = a6
		j = a3
		k = R
		l = c
		n = e
		o = A
		p = z
		q = v
		t = s
		r = 9
		goto a
	}
	hh = nq
	goto eO
a1:
	if 64 <= uint32(a7) {
		ir = d
		fz = X
		fA = a6
		fB = a7
		fC = R
		fD = c
		fE = e
		fF = A
		fG = z
		fH = v
		fL = s
		goto ci
	}
	nt = *(*int32)(unsafe.Add(a, uint32(w+16)))
	hi = a7 << 23
	hj = nt
	goto a2
a4:
	*(*int32)(unsafe.Add(a, uint32(X))) = D&-528482305 | C
	cK = base.B2i32(d != 7)
	goto a5
a6:
	if cK != 0 {
		fe = cK
		ff = X
		bi = C
		bj = D
		bk = c
		ak = e
		bq = s
		goto u
	}
	nw = base.B2i32(c == 2)
	if c == 2 {
		fe = nw
		ff = X
		bi = C
		bj = D
		bk = c
		ak = e
		bq = s
		goto u
	}
	eI = 0
	aC = base.B2i32(e == 2)
	goto a7
a8:
	if aC != 0 {
		eN = eI
		hA = aC
		T = e
		goto bk
	}
	cL = base.B2i32(e == 0)
	goto a9
ba:
	if cL != 0 {
		c3 = cL
		S = e
		goto n
	}
	hk = e & 3
	if hk != 0 {
		c3 = hk
		S = e
		goto n
	}
	hl = *(*int32)(unsafe.Add(a, uint32(e)))
	hm = base.B2i32(hl&31 != 5)
	if hl&31 != 5 {
		c3 = hm
		S = e
		goto n
	}
	eJ = hm
	goto bb
bc:
	cM = 0
	nA = m.G1
	if nA == 2 {
		goto eP
	}
	eK = e
	aE = 10
	cN = 1
	hn = cM
	cO = cM
	cP = cM
eQ:
	nL = m.G1
	if nL == 2 {
		goto eR
	}
	a8 = cM
eS:
	nS = m.G1
	if nS == 0 {
		goto eT
	}
	cR = eK
	ah = hn
eU:
	nU = m.G1
	ho = 0
	if base.B2i32(nU == ho)|base.B2i32(a8 == ho) != 0 {
		goto eV
	}
	hp = cR
eW:
	nX = m.G1
	if nX == 0 {
		goto eX
	}
	cS = hp
eY:
	nZ = m.G1
	if base.B2i32(nZ == 0)|base.B2i32(a8 == 1) != 0 {
		goto eZ
	}
e0:
	n1 = m.G1
	if n1 == 0 {
		goto e1
	}
	cT = cS
	cU = cO
	cV = cP
e2:
	n5 = m.G1
	if base.B2i32(n5 == 0)|base.B2i32(a8 == 2) != 0 {
		goto e3
	}
	a9 = cT
e4:
	n8 = m.G1
	if n8 != 0 {
		goto e5
	}
	eM = base.B2i32(cN == 0)
e6:
	n9 = m.G1
	if n9 == 0 {
		goto e7
	}
	cW = a9
e8:
	ob = m.G1
	if base.B2i32(ob == 0)|base.B2i32(a8 == 3) != 0 {
		goto e9
	}
fa:
	od = m.G1
	if od == 0 {
		goto fb
	}
	cX = cW
F:
	oe = m.G1
	if oe == 0 {
		goto fc
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	oo = m.G1
	if oo == 1 {
		g = eJ
		h = aC
		i = C
		j = D
		k = F
		l = c
		n = e
		o = A
		p = z
		q = v
		t = s
		r = 10
		goto a
	}
	hw = hv
	goto bd
eP:
	nB = m.G2
	nC = m.G2
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	*(*int32)(unsafe.Add(a, uint32(nB))) = nD - 24
	nE = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(nE)))
	nF = *(*int32)(unsafe.Add(a, uint32(aD)))
	nG = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	nH = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	nI = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	nJ = *(*int32)(unsafe.Add(a, uint32(aD)+20))
	nK = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	eK = nF
	aE = nK
	cN = nG
	hn = nH
	cO = nI
	cP = nJ
	goto eQ
f:
	of = m.G2
	og = *(*int32)(unsafe.Add(a, uint32(of)))
	*(*int32)(unsafe.Add(a, uint32(og))) = c2
	oh = m.G2
	oi = m.G2
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	*(*int32)(unsafe.Add(a, uint32(oh))) = oj + 4
	ok = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(ok)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = cY
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = cZ
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = cN
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(aF)+16)) = c0
	*(*int32)(unsafe.Add(a, uint32(aF)+20)) = c1
	ol = m.G2
	om = m.G2
	on = *(*int32)(unsafe.Add(a, uint32(om)))
	*(*int32)(unsafe.Add(a, uint32(ol))) = on + 24
	hv = 0
	goto G
eR:
	nM = m.G2
	nN = m.G2
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	*(*int32)(unsafe.Add(a, uint32(nM))) = nO - 4
	nP = m.G2
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	a8 = nR
	goto eS
eT:
	nT = m.G0
	cQ = nT - 16
	m.G0 = cQ
	*(*int32)(unsafe.Add(a, uint32(cQ)+12)) = eK
	cR = cQ + 12
	ah = cQ
	goto eU
eV:
	m.StepsLeft = b - 1
	nV = Fn7575(m, cR)
	a = m.M
	b = m.StepsLeft
	nW = m.G1
	if nW == 1 {
		cY = cR
		cZ = aE
		c0 = cO
		c1 = cP
		c2 = 0
		goto f
	}
	hp = nV
	goto eW
eX:
	nY = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	cS = nY
	goto eY
eZ:
	m.StepsLeft = b - 1
	Fn7579(m, cS)
	a = m.M
	b = m.StepsLeft
	hq = 1
	n0 = m.G1
	if n0 == hq {
		cY = cS
		cZ = aE
		c0 = cO
		c1 = cP
		c2 = hq
		goto f
	}
	goto e0
e1:
	eL = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	hr = eL + 16
	n2 = int32(*(*uint8)(unsafe.Add(a, uint32(eL)+1)))
	if n2&32 != 0 {
		goto fd
	}
	hs = hr
fe:
	if cN != 0 {
		goto ff
	}
	ht = ah + 8
fg:
	n4 = *(*int32)(unsafe.Add(a, uint32(eL+12)))
	cT = n4
	cU = hs
	cV = ht
	goto e2
fd:
	n3 = *(*int32)(unsafe.Add(a, uint32(hr)))
	hs = n3
	goto fe
ff:
	ht = 0
	goto fg
e3:
	m.StepsLeft = b - 1
	n6 = Fn3250(m, cU, cT, cV, 0, aE, 7)
	a = m.M
	b = m.StepsLeft
	n7 = m.G1
	if n7 == 1 {
		cY = cT
		cZ = aE
		c0 = cU
		c1 = cV
		c2 = 2
		goto f
	}
	a9 = n6
	goto e4
e5:
	eM = aE
	goto e6
e7:
	if eM != 0 {
		cX = a9
		goto F
	}
	if a9 != 2 {
		cX = a9
		goto F
	}
	oa = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	cW = oa
	goto e8
e9:
	m.StepsLeft = b - 1
	Fn3255(m, cW)
	a = m.M
	b = m.StepsLeft
	oc = m.G1
	if oc == 1 {
		cY = cW
		cZ = eM
		c0 = cU
		c1 = cV
		c2 = 3
		goto f
	}
	goto fa
fb:
	base.Wasm_trap_unreachable()
	for {
	}
fc:
	m.G0 = ah + 16
	if cX == 2 {
		goto fh
	}
	hu = cX
fi:
	hv = hu
	goto G
fh:
	hu = 1
	goto fi
be:
	c4 = c3
	goto bf
bg:
	or = m.G1
	if base.B2i32(or == 0)|base.B2i32(f == 11) != 0 {
		goto fj
	}
	hx = c4
fk:
	ba = hx
	goto bh
fj:
	m.StepsLeft = b - 1
	os = Fn5870(m, S)
	a = m.M
	b = m.StepsLeft
	ot = m.G1
	if ot == 1 {
		g = c4
		h = aC
		i = C
		j = D
		k = F
		l = c
		n = S
		o = A
		p = z
		q = v
		t = s
		r = 11
		goto a
	}
	hx = os
	goto fk
bi:
	hy = base.B2i32(64 <= uint32(ba))
	if 64 <= uint32(ba) {
		is = ba
		it = hy
		iu = C
		iv = D
		iw = F
		ix = c
		iy = S
		iz = A
		iA = z
		iB = v
		iE = s
		goto co
	}
	hz = hy
	goto bj
bl:
	eO = w + 20
	ow = int32(*(*uint16)(unsafe.Add(a, uint32(eO))))
	ox = ow&65472 | eN
	*(*uint16)(unsafe.Add(a, uint32(eO))) = uint16(ox)
	c5 = base.B2i32(c == 0)
	c6 = eO
	goto bm
bn:
	if c5 != 0 {
		bd = c5
		I = c
		goto o
	}
	hB = c & 3
	if hB != 0 {
		bd = hB
		I = c
		goto o
	}
	hC = *(*int32)(unsafe.Add(a, uint32(c)))
	hD = base.B2i32(hC&31 != 5)
	if hC&31 != 5 {
		bd = hD
		I = c
		goto o
	}
	eP = hD
	goto bo
bp:
	c7 = 0
	oA = m.G1
	if oA == 2 {
		goto fl
	}
	eQ = c
	aH = 10
	c8 = 1
	hE = c7
	c9 = c7
	da = c7
fm:
	oL = m.G1
	if oL == 2 {
		goto fn
	}
	bb = c7
fo:
	oS = m.G1
	if oS == 0 {
		goto fp
	}
	dc = eQ
	ai = hE
fq:
	oU = m.G1
	hF = 0
	if base.B2i32(oU == hF)|base.B2i32(bb == hF) != 0 {
		goto fr
	}
	hG = dc
fs:
	oX = m.G1
	if oX == 0 {
		goto ft
	}
	dd = hG
fu:
	oZ = m.G1
	if base.B2i32(oZ == 0)|base.B2i32(bb == 1) != 0 {
		goto fv
	}
fw:
	o1 = m.G1
	if o1 == 0 {
		goto fx
	}
	de = dd
	df = c9
	dg = da
fy:
	o5 = m.G1
	if base.B2i32(o5 == 0)|base.B2i32(bb == 2) != 0 {
		goto fz
	}
	bc = de
fA:
	o8 = m.G1
	if o8 != 0 {
		goto fB
	}
	eS = base.B2i32(c8 == 0)
fC:
	o9 = m.G1
	if o9 == 0 {
		goto fD
	}
	dh = bc
fE:
	pb = m.G1
	if base.B2i32(pb == 0)|base.B2i32(bb == 3) != 0 {
		goto fF
	}
fG:
	pd = m.G1
	if pd == 0 {
		goto fH
	}
	di = dh
H:
	pe = m.G1
	if pe == 0 {
		goto fI
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	po = m.G1
	if po == 1 {
		g = eP
		h = c6
		i = C
		j = D
		k = F
		l = c
		n = T
		o = A
		p = z
		q = v
		t = s
		r = 12
		goto a
	}
	hN = hM
	goto bq
fl:
	oB = m.G2
	oC = m.G2
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	*(*int32)(unsafe.Add(a, uint32(oB))) = oD - 24
	oE = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(oE)))
	oF = *(*int32)(unsafe.Add(a, uint32(aG)))
	oG = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	oH = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	oI = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	oJ = *(*int32)(unsafe.Add(a, uint32(aG)+20))
	oK = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	eQ = oF
	aH = oK
	c8 = oG
	hE = oH
	c9 = oI
	da = oJ
	goto fm
g:
	pf = m.G2
	pg = *(*int32)(unsafe.Add(a, uint32(pf)))
	*(*int32)(unsafe.Add(a, uint32(pg))) = dn
	ph = m.G2
	pi = m.G2
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	*(*int32)(unsafe.Add(a, uint32(ph))) = pj + 4
	pk = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(pk)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = dj
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = dk
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = c8
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(aI)+16)) = dl
	*(*int32)(unsafe.Add(a, uint32(aI)+20)) = dm
	pl = m.G2
	pm = m.G2
	pn = *(*int32)(unsafe.Add(a, uint32(pm)))
	*(*int32)(unsafe.Add(a, uint32(pl))) = pn + 24
	hM = 0
	goto I
fn:
	oM = m.G2
	oN = m.G2
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	*(*int32)(unsafe.Add(a, uint32(oM))) = oO - 4
	oP = m.G2
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)))
	bb = oR
	goto fo
fp:
	oT = m.G0
	db = oT - 16
	m.G0 = db
	*(*int32)(unsafe.Add(a, uint32(db)+12)) = eQ
	dc = db + 12
	ai = db
	goto fq
fr:
	m.StepsLeft = b - 1
	oV = Fn7575(m, dc)
	a = m.M
	b = m.StepsLeft
	oW = m.G1
	if oW == 1 {
		dj = dc
		dk = aH
		dl = c9
		dm = da
		dn = 0
		goto g
	}
	hG = oV
	goto fs
ft:
	oY = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	dd = oY
	goto fu
fv:
	m.StepsLeft = b - 1
	Fn7579(m, dd)
	a = m.M
	b = m.StepsLeft
	hH = 1
	o0 = m.G1
	if o0 == hH {
		dj = dd
		dk = aH
		dl = c9
		dm = da
		dn = hH
		goto g
	}
	goto fw
fx:
	eR = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	hI = eR + 16
	o2 = int32(*(*uint8)(unsafe.Add(a, uint32(eR)+1)))
	if o2&32 != 0 {
		goto fJ
	}
	hJ = hI
fK:
	if c8 != 0 {
		goto fL
	}
	hK = ai + 8
fM:
	o4 = *(*int32)(unsafe.Add(a, uint32(eR+12)))
	de = o4
	df = hJ
	dg = hK
	goto fy
fJ:
	o3 = *(*int32)(unsafe.Add(a, uint32(hI)))
	hJ = o3
	goto fK
fL:
	hK = 0
	goto fM
fz:
	m.StepsLeft = b - 1
	o6 = Fn3250(m, df, de, dg, 0, aH, 7)
	a = m.M
	b = m.StepsLeft
	o7 = m.G1
	if o7 == 1 {
		dj = de
		dk = aH
		dl = df
		dm = dg
		dn = 2
		goto g
	}
	bc = o6
	goto fA
fB:
	eS = aH
	goto fC
fD:
	if eS != 0 {
		di = bc
		goto H
	}
	if bc != 2 {
		di = bc
		goto H
	}
	pa = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	dh = pa
	goto fE
fF:
	m.StepsLeft = b - 1
	Fn3255(m, dh)
	a = m.M
	b = m.StepsLeft
	pc = m.G1
	if pc == 1 {
		dj = dh
		dk = eS
		dl = df
		dm = dg
		dn = 3
		goto g
	}
	goto fG
fH:
	base.Wasm_trap_unreachable()
	for {
	}
fI:
	m.G0 = ai + 16
	if di == 2 {
		goto fN
	}
	hL = di
fO:
	hM = hL
	goto I
fN:
	hL = 1
	goto fO
br:
	m.StepsLeft = b - 1
	pq = Fn8195(m, I)
	a = m.M
	b = m.StepsLeft
	pr = m.G1
	if pr == 1 {
		g = bd
		h = c6
		i = C
		j = D
		k = F
		l = I
		n = T
		o = A
		p = z
		q = v
		t = s
		r = 13
		goto a
	}
	be = pq
	goto bs
bt:
	aJ = c6
	goto bu
bv:
	if aJ != 0 {
		O = be
		bp = s
		goto bz
	}
	dX = base.I64_extend_i32_s(be>>1) * 1000000000
	hO = base.B2i32(2147483647 < uint64(dX+1073741824))
	if hO != 0 {
		eT = hO
		bo = dX
		goto bw
	}
	hP = 1
	Y = base.I32_wrap_i64(dX)<<(uint(hP)%32) | hP
	dr = aJ
	aM = dX
	goto p
bx:
	hQ = 0
	pv = m.G1
	if pv == 2 {
		goto fP
	}
	al = bo
	hR = hQ
	iC = 0
fQ:
	pB = m.G1
	if pB == 2 {
		goto fR
	}
	hS = hQ
fS:
	pI = m.G1
	if pI == 0 {
		goto fT
	}
	do = hR
	aa = iC
fU:
	pK = m.G1
	hU = 0
	if base.B2i32(pK == hU)|base.B2i32(hS == hU) != 0 {
		goto fV
	}
	U = do
fW:
	pN = m.G1
	if pN == 0 {
		goto fX
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	pZ = m.G1
	if pZ == 1 {
		g = eT
		h = aJ
		i = C
		j = D
		k = F
		l = I
		n = T
		o = A
		p = z
		q = v
		t = bo
		r = 14
		goto a
	}
	eX = eW
	goto by
fP:
	pw = m.G2
	px = m.G2
	py = *(*int32)(unsafe.Add(a, uint32(px)))
	*(*int32)(unsafe.Add(a, uint32(pw))) = py - 20
	pz = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(pz)))
	rN = *(*int64)(unsafe.Add(a, uint32(eU)))
	rO = *(*int64)(unsafe.Add(a, uint32(eU)+12))
	pA = *(*int32)(unsafe.Add(a, uint32(eU)+8))
	al = rN
	hR = pA
	iC = rO
	goto fQ
fY:
	pQ = m.G2
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)))
	*(*int32)(unsafe.Add(a, uint32(pR))) = 0
	pS = m.G2
	pT = m.G2
	pU = *(*int32)(unsafe.Add(a, uint32(pT)))
	*(*int32)(unsafe.Add(a, uint32(pS))) = pU + 4
	pV = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(pV)))
	*(*int64)(unsafe.Add(a, uint32(eV))) = al
	*(*int32)(unsafe.Add(a, uint32(eV)+8)) = do
	*(*int64)(unsafe.Add(a, uint32(eV)+12)) = aa
	pW = m.G2
	pX = m.G2
	pY = *(*int32)(unsafe.Add(a, uint32(pX)))
	*(*int32)(unsafe.Add(a, uint32(pW))) = pY + 20
	eW = 0
	goto r
fR:
	pC = m.G2
	pD = m.G2
	pE = *(*int32)(unsafe.Add(a, uint32(pD)))
	*(*int32)(unsafe.Add(a, uint32(pC))) = pE - 4
	pF = m.G2
	pG = *(*int32)(unsafe.Add(a, uint32(pF)))
	pH = *(*int32)(unsafe.Add(a, uint32(pG)))
	hS = pH
	goto fS
fT:
	if !(uint64(al+1073741824) <= 2147483647) {
		iD = al >> 63
		pJ = *(*int32)(unsafe.Add(a, _consts[48]))
		do = pJ
		aa = iD ^ al - iD
		goto fU
	}
	hT = 1
	eW = base.I32_wrap_i64(al)<<(uint(hT)%32) | hT
	goto r
fV:
	hV = 1
	m.StepsLeft = b - 1
	pL = Fn3221(m, do, 2, hV)
	a = m.M
	b = m.StepsLeft
	pM = m.G1
	if pM == hV {
		goto fY
	}
	U = pL
	goto fW
fX:
	hW = *(*int32)(unsafe.Add(a, uint32(U)))
	if hW&16384 != 0 {
		goto fZ
	}
	pO = *(*int32)(unsafe.Add(a, uint32(U+16)))
	*(*int64)(unsafe.Add(a, uint32(pO))) = aa
	if 4294967296 <= uint64(aa) {
		goto f0
	}
	hZ = base.B2i32(base.I32_wrap_i64(aa) != 0)
f1:
	*(*int32)(unsafe.Add(a, uint32(U+12))) = hZ
f2:
	if al < 0 {
		goto f3
	}
f4:
	eW = U
	goto r
fZ:
	*(*int64)(unsafe.Add(a, uint32(U+12))) = aa
	if base.I32_wrap_i64(aa) != 0 {
		goto f5
	}
	hX = 0
f6:
	if 4294967296 <= uint64(aa) {
		goto f7
	}
	hY = hX
f8:
	*(*int32)(unsafe.Add(a, uint32(U))) = hW&-16744449 | hY
	goto f2
f5:
	hX = 32768
	goto f6
f7:
	hY = 65536
	goto f8
f0:
	hZ = 2
	goto f1
f3:
	pP = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = pP & -8193
	goto f4
bA:
	dp = aJ
	goto bB
bC:
	if dp != 0 {
		aK = O
		bf = dp
		goto q
	}
	h0 = O & 2
	if h0 != 0 {
		aK = O
		bf = h0
		goto q
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(O)))
	h2 = base.B2i32(h1&31 != 10)
	if h1&31 != 10 {
		aK = O
		bf = h2
		goto q
	}
	dq = h2
	goto bD
bE:
	m.StepsLeft = b - 1
	p4 = Fn3284(m, O, 2000000001)
	a = m.M
	b = m.StepsLeft
	p5 = m.G1
	if p5 == 1 {
		g = O
		h = dq
		i = C
		j = D
		k = F
		l = I
		n = T
		o = A
		p = z
		q = v
		t = bp
		r = 15
		goto a
	}
	eY = p4
	goto bF
bG:
	*(*int32)(unsafe.Add(a, uint32(L))) = 2000000001
	goto bH
bI:
	h3 = 1
	m.StepsLeft = b - 1
	p9 = Fn8594(m, aK, 42, h3, L)
	a = m.M
	b = m.StepsLeft
	qa = m.G1
	if qa == h3 {
		g = aK
		h = bf
		i = C
		j = D
		k = F
		l = I
		n = T
		o = A
		p = z
		q = v
		t = bp
		r = 16
		goto a
	}
	h4 = p9
	goto bJ
bK:
	ds = dr
	goto bL
bM:
	if ds != 0 {
		h8 = ds
		h9 = C
		ia = D
		goto J
	}
	eZ = Y >> 1
	h5 = 1000000
	dt = base.I32_div_s(eZ, h5)
	du = dt * h5
	h6 = base.B2i32(eZ != du)
	if eZ != du {
		h8 = h6
		h9 = du
		ia = dt
		goto J
	}
	h7 = 1
	fb = h6
	fc = du
	fd = dt
	K = dt<<(uint(h7)%32) | h7
	goto bQ
J:
	e0 = h8
	e1 = h9
	e2 = ia
	goto bN
bO:
	e3 = 0
	qe = m.G1
	if qe == 2 {
		goto f9
	}
	J = Y
	Z = 2000001
	ib = e3
	ic = e3
ga:
	qn = m.G1
	if qn == 2 {
		goto gb
	}
	bg = e3
gc:
	qu = m.G1
	if qu == 0 {
		goto gd
	}
	dw = ib
	dx = ic
ge:
	qw = m.G1
	if qw == 0 {
		goto gf
	}
	e5 = dw
gg:
	qx = m.G1
	ih = 0
	if base.B2i32(qx == ih)|base.B2i32(bg == ih) != 0 {
		goto gh
	}
	e6 = Z
gi:
	qA = m.G1
	if qA == 0 {
		fa = e6
		goto K
	}
	P = e6
	dy = e5
s:
	qB = m.G1
	if qB != 0 {
		goto gj
	}
	bh = base.B2i32(P == 0)
gk:
	qC = m.G1
	if qC == 0 {
		goto gl
	}
	dz = P
gm:
	qE = m.G1
	if base.B2i32(qE == 0)|base.B2i32(bg == 1) != 0 {
		goto gn
	}
	e8 = dz
gp:
	qH = m.G1
	if qH == 0 {
		fa = e8
		goto K
	}
	aj = e8
t:
	qI = m.G1
	if base.B2i32(qI == 0)|base.B2i32(bg == 2) != 0 {
		goto gq
	}
	e9 = J
gr:
	qL = m.G1
	if base.B2i32(qL == 0)|base.B2i32(bg == 3) != 0 {
		goto gs
	}
	ii = aj
gt:
	fa = ii
K:
	qO = m.G1
	if qO == 0 {
		goto gu
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	qY = m.G1
	if qY == 1 {
		g = Y
		h = e0
		i = e1
		j = e2
		k = F
		l = I
		n = T
		o = A
		p = z
		q = v
		t = aM
		r = 17
		goto a
	}
	ik = ij
	goto bP
f9:
	qf = m.G2
	qg = m.G2
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	*(*int32)(unsafe.Add(a, uint32(qf))) = qh - 16
	qi = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(qi)))
	qj = *(*int32)(unsafe.Add(a, uint32(dv)))
	qk = *(*int32)(unsafe.Add(a, uint32(dv)+8))
	ql = *(*int32)(unsafe.Add(a, uint32(dv)+12))
	qm = *(*int32)(unsafe.Add(a, uint32(dv)+4))
	J = qj
	Z = qm
	ib = qk
	ic = ql
	goto ga
h:
	qP = m.G2
	qQ = *(*int32)(unsafe.Add(a, uint32(qP)))
	*(*int32)(unsafe.Add(a, uint32(qQ))) = dD
	qR = m.G2
	qS = m.G2
	qT = *(*int32)(unsafe.Add(a, uint32(qS)))
	*(*int32)(unsafe.Add(a, uint32(qR))) = qT + 4
	qU = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(qU)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dA
	*(*int32)(unsafe.Add(a, uint32(dE)+4)) = dB
	*(*int32)(unsafe.Add(a, uint32(dE)+8)) = dC
	*(*int32)(unsafe.Add(a, uint32(dE)+12)) = dx
	qV = m.G2
	qW = m.G2
	qX = *(*int32)(unsafe.Add(a, uint32(qW)))
	*(*int32)(unsafe.Add(a, uint32(qV))) = qX + 16
	ij = 0
	goto L
gb:
	qo = m.G2
	qp = m.G2
	qq = *(*int32)(unsafe.Add(a, uint32(qp)))
	*(*int32)(unsafe.Add(a, uint32(qo))) = qq - 4
	qr = m.G2
	qs = *(*int32)(unsafe.Add(a, uint32(qr)))
	qt = *(*int32)(unsafe.Add(a, uint32(qs)))
	bg = qt
	goto gc
gd:
	qv = m.G0
	e4 = qv - 16
	m.G0 = e4
	*(*int32)(unsafe.Add(a, uint32(e4)+12)) = Z
	dw = base.B2i32(J == 0)
	dx = e4
	goto ge
gf:
	if dw != 0 {
		P = Z
		dy = dw
		goto s
	}
	id = J & 3
	if id != 0 {
		P = Z
		dy = id
		goto s
	}
	ie = *(*int32)(unsafe.Add(a, uint32(J)))
	ig = base.B2i32(ie&31 != 14)
	if ie&31 != 14 {
		P = Z
		dy = ig
		goto s
	}
	e5 = ig
	goto gg
gh:
	m.StepsLeft = b - 1
	qy = Fn3474(m, J, Z)
	a = m.M
	b = m.StepsLeft
	qz = m.G1
	if qz == 1 {
		dA = J
		dB = Z
		dC = e5
		dD = 0
		goto h
	}
	e6 = qy
	goto gi
gj:
	bh = dy
	goto gk
gl:
	if bh != 0 {
		aj = P
		goto t
	}
	if P&3 != 0 {
		aj = P
		goto t
	}
	qD = *(*int32)(unsafe.Add(a, uint32(P)))
	if qD&31 != 4 {
		aj = P
		goto t
	}
	dz = dx + 12
	goto gm
gn:
	e7 = 1
	m.StepsLeft = b - 1
	qF = Fn8681(m, J, 3729, e7, dz)
	a = m.M
	b = m.StepsLeft
	qG = m.G1
	if qG == e7 {
		dA = J
		dB = dz
		dC = bh
		dD = e7
		goto h
	}
	e8 = qF
	goto gp
gq:
	m.StepsLeft = b - 1
	qJ = Fn6061(m, J, 15, 16851414, 16831807)
	a = m.M
	b = m.StepsLeft
	qK = m.G1
	if qK == 1 {
		dA = J
		dB = aj
		dC = bh
		dD = 2
		goto h
	}
	e9 = qJ
	goto gr
gs:
	m.StepsLeft = b - 1
	qM = Fn6848(m, e9, aj)
	a = m.M
	b = m.StepsLeft
	qN = m.G1
	if qN == 1 {
		dA = e9
		dB = aj
		dC = bh
		dD = 3
		goto h
	}
	ii = qM
	goto gt
gu:
	m.G0 = dx + 16
	ij = fa
	goto L
bR:
	if K == 0 {
		aL = K
		goto i
	}
	if K&3 != 0 {
		aL = K
		goto i
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if q0&31 != 15 {
		aL = K
		goto i
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(K+16)))
	if q1 != 3 {
		aL = K
		goto i
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(K+12)))
	aL = q2
i:
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aL
	bm = aL
	dG = fb
	dH = fc
	dI = fd
	dJ = I
	dK = T
	dY = aM
	goto v
bS:
	if ak != 2 {
		bl = w + 20
		dF = L + 12
		goto bT
	}
	il = w + 20
	q4 = int32(*(*uint16)(unsafe.Add(a, uint32(il))))
	im = q4 & 65472
	*(*uint16)(unsafe.Add(a, uint32(il))) = uint16(im)
	bm = 1
	dG = im
	dH = bi
	dI = bj
	dJ = bk
	dK = ak
	dY = bq
	goto v
bU:
	m.StepsLeft = b - 1
	q6 = Fn8282(m, ak, dF)
	a = m.M
	b = m.StepsLeft
	q7 = m.G1
	if q7 == 1 {
		g = bl
		h = dF
		i = bi
		j = bj
		k = F
		l = bk
		n = ak
		o = A
		p = z
		q = v
		t = bq
		r = 18
		goto a
	}
	fg = q6
	goto bV
bW:
	q9 = int32(*(*uint16)(unsafe.Add(a, uint32(bl))))
	ra = q9&65472 | fg
	*(*uint16)(unsafe.Add(a, uint32(bl))) = uint16(ra)
	rb = *(*int32)(unsafe.Add(a, uint32(L)+12))
	in = rb
	goto bX
bY:
	*(*int32)(unsafe.Add(a, uint32(w+4))) = bm
	goto bZ
b0:
	m.StepsLeft = b - 1
	Fn8291(m, w)
	a = m.M
	b = m.StepsLeft
	re = m.G1
	if re == 1 {
		g = bm
		h = dG
		i = dH
		j = dI
		k = F
		l = dJ
		n = dK
		o = A
		p = z
		q = v
		t = dY
		r = 19
		goto a
	}
	goto b1
b2:
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = L + 12
	m.G0 = L + 16
	m.StepsLeft = b
	return
b3:
	io = 1
	m.StepsLeft = b - 1
	Fn8570(m, bn, io, 8)
	a = m.M
	b = m.StepsLeft
	rh = m.G1
	if rh == io {
		g = bn
		h = dL
		i = dM
		j = dN
		k = dO
		l = dP
		n = dQ
		o = dR
		p = dS
		q = dT
		t = dZ
		r = 20
		goto a
	}
	goto b4
b5:
	base.Wasm_trap_unreachable()
	for {
	}
b7:
	rk = *(*int32)(unsafe.Add(a, _consts[7]))
	dU = rk
	goto b8
b9:
	m.StepsLeft = b - 1
	Fn3962(m, dU, 16883447, 0)
	a = m.M
	b = m.StepsLeft
	rm = m.G1
	if rm == 1 {
		g = dU
		h = fh
		i = fi
		j = fj
		k = fk
		l = fl
		n = fm
		o = fn
		p = fo
		q = fp
		t = fJ
		r = 21
		goto a
	}
	goto ca
cb:
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	rp = *(*int32)(unsafe.Add(a, _consts[7]))
	dV = rp
	goto ce
cf:
	m.StepsLeft = b - 1
	Fn3962(m, dV, 16883447, 0)
	a = m.M
	b = m.StepsLeft
	rr = m.G1
	if rr == 1 {
		g = dV
		h = fq
		i = fr
		j = fs
		k = ft
		l = fu
		n = fv
		o = fw
		p = fx
		q = fy
		t = fK
		r = 22
		goto a
	}
	goto cg
ch:
	base.Wasm_trap_unreachable()
	for {
	}
cj:
	ru = *(*int32)(unsafe.Add(a, _consts[7]))
	dW = ru
	goto ck
cl:
	m.StepsLeft = b - 1
	Fn3962(m, dW, 16883447, 0)
	a = m.M
	b = m.StepsLeft
	rw = m.G1
	if rw == 1 {
		g = dW
		h = fz
		i = fA
		j = fB
		k = fC
		l = fD
		n = fE
		o = fF
		p = fG
		q = fH
		t = fL
		r = 23
		goto a
	}
	goto cm
cn:
	base.Wasm_trap_unreachable()
	for {
	}
cp:
	rz = *(*int32)(unsafe.Add(a, _consts[7]))
	fI = rz
	goto cq
cr:
	m.StepsLeft = b - 1
	Fn3962(m, fI, 16883447, 0)
	a = m.M
	b = m.StepsLeft
	rB = m.G1
	if rB == 1 {
		g = fI
		h = it
		i = iu
		j = iv
		k = iw
		l = ix
		n = iy
		o = iz
		p = iA
		q = iB
		t = iE
		r = 24
		goto a
	}
	goto cs
ct:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8279(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
		eM = *(*int32)(unsafe.Add(a, _consts[55]))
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
	eP = Fn7908(m, 16787389, 3)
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
	*(*int32)(unsafe.Add(a, _consts[55])) = bN
	goto cB
P:
	if Y&1 != 0 {
		goto cC
	}
	m.StepsLeft = b - 1
	eT = Fn7914(m, Y)
	a = m.M
	b = m.StepsLeft
	bO = eT
cD:
	c0 = base.B2i32(bO != c)
	if c0 == 0 {
		goto cE
	}
	eW = *(*int32)(unsafe.Add(a, _consts[56]))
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
	eZ = Fn7908(m, 16890749, 3)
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
	*(*int32)(unsafe.Add(a, _consts[56])) = bQ
	goto cI
V:
	if aa&1 != 0 {
		goto cJ
	}
	m.StepsLeft = b - 1
	e3 = Fn7914(m, aa)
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
	e8 = Fn8186(m, c)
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
	fc = *(*int32)(unsafe.Add(a, _consts[57]))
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
		ab = 18731348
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
	c5 = 18732892
cU:
	ab = c5
	goto f
cS:
	ab = 18731344
	goto f
cR:
	ab = 18731340
	goto f
cT:
	c5 = 18731276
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
	fw = Fn8606(m, aZ, bV, bW, bX, bY, c8)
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
	Fn8291(m, d)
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
	Fn8296(m, d)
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
	Fn7533(m, o)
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
	if a2 == 18079216 {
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
	Fn3988(m, an, 18079216)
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
	Fn3989(m, C, 16876733)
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
	gq = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	gr = Fn6026(m, C)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(al))) = gr
	b4 = gq
	goto dp
dq:
	m.StepsLeft = b - 1
	Fn3962(m, b4, 16994340, al)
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
	Fn8257(m, a4, d)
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
	Fn4436(m, o, K)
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
	Fn8290(m, a9, dv)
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
	Fn4436(m, o, as)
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
	Fn4436(m, o, at)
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
	Fn4436(m, o, au)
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
	Fn4436(m, o, av)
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
	ha = Fn8185(m, n, o)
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
	he = Fn8186(m, n)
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
	hh = *(*int32)(unsafe.Add(a, _consts[57]))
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
	hC = Fn8606(m, bg, cn, co, cp, cq, dF)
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
	hR = Fn8185(m, N, o)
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
	ib = *(*int32)(unsafe.Add(a, _consts[7]))
	ct = ib
	cu = cs
	goto dJ
dK:
	m.StepsLeft = b - 1
	Fn3962(m, ct, 16994662, cu)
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
	it = Fn8188(m, bp)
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
	Fn8257(m, bs, v)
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
	Fn4436(m, o, O)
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
	Fn8290(m, v, dW)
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
	Fn4436(m, o, aA)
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
	Fn4436(m, o, aB)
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
	Fn4436(m, o, aC)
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
	Fn4436(m, o, aD)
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
	Fn8288(m, E, A, -1)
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
	Fn8257(m, bA, E)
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
	Fn4436(m, o, P)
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
	jw = Fn8195(m, bB)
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
	Fn7533(m, B)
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
	jE = Fn8183(m, B)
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
	Fn4436(m, B, F)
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
	Fn4072(m, B)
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
	Fn8258(m, q, bE)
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
	Fn4436(m, o, Q)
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
	j8 = Fn8202(m, o)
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
	Fn4072(m, o)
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
func Fn8492(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	eb = *(*int32)(unsafe.Add(a, _consts[41]))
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
	hW = *(*int32)(unsafe.Add(a, _consts[41]))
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
	Fn7533(m, c)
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
	h8 = *(*int32)(unsafe.Add(a, _consts[41]))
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
	ek = *(*int32)(unsafe.Add(a, _consts[58]))
	el = *(*int32)(unsafe.Add(a, _consts[41]))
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
	et = *(*int32)(unsafe.Add(a, _consts[41]))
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
	Fn9054(m, cw, bi, bf)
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
	i6 = *(*int32)(unsafe.Add(a, _consts[59]))
	bk = i6
	bl = eH
	goto cm
cn:
	if bk == 0 {
		goto ct
	}
	i8 = *(*int32)(unsafe.Add(a, _consts[60]))
	if i8 == 0 {
		cy = bk
		goto q
	}
	eI = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = eI
	bm = eI
	goto co
ct:
	cy = 18715472
	goto q
cp:
	m.StepsLeft = b - 1
	ja = Fn8833(m, bm)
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
	jr = Fn3361(m, c, N)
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
	jN = Fn4561(m, 16)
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
	jS = Fn4444(m, cF, bp)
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
	kq = *(*int32)(unsafe.Add(a, _consts[59]))
	bq = kq
	br = fa
	goto dn
do:
	if bq == 0 {
		goto du
	}
	ks = *(*int32)(unsafe.Add(a, _consts[60]))
	if ks == 0 {
		cI = bq
		goto y
	}
	fb = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = fb
	bs = fb
	goto dp
du:
	cI = 18715472
	goto y
dq:
	m.StepsLeft = b - 1
	ku = Fn8833(m, bs)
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
	kL = Fn3361(m, c, O)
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
	kP = Fn4444(m, fi, 16)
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
	Fn7945(m, cM, cO, cN)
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
	Fn4436(m, c, w)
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
	lQ = Fn9013(m, bx)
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
	lV = Fn5636(m, lU)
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
	Fn4436(m, c, H)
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
	my = *(*int32)(unsafe.Add(a, _consts[58]))
	mz = *(*int32)(unsafe.Add(a, _consts[41]))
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
	Fn9053(m, bC)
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
	mF = Fn7943(m, fK, an, af+12)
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
	mH = 18734416
	tY = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, _consts[61])) = tY + 1
	m.StepsLeft = b - 1
	mI = Fn7946(m, bD, an)
	a = m.M
	b = m.StepsLeft
	goto c
em:
	m.StepsLeft = b - 1
	Fn7474(m, aG, 4689)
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
	mM = 18734416
	tZ = *(*int64)(unsafe.Add(a, _consts[61]))
	t0 = int64(*(*uint32)(unsafe.Add(a, uint32(aG+12))))
	*(*int64)(unsafe.Add(a, _consts[61])) = tZ + t0
	mN = *(*int32)(unsafe.Add(a, uint32(aF+736)))
	if mN == an {
		goto c
	}
	m.StepsLeft = b - 1
	mO = Fn7946(m, bD, an)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn7465(m, aG)
	a = m.M
	b = m.StepsLeft
	goto c
ep:
	mQ = *(*int32)(unsafe.Add(a, _consts[41]))
	if mQ == 0 {
		goto eq
	}
er:
	m.G0 = af + 16
	goto E
eq:
	m.StepsLeft = b - 1
	Fn9056(m, af+8)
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
	nt = Fn9013(m, bK)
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
	ny = Fn5636(m, nx)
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
	Fn8493(m, bM, 0, bN)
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
	nO = *(*int32)(unsafe.Add(a, _consts[41]))
	if nO == 0 {
		goto eQ
	}
eR:
	bP = o - -64
	goto aY
eQ:
	bO = *(*int32)(unsafe.Add(a, _consts[58]))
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
	Fn8494(m, bP)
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
	nW = *(*int32)(unsafe.Add(a, _consts[38]))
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
	n0 = Fn8393(m, w, bQ)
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
	n3 = *(*int32)(unsafe.Add(a, _consts[38]))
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
	n6 = *(*int32)(unsafe.Add(a, _consts[20]))
	if uint32(n6) <= uint32(aL) {
		df = bR
		goto I
	}
	dc = *(*int32)(unsafe.Add(a, _consts[21]))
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
	Fn8495(m, w, aM)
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
	oj = Fn8393(m, aq, bT)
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
	oo = Fn8399(m, aq, bV, 4621)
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
	ot = *(*int32)(unsafe.Add(a, _consts[20]))
	if uint32(ot) <= uint32(aP) {
		dk = bW
		goto K
	}
	dh = *(*int32)(unsafe.Add(a, _consts[21]))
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
	oR = Fn6026(m, aQ)
	a = m.M
	b = m.StepsLeft
	dl = oR
	goto ff
fg:
	m.StepsLeft = b - 1
	oT = Fn7526(m, dl, aQ)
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
	o7 = Fn7534(m, P, 16943716, 2)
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
	pu = Fn6063(m, I, 5, 16860276, 3377)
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
	py = Fn7602(m, do, bZ)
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
	pM = Fn7495(m, P)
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
	Fn8495(m, w, aS)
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
	p9 = *(*int32)(unsafe.Add(a, _consts[20]))
	if uint32(p9) <= uint32(aV) {
		dx = b1
		goto R
	}
	du = *(*int32)(unsafe.Add(a, _consts[21]))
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
	qx = Fn6026(m, aW)
	a = m.M
	b = m.StepsLeft
	dz = qx
	goto f1
f2:
	m.StepsLeft = b - 1
	qz = Fn7526(m, dz, aW)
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
	qN = Fn7534(m, R, 16943716, 2)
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
	ra = Fn6063(m, J, 5, 16860276, 3377)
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
	re = Fn7602(m, dC, dG)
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
	rs = Fn7495(m, R)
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
	sl = *(*int32)(unsafe.Add(a, _consts[59]))
	b9 = sl
	ca = ha
	goto gX
gY:
	if b9 == 0 {
		goto g4
	}
	sn = *(*int32)(unsafe.Add(a, _consts[60]))
	if sn == 0 {
		dM = b9
		goto Z
	}
	hb = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ca)+12)) = hb
	cb = hb
	goto gZ
g4:
	dM = 18715472
	goto Z
g0:
	m.StepsLeft = b - 1
	sp = Fn8833(m, cb)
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
	sJ = Fn7433(m, aZ, cd, a0)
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
	Fn4436(m, E, as)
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
	s7 = *(*int32)(unsafe.Add(a, _consts[43]))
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
	to = Fn7643(m, co)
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
	Fn3962(m, a2, 16993413, o)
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
	Fn4072(m, av)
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
	tK = *(*int32)(unsafe.Add(a, _consts[62]))
	d4 = tK
	goto bY
bZ:
	m.StepsLeft = b - 1
	Fn3962(m, d4, 16820701, 0)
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
