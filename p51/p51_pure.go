package p51

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p41"
	"math"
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
	ln = Fn2931(m, dW)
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
	lr = Fn2814(m, cv, cu, 5, bP)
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
	lw = Fn2814(m, cw, cu, 8197, 24)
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
	lA = Fn2969(m, bi, hl)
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
	lS = Fn1948(m, aX, cx)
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
	ek = 16805977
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
	ev = 16805916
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
	eG = 16808390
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
	eL = 16808445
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
	eQ = 16808305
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
	eY = 16808351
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
	e9 = 16806011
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
	fj = 16806011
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
	ft = 16806011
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
	fD = 16805948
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
	Fn5915(m, ay, dj)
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
	r9 = Fn5867(m, 18620560, dl, iS)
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
	Fn2365(m, 16833444, 0)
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
	Fn2365(m, 16833444, 0)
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
	sP = Fn5880(m, dn)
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
	gG = 16808305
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
	hT = Fn6292(m, 16805068, 4)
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
	hX = Fn6978(m, J, bF, eQ, eQ)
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
	ix = Fn5881(m, dm, bX, dl, dn)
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
	Fn2345(m, cl, 16936162, fH)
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
	jt = Fn2811(m, cm, fJ, 32794, 1610612736, fJ, 16)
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
	Fn2821(m)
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
	jy = Fn2944(m, aY)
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
	j8 = Fn1633(m, co, -1, dM, fU, cp, 7)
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
	Fn2393(m, co)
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
	Fn2967(m, ks)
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
	kw = Fn6292(m, 16821289, 4)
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
	kA = Fn6298(m, dQ)
	a = m.M
	b = m.StepsLeft
	cq = kA
	goto aD
aE:
	m.StepsLeft = b - 1
	kC = Fn3127(m, X, cq, a6)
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
	kJ = Fn6292(m, 16886088, 3)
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
	kN = Fn6298(m, dS)
	a = m.M
	b = m.StepsLeft
	ct = kN
	goto aP
aQ:
	m.StepsLeft = b - 1
	kP = Fn3127(m, X, ct, 6)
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
	Fn2345(m, cH, 16936162, gj)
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
	lt = Fn2811(m, cI, gl, 32794, 1610612736, gl, 16)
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
	Fn2821(m)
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
	ly = Fn2944(m, bc)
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
	md = Fn1633(m, cK, -1, ec, gA, cL, 7)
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
	Fn2393(m, cK)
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
	Fn2967(m, mx)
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
	mB = Fn6292(m, 16826563, 3)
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
	mF = Fn6298(m, eg)
	a = m.M
	b = m.StepsLeft
	cM = mF
	goto bd
be:
	m.StepsLeft = b - 1
	mH = Fn3127(m, X, cM, bk)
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
	Fn2345(m, c1, 16936162, gY)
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
	nj = Fn2811(m, c2, g0, 32794, 1610612736, g0, 16)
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
	Fn2821(m)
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
	no = Fn2944(m, bo)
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
	nY = Fn1633(m, c4, -1, ez, hb, c5, 7)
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
	Fn2393(m, c4)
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
	Fn2967(m, oi)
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
	om = Fn6292(m, 16781005, 4)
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
	oq = Fn6298(m, eD)
	a = m.M
	b = m.StepsLeft
	c6 = oq
	goto bA
bB:
	m.StepsLeft = b - 1
	os = Fn3127(m, X, c6, bv)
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
	oz = Fn6292(m, 16822810, 5)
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
	oD = Fn6298(m, eF)
	a = m.M
	b = m.StepsLeft
	eG = oD
	goto bM
bN:
	m.StepsLeft = b - 1
	oF = Fn3127(m, X, eG, q)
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
	gH = Fn8174(m, aa, ei, u, aW)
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
	gN = Fn5919(m, aY, aZ, u)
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
	gW = Fn8174(m, ag, eA, v, a1)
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
	g2 = Fn5919(m, a3, a4, v)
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
	hd = Fn8174(m, am, eQ, w, a6)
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
	hj = Fn5919(m, a8, a9, w)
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
	ht = Fn8174(m, x, e4, as, bb)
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
	Fn2345(m, b1, 16819389, 0)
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
	hE = Fn5919(m, b4, b5, bc)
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
	c9 = 16875200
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
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = 3467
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
	h6 = Fn5797(m, db, c9, b9)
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
	iw = Fn8174(m, ax, fr, z, bi)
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
	iD = Fn5919(m, bl, bk, z)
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
	iZ = Fn8174(m, s, fK, U, bq)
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
	Fn2345(m, cq, 16819389, 0)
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
	i8 = Fn5919(m, ct, s, bs)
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
	jg = Fn8174(m, aI, fX, G, bt)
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
	jl = Fn5919(m, bu, bv, G)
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
	Fn2345(m, cC, 16819389, 0)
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
	Fn2345(m, cD, 16819389, 0)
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
	Fn2345(m, cE, 16819389, 0)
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
	Fn2345(m, cF, 16819389, 0)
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
	Fn2345(m, d9, 16819389, 0)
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
	fF = base.B2i32(a7 == 17181016)
	if a7 == 17181016 {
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
	Fn2371(m, aq, 17181016)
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
	jZ = Fn4254(m, ba)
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
	j4 = Fn4254(m, ar)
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
	kb = Fn2827(m, k, 8)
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
	kG = Fn4447(m, at, 5, 16845851, 3377)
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
	le = Fn4447(m, au, 5, 16845851, 3377)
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
	lO = Fn1919(m, aD)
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
	lR = Fn1926(m, d9)
	a = m.M
	b = m.StepsLeft
	ea = lR
	goto cH
cI:
	m.StepsLeft = b - 1
	lT = Fn5910(m, aD, ea, d4, 0, 2)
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
	mt = Fn1919(m, aE)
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
	mw = Fn1926(m, ej)
	a = m.M
	b = m.StepsLeft
	ek = mw
	goto cY
cZ:
	m.StepsLeft = b - 1
	my = Fn5910(m, aE, ek, ee, 0, 2)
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
	m7 = Fn4447(m, av, 5, 16845851, 3377)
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
	nc = Fn5968(m, cx, bi)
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
	Fn2345(m, cz, 16852035, 0)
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
	Fn2345(m, eq, 16821241, 0)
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
	nT = Fn4447(m, aw, 5, 16845851, 3377)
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
	nY = Fn5968(m, cG, bm)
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
	Fn2345(m, cI, 16852035, 0)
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
	Fn2345(m, ew, 16821241, 0)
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
	eB = Fn8209(m, 8)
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
	cR = Fn8209(m, 128)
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
	o0 = Fn8202(m, S)
	a = m.M
	b = m.StepsLeft
	eR = o0 + 1
	m.StepsLeft = b - 1
	ao = Fn8209(m, eR)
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
	o1 = Fn8202(m, L)
	a = m.M
	b = m.StepsLeft
	eS = o1 + 1
	m.StepsLeft = b - 1
	am = Fn8209(m, eS)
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
	cZ = Fn8212(m, W, ik)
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
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = 16849350
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = 16886452
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 16787752
	eX = aQ
	goto fq
fr:
	m.StepsLeft = b - 1
	pk = Fn8169(m, 18622928, 16974679, eX)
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
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = 16849350
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = 16886452
	*(*int32)(unsafe.Add(a, uint32(aR))) = 16937755
	e0 = aR
	goto fB
fC:
	m.StepsLeft = b - 1
	pR = Fn8169(m, 18622928, 16974679, e0)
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
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = 16849350
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = 16886452
	*(*int32)(unsafe.Add(a, uint32(aS))) = 16862222
	e6 = aS
	goto fM
fN:
	m.StepsLeft = b - 1
	qo = Fn8169(m, 18622928, 16974679, e6)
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
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = 16849350
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = 16886452
	*(*int32)(unsafe.Add(a, uint32(aT))) = 16781648
	fc = aT
	goto fX
fY:
	m.StepsLeft = b - 1
	qV = Fn8169(m, 18622928, 16974679, fc)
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
	Fn8210(m, aU)
	a = m.M
	b = m.StepsLeft
	iR = fd
	goto ep
f3:
	m.StepsLeft = b - 1
	Fn8210(m, aW)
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
	Fn8210(m, iQ)
	a = m.M
	b = m.StepsLeft
	goto gd
ge:
	m.StepsLeft = b - 1
	Fn8210(m, iP)
	a = m.M
	b = m.StepsLeft
	goto gf
f7:
	m.StepsLeft = b - 1
	Fn8210(m, ap)
	a = m.M
	b = m.StepsLeft
	goto f8
f9:
	m.StepsLeft = b - 1
	Fn8210(m, aV)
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
	Fn2372(m, aY, 16816245)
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
	Fn2348(m, aZ, 7)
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
	Fn2348(m, b2, 7)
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
	Fn2348(m, a0, 7)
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
	Fn2345(m, dK, 16920948, 0)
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
	Fn2345(m, dL, 16787341, 0)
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
	Fn2345(m, fv, 16810140, dM)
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
func Fn759(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16814506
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16876512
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16870186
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16817942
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16870463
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16818066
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16888065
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16815944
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16888067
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16844022
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	j = c
	k = f
	goto a
as:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16814506
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	fR = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fR
	j = c
	k = f
	goto a
au:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16792641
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
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = 16819363
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = 16886321
	*(*int32)(unsafe.Add(a, uint32(P))) = 16818610
	bT = P
	goto br
bs:
	m.StepsLeft = d - 1
	gf = Fn8169(m, 18622928, 16974679, bT)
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
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 16792573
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
	iF = Fn1919(m, bZ)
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
	jk = Fn1919(m, b3)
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
	jA = Fn5458(m, b4, k, a0, J)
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
	j4 = Fn1915(m, dt)
	a = m.M
	b = m.StepsLeft
	du = j4
	dv = j3
	goto cu
cv:
	m.StepsLeft = b - 1
	j6 = Fn5906(m, dv, b9, ds, du)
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
	kP = Fn1919(m, ch)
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
	k5 = Fn5458(m, ba, aF, a9, l)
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
	lH = Fn1915(m, dS)
	a = m.M
	b = m.StepsLeft
	dT = lH
	dU = lG
	goto c6
c7:
	m.StepsLeft = b - 1
	lJ = Fn5906(m, dU, cu, dR, dT)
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
	mh = Fn5458(m, d, H, G, ad)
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
	mM = Fn1915(m, d6)
	a = m.M
	b = m.StepsLeft
	d7 = mM
	d8 = mL
	goto ds
dt:
	m.StepsLeft = b - 1
	mO = Fn5906(m, d8, cI, d5, d7)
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
	nj = Fn5463(m, d, L, aa, o)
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
	nF = Fn5458(m, d, V, bG, o)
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
	n7 = Fn1915(m, ey)
	a = m.M
	b = m.StepsLeft
	ez = n7
	eA = n6
	goto d1
d2:
	m.StepsLeft = b - 1
	n9 = Fn5906(m, eA, c1, ex, ez)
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
func Fn1740(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	hz = Fn2827(m, dP, 80)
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
	hV = Fn5806(m, 18005712, a3)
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
	ih = Fn5831(m, a4, z, 1127, A)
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
	Fn2896(m, d)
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
	io = Fn5821(m, a5, d, 0)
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
	iO = Fn2944(m, 16)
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
	iT = Fn2827(m, ca, a9)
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
	jr = Fn2944(m, 16)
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
	jw = Fn2827(m, cj, bc)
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
	Fn6331(m, am, 1128, be)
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
	jS = Fn3310(m, aw)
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
	Fn2819(m, d, L)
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
	eG = *(*int32)(unsafe.Add(a, _consts[26]))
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
	j4 = Fn2800(m, cs)
	a = m.M
	b = m.StepsLeft
	eI = j4
du:
	ax = *(*int32)(unsafe.Add(a, uint32(N&-65536)))
	j6 = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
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
	j3 = *(*int32)(unsafe.Add(a, _consts[28]))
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
	kA = Fn5834(m, bj, 3978, aC)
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
	kF = Fn5766(m, bk, 3979, bl)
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
	kK = Fn6823(m, cw, aA)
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
	lk = Fn2944(m, 16)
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
	lp = Fn2827(m, cN, bn)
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
	Fn6331(m, T, 1129, bp)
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
	lK = Fn6351(m, aF)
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
	ma = Fn2825(m, fs, 16, 18007104)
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
	mg = Fn4985(m, ae)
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
	ml = Fn2827(m, fH, bu)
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
	Fn2819(m, d, O)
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
	Fn2819(m, d, aG)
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
	mW = Fn5818(m, aI, aJ, ag)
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
	Fn6345(m, aL, 4029)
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
	Fn6345(m, bG, 4030)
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
	nB = Fn2827(m, f9, 80)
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
	nW = Fn5806(m, 18005712, bH)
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
	oh = Fn5831(m, ar, bI, 1127, H)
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
	Fn2896(m, e)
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
	oo = Fn5821(m, bJ, e, 0)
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
	oO = Fn2944(m, 16)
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
	oT = Fn2827(m, dp, bM)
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
	pr = Fn2944(m, 16)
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
	pw = Fn2827(m, dy, bP)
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
	Fn6331(m, aj, 1128, aQ)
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
	Fn2819(m, e, aR)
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
	Fn2819(m, e, as)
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
func Fn2186(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, c, d, g, h, e int32
	f = m.G0
	b = f - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	d = *(*int32)(unsafe.Add(a, uint32(c+28)))
	g = *(*int32)(unsafe.Add(a, uint32(d+248)))
	if g == 0 {
		h = *(*int32)(unsafe.Add(a, uint32(d+244)))
		e = h
	} else {
		e = 2
	}
	m.G0 = b + 16
	return e
}
func Fn3876(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, dS, dT, dU, dV, dW, z, dX, dY, dZ, d0, d1, d2, d3, d4, d5 int32
	var d6, d7, d, ck, cl, cm, cn, co, cp, cq, cr, r, f, d8, d9, ea int32
	var eb, ec, ed, ee, e, ef, eg, P, cs, c, ct, t, s, v, u, w int32
	var ab, ac, eh, cu, A, B, ei, ej, ad, aJ, ek, cv, cw, el, em, H int32
	var en, ae, eo, ep, cx, eq, af, aK, aL, aM, er, bH, es, et, ag, eu int32
	var cy, bI, cz, ev, cA, ew, cB, ex, bJ, aN, bK, bL, bM, ey, ez, eA int32
	var J, eB, eC, cC, cD, cE, cF, eD, cG, N, ah, G, cH, cI, bN, eE int32
	var eF, ai, aO, eG, eH, eI, Q, eJ, aj, cJ, eK, cK, eL, ak, aP, aQ int32
	var aR, aS, eM, cL, eN, eO, al, eP, cM, bO, cN, eQ, aT, bP, eR, eS int32
	var cO, aU, bQ, bR, aV, eT, eU, eV, K, eW, eX, cP, cQ, cR, cS, eY int32
	var cT, aW, bS, am, cU, cV, cW, aX, eZ, e0, aY, aZ, a0, a1, e1, cX int32
	var e2, e3, an, e4, cY, cZ, c0, e5, a2, bT, c1, ao, c2, c3, a3, e6 int32
	var e7, a4, a5, a6, a7, e8, c4, e9, fa, ap, fb, c5, c6, c7, fc, R int32
	var S, T, bU, c8, bV, bW, fd, aq, fe, c9, ff, fg, bX, fh, da, fi int32
	var a8, a9, ba, bY, fj, db, fk, fl, ar, fm, dc, dd, de, fn, bb, bc int32
	var bd, be, bZ, b0, b1, fo, df, fp, fq, b2, fr, bf, bg, bh, bi, b3 int32
	var b4, b5, fs, ft, fu, b6, fv, x, C, D, I, dg, dh, bj, fw, di int32
	var dj, bk, bl, fx, fy, fz, b7, fA, E, fB, b8, bm, as, fC, bn, dk int32
	var fD, dl, dm, dn, b9, do, U, at, fE, dp, dq, fF, fG, fH, fI, au int32
	var ca, av, V, bo, fJ, bp, bq, fK, dr, fL, fM, aw, fN, ds, dt, du int32
	var fO, br, ax, dv, fP, bs, bt, fQ, dw, fR, fS, ay, fT, dx, dy, dz int32
	var fU, W, az, bu, bv, bw, dA, bx, by, fV, aA, fW, fX, fY, X, aB int32
	var aC, aD, aE, Y, aF, aG, fZ, cb, cc, dB, f0, f1, dC, dD, dE, dF int32
	var dG, aH, O, Z, aa, cd, ce, cf, cg, f2, f3, dH, f4, bz, bA, bB int32
	var bC, bD, f5, dI, f6, f7, aI, f8, ch, ci, dJ, f9, dK, ga, gb, bE int32
	var bF, dL, cj, dM, gc, dN, gd, ge, bG, gf, dO, dP, gg, y, gh, g int32
	var h, i, j, k, l, n, o, p, q, gi, gj, gk, gl, gm, gn, F int32
	var gp, gq, gr int32
	var dQ, dR int64
	L = 0
	dS = m.G1
	if dS == 2 {
		goto f
	}
	d = l0
	ck = l1
	cl = l2
	cm = l3
	cn = l4
	co = L
	cp = L
	cq = L
	cr = L
	r = L
	f = L
g:
	d8 = m.G1
	if d8 == 2 {
		goto h
	}
	e = L
i:
	ef = m.G1
	if ef == 0 {
		goto j
	}
	c = cp
	ct = cq
k:
	t = ck
	s = cl
	v = cm
	u = cn
	w = co
	ab = ct
	ac = cr
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eh = m.G1
	if eh == 0 {
		goto l
	}
	A = ab
	B = ac
m:
	ei = m.G1
	if ei == 0 {
		goto n
	}
	ad = w
	aJ = A
o:
	ek = m.G1
	cv = 0
	if base.B2i32(ek == cv)|base.B2i32(e == cv) != 0 {
		goto p
	}
	H = B
q:
	en = m.G1
	if en == 0 {
		goto r
	}
	af = s
	aK = v
	aL = ad
	aM = aJ
s:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(e == 1) != 0 {
		goto t
	}
	ag = aK
u:
	eu = m.G1
	if eu == 0 {
		goto v
	}
	aN = t
	bK = ag
	bL = aL
	bM = aM
w:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(e == 2) != 0 {
		goto x
	}
	J = bK
y:
	eB = m.G1
	if eB == 0 {
		goto z
	}
	N = aN
	ah = af
	G = J
	cH = bL
	cI = bM
	bN = H
A:
	eE = m.G1
	if eE == 0 {
		goto B
	}
	ai = cH
	aO = cI
C:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(e == 3) != 0 {
		goto D
	}
	Q = bN
E:
	eJ = m.G1
	if eJ == 0 {
		goto F
	}
	ak = ah
	aP = u
	aQ = ai
	aR = aO
	aS = Q
G:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(e == 4) != 0 {
		goto H
	}
	al = aQ
I:
	eP = m.G1
	if eP == 0 {
		goto J
	}
	aU = N
	bQ = aP
	bR = al
	aV = aS
K:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(e == 5) != 0 {
		goto L
	}
	K = bQ
M:
	eW = m.G1
	if eW == 0 {
		goto N
	}
	aW = aU
	bS = ak
	am = G
	cU = K
	cV = bR
	cW = aR
	aX = aV
O:
	eZ = m.G1
	if eZ == 0 {
		goto P
	}
	aY = bS
	aZ = cU
	a0 = cV
	a1 = cW
Q:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(e == 6) != 0 {
		goto R
	}
	an = aY
S:
	e4 = m.G1
	if e4 == 0 {
		goto T
	}
	a2 = aW
	bT = an
	c1 = am
	ao = aZ
	c2 = a0
	c3 = a1
	a3 = aX
U:
	e6 = m.G1
	if e6 == 0 {
		goto V
	}
	a4 = bT
	a5 = c1
	a6 = c2
	a7 = c3
W:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(e == 7) != 0 {
		goto X
	}
	ap = a4
Y:
	fb = m.G1
	if fb == 0 {
		goto Z
	}
	R = a2
	S = ap
	T = a5
	bU = ao
	c8 = a6
	bV = a7
	bW = a3
aa:
	fd = m.G1
	if fd != 0 {
		goto ab
	}
	aq = 1
ac:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(e == 8) != 0 {
		goto ad
	}
	bX = bU
ae:
	fh = m.G1
	if fh == 0 {
		goto af
	}
	a8 = S
	a9 = bX
	ba = bV
	bY = bW
ag:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(e == 9) != 0 {
		goto ah
	}
	ar = a8
ai:
	fm = m.G1
	if fm == 0 {
		goto aj
	}
	bb = R
	bc = ar
	bd = T
	be = a9
	bZ = aq
	b0 = ba
	b1 = bY
ak:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(e == 10) != 0 {
		goto al
	}
	b2 = bZ
am:
	fr = m.G1
	if fr == 0 {
		y = b2
		goto b
	}
	bf = bb
	bg = bc
	bh = bd
	bi = be
	b3 = b2
	b4 = b0
	b5 = b1
an:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(e == 11) != 0 {
		goto ao
	}
	b6 = b3
ap:
	fv = m.G1
	if fv == 0 {
		y = b6
		goto b
	}
	x = bf
	C = bg
	D = bh
	I = bi
	dg = b6
	dh = b4
	bj = b5
aq:
	fw = m.G1
	if fw == 0 {
		goto ar
	}
	bk = dg
	bl = dh
as:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(e == 12) != 0 {
		goto at
	}
	b7 = bl
au:
	fA = m.G1
	if fA == 0 {
		goto av
	}
	au = C
	ca = bk
	av = b7
	V = bj
	bo = r
aw:
	fJ = m.G1
	if fJ == 0 {
		goto ax
	}
	bp = I
	bq = ca
ay:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(e == 13) != 0 {
		goto az
	}
	aw = au
aA:
	fN = m.G1
	if fN == 0 {
		goto aB
	}
	br = aw
	ax = bp
	dv = bq
aC:
	fP = m.G1
	if fP == 0 {
		goto aD
	}
	bs = D
	bt = dv
aE:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(e == 14) != 0 {
		goto aF
	}
	ay = br
aG:
	fT = m.G1
	if fT == 0 {
		goto aH
	}
	W = x
	az = ay
	bu = bs
	bv = ax
	bw = bt
	dA = av
	bx = V
	by = bo
aI:
	fV = m.G1
	if fV != 0 {
		goto aJ
	}
	aA = base.B2i32(c+160 == W)
aK:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(e == 15) != 0 {
		goto aL
	}
aM:
	fY = m.G1
	if fY == 0 {
		aH = W
		O = az
		Z = bu
		aa = bv
		cd = bw
		ce = aA
		cf = bx
		cg = by
		goto e
	}
	X = W
	aB = az
	aC = bu
	aD = bv
	aE = bw
	Y = aA
	aF = bx
	aG = by
d:
	fZ = m.G1
	if fZ == 0 {
		goto aN
	}
	dD = aE
	dE = Y
	dF = aF
	dG = aG
aO:
	aH = X
	O = aB
	Z = aC
	aa = aD
	cd = dD
	ce = dE
	cf = dF
	cg = dG
e:
	f2 = m.G1
	if f2 == 0 {
		goto aP
	}
	bz = cd
	bA = ce
	bB = cf
	bC = cg
	bD = f
aQ:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(e == 16) != 0 {
		goto aR
	}
	aI = bB
aS:
	f8 = m.G1
	if f8 == 0 {
		goto aT
	}
	bE = aH
	bF = O
	dL = aa
	cj = aI
	dM = bD
aU:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(e == 17) != 0 {
		goto aV
	}
	bG = bF
aW:
	gf = m.G1
	if gf == 0 {
		goto aX
	}
aY:
	y = bz
b:
	gh = m.G1
	if gh == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 44
	dW = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = *(*int32)(unsafe.Add(a, uint32(z)))
	dY = *(*int32)(unsafe.Add(a, uint32(z)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(z)+12))
	d0 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	d1 = *(*int32)(unsafe.Add(a, uint32(z)+20))
	d2 = *(*int32)(unsafe.Add(a, uint32(z)+24))
	d3 = *(*int32)(unsafe.Add(a, uint32(z)+28))
	d4 = *(*int32)(unsafe.Add(a, uint32(z)+32))
	d5 = *(*int32)(unsafe.Add(a, uint32(z)+36))
	d6 = *(*int32)(unsafe.Add(a, uint32(z)+40))
	d7 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	d = dX
	ck = d7
	cl = dY
	cm = dZ
	cn = d0
	co = d1
	cp = d2
	cq = d3
	cr = d4
	r = d5
	f = d6
	goto g
a:
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = q
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + 4
	gn = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(F))) = d
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(F)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(F)+40)) = p
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + 44
	m.StepsLeft = b
	return 0
h:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 4
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	e = ee
	goto i
j:
	eg = m.G0
	P = eg - 176
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+168)) = 0
	*(*int64)(unsafe.Add(a, uint32(P)+160)) = 0
	cs = P + 160
	*(*int32)(unsafe.Add(a, uint32(P)+172)) = cs
	c = P
	ct = cs
	goto k
l:
	cu = *(*int32)(unsafe.Add(a, uint32(s)))
	A = int32(uint32(cu)>>8)&127 - 22
	B = cu
	goto m
n:
	switch A {
	case 0:
	case 1:
		N = t
		ah = s
		G = v
		cH = w
		cI = A
		bN = B
		goto A
	default:
		x = t
		C = s
		D = v
		I = u
		dg = w
		dh = A
		bj = B
		goto aq
	case 21, 42, 47, 54:
		R = t
		S = s
		T = v
		bU = u
		c8 = w
		bV = A
		bW = B
		goto aa
	case 22, 37, 38, 39, 40, 41, 46, 74, 79, 82, 87, 88, 89:
		aW = t
		bS = s
		am = v
		cU = u
		cV = w
		cW = A
		aX = B
		goto O
	case 70:
		bb = t
		bc = s
		bd = v
		be = u
		bZ = w
		b0 = A
		b1 = B
		goto ak
	case 71:
		bf = t
		bg = s
		bh = v
		bi = u
		b3 = w
		b4 = A
		b5 = B
		goto an
	case 73, 75:
		a2 = t
		bT = s
		c1 = v
		ao = u
		c2 = w
		c3 = A
		a3 = B
		goto U
	case 77:
		W = t
		az = s
		bu = v
		bv = u
		bw = w
		dA = A
		bx = B
		by = r
		goto aI
	}
	ej = *(*int32)(unsafe.Add(a, uint32(s+24)))
	ad = 0
	aJ = ej
	goto o
p:
	cw = 0
	m.StepsLeft = b - 1
	el = Fn3898(m, d, t, aJ, cw, u)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		g = t
		h = s
		i = v
		j = u
		k = ad
		l = aJ
		n = B
		o = r
		p = f
		q = cw
		goto a
	}
	H = el
	goto q
r:
	if H == 0 {
		y = ad
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(s+28)))
	eo = base.B2i32(H != 2)
	if H != 2 {
		s = ae
		w = ad
		ab = eo
		ac = H
		goto c
	}
	if ae != 0 {
		goto a0
	}
	cx = -1
a1:
	eq = *(*int32)(unsafe.Add(a, uint32(ae+20)))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = u
	af = ae
	aK = cx
	aL = eq
	aM = c - -64
	goto s
a0:
	ep = *(*int32)(unsafe.Add(a, uint32(ae)))
	cx = ep >> 15
	goto a1
t:
	bH = 1
	m.StepsLeft = b - 1
	es = Fn3770(m, d, aK, aL, 23, bH, aM)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == bH {
		g = t
		h = af
		i = aK
		j = u
		k = aL
		l = aM
		n = H
		o = r
		p = f
		q = bH
		goto a
	}
	ag = es
	goto u
v:
	cy = t + 12
	bI = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(bI+4))) = ag
	*(*int32)(unsafe.Add(a, uint32(ag+8))) = bI
	*(*int32)(unsafe.Add(a, uint32(cy))) = ag
	cz = u + 28
	ev = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = ev + 1
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = cA
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	cB = c + 160
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = cB
	if ew&16 != 0 {
		goto a2
	}
	bJ = cA
a3:
	aN = bJ + 44
	bK = bJ
	bL = bI
	bM = cB
	goto w
a2:
	ex = *(*int32)(unsafe.Add(a, uint32(d+8)))
	bJ = ex
	goto a3
x:
	m.StepsLeft = b - 1
	ez = Fn3771(m, aN, 36)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		g = aN
		h = af
		i = bK
		j = u
		k = bL
		l = bM
		n = H
		o = r
		p = f
		q = 2
		goto a
	}
	J = ez
	goto y
z:
	*(*int64)(unsafe.Add(a, uint32(J))) = 1
	eC = *(*int32)(unsafe.Add(a, uint32(d+8)))
	cC = eC + 68
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = cD + 1
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE
	dQ = 4294967295
	*(*int64)(unsafe.Add(a, uint32(J+24))) = dQ
	*(*int64)(unsafe.Add(a, uint32(J+16))) = dQ
	*(*int32)(unsafe.Add(a, uint32(J+12))) = cD
	cF = J + 32
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(cF))))
	cG = eD & 192
	*(*uint8)(unsafe.Add(a, uint32(cF))) = uint8(cG)
	t = c + 160
	s = af
	v = J
	w = cE
	ab = cG
	ac = H
	goto c
B:
	eF = *(*int32)(unsafe.Add(a, uint32(ah+24)))
	ai = 0
	aO = eF
	goto C
D:
	m.StepsLeft = b - 1
	eH = Fn3898(m, d, N, aO, G, 0)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		g = N
		h = ah
		i = G
		j = u
		k = ai
		l = aO
		n = bN
		o = r
		p = f
		q = 3
		goto a
	}
	Q = eH
	goto E
F:
	if Q == 0 {
		y = ai
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(ah+28)))
	cJ = base.B2i32(Q != 2)
	if Q != 2 {
		t = N
		s = aj
		v = G
		w = ai
		ab = cJ
		ac = Q
		goto c
	}
	if aj != 0 {
		goto a4
	}
	cK = -1
a5:
	eL = *(*int32)(unsafe.Add(a, uint32(aj+20)))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = G
	ak = aj
	aP = c + 80
	aQ = cK
	aR = cJ
	aS = eL
	goto G
a4:
	eK = *(*int32)(unsafe.Add(a, uint32(aj)))
	cK = eK >> 15
	goto a5
H:
	cL = 1
	m.StepsLeft = b - 1
	eN = Fn3770(m, d, aQ, aS, 23, cL, aP)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == cL {
		g = N
		h = ak
		i = G
		j = aP
		k = aQ
		l = aR
		n = aS
		o = r
		p = f
		q = 4
		goto a
	}
	al = eN
	goto I
J:
	cM = N + 12
	bO = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(bO+4))) = al
	*(*int32)(unsafe.Add(a, uint32(al+8))) = bO
	*(*int32)(unsafe.Add(a, uint32(cM))) = al
	cN = G + 28
	eQ = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = eQ + 1
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = aT
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = c + 160
	eR = base.B2i32(bP&16 == aT)
	if bP&16 == aT {
		goto a6
	}
	eS = *(*int32)(unsafe.Add(a, uint32(d+8)))
	cO = eS
a7:
	aU = cO + 44
	bQ = eR
	bR = bP
	aV = bO
	goto K
a6:
	cO = aT
	goto a7
L:
	m.StepsLeft = b - 1
	eU = Fn3771(m, aU, 36)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		g = aU
		h = ak
		i = G
		j = bQ
		k = bR
		l = aR
		n = aV
		o = r
		p = f
		q = 5
		goto a
	}
	K = eU
	goto M
N:
	*(*int64)(unsafe.Add(a, uint32(K))) = 1
	eX = *(*int32)(unsafe.Add(a, uint32(d+8)))
	cP = eX + 68
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = cQ + 1
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR
	dR = 4294967295
	*(*int64)(unsafe.Add(a, uint32(K+24))) = dR
	*(*int64)(unsafe.Add(a, uint32(K+16))) = dR
	*(*int32)(unsafe.Add(a, uint32(K+12))) = cQ
	cS = K + 32
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	cT = eY & 192
	*(*uint8)(unsafe.Add(a, uint32(cS))) = uint8(cT)
	t = c + 160
	s = ak
	v = G
	u = K
	w = cR
	ab = cT
	ac = aV
	goto c
P:
	e0 = *(*int32)(unsafe.Add(a, uint32(bS+20)))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = am
	aY = e0
	aZ = c + 96
	a0 = 1
	a1 = aX >> 15
	goto Q
R:
	cX = 1
	m.StepsLeft = b - 1
	e2 = Fn3770(m, d, a1, aY, 23, cX, aZ)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == cX {
		g = aW
		h = aY
		i = am
		j = aZ
		k = a0
		l = a1
		n = aX
		o = r
		p = f
		q = 6
		goto a
	}
	an = e2
	goto S
T:
	cY = aW + 12
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(an+8))) = cZ
	*(*int32)(unsafe.Add(a, uint32(cY))) = an
	*(*int32)(unsafe.Add(a, uint32(cZ+4))) = an
	c0 = am + 28
	e5 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = e5 + 1
	y = a0
	goto b
V:
	e7 = *(*int32)(unsafe.Add(a, uint32(bT+20)))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = ao
	a4 = e7
	a5 = c + 112
	a6 = 1
	a7 = a3 >> 15
	goto W
X:
	c4 = 1
	m.StepsLeft = b - 1
	e9 = Fn3770(m, d, a7, a4, 23, c4, a5)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == c4 {
		g = a2
		h = a4
		i = a5
		j = ao
		k = a6
		l = a7
		n = a3
		o = r
		p = f
		q = 7
		goto a
	}
	ap = e9
	goto Y
Z:
	c5 = a2 + 12
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(ap+8))) = c6
	*(*int32)(unsafe.Add(a, uint32(c5))) = ap
	*(*int32)(unsafe.Add(a, uint32(c6+4))) = ap
	c7 = ao + 28
	fc = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = fc + 1
	y = a6
	goto b
ab:
	aq = c8
	goto ac
ad:
	c9 = 1
	m.StepsLeft = b - 1
	ff = Fn3774(m, d, R, S, c9)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == c9 {
		g = R
		h = S
		i = T
		j = bU
		k = aq
		l = bV
		n = bW
		o = r
		p = f
		q = 8
		goto a
	}
	bX = ff
	goto ae
af:
	if bX != 0 {
		da = *(*int32)(unsafe.Add(a, uint32(S)))
		fi = *(*int32)(unsafe.Add(a, uint32(S+20)))
		*(*int32)(unsafe.Add(a, uint32(c)+128)) = T
		a8 = fi
		a9 = c + 128
		ba = da >> 15
		bY = da
		goto ag
	}
	y = 0
	goto b
ah:
	db = 1
	m.StepsLeft = b - 1
	fk = Fn3770(m, d, ba, a8, 23, db, a9)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == db {
		g = R
		h = a8
		i = T
		j = a9
		k = aq
		l = ba
		n = bY
		o = r
		p = f
		q = 9
		goto a
	}
	ar = fk
	goto ai
aj:
	dc = R + 12
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(ar+8))) = dd
	*(*int32)(unsafe.Add(a, uint32(dc))) = ar
	*(*int32)(unsafe.Add(a, uint32(dd+4))) = ar
	de = T + 28
	fn = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(de))) = fn + 1
	y = aq
	goto b
al:
	df = 1
	m.StepsLeft = b - 1
	fp = Fn3874(m, d, bb, bc, df, bd, be)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == df {
		g = bb
		h = bc
		i = bd
		j = be
		k = bZ
		l = b0
		n = b1
		o = r
		p = f
		q = 10
		goto a
	}
	b2 = fp
	goto am
ao:
	m.StepsLeft = b - 1
	ft = Fn3874(m, d, bf, bg, 0, bh, bi)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == 1 {
		g = bf
		h = bg
		i = bh
		j = bi
		k = b3
		l = b4
		n = b5
		o = r
		p = f
		q = 11
		goto a
	}
	b6 = ft
	goto ap
ar:
	di = 0
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = di
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = 0
	dj = c + 144
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = dj
	bk = di
	bl = dj
	goto as
at:
	m.StepsLeft = b - 1
	fy = Fn3774(m, d, bl, C, 0)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		g = x
		h = C
		i = D
		j = I
		k = bk
		l = bl
		n = bj
		o = r
		p = f
		q = 12
		goto a
	}
	b7 = fy
	goto au
av:
	if b7 == 0 {
		y = bk
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+148))
	fB = base.B2i32(E == 0)
	if E == 0 {
		aH = x
		O = C
		Z = D
		aa = I
		cd = fB
		ce = E
		cf = bj
		cg = r
		goto e
	}
	b8 = E
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b8)))
	as = *(*int32)(unsafe.Add(a, uint32(b8+4)))
	fC = base.B2i32(bm&-2 == 2)
	if bm&-2 == 2 {
		goto a9
	}
	if as != 0 {
		b8 = as
		goto a8
	}
	X = x
	aB = C
	aC = D
	aD = I
	aE = as
	Y = E
	aF = bm
	aG = fC
	goto d
a9:
	if as != 0 {
		goto ba
	}
bb:
	dm = *(*int32)(unsafe.Add(a, uint32(E)))
	if dm&-2 != 2 {
		goto bc
	}
	U = E
	at = dm
bd:
	fE = base.B2i32(at != 2)
	if at != 2 {
		X = x
		aB = C
		aC = D
		aD = I
		aE = U
		Y = E
		aF = at
		aG = fE
		goto d
	}
	dp = *(*int32)(unsafe.Add(a, uint32(U+12)))
	dq = base.B2i32(dp != 7)
	if dp != 7 {
		X = x
		aB = C
		aC = D
		aD = I
		aE = U
		Y = E
		aF = at
		aG = dq
		goto d
	}
	fF = *(*int32)(unsafe.Add(a, uint32(C)))
	fG = *(*int32)(unsafe.Add(a, uint32(U+24)))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = *(*int32)(unsafe.Add(a, uint32(C+20)))
	au = fI
	ca = U
	av = base.B2i32(fH&-3 == 0)
	V = fF >> 15
	bo = dq
	goto aw
ba:
	bn = as
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = *(*int32)(unsafe.Add(a, uint32(bn)))
	fD = base.B2i32(dk&-2 == 2)
	if dk&-2 == 2 {
		X = x
		aB = C
		aC = D
		aD = I
		aE = bn
		Y = E
		aF = bm
		aG = fD
		goto d
	}
	dl = *(*int32)(unsafe.Add(a, uint32(bn+4)))
	if dl != 0 {
		bn = dl
		goto be
	}
	goto bb
bc:
	dn = E
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(dn+4)))
	do = *(*int32)(unsafe.Add(a, uint32(b9)))
	if do&-2 != 2 {
		dn = b9
		goto bf
	}
	U = b9
	at = do
	goto bd
ax:
	if av != 0 {
		br = au
		ax = I
		dv = ca
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = D
	bp = c + 48
	bq = 1
	goto ay
az:
	dr = 1
	m.StepsLeft = b - 1
	fL = Fn3770(m, d, V, au, 23, dr, bp)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == dr {
		g = x
		h = au
		i = D
		j = bp
		k = bq
		l = av
		n = V
		o = bo
		p = f
		q = 13
		goto a
	}
	aw = fL
	goto aA
aB:
	ds = x + 12
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(aw+8))) = dt
	*(*int32)(unsafe.Add(a, uint32(ds))) = aw
	*(*int32)(unsafe.Add(a, uint32(dt+4))) = aw
	du = D + 28
	fO = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(du))) = fO + 1
	y = bq
	goto b
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ax
	bs = c + 32
	bt = 1
	goto aE
aF:
	dw = 1
	m.StepsLeft = b - 1
	fR = Fn3770(m, d, V, br, 23, dw, bs)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == dw {
		g = x
		h = br
		i = bs
		j = ax
		k = bt
		l = av
		n = V
		o = bo
		p = f
		q = 14
		goto a
	}
	ay = fR
	goto aG
aH:
	dx = x + 12
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(ay+8))) = dy
	*(*int32)(unsafe.Add(a, uint32(dx))) = ay
	*(*int32)(unsafe.Add(a, uint32(dy+4))) = ay
	dz = ax + 28
	fU = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = fU + 1
	y = bt
	goto b
aJ:
	aA = dA
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn3873(m, d, W, az, 0, aA)
	a = m.M
	b = m.StepsLeft
	fX = m.G1
	if fX == 1 {
		g = W
		h = az
		i = bu
		j = bv
		k = bw
		l = aA
		n = bx
		o = by
		p = f
		q = 15
		goto a
	}
	goto aM
aN:
	cb = X + 12
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	dB = cc + 4
	*(*int32)(unsafe.Add(a, uint32(dB))) = Y
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+156))
	*(*int32)(unsafe.Add(a, uint32(cb))) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+148))
	dC = f1 + 8
	*(*int32)(unsafe.Add(a, uint32(dC))) = cc
	dD = cb
	dE = dC
	dF = cc
	dG = dB
	goto aO
aP:
	f3 = *(*int32)(unsafe.Add(a, uint32(O)))
	dH = O + 20
	f4 = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aa
	bz = 1
	bA = dH
	bB = f3 >> 15
	bC = c + 16
	bD = f4
	goto aQ
aR:
	dI = 1
	m.StepsLeft = b - 1
	f6 = Fn3770(m, d, bB, bD, 15, dI, bC)
	a = m.M
	b = m.StepsLeft
	f7 = m.G1
	if f7 == dI {
		g = aH
		h = O
		i = Z
		j = aa
		k = bz
		l = bA
		n = bB
		o = bC
		p = bD
		q = 16
		goto a
	}
	aI = f6
	goto aS
aT:
	ch = aH + 12
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(aI+8))) = ci
	*(*int32)(unsafe.Add(a, uint32(ch))) = aI
	*(*int32)(unsafe.Add(a, uint32(ci+4))) = aI
	dJ = aa + 28
	f9 = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dK = f9 + 1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dK
	ga = *(*int32)(unsafe.Add(a, uint32(O)))
	gb = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	bE = ch
	bF = ga >> 15
	dL = dK
	cj = gb
	dM = ci
	goto aU
aV:
	dN = 1
	m.StepsLeft = b - 1
	gd = Fn3770(m, d, bF, cj, 23, dN, c)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == dN {
		g = bE
		h = bF
		i = Z
		j = dL
		k = bz
		l = bA
		n = cj
		o = bC
		p = dM
		q = 17
		goto a
	}
	bG = gd
	goto aW
aX:
	dO = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bG+8))) = dO
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG
	*(*int32)(unsafe.Add(a, uint32(dO+4))) = bG
	dP = Z + 28
	gg = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = gg + 1
	goto aY
aZ:
	m.G0 = c + 176
	m.StepsLeft = b
	return y
}
func Fn3902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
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
	eq = Fn3770(m, x, aC, aD, 59, cr, aE)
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
	ew = Fn3770(m, x, aF, aG, 82, bD, J)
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
	eD = Fn3770(m, x, aI, aH, 59, cv, aJ)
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
	eJ = Fn3770(m, x, aK, aL, 15, cx, aM)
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
	eQ = Fn3767(m, x, aN, aO, 9, cB, cB)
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
	eW = Fn3770(m, x, U, aP, 59, cD, V)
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
	e2 = Fn3770(m, x, aR, aQ, 23, cE, ai)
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
	e9 = Fn3770(m, x, aT, aV, 23, cJ, aU)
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
	fh = Fn3767(m, x, aW, aY, 18, cU, cU)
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
	fm = *(*int32)(unsafe.Add(a, _consts[29]))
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
	fp = Fn6292(m, 16794132, 11)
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
	*(*int32)(unsafe.Add(a, _consts[29])) = bP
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
	fu = Fn6298(m, X)
	a = m.M
	b = m.StepsLeft
	cY = fu
	goto bj
ag:
	cZ = 1
	m.StepsLeft = b - 1
	fw = Fn3770(m, x, a1, am, 7, cZ, a0)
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
	fC = Fn3808(m, x, a2, a3, 157, 3, c2, c3, c2)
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
	fJ = Fn3770(m, x, a6, a5, 60, c6, a7)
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
	ba = 16794108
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
	de = 16976656
	if R == 0 {
		bc = de
		goto c
	}
	bW = de
	goto bx
by:
	m.StepsLeft = b - 1
	Fn2369(m, 16886476, 755, 16810795, 16922430)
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
	ge = Fn5883(m, bd)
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
	gi = Fn5867(m, 18654384, be, bY)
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
	Fn3905(m, x, d, c, bf, bg)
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
	gD = Fn3770(m, x, bh, bj, dm, dn, bi)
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
	gI = *(*int32)(unsafe.Add(a, _consts[30]))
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
	gM = Fn6292(m, 16794132, 11)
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
	*(*int32)(unsafe.Add(a, _consts[30])) = b4
	goto bN
aL:
	b5 = 1
	ds = 0
	m.StepsLeft = b - 1
	gQ = Fn3808(m, x, at, P, bm, b5, ds, b5, ds)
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
	gW = Fn3770(m, x, bp, bo, 60, dw, bq)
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
	g3 = Fn3767(m, x, br, bs, 18, dF, dF)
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
	g8 = Fn3770(m, x, bt, bv, 66, dJ, bu)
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
	he = Fn3770(m, x, bw, ch, 15, dL, e)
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
func Fn3969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) {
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
	ed = Fn3770(m, o, p, q, 59, cw, aH)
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
	eh = Fn3770(m, o, p, q, 82, bm, aI)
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
	em = Fn3770(m, o, p, q, 59, cA, aJ)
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
	eq = Fn3770(m, o, p, q, 15, cB, aK)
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
	ev = Fn3767(m, o, p, q, 9, cE, cE)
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
	ez = Fn3770(m, o, p, q, 59, cF, aL)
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
	eD = Fn3770(m, o, p, q, 23, cH, aM)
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
	eI = Fn3770(m, o, p, q, 23, cJ, aN)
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
	eO = Fn3767(m, o, p, q, 18, cS, cS)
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
	eR = *(*int32)(unsafe.Add(a, _consts[31]))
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
	eU = Fn6292(m, 16794132, 11)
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
	*(*int32)(unsafe.Add(a, _consts[31])) = bD
	goto bw
ag:
	if al&1 != 0 {
		goto bx
	}
	m.StepsLeft = b - 1
	eY = Fn6298(m, al)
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
	e0 = Fn3770(m, o, p, q, 7, cV, aP)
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
	e4 = Fn3808(m, o, p, q, 157, 3, cX, cY, cX)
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
	e9 = Fn3770(m, o, p, q, 60, cZ, aS)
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
	aT = 16794108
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
	c7 = 16976656
	if O == 0 {
		aV = c7
		goto e
	}
	bO = c7
	goto bM
bN:
	m.StepsLeft = b - 1
	Fn2369(m, 16886476, 755, 16810795, 16922430)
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
	fE = Fn5883(m, aW)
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
	fI = Fn5867(m, 18654384, aX, bQ)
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
	Fn3973(m, o, d, X, A, aY, aZ)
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
	f0 = Fn3770(m, o, p, q, dc, dd, a0)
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
	f4 = *(*int32)(unsafe.Add(a, _consts[32]))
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
	f7 = Fn6292(m, 16794132, 11)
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
	*(*int32)(unsafe.Add(a, _consts[32])) = bX
	goto b2
aN:
	bY = 1
	dh = 0
	m.StepsLeft = b - 1
	gb = Fn3808(m, o, p, q, a3, bY, dh, bY, dh)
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
	gg = Fn3770(m, o, p, q, 60, dj, a6)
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
	gk = Fn3767(m, o, p, q, 18, do, do)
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
	gp = Fn3770(m, o, p, q, 66, dp, a7)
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
	gt = Fn3770(m, o, p, q, 15, dr, c)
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
func Fn4215(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aW, cx, av, cy, c, cz, aw, cA, ax, aX, cB, aY, aZ, a0, j, r float64
	var a1, l, a2, a3, a4, J, s, a5, n, a6, a7, a8, B, a9, ba, cC float64
	var e, bb, cD, ay, bc, bd, K, k, be, C, bf, f, g, bg, D, d float64
	var bh, bi, bj, bk, bl, cE, bm, az, E, o, bn, L, F, cF, aA, aB float64
	var bo, t float64
	var bp, cG, cH, cI, cJ, cK, N, cL, cM, cN, bq, O, p, cO, cP, cQ int32
	var cR, cS, cT, cU, q, cV, cW, aC, h, cX, br, cY, cZ, P, c0, bs int32
	var aD, c1, Q, c2, c3, c4, c5, c6, R, c7, c8, c9, bt, bu, bv, da int32
	var db, dc, dd, de, df, dg, aE, dh, di, aF, bw, dj, S, T, aG, dk int32
	var bx, dl, dm, u, dn, aH, do, dp, dq, by, dr, ds, bz, bA, bB, dt int32
	var du, dv, dw, dx, dy, U, dz, dA, dB, bC, bD, dC, V, dD, bE, dE int32
	var dF, dG, dH, dI, bF, dJ, dK, W, bG, dL, dM, dN, dO, dP, dQ, dR int32
	var bH, dS, dT, X, Y, dU, bI, dV, dW, bJ, dX, dY, dZ, d0, d1, d2 int32
	var d3, bK, d4, d5, d6, bL, d7, aI, d8, bM, d9, ea, G, bN, eb, Z int32
	var ec, ed, ee, ef, eg, aa, eh, ei, ej, bO, bP, bQ, ek, el, em, en int32
	var eo, ep, eq, aJ, er, es, aK, bR, et, ab, ac, aL, eu, bS, ev, ew int32
	var v, ex, aM, ey, ez, eA, bT, eB, eC, bU, bV, bW, eD, eE, eF, eG int32
	var eH, eI, ad, eJ, eK, eL, bX, eM, ae, eN, bY, H, eO, bZ, eP, eQ int32
	var eR, eS, eT, b0, eU, eV, af, b1, eW, eX, eY, eZ, e0, e1, e2, b2 int32
	var e3, e4, ag, ah, e5, b3, e6, e7, b4, e8, e9, fa, fb, fc, fd, fe int32
	var b5, ff, fg, fh, b6, fi, aN, fj, b7, aO, fk, ai, i, b8, b9, ca int32
	var aP, fl, aj, fm, fn, fo, fp, fq, ak, fr, fs, ft, cb, cc, cd, fu int32
	var fv, fw, fx, fy, fz, fA, aQ, fB, fC, aR, ce, fD, al, am, aS, fE int32
	var cf, fF, fG, w, fH, aT, fI, fJ, fK, cg, fL, fM, ch, ci, cj, fN int32
	var fO, fP, fQ, fR, fS, an, fT, fU, fV, ck, fW, ao, fX, fY, cl, ap int32
	var fZ, cm, f0, f1, f2, f3, f4, cn, f5, f6, aq, co, f7, f8, f9, ga int32
	var gb, gc, gd, cp, ge, gf, ar, as, gg, cq, gh, gi, cr, gj, gk, gl int32
	var gm, gn, gp, gq, cs, gr, gs, gt, ct, gu, cu, at, aU, gv, cv, cw int32
	var gw, gx, aV, gy, gz, gA, x, y, z, A, gB, gC, gD, gE, gF, gG int32
	var au, gH, gI, gJ int32
	var I int64
	aW = float64(0)
	bp = 0
	cG = m.G1
	if cG == 2 {
		goto w
	}
	bq = l0
	O = l1
	av = aW
	p = bp
x:
	cO = m.G1
	if cO == 2 {
		goto y
	}
	q = bp
z:
	cV = m.G1
	if cV == 0 {
		goto A
	}
	h = bq
B:
	cX = m.G1
	br = 0
	if base.B2i32(cX == br)|base.B2i32(q == br) != 0 {
		goto C
	}
	c = av
D:
	cZ = m.G1
	if cZ != 0 {
		goto E
	}
	P = base.F64_ne(base.F64_abs(c), math.Float64frombits(uint64(0x7ff0000000000000)))
F:
	c0 = m.G1
	if c0 == 0 {
		goto G
	}
	aD = P
H:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(q == 1) != 0 {
		goto I
	}
	V = aD
J:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(q == 2) != 0 {
		goto K
	}
	aI = V
L:
	d8 = m.G1
	if d8 == 0 {
		at = aI
		aB = c
		aU = p
		goto h
	}
	bM = aI
M:
	d9 = m.G1
	ea = m.G1
	if ea != 0 {
		goto N
	}
	G = base.F64_ne(c, float64(0))
O:
	if G != 0 {
		goto P
	}
	bN = 1
Q:
	if bN != 0 {
		goto R
	}
	b7 = G
	aO = p
S:
	fk = m.G1
	if fk == 0 {
		goto T
	}
	aP = b7
	F = c
U:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(q == 5) != 0 {
		goto V
	}
	ao = aP
W:
	fX = m.G1
	if fX == 0 {
		goto X
	}
	ap = aO
Y:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(q == 6) != 0 {
		goto Z
	}
	cu = ao
aa:
	at = cu
	aB = F
	aU = ap
h:
	gv = m.G1
	if gv == 0 {
		goto ab
	}
	cv = at
	bo = aB
	cw = aU
ac:
	gw = m.G1
	if gw == 0 {
		goto ad
	}
	aV = h
ae:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(q == 7) != 0 {
		goto af
	}
ag:
	gA = m.G1
	if gA == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 20
	cK = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(N)))
	cx = *(*float64)(unsafe.Add(a, uint32(N)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(N)+16))
	cN = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bq = cL
	O = cN
	av = cx
	p = cM
	goto x
a:
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = A
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + 4
	gG = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(au))) = x
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = y
	*(*float64)(unsafe.Add(a, uint32(au)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = z
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ + 20
	m.StepsLeft = b
	return 0
y:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	q = cU
	goto z
A:
	cW = m.G0
	aC = cW - 16
	m.G0 = aC
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = 1
	h = aC
	goto B
C:
	m.StepsLeft = b - 1
	cy = Fn4470(m, O)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		x = h
		y = O
		t = av
		z = p
		A = 0
		goto a
	}
	c = cy
	goto D
E:
	P = O
	goto F
G:
	if P != 0 {
		bM = P
		goto M
	}
	bs = base.B2i32(base.I64_reinterpret_f64(c) < 0)
	if base.I64_reinterpret_f64(c) < 0 {
		cv = bs
		bo = c
		cw = p
		goto ac
	}
	aD = bs
	goto H
I:
	Q = 0
	c2 = m.G1
	if c2 == 2 {
		goto ai
	}
	aw = math.Float64frombits(uint64(0x7ff0000000000000))
	bt = Q
	bu = Q
	bv = Q
aj:
	da = m.G1
	if da == 2 {
		goto ak
	}
	aE = Q
al:
	dh = m.G1
	if dh == 0 {
		goto am
	}
	S = bt
	T = bu
	aG = bv
an:
	dk = m.G1
	bx = 0
	if base.B2i32(dk == bx)|base.B2i32(aE == bx) != 0 {
		goto ao
	}
	u = S
ap:
	dn = m.G1
	if dn == 0 {
		goto aq
	}
	aH = T
ar:
	do = m.G1
	if do == 0 {
		goto as
	}
at:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(aE == 1) != 0 {
		goto au
	}
c:
	ds = m.G1
	if ds == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bD = 1
	dC = m.G1
	if dC == bD {
		x = h
		y = aD
		t = c
		z = p
		A = bD
		goto a
	}
	V = bC
	goto J
ai:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 20
	c6 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(c6)))
	cz = *(*float64)(unsafe.Add(a, uint32(R)))
	c7 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(R)+16))
	c9 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	aw = cz
	bt = c9
	bu = c7
	bv = c8
	goto aj
j:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = bB
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*float64)(unsafe.Add(a, uint32(U))) = aw
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = bz
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = bA
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = aG
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 20
	bC = 0
	goto i
ak:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 4
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	aE = dg
	goto al
am:
	di = m.G0
	aF = di - 16
	m.G0 = aF
	bw = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = bw
	dj = *(*int32)(unsafe.Add(a, _consts[33]))
	S = bw
	T = dj
	aG = aF
	goto an
ao:
	m.StepsLeft = b - 1
	dl = Fn2814(m, S, T, 4, 20)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		bz = S
		bA = T
		bB = 0
		goto j
	}
	u = dl
	goto ap
aq:
	*(*float64)(unsafe.Add(a, uint32(u+12))) = aw
	aH = base.B2i32(u == 0)
	goto ar
as:
	if aH != 0 {
		goto c
	}
	if u&3 != 0 {
		goto c
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if dp&8 != 0 {
		goto c
	}
	goto at
au:
	m.StepsLeft = b - 1
	Fn6784(m, u)
	a = m.M
	b = m.StepsLeft
	by = 1
	dr = m.G1
	if dr == by {
		bz = u
		bA = aH
		bB = by
		goto j
	}
	goto c
av:
	m.G0 = aG + 16
	bC = u
	goto i
K:
	bE = 0
	dE = m.G1
	if dE == 2 {
		goto aw
	}
	W = 3
	bG = bE
ax:
	dL = m.G1
	if dL == 2 {
		goto ay
	}
	bH = bE
az:
	dS = m.G1
	if dS == 0 {
		goto aA
	}
	Y = bG
aB:
	dU = m.G1
	bI = 0
	if base.B2i32(dU == bI)|base.B2i32(bH == bI) != 0 {
		goto aC
	}
	bJ = W
aD:
	dX = m.G1
	if dX == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	d7 = m.G1
	if d7 == 1 {
		x = h
		y = V
		t = c
		z = p
		A = 2
		goto a
	}
	aI = bL
	goto L
aw:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 8
	dI = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(dI)))
	dJ = *(*int32)(unsafe.Add(a, uint32(bF)))
	dK = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	W = dJ
	bG = dK
	goto ax
aF:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = 0
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = W
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = Y
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 8
	bL = 0
	goto k
ay:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 4
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	bH = dR
	goto az
aA:
	dT = m.G0
	X = dT - 16
	m.G0 = X
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(X))) = V
	Y = X
	goto aB
aC:
	m.StepsLeft = b - 1
	dV = Fn1416(m, 2, Y)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		goto aF
	}
	bJ = dV
	goto aD
aE:
	m.G0 = Y + 16
	bL = bJ
	goto k
N:
	G = bM
	goto O
P:
	bN = d9
	goto Q
R:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(q == 3) != 0 {
		goto aG
	}
	ae = G
aH:
	eN = m.G1
	if eN == 0 {
		goto aI
	}
	H = p
aJ:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(q == 4) != 0 {
		goto aK
	}
	aN = ae
aL:
	fj = m.G1
	if fj == 0 {
		at = aN
		aB = c
		aU = H
		goto h
	}
	b7 = aN
	aO = H
	goto S
aG:
	Z = 0
	ec = m.G1
	if ec == 2 {
		goto aM
	}
	ax = math.Float64frombits(uint64(0x7ff0000000000000))
	bO = Z
	bP = Z
	bQ = Z
aN:
	ek = m.G1
	if ek == 2 {
		goto aO
	}
	aJ = Z
aP:
	er = m.G1
	if er == 0 {
		goto aQ
	}
	ab = bO
	ac = bP
	aL = bQ
aR:
	eu = m.G1
	bS = 0
	if base.B2i32(eu == bS)|base.B2i32(aJ == bS) != 0 {
		goto aS
	}
	v = ab
aT:
	ex = m.G1
	if ex == 0 {
		goto aU
	}
	aM = ac
aV:
	ey = m.G1
	if ey == 0 {
		goto aW
	}
aX:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(aJ == 1) != 0 {
		goto aY
	}
d:
	eC = m.G1
	if eC == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eM = m.G1
	if eM == 1 {
		x = h
		y = G
		t = c
		z = p
		A = 3
		goto a
	}
	ae = bX
	goto aH
aM:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 20
	eg = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(eg)))
	cA = *(*float64)(unsafe.Add(a, uint32(aa)))
	eh = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	ej = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	ax = cA
	bO = ej
	bP = eh
	bQ = ei
	goto aN
m:
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = bW
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 4
	eI = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*float64)(unsafe.Add(a, uint32(ad))) = ax
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = bU
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = bV
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = aL
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 20
	bX = 0
	goto l
aO:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 4
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	aJ = eq
	goto aP
aQ:
	es = m.G0
	aK = es - 16
	m.G0 = aK
	bR = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = bR
	et = *(*int32)(unsafe.Add(a, _consts[33]))
	ab = bR
	ac = et
	aL = aK
	goto aR
aS:
	m.StepsLeft = b - 1
	ev = Fn2814(m, ab, ac, 4, 20)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		bU = ab
		bV = ac
		bW = 0
		goto m
	}
	v = ev
	goto aT
aU:
	*(*float64)(unsafe.Add(a, uint32(v+12))) = ax
	aM = base.B2i32(v == 0)
	goto aV
aW:
	if aM != 0 {
		goto d
	}
	if v&3 != 0 {
		goto d
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if ez&8 != 0 {
		goto d
	}
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn6784(m, v)
	a = m.M
	b = m.StepsLeft
	bT = 1
	eB = m.G1
	if eB == bT {
		bU = v
		bV = aM
		bW = bT
		goto m
	}
	goto d
aZ:
	m.G0 = aL + 16
	bX = v
	goto l
aI:
	if base.I64_reinterpret_f64(c) < 0 {
		goto a0
	}
	bY = 3
a1:
	H = bY
	goto aJ
a0:
	bY = -1
	goto a1
aK:
	bZ = 0
	eP = m.G1
	if eP == 2 {
		goto a2
	}
	af = H
	b1 = bZ
a3:
	eW = m.G1
	if eW == 2 {
		goto a4
	}
	b2 = bZ
a5:
	e3 = m.G1
	if e3 == 0 {
		goto a6
	}
	ah = b1
a7:
	e5 = m.G1
	b3 = 0
	if base.B2i32(e5 == b3)|base.B2i32(b2 == b3) != 0 {
		goto a8
	}
	b4 = af
a9:
	e8 = m.G1
	if e8 == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fi = m.G1
	if fi == 1 {
		x = h
		y = ae
		t = c
		z = H
		A = 4
		goto a
	}
	aN = b6
	goto aL
a2:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 8
	eT = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(eT)))
	eU = *(*int32)(unsafe.Add(a, uint32(b0)))
	eV = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	af = eU
	b1 = eV
	goto a3
bb:
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = 0
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 4
	fe = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = af
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = ah
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 8
	b6 = 0
	goto n
a4:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 4
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	b2 = e2
	goto a5
a6:
	e4 = m.G0
	ag = e4 - 16
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(ag))) = ae
	ah = ag
	goto a7
a8:
	m.StepsLeft = b - 1
	e6 = Fn1416(m, 2, ah)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		goto bb
	}
	b4 = e6
	goto a9
ba:
	m.G0 = ah + 16
	b6 = b4
	goto n
T:
	ai = h + 12
	*(*int32)(unsafe.Add(a, uint32(ai))) = 1
	I = base.I64_reinterpret_f64(c)
	i = base.I32_wrap_i64(int64(uint64(I)>>32)) & 2147483647
	if 2146435072 <= uint32(i) {
		L = base.F64_mul(c, c)
		goto f
	}
	if uint32(i) <= 999292927 {
		goto bc
	}
	if I < 0 {
		goto bd
	}
	e = c
	bb = aW
be:
	if base.I32_wrap_i64(I) == 0 {
		goto bf
	}
bg:
	if uint32(i) <= 1073741823 {
		goto bh
	}
	if uint32(i) <= 1075838975 {
		goto bi
	}
	m.StepsLeft = b - 1
	bm = Fn8144(m, e)
	a = m.M
	b = m.StepsLeft
	if uint32(i) <= 1133510655 {
		goto bj
	}
	o = base.F64_mul(e, base.F64_add(bm, float64(-1)))
b:
	if 0 <= I {
		goto bk
	}
	bn = base.F64_sub(bb, o)
bl:
	L = bn
f:
	aP = ai
	F = L
	goto U
bc:
	if I < 0 {
		goto bm
	}
	aX = c
bn:
	m.StepsLeft = b - 1
	cB = Fn8144(m, aX)
	a = m.M
	b = m.StepsLeft
	L = base.F64_neg(cB)
	goto f
bm:
	*(*int32)(unsafe.Add(a, uint32(ai))) = -1
	aX = base.F64_neg(c)
	goto bn
bd:
	aY = base.F64_mul(c, float64(-0.5))
	aZ = base.F64_sub(aY, base.F64_floor(aY))
	a0 = base.F64_add(aZ, aZ)
	b8 = 1
	b9 = base.I32_div_s(base.I32_trunc_sat_f64_s(base.F64_mul(a0, float64(4)))+b8, int32(2))
	j = base.F64_mul(base.F64_add(a0, base.F64_promote_f32(base.F32_mul(base.F32_convert_i32_s(b9), float32(-0.5)))), float64(3.141592653589793))
	switch b9 - b8 {
	case 0:
		goto bo
	case 1:
		goto bp
	case 2:
		goto bq
	default:
	}
	r = base.F64_mul(j, j)
	B = base.F64_add(base.F64_mul(base.F64_mul(j, r), base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(base.F64_mul(r, base.F64_mul(r, r)), base.F64_add(base.F64_mul(r, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))), float64(-0.16666666666666632))), j)
g:
	if base.F64_eq(B, float64(0)) != 0 {
		L = base.F64_div(float64(1), base.F64_sub(c, c))
		goto f
	}
	a9 = base.F64_neg(c)
	if base.F64_gt(B, float64(0)) != 0 {
		goto br
	}
	ba = base.F64_neg(B)
bs:
	m.StepsLeft = b - 1
	cC = Fn8144(m, base.F64_div(float64(3.141592653589793), base.F64_mul(ba, a9)))
	a = m.M
	b = m.StepsLeft
	e = a9
	bb = cC
	goto be
bq:
	a5 = float64(1)
	n = base.F64_mul(j, j)
	a6 = base.F64_mul(n, float64(0.5))
	a7 = base.F64_sub(a5, a6)
	a8 = base.F64_mul(n, n)
	B = base.F64_neg(base.F64_add(a7, base.F64_add(base.F64_sub(base.F64_sub(a5, a7), a6), base.F64_sub(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(a8, a8), base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(j, float64(0))))))
	goto g
bp:
	J = base.F64_neg(j)
	s = base.F64_mul(J, J)
	B = base.F64_add(base.F64_mul(base.F64_mul(J, s), base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(base.F64_mul(s, base.F64_mul(s, s)), base.F64_add(base.F64_mul(s, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(s, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))), float64(-0.16666666666666632))), J)
	goto g
bo:
	a1 = float64(1)
	l = base.F64_mul(j, j)
	a2 = base.F64_mul(l, float64(0.5))
	a3 = base.F64_sub(a1, a2)
	a4 = base.F64_mul(l, l)
	B = base.F64_add(a3, base.F64_add(base.F64_sub(base.F64_sub(a1, a3), a2), base.F64_sub(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(a4, a4), base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(j, float64(0)))))
	goto g
br:
	*(*int32)(unsafe.Add(a, uint32(ai))) = -1
	ba = B
	goto bs
bf:
	if base.B2i32(i == 1072693248)|base.B2i32(i == 1073741824) != 0 {
		o = float64(0)
		goto b
	}
	goto bg
bh:
	if uint32(i) <= 1072483532 {
		goto bt
	}
	if uint32(i) <= 1073460418 {
		goto bu
	}
	bc = float64(0)
	bd = float64(2)
bv:
	K = base.F64_sub(bd, e)
	k = base.F64_mul(K, K)
	o = base.F64_add(bc, base.F64_add(base.F64_mul(K, float64(-0.5)), base.F64_add(base.F64_mul(K, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, float64(2.5214456545125733e-05)), float64(0.00022086279071390839))), float64(0.0011927076318336207))), float64(0.007385550860814029))), float64(0.06735230105312927))), float64(0.07721566490153287))), base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, float64(4.4864094961891516e-05)), float64(0.00010801156724758394))), float64(0.0005100697921535113))), float64(0.0028905138367341563))), float64(0.020580808432516733))), float64(0.3224670334241136))))))
	goto b
o:
	o = base.F64_add(bg, base.F64_add(base.F64_mul(g, float64(-0.5)), base.F64_div(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, float64(0.013381091853678766)), float64(0.22896372806469245))), float64(0.9777175279633727))), float64(1.4549225013723477))), float64(0.6328270640250934))), float64(-0.07721566490153287))), base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, float64(0.003217092422824239)), float64(0.10422264559336913))), float64(0.7692851504566728))), float64(2.128489763798934))), float64(2.4559779371304113))), float64(1)))))
	goto b
bw:
	g = base.F64_add(e, float64(-1))
	bg = float64(0)
	goto o
p:
	bf = base.F64_mul(C, C)
	f = base.F64_mul(C, bf)
	o = base.F64_add(be, base.F64_add(base.F64_sub(base.F64_mul(bf, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, float64(0.00031563207090362595)), float64(-0.0014034646998923284))), float64(0.006100538702462913))), float64(-0.032788541075985965))), float64(0.48383612272381005))), base.F64_sub(float64(-3.638676997039505e-18), base.F64_mul(f, base.F64_add(base.F64_mul(C, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, float64(0.0003355291926355191)), float64(-0.0005385953053567405))), float64(0.0022596478090061247))), float64(-0.010314224129834144))), float64(0.06462494023913339))), base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, float64(-0.00031275416837512086)), float64(0.000881081882437654))), float64(-0.0036845201678113826))), float64(0.01797067508118204))), float64(-0.1475877229945939)))))), float64(-0.12148629053584961)))
	goto b
bu:
	if uint32(i) < 1072936132 {
		goto bw
	}
	be = float64(0)
	C = base.F64_add(e, float64(-1.4616321449683622))
	goto p
bt:
	m.StepsLeft = b - 1
	cD = Fn8144(m, e)
	a = m.M
	b = m.StepsLeft
	ay = base.F64_neg(cD)
	if 1072130371 < uint32(i) {
		bc = ay
		bd = float64(1)
		goto bv
	}
	if uint32(i) <= 1070442080 {
		g = e
		bg = ay
		goto o
	}
	be = ay
	C = base.F64_add(e, float64(-0.46163214496836225))
	goto p
bi:
	D = float64(1)
	ca = base.I32_trunc_sat_f64_s(e)
	d = base.F64_sub(e, base.F64_convert_i32_s(ca))
	bh = base.F64_add(base.F64_mul(d, float64(0.5)), base.F64_div(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(3.194753265841009e-05)), float64(0.0018402845140733772))), float64(0.02664227030336386))), float64(0.14635047265246445))), float64(0.325778796408931))), float64(0.21498241596060885))), float64(-0.07721566490153287))), base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(7.326684307446256e-06)), float64(0.0007779424963818936))), float64(0.01864591917156529))), float64(0.17193386563280308))), float64(0.7219355475671381))), float64(1.3920053346762105))), D)))
	switch ca - 3 {
	case 0:
		bl = D
	case 1:
		bk = D
		goto q
	case 2:
		bj = D
		goto r
	case 3:
		bi = D
		goto s
	case 4:
		goto bx
	default:
		o = bh
		goto b
	}
by:
	m.StepsLeft = b - 1
	cE = Fn8144(m, base.F64_mul(base.F64_add(d, float64(2)), bl))
	a = m.M
	b = m.StepsLeft
	o = base.F64_add(bh, cE)
	goto b
q:
	bl = base.F64_mul(base.F64_add(d, float64(3)), bk)
	goto by
r:
	bk = base.F64_mul(base.F64_add(d, float64(4)), bj)
	goto q
s:
	bj = base.F64_mul(base.F64_add(d, float64(5)), bi)
	goto r
bx:
	bi = base.F64_add(d, float64(6))
	goto s
bj:
	az = base.F64_div(float64(1), e)
	E = base.F64_mul(az, az)
	o = base.F64_add(base.F64_mul(base.F64_add(e, float64(-0.5)), base.F64_add(bm, float64(-1))), base.F64_add(base.F64_mul(az, base.F64_add(base.F64_mul(E, base.F64_add(base.F64_mul(E, base.F64_add(base.F64_mul(E, base.F64_add(base.F64_mul(E, base.F64_add(base.F64_mul(E, float64(-0.0016309293409657527)), float64(0.0008363399189962821))), float64(-0.00059518755745034))), float64(0.0007936505586430196))), float64(-0.0027777777772877554))), float64(0.08333333333333297))), float64(0.4189385332046727)))
	goto b
bk:
	bn = o
	goto bl
V:
	aj = 0
	fm = m.G1
	if fm == 2 {
		goto bz
	}
	aA = F
	cb = aj
	cc = aj
	cd = aj
bA:
	fu = m.G1
	if fu == 2 {
		goto bB
	}
	aQ = aj
bC:
	fB = m.G1
	if fB == 0 {
		goto bD
	}
	al = cb
	am = cc
	aS = cd
bE:
	fE = m.G1
	cf = 0
	if base.B2i32(fE == cf)|base.B2i32(aQ == cf) != 0 {
		goto bF
	}
	w = al
bG:
	fH = m.G1
	if fH == 0 {
		goto bH
	}
	aT = am
bI:
	fI = m.G1
	if fI == 0 {
		goto bJ
	}
bK:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(aQ == 1) != 0 {
		goto bL
	}
e:
	fM = m.G1
	if fM == 0 {
		goto bM
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	fW = m.G1
	if fW == 1 {
		x = h
		y = aP
		t = F
		z = aO
		A = 5
		goto a
	}
	ao = ck
	goto W
bz:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 20
	fq = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(fq)))
	cF = *(*float64)(unsafe.Add(a, uint32(ak)))
	fr = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	fs = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	ft = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	aA = cF
	cb = ft
	cc = fr
	cd = fs
	goto bA
u:
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = cj
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 4
	fS = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*float64)(unsafe.Add(a, uint32(an))) = aA
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = ch
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = ci
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = aS
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 20
	ck = 0
	goto t
bB:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 4
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	aQ = fA
	goto bC
bD:
	fC = m.G0
	aR = fC - 16
	m.G0 = aR
	ce = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = ce
	fD = *(*int32)(unsafe.Add(a, _consts[33]))
	al = ce
	am = fD
	aS = aR
	goto bE
bF:
	m.StepsLeft = b - 1
	fF = Fn2814(m, al, am, 4, 20)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		ch = al
		ci = am
		cj = 0
		goto u
	}
	w = fF
	goto bG
bH:
	*(*float64)(unsafe.Add(a, uint32(w+12))) = aA
	aT = base.B2i32(w == 0)
	goto bI
bJ:
	if aT != 0 {
		goto e
	}
	if w&3 != 0 {
		goto e
	}
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if fJ&8 != 0 {
		goto e
	}
	goto bK
bL:
	m.StepsLeft = b - 1
	Fn6784(m, w)
	a = m.M
	b = m.StepsLeft
	cg = 1
	fL = m.G1
	if fL == cg {
		ch = w
		ci = aT
		cj = cg
		goto u
	}
	goto e
bM:
	m.G0 = aS + 16
	ck = w
	goto t
X:
	fY = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cl = 1
	ap = fY<<(uint(cl)%32) | cl
	goto Y
Z:
	cm = 0
	f0 = m.G1
	if f0 == 2 {
		goto bN
	}
	aq = ap
	co = cm
bO:
	f7 = m.G1
	if f7 == 2 {
		goto bP
	}
	cp = cm
bQ:
	ge = m.G1
	if ge == 0 {
		goto bR
	}
	as = co
bS:
	gg = m.G1
	cq = 0
	if base.B2i32(gg == cq)|base.B2i32(cp == cq) != 0 {
		goto bT
	}
	cr = aq
bU:
	gj = m.G1
	if gj == 0 {
		goto bV
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	gu = m.G1
	if gu == 1 {
		x = h
		y = ao
		t = F
		z = ap
		A = 6
		goto a
	}
	cu = ct
	goto aa
bN:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 8
	f4 = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(f4)))
	f5 = *(*int32)(unsafe.Add(a, uint32(cn)))
	f6 = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	aq = f5
	co = f6
	goto bO
bW:
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = 0
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + 4
	gq = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = aq
	*(*int32)(unsafe.Add(a, uint32(cs)+4)) = as
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + 8
	ct = 0
	goto v
bP:
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga - 4
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	cp = gd
	goto bQ
bR:
	gf = m.G0
	ar = gf - 16
	m.G0 = ar
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(ar))) = ao
	as = ar
	goto bS
bT:
	m.StepsLeft = b - 1
	gh = Fn1416(m, 2, as)
	a = m.M
	b = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		goto bW
	}
	cr = gh
	goto bU
bV:
	m.G0 = as + 16
	ct = cr
	goto v
ab:
	m.G0 = h + 16
	m.StepsLeft = b
	return at
ad:
	gx = *(*int32)(unsafe.Add(a, _consts[34]))
	aV = gx
	goto ae
af:
	m.StepsLeft = b - 1
	Fn2345(m, aV, 16887948, 0)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		x = aV
		y = cv
		t = bo
		z = cw
		A = 7
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4800(m *base.Module, l0 int32) int32 {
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
	eE = base.B2i32(eD != 2857)
	if eD != 2857 {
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
	ba = 16913775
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
	eI = 16976656
	if ao == 0 {
		bc = eI
		goto o
	}
	b4 = eI
	goto bY
bZ:
	m.StepsLeft = b - 1
	Fn2369(m, 16886476, 755, 16810795, 16922430)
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
	hJ = Fn5883(m, bd)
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
	hN = Fn5867(m, 18654384, be, b6)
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
	eR = base.B2i32(aE == 17997600)
	if aE == 17997600 {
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
	Fn2371(m, bh, 17997600)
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
	ib = Fn4784(m, x)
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
	eY = base.B2i32(aF == 17997600)
	if aF == 17997600 {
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
	Fn2371(m, bk, 17997600)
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
	iO = *(*int32)(unsafe.Add(a, _consts[35]))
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
	i7 = Fn2815(m, cB, bq, cC)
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
	Fn2819(m, Y, ae)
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
	jv = Fn6943(m, cF, fr, cG, Y, cG, cG)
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
	jL = Fn2889(m, bs, 4)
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
	ka = Fn2815(m, cO, bt, cP)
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
	Fn2829(m, bu)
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
	Fn2819(m, u, S)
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
	li = Fn4009(m, bx, cY, cZ, c0, c3, c1, c3, c2, 18620168, 2)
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
	Fn2819(m, u, Z)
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
	Fn2345(m, dm, 16929902, dn)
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
	Fn2372(m, bB, 16872902)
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
	Fn2372(m, ay, 16872902)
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
	Fn2345(m, bC, 16885153, 0)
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
	mm = *(*int32)(unsafe.Add(a, _consts[36]))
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
	bE = 17997536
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
	mL = Fn2826(m, dL, dI, dJ, bE)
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
	Fn2819(m, v, aa)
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
	Fn2819(m, v, an)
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
	Fn2819(m, dV, bK)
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
	Fn2819(m, v, a2)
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
	Fn2819(m, v, a4)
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
	bQ = 16936114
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
	gy = 16976656
	if ar == 0 {
		bS = gy
		goto y
	}
	d5 = gy
	goto eo
ep:
	m.StepsLeft = b - 1
	Fn2369(m, 16886476, 755, 16810795, 16922430)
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
	oj = Fn5883(m, bT)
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
	on = Fn5867(m, 18654384, bU, d7)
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
	oC = Fn4001(m, bV, 2, bW)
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
	Fn2819(m, v, as)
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
	Fn2345(m, ep, 16885086, 0)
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
func Fn5017(m *base.Module, l0 int32, l1 int32) int32 {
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
	hr = *(*int32)(unsafe.Add(a, _consts[37]))
	bR = hr
	goto cU
cV:
	m.StepsLeft = b - 1
	ht = Fn2815(m, bR, 8, 40)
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
	hy = Fn5804(m, c5, 17891568, 0)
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
	Fn2821(m)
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
	h5 = Fn1414(m, ez, bT)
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
	in = Fn5821(m, a6, c, eG)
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
	Fn2819(m, bW, c)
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
	bm = 3034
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
	iW = Fn1751(m, gD)
	a = m.M
	b = m.StepsLeft
	if iW == 0 {
		goto q
	}
e:
	goto dj
dq:
	iU = *(*int32)(unsafe.Add(a, _consts[26]))
	if iU != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	iV = Fn4992(m)
	a = m.M
	b = m.StepsLeft
	if iV != 0 {
		goto e
	}
	goto q
dk:
	eO = 1
	m.StepsLeft = b - 1
	Fn6846(m, am, bm, bZ, eO)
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
	Fn6846(m, am, 3984, dd, de)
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
	jn = Fn5017(m, b1, d)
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
	Fn5011(m, bo, 16874629, e)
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
	dj = 16886227
	dk = 2088
	dl = 16780255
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
	jS = Fn2955(m, do, 256, ca)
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
	jV = *(*int32)(unsafe.Add(a, _consts[38]))
	dq = jV
	goto dC
dD:
	m.StepsLeft = b - 1
	jX = Fn8169(m, dq, 16963100, aC)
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
	Fn2365(m, 16864213, 0)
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
	kv = Fn7435(m)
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
	Fn2948(m, cb, 3067, cd)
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
	Fn2946(m, cb, 3067, dw)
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
	kZ = Fn5017(m, cj, d)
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
	lk = Fn7435(m)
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
	Fn2948(m, cm, 3067, co)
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
	Fn2946(m, cm, 3067, dG)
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
	lI = Fn5017(m, cq, d)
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
	lN = Fn5017(m, cs, d)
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
	lT = Fn5017(m, cu, d)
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
	lY = Fn5017(m, cw, d)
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
	l6 = Fn5017(m, cy, d)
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
	mb = Fn5017(m, cA, d)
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
	mk = Fn5017(m, cC, d)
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
	mI = Fn4410(m, bg)
	a = m.M
	b = m.StepsLeft
	cE = mI
	bh = fS
	goto ej
ek:
	m.StepsLeft = b - 1
	mK = Fn6226(m, cE)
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
	mQ = *(*int32)(unsafe.Add(a, _consts[39]))
	m.StepsLeft = b - 1
	mR = Fn6229(m, bg)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = mR
	*(*int32)(unsafe.Add(a, uint32(bh))) = dQ
	cF = mQ
	goto ep
eq:
	m.StepsLeft = b - 1
	Fn2345(m, cF, 16934784, bh)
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
	nc = Fn5007(m, cG, ao)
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
		bi = 18652948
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
	f8 = 18654428
eY:
	bi = f8
	goto f
eW:
	bi = 18652944
	goto f
eV:
	bi = 18652940
	goto f
eX:
	f8 = 18652876
	goto eY
eH:
	m.StepsLeft = b - 1
	nz = Fn6791(m, cJ)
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
	nF = Fn8192(m, gb, 0, nE)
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
	nH = Fn7435(m)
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
	nK = Fn5896(m, aa)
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
	nO = Fn6013(m, aa)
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
	n2 = *(*int32)(unsafe.Add(a, _consts[40]))
	cM = n2
	goto bY
bZ:
	m.StepsLeft = b - 1
	n4 = Fn4428(m, c, cM)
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
	gj = 16976656
e4:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = gj
	bJ = e + 16
	goto b2
e3:
	gj = 16930935
	goto e4
b3:
	m.StepsLeft = b - 1
	Fn5011(m, ao, 16810098, bJ)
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
	of = Fn5017(m, cR, ac)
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
	Fn5011(m, aE, 16885060, 0)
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
	Fn5011(m, aE, 16851393, 0)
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
	Fn3086(m, ab, 3035, cU)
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
	oD = Fn1428(m, bk, 2)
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
	oK = Fn1428(m, bk, w)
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
	oU = Fn5818(m, ee, x, 0)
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
func Fn5398(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, gO, gP, gQ, gR, gS, G, gT, gU, gV, gW, gX, gY, gZ, g0, g1 int32
	var g2, g3, g4, g5, g6, g7, d, B, cH, av, ao, d4, O, by, V, aY int32
	var W, X, P, Q, R, g8, g9, ha, hb, hc, hd, he, j, hf, hg, d5 int32
	var i, hh, d6, d7, aZ, hi, hj, hk, hl, hm, a0, hn, ho, hp, hq, hr int32
	var bz, d8, d9, ea, eb, hs, ht, hu, hv, hw, hx, hy, bA, hz, hA, ec int32
	var ed, ee, cI, hB, hC, a1, a2, a3, bB, hD, ef, bC, hE, eg, hF, hG int32
	var a4, hH, eh, aw, ei, hI, ej, bD, hJ, hK, ek, hL, ax, hM, cJ, hN int32
	var el, hO, hP, cK, hQ, hR, em, hS, cL, cM, cN, cO, hT, hU, hV, hW int32
	var hX, hY, a5, hZ, h0, h1, en, h2, a6, h3, h4, eo, h5, e, h6, h7 int32
	var h8, ep, h9, ia, ib, ic, id, eq, ie, ig, bE, er, ih, cP, ii, ij int32
	var ik, il, im, in, io, ip, es, iq, ir, cQ, is, et, it, iu, cR, iv int32
	var iw, ix, iy, iz, iA, eu, iB, iC, iD, ev, iE, c, iF, iG, a7, iH int32
	var ay, ew, iI, iJ, a8, ex, cS, cT, bF, iK, iL, iM, iN, iO, iP, ey int32
	var iQ, iR, cU, bG, iS, iT, iU, iV, iW, iX, iY, cV, iZ, ez, i0, i1 int32
	var cW, i2, i3, eA, i4, eB, eC, i5, i6, i7, i8, i9, ja, eD, jb, jc int32
	var jd, je, jf, jg, a9, eE, jh, ji, eF, eG, bH, cX, cY, cZ, c0, jj int32
	var eH, eI, az, aA, aB, K, ap, L, aC, aD, S, jk, eJ, jl, eK, jm int32
	var eL, jn, jo, eM, eN, c1, ba, aE, aq, bb, bI, eO, bJ, bc, eP, c2 int32
	var jp, jq, eQ, bK, c3, bL, eR, c4, eS, eT, c5, jr, bd, be, bf, aF int32
	var bg, eU, bM, ad, ar, aG, Y, ae, af, js, bN, jt, eV, ju, jv, eW int32
	var eX, eY, eZ, jw, c6, jx, e0, e1, e2, e3, ag, bO, aH, Z, ah, aI int32
	var jy, jz, jA, aJ, jB, jC, bP, jD, jE, e4, e5, e6, e7, jF, c7, c8 int32
	var e8, jG, jH, c9, jI, jJ, bQ, bR, aK, aL, jK, jL, jM, aM, jN, jO int32
	var bS, jP, jQ, jR, jS, jT, jU, jV, jW, bh, jX, jY, jZ, j0, j1, j2 int32
	var j3, e9, j4, j5, fa, j6, j7, j8, j9, ka, kb, kc, fb, kd, ke, kf int32
	var kg, kh, ki, kj, kk, fc, fd, fe, ff, kl, da, db, fg, fh, fi, bi int32
	var bj, bk, aN, bl, bm, aO, km, bT, fj, fk, kn, ko, fl, kp, kq, fm int32
	var kr, fn, aP, bU, dc, fo, fp, dd, ks, fq, fr, fs, ft, fu, fv, fw int32
	var ai, aj, ak, al, f, g, h, C, am, k, kt, fx, ku, bV, fy, kv int32
	var bW, fz, kw, de, fA, kx, aQ, bn, as, bX, D, ky, bY, kz, fB, kA int32
	var kB, kC, kD, kE, df, kF, kG, kH, dg, bo, dh, kI, kJ, kK, kL, kM int32
	var kN, kO, di, kP, kQ, bZ, kR, fC, fD, kS, kT, b0, kU, kV, dj, kW int32
	var kX, fE, kY, fF, kZ, fG, fH, fI, k0, k1, k2, k3, k4, k5, dk, k6 int32
	var k7, k8, fJ, k9, fK, fL, la, lb, b1, lc, b2, ld, fM, le, lf, fN int32
	var fO, fP, lg, F, lh, li, lj, lk, b3, ll, b4, lm, dl, ln, b5, dm int32
	var dn, lo, fQ, lp, lq, lr, ls, lt, do, lu, lv, lw, dp, bp, dq, lx int32
	var ly, lz, lA, lB, lC, lD, dr, lE, lF, b6, lG, fR, fS, lH, lI, b7 int32
	var lJ, lK, ds, lL, lM, fT, lN, fU, lO, fV, fW, fX, lP, lQ, lR, lS int32
	var lT, lU, dt, lV, lW, lX, fY, lY, fZ, du, aR, an, lZ, f0, l2, l3 int32
	var f1, l4, l5, b8, l6, l7, dv, b9, l8, l9, ma, N, mb, mc, md, ca int32
	var me, bq, br, mf, mg, mh, f2, mi, mj, f3, dw, cb, cc, mk, f4, ml int32
	var mm, dx, mn, H, cd, at, au, mo, f5, mp, mq, f6, mr, ms, ce, mt int32
	var mu, mv, mw, mx, my, f7, mz, mA, bs, bt, mB, mC, mD, mE, mF, mG int32
	var mH, dy, mI, f8, mJ, f9, ga, mK, mL, dz, mM, cf, mN, mO, dA, mP int32
	var mQ, gb, mR, gc, mS, gd, ge, gf, mT, mU, mV, mW, mX, mY, gg, mZ int32
	var m0, m1, dB, m2, dC, m3, gh, m4, m5, m6, m7, m8, gi, m9, na, cg int32
	var gj, nb, nc, nd, ne, nf, ng, nh, gk, ni, nj, gl, bu, nk, nl, dD int32
	var gm, nm, dE, gn, dF, nn, gp, no, np, dG, nq, nr, ns, nt, nu, nv int32
	var nw, gq, nx, ny, nz, gr, nA, ch, nB, ci, gs, nC, nD, nE, nF, nG int32
	var aS, nH, nI, nJ, nK, nL, nM, bv, dH, cj, dI, gt, gu, nN, nO, nP int32
	var nQ, nR, nS, nT, dJ, nU, nV, aT, ck, cl, dK, nW, gv, gw, nX, nY int32
	var dL, nZ, n0, dM, n1, n2, gx, n3, gy, n4, gz, gA, gB, n5, n6, n7 int32
	var n8, n9, oa, aU, ob, oc, od, gC, oe, E, of, gD, og, oh, dN, gE int32
	var oi, gF, cm, aa, cn, T, oj, ok, ol, aV, om, aW, dO, on, gG, dP int32
	var oo, co, ab, aX, ac, op, oq, or, cp, os, ot, ou, U, ov, ow, ox int32
	var cq, oy, cr, bw, oz, oA, oB, oC, oD, cs, ct, oE, gH, oF, oG, dQ int32
	var dR, dS, oH, oI, oJ, dT, dU, dV, dW, dX, bx, dY, dZ, oK, oL, oM int32
	var oN, oO, oP, gI, oQ, oR, d0, cu, oS, oT, oU, oV, oW, oX, oY, d1 int32
	var oZ, gJ, o0, o1, d2, o2, o3, gK, o4, gL, gM, o5, o6, o7, o8, o9 int32
	var pa, gN, pb, pc, pd, pe, pf, cv, cw, cx, cy, cz, cA, cB, cC, cD int32
	var cE, cF, cG, pg, ph, d3, pi, pj, pk, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, pl, pm, pn, po, pp, pq, I, pr int32
	var ps, pt int32
	_, _, _, _ = i3, oF, oI, o3
	J = 0
	gO = m.G1
	if gO == 2 {
		goto G
	}
	d = l0
	B = l1
	cH = J
	av = J
	ao = J
	d4 = J
	O = J
	by = J
	V = J
	aY = J
	W = J
	X = J
	P = J
	Q = J
	R = J
H:
	g8 = m.G1
	if g8 == 2 {
		goto I
	}
	j = J
J:
	hf = m.G1
	if hf == 0 {
		goto K
	}
	i = d4
L:
	hh = m.G1
	d6 = 0
	if base.B2i32(hh == d6)|base.B2i32(j == d6) != 0 {
		goto M
	}
	a6 = cH
N:
	h3 = m.G1
	if base.B2i32(h3 == 0)|base.B2i32(j == 1) != 0 {
		goto O
	}
	e = by
P:
	h6 = m.G1
	if h6 == 0 {
		goto Q
	}
R:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(j == 2) != 0 {
		goto S
	}
	c = aY
T:
	iF = m.G1
	if iF == 0 {
		goto U
	}
	a7 = a6
V:
	iH = m.G1
	if iH == 0 {
		goto W
	}
	cS = a7
	cT = av
	bF = ao
X:
	iK = m.G1
	if base.B2i32(iK == 0)|base.B2i32(j == 3) != 0 {
		goto Y
	}
Z:
	jf = m.G1
	if jf == 0 {
		goto aa
	}
	bH = cS
	cX = cT
	cY = V
	cZ = W
	c0 = X
ab:
	jj = m.G1
	if jj == 0 {
		goto ac
	}
	eH = R
ad:
	eI = bH
	az = cX
	aA = bF
	aB = O
	K = cY
	ap = cZ
	L = c0
	aC = P
	aD = Q
	S = eH
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jk = m.G1
	if jk == 0 {
		goto af
	}
	bM = eI
	ad = az
	ar = aA
	aG = aB
	Y = ap
	ae = aC
	af = aD
ag:
	js = m.G1
	if js == 0 {
		goto ah
	}
	bN = bM
ai:
	jt = m.G1
	if jt == 0 {
		goto aj
	}
	ag = bN
	bO = ar
	aH = aG
	Z = K
	ah = L
	aI = S
ak:
	jy = m.G1
	if base.B2i32(jy == 0)|base.B2i32(j == 4) != 0 {
		goto al
	}
	aJ = ad
am:
	jB = m.G1
	if jB == 0 {
		goto an
	}
	bQ = aJ
	bR = bO
	aK = aH
	aL = aI
ao:
	jK = m.G1
	if base.B2i32(jK == 0)|base.B2i32(j == 5) != 0 {
		goto ap
	}
	aM = bQ
aq:
	jN = m.G1
	if jN == 0 {
		goto ar
	}
	bS = bR
as:
	jP = m.G1
	if base.B2i32(jP == 0)|base.B2i32(j == 6) != 0 {
		goto at
	}
au:
	kj = m.G1
	if kj == 0 {
		goto av
	}
	fh = ag
	fi = bS
aw:
	bi = fh
	bj = aM
	bk = fi
	aN = aK
	bl = Z
	bm = ah
	aO = aL
c:
	km = m.G1
	if km == 0 {
		goto ax
	}
	fn = bi
	aP = bj
	bU = bk
	dc = aN
	fo = bl
	fp = bm
	dd = aO
ay:
	ks = m.G1
	if ks == 0 {
		goto az
	}
	fu = fn
	fv = fo
	fw = fp
aA:
	ai = fu
	aj = aP
	ak = bU
	al = dc
	f = fv
	g = Y
	h = fw
	C = ae
	am = af
	k = dd
b:
	kt = m.G1
	if kt == 0 {
		goto aB
	}
	aQ = ai
	bn = aj
	as = ak
	bX = al
	D = am
aC:
	ky = m.G1
	if ky == 0 {
		goto aD
	}
	bY = bX
aE:
	kz = m.G1
	if base.B2i32(kz == 0)|base.B2i32(j == 7) != 0 {
		goto aF
	}
	fK = bY
aG:
	fL = fK
aH:
	la = m.G1
	if la == 0 {
		goto aI
	}
	b1 = fL
aJ:
	lc = m.G1
	if lc == 0 {
		goto aK
	}
	b2 = b1
aL:
	ld = m.G1
	if base.B2i32(ld == 0)|base.B2i32(j == 8) != 0 {
		goto aM
	}
	fN = b2
aN:
	fO = fN
aO:
	fP = 7
	lg = m.G1
	if lg != 0 {
		goto aP
	}
	F = base.B2i32(g&fP == fP)
aQ:
	lh = m.G1
	if lh == 0 {
		goto aR
	}
	b5 = aQ
	dm = bn
	dn = as
aS:
	lo = m.G1
	if base.B2i32(lo == 0)|base.B2i32(j == 9) != 0 {
		goto aT
	}
	fZ = b5
aU:
	du = fZ
	aR = dm
	an = dn
aV:
	lZ = m.G1
	if base.B2i32(lZ == 0)|base.B2i32(j == 10) != 0 {
		goto aW
	}
	f1 = du
aX:
	l4 = m.G1
	if l4 == 0 {
		goto aY
	}
	b8 = f1
aZ:
	l6 = m.G1
	if l6 == 0 {
		goto a0
	}
	b9 = b8
a1:
	l8 = m.G1
	if base.B2i32(l8 == 0)|base.B2i32(j == 11) != 0 {
		goto a2
	}
	N = aR
a3:
	mb = m.G1
	if base.B2i32(mb == 0)|base.B2i32(j == 12) != 0 {
		goto a4
	}
a5:
	md = m.G1
	if md != 0 {
		goto a6
	}
	ca = base.B2i32(h <= N)
a7:
	me = m.G1
	if me == 0 {
		goto a8
	}
	bq = ca
	br = an
a9:
	mf = m.G1
	if base.B2i32(mf == 0)|base.B2i32(j == 13) != 0 {
		goto ba
	}
bb:
	mh = m.G1
	if base.B2i32(mh == 0)|base.B2i32(j == 14) != 0 {
		goto bc
	}
	f3 = B
bd:
	dw = f3
	cb = bq
	cc = br
be:
	mk = m.G1
	if base.B2i32(mk == 0)|base.B2i32(j == 15) != 0 {
		goto bf
	}
	dx = dw
bg:
	mn = m.G1
	if mn == 0 {
		dT = dx
		dU = cb
		dV = N
		dW = cc
		dX = F
		bx = e
		dY = C
		dZ = D
		goto bh
	}
	H = dx
	cd = cb
	at = N
	au = cc
j:
	mo = m.G1
	if base.B2i32(mo == 0)|base.B2i32(j == 16) != 0 {
		goto bi
	}
	f6 = cd
bj:
	mr = m.G1
	if mr == 0 {
		goto bk
	}
	ce = f6
bl:
	mt = m.G1
	if base.B2i32(mt == 0)|base.B2i32(j == 17) != 0 {
		goto bm
	}
	dC = ce
bn:
	m3 = m.G1
	if base.B2i32(m3 == 0)|base.B2i32(j == 18) != 0 {
		goto bo
	}
	ch = dC
bp:
	nB = m.G1
	if base.B2i32(nB == 0)|base.B2i32(j == 19) != 0 {
		goto bq
	}
	E = e
br:
	of = m.G1
	if of == 0 {
		goto bs
	}
	cm = ch
	aa = at
	cn = au
	T = C
bt:
	oj = m.G1
	if base.B2i32(oj == 0)|base.B2i32(j == 20) != 0 {
		goto bu
	}
	aV = cm
bv:
	om = m.G1
	if om == 0 {
		goto bw
	}
	co = aV
	ab = cn
	aX = F
	ac = D
bx:
	op = m.G1
	if base.B2i32(op == 0)|base.B2i32(j == 21) != 0 {
		goto by
	}
	cp = co
bz:
	os = m.G1
	if base.B2i32(os == 0)|base.B2i32(j == 22) != 0 {
		goto bA
	}
	U = aa
bB:
	ov = m.G1
	if base.B2i32(ov == 0)|base.B2i32(j == 23) != 0 {
		goto bC
	}
bD:
	ox = m.G1
	if ox != 0 {
		goto bE
	}
	cq = base.B2i32(h <= U)
bF:
	oy = m.G1
	if oy == 0 {
		goto bG
	}
	cr = cq
	bw = aX
bH:
	oz = m.G1
	if base.B2i32(oz == 0)|base.B2i32(j == 24) != 0 {
		goto bI
	}
bJ:
	oB = m.G1
	if oB == 0 {
		goto bK
	}
	cs = H
	ct = cr
bL:
	oE = m.G1
	if base.B2i32(oE == 0)|base.B2i32(j == 25) != 0 {
		goto bM
	}
bN:
	dQ = cs
	dR = ct
	dS = bw
bO:
	oH = m.G1
	if base.B2i32(oH == 0)|base.B2i32(j == 26) != 0 {
		goto bP
	}
bQ:
	dT = dQ
	dU = dR
	dV = U
	dW = ab
	dX = dS
	bx = E
	dY = T
	dZ = ac
bh:
	oK = m.G1
	if base.B2i32(oK == 0)|base.B2i32(j == 27) != 0 {
		goto bR
	}
bS:
	pf = m.G1
	if pf == 0 {
		goto bT
	}
	cv = dT
	cw = dU
	cx = dV
	cy = dW
	cz = dX
	cA = bx
	cB = f
	cC = g
	cD = h
	cE = dY
	cF = dZ
	cG = k
e:
	pg = m.G1
	if pg == 0 {
		goto bU
	}
	d3 = d
bV:
	pi = m.G1
	if base.B2i32(pi == 0)|base.B2i32(j == 28) != 0 {
		goto bW
	}
bX:
	pk = m.G1
	if pk == 0 {
		goto bY
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR - 60
	gS = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(gS)))
	gT = *(*int32)(unsafe.Add(a, uint32(G)))
	gU = *(*int32)(unsafe.Add(a, uint32(G)+8))
	gV = *(*int32)(unsafe.Add(a, uint32(G)+12))
	gW = *(*int32)(unsafe.Add(a, uint32(G)+16))
	gX = *(*int32)(unsafe.Add(a, uint32(G)+20))
	gY = *(*int32)(unsafe.Add(a, uint32(G)+24))
	gZ = *(*int32)(unsafe.Add(a, uint32(G)+28))
	g0 = *(*int32)(unsafe.Add(a, uint32(G)+32))
	g1 = *(*int32)(unsafe.Add(a, uint32(G)+36))
	g2 = *(*int32)(unsafe.Add(a, uint32(G)+40))
	g3 = *(*int32)(unsafe.Add(a, uint32(G)+44))
	g4 = *(*int32)(unsafe.Add(a, uint32(G)+48))
	g5 = *(*int32)(unsafe.Add(a, uint32(G)+52))
	g6 = *(*int32)(unsafe.Add(a, uint32(G)+56))
	g7 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	d = gT
	B = g7
	cH = gU
	av = gV
	ao = gW
	d4 = gX
	O = gY
	by = gZ
	V = g0
	aY = g1
	W = g2
	X = g3
	P = g4
	Q = g5
	R = g6
	goto H
a:
	pl = m.G2
	pm = *(*int32)(unsafe.Add(a, uint32(pl)))
	*(*int32)(unsafe.Add(a, uint32(pm))) = A
	pn = m.G2
	po = m.G2
	pp = *(*int32)(unsafe.Add(a, uint32(po)))
	*(*int32)(unsafe.Add(a, uint32(pn))) = pp + 4
	pq = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(pq)))
	*(*int32)(unsafe.Add(a, uint32(I))) = l
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(I)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(I)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(I)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(I)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(I)+44)) = w
	*(*int32)(unsafe.Add(a, uint32(I)+48)) = x
	*(*int32)(unsafe.Add(a, uint32(I)+52)) = y
	*(*int32)(unsafe.Add(a, uint32(I)+56)) = z
	pr = m.G2
	ps = m.G2
	pt = *(*int32)(unsafe.Add(a, uint32(ps)))
	*(*int32)(unsafe.Add(a, uint32(pr))) = pt + 60
	m.StepsLeft = b
	return 0
I:
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb - 4
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	j = he
	goto J
K:
	hg = m.G0
	d5 = hg - 128
	m.G0 = d5
	i = d5
	goto L
M:
	d7 = 2
	aZ = 0
	hi = m.G1
	if hi == d7 {
		goto bZ
	}
	bz = d7
	d8 = aZ
	d9 = aZ
	ea = aZ
	eb = aZ
b0:
	hs = m.G1
	if hs == 2 {
		goto b1
	}
	bA = aZ
b2:
	hz = m.G1
	if hz == 0 {
		goto b3
	}
	a1 = d8
	a2 = d9
	a3 = ea
	bB = eb
b4:
	hD = m.G1
	if hD == 0 {
		goto b5
	}
	bC = bz
b6:
	hE = m.G1
	eg = 0
	if base.B2i32(hE == eg)|base.B2i32(bA == eg) != 0 {
		goto b7
	}
	a4 = a1
b8:
	hH = m.G1
	if hH == 0 {
		goto b9
	}
	aw = bC
	ei = a4
ca:
	hI = m.G1
	if hI == 0 {
		goto cb
	}
	bD = ei
cc:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(bA == 1) != 0 {
		goto cd
	}
	ax = bD
ce:
	hM = m.G1
	if hM == 0 {
		goto cf
	}
	cJ = a2
cg:
	hN = m.G1
	if base.B2i32(hN == 0)|base.B2i32(bA == 2) != 0 {
		goto ch
	}
	cK = aw
ci:
	hQ = m.G1
	if hQ == 0 {
		goto cj
	}
ck:
	em = ax
cl:
	hS = m.G1
	if hS == 0 {
		goto cm
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	h2 = m.G1
	if h2 == 1 {
		l = d
		n = B
		o = cH
		p = av
		q = ao
		r = O
		s = by
		t = V
		u = aY
		v = W
		w = X
		x = P
		y = Q
		z = R
		A = 0
		goto a
	}
	a6 = en
	goto N
bZ:
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl - 20
	hm = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(hm)))
	hn = *(*int32)(unsafe.Add(a, uint32(a0)))
	ho = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	hp = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	hq = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	hr = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	bz = hn
	d8 = hr
	d9 = ho
	ea = hp
	eb = hq
	goto b0
f:
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = cO
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX + 4
	hY = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = cL
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = cM
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = cN
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = a3
	*(*int32)(unsafe.Add(a, uint32(a5)+16)) = bB
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 + 20
	en = 0
	goto k
b1:
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv - 4
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	bA = hy
	goto b2
b3:
	hA = m.G0
	ec = hA - 16
	m.G0 = ec
	ed = bz + 17
	ee = 24
	if uint32(ee) < uint32(ed) {
		goto cn
	}
	cI = ee
co:
	m.StepsLeft = b - 1
	hB = Fn2931(m, cI)
	a = m.M
	b = m.StepsLeft
	hC = *(*int32)(unsafe.Add(a, _consts[0]))
	a1 = base.B2i32(hB == 0)
	a2 = cI
	a3 = ec
	bB = hC
	goto b4
cn:
	cI = ed
	goto co
b5:
	if a1 != 0 {
		aw = bz
		ei = a1
		goto ca
	}
	ef = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = ef
	bC = ef
	goto b6
b7:
	m.StepsLeft = b - 1
	hF = Fn2814(m, bC, bB, 5, a2)
	a = m.M
	b = m.StepsLeft
	hG = m.G1
	if hG == 1 {
		cL = bC
		cM = a1
		cN = a2
		cO = 0
		goto f
	}
	a4 = hF
	goto b8
b9:
	eh = 0
	*(*uint8)(unsafe.Add(a, uint32(a4+16))) = uint8(eh)
	*(*int32)(unsafe.Add(a, uint32(a4+12))) = eh
	em = a4
	goto cl
cb:
	ej = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = ej
	bD = ej
	goto cc
cd:
	m.StepsLeft = b - 1
	hK = Fn2814(m, bD, bB, 8197, 24)
	a = m.M
	b = m.StepsLeft
	ek = 1
	hL = m.G1
	if hL == ek {
		cL = aw
		cM = bD
		cN = a2
		cO = ek
		goto f
	}
	ax = hK
	goto ce
cf:
	*(*int32)(unsafe.Add(a, uint32(ax+20))) = aw
	*(*int64)(unsafe.Add(a, uint32(ax+12))) = 0
	cJ = ax + 16
	goto cg
ch:
	el = 1
	m.StepsLeft = b - 1
	hO = Fn2969(m, aw, el)
	a = m.M
	b = m.StepsLeft
	hP = m.G1
	if hP == el {
		cL = aw
		cM = ax
		cN = cJ
		cO = 2
		goto f
	}
	cK = hO
	goto ci
cj:
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cK
	hR = 0
	*(*uint8)(unsafe.Add(a, uint32(cK))) = uint8(hR)
	goto ck
cm:
	m.G0 = a3 + 16
	en = em
	goto k
O:
	m.StepsLeft = b - 1
	h4 = Fn5919(m, a6, 16913568, 2)
	a = m.M
	b = m.StepsLeft
	eo = 1
	h5 = m.G1
	if h5 == eo {
		l = d
		n = B
		o = a6
		p = av
		q = ao
		r = O
		s = by
		t = V
		u = aY
		v = W
		w = X
		x = P
		y = Q
		z = R
		A = eo
		goto a
	}
	e = h4
	goto P
Q:
	h7 = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+127)) = uint8(h7)
	goto R
S:
	ep = 0
	h9 = m.G1
	if h9 == 2 {
		goto cp
	}
	bE = d
	er = ep
cq:
	ih = m.G1
	if ih != 0 {
		goto cr
	}
	cP = 0
cs:
	ii = m.G1
	ij = m.G1
	if ij == 2 {
		goto ct
	}
	es = ep
cu:
	if base.B2i32(ii == 0)|base.B2i32(es == 0) != 0 {
		goto cv
	}
	cQ = bE
cw:
	is = m.G1
	if is == 0 {
		goto cx
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	iE = m.G1
	if iE == 1 {
		l = d
		n = B
		o = a6
		p = av
		q = ao
		r = O
		s = e
		t = V
		u = aY
		v = W
		w = X
		x = P
		y = Q
		z = R
		A = 2
		goto a
	}
	c = ev
	goto T
cy:
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = 0
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz + 4
	iA = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = bE
	*(*int32)(unsafe.Add(a, uint32(eu)+4)) = cP
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD + 8
	ev = 0
	goto l
cp:
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic - 8
	id = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(id)))
	ie = *(*int32)(unsafe.Add(a, uint32(eq)))
	ig = *(*int32)(unsafe.Add(a, uint32(eq)+4))
	bE = ie
	er = ig
	goto cq
cr:
	cP = er
	goto cs
ct:
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im - 4
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	es = ip
	goto cu
cv:
	m.StepsLeft = b - 1
	iq = Fn1919(m, bE)
	a = m.M
	b = m.StepsLeft
	ir = m.G1
	if ir == 1 {
		goto cy
	}
	cQ = iq
	goto cw
cx:
	if cQ < 0 {
		cR = cP
		goto m
	}
	et = cQ & 16777215
	it = *(*int32)(unsafe.Add(a, _consts[24]))
	if it <= et {
		cR = 0
		goto m
	}
	iu = *(*int32)(unsafe.Add(a, uint32(et<<4)+uint32(_consts[25])))
	cR = iu
m:
	ev = cR
	goto l
U:
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	a7 = base.B2i32(iG&2 == 0)
	goto V
W:
	if a7 != 0 {
		cv = B
		cw = a7
		cx = av
		cy = ao
		cz = O
		cA = e
		cB = V
		cC = W
		cD = X
		cE = P
		cF = Q
		cG = R
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ay == 0 {
		cv = B
		cw = a7
		cx = ay
		cy = ao
		cz = O
		cA = e
		cB = V
		cC = W
		cD = X
		cE = P
		cF = Q
		cG = R
		goto e
	}
	ew = ay + 16
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+1)))
	if iI&32 != 0 {
		goto cz
	}
	a8 = ew
cA:
	ex = base.B2i32(a8 == 0)
	if a8 == 0 {
		cv = B
		cw = ex
		cx = ay
		cy = a8
		cz = O
		cA = e
		cB = V
		cC = W
		cD = X
		cE = P
		cF = Q
		cG = R
		goto e
	}
	cS = ex
	cT = ay
	bF = a8
	goto X
cz:
	iJ = *(*int32)(unsafe.Add(a, uint32(ew)))
	a8 = iJ
	goto cA
Y:
	iL = m.G1
	if iL == 2 {
		goto cB
	}
	cU = e
	bG = d
cC:
	iS = m.G1
	if iS == 2 {
		goto cD
	}
	cV = 0
cE:
	iZ = m.G1
	ez = 0
	if base.B2i32(iZ == ez)|base.B2i32(cV == ez) != 0 {
		goto cF
	}
	cW = bG
cG:
	i2 = m.G1
	if base.B2i32(i2 == 0)|base.B2i32(cV == 1) != 0 {
		goto cH
	}
n:
	je = m.G1
	if je == 1 {
		l = d
		n = B
		o = cS
		p = cT
		q = bF
		r = O
		s = e
		t = V
		u = c
		v = W
		w = X
		x = P
		y = Q
		z = R
		A = 3
		goto a
	}
	goto Z
cB:
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO - 8
	iP = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(iP)))
	iQ = *(*int32)(unsafe.Add(a, uint32(ey)))
	iR = *(*int32)(unsafe.Add(a, uint32(ey)+4))
	cU = iQ
	bG = iR
	goto cC
o:
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = eC
	i7 = m.G2
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = i9 + 4
	ja = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = cU
	*(*int32)(unsafe.Add(a, uint32(eD)+4)) = eB
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd + 8
	goto n
cD:
	iT = m.G2
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iV - 4
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	cV = iY
	goto cE
cF:
	m.StepsLeft = b - 1
	i0 = Fn1919(m, bG)
	a = m.M
	b = m.StepsLeft
	i1 = m.G1
	if i1 == 1 {
		eB = bG
		eC = 0
		goto o
	}
	cW = i0
	goto cG
cH:
	m.StepsLeft = b - 1
	i3 = Fn1948(m, cU, cW)
	a = m.M
	b = m.StepsLeft
	eA = 1
	i4 = m.G1
	if i4 == eA {
		eB = cW
		eC = eA
		goto o
	}
	goto n
aa:
	jg = *(*int32)(unsafe.Add(a, uint32(d+72)))
	a9 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(i)+120)) = a9
	eE = a9 + 16
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+1)))
	if jh&32 != 0 {
		goto cI
	}
	eF = eE
cJ:
	eG = *(*int32)(unsafe.Add(a, uint32(a9+12)))
	bH = base.B2i32(eG < 4)
	cX = a9
	cY = eF
	cZ = jg
	c0 = eG
	goto ab
cI:
	ji = *(*int32)(unsafe.Add(a, uint32(eE)))
	eF = ji
	goto cJ
ac:
	if bH != 0 {
		ai = bH
		aj = cX
		ak = bF
		al = O
		f = cY
		g = cZ
		h = c0
		C = P
		am = Q
		k = R
		goto b
	}
	eH = c + 12
	goto ad
af:
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	jl = base.B2i32(eJ != 40)
	if eJ != 40 {
		ai = jl
		aj = az
		ak = aA
		al = aB
		f = K
		g = ap
		h = L
		C = aC
		am = aD
		k = S
		goto b
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(K+1))))
	jm = base.B2i32(eK != 63)
	if eK != 63 {
		ai = jm
		aj = az
		ak = aA
		al = aB
		f = K
		g = ap
		h = L
		C = aC
		am = aD
		k = S
		goto b
	}
	eL = *(*int32)(unsafe.Add(a, uint32(S)))
	jn = base.B2i32(eL != 1)
	if eL != 1 {
		ai = jn
		aj = az
		ak = aA
		al = aB
		f = K
		g = ap
		h = L
		C = aC
		am = aD
		k = S
		goto b
	}
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(c+71))))
	eM = jo & 1
	if eM != 0 {
		ai = eM
		aj = az
		ak = aA
		al = aB
		f = K
		g = ap
		h = L
		C = aC
		am = aD
		k = S
		goto b
	}
	eN = 2
	c1 = K + 3
	ba = L - eN
	aE = K + eN
	aq = ap
	bb = L - 1
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	switch bI - 97 {
	case 0, 3, 20:
		goto cL
	default:
	case 8:
		eO = 1
		goto p
	case 12:
		goto cM
	case 23:
		goto cN
	}
	if uint32(ba) < 2 {
		goto cO
	}
	if bI != 45 {
		bd = ba
		be = aE
		bf = aq
		aF = bI
		bg = bb
		goto d
	}
	eQ = K + L
	bK = c1
	c3 = aq
	bL = bb
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	switch eR - 105 {
	case 0:
		c4 = -2
		goto g
	default:
	case 4:
		goto cQ
	case 15:
		goto cR
	}
	bd = bL - 2
	be = bK
	bf = c3
	aF = eR
	bg = bL
d:
	eU = aF & 255
	bM = eU
	ad = bd
	ar = be
	aG = base.B2i32(eU == 41)
	Y = bf
	ae = aF
	af = bg
	goto ag
cS:
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	bd = 0
	be = c2
	bf = bJ
	aF = jp
	bg = eP
	goto d
h:
	bc = 1
	eP = bb - bc
	c2 = aE + bc
	if bc < ba {
		c1 = c1 + bc
		ba = ba - bc
		aE = c2
		aq = bJ
		bb = eP
		goto cK
	}
	goto cS
cL:
	*(*uint8)(unsafe.Add(a, uint32(i)+127)) = uint8(bI)
	bJ = aq
	goto h
p:
	bJ = eO | aq
	goto h
cM:
	eO = 4
	goto p
cN:
	bJ = aq | 2
	goto h
cO:
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	bd = 1
	be = aE
	bf = aq
	aF = jq
	bg = bb
	goto d
cT:
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(eQ))))
	bd = 0
	be = eQ
	bf = eT
	aF = jr
	bg = c5
	goto d
g:
	eS = 1
	eT = c4 & c3
	c5 = bL - eS
	if 2 < uint32(c5) {
		bK = bK + eS
		c3 = eT
		bL = c5
		goto cP
	}
	goto cT
cQ:
	c4 = -5
	goto g
cR:
	c4 = -3
	goto g
ah:
	if aG != 0 {
		fn = bM
		aP = ad
		bU = ar
		dc = aG
		fo = K
		fp = L
		dd = S
		goto ay
	}
	bN = base.B2i32(bM != 58)
	goto ai
aj:
	if bN != 0 {
		bi = bN
		bj = ad
		bk = ar
		aN = aG
		bl = K
		bm = L
		aO = S
		goto c
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(ad+ar-1))))
	ju = base.B2i32(eV != 41)
	if eV != 41 {
		bi = ju
		bj = ad
		bk = ar
		aN = aG
		bl = K
		bm = L
		aO = S
		goto c
	}
	jv = m.G0
	eW = *(*int32)(unsafe.Add(a, _consts[26]))
	if eW != 0 {
		c6 = eW
		goto q
	}
	eX = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(jv-16)+12)) = eX
	eY = 0
	eZ = *(*int32)(unsafe.Add(a, uint32(eX+28)))
	if eZ == eY {
		c6 = eY
		goto q
	}
	jw = *(*int32)(unsafe.Add(a, uint32(eZ+12)))
	c6 = jw
q:
	jx = *(*int32)(unsafe.Add(a, uint32(c6+312)))
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(i)+112)) = e0
	e1 = i + 16
	base.MemoryFill(m, e1, e0, int32(90))
	e2 = ar + 1
	e3 = ad - 2
	ag = jx
	bO = e1
	aH = i + 112
	Z = e2
	ah = e3
	aI = e2 + e3
	goto ak
al:
	m.StepsLeft = b - 1
	jz = Fn5303(m, Z, aI, c, aH, bO, Y)
	a = m.M
	b = m.StepsLeft
	jA = m.G1
	if jA == 1 {
		l = d
		n = B
		o = ag
		p = ad
		q = bO
		r = aH
		s = e
		t = Z
		u = c
		v = Y
		w = ah
		x = ae
		y = af
		z = aI
		A = 4
		goto a
	}
	aJ = jz
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aJ
	jC = base.B2i32(aJ == 2)
	if aJ == 2 {
		bi = ag
		bj = aJ
		bk = jC
		aN = aH
		bl = Z
		bm = ah
		aO = aI
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(i)+112))
	if bP != 0 {
		goto cU
	}
cV:
	jE = m.G0
	e4 = *(*int32)(unsafe.Add(a, _consts[26]))
	if e4 != 0 {
		c7 = e4
		goto r
	}
	e5 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(jE-16)+12)) = e5
	e6 = 0
	e7 = *(*int32)(unsafe.Add(a, uint32(e5+28)))
	if e7 == e6 {
		c7 = e6
		goto r
	}
	jF = *(*int32)(unsafe.Add(a, uint32(e7+12)))
	c7 = jF
r:
	*(*int32)(unsafe.Add(a, uint32(c7+312))) = 2
	c8 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	e8 = c8 + 16
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(c8)+1)))
	if jG&32 != 0 {
		goto cW
	}
	c9 = e8
cX:
	jI = *(*int32)(unsafe.Add(a, uint32(c8+12)))
	jJ = *(*int32)(unsafe.Add(a, _consts[41]))
	bQ = c9
	bR = jJ
	aK = jI + c9
	aL = i + 116
	goto ao
cU:
	jD = base.B2i32(bP != c)
	if bP != c {
		bi = ag
		bj = bP
		bk = jD
		aN = aH
		bl = Z
		bm = ah
		aO = aI
		goto c
	}
	goto cV
cW:
	jH = *(*int32)(unsafe.Add(a, uint32(e8)))
	c9 = jH
	goto cX
ap:
	m.StepsLeft = b - 1
	jL = Fn5450(m, aL, bQ, aK, Y, c, bR, 0)
	a = m.M
	b = m.StepsLeft
	jM = m.G1
	if jM == 1 {
		l = d
		n = B
		o = ag
		p = bQ
		q = bR
		r = aK
		s = e
		t = Z
		u = c
		v = Y
		w = ah
		x = ae
		y = af
		z = aL
		A = 5
		goto a
	}
	aM = jL
	goto aq
ar:
	jO = *(*int32)(unsafe.Add(a, uint32(i)+116))
	bS = jO
	goto as
at:
	jQ = m.G1
	if jQ == 2 {
		goto cY
	}
	bh = bS
cZ:
	jX = m.G1
	if jX == 2 {
		goto c0
	}
	e9 = 0
c1:
	j4 = m.G1
	if j4|bh != 0 {
		goto c2
	}
s:
	ki = m.G1
	if ki == 1 {
		l = d
		n = B
		o = ag
		p = aM
		q = bS
		r = aK
		s = e
		t = Z
		u = c
		v = Y
		w = ah
		x = ae
		y = af
		z = aL
		A = 6
		goto a
	}
	goto au
cY:
	jR = m.G2
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = jT - 4
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	bh = jW
	goto cZ
c3:
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = 0
	ka = m.G2
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	fb = 4
	*(*int32)(unsafe.Add(a, uint32(ka))) = kc + fb
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = bh
	kf = m.G2
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kh + fb
	goto s
c0:
	jY = m.G2
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = j0 - 4
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	e9 = j3
	goto c1
c2:
	j5 = m.G1
	fa = 0
	if base.B2i32(j5 == fa)|base.B2i32(e9 == fa) != 0 {
		goto c4
	}
c5:
	j7 = m.G1
	if j7 == 0 {
		goto c6
	}
c7:
	goto s
c4:
	m.StepsLeft = b - 1
	Fn5413(m, bh)
	a = m.M
	b = m.StepsLeft
	j6 = m.G1
	if j6 == 1 {
		goto c3
	}
	goto c5
c6:
	m.StepsLeft = b - 1
	Fn8210(m, bh)
	a = m.M
	b = m.StepsLeft
	goto c7
av:
	kk = m.G0
	fc = *(*int32)(unsafe.Add(a, _consts[26]))
	if fc != 0 {
		da = fc
		goto t
	}
	fd = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(kk-16)+12)) = fd
	fe = 0
	ff = *(*int32)(unsafe.Add(a, uint32(fd+28)))
	if ff == fe {
		da = fe
		goto t
	}
	kl = *(*int32)(unsafe.Add(a, uint32(ff+12)))
	da = kl
t:
	db = da + 312
	*(*int32)(unsafe.Add(a, uint32(db))) = ag
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = i + 12
	fg = base.B2i32(aM == 0)
	if aM == 0 {
		ai = fg
		aj = aM
		ak = db
		al = aK
		f = Z
		g = Y
		h = ah
		C = ae
		am = af
		k = aL
		goto b
	}
	fh = fg
	fi = db
	goto aw
ax:
	bT = *(*int32)(unsafe.Add(a, uint32(d+12)))
	fj = bT + 16
	fk = d + 72
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+1)))
	if kn&32 != 0 {
		goto c8
	}
	fl = fj
c9:
	kp = *(*int32)(unsafe.Add(a, uint32(fk)))
	kq = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+127)) = uint8(kq)
	fm = bT + 12
	kr = *(*int32)(unsafe.Add(a, uint32(fm)))
	ai = fm
	aj = bT
	ak = fk
	al = aN
	f = fl
	g = kp
	h = kr
	C = ae
	am = af
	k = aO
	goto b
c8:
	ko = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = ko
	goto c9
az:
	fq = 1
	fr = bU + fq
	fs = aP - fq
	ft = base.B2i32(4 < aP)
	if 4 < aP {
		eI = ft
		az = aP
		aA = bU
		aB = dc
		K = fr
		ap = Y
		L = fs
		aC = ae
		aD = af
		S = dd
		goto ae
	}
	fu = ft
	fv = fr
	fw = fs
	goto aA
aB:
	fx = g & 4
	if fx != 0 {
		goto da
	}
	bV = i + 16
db:
	fy = g & 1
	if fy != 0 {
		goto dc
	}
	bW = bV
dd:
	fz = g & 2
	if fz != 0 {
		goto de
	}
	de = bW
df:
	fA = 0
	*(*uint8)(unsafe.Add(a, uint32(de))) = uint8(fA)
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	aQ = fy
	bn = de
	as = fx
	bX = base.B2i32(kx == fA)
	D = fz
	goto aC
da:
	ku = 109
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(ku)
	bV = i + 17
	goto db
dc:
	kv = 105
	*(*uint8)(unsafe.Add(a, uint32(bV))) = uint8(kv)
	bW = bV + 1
	goto dd
de:
	kw = 120
	*(*uint8)(unsafe.Add(a, uint32(bW))) = uint8(kw)
	de = bW + 1
	goto df
aD:
	if bX != 0 {
		fL = bX
		goto aH
	}
	bY = i + 16
	goto aE
aF:
	fB = 0
	kA = m.G1
	if kA == 2 {
		goto dg
	}
	dg = e
	bo = bY
	dh = fB
dh:
	kI = m.G1
	if kI == 2 {
		goto di
	}
	di = fB
dj:
	kP = m.G1
	if kP == 0 {
		goto dk
	}
	bZ = dg
dl:
	kR = m.G1
	fC = 0
	if base.B2i32(kR == fC)|base.B2i32(di == fC) != 0 {
		goto dm
	}
dn:
	kT = m.G1
	if kT == 0 {
		goto do
	}
	b0 = bZ
dp:
	kU = m.G1
	if kU == 0 {
		goto dq
	}
	dj = dh
dr:
	kW = m.G1
	if base.B2i32(kW == 0)|base.B2i32(di == 1) != 0 {
		goto ds
	}
	fF = b0
dt:
	kZ = m.G1
	if kZ == 0 {
		goto du
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	k9 = m.G1
	if k9 == 1 {
		l = d
		n = B
		o = aQ
		p = bn
		q = as
		r = bY
		s = e
		t = f
		u = c
		v = g
		w = h
		x = C
		y = D
		z = k
		A = 7
		goto a
	}
	fK = fJ
	goto aG
dg:
	kB = m.G2
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = kD - 12
	kE = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(kE)))
	kF = *(*int32)(unsafe.Add(a, uint32(df)))
	kG = *(*int32)(unsafe.Add(a, uint32(df)+4))
	kH = *(*int32)(unsafe.Add(a, uint32(df)+8))
	dg = kF
	bo = kG
	dh = kH
	goto dh
v:
	k0 = m.G2
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = fI
	k2 = m.G2
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = k4 + 4
	k5 = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = fG
	*(*int32)(unsafe.Add(a, uint32(dk)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(dk)+8)) = fH
	k6 = m.G2
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(k6))) = k8 + 12
	fJ = 0
	goto u
di:
	kJ = m.G2
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = kL - 4
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	di = kO
	goto dj
dk:
	if bo != 0 {
		b0 = dg
		goto dp
	}
	kQ = *(*int32)(unsafe.Add(a, _consts[7]))
	bZ = kQ
	goto dl
dm:
	fD = 0
	m.StepsLeft = b - 1
	Fn2345(m, bZ, 16831967, fD)
	a = m.M
	b = m.StepsLeft
	kS = m.G1
	if kS == 1 {
		fG = bZ
		fH = dh
		fI = fD
		goto v
	}
	goto dn
do:
	base.Wasm_trap_unreachable()
	for {
	}
dq:
	m.StepsLeft = b - 1
	kV = Fn8202(m, bo)
	a = m.M
	b = m.StepsLeft
	dj = kV
	goto dr
ds:
	m.StepsLeft = b - 1
	kX = Fn5919(m, b0, bo, dj)
	a = m.M
	b = m.StepsLeft
	fE = 1
	kY = m.G1
	if kY == fE {
		fG = b0
		fH = dj
		fI = fE
		goto v
	}
	fF = kX
	goto dt
du:
	fJ = fF
	goto u
aI:
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(i)+127)))
	b1 = base.B2i32(lb == 0)
	goto aJ
aK:
	if b1 != 0 {
		fO = b1
		goto aO
	}
	b2 = i + 127
	goto aL
aM:
	fM = 1
	m.StepsLeft = b - 1
	le = Fn5919(m, e, b2, fM)
	a = m.M
	b = m.StepsLeft
	lf = m.G1
	if lf == fM {
		l = d
		n = B
		o = aQ
		p = bn
		q = as
		r = b2
		s = e
		t = f
		u = c
		v = g
		w = h
		x = C
		y = D
		z = k
		A = 8
		goto a
	}
	fN = le
	goto aN
aP:
	F = fO
	goto aQ
aR:
	if F != 0 {
		du = aQ
		aR = bn
		an = as
		goto aV
	}
	li = 45
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(li)
	lj = base.B2i32(as == 0)
	if as == 0 {
		goto dv
	}
	b3 = i + 17
dw:
	if aQ == 0 {
		goto dx
	}
	b4 = b3
dy:
	if D == 0 {
		goto dz
	}
	dl = b4
dA:
	ln = 0
	*(*uint8)(unsafe.Add(a, uint32(dl))) = uint8(ln)
	b5 = i + 16
	dm = dl
	dn = lj
	goto aS
dv:
	lk = 109
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(lk)
	b3 = i + 18
	goto dw
dx:
	ll = 105
	*(*uint8)(unsafe.Add(a, uint32(b3))) = uint8(ll)
	b4 = b3 + 1
	goto dy
dz:
	lm = 120
	*(*uint8)(unsafe.Add(a, uint32(b4))) = uint8(lm)
	dl = b4 + 1
	goto dA
aT:
	fQ = 0
	lp = m.G1
	if lp == 2 {
		goto dB
	}
	dp = e
	bp = b5
	dq = fQ
dC:
	lx = m.G1
	if lx == 2 {
		goto dD
	}
	dr = fQ
dE:
	lE = m.G1
	if lE == 0 {
		goto dF
	}
	b6 = dp
dG:
	lG = m.G1
	fR = 0
	if base.B2i32(lG == fR)|base.B2i32(dr == fR) != 0 {
		goto dH
	}
dI:
	lI = m.G1
	if lI == 0 {
		goto dJ
	}
	b7 = b6
dK:
	lJ = m.G1
	if lJ == 0 {
		goto dL
	}
	ds = dq
dM:
	lL = m.G1
	if base.B2i32(lL == 0)|base.B2i32(dr == 1) != 0 {
		goto dN
	}
	fU = b7
dO:
	lO = m.G1
	if lO == 0 {
		goto dP
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	lY = m.G1
	if lY == 1 {
		l = d
		n = B
		o = b5
		p = dm
		q = dn
		r = F
		s = e
		t = f
		u = c
		v = g
		w = h
		x = C
		y = D
		z = k
		A = 9
		goto a
	}
	fZ = fY
	goto aU
dB:
	lq = m.G2
	lr = m.G2
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(lq))) = ls - 12
	lt = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(lt)))
	lu = *(*int32)(unsafe.Add(a, uint32(do)))
	lv = *(*int32)(unsafe.Add(a, uint32(do)+4))
	lw = *(*int32)(unsafe.Add(a, uint32(do)+8))
	dp = lu
	bp = lv
	dq = lw
	goto dC
x:
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = fX
	lR = m.G2
	lS = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(lR))) = lT + 4
	lU = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = fV
	*(*int32)(unsafe.Add(a, uint32(dt)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(dt)+8)) = fW
	lV = m.G2
	lW = m.G2
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	*(*int32)(unsafe.Add(a, uint32(lV))) = lX + 12
	fY = 0
	goto w
dD:
	ly = m.G2
	lz = m.G2
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	*(*int32)(unsafe.Add(a, uint32(ly))) = lA - 4
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	dr = lD
	goto dE
dF:
	if bp != 0 {
		b7 = dp
		goto dK
	}
	lF = *(*int32)(unsafe.Add(a, _consts[7]))
	b6 = lF
	goto dG
dH:
	fS = 0
	m.StepsLeft = b - 1
	Fn2345(m, b6, 16831967, fS)
	a = m.M
	b = m.StepsLeft
	lH = m.G1
	if lH == 1 {
		fV = b6
		fW = dq
		fX = fS
		goto x
	}
	goto dI
dJ:
	base.Wasm_trap_unreachable()
	for {
	}
dL:
	m.StepsLeft = b - 1
	lK = Fn8202(m, bp)
	a = m.M
	b = m.StepsLeft
	ds = lK
	goto dM
dN:
	m.StepsLeft = b - 1
	lM = Fn5919(m, b7, bp, ds)
	a = m.M
	b = m.StepsLeft
	fT = 1
	lN = m.G1
	if lN == fT {
		fV = b7
		fW = ds
		fX = fT
		goto x
	}
	fU = lM
	goto dO
dP:
	fY = fU
	goto w
aW:
	f0 = 1
	m.StepsLeft = b - 1
	l2 = Fn5919(m, e, 16918071, f0)
	a = m.M
	b = m.StepsLeft
	l3 = m.G1
	if l3 == f0 {
		l = d
		n = B
		o = du
		p = aR
		q = an
		r = F
		s = e
		t = f
		u = c
		v = g
		w = h
		x = C
		y = D
		z = k
		A = 10
		goto a
	}
	f1 = l2
	goto aX
aY:
	l5 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	b8 = base.B2i32(l5 != 1)
	goto aZ
a0:
	if b8 != 0 {
		H = B
		cd = b8
		at = aR
		au = an
		goto j
	}
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(c+71))))
	dv = l7 & 1
	if dv != 0 {
		H = B
		cd = dv
		at = aR
		au = an
		goto j
	}
	b9 = dv
	goto a1
a2:
	m.StepsLeft = b - 1
	l9 = Fn5411(m, f, h, c, g)
	a = m.M
	b = m.StepsLeft
	ma = m.G1
	if ma == 1 {
		l = d
		n = B
		o = b9
		p = aR
		q = an
		r = F
		s = e
		t = f
		u = c
		v = g
		w = h
		x = C
		y = D
		z = k
		A = 11
		goto a
	}
	N = l9
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn5408(m, e, f, N, c, 0, B)
	a = m.M
	b = m.StepsLeft
	mc = m.G1
	if mc == 1 {
		l = d
		n = B
		o = b9
		p = N
		q = an
		r = F
		s = e
		t = f
		u = c
		v = g
		w = h
		x = C
		y = D
		z = k
		A = 12
		goto a
	}
	goto a5
a6:
	ca = b9
	goto a7
a8:
	if ca != 0 {
		dw = B
		cb = ca
		cc = an
		goto be
	}
	bq = h - N
	br = N + f
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn5408(m, e, br, bq, c, 0, B)
	a = m.M
	b = m.StepsLeft
	mg = m.G1
	if mg == 1 {
		l = d
		n = B
		o = bq
		p = N
		q = br
		r = F
		s = e
		t = f
		u = c
		v = g
		w = h
		x = C
		y = D
		z = k
		A = 13
		goto a
	}
	goto bb
bc:
	f2 = 1
	m.StepsLeft = b - 1
	mi = Fn5919(m, e, 16976653, f2)
	a = m.M
	b = m.StepsLeft
	mj = m.G1
	if mj == f2 {
		l = d
		n = B
		o = bq
		p = N
		q = br
		r = F
		s = e
		t = f
		u = c
		v = g
		w = h
		x = C
		y = D
		z = k
		A = 14
		goto a
	}
	f3 = mi
	goto bd
bf:
	f4 = 1
	m.StepsLeft = b - 1
	ml = Fn5919(m, e, 16943024, f4)
	a = m.M
	b = m.StepsLeft
	mm = m.G1
	if mm == f4 {
		l = d
		n = dw
		o = cb
		p = N
		q = cc
		r = F
		s = e
		t = f
		u = c
		v = g
		w = h
		x = C
		y = D
		z = k
		A = 15
		goto a
	}
	dx = ml
	goto bg
bi:
	f5 = 1
	m.StepsLeft = b - 1
	mp = Fn5919(m, e, 16943024, f5)
	a = m.M
	b = m.StepsLeft
	mq = m.G1
	if mq == f5 {
		l = d
		n = H
		o = cd
		p = at
		q = au
		r = F
		s = e
		t = f
		u = c
		v = g
		w = h
		x = C
		y = D
		z = k
		A = 16
		goto a
	}
	f6 = mp
	goto bj
bk:
	ms = *(*int32)(unsafe.Add(a, _consts[42]))
	ce = ms
	goto bl
bm:
	mu = m.G1
	if mu == 2 {
		goto dQ
	}
	bs = e
	bt = ce
dR:
	mB = m.G1
	if mB == 2 {
		goto dS
	}
	dy = 0
dT:
	mI = m.G1
	if bt != 0 {
		goto dU
	}
	f8 = 1
dV:
	if f8 != 0 {
		goto dW
	}
	cf = bs
dX:
	mN = m.G1
	if mN == 0 {
		goto dY
	}
	dA = bt
dZ:
	mP = m.G1
	if base.B2i32(mP == 0)|base.B2i32(dy == 1) != 0 {
		goto d0
	}
	gc = cf
d1:
	mS = m.G1
	if mS == 0 {
		goto d2
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m2 = m.G1
	if m2 == 1 {
		l = d
		n = H
		o = ce
		p = at
		q = au
		r = F
		s = e
		t = f
		u = c
		v = g
		w = h
		x = C
		y = D
		z = k
		A = 17
		goto a
	}
	dC = dB
	goto bn
dQ:
	mv = m.G2
	mw = m.G2
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	*(*int32)(unsafe.Add(a, uint32(mv))) = mx - 8
	my = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(my)))
	mz = *(*int32)(unsafe.Add(a, uint32(f7)))
	mA = *(*int32)(unsafe.Add(a, uint32(f7)+4))
	bs = mz
	bt = mA
	goto dR
y:
	mT = m.G2
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	*(*int32)(unsafe.Add(a, uint32(mU))) = gf
	mV = m.G2
	mW = m.G2
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	*(*int32)(unsafe.Add(a, uint32(mV))) = mX + 4
	mY = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gd
	*(*int32)(unsafe.Add(a, uint32(gg)+4)) = ge
	mZ = m.G2
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = m1 + 8
	dB = 0
	goto i
dS:
	mC = m.G2
	mD = m.G2
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	*(*int32)(unsafe.Add(a, uint32(mC))) = mE - 4
	mF = m.G2
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	dy = mH
	goto dT
dU:
	f8 = mI
	goto dV
dW:
	mJ = m.G1
	f9 = 0
	if base.B2i32(mJ == f9)|base.B2i32(dy == f9) != 0 {
		goto d3
	}
	dz = bs
d4:
	mM = m.G1
	if mM == 0 {
		goto d5
	}
	cf = dz
	goto dX
d3:
	ga = 0
	m.StepsLeft = b - 1
	mK = Fn1948(m, bs, ga)
	a = m.M
	b = m.StepsLeft
	mL = m.G1
	if mL == 1 {
		gd = bs
		ge = bt
		gf = ga
		goto y
	}
	dz = mK
	goto d4
d5:
	dB = dz
	goto i
dY:
	mO = *(*int32)(unsafe.Add(a, uint32(bt+68)))
	dA = mO & 16777215
	goto dZ
d0:
	m.StepsLeft = b - 1
	mQ = Fn1948(m, cf, dA)
	a = m.M
	b = m.StepsLeft
	gb = 1
	mR = m.G1
	if mR == gb {
		gd = cf
		ge = dA
		gf = gb
		goto y
	}
	gc = mQ
	goto d1
d2:
	dB = gc
	goto i
bo:
	gh = 0
	m4 = m.G1
	if m4 == 2 {
		goto d6
	}
	cg = c
	gj = gh
d7:
	nb = m.G1
	if nb == 2 {
		goto d8
	}
	gk = gh
d9:
	ni = m.G1
	if ni == 0 {
		goto ea
	}
	bu = gj
eb:
	nk = m.G1
	if nk == 0 {
		goto ec
	}
	dF = cg
ed:
	nn = m.G1
	gp = 0
	if base.B2i32(nn == gp)|base.B2i32(gk == gp) != 0 {
		goto ee
	}
ef:
	np = m.G1
	if np == 0 {
		goto eg
	}
	dG = dF
z:
	nq = m.G1
	if nq == 0 {
		goto eh
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	nA = m.G1
	if nA == 1 {
		l = d
		n = H
		o = dC
		p = at
		q = au
		r = F
		s = e
		t = f
		u = c
		v = g
		w = h
		x = C
		y = D
		z = k
		A = 18
		goto a
	}
	ch = gr
	goto bp
d6:
	m5 = m.G2
	m6 = m.G2
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	*(*int32)(unsafe.Add(a, uint32(m5))) = m7 - 8
	m8 = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(m8)))
	m9 = *(*int32)(unsafe.Add(a, uint32(gi)))
	na = *(*int32)(unsafe.Add(a, uint32(gi)+4))
	cg = m9
	gj = na
	goto d7
ei:
	nr = m.G2
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	*(*int32)(unsafe.Add(a, uint32(ns))) = 0
	nt = m.G2
	nu = m.G2
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	*(*int32)(unsafe.Add(a, uint32(nt))) = nv + 4
	nw = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(nw)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = dF
	*(*int32)(unsafe.Add(a, uint32(gq)+4)) = bu
	nx = m.G2
	ny = m.G2
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	*(*int32)(unsafe.Add(a, uint32(nx))) = nz + 8
	gr = 0
	goto A
d8:
	nc = m.G2
	nd = m.G2
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	*(*int32)(unsafe.Add(a, uint32(nc))) = ne - 4
	nf = m.G2
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	gk = nh
	goto d9
ea:
	nj = m.G0
	gl = nj - 16
	m.G0 = gl
	bu = gl
	goto eb
ec:
	if cg == 0 {
		goto ej
	}
	nl = *(*int32)(unsafe.Add(a, uint32(cg+68)))
	dD = nl & 16777215
	gm = base.B2i32(255 < uint32(dD))
	if gm == 0 {
		goto ek
	}
	gn = gm
el:
	*(*int32)(unsafe.Add(a, uint32(bu))) = dD
	dF = gn
	goto ed
ej:
	dG = 2
	goto z
ek:
	nm = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	dE = Fn1438(m, nm, dD)
	a = m.M
	b = m.StepsLeft
	if dE != 2 {
		dG = dE
		goto z
	}
	gn = dE
	goto el
ee:
	m.StepsLeft = b - 1
	Fn2365(m, 16792454, bu)
	a = m.M
	b = m.StepsLeft
	no = m.G1
	if no == 1 {
		goto ei
	}
	goto ef
eg:
	base.Wasm_trap_unreachable()
	for {
	}
eh:
	m.G0 = bu + 16
	gr = dG
	goto A
bq:
	ci = 0
	gs = 2
	nC = m.G1
	if nC == gs {
		goto em
	}
	bv = e
	dH = ch
	cj = ci
	dI = gs
	gt = ci
	gu = ci
en:
	nN = m.G1
	if nN == 2 {
		goto eo
	}
	dJ = ci
ep:
	nU = m.G1
	if nU == 0 {
		goto eq
	}
	ck = dH
	cl = gt
	dK = gu
er:
	nW = m.G1
	gv = 0
	if base.B2i32(nW == gv)|base.B2i32(dJ == gv) != 0 {
		goto es
	}
	dL = ck
et:
	nZ = m.G1
	if nZ == 0 {
		goto eu
	}
	dM = cj
ev:
	n1 = m.G1
	if base.B2i32(n1 == 0)|base.B2i32(dJ == 1) != 0 {
		goto ew
	}
	gy = bv
ex:
	n4 = m.G1
	if n4 == 0 {
		goto ey
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	oe = m.G1
	if oe == 1 {
		l = d
		n = H
		o = ch
		p = at
		q = au
		r = F
		s = e
		t = f
		u = c
		v = g
		w = h
		x = C
		y = D
		z = k
		A = 19
		goto a
	}
	E = gC
	goto br
em:
	nD = m.G2
	nE = m.G2
	nF = *(*int32)(unsafe.Add(a, uint32(nE)))
	*(*int32)(unsafe.Add(a, uint32(nD))) = nF - 24
	nG = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(nG)))
	nH = *(*int32)(unsafe.Add(a, uint32(aS)))
	nI = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	nJ = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	nK = *(*int32)(unsafe.Add(a, uint32(aS)+16))
	nL = *(*int32)(unsafe.Add(a, uint32(aS)+20))
	nM = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	bv = nH
	dH = nM
	cj = nI
	dI = nJ
	gt = nK
	gu = nL
	goto en
C:
	n5 = m.G2
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	*(*int32)(unsafe.Add(a, uint32(n6))) = gB
	n7 = m.G2
	n8 = m.G2
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	*(*int32)(unsafe.Add(a, uint32(n7))) = n9 + 4
	oa = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(oa)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = bv
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = gz
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = gA
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = dI
	*(*int32)(unsafe.Add(a, uint32(aU)+16)) = cl
	*(*int32)(unsafe.Add(a, uint32(aU)+20)) = dK
	ob = m.G2
	oc = m.G2
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	*(*int32)(unsafe.Add(a, uint32(ob))) = od + 24
	gC = 0
	goto B
eo:
	nO = m.G2
	nP = m.G2
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	*(*int32)(unsafe.Add(a, uint32(nO))) = nQ - 4
	nR = m.G2
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	dJ = nT
	goto ep
eq:
	nV = m.G0
	aT = nV - 16
	m.G0 = aT
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = dH
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = bv
	ck = aT + 12
	cl = aT
	dK = aT + 8
	goto er
es:
	gw = 1
	m.StepsLeft = b - 1
	nX = Fn6715(m, gw, ck, dK, cj, dI)
	a = m.M
	b = m.StepsLeft
	nY = m.G1
	if nY == gw {
		gz = ck
		gA = cj
		gB = 0
		goto C
	}
	dL = nX
	goto et
eu:
	n0 = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	dM = n0
	goto ev
ew:
	m.StepsLeft = b - 1
	n2 = Fn6716(m, dM, bv, dL)
	a = m.M
	b = m.StepsLeft
	gx = 1
	n3 = m.G1
	if n3 == gx {
		gz = dL
		gA = dM
		gB = gx
		goto C
	}
	gy = n2
	goto ex
ey:
	m.G0 = cl + 16
	gC = gy
	goto B
bs:
	gD = E + 16
	og = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	if og&32 != 0 {
		goto ez
	}
	dN = gD
eA:
	gE = E + 12
	oi = *(*int32)(unsafe.Add(a, uint32(gE)))
	gF = dN + oi
	cm = gF - 1
	aa = gF
	cn = dN
	T = gE
	goto bt
ez:
	oh = *(*int32)(unsafe.Add(a, uint32(gD)))
	dN = oh
	goto eA
bu:
	m.StepsLeft = b - 1
	ok = Fn5463(m, c, cn, cm, aa)
	a = m.M
	b = m.StepsLeft
	ol = m.G1
	if ol == 1 {
		l = d
		n = H
		o = cm
		p = aa
		q = cn
		r = F
		s = E
		t = f
		u = c
		v = g
		w = h
		x = T
		y = D
		z = k
		A = 20
		goto a
	}
	aV = ok
	goto bv
bw:
	aW = aa - aV
	dO = i - (aW+15)&-16
	m.G0 = dO
	on = base.B2i32(aV == aa)
	if aV == aa {
		dP = on
		goto D
	}
	gG = base.B2i32(aW == 0)
	if aW == 0 {
		dP = gG
		goto D
	}
	base.MemoryCopy(m, dO, aV, aW)
	dP = gG
D:
	oo = *(*int32)(unsafe.Add(a, uint32(T)))
	co = oo - aW
	ab = aW
	aX = dP
	ac = dO
	goto bx
by:
	m.StepsLeft = b - 1
	oq = Fn5882(m, E, co)
	a = m.M
	b = m.StepsLeft
	or = m.G1
	if or == 1 {
		l = d
		n = H
		o = co
		p = aa
		q = ab
		r = aX
		s = E
		t = f
		u = c
		v = g
		w = h
		x = T
		y = ac
		z = k
		A = 21
		goto a
	}
	cp = oq
	goto bz
bA:
	m.StepsLeft = b - 1
	ot = Fn5411(m, f, h, c, g)
	a = m.M
	b = m.StepsLeft
	ou = m.G1
	if ou == 1 {
		l = d
		n = H
		o = cp
		p = aa
		q = ab
		r = aX
		s = E
		t = f
		u = c
		v = g
		w = h
		x = T
		y = ac
		z = k
		A = 22
		goto a
	}
	U = ot
	goto bB
bC:
	m.StepsLeft = b - 1
	Fn5408(m, E, f, U, c, 0, H)
	a = m.M
	b = m.StepsLeft
	ow = m.G1
	if ow == 1 {
		l = d
		n = H
		o = cp
		p = U
		q = ab
		r = aX
		s = E
		t = f
		u = c
		v = g
		w = h
		x = T
		y = ac
		z = k
		A = 23
		goto a
	}
	goto bD
bE:
	cq = cp
	goto bF
bG:
	if cq != 0 {
		dQ = H
		dR = cq
		dS = aX
		goto bO
	}
	cr = h - U
	bw = U + f
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn5408(m, E, bw, cr, c, 0, H)
	a = m.M
	b = m.StepsLeft
	oA = m.G1
	if oA == 1 {
		l = d
		n = H
		o = cr
		p = U
		q = ab
		r = bw
		s = E
		t = f
		u = c
		v = g
		w = h
		x = T
		y = ac
		z = k
		A = 24
		goto a
	}
	goto bJ
bK:
	oC = *(*int32)(unsafe.Add(a, uint32(E+12)))
	oD = *(*int32)(unsafe.Add(a, _consts[42]))
	cs = oD
	ct = oC
	goto bL
bM:
	gH = 1
	m.StepsLeft = b - 1
	oF = Fn5916(m, E, ct, 16976653, gH, cs)
	a = m.M
	b = m.StepsLeft
	oG = m.G1
	if oG == gH {
		l = d
		n = cs
		o = ct
		p = U
		q = ab
		r = bw
		s = E
		t = f
		u = c
		v = g
		w = h
		x = T
		y = ac
		z = k
		A = 25
		goto a
	}
	goto bN
bP:
	m.StepsLeft = b - 1
	oI = Fn5919(m, E, ac, ab)
	a = m.M
	b = m.StepsLeft
	oJ = m.G1
	if oJ == 1 {
		l = d
		n = dQ
		o = dR
		p = U
		q = ab
		r = dS
		s = E
		t = f
		u = c
		v = g
		w = h
		x = T
		y = ac
		z = k
		A = 26
		goto a
	}
	goto bQ
bR:
	oL = m.G1
	if oL == 2 {
		goto eB
	}
	d0 = bx
	cu = d
eC:
	oS = m.G1
	if oS == 2 {
		goto eD
	}
	d1 = 0
eE:
	oZ = m.G1
	gJ = 0
	if base.B2i32(oZ == gJ)|base.B2i32(d1 == gJ) != 0 {
		goto eF
	}
	d2 = cu
eG:
	o2 = m.G1
	if base.B2i32(o2 == 0)|base.B2i32(d1 == 1) != 0 {
		goto eH
	}
E:
	pe = m.G1
	if pe == 1 {
		l = d
		n = dT
		o = dU
		p = dV
		q = dW
		r = dX
		s = bx
		t = f
		u = c
		v = g
		w = h
		x = dY
		y = dZ
		z = k
		A = 27
		goto a
	}
	goto bS
eB:
	oM = m.G2
	oN = m.G2
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	*(*int32)(unsafe.Add(a, uint32(oM))) = oO - 8
	oP = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(oP)))
	oQ = *(*int32)(unsafe.Add(a, uint32(gI)))
	oR = *(*int32)(unsafe.Add(a, uint32(gI)+4))
	d0 = oQ
	cu = oR
	goto eC
F:
	o5 = m.G2
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)))
	*(*int32)(unsafe.Add(a, uint32(o6))) = gM
	o7 = m.G2
	o8 = m.G2
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)))
	*(*int32)(unsafe.Add(a, uint32(o7))) = o9 + 4
	pa = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(pa)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = d0
	*(*int32)(unsafe.Add(a, uint32(gN)+4)) = gL
	pb = m.G2
	pc = m.G2
	pd = *(*int32)(unsafe.Add(a, uint32(pc)))
	*(*int32)(unsafe.Add(a, uint32(pb))) = pd + 8
	goto E
eD:
	oT = m.G2
	oU = m.G2
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	*(*int32)(unsafe.Add(a, uint32(oT))) = oV - 4
	oW = m.G2
	oX = *(*int32)(unsafe.Add(a, uint32(oW)))
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	d1 = oY
	goto eE
eF:
	m.StepsLeft = b - 1
	o0 = Fn1919(m, cu)
	a = m.M
	b = m.StepsLeft
	o1 = m.G1
	if o1 == 1 {
		gL = cu
		gM = 0
		goto F
	}
	d2 = o0
	goto eG
eH:
	m.StepsLeft = b - 1
	o3 = Fn1948(m, d0, d2)
	a = m.M
	b = m.StepsLeft
	gK = 1
	o4 = m.G1
	if o4 == gK {
		gL = d2
		gM = gK
		goto F
	}
	goto E
bT:
	*(*int32)(unsafe.Add(a, uint32(i)+116)) = i + 120
	m.G0 = i + 128
	m.StepsLeft = b
	return bx
bU:
	ph = *(*int32)(unsafe.Add(a, _consts[39]))
	d3 = ph
	goto bV
bW:
	m.StepsLeft = b - 1
	Fn2345(m, d3, 16821794, 0)
	a = m.M
	b = m.StepsLeft
	pj = m.G1
	if pj == 1 {
		l = d3
		n = cv
		o = cw
		p = cx
		q = cy
		r = cz
		s = cA
		t = cB
		u = c
		v = cC
		w = cD
		x = cE
		y = cF
		z = cG
		A = 28
		goto a
	}
	goto bX
bY:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5440(m *base.Module, l0 int32, l1 int32) int32 {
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
	fV = Fn5440(m, bh, e)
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
	f3 = Fn5440(m, bj, e)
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
	gd = Fn5456(m, aU, aT, Y)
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
	gn = Fn5456(m, ae, bs, Y)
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
	gz = Fn5440(m, at, by)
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
	gI = Fn5440(m, a1, o)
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
	gU = Fn5440(m, bG, o)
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
	gZ = Fn5440(m, bI, o)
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
	ha = Fn5440(m, a6, aC)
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
	hi = Fn5440(m, bL, bK)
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
func Fn5989(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn5885(m, H)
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
	iC = Fn1919(m, H)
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
	iF = Fn1926(m, cE)
	a = m.M
	b = m.StepsLeft
	eH = iF + 12
	iG = *(*int32)(unsafe.Add(a, uint32(eH)))
	eI = eH
	eJ = iG
	goto cw
cy:
	m.StepsLeft = b - 1
	Fn5875(m, H, bl, 0, cG)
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
	Fn2345(m, bu, 16936162, eQ)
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
	js = Fn2811(m, bv, eS, 32794, 1610612736, eS, 16)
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
	Fn2821(m)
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
	jx = Fn2944(m, aG)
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
	Fn2345(m, c4, 16929902, c5)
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
	km = *(*int32)(unsafe.Add(a, _consts[39]))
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
	fg = *(*int32)(unsafe.Add(a, uint32(bA<<2)+uint32(_consts[44])))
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
		aK = 18652948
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
	fk = 18654428
do:
	aK = fk
	goto d
dm:
	aK = 18652944
	goto d
dl:
	aK = 18652940
	goto d
dn:
	fk = 18652876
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
	Fn2345(m, bD, 16933544, W)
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
	Fn5885(m, I)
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
	kW = Fn1919(m, I)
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
	kZ = Fn1926(m, dt)
	a = m.M
	b = m.StepsLeft
	fH = kZ + 12
	k0 = *(*int32)(unsafe.Add(a, uint32(fH)))
	fI = fH
	fJ = k0
	goto dJ
dL:
	m.StepsLeft = b - 1
	Fn5875(m, I, bJ, 0, dv)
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
	lk = Fn1919(m, c)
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
	lW = Fn2802(m)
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
	Fn2803(m, dK, 16871853, N)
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
	l4 = Fn2944(m, b4)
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
	Fn2804(m)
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
	mx = Fn1919(m, c)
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
	mF = Fn2962(m, a1, ca, cb)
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
	mQ = Fn4313(m, av, 511)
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
	mV = Fn4254(m, af)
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
	Fn2345(m, ci, 16847398, 0)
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
	Fn2365(m, 16878200, 0)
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
	ni = Fn1919(m, c)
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
	ny = Fn4254(m, V)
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
	Fn2365(m, 16878200, 0)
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
	Fn2967(m, nM)
	a = m.M
	b = m.StepsLeft
F:
	m.G0 = W + 16
	m.StepsLeft = b
	return c
}
func Fn6002(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	iq = *(*int32)(unsafe.Add(a, _consts[45]))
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
	it = Fn6292(m, 16886056, 4)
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
	*(*int32)(unsafe.Add(a, _consts[45])) = c4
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
	iz = Fn4447(m, T, 5, 16845851, 3377)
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
	iD = Fn1953(m, q, bb)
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
	iJ = Fn1919(m, q)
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
	iS = Fn5894(m, bh, bi, bj)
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
	i1 = Fn1919(m, F)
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
	ja = Fn5894(m, bq, bp, br)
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
	jq = Fn5881(m, bu, bv, fE, E)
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
	ka = Fn5960(m, bG)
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
	Fn5964(m, bH)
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
	kl = Fn1633(m, bJ, bI, bK, 0, au, 7)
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
	Fn1638(m, bL)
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
	k0 = Fn5960(m, bW)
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
	Fn5964(m, bX)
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
	lb = Fn1633(m, bZ, bY, b0, 0, ax, 7)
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
	Fn1638(m, b1)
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
	lx = *(*int32)(unsafe.Add(a, _consts[42]))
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
	dC = 16874501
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
	lV = Fn5793(m, dB, dC, aT)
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
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 16882888
	mj = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = mj
	mk = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+78)) = uint16(mk)
	cf = c + 52
	goto bj
bk:
	m.StepsLeft = b - 1
	mm = Fn5883(m, cf)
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
	mq = Fn5867(m, 18654384, ch, cg)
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
	mu = Fn6978(m, ab, J, gD, ci)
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
	mQ = Fn5789(m, cl, dJ, dK, gI)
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
	np = Fn7002(m, cp, dN, dO, dP, gN)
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
	nE = Fn6978(m, aU, J, gQ, cr)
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
	nJ = Fn5994(m, q, r)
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
	n5 = Fn7002(m, cv, dS, dT, dU, gW)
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
	ol = Fn5911(m, cx, q)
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
	oJ = Fn7087(m, y, 3377)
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
	oN = Fn1474(m, y, af)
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
	oT = Fn5993(m, aA, y)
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
	o0 = Fn8008(m, d3, d4, d2)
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
	pA = Fn7087(m, z, 3377)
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
	pE = Fn1474(m, z, ag)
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
	pK = Fn5993(m, aB, z)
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
	pR = Fn8008(m, eh, ei, eg)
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
	qm = Fn7002(m, cQ, er, es, et, hz)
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
	qF = Fn4447(m, ai, 5, 16845851, 3377)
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
	q6 = Fn7087(m, A, 3377)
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
	ra = Fn1474(m, A, aj)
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
	rg = Fn5993(m, aC, A)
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
	rn = Fn8008(m, eF, eG, eE)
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
func Fn6640(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	fU = *(*int32)(unsafe.Add(a, _consts[46]))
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
	jJ = Fn5960(m, bA)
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
	Fn5964(m, bB)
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
	jU = Fn1633(m, bD, bC, bE, 0, an, 7)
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
	Fn1638(m, bF)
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
	kf = Fn4451(m, V)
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
	kk = Fn6665(m, ab)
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
	kN = Fn5960(m, bT)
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
	Fn5964(m, bU)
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
	kY = Fn1633(m, bW, bV, bX, 0, ar, 7)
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
	Fn1638(m, bY)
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
	lk = Fn4254(m, W)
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
	Fn6680(m, w)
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
	lQ = Fn5960(m, cd)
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
	Fn5964(m, ce)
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
	l4 = Fn1633(m, cg, cf, ch, 0, aw, 7)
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
	Fn1638(m, ci)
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
	mq = Fn4254(m, Q)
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
	mT = Fn5960(m, cx)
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
	Fn5964(m, cy)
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
	m4 = Fn1633(m, cA, cz, cB, 0, aA, 7)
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
	Fn1638(m, cC)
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
	nq = Fn4254(m, R)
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
	nV = Fn5960(m, cR)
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
	Fn5964(m, cS)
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
	n6 = Fn1633(m, cU, cT, cV, 0, aE, 7)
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
	Fn1638(m, cW)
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
	os = Fn4254(m, S)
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
	oV = Fn5960(m, dc)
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
	Fn5964(m, dd)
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
	o6 = Fn1633(m, df, de, dg, 0, aH, 7)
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
	Fn1638(m, dh)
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
	pq = Fn6579(m, I)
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
		pJ = *(*int32)(unsafe.Add(a, _consts[47]))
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
	pL = Fn1604(m, do, 2, hV)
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
	p4 = Fn1665(m, O, 2000000001)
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
	p9 = Fn6978(m, aK, 42, h3, L)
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
	qy = Fn1856(m, J, Z)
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
	qF = Fn7065(m, J, 3729, e7, dz)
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
	qJ = Fn4445(m, J, 15, 16837676, 16821339)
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
	qM = Fn5233(m, e9, aj)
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
	q6 = Fn6666(m, ak, dF)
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
	Fn6675(m, w)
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
	Fn6954(m, bn, io, 8)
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
	Fn2345(m, dU, 16865341, 0)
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
	Fn2345(m, dV, 16865341, 0)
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
	Fn2345(m, dW, 16865341, 0)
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
	Fn2345(m, fI, 16865341, 0)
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
func Fn6663(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
		eM = *(*int32)(unsafe.Add(a, _consts[48]))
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
	eP = Fn6292(m, 16785844, 3)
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
	*(*int32)(unsafe.Add(a, _consts[48])) = bN
	goto cB
P:
	if Y&1 != 0 {
		goto cC
	}
	m.StepsLeft = b - 1
	eT = Fn6298(m, Y)
	a = m.M
	b = m.StepsLeft
	bO = eT
cD:
	c0 = base.B2i32(bO != c)
	if c0 == 0 {
		goto cE
	}
	eW = *(*int32)(unsafe.Add(a, _consts[49]))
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
	eZ = Fn6292(m, 16872087, 3)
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
	*(*int32)(unsafe.Add(a, _consts[49])) = bQ
	goto cI
V:
	if aa&1 != 0 {
		goto cJ
	}
	m.StepsLeft = b - 1
	e3 = Fn6298(m, aa)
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
	e8 = Fn6570(m, c)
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
	fc = *(*int32)(unsafe.Add(a, _consts[50]))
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
		ab = 18652948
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
	c5 = 18654428
cU:
	ab = c5
	goto f
cS:
	ab = 18652944
	goto f
cR:
	ab = 18652940
	goto f
cT:
	c5 = 18652876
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
	fw = Fn6990(m, aZ, bV, bW, bX, bY, c8)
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
	Fn6675(m, d)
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
	Fn6680(m, d)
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
	Fn5918(m, o)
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
	if a2 == 18008752 {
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
	Fn2371(m, an, 18008752)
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
	Fn2372(m, C, 16859712)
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
	gq = *(*int32)(unsafe.Add(a, _consts[39]))
	m.StepsLeft = b - 1
	gr = Fn4410(m, C)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(al))) = gr
	b4 = gq
	goto dp
dq:
	m.StepsLeft = b - 1
	Fn2345(m, b4, 16959002, al)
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
	Fn6641(m, a4, d)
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
	Fn2819(m, o, K)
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
	Fn6674(m, a9, dv)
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
	Fn2819(m, o, as)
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
	Fn2819(m, o, at)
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
	Fn2819(m, o, au)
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
	Fn2819(m, o, av)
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
	ha = Fn6569(m, n, o)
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
	he = Fn6570(m, n)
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
	hh = *(*int32)(unsafe.Add(a, _consts[50]))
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
	hC = Fn6990(m, bg, cn, co, cp, cq, dF)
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
	hR = Fn6569(m, N, o)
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
	Fn2345(m, ct, 16959324, cu)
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
	it = Fn6572(m, bp)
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
	Fn6641(m, bs, v)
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
	Fn2819(m, o, O)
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
	Fn6674(m, v, dW)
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
	Fn2819(m, o, aA)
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
	Fn2819(m, o, aB)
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
	Fn2819(m, o, aC)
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
	Fn2819(m, o, aD)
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
	Fn6672(m, E, A, -1)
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
	Fn6641(m, bA, E)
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
	Fn2819(m, o, P)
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
	jw = Fn6579(m, bB)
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
	Fn5918(m, B)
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
	jE = Fn6567(m, B)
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
	Fn2819(m, B, F)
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
	Fn2455(m, B)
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
	Fn6642(m, q, bE)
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
	Fn2819(m, o, Q)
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
	j8 = Fn6586(m, o)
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
	Fn2455(m, o)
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
func Fn6876(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	eb = *(*int32)(unsafe.Add(a, _consts[26]))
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
	hW = *(*int32)(unsafe.Add(a, _consts[26]))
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
	Fn5918(m, c)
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
	h8 = *(*int32)(unsafe.Add(a, _consts[26]))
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
	ek = *(*int32)(unsafe.Add(a, _consts[51]))
	el = *(*int32)(unsafe.Add(a, _consts[26]))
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
	et = *(*int32)(unsafe.Add(a, _consts[26]))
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
	Fn7437(m, cw, bi, bf)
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
	i6 = *(*int32)(unsafe.Add(a, _consts[52]))
	bk = i6
	bl = eH
	goto cm
cn:
	if bk == 0 {
		goto ct
	}
	i8 = *(*int32)(unsafe.Add(a, _consts[53]))
	if i8 == 0 {
		cy = bk
		goto q
	}
	eI = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = eI
	bm = eI
	goto co
ct:
	cy = 18637072
	goto q
cp:
	m.StepsLeft = b - 1
	ja = Fn7216(m, bm)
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
	jr = Fn1743(m, c, N)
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
	jN = Fn2944(m, 16)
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
	jS = Fn2827(m, cF, bp)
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
	kq = *(*int32)(unsafe.Add(a, _consts[52]))
	bq = kq
	br = fa
	goto dn
do:
	if bq == 0 {
		goto du
	}
	ks = *(*int32)(unsafe.Add(a, _consts[53]))
	if ks == 0 {
		cI = bq
		goto y
	}
	fb = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = fb
	bs = fb
	goto dp
du:
	cI = 18637072
	goto y
dq:
	m.StepsLeft = b - 1
	ku = Fn7216(m, bs)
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
	kL = Fn1743(m, c, O)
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
	kP = Fn2827(m, fi, 16)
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
	Fn6329(m, cM, cO, cN)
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
	Fn2819(m, c, w)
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
	lQ = Fn7396(m, bx)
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
	lV = Fn4020(m, lU)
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
	Fn2819(m, c, H)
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
	my = *(*int32)(unsafe.Add(a, _consts[51]))
	mz = *(*int32)(unsafe.Add(a, _consts[26]))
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
	Fn7436(m, bC)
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
	mF = Fn6327(m, fK, an, af+12)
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
	mH = 18655952
	tY = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, _consts[54])) = tY + 1
	m.StepsLeft = b - 1
	mI = Fn6330(m, bD, an)
	a = m.M
	b = m.StepsLeft
	goto c
em:
	m.StepsLeft = b - 1
	Fn5859(m, aG, 4024)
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
	mM = 18655952
	tZ = *(*int64)(unsafe.Add(a, _consts[54]))
	t0 = int64(*(*uint32)(unsafe.Add(a, uint32(aG+12))))
	*(*int64)(unsafe.Add(a, _consts[54])) = tZ + t0
	mN = *(*int32)(unsafe.Add(a, uint32(aF+736)))
	if mN == an {
		goto c
	}
	m.StepsLeft = b - 1
	mO = Fn6330(m, bD, an)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5850(m, aG)
	a = m.M
	b = m.StepsLeft
	goto c
ep:
	mQ = *(*int32)(unsafe.Add(a, _consts[26]))
	if mQ == 0 {
		goto eq
	}
er:
	m.G0 = af + 16
	goto E
eq:
	m.StepsLeft = b - 1
	Fn7439(m, af+8)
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
	nt = Fn7396(m, bK)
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
	ny = Fn4020(m, nx)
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
	Fn6877(m, bM, 0, bN)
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
	nO = *(*int32)(unsafe.Add(a, _consts[26]))
	if nO == 0 {
		goto eQ
	}
eR:
	bP = o - -64
	goto aY
eQ:
	bO = *(*int32)(unsafe.Add(a, _consts[51]))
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
	Fn6878(m, bP)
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
	nW = *(*int32)(unsafe.Add(a, _consts[35]))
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
	n0 = Fn6777(m, w, bQ)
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
	n3 = *(*int32)(unsafe.Add(a, _consts[35]))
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
	Fn6879(m, w, aM)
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
	oj = Fn6777(m, aq, bT)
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
	oo = Fn6783(m, aq, bV, 3956)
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
	oR = Fn4410(m, aQ)
	a = m.M
	b = m.StepsLeft
	dl = oR
	goto ff
fg:
	m.StepsLeft = b - 1
	oT = Fn5911(m, dl, aQ)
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
	o7 = Fn5919(m, P, 16917665, 2)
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
	pu = Fn4447(m, I, 5, 16845851, 3377)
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
	py = Fn5987(m, do, bZ)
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
	pM = Fn5880(m, P)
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
	Fn6879(m, w, aS)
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
	qx = Fn4410(m, aW)
	a = m.M
	b = m.StepsLeft
	dz = qx
	goto f1
f2:
	m.StepsLeft = b - 1
	qz = Fn5911(m, dz, aW)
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
	qN = Fn5919(m, R, 16917665, 2)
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
	ra = Fn4447(m, J, 5, 16845851, 3377)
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
	re = Fn5987(m, dC, dG)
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
	rs = Fn5880(m, R)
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
	sl = *(*int32)(unsafe.Add(a, _consts[52]))
	b9 = sl
	ca = ha
	goto gX
gY:
	if b9 == 0 {
		goto g4
	}
	sn = *(*int32)(unsafe.Add(a, _consts[53]))
	if sn == 0 {
		dM = b9
		goto Z
	}
	hb = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ca)+12)) = hb
	cb = hb
	goto gZ
g4:
	dM = 18637072
	goto Z
g0:
	m.StepsLeft = b - 1
	sp = Fn7216(m, cb)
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
	sJ = Fn5818(m, aZ, cd, a0)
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
	Fn2819(m, E, as)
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
	s7 = *(*int32)(unsafe.Add(a, _consts[39]))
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
	to = Fn6028(m, co)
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
	Fn2345(m, a2, 16958075, o)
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
	Fn2455(m, av)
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
	tK = *(*int32)(unsafe.Add(a, _consts[55]))
	d4 = tK
	goto bY
bZ:
	m.StepsLeft = b - 1
	Fn2345(m, d4, 16811313, 0)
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
func Fn7019(m *base.Module, l0 int32, l1 int32) {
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
	eE = *(*int32)(unsafe.Add(a, _consts[26]))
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
	jr = Fn2800(m, cQ)
	a = m.M
	b = m.StepsLeft
	bm = jr
cY:
	bn = 0
	jt = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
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
	jq = *(*int32)(unsafe.Add(a, _consts[28]))
	if jq == 0 {
		goto cZ
	}
	goto cX
av:
	if cR != 0 {
		goto k
	}
	jC = *(*int32)(unsafe.Add(a, _consts[26]))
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
	eM = *(*int32)(unsafe.Add(a, _consts[51]))
	eN = *(*int32)(unsafe.Add(a, _consts[26]))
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
	eV = *(*int32)(unsafe.Add(a, _consts[26]))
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
	Fn7437(m, cU, bv, bs)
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
	kg = *(*int32)(unsafe.Add(a, _consts[26]))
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
	kC = *(*int32)(unsafe.Add(a, _consts[52]))
	bz = kC
	bA = e8
	goto dh
di:
	if bz == 0 {
		goto do
	}
	kE = *(*int32)(unsafe.Add(a, _consts[53]))
	if kE == 0 {
		cX = bz
		goto F
	}
	e9 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = e9
	bB = e9
	goto dj
do:
	cX = 18637072
	goto F
dk:
	m.StepsLeft = b - 1
	kG = Fn7216(m, bB)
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
	kW = Fn1743(m, d, F)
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
	k0 = Fn6340(m, bD, r, al+8)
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
	k3 = *(*int32)(unsafe.Add(a, _consts[51]))
	fj = k3 + 652
	m.StepsLeft = b - 1
	k4 = Fn6327(m, fj, r, al+12)
	a = m.M
	b = m.StepsLeft
	if k4 == 0 {
		goto J
	}
	m.StepsLeft = b - 1
	k5 = Fn6330(m, fj, r)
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
	Fn2967(m, aI)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ld = Fn6346(m, bD, r)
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
	lf = Fn6340(m, bG, r, am+8)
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
	li = *(*int32)(unsafe.Add(a, _consts[51]))
	fr = li + 652
	m.StepsLeft = b - 1
	lj = Fn6327(m, fr, r, am+12)
	a = m.M
	b = m.StepsLeft
	if lj == 0 {
		goto L
	}
	m.StepsLeft = b - 1
	lk = Fn6330(m, fr, r)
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
	Fn2967(m, aJ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ls = Fn6346(m, bG, r)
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
	lM = *(*int32)(unsafe.Add(a, _consts[52]))
	bK = lM
	bL = fE
	goto dK
dL:
	if bK == 0 {
		goto dR
	}
	lO = *(*int32)(unsafe.Add(a, _consts[53]))
	if lO == 0 {
		c8 = bK
		goto M
	}
	fF = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bL)+12)) = fF
	bM = fF
	goto dM
dR:
	c8 = 18637072
	goto M
dN:
	m.StepsLeft = b - 1
	lQ = Fn7216(m, bM)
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
	l8 = Fn1743(m, d, G)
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
	mv = *(*int32)(unsafe.Add(a, _consts[52]))
	bP = mv
	bQ = fT
	goto dX
dY:
	if bP == 0 {
		goto d4
	}
	mx = *(*int32)(unsafe.Add(a, _consts[53]))
	if mx == 0 {
		dg = bP
		goto P
	}
	fU = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bQ)+12)) = fU
	bR = fU
	goto dZ
d4:
	dg = 18637072
	goto P
d0:
	m.StepsLeft = b - 1
	mz = Fn7216(m, bR)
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
	mP = Fn1743(m, d, H)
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
	nc = Fn6340(m, ao, an, bU+12)
	a = m.M
	b = m.StepsLeft
	if nc == 0 {
		goto c
	}
	nd = *(*int32)(unsafe.Add(a, _consts[26]))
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
	ng = Fn6351(m, ao)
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
	nj = Fn6346(m, R, an)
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
	Fn2819(m, dl, R)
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
	no = Fn6346(m, gc, gb)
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
	nX = Fn6340(m, aq, ap, bX+12)
	a = m.M
	b = m.StepsLeft
	if nX == 0 {
		goto d
	}
	nY = *(*int32)(unsafe.Add(a, _consts[26]))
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
	n1 = Fn6351(m, aq)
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
	n4 = Fn6346(m, S, ap)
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
	Fn2819(m, dq, S)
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
	n9 = Fn6346(m, gr, gq)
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
	oo = Fn7022(m, d, r, bY, 0)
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
	oN = *(*int32)(unsafe.Add(a, _consts[52]))
	b1 = oN
	b2 = gA
	goto eO
eP:
	if b1 == 0 {
		goto eV
	}
	oP = *(*int32)(unsafe.Add(a, _consts[53]))
	if oP == 0 {
		dw = b1
		goto W
	}
	gB = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b2)+12)) = gB
	b3 = gB
	goto eQ
eV:
	dw = 18637072
	goto W
eR:
	m.StepsLeft = b - 1
	oR = Fn7216(m, b3)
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
	o7 = Fn1743(m, ac, I)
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
	pg = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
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
	pF = *(*int32)(unsafe.Add(a, _consts[52]))
	ca = pF
	cb = g9
	goto ff
fg:
	if ca == 0 {
		goto fm
	}
	pH = *(*int32)(unsafe.Add(a, _consts[53]))
	if pH == 0 {
		dL = ca
		goto Z
	}
	ha = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(cb)+12)) = ha
	cc = ha
	goto fh
fm:
	dL = 18637072
	goto Z
fi:
	m.StepsLeft = b - 1
	pJ = Fn7216(m, cc)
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
	p4 = Fn5818(m, aV, cf, aW)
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
	qc = Fn7023(m, s, hq)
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
	Fn1744(m, B, 4027, cl)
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
	qk = Fn7023(m, s, hs)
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
	Fn1744(m, t, 4027, cm)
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
	Fn1744(m, t, 4028, aY)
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
	qA = Fn7023(m, s, hD)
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
	Fn1744(m, ai, 4027, a0)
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
	a9 = *(*int32)(unsafe.Add(a, _consts[51]))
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
	qS = *(*int32)(unsafe.Add(a, _consts[51]))
	cu = qS + 668
	cv = c + 32
	cw = ct
	goto cr
cs:
	m.StepsLeft = b - 1
	qU = Fn5831(m, cu, W, 4008, cv)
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
	rk = *(*int32)(unsafe.Add(a, _consts[52]))
	cz = rk
	cA = ie
	goto fM
fN:
	if cz == 0 {
		goto fT
	}
	rm = *(*int32)(unsafe.Add(a, _consts[53]))
	if rm == 0 {
		ek = cz
		goto ag
	}
	ig = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(cA)+12)) = ig
	cB = ig
	goto fO
fT:
	ek = 18637072
	goto ag
fP:
	m.StepsLeft = b - 1
	ro = Fn7216(m, cB)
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
	rE = Fn1743(m, v, X)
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
	r1 = *(*int32)(unsafe.Add(a, _consts[52]))
	cE = r1
	cF = ir
	goto fZ
f0:
	if cE == 0 {
		goto f6
	}
	r3 = *(*int32)(unsafe.Add(a, _consts[53]))
	if r3 == 0 {
		eq = cE
		goto ai
	}
	is = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(cF)+12)) = is
	cG = is
	goto f1
f6:
	eq = 18637072
	goto ai
f2:
	m.StepsLeft = b - 1
	r5 = Fn7216(m, cG)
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
	sm = Fn1743(m, v, aj)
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
	sJ = Fn6340(m, aB, aA, cJ+12)
	a = m.M
	b = m.StepsLeft
	if sJ == 0 {
		goto e
	}
	sK = *(*int32)(unsafe.Add(a, _consts[26]))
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
	sN = Fn6351(m, aB)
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
	sQ = Fn6346(m, Y, aA)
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
	Fn2819(m, er, Y)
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
	sV = Fn6346(m, iH, iG)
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
	tu = Fn6340(m, aD, aC, cM+12)
	a = m.M
	b = m.StepsLeft
	if tu == 0 {
		goto f
	}
	tv = *(*int32)(unsafe.Add(a, _consts[26]))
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
	ty = Fn6351(m, aD)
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
	tB = Fn6346(m, Z, aC)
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
	Fn2819(m, ew, Z)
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
	tG = Fn6346(m, iU, iT)
	a = m.M
	b = m.StepsLeft
	goto f
gF:
	m.G0 = cM + 16
	goto an
cR:
	iY = *(*int32)(unsafe.Add(a, _consts[51]))
	tT = int32(*(*uint8)(unsafe.Add(a, uint32(iY)+uint32(_consts[57]))))
	if tT == 1 {
		goto gM
	}
gN:
	tU = *(*int32)(unsafe.Add(a, _consts[26]))
	if tU != 0 {
		goto k
	}
	cN = *(*int32)(unsafe.Add(a, _consts[51]))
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
func Fn7593(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	gM = Fn2944(m, i)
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
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(gQ*ex)+uint32(_consts[58]))))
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
	Fn7543(m, d, a6, X)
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
	Fn7549(m, d, 58)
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
	Fn7548(m, d, ax, 0)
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
	Fn7543(m, d, 16956812, 2)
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
	Fn7543(m, d, W, V)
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
	hB = Fn7594(m, g, eR, e)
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
	Fn7549(m, d, 10)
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
	Fn7595(m, g, d, F, eT, e, 0)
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
	Fn2967(m, e)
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
	Fn7543(m, d, bb, aa)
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
	Fn7549(m, d, 58)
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
	Fn7548(m, d, ay, 0)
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
	Fn7543(m, d, 16956812, 2)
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
	Fn7543(m, d, Z, Y)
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
	id = Fn7594(m, g, e7, e)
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
	Fn7549(m, d, 10)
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
	Fn7595(m, g, d, F, e9, e, 0)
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
	Fn2967(m, e)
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
	c1 = 16966850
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
	Fn7543(m, d, b1, b2)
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
	Fn2967(m, e)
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
	Fn7543(m, d, cc, cd)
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
	Fn2967(m, e)
	a = m.M
	b = m.StepsLeft
	bi = 4
	bj = c
	goto b
aM:
	ft = 16966871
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
	Fn7543(m, d, bf, be)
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
	Fn7549(m, d, 58)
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
	Fn7548(m, d, aE, 0)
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
	Fn7543(m, d, 16956812, 2)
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
	Fn7543(m, d, af, ag)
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
	iT = Fn7594(m, L, O, e)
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
	Fn7543(m, d, bg, S)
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
	Fn7549(m, d, 58)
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
	Fn7548(m, d, aV, 0)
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
	Fn7543(m, d, 16956812, 2)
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
	Fn7543(m, d, av, am)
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
	Fn7549(m, d, 10)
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
	Fn7543(m, d, bh, ap)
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
	Fn7549(m, d, 58)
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
	Fn7548(m, d, aF, 0)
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
	Fn7543(m, d, 16956812, 2)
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
	Fn7543(m, d, aq, as)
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
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = 16795695
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = 16886149
	*(*int32)(unsafe.Add(a, uint32(aW))) = 16922127
	dM = aW
	goto cR
cS:
	m.StepsLeft = b - 1
	jT = Fn8169(m, 18622928, 16974679, dM)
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
	ko = *(*int32)(unsafe.Add(a, _consts[38]))
	d6 = ko
	goto c2
c3:
	fS = 1
	m.StepsLeft = b - 1
	kq = Fn8174(m, 16965872, 33, fS, d6)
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
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = 16795695
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = 16886149
	*(*int32)(unsafe.Add(a, uint32(aX))) = 16940315
	d7 = aX
	goto dd
de:
	m.StepsLeft = b - 1
	kX = Fn8169(m, 18622928, 16974679, d7)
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
	Fn7595(m, d8, d9, ea, ed, cy, gb)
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
	Fn2967(m, eg)
	a = m.M
	b = m.StepsLeft
	gc = 0
	goto bT
bU:
	m.G0 = bj + 32
	m.StepsLeft = b
	return bi
}
