package p66

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p56"
	"unsafe"
)

func Fn537(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, lt, lu, lv, lw, lx, E, ly, lz, lA, lB, lC, lD, lE, lF, lG int32
	var lH, lI, lJ, V, ac, L, d, hj, eB, eC, F, G, hk, av, aw, lK int32
	var lL, lM, lN, lO, lP, lQ, g, lR, hl, hm, hn, eD, c, lS, ho, lT int32
	var lU, eE, lV, eF, lW, hp, lX, ad, h, eG, lY, lZ, hq, hr, hs, ht int32
	var l4, hu, eH, hv, l5, l6, l7, co, a5, aA, l8, hw, l9, ma, mb, mc int32
	var md, eI, me, mf, mg, cp, cq, hx, mh, mi, mj, mk, ml, mm, mn, hy int32
	var mo, mp, hz, a6, mq, hA, mr, ms, eJ, mt, mu, mv, mw, hB, mx, my int32
	var hC, eK, mz, mA, mB, mC, mD, mE, eL, mF, mG, mH, hD, hE, mI, ax int32
	var mJ, cr, mK, mL, hF, eM, hG, mM, mN, mO, cs, ct, mP, eN, mQ, mR int32
	var mS, mT, mU, a7, mV, mW, mX, mY, mZ, N, a8, ae, hH, aB, m0, m1 int32
	var m2, m3, m4, m5, m6, a9, m7, ba, m8, m9, eO, eP, na, hI, nb, nc int32
	var aC, nd, hJ, ne, af, bb, nf, ng, nh, hK, ni, nj, hL, nk, eQ, nl int32
	var nm, cu, nn, no, np, hM, hN, nq, bc, cv, cw, nr, ns, nt, cx, cy int32
	var cz, cA, nu, nv, nw, nx, ny, nz, bd, nA, nB, nC, cB, nD, hO, nE int32
	var eR, eS, nF, eT, nG, nH, nI, nJ, nK, eU, nL, nM, nN, cC, hP, hQ int32
	var nO, nP, nQ, nR, nS, nT, nU, cD, nV, nW, eV, ag, cE, nX, hR, nY int32
	var nZ, aD, n0, n1, cF, n2, n3, cG, cH, n4, hS, n5, n6, be, aE, n7 int32
	var n8, cI, n9, oa, ob, eW, eX, oc, eY, eZ, e0, e1, od, oe, of, og int32
	var oh, oi, e2, oj, ok, ol, hT, om, e3, on, oo, cJ, cK, op, oq, or int32
	var ay, cL, ah, e4, os, H, i, j, ot, hU, hV, e5, hW, hX, ou, hY int32
	var e6, hZ, ov, ow, ox, cM, bf, aF, e7, oy, h0, oz, oA, oB, oC, oD int32
	var e8, oE, oF, oG, cN, cO, h1, oH, oI, oJ, oK, oL, oM, oN, h2, oO int32
	var oP, h3, bg, oQ, h4, oR, oS, e9, oT, oU, oV, oW, h5, oX, oY, h6 int32
	var fa, oZ, o0, o1, o2, o3, o4, fb, o5, o6, o7, h7, o8, az, o9, cP int32
	var pa, pb, h8, fc, h9, pc, pd, pe, cQ, cR, pf, fd, pg, ph, pi, pj int32
	var pk, bh, pl, pm, pn, po, pp, O, bi, ai, ia, aG, pq, pr, ps, pt int32
	var pu, pv, pw, bj, px, bk, py, pz, fe, ff, pA, ib, pB, pC, aH, pD int32
	var ic, pE, aj, bl, pF, pG, pH, id, pI, pJ, ie, pK, fg, pL, pM, cS int32
	var pN, pO, pP, ig, ih, pQ, bm, cT, cU, pR, pS, pT, cV, cW, cX, cY int32
	var pU, pV, pW, pX, pY, pZ, bn, p0, p1, p2, cZ, p3, ii, p4, fh, c0 int32
	var p5, fi, p6, p7, p8, p9, qa, fj, qb, qc, qd, c1, ij, ik, qe, qf int32
	var qg, qh, qi, qj, qk, c2, ql, qm, fk, ak, c3, qn, il, qo, qp, aI int32
	var qq, qr, c4, qs, qt, c5, c6, qu, im, qv, qw, bo, aJ, qx, qy, c7 int32
	var qz, qA, qB, fl, fm, qC, fn, fo, fp, fq, qD, qE, qF, qG, qH, qI int32
	var fr, qJ, qK, qL, in, qM, fs, qN, qO, c8, qP, qQ, qR, f, e, l int32
	var io, qS, c9, qT, ip, ft, iq, da, ir, qU, fu, qV, qW, is, it, aK int32
	var C, k, qX, J, W, iu, iv, db, iw, bp, fv, dc, qY, ix, qZ, iy int32
	var q0, iz, q1, dd, fw, iA, iB, fx, fy, q2, iC, iD, iE, fz, de, iF int32
	var iG, iH, iI, iJ, iK, iL, iM, iN, iO, bq, fA, fB, fC, aL, iP, iQ int32
	var iR, iS, df, fD, iT, iU, dg, dh, fE, fF, br, di, iV, iW, iX, iY int32
	var fG, fH, fI, q3, q4, fJ, fK, q5, fL, fM, bs, iZ, bt, fN, i0, fO int32
	var fP, dj, q6, i1, dk, i2, dl, i3, q7, i4, fQ, fR, i5, i6, fS, i7 int32
	var q8, i8, fT, fU, fV, fW, fX, q9, i9, fY, fZ, aM, aN, aO, ra, ja int32
	var rb, rc, aP, rd, re, dm, rf, rg, rh, dn, ri, rj, do, rk, bu, rl int32
	var rm, rn, ro, rp, dp, rq, rr, rs, rt, n, jb, jc, jd, ru, rv, rw int32
	var rx, ry, rz, rA, je, rB, jf, bv, f0, rC, jg, rD, jh, ji, dq, f1 int32
	var rE, dr, f2, rF, jj, jk, ds, f3, rG, dt, du, rH, jl, rI, rJ, jm int32
	var rK, rL, jn, jo, rM, jp, jq, rN, rO, rP, rQ, rR, rS, rT, dv, rU int32
	var rV, rW, rX, rY, rZ, r0, f4, f5, r1, bw, r2, r3, r4, r5, r6, dw int32
	var r7, r8, r9, sa, o, jr, js, jt, sb, sc, sd, se, sf, sg, sh, ju int32
	var si, jv, bx, f6, sj, jw, sk, jx, jy, dx, f7, sl, dy, f8, sm, jz int32
	var jA, dz, f9, sn, dA, dB, so, jB, sp, sq, jC, sr, ss, jD, jE, st int32
	var jF, jG, su, sv, sw, sx, sy, sz, sA, dC, sB, sC, sD, sE, sF, by int32
	var bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, sG, sH, sI, jH int32
	var ga, jI, jJ, jK, jL, jM, jN, jO, jP, gb, jQ, jR, sJ, sK, gc, gd int32
	var ge, gf, jS, jT, jU, jV, jW, jX, gg, jY, jZ, sL, j0, sM, sN, sO int32
	var sP, sQ, bL, sR, sS, sT, sU, sV, gh, gi, gj, j1, dD, sW, sX, sY int32
	var sZ, s0, s1, s2, P, s3, s4, aQ, s5, j2, gk, j3, s6, s7, s8, dE int32
	var bM, aR, al, s9, j4, j5, ta, tb, tc, td, te, gl, tf, tg, th, dF int32
	var dG, j6, ti, tj, tk, tl, tm, tn, to, j7, tp, tq, j8, bN, tr, j9 int32
	var ts, tt, gm, tu, tv, tw, tx, ka, ty, tz, kb, gn, tA, tB, tC, tD int32
	var tE, tF, gp, tG, tH, tI, kc, tJ, D, tK, dH, tL, tM, kd, gq, ke int32
	var tN, tO, tP, dI, bO, tQ, gr, tR, tS, tT, tU, tV, bP, tW, tX, tY int32
	var tZ, t0, Q, bQ, am, kf, aS, t1, t2, t3, t4, t5, t6, t7, bR, t8 int32
	var bS, t9, ua, gs, gt, ub, kg, uc, ud, aT, ue, kh, uf, an, bT, ug int32
	var uh, ui, ki, uj, uk, kj, ul, gu, um, un, dJ, uo, up, uq, kk, kl int32
	var ur, bU, dK, dL, us, ut, uu, dM, dN, dO, dP, uv, uw, ux, uy, uz int32
	var uA, bV, uB, uC, uD, dQ, km, uE, gv, uF, kn, dR, uG, ko, gw, gx int32
	var uH, uI, uJ, uK, uL, uM, uN, uO, dS, uP, uQ, uR, uS, uT, uU, uV int32
	var uW, kp, kq, uX, uY, kr, uZ, u0, u1, u2, u3, u4, ks, u5, u6, u7 int32
	var u8, u9, kt, va, ku, gy, gz, bW, vb, vc, kv, gA, kw, vd, ve, vf int32
	var dT, bX, vg, kx, vh, vi, vj, vk, vl, gB, vm, vn, vo, dU, dV, ky int32
	var vp, vq, vr, vs, vt, vu, vv, kz, vw, vx, kA, bY, vy, kB, vz, vA int32
	var gC, vB, vC, vD, vE, kC, vF, vG, kD, gD, vH, vI, vJ, vK, vL, vM int32
	var gE, vN, vO, vP, kE, vQ, aU, vR, dW, vS, vT, kF, gF, kG, vU, vV int32
	var vW, dX, bZ, vX, gG, vY, vZ, v0, v1, v2, b0, v3, v4, v5, v6, v7 int32
	var R, b1, ao, kH, aV, v8, v9, wa, wb, wc, wd, we, b2, wf, b3, wg int32
	var wh, gH, gI, wi, kI, wj, wk, aW, wl, kJ, wm, ap, b4, wn, wo, wp int32
	var kK, wq, wr, kL, ws, gJ, wt, wu, dY, wv, ww, wx, kM, kN, wy, b5 int32
	var dZ, d0, wz, wA, wB, d1, d2, d3, d4, wC, wD, wE, wF, wG, wH, b6 int32
	var wI, wJ, wK, d5, wL, gK, wM, gL, gM, wN, gN, wO, wP, wQ, wR, wS int32
	var gO, wT, wU, wV, d6, kO, kP, wW, wX, wY, wZ, w0, w1, w2, d7, w3 int32
	var w4, gP, aq, d8, w5, kQ, w6, w7, aX, w8, w9, d9, xa, xb, ea, eb int32
	var xc, kR, xd, xe, b7, aY, xf, xg, ec, xh, xi, xj, gQ, gR, xk, gS int32
	var gT, gU, gV, xl, xm, xn, xo, xp, xq, gW, xr, xs, xt, kS, xu, kT int32
	var kU, kV, b8, xv, xw, xx, kW, gX, kX, xy, xz, xA, ed, ee, xB, gY int32
	var xC, xD, xE, xF, xG, b9, xH, xI, xJ, xK, xL, S, ca, ar, kY, aZ int32
	var xM, xN, xO, xP, xQ, xR, xS, cb, xT, cc, xU, xV, gZ, g0, xW, kZ int32
	var xX, xY, a0, xZ, k0, x0, as, cd, x1, x2, x3, k1, x4, x5, k2, x6 int32
	var g1, x7, x8, ef, x9, ya, yb, k3, k4, yc, ce, eg, eh, yd, ye, yf int32
	var ei, ej, ek, el, yg, yh, yi, yj, yk, yl, cf, ym, yn, yo, em, yp int32
	var k5, yq, yr, k6, g2, k7, ys, yt, yu, en, eo, yv, g3, yw, yx, yy int32
	var yz, yA, cg, yB, yC, yD, yE, yF, T, ch, at, k8, a1, yG, yH, yI int32
	var yJ, yK, yL, yM, ci, yN, cj, yO, yP, g4, g5, yQ, k9, yR, yS, a2 int32
	var yT, la, yU, au, ck, yV, yW, yX, lb, yY, yZ, lc, y0, g6, y1, y2 int32
	var ep, y3, y4, y5, ld, le, y6, cl, eq, er, y7, y8, y9, es, et, eu int32
	var ev, za, zb, zc, zd, ze, zf, cm, zg, zh, zi, ew, zj, lf, zk, g7 int32
	var g8, zl, g9, zm, zn, zo, zp, zq, a3, zr, zs, zt, zu, zv, zw, ha int32
	var hb, hc, hd, lg, lh, zx, zy, zz, zA, zB, zC, zD, li, zE, zF, he int32
	var lj, hf, hg, zG, lk, zH, zI, zJ, zK, zL, zM, zN, zO, zP, a4, zQ int32
	var zR, zS, zT, zU, X, Y, Z, aa, ab, zV, zW, zX, zY, zZ, z0, cn int32
	var z1, z2, z3, z4, K, z5, p, q, r, s, t, u, v, w, x, y int32
	var z, A, B, z6, z7, z8, z9, Aa, Ab, I, Ac, Ad, Ae int32
	var ex, ll, Af, lm, ln, hh, lo, Ag, lp, ey, lq, lr, hi, Ah, ez, ls int64
	var eA int64
	_, _, _, _, _, _, _ = ng, pG, uh, wo, x2, yW, zH
	U = 0
	lt = m.G1
	if lt == 2 {
		goto ad
	}
	V = l0
	ac = l1
	L = l2
	d = l3
	hj = U
	eB = U
	eC = U
	F = U
	G = U
	hk = U
	av = U
	aw = U
ae:
	lK = m.G1
	if lK == 2 {
		goto af
	}
	g = U
ag:
	lR = m.G1
	if lR == 0 {
		goto ah
	}
	eD = hj
	c = hk
ai:
	lS = m.G1
	ho = 0
	if base.B2i32(lS == ho)|base.B2i32(g == ho) != 0 {
		goto aj
	}
	eE = eD
ak:
	lV = m.G1
	if lV != 0 {
		goto al
	}
	eF = base.B2i32(eE == 0)
am:
	lW = m.G1
	if lW == 0 {
		goto an
	}
	ad = eF
	h = eB
	eG = eC
ao:
	lY = m.G1
	if lY == 0 {
		goto ap
	}
	co = V
	a5 = ac
	aA = eG
aq:
	l8 = m.G1
	if base.B2i32(l8 == 0)|base.B2i32(g == 1) != 0 {
		goto ar
	}
	ax = ad
as:
	mJ = m.G1
	if mJ != 0 {
		goto at
	}
	cr = base.B2i32(ax != 2)
au:
	mK = m.G1
	if mK == 0 {
		goto av
	}
	cs = cr
	ct = a5
aw:
	mP = m.G1
	if base.B2i32(mP == 0)|base.B2i32(g == 2) != 0 {
		goto ax
	}
	hO = cs
ay:
	nE = m.G1
	if nE == 0 {
		K = c
		goto b
	}
	eR = hO
	eS = ct
az:
	nF = m.G1
	if base.B2i32(nF == 0)|base.B2i32(g == 3) != 0 {
		goto aA
	}
	e3 = eR
aB:
	on = m.G1
	if on == 0 {
		goto aC
	}
	cJ = e3
	cK = eS
aD:
	op = m.G1
	if base.B2i32(op == 0)|base.B2i32(g == 4) != 0 {
		goto aE
	}
aF:
	or = m.G1
	if or == 0 {
		goto aG
	}
	ay = cJ
	cL = cK
	ah = ax
	e4 = aA
B:
	os = m.G1
	if os == 0 {
		goto aH
	}
	H = e4
	i = av
	j = aw
aI:
	ot = m.G1
	if ot == 0 {
		goto aJ
	}
	cM = ay
	bf = cL
	aF = L
	e7 = ah
aK:
	oy = m.G1
	if base.B2i32(oy == 0)|base.B2i32(g == 5) != 0 {
		goto aL
	}
	az = e7
aM:
	o9 = m.G1
	if o9 != 0 {
		goto aN
	}
	cP = base.B2i32(az != 2)
aO:
	pa = m.G1
	if pa == 0 {
		goto aP
	}
	cQ = cP
	cR = bf
aQ:
	pf = m.G1
	if base.B2i32(pf == 0)|base.B2i32(g == 6) != 0 {
		goto aR
	}
	ii = cQ
aS:
	p4 = m.G1
	if p4 == 0 {
		K = c
		goto b
	}
	fh = ii
	c0 = cR
aT:
	p5 = m.G1
	if base.B2i32(p5 == 0)|base.B2i32(g == 7) != 0 {
		goto aU
	}
	fs = fh
aV:
	qN = m.G1
	if qN == 0 {
		goto aW
	}
	c8 = fs
aX:
	qP = m.G1
	if base.B2i32(qP == 0)|base.B2i32(g == 8) != 0 {
		goto aY
	}
aZ:
	qR = m.G1
	if qR == 0 {
		goto a0
	}
	f = c8
	e = c0
	l = aF
	io = az
a1:
	qS = m.G1
	if qS != 0 {
		goto a2
	}
	c9 = base.B2i32(h == 65535)
a3:
	qT = m.G1
	if qT == 0 {
		goto a4
	}
	aK = c9
	C = F
	k = G
a5:
	qX = m.G1
	if qX == 0 {
		goto a6
	}
	fZ = aK
	aM = h
	aN = H
	aO = C
a7:
	ra = m.G1
	if base.B2i32(ra == 0)|base.B2i32(g == 9) != 0 {
		goto a8
	}
	aP = fZ
a9:
	rd = m.G1
	if rd == 0 {
		goto ba
	}
	dm = d
bb:
	rf = m.G1
	if base.B2i32(rf == 0)|base.B2i32(g == 10) != 0 {
		goto bc
	}
	dn = dm
bd:
	ri = m.G1
	if ri == 0 {
		goto be
	}
	do = dn
bf:
	rk = m.G1
	if base.B2i32(rk == 0)|base.B2i32(g == 11) != 0 {
		goto bg
	}
bh:
	rY = m.G1
	if rY == 0 {
		goto bi
	}
	f5 = f
bj:
	r1 = m.G1
	if base.B2i32(r1 == 0)|base.B2i32(g == 12) != 0 {
		goto bk
	}
bl:
	sF = m.G1
	if sF == 0 {
		K = c
		goto b
	}
	by = f5
	bz = e
	bA = l
	bB = do
	bC = aP
	bD = aM
	bE = aN
	bF = g
	bG = aO
	bH = k
	bI = c
	bJ = i
	bK = j
r:
	sG = m.G1
	if base.B2i32(sG == 0)|base.B2i32(bF == 13) != 0 {
		goto bm
	}
bn:
	sI = m.G1
	if sI == 0 {
		goto bo
	}
	jH = by
	ga = bz
	jI = bA
	jJ = bB
	jK = bC
	jL = bD
	jM = bE
	jN = bF
	jO = bG
	jP = bH
	gb = bI
	jQ = bJ
	jR = bK
bp:
	sJ = m.G1
	if sJ == 0 {
		goto bq
	}
	gc = jH
	gd = ga
	ge = jI
	gf = jJ
	jS = jK
	jT = jL
	jU = jM
	jV = jN
	jW = jO
	jX = jP
	gg = gb
	jY = jQ
	jZ = jR
br:
	sL = m.G1
	if base.B2i32(sL == 0)|base.B2i32(jV == 14) != 0 {
		goto bs
	}
bt:
	K = gg
b:
	z5 = m.G1
	if z5 == 0 {
		goto bu
	}
bv:
	m.StepsLeft = b
	return
ad:
	lu = m.G2
	lv = m.G2
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	*(*int32)(unsafe.Add(a, uint32(lu))) = lw - 48
	lx = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(lx)))
	ly = *(*int32)(unsafe.Add(a, uint32(E)))
	lz = *(*int32)(unsafe.Add(a, uint32(E)+8))
	lA = *(*int32)(unsafe.Add(a, uint32(E)+12))
	lB = *(*int32)(unsafe.Add(a, uint32(E)+16))
	lC = *(*int32)(unsafe.Add(a, uint32(E)+20))
	lD = *(*int32)(unsafe.Add(a, uint32(E)+24))
	lE = *(*int32)(unsafe.Add(a, uint32(E)+28))
	lF = *(*int32)(unsafe.Add(a, uint32(E)+32))
	lG = *(*int32)(unsafe.Add(a, uint32(E)+36))
	lH = *(*int32)(unsafe.Add(a, uint32(E)+40))
	lI = *(*int32)(unsafe.Add(a, uint32(E)+44))
	lJ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	V = ly
	ac = lJ
	L = lz
	d = lA
	hj = lB
	eB = lC
	eC = lD
	F = lE
	G = lF
	hk = lG
	av = lH
	aw = lI
	goto ae
a:
	z6 = m.G2
	z7 = *(*int32)(unsafe.Add(a, uint32(z6)))
	*(*int32)(unsafe.Add(a, uint32(z7))) = B
	z8 = m.G2
	z9 = m.G2
	Aa = *(*int32)(unsafe.Add(a, uint32(z9)))
	*(*int32)(unsafe.Add(a, uint32(z8))) = Aa + 4
	Ab = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(Ab)))
	*(*int32)(unsafe.Add(a, uint32(I))) = p
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(I)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(I)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(I)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(I)+40)) = z
	*(*int32)(unsafe.Add(a, uint32(I)+44)) = A
	Ac = m.G2
	Ad = m.G2
	Ae = *(*int32)(unsafe.Add(a, uint32(Ad)))
	*(*int32)(unsafe.Add(a, uint32(Ac))) = Ae + 48
	m.StepsLeft = b
	return
af:
	lL = m.G2
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(lL))) = lN - 4
	lO = m.G2
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	g = lQ
	goto ag
ah:
	hl = m.G0
	hm = hl - 32
	m.G0 = hm
	hn = 0
	*(*uint16)(unsafe.Add(a, uint32(ac)+12)) = uint16(hn)
	*(*int64)(unsafe.Add(a, uint32(ac)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = hn
	eD = hl
	c = hm
	goto ai
aj:
	m.StepsLeft = b - 1
	lT = Fn541(m, V, L, d, 4)
	a = m.M
	b = m.StepsLeft
	lU = m.G1
	if lU == 1 {
		p = V
		q = ac
		r = L
		s = d
		t = eD
		u = eB
		v = eC
		w = F
		x = G
		y = c
		z = av
		A = aw
		B = 0
		goto a
	}
	eE = lT
	goto ak
al:
	eF = eE
	goto am
an:
	if eF != 0 {
		K = c
		goto b
	}
	hp = int32(*(*uint16)(unsafe.Add(a, uint32(L)+12)))
	lX = int32(*(*uint16)(unsafe.Add(a, uint32(d)+12)))
	ad = lX
	h = hp
	eG = base.B2i32(hp == 65535)
	goto ao
ap:
	if eG == 0 {
		goto bw
	}
bx:
	hq = base.B2i32(ad == 65535)
	if hq == 0 {
		goto by
	}
	hs = hq
bz:
	ht = 0
	*(*uint16)(unsafe.Add(a, uint32(V)+12)) = uint16(ht)
	*(*int64)(unsafe.Add(a, uint32(V)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = ht
	l4 = m.G0
	hu = 16
	eH = l4 - hu
	m.G0 = eH
	hv = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(eH)+12)) = hv
	l5 = *(*int32)(unsafe.Add(a, uint32(hv+28)))
	l6 = *(*int32)(unsafe.Add(a, uint32(l5+8)))
	m.G0 = eH + hu
	l7 = *(*int32)(unsafe.Add(a, _consts[1]))
	co = l6
	a5 = l7
	aA = hs
	goto aq
bw:
	lZ = base.B2i32(h != 1)
	if h != 1 {
		ay = V
		cL = ac
		ah = ad
		e4 = lZ
		goto B
	}
	goto bx
by:
	hr = base.B2i32(ad != 1)
	if ad != 1 {
		ay = V
		cL = ac
		ah = ad
		e4 = hr
		goto B
	}
	hs = hr
	goto bz
ar:
	hw = 0
	l9 = m.G1
	if l9 == 2 {
		goto bA
	}
	cp = co
	cq = a5
	hx = hw
bB:
	mh = m.G1
	if mh == 2 {
		goto bC
	}
	hy = hw
bD:
	mo = m.G1
	if mo == 0 {
		goto bE
	}
	a6 = hx
bF:
	mq = m.G1
	hA = 0
	if base.B2i32(mq == hA)|base.B2i32(hy == hA) != 0 {
		goto bG
	}
	eJ = cp
bH:
	mt = m.G1
	if mt == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	hE = 1
	mI = m.G1
	if mI == hE {
		p = co
		q = a5
		r = L
		s = d
		t = ad
		u = h
		v = aA
		w = F
		x = G
		y = c
		z = av
		A = aw
		B = hE
		goto a
	}
	ax = hD
	goto as
bA:
	ma = m.G2
	mb = m.G2
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	*(*int32)(unsafe.Add(a, uint32(ma))) = mc - 12
	md = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(md)))
	me = *(*int32)(unsafe.Add(a, uint32(eI)))
	mf = *(*int32)(unsafe.Add(a, uint32(eI)+4))
	mg = *(*int32)(unsafe.Add(a, uint32(eI)+8))
	cp = me
	cq = mf
	hx = mg
	goto bB
bJ:
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	*(*int32)(unsafe.Add(a, uint32(mA))) = 0
	mB = m.G2
	mC = m.G2
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	*(*int32)(unsafe.Add(a, uint32(mB))) = mD + 4
	mE = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = cp
	*(*int32)(unsafe.Add(a, uint32(eL)+4)) = cq
	*(*int32)(unsafe.Add(a, uint32(eL)+8)) = a6
	mF = m.G2
	mG = m.G2
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	*(*int32)(unsafe.Add(a, uint32(mF))) = mH + 12
	hD = 0
	goto C
bC:
	mi = m.G2
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	*(*int32)(unsafe.Add(a, uint32(mi))) = mk - 4
	ml = m.G2
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	hy = mn
	goto bD
bE:
	mp = m.G0
	hz = mp - 16
	m.G0 = hz
	a6 = hz
	goto bF
bG:
	m.StepsLeft = b - 1
	mr = Fn4021(m, cp, 18089328)
	a = m.M
	b = m.StepsLeft
	ms = m.G1
	if ms == 1 {
		goto bJ
	}
	eJ = mr
	goto bH
bI:
	if cq == 3249 {
		goto bK
	}
	mw = *(*int32)(unsafe.Add(a, uint32(eJ+24)))
	hB = *(*int32)(unsafe.Add(a, uint32(mw+48)))
	if hB == 0 {
		eK = 2
		goto D
	}
	m.StepsLeft = b - 1
	mx = Fn7974(m, hB, cq, a6+12)
	a = m.M
	b = m.StepsLeft
	my = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	if mx != 0 {
		goto bL
	}
	hC = 2
bM:
	eK = hC
D:
	m.G0 = a6 + 16
	hD = eK
	goto C
bK:
	mu = *(*int32)(unsafe.Add(a, uint32(eJ+24)))
	mv = *(*int32)(unsafe.Add(a, uint32(mu+52)))
	eK = mv
	goto D
bL:
	hC = my
	goto bM
at:
	cr = co
	goto au
av:
	if cr != 0 {
		eR = cr
		eS = a5
		goto az
	}
	mL = m.G0
	hF = 16
	eM = mL - hF
	m.G0 = eM
	hG = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(eM)+12)) = hG
	mM = *(*int32)(unsafe.Add(a, uint32(hG+28)))
	mN = *(*int32)(unsafe.Add(a, uint32(mM+8)))
	m.G0 = eM + hF
	mO = *(*int32)(unsafe.Add(a, _consts[1]))
	cs = mN
	ct = mO
	goto aw
ax:
	eN = 0
	mQ = m.G1
	if mQ == 2 {
		goto bN
	}
	N = cs
	a8 = ct
	ae = 1
	hH = eN
	aB = eN
bO:
	m0 = m.G1
	if m0 == 2 {
		goto bP
	}
	a9 = eN
bQ:
	m7 = m.G1
	if m7 != 0 {
		goto bR
	}
	ba = base.B2i32(N == 0)
bS:
	m8 = m.G1
	if m8 == 0 {
		goto bT
	}
	eP = ba
bU:
	na = m.G1
	hI = 0
	if base.B2i32(na == hI)|base.B2i32(a9 == hI) != 0 {
		goto bV
	}
	aC = eP
bW:
	nd = m.G1
	if nd == 0 {
		goto bX
	}
	af = N
	bb = aB
bY:
	nf = m.G1
	if nf|bb == 0 {
		goto bZ
	}
	nh = m.G1
	if af != 0 {
		goto b0
	}
	hK = 1
b1:
	if hK != 0 {
		goto b2
	}
	cu = af
b3:
	nn = m.G1
	if base.B2i32(nn == 0)|base.B2i32(a9 == 2) != 0 {
		goto b4
	}
	hM = cu
b5:
	hN = hM
b6:
	nq = m.G1
	if nq == 0 {
		goto b7
	}
	bc = hN
	cv = aC
	cw = bb
s:
	nr = m.G1
	if base.B2i32(nr == 0)|base.B2i32(a9 == 3) != 0 {
		goto b8
	}
b9:
	nt = m.G1
	if nt == 0 {
		goto ca
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	nD = m.G1
	if nD == 1 {
		p = cs
		q = ct
		r = L
		s = d
		t = ax
		u = h
		v = aA
		w = F
		x = G
		y = c
		z = av
		A = aw
		B = 2
		goto a
	}
	hO = cB
	goto ay
bN:
	mR = m.G2
	mS = m.G2
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	*(*int32)(unsafe.Add(a, uint32(mR))) = mT - 20
	mU = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(mU)))
	mV = *(*int32)(unsafe.Add(a, uint32(a7)))
	mW = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	mX = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	mY = *(*int32)(unsafe.Add(a, uint32(a7)+16))
	mZ = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	N = mV
	a8 = mZ
	ae = mW
	hH = mX
	aB = mY
	goto bO
g:
	nu = m.G2
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	*(*int32)(unsafe.Add(a, uint32(nv))) = cA
	nw = m.G2
	nx = m.G2
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	*(*int32)(unsafe.Add(a, uint32(nw))) = ny + 4
	nz = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(nz)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = cx
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = cy
	*(*int32)(unsafe.Add(a, uint32(bd)+16)) = cz
	nA = m.G2
	nB = m.G2
	nC = *(*int32)(unsafe.Add(a, uint32(nB)))
	*(*int32)(unsafe.Add(a, uint32(nA))) = nC + 20
	cB = 0
	goto f
bP:
	m1 = m.G2
	m2 = m.G2
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	*(*int32)(unsafe.Add(a, uint32(m1))) = m3 - 4
	m4 = m.G2
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	a9 = m6
	goto bQ
bR:
	ba = hH
	goto bS
bT:
	if ba != 0 {
		bc = N
		cv = ba
		cw = aB
		goto s
	}
	if N&3 != 0 {
		bc = N
		cv = ba
		cw = aB
		goto s
	}
	m9 = int32(*(*uint8)(unsafe.Add(a, uint32(N)+1)))
	eO = m9 & 8
	if eO != 0 {
		bc = N
		cv = eO
		cw = aB
		goto s
	}
	eP = eO
	goto bU
bV:
	m.StepsLeft = b - 1
	nb = Fn4021(m, N, 18089328)
	a = m.M
	b = m.StepsLeft
	nc = m.G1
	if nc == 1 {
		cx = N
		cy = eP
		cz = aB
		cA = 0
		goto g
	}
	aC = nb
	goto bW
bX:
	hJ = *(*int32)(unsafe.Add(a, uint32(aC+24)))
	if a8 != 3249 {
		ne = *(*int32)(unsafe.Add(a, uint32(hJ+48)))
		af = ne
		bb = base.B2i32(ae != 2)
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(hJ+52))) = ae
	cB = ae
	goto f
bZ:
	if af == 0 {
		hN = af
		goto b6
	}
	m.StepsLeft = b - 1
	ng = Fn7977(m, af, a8)
	a = m.M
	b = m.StepsLeft
	cB = ae
	goto f
b0:
	hK = nh
	goto b1
b2:
	ni = m.G1
	if base.B2i32(ni == 0)|base.B2i32(a9 == 1) != 0 {
		goto cb
	}
	eQ = af
cc:
	nl = m.G1
	if nl == 0 {
		goto cd
	}
ce:
	cu = eQ
	goto b3
cb:
	m.StepsLeft = b - 1
	nj = Fn7969(m, 0)
	a = m.M
	b = m.StepsLeft
	hL = 1
	nk = m.G1
	if nk == hL {
		cx = af
		cy = aC
		cz = bb
		cA = hL
		goto g
	}
	eQ = nj
	goto cc
cd:
	nm = *(*int32)(unsafe.Add(a, uint32(aC+24)))
	*(*int32)(unsafe.Add(a, uint32(nm+48))) = eQ
	goto ce
b4:
	m.StepsLeft = b - 1
	no = Fn7975(m, cu, a8, ae)
	a = m.M
	b = m.StepsLeft
	np = m.G1
	if np == 1 {
		cx = cu
		cy = aC
		cz = bb
		cA = 2
		goto g
	}
	hM = no
	goto b5
b7:
	cB = ae
	goto f
b8:
	m.StepsLeft = b - 1
	Fn4102(m, bc)
	a = m.M
	b = m.StepsLeft
	ns = m.G1
	if ns == 1 {
		cx = bc
		cy = cv
		cz = cw
		cA = 3
		goto g
	}
	goto b9
ca:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	eT = 0
	nG = m.G1
	if nG == 2 {
		goto cf
	}
	cC = ax
	hP = eT
	hQ = eT
cg:
	nO = m.G1
	if nO == 2 {
		goto ch
	}
	cD = eT
ci:
	nV = m.G1
	if nV == 0 {
		goto cj
	}
	ag = hP
	cE = hQ
ck:
	nX = m.G1
	hR = 0
	if base.B2i32(nX == hR)|base.B2i32(cD == hR) != 0 {
		goto cl
	}
	aD = cC
cm:
	n0 = m.G1
	if n0 == 0 {
		goto cn
	}
	cF = cE
co:
	n2 = m.G1
	if n2 == 0 {
		goto cp
	}
	cG = aD
	cH = ag
cq:
	n4 = m.G1
	if base.B2i32(n4 == 0)|base.B2i32(cD == 1) != 0 {
		goto cr
	}
cs:
	n6 = m.G1
	if n6 == 0 {
		goto ct
	}
	be = cG
	aE = cH
cu:
	n7 = m.G1
	if n7 == 0 {
		goto cv
	}
	cI = be
cw:
	n9 = m.G1
	if base.B2i32(n9 == 0)|base.B2i32(cD == 2) != 0 {
		goto cx
	}
cy:
	ob = m.G1
	if ob == 0 {
		goto cz
	}
	eW = cI
	eX = aE
E:
	oc = m.G1
	if oc == 0 {
		goto cA
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	om = m.G1
	if om == 1 {
		p = eR
		q = eS
		r = L
		s = d
		t = ax
		u = h
		v = aA
		w = F
		x = G
		y = c
		z = av
		A = aw
		B = 3
		goto a
	}
	e3 = hT
	goto aB
cf:
	nH = m.G2
	nI = m.G2
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	*(*int32)(unsafe.Add(a, uint32(nH))) = nJ - 12
	nK = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(nK)))
	nL = *(*int32)(unsafe.Add(a, uint32(eU)))
	nM = *(*int32)(unsafe.Add(a, uint32(eU)+8))
	nN = *(*int32)(unsafe.Add(a, uint32(eU)+4))
	cC = nL
	hP = nN
	hQ = nM
	goto cg
t:
	od = m.G2
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	*(*int32)(unsafe.Add(a, uint32(oe))) = e1
	of = m.G2
	og = m.G2
	oh = *(*int32)(unsafe.Add(a, uint32(og)))
	*(*int32)(unsafe.Add(a, uint32(of))) = oh + 4
	oi = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(oi)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = eY
	*(*int32)(unsafe.Add(a, uint32(e2)+4)) = eZ
	*(*int32)(unsafe.Add(a, uint32(e2)+8)) = e0
	oj = m.G2
	ok = m.G2
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	*(*int32)(unsafe.Add(a, uint32(oj))) = ol + 12
	hT = 0
	goto F
ch:
	nP = m.G2
	nQ = m.G2
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	*(*int32)(unsafe.Add(a, uint32(nP))) = nR - 4
	nS = m.G2
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	cD = nU
	goto ci
cj:
	nW = m.G0
	eV = nW - 32
	m.G0 = eV
	ag = eV
	cE = eV + 28
	goto ck
cl:
	m.StepsLeft = b - 1
	nY = Fn5926(m, cC, cE)
	a = m.M
	b = m.StepsLeft
	nZ = m.G1
	if nZ == 1 {
		eY = cC
		eZ = ag
		e0 = cE
		e1 = 0
		goto t
	}
	aD = nY
	goto cm
cn:
	n1 = *(*int32)(unsafe.Add(a, uint32(ag)+28))
	cF = base.B2i32(n1 == 0)
	goto co
cp:
	if cF != 0 {
		be = aD
		aE = ag
		goto cu
	}
	if 4294934527 < uint32(aD) {
		eW = aD
		eX = ag
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = aD
	n3 = *(*int32)(unsafe.Add(a, _consts[2]))
	cG = n3
	cH = ag + 16
	goto cq
cr:
	m.StepsLeft = b - 1
	Fn3993(m, cG, 16977281, cH)
	a = m.M
	b = m.StepsLeft
	hS = 1
	n5 = m.G1
	if n5 == hS {
		eY = cG
		eZ = cH
		e0 = cF
		e1 = hS
		goto t
	}
	goto cs
ct:
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	if uint32(be) < 65536 {
		eW = be
		eX = aE
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = be
	n8 = *(*int32)(unsafe.Add(a, _consts[2]))
	cI = n8
	goto cw
cx:
	m.StepsLeft = b - 1
	Fn3993(m, cI, 16977334, aE)
	a = m.M
	b = m.StepsLeft
	oa = m.G1
	if oa == 1 {
		eY = cI
		eZ = aE
		e0 = cF
		e1 = 2
		goto t
	}
	goto cy
cz:
	base.Wasm_trap_unreachable()
	for {
	}
cA:
	m.G0 = eX + 32
	hT = eW & 65535
	goto F
aC:
	if e3&2 == 0 {
		K = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 16979200
	oo = *(*int32)(unsafe.Add(a, _consts[3]))
	cJ = oo
	cK = c + 16
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn3993(m, cJ, 16819710, cK)
	a = m.M
	b = m.StepsLeft
	oq = m.G1
	if oq == 1 {
		p = cJ
		q = cK
		r = L
		s = d
		t = ax
		u = h
		v = aA
		w = F
		x = G
		y = c
		z = av
		A = aw
		B = 4
		goto a
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	H = base.B2i32(ah == 65535)
	i = base.I32_extend16_s(ah)
	j = base.I32_extend16_s(h)
	goto aI
aJ:
	if H == 0 {
		goto cB
	}
	hV = ah
cC:
	*(*int64)(unsafe.Add(a, uint32(ay)+4)) = 1
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(ay)+16)) = e5
	hW = base.B2i32(e5 < i)
	if hW^base.B2i32(j <= e5) != 0 {
		goto cD
	}
	hX = -3
cE:
	*(*uint16)(unsafe.Add(a, uint32(ay)+12)) = uint16(hX)
	ou = m.G0
	hY = 16
	e6 = ou - hY
	m.G0 = e6
	hZ = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(e6)+12)) = hZ
	ov = *(*int32)(unsafe.Add(a, uint32(hZ+28)))
	ow = *(*int32)(unsafe.Add(a, uint32(ov+8)))
	m.G0 = e6 + hY
	ox = *(*int32)(unsafe.Add(a, _consts[1]))
	cM = ow
	bf = ox
	aF = hW
	e7 = hV
	goto aK
cB:
	hU = base.B2i32(ah != 1)
	if ah != 1 {
		f = ay
		e = cL
		l = L
		io = hU
		goto a1
	}
	hV = hU
	goto cC
cD:
	hX = 3
	goto cE
aL:
	h0 = 0
	oz = m.G1
	if oz == 2 {
		goto cF
	}
	cN = cM
	cO = bf
	h1 = h0
cG:
	oH = m.G1
	if oH == 2 {
		goto cH
	}
	h2 = h0
cI:
	oO = m.G1
	if oO == 0 {
		goto cJ
	}
	bg = h1
cK:
	oQ = m.G1
	h4 = 0
	if base.B2i32(oQ == h4)|base.B2i32(h2 == h4) != 0 {
		goto cL
	}
	e9 = cN
cM:
	oT = m.G1
	if oT == 0 {
		goto cN
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	o8 = m.G1
	if o8 == 1 {
		p = cM
		q = bf
		r = aF
		s = d
		t = e7
		u = h
		v = H
		w = F
		x = G
		y = c
		z = i
		A = j
		B = 5
		goto a
	}
	az = h7
	goto aM
cF:
	oA = m.G2
	oB = m.G2
	oC = *(*int32)(unsafe.Add(a, uint32(oB)))
	*(*int32)(unsafe.Add(a, uint32(oA))) = oC - 12
	oD = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(oD)))
	oE = *(*int32)(unsafe.Add(a, uint32(e8)))
	oF = *(*int32)(unsafe.Add(a, uint32(e8)+4))
	oG = *(*int32)(unsafe.Add(a, uint32(e8)+8))
	cN = oE
	cO = oF
	h1 = oG
	goto cG
cO:
	oZ = m.G2
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	*(*int32)(unsafe.Add(a, uint32(o0))) = 0
	o1 = m.G2
	o2 = m.G2
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	*(*int32)(unsafe.Add(a, uint32(o1))) = o3 + 4
	o4 = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(o4)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = cN
	*(*int32)(unsafe.Add(a, uint32(fb)+4)) = cO
	*(*int32)(unsafe.Add(a, uint32(fb)+8)) = bg
	o5 = m.G2
	o6 = m.G2
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	*(*int32)(unsafe.Add(a, uint32(o5))) = o7 + 12
	h7 = 0
	goto G
cH:
	oI = m.G2
	oJ = m.G2
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	*(*int32)(unsafe.Add(a, uint32(oI))) = oK - 4
	oL = m.G2
	oM = *(*int32)(unsafe.Add(a, uint32(oL)))
	oN = *(*int32)(unsafe.Add(a, uint32(oM)))
	h2 = oN
	goto cI
cJ:
	oP = m.G0
	h3 = oP - 16
	m.G0 = h3
	bg = h3
	goto cK
cL:
	m.StepsLeft = b - 1
	oR = Fn4021(m, cN, 18089328)
	a = m.M
	b = m.StepsLeft
	oS = m.G1
	if oS == 1 {
		goto cO
	}
	e9 = oR
	goto cM
cN:
	if cO == 3249 {
		goto cP
	}
	oW = *(*int32)(unsafe.Add(a, uint32(e9+24)))
	h5 = *(*int32)(unsafe.Add(a, uint32(oW+48)))
	if h5 == 0 {
		fa = 2
		goto H
	}
	m.StepsLeft = b - 1
	oX = Fn7974(m, h5, cO, bg+12)
	a = m.M
	b = m.StepsLeft
	oY = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	if oX != 0 {
		goto cQ
	}
	h6 = 2
cR:
	fa = h6
H:
	m.G0 = bg + 16
	h7 = fa
	goto G
cP:
	oU = *(*int32)(unsafe.Add(a, uint32(e9+24)))
	oV = *(*int32)(unsafe.Add(a, uint32(oU+52)))
	fa = oV
	goto H
cQ:
	h6 = oY
	goto cR
aN:
	cP = cM
	goto aO
aP:
	if cP != 0 {
		fh = cP
		c0 = bf
		goto aT
	}
	pb = m.G0
	h8 = 16
	fc = pb - h8
	m.G0 = fc
	h9 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(fc)+12)) = h9
	pc = *(*int32)(unsafe.Add(a, uint32(h9+28)))
	pd = *(*int32)(unsafe.Add(a, uint32(pc+8)))
	m.G0 = fc + h8
	pe = *(*int32)(unsafe.Add(a, _consts[1]))
	cQ = pd
	cR = pe
	goto aQ
aR:
	fd = 0
	pg = m.G1
	if pg == 2 {
		goto cS
	}
	O = cQ
	bi = cR
	ai = 1
	ia = fd
	aG = fd
cT:
	pq = m.G1
	if pq == 2 {
		goto cU
	}
	bj = fd
cV:
	px = m.G1
	if px != 0 {
		goto cW
	}
	bk = base.B2i32(O == 0)
cX:
	py = m.G1
	if py == 0 {
		goto cY
	}
	ff = bk
cZ:
	pA = m.G1
	ib = 0
	if base.B2i32(pA == ib)|base.B2i32(bj == ib) != 0 {
		goto c0
	}
	aH = ff
c1:
	pD = m.G1
	if pD == 0 {
		goto c2
	}
	aj = O
	bl = aG
c3:
	pF = m.G1
	if pF|bl == 0 {
		goto c4
	}
	pH = m.G1
	if aj != 0 {
		goto c5
	}
	id = 1
c6:
	if id != 0 {
		goto c7
	}
	cS = aj
c8:
	pN = m.G1
	if base.B2i32(pN == 0)|base.B2i32(bj == 2) != 0 {
		goto c9
	}
	ig = cS
da:
	ih = ig
db:
	pQ = m.G1
	if pQ == 0 {
		goto dc
	}
	bm = ih
	cT = aH
	cU = bl
u:
	pR = m.G1
	if base.B2i32(pR == 0)|base.B2i32(bj == 3) != 0 {
		goto dd
	}
de:
	pT = m.G1
	if pT == 0 {
		goto df
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	p3 = m.G1
	if p3 == 1 {
		p = cQ
		q = cR
		r = aF
		s = d
		t = az
		u = h
		v = H
		w = F
		x = G
		y = c
		z = i
		A = j
		B = 6
		goto a
	}
	ii = cZ
	goto aS
cS:
	ph = m.G2
	pi = m.G2
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	*(*int32)(unsafe.Add(a, uint32(ph))) = pj - 20
	pk = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(pk)))
	pl = *(*int32)(unsafe.Add(a, uint32(bh)))
	pm = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	pn = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	po = *(*int32)(unsafe.Add(a, uint32(bh)+16))
	pp = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	O = pl
	bi = pp
	ai = pm
	ia = pn
	aG = po
	goto cT
i:
	pU = m.G2
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	*(*int32)(unsafe.Add(a, uint32(pV))) = cY
	pW = m.G2
	pX = m.G2
	pY = *(*int32)(unsafe.Add(a, uint32(pX)))
	*(*int32)(unsafe.Add(a, uint32(pW))) = pY + 4
	pZ = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(pZ)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = cV
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = cW
	*(*int32)(unsafe.Add(a, uint32(bn)+16)) = cX
	p0 = m.G2
	p1 = m.G2
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)))
	*(*int32)(unsafe.Add(a, uint32(p0))) = p2 + 20
	cZ = 0
	goto h
cU:
	pr = m.G2
	ps = m.G2
	pt = *(*int32)(unsafe.Add(a, uint32(ps)))
	*(*int32)(unsafe.Add(a, uint32(pr))) = pt - 4
	pu = m.G2
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	pw = *(*int32)(unsafe.Add(a, uint32(pv)))
	bj = pw
	goto cV
cW:
	bk = ia
	goto cX
cY:
	if bk != 0 {
		bm = O
		cT = bk
		cU = aG
		goto u
	}
	if O&3 != 0 {
		bm = O
		cT = bk
		cU = aG
		goto u
	}
	pz = int32(*(*uint8)(unsafe.Add(a, uint32(O)+1)))
	fe = pz & 8
	if fe != 0 {
		bm = O
		cT = fe
		cU = aG
		goto u
	}
	ff = fe
	goto cZ
c0:
	m.StepsLeft = b - 1
	pB = Fn4021(m, O, 18089328)
	a = m.M
	b = m.StepsLeft
	pC = m.G1
	if pC == 1 {
		cV = O
		cW = ff
		cX = aG
		cY = 0
		goto i
	}
	aH = pB
	goto c1
c2:
	ic = *(*int32)(unsafe.Add(a, uint32(aH+24)))
	if bi != 3249 {
		pE = *(*int32)(unsafe.Add(a, uint32(ic+48)))
		aj = pE
		bl = base.B2i32(ai != 2)
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(ic+52))) = ai
	cZ = ai
	goto h
c4:
	if aj == 0 {
		ih = aj
		goto db
	}
	m.StepsLeft = b - 1
	pG = Fn7977(m, aj, bi)
	a = m.M
	b = m.StepsLeft
	cZ = ai
	goto h
c5:
	id = pH
	goto c6
c7:
	pI = m.G1
	if base.B2i32(pI == 0)|base.B2i32(bj == 1) != 0 {
		goto dg
	}
	fg = aj
dh:
	pL = m.G1
	if pL == 0 {
		goto di
	}
dj:
	cS = fg
	goto c8
dg:
	m.StepsLeft = b - 1
	pJ = Fn7969(m, 0)
	a = m.M
	b = m.StepsLeft
	ie = 1
	pK = m.G1
	if pK == ie {
		cV = aj
		cW = aH
		cX = bl
		cY = ie
		goto i
	}
	fg = pJ
	goto dh
di:
	pM = *(*int32)(unsafe.Add(a, uint32(aH+24)))
	*(*int32)(unsafe.Add(a, uint32(pM+48))) = fg
	goto dj
c9:
	m.StepsLeft = b - 1
	pO = Fn7975(m, cS, bi, ai)
	a = m.M
	b = m.StepsLeft
	pP = m.G1
	if pP == 1 {
		cV = cS
		cW = aH
		cX = bl
		cY = 2
		goto i
	}
	ig = pO
	goto da
dc:
	cZ = ai
	goto h
dd:
	m.StepsLeft = b - 1
	Fn4102(m, bm)
	a = m.M
	b = m.StepsLeft
	pS = m.G1
	if pS == 1 {
		cV = bm
		cW = cT
		cX = cU
		cY = 3
		goto i
	}
	goto de
df:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	fi = 0
	p6 = m.G1
	if p6 == 2 {
		goto dk
	}
	c1 = az
	ij = fi
	ik = fi
dl:
	qe = m.G1
	if qe == 2 {
		goto dm
	}
	c2 = fi
dn:
	ql = m.G1
	if ql == 0 {
		goto do
	}
	ak = ij
	c3 = ik
dp:
	qn = m.G1
	il = 0
	if base.B2i32(qn == il)|base.B2i32(c2 == il) != 0 {
		goto dq
	}
	aI = c1
dr:
	qq = m.G1
	if qq == 0 {
		goto ds
	}
	c4 = c3
dt:
	qs = m.G1
	if qs == 0 {
		goto du
	}
	c5 = aI
	c6 = ak
dv:
	qu = m.G1
	if base.B2i32(qu == 0)|base.B2i32(c2 == 1) != 0 {
		goto dw
	}
dx:
	qw = m.G1
	if qw == 0 {
		goto dy
	}
	bo = c5
	aJ = c6
dz:
	qx = m.G1
	if qx == 0 {
		goto dA
	}
	c7 = bo
dB:
	qz = m.G1
	if base.B2i32(qz == 0)|base.B2i32(c2 == 2) != 0 {
		goto dC
	}
dD:
	qB = m.G1
	if qB == 0 {
		goto dE
	}
	fl = c7
	fm = aJ
I:
	qC = m.G1
	if qC == 0 {
		goto dF
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	qM = m.G1
	if qM == 1 {
		p = fh
		q = c0
		r = aF
		s = d
		t = az
		u = h
		v = H
		w = F
		x = G
		y = c
		z = i
		A = j
		B = 7
		goto a
	}
	fs = in
	goto aV
dk:
	p7 = m.G2
	p8 = m.G2
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)))
	*(*int32)(unsafe.Add(a, uint32(p7))) = p9 - 12
	qa = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(qa)))
	qb = *(*int32)(unsafe.Add(a, uint32(fj)))
	qc = *(*int32)(unsafe.Add(a, uint32(fj)+8))
	qd = *(*int32)(unsafe.Add(a, uint32(fj)+4))
	c1 = qb
	ij = qd
	ik = qc
	goto dl
v:
	qD = m.G2
	qE = *(*int32)(unsafe.Add(a, uint32(qD)))
	*(*int32)(unsafe.Add(a, uint32(qE))) = fq
	qF = m.G2
	qG = m.G2
	qH = *(*int32)(unsafe.Add(a, uint32(qG)))
	*(*int32)(unsafe.Add(a, uint32(qF))) = qH + 4
	qI = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(qI)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = fn
	*(*int32)(unsafe.Add(a, uint32(fr)+4)) = fo
	*(*int32)(unsafe.Add(a, uint32(fr)+8)) = fp
	qJ = m.G2
	qK = m.G2
	qL = *(*int32)(unsafe.Add(a, uint32(qK)))
	*(*int32)(unsafe.Add(a, uint32(qJ))) = qL + 12
	in = 0
	goto J
dm:
	qf = m.G2
	qg = m.G2
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	*(*int32)(unsafe.Add(a, uint32(qf))) = qh - 4
	qi = m.G2
	qj = *(*int32)(unsafe.Add(a, uint32(qi)))
	qk = *(*int32)(unsafe.Add(a, uint32(qj)))
	c2 = qk
	goto dn
do:
	qm = m.G0
	fk = qm - 32
	m.G0 = fk
	ak = fk
	c3 = fk + 28
	goto dp
dq:
	m.StepsLeft = b - 1
	qo = Fn5926(m, c1, c3)
	a = m.M
	b = m.StepsLeft
	qp = m.G1
	if qp == 1 {
		fn = c1
		fo = ak
		fp = c3
		fq = 0
		goto v
	}
	aI = qo
	goto dr
ds:
	qr = *(*int32)(unsafe.Add(a, uint32(ak)+28))
	c4 = base.B2i32(qr == 0)
	goto dt
du:
	if c4 != 0 {
		bo = aI
		aJ = ak
		goto dz
	}
	if 4294934527 < uint32(aI) {
		fl = aI
		fm = ak
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = aI
	qt = *(*int32)(unsafe.Add(a, _consts[2]))
	c5 = qt
	c6 = ak + 16
	goto dv
dw:
	m.StepsLeft = b - 1
	Fn3993(m, c5, 16977281, c6)
	a = m.M
	b = m.StepsLeft
	im = 1
	qv = m.G1
	if qv == im {
		fn = c5
		fo = c6
		fp = c4
		fq = im
		goto v
	}
	goto dx
dy:
	base.Wasm_trap_unreachable()
	for {
	}
dA:
	if uint32(bo) < 65536 {
		fl = bo
		fm = aJ
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bo
	qy = *(*int32)(unsafe.Add(a, _consts[2]))
	c7 = qy
	goto dB
dC:
	m.StepsLeft = b - 1
	Fn3993(m, c7, 16977334, aJ)
	a = m.M
	b = m.StepsLeft
	qA = m.G1
	if qA == 1 {
		fn = c7
		fo = aJ
		fp = c4
		fq = 2
		goto v
	}
	goto dD
dE:
	base.Wasm_trap_unreachable()
	for {
	}
dF:
	m.G0 = fm + 32
	in = fl & 65535
	goto J
aW:
	if fs&16 == 0 {
		K = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 16836439
	qO = *(*int32)(unsafe.Add(a, _consts[3]))
	c8 = qO
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn3993(m, c8, 16819710, c)
	a = m.M
	b = m.StepsLeft
	qQ = m.G1
	if qQ == 1 {
		p = c8
		q = c0
		r = aF
		s = d
		t = az
		u = h
		v = H
		w = F
		x = G
		y = c
		z = i
		A = j
		B = 8
		goto a
	}
	goto aZ
a0:
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	c9 = io
	goto a3
a4:
	ip = 0
	if base.B2i32(c9 == ip)&base.B2i32(h != 1) != ip {
		is = *(*int32)(unsafe.Add(a, uint32(l)+4))
		it = *(*int32)(unsafe.Add(a, uint32(e)))
		aK = base.B2i32(uint32(it) < uint32(is))
		C = is
		k = it
		goto a5
	}
	ft = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ft
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = 1
	if base.B2i32(j <= ft)^base.B2i32(ft < i) != 0 {
		goto dG
	}
	iq = -1
dH:
	*(*uint16)(unsafe.Add(a, uint32(f)+12)) = uint16(iq)
	da = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = da
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 1
	ir = int32(*(*int16)(unsafe.Add(a, uint32(l)+12)))
	qU = int32(*(*int16)(unsafe.Add(a, uint32(d)+12)))
	fu = base.B2i32(da < qU)
	qV = base.B2i32(base.B2i32(ir <= da) == fu)
	if base.B2i32(ir <= da) == fu {
		jH = qV
		ga = e
		jI = fu
		jJ = d
		jK = c9
		jL = h
		jM = H
		jN = g
		jO = F
		jP = G
		gb = c
		jQ = i
		jR = j
		goto bp
	}
	qW = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(qW)
	K = c
	goto b
dG:
	iq = 1
	goto dH
a6:
	if aK != 0 {
		by = f
		bz = e
		bA = l
		bB = d
		bC = aK
		bD = h
		bE = H
		bF = g
		bG = C
		bH = k
		bI = c
		bJ = i
		bK = j
		goto r
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(k) <= uint32(J+W-2) {
		by = f
		bz = e
		bA = l
		bB = d
		bC = aK
		bD = h
		bE = H
		bF = g
		bG = C
		bH = k
		bI = c
		bJ = i
		bK = j
		goto r
	}
	if base.B2i32(99 < uint32(J))&base.B2i32(100 <= uint32(W)) != 0 {
		gc = f
		gd = e
		ge = l
		gf = d
		jS = aK
		jT = h
		jU = H
		jV = g
		jW = C
		jX = k
		gg = c
		jY = i
		jZ = j
		goto br
	}
	if C == 0 {
		fz = h
		de = H
		goto K
	}
	iu = C & 3
	iv = 0
	if 4 <= uint32(C) {
		goto dI
	}
	fw = iv
dJ:
	iA = fw<<2 + 16
	iB = iu
	fx = iA + l
	fy = e + iA
dK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = q2
	iC = 4
	iD = fy + iC
	iE = iB - 1
	if iE != 0 {
		iB = iE
		fx = fx + iC
		fy = iD
		goto dK
	}
	fz = iD
	de = fw
K:
	if uint32(k) <= uint32(C) {
		goto L
	}
	iF = (k - C) << 2
	if iF == 0 {
		goto L
	}
	base.MemoryFill(m, C<<2+e+16, int32(0), iF)
L:
	if W == 0 {
		goto M
	}
	iG = W << 2
	if iG == 0 {
		goto M
	}
	base.MemoryFill(m, f+16, int32(0), iG)
M:
	ex = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	if uint32(J) <= 1 {
		goto dL
	}
	Af = int64(*(*uint32)(unsafe.Add(a, uint32(d)+20)))
	lm = Af + ex*1000000000
	ln = ex + 1
	hh = lm + base.I64_extend_i32_u(base.B2i32(J != 2))
	lo = lm
dM:
	if W == 0 {
		fV = fz
		fW = de
		fX = C
		goto N
	}
	iH = e + 16
	if uint32(W) < uint32(k) {
		goto dN
	}
	iI = k
dO:
	iJ = 1
	if uint32(J) <= uint32(iJ) {
		goto dP
	}
	iK = J
dQ:
	iL = 16
	iM = 24
	iN = 2
	iO = f + iL
	bq = 0
	fA = de
	fB = e + iM
	fC = C
dR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = bq + 1
	iP = bq << 2
	iQ = iH + iP
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	if iR != 0 {
		goto dS
	}
	fT = fA
	fU = fC
dT:
	if iI != aL {
		bq = aL
		fA = fT
		fB = fB + 4
		fC = fU
		goto dR
	}
	fV = aL
	fW = fT
	fX = fU
N:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = W
	q9 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = q9
	i9 = 0
	if base.B2i32(j <= i9)^base.B2i32(i9 < i) != 0 {
		goto dU
	}
	fY = -2
dV:
	*(*uint16)(unsafe.Add(a, uint32(f)+12)) = uint16(fY)
	fZ = fY
	aM = fV
	aN = fW
	aO = fX
	goto a7
dI:
	db = 0
	iw = iv
dW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = e + db
	fv = 16
	dc = l + db
	qY = *(*int32)(unsafe.Add(a, uint32(dc+fv)))
	*(*int32)(unsafe.Add(a, uint32(bp+fv))) = qY
	ix = 20
	qZ = *(*int32)(unsafe.Add(a, uint32(dc+ix)))
	*(*int32)(unsafe.Add(a, uint32(bp+ix))) = qZ
	iy = 24
	q0 = *(*int32)(unsafe.Add(a, uint32(dc+iy)))
	*(*int32)(unsafe.Add(a, uint32(bp+iy))) = q0
	iz = 28
	q1 = *(*int32)(unsafe.Add(a, uint32(dc+iz)))
	*(*int32)(unsafe.Add(a, uint32(bp+iz))) = q1
	dd = iw + 4
	if C&-4 != dd {
		db = db + fv
		iw = dd
		goto dW
	}
	if iu == 0 {
		fz = bp
		de = dd
		goto K
	}
	fw = dd
	goto dJ
dL:
	ll = ex * 1000000000
	ln = ex
	hh = ll
	lo = ll
	goto dM
dN:
	iI = W
	goto dO
dP:
	iK = iJ
	goto dQ
dS:
	iS = bq + (J - 1)
	df = iP + iO
	fD = aL << 2
	iT = iO + fD
	iU = iR
	dg = fD
	dh = fA
	fE = fC
dX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aL) < uint32(k) {
		goto dY
	}
	lp = 0
dZ:
	ey = lp + base.I64_extend_i32_u(iU)*1000000000
	if ey == lo {
		goto d0
	}
	if uint64(ey) < uint64(hh) {
		fJ = dg
		fK = dh
		goto O
	}
	q4 = *(*int32)(unsafe.Add(a, uint32(df)))
	lq = base.I64_div_u_s(ey, hh)
	*(*int32)(unsafe.Add(a, uint32(df))) = q4 + base.I32_wrap_i64(lq)
	fL = dg
	fM = dh
	hi = lq
	bs = iS
P:
	if uint32(k) <= uint32(bs) {
		by = f
		bz = e
		bA = l
		bB = d
		bC = bs
		bD = fL
		bE = fM
		bF = g
		bG = fE
		bH = k
		bI = c
		bJ = i
		bK = j
		goto r
	}
	iZ = iK
	bt = e + iL + bs<<2
	fN = J<<(uint(iN)%32) + d + 12
	i0 = 0
d1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ah = int64(*(*uint32)(unsafe.Add(a, uint32(fN))))
	ez = hi * Ah
	if uint64(ez) < 1000000000 {
		goto d2
	}
	ls = base.I64_div_u_s(ez, int64(1000000000))
	eA = ls&4294967295*-1000000000 + ez
	fO = base.I32_wrap_i64(ls)
d3:
	fP = *(*int32)(unsafe.Add(a, uint32(bt)))
	dj = fP - base.I32_wrap_i64(eA)
	q6 = base.B2i32(uint64(base.I64_extend_i32_u(fP)) < uint64(eA))
	if uint64(base.I64_extend_i32_u(fP)) < uint64(eA) {
		goto d4
	}
	i1 = dj
d5:
	*(*int32)(unsafe.Add(a, uint32(bt))) = i1
	dk = i0 + q6 + fO
	if dk == 0 {
		goto d6
	}
	i2 = bt - 4
	dl = *(*int32)(unsafe.Add(a, uint32(i2)))
	i3 = dl - dk
	q7 = base.B2i32(uint32(dl) < uint32(dk))
	if uint32(dl) < uint32(dk) {
		goto d7
	}
	i4 = i3
d8:
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4
	fQ = dl
	fR = q7
d9:
	i5 = 4
	i6 = fN - i5
	fS = bt - i5
	i7 = iZ - 1
	if i7 != 0 {
		iZ = i7
		bt = fS
		fN = i6
		i0 = fR
		goto d1
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = q8 - fR
	i8 = *(*int32)(unsafe.Add(a, uint32(iQ)))
	if i8 != 0 {
		iU = i8
		dg = i6
		dh = fQ
		fE = dj
		goto dX
	}
	fT = fQ
	fU = dj
	goto dT
O:
	if uint32(W) <= uint32(aL) {
		fV = fJ
		fW = fK
		fX = fE
		goto N
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(iT)))
	lr = base.I64_div_u_s(ey, ln)
	*(*int32)(unsafe.Add(a, uint32(iT))) = q5 + base.I32_wrap_i64(lr)
	fL = fJ
	fM = fK
	hi = lr
	bs = bq + J
	goto P
dY:
	Ag = int64(*(*uint32)(unsafe.Add(a, uint32(fD+iH))))
	lp = Ag
	goto dZ
d0:
	if uint32(J) < 3 {
		fH = dg
		fI = dh
		goto Q
	}
	fF = d + iM
	br = fB
	di = J - iN
ea:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iV = *(*int32)(unsafe.Add(a, uint32(br)))
	iW = *(*int32)(unsafe.Add(a, uint32(fF)))
	if uint32(iV) < uint32(iW) {
		fJ = br
		fK = di
		goto O
	}
	if uint32(iW) < uint32(iV) {
		fH = br
		fI = di
		goto Q
	}
	iX = 4
	iY = br + iX
	fG = di - 1
	if fG != 0 {
		fF = fF + iX
		br = iY
		di = fG
		goto ea
	}
	fH = iY
	fI = fG
Q:
	q3 = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(df))) = q3 + 1
	fL = fH
	fM = fI
	hi = 1
	bs = iS
	goto P
d2:
	eA = ez
	fO = 0
	goto d3
d4:
	i1 = dj + 1000000000
	goto d5
d6:
	fQ = fO
	fR = 0
	goto d9
d7:
	i4 = i3 + 1000000000
	goto d8
dU:
	fY = 2
	goto dV
a8:
	ja = 1
	m.StepsLeft = b - 1
	rb = Fn531(m, f, ja)
	a = m.M
	b = m.StepsLeft
	rc = m.G1
	if rc == ja {
		p = f
		q = e
		r = l
		s = d
		t = fZ
		u = aM
		v = aN
		w = aO
		x = k
		y = c
		z = i
		A = j
		B = 9
		goto a
	}
	aP = rb
	goto a9
ba:
	if aP == 0 {
		K = c
		goto b
	}
	re = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dm = 0 - re
	goto bb
bc:
	m.StepsLeft = b - 1
	rg = Fn531(m, f, dm)
	a = m.M
	b = m.StepsLeft
	rh = m.G1
	if rh == 1 {
		p = f
		q = e
		r = l
		s = dm
		t = aP
		u = aM
		v = aN
		w = aO
		x = k
		y = c
		z = i
		A = j
		B = 10
		goto a
	}
	dn = rg
	goto bd
be:
	rj = base.B2i32(dn == 0)
	if dn == 0 {
		K = c
		goto b
	}
	do = rj
	goto bf
bg:
	bu = 0
	rl = m.G1
	if rl == 2 {
		goto eb
	}
	n = f
	jb = bu
	jc = bu
	jd = bu
ec:
	ru = m.G1
	if ru == 2 {
		goto ed
	}
	je = bu
ee:
	rB = m.G1
	if rB == 0 {
		goto ef
	}
	bv = bu
	f0 = jb
eg:
	rC = m.G1
	if rC == 0 {
		goto eh
	}
	jh = bv
	ji = f0
	dq = jc
	f1 = jd
ei:
	rE = m.G1
	if rE == 0 {
		goto ej
	}
	dt = ji
	du = f1
ek:
	rH = m.G1
	jl = 0
	if base.B2i32(rH == jl)|base.B2i32(je == jl) != 0 {
		goto el
	}
	jm = dt
em:
	rK = m.G1
	if rK == 0 {
		goto en
	}
	jo = du
eo:
	rM = m.G1
	if rM == 0 {
		goto ep
	}
R:
	rN = m.G1
	if rN == 0 {
		goto eq
	}
d:
	rX = m.G1
	if rX == 1 {
		p = f
		q = e
		r = l
		s = do
		t = aP
		u = aM
		v = aN
		w = aO
		x = k
		y = c
		z = i
		A = j
		B = 11
		goto a
	}
	goto bh
eb:
	rm = m.G2
	rn = m.G2
	ro = *(*int32)(unsafe.Add(a, uint32(rn)))
	*(*int32)(unsafe.Add(a, uint32(rm))) = ro - 16
	rp = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(rp)))
	rq = *(*int32)(unsafe.Add(a, uint32(dp)))
	rr = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	rs = *(*int32)(unsafe.Add(a, uint32(dp)+8))
	rt = *(*int32)(unsafe.Add(a, uint32(dp)+12))
	n = rq
	jb = rr
	jc = rt
	jd = rs
	goto ec
er:
	rO = m.G2
	rP = *(*int32)(unsafe.Add(a, uint32(rO)))
	*(*int32)(unsafe.Add(a, uint32(rP))) = 0
	rQ = m.G2
	rR = m.G2
	rS = *(*int32)(unsafe.Add(a, uint32(rR)))
	*(*int32)(unsafe.Add(a, uint32(rQ))) = rS + 4
	rT = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(rT)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = n
	*(*int32)(unsafe.Add(a, uint32(dv)+4)) = dt
	*(*int32)(unsafe.Add(a, uint32(dv)+8)) = du
	*(*int32)(unsafe.Add(a, uint32(dv)+12)) = dq
	rU = m.G2
	rV = m.G2
	rW = *(*int32)(unsafe.Add(a, uint32(rV)))
	*(*int32)(unsafe.Add(a, uint32(rU))) = rW + 16
	goto d
ed:
	rv = m.G2
	rw = m.G2
	rx = *(*int32)(unsafe.Add(a, uint32(rw)))
	*(*int32)(unsafe.Add(a, uint32(rv))) = rx - 4
	ry = m.G2
	rz = *(*int32)(unsafe.Add(a, uint32(ry)))
	rA = *(*int32)(unsafe.Add(a, uint32(rz)))
	je = rA
	goto ee
ef:
	jf = int32(*(*uint16)(unsafe.Add(a, uint32(n)+12)))
	bv = jf
	f0 = base.B2i32(3 < uint32(jf))
	goto eg
eh:
	if base.B2i32(f0 == 0)&base.B2i32(bv != 2) != 0 {
		goto R
	}
	jg = bv - 65533
	switch jg {
	case 0, 2:
		goto R
	default:
	}
	rD = *(*int32)(unsafe.Add(a, uint32(n)+4))
	jh = rD
	ji = jg
	dq = n + 16
	f1 = base.I32_extend16_s(bv)
	goto ei
ej:
	dr = jh
es:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dr == 0 {
		jo = f1
		goto eo
	}
	f2 = dr - 1
	rF = *(*int32)(unsafe.Add(a, uint32(dq+f2<<2)))
	if rF == 0 {
		dr = f2
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = dr
	jj = 1
	jk = n + 12
et:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ds = jj - 1
	f3 = jk + 4
	rG = *(*int32)(unsafe.Add(a, uint32(f3)))
	if rG == 0 {
		jj = ds
		jk = f3
		goto et
	}
	if ds == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = f2 + ds + 1
	dt = ds
	du = f3
	goto ek
el:
	m.StepsLeft = b - 1
	rI = Fn531(m, n, dt)
	a = m.M
	b = m.StepsLeft
	rJ = m.G1
	if rJ == 1 {
		goto er
	}
	jm = rI
	goto em
en:
	if jm == 0 {
		goto d
	}
	rL = *(*int32)(unsafe.Add(a, uint32(n)+4))
	jn = rL << 2
	if jn == 0 {
		goto d
	}
	base.MemoryCopy(m, dq, du, jn)
	goto d
ep:
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = 1
	jp = 0
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = jp
	if jo <= jp {
		goto eu
	}
	jq = 1
ev:
	*(*uint16)(unsafe.Add(a, uint32(n)+12)) = uint16(jq)
	goto d
eu:
	jq = -1
	goto ev
eq:
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 0
	goto d
bi:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k
	rZ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = rZ
	r0 = int32(*(*int16)(unsafe.Add(a, uint32(l)+12)))
	if 0 < r0 {
		goto ew
	}
	f4 = -2
ex:
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(f4)
	f5 = f4
	goto bj
ew:
	f4 = 2
	goto ex
bk:
	bw = 0
	r2 = m.G1
	if r2 == 2 {
		goto ey
	}
	o = e
	jr = bw
	js = bw
	jt = bw
ez:
	sb = m.G1
	if sb == 2 {
		goto eA
	}
	ju = bw
eB:
	si = m.G1
	if si == 0 {
		goto eC
	}
	bx = bw
	f6 = jr
eD:
	sj = m.G1
	if sj == 0 {
		goto eE
	}
	jx = bx
	jy = f6
	dx = js
	f7 = jt
eF:
	sl = m.G1
	if sl == 0 {
		goto eG
	}
	dA = jy
	dB = f7
eH:
	so = m.G1
	jB = 0
	if base.B2i32(so == jB)|base.B2i32(ju == jB) != 0 {
		goto eI
	}
	jC = dA
eJ:
	sr = m.G1
	if sr == 0 {
		goto eK
	}
	jE = dB
eL:
	st = m.G1
	if st == 0 {
		goto eM
	}
S:
	su = m.G1
	if su == 0 {
		goto eN
	}
e:
	sE = m.G1
	if sE == 1 {
		p = f5
		q = e
		r = l
		s = do
		t = aP
		u = aM
		v = aN
		w = aO
		x = k
		y = c
		z = i
		A = j
		B = 12
		goto a
	}
	goto bl
ey:
	r3 = m.G2
	r4 = m.G2
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)))
	*(*int32)(unsafe.Add(a, uint32(r3))) = r5 - 16
	r6 = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(r6)))
	r7 = *(*int32)(unsafe.Add(a, uint32(dw)))
	r8 = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	r9 = *(*int32)(unsafe.Add(a, uint32(dw)+8))
	sa = *(*int32)(unsafe.Add(a, uint32(dw)+12))
	o = r7
	jr = r8
	js = sa
	jt = r9
	goto ez
eO:
	sv = m.G2
	sw = *(*int32)(unsafe.Add(a, uint32(sv)))
	*(*int32)(unsafe.Add(a, uint32(sw))) = 0
	sx = m.G2
	sy = m.G2
	sz = *(*int32)(unsafe.Add(a, uint32(sy)))
	*(*int32)(unsafe.Add(a, uint32(sx))) = sz + 4
	sA = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(sA)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = o
	*(*int32)(unsafe.Add(a, uint32(dC)+4)) = dA
	*(*int32)(unsafe.Add(a, uint32(dC)+8)) = dB
	*(*int32)(unsafe.Add(a, uint32(dC)+12)) = dx
	sB = m.G2
	sC = m.G2
	sD = *(*int32)(unsafe.Add(a, uint32(sC)))
	*(*int32)(unsafe.Add(a, uint32(sB))) = sD + 16
	goto e
eA:
	sc = m.G2
	sd = m.G2
	se = *(*int32)(unsafe.Add(a, uint32(sd)))
	*(*int32)(unsafe.Add(a, uint32(sc))) = se - 4
	sf = m.G2
	sg = *(*int32)(unsafe.Add(a, uint32(sf)))
	sh = *(*int32)(unsafe.Add(a, uint32(sg)))
	ju = sh
	goto eB
eC:
	jv = int32(*(*uint16)(unsafe.Add(a, uint32(o)+12)))
	bx = jv
	f6 = base.B2i32(3 < uint32(jv))
	goto eD
eE:
	if base.B2i32(f6 == 0)&base.B2i32(bx != 2) != 0 {
		goto S
	}
	jw = bx - 65533
	switch jw {
	case 0, 2:
		goto S
	default:
	}
	sk = *(*int32)(unsafe.Add(a, uint32(o)+4))
	jx = sk
	jy = jw
	dx = o + 16
	f7 = base.I32_extend16_s(bx)
	goto eF
eG:
	dy = jx
eP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dy == 0 {
		jE = f7
		goto eL
	}
	f8 = dy - 1
	sm = *(*int32)(unsafe.Add(a, uint32(dx+f8<<2)))
	if sm == 0 {
		dy = f8
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = dy
	jz = 1
	jA = o + 12
eQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dz = jz - 1
	f9 = jA + 4
	sn = *(*int32)(unsafe.Add(a, uint32(f9)))
	if sn == 0 {
		jz = dz
		jA = f9
		goto eQ
	}
	if dz == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = f8 + dz + 1
	dA = dz
	dB = f9
	goto eH
eI:
	m.StepsLeft = b - 1
	sp = Fn531(m, o, dA)
	a = m.M
	b = m.StepsLeft
	sq = m.G1
	if sq == 1 {
		goto eO
	}
	jC = sp
	goto eJ
eK:
	if jC == 0 {
		goto e
	}
	ss = *(*int32)(unsafe.Add(a, uint32(o)+4))
	jD = ss << 2
	if jD == 0 {
		goto e
	}
	base.MemoryCopy(m, dx, dB, jD)
	goto e
eM:
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = 1
	jF = 0
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = jF
	if jE <= jF {
		goto eR
	}
	jG = 1
eS:
	*(*uint16)(unsafe.Add(a, uint32(o)+12)) = uint16(jG)
	goto e
eR:
	jG = -1
	goto eS
eN:
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 0
	goto e
bm:
	m.StepsLeft = b - 1
	Fn4013(m, 16955090, 0)
	a = m.M
	b = m.StepsLeft
	sH = m.G1
	if sH == 1 {
		p = by
		q = bz
		r = bA
		s = bB
		t = bC
		u = bD
		v = bE
		w = bG
		x = bH
		y = bI
		z = bJ
		A = bK
		B = 13
		goto a
	}
	goto bn
bo:
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	sK = 65535
	*(*uint16)(unsafe.Add(a, uint32(ga)+12)) = uint16(sK)
	K = gb
	goto b
bs:
	j0 = 0
	sM = m.G1
	if sM == 2 {
		goto eT
	}
	gh = gc
	gi = gd
	gj = gf
	j1 = j0
	dD = ge
eU:
	sW = m.G1
	if sW == 2 {
		goto eV
	}
	P = j0
eW:
	s3 = m.G1
	if s3 == 0 {
		goto eX
	}
	dE = gh
	bM = gi
	aR = gj
	al = j1
eY:
	s9 = m.G1
	j4 = 0
	if base.B2i32(s9 == j4)|base.B2i32(P == j4) != 0 {
		goto eZ
	}
	D = dD
e0:
	tK = m.G1
	if tK != 0 {
		goto e1
	}
	dH = base.B2i32(D != 2)
e2:
	tL = m.G1
	if tL == 0 {
		goto e3
	}
	dI = dH
	bO = bM
e4:
	tQ = m.G1
	if base.B2i32(tQ == 0)|base.B2i32(P == 1) != 0 {
		goto e5
	}
	gv = dI
e6:
	uF = m.G1
	if uF == 0 {
		gy = gv
		gz = bO
		bW = aR
		goto T
	}
	kn = gv
	dR = bO
e7:
	uG = m.G1
	if uG == 0 {
		goto e8
	}
	gx = kn
e9:
	uH = m.G1
	if base.B2i32(uH == 0)|base.B2i32(P == 2) != 0 {
		goto fa
	}
	ku = aR
fb:
	gy = gx
	gz = dR
	bW = ku
T:
	vb = m.G1
	if vb == 0 {
		goto fc
	}
	dT = gy
	bX = gz
fd:
	vg = m.G1
	if base.B2i32(vg == 0)|base.B2i32(P == 3) != 0 {
		goto fe
	}
	aU = bW
ff:
	vR = m.G1
	if vR != 0 {
		goto fg
	}
	dW = base.B2i32(aU != 2)
fh:
	vS = m.G1
	if vS == 0 {
		goto fi
	}
	dX = dW
	bZ = bX
fj:
	vX = m.G1
	if base.B2i32(vX == 0)|base.B2i32(P == 4) != 0 {
		goto fk
	}
	gK = dX
fl:
	wM = m.G1
	if wM == 0 {
		kU = gK
		kV = bZ
		b8 = 3
		goto fm
	}
	gL = gK
	gM = bZ
fn:
	wN = m.G1
	if base.B2i32(wN == 0)|base.B2i32(P == 5) != 0 {
		goto fo
	}
	kT = aU
fp:
	kU = gL
	kV = gM
	b8 = kT
fm:
	xv = m.G1
	if xv == 0 {
		goto fq
	}
	ed = kU
	ee = kV
fr:
	xB = m.G1
	if base.B2i32(xB == 0)|base.B2i32(P == 6) != 0 {
		goto fs
	}
	k5 = ed
ft:
	yq = m.G1
	if yq == 0 {
		goto fu
	}
	en = k5
	eo = ee
fv:
	yv = m.G1
	if base.B2i32(yv == 0)|base.B2i32(P == 7) != 0 {
		goto fw
	}
	lf = en
fx:
	zk = m.G1
	if zk == 0 {
		goto fy
	}
	g7 = lf
	g8 = eo
fz:
	zl = m.G1
	if base.B2i32(zl == 0)|base.B2i32(P == 8) != 0 {
		goto fA
	}
fB:
	zU = m.G1
	if zU == 0 {
		goto fC
	}
U:
	z4 = m.G1
	if z4 == 1 {
		p = gc
		q = gd
		r = ge
		s = gf
		t = jS
		u = jT
		v = jU
		w = jW
		x = jX
		y = gg
		z = jY
		A = jZ
		B = 14
		goto a
	}
	goto bt
eT:
	sN = m.G2
	sO = m.G2
	sP = *(*int32)(unsafe.Add(a, uint32(sO)))
	*(*int32)(unsafe.Add(a, uint32(sN))) = sP - 20
	sQ = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(sQ)))
	sR = *(*int32)(unsafe.Add(a, uint32(bL)))
	sS = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	sT = *(*int32)(unsafe.Add(a, uint32(bL)+16))
	sU = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	sV = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	gh = sR
	gi = sU
	gj = sV
	j1 = sT
	dD = sS
	goto eU
c:
	zV = m.G2
	zW = *(*int32)(unsafe.Add(a, uint32(zV)))
	*(*int32)(unsafe.Add(a, uint32(zW))) = ab
	zX = m.G2
	zY = m.G2
	zZ = *(*int32)(unsafe.Add(a, uint32(zY)))
	*(*int32)(unsafe.Add(a, uint32(zX))) = zZ + 4
	z0 = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(z0)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = X
	*(*int32)(unsafe.Add(a, uint32(cn)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(cn)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(cn)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(cn)+16)) = al
	z1 = m.G2
	z2 = m.G2
	z3 = *(*int32)(unsafe.Add(a, uint32(z2)))
	*(*int32)(unsafe.Add(a, uint32(z1))) = z3 + 20
	goto U
eV:
	sX = m.G2
	sY = m.G2
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)))
	*(*int32)(unsafe.Add(a, uint32(sX))) = sZ - 4
	s0 = m.G2
	s1 = *(*int32)(unsafe.Add(a, uint32(s0)))
	s2 = *(*int32)(unsafe.Add(a, uint32(s1)))
	P = s2
	goto eW
eX:
	s4 = m.G0
	aQ = s4 - 32
	m.G0 = aQ
	*(*int32)(unsafe.Add(a, uint32(aQ)+28)) = gj
	*(*int32)(unsafe.Add(a, uint32(aQ)+24)) = dD
	*(*int32)(unsafe.Add(a, uint32(aQ)+20)) = gi
	*(*int32)(unsafe.Add(a, uint32(aQ)+16)) = gh
	s5 = m.G0
	j2 = 16
	gk = s5 - j2
	m.G0 = gk
	j3 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(gk)+12)) = j3
	s6 = *(*int32)(unsafe.Add(a, uint32(j3+28)))
	s7 = *(*int32)(unsafe.Add(a, uint32(s6+8)))
	m.G0 = gk + j2
	s8 = *(*int32)(unsafe.Add(a, _consts[4]))
	dE = s7
	bM = s8
	aR = 0
	al = aQ
	goto eY
eZ:
	j5 = 0
	ta = m.G1
	if ta == 2 {
		goto fD
	}
	dF = dE
	dG = bM
	j6 = j5
fE:
	ti = m.G1
	if ti == 2 {
		goto fF
	}
	j7 = j5
fG:
	tp = m.G1
	if tp == 0 {
		goto fH
	}
	bN = j6
fI:
	tr = m.G1
	j9 = 0
	if base.B2i32(tr == j9)|base.B2i32(j7 == j9) != 0 {
		goto fJ
	}
	gm = dF
fK:
	tu = m.G1
	if tu == 0 {
		goto fL
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	tJ = m.G1
	if tJ == 1 {
		X = dE
		Y = bM
		Z = aR
		aa = dD
		ab = 0
		goto c
	}
	D = kc
	goto e0
fD:
	tb = m.G2
	tc = m.G2
	td = *(*int32)(unsafe.Add(a, uint32(tc)))
	*(*int32)(unsafe.Add(a, uint32(tb))) = td - 12
	te = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(te)))
	tf = *(*int32)(unsafe.Add(a, uint32(gl)))
	tg = *(*int32)(unsafe.Add(a, uint32(gl)+4))
	th = *(*int32)(unsafe.Add(a, uint32(gl)+8))
	dF = tf
	dG = tg
	j6 = th
	goto fE
fM:
	tA = m.G2
	tB = *(*int32)(unsafe.Add(a, uint32(tA)))
	*(*int32)(unsafe.Add(a, uint32(tB))) = 0
	tC = m.G2
	tD = m.G2
	tE = *(*int32)(unsafe.Add(a, uint32(tD)))
	*(*int32)(unsafe.Add(a, uint32(tC))) = tE + 4
	tF = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(tF)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = dF
	*(*int32)(unsafe.Add(a, uint32(gp)+4)) = dG
	*(*int32)(unsafe.Add(a, uint32(gp)+8)) = bN
	tG = m.G2
	tH = m.G2
	tI = *(*int32)(unsafe.Add(a, uint32(tH)))
	*(*int32)(unsafe.Add(a, uint32(tG))) = tI + 12
	kc = 0
	goto V
fF:
	tj = m.G2
	tk = m.G2
	tl = *(*int32)(unsafe.Add(a, uint32(tk)))
	*(*int32)(unsafe.Add(a, uint32(tj))) = tl - 4
	tm = m.G2
	tn = *(*int32)(unsafe.Add(a, uint32(tm)))
	to = *(*int32)(unsafe.Add(a, uint32(tn)))
	j7 = to
	goto fG
fH:
	tq = m.G0
	j8 = tq - 16
	m.G0 = j8
	bN = j8
	goto fI
fJ:
	m.StepsLeft = b - 1
	ts = Fn4021(m, dF, 18089328)
	a = m.M
	b = m.StepsLeft
	tt = m.G1
	if tt == 1 {
		goto fM
	}
	gm = ts
	goto fK
fL:
	if dG == 3249 {
		goto fN
	}
	tx = *(*int32)(unsafe.Add(a, uint32(gm+24)))
	ka = *(*int32)(unsafe.Add(a, uint32(tx+48)))
	if ka == 0 {
		gn = 2
		goto W
	}
	m.StepsLeft = b - 1
	ty = Fn7974(m, ka, dG, bN+12)
	a = m.M
	b = m.StepsLeft
	tz = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	if ty != 0 {
		goto fO
	}
	kb = 2
fP:
	gn = kb
W:
	m.G0 = bN + 16
	kc = gn
	goto V
fN:
	tv = *(*int32)(unsafe.Add(a, uint32(gm+24)))
	tw = *(*int32)(unsafe.Add(a, uint32(tv+52)))
	gn = tw
	goto W
fO:
	kb = tz
	goto fP
e1:
	dH = dE
	goto e2
e3:
	if dH != 0 {
		kn = dH
		dR = bM
		goto e7
	}
	tM = m.G0
	kd = 16
	gq = tM - kd
	m.G0 = gq
	ke = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(gq)+12)) = ke
	tN = *(*int32)(unsafe.Add(a, uint32(ke+28)))
	tO = *(*int32)(unsafe.Add(a, uint32(tN+8)))
	m.G0 = gq + kd
	tP = *(*int32)(unsafe.Add(a, _consts[4]))
	dI = tO
	bO = tP
	goto e4
e5:
	gr = 0
	tR = m.G1
	if tR == 2 {
		goto fQ
	}
	Q = dI
	bQ = bO
	am = 1
	kf = gr
	aS = gr
fR:
	t1 = m.G1
	if t1 == 2 {
		goto fS
	}
	bR = gr
fT:
	t8 = m.G1
	if t8 != 0 {
		goto fU
	}
	bS = base.B2i32(Q == 0)
fV:
	t9 = m.G1
	if t9 == 0 {
		goto fW
	}
	gt = bS
fX:
	ub = m.G1
	kg = 0
	if base.B2i32(ub == kg)|base.B2i32(bR == kg) != 0 {
		goto fY
	}
	aT = gt
fZ:
	ue = m.G1
	if ue == 0 {
		goto f0
	}
	an = Q
	bT = aS
f1:
	ug = m.G1
	if ug|bT == 0 {
		goto f2
	}
	ui = m.G1
	if an != 0 {
		goto f3
	}
	ki = 1
f4:
	if ki != 0 {
		goto f5
	}
	dJ = an
f6:
	uo = m.G1
	if base.B2i32(uo == 0)|base.B2i32(bR == 2) != 0 {
		goto f7
	}
	kk = dJ
f8:
	kl = kk
f9:
	ur = m.G1
	if ur == 0 {
		goto ga
	}
	bU = kl
	dK = aT
	dL = bT
w:
	us = m.G1
	if base.B2i32(us == 0)|base.B2i32(bR == 3) != 0 {
		goto gb
	}
gc:
	uu = m.G1
	if uu == 0 {
		goto gd
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	km = 1
	uE = m.G1
	if uE == km {
		X = dI
		Y = bO
		Z = aR
		aa = D
		ab = km
		goto c
	}
	gv = dQ
	goto e6
fQ:
	tS = m.G2
	tT = m.G2
	tU = *(*int32)(unsafe.Add(a, uint32(tT)))
	*(*int32)(unsafe.Add(a, uint32(tS))) = tU - 20
	tV = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(tV)))
	tW = *(*int32)(unsafe.Add(a, uint32(bP)))
	tX = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	tY = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	tZ = *(*int32)(unsafe.Add(a, uint32(bP)+16))
	t0 = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	Q = tW
	bQ = t0
	am = tX
	kf = tY
	aS = tZ
	goto fR
k:
	uv = m.G2
	uw = *(*int32)(unsafe.Add(a, uint32(uv)))
	*(*int32)(unsafe.Add(a, uint32(uw))) = dP
	ux = m.G2
	uy = m.G2
	uz = *(*int32)(unsafe.Add(a, uint32(uy)))
	*(*int32)(unsafe.Add(a, uint32(ux))) = uz + 4
	uA = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(uA)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = dM
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = bQ
	*(*int32)(unsafe.Add(a, uint32(bV)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(bV)+12)) = dN
	*(*int32)(unsafe.Add(a, uint32(bV)+16)) = dO
	uB = m.G2
	uC = m.G2
	uD = *(*int32)(unsafe.Add(a, uint32(uC)))
	*(*int32)(unsafe.Add(a, uint32(uB))) = uD + 20
	dQ = 0
	goto j
fS:
	t2 = m.G2
	t3 = m.G2
	t4 = *(*int32)(unsafe.Add(a, uint32(t3)))
	*(*int32)(unsafe.Add(a, uint32(t2))) = t4 - 4
	t5 = m.G2
	t6 = *(*int32)(unsafe.Add(a, uint32(t5)))
	t7 = *(*int32)(unsafe.Add(a, uint32(t6)))
	bR = t7
	goto fT
fU:
	bS = kf
	goto fV
fW:
	if bS != 0 {
		bU = Q
		dK = bS
		dL = aS
		goto w
	}
	if Q&3 != 0 {
		bU = Q
		dK = bS
		dL = aS
		goto w
	}
	ua = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+1)))
	gs = ua & 8
	if gs != 0 {
		bU = Q
		dK = gs
		dL = aS
		goto w
	}
	gt = gs
	goto fX
fY:
	m.StepsLeft = b - 1
	uc = Fn4021(m, Q, 18089328)
	a = m.M
	b = m.StepsLeft
	ud = m.G1
	if ud == 1 {
		dM = Q
		dN = gt
		dO = aS
		dP = 0
		goto k
	}
	aT = uc
	goto fZ
f0:
	kh = *(*int32)(unsafe.Add(a, uint32(aT+24)))
	if bQ != 3249 {
		uf = *(*int32)(unsafe.Add(a, uint32(kh+48)))
		an = uf
		bT = base.B2i32(am != 2)
		goto f1
	}
	*(*int32)(unsafe.Add(a, uint32(kh+52))) = am
	dQ = am
	goto j
f2:
	if an == 0 {
		kl = an
		goto f9
	}
	m.StepsLeft = b - 1
	uh = Fn7977(m, an, bQ)
	a = m.M
	b = m.StepsLeft
	dQ = am
	goto j
f3:
	ki = ui
	goto f4
f5:
	uj = m.G1
	if base.B2i32(uj == 0)|base.B2i32(bR == 1) != 0 {
		goto ge
	}
	gu = an
gf:
	um = m.G1
	if um == 0 {
		goto gg
	}
gh:
	dJ = gu
	goto f6
ge:
	m.StepsLeft = b - 1
	uk = Fn7969(m, 0)
	a = m.M
	b = m.StepsLeft
	kj = 1
	ul = m.G1
	if ul == kj {
		dM = an
		dN = aT
		dO = bT
		dP = kj
		goto k
	}
	gu = uk
	goto gf
gg:
	un = *(*int32)(unsafe.Add(a, uint32(aT+24)))
	*(*int32)(unsafe.Add(a, uint32(un+48))) = gu
	goto gh
f7:
	m.StepsLeft = b - 1
	up = Fn7975(m, dJ, bQ, am)
	a = m.M
	b = m.StepsLeft
	uq = m.G1
	if uq == 1 {
		dM = dJ
		dN = aT
		dO = bT
		dP = 2
		goto k
	}
	kk = up
	goto f8
ga:
	dQ = am
	goto j
gb:
	m.StepsLeft = b - 1
	Fn4102(m, bU)
	a = m.M
	b = m.StepsLeft
	ut = m.G1
	if ut == 1 {
		dM = bU
		dN = dK
		dO = dL
		dP = 3
		goto k
	}
	goto gc
gd:
	base.Wasm_trap_unreachable()
	for {
	}
e8:
	ko = 0
	gw = base.B2i32(D&1 == ko)
	if gw != ko {
		gx = gw
		goto e9
	}
	gy = gw
	gz = dR
	bW = D >> 1
	goto T
fa:
	uI = m.G1
	if uI == 2 {
		goto gi
	}
	dS = D
gj:
	uP = m.G1
	uQ = m.G1
	if uQ == 2 {
		goto gk
	}
	kp = 0
gl:
	if base.B2i32(uP == 0)|base.B2i32(kp == 0) != 0 {
		goto gm
	}
	kr = dS
gn:
	uZ = m.G1
	if uZ == 0 {
		goto gp
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	va = m.G1
	if va == 1 {
		X = gx
		Y = dR
		Z = aR
		aa = D
		ab = 2
		goto c
	}
	ku = kt
	goto fb
gi:
	uJ = m.G2
	uK = m.G2
	uL = *(*int32)(unsafe.Add(a, uint32(uK)))
	*(*int32)(unsafe.Add(a, uint32(uJ))) = uL - 4
	uM = m.G2
	uN = *(*int32)(unsafe.Add(a, uint32(uM)))
	uO = *(*int32)(unsafe.Add(a, uint32(uN)))
	dS = uO
	goto gj
gq:
	u0 = m.G2
	u1 = *(*int32)(unsafe.Add(a, uint32(u0)))
	*(*int32)(unsafe.Add(a, uint32(u1))) = kq
	u2 = m.G2
	u3 = m.G2
	u4 = *(*int32)(unsafe.Add(a, uint32(u3)))
	ks = 4
	*(*int32)(unsafe.Add(a, uint32(u2))) = u4 + ks
	u5 = m.G2
	u6 = *(*int32)(unsafe.Add(a, uint32(u5)))
	*(*int32)(unsafe.Add(a, uint32(u6))) = dS
	u7 = m.G2
	u8 = m.G2
	u9 = *(*int32)(unsafe.Add(a, uint32(u8)))
	*(*int32)(unsafe.Add(a, uint32(u7))) = u9 + ks
	kt = 0
	goto X
gk:
	uR = m.G2
	uS = m.G2
	uT = *(*int32)(unsafe.Add(a, uint32(uS)))
	*(*int32)(unsafe.Add(a, uint32(uR))) = uT - 4
	uU = m.G2
	uV = *(*int32)(unsafe.Add(a, uint32(uU)))
	uW = *(*int32)(unsafe.Add(a, uint32(uV)))
	kp = uW
	goto gl
gm:
	kq = 0
	m.StepsLeft = b - 1
	uX = Fn5926(m, dS, kq)
	a = m.M
	b = m.StepsLeft
	uY = m.G1
	if uY == 1 {
		goto gq
	}
	kr = uX
	goto gn
gp:
	kt = kr
	goto X
fc:
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = bW
	vc = m.G0
	kv = 16
	gA = vc - kv
	m.G0 = gA
	kw = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(gA)+12)) = kw
	vd = *(*int32)(unsafe.Add(a, uint32(kw+28)))
	ve = *(*int32)(unsafe.Add(a, uint32(vd+8)))
	m.G0 = gA + kv
	vf = *(*int32)(unsafe.Add(a, _consts[5]))
	dT = ve
	bX = vf
	goto fd
fe:
	kx = 0
	vh = m.G1
	if vh == 2 {
		goto gr
	}
	dU = dT
	dV = bX
	ky = kx
gs:
	vp = m.G1
	if vp == 2 {
		goto gt
	}
	kz = kx
gu:
	vw = m.G1
	if vw == 0 {
		goto gv
	}
	bY = ky
gw:
	vy = m.G1
	kB = 0
	if base.B2i32(vy == kB)|base.B2i32(kz == kB) != 0 {
		goto gx
	}
	gC = dU
gy:
	vB = m.G1
	if vB == 0 {
		goto gz
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	vQ = m.G1
	if vQ == 1 {
		X = dT
		Y = bX
		Z = bW
		aa = D
		ab = 3
		goto c
	}
	aU = kE
	goto ff
gr:
	vi = m.G2
	vj = m.G2
	vk = *(*int32)(unsafe.Add(a, uint32(vj)))
	*(*int32)(unsafe.Add(a, uint32(vi))) = vk - 12
	vl = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(vl)))
	vm = *(*int32)(unsafe.Add(a, uint32(gB)))
	vn = *(*int32)(unsafe.Add(a, uint32(gB)+4))
	vo = *(*int32)(unsafe.Add(a, uint32(gB)+8))
	dU = vm
	dV = vn
	ky = vo
	goto gs
gA:
	vH = m.G2
	vI = *(*int32)(unsafe.Add(a, uint32(vH)))
	*(*int32)(unsafe.Add(a, uint32(vI))) = 0
	vJ = m.G2
	vK = m.G2
	vL = *(*int32)(unsafe.Add(a, uint32(vK)))
	*(*int32)(unsafe.Add(a, uint32(vJ))) = vL + 4
	vM = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(vM)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = dU
	*(*int32)(unsafe.Add(a, uint32(gE)+4)) = dV
	*(*int32)(unsafe.Add(a, uint32(gE)+8)) = bY
	vN = m.G2
	vO = m.G2
	vP = *(*int32)(unsafe.Add(a, uint32(vO)))
	*(*int32)(unsafe.Add(a, uint32(vN))) = vP + 12
	kE = 0
	goto Y
gt:
	vq = m.G2
	vr = m.G2
	vs = *(*int32)(unsafe.Add(a, uint32(vr)))
	*(*int32)(unsafe.Add(a, uint32(vq))) = vs - 4
	vt = m.G2
	vu = *(*int32)(unsafe.Add(a, uint32(vt)))
	vv = *(*int32)(unsafe.Add(a, uint32(vu)))
	kz = vv
	goto gu
gv:
	vx = m.G0
	kA = vx - 16
	m.G0 = kA
	bY = kA
	goto gw
gx:
	m.StepsLeft = b - 1
	vz = Fn4021(m, dU, 18089328)
	a = m.M
	b = m.StepsLeft
	vA = m.G1
	if vA == 1 {
		goto gA
	}
	gC = vz
	goto gy
gz:
	if dV == 3249 {
		goto gB
	}
	vE = *(*int32)(unsafe.Add(a, uint32(gC+24)))
	kC = *(*int32)(unsafe.Add(a, uint32(vE+48)))
	if kC == 0 {
		gD = 2
		goto Z
	}
	m.StepsLeft = b - 1
	vF = Fn7974(m, kC, dV, bY+12)
	a = m.M
	b = m.StepsLeft
	vG = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	if vF != 0 {
		goto gC
	}
	kD = 2
gD:
	gD = kD
Z:
	m.G0 = bY + 16
	kE = gD
	goto Y
gB:
	vC = *(*int32)(unsafe.Add(a, uint32(gC+24)))
	vD = *(*int32)(unsafe.Add(a, uint32(vC+52)))
	gD = vD
	goto Z
gC:
	kD = vG
	goto gD
fg:
	dW = dT
	goto fh
fi:
	if dW != 0 {
		gL = dW
		gM = bX
		goto fn
	}
	vT = m.G0
	kF = 16
	gF = vT - kF
	m.G0 = gF
	kG = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(gF)+12)) = kG
	vU = *(*int32)(unsafe.Add(a, uint32(kG+28)))
	vV = *(*int32)(unsafe.Add(a, uint32(vU+8)))
	m.G0 = gF + kF
	vW = *(*int32)(unsafe.Add(a, _consts[5]))
	dX = vV
	bZ = vW
	goto fj
fk:
	gG = 0
	vY = m.G1
	if vY == 2 {
		goto gE
	}
	R = dX
	b1 = bZ
	ao = 7
	kH = gG
	aV = gG
gF:
	v8 = m.G1
	if v8 == 2 {
		goto gG
	}
	b2 = gG
gH:
	wf = m.G1
	if wf != 0 {
		goto gI
	}
	b3 = base.B2i32(R == 0)
gJ:
	wg = m.G1
	if wg == 0 {
		goto gK
	}
	gI = b3
gL:
	wi = m.G1
	kI = 0
	if base.B2i32(wi == kI)|base.B2i32(b2 == kI) != 0 {
		goto gM
	}
	aW = gI
gN:
	wl = m.G1
	if wl == 0 {
		goto gO
	}
	ap = R
	b4 = aV
gP:
	wn = m.G1
	if wn|b4 == 0 {
		goto gQ
	}
	wp = m.G1
	if ap != 0 {
		goto gR
	}
	kK = 1
gS:
	if kK != 0 {
		goto gT
	}
	dY = ap
gU:
	wv = m.G1
	if base.B2i32(wv == 0)|base.B2i32(b2 == 2) != 0 {
		goto gV
	}
	kM = dY
gW:
	kN = kM
gX:
	wy = m.G1
	if wy == 0 {
		goto gY
	}
	b5 = kN
	dZ = aW
	d0 = b4
x:
	wz = m.G1
	if base.B2i32(wz == 0)|base.B2i32(b2 == 3) != 0 {
		goto gZ
	}
g0:
	wB = m.G1
	if wB == 0 {
		goto g1
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	wL = m.G1
	if wL == 1 {
		X = dX
		Y = bZ
		Z = aU
		aa = D
		ab = 4
		goto c
	}
	gK = d5
	goto fl
gE:
	vZ = m.G2
	v0 = m.G2
	v1 = *(*int32)(unsafe.Add(a, uint32(v0)))
	*(*int32)(unsafe.Add(a, uint32(vZ))) = v1 - 20
	v2 = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(v2)))
	v3 = *(*int32)(unsafe.Add(a, uint32(b0)))
	v4 = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	v5 = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	v6 = *(*int32)(unsafe.Add(a, uint32(b0)+16))
	v7 = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	R = v3
	b1 = v7
	ao = v4
	kH = v5
	aV = v6
	goto gF
m:
	wC = m.G2
	wD = *(*int32)(unsafe.Add(a, uint32(wC)))
	*(*int32)(unsafe.Add(a, uint32(wD))) = d4
	wE = m.G2
	wF = m.G2
	wG = *(*int32)(unsafe.Add(a, uint32(wF)))
	*(*int32)(unsafe.Add(a, uint32(wE))) = wG + 4
	wH = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(wH)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = d1
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = b1
	*(*int32)(unsafe.Add(a, uint32(b6)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(b6)+12)) = d2
	*(*int32)(unsafe.Add(a, uint32(b6)+16)) = d3
	wI = m.G2
	wJ = m.G2
	wK = *(*int32)(unsafe.Add(a, uint32(wJ)))
	*(*int32)(unsafe.Add(a, uint32(wI))) = wK + 20
	d5 = 0
	goto l
gG:
	v9 = m.G2
	wa = m.G2
	wb = *(*int32)(unsafe.Add(a, uint32(wa)))
	*(*int32)(unsafe.Add(a, uint32(v9))) = wb - 4
	wc = m.G2
	wd = *(*int32)(unsafe.Add(a, uint32(wc)))
	we = *(*int32)(unsafe.Add(a, uint32(wd)))
	b2 = we
	goto gH
gI:
	b3 = kH
	goto gJ
gK:
	if b3 != 0 {
		b5 = R
		dZ = b3
		d0 = aV
		goto x
	}
	if R&3 != 0 {
		b5 = R
		dZ = b3
		d0 = aV
		goto x
	}
	wh = int32(*(*uint8)(unsafe.Add(a, uint32(R)+1)))
	gH = wh & 8
	if gH != 0 {
		b5 = R
		dZ = gH
		d0 = aV
		goto x
	}
	gI = gH
	goto gL
gM:
	m.StepsLeft = b - 1
	wj = Fn4021(m, R, 18089328)
	a = m.M
	b = m.StepsLeft
	wk = m.G1
	if wk == 1 {
		d1 = R
		d2 = gI
		d3 = aV
		d4 = 0
		goto m
	}
	aW = wj
	goto gN
gO:
	kJ = *(*int32)(unsafe.Add(a, uint32(aW+24)))
	if b1 != 3249 {
		wm = *(*int32)(unsafe.Add(a, uint32(kJ+48)))
		ap = wm
		b4 = base.B2i32(ao != 2)
		goto gP
	}
	*(*int32)(unsafe.Add(a, uint32(kJ+52))) = ao
	d5 = ao
	goto l
gQ:
	if ap == 0 {
		kN = ap
		goto gX
	}
	m.StepsLeft = b - 1
	wo = Fn7977(m, ap, b1)
	a = m.M
	b = m.StepsLeft
	d5 = ao
	goto l
gR:
	kK = wp
	goto gS
gT:
	wq = m.G1
	if base.B2i32(wq == 0)|base.B2i32(b2 == 1) != 0 {
		goto g2
	}
	gJ = ap
g3:
	wt = m.G1
	if wt == 0 {
		goto g4
	}
g5:
	dY = gJ
	goto gU
g2:
	m.StepsLeft = b - 1
	wr = Fn7969(m, 0)
	a = m.M
	b = m.StepsLeft
	kL = 1
	ws = m.G1
	if ws == kL {
		d1 = ap
		d2 = aW
		d3 = b4
		d4 = kL
		goto m
	}
	gJ = wr
	goto g3
g4:
	wu = *(*int32)(unsafe.Add(a, uint32(aW+24)))
	*(*int32)(unsafe.Add(a, uint32(wu+48))) = gJ
	goto g5
gV:
	m.StepsLeft = b - 1
	ww = Fn7975(m, dY, b1, ao)
	a = m.M
	b = m.StepsLeft
	wx = m.G1
	if wx == 1 {
		d1 = dY
		d2 = aW
		d3 = b4
		d4 = 2
		goto m
	}
	kM = ww
	goto gW
gY:
	d5 = ao
	goto l
gZ:
	m.StepsLeft = b - 1
	Fn4102(m, b5)
	a = m.M
	b = m.StepsLeft
	wA = m.G1
	if wA == 1 {
		d1 = b5
		d2 = dZ
		d3 = d0
		d4 = 3
		goto m
	}
	goto g0
g1:
	base.Wasm_trap_unreachable()
	for {
	}
fo:
	gN = 0
	wO = m.G1
	if wO == 2 {
		goto g6
	}
	d6 = aU
	kO = gN
	kP = gN
g7:
	wW = m.G1
	if wW == 2 {
		goto g8
	}
	d7 = gN
g9:
	w3 = m.G1
	if w3 == 0 {
		goto ha
	}
	aq = kO
	d8 = kP
hb:
	w5 = m.G1
	kQ = 0
	if base.B2i32(w5 == kQ)|base.B2i32(d7 == kQ) != 0 {
		goto hc
	}
	aX = d6
hd:
	w8 = m.G1
	if w8 == 0 {
		goto he
	}
	d9 = d8
hf:
	xa = m.G1
	if xa == 0 {
		goto hg
	}
	ea = aX
	eb = aq
hh:
	xc = m.G1
	if base.B2i32(xc == 0)|base.B2i32(d7 == 1) != 0 {
		goto hi
	}
hj:
	xe = m.G1
	if xe == 0 {
		goto hk
	}
	b7 = ea
	aY = eb
hl:
	xf = m.G1
	if xf == 0 {
		goto hm
	}
	ec = b7
hn:
	xh = m.G1
	if base.B2i32(xh == 0)|base.B2i32(d7 == 2) != 0 {
		goto ho
	}
hp:
	xj = m.G1
	if xj == 0 {
		goto hq
	}
	gQ = ec
	gR = aY
aa:
	xk = m.G1
	if xk == 0 {
		goto hr
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	xu = m.G1
	if xu == 1 {
		X = gL
		Y = gM
		Z = aU
		aa = D
		ab = 5
		goto c
	}
	kT = kS
	goto fp
g6:
	wP = m.G2
	wQ = m.G2
	wR = *(*int32)(unsafe.Add(a, uint32(wQ)))
	*(*int32)(unsafe.Add(a, uint32(wP))) = wR - 12
	wS = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(wS)))
	wT = *(*int32)(unsafe.Add(a, uint32(gO)))
	wU = *(*int32)(unsafe.Add(a, uint32(gO)+8))
	wV = *(*int32)(unsafe.Add(a, uint32(gO)+4))
	d6 = wT
	kO = wV
	kP = wU
	goto g7
y:
	xl = m.G2
	xm = *(*int32)(unsafe.Add(a, uint32(xl)))
	*(*int32)(unsafe.Add(a, uint32(xm))) = gV
	xn = m.G2
	xo = m.G2
	xp = *(*int32)(unsafe.Add(a, uint32(xo)))
	*(*int32)(unsafe.Add(a, uint32(xn))) = xp + 4
	xq = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(xq)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gS
	*(*int32)(unsafe.Add(a, uint32(gW)+4)) = gT
	*(*int32)(unsafe.Add(a, uint32(gW)+8)) = gU
	xr = m.G2
	xs = m.G2
	xt = *(*int32)(unsafe.Add(a, uint32(xs)))
	*(*int32)(unsafe.Add(a, uint32(xr))) = xt + 12
	kS = 0
	goto ab
g8:
	wX = m.G2
	wY = m.G2
	wZ = *(*int32)(unsafe.Add(a, uint32(wY)))
	*(*int32)(unsafe.Add(a, uint32(wX))) = wZ - 4
	w0 = m.G2
	w1 = *(*int32)(unsafe.Add(a, uint32(w0)))
	w2 = *(*int32)(unsafe.Add(a, uint32(w1)))
	d7 = w2
	goto g9
ha:
	w4 = m.G0
	gP = w4 - 32
	m.G0 = gP
	aq = gP
	d8 = gP + 28
	goto hb
hc:
	m.StepsLeft = b - 1
	w6 = Fn5926(m, d6, d8)
	a = m.M
	b = m.StepsLeft
	w7 = m.G1
	if w7 == 1 {
		gS = d6
		gT = aq
		gU = d8
		gV = 0
		goto y
	}
	aX = w6
	goto hd
he:
	w9 = *(*int32)(unsafe.Add(a, uint32(aq)+28))
	d9 = base.B2i32(w9 == 0)
	goto hf
hg:
	if d9 != 0 {
		b7 = aX
		aY = aq
		goto hl
	}
	if 4294934527 < uint32(aX) {
		gQ = aX
		gR = aq
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = aX
	xb = *(*int32)(unsafe.Add(a, _consts[2]))
	ea = xb
	eb = aq + 16
	goto hh
hi:
	m.StepsLeft = b - 1
	Fn3993(m, ea, 16977281, eb)
	a = m.M
	b = m.StepsLeft
	kR = 1
	xd = m.G1
	if xd == kR {
		gS = ea
		gT = eb
		gU = d9
		gV = kR
		goto y
	}
	goto hj
hk:
	base.Wasm_trap_unreachable()
	for {
	}
hm:
	if uint32(b7) < 65536 {
		gQ = b7
		gR = aY
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = b7
	xg = *(*int32)(unsafe.Add(a, _consts[2]))
	ec = xg
	goto hn
ho:
	m.StepsLeft = b - 1
	Fn3993(m, ec, 16977334, aY)
	a = m.M
	b = m.StepsLeft
	xi = m.G1
	if xi == 1 {
		gS = ec
		gT = aY
		gU = d9
		gV = 2
		goto y
	}
	goto hp
hq:
	base.Wasm_trap_unreachable()
	for {
	}
hr:
	m.G0 = gR + 32
	kS = gQ & 65535
	goto ab
fq:
	*(*uint16)(unsafe.Add(a, uint32(al)+12)) = uint16(b8)
	xw = 0
	*(*uint16)(unsafe.Add(a, uint32(al)+14)) = uint16(xw)
	xx = m.G0
	kW = 16
	gX = xx - kW
	m.G0 = gX
	kX = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(gX)+12)) = kX
	xy = *(*int32)(unsafe.Add(a, uint32(kX+28)))
	xz = *(*int32)(unsafe.Add(a, uint32(xy+8)))
	m.G0 = gX + kW
	xA = *(*int32)(unsafe.Add(a, _consts[4]))
	ed = xz
	ee = xA
	goto fr
fs:
	gY = 0
	xC = m.G1
	if xC == 2 {
		goto hs
	}
	S = ed
	ca = ee
	ar = 1
	kY = gY
	aZ = gY
ht:
	xM = m.G1
	if xM == 2 {
		goto hu
	}
	cb = gY
hv:
	xT = m.G1
	if xT != 0 {
		goto hw
	}
	cc = base.B2i32(S == 0)
hx:
	xU = m.G1
	if xU == 0 {
		goto hy
	}
	g0 = cc
hz:
	xW = m.G1
	kZ = 0
	if base.B2i32(xW == kZ)|base.B2i32(cb == kZ) != 0 {
		goto hA
	}
	a0 = g0
hB:
	xZ = m.G1
	if xZ == 0 {
		goto hC
	}
	as = S
	cd = aZ
hD:
	x1 = m.G1
	if x1|cd == 0 {
		goto hE
	}
	x3 = m.G1
	if as != 0 {
		goto hF
	}
	k1 = 1
hG:
	if k1 != 0 {
		goto hH
	}
	ef = as
hI:
	x9 = m.G1
	if base.B2i32(x9 == 0)|base.B2i32(cb == 2) != 0 {
		goto hJ
	}
	k3 = ef
hK:
	k4 = k3
hL:
	yc = m.G1
	if yc == 0 {
		goto hM
	}
	ce = k4
	eg = a0
	eh = cd
z:
	yd = m.G1
	if base.B2i32(yd == 0)|base.B2i32(cb == 3) != 0 {
		goto hN
	}
hO:
	yf = m.G1
	if yf == 0 {
		goto hP
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	yp = m.G1
	if yp == 1 {
		X = ed
		Y = ee
		Z = b8
		aa = D
		ab = 6
		goto c
	}
	k5 = em
	goto ft
hs:
	xD = m.G2
	xE = m.G2
	xF = *(*int32)(unsafe.Add(a, uint32(xE)))
	*(*int32)(unsafe.Add(a, uint32(xD))) = xF - 20
	xG = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(xG)))
	xH = *(*int32)(unsafe.Add(a, uint32(b9)))
	xI = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	xJ = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	xK = *(*int32)(unsafe.Add(a, uint32(b9)+16))
	xL = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	S = xH
	ca = xL
	ar = xI
	kY = xJ
	aZ = xK
	goto ht
o:
	yg = m.G2
	yh = *(*int32)(unsafe.Add(a, uint32(yg)))
	*(*int32)(unsafe.Add(a, uint32(yh))) = el
	yi = m.G2
	yj = m.G2
	yk = *(*int32)(unsafe.Add(a, uint32(yj)))
	*(*int32)(unsafe.Add(a, uint32(yi))) = yk + 4
	yl = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(yl)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ei
	*(*int32)(unsafe.Add(a, uint32(cf)+4)) = ca
	*(*int32)(unsafe.Add(a, uint32(cf)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(cf)+12)) = ej
	*(*int32)(unsafe.Add(a, uint32(cf)+16)) = ek
	ym = m.G2
	yn = m.G2
	yo = *(*int32)(unsafe.Add(a, uint32(yn)))
	*(*int32)(unsafe.Add(a, uint32(ym))) = yo + 20
	em = 0
	goto n
hu:
	xN = m.G2
	xO = m.G2
	xP = *(*int32)(unsafe.Add(a, uint32(xO)))
	*(*int32)(unsafe.Add(a, uint32(xN))) = xP - 4
	xQ = m.G2
	xR = *(*int32)(unsafe.Add(a, uint32(xQ)))
	xS = *(*int32)(unsafe.Add(a, uint32(xR)))
	cb = xS
	goto hv
hw:
	cc = kY
	goto hx
hy:
	if cc != 0 {
		ce = S
		eg = cc
		eh = aZ
		goto z
	}
	if S&3 != 0 {
		ce = S
		eg = cc
		eh = aZ
		goto z
	}
	xV = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1)))
	gZ = xV & 8
	if gZ != 0 {
		ce = S
		eg = gZ
		eh = aZ
		goto z
	}
	g0 = gZ
	goto hz
hA:
	m.StepsLeft = b - 1
	xX = Fn4021(m, S, 18089328)
	a = m.M
	b = m.StepsLeft
	xY = m.G1
	if xY == 1 {
		ei = S
		ej = g0
		ek = aZ
		el = 0
		goto o
	}
	a0 = xX
	goto hB
hC:
	k0 = *(*int32)(unsafe.Add(a, uint32(a0+24)))
	if ca != 3249 {
		x0 = *(*int32)(unsafe.Add(a, uint32(k0+48)))
		as = x0
		cd = base.B2i32(ar != 2)
		goto hD
	}
	*(*int32)(unsafe.Add(a, uint32(k0+52))) = ar
	em = ar
	goto n
hE:
	if as == 0 {
		k4 = as
		goto hL
	}
	m.StepsLeft = b - 1
	x2 = Fn7977(m, as, ca)
	a = m.M
	b = m.StepsLeft
	em = ar
	goto n
hF:
	k1 = x3
	goto hG
hH:
	x4 = m.G1
	if base.B2i32(x4 == 0)|base.B2i32(cb == 1) != 0 {
		goto hQ
	}
	g1 = as
hR:
	x7 = m.G1
	if x7 == 0 {
		goto hS
	}
hT:
	ef = g1
	goto hI
hQ:
	m.StepsLeft = b - 1
	x5 = Fn7969(m, 0)
	a = m.M
	b = m.StepsLeft
	k2 = 1
	x6 = m.G1
	if x6 == k2 {
		ei = as
		ej = a0
		ek = cd
		el = k2
		goto o
	}
	g1 = x5
	goto hR
hS:
	x8 = *(*int32)(unsafe.Add(a, uint32(a0+24)))
	*(*int32)(unsafe.Add(a, uint32(x8+48))) = g1
	goto hT
hJ:
	m.StepsLeft = b - 1
	ya = Fn7975(m, ef, ca, ar)
	a = m.M
	b = m.StepsLeft
	yb = m.G1
	if yb == 1 {
		ei = ef
		ej = a0
		ek = cd
		el = 2
		goto o
	}
	k3 = ya
	goto hK
hM:
	em = ar
	goto n
hN:
	m.StepsLeft = b - 1
	Fn4102(m, ce)
	a = m.M
	b = m.StepsLeft
	ye = m.G1
	if ye == 1 {
		ei = ce
		ej = eg
		ek = eh
		el = 3
		goto o
	}
	goto hO
hP:
	base.Wasm_trap_unreachable()
	for {
	}
fu:
	yr = m.G0
	k6 = 16
	g2 = yr - k6
	m.G0 = g2
	k7 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(g2)+12)) = k7
	ys = *(*int32)(unsafe.Add(a, uint32(k7+28)))
	yt = *(*int32)(unsafe.Add(a, uint32(ys+8)))
	m.G0 = g2 + k6
	yu = *(*int32)(unsafe.Add(a, _consts[5]))
	en = yt
	eo = yu
	goto fv
fw:
	g3 = 0
	yw = m.G1
	if yw == 2 {
		goto hU
	}
	T = en
	ch = eo
	at = 7
	k8 = g3
	a1 = g3
hV:
	yG = m.G1
	if yG == 2 {
		goto hW
	}
	ci = g3
hX:
	yN = m.G1
	if yN != 0 {
		goto hY
	}
	cj = base.B2i32(T == 0)
hZ:
	yO = m.G1
	if yO == 0 {
		goto h0
	}
	g5 = cj
h1:
	yQ = m.G1
	k9 = 0
	if base.B2i32(yQ == k9)|base.B2i32(ci == k9) != 0 {
		goto h2
	}
	a2 = g5
h3:
	yT = m.G1
	if yT == 0 {
		goto h4
	}
	au = T
	ck = a1
h5:
	yV = m.G1
	if yV|ck == 0 {
		goto h6
	}
	yX = m.G1
	if au != 0 {
		goto h7
	}
	lb = 1
h8:
	if lb != 0 {
		goto h9
	}
	ep = au
ia:
	y3 = m.G1
	if base.B2i32(y3 == 0)|base.B2i32(ci == 2) != 0 {
		goto ib
	}
	ld = ep
ic:
	le = ld
id:
	y6 = m.G1
	if y6 == 0 {
		goto ie
	}
	cl = le
	eq = a2
	er = ck
A:
	y7 = m.G1
	if base.B2i32(y7 == 0)|base.B2i32(ci == 3) != 0 {
		goto ig
	}
ih:
	y9 = m.G1
	if y9 == 0 {
		goto ii
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	zj = m.G1
	if zj == 1 {
		X = en
		Y = eo
		Z = b8
		aa = D
		ab = 7
		goto c
	}
	lf = ew
	goto fx
hU:
	yx = m.G2
	yy = m.G2
	yz = *(*int32)(unsafe.Add(a, uint32(yy)))
	*(*int32)(unsafe.Add(a, uint32(yx))) = yz - 20
	yA = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(yA)))
	yB = *(*int32)(unsafe.Add(a, uint32(cg)))
	yC = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	yD = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	yE = *(*int32)(unsafe.Add(a, uint32(cg)+16))
	yF = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	T = yB
	ch = yF
	at = yC
	k8 = yD
	a1 = yE
	goto hV
q:
	za = m.G2
	zb = *(*int32)(unsafe.Add(a, uint32(za)))
	*(*int32)(unsafe.Add(a, uint32(zb))) = ev
	zc = m.G2
	zd = m.G2
	ze = *(*int32)(unsafe.Add(a, uint32(zd)))
	*(*int32)(unsafe.Add(a, uint32(zc))) = ze + 4
	zf = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(zf)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = es
	*(*int32)(unsafe.Add(a, uint32(cm)+4)) = ch
	*(*int32)(unsafe.Add(a, uint32(cm)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(cm)+12)) = et
	*(*int32)(unsafe.Add(a, uint32(cm)+16)) = eu
	zg = m.G2
	zh = m.G2
	zi = *(*int32)(unsafe.Add(a, uint32(zh)))
	*(*int32)(unsafe.Add(a, uint32(zg))) = zi + 20
	ew = 0
	goto p
hW:
	yH = m.G2
	yI = m.G2
	yJ = *(*int32)(unsafe.Add(a, uint32(yI)))
	*(*int32)(unsafe.Add(a, uint32(yH))) = yJ - 4
	yK = m.G2
	yL = *(*int32)(unsafe.Add(a, uint32(yK)))
	yM = *(*int32)(unsafe.Add(a, uint32(yL)))
	ci = yM
	goto hX
hY:
	cj = k8
	goto hZ
h0:
	if cj != 0 {
		cl = T
		eq = cj
		er = a1
		goto A
	}
	if T&3 != 0 {
		cl = T
		eq = cj
		er = a1
		goto A
	}
	yP = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1)))
	g4 = yP & 8
	if g4 != 0 {
		cl = T
		eq = g4
		er = a1
		goto A
	}
	g5 = g4
	goto h1
h2:
	m.StepsLeft = b - 1
	yR = Fn4021(m, T, 18089328)
	a = m.M
	b = m.StepsLeft
	yS = m.G1
	if yS == 1 {
		es = T
		et = g5
		eu = a1
		ev = 0
		goto q
	}
	a2 = yR
	goto h3
h4:
	la = *(*int32)(unsafe.Add(a, uint32(a2+24)))
	if ch != 3249 {
		yU = *(*int32)(unsafe.Add(a, uint32(la+48)))
		au = yU
		ck = base.B2i32(at != 2)
		goto h5
	}
	*(*int32)(unsafe.Add(a, uint32(la+52))) = at
	ew = at
	goto p
h6:
	if au == 0 {
		le = au
		goto id
	}
	m.StepsLeft = b - 1
	yW = Fn7977(m, au, ch)
	a = m.M
	b = m.StepsLeft
	ew = at
	goto p
h7:
	lb = yX
	goto h8
h9:
	yY = m.G1
	if base.B2i32(yY == 0)|base.B2i32(ci == 1) != 0 {
		goto ij
	}
	g6 = au
ik:
	y1 = m.G1
	if y1 == 0 {
		goto il
	}
im:
	ep = g6
	goto ia
ij:
	m.StepsLeft = b - 1
	yZ = Fn7969(m, 0)
	a = m.M
	b = m.StepsLeft
	lc = 1
	y0 = m.G1
	if y0 == lc {
		es = au
		et = a2
		eu = ck
		ev = lc
		goto q
	}
	g6 = yZ
	goto ik
il:
	y2 = *(*int32)(unsafe.Add(a, uint32(a2+24)))
	*(*int32)(unsafe.Add(a, uint32(y2+48))) = g6
	goto im
ib:
	m.StepsLeft = b - 1
	y4 = Fn7975(m, ep, ch, at)
	a = m.M
	b = m.StepsLeft
	y5 = m.G1
	if y5 == 1 {
		es = ep
		et = a2
		eu = ck
		ev = 2
		goto q
	}
	ld = y4
	goto ic
ie:
	ew = at
	goto p
ig:
	m.StepsLeft = b - 1
	Fn4102(m, cl)
	a = m.M
	b = m.StepsLeft
	y8 = m.G1
	if y8 == 1 {
		es = cl
		et = eq
		eu = er
		ev = 3
		goto q
	}
	goto ih
ii:
	base.Wasm_trap_unreachable()
	for {
	}
fy:
	g7 = al + 16
	g8 = al + 8
	goto fz
fA:
	g9 = 0
	zm = m.G1
	if zm == 2 {
		goto in
	}
	ha = 381
	hb = g7
	hc = 382
	hd = g8
	lg = g9
	lh = g9
io:
	zx = m.G1
	if zx == 2 {
		goto ip
	}
	li = g9
iq:
	zE = m.G1
	if zE == 0 {
		goto ir
	}
	hf = lg
	hg = lh
is:
	zG = m.G1
	lk = 0
	if base.B2i32(zG == lk)|base.B2i32(li == lk) != 0 {
		goto it
	}
iu:
	zJ = m.G1
	if zJ == 0 {
		goto iv
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	zT = m.G1
	if zT == 1 {
		X = g7
		Y = g8
		Z = b8
		aa = D
		ab = 8
		goto c
	}
	goto fB
in:
	zn = m.G2
	zo = m.G2
	zp = *(*int32)(unsafe.Add(a, uint32(zo)))
	*(*int32)(unsafe.Add(a, uint32(zn))) = zp - 24
	zq = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(zq)))
	zr = *(*int32)(unsafe.Add(a, uint32(a3)))
	zs = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	zt = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	zu = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	zv = *(*int32)(unsafe.Add(a, uint32(a3)+16))
	zw = *(*int32)(unsafe.Add(a, uint32(a3)+20))
	ha = zr
	hb = zs
	hc = zt
	hd = zu
	lg = zw
	lh = zv
	goto io
iw:
	zK = m.G2
	zL = *(*int32)(unsafe.Add(a, uint32(zK)))
	*(*int32)(unsafe.Add(a, uint32(zL))) = 0
	zM = m.G2
	zN = m.G2
	zO = *(*int32)(unsafe.Add(a, uint32(zN)))
	*(*int32)(unsafe.Add(a, uint32(zM))) = zO + 4
	zP = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(zP)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = ha
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = hb
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = hc
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = hd
	*(*int32)(unsafe.Add(a, uint32(a4)+16)) = hg
	*(*int32)(unsafe.Add(a, uint32(a4)+20)) = hf
	zQ = m.G2
	zR = m.G2
	zS = *(*int32)(unsafe.Add(a, uint32(zR)))
	*(*int32)(unsafe.Add(a, uint32(zQ))) = zS + 24
	goto ac
ip:
	zy = m.G2
	zz = m.G2
	zA = *(*int32)(unsafe.Add(a, uint32(zz)))
	*(*int32)(unsafe.Add(a, uint32(zy))) = zA - 4
	zB = m.G2
	zC = *(*int32)(unsafe.Add(a, uint32(zB)))
	zD = *(*int32)(unsafe.Add(a, uint32(zC)))
	li = zD
	goto iq
ir:
	zF = m.G0
	he = zF - 16
	m.G0 = he
	lj = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(he)+12)) = lj
	hf = lj
	hg = he
	goto is
it:
	m.StepsLeft = b - 1
	zH = Fn4149(m, hf, ha, hb, hc, hd)
	a = m.M
	b = m.StepsLeft
	zI = m.G1
	if zI == 1 {
		goto iw
	}
	goto iu
iv:
	m.G0 = hg + 16
	goto ac
fC:
	m.G0 = al + 32
	goto U
bu:
	m.G0 = K + 32
	goto bv
}
func Fn560(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, eg, eh, ei, ej, ek, el, em, bn, en, eo, ep, eq, er, es, et int32
	var l, eu, cC, bo, ev, ew, ex, ey, ez, bp, eA, eB, eC, B, cD, cE int32
	var eD, eE, eF, eG, eH, eI, eJ, cF, eK, eL, eM, bq, br, eN, cG, cH int32
	var eO, eP, cI, eQ, eR, eS, eT, eU, eV, eW, bs, eX, eY, eZ, cJ, e0 int32
	var aJ, e1, e2, bt, e3, e4, e5, e6, e7, bu, e8, e9, fa, C, cK, cL int32
	var fb, fc, fd, fe, ff, fg, fh, cM, fi, fj, fk, bv, bw, fl, cN, cO int32
	var fm, fn, cP, fo, fp, fq, fr, fs, ft, fu, bx, fv, fw, fx, cQ, cR int32
	var fy, aK, fz, fA, by, fB, fC, fD, fE, fF, bz, fG, fH, fI, D, cS int32
	var cT, fJ, fK, fL, fM, fN, fO, fP, cU, fQ, fR, fS, bA, bB, fT, cV int32
	var cW, fU, fV, cX, fW, fX, fY, fZ, f0, f1, f2, bC, f3, f4, f5, cY int32
	var f6, aL, f7, f8, bD, f9, ga, gb, gc, gd, bE, ge, gf, gg, E, cZ int32
	var c0, gh, gi, gj, gk, gl, gm, gn, c1, gp, gq, gr, bF, bG, gs, c2 int32
	var c3, gt, gu, c4, gv, gw, gx, gy, gz, gA, gB, bH, gC, gD, gE, c5 int32
	var gF, aM, gG, gH, bI, gI, gJ, gK, gL, gM, bJ, gN, gO, gP, F, c6 int32
	var c7, gQ, gR, gS, gT, gU, gV, gW, c8, gX, gY, gZ, bK, bL, g0, c9 int32
	var da, g1, g2, db, g3, g4, g5, g6, g7, g8, g9, bM, ha, hb, hc, dc int32
	var hd, aN, he, hf, bN, hg, hh, hi, hj, hk, bO, hl, hm, hn, G, dd int32
	var de, ho, hp, hq, hr, hs, ht, hu, df, hv, hw, hx, bP, bQ, hy, dg int32
	var dh, hz, hA, di, hB, hC, hD, hE, hF, hG, hH, bR, hI, hJ, hK, dj int32
	var hL, aO, hM, hN, hO, hP, bS, hQ, hR, hS, hT, hU, hV, hW, bT, hX int32
	var hY, hZ, dk, bU, h, h0, h1, h2, h3, h4, h5, h6, c, h7, h8, H int32
	var h9, dl, ia, ib, s, ic, id, dm, ie, bV, ig, ih, ii, dn, bW, do int32
	var ij, ik, aP, il, dp, im, in, io, ip, iq, I, ir, is, it, iu, iv int32
	var q, n, aQ, aR, bX, iw, ix, iy, iz, iA, iB, iC, t, iD, dq, iE int32
	var iF, u, iG, dr, iH, iI, iJ, iK, aS, iL, iM, iN, bY, iO, ds, iP int32
	var J, K, L, N, iQ, iR, iS, iT, iU, iV, O, iW, iX, iY, iZ, i0 int32
	var i1, P, i2, i3, i4, Q, i5, i6, i7, v, i8, i9, ja, jb, R, jc int32
	var dt, jd, je, jf, S, jg, jh, ji, w, jj, du, jk, jl, jm, aT, jn int32
	var dv, jo, jp, jq, jr, js, aU, jt, ju, jv, jw, bZ, aV, b0, b1, jx int32
	var jy, jz, jA, jB, jC, jD, b2, jE, dw, jF, jG, b3, jH, dx, jI, dy int32
	var dz, jJ, jK, jL, jM, jN, jO, aW, jP, jQ, jR, jS, jT, jU, T, jV int32
	var jW, jX, U, jY, jZ, j0, j1, V, j2, j3, j4, W, j5, j6, j7, j8 int32
	var X, j9, ka, kb, Y, kc, kd, ke, kf, Z, kg, kh, ki, aa, kj, dA int32
	var kk, kl, km, ab, kn, ko, kp, ac, kq, kr, ks, kt, ad, ku, kv, kw int32
	var ae, kx, ky, kz, kA, af, kB, kC, kD, ag, kE, kF, kG, kH, ah, kI int32
	var kJ, kK, ai, kL, kM, kN, kO, aj, kP, kQ, kR, ak, kS, kT, kU, kV int32
	var al, kW, kX, kY, am, kZ, k0, k1, k2, an, k3, k4, k5, ao, k6, k7 int32
	var k8, k9, ap, la, lb, lc, aq, ld, le, lf, lg, ar, lh, li, lj, as int32
	var lk, ll, lm, ln, at, lo, lp, lq, au, lr, ls, k, lt, lu, lv, lw int32
	var lx, ly, b4, lz, lA, lB, b5, b6, aX, lC, lD, lE, lF, lG, lH, lI int32
	var b7, lJ, dB, lK, lL, aY, lM, dC, lN, lO, dD, dE, lP, lQ, lR, lS int32
	var lT, lU, b8, lV, lW, lX, dF, lY, x, lZ, l0, l1, l2, aZ, l3, l4 int32
	var l5, l6, l7, a0, r, l8, l9, ma, mb, mc, md, dG, me, mf, b9, ca int32
	var mg, mh, mi, mj, mk, ml, mm, mn, dH, dI, mo, mp, mq, mr, ms, mt int32
	var mu, dJ, mv, mw, mx, my, mz, mA, a1, mB, mC, mD, mE, mF, mG, a2 int32
	var mH, mI, mJ, mK, a3, av, cb, cc, mL, mM, mN, mO, mP, mQ, mR, a4 int32
	var mS, dK, dL, mT, mU, a5, mV, mW, dM, mX, cd, mY, dN, mZ, ce, cf int32
	var cg, m0, m1, m2, m3, m4, m5, a6, m6, m7, m8, m9, na, nb, a7, nc int32
	var nd, ne, nf, ng, nh, a8, ni, nj, nk, nl, a9, aw, ch, ci, nm, nn int32
	var no, np, nq, nr, ns, ba, nt, dO, dP, nu, nv, bb, nw, nx, dQ, ny int32
	var cj, nz, dR, nA, ck, cl, cm, nB, nC, nD, nE, nF, nG, bc, nH, nI int32
	var nJ, nK, nL, nM, ax, nN, nO, nP, y, nQ, nR, i, nS, nT, nU, nV int32
	var nW, nX, cn, nY, nZ, n0, co, cp, bd, n1, n2, n3, n4, n5, n6, n7 int32
	var cq, n8, dS, n9, oa, be, ob, dT, oc, od, dU, dV, oe, of, og, oh int32
	var oi, oj, cr, ok, ol, om, dW, on, ay, oo, op, dX, oq, or, os, ot int32
	var ou, dY, ov, ow, j, bf, ox, oy, oz, oA, oB, oC, oD, bg, oE, dZ int32
	var oF, d0, d1, oG, az, d2, bh, d3, oH, d4, oI, oJ, oK, d5, oL, oM int32
	var oN, oO, cs, oP, oQ, oR, ct, cu, oS, oT, oU, oV, oW, oX, d6, oY int32
	var oZ, o0, o1, o2, o3, aA, o4, o5, o6, aB, o7, d7, o8, o9, pa, aC int32
	var pb, pc, pd, aD, pe, pf, pg, ph, aE, pi, pj, pk, aF, pl, d8, pm int32
	var pn, po, aG, pp, pq, pr, z, ps, d9, pt, pu, pv, bi, pw, ea, px int32
	var py, pz, pA, pB, bj, pC, pD, pE, pF, cv, bk, cw, cx, pG, pH, pI int32
	var pJ, pK, pL, pM, cy, pN, eb, pO, pP, cz, pQ, ec, pR, ed, ee, pS int32
	var pT, pU, pV, pW, pX, bl, pY, pZ, p0, p1, p2, p3, aH, p4, p5, p6 int32
	var aI, p7, p8, p9, qa, bm, qb, qc, qd, cA, qe, qf, d, e, f, g int32
	var qg, qh, qi, qj, qk, ql, cB, qm, qn, qo, qp, o, p, qq, qr, qs int32
	var qt, qu, ef, qv, qw, qx, qy, qz int32
	A = 0
	eg = m.G1
	if eg == 2 {
		goto B
	}
	bn = A
C:
	en = m.G1
	if en == 2 {
		goto D
	}
	l = A
E:
	eu = m.G1
	cC = 0
	if base.B2i32(eu == cC)|base.B2i32(l == cC) != 0 {
		goto F
	}
	aJ = bn
G:
	e1 = m.G1
	if e1 == 0 {
		goto H
	}
I:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(l == 1) != 0 {
		goto J
	}
	aK = aJ
K:
	fz = m.G1
	if fz == 0 {
		goto L
	}
M:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(l == 2) != 0 {
		goto N
	}
	aL = aK
O:
	f7 = m.G1
	if f7 == 0 {
		goto P
	}
Q:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(l == 3) != 0 {
		goto R
	}
	aM = aL
S:
	gG = m.G1
	if gG == 0 {
		goto T
	}
U:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(l == 4) != 0 {
		goto V
	}
	aN = aM
W:
	he = m.G1
	if he == 0 {
		goto X
	}
Y:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(l == 5) != 0 {
		goto Z
	}
	aO = aN
aa:
	hM = m.G1
	if hM == 0 {
		goto ab
	}
ac:
	hN = m.G1
	if base.B2i32(hN == 0)|base.B2i32(l == 6) != 0 {
		goto ad
	}
	bS = aO
ae:
	hQ = m.G1
	if hQ == 0 {
		goto af
	}
ag:
	hR = m.G1
	if base.B2i32(hR == 0)|base.B2i32(l == 7) != 0 {
		goto ah
	}
ai:
	m.StepsLeft = b
	return
B:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 4
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	bn = em
	goto C
b:
	qq = m.G2
	qr = *(*int32)(unsafe.Add(a, uint32(qq)))
	*(*int32)(unsafe.Add(a, uint32(qr))) = p
	qs = m.G2
	qt = m.G2
	qu = *(*int32)(unsafe.Add(a, uint32(qt)))
	ef = 4
	*(*int32)(unsafe.Add(a, uint32(qs))) = qu + ef
	qv = m.G2
	qw = *(*int32)(unsafe.Add(a, uint32(qv)))
	*(*int32)(unsafe.Add(a, uint32(qw))) = o
	qx = m.G2
	qy = m.G2
	qz = *(*int32)(unsafe.Add(a, uint32(qy)))
	*(*int32)(unsafe.Add(a, uint32(qx))) = qz + ef
	m.StepsLeft = b
	return
D:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	l = et
	goto E
F:
	bo = 0
	ev = m.G1
	if ev == 2 {
		goto aj
	}
	B = 16795630
	cD = bo
	cE = bo
ak:
	eD = m.G1
	if eD == 2 {
		goto al
	}
	cF = bo
am:
	eK = m.G1
	if eK == 0 {
		goto an
	}
	bq = cD
	br = cE
ao:
	eN = m.G1
	cG = 0
	if base.B2i32(eN == cG)|base.B2i32(cF == cG) != 0 {
		goto ap
	}
	cI = B
aq:
	eQ = m.G1
	if eQ == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	e0 = m.G1
	if e0 == 1 {
		o = bn
		p = 0
		goto b
	}
	aJ = cJ
	goto G
aj:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 12
	ez = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(ez)))
	eA = *(*int32)(unsafe.Add(a, uint32(bp)))
	eB = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	B = eA
	cD = eC
	cE = eB
	goto ak
as:
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = cH
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 4
	eW = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = B
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = bq
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 12
	cJ = 0
	goto i
al:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	cF = eJ
	goto am
an:
	m.StepsLeft = b - 1
	eL = Fn9840(m, B)
	a = m.M
	b = m.StepsLeft
	eM = *(*int32)(unsafe.Add(a, _consts[6]))
	bq = eL
	br = eM
	goto ao
ap:
	cH = 0
	m.StepsLeft = b - 1
	eO = Fn7938(m, B, bq, br, cH)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		goto as
	}
	cI = eO
	goto aq
ar:
	cJ = cI
	goto i
H:
	*(*int32)(unsafe.Add(a, _consts[7])) = aJ
	goto I
J:
	bt = 0
	e3 = m.G1
	if e3 == 2 {
		goto at
	}
	C = 16871089
	cK = bt
	cL = bt
au:
	fb = m.G1
	if fb == 2 {
		goto av
	}
	cM = bt
aw:
	fi = m.G1
	if fi == 0 {
		goto ax
	}
	bv = cK
	bw = cL
ay:
	fl = m.G1
	cN = 0
	if base.B2i32(fl == cN)|base.B2i32(cM == cN) != 0 {
		goto az
	}
	cP = C
aA:
	fo = m.G1
	if fo == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cR = 1
	fy = m.G1
	if fy == cR {
		o = aJ
		p = cR
		goto b
	}
	aK = cQ
	goto K
at:
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 - 12
	e7 = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(e7)))
	e8 = *(*int32)(unsafe.Add(a, uint32(bu)))
	e9 = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	C = e8
	cK = fa
	cL = e9
	goto au
aC:
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = cO
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 4
	fu = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = C
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(bx)+8)) = bv
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 12
	cQ = 0
	goto j
av:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 4
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	cM = fh
	goto aw
ax:
	m.StepsLeft = b - 1
	fj = Fn9840(m, C)
	a = m.M
	b = m.StepsLeft
	fk = *(*int32)(unsafe.Add(a, _consts[6]))
	bv = fj
	bw = fk
	goto ay
az:
	cO = 0
	m.StepsLeft = b - 1
	fm = Fn7938(m, C, bv, bw, cO)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		goto aC
	}
	cP = fm
	goto aA
aB:
	cQ = cP
	goto j
L:
	*(*int32)(unsafe.Add(a, _consts[8])) = aK
	goto M
N:
	by = 0
	fB = m.G1
	if fB == 2 {
		goto aD
	}
	D = 16857008
	cS = by
	cT = by
aE:
	fJ = m.G1
	if fJ == 2 {
		goto aF
	}
	cU = by
aG:
	fQ = m.G1
	if fQ == 0 {
		goto aH
	}
	bA = cS
	bB = cT
aI:
	fT = m.G1
	cV = 0
	if base.B2i32(fT == cV)|base.B2i32(cU == cV) != 0 {
		goto aJ
	}
	cX = D
aK:
	fW = m.G1
	if fW == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	f6 = m.G1
	if f6 == 1 {
		o = aK
		p = 2
		goto b
	}
	aL = cY
	goto O
aD:
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE - 12
	fF = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(fF)))
	fG = *(*int32)(unsafe.Add(a, uint32(bz)))
	fH = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	D = fG
	cS = fI
	cT = fH
	goto aE
aM:
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = cW
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 4
	f2 = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = D
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(bC)+8)) = bA
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + 12
	cY = 0
	goto k
aF:
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM - 4
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	cU = fP
	goto aG
aH:
	m.StepsLeft = b - 1
	fR = Fn9840(m, D)
	a = m.M
	b = m.StepsLeft
	fS = *(*int32)(unsafe.Add(a, _consts[6]))
	bA = fR
	bB = fS
	goto aI
aJ:
	cW = 0
	m.StepsLeft = b - 1
	fU = Fn7938(m, D, bA, bB, cW)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		goto aM
	}
	cX = fU
	goto aK
aL:
	cY = cX
	goto k
P:
	*(*int32)(unsafe.Add(a, _consts[9])) = aL
	goto Q
R:
	bD = 0
	f9 = m.G1
	if f9 == 2 {
		goto aN
	}
	E = 16787299
	cZ = bD
	c0 = bD
aO:
	gh = m.G1
	if gh == 2 {
		goto aP
	}
	c1 = bD
aQ:
	gp = m.G1
	if gp == 0 {
		goto aR
	}
	bF = cZ
	bG = c0
aS:
	gs = m.G1
	c2 = 0
	if base.B2i32(gs == c2)|base.B2i32(c1 == c2) != 0 {
		goto aT
	}
	c4 = E
aU:
	gv = m.G1
	if gv == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gF = m.G1
	if gF == 1 {
		o = aL
		p = 3
		goto b
	}
	aM = c5
	goto S
aN:
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc - 12
	gd = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(gd)))
	ge = *(*int32)(unsafe.Add(a, uint32(bE)))
	gf = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	gg = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	E = ge
	cZ = gg
	c0 = gf
	goto aO
aW:
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = c3
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + 4
	gB = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = E
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = bF
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE + 12
	c5 = 0
	goto l
aP:
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk - 4
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	c1 = gn
	goto aQ
aR:
	m.StepsLeft = b - 1
	gq = Fn9840(m, E)
	a = m.M
	b = m.StepsLeft
	gr = *(*int32)(unsafe.Add(a, _consts[6]))
	bF = gq
	bG = gr
	goto aS
aT:
	c3 = 0
	m.StepsLeft = b - 1
	gt = Fn7938(m, E, bF, bG, c3)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == 1 {
		goto aW
	}
	c4 = gt
	goto aU
aV:
	c5 = c4
	goto l
T:
	*(*int32)(unsafe.Add(a, _consts[10])) = aM
	goto U
V:
	bI = 0
	gI = m.G1
	if gI == 2 {
		goto aX
	}
	F = 16787296
	c6 = bI
	c7 = bI
aY:
	gQ = m.G1
	if gQ == 2 {
		goto aZ
	}
	c8 = bI
a0:
	gX = m.G1
	if gX == 0 {
		goto a1
	}
	bK = c6
	bL = c7
a2:
	g0 = m.G1
	c9 = 0
	if base.B2i32(g0 == c9)|base.B2i32(c8 == c9) != 0 {
		goto a3
	}
	db = F
a4:
	g3 = m.G1
	if g3 == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	hd = m.G1
	if hd == 1 {
		o = aM
		p = 4
		goto b
	}
	aN = dc
	goto W
aX:
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL - 12
	gM = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(gM)))
	gN = *(*int32)(unsafe.Add(a, uint32(bJ)))
	gO = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	gP = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	F = gN
	c6 = gP
	c7 = gO
	goto aY
a6:
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = da
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 + 4
	g9 = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = F
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = bK
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc + 12
	dc = 0
	goto m
aZ:
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT - 4
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	c8 = gW
	goto a0
a1:
	m.StepsLeft = b - 1
	gY = Fn9840(m, F)
	a = m.M
	b = m.StepsLeft
	gZ = *(*int32)(unsafe.Add(a, _consts[6]))
	bK = gY
	bL = gZ
	goto a2
a3:
	da = 0
	m.StepsLeft = b - 1
	g1 = Fn7938(m, F, bK, bL, da)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == 1 {
		goto a6
	}
	db = g1
	goto a4
a5:
	dc = db
	goto m
X:
	*(*int32)(unsafe.Add(a, _consts[11])) = aN
	goto Y
Z:
	bN = 0
	hg = m.G1
	if hg == 2 {
		goto a7
	}
	G = 16856140
	dd = bN
	de = bN
a8:
	ho = m.G1
	if ho == 2 {
		goto a9
	}
	df = bN
ba:
	hv = m.G1
	if hv == 0 {
		goto bb
	}
	bP = dd
	bQ = de
bc:
	hy = m.G1
	dg = 0
	if base.B2i32(hy == dg)|base.B2i32(df == dg) != 0 {
		goto bd
	}
	di = G
be:
	hB = m.G1
	if hB == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	hL = m.G1
	if hL == 1 {
		o = aN
		p = 5
		goto b
	}
	aO = dj
	goto aa
a7:
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj - 12
	hk = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(hk)))
	hl = *(*int32)(unsafe.Add(a, uint32(bO)))
	hm = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	hn = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	G = hl
	dd = hn
	de = hm
	goto a8
bg:
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = dh
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG + 4
	hH = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = G
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = bQ
	*(*int32)(unsafe.Add(a, uint32(bR)+8)) = bP
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK + 12
	dj = 0
	goto n
a9:
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr - 4
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	df = hu
	goto ba
bb:
	m.StepsLeft = b - 1
	hw = Fn9840(m, G)
	a = m.M
	b = m.StepsLeft
	hx = *(*int32)(unsafe.Add(a, _consts[6]))
	bP = hw
	bQ = hx
	goto bc
bd:
	dh = 0
	m.StepsLeft = b - 1
	hz = Fn7938(m, G, bP, bQ, dh)
	a = m.M
	b = m.StepsLeft
	hA = m.G1
	if hA == 1 {
		goto bg
	}
	di = hz
	goto be
bf:
	dj = di
	goto n
ab:
	*(*int32)(unsafe.Add(a, _consts[12])) = aO
	goto ac
ad:
	m.StepsLeft = b - 1
	hO = Fn7939(m, 16909913, 8)
	a = m.M
	b = m.StepsLeft
	hP = m.G1
	if hP == 1 {
		o = aO
		p = 6
		goto b
	}
	bS = hO
	goto ae
af:
	*(*int32)(unsafe.Add(a, _consts[13])) = bS
	goto ag
ah:
	hS = m.G1
	if hS == 2 {
		goto bh
	}
	dk = A
	bU = 0
	h = A
bi:
	h0 = m.G1
	if h0 == 2 {
		goto bj
	}
	c = A
bk:
	h7 = m.G1
	if h7 == 0 {
		goto bl
	}
	H = dk
bm:
	h9 = m.G1
	dl = 0
	if base.B2i32(h9 == dl)|base.B2i32(c == dl) != 0 {
		goto bn
	}
	s = bU
bo:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(c == 1) != 0 {
		goto bp
	}
	bV = H
bq:
	ig = m.G1
	if ig == 0 {
		goto br
	}
	aP = bV
bs:
	il = m.G1
	if base.B2i32(il == 0)|base.B2i32(c == 2) != 0 {
		goto bt
	}
bu:
	i0 = m.G1
	if i0 == 0 {
		goto bv
	}
	P = aP
bw:
	i2 = m.G1
	if base.B2i32(i2 == 0)|base.B2i32(c == 3) != 0 {
		goto bx
	}
	Q = s
by:
	i5 = m.G1
	if base.B2i32(i5 == 0)|base.B2i32(c == 4) != 0 {
		goto bz
	}
	v = P
bA:
	i8 = m.G1
	if i8 == 0 {
		goto bB
	}
bC:
	i9 = m.G1
	if base.B2i32(i9 == 0)|base.B2i32(c == 5) != 0 {
		goto bD
	}
	R = Q
bE:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(c == 6) != 0 {
		goto bF
	}
bG:
	je = m.G1
	if je == 0 {
		goto bH
	}
	S = v
bI:
	jg = m.G1
	if base.B2i32(jg == 0)|base.B2i32(c == 7) != 0 {
		goto bJ
	}
	w = R
bK:
	jj = m.G1
	if base.B2i32(jj == 0)|base.B2i32(c == 8) != 0 {
		goto bL
	}
bM:
	jl = m.G1
	if jl == 0 {
		goto bN
	}
	aT = S
bO:
	jn = m.G1
	if base.B2i32(jn == 0)|base.B2i32(c == 9) != 0 {
		goto bP
	}
bQ:
	jT = m.G1
	if jT == 0 {
		goto bR
	}
	T = aT
bS:
	jV = m.G1
	if base.B2i32(jV == 0)|base.B2i32(c == 10) != 0 {
		goto bT
	}
	U = w
bU:
	jY = m.G1
	if base.B2i32(jY == 0)|base.B2i32(c == 11) != 0 {
		goto bV
	}
bW:
	j0 = m.G1
	if j0 == 0 {
		goto bX
	}
	V = T
bY:
	j2 = m.G1
	if base.B2i32(j2 == 0)|base.B2i32(c == 12) != 0 {
		goto bZ
	}
	W = U
b0:
	j5 = m.G1
	if base.B2i32(j5 == 0)|base.B2i32(c == 13) != 0 {
		goto b1
	}
b2:
	j7 = m.G1
	if j7 == 0 {
		goto b3
	}
	X = V
b4:
	j9 = m.G1
	if base.B2i32(j9 == 0)|base.B2i32(c == 14) != 0 {
		goto b5
	}
	Y = W
b6:
	kc = m.G1
	if base.B2i32(kc == 0)|base.B2i32(c == 15) != 0 {
		goto b7
	}
b8:
	ke = m.G1
	if ke == 0 {
		goto b9
	}
	Z = X
ca:
	kg = m.G1
	if base.B2i32(kg == 0)|base.B2i32(c == 16) != 0 {
		goto cb
	}
	aa = Y
cc:
	kj = m.G1
	if base.B2i32(kj == 0)|base.B2i32(c == 17) != 0 {
		goto cd
	}
ce:
	kl = m.G1
	if kl == 0 {
		goto cf
	}
	ab = Z
cg:
	kn = m.G1
	if base.B2i32(kn == 0)|base.B2i32(c == 18) != 0 {
		goto ch
	}
	ac = aa
ci:
	kq = m.G1
	if base.B2i32(kq == 0)|base.B2i32(c == 19) != 0 {
		goto cj
	}
ck:
	ks = m.G1
	if ks == 0 {
		goto cl
	}
	ad = ab
cm:
	ku = m.G1
	if base.B2i32(ku == 0)|base.B2i32(c == 20) != 0 {
		goto cn
	}
	ae = ac
co:
	kx = m.G1
	if base.B2i32(kx == 0)|base.B2i32(c == 21) != 0 {
		goto cp
	}
cq:
	kz = m.G1
	if kz == 0 {
		goto cr
	}
	af = ad
cs:
	kB = m.G1
	if base.B2i32(kB == 0)|base.B2i32(c == 22) != 0 {
		goto ct
	}
	ag = ae
cu:
	kE = m.G1
	if base.B2i32(kE == 0)|base.B2i32(c == 23) != 0 {
		goto cv
	}
cw:
	kG = m.G1
	if kG == 0 {
		goto cx
	}
	ah = af
cy:
	kI = m.G1
	if base.B2i32(kI == 0)|base.B2i32(c == 24) != 0 {
		goto cz
	}
	ai = ag
cA:
	kL = m.G1
	if base.B2i32(kL == 0)|base.B2i32(c == 25) != 0 {
		goto cB
	}
cC:
	kN = m.G1
	if kN == 0 {
		goto cD
	}
	aj = ah
cE:
	kP = m.G1
	if base.B2i32(kP == 0)|base.B2i32(c == 26) != 0 {
		goto cF
	}
	ak = ai
cG:
	kS = m.G1
	if base.B2i32(kS == 0)|base.B2i32(c == 27) != 0 {
		goto cH
	}
cI:
	kU = m.G1
	if kU == 0 {
		goto cJ
	}
	al = aj
cK:
	kW = m.G1
	if base.B2i32(kW == 0)|base.B2i32(c == 28) != 0 {
		goto cL
	}
	am = ak
cM:
	kZ = m.G1
	if base.B2i32(kZ == 0)|base.B2i32(c == 29) != 0 {
		goto cN
	}
cO:
	k1 = m.G1
	if k1 == 0 {
		goto cP
	}
	an = al
cQ:
	k3 = m.G1
	if base.B2i32(k3 == 0)|base.B2i32(c == 30) != 0 {
		goto cR
	}
	ao = am
cS:
	k6 = m.G1
	if base.B2i32(k6 == 0)|base.B2i32(c == 31) != 0 {
		goto cT
	}
cU:
	k8 = m.G1
	if k8 == 0 {
		goto cV
	}
	ap = an
cW:
	la = m.G1
	if base.B2i32(la == 0)|base.B2i32(c == 32) != 0 {
		goto cX
	}
	aq = ao
cY:
	ld = m.G1
	if base.B2i32(ld == 0)|base.B2i32(c == 33) != 0 {
		goto cZ
	}
c0:
	lf = m.G1
	if lf == 0 {
		goto c1
	}
	ar = ap
c2:
	lh = m.G1
	if base.B2i32(lh == 0)|base.B2i32(c == 34) != 0 {
		goto c3
	}
	as = aq
c4:
	lk = m.G1
	if base.B2i32(lk == 0)|base.B2i32(c == 35) != 0 {
		goto c5
	}
c6:
	lm = m.G1
	if lm == 0 {
		goto c7
	}
	at = ar
c8:
	lo = m.G1
	if base.B2i32(lo == 0)|base.B2i32(c == 36) != 0 {
		goto c9
	}
	au = as
da:
	lr = m.G1
	if lr == 0 {
		goto db
	}
	k = h
dc:
	lt = m.G1
	if base.B2i32(lt == 0)|base.B2i32(c == 37) != 0 {
		goto dd
	}
	x = at
de:
	lZ = m.G1
	if lZ == 0 {
		goto df
	}
dg:
	l0 = m.G1
	if base.B2i32(l0 == 0)|base.B2i32(c == 38) != 0 {
		goto dh
	}
	aZ = au
di:
	l3 = m.G1
	if base.B2i32(l3 == 0)|base.B2i32(c == 39) != 0 {
		goto dj
	}
dk:
	l5 = m.G1
	if l5 == 0 {
		goto dl
	}
	a0 = x
	r = aZ
dm:
	l8 = m.G1
	if base.B2i32(l8 == 0)|base.B2i32(c == 40) != 0 {
		goto dn
	}
do:
	mz = m.G1
	if mz == 0 {
		goto dp
	}
	a1 = a0
dq:
	mB = m.G1
	if base.B2i32(mB == 0)|base.B2i32(c == 41) != 0 {
		goto dr
	}
ds:
	na = m.G1
	if na == 0 {
		goto dt
	}
	a7 = a1
du:
	nc = m.G1
	if base.B2i32(nc == 0)|base.B2i32(c == 42) != 0 {
		goto dv
	}
dw:
	nL = m.G1
	if nL == 0 {
		goto dx
	}
	ax = a7
dy:
	nN = m.G1
	if base.B2i32(nN == 0)|base.B2i32(c == 43) != 0 {
		goto dz
	}
	y = r
dA:
	nQ = m.G1
	if nQ == 0 {
		goto dB
	}
	i = k
dC:
	nS = m.G1
	if base.B2i32(nS == 0)|base.B2i32(c == 44) != 0 {
		goto dD
	}
	ay = ax
dE:
	oo = m.G1
	if oo == 0 {
		goto dF
	}
dG:
	op = m.G1
	if base.B2i32(op == 0)|base.B2i32(c == 45) != 0 {
		goto dH
	}
dI:
	o2 = m.G1
	if o2 == 0 {
		goto dJ
	}
	aA = ay
dK:
	o4 = m.G1
	if base.B2i32(o4 == 0)|base.B2i32(c == 46) != 0 {
		goto dL
	}
	aB = y
dM:
	o7 = m.G1
	if base.B2i32(o7 == 0)|base.B2i32(c == 47) != 0 {
		goto dN
	}
dO:
	o9 = m.G1
	if o9 == 0 {
		goto dP
	}
	aC = aA
dQ:
	pb = m.G1
	if base.B2i32(pb == 0)|base.B2i32(c == 48) != 0 {
		goto dR
	}
	aD = aB
dS:
	pe = m.G1
	if base.B2i32(pe == 0)|base.B2i32(c == 49) != 0 {
		goto dT
	}
dU:
	pg = m.G1
	if pg == 0 {
		goto dV
	}
	aE = aC
dW:
	pi = m.G1
	if base.B2i32(pi == 0)|base.B2i32(c == 50) != 0 {
		goto dX
	}
	aF = aD
dY:
	pl = m.G1
	if base.B2i32(pl == 0)|base.B2i32(c == 51) != 0 {
		goto dZ
	}
d0:
	pn = m.G1
	if pn == 0 {
		goto d1
	}
	aG = aE
d2:
	pp = m.G1
	if base.B2i32(pp == 0)|base.B2i32(c == 52) != 0 {
		goto d3
	}
	z = aF
d4:
	ps = m.G1
	if base.B2i32(ps == 0)|base.B2i32(c == 53) != 0 {
		goto d5
	}
d6:
	pu = m.G1
	if pu == 0 {
		goto d7
	}
	bi = aG
d8:
	pw = m.G1
	if base.B2i32(pw == 0)|base.B2i32(c == 54) != 0 {
		goto d9
	}
ea:
	p2 = m.G1
	if p2 == 0 {
		goto eb
	}
	aH = bi
ec:
	p4 = m.G1
	if base.B2i32(p4 == 0)|base.B2i32(c == 55) != 0 {
		goto ed
	}
	aI = z
ee:
	p7 = m.G1
	if base.B2i32(p7 == 0)|base.B2i32(c == 56) != 0 {
		goto ef
	}
eg:
	p9 = m.G1
	if p9 == 0 {
		goto eh
	}
	bm = aH
ei:
	qb = m.G1
	if base.B2i32(qb == 0)|base.B2i32(c == 57) != 0 {
		goto ej
	}
	cA = aI
ek:
	qe = m.G1
	if base.B2i32(qe == 0)|base.B2i32(c == 58) != 0 {
		goto el
	}
d:
	qp = m.G1
	if qp == 1 {
		o = bS
		p = 7
		goto b
	}
	goto ai
bh:
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV - 12
	hW = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(hW)))
	hX = *(*int32)(unsafe.Add(a, uint32(bT)))
	hY = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	hZ = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	dk = hX
	bU = hZ
	h = hY
	goto bi
a:
	qg = m.G2
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	*(*int32)(unsafe.Add(a, uint32(qh))) = g
	qi = m.G2
	qj = m.G2
	qk = *(*int32)(unsafe.Add(a, uint32(qj)))
	*(*int32)(unsafe.Add(a, uint32(qi))) = qk + 4
	ql = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(ql)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = d
	*(*int32)(unsafe.Add(a, uint32(cB)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(cB)+8)) = f
	qm = m.G2
	qn = m.G2
	qo = *(*int32)(unsafe.Add(a, uint32(qn)))
	*(*int32)(unsafe.Add(a, uint32(qm))) = qo + 12
	goto d
bj:
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 - 4
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	c = h6
	goto bk
bl:
	h8 = *(*int32)(unsafe.Add(a, _consts[14]))
	H = h8
	goto bm
bn:
	m.StepsLeft = b - 1
	ia = Fn7939(m, 16787306, 6)
	a = m.M
	b = m.StepsLeft
	ib = m.G1
	if ib == 1 {
		d = H
		e = bU
		f = h
		g = 0
		goto a
	}
	s = ia
	goto bo
bp:
	m.StepsLeft = b - 1
	id = Fn3427(m, H, s)
	a = m.M
	b = m.StepsLeft
	dm = 1
	ie = m.G1
	if ie == dm {
		d = H
		e = s
		f = h
		g = dm
		goto a
	}
	bV = id
	goto bq
br:
	*(*int32)(unsafe.Add(a, _consts[15])) = bV
	ih = 1
	ii = m.G0
	dn = 16
	bW = ii - dn
	m.G0 = bW
	do = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bW)+12)) = do
	ij = *(*int32)(unsafe.Add(a, uint32(do+28)))
	*(*uint8)(unsafe.Add(a, uint32(ij+260))) = uint8(ih)
	m.G0 = bW + dn
	ik = *(*int32)(unsafe.Add(a, _consts[15]))
	aP = ik
	goto bs
bt:
	dp = 0
	im = m.G1
	if im == 2 {
		goto em
	}
	q = aP
	n = 16885769
	aQ = 384
	aR = 1
	bX = dp
en:
	iw = m.G1
	if iw == 2 {
		goto eo
	}
	t = dp
ep:
	iD = m.G1
	dq = 0
	if base.B2i32(iD == dq)|base.B2i32(t == dq) != 0 {
		goto eq
	}
	u = bX
er:
	iG = m.G1
	if base.B2i32(iG == 0)|base.B2i32(t == 1) != 0 {
		goto es
	}
et:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(t == 2) != 0 {
		goto eu
	}
	aS = q
ev:
	iL = m.G1
	if base.B2i32(iL == 0)|base.B2i32(t == 3) != 0 {
		goto ew
	}
	bY = n
ex:
	iO = m.G1
	if base.B2i32(iO == 0)|base.B2i32(t == 4) != 0 {
		goto ey
	}
o:
	iZ = m.G1
	if iZ == 1 {
		d = aP
		e = s
		f = h
		g = 2
		goto a
	}
	goto bu
em:
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip - 20
	iq = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(iq)))
	ir = *(*int32)(unsafe.Add(a, uint32(I)))
	is = *(*int32)(unsafe.Add(a, uint32(I)+8))
	it = *(*int32)(unsafe.Add(a, uint32(I)+12))
	iu = *(*int32)(unsafe.Add(a, uint32(I)+16))
	iv = *(*int32)(unsafe.Add(a, uint32(I)+4))
	q = ir
	n = iv
	aQ = is
	aR = it
	bX = iu
	goto en
c:
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = N
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU + 4
	iV = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(O))) = J
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = L
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY + 20
	goto o
eo:
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz - 4
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	t = iC
	goto ep
eq:
	m.StepsLeft = b - 1
	iE = Fn7940(m, n)
	a = m.M
	b = m.StepsLeft
	iF = m.G1
	if iF == 1 {
		J = q
		K = n
		L = bX
		N = 0
		goto c
	}
	u = iE
	goto er
es:
	m.StepsLeft = b - 1
	Fn8682(m, q, u, aQ, aR, 2)
	a = m.M
	b = m.StepsLeft
	dr = 1
	iH = m.G1
	if iH == dr {
		J = q
		K = n
		L = u
		N = dr
		goto c
	}
	goto et
eu:
	m.StepsLeft = b - 1
	iJ = Fn3433(m, q, 0, 10)
	a = m.M
	b = m.StepsLeft
	iK = m.G1
	if iK == 1 {
		J = q
		K = n
		L = u
		N = 2
		goto c
	}
	aS = iJ
	goto ev
ew:
	m.StepsLeft = b - 1
	iM = Fn7940(m, n)
	a = m.M
	b = m.StepsLeft
	iN = m.G1
	if iN == 1 {
		J = aS
		K = n
		L = u
		N = 3
		goto c
	}
	bY = iM
	goto ex
ey:
	ds = 1
	m.StepsLeft = b - 1
	Fn8682(m, aS, bY, aQ, aR, ds)
	a = m.M
	b = m.StepsLeft
	iP = m.G1
	if iP == ds {
		J = aS
		K = bY
		L = u
		N = 4
		goto c
	}
	goto o
bv:
	i1 = *(*int32)(unsafe.Add(a, _consts[15]))
	P = i1
	goto bw
bx:
	m.StepsLeft = b - 1
	i3 = Fn7939(m, 16890032, 8)
	a = m.M
	b = m.StepsLeft
	i4 = m.G1
	if i4 == 1 {
		d = P
		e = s
		f = h
		g = 3
		goto a
	}
	Q = i3
	goto by
bz:
	m.StepsLeft = b - 1
	i6 = Fn3427(m, P, Q)
	a = m.M
	b = m.StepsLeft
	i7 = m.G1
	if i7 == 1 {
		d = P
		e = Q
		f = h
		g = 4
		goto a
	}
	v = i6
	goto bA
bB:
	*(*int32)(unsafe.Add(a, _consts[16])) = v
	goto bC
bD:
	m.StepsLeft = b - 1
	ja = Fn7939(m, 16871089, 6)
	a = m.M
	b = m.StepsLeft
	jb = m.G1
	if jb == 1 {
		d = v
		e = Q
		f = h
		g = 5
		goto a
	}
	R = ja
	goto bE
bF:
	dt = 1
	m.StepsLeft = b - 1
	Fn3468(m, v, R, 385, dt)
	a = m.M
	b = m.StepsLeft
	jd = m.G1
	if jd == dt {
		d = v
		e = R
		f = h
		g = 6
		goto a
	}
	goto bG
bH:
	jf = *(*int32)(unsafe.Add(a, _consts[16]))
	S = jf
	goto bI
bJ:
	m.StepsLeft = b - 1
	jh = Fn7939(m, 16942860, 2)
	a = m.M
	b = m.StepsLeft
	ji = m.G1
	if ji == 1 {
		d = S
		e = R
		f = h
		g = 7
		goto a
	}
	w = jh
	goto bK
bL:
	du = 1
	m.StepsLeft = b - 1
	Fn3468(m, S, w, 385, du)
	a = m.M
	b = m.StepsLeft
	jk = m.G1
	if jk == du {
		d = S
		e = w
		f = h
		g = 8
		goto a
	}
	goto bM
bN:
	jm = *(*int32)(unsafe.Add(a, _consts[16]))
	aT = jm
	goto bO
bP:
	dv = 0
	jo = m.G1
	if jo == 2 {
		goto ez
	}
	bZ = aT
	aV = 16857008
	b0 = 386
	b1 = dv
eA:
	jx = m.G1
	if jx == 2 {
		goto eB
	}
	b2 = dv
eC:
	jE = m.G1
	dw = 0
	if base.B2i32(jE == dw)|base.B2i32(b2 == dw) != 0 {
		goto eD
	}
	b3 = aV
eE:
	jH = m.G1
	if base.B2i32(jH == 0)|base.B2i32(b2 == 1) != 0 {
		goto eF
	}
p:
	jS = m.G1
	if jS == 1 {
		d = aT
		e = w
		f = h
		g = 9
		goto a
	}
	goto bQ
ez:
	jp = m.G2
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = jr - 16
	js = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(js)))
	jt = *(*int32)(unsafe.Add(a, uint32(aU)))
	ju = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	jv = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	jw = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	bZ = jt
	aV = ju
	b0 = jv
	b1 = jw
	goto eA
q:
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = dz
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN + 4
	jO = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = bZ
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = dy
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = b0
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = b1
	jP = m.G2
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = jR + 16
	goto p
eB:
	jy = m.G2
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = jA - 4
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	b2 = jD
	goto eC
eD:
	m.StepsLeft = b - 1
	jF = Fn7940(m, aV)
	a = m.M
	b = m.StepsLeft
	jG = m.G1
	if jG == 1 {
		dy = aV
		dz = 0
		goto q
	}
	b3 = jF
	goto eE
eF:
	m.StepsLeft = b - 1
	Fn8682(m, bZ, b3, b0, b1, 2)
	a = m.M
	b = m.StepsLeft
	dx = 1
	jI = m.G1
	if jI == dx {
		dy = b3
		dz = dx
		goto q
	}
	goto p
bR:
	jU = *(*int32)(unsafe.Add(a, _consts[16]))
	T = jU
	goto bS
bT:
	m.StepsLeft = b - 1
	jW = Fn7939(m, 16795630, 5)
	a = m.M
	b = m.StepsLeft
	jX = m.G1
	if jX == 1 {
		d = T
		e = w
		f = h
		g = 10
		goto a
	}
	U = jW
	goto bU
bV:
	m.StepsLeft = b - 1
	Fn3468(m, T, U, 387, 0)
	a = m.M
	b = m.StepsLeft
	jZ = m.G1
	if jZ == 1 {
		d = T
		e = U
		f = h
		g = 11
		goto a
	}
	goto bW
bX:
	j1 = *(*int32)(unsafe.Add(a, _consts[16]))
	V = j1
	goto bY
bZ:
	m.StepsLeft = b - 1
	j3 = Fn7939(m, 16856140, 13)
	a = m.M
	b = m.StepsLeft
	j4 = m.G1
	if j4 == 1 {
		d = V
		e = U
		f = h
		g = 12
		goto a
	}
	W = j3
	goto b0
b1:
	m.StepsLeft = b - 1
	Fn3468(m, V, W, 388, 0)
	a = m.M
	b = m.StepsLeft
	j6 = m.G1
	if j6 == 1 {
		d = V
		e = W
		f = h
		g = 13
		goto a
	}
	goto b2
b3:
	j8 = *(*int32)(unsafe.Add(a, _consts[16]))
	X = j8
	goto b4
b5:
	m.StepsLeft = b - 1
	ka = Fn7939(m, 16856230, 12)
	a = m.M
	b = m.StepsLeft
	kb = m.G1
	if kb == 1 {
		d = X
		e = W
		f = h
		g = 14
		goto a
	}
	Y = ka
	goto b6
b7:
	m.StepsLeft = b - 1
	Fn3468(m, X, Y, 389, 0)
	a = m.M
	b = m.StepsLeft
	kd = m.G1
	if kd == 1 {
		d = X
		e = Y
		f = h
		g = 15
		goto a
	}
	goto b8
b9:
	kf = *(*int32)(unsafe.Add(a, _consts[16]))
	Z = kf
	goto ca
cb:
	m.StepsLeft = b - 1
	kh = Fn7939(m, 16942825, 2)
	a = m.M
	b = m.StepsLeft
	ki = m.G1
	if ki == 1 {
		d = Z
		e = Y
		f = h
		g = 16
		goto a
	}
	aa = kh
	goto cc
cd:
	dA = 1
	m.StepsLeft = b - 1
	Fn3468(m, Z, aa, 390, dA)
	a = m.M
	b = m.StepsLeft
	kk = m.G1
	if kk == dA {
		d = Z
		e = aa
		f = h
		g = 17
		goto a
	}
	goto ce
cf:
	km = *(*int32)(unsafe.Add(a, _consts[16]))
	ab = km
	goto cg
ch:
	m.StepsLeft = b - 1
	ko = Fn7939(m, 16797385, 7)
	a = m.M
	b = m.StepsLeft
	kp = m.G1
	if kp == 1 {
		d = ab
		e = aa
		f = h
		g = 18
		goto a
	}
	ac = ko
	goto ci
cj:
	m.StepsLeft = b - 1
	Fn3468(m, ab, ac, 391, 0)
	a = m.M
	b = m.StepsLeft
	kr = m.G1
	if kr == 1 {
		d = ab
		e = ac
		f = h
		g = 19
		goto a
	}
	goto ck
cl:
	kt = *(*int32)(unsafe.Add(a, _consts[16]))
	ad = kt
	goto cm
cn:
	m.StepsLeft = b - 1
	kv = Fn7939(m, 16783770, 3)
	a = m.M
	b = m.StepsLeft
	kw = m.G1
	if kw == 1 {
		d = ad
		e = ac
		f = h
		g = 20
		goto a
	}
	ae = kv
	goto co
cp:
	m.StepsLeft = b - 1
	Fn3468(m, ad, ae, 392, 0)
	a = m.M
	b = m.StepsLeft
	ky = m.G1
	if ky == 1 {
		d = ad
		e = ae
		f = h
		g = 21
		goto a
	}
	goto cq
cr:
	kA = *(*int32)(unsafe.Add(a, _consts[16]))
	af = kA
	goto cs
ct:
	m.StepsLeft = b - 1
	kC = Fn7939(m, 16787299, 6)
	a = m.M
	b = m.StepsLeft
	kD = m.G1
	if kD == 1 {
		d = af
		e = ae
		f = h
		g = 22
		goto a
	}
	ag = kC
	goto cu
cv:
	m.StepsLeft = b - 1
	Fn3468(m, af, ag, 393, -1)
	a = m.M
	b = m.StepsLeft
	kF = m.G1
	if kF == 1 {
		d = af
		e = ag
		f = h
		g = 23
		goto a
	}
	goto cw
cx:
	kH = *(*int32)(unsafe.Add(a, _consts[16]))
	ah = kH
	goto cy
cz:
	m.StepsLeft = b - 1
	kJ = Fn7939(m, 16984545, 7)
	a = m.M
	b = m.StepsLeft
	kK = m.G1
	if kK == 1 {
		d = ah
		e = ag
		f = h
		g = 24
		goto a
	}
	ai = kJ
	goto cA
cB:
	m.StepsLeft = b - 1
	Fn3468(m, ah, ai, 394, 0)
	a = m.M
	b = m.StepsLeft
	kM = m.G1
	if kM == 1 {
		d = ah
		e = ai
		f = h
		g = 25
		goto a
	}
	goto cC
cD:
	kO = *(*int32)(unsafe.Add(a, _consts[16]))
	aj = kO
	goto cE
cF:
	m.StepsLeft = b - 1
	kQ = Fn7939(m, 16787296, 9)
	a = m.M
	b = m.StepsLeft
	kR = m.G1
	if kR == 1 {
		d = aj
		e = ai
		f = h
		g = 26
		goto a
	}
	ak = kQ
	goto cG
cH:
	m.StepsLeft = b - 1
	Fn3468(m, aj, ak, 395, -1)
	a = m.M
	b = m.StepsLeft
	kT = m.G1
	if kT == 1 {
		d = aj
		e = ak
		f = h
		g = 27
		goto a
	}
	goto cI
cJ:
	kV = *(*int32)(unsafe.Add(a, _consts[16]))
	al = kV
	goto cK
cL:
	m.StepsLeft = b - 1
	kX = Fn7939(m, 16984542, 10)
	a = m.M
	b = m.StepsLeft
	kY = m.G1
	if kY == 1 {
		d = al
		e = ak
		f = h
		g = 28
		goto a
	}
	am = kX
	goto cM
cN:
	m.StepsLeft = b - 1
	Fn3468(m, al, am, 396, 0)
	a = m.M
	b = m.StepsLeft
	k0 = m.G1
	if k0 == 1 {
		d = al
		e = am
		f = h
		g = 29
		goto a
	}
	goto cO
cP:
	k2 = *(*int32)(unsafe.Add(a, _consts[16]))
	an = k2
	goto cQ
cR:
	m.StepsLeft = b - 1
	k4 = Fn7939(m, 16811245, 4)
	a = m.M
	b = m.StepsLeft
	k5 = m.G1
	if k5 == 1 {
		d = an
		e = am
		f = h
		g = 30
		goto a
	}
	ao = k4
	goto cS
cT:
	m.StepsLeft = b - 1
	Fn3468(m, an, ao, 397, 0)
	a = m.M
	b = m.StepsLeft
	k7 = m.G1
	if k7 == 1 {
		d = an
		e = ao
		f = h
		g = 31
		goto a
	}
	goto cU
cV:
	k9 = *(*int32)(unsafe.Add(a, _consts[16]))
	ap = k9
	goto cW
cX:
	m.StepsLeft = b - 1
	lb = Fn7939(m, 16856339, 6)
	a = m.M
	b = m.StepsLeft
	lc = m.G1
	if lc == 1 {
		d = ap
		e = ao
		f = h
		g = 32
		goto a
	}
	aq = lb
	goto cY
cZ:
	m.StepsLeft = b - 1
	Fn3468(m, ap, aq, 398, 0)
	a = m.M
	b = m.StepsLeft
	le = m.G1
	if le == 1 {
		d = ap
		e = aq
		f = h
		g = 33
		goto a
	}
	goto c0
c1:
	lg = *(*int32)(unsafe.Add(a, _consts[16]))
	ar = lg
	goto c2
c3:
	m.StepsLeft = b - 1
	li = Fn7939(m, 16864664, 4)
	a = m.M
	b = m.StepsLeft
	lj = m.G1
	if lj == 1 {
		d = ar
		e = aq
		f = h
		g = 34
		goto a
	}
	as = li
	goto c4
c5:
	m.StepsLeft = b - 1
	Fn3468(m, ar, as, 398, 0)
	a = m.M
	b = m.StepsLeft
	ll = m.G1
	if ll == 1 {
		d = ar
		e = as
		f = h
		g = 35
		goto a
	}
	goto c6
c7:
	ln = *(*int32)(unsafe.Add(a, _consts[15]))
	at = ln
	goto c8
c9:
	m.StepsLeft = b - 1
	lp = Fn7939(m, 16804053, 5)
	a = m.M
	b = m.StepsLeft
	lq = m.G1
	if lq == 1 {
		d = at
		e = as
		f = h
		g = 36
		goto a
	}
	au = lp
	goto da
db:
	ls = *(*int32)(unsafe.Add(a, _consts[14]))
	k = ls
	goto dc
dd:
	lu = m.G1
	if lu == 2 {
		goto eG
	}
	b5 = at
	b6 = au
	aX = k
eH:
	lC = m.G1
	if lC == 2 {
		goto eI
	}
	b7 = 0
eJ:
	lJ = m.G1
	dB = 0
	if base.B2i32(lJ == dB)|base.B2i32(b7 == dB) != 0 {
		goto eK
	}
	aY = aX
eL:
	lM = m.G1
	if base.B2i32(lM == 0)|base.B2i32(b7 == 1) != 0 {
		goto eM
	}
eN:
	lO = m.G1
	if lO == 0 {
		goto eO
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	lY = m.G1
	if lY == 1 {
		d = at
		e = au
		f = k
		g = 37
		goto a
	}
	x = dF
	goto de
eG:
	lv = m.G2
	lw = m.G2
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	*(*int32)(unsafe.Add(a, uint32(lv))) = lx - 12
	ly = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(ly)))
	lz = *(*int32)(unsafe.Add(a, uint32(b4)))
	lA = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	lB = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	b5 = lz
	b6 = lA
	aX = lB
	goto eH
s:
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = dE
	lR = m.G2
	lS = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(lR))) = lT + 4
	lU = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = b5
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = b6
	*(*int32)(unsafe.Add(a, uint32(b8)+8)) = dD
	lV = m.G2
	lW = m.G2
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	*(*int32)(unsafe.Add(a, uint32(lV))) = lX + 12
	dF = 0
	goto r
eI:
	lD = m.G2
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(lD))) = lF - 4
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	b7 = lI
	goto eJ
eK:
	m.StepsLeft = b - 1
	lK = Fn3423(m, b5, b6, aX)
	a = m.M
	b = m.StepsLeft
	lL = m.G1
	if lL == 1 {
		dD = aX
		dE = 0
		goto s
	}
	aY = lK
	goto eL
eM:
	m.StepsLeft = b - 1
	Fn8806(m, aY)
	a = m.M
	b = m.StepsLeft
	dC = 1
	lN = m.G1
	if lN == dC {
		dD = aY
		dE = dC
		goto s
	}
	goto eN
eO:
	dF = aY
	goto r
df:
	*(*int32)(unsafe.Add(a, _consts[17])) = x
	goto dg
dh:
	m.StepsLeft = b - 1
	l1 = Fn7939(m, 16865213, 10)
	a = m.M
	b = m.StepsLeft
	l2 = m.G1
	if l2 == 1 {
		d = x
		e = au
		f = k
		g = 38
		goto a
	}
	aZ = l1
	goto di
dj:
	m.StepsLeft = b - 1
	Fn3468(m, x, aZ, 399, 0)
	a = m.M
	b = m.StepsLeft
	l4 = m.G1
	if l4 == 1 {
		d = x
		e = aZ
		f = k
		g = 39
		goto a
	}
	goto dk
dl:
	l6 = *(*int32)(unsafe.Add(a, _consts[17]))
	l7 = *(*int32)(unsafe.Add(a, _consts[16]))
	a0 = l6
	r = l7
	goto dm
dn:
	l9 = m.G1
	if l9 == 2 {
		goto eP
	}
	b9 = a0
	ca = r
eQ:
	mg = m.G1
	mh = m.G1
	if mh == 2 {
		goto eR
	}
	dH = 0
eS:
	if base.B2i32(mg == 0)|base.B2i32(dH == 0) != 0 {
		goto eT
	}
t:
	my = m.G1
	if my == 1 {
		d = a0
		e = r
		f = k
		g = 40
		goto a
	}
	goto do
eP:
	ma = m.G2
	mb = m.G2
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	*(*int32)(unsafe.Add(a, uint32(ma))) = mc - 8
	md = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(md)))
	me = *(*int32)(unsafe.Add(a, uint32(dG)))
	mf = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	b9 = me
	ca = mf
	goto eQ
eU:
	mp = m.G2
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	*(*int32)(unsafe.Add(a, uint32(mq))) = dI
	mr = m.G2
	ms = m.G2
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	*(*int32)(unsafe.Add(a, uint32(mr))) = mt + 4
	mu = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(mu)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = b9
	*(*int32)(unsafe.Add(a, uint32(dJ)+4)) = ca
	mv = m.G2
	mw = m.G2
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	*(*int32)(unsafe.Add(a, uint32(mv))) = mx + 8
	goto t
eR:
	mi = m.G2
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	*(*int32)(unsafe.Add(a, uint32(mi))) = mk - 4
	ml = m.G2
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	dH = mn
	goto eS
eT:
	dI = 0
	m.StepsLeft = b - 1
	Fn3430(m, b9, ca, dI)
	a = m.M
	b = m.StepsLeft
	mo = m.G1
	if mo == 1 {
		goto eU
	}
	goto t
dp:
	mA = *(*int32)(unsafe.Add(a, _consts[17]))
	a1 = mA
	goto dq
dr:
	mC = m.G1
	if mC == 2 {
		goto eV
	}
	a3 = a1
	av = 16787299
	cb = 400
	cc = -1
eW:
	mL = m.G1
	if mL == 2 {
		goto eX
	}
	a4 = 0
eY:
	mS = m.G1
	dK = 0
	if base.B2i32(mS == dK)|base.B2i32(a4 == dK) != 0 {
		goto eZ
	}
	a5 = a3
e0:
	mV = m.G1
	if base.B2i32(mV == 0)|base.B2i32(a4 == 1) != 0 {
		goto e1
	}
	cd = av
e2:
	mY = m.G1
	if base.B2i32(mY == 0)|base.B2i32(a4 == 2) != 0 {
		goto e3
	}
u:
	m9 = m.G1
	if m9 == 1 {
		d = a1
		e = r
		f = k
		g = 41
		goto a
	}
	goto ds
eV:
	mD = m.G2
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mD))) = mF - 16
	mG = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(mG)))
	mH = *(*int32)(unsafe.Add(a, uint32(a2)))
	mI = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	mJ = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	mK = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	a3 = mH
	av = mI
	cb = mJ
	cc = mK
	goto eW
e:
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(m1))) = cg
	m2 = m.G2
	m3 = m.G2
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	*(*int32)(unsafe.Add(a, uint32(m2))) = m4 + 4
	m5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = ce
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = cf
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = cb
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = cc
	m6 = m.G2
	m7 = m.G2
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	*(*int32)(unsafe.Add(a, uint32(m6))) = m8 + 16
	goto u
eX:
	mM = m.G2
	mN = m.G2
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	*(*int32)(unsafe.Add(a, uint32(mM))) = mO - 4
	mP = m.G2
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	a4 = mR
	goto eY
eZ:
	dL = 0
	m.StepsLeft = b - 1
	mT = Fn3433(m, a3, dL, 10)
	a = m.M
	b = m.StepsLeft
	mU = m.G1
	if mU == 1 {
		ce = a3
		cf = av
		cg = dL
		goto e
	}
	a5 = mT
	goto e0
e1:
	m.StepsLeft = b - 1
	mW = Fn7940(m, av)
	a = m.M
	b = m.StepsLeft
	dM = 1
	mX = m.G1
	if mX == dM {
		ce = a5
		cf = av
		cg = dM
		goto e
	}
	cd = mW
	goto e2
e3:
	dN = 1
	m.StepsLeft = b - 1
	Fn8682(m, a5, cd, cb, cc, dN)
	a = m.M
	b = m.StepsLeft
	mZ = m.G1
	if mZ == dN {
		ce = a5
		cf = cd
		cg = 2
		goto e
	}
	goto u
dt:
	nb = *(*int32)(unsafe.Add(a, _consts[17]))
	a7 = nb
	goto du
dv:
	nd = m.G1
	if nd == 2 {
		goto e4
	}
	a9 = a7
	aw = 16787296
	ch = 401
	ci = -1
e5:
	nm = m.G1
	if nm == 2 {
		goto e6
	}
	ba = 0
e7:
	nt = m.G1
	dO = 0
	if base.B2i32(nt == dO)|base.B2i32(ba == dO) != 0 {
		goto e8
	}
	bb = a9
e9:
	nw = m.G1
	if base.B2i32(nw == 0)|base.B2i32(ba == 1) != 0 {
		goto fa
	}
	cj = aw
fb:
	nz = m.G1
	if base.B2i32(nz == 0)|base.B2i32(ba == 2) != 0 {
		goto fc
	}
v:
	nK = m.G1
	if nK == 1 {
		d = a7
		e = r
		f = k
		g = 42
		goto a
	}
	goto dw
e4:
	ne = m.G2
	nf = m.G2
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	*(*int32)(unsafe.Add(a, uint32(ne))) = ng - 16
	nh = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(nh)))
	ni = *(*int32)(unsafe.Add(a, uint32(a8)))
	nj = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	nk = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	nl = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	a9 = ni
	aw = nj
	ch = nk
	ci = nl
	goto e5
f:
	nB = m.G2
	nC = *(*int32)(unsafe.Add(a, uint32(nB)))
	*(*int32)(unsafe.Add(a, uint32(nC))) = cm
	nD = m.G2
	nE = m.G2
	nF = *(*int32)(unsafe.Add(a, uint32(nE)))
	*(*int32)(unsafe.Add(a, uint32(nD))) = nF + 4
	nG = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(nG)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = ck
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = cl
	*(*int32)(unsafe.Add(a, uint32(bc)+8)) = ch
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = ci
	nH = m.G2
	nI = m.G2
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	*(*int32)(unsafe.Add(a, uint32(nH))) = nJ + 16
	goto v
e6:
	nn = m.G2
	no = m.G2
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(nn))) = np - 4
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	ba = ns
	goto e7
e8:
	dP = 0
	m.StepsLeft = b - 1
	nu = Fn3433(m, a9, dP, 10)
	a = m.M
	b = m.StepsLeft
	nv = m.G1
	if nv == 1 {
		ck = a9
		cl = aw
		cm = dP
		goto f
	}
	bb = nu
	goto e9
fa:
	m.StepsLeft = b - 1
	nx = Fn7940(m, aw)
	a = m.M
	b = m.StepsLeft
	dQ = 1
	ny = m.G1
	if ny == dQ {
		ck = bb
		cl = aw
		cm = dQ
		goto f
	}
	cj = nx
	goto fb
fc:
	dR = 1
	m.StepsLeft = b - 1
	Fn8682(m, bb, cj, ch, ci, dR)
	a = m.M
	b = m.StepsLeft
	nA = m.G1
	if nA == dR {
		ck = bb
		cl = cj
		cm = 2
		goto f
	}
	goto v
dx:
	nM = *(*int32)(unsafe.Add(a, _consts[15]))
	ax = nM
	goto dy
dz:
	m.StepsLeft = b - 1
	nO = Fn7939(m, 16873872, 4)
	a = m.M
	b = m.StepsLeft
	nP = m.G1
	if nP == 1 {
		d = ax
		e = r
		f = k
		g = 43
		goto a
	}
	y = nO
	goto dA
dB:
	nR = *(*int32)(unsafe.Add(a, _consts[17]))
	i = nR
	goto dC
dD:
	nT = m.G1
	if nT == 2 {
		goto fd
	}
	co = ax
	cp = y
	bd = i
fe:
	n1 = m.G1
	if n1 == 2 {
		goto ff
	}
	cq = 0
fg:
	n8 = m.G1
	dS = 0
	if base.B2i32(n8 == dS)|base.B2i32(cq == dS) != 0 {
		goto fh
	}
	be = bd
fi:
	ob = m.G1
	if base.B2i32(ob == 0)|base.B2i32(cq == 1) != 0 {
		goto fj
	}
fk:
	od = m.G1
	if od == 0 {
		goto fl
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	on = m.G1
	if on == 1 {
		d = ax
		e = y
		f = i
		g = 44
		goto a
	}
	ay = dW
	goto dE
fd:
	nU = m.G2
	nV = m.G2
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	*(*int32)(unsafe.Add(a, uint32(nU))) = nW - 12
	nX = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(nX)))
	nY = *(*int32)(unsafe.Add(a, uint32(cn)))
	nZ = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	n0 = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	co = nY
	cp = nZ
	bd = n0
	goto fe
x:
	oe = m.G2
	of = *(*int32)(unsafe.Add(a, uint32(oe)))
	*(*int32)(unsafe.Add(a, uint32(of))) = dV
	og = m.G2
	oh = m.G2
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	*(*int32)(unsafe.Add(a, uint32(og))) = oi + 4
	oj = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(oj)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = co
	*(*int32)(unsafe.Add(a, uint32(cr)+4)) = cp
	*(*int32)(unsafe.Add(a, uint32(cr)+8)) = dU
	ok = m.G2
	ol = m.G2
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	*(*int32)(unsafe.Add(a, uint32(ok))) = om + 12
	dW = 0
	goto w
ff:
	n2 = m.G2
	n3 = m.G2
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	*(*int32)(unsafe.Add(a, uint32(n2))) = n4 - 4
	n5 = m.G2
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	cq = n7
	goto fg
fh:
	m.StepsLeft = b - 1
	n9 = Fn3423(m, co, cp, bd)
	a = m.M
	b = m.StepsLeft
	oa = m.G1
	if oa == 1 {
		dU = bd
		dV = 0
		goto x
	}
	be = n9
	goto fi
fj:
	m.StepsLeft = b - 1
	Fn8806(m, be)
	a = m.M
	b = m.StepsLeft
	dT = 1
	oc = m.G1
	if oc == dT {
		dU = be
		dV = dT
		goto x
	}
	goto fk
fl:
	dW = be
	goto w
dF:
	*(*int32)(unsafe.Add(a, _consts[18])) = ay
	goto dG
dH:
	dX = 0
	oq = m.G1
	if oq == 2 {
		goto fm
	}
	j = ay
	bf = 402
fn:
	ox = m.G1
	if ox == 2 {
		goto fo
	}
	bg = dX
fp:
	oE = m.G1
	if oE != 0 {
		goto fq
	}
	dZ = base.B2i32(j == 0)
fr:
	oF = m.G1
	if oF == 0 {
		goto fs
	}
ft:
	oH = m.G1
	d4 = 0
	if base.B2i32(oH == d4)|base.B2i32(bg == d4) != 0 {
		goto fu
	}
fv:
	oJ = m.G1
	if oJ == 0 {
		goto y
	}
g:
	oK = m.G1
	if base.B2i32(oK == 0)|base.B2i32(bg == 1) != 0 {
		goto fw
	}
fx:
	oM = m.G1
	if oM == 0 {
		goto fy
	}
fz:
	oN = m.G1
	if oN == 0 {
		goto fA
	}
	cs = j
fB:
	oP = m.G1
	if base.B2i32(oP == 0)|base.B2i32(bg == 2) != 0 {
		goto fC
	}
fD:
	oR = m.G1
	if oR == 0 {
		goto fE
	}
y:
	o1 = m.G1
	if o1 == 1 {
		d = ay
		e = y
		f = i
		g = 45
		goto a
	}
	goto dI
fm:
	or = m.G2
	os = m.G2
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	*(*int32)(unsafe.Add(a, uint32(or))) = ot - 8
	ou = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(ou)))
	ov = *(*int32)(unsafe.Add(a, uint32(dY)))
	ow = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	j = ov
	bf = ow
	goto fn
h:
	oS = m.G2
	oT = *(*int32)(unsafe.Add(a, uint32(oS)))
	*(*int32)(unsafe.Add(a, uint32(oT))) = cu
	oU = m.G2
	oV = m.G2
	oW = *(*int32)(unsafe.Add(a, uint32(oV)))
	*(*int32)(unsafe.Add(a, uint32(oU))) = oW + 4
	oX = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(oX)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = ct
	*(*int32)(unsafe.Add(a, uint32(d6)+4)) = bf
	oY = m.G2
	oZ = m.G2
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	*(*int32)(unsafe.Add(a, uint32(oY))) = o0 + 8
	goto y
fo:
	oy = m.G2
	oz = m.G2
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	*(*int32)(unsafe.Add(a, uint32(oy))) = oA - 4
	oB = m.G2
	oC = *(*int32)(unsafe.Add(a, uint32(oB)))
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	bg = oD
	goto fp
fq:
	dZ = dX
	goto fr
fs:
	if dZ != 0 {
		goto g
	}
	if j&3 != 0 {
		goto g
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if d0&31 != 2 {
		goto g
	}
	d1 = 8194
	if d0&d1 == d1 {
		goto fz
	}
	*(*int32)(unsafe.Add(a, uint32(j+68))) = bf
	oG = *(*int32)(unsafe.Add(a, uint32(j)))
	az = oG
fF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d2 = az | 131072
	if az != d2 {
		goto fG
	}
fH:
	goto ft
fG:
	bh = *(*int32)(unsafe.Add(a, uint32(j)))
	if az == bh {
		goto fI
	}
	d3 = bh
fJ:
	*(*int32)(unsafe.Add(a, uint32(j))) = d3
	if bh != az {
		az = bh
		goto fF
	}
	goto fH
fI:
	d3 = d2
	goto fJ
fu:
	m.StepsLeft = b - 1
	Fn3399(m, j, 4721, bf)
	a = m.M
	b = m.StepsLeft
	oI = m.G1
	if oI == 1 {
		ct = j
		cu = 0
		goto h
	}
	goto fv
fw:
	m.StepsLeft = b - 1
	Fn3996(m, j, 2)
	a = m.M
	b = m.StepsLeft
	d5 = 1
	oL = m.G1
	if oL == d5 {
		ct = j
		cu = d5
		goto h
	}
	goto fx
fy:
	base.Wasm_trap_unreachable()
	for {
	}
fA:
	oO = *(*int32)(unsafe.Add(a, _consts[19]))
	cs = oO
	goto fB
fC:
	m.StepsLeft = b - 1
	Fn3993(m, cs, 16803866, 0)
	a = m.M
	b = m.StepsLeft
	oQ = m.G1
	if oQ == 1 {
		ct = cs
		cu = 2
		goto h
	}
	goto fD
fE:
	base.Wasm_trap_unreachable()
	for {
	}
dJ:
	o3 = *(*int32)(unsafe.Add(a, _consts[18]))
	aA = o3
	goto dK
dL:
	m.StepsLeft = b - 1
	o5 = Fn7939(m, 16779594, 15)
	a = m.M
	b = m.StepsLeft
	o6 = m.G1
	if o6 == 1 {
		d = aA
		e = y
		f = i
		g = 46
		goto a
	}
	aB = o5
	goto dM
dN:
	d7 = 1
	m.StepsLeft = b - 1
	Fn3468(m, aA, aB, 403, d7)
	a = m.M
	b = m.StepsLeft
	o8 = m.G1
	if o8 == d7 {
		d = aA
		e = aB
		f = i
		g = 47
		goto a
	}
	goto dO
dP:
	pa = *(*int32)(unsafe.Add(a, _consts[18]))
	aC = pa
	goto dQ
dR:
	m.StepsLeft = b - 1
	pc = Fn7939(m, 16795630, 5)
	a = m.M
	b = m.StepsLeft
	pd = m.G1
	if pd == 1 {
		d = aC
		e = aB
		f = i
		g = 48
		goto a
	}
	aD = pc
	goto dS
dT:
	m.StepsLeft = b - 1
	Fn3468(m, aC, aD, 404, 0)
	a = m.M
	b = m.StepsLeft
	pf = m.G1
	if pf == 1 {
		d = aC
		e = aD
		f = i
		g = 49
		goto a
	}
	goto dU
dV:
	ph = *(*int32)(unsafe.Add(a, _consts[18]))
	aE = ph
	goto dW
dX:
	m.StepsLeft = b - 1
	pj = Fn7939(m, 16871089, 6)
	a = m.M
	b = m.StepsLeft
	pk = m.G1
	if pk == 1 {
		d = aE
		e = aD
		f = i
		g = 50
		goto a
	}
	aF = pj
	goto dY
dZ:
	d8 = 1
	m.StepsLeft = b - 1
	Fn3468(m, aE, aF, 405, d8)
	a = m.M
	b = m.StepsLeft
	pm = m.G1
	if pm == d8 {
		d = aE
		e = aF
		f = i
		g = 51
		goto a
	}
	goto d0
d1:
	po = *(*int32)(unsafe.Add(a, _consts[18]))
	aG = po
	goto d2
d3:
	m.StepsLeft = b - 1
	pq = Fn7939(m, 16942860, 2)
	a = m.M
	b = m.StepsLeft
	pr = m.G1
	if pr == 1 {
		d = aG
		e = aF
		f = i
		g = 52
		goto a
	}
	z = pq
	goto d4
d5:
	d9 = 1
	m.StepsLeft = b - 1
	Fn3468(m, aG, z, 405, d9)
	a = m.M
	b = m.StepsLeft
	pt = m.G1
	if pt == d9 {
		d = aG
		e = z
		f = i
		g = 53
		goto a
	}
	goto d6
d7:
	pv = *(*int32)(unsafe.Add(a, _consts[18]))
	bi = pv
	goto d8
d9:
	ea = 0
	px = m.G1
	if px == 2 {
		goto fK
	}
	cv = bi
	bk = 16857008
	cw = 406
	cx = ea
fL:
	pG = m.G1
	if pG == 2 {
		goto fM
	}
	cy = ea
fN:
	pN = m.G1
	eb = 0
	if base.B2i32(pN == eb)|base.B2i32(cy == eb) != 0 {
		goto fO
	}
	cz = bk
fP:
	pQ = m.G1
	if base.B2i32(pQ == 0)|base.B2i32(cy == 1) != 0 {
		goto fQ
	}
z:
	p1 = m.G1
	if p1 == 1 {
		d = bi
		e = z
		f = i
		g = 54
		goto a
	}
	goto ea
fK:
	py = m.G2
	pz = m.G2
	pA = *(*int32)(unsafe.Add(a, uint32(pz)))
	*(*int32)(unsafe.Add(a, uint32(py))) = pA - 16
	pB = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(pB)))
	pC = *(*int32)(unsafe.Add(a, uint32(bj)))
	pD = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	pE = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	pF = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	cv = pC
	bk = pD
	cw = pE
	cx = pF
	goto fL
A:
	pS = m.G2
	pT = *(*int32)(unsafe.Add(a, uint32(pS)))
	*(*int32)(unsafe.Add(a, uint32(pT))) = ee
	pU = m.G2
	pV = m.G2
	pW = *(*int32)(unsafe.Add(a, uint32(pV)))
	*(*int32)(unsafe.Add(a, uint32(pU))) = pW + 4
	pX = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(pX)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = cv
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = ed
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = cw
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = cx
	pY = m.G2
	pZ = m.G2
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)))
	*(*int32)(unsafe.Add(a, uint32(pY))) = p0 + 16
	goto z
fM:
	pH = m.G2
	pI = m.G2
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)))
	*(*int32)(unsafe.Add(a, uint32(pH))) = pJ - 4
	pK = m.G2
	pL = *(*int32)(unsafe.Add(a, uint32(pK)))
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	cy = pM
	goto fN
fO:
	m.StepsLeft = b - 1
	pO = Fn7940(m, bk)
	a = m.M
	b = m.StepsLeft
	pP = m.G1
	if pP == 1 {
		ed = bk
		ee = 0
		goto A
	}
	cz = pO
	goto fP
fQ:
	m.StepsLeft = b - 1
	Fn8682(m, cv, cz, cw, cx, 2)
	a = m.M
	b = m.StepsLeft
	ec = 1
	pR = m.G1
	if pR == ec {
		ed = cz
		ee = ec
		goto A
	}
	goto z
eb:
	p3 = *(*int32)(unsafe.Add(a, _consts[18]))
	aH = p3
	goto ec
ed:
	m.StepsLeft = b - 1
	p5 = Fn7939(m, 16856140, 13)
	a = m.M
	b = m.StepsLeft
	p6 = m.G1
	if p6 == 1 {
		d = aH
		e = z
		f = i
		g = 55
		goto a
	}
	aI = p5
	goto ee
ef:
	m.StepsLeft = b - 1
	Fn3468(m, aH, aI, 407, 0)
	a = m.M
	b = m.StepsLeft
	p8 = m.G1
	if p8 == 1 {
		d = aH
		e = aI
		f = i
		g = 56
		goto a
	}
	goto eg
eh:
	qa = *(*int32)(unsafe.Add(a, _consts[18]))
	bm = qa
	goto ei
ej:
	m.StepsLeft = b - 1
	qc = Fn7939(m, 16856230, 12)
	a = m.M
	b = m.StepsLeft
	qd = m.G1
	if qd == 1 {
		d = bm
		e = aI
		f = i
		g = 57
		goto a
	}
	cA = qc
	goto ek
el:
	m.StepsLeft = b - 1
	Fn3468(m, bm, cA, 408, 0)
	a = m.M
	b = m.StepsLeft
	qf = m.G1
	if qf == 1 {
		d = bm
		e = cA
		f = i
		g = 58
		goto a
	}
	goto d
	goto d
}
func Fn680(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aP, bP, bQ, bR, bS, bT, aQ, bU, bV, d, aR, bW, bX, bY, bZ, b0 int32
	var b1, b2, e, b3, b4, aS, h, b5, b6, i, b7, aT, b8, aU, b9, ca int32
	var an, cb, j, cc, aV, cd, ce, k, cf, aW, cg, ch, aX, ci, ao, cj int32
	var l, ck, cl, aY, cm, cn, n, co, aZ, cp, cq, cr, ap, cs, o, ct int32
	var cu, a0, cv, cw, p, cx, a1, cy, cz, cA, aq, cB, q, cC, cD, a2 int32
	var cE, cF, r, cG, a3, cH, cI, cJ, ar, cK, s, cL, cM, a4, cN, cO int32
	var t, cP, a5, cQ, cR, cS, as, cT, u, cU, cV, a6, cW, cX, v, cY int32
	var a7, cZ, c0, c1, at, c2, w, c3, c4, a8, c5, c6, x, c7, a9, c8 int32
	var ba, c9, da, au, db, y, dc, dd, bb, de, df, z, dg, bc, dh, di int32
	var dj, av, dk, A, dl, dm, bd, dn, do, B, dp, be, dq, dr, ds, aw int32
	var dt, C, du, dv, bf, dw, dx, D, dy, bg, dz, dA, dB, ax, dC, E int32
	var dD, dE, bh, dF, dG, F, dH, bi, dI, dJ, dK, ay, dL, G, dM, dN int32
	var bj, dO, dP, H, dQ, bk, dR, dS, dT, az, dU, I, dV, dW, bl, dX int32
	var dY, J, dZ, bm, d0, d1, d2, aA, d3, K, d4, d5, bn, d6, d7, L int32
	var d8, bo, d9, ea, eb, aB, ec, N, ed, ee, bp, ef, eg, O, eh, bq int32
	var ei, ej, ek, aC, el, P, em, en, br, eo, ep, Q, eq, bs, er, es int32
	var et, aD, eu, R, ev, ew, bt, ex, ey, S, ez, bu, eA, eB, eC, aE int32
	var eD, T, eE, eF, bv, eG, eH, U, eI, bw, eJ, eK, eL, aF, eM, V int32
	var eN, eO, bx, eP, eQ, W, eR, by, eS, eT, eU, aG, eV, X, eW, eX int32
	var bz, eY, eZ, Y, e0, bA, e1, e2, e3, aH, e4, Z, e5, e6, bB, e7 int32
	var e8, aa, e9, bC, fa, fb, fc, aI, fd, ab, fe, ff, bD, fg, fh, ac int32
	var fi, bE, fj, fk, fl, aJ, fm, ad, fn, fo, bF, fp, fq, ae, fr, bG int32
	var fs, ft, fu, aK, fv, af, fw, fx, bH, fy, fz, ag, fA, bI, fB, fC int32
	var fD, aL, fE, ah, fF, fG, bJ, fH, fI, ai, fJ, bK, fK, fL, fM, aM int32
	var fN, aj, fO, fP, bL, fQ, fR, ak, fS, bM, fT, fU, fV, aN, fW, al int32
	var fX, fY, am, fZ, f0, f1, f2, aO, f3, f4, bN, c, f5, f, g, f6 int32
	var f7, f8, f9, ga, gb, bO, gc, gd, ge int32
	aP = 0
	bP = m.G1
	if bP == 2 {
		goto c
	}
	d = l0
	aR = aP
d:
	bW = m.G1
	if bW == 2 {
		goto e
	}
	e = aP
f:
	b3 = m.G1
	if b3 == 0 {
		goto g
	}
	h = aR
h:
	b5 = m.G1
	if b5 == 0 {
		goto i
	}
	i = d
j:
	b7 = m.G1
	if i != 0 {
		goto k
	}
	aT = 1
l:
	if aT != 0 {
		goto m
	}
	j = i
n:
	cc = m.G1
	if cc == 0 {
		goto o
	}
	aV = j
p:
	cd = m.G1
	if cd == 0 {
		goto q
	}
	k = aV
r:
	cf = m.G1
	if k != 0 {
		goto s
	}
	aW = 1
t:
	if aW != 0 {
		goto u
	}
	l = k
v:
	ck = m.G1
	if ck == 0 {
		goto w
	}
	aY = l
x:
	cm = m.G1
	if cm == 0 {
		goto y
	}
	n = aY
z:
	co = m.G1
	if n != 0 {
		goto A
	}
	aZ = 1
B:
	if aZ != 0 {
		goto C
	}
	o = n
D:
	ct = m.G1
	if ct == 0 {
		goto E
	}
	a0 = o
F:
	cv = m.G1
	if cv == 0 {
		goto G
	}
	p = a0
H:
	cx = m.G1
	if p != 0 {
		goto I
	}
	a1 = 1
J:
	if a1 != 0 {
		goto K
	}
	q = p
L:
	cC = m.G1
	if cC == 0 {
		goto M
	}
	a2 = q
N:
	cE = m.G1
	if cE == 0 {
		goto O
	}
	r = a2
P:
	cG = m.G1
	if r != 0 {
		goto Q
	}
	a3 = 1
R:
	if a3 != 0 {
		goto S
	}
	s = r
T:
	cL = m.G1
	if cL == 0 {
		goto U
	}
	a4 = s
V:
	cN = m.G1
	if cN == 0 {
		goto W
	}
	t = a4
X:
	cP = m.G1
	if t != 0 {
		goto Y
	}
	a5 = 1
Z:
	if a5 != 0 {
		goto aa
	}
	u = t
ab:
	cU = m.G1
	if cU == 0 {
		goto ac
	}
	a6 = u
ad:
	cW = m.G1
	if cW == 0 {
		goto ae
	}
	v = a6
af:
	cY = m.G1
	if v != 0 {
		goto ag
	}
	a7 = 1
ah:
	if a7 != 0 {
		goto ai
	}
	w = v
aj:
	c3 = m.G1
	if c3 == 0 {
		goto ak
	}
	a8 = w
al:
	c5 = m.G1
	if c5 == 0 {
		goto am
	}
	x = a8
an:
	c7 = m.G1
	if x != 0 {
		goto ao
	}
	a9 = 1
ap:
	if a9 != 0 {
		goto aq
	}
	y = x
ar:
	dc = m.G1
	if dc == 0 {
		goto as
	}
	bb = y
at:
	de = m.G1
	if de == 0 {
		goto au
	}
	z = bb
av:
	dg = m.G1
	if z != 0 {
		goto aw
	}
	bc = 1
ax:
	if bc != 0 {
		goto ay
	}
	A = z
az:
	dl = m.G1
	if dl == 0 {
		goto aA
	}
	bd = A
aB:
	dn = m.G1
	if dn == 0 {
		goto aC
	}
	B = bd
aD:
	dp = m.G1
	if B != 0 {
		goto aE
	}
	be = 1
aF:
	if be != 0 {
		goto aG
	}
	C = B
aH:
	du = m.G1
	if du == 0 {
		goto aI
	}
	bf = C
aJ:
	dw = m.G1
	if dw == 0 {
		goto aK
	}
	D = bf
aL:
	dy = m.G1
	if D != 0 {
		goto aM
	}
	bg = 1
aN:
	if bg != 0 {
		goto aO
	}
	E = D
aP:
	dD = m.G1
	if dD == 0 {
		goto aQ
	}
	bh = E
aR:
	dF = m.G1
	if dF == 0 {
		goto aS
	}
	F = bh
aT:
	dH = m.G1
	if F != 0 {
		goto aU
	}
	bi = 1
aV:
	if bi != 0 {
		goto aW
	}
	G = F
aX:
	dM = m.G1
	if dM == 0 {
		goto aY
	}
	bj = G
aZ:
	dO = m.G1
	if dO == 0 {
		goto a0
	}
	H = bj
a1:
	dQ = m.G1
	if H != 0 {
		goto a2
	}
	bk = 1
a3:
	if bk != 0 {
		goto a4
	}
	I = H
a5:
	dV = m.G1
	if dV == 0 {
		goto a6
	}
	bl = I
a7:
	dX = m.G1
	if dX == 0 {
		goto a8
	}
	J = bl
a9:
	dZ = m.G1
	if J != 0 {
		goto ba
	}
	bm = 1
bb:
	if bm != 0 {
		goto bc
	}
	K = J
bd:
	d4 = m.G1
	if d4 == 0 {
		goto be
	}
	bn = K
bf:
	d6 = m.G1
	if d6 == 0 {
		goto bg
	}
	L = bn
bh:
	d8 = m.G1
	if L != 0 {
		goto bi
	}
	bo = 1
bj:
	if bo != 0 {
		goto bk
	}
	N = L
bl:
	ed = m.G1
	if ed == 0 {
		goto bm
	}
	bp = N
bn:
	ef = m.G1
	if ef == 0 {
		goto bo
	}
	O = bp
bp:
	eh = m.G1
	if O != 0 {
		goto bq
	}
	bq = 1
br:
	if bq != 0 {
		goto bs
	}
	P = O
bt:
	em = m.G1
	if em == 0 {
		goto bu
	}
	br = P
bv:
	eo = m.G1
	if eo == 0 {
		goto bw
	}
	Q = br
bx:
	eq = m.G1
	if Q != 0 {
		goto by
	}
	bs = 1
bz:
	if bs != 0 {
		goto bA
	}
	R = Q
bB:
	ev = m.G1
	if ev == 0 {
		goto bC
	}
	bt = R
bD:
	ex = m.G1
	if ex == 0 {
		goto bE
	}
	S = bt
bF:
	ez = m.G1
	if S != 0 {
		goto bG
	}
	bu = 1
bH:
	if bu != 0 {
		goto bI
	}
	T = S
bJ:
	eE = m.G1
	if eE == 0 {
		goto bK
	}
	bv = T
bL:
	eG = m.G1
	if eG == 0 {
		goto bM
	}
	U = bv
bN:
	eI = m.G1
	if U != 0 {
		goto bO
	}
	bw = 1
bP:
	if bw != 0 {
		goto bQ
	}
	V = U
bR:
	eN = m.G1
	if eN == 0 {
		goto bS
	}
	bx = V
bT:
	eP = m.G1
	if eP == 0 {
		goto bU
	}
	W = bx
bV:
	eR = m.G1
	if W != 0 {
		goto bW
	}
	by = 1
bX:
	if by != 0 {
		goto bY
	}
	X = W
bZ:
	eW = m.G1
	if eW == 0 {
		goto b0
	}
	bz = X
b1:
	eY = m.G1
	if eY == 0 {
		goto b2
	}
	Y = bz
b3:
	e0 = m.G1
	if Y != 0 {
		goto b4
	}
	bA = 1
b5:
	if bA != 0 {
		goto b6
	}
	Z = Y
b7:
	e5 = m.G1
	if e5 == 0 {
		goto b8
	}
	bB = Z
b9:
	e7 = m.G1
	if e7 == 0 {
		goto ca
	}
	aa = bB
cb:
	e9 = m.G1
	if aa != 0 {
		goto cc
	}
	bC = 1
cd:
	if bC != 0 {
		goto ce
	}
	ab = aa
cf:
	fe = m.G1
	if fe == 0 {
		goto cg
	}
	bD = ab
ch:
	fg = m.G1
	if fg == 0 {
		goto ci
	}
	ac = bD
cj:
	fi = m.G1
	if ac != 0 {
		goto ck
	}
	bE = 1
cl:
	if bE != 0 {
		goto cm
	}
	ad = ac
cn:
	fn = m.G1
	if fn == 0 {
		goto co
	}
	bF = ad
cp:
	fp = m.G1
	if fp == 0 {
		goto cq
	}
	ae = bF
cr:
	fr = m.G1
	if ae != 0 {
		goto cs
	}
	bG = 1
ct:
	if bG != 0 {
		goto cu
	}
	af = ae
cv:
	fw = m.G1
	if fw == 0 {
		goto cw
	}
	bH = af
cx:
	fy = m.G1
	if fy == 0 {
		goto cy
	}
	ag = bH
cz:
	fA = m.G1
	if ag != 0 {
		goto cA
	}
	bI = 1
cB:
	if bI != 0 {
		goto cC
	}
	ah = ag
cD:
	fF = m.G1
	if fF == 0 {
		goto cE
	}
	bJ = ah
cF:
	fH = m.G1
	if fH == 0 {
		goto cG
	}
	ai = bJ
cH:
	fJ = m.G1
	if ai != 0 {
		goto cI
	}
	bK = 1
cJ:
	if bK != 0 {
		goto cK
	}
	aj = ai
cL:
	fO = m.G1
	if fO == 0 {
		goto cM
	}
	bL = aj
cN:
	fQ = m.G1
	if fQ == 0 {
		goto cO
	}
	ak = bL
cP:
	fS = m.G1
	if ak != 0 {
		goto cQ
	}
	bM = 1
cR:
	if bM != 0 {
		goto cS
	}
	al = ak
cT:
	fX = m.G1
	if fX == 0 {
		goto cU
	}
	am = al
cV:
	fZ = m.G1
	if fZ == 0 {
		goto cW
	}
cX:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(e == 27) != 0 {
		goto cY
	}
cZ:
	f2 = m.G1
	if f2 == 0 {
		goto c0
	}
	aO = am
c1:
	f3 = m.G1
	if f3 != 0 {
		goto c2
	}
	m.StepsLeft = b - 1
	f4 = Fn7945(m, aO)
	a = m.M
	b = m.StepsLeft
	bN = f4
c3:
	c = bN
a:
	f5 = m.G1
	if f5 == 0 {
		goto c4
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 8
	bT = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(aQ)))
	bV = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	d = bU
	aR = bV
	goto d
b:
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = g
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 4
	gb = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = f
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = h
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + 8
	m.StepsLeft = b
	return 0
e:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	e = b2
	goto f
g:
	b4 = m.G0
	aS = b4 - 16
	m.G0 = aS
	h = aS
	goto h
i:
	switch d {
	case 0:
	case 1:
		aV = d
		goto p
	case 2:
		aY = d
		goto x
	case 3:
		a0 = d
		goto F
	case 4:
		a2 = d
		goto N
	case 5:
		a4 = d
		goto V
	case 6:
		a6 = d
		goto ad
	case 7:
		a8 = d
		goto al
	case 8:
		bb = d
		goto at
	case 9:
		bd = d
		goto aB
	case 10:
		bf = d
		goto aJ
	case 11:
		bh = d
		goto aR
	case 12:
		bj = d
		goto aZ
	case 13:
		bl = d
		goto a7
	case 14:
		bn = d
		goto bf
	case 15:
		bp = d
		goto bn
	default:
		am = d
		goto cV
	case 17:
		br = d
		goto bv
	case 18:
		bt = d
		goto bD
	case 19:
		bv = d
		goto bL
	case 20:
		bx = d
		goto bT
	case 21:
		bz = d
		goto b1
	case 22:
		bB = d
		goto b9
	case 26:
		bD = d
		goto ch
	case 27:
		bF = d
		goto cp
	case 28:
		bH = d
		goto cx
	case 29:
		bL = d
		goto cN
	case 30:
		bJ = d
		goto cF
	}
	b6 = *(*int32)(unsafe.Add(a, _consts[20]))
	i = b6
	goto j
k:
	aT = b7
	goto l
m:
	b8 = m.G1
	aU = 0
	if base.B2i32(b8 == aU)|base.B2i32(e == aU) != 0 {
		goto c5
	}
	an = i
c6:
	cb = m.G1
	if cb == 0 {
		goto c7
	}
c8:
	j = an
	goto n
c5:
	m.StepsLeft = b - 1
	b9 = Fn7939(m, 16930049, 6)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		f = i
		g = 0
		goto b
	}
	an = b9
	goto c6
c7:
	*(*int32)(unsafe.Add(a, _consts[20])) = an
	goto c8
o:
	if j&1 == 0 {
		aO = j
		goto c1
	}
	c = j<<8 | 14
	goto a
q:
	ce = *(*int32)(unsafe.Add(a, _consts[21]))
	k = ce
	goto r
s:
	aW = cf
	goto t
u:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(e == 1) != 0 {
		goto c9
	}
	ao = k
da:
	cj = m.G1
	if cj == 0 {
		goto db
	}
dc:
	l = ao
	goto v
c9:
	m.StepsLeft = b - 1
	ch = Fn7939(m, 16917571, 8)
	a = m.M
	b = m.StepsLeft
	aX = 1
	ci = m.G1
	if ci == aX {
		f = k
		g = aX
		goto b
	}
	ao = ch
	goto da
db:
	*(*int32)(unsafe.Add(a, _consts[21])) = ao
	goto dc
w:
	if l&1 != 0 {
		c = l<<8 | 14
		goto a
	}
	m.StepsLeft = b - 1
	cl = Fn7945(m, l)
	a = m.M
	b = m.StepsLeft
	c = cl
	goto a
y:
	cn = *(*int32)(unsafe.Add(a, _consts[22]))
	n = cn
	goto z
A:
	aZ = co
	goto B
C:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(e == 2) != 0 {
		goto dd
	}
	ap = n
de:
	cs = m.G1
	if cs == 0 {
		goto df
	}
dg:
	o = ap
	goto D
dd:
	m.StepsLeft = b - 1
	cq = Fn7939(m, 16918418, 7)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		f = n
		g = 2
		goto b
	}
	ap = cq
	goto de
df:
	*(*int32)(unsafe.Add(a, _consts[22])) = ap
	goto dg
E:
	if o&1 != 0 {
		c = o<<8 | 14
		goto a
	}
	m.StepsLeft = b - 1
	cu = Fn7945(m, o)
	a = m.M
	b = m.StepsLeft
	c = cu
	goto a
G:
	cw = *(*int32)(unsafe.Add(a, _consts[23]))
	p = cw
	goto H
I:
	a1 = cx
	goto J
K:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(e == 3) != 0 {
		goto dh
	}
	aq = p
di:
	cB = m.G1
	if cB == 0 {
		goto dj
	}
dk:
	q = aq
	goto L
dh:
	m.StepsLeft = b - 1
	cz = Fn7939(m, 16930526, 8)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		f = p
		g = 3
		goto b
	}
	aq = cz
	goto di
dj:
	*(*int32)(unsafe.Add(a, _consts[23])) = aq
	goto dk
M:
	if q&1 != 0 {
		c = q<<8 | 14
		goto a
	}
	m.StepsLeft = b - 1
	cD = Fn7945(m, q)
	a = m.M
	b = m.StepsLeft
	c = cD
	goto a
O:
	cF = *(*int32)(unsafe.Add(a, _consts[24]))
	r = cF
	goto P
Q:
	a3 = cG
	goto R
S:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(e == 4) != 0 {
		goto dl
	}
	ar = r
dm:
	cK = m.G1
	if cK == 0 {
		goto dn
	}
do:
	s = ar
	goto T
dl:
	m.StepsLeft = b - 1
	cI = Fn7939(m, 16917587, 7)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		f = r
		g = 4
		goto b
	}
	ar = cI
	goto dm
dn:
	*(*int32)(unsafe.Add(a, _consts[24])) = ar
	goto do
U:
	if s&1 != 0 {
		c = s<<8 | 14
		goto a
	}
	m.StepsLeft = b - 1
	cM = Fn7945(m, s)
	a = m.M
	b = m.StepsLeft
	c = cM
	goto a
W:
	cO = *(*int32)(unsafe.Add(a, _consts[25]))
	t = cO
	goto X
Y:
	a5 = cP
	goto Z
aa:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(e == 5) != 0 {
		goto dp
	}
	as = t
dq:
	cT = m.G1
	if cT == 0 {
		goto dr
	}
ds:
	u = as
	goto ab
dp:
	m.StepsLeft = b - 1
	cR = Fn7939(m, 16927898, 8)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		f = t
		g = 5
		goto b
	}
	as = cR
	goto dq
dr:
	*(*int32)(unsafe.Add(a, _consts[25])) = as
	goto ds
ac:
	if u&1 != 0 {
		c = u<<8 | 14
		goto a
	}
	m.StepsLeft = b - 1
	cV = Fn7945(m, u)
	a = m.M
	b = m.StepsLeft
	c = cV
	goto a
ae:
	cX = *(*int32)(unsafe.Add(a, _consts[26]))
	v = cX
	goto af
ag:
	a7 = cY
	goto ah
ai:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(e == 6) != 0 {
		goto dt
	}
	at = v
du:
	c2 = m.G1
	if c2 == 0 {
		goto dv
	}
dw:
	w = at
	goto aj
dt:
	m.StepsLeft = b - 1
	c0 = Fn7939(m, 16922629, 8)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		f = v
		g = 6
		goto b
	}
	at = c0
	goto du
dv:
	*(*int32)(unsafe.Add(a, _consts[26])) = at
	goto dw
ak:
	if w&1 != 0 {
		c = w<<8 | 14
		goto a
	}
	m.StepsLeft = b - 1
	c4 = Fn7945(m, w)
	a = m.M
	b = m.StepsLeft
	c = c4
	goto a
am:
	c6 = *(*int32)(unsafe.Add(a, _consts[27]))
	x = c6
	goto an
ao:
	a9 = c7
	goto ap
aq:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(e == 7) != 0 {
		goto dx
	}
	au = x
dy:
	db = m.G1
	if db == 0 {
		goto dz
	}
dA:
	y = au
	goto ar
dx:
	ba = 7
	m.StepsLeft = b - 1
	c9 = Fn7939(m, 16914181, ba)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		f = x
		g = ba
		goto b
	}
	au = c9
	goto dy
dz:
	*(*int32)(unsafe.Add(a, _consts[27])) = au
	goto dA
as:
	if y&1 != 0 {
		c = y<<8 | 14
		goto a
	}
	m.StepsLeft = b - 1
	dd = Fn7945(m, y)
	a = m.M
	b = m.StepsLeft
	c = dd
	goto a
au:
	df = *(*int32)(unsafe.Add(a, _consts[28]))
	z = df
	goto av
aw:
	bc = dg
	goto ax
ay:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(e == 8) != 0 {
		goto dB
	}
	av = z
dC:
	dk = m.G1
	if dk == 0 {
		goto dD
	}
dE:
	A = av
	goto az
dB:
	m.StepsLeft = b - 1
	di = Fn7939(m, 16927486, 6)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		f = z
		g = 8
		goto b
	}
	av = di
	goto dC
dD:
	*(*int32)(unsafe.Add(a, _consts[28])) = av
	goto dE
aA:
	if A&1 != 0 {
		c = A<<8 | 14
		goto a
	}
	m.StepsLeft = b - 1
	dm = Fn7945(m, A)
	a = m.M
	b = m.StepsLeft
	c = dm
	goto a
aC:
	do = *(*int32)(unsafe.Add(a, _consts[29]))
	B = do
	goto aD
aE:
	be = dp
	goto aF
aG:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(e == 9) != 0 {
		goto dF
	}
	aw = B
dG:
	dt = m.G1
	if dt == 0 {
		goto dH
	}
dI:
	C = aw
	goto aH
dF:
	m.StepsLeft = b - 1
	dr = Fn7939(m, 16917447, 8)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		f = B
		g = 9
		goto b
	}
	aw = dr
	goto dG
dH:
	*(*int32)(unsafe.Add(a, _consts[29])) = aw
	goto dI
aI:
	if C&1 != 0 {
		c = C<<8 | 14
		goto a
	}
	m.StepsLeft = b - 1
	dv = Fn7945(m, C)
	a = m.M
	b = m.StepsLeft
	c = dv
	goto a
aK:
	dx = *(*int32)(unsafe.Add(a, _consts[30]))
	D = dx
	goto aL
aM:
	bg = dy
	goto aN
aO:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(e == 10) != 0 {
		goto dJ
	}
	ax = D
dK:
	dC = m.G1
	if dC == 0 {
		goto dL
	}
dM:
	E = ax
	goto aP
dJ:
	m.StepsLeft = b - 1
	dA = Fn7939(m, 16925469, 8)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		f = D
		g = 10
		goto b
	}
	ax = dA
	goto dK
dL:
	*(*int32)(unsafe.Add(a, _consts[30])) = ax
	goto dM
aQ:
	if E&1 != 0 {
		c = E<<8 | 14
		goto a
	}
	m.StepsLeft = b - 1
	dE = Fn7945(m, E)
	a = m.M
	b = m.StepsLeft
	c = dE
	goto a
aS:
	dG = *(*int32)(unsafe.Add(a, _consts[31]))
	F = dG
	goto aT
aU:
	bi = dH
	goto aV
aW:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(e == 11) != 0 {
		goto dN
	}
	ay = F
dO:
	dL = m.G1
	if dL == 0 {
		goto dP
	}
dQ:
	G = ay
	goto aX
dN:
	m.StepsLeft = b - 1
	dJ = Fn7939(m, 16930603, 6)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		f = F
		g = 11
		goto b
	}
	ay = dJ
	goto dO
dP:
	*(*int32)(unsafe.Add(a, _consts[31])) = ay
	goto dQ
aY:
	if G&1 != 0 {
		c = G<<8 | 14
		goto a
	}
	m.StepsLeft = b - 1
	dN = Fn7945(m, G)
	a = m.M
	b = m.StepsLeft
	c = dN
	goto a
a0:
	dP = *(*int32)(unsafe.Add(a, _consts[32]))
	H = dP
	goto a1
a2:
	bk = dQ
	goto a3
a4:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(e == 12) != 0 {
		goto dR
	}
	az = H
dS:
	dU = m.G1
	if dU == 0 {
		goto dT
	}
dU:
	I = az
	goto a5
dR:
	m.StepsLeft = b - 1
	dS = Fn7939(m, 16937949, 6)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		f = H
		g = 12
		goto b
	}
	az = dS
	goto dS
dT:
	*(*int32)(unsafe.Add(a, _consts[32])) = az
	goto dU
a6:
	if I&1 != 0 {
		c = I<<8 | 14
		goto a
	}
	m.StepsLeft = b - 1
	dW = Fn7945(m, I)
	a = m.M
	b = m.StepsLeft
	c = dW
	goto a
a8:
	dY = *(*int32)(unsafe.Add(a, _consts[33]))
	J = dY
	goto a9
ba:
	bm = dZ
	goto bb
bc:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(e == 13) != 0 {
		goto dV
	}
	aA = J
dW:
	d3 = m.G1
	if d3 == 0 {
		goto dX
	}
dY:
	K = aA
	goto bd
dV:
	m.StepsLeft = b - 1
	d1 = Fn7939(m, 16927518, 7)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		f = J
		g = 13
		goto b
	}
	aA = d1
	goto dW
dX:
	*(*int32)(unsafe.Add(a, _consts[33])) = aA
	goto dY
be:
	if K&1 != 0 {
		c = K<<8 | 14
		goto a
	}
	m.StepsLeft = b - 1
	d5 = Fn7945(m, K)
	a = m.M
	b = m.StepsLeft
	c = d5
	goto a
bg:
	d7 = *(*int32)(unsafe.Add(a, _consts[34]))
	L = d7
	goto bh
bi:
	bo = d8
	goto bj
bk:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(e == 14) != 0 {
		goto dZ
	}
	aB = L
d0:
	ec = m.G1
	if ec == 0 {
		goto d1
	}
d2:
	N = aB
	goto bl
dZ:
	m.StepsLeft = b - 1
	ea = Fn7939(m, 16914471, 9)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		f = L
		g = 14
		goto b
	}
	aB = ea
	goto d0
d1:
	*(*int32)(unsafe.Add(a, _consts[34])) = aB
	goto d2
bm:
	if N&1 != 0 {
		c = N<<8 | 14
		goto a
	}
	m.StepsLeft = b - 1
	ee = Fn7945(m, N)
	a = m.M
	b = m.StepsLeft
	c = ee
	goto a
bo:
	eg = *(*int32)(unsafe.Add(a, _consts[35]))
	O = eg
	goto bp
bq:
	bq = eh
	goto br
bs:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(e == 15) != 0 {
		goto d3
	}
	aC = O
d4:
	el = m.G1
	if el == 0 {
		goto d5
	}
d6:
	P = aC
	goto bt
d3:
	m.StepsLeft = b - 1
	ej = Fn7939(m, 16926758, 10)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		f = O
		g = 15
		goto b
	}
	aC = ej
	goto d4
d5:
	*(*int32)(unsafe.Add(a, _consts[35])) = aC
	goto d6
bu:
	if P&1 != 0 {
		c = P<<8 | 14
		goto a
	}
	m.StepsLeft = b - 1
	en = Fn7945(m, P)
	a = m.M
	b = m.StepsLeft
	c = en
	goto a
bw:
	ep = *(*int32)(unsafe.Add(a, _consts[36]))
	Q = ep
	goto bx
by:
	bs = eq
	goto bz
bA:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(e == 16) != 0 {
		goto d7
	}
	aD = Q
d8:
	eu = m.G1
	if eu == 0 {
		goto d9
	}
ea:
	R = aD
	goto bB
d7:
	m.StepsLeft = b - 1
	es = Fn7939(m, 16926050, 5)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		f = Q
		g = 16
		goto b
	}
	aD = es
	goto d8
d9:
	*(*int32)(unsafe.Add(a, _consts[36])) = aD
	goto ea
bC:
	if R&1 != 0 {
		c = R<<8 | 14
		goto a
	}
	m.StepsLeft = b - 1
	ew = Fn7945(m, R)
	a = m.M
	b = m.StepsLeft
	c = ew
	goto a
bE:
	ey = *(*int32)(unsafe.Add(a, _consts[37]))
	S = ey
	goto bF
bG:
	bu = ez
	goto bH
bI:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(e == 17) != 0 {
		goto eb
	}
	aE = S
ec:
	eD = m.G1
	if eD == 0 {
		goto ed
	}
ee:
	T = aE
	goto bJ
eb:
	m.StepsLeft = b - 1
	eB = Fn7939(m, 16929284, 6)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		f = S
		g = 17
		goto b
	}
	aE = eB
	goto ec
ed:
	*(*int32)(unsafe.Add(a, _consts[37])) = aE
	goto ee
bK:
	if T&1 != 0 {
		c = T<<8 | 14
		goto a
	}
	m.StepsLeft = b - 1
	eF = Fn7945(m, T)
	a = m.M
	b = m.StepsLeft
	c = eF
	goto a
bM:
	eH = *(*int32)(unsafe.Add(a, _consts[38]))
	U = eH
	goto bN
bO:
	bw = eI
	goto bP
bQ:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(e == 18) != 0 {
		goto ef
	}
	aF = U
eg:
	eM = m.G1
	if eM == 0 {
		goto eh
	}
ei:
	V = aF
	goto bR
ef:
	m.StepsLeft = b - 1
	eK = Fn7939(m, 16929653, 7)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		f = U
		g = 18
		goto b
	}
	aF = eK
	goto eg
eh:
	*(*int32)(unsafe.Add(a, _consts[38])) = aF
	goto ei
bS:
	if V&1 != 0 {
		c = V<<8 | 14
		goto a
	}
	m.StepsLeft = b - 1
	eO = Fn7945(m, V)
	a = m.M
	b = m.StepsLeft
	c = eO
	goto a
bU:
	eQ = *(*int32)(unsafe.Add(a, _consts[39]))
	W = eQ
	goto bV
bW:
	by = eR
	goto bX
bY:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(e == 19) != 0 {
		goto ej
	}
	aG = W
ek:
	eV = m.G1
	if eV == 0 {
		goto el
	}
em:
	X = aG
	goto bZ
ej:
	m.StepsLeft = b - 1
	eT = Fn7939(m, 16925686, 8)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		f = W
		g = 19
		goto b
	}
	aG = eT
	goto ek
el:
	*(*int32)(unsafe.Add(a, _consts[39])) = aG
	goto em
b0:
	if X&1 != 0 {
		c = X<<8 | 14
		goto a
	}
	m.StepsLeft = b - 1
	eX = Fn7945(m, X)
	a = m.M
	b = m.StepsLeft
	c = eX
	goto a
b2:
	eZ = *(*int32)(unsafe.Add(a, _consts[40]))
	Y = eZ
	goto b3
b4:
	bA = e0
	goto b5
b6:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(e == 20) != 0 {
		goto en
	}
	aH = Y
eo:
	e4 = m.G1
	if e4 == 0 {
		goto ep
	}
eq:
	Z = aH
	goto b7
en:
	m.StepsLeft = b - 1
	e2 = Fn7939(m, 16925460, 8)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		f = Y
		g = 20
		goto b
	}
	aH = e2
	goto eo
ep:
	*(*int32)(unsafe.Add(a, _consts[40])) = aH
	goto eq
b8:
	if Z&1 != 0 {
		c = Z<<8 | 14
		goto a
	}
	m.StepsLeft = b - 1
	e6 = Fn7945(m, Z)
	a = m.M
	b = m.StepsLeft
	c = e6
	goto a
ca:
	e8 = *(*int32)(unsafe.Add(a, _consts[41]))
	aa = e8
	goto cb
cc:
	bC = e9
	goto cd
ce:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(e == 21) != 0 {
		goto er
	}
	aI = aa
es:
	fd = m.G1
	if fd == 0 {
		goto et
	}
eu:
	ab = aI
	goto cf
er:
	m.StepsLeft = b - 1
	fb = Fn7939(m, 16928763, 7)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		f = aa
		g = 21
		goto b
	}
	aI = fb
	goto es
et:
	*(*int32)(unsafe.Add(a, _consts[41])) = aI
	goto eu
cg:
	if ab&1 != 0 {
		c = ab<<8 | 14
		goto a
	}
	m.StepsLeft = b - 1
	ff = Fn7945(m, ab)
	a = m.M
	b = m.StepsLeft
	c = ff
	goto a
ci:
	fh = *(*int32)(unsafe.Add(a, _consts[42]))
	ac = fh
	goto cj
ck:
	bE = fi
	goto cl
cm:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(e == 22) != 0 {
		goto ev
	}
	aJ = ac
ew:
	fm = m.G1
	if fm == 0 {
		goto ex
	}
ey:
	ad = aJ
	goto cn
ev:
	m.StepsLeft = b - 1
	fk = Fn7939(m, 16922946, 7)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		f = ac
		g = 22
		goto b
	}
	aJ = fk
	goto ew
ex:
	*(*int32)(unsafe.Add(a, _consts[42])) = aJ
	goto ey
co:
	if ad&1 != 0 {
		c = ad<<8 | 14
		goto a
	}
	m.StepsLeft = b - 1
	fo = Fn7945(m, ad)
	a = m.M
	b = m.StepsLeft
	c = fo
	goto a
cq:
	fq = *(*int32)(unsafe.Add(a, _consts[43]))
	ae = fq
	goto cr
cs:
	bG = fr
	goto ct
cu:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(e == 23) != 0 {
		goto ez
	}
	aK = ae
eA:
	fv = m.G1
	if fv == 0 {
		goto eB
	}
eC:
	af = aK
	goto cv
ez:
	m.StepsLeft = b - 1
	ft = Fn7939(m, 16931480, 6)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == 1 {
		f = ae
		g = 23
		goto b
	}
	aK = ft
	goto eA
eB:
	*(*int32)(unsafe.Add(a, _consts[43])) = aK
	goto eC
cw:
	if af&1 != 0 {
		c = af<<8 | 14
		goto a
	}
	m.StepsLeft = b - 1
	fx = Fn7945(m, af)
	a = m.M
	b = m.StepsLeft
	c = fx
	goto a
cy:
	fz = *(*int32)(unsafe.Add(a, _consts[44]))
	ag = fz
	goto cz
cA:
	bI = fA
	goto cB
cC:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(e == 24) != 0 {
		goto eD
	}
	aL = ag
eE:
	fE = m.G1
	if fE == 0 {
		goto eF
	}
eG:
	ah = aL
	goto cD
eD:
	m.StepsLeft = b - 1
	fC = Fn7939(m, 16918474, 8)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		f = ag
		g = 24
		goto b
	}
	aL = fC
	goto eE
eF:
	*(*int32)(unsafe.Add(a, _consts[44])) = aL
	goto eG
cE:
	if ah&1 != 0 {
		c = ah<<8 | 14
		goto a
	}
	m.StepsLeft = b - 1
	fG = Fn7945(m, ah)
	a = m.M
	b = m.StepsLeft
	c = fG
	goto a
cG:
	fI = *(*int32)(unsafe.Add(a, _consts[45]))
	ai = fI
	goto cH
cI:
	bK = fJ
	goto cJ
cK:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(e == 25) != 0 {
		goto eH
	}
	aM = ai
eI:
	fN = m.G1
	if fN == 0 {
		goto eJ
	}
eK:
	aj = aM
	goto cL
eH:
	m.StepsLeft = b - 1
	fL = Fn7939(m, 16936521, 7)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		f = ai
		g = 25
		goto b
	}
	aM = fL
	goto eI
eJ:
	*(*int32)(unsafe.Add(a, _consts[45])) = aM
	goto eK
cM:
	if aj&1 != 0 {
		c = aj<<8 | 14
		goto a
	}
	m.StepsLeft = b - 1
	fP = Fn7945(m, aj)
	a = m.M
	b = m.StepsLeft
	c = fP
	goto a
cO:
	fR = *(*int32)(unsafe.Add(a, _consts[46]))
	ak = fR
	goto cP
cQ:
	bM = fS
	goto cR
cS:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(e == 26) != 0 {
		goto eL
	}
	aN = ak
eM:
	fW = m.G1
	if fW == 0 {
		goto eN
	}
eO:
	al = aN
	goto cT
eL:
	m.StepsLeft = b - 1
	fU = Fn7939(m, 16930895, 8)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		f = ak
		g = 26
		goto b
	}
	aN = fU
	goto eM
eN:
	*(*int32)(unsafe.Add(a, _consts[46])) = aN
	goto eO
cU:
	if al&1 != 0 {
		c = al<<8 | 14
		goto a
	}
	m.StepsLeft = b - 1
	fY = Fn7945(m, al)
	a = m.M
	b = m.StepsLeft
	c = fY
	goto a
cW:
	*(*int32)(unsafe.Add(a, uint32(h))) = am
	goto cX
cY:
	m.StepsLeft = b - 1
	Fn4013(m, 16969321, h)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		f = am
		g = 27
		goto b
	}
	goto cZ
c0:
	base.Wasm_trap_unreachable()
	for {
	}
c2:
	bN = aO
	goto c3
c4:
	m.G0 = h + 16
	m.StepsLeft = b
	return c
}
func Fn1868(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, f6, f7, f8, f9, ga, D, gb, gc, gd, ge, gf, gg, gh, gi, gj int32
	var gk, gl, gm, gn, gp, gq, gr, gs, gt, bm, dj, aa, at, aC, ea, bQ int32
	var eb, ec, ed, bR, aD, S, a1, dk, T, U, V, gu, gv, gw, gx, gy int32
	var gz, gA, h, gB, gC, ee, ef, eg, gD, bn, c, am, bS, gE, bT, bU int32
	var gF, eh, gG, gH, f, bV, gI, gJ, d, gK, ei, gL, gM, gN, ej, ek int32
	var el, gO, aE, bW, af, bX, gP, bY, gQ, gR, gS, aF, gT, bZ, gU, em int32
	var en, eo, b0, W, a2, b1, au, gV, dl, gW, gX, b2, X, Z, gY, bo int32
	var ep, gZ, eq, er, dm, b3, g0, g1, g2, dn, g3, do, b4, g4, es, et int32
	var g5, bp, bq, g6, eu, g7, g8, g9, dp, ha, dq, hb, hc, hd, ev, br int32
	var b5, he, ew, ex, b6, hf, ey, ez, dr, ds, dt, hg, eA, eB, b7, b8 int32
	var b9, ca, hh, eC, cb, du, dv, cc, hi, dw, dx, eD, eE, eF, eG, eH int32
	var hj, eI, eJ, eK, bs, an, cd, aG, ag, av, ce, cf, hk, hl, eL, eM int32
	var eN, eO, eP, eQ, hm, cg, aw, dy, e, aH, hn, eR, bt, ch, ho, hp int32
	var a3, hq, hr, hs, ci, ht, hu, hv, dz, dA, hw, eS, bu, bv, hx, eT int32
	var hy, hz, hA, cj, hB, hC, dB, hD, hE, ck, hF, hG, hH, cl, hI, dC int32
	var eU, hJ, dD, eV, eW, hK, eX, eY, eZ, hL, hM, cm, a4, e0, dE, cn int32
	var dF, hN, co, e1, e2, e3, dG, e4, e5, e6, e7, hO, e8, e9, L, dH int32
	var fa, C, E, dI, F, H, g, ax, aI, ay, ah, hP, hQ, cp, hR, cq int32
	var cr, hS, hT, hU, N, fb, hV, hW, fc, cs, ct, hX, fd, fe, dJ, cu int32
	var bw, hY, hZ, h0, bx, h1, ff, fg, h2, h3, fh, cv, dK, i, h4, a5 int32
	var cw, by, h5, h6, fi, fj, bz, dL, bA, ai, aj, h7, cx, h8, h9, ia int32
	var fk, ib, fl, fm, ic, fn, fo, bB, a6, id, ie, cy, ig, ih, ii, cz int32
	var ij, ik, bC, il, im, in, fp, io, ip, cA, bD, aJ, cB, cC, iq, ir int32
	var is, dM, it, fq, iu, iv, iw, aK, ak, aL, P, aM, I, J, ix, fr int32
	var iy, cD, aN, ao, iz, iA, iB, cE, iC, iD, cF, az, iE, iF, iG, fs int32
	var iH, ft, bE, aA, iI, fu, iJ, iK, iL, bF, iM, bG, fv, fw, fx, fy int32
	var dN, aB, iN, fz, iO, bH, iP, iQ, fA, ab, cG, Y, cH, iR, fB, fC int32
	var fD, fE, cI, aO, cJ, iS, iT, iU, cK, ac, iV, bI, fF, iW, fG, fH int32
	var dO, cL, iX, iY, iZ, dP, i0, dQ, aP, i1, fI, i2, fJ, bJ, bK, i3 int32
	var fK, i4, i5, i6, dR, i7, dS, i8, i9, ja, fL, bL, cM, cN, jb, fM int32
	var fN, cO, cP, jc, fO, fP, dT, dU, jd, fQ, fR, cQ, cR, cS, je, fS int32
	var aQ, dV, a7, jf, bM, ap, jg, jh, fT, fU, bN, fV, ji, bO, cT, cU int32
	var jj, jk, jl, dW, dX, cV, dY, dZ, d0, jm, jn, d1, d2, cW, cX, cY int32
	var cZ, jo, c0, c1, jp, jq, jr, aR, aq, aS, aT, aU, aV, aW, aX, js int32
	var d3, fW, fX, c2, c3, c4, d4, c5, c6, c7, c8, c9, da, db, jt, fY int32
	var d5, fZ, f0, ju, f1, a8, ar, aY, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, jv, d6, d7, jw, jx, al, jy, j, k, l, n, o, p int32
	var q, r, s, t, u, v, w, x, y, z, jz, jA, jB, jC, jD, jE int32
	var G, jF, jG, jH int32
	var f2, jI, jJ, ad, ae, jK, f3, f4, jL, as, d8, aZ, dc, dd, d9, de int64
	var df, dg, dh, f5, O, Q, jM, bP, K, a0, di, bk, bl, A, B int64
	R = 0
	f2 = 0
	f6 = m.G1
	if f6 == 2 {
		goto t
	}
	bm = l0
	dj = l1
	aa = l2
	at = l3
	aC = l4
	ea = R
	bQ = R
	eb = R
	ec = R
	ed = R
	bR = R
	aD = R
	S = R
	a1 = R
	dk = R
	T = R
	U = R
	V = R
	ad = f2
	ae = f2
u:
	gu = m.G1
	if gu == 2 {
		goto v
	}
	h = R
w:
	gB = m.G1
	if gB == 0 {
		goto x
	}
	bn = ea
	c = eb
	am = ec
	bS = ed
y:
	gE = m.G1
	if gE == 0 {
		goto z
	}
	bT = bm
	bU = dj
A:
	gF = m.G1
	eh = 0
	if base.B2i32(gF == eh)|base.B2i32(h == eh) != 0 {
		goto B
	}
C:
	gH = m.G1
	if gH == 0 {
		al = bU
		goto b
	}
	f = bT
	bV = bU
D:
	gI = m.G1
	if gI == 0 {
		goto E
	}
	d = dk
F:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(h == 1) != 0 {
		goto G
	}
H:
	gM = m.G1
	if gM == 0 {
		goto I
	}
	aE = bn
	bW = bQ
	af = bS
	bX = bR
J:
	gP = m.G1
	if gP == 0 {
		goto K
	}
	bY = bV
L:
	gQ = m.G1
	if base.B2i32(gQ == 0)|base.B2i32(h == 2) != 0 {
		goto M
	}
N:
	gS = m.G1
	if gS == 0 {
		al = bY
		goto b
	}
	aF = bY
O:
	gT = m.G1
	if gT != 0 {
		goto P
	}
	bZ = base.B2i32(uint32(aE) <= uint32(aF))
Q:
	gU = m.G1
	if gU == 0 {
		goto R
	}
	b0 = aF
	W = aE
	a2 = bW
	b1 = bZ
	au = a1
S:
	gV = m.G1
	if gV == 0 {
		goto T
	}
	b2 = b0
	X = am
	Z = aD
U:
	gY = m.G1
	if gY == 0 {
		goto V
	}
	dm = b2
	b3 = b1
W:
	g0 = m.G1
	if base.B2i32(g0 == 0)|base.B2i32(h == 3) != 0 {
		goto X
	}
	dn = dm
Y:
	g3 = m.G1
	if g3 == 0 {
		br = dn
		b5 = b3
		goto i
	}
	do = dn
	b4 = b3
j:
	g4 = m.G1
	if g4 == 0 {
		goto Z
	}
	bp = do
	bq = b4
aa:
	g6 = m.G1
	if bp != 0 {
		goto ab
	}
	eu = 1
ac:
	if eu != 0 {
		goto ad
	}
	dq = bp
ae:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(h == 5) != 0 {
		goto af
	}
	ev = dq
ag:
	br = ev
	b5 = bq
i:
	he = m.G1
	if br != 0 {
		goto ah
	}
	ew = 1
ai:
	if ew == 0 {
		cb = br
		du = X
		dv = b5
		cc = Z
		goto k
	}
	ex = br
	b6 = b5
aj:
	hf = m.G1
	if hf == 0 {
		goto ak
	}
	ez = ex
	dr = X
	ds = b6
	dt = Z
al:
	hg = m.G1
	if hg == 0 {
		goto am
	}
	eB = ez
an:
	b7 = eB
	b8 = dr
	b9 = ds
	ca = dt
f:
	hh = m.G1
	if hh != 0 {
		goto ao
	}
	eC = 0
ap:
	cb = eC
	du = b8
	dv = b9
	cc = ca
k:
	hi = m.G1
	if hi == 0 {
		goto aq
	}
	dw = cb
	dx = W
	eD = a2
	eE = du
	eF = dv
	eG = cc
	eH = au
ar:
	hj = m.G1
	if hj == 0 {
		goto as
	}
	eI = dw
	eJ = eE
	eK = eF
at:
	bs = eI
	an = aa
	cd = dx
	aG = eD
	ag = eJ
	av = eK
	ce = eG
	cf = eH
au:
	hk = m.G1
	if hk == 0 {
		goto av
	}
	cg = bs
	aw = cd
	dy = af
	e = ce
	aH = cf
aw:
	hn = m.G1
	if hn == 0 {
		goto ax
	}
	bt = cg
	ch = dy
	as = ad
	d8 = ae
ay:
	ho = m.G1
	if ho == 0 {
		goto az
	}
	a3 = ch
	aZ = d8
aA:
	hq = m.G1
	if base.B2i32(hq == 0)|base.B2i32(h == 6) != 0 {
		goto aB
	}
	ci = bt
aC:
	ht = m.G1
	if ht == 0 {
		goto aD
	}
	dz = ci
	dA = a3
	dc = aZ
l:
	hw = m.G1
	if hw == 0 {
		goto aE
	}
	bu = dz
	bv = dA
aF:
	hx = m.G1
	if bv != 0 {
		goto aG
	}
	eT = 1
aH:
	if eT == 0 {
		dB = bu
		goto m
	}
	hy = m.G1
	if base.B2i32(hy == 0)|base.B2i32(h == 7) != 0 {
		goto aI
	}
	cj = bu
aJ:
	hB = m.G1
	if hB == 0 {
		goto aK
	}
	dB = cj
m:
	hD = m.G1
	if hD == 0 {
		goto aL
	}
	ck = dB
	dd = dc
aM:
	hF = m.G1
	if base.B2i32(hF == 0)|base.B2i32(h == 8) != 0 {
		goto aN
	}
	cl = ck
aO:
	hI = m.G1
	if hI == 0 {
		goto aP
	}
aQ:
	dC = cl
	eU = bv
	d9 = dd
aR:
	hJ = m.G1
	if hJ == 0 {
		goto aS
	}
	eY = dC
	eZ = eU
	de = as
	df = d9
aT:
	hL = m.G1
	if hL == 0 {
		goto aU
	}
	dE = eY
	cn = aG
	dF = eZ
	dg = de
	dh = df
n:
	hN = m.G1
	if hN == 0 {
		goto aV
	}
	e2 = dE
	e3 = dF
aW:
	dG = e2
	e4 = aw
	e5 = cn
	e6 = ag
	e7 = e3
	f5 = dg
	O = dh
aX:
	hO = m.G1
	if hO == 0 {
		goto aY
	}
	e9 = e7
	L = V
aZ:
	dH = f
	fa = dG
	C = an
	E = e4
	dI = e5
	F = e6
	H = e9
	g = av
	ax = S
	aI = aH
	ay = T
	ah = U
	Q = f5
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hP = m.G1
	if hP == 0 {
		goto a1
	}
	cp = fa
a2:
	hR = m.G1
	if hR == 0 {
		goto a3
	}
	cq = dH
	cr = cp
a4:
	hS = m.G1
	if base.B2i32(hS == 0)|base.B2i32(h == 9) != 0 {
		goto a5
	}
a6:
	hU = m.G1
	if hU == 0 {
		al = cr
		goto b
	}
	N = cq
	fb = cr
a7:
	hV = m.G1
	if hV == 0 {
		goto a8
	}
	cs = fb
	ct = dI
a9:
	hX = m.G1
	if hX == 0 {
		goto ba
	}
	cu = cs
	bw = ct
bb:
	hY = m.G1
	if base.B2i32(hY == 0)|base.B2i32(h == 10) != 0 {
		goto bc
	}
	bx = cu
bd:
	h1 = m.G1
	if h1 == 0 {
		goto be
	}
	ff = bx
	fg = bw
bf:
	h2 = m.G1
	if h2 == 0 {
		goto bg
	}
	cv = ff
	dK = fg
	i = aI
bh:
	h4 = m.G1
	if h4 == 0 {
		goto bi
	}
	bz = cv
	dL = dK
	bA = ax
	ai = ay
	aj = ah
bj:
	h7 = m.G1
	if h7 == 0 {
		goto bk
	}
	cx = dL
bl:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(h == 11) != 0 {
		goto bm
	}
	fk = cx
bn:
	ib = m.G1
	if ib == 0 {
		goto bo
	}
	fn = fk
	fo = bA
bp:
	bB = fn
	a6 = fo
bq:
	id = m.G1
	if id == 0 {
		goto br
	}
	cy = bz
bs:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(h == 12) != 0 {
		goto bt
	}
	cz = cy
bu:
	ij = m.G1
	if ij == 0 {
		goto bv
	}
	cA = cz
	bD = E
	aJ = bB
	cB = F
	cC = a6
	bP = Q
bw:
	iq = m.G1
	if base.B2i32(iq == 0)|base.B2i32(h == 13) != 0 {
		goto bx
	}
	dM = cA
by:
	it = m.G1
	if it == 0 {
		goto bz
	}
	aK = dM
	ak = bD
	aL = aJ
	P = cB
	aM = cC
	I = ai
	J = aj
	K = bP
c:
	ix = m.G1
	if ix == 0 {
		goto bA
	}
	cD = aK
	aN = aL
	ao = aM
bB:
	iz = m.G1
	if base.B2i32(iz == 0)|base.B2i32(h == 14) != 0 {
		goto bC
	}
	cE = cD
bD:
	iC = m.G1
	if iC == 0 {
		goto bE
	}
	cF = cE
	az = ak
bF:
	iE = m.G1
	if iE == 0 {
		goto bG
	}
	bE = cF
	aA = aN
bH:
	iI = m.G1
	if aA != 0 {
		goto bI
	}
	fu = 1
bJ:
	if fu != 0 {
		goto bK
	}
	fy = N
	dN = bE
	aB = az
bL:
	iN = m.G1
	if iN == 0 {
		goto bM
	}
	ab = fy
	cG = dN
	Y = aB
	cH = aA
g:
	iR = m.G1
	if iR == 0 {
		goto bN
	}
	cI = cG
	aO = cH
	cJ = ao
bO:
	iS = m.G1
	if iS == 0 {
		goto bP
	}
	cK = cI
	ac = P
bQ:
	iV = m.G1
	if iV == 0 {
		goto bR
	}
	dO = cK
	cL = cJ
bS:
	iX = m.G1
	if base.B2i32(iX == 0)|base.B2i32(h == 16) != 0 {
		goto bT
	}
	dP = dO
bU:
	i0 = m.G1
	if i0 == 0 {
		bL = dP
		cM = ac
		cN = cL
		goto o
	}
	dQ = dP
	aP = cL
p:
	i1 = m.G1
	if i1 == 0 {
		goto bV
	}
	bJ = dQ
	bK = ac
bW:
	i3 = m.G1
	if bJ != 0 {
		goto bX
	}
	fK = 1
bY:
	if fK != 0 {
		goto bZ
	}
	dS = bJ
b0:
	i8 = m.G1
	if base.B2i32(i8 == 0)|base.B2i32(h == 18) != 0 {
		goto b1
	}
	fL = dS
b2:
	bL = fL
	cM = bK
	cN = aP
o:
	jb = m.G1
	if bL != 0 {
		goto b3
	}
	fM = 1
b4:
	if fM == 0 {
		aQ = bL
		dV = cM
		a7 = cN
		goto q
	}
	fN = bL
	cO = cM
	cP = cN
b5:
	jc = m.G1
	if jc == 0 {
		goto b6
	}
	fP = fN
	dT = cO
	dU = cP
b7:
	jd = m.G1
	if jd == 0 {
		goto b8
	}
	fR = fP
b9:
	cQ = fR
	cR = dT
	cS = dU
h:
	je = m.G1
	if je != 0 {
		goto ca
	}
	fS = 0
cb:
	aQ = fS
	dV = cR
	a7 = cS
q:
	jf = m.G1
	if jf == 0 {
		goto cc
	}
	bO = Y
	cT = aO
	cU = dV
cd:
	jj = m.G1
	if base.B2i32(jj == 0)|base.B2i32(h == 19) != 0 {
		goto ce
	}
cf:
	jl = m.G1
	if jl == 0 {
		aR = ab
		aq = aQ
		aS = bO
		aT = cT
		aU = cU
		aV = a7
		aW = I
		aX = J
		a0 = K
		goto d
	}
	dW = ab
	dX = aQ
	cV = bO
	dY = cT
	dZ = cU
	d0 = a7
cg:
	jm = m.G1
	if base.B2i32(jm == 0)|base.B2i32(h == 20) != 0 {
		goto ch
	}
ci:
	d1 = dW
	d2 = dX
	cW = cV
	cX = dY
	cY = dZ
	cZ = d0
r:
	jo = m.G1
	if jo == 0 {
		goto cj
	}
	c0 = d1
	c1 = d2
ck:
	jp = m.G1
	if base.B2i32(jp == 0)|base.B2i32(h == 21) != 0 {
		goto cl
	}
cm:
	jr = m.G1
	if jr == 0 {
		al = c1
		goto b
	}
	aR = c0
	aq = c1
	aS = cW
	aT = cX
	aU = cY
	aV = cZ
	aW = I
	aX = J
	a0 = K
d:
	js = m.G1
	if js == 0 {
		goto cn
	}
	fW = C
	fX = g
co:
	c2 = aR
	c3 = aq
	c4 = fW
	d4 = aS
	c5 = aT
	c6 = aU
	c7 = fX
	c8 = aV
	c9 = i
	da = aW
	db = aX
	di = a0
s:
	jt = m.G1
	if jt == 0 {
		goto cp
	}
	fZ = d4
	f0 = H
cq:
	ju = m.G1
	if ju != 0 {
		goto cr
	}
	f1 = 0
cs:
	a8 = c2
	ar = f1
	aY = c4
	a9 = fZ
	ba = c5
	bb = c6
	bc = f0
	bd = c7
	be = e
	bf = c8
	bg = c9
	bh = da
	bi = db
	bj = L
	bk = di
	bl = O
e:
	jv = m.G1
	if jv == 0 {
		goto ct
	}
	d6 = a8
	d7 = ar
cu:
	jw = m.G1
	if base.B2i32(jw == 0)|base.B2i32(h == 22) != 0 {
		goto cv
	}
cw:
	al = d7
b:
	jy = m.G1
	if jy == 0 {
		goto cx
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 - 88
	ga = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(ga)))
	gb = *(*int32)(unsafe.Add(a, uint32(D)))
	gc = *(*int32)(unsafe.Add(a, uint32(D)+8))
	gd = *(*int32)(unsafe.Add(a, uint32(D)+12))
	ge = *(*int32)(unsafe.Add(a, uint32(D)+16))
	gf = *(*int32)(unsafe.Add(a, uint32(D)+20))
	gg = *(*int32)(unsafe.Add(a, uint32(D)+24))
	gh = *(*int32)(unsafe.Add(a, uint32(D)+28))
	gi = *(*int32)(unsafe.Add(a, uint32(D)+32))
	gj = *(*int32)(unsafe.Add(a, uint32(D)+36))
	gk = *(*int32)(unsafe.Add(a, uint32(D)+40))
	gl = *(*int32)(unsafe.Add(a, uint32(D)+44))
	gm = *(*int32)(unsafe.Add(a, uint32(D)+48))
	gn = *(*int32)(unsafe.Add(a, uint32(D)+52))
	gp = *(*int32)(unsafe.Add(a, uint32(D)+56))
	jI = *(*int64)(unsafe.Add(a, uint32(D)+60))
	jJ = *(*int64)(unsafe.Add(a, uint32(D)+68))
	gq = *(*int32)(unsafe.Add(a, uint32(D)+76))
	gr = *(*int32)(unsafe.Add(a, uint32(D)+80))
	gs = *(*int32)(unsafe.Add(a, uint32(D)+84))
	gt = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bm = gb
	dj = gt
	aa = gc
	at = gd
	aC = ge
	ea = gf
	bQ = gg
	eb = gh
	ec = gi
	ed = gj
	bR = gk
	aD = gl
	S = gm
	a1 = gn
	dk = gp
	T = gq
	U = gr
	V = gs
	ad = jI
	ae = jJ
	goto u
a:
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = z
	jB = m.G2
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = jD + 4
	jE = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(G))) = j
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = aC
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(G)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(G)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(G)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(G)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(G)+48)) = t
	*(*int32)(unsafe.Add(a, uint32(G)+52)) = u
	*(*int32)(unsafe.Add(a, uint32(G)+56)) = v
	*(*int64)(unsafe.Add(a, uint32(G)+60)) = A
	*(*int64)(unsafe.Add(a, uint32(G)+68)) = B
	*(*int32)(unsafe.Add(a, uint32(G)+76)) = w
	*(*int32)(unsafe.Add(a, uint32(G)+80)) = x
	*(*int32)(unsafe.Add(a, uint32(G)+84)) = y
	jF = m.G2
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = jH + 88
	m.StepsLeft = b
	return 0
v:
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx - 4
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	h = gA
	goto w
x:
	gC = m.G0
	ee = gC - 96
	m.G0 = ee
	ef = *(*int32)(unsafe.Add(a, uint32(bm)+116))
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(ef)+24)))
	gD = int32(*(*uint16)(unsafe.Add(a, uint32(bm)+70)))
	bn = base.B2i32(uint32(gD) < uint32(eg))
	c = ee
	am = ef
	bS = eg
	goto y
z:
	if bn != 0 {
		f = bm
		bV = dj
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 16947300
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 79308
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 16838181
	bT = c - -64
	bU = 11
	goto A
B:
	m.StepsLeft = b - 1
	Fn1658(m, 11, 16913046, bT)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		j = bT
		k = bU
		l = aa
		n = bn
		o = bQ
		p = am
		q = bS
		r = bR
		s = aD
		t = S
		u = a1
		v = dk
		w = T
		x = U
		y = V
		A = ad
		B = ae
		z = 0
		goto a
	}
	goto C
E:
	gJ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	d = gJ
	goto F
G:
	m.StepsLeft = b - 1
	Fn1815(m, f)
	a = m.M
	b = m.StepsLeft
	ei = 1
	gL = m.G1
	if gL == ei {
		j = f
		k = bV
		l = aa
		n = bn
		o = bQ
		p = am
		q = bS
		r = bR
		s = aD
		t = S
		u = a1
		v = d
		w = T
		x = U
		y = V
		A = ad
		B = ae
		z = ei
		goto a
	}
	goto H
I:
	gN = *(*int32)(unsafe.Add(a, uint32(d)+40))
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(f)+48)))
	ek = gN - ej
	el = *(*int32)(unsafe.Add(a, uint32(f)+40))
	gO = *(*int32)(unsafe.Add(a, uint32(am)+56))
	aE = ej
	bW = ek
	af = el
	bX = base.B2i32(uint32(el-gO) <= uint32(ek))
	goto J
K:
	if bX != 0 {
		aF = bV
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16947300
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 79323
	*(*int32)(unsafe.Add(a, uint32(c))) = 16838181
	bY = 11
	goto L
M:
	m.StepsLeft = b - 1
	Fn1658(m, 11, 16913046, c)
	a = m.M
	b = m.StepsLeft
	gR = m.G1
	if gR == 1 {
		j = f
		k = bY
		l = aa
		n = aE
		o = bW
		p = am
		q = af
		r = bX
		s = aD
		t = S
		u = a1
		v = d
		w = T
		x = U
		y = V
		A = ad
		B = ae
		z = 2
		goto a
	}
	goto N
P:
	bZ = bX
	goto Q
R:
	if bZ != 0 {
		dw = aF
		dx = aE
		eD = bW
		eE = am
		eF = bZ
		eG = aD
		eH = a1
		goto ar
	}
	em = aE - aF
	en = aF + aa
	if uint32(aE) < uint32(en) {
		goto cy
	}
	eo = aa
cz:
	b0 = base.B2i32(aC == 0)
	W = eo
	a2 = en
	b1 = em
	au = aF + af
	goto S
cy:
	eo = em
	goto cz
T:
	if b0 != 0 {
		ez = b0
		dr = am
		ds = b1
		dt = aD
		goto al
	}
	dl = *(*int32)(unsafe.Add(a, uint32(am)+72))
	gW = *(*int32)(unsafe.Add(a, uint32(dl)+20))
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(dl)+28)))
	b2 = base.B2i32(gX&4 == 0)
	X = gW
	Z = dl
	goto U
V:
	if b2 != 0 {
		do = b2
		b4 = b1
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	ep = *(*int32)(unsafe.Add(a, uint32(X)+28))
	gZ = base.B2i32(uint32(ep) < uint32(bo))
	if uint32(ep) < uint32(bo) {
		do = gZ
		b4 = bo
		goto j
	}
	eq = *(*int32)(unsafe.Add(a, uint32(X)+104))
	er = base.B2i32(eq == 0)
	if eq == 0 {
		ex = er
		b6 = bo
		goto aj
	}
	dm = er
	b3 = bo
	goto W
X:
	m.StepsLeft = b - 1
	g1 = Fn1753(m, Z)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == 1 {
		j = f
		k = dm
		l = aa
		n = W
		o = a2
		p = X
		q = af
		r = b3
		s = Z
		t = S
		u = au
		v = d
		w = T
		x = U
		y = V
		A = ad
		B = ae
		z = 3
		goto a
	}
	dn = g1
	goto Y
Z:
	es = *(*int32)(unsafe.Add(a, uint32(X)+44))
	if es != 0 {
		cb = es
		du = X
		dv = b4
		cc = Z
		goto k
	}
	et = *(*int32)(unsafe.Add(a, uint32(X)+168))
	g5 = *(*int32)(unsafe.Add(a, uint32(X)+156))
	bp = base.B2i32(uint32(g5) <= uint32(et))
	bq = et
	goto aa
ab:
	eu = g6
	goto ac
ad:
	g7 = m.G1
	if base.B2i32(g7 == 0)|base.B2i32(h == 4) != 0 {
		goto cA
	}
	dp = bp
cB:
	ha = m.G1
	if ha == 0 {
		br = dp
		b5 = bq
		goto i
	}
	dq = dp
	goto ae
cA:
	m.StepsLeft = b - 1
	g8 = Fn1754(m, Z)
	a = m.M
	b = m.StepsLeft
	g9 = m.G1
	if g9 == 1 {
		j = f
		k = bp
		l = aa
		n = W
		o = a2
		p = X
		q = af
		r = bq
		s = Z
		t = S
		u = au
		v = d
		w = T
		x = U
		y = V
		A = ad
		B = ae
		z = 4
		goto a
	}
	dp = g8
	goto cB
af:
	m.StepsLeft = b - 1
	hc = Fn1755(m, Z)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == 1 {
		j = f
		k = dq
		l = aa
		n = W
		o = a2
		p = X
		q = af
		r = bq
		s = Z
		t = S
		u = au
		v = d
		w = T
		x = U
		y = V
		A = ad
		B = ae
		z = 5
		goto a
	}
	ev = hc
	goto ag
ah:
	ew = he
	goto ai
ak:
	ey = base.B2i32(W == 0)
	if W == 0 {
		b7 = ey
		b8 = X
		b9 = b6
		ca = Z
		goto f
	}
	base.MemoryCopy(m, au, at, W)
	b7 = ey
	b8 = X
	b9 = b6
	ca = Z
	goto f
am:
	eA = base.B2i32(W == 0)
	if W == 0 {
		b7 = eA
		b8 = dr
		b9 = ds
		ca = dt
		goto f
	}
	base.MemoryCopy(m, at, au, W)
	eB = eA
	goto an
ao:
	eC = b7
	goto ap
aq:
	bs = cb
	an = aa - W
	cd = W
	aG = a2
	ag = 0
	av = at + W
	ce = cc
	cf = au
	goto au
as:
	eI = 0
	eJ = dw - dx
	eK = at
	goto at
av:
	if bs != 0 {
		a8 = f
		ar = bs
		aY = an
		a9 = cd
		ba = aG
		bb = ag
		bc = af
		bd = av
		be = ce
		bf = S
		bg = cf
		bh = T
		bi = U
		bj = V
		bk = ad
		bl = ae
		goto e
	}
	if an == 0 {
		a8 = f
		ar = bs
		aY = an
		a9 = cd
		ba = aG
		bb = ag
		bc = af
		bd = av
		be = ce
		bf = S
		bg = cf
		bh = T
		bi = U
		bj = V
		bk = ad
		bl = ae
		goto e
	}
	hl = *(*int32)(unsafe.Add(a, uint32(d)+40))
	eL = int32(*(*uint16)(unsafe.Add(a, uint32(f)+48)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL+af)))
	eN = 16711935
	eO = base.I32_rotr(eM&eN, int32(8))
	eP = eO | base.I32_rotr(eM, int32(24))&eN
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = eP
	eQ = 4
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	cg = hm & eQ
	aw = eP
	dy = eO
	e = hl - eQ
	aH = eL
	goto aw
ax:
	if cg != 0 {
		eY = cg
		eZ = dy
		de = ad
		df = ae
		goto aT
	}
	jK = int64(*(*uint32)(unsafe.Add(a, uint32(f)+44)))
	f3 = base.I64_extend_i32_u(e)
	f4 = jK + (f3 + (base.I64_extend_i32_u(aH) ^ -1))
	jL = base.I64_div_s(f4, f3)
	eR = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bt = eR
	ch = base.B2i32(eR == 0)
	as = jL
	d8 = f4
	goto ay
az:
	if ch != 0 {
		dz = bt
		dA = ch
		dc = d8
		goto l
	}
	hp = *(*int32)(unsafe.Add(a, _consts[47]))
	a3 = hp
	aZ = as << 2
	goto aA
aB:
	m.StepsLeft = b - 1
	hr = m.T0[a3].(func(*base.Module, int32) int32)(m, bt)
	a = m.M
	b = m.StepsLeft
	hs = m.G1
	if hs == 1 {
		j = f
		k = bt
		l = an
		n = aw
		o = aG
		p = ag
		q = a3
		r = av
		s = e
		t = S
		u = aH
		v = d
		w = T
		x = U
		y = V
		A = as
		B = aZ
		z = 6
		goto a
	}
	ci = hr
	goto aC
aD:
	hu = base.B2i32(base.I64_extend_i32_s(ci) < aZ)
	if base.I64_extend_i32_s(ci) < aZ {
		dz = hu
		dA = a3
		dc = aZ
		goto l
	}
	hv = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dC = hv
	eU = a3
	d9 = aZ
	goto aR
aE:
	eS = *(*int32)(unsafe.Add(a, _consts[48]))
	bu = eS
	bv = base.B2i32(eS == 0)
	goto aF
aG:
	eT = hx
	goto aH
aI:
	m.StepsLeft = b - 1
	hz = m.T0[bu].(func(*base.Module, int32) int32)(m, 413)
	a = m.M
	b = m.StepsLeft
	hA = m.G1
	if hA == 1 {
		j = f
		k = bu
		l = an
		n = aw
		o = aG
		p = ag
		q = bv
		r = av
		s = e
		t = S
		u = aH
		v = d
		w = T
		x = U
		y = V
		A = as
		B = dc
		z = 7
		goto a
	}
	cj = hz
	goto aJ
aK:
	hC = base.B2i32(cj == 0)
	if cj == 0 {
		dB = hC
		goto m
	}
	al = 7
	goto b
aL:
	hE = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ck = hE
	dd = as << 3
	goto aM
aN:
	m.StepsLeft = b - 1
	hG = Fn1672(m, ck, dd)
	a = m.M
	b = m.StepsLeft
	hH = m.G1
	if hH == 1 {
		j = f
		k = ck
		l = an
		n = aw
		o = aG
		p = ag
		q = bv
		r = av
		s = e
		t = S
		u = aH
		v = d
		w = T
		x = U
		y = V
		A = as
		B = dd
		z = 8
		goto a
	}
	cl = hG
	goto aO
aP:
	if cl != 0 {
		*(*int32)(unsafe.Add(a, uint32(f)+12)) = cl
		goto aQ
	}
	al = 7
	goto b
aS:
	dD = base.I32_wrap_i64(as) << 2
	eV = 0
	eW = base.B2i32(dD == eV)
	if eW == eV {
		goto cC
	}
cD:
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	eX = hK | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(eX)
	dE = eX
	cn = eW
	dF = dD
	dg = as
	dh = d9
	goto n
cC:
	base.MemoryFill(m, dC, int32(0), dD)
	goto cD
aU:
	hM = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cm = base.I32_div_u_s(ag, e)
	a4 = *(*int32)(unsafe.Add(a, uint32(hM+cm<<2)))
	e0 = base.B2i32(a4 == 0)
	if a4 == 0 {
		dE = cm
		cn = e0
		dF = a4
		dg = de
		dh = df
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = a4
	dG = cm
	e4 = a4
	e5 = e0
	e6 = ag - cm*e
	e7 = a4
	f5 = de
	O = df
	goto aX
aV:
	co = 0
	e1 = base.B2i32(aw == co)
	if aw == co {
		a8 = f
		ar = co
		aY = an
		a9 = aw
		ba = cn
		bb = ag
		bc = e1
		bd = av
		be = e
		bf = S
		bg = aH
		bh = T
		bi = U
		bj = V
		bk = dg
		bl = dh
		goto e
	}
	e2 = co
	e3 = e1
	goto aW
aY:
	if aC != 0 {
		goto cE
	}
	e8 = 2
cF:
	e9 = dG << 2
	L = e8
	goto aZ
cE:
	e8 = 0
	goto cF
a1:
	hQ = *(*int32)(unsafe.Add(a, uint32(d)+48))
	cp = base.B2i32(uint32(E) <= uint32(hQ))
	goto a2
a3:
	if cp != 0 {
		N = dH
		fb = cp
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 16947300
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 79396
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 16838181
	cq = c + 32
	cr = 11
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn1658(m, 11, 16913046, cq)
	a = m.M
	b = m.StepsLeft
	hT = m.G1
	if hT == 1 {
		j = cq
		k = cr
		l = C
		n = E
		o = dI
		p = F
		q = H
		r = g
		s = e
		t = ax
		u = aI
		v = d
		w = ay
		x = ah
		y = L
		A = Q
		B = O
		z = 9
		goto a
	}
	goto a6
a8:
	hW = *(*int32)(unsafe.Add(a, uint32(N)+12))
	fc = H + hW
	*(*int32)(unsafe.Add(a, uint32(fc))) = E
	cs = fc
	ct = base.B2i32(uint32(F) < uint32(e))
	goto a9
ba:
	if ct != 0 {
		ff = cs
		fg = ct
		goto bf
	}
	fd = *(*int32)(unsafe.Add(a, uint32(cs+4)))
	fe = 0
	dJ = base.B2i32(fd == fe)
	if dJ != fe {
		cu = c + 88
		bw = dJ
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = fd
	c2 = N
	c3 = 0
	c4 = C
	d4 = E
	c5 = dJ
	c6 = F - e
	c7 = g
	c8 = ax
	c9 = aI
	da = ay
	db = ah
	di = Q
	goto s
bc:
	m.StepsLeft = b - 1
	hZ = Fn2012(m, d, E, 0, cu)
	a = m.M
	b = m.StepsLeft
	h0 = m.G1
	if h0 == 1 {
		j = N
		k = cu
		l = C
		n = E
		o = bw
		p = F
		q = H
		r = g
		s = e
		t = ax
		u = aI
		v = d
		w = ay
		x = ah
		y = L
		A = Q
		B = O
		z = 10
		goto a
	}
	bx = hZ
	goto bd
be:
	if bx != 0 {
		a8 = N
		ar = bx
		aY = C
		a9 = E
		ba = bw
		bb = F
		bc = H
		bd = g
		be = e
		bf = ax
		bg = aI
		bh = ay
		bi = ah
		bj = L
		bk = Q
		bl = O
		goto e
	}
	c2 = N
	c3 = bx
	c4 = C
	d4 = E
	c5 = bw
	c6 = F - e
	c7 = g
	c8 = ax
	c9 = aI
	da = ay
	db = ah
	di = Q
	goto s
bg:
	h3 = base.B2i32(uint32(e) < uint32(C+F))
	if uint32(e) < uint32(C+F) {
		goto cG
	}
	fh = C
cH:
	cv = aC | F
	dK = h3
	i = fh
	goto bh
cG:
	fh = e - F
	goto cH
bi:
	if cv != 0 {
		aK = cv
		ak = E
		aL = dK
		P = F
		aM = ax
		I = ay
		J = ah
		K = Q
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	cw = *(*int32)(unsafe.Add(a, uint32(a5)+64))
	by = *(*int32)(unsafe.Add(a, uint32(cw)))
	h5 = base.B2i32(by == 0)
	if by == 0 {
		aK = a5
		ak = E
		aL = cw
		P = F
		aM = by
		I = h5
		J = ah
		K = Q
		goto c
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(a5)+228))
	fi = *(*int32)(unsafe.Add(a, uint32(h6)))
	if fi != 0 {
		aK = a5
		ak = E
		aL = cw
		P = F
		aM = by
		I = fi
		J = ah
		K = Q
		goto c
	}
	fj = *(*int32)(unsafe.Add(a, uint32(a5)+232))
	bz = a5
	dL = cw
	bA = by
	ai = fj
	aj = base.B2i32(fj == 0)
	goto bj
bk:
	if aj != 0 {
		bB = dL
		a6 = bA
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 0
	cx = c + 92
	goto bl
bm:
	m.StepsLeft = b - 1
	h9 = Fn1986(m, ai, E, cx)
	a = m.M
	b = m.StepsLeft
	ia = m.G1
	if ia == 1 {
		j = N
		k = bz
		l = C
		n = E
		o = cx
		p = F
		q = H
		r = g
		s = e
		t = bA
		u = i
		v = d
		w = ai
		x = aj
		y = L
		A = Q
		B = O
		z = 11
		goto a
	}
	fk = h9
	goto bn
bo:
	fl = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if fl != 0 {
		aK = bz
		ak = E
		aL = fl
		P = F
		aM = bA
		I = ai
		J = aj
		K = Q
		goto c
	}
	fm = *(*int32)(unsafe.Add(a, uint32(bz)+64))
	ic = *(*int32)(unsafe.Add(a, uint32(fm)))
	fn = fm
	fo = ic
	goto bp
br:
	ie = *(*int32)(unsafe.Add(a, uint32(a6)+48))
	cy = ie
	goto bs
bt:
	m.StepsLeft = b - 1
	ih = m.T0[cy].(func(*base.Module, int32) int32)(m, bB)
	a = m.M
	b = m.StepsLeft
	ii = m.G1
	if ii == 1 {
		j = N
		k = cy
		l = C
		n = E
		o = bB
		p = F
		q = H
		r = g
		s = e
		t = a6
		u = i
		v = d
		w = ai
		x = aj
		y = L
		A = Q
		B = O
		z = 12
		goto a
	}
	cz = ih
	goto bu
bv:
	ik = base.B2i32(cz&32768 == 0)
	if cz&32768 == 0 {
		aK = ik
		ak = E
		aL = bB
		P = F
		aM = a6
		I = ai
		J = aj
		K = Q
		goto c
	}
	bC = g - 4
	il = base.B2i32(uint32(bC) < uint32(at))
	if uint32(bC) < uint32(at) {
		aK = il
		ak = E
		aL = bC
		P = F
		aM = a6
		I = ai
		J = aj
		K = Q
		goto c
	}
	im = *(*int32)(unsafe.Add(a, uint32(bC)))
	jM = int64(*(*uint32)(unsafe.Add(a, uint32(d)+36)))
	in = *(*int32)(unsafe.Add(a, uint32(d)))
	fp = *(*int32)(unsafe.Add(a, uint32(in)+64))
	io = *(*int32)(unsafe.Add(a, uint32(fp)))
	ip = *(*int32)(unsafe.Add(a, uint32(io)+8))
	cA = fp
	bD = ip
	aJ = bC
	cB = im
	cC = i + 4
	bP = jM * base.I64_extend_i32_u(E-1)
	goto bw
bx:
	m.StepsLeft = b - 1
	ir = m.T0[bD].(func(*base.Module, int32, int32, int32, int64) int32)(m, cA, aJ, cC, bP)
	a = m.M
	b = m.StepsLeft
	is = m.G1
	if is == 1 {
		j = N
		k = cA
		l = C
		n = bD
		o = aJ
		p = cB
		q = H
		r = g
		s = e
		t = cC
		u = i
		v = d
		w = ai
		x = aj
		y = L
		A = bP
		B = O
		z = 13
		goto a
	}
	dM = ir
	goto by
bz:
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(g-1))))
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(g-3))))
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(g-2))))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = fq | (iu<<16 | iv<<24 | iw<<8)
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cB
	aR = N
	aq = dM
	aS = bD
	aT = aJ
	aU = 0
	aV = fq
	aW = ai
	aX = aj
	a0 = bP
	goto d
bA:
	fr = *(*int32)(unsafe.Add(a, uint32(d)))
	iy = *(*int32)(unsafe.Add(a, uint32(fr)+220))
	cD = fr
	aN = c + 92
	ao = iy
	goto bB
bC:
	m.StepsLeft = b - 1
	iA = m.T0[ao].(func(*base.Module, int32, int32, int32, int32) int32)(m, cD, ak, aN, L)
	a = m.M
	b = m.StepsLeft
	iB = m.G1
	if iB == 1 {
		j = N
		k = cD
		l = C
		n = ak
		o = aN
		p = P
		q = H
		r = g
		s = e
		t = ao
		u = i
		v = d
		w = I
		x = J
		y = L
		A = K
		B = O
		z = 14
		goto a
	}
	cE = iA
	goto bD
bE:
	if cE != 0 {
		aR = N
		aq = cE
		aS = ak
		aT = aN
		aU = P
		aV = ao
		aW = I
		aX = J
		a0 = K
		goto d
	}
	iD = *(*int32)(unsafe.Add(a, uint32(c)+92))
	cF = base.B2i32(aC == 0)
	az = iD
	goto bF
bG:
	if cF != 0 {
		ab = N
		cG = cF
		Y = az
		cH = aN
		goto g
	}
	iF = *(*int32)(unsafe.Add(a, uint32(az)+32))
	if iF == 1 {
		goto cI
	}
cJ:
	ft = *(*int32)(unsafe.Add(a, _consts[48]))
	bE = ft
	aA = base.B2i32(ft == 0)
	goto bH
cI:
	iG = *(*int32)(unsafe.Add(a, uint32(az)+8))
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(iG))))
	iH = base.B2i32(fs == 0)
	if fs == 0 {
		ab = N
		cG = iH
		Y = az
		cH = aN
		goto g
	}
	goto cJ
bI:
	fu = iI
	goto bJ
bK:
	iJ = m.G1
	if base.B2i32(iJ == 0)|base.B2i32(h == 15) != 0 {
		goto cK
	}
	bF = bE
cL:
	iM = m.G1
	if iM == 0 {
		goto cM
	}
	fw = N
	fx = az
cN:
	fy = fw
	dN = bF
	aB = fx
	goto bL
cK:
	m.StepsLeft = b - 1
	iK = m.T0[bE].(func(*base.Module, int32) int32)(m, 411)
	a = m.M
	b = m.StepsLeft
	iL = m.G1
	if iL == 1 {
		j = N
		k = bE
		l = C
		n = az
		o = aA
		p = P
		q = H
		r = g
		s = e
		t = ao
		u = i
		v = d
		w = I
		x = J
		y = L
		A = K
		B = O
		z = 15
		goto a
	}
	bF = iK
	goto cL
cM:
	bG = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if bF != 0 {
		ab = N
		cG = bF
		Y = bG
		cH = aA
		goto g
	}
	fv = base.B2i32(bG == 0)
	if bG == 0 {
		d1 = fv
		d2 = bF
		cW = bG
		cX = aA
		cY = P
		cZ = ao
		goto r
	}
	fw = fv
	fx = bG
	goto cN
bM:
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+28)))
	iO = base.B2i32(fz&32 == 0)
	if fz&32 == 0 {
		dW = iO
		dX = dN
		cV = aB
		dY = aA
		dZ = P
		d0 = ao
		goto cg
	}
	bH = *(*int32)(unsafe.Add(a, uint32(aB)+20))
	iP = *(*int32)(unsafe.Add(a, uint32(bH)+144))
	*(*int32)(unsafe.Add(a, uint32(bH)+144)) = aB
	*(*int32)(unsafe.Add(a, uint32(aB)+16)) = iP
	iQ = *(*int32)(unsafe.Add(a, uint32(bH)+128))
	fA = iQ - 1
	*(*int32)(unsafe.Add(a, uint32(bH)+128)) = fA
	d1 = bH
	d2 = fA
	cW = aB
	cX = aA
	cY = P
	cZ = ao
	goto r
bN:
	fB = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = 16711935
	fE = base.I32_rotr(fC&fD, int32(8))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = fE | base.I32_rotr(fC, int32(24))&fD
	cI = base.B2i32(aC == 0)
	aO = fB + P + 4
	cJ = fE
	goto bO
bP:
	if cI != 0 {
		fP = cI
		dT = P
		dU = cJ
		goto b7
	}
	iT = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+28)))
	cK = base.B2i32(iU&4 == 0)
	ac = iT
	goto bQ
bR:
	if cK != 0 {
		dQ = cK
		aP = cJ
		goto p
	}
	bI = *(*int32)(unsafe.Add(a, uint32(Y)+24))
	fF = *(*int32)(unsafe.Add(a, uint32(ac)+28))
	iW = base.B2i32(uint32(fF) < uint32(bI))
	if uint32(fF) < uint32(bI) {
		dQ = iW
		aP = bI
		goto p
	}
	fG = *(*int32)(unsafe.Add(a, uint32(ac)+104))
	fH = base.B2i32(fG == 0)
	if fG == 0 {
		fN = fH
		cO = ac
		cP = bI
		goto b5
	}
	dO = fH
	cL = bI
	goto bS
bT:
	m.StepsLeft = b - 1
	iY = Fn1753(m, Y)
	a = m.M
	b = m.StepsLeft
	iZ = m.G1
	if iZ == 1 {
		j = ab
		k = dO
		l = C
		n = Y
		o = aO
		p = ac
		q = H
		r = g
		s = e
		t = cL
		u = i
		v = d
		w = I
		x = J
		y = L
		A = K
		B = O
		z = 16
		goto a
	}
	dP = iY
	goto bU
bV:
	fI = *(*int32)(unsafe.Add(a, uint32(ac)+44))
	if fI != 0 {
		aQ = fI
		dV = ac
		a7 = aP
		goto q
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(ac)+156))
	fJ = *(*int32)(unsafe.Add(a, uint32(ac)+168))
	bJ = base.B2i32(uint32(i2) <= uint32(fJ))
	bK = fJ
	goto bW
bX:
	fK = i3
	goto bY
bZ:
	i4 = m.G1
	if base.B2i32(i4 == 0)|base.B2i32(h == 17) != 0 {
		goto cO
	}
	dR = bJ
cP:
	i7 = m.G1
	if i7 == 0 {
		bL = dR
		cM = bK
		cN = aP
		goto o
	}
	dS = dR
	goto b0
cO:
	m.StepsLeft = b - 1
	i5 = Fn1754(m, Y)
	a = m.M
	b = m.StepsLeft
	i6 = m.G1
	if i6 == 1 {
		j = ab
		k = bJ
		l = C
		n = Y
		o = aO
		p = bK
		q = H
		r = g
		s = e
		t = aP
		u = i
		v = d
		w = I
		x = J
		y = L
		A = K
		B = O
		z = 17
		goto a
	}
	dR = i5
	goto cP
b1:
	m.StepsLeft = b - 1
	i9 = Fn1755(m, Y)
	a = m.M
	b = m.StepsLeft
	ja = m.G1
	if ja == 1 {
		j = ab
		k = dS
		l = C
		n = Y
		o = aO
		p = bK
		q = H
		r = g
		s = e
		t = aP
		u = i
		v = d
		w = I
		x = J
		y = L
		A = K
		B = O
		z = 18
		goto a
	}
	fL = i9
	goto b2
b3:
	fM = jb
	goto b4
b6:
	fO = base.B2i32(i == 0)
	if i == 0 {
		cQ = fO
		cR = cO
		cS = cP
		goto h
	}
	base.MemoryCopy(m, aO, g, i)
	cQ = fO
	cR = cO
	cS = cP
	goto h
b8:
	fQ = base.B2i32(i == 0)
	if i == 0 {
		cQ = fQ
		cR = dT
		cS = dU
		goto h
	}
	base.MemoryCopy(m, g, aO, i)
	fR = fQ
	goto b9
ca:
	fS = cQ
	goto cb
cc:
	bM = 0
	ap = *(*int32)(unsafe.Add(a, uint32(c)+92))
	jg = base.B2i32(ap == bM)
	if ap == bM {
		aR = ab
		aq = aQ
		aS = ap
		aT = jg
		aU = bM
		aV = a7
		aW = I
		aX = J
		a0 = K
		goto d
	}
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+28)))
	fT = 0
	fU = base.B2i32(jh&32 == fT)
	if fU != fT {
		bO = ap
		cT = fU
		cU = bM
		goto cd
	}
	bN = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	fV = *(*int32)(unsafe.Add(a, uint32(bN)+144))
	*(*int32)(unsafe.Add(a, uint32(bN)+144)) = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = fV
	ji = *(*int32)(unsafe.Add(a, uint32(bN)+128))
	*(*int32)(unsafe.Add(a, uint32(bN)+128)) = ji - 1
	aR = ab
	aq = aQ
	aS = ap
	aT = bN
	aU = bM
	aV = fV
	aW = I
	aX = J
	a0 = K
	goto d
ce:
	m.StepsLeft = b - 1
	Fn1719(m, bO)
	a = m.M
	b = m.StepsLeft
	jk = m.G1
	if jk == 1 {
		j = ab
		k = aQ
		l = C
		n = bO
		o = cT
		p = cU
		q = H
		r = g
		s = e
		t = a7
		u = i
		v = d
		w = I
		x = J
		y = L
		A = K
		B = O
		z = 19
		goto a
	}
	goto cf
ch:
	m.StepsLeft = b - 1
	Fn1719(m, cV)
	a = m.M
	b = m.StepsLeft
	jn = m.G1
	if jn == 1 {
		j = dW
		k = dX
		l = C
		n = cV
		o = dY
		p = dZ
		q = H
		r = g
		s = e
		t = d0
		u = i
		v = d
		w = I
		x = J
		y = L
		A = K
		B = O
		z = 20
		goto a
	}
	goto ci
cj:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 16947300
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 79468
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 16838181
	c0 = c + 48
	c1 = 11
	goto ck
cl:
	m.StepsLeft = b - 1
	Fn1658(m, 11, 16913046, c0)
	a = m.M
	b = m.StepsLeft
	jq = m.G1
	if jq == 1 {
		j = c0
		k = c1
		l = C
		n = cW
		o = cX
		p = cY
		q = H
		r = g
		s = e
		t = cZ
		u = i
		v = d
		w = I
		x = J
		y = L
		A = K
		B = O
		z = 21
		goto a
	}
	goto cm
cn:
	d3 = C - i
	if d3 == 0 {
		al = aq
		goto b
	}
	if aq != 0 {
		a8 = aR
		ar = aq
		aY = d3
		a9 = aS
		ba = aT
		bb = aU
		bc = H
		bd = g
		be = e
		bf = aV
		bg = i
		bh = aW
		bi = aX
		bj = L
		bk = a0
		bl = O
		goto e
	}
	fW = d3
	fX = g + i
	goto co
cp:
	fY = H + 4
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if d5 != 0 {
		dH = c2
		fa = c3
		C = c4
		E = d5
		dI = c5
		F = c6
		H = fY
		g = c7
		ax = c8
		aI = c9
		ay = da
		ah = db
		Q = di
		goto a0
	}
	fZ = d5
	f0 = fY
	goto cq
cr:
	f1 = c3
	goto cs
ct:
	if ar != 0 {
		al = ar
		goto b
	}
	if aY == 0 {
		al = ar
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 16947300
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 79488
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 16838181
	d6 = c + 16
	d7 = 11
	goto cu
cv:
	m.StepsLeft = b - 1
	Fn1658(m, 11, 16913046, d6)
	a = m.M
	b = m.StepsLeft
	jx = m.G1
	if jx == 1 {
		j = d6
		k = d7
		l = aY
		n = a9
		o = ba
		p = bb
		q = bc
		r = bd
		s = be
		t = bf
		u = bg
		v = d
		w = bh
		x = bi
		y = bj
		A = bk
		B = bl
		z = 22
		goto a
	}
	goto cw
cx:
	m.G0 = c + 96
	m.StepsLeft = b
	return al
}
func Fn2351(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, bX, bY, bZ, b0, b1, e, b2, b3, b4, b5, b6, b7, b8, b9, ca int32
	var c, an, ao, aE, aF, aG, aH, aI, aJ, cb, cc, cd, ce, cf, cg, ch int32
	var i, ci, cj, aK, aL, d, aM, O, aN, P, j, k, ck, aO, Q, w int32
	var cl, aP, aQ, aR, aS, aT, aU, x, R, cm, cn, S, co, aV, cp, cq int32
	var ap, cr, aW, T, aX, aY, aZ, a0, a1, aq, E, F, cs, a2, U, y int32
	var ct, a3, a4, a5, a6, a7, a8, z, V, cu, cv, W, cw, cx, a9, cy int32
	var ar, cz, ba, X, bb, bc, bd, be, bf, as, G, H, cA, bg, Y, f int32
	var cB, bh, bi, bj, bk, bl, bm, A, Z, cC, cD, aa, cE, cF, cG, at int32
	var cH, bn, ab, bo, bp, bq, br, bs, au, I, J, cI, cJ, ac, cK, cL int32
	var cM, av, cN, cO, ad, cP, cQ, cR, aw, cS, bt, bu, ax, ay, ae, cT int32
	var bv, bw, az, af, B, bx, g, cU, by, C, aA, n, cV, cW, cX, ag int32
	var cY, bz, cZ, c0, c1, bA, aB, c2, ah, c3, o, c4, bB, c5, bC, ai int32
	var bD, D, aj, bE, c6, c7, ak, c8, c9, da, aC, db, bF, al, bG, bH int32
	var bI, bJ, bK, am, K, L, N, dc, bL, aD, bM, dd, bN, bO, bP, bQ int32
	var bR, bS, bT, de, bU, bV, bW, df, dg, p, q, r, s, t, u, v int32
	var dh, di, dj, dk, dl, dm, h, dn, do, dp int32
	l = 0
	bX = m.G1
	if bX == 2 {
		goto g
	}
	c = l0
	an = l1
	ao = l2
	aE = l
	aF = l
	aG = l
	aH = l
	aI = l
	aJ = l
h:
	cb = m.G1
	if cb == 2 {
		goto i
	}
	i = l
j:
	ci = m.G1
	if ci == 0 {
		goto k
	}
	aL = aE
l:
	d = an
	aM = aL
	O = aF
	aN = aG
	P = aH
	j = aI
	k = aJ
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ck = m.G1
	if ck == 0 {
		goto n
	}
	Q = aM
	w = aN
o:
	cl = m.G1
	if cl == 0 {
		goto p
	}
	aR = Q
	aS = O
	aT = P
q:
	aU = aR
	x = aS
	R = aT
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = m.G1
	if cm == 0 {
		goto s
	}
	S = aU
t:
	co = m.G1
	aV = 0
	if base.B2i32(co == aV)|base.B2i32(i == aV) != 0 {
		goto u
	}
	ap = S
v:
	cr = m.G1
	if cr == 0 {
		goto w
	}
	aZ = ap
	a0 = x
	a1 = R
x:
	aq = aZ
	E = a0
	F = a1
c:
	cs = m.G1
	if cs == 0 {
		goto y
	}
	U = aq
	y = w
z:
	ct = m.G1
	if ct == 0 {
		goto A
	}
	a5 = U
	a6 = E
	a7 = F
B:
	a8 = a5
	z = a6
	V = a7
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = m.G1
	if cu == 0 {
		goto D
	}
	W = a8
E:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(i == 1) != 0 {
		goto F
	}
	ar = W
G:
	cz = m.G1
	if cz == 0 {
		goto H
	}
	bd = ar
	be = z
	bf = V
I:
	as = bd
	G = be
	H = bf
d:
	cA = m.G1
	if cA == 0 {
		goto J
	}
	Y = as
	f = y
K:
	cB = m.G1
	if cB == 0 {
		goto L
	}
	bj = Y
	bk = G
	bl = H
M:
	bm = bj
	A = bk
	Z = bl
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = m.G1
	if cC == 0 {
		goto O
	}
	aa = bm
P:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(i == 2) != 0 {
		goto Q
	}
	at = aa
R:
	cH = m.G1
	if cH == 0 {
		goto S
	}
	bq = at
	br = A
	bs = Z
T:
	au = bq
	I = br
	J = bs
e:
	cI = m.G1
	if cI == 0 {
		goto U
	}
	ac = au
V:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(i == 3) != 0 {
		goto W
	}
	av = ac
X:
	cN = m.G1
	if cN == 0 {
		goto Y
	}
	ad = av
Z:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(i == 4) != 0 {
		goto aa
	}
	aw = ad
ab:
	cS = m.G1
	if cS == 0 {
		goto ac
	}
	ax = aw
	ay = I
	ae = J
ad:
	cT = m.G1
	if cT == 0 {
		goto ae
	}
	bv = k
af:
	bw = ax
	az = ay
	af = f
	B = ae
	bx = j
	g = bv
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cU = m.G1
	if cU == 0 {
		goto ah
	}
	C = bw
	aA = az
	n = bx
ai:
	cV = m.G1
	if cV == 0 {
		goto aj
	}
	ag = aA
ak:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(i == 5) != 0 {
		goto al
	}
am:
	c0 = m.G1
	if c0 == 0 {
		goto an
	}
	bA = ag
ao:
	aB = bA
ap:
	c2 = m.G1
	if c2 != 0 {
		goto aq
	}
	ah = base.B2i32(aB&8 == 0)
ar:
	c3 = m.G1
	if c3 == 0 {
		goto as
	}
	bC = ah
	ai = af
	bD = B
at:
	D = bC
	aj = bD
	bE = n
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c6 = m.G1
	if c6 == 0 {
		goto av
	}
	ak = bE
aw:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(i == 6) != 0 {
		goto ax
	}
	aC = ak
ay:
	db = m.G1
	if db == 0 {
		goto az
	}
	bI = D
	bJ = aj
	bK = aC
aA:
	am = bI
	K = ai
	L = bJ
	N = bK
b:
	dc = m.G1
	if dc == 0 {
		goto aB
	}
	bN = am
	bO = g
aC:
	bP = bN
	bQ = K
	bR = L
	bS = N
	bT = bO
aD:
	de = m.G1
	if de == 0 {
		goto aE
	}
aF:
	df = m.G1
	if df == 0 {
		goto aG
	}
f:
	m.StepsLeft = b
	return
g:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 36
	b1 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(e)))
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ca = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = b2
	an = ca
	ao = b3
	aE = b4
	aF = b5
	aG = b6
	aH = b7
	aI = b8
	aJ = b9
	goto h
a:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = v
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = u
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 36
	m.StepsLeft = b
	return
i:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	i = ch
	goto j
k:
	if an == 0 {
		goto f
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aK = cj + 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aK
	aL = aK
	goto l
n:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+20))
	Q = base.B2i32(aO == 0)
	w = aO
	goto o
p:
	if Q != 0 {
		aq = Q
		E = O
		F = P
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(w)))
	aQ = base.B2i32(aP <= 0)
	if aP <= 0 {
		aq = aQ
		E = O
		F = P
		goto c
	}
	aR = aQ
	aS = w + 8
	aT = 0
	goto q
s:
	cn = *(*int32)(unsafe.Add(a, uint32(x)))
	S = cn
	goto t
u:
	m.StepsLeft = b - 1
	cp = Fn2520(m, c, S)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		p = S
		q = x
		r = w
		s = R
		t = j
		u = k
		v = 0
		goto a
	}
	ap = cp
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(x))) = ap
	aW = x + 16
	T = R + 1
	aX = *(*int32)(unsafe.Add(a, uint32(w)))
	aY = base.B2i32(T < aX)
	if T < aX {
		aU = aY
		x = aW
		R = T
		goto r
	}
	aZ = aY
	a0 = aW
	a1 = T
	goto x
y:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	U = base.B2i32(a2 == 0)
	y = a2
	goto z
A:
	if U != 0 {
		as = U
		G = E
		H = F
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(y)))
	a4 = base.B2i32(a3 <= 0)
	if a3 <= 0 {
		as = a4
		G = E
		H = F
		goto d
	}
	a5 = a4
	a6 = y + 8
	a7 = 0
	goto B
D:
	cv = *(*int32)(unsafe.Add(a, uint32(z)))
	W = cv
	goto E
F:
	m.StepsLeft = b - 1
	cx = Fn2520(m, c, W)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	cy = m.G1
	if cy == a9 {
		p = W
		q = z
		r = y
		s = V
		t = j
		u = k
		v = a9
		goto a
	}
	ar = cx
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(z))) = ar
	ba = z + 16
	X = V + 1
	bb = *(*int32)(unsafe.Add(a, uint32(y)))
	bc = base.B2i32(X < bb)
	if X < bb {
		a8 = bc
		z = ba
		V = X
		goto C
	}
	bd = bc
	be = ba
	bf = X
	goto I
J:
	bg = *(*int32)(unsafe.Add(a, uint32(d)+40))
	Y = base.B2i32(bg == 0)
	f = bg
	goto K
L:
	if Y != 0 {
		au = Y
		I = G
		J = H
		goto e
	}
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	bi = base.B2i32(bh <= 0)
	if bh <= 0 {
		au = bi
		I = G
		J = H
		goto e
	}
	bj = bi
	bk = f + 8
	bl = 0
	goto M
O:
	cD = *(*int32)(unsafe.Add(a, uint32(A)))
	aa = cD
	goto P
Q:
	m.StepsLeft = b - 1
	cF = Fn2520(m, c, aa)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		p = aa
		q = A
		r = f
		s = Z
		t = j
		u = k
		v = 2
		goto a
	}
	at = cF
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(A))) = at
	bn = A + 16
	ab = Z + 1
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	bp = base.B2i32(ab < bo)
	if ab < bo {
		bm = bp
		A = bn
		Z = ab
		goto N
	}
	bq = bp
	br = bn
	bs = ab
	goto T
U:
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ac = cJ
	goto V
W:
	m.StepsLeft = b - 1
	cL = Fn2520(m, c, ac)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		p = ac
		q = I
		r = f
		s = J
		t = j
		u = k
		v = 3
		goto a
	}
	av = cL
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = av
	cO = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ad = cO
	goto Z
aa:
	m.StepsLeft = b - 1
	cQ = Fn2520(m, c, ad)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		p = ad
		q = I
		r = f
		s = J
		t = j
		u = k
		v = 4
		goto a
	}
	aw = cQ
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aw
	bt = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	ax = base.B2i32(bu <= 0)
	ay = bu
	ae = bt
	goto ad
ae:
	if ax != 0 {
		bP = ay
		bQ = f
		bR = ae
		bS = j
		bT = k
		goto aD
	}
	bv = ae + 8
	goto af
ah:
	by = int32(*(*uint16)(unsafe.Add(a, uint32(g)+13)))
	C = az
	aA = by
	n = base.B2i32(by&4 == 0)
	goto ai
aj:
	if n != 0 {
		aB = aA
		goto ap
	}
	cW = *(*int32)(unsafe.Add(a, uint32(g)+44))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	ag = cX
	goto ak
al:
	bz = 1
	m.StepsLeft = b - 1
	Fn2351(m, c, ag, bz)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == bz {
		p = C
		q = ag
		r = af
		s = B
		t = n
		u = g
		v = 5
		goto a
	}
	goto am
an:
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+13)))
	bA = c1
	goto ao
aq:
	ah = aB
	goto ar
as:
	if ah != 0 {
		am = ah
		K = af
		L = B
		N = n
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)+32))
	c4 = base.B2i32(o == 0)
	if o == 0 {
		am = c4
		K = o
		L = B
		N = n
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(o)))
	c5 = base.B2i32(bB <= 0)
	if bB <= 0 {
		am = c5
		K = o
		L = B
		N = n
		goto b
	}
	bC = o + 8
	ai = o
	bD = 0
	goto at
av:
	c7 = *(*int32)(unsafe.Add(a, uint32(D)))
	ak = c7
	goto aw
ax:
	m.StepsLeft = b - 1
	c9 = Fn2520(m, c, ak)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		p = C
		q = D
		r = ai
		s = aj
		t = ak
		u = g
		v = 6
		goto a
	}
	aC = c9
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(D))) = aC
	bF = D + 16
	al = aj + 1
	bG = *(*int32)(unsafe.Add(a, uint32(ai)))
	bH = base.B2i32(al < bG)
	if al < bG {
		D = bF
		aj = al
		bE = bH
		goto au
	}
	bI = bF
	bJ = al
	bK = bH
	goto aA
aB:
	bL = g + 48
	aD = 1
	bM = C - aD
	dd = base.B2i32(aD < C)
	if aD < C {
		bw = dd
		az = bM
		af = K
		B = L
		bx = N
		g = bL
		goto ag
	}
	bN = bM
	bO = bL
	goto aC
aE:
	bU = 0
	bV = base.B2i32(ao == bU)
	if bV == bU {
		goto aH
	}
aI:
	goto aF
aH:
	bW = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if bW != 0 {
		d = bW
		aM = bV
		O = bP
		aN = bQ
		P = bR
		j = bS
		k = bT
		goto m
	}
	goto aI
aG:
	dg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dg - 1
	goto f
}
func Fn2520(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, dy, dz, dA, dB, dC, B, dD, dE, dF, dG, dH, dI, dJ, dK, dL int32
	var dM, bZ, bh, b0, b1, b2, b3, b4, b5, b6, b7, dN, dO, dP, dQ, dR int32
	var dS, dT, g, dU, b8, b9, ca, f, dV, r, c, cb, cc, I, cd, ak int32
	var J, K, dW, ce, dX, dY, dZ, cf, S, aE, Z, d0, bi, aF, al, cg int32
	var ch, ci, aG, d1, cj, aH, bj, d2, ck, cl, aI, L, aa, aJ, y, N int32
	var O, d3, d4, d5, aK, d6, cm, d7, d8, d9, T, aL, aM, ea, cn, eb int32
	var co, cp, aN, bk, ec, cq, ed, ee, aO, bl, ef, cr, eg, eh, P, bm int32
	var U, bn, ei, ej, ek, cs, el, am, ct, cu, cv, cw, em, en, bo, bp int32
	var bq, br, aP, an, x, eo, cx, ep, eq, d, er, es, aQ, et, eu, bs int32
	var ev, ew, ex, z, ey, ez, eA, eB, cy, ao, cz, eC, eD, cA, bt, cB int32
	var bu, eE, eF, eG, eH, eI, aR, eJ, eK, eL, aS, eM, cC, eN, eO, aT int32
	var ap, aq, eP, eQ, eR, ab, eS, bv, eT, ar, bw, eU, cD, eV, eW, cE int32
	var aU, aV, bx, eX, eY, eZ, cF, by, G, aW, aX, e0, e1, e2, as, cG int32
	var cH, aY, Q, cI, bz, e3, bA, cJ, cK, e4, cL, cM, e5, e6, cN, cO int32
	var bB, bC, e7, e8, e9, C, cP, cQ, ac, aZ, at, ad, ae, fa, a0, cR int32
	var fb, fc, a1, bD, fd, fe, cS, ff, fg, au, af, av, fh, fi, fj, cT int32
	var bE, bF, fk, cU, V, cV, bG, aw, ax, cW, ay, az, fl, bH, cX, fm int32
	var aA, cY, fn, cZ, bI, bJ, bK, bL, bM, bN, bO, bP, fo, c0, e, R int32
	var s, t, D, w, u, v, fp, fq, a2, fr, fs, ft, bQ, fu, fv, a3 int32
	var fw, fx, fy, bR, fz, fA, fB, aB, A, fC, c1, fD, c2, fE, fF, fG int32
	var fH, c3, fI, c4, c5, a4, ag, c6, fJ, fK, a5, fL, fM, fN, bS, fO int32
	var c7, a6, c8, c9, da, db, dc, a7, W, X, fP, dd, fQ, de, fR, a8 int32
	var Y, fS, fT, fU, bT, fV, df, a9, ah, fW, dg, fX, dh, di, ba, ai int32
	var dj, fY, fZ, bb, f0, f1, f2, bU, f3, dk, bc, dl, dm, dn, do, dp int32
	var bV, bW, bX, f4, aC, f5, dq, f6, dr, ds, bY, bd, aD, dt, f7, f8 int32
	var be, f9, ga, gb, du, gc, bf, dv, gd, dw, H, ge, dx, bg, gf, h int32
	var i, j, k, l, n, o, p, q, gg, gh, gi, gj, gk, gl, E, gm int32
	var gn, gp int32
	var aj int64
	F = 0
	dy = m.G1
	if dy == 2 {
		goto n
	}
	bZ = l0
	bh = l1
	b0 = F
	b1 = F
	b2 = F
	b3 = F
	b4 = F
	b5 = F
	b6 = F
	b7 = F
o:
	dN = m.G1
	if dN == 2 {
		goto p
	}
	g = F
q:
	dU = m.G1
	if dU == 0 {
		goto r
	}
	ca = b0
	f = b4
s:
	dV = m.G1
	if dV|bh == 0 {
		goto t
	}
	r = bZ
	c = bh
	cb = ca
	cc = b1
	I = b2
	cd = b3
	ak = b5
	J = b6
	K = b7
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dW = m.G1
	if dW == 0 {
		goto v
	}
	S = cb
	aE = cc
	Z = cd
w:
	d0 = m.G1
	if d0 == 0 {
		goto x
	}
	aI = S
	L = aE
	aa = I
	aJ = Z
	y = ak
	N = J
	O = K
y:
	d3 = m.G1
	if d3 == 0 {
		goto z
	}
	T = r
	aL = aI
	aM = aJ
A:
	ea = m.G1
	if ea == 0 {
		goto B
	}
	aN = aL
	bk = L
C:
	ec = m.G1
	cq = 0
	if base.B2i32(ec == cq)|base.B2i32(g == cq) != 0 {
		goto D
	}
E:
	ee = m.G1
	if ee == 0 {
		H = aN
		goto b
	}
	aO = aN
	bl = bk
F:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(g == 1) != 0 {
		goto G
	}
H:
	eh = m.G1
	if eh == 0 {
		H = aO
		goto b
	}
	P = T
	bm = aO
	U = bl
	bn = aM
g:
	ei = m.G1
	if ei == 0 {
		goto I
	}
	br = bm
	aP = U
	an = aa
	x = bn
J:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(g == 2) != 0 {
		goto K
	}
	d = br
L:
	er = m.G1
	if er == 0 {
		goto M
	}
	aQ = aP
N:
	et = m.G1
	if et == 0 {
		goto O
	}
	bs = P
P:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(g == 3) != 0 {
		goto Q
	}
R:
	ex = m.G1
	if ex == 0 {
		H = d
		goto b
	}
	z = bs
S:
	ey = m.G1
	if ey == 0 {
		goto T
	}
	aR = aQ
U:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(g == 4) != 0 {
		goto V
	}
	aS = an
W:
	eM = m.G1
	if eM == 0 {
		goto X
	}
	aT = aR
	ap = N
	aq = O
Y:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(g == 5) != 0 {
		goto Z
	}
	ab = aT
aa:
	eS = m.G1
	if eS != 0 {
		goto ab
	}
	bv = base.B2i32(ab != aS)
ac:
	eT = m.G1
	if eT == 0 {
		goto ad
	}
	aU = z
	aV = bv
	bx = ap
ae:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(g == 6) != 0 {
		goto af
	}
	cF = d
ag:
	by = aU
	G = cF
	aW = aV
	aX = bx
h:
	e0 = m.G1
	if e0 == 0 {
		goto ah
	}
	bB = by
	bC = ab
ai:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(g == 7) != 0 {
		goto aj
	}
ak:
	e9 = m.G1
	if e9 == 0 {
		bg = G
		goto d
	}
	C = bB
	cP = G
	cQ = bC
	ac = aW
	aZ = x
	at = y
	ad = aX
	ae = aq
al:
	fa = m.G1
	if fa == 0 {
		goto am
	}
	a1 = cP
	bD = cQ
an:
	fd = m.G1
	if fd == 0 {
		goto ao
	}
	au = a1
	af = bD
	av = aZ
ap:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(g == 8) != 0 {
		goto aq
	}
ar:
	fj = m.G1
	if fj == 0 {
		goto as
	}
	cT = au
	bE = af
	bF = av
at:
	fk = m.G1
	if fk == 0 {
		goto au
	}
	V = C
	cV = cT
	bG = bE
	aw = ac
	ax = bF
	cW = at
	ay = ad
	az = ae
av:
	fl = m.G1
	if fl == 0 {
		goto aw
	}
	bI = V
	bJ = cV
	bK = bG
	bL = aw
	bM = ax
	bN = cW
	bO = ay
	bP = az
i:
	fo = m.G1
	if fo != 0 {
		goto ax
	}
	c0 = c + 4
ay:
	e = bI
	R = bJ
	s = bK
	t = bL
	D = bM
	w = c0
	u = bO
	v = bP
c:
	fp = m.G1
	if fp == 0 {
		goto az
	}
	a2 = R
aA:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(g == 9) != 0 {
		goto aB
	}
	bQ = a2
aC:
	fu = m.G1
	if fu == 0 {
		goto aD
	}
	a3 = bQ
aE:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(g == 10) != 0 {
		goto aF
	}
	bR = a3
aG:
	fz = m.G1
	if fz == 0 {
		goto aH
	}
	aB = bR
	A = D
aI:
	fC = m.G1
	if aB != 0 {
		goto aJ
	}
	c1 = 1
aK:
	if c1 != 0 {
		goto aL
	}
aM:
	fG = m.G1
	if fG == 0 {
		goto aN
	}
	c4 = aB
	c5 = s
aO:
	a4 = c4
	ag = c5
	c6 = t
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fJ = m.G1
	if fJ == 0 {
		goto aQ
	}
	a5 = c6
aR:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(g == 12) != 0 {
		goto aS
	}
	bS = a5
aT:
	fO = m.G1
	if fO == 0 {
		goto aU
	}
	da = a4
	db = ag
	dc = bS
aV:
	a7 = da
	W = db
	X = dc
e:
	fP = m.G1
	if fP == 0 {
		goto aW
	}
	a8 = a7
	Y = w
aX:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(g == 13) != 0 {
		goto aY
	}
	bT = a8
aZ:
	fV = m.G1
	if fV == 0 {
		goto a0
	}
	a9 = bT
	ah = A
a1:
	fW = m.G1
	if fW == 0 {
		goto a2
	}
	dh = a9
	di = W
a3:
	ba = dh
	ai = di
	dj = X
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fY = m.G1
	if fY == 0 {
		goto a5
	}
	bb = dj
a6:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(g == 14) != 0 {
		goto a7
	}
	bU = bb
a8:
	f3 = m.G1
	if f3 == 0 {
		goto a9
	}
	dn = ba
	do = ai
	dp = bU
ba:
	bV = dn
	bW = do
	bX = dp
j:
	f4 = m.G1
	if f4 == 0 {
		goto bb
	}
	dr = bV
	ds = bW
	bY = ah
bc:
	bd = dr
	aD = ds
	dt = bX
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f7 = m.G1
	if f7 == 0 {
		goto be
	}
	be = dt
bf:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(g == 15) != 0 {
		goto bg
	}
	du = be
bh:
	gc = m.G1
	if gc == 0 {
		goto bi
	}
	dw = bd
bj:
	H = dw
b:
	ge = m.G1
	if ge != 0 {
		goto bk
	}
	dx = c
bl:
	bg = dx
d:
	gf = m.G1
	if gf == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 40
	dC = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = *(*int32)(unsafe.Add(a, uint32(B)))
	dE = *(*int32)(unsafe.Add(a, uint32(B)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(B)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(B)+16))
	dH = *(*int32)(unsafe.Add(a, uint32(B)+20))
	dI = *(*int32)(unsafe.Add(a, uint32(B)+24))
	dJ = *(*int32)(unsafe.Add(a, uint32(B)+28))
	dK = *(*int32)(unsafe.Add(a, uint32(B)+32))
	dL = *(*int32)(unsafe.Add(a, uint32(B)+36))
	dM = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bZ = dD
	bh = dM
	b0 = dE
	b1 = dF
	b2 = dG
	b3 = dH
	b4 = dI
	b5 = dJ
	b6 = dK
	b7 = dL
	goto o
a:
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = q
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk + 4
	gl = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(E))) = h
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(E)+36)) = p
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + 40
	m.StepsLeft = b
	return 0
p:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	g = dT
	goto q
r:
	b8 = m.G0
	b9 = b8 + -64
	m.G0 = b9
	ca = b8
	f = b9
	goto s
t:
	bg = 0
	goto d
v:
	ce = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ce&3 == 0 {
		goto k
	}
	dX = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dY = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if dX != dY {
		goto k
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = dZ
k:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	S = ce
	aE = cf
	Z = base.B2i32(cf == 179)
	goto w
x:
	if Z != 0 {
		C = r
		cP = S
		cQ = aE
		ac = I
		aZ = Z
		at = ak
		ad = J
		ae = K
		goto al
	}
	bi = aE - 168
	switch bi {
	case 0:
	case 1:
		V = r
		cV = S
		bG = bi
		aw = I
		ax = Z
		cW = ak
		ay = J
		az = K
		goto av
	default:
		bI = r
		bJ = S
		bK = bi
		bL = I
		bM = Z
		bN = ak
		bO = J
		bP = K
		goto i
	}
	aF = c + 4
	al = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ch = base.B2i32(al != cg)
	if al != cg {
		e = r
		R = S
		s = ch
		t = I
		D = al
		w = aF
		u = J
		v = K
		goto c
	}
	ci = S & 32
	if ci != 0 {
		e = r
		R = ci
		s = ch
		t = I
		D = al
		w = aF
		u = J
		v = K
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(r)+20))
	d1 = base.B2i32(aG == 0)
	if aG == 0 {
		e = r
		R = d1
		s = aG
		t = I
		D = al
		w = aF
		u = J
		v = K
		goto c
	}
	cj = int32(*(*int16)(unsafe.Add(a, uint32(c)+32)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+cj<<4+8)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if bj == 176 {
		goto bn
	}
	ck = bj
bo:
	cl = ck & 255
	aI = cl
	L = aH
	aa = bj
	aJ = aH
	y = aF
	N = cj
	O = base.B2i32(cl == 177)
	goto y
bn:
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+2)))
	ck = d2
	goto bo
z:
	if O == 0 {
		goto bp
	}
	aK = aJ
bq:
	d6 = *(*int32)(unsafe.Add(a, uint32(aK)+20))
	cm = *(*int32)(unsafe.Add(a, uint32(d6)))
	d7 = base.B2i32(cm < 2)
	if cm < 2 {
		P = r
		bm = d7
		U = L
		bn = aK
		goto g
	}
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(L)+5)))
	d9 = *(*int32)(unsafe.Add(a, uint32(r)))
	T = d9
	aL = base.B2i32(d8&16 == 0)
	aM = aK
	goto A
bp:
	d4 = base.B2i32(aI != 139)
	if aI != 139 {
		P = r
		bm = d4
		U = L
		bn = aJ
		goto g
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(L)+20))
	aK = d5
	goto bq
B:
	if aL != 0 {
		aO = aL
		bl = L
		goto F
	}
	cn = *(*int32)(unsafe.Add(a, uint32(T)+40))
	if cn != 0 {
		H = cn
		goto b
	}
	eb = *(*int32)(unsafe.Add(a, uint32(L)+20))
	co = *(*int32)(unsafe.Add(a, uint32(eb)+20))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = cp
	aN = co
	bk = cp
	goto C
D:
	m.StepsLeft = b - 1
	Fn1725(m, T, 16905943, f)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		h = T
		i = aN
		j = bk
		k = aa
		l = aM
		n = y
		o = N
		p = O
		q = 0
		goto a
	}
	goto E
G:
	m.StepsLeft = b - 1
	Fn1725(m, T, 16898555, 0)
	a = m.M
	b = m.StepsLeft
	cr = 1
	eg = m.G1
	if eg == cr {
		h = T
		i = aO
		j = bl
		k = aa
		l = aM
		n = y
		o = N
		p = O
		q = cr
		goto a
	}
	goto H
I:
	ej = *(*int32)(unsafe.Add(a, uint32(P)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	cs = *(*int32)(unsafe.Add(a, uint32(P)+12))
	el = base.B2i32(cs == 0)
	if cs == 0 {
		bo = el
		bp = U
		bq = aa
		goto l
	}
	am = *(*int32)(unsafe.Add(a, uint32(P)+8))
	ct = base.B2i32(aa != 168)
	if ct == 0 {
		goto br
	}
	cw = ct
bs:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = aj
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = aj
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aj
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = aj
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aj
	em = 65437
	*(*uint16)(unsafe.Add(a, uint32(f)+40)) = uint16(em)
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = am
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = U
	en = 179
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(en)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 262144
	bo = am
	bp = f + 8
	bq = cw
l:
	br = bo
	aP = bp
	an = bq
	x = ek
	goto J
br:
	cu = *(*int32)(unsafe.Add(a, uint32(U)+28))
	cv = base.B2i32(cu == am)
	if cu == am {
		bo = am
		bp = U
		bq = cv
		goto l
	}
	cw = cv
	goto bs
K:
	cx = 0
	m.StepsLeft = b - 1
	ep = Fn2311(m, x, aP, cx, cx)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		h = P
		i = br
		j = aP
		k = an
		l = x
		n = y
		o = N
		p = O
		q = 2
		goto a
	}
	d = ep
	goto L
M:
	es = int32(*(*uint8)(unsafe.Add(a, uint32(x)+83)))
	aQ = base.B2i32(es == 0)
	goto N
O:
	if aQ != 0 {
		z = P
		goto S
	}
	eu = base.B2i32(d == 0)
	if d == 0 {
		H = d
		goto b
	}
	bs = eu
	goto P
Q:
	m.StepsLeft = b - 1
	Fn1664(m, x, d)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		h = bs
		i = d
		j = aQ
		k = an
		l = x
		n = y
		o = N
		p = O
		q = 3
		goto a
	}
	goto R
T:
	ez = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if ez != 0 {
		goto bt
	}
bu:
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if eB == 171 {
		goto bv
	}
bw:
	eI = *(*int32)(unsafe.Add(a, uint32(z)))
	aR = eI
	goto U
bt:
	eA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = eA | 2097152
	goto bu
bv:
	cy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if cy&532480 == 0 {
		bu = d
		goto m
	}
	ao = d
	cz = cy
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cz&524288 != 0 {
		goto by
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if eD != 114 {
		bu = ao
		goto m
	}
	cA = ao + 12
bz:
	bt = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	if cB&532480 != 0 {
		ao = bt
		cz = cB
		goto bx
	}
	bu = bt
m:
	eE = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(eE)+4)))
	eG = 156
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(eG)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = base.B2i32(eF == 0)
	eH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = eH | 2048
	goto bw
by:
	eC = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	cA = eC + 8
	goto bz
V:
	m.StepsLeft = b - 1
	eK = Fn1882(m, aR, d)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		h = z
		i = d
		j = aR
		k = an
		l = x
		n = y
		o = N
		p = O
		q = 4
		goto a
	}
	aS = eK
	goto W
X:
	cC = *(*int32)(unsafe.Add(a, uint32(z)+24))
	eN = *(*int32)(unsafe.Add(a, uint32(cC+N<<4+8)))
	eO = *(*int32)(unsafe.Add(a, uint32(z)))
	aT = eO
	ap = eN
	aq = cC
	goto Y
Z:
	m.StepsLeft = b - 1
	eQ = Fn1882(m, aT, ap)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		h = z
		i = d
		j = aT
		k = aS
		l = x
		n = y
		o = ap
		p = aq
		q = 5
		goto a
	}
	ab = eQ
	goto aa
ab:
	bv = aS
	goto ac
ad:
	if bv == 0 {
		goto bA
	}
	cD = ap
bB:
	eV = *(*int32)(unsafe.Add(a, uint32(z)))
	if ab != 0 {
		goto bC
	}
	cE = 17929037
bD:
	aU = cE
	aV = eV
	bx = cD
	goto ae
bA:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	bw = base.B2i32(ar == 114)
	if ar == 114 {
		by = z
		G = d
		aW = ar
		aX = bw
		goto h
	}
	eU = base.B2i32(ar == 168)
	if ar == 168 {
		by = z
		G = d
		aW = eU
		aX = bw
		goto h
	}
	cD = bw
	goto bB
bC:
	eW = *(*int32)(unsafe.Add(a, uint32(ab)))
	cE = eW
	goto bD
af:
	m.StepsLeft = b - 1
	eY = Fn2504(m, aV, d, aU)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		h = aU
		i = d
		j = ab
		k = aV
		l = x
		n = y
		o = bx
		p = aq
		q = 6
		goto a
	}
	cF = eY
	goto ag
ah:
	e1 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = e1 & -513
	e2 = *(*int32)(unsafe.Add(a, uint32(y)))
	as = e2 & 3
	cG = 0
	cH = base.B2i32(as == cG)
	if cH == cG {
		goto bE
	}
	cO = cH
bF:
	bB = as
	bC = cO
	goto ai
bE:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if G != 0 {
		goto bG
	}
bH:
	cO = aY
	goto bF
bG:
	Q = G
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+36)) = aY
	cI = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = cI | as
	if cI&4096 != 0 {
		goto f
	}
	bz = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	if bz == 0 {
		goto f
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if e3 <= 0 {
		goto f
	}
	bA = 8
	cJ = bz
	cK = 0
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(bA+cJ)))
	m.StepsLeft = b - 1
	Fn2383(m, e4, aY, as)
	a = m.M
	b = m.StepsLeft
	cL = cK + 1
	cM = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	e5 = *(*int32)(unsafe.Add(a, uint32(cM)))
	if cL < e5 {
		bA = bA + 16
		cJ = cM
		cK = cL
		goto bJ
	}
f:
	e6 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	m.StepsLeft = b - 1
	Fn2383(m, e6, aY, as)
	a = m.M
	b = m.StepsLeft
	cN = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if cN != 0 {
		Q = cN
		goto bI
	}
	goto bH
aj:
	m.StepsLeft = b - 1
	Fn1664(m, x, c)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		h = bB
		i = G
		j = bC
		k = aW
		l = x
		n = y
		o = aX
		p = aq
		q = 7
		goto a
	}
	goto ak
am:
	a0 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fb = base.B2i32(a0 != cR)
	if a0 != cR {
		bI = C
		bJ = fb
		bK = a0
		bL = ac
		bM = aZ
		bN = at
		bO = ad
		bP = ae
		goto i
	}
	fc = *(*int32)(unsafe.Add(a, uint32(C)+20))
	a1 = fc
	bD = a0
	goto an
ao:
	if a1 != 0 {
		cT = a1
		bE = bD
		bF = aZ
		goto at
	}
	fe = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cS
	ff = *(*int32)(unsafe.Add(a, uint32(C)))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	au = cS
	af = fe
	av = fg
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn1664(m, av, c)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		h = C
		i = au
		j = af
		k = ac
		l = av
		n = at
		o = ad
		p = ae
		q = 8
		goto a
	}
	goto ar
as:
	if af != 0 {
		r = C
		c = af
		cb = au
		cc = af
		I = ac
		cd = av
		ak = at
		J = ad
		K = ae
		goto u
	}
	bg = au
	goto d
au:
	cU = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cU
	e = C
	R = cU
	s = bE
	t = ac
	D = bF
	w = c + 4
	u = ad
	v = ae
	goto c
aw:
	bH = c + 4
	cX = *(*int32)(unsafe.Add(a, uint32(V)+20))
	fm = base.B2i32(cX == 0)
	if cX == 0 {
		e = V
		R = fm
		s = bG
		t = aw
		D = ax
		w = bH
		u = ay
		v = az
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	cY = *(*int32)(unsafe.Add(a, uint32(V)+16))
	fn = base.B2i32(aA < cY)
	if aA < cY {
		e = V
		R = fn
		s = aA
		t = aw
		D = ax
		w = bH
		u = ay
		v = az
		goto c
	}
	cZ = aA - 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(cZ)
	e = V
	R = cZ
	s = aA
	t = aw
	D = ax
	w = bH
	u = ay
	v = az
	goto c
ax:
	c0 = bN
	goto ay
az:
	fq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a2 = fq
	goto aA
aB:
	m.StepsLeft = b - 1
	fs = Fn2520(m, e, a2)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		h = e
		i = a2
		j = s
		k = t
		l = D
		n = w
		o = u
		p = v
		q = 9
		goto a
	}
	bQ = fs
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bQ
	fv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a3 = fv
	goto aE
aF:
	m.StepsLeft = b - 1
	fx = Fn2520(m, e, a3)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		h = e
		i = a3
		j = s
		k = t
		l = D
		n = w
		o = u
		p = v
		q = 10
		goto a
	}
	bR = fx
	goto aG
aH:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bR
	fA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	aB = base.B2i32(fB&16 == 0)
	A = fA
	goto aI
aJ:
	c1 = fC
	goto aK
aL:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(g == 11) != 0 {
		goto bK
	}
bL:
	fF = m.G1
	if fF == 0 {
		a7 = aB
		W = s
		X = t
		goto e
	}
	goto aM
bK:
	c2 = 1
	m.StepsLeft = b - 1
	Fn2351(m, e, A, c2)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == c2 {
		h = e
		i = aB
		j = s
		k = t
		l = A
		n = w
		o = u
		p = v
		q = 11
		goto a
	}
	goto bL
aN:
	fH = base.B2i32(A == 0)
	if A == 0 {
		a7 = fH
		W = s
		X = t
		goto e
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(A)))
	fI = base.B2i32(c3 <= 0)
	if c3 <= 0 {
		a7 = fI
		W = s
		X = t
		goto e
	}
	c4 = 0
	c5 = A + 8
	goto aO
aQ:
	fK = *(*int32)(unsafe.Add(a, uint32(ag)))
	a5 = fK
	goto aR
aS:
	m.StepsLeft = b - 1
	fM = Fn2520(m, e, a5)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		h = e
		i = a4
		j = ag
		k = a5
		l = A
		n = w
		o = u
		p = v
		q = 12
		goto a
	}
	bS = fM
	goto aT
aU:
	*(*int32)(unsafe.Add(a, uint32(ag))) = bS
	c7 = ag + 16
	a6 = a4 + 1
	c8 = *(*int32)(unsafe.Add(a, uint32(A)))
	c9 = base.B2i32(a6 < c8)
	if a6 < c8 {
		a4 = a6
		ag = c7
		c6 = c9
		goto aP
	}
	da = a6
	db = c7
	dc = c9
	goto aV
aW:
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(w)+3)))
	fQ = base.B2i32(dd&1 == 0)
	if dd&1 == 0 {
		H = fQ
		goto b
	}
	de = *(*int32)(unsafe.Add(a, uint32(c)+44))
	fR = *(*int32)(unsafe.Add(a, uint32(de)+40))
	a8 = fR
	Y = de
	goto aX
aY:
	m.StepsLeft = b - 1
	fT = Fn2520(m, e, a8)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		h = e
		i = a8
		j = W
		k = X
		l = A
		n = Y
		o = u
		p = v
		q = 13
		goto a
	}
	bT = fT
	goto aZ
a0:
	*(*int32)(unsafe.Add(a, uint32(Y)+40)) = bT
	df = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	a9 = base.B2i32(df == 0)
	ah = df
	goto a1
a2:
	if a9 != 0 {
		bV = a9
		bW = W
		bX = X
		goto j
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ah)))
	fX = base.B2i32(dg <= 0)
	if dg <= 0 {
		bV = fX
		bW = W
		bX = X
		goto j
	}
	dh = 0
	di = ah + 8
	goto a3
a5:
	fZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	bb = fZ
	goto a6
a7:
	m.StepsLeft = b - 1
	f1 = Fn2520(m, e, bb)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		h = e
		i = ba
		j = ai
		k = bb
		l = ah
		n = Y
		o = u
		p = v
		q = 14
		goto a
	}
	bU = f1
	goto a8
a9:
	*(*int32)(unsafe.Add(a, uint32(ai))) = bU
	dk = ai + 16
	bc = ba + 1
	dl = *(*int32)(unsafe.Add(a, uint32(ah)))
	dm = base.B2i32(bc < dl)
	if bc < dl {
		ba = bc
		ai = dk
		dj = dm
		goto a4
	}
	dn = bc
	do = dk
	dp = dm
	goto ba
bb:
	aC = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	f5 = base.B2i32(aC == 0)
	if aC == 0 {
		H = f5
		goto b
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aC)))
	f6 = base.B2i32(dq <= 0)
	if dq <= 0 {
		H = f6
		goto b
	}
	dr = 0
	ds = aC + 8
	bY = aC
	goto bc
be:
	f8 = *(*int32)(unsafe.Add(a, uint32(aD)))
	be = f8
	goto bf
bg:
	m.StepsLeft = b - 1
	ga = Fn2520(m, e, be)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		h = e
		i = bd
		j = aD
		k = be
		l = bY
		n = Y
		o = u
		p = v
		q = 15
		goto a
	}
	du = ga
	goto bh
bi:
	*(*int32)(unsafe.Add(a, uint32(aD))) = du
	bf = bd + 1
	dv = *(*int32)(unsafe.Add(a, uint32(bY)))
	gd = base.B2i32(bf < dv)
	if bf < dv {
		bd = bf
		aD = aD + 16
		dt = gd
		goto bd
	}
	dw = bf
	goto bj
bk:
	dx = H
	goto bl
bm:
	m.G0 = f - -64
	m.StepsLeft = b
	return bg
}
func Fn2600(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	fA = Fn2231(m, g, 54, c, f)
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
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[49]))))
	if bx == cD {
		goto ch
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+uint32(_consts[50]))))
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+uint32(_consts[50]))))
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
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+uint32(_consts[49]))))
	if bz == bA {
		goto ck
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+uint32(_consts[50]))))
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+uint32(_consts[50]))))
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
	fY = Fn1684(m, e, 60)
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
	f2 = Fn2311(m, e, c, d4, d4)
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
	Fn1664(m, e, V)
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
	gb = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = gb
	gc = *(*int32)(unsafe.Add(a, _consts[52]))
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
	ge = Fn2311(m, e, c, d8, d8)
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
	gl = Fn2311(m, e, c, ed, ed)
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
	gr = Fn1684(m, bI, 52)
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
	Fn1725(m, g, 16970054, aU)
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
	Fn1664(m, bN, ad)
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
	g1 = Fn1684(m, bP, 72)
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
	Fn1664(m, bP, aX)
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
	hm = Fn1684(m, bQ, 52)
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
	Fn1725(m, g, 16970054, aY)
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
	Fn1664(m, bW, af)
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
	hV = Fn1684(m, bX, 72)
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
	Fn1664(m, bX, a1)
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
	iH = Fn1685(m, S, B, ds)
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
	Fn1864(m, S, B)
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
	Fn1664(m, S, a5)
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
	i7 = Fn2311(m, e, f, eL, eL)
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
	je = Fn1684(m, b3, 59)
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
	jh = int32(*(*uint16)(unsafe.Add(a, _consts[53])))
	*(*uint16)(unsafe.Add(a, uint32(v)+56)) = uint16(jh)
	ji = *(*int32)(unsafe.Add(a, _consts[49]))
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
	Fn1725(m, g, 16970054, b5)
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
	jr = Fn1684(m, b7, 52)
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
	Fn1725(m, g, 16970054, ca)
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
	Fn2271(m, g, w)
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
	Fn1664(m, cd, ah)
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
	Fn1864(m, e, z)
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
	jR = Fn1684(m, cf, 52)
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
	Fn1725(m, g, 16970054, A)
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
	Fn1664(m, cl, aE)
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
	j7 = Fn2231(m, g, 54, c, x)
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
	ka = Fn2268(m, g, dr, G)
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
func Fn2670(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, fy, fz, fA, fB, fC, C, fD, fE, fF, fG, fH, fI, fJ, fK, fL int32
	var fM, fN, fO, y, c4, cf, c5, c6, c7, c8, c9, da, aD, aE, db, fP int32
	var fQ, fR, fS, fT, fU, fV, aF, fW, fX, X, cg, bh, ch, dc, bi, ci int32
	var dd, de, df, fY, dg, dh, fZ, cj, f0, bj, ck, Y, g, Z, aa, aG int32
	var aH, aI, f1, cl, f2, di, dj, dk, dl, bk, cm, f3, dm, f4, f5, cn int32
	var f6, dn, co, bl, f7, f8, aJ, f9, do, ga, gb, dp, dq, gc, dr, aK int32
	var ap, gd, bm, ge, ds, gf, gg, ab, gh, bn, gi, gj, gk, dt, gl, aL int32
	var gm, gn, gp, cp, gq, du, dv, gr, dw, dx, dy, dz, bo, bp, bq, ac int32
	var gs, cq, gt, dA, dB, e, dC, dD, aM, c, aN, aO, x, aq, d, ad int32
	var T, f, gu, dE, aP, br, gv, aQ, gw, gx, gy, dF, gz, cr, dG, cs int32
	var aR, gA, gB, aS, gC, gD, gE, gF, h, gG, dH, gH, dI, bs, dJ, dK int32
	var dL, dM, ar, dN, bt, ct, cu, cv, gI, dO, dP, ae, bu, dQ, aT, cw int32
	var gJ, gK, bv, gL, dR, bw, bx, gM, dS, gN, gO, gP, gQ, dT, dU, gR int32
	var dV, aU, cx, gS, dW, by, dX, dY, dZ, d0, d1, aV, aW, as, af, gT int32
	var gU, aX, gV, at, gW, gX, D, gY, d2, au, gZ, av, g0, bz, d3, bA int32
	var ag, d4, g1, bB, bC, g2, d5, g3, g4, d6, g5, g6, d7, g7, g8, aY int32
	var g9, ha, cy, d8, bD, d9, hb, ea, eb, ec, cz, bE, bF, bG, bH, bI int32
	var cA, cB, bJ, aZ, aw, cC, hc, hd, he, a0, ed, a1, ee, ef, bK, ah int32
	var eg, hf, bL, hg, eh, hh, hi, ei, hj, hk, ej, hl, hm, a2, hn, cD int32
	var ek, bM, el, ho, em, en, cE, cF, cG, hp, cH, eo, ep, eq, er, es int32
	var et, eu, ev, ew, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, hq int32
	var ex, hr, ey, ax, ez, i, a3, a4, a5, hs, eA, ay, bN, ht, eB, eC int32
	var eD, eE, cT, eF, U, R, eG, eH, cU, hu, eI, eJ, eK, cV, bO, V int32
	var S, hv, hw, hx, bP, hy, hz, hA, hB, eL, bQ, hC, cW, ai, hD, hE int32
	var hF, bR, bS, hG, hH, hI, eM, hJ, hK, hL, eN, cX, cY, hM, bT, hN int32
	var hO, bU, bV, hP, hQ, hR, eO, eP, az, hS, bW, eQ, hT, eR, eS, eT int32
	var eU, eV, eW, eX, a6, aj, ak, al, am, I, A, hU, hV, eY, bX, hW int32
	var eZ, J, bY, hX, a7, hY, hZ, e0, cZ, e1, e2, h0, e3, a8, aA, W int32
	var aB, h1, h2, h3, h4, h5, bZ, h6, h7, h8, e4, h9, b0, ia, ib, a9 int32
	var b1, ic, b2, id, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, c0, F int32
	var G, H, ie, ig, b3, b4, ih, ii, ij, ba, ik, bb, c1, ff, fg, fh int32
	var z, fi, il, im, b5, bc, in, io, ip, b6, iq, ir, b7, bd, is, it int32
	var iu, b8, iv, iw, b9, be, ix, iy, iz, ca, iA, fj, fk, c2, cb, iB int32
	var fl, fm, iC, iD, cc, cd, iE, iF, iG, aC, iH, c3, bf, iI, fn, fo int32
	var fp, K, L, N, O, P, Q, iJ, iK, iL, bg, fq, fr, fs, ft, fu int32
	var fv, fw, iM, fx, an, ao, iN, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, iO, iP, iQ, iR, iS, iT, E, iU, iV, iW int32
	var ce, iX, iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8 int64
	B = 0
	fy = m.G1
	if fy == 2 {
		goto k
	}
	y = l0
	c4 = B
	cf = B
	c5 = B
	c6 = B
	c7 = B
	c8 = B
	c9 = B
	da = B
	aD = B
	aE = B
	db = B
l:
	fP = m.G1
	if fP == 2 {
		goto m
	}
	aF = B
n:
	fW = m.G1
	if fW == 0 {
		goto o
	}
	bj = c4
	ck = cf
	Y = c5
	g = c6
	Z = c7
	aa = c8
	aG = c9
	aH = da
	aI = db
p:
	f1 = m.G1
	if f1 == 0 {
		goto q
	}
	bk = bj
	cm = ck
r:
	f3 = m.G1
	dm = 0
	if base.B2i32(f3 == dm)|base.B2i32(aF == dm) != 0 {
		goto s
	}
	cn = cm
t:
	f6 = m.G1
	if cn != 0 {
		goto u
	}
	dn = 1
v:
	if dn == 0 {
		an = bk
		ao = g
		goto c
	}
	co = bk
	bl = cn
g:
	f7 = m.G1
	if f7 == 0 {
		goto w
	}
	aJ = co
x:
	f9 = m.G1
	if f9 == 0 {
		goto y
	}
	aK = bl
	ap = Z
z:
	gd = m.G1
	if gd == 0 {
		goto A
	}
	bm = aJ
B:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(aF == 1) != 0 {
		goto C
	}
D:
	gg = m.G1
	if gg == 0 {
		bo = aK
		bp = ap
		bq = aa
		ac = 1
		goto e
	}
	ab = bm
E:
	gh = m.G1
	if gh != 0 {
		goto F
	}
	bn = g - -64
G:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(aF == 2) != 0 {
		goto H
	}
	dt = bn
I:
	gl = m.G1
	if gl != 0 {
		goto J
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g)+64))
	gm = *(*int32)(unsafe.Add(a, uint32(aL)+248))
	gn = *(*int32)(unsafe.Add(a, uint32(ab)+24))
	*(*int32)(unsafe.Add(a, uint32(aL)+248)) = gm - gn
	gp = *(*int32)(unsafe.Add(a, uint32(g)+52))
	cp = gp & 32784
	gq = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = cp | gq
	du = *(*int32)(unsafe.Add(a, uint32(g)+48))
	dv = base.B2i32(0 < du)
	if 0 < du {
		bo = dv
		bp = aL
		bq = cp
		ac = 1
		goto e
	}
	gr = *(*int32)(unsafe.Add(a, uint32(aL)+40))
	dw = dv
	dx = aL
	dy = cp
	dz = base.B2i32(0 < gr)
K:
	bo = dw
	bp = dx
	bq = dy
	ac = dz
e:
	gs = m.G1
	if gs == 0 {
		goto L
	}
	dA = bo
	dB = aH
M:
	e = y
	dC = ac
	dD = dA
	aM = Y
	c = g
	aN = bp
	aO = bq
	x = aF
	aq = aG
	d = dB
	ad = aD
	T = aE
	f = aI
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gu = m.G1
	if gu == 0 {
		goto O
	}
	aP = dC
	br = dD
P:
	gv = m.G1
	if gv == 0 {
		goto Q
	}
	aQ = br
R:
	gw = m.G1
	if base.B2i32(gw == 0)|base.B2i32(x == 3) != 0 {
		goto S
	}
T:
	gy = m.G1
	if gy == 0 {
		goto U
	}
	dG = aP
V:
	cs = dG
	aR = aQ
h:
	gA = m.G1
	if gA == 0 {
		goto W
	}
	aS = cs
X:
	gC = m.G1
	if gC|aS == 0 {
		goto Y
	}
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(x == 4) != 0 {
		goto Z
	}
	h = aN
aa:
	gG = m.G1
	if gG == 0 {
		goto ab
	}
	bt = aS
	ct = aR
	cu = aM
	cv = aO
ac:
	gI = m.G1
	if gI == 0 {
		goto ad
	}
	dO = bt
	dP = ct
ae:
	ae = dO
	bu = dP
	dQ = cu
	aT = cv
	cw = aq
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gJ = m.G1
	if gJ == 0 {
		goto ag
	}
	bv = dQ
ah:
	gL = m.G1
	if gL == 0 {
		goto ai
	}
	bw = bv
	bx = cw
aj:
	gM = m.G1
	if bx != 0 {
		goto ak
	}
	dS = 1
al:
	if dS != 0 {
		goto am
	}
	dU = aT
an:
	gR = m.G1
	if gR == 0 {
		goto ao
	}
ap:
	dV = bw
	aU = dU
	cx = bx
aq:
	gS = m.G1
	if gS == 0 {
		goto ar
	}
	dY = ae
	dZ = bu
	d0 = dV
as:
	d1 = dY
	aV = dZ
	aW = d0
	as = aU
	af = cx
at:
	gT = m.G1
	if gT == 0 {
		goto au
	}
	aX = d1
av:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(x == 6) != 0 {
		goto aw
	}
	D = ad
ax:
	gY = m.G1
	if gY == 0 {
		goto ay
	}
	cA = aX
	cB = aV
	bJ = aW
	aZ = as
	aw = af
	cC = T
az:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(x == 7) != 0 {
		goto aA
	}
aB:
	he = m.G1
	if he == 0 {
		goto aC
	}
	cN = cA
	cO = cB
	cP = bJ
	cQ = aZ
	cR = aw
	cS = cC
aD:
	hq = m.G1
	if base.B2i32(hq == 0)|base.B2i32(x == 8) != 0 {
		goto aE
	}
aF:
	ey = cN
	ax = cO
	ez = cP
	i = h
	a3 = cQ
	a4 = cR
	a5 = cS
aG:
	hs = m.G1
	if hs == 0 {
		goto aH
	}
	ay = ey
	bN = ez
aI:
	ht = m.G1
	if ht == 0 {
		goto aJ
	}
	eD = bN
	eE = a3
aK:
	cT = ay
	eF = ax
	U = eD
	R = eE
	eG = a4
	eH = D
	cU = a5
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hu = m.G1
	if hu == 0 {
		goto aM
	}
	cV = cT
	bO = eF
	V = eG
	S = eH
aN:
	hv = m.G1
	if hv == 0 {
		goto aO
	}
	bP = cV
aP:
	hy = m.G1
	if base.B2i32(hy == 0)|base.B2i32(x == 9) != 0 {
		goto aQ
	}
aR:
	hA = m.G1
	if hA == 0 {
		goto aS
	}
	eL = bP
aT:
	bQ = eL
aU:
	hC = m.G1
	if hC == 0 {
		goto aV
	}
	cW = bO
	ai = cU
aW:
	hD = m.G1
	if hD == 0 {
		goto aX
	}
	bR = bQ
	bS = cW
aY:
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(x == 10) != 0 {
		goto aZ
	}
	eM = bS
a0:
	hJ = m.G1
	if hJ == 0 {
		goto a1
	}
	eN = bR
a2:
	cX = eN
	cY = eM
a3:
	hM = m.G1
	if hM != 0 {
		goto a4
	}
	bT = base.B2i32(cX&8 == 0)
a5:
	hN = m.G1
	if hN == 0 {
		goto a6
	}
	bU = bT
	bV = cY
a7:
	hP = m.G1
	if base.B2i32(hP == 0)|base.B2i32(x == 11) != 0 {
		goto a8
	}
	eO = bV
a9:
	eP = bU
	az = eO
ba:
	hS = m.G1
	if hS == 0 {
		goto bb
	}
	eU = eP
	eV = U
	eW = R
	eX = V
bc:
	a6 = eU
	aj = az
	ak = eV
	al = eW
	am = eX
	I = S
	A = ai
d:
	hU = m.G1
	if hU == 0 {
		goto bd
	}
	bX = a6
be:
	hW = m.G1
	if hW == 0 {
		goto bf
	}
	J = bX
	bY = aj
bg:
	hX = m.G1
	if hX == 0 {
		goto bh
	}
	a8 = bY
	aA = ak
	W = al
	aB = am
bi:
	h1 = m.G1
	if h1 == 0 {
		goto bj
	}
bk:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(x == 12) != 0 {
		goto bl
	}
bm:
	h4 = m.G1
	if h4 == 0 {
		goto bn
	}
bo:
	h5 = m.G1
	if h5 != 0 {
		goto bp
	}
	bZ = c - -64
bq:
	h6 = m.G1
	if base.B2i32(h6 == 0)|base.B2i32(x == 13) != 0 {
		goto br
	}
	e4 = bZ
bs:
	h9 = m.G1
	if h9 == 0 {
		goto bt
	}
	e8 = J
	e9 = e4
	fa = aA
	fb = aB
	fc = I
bu:
	fd = e8
	fe = e9
	c0 = fa
	F = W
	G = fb
	H = fc
bv:
	ie = m.G1
	if ie == 0 {
		goto bw
	}
	b3 = fd
	b4 = fe
bx:
	ih = m.G1
	if base.B2i32(ih == 0)|base.B2i32(x == 14) != 0 {
		goto by
	}
	ba = b3
bz:
	ik = m.G1
	if ik == 0 {
		goto bA
	}
	ff = b4
	fg = c0
bB:
	fh = ba
	z = ff
	fi = fg
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	il = m.G1
	if il == 0 {
		goto bD
	}
	b5 = fh
	bc = fi
bE:
	in = m.G1
	if base.B2i32(in == 0)|base.B2i32(x == 15) != 0 {
		goto bF
	}
	b6 = b5
bG:
	iq = m.G1
	if iq == 0 {
		goto bH
	}
	b7 = b6
	bd = bc
bI:
	is = m.G1
	if base.B2i32(is == 0)|base.B2i32(x == 16) != 0 {
		goto bJ
	}
	b8 = b7
bK:
	iv = m.G1
	if iv == 0 {
		goto bL
	}
	b9 = b8
	be = bd
bM:
	ix = m.G1
	if base.B2i32(ix == 0)|base.B2i32(x == 17) != 0 {
		goto bN
	}
	ca = b9
bO:
	iA = m.G1
	if iA == 0 {
		goto bP
	}
	fk = ca
bQ:
	c2 = fk
	cb = be
i:
	iB = m.G1
	if iB == 0 {
		goto bR
	}
	fl = c2
	fm = cb
bS:
	iC = m.G1
	if iC == 0 {
		goto bT
	}
	cc = fl
	cd = fm
bU:
	iE = m.G1
	if base.B2i32(iE == 0)|base.B2i32(x == 18) != 0 {
		goto bV
	}
	aC = cc
bW:
	iH = m.G1
	if iH == 0 {
		goto bX
	}
	fo = z
	fp = cd
bY:
	K = aC
	L = fo
	N = fp
	O = F
	P = G
	Q = H
b:
	iJ = m.G1
	if iJ == 0 {
		goto bZ
	}
b0:
	iK = m.G1
	if base.B2i32(iK == 0)|base.B2i32(x == 19) != 0 {
		goto b1
	}
b2:
	bg = K
	fq = L
	fr = N
	fs = i
	ft = O
	fu = P
	fv = Q
	fw = A
b3:
	iM = m.G1
	if iM == 0 {
		goto b4
	}
b5:
	an = bg
	ao = c
c:
	iN = m.G1
	if iN == 0 {
		goto b6
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB - 48
	fC = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(fC)))
	fD = *(*int32)(unsafe.Add(a, uint32(C)))
	fE = *(*int32)(unsafe.Add(a, uint32(C)+8))
	fF = *(*int32)(unsafe.Add(a, uint32(C)+12))
	fG = *(*int32)(unsafe.Add(a, uint32(C)+16))
	fH = *(*int32)(unsafe.Add(a, uint32(C)+20))
	fI = *(*int32)(unsafe.Add(a, uint32(C)+24))
	fJ = *(*int32)(unsafe.Add(a, uint32(C)+28))
	fK = *(*int32)(unsafe.Add(a, uint32(C)+32))
	fL = *(*int32)(unsafe.Add(a, uint32(C)+36))
	fM = *(*int32)(unsafe.Add(a, uint32(C)+40))
	fN = *(*int32)(unsafe.Add(a, uint32(C)+44))
	fO = *(*int32)(unsafe.Add(a, uint32(C)+4))
	y = fD
	c4 = fO
	cf = fE
	c5 = fF
	c6 = fG
	c7 = fH
	c8 = fI
	c9 = fJ
	da = fK
	aD = fL
	aE = fM
	db = fN
	goto l
a:
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = w
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS + 4
	iT = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(E))) = j
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(E)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(E)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(E)+44)) = v
	iU = m.G2
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = iW + 48
	m.StepsLeft = b
	return 0
m:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 4
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	aF = fV
	goto n
o:
	fX = m.G0
	X = fX - 112
	m.G0 = X
	cg = *(*int32)(unsafe.Add(a, uint32(y)))
	bh = *(*int32)(unsafe.Add(a, uint32(y)+276))
	ce = 0
	*(*int64)(unsafe.Add(a, uint32(X)+56)) = ce
	*(*int64)(unsafe.Add(a, uint32(X)+48)) = ce
	*(*int64)(unsafe.Add(a, uint32(X)+40)) = ce
	*(*int64)(unsafe.Add(a, uint32(X)+32)) = ce
	*(*int32)(unsafe.Add(a, uint32(X)+28)) = y
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+16))
	dc = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+28))
	if bi == 0 {
		goto b7
	}
	ci = ch + 12
	dd = -1
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = dd + 1
	df = *(*int32)(unsafe.Add(a, uint32(ci)))
	fY = base.B2i32(df != bi)
	if df != bi {
		ci = ci + 16
		dd = de
		goto b8
	}
	dg = fY
	dh = de
b9:
	fZ = *(*int32)(unsafe.Add(a, uint32(ch+dh<<4)))
	m.StepsLeft = b - 1
	cj = Fn1852(m, cg, dc, fZ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(y)+116)) = cj
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+8)))
	*(*uint8)(unsafe.Add(a, uint32(y)+25)) = uint8(f0)
	bj = base.B2i32(cj == 0)
	ck = dg
	Y = bh
	g = X
	Z = cj
	aa = bi
	aG = ch
	aH = dc
	aI = cg
	goto p
b7:
	dg = cf
	dh = -32768
	goto b9
q:
	if bj != 0 {
		co = bj
		bl = ck
		goto g
	}
	cl = 1
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+43)))
	di = base.B2i32(f2 == cl)
	if di == 0 {
		goto ca
	}
	dl = di
cb:
	bk = cl
	cm = dl
	goto r
ca:
	dj = int32(*(*int16)(unsafe.Add(a, uint32(Z)+34)))
	dk = base.B2i32(0 < dj)
	if 0 < dj {
		co = cl
		bl = dk
		goto g
	}
	dl = dk
	goto cb
s:
	m.StepsLeft = b - 1
	f4 = Fn2324(m, y, Z)
	a = m.M
	b = m.StepsLeft
	f5 = m.G1
	if f5 == 1 {
		j = y
		k = bk
		l = cm
		n = Y
		o = g
		p = Z
		q = aa
		r = aG
		s = aH
		t = aD
		u = aE
		v = aI
		w = 0
		goto a
	}
	cn = f4
	goto t
u:
	dn = f6
	goto v
w:
	f8 = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	aJ = f8
	goto x
y:
	do = 0
	if aJ == do {
		bo = bl
		bp = Z
		bq = aa
		ac = do
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = g + 28
	ga = *(*int32)(unsafe.Add(a, uint32(y)+248))
	gb = *(*int32)(unsafe.Add(a, uint32(aJ)+24))
	dp = ga + gb
	*(*int32)(unsafe.Add(a, uint32(y)+248)) = dp
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = dq
	*(*int32)(unsafe.Add(a, uint32(g)+76)) = dq
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = 1212
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = 1213
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = y
	gc = *(*int32)(unsafe.Add(a, uint32(y)))
	dr = *(*int32)(unsafe.Add(a, uint32(gc)+140))
	aK = dr
	ap = base.B2i32(dp <= dr)
	goto z
A:
	if ap != 0 {
		ab = aJ
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aK
	bm = g + 16
	goto B
C:
	m.StepsLeft = b - 1
	Fn1725(m, y, 16970054, bm)
	a = m.M
	b = m.StepsLeft
	ds = 1
	gf = m.G1
	if gf == ds {
		j = y
		k = bm
		l = aK
		n = Y
		o = g
		p = ap
		q = aa
		r = aG
		s = aH
		t = aD
		u = aE
		v = aI
		w = ds
		goto a
	}
	goto D
F:
	bn = aK
	goto G
H:
	m.StepsLeft = b - 1
	gj = Fn1844(m, bn, ab)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		j = y
		k = ab
		l = bn
		n = Y
		o = g
		p = ap
		q = aa
		r = aG
		s = aH
		t = aD
		u = aE
		v = aI
		w = 2
		goto a
	}
	dt = gj
	goto I
J:
	dw = dt
	dx = ap
	dy = aa
	dz = ab
	goto K
L:
	if ac != 0 {
		an = ac
		ao = g
		goto c
	}
	cq = *(*int32)(unsafe.Add(a, uint32(Y)+32))
	gt = base.B2i32(cq == 0)
	if cq == 0 {
		an = ac
		ao = g
		goto c
	}
	dA = gt
	dB = cq
	goto M
O:
	dE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aP = dE
	br = base.B2i32(dE == 0)
	goto P
Q:
	if br != 0 {
		cs = aP
		aR = br
		goto h
	}
	aQ = c + 28
	goto R
S:
	m.StepsLeft = b - 1
	Fn2334(m, e, aP, aQ)
	a = m.M
	b = m.StepsLeft
	gx = m.G1
	if gx == 1 {
		j = e
		k = aP
		l = aQ
		n = aM
		o = c
		p = aN
		q = aO
		r = aq
		s = d
		t = ad
		u = T
		v = f
		w = 3
		goto a
	}
	goto T
U:
	dF = *(*int32)(unsafe.Add(a, uint32(e)+40))
	gz = base.B2i32(dF == 0)
	if dF == 0 {
		cs = gz
		aR = aQ
		goto h
	}
	cr = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if cr != 0 {
		an = cr
		ao = c
		goto c
	}
	dG = cr
	goto V
W:
	gB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aS = gB
	goto X
Y:
	bg = 0
	fq = aR
	fr = aM
	fs = aN
	ft = aO
	fu = aq
	fv = ad
	fw = T
	goto b3
Z:
	m.StepsLeft = b - 1
	gE = Fn2442(m, f, aS, 0)
	a = m.M
	b = m.StepsLeft
	gF = m.G1
	if gF == 1 {
		j = e
		k = aS
		l = aR
		n = aM
		o = c
		p = aN
		q = aO
		r = aq
		s = d
		t = ad
		u = T
		v = f
		w = 4
		goto a
	}
	h = gE
	goto aa
ab:
	if h == 0 {
		goto cc
	}
	iX = *(*int64)(unsafe.Add(a, uint32(h)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(h)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = i2
	dH = h + 8
	gH = *(*int32)(unsafe.Add(a, uint32(h)))
	dI = 48
	bs = gH*dI - dI
	dJ = 0
	dK = base.B2i32(bs == dJ)
	if dK == dJ {
		goto cd
	}
	dM = dK
ce:
	ar = dH + bs
	i3 = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(ar)+40)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(ar)+32)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(ar)+24)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(ar)+16)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(ar))) = i8
	dN = *(*int32)(unsafe.Add(a, uint32(h)))
	bt = base.B2i32(dN <= 0)
	ct = bs
	cu = dM
	cv = dN
	goto ac
cc:
	an = 7
	ao = c
	goto c
cd:
	dL = h + 56
	base.MemoryCopy(m, dH, dL, bs)
	dM = dL
	goto ce
ad:
	if bt != 0 {
		d1 = bt
		aV = ct
		aW = cu
		as = cv
		af = aq
		goto at
	}
	dO = h + 48
	dP = 0
	goto ae
ag:
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(ae-26))))
	bv = gK & 8
	goto ah
ai:
	if bv != 0 {
		dV = bv
		aU = aT
		cx = cw
		goto aq
	}
	dR = *(*int32)(unsafe.Add(a, uint32(ae)))
	bw = dR
	bx = base.B2i32(dR == 0)
	goto aj
ak:
	dS = gM
	goto al
am:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(x == 5) != 0 {
		goto cf
	}
cg:
	gP = m.G1
	if gP != 0 {
		goto ch
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(h)))
	dT = gQ
ci:
	dU = dT
	goto an
cf:
	m.StepsLeft = b - 1
	Fn1664(m, f, bw)
	a = m.M
	b = m.StepsLeft
	gO = m.G1
	if gO == 1 {
		j = e
		k = ae
		l = bu
		n = bw
		o = c
		p = h
		q = aT
		r = bx
		s = d
		t = ad
		u = T
		v = f
		w = 5
		goto a
	}
	goto cg
ch:
	dT = aT
	goto ci
ao:
	*(*int32)(unsafe.Add(a, uint32(ae))) = 0
	goto ap
ar:
	dW = ae + 48
	by = bu + 1
	dX = base.B2i32(by < aU)
	if by < aU {
		ae = dW
		bu = by
		dQ = dX
		aT = aU
		cw = cx
		goto af
	}
	dY = dW
	dZ = by
	d0 = dX
	goto as
au:
	gU = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aX = gU
	goto av
aw:
	at = 0
	m.StepsLeft = b - 1
	gW = Fn2244(m, e, aX, h, at, at, at, at, at, at)
	a = m.M
	b = m.StepsLeft
	gX = m.G1
	if gX == 1 {
		j = e
		k = aX
		l = aV
		n = aW
		o = c
		p = h
		q = as
		r = af
		s = d
		t = ad
		u = T
		v = f
		w = 6
		goto a
	}
	D = gW
	goto ax
ay:
	if D == 0 {
		goto cj
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+20))
	gZ = base.B2i32(au == 0)
	if au == 0 {
		bE = gZ
		bF = aV
		bG = aW
		bH = as
		bI = af
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	g0 = base.B2i32(av <= 0)
	if av <= 0 {
		bE = g0
		bF = aV
		bG = av
		bH = as
		bI = af
		goto f
	}
	bz = av & 3
	d3 = 0
	if 4 <= uint32(av) {
		goto ck
	}
	cy = d3
	d8 = af
cl:
	bD = au + cy<<4 + 17
	d9 = bz
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hb = int32(*(*uint16)(unsafe.Add(a, uint32(bD))))
	ea = 1
	eb = hb&65532 | ea
	*(*uint16)(unsafe.Add(a, uint32(bD))) = uint16(eb)
	ec = bD + 16
	cz = d9 - ea
	if cz != 0 {
		bD = ec
		d9 = cz
		goto cm
	}
	bE = ec
	bF = cz
	bG = eb
	bH = cy
	bI = d8
f:
	cA = bE
	cB = bF
	bJ = bG
	aZ = bH
	aw = bI
	cC = au
	goto az
cj:
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d2
	ey = aX
	ax = 7
	ez = aW
	i = d2
	a3 = as
	a4 = af
	a5 = T
	goto aG
ck:
	bA = av & 2147483644
	ag = au + 65
	d4 = d3
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g1 = int32(*(*uint16)(unsafe.Add(a, uint32(ag))))
	bB = 65532
	bC = 1
	g2 = g1&bB | bC
	*(*uint16)(unsafe.Add(a, uint32(ag))) = uint16(g2)
	d5 = ag - 48
	g3 = int32(*(*uint16)(unsafe.Add(a, uint32(d5))))
	g4 = g3&bB | bC
	*(*uint16)(unsafe.Add(a, uint32(d5))) = uint16(g4)
	d6 = ag - 32
	g5 = int32(*(*uint16)(unsafe.Add(a, uint32(d6))))
	g6 = g5&bB | bC
	*(*uint16)(unsafe.Add(a, uint32(d6))) = uint16(g6)
	d7 = ag - 16
	g7 = int32(*(*uint16)(unsafe.Add(a, uint32(d7))))
	g8 = g7&bB | bC
	*(*uint16)(unsafe.Add(a, uint32(d7))) = uint16(g8)
	aY = d4 + 4
	g9 = base.B2i32(aY != bA)
	if aY != bA {
		ag = ag - -64
		d4 = aY
		goto cn
	}
	ha = base.B2i32(bz == 0)
	if bz == 0 {
		bE = ha
		bF = bz
		bG = g9
		bH = aY
		bI = bA
		goto f
	}
	cy = aY
	d8 = bA
	goto cl
aA:
	m.StepsLeft = b - 1
	Fn2334(m, e, D, 0)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == 1 {
		j = e
		k = cA
		l = cB
		n = bJ
		o = c
		p = h
		q = aZ
		r = aw
		s = d
		t = D
		u = cC
		v = f
		w = 7
		goto a
	}
	goto aB
aC:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if a0 == 0 {
		goto co
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 0 < a1 {
		goto cp
	}
	er = *(*int32)(unsafe.Add(a, uint32(e)+40))
	es = er
	et = base.B2i32(er != 0)
	eu = a1
	ev = aZ
	ew = aw
cq:
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = 0
	cI = es
	cJ = et
	cK = eu
	cL = ev
	cM = ew
j:
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = 0
	cN = cI
	cO = cJ
	cP = cK
	cQ = cL
	cR = cM
	cS = a0
	goto aD
co:
	ed = *(*int32)(unsafe.Add(a, uint32(e)+40))
	cI = ed
	cJ = base.B2i32(ed != 0)
	cK = bJ
	cL = aZ
	cM = aw
	goto j
cp:
	ee = a1 & 3
	ef = 0
	if 4 <= uint32(a1) {
		goto cr
	}
	cD = ef
	ek = aw
cs:
	bM = a0 + cD<<4 + 17
	el = ee
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ho = int32(*(*uint16)(unsafe.Add(a, uint32(bM))))
	em = ho & 65532
	*(*uint16)(unsafe.Add(a, uint32(bM))) = uint16(em)
	en = el - 1
	if en != 0 {
		bM = bM + 16
		el = en
		goto ct
	}
	cE = em
	cF = cD
	cG = ek
cu:
	hp = *(*int32)(unsafe.Add(a, uint32(e)+40))
	cH = 0
	eo = base.B2i32(hp != cH)
	ep = *(*int32)(unsafe.Add(a, uint32(d)+20))
	eq = base.B2i32(ep == cH)
	if ep == cH {
		cI = eq
		cJ = eo
		cK = cE
		cL = cF
		cM = cG
		goto j
	}
	es = eq
	et = eo
	eu = cE
	ev = cF
	ew = cG
	goto cq
cr:
	bK = a1 & 2147483644
	ah = a0 + 65
	eg = ef
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hf = int32(*(*uint16)(unsafe.Add(a, uint32(ah))))
	bL = 65532
	hg = hf & bL
	*(*uint16)(unsafe.Add(a, uint32(ah))) = uint16(hg)
	eh = ah - 48
	hh = int32(*(*uint16)(unsafe.Add(a, uint32(eh))))
	hi = hh & bL
	*(*uint16)(unsafe.Add(a, uint32(eh))) = uint16(hi)
	ei = ah - 32
	hj = int32(*(*uint16)(unsafe.Add(a, uint32(ei))))
	hk = hj & bL
	*(*uint16)(unsafe.Add(a, uint32(ei))) = uint16(hk)
	ej = ah - 16
	hl = int32(*(*uint16)(unsafe.Add(a, uint32(ej))))
	hm = hl & bL
	*(*uint16)(unsafe.Add(a, uint32(ej))) = uint16(hm)
	a2 = eg + 4
	hn = base.B2i32(a2 != bK)
	if a2 != bK {
		ah = ah - -64
		eg = a2
		goto cv
	}
	if ee == 0 {
		cE = hn
		cF = a2
		cG = bK
		goto cu
	}
	cD = a2
	ek = bK
	goto cs
aE:
	ex = 1
	m.StepsLeft = b - 1
	Fn2120(m, f, D, ex)
	a = m.M
	b = m.StepsLeft
	hr = m.G1
	if hr == ex {
		j = e
		k = cN
		l = cO
		n = cP
		o = c
		p = h
		q = cQ
		r = cR
		s = d
		t = D
		u = cS
		v = f
		w = 8
		goto a
	}
	goto aF
aH:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	eA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ay = eA
	bN = base.B2i32(eA == 0)
	goto aI
aJ:
	if bN != 0 {
		a6 = ay
		aj = ax
		ak = bN
		al = a3
		am = a4
		I = D
		A = a5
		goto d
	}
	eB = *(*int32)(unsafe.Add(a, uint32(ay)))
	eC = base.B2i32(eB <= 0)
	if eB <= 0 {
		a6 = ay
		aj = ax
		ak = eC
		al = a3
		am = a4
		I = D
		A = a5
		goto d
	}
	if ax != 0 {
		a6 = ay
		aj = ax
		ak = eC
		al = a3
		am = a4
		I = D
		A = a5
		goto d
	}
	eD = 40
	eE = 1
	goto aK
aM:
	eI = cT + U
	eJ = eI - 19
	eK = int32(*(*uint16)(unsafe.Add(a, uint32(eJ))))
	cV = eK
	bO = base.B2i32(eK&4 == 0)
	V = eI
	S = eJ
	goto aN
aO:
	if bO != 0 {
		bQ = cV
		goto aU
	}
	hw = *(*int32)(unsafe.Add(a, uint32(V+12)))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	bP = hx
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn2334(m, e, bP, 0)
	a = m.M
	b = m.StepsLeft
	hz = m.G1
	if hz == 1 {
		j = e
		k = bP
		l = bO
		n = U
		o = c
		p = i
		q = R
		r = V
		s = d
		t = S
		u = cU
		v = f
		w = 9
		goto a
	}
	goto aR
aS:
	hB = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	eL = hB
	goto aT
aV:
	cW = 0
	ai = bQ & 2048
	goto aW
aX:
	if ai != 0 {
		cX = bQ
		cY = cW
		goto a3
	}
	hE = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = hE - 1
	hF = *(*int32)(unsafe.Add(a, uint32(V+8)))
	bR = c + 28
	bS = hF
	goto aY
aZ:
	m.StepsLeft = b - 1
	hH = Fn2302(m, bR, bS)
	a = m.M
	b = m.StepsLeft
	hI = m.G1
	if hI == 1 {
		j = e
		k = bR
		l = bS
		n = U
		o = c
		p = i
		q = R
		r = V
		s = d
		t = S
		u = ai
		v = f
		w = 10
		goto a
	}
	eM = hH
	goto a0
a1:
	hK = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = hK + 1
	hL = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	eN = hL
	goto a2
a4:
	bT = cX
	goto a5
a6:
	if bT != 0 {
		eP = bT
		az = cY
		goto ba
	}
	hO = *(*int32)(unsafe.Add(a, uint32(V)))
	bU = c + 28
	bV = hO
	goto a7
a8:
	m.StepsLeft = b - 1
	hQ = Fn2301(m, bU, bV)
	a = m.M
	b = m.StepsLeft
	hR = m.G1
	if hR == 1 {
		j = e
		k = bU
		l = bV
		n = U
		o = c
		p = i
		q = R
		r = V
		s = d
		t = S
		u = ai
		v = f
		w = 11
		goto a
	}
	eO = hQ
	goto a9
bb:
	bW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eQ = *(*int32)(unsafe.Add(a, uint32(bW)))
	hT = base.B2i32(eQ <= R)
	if eQ <= R {
		a6 = bW
		aj = az
		ak = U
		al = R
		am = hT
		I = S
		A = ai
		goto d
	}
	eR = U + 48
	eS = R + 1
	eT = base.B2i32(az == 0)
	if az == 0 {
		cT = bW
		eF = az
		U = eR
		R = eS
		eG = eT
		eH = S
		cU = ai
		goto aL
	}
	eU = bW
	eV = eR
	eW = eS
	eX = eT
	goto bc
bd:
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+83)))
	if hV != 0 {
		goto cw
	}
	eY = aj
cx:
	bX = eY
	goto be
cw:
	eY = 7
	goto cx
bf:
	if bX != 0 {
		K = bX
		L = aj
		N = ak
		O = al
		P = am
		Q = I
		goto b
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	J = eZ
	bY = base.B2i32(eZ == 0)
	goto bg
bh:
	if bY != 0 {
		fd = J
		fe = bY
		c0 = ak
		F = al
		G = am
		H = I
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = c + 28
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	hY = *(*int32)(unsafe.Add(a, uint32(a7)+248))
	hZ = *(*int32)(unsafe.Add(a, uint32(J)+24))
	e0 = hY + hZ
	*(*int32)(unsafe.Add(a, uint32(a7)+248)) = e0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 1213
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = a7
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cZ & -134254609
	e1 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = e1
	if cZ&524288 != 0 {
		goto cy
	}
	e2 = 1212
cz:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = e2
	h0 = *(*int32)(unsafe.Add(a, uint32(a7)))
	e3 = *(*int32)(unsafe.Add(a, uint32(h0)+140))
	a8 = a7
	aA = base.B2i32(e0 <= e3)
	W = cZ
	aB = e3
	goto bi
cy:
	e2 = e1
	goto cz
bj:
	if aA != 0 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	goto bk
bl:
	m.StepsLeft = b - 1
	Fn1725(m, a8, 16970054, c)
	a = m.M
	b = m.StepsLeft
	h3 = m.G1
	if h3 == 1 {
		j = e
		k = J
		l = a8
		n = aA
		o = c
		p = i
		q = W
		r = aB
		s = d
		t = I
		u = A
		v = f
		w = 12
		goto a
	}
	goto bm
bn:
	K = 1
	L = a8
	N = aA
	O = W
	P = aB
	Q = I
	goto b
bp:
	bZ = a8
	goto bq
br:
	m.StepsLeft = b - 1
	h7 = Fn1844(m, bZ, J)
	a = m.M
	b = m.StepsLeft
	h8 = m.G1
	if h8 == 1 {
		j = e
		k = J
		l = bZ
		n = aA
		o = c
		p = i
		q = W
		r = aB
		s = d
		t = I
		u = A
		v = f
		w = 13
		goto a
	}
	e4 = h7
	goto bs
bt:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	ia = *(*int32)(unsafe.Add(a, uint32(b0)+248))
	ib = *(*int32)(unsafe.Add(a, uint32(J)+24))
	*(*int32)(unsafe.Add(a, uint32(b0)+248)) = ia - ib
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	b1 = a9 & 32784
	ic = *(*int32)(unsafe.Add(a, uint32(J)+4))
	b2 = b1 | ic
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = b2
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a9 | W&134254608
	id = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if 0 < id {
		goto cA
	}
	e5 = 1
	e6 = *(*int32)(unsafe.Add(a, uint32(b0)+40))
	e7 = base.B2i32(0 < e6)
	if 0 < e6 {
		K = e5
		L = e7
		N = a9
		O = W
		P = b2
		Q = b1
		goto b
	}
	e8 = e5
	e9 = e7
	fa = a9
	fb = b2
	fc = b1
	goto bu
cA:
	K = 1
	L = b0
	N = a9
	O = W
	P = b2
	Q = b1
	goto b
bw:
	ig = *(*int32)(unsafe.Add(a, uint32(d)+20))
	b3 = c + 28
	b4 = ig
	goto bx
by:
	m.StepsLeft = b - 1
	ii = Fn2301(m, b3, b4)
	a = m.M
	b = m.StepsLeft
	ij = m.G1
	if ij == 1 {
		j = e
		k = b3
		l = b4
		n = c0
		o = c
		p = i
		q = F
		r = G
		s = d
		t = H
		u = A
		v = f
		w = 14
		goto a
	}
	ba = ii
	goto bz
bA:
	bb = *(*int32)(unsafe.Add(a, uint32(d)+28))
	c1 = base.B2i32(bb == 0)
	if bb == 0 {
		K = ba
		L = bb
		N = c1
		O = F
		P = G
		Q = H
		goto b
	}
	if ba != 0 {
		K = ba
		L = bb
		N = c1
		O = F
		P = G
		Q = H
		goto b
	}
	ff = bb
	fg = c1
	goto bB
bD:
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 512
	im = *(*int32)(unsafe.Add(a, uint32(z)))
	b5 = c + 28
	bc = im
	goto bE
bF:
	m.StepsLeft = b - 1
	io = Fn2301(m, b5, bc)
	a = m.M
	b = m.StepsLeft
	ip = m.G1
	if ip == 1 {
		j = e
		k = b5
		l = z
		n = bc
		o = c
		p = i
		q = F
		r = G
		s = d
		t = H
		u = A
		v = f
		w = 15
		goto a
	}
	b6 = io
	goto bG
bH:
	if b6 != 0 {
		c2 = b6
		cb = bc
		goto i
	}
	ir = *(*int32)(unsafe.Add(a, uint32(z)+8))
	b7 = c + 28
	bd = ir
	goto bI
bJ:
	m.StepsLeft = b - 1
	it = Fn2301(m, b7, bd)
	a = m.M
	b = m.StepsLeft
	iu = m.G1
	if iu == 1 {
		j = e
		k = b7
		l = z
		n = bd
		o = c
		p = i
		q = F
		r = G
		s = d
		t = H
		u = A
		v = f
		w = 16
		goto a
	}
	b8 = it
	goto bK
bL:
	if b8 != 0 {
		c2 = b8
		cb = bd
		goto i
	}
	iw = *(*int32)(unsafe.Add(a, uint32(z)+12))
	b9 = c + 28
	be = iw
	goto bM
bN:
	m.StepsLeft = b - 1
	iy = Fn2302(m, b9, be)
	a = m.M
	b = m.StepsLeft
	iz = m.G1
	if iz == 1 {
		j = e
		k = b9
		l = z
		n = be
		o = c
		p = i
		q = F
		r = G
		s = d
		t = H
		u = A
		v = f
		w = 17
		goto a
	}
	ca = iy
	goto bO
bP:
	fj = base.B2i32(ca == 0)
	if ca == 0 {
		fl = fj
		fm = be
		goto bS
	}
	fk = fj
	goto bQ
bR:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	K = 1
	L = z
	N = cb
	O = F
	P = G
	Q = H
	goto b
bT:
	iD = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cc = c + 28
	cd = iD
	goto bU
bV:
	m.StepsLeft = b - 1
	iF = Fn2302(m, cc, cd)
	a = m.M
	b = m.StepsLeft
	iG = m.G1
	if iG == 1 {
		j = e
		k = cc
		l = z
		n = cd
		o = c
		p = i
		q = F
		r = G
		s = d
		t = H
		u = A
		v = f
		w = 18
		goto a
	}
	aC = iF
	goto bW
bX:
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = c3
	bf = *(*int32)(unsafe.Add(a, uint32(z)+16))
	iI = base.B2i32(bf == c3)
	if bf == c3 {
		K = aC
		L = bf
		N = iI
		O = F
		P = G
		Q = H
		goto b
	}
	fn = base.B2i32(aC == 0)
	if aC == 0 {
		fh = aC
		z = bf
		fi = fn
		goto bC
	}
	fo = bf
	fp = fn
	goto bY
bZ:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	goto b0
b1:
	m.StepsLeft = b - 1
	Fn2119(m, f, i)
	a = m.M
	b = m.StepsLeft
	iL = m.G1
	if iL == 1 {
		j = e
		k = K
		l = L
		n = N
		o = c
		p = i
		q = O
		r = P
		s = d
		t = Q
		u = A
		v = f
		w = 19
		goto a
	}
	goto b2
b4:
	if bg != 0 {
		an = bg
		ao = c
		goto c
	}
	fx = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if fx != 0 {
		dC = bg
		dD = fq
		aM = fr
		aN = fs
		aO = ft
		aq = fu
		d = fx
		ad = fv
		T = fw
		goto N
	}
	goto b5
b6:
	m.G0 = ao + 112
	m.StepsLeft = b
	return an
}
func Fn2740(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var j, jl, jm, jn, jo, jp, h, jq, jr, js, jt, ju, jv, jw, jx, jy int32
	var jz, jA, jB, jC, jD, jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN, jO int32
	var jP, b, c, w, p, de, fg, fh, fi, ck, fj, fk, fl, bm, bn, cl int32
	var bo, bp, cm, cn, bq, br, bs, bt, bu, bv, bw, jQ, jR, jS, jT, jU int32
	var jV, jW, G, jX, jY, bx, co, fm, fn, fo, a2, cp, by, g, bz, cq int32
	var jZ, H, fp, bA, fq, df, j0, av, bB, fr, fs, j1, ft, fu, dg, j2 int32
	var j3, j4, fv, fw, fx, aw, j5, fy, j6, fz, j7, fA, j8, j9, ka, kb int32
	var dh, di, bC, kc, dj, kd, dk, dl, fB, a3, ke, kf, bD, bE, kg, bF int32
	var bG, bH, bI, S, dm, C, a4, fC, cr, dn, do, kh, a5, bJ, fD, fE int32
	var ki, fF, fG, dp, kj, kk, kl, fH, fI, fJ, ax, km, fK, kn, fL, ko int32
	var fM, kp, kq, kr, ks, dq, dr, bK, kt, ds, ku, dt, du, fN, a6, kv int32
	var kw, bL, bM, cs, fO, fP, fQ, bN, a7, bO, bP, bQ, bR, bS, ct, dv int32
	var dw, bT, dx, dy, dz, dA, kx, fR, ky, kz, f, l, a8, fS, fT, cu int32
	var dB, cv, kA, fU, fV, bU, cw, a9, kB, ay, bV, bW, fW, kC, dC, bX int32
	var kD, fX, fY, dD, fZ, f0, ba, bY, f1, f2, kE, f3, f4, dE, kF, kG int32
	var kH, f5, f6, f7, az, kI, f8, kJ, f9, kK, ga, kL, kM, kN, kO, dF int32
	var dG, bZ, kP, dH, kQ, dI, dJ, gb, bb, kR, gc, gd, dK, cx, cy, cz int32
	var cA, cB, cC, cD, dL, dM, dN, dO, kS, ge, gf, kT, kU, kV, dP, kW int32
	var gg, gh, gi, gj, gk, gl, gm, gn, gp, kX, cE, gq, gr, dQ, gs, kY int32
	var dR, cF, gt, kZ, bc, b0, gu, gv, k0, gw, gx, dS, k1, k2, k3, gy int32
	var gz, gA, aA, k4, gB, k5, gC, k6, gD, k7, k8, k9, la, dT, dU, b1 int32
	var lb, dV, lc, dW, dX, gE, aB, ld, cG, cH, aC, dY, gF, cI, gG, gH int32
	var le, b2, cJ, gI, lf, dZ, lg, aD, b3, gJ, gK, lh, gL, gM, d0, li int32
	var lj, lk, gN, gO, gP, aE, ll, gQ, lm, gR, ln, gS, lo, lp, lq, lr int32
	var d1, d2, b4, ls, d3, lt, d4, d5, gT, aF, lu, d6, d7, d8, d9, ea int32
	var eb, gU, cK, ec, ed, ee, cL, ef, cM, eg, eh, ei, x, lv, gV, I int32
	var J, K, T, gW, gX, gY, gZ, g0, g1, g2, ej, g3, g4, ek, g5, g6 int32
	var n, g7, g8, g9, lw, b5, el, ha, U, em, hb, lx, en, eo, ly, hc int32
	var bd, b6, hd, he, lz, hf, hg, ep, lA, lB, lC, hh, hi, hj, aG, lD int32
	var hk, lE, hl, lF, hm, lG, lH, lI, lJ, eq, er, b7, lK, es, lL, et int32
	var eu, hn, aH, lM, ev, ew, ho, q, ex, cN, hp, lN, cO, ey, lO, hq int32
	var be, b8, hr, hs, lP, ht, hu, ez, lQ, lR, lS, hv, hw, hx, aI, lT int32
	var hy, lU, hz, lV, hA, lW, lX, lY, lZ, eA, eB, b9, l5, eC, l6, eD int32
	var eE, hB, aJ, l7, hC, hD, eF, hE, hF, hG, hH, cP, y, eG, eH, cQ int32
	var cR, cS, D, z, s, L, E, F, v, A, l8, hI, hJ, ca, k, aK int32
	var eI, eJ, V, eK, hK, l9, eL, eM, hL, bf, cb, hM, hN, ma, hO, hP int32
	var eN, mb, mc, md, hQ, hR, hS, aL, me, hT, mf, hU, mg, hV, mh, mi int32
	var mj, mk, eO, eP, cc, ml, eQ, mm, eR, eS, hW, aM, mn, cT, bg, hX int32
	var o, hY, eT, hZ, h0, mo, eU, eV, h1, bh, cd, h2, h3, mp, h4, h5 int32
	var eW, mq, mr, ms, h6, h7, h8, aN, mt, h9, mu, ia, mv, ib, mw, mx int32
	var my, mz, eX, eY, ce, mA, eZ, mB, e0, e1, ic, aO, mC, cU, cV, cW int32
	var id, ie, e2, e3, ig, mD, mE, ih, e4, ii, ij, mF, cX, ik, il, e5 int32
	var bi, bj, aP, aQ, aR, aS, aT, mG, cf, mH, im, mI, mJ, mK, cg, mL int32
	var e6, in, cY, mM, mN, mO, ch, mP, mQ, cZ, t, N, c0, W, O, B int32
	var P, Q, mR, r, c1, mS, c2, mT, io, mU, mV, mW, mX, mY, ip, e7 int32
	var mZ, iq, m0, ir, is, m1, c3, m2, it, m3, m4, m5, m6, m7, iu, iv int32
	var iw, m8, c4, m9, ix, c5, e8, c6, e9, na, nb, nc, c7, nd, ne, bk int32
	var aU, aV, aW, aX, aY, aZ, a0, a1, nf, iy, iz, iA, iB, c8, iC, iD int32
	var iE, iF, iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT int32
	var ng, nh, ni, bl, nj, nk, nl, nm, nn, c9, no, np, nq, nr, u, R int32
	var iU, iV, ns, nt, nu, nv, nw, nx, ny, iW, nz, nA, da, nB, ci, iX int32
	var iY, fa, iZ, nC, fb, nD, nE, nF, cj, nG, fc, fd, nH, i0, nI, nJ int32
	var i1, nK, nL, nM, nN, nO, nP, nQ, nR, db, nS, nT, nU, nV, fe, nW int32
	var nX, i2, i3, d, nY, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int32
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, nZ, n0, n1 int32
	var n2, n3, n4, i, n5, n6, n7 int32
	var i4, i5, i6, ff, dc, i7, i8, i9, dd, ja, jb, jc, jd, je, jf, jg int64
	var jh, ji, jj, jk int64
	_ = nE
	j = 0
	jl = m.G1
	if jl == 2 {
		goto ai
	}
	b = l0
	c = l1
	w = l2
	p = l3
	de = l4
	fg = j
	fh = j
	fi = j
	ck = j
	fj = j
	fk = j
	fl = j
	bm = j
	bn = j
	cl = j
	bo = j
	bp = j
	cm = j
	cn = j
	bq = j
	br = j
	bs = j
	bt = j
	bu = j
	bv = j
	bw = j
aj:
	jQ = m.G1
	if jQ == 2 {
		goto ak
	}
	G = j
al:
	jX = m.G1
	if jX == 0 {
		goto am
	}
	a2 = fg
	cp = fh
	by = fi
	g = fj
	bz = fk
	cq = fl
an:
	jZ = m.G1
	if jZ == 0 {
		goto ao
	}
	ct = w
	dv = p
	dw = de
	bT = a2
	dx = by
	dy = ck
	dz = bz
	dA = cq
ap:
	kx = m.G1
	fR = 0
	if base.B2i32(kx == fR)|base.B2i32(G == fR) != 0 {
		goto aq
	}
ar:
	kz = m.G1
	if kz == 0 {
		fe = bT
		goto C
	}
	f = ct
	l = dv
	a8 = dw
	fS = bT
	fT = dx
	cu = dy
	dB = dz
	cv = dA
as:
	kA = m.G1
	if kA == 0 {
		goto at
	}
	bU = fS
	cw = cp
	a9 = fT
au:
	kB = m.G1
	if kB == 0 {
		goto av
	}
	cC = bU
	cD = cw
	dL = a9
	dM = cu
	dN = dB
	dO = cv
aw:
	kS = m.G1
	if base.B2i32(kS == 0)|base.B2i32(G == 1) != 0 {
		goto ax
	}
ay:
	kU = m.G1
	if kU == 0 {
		goto az
	}
	gh = cC
	gi = cD
aA:
	gj = gh
	gk = gi
	gl = dL
	gm = dM
	gn = dN
	gp = dO
aB:
	kX = m.G1
	if kX == 0 {
		goto aC
	}
	cK = l
	ec = gj
	ed = gk
	ee = gl
	cL = gm
	ef = gn
	cM = gp
	eg = bm
	eh = cl
	ei = cm
	x = cn
aD:
	lv = m.G1
	if lv == 0 {
		goto aE
	}
	I = bq
	J = bu
	K = bv
	T = bw
aF:
	gW = cK
	gX = a8
	gY = ec
	gZ = ed
	g0 = ee
	g1 = cL
	g2 = ef
	ej = cM
	g3 = eg
	g4 = bn
	ek = eh
	g5 = bo
	g6 = bp
	n = ei
	g7 = br
	g8 = bs
	g9 = bt
aG:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	lw = m.G1
	if lw == 0 {
		goto aH
	}
	cP = gW
	y = gX
	eG = gY
	eH = gZ
	cQ = g0
	cR = g1
	cS = g2
	D = g3
	z = g4
	s = g5
	L = g6
	E = n
	F = g7
	v = g8
	A = g9
aI:
	l8 = m.G1
	if l8 == 0 {
		goto aJ
	}
	e5 = cP
	bi = eG
	bj = eH
	aP = cQ
	aQ = cR
	aR = cS
	aS = ej
	aT = ek
aK:
	mG = m.G1
	if mG == 0 {
		goto aL
	}
	cf = e5
aM:
	mH = m.G1
	if base.B2i32(mH == 0)|base.B2i32(G == 2) != 0 {
		goto aN
	}
aO:
	mJ = m.G1
	if mJ == 0 {
		goto aP
	}
	cg = cf
aQ:
	mL = m.G1
	if mL == 0 {
		goto aR
	}
	cY = y
aS:
	mM = m.G1
	if base.B2i32(mM == 0)|base.B2i32(G == 3) != 0 {
		goto aT
	}
	ch = bi
aU:
	mP = m.G1
	if mP == 0 {
		goto aV
	}
	cZ = cg
	t = cY
	N = ch
	c0 = bj
	W = aP
	O = aQ
	B = aR
	P = aS
	Q = aT
D:
	mR = m.G1
	if mR == 0 {
		goto aW
	}
	r = cZ
	c1 = c0
aX:
	mS = m.G1
	if mS == 0 {
		goto aY
	}
	c2 = c1
aZ:
	mT = m.G1
	if base.B2i32(mT == 0)|base.B2i32(G == 4) != 0 {
		goto a0
	}
a1:
	mV = m.G1
	if mV == 0 {
		goto a2
	}
	is = c2
a3:
	m1 = m.G1
	if m1 != 0 {
		goto a4
	}
	c3 = r + 1
a5:
	m2 = m.G1
	if base.B2i32(m2 == 0)|base.B2i32(G == 5) != 0 {
		goto a6
	}
a7:
	m4 = m.G1
	if m4 == 0 {
		goto a8
	}
	c5 = r
	e8 = t
	c6 = c3
	e9 = W
a9:
	na = m.G1
	if base.B2i32(na == 0)|base.B2i32(G == 6) != 0 {
		goto ba
	}
	c7 = N
bb:
	nd = m.G1
	if nd == 0 {
		goto bc
	}
bd:
	bk = c5
	aU = e8
	aV = c7
	aW = c6
	aX = e9
	aY = O
	aZ = B
	a0 = P
	a1 = Q
c:
	nf = m.G1
	if nf == 0 {
		goto be
	}
	iz = bk
bf:
	iA = iz
	iB = aU
	c8 = aV
	iC = aW
	iD = aX
	iE = aY
	iF = aZ
	iG = a0
	iH = D
	iI = z
	iJ = a1
	iK = s
	iL = L
	iM = E
	iN = I
	iO = F
	iP = v
	iQ = A
	iR = J
	iS = K
	iT = T
bg:
	ng = m.G1
	if ng == 0 {
		goto bh
	}
bi:
	ni = m.G1
	if base.B2i32(ni == 0)|base.B2i32(G == 7) != 0 {
		goto bj
	}
bk:
	fe = c8
C:
	nW = m.G1
	if nW == 0 {
		goto bl
	}
	i3 = fe
bm:
	d = i3
a:
	nY = m.G1
	if nY == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo - 104
	jp = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(jp)))
	jq = *(*int32)(unsafe.Add(a, uint32(h)))
	jr = *(*int32)(unsafe.Add(a, uint32(h)+8))
	js = *(*int32)(unsafe.Add(a, uint32(h)+12))
	jt = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ju = *(*int32)(unsafe.Add(a, uint32(h)+20))
	jv = *(*int32)(unsafe.Add(a, uint32(h)+24))
	jw = *(*int32)(unsafe.Add(a, uint32(h)+28))
	jx = *(*int32)(unsafe.Add(a, uint32(h)+32))
	jy = *(*int32)(unsafe.Add(a, uint32(h)+36))
	jz = *(*int32)(unsafe.Add(a, uint32(h)+40))
	jA = *(*int32)(unsafe.Add(a, uint32(h)+44))
	jB = *(*int32)(unsafe.Add(a, uint32(h)+48))
	jC = *(*int32)(unsafe.Add(a, uint32(h)+52))
	jD = *(*int32)(unsafe.Add(a, uint32(h)+56))
	jE = *(*int32)(unsafe.Add(a, uint32(h)+60))
	jF = *(*int32)(unsafe.Add(a, uint32(h)+64))
	jG = *(*int32)(unsafe.Add(a, uint32(h)+68))
	jH = *(*int32)(unsafe.Add(a, uint32(h)+72))
	jI = *(*int32)(unsafe.Add(a, uint32(h)+76))
	jJ = *(*int32)(unsafe.Add(a, uint32(h)+80))
	jK = *(*int32)(unsafe.Add(a, uint32(h)+84))
	jL = *(*int32)(unsafe.Add(a, uint32(h)+88))
	jM = *(*int32)(unsafe.Add(a, uint32(h)+92))
	jN = *(*int32)(unsafe.Add(a, uint32(h)+96))
	jO = *(*int32)(unsafe.Add(a, uint32(h)+100))
	jP = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b = jq
	c = jP
	w = jr
	p = js
	de = jt
	fg = ju
	fh = jv
	fi = jw
	ck = jx
	fj = jy
	fk = jz
	fl = jA
	bm = jB
	bn = jC
	cl = jD
	bo = jE
	bp = jF
	cm = jG
	cn = jH
	bq = jI
	br = jJ
	bs = jK
	bt = jL
	bu = jM
	bv = jN
	bw = jO
	goto aj
b:
	nZ = m.G2
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	*(*int32)(unsafe.Add(a, uint32(n0))) = au
	n1 = m.G2
	n2 = m.G2
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	*(*int32)(unsafe.Add(a, uint32(n1))) = n3 + 4
	n4 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(n4)))
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = ab
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = ac
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = ad
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = ae
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = af
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = ag
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = ah
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = ai
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = aj
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = ak
	*(*int32)(unsafe.Add(a, uint32(i)+68)) = al
	*(*int32)(unsafe.Add(a, uint32(i)+72)) = am
	*(*int32)(unsafe.Add(a, uint32(i)+76)) = an
	*(*int32)(unsafe.Add(a, uint32(i)+80)) = ao
	*(*int32)(unsafe.Add(a, uint32(i)+84)) = ap
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = aq
	*(*int32)(unsafe.Add(a, uint32(i)+92)) = ar
	*(*int32)(unsafe.Add(a, uint32(i)+96)) = as
	*(*int32)(unsafe.Add(a, uint32(i)+100)) = at
	n5 = m.G2
	n6 = m.G2
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	*(*int32)(unsafe.Add(a, uint32(n5))) = n7 + 104
	m.StepsLeft = e
	return 0
ak:
	jR = m.G2
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = jT - 4
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	G = jW
	goto al
am:
	jY = m.G0
	bx = jY - 32
	m.G0 = bx
	co = 0
	*(*int32)(unsafe.Add(a, uint32(bx)+28)) = co
	*(*int32)(unsafe.Add(a, uint32(bx)+24)) = co
	*(*int32)(unsafe.Add(a, uint32(bx)+20)) = co
	fm = *(*int32)(unsafe.Add(a, uint32(w)))
	fn = fm + p
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(fn))))
	a2 = co
	cp = fn
	by = fo
	g = bx
	bz = fm
	cq = base.B2i32(fo&15 == 12)
	goto an
ao:
	if cq != 0 {
		f = w
		l = p
		a8 = de
		fS = a2
		fT = by
		cu = ck
		dB = bz
		cv = cq
		goto as
	}
	H = *(*int32)(unsafe.Add(a, uint32(w)+4))
	fp = base.B2i32(uint32(p) < uint32(H))
	if fp == 0 {
		goto bo
	}
	bA = int32(uint32(by) >> 4)
	fq = 1
	if 192 <= uint32(by) {
		goto bp
	}
	bD = bA
	bE = fq
bq:
	i5 = base.I64_extend_i32_u(bE) + (base.I64_extend_i32_u(p) + base.I64_extend_i32_u(bD)&255)
	if uint64(base.I64_extend_i32_u(H)) < uint64(i5) {
		goto br
	}
bs:
	bF = bE
	bG = H
	bH = bD & 255
	bI = bD
	S = bE
m:
	dm = 0
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(C) <= uint32(c) {
		goto bt
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)))
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(a4+c))))
	cr = int32(uint32(fC) >> 4)
	dn = 1
	if 192 <= uint32(fC) {
		goto bu
	}
	bL = cr
	bM = dn
bv:
	ff = base.I64_extend_i32_u(bM) + (base.I64_extend_i32_u(c) + base.I64_extend_i32_u(bL)&255)
	if uint64(base.I64_extend_i32_u(C)) < uint64(ff) {
		goto bw
	}
	fP = C
	fQ = S
bx:
	bN = bM
	a7 = bL & 255
	bO = bL
	bP = fP
	bQ = a4
	bR = bM
	bS = fQ
n:
	ct = bN + a7
	dv = a7
	dw = bO
	bT = bF + bH
	dx = bP
	dy = bQ
	dz = bR
	dA = bS
	goto ap
bo:
	bF = 0
	bG = H
	bH = a2
	bI = ck
	S = fp
	goto m
bp:
	if bA == 12 {
		goto by
	}
	av = g + 28
	bB = *(*int32)(unsafe.Add(a, uint32(w)+4))
	switch bA - 13 {
	case 0:
		goto bz
	case 1:
		goto bA
	default:
	}
	fv = p + 8
	if uint32(bB) <= uint32(fv) {
		goto bB
	}
	fx = *(*int32)(unsafe.Add(a, uint32(w)))
	aw = fx + p
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(aw+1))))
	if j5 != 0 {
		goto bC
	}
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(aw+2))))
	if j6 != 0 {
		goto bD
	}
	j7 = int32(*(*uint8)(unsafe.Add(a, uint32(aw+3))))
	if j7 != 0 {
		goto bE
	}
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(aw+4))))
	if j8 != 0 {
		dk = 0
		dl = 0
		goto E
	}
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(aw+6))))
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(aw+5))))
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(aw+7))))
	dh = j9<<16 | ka<<24 | kb<<8
	di = fv + fx
	bC = 9
F:
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(di))))
	dj = dh | kc
	i4 = base.I64_extend_i32_u(bC) + (base.I64_extend_i32_u(dj) + base.I64_extend_i32_u(p))
	if uint64(i4) <= uint64(base.I64_extend_i32_u(bB)) {
		dk = bC
		dl = dj
		goto E
	}
	kd = *(*int32)(unsafe.Add(a, uint32(w)+40))
	if uint64(base.I64_extend_i32_u(bB-kd)) < uint64(i4) {
		goto p
	}
	dk = bC
	dl = dj
E:
	*(*int32)(unsafe.Add(a, uint32(av))) = dl
	a3 = dk
d:
	ke = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bF = a3
	bG = av
	bH = ke
	bI = bA
	S = fq
	goto m
bF:
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(df+bz))))
	bD = kf
	bE = 2
	goto bq
by:
	df = p + 1
	j0 = base.B2i32(uint32(df) < uint32(H))
	if uint32(df) < uint32(H) {
		goto bF
	}
	bF = 0
	bG = H
	bH = a2
	bI = bA
	S = j0
	goto m
p:
	fB = 0
	*(*int32)(unsafe.Add(a, uint32(av))) = fB
	a3 = fB
	goto d
bA:
	ft = p + 4
	if uint32(bB) <= uint32(ft) {
		goto p
	}
	fu = *(*int32)(unsafe.Add(a, uint32(w)))
	dg = fu + p
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(dg+2))))
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(dg+1))))
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(dg+3))))
	dh = j2<<16 | j3<<24 | j4<<8
	di = ft + fu
	bC = 5
	goto F
bz:
	fr = p + 2
	if uint32(bB) <= uint32(fr) {
		goto p
	}
	fs = *(*int32)(unsafe.Add(a, uint32(w)))
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(p+fs+1))))
	dh = j1 << 8
	di = fs + fr
	bC = 3
	goto F
bB:
	fw = 0
	*(*int32)(unsafe.Add(a, uint32(av))) = fw
	a3 = fw
	goto d
bC:
	fy = 0
	*(*int32)(unsafe.Add(a, uint32(av))) = fy
	a3 = fy
	goto d
bD:
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(av))) = fz
	a3 = fz
	goto d
bE:
	fA = 0
	*(*int32)(unsafe.Add(a, uint32(av))) = fA
	a3 = fA
	goto d
br:
	kg = *(*int32)(unsafe.Add(a, uint32(w)+40))
	if uint64(base.I64_extend_i32_u(H-kg)) < uint64(i5) {
		bF = 0
		bG = H
		bH = a2
		bI = bD
		S = bE
		goto m
	}
	goto bs
bt:
	bN = 0
	a7 = dm
	bO = bG
	bP = C
	bQ = bI
	bR = bz
	bS = S
	goto n
bu:
	if cr == 12 {
		goto bG
	}
	a5 = g + 28
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch cr - 13 {
	case 0:
		goto bH
	case 1:
		goto bI
	default:
	}
	fH = c + 8
	if uint32(bJ) <= uint32(fH) {
		goto bJ
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(b)))
	ax = fJ + c
	km = int32(*(*uint8)(unsafe.Add(a, uint32(ax+1))))
	if km != 0 {
		goto bK
	}
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(ax+2))))
	if kn != 0 {
		goto bL
	}
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(ax+3))))
	if ko != 0 {
		goto bM
	}
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(ax+4))))
	if kp != 0 {
		dt = 0
		du = 0
		goto G
	}
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(ax+6))))
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(ax+5))))
	ks = int32(*(*uint8)(unsafe.Add(a, uint32(ax+7))))
	dq = kq<<16 | kr<<24 | ks<<8
	dr = fH + fJ
	bK = 9
H:
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(dr))))
	ds = dq | kt
	i6 = base.I64_extend_i32_u(bK) + (base.I64_extend_i32_u(ds) + base.I64_extend_i32_u(c))
	if uint64(i6) <= uint64(base.I64_extend_i32_u(bJ)) {
		dt = bK
		du = ds
		goto G
	}
	ku = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if uint64(base.I64_extend_i32_u(bJ-ku)) < uint64(i6) {
		goto q
	}
	dt = bK
	du = ds
G:
	*(*int32)(unsafe.Add(a, uint32(a5))) = du
	a6 = dt
e:
	kv = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bN = a6
	a7 = kv
	bO = cr
	bP = C
	bQ = a4
	bR = dn
	bS = S
	goto n
bN:
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(do+a4))))
	bL = kw
	bM = 2
	goto bv
bG:
	do = c + 1
	kh = base.B2i32(uint32(do) < uint32(C))
	if uint32(do) < uint32(C) {
		goto bN
	}
	bN = 0
	a7 = dm
	bO = kh
	bP = C
	bQ = a4
	bR = dn
	bS = S
	goto n
q:
	fN = 0
	*(*int32)(unsafe.Add(a, uint32(a5))) = fN
	a6 = fN
	goto e
bI:
	fF = c + 4
	if uint32(bJ) <= uint32(fF) {
		goto q
	}
	fG = *(*int32)(unsafe.Add(a, uint32(b)))
	dp = fG + c
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(dp+2))))
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(dp+1))))
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(dp+3))))
	dq = kj<<16 | kk<<24 | kl<<8
	dr = fF + fG
	bK = 5
	goto H
bH:
	fD = c + 2
	if uint32(bJ) <= uint32(fD) {
		goto q
	}
	fE = *(*int32)(unsafe.Add(a, uint32(b)))
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(c+fE+1))))
	dq = ki << 8
	dr = fE + fD
	bK = 3
	goto H
bJ:
	fI = 0
	*(*int32)(unsafe.Add(a, uint32(a5))) = fI
	a6 = fI
	goto e
bK:
	fK = 0
	*(*int32)(unsafe.Add(a, uint32(a5))) = fK
	a6 = fK
	goto e
bL:
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(a5))) = fL
	a6 = fL
	goto e
bM:
	fM = 0
	*(*int32)(unsafe.Add(a, uint32(a5))) = fM
	a6 = fM
	goto e
bw:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+40))
	fO = base.B2i32(uint64(base.I64_extend_i32_u(C-cs)) < uint64(ff))
	if uint64(base.I64_extend_i32_u(C-cs)) < uint64(ff) {
		bN = 0
		a7 = dm
		bO = bL
		bP = fO
		bQ = a4
		bR = bM
		bS = cs
		goto n
	}
	fP = fO
	fQ = cs
	goto bx
aq:
	m.StepsLeft = e - 1
	Fn2198(m, b, c, ct, cp, bT)
	a = m.M
	e = m.StepsLeft
	ky = m.G1
	if ky == 1 {
		X = ct
		Y = dv
		Z = dw
		aa = bT
		ab = cp
		ac = dx
		ad = dy
		ae = dz
		af = dA
		ag = bm
		ah = bn
		ai = cl
		aj = bo
		ak = bp
		al = cm
		am = cn
		an = bq
		ao = br
		ap = bs
		aq = bt
		ar = bu
		as = bv
		at = bw
		au = 0
		goto b
	}
	goto ar
at:
	fU = *(*int32)(unsafe.Add(a, uint32(b)))
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(fU+c))))
	bU = fV
	cw = base.B2i32(fV&15 == 12)
	a9 = fU
	goto au
av:
	if cw != 0 {
		gj = bU
		gk = cw
		gl = a9
		gm = cu
		gn = dB
		gp = cv
		goto aB
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(ay) <= uint32(c) {
		gc = cu
		gd = cv
		goto I
	}
	bV = int32(uint32(bU) >> 4)
	bW = base.B2i32(uint32(bU) < 192)
	if bW == 0 {
		goto bO
	}
	dC = 1
	bX = bV
bP:
	dc = base.I64_extend_i32_u(dC) + (base.I64_extend_i32_u(c) + base.I64_extend_i32_u(bX)&255)
	kD = base.B2i32(uint64(dc) <= uint64(base.I64_extend_i32_u(ay)))
	if uint64(dc) <= uint64(base.I64_extend_i32_u(ay)) {
		fZ = kD
		goto J
	}
	fX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	fY = base.B2i32(uint64(dc) <= uint64(base.I64_extend_i32_u(ay-fX)))
	if uint64(dc) <= uint64(base.I64_extend_i32_u(ay-fX)) {
		fZ = fY
		goto J
	}
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = dD
	cx = dD
	cy = dD
	cz = fY
	cA = bX
	cB = bW
r:
	cC = cx
	cD = c + cy
	dL = cz
	dM = cA
	dN = ay
	dO = cB
	goto aw
I:
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = dK
	cx = dK
	cy = dK
	cz = a9
	cA = gc
	cB = gd
	goto r
bQ:
	ba = g + 28
	bY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch bV - 13 {
	case 0:
		goto bR
	case 1:
		goto bS
	default:
	}
	f5 = c + 8
	if uint32(bY) <= uint32(f5) {
		goto bT
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(b)))
	az = f7 + c
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(az+1))))
	if kI != 0 {
		goto bU
	}
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(az+2))))
	if kJ != 0 {
		goto bV
	}
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(az+3))))
	if kK != 0 {
		goto bW
	}
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(az+4))))
	if kL != 0 {
		dI = 0
		dJ = 0
		goto K
	}
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(az+6))))
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(az+5))))
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(az+7))))
	dF = kM<<16 | kN<<24 | kO<<8
	dG = f5 + f7
	bZ = 9
L:
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(dG))))
	dH = dF | kP
	i7 = base.I64_extend_i32_u(bZ) + (base.I64_extend_i32_u(dH) + base.I64_extend_i32_u(c))
	if uint64(i7) <= uint64(base.I64_extend_i32_u(bY)) {
		dI = bZ
		dJ = dH
		goto K
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if uint64(base.I64_extend_i32_u(bY-kQ)) < uint64(i7) {
		goto s
	}
	dI = bZ
	dJ = dH
K:
	*(*int32)(unsafe.Add(a, uint32(ba))) = dJ
	bb = dI
f:
	kR = *(*int32)(unsafe.Add(a, uint32(g)+28))
	cx = kR
	cy = bb
	cz = a9
	cA = bV
	cB = bW
	goto r
bO:
	if bV != 12 {
		goto bQ
	}
	fW = c + 1
	if uint32(ay) <= uint32(fW) {
		gc = bV
		gd = bW
		goto I
	}
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(fW+a9))))
	dC = 2
	bX = kC
	goto bP
J:
	f0 = bX & 255
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = f0
	cx = f0
	cy = dC
	cz = fZ
	cA = bX
	cB = bW
	goto r
s:
	gb = 0
	*(*int32)(unsafe.Add(a, uint32(ba))) = gb
	bb = gb
	goto f
bS:
	f3 = c + 4
	if uint32(bY) <= uint32(f3) {
		goto s
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(b)))
	dE = f4 + c
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(dE+2))))
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(dE+1))))
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(dE+3))))
	dF = kF<<16 | kG<<24 | kH<<8
	dG = f3 + f4
	bZ = 5
	goto L
bR:
	f1 = c + 2
	if uint32(bY) <= uint32(f1) {
		goto s
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(b)))
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(c+f2+1))))
	dF = kE << 8
	dG = f2 + f1
	bZ = 3
	goto L
bT:
	f6 = 0
	*(*int32)(unsafe.Add(a, uint32(ba))) = f6
	bb = f6
	goto f
bU:
	f8 = 0
	*(*int32)(unsafe.Add(a, uint32(ba))) = f8
	bb = f8
	goto f
bV:
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(ba))) = f9
	bb = f9
	goto f
bW:
	ga = 0
	*(*int32)(unsafe.Add(a, uint32(ba))) = ga
	bb = ga
	goto f
ax:
	ge = 0
	m.StepsLeft = e - 1
	Fn2198(m, b, cD, cC, ge, ge)
	a = m.M
	e = m.StepsLeft
	gf = 1
	kT = m.G1
	if kT == gf {
		X = f
		Y = l
		Z = a8
		aa = cC
		ab = cD
		ac = dL
		ad = dM
		ae = dN
		af = dO
		ag = bm
		ah = bn
		ai = cl
		aj = bo
		ak = bp
		al = cm
		am = cn
		an = bq
		ao = br
		ap = bs
		aq = bt
		ar = bu
		as = bv
		at = bw
		au = gf
		goto b
	}
	goto ay
az:
	kV = *(*int32)(unsafe.Add(a, uint32(b)))
	dP = kV + c
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(dP))))
	gg = kW&240 | 12
	*(*uint8)(unsafe.Add(a, uint32(dP))) = uint8(gg)
	gh = dP
	gi = gg
	goto aA
aC:
	cE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(cE) <= uint32(l) {
		goto bX
	}
	gq = *(*int32)(unsafe.Add(a, uint32(f)))
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(gq+l))))
	dQ = int32(uint32(gr) >> 4)
	if 192 <= uint32(gr) {
		goto bY
	}
	dR = dQ
	cF = 1
bZ:
	gt = dR & 255
	i8 = base.I64_extend_i32_u(cF) + (base.I64_extend_i32_u(l) + base.I64_extend_i32_u(dR)&255)
	if uint64(i8) <= uint64(base.I64_extend_i32_u(cE)) {
		cG = cF
		cH = gt
		goto t
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if uint64(i8) <= uint64(base.I64_extend_i32_u(cE-kZ)) {
		cG = cF
		cH = gt
		goto t
	}
	d = 2
	goto a
bX:
	d = 2
	goto a
t:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(aC) <= uint32(c) {
		goto b0
	}
	dY = *(*int32)(unsafe.Add(a, uint32(b)))
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(dY+c))))
	cI = int32(uint32(gF) >> 4)
	if 192 <= uint32(gF) {
		goto b1
	}
	b2 = cI
	cJ = 1
b2:
	gI = b2 & 255
	dd = base.I64_extend_i32_u(cJ) + (base.I64_extend_i32_u(c) + base.I64_extend_i32_u(b2)&255)
	lf = base.B2i32(uint64(dd) <= uint64(base.I64_extend_i32_u(aC)))
	if uint64(dd) <= uint64(base.I64_extend_i32_u(aC)) {
		d6 = b2
		d7 = aC
		d8 = cJ
		d9 = gI
		ea = lf
		goto u
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	lg = base.B2i32(uint64(dd) <= uint64(base.I64_extend_i32_u(aC-dZ)))
	if uint64(dd) <= uint64(base.I64_extend_i32_u(aC-dZ)) {
		d6 = b2
		d7 = lg
		d8 = cJ
		d9 = gI
		ea = dZ
		goto u
	}
	d = 1
	goto a
b3:
	bc = g + 28
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	switch dQ - 13 {
	case 0:
		goto b4
	case 1:
		goto b5
	default:
	}
	gy = l + 8
	if uint32(b0) <= uint32(gy) {
		goto b6
	}
	gA = *(*int32)(unsafe.Add(a, uint32(f)))
	aA = gA + l
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(aA+1))))
	if k4 != 0 {
		goto b7
	}
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(aA+2))))
	if k5 != 0 {
		goto b8
	}
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(aA+3))))
	if k6 != 0 {
		goto b9
	}
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(aA+4))))
	if k7 != 0 {
		dW = 0
		dX = 0
		goto M
	}
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(aA+6))))
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(aA+5))))
	la = int32(*(*uint8)(unsafe.Add(a, uint32(aA+7))))
	dT = k8<<16 | k9<<24 | la<<8
	dU = gy + gA
	b1 = 9
N:
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(dU))))
	dV = dT | lb
	i9 = base.I64_extend_i32_u(b1) + (base.I64_extend_i32_u(dV) + base.I64_extend_i32_u(l))
	if uint64(i9) <= uint64(base.I64_extend_i32_u(b0)) {
		dW = b1
		dX = dV
		goto M
	}
	lc = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if uint64(base.I64_extend_i32_u(b0-lc)) < uint64(i9) {
		goto v
	}
	dW = b1
	dX = dV
M:
	*(*int32)(unsafe.Add(a, uint32(bc))) = dX
	aB = dW
g:
	if aB == 0 {
		goto ca
	}
	ld = *(*int32)(unsafe.Add(a, uint32(g)+28))
	cG = aB
	cH = ld
	goto t
bY:
	if dQ != 12 {
		goto b3
	}
	gs = l + 1
	if !(uint32(cE) <= uint32(gs)) {
		kY = int32(*(*uint8)(unsafe.Add(a, uint32(gs+gq))))
		dR = kY
		cF = 2
		goto bZ
	}
	d = 2
	goto a
v:
	gE = 0
	*(*int32)(unsafe.Add(a, uint32(bc))) = gE
	aB = gE
	goto g
b5:
	gw = l + 4
	if uint32(b0) <= uint32(gw) {
		goto v
	}
	gx = *(*int32)(unsafe.Add(a, uint32(f)))
	dS = gx + l
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(dS+2))))
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(dS+1))))
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(dS+3))))
	dT = k1<<16 | k2<<24 | k3<<8
	dU = gw + gx
	b1 = 5
	goto N
b4:
	gu = l + 2
	if uint32(b0) <= uint32(gu) {
		goto v
	}
	gv = *(*int32)(unsafe.Add(a, uint32(f)))
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(l+gv+1))))
	dT = k0 << 8
	dU = gv + gu
	b1 = 3
	goto N
b6:
	gz = 0
	*(*int32)(unsafe.Add(a, uint32(bc))) = gz
	aB = gz
	goto g
b7:
	gB = 0
	*(*int32)(unsafe.Add(a, uint32(bc))) = gB
	aB = gB
	goto g
b8:
	gC = 0
	*(*int32)(unsafe.Add(a, uint32(bc))) = gC
	aB = gC
	goto g
b9:
	gD = 0
	*(*int32)(unsafe.Add(a, uint32(bc))) = gD
	aB = gD
	goto g
ca:
	d = 2
	goto a
b0:
	d = 1
	goto a
u:
	eb = l + cG
	gU = eb + cH
	cK = base.B2i32(uint32(gU) <= uint32(eb))
	ec = d6
	ed = d7
	ee = cG
	cL = d8
	ef = cH
	cM = d9
	eg = ea
	eh = dY
	ei = eb
	x = gU
	goto aD
cb:
	aD = g + 28
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch cI - 13 {
	case 0:
		goto cc
	case 1:
		goto cd
	default:
	}
	gN = c + 8
	if uint32(b3) <= uint32(gN) {
		goto ce
	}
	gP = *(*int32)(unsafe.Add(a, uint32(b)))
	aE = gP + c
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(aE+1))))
	if ll != 0 {
		goto cf
	}
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(aE+2))))
	if lm != 0 {
		goto cg
	}
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(aE+3))))
	if ln != 0 {
		goto ch
	}
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(aE+4))))
	if lo != 0 {
		d4 = 0
		d5 = 0
		goto O
	}
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(aE+6))))
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(aE+5))))
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(aE+7))))
	d1 = lp<<16 | lq<<24 | lr<<8
	d2 = gN + gP
	b4 = 9
P:
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(d2))))
	d3 = d1 | ls
	ja = base.I64_extend_i32_u(b4) + (base.I64_extend_i32_u(d3) + base.I64_extend_i32_u(c))
	if uint64(ja) <= uint64(base.I64_extend_i32_u(b3)) {
		d4 = b4
		d5 = d3
		goto O
	}
	lt = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if uint64(base.I64_extend_i32_u(b3-lt)) < uint64(ja) {
		goto w
	}
	d4 = b4
	d5 = d3
O:
	*(*int32)(unsafe.Add(a, uint32(aD))) = d5
	aF = d4
h:
	if aF == 0 {
		goto ci
	}
	lu = *(*int32)(unsafe.Add(a, uint32(g)+28))
	d6 = cI
	d7 = aD
	d8 = aF
	d9 = lu
	ea = bm
	goto u
b1:
	if cI != 12 {
		goto cb
	}
	gG = 1
	gH = c + gG
	if uint32(aC) <= uint32(gH) {
		d = gG
		goto a
	}
	le = int32(*(*uint8)(unsafe.Add(a, uint32(gH+dY))))
	b2 = le
	cJ = 2
	goto b2
w:
	gT = 0
	*(*int32)(unsafe.Add(a, uint32(aD))) = gT
	aF = gT
	goto h
cd:
	gL = c + 4
	if uint32(b3) <= uint32(gL) {
		goto w
	}
	gM = *(*int32)(unsafe.Add(a, uint32(b)))
	d0 = gM + c
	li = int32(*(*uint8)(unsafe.Add(a, uint32(d0+2))))
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(d0+1))))
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(d0+3))))
	d1 = li<<16 | lj<<24 | lk<<8
	d2 = gL + gM
	b4 = 5
	goto P
cc:
	gJ = c + 2
	if uint32(b3) <= uint32(gJ) {
		goto w
	}
	gK = *(*int32)(unsafe.Add(a, uint32(b)))
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(c+gK+1))))
	d1 = lh << 8
	d2 = gK + gJ
	b4 = 3
	goto P
ce:
	gO = 0
	*(*int32)(unsafe.Add(a, uint32(aD))) = gO
	aF = gO
	goto h
cf:
	gQ = 0
	*(*int32)(unsafe.Add(a, uint32(aD))) = gQ
	aF = gQ
	goto h
cg:
	gR = 0
	*(*int32)(unsafe.Add(a, uint32(aD))) = gR
	aF = gR
	goto h
ch:
	gS = 0
	*(*int32)(unsafe.Add(a, uint32(aD))) = gS
	aF = gS
	goto h
ci:
	d = 1
	goto a
aE:
	if cK != 0 {
		iA = cK
		iB = a8
		c8 = ec
		iC = ed
		iD = ee
		iE = cL
		iF = ef
		iG = cM
		iH = eg
		iI = bn
		iJ = eh
		iK = bo
		iL = bp
		iM = ei
		iN = bq
		iO = br
		iP = bs
		iQ = bt
		iR = bu
		iS = bv
		iT = bw
		goto bg
	}
	gV = c + cL
	I = a8 + 1
	J = gV
	K = base.B2i32(999 < uint32(a8))
	T = gV + cM
	goto aF
aH:
	b5 = *(*int32)(unsafe.Add(a, uint32(f)))
	el = int32(*(*uint8)(unsafe.Add(a, uint32(b5+n))))
	ha = el & 15
	if uint32(ha-11) < 4294967292 {
		goto cj
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(U) <= uint32(n) {
		goto ck
	}
	em = int32(uint32(el) >> 4)
	if 192 <= uint32(el) {
		goto cl
	}
	en = em
	eo = 1
cm:
	jb = base.I64_extend_i32_u(eo) + (base.I64_extend_i32_u(n) + base.I64_extend_i32_u(en)&255)
	if uint64(jb) <= uint64(base.I64_extend_i32_u(U)) {
		goto Q
	}
	ly = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if uint64(jb) <= uint64(base.I64_extend_i32_u(U-ly)) {
		goto Q
	}
	d = 2
	goto a
cj:
	d = 2
	goto a
ck:
	d = 2
	goto a
R:
	ho = n + ew
	q = ev + ho
	if uint32(x) <= uint32(q) {
		goto cn
	}
	if uint32(U) <= uint32(q) {
		goto co
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(b5+q))))
	cN = int32(uint32(ex) >> 4)
	if 192 <= uint32(ex) {
		goto cp
	}
	cO = cN
	ey = 1
cq:
	jd = base.I64_extend_i32_u(ey) + (base.I64_extend_i32_u(q) + base.I64_extend_i32_u(cO)&255)
	if uint64(jd) <= uint64(base.I64_extend_i32_u(U)) {
		goto S
	}
	lO = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if uint64(jd) <= uint64(base.I64_extend_i32_u(U-lO)) {
		goto S
	}
	d = 2
	goto a
cr:
	bd = g + 16
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	switch em - 13 {
	case 0:
		goto cs
	case 1:
		goto ct
	default:
	}
	hh = n + 8
	if uint32(b6) <= uint32(hh) {
		goto cu
	}
	hj = *(*int32)(unsafe.Add(a, uint32(f)))
	aG = hj + n
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(aG+1))))
	if lD != 0 {
		goto cv
	}
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(aG+2))))
	if lE != 0 {
		goto cw
	}
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(aG+3))))
	if lF != 0 {
		goto cx
	}
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(aG+4))))
	if lG != 0 {
		et = 0
		eu = 0
		goto T
	}
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(aG+6))))
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(aG+5))))
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(aG+7))))
	eq = lH<<16 | lI<<24 | lJ<<8
	er = hh + hj
	b7 = 9
U:
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(er))))
	es = eq | lK
	jc = base.I64_extend_i32_u(b7) + (base.I64_extend_i32_u(es) + base.I64_extend_i32_u(n))
	if uint64(jc) <= uint64(base.I64_extend_i32_u(b6)) {
		et = b7
		eu = es
		goto T
	}
	lL = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if uint64(base.I64_extend_i32_u(b6-lL)) < uint64(jc) {
		goto x
	}
	et = b7
	eu = es
T:
	*(*int32)(unsafe.Add(a, uint32(bd))) = eu
	aH = et
i:
	if aH == 0 {
		goto cy
	}
	lM = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ev = lM
	ew = aH
	goto R
cl:
	if em != 12 {
		goto cr
	}
	hb = n + 1
	if !(uint32(U) <= uint32(hb)) {
		lx = int32(*(*uint8)(unsafe.Add(a, uint32(hb+b5))))
		en = lx
		eo = 2
		goto cm
	}
	d = 2
	goto a
Q:
	hc = en & 255
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = hc
	ev = hc
	ew = eo
	goto R
x:
	hn = 0
	*(*int32)(unsafe.Add(a, uint32(bd))) = hn
	aH = hn
	goto i
ct:
	hf = n + 4
	if uint32(b6) <= uint32(hf) {
		goto x
	}
	hg = *(*int32)(unsafe.Add(a, uint32(f)))
	ep = hg + n
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(ep+2))))
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(ep+1))))
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(ep+3))))
	eq = lA<<16 | lB<<24 | lC<<8
	er = hf + hg
	b7 = 5
	goto U
cs:
	hd = n + 2
	if uint32(b6) <= uint32(hd) {
		goto x
	}
	he = *(*int32)(unsafe.Add(a, uint32(f)))
	lz = int32(*(*uint8)(unsafe.Add(a, uint32(n+he+1))))
	eq = lz << 8
	er = he + hd
	b7 = 3
	goto U
cu:
	hi = 0
	*(*int32)(unsafe.Add(a, uint32(bd))) = hi
	aH = hi
	goto i
cv:
	hk = 0
	*(*int32)(unsafe.Add(a, uint32(bd))) = hk
	aH = hk
	goto i
cw:
	hl = 0
	*(*int32)(unsafe.Add(a, uint32(bd))) = hl
	aH = hl
	goto i
cx:
	hm = 0
	*(*int32)(unsafe.Add(a, uint32(bd))) = hm
	aH = hm
	goto i
cy:
	d = 2
	goto a
cn:
	d = 2
	goto a
co:
	d = 2
	goto a
V:
	hE = hC + eF
	hF = hE + q
	if uint32(x) < uint32(hF) {
		goto cz
	}
	hG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	hH = T + hG
	cP = base.B2i32(uint32(J) < uint32(hH))
	y = hH
	eG = hD
	eH = eF
	cQ = b5
	cR = ho
	cS = ha
	D = n
	z = q
	s = ev
	L = ew
	E = hF
	F = ex
	v = hE
	A = hG
	goto aI
cA:
	be = g + 12
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	switch cN - 13 {
	case 0:
		goto cB
	case 1:
		goto cC
	default:
	}
	hv = q + 8
	if uint32(b8) <= uint32(hv) {
		goto cD
	}
	hx = *(*int32)(unsafe.Add(a, uint32(f)))
	aI = hx + q
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(aI+1))))
	if lT != 0 {
		goto cE
	}
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(aI+2))))
	if lU != 0 {
		goto cF
	}
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(aI+3))))
	if lV != 0 {
		goto cG
	}
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(aI+4))))
	if lW != 0 {
		eD = 0
		eE = 0
		goto W
	}
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(aI+6))))
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(aI+5))))
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(aI+7))))
	eA = lX<<16 | lY<<24 | lZ<<8
	eB = hv + hx
	b9 = 9
X:
	l5 = int32(*(*uint8)(unsafe.Add(a, uint32(eB))))
	eC = eA | l5
	je = base.I64_extend_i32_u(b9) + (base.I64_extend_i32_u(eC) + base.I64_extend_i32_u(q))
	if uint64(je) <= uint64(base.I64_extend_i32_u(b8)) {
		eD = b9
		eE = eC
		goto W
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if uint64(base.I64_extend_i32_u(b8-l6)) < uint64(je) {
		goto y
	}
	eD = b9
	eE = eC
W:
	*(*int32)(unsafe.Add(a, uint32(be))) = eE
	aJ = eD
j:
	if aJ == 0 {
		goto cH
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	hC = l7
	hD = cN
	eF = aJ
	goto V
cp:
	if cN != 12 {
		goto cA
	}
	hp = q + 1
	if !(uint32(U) <= uint32(hp)) {
		lN = int32(*(*uint8)(unsafe.Add(a, uint32(hp+b5))))
		cO = lN
		ey = 2
		goto cq
	}
	d = 2
	goto a
S:
	hq = cO & 255
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = hq
	hC = hq
	hD = cO
	eF = ey
	goto V
y:
	hB = 0
	*(*int32)(unsafe.Add(a, uint32(be))) = hB
	aJ = hB
	goto j
cC:
	ht = q + 4
	if uint32(b8) <= uint32(ht) {
		goto y
	}
	hu = *(*int32)(unsafe.Add(a, uint32(f)))
	ez = hu + q
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(ez+2))))
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(ez+1))))
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(ez+3))))
	eA = lQ<<16 | lR<<24 | lS<<8
	eB = ht + hu
	b9 = 5
	goto X
cB:
	hr = q + 2
	if uint32(b8) <= uint32(hr) {
		goto y
	}
	hs = *(*int32)(unsafe.Add(a, uint32(f)))
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(q+hs+1))))
	eA = lP << 8
	eB = hs + hr
	b9 = 3
	goto X
cD:
	hw = 0
	*(*int32)(unsafe.Add(a, uint32(be))) = hw
	aJ = hw
	goto j
cE:
	hy = 0
	*(*int32)(unsafe.Add(a, uint32(be))) = hy
	aJ = hy
	goto j
cF:
	hz = 0
	*(*int32)(unsafe.Add(a, uint32(be))) = hz
	aJ = hz
	goto j
cG:
	hA = 0
	*(*int32)(unsafe.Add(a, uint32(be))) = hA
	aJ = hA
	goto j
cH:
	d = 2
	goto a
cz:
	d = 2
	goto a
aJ:
	if cP == 0 {
		goto cI
	}
	hI = base.B2i32(cS == 7) | base.B2i32(cS == 10)
	hJ = cQ + cR
	ca = *(*int32)(unsafe.Add(a, uint32(b)))
	k = J
cJ:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	aK = 1
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(k+ca))))
	eJ = eI & 15
	if uint32(eJ-11) < 4294967292 {
		d = aK
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(V) <= uint32(k) {
		d = aK
		goto a
	}
	eK = int32(uint32(eI) >> 4)
	if 192 <= uint32(eI) {
		goto cK
	}
	eL = eK
	eM = 1
cL:
	jf = base.I64_extend_i32_u(eM) + (base.I64_extend_i32_u(k) + base.I64_extend_i32_u(eL)&255)
	if uint64(jf) <= uint64(base.I64_extend_i32_u(V)) {
		goto Y
	}
	if uint64(jf) <= uint64(base.I64_extend_i32_u(V-A)) {
		goto Y
	}
	d = aK
	goto a
cI:
	cZ = cP
	t = y
	N = eG
	c0 = eH
	W = cQ
	O = cR
	B = F & 15
	P = ej
	Q = ek
	goto D
cM:
	ik = F & 15
	il = base.B2i32(uint32(y) <= uint32(cX))
	if uint32(y) <= uint32(cX) {
		cZ = o
		t = y
		N = cU
		c0 = il
		W = k
		O = cT
		B = ik
		P = cV
		Q = bg
		goto D
	}
	e5 = o
	bi = cU
	bj = il
	aP = k
	aQ = cT
	aR = ik
	aS = cV
	aT = bg
	goto aK
Z:
	hX = k + cT
	o = hX + bg
	if uint32(y) <= uint32(o) {
		d = aK
		goto a
	}
	if uint32(V) <= uint32(o) {
		d = aK
		goto a
	}
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(o+ca))))
	eT = int32(uint32(hY) >> 4)
	if 192 <= uint32(hY) {
		goto cN
	}
	eU = eT
	eV = 1
cO:
	jh = base.I64_extend_i32_u(eV) + (base.I64_extend_i32_u(o) + base.I64_extend_i32_u(eU)&255)
	if uint64(jh) <= uint64(base.I64_extend_i32_u(V)) {
		goto aa
	}
	if uint64(jh) <= uint64(base.I64_extend_i32_u(V-A)) {
		goto aa
	}
	d = 1
	goto a
cP:
	bf = g + 24
	cb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch eK - 13 {
	case 0:
		goto cQ
	case 1:
		goto cR
	default:
	}
	hQ = k + 8
	if uint32(cb) <= uint32(hQ) {
		goto cS
	}
	hS = *(*int32)(unsafe.Add(a, uint32(b)))
	aL = hS + k
	me = int32(*(*uint8)(unsafe.Add(a, uint32(aL+1))))
	if me != 0 {
		goto cT
	}
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(aL+2))))
	if mf != 0 {
		goto cU
	}
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(aL+3))))
	if mg != 0 {
		goto cV
	}
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(aL+4))))
	if mh != 0 {
		eR = 0
		eS = 0
		goto ab
	}
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(aL+6))))
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(aL+5))))
	mk = int32(*(*uint8)(unsafe.Add(a, uint32(aL+7))))
	eO = mi<<16 | mj<<24 | mk<<8
	eP = hQ + hS
	cc = 9
ac:
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(eP))))
	eQ = eO | ml
	jg = base.I64_extend_i32_u(cc) + (base.I64_extend_i32_u(eQ) + base.I64_extend_i32_u(k))
	if uint64(jg) <= uint64(base.I64_extend_i32_u(cb)) {
		eR = cc
		eS = eQ
		goto ab
	}
	mm = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if uint64(base.I64_extend_i32_u(cb-mm)) < uint64(jg) {
		goto z
	}
	eR = cc
	eS = eQ
ab:
	*(*int32)(unsafe.Add(a, uint32(bf))) = eS
	aM = eR
k:
	if aM == 0 {
		goto cW
	}
	mn = *(*int32)(unsafe.Add(a, uint32(g)+24))
	cT = aM
	bg = mn
	goto Z
cK:
	if eK != 12 {
		goto cP
	}
	hK = k + 1
	if uint32(V) <= uint32(hK) {
		d = aK
		goto a
	}
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(hK+ca))))
	eL = l9
	eM = 2
	goto cL
Y:
	hL = eL & 255
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = hL
	cT = eM
	bg = hL
	goto Z
z:
	hW = 0
	*(*int32)(unsafe.Add(a, uint32(bf))) = hW
	aM = hW
	goto k
cR:
	hO = k + 4
	if uint32(cb) <= uint32(hO) {
		goto z
	}
	hP = *(*int32)(unsafe.Add(a, uint32(b)))
	eN = hP + k
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(eN+2))))
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(eN+1))))
	md = int32(*(*uint8)(unsafe.Add(a, uint32(eN+3))))
	eO = mb<<16 | mc<<24 | md<<8
	eP = hO + hP
	cc = 5
	goto ac
cQ:
	hM = k + 2
	if uint32(cb) <= uint32(hM) {
		goto z
	}
	hN = *(*int32)(unsafe.Add(a, uint32(b)))
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(k+hN+1))))
	eO = ma << 8
	eP = hN + hM
	cc = 3
	goto ac
cS:
	hR = 0
	*(*int32)(unsafe.Add(a, uint32(bf))) = hR
	aM = hR
	goto k
cT:
	hT = 0
	*(*int32)(unsafe.Add(a, uint32(bf))) = hT
	aM = hT
	goto k
cU:
	hU = 0
	*(*int32)(unsafe.Add(a, uint32(bf))) = hU
	aM = hU
	goto k
cV:
	hV = 0
	*(*int32)(unsafe.Add(a, uint32(bf))) = hV
	aM = hV
	goto k
cW:
	d = aK
	goto a
ad:
	cW = cU + (o + cV)
	if uint32(y) < uint32(cW) {
		goto cX
	}
	id = ca + hX
	ie = base.B2i32(eJ == 10) | base.B2i32(eJ == 7)
	if ie&hI != 0 {
		goto cY
	}
	m.StepsLeft = e - 1
	mF = Fn2199(m, hJ, s, hI, id, bg, ie)
	a = m.M
	e = m.StepsLeft
	if mF == 0 {
		goto A
	}
	cX = k
ae:
	goto cM
cZ:
	bh = g + 20
	cd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch eT - 13 {
	case 0:
		goto c0
	case 1:
		goto c1
	default:
	}
	h6 = o + 8
	if uint32(cd) <= uint32(h6) {
		goto c2
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(b)))
	aN = h8 + o
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(aN+1))))
	if mt != 0 {
		goto c3
	}
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(aN+2))))
	if mu != 0 {
		goto c4
	}
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(aN+3))))
	if mv != 0 {
		goto c5
	}
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(aN+4))))
	if mw != 0 {
		e0 = 0
		e1 = 0
		goto af
	}
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(aN+6))))
	my = int32(*(*uint8)(unsafe.Add(a, uint32(aN+5))))
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(aN+7))))
	eX = mx<<16 | my<<24 | mz<<8
	eY = h6 + h8
	ce = 9
ag:
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(eY))))
	eZ = eX | mA
	ji = base.I64_extend_i32_u(ce) + (base.I64_extend_i32_u(eZ) + base.I64_extend_i32_u(o))
	if uint64(ji) <= uint64(base.I64_extend_i32_u(cd)) {
		e0 = ce
		e1 = eZ
		goto af
	}
	mB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if uint64(base.I64_extend_i32_u(cd-mB)) < uint64(ji) {
		goto B
	}
	e0 = ce
	e1 = eZ
af:
	*(*int32)(unsafe.Add(a, uint32(bh))) = e1
	aO = e0
l:
	if aO == 0 {
		goto c6
	}
	mC = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cU = mC
	cV = aO
	goto ad
cN:
	if eT != 12 {
		goto cZ
	}
	hZ = 1
	h0 = o + hZ
	if uint32(V) <= uint32(h0) {
		d = hZ
		goto a
	}
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(ca+h0))))
	eU = mo
	eV = 2
	goto cO
aa:
	h1 = eU & 255
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = h1
	cU = h1
	cV = eV
	goto ad
B:
	ic = 0
	*(*int32)(unsafe.Add(a, uint32(bh))) = ic
	aO = ic
	goto l
c1:
	h4 = o + 4
	if uint32(cd) <= uint32(h4) {
		goto B
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(b)))
	eW = h5 + o
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(eW+2))))
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(eW+1))))
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(eW+3))))
	eX = mq<<16 | mr<<24 | ms<<8
	eY = h4 + h5
	ce = 5
	goto ag
c0:
	h2 = o + 2
	if uint32(cd) <= uint32(h2) {
		goto B
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(b)))
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(o+h3+1))))
	eX = mp << 8
	eY = h3 + h2
	ce = 3
	goto ag
c2:
	h7 = 0
	*(*int32)(unsafe.Add(a, uint32(bh))) = h7
	aO = h7
	goto l
c3:
	h9 = 0
	*(*int32)(unsafe.Add(a, uint32(bh))) = h9
	aO = h9
	goto l
c4:
	ia = 0
	*(*int32)(unsafe.Add(a, uint32(bh))) = ia
	aO = ia
	goto l
c5:
	ib = 0
	*(*int32)(unsafe.Add(a, uint32(bh))) = ib
	aO = ib
	goto l
c6:
	d = 1
	goto a
cX:
	d = 1
	goto a
A:
	if uint32(cW) < uint32(y) {
		k = cW
		goto cJ
	}
	cX = cW
	goto ae
cY:
	if bg != s {
		goto A
	}
	if s != 0 {
		goto c7
	}
c8:
	ij = 0
c9:
	if ij != 0 {
		goto A
	}
	cX = k
	goto ae
c7:
	e2 = hJ
	e3 = id
	ig = s
da:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(e2))))
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(e3))))
	ih = mD - mE
	if ih != 0 {
		ij = ih
		goto c9
	}
	e4 = 1
	ii = ig - e4
	if ii != 0 {
		e2 = e2 + e4
		e3 = e3 + e4
		ig = ii
		goto da
	}
	goto c8
aL:
	if aR != 0 {
		cg = e5
		goto aQ
	}
	cf = bi + (aT + (aQ + aS))
	goto aM
aN:
	im = 0
	m.StepsLeft = e - 1
	Fn2198(m, b, aP, cf, im, im)
	a = m.M
	e = m.StepsLeft
	mI = m.G1
	if mI == 1 {
		X = f
		Y = cf
		Z = y
		aa = bi
		ab = bj
		ac = aP
		ad = aQ
		ae = aR
		af = aS
		ag = D
		ah = z
		ai = aT
		aj = s
		ak = L
		al = E
		am = x
		an = I
		ao = F
		ap = v
		aq = A
		ar = J
		as = K
		at = T
		au = 2
		goto b
	}
	goto aO
aP:
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+35)))
	if mK == 0 {
		bk = cf
		aU = y
		aV = bi
		aW = bj
		aX = aP
		aY = aQ
		aZ = aR
		a0 = aS
		a1 = aT
		goto c
	}
	d = 3
	goto a
aR:
	e6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e6
	in = base.B2i32(K == e6)
	if in != e6 {
		cY = in
		goto aS
	}
	d = 4
	goto a
aT:
	m.StepsLeft = e - 1
	mN = Fn2740(m, b, cg, f, z, I)
	a = m.M
	e = m.StepsLeft
	mO = m.G1
	if mO == 1 {
		X = f
		Y = cg
		Z = cY
		aa = bi
		ab = bj
		ac = aP
		ad = aQ
		ae = aR
		af = aS
		ag = D
		ah = z
		ai = aT
		aj = s
		ak = L
		al = E
		am = x
		an = I
		ao = F
		ap = v
		aq = A
		ar = J
		as = K
		at = T
		au = 3
		goto b
	}
	ch = mN
	goto aU
aV:
	if ch != 0 {
		d = ch
		goto a
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A + mQ
	bk = cg
	aU = cY
	aV = ch
	aW = bj
	aX = aP
	aY = aQ
	aZ = aR
	a0 = aS
	a1 = aT
	goto c
aW:
	if B == 0 {
		bk = cZ
		aU = t
		aV = N
		aW = c0
		aX = W
		aY = O
		aZ = B
		a0 = P
		a1 = Q
		goto c
	}
	r = s + L
	c1 = base.B2i32(B == 12)
	goto aX
aY:
	if c1 != 0 {
		is = c1
		goto a3
	}
	c2 = r + v
	goto aZ
a0:
	io = 0
	m.StepsLeft = e - 1
	Fn2198(m, b, t, io, io, c2)
	a = m.M
	e = m.StepsLeft
	mU = m.G1
	if mU == 1 {
		X = f
		Y = r
		Z = t
		aa = N
		ab = c2
		ac = W
		ad = O
		ae = B
		af = P
		ag = D
		ah = z
		ai = Q
		aj = s
		ak = L
		al = E
		am = x
		an = I
		ao = F
		ap = v
		aq = A
		ar = J
		as = K
		at = T
		au = 4
		goto b
	}
	goto a1
a2:
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+35)))
	if mW != 0 {
		goto db
	}
	if r != 0 {
		goto dc
	}
	e7 = W
dd:
	mZ = base.B2i32(v == 0)
	if v == 0 {
		bk = r
		aU = t
		aV = N
		aW = mZ
		aX = e7
		aY = O
		aZ = B
		a0 = P
		a1 = Q
		goto c
	}
	iq = *(*int32)(unsafe.Add(a, uint32(b)))
	m0 = *(*int32)(unsafe.Add(a, uint32(f)))
	ir = z + m0
	base.MemoryCopy(m, iq+t+r, ir, v)
	bk = r
	aU = ir
	aV = N
	aW = iq
	aX = e7
	aY = O
	aZ = B
	a0 = P
	a1 = Q
	goto c
db:
	d = 3
	goto a
dc:
	mX = *(*int32)(unsafe.Add(a, uint32(b)))
	mY = *(*int32)(unsafe.Add(a, uint32(f)))
	ip = D + mY
	base.MemoryCopy(m, mX+t, ip, r)
	e7 = ip
	goto dd
a4:
	c3 = is
	goto a5
a6:
	it = 0
	m.StepsLeft = e - 1
	Fn2198(m, b, t, it, it, c3)
	a = m.M
	e = m.StepsLeft
	m3 = m.G1
	if m3 == 1 {
		X = f
		Y = r
		Z = t
		aa = N
		ab = c3
		ac = W
		ad = O
		ae = B
		af = P
		ag = D
		ah = z
		ai = Q
		aj = s
		ak = L
		al = E
		am = x
		an = I
		ao = F
		ap = v
		aq = A
		ar = J
		as = K
		at = T
		au = 5
		goto b
	}
	goto a7
a8:
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+35)))
	if m5 != 0 {
		goto de
	}
	if r != 0 {
		goto df
	}
	iv = W
dg:
	iw = r + t
	m8 = *(*int32)(unsafe.Add(a, uint32(b)))
	c4 = 0
	*(*uint8)(unsafe.Add(a, uint32(iw+m8))) = uint8(c4)
	m9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c4
	ix = base.B2i32(K == c4)
	if ix == c4 {
		goto dh
	}
	c5 = iw
	e8 = ix
	c6 = m9
	e9 = iv
	goto a9
de:
	d = 3
	goto a
df:
	m6 = *(*int32)(unsafe.Add(a, uint32(b)))
	m7 = *(*int32)(unsafe.Add(a, uint32(f)))
	iu = D + m7
	base.MemoryCopy(m, m6+t, iu, r)
	iv = iu
	goto dg
dh:
	d = 4
	goto a
ba:
	m.StepsLeft = e - 1
	nb = Fn2740(m, b, c5, f, z, I)
	a = m.M
	e = m.StepsLeft
	nc = m.G1
	if nc == 1 {
		X = f
		Y = c5
		Z = e8
		aa = N
		ab = c6
		ac = e9
		ad = O
		ae = B
		af = P
		ag = D
		ah = z
		ai = Q
		aj = s
		ak = L
		al = E
		am = x
		an = I
		ao = F
		ap = v
		aq = A
		ar = J
		as = K
		at = T
		au = 6
		goto b
	}
	c7 = nb
	goto bb
bc:
	if c7 != 0 {
		d = c7
		goto a
	}
	ne = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c6 + ne
	goto bd
be:
	iy = base.B2i32(uint32(E) < uint32(x))
	if uint32(E) < uint32(x) {
		gW = iy
		gX = aU
		gY = aV
		gZ = aW
		g0 = aX
		g1 = aY
		g2 = aZ
		ej = a0
		g3 = D
		g4 = z
		ek = a1
		g5 = s
		g6 = L
		n = E
		g7 = F
		g8 = v
		g9 = A
		goto aG
	}
	iz = iy
	goto bf
bh:
	nh = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if nh == 0 {
		fe = c8
		goto C
	}
	goto bi
bj:
	bl = 0
	nj = m.G1
	if nj == 2 {
		goto di
	}
	u = b
	R = c
	iU = bl
	iV = bl
dj:
	ns = m.G1
	if ns == 2 {
		goto dk
	}
	iW = bl
dl:
	nz = m.G1
	if nz == 0 {
		goto dm
	}
	fc = iU
	fd = iV
dn:
	nH = m.G1
	i0 = 0
	if base.B2i32(nH == i0)|base.B2i32(iW == i0) != 0 {
		goto do
	}
	i1 = R
dp:
	nK = m.G1
	if nK == 0 {
		goto dq
	}
ah:
	nV = m.G1
	if nV == 1 {
		X = f
		Y = iA
		Z = iB
		aa = c8
		ab = iC
		ac = iD
		ad = iE
		ae = iF
		af = iG
		ag = iH
		ah = iI
		ai = iJ
		aj = iK
		ak = iL
		al = iM
		am = x
		an = iN
		ao = iO
		ap = iP
		aq = iQ
		ar = iR
		as = iS
		at = iT
		au = 7
		goto b
	}
	goto bk
di:
	nk = m.G2
	nl = m.G2
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	*(*int32)(unsafe.Add(a, uint32(nk))) = nm - 16
	nn = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(nn)))
	no = *(*int32)(unsafe.Add(a, uint32(c9)))
	np = *(*int32)(unsafe.Add(a, uint32(c9)+8))
	nq = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	nr = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	u = no
	R = nr
	iU = np
	iV = nq
	goto dj
dr:
	nM = m.G2
	nN = *(*int32)(unsafe.Add(a, uint32(nM)))
	*(*int32)(unsafe.Add(a, uint32(nN))) = 0
	nO = m.G2
	nP = m.G2
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	*(*int32)(unsafe.Add(a, uint32(nO))) = nQ + 4
	nR = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(nR)))
	*(*int32)(unsafe.Add(a, uint32(db))) = u
	*(*int32)(unsafe.Add(a, uint32(db)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(db)+8)) = fc
	*(*int32)(unsafe.Add(a, uint32(db)+12)) = fd
	nS = m.G2
	nT = m.G2
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	*(*int32)(unsafe.Add(a, uint32(nS))) = nU + 16
	goto ah
dk:
	nt = m.G2
	nu = m.G2
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	*(*int32)(unsafe.Add(a, uint32(nt))) = nv - 4
	nw = m.G2
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	iW = ny
	goto dl
dm:
	nA = m.G0
	da = nA - 16
	m.G0 = da
	nB = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = ci
	if uint32(ci) <= uint32(R) {
		cj = bl
		goto o
	}
	iX = *(*int32)(unsafe.Add(a, uint32(u)))
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(iX+R))))
	fa = int32(uint32(iY) >> 4)
	if 192 <= uint32(iY) {
		goto ds
	}
	fb = fa
	jj = 1
dt:
	jk = jj + (base.I64_extend_i32_u(R) + base.I64_extend_i32_u(fb)&255)
	if uint64(base.I64_extend_i32_u(ci)) < uint64(jk) {
		goto du
	}
dv:
	cj = fb & 255
o:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = nB
	nG = *(*int32)(unsafe.Add(a, uint32(u)+40))
	fc = cj + nG
	fd = da
	goto dn
dw:
	m.StepsLeft = e - 1
	nE = Fn2188(m, u, R, da+12, fa)
	a = m.M
	e = m.StepsLeft
	nF = *(*int32)(unsafe.Add(a, uint32(da)+12))
	cj = nF
	goto o
ds:
	if fa != 12 {
		goto dw
	}
	iZ = R + 1
	if uint32(ci) <= uint32(iZ) {
		cj = bl
		goto o
	}
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(iZ+iX))))
	fb = nC
	jj = 2
	goto dt
du:
	nD = *(*int32)(unsafe.Add(a, uint32(u)+40))
	if uint64(base.I64_extend_i32_u(ci-nD)) < uint64(jk) {
		cj = bl
		goto o
	}
	goto dv
do:
	m.StepsLeft = e - 1
	nI = Fn2209(m, u, R, fc)
	a = m.M
	e = m.StepsLeft
	nJ = m.G1
	if nJ == 1 {
		goto dr
	}
	i1 = nI
	goto dp
dq:
	nL = *(*int32)(unsafe.Add(a, uint32(u)+40))
	*(*int32)(unsafe.Add(a, uint32(u)+40)) = nL + i1
	m.G0 = fd + 16
	goto ah
bl:
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+35)))
	if nX != 0 {
		goto dx
	}
	i2 = 0
dy:
	i3 = i2
	goto bm
dx:
	i2 = 3
	goto dy
bn:
	m.G0 = g + 32
	m.StepsLeft = e
	return d
}
func Fn3410(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var C, hU, hV, hW, hX, hY, A, hZ, h0, h1, h2, h3, h4, h5, h6, h7 int32
	var h8, h9, E, e, d9, z, ea, eb, y, ec, v, X, t, ia, ib, ic int32
	var id, ie, ig, ih, f, ii, ij, ed, ee, ik, b, cU, u, il, im, in int32
	var az, cV, io, a4, ip, ef, cW, iq, ir, is, it, iu, eg, iv, iw, eh int32
	var ei, ix, iy, iz, iA, iB, iC, iD, ej, iE, iF, ek, iG, a5, a6, iH int32
	var iI, el, a7, iJ, em, iK, iL, en, cX, iM, iN, iO, iP, iQ, iR, iS int32
	var eo, iT, iU, iV, ep, iW, a8, iX, eq, cY, aA, iY, cZ, iZ, i0, i1 int32
	var i2, i3, er, i4, i5, es, et, i6, i7, i8, i9, ja, jb, jc, eu, jd int32
	var je, ev, jf, a9, ba, jg, jh, ew, bb, ji, ex, jj, jk, ey, c0, jl int32
	var jm, jn, jo, jp, jq, jr, ez, js, jt, ju, eA, eB, jv, c1, jw, c2 int32
	var c3, jx, c4, jy, jz, jA, jB, jC, eC, jD, jE, eD, eE, jF, jG, jH int32
	var jI, jJ, jK, jL, eF, jM, jN, eG, jO, bc, bd, jP, jQ, eH, be, jR int32
	var eI, jS, jT, eJ, c5, jU, jV, jW, jX, jY, jZ, j0, eK, j1, j2, j3 int32
	var eL, j4, c6, j5, j6, eM, Y, aB, j7, bf, j8, eN, j9, ka, d, kb int32
	var kc, bg, kd, c7, ke, eO, kf, kg, kh, F, ki, eP, kj, c8, kk, c9 int32
	var eQ, eR, bh, da, db, kl, km, aC, ah, s, kn, bi, ko, bj, kp, kq int32
	var kr, ks, kt, dc, ku, kv, kw, Z, dd, de, kx, ky, kz, kA, kB, kC int32
	var kD, df, kE, eS, kF, kG, aa, kH, dg, kI, dh, eT, eU, eV, eW, eX int32
	var eY, eZ, e0, bk, e1, kJ, di, kK, kL, e2, kM, kN, e3, e4, e5, e6 int32
	var kO, kP, kQ, kR, kS, kT, dj, kU, kV, kW, e7, kX, aD, kY, kZ, dk int32
	var k0, e8, dl, k1, dm, k2, k3, k4, k5, k6, e9, k7, k8, fa, fb, k9 int32
	var la, lb, lc, ld, le, lf, fc, lg, lh, fd, li, bl, bm, lj, lk, fe int32
	var bn, ll, ff, lm, ln, fg, dn, lo, lp, lq, lr, ls, lt, lu, fh, lv int32
	var lw, lx, fi, ly, G, lz, lA, lB, lC, fj, ai, bo, lD, bp, lE, lF int32
	var bq, aE, aF, lG, lH, lI, br, lJ, fk, lK, fl, fm, aj, bs, bt, bu int32
	var lL, fn, fo, fp, fq, do, aG, ak, bv, lM, fr, lN, D, bw, lO, dp int32
	var fs, dq, lP, dr, lQ, lR, lS, lT, lU, ft, lV, lW, fu, fv, lX, lY int32
	var lZ, l2, l3, l4, l5, fw, l6, l7, fx, l8, bx, by, l9, ma, fy, bz int32
	var mb, fz, mc, md, fA, ds, me, mf, mg, mh, mi, mj, mk, fB, ml, mm int32
	var mn, fC, mo, H, mp, mq, fD, mr, fE, al, bA, ms, bB, mt, mu, bC int32
	var aH, aI, mv, mw, mx, bD, my, fF, mz, fG, fH, am, bE, bF, bG, fI int32
	var mA, fJ, ab, U, I, x, bH, mB, mC, bI, mD, mE, mF, dt, mG, mH int32
	var mI, mJ, du, mK, fK, dv, mL, dw, mM, mN, mO, mP, mQ, fL, mR, mS int32
	var fM, fN, mT, mU, mV, mW, mX, mY, mZ, fO, m0, m1, fP, m2, bJ, bK int32
	var m3, m4, fQ, bL, m5, fR, m6, m7, fS, dx, m8, m9, na, nb, nc, nd int32
	var ne, fT, nf, ng, nh, fU, ni, J, nj, nk, nl, nm, fV, an, bM, nn int32
	var bN, no, np, bO, aJ, aK, nq, nr, ns, bP, nt, fW, nu, fX, fY, ao int32
	var bQ, bR, bS, nv, fZ, f0, f1, f2, aL, aM, V, bT, nw, nx, bU, ny int32
	var nz, bV, nA, f3, nB, aN, nC, nD, nE, nF, nG, bW, nH, nI, nJ, nK int32
	var bX, f4, f5, f6, nL, nM, nN, nO, nP, nQ, nR, f7, nS, nT, dy, f8 int32
	var f9, ga, gb, gc, nU, bY, nV, gd, bZ, ge, b0, nW, gf, nX, gg, gh int32
	var gi, gj, gk, nY, dz, dA, nZ, gl, n0, n1, n2, n3, n4, n5, n6, n7 int32
	var b1, n8, n9, oa, ob, oc, od, gm, w, dB, b2, oe, gn, gp, dC, dD int32
	var of, dE, og, oh, oi, oj, ok, gq, ol, om, gr, gs, on, oo, op, oq int32
	var or, os, ot, gt, ou, ov, gu, ow, b3, b4, ox, oy, gv, b5, oz, gw int32
	var oA, oB, gx, dF, oC, oD, oE, oF, oG, oH, oI, gy, oJ, oK, oL, gz int32
	var oM, K, oN, oO, gA, oP, oQ, gB, ap, b6, oR, b7, oS, oT, b8, aO int32
	var aP, oU, oV, oW, b9, oX, gC, oY, gD, gE, aq, ca, cb, cc, gF, oZ int32
	var gG, aQ, aR, W, L, o0, o1, o2, cd, o3, dG, o4, o5, o6, o7, o8 int32
	var dH, o9, pa, pb, ac, dI, dJ, pc, pd, pe, pf, pg, ph, pi, dK, pj int32
	var gH, pk, pl, ad, pm, dL, pn, dM, gI, gJ, gK, gL, gM, gN, gO, gP int32
	var ce, gQ, po, dN, pp, pq, gR, pr, ps, gS, gT, gU, gV, pt, pu, pv int32
	var pw, px, py, dO, pz, pA, pB, gW, pC, ae, pD, pE, cf, pF, gX, gY int32
	var dP, pG, dQ, pH, pI, pJ, pK, pL, gZ, pM, pN, g0, g1, pO, pP, pQ int32
	var pR, pS, pT, pU, g2, pV, pW, g3, pX, cg, ch, pY, pZ, g4, ci, p0 int32
	var g5, p1, p2, g6, dR, p3, p4, p5, p6, p7, p8, p9, g7, qa, qb, qc int32
	var g8, qd, N, qe, qf, g9, qg, qh, ha, ar, cj, qi, dS, qj, ck, aS int32
	var aT, qk, ql, qm, cl, qn, qo, hb, as, cm, cn, co, hc, qp, hd, aU int32
	var cp, aV, aW, aX, qq, qr, cq, cr, qs, qt, qu, qv, cs, qw, qx, dT int32
	var qy, he, qz, hf, hg, hh, at, af, O, P, Q, qA, ct, qB, hi, qC int32
	var qD, dU, dV, qE, qF, aY, qG, qH, dW, qI, hj, dX, qJ, dY, qK, qL int32
	var qM, qN, qO, hk, qP, qQ, hl, hm, qR, qS, qT, qU, qV, qW, qX, hn int32
	var qY, qZ, ho, q0, cu, cv, q1, q2, hp, cw, q3, hq, q4, q5, hr, dZ int32
	var q6, q7, q8, q9, ra, rb, rc, hs, rd, re, rf, ht, rg, R, rh, ri int32
	var rj, rk, hu, au, cx, rl, cy, rm, rn, cz, aZ, a0, ro, rp, rq, cA int32
	var rr, hv, rs, hw, hx, av, cB, cC, cD, rt, hy, hz, hA, hB, d0, ag int32
	var S, cE, ru, rv, cF, aw, rw, rx, ry, rz, d1, rA, hC, d2, rB, d3 int32
	var rC, rD, rE, rF, rG, hD, rH, rI, hE, hF, rJ, rK, rL, rM, rN, rO int32
	var rP, hG, rQ, rR, hH, rS, cG, cH, rT, rU, hI, cI, rV, hJ, rW, rX int32
	var hK, d4, rY, rZ, r0, r1, r2, r3, r4, hL, r5, r6, r7, hM, r8, T int32
	var r9, sa, sb, sc, hN, ax, cJ, sd, d5, se, cK, a1, a2, sf, sg, sh int32
	var cL, si, sj, hO, ay, cM, cN, cO, hP, sk, hQ, cP, cQ, cR, cS, sl int32
	var sm, cT, sn, hR, so, sp, sq, d6, sr, d7, ss, d8, st, su, sv, sw int32
	var a3, sx, g, h, i, j, k, l, n, o, p, q, r, sy, sz, sA int32
	var sB, sC, sD, B, sE, sF, sG int32
	var hS, hT int64
	C = 0
	hU = m.G1
	if hU == 2 {
		goto af
	}
	E = l0
	e = l1
	d9 = C
	z = C
	ea = C
	eb = C
	y = C
	ec = C
	v = C
	X = C
	t = C
ag:
	ia = m.G1
	if ia == 2 {
		goto ah
	}
	f = C
ai:
	ii = m.G1
	if ii == 0 {
		goto aj
	}
	b = ea
	cU = eb
	u = ec
ak:
	il = m.G1
	if il == 0 {
		goto al
	}
	az = d9
	cV = cU
am:
	io = m.G1
	if io == 0 {
		goto an
	}
	a4 = cV
ao:
	ip = m.G1
	ef = 0
	if base.B2i32(ip == ef)|base.B2i32(f == ef) != 0 {
		goto ap
	}
	a8 = az
aq:
	iX = m.G1
	if iX == 0 {
		goto ar
	}
	cY = a8
	aA = a4
as:
	iY = m.G1
	if base.B2i32(iY == 0)|base.B2i32(f == 1) != 0 {
		goto at
	}
	c1 = cY
au:
	jw = m.G1
	if jw == 0 {
		goto av
	}
	c3 = c1
aw:
	jx = m.G1
	if base.B2i32(jx == 0)|base.B2i32(f == 2) != 0 {
		goto ax
	}
	c6 = aA
ay:
	j5 = m.G1
	if j5 == 0 {
		goto az
	}
	eM = c6
aA:
	Y = c3
	aB = eM
f:
	j7 = m.G1
	if j7 != 0 {
		goto aB
	}
	bf = aB & 1
aC:
	j8 = m.G1
	if base.B2i32(j8 == 0)|base.B2i32(f == 3) != 0 {
		goto aD
	}
	d = bf
aE:
	kb = m.G1
	if kb == 0 {
		goto aF
	}
	bg = E
aG:
	kd = m.G1
	if kd|bg == 0 {
		goto aH
	}
	kf = m.G1
	if base.B2i32(kf == 0)|base.B2i32(f == 4) != 0 {
		goto aI
	}
	F = bg
aJ:
	ki = m.G1
	if ki == 0 {
		goto aK
	}
	eQ = Y
	eR = X
aL:
	bh = F
	da = eQ
	db = eR
aM:
	kl = m.G1
	if base.B2i32(kl == 0)|base.B2i32(f == 5) != 0 {
		goto aN
	}
aO:
	aC = bh
	ah = da
	s = db
c:
	kn = m.G1
	if kn != 0 {
		goto aP
	}
	bi = d + 32
aQ:
	ko = m.G1
	if base.B2i32(ko == 0)|base.B2i32(f == 6) != 0 {
		goto aR
	}
	aD = ah
aS:
	kY = m.G1
	if kY == 0 {
		goto aT
	}
	dk = bi
aU:
	k0 = m.G1
	if k0 == 0 {
		goto aV
	}
	dl = dk
aW:
	k1 = m.G1
	if base.B2i32(k1 == 0)|base.B2i32(f == 7) != 0 {
		goto aX
	}
	G = aD
aY:
	lz = m.G1
	if lz == 0 {
		goto aZ
	}
	ai = dl
	bo = z
a0:
	lD = m.G1
	if lD == 0 {
		goto a1
	}
	bq = G
	aE = bo
	aF = y
a2:
	lG = m.G1
	if base.B2i32(lG == 0)|base.B2i32(f == 8) != 0 {
		goto a3
	}
	br = bq
a4:
	lJ = m.G1
	if lJ == 0 {
		goto a5
	}
	fl = ai
	fm = br
a6:
	aj = fl
	bs = fm
	bt = aE
	bu = aF
g:
	lL = m.G1
	if lL != 0 {
		goto a7
	}
	fn = b + 16
	if aj != 0 {
		goto a8
	}
	fo = fn
a9:
	fp = fn
	fq = fo
ba:
	do = fp
	aG = bt
	ak = bu
	bv = fq
p:
	lM = m.G1
	if lM == 0 {
		goto bb
	}
	D = bv
	bw = do
bc:
	lO = m.G1
	if lO == 0 {
		goto bd
	}
	dq = bw
be:
	lP = m.G1
	if base.B2i32(lP == 0)|base.B2i32(f == 9) != 0 {
		goto bf
	}
	H = aG
bg:
	mp = m.G1
	if mp == 0 {
		goto bh
	}
	al = dq
	bA = ak
bi:
	ms = m.G1
	if ms == 0 {
		goto bj
	}
	bC = H
	aH = bA
	aI = v
bk:
	mv = m.G1
	if base.B2i32(mv == 0)|base.B2i32(f == 10) != 0 {
		goto bl
	}
	bD = bC
bm:
	my = m.G1
	if my == 0 {
		goto bn
	}
	fG = al
	fH = bD
bo:
	am = fG
	bE = fH
	bF = aH
	bG = aI
h:
	if am != 0 {
		goto bp
	}
	fI = D + 16
bq:
	mA = m.G1
	if mA != 0 {
		goto br
	}
	fJ = fI
bs:
	ab = am
	U = bE
	I = bF
	x = bG
	bH = fJ
q:
	mB = m.G1
	if mB == 0 {
		goto bt
	}
	bI = bH
bu:
	mD = m.G1
	if base.B2i32(mD == 0)|base.B2i32(f == 11) != 0 {
		goto bv
	}
	dt = bI
bw:
	mG = m.G1
	if base.B2i32(mG == 0)|base.B2i32(f == 12) != 0 {
		goto bx
	}
by:
	mI = m.G1
	if mI == 0 {
		goto bz
	}
	du = dt
bA:
	mK = m.G1
	if mK == 0 {
		goto bB
	}
	dv = du
bC:
	mL = m.G1
	if base.B2i32(mL == 0)|base.B2i32(f == 13) != 0 {
		goto bD
	}
	J = ab
bE:
	nj = m.G1
	if nj == 0 {
		goto bF
	}
	an = dv
	bM = U
bG:
	nn = m.G1
	if nn == 0 {
		goto bH
	}
	bO = J
	aJ = bM
	aK = I
bI:
	nq = m.G1
	if base.B2i32(nq == 0)|base.B2i32(f == 14) != 0 {
		goto bJ
	}
	bP = bO
bK:
	nt = m.G1
	if nt == 0 {
		goto bL
	}
	fX = an
	fY = bP
bM:
	ao = fX
	bQ = fY
	bR = aJ
	bS = aK
i:
	nv = m.G1
	if nv != 0 {
		goto bN
	}
	fZ = b + 16
	if ao != 0 {
		goto bO
	}
	f0 = fZ
bP:
	f1 = fZ
	f2 = f0
bQ:
	aL = f1
	aM = bR
	V = bS
	bT = f2
r:
	nw = m.G1
	if nw == 0 {
		goto bR
	}
	bU = bT
bS:
	ny = m.G1
	if ny == 0 {
		goto bT
	}
	bV = bU
bU:
	nA = m.G1
	if bV != 0 {
		goto bV
	}
	f3 = 1
bW:
	if f3 != 0 {
		goto bX
	}
bY:
	oc = m.G1
	if oc == 0 {
		goto bZ
	}
	w = bV
	dB = aL
	b2 = aM
b0:
	oe = m.G1
	if oe == 0 {
		goto b1
	}
	dC = dB
	dD = b2
b2:
	of = m.G1
	if base.B2i32(of == 0)|base.B2i32(f == 16) != 0 {
		goto b3
	}
	K = dD
b4:
	oN = m.G1
	if oN == 0 {
		goto b5
	}
	ap = dC
	b6 = V
b6:
	oR = m.G1
	if oR == 0 {
		goto b7
	}
	b8 = K
	aO = b6
	aP = x
b8:
	oU = m.G1
	if base.B2i32(oU == 0)|base.B2i32(f == 17) != 0 {
		goto b9
	}
	b9 = b8
ca:
	oX = m.G1
	if oX == 0 {
		goto cb
	}
	gD = ap
	gE = b9
cc:
	aq = gD
	ca = gE
	cb = aO
	cc = aP
j:
	if aq != 0 {
		goto cd
	}
	gF = w
ce:
	oZ = m.G1
	if oZ != 0 {
		goto cf
	}
	gG = gF
cg:
	aQ = gG
	aR = ca
	W = cb
	L = cc
k:
	o0 = m.G1
	if o0 == 0 {
		goto ch
	}
	cd = aQ
ci:
	o3 = m.G1
	if base.B2i32(o3 == 0)|base.B2i32(f == 18) != 0 {
		goto cj
	}
	ae = cd
ck:
	pD = m.G1
	if pD == 0 {
		goto cl
	}
	cf = aR
cm:
	pF = m.G1
	if pF == 0 {
		goto cn
	}
	dP = cf
co:
	pG = m.G1
	if base.B2i32(pG == 0)|base.B2i32(f == 19) != 0 {
		goto cp
	}
	N = W
cq:
	qe = m.G1
	if qe == 0 {
		goto cr
	}
	ar = dP
	cj = L
cs:
	qi = m.G1
	if qi == 0 {
		goto ct
	}
	ck = N
	aS = cj
	aT = t
cu:
	qk = m.G1
	if base.B2i32(qk == 0)|base.B2i32(f == 20) != 0 {
		goto cv
	}
	cl = ck
cw:
	qn = m.G1
	if qn == 0 {
		goto cx
	}
	hb = ar
cy:
	as = hb
	cm = cl
	cn = aS
	co = aT
l:
	if as != 0 {
		goto cz
	}
	hc = w
cA:
	qp = m.G1
	if qp != 0 {
		goto cB
	}
	hd = hc
cC:
	aU = hd
	cp = as
	aV = cm
	aW = cn
	aX = co
m:
	qq = m.G1
	if qq == 0 {
		goto cD
	}
	cq = aU
	cr = cp
cE:
	qs = m.G1
	if base.B2i32(qs == 0)|base.B2i32(f == 21) != 0 {
		goto cF
	}
cG:
	qu = m.G1
	if qu == 0 {
		goto cH
	}
	hg = cq
cI:
	hh = hg
	at = ae
	af = cr
	O = aV
	P = aW
	Q = aX
cJ:
	qA = m.G1
	if qA != 0 {
		goto cK
	}
	ct = base.B2i32(e == 10)
cL:
	qB = m.G1
	if qB == 0 {
		goto cM
	}
	dV = ct
cN:
	qE = m.G1
	if base.B2i32(qE == 0)|base.B2i32(f == 22) != 0 {
		goto cO
	}
cP:
	aY = dV
d:
	qG = m.G1
	if qG == 0 {
		goto cQ
	}
	dW = aY
cR:
	qI = m.G1
	if qI == 0 {
		goto cS
	}
	dX = dW
cT:
	qJ = m.G1
	if base.B2i32(qJ == 0)|base.B2i32(f == 23) != 0 {
		goto cU
	}
	R = e
cV:
	rh = m.G1
	if rh == 0 {
		goto cW
	}
	au = dX
	cx = at
cX:
	rl = m.G1
	if rl == 0 {
		goto cY
	}
	cz = R
	aZ = cx
	a0 = af
cZ:
	ro = m.G1
	if base.B2i32(ro == 0)|base.B2i32(f == 24) != 0 {
		goto c0
	}
	cA = cz
c1:
	rr = m.G1
	if rr == 0 {
		goto c2
	}
	hw = au
	hx = cA
c3:
	av = hw
	cB = hx
	cC = aZ
	cD = a0
n:
	rt = m.G1
	if rt != 0 {
		goto c4
	}
	hy = b + 16
	if av != 0 {
		goto c5
	}
	hz = hy
c6:
	hA = hy
	hB = hz
c7:
	d0 = hA
	ag = cC
	S = cD
	cE = hB
s:
	ru = m.G1
	if ru == 0 {
		goto c8
	}
	cF = cE
	aw = d0
c9:
	rw = m.G1
	if base.B2i32(rw == 0)|base.B2i32(f == 25) != 0 {
		goto da
	}
db:
	ry = m.G1
	if ry == 0 {
		goto dc
	}
	d1 = cF
dd:
	rA = m.G1
	if rA == 0 {
		goto de
	}
	d2 = d1
df:
	rB = m.G1
	if base.B2i32(rB == 0)|base.B2i32(f == 26) != 0 {
		goto dg
	}
	T = aw
dh:
	r9 = m.G1
	if r9 == 0 {
		goto di
	}
	ax = d2
	cJ = ag
dj:
	sd = m.G1
	if sd == 0 {
		goto dk
	}
	cK = T
	a1 = cJ
	a2 = S
dl:
	sf = m.G1
	if base.B2i32(sf == 0)|base.B2i32(f == 27) != 0 {
		goto dm
	}
	cL = cK
dn:
	si = m.G1
	if si == 0 {
		goto do
	}
	hO = ax
dp:
	ay = hO
	cM = cL
	cN = a1
	cO = a2
o:
	if ay != 0 {
		goto dq
	}
	hP = b + 16
dr:
	sk = m.G1
	if sk != 0 {
		goto ds
	}
	hQ = hP
dt:
	cP = cM
	cQ = cN
	cR = cO
	cS = hQ
t:
	sl = m.G1
	if sl == 0 {
		goto du
	}
	cT = cS
dv:
	sn = m.G1
	if cT != 0 {
		goto dw
	}
	hR = 1
dx:
	if hR != 0 {
		goto dy
	}
dz:
	sq = m.G1
	if sq != 0 {
		goto dA
	}
	d6 = base.B2i32(s == 0)
dB:
	sr = m.G1
	if sr == 0 {
		goto dC
	}
	d8 = b
dD:
	st = m.G1
	if base.B2i32(st == 0)|base.B2i32(f == 29) != 0 {
		goto dE
	}
b:
	sv = m.G1
	if sv == 0 {
		goto dF
	}
dG:
	a3 = d
e:
	sx = m.G1
	if sx == 0 {
		goto dH
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX - 44
	hY = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(hY)))
	hZ = *(*int32)(unsafe.Add(a, uint32(A)))
	h0 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	h1 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	h2 = *(*int32)(unsafe.Add(a, uint32(A)+16))
	h3 = *(*int32)(unsafe.Add(a, uint32(A)+20))
	h4 = *(*int32)(unsafe.Add(a, uint32(A)+24))
	h5 = *(*int32)(unsafe.Add(a, uint32(A)+28))
	h6 = *(*int32)(unsafe.Add(a, uint32(A)+32))
	h7 = *(*int32)(unsafe.Add(a, uint32(A)+36))
	h8 = *(*int32)(unsafe.Add(a, uint32(A)+40))
	h9 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	E = hZ
	e = h9
	d9 = h0
	z = h1
	ea = h2
	eb = h3
	y = h4
	ec = h5
	v = h6
	X = h7
	t = h8
	goto ag
a:
	sy = m.G2
	sz = *(*int32)(unsafe.Add(a, uint32(sy)))
	*(*int32)(unsafe.Add(a, uint32(sz))) = r
	sA = m.G2
	sB = m.G2
	sC = *(*int32)(unsafe.Add(a, uint32(sB)))
	*(*int32)(unsafe.Add(a, uint32(sA))) = sC + 4
	sD = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(sD)))
	*(*int32)(unsafe.Add(a, uint32(B))) = g
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+40)) = q
	sE = m.G2
	sF = m.G2
	sG = *(*int32)(unsafe.Add(a, uint32(sF)))
	*(*int32)(unsafe.Add(a, uint32(sE))) = sG + 44
	m.StepsLeft = c
	return 0
ah:
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id - 4
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	f = ih
	goto ai
aj:
	ij = m.G0
	ed = ij - 16
	m.G0 = ed
	ee = *(*int32)(unsafe.Add(a, uint32(E+4)))
	ik = *(*int32)(unsafe.Add(a, uint32(ee)))
	b = ee
	cU = base.B2i32(ik&8223 == 8194)
	u = ed
	goto ak
al:
	if cU == 0 {
		goto dI
	}
	im = *(*int32)(unsafe.Add(a, uint32(b+68)))
	if E != im {
		goto dJ
	}
	in = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	az = base.B2i32(in != 1)
	cV = 0
	goto am
dI:
	a3 = b
	goto e
dJ:
	a3 = b
	goto e
an:
	if az != 0 {
		Y = az
		aB = cV
		goto f
	}
	a4 = 0
	goto ao
ap:
	cW = 0
	iq = m.G1
	if iq == 2 {
		goto dK
	}
	eh = cW
	ei = cW
dL:
	ix = m.G1
	if ix == 2 {
		goto dM
	}
	ej = cW
dN:
	iE = m.G1
	if iE == 0 {
		goto dO
	}
	a5 = eh
	a6 = ei
dP:
	iH = m.G1
	if iH == 0 {
		goto dQ
	}
	a7 = a5
dR:
	iJ = m.G1
	em = 0
	if base.B2i32(iJ == em)|base.B2i32(ej == em) != 0 {
		goto dS
	}
	en = a7
dT:
	cX = en
u:
	iM = m.G1
	if iM == 0 {
		goto dU
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	iW = m.G1
	if iW == 1 {
		g = E
		h = e
		i = az
		j = z
		k = b
		l = a4
		n = y
		o = v
		p = X
		q = t
		r = 0
		goto a
	}
	a8 = ep
	goto aq
dK:
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it - 8
	iu = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(iu)))
	iv = *(*int32)(unsafe.Add(a, uint32(eg)))
	iw = *(*int32)(unsafe.Add(a, uint32(eg)+4))
	eh = iv
	ei = iw
	goto dL
dV:
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = 0
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR + 4
	iS = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = a7
	*(*int32)(unsafe.Add(a, uint32(eo)+4)) = a6
	iT = m.G2
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iV + 8
	ep = 0
	goto v
dM:
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA - 4
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	ej = iD
	goto dN
dO:
	iF = m.G0
	ek = iF - 16
	m.G0 = ek
	iG = *(*int32)(unsafe.Add(a, _consts[55]))
	a5 = iG
	a6 = ek
	goto dP
dQ:
	if a5 == 0 {
		goto dW
	}
	iI = *(*int32)(unsafe.Add(a, _consts[56]))
	if iI == 0 {
		cX = a5
		goto u
	}
	el = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = el
	a7 = el
	goto dR
dW:
	cX = 18709248
	goto u
dS:
	m.StepsLeft = c - 1
	iK = Fn8865(m, a7)
	a = m.M
	c = m.StepsLeft
	iL = m.G1
	if iL == 1 {
		goto dV
	}
	en = iK
	goto dT
dU:
	m.G0 = a6 + 16
	ep = cX
	goto v
ar:
	eq = base.B2i32(a8 == 0)
	if a8 == 0 {
		Y = eq
		aB = a4
		goto f
	}
	cY = eq
	aA = 0
	goto as
at:
	cZ = 0
	iZ = m.G1
	if iZ == 2 {
		goto dX
	}
	es = cZ
	et = cZ
dY:
	i6 = m.G1
	if i6 == 2 {
		goto dZ
	}
	eu = cZ
d0:
	jd = m.G1
	if jd == 0 {
		goto d1
	}
	a9 = es
	ba = et
d2:
	jg = m.G1
	if jg == 0 {
		goto d3
	}
	bb = a9
d4:
	ji = m.G1
	ex = 0
	if base.B2i32(ji == ex)|base.B2i32(eu == ex) != 0 {
		goto d5
	}
	ey = bb
d6:
	c0 = ey
w:
	jl = m.G1
	if jl == 0 {
		goto d7
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	eB = 1
	jv = m.G1
	if jv == eB {
		g = E
		h = e
		i = cY
		j = z
		k = b
		l = aA
		n = y
		o = v
		p = X
		q = t
		r = eB
		goto a
	}
	c1 = eA
	goto au
dX:
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 - 8
	i3 = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(i3)))
	i4 = *(*int32)(unsafe.Add(a, uint32(er)))
	i5 = *(*int32)(unsafe.Add(a, uint32(er)+4))
	es = i4
	et = i5
	goto dY
d8:
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = 0
	jo = m.G2
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jq + 4
	jr = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = bb
	*(*int32)(unsafe.Add(a, uint32(ez)+4)) = ba
	js = m.G2
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(js))) = ju + 8
	eA = 0
	goto x
dZ:
	i7 = m.G2
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = i9 - 4
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	eu = jc
	goto d0
d1:
	je = m.G0
	ev = je - 16
	m.G0 = ev
	jf = *(*int32)(unsafe.Add(a, _consts[55]))
	a9 = jf
	ba = ev
	goto d2
d3:
	if a9 == 0 {
		goto d9
	}
	jh = *(*int32)(unsafe.Add(a, _consts[56]))
	if jh == 0 {
		c0 = a9
		goto w
	}
	ew = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = ew
	bb = ew
	goto d4
d9:
	c0 = 18709248
	goto w
d5:
	m.StepsLeft = c - 1
	jj = Fn8865(m, bb)
	a = m.M
	c = m.StepsLeft
	jk = m.G1
	if jk == 1 {
		goto d8
	}
	ey = jj
	goto d6
d7:
	m.G0 = ba + 16
	eA = c0
	goto x
av:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c1+72))))
	if c2 != 0 {
		Y = c2
		aB = aA
		goto f
	}
	c3 = c2
	goto aw
ax:
	c4 = 0
	jy = m.G1
	if jy == 2 {
		goto ea
	}
	eD = c4
	eE = c4
eb:
	jF = m.G1
	if jF == 2 {
		goto ec
	}
	eF = c4
ed:
	jM = m.G1
	if jM == 0 {
		goto ee
	}
	bc = eD
	bd = eE
ef:
	jP = m.G1
	if jP == 0 {
		goto eg
	}
	be = bc
eh:
	jR = m.G1
	eI = 0
	if base.B2i32(jR == eI)|base.B2i32(eF == eI) != 0 {
		goto ei
	}
	eJ = be
ej:
	c5 = eJ
y:
	jU = m.G1
	if jU == 0 {
		goto ek
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	j4 = m.G1
	if j4 == 1 {
		g = E
		h = e
		i = c3
		j = z
		k = b
		l = aA
		n = y
		o = v
		p = X
		q = t
		r = 2
		goto a
	}
	c6 = eL
	goto ay
ea:
	jz = m.G2
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = jB - 8
	jC = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(jC)))
	jD = *(*int32)(unsafe.Add(a, uint32(eC)))
	jE = *(*int32)(unsafe.Add(a, uint32(eC)+4))
	eD = jD
	eE = jE
	goto eb
el:
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = 0
	jX = m.G2
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = jZ + 4
	j0 = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = be
	*(*int32)(unsafe.Add(a, uint32(eK)+4)) = bd
	j1 = m.G2
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = j3 + 8
	eL = 0
	goto z
ec:
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI - 4
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	eF = jL
	goto ed
ee:
	jN = m.G0
	eG = jN - 16
	m.G0 = eG
	jO = *(*int32)(unsafe.Add(a, _consts[55]))
	bc = jO
	bd = eG
	goto ef
eg:
	if bc == 0 {
		goto em
	}
	jQ = *(*int32)(unsafe.Add(a, _consts[56]))
	if jQ == 0 {
		c5 = bc
		goto y
	}
	eH = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = eH
	be = eH
	goto eh
em:
	c5 = 18709248
	goto y
ei:
	m.StepsLeft = c - 1
	jS = Fn8865(m, be)
	a = m.M
	c = m.StepsLeft
	jT = m.G1
	if jT == 1 {
		goto el
	}
	eJ = jS
	goto ej
ek:
	m.G0 = bd + 16
	eL = c5
	goto z
az:
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(c6+73))))
	eM = j6 ^ 1
	goto aA
aB:
	bf = aB
	goto aC
aD:
	eN = 0
	m.StepsLeft = c - 1
	j9 = Fn3405(m, 2, eN, bf, eN)
	a = m.M
	c = m.StepsLeft
	ka = m.G1
	if ka == 1 {
		g = E
		h = e
		i = Y
		j = z
		k = b
		l = bf
		n = y
		o = v
		p = X
		q = t
		r = 3
		goto a
	}
	d = j9
	goto aE
aF:
	kc = *(*int32)(unsafe.Add(a, uint32(E)))
	bg = base.B2i32(kc&31 != 2)
	goto aG
aH:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = d
	c7 = 1
	ke = base.B2i32(d == 0)
	if d == 0 {
		aC = ke
		ah = Y
		s = c7
		goto c
	}
	eO = base.B2i32(d&3 == 0)
	if d&3 == 0 {
		bh = d
		da = eO
		db = c7
		goto aM
	}
	aC = d
	ah = eO
	s = c7
	goto c
aI:
	m.StepsLeft = c - 1
	kg = Fn3410(m, b, 10)
	a = m.M
	c = m.StepsLeft
	kh = m.G1
	if kh == 1 {
		g = bg
		h = e
		i = Y
		j = z
		k = b
		l = d
		n = y
		o = v
		p = X
		q = t
		r = 4
		goto a
	}
	F = kg
	goto aJ
aK:
	eP = 4
	kj = *(*int32)(unsafe.Add(a, uint32(b+eP)))
	*(*int32)(unsafe.Add(a, uint32(d+eP))) = F
	c8 = base.B2i32(F != kj)
	kk = base.B2i32(F == 0)
	if F == 0 {
		aC = F
		ah = kk
		s = c8
		goto c
	}
	c9 = F & 3
	if c9 != 0 {
		aC = F
		ah = c9
		s = c8
		goto c
	}
	eQ = c9
	eR = c8
	goto aL
aN:
	m.StepsLeft = c - 1
	Fn4467(m, d, bh)
	a = m.M
	c = m.StepsLeft
	km = m.G1
	if km == 1 {
		g = bh
		h = e
		i = da
		j = z
		k = b
		l = d
		n = y
		o = v
		p = db
		q = t
		r = 5
		goto a
	}
	goto aO
aP:
	bi = aC
	goto aQ
aR:
	bj = 0
	kp = m.G1
	if kp == 2 {
		goto en
	}
	Z = bj
	dd = bj
	de = bj
eo:
	kx = m.G1
	if kx == 2 {
		goto ep
	}
	df = bj
eq:
	kE = m.G1
	eS = 0
	if base.B2i32(kE == eS)|base.B2i32(df == eS) != 0 {
		goto er
	}
	aa = de
es:
	kH = m.G1
	if kH == 0 {
		goto et
	}
	dg = dd
eu:
	kI = m.G1
	if kI == 0 {
		goto ev
	}
	bk = Z
	e1 = dg
ew:
	kJ = m.G1
	if base.B2i32(kJ == 0)|base.B2i32(df == 1) != 0 {
		goto ex
	}
	e2 = bk
ey:
	kM = m.G1
	if kM == 0 {
		goto ez
	}
A:
	kN = m.G1
	if kN == 0 {
		goto eA
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	kX = m.G1
	if kX == 1 {
		g = bi
		h = e
		i = ah
		j = z
		k = b
		l = d
		n = y
		o = v
		p = s
		q = t
		r = 6
		goto a
	}
	aD = e7
	goto aS
en:
	kq = m.G2
	kr = m.G2
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	*(*int32)(unsafe.Add(a, uint32(kq))) = ks - 12
	kt = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(kt)))
	ku = *(*int32)(unsafe.Add(a, uint32(dc)))
	kv = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	kw = *(*int32)(unsafe.Add(a, uint32(dc)+8))
	Z = ku
	dd = kv
	de = kw
	goto eo
C:
	kO = m.G2
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = e6
	kQ = m.G2
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	*(*int32)(unsafe.Add(a, uint32(kQ))) = kS + 4
	kT = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = e3
	*(*int32)(unsafe.Add(a, uint32(dj)+4)) = e4
	*(*int32)(unsafe.Add(a, uint32(dj)+8)) = e5
	kU = m.G2
	kV = m.G2
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(kU))) = kW + 12
	e7 = 0
	goto B
ep:
	ky = m.G2
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(ky))) = kA - 4
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	df = kD
	goto eq
er:
	m.StepsLeft = c - 1
	kF = Fn4592(m, 16)
	a = m.M
	c = m.StepsLeft
	kG = m.G1
	if kG == 1 {
		e3 = Z
		e4 = dd
		e5 = de
		e6 = 0
		goto C
	}
	aa = kF
	goto es
et:
	hS = 0
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = hS
	*(*int64)(unsafe.Add(a, uint32(aa))) = hS
	dg = base.B2i32(Z <= 0)
	goto eu
ev:
	if dg != 0 {
		goto A
	}
	dh = 2
	eT = 3
	eU = int32(uint32(Z) >> (uint(eT) % 32))
	eV = eU | int32(uint32(int32(uint32(Z)>>(uint(dh)%32))|Z|eU)>>(uint(dh)%32))
	eW = 4
	eX = eV | int32(uint32(eV)>>(uint(eW)%32))
	eY = eX | int32(uint32(eX)>>8)
	eZ = int32(uint32(eY) >> 16)
	e0 = (eY|eZ)<<(uint(dh)%32) + eW
	*(*int32)(unsafe.Add(a, uint32(aa))) = e0
	bk = e0 << (uint(eT) % 32)
	e1 = eZ
	goto ew
ex:
	di = 1
	m.StepsLeft = c - 1
	kK = Fn4475(m, di, bk)
	a = m.M
	c = m.StepsLeft
	kL = m.G1
	if kL == di {
		e3 = bk
		e4 = e1
		e5 = aa
		e6 = di
		goto C
	}
	e2 = kK
	goto ey
ez:
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = e2
	goto A
eA:
	e7 = aa
	goto B
aT:
	*(*int32)(unsafe.Add(a, uint32(bi))) = aD
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	dk = base.B2i32(kZ&1 == 0)
	goto aU
aV:
	if dk == 0 {
		goto eB
	}
eC:
	do = aD
	aG = z
	ak = y
	bv = b + 16
	goto p
eD:
	dl = e8
	goto aW
eB:
	e8 = *(*int32)(unsafe.Add(a, uint32(b+96)))
	if e8 != 0 {
		goto eD
	}
	goto eC
aX:
	dm = 0
	k2 = m.G1
	if k2 == 2 {
		goto eE
	}
	fa = dm
	fb = dm
eF:
	k9 = m.G1
	if k9 == 2 {
		goto eG
	}
	fc = dm
eH:
	lg = m.G1
	if lg == 0 {
		goto eI
	}
	bl = fa
	bm = fb
eJ:
	lj = m.G1
	if lj == 0 {
		goto eK
	}
	bn = bl
eL:
	ll = m.G1
	ff = 0
	if base.B2i32(ll == ff)|base.B2i32(fc == ff) != 0 {
		goto eM
	}
	fg = bn
eN:
	dn = fg
D:
	lo = m.G1
	if lo == 0 {
		goto eO
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	ly = m.G1
	if ly == 1 {
		g = dl
		h = e
		i = aD
		j = z
		k = b
		l = d
		n = y
		o = v
		p = s
		q = t
		r = 7
		goto a
	}
	G = fi
	goto aY
eE:
	k3 = m.G2
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(k3))) = k5 - 8
	k6 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(k6)))
	k7 = *(*int32)(unsafe.Add(a, uint32(e9)))
	k8 = *(*int32)(unsafe.Add(a, uint32(e9)+4))
	fa = k7
	fb = k8
	goto eF
eP:
	lp = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(lq))) = 0
	lr = m.G2
	ls = m.G2
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(lr))) = lt + 4
	lu = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = bn
	*(*int32)(unsafe.Add(a, uint32(fh)+4)) = bm
	lv = m.G2
	lw = m.G2
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	*(*int32)(unsafe.Add(a, uint32(lv))) = lx + 8
	fi = 0
	goto E
eG:
	la = m.G2
	lb = m.G2
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(la))) = lc - 4
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	fc = lf
	goto eH
eI:
	lh = m.G0
	fd = lh - 16
	m.G0 = fd
	li = *(*int32)(unsafe.Add(a, _consts[55]))
	bl = li
	bm = fd
	goto eJ
eK:
	if bl == 0 {
		goto eQ
	}
	lk = *(*int32)(unsafe.Add(a, _consts[56]))
	if lk == 0 {
		dn = bl
		goto D
	}
	fe = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = fe
	bn = fe
	goto eL
eQ:
	dn = 18709248
	goto D
eM:
	m.StepsLeft = c - 1
	lm = Fn8865(m, bn)
	a = m.M
	c = m.StepsLeft
	ln = m.G1
	if ln == 1 {
		goto eP
	}
	fg = lm
	goto eN
eO:
	m.G0 = bm + 16
	fi = dn
	goto E
aZ:
	if G == 0 {
		goto F
	}
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(G+72))))
	if lA != 0 {
		goto F
	}
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(G+73))))
	if lB == 0 {
		do = G
		aG = z
		ak = y
		bv = b + 16
		goto p
	}
F:
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	fj = 0
	ai = fj
	bo = base.B2i32(lC&1 == fj)
	goto a0
a1:
	if bo != 0 {
		aj = ai
		bs = G
		bt = bo
		bu = y
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b+96)))
	lE = base.B2i32(bp == 0)
	if bp == 0 {
		aj = ai
		bs = G
		bt = bp
		bu = lE
		goto g
	}
	lF = *(*int32)(unsafe.Add(a, uint32(G)))
	bq = lF
	aE = bp
	aF = u + 4
	goto a2
a3:
	m.StepsLeft = c - 1
	lH = Fn7464(m, aE, bq, aF)
	a = m.M
	c = m.StepsLeft
	lI = m.G1
	if lI == 1 {
		g = ai
		h = e
		i = bq
		j = aE
		k = b
		l = d
		n = aF
		o = v
		p = s
		q = t
		r = 8
		goto a
	}
	br = lH
	goto a4
a5:
	fk = base.B2i32(br == 0)
	if br == 0 {
		aj = ai
		bs = fk
		bt = aE
		bu = aF
		goto g
	}
	lK = *(*int32)(unsafe.Add(a, uint32(u)+4))
	fl = lK
	fm = fk
	goto a6
a7:
	fp = bs
	fq = aj
	goto ba
a8:
	fo = aj
	goto a9
bb:
	fr = *(*int32)(unsafe.Add(a, uint32(bv+44)))
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(fr)+2)))
	D = fr
	bw = base.B2i32(lN&1 == 0)
	goto bc
bd:
	if bw == 0 {
		goto eR
	}
	fs = bw
eS:
	ab = fs
	U = aG
	I = ak
	x = v
	bH = D + 16
	goto q
eT:
	dq = dp
	goto be
eR:
	dp = *(*int32)(unsafe.Add(a, uint32(D+96)))
	if dp != 0 {
		goto eT
	}
	fs = dp
	goto eS
bf:
	dr = 0
	lQ = m.G1
	if lQ == 2 {
		goto eU
	}
	fu = dr
	fv = dr
eV:
	lX = m.G1
	if lX == 2 {
		goto eW
	}
	fw = dr
eX:
	l6 = m.G1
	if l6 == 0 {
		goto eY
	}
	bx = fu
	by = fv
eZ:
	l9 = m.G1
	if l9 == 0 {
		goto e0
	}
	bz = bx
e1:
	mb = m.G1
	fz = 0
	if base.B2i32(mb == fz)|base.B2i32(fw == fz) != 0 {
		goto e2
	}
	fA = bz
e3:
	ds = fA
G:
	me = m.G1
	if me == 0 {
		goto e4
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	mo = m.G1
	if mo == 1 {
		g = D
		h = e
		i = dq
		j = aG
		k = b
		l = d
		n = ak
		o = v
		p = s
		q = t
		r = 9
		goto a
	}
	H = fC
	goto bg
eU:
	lR = m.G2
	lS = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(lR))) = lT - 8
	lU = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(lU)))
	lV = *(*int32)(unsafe.Add(a, uint32(ft)))
	lW = *(*int32)(unsafe.Add(a, uint32(ft)+4))
	fu = lV
	fv = lW
	goto eV
e5:
	mf = m.G2
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	*(*int32)(unsafe.Add(a, uint32(mg))) = 0
	mh = m.G2
	mi = m.G2
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	*(*int32)(unsafe.Add(a, uint32(mh))) = mj + 4
	mk = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(mk)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = bz
	*(*int32)(unsafe.Add(a, uint32(fB)+4)) = by
	ml = m.G2
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = mn + 8
	fC = 0
	goto H
eW:
	lY = m.G2
	lZ = m.G2
	l2 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	*(*int32)(unsafe.Add(a, uint32(lY))) = l2 - 4
	l3 = m.G2
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	fw = l5
	goto eX
eY:
	l7 = m.G0
	fx = l7 - 16
	m.G0 = fx
	l8 = *(*int32)(unsafe.Add(a, _consts[55]))
	bx = l8
	by = fx
	goto eZ
e0:
	if bx == 0 {
		goto e6
	}
	ma = *(*int32)(unsafe.Add(a, _consts[56]))
	if ma == 0 {
		ds = bx
		goto G
	}
	fy = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = fy
	bz = fy
	goto e1
e6:
	ds = 18709248
	goto G
e2:
	m.StepsLeft = c - 1
	mc = Fn8865(m, bz)
	a = m.M
	c = m.StepsLeft
	md = m.G1
	if md == 1 {
		goto e5
	}
	fA = mc
	goto e3
e4:
	m.G0 = by + 16
	fC = ds
	goto H
bh:
	if H == 0 {
		goto I
	}
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(H+72))))
	if mq != 0 {
		goto I
	}
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(H+73))))
	if fD == 0 {
		ab = fD
		U = H
		I = ak
		x = v
		bH = D + 16
		goto q
	}
I:
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(D)+2)))
	fE = 0
	al = fE
	bA = base.B2i32(mr&1 == fE)
	goto bi
bj:
	if bA != 0 {
		am = al
		bE = H
		bF = bA
		bG = v
		goto h
	}
	bB = *(*int32)(unsafe.Add(a, uint32(D+96)))
	mt = base.B2i32(bB == 0)
	if bB == 0 {
		am = al
		bE = H
		bF = bB
		bG = mt
		goto h
	}
	mu = *(*int32)(unsafe.Add(a, uint32(H)))
	bC = mu
	aH = bB
	aI = u + 4
	goto bk
bl:
	m.StepsLeft = c - 1
	mw = Fn7464(m, aH, bC, aI)
	a = m.M
	c = m.StepsLeft
	mx = m.G1
	if mx == 1 {
		g = D
		h = e
		i = al
		j = bC
		k = b
		l = d
		n = aH
		o = aI
		p = s
		q = t
		r = 10
		goto a
	}
	bD = mw
	goto bm
bn:
	fF = base.B2i32(bD == 0)
	if bD == 0 {
		am = al
		bE = fF
		bF = aH
		bG = aI
		goto h
	}
	mz = *(*int32)(unsafe.Add(a, uint32(u)+4))
	fG = mz
	fH = fF
	goto bo
bp:
	fI = am
	goto bq
br:
	fJ = D
	goto bs
bt:
	mC = *(*int32)(unsafe.Add(a, uint32(bH+4)))
	bI = mC
	goto bu
bv:
	m.StepsLeft = c - 1
	mE = Fn3403(m, d, bI, 0)
	a = m.M
	c = m.StepsLeft
	mF = m.G1
	if mF == 1 {
		g = bI
		h = e
		i = ab
		j = U
		k = b
		l = d
		n = I
		o = x
		p = s
		q = t
		r = 11
		goto a
	}
	dt = mE
	goto bw
bx:
	m.StepsLeft = c - 1
	Fn8577(m, d, b)
	a = m.M
	c = m.StepsLeft
	mH = m.G1
	if mH == 1 {
		g = dt
		h = e
		i = ab
		j = U
		k = b
		l = d
		n = I
		o = x
		p = s
		q = t
		r = 12
		goto a
	}
	goto by
bz:
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	du = base.B2i32(mJ&1 == 0)
	goto bA
bB:
	if du == 0 {
		goto e7
	}
e8:
	aL = ab
	aM = U
	V = I
	bT = b + 16
	goto r
e9:
	dv = fK
	goto bC
e7:
	fK = *(*int32)(unsafe.Add(a, uint32(b+96)))
	if fK != 0 {
		goto e9
	}
	goto e8
bD:
	dw = 0
	mM = m.G1
	if mM == 2 {
		goto fa
	}
	fM = dw
	fN = dw
fb:
	mT = m.G1
	if mT == 2 {
		goto fc
	}
	fO = dw
fd:
	m0 = m.G1
	if m0 == 0 {
		goto fe
	}
	bJ = fM
	bK = fN
ff:
	m3 = m.G1
	if m3 == 0 {
		goto fg
	}
	bL = bJ
fh:
	m5 = m.G1
	fR = 0
	if base.B2i32(m5 == fR)|base.B2i32(fO == fR) != 0 {
		goto fi
	}
	fS = bL
fj:
	dx = fS
J:
	m8 = m.G1
	if m8 == 0 {
		goto fk
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	ni = m.G1
	if ni == 1 {
		g = dv
		h = e
		i = ab
		j = U
		k = b
		l = d
		n = I
		o = x
		p = s
		q = t
		r = 13
		goto a
	}
	J = fU
	goto bE
fa:
	mN = m.G2
	mO = m.G2
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	*(*int32)(unsafe.Add(a, uint32(mN))) = mP - 8
	mQ = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(mQ)))
	mR = *(*int32)(unsafe.Add(a, uint32(fL)))
	mS = *(*int32)(unsafe.Add(a, uint32(fL)+4))
	fM = mR
	fN = mS
	goto fb
fl:
	m9 = m.G2
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	*(*int32)(unsafe.Add(a, uint32(na))) = 0
	nb = m.G2
	nc = m.G2
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	*(*int32)(unsafe.Add(a, uint32(nb))) = nd + 4
	ne = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(ne)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = bL
	*(*int32)(unsafe.Add(a, uint32(fT)+4)) = bK
	nf = m.G2
	ng = m.G2
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	*(*int32)(unsafe.Add(a, uint32(nf))) = nh + 8
	fU = 0
	goto K
fc:
	mU = m.G2
	mV = m.G2
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	*(*int32)(unsafe.Add(a, uint32(mU))) = mW - 4
	mX = m.G2
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	fO = mZ
	goto fd
fe:
	m1 = m.G0
	fP = m1 - 16
	m.G0 = fP
	m2 = *(*int32)(unsafe.Add(a, _consts[55]))
	bJ = m2
	bK = fP
	goto ff
fg:
	if bJ == 0 {
		goto fm
	}
	m4 = *(*int32)(unsafe.Add(a, _consts[56]))
	if m4 == 0 {
		dx = bJ
		goto J
	}
	fQ = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = fQ
	bL = fQ
	goto fh
fm:
	dx = 18709248
	goto J
fi:
	m.StepsLeft = c - 1
	m6 = Fn8865(m, bL)
	a = m.M
	c = m.StepsLeft
	m7 = m.G1
	if m7 == 1 {
		goto fl
	}
	fS = m6
	goto fj
fk:
	m.G0 = bK + 16
	fU = dx
	goto K
bF:
	if J == 0 {
		goto L
	}
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(J+72))))
	if nk != 0 {
		goto L
	}
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(J+73))))
	if nl == 0 {
		aL = J
		aM = U
		V = I
		bT = b + 16
		goto r
	}
L:
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	fV = 0
	an = fV
	bM = base.B2i32(nm&1 == fV)
	goto bG
bH:
	if bM != 0 {
		ao = an
		bQ = J
		bR = bM
		bS = I
		goto i
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b+96)))
	no = base.B2i32(bN == 0)
	if bN == 0 {
		ao = an
		bQ = J
		bR = bN
		bS = no
		goto i
	}
	np = *(*int32)(unsafe.Add(a, uint32(J)))
	bO = np
	aJ = bN
	aK = u + 4
	goto bI
bJ:
	m.StepsLeft = c - 1
	nr = Fn7464(m, aJ, bO, aK)
	a = m.M
	c = m.StepsLeft
	ns = m.G1
	if ns == 1 {
		g = an
		h = e
		i = bO
		j = aJ
		k = b
		l = d
		n = aK
		o = x
		p = s
		q = t
		r = 14
		goto a
	}
	bP = nr
	goto bK
bL:
	fW = base.B2i32(bP == 0)
	if bP == 0 {
		ao = an
		bQ = fW
		bR = aJ
		bS = aK
		goto i
	}
	nu = *(*int32)(unsafe.Add(a, uint32(u)+4))
	fX = nu
	fY = fW
	goto bM
bN:
	f1 = bQ
	f2 = ao
	goto bQ
bO:
	f0 = ao
	goto bP
bR:
	nx = *(*int32)(unsafe.Add(a, uint32(bT+20)))
	bU = base.B2i32(nx == 0)
	goto bS
bT:
	if bU != 0 {
		hh = bU
		at = aL
		af = aM
		O = V
		P = x
		Q = t
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = d
	nz = *(*int32)(unsafe.Add(a, _consts[57]))
	bV = nz
	goto bU
bV:
	f3 = nA
	goto bW
bX:
	nB = m.G1
	if base.B2i32(nB == 0)|base.B2i32(f == 15) != 0 {
		goto fn
	}
fo:
	goto bY
fn:
	aN = 0
	nC = m.G1
	if nC == 2 {
		goto fp
	}
	bX = u
	f4 = aN
	f5 = aN
	f6 = aN
fq:
	nL = m.G1
	if nL == 2 {
		goto fr
	}
	f7 = aN
fs:
	nS = m.G1
	if nS == 0 {
		goto ft
	}
	gd = aN
	bZ = f4
	ge = f5
	b0 = f6
fu:
	nW = m.G1
	if nW == 0 {
		goto fv
	}
	dA = ge
fw:
	nZ = m.G1
	gl = 0
	if base.B2i32(nZ == gl)|base.B2i32(f7 == gl) != 0 {
		goto fx
	}
M:
	n1 = m.G1
	if n1 == 0 {
		goto fy
	}
N:
	ob = m.G1
	if ob == 1 {
		g = bV
		h = e
		i = aL
		j = aM
		k = b
		l = d
		n = V
		o = x
		p = s
		q = t
		r = 15
		goto a
	}
	goto fo
fp:
	nD = m.G2
	nE = m.G2
	nF = *(*int32)(unsafe.Add(a, uint32(nE)))
	*(*int32)(unsafe.Add(a, uint32(nD))) = nF - 16
	nG = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(nG)))
	nH = *(*int32)(unsafe.Add(a, uint32(bW)))
	nI = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	nJ = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	nK = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	bX = nH
	f4 = nK
	f5 = nI
	f6 = nJ
	goto fq
fz:
	n2 = m.G2
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	*(*int32)(unsafe.Add(a, uint32(n3))) = 0
	n4 = m.G2
	n5 = m.G2
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	*(*int32)(unsafe.Add(a, uint32(n4))) = n6 + 4
	n7 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(n7)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = bX
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = dA
	*(*int32)(unsafe.Add(a, uint32(b1)+8)) = b0
	*(*int32)(unsafe.Add(a, uint32(b1)+12)) = bZ
	n8 = m.G2
	n9 = m.G2
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	*(*int32)(unsafe.Add(a, uint32(n8))) = oa + 16
	goto N
fr:
	nM = m.G2
	nN = m.G2
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	*(*int32)(unsafe.Add(a, uint32(nM))) = nO - 4
	nP = m.G2
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	f7 = nR
	goto fs
ft:
	nT = m.G0
	dy = nT - 16
	m.G0 = dy
	f8 = *(*int32)(unsafe.Add(a, _consts[58]))
	f9 = *(*int32)(unsafe.Add(a, _consts[57]))
	if f9 != 0 {
		bY = f9
		goto O
	}
	ga = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(dy)+8)) = ga
	gb = 0
	gc = *(*int32)(unsafe.Add(a, uint32(ga+28)))
	if gc == gb {
		bY = gb
		goto O
	}
	nU = *(*int32)(unsafe.Add(a, uint32(gc+12)))
	bY = nU
O:
	nV = *(*int32)(unsafe.Add(a, uint32(f8+44)))
	gd = base.B2i32(bY != nV)
	bZ = dy
	ge = bY
	b0 = f8
	goto fu
fv:
	if gd == 0 {
		goto fA
	}
	gh = *(*int32)(unsafe.Add(a, _consts[57]))
	if gh != 0 {
		dz = gh
		goto P
	}
	gi = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bZ)+12)) = gi
	gj = 0
	gk = *(*int32)(unsafe.Add(a, uint32(gi+28)))
	if gk == gj {
		dz = gj
		goto P
	}
	nY = *(*int32)(unsafe.Add(a, uint32(gk+12)))
	dz = nY
P:
	dA = dz
	goto fw
fA:
	gf = b0 + 48
	nX = *(*int32)(unsafe.Add(a, uint32(gf)))
	gg = nX + 1
	*(*int32)(unsafe.Add(a, uint32(gf))) = gg
	*(*int32)(unsafe.Add(a, uint32(bX))) = gg
	goto M
fx:
	m.StepsLeft = c - 1
	Fn9086(m, dA, b0, bX)
	a = m.M
	c = m.StepsLeft
	n0 = m.G1
	if n0 == 1 {
		goto fz
	}
	goto M
fy:
	m.G0 = bZ + 16
	goto N
bZ:
	od = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	gm = b + 16
	w = gm
	dB = gm
	b2 = base.B2i32(od&1 == 0)
	goto b0
b1:
	if b2 != 0 {
		aQ = dB
		aR = b2
		W = V
		L = x
		goto k
	}
	gn = *(*int32)(unsafe.Add(a, uint32(b+96)))
	gp = base.B2i32(gn == 0)
	if gn == 0 {
		aQ = w
		aR = gp
		W = V
		L = x
		goto k
	}
	dC = w
	dD = gp
	goto b2
b3:
	dE = 0
	og = m.G1
	if og == 2 {
		goto fB
	}
	gr = dE
	gs = dE
fC:
	on = m.G1
	if on == 2 {
		goto fD
	}
	gt = dE
fE:
	ou = m.G1
	if ou == 0 {
		goto fF
	}
	b3 = gr
	b4 = gs
fG:
	ox = m.G1
	if ox == 0 {
		goto fH
	}
	b5 = b3
fI:
	oz = m.G1
	gw = 0
	if base.B2i32(oz == gw)|base.B2i32(gt == gw) != 0 {
		goto fJ
	}
	gx = b5
fK:
	dF = gx
Q:
	oC = m.G1
	if oC == 0 {
		goto fL
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	oM = m.G1
	if oM == 1 {
		g = w
		h = e
		i = dC
		j = dD
		k = b
		l = d
		n = V
		o = x
		p = s
		q = t
		r = 16
		goto a
	}
	K = gz
	goto b4
fB:
	oh = m.G2
	oi = m.G2
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	*(*int32)(unsafe.Add(a, uint32(oh))) = oj - 8
	ok = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(ok)))
	ol = *(*int32)(unsafe.Add(a, uint32(gq)))
	om = *(*int32)(unsafe.Add(a, uint32(gq)+4))
	gr = ol
	gs = om
	goto fC
fM:
	oD = m.G2
	oE = *(*int32)(unsafe.Add(a, uint32(oD)))
	*(*int32)(unsafe.Add(a, uint32(oE))) = 0
	oF = m.G2
	oG = m.G2
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	*(*int32)(unsafe.Add(a, uint32(oF))) = oH + 4
	oI = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(oI)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = b5
	*(*int32)(unsafe.Add(a, uint32(gy)+4)) = b4
	oJ = m.G2
	oK = m.G2
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	*(*int32)(unsafe.Add(a, uint32(oJ))) = oL + 8
	gz = 0
	goto R
fD:
	oo = m.G2
	op = m.G2
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	*(*int32)(unsafe.Add(a, uint32(oo))) = oq - 4
	or = m.G2
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	gt = ot
	goto fE
fF:
	ov = m.G0
	gu = ov - 16
	m.G0 = gu
	ow = *(*int32)(unsafe.Add(a, _consts[55]))
	b3 = ow
	b4 = gu
	goto fG
fH:
	if b3 == 0 {
		goto fN
	}
	oy = *(*int32)(unsafe.Add(a, _consts[56]))
	if oy == 0 {
		dF = b3
		goto Q
	}
	gv = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b4)+12)) = gv
	b5 = gv
	goto fI
fN:
	dF = 18709248
	goto Q
fJ:
	m.StepsLeft = c - 1
	oA = Fn8865(m, b5)
	a = m.M
	c = m.StepsLeft
	oB = m.G1
	if oB == 1 {
		goto fM
	}
	gx = oA
	goto fK
fL:
	m.G0 = b4 + 16
	gz = dF
	goto R
b5:
	if K == 0 {
		goto S
	}
	oO = int32(*(*uint8)(unsafe.Add(a, uint32(K+72))))
	if oO != 0 {
		goto S
	}
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(K+73))))
	oP = base.B2i32(gA != 1)
	if gA != 1 {
		aQ = w
		aR = K
		W = oP
		L = x
		goto k
	}
S:
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	gB = 0
	ap = gB
	b6 = base.B2i32(oQ&1 == gB)
	goto b6
b7:
	if b6 != 0 {
		aq = ap
		ca = K
		cb = b6
		cc = x
		goto j
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b+96)))
	oS = base.B2i32(b7 == 0)
	if b7 == 0 {
		aq = ap
		ca = K
		cb = b7
		cc = oS
		goto j
	}
	oT = *(*int32)(unsafe.Add(a, uint32(K)))
	b8 = oT
	aO = b7
	aP = u + 12
	goto b8
b9:
	m.StepsLeft = c - 1
	oV = Fn7464(m, aO, b8, aP)
	a = m.M
	c = m.StepsLeft
	oW = m.G1
	if oW == 1 {
		g = w
		h = e
		i = ap
		j = b8
		k = b
		l = d
		n = aO
		o = aP
		p = s
		q = t
		r = 17
		goto a
	}
	b9 = oV
	goto ca
cb:
	gC = base.B2i32(b9 == 0)
	if b9 == 0 {
		aq = ap
		ca = gC
		cb = aO
		cc = aP
		goto j
	}
	oY = *(*int32)(unsafe.Add(a, uint32(u)+12))
	gD = oY
	gE = gC
	goto cc
cd:
	gF = aq
	goto ce
cf:
	gG = aq
	goto cg
ch:
	o1 = *(*int32)(unsafe.Add(a, uint32(aQ+20)))
	o2 = *(*int32)(unsafe.Add(a, uint32(o1+4)))
	cd = o2
	goto ci
cj:
	dG = 0
	o4 = m.G1
	if o4 == 2 {
		goto fO
	}
	ac = cd
	dI = dG
	dJ = dG
fP:
	pc = m.G1
	if pc == 2 {
		goto fQ
	}
	dK = dG
fR:
	pj = m.G1
	gH = 0
	if base.B2i32(pj == gH)|base.B2i32(dK == gH) != 0 {
		goto fS
	}
	ad = dJ
fT:
	pm = m.G1
	if pm == 0 {
		goto fU
	}
	dL = dI
fV:
	pn = m.G1
	if pn == 0 {
		goto fW
	}
	ce = ac
	gQ = dL
fX:
	po = m.G1
	if base.B2i32(po == 0)|base.B2i32(dK == 1) != 0 {
		goto fY
	}
	gR = ce
fZ:
	pr = m.G1
	if pr == 0 {
		goto f0
	}
T:
	ps = m.G1
	if ps == 0 {
		goto f1
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	pC = m.G1
	if pC == 1 {
		g = w
		h = e
		i = cd
		j = aR
		k = b
		l = d
		n = W
		o = L
		p = s
		q = t
		r = 18
		goto a
	}
	ae = gW
	goto ck
fO:
	o5 = m.G2
	o6 = m.G2
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	*(*int32)(unsafe.Add(a, uint32(o5))) = o7 - 12
	o8 = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(o8)))
	o9 = *(*int32)(unsafe.Add(a, uint32(dH)))
	pa = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	pb = *(*int32)(unsafe.Add(a, uint32(dH)+8))
	ac = o9
	dI = pa
	dJ = pb
	goto fP
V:
	pt = m.G2
	pu = *(*int32)(unsafe.Add(a, uint32(pt)))
	*(*int32)(unsafe.Add(a, uint32(pu))) = gV
	pv = m.G2
	pw = m.G2
	px = *(*int32)(unsafe.Add(a, uint32(pw)))
	*(*int32)(unsafe.Add(a, uint32(pv))) = px + 4
	py = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(py)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = gS
	*(*int32)(unsafe.Add(a, uint32(dO)+4)) = gT
	*(*int32)(unsafe.Add(a, uint32(dO)+8)) = gU
	pz = m.G2
	pA = m.G2
	pB = *(*int32)(unsafe.Add(a, uint32(pA)))
	*(*int32)(unsafe.Add(a, uint32(pz))) = pB + 12
	gW = 0
	goto U
fQ:
	pd = m.G2
	pe = m.G2
	pf = *(*int32)(unsafe.Add(a, uint32(pe)))
	*(*int32)(unsafe.Add(a, uint32(pd))) = pf - 4
	pg = m.G2
	ph = *(*int32)(unsafe.Add(a, uint32(pg)))
	pi = *(*int32)(unsafe.Add(a, uint32(ph)))
	dK = pi
	goto fR
fS:
	m.StepsLeft = c - 1
	pk = Fn4592(m, 16)
	a = m.M
	c = m.StepsLeft
	pl = m.G1
	if pl == 1 {
		gS = ac
		gT = dI
		gU = dJ
		gV = 0
		goto V
	}
	ad = pk
	goto fT
fU:
	hT = 0
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = hT
	*(*int64)(unsafe.Add(a, uint32(ad))) = hT
	dL = base.B2i32(ac <= 0)
	goto fV
fW:
	if dL != 0 {
		goto T
	}
	dM = 2
	gI = 3
	gJ = int32(uint32(ac) >> (uint(gI) % 32))
	gK = gJ | int32(uint32(int32(uint32(ac)>>(uint(dM)%32))|ac|gJ)>>(uint(dM)%32))
	gL = 4
	gM = gK | int32(uint32(gK)>>(uint(gL)%32))
	gN = gM | int32(uint32(gM)>>8)
	gO = int32(uint32(gN) >> 16)
	gP = (gN|gO)<<(uint(dM)%32) + gL
	*(*int32)(unsafe.Add(a, uint32(ad))) = gP
	ce = gP << (uint(gI) % 32)
	gQ = gO
	goto fX
fY:
	dN = 1
	m.StepsLeft = c - 1
	pp = Fn4475(m, dN, ce)
	a = m.M
	c = m.StepsLeft
	pq = m.G1
	if pq == dN {
		gS = ce
		gT = gQ
		gU = ad
		gV = dN
		goto V
	}
	gR = pp
	goto fZ
f0:
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = gR
	goto T
f1:
	gW = ad
	goto U
cl:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = ae
	pE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	cf = base.B2i32(pE&1 == 0)
	goto cm
cn:
	if cf != 0 {
		aU = w
		cp = cf
		aV = W
		aW = L
		aX = t
		goto m
	}
	gX = *(*int32)(unsafe.Add(a, uint32(b+96)))
	gY = base.B2i32(gX == 0)
	if gX == 0 {
		aU = w
		cp = gY
		aV = W
		aW = L
		aX = t
		goto m
	}
	dP = gY
	goto co
cp:
	dQ = 0
	pH = m.G1
	if pH == 2 {
		goto f2
	}
	g0 = dQ
	g1 = dQ
f3:
	pO = m.G1
	if pO == 2 {
		goto f4
	}
	g2 = dQ
f5:
	pV = m.G1
	if pV == 0 {
		goto f6
	}
	cg = g0
	ch = g1
f7:
	pY = m.G1
	if pY == 0 {
		goto f8
	}
	ci = cg
f9:
	p0 = m.G1
	g5 = 0
	if base.B2i32(p0 == g5)|base.B2i32(g2 == g5) != 0 {
		goto ga
	}
	g6 = ci
gb:
	dR = g6
W:
	p3 = m.G1
	if p3 == 0 {
		goto gc
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	qd = m.G1
	if qd == 1 {
		g = w
		h = e
		i = ae
		j = dP
		k = b
		l = d
		n = W
		o = L
		p = s
		q = t
		r = 19
		goto a
	}
	N = g8
	goto cq
f2:
	pI = m.G2
	pJ = m.G2
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)))
	*(*int32)(unsafe.Add(a, uint32(pI))) = pK - 8
	pL = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(pL)))
	pM = *(*int32)(unsafe.Add(a, uint32(gZ)))
	pN = *(*int32)(unsafe.Add(a, uint32(gZ)+4))
	g0 = pM
	g1 = pN
	goto f3
gd:
	p4 = m.G2
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)))
	*(*int32)(unsafe.Add(a, uint32(p5))) = 0
	p6 = m.G2
	p7 = m.G2
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)))
	*(*int32)(unsafe.Add(a, uint32(p6))) = p8 + 4
	p9 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(p9)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = ci
	*(*int32)(unsafe.Add(a, uint32(g7)+4)) = ch
	qa = m.G2
	qb = m.G2
	qc = *(*int32)(unsafe.Add(a, uint32(qb)))
	*(*int32)(unsafe.Add(a, uint32(qa))) = qc + 8
	g8 = 0
	goto X
f4:
	pP = m.G2
	pQ = m.G2
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)))
	*(*int32)(unsafe.Add(a, uint32(pP))) = pR - 4
	pS = m.G2
	pT = *(*int32)(unsafe.Add(a, uint32(pS)))
	pU = *(*int32)(unsafe.Add(a, uint32(pT)))
	g2 = pU
	goto f5
f6:
	pW = m.G0
	g3 = pW - 16
	m.G0 = g3
	pX = *(*int32)(unsafe.Add(a, _consts[55]))
	cg = pX
	ch = g3
	goto f7
f8:
	if cg == 0 {
		goto ge
	}
	pZ = *(*int32)(unsafe.Add(a, _consts[56]))
	if pZ == 0 {
		dR = cg
		goto W
	}
	g4 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ch)+12)) = g4
	ci = g4
	goto f9
ge:
	dR = 18709248
	goto W
ga:
	m.StepsLeft = c - 1
	p1 = Fn8865(m, ci)
	a = m.M
	c = m.StepsLeft
	p2 = m.G1
	if p2 == 1 {
		goto gd
	}
	g6 = p1
	goto gb
gc:
	m.G0 = ch + 16
	g8 = dR
	goto X
cr:
	if N == 0 {
		goto Y
	}
	qf = int32(*(*uint8)(unsafe.Add(a, uint32(N+72))))
	if qf != 0 {
		goto Y
	}
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(N+73))))
	qg = base.B2i32(g9 != 1)
	if g9 != 1 {
		aU = w
		cp = qg
		aV = N
		aW = L
		aX = t
		goto m
	}
Y:
	qh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	ha = 0
	ar = ha
	cj = base.B2i32(qh&1 == ha)
	goto cs
ct:
	if cj != 0 {
		as = ar
		cm = N
		cn = cj
		co = t
		goto l
	}
	dS = *(*int32)(unsafe.Add(a, uint32(b+96)))
	if dS == 0 {
		as = ar
		cm = N
		cn = dS
		co = t
		goto l
	}
	qj = *(*int32)(unsafe.Add(a, uint32(N)))
	ck = qj
	aS = dS
	aT = u + 12
	goto cu
cv:
	m.StepsLeft = c - 1
	ql = Fn7464(m, aS, ck, aT)
	a = m.M
	c = m.StepsLeft
	qm = m.G1
	if qm == 1 {
		g = w
		h = e
		i = ae
		j = ar
		k = b
		l = d
		n = ck
		o = aS
		p = s
		q = aT
		r = 20
		goto a
	}
	cl = ql
	goto cw
cx:
	if cl == 0 {
		as = ar
		cm = cl
		cn = aS
		co = aT
		goto l
	}
	qo = *(*int32)(unsafe.Add(a, uint32(u)+12))
	hb = qo
	goto cy
cz:
	hc = as
	goto cA
cB:
	hd = w
	goto cC
cD:
	qr = *(*int32)(unsafe.Add(a, uint32(aU+20)))
	cq = qr
	cr = u + 4
	goto cE
cF:
	m.StepsLeft = c - 1
	Fn7978(m, cq, 1820, cr)
	a = m.M
	c = m.StepsLeft
	qt = m.G1
	if qt == 1 {
		g = cq
		h = e
		i = ae
		j = cr
		k = b
		l = d
		n = aV
		o = aW
		p = s
		q = aX
		r = 21
		goto a
	}
	goto cG
cH:
	qv = *(*int32)(unsafe.Add(a, _consts[57]))
	if qv == 0 {
		goto gf
	}
gg:
	hf = d + 36
	*(*int32)(unsafe.Add(a, uint32(hf))) = ae
	hg = hf
	goto cI
gf:
	cs = *(*int32)(unsafe.Add(a, _consts[58]))
	qw = *(*int32)(unsafe.Add(a, uint32(cs+184)))
	qx = *(*int32)(unsafe.Add(a, uint32(cs+44)))
	if qw == qx {
	}
	dT = cs + 48
	qy = *(*int32)(unsafe.Add(a, uint32(dT)))
	he = qy - 1
	*(*int32)(unsafe.Add(a, uint32(dT))) = he
	*(*int32)(unsafe.Add(a, uint32(u))) = he
	qz = *(*int32)(unsafe.Add(a, uint32(dT)))
	if qz == 0 {
		goto gh
	}
gi:
	goto gg
gh:
	*(*int32)(unsafe.Add(a, uint32(cs+44))) = 0
	goto gi
cK:
	ct = hh
	goto cL
cM:
	if ct != 0 {
		aY = ct
		goto d
	}
	hi = *(*int32)(unsafe.Add(a, uint32(d)))
	qC = base.B2i32(hi&8223 != 8194)
	if hi&8223 != 8194 {
		aY = qC
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d+68))) = e
	qD = base.B2i32(e == 0)
	if e == 0 {
		aY = qD
		goto d
	}
	dU = e & 3
	if dU != 0 {
		aY = dU
		goto d
	}
	dV = dU
	goto cN
cO:
	m.StepsLeft = c - 1
	Fn4467(m, d, e)
	a = m.M
	c = m.StepsLeft
	qF = m.G1
	if qF == 1 {
		g = dV
		h = e
		i = at
		j = af
		k = b
		l = d
		n = O
		o = P
		p = s
		q = Q
		r = 22
		goto a
	}
	goto cP
cQ:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = d
	qH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	dW = base.B2i32(qH&1 == 0)
	goto cR
cS:
	if dW == 0 {
		goto gj
	}
gk:
	d0 = e
	ag = at
	S = af
	cE = b + 16
	goto s
gl:
	dX = hj
	goto cT
gj:
	hj = *(*int32)(unsafe.Add(a, uint32(b+96)))
	if hj != 0 {
		goto gl
	}
	goto gk
cU:
	dY = 0
	qK = m.G1
	if qK == 2 {
		goto gm
	}
	hl = dY
	hm = dY
gn:
	qR = m.G1
	if qR == 2 {
		goto gp
	}
	hn = dY
gq:
	qY = m.G1
	if qY == 0 {
		goto gr
	}
	cu = hl
	cv = hm
gs:
	q1 = m.G1
	if q1 == 0 {
		goto gt
	}
	cw = cu
gu:
	q3 = m.G1
	hq = 0
	if base.B2i32(q3 == hq)|base.B2i32(hn == hq) != 0 {
		goto gv
	}
	hr = cw
gw:
	dZ = hr
Z:
	q6 = m.G1
	if q6 == 0 {
		goto gx
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	rg = m.G1
	if rg == 1 {
		g = dX
		h = e
		i = at
		j = af
		k = b
		l = d
		n = O
		o = P
		p = s
		q = Q
		r = 23
		goto a
	}
	R = ht
	goto cV
gm:
	qL = m.G2
	qM = m.G2
	qN = *(*int32)(unsafe.Add(a, uint32(qM)))
	*(*int32)(unsafe.Add(a, uint32(qL))) = qN - 8
	qO = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(qO)))
	qP = *(*int32)(unsafe.Add(a, uint32(hk)))
	qQ = *(*int32)(unsafe.Add(a, uint32(hk)+4))
	hl = qP
	hm = qQ
	goto gn
gy:
	q7 = m.G2
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)))
	*(*int32)(unsafe.Add(a, uint32(q8))) = 0
	q9 = m.G2
	ra = m.G2
	rb = *(*int32)(unsafe.Add(a, uint32(ra)))
	*(*int32)(unsafe.Add(a, uint32(q9))) = rb + 4
	rc = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(rc)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = cw
	*(*int32)(unsafe.Add(a, uint32(hs)+4)) = cv
	rd = m.G2
	re = m.G2
	rf = *(*int32)(unsafe.Add(a, uint32(re)))
	*(*int32)(unsafe.Add(a, uint32(rd))) = rf + 8
	ht = 0
	goto aa
gp:
	qS = m.G2
	qT = m.G2
	qU = *(*int32)(unsafe.Add(a, uint32(qT)))
	*(*int32)(unsafe.Add(a, uint32(qS))) = qU - 4
	qV = m.G2
	qW = *(*int32)(unsafe.Add(a, uint32(qV)))
	qX = *(*int32)(unsafe.Add(a, uint32(qW)))
	hn = qX
	goto gq
gr:
	qZ = m.G0
	ho = qZ - 16
	m.G0 = ho
	q0 = *(*int32)(unsafe.Add(a, _consts[55]))
	cu = q0
	cv = ho
	goto gs
gt:
	if cu == 0 {
		goto gz
	}
	q2 = *(*int32)(unsafe.Add(a, _consts[56]))
	if q2 == 0 {
		dZ = cu
		goto Z
	}
	hp = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(cv)+12)) = hp
	cw = hp
	goto gu
gz:
	dZ = 18709248
	goto Z
gv:
	m.StepsLeft = c - 1
	q4 = Fn8865(m, cw)
	a = m.M
	c = m.StepsLeft
	q5 = m.G1
	if q5 == 1 {
		goto gy
	}
	hr = q4
	goto gw
gx:
	m.G0 = cv + 16
	ht = dZ
	goto aa
cW:
	if R == 0 {
		goto ab
	}
	ri = int32(*(*uint8)(unsafe.Add(a, uint32(R+72))))
	if ri != 0 {
		goto ab
	}
	rj = int32(*(*uint8)(unsafe.Add(a, uint32(R+73))))
	if rj == 0 {
		d0 = R
		ag = at
		S = af
		cE = b + 16
		goto s
	}
ab:
	rk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	hu = 0
	au = hu
	cx = base.B2i32(rk&1 == hu)
	goto cX
cY:
	if cx != 0 {
		av = au
		cB = R
		cC = cx
		cD = af
		goto n
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b+96)))
	rm = base.B2i32(cy == 0)
	if cy == 0 {
		av = au
		cB = R
		cC = cy
		cD = rm
		goto n
	}
	rn = *(*int32)(unsafe.Add(a, uint32(R)))
	cz = rn
	aZ = cy
	a0 = u + 4
	goto cZ
c0:
	m.StepsLeft = c - 1
	rp = Fn7464(m, aZ, cz, a0)
	a = m.M
	c = m.StepsLeft
	rq = m.G1
	if rq == 1 {
		g = au
		h = cz
		i = aZ
		j = a0
		k = b
		l = d
		n = O
		o = P
		p = s
		q = Q
		r = 24
		goto a
	}
	cA = rp
	goto c1
c2:
	hv = base.B2i32(cA == 0)
	if cA == 0 {
		av = au
		cB = hv
		cC = aZ
		cD = a0
		goto n
	}
	rs = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hw = rs
	hx = hv
	goto c3
c4:
	hA = cB
	hB = av
	goto c7
c5:
	hz = av
	goto c6
c8:
	rv = *(*int32)(unsafe.Add(a, uint32(cE+16)))
	cF = rv
	aw = u + 12
	goto c9
da:
	m.StepsLeft = c - 1
	Fn7978(m, cF, 1819, aw)
	a = m.M
	c = m.StepsLeft
	rx = m.G1
	if rx == 1 {
		g = cF
		h = aw
		i = ag
		j = S
		k = b
		l = d
		n = O
		o = P
		p = s
		q = Q
		r = 25
		goto a
	}
	goto db
dc:
	rz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	d1 = base.B2i32(rz&1 == 0)
	goto dd
de:
	if d1 == 0 {
		goto gA
	}
gB:
	cP = aw
	cQ = ag
	cR = S
	cS = b + 16
	goto t
gC:
	d2 = hC
	goto df
gA:
	hC = *(*int32)(unsafe.Add(a, uint32(b+96)))
	if hC != 0 {
		goto gC
	}
	goto gB
dg:
	d3 = 0
	rC = m.G1
	if rC == 2 {
		goto gD
	}
	hE = d3
	hF = d3
gE:
	rJ = m.G1
	if rJ == 2 {
		goto gF
	}
	hG = d3
gG:
	rQ = m.G1
	if rQ == 0 {
		goto gH
	}
	cG = hE
	cH = hF
gI:
	rT = m.G1
	if rT == 0 {
		goto gJ
	}
	cI = cG
gK:
	rV = m.G1
	hJ = 0
	if base.B2i32(rV == hJ)|base.B2i32(hG == hJ) != 0 {
		goto gL
	}
	hK = cI
gM:
	d4 = hK
ac:
	rY = m.G1
	if rY == 0 {
		goto gN
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	r8 = m.G1
	if r8 == 1 {
		g = d2
		h = aw
		i = ag
		j = S
		k = b
		l = d
		n = O
		o = P
		p = s
		q = Q
		r = 26
		goto a
	}
	T = hM
	goto dh
gD:
	rD = m.G2
	rE = m.G2
	rF = *(*int32)(unsafe.Add(a, uint32(rE)))
	*(*int32)(unsafe.Add(a, uint32(rD))) = rF - 8
	rG = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(rG)))
	rH = *(*int32)(unsafe.Add(a, uint32(hD)))
	rI = *(*int32)(unsafe.Add(a, uint32(hD)+4))
	hE = rH
	hF = rI
	goto gE
gO:
	rZ = m.G2
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)))
	*(*int32)(unsafe.Add(a, uint32(r0))) = 0
	r1 = m.G2
	r2 = m.G2
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)))
	*(*int32)(unsafe.Add(a, uint32(r1))) = r3 + 4
	r4 = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(r4)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = cI
	*(*int32)(unsafe.Add(a, uint32(hL)+4)) = cH
	r5 = m.G2
	r6 = m.G2
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)))
	*(*int32)(unsafe.Add(a, uint32(r5))) = r7 + 8
	hM = 0
	goto ad
gF:
	rK = m.G2
	rL = m.G2
	rM = *(*int32)(unsafe.Add(a, uint32(rL)))
	*(*int32)(unsafe.Add(a, uint32(rK))) = rM - 4
	rN = m.G2
	rO = *(*int32)(unsafe.Add(a, uint32(rN)))
	rP = *(*int32)(unsafe.Add(a, uint32(rO)))
	hG = rP
	goto gG
gH:
	rR = m.G0
	hH = rR - 16
	m.G0 = hH
	rS = *(*int32)(unsafe.Add(a, _consts[55]))
	cG = rS
	cH = hH
	goto gI
gJ:
	if cG == 0 {
		goto gP
	}
	rU = *(*int32)(unsafe.Add(a, _consts[56]))
	if rU == 0 {
		d4 = cG
		goto ac
	}
	hI = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(cH)+12)) = hI
	cI = hI
	goto gK
gP:
	d4 = 18709248
	goto ac
gL:
	m.StepsLeft = c - 1
	rW = Fn8865(m, cI)
	a = m.M
	c = m.StepsLeft
	rX = m.G1
	if rX == 1 {
		goto gO
	}
	hK = rW
	goto gM
gN:
	m.G0 = cH + 16
	hM = d4
	goto ad
di:
	if T == 0 {
		goto ae
	}
	sa = int32(*(*uint8)(unsafe.Add(a, uint32(T+72))))
	if sa != 0 {
		goto ae
	}
	sb = int32(*(*uint8)(unsafe.Add(a, uint32(T+73))))
	if sb == 0 {
		cP = T
		cQ = ag
		cR = S
		cS = b + 16
		goto t
	}
ae:
	sc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	hN = 0
	ax = hN
	cJ = base.B2i32(sc&1 == hN)
	goto dj
dk:
	if cJ != 0 {
		ay = ax
		cM = T
		cN = cJ
		cO = S
		goto o
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(b+96)))
	if d5 == 0 {
		ay = ax
		cM = T
		cN = d5
		cO = S
		goto o
	}
	se = *(*int32)(unsafe.Add(a, uint32(T)))
	cK = se
	a1 = d5
	a2 = u + 4
	goto dl
dm:
	m.StepsLeft = c - 1
	sg = Fn7464(m, a1, cK, a2)
	a = m.M
	c = m.StepsLeft
	sh = m.G1
	if sh == 1 {
		g = ax
		h = cK
		i = a1
		j = a2
		k = b
		l = d
		n = O
		o = P
		p = s
		q = Q
		r = 27
		goto a
	}
	cL = sg
	goto dn
do:
	if cL == 0 {
		ay = ax
		cM = cL
		cN = a1
		cO = a2
		goto o
	}
	sj = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hO = sj
	goto dp
dq:
	hP = ay
	goto dr
ds:
	hQ = ay
	goto dt
du:
	sm = *(*int32)(unsafe.Add(a, uint32(cS+44)))
	cT = base.B2i32(b == sm)
	goto dv
dw:
	hR = sn
	goto dx
dy:
	so = m.G1
	if base.B2i32(so == 0)|base.B2i32(f == 28) != 0 {
		goto gQ
	}
gR:
	goto dz
gQ:
	m.StepsLeft = c - 1
	Fn3413(m, d, b)
	a = m.M
	c = m.StepsLeft
	sp = m.G1
	if sp == 1 {
		g = cT
		h = cP
		i = cQ
		j = cR
		k = b
		l = d
		n = O
		o = P
		p = s
		q = Q
		r = 28
		goto a
	}
	goto gR
dA:
	d6 = cT
	goto dB
dC:
	if d6 != 0 {
		goto b
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ss = *(*int32)(unsafe.Add(a, uint32(d7)))
	if ss&8223 != 8194 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d7+68))) = d
	if d == 0 {
		goto b
	}
	if d&3 != 0 {
		goto b
	}
	d8 = d7
	goto dD
dE:
	m.StepsLeft = c - 1
	Fn4467(m, d8, d)
	a = m.M
	c = m.StepsLeft
	su = m.G1
	if su == 1 {
		g = d6
		h = cP
		i = cQ
		j = cR
		k = d8
		l = d
		n = O
		o = P
		p = s
		q = Q
		r = 29
		goto a
	}
	goto b
dF:
	if d == 0 {
		a3 = d
		goto e
	}
	if d&3 != 0 {
		a3 = d
		goto e
	}
	sw = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = sw | 8192
	goto dG
dH:
	m.G0 = u + 16
	m.StepsLeft = c
	return a3
}
func Fn3411(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, ix, iy, iz, iA, iB, I, iC, iD, iE, iF, iG, iH, iI, d, c int32
	var eh, aU, ay, ei, X, iJ, iK, iL, iM, iN, iO, iP, e, iQ, iR, ej int32
	var iS, cT, l, iT, ek, cU, iU, el, cV, iV, iW, iX, iY, iZ, em, i0 int32
	var i1, en, eo, i2, i3, i4, i5, i6, i7, i8, ep, i9, ja, eq, jb, aV int32
	var aW, jc, jd, er, aX, je, es, jf, jg, et, cW, jh, ji, jj, jk, jl int32
	var jm, jn, eu, jo, jp, jq, ev, jr, q, js, jt, ju, jv, ew, Y, aY int32
	var jw, aZ, jx, jy, a0, az, aA, jz, jA, ex, jB, a1, jC, ey, jD, ez int32
	var eA, Z, a2, a3, a4, jE, eB, eC, eD, eE, aa, J, y, a5, jF, jG int32
	var a6, jH, jI, cX, jJ, eF, cY, jK, cZ, jL, jM, jN, jO, jP, eG, jQ int32
	var jR, eH, eI, jS, jT, jU, jV, jW, jX, jY, eJ, jZ, j0, eK, j1, a7 int32
	var a8, j2, j3, eL, a9, j4, eM, j5, j6, eN, c0, j7, j8, j9, ka, kb int32
	var kc, kd, eO, ke, kf, kg, eP, kh, r, ki, kj, kk, kl, eQ, ab, ba int32
	var km, bb, kn, ko, bc, aB, aC, kp, kq, kr, bd, ks, eR, kt, eS, eT int32
	var ac, be, bf, bg, ku, eU, eV, eW, eX, ad, ae, af, bh, kv, kw, bi int32
	var kx, ky, kz, kA, kB, kC, kD, kE, bj, kF, kG, kH, kI, kJ, kK, kL int32
	var kM, eY, eZ, kN, kO, kP, kQ, kR, kS, kT, e0, kU, kV, kW, kX, kY int32
	var kZ, k0, k1, bk, k2, k3, c1, k4, k5, k6, k7, k8, e1, k9, la, e2 int32
	var e3, lb, lc, ld, le, lf, lg, lh, e4, li, lj, e5, lk, bl, bm, ll int32
	var lm, e6, bn, ln, e7, lo, lp, e8, c2, lq, lr, ls, lt, lu, lv, lw int32
	var e9, lx, ly, lz, fa, lA, z, lB, lC, fb, c3, c4, c5, lD, lE, lF int32
	var fc, c6, bo, lG, fd, fe, ff, bp, aD, ag, lH, lI, c7, lJ, fg, c8 int32
	var lK, c9, lL, lM, lN, lO, lP, fh, lQ, lR, fi, fj, lS, lT, lU, lV int32
	var lW, lX, lY, fk, lZ, l2, fl, l3, bq, br, l4, l5, fm, bs, l6, fn int32
	var l7, l8, fo, da, l9, ma, mb, mc, md, me, mf, fp, mg, mh, mi, fq int32
	var mj, s, mk, ml, mm, mn, fr, ah, bt, mo, bu, mp, mq, bv, aE, aF int32
	var mr, ms, mt, bw, mu, fs, mv, ft, fu, ai, bx, by, bz, mw, fv, fw int32
	var fx, fy, aj, K, A, bA, mx, my, bB, mz, mA, db, mB, fz, dc, mC int32
	var dd, mD, mE, mF, mG, mH, fA, mI, mJ, fB, fC, mK, mL, mM, mN, mO int32
	var mP, mQ, fD, mR, mS, fE, mT, bC, bD, mU, mV, fF, bE, mW, fG, mX int32
	var mY, fH, de, mZ, m0, m1, m2, m3, m4, m5, fI, m6, m7, m8, fJ, m9 int32
	var t, na, nb, nc, nd, fK, ak, bF, ne, bG, nf, ng, bH, aG, aH, nh int32
	var ni, nj, bI, nk, fL, nl, fM, fN, al, bJ, bK, bL, nm, fO, fP, fQ int32
	var fR, df, bM, o, bN, nn, dg, fS, no, np, fT, nq, bO, L, nr, bP int32
	var ns, nt, nu, nv, nw, bQ, nx, ny, nz, nA, B, dh, di, dj, nB, nC int32
	var nD, nE, nF, nG, nH, bR, nI, fU, fV, nJ, nK, N, nL, fW, nM, fX int32
	var nN, fY, dk, O, nO, nP, fZ, nQ, f0, nR, dl, nS, dm, f1, f2, f3 int32
	var f4, f5, f6, f7, f8, bS, f9, dn, nT, ga, nU, nV, gb, nW, nX, do int32
	var dp, dq, dr, ds, nY, nZ, n0, n1, n2, n3, bT, n4, n5, n6, gc, n7 int32
	var n, n8, am, n9, dt, oa, ob, oc, od, oe, bU, of, og, oh, oi, du int32
	var dv, gd, ge, oj, ok, ol, om, on, oo, op, gf, oq, or, gg, dw, gh int32
	var os, ot, gi, dx, aI, ou, gj, ov, ow, ox, oy, oz, oA, oB, oC, bV int32
	var oD, oE, oF, oG, oH, oI, bW, oJ, oK, dy, oL, oM, oN, oO, oP, gk int32
	var oQ, oR, gl, gm, oS, oT, oU, oV, oW, oX, oY, gn, oZ, o0, gp, o1 int32
	var bX, bY, o2, o3, gq, bZ, o4, gr, o5, o6, gs, dz, o7, o8, o9, pa int32
	var pb, pc, pd, gt, pe, pf, pg, gu, ph, C, pi, pj, gv, dA, dB, dC int32
	var pk, pl, pm, gw, an, b0, pn, po, dD, dE, pp, pq, b1, ao, P, D int32
	var pr, ps, dF, pt, gx, dG, pu, dH, pv, pw, px, py, pz, gy, pA, pB int32
	var gz, gA, pC, pD, pE, pF, pG, pH, pI, gB, pJ, pK, gC, pL, b2, b3 int32
	var pM, pN, gD, b4, pO, gE, pP, pQ, gF, dI, pR, pS, pT, pU, pV, pW int32
	var pX, gG, pY, pZ, p0, gH, p1, u, p2, p3, p4, p5, gI, ap, b5, p6 int32
	var b6, p7, p8, b7, aJ, aK, p9, qa, qb, b8, qc, gJ, qd, gK, gL, aq int32
	var b9, ca, cb, qe, gM, gN, gO, gP, aL, v, p, cc, qf, gQ, qg, qh int32
	var cd, qi, qj, dJ, qk, ql, qm, qn, qo, gR, qp, qq, gS, gT, qr, qs int32
	var qt, qu, qv, qw, qx, gU, qy, qz, gV, qA, ce, cf, qB, qC, gW, cg int32
	var qD, gX, qE, qF, gY, dK, qG, qH, qI, qJ, qK, qL, qM, gZ, qN, qO int32
	var qP, g0, qQ, E, qR, qS, g1, dL, dM, dN, qT, qU, qV, g2, ar, ch int32
	var qW, dO, qX, g3, g4, dP, qY, qZ, g5, q0, q1, dQ, q2, g6, dR, q3 int32
	var dS, q4, q5, q6, q7, q8, g7, q9, ra, g8, g9, rb, rc, rd, re, rf int32
	var rg, rh, ha, ri, rj, hb, rk, ci, cj, rl, rm, hc, ck, rn, hd, ro int32
	var rp, he, dT, rq, rr, rs, rt, ru, rv, rw, hf, rx, ry, rz, hg, rA int32
	var w, rB, rC, rD, rE, hh, as, cl, rF, cm, rG, rH, cn, aM, aN, rI int32
	var rJ, rK, co, rL, hi, rM, hj, hk, at, cp, cq, cr, rN, hl, hm, hn int32
	var ho, aO, au, F, cs, rO, rP, dU, rQ, rR, ct, rS, dV, hp, dW, rT int32
	var dX, rU, rV, rW, rX, rY, hq, rZ, r0, hr, hs, r1, r2, r3, r4, r5 int32
	var r6, r7, ht, r8, r9, hu, sa, cu, cv, sb, sc, hv, cw, sd, hw, se int32
	var sf, hx, dY, sg, sh, si, sj, sk, sl, sm, hy, sn, so, sp, hz, sq int32
	var x, sr, ss, hA, st, hB, av, cx, su, dZ, sv, cy, aP, aQ, sw, sx int32
	var sy, cz, sz, hC, sA, hD, hE, aw, cA, cB, cC, hF, sB, hG, d0, aR int32
	var G, H, cD, sC, sD, sE, Q, cE, sF, cF, sG, aS, sH, sI, sJ, sK int32
	var sL, cG, sM, sN, sO, sP, cH, hH, hI, hJ, sQ, sR, sS, sT, sU, sV int32
	var sW, hK, sX, sY, d1, hL, hM, hN, hO, hP, sZ, cI, s0, hQ, cJ, hR int32
	var cK, s1, hS, s2, hT, hU, hV, hW, hX, s3, d2, d3, s4, hY, s5, s6 int32
	var s7, s8, s9, ta, tb, tc, cL, td, te, tf, tg, hZ, th, ti, cM, tj int32
	var d4, tk, tl, tm, tn, to, d5, tp, tq, tr, R, d6, d7, ts, tt, tu int32
	var tv, tw, tx, ty, d8, tz, h0, tA, tB, S, tC, d9, tD, ea, h1, h2 int32
	var h3, h4, h5, h6, h7, h8, cN, h9, tE, eb, tF, tG, ia, tH, tI, ib int32
	var ic, id, ie, tJ, tK, tL, tM, tN, tO, ec, tP, tQ, tR, ig, tS, T int32
	var tT, ax, tU, tV, tW, tX, cO, tY, tZ, ed, t0, ih, t1, t2, aT, t3 int32
	var ii, t4, ee, t5, t6, t7, t8, t9, ij, ua, ub, ik, il, uc, ud, ue int32
	var uf, ug, uh, ui, im, uj, uk, in, ul, cP, cQ, um, un, io, cR, uo int32
	var ip, up, uq, iq, ef, ur, us, ut, uu, uv, uw, ux, ir, uy, uz, uA int32
	var is, uB, U, uC, uD, uE, uF, uG, uH, eg, uI, it, uJ, iu, cS, uK int32
	var uL, uM, uN, f, g, h, i, j, k, uO, uP, uQ, uR, uS, uT, V int32
	var uU, uV, uW int32
	var iv, iw int64
	W = 0
	ix = m.G1
	if ix == 2 {
		goto ao
	}
	d = l0
	c = l1
	eh = W
	aU = W
	ay = W
	ei = W
	X = W
ap:
	iJ = m.G1
	if iJ == 2 {
		goto aq
	}
	e = W
ar:
	iQ = m.G1
	if iQ == 0 {
		goto as
	}
	cT = eh
	l = ei
at:
	iT = m.G1
	if iT == 0 {
		goto au
	}
	cU = cT
av:
	iU = m.G1
	el = 0
	if base.B2i32(iU == el)|base.B2i32(e == el) != 0 {
		goto aw
	}
	q = aU
ax:
	js = m.G1
	if js == 0 {
		goto ay
	}
	Y = cU
	aY = ay
az:
	jw = m.G1
	if jw == 0 {
		goto aA
	}
	a0 = q
	az = aY
	aA = X
aB:
	jz = m.G1
	if base.B2i32(jz == 0)|base.B2i32(e == 1) != 0 {
		goto aC
	}
	a1 = a0
aD:
	jC = m.G1
	if jC == 0 {
		goto aE
	}
	ez = Y
	eA = a1
aF:
	Z = ez
	a2 = eA
	a3 = az
	a4 = aA
b:
	jE = m.G1
	if jE != 0 {
		goto aG
	}
	eB = d + 16
	if Z != 0 {
		goto aH
	}
	eC = eB
aI:
	eD = eB
	eE = eC
aJ:
	aa = eD
	J = a3
	y = a4
	a5 = eE
n:
	jF = m.G1
	if jF == 0 {
		goto aK
	}
	a6 = a5
aL:
	jH = m.G1
	if jH == 0 {
		goto aM
	}
	cX = a6
aN:
	jJ = m.G1
	if jJ == 0 {
		goto aO
	}
	cY = cX
aP:
	jK = m.G1
	if base.B2i32(jK == 0)|base.B2i32(e == 2) != 0 {
		goto aQ
	}
	r = aa
aR:
	ki = m.G1
	if ki == 0 {
		goto aS
	}
	ab = cY
	ba = J
aT:
	km = m.G1
	if km == 0 {
		goto aU
	}
	bc = r
	aB = ba
	aC = y
aV:
	kp = m.G1
	if base.B2i32(kp == 0)|base.B2i32(e == 3) != 0 {
		goto aW
	}
	bd = bc
aX:
	ks = m.G1
	if ks == 0 {
		goto aY
	}
	eS = ab
	eT = bd
aZ:
	ac = eS
	be = eT
	bf = aB
	bg = aC
c:
	ku = m.G1
	if ku != 0 {
		goto a0
	}
	eU = d + 16
	if ac != 0 {
		goto a1
	}
	eV = eU
a2:
	eW = eU
	eX = eV
a3:
	ad = eW
	ae = bf
	af = bg
	bh = eX
o:
	kv = m.G1
	if kv == 0 {
		goto a4
	}
	bi = bh
a5:
	kx = m.G1
	if base.B2i32(kx == 0)|base.B2i32(e == 4) != 0 {
		goto a6
	}
a7:
	k0 = m.G1
	if k0 == 0 {
		goto a8
	}
	bk = bi
a9:
	k2 = m.G1
	if k2|bk == 0 {
		c6 = ad
		bo = d + 16
		goto p
	}
	k3 = m.G1
	if base.B2i32(k3 == 0)|base.B2i32(e == 5) != 0 {
		goto ba
	}
	z = bk
bb:
	lB = m.G1
	if lB == 0 {
		goto bc
	}
	c5 = ad
bd:
	lD = m.G1
	if base.B2i32(lD == 0)|base.B2i32(e == 6) != 0 {
		goto be
	}
	fc = z
bf:
	c6 = c5
	bo = fc
p:
	lG = m.G1
	if lG == 0 {
		goto bg
	}
	fe = bo
bh:
	ff = fe
	bp = c6
	aD = ae
	ag = af
bi:
	lH = m.G1
	if lH == 0 {
		goto bj
	}
	c7 = ff
bk:
	lJ = m.G1
	if lJ == 0 {
		goto bl
	}
	c8 = c7
bm:
	lK = m.G1
	if base.B2i32(lK == 0)|base.B2i32(e == 7) != 0 {
		goto bn
	}
	s = bp
bo:
	mk = m.G1
	if mk == 0 {
		goto bp
	}
	ah = c8
	bt = aD
bq:
	mo = m.G1
	if mo == 0 {
		goto br
	}
	bv = s
	aE = bt
	aF = ag
bs:
	mr = m.G1
	if base.B2i32(mr == 0)|base.B2i32(e == 8) != 0 {
		goto bt
	}
	bw = bv
bu:
	mu = m.G1
	if mu == 0 {
		goto bv
	}
	ft = ah
	fu = bw
bw:
	ai = ft
	bx = fu
	by = aE
	bz = aF
d:
	mw = m.G1
	if mw != 0 {
		goto bx
	}
	fv = c + 16
	if ai != 0 {
		goto by
	}
	fw = fv
bz:
	fx = fv
	fy = fw
bA:
	aj = fx
	K = by
	A = bz
	bA = fy
q:
	mx = m.G1
	if mx == 0 {
		goto bB
	}
	bB = bA
bC:
	mz = m.G1
	if mz == 0 {
		goto bD
	}
	db = bB
bE:
	mB = m.G1
	if mB == 0 {
		goto bF
	}
	dc = db
bG:
	mC = m.G1
	if base.B2i32(mC == 0)|base.B2i32(e == 9) != 0 {
		goto bH
	}
	t = aj
bI:
	na = m.G1
	if na == 0 {
		goto bJ
	}
	ak = dc
	bF = K
bK:
	ne = m.G1
	if ne == 0 {
		goto bL
	}
	bH = t
	aG = bF
	aH = A
bM:
	nh = m.G1
	if base.B2i32(nh == 0)|base.B2i32(e == 10) != 0 {
		goto bN
	}
	bI = bH
bO:
	nk = m.G1
	if nk == 0 {
		goto bP
	}
	fM = ak
	fN = bI
bQ:
	al = fM
	bJ = fN
	bK = aG
	bL = aH
e:
	nm = m.G1
	if nm != 0 {
		goto bR
	}
	fO = c + 16
	if al != 0 {
		goto bS
	}
	fP = fO
bT:
	fQ = fO
	fR = fP
bU:
	df = fQ
	bM = bK
	o = bL
	bN = fR
r:
	nn = m.G1
	if nn == 0 {
		goto bV
	}
	bO = bN
	L = df
bW:
	nr = m.G1
	if base.B2i32(nr == 0)|base.B2i32(e == 11) != 0 {
		goto bX
	}
	n = bO
bY:
	n8 = m.G1
	if n8 == 0 {
		goto bZ
	}
	am = bM
b0:
	n9 = m.G1
	if base.B2i32(n9 == 0)|base.B2i32(e == 12) != 0 {
		goto b1
	}
b2:
	oH = m.G1
	if oH == 0 {
		goto b3
	}
	bW = L
b4:
	oJ = m.G1
	if oJ|bW == 0 {
		an = am
		b0 = d + 16
		goto s
	}
	oK = m.G1
	if base.B2i32(oK == 0)|base.B2i32(e == 13) != 0 {
		goto b5
	}
	C = bW
b6:
	pi = m.G1
	if pi == 0 {
		goto b7
	}
	dC = am
b8:
	pk = m.G1
	if base.B2i32(pk == 0)|base.B2i32(e == 14) != 0 {
		goto b9
	}
	gw = C
ca:
	an = dC
	b0 = gw
s:
	pn = m.G1
	if pn == 0 {
		goto cb
	}
	dE = b0
cc:
	pp = m.G1
	if base.B2i32(pp == 0)|base.B2i32(e == 15) != 0 {
		goto cd
	}
ce:
	b1 = n
	ao = dE
	P = an
	D = o
f:
	pr = m.G1
	if pr == 0 {
		goto cf
	}
	dF = b1
cg:
	pt = m.G1
	if pt == 0 {
		goto ch
	}
	dG = dF
ci:
	pu = m.G1
	if base.B2i32(pu == 0)|base.B2i32(e == 16) != 0 {
		goto cj
	}
	u = ao
ck:
	p2 = m.G1
	if p2 == 0 {
		goto cl
	}
	ap = dG
	b5 = P
cm:
	p6 = m.G1
	if p6 == 0 {
		goto cn
	}
	b7 = u
	aJ = b5
	aK = D
co:
	p9 = m.G1
	if base.B2i32(p9 == 0)|base.B2i32(e == 17) != 0 {
		goto cp
	}
	b8 = b7
cq:
	qc = m.G1
	if qc == 0 {
		goto cr
	}
	gK = ap
	gL = b8
cs:
	aq = gK
	b9 = gL
	ca = aJ
	cb = aK
g:
	qe = m.G1
	if qe != 0 {
		goto ct
	}
	gM = d + 16
	if aq != 0 {
		goto cu
	}
	gN = gM
cv:
	gO = gM
	gP = gN
cw:
	aL = gO
	v = ca
	p = cb
	cc = gP
t:
	qf = m.G1
	if qf == 0 {
		goto cx
	}
	cd = cc
cy:
	qi = m.G1
	if qi|cd == 0 {
		ar = aL
		ch = d + 16
		goto u
	}
	qj = m.G1
	if base.B2i32(qj == 0)|base.B2i32(e == 18) != 0 {
		goto cz
	}
	E = cd
cA:
	qR = m.G1
	if qR == 0 {
		goto cB
	}
	dN = aL
cC:
	qT = m.G1
	if base.B2i32(qT == 0)|base.B2i32(e == 19) != 0 {
		goto cD
	}
	g2 = E
cE:
	ar = dN
	ch = g2
u:
	qW = m.G1
	if qW == 0 {
		goto cF
	}
	dO = ch
cG:
	qX = m.G1
	if qX|dO == 0 {
		goto cH
	}
	dP = dO
cI:
	qY = m.G1
	if base.B2i32(qY == 0)|base.B2i32(e == 20) != 0 {
		goto cJ
	}
cK:
	g5 = dP
cL:
	q0 = m.G1
	if q0 == 0 {
		goto cM
	}
	dQ = g5
cN:
	q2 = m.G1
	if q2 == 0 {
		goto cO
	}
	dR = dQ
cP:
	q3 = m.G1
	if base.B2i32(q3 == 0)|base.B2i32(e == 21) != 0 {
		goto cQ
	}
	w = ar
cR:
	rB = m.G1
	if rB == 0 {
		goto cS
	}
	as = dR
	cl = v
cT:
	rF = m.G1
	if rF == 0 {
		goto cU
	}
	cn = w
	aM = cl
	aN = p
cV:
	rI = m.G1
	if base.B2i32(rI == 0)|base.B2i32(e == 22) != 0 {
		goto cW
	}
	co = cn
cX:
	rL = m.G1
	if rL == 0 {
		goto cY
	}
	hj = as
	hk = co
cZ:
	at = hj
	cp = hk
	cq = aM
	cr = aN
h:
	rN = m.G1
	if rN != 0 {
		goto c0
	}
	hl = c + 16
	if at != 0 {
		goto c1
	}
	hm = hl
c2:
	hn = hl
	ho = hm
c3:
	aO = hn
	au = cq
	F = cr
	cs = ho
v:
	rO = m.G1
	if rO == 0 {
		goto c4
	}
	dU = cs
c5:
	rQ = m.G1
	if rQ == 0 {
		goto c6
	}
	ct = dU
c7:
	rS = m.G1
	if rS == 0 {
		goto c8
	}
	dW = ct
c9:
	rT = m.G1
	if base.B2i32(rT == 0)|base.B2i32(e == 23) != 0 {
		goto da
	}
	x = aO
db:
	sr = m.G1
	if sr == 0 {
		goto dc
	}
	av = dW
	cx = au
dd:
	su = m.G1
	if su == 0 {
		goto de
	}
	cy = x
	aP = cx
	aQ = F
df:
	sw = m.G1
	if base.B2i32(sw == 0)|base.B2i32(e == 24) != 0 {
		goto dg
	}
	cz = cy
dh:
	sz = m.G1
	if sz == 0 {
		goto di
	}
	hD = av
	hE = cz
dj:
	aw = hD
	cA = hE
	cB = aP
	cC = aQ
i:
	if aw != 0 {
		goto dk
	}
	hF = c + 16
dl:
	sB = m.G1
	if sB != 0 {
		goto dm
	}
	hG = hF
dn:
	d0 = aw
	aR = cA
	G = cB
	H = cC
	cD = hG
w:
	sC = m.G1
	if sC == 0 {
		goto do
	}
	Q = cD
	cE = d0
dp:
	sF = m.G1
	if sF == 0 {
		goto dq
	}
	cF = cE
dr:
	sG = m.G1
	if base.B2i32(sG == 0)|base.B2i32(e == 25) != 0 {
		goto ds
	}
dt:
	hZ = cF
du:
	th = m.G1
	if th == 0 {
		goto dv
	}
	cM = hZ
dw:
	tj = m.G1
	if base.B2i32(tj == 0)|base.B2i32(e == 26) != 0 {
		goto dx
	}
	T = cM
dy:
	tT = m.G1
	if tT == 0 {
		goto dz
	}
	ax = aR
dA:
	tU = m.G1
	if base.B2i32(tU == 0)|base.B2i32(e == 27) != 0 {
		goto dB
	}
dC:
	tW = m.G1
	if tW == 0 {
		goto dD
	}
	aT = Q
dE:
	t3 = m.G1
	if aT != 0 {
		goto dF
	}
	ii = 1
dG:
	if ii != 0 {
		goto dH
	}
	it = aT
dI:
	uJ = m.G1
	if uJ != 0 {
		goto dJ
	}
	iu = d + 16
dK:
	cS = iu
x:
	uK = m.G1
	if uK == 0 {
		goto dL
	}
dM:
	uL = m.G1
	if base.B2i32(uL == 0)|base.B2i32(e == 30) != 0 {
		goto dN
	}
y:
	uN = m.G1
	if uN == 0 {
		goto dO
	}
dP:
	m.StepsLeft = b
	return
ao:
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA - 28
	iB = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(iB)))
	iC = *(*int32)(unsafe.Add(a, uint32(I)))
	iD = *(*int32)(unsafe.Add(a, uint32(I)+8))
	iE = *(*int32)(unsafe.Add(a, uint32(I)+12))
	iF = *(*int32)(unsafe.Add(a, uint32(I)+16))
	iG = *(*int32)(unsafe.Add(a, uint32(I)+20))
	iH = *(*int32)(unsafe.Add(a, uint32(I)+24))
	iI = *(*int32)(unsafe.Add(a, uint32(I)+4))
	d = iC
	c = iI
	eh = iD
	aU = iE
	ay = iF
	ei = iG
	X = iH
	goto ap
a:
	uO = m.G2
	uP = *(*int32)(unsafe.Add(a, uint32(uO)))
	*(*int32)(unsafe.Add(a, uint32(uP))) = k
	uQ = m.G2
	uR = m.G2
	uS = *(*int32)(unsafe.Add(a, uint32(uR)))
	*(*int32)(unsafe.Add(a, uint32(uQ))) = uS + 4
	uT = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(uT)))
	*(*int32)(unsafe.Add(a, uint32(V))) = d
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(V)+24)) = j
	uU = m.G2
	uV = m.G2
	uW = *(*int32)(unsafe.Add(a, uint32(uV)))
	*(*int32)(unsafe.Add(a, uint32(uU))) = uW + 28
	m.StepsLeft = b
	return
aq:
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM - 4
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	e = iP
	goto ar
as:
	iR = m.G0
	ej = iR - 16
	m.G0 = ej
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	cT = base.B2i32(iS&1 == 0)
	l = ej
	goto at
au:
	if cT == 0 {
		goto dQ
	}
dR:
	aa = aU
	J = ay
	y = X
	a5 = d + 16
	goto n
dS:
	cU = ek
	goto av
dQ:
	ek = *(*int32)(unsafe.Add(a, uint32(d+96)))
	if ek != 0 {
		goto dS
	}
	goto dR
aw:
	cV = 0
	iV = m.G1
	if iV == 2 {
		goto dT
	}
	en = cV
	eo = cV
dU:
	i2 = m.G1
	if i2 == 2 {
		goto dV
	}
	ep = cV
dW:
	i9 = m.G1
	if i9 == 0 {
		goto dX
	}
	aV = en
	aW = eo
dY:
	jc = m.G1
	if jc == 0 {
		goto dZ
	}
	aX = aV
d0:
	je = m.G1
	es = 0
	if base.B2i32(je == es)|base.B2i32(ep == es) != 0 {
		goto d1
	}
	et = aX
d2:
	cW = et
z:
	jh = m.G1
	if jh == 0 {
		goto d3
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	jr = m.G1
	if jr == 1 {
		f = c
		g = cU
		h = aU
		i = ay
		j = X
		k = 0
		goto a
	}
	q = ev
	goto ax
dT:
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY - 8
	iZ = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(iZ)))
	i0 = *(*int32)(unsafe.Add(a, uint32(em)))
	i1 = *(*int32)(unsafe.Add(a, uint32(em)+4))
	en = i0
	eo = i1
	goto dU
d4:
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = 0
	jk = m.G2
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = jm + 4
	jn = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = aX
	*(*int32)(unsafe.Add(a, uint32(eu)+4)) = aW
	jo = m.G2
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jq + 8
	ev = 0
	goto A
dV:
	i3 = m.G2
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i5 - 4
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	ep = i8
	goto dW
dX:
	ja = m.G0
	eq = ja - 16
	m.G0 = eq
	jb = *(*int32)(unsafe.Add(a, _consts[55]))
	aV = jb
	aW = eq
	goto dY
dZ:
	if aV == 0 {
		goto d5
	}
	jd = *(*int32)(unsafe.Add(a, _consts[56]))
	if jd == 0 {
		cW = aV
		goto z
	}
	er = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = er
	aX = er
	goto d0
d5:
	cW = 18709248
	goto z
d1:
	m.StepsLeft = b - 1
	jf = Fn8865(m, aX)
	a = m.M
	b = m.StepsLeft
	jg = m.G1
	if jg == 1 {
		goto d4
	}
	et = jf
	goto d2
d3:
	m.G0 = aW + 16
	ev = cW
	goto A
ay:
	if q == 0 {
		goto B
	}
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(q+72))))
	if jt != 0 {
		goto B
	}
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(q+73))))
	if ju == 0 {
		aa = q
		J = ay
		y = X
		a5 = d + 16
		goto n
	}
B:
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	ew = 0
	Y = ew
	aY = base.B2i32(jv&1 == ew)
	goto az
aA:
	if aY != 0 {
		Z = Y
		a2 = q
		a3 = aY
		a4 = X
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d+96)))
	jx = base.B2i32(aZ == 0)
	if aZ == 0 {
		Z = Y
		a2 = q
		a3 = aZ
		a4 = jx
		goto b
	}
	jy = *(*int32)(unsafe.Add(a, uint32(q)))
	a0 = jy
	az = aZ
	aA = l + 8
	goto aB
aC:
	m.StepsLeft = b - 1
	jA = Fn7464(m, az, a0, aA)
	a = m.M
	b = m.StepsLeft
	ex = 1
	jB = m.G1
	if jB == ex {
		f = c
		g = Y
		h = a0
		i = az
		j = aA
		k = ex
		goto a
	}
	a1 = jA
	goto aD
aE:
	ey = base.B2i32(a1 == 0)
	if a1 == 0 {
		Z = Y
		a2 = ey
		a3 = az
		a4 = aA
		goto b
	}
	jD = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ez = jD
	eA = ey
	goto aF
aG:
	eD = a2
	eE = Z
	goto aJ
aH:
	eC = Z
	goto aI
aK:
	jG = *(*int32)(unsafe.Add(a, uint32(a5+20)))
	a6 = base.B2i32(jG == 0)
	goto aL
aM:
	if a6 != 0 {
		ff = a6
		bp = aa
		aD = J
		ag = y
		goto bi
	}
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	cX = base.B2i32(jI&1 == 0)
	goto aN
aO:
	if cX == 0 {
		goto d6
	}
d7:
	ad = aa
	ae = J
	af = y
	bh = d + 16
	goto o
d8:
	cY = eF
	goto aP
d6:
	eF = *(*int32)(unsafe.Add(a, uint32(d+96)))
	if eF != 0 {
		goto d8
	}
	goto d7
aQ:
	cZ = 0
	jL = m.G1
	if jL == 2 {
		goto d9
	}
	eH = cZ
	eI = cZ
ea:
	jS = m.G1
	if jS == 2 {
		goto eb
	}
	eJ = cZ
ec:
	jZ = m.G1
	if jZ == 0 {
		goto ed
	}
	a7 = eH
	a8 = eI
ee:
	j2 = m.G1
	if j2 == 0 {
		goto ef
	}
	a9 = a7
eg:
	j4 = m.G1
	eM = 0
	if base.B2i32(j4 == eM)|base.B2i32(eJ == eM) != 0 {
		goto eh
	}
	eN = a9
ei:
	c0 = eN
C:
	j7 = m.G1
	if j7 == 0 {
		goto ej
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	kh = m.G1
	if kh == 1 {
		f = c
		g = cY
		h = aa
		i = J
		j = y
		k = 2
		goto a
	}
	r = eP
	goto aR
d9:
	jM = m.G2
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = jO - 8
	jP = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(jP)))
	jQ = *(*int32)(unsafe.Add(a, uint32(eG)))
	jR = *(*int32)(unsafe.Add(a, uint32(eG)+4))
	eH = jQ
	eI = jR
	goto ea
ek:
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = 0
	ka = m.G2
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = kc + 4
	kd = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = a9
	*(*int32)(unsafe.Add(a, uint32(eO)+4)) = a8
	ke = m.G2
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = kg + 8
	eP = 0
	goto D
eb:
	jT = m.G2
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = jV - 4
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	eJ = jY
	goto ec
ed:
	j0 = m.G0
	eK = j0 - 16
	m.G0 = eK
	j1 = *(*int32)(unsafe.Add(a, _consts[55]))
	a7 = j1
	a8 = eK
	goto ee
ef:
	if a7 == 0 {
		goto el
	}
	j3 = *(*int32)(unsafe.Add(a, _consts[56]))
	if j3 == 0 {
		c0 = a7
		goto C
	}
	eL = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = eL
	a9 = eL
	goto eg
el:
	c0 = 18709248
	goto C
eh:
	m.StepsLeft = b - 1
	j5 = Fn8865(m, a9)
	a = m.M
	b = m.StepsLeft
	j6 = m.G1
	if j6 == 1 {
		goto ek
	}
	eN = j5
	goto ei
ej:
	m.G0 = a8 + 16
	eP = c0
	goto D
aS:
	if r == 0 {
		goto E
	}
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(r+72))))
	if kj != 0 {
		goto E
	}
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(r+73))))
	if kk == 0 {
		ad = r
		ae = J
		af = y
		bh = d + 16
		goto o
	}
E:
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	eQ = 0
	ab = eQ
	ba = base.B2i32(kl&1 == eQ)
	goto aT
aU:
	if ba != 0 {
		ac = ab
		be = r
		bf = ba
		bg = y
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d+96)))
	kn = base.B2i32(bb == 0)
	if bb == 0 {
		ac = ab
		be = r
		bf = bb
		bg = kn
		goto c
	}
	ko = *(*int32)(unsafe.Add(a, uint32(r)))
	bc = ko
	aB = bb
	aC = l + 8
	goto aV
aW:
	m.StepsLeft = b - 1
	kq = Fn7464(m, aB, bc, aC)
	a = m.M
	b = m.StepsLeft
	kr = m.G1
	if kr == 1 {
		f = c
		g = ab
		h = bc
		i = aB
		j = aC
		k = 3
		goto a
	}
	bd = kq
	goto aX
aY:
	eR = base.B2i32(bd == 0)
	if bd == 0 {
		ac = ab
		be = eR
		bf = aB
		bg = aC
		goto c
	}
	kt = *(*int32)(unsafe.Add(a, uint32(l)+8))
	eS = kt
	eT = eR
	goto aZ
a0:
	eW = be
	eX = ac
	goto a3
a1:
	eV = ac
	goto a2
a4:
	kw = *(*int32)(unsafe.Add(a, uint32(bh+20)))
	bi = kw
	goto a5
a6:
	ky = m.G1
	if ky == 2 {
		goto em
	}
	bj = bi
en:
	kF = m.G1
	kG = m.G1
	if kG == 2 {
		goto eo
	}
	eY = 0
ep:
	if base.B2i32(kF == 0)|base.B2i32(eY == 0) != 0 {
		goto eq
	}
er:
	kO = m.G1
	if kO == 0 {
		goto es
	}
F:
	kZ = m.G1
	if kZ == 1 {
		f = c
		g = bi
		h = ad
		i = ae
		j = af
		k = 4
		goto a
	}
	goto a7
em:
	kz = m.G2
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = kB - 4
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	bj = kE
	goto en
et:
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(kQ))) = eZ
	kR = m.G2
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	e0 = 4
	*(*int32)(unsafe.Add(a, uint32(kR))) = kT + e0
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(kV))) = bj
	kW = m.G2
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = kY + e0
	goto F
eo:
	kH = m.G2
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(kH))) = kJ - 4
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	eY = kM
	goto ep
eq:
	eZ = 0
	m.StepsLeft = b - 1
	Fn7979(m, bj, 2790, eZ)
	a = m.M
	b = m.StepsLeft
	kN = m.G1
	if kN == 1 {
		goto et
	}
	goto er
es:
	m.StepsLeft = b - 1
	Fn7971(m, bj)
	a = m.M
	b = m.StepsLeft
	goto F
a8:
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	bk = base.B2i32(k1&64 == 0)
	goto a9
ba:
	c1 = 0
	k4 = m.G1
	if k4 == 2 {
		goto eu
	}
	e2 = c1
	e3 = c1
ev:
	lb = m.G1
	if lb == 2 {
		goto ew
	}
	e4 = c1
ex:
	li = m.G1
	if li == 0 {
		goto ey
	}
	bl = e2
	bm = e3
ez:
	ll = m.G1
	if ll == 0 {
		goto eA
	}
	bn = bl
eB:
	ln = m.G1
	e7 = 0
	if base.B2i32(ln == e7)|base.B2i32(e4 == e7) != 0 {
		goto eC
	}
	e8 = bn
eD:
	c2 = e8
G:
	lq = m.G1
	if lq == 0 {
		goto eE
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	lA = m.G1
	if lA == 1 {
		f = c
		g = bk
		h = ad
		i = ae
		j = af
		k = 5
		goto a
	}
	z = fa
	goto bb
eu:
	k5 = m.G2
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k5))) = k7 - 8
	k8 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(k8)))
	k9 = *(*int32)(unsafe.Add(a, uint32(e1)))
	la = *(*int32)(unsafe.Add(a, uint32(e1)+4))
	e2 = k9
	e3 = la
	goto ev
eF:
	lr = m.G2
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = 0
	lt = m.G2
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lt))) = lv + 4
	lw = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(lw)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = bn
	*(*int32)(unsafe.Add(a, uint32(e9)+4)) = bm
	lx = m.G2
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(lx))) = lz + 8
	fa = 0
	goto H
ew:
	lc = m.G2
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = le - 4
	lf = m.G2
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	e4 = lh
	goto ex
ey:
	lj = m.G0
	e5 = lj - 16
	m.G0 = e5
	lk = *(*int32)(unsafe.Add(a, _consts[55]))
	bl = lk
	bm = e5
	goto ez
eA:
	if bl == 0 {
		goto eG
	}
	lm = *(*int32)(unsafe.Add(a, _consts[56]))
	if lm == 0 {
		c2 = bl
		goto G
	}
	e6 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = e6
	bn = e6
	goto eB
eG:
	c2 = 18709248
	goto G
eC:
	m.StepsLeft = b - 1
	lo = Fn8865(m, bn)
	a = m.M
	b = m.StepsLeft
	lp = m.G1
	if lp == 1 {
		goto eF
	}
	e8 = lo
	goto eD
eE:
	m.G0 = bm + 16
	fa = c2
	goto H
bc:
	lC = base.B2i32(z == 0)
	if z == 0 {
		c4 = lC
		goto j
	}
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(z+72))))
	if fb != 0 {
		c4 = fb
		goto j
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(z+73))))
	if c3 != 0 {
		c4 = c3
		goto j
	}
	c6 = c3
	bo = d + 16
	goto p
j:
	c5 = c4
	goto bd
be:
	m.StepsLeft = b - 1
	lE = Fn3392(m, d, z)
	a = m.M
	b = m.StepsLeft
	lF = m.G1
	if lF == 1 {
		f = c
		g = z
		h = c5
		i = ae
		j = af
		k = 6
		goto a
	}
	fc = lE
	goto bf
bg:
	fd = bo + 20
	*(*int32)(unsafe.Add(a, uint32(fd))) = 0
	fe = fd
	goto bh
bj:
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	c7 = base.B2i32(lI&1 == 0)
	goto bk
bl:
	if c7 == 0 {
		goto eH
	}
eI:
	aj = bp
	K = aD
	A = ag
	bA = c + 16
	goto q
eJ:
	c8 = fg
	goto bm
eH:
	fg = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if fg != 0 {
		goto eJ
	}
	goto eI
bn:
	c9 = 0
	lL = m.G1
	if lL == 2 {
		goto eK
	}
	fi = c9
	fj = c9
eL:
	lS = m.G1
	if lS == 2 {
		goto eM
	}
	fk = c9
eN:
	lZ = m.G1
	if lZ == 0 {
		goto eO
	}
	bq = fi
	br = fj
eP:
	l4 = m.G1
	if l4 == 0 {
		goto eQ
	}
	bs = bq
eR:
	l6 = m.G1
	fn = 0
	if base.B2i32(l6 == fn)|base.B2i32(fk == fn) != 0 {
		goto eS
	}
	fo = bs
eT:
	da = fo
I:
	l9 = m.G1
	if l9 == 0 {
		goto eU
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	mj = m.G1
	if mj == 1 {
		f = c
		g = c8
		h = bp
		i = aD
		j = ag
		k = 7
		goto a
	}
	s = fq
	goto bo
eK:
	lM = m.G2
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(lM))) = lO - 8
	lP = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(lP)))
	lQ = *(*int32)(unsafe.Add(a, uint32(fh)))
	lR = *(*int32)(unsafe.Add(a, uint32(fh)+4))
	fi = lQ
	fj = lR
	goto eL
eV:
	ma = m.G2
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	*(*int32)(unsafe.Add(a, uint32(mb))) = 0
	mc = m.G2
	md = m.G2
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	*(*int32)(unsafe.Add(a, uint32(mc))) = me + 4
	mf = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(mf)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = bs
	*(*int32)(unsafe.Add(a, uint32(fp)+4)) = br
	mg = m.G2
	mh = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	*(*int32)(unsafe.Add(a, uint32(mg))) = mi + 8
	fq = 0
	goto J
eM:
	lT = m.G2
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = lV - 4
	lW = m.G2
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	fk = lY
	goto eN
eO:
	l2 = m.G0
	fl = l2 - 16
	m.G0 = fl
	l3 = *(*int32)(unsafe.Add(a, _consts[55]))
	bq = l3
	br = fl
	goto eP
eQ:
	if bq == 0 {
		goto eW
	}
	l5 = *(*int32)(unsafe.Add(a, _consts[56]))
	if l5 == 0 {
		da = bq
		goto I
	}
	fm = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = fm
	bs = fm
	goto eR
eW:
	da = 18709248
	goto I
eS:
	m.StepsLeft = b - 1
	l7 = Fn8865(m, bs)
	a = m.M
	b = m.StepsLeft
	l8 = m.G1
	if l8 == 1 {
		goto eV
	}
	fo = l7
	goto eT
eU:
	m.G0 = br + 16
	fq = da
	goto J
bp:
	if s == 0 {
		goto K
	}
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(s+72))))
	if ml != 0 {
		goto K
	}
	mm = int32(*(*uint8)(unsafe.Add(a, uint32(s+73))))
	if mm == 0 {
		aj = s
		K = aD
		A = ag
		bA = c + 16
		goto q
	}
K:
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	fr = 0
	ah = fr
	bt = base.B2i32(mn&1 == fr)
	goto bq
br:
	if bt != 0 {
		ai = ah
		bx = s
		by = bt
		bz = ag
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c+96)))
	mp = base.B2i32(bu == 0)
	if bu == 0 {
		ai = ah
		bx = s
		by = bu
		bz = mp
		goto d
	}
	mq = *(*int32)(unsafe.Add(a, uint32(s)))
	bv = mq
	aE = bu
	aF = l + 8
	goto bs
bt:
	m.StepsLeft = b - 1
	ms = Fn7464(m, aE, bv, aF)
	a = m.M
	b = m.StepsLeft
	mt = m.G1
	if mt == 1 {
		f = c
		g = ah
		h = bv
		i = aE
		j = aF
		k = 8
		goto a
	}
	bw = ms
	goto bu
bv:
	fs = base.B2i32(bw == 0)
	if bw == 0 {
		ai = ah
		bx = fs
		by = aE
		bz = aF
		goto d
	}
	mv = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ft = mv
	fu = fs
	goto bw
bx:
	fx = bx
	fy = ai
	goto bA
by:
	fw = ai
	goto bz
bB:
	my = *(*int32)(unsafe.Add(a, uint32(bA+32)))
	bB = base.B2i32(my == 0)
	goto bC
bD:
	if bB != 0 {
		b1 = bB
		ao = aj
		P = K
		D = A
		goto f
	}
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	db = base.B2i32(mA&1 == 0)
	goto bE
bF:
	if db == 0 {
		goto eX
	}
eY:
	df = aj
	bM = K
	o = A
	bN = c + 16
	goto r
eZ:
	dc = fz
	goto bG
eX:
	fz = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if fz != 0 {
		goto eZ
	}
	goto eY
bH:
	dd = 0
	mD = m.G1
	if mD == 2 {
		goto e0
	}
	fB = dd
	fC = dd
e1:
	mK = m.G1
	if mK == 2 {
		goto e2
	}
	fD = dd
e3:
	mR = m.G1
	if mR == 0 {
		goto e4
	}
	bC = fB
	bD = fC
e5:
	mU = m.G1
	if mU == 0 {
		goto e6
	}
	bE = bC
e7:
	mW = m.G1
	fG = 0
	if base.B2i32(mW == fG)|base.B2i32(fD == fG) != 0 {
		goto e8
	}
	fH = bE
e9:
	de = fH
L:
	mZ = m.G1
	if mZ == 0 {
		goto fa
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m9 = m.G1
	if m9 == 1 {
		f = c
		g = dc
		h = aj
		i = K
		j = A
		k = 9
		goto a
	}
	t = fJ
	goto bI
e0:
	mE = m.G2
	mF = m.G2
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	*(*int32)(unsafe.Add(a, uint32(mE))) = mG - 8
	mH = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(mH)))
	mI = *(*int32)(unsafe.Add(a, uint32(fA)))
	mJ = *(*int32)(unsafe.Add(a, uint32(fA)+4))
	fB = mI
	fC = mJ
	goto e1
fb:
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(m1))) = 0
	m2 = m.G2
	m3 = m.G2
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	*(*int32)(unsafe.Add(a, uint32(m2))) = m4 + 4
	m5 = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(m5)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = bE
	*(*int32)(unsafe.Add(a, uint32(fI)+4)) = bD
	m6 = m.G2
	m7 = m.G2
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	*(*int32)(unsafe.Add(a, uint32(m6))) = m8 + 8
	fJ = 0
	goto M
e2:
	mL = m.G2
	mM = m.G2
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	*(*int32)(unsafe.Add(a, uint32(mL))) = mN - 4
	mO = m.G2
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	fD = mQ
	goto e3
e4:
	mS = m.G0
	fE = mS - 16
	m.G0 = fE
	mT = *(*int32)(unsafe.Add(a, _consts[55]))
	bC = mT
	bD = fE
	goto e5
e6:
	if bC == 0 {
		goto fc
	}
	mV = *(*int32)(unsafe.Add(a, _consts[56]))
	if mV == 0 {
		de = bC
		goto L
	}
	fF = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = fF
	bE = fF
	goto e7
fc:
	de = 18709248
	goto L
e8:
	m.StepsLeft = b - 1
	mX = Fn8865(m, bE)
	a = m.M
	b = m.StepsLeft
	mY = m.G1
	if mY == 1 {
		goto fb
	}
	fH = mX
	goto e9
fa:
	m.G0 = bD + 16
	fJ = de
	goto M
bJ:
	if t == 0 {
		goto N
	}
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(t+72))))
	if nb != 0 {
		goto N
	}
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(t+73))))
	if nc == 0 {
		df = t
		bM = K
		o = A
		bN = c + 16
		goto r
	}
N:
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	fK = 0
	ak = fK
	bF = base.B2i32(nd&1 == fK)
	goto bK
bL:
	if bF != 0 {
		al = ak
		bJ = t
		bK = bF
		bL = A
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c+96)))
	nf = base.B2i32(bG == 0)
	if bG == 0 {
		al = ak
		bJ = t
		bK = bG
		bL = nf
		goto e
	}
	ng = *(*int32)(unsafe.Add(a, uint32(t)))
	bH = ng
	aG = bG
	aH = l + 8
	goto bM
bN:
	m.StepsLeft = b - 1
	ni = Fn7464(m, aG, bH, aH)
	a = m.M
	b = m.StepsLeft
	nj = m.G1
	if nj == 1 {
		f = c
		g = ak
		h = bH
		i = aG
		j = aH
		k = 10
		goto a
	}
	bI = ni
	goto bO
bP:
	fL = base.B2i32(bI == 0)
	if bI == 0 {
		al = ak
		bJ = fL
		bK = aG
		bL = aH
		goto e
	}
	nl = *(*int32)(unsafe.Add(a, uint32(l)+8))
	fM = nl
	fN = fL
	goto bQ
bR:
	fQ = bJ
	fR = al
	goto bU
bS:
	fP = al
	goto bT
bV:
	dg = *(*int32)(unsafe.Add(a, uint32(bN+32)))
	fS = dg + 20
	no = int32(*(*uint8)(unsafe.Add(a, uint32(dg+16))))
	if no&1 != 0 {
		goto fd
	}
	np = *(*int32)(unsafe.Add(a, uint32(fS)))
	fT = np
fe:
	nq = *(*int32)(unsafe.Add(a, uint32(fT+4)))
	bO = nq
	L = dg
	goto bW
fd:
	fT = fS
	goto fe
bX:
	bP = 0
	ns = m.G1
	if ns == 2 {
		goto ff
	}
	B = bO
	dh = bP
	di = bP
	dj = bP
fg:
	nB = m.G1
	if nB == 2 {
		goto fh
	}
	bR = bP
fi:
	nI = m.G1
	fU = 0
	if base.B2i32(nI == fU)|base.B2i32(bR == fU) != 0 {
		goto fj
	}
	N = dj
fk:
	nL = m.G1
	if nL == 0 {
		goto fl
	}
	dk = dh
	O = di
fm:
	nO = m.G1
	if base.B2i32(nO == 0)|base.B2i32(bR == 1) != 0 {
		goto fn
	}
	f0 = dk
fo:
	nR = m.G1
	if nR == 0 {
		goto fp
	}
	dl = f0
fq:
	nS = m.G1
	if nS == 0 {
		goto fr
	}
	bS = B
	f9 = dl
	dn = O
fs:
	nT = m.G1
	if base.B2i32(nT == 0)|base.B2i32(bR == 2) != 0 {
		goto ft
	}
	gb = bS
fu:
	nW = m.G1
	if nW == 0 {
		goto fv
	}
O:
	nX = m.G1
	if nX == 0 {
		goto fw
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	n7 = m.G1
	if n7 == 1 {
		f = c
		g = bO
		h = L
		i = bM
		j = o
		k = 11
		goto a
	}
	n = gc
	goto bY
ff:
	nt = m.G2
	nu = m.G2
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	*(*int32)(unsafe.Add(a, uint32(nt))) = nv - 16
	nw = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(nw)))
	nx = *(*int32)(unsafe.Add(a, uint32(bQ)))
	ny = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	nz = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	nA = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	B = nx
	dh = nA
	di = ny
	dj = nz
	goto fg
k:
	nY = m.G2
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	*(*int32)(unsafe.Add(a, uint32(nZ))) = ds
	n0 = m.G2
	n1 = m.G2
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)))
	*(*int32)(unsafe.Add(a, uint32(n0))) = n2 + 4
	n3 = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(n3)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = do
	*(*int32)(unsafe.Add(a, uint32(bT)+4)) = dp
	*(*int32)(unsafe.Add(a, uint32(bT)+8)) = dq
	*(*int32)(unsafe.Add(a, uint32(bT)+12)) = dr
	n4 = m.G2
	n5 = m.G2
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	*(*int32)(unsafe.Add(a, uint32(n4))) = n6 + 16
	gc = 0
	goto P
fh:
	nC = m.G2
	nD = m.G2
	nE = *(*int32)(unsafe.Add(a, uint32(nD)))
	*(*int32)(unsafe.Add(a, uint32(nC))) = nE - 4
	nF = m.G2
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	nH = *(*int32)(unsafe.Add(a, uint32(nG)))
	bR = nH
	goto fi
fj:
	fV = 0
	m.StepsLeft = b - 1
	nJ = Fn4473(m, fV, 16, 18084128)
	a = m.M
	b = m.StepsLeft
	nK = m.G1
	if nK == 1 {
		do = B
		dp = dh
		dq = di
		dr = dj
		ds = fV
		goto k
	}
	N = nJ
	goto fk
fl:
	fW = N + 20
	nM = int32(*(*uint8)(unsafe.Add(a, uint32(N+16))))
	fX = nM & 1
	if fX != 0 {
		goto fx
	}
	nN = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = nN
fy:
	dk = fX
	O = fY
	goto fm
fx:
	fY = fW
	goto fy
fn:
	m.StepsLeft = b - 1
	nP = Fn6631(m, N)
	a = m.M
	b = m.StepsLeft
	fZ = 1
	nQ = m.G1
	if nQ == fZ {
		do = B
		dp = dk
		dq = O
		dr = N
		ds = fZ
		goto k
	}
	f0 = nP
	goto fo
fp:
	iv = 0
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = iv
	*(*int64)(unsafe.Add(a, uint32(O))) = iv
	dl = base.B2i32(B <= 0)
	goto fq
fr:
	if dl != 0 {
		goto O
	}
	dm = 2
	f1 = 3
	f2 = int32(uint32(B) >> (uint(f1) % 32))
	f3 = f2 | int32(uint32(int32(uint32(B)>>(uint(dm)%32))|B|f2)>>(uint(dm)%32))
	f4 = 4
	f5 = f3 | int32(uint32(f3)>>(uint(f4)%32))
	f6 = f5 | int32(uint32(f5)>>8)
	f7 = int32(uint32(f6) >> 16)
	f8 = (f6|f7)<<(uint(dm)%32) + f4
	*(*int32)(unsafe.Add(a, uint32(O))) = f8
	bS = f8 << (uint(f1) % 32)
	f9 = f7
	dn = O + 12
	goto fs
ft:
	ga = 1
	m.StepsLeft = b - 1
	nU = Fn4475(m, ga, bS)
	a = m.M
	b = m.StepsLeft
	nV = m.G1
	if nV == ga {
		do = bS
		dp = f9
		dq = dn
		dr = N
		ds = 2
		goto k
	}
	gb = nU
	goto fu
fv:
	*(*int32)(unsafe.Add(a, uint32(dn))) = gb
	goto O
fw:
	gc = N
	goto P
bZ:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = d
	am = l + 8
	goto b0
b1:
	dt = 0
	oa = m.G1
	if oa == 2 {
		goto fz
	}
	du = 1821
	dv = am
	gd = dt
	ge = dt
fA:
	oj = m.G1
	if oj == 2 {
		goto fB
	}
	gf = dt
fC:
	oq = m.G1
	if oq == 0 {
		goto fD
	}
	dx = gd
	aI = ge
fE:
	ou = m.G1
	gj = 0
	if base.B2i32(ou == gj)|base.B2i32(gf == gj) != 0 {
		goto fF
	}
fG:
	ow = m.G1
	if ow == 0 {
		goto fH
	}
Q:
	oG = m.G1
	if oG == 1 {
		f = c
		g = n
		h = L
		i = am
		j = o
		k = 12
		goto a
	}
	goto b2
fz:
	ob = m.G2
	oc = m.G2
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	*(*int32)(unsafe.Add(a, uint32(ob))) = od - 16
	oe = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(oe)))
	of = *(*int32)(unsafe.Add(a, uint32(bU)))
	og = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	oh = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	oi = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	du = of
	dv = og
	gd = oi
	ge = oh
	goto fA
fI:
	ox = m.G2
	oy = *(*int32)(unsafe.Add(a, uint32(ox)))
	*(*int32)(unsafe.Add(a, uint32(oy))) = 0
	oz = m.G2
	oA = m.G2
	oB = *(*int32)(unsafe.Add(a, uint32(oA)))
	*(*int32)(unsafe.Add(a, uint32(oz))) = oB + 4
	oC = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(oC)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = du
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = dv
	*(*int32)(unsafe.Add(a, uint32(bV)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(bV)+12)) = dx
	oD = m.G2
	oE = m.G2
	oF = *(*int32)(unsafe.Add(a, uint32(oE)))
	*(*int32)(unsafe.Add(a, uint32(oD))) = oF + 16
	goto Q
fB:
	ok = m.G2
	ol = m.G2
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	*(*int32)(unsafe.Add(a, uint32(ok))) = om - 4
	on = m.G2
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	gf = op
	goto fC
fD:
	or = m.G0
	gg = 16
	dw = or - gg
	m.G0 = dw
	*(*int32)(unsafe.Add(a, uint32(dw)+12)) = L
	gh = L + 20
	os = int32(*(*uint8)(unsafe.Add(a, uint32(L+gg))))
	if os&1 != 0 {
		goto fJ
	}
	ot = *(*int32)(unsafe.Add(a, uint32(gh)))
	gi = ot
fK:
	dx = gi
	aI = dw
	goto fE
fJ:
	gi = gh
	goto fK
fF:
	m.StepsLeft = b - 1
	Fn7978(m, dx, du, dv)
	a = m.M
	b = m.StepsLeft
	ov = m.G1
	if ov == 1 {
		goto fI
	}
	goto fG
fH:
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = aI + 12
	m.G0 = aI + 16
	goto Q
b3:
	oI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	bW = base.B2i32(oI&64 == 0)
	goto b4
b5:
	dy = 0
	oL = m.G1
	if oL == 2 {
		goto fL
	}
	gl = dy
	gm = dy
fM:
	oS = m.G1
	if oS == 2 {
		goto fN
	}
	gn = dy
fO:
	oZ = m.G1
	if oZ == 0 {
		goto fP
	}
	bX = gl
	bY = gm
fQ:
	o2 = m.G1
	if o2 == 0 {
		goto fR
	}
	bZ = bX
fS:
	o4 = m.G1
	gr = 0
	if base.B2i32(o4 == gr)|base.B2i32(gn == gr) != 0 {
		goto fT
	}
	gs = bZ
fU:
	dz = gs
R:
	o7 = m.G1
	if o7 == 0 {
		goto fV
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	ph = m.G1
	if ph == 1 {
		f = c
		g = n
		h = bW
		i = am
		j = o
		k = 13
		goto a
	}
	C = gu
	goto b6
fL:
	oM = m.G2
	oN = m.G2
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	*(*int32)(unsafe.Add(a, uint32(oM))) = oO - 8
	oP = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(oP)))
	oQ = *(*int32)(unsafe.Add(a, uint32(gk)))
	oR = *(*int32)(unsafe.Add(a, uint32(gk)+4))
	gl = oQ
	gm = oR
	goto fM
fW:
	o8 = m.G2
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)))
	*(*int32)(unsafe.Add(a, uint32(o9))) = 0
	pa = m.G2
	pb = m.G2
	pc = *(*int32)(unsafe.Add(a, uint32(pb)))
	*(*int32)(unsafe.Add(a, uint32(pa))) = pc + 4
	pd = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(pd)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = bZ
	*(*int32)(unsafe.Add(a, uint32(gt)+4)) = bY
	pe = m.G2
	pf = m.G2
	pg = *(*int32)(unsafe.Add(a, uint32(pf)))
	*(*int32)(unsafe.Add(a, uint32(pe))) = pg + 8
	gu = 0
	goto S
fN:
	oT = m.G2
	oU = m.G2
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	*(*int32)(unsafe.Add(a, uint32(oT))) = oV - 4
	oW = m.G2
	oX = *(*int32)(unsafe.Add(a, uint32(oW)))
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	gn = oY
	goto fO
fP:
	o0 = m.G0
	gp = o0 - 16
	m.G0 = gp
	o1 = *(*int32)(unsafe.Add(a, _consts[55]))
	bX = o1
	bY = gp
	goto fQ
fR:
	if bX == 0 {
		goto fX
	}
	o3 = *(*int32)(unsafe.Add(a, _consts[56]))
	if o3 == 0 {
		dz = bX
		goto R
	}
	gq = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bY)+12)) = gq
	bZ = gq
	goto fS
fX:
	dz = 18709248
	goto R
fT:
	m.StepsLeft = b - 1
	o5 = Fn8865(m, bZ)
	a = m.M
	b = m.StepsLeft
	o6 = m.G1
	if o6 == 1 {
		goto fW
	}
	gs = o5
	goto fU
fV:
	m.G0 = bY + 16
	gu = dz
	goto S
b7:
	pj = base.B2i32(C == 0)
	if C == 0 {
		dB = pj
		goto l
	}
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(C+72))))
	if gv != 0 {
		dB = gv
		goto l
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(C+73))))
	if dA != 0 {
		dB = dA
		goto l
	}
	an = dA
	b0 = d + 16
	goto s
l:
	dC = dB
	goto b8
b9:
	m.StepsLeft = b - 1
	pl = Fn3392(m, d, C)
	a = m.M
	b = m.StepsLeft
	pm = m.G1
	if pm == 1 {
		f = c
		g = n
		h = C
		i = dC
		j = o
		k = 14
		goto a
	}
	gw = pl
	goto ca
cb:
	*(*int32)(unsafe.Add(a, uint32(b0+32))) = n
	po = base.B2i32(n == 0)
	if n == 0 {
		b1 = n
		ao = po
		P = an
		D = o
		goto f
	}
	dD = n & 3
	if dD != 0 {
		b1 = n
		ao = dD
		P = an
		D = o
		goto f
	}
	dE = dD
	goto cc
cd:
	m.StepsLeft = b - 1
	Fn4467(m, d, n)
	a = m.M
	b = m.StepsLeft
	pq = m.G1
	if pq == 1 {
		f = c
		g = n
		h = dE
		i = an
		j = o
		k = 15
		goto a
	}
	goto ce
cf:
	ps = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	dF = base.B2i32(ps&1 == 0)
	goto cg
ch:
	if dF == 0 {
		goto fY
	}
fZ:
	aL = ao
	v = P
	p = D
	cc = d + 16
	goto t
f0:
	dG = gx
	goto ci
fY:
	gx = *(*int32)(unsafe.Add(a, uint32(d+96)))
	if gx != 0 {
		goto f0
	}
	goto fZ
cj:
	dH = 0
	pv = m.G1
	if pv == 2 {
		goto f1
	}
	gz = dH
	gA = dH
f2:
	pC = m.G1
	if pC == 2 {
		goto f3
	}
	gB = dH
f4:
	pJ = m.G1
	if pJ == 0 {
		goto f5
	}
	b2 = gz
	b3 = gA
f6:
	pM = m.G1
	if pM == 0 {
		goto f7
	}
	b4 = b2
f8:
	pO = m.G1
	gE = 0
	if base.B2i32(pO == gE)|base.B2i32(gB == gE) != 0 {
		goto f9
	}
	gF = b4
ga:
	dI = gF
T:
	pR = m.G1
	if pR == 0 {
		goto gb
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	p1 = m.G1
	if p1 == 1 {
		f = c
		g = dG
		h = ao
		i = P
		j = D
		k = 16
		goto a
	}
	u = gH
	goto ck
f1:
	pw = m.G2
	px = m.G2
	py = *(*int32)(unsafe.Add(a, uint32(px)))
	*(*int32)(unsafe.Add(a, uint32(pw))) = py - 8
	pz = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(pz)))
	pA = *(*int32)(unsafe.Add(a, uint32(gy)))
	pB = *(*int32)(unsafe.Add(a, uint32(gy)+4))
	gz = pA
	gA = pB
	goto f2
gc:
	pS = m.G2
	pT = *(*int32)(unsafe.Add(a, uint32(pS)))
	*(*int32)(unsafe.Add(a, uint32(pT))) = 0
	pU = m.G2
	pV = m.G2
	pW = *(*int32)(unsafe.Add(a, uint32(pV)))
	*(*int32)(unsafe.Add(a, uint32(pU))) = pW + 4
	pX = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(pX)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = b4
	*(*int32)(unsafe.Add(a, uint32(gG)+4)) = b3
	pY = m.G2
	pZ = m.G2
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)))
	*(*int32)(unsafe.Add(a, uint32(pY))) = p0 + 8
	gH = 0
	goto U
f3:
	pD = m.G2
	pE = m.G2
	pF = *(*int32)(unsafe.Add(a, uint32(pE)))
	*(*int32)(unsafe.Add(a, uint32(pD))) = pF - 4
	pG = m.G2
	pH = *(*int32)(unsafe.Add(a, uint32(pG)))
	pI = *(*int32)(unsafe.Add(a, uint32(pH)))
	gB = pI
	goto f4
f5:
	pK = m.G0
	gC = pK - 16
	m.G0 = gC
	pL = *(*int32)(unsafe.Add(a, _consts[55]))
	b2 = pL
	b3 = gC
	goto f6
f7:
	if b2 == 0 {
		goto gd
	}
	pN = *(*int32)(unsafe.Add(a, _consts[56]))
	if pN == 0 {
		dI = b2
		goto T
	}
	gD = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b3)+12)) = gD
	b4 = gD
	goto f8
gd:
	dI = 18709248
	goto T
f9:
	m.StepsLeft = b - 1
	pP = Fn8865(m, b4)
	a = m.M
	b = m.StepsLeft
	pQ = m.G1
	if pQ == 1 {
		goto gc
	}
	gF = pP
	goto ga
gb:
	m.G0 = b3 + 16
	gH = dI
	goto U
cl:
	if u == 0 {
		goto V
	}
	p3 = int32(*(*uint8)(unsafe.Add(a, uint32(u+72))))
	if p3 != 0 {
		goto V
	}
	p4 = int32(*(*uint8)(unsafe.Add(a, uint32(u+73))))
	if p4 == 0 {
		aL = u
		v = P
		p = D
		cc = d + 16
		goto t
	}
V:
	p5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	gI = 0
	ap = gI
	b5 = base.B2i32(p5&1 == gI)
	goto cm
cn:
	if b5 != 0 {
		aq = ap
		b9 = u
		ca = b5
		cb = D
		goto g
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(d+96)))
	p7 = base.B2i32(b6 == 0)
	if b6 == 0 {
		aq = ap
		b9 = u
		ca = b6
		cb = p7
		goto g
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(u)))
	b7 = p8
	aJ = b6
	aK = l + 8
	goto co
cp:
	m.StepsLeft = b - 1
	qa = Fn7464(m, aJ, b7, aK)
	a = m.M
	b = m.StepsLeft
	qb = m.G1
	if qb == 1 {
		f = c
		g = ap
		h = b7
		i = aJ
		j = aK
		k = 17
		goto a
	}
	b8 = qa
	goto cq
cr:
	gJ = base.B2i32(b8 == 0)
	if b8 == 0 {
		aq = ap
		b9 = gJ
		ca = aJ
		cb = aK
		goto g
	}
	qd = *(*int32)(unsafe.Add(a, uint32(l)+8))
	gK = qd
	gL = gJ
	goto cs
ct:
	gO = b9
	gP = aq
	goto cw
cu:
	gN = aq
	goto cv
cx:
	gQ = *(*int32)(unsafe.Add(a, uint32(cc+16)))
	qg = *(*int32)(unsafe.Add(a, uint32(gQ+12)))
	m.StepsLeft = b - 1
	Fn4541(m, qg)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4541(m, gQ)
	a = m.M
	b = m.StepsLeft
	qh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	cd = base.B2i32(qh&64 == 0)
	goto cy
cz:
	dJ = 0
	qk = m.G1
	if qk == 2 {
		goto ge
	}
	gS = dJ
	gT = dJ
gf:
	qr = m.G1
	if qr == 2 {
		goto gg
	}
	gU = dJ
gh:
	qy = m.G1
	if qy == 0 {
		goto gi
	}
	ce = gS
	cf = gT
gj:
	qB = m.G1
	if qB == 0 {
		goto gk
	}
	cg = ce
gl:
	qD = m.G1
	gX = 0
	if base.B2i32(qD == gX)|base.B2i32(gU == gX) != 0 {
		goto gm
	}
	gY = cg
gn:
	dK = gY
W:
	qG = m.G1
	if qG == 0 {
		goto gp
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	qQ = m.G1
	if qQ == 1 {
		f = c
		g = cd
		h = aL
		i = v
		j = p
		k = 18
		goto a
	}
	E = g0
	goto cA
ge:
	ql = m.G2
	qm = m.G2
	qn = *(*int32)(unsafe.Add(a, uint32(qm)))
	*(*int32)(unsafe.Add(a, uint32(ql))) = qn - 8
	qo = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(qo)))
	qp = *(*int32)(unsafe.Add(a, uint32(gR)))
	qq = *(*int32)(unsafe.Add(a, uint32(gR)+4))
	gS = qp
	gT = qq
	goto gf
gq:
	qH = m.G2
	qI = *(*int32)(unsafe.Add(a, uint32(qH)))
	*(*int32)(unsafe.Add(a, uint32(qI))) = 0
	qJ = m.G2
	qK = m.G2
	qL = *(*int32)(unsafe.Add(a, uint32(qK)))
	*(*int32)(unsafe.Add(a, uint32(qJ))) = qL + 4
	qM = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(qM)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = cg
	*(*int32)(unsafe.Add(a, uint32(gZ)+4)) = cf
	qN = m.G2
	qO = m.G2
	qP = *(*int32)(unsafe.Add(a, uint32(qO)))
	*(*int32)(unsafe.Add(a, uint32(qN))) = qP + 8
	g0 = 0
	goto X
gg:
	qs = m.G2
	qt = m.G2
	qu = *(*int32)(unsafe.Add(a, uint32(qt)))
	*(*int32)(unsafe.Add(a, uint32(qs))) = qu - 4
	qv = m.G2
	qw = *(*int32)(unsafe.Add(a, uint32(qv)))
	qx = *(*int32)(unsafe.Add(a, uint32(qw)))
	gU = qx
	goto gh
gi:
	qz = m.G0
	gV = qz - 16
	m.G0 = gV
	qA = *(*int32)(unsafe.Add(a, _consts[55]))
	ce = qA
	cf = gV
	goto gj
gk:
	if ce == 0 {
		goto gr
	}
	qC = *(*int32)(unsafe.Add(a, _consts[56]))
	if qC == 0 {
		dK = ce
		goto W
	}
	gW = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(cf)+12)) = gW
	cg = gW
	goto gl
gr:
	dK = 18709248
	goto W
gm:
	m.StepsLeft = b - 1
	qE = Fn8865(m, cg)
	a = m.M
	b = m.StepsLeft
	qF = m.G1
	if qF == 1 {
		goto gq
	}
	gY = qE
	goto gn
gp:
	m.G0 = cf + 16
	g0 = dK
	goto X
cB:
	qS = base.B2i32(E == 0)
	if E == 0 {
		dM = qS
		goto m
	}
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(E+72))))
	if g1 != 0 {
		dM = g1
		goto m
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(E+73))))
	if dL != 0 {
		dM = dL
		goto m
	}
	ar = dL
	ch = d + 16
	goto u
m:
	dN = dM
	goto cC
cD:
	m.StepsLeft = b - 1
	qU = Fn3392(m, d, E)
	a = m.M
	b = m.StepsLeft
	qV = m.G1
	if qV == 1 {
		f = c
		g = E
		h = dN
		i = v
		j = p
		k = 19
		goto a
	}
	g2 = qU
	goto cE
cF:
	*(*int32)(unsafe.Add(a, uint32(ch+16))) = 0
	dO = d & 3
	goto cG
cH:
	g3 = *(*int32)(unsafe.Add(a, uint32(d)))
	g4 = base.B2i32(g3&31 == 28)
	if g3&31 == 28 {
		g5 = g4
		goto cL
	}
	dP = g4
	goto cI
cJ:
	m.StepsLeft = b - 1
	Fn8577(m, d, c)
	a = m.M
	b = m.StepsLeft
	qZ = m.G1
	if qZ == 1 {
		f = c
		g = dP
		h = ar
		i = v
		j = p
		k = 20
		goto a
	}
	goto cK
cM:
	q1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	dQ = base.B2i32(q1&1 == 0)
	goto cN
cO:
	if dQ == 0 {
		goto gs
	}
gt:
	aO = ar
	au = v
	F = p
	cs = c + 16
	goto v
gu:
	dR = g6
	goto cP
gs:
	g6 = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if g6 != 0 {
		goto gu
	}
	goto gt
cQ:
	dS = 0
	q4 = m.G1
	if q4 == 2 {
		goto gv
	}
	g8 = dS
	g9 = dS
gw:
	rb = m.G1
	if rb == 2 {
		goto gx
	}
	ha = dS
gy:
	ri = m.G1
	if ri == 0 {
		goto gz
	}
	ci = g8
	cj = g9
gA:
	rl = m.G1
	if rl == 0 {
		goto gB
	}
	ck = ci
gC:
	rn = m.G1
	hd = 0
	if base.B2i32(rn == hd)|base.B2i32(ha == hd) != 0 {
		goto gD
	}
	he = ck
gE:
	dT = he
Y:
	rq = m.G1
	if rq == 0 {
		goto gF
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	rA = m.G1
	if rA == 1 {
		f = c
		g = dR
		h = ar
		i = v
		j = p
		k = 21
		goto a
	}
	w = hg
	goto cR
gv:
	q5 = m.G2
	q6 = m.G2
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)))
	*(*int32)(unsafe.Add(a, uint32(q5))) = q7 - 8
	q8 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(q8)))
	q9 = *(*int32)(unsafe.Add(a, uint32(g7)))
	ra = *(*int32)(unsafe.Add(a, uint32(g7)+4))
	g8 = q9
	g9 = ra
	goto gw
gG:
	rr = m.G2
	rs = *(*int32)(unsafe.Add(a, uint32(rr)))
	*(*int32)(unsafe.Add(a, uint32(rs))) = 0
	rt = m.G2
	ru = m.G2
	rv = *(*int32)(unsafe.Add(a, uint32(ru)))
	*(*int32)(unsafe.Add(a, uint32(rt))) = rv + 4
	rw = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(rw)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = ck
	*(*int32)(unsafe.Add(a, uint32(hf)+4)) = cj
	rx = m.G2
	ry = m.G2
	rz = *(*int32)(unsafe.Add(a, uint32(ry)))
	*(*int32)(unsafe.Add(a, uint32(rx))) = rz + 8
	hg = 0
	goto Z
gx:
	rc = m.G2
	rd = m.G2
	re = *(*int32)(unsafe.Add(a, uint32(rd)))
	*(*int32)(unsafe.Add(a, uint32(rc))) = re - 4
	rf = m.G2
	rg = *(*int32)(unsafe.Add(a, uint32(rf)))
	rh = *(*int32)(unsafe.Add(a, uint32(rg)))
	ha = rh
	goto gy
gz:
	rj = m.G0
	hb = rj - 16
	m.G0 = hb
	rk = *(*int32)(unsafe.Add(a, _consts[55]))
	ci = rk
	cj = hb
	goto gA
gB:
	if ci == 0 {
		goto gH
	}
	rm = *(*int32)(unsafe.Add(a, _consts[56]))
	if rm == 0 {
		dT = ci
		goto Y
	}
	hc = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(cj)+12)) = hc
	ck = hc
	goto gC
gH:
	dT = 18709248
	goto Y
gD:
	m.StepsLeft = b - 1
	ro = Fn8865(m, ck)
	a = m.M
	b = m.StepsLeft
	rp = m.G1
	if rp == 1 {
		goto gG
	}
	he = ro
	goto gE
gF:
	m.G0 = cj + 16
	hg = dT
	goto Z
cS:
	if w == 0 {
		goto aa
	}
	rC = int32(*(*uint8)(unsafe.Add(a, uint32(w+72))))
	if rC != 0 {
		goto aa
	}
	rD = int32(*(*uint8)(unsafe.Add(a, uint32(w+73))))
	if rD == 0 {
		aO = w
		au = v
		F = p
		cs = c + 16
		goto v
	}
aa:
	rE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	hh = 0
	as = hh
	cl = base.B2i32(rE&1 == hh)
	goto cT
cU:
	if cl != 0 {
		at = as
		cp = w
		cq = cl
		cr = p
		goto h
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c+96)))
	rG = base.B2i32(cm == 0)
	if cm == 0 {
		at = as
		cp = w
		cq = cm
		cr = rG
		goto h
	}
	rH = *(*int32)(unsafe.Add(a, uint32(w)))
	cn = rH
	aM = cm
	aN = l + 8
	goto cV
cW:
	m.StepsLeft = b - 1
	rJ = Fn7464(m, aM, cn, aN)
	a = m.M
	b = m.StepsLeft
	rK = m.G1
	if rK == 1 {
		f = c
		g = as
		h = cn
		i = aM
		j = aN
		k = 22
		goto a
	}
	co = rJ
	goto cX
cY:
	hi = base.B2i32(co == 0)
	if co == 0 {
		at = as
		cp = hi
		cq = aM
		cr = aN
		goto h
	}
	rM = *(*int32)(unsafe.Add(a, uint32(l)+8))
	hj = rM
	hk = hi
	goto cZ
c0:
	hn = cp
	ho = at
	goto c3
c1:
	hm = at
	goto c2
c4:
	rP = *(*int32)(unsafe.Add(a, uint32(cs+20)))
	dU = base.B2i32(rP == 0)
	goto c5
c6:
	if dU != 0 {
		goto y
	}
	rR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	ct = base.B2i32(rR&1 == 0)
	goto c7
c8:
	if ct == 0 {
		goto gI
	}
	hp = ct
gJ:
	d0 = hp
	aR = aO
	G = au
	H = F
	cD = c + 16
	goto w
gK:
	dW = dV
	goto c9
gI:
	dV = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if dV != 0 {
		goto gK
	}
	hp = dV
	goto gJ
da:
	dX = 0
	rU = m.G1
	if rU == 2 {
		goto gL
	}
	hr = dX
	hs = dX
gM:
	r1 = m.G1
	if r1 == 2 {
		goto gN
	}
	ht = dX
gO:
	r8 = m.G1
	if r8 == 0 {
		goto gP
	}
	cu = hr
	cv = hs
gQ:
	sb = m.G1
	if sb == 0 {
		goto gR
	}
	cw = cu
gS:
	sd = m.G1
	hw = 0
	if base.B2i32(sd == hw)|base.B2i32(ht == hw) != 0 {
		goto gT
	}
	hx = cw
gU:
	dY = hx
ab:
	sg = m.G1
	if sg == 0 {
		goto gV
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	sq = m.G1
	if sq == 1 {
		f = c
		g = dW
		h = aO
		i = au
		j = F
		k = 23
		goto a
	}
	x = hz
	goto db
gL:
	rV = m.G2
	rW = m.G2
	rX = *(*int32)(unsafe.Add(a, uint32(rW)))
	*(*int32)(unsafe.Add(a, uint32(rV))) = rX - 8
	rY = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(rY)))
	rZ = *(*int32)(unsafe.Add(a, uint32(hq)))
	r0 = *(*int32)(unsafe.Add(a, uint32(hq)+4))
	hr = rZ
	hs = r0
	goto gM
gW:
	sh = m.G2
	si = *(*int32)(unsafe.Add(a, uint32(sh)))
	*(*int32)(unsafe.Add(a, uint32(si))) = 0
	sj = m.G2
	sk = m.G2
	sl = *(*int32)(unsafe.Add(a, uint32(sk)))
	*(*int32)(unsafe.Add(a, uint32(sj))) = sl + 4
	sm = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(sm)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = cw
	*(*int32)(unsafe.Add(a, uint32(hy)+4)) = cv
	sn = m.G2
	so = m.G2
	sp = *(*int32)(unsafe.Add(a, uint32(so)))
	*(*int32)(unsafe.Add(a, uint32(sn))) = sp + 8
	hz = 0
	goto ac
gN:
	r2 = m.G2
	r3 = m.G2
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)))
	*(*int32)(unsafe.Add(a, uint32(r2))) = r4 - 4
	r5 = m.G2
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)))
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)))
	ht = r7
	goto gO
gP:
	r9 = m.G0
	hu = r9 - 16
	m.G0 = hu
	sa = *(*int32)(unsafe.Add(a, _consts[55]))
	cu = sa
	cv = hu
	goto gQ
gR:
	if cu == 0 {
		goto gX
	}
	sc = *(*int32)(unsafe.Add(a, _consts[56]))
	if sc == 0 {
		dY = cu
		goto ab
	}
	hv = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(cv)+12)) = hv
	cw = hv
	goto gS
gX:
	dY = 18709248
	goto ab
gT:
	m.StepsLeft = b - 1
	se = Fn8865(m, cw)
	a = m.M
	b = m.StepsLeft
	sf = m.G1
	if sf == 1 {
		goto gW
	}
	hx = se
	goto gU
gV:
	m.G0 = cv + 16
	hz = dY
	goto ac
dc:
	if x == 0 {
		goto ad
	}
	ss = int32(*(*uint8)(unsafe.Add(a, uint32(x+72))))
	if ss != 0 {
		goto ad
	}
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(x+73))))
	if hA == 0 {
		d0 = hA
		aR = x
		G = au
		H = F
		cD = c + 16
		goto w
	}
ad:
	st = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	hB = 0
	av = hB
	cx = base.B2i32(st&1 == hB)
	goto dd
de:
	if cx != 0 {
		aw = av
		cA = x
		cB = cx
		cC = F
		goto i
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if dZ == 0 {
		aw = av
		cA = x
		cB = dZ
		cC = F
		goto i
	}
	sv = *(*int32)(unsafe.Add(a, uint32(x)))
	cy = sv
	aP = dZ
	aQ = l + 8
	goto df
dg:
	m.StepsLeft = b - 1
	sx = Fn7464(m, aP, cy, aQ)
	a = m.M
	b = m.StepsLeft
	sy = m.G1
	if sy == 1 {
		f = c
		g = av
		h = cy
		i = aP
		j = aQ
		k = 24
		goto a
	}
	cz = sx
	goto dh
di:
	hC = base.B2i32(cz == 0)
	if cz == 0 {
		aw = av
		cA = hC
		cB = aP
		cC = aQ
		goto i
	}
	sA = *(*int32)(unsafe.Add(a, uint32(l)+8))
	hD = sA
	hE = hC
	goto dj
dk:
	hF = aw
	goto dl
dm:
	hG = c
	goto dn
do:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = d
	sD = *(*int32)(unsafe.Add(a, _consts[57]))
	sE = *(*int32)(unsafe.Add(a, uint32(cD+20)))
	Q = sE
	cE = sD
	goto dp
dq:
	if cE != 0 {
		hZ = cE
		goto du
	}
	cF = l + 4
	goto dr
ds:
	aS = 0
	sH = m.G1
	if sH == 2 {
		goto gY
	}
	cH = cF
	hH = aS
	hI = aS
	hJ = aS
gZ:
	sQ = m.G1
	if sQ == 2 {
		goto g0
	}
	hK = aS
g1:
	sX = m.G1
	if sX == 0 {
		goto g2
	}
	hQ = aS
	cJ = hH
	hR = hI
	cK = hJ
g3:
	s1 = m.G1
	if s1 == 0 {
		goto g4
	}
	d3 = hR
g5:
	s4 = m.G1
	hY = 0
	if base.B2i32(s4 == hY)|base.B2i32(hK == hY) != 0 {
		goto g6
	}
ae:
	s6 = m.G1
	if s6 == 0 {
		goto g7
	}
af:
	tg = m.G1
	if tg == 1 {
		f = Q
		g = cF
		h = aR
		i = G
		j = H
		k = 25
		goto a
	}
	goto dt
gY:
	sI = m.G2
	sJ = m.G2
	sK = *(*int32)(unsafe.Add(a, uint32(sJ)))
	*(*int32)(unsafe.Add(a, uint32(sI))) = sK - 16
	sL = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(sL)))
	sM = *(*int32)(unsafe.Add(a, uint32(cG)))
	sN = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	sO = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	sP = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	cH = sM
	hH = sP
	hI = sN
	hJ = sO
	goto gZ
g8:
	s7 = m.G2
	s8 = *(*int32)(unsafe.Add(a, uint32(s7)))
	*(*int32)(unsafe.Add(a, uint32(s8))) = 0
	s9 = m.G2
	ta = m.G2
	tb = *(*int32)(unsafe.Add(a, uint32(ta)))
	*(*int32)(unsafe.Add(a, uint32(s9))) = tb + 4
	tc = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(tc)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cH
	*(*int32)(unsafe.Add(a, uint32(cL)+4)) = d3
	*(*int32)(unsafe.Add(a, uint32(cL)+8)) = cK
	*(*int32)(unsafe.Add(a, uint32(cL)+12)) = cJ
	td = m.G2
	te = m.G2
	tf = *(*int32)(unsafe.Add(a, uint32(te)))
	*(*int32)(unsafe.Add(a, uint32(td))) = tf + 16
	goto af
g0:
	sR = m.G2
	sS = m.G2
	sT = *(*int32)(unsafe.Add(a, uint32(sS)))
	*(*int32)(unsafe.Add(a, uint32(sR))) = sT - 4
	sU = m.G2
	sV = *(*int32)(unsafe.Add(a, uint32(sU)))
	sW = *(*int32)(unsafe.Add(a, uint32(sV)))
	hK = sW
	goto g1
g2:
	sY = m.G0
	d1 = sY - 16
	m.G0 = d1
	hL = *(*int32)(unsafe.Add(a, _consts[58]))
	hM = *(*int32)(unsafe.Add(a, _consts[57]))
	if hM != 0 {
		cI = hM
		goto ag
	}
	hN = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(d1)+8)) = hN
	hO = 0
	hP = *(*int32)(unsafe.Add(a, uint32(hN+28)))
	if hP == hO {
		cI = hO
		goto ag
	}
	sZ = *(*int32)(unsafe.Add(a, uint32(hP+12)))
	cI = sZ
ag:
	s0 = *(*int32)(unsafe.Add(a, uint32(hL+44)))
	hQ = base.B2i32(cI != s0)
	cJ = d1
	hR = cI
	cK = hL
	goto g3
g4:
	if hQ == 0 {
		goto g9
	}
	hU = *(*int32)(unsafe.Add(a, _consts[57]))
	if hU != 0 {
		d2 = hU
		goto ah
	}
	hV = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(cJ)+12)) = hV
	hW = 0
	hX = *(*int32)(unsafe.Add(a, uint32(hV+28)))
	if hX == hW {
		d2 = hW
		goto ah
	}
	s3 = *(*int32)(unsafe.Add(a, uint32(hX+12)))
	d2 = s3
ah:
	d3 = d2
	goto g5
g9:
	hS = cK + 48
	s2 = *(*int32)(unsafe.Add(a, uint32(hS)))
	hT = s2 + 1
	*(*int32)(unsafe.Add(a, uint32(hS))) = hT
	*(*int32)(unsafe.Add(a, uint32(cH))) = hT
	goto ae
g6:
	m.StepsLeft = b - 1
	Fn9086(m, d3, cK, cH)
	a = m.M
	b = m.StepsLeft
	s5 = m.G1
	if s5 == 1 {
		goto g8
	}
	goto ae
g7:
	m.G0 = cJ + 16
	goto af
dv:
	ti = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	cM = ti
	goto dw
dx:
	d4 = 0
	tk = m.G1
	if tk == 2 {
		goto ha
	}
	R = cM
	d6 = d4
	d7 = d4
hb:
	ts = m.G1
	if ts == 2 {
		goto hc
	}
	d8 = d4
hd:
	tz = m.G1
	h0 = 0
	if base.B2i32(tz == h0)|base.B2i32(d8 == h0) != 0 {
		goto he
	}
	S = d7
hf:
	tC = m.G1
	if tC == 0 {
		goto hg
	}
	d9 = d6
hh:
	tD = m.G1
	if tD == 0 {
		goto hi
	}
	cN = R
	h9 = d9
hj:
	tE = m.G1
	if base.B2i32(tE == 0)|base.B2i32(d8 == 1) != 0 {
		goto hk
	}
	ia = cN
hl:
	tH = m.G1
	if tH == 0 {
		goto hm
	}
ai:
	tI = m.G1
	if tI == 0 {
		goto hn
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	tS = m.G1
	if tS == 1 {
		f = Q
		g = cM
		h = aR
		i = G
		j = H
		k = 26
		goto a
	}
	T = ig
	goto dy
ha:
	tl = m.G2
	tm = m.G2
	tn = *(*int32)(unsafe.Add(a, uint32(tm)))
	*(*int32)(unsafe.Add(a, uint32(tl))) = tn - 12
	to = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(to)))
	tp = *(*int32)(unsafe.Add(a, uint32(d5)))
	tq = *(*int32)(unsafe.Add(a, uint32(d5)+4))
	tr = *(*int32)(unsafe.Add(a, uint32(d5)+8))
	R = tp
	d6 = tq
	d7 = tr
	goto hb
ak:
	tJ = m.G2
	tK = *(*int32)(unsafe.Add(a, uint32(tJ)))
	*(*int32)(unsafe.Add(a, uint32(tK))) = ie
	tL = m.G2
	tM = m.G2
	tN = *(*int32)(unsafe.Add(a, uint32(tM)))
	*(*int32)(unsafe.Add(a, uint32(tL))) = tN + 4
	tO = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(tO)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ib
	*(*int32)(unsafe.Add(a, uint32(ec)+4)) = ic
	*(*int32)(unsafe.Add(a, uint32(ec)+8)) = id
	tP = m.G2
	tQ = m.G2
	tR = *(*int32)(unsafe.Add(a, uint32(tQ)))
	*(*int32)(unsafe.Add(a, uint32(tP))) = tR + 12
	ig = 0
	goto aj
hc:
	tt = m.G2
	tu = m.G2
	tv = *(*int32)(unsafe.Add(a, uint32(tu)))
	*(*int32)(unsafe.Add(a, uint32(tt))) = tv - 4
	tw = m.G2
	tx = *(*int32)(unsafe.Add(a, uint32(tw)))
	ty = *(*int32)(unsafe.Add(a, uint32(tx)))
	d8 = ty
	goto hd
he:
	m.StepsLeft = b - 1
	tA = Fn4592(m, 16)
	a = m.M
	b = m.StepsLeft
	tB = m.G1
	if tB == 1 {
		ib = R
		ic = d6
		id = d7
		ie = 0
		goto ak
	}
	S = tA
	goto hf
hg:
	iw = 0
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = iw
	*(*int64)(unsafe.Add(a, uint32(S))) = iw
	d9 = base.B2i32(R <= 0)
	goto hh
hi:
	if d9 != 0 {
		goto ai
	}
	ea = 2
	h1 = 3
	h2 = int32(uint32(R) >> (uint(h1) % 32))
	h3 = h2 | int32(uint32(int32(uint32(R)>>(uint(ea)%32))|R|h2)>>(uint(ea)%32))
	h4 = 4
	h5 = h3 | int32(uint32(h3)>>(uint(h4)%32))
	h6 = h5 | int32(uint32(h5)>>8)
	h7 = int32(uint32(h6) >> 16)
	h8 = (h6|h7)<<(uint(ea)%32) + h4
	*(*int32)(unsafe.Add(a, uint32(S))) = h8
	cN = h8 << (uint(h1) % 32)
	h9 = h7
	goto hj
hk:
	eb = 1
	m.StepsLeft = b - 1
	tF = Fn4475(m, eb, cN)
	a = m.M
	b = m.StepsLeft
	tG = m.G1
	if tG == eb {
		ib = cN
		ic = h9
		id = S
		ie = eb
		goto ak
	}
	ia = tF
	goto hl
hm:
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = ia
	goto ai
hn:
	ig = S
	goto aj
dz:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = T
	ax = l + 8
	goto dA
dB:
	m.StepsLeft = b - 1
	Fn7978(m, Q, 1820, ax)
	a = m.M
	b = m.StepsLeft
	tV = m.G1
	if tV == 1 {
		f = Q
		g = T
		h = ax
		i = G
		j = H
		k = 27
		goto a
	}
	goto dC
dD:
	tX = *(*int32)(unsafe.Add(a, _consts[57]))
	if tX == 0 {
		goto ho
	}
hp:
	t2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	aT = t2 & 64
	goto dE
ho:
	cO = *(*int32)(unsafe.Add(a, _consts[58]))
	tY = *(*int32)(unsafe.Add(a, uint32(cO+184)))
	tZ = *(*int32)(unsafe.Add(a, uint32(cO+44)))
	if tY == tZ {
	}
	ed = cO + 48
	t0 = *(*int32)(unsafe.Add(a, uint32(ed)))
	ih = t0 - 1
	*(*int32)(unsafe.Add(a, uint32(ed))) = ih
	*(*int32)(unsafe.Add(a, uint32(l+4))) = ih
	t1 = *(*int32)(unsafe.Add(a, uint32(ed)))
	if t1 == 0 {
		goto hq
	}
hr:
	goto hp
hq:
	*(*int32)(unsafe.Add(a, uint32(cO+44))) = 0
	goto hr
dF:
	ii = t3
	goto dG
dH:
	t4 = m.G1
	if base.B2i32(t4 == 0)|base.B2i32(e == 28) != 0 {
		goto hs
	}
	U = aT
ht:
	uC = m.G1
	if uC == 0 {
		goto hu
	}
hv:
	uF = m.G1
	if base.B2i32(uF == 0)|base.B2i32(e == 29) != 0 {
		goto hw
	}
	eg = U
hx:
	uI = m.G1
	if uI == 0 {
		cS = eg
		goto x
	}
	it = eg
	goto dI
hs:
	ee = 0
	t5 = m.G1
	if t5 == 2 {
		goto hy
	}
	ik = ee
	il = ee
hz:
	uc = m.G1
	if uc == 2 {
		goto hA
	}
	im = ee
hB:
	uj = m.G1
	if uj == 0 {
		goto hC
	}
	cP = ik
	cQ = il
hD:
	um = m.G1
	if um == 0 {
		goto hE
	}
	cR = cP
hF:
	uo = m.G1
	ip = 0
	if base.B2i32(uo == ip)|base.B2i32(im == ip) != 0 {
		goto hG
	}
	iq = cR
hH:
	ef = iq
al:
	ur = m.G1
	if ur == 0 {
		goto hI
	}
	base.Wasm_trap_unreachable()
	for {
	}
am:
	uB = m.G1
	if uB == 1 {
		f = aT
		g = T
		h = ax
		i = G
		j = H
		k = 28
		goto a
	}
	U = is
	goto ht
hy:
	t6 = m.G2
	t7 = m.G2
	t8 = *(*int32)(unsafe.Add(a, uint32(t7)))
	*(*int32)(unsafe.Add(a, uint32(t6))) = t8 - 8
	t9 = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(t9)))
	ua = *(*int32)(unsafe.Add(a, uint32(ij)))
	ub = *(*int32)(unsafe.Add(a, uint32(ij)+4))
	ik = ua
	il = ub
	goto hz
hJ:
	us = m.G2
	ut = *(*int32)(unsafe.Add(a, uint32(us)))
	*(*int32)(unsafe.Add(a, uint32(ut))) = 0
	uu = m.G2
	uv = m.G2
	uw = *(*int32)(unsafe.Add(a, uint32(uv)))
	*(*int32)(unsafe.Add(a, uint32(uu))) = uw + 4
	ux = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(ux)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = cR
	*(*int32)(unsafe.Add(a, uint32(ir)+4)) = cQ
	uy = m.G2
	uz = m.G2
	uA = *(*int32)(unsafe.Add(a, uint32(uz)))
	*(*int32)(unsafe.Add(a, uint32(uy))) = uA + 8
	is = 0
	goto am
hA:
	ud = m.G2
	ue = m.G2
	uf = *(*int32)(unsafe.Add(a, uint32(ue)))
	*(*int32)(unsafe.Add(a, uint32(ud))) = uf - 4
	ug = m.G2
	uh = *(*int32)(unsafe.Add(a, uint32(ug)))
	ui = *(*int32)(unsafe.Add(a, uint32(uh)))
	im = ui
	goto hB
hC:
	uk = m.G0
	in = uk - 16
	m.G0 = in
	ul = *(*int32)(unsafe.Add(a, _consts[55]))
	cP = ul
	cQ = in
	goto hD
hE:
	if cP == 0 {
		goto hK
	}
	un = *(*int32)(unsafe.Add(a, _consts[56]))
	if un == 0 {
		ef = cP
		goto al
	}
	io = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(cQ)+12)) = io
	cR = io
	goto hF
hK:
	ef = 18709248
	goto al
hG:
	m.StepsLeft = b - 1
	up = Fn8865(m, cR)
	a = m.M
	b = m.StepsLeft
	uq = m.G1
	if uq == 1 {
		goto hJ
	}
	iq = up
	goto hH
hI:
	m.G0 = cQ + 16
	is = ef
	goto am
hu:
	if U == 0 {
		goto an
	}
	uD = int32(*(*uint8)(unsafe.Add(a, uint32(U+72))))
	if uD != 0 {
		goto an
	}
	uE = int32(*(*uint8)(unsafe.Add(a, uint32(U+73))))
	if uE == 0 {
		cS = d + 16
		goto x
	}
an:
	goto hv
hw:
	m.StepsLeft = b - 1
	uG = Fn3392(m, d, U)
	a = m.M
	b = m.StepsLeft
	uH = m.G1
	if uH == 1 {
		f = U
		g = T
		h = ax
		i = G
		j = H
		k = 29
		goto a
	}
	eg = uG
	goto hx
dJ:
	iu = it
	goto dK
dL:
	*(*int32)(unsafe.Add(a, uint32(cS+20))) = T
	goto dM
dN:
	m.StepsLeft = b - 1
	Fn4544(m, d)
	a = m.M
	b = m.StepsLeft
	uM = m.G1
	if uM == 1 {
		f = cS
		g = T
		h = ax
		i = G
		j = H
		k = 30
		goto a
	}
	goto y
dO:
	m.G0 = l + 16
	goto dP
}
func Fn5081(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aS, nl, nm, nn, no, np, aI, nq, nr, ns, nt, nu, nv, nw, nx, ny int32
	var nz, aZ, aj, bW, iA, iB, ap, ak, al, am, an, nA, nB, nC, nD, nE int32
	var nF, nG, ao, nH, iC, cL, bt, nI, iD, eG, cM, aq, nJ, iE, iF, iG int32
	var eH, eI, eJ, eK, nK, iH, eL, nL, nM, nN, nO, nP, bu, nQ, nR, nS int32
	var nT, nU, nV, cN, cO, eM, cP, eN, iI, nW, bX, nX, nY, nZ, n0, n1 int32
	var n2, n3, eO, n4, iJ, eP, n5, n6, aJ, n7, n8, iK, bY, n9, eQ, eR int32
	var iL, oa, eS, iM, ob, iN, oc, od, iO, iP, iQ, iR, oe, of, og, oh int32
	var oi, oj, bv, ok, ol, om, iS, on, iT, cQ, iU, oo, bw, op, oq, cR int32
	var or, os, ot, ou, ov, ow, cS, ox, oy, oz, oA, cT, eT, eU, eV, oB int32
	var oC, oD, oE, oF, oG, oH, oI, iV, iW, oJ, oK, iX, oL, oM, oN, oO int32
	var oP, oQ, oR, cU, oS, oT, oU, iY, iZ, oV, eW, oW, ar, as, oX, eX int32
	var eY, aT, eZ, oY, i0, oZ, o0, o1, bZ, i1, i2, e0, bx, o2, i3, o3 int32
	var o4, o5, o6, o7, o8, o9, aK, pa, pb, pc, pd, pe, pf, pg, by, ph int32
	var e1, pi, pj, pk, pl, pm, i4, i5, e2, pn, i6, i7, po, pp, pq, pr int32
	var cV, ps, i8, pt, pu, e3, pv, pw, px, py, cW, pz, pA, pB, i9, pC int32
	var pD, e4, pE, pF, pG, b0, b1, pH, pI, pJ, pK, pL, ja, pM, pN, pO int32
	var pP, pQ, pR, pS, cX, e5, pT, jb, jc, jd, je, jf, g, h, e, jg int32
	var i, j, l, n, e6, o, k, pU, pV, cY, pW, cZ, pX, p, q, pY int32
	var W, pZ, p0, p1, p2, p3, s, p4, p5, p6, p7, p8, p9, qa, qb, qc int32
	var qd, qe, qf, qg, qh, qi, qj, qk, jh, a0, ji, jj, c0, c, a1, d int32
	var c1, a2, jk, c2, a3, a4, a5, a6, a7, ql, qm, qn, qo, qp, qq, qr int32
	var r, qs, qt, e7, jl, bz, e8, f, aw, qu, jm, e9, qv, c3, c4, qw int32
	var jn, b2, qx, qy, qz, qA, qB, a8, qC, qD, qE, qF, qG, qH, qI, fa int32
	var b3, fb, jo, jp, c5, c6, qJ, qK, qL, qM, qN, qO, qP, c7, qQ, qR int32
	var jq, c8, c9, qS, qT, da, qU, jr, js, qV, qW, b4, qX, jt, db, qY int32
	var ju, qZ, jv, q0, bA, q1, jw, q2, jx, fc, fd, q3, q4, q5, fe, q6 int32
	var ff, fg, fh, fi, fj, q7, q8, q9, ra, rb, rc, a9, rd, re, rf, jy int32
	var rg, jz, dc, jA, dd, X, rh, jB, de, ba, ri, jC, jD, rj, df, dg int32
	var rk, b5, rl, rm, rn, ro, rp, bb, rq, rr, rs, rt, ru, rv, rw, fk int32
	var b6, fl, jE, jF, dh, di, rx, ry, rz, rA, rB, rC, rD, dj, rE, rF int32
	var jG, dk, dl, rG, rH, dm, rI, jH, jI, rJ, rK, b7, rL, jJ, dn, rM int32
	var jK, rN, jL, rO, bB, rP, jM, rQ, jN, fm, fn, rR, rS, rT, fo, rU int32
	var fp, fq, fr, fs, ft, rV, rW, rX, rY, rZ, r0, bc, r1, r2, r3, jO int32
	var jP, r4, jQ, jR, fu, at, r5, do, r6, jS, jT, jU, jV, bd, jW, aU int32
	var aN, aO, fv, aP, b8, b9, be, ca, r7, r8, dp, r9, fw, sa, sb, sc int32
	var sd, se, fx, sf, sg, sh, aQ, jX, fy, si, sj, sk, sl, sm, sn, so int32
	var fz, sp, sq, jY, jZ, sr, fA, fB, ss, j0, fC, st, su, bf, sv, fD int32
	var sw, sx, sy, sz, j1, sA, j2, j3, sB, j4, j5, j6, sC, sD, sE, sF int32
	var sG, sH, fE, sI, sJ, sK, fF, sL, dq, sM, dr, sN, sO, sP, ax, sQ int32
	var sR, ds, sS, sT, j7, sU, fG, fH, sV, sW, cb, sX, bC, dt, du, dv int32
	var sY, sZ, s0, cc, s1, s2, dw, fI, fJ, j8, j9, ka, dx, kb, fK, kc int32
	var kd, ke, kf, kg, kh, ki, kj, cd, dy, dz, dA, bg, bD, bh, bi, bj int32
	var bk, bl, s3, fL, s4, s5, s6, s7, s8, kk, s9, ta, kl, km, tb, tc int32
	var td, te, tf, tg, th, kn, ti, tj, fM, ko, fN, fO, tk, kp, tl, tm int32
	var tn, to, tp, tq, tr, ts, kq, tt, tu, tv, tw, tx, fP, ty, kr, ks int32
	var kt, ku, kv, bE, kw, kx, tz, tA, tB, tC, ky, kz, fQ, fR, fS, fT int32
	var fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, tD, kA, tE, tF, tG, tH int32
	var tI, kB, tJ, tK, f4, kC, tL, tM, tN, tO, tP, tQ, tR, kD, tS, tT int32
	var dB, tU, f5, f6, tV, kE, tW, tX, tY, tZ, t0, t1, t2, t3, kF, t4 int32
	var t5, t6, t7, t8, f7, f8, f9, dC, ga, gb, gc, gd, ge, gf, gg, gh int32
	var gi, t9, kG, ua, ub, uc, ud, ue, kH, uf, ug, gj, kI, uh, ui, uj int32
	var uk, ul, um, un, kJ, uo, up, dD, uq, gk, gl, ur, kK, us, ut, uu int32
	var uv, uw, ux, uy, uz, kL, uA, uB, uC, uD, uE, gm, kM, ce, gn, gp int32
	var gq, dE, gr, gs, gt, gu, gv, gw, uF, kN, kO, kP, kQ, gx, gy, kR int32
	var kS, kT, gz, kU, kV, kW, kX, kY, gA, uG, gB, kZ, k0, k1, k2, k3 int32
	var gC, k4, k5, k6, k7, bF, gD, dF, au, ay, az, aA, av, aB, aC, aD int32
	var aE, aF, uH, uI, dG, uJ, uK, k8, dH, uL, k9, uM, uN, gE, uO, gF int32
	var gG, uP, la, lb, dI, bG, aG, uQ, lc, uR, gH, uS, uT, uU, uV, uW int32
	var ld, uX, uY, le, gI, uZ, u0, u1, u2, u3, u4, u5, lf, u6, u7, gJ int32
	var u8, lg, u9, va, dJ, vb, lh, vc, vd, gK, gL, ve, vf, vg, vh, vi int32
	var vj, li, vk, vl, vm, lj, vn, cf, vo, vp, vq, vr, vs, vt, vu, lk int32
	var vv, vw, cg, gM, vx, vy, vz, vA, vB, vC, vD, vE, ll, vF, vG, vH int32
	var vI, lm, vJ, vK, vL, vM, vN, vO, ln, vP, vQ, vR, vS, vT, vU, lo int32
	var ch, vV, vW, dK, vX, vY, vZ, v0, v1, gN, v2, v3, v4, aV, ci, lp int32
	var v5, v6, v7, v8, v9, wa, wb, gO, wc, bH, wd, we, lq, lr, ls, dL int32
	var dM, wf, gP, lt, wg, lu, wh, wi, wj, lv, wk, lw, lx, dN, dO, wl int32
	var ly, wm, wn, lz, lA, lB, wo, wp, wq, wr, ws, wt, gQ, wu, wv, ww int32
	var lC, wx, gR, wy, dP, wz, lD, wA, bm, dQ, wB, cj, wC, wD, wE, wF int32
	var wG, ck, wH, wI, wJ, wK, aW, cl, lE, lF, wL, wM, wN, wO, wP, wQ int32
	var wR, gS, wS, wT, gT, lG, gU, bI, gV, wU, wV, lH, lI, lJ, dR, dS int32
	var wW, gW, lK, wX, lL, wY, wZ, w0, lM, w1, lN, lO, dT, dU, w2, lP int32
	var w3, w4, lQ, lR, lS, w5, w6, w7, w8, w9, xa, cm, xb, xc, xd, lT int32
	var xe, dV, xf, xg, cn, co, xh, xi, xj, gX, xk, dW, gY, dX, dY, xl int32
	var dZ, xm, xn, xo, lU, gZ, g0, d0, g1, g2, g3, g4, g5, g6, g7, g8 int32
	var g9, ha, hb, xp, xq, hc, xr, lV, lW, lX, xs, hd, xt, he, lY, lZ int32
	var hf, cp, xu, l3, d1, d2, xv, xw, d3, xx, xy, xz, xA, xB, xC, l4 int32
	var xD, xE, hg, hh, xF, xG, xH, xI, xJ, xK, xL, xM, l5, xN, xO, xP int32
	var xQ, xR, xS, xT, l6, xU, xV, xW, xX, l7, xY, l8, xZ, x0, hi, x1 int32
	var l9, ma, mb, x2, t, u, v, w, x, y, z, A, B, C, D, E int32
	var F, G, H, I, J, K, L, N, O, P, Q, R, S, T, U, x3 int32
	var x4, x5, x6, x7, x8, V, x9, ya, yb, hj, hk, hl, mc, hm, md, hn int32
	var ho, hp, hq, hr, me, yc, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB int32
	var hC, yd, cq, bJ, bn, hD, bK, cr, cs, d4, hE, bL, ct, ye, yf, d5 int32
	var d6, yg, hF, yh, yi, yj, yk, yl, hG, ym, yn, yo, aR, mf, hH, yp int32
	var yq, yr, ys, yt, yu, yv, hI, yw, yx, mg, mh, yy, hJ, hK, yz, mi int32
	var hL, yA, yB, bo, yC, hM, yD, yE, yF, yG, mj, yH, mk, ml, yI, mm int32
	var mn, mo, yJ, yK, yL, yM, yN, yO, hN, yP, yQ, yR, hO, yS, d7, yT int32
	var d8, yU, yV, yW, mp, aX, bM, bN, aY, bO, bP, bQ, hP, bp, bR, bS int32
	var yX, bT, yY, yZ, hQ, y0, y1, y2, y3, y4, hR, y5, y6, y7, cu, mq int32
	var mr, y8, y9, za, zb, zc, zd, ze, ms, zf, mt, zg, d9, ea, zh, mu int32
	var hS, zi, zj, bq, zk, hT, mv, zl, mw, mx, zm, zn, zo, zp, zq, zr int32
	var hU, zs, zt, zu, my, zv, mz, mA, eb, zw, hV, zx, zy, zz, zA, zB int32
	var ec, zC, zD, zE, zF, bU, br, mB, mC, zG, zH, zI, zJ, zK, zL, zM int32
	var cv, zN, zO, mD, aH, ed, zP, mE, zQ, mF, zR, zS, hW, zT, aL, zU int32
	var cw, zV, zW, zX, zY, mG, zZ, hX, z0, cx, z1, ee, ef, z2, z3, z4 int32
	var z5, z6, eg, z7, mH, z8, z9, mI, hY, Aa, eh, ei, ej, ek, Ab, Ac int32
	var Ad, Ae, Af, Ag, el, Ah, Ai, Aj, mJ, Ak, hZ, Al, em, mK, mL, mM int32
	var mN, mO, mP, mQ, mR, mS, h0, mT, mU, mV, mW, Am, mX, h1, h2, h3 int32
	var h4, h5, h6, h7, h8, h9, ia, An, Ao, en, Ap, Aq, Ar, cy, cz, bV int32
	var cA, cB, cC, cD, cE, cF, cG, cH, As, At, Au, mY, ib, ic, id, ie int32
	var ig, ih, ii, ij, ik, il, Av, Aw, eo, Ax, Ay, Az, im, ep, eq, er int32
	var es, et, eu, ev, ew, ex, ey, AA, in, AB, AC, AD, AE, AF, mZ, AG int32
	var AH, m0, m1, AI, AJ, AK, AL, AM, AN, AO, m2, AP, AQ, io, m3, ip int32
	var iq, AR, m4, AS, AT, AU, AV, AW, AX, AY, AZ, m5, A0, A1, A2, A3 int32
	var A4, A5, ez, A6, A7, A8, m6, m7, m8, m9, ir, na, nb, nc, nd, ne int32
	var nf, A9, is, Ba, Bb, Bc, Bd, Be, it, Bf, Bg, Bh, bs, ng, nh, Bi int32
	var Bj, Bk, Bl, Bm, Bn, Bo, eA, Bp, Bq, Br, eB, cI, Bs, ni, Bt, Bu int32
	var cJ, Bv, eC, Bw, Bx, By, eD, Bz, BA, nj, BB, iu, BC, BD, BE, iv int32
	var iw, ix, iy, BF, BG, BH, BI, BJ, BK, iz, BL, BM, BN, BO, BP, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, BQ, BR, BS, BT, BU, BV int32
	var aM, BW, BX, BY int32
	var BZ, B0, cK, B1, eE, B2, eF, nk int64
	_, _ = vF, BA
	aS = 0
	nl = m.G1
	if nl == 2 {
		goto Z
	}
	aZ = l0
	aj = l1
	bW = l2
	iA = aS
	iB = aS
	ap = aS
	ak = aS
	al = aS
	am = aS
	an = aS
aa:
	nA = m.G1
	if nA == 2 {
		goto ab
	}
	ao = aS
ac:
	nH = m.G1
	if nH == 0 {
		goto ad
	}
	cL = iA
	bt = iB
ae:
	nI = m.G1
	if nI == 0 {
		goto af
	}
	cM = bW
	aq = cL
ag:
	nJ = m.G1
	if nJ == 0 {
		goto ah
	}
	eJ = cM
	eK = bt
ai:
	nK = m.G1
	iH = 0
	if base.B2i32(nK == iH)|base.B2i32(ao == iH) != 0 {
		goto aj
	}
	iT = eJ
ak:
	cQ = iT
	iU = eK
al:
	oo = m.G1
	if oo != 0 {
		goto am
	}
	bw = base.B2i32(cQ != 2)
an:
	op = m.G1
	if op == 0 {
		goto ao
	}
	cR = cQ
ap:
	or = m.G1
	if base.B2i32(or == 0)|base.B2i32(ao == 1) != 0 {
		goto aq
	}
	eW = aZ
ar:
	oW = m.G1
	if oW == 0 {
		goto as
	}
	ar = eW
	as = cR
at:
	oX = m.G1
	if oX == 0 {
		goto au
	}
	aT = aq
	eZ = bw
av:
	oY = m.G1
	if aT != 0 {
		goto aw
	}
	i0 = 1
ax:
	if i0 != 0 {
		goto ay
	}
az:
	o1 = m.G1
	if o1 == 0 {
		goto aA
	}
	e0 = as
	bx = eZ
aB:
	o2 = m.G1
	if base.B2i32(o2 == 0)|base.B2i32(ao == 3) != 0 {
		goto aC
	}
aD:
	pS = m.G1
	if pS == 0 {
		goto aE
	}
	cX = e0
	e5 = ap
aF:
	pT = m.G1
	if pT == 0 {
		goto aG
	}
	jc = cX
	jd = e5
	je = am
	jf = an
aH:
	g = ar
	h = aj
	e = jc
	jg = aT
	i = bx
	j = ao
	l = jd
	n = ak
	e6 = al
	o = je
	k = jf
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pU = m.G1
	if pU == 0 {
		goto aJ
	}
	cY = jg
aK:
	pW = m.G1
	if pW == 0 {
		goto aL
	}
	p = cY
	q = e6
aM:
	pY = m.G1
	if base.B2i32(pY == 0)|base.B2i32(j == 4) != 0 {
		goto aN
	}
	hs = g
	ht = h
	hu = e
	hv = p
	hw = i
	hx = j
	hy = l
	hz = n
	hA = q
	hB = o
	hC = k
aO:
	yd = m.G1
	if yd == 0 {
		aX = hs
		bM = ht
		bN = hu
		aY = hv
		bO = hw
		bP = hx
		bQ = hy
		hP = hz
		bp = hA
		bR = hB
		bS = hC
		goto aP
	}
	cq = hs
	bJ = ht
	bn = hu
	hD = hv
	bK = hw
	cr = hx
	cs = hy
	d4 = hz
	hE = hA
	bL = hB
	ct = hC
q:
	ye = m.G1
	if ye == 0 {
		goto aQ
	}
	d5 = hD
	d6 = hE
aR:
	yg = m.G1
	if base.B2i32(yg == 0)|base.B2i32(cr == 5) != 0 {
		goto aS
	}
	d7 = d5
aT:
	yT = m.G1
	if yT != 0 {
		goto aU
	}
	d8 = base.B2i32(bn < bL)
aV:
	yU = m.G1
	if base.B2i32(yU == 0)|base.B2i32(cr == 6) != 0 {
		goto aW
	}
	mp = d7
aX:
	aX = cq
	bM = bJ
	bN = bn
	aY = mp
	bO = bK
	bP = cr
	bQ = cs
	hP = d8
	bp = d6
	bR = bL
	bS = ct
aP:
	yX = m.G1
	if yX == 0 {
		goto aY
	}
	bT = hP
aZ:
	yY = m.G1
	if yY|bT != 0 {
		goto a0
	}
	mA = 1
	eb = aY<<(uint(mA)%32) | mA
a1:
	zw = m.G1
	if base.B2i32(zw == 0)|base.B2i32(bP == 8) != 0 {
		goto a2
	}
	hZ = bQ
a3:
	Al = m.G1
	if Al == 0 {
		goto a4
	}
	mL = bN
	mM = eb
a5:
	mN = aX
	mO = bM
	mP = mL
	mQ = mM
	mR = bO
	mS = bP
	h0 = hZ
	mT = bT
	mU = bp
	mV = bR
	mW = bS
a6:
	Am = m.G1
	if Am == 0 {
		goto a7
	}
	mX = mN
	h1 = mO
	h2 = mP
	h3 = mQ
	h4 = mR
	h5 = mS
	h6 = h0
	h7 = mT
	h8 = mU
	h9 = mV
	ia = mW
a8:
	An = m.G1
	if An == 0 {
		goto a9
	}
	en = mX
ba:
	Ap = m.G1
	if base.B2i32(Ap == 0)|base.B2i32(h5 == 9) != 0 {
		goto bb
	}
bc:
	Ar = m.G1
	if Ar == 0 {
		goto bd
	}
	cy = en
	cz = h1
	bV = h2
	cA = h3
	cB = h4
	cC = h5
	cD = h6
	cE = h7
	cF = h8
	cG = h9
	cH = ia
f:
	As = m.G1
	if base.B2i32(As == 0)|base.B2i32(cC == 10) != 0 {
		goto be
	}
bf:
	Au = m.G1
	if Au == 0 {
		goto bg
	}
	mY = cy
	ib = cz
	ic = bV
	id = cA
	ie = cB
	ig = cC
	ih = cD
	ii = cE
	ij = cF
	ik = cG
	il = cH
bh:
	Av = m.G1
	if Av == 0 {
		goto bi
	}
	eo = mY
bj:
	Ax = m.G1
	if base.B2i32(Ax == 0)|base.B2i32(ig == 11) != 0 {
		goto bk
	}
bl:
	Az = m.G1
	if Az == 0 {
		goto bm
	}
	im = eo
	ep = ib
	eq = ic
	er = id
	es = ie
	et = ig
	eu = ih
	ev = ii
	ew = ij
	ex = ik
	ey = il
bn:
	AA = m.G1
	if base.B2i32(AA == 0)|base.B2i32(et == 12) != 0 {
		goto bo
	}
bp:
	A4 = m.G1
	if A4 == 0 {
		goto bq
	}
	ez = im
br:
	A6 = m.G1
	if base.B2i32(A6 == 0)|base.B2i32(et == 13) != 0 {
		goto bs
	}
bt:
	A8 = m.G1
	if A8 == 0 {
		goto bu
	}
	m6 = ez
	m7 = ep
	m8 = eq
	m9 = er
	ir = es
	na = et
	nb = eu
	nc = ev
	nd = ew
	ne = ex
	nf = ey
bv:
	A9 = m.G1
	if base.B2i32(A9 == 0)|base.B2i32(na == 14) != 0 {
		goto bw
	}
bx:
	BP = m.G1
	if BP == 0 {
		goto by
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	nm = m.G2
	nn = m.G2
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	*(*int32)(unsafe.Add(a, uint32(nm))) = no - 40
	np = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(np)))
	nq = *(*int32)(unsafe.Add(a, uint32(aI)))
	nr = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	ns = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	nt = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	nu = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	nv = *(*int32)(unsafe.Add(a, uint32(aI)+24))
	nw = *(*int32)(unsafe.Add(a, uint32(aI)+28))
	nx = *(*int32)(unsafe.Add(a, uint32(aI)+32))
	ny = *(*int32)(unsafe.Add(a, uint32(aI)+36))
	nz = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	aZ = nq
	aj = nz
	bW = nr
	iA = ns
	iB = nt
	ap = nu
	ak = nv
	al = nw
	am = nx
	an = ny
	goto aa
b:
	BQ = m.G2
	BR = *(*int32)(unsafe.Add(a, uint32(BQ)))
	*(*int32)(unsafe.Add(a, uint32(BR))) = ai
	BS = m.G2
	BT = m.G2
	BU = *(*int32)(unsafe.Add(a, uint32(BT)))
	*(*int32)(unsafe.Add(a, uint32(BS))) = BU + 4
	BV = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(BV)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = Y
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(aM)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(aM)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(aM)+24)) = ae
	*(*int32)(unsafe.Add(a, uint32(aM)+28)) = af
	*(*int32)(unsafe.Add(a, uint32(aM)+32)) = ag
	*(*int32)(unsafe.Add(a, uint32(aM)+36)) = ah
	BW = m.G2
	BX = m.G2
	BY = *(*int32)(unsafe.Add(a, uint32(BX)))
	*(*int32)(unsafe.Add(a, uint32(BW))) = BY + 40
	m.StepsLeft = b
	return 0
ab:
	nB = m.G2
	nC = m.G2
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	*(*int32)(unsafe.Add(a, uint32(nB))) = nD - 4
	nE = m.G2
	nF = *(*int32)(unsafe.Add(a, uint32(nE)))
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	ao = nG
	goto ac
ad:
	iC = *(*int32)(unsafe.Add(a, uint32(bW+12)))
	cL = iC
	bt = base.B2i32(iC == 0)
	goto ae
af:
	if bt != 0 {
		mX = aZ
		h1 = aj
		h2 = bW
		h3 = cL
		h4 = bt
		h5 = ao
		h6 = ap
		h7 = ak
		h8 = al
		h9 = am
		ia = an
		goto a8
	}
	iD = *(*int32)(unsafe.Add(a, uint32(cL - -64)))
	if iD != 0 {
		goto bz
	}
	eG = bW
bA:
	cM = base.B2i32(eG == 0)
	aq = eG
	goto ag
bz:
	eG = iD
	goto bA
ah:
	if cM != 0 {
		eH = cM
		eI = bt
		goto r
	}
	iE = aq & 3
	if iE != 0 {
		eH = iE
		eI = bt
		goto r
	}
	iF = *(*int32)(unsafe.Add(a, uint32(aq)))
	iG = base.B2i32(iF&31 == 11)
	if iF&31 == 11 {
		cQ = aq
		iU = iG
		goto al
	}
	eH = aq
	eI = iG
r:
	eJ = eH
	eK = eI
	goto ai
aj:
	eL = 0
	nL = m.G1
	if nL == 2 {
		goto bB
	}
	cN = aq
	cO = 11
	eM = 16923455
	cP = 3441
	eN = eL
	iI = eL
bC:
	nW = m.G1
	if nW != 0 {
		goto bD
	}
	bX = 2
bE:
	nX = m.G1
	if nX == 2 {
		goto bF
	}
	eO = eL
bG:
	n4 = m.G1
	iJ = 0
	if base.B2i32(n4 == iJ)|base.B2i32(eO == iJ) != 0 {
		goto bH
	}
	aJ = eN
bI:
	n7 = m.G1
	if n7 == 0 {
		goto bJ
	}
	eS = cO
	iM = bX
bK:
	ob = m.G1
	if base.B2i32(ob == 0)|base.B2i32(eO == 1) != 0 {
		goto bL
	}
bM:
	od = m.G1
	if od == 0 {
		goto bN
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	on = m.G1
	if on == 1 {
		Y = aZ
		Z = aj
		aa = eJ
		ab = aq
		ac = eK
		ad = ap
		ae = ak
		af = al
		ag = am
		ah = an
		ai = 0
		goto b
	}
	iT = iS
	goto ak
t:
	oe = m.G2
	of = *(*int32)(unsafe.Add(a, uint32(oe)))
	*(*int32)(unsafe.Add(a, uint32(of))) = iR
	og = m.G2
	oh = m.G2
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	*(*int32)(unsafe.Add(a, uint32(og))) = oi + 4
	oj = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(oj)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = cN
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = iO
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = eM
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = cP
	*(*int32)(unsafe.Add(a, uint32(bv)+16)) = iQ
	*(*int32)(unsafe.Add(a, uint32(bv)+20)) = iP
	ok = m.G2
	ol = m.G2
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	*(*int32)(unsafe.Add(a, uint32(ok))) = om + 24
	iS = 0
	goto s
bB:
	nM = m.G2
	nN = m.G2
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	*(*int32)(unsafe.Add(a, uint32(nM))) = nO - 24
	nP = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(nP)))
	nQ = *(*int32)(unsafe.Add(a, uint32(bu)))
	nR = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	nS = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	nT = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	nU = *(*int32)(unsafe.Add(a, uint32(bu)+16))
	nV = *(*int32)(unsafe.Add(a, uint32(bu)+20))
	cN = nQ
	cO = nR
	eM = nS
	cP = nT
	eN = nU
	iI = nV
	goto bC
bD:
	bX = iI
	goto bE
bF:
	nY = m.G2
	nZ = m.G2
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	*(*int32)(unsafe.Add(a, uint32(nY))) = n0 - 4
	n1 = m.G2
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)))
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	eO = n3
	goto bG
bH:
	eP = 0
	m.StepsLeft = b - 1
	n5 = Fn8762(m, cN, cP, eP, eP)
	a = m.M
	b = m.StepsLeft
	n6 = m.G1
	if n6 == 1 {
		iO = cO
		iP = bX
		iQ = eN
		iR = eP
		goto t
	}
	aJ = n5
	goto bI
bJ:
	switch aJ - 2 {
	case 0, 8:
		iL = bX
		goto bO
	default:
	}
	if aJ == 0 {
		goto u
	}
	if aJ&3 != 0 {
		goto u
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	eQ = bX
	eR = n8 & 31
v:
	if eR != cO {
		goto bP
	}
	iL = aJ
bO:
	iS = iL
	goto s
bP:
	m.StepsLeft = b - 1
	oa = Fn7947(m, cP)
	a = m.M
	b = m.StepsLeft
	eS = oa
	iM = eQ
	goto bK
u:
	iK = 1
	bY = base.I32_rotl(aJ, int32(31))
	if base.B2i32(uint32(bY) <= 5)&(int32(base.Ui32(int32(43))>>(uint(bY)%32))&iK) == 0 {
		eQ = bY
		eR = aJ&iK | 20
		goto v
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(bY<<2)+uint32(_consts[59])))
	eQ = bY
	eR = n9
	goto v
bL:
	m.StepsLeft = b - 1
	Fn4040(m, cN, eM, eS, aJ)
	a = m.M
	b = m.StepsLeft
	iN = 1
	oc = m.G1
	if oc == iN {
		iO = eS
		iP = iM
		iQ = aJ
		iR = iN
		goto t
	}
	goto bM
bN:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	bw = iU
	goto an
ao:
	if bw != 0 {
		ar = aZ
		as = cQ
		goto at
	}
	oq = *(*int32)(unsafe.Add(a, _consts[60]))
	cR = oq
	goto ap
aq:
	os = m.G1
	if os == 2 {
		goto bQ
	}
	cT = aq
	eT = cR
	eU = aZ
	eV = aj
bR:
	oB = m.G1
	oC = m.G1
	if oC == 2 {
		goto bS
	}
	iV = 0
bT:
	if base.B2i32(oB == 0)|base.B2i32(iV == 0) != 0 {
		goto bU
	}
	iX = cT
bV:
	oL = m.G1
	if oL == 0 {
		goto bW
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	iZ = 1
	oV = m.G1
	if oV == iZ {
		Y = aZ
		Z = aj
		aa = cR
		ab = aq
		ac = bw
		ad = ap
		ae = ak
		af = al
		ag = am
		ah = an
		ai = iZ
		goto b
	}
	eW = iY
	goto ar
bQ:
	ot = m.G2
	ou = m.G2
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	*(*int32)(unsafe.Add(a, uint32(ot))) = ov - 16
	ow = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(ow)))
	ox = *(*int32)(unsafe.Add(a, uint32(cS)))
	oy = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	oz = *(*int32)(unsafe.Add(a, uint32(cS)+8))
	oA = *(*int32)(unsafe.Add(a, uint32(cS)+12))
	cT = ox
	eT = oy
	eU = oz
	eV = oA
	goto bR
bX:
	oM = m.G2
	oN = *(*int32)(unsafe.Add(a, uint32(oM)))
	*(*int32)(unsafe.Add(a, uint32(oN))) = 0
	oO = m.G2
	oP = m.G2
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	*(*int32)(unsafe.Add(a, uint32(oO))) = oQ + 4
	oR = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(oR)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cT
	*(*int32)(unsafe.Add(a, uint32(cU)+4)) = eT
	*(*int32)(unsafe.Add(a, uint32(cU)+8)) = eU
	*(*int32)(unsafe.Add(a, uint32(cU)+12)) = eV
	oS = m.G2
	oT = m.G2
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	*(*int32)(unsafe.Add(a, uint32(oS))) = oU + 16
	iY = 0
	goto w
bS:
	oD = m.G2
	oE = m.G2
	oF = *(*int32)(unsafe.Add(a, uint32(oE)))
	*(*int32)(unsafe.Add(a, uint32(oD))) = oF - 4
	oG = m.G2
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	oI = *(*int32)(unsafe.Add(a, uint32(oH)))
	iV = oI
	goto bT
bU:
	iW = 1
	m.StepsLeft = b - 1
	oJ = Fn8649(m, cT, eT, eU, eV, iW)
	a = m.M
	b = m.StepsLeft
	oK = m.G1
	if oK == iW {
		goto bX
	}
	iX = oJ
	goto bV
bW:
	iY = iX
	goto w
as:
	m.StepsLeft = b
	return eW
au:
	if as == 0 {
		cy = ar
		cz = aj
		bV = as
		cA = aq
		cB = bw
		cC = ao
		cD = ap
		cE = ak
		cF = al
		cG = am
		cH = an
		goto f
	}
	if as&3 != 0 {
		cy = ar
		cz = aj
		bV = as
		cA = aq
		cB = bw
		cC = ao
		cD = ap
		cE = ak
		cF = al
		cG = am
		cH = an
		goto f
	}
	eX = *(*int32)(unsafe.Add(a, uint32(as)))
	eY = eX & 2048
	if eY != 0 {
		cy = ar
		cz = aj
		bV = as
		cA = eX
		cB = eY
		cC = ao
		cD = ap
		cE = ak
		cF = al
		cG = am
		cH = an
		goto f
	}
	aT = base.B2i32(eX&16415 != 16389)
	eZ = eY
	goto av
aw:
	i0 = oY
	goto ax
ay:
	oZ = m.G1
	if base.B2i32(oZ == 0)|base.B2i32(ao == 2) != 0 {
		goto bY
	}
bZ:
	goto az
bY:
	m.StepsLeft = b - 1
	Fn7564(m, as)
	a = m.M
	b = m.StepsLeft
	o0 = m.G1
	if o0 == 1 {
		Y = ar
		Z = aj
		aa = as
		ab = aT
		ac = eZ
		ad = ap
		ae = ak
		af = al
		ag = am
		ah = an
		ai = 2
		goto b
	}
	goto bZ
aA:
	bZ = *(*int32)(unsafe.Add(a, uint32(as+12)))
	if bZ == 0 {
		mY = ar
		ib = aj
		ic = as
		id = aT
		ie = bZ
		ig = ao
		ih = ap
		ii = ak
		ij = al
		ik = am
		il = an
		goto bh
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(bZ+8)))
	i2 = base.B2i32(i1 < 0)
	if i1 < 0 {
		im = ar
		ep = aj
		eq = i2
		er = aT
		es = bZ
		et = ao
		eu = ap
		ev = ak
		ew = al
		ex = am
		ey = an
		goto bn
	}
	e0 = i2
	bx = bZ
	goto aB
aC:
	i3 = 0
	o3 = m.G1
	if o3 == 2 {
		goto b0
	}
	aK = bx
b1:
	pa = m.G1
	if pa == 2 {
		goto b2
	}
	by = i3
b3:
	ph = m.G1
	if ph != 0 {
		goto b4
	}
	e1 = base.B2i32(aK == 0)
b5:
	pi = m.G1
	pj = m.G1
	if pj != 0 {
		goto b6
	}
	if e1 != 0 {
		goto b7
	}
	pk = *(*int32)(unsafe.Add(a, uint32(aK+8)))
	if pk < 0 {
		e3 = aK
		goto b8
	}
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(aK+12))))
	if pl&2 == 0 {
		i9 = aK
		goto b9
	}
	pm = *(*int32)(unsafe.Add(a, uint32(aK+56)))
	i4 = base.B2i32(pm == 0)
ca:
	if i4 != 0 {
		goto cb
	}
	i5 = 1
cc:
	e2 = 0
	pn = m.G1
	if base.B2i32(pn == e2)|base.B2i32(by == e2) != 0 {
		goto cd
	}
	i6 = e2
ce:
	if i6 != 0 {
		goto cf
	}
cg:
	pp = m.G1
	if pp == 0 {
		goto x
	}
b7:
	pq = m.G1
	if pq == 0 {
		goto ch
	}
	cV = aK
ci:
	ps = m.G1
	if base.B2i32(ps == 0)|base.B2i32(by == 1) != 0 {
		goto cj
	}
ck:
	pu = m.G1
	if pu == 0 {
		goto cl
	}
	e3 = cV
b8:
	pv = m.G1
	if base.B2i32(pv == 0)|base.B2i32(by == 2) != 0 {
		goto cm
	}
cn:
	px = m.G1
	if px == 0 {
		goto co
	}
	cW = e3
cp:
	pz = m.G1
	if base.B2i32(pz == 0)|base.B2i32(by == 3) != 0 {
		goto cq
	}
cr:
	pB = m.G1
	if pB == 0 {
		goto cs
	}
	i9 = cW
b9:
	pC = m.G1
	if pC == 0 {
		goto ct
	}
	e4 = i9
cu:
	pE = m.G1
	if base.B2i32(pE == 0)|base.B2i32(by == 4) != 0 {
		goto cv
	}
cw:
	pG = m.G1
	if pG == 0 {
		goto cx
	}
x:
	pR = m.G1
	if pR == 1 {
		Y = ar
		Z = aj
		aa = e0
		ab = aT
		ac = bx
		ad = ap
		ae = ak
		af = al
		ag = am
		ah = an
		ai = 3
		goto b
	}
	goto aD
b0:
	o4 = m.G2
	o5 = m.G2
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)))
	*(*int32)(unsafe.Add(a, uint32(o4))) = o6 - 4
	o7 = m.G2
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)))
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)))
	aK = o9
	goto b1
c:
	pH = m.G2
	pI = *(*int32)(unsafe.Add(a, uint32(pH)))
	*(*int32)(unsafe.Add(a, uint32(pI))) = b1
	pJ = m.G2
	pK = m.G2
	pL = *(*int32)(unsafe.Add(a, uint32(pK)))
	ja = 4
	*(*int32)(unsafe.Add(a, uint32(pJ))) = pL + ja
	pM = m.G2
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	*(*int32)(unsafe.Add(a, uint32(pN))) = b0
	pO = m.G2
	pP = m.G2
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)))
	*(*int32)(unsafe.Add(a, uint32(pO))) = pQ + ja
	goto x
b2:
	pb = m.G2
	pc = m.G2
	pd = *(*int32)(unsafe.Add(a, uint32(pc)))
	*(*int32)(unsafe.Add(a, uint32(pb))) = pd - 4
	pe = m.G2
	pf = *(*int32)(unsafe.Add(a, uint32(pe)))
	pg = *(*int32)(unsafe.Add(a, uint32(pf)))
	by = pg
	goto b3
b4:
	e1 = i3
	goto b5
b6:
	i4 = e1
	goto ca
cb:
	i5 = pi
	goto cc
cd:
	i6 = i5
	goto ce
cf:
	i7 = 1
	m.StepsLeft = b - 1
	Fn5022(m, aK, i7)
	a = m.M
	b = m.StepsLeft
	po = m.G1
	if po == i7 {
		b0 = aK
		b1 = 0
		goto c
	}
	goto cg
ch:
	pr = *(*int32)(unsafe.Add(a, _consts[61]))
	cV = pr
	goto ci
cj:
	m.StepsLeft = b - 1
	Fn3993(m, cV, 16848498, 0)
	a = m.M
	b = m.StepsLeft
	i8 = 1
	pt = m.G1
	if pt == i8 {
		b0 = cV
		b1 = i8
		goto c
	}
	goto ck
cl:
	base.Wasm_trap_unreachable()
	for {
	}
cm:
	m.StepsLeft = b - 1
	Fn8088(m)
	a = m.M
	b = m.StepsLeft
	pw = m.G1
	if pw == 1 {
		b0 = e3
		b1 = 2
		goto c
	}
	goto cn
co:
	py = *(*int32)(unsafe.Add(a, _consts[61]))
	cW = py
	goto cp
cq:
	m.StepsLeft = b - 1
	Fn3993(m, cW, 17969328, 0)
	a = m.M
	b = m.StepsLeft
	pA = m.G1
	if pA == 1 {
		b0 = cW
		b1 = 3
		goto c
	}
	goto cr
cs:
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	pD = *(*int32)(unsafe.Add(a, _consts[61]))
	e4 = pD
	goto cu
cv:
	m.StepsLeft = b - 1
	Fn3993(m, e4, 16859205, 0)
	a = m.M
	b = m.StepsLeft
	pF = m.G1
	if pF == 1 {
		b0 = e4
		b1 = 4
		goto c
	}
	goto cw
cx:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	cX = base.B2i32(ar <= 0)
	e5 = 1
	goto aF
aG:
	if cX != 0 {
		mN = ar
		mO = aj
		mP = cX
		mQ = aT
		mR = bx
		mS = ao
		h0 = e5
		mT = ak
		mU = al
		mV = am
		mW = an
		goto a6
	}
	jb = 1
	jc = 0
	jd = jb
	je = ar - jb
	jf = bx + 12
	goto aH
aJ:
	pV = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	cY = base.B2i32(pV&24 == 0)
	goto aK
aL:
	if cY != 0 {
		cq = g
		bJ = h
		bn = e
		hD = cY
		bK = i
		cr = j
		cs = l
		d4 = n
		hE = e6
		bL = o
		ct = k
		goto q
	}
	cZ = g - e
	pX = base.B2i32(1023 < cZ)
	if 1023 < cZ {
		cq = g
		bJ = h
		bn = e
		hD = pX
		bK = i
		cr = j
		cs = l
		d4 = n
		hE = cZ
		bL = o
		ct = k
		goto q
	}
	p = e<<2 + h
	q = cZ
	goto aM
aN:
	W = 0
	pZ = m.G1
	if pZ == 2 {
		goto cy
	}
	jh = W
	a0 = p
	ji = W
	jj = W
	c0 = W
	c = q
	a1 = W
	d = i
	c1 = W
	a2 = W
	jk = W
	c2 = W
	a3 = W
	a4 = W
	a5 = W
	a6 = W
	a7 = W
cz:
	ql = m.G1
	if ql == 2 {
		goto cA
	}
	r = W
cB:
	qs = m.G1
	if qs == 0 {
		goto cC
	}
	bz = jh
	e8 = ji
	f = jj
	aw = jk
cD:
	qu = m.G1
	if qu == 0 {
		goto cE
	}
	c3 = e8
	c4 = c1
cF:
	qw = m.G1
	jn = 0
	if base.B2i32(qw == jn)|base.B2i32(r == jn) != 0 {
		goto cG
	}
	jz = c2
cH:
	dc = bz
	jA = c3
	dd = c4
	X = jz
cI:
	rh = m.G1
	if rh == 0 {
		goto cJ
	}
	de = jA
	ba = c0
cK:
	ri = m.G1
	if ri == 0 {
		goto cL
	}
	df = dc
	dg = de
cM:
	rk = m.G1
	if base.B2i32(rk == 0)|base.B2i32(r == 1) != 0 {
		goto cN
	}
	jQ = dd
cO:
	jR = df
	fu = dg
	at = jQ
cP:
	r5 = m.G1
	if r5 != 0 {
		goto cQ
	}
	do = base.B2i32(c <= 0)
cR:
	r6 = m.G1
	if r6 == 0 {
		goto cS
	}
	jS = fu
	jT = ba
	jU = a2
	jV = a5
	bd = a7
cT:
	jW = do
	aU = a0
	aN = jS
	aO = jT
	fv = a1
	aP = jU
	b8 = a3
	b9 = a4
	be = jV
	ca = a6
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r7 = m.G1
	if r7 == 0 {
		goto cV
	}
	dp = jW
cW:
	r9 = m.G1
	if base.B2i32(r9 == 0)|base.B2i32(r == 2) != 0 {
		goto cX
	}
	dq = dp
cY:
	sM = m.G1
	if sM == 0 {
		goto cZ
	}
	dr = fv
c0:
	sN = m.G1
	if base.B2i32(sN == 0)|base.B2i32(r == 3) != 0 {
		goto c1
	}
	ax = dq
c2:
	sQ = m.G1
	if sQ == 0 {
		goto c3
	}
	ds = dr
c4:
	sS = m.G1
	if sS == 0 {
		goto c5
	}
	fH = ds
c6:
	sV = m.G1
	if base.B2i32(sV == 0)|base.B2i32(r == 4) != 0 {
		goto c7
	}
c8:
	cb = fH
d:
	sX = m.G1
	if sX == 0 {
		goto c9
	}
	bC = cb
	dt = b8
	du = b9
	dv = ca
da:
	sY = m.G1
	if base.B2i32(sY == 0)|base.B2i32(r == 5) != 0 {
		goto db
	}
	cc = dt
dc:
	s1 = m.G1
	if s1 == 0 {
		goto dd
	}
	kc = ax
	kd = aU
	ke = aN
	kf = aO
	kg = aP
	kh = du
	ki = be
	kj = dv
de:
	cd = kc
	dy = kd
	dz = ke
	dA = kf
	bg = bC
	bD = kg
	bh = cc
	bi = kh
	bj = ki
	bk = kj
	bl = bd
df:
	s3 = m.G1
	if base.B2i32(s3 == 0)|base.B2i32(r == 6) != 0 {
		goto dg
	}
dh:
	tx = m.G1
	if tx == 0 {
		goto di
	}
	fR = cd
	fS = dy
	fT = dz
	fU = dA
	fV = bg
	fW = at
	fX = bD
	fY = X
	fZ = bh
	f0 = bi
	f1 = bj
	f2 = bk
	f3 = bl
dj:
	tD = m.G1
	if base.B2i32(tD == 0)|base.B2i32(r == 7) != 0 {
		goto dk
	}
dl:
	t8 = m.G1
	if t8 == 0 {
		goto dm
	}
	f7 = fR
	f8 = fS
	f9 = fT
	dC = fU
	ga = fV
	gb = fW
	gc = fX
	gd = fY
	ge = fZ
	gf = f0
	gg = f1
	gh = f2
	gi = f3
dn:
	t9 = m.G1
	if base.B2i32(t9 == 0)|base.B2i32(r == 8) != 0 {
		goto do
	}
dp:
	uE = m.G1
	if uE == 0 {
		goto dq
	}
	gm = f7
	kM = f8
	ce = f9
	gn = dC
	gp = ga
	gq = gb
	dE = gc
	gr = gd
	gs = ge
	gt = gf
	gu = gg
	gv = gh
	gw = gi
dr:
	uF = m.G1
	if uF != 0 {
		goto ds
	}
	kN = base.B2i32(ce == 0)
	if ce == 0 {
		bF = gm
		gD = kN
		dF = ce
		au = gn
		ay = gp
		az = gq
		aA = dE
		av = gr
		aB = gs
		aC = gt
		aD = gu
		aE = gv
		aF = gw
		goto y
	}
	kO = kN
	kP = dE + 1
dt:
	kQ = kO
	gx = ce
	gy = gn
	kR = gp
	kS = gq
	kT = dE
	gz = gr
	kU = gs
	kV = gt
	kW = gu
	kX = gv
	kY = gw
	gA = kP
du:
	uG = m.G1
	if uG == 0 {
		goto dv
	}
	k4 = gA
	k5 = kQ
	k6 = gx
	k7 = gy
dw:
	bF = k4
	gD = k5
	dF = k6
	au = k7
	ay = kR
	az = kS
	aA = kT
	av = gz
	aB = kU
	aC = kV
	aD = kW
	aE = kX
	aF = kY
y:
	uH = m.G1
	if uH == 0 {
		goto dx
	}
	dG = gD
dy:
	uJ = m.G1
	if uJ == 0 {
		goto dz
	}
	dH = dG
dA:
	uL = m.G1
	if base.B2i32(uL == 0)|base.B2i32(r == 9) != 0 {
		goto dB
	}
	gE = bF
dC:
	uO = m.G1
	if uO == 0 {
		goto dD
	}
dE:
	gF = gE
	gG = dH
z:
	uP = m.G1
	if uP == 0 {
		goto dF
	}
	dI = gF
	bG = gG
	aG = dF
dG:
	uQ = m.G1
	if bG != 0 {
		goto dH
	}
	lc = 1
dI:
	if lc != 0 {
		goto dJ
	}
	ch = dI
dK:
	vV = m.G1
	if vV == 0 {
		goto dL
	}
dM:
	vW = m.G1
	if base.B2i32(vW == 0)|base.B2i32(r == 12) != 0 {
		goto dN
	}
	gR = bG
dO:
	wy = m.G1
	if wy != 0 {
		goto dP
	}
	dP = base.B2i32(gR == 0)
dQ:
	wz = m.G1
	if wz == 0 {
		goto dR
	}
	bm = ch
	dQ = dP
dS:
	wB = m.G1
	if base.B2i32(wB == 0)|base.B2i32(r == 13) != 0 {
		goto dT
	}
	dV = dQ
dU:
	xf = m.G1
	if xf == 0 {
		goto dV
	}
	cn = dV
	co = d
dW:
	xh = m.G1
	if base.B2i32(xh == 0)|base.B2i32(r == 14) != 0 {
		goto dX
	}
	gX = aG
dY:
	xk = m.G1
	if xk == 0 {
		gZ = bm
		g0 = cn
		d0 = gX
		g1 = au
		g2 = ay
		g3 = co
		g4 = az
		g5 = aA
		g6 = av
		g7 = aB
		g8 = aC
		g9 = aD
		ha = aE
		hb = aF
		goto A
	}
	dW = bm
	gY = cn
	dX = gX
	dY = co
B:
	xl = m.G1
	if xl != 0 {
		goto dZ
	}
	dZ = f + 288
d0:
	xm = m.G1
	if base.B2i32(xm == 0)|base.B2i32(r == 15) != 0 {
		goto d1
	}
	lU = dX
d2:
	gZ = dW
	g0 = dZ
	d0 = lU
	g1 = au
	g2 = ay
	g3 = dY
	g4 = az
	g5 = aA
	g6 = av
	g7 = aB
	g8 = aC
	g9 = aD
	ha = aE
	hb = aF
A:
	xp = m.G1
	if xp == 0 {
		goto d3
	}
	hd = g0
d4:
	xt = m.G1
	if xt == 0 {
		goto d5
	}
	he = g1
d6:
	lY = gZ
	lZ = hd
	hf = c
	cp = g4
d7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xu = m.G1
	if xu == 0 {
		goto d8
	}
	d1 = lY
	d2 = lZ
d9:
	xv = m.G1
	if xv == 0 {
		goto ea
	}
	d3 = d2
eb:
	xx = m.G1
	if base.B2i32(xx == 0)|base.B2i32(r == 16) != 0 {
		goto ec
	}
ed:
	l7 = d3
ee:
	xY = m.G1
	if xY == 0 {
		goto ef
	}
C:
	xZ = m.G1
	if xZ == 0 {
		goto eg
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	yc = m.G1
	if yc == 1 {
		Y = hj
		Z = hk
		aa = hl
		ab = mc
		ac = hm
		ad = hn
		ae = ho
		af = hp
		ag = hq
		ah = hr
		ai = 4
		goto b
	}
	hs = hj
	ht = hk
	hu = hl
	hv = me
	hw = hm
	hx = md
	hy = hn
	hz = ho
	hA = hp
	hB = hq
	hC = hr
	goto aO
cy:
	p0 = m.G2
	p1 = m.G2
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)))
	*(*int32)(unsafe.Add(a, uint32(p0))) = p2 - 68
	p3 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(p3)))
	p4 = *(*int32)(unsafe.Add(a, uint32(s)))
	p5 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	p6 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	p7 = *(*int32)(unsafe.Add(a, uint32(s)+20))
	p8 = *(*int32)(unsafe.Add(a, uint32(s)+24))
	p9 = *(*int32)(unsafe.Add(a, uint32(s)+28))
	qa = *(*int32)(unsafe.Add(a, uint32(s)+32))
	qb = *(*int32)(unsafe.Add(a, uint32(s)+36))
	qc = *(*int32)(unsafe.Add(a, uint32(s)+40))
	qd = *(*int32)(unsafe.Add(a, uint32(s)+44))
	qe = *(*int32)(unsafe.Add(a, uint32(s)+48))
	qf = *(*int32)(unsafe.Add(a, uint32(s)+52))
	qg = *(*int32)(unsafe.Add(a, uint32(s)+56))
	qh = *(*int32)(unsafe.Add(a, uint32(s)+60))
	qi = *(*int32)(unsafe.Add(a, uint32(s)+64))
	qj = *(*int32)(unsafe.Add(a, uint32(s)+4))
	qk = *(*int32)(unsafe.Add(a, uint32(s)+12))
	jh = qk
	a0 = qj
	ji = p6
	jj = p7
	c0 = p8
	c = p4
	a1 = p9
	d = p5
	c1 = qa
	a2 = qb
	jk = qc
	c2 = qd
	a3 = qe
	a4 = qf
	a5 = qg
	a6 = qh
	a7 = qi
	goto cz
a:
	x3 = m.G2
	x4 = *(*int32)(unsafe.Add(a, uint32(x3)))
	*(*int32)(unsafe.Add(a, uint32(x4))) = U
	x5 = m.G2
	x6 = m.G2
	x7 = *(*int32)(unsafe.Add(a, uint32(x6)))
	*(*int32)(unsafe.Add(a, uint32(x5))) = x7 + 4
	x8 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(x8)))
	*(*int32)(unsafe.Add(a, uint32(V))) = D
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(V)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(V)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(V)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(V)+36)) = H
	*(*int32)(unsafe.Add(a, uint32(V)+40)) = aw
	*(*int32)(unsafe.Add(a, uint32(V)+44)) = I
	*(*int32)(unsafe.Add(a, uint32(V)+48)) = J
	*(*int32)(unsafe.Add(a, uint32(V)+52)) = L
	*(*int32)(unsafe.Add(a, uint32(V)+56)) = P
	*(*int32)(unsafe.Add(a, uint32(V)+60)) = Q
	*(*int32)(unsafe.Add(a, uint32(V)+64)) = R
	x9 = m.G2
	ya = m.G2
	yb = *(*int32)(unsafe.Add(a, uint32(ya)))
	*(*int32)(unsafe.Add(a, uint32(x9))) = yb + 68
	hj = t
	hk = u
	hl = v
	mc = y
	hm = B
	md = C
	hn = K
	ho = N
	hp = O
	hq = S
	hr = T
	me = 0
	goto D
cA:
	qm = m.G2
	qn = m.G2
	qo = *(*int32)(unsafe.Add(a, uint32(qn)))
	*(*int32)(unsafe.Add(a, uint32(qm))) = qo - 4
	qp = m.G2
	qq = *(*int32)(unsafe.Add(a, uint32(qp)))
	qr = *(*int32)(unsafe.Add(a, uint32(qq)))
	r = qr
	goto cB
cC:
	qt = m.G0
	e7 = qt - 304
	m.G0 = e7
	jl = c + 1
	bz = e7
	e8 = base.B2i32(127 < uint32(jl))
	f = e7
	aw = jl
	goto cD
cE:
	if e8 == 0 {
		goto eh
	}
	qv = base.B2i32(536870912 <= uint32(aw))
	if 536870912 <= uint32(aw) {
		fR = bz
		fS = a0
		fT = qv
		fU = c0
		fV = a1
		fW = c1
		fX = a2
		fY = c2
		fZ = a3
		f0 = a4
		f1 = a5
		f2 = a6
		f3 = a7
		goto dj
	}
	c3 = f + 276
	c4 = aw << 3
	goto cF
eh:
	*(*int32)(unsafe.Add(a, uint32(bz)+276)) = 0
	jm = (aw<<3 + 15) & -16
	e9 = bz - jm
	m.G0 = e9
	dc = e9
	jA = jm
	dd = c1
	X = e9
	goto cI
cG:
	b2 = 0
	qx = m.G1
	if qx == 2 {
		goto ei
	}
	fa = c3
	b3 = c4
	fb = 1
	jo = b2
	jp = b2
	c5 = b2
	c6 = b2
ej:
	qJ = m.G1
	if qJ == 2 {
		goto ek
	}
	c7 = b2
el:
	qQ = m.G1
	if qQ == 0 {
		goto em
	}
	c8 = jo
	c9 = jp
en:
	qS = m.G1
	if qS == 0 {
		goto eo
	}
	da = fa
ep:
	qU = m.G1
	jr = 0
	if base.B2i32(qU == jr)|base.B2i32(c7 == jr) != 0 {
		goto eq
	}
er:
	qW = m.G1
	if qW == 0 {
		goto es
	}
	b4 = da
et:
	qX = m.G1
	if qX == 0 {
		goto eu
	}
	db = c8
ev:
	qY = m.G1
	if base.B2i32(qY == 0)|base.B2i32(c7 == 1) != 0 {
		goto ew
	}
	bA = db
ex:
	q1 = m.G1
	if q1 == 0 {
		goto ey
	}
	fc = c5
	fd = c6
ez:
	q3 = m.G1
	if base.B2i32(q3 == 0)|base.B2i32(c7 == 2) != 0 {
		goto eA
	}
	fe = b4
eB:
	q6 = m.G1
	if q6 == 0 {
		goto eC
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	rg = m.G1
	if rg == 1 {
		t = g
		u = h
		v = e
		w = bz
		x = a0
		y = p
		z = c3
		A = c0
		B = i
		C = j
		D = c
		E = a1
		F = d
		G = c4
		H = a2
		I = c2
		J = a3
		K = l
		L = a4
		N = n
		O = q
		P = a5
		Q = a6
		R = a7
		S = o
		T = k
		U = 0
		goto a
	}
	jz = jy
	goto cH
ei:
	qy = m.G2
	qz = m.G2
	qA = *(*int32)(unsafe.Add(a, uint32(qz)))
	*(*int32)(unsafe.Add(a, uint32(qy))) = qA - 28
	qB = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(qB)))
	qC = *(*int32)(unsafe.Add(a, uint32(a8)))
	qD = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	qE = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	qF = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	qG = *(*int32)(unsafe.Add(a, uint32(a8)+20))
	qH = *(*int32)(unsafe.Add(a, uint32(a8)+24))
	qI = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	fa = qC
	b3 = qI
	fb = qD
	jo = qE
	jp = qF
	c5 = qG
	c6 = qH
	goto ej
g:
	q7 = m.G2
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)))
	*(*int32)(unsafe.Add(a, uint32(q8))) = fj
	q9 = m.G2
	ra = m.G2
	rb = *(*int32)(unsafe.Add(a, uint32(ra)))
	*(*int32)(unsafe.Add(a, uint32(q9))) = rb + 4
	rc = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(rc)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = ff
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = b3
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = fb
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = fg
	*(*int32)(unsafe.Add(a, uint32(a9)+16)) = c9
	*(*int32)(unsafe.Add(a, uint32(a9)+20)) = fh
	*(*int32)(unsafe.Add(a, uint32(a9)+24)) = fi
	rd = m.G2
	re = m.G2
	rf = *(*int32)(unsafe.Add(a, uint32(re)))
	*(*int32)(unsafe.Add(a, uint32(rd))) = rf + 28
	jy = 0
	goto E
ek:
	qK = m.G2
	qL = m.G2
	qM = *(*int32)(unsafe.Add(a, uint32(qL)))
	*(*int32)(unsafe.Add(a, uint32(qK))) = qM - 4
	qN = m.G2
	qO = *(*int32)(unsafe.Add(a, uint32(qN)))
	qP = *(*int32)(unsafe.Add(a, uint32(qO)))
	c7 = qP
	goto el
em:
	qR = m.G0
	jq = qR - 16
	m.G0 = jq
	c8 = base.B2i32(0 <= b3)
	c9 = jq
	goto en
eo:
	if c8 != 0 {
		b4 = fa
		goto et
	}
	qT = *(*int32)(unsafe.Add(a, _consts[62]))
	da = qT
	goto ep
eq:
	js = 0
	m.StepsLeft = b - 1
	Fn3993(m, da, 16966520, js)
	a = m.M
	b = m.StepsLeft
	qV = m.G1
	if qV == 1 {
		ff = da
		fg = c8
		fh = c5
		fi = c6
		fj = js
		goto g
	}
	goto er
es:
	base.Wasm_trap_unreachable()
	for {
	}
eu:
	jt = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(c9)+12)) = jt
	db = jt
	goto ev
ew:
	ju = 0
	m.StepsLeft = b - 1
	qZ = Fn4459(m, db, ju, 32794, 1610612736, ju, 16)
	a = m.M
	b = m.StepsLeft
	jv = 1
	q0 = m.G1
	if q0 == jv {
		ff = b4
		fg = db
		fh = c5
		fi = c6
		fj = jv
		goto g
	}
	bA = qZ
	goto ex
ey:
	m.StepsLeft = b - 1
	Fn4469(m)
	a = m.M
	b = m.StepsLeft
	jw = bA + 12
	q2 = 0
	*(*uint8)(unsafe.Add(a, uint32(jw))) = uint8(q2)
	jx = bA + 4
	*(*int64)(unsafe.Add(a, uint32(jx))) = 0
	*(*int32)(unsafe.Add(a, uint32(b4))) = bA
	fc = jw
	fd = jx
	goto ez
eA:
	m.StepsLeft = b - 1
	q4 = Fn4592(m, b3)
	a = m.M
	b = m.StepsLeft
	q5 = m.G1
	if q5 == 1 {
		ff = b4
		fg = bA
		fh = fc
		fi = fd
		fj = 2
		goto g
	}
	fe = q4
	goto eB
eC:
	*(*int32)(unsafe.Add(a, uint32(bA+8))) = b3
	*(*int32)(unsafe.Add(a, uint32(fd))) = fe
	*(*uint8)(unsafe.Add(a, uint32(fc))) = uint8(fb)
	m.G0 = c9 + 16
	jy = fe
	goto E
cJ:
	jB = c << 1
	de = base.B2i32(255 < uint32(jB))
	ba = jB
	goto cK
cL:
	if de == 0 {
		goto eD
	}
	rj = base.B2i32(1073741824 <= uint32(ba))
	if 1073741824 <= uint32(ba) {
		f7 = rj
		f8 = a0
		f9 = de
		dC = ba
		ga = a1
		gb = dd
		gc = a2
		gd = X
		ge = a3
		gf = a4
		gg = a5
		gh = a6
		gi = a7
		goto dn
	}
	df = f + 272
	dg = c << 3
	goto cM
eD:
	*(*int32)(unsafe.Add(a, uint32(f)+272)) = 0
	jC = (c<<3 + 15) & -16
	jD = dc - jC
	m.G0 = jD
	jR = dc
	fu = jC
	at = jD
	goto cP
cN:
	b5 = 0
	rl = m.G1
	if rl == 2 {
		goto eE
	}
	fk = df
	b6 = dg
	fl = 1
	jE = b5
	jF = b5
	dh = b5
	di = b5
eF:
	rx = m.G1
	if rx == 2 {
		goto eG
	}
	dj = b5
eH:
	rE = m.G1
	if rE == 0 {
		goto eI
	}
	dk = jE
	dl = jF
eJ:
	rG = m.G1
	if rG == 0 {
		goto eK
	}
	dm = fk
eL:
	rI = m.G1
	jH = 0
	if base.B2i32(rI == jH)|base.B2i32(dj == jH) != 0 {
		goto eM
	}
eN:
	rK = m.G1
	if rK == 0 {
		goto eO
	}
	b7 = dm
eP:
	rL = m.G1
	if rL == 0 {
		goto eQ
	}
	dn = dk
eR:
	rM = m.G1
	if base.B2i32(rM == 0)|base.B2i32(dj == 1) != 0 {
		goto eS
	}
	bB = dn
eT:
	rP = m.G1
	if rP == 0 {
		goto eU
	}
	fm = dh
	fn = di
eV:
	rR = m.G1
	if base.B2i32(rR == 0)|base.B2i32(dj == 2) != 0 {
		goto eW
	}
	fo = b7
eX:
	rU = m.G1
	if rU == 0 {
		goto eY
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	jP = 1
	r4 = m.G1
	if r4 == jP {
		t = g
		u = h
		v = e
		w = df
		x = a0
		y = p
		z = dg
		A = ba
		B = i
		C = j
		D = c
		E = a1
		F = d
		G = dd
		H = a2
		I = X
		J = a3
		K = l
		L = a4
		N = n
		O = q
		P = a5
		Q = a6
		R = a7
		S = o
		T = k
		U = jP
		goto a
	}
	jQ = jO
	goto cO
eE:
	rm = m.G2
	rn = m.G2
	ro = *(*int32)(unsafe.Add(a, uint32(rn)))
	*(*int32)(unsafe.Add(a, uint32(rm))) = ro - 28
	rp = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(rp)))
	rq = *(*int32)(unsafe.Add(a, uint32(bb)))
	rr = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	rs = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	rt = *(*int32)(unsafe.Add(a, uint32(bb)+16))
	ru = *(*int32)(unsafe.Add(a, uint32(bb)+20))
	rv = *(*int32)(unsafe.Add(a, uint32(bb)+24))
	rw = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	fk = rq
	b6 = rw
	fl = rr
	jE = rs
	jF = rt
	dh = ru
	di = rv
	goto eF
h:
	rV = m.G2
	rW = *(*int32)(unsafe.Add(a, uint32(rV)))
	*(*int32)(unsafe.Add(a, uint32(rW))) = ft
	rX = m.G2
	rY = m.G2
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)))
	*(*int32)(unsafe.Add(a, uint32(rX))) = rZ + 4
	r0 = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(r0)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = fp
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = b6
	*(*int32)(unsafe.Add(a, uint32(bc)+8)) = fl
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = fq
	*(*int32)(unsafe.Add(a, uint32(bc)+16)) = dl
	*(*int32)(unsafe.Add(a, uint32(bc)+20)) = fr
	*(*int32)(unsafe.Add(a, uint32(bc)+24)) = fs
	r1 = m.G2
	r2 = m.G2
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)))
	*(*int32)(unsafe.Add(a, uint32(r1))) = r3 + 28
	jO = 0
	goto F
eG:
	ry = m.G2
	rz = m.G2
	rA = *(*int32)(unsafe.Add(a, uint32(rz)))
	*(*int32)(unsafe.Add(a, uint32(ry))) = rA - 4
	rB = m.G2
	rC = *(*int32)(unsafe.Add(a, uint32(rB)))
	rD = *(*int32)(unsafe.Add(a, uint32(rC)))
	dj = rD
	goto eH
eI:
	rF = m.G0
	jG = rF - 16
	m.G0 = jG
	dk = base.B2i32(0 <= b6)
	dl = jG
	goto eJ
eK:
	if dk != 0 {
		b7 = fk
		goto eP
	}
	rH = *(*int32)(unsafe.Add(a, _consts[62]))
	dm = rH
	goto eL
eM:
	jI = 0
	m.StepsLeft = b - 1
	Fn3993(m, dm, 16966520, jI)
	a = m.M
	b = m.StepsLeft
	rJ = m.G1
	if rJ == 1 {
		fp = dm
		fq = dk
		fr = dh
		fs = di
		ft = jI
		goto h
	}
	goto eN
eO:
	base.Wasm_trap_unreachable()
	for {
	}
eQ:
	jJ = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(dl)+12)) = jJ
	dn = jJ
	goto eR
eS:
	jK = 0
	m.StepsLeft = b - 1
	rN = Fn4459(m, dn, jK, 32794, 1610612736, jK, 16)
	a = m.M
	b = m.StepsLeft
	jL = 1
	rO = m.G1
	if rO == jL {
		fp = b7
		fq = dn
		fr = dh
		fs = di
		ft = jL
		goto h
	}
	bB = rN
	goto eT
eU:
	m.StepsLeft = b - 1
	Fn4469(m)
	a = m.M
	b = m.StepsLeft
	jM = bB + 12
	rQ = 0
	*(*uint8)(unsafe.Add(a, uint32(jM))) = uint8(rQ)
	jN = bB + 4
	*(*int64)(unsafe.Add(a, uint32(jN))) = 0
	*(*int32)(unsafe.Add(a, uint32(b7))) = bB
	fm = jM
	fn = jN
	goto eV
eW:
	m.StepsLeft = b - 1
	rS = Fn4592(m, b6)
	a = m.M
	b = m.StepsLeft
	rT = m.G1
	if rT == 1 {
		fp = b7
		fq = bB
		fr = fm
		fs = fn
		ft = 2
		goto h
	}
	fo = rS
	goto eX
eY:
	*(*int32)(unsafe.Add(a, uint32(bB+8))) = b6
	*(*int32)(unsafe.Add(a, uint32(fn))) = fo
	*(*uint8)(unsafe.Add(a, uint32(fm))) = uint8(fl)
	m.G0 = dl + 16
	jO = fo
	goto F
cQ:
	do = jR
	goto cR
cS:
	if do != 0 {
		cd = do
		dy = a0
		dz = fu
		dA = ba
		bg = a1
		bD = a2
		bh = a3
		bi = a4
		bj = a5
		bk = a6
		bl = a7
		goto df
	}
	jS = at
	jT = X + 12
	jU = 0
	jV = c
	bd = c << 2
	goto cT
cV:
	r8 = *(*int32)(unsafe.Add(a, uint32(aU)))
	dp = r8
	goto cW
cX:
	fw = 0
	sa = m.G1
	if sa == 2 {
		goto eZ
	}
	aQ = dp
	jX = fw
	fy = fw
e0:
	si = m.G1
	if si == 2 {
		goto e1
	}
	fz = fw
e2:
	sp = m.G1
	if sp == 0 {
		goto e3
	}
	fB = jX
e4:
	ss = m.G1
	j0 = 0
	if base.B2i32(ss == j0)|base.B2i32(fz == j0) != 0 {
		goto e5
	}
	bf = fB
e6:
	sv = m.G1
	if sv != 0 {
		goto e7
	}
	fD = base.B2i32(bf == 0)
e8:
	sw = m.G1
	if sw == 0 {
		goto e9
	}
fa:
	sy = m.G1
	if base.B2i32(sy == 0)|base.B2i32(fz == 1) != 0 {
		goto fb
	}
	j2 = bf
fc:
	j3 = j2
fd:
	sB = m.G1
	if sB == 0 {
		goto fe
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	sL = m.G1
	if sL == 1 {
		t = g
		u = h
		v = e
		w = dp
		x = aU
		y = p
		z = aN
		A = aO
		B = i
		C = j
		D = c
		E = fv
		F = d
		G = at
		H = aP
		I = X
		J = b8
		K = l
		L = b9
		N = n
		O = q
		P = be
		Q = ca
		R = bd
		S = o
		T = k
		U = 2
		goto a
	}
	dq = fF
	goto cY
eZ:
	sb = m.G2
	sc = m.G2
	sd = *(*int32)(unsafe.Add(a, uint32(sc)))
	*(*int32)(unsafe.Add(a, uint32(sb))) = sd - 12
	se = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(se)))
	sf = *(*int32)(unsafe.Add(a, uint32(fx)))
	sg = *(*int32)(unsafe.Add(a, uint32(fx)+8))
	sh = *(*int32)(unsafe.Add(a, uint32(fx)+4))
	aQ = sf
	jX = sh
	fy = sg
	goto e0
G:
	sC = m.G2
	sD = *(*int32)(unsafe.Add(a, uint32(sC)))
	*(*int32)(unsafe.Add(a, uint32(sD))) = j6
	sE = m.G2
	sF = m.G2
	sG = *(*int32)(unsafe.Add(a, uint32(sF)))
	*(*int32)(unsafe.Add(a, uint32(sE))) = sG + 4
	sH = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(sH)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = aQ
	*(*int32)(unsafe.Add(a, uint32(fE)+4)) = j4
	*(*int32)(unsafe.Add(a, uint32(fE)+8)) = j5
	sI = m.G2
	sJ = m.G2
	sK = *(*int32)(unsafe.Add(a, uint32(sJ)))
	*(*int32)(unsafe.Add(a, uint32(sI))) = sK + 12
	fF = 0
	goto i
e1:
	sj = m.G2
	sk = m.G2
	sl = *(*int32)(unsafe.Add(a, uint32(sk)))
	*(*int32)(unsafe.Add(a, uint32(sj))) = sl - 4
	sm = m.G2
	sn = *(*int32)(unsafe.Add(a, uint32(sm)))
	so = *(*int32)(unsafe.Add(a, uint32(sn)))
	fz = so
	goto e2
e3:
	sq = base.B2i32(aQ == 0)
	if aQ == 0 {
		fA = sq
		goto j
	}
	jY = aQ & 3
	if jY != 0 {
		fA = jY
		goto j
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	sr = base.B2i32(jZ&31 != 5)
	if jZ&31 != 5 {
		fA = sr
		goto j
	}
	fF = aQ
	goto i
j:
	fB = fA
	goto e4
e5:
	fC = 0
	m.StepsLeft = b - 1
	st = Fn8625(m, aQ, 3473, fC, fC)
	a = m.M
	b = m.StepsLeft
	su = m.G1
	if su == 1 {
		j4 = fB
		j5 = fy
		j6 = fC
		goto G
	}
	bf = st
	goto e6
e7:
	fD = fy
	goto e8
e9:
	if fD != 0 {
		goto H
	}
	if bf&3 != 0 {
		goto H
	}
	sx = *(*int32)(unsafe.Add(a, uint32(bf)))
	if sx&31 == 5 {
		j3 = bf
		goto fd
	}
H:
	goto fa
fb:
	m.StepsLeft = b - 1
	sz = Fn6072(m, aQ)
	a = m.M
	b = m.StepsLeft
	j1 = 1
	sA = m.G1
	if sA == j1 {
		j4 = bf
		j5 = fD
		j6 = j1
		goto G
	}
	j2 = sz
	goto fc
fe:
	fF = j3
	goto i
cZ:
	*(*int32)(unsafe.Add(a, uint32(f)+284)) = 0
	dr = f + 284
	goto c0
c1:
	m.StepsLeft = b - 1
	sO = Fn5291(m, dq, d, dr)
	a = m.M
	b = m.StepsLeft
	sP = m.G1
	if sP == 1 {
		t = g
		u = h
		v = e
		w = dq
		x = aU
		y = p
		z = aN
		A = aO
		B = i
		C = j
		D = c
		E = dr
		F = d
		G = at
		H = aP
		I = X
		J = b8
		K = l
		L = b9
		N = n
		O = q
		P = be
		Q = ca
		R = bd
		S = o
		T = k
		U = 3
		goto a
	}
	ax = sO
	goto c2
c3:
	sR = *(*int32)(unsafe.Add(a, uint32(f)+284))
	ds = base.B2i32(sR == 0)
	goto c4
c5:
	if ds != 0 {
		cb = ds
		goto d
	}
	sT = base.B2i32(ax == 0)
	if ax == 0 {
		cb = sT
		goto d
	}
	j7 = ax & 3
	if j7 != 0 {
		cb = j7
		goto d
	}
	sU = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+1)))
	fG = sU & 8
	if fG != 0 {
		cb = fG
		goto d
	}
	fH = fG
	goto c6
c7:
	m.StepsLeft = b - 1
	Fn8431(m, ax)
	a = m.M
	b = m.StepsLeft
	sW = m.G1
	if sW == 1 {
		t = g
		u = h
		v = e
		w = ax
		x = aU
		y = p
		z = aN
		A = aO
		B = i
		C = j
		D = c
		E = fH
		F = d
		G = at
		H = aP
		I = X
		J = b8
		K = l
		L = b9
		N = n
		O = q
		P = be
		Q = ca
		R = bd
		S = o
		T = k
		U = 4
		goto a
	}
	goto c8
c9:
	bC = f + aP
	dt = 256 - aP
	du = f + 280
	dv = f + 268
	goto da
db:
	m.StepsLeft = b - 1
	sZ = Fn7579(m, ax, bC, dt, du, dv)
	a = m.M
	b = m.StepsLeft
	s0 = m.G1
	if s0 == 1 {
		t = g
		u = h
		v = e
		w = ax
		x = aU
		y = p
		z = aN
		A = aO
		B = i
		C = j
		D = c
		E = bC
		F = d
		G = at
		H = aP
		I = X
		J = dt
		K = l
		L = du
		N = n
		O = q
		P = be
		Q = dv
		R = bd
		S = o
		T = k
		U = 5
		goto a
	}
	cc = sZ
	goto dc
dd:
	s2 = *(*int32)(unsafe.Add(a, uint32(f)+268))
	*(*int32)(unsafe.Add(a, uint32(aN))) = s2
	dw = *(*int32)(unsafe.Add(a, uint32(f)+280))
	fI = 4
	*(*int32)(unsafe.Add(a, uint32(aO-fI))) = cc
	fJ = aN + bd
	*(*int32)(unsafe.Add(a, uint32(fJ))) = ax
	*(*int32)(unsafe.Add(a, uint32(aO))) = dw
	j8 = aU + fI
	j9 = aN + fI
	ka = aO + 8
	if bC == cc {
		goto ff
	}
	dx = 0
fg:
	kb = aP + dx
	fK = be - 1
	if fK != 0 {
		jW = dx
		aU = j8
		aN = j9
		aO = ka
		fv = bC
		aP = kb
		b8 = cc
		b9 = dw
		be = fK
		ca = fJ
		goto cU
	}
	kc = dx
	kd = j8
	ke = j9
	kf = ka
	kg = kb
	kh = dw
	ki = fK
	kj = fJ
	goto de
ff:
	dx = dw
	goto fg
dg:
	fL = 0
	s4 = m.G1
	if s4 == 2 {
		goto fh
	}
	kl = fL
	km = fL
fi:
	tb = m.G1
	if tb == 2 {
		goto fj
	}
	kn = fL
fk:
	ti = m.G1
	if ti == 0 {
		goto fl
	}
	fN = kl
	fO = km
fm:
	tk = m.G1
	kp = 0
	if base.B2i32(tk == kp)|base.B2i32(kn == kp) != 0 {
		goto fn
	}
fo:
	tm = m.G1
	if tm == 0 {
		goto fp
	}
I:
	tw = m.G1
	if tw == 1 {
		t = g
		u = h
		v = e
		w = cd
		x = dy
		y = p
		z = dz
		A = dA
		B = i
		C = j
		D = c
		E = bg
		F = d
		G = at
		H = bD
		I = X
		J = bh
		K = l
		L = bi
		N = n
		O = q
		P = bj
		Q = bk
		R = bl
		S = o
		T = k
		U = 6
		goto a
	}
	goto dh
fh:
	s5 = m.G2
	s6 = m.G2
	s7 = *(*int32)(unsafe.Add(a, uint32(s6)))
	*(*int32)(unsafe.Add(a, uint32(s5))) = s7 - 8
	s8 = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(s8)))
	s9 = *(*int32)(unsafe.Add(a, uint32(kk)))
	ta = *(*int32)(unsafe.Add(a, uint32(kk)+4))
	kl = ta
	km = s9
	goto fi
fq:
	tn = m.G2
	to = *(*int32)(unsafe.Add(a, uint32(tn)))
	*(*int32)(unsafe.Add(a, uint32(to))) = 0
	tp = m.G2
	tq = m.G2
	tr = *(*int32)(unsafe.Add(a, uint32(tq)))
	*(*int32)(unsafe.Add(a, uint32(tp))) = tr + 4
	ts = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(ts)))
	*(*int32)(unsafe.Add(a, uint32(kq))) = fO
	*(*int32)(unsafe.Add(a, uint32(kq)+4)) = fN
	tt = m.G2
	tu = m.G2
	tv = *(*int32)(unsafe.Add(a, uint32(tu)))
	*(*int32)(unsafe.Add(a, uint32(tt))) = tv + 8
	goto I
fj:
	tc = m.G2
	td = m.G2
	te = *(*int32)(unsafe.Add(a, uint32(td)))
	*(*int32)(unsafe.Add(a, uint32(tc))) = te - 4
	tf = m.G2
	tg = *(*int32)(unsafe.Add(a, uint32(tf)))
	th = *(*int32)(unsafe.Add(a, uint32(tg)))
	kn = th
	goto fk
fl:
	tj = m.G0
	fM = tj - 16
	m.G0 = fM
	ko = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(fM)+12)) = ko
	fN = ko
	fO = fM
	goto fm
fn:
	m.StepsLeft = b - 1
	Fn8087(m, fN)
	a = m.M
	b = m.StepsLeft
	tl = m.G1
	if tl == 1 {
		goto fq
	}
	goto fo
fp:
	m.G0 = fO + 16
	goto I
di:
	if aw == 0 {
		goto fr
	}
	fP = 0
	ty = base.B2i32(aw < 2)
	if aw < 2 {
		bF = cd
		gD = ty
		dF = dz
		au = fP
		ay = bg
		az = at
		aA = bD
		av = X
		aB = bh
		aC = bi
		aD = bj
		aE = bk
		aF = bl
		goto y
	}
	kr = 3
	ks = c & kr
	kt = 1
	ku = base.B2i32(uint32(kr) <= uint32(c-kt))
	if ku == 0 {
		kQ = ku
		gx = ks
		gy = fP
		kR = bg
		kS = at
		kT = bD
		gz = X
		kU = bh
		kV = bi
		kW = bj
		kX = bk
		kY = bl
		gA = kt
		goto du
	}
	kv = c & 2147483644
	bE = X + 36
	kw = fP
	kx = 0
fs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tz = *(*int32)(unsafe.Add(a, uint32(bE)))
	tA = *(*int32)(unsafe.Add(a, uint32(bE-8)))
	tB = *(*int32)(unsafe.Add(a, uint32(bE-16)))
	tC = *(*int32)(unsafe.Add(a, uint32(bE-24)))
	ky = tz + (tA + (tB + (tC + kw)))
	kz = bE + 32
	fQ = kx + 4
	if fQ != kv {
		bE = kz
		kw = ky
		kx = fQ
		goto fs
	}
	gm = kz
	kM = kv
	ce = ks
	gn = ky
	gp = bg
	gq = at
	dE = fQ
	gr = X
	gs = bh
	gt = bi
	gu = bj
	gv = bk
	gw = bl
	goto dr
fr:
	gZ = cd
	g0 = dy
	d0 = 0
	g1 = dA
	g2 = bg
	g3 = d
	g4 = at
	g5 = bD
	g6 = X
	g7 = bh
	g8 = bi
	g9 = bj
	ha = bk
	hb = bl
	goto A
dk:
	kA = 0
	tE = m.G1
	if tE == 2 {
		goto ft
	}
	f4 = aw
	kC = kA
fu:
	tL = m.G1
	if tL == 2 {
		goto fv
	}
	kD = kA
fw:
	tS = m.G1
	if tS == 0 {
		goto fx
	}
	f5 = f4
	f6 = kC
fy:
	tV = m.G1
	kE = 0
	if base.B2i32(tV == kE)|base.B2i32(kD == kE) != 0 {
		goto fz
	}
fA:
	tX = m.G1
	if tX == 0 {
		goto fB
	}
fC:
	t7 = m.G1
	if t7 == 1 {
		t = g
		u = h
		v = e
		w = fR
		x = fS
		y = p
		z = fT
		A = fU
		B = i
		C = j
		D = c
		E = fV
		F = d
		G = fW
		H = fX
		I = fY
		J = fZ
		K = l
		L = f0
		N = n
		O = q
		P = f1
		Q = f2
		R = f3
		S = o
		T = k
		U = 7
		goto a
	}
	goto dl
ft:
	tF = m.G2
	tG = m.G2
	tH = *(*int32)(unsafe.Add(a, uint32(tG)))
	*(*int32)(unsafe.Add(a, uint32(tF))) = tH - 8
	tI = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(tI)))
	tJ = *(*int32)(unsafe.Add(a, uint32(kB)))
	tK = *(*int32)(unsafe.Add(a, uint32(kB)+4))
	f4 = tJ
	kC = tK
	goto fu
fD:
	tY = m.G2
	tZ = *(*int32)(unsafe.Add(a, uint32(tY)))
	*(*int32)(unsafe.Add(a, uint32(tZ))) = 0
	t0 = m.G2
	t1 = m.G2
	t2 = *(*int32)(unsafe.Add(a, uint32(t1)))
	*(*int32)(unsafe.Add(a, uint32(t0))) = t2 + 4
	t3 = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(t3)))
	*(*int32)(unsafe.Add(a, uint32(kF))) = f5
	*(*int32)(unsafe.Add(a, uint32(kF)+4)) = f6
	t4 = m.G2
	t5 = m.G2
	t6 = *(*int32)(unsafe.Add(a, uint32(t5)))
	*(*int32)(unsafe.Add(a, uint32(t4))) = t6 + 8
	goto fC
fv:
	tM = m.G2
	tN = m.G2
	tO = *(*int32)(unsafe.Add(a, uint32(tN)))
	*(*int32)(unsafe.Add(a, uint32(tM))) = tO - 4
	tP = m.G2
	tQ = *(*int32)(unsafe.Add(a, uint32(tP)))
	tR = *(*int32)(unsafe.Add(a, uint32(tQ)))
	kD = tR
	goto fw
fx:
	tT = m.G0
	dB = tT - 16
	m.G0 = dB
	*(*int32)(unsafe.Add(a, uint32(dB))) = f4
	*(*int32)(unsafe.Add(a, uint32(dB)+4)) = 8
	tU = *(*int32)(unsafe.Add(a, _consts[62]))
	f5 = tU
	f6 = dB
	goto fy
fz:
	m.StepsLeft = b - 1
	Fn3993(m, f5, 16959708, f6)
	a = m.M
	b = m.StepsLeft
	tW = m.G1
	if tW == 1 {
		goto fD
	}
	goto fA
fB:
	base.Wasm_trap_unreachable()
	for {
	}
dm:
	base.Wasm_trap_unreachable()
	for {
	}
do:
	kG = 0
	ua = m.G1
	if ua == 2 {
		goto fE
	}
	gj = dC
	kI = kG
fF:
	uh = m.G1
	if uh == 2 {
		goto fG
	}
	kJ = kG
fH:
	uo = m.G1
	if uo == 0 {
		goto fI
	}
	gk = gj
	gl = kI
fJ:
	ur = m.G1
	kK = 0
	if base.B2i32(ur == kK)|base.B2i32(kJ == kK) != 0 {
		goto fK
	}
fL:
	ut = m.G1
	if ut == 0 {
		goto fM
	}
fN:
	uD = m.G1
	if uD == 1 {
		t = g
		u = h
		v = e
		w = f7
		x = f8
		y = p
		z = f9
		A = dC
		B = i
		C = j
		D = c
		E = ga
		F = d
		G = gb
		H = gc
		I = gd
		J = ge
		K = l
		L = gf
		N = n
		O = q
		P = gg
		Q = gh
		R = gi
		S = o
		T = k
		U = 8
		goto a
	}
	goto dp
fE:
	ub = m.G2
	uc = m.G2
	ud = *(*int32)(unsafe.Add(a, uint32(uc)))
	*(*int32)(unsafe.Add(a, uint32(ub))) = ud - 8
	ue = m.G2
	kH = *(*int32)(unsafe.Add(a, uint32(ue)))
	uf = *(*int32)(unsafe.Add(a, uint32(kH)))
	ug = *(*int32)(unsafe.Add(a, uint32(kH)+4))
	gj = uf
	kI = ug
	goto fF
fO:
	uu = m.G2
	uv = *(*int32)(unsafe.Add(a, uint32(uu)))
	*(*int32)(unsafe.Add(a, uint32(uv))) = 0
	uw = m.G2
	ux = m.G2
	uy = *(*int32)(unsafe.Add(a, uint32(ux)))
	*(*int32)(unsafe.Add(a, uint32(uw))) = uy + 4
	uz = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(uz)))
	*(*int32)(unsafe.Add(a, uint32(kL))) = gk
	*(*int32)(unsafe.Add(a, uint32(kL)+4)) = gl
	uA = m.G2
	uB = m.G2
	uC = *(*int32)(unsafe.Add(a, uint32(uB)))
	*(*int32)(unsafe.Add(a, uint32(uA))) = uC + 8
	goto fN
fG:
	ui = m.G2
	uj = m.G2
	uk = *(*int32)(unsafe.Add(a, uint32(uj)))
	*(*int32)(unsafe.Add(a, uint32(ui))) = uk - 4
	ul = m.G2
	um = *(*int32)(unsafe.Add(a, uint32(ul)))
	un = *(*int32)(unsafe.Add(a, uint32(um)))
	kJ = un
	goto fH
fI:
	up = m.G0
	dD = up - 16
	m.G0 = dD
	*(*int32)(unsafe.Add(a, uint32(dD))) = gj
	*(*int32)(unsafe.Add(a, uint32(dD)+4)) = 4
	uq = *(*int32)(unsafe.Add(a, _consts[62]))
	gk = uq
	gl = dD
	goto fJ
fK:
	m.StepsLeft = b - 1
	Fn3993(m, gk, 16959708, gl)
	a = m.M
	b = m.StepsLeft
	us = m.G1
	if us == 1 {
		goto fO
	}
	goto fL
fM:
	base.Wasm_trap_unreachable()
	for {
	}
dq:
	base.Wasm_trap_unreachable()
	for {
	}
ds:
	kO = kM
	kP = gm
	goto dt
dv:
	gB = gz + gA<<3 + 4
	kZ = gx
	k0 = gy
fP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(gB)))
	k2 = k0 + k1
	k3 = gB + 8
	gC = kZ - 1
	if gC != 0 {
		gB = k3
		kZ = gC
		k0 = k2
		goto fP
	}
	k4 = k3
	k5 = k1
	k6 = gC
	k7 = k2
	goto dw
dx:
	uI = *(*int32)(unsafe.Add(a, uint32(d+32)))
	dG = uI
	goto dy
dz:
	if dG != 0 {
		gF = bF
		gG = dG
		goto z
	}
	uK = int32(*(*uint8)(unsafe.Add(a, uint32(d+12))))
	k8 = uK & 8
	if k8 != 0 {
		gF = bF
		gG = k8
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d+44))) = 8192
	*(*int64)(unsafe.Add(a, uint32(d+36))) = 0
	dH = d + 32
	goto dA
dB:
	k9 = 1
	m.StepsLeft = b - 1
	uM = Fn4537(m, 8192, k9)
	a = m.M
	b = m.StepsLeft
	uN = m.G1
	if uN == k9 {
		t = g
		u = h
		v = e
		w = bF
		x = dH
		y = p
		z = dF
		A = au
		B = i
		C = j
		D = c
		E = ay
		F = d
		G = az
		H = aA
		I = av
		J = aB
		K = l
		L = aC
		N = n
		O = q
		P = aD
		Q = aE
		R = aF
		S = o
		T = k
		U = 9
		goto a
	}
	gE = uM
	goto dC
dD:
	*(*int32)(unsafe.Add(a, uint32(dH))) = gE
	goto dE
dF:
	la = d + 124
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	dI = lb
	bG = base.B2i32(lb != 2)
	aG = la
	goto dG
dH:
	lc = uQ
	goto dI
dJ:
	uR = m.G1
	if base.B2i32(uR == 0)|base.B2i32(r == 10) != 0 {
		goto fQ
	}
	cf = dI
fR:
	vo = m.G1
	if vo == 0 {
		goto fS
	}
fT:
	vp = m.G1
	if base.B2i32(vp == 0)|base.B2i32(r == 11) != 0 {
		goto fU
	}
fV:
	vT = m.G1
	if vT != 0 {
		goto fW
	}
	vU = *(*int32)(unsafe.Add(a, uint32(aG)))
	lo = vU
fX:
	ch = lo
	goto dK
fQ:
	gH = 0
	uS = m.G1
	if uS == 2 {
		goto fY
	}
	le = gH
	gI = gH
fZ:
	uZ = m.G1
	if uZ == 2 {
		goto f0
	}
	lf = gH
f1:
	u6 = m.G1
	if u6 == 0 {
		goto f2
	}
	gJ = le
f3:
	u8 = m.G1
	lg = 0
	if base.B2i32(u8 == lg)|base.B2i32(lf == lg) != 0 {
		goto f4
	}
	dJ = gI
f5:
	vb = m.G1
	if vb == 0 {
		goto f6
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	vn = m.G1
	if vn == 1 {
		t = g
		u = h
		v = e
		w = dI
		x = bG
		y = p
		z = aG
		A = au
		B = i
		C = j
		D = c
		E = ay
		F = d
		G = az
		H = aA
		I = av
		J = aB
		K = l
		L = aC
		N = n
		O = q
		P = aD
		Q = aE
		R = aF
		S = o
		T = k
		U = 10
		goto a
	}
	cf = lj
	goto fR
fY:
	uT = m.G2
	uU = m.G2
	uV = *(*int32)(unsafe.Add(a, uint32(uU)))
	*(*int32)(unsafe.Add(a, uint32(uT))) = uV - 8
	uW = m.G2
	ld = *(*int32)(unsafe.Add(a, uint32(uW)))
	uX = *(*int32)(unsafe.Add(a, uint32(ld)))
	uY = *(*int32)(unsafe.Add(a, uint32(ld)+4))
	le = uX
	gI = uY
	goto fZ
f7:
	ve = m.G2
	vf = *(*int32)(unsafe.Add(a, uint32(ve)))
	*(*int32)(unsafe.Add(a, uint32(vf))) = 0
	vg = m.G2
	vh = m.G2
	vi = *(*int32)(unsafe.Add(a, uint32(vh)))
	*(*int32)(unsafe.Add(a, uint32(vg))) = vi + 4
	vj = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(vj)))
	*(*int32)(unsafe.Add(a, uint32(li))) = gJ
	*(*int32)(unsafe.Add(a, uint32(li)+4)) = gI
	vk = m.G2
	vl = m.G2
	vm = *(*int32)(unsafe.Add(a, uint32(vl)))
	*(*int32)(unsafe.Add(a, uint32(vk))) = vm + 8
	lj = 0
	goto J
f0:
	u0 = m.G2
	u1 = m.G2
	u2 = *(*int32)(unsafe.Add(a, uint32(u1)))
	*(*int32)(unsafe.Add(a, uint32(u0))) = u2 - 4
	u3 = m.G2
	u4 = *(*int32)(unsafe.Add(a, uint32(u3)))
	u5 = *(*int32)(unsafe.Add(a, uint32(u4)))
	lf = u5
	goto f1
f2:
	u7 = *(*int32)(unsafe.Add(a, _consts[63]))
	gJ = u7
	goto f3
f4:
	m.StepsLeft = b - 1
	u9 = Fn4473(m, gJ, 24, 18084512)
	a = m.M
	b = m.StepsLeft
	va = m.G1
	if va == 1 {
		goto f7
	}
	dJ = u9
	goto f5
f6:
	lh = dJ + 20
	vc = int32(*(*uint8)(unsafe.Add(a, uint32(dJ+16))))
	if vc&1 == 0 {
		goto f8
	}
	gK = lh
f9:
	gL = gK + 16
	*(*int32)(unsafe.Add(a, uint32(gK+20))) = gL
	*(*int32)(unsafe.Add(a, uint32(gL))) = gL
	lj = dJ
	goto J
f8:
	vd = *(*int32)(unsafe.Add(a, uint32(lh)))
	gK = vd
	goto f9
fS:
	*(*int32)(unsafe.Add(a, uint32(aG))) = cf
	goto fT
fU:
	vq = m.G1
	if vq == 2 {
		goto ga
	}
	cg = cf
	gM = 1
gb:
	vx = m.G1
	vy = m.G1
	if vy == 2 {
		goto gc
	}
	ll = 0
gd:
	if base.B2i32(vx == 0)|base.B2i32(ll == 0) != 0 {
		goto ge
	}
gf:
	vH = m.G1
	if vH == 0 {
		goto gg
	}
K:
	vS = m.G1
	if vS == 1 {
		t = g
		u = h
		v = e
		w = cf
		x = bG
		y = p
		z = aG
		A = au
		B = i
		C = j
		D = c
		E = ay
		F = d
		G = az
		H = aA
		I = av
		J = aB
		K = l
		L = aC
		N = n
		O = q
		P = aD
		Q = aE
		R = aF
		S = o
		T = k
		U = 11
		goto a
	}
	goto fV
ga:
	vr = m.G2
	vs = m.G2
	vt = *(*int32)(unsafe.Add(a, uint32(vs)))
	*(*int32)(unsafe.Add(a, uint32(vr))) = vt - 8
	vu = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(vu)))
	vv = *(*int32)(unsafe.Add(a, uint32(lk)))
	vw = *(*int32)(unsafe.Add(a, uint32(lk)+4))
	cg = vv
	gM = vw
	goto gb
gh:
	vJ = m.G2
	vK = *(*int32)(unsafe.Add(a, uint32(vJ)))
	*(*int32)(unsafe.Add(a, uint32(vK))) = 0
	vL = m.G2
	vM = m.G2
	vN = *(*int32)(unsafe.Add(a, uint32(vM)))
	*(*int32)(unsafe.Add(a, uint32(vL))) = vN + 4
	vO = m.G2
	ln = *(*int32)(unsafe.Add(a, uint32(vO)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = cg
	*(*int32)(unsafe.Add(a, uint32(ln)+4)) = gM
	vP = m.G2
	vQ = m.G2
	vR = *(*int32)(unsafe.Add(a, uint32(vQ)))
	*(*int32)(unsafe.Add(a, uint32(vP))) = vR + 8
	goto K
gc:
	vz = m.G2
	vA = m.G2
	vB = *(*int32)(unsafe.Add(a, uint32(vA)))
	*(*int32)(unsafe.Add(a, uint32(vz))) = vB - 4
	vC = m.G2
	vD = *(*int32)(unsafe.Add(a, uint32(vC)))
	vE = *(*int32)(unsafe.Add(a, uint32(vD)))
	ll = vE
	goto gd
ge:
	m.StepsLeft = b - 1
	vF = Fn4021(m, cg, 18084512)
	a = m.M
	b = m.StepsLeft
	vG = m.G1
	if vG == 1 {
		goto gh
	}
	goto gf
gg:
	vI = *(*int32)(unsafe.Add(a, uint32(cg)))
	if gM != 0 {
		goto gi
	}
	lm = 0
gj:
	*(*int32)(unsafe.Add(a, uint32(cg))) = vI&-8193 | lm
	goto K
gi:
	lm = 8192
	goto gj
fW:
	lo = cf
	goto fX
dL:
	*(*int32)(unsafe.Add(a, uint32(f)+300)) = au
	*(*int32)(unsafe.Add(a, uint32(f)+296)) = aw
	*(*int32)(unsafe.Add(a, uint32(f)+292)) = av
	*(*int32)(unsafe.Add(a, uint32(f)+288)) = d
	goto dM
dN:
	dK = 0
	vX = m.G1
	if vX == 2 {
		goto gk
	}
	aV = ch
	ci = dK
	lp = dK
gl:
	v5 = m.G1
	if v5 == 2 {
		goto gm
	}
	gO = dK
gn:
	wc = m.G1
	if wc != 0 {
		goto gp
	}
	bH = base.B2i32(aV == 0)
gq:
	wd = m.G1
	if wd == 0 {
		goto gr
	}
	ls = dK
	dL = ci
	dM = bH
gs:
	wf = m.G1
	if wf == 0 {
		goto gt
	}
gu:
	wg = m.G1
	lu = 0
	if base.B2i32(wg == lu)|base.B2i32(gO == lu) != 0 {
		goto gv
	}
gw:
	wi = m.G1
	if wi == 0 {
		goto gx
	}
gy:
	wj = m.G1
	if wj == 0 {
		goto gz
	}
	dN = dL
	dO = dM
k:
	wl = m.G1
	if base.B2i32(wl == 0)|base.B2i32(gO == 1) != 0 {
		goto gA
	}
gB:
	wn = m.G1
	if wn == 0 {
		goto gC
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	wx = m.G1
	if wx == 1 {
		t = g
		u = h
		v = e
		w = ch
		x = bG
		y = p
		z = aG
		A = au
		B = i
		C = j
		D = c
		E = ay
		F = d
		G = az
		H = aA
		I = av
		J = aB
		K = l
		L = aC
		N = n
		O = q
		P = aD
		Q = aE
		R = aF
		S = o
		T = k
		U = 12
		goto a
	}
	gR = lC
	goto dO
gk:
	vY = m.G2
	vZ = m.G2
	v0 = *(*int32)(unsafe.Add(a, uint32(vZ)))
	*(*int32)(unsafe.Add(a, uint32(vY))) = v0 - 12
	v1 = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(v1)))
	v2 = *(*int32)(unsafe.Add(a, uint32(gN)))
	v3 = *(*int32)(unsafe.Add(a, uint32(gN)+4))
	v4 = *(*int32)(unsafe.Add(a, uint32(gN)+8))
	aV = v2
	ci = v4
	lp = v3
	goto gl
M:
	wo = m.G2
	wp = *(*int32)(unsafe.Add(a, uint32(wo)))
	*(*int32)(unsafe.Add(a, uint32(wp))) = lB
	wq = m.G2
	wr = m.G2
	ws = *(*int32)(unsafe.Add(a, uint32(wr)))
	*(*int32)(unsafe.Add(a, uint32(wq))) = ws + 4
	wt = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(wt)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = aV
	*(*int32)(unsafe.Add(a, uint32(gQ)+4)) = lA
	*(*int32)(unsafe.Add(a, uint32(gQ)+8)) = lz
	wu = m.G2
	wv = m.G2
	ww = *(*int32)(unsafe.Add(a, uint32(wv)))
	*(*int32)(unsafe.Add(a, uint32(wu))) = ww + 12
	lC = 0
	goto L
gm:
	v6 = m.G2
	v7 = m.G2
	v8 = *(*int32)(unsafe.Add(a, uint32(v7)))
	*(*int32)(unsafe.Add(a, uint32(v6))) = v8 - 4
	v9 = m.G2
	wa = *(*int32)(unsafe.Add(a, uint32(v9)))
	wb = *(*int32)(unsafe.Add(a, uint32(wa)))
	gO = wb
	goto gn
gp:
	bH = lp
	goto gq
gr:
	if bH != 0 {
		dN = ci
		dO = bH
		goto k
	}
	if aV&3 != 0 {
		dN = ci
		dO = bH
		goto k
	}
	we = *(*int32)(unsafe.Add(a, uint32(aV)))
	if we&31 != 12 {
		dN = ci
		dO = bH
		goto k
	}
	lq = *(*int32)(unsafe.Add(a, uint32(aV+16)))
	lr = lq & -2
	ls = lr
	dL = lq
	dM = lr
	goto gs
gt:
	gP = ls
gD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gP == 18084512 {
		goto gy
	}
	lt = *(*int32)(unsafe.Add(a, uint32(gP+52)))
	if lt != 0 {
		gP = lt
		goto gD
	}
	goto gu
gv:
	m.StepsLeft = b - 1
	Fn4019(m, dM, 18084512)
	a = m.M
	b = m.StepsLeft
	wh = m.G1
	if wh == 1 {
		lz = dL
		lA = dM
		lB = 0
		goto M
	}
	goto gw
gx:
	base.Wasm_trap_unreachable()
	for {
	}
gz:
	lv = aV + 20
	if dL&1 != 0 {
		goto gE
	}
	wk = *(*int32)(unsafe.Add(a, uint32(lv)))
	lw = wk
gF:
	BZ = *(*int64)(unsafe.Add(a, uint32(lw)))
	if BZ == 0 {
		goto gG
	}
	lx = 6
gH:
	lC = lx
	goto L
gE:
	lw = lv
	goto gF
gG:
	lx = 0
	goto gH
gA:
	m.StepsLeft = b - 1
	Fn4020(m, aV, 16782526)
	a = m.M
	b = m.StepsLeft
	ly = 1
	wm = m.G1
	if wm == ly {
		lz = dN
		lA = dO
		lB = ly
		goto M
	}
	goto gB
gC:
	base.Wasm_trap_unreachable()
	for {
	}
dP:
	dP = gR
	goto dQ
dR:
	if dP != 0 {
		dW = ch
		gY = dP
		dX = aG
		dY = d
		goto B
	}
	lD = d + 124
	wA = *(*int32)(unsafe.Add(a, uint32(lD)))
	bm = lD
	dQ = wA
	goto dS
dT:
	cj = 0
	wC = m.G1
	if wC == 2 {
		goto gI
	}
	aW = dQ
	cl = cj
	lE = cj
	lF = cj
	cK = 0
gJ:
	wL = m.G1
	if wL == 2 {
		goto gK
	}
	gS = cj
gL:
	wS = m.G1
	if wS == 0 {
		goto gM
	}
	gU = cj
	bI = lE
	gV = lF
gN:
	wU = m.G1
	if wU == 0 {
		goto gO
	}
	lJ = gU
	dR = cl
	dS = bI
	eE = cK
gP:
	wW = m.G1
	if wW == 0 {
		goto gQ
	}
gR:
	wX = m.G1
	lL = 0
	if base.B2i32(wX == lL)|base.B2i32(gS == lL) != 0 {
		goto gS
	}
gT:
	wZ = m.G1
	if wZ == 0 {
		goto gU
	}
gV:
	w0 = m.G1
	if w0 == 0 {
		goto gW
	}
	dT = dR
	dU = dS
	eF = eE
l:
	w2 = m.G1
	if base.B2i32(w2 == 0)|base.B2i32(gS == 1) != 0 {
		goto gX
	}
gY:
	w4 = m.G1
	if w4 == 0 {
		goto gZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	xe = m.G1
	if xe == 1 {
		t = g
		u = h
		v = e
		w = bm
		x = dQ
		y = p
		z = aG
		A = au
		B = i
		C = j
		D = c
		E = ay
		F = d
		G = az
		H = aA
		I = av
		J = aB
		K = l
		L = aC
		N = n
		O = q
		P = aD
		Q = aE
		R = aF
		S = o
		T = k
		U = 13
		goto a
	}
	dV = lT
	goto dU
gI:
	wD = m.G2
	wE = m.G2
	wF = *(*int32)(unsafe.Add(a, uint32(wE)))
	*(*int32)(unsafe.Add(a, uint32(wD))) = wF - 24
	wG = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(wG)))
	wH = *(*int32)(unsafe.Add(a, uint32(ck)))
	wI = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	wJ = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	B0 = *(*int64)(unsafe.Add(a, uint32(ck)+12))
	wK = *(*int32)(unsafe.Add(a, uint32(ck)+20))
	aW = wH
	cl = wK
	lE = wI
	lF = wJ
	cK = B0
	goto gJ
O:
	w5 = m.G2
	w6 = *(*int32)(unsafe.Add(a, uint32(w5)))
	*(*int32)(unsafe.Add(a, uint32(w6))) = lS
	w7 = m.G2
	w8 = m.G2
	w9 = *(*int32)(unsafe.Add(a, uint32(w8)))
	*(*int32)(unsafe.Add(a, uint32(w7))) = w9 + 4
	xa = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(xa)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = aW
	*(*int32)(unsafe.Add(a, uint32(cm)+4)) = lR
	*(*int32)(unsafe.Add(a, uint32(cm)+8)) = gV
	*(*int64)(unsafe.Add(a, uint32(cm)+12)) = nk
	*(*int32)(unsafe.Add(a, uint32(cm)+20)) = lQ
	xb = m.G2
	xc = m.G2
	xd = *(*int32)(unsafe.Add(a, uint32(xc)))
	*(*int32)(unsafe.Add(a, uint32(xb))) = xd + 24
	lT = 0
	goto N
gK:
	wM = m.G2
	wN = m.G2
	wO = *(*int32)(unsafe.Add(a, uint32(wN)))
	*(*int32)(unsafe.Add(a, uint32(wM))) = wO - 4
	wP = m.G2
	wQ = *(*int32)(unsafe.Add(a, uint32(wP)))
	wR = *(*int32)(unsafe.Add(a, uint32(wQ)))
	gS = wR
	goto gL
gM:
	wT = m.G0
	gT = wT - 16
	m.G0 = gT
	lG = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(gT)+12)) = lG
	gU = lG
	bI = base.B2i32(aW == 0)
	gV = gT
	goto gN
gO:
	if bI != 0 {
		dT = cl
		dU = bI
		eF = cK
		goto l
	}
	if aW&3 != 0 {
		dT = cl
		dU = bI
		eF = cK
		goto l
	}
	wV = *(*int32)(unsafe.Add(a, uint32(aW)))
	if wV&31 != 12 {
		dT = cl
		dU = bI
		eF = cK
		goto l
	}
	B1 = *(*int64)(unsafe.Add(a, uint32(gU+32)))
	lH = *(*int32)(unsafe.Add(a, uint32(aW+16)))
	lI = lH & -2
	lJ = lI
	dR = lH
	dS = lI
	eE = B1
	goto gP
gQ:
	gW = lJ
g0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gW == 18084512 {
		goto gV
	}
	lK = *(*int32)(unsafe.Add(a, uint32(gW+52)))
	if lK != 0 {
		gW = lK
		goto g0
	}
	goto gR
gS:
	m.StepsLeft = b - 1
	Fn4019(m, dS, 18084512)
	a = m.M
	b = m.StepsLeft
	wY = m.G1
	if wY == 1 {
		lQ = dR
		lR = dS
		nk = eE
		lS = 0
		goto O
	}
	goto gT
gU:
	base.Wasm_trap_unreachable()
	for {
	}
gW:
	lM = aW + 20
	if dR&1 != 0 {
		goto g1
	}
	w1 = *(*int32)(unsafe.Add(a, uint32(lM)))
	lN = w1
g2:
	B2 = *(*int64)(unsafe.Add(a, uint32(lN)))
	m.G0 = gV + 16
	if eE == B2 {
		goto g3
	}
	lO = 0
g4:
	lT = lO
	goto N
g1:
	lN = lM
	goto g2
g3:
	lO = 6
	goto g4
gX:
	m.StepsLeft = b - 1
	Fn4020(m, aW, 16782526)
	a = m.M
	b = m.StepsLeft
	lP = 1
	w3 = m.G1
	if w3 == lP {
		lQ = dT
		lR = dU
		nk = eF
		lS = lP
		goto O
	}
	goto gY
gZ:
	base.Wasm_trap_unreachable()
	for {
	}
dV:
	if dV != 0 {
		dW = bm
		gY = dV
		dX = aG
		dY = d
		goto B
	}
	xg = *(*int32)(unsafe.Add(a, uint32(bm)))
	cn = xg
	co = f + 288
	goto dW
dX:
	m.StepsLeft = b - 1
	xi = Fn8033(m, cn, 3023, co)
	a = m.M
	b = m.StepsLeft
	xj = m.G1
	if xj == 1 {
		t = g
		u = h
		v = e
		w = bm
		x = cn
		y = p
		z = aG
		A = au
		B = i
		C = j
		D = c
		E = ay
		F = co
		G = az
		H = aA
		I = av
		J = aB
		K = l
		L = aC
		N = n
		O = q
		P = aD
		Q = aE
		R = aF
		S = o
		T = k
		U = 14
		goto a
	}
	gX = xi
	goto dY
dZ:
	dZ = gY
	goto d0
d1:
	m.StepsLeft = b - 1
	xn = Fn5292(m, dZ)
	a = m.M
	b = m.StepsLeft
	xo = m.G1
	if xo == 1 {
		t = g
		u = h
		v = e
		w = dW
		x = dZ
		y = p
		z = dX
		A = au
		B = i
		C = j
		D = c
		E = ay
		F = dY
		G = az
		H = aA
		I = av
		J = aB
		K = l
		L = aC
		N = n
		O = q
		P = aD
		Q = aE
		R = aF
		S = o
		T = k
		U = 15
		goto a
	}
	lU = xn
	goto d2
d3:
	xq = *(*int32)(unsafe.Add(a, uint32(f)+276))
	if xq != 0 {
		goto g5
	}
g6:
	hd = base.B2i32(c <= 0)
	goto d4
g5:
	hc = f + 276
	xr = *(*int32)(unsafe.Add(a, uint32(hc)))
	if xr == 0 {
		goto P
	}
	lV = *(*int32)(unsafe.Add(a, uint32(hc)))
	lW = 0
	*(*int32)(unsafe.Add(a, uint32(hc))) = lW
	if lV == lW {
		goto P
	}
	lX = lV + 4
	xs = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int64)(unsafe.Add(a, uint32(lX))) = 0
	m.StepsLeft = b - 1
	Fn4615(m, xs)
	a = m.M
	b = m.StepsLeft
P:
	goto g6
d5:
	if hd != 0 {
		goto C
	}
	he = c << 2
	goto d6
d8:
	l3 = *(*int32)(unsafe.Add(a, uint32(cp)))
	d1 = l3
	d2 = base.B2i32(l3 == 0)
	goto d9
ea:
	if d2 != 0 {
		l7 = d2
		goto ee
	}
	xw = *(*int32)(unsafe.Add(a, uint32(he+cp)))
	d3 = xw
	goto eb
ec:
	xy = m.G1
	if xy == 2 {
		goto g7
	}
	hg = d3
	hh = d1
g8:
	xF = m.G1
	xG = m.G1
	if xG == 2 {
		goto g9
	}
	l5 = 0
ha:
	if base.B2i32(xF == 0)|base.B2i32(l5 == 0) != 0 {
		goto hb
	}
Q:
	xX = m.G1
	if xX == 1 {
		t = g
		u = h
		v = e
		w = d1
		x = d3
		y = p
		z = d0
		A = he
		B = i
		C = j
		D = hf
		E = g2
		F = g3
		G = cp
		H = g5
		I = g6
		J = g7
		K = l
		L = g8
		N = n
		O = q
		P = g9
		Q = ha
		R = hb
		S = o
		T = k
		U = 16
		goto a
	}
	goto ed
g7:
	xz = m.G2
	xA = m.G2
	xB = *(*int32)(unsafe.Add(a, uint32(xA)))
	*(*int32)(unsafe.Add(a, uint32(xz))) = xB - 8
	xC = m.G2
	l4 = *(*int32)(unsafe.Add(a, uint32(xC)))
	xD = *(*int32)(unsafe.Add(a, uint32(l4)))
	xE = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	hg = xD
	hh = xE
	goto g8
hc:
	xO = m.G2
	xP = *(*int32)(unsafe.Add(a, uint32(xO)))
	*(*int32)(unsafe.Add(a, uint32(xP))) = 0
	xQ = m.G2
	xR = m.G2
	xS = *(*int32)(unsafe.Add(a, uint32(xR)))
	*(*int32)(unsafe.Add(a, uint32(xQ))) = xS + 4
	xT = m.G2
	l6 = *(*int32)(unsafe.Add(a, uint32(xT)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = hg
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = hh
	xU = m.G2
	xV = m.G2
	xW = *(*int32)(unsafe.Add(a, uint32(xV)))
	*(*int32)(unsafe.Add(a, uint32(xU))) = xW + 8
	goto Q
g9:
	xH = m.G2
	xI = m.G2
	xJ = *(*int32)(unsafe.Add(a, uint32(xI)))
	*(*int32)(unsafe.Add(a, uint32(xH))) = xJ - 4
	xK = m.G2
	xL = *(*int32)(unsafe.Add(a, uint32(xK)))
	xM = *(*int32)(unsafe.Add(a, uint32(xL)))
	l5 = xM
	goto ha
hb:
	m.StepsLeft = b - 1
	Fn7578(m, hg, hh)
	a = m.M
	b = m.StepsLeft
	xN = m.G1
	if xN == 1 {
		goto hc
	}
	goto Q
ef:
	l8 = hf - 1
	if l8 != 0 {
		lY = d1
		lZ = l7
		hf = l8
		cp = cp + 4
		goto d7
	}
	goto C
eg:
	x0 = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if x0 != 0 {
		goto hd
	}
he:
	m.G0 = f + 304
	hj = g
	hk = h
	hl = e
	mc = p
	hm = i
	md = j
	hn = l
	ho = n
	hp = q
	hq = o
	hr = k
	me = d0
	goto D
hd:
	hi = f + 272
	x1 = *(*int32)(unsafe.Add(a, uint32(hi)))
	if x1 == 0 {
		goto R
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(hi)))
	ma = 0
	*(*int32)(unsafe.Add(a, uint32(hi))) = ma
	if l9 == ma {
		goto R
	}
	mb = l9 + 4
	x2 = *(*int32)(unsafe.Add(a, uint32(mb)))
	*(*int64)(unsafe.Add(a, uint32(mb))) = 0
	m.StepsLeft = b - 1
	Fn4615(m, x2)
	a = m.M
	b = m.StepsLeft
R:
	goto he
aQ:
	yf = *(*int32)(unsafe.Add(a, uint32(bn<<2+bJ)))
	d5 = yf
	d6 = 1
	goto aR
aS:
	hF = 0
	yh = m.G1
	if yh == 2 {
		goto hf
	}
	aR = d5
	mf = hF
	hH = hF
hg:
	yp = m.G1
	if yp == 2 {
		goto hh
	}
	hI = hF
hi:
	yw = m.G1
	if yw == 0 {
		goto hj
	}
	hK = mf
hk:
	yz = m.G1
	mi = 0
	if base.B2i32(yz == mi)|base.B2i32(hI == mi) != 0 {
		goto hl
	}
	bo = hK
hm:
	yC = m.G1
	if yC != 0 {
		goto hn
	}
	hM = base.B2i32(bo == 0)
ho:
	yD = m.G1
	if yD == 0 {
		goto hp
	}
hq:
	yF = m.G1
	if base.B2i32(yF == 0)|base.B2i32(hI == 1) != 0 {
		goto hr
	}
	mk = bo
hs:
	ml = mk
ht:
	yI = m.G1
	if yI == 0 {
		goto hu
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	yS = m.G1
	if yS == 1 {
		Y = cq
		Z = bJ
		aa = bn
		ab = d5
		ac = bK
		ad = cs
		ae = d4
		af = d6
		ag = bL
		ah = ct
		ai = 5
		goto b
	}
	d7 = hO
	goto aT
hf:
	yi = m.G2
	yj = m.G2
	yk = *(*int32)(unsafe.Add(a, uint32(yj)))
	*(*int32)(unsafe.Add(a, uint32(yi))) = yk - 12
	yl = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(yl)))
	ym = *(*int32)(unsafe.Add(a, uint32(hG)))
	yn = *(*int32)(unsafe.Add(a, uint32(hG)+8))
	yo = *(*int32)(unsafe.Add(a, uint32(hG)+4))
	aR = ym
	mf = yo
	hH = yn
	goto hg
S:
	yJ = m.G2
	yK = *(*int32)(unsafe.Add(a, uint32(yJ)))
	*(*int32)(unsafe.Add(a, uint32(yK))) = mo
	yL = m.G2
	yM = m.G2
	yN = *(*int32)(unsafe.Add(a, uint32(yM)))
	*(*int32)(unsafe.Add(a, uint32(yL))) = yN + 4
	yO = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(yO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = aR
	*(*int32)(unsafe.Add(a, uint32(hN)+4)) = mm
	*(*int32)(unsafe.Add(a, uint32(hN)+8)) = mn
	yP = m.G2
	yQ = m.G2
	yR = *(*int32)(unsafe.Add(a, uint32(yQ)))
	*(*int32)(unsafe.Add(a, uint32(yP))) = yR + 12
	hO = 0
	goto m
hh:
	yq = m.G2
	yr = m.G2
	ys = *(*int32)(unsafe.Add(a, uint32(yr)))
	*(*int32)(unsafe.Add(a, uint32(yq))) = ys - 4
	yt = m.G2
	yu = *(*int32)(unsafe.Add(a, uint32(yt)))
	yv = *(*int32)(unsafe.Add(a, uint32(yu)))
	hI = yv
	goto hi
hj:
	yx = base.B2i32(aR == 0)
	if aR == 0 {
		hJ = yx
		goto n
	}
	mg = aR & 3
	if mg != 0 {
		hJ = mg
		goto n
	}
	mh = *(*int32)(unsafe.Add(a, uint32(aR)))
	yy = base.B2i32(mh&31 != 5)
	if mh&31 != 5 {
		hJ = yy
		goto n
	}
	hO = aR
	goto m
n:
	hK = hJ
	goto hk
hl:
	hL = 0
	m.StepsLeft = b - 1
	yA = Fn8625(m, aR, 3473, hL, hL)
	a = m.M
	b = m.StepsLeft
	yB = m.G1
	if yB == 1 {
		mm = hK
		mn = hH
		mo = hL
		goto S
	}
	bo = yA
	goto hm
hn:
	hM = hH
	goto ho
hp:
	if hM != 0 {
		goto T
	}
	if bo&3 != 0 {
		goto T
	}
	yE = *(*int32)(unsafe.Add(a, uint32(bo)))
	if yE&31 == 5 {
		ml = bo
		goto ht
	}
T:
	goto hq
hr:
	m.StepsLeft = b - 1
	yG = Fn6072(m, aR)
	a = m.M
	b = m.StepsLeft
	mj = 1
	yH = m.G1
	if yH == mj {
		mm = bo
		mn = hM
		mo = mj
		goto S
	}
	mk = yG
	goto hs
hu:
	hO = ml
	goto m
aU:
	d8 = d4
	goto aV
aW:
	m.StepsLeft = b - 1
	yV = Fn5290(m, d7, bK, d8)
	a = m.M
	b = m.StepsLeft
	yW = m.G1
	if yW == 1 {
		Y = cq
		Z = bJ
		aa = bn
		ab = d7
		ac = bK
		ad = cs
		ae = d8
		af = d6
		ag = bL
		ah = ct
		ai = 6
		goto b
	}
	mp = yV
	goto aX
aY:
	if aY < 0 {
		m6 = aX
		m7 = bM
		m8 = bN
		m9 = aY
		ir = bO
		na = bP
		nb = bQ
		nc = hP
		nd = bp
		ne = bR
		nf = bS
		goto bv
	}
	bT = base.B2i32(1073741823 < uint32(aY))
	goto aZ
a0:
	yZ = m.G1
	if base.B2i32(yZ == 0)|base.B2i32(bP == 7) != 0 {
		goto hv
	}
	mz = aY
hw:
	eb = mz
	goto a1
hv:
	hQ = 0
	y0 = m.G1
	if y0 == 2 {
		goto hx
	}
	cu = aY
	mq = hQ
	mr = hQ
hy:
	y8 = m.G1
	if y8 == 2 {
		goto hz
	}
	ms = hQ
hA:
	zf = m.G1
	if zf == 0 {
		goto hB
	}
	d9 = mq
	ea = mr
hC:
	zh = m.G1
	mu = 0
	if base.B2i32(zh == mu)|base.B2i32(ms == mu) != 0 {
		goto hD
	}
	bq = d9
hE:
	zk = m.G1
	if zk == 0 {
		goto hF
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	zv = m.G1
	if zv == 1 {
		Y = aX
		Z = bM
		aa = bN
		ab = aY
		ac = bO
		ad = bQ
		ae = bT
		af = bp
		ag = bR
		ah = bS
		ai = 7
		goto b
	}
	mz = my
	goto hw
hx:
	y1 = m.G2
	y2 = m.G2
	y3 = *(*int32)(unsafe.Add(a, uint32(y2)))
	*(*int32)(unsafe.Add(a, uint32(y1))) = y3 - 12
	y4 = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(y4)))
	y5 = *(*int32)(unsafe.Add(a, uint32(hR)))
	y6 = *(*int32)(unsafe.Add(a, uint32(hR)+4))
	y7 = *(*int32)(unsafe.Add(a, uint32(hR)+8))
	cu = y5
	mq = y6
	mr = y7
	goto hy
hG:
	zm = m.G2
	zn = *(*int32)(unsafe.Add(a, uint32(zm)))
	*(*int32)(unsafe.Add(a, uint32(zn))) = 0
	zo = m.G2
	zp = m.G2
	zq = *(*int32)(unsafe.Add(a, uint32(zp)))
	*(*int32)(unsafe.Add(a, uint32(zo))) = zq + 4
	zr = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(zr)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = cu
	*(*int32)(unsafe.Add(a, uint32(hU)+4)) = d9
	*(*int32)(unsafe.Add(a, uint32(hU)+8)) = ea
	zs = m.G2
	zt = m.G2
	zu = *(*int32)(unsafe.Add(a, uint32(zt)))
	*(*int32)(unsafe.Add(a, uint32(zs))) = zu + 12
	my = 0
	goto U
hz:
	y9 = m.G2
	za = m.G2
	zb = *(*int32)(unsafe.Add(a, uint32(za)))
	*(*int32)(unsafe.Add(a, uint32(y9))) = zb - 4
	zc = m.G2
	zd = *(*int32)(unsafe.Add(a, uint32(zc)))
	ze = *(*int32)(unsafe.Add(a, uint32(zd)))
	ms = ze
	goto hA
hB:
	mt = cu >> 31
	zg = *(*int32)(unsafe.Add(a, _consts[64]))
	d9 = zg
	ea = mt ^ cu - mt
	goto hC
hD:
	hS = 1
	m.StepsLeft = b - 1
	zi = Fn3252(m, d9, hS, hS)
	a = m.M
	b = m.StepsLeft
	zj = m.G1
	if zj == hS {
		goto hG
	}
	bq = zi
	goto hE
hF:
	hT = *(*int32)(unsafe.Add(a, uint32(bq)))
	if hT&16384 != 0 {
		goto hH
	}
	zl = *(*int32)(unsafe.Add(a, uint32(bq+16)))
	*(*int32)(unsafe.Add(a, uint32(zl))) = ea
	mw = hT
	mx = 1
hI:
	*(*int32)(unsafe.Add(a, uint32(bq+12))) = mx
	if cu < 0 {
		goto hJ
	}
hK:
	my = bq
	goto U
hH:
	mv = hT&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(bq))) = mv
	mw = mv
	mx = ea
	goto hI
hJ:
	*(*int32)(unsafe.Add(a, uint32(bq))) = mw & -8193
	goto hK
a2:
	hV = 0
	zx = m.G1
	if zx == 2 {
		goto hL
	}
	bU = eb
	br = bQ
	mB = hV
	mC = hV
hM:
	zG = m.G1
	if zG == 2 {
		goto hN
	}
	cv = hV
hO:
	zN = m.G1
	if zN == 0 {
		goto hP
	}
	aH = mB
	ed = mC
hQ:
	zP = m.G1
	if ed != 0 {
		goto hR
	}
	mE = 1
hS:
	if mE != 0 {
		goto hT
	}
	aL = bU
hU:
	zU = m.G1
	if zU != 0 {
		goto hV
	}
	cw = base.B2i32(aL == 0)
hW:
	zV = m.G1
	if zV == 0 {
		goto hX
	}
hY:
	zX = m.G1
	if base.B2i32(zX == 0)|base.B2i32(cv == 1) != 0 {
		goto hZ
	}
	hX = aL
h0:
	z0 = m.G1
	if z0 == 0 {
		hY = hX
		goto V
	}
	cx = hX
o:
	z1 = m.G1
	if z1 == 0 {
		goto h1
	}
	ee = cx
	ef = br
h2:
	z2 = m.G1
	if base.B2i32(z2 == 0)|base.B2i32(cv == 2) != 0 {
		goto h3
	}
h4:
	z4 = m.G1
	if z4 == 0 {
		goto h5
	}
	eg = ee
h6:
	z7 = m.G1
	if base.B2i32(z7 == 0)|base.B2i32(cv == 3) != 0 {
		goto h7
	}
	mI = eg
h8:
	hY = mI
V:
	Aa = m.G1
	if Aa == 0 {
		goto h9
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Ak = m.G1
	if Ak == 1 {
		Y = aX
		Z = bM
		aa = bN
		ab = eb
		ac = bO
		ad = bQ
		ae = bT
		af = bp
		ag = bR
		ah = bS
		ai = 8
		goto b
	}
	hZ = mJ
	goto a3
hL:
	zy = m.G2
	zz = m.G2
	zA = *(*int32)(unsafe.Add(a, uint32(zz)))
	*(*int32)(unsafe.Add(a, uint32(zy))) = zA - 16
	zB = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(zB)))
	zC = *(*int32)(unsafe.Add(a, uint32(ec)))
	zD = *(*int32)(unsafe.Add(a, uint32(ec)+8))
	zE = *(*int32)(unsafe.Add(a, uint32(ec)+12))
	zF = *(*int32)(unsafe.Add(a, uint32(ec)+4))
	bU = zC
	br = zF
	mB = zD
	mC = zE
	goto hM
e:
	Ab = m.G2
	Ac = *(*int32)(unsafe.Add(a, uint32(Ab)))
	*(*int32)(unsafe.Add(a, uint32(Ac))) = ek
	Ad = m.G2
	Ae = m.G2
	Af = *(*int32)(unsafe.Add(a, uint32(Ae)))
	*(*int32)(unsafe.Add(a, uint32(Ad))) = Af + 4
	Ag = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(Ag)))
	*(*int32)(unsafe.Add(a, uint32(el))) = eh
	*(*int32)(unsafe.Add(a, uint32(el)+4)) = ei
	*(*int32)(unsafe.Add(a, uint32(el)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(el)+12)) = ej
	Ah = m.G2
	Ai = m.G2
	Aj = *(*int32)(unsafe.Add(a, uint32(Ai)))
	*(*int32)(unsafe.Add(a, uint32(Ah))) = Aj + 16
	mJ = 0
	goto W
hN:
	zH = m.G2
	zI = m.G2
	zJ = *(*int32)(unsafe.Add(a, uint32(zI)))
	*(*int32)(unsafe.Add(a, uint32(zH))) = zJ - 4
	zK = m.G2
	zL = *(*int32)(unsafe.Add(a, uint32(zK)))
	zM = *(*int32)(unsafe.Add(a, uint32(zL)))
	cv = zM
	goto hO
hP:
	zO = m.G0
	mD = zO - 16
	m.G0 = mD
	aH = mD
	ed = base.B2i32(bU&1 == 0)
	goto hQ
hR:
	mE = zP
	goto hS
hT:
	zQ = m.G1
	mF = 0
	if base.B2i32(zQ == mF)|base.B2i32(cv == mF) != 0 {
		goto ia
	}
	hW = bU
ib:
	zT = m.G1
	if zT == 0 {
		hY = hW
		goto V
	}
	aL = hW
	goto hU
ia:
	m.StepsLeft = b - 1
	zR = Fn5918(m, bU, br)
	a = m.M
	b = m.StepsLeft
	zS = m.G1
	if zS == 1 {
		eh = bU
		ei = br
		ej = ed
		ek = 0
		goto e
	}
	hW = zR
	goto ib
hV:
	cw = ed
	goto hW
hX:
	if cw != 0 {
		cx = aL
		goto o
	}
	if aL&2 != 0 {
		cx = aL
		goto o
	}
	zW = *(*int32)(unsafe.Add(a, uint32(aL)))
	if zW&31 != 10 {
		cx = aL
		goto o
	}
	goto hY
hZ:
	m.StepsLeft = b - 1
	zY = Fn3309(m, aL, br)
	a = m.M
	b = m.StepsLeft
	mG = 1
	zZ = m.G1
	if zZ == mG {
		eh = aL
		ei = br
		ej = cw
		ek = mG
		goto e
	}
	hX = zY
	goto h0
h1:
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = cx
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = br
	ee = aH + 12
	ef = aH + 8
	goto h2
h3:
	m.StepsLeft = b - 1
	Fn5883(m, ee, ef)
	a = m.M
	b = m.StepsLeft
	z3 = m.G1
	if z3 == 1 {
		eh = ee
		ei = ef
		ej = cw
		ek = 2
		goto e
	}
	goto h4
h5:
	z5 = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	*(*int32)(unsafe.Add(a, uint32(aH))) = z5
	z6 = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	eg = z6
	goto h6
h7:
	mH = 1
	m.StepsLeft = b - 1
	z8 = Fn8625(m, eg, 43, mH, aH)
	a = m.M
	b = m.StepsLeft
	z9 = m.G1
	if z9 == mH {
		eh = eg
		ei = ef
		ej = cw
		ek = 3
		goto e
	}
	mI = z8
	goto h8
h9:
	m.G0 = aH + 16
	mJ = hY
	goto W
a4:
	em = bN + bp
	mK = base.B2i32(em < aX)
	if em < aX {
		g = aX
		h = bM
		e = em
		jg = mK
		i = bO
		j = bP
		l = hZ
		n = bT
		e6 = bp
		o = bR
		k = bS
		goto aI
	}
	mL = em
	mM = mK
	goto a5
a7:
	m.StepsLeft = b
	return h0
a9:
	Ao = *(*int32)(unsafe.Add(a, _consts[61]))
	en = Ao
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn3993(m, en, 16848498, 0)
	a = m.M
	b = m.StepsLeft
	Aq = m.G1
	if Aq == 1 {
		Y = en
		Z = h1
		aa = h2
		ab = h3
		ac = h4
		ad = h6
		ae = h7
		af = h8
		ag = h9
		ah = ia
		ai = 9
		goto b
	}
	goto bc
bd:
	base.Wasm_trap_unreachable()
	for {
	}
be:
	m.StepsLeft = b - 1
	Fn4103(m, bV)
	a = m.M
	b = m.StepsLeft
	At = m.G1
	if At == 1 {
		Y = cy
		Z = cz
		aa = bV
		ab = cA
		ac = cB
		ad = cD
		ae = cE
		af = cF
		ag = cG
		ah = cH
		ai = 10
		goto b
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	Aw = *(*int32)(unsafe.Add(a, _consts[61]))
	eo = Aw
	goto bj
bk:
	m.StepsLeft = b - 1
	Fn3993(m, eo, 16848498, 0)
	a = m.M
	b = m.StepsLeft
	Ay = m.G1
	if Ay == 1 {
		Y = eo
		Z = ib
		aa = ic
		ab = id
		ac = ie
		ad = ih
		ae = ii
		af = ij
		ag = ik
		ah = il
		ai = 11
		goto b
	}
	goto bl
bm:
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	in = 0
	AB = m.G1
	if AB == 2 {
		goto ic
	}
	m0 = in
	m1 = in
id:
	AI = m.G1
	if AI == 2 {
		goto ie
	}
	m2 = in
ig:
	AP = m.G1
	if AP == 0 {
		goto ih
	}
	ip = m0
	iq = m1
ii:
	AR = m.G1
	m4 = 0
	if base.B2i32(AR == m4)|base.B2i32(m2 == m4) != 0 {
		goto ij
	}
ik:
	AT = m.G1
	if AT == 0 {
		goto il
	}
X:
	A3 = m.G1
	if A3 == 1 {
		Y = im
		Z = ep
		aa = eq
		ab = er
		ac = es
		ad = eu
		ae = ev
		af = ew
		ag = ex
		ah = ey
		ai = 12
		goto b
	}
	goto bp
ic:
	AC = m.G2
	AD = m.G2
	AE = *(*int32)(unsafe.Add(a, uint32(AD)))
	*(*int32)(unsafe.Add(a, uint32(AC))) = AE - 8
	AF = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(AF)))
	AG = *(*int32)(unsafe.Add(a, uint32(mZ)))
	AH = *(*int32)(unsafe.Add(a, uint32(mZ)+4))
	m0 = AH
	m1 = AG
	goto id
im:
	AU = m.G2
	AV = *(*int32)(unsafe.Add(a, uint32(AU)))
	*(*int32)(unsafe.Add(a, uint32(AV))) = 0
	AW = m.G2
	AX = m.G2
	AY = *(*int32)(unsafe.Add(a, uint32(AX)))
	*(*int32)(unsafe.Add(a, uint32(AW))) = AY + 4
	AZ = m.G2
	m5 = *(*int32)(unsafe.Add(a, uint32(AZ)))
	*(*int32)(unsafe.Add(a, uint32(m5))) = iq
	*(*int32)(unsafe.Add(a, uint32(m5)+4)) = ip
	A0 = m.G2
	A1 = m.G2
	A2 = *(*int32)(unsafe.Add(a, uint32(A1)))
	*(*int32)(unsafe.Add(a, uint32(A0))) = A2 + 8
	goto X
ie:
	AJ = m.G2
	AK = m.G2
	AL = *(*int32)(unsafe.Add(a, uint32(AK)))
	*(*int32)(unsafe.Add(a, uint32(AJ))) = AL - 4
	AM = m.G2
	AN = *(*int32)(unsafe.Add(a, uint32(AM)))
	AO = *(*int32)(unsafe.Add(a, uint32(AN)))
	m2 = AO
	goto ig
ih:
	AQ = m.G0
	io = AQ - 16
	m.G0 = io
	m3 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(io)+12)) = m3
	ip = m3
	iq = io
	goto ii
ij:
	m.StepsLeft = b - 1
	Fn8087(m, ip)
	a = m.M
	b = m.StepsLeft
	AS = m.G1
	if AS == 1 {
		goto im
	}
	goto ik
il:
	m.G0 = iq + 16
	goto X
bq:
	A5 = *(*int32)(unsafe.Add(a, _consts[61]))
	ez = A5
	goto br
bs:
	m.StepsLeft = b - 1
	Fn3993(m, ez, 17969328, 0)
	a = m.M
	b = m.StepsLeft
	A7 = m.G1
	if A7 == 1 {
		Y = ez
		Z = ep
		aa = eq
		ab = er
		ac = es
		ad = eu
		ae = ev
		af = ew
		ag = ex
		ah = ey
		ai = 13
		goto b
	}
	goto bt
bu:
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	is = 0
	Ba = m.G1
	if Ba == 2 {
		goto in
	}
	bs = ir
	ng = is
	nh = is
io:
	Bi = m.G1
	if Bi == 2 {
		goto ip
	}
	eA = is
iq:
	Bp = m.G1
	if Bp == 0 {
		goto ir
	}
	eB = ng
	cI = nh
is:
	Bs = m.G1
	ni = 0
	if base.B2i32(Bs == ni)|base.B2i32(eA == ni) != 0 {
		goto it
	}
	cJ = eB
iu:
	Bv = m.G1
	if Bv != 0 {
		goto iv
	}
	eC = base.B2i32(cI != 64)
iw:
	Bw = m.G1
	if Bw == 0 {
		goto ix
	}
	eD = bs
iy:
	Bz = m.G1
	if base.B2i32(Bz == 0)|base.B2i32(eA == 1) != 0 {
		goto iz
	}
iA:
	iu = eD
Y:
	BC = m.G1
	if base.B2i32(BC == 0)|base.B2i32(eA == 2) != 0 {
		goto iB
	}
iC:
	BE = m.G1
	if BE == 0 {
		goto iD
	}
iE:
	BO = m.G1
	if BO == 1 {
		Y = m6
		Z = m7
		aa = m8
		ab = m9
		ac = ir
		ad = nb
		ae = nc
		af = nd
		ag = ne
		ah = nf
		ai = 14
		goto b
	}
	goto bx
in:
	Bb = m.G2
	Bc = m.G2
	Bd = *(*int32)(unsafe.Add(a, uint32(Bc)))
	*(*int32)(unsafe.Add(a, uint32(Bb))) = Bd - 12
	Be = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(Be)))
	Bf = *(*int32)(unsafe.Add(a, uint32(it)))
	Bg = *(*int32)(unsafe.Add(a, uint32(it)+4))
	Bh = *(*int32)(unsafe.Add(a, uint32(it)+8))
	bs = Bf
	ng = Bh
	nh = Bg
	goto io
p:
	BF = m.G2
	BG = *(*int32)(unsafe.Add(a, uint32(BF)))
	*(*int32)(unsafe.Add(a, uint32(BG))) = iy
	BH = m.G2
	BI = m.G2
	BJ = *(*int32)(unsafe.Add(a, uint32(BI)))
	*(*int32)(unsafe.Add(a, uint32(BH))) = BJ + 4
	BK = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(BK)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iv
	*(*int32)(unsafe.Add(a, uint32(iz)+4)) = ix
	*(*int32)(unsafe.Add(a, uint32(iz)+8)) = iw
	BL = m.G2
	BM = m.G2
	BN = *(*int32)(unsafe.Add(a, uint32(BM)))
	*(*int32)(unsafe.Add(a, uint32(BL))) = BN + 12
	goto iE
ip:
	Bj = m.G2
	Bk = m.G2
	Bl = *(*int32)(unsafe.Add(a, uint32(Bk)))
	*(*int32)(unsafe.Add(a, uint32(Bj))) = Bl - 4
	Bm = m.G2
	Bn = *(*int32)(unsafe.Add(a, uint32(Bm)))
	Bo = *(*int32)(unsafe.Add(a, uint32(Bn)))
	eA = Bo
	goto iq
ir:
	Bq = *(*int32)(unsafe.Add(a, _consts[65]))
	Br = *(*int32)(unsafe.Add(a, uint32(bs+24)))
	eB = Br
	cI = Bq
	goto is
it:
	m.StepsLeft = b - 1
	Bt = Fn4099(m, 16868302, cI, eB)
	a = m.M
	b = m.StepsLeft
	Bu = m.G1
	if Bu == 1 {
		iv = bs
		iw = eB
		ix = cI
		iy = 0
		goto p
	}
	cJ = Bt
	goto iu
iv:
	eC = cI
	goto iw
ix:
	if eC != 0 {
		iu = bs
		goto Y
	}
	Bx = *(*int32)(unsafe.Add(a, uint32(bs+12)))
	if Bx&131072 == 0 {
		iu = bs
		goto Y
	}
	By = *(*int32)(unsafe.Add(a, _consts[66]))
	eD = By
	goto iy
iz:
	m.StepsLeft = b - 1
	BA = Fn8500(m, cJ, eD, 27)
	a = m.M
	b = m.StepsLeft
	nj = 1
	BB = m.G1
	if BB == nj {
		iv = eD
		iw = cJ
		ix = eC
		iy = nj
		goto p
	}
	goto iA
iB:
	m.StepsLeft = b - 1
	Fn4122(m, cJ)
	a = m.M
	b = m.StepsLeft
	BD = m.G1
	if BD == 1 {
		iv = iu
		iw = cJ
		ix = eC
		iy = 2
		goto p
	}
	goto iC
iD:
	base.Wasm_trap_unreachable()
	for {
	}
by:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7175(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, gR, gS, gT, gU, gV, ag, gW, gX, gY, gZ, g0, g1, g2, aa, ap int32
	var ah, dL, dM, dN, dO, g3, g4, g5, g6, g7, g8, g9, aq, ha, hb, bX int32
	var hc, hd, he, ar, as, at, au, hf, dP, hg, hh, hi, hj, hk, i, hl int32
	var hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, aO, ab, av, a9 int32
	var ba, I, dQ, dR, L, bb, bc, bd, be, hy, hz, hA, hB, hC, hD, hE int32
	var j, hF, hG, dS, c, aP, hH, dT, bY, hI, hJ, hK, hL, hM, aw, hN int32
	var hO, hP, hQ, hR, hS, ai, bf, bZ, b0, dU, dV, hT, hU, hV, hW, hX int32
	var hY, hZ, dW, h0, h1, dX, bg, u, h2, dY, dZ, h3, d0, b1, b2, b3 int32
	var h4, d1, h5, h6, b4, h7, h8, h9, b5, ia, ib, ic, id, ie, ig, ih int32
	var ax, ii, ij, ik, d2, il, aQ, im, d3, b6, b7, in, d4, b8, io, ip int32
	var d5, iq, b9, ir, ca, cb, is, d6, d7, e, f, g, k, cc, W, J int32
	var bh, bi, ac, it, iu, iv, cd, iw, bj, ix, ce, iy, bk, bl, bm, iz int32
	var d8, iA, iB, iC, d9, iD, iE, ea, N, aR, iF, eb, iG, cf, cg, ch int32
	var ec, ed, ci, ee, ef, cj, ck, cl, cm, eg, cn, eh, O, P, iH, ei int32
	var iI, ej, iJ, ek, iK, el, iL, em, iM, en, iN, eo, ep, aS, eq, er int32
	var co, iO, es, cp, aj, ay, et, aT, eu, iP, iQ, bn, aU, X, iR, cq int32
	var iS, iT, iU, iV, iW, az, iX, iY, iZ, i0, i1, i2, ak, bo, cr, bp int32
	var ev, ew, i3, i4, i5, i6, i7, i8, i9, ex, ja, jb, ey, bq, l, jc int32
	var ez, eA, jd, eB, cs, ct, cu, je, eC, jf, jg, cv, jh, ji, jj, cw int32
	var jk, jl, jm, jn, jo, jp, jq, aA, jr, js, jt, eD, ju, eE, jv, br int32
	var jw, jx, jy, ad, jz, eF, cx, cy, eG, jA, cz, eH, eI, eJ, eK, cA int32
	var jB, Q, R, jC, eL, jD, eM, jE, eN, jF, eO, jG, eP, jH, eQ, jI int32
	var eR, cB, jJ, eS, eT, jK, bs, bt, eU, eV, eW, eX, aB, aC, eY, aV int32
	var n, jL, eZ, aD, bu, jM, cC, jN, e0, e1, cD, e2, jO, bv, aE, al int32
	var bw, bx, jP, e3, jQ, jR, jS, e4, Y, jT, e5, e6, cE, cF, e7, cG int32
	var e8, e9, fa, cH, cI, cJ, cK, fb, S, T, jU, fc, jV, fd, jW, fe int32
	var jX, ff, jY, fg, jZ, fh, j0, fi, fj, aW, fk, fl, cL, j1, fm, aX int32
	var by, fn, cM, j2, j3, fo, bz, v, w, fp, ae, j4, j5, aY, j6, fq int32
	var j7, j8, cN, j9, ka, kb, bA, aZ, kc, kd, ke, cO, kf, bB, kg, kh int32
	var ki, bC, a0, kj, kk, kl, bD, km, kn, fr, fs, bE, ko, kp, bF, kq int32
	var cP, kr, ks, kt, ku, kv, aF, kw, kx, ky, kz, kA, kB, am, bG, cQ int32
	var bH, ft, fu, kC, kD, kE, kF, kG, kH, kI, fv, kJ, kK, fw, bI, o int32
	var kL, fx, fy, kM, fz, cR, cS, cT, kN, fA, kO, kP, cU, kQ, kR, kS int32
	var cV, kT, kU, kV, kW, kX, kY, kZ, aG, k0, k1, k2, fB, k3, fC, k4 int32
	var cW, aH, k5, k6, k7, Z, k8, fD, cX, cY, fE, fF, cZ, fG, fH, fI int32
	var fJ, c0, fK, k9, c1, U, V, la, fL, lb, fM, lc, fN, ld, fO, le int32
	var fP, lf, fQ, lg, fR, fS, c2, lh, fT, fU, li, bJ, c3, lj, lk, fV int32
	var c4, fW, fX, fY, ll, fZ, h, d, p, q, r, lm, ln, f0, lo, lp int32
	var f1, f2, f3, f4, f5, f6, f7, f8, lq, x, y, z, A, B, C, D int32
	var E, F, G, H, lr, ls, lt, lu, lv, lw, s, lx, ly, lz, c5, c6 int32
	var c7, c8, f9, c9, da, db, lA, a1, ga, gb, gc, gd, bK, ge, gf, lB int32
	var lC, lD, lE, dc, dd, de, lF, df, lG, lH, lI, lJ, lK, aI, lL, lM int32
	var lN, lO, lP, lQ, aJ, gg, aK, an, a2, bL, lR, lS, lT, lU, lV, lW int32
	var lX, bM, lY, lZ, bN, K, l3, gh, l4, l5, gi, bO, l6, l7, l8, l9 int32
	var ma, a3, mb, mc, md, me, mf, a4, aL, gj, gk, dg, mg, mh, mi, mj int32
	var mk, ml, mm, bP, mn, mo, gl, mp, mq, dh, af, mr, bQ, ms, gm, mt int32
	var mu, bR, mv, mw, bS, mx, my, gn, mz, di, mA, mB, mC, dj, dk, dl int32
	var mD, gp, mE, mF, mG, dm, dn, do, dp, dq, mH, mI, mJ, mK, mL, mM int32
	var a5, mN, mO, mP, mQ, mR, mS, bT, mT, dr, mU, mV, mW, mX, mY, a6 int32
	var mZ, m0, m1, m2, m3, bU, bV, bW, a7, gq, m4, m5, m6, m7, m8, m9 int32
	var na, ds, nb, nc, gr, nd, ne, aM, gs, nf, ng, gt, gu, nh, ni, dt int32
	var nj, nk, nl, du, dv, dw, nm, dx, nn, no, np, gv, gw, gx, gy, gz int32
	var nq, nr, ns, nt, nu, nv, a8, nw, nx, ny, gA, nz, nA, gB, nB, nC int32
	var gC, gD, gE, gF, nD, dy, nE, dz, gG, nF, dA, dB, dC, dD, dE, nG int32
	var nH, nI, nJ, nK, gH, nL, nM, nN, dF, dG, dH, dI, dJ, dK, nO, nP int32
	var nQ, nR, nS, nT, aN, nU, nV, nW, gI, nX, nY, gJ, gK, gL, gM, gN int32
	var gO, gP, gQ, nZ, n0, n1, n2, n3, n4, ao, n5, n6, n7 int32
	_, _, _ = mE, nn, nH
	t = 0
	gR = m.G1
	if gR == 2 {
		goto v
	}
	aa = l0
	ap = l1
	ah = l2
	dL = t
	dM = t
	dN = t
	dO = t
w:
	g3 = m.G1
	if g3 == 2 {
		goto x
	}
	aq = t
y:
	ha = m.G1
	if ha == 0 {
		goto z
	}
	ar = dL
	as = dM
	at = dN
	au = dO
A:
	hf = m.G1
	dP = 0
	if base.B2i32(hf == dP)|base.B2i32(aq == dP) != 0 {
		goto B
	}
	a1 = aa
	ga = ap
	gb = ah
	gc = ar
	gd = aq
	bK = as
	ge = at
	gf = au
C:
	lB = m.G1
	if lB == 0 {
		goto D
	}
	dc = a1
	dd = ga
	de = gb
E:
	lF = m.G1
	if base.B2i32(lF == 0)|base.B2i32(gd == 1) != 0 {
		goto F
	}
G:
	nY = m.G1
	if nY == 0 {
		goto H
	}
I:
	m.StepsLeft = b
	return
v:
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU - 28
	gV = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(gV)))
	gW = *(*int32)(unsafe.Add(a, uint32(ag)))
	gX = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	gZ = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	g0 = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	g1 = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	g2 = *(*int32)(unsafe.Add(a, uint32(ag)+24))
	aa = gW
	ap = gX
	ah = gY
	dL = g2
	dM = gZ
	dN = g0
	dO = g1
	goto w
f:
	nZ = m.G2
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	*(*int32)(unsafe.Add(a, uint32(n0))) = gQ
	n1 = m.G2
	n2 = m.G2
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	*(*int32)(unsafe.Add(a, uint32(n1))) = n3 + 4
	n4 = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(n4)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = gJ
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = gK
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = gL
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = gN
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = gO
	*(*int32)(unsafe.Add(a, uint32(ao)+20)) = gP
	*(*int32)(unsafe.Add(a, uint32(ao)+24)) = gM
	n5 = m.G2
	n6 = m.G2
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	*(*int32)(unsafe.Add(a, uint32(n5))) = n7 + 28
	m.StepsLeft = b
	return
x:
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 - 4
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	aq = g9
	goto y
z:
	hb = m.G0
	bX = hb - 272
	m.G0 = bX
	*(*int32)(unsafe.Add(a, uint32(bX)+268)) = ah
	hc = *(*int32)(unsafe.Add(a, uint32(aa+32)))
	hd = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	he = *(*int32)(unsafe.Add(a, uint32(aa+36)))
	ar = he
	as = bX
	at = hd
	au = hc
	goto A
B:
	hg = m.G1
	if hg == 2 {
		goto J
	}
	aO = 256
	ab = as
	av = au
	a9 = ap
	ba = ah
	I = at
	dQ = t
	dR = t
	L = ar
	bb = t
	bc = t
	bd = t
	be = t
K:
	hy = m.G1
	if hy == 2 {
		goto L
	}
	j = t
M:
	hF = m.G1
	if hF == 0 {
		goto N
	}
	c = dQ
	aP = dR
O:
	hH = m.G1
	dT = 0
	if base.B2i32(hH == dT)|base.B2i32(j == dT) != 0 {
		goto P
	}
	aQ = ba
Q:
	im = m.G1
	if im == 0 {
		goto R
	}
	b6 = aO
	b7 = a9
S:
	in = m.G1
	if in == 0 {
		goto T
	}
	b8 = b6
U:
	io = m.G1
	if base.B2i32(io == 0)|base.B2i32(j == 1) != 0 {
		goto V
	}
	b9 = b8
W:
	ir = m.G1
	if ir == 0 {
		goto X
	}
	ca = b9
	cb = ab
Y:
	is = m.G1
	if is == 0 {
		goto Z
	}
	d7 = ca
	e = bb
	f = bc
	g = bd
	k = be
aa:
	cc = d7
	W = cb
	J = av
	bh = b7
	bi = aQ
	ac = aP
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	it = m.G1
	if base.B2i32(it == 0)|base.B2i32(j == 2) != 0 {
		goto ac
	}
	cd = cc
ad:
	iw = m.G1
	if iw != 0 {
		goto ae
	}
	bj = base.B2i32(cd == 1)
af:
	ix = m.G1
	if ix == 0 {
		goto ag
	}
	bk = bj
	bl = bh
	bm = bi
ah:
	iz = m.G1
	if bl != 0 {
		goto ai
	}
	d8 = 1
aj:
	if d8 != 0 {
		goto ak
	}
	N = bk
	aR = bm
al:
	iF = m.G1
	if iF == 0 {
		goto am
	}
	es = bl
an:
	cp = N
	aj = W
	ay = J
	et = es
	aT = aR
	eu = ac
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iP = m.G1
	if iP == 0 {
		goto ap
	}
	bn = cp
	aU = et
	X = eu
aq:
	iR = m.G1
	if base.B2i32(iR == 0)|base.B2i32(j == 4) != 0 {
		goto ar
	}
	eE = bn
as:
	jv = m.G1
	if jv != 0 {
		goto at
	}
	br = c + 26
au:
	jw = m.G1
	if base.B2i32(jw == 0)|base.B2i32(j == 5) != 0 {
		goto av
	}
	ad = aU
aw:
	jz = m.G1
	if jz == 0 {
		goto ax
	}
	eX = br
	aB = aj
	aC = ay
	eY = ad
	aV = aT
	n = X
ay:
	jL = m.G1
	if jL == 0 {
		goto az
	}
	aD = eX
	bu = eY
aA:
	jM = m.G1
	if jM == 0 {
		goto aB
	}
	bv = aD
	aE = aB
	al = aC
	bw = bu
	bx = aV
aC:
	jP = m.G1
	if bv != 0 {
		goto aD
	}
	e3 = 1
aE:
	if e3 != 0 {
		goto aF
	}
	Y = bx
aG:
	jT = m.G1
	if jT == 0 {
		goto aH
	}
	fm = bv
	aX = aE
	by = al
	fn = bw
	cM = Y
aI:
	j2 = m.G1
	if j2 == 0 {
		goto aJ
	}
	bz = fm
	v = aX
	w = by
	fp = fn
	ae = cM
aK:
	j4 = m.G1
	if j4 == 0 {
		goto aL
	}
	aY = fp
aM:
	j6 = m.G1
	if base.B2i32(j6 == 0)|base.B2i32(j == 7) != 0 {
		goto aN
	}
	cN = bz
aO:
	j9 = m.G1
	if j9 == 0 {
		goto aP
	}
	bA = cN
	aZ = aY
aQ:
	kc = m.G1
	if base.B2i32(kc == 0)|base.B2i32(j == 8) != 0 {
		goto aR
	}
	cO = bA
aS:
	kf = m.G1
	if kf != 0 {
		goto aT
	}
	bB = base.B2i32(cO == 0)
aU:
	kg = m.G1
	if kg == 0 {
		goto aV
	}
	bC = bB
	a0 = aZ
aW:
	kj = m.G1
	if base.B2i32(kj == 0)|base.B2i32(j == 9) != 0 {
		goto aX
	}
	bD = bC
aY:
	km = m.G1
	if km == 0 {
		goto aZ
	}
	fr = bD
a0:
	fs = fr
	bE = a0
a1:
	ko = m.G1
	if ko == 0 {
		goto a2
	}
	bF = fs
a3:
	kq = m.G1
	if base.B2i32(kq == 0)|base.B2i32(j == 10) != 0 {
		goto a4
	}
	fC = bF
a5:
	k4 = m.G1
	if k4 == 0 {
		goto a6
	}
	cW = fC
	aH = w
a7:
	k5 = m.G1
	if base.B2i32(k5 == 0)|base.B2i32(j == 11) != 0 {
		goto a8
	}
	Z = bE
a9:
	k8 = m.G1
	if k8 == 0 {
		goto ba
	}
	bJ = aH
	c3 = Z
g:
	lj = m.G1
	if lj != 0 {
		goto bb
	}
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(lk)
	fV = v + 1
bc:
	c4 = bJ
	fW = c3
	fX = ae
	fY = fV
bd:
	ll = m.G1
	if ll != 0 {
		goto be
	}
	fZ = c4 + 1
bf:
	h = fY
	d = fZ
	p = fW
	q = fX
	r = n
a:
	lm = m.G1
	if lm == 0 {
		goto bg
	}
bh:
	f0 = h
bi:
	lo = m.G1
	if lo == 0 {
		goto bj
	}
bk:
	f1 = aa
	f2 = ap
	f3 = ah
	f4 = ar
	f5 = aq
	f6 = as
	f7 = at
	f8 = au
bl:
	lq = m.G1
	if lq == 0 {
		goto bm
	}
bn:
	c5 = f1
	c6 = f2
	c7 = f3
	c8 = f4
	f9 = f5
	c9 = f6
	da = f7
	db = f8
bo:
	lA = m.G1
	if lA == 1 {
		gJ = c5
		gK = c6
		gL = c7
		gM = c8
		gN = c9
		gO = da
		gP = db
		gQ = 0
		goto f
	}
	a1 = c5
	ga = c6
	gb = c7
	gc = c8
	gd = f9
	bK = c9
	ge = da
	gf = db
	goto C
J:
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj - 52
	hk = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(hk)))
	hl = *(*int32)(unsafe.Add(a, uint32(i)))
	hm = *(*int32)(unsafe.Add(a, uint32(i)+12))
	hn = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ho = *(*int32)(unsafe.Add(a, uint32(i)+20))
	hp = *(*int32)(unsafe.Add(a, uint32(i)+24))
	hq = *(*int32)(unsafe.Add(a, uint32(i)+28))
	hr = *(*int32)(unsafe.Add(a, uint32(i)+32))
	hs = *(*int32)(unsafe.Add(a, uint32(i)+36))
	ht = *(*int32)(unsafe.Add(a, uint32(i)+40))
	hu = *(*int32)(unsafe.Add(a, uint32(i)+44))
	hv = *(*int32)(unsafe.Add(a, uint32(i)+48))
	hw = *(*int32)(unsafe.Add(a, uint32(i)+8))
	hx = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aO = hx
	ab = hl
	av = hm
	a9 = ho
	ba = hp
	I = hw
	dQ = hq
	dR = hr
	L = hn
	bb = hs
	bc = ht
	bd = hu
	be = hv
	goto K
b:
	lr = m.G2
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = H
	lt = m.G2
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lt))) = lv + 4
	lw = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(lw)))
	*(*int32)(unsafe.Add(a, uint32(s))) = y
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = C
	*(*int32)(unsafe.Add(a, uint32(s)+36)) = D
	*(*int32)(unsafe.Add(a, uint32(s)+40)) = E
	*(*int32)(unsafe.Add(a, uint32(s)+44)) = F
	*(*int32)(unsafe.Add(a, uint32(s)+48)) = G
	lx = m.G2
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(lx))) = lz + 52
	c5 = aa
	c6 = ap
	c7 = ah
	c8 = ar
	f9 = aq
	c9 = as
	da = at
	db = au
	goto bo
L:
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB - 4
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	j = hE
	goto M
N:
	hG = m.G0
	dS = hG - 32
	m.G0 = dS
	c = dS
	aP = (L - av) << 2
	goto O
P:
	bY = 0
	hI = m.G1
	if hI == 2 {
		goto bp
	}
	ai = ab
	bf = aO
	bZ = a9
	b0 = ba
	dU = bY
	dV = bY
bq:
	hT = m.G1
	if hT == 2 {
		goto br
	}
	dW = bY
bs:
	h0 = m.G1
	if h0 == 0 {
		goto bt
	}
	bg = dU
	u = dV
bu:
	h2 = m.G1
	if h2 == 0 {
		goto bv
	}
	b2 = bf
	b3 = bg
bw:
	h4 = m.G1
	d1 = 0
	if base.B2i32(h4 == d1)|base.B2i32(dW == d1) != 0 {
		goto bx
	}
	b4 = b3
by:
	h7 = m.G1
	if h7 == 0 {
		goto bz
	}
bA:
	b5 = b4
h:
	ia = m.G1
	if ia == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	il = m.G1
	if il == 1 {
		x = aO
		y = ab
		z = av
		A = a9
		B = ba
		C = aP
		D = bb
		E = bc
		F = bd
		G = be
		H = 0
		goto b
	}
	aQ = d2
	goto Q
bp:
	hJ = m.G2
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hL - 24
	hM = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(hM)))
	hN = *(*int32)(unsafe.Add(a, uint32(aw)))
	hO = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	hP = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	hQ = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	hR = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	hS = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	ai = hN
	bf = hO
	bZ = hP
	b0 = hQ
	dU = hS
	dV = hR
	goto bq
bC:
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = 0
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig + 4
	ih = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = ai
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = b2
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = bZ
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = b0
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(ax)+20)) = b3
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik + 24
	d2 = 0
	goto i
br:
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW - 4
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	dW = hZ
	goto bs
bt:
	h1 = m.G0
	dX = h1 - 32
	m.G0 = dX
	bg = base.B2i32(ai == 0)
	u = dX
	goto bu
bv:
	if bg == 0 {
		goto bD
	}
	dZ = bg
bE:
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = ai
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = ai
	h3 = 520
	*(*uint16)(unsafe.Add(a, uint32(u)+12)) = uint16(h3)
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = 4155
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = d0
	if ai != 0 {
		goto bF
	}
	b1 = d0
bG:
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = b1
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = b1
	b2 = u + 4
	b3 = dZ
	goto bw
bD:
	dY = -1
	if bf <= 0 {
		b5 = dY
		goto h
	}
	dZ = dY
	goto bE
bF:
	b1 = bf - 1
	goto bG
bx:
	m.StepsLeft = b - 1
	h5 = Fn7443(m, b2, bZ, b0)
	a = m.M
	b = m.StepsLeft
	h6 = m.G1
	if h6 == 1 {
		goto bC
	}
	b4 = h5
	goto by
bz:
	if ai == 0 {
		b5 = b4
		goto h
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	h9 = 0
	*(*uint8)(unsafe.Add(a, uint32(h8))) = uint8(h9)
	goto bA
bB:
	m.G0 = u + 32
	d2 = b5
	goto i
R:
	d3 = aQ + aP + 4
	b6 = base.B2i32(uint32(aO) <= uint32(d3))
	b7 = d3
	goto S
T:
	if b6 != 0 {
		f1 = aa
		f2 = ap
		f3 = ah
		f4 = ar
		f5 = aq
		f6 = as
		f7 = at
		f8 = au
		goto bl
	}
	d4 = ab + aQ
	*(*int32)(unsafe.Add(a, uint32(d4))) = 3088442
	b8 = d4
	goto U
V:
	m.StepsLeft = b - 1
	ip = Fn7108(m, ab)
	a = m.M
	b = m.StepsLeft
	d5 = 1
	iq = m.G1
	if iq == d5 {
		x = b8
		y = ab
		z = av
		A = b7
		B = aQ
		C = aP
		D = bb
		E = bc
		F = bd
		G = be
		H = d5
		goto b
	}
	b9 = ip
	goto W
X:
	ca = base.B2i32(uint32(L) <= uint32(av))
	cb = b9 + ab
	goto Y
Z:
	if ca != 0 {
		f0 = cb
		goto bi
	}
	d6 = c + 26
	d7 = d6
	e = I + 12
	f = I + 48
	g = d6 - 1
	k = I + 8
	goto aa
ac:
	m.StepsLeft = b - 1
	iu = Fn7102(m, J, L, I)
	a = m.M
	b = m.StepsLeft
	iv = m.G1
	if iv == 1 {
		x = cc
		y = W
		z = J
		A = bh
		B = bi
		C = ac
		D = e
		E = f
		F = g
		G = k
		H = 2
		goto b
	}
	cd = iu
	goto ad
ae:
	bj = cd
	goto af
ag:
	if bj != 0 {
		eX = bj
		aB = W
		aC = J
		eY = bh
		aV = bi
		n = ac
		goto ay
	}
	ce = *(*int32)(unsafe.Add(a, uint32(k)))
	iy = *(*int32)(unsafe.Add(a, uint32(e)))
	bk = ce
	bl = base.B2i32(ce == iy)
	bm = ce
	goto ah
ai:
	d8 = iz
	goto aj
ak:
	iA = m.G1
	if base.B2i32(iA == 0)|base.B2i32(j == 3) != 0 {
		goto bH
	}
	d9 = bk
bI:
	iD = m.G1
	if iD != 0 {
		goto bJ
	}
	iE = *(*int32)(unsafe.Add(a, uint32(e)))
	ea = iE
bK:
	N = d9
	aR = ea
	goto al
bH:
	m.StepsLeft = b - 1
	iB = Fn7102(m, J, L, I)
	a = m.M
	b = m.StepsLeft
	iC = m.G1
	if iC == 1 {
		x = bk
		y = W
		z = J
		A = bl
		B = bm
		C = ac
		D = e
		E = f
		F = g
		G = k
		H = 3
		goto b
	}
	d9 = iB
	goto bI
bJ:
	ea = bm
	goto bK
am:
	if aR != 1 {
		goto bL
	}
	iG = base.B2i32(N <= 0)
	if N <= 0 {
		h = W
		d = J
		p = iG
		q = aR
		r = ac
		goto a
	}
	cf = N & 7
	if cf == 0 {
		goto bM
	}
	cg = W
	ch = J
	ec = cf
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	*(*uint8)(unsafe.Add(a, uint32(cg))) = uint8(ed)
	ci = 1
	ee = cg + ci
	ef = ch + ci
	cj = ec - ci
	if cj != 0 {
		cg = ee
		ch = ef
		ec = cj
		goto bN
	}
	ck = ee
	cl = ef
	cm = N & -8
	eg = cj
	cn = ed
bO:
	if uint32(N) < 8 {
		h = ck
		d = cl
		p = cm
		q = eg
		r = cn
		goto a
	}
	eh = cm + 8
	O = ck
	P = cl
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(iH)
	ei = 1
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(P+ei))))
	*(*uint8)(unsafe.Add(a, uint32(O+ei))) = uint8(iI)
	ej = 2
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(P+ej))))
	*(*uint8)(unsafe.Add(a, uint32(O+ej))) = uint8(iJ)
	ek = 3
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(P+ek))))
	*(*uint8)(unsafe.Add(a, uint32(O+ek))) = uint8(iK)
	el = 4
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(P+el))))
	*(*uint8)(unsafe.Add(a, uint32(O+el))) = uint8(iL)
	em = 5
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(P+em))))
	*(*uint8)(unsafe.Add(a, uint32(O+em))) = uint8(iM)
	en = 6
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(P+en))))
	*(*uint8)(unsafe.Add(a, uint32(O+en))) = uint8(iN)
	eo = 7
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(P+eo))))
	*(*uint8)(unsafe.Add(a, uint32(O+eo))) = uint8(ep)
	aS = 8
	eq = O + aS
	er = P + aS
	co = eh - aS
	iO = base.B2i32(aS < co)
	if aS < co {
		eh = co
		O = eq
		P = er
		goto bP
	}
	h = eq
	d = er
	p = iO
	q = ep
	r = cn
	goto a
bQ:
	es = eb
	goto an
bL:
	eb = base.B2i32(0 < N)
	if 0 < N {
		goto bQ
	}
	h = W
	d = J
	p = eb
	q = aR
	r = ac
	goto a
bM:
	ck = W
	cl = J
	cm = N
	eg = cf
	cn = ac
	goto bO
ap:
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = iQ
	bn = c + 26
	aU = c + 16
	X = cp
	goto aq
ar:
	cq = 0
	iS = m.G1
	if iS == 2 {
		goto bR
	}
	ak = bn
	bo = 5
	cr = 16782976
	bp = aU
	ev = cq
	ew = cq
bS:
	i3 = m.G1
	if i3 == 2 {
		goto bT
	}
	ex = cq
bU:
	ja = m.G1
	if ja == 0 {
		goto bV
	}
	bq = ev
	l = ew
bW:
	jc = m.G1
	if jc == 0 {
		goto bX
	}
	ct = bo
	cu = bq
bY:
	je = m.G1
	eC = 0
	if base.B2i32(je == eC)|base.B2i32(ex == eC) != 0 {
		goto bZ
	}
	cv = cu
b0:
	jh = m.G1
	if jh == 0 {
		goto b1
	}
b2:
	cw = cv
j:
	jk = m.G1
	if jk == 0 {
		goto b3
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ju = m.G1
	if ju == 1 {
		x = bn
		y = aj
		z = ay
		A = aU
		B = aT
		C = X
		D = e
		E = f
		F = g
		G = k
		H = 4
		goto b
	}
	eE = eD
	goto as
bR:
	iT = m.G2
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iV - 24
	iW = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(iW)))
	iX = *(*int32)(unsafe.Add(a, uint32(az)))
	iY = *(*int32)(unsafe.Add(a, uint32(az)+4))
	iZ = *(*int32)(unsafe.Add(a, uint32(az)+8))
	i0 = *(*int32)(unsafe.Add(a, uint32(az)+12))
	i1 = *(*int32)(unsafe.Add(a, uint32(az)+16))
	i2 = *(*int32)(unsafe.Add(a, uint32(az)+20))
	ak = iX
	bo = iY
	cr = iZ
	bp = i0
	ev = i2
	ew = i1
	goto bS
b4:
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = 0
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp + 4
	jq = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = ak
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = ct
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = cr
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = bp
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(aA)+20)) = cu
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt + 24
	eD = 0
	goto k
bT:
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 - 4
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	ex = i9
	goto bU
bV:
	jb = m.G0
	ey = jb - 32
	m.G0 = ey
	bq = base.B2i32(ak == 0)
	l = ey
	goto bW
bX:
	if bq == 0 {
		goto b5
	}
	eA = bq
b6:
	*(*int32)(unsafe.Add(a, uint32(l))) = bp
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ak
	jd = 520
	*(*uint16)(unsafe.Add(a, uint32(l)+12)) = uint16(jd)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 4155
	eB = 0
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = eB
	if ak != 0 {
		goto b7
	}
	cs = eB
b8:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = cs
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = cs
	ct = l + 4
	cu = eA
	goto bY
b5:
	ez = -1
	if bo <= 0 {
		cw = ez
		goto j
	}
	eA = ez
	goto b6
b7:
	cs = bo - 1
	goto b8
bZ:
	m.StepsLeft = b - 1
	jf = Fn7443(m, ct, cr, bp)
	a = m.M
	b = m.StepsLeft
	jg = m.G1
	if jg == 1 {
		goto b4
	}
	cv = jf
	goto b0
b1:
	if ak == 0 {
		cw = cv
		goto j
	}
	ji = *(*int32)(unsafe.Add(a, uint32(l)+4))
	jj = 0
	*(*uint8)(unsafe.Add(a, uint32(ji))) = uint8(jj)
	goto b2
b3:
	m.G0 = l + 32
	eD = cw
	goto k
at:
	br = eE
	goto au
av:
	m.StepsLeft = b - 1
	jx = Fn7108(m, br)
	a = m.M
	b = m.StepsLeft
	jy = m.G1
	if jy == 1 {
		x = br
		y = aj
		z = ay
		A = aU
		B = aT
		C = X
		D = e
		E = f
		F = g
		G = k
		H = 5
		goto b
	}
	ad = jx
	goto aw
ax:
	if ad <= 0 {
		bs = aj
		bt = aT
		goto l
	}
	eF = ad & 7
	if eF == 0 {
		goto b9
	}
	cx = c + 26
	cy = aj
	eG = eF
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(cx))))
	*(*uint8)(unsafe.Add(a, uint32(cy))) = uint8(jA)
	cz = 1
	eH = cy + cz
	eI = cx + cz
	eJ = eG - cz
	if eJ != 0 {
		cx = eI
		cy = eH
		eG = eJ
		goto ca
	}
	eK = eI
	cA = eH
cb:
	jB = base.B2i32(uint32(ad) < 8)
	if uint32(ad) < 8 {
		bs = cA
		bt = jB
		goto l
	}
	Q = eK
	R = cA
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(jC)
	eL = 1
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(Q+eL))))
	*(*uint8)(unsafe.Add(a, uint32(R+eL))) = uint8(jD)
	eM = 2
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(Q+eM))))
	*(*uint8)(unsafe.Add(a, uint32(R+eM))) = uint8(jE)
	eN = 3
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(Q+eN))))
	*(*uint8)(unsafe.Add(a, uint32(R+eN))) = uint8(jF)
	eO = 4
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(Q+eO))))
	*(*uint8)(unsafe.Add(a, uint32(R+eO))) = uint8(jG)
	eP = 5
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(Q+eP))))
	*(*uint8)(unsafe.Add(a, uint32(R+eP))) = uint8(jH)
	eQ = 6
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(Q+eQ))))
	*(*uint8)(unsafe.Add(a, uint32(R+eQ))) = uint8(jI)
	eR = 7
	cB = Q + eR
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(cB))))
	*(*uint8)(unsafe.Add(a, uint32(R+eR))) = uint8(jJ)
	eS = 8
	eT = R + eS
	jK = base.B2i32(ad+g != cB)
	if ad+g != cB {
		Q = Q + eS
		R = eT
		goto cc
	}
	bs = eT
	bt = jK
l:
	eU = 1
	eV = ay + eU
	eW = base.B2i32(uint32(X) < 2)
	if uint32(X) < 2 {
		h = bs
		d = eV
		p = eW
		q = bt
		r = X
		goto a
	}
	cp = X - eU
	aj = bs
	ay = eV
	et = eW
	aT = bt
	eu = X
	goto ao
b9:
	eK = c + 26
	cA = aj
	goto cb
az:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	aD = eZ
	bu = base.B2i32(eZ == 47)
	goto aA
aB:
	if bu != 0 {
		fm = aD
		aX = aB
		by = aC
		fn = bu
		cM = aV
		goto aI
	}
	cC = base.B2i32(aD != 92)
	if aD != 92 {
		bz = aD
		v = aB
		w = aC
		fp = cC
		ae = aV
		goto aK
	}
	jN = 92
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(jN)
	e0 = 1
	e1 = aB + e0
	cD = aC + e0
	if uint32(L) <= uint32(cD) {
		h = e1
		d = cD
		p = cC
		q = aV
		r = n
		goto a
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(k)))
	jO = *(*int32)(unsafe.Add(a, uint32(e)))
	bv = base.B2i32(e2 == jO)
	aE = e1
	al = cD
	bw = cC
	bx = e2
	goto aC
aD:
	e3 = jP
	goto aE
aF:
	jQ = m.G1
	if base.B2i32(jQ == 0)|base.B2i32(j == 6) != 0 {
		goto cd
	}
	e4 = bx
ce:
	Y = e4
	goto aG
cd:
	m.StepsLeft = b - 1
	jR = Fn7102(m, al, L, I)
	a = m.M
	b = m.StepsLeft
	jS = m.G1
	if jS == 1 {
		x = bv
		y = aE
		z = al
		A = bw
		B = bx
		C = n
		D = e
		E = f
		F = g
		G = k
		H = 6
		goto b
	}
	e4 = jR
	goto ce
aH:
	if Y <= 0 {
		h = aE
		d = al
		p = bw
		q = Y
		r = n
		goto a
	}
	e5 = Y & 7
	if e5 == 0 {
		goto cf
	}
	e6 = e5
	cE = aE
	cF = al
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(cF))))
	*(*uint8)(unsafe.Add(a, uint32(cE))) = uint8(e7)
	cG = 1
	e8 = cE + cG
	e9 = cF + cG
	fa = e6 - cG
	if fa != 0 {
		e6 = fa
		cE = e8
		cF = e9
		goto cg
	}
	cH = e8
	cI = e9
	cJ = Y & -8
	cK = e7
ch:
	if uint32(Y) < 8 {
		h = cH
		d = cI
		p = cJ
		q = Y
		r = cK
		goto a
	}
	fb = cJ + 8
	S = cH
	T = cI
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(jU)
	fc = 1
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(T+fc))))
	*(*uint8)(unsafe.Add(a, uint32(S+fc))) = uint8(jV)
	fd = 2
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(T+fd))))
	*(*uint8)(unsafe.Add(a, uint32(S+fd))) = uint8(jW)
	fe = 3
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(T+fe))))
	*(*uint8)(unsafe.Add(a, uint32(S+fe))) = uint8(jX)
	ff = 4
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(T+ff))))
	*(*uint8)(unsafe.Add(a, uint32(S+ff))) = uint8(jY)
	fg = 5
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(T+fg))))
	*(*uint8)(unsafe.Add(a, uint32(S+fg))) = uint8(jZ)
	fh = 6
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(T+fh))))
	*(*uint8)(unsafe.Add(a, uint32(S+fh))) = uint8(j0)
	fi = 7
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(T+fi))))
	*(*uint8)(unsafe.Add(a, uint32(S+fi))) = uint8(fj)
	aW = 8
	fk = S + aW
	fl = T + aW
	cL = fb - aW
	j1 = base.B2i32(aW < cL)
	if aW < cL {
		fb = cL
		S = fk
		T = fl
		goto ci
	}
	h = fk
	d = fl
	p = j1
	q = fj
	r = cK
	goto a
cf:
	cH = aE
	cI = al
	cJ = Y
	cK = n
	goto ch
aJ:
	j3 = 92
	*(*uint8)(unsafe.Add(a, uint32(aX))) = uint8(j3)
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	*(*uint8)(unsafe.Add(a, uint32(aX+1))) = uint8(fo)
	c4 = by
	fW = fo
	fX = cM
	fY = aX + 2
	goto bd
aL:
	j5 = *(*int32)(unsafe.Add(a, uint32(f)))
	aY = j5
	goto aM
aN:
	fq = 7
	m.StepsLeft = b - 1
	j7 = m.T0[aY].(func(*base.Module, int32, int32, int32) int32)(m, bz, fq, I)
	a = m.M
	b = m.StepsLeft
	j8 = m.G1
	if j8 == 1 {
		x = bz
		y = v
		z = w
		A = aY
		B = ae
		C = n
		D = e
		E = f
		F = g
		G = k
		H = fq
		goto b
	}
	cN = j7
	goto aO
aP:
	if cN != 0 {
		bJ = w
		c3 = aY
		goto g
	}
	ka = *(*int32)(unsafe.Add(a, uint32(f)))
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	bA = kb
	aZ = ka
	goto aQ
aR:
	m.StepsLeft = b - 1
	kd = m.T0[aZ].(func(*base.Module, int32, int32, int32) int32)(m, bA, 9, I)
	a = m.M
	b = m.StepsLeft
	ke = m.G1
	if ke == 1 {
		x = bA
		y = v
		z = w
		A = aZ
		B = ae
		C = n
		D = e
		E = f
		F = g
		G = k
		H = 8
		goto b
	}
	cO = kd
	goto aS
aT:
	bB = cO
	goto aU
aV:
	if bB != 0 {
		fs = bB
		bE = aZ
		goto a1
	}
	kh = *(*int32)(unsafe.Add(a, uint32(f)))
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	bC = ki
	a0 = kh
	goto aW
aX:
	m.StepsLeft = b - 1
	kk = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, bC, 3, I)
	a = m.M
	b = m.StepsLeft
	kl = m.G1
	if kl == 1 {
		x = bC
		y = v
		z = w
		A = a0
		B = ae
		C = n
		D = e
		E = f
		F = g
		G = k
		H = 9
		goto b
	}
	bD = kk
	goto aY
aZ:
	kn = base.B2i32(bD == 0)
	if bD == 0 {
		bJ = w
		c3 = a0
		goto g
	}
	fr = kn
	goto a0
a2:
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	*(*int32)(unsafe.Add(a, uint32(c))) = kp
	bF = c + 26
	goto a3
a4:
	cP = 0
	kr = m.G1
	if kr == 2 {
		goto cj
	}
	am = bF
	bG = 5
	cQ = 16782976
	bH = c
	ft = cP
	fu = cP
ck:
	kC = m.G1
	if kC == 2 {
		goto cl
	}
	fv = cP
cm:
	kJ = m.G1
	if kJ == 0 {
		goto cn
	}
	bI = ft
	o = fu
co:
	kL = m.G1
	if kL == 0 {
		goto cp
	}
	cS = bG
	cT = bI
cq:
	kN = m.G1
	fA = 0
	if base.B2i32(kN == fA)|base.B2i32(fv == fA) != 0 {
		goto cr
	}
	cU = cT
cs:
	kQ = m.G1
	if kQ == 0 {
		goto ct
	}
cu:
	cV = cU
m:
	kT = m.G1
	if kT == 0 {
		goto cv
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	k3 = m.G1
	if k3 == 1 {
		x = bF
		y = v
		z = w
		A = bE
		B = ae
		C = n
		D = e
		E = f
		F = g
		G = k
		H = 10
		goto b
	}
	fC = fB
	goto a5
cj:
	ks = m.G2
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = ku - 24
	kv = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(kv)))
	kw = *(*int32)(unsafe.Add(a, uint32(aF)))
	kx = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	ky = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	kz = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	kA = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	kB = *(*int32)(unsafe.Add(a, uint32(aF)+20))
	am = kw
	bG = kx
	cQ = ky
	bH = kz
	ft = kB
	fu = kA
	goto ck
cw:
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(kV))) = 0
	kW = m.G2
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = kY + 4
	kZ = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(kZ)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = am
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = cS
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = cQ
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = bH
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(aG)+20)) = cT
	k0 = m.G2
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = k2 + 24
	fB = 0
	goto n
cl:
	kD = m.G2
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = kF - 4
	kG = m.G2
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	fv = kI
	goto cm
cn:
	kK = m.G0
	fw = kK - 32
	m.G0 = fw
	bI = base.B2i32(am == 0)
	o = fw
	goto co
cp:
	if bI == 0 {
		goto cx
	}
	fy = bI
cy:
	*(*int32)(unsafe.Add(a, uint32(o))) = bH
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = am
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = am
	kM = 520
	*(*uint16)(unsafe.Add(a, uint32(o)+12)) = uint16(kM)
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 4155
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = fz
	if am != 0 {
		goto cz
	}
	cR = fz
cA:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = cR
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = cR
	cS = o + 4
	cT = fy
	goto cq
cx:
	fx = -1
	if bG <= 0 {
		cV = fx
		goto m
	}
	fy = fx
	goto cy
cz:
	cR = bG - 1
	goto cA
cr:
	m.StepsLeft = b - 1
	kO = Fn7443(m, cS, cQ, bH)
	a = m.M
	b = m.StepsLeft
	kP = m.G1
	if kP == 1 {
		goto cw
	}
	cU = kO
	goto cs
ct:
	if am == 0 {
		cV = cU
		goto m
	}
	kR = *(*int32)(unsafe.Add(a, uint32(o)+4))
	kS = 0
	*(*uint8)(unsafe.Add(a, uint32(kR))) = uint8(kS)
	goto cu
cv:
	m.G0 = o + 32
	fB = cV
	goto n
a6:
	cW = c + 26
	aH = w + 1
	goto a7
a8:
	m.StepsLeft = b - 1
	k6 = Fn7108(m, cW)
	a = m.M
	b = m.StepsLeft
	k7 = m.G1
	if k7 == 1 {
		x = cW
		y = v
		z = aH
		A = bE
		B = ae
		C = n
		D = e
		E = f
		F = g
		G = k
		H = 11
		goto b
	}
	Z = k6
	goto a9
ba:
	if Z <= 0 {
		h = v
		d = aH
		p = Z
		q = ae
		r = n
		goto a
	}
	fD = Z & 7
	if fD == 0 {
		goto cB
	}
	cX = c + 26
	cY = v
	fE = fD
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(cX))))
	*(*uint8)(unsafe.Add(a, uint32(cY))) = uint8(fF)
	cZ = 1
	fG = cY + cZ
	fH = cX + cZ
	fI = fE - cZ
	if fI != 0 {
		cX = fH
		cY = fG
		fE = fI
		goto cC
	}
	fJ = fH
	c0 = fG
	fK = fF
cD:
	k9 = base.B2i32(uint32(Z) < 8)
	if uint32(Z) < 8 {
		h = c0
		d = aH
		p = Z
		q = k9
		r = fK
		goto a
	}
	c1 = Z + g
	U = fJ
	V = c0
cE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	la = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(la)
	fL = 1
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(U+fL))))
	*(*uint8)(unsafe.Add(a, uint32(V+fL))) = uint8(lb)
	fM = 2
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(U+fM))))
	*(*uint8)(unsafe.Add(a, uint32(V+fM))) = uint8(lc)
	fN = 3
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(U+fN))))
	*(*uint8)(unsafe.Add(a, uint32(V+fN))) = uint8(ld)
	fO = 4
	le = int32(*(*uint8)(unsafe.Add(a, uint32(U+fO))))
	*(*uint8)(unsafe.Add(a, uint32(V+fO))) = uint8(le)
	fP = 5
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(U+fP))))
	*(*uint8)(unsafe.Add(a, uint32(V+fP))) = uint8(lf)
	fQ = 6
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(U+fQ))))
	*(*uint8)(unsafe.Add(a, uint32(V+fQ))) = uint8(lg)
	fR = 7
	fS = V + fR
	c2 = U + fR
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	*(*uint8)(unsafe.Add(a, uint32(fS))) = uint8(lh)
	fT = 8
	fU = V + fT
	li = base.B2i32(c1 != c2)
	if c1 != c2 {
		U = U + fT
		V = fU
		goto cE
	}
	h = fU
	d = aH
	p = c1
	q = li
	r = fS
	goto a
cB:
	fJ = c + 26
	c0 = v
	fK = n
	goto cD
bb:
	fV = v
	goto bc
be:
	fZ = c4
	goto bf
bg:
	ln = base.B2i32(uint32(d) < uint32(L))
	if uint32(d) < uint32(L) {
		cc = ln
		W = h
		J = d
		bh = p
		bi = q
		ac = r
		goto ab
	}
	goto bh
bj:
	lp = 47
	*(*uint16)(unsafe.Add(a, uint32(f0))) = uint16(lp)
	goto bk
bm:
	m.G0 = c + 32
	goto bn
D:
	lC = *(*int32)(unsafe.Add(a, uint32(a1+128)))
	lD = *(*int32)(unsafe.Add(a, uint32(a1+120)))
	lE = *(*int32)(unsafe.Add(a, uint32(a1+124)))
	dc = lE
	dd = lC
	de = lD
	goto E
F:
	df = 0
	lG = m.G1
	if lG == 2 {
		goto cF
	}
	aJ = de
	gg = df
	aK = dd
	an = bK
	a2 = dc
	bL = df
cG:
	lR = m.G1
	if lR == 2 {
		goto cH
	}
	bM = df
cI:
	lY = m.G1
	if lY == 0 {
		goto cJ
	}
	K = gg
cK:
	l3 = m.G1
	if aK != 0 {
		goto cL
	}
	gh = 1
cM:
	if gh != 0 {
		goto cN
	}
	gB = aK
cO:
	nB = m.G1
	if nB == 0 {
		goto cP
	}
	dA = aJ
	dB = gB
	dC = an
	dD = a2
	dE = bL
cQ:
	nG = m.G1
	if base.B2i32(nG == 0)|base.B2i32(bM == 2) != 0 {
		goto cR
	}
cS:
	nJ = m.G1
	if nJ == 0 {
		goto cT
	}
c:
	nN = m.G1
	if nN == 0 {
		goto cU
	}
o:
	gI = 1
	nX = m.G1
	if nX == gI {
		gJ = dc
		gK = dd
		gL = de
		gM = gc
		gN = bK
		gO = ge
		gP = gf
		gQ = gI
		goto f
	}
	goto G
cF:
	lH = m.G2
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lH))) = lJ - 24
	lK = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(lK)))
	lL = *(*int32)(unsafe.Add(a, uint32(aI)))
	lM = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	lN = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	lO = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	lP = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	lQ = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	aJ = lM
	gg = lP
	aK = lL
	an = lO
	a2 = lN
	bL = lQ
	goto cG
d:
	nO = m.G2
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	*(*int32)(unsafe.Add(a, uint32(nP))) = dK
	nQ = m.G2
	nR = m.G2
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	*(*int32)(unsafe.Add(a, uint32(nQ))) = nS + 4
	nT = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(nT)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = dG
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = dF
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = dI
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = dH
	*(*int32)(unsafe.Add(a, uint32(aN)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(aN)+20)) = dJ
	nU = m.G2
	nV = m.G2
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	*(*int32)(unsafe.Add(a, uint32(nU))) = nW + 24
	goto o
cH:
	lS = m.G2
	lT = m.G2
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	*(*int32)(unsafe.Add(a, uint32(lS))) = lU - 4
	lV = m.G2
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	bM = lX
	goto cI
cJ:
	lZ = m.G0
	bN = lZ - 32
	m.G0 = bN
	*(*int32)(unsafe.Add(a, uint32(bN)+24)) = an
	*(*int32)(unsafe.Add(a, uint32(bN)+20)) = aK
	K = bN
	goto cK
cL:
	gh = l3
	goto cM
cN:
	l4 = m.G1
	if l4 == 0 {
		goto cV
	}
cW:
	l5 = m.G1
	gi = 0
	if base.B2i32(l5 == gi)|base.B2i32(bM == gi) != 0 {
		goto cX
	}
cY:
	mR = m.G1
	if mR == 0 {
		goto c
	}
cZ:
	mS = m.G1
	if mS == 0 {
		goto c0
	}
	bT = aK
c1:
	mT = m.G1
	if base.B2i32(mT == 0)|base.B2i32(bM == 1) != 0 {
		goto c2
	}
c3:
	nA = m.G1
	if nA == 0 {
		goto c
	}
	gB = bT
	goto cO
cV:
	if aJ != 0 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = an
	goto cW
cX:
	bO = 0
	l6 = m.G1
	if l6 == 2 {
		goto c4
	}
	a4 = 16819710
	aL = K
	gj = bO
	gk = bO
	dg = bO
c5:
	mg = m.G1
	if mg == 2 {
		goto c6
	}
	bP = bO
c7:
	mn = m.G1
	if mn == 0 {
		goto c8
	}
	dh = gj
	af = gk
c9:
	mr = m.G1
	if mr == 0 {
		goto da
	}
	bQ = dh
db:
	ms = m.G1
	gm = 0
	if base.B2i32(ms == gm)|base.B2i32(bP == gm) != 0 {
		goto dc
	}
	bR = bQ
dd:
	mv = m.G1
	if mv == 0 {
		goto de
	}
	bS = dg
df:
	mx = m.G1
	if base.B2i32(mx == 0)|base.B2i32(bP == 1) != 0 {
		goto dg
	}
	di = aL
dh:
	mA = m.G1
	if mA == 0 {
		goto di
	}
	dj = a4
	dk = di
	dl = bR
dj:
	mD = m.G1
	if base.B2i32(mD == 0)|base.B2i32(bP == 2) != 0 {
		goto dk
	}
p:
	mG = m.G1
	if mG == 0 {
		goto dl
	}
q:
	mQ = m.G1
	if mQ == 1 {
		dF = aJ
		dG = aK
		dH = an
		dI = a2
		dJ = bL
		dK = 0
		goto d
	}
	goto cY
c4:
	l7 = m.G2
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = l9 - 20
	ma = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(ma)))
	mb = *(*int32)(unsafe.Add(a, uint32(a3)))
	mc = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	md = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	me = *(*int32)(unsafe.Add(a, uint32(a3)+16))
	mf = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	a4 = mb
	aL = mf
	gj = mc
	gk = md
	dg = me
	goto c5
e:
	mH = m.G2
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	*(*int32)(unsafe.Add(a, uint32(mI))) = dq
	mJ = m.G2
	mK = m.G2
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	*(*int32)(unsafe.Add(a, uint32(mJ))) = mL + 4
	mM = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(mM)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = dm
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = dn
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = do
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(a5)+16)) = dp
	mN = m.G2
	mO = m.G2
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	*(*int32)(unsafe.Add(a, uint32(mN))) = mP + 20
	goto q
c6:
	mh = m.G2
	mi = m.G2
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	*(*int32)(unsafe.Add(a, uint32(mh))) = mj - 4
	mk = m.G2
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	bP = mm
	goto c7
c8:
	mo = m.G0
	gl = mo - 16
	m.G0 = gl
	m.StepsLeft = b - 1
	mp = Fn8728(m)
	a = m.M
	b = m.StepsLeft
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	dh = base.B2i32(mq == 2)
	af = gl
	goto c9
da:
	if dh != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = aL
	bQ = af + 8
	goto db
dc:
	m.StepsLeft = b - 1
	mt = Fn8830(m, bQ)
	a = m.M
	b = m.StepsLeft
	mu = m.G1
	if mu == 1 {
		dm = a4
		dn = aL
		do = bQ
		dp = dg
		dq = 0
		goto e
	}
	bR = mt
	goto dd
de:
	mw = *(*int32)(unsafe.Add(a, uint32(af)+8))
	bS = mw
	goto df
dg:
	m.StepsLeft = b - 1
	my = Fn4000(m, 0, bR, bS, a4, aL)
	a = m.M
	b = m.StepsLeft
	gn = 1
	mz = m.G1
	if mz == gn {
		dm = a4
		dn = aL
		do = bR
		dp = bS
		dq = gn
		goto e
	}
	di = my
	goto dh
di:
	mB = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = di
	mC = *(*int32)(unsafe.Add(a, _consts[68]))
	dj = mB
	dk = mC
	dl = af + 12
	goto dj
dk:
	gp = 1
	m.StepsLeft = b - 1
	mE = Fn8712(m, dj, dk, gp, dl)
	a = m.M
	b = m.StepsLeft
	mF = m.G1
	if mF == gp {
		dm = dj
		dn = dk
		do = dl
		dp = bS
		dq = 2
		goto e
	}
	goto p
dl:
	m.G0 = af + 16
	goto q
c0:
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = an
	bT = K + 16
	goto c1
c2:
	dr = 0
	mU = m.G1
	if mU == 2 {
		goto dm
	}
	bU = aJ
	bV = a2
	bW = 16819710
	a7 = bT
	gq = dr
dn:
	m4 = m.G1
	if m4 == 2 {
		goto do
	}
	ds = dr
dp:
	nb = m.G1
	if nb == 0 {
		goto dq
	}
	aM = gq
	gs = dr
dr:
	nf = m.G1
	if nf == 0 {
		goto ds
	}
dt:
	ng = m.G1
	gt = 0
	if base.B2i32(ng == gt)|base.B2i32(ds == gt) != 0 {
		goto du
	}
	dt = a7
dv:
	nj = m.G1
	if nj == 0 {
		goto dw
	}
	du = bU
	dv = bV
	dw = bW
dx:
	nm = m.G1
	if base.B2i32(nm == 0)|base.B2i32(ds == 1) != 0 {
		goto dy
	}
r:
	np = m.G1
	if np == 0 {
		goto dz
	}
s:
	gA = 1
	nz = m.G1
	if nz == gA {
		dF = aJ
		dG = bT
		dH = an
		dI = a2
		dJ = bL
		dK = gA
		goto d
	}
	goto c3
dm:
	mV = m.G2
	mW = m.G2
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	*(*int32)(unsafe.Add(a, uint32(mV))) = mX - 20
	mY = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(mY)))
	mZ = *(*int32)(unsafe.Add(a, uint32(a6)))
	m0 = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	m1 = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	m2 = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	m3 = *(*int32)(unsafe.Add(a, uint32(a6)+16))
	bU = mZ
	bV = m0
	bW = m1
	a7 = m2
	gq = m3
	goto dn
t:
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(nr))) = gz
	ns = m.G2
	nt = m.G2
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	*(*int32)(unsafe.Add(a, uint32(ns))) = nu + 4
	nv = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(nv)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = gv
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = gw
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = gx
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = gy
	*(*int32)(unsafe.Add(a, uint32(a8)+16)) = aM
	nw = m.G2
	nx = m.G2
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	*(*int32)(unsafe.Add(a, uint32(nw))) = ny + 20
	goto s
do:
	m5 = m.G2
	m6 = m.G2
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	*(*int32)(unsafe.Add(a, uint32(m5))) = m7 - 4
	m8 = m.G2
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	ds = na
	goto dp
dq:
	nc = m.G0
	gr = nc - 16
	m.G0 = gr
	m.StepsLeft = b - 1
	nd = Fn8728(m)
	a = m.M
	b = m.StepsLeft
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	aM = gr
	gs = base.B2i32(ne == 2)
	goto dr
ds:
	if gs != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = a7
	goto dt
du:
	gu = 0
	m.StepsLeft = b - 1
	nh = Fn4000(m, gu, bU, bV, bW, a7)
	a = m.M
	b = m.StepsLeft
	ni = m.G1
	if ni == 1 {
		gv = bU
		gw = bV
		gx = bW
		gy = a7
		gz = gu
		goto t
	}
	dt = nh
	goto dv
dw:
	nk = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = dt
	nl = *(*int32)(unsafe.Add(a, _consts[68]))
	du = nl
	dv = aM + 12
	dw = nk
	goto dx
dy:
	dx = 1
	m.StepsLeft = b - 1
	nn = Fn8712(m, dw, du, dx, dv)
	a = m.M
	b = m.StepsLeft
	no = m.G1
	if no == dx {
		gv = du
		gw = dv
		gx = dw
		gy = dt
		gz = dx
		goto t
	}
	goto r
dz:
	m.G0 = aM + 16
	goto s
cP:
	nC = m.G0
	gC = *(*int32)(unsafe.Add(a, _consts[57]))
	if gC != 0 {
		dy = gC
		goto u
	}
	gD = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(nC-16)+12)) = gD
	gE = 0
	gF = *(*int32)(unsafe.Add(a, uint32(gD+28)))
	if gF == gE {
		dy = gE
		goto u
	}
	nD = *(*int32)(unsafe.Add(a, uint32(gF+12)))
	dy = nD
u:
	nE = *(*int32)(unsafe.Add(a, uint32(dy+312)))
	if nE == 2 {
		goto c
	}
	dz = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(K)+28)) = dz
	gG = dz + 76
	nF = *(*int32)(unsafe.Add(a, uint32(gG)))
	dA = nF
	dB = dz
	dC = gG
	dD = K + 20
	dE = K + 28
	goto cQ
cR:
	m.StepsLeft = b - 1
	nH = Fn4148(m, 3921, dD, dE)
	a = m.M
	b = m.StepsLeft
	nI = m.G1
	if nI == 1 {
		dF = dA
		dG = dB
		dH = dC
		dI = dD
		dJ = dE
		dK = 2
		goto d
	}
	goto cS
cT:
	nK = *(*int32)(unsafe.Add(a, uint32(K)+28))
	if nK == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = dA
	gH = dB + 84
	nL = int32(*(*uint8)(unsafe.Add(a, uint32(gH))))
	nM = nL & 251
	*(*uint8)(unsafe.Add(a, uint32(gH))) = uint8(nM)
	goto c
cU:
	m.G0 = K + 32
	goto o
H:
	m.G0 = bK + 272
	goto I
}
func Fn7176(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, dk, dl, dm, dn, do, e, dp, dq, dr, ds, dt, du, dv, dw, dx int32
	var dy, dz, dA, dB, dC, dD, dE, dF, dG, aA, ap, d, i, aq, g, L int32
	var b2, b3, b4, b5, b6, T, b7, aa, U, V, W, dH, dI, dJ, dK, dL int32
	var dM, dN, k, dO, b8, b9, ar, bt, ca, h, l, I, dP, cb, cc, cd int32
	var dQ, ce, bu, aB, aC, c, dR, dS, dT, aD, dU, cf, dV, dW, cg, dX int32
	var dY, ch, as, J, dZ, d0, aE, d1, ci, d2, d3, cj, d4, ck, bv, d5 int32
	var d6, X, aF, d7, d8, d9, bw, ea, aG, eb, ec, cl, cm, ed, bx, by int32
	var bz, bA, bB, N, o, ee, Y, O, P, Q, aH, cn, co, R, bC, ef int32
	var eg, p, aI, eh, ei, ej, aJ, ek, el, em, cp, en, eo, cq, q, at int32
	var ep, eq, aK, er, cr, es, et, eu, cs, bD, ev, bE, ct, cu, bF, cv int32
	var ab, aL, ew, cw, ex, aM, ey, ez, eA, aN, eB, eC, cx, bG, eD, cy int32
	var cz, ac, j, aO, au, aP, bH, aQ, aR, aS, eE, cA, cB, aT, bI, ad int32
	var eF, cC, cD, ae, cE, ah, ai, aj, cF, bJ, af, S, bK, eG, eH, bL int32
	var eI, eJ, eK, aU, eL, eM, eN, cG, eO, eP, cH, ag, av, eQ, eR, aV int32
	var eS, cI, eT, eU, eV, cJ, aw, eW, eX, aW, eY, eZ, e0, bM, e1, cK int32
	var e2, bN, cL, aX, cM, cN, ak, cO, cP, e3, cQ, cR, cS, cT, cU, cV int32
	var cW, cX, cY, cZ, c0, e4, aY, aZ, a0, ax, a1, a2, a3, a4, bO, a5 int32
	var a6, a7, e5, e6, a8, e7, e8, e9, a9, c1, fa, ba, bb, bc, bd, be int32
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, fb, c2, bP, r, c3, c4, c5 int32
	var c6, bo, c7, bQ, bR, bS, bT, bU, al, fc, c8, c9, bp, bq, ay, K int32
	var da, bV, bW, fd, fe, br, ff, fg, fh, bs, fi, fj, fk, db, fl, fm int32
	var dc, bX, am, az, fn, fo, fp, dd, de, fq, fr, fs, df, bY, ft, Z int32
	var fu, dg, dh, fv, bZ, b0, di, fw, dj, an, ao, fx, fy, b1, fz, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, fA int32
	var fB, fC, fD, fE, fF, f, fG, fH, fI int32
	n = 0
	dk = m.G1
	if dk == 2 {
		goto i
	}
	aA = l0
	ap = l1
	d = l2
	i = l3
	aq = l4
	g = l5
	L = l6
	b2 = n
	b3 = n
	b4 = n
	b5 = n
	b6 = n
	T = n
	b7 = n
	aa = n
	U = n
	V = n
	W = n
j:
	dH = m.G1
	if dH == 2 {
		goto k
	}
	k = n
l:
	dO = m.G1
	if dO == 0 {
		goto m
	}
	bt = aA
	ca = b2
	h = b5
	l = b6
	I = b7
n:
	dP = m.G1
	if dP == 0 {
		goto o
	}
	bu = bt
	aB = ca
	aC = b3
	c = b4
p:
	dR = m.G1
	if dR == 0 {
		goto q
	}
	aD = bu
r:
	dU = m.G1
	cf = 0
	if base.B2i32(dU == cf)|base.B2i32(k == cf) != 0 {
		goto s
	}
	cg = aB
t:
	dX = m.G1
	if dX == 0 {
		goto u
	}
	ch = aD
v:
	as = ch
	J = cg
w:
	dZ = m.G1
	if dZ == 0 {
		goto x
	}
	aE = aC
y:
	d1 = m.G1
	if aE != 0 {
		goto z
	}
	ci = 1
A:
	if ci != 0 {
		goto B
	}
	bv = as
C:
	d5 = m.G1
	if d5 == 0 {
		goto D
	}
	X = bv
	aF = aE
E:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(k == 2) != 0 {
		goto F
	}
	bw = aF
G:
	ea = m.G1
	if ea != 0 {
		goto H
	}
	aG = base.B2i32(bw == 0)
I:
	eb = m.G1
	if eb == 0 {
		goto J
	}
	bA = L
	bB = aG
	N = l
	o = aa
K:
	ee = m.G1
	if ee == 0 {
		goto L
	}
	Y = I
	O = U
	P = V
	Q = W
M:
	aH = X
	cn = bA
	co = J
	R = bB
	bC = T
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = m.G1
	if ef == 0 {
		goto O
	}
	p = cn
	aI = co
P:
	eh = m.G1
	if eh == 0 {
		goto Q
	}
	aJ = aH
R:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(k == 3) != 0 {
		goto S
	}
	cp = aI
T:
	en = m.G1
	if en != 0 {
		goto U
	}
	eo = *(*int32)(unsafe.Add(a, uint32(Y)))
	cq = eo
V:
	q = cp
	at = cq
W:
	ep = m.G1
	if ep == 0 {
		goto X
	}
	aK = bC
Y:
	er = m.G1
	if aK != 0 {
		goto Z
	}
	cr = 1
aa:
	if cr != 0 {
		goto ab
	}
	bD = at
ac:
	ev = m.G1
	if ev == 0 {
		goto ad
	}
	ab = bD
	aL = aK
ae:
	ew = m.G1
	if ew == 0 {
		goto af
	}
	aM = R
ag:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(k == 5) != 0 {
		goto ah
	}
	aN = aM
ai:
	eB = m.G1
	if eB != 0 {
		goto aj
	}
	eC = base.B2i32(aN == 0)
	if aN == 0 {
		aY = ab
		aZ = d
		a0 = p
		ax = q
		a1 = eC
		a2 = h
		a3 = N
		a4 = aL
		bO = Y
		a5 = O
		a6 = P
		a7 = Q
		goto ak
	}
	cx = 1
al:
	bG = cx
am:
	eD = m.G1
	if eD == 0 {
		goto an
	}
	cz = aL
ao:
	ac = ab
	j = p
	aO = q
	au = bG
	aP = cz
	bH = Y
	aQ = O
	aR = P
	aS = Q
e:
	eE = m.G1
	if eE == 0 {
		goto ap
	}
	aT = d
	bI = aO
	ad = bH
aq:
	eF = m.G1
	if eF == 0 {
		goto ar
	}
	cD = aT
	ae = au
	cE = h
	ah = aQ
	ai = aR
	aj = aS
as:
	cF = cD
	bJ = bI
	af = cE
	S = N
	bK = aP
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eG = m.G1
	if eG == 0 {
		goto au
	}
	bL = cF
av:
	eI = m.G1
	if eI == 0 {
		goto aw
	}
	aU = bL
ax:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(k == 6) != 0 {
		goto ay
	}
	cG = aU
az:
	eO = m.G1
	if eO != 0 {
		goto aA
	}
	eP = *(*int32)(unsafe.Add(a, uint32(ae)))
	cH = eP
aB:
	ag = cG
	av = cH
aC:
	eQ = m.G1
	if eQ == 0 {
		goto aD
	}
	aV = bK
aE:
	eS = m.G1
	if aV != 0 {
		goto aF
	}
	cI = 1
aG:
	if cI != 0 {
		goto aH
	}
	aw = av
aI:
	eW = m.G1
	if eW == 0 {
		goto aJ
	}
	aW = aV
aK:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(k == 8) != 0 {
		goto aL
	}
	bM = aW
aM:
	e1 = m.G1
	if bM != 0 {
		goto aN
	}
	cK = 1
aO:
	if cK == 0 {
		goto aP
	}
	cN = ag
	ak = af
	cO = S
	cP = bM
aQ:
	e3 = m.G1
	if e3 == 0 {
		goto aR
	}
	cR = cN
aS:
	cS = cR
	cT = aw
	cU = ae
	cV = ak
	cW = cO
	cX = cP
	cY = ah
	cZ = ai
	c0 = aj
aT:
	e4 = m.G1
	if e4 == 0 {
		goto aU
	}
	aY = ac
	aZ = cS
	a0 = j
	ax = cT
	a1 = cU
	a2 = cV
	a3 = cW
	a4 = cX
	bO = ad
	a5 = cY
	a6 = cZ
	a7 = c0
ak:
	e5 = m.G1
	if e5 == 0 {
		goto aV
	}
	a8 = i
aW:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(k == 9) != 0 {
		goto aX
	}
	a9 = a8
aY:
	if a9 != 0 {
		goto aZ
	}
	c1 = -216
a0:
	fa = m.G1
	if fa == 0 {
		bP = aY
		r = aZ
		c3 = a9
		c4 = a0
		c5 = ax
		c6 = a1
		bo = a2
		c7 = a3
		bQ = a4
		bR = o
		bS = a5
		bT = a6
		bU = a7
		al = c1
		goto a1
	}
	ba = aY
	bb = aZ
	bc = a9
	bd = a0
	be = ax
	bf = a1
	bg = a2
	bh = a3
	bi = a4
	bj = bO
	bk = o
	bl = a5
	bm = a6
	bn = a7
d:
	fb = m.G1
	if fb != 0 {
		goto a2
	}
	c2 = -215
a3:
	bP = ba
	r = bb
	c3 = bc
	c4 = bd
	c5 = be
	c6 = bf
	bo = bg
	c7 = bh
	bQ = bi
	bR = bk
	bS = bl
	bT = bm
	bU = bn
	al = c2
a1:
	fc = m.G1
	if fc == 0 {
		goto a4
	}
	c9 = c3
	bp = g
	bq = c6
	ay = c7
a5:
	K = bP
	da = c9
	bV = c4
	bW = c5
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fd = m.G1
	if fd == 0 {
		goto a7
	}
	br = da
a8:
	ff = m.G1
	if ff == 0 {
		goto a9
	}
	bs = br
ba:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(k == 10) != 0 {
		goto bb
	}
	db = bV
bc:
	fl = m.G1
	if fl != 0 {
		goto bd
	}
	fm = *(*int32)(unsafe.Add(a, uint32(ay)))
	dc = fm
be:
	bX = bs
	am = db
	az = dc
bf:
	fn = m.G1
	fo = m.G1
	if fo != 0 {
		goto bg
	}
	fp = *(*int32)(unsafe.Add(a, uint32(bq)))
	dd = base.B2i32(az == fp)
bh:
	if dd != 0 {
		goto bi
	}
	de = 1
bj:
	if de != 0 {
		goto bk
	}
	bY = az
bl:
	ft = m.G1
	if ft == 0 {
		goto bm
	}
	dg = K
	dh = bY
bn:
	fv = m.G1
	if fv == 0 {
		goto bo
	}
	bZ = dg
	b0 = dh
f:
	if uint32(b0) < uint32(r) {
		goto bp
	}
	di = r
bq:
	fw = m.G1
	if fw != 0 {
		goto br
	}
	dj = di
bs:
	an = dj
	ao = al
b:
	fx = m.G1
	if fx == 0 {
		goto bt
	}
bu:
	b1 = ao
g:
	fz = m.G1
	if fz == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 72
	do = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(e)))
	dq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ds = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dt = *(*int32)(unsafe.Add(a, uint32(e)+20))
	du = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dv = *(*int32)(unsafe.Add(a, uint32(e)+28))
	dw = *(*int32)(unsafe.Add(a, uint32(e)+32))
	dx = *(*int32)(unsafe.Add(a, uint32(e)+36))
	dy = *(*int32)(unsafe.Add(a, uint32(e)+40))
	dz = *(*int32)(unsafe.Add(a, uint32(e)+44))
	dA = *(*int32)(unsafe.Add(a, uint32(e)+48))
	dB = *(*int32)(unsafe.Add(a, uint32(e)+52))
	dC = *(*int32)(unsafe.Add(a, uint32(e)+56))
	dD = *(*int32)(unsafe.Add(a, uint32(e)+60))
	dE = *(*int32)(unsafe.Add(a, uint32(e)+64))
	dF = *(*int32)(unsafe.Add(a, uint32(e)+68))
	dG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aA = dp
	ap = dG
	d = dq
	i = dr
	aq = ds
	g = dt
	L = du
	b2 = dv
	b3 = dw
	b4 = dx
	b5 = dy
	b6 = dz
	T = dA
	b7 = dB
	aa = dC
	U = dD
	V = dE
	W = dF
	goto j
a:
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = H
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 4
	fF = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = G
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 72
	m.StepsLeft = b
	return 0
k:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	k = dN
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	b9 = aA - 39
	switch b9 {
	case 0:
		goto bw
	case 1:
		goto bx
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20:
		goto by
	case 21:
		ar = 62
		goto c
	default:
	}
	if aA == 123 {
		goto bz
	}
by:
	ar = 0
c:
	bt = base.B2i32(uint32(d) <= uint32(b8))
	ca = b9
	h = ar
	l = b8
	I = -214
	goto n
bz:
	ar = 125
	goto c
bx:
	ar = 41
	goto c
bw:
	ar = 39
	goto c
o:
	if bt != 0 {
		b1 = I
		goto g
	}
	cb = 8
	cc = *(*int32)(unsafe.Add(a, uint32(aq+cb)))
	cd = cc + cb
	dQ = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = 1
	bu = ce
	aB = base.B2i32(dQ != ce)
	aC = cd
	c = cc
	goto p
q:
	if aB != 0 {
		dT = *(*int32)(unsafe.Add(a, uint32(c+20)))
		aD = dT
		goto r
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	as = bu
	J = dS
	goto w
s:
	m.StepsLeft = b - 1
	dV = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, l, d, c)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		s = aD
		t = d
		u = i
		v = g
		w = L
		x = aB
		y = aC
		z = h
		A = l
		B = T
		C = I
		D = aa
		E = U
		F = V
		G = W
		H = 0
		goto a
	}
	cg = dV
	goto t
u:
	dY = *(*int32)(unsafe.Add(a, uint32(aC)))
	ch = dY
	goto v
x:
	d0 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aE = base.B2i32(d0 == as)
	goto y
z:
	ci = d1
	goto A
B:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(k == 1) != 0 {
		goto bA
	}
	ck = as
bB:
	bv = ck
	goto C
bA:
	m.StepsLeft = b - 1
	d3 = Fn7102(m, l, d, c)
	a = m.M
	b = m.StepsLeft
	cj = 1
	d4 = m.G1
	if d4 == cj {
		s = as
		t = d
		u = i
		v = g
		w = L
		x = J
		y = aE
		z = h
		A = l
		B = T
		C = I
		D = aa
		E = U
		F = V
		G = W
		H = cj
		goto a
	}
	ck = d3
	goto bB
D:
	if J == h {
		b1 = I
		goto g
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(c+48)))
	X = bv + l
	aF = d6
	goto E
F:
	m.StepsLeft = b - 1
	d8 = m.T0[aF].(func(*base.Module, int32, int32, int32) int32)(m, J, 4, c)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		s = X
		t = d
		u = i
		v = g
		w = L
		x = J
		y = aF
		z = h
		A = l
		B = T
		C = I
		D = aa
		E = U
		F = V
		G = W
		H = 2
		goto a
	}
	bw = d8
	goto G
H:
	aG = bw
	goto I
J:
	if aG == 0 {
		goto bC
	}
	cm = base.B2i32(J == 45)
	if cm == 0 {
		goto bD
	}
	ed = base.B2i32(L == 0)
	if L == 0 {
		ba = X
		bb = d
		bc = i
		bd = ed
		be = J
		bf = cm
		bg = h
		bh = l
		bi = T
		bj = I
		bk = aa
		bl = U
		bm = V
		bn = W
		goto d
	}
	bx = X
	by = -1
	bz = 2
h:
	bA = base.B2i32(uint32(X) < uint32(d))
	bB = bz
	N = bx
	o = by
	goto K
bC:
	ec = base.B2i32(L == 0)
	if L == 0 {
		ba = X
		bb = d
		bc = i
		bd = ec
		be = J
		bf = aG
		bg = h
		bh = l
		bi = T
		bj = I
		bk = aa
		bl = U
		bm = V
		bn = W
		goto d
	}
	cl = 1
	bx = l
	by = cl
	bz = cl
	goto h
bD:
	bx = l
	by = 1
	bz = 0
	goto h
L:
	if bA != 0 {
		Y = c + 8
		O = c + 12
		P = c + 48
		Q = c + 20
		goto M
	}
	ac = X
	j = d
	aO = J
	au = bB
	aP = T
	bH = I
	aQ = U
	aR = V
	aS = W
	goto e
O:
	eg = *(*int32)(unsafe.Add(a, uint32(Y)))
	p = aH
	aI = base.B2i32(eg != 1)
	goto P
Q:
	if aI != 0 {
		ej = *(*int32)(unsafe.Add(a, uint32(Q)))
		aJ = ej
		goto R
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	q = ei
	at = 1
	goto W
S:
	m.StepsLeft = b - 1
	el = m.T0[aJ].(func(*base.Module, int32, int32, int32) int32)(m, p, d, c)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		s = aJ
		t = d
		u = i
		v = g
		w = p
		x = aI
		y = R
		z = h
		A = N
		B = bC
		C = Y
		D = o
		E = O
		F = P
		G = Q
		H = 3
		goto a
	}
	cp = el
	goto T
U:
	cq = aJ
	goto V
X:
	eq = *(*int32)(unsafe.Add(a, uint32(O)))
	aK = base.B2i32(eq == at)
	goto Y
Z:
	cr = er
	goto aa
ab:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(k == 4) != 0 {
		goto bE
	}
	cs = at
bF:
	bD = cs
	goto ac
bE:
	m.StepsLeft = b - 1
	et = Fn7102(m, p, d, c)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		s = at
		t = d
		u = i
		v = g
		w = p
		x = q
		y = R
		z = h
		A = N
		B = aK
		C = Y
		D = o
		E = O
		F = P
		G = Q
		H = 4
		goto a
	}
	cs = et
	goto bF
ad:
	bE = bD + p
	ct = base.B2i32(q == h)
	if ct == 0 {
		goto bG
	}
	bF = ct
bH:
	cv = base.B2i32(R != 2)
	if R != 2 {
		ac = bE
		j = p
		aO = q
		au = R
		aP = bF
		bH = cv
		aQ = O
		aR = P
		aS = Q
		goto e
	}
	ba = bE
	bb = d
	bc = i
	bd = p
	be = q
	bf = R
	bg = h
	bh = N
	bi = bF
	bj = cv
	bk = o
	bl = O
	bm = P
	bn = Q
	goto d
bI:
	ab = bE
	aL = cu
	goto ae
bG:
	cu = base.B2i32(q != 41)
	if q != 41 {
		goto bI
	}
	bF = cu
	goto bH
af:
	cw = 0
	if R == cw {
		bG = cw
		goto am
	}
	ex = *(*int32)(unsafe.Add(a, uint32(P)))
	aM = ex
	goto ag
ah:
	m.StepsLeft = b - 1
	ez = m.T0[aM].(func(*base.Module, int32, int32, int32) int32)(m, q, 4, c)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		s = ab
		t = d
		u = i
		v = g
		w = p
		x = q
		y = aM
		z = h
		A = N
		B = aL
		C = Y
		D = o
		E = O
		F = P
		G = Q
		H = 5
		goto a
	}
	aN = ez
	goto ai
aj:
	cx = aN
	goto al
an:
	cy = base.B2i32(uint32(ab) < uint32(d))
	if uint32(ab) < uint32(d) {
		aH = ab
		cn = p
		co = q
		R = bG
		bC = cy
		goto N
	}
	cz = cy
	goto ao
ap:
	cA = -215
	cB = base.B2i32(aO == h)
	if cB != 0 {
		aT = base.B2i32(au == 0)
		bI = cB
		ad = cA
		goto aq
	}
	an = d
	ao = cA
	goto b
ar:
	if aT != 0 {
		cS = aT
		cT = bI
		cU = au
		cV = h
		cW = N
		cX = aP
		cY = aQ
		cZ = aR
		c0 = aS
		goto aT
	}
	cC = base.B2i32(uint32(N) < uint32(j))
	if cC != 0 {
		cD = cC
		ae = c + 8
		cE = 0
		ah = c + 12
		ai = c + 48
		aj = c + 20
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	an = j
	ao = ad
	goto b
au:
	eH = *(*int32)(unsafe.Add(a, uint32(ae)))
	bL = base.B2i32(eH != 1)
	goto av
aw:
	if bL != 0 {
		eK = *(*int32)(unsafe.Add(a, uint32(aj)))
		aU = eK
		goto ax
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	ag = eJ
	av = 1
	goto aC
ay:
	m.StepsLeft = b - 1
	eM = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, S, j, c)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		s = ac
		t = aU
		u = i
		v = g
		w = j
		x = bJ
		y = ae
		z = af
		A = S
		B = bK
		C = ad
		D = o
		E = ah
		F = ai
		G = aj
		H = 6
		goto a
	}
	cG = eM
	goto az
aA:
	cH = bJ
	goto aB
aD:
	eR = *(*int32)(unsafe.Add(a, uint32(ah)))
	aV = base.B2i32(eR == av)
	goto aE
aF:
	cI = eS
	goto aG
aH:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(k == 7) != 0 {
		goto bJ
	}
	cJ = av
bK:
	aw = cJ
	goto aI
bJ:
	m.StepsLeft = b - 1
	eU = Fn7102(m, S, j, c)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		s = ac
		t = ag
		u = i
		v = g
		w = j
		x = av
		y = ae
		z = af
		A = S
		B = aV
		C = ad
		D = o
		E = ah
		F = ai
		G = aj
		H = 7
		goto a
	}
	cJ = eU
	goto bK
aJ:
	eX = *(*int32)(unsafe.Add(a, uint32(ai)))
	aW = eX
	goto aK
aL:
	m.StepsLeft = b - 1
	eZ = m.T0[aW].(func(*base.Module, int32, int32, int32) int32)(m, ag, 4, c)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		s = ac
		t = ag
		u = i
		v = g
		w = j
		x = aw
		y = ae
		z = af
		A = S
		B = aW
		C = ad
		D = o
		E = ah
		F = ai
		G = aj
		H = 8
		goto a
	}
	bM = eZ
	goto aM
aN:
	cK = e1
	goto aO
aP:
	e2 = base.I32_div_u_s(-2147483601-ag, int32(10))
	bN = base.B2i32(uint32(af) <= uint32(e2))
	if bN == 0 {
		goto bL
	}
	cL = af*10 + ag - 48
	aX = aw + S
	cM = base.B2i32(uint32(aX) < uint32(j))
	if uint32(aX) < uint32(j) {
		cF = cM
		bJ = aw
		af = cL
		S = aX
		bK = bN
		goto at
	}
	cN = cM
	ak = cL
	cO = aX
	cP = bN
	goto aQ
bL:
	*(*int32)(unsafe.Add(a, uint32(g))) = -1
	m.StepsLeft = b
	return -200
aR:
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	if ak < 0 {
		goto bM
	}
	if ak == 0 {
		an = j
		ao = ad
		goto b
	}
	cQ = ak * o
	*(*int32)(unsafe.Add(a, uint32(g))) = cQ
	cR = cQ
	goto aS
bM:
	m.StepsLeft = b
	return -200
aU:
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	*(*int32)(unsafe.Add(a, uint32(ap))) = ac
	m.StepsLeft = b
	return 0
aV:
	e6 = *(*int32)(unsafe.Add(a, uint32(c+48)))
	a8 = e6
	goto aW
aX:
	m.StepsLeft = b - 1
	e8 = m.T0[a8].(func(*base.Module, int32, int32, int32) int32)(m, ax, 12, c)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		s = aY
		t = aZ
		u = a8
		v = g
		w = a0
		x = ax
		y = a1
		z = a2
		A = a3
		B = a4
		C = bO
		D = o
		E = a5
		F = a6
		G = a7
		H = 9
		goto a
	}
	a9 = e8
	goto aY
aZ:
	c1 = -215
	goto a0
a2:
	c2 = bj
	goto a3
a4:
	c8 = base.B2i32(uint32(bP) < uint32(r))
	if c8 != 0 {
		c9 = c8
		bp = c + 20
		bq = c + 12
		ay = c + 8
		goto a5
	}
	an = r
	ao = al
	goto b
a7:
	fe = *(*int32)(unsafe.Add(a, uint32(ay)))
	br = base.B2i32(fe != 1)
	goto a8
a9:
	if br != 0 {
		fh = *(*int32)(unsafe.Add(a, uint32(bp)))
		bs = fh
		goto ba
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	bX = br
	am = fg
	az = 1
	goto bf
bb:
	m.StepsLeft = b - 1
	fj = m.T0[bs].(func(*base.Module, int32, int32, int32) int32)(m, K, r, c)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		s = K
		t = r
		u = bs
		v = bp
		w = bV
		x = bW
		y = bq
		z = bo
		A = ay
		B = bQ
		C = al
		D = bR
		E = bS
		F = bT
		G = bU
		H = 10
		goto a
	}
	db = fj
	goto bc
bd:
	dc = bW
	goto be
bg:
	dd = bX
	goto bh
bi:
	de = fn
	goto bj
bk:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(k == 11) != 0 {
		goto bN
	}
	df = az
bO:
	bY = df
	goto bl
bN:
	m.StepsLeft = b - 1
	fr = Fn7102(m, K, r, c)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		s = K
		t = r
		u = bX
		v = bp
		w = am
		x = az
		y = bq
		z = bo
		A = ay
		B = bQ
		C = al
		D = bR
		E = bS
		F = bT
		G = bU
		H = 11
		goto a
	}
	df = fr
	goto bO
bm:
	Z = K + bY
	if am == bo {
		bZ = K
		b0 = Z
		goto f
	}
	if am == 41 {
		bZ = K
		b0 = Z
		goto f
	}
	fu = base.B2i32(uint32(Z) < uint32(r))
	if uint32(Z) < uint32(r) {
		K = Z
		da = fu
		bV = am
		bW = Z
		goto a6
	}
	dg = Z
	dh = Z
	goto bn
bo:
	an = r
	ao = al
	goto b
bp:
	di = bZ
	goto bq
br:
	dj = am
	goto bs
bt:
	fy = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq+44))) = an
	*(*int32)(unsafe.Add(a, uint32(aq+40))) = fy
	goto bu
bv:
	m.StepsLeft = b
	return b1
}
func Fn8318(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, hT, hU, hV, hW, hX, B, hY, hZ, h0, h1, h2, h3, h4, h5, h6 int32
	var h7, h8, aW, d, et, eu, ev, aX, cJ, aq, ar, as, at, h9, ia, ib int32
	var ic, id, ie, ig, e, ih, ii, ew, ex, bq, br, c, ij, bs, ey, ez int32
	var eA, eB, bt, bu, bv, ik, eC, cK, il, im, in, io, ip, cL, iq, ir int32
	var is, aY, eD, eE, it, iu, iv, iw, ix, iy, iz, eF, iA, eG, iB, bw int32
	var bx, iC, eH, cM, iD, iE, au, iF, cN, eI, iG, eJ, eK, iH, iI, iJ int32
	var iK, iL, iM, cO, iN, iO, iP, eL, iQ, cP, iR, J, eM, aD, iS, by int32
	var iT, eN, eO, eP, bz, iU, iV, eQ, iW, cQ, iX, bA, aZ, iY, bB, iZ int32
	var eR, i0, i1, eS, a0, bC, u, i2, bD, a1, i3, i4, i5, eT, a2, bE int32
	var i6, i7, i8, i9, eU, K, ja, bF, eV, eW, eX, jb, jc, jd, cR, eY int32
	var eZ, e0, e1, cS, e2, je, jf, e3, jg, jh, cT, cU, cV, a3, bG, bH int32
	var cW, r, s, ji, e4, e5, jj, cX, jk, jl, jm, jn, jo, cY, jp, jq int32
	var jr, a4, e6, e7, js, jt, ju, jv, jw, jx, jy, e8, jz, e9, jA, bI int32
	var bJ, jB, fa, cZ, jC, jD, av, jE, c0, fb, jF, fc, fd, jG, jH, jI int32
	var jJ, jK, jL, c1, jM, jN, jO, fe, jP, ff, fg, ae, jQ, fh, aE, bK int32
	var a5, t, jR, fi, fj, fk, bL, jS, fl, jT, jU, jV, jW, jX, c2, jY int32
	var fm, jZ, j0, j1, j2, j3, j4, j5, fn, j6, fo, j7, bM, j8, fp, fq int32
	var j9, ka, T, kb, fr, fs, ft, kc, fu, kd, ke, kf, kg, kh, ki, kj int32
	var c3, kk, kl, km, c4, kn, c5, ko, fv, L, kp, bN, kq, fw, fx, fy int32
	var bO, kr, ks, kt, c6, ku, bP, aF, kv, bQ, kw, fz, kx, ky, fA, bR int32
	var E, kz, aG, bS, kA, fB, c7, fC, fD, fE, fF, bT, bU, kB, c8, kC int32
	var kD, kE, kF, kG, c9, kH, kI, kJ, a6, fG, fH, kK, kL, kM, kN, kO int32
	var kP, kQ, fI, kR, fJ, kS, bV, bW, kT, fK, da, kU, kV, aw, kW, db int32
	var fL, kX, fM, fN, kY, kZ, k0, k1, k2, k3, dc, k4, k5, k6, fO, k7 int32
	var dd, k8, N, fP, k9, bX, la, fQ, fR, fS, bY, lb, lc, ld, de, le int32
	var aH, bZ, lf, b0, lg, fT, lh, li, fU, O, af, lj, fV, b1, aI, lk int32
	var fW, fX, fY, b2, ll, fZ, lm, ln, lo, lp, lq, df, lr, f0, ls, lt int32
	var lu, lv, lw, lx, ly, f1, lz, f2, lA, b3, lB, f3, f4, lC, lD, U int32
	var lE, f5, f6, f7, lF, f8, lG, lH, lI, lJ, lK, lL, lM, dg, lN, lO int32
	var lP, dh, lQ, di, lR, f9, P, lS, b4, lT, ga, gb, gc, b5, lU, lV int32
	var lW, dj, lX, b6, aJ, lY, b7, lZ, gd, l2, l3, ge, b8, F, l4, gf int32
	var b9, w, l5, gg, dk, dl, gh, gi, gj, gk, ca, cb, cc, l6, dm, l7 int32
	var l8, l9, ma, mb, dn, mc, md, me, a7, gl, gm, mf, mg, mh, mi, mj int32
	var mk, ml, gn, mm, gp, mn, cd, ce, mo, gq, do, mp, mq, ax, mr, dp int32
	var gr, ms, gs, gt, mt, mu, mv, mw, mx, my, dq, mz, mA, mB, gu, mC int32
	var dr, mD, Q, gv, a8, mE, cf, mF, gw, gx, gy, cg, mG, mH, mI, ds int32
	var mJ, aK, ch, mK, ci, mL, gz, mM, mN, gA, x, cj, ck, mO, cl, aL int32
	var C, mP, mQ, mR, dt, mS, mT, gB, mU, mV, y, gC, gD, mW, gE, gF int32
	var gG, z, du, mX, dv, mY, mZ, m0, m1, m2, dw, m3, m4, m5, cm, aM int32
	var gH, m6, m7, m8, m9, na, nb, nc, gI, nd, ne, gJ, aN, nf, gK, ng int32
	var nh, ag, ni, gL, gM, nj, nk, dx, gN, cn, dy, a9, dz, gO, gP, nl int32
	var dA, nm, gQ, dB, nn, no, np, nq, nr, ns, dC, nt, nu, nv, gR, nw int32
	var co, nx, ny, cp, nz, ba, nA, nB, nC, nD, nE, V, nF, nG, nH, nI int32
	var nJ, nK, nL, nM, nN, bb, dD, dE, dF, dG, dH, gS, dI, dJ, nO, nP int32
	var nQ, nR, nS, nT, nU, dK, nV, nW, dL, ah, nX, gT, nY, nZ, dM, n0 int32
	var gU, gV, ay, gW, dN, dO, dP, n1, n2, dQ, dR, dS, cq, dT, dU, n3 int32
	var n4, gX, n5, gY, n6, gZ, g0, g1, g2, n7, n8, n9, oa, ob, oc, W int32
	var od, oe, of, g3, og, G, oh, g4, g5, oi, g6, R, X, Y, oj, bc int32
	var bd, v, ok, cr, cs, ct, ol, om, on, be, cu, cv, oo, op, oq, aO int32
	var aP, or, os, ot, g7, dV, H, ou, ov, ow, g8, ox, ai, g9, ha, cw int32
	var A, oy, hb, hc, hd, dW, oz, dX, oA, oB, oC, oD, oE, dY, oF, oG int32
	var oH, cx, aQ, he, oI, oJ, oK, oL, oM, oN, oO, hf, oP, oQ, hg, aR int32
	var oR, hh, oS, oT, aj, oU, hi, hj, oV, oW, dZ, hk, cy, d0, bf, d1 int32
	var hl, hm, oX, d2, oY, hn, d3, oZ, o0, o1, o2, o3, o4, d4, o5, o6 int32
	var o7, ho, o8, cz, o9, pa, cA, pb, bg, pc, pd, pe, pf, pg, Z, ph int32
	var pi, pj, pk, pl, pm, pn, po, pp, bh, d5, d6, d7, d8, d9, hp, ea int32
	var eb, pq, pr, ps, pt, pu, pv, pw, ec, px, py, ed, ak, pz, hq, pA int32
	var pB, ee, pC, hr, hs, az, ht, ef, eg, eh, pD, pE, ei, ej, ek, cB int32
	var el, em, pF, pG, hu, pH, hv, pI, hw, hx, hy, hz, pJ, pK, pL, pM int32
	var pN, pO, aa, pP, pQ, pR, hA, pS, al, pT, hB, hC, pU, hD, en, hE int32
	var bi, bj, pV, aS, aT, aU, pW, eo, ep, pX, pY, pZ, f, g, h, i int32
	var j, k, l, n, o, p, p0, p1, p2, p3, p4, p5, D, p6, p7, p8 int32
	var p9, ab, cC, bk, qa, qb, aA, hF, hG, am, bl, an, cD, bm, qc, qd int64
	var aB, hH, hI, ao, bn, aC, hJ, eq, ac, bo, cE, hK, cF, hL, ad, hM int64
	var ap, hN, hO, hP, er, qe, hQ, S, cG, cH, hR, cI, hS, es, bp, aV int64
	var qf, qg, qh, q int64
	I = 0
	hT = m.G1
	if hT == 2 {
		goto K
	}
	aW = l0
	d = l1
	et = I
	eu = I
	ev = I
	aX = I
	cJ = I
	aq = I
	ar = I
	as = I
	at = I
	ab = 0
L:
	h9 = m.G1
	if h9 == 2 {
		goto M
	}
	e = I
N:
	ih = m.G1
	if ih == 0 {
		goto O
	}
	bq = et
	br = eu
	c = ev
P:
	ij = m.G1
	if ij == 0 {
		goto Q
	}
	bt = bq
	bu = br
	bv = cJ
R:
	ik = m.G1
	eC = 0
	if base.B2i32(ik == eC)|base.B2i32(e == eC) != 0 {
		goto S
	}
	cP = bv
T:
	iR = m.G1
	if iR == 0 {
		a0 = bt
		bC = bu
		u = cP
		goto f
	}
	J = bt
	eM = bu
	aD = cP
U:
	iS = m.G1
	if iS != 0 {
		goto V
	}
	by = base.B2i32(J == 0)
W:
	iT = m.G1
	if iT == 0 {
		goto X
	}
	bz = by
Y:
	iU = m.G1
	if base.B2i32(iU == 0)|base.B2i32(e == 1) != 0 {
		goto Z
	}
	cQ = aD
aa:
	iX = m.G1
	if iX == 0 {
		a0 = J
		bC = bz
		u = cQ
		goto f
	}
	bA = bz
	aZ = cQ
g:
	iY = m.G1
	if iY == 0 {
		goto ab
	}
	bB = bA
ac:
	iZ = m.G1
	if base.B2i32(iZ == 0)|base.B2i32(e == 2) != 0 {
		goto ad
	}
	eS = aZ
ae:
	a0 = J
	bC = bB
	u = eS
f:
	i2 = m.G1
	if i2 == 0 {
		goto af
	}
	bD = bC
	a1 = aX
ag:
	i3 = m.G1
	if base.B2i32(i3 == 0)|base.B2i32(e == 3) != 0 {
		goto ah
	}
ai:
	i5 = m.G1
	if i5 == 0 {
		goto aj
	}
	a2 = a0
	bE = bD
ak:
	i6 = m.G1
	if i6|bE == 0 {
		K = a2 >> 1
		goto al
	}
	i7 = m.G1
	if base.B2i32(i7 == 0)|base.B2i32(e == 4) != 0 {
		goto am
	}
	eU = a2
an:
	K = eU
al:
	ja = m.G1
	if ja == 0 {
		goto ao
	}
	cV = K
	a3 = bE
	bG = a1
	bH = aq
	cW = ar
	r = as
	s = at
ap:
	ji = m.G1
	if ji|bG == 0 {
		goto aq
	}
	jj = m.G1
	if base.B2i32(jj == 0)|base.B2i32(e == 5) != 0 {
		goto ar
	}
	ff = cV
as:
	fg = a3
	ae = ff
at:
	jQ = m.G1
	if jQ == 0 {
		goto au
	}
	aE = fg
	bK = bG
	a5 = bH
	t = cW
av:
	jR = m.G1
	if jR == 0 {
		goto aw
	}
	bL = bK
	bk = ab
ax:
	jS = m.G1
	if base.B2i32(jS == 0)|base.B2i32(e == 6) != 0 {
		goto ay
	}
	c5 = a5
az:
	ko = m.G1
	if ko == 0 {
		bR = bL
		E = c5
		an = bk
		goto h
	}
	fv = bL
	L = c5
	bl = bk
aA:
	kp = m.G1
	if kp != 0 {
		goto aB
	}
	bN = base.B2i32(L == 0)
aC:
	kq = m.G1
	if kq == 0 {
		goto aD
	}
	bO = bN
aE:
	kr = m.G1
	if base.B2i32(kr == 0)|base.B2i32(e == 7) != 0 {
		goto aF
	}
	c6 = L
aG:
	ku = m.G1
	if ku == 0 {
		bR = bO
		E = c6
		an = bl
		goto h
	}
	bP = bO
	aF = c6
i:
	kv = m.G1
	if kv == 0 {
		goto aH
	}
	bQ = bP
aI:
	kw = m.G1
	if base.B2i32(kw == 0)|base.B2i32(e == 8) != 0 {
		goto aJ
	}
	fA = aF
aK:
	bR = bQ
	E = fA
	an = bl
h:
	kz = m.G1
	if kz == 0 {
		goto aL
	}
	aG = aE
	bS = bR
aM:
	kA = m.G1
	if kA == 0 {
		goto aN
	}
	bT = ae
	bU = bS
aO:
	kB = m.G1
	if base.B2i32(kB == 0)|base.B2i32(e == 9) != 0 {
		goto aP
	}
	dd = bT
aQ:
	k8 = m.G1
	if k8 == 0 {
		O = dd
		af = bU
		goto j
	}
	N = dd
	fP = bU
aR:
	k9 = m.G1
	if k9 != 0 {
		goto aS
	}
	bX = base.B2i32(N == 0)
aT:
	la = m.G1
	if la == 0 {
		goto aU
	}
	bY = bX
aV:
	lb = m.G1
	if base.B2i32(lb == 0)|base.B2i32(e == 10) != 0 {
		goto aW
	}
	de = N
aX:
	le = m.G1
	if le == 0 {
		O = de
		af = bY
		goto j
	}
	aH = de
	bZ = bY
k:
	lf = m.G1
	if lf == 0 {
		goto aY
	}
	b0 = bZ
aZ:
	lg = m.G1
	if base.B2i32(lg == 0)|base.B2i32(e == 11) != 0 {
		goto a0
	}
	fU = aH
a1:
	O = fU
	af = b0
j:
	lj = m.G1
	if lj == 0 {
		goto a2
	}
	b1 = aG
	aI = E
a3:
	lk = m.G1
	if lk == 0 {
		goto a4
	}
	b2 = b1
	bm = an
a5:
	ll = m.G1
	if base.B2i32(ll == 0)|base.B2i32(e == 12) != 0 {
		goto a6
	}
	di = u
a7:
	lR = m.G1
	if lR == 0 {
		b8 = b2
		F = di
		aC = bm
		goto l
	}
	f9 = b2
	P = di
	bn = bm
a8:
	lS = m.G1
	if lS != 0 {
		goto a9
	}
	b4 = base.B2i32(P == 0)
ba:
	lT = m.G1
	if lT == 0 {
		goto bb
	}
	b5 = b4
bc:
	lU = m.G1
	if base.B2i32(lU == 0)|base.B2i32(e == 13) != 0 {
		goto bd
	}
	dj = P
be:
	lX = m.G1
	if lX == 0 {
		b8 = b5
		F = dj
		aC = bn
		goto l
	}
	b6 = b5
	aJ = dj
m:
	lY = m.G1
	if lY == 0 {
		goto bf
	}
	b7 = b6
bg:
	lZ = m.G1
	if base.B2i32(lZ == 0)|base.B2i32(e == 14) != 0 {
		goto bh
	}
	ge = aJ
bi:
	b8 = b7
	F = ge
	aC = bn
l:
	l4 = m.G1
	if l4 == 0 {
		goto bj
	}
	b9 = b8
	w = aI
bk:
	l5 = m.G1
	if l5 == 0 {
		goto bl
	}
	ca = O
	cb = b9
	cc = af
bm:
	l6 = m.G1
	if base.B2i32(l6 == 0)|base.B2i32(e == 15) != 0 {
		goto bn
	}
	dr = ca
bo:
	mD = m.G1
	if mD == 0 {
		x = dr
		cj = cb
		ck = cc
		goto n
	}
	Q = dr
	gv = cb
	a8 = cc
bp:
	mE = m.G1
	if mE != 0 {
		goto bq
	}
	cf = base.B2i32(Q == 0)
br:
	mF = m.G1
	if mF == 0 {
		goto bs
	}
	cg = cf
bt:
	mG = m.G1
	if base.B2i32(mG == 0)|base.B2i32(e == 16) != 0 {
		goto bu
	}
	ds = Q
bv:
	mJ = m.G1
	if mJ == 0 {
		x = ds
		cj = cg
		ck = a8
		goto n
	}
	aK = ds
	ch = cg
o:
	mK = m.G1
	if mK == 0 {
		goto bw
	}
	ci = ch
bx:
	mL = m.G1
	if base.B2i32(mL == 0)|base.B2i32(e == 17) != 0 {
		goto by
	}
	gA = aK
bz:
	x = gA
	cj = ci
	ck = a8
n:
	mO = m.G1
	if mO == 0 {
		goto bA
	}
	cl = cj
	aL = ck
	C = F
	ac = aC
bB:
	mP = m.G1
	if base.B2i32(mP == 0)|base.B2i32(e == 18) != 0 {
		goto bC
	}
bD:
	mR = m.G1
	if mR != 0 {
		goto bE
	}
	dt = base.B2i32(x == 0)
bF:
	mS = m.G1
	if mS == 0 {
		goto bG
	}
	z = x
	du = dt
bH:
	mX = m.G1
	if base.B2i32(mX == 0)|base.B2i32(e == 19) != 0 {
		goto bI
	}
	co = du
bJ:
	nx = m.G1
	if nx == 0 {
		goto bK
	}
	cp = co
	bo = ac
bL:
	nz = m.G1
	if base.B2i32(nz == 0)|base.B2i32(e == 20) != 0 {
		goto bM
	}
	G = C
bN:
	oh = m.G1
	if oh == 0 {
		goto bO
	}
	R = z
	X = cp
	Y = G
	ad = bo
b:
	oj = m.G1
	if oj != 0 {
		goto bP
	}
	hM = base.I64_extend_i32_u(R)
bQ:
	bc = R
	bd = X
	v = Y
	ap = hM
d:
	ok = m.G1
	if ok == 0 {
		goto bR
	}
	cr = bc
	cs = bd
	ct = aL
bS:
	ol = m.G1
	if base.B2i32(ol == 0)|base.B2i32(e == 21) != 0 {
		goto bT
	}
bU:
	on = m.G1
	if on == 0 {
		goto bV
	}
	be = cr
	cu = cs
	cv = ct
	er = ap
bW:
	oo = m.G1
	if base.B2i32(oo == 0)|base.B2i32(e == 22) != 0 {
		goto bX
	}
bY:
	oq = m.G1
	if oq == 0 {
		goto bZ
	}
	aO = cu
	aP = cv
	S = er
b0:
	or = m.G1
	if base.B2i32(or == 0)|base.B2i32(e == 23) != 0 {
		goto b1
	}
b2:
	ot = m.G1
	if ot == 0 {
		goto b3
	}
	dV = d
	H = be
b4:
	ou = m.G1
	if ou == 0 {
		goto b5
	}
	cw = dV
	A = H
b6:
	oy = m.G1
	if oy == 0 {
		goto b7
	}
	dW = cw
b8:
	oz = m.G1
	if base.B2i32(oz == 0)|base.B2i32(e == 24) != 0 {
		goto b9
	}
	cz = dW
ca:
	o9 = m.G1
	if o9 == 0 {
		goto cb
	}
	cA = cz
	cG = S
cc:
	pb = m.G1
	if base.B2i32(pb == 0)|base.B2i32(e == 25) != 0 {
		goto cd
	}
	al = v
ce:
	pT = m.G1
	if pT == 0 {
		goto cf
	}
	bi = cA
	bj = al
	bp = cG
e:
	pV = m.G1
	if pV == 0 {
		goto cg
	}
ch:
	aS = bi
	aT = A
	aU = bj
	aV = bp
c:
	pW = m.G1
	if pW == 0 {
		goto ci
	}
	eo = aS
	ep = aO
cj:
	pX = m.G1
	if base.B2i32(pX == 0)|base.B2i32(e == 26) != 0 {
		goto ck
	}
cl:
	pZ = m.G1
	if pZ == 0 {
		goto cm
	}
cn:
	m.StepsLeft = b
	return
K:
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW - 52
	hX = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(hX)))
	hY = *(*int32)(unsafe.Add(a, uint32(B)))
	hZ = *(*int32)(unsafe.Add(a, uint32(B)+8))
	h0 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	h1 = *(*int32)(unsafe.Add(a, uint32(B)+16))
	h2 = *(*int32)(unsafe.Add(a, uint32(B)+20))
	h3 = *(*int32)(unsafe.Add(a, uint32(B)+24))
	p9 = *(*int64)(unsafe.Add(a, uint32(B)+28))
	h4 = *(*int32)(unsafe.Add(a, uint32(B)+36))
	h5 = *(*int32)(unsafe.Add(a, uint32(B)+40))
	h6 = *(*int32)(unsafe.Add(a, uint32(B)+44))
	h7 = *(*int32)(unsafe.Add(a, uint32(B)+48))
	h8 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aW = hY
	d = h8
	et = h0
	eu = hZ
	ev = h1
	aX = h2
	cJ = h3
	aq = h4
	ar = h5
	as = h6
	at = h7
	ab = p9
	goto L
a:
	p0 = m.G2
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)))
	*(*int32)(unsafe.Add(a, uint32(p1))) = p
	p2 = m.G2
	p3 = m.G2
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)))
	*(*int32)(unsafe.Add(a, uint32(p2))) = p4 + 4
	p5 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(p5)))
	*(*int32)(unsafe.Add(a, uint32(D))) = aW
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(D)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(D)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(D)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(D)+44)) = n
	*(*int32)(unsafe.Add(a, uint32(D)+48)) = o
	p6 = m.G2
	p7 = m.G2
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)))
	*(*int32)(unsafe.Add(a, uint32(p6))) = p8 + 52
	m.StepsLeft = b
	return
M:
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic - 4
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	e = ig
	goto N
O:
	ii = m.G0
	ew = ii - 224
	m.G0 = ew
	ex = *(*int32)(unsafe.Add(a, uint32(d)))
	bq = ex
	br = base.B2i32(ex&1 == 0)
	c = ew
	goto P
Q:
	if br != 0 {
		J = bq
		eM = br
		aD = cJ
		goto U
	}
	bs = bq >> 1
	ey = bs - 1900
	ez = base.B2i32(bs < -1073739924)
	if ez != 0 {
		bt = bs
		bu = ez
		bv = ey
		goto R
	}
	eA = 1
	eB = ey << (uint(eA) % 32)
	a0 = bs
	bC = eB
	u = eB | eA
	goto f
S:
	cK = 0
	il = m.G1
	if il == 2 {
		goto co
	}
	aY = bv
	eD = cK
	eE = cK
cp:
	it = m.G1
	if it == 2 {
		goto cq
	}
	eF = cK
cr:
	iA = m.G1
	if iA == 0 {
		goto cs
	}
	bw = eD
	bx = eE
ct:
	iC = m.G1
	eH = 0
	if base.B2i32(iC == eH)|base.B2i32(eF == eH) != 0 {
		goto cu
	}
	au = bw
cv:
	iF = m.G1
	if iF == 0 {
		goto cw
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	iQ = m.G1
	if iQ == 1 {
		f = d
		g = bt
		h = bu
		i = aX
		j = bv
		k = aq
		l = ar
		n = as
		o = at
		q = ab
		p = 0
		goto a
	}
	cP = eL
	goto T
co:
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io - 12
	ip = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(ip)))
	iq = *(*int32)(unsafe.Add(a, uint32(cL)))
	ir = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	is = *(*int32)(unsafe.Add(a, uint32(cL)+8))
	aY = iq
	eD = ir
	eE = is
	goto cp
cx:
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = 0
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL + 4
	iM = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = aY
	*(*int32)(unsafe.Add(a, uint32(cO)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(cO)+8)) = bx
	iN = m.G2
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iP + 12
	eL = 0
	goto u
cq:
	iu = m.G2
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = iw - 4
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	eF = iz
	goto cr
cs:
	eG = aY >> 31
	iB = *(*int32)(unsafe.Add(a, _consts[64]))
	bw = iB
	bx = eG ^ aY - eG
	goto ct
cu:
	cM = 1
	m.StepsLeft = b - 1
	iD = Fn3252(m, bw, cM, cM)
	a = m.M
	b = m.StepsLeft
	iE = m.G1
	if iE == cM {
		goto cx
	}
	au = iD
	goto cv
cw:
	cN = *(*int32)(unsafe.Add(a, uint32(au)))
	if cN&16384 != 0 {
		goto cy
	}
	iG = *(*int32)(unsafe.Add(a, uint32(au+16)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = bx
	eJ = cN
	eK = 1
cz:
	*(*int32)(unsafe.Add(a, uint32(au+12))) = eK
	if aY < 0 {
		goto cA
	}
cB:
	eL = au
	goto u
cy:
	eI = cN&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(au))) = eI
	eJ = eI
	eK = bx
	goto cz
cA:
	*(*int32)(unsafe.Add(a, uint32(au))) = eJ & -8193
	goto cB
V:
	by = eM
	goto W
X:
	if by != 0 {
		bA = by
		aZ = aD
		goto g
	}
	eN = J & 2
	if eN != 0 {
		bA = eN
		aZ = aD
		goto g
	}
	eO = *(*int32)(unsafe.Add(a, uint32(J)))
	eP = base.B2i32(eO&31 != 10)
	if eO&31 != 10 {
		bA = eP
		aZ = aD
		goto g
	}
	bz = eP
	goto Y
Z:
	m.StepsLeft = b - 1
	iV = Fn3314(m, J, 3801)
	a = m.M
	b = m.StepsLeft
	eQ = 1
	iW = m.G1
	if iW == eQ {
		f = d
		g = J
		h = bz
		i = aX
		j = aD
		k = aq
		l = ar
		n = as
		o = at
		q = ab
		p = eQ
		goto a
	}
	cQ = iV
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 3801
	bB = c + 144
	goto ac
ad:
	eR = 1
	m.StepsLeft = b - 1
	i0 = Fn8625(m, J, 45, eR, bB)
	a = m.M
	b = m.StepsLeft
	i1 = m.G1
	if i1 == eR {
		f = d
		g = J
		h = bB
		i = aX
		j = aZ
		k = aq
		l = ar
		n = as
		o = at
		q = ab
		p = 2
		goto a
	}
	eS = i0
	goto ae
af:
	bD = c + 204
	a1 = c + 200
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn8300(m, u, 801, bD, a1)
	a = m.M
	b = m.StepsLeft
	i4 = m.G1
	if i4 == 1 {
		f = d
		g = a0
		h = bD
		i = a1
		j = u
		k = aq
		l = ar
		n = as
		o = at
		q = ab
		p = 3
		goto a
	}
	goto ai
aj:
	eT = *(*int32)(unsafe.Add(a, uint32(c)+200))
	a2 = eT
	bE = base.B2i32(eT&1 == 0)
	goto ak
am:
	m.StepsLeft = b - 1
	i8 = Fn5901(m, a2)
	a = m.M
	b = m.StepsLeft
	i9 = m.G1
	if i9 == 1 {
		f = d
		g = a2
		h = bE
		i = a1
		j = u
		k = aq
		l = ar
		n = as
		o = at
		q = ab
		p = 4
		goto a
	}
	eU = i8
	goto an
ao:
	bF = *(*int32)(unsafe.Add(a, uint32(d+16)))
	eV = 2
	eW = K - 69
	if eW < 0 {
		goto cC
	}
	eX = int32(uint32(eW) >> (uint(eV) % 32))
cD:
	jb = int32(*(*uint16)(unsafe.Add(a, uint32(d+20))))
	if K < 0 {
		goto cE
	}
	jd = base.I32_rem_u_s(K, int32(400))
	cR = jd
cF:
	if cR&3 != 0 {
		cS = 18087488
		goto v
	}
	eY = cR + 1900
	eZ = 100
	e0 = base.I32_div_u_s(eY, eZ)
	if eY != e0*eZ {
		cS = 18087456
		goto v
	}
	if e0&3 != 0 {
		goto cG
	}
	e1 = 18087456
cH:
	cS = e1
v:
	e2 = 1
	je = int32(*(*int16)(unsafe.Add(a, uint32(cS+int32(uint32(bF)>>9)&15<<(uint(e2)%32)-2))))
	jf = base.I32_div_s(K+299, int32(400))
	e3 = K - e2
	if e3 < 0 {
		goto cI
	}
	jh = base.I32_div_u_s(e3, int32(100))
	cT = jh
cJ:
	cU = je + (eX + (int32(uint32(bF)>>13)&31 + jf)) - cT
	cV = cU
	a3 = cU - 25550
	bG = base.B2i32(cU+1073716274 < 0)
	bH = int32(uint32(bF)>>18) & 31 * 3600
	cW = cT
	r = jb
	s = int32(uint32(bF)>>23) & 63 * 60
	goto ap
cC:
	eX = int32(uint32(68-K)>>(uint(eV)%32)) ^ -1
	goto cD
cE:
	jc = base.I32_rem_u_s(K^-1, int32(400))
	cR = 399 - jc
	goto cF
cG:
	e1 = 18087488
	goto cH
cI:
	jg = base.I32_div_u_s(0-K, int32(100))
	cT = jg ^ -1
	goto cJ
aq:
	e4 = 1
	e5 = a3 << (uint(e4) % 32)
	fg = e5
	ae = e5 | e4
	goto at
ar:
	cX = 0
	jk = m.G1
	if jk == 2 {
		goto cK
	}
	a4 = a3
	e6 = cX
	e7 = cX
cL:
	js = m.G1
	if js == 2 {
		goto cM
	}
	e8 = cX
cN:
	jz = m.G1
	if jz == 0 {
		goto cO
	}
	bI = e6
	bJ = e7
cP:
	jB = m.G1
	fa = 0
	if base.B2i32(jB == fa)|base.B2i32(e8 == fa) != 0 {
		goto cQ
	}
	av = bI
cR:
	jE = m.G1
	if jE == 0 {
		goto cS
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	jP = m.G1
	if jP == 1 {
		f = d
		g = cV
		h = a3
		i = bG
		j = u
		k = bH
		l = cW
		n = r
		o = s
		q = ab
		p = 5
		goto a
	}
	ff = fe
	goto as
cK:
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn - 12
	jo = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(jo)))
	jp = *(*int32)(unsafe.Add(a, uint32(cY)))
	jq = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	jr = *(*int32)(unsafe.Add(a, uint32(cY)+8))
	a4 = jp
	e6 = jq
	e7 = jr
	goto cL
cT:
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = 0
	jI = m.G2
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(jI))) = jK + 4
	jL = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = a4
	*(*int32)(unsafe.Add(a, uint32(c1)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(c1)+8)) = bJ
	jM = m.G2
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = jO + 12
	fe = 0
	goto w
cM:
	jt = m.G2
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = jv - 4
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	e8 = jy
	goto cN
cO:
	e9 = a4 >> 31
	jA = *(*int32)(unsafe.Add(a, _consts[64]))
	bI = jA
	bJ = e9 ^ a4 - e9
	goto cP
cQ:
	cZ = 1
	m.StepsLeft = b - 1
	jC = Fn3252(m, bI, cZ, cZ)
	a = m.M
	b = m.StepsLeft
	jD = m.G1
	if jD == cZ {
		goto cT
	}
	av = jC
	goto cR
cS:
	c0 = *(*int32)(unsafe.Add(a, uint32(av)))
	if c0&16384 != 0 {
		goto cU
	}
	jF = *(*int32)(unsafe.Add(a, uint32(av+16)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = bJ
	fc = c0
	fd = 1
cV:
	*(*int32)(unsafe.Add(a, uint32(av+12))) = fd
	if a4 < 0 {
		goto cW
	}
cX:
	fe = av
	goto w
cU:
	fb = c0&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(av))) = fb
	fc = fb
	fd = bJ
	goto cV
cW:
	*(*int32)(unsafe.Add(a, uint32(av))) = fc & -8193
	goto cX
au:
	fh = *(*int32)(unsafe.Add(a, uint32(c)+204))
	aE = bH + s
	bK = base.B2i32(fh&1 == 0)
	a5 = fh
	t = r & 63
	goto av
aw:
	if bK != 0 {
		fv = bK
		L = a5
		bl = ab
		goto aA
	}
	cC = base.I64_extend_i32_s(a5>>1) * 97
	fi = base.B2i32(2147483647 < uint64(cC+1073741824))
	if fi != 0 {
		bL = fi
		bk = cC
		goto ax
	}
	fj = 1
	fk = base.I32_wrap_i64(cC) << (uint(fj) % 32)
	bR = fk
	E = fk | fj
	an = cC
	goto h
ay:
	fl = 0
	jT = m.G1
	if jT == 2 {
		goto cY
	}
	aA = bk
	fm = fl
	hF = 0
cZ:
	jZ = m.G1
	if jZ == 2 {
		goto c0
	}
	fn = fl
c1:
	j6 = m.G1
	if j6 == 0 {
		goto c2
	}
	bM = fm
	am = hF
c3:
	j8 = m.G1
	fp = 0
	if base.B2i32(j8 == fp)|base.B2i32(fn == fp) != 0 {
		goto c4
	}
	T = bM
c5:
	kb = m.G1
	if kb == 0 {
		goto c6
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	kn = m.G1
	if kn == 1 {
		f = d
		g = ae
		h = aE
		i = bL
		j = u
		k = a5
		l = t
		n = r
		o = s
		q = bk
		p = 6
		goto a
	}
	c5 = c4
	goto az
cY:
	jU = m.G2
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(jU))) = jW - 20
	jX = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(jX)))
	qa = *(*int64)(unsafe.Add(a, uint32(c2)))
	qb = *(*int64)(unsafe.Add(a, uint32(c2)+12))
	jY = *(*int32)(unsafe.Add(a, uint32(c2)+8))
	aA = qa
	fm = jY
	hF = qb
	goto cZ
c7:
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = 0
	kg = m.G2
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = ki + 4
	kj = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int64)(unsafe.Add(a, uint32(c3))) = aA
	*(*int32)(unsafe.Add(a, uint32(c3)+8)) = bM
	*(*int64)(unsafe.Add(a, uint32(c3)+12)) = am
	kk = m.G2
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = km + 20
	c4 = 0
	goto p
c0:
	j0 = m.G2
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = j2 - 4
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	fn = j5
	goto c1
c2:
	if !(uint64(aA+1073741824) <= 2147483647) {
		hG = aA >> 63
		j7 = *(*int32)(unsafe.Add(a, _consts[64]))
		bM = j7
		am = hG ^ aA - hG
		goto c3
	}
	fo = 1
	c4 = base.I32_wrap_i64(aA)<<(uint(fo)%32) | fo
	goto p
c4:
	fq = 1
	m.StepsLeft = b - 1
	j9 = Fn3252(m, bM, 2, fq)
	a = m.M
	b = m.StepsLeft
	ka = m.G1
	if ka == fq {
		goto c7
	}
	T = j9
	goto c5
c6:
	fr = *(*int32)(unsafe.Add(a, uint32(T)))
	if fr&16384 != 0 {
		goto c8
	}
	kc = *(*int32)(unsafe.Add(a, uint32(T+16)))
	*(*int64)(unsafe.Add(a, uint32(kc))) = am
	if 4294967296 <= uint64(am) {
		goto c9
	}
	fu = base.B2i32(base.I32_wrap_i64(am) != 0)
da:
	*(*int32)(unsafe.Add(a, uint32(T+12))) = fu
db:
	if aA < 0 {
		goto dc
	}
dd:
	c4 = T
	goto p
c8:
	*(*int64)(unsafe.Add(a, uint32(T+12))) = am
	if base.I32_wrap_i64(am) != 0 {
		goto de
	}
	fs = 0
df:
	if 4294967296 <= uint64(am) {
		goto dg
	}
	ft = fs
dh:
	*(*int32)(unsafe.Add(a, uint32(T))) = fr&-16744449 | ft
	goto db
de:
	fs = 32768
	goto df
dg:
	ft = 65536
	goto dh
c9:
	fu = 2
	goto da
dc:
	kd = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = kd & -8193
	goto dd
aB:
	bN = fv
	goto aC
aD:
	if bN != 0 {
		bP = bN
		aF = L
		goto i
	}
	fw = L & 2
	if fw != 0 {
		bP = fw
		aF = L
		goto i
	}
	fx = *(*int32)(unsafe.Add(a, uint32(L)))
	fy = base.B2i32(fx&31 != 10)
	if fx&31 != 10 {
		bP = fy
		aF = L
		goto i
	}
	bO = fy
	goto aE
aF:
	m.StepsLeft = b - 1
	ks = Fn3315(m, L, 195)
	a = m.M
	b = m.StepsLeft
	kt = m.G1
	if kt == 1 {
		f = d
		g = ae
		h = aE
		i = bO
		j = u
		k = L
		l = t
		n = r
		o = s
		q = bl
		p = 7
		goto a
	}
	c6 = ks
	goto aG
aH:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 195
	bQ = c + 128
	goto aI
aJ:
	fz = 1
	m.StepsLeft = b - 1
	kx = Fn8625(m, aF, 42, fz, bQ)
	a = m.M
	b = m.StepsLeft
	ky = m.G1
	if ky == fz {
		f = d
		g = ae
		h = aE
		i = bQ
		j = u
		k = aF
		l = t
		n = r
		o = s
		q = bl
		p = 8
		goto a
	}
	fA = kx
	goto aK
aL:
	aG = aE + t
	bS = base.B2i32(ae&E&1 == 0)
	goto aM
aN:
	if bS != 0 {
		N = ae
		fP = bS
		goto aR
	}
	fB = 1
	c7 = ae>>(uint(fB)%32) + E>>(uint(fB)%32)
	fC = 0
	fD = base.B2i32(c7+1073741824 < fC)
	if fD != fC {
		bT = c7
		bU = fD
		goto aO
	}
	fE = 1
	fF = c7 << (uint(fE) % 32)
	O = fF | fE
	af = fF
	goto j
aP:
	c8 = 0
	kC = m.G1
	if kC == 2 {
		goto di
	}
	a6 = bT
	fG = c8
	fH = c8
dj:
	kK = m.G1
	if kK == 2 {
		goto dk
	}
	fI = c8
dl:
	kR = m.G1
	if kR == 0 {
		goto dm
	}
	bV = fG
	bW = fH
dn:
	kT = m.G1
	fK = 0
	if base.B2i32(kT == fK)|base.B2i32(fI == fK) != 0 {
		goto do
	}
	aw = bV
dp:
	kW = m.G1
	if kW == 0 {
		goto dq
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	k7 = m.G1
	if k7 == 1 {
		f = d
		g = bT
		h = aG
		i = bU
		j = u
		k = E
		l = t
		n = r
		o = s
		q = an
		p = 9
		goto a
	}
	dd = fO
	goto aQ
di:
	kD = m.G2
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = kF - 12
	kG = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(kG)))
	kH = *(*int32)(unsafe.Add(a, uint32(c9)))
	kI = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	kJ = *(*int32)(unsafe.Add(a, uint32(c9)+8))
	a6 = kH
	fG = kI
	fH = kJ
	goto dj
dr:
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kZ))) = 0
	k0 = m.G2
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = k2 + 4
	k3 = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = a6
	*(*int32)(unsafe.Add(a, uint32(dc)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(dc)+8)) = bW
	k4 = m.G2
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = k6 + 12
	fO = 0
	goto x
dk:
	kL = m.G2
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	*(*int32)(unsafe.Add(a, uint32(kL))) = kN - 4
	kO = m.G2
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	fI = kQ
	goto dl
dm:
	fJ = a6 >> 31
	kS = *(*int32)(unsafe.Add(a, _consts[64]))
	bV = kS
	bW = fJ ^ a6 - fJ
	goto dn
do:
	da = 1
	m.StepsLeft = b - 1
	kU = Fn3252(m, bV, da, da)
	a = m.M
	b = m.StepsLeft
	kV = m.G1
	if kV == da {
		goto dr
	}
	aw = kU
	goto dp
dq:
	db = *(*int32)(unsafe.Add(a, uint32(aw)))
	if db&16384 != 0 {
		goto ds
	}
	kX = *(*int32)(unsafe.Add(a, uint32(aw+16)))
	*(*int32)(unsafe.Add(a, uint32(kX))) = bW
	fM = db
	fN = 1
dt:
	*(*int32)(unsafe.Add(a, uint32(aw+12))) = fN
	if a6 < 0 {
		goto du
	}
dv:
	fO = aw
	goto x
ds:
	fL = db&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(aw))) = fL
	fM = fL
	fN = bW
	goto dt
du:
	*(*int32)(unsafe.Add(a, uint32(aw))) = fM & -8193
	goto dv
aS:
	bX = fP
	goto aT
aU:
	if bX != 0 {
		aH = N
		bZ = bX
		goto k
	}
	fQ = N & 3
	if fQ != 0 {
		aH = N
		bZ = fQ
		goto k
	}
	fR = *(*int32)(unsafe.Add(a, uint32(N)))
	fS = base.B2i32(fR&31 != 10)
	if fR&31 != 10 {
		aH = N
		bZ = fS
		goto k
	}
	bY = fS
	goto aV
aW:
	m.StepsLeft = b - 1
	lc = Fn3309(m, N, E)
	a = m.M
	b = m.StepsLeft
	ld = m.G1
	if ld == 1 {
		f = d
		g = N
		h = aG
		i = bY
		j = u
		k = E
		l = t
		n = r
		o = s
		q = an
		p = 10
		goto a
	}
	de = lc
	goto aX
aY:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = E
	b0 = c + 112
	goto aZ
a0:
	fT = 1
	m.StepsLeft = b - 1
	lh = Fn8625(m, aH, 43, fT, b0)
	a = m.M
	b = m.StepsLeft
	li = m.G1
	if li == fT {
		f = d
		g = aH
		h = aG
		i = b0
		j = u
		k = E
		l = t
		n = r
		o = s
		q = an
		p = 11
		goto a
	}
	fU = lh
	goto a1
a2:
	fV = 1
	b1 = base.B2i32(u&fV == 0)
	aI = aG << (uint(fV) % 32)
	goto a3
a4:
	if b1 != 0 {
		f9 = b1
		P = u
		bn = an
		goto a8
	}
	cD = base.I64_extend_i32_s(u>>1) * 365
	fW = base.B2i32(2147483647 < uint64(cD+1073741824))
	if fW != 0 {
		b2 = fW
		bm = cD
		goto a5
	}
	fX = 1
	fY = base.I32_wrap_i64(cD) << (uint(fX) % 32)
	b8 = fY
	F = fY | fX
	aC = cD
	goto l
a6:
	fZ = 0
	lm = m.G1
	if lm == 2 {
		goto dw
	}
	aB = bm
	f0 = fZ
	hH = 0
dx:
	ls = m.G1
	if ls == 2 {
		goto dy
	}
	f1 = fZ
dz:
	lz = m.G1
	if lz == 0 {
		goto dA
	}
	b3 = f0
	ao = hH
dB:
	lB = m.G1
	f3 = 0
	if base.B2i32(lB == f3)|base.B2i32(f1 == f3) != 0 {
		goto dC
	}
	U = b3
dD:
	lE = m.G1
	if lE == 0 {
		goto dE
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	lQ = m.G1
	if lQ == 1 {
		f = d
		g = O
		h = b2
		i = af
		j = u
		k = aI
		l = t
		n = r
		o = s
		q = bm
		p = 12
		goto a
	}
	di = dh
	goto a7
dw:
	ln = m.G2
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = lp - 20
	lq = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(lq)))
	qc = *(*int64)(unsafe.Add(a, uint32(df)))
	qd = *(*int64)(unsafe.Add(a, uint32(df)+12))
	lr = *(*int32)(unsafe.Add(a, uint32(df)+8))
	aB = qc
	f0 = lr
	hH = qd
	goto dx
dF:
	lH = m.G2
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	*(*int32)(unsafe.Add(a, uint32(lI))) = 0
	lJ = m.G2
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lJ))) = lL + 4
	lM = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int64)(unsafe.Add(a, uint32(dg))) = aB
	*(*int32)(unsafe.Add(a, uint32(dg)+8)) = b3
	*(*int64)(unsafe.Add(a, uint32(dg)+12)) = ao
	lN = m.G2
	lO = m.G2
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	*(*int32)(unsafe.Add(a, uint32(lN))) = lP + 20
	dh = 0
	goto q
dy:
	lt = m.G2
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lt))) = lv - 4
	lw = m.G2
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	f1 = ly
	goto dz
dA:
	if !(uint64(aB+1073741824) <= 2147483647) {
		hI = aB >> 63
		lA = *(*int32)(unsafe.Add(a, _consts[64]))
		b3 = lA
		ao = hI ^ aB - hI
		goto dB
	}
	f2 = 1
	dh = base.I32_wrap_i64(aB)<<(uint(f2)%32) | f2
	goto q
dC:
	f4 = 1
	m.StepsLeft = b - 1
	lC = Fn3252(m, b3, 2, f4)
	a = m.M
	b = m.StepsLeft
	lD = m.G1
	if lD == f4 {
		goto dF
	}
	U = lC
	goto dD
dE:
	f5 = *(*int32)(unsafe.Add(a, uint32(U)))
	if f5&16384 != 0 {
		goto dG
	}
	lF = *(*int32)(unsafe.Add(a, uint32(U+16)))
	*(*int64)(unsafe.Add(a, uint32(lF))) = ao
	if 4294967296 <= uint64(ao) {
		goto dH
	}
	f8 = base.B2i32(base.I32_wrap_i64(ao) != 0)
dI:
	*(*int32)(unsafe.Add(a, uint32(U+12))) = f8
dJ:
	if aB < 0 {
		goto dK
	}
dL:
	dh = U
	goto q
dG:
	*(*int64)(unsafe.Add(a, uint32(U+12))) = ao
	if base.I32_wrap_i64(ao) != 0 {
		goto dM
	}
	f6 = 0
dN:
	if 4294967296 <= uint64(ao) {
		goto dO
	}
	f7 = f6
dP:
	*(*int32)(unsafe.Add(a, uint32(U))) = f5&-16744449 | f7
	goto dJ
dM:
	f6 = 32768
	goto dN
dO:
	f7 = 65536
	goto dP
dH:
	f8 = 2
	goto dI
dK:
	lG = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = lG & -8193
	goto dL
a9:
	b4 = f9
	goto ba
bb:
	if b4 != 0 {
		b6 = b4
		aJ = P
		goto m
	}
	ga = P & 2
	if ga != 0 {
		b6 = ga
		aJ = P
		goto m
	}
	gb = *(*int32)(unsafe.Add(a, uint32(P)))
	gc = base.B2i32(gb&31 != 10)
	if gb&31 != 10 {
		b6 = gc
		aJ = P
		goto m
	}
	b5 = gc
	goto bc
bd:
	m.StepsLeft = b - 1
	lV = Fn3315(m, P, 731)
	a = m.M
	b = m.StepsLeft
	lW = m.G1
	if lW == 1 {
		f = d
		g = O
		h = b5
		i = af
		j = P
		k = aI
		l = t
		n = r
		o = s
		q = bn
		p = 13
		goto a
	}
	dj = lV
	goto be
bf:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 731
	b7 = c + 96
	goto bg
bh:
	gd = 1
	m.StepsLeft = b - 1
	l2 = Fn8625(m, aJ, 42, gd, b7)
	a = m.M
	b = m.StepsLeft
	l3 = m.G1
	if l3 == gd {
		f = d
		g = O
		h = b7
		i = af
		j = aJ
		k = aI
		l = t
		n = r
		o = s
		q = bn
		p = 14
		goto a
	}
	ge = l2
	goto bi
bj:
	gf = 1
	b9 = base.B2i32(O&F&gf == 0)
	w = aI | gf
	goto bk
bl:
	if b9 != 0 {
		Q = O
		gv = b9
		a8 = af
		goto bp
	}
	gg = 1
	dk = O >> (uint(gg) % 32)
	dl = dk + F>>(uint(gg)%32)
	gh = 0
	gi = base.B2i32(dl+1073741824 < gh)
	if gi != gh {
		ca = dl
		cb = gi
		cc = dk
		goto bm
	}
	gj = 1
	gk = dl << (uint(gj) % 32)
	x = gk | gj
	cj = gk
	ck = dk
	goto n
bn:
	dm = 0
	l7 = m.G1
	if l7 == 2 {
		goto dQ
	}
	a7 = ca
	gl = dm
	gm = dm
dR:
	mf = m.G1
	if mf == 2 {
		goto dS
	}
	gn = dm
dT:
	mm = m.G1
	if mm == 0 {
		goto dU
	}
	cd = gl
	ce = gm
dV:
	mo = m.G1
	gq = 0
	if base.B2i32(mo == gq)|base.B2i32(gn == gq) != 0 {
		goto dW
	}
	ax = cd
dX:
	mr = m.G1
	if mr == 0 {
		goto dY
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	mC = m.G1
	if mC == 1 {
		f = d
		g = ca
		h = cb
		i = cc
		j = F
		k = w
		l = t
		n = r
		o = s
		q = aC
		p = 15
		goto a
	}
	dr = gu
	goto bo
dQ:
	l8 = m.G2
	l9 = m.G2
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	*(*int32)(unsafe.Add(a, uint32(l8))) = ma - 12
	mb = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(mb)))
	mc = *(*int32)(unsafe.Add(a, uint32(dn)))
	md = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	me = *(*int32)(unsafe.Add(a, uint32(dn)+8))
	a7 = mc
	gl = md
	gm = me
	goto dR
dZ:
	mt = m.G2
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	*(*int32)(unsafe.Add(a, uint32(mu))) = 0
	mv = m.G2
	mw = m.G2
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	*(*int32)(unsafe.Add(a, uint32(mv))) = mx + 4
	my = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(my)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = a7
	*(*int32)(unsafe.Add(a, uint32(dq)+4)) = cd
	*(*int32)(unsafe.Add(a, uint32(dq)+8)) = ce
	mz = m.G2
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	*(*int32)(unsafe.Add(a, uint32(mz))) = mB + 12
	gu = 0
	goto y
dS:
	mg = m.G2
	mh = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	*(*int32)(unsafe.Add(a, uint32(mg))) = mi - 4
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	gn = ml
	goto dT
dU:
	gp = a7 >> 31
	mn = *(*int32)(unsafe.Add(a, _consts[64]))
	cd = mn
	ce = gp ^ a7 - gp
	goto dV
dW:
	do = 1
	m.StepsLeft = b - 1
	mp = Fn3252(m, cd, do, do)
	a = m.M
	b = m.StepsLeft
	mq = m.G1
	if mq == do {
		goto dZ
	}
	ax = mp
	goto dX
dY:
	dp = *(*int32)(unsafe.Add(a, uint32(ax)))
	if dp&16384 != 0 {
		goto d0
	}
	ms = *(*int32)(unsafe.Add(a, uint32(ax+16)))
	*(*int32)(unsafe.Add(a, uint32(ms))) = ce
	gs = dp
	gt = 1
d1:
	*(*int32)(unsafe.Add(a, uint32(ax+12))) = gt
	if a7 < 0 {
		goto d2
	}
d3:
	gu = ax
	goto y
d0:
	gr = dp&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(ax))) = gr
	gs = gr
	gt = ce
	goto d1
d2:
	*(*int32)(unsafe.Add(a, uint32(ax))) = gs & -8193
	goto d3
bq:
	cf = gv
	goto br
bs:
	if cf != 0 {
		aK = Q
		ch = cf
		goto o
	}
	gw = Q & 3
	if gw != 0 {
		aK = Q
		ch = gw
		goto o
	}
	gx = *(*int32)(unsafe.Add(a, uint32(Q)))
	gy = base.B2i32(gx&31 != 10)
	if gx&31 != 10 {
		aK = Q
		ch = gy
		goto o
	}
	cg = gy
	goto bt
bu:
	m.StepsLeft = b - 1
	mH = Fn3309(m, Q, F)
	a = m.M
	b = m.StepsLeft
	mI = m.G1
	if mI == 1 {
		f = d
		g = Q
		h = cg
		i = a8
		j = F
		k = w
		l = t
		n = r
		o = s
		q = aC
		p = 16
		goto a
	}
	ds = mH
	goto bv
bw:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = F
	ci = c + 80
	goto bx
by:
	gz = 1
	m.StepsLeft = b - 1
	mM = Fn8625(m, aK, 43, gz, ci)
	a = m.M
	b = m.StepsLeft
	mN = m.G1
	if mN == gz {
		f = d
		g = aK
		h = ci
		i = a8
		j = F
		k = w
		l = t
		n = r
		o = s
		q = aC
		p = 17
		goto a
	}
	gA = mM
	goto bz
bA:
	hJ = 2000000001
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = hJ
	eq = base.I64_extend_i32_u(w)
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = eq
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = hJ
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = eq
	cl = c + 192
	aL = c + 72
	C = c - -64
	ac = eq
	goto bB
bC:
	m.StepsLeft = b - 1
	Fn8211(m, cl, aL, C)
	a = m.M
	b = m.StepsLeft
	mQ = m.G1
	if mQ == 1 {
		f = d
		g = x
		h = cl
		i = aL
		j = C
		k = w
		l = t
		n = r
		o = s
		q = ac
		p = 18
		goto a
	}
	goto bD
bE:
	dt = cl
	goto bF
bG:
	if dt != 0 {
		y = x
		goto r
	}
	if x&3 != 0 {
		y = x
		goto r
	}
	mT = *(*int32)(unsafe.Add(a, uint32(x)))
	if mT&31 != 15 {
		y = x
		goto r
	}
	gB = *(*int32)(unsafe.Add(a, uint32(x+16)))
	mU = base.B2i32(gB != 3)
	if gB != 3 {
		R = x
		X = mU
		Y = C
		ad = ac
		goto b
	}
	mV = *(*int32)(unsafe.Add(a, uint32(x+12)))
	y = mV
r:
	gC = 0
	gD = base.B2i32(y&1 == gC)
	if gD == gC {
		goto d4
	}
	mW = base.B2i32(y == 0)
	if y == 0 {
		R = y
		X = mW
		Y = C
		ad = ac
		goto b
	}
	gE = y & 2
	if gE != 0 {
		R = y
		X = gE
		Y = C
		ad = ac
		goto b
	}
	gF = *(*int32)(unsafe.Add(a, uint32(y)))
	gG = base.B2i32(gF&31 != 10)
	if gF&31 != 10 {
		R = y
		X = gG
		Y = C
		ad = ac
		goto b
	}
	z = y
	du = gG
	goto bH
d4:
	bc = y
	bd = gD
	v = C
	ap = base.I64_extend_i32_s(y)
	goto d
bI:
	dv = 0
	mY = m.G1
	if mY == 2 {
		goto d5
	}
	cm = z
	aM = dv
	gH = dv
d6:
	m6 = m.G1
	if m6 == 2 {
		goto d7
	}
	gI = dv
d8:
	nd = m.G1
	if nd == 0 {
		goto d9
	}
	aN = gH
ea:
	nf = m.G1
	gK = 0
	if base.B2i32(nf == gK)|base.B2i32(gI == gK) != 0 {
		goto eb
	}
	ag = cm
ec:
	ni = m.G1
	if ni == 0 {
		goto ed
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	nw = m.G1
	if nw == 1 {
		f = d
		g = z
		h = du
		i = aL
		j = C
		k = w
		l = t
		n = r
		o = s
		q = ac
		p = 19
		goto a
	}
	co = gR
	goto bJ
d5:
	mZ = m.G2
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = m1 - 12
	m2 = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(m2)))
	m3 = *(*int32)(unsafe.Add(a, uint32(dw)))
	m4 = *(*int32)(unsafe.Add(a, uint32(dw)+8))
	m5 = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	cm = m3
	aM = m5
	gH = m4
	goto d6
ee:
	nn = m.G2
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	*(*int32)(unsafe.Add(a, uint32(no))) = 0
	np = m.G2
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(np))) = nr + 4
	ns = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(ns)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = cm
	*(*int32)(unsafe.Add(a, uint32(dC)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(dC)+8)) = aN
	nt = m.G2
	nu = m.G2
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	*(*int32)(unsafe.Add(a, uint32(nt))) = nv + 12
	gR = 0
	goto z
d7:
	m7 = m.G2
	m8 = m.G2
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	*(*int32)(unsafe.Add(a, uint32(m7))) = m9 - 4
	na = m.G2
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	gI = nc
	goto d8
d9:
	ne = m.G0
	gJ = ne - 16
	m.G0 = gJ
	aN = gJ
	goto ea
eb:
	m.StepsLeft = b - 1
	ng = Fn6098(m, cm)
	a = m.M
	b = m.StepsLeft
	nh = m.G1
	if nh == 1 {
		goto ee
	}
	ag = ng
	goto ec
ed:
	if ag&1 != 0 {
		goto ef
	}
	gM = *(*int32)(unsafe.Add(a, uint32(ag)))
	if gM&16384 == 0 {
		goto eg
	}
	dx = ag + 12
	gN = int32(uint32(gM)>>15) & 511
eh:
	cn = dx
	dy = gN<<2 + dx
ei:
	a9 = dy
	dz = cn - dy
ej:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(a9) <= uint32(cn) {
		goto ek
	}
	gO = 4
	gP = a9 - gO
	nl = *(*int32)(unsafe.Add(a, uint32(gP)))
	if nl == 0 {
		a9 = gP
		dz = dz + gO
		goto ej
	}
ek:
	if a9 == cn {
		goto el
	}
	nm = *(*int32)(unsafe.Add(a, uint32(a9-4)))
	gQ = base.I32_clz(nm)
	if aM != 0 {
		goto em
	}
en:
	dB = 0 - (dz + int32(uint32(gQ)>>3))
A:
	m.G0 = aN + 16
	gR = dB
	goto z
ef:
	gL = ag >> 31
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = ag>>1 ^ gL - gL
	cn = aN + 12
	dy = aN + 16
	goto ei
eg:
	nj = *(*int32)(unsafe.Add(a, uint32(ag+16)))
	nk = *(*int32)(unsafe.Add(a, uint32(ag+12)))
	dx = nj
	gN = nk
	goto eh
el:
	dA = 0
	if aM == dA {
		dB = dA
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = 0
	dB = dA
	goto A
em:
	*(*int32)(unsafe.Add(a, uint32(aM))) = gQ & 7
	goto en
bK:
	ny = base.B2i32(8 < uint32(co))
	if 8 < uint32(co) {
		R = z
		X = ny
		Y = C
		ad = ac
		goto b
	}
	cp = c + 216
	bo = 1
	goto bL
bM:
	ba = 0
	nA = m.G1
	if nA == 2 {
		goto eo
	}
	bb = z
	dD = cp
	dE = 1
	dF = 8
	dG = ba
	dH = 64
	gS = ba
	dI = ba
	dJ = ba
ep:
	nO = m.G1
	if nO == 2 {
		goto eq
	}
	dK = ba
er:
	nV = m.G1
	if nV == 0 {
		goto es
	}
	ah = gS
et:
	nX = m.G1
	gT = 0
	if base.B2i32(nX == gT)|base.B2i32(dK == gT) != 0 {
		goto eu
	}
	dM = bb
ev:
	n0 = m.G1
	if n0 == 0 {
		goto ew
	}
	cq = dM
	dT = dI
	dU = dJ
ex:
	n3 = m.G1
	if base.B2i32(n3 == 0)|base.B2i32(dK == 1) != 0 {
		goto ey
	}
	gY = cq
ez:
	n6 = m.G1
	if n6 == 0 {
		goto eA
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	og = m.G1
	if og == 1 {
		f = d
		g = z
		h = cp
		i = aL
		j = C
		k = w
		l = t
		n = r
		o = s
		q = bo
		p = 20
		goto a
	}
	G = g3
	goto bN
eo:
	nB = m.G2
	nC = m.G2
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	*(*int32)(unsafe.Add(a, uint32(nB))) = nD - 36
	nE = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(nE)))
	nF = *(*int32)(unsafe.Add(a, uint32(V)))
	nG = *(*int32)(unsafe.Add(a, uint32(V)+8))
	nH = *(*int32)(unsafe.Add(a, uint32(V)+12))
	nI = *(*int32)(unsafe.Add(a, uint32(V)+16))
	nJ = *(*int32)(unsafe.Add(a, uint32(V)+20))
	nK = *(*int32)(unsafe.Add(a, uint32(V)+24))
	nL = *(*int32)(unsafe.Add(a, uint32(V)+28))
	nM = *(*int32)(unsafe.Add(a, uint32(V)+32))
	nN = *(*int32)(unsafe.Add(a, uint32(V)+4))
	bb = nF
	dD = nN
	dE = nG
	dF = nH
	dG = nI
	dH = nJ
	gS = nK
	dI = nL
	dJ = nM
	goto ep
C:
	n7 = m.G2
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	*(*int32)(unsafe.Add(a, uint32(n8))) = g2
	n9 = m.G2
	oa = m.G2
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	*(*int32)(unsafe.Add(a, uint32(n9))) = ob + 4
	oc = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(oc)))
	*(*int32)(unsafe.Add(a, uint32(W))) = gZ
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = dD
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = dE
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = dF
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = dG
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = dH
	*(*int32)(unsafe.Add(a, uint32(W)+24)) = ah
	*(*int32)(unsafe.Add(a, uint32(W)+28)) = g0
	*(*int32)(unsafe.Add(a, uint32(W)+32)) = g1
	od = m.G2
	oe = m.G2
	of = *(*int32)(unsafe.Add(a, uint32(oe)))
	*(*int32)(unsafe.Add(a, uint32(od))) = of + 36
	g3 = 0
	goto B
eq:
	nP = m.G2
	nQ = m.G2
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	*(*int32)(unsafe.Add(a, uint32(nP))) = nR - 4
	nS = m.G2
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	dK = nU
	goto er
es:
	nW = m.G0
	dL = nW - 16
	m.G0 = dL
	*(*int32)(unsafe.Add(a, uint32(dL)+12)) = bb
	ah = dL
	goto et
eu:
	m.StepsLeft = b - 1
	nY = Fn6098(m, bb)
	a = m.M
	b = m.StepsLeft
	nZ = m.G1
	if nZ == 1 {
		gZ = bb
		g0 = dI
		g1 = dJ
		g2 = 0
		goto C
	}
	dM = nY
	goto ev
ew:
	gU = ah + 12
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = gU
	*(*int32)(unsafe.Add(a, uint32(gU))) = dM
	gV = 1
	ay = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if ay&gV != 0 {
		goto eB
	}
	dO = *(*int32)(unsafe.Add(a, uint32(ay)))
	if dO&8192 != 0 {
		goto eC
	}
	dP = -1
eD:
	if dO&16384 == 0 {
		goto eE
	}
	dQ = int32(uint32(dO)>>15) & 511
	dR = dP
	dS = ay + 12
D:
	cq = dS
	dT = dQ
	dU = dR
	goto ex
eB:
	gW = 1
	dN = ay >> 31
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = ay>>(uint(gW)%32) ^ dN - dN
	dQ = gV
	dR = dN | gW
	dS = ah + 8
	goto D
eC:
	dP = 1
	goto eD
eE:
	n1 = *(*int32)(unsafe.Add(a, uint32(ay+12)))
	n2 = *(*int32)(unsafe.Add(a, uint32(ay+16)))
	dQ = n1
	dR = dP
	dS = n2
	goto D
ey:
	m.StepsLeft = b - 1
	n4 = Fn3272(m, dU, cq, dT, dD, dE, dF, dG, dH)
	a = m.M
	b = m.StepsLeft
	gX = 1
	n5 = m.G1
	if n5 == gX {
		gZ = cq
		g0 = dT
		g1 = dU
		g2 = gX
		goto C
	}
	gY = n4
	goto ez
eA:
	m.G0 = ah + 16
	g3 = gY
	goto B
bO:
	g4 = G + 1
	switch g4 {
	case 0:
		goto eF
	case 1:
		bc = z
		bd = g4
		v = G
		ap = bo
		goto d
	default:
	}
	oi = base.B2i32(G != 1)
	if G != 1 {
		R = z
		X = oi
		Y = G
		ad = bo
		goto b
	}
	cF = *(*int64)(unsafe.Add(a, uint32(c)+216))
	g6 = base.B2i32(4611686018427387903 < uint64(cF))
	if 4611686018427387903 < uint64(cF) {
		R = z
		X = g6
		Y = G
		ad = cF
		goto b
	}
	hL = 1
	bc = z
	bd = g6
	v = G
	ap = cF<<(uint(hL)%64) | hL
	goto d
eF:
	cE = *(*int64)(unsafe.Add(a, uint32(c)+216))
	g5 = base.B2i32(4611686018427387904 < uint64(cE))
	if 4611686018427387904 < uint64(cE) {
		R = z
		X = g5
		Y = G
		ad = cE
		goto b
	}
	hK = 1
	bc = z
	bd = g5
	v = G
	ap = hK - cE<<(uint(hK)%64)
	goto d
bP:
	hM = ad
	goto bQ
bR:
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = ap
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = ap
	hN = 2000000001
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = hN
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = hN
	cr = c + 48
	cs = c + 176
	ct = c + 56
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn8211(m, cs, ct, cr)
	a = m.M
	b = m.StepsLeft
	om = m.G1
	if om == 1 {
		f = d
		g = cr
		h = cs
		i = ct
		j = v
		k = w
		l = t
		n = r
		o = s
		q = ap
		p = 21
		goto a
	}
	goto bU
bV:
	hO = 172801
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = hO
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(c)+176))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = hP
	be = c + 32
	cu = c + 184
	cv = c + 40
	er = hP
	goto bW
bX:
	m.StepsLeft = b - 1
	Fn8211(m, cu, cv, be)
	a = m.M
	b = m.StepsLeft
	op = m.G1
	if op == 1 {
		f = d
		g = be
		h = cu
		i = cv
		j = v
		k = w
		l = t
		n = r
		o = s
		q = er
		p = 22
		goto a
	}
	goto bY
bZ:
	qe = *(*int64)(unsafe.Add(a, uint32(c)+192))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = qe
	hQ = *(*int64)(unsafe.Add(a, uint32(c)+184))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = hQ
	aO = c + 24
	aP = c + 16
	S = hQ
	goto b0
b1:
	m.StepsLeft = b - 1
	Fn8212(m, aW, aO, aP)
	a = m.M
	b = m.StepsLeft
	os = m.G1
	if os == 1 {
		f = d
		g = be
		h = aO
		i = aP
		j = v
		k = w
		l = t
		n = r
		o = s
		q = S
		p = 23
		goto a
	}
	goto b2
b3:
	g7 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	dV = base.B2i32(g7 == 0)
	H = g7
	goto b4
b5:
	if dV != 0 {
		ai = H
		goto s
	}
	if H&3 != 0 {
		ai = H
		goto s
	}
	ov = *(*int32)(unsafe.Add(a, uint32(H)))
	if ov&31 != 15 {
		ai = H
		goto s
	}
	ow = *(*int32)(unsafe.Add(a, uint32(H+16)))
	g8 = base.B2i32(ow == 3)
	if g8 == 0 {
		goto eG
	}
	ox = *(*int32)(unsafe.Add(a, uint32(H+12)))
	ai = ox
s:
	g9 = 0
	ha = base.B2i32(ai&1 == g9)
	if ha == g9 {
		goto eH
	}
	cw = base.B2i32(ai == 0)
	A = ai
	goto b6
eG:
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = base.I64_extend_i32_u(H)
	aS = g8
	aT = H
	aU = v
	aV = S
	goto c
eH:
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = base.I64_extend_i32_s(ai)
	aS = ha
	aT = ai
	aU = v
	aV = S
	goto c
b7:
	if cw != 0 {
		bi = cw
		bj = v
		bp = S
		goto e
	}
	hb = A & 2
	if hb != 0 {
		bi = hb
		bj = v
		bp = S
		goto e
	}
	hc = *(*int32)(unsafe.Add(a, uint32(A)))
	hd = base.B2i32(hc&31 != 10)
	if hc&31 != 10 {
		bi = hd
		bj = v
		bp = S
		goto e
	}
	dW = hd
	goto b8
b9:
	dX = 0
	oA = m.G1
	if oA == 2 {
		goto eI
	}
	cx = A
	aQ = dX
	he = dX
eJ:
	oI = m.G1
	if oI == 2 {
		goto eK
	}
	hf = dX
eL:
	oP = m.G1
	if oP == 0 {
		goto eM
	}
	aR = he
eN:
	oR = m.G1
	hh = 0
	if base.B2i32(oR == hh)|base.B2i32(hf == hh) != 0 {
		goto eO
	}
	aj = cx
eP:
	oU = m.G1
	if oU == 0 {
		goto eQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	o8 = m.G1
	if o8 == 1 {
		f = dW
		g = A
		h = aO
		i = aP
		j = v
		k = w
		l = t
		n = r
		o = s
		q = S
		p = 24
		goto a
	}
	cz = ho
	goto ca
eI:
	oB = m.G2
	oC = m.G2
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	*(*int32)(unsafe.Add(a, uint32(oB))) = oD - 12
	oE = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(oE)))
	oF = *(*int32)(unsafe.Add(a, uint32(dY)))
	oG = *(*int32)(unsafe.Add(a, uint32(dY)+8))
	oH = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	cx = oF
	aQ = oH
	he = oG
	goto eJ
eR:
	oZ = m.G2
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	*(*int32)(unsafe.Add(a, uint32(o0))) = 0
	o1 = m.G2
	o2 = m.G2
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	*(*int32)(unsafe.Add(a, uint32(o1))) = o3 + 4
	o4 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(o4)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = cx
	*(*int32)(unsafe.Add(a, uint32(d4)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(d4)+8)) = aR
	o5 = m.G2
	o6 = m.G2
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	*(*int32)(unsafe.Add(a, uint32(o5))) = o7 + 12
	ho = 0
	goto E
eK:
	oJ = m.G2
	oK = m.G2
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	*(*int32)(unsafe.Add(a, uint32(oJ))) = oL - 4
	oM = m.G2
	oN = *(*int32)(unsafe.Add(a, uint32(oM)))
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	hf = oO
	goto eL
eM:
	oQ = m.G0
	hg = oQ - 16
	m.G0 = hg
	aR = hg
	goto eN
eO:
	m.StepsLeft = b - 1
	oS = Fn6098(m, cx)
	a = m.M
	b = m.StepsLeft
	oT = m.G1
	if oT == 1 {
		goto eR
	}
	aj = oS
	goto eP
eQ:
	if aj&1 != 0 {
		goto eS
	}
	hj = *(*int32)(unsafe.Add(a, uint32(aj)))
	if hj&16384 == 0 {
		goto eT
	}
	dZ = aj + 12
	hk = int32(uint32(hj)>>15) & 511
eU:
	cy = dZ
	d0 = hk<<2 + dZ
eV:
	bf = d0
	d1 = cy - d0
eW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bf) <= uint32(cy) {
		goto eX
	}
	hl = 4
	hm = bf - hl
	oX = *(*int32)(unsafe.Add(a, uint32(hm)))
	if oX == 0 {
		bf = hm
		d1 = d1 + hl
		goto eW
	}
eX:
	if bf == cy {
		goto eY
	}
	oY = *(*int32)(unsafe.Add(a, uint32(bf-4)))
	hn = base.I32_clz(oY)
	if aQ != 0 {
		goto eZ
	}
e0:
	d3 = 0 - (d1 + int32(uint32(hn)>>3))
F:
	m.G0 = aR + 16
	ho = d3
	goto E
eS:
	hi = aj >> 31
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = aj>>1 ^ hi - hi
	cy = aR + 12
	d0 = aR + 16
	goto eV
eT:
	oV = *(*int32)(unsafe.Add(a, uint32(aj+16)))
	oW = *(*int32)(unsafe.Add(a, uint32(aj+12)))
	dZ = oV
	hk = oW
	goto eU
eY:
	d2 = 0
	if aQ == d2 {
		d3 = d2
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 0
	d3 = d2
	goto F
eZ:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = hn & 7
	goto e0
cb:
	pa = base.B2i32(8 < uint32(cz))
	if 8 < uint32(cz) {
		bi = pa
		bj = v
		bp = S
		goto e
	}
	cA = c + 216
	cG = 1
	goto cc
cd:
	bg = 0
	pc = m.G1
	if pc == 2 {
		goto e1
	}
	bh = A
	d5 = cA
	d6 = 1
	d7 = 8
	d8 = bg
	d9 = 64
	hp = bg
	ea = bg
	eb = bg
e2:
	pq = m.G1
	if pq == 2 {
		goto e3
	}
	ec = bg
e4:
	px = m.G1
	if px == 0 {
		goto e5
	}
	ak = hp
e6:
	pz = m.G1
	hq = 0
	if base.B2i32(pz == hq)|base.B2i32(ec == hq) != 0 {
		goto e7
	}
	ee = bh
e8:
	pC = m.G1
	if pC == 0 {
		goto e9
	}
	cB = ee
	el = ea
	em = eb
fa:
	pF = m.G1
	if base.B2i32(pF == 0)|base.B2i32(ec == 1) != 0 {
		goto fb
	}
	hv = cB
fc:
	pI = m.G1
	if pI == 0 {
		goto fd
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	pS = m.G1
	if pS == 1 {
		f = cA
		g = A
		h = aO
		i = aP
		j = v
		k = w
		l = t
		n = r
		o = s
		q = cG
		p = 25
		goto a
	}
	al = hA
	goto ce
e1:
	pd = m.G2
	pe = m.G2
	pf = *(*int32)(unsafe.Add(a, uint32(pe)))
	*(*int32)(unsafe.Add(a, uint32(pd))) = pf - 36
	pg = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(pg)))
	ph = *(*int32)(unsafe.Add(a, uint32(Z)))
	pi = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	pj = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	pk = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	pl = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	pm = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	pn = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	po = *(*int32)(unsafe.Add(a, uint32(Z)+32))
	pp = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	bh = ph
	d5 = pp
	d6 = pi
	d7 = pj
	d8 = pk
	d9 = pl
	hp = pm
	ea = pn
	eb = po
	goto e2
H:
	pJ = m.G2
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)))
	*(*int32)(unsafe.Add(a, uint32(pK))) = hz
	pL = m.G2
	pM = m.G2
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	*(*int32)(unsafe.Add(a, uint32(pL))) = pN + 4
	pO = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(pO)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = hw
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = d5
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = d6
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = d7
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = d8
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = d9
	*(*int32)(unsafe.Add(a, uint32(aa)+24)) = ak
	*(*int32)(unsafe.Add(a, uint32(aa)+28)) = hx
	*(*int32)(unsafe.Add(a, uint32(aa)+32)) = hy
	pP = m.G2
	pQ = m.G2
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)))
	*(*int32)(unsafe.Add(a, uint32(pP))) = pR + 36
	hA = 0
	goto G
e3:
	pr = m.G2
	ps = m.G2
	pt = *(*int32)(unsafe.Add(a, uint32(ps)))
	*(*int32)(unsafe.Add(a, uint32(pr))) = pt - 4
	pu = m.G2
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	pw = *(*int32)(unsafe.Add(a, uint32(pv)))
	ec = pw
	goto e4
e5:
	py = m.G0
	ed = py - 16
	m.G0 = ed
	*(*int32)(unsafe.Add(a, uint32(ed)+12)) = bh
	ak = ed
	goto e6
e7:
	m.StepsLeft = b - 1
	pA = Fn6098(m, bh)
	a = m.M
	b = m.StepsLeft
	pB = m.G1
	if pB == 1 {
		hw = bh
		hx = ea
		hy = eb
		hz = 0
		goto H
	}
	ee = pA
	goto e8
e9:
	hr = ak + 12
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = hr
	*(*int32)(unsafe.Add(a, uint32(hr))) = ee
	hs = 1
	az = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if az&hs != 0 {
		goto fe
	}
	eg = *(*int32)(unsafe.Add(a, uint32(az)))
	if eg&8192 != 0 {
		goto ff
	}
	eh = -1
fg:
	if eg&16384 == 0 {
		goto fh
	}
	ei = int32(uint32(eg)>>15) & 511
	ej = eh
	ek = az + 12
I:
	cB = ek
	el = ei
	em = ej
	goto fa
fe:
	ht = 1
	ef = az >> 31
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = az>>(uint(ht)%32) ^ ef - ef
	ei = hs
	ej = ef | ht
	ek = ak + 8
	goto I
ff:
	eh = 1
	goto fg
fh:
	pD = *(*int32)(unsafe.Add(a, uint32(az+12)))
	pE = *(*int32)(unsafe.Add(a, uint32(az+16)))
	ei = pD
	ej = eh
	ek = pE
	goto I
fb:
	m.StepsLeft = b - 1
	pG = Fn3272(m, em, cB, el, d5, d6, d7, d8, d9)
	a = m.M
	b = m.StepsLeft
	hu = 1
	pH = m.G1
	if pH == hu {
		hw = cB
		hx = el
		hy = em
		hz = hu
		goto H
	}
	hv = pG
	goto fc
fd:
	m.G0 = ak + 16
	hA = hv
	goto G
cf:
	hB = al + 1
	switch hB {
	case 0:
		goto fi
	case 1:
		hE = hB
		es = cG
		goto J
	default:
	}
	pU = base.B2i32(al != 1)
	if al != 1 {
		en = pU
		goto t
	}
	cI = *(*int64)(unsafe.Add(a, uint32(c)+216))
	hD = base.B2i32(4611686018427387903 < uint64(cI))
	if 4611686018427387903 < uint64(cI) {
		en = hD
		goto t
	}
	hS = 1
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = cI<<(uint(hS)%64) | hS
	aS = hD
	aT = A
	aU = al
	aV = cI
	goto c
J:
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = es
	aS = hE
	aT = A
	aU = al
	aV = es
	goto c
t:
	hE = en
	es = base.I64_extend_i32_u(A)
	goto J
fi:
	cH = *(*int64)(unsafe.Add(a, uint32(c)+216))
	hC = base.B2i32(4611686018427387904 < uint64(cH))
	if 4611686018427387904 < uint64(cH) {
		en = hC
		goto t
	}
	hR = 1
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = hR - cH<<(uint(hR)%64)
	aS = hC
	aT = A
	aU = al
	aV = cH
	goto c
cg:
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = base.I64_extend_i32_u(A)
	goto ch
ci:
	qf = *(*int64)(unsafe.Add(a, uint32(aW)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = qf
	qg = *(*int64)(unsafe.Add(a, uint32(c)+160))
	*(*int64)(unsafe.Add(a, uint32(c))) = qg
	eo = c + 216
	ep = c + 8
	goto cj
ck:
	m.StepsLeft = b - 1
	Fn8212(m, eo, ep, c)
	a = m.M
	b = m.StepsLeft
	pY = m.G1
	if pY == 1 {
		f = eo
		g = aT
		h = ep
		i = aP
		j = aU
		k = w
		l = t
		n = r
		o = s
		q = aV
		p = 26
		goto a
	}
	goto cl
cm:
	qh = *(*int64)(unsafe.Add(a, uint32(c)+216))
	*(*int64)(unsafe.Add(a, uint32(aW))) = qh
	m.G0 = c + 224
	goto cn
}
func Fn8377(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, k7, k8, k9, la, lb, C, lc, ld, le, lf, lg, lh, li, lj, lk int32
	var ll, lm, ln, lo, aa, Y, d, dO, gC, K, L, aG, N, O, P, Q int32
	var R, lp, lq, lr, ls, lt, lu, lv, e, lw, lx, gD, c, ly, gE, bP int32
	var lz, lA, lB, lC, lD, bQ, lE, lF, lG, lH, ab, aH, bd, gF, lI, lJ int32
	var lK, lL, lM, lN, lO, dP, lP, aI, lQ, lR, gG, gH, gI, bR, bS, lS int32
	var dQ, gJ, lT, gK, lU, lV, lW, gL, lX, gM, bT, bU, lY, lZ, dR, l3 int32
	var gN, l4, l5, gO, gP, gQ, gR, l6, l7, l8, l9, ma, mb, bV, mc, md int32
	var me, gS, mf, bW, mg, bX, mh, mi, bY, mj, gT, mk, ml, mm, mn, mo int32
	var mp, mq, ac, mr, ms, mt, mu, mv, mw, mx, gU, my, gV, mz, mA, mB int32
	var gW, mC, mD, gX, gY, mE, mF, mG, mH, mI, mJ, gZ, mK, mL, mM, mN int32
	var mO, g0, g1, mP, u, mQ, g2, be, mR, bZ, mS, mT, mU, mV, mW, b0 int32
	var mX, mY, mZ, m0, ad, aJ, bf, g3, m1, m2, m3, m4, m5, m6, m7, dS int32
	var m8, aK, m9, na, g4, g5, g6, b1, b2, nb, dT, g7, nc, g8, nd, ne int32
	var nf, g9, ng, ha, b3, b4, nh, ni, dU, nj, hb, nk, nl, hc, hd, he int32
	var hf, nm, nn, no, np, nq, nr, b5, ns, nt, nu, hg, nv, b6, nw, hh int32
	var hi, hj, nx, hk, hl, dV, aL, ny, nz, nA, x, nB, hm, hn, dW, nC int32
	var dX, b7, dY, nD, nE, nF, dZ, nG, d0, ho, hp, hq, hr, w, y, z int32
	var hs, ht, bg, A, ae, G, v, nH, hu, hv, hw, nI, hx, b8, b9, nJ int32
	var hy, ca, nK, hz, nL, nM, nN, nO, nP, nQ, nR, af, nS, nT, nU, nV int32
	var nW, nX, nY, hA, nZ, hB, n0, n1, n2, hC, n3, n4, hD, hE, n5, n6 int32
	var n7, n8, n9, oa, hF, ob, oc, od, oe, of, hG, og, D, oh, cb, oi int32
	var hH, hI, d1, oj, d2, ok, hJ, cc, d3, ol, om, on, aM, oo, ap, op int32
	var hK, hL, oq, or, bh, hM, cd, ce, os, d4, ot, ou, ov, ow, ox, hN int32
	var oy, oz, cf, hO, oA, oB, oC, oD, oE, oF, oG, hP, oH, hQ, aq, hR int32
	var oI, oJ, oK, hS, oL, oM, d5, oN, hT, oO, oP, oQ, oR, oS, oT, oU int32
	var hU, oV, oW, oX, hV, oY, cg, oZ, hW, o0, o1, o2, o3, o4, hX, o5 int32
	var o6, ar, hY, o7, o8, o9, pa, pb, pc, pd, hZ, pe, pf, d6, pg, ph int32
	var d7, pi, h0, h1, pj, pk, h2, h3, pl, pm, pn, po, pp, pq, pr, h4 int32
	var ps, pt, pu, h5, pv, d8, pw, ch, ci, px, cj, py, pz, pA, pB, pC int32
	var d9, pD, pE, pF, bi, h6, h7, pG, pH, pI, pJ, pK, pL, pM, bj, pN int32
	var pO, h8, h9, as, ia, bk, pP, pQ, pR, ib, pS, pT, ea, pU, ck, pV int32
	var bl, pW, pX, ic, pY, cl, pZ, id, p0, cm, p1, p2, p3, eb, p4, ec int32
	var p5, p6, p7, cn, co, cp, p8, p9, qa, qb, qc, qd, ed, qe, qf, qg int32
	var ie, qh, ee, qi, ig, ef, qj, qk, ih, ag, ah, ql, ii, cq, qm, qn int32
	var qo, aN, qp, at, qq, ij, ik, qr, qs, bm, il, cr, cs, qt, eg, qu int32
	var qv, qw, qx, qy, im, qz, qA, ct, in, qB, qC, qD, qE, qF, qG, qH int32
	var io, qI, ip, au, iq, qJ, qK, qL, ir, qM, qN, eh, qO, is, qP, qQ int32
	var qR, qS, qT, qU, qV, it, qW, qX, qY, iu, qZ, cu, q0, iv, q1, q2 int32
	var q3, q4, q5, iw, q6, q7, av, ix, q8, q9, ra, rb, rc, rd, re, iy int32
	var rf, rg, ei, rh, ri, ej, rj, iz, iA, rk, rl, iB, iC, rm, rn, ro int32
	var rp, rq, rr, rs, iD, rt, ru, rv, iE, rw, ek, rx, bn, cv, ry, cw int32
	var rz, rA, rB, rC, rD, el, rE, rF, rG, bo, iF, iG, rH, rI, rJ, rK int32
	var rL, rM, rN, bp, rO, rP, iH, iI, aw, iJ, bq, rQ, rR, rS, iK, rT int32
	var rU, em, rV, cx, rW, br, rX, rY, iL, rZ, cy, r0, iM, r1, cz, r2 int32
	var r3, r4, en, r5, eo, r6, r7, r8, cA, cB, cC, r9, sa, sb, sc, sd int32
	var se, ep, sf, sg, sh, iN, si, eq, sj, iO, iP, cD, sk, iQ, sl, iR int32
	var iS, er, es, et, sm, eu, cE, sn, cF, so, sp, sq, sr, ss, ev, st int32
	var su, sv, bs, iT, iU, sw, sx, sy, sz, sA, sB, sC, bt, sD, sE, iV int32
	var iW, ax, iX, bu, sF, sG, sH, iY, sI, sJ, ew, sK, cG, sL, bv, sM int32
	var sN, iZ, sO, cH, sP, i0, sQ, cI, sR, sS, sT, ex, sU, ey, sV, sW int32
	var sX, cJ, cK, cL, sY, sZ, s0, s1, s2, s3, ez, s4, s5, s6, i1, s7 int32
	var i2, ay, eA, B, H, I, s8, s9, ta, E, ai, tb, i3, tc, td, te int32
	var cM, tf, i4, bw, tg, cN, th, ti, tj, tk, tl, bx, tm, tn, to, tp int32
	var tq, eB, cO, i5, eC, i6, tr, ts, tt, tu, tv, tw, tx, eD, ty, i7 int32
	var eE, eF, eG, tz, i8, tA, tB, aO, tC, i9, tD, tE, ja, eH, tF, jb int32
	var tG, tH, jc, jd, je, tI, tJ, tK, tL, tM, tN, by, tO, tP, tQ, jf int32
	var tR, cP, tS, tT, bz, tU, jg, tV, tW, tX, tY, tZ, eI, t0, t1, t2 int32
	var eJ, eK, jh, t3, t4, t5, t6, t7, t8, t9, eL, ua, ub, bA, uc, cQ int32
	var cR, ud, ji, ue, uf, jj, ug, cS, uh, eM, ui, uj, jk, uk, jl, jm int32
	var ul, um, un, uo, up, uq, eN, ur, us, ut, jn, uu, cT, uv, uw, ux int32
	var uy, uz, uA, uB, uC, eO, uD, uE, uF, uG, uH, uI, uJ, uK, jo, uL int32
	var uM, uN, uO, uP, uQ, uR, jp, uS, uT, uU, uV, uW, uX, uY, aj, bB int32
	var aP, uZ, cU, u0, u1, u2, cV, u3, jq, jr, js, jt, ju, u4, u5, u6 int32
	var u7, jv, jw, u8, u9, jx, jy, jz, jA, jB, jC, eP, eQ, eR, eS, eT int32
	var eU, eV, va, bC, jD, jE, eW, eX, eY, eZ, e0, cW, vb, vc, vd, jF int32
	var cX, e1, e2, aQ, az, e3, e4, e5, e6, S, e7, e8, e9, fa, ve, aR int32
	var aS, T, ak, U, V, W, X, vf, vg, vh, cY, vi, vj, vk, vl, vm int32
	var cZ, vn, vo, vp, vq, al, aT, bD, jG, vr, vs, vt, vu, vv, vw, vx int32
	var fb, vy, aU, vz, vA, jH, jI, jJ, c0, c1, vB, fc, jK, vC, jL, vD int32
	var vE, vF, jM, vG, jN, c2, c3, vH, vI, fd, vJ, jO, vK, vL, jP, jQ int32
	var jR, jS, vM, vN, vO, vP, vQ, vR, c4, vS, vT, vU, jT, vV, c5, vW int32
	var vX, vY, vZ, v0, c6, aV, am, an, v1, v2, v3, aA, v4, c7, v5, v6 int32
	var v7, v8, v9, c8, wa, wb, wc, wd, ao, aW, bE, jU, we, wf, wg, wh int32
	var wi, wj, wk, fe, wl, aX, wm, wn, jV, jW, jX, c9, da, wo, ff, jY int32
	var wp, jZ, wq, wr, ws, j0, wt, j1, db, dc, wu, wv, fg, ww, j2, wx int32
	var wy, j3, j4, j5, j6, wz, wA, wB, wC, wD, wE, dd, wF, wG, wH, j7 int32
	var wI, fh, wJ, aY, wK, bF, wL, j8, wM, aZ, wN, wO, wP, wQ, wR, a0 int32
	var wS, wT, wU, wV, wW, wX, Z, j9, fi, ka, kb, kc, wY, wZ, w0, w1 int32
	var w2, w3, w4, kd, w5, w6, w7, w8, ke, kf, w9, fj, kg, fk, xa, kh int32
	var ki, de, bG, fl, kj, xb, xc, xd, fm, xe, kk, xf, xg, xh, xi, fn int32
	var kl, xj, xk, xl, xm, xn, xo, xp, xq, xr, xs, a1, xt, xu, xv, xw int32
	var xx, xy, df, xz, xA, xB, dg, fo, xC, aB, km, bH, kn, dh, di, dj int32
	var dk, dl, dm, dn, xD, xE, xF, a2, a3, xG, xH, xI, ko, xJ, xK, xL int32
	var do, xM, kp, kq, xN, xO, fp, kr, fq, xP, xQ, dp, xR, xS, dq, xT int32
	var xU, xV, dr, xW, ks, kt, xX, xY, fr, ku, kv, xZ, kw, x0, kx, fs int32
	var ft, ky, x1, kz, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, x2, x3 int32
	var ds, x4, x5, x6, kA, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, x7 int32
	var x8, dt, x9, ya, yb, kB, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX int32
	var yc, yd, du, ye, yf, yg, fY, dv, aC, a4, aD, a5, a6, a7, a8, a9 int32
	var ba, yh, dw, yi, dx, yj, yk, yl, ym, yn, bI, yo, yp, yq, yr, ys int32
	var fZ, dy, kC, f0, kD, yt, yu, yv, yw, yx, yy, yz, f1, yA, kE, f2 int32
	var f3, f4, yB, kF, yC, yD, bb, yE, kG, yF, yG, kH, f5, yH, kI, yI int32
	var yJ, kJ, kK, kL, yK, yL, yM, yN, yO, yP, bJ, yQ, yR, yS, kM, yT int32
	var dz, yU, yV, bK, yW, kN, yX, yY, yZ, y0, y1, f6, y2, y3, y4, f7 int32
	var f8, kO, y5, y6, y7, y8, y9, za, zb, f9, zc, zd, bL, ze, dA, dB int32
	var zf, kP, zg, zh, kQ, zi, dC, zj, ga, zk, zl, kR, zm, kS, kT, zn int32
	var zo, zp, zq, zr, zs, gb, zt, zu, zv, kU, zw, dD, zx, zy, zz, zA int32
	var zB, zC, zD, zE, gc, zF, zG, zH, zI, zJ, zK, zL, zM, kV, zN, zO int32
	var zP, zQ, zR, zS, zT, kW, zU, zV, zW, zX, zY, zZ, z0, kX, gd, ge int32
	var gf, gg, gh, gi, gj, gk, gl, gm, z1, z2, dE, z3, z4, z5, gn, dF int32
	var gp, dG, aE, dH, gq, gr, gs, gt, gu, gv, gw, z6, kY, z7, z8, z9 int32
	var Aa, Ab, dI, Ac, Ad, Ae, Af, bc, gx, gy, gz, Ag, Ah, Ai, Aj, Ak int32
	var Al, Am, bM, An, kZ, Ao, Ap, aF, Aq, k0, Ar, As, k1, At, Au, k2 int32
	var Av, Aw, dJ, Ax, Ay, Az, k3, AA, dK, dL, dM, AB, AC, AD, AE, AF int32
	var AG, dN, AH, AI, AJ, k4, AK, gA, AL, AM, AN, AO, AP, AQ, AR, AS int32
	var AT, gB, AU, AV, AW, AX, AY, AZ, A0, A1, k5, A2, A3, A4, A5, A6 int32
	var A7, A8, k6, A9, Ba, Bb, Bc, Bd, Be, Bf, f, g, h, i, j, k int32
	var l, n, o, p, q, r, s, t, Bg, Bh, Bi, Bj, Bk, Bl, F, Bm int32
	var Bn, Bo int32
	var bN, bO int64
	J = 0
	k7 = m.G1
	if k7 == 2 {
		goto Z
	}
	aa = l0
	Y = l1
	d = l2
	dO = J
	gC = J
	K = J
	L = J
	aG = J
	N = J
	O = J
	P = J
	Q = J
	R = J
aa:
	lp = m.G1
	if lp == 2 {
		goto ab
	}
	e = J
ac:
	lw = m.G1
	if lw == 0 {
		goto ad
	}
	c = gC
ae:
	ly = m.G1
	gE = 0
	if base.B2i32(ly == gE)|base.B2i32(e == gE) != 0 {
		goto af
	}
	bW = dO
ag:
	mg = m.G1
	if mg == 0 {
		goto ah
	}
	bX = bW
ai:
	mh = m.G1
	if mh == 0 {
		goto aj
	}
	bY = bX
ak:
	mj = m.G1
	if base.B2i32(mj == 0)|base.B2i32(e == 1) != 0 {
		goto al
	}
	u = aG
am:
	mQ = m.G1
	if mQ == 0 {
		goto an
	}
	be = bY
ao:
	mR = m.G1
	if base.B2i32(mR == 0)|base.B2i32(e == 2) != 0 {
		goto ap
	}
	b6 = aa
aq:
	nw = m.G1
	if nw == 0 {
		goto ar
	}
	dV = b6
	aL = Y
as:
	ny = m.G1
	if base.B2i32(ny == 0)|base.B2i32(e == 3) != 0 {
		goto at
	}
	x = dV
au:
	nB = m.G1
	if nB == 0 {
		goto av
	}
	b7 = aL
	dY = be
aw:
	nD = m.G1
	if base.B2i32(nD == 0)|base.B2i32(e == 4) != 0 {
		goto ax
	}
	dZ = b7
ay:
	nG = m.G1
	if nG == 0 {
		goto az
	}
	ho = dZ
	hp = O
	hq = P
	hr = Q
	w = R
aA:
	y = x
	z = ho
	hs = dY
	ht = K
	bg = L
	A = N
	ae = hp
	G = hq
	v = hr
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nH = m.G1
	if nH == 0 {
		goto aC
	}
	b8 = hs
	b9 = ht
aD:
	nJ = m.G1
	if nJ == 0 {
		goto aE
	}
	ca = b8
aF:
	nK = m.G1
	if base.B2i32(nK == 0)|base.B2i32(e == 5) != 0 {
		goto aG
	}
	D = b9
aH:
	oh = m.G1
	if oh != 0 {
		goto aI
	}
	cb = base.B2i32(D == 2)
aJ:
	oi = m.G1
	if oi == 0 {
		goto aK
	}
	cc = cb
	d3 = bg
aL:
	ol = m.G1
	if base.B2i32(ol == 0)|base.B2i32(e == 6) != 0 {
		goto aM
	}
	aM = cc
aN:
	oo = m.G1
	if oo != 0 {
		goto aO
	}
	ap = base.B2i32(aM < 0)
aP:
	op = m.G1
	if op == 0 {
		goto aQ
	}
	cd = aM
	ce = ae
aR:
	os = m.G1
	if base.B2i32(os == 0)|base.B2i32(e == 7) != 0 {
		goto aS
	}
	cg = cd
aT:
	oZ = m.G1
	if base.B2i32(oZ == 0)|base.B2i32(e == 8) != 0 {
		goto aU
	}
	d8 = cg
aV:
	pw = m.G1
	if pw == 0 {
		goto aW
	}
	ch = d8
	ci = ce
aX:
	px = m.G1
	if base.B2i32(px == 0)|base.B2i32(e == 9) != 0 {
		goto aY
	}
	ee = ch
aZ:
	qi = m.G1
	if qi == 0 {
		ag = ee
		ah = ci
		goto a0
	}
	ig = ee
	ef = ci
a1:
	qj = m.G1
	if qj == 0 {
		goto a2
	}
	ih = ig
a3:
	ag = ih
	ah = ef
a0:
	ql = m.G1
	if ql == 0 {
		goto a4
	}
	cq = D
a5:
	qm = m.G1
	if base.B2i32(qm == 0)|base.B2i32(e == 10) != 0 {
		goto a6
	}
	aN = cq
a7:
	qp = m.G1
	if qp != 0 {
		goto a8
	}
	at = base.B2i32(aN < 0)
a9:
	qq = m.G1
	if qq == 0 {
		goto ba
	}
	cr = aN
	cs = G
bb:
	qt = m.G1
	if base.B2i32(qt == 0)|base.B2i32(e == 11) != 0 {
		goto bc
	}
	cu = cr
bd:
	q0 = m.G1
	if base.B2i32(q0 == 0)|base.B2i32(e == 12) != 0 {
		goto be
	}
	ek = cu
bf:
	rx = m.G1
	if rx == 0 {
		goto bg
	}
	bn = ek
	cv = cs
bh:
	ry = m.G1
	if base.B2i32(ry == 0)|base.B2i32(e == 13) != 0 {
		goto bi
	}
	eq = at
bj:
	sj = m.G1
	if sj == 0 {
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
	sk = m.G1
	if sk == 0 {
		goto bl
	}
	iR = ag
	iS = iO
	er = iP
	es = ah
	et = cD
bm:
	sm = m.G1
	if sm == 0 {
		goto bn
	}
	eu = iR
	cE = iS
bo:
	sn = m.G1
	if base.B2i32(sn == 0)|base.B2i32(e == 14) != 0 {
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
	s8 = m.G1
	if s8 == 0 {
		goto br
	}
	E = eA
	ai = A
bs:
	tb = m.G1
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
	uZ = m.G1
	if uZ == 0 {
		goto bx
	}
	cU = ai
by:
	u0 = m.G1
	if base.B2i32(u0 == 0)|base.B2i32(e == 19) != 0 {
		goto bz
	}
	cV = cU
bA:
	u3 = m.G1
	if u3 == 0 {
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
	va = m.G1
	if va == 0 {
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
	vb = m.G1
	if vb == 0 {
		goto bG
	}
	aQ = bC
	az = jD
	e3 = jE
	e4 = eW
	e5 = eX
	e6 = u
	S = eY
	e7 = eZ
	e8 = e0
	e9 = cW
	fa = w
k:
	ve = m.G1
	if ve == 0 {
		goto bH
	}
	aR = e3
	aS = e4
	T = e5
	ak = e6
	U = e7
	V = e8
	W = e9
	X = fa
bI:
	vf = m.G1
	if base.B2i32(vf == 0)|base.B2i32(e == 20) != 0 {
		goto bJ
	}
bK:
	vh = m.G1
	if base.B2i32(vh == 0)|base.B2i32(e == 21) != 0 {
		goto bL
	}
	c5 = aQ
bM:
	vW = m.G1
	if vW == 0 {
		goto bN
	}
	c6 = c5
	aV = az
	am = aR
	an = aS
bO:
	v1 = m.G1
	if base.B2i32(v1 == 0)|base.B2i32(e == 22) != 0 {
		goto bP
	}
	aA = c6
bQ:
	v4 = m.G1
	if base.B2i32(v4 == 0)|base.B2i32(e == 23) != 0 {
		goto bR
	}
	fh = ak
bS:
	wJ = m.G1
	if wJ != 0 {
		goto bT
	}
	aY = base.B2i32(fh == 0)
bU:
	wK = m.G1
	if wK == 0 {
		goto bV
	}
	bF = aV
bW:
	wL = m.G1
	if bF != 0 {
		goto bX
	}
	j8 = 1
bY:
	if j8 != 0 {
		goto bZ
	}
b0:
	xx = m.G1
	if xx == 0 {
		goto b1
	}
	df = aA
b2:
	xz = m.G1
	if base.B2i32(xz == 0)|base.B2i32(e == 25) != 0 {
		goto b3
	}
b4:
	xB = m.G1
	if xB == 0 {
		goto b5
	}
	dg = df
	fo = bF
b6:
	xC = m.G1
	if xC|dg == 0 {
		gn = dg
		dF = fo
		gp = d
		dG = am
		aE = c
		dH = an
		gq = T
		gr = aY
		gs = S
		gt = U
		gu = V
		gv = W
		gw = X
		goto b7
	}
	aB = dg
	km = fo
	bH = am
	kn = an
	dh = T
	di = aY
	dj = S
	dk = U
	dl = V
	dm = W
	dn = X
b8:
	xD = m.G1
	if xD == 0 {
		goto b9
	}
	a2 = km
	a3 = kn
ca:
	xG = m.G1
	if xG|a3 == 0 {
		goto cb
	}
	xI = m.G1
	if a2 != 0 {
		goto cc
	}
	ko = 1
cd:
	if ko != 0 {
		goto ce
	}
	fq = a2
cf:
	xP = m.G1
	if xP == 0 {
		goto cg
	}
	dp = bH
ch:
	xR = m.G1
	if xR == 0 {
		goto ci
	}
	dq = dp
cj:
	xT = m.G1
	if base.B2i32(xT == 0)|base.B2i32(e == 27) != 0 {
		goto ck
	}
	dr = dq
cl:
	xW = m.G1
	if xW == 0 {
		goto cm
	}
	ku = dr
cn:
	kv = ku
co:
	xZ = m.G1
	if xZ == 0 {
		goto cp
	}
	kx = a3
cq:
	fs = fq
	ft = kv
	ky = kx
cr:
	x1 = m.G1
	if x1 == 0 {
		goto cs
	}
	kz = aB
	fu = fs
	fv = ft
	fw = ky
	fx = dh
	fy = di
	fz = dj
	fA = dk
	fB = dl
	fC = dm
	fD = dn
ct:
	x2 = m.G1
	if x2 == 0 {
		goto cu
	}
	ds = kz
cv:
	x4 = m.G1
	if base.B2i32(x4 == 0)|base.B2i32(e == 28) != 0 {
		goto cw
	}
cx:
	x6 = m.G1
	if x6 == 0 {
		goto cy
	}
	kA = ds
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
	x7 = m.G1
	if x7 == 0 {
		goto cA
	}
	dt = kA
cB:
	x9 = m.G1
	if base.B2i32(x9 == 0)|base.B2i32(e == 29) != 0 {
		goto cC
	}
cD:
	yb = m.G1
	if yb == 0 {
		goto cE
	}
	kB = dt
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
	yc = m.G1
	if yc == 0 {
		goto cG
	}
	du = kB
cH:
	ye = m.G1
	if base.B2i32(ye == 0)|base.B2i32(e == 30) != 0 {
		goto cI
	}
cJ:
	yg = m.G1
	if yg == 0 {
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
	yh = m.G1
	if yh == 0 {
		goto cL
	}
	dw = fY
cM:
	yi = m.G1
	if base.B2i32(yi == 0)|base.B2i32(e == 31) != 0 {
		goto cN
	}
	dz = dw
cO:
	yU = m.G1
	if yU == 0 {
		goto cP
	}
	bK = dv
cQ:
	yW = m.G1
	if base.B2i32(yW == 0)|base.B2i32(e == 32) != 0 {
		goto cR
	}
	dD = dz
cS:
	zx = m.G1
	if base.B2i32(zx == 0)|base.B2i32(e == 33) != 0 {
		goto cT
	}
cU:
	z0 = m.G1
	if z0 == 0 {
		goto cV
	}
	kX = dD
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
	z1 = m.G1
	if z1 == 0 {
		goto cX
	}
	dE = kX
cY:
	z3 = m.G1
	if base.B2i32(z3 == 0)|base.B2i32(e == 34) != 0 {
		goto cZ
	}
c0:
	z5 = m.G1
	if z5 == 0 {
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
	z6 = m.G1
	if base.B2i32(z6 == 0)|base.B2i32(e == 35) != 0 {
		goto c2
	}
	gA = gn
c3:
	AL = m.G1
	if AL == 0 {
		goto c4
	}
c5:
	AM = m.G1
	if base.B2i32(AM == 0)|base.B2i32(e == 36) != 0 {
		goto c6
	}
c7:
	Bf = m.G1
	if Bf == 0 {
		goto c8
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	k8 = m.G2
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = la - 52
	lb = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(lb)))
	lc = *(*int32)(unsafe.Add(a, uint32(C)))
	ld = *(*int32)(unsafe.Add(a, uint32(C)+8))
	le = *(*int32)(unsafe.Add(a, uint32(C)+12))
	lf = *(*int32)(unsafe.Add(a, uint32(C)+16))
	lg = *(*int32)(unsafe.Add(a, uint32(C)+20))
	lh = *(*int32)(unsafe.Add(a, uint32(C)+24))
	li = *(*int32)(unsafe.Add(a, uint32(C)+28))
	lj = *(*int32)(unsafe.Add(a, uint32(C)+32))
	lk = *(*int32)(unsafe.Add(a, uint32(C)+36))
	ll = *(*int32)(unsafe.Add(a, uint32(C)+40))
	lm = *(*int32)(unsafe.Add(a, uint32(C)+44))
	ln = *(*int32)(unsafe.Add(a, uint32(C)+48))
	lo = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aa = lc
	Y = lo
	d = ld
	dO = le
	gC = lf
	K = lg
	L = lh
	aG = li
	N = lj
	O = lk
	P = ll
	Q = lm
	R = ln
	goto aa
a:
	Bg = m.G2
	Bh = *(*int32)(unsafe.Add(a, uint32(Bg)))
	*(*int32)(unsafe.Add(a, uint32(Bh))) = t
	Bi = m.G2
	Bj = m.G2
	Bk = *(*int32)(unsafe.Add(a, uint32(Bj)))
	*(*int32)(unsafe.Add(a, uint32(Bi))) = Bk + 4
	Bl = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(Bl)))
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
	Bm = m.G2
	Bn = m.G2
	Bo = *(*int32)(unsafe.Add(a, uint32(Bn)))
	*(*int32)(unsafe.Add(a, uint32(Bm))) = Bo + 52
	m.StepsLeft = b
	return 0
ab:
	lq = m.G2
	lr = m.G2
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(lq))) = ls - 4
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	e = lv
	goto ac
ad:
	lx = m.G0
	gD = lx - 80
	m.G0 = gD
	c = gD
	goto ae
af:
	bP = 0
	lz = m.G1
	if lz == 2 {
		goto c9
	}
	ab = d
	aH = 18087952
	bd = bP
	gF = bP
da:
	lI = m.G1
	if lI == 2 {
		goto db
	}
	dP = bP
dc:
	lP = m.G1
	if lP != 0 {
		goto dd
	}
	aI = base.B2i32(ab == 0)
de:
	lQ = m.G1
	if lQ == 0 {
		goto df
	}
	gI = bP
	bR = bd
	bS = aI
dg:
	lS = m.G1
	if lS == 0 {
		goto dh
	}
di:
	lT = m.G1
	gK = 0
	if base.B2i32(lT == gK)|base.B2i32(dP == gK) != 0 {
		goto dj
	}
dk:
	lV = m.G1
	if lV == 0 {
		goto dl
	}
dm:
	lW = m.G1
	if lW == 0 {
		goto dn
	}
	bT = bR
	bU = bS
f:
	lY = m.G1
	if lY == 0 {
		goto do
	}
	dR = aH
dp:
	l3 = m.G1
	if base.B2i32(l3 == 0)|base.B2i32(dP == 1) != 0 {
		goto dq
	}
dr:
	l5 = m.G1
	if l5 == 0 {
		goto ds
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	mf = m.G1
	if mf == 1 {
		f = aa
		g = Y
		h = d
		i = dO
		j = c
		k = K
		l = L
		n = aG
		o = N
		p = O
		q = P
		r = Q
		s = R
		t = 0
		goto a
	}
	bW = gS
	goto ag
c9:
	lA = m.G2
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = lC - 16
	lD = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(lD)))
	lE = *(*int32)(unsafe.Add(a, uint32(bQ)))
	lF = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	lG = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	lH = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	ab = lE
	aH = lF
	bd = lH
	gF = lG
	goto da
n:
	l6 = m.G2
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = gR
	l8 = m.G2
	l9 = m.G2
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	*(*int32)(unsafe.Add(a, uint32(l8))) = ma + 4
	mb = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(mb)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = ab
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = gO
	*(*int32)(unsafe.Add(a, uint32(bV)+8)) = gQ
	*(*int32)(unsafe.Add(a, uint32(bV)+12)) = gP
	mc = m.G2
	md = m.G2
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	*(*int32)(unsafe.Add(a, uint32(mc))) = me + 16
	gS = 0
	goto m
db:
	lJ = m.G2
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lJ))) = lL - 4
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	dP = lO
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
	lR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if lR&31 != 12 {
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
	Fn4019(m, bS, aH)
	a = m.M
	b = m.StepsLeft
	lU = m.G1
	if lU == 1 {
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
	lX = *(*int32)(unsafe.Add(a, uint32(gL)))
	gM = lX
dv:
	gS = gM
	goto m
du:
	gM = gL
	goto dv
do:
	lZ = *(*int32)(unsafe.Add(a, uint32(aH)))
	dR = lZ
	goto dp
dq:
	m.StepsLeft = b - 1
	Fn4020(m, ab, dR)
	a = m.M
	b = m.StepsLeft
	gN = 1
	l4 = m.G1
	if l4 == gN {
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
		kz = aa
		fu = Y
		fv = bW
		fw = K
		fx = L
		fy = aG
		fz = N
		fA = O
		fB = P
		fC = Q
		fD = R
		goto ct
	}
	bX = base.B2i32(aa != 1)
	goto ai
aj:
	if bX != 0 {
		aQ = aa
		az = Y
		e3 = bX
		e4 = K
		e5 = L
		e6 = aG
		S = N
		e7 = O
		e8 = P
		e9 = Q
		fa = R
		goto k
	}
	mi = *(*int32)(unsafe.Add(a, uint32(Y)))
	bY = mi
	goto ak
al:
	gT = 0
	mk = m.G1
	if mk == 2 {
		goto dw
	}
	ac = bY
dx:
	mr = m.G1
	if mr == 2 {
		goto dy
	}
	gU = gT
dz:
	my = m.G1
	if my != 0 {
		goto dA
	}
	gV = base.B2i32(ac == 0)
dB:
	mz = m.G1
	if mz == 0 {
		goto dC
	}
dD:
	mB = m.G1
	gW = 0
	if base.B2i32(mB == gW)|base.B2i32(gU == gW) != 0 {
		goto dE
	}
	gX = ac
dF:
	gY = gX
dG:
	mE = m.G1
	if mE == 0 {
		goto dH
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	g1 = 1
	mP = m.G1
	if mP == g1 {
		f = aa
		g = Y
		h = d
		i = bY
		j = c
		k = K
		l = L
		n = aG
		o = N
		p = O
		q = P
		r = Q
		s = R
		t = g1
		goto a
	}
	u = g0
	goto am
dw:
	ml = m.G2
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = mn - 4
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	ac = mq
	goto dx
dI:
	mF = m.G2
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	*(*int32)(unsafe.Add(a, uint32(mG))) = 0
	mH = m.G2
	mI = m.G2
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	gZ = 4
	*(*int32)(unsafe.Add(a, uint32(mH))) = mJ + gZ
	mK = m.G2
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	*(*int32)(unsafe.Add(a, uint32(mL))) = ac
	mM = m.G2
	mN = m.G2
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	*(*int32)(unsafe.Add(a, uint32(mM))) = mO + gZ
	g0 = 0
	goto o
dy:
	ms = m.G2
	mt = m.G2
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	*(*int32)(unsafe.Add(a, uint32(ms))) = mu - 4
	mv = m.G2
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	gU = mx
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
	mA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if mA&31 == 7 {
		gY = ac
		goto dG
	}
p:
	goto dD
dE:
	m.StepsLeft = b - 1
	mC = Fn6096(m, ac, 7, 16781400, 3361)
	a = m.M
	b = m.StepsLeft
	mD = m.G1
	if mD == 1 {
		goto dI
	}
	gX = mC
	goto dF
dH:
	g0 = gY
	goto o
an:
	g2 = base.B2i32(u == 2)
	if u == 2 {
		aQ = aa
		az = Y
		e3 = g2
		e4 = K
		e5 = L
		e6 = u
		S = N
		e7 = O
		e8 = P
		e9 = Q
		fa = R
		goto k
	}
	be = g2
	goto ao
ap:
	bZ = 0
	mS = m.G1
	if mS == 2 {
		goto dJ
	}
	ad = d
	aJ = 18087952
	bf = bZ
	g3 = bZ
dK:
	m1 = m.G1
	if m1 == 2 {
		goto dL
	}
	dS = bZ
dM:
	m8 = m.G1
	if m8 != 0 {
		goto dN
	}
	aK = base.B2i32(ad == 0)
dO:
	m9 = m.G1
	if m9 == 0 {
		goto dP
	}
	g6 = bZ
	b1 = bf
	b2 = aK
dQ:
	nb = m.G1
	if nb == 0 {
		goto dR
	}
dS:
	nc = m.G1
	g8 = 0
	if base.B2i32(nc == g8)|base.B2i32(dS == g8) != 0 {
		goto dT
	}
dU:
	ne = m.G1
	if ne == 0 {
		goto dV
	}
dW:
	nf = m.G1
	if nf == 0 {
		goto dX
	}
	b3 = b1
	b4 = b2
g:
	nh = m.G1
	if nh == 0 {
		goto dY
	}
	dU = aJ
dZ:
	nj = m.G1
	if base.B2i32(nj == 0)|base.B2i32(dS == 1) != 0 {
		goto d0
	}
d1:
	nl = m.G1
	if nl == 0 {
		goto d2
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	nv = m.G1
	if nv == 1 {
		f = aa
		g = Y
		h = d
		i = be
		j = c
		k = K
		l = L
		n = u
		o = N
		p = O
		q = P
		r = Q
		s = R
		t = 2
		goto a
	}
	b6 = hg
	goto aq
dJ:
	mT = m.G2
	mU = m.G2
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = mV - 16
	mW = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(mW)))
	mX = *(*int32)(unsafe.Add(a, uint32(b0)))
	mY = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	mZ = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	m0 = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	ad = mX
	aJ = mY
	bf = m0
	g3 = mZ
	goto dK
r:
	nm = m.G2
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	*(*int32)(unsafe.Add(a, uint32(nn))) = hf
	no = m.G2
	np = m.G2
	nq = *(*int32)(unsafe.Add(a, uint32(np)))
	*(*int32)(unsafe.Add(a, uint32(no))) = nq + 4
	nr = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(nr)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = ad
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = hc
	*(*int32)(unsafe.Add(a, uint32(b5)+8)) = he
	*(*int32)(unsafe.Add(a, uint32(b5)+12)) = hd
	ns = m.G2
	nt = m.G2
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	*(*int32)(unsafe.Add(a, uint32(ns))) = nu + 16
	hg = 0
	goto q
dL:
	m2 = m.G2
	m3 = m.G2
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	*(*int32)(unsafe.Add(a, uint32(m2))) = m4 - 4
	m5 = m.G2
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	dS = m7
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
	na = *(*int32)(unsafe.Add(a, uint32(ad)))
	if na&31 != 12 {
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
	Fn4019(m, b2, aJ)
	a = m.M
	b = m.StepsLeft
	nd = m.G1
	if nd == 1 {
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
	ng = *(*int32)(unsafe.Add(a, uint32(g9)))
	ha = ng
d5:
	hg = ha
	goto q
d4:
	ha = g9
	goto d5
dY:
	ni = *(*int32)(unsafe.Add(a, uint32(aJ)))
	dU = ni
	goto dZ
d0:
	m.StepsLeft = b - 1
	Fn4020(m, ad, dU)
	a = m.M
	b = m.StepsLeft
	hb = 1
	nk = m.G1
	if nk == hb {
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
		kA = b6
		fE = Y
		fF = be
		fG = K
		fH = L
		fI = u
		fJ = N
		fK = O
		fL = P
		fM = Q
		fN = R
		goto cz
	}
	hh = *(*int32)(unsafe.Add(a, uint32(u)))
	if hh&8192 != 0 {
		goto d6
	}
	hj = u + 12
	nx = *(*int32)(unsafe.Add(a, uint32(hj)))
	hk = hj
	hl = nx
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
	nz = Fn4592(m, 108)
	a = m.M
	b = m.StepsLeft
	nA = m.G1
	if nA == 1 {
		f = dV
		g = aL
		h = d
		i = be
		j = c
		k = K
		l = L
		n = u
		o = N
		p = O
		q = P
		r = Q
		s = R
		t = 3
		goto a
	}
	x = nz
	goto au
av:
	hm = 17013876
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
	nC = base.B2i32(dW < aL)
	if dW < aL {
		goto d8
	}
	dX = dW
d9:
	*(*int32)(unsafe.Add(a, uint32(x)+56)) = dX
	b7 = dX
	dY = nC
	goto aw
d8:
	dX = aL
	goto d9
ax:
	m.StepsLeft = b - 1
	nE = Fn4537(m, b7, 24)
	a = m.M
	b = m.StepsLeft
	nF = m.G1
	if nF == 1 {
		f = x
		g = b7
		h = d
		i = dY
		j = c
		k = K
		l = L
		n = u
		o = N
		p = O
		q = P
		r = Q
		s = R
		t = 4
		goto a
	}
	dZ = nE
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
	nI = *(*int32)(unsafe.Add(a, uint32(w)))
	hx = nI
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
	hy = Fn3087(m, u, z)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = hy
	ca = hy
	goto aF
aG:
	hz = 0
	nL = m.G1
	if nL == 2 {
		goto ec
	}
	af = ca
ed:
	nS = m.G1
	if nS == 2 {
		goto ee
	}
	hA = hz
ef:
	nZ = m.G1
	if nZ != 0 {
		goto eg
	}
	hB = base.B2i32(af == 0)
eh:
	n0 = m.G1
	if n0 == 0 {
		goto ei
	}
ej:
	n2 = m.G1
	hC = 0
	if base.B2i32(n2 == hC)|base.B2i32(hA == hC) != 0 {
		goto ek
	}
	hD = af
el:
	hE = hD
em:
	n5 = m.G1
	if n5 == 0 {
		goto en
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	og = m.G1
	if og == 1 {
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
	nM = m.G2
	nN = m.G2
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	*(*int32)(unsafe.Add(a, uint32(nM))) = nO - 4
	nP = m.G2
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	af = nR
	goto ed
eo:
	n6 = m.G2
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	*(*int32)(unsafe.Add(a, uint32(n7))) = 0
	n8 = m.G2
	n9 = m.G2
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	hF = 4
	*(*int32)(unsafe.Add(a, uint32(n8))) = oa + hF
	ob = m.G2
	oc = *(*int32)(unsafe.Add(a, uint32(ob)))
	*(*int32)(unsafe.Add(a, uint32(oc))) = af
	od = m.G2
	oe = m.G2
	of = *(*int32)(unsafe.Add(a, uint32(oe)))
	*(*int32)(unsafe.Add(a, uint32(od))) = of + hF
	hG = 0
	goto s
ee:
	nT = m.G2
	nU = m.G2
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	*(*int32)(unsafe.Add(a, uint32(nT))) = nV - 4
	nW = m.G2
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	nY = *(*int32)(unsafe.Add(a, uint32(nX)))
	hA = nY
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
	n1 = *(*int32)(unsafe.Add(a, uint32(af)))
	if n1&31 == 7 {
		hE = af
		goto em
	}
t:
	goto ej
ek:
	m.StepsLeft = b - 1
	n3 = Fn6096(m, af, 7, 16781400, 3361)
	a = m.M
	b = m.StepsLeft
	n4 = m.G1
	if n4 == 1 {
		goto eo
	}
	hD = n3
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
	oj = *(*int32)(unsafe.Add(a, uint32(D+12)))
	d2 = oj
eq:
	ok = base.B2i32(d2 != 2)
	if d2 != 2 {
		kB = y
		fO = z
		fP = ok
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
	hJ = Fn3087(m, D, 0)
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
	om = Fn3566(m, cc)
	a = m.M
	b = m.StepsLeft
	on = m.G1
	if on == 1 {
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
	aM = om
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
	oq = *(*int32)(unsafe.Add(a, _consts[69]))
	if oq <= hL {
		bh = 0
		goto u
	}
	or = *(*int32)(unsafe.Add(a, uint32(hL<<4)+uint32(_consts[70])))
	bh = or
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
	ot = m.G1
	if ot == 2 {
		goto et
	}
	cf = cd
	hO = d4
eu:
	oA = m.G1
	if oA == 2 {
		goto ev
	}
	hP = d4
ew:
	oH = m.G1
	if oH == 0 {
		goto ex
	}
	aq = hO
	hR = d4
ey:
	oI = m.G1
	if oI == 0 {
		goto ez
	}
eA:
	oK = m.G1
	hS = 0
	if base.B2i32(oK == hS)|base.B2i32(hP == hS) != 0 {
		goto eB
	}
	d5 = aq
eC:
	oN = m.G1
	if oN == 0 {
		goto eD
	}
eE:
	hT = d5
eF:
	oO = m.G1
	if oO == 0 {
		goto eG
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	oY = m.G1
	if oY == 1 {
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
	ou = m.G2
	ov = m.G2
	ow = *(*int32)(unsafe.Add(a, uint32(ov)))
	*(*int32)(unsafe.Add(a, uint32(ou))) = ow - 8
	ox = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(ox)))
	oy = *(*int32)(unsafe.Add(a, uint32(hN)))
	oz = *(*int32)(unsafe.Add(a, uint32(hN)+4))
	cf = oy
	hO = oz
	goto eu
eH:
	oP = m.G2
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	*(*int32)(unsafe.Add(a, uint32(oQ))) = 0
	oR = m.G2
	oS = m.G2
	oT = *(*int32)(unsafe.Add(a, uint32(oS)))
	*(*int32)(unsafe.Add(a, uint32(oR))) = oT + 4
	oU = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(oU)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = cf
	*(*int32)(unsafe.Add(a, uint32(hU)+4)) = aq
	oV = m.G2
	oW = m.G2
	oX = *(*int32)(unsafe.Add(a, uint32(oW)))
	*(*int32)(unsafe.Add(a, uint32(oV))) = oX + 8
	hV = 0
	goto v
ev:
	oB = m.G2
	oC = m.G2
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	*(*int32)(unsafe.Add(a, uint32(oB))) = oD - 4
	oE = m.G2
	oF = *(*int32)(unsafe.Add(a, uint32(oE)))
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	hP = oG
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
	oJ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if oJ&31 == 5 {
		hT = aq
		goto eF
	}
w:
	goto eA
eB:
	m.StepsLeft = b - 1
	oL = Fn6094(m, aq, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	oM = m.G1
	if oM == 1 {
		goto eH
	}
	d5 = oL
	goto eC
eD:
	*(*int32)(unsafe.Add(a, uint32(cf))) = d5
	goto eE
eG:
	hV = hT
	goto v
aU:
	hW = 0
	o0 = m.G1
	if o0 == 2 {
		goto eI
	}
	ar = cg
	hY = hW
eJ:
	o7 = m.G1
	if o7 == 2 {
		goto eK
	}
	hZ = hW
eL:
	pe = m.G1
	if pe == 0 {
		goto eM
	}
	d6 = hY
eN:
	pg = m.G1
	if pg == 0 {
		goto eO
	}
	d7 = d6
eP:
	pi = m.G1
	h0 = 0
	if base.B2i32(pi == h0)|base.B2i32(hZ == h0) != 0 {
		goto eQ
	}
	h2 = ar
eR:
	h3 = h2
eS:
	pl = m.G1
	if pl == 0 {
		goto eT
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	pv = m.G1
	if pv == 1 {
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
	o1 = m.G2
	o2 = m.G2
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	*(*int32)(unsafe.Add(a, uint32(o1))) = o3 - 8
	o4 = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(o4)))
	o5 = *(*int32)(unsafe.Add(a, uint32(hX)))
	o6 = *(*int32)(unsafe.Add(a, uint32(hX)+4))
	ar = o5
	hY = o6
	goto eJ
eU:
	pm = m.G2
	pn = *(*int32)(unsafe.Add(a, uint32(pm)))
	*(*int32)(unsafe.Add(a, uint32(pn))) = 0
	po = m.G2
	pp = m.G2
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	*(*int32)(unsafe.Add(a, uint32(po))) = pq + 4
	pr = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(pr)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = ar
	*(*int32)(unsafe.Add(a, uint32(h4)+4)) = d7
	ps = m.G2
	pt = m.G2
	pu = *(*int32)(unsafe.Add(a, uint32(pt)))
	*(*int32)(unsafe.Add(a, uint32(ps))) = pu + 8
	h5 = 0
	goto x
eK:
	o8 = m.G2
	o9 = m.G2
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	*(*int32)(unsafe.Add(a, uint32(o8))) = pa - 4
	pb = m.G2
	pc = *(*int32)(unsafe.Add(a, uint32(pb)))
	pd = *(*int32)(unsafe.Add(a, uint32(pc)))
	hZ = pd
	goto eL
eM:
	pf = *(*int32)(unsafe.Add(a, uint32(ar)))
	d6 = base.B2i32(pf&18432 == 2048)
	goto eN
eO:
	if d6 != 0 {
		h3 = ar
		goto eS
	}
	m.StepsLeft = b - 1
	ph = Fn6057(m, ar)
	a = m.M
	b = m.StepsLeft
	d7 = ph
	goto eP
eQ:
	h1 = 1
	m.StepsLeft = b - 1
	pj = Fn7532(m, d7, ar, h1)
	a = m.M
	b = m.StepsLeft
	pk = m.G1
	if pk == h1 {
		goto eU
	}
	h2 = pj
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
	py = m.G1
	if py == 2 {
		goto eV
	}
	bi = ch
	h6 = cj
	h7 = cj
eW:
	pG = m.G1
	if pG == 2 {
		goto eX
	}
	bj = cj
eY:
	pN = m.G1
	if pN == 0 {
		goto eZ
	}
	as = h6
	ia = cj
	bk = h7
e0:
	pP = m.G1
	if pP == 0 {
		goto e1
	}
e2:
	pR = m.G1
	ib = 0
	if base.B2i32(pR == ib)|base.B2i32(bj == ib) != 0 {
		goto e3
	}
	ea = as
e4:
	pU = m.G1
	if pU == 0 {
		goto e5
	}
e6:
	ck = ea
e7:
	pV = m.G1
	if pV != 0 {
		goto e8
	}
	bl = bk + 12
e9:
	pW = m.G1
	if base.B2i32(pW == 0)|base.B2i32(bj == 1) != 0 {
		goto fa
	}
	cl = ck
fb:
	pZ = m.G1
	if pZ == 0 {
		goto fc
	}
	cm = cl
fd:
	p1 = m.G1
	if base.B2i32(p1 == 0)|base.B2i32(bj == 2) != 0 {
		goto fe
	}
ff:
	p3 = m.G1
	if p3 == 0 {
		goto fg
	}
	eb = cm
fh:
	p4 = m.G1
	if p4 == 0 {
		goto fi
	}
	ec = eb
fj:
	p5 = m.G1
	if base.B2i32(p5 == 0)|base.B2i32(bj == 3) != 0 {
		goto fk
	}
fl:
	p7 = m.G1
	if p7 == 0 {
		goto fm
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	qh = m.G1
	if qh == 1 {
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
	pz = m.G2
	pA = m.G2
	pB = *(*int32)(unsafe.Add(a, uint32(pA)))
	*(*int32)(unsafe.Add(a, uint32(pz))) = pB - 12
	pC = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(pC)))
	pD = *(*int32)(unsafe.Add(a, uint32(d9)))
	pE = *(*int32)(unsafe.Add(a, uint32(d9)+4))
	pF = *(*int32)(unsafe.Add(a, uint32(d9)+8))
	bi = pD
	h6 = pE
	h7 = pF
	goto eW
b:
	p8 = m.G2
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)))
	*(*int32)(unsafe.Add(a, uint32(p9))) = cp
	qa = m.G2
	qb = m.G2
	qc = *(*int32)(unsafe.Add(a, uint32(qb)))
	*(*int32)(unsafe.Add(a, uint32(qa))) = qc + 4
	qd = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(qd)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = cn
	*(*int32)(unsafe.Add(a, uint32(ed)+4)) = co
	*(*int32)(unsafe.Add(a, uint32(ed)+8)) = bk
	qe = m.G2
	qf = m.G2
	qg = *(*int32)(unsafe.Add(a, uint32(qf)))
	*(*int32)(unsafe.Add(a, uint32(qe))) = qg + 12
	ie = 0
	goto y
eX:
	pH = m.G2
	pI = m.G2
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)))
	*(*int32)(unsafe.Add(a, uint32(pH))) = pJ - 4
	pK = m.G2
	pL = *(*int32)(unsafe.Add(a, uint32(pK)))
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	bj = pM
	goto eY
eZ:
	pO = m.G0
	h8 = pO - 16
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
	pQ = *(*int32)(unsafe.Add(a, uint32(as)))
	if pQ&31 == 5 {
		ck = as
		goto e7
	}
z:
	goto e2
e3:
	m.StepsLeft = b - 1
	pS = Fn6094(m, as, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	pT = m.G1
	if pT == 1 {
		cn = bi
		co = as
		cp = 0
		goto b
	}
	ea = pS
	goto e4
e5:
	*(*int32)(unsafe.Add(a, uint32(bi))) = ea
	goto e6
e8:
	bl = bi
	goto e9
fa:
	m.StepsLeft = b - 1
	pX = Fn7614(m, ck, bl)
	a = m.M
	b = m.StepsLeft
	ic = 1
	pY = m.G1
	if pY == ic {
		cn = bl
		co = ck
		cp = ic
		goto b
	}
	cl = pX
	goto fb
fc:
	if cl != 0 {
		eb = cl
		goto fh
	}
	id = *(*int32)(unsafe.Add(a, _consts[62]))
	p0 = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	if p0 != 0 {
		ec = id
		goto fj
	}
	cm = id
	goto fd
fe:
	m.StepsLeft = b - 1
	Fn3993(m, cm, 16868051, 0)
	a = m.M
	b = m.StepsLeft
	p2 = m.G1
	if p2 == 1 {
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
	Fn3993(m, ec, 16831979, 0)
	a = m.M
	b = m.StepsLeft
	p6 = m.G1
	if p6 == 1 {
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
	qk = *(*int32)(unsafe.Add(a, uint32(ef+4)))
	ih = qk
	goto a3
a4:
	m.StepsLeft = b - 1
	ii = Fn3087(m, D, 1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ii
	cq = ii
	goto a5
a6:
	m.StepsLeft = b - 1
	qn = Fn3566(m, cq)
	a = m.M
	b = m.StepsLeft
	qo = m.G1
	if qo == 1 {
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
	aN = qn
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
	qr = *(*int32)(unsafe.Add(a, _consts[69]))
	if qr <= ik {
		bm = 0
		goto A
	}
	qs = *(*int32)(unsafe.Add(a, uint32(ik<<4)+uint32(_consts[70])))
	bm = qs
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
	qu = m.G1
	if qu == 2 {
		goto fp
	}
	ct = cr
	in = eg
fq:
	qB = m.G1
	if qB == 2 {
		goto fr
	}
	io = eg
fs:
	qI = m.G1
	if qI == 0 {
		goto ft
	}
	au = in
	iq = eg
fu:
	qJ = m.G1
	if qJ == 0 {
		goto fv
	}
fw:
	qL = m.G1
	ir = 0
	if base.B2i32(qL == ir)|base.B2i32(io == ir) != 0 {
		goto fx
	}
	eh = au
fy:
	qO = m.G1
	if qO == 0 {
		goto fz
	}
fA:
	is = eh
fB:
	qP = m.G1
	if qP == 0 {
		goto fC
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	qZ = m.G1
	if qZ == 1 {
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
	qv = m.G2
	qw = m.G2
	qx = *(*int32)(unsafe.Add(a, uint32(qw)))
	*(*int32)(unsafe.Add(a, uint32(qv))) = qx - 8
	qy = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(qy)))
	qz = *(*int32)(unsafe.Add(a, uint32(im)))
	qA = *(*int32)(unsafe.Add(a, uint32(im)+4))
	ct = qz
	in = qA
	goto fq
fD:
	qQ = m.G2
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	*(*int32)(unsafe.Add(a, uint32(qR))) = 0
	qS = m.G2
	qT = m.G2
	qU = *(*int32)(unsafe.Add(a, uint32(qT)))
	*(*int32)(unsafe.Add(a, uint32(qS))) = qU + 4
	qV = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(qV)))
	*(*int32)(unsafe.Add(a, uint32(it))) = ct
	*(*int32)(unsafe.Add(a, uint32(it)+4)) = au
	qW = m.G2
	qX = m.G2
	qY = *(*int32)(unsafe.Add(a, uint32(qX)))
	*(*int32)(unsafe.Add(a, uint32(qW))) = qY + 8
	iu = 0
	goto B
fr:
	qC = m.G2
	qD = m.G2
	qE = *(*int32)(unsafe.Add(a, uint32(qD)))
	*(*int32)(unsafe.Add(a, uint32(qC))) = qE - 4
	qF = m.G2
	qG = *(*int32)(unsafe.Add(a, uint32(qF)))
	qH = *(*int32)(unsafe.Add(a, uint32(qG)))
	io = qH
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
	qK = *(*int32)(unsafe.Add(a, uint32(au)))
	if qK&31 == 5 {
		is = au
		goto fB
	}
C:
	goto fw
fx:
	m.StepsLeft = b - 1
	qM = Fn6094(m, au, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	qN = m.G1
	if qN == 1 {
		goto fD
	}
	eh = qM
	goto fy
fz:
	*(*int32)(unsafe.Add(a, uint32(ct))) = eh
	goto fA
fC:
	iu = is
	goto B
be:
	iv = 0
	q1 = m.G1
	if q1 == 2 {
		goto fE
	}
	av = cu
	ix = iv
fF:
	q8 = m.G1
	if q8 == 2 {
		goto fG
	}
	iy = iv
fH:
	rf = m.G1
	if rf == 0 {
		goto fI
	}
	ei = ix
fJ:
	rh = m.G1
	if rh == 0 {
		goto fK
	}
	ej = ei
fL:
	rj = m.G1
	iz = 0
	if base.B2i32(rj == iz)|base.B2i32(iy == iz) != 0 {
		goto fM
	}
	iB = av
fN:
	iC = iB
fO:
	rm = m.G1
	if rm == 0 {
		goto fP
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	rw = m.G1
	if rw == 1 {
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
	q2 = m.G2
	q3 = m.G2
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)))
	*(*int32)(unsafe.Add(a, uint32(q2))) = q4 - 8
	q5 = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(q5)))
	q6 = *(*int32)(unsafe.Add(a, uint32(iw)))
	q7 = *(*int32)(unsafe.Add(a, uint32(iw)+4))
	av = q6
	ix = q7
	goto fF
fQ:
	rn = m.G2
	ro = *(*int32)(unsafe.Add(a, uint32(rn)))
	*(*int32)(unsafe.Add(a, uint32(ro))) = 0
	rp = m.G2
	rq = m.G2
	rr = *(*int32)(unsafe.Add(a, uint32(rq)))
	*(*int32)(unsafe.Add(a, uint32(rp))) = rr + 4
	rs = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(rs)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = av
	*(*int32)(unsafe.Add(a, uint32(iD)+4)) = ej
	rt = m.G2
	ru = m.G2
	rv = *(*int32)(unsafe.Add(a, uint32(ru)))
	*(*int32)(unsafe.Add(a, uint32(rt))) = rv + 8
	iE = 0
	goto D
fG:
	q9 = m.G2
	ra = m.G2
	rb = *(*int32)(unsafe.Add(a, uint32(ra)))
	*(*int32)(unsafe.Add(a, uint32(q9))) = rb - 4
	rc = m.G2
	rd = *(*int32)(unsafe.Add(a, uint32(rc)))
	re = *(*int32)(unsafe.Add(a, uint32(rd)))
	iy = re
	goto fH
fI:
	rg = *(*int32)(unsafe.Add(a, uint32(av)))
	ei = base.B2i32(rg&18432 == 2048)
	goto fJ
fK:
	if ei != 0 {
		iC = av
		goto fO
	}
	m.StepsLeft = b - 1
	ri = Fn6057(m, av)
	a = m.M
	b = m.StepsLeft
	ej = ri
	goto fL
fM:
	iA = 1
	m.StepsLeft = b - 1
	rk = Fn7532(m, ej, av, iA)
	a = m.M
	b = m.StepsLeft
	rl = m.G1
	if rl == iA {
		goto fQ
	}
	iB = rk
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
	rz = m.G1
	if rz == 2 {
		goto fR
	}
	bo = bn
	iF = cw
	iG = cw
fS:
	rH = m.G1
	if rH == 2 {
		goto fT
	}
	bp = cw
fU:
	rO = m.G1
	if rO == 0 {
		goto fV
	}
	aw = iF
	iJ = cw
	bq = iG
fW:
	rQ = m.G1
	if rQ == 0 {
		goto fX
	}
fY:
	rS = m.G1
	iK = 0
	if base.B2i32(rS == iK)|base.B2i32(bp == iK) != 0 {
		goto fZ
	}
	em = aw
f0:
	rV = m.G1
	if rV == 0 {
		goto f1
	}
f2:
	cx = em
f3:
	rW = m.G1
	if rW != 0 {
		goto f4
	}
	br = bq + 12
f5:
	rX = m.G1
	if base.B2i32(rX == 0)|base.B2i32(bp == 1) != 0 {
		goto f6
	}
	cy = cx
f7:
	r0 = m.G1
	if r0 == 0 {
		goto f8
	}
	cz = cy
f9:
	r2 = m.G1
	if base.B2i32(r2 == 0)|base.B2i32(bp == 2) != 0 {
		goto ga
	}
gb:
	r4 = m.G1
	if r4 == 0 {
		goto gc
	}
	en = cz
gd:
	r5 = m.G1
	if r5 == 0 {
		goto ge
	}
	eo = en
gf:
	r6 = m.G1
	if base.B2i32(r6 == 0)|base.B2i32(bp == 3) != 0 {
		goto gg
	}
gh:
	r8 = m.G1
	if r8 == 0 {
		goto gi
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	si = m.G1
	if si == 1 {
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
	rA = m.G2
	rB = m.G2
	rC = *(*int32)(unsafe.Add(a, uint32(rB)))
	*(*int32)(unsafe.Add(a, uint32(rA))) = rC - 12
	rD = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(rD)))
	rE = *(*int32)(unsafe.Add(a, uint32(el)))
	rF = *(*int32)(unsafe.Add(a, uint32(el)+4))
	rG = *(*int32)(unsafe.Add(a, uint32(el)+8))
	bo = rE
	iF = rF
	iG = rG
	goto fS
c:
	r9 = m.G2
	sa = *(*int32)(unsafe.Add(a, uint32(r9)))
	*(*int32)(unsafe.Add(a, uint32(sa))) = cC
	sb = m.G2
	sc = m.G2
	sd = *(*int32)(unsafe.Add(a, uint32(sc)))
	*(*int32)(unsafe.Add(a, uint32(sb))) = sd + 4
	se = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(se)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = cA
	*(*int32)(unsafe.Add(a, uint32(ep)+4)) = cB
	*(*int32)(unsafe.Add(a, uint32(ep)+8)) = bq
	sf = m.G2
	sg = m.G2
	sh = *(*int32)(unsafe.Add(a, uint32(sg)))
	*(*int32)(unsafe.Add(a, uint32(sf))) = sh + 12
	iN = 0
	goto E
fT:
	rI = m.G2
	rJ = m.G2
	rK = *(*int32)(unsafe.Add(a, uint32(rJ)))
	*(*int32)(unsafe.Add(a, uint32(rI))) = rK - 4
	rL = m.G2
	rM = *(*int32)(unsafe.Add(a, uint32(rL)))
	rN = *(*int32)(unsafe.Add(a, uint32(rM)))
	bp = rN
	goto fU
fV:
	rP = m.G0
	iH = rP - 16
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
	rR = *(*int32)(unsafe.Add(a, uint32(aw)))
	if rR&31 == 5 {
		cx = aw
		goto f3
	}
F:
	goto fY
fZ:
	m.StepsLeft = b - 1
	rT = Fn6094(m, aw, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	rU = m.G1
	if rU == 1 {
		cA = bo
		cB = aw
		cC = 0
		goto c
	}
	em = rT
	goto f0
f1:
	*(*int32)(unsafe.Add(a, uint32(bo))) = em
	goto f2
f4:
	br = bo
	goto f5
f6:
	m.StepsLeft = b - 1
	rY = Fn7614(m, cx, br)
	a = m.M
	b = m.StepsLeft
	iL = 1
	rZ = m.G1
	if rZ == iL {
		cA = br
		cB = cx
		cC = iL
		goto c
	}
	cy = rY
	goto f7
f8:
	if cy != 0 {
		en = cy
		goto gd
	}
	iM = *(*int32)(unsafe.Add(a, _consts[62]))
	r1 = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	if r1 != 0 {
		eo = iM
		goto gf
	}
	cz = iM
	goto f9
ga:
	m.StepsLeft = b - 1
	Fn3993(m, cz, 16868051, 0)
	a = m.M
	b = m.StepsLeft
	r3 = m.G1
	if r3 == 1 {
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
	Fn3993(m, eo, 16831979, 0)
	a = m.M
	b = m.StepsLeft
	r7 = m.G1
	if r7 == 1 {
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
	sl = *(*int32)(unsafe.Add(a, uint32(iQ)))
	ay = ag
	eA = iQ
	B = sl
	H = ah
	I = cD
	goto j
bn:
	eu = 17013876
	cE = c + 76
	goto bo
bp:
	cF = 0
	so = m.G1
	if so == 2 {
		goto gj
	}
	bs = cE
	iT = cF
	iU = cF
gk:
	sw = m.G1
	if sw == 2 {
		goto gl
	}
	bt = cF
gm:
	sD = m.G1
	if sD == 0 {
		goto gn
	}
	ax = iT
	iX = cF
	bu = iU
gp:
	sF = m.G1
	if sF == 0 {
		goto gq
	}
gr:
	sH = m.G1
	iY = 0
	if base.B2i32(sH == iY)|base.B2i32(bt == iY) != 0 {
		goto gs
	}
	ew = ax
gt:
	sK = m.G1
	if sK == 0 {
		goto gu
	}
gv:
	cG = ew
gw:
	sL = m.G1
	if sL != 0 {
		goto gx
	}
	bv = bu + 12
gy:
	sM = m.G1
	if base.B2i32(sM == 0)|base.B2i32(bt == 1) != 0 {
		goto gz
	}
	cH = cG
gA:
	sP = m.G1
	if sP == 0 {
		goto gB
	}
	cI = cH
gC:
	sR = m.G1
	if base.B2i32(sR == 0)|base.B2i32(bt == 2) != 0 {
		goto gD
	}
gE:
	sT = m.G1
	if sT == 0 {
		goto gF
	}
	ex = cI
gG:
	sU = m.G1
	if sU == 0 {
		goto gH
	}
	ey = ex
gI:
	sV = m.G1
	if base.B2i32(sV == 0)|base.B2i32(bt == 3) != 0 {
		goto gJ
	}
gK:
	sX = m.G1
	if sX == 0 {
		goto gL
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	s7 = m.G1
	if s7 == 1 {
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
	sp = m.G2
	sq = m.G2
	sr = *(*int32)(unsafe.Add(a, uint32(sq)))
	*(*int32)(unsafe.Add(a, uint32(sp))) = sr - 12
	ss = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(ss)))
	st = *(*int32)(unsafe.Add(a, uint32(ev)))
	su = *(*int32)(unsafe.Add(a, uint32(ev)+4))
	sv = *(*int32)(unsafe.Add(a, uint32(ev)+8))
	bs = st
	iT = su
	iU = sv
	goto gk
d:
	sY = m.G2
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)))
	*(*int32)(unsafe.Add(a, uint32(sZ))) = cL
	s0 = m.G2
	s1 = m.G2
	s2 = *(*int32)(unsafe.Add(a, uint32(s1)))
	*(*int32)(unsafe.Add(a, uint32(s0))) = s2 + 4
	s3 = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(s3)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = cJ
	*(*int32)(unsafe.Add(a, uint32(ez)+4)) = cK
	*(*int32)(unsafe.Add(a, uint32(ez)+8)) = bu
	s4 = m.G2
	s5 = m.G2
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)))
	*(*int32)(unsafe.Add(a, uint32(s4))) = s6 + 12
	i1 = 0
	goto G
gl:
	sx = m.G2
	sy = m.G2
	sz = *(*int32)(unsafe.Add(a, uint32(sy)))
	*(*int32)(unsafe.Add(a, uint32(sx))) = sz - 4
	sA = m.G2
	sB = *(*int32)(unsafe.Add(a, uint32(sA)))
	sC = *(*int32)(unsafe.Add(a, uint32(sB)))
	bt = sC
	goto gm
gn:
	sE = m.G0
	iV = sE - 16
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
	sG = *(*int32)(unsafe.Add(a, uint32(ax)))
	if sG&31 == 5 {
		cG = ax
		goto gw
	}
H:
	goto gr
gs:
	m.StepsLeft = b - 1
	sI = Fn6094(m, ax, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	sJ = m.G1
	if sJ == 1 {
		cJ = bs
		cK = ax
		cL = 0
		goto d
	}
	ew = sI
	goto gt
gu:
	*(*int32)(unsafe.Add(a, uint32(bs))) = ew
	goto gv
gx:
	bv = bs
	goto gy
gz:
	m.StepsLeft = b - 1
	sN = Fn7614(m, cG, bv)
	a = m.M
	b = m.StepsLeft
	iZ = 1
	sO = m.G1
	if sO == iZ {
		cJ = bv
		cK = cG
		cL = iZ
		goto d
	}
	cH = sN
	goto gA
gB:
	if cH != 0 {
		ex = cH
		goto gG
	}
	i0 = *(*int32)(unsafe.Add(a, _consts[62]))
	sQ = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	if sQ != 0 {
		ey = i0
		goto gI
	}
	cI = i0
	goto gC
gD:
	m.StepsLeft = b - 1
	Fn3993(m, cI, 16868051, 0)
	a = m.M
	b = m.StepsLeft
	sS = m.G1
	if sS == 1 {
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
	Fn3993(m, ey, 16831979, 0)
	a = m.M
	b = m.StepsLeft
	sW = m.G1
	if sW == 1 {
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
	s9 = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	ta = *(*int32)(unsafe.Add(a, uint32(y)+60))
	E = ta
	ai = s9
	goto bs
bt:
	i3 = tb
	goto bu
bv:
	tc = m.G1
	if base.B2i32(tc == 0)|base.B2i32(e == 15) != 0 {
		goto gM
	}
	cM = ay
gN:
	tf = m.G1
	if tf == 0 {
		goto gO
	}
	bw = cM
gP:
	tg = m.G1
	if base.B2i32(tg == 0)|base.B2i32(e == 16) != 0 {
		goto gQ
	}
	cP = y
gR:
	tS = m.G1
	if tS == 0 {
		goto gS
	}
	bz = z
gT:
	tU = m.G1
	if base.B2i32(tU == 0)|base.B2i32(e == 17) != 0 {
		goto gU
	}
	cT = cP
gV:
	uv = m.G1
	if base.B2i32(uv == 0)|base.B2i32(e == 18) != 0 {
		goto gW
	}
gX:
	uY = m.G1
	if uY == 0 {
		goto gY
	}
	aj = cT
	bB = bz
	aP = bw
	goto bw
gM:
	m.StepsLeft = b - 1
	td = Fn8339(m, y, ay, B, E)
	a = m.M
	b = m.StepsLeft
	te = m.G1
	if te == 1 {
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
	cM = td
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
	th = m.G1
	if th == 2 {
		goto gZ
	}
	eB = 16818641
	cO = c
	i5 = cN
	eC = cN
	i6 = cN
g0:
	tr = m.G1
	if tr == 2 {
		goto g1
	}
	eD = cN
g2:
	ty = m.G1
	if ty == 0 {
		goto g3
	}
	eF = i5
	eG = i6
g4:
	tz = m.G1
	i8 = 0
	if base.B2i32(tz == i8)|base.B2i32(eD == i8) != 0 {
		goto g5
	}
	aO = eF
g6:
	tC = m.G1
	if tC == 0 {
		goto g7
	}
	eH = eC
g8:
	tF = m.G1
	if base.B2i32(tF == 0)|base.B2i32(eD == 1) != 0 {
		goto g9
	}
ha:
	tH = m.G1
	if tH == 0 {
		goto hb
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	tR = m.G1
	if tR == 1 {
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
	ti = m.G2
	tj = m.G2
	tk = *(*int32)(unsafe.Add(a, uint32(tj)))
	*(*int32)(unsafe.Add(a, uint32(ti))) = tk - 20
	tl = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(tl)))
	tm = *(*int32)(unsafe.Add(a, uint32(bx)))
	tn = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	to = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	tp = *(*int32)(unsafe.Add(a, uint32(bx)+16))
	tq = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	eB = tm
	cO = tq
	i5 = tn
	eC = to
	i6 = tp
	goto g0
J:
	tI = m.G2
	tJ = *(*int32)(unsafe.Add(a, uint32(tI)))
	*(*int32)(unsafe.Add(a, uint32(tJ))) = je
	tK = m.G2
	tL = m.G2
	tM = *(*int32)(unsafe.Add(a, uint32(tL)))
	*(*int32)(unsafe.Add(a, uint32(tK))) = tM + 4
	tN = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(tN)))
	*(*int32)(unsafe.Add(a, uint32(by))) = eB
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = cO
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = jc
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = jd
	*(*int32)(unsafe.Add(a, uint32(by)+16)) = eG
	tO = m.G2
	tP = m.G2
	tQ = *(*int32)(unsafe.Add(a, uint32(tP)))
	*(*int32)(unsafe.Add(a, uint32(tO))) = tQ + 20
	jf = 0
	goto I
g1:
	ts = m.G2
	tt = m.G2
	tu = *(*int32)(unsafe.Add(a, uint32(tt)))
	*(*int32)(unsafe.Add(a, uint32(ts))) = tu - 4
	tv = m.G2
	tw = *(*int32)(unsafe.Add(a, uint32(tv)))
	tx = *(*int32)(unsafe.Add(a, uint32(tw)))
	eD = tx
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
	tA = Fn7558(m, 120)
	a = m.M
	b = m.StepsLeft
	tB = m.G1
	if tB == 1 {
		jc = eF
		jd = eC
		je = 0
		goto J
	}
	aO = tA
	goto g6
g7:
	i9 = aO + 16
	tD = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+1)))
	if tD&32 != 0 {
		goto hc
	}
	ja = i9
hd:
	eH = ja
	goto g8
hc:
	tE = *(*int32)(unsafe.Add(a, uint32(i9)))
	ja = tE
	goto hd
g9:
	m.StepsLeft = b - 1
	Fn7445(m, aO, eH, eB, cO)
	a = m.M
	b = m.StepsLeft
	jb = 1
	tG = m.G1
	if tG == jb {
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
	tT = *(*int32)(unsafe.Add(a, _consts[62]))
	bz = tT
	goto gT
gU:
	jg = 0
	tV = m.G1
	if tV == 2 {
		goto he
	}
	eJ = bz
	eK = cP
	jh = jg
hf:
	t3 = m.G1
	if t3 == 2 {
		goto hg
	}
	eL = jg
hh:
	ua = m.G1
	if ua == 0 {
		goto hi
	}
	cQ = eK
	cR = jh
hj:
	ud = m.G1
	ji = 0
	if base.B2i32(ud == ji)|base.B2i32(eL == ji) != 0 {
		goto hk
	}
	jj = cQ
hl:
	ug = m.G1
	if ug != 0 {
		goto hm
	}
	cS = cR + 8
hn:
	uh = m.G1
	if base.B2i32(uh == 0)|base.B2i32(eL == 1) != 0 {
		goto ho
	}
	jk = cS
hp:
	uk = m.G1
	if uk == 0 {
		goto hq
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	uu = m.G1
	if uu == 1 {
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
	tW = m.G2
	tX = m.G2
	tY = *(*int32)(unsafe.Add(a, uint32(tX)))
	*(*int32)(unsafe.Add(a, uint32(tW))) = tY - 12
	tZ = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(tZ)))
	t0 = *(*int32)(unsafe.Add(a, uint32(eI)))
	t1 = *(*int32)(unsafe.Add(a, uint32(eI)+8))
	t2 = *(*int32)(unsafe.Add(a, uint32(eI)+4))
	eJ = t0
	eK = t2
	jh = t1
	goto hf
L:
	ul = m.G2
	um = *(*int32)(unsafe.Add(a, uint32(ul)))
	*(*int32)(unsafe.Add(a, uint32(um))) = jm
	un = m.G2
	uo = m.G2
	up = *(*int32)(unsafe.Add(a, uint32(uo)))
	*(*int32)(unsafe.Add(a, uint32(un))) = up + 4
	uq = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(uq)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eJ
	*(*int32)(unsafe.Add(a, uint32(eN)+4)) = jl
	*(*int32)(unsafe.Add(a, uint32(eN)+8)) = cR
	ur = m.G2
	us = m.G2
	ut = *(*int32)(unsafe.Add(a, uint32(us)))
	*(*int32)(unsafe.Add(a, uint32(ur))) = ut + 12
	jn = 0
	goto K
hg:
	t4 = m.G2
	t5 = m.G2
	t6 = *(*int32)(unsafe.Add(a, uint32(t5)))
	*(*int32)(unsafe.Add(a, uint32(t4))) = t6 - 4
	t7 = m.G2
	t8 = *(*int32)(unsafe.Add(a, uint32(t7)))
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)))
	eL = t9
	goto hh
hi:
	ub = m.G0
	bA = ub - 16
	m.G0 = bA
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = eK
	uc = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = uc
	cQ = bA + 8
	cR = bA
	goto hj
hk:
	m.StepsLeft = b - 1
	ue = Fn7606(m, cQ)
	a = m.M
	b = m.StepsLeft
	uf = m.G1
	if uf == 1 {
		jl = cQ
		jm = 0
		goto L
	}
	jj = ue
	goto hl
hm:
	cS = jj
	goto hn
ho:
	eM = 1
	m.StepsLeft = b - 1
	ui = Fn6087(m, eM, cS, eJ)
	a = m.M
	b = m.StepsLeft
	uj = m.G1
	if uj == eM {
		jl = cS
		jm = eM
		goto L
	}
	jk = ui
	goto hp
hq:
	m.G0 = cR + 16
	jn = jk
	goto K
gW:
	uw = m.G1
	if uw == 2 {
		goto hr
	}
	eO = cT
hs:
	uD = m.G1
	uE = m.G1
	if uE == 2 {
		goto ht
	}
	jo = 0
hu:
	if base.B2i32(uD == 0)|base.B2i32(jo == 0) != 0 {
		goto hv
	}
hw:
	uM = m.G1
	if uM == 0 {
		goto hx
	}
hy:
	uX = m.G1
	if uX == 1 {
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
	ux = m.G2
	uy = m.G2
	uz = *(*int32)(unsafe.Add(a, uint32(uy)))
	*(*int32)(unsafe.Add(a, uint32(ux))) = uz - 4
	uA = m.G2
	uB = *(*int32)(unsafe.Add(a, uint32(uA)))
	uC = *(*int32)(unsafe.Add(a, uint32(uB)))
	eO = uC
	goto hs
hz:
	uN = m.G2
	uO = *(*int32)(unsafe.Add(a, uint32(uN)))
	*(*int32)(unsafe.Add(a, uint32(uO))) = 0
	uP = m.G2
	uQ = m.G2
	uR = *(*int32)(unsafe.Add(a, uint32(uQ)))
	jp = 4
	*(*int32)(unsafe.Add(a, uint32(uP))) = uR + jp
	uS = m.G2
	uT = *(*int32)(unsafe.Add(a, uint32(uS)))
	*(*int32)(unsafe.Add(a, uint32(uT))) = eO
	uU = m.G2
	uV = m.G2
	uW = *(*int32)(unsafe.Add(a, uint32(uV)))
	*(*int32)(unsafe.Add(a, uint32(uU))) = uW + jp
	goto hy
ht:
	uF = m.G2
	uG = m.G2
	uH = *(*int32)(unsafe.Add(a, uint32(uG)))
	*(*int32)(unsafe.Add(a, uint32(uF))) = uH - 4
	uI = m.G2
	uJ = *(*int32)(unsafe.Add(a, uint32(uI)))
	uK = *(*int32)(unsafe.Add(a, uint32(uJ)))
	jo = uK
	goto hu
hv:
	m.StepsLeft = b - 1
	Fn4134(m, eO, 6, 10)
	a = m.M
	b = m.StepsLeft
	uL = m.G1
	if uL == 1 {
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
	u1 = Fn8337(m, aP, B, 4640, cU)
	a = m.M
	b = m.StepsLeft
	u2 = m.G1
	if u2 == 1 {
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
	cV = u1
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
	u7 = *(*int32)(unsafe.Add(a, uint32(aj)+60))
	jv = 24
	jw = u7 * jv
	u8 = *(*int32)(unsafe.Add(a, uint32(jw+js-jv)))
	u9 = *(*int32)(unsafe.Add(a, uint32(u8)))
	jx = *(*int32)(unsafe.Add(a, uint32(u9+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = jx
	jy = jx
	jz = jw
	jA = ju
	jB = jr
	jC = 0
	goto bC
hA:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = H
	u4 = *(*int32)(unsafe.Add(a, uint32(E*24+js)))
	u5 = *(*int32)(unsafe.Add(a, uint32(u4)))
	u6 = *(*int32)(unsafe.Add(a, uint32(u5)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = u6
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
	cX = 17013876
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
	km = e2
	bH = e1
	kn = eW
	dh = eX
	di = u
	dj = eY
	dk = eZ
	dl = e0
	dm = cW
	dn = w
	goto b8
hC:
	vc = *(*int32)(unsafe.Add(a, uint32(c)+48))
	vd = *(*int32)(unsafe.Add(a, uint32(c)+44))
	e1 = vc
	e2 = vd
	goto hD
bH:
	aR = c + 76
	aS = c + 72
	T = c + 44
	ak = c + 48
	U = c + 40
	V = c + 36
	W = c + 68
	X = c + 56
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn8401(m, aQ, az, aR, aS, ak, T, U, V, W, X)
	a = m.M
	b = m.StepsLeft
	vg = m.G1
	if vg == 1 {
		f = aQ
		g = az
		h = d
		i = aR
		j = c
		k = aS
		l = T
		n = ak
		o = S
		p = U
		q = V
		r = W
		s = X
		t = 20
		goto a
	}
	goto bK
bL:
	cY = 0
	vi = m.G1
	if vi == 2 {
		goto hE
	}
	al = d
	aT = 18087952
	bD = cY
	jG = cY
hF:
	vr = m.G1
	if vr == 2 {
		goto hG
	}
	fb = cY
hH:
	vy = m.G1
	if vy != 0 {
		goto hI
	}
	aU = base.B2i32(al == 0)
hJ:
	vz = m.G1
	if vz == 0 {
		goto hK
	}
	jJ = cY
	c0 = bD
	c1 = aU
hL:
	vB = m.G1
	if vB == 0 {
		goto hM
	}
hN:
	vC = m.G1
	jL = 0
	if base.B2i32(vC == jL)|base.B2i32(fb == jL) != 0 {
		goto hO
	}
hP:
	vE = m.G1
	if vE == 0 {
		goto hQ
	}
hR:
	vF = m.G1
	if vF == 0 {
		goto hS
	}
	c2 = c0
	c3 = c1
h:
	vH = m.G1
	if vH == 0 {
		goto hT
	}
	fd = aT
hU:
	vJ = m.G1
	if base.B2i32(vJ == 0)|base.B2i32(fb == 1) != 0 {
		goto hV
	}
hW:
	vL = m.G1
	if vL == 0 {
		goto hX
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	vV = m.G1
	if vV == 1 {
		f = aQ
		g = az
		h = d
		i = aR
		j = c
		k = aS
		l = T
		n = ak
		o = S
		p = U
		q = V
		r = W
		s = X
		t = 21
		goto a
	}
	c5 = jT
	goto bM
hE:
	vj = m.G2
	vk = m.G2
	vl = *(*int32)(unsafe.Add(a, uint32(vk)))
	*(*int32)(unsafe.Add(a, uint32(vj))) = vl - 16
	vm = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(vm)))
	vn = *(*int32)(unsafe.Add(a, uint32(cZ)))
	vo = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	vp = *(*int32)(unsafe.Add(a, uint32(cZ)+8))
	vq = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	al = vn
	aT = vo
	bD = vq
	jG = vp
	goto hF
N:
	vM = m.G2
	vN = *(*int32)(unsafe.Add(a, uint32(vM)))
	*(*int32)(unsafe.Add(a, uint32(vN))) = jS
	vO = m.G2
	vP = m.G2
	vQ = *(*int32)(unsafe.Add(a, uint32(vP)))
	*(*int32)(unsafe.Add(a, uint32(vO))) = vQ + 4
	vR = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(vR)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = al
	*(*int32)(unsafe.Add(a, uint32(c4)+4)) = jP
	*(*int32)(unsafe.Add(a, uint32(c4)+8)) = jR
	*(*int32)(unsafe.Add(a, uint32(c4)+12)) = jQ
	vS = m.G2
	vT = m.G2
	vU = *(*int32)(unsafe.Add(a, uint32(vT)))
	*(*int32)(unsafe.Add(a, uint32(vS))) = vU + 16
	jT = 0
	goto M
hG:
	vs = m.G2
	vt = m.G2
	vu = *(*int32)(unsafe.Add(a, uint32(vt)))
	*(*int32)(unsafe.Add(a, uint32(vs))) = vu - 4
	vv = m.G2
	vw = *(*int32)(unsafe.Add(a, uint32(vv)))
	vx = *(*int32)(unsafe.Add(a, uint32(vw)))
	fb = vx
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
	vA = *(*int32)(unsafe.Add(a, uint32(al)))
	if vA&31 != 12 {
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
	Fn4019(m, c1, aT)
	a = m.M
	b = m.StepsLeft
	vD = m.G1
	if vD == 1 {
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
	vG = *(*int32)(unsafe.Add(a, uint32(jM)))
	jN = vG
h0:
	jT = jN
	goto M
hZ:
	jN = jM
	goto h0
hT:
	vI = *(*int32)(unsafe.Add(a, uint32(aT)))
	fd = vI
	goto hU
hV:
	m.StepsLeft = b - 1
	Fn4020(m, al, fd)
	a = m.M
	b = m.StepsLeft
	jO = 1
	vK = m.G1
	if vK == jO {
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
		kX = c5
		gd = az
		ge = aR
		gf = aS
		gg = T
		gh = ak
		gi = S
		gj = U
		gk = V
		gl = W
		gm = X
		goto cW
	}
	vX = *(*int32)(unsafe.Add(a, uint32(c)+48))
	vY = *(*int32)(unsafe.Add(a, uint32(c)+44))
	vZ = *(*int32)(unsafe.Add(a, uint32(c)+68))
	v0 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	c6 = v0
	aV = vY
	am = vX
	an = vZ
	goto bO
bP:
	m.StepsLeft = b - 1
	v2 = Fn8360(m, am, aV, an, c6)
	a = m.M
	b = m.StepsLeft
	v3 = m.G1
	if v3 == 1 {
		f = c6
		g = aV
		h = d
		i = am
		j = c
		k = an
		l = T
		n = ak
		o = S
		p = U
		q = V
		r = W
		s = X
		t = 22
		goto a
	}
	aA = v2
	goto bQ
bR:
	c7 = 0
	v5 = m.G1
	if v5 == 2 {
		goto h1
	}
	ao = d
	aW = 18087952
	bE = c7
	jU = c7
h2:
	we = m.G1
	if we == 2 {
		goto h3
	}
	fe = c7
h4:
	wl = m.G1
	if wl != 0 {
		goto h5
	}
	aX = base.B2i32(ao == 0)
h6:
	wm = m.G1
	if wm == 0 {
		goto h7
	}
	jX = c7
	c9 = bE
	da = aX
h8:
	wo = m.G1
	if wo == 0 {
		goto h9
	}
ia:
	wp = m.G1
	jZ = 0
	if base.B2i32(wp == jZ)|base.B2i32(fe == jZ) != 0 {
		goto ib
	}
ic:
	wr = m.G1
	if wr == 0 {
		goto id
	}
ie:
	ws = m.G1
	if ws == 0 {
		goto ig
	}
	db = c9
	dc = da
i:
	wu = m.G1
	if wu == 0 {
		goto ih
	}
	fg = aW
ii:
	ww = m.G1
	if base.B2i32(ww == 0)|base.B2i32(fe == 1) != 0 {
		goto ij
	}
ik:
	wy = m.G1
	if wy == 0 {
		goto il
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	wI = m.G1
	if wI == 1 {
		f = aA
		g = aV
		h = d
		i = am
		j = c
		k = an
		l = T
		n = ak
		o = S
		p = U
		q = V
		r = W
		s = X
		t = 23
		goto a
	}
	fh = j7
	goto bS
h1:
	v6 = m.G2
	v7 = m.G2
	v8 = *(*int32)(unsafe.Add(a, uint32(v7)))
	*(*int32)(unsafe.Add(a, uint32(v6))) = v8 - 16
	v9 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(v9)))
	wa = *(*int32)(unsafe.Add(a, uint32(c8)))
	wb = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	wc = *(*int32)(unsafe.Add(a, uint32(c8)+8))
	wd = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	ao = wa
	aW = wb
	bE = wd
	jU = wc
	goto h2
P:
	wz = m.G2
	wA = *(*int32)(unsafe.Add(a, uint32(wz)))
	*(*int32)(unsafe.Add(a, uint32(wA))) = j6
	wB = m.G2
	wC = m.G2
	wD = *(*int32)(unsafe.Add(a, uint32(wC)))
	*(*int32)(unsafe.Add(a, uint32(wB))) = wD + 4
	wE = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(wE)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = ao
	*(*int32)(unsafe.Add(a, uint32(dd)+4)) = j3
	*(*int32)(unsafe.Add(a, uint32(dd)+8)) = j5
	*(*int32)(unsafe.Add(a, uint32(dd)+12)) = j4
	wF = m.G2
	wG = m.G2
	wH = *(*int32)(unsafe.Add(a, uint32(wG)))
	*(*int32)(unsafe.Add(a, uint32(wF))) = wH + 16
	j7 = 0
	goto O
h3:
	wf = m.G2
	wg = m.G2
	wh = *(*int32)(unsafe.Add(a, uint32(wg)))
	*(*int32)(unsafe.Add(a, uint32(wf))) = wh - 4
	wi = m.G2
	wj = *(*int32)(unsafe.Add(a, uint32(wi)))
	wk = *(*int32)(unsafe.Add(a, uint32(wj)))
	fe = wk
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
	wn = *(*int32)(unsafe.Add(a, uint32(ao)))
	if wn&31 != 12 {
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
	Fn4019(m, da, aW)
	a = m.M
	b = m.StepsLeft
	wq = m.G1
	if wq == 1 {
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
	wt = *(*int32)(unsafe.Add(a, uint32(j0)))
	j1 = wt
io:
	j7 = j1
	goto O
in:
	j1 = j0
	goto io
ih:
	wv = *(*int32)(unsafe.Add(a, uint32(aW)))
	fg = wv
	goto ii
ij:
	m.StepsLeft = b - 1
	Fn4020(m, ao, fg)
	a = m.M
	b = m.StepsLeft
	j2 = 1
	wx = m.G1
	if wx == j2 {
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
	j8 = wL
	goto bY
bZ:
	wM = m.G1
	if base.B2i32(wM == 0)|base.B2i32(e == 24) != 0 {
		goto ip
	}
iq:
	goto b0
ip:
	aZ = 0
	wN = m.G1
	if wN == 2 {
		goto ir
	}
	Z = aA
	j9 = aZ
	fi = aZ
	ka = aZ
	kb = aZ
	kc = aZ
is:
	wY = m.G1
	if wY == 2 {
		goto it
	}
	kd = aZ
iu:
	w5 = m.G1
	if w5 == 0 {
		goto iv
	}
	fj = j9
	kg = fi
	fk = kc
iw:
	xa = m.G1
	if xa == 0 {
		goto ix
	}
	kh = fj
	ki = kg
	de = kb
iy:
	bG = kh
	fl = ki
	kj = ka
iz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xb = m.G1
	if xb == 0 {
		goto iA
	}
	fm = kj
iB:
	xe = m.G1
	kk = 0
	if base.B2i32(xe == kk)|base.B2i32(kd == kk) != 0 {
		goto iC
	}
iD:
	xg = m.G1
	if xg == 0 {
		goto iE
	}
Q:
	xk = m.G1
	if xk == 0 {
		goto iF
	}
R:
	xw = m.G1
	if xw == 1 {
		f = aA
		g = bF
		h = d
		i = am
		j = c
		k = an
		l = T
		n = aY
		o = S
		p = U
		q = V
		r = W
		s = X
		t = 24
		goto a
	}
	goto iq
ir:
	wO = m.G2
	wP = m.G2
	wQ = *(*int32)(unsafe.Add(a, uint32(wP)))
	*(*int32)(unsafe.Add(a, uint32(wO))) = wQ - 24
	wR = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(wR)))
	wS = *(*int32)(unsafe.Add(a, uint32(a0)))
	wT = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	wU = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	wV = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	wW = *(*int32)(unsafe.Add(a, uint32(a0)+20))
	wX = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	Z = wS
	j9 = wX
	fi = wT
	ka = wU
	kb = wV
	kc = wW
	goto is
iG:
	xn = m.G2
	xo = *(*int32)(unsafe.Add(a, uint32(xn)))
	*(*int32)(unsafe.Add(a, uint32(xo))) = 0
	xp = m.G2
	xq = m.G2
	xr = *(*int32)(unsafe.Add(a, uint32(xq)))
	*(*int32)(unsafe.Add(a, uint32(xp))) = xr + 4
	xs = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(xs)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = Z
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = fl
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = fm
	*(*int32)(unsafe.Add(a, uint32(a1)+16)) = de
	*(*int32)(unsafe.Add(a, uint32(a1)+20)) = fk
	xt = m.G2
	xu = m.G2
	xv = *(*int32)(unsafe.Add(a, uint32(xu)))
	*(*int32)(unsafe.Add(a, uint32(xt))) = xv + 24
	goto R
it:
	wZ = m.G2
	w0 = m.G2
	w1 = *(*int32)(unsafe.Add(a, uint32(w0)))
	*(*int32)(unsafe.Add(a, uint32(wZ))) = w1 - 4
	w2 = m.G2
	w3 = *(*int32)(unsafe.Add(a, uint32(w2)))
	w4 = *(*int32)(unsafe.Add(a, uint32(w3)))
	kd = w4
	goto iu
iv:
	w6 = *(*int32)(unsafe.Add(a, uint32(Z+52)))
	if w6 != 0 {
		goto iH
	}
	ke = fi
iI:
	kf = Z + 60
	w9 = *(*int32)(unsafe.Add(a, uint32(kf)))
	fj = base.B2i32(w9 <= 0)
	kg = ke
	fk = kf
	goto iw
iH:
	w7 = *(*int32)(unsafe.Add(a, uint32(Z+16)))
	w8 = *(*int32)(unsafe.Add(a, uint32(Z+24)))
	m.StepsLeft = b - 1
	Fn4615(m, w7)
	a = m.M
	b = m.StepsLeft
	ke = w8
	goto iI
ix:
	if fj != 0 {
		goto Q
	}
	kh = 16
	ki = 0
	de = Z + 48
	goto iy
iA:
	xc = *(*int32)(unsafe.Add(a, uint32(de)))
	xd = *(*int32)(unsafe.Add(a, uint32(xc+bG-16)))
	fm = xd
	goto iB
iC:
	m.StepsLeft = b - 1
	Fn8341(m, fm)
	a = m.M
	b = m.StepsLeft
	xf = m.G1
	if xf == 1 {
		goto iG
	}
	goto iD
iE:
	xh = *(*int32)(unsafe.Add(a, uint32(de)))
	xi = *(*int32)(unsafe.Add(a, uint32(xh+bG-12)))
	m.StepsLeft = b - 1
	Fn4615(m, xi)
	a = m.M
	b = m.StepsLeft
	fn = fl + 1
	kl = *(*int32)(unsafe.Add(a, uint32(fk)))
	xj = base.B2i32(fn < kl)
	if fn < kl {
		bG = bG + 24
		fl = fn
		kj = xj
		goto iz
	}
	goto Q
iF:
	xl = *(*int32)(unsafe.Add(a, uint32(Z+32)))
	m.StepsLeft = b - 1
	Fn4615(m, xl)
	a = m.M
	b = m.StepsLeft
	xm = *(*int32)(unsafe.Add(a, uint32(Z+48)))
	m.StepsLeft = b - 1
	Fn4615(m, xm)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4615(m, Z)
	a = m.M
	b = m.StepsLeft
	goto R
b1:
	xy = *(*int32)(unsafe.Add(a, _consts[19]))
	df = xy
	goto b2
b3:
	m.StepsLeft = b - 1
	Fn3993(m, df, 16895885, 0)
	a = m.M
	b = m.StepsLeft
	xA = m.G1
	if xA == 1 {
		f = df
		g = bF
		h = d
		i = am
		j = c
		k = an
		l = T
		n = aY
		o = S
		p = U
		q = V
		r = W
		s = X
		t = 25
		goto a
	}
	goto b4
b5:
	base.Wasm_trap_unreachable()
	for {
	}
b9:
	xE = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	xF = *(*int32)(unsafe.Add(a, uint32(c)+40))
	a2 = xF
	a3 = xE
	goto ca
cb:
	xH = *(*int32)(unsafe.Add(a, uint32(c)+36))
	fs = a2
	ft = xH
	ky = a3
	goto cr
cc:
	ko = xI
	goto cd
ce:
	xJ = m.G1
	if base.B2i32(xJ == 0)|base.B2i32(e == 26) != 0 {
		goto iJ
	}
	do = a2
iK:
	xM = m.G1
	if xM != 0 {
		goto iL
	}
	kp = 0
	if do < kp {
		fp = kp
		goto S
	}
	kq = do & 16777215
	xN = *(*int32)(unsafe.Add(a, _consts[69]))
	if xN <= kq {
		fp = 0
		goto S
	}
	xO = *(*int32)(unsafe.Add(a, uint32(kq<<4)+uint32(_consts[70])))
	fp = xO
S:
	kr = fp
iM:
	fq = kr
	goto cf
iJ:
	m.StepsLeft = b - 1
	xK = Fn3584(m, bH)
	a = m.M
	b = m.StepsLeft
	xL = m.G1
	if xL == 1 {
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
	do = xK
	goto iK
iL:
	kr = do
	goto iM
cg:
	xQ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dp = xQ
	goto ch
ci:
	if dp != 0 {
		kv = dp
		goto co
	}
	xS = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dq = xS
	goto cj
ck:
	m.StepsLeft = b - 1
	xU = Fn3584(m, dq)
	a = m.M
	b = m.StepsLeft
	xV = m.G1
	if xV == 1 {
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
	dr = xU
	goto cl
cm:
	ks = 0
	if dr < ks {
		fr = ks
		goto T
	}
	kt = dr & 16777215
	xX = *(*int32)(unsafe.Add(a, _consts[69]))
	if xX <= kt {
		fr = 0
		goto T
	}
	xY = *(*int32)(unsafe.Add(a, uint32(kt<<4)+uint32(_consts[70])))
	fr = xY
T:
	ku = fr
	goto cn
cp:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = c + 76
	kw = c + 72
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = kw
	x0 = *(*int32)(unsafe.Add(a, uint32(kw)))
	kx = x0
	goto cq
cs:
	*(*int32)(unsafe.Add(a, uint32(aB+104))) = ft
	*(*int32)(unsafe.Add(a, uint32(aB+100))) = fs
	*(*int32)(unsafe.Add(a, uint32(d+20))) = aB
	m.G0 = c + 80
	m.StepsLeft = b
	return d
cu:
	x3 = *(*int32)(unsafe.Add(a, _consts[19]))
	ds = x3
	goto cv
cw:
	m.StepsLeft = b - 1
	Fn3993(m, ds, 16895885, 0)
	a = m.M
	b = m.StepsLeft
	x5 = m.G1
	if x5 == 1 {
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
	x8 = *(*int32)(unsafe.Add(a, _consts[19]))
	dt = x8
	goto cB
cC:
	m.StepsLeft = b - 1
	Fn3993(m, dt, 16895885, 0)
	a = m.M
	b = m.StepsLeft
	ya = m.G1
	if ya == 1 {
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
	yd = *(*int32)(unsafe.Add(a, _consts[62]))
	du = yd
	goto cH
cI:
	m.StepsLeft = b - 1
	Fn3993(m, du, 16856470, 0)
	a = m.M
	b = m.StepsLeft
	yf = m.G1
	if yf == 1 {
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
	yj = m.G1
	if yj == 2 {
		goto iN
	}
	fZ = 16813582
	dy = dw
	kC = dx
	f0 = dx
	kD = dx
iO:
	yt = m.G1
	if yt == 2 {
		goto iP
	}
	f1 = dx
iQ:
	yA = m.G1
	if yA == 0 {
		goto iR
	}
	f3 = kC
	f4 = kD
iS:
	yB = m.G1
	kF = 0
	if base.B2i32(yB == kF)|base.B2i32(f1 == kF) != 0 {
		goto iT
	}
	bb = f3
iU:
	yE = m.G1
	if yE == 0 {
		goto iV
	}
	f5 = f0
iW:
	yH = m.G1
	if base.B2i32(yH == 0)|base.B2i32(f1 == 1) != 0 {
		goto iX
	}
iY:
	yJ = m.G1
	if yJ == 0 {
		goto iZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	yT = m.G1
	if yT == 1 {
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
	dz = kM
	goto cO
iN:
	yk = m.G2
	yl = m.G2
	ym = *(*int32)(unsafe.Add(a, uint32(yl)))
	*(*int32)(unsafe.Add(a, uint32(yk))) = ym - 20
	yn = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(yn)))
	yo = *(*int32)(unsafe.Add(a, uint32(bI)))
	yp = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	yq = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	yr = *(*int32)(unsafe.Add(a, uint32(bI)+16))
	ys = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	fZ = yo
	dy = ys
	kC = yp
	f0 = yq
	kD = yr
	goto iO
V:
	yK = m.G2
	yL = *(*int32)(unsafe.Add(a, uint32(yK)))
	*(*int32)(unsafe.Add(a, uint32(yL))) = kL
	yM = m.G2
	yN = m.G2
	yO = *(*int32)(unsafe.Add(a, uint32(yN)))
	*(*int32)(unsafe.Add(a, uint32(yM))) = yO + 4
	yP = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(yP)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = fZ
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = dy
	*(*int32)(unsafe.Add(a, uint32(bJ)+8)) = kJ
	*(*int32)(unsafe.Add(a, uint32(bJ)+12)) = kK
	*(*int32)(unsafe.Add(a, uint32(bJ)+16)) = f4
	yQ = m.G2
	yR = m.G2
	yS = *(*int32)(unsafe.Add(a, uint32(yR)))
	*(*int32)(unsafe.Add(a, uint32(yQ))) = yS + 20
	kM = 0
	goto U
iP:
	yu = m.G2
	yv = m.G2
	yw = *(*int32)(unsafe.Add(a, uint32(yv)))
	*(*int32)(unsafe.Add(a, uint32(yu))) = yw - 4
	yx = m.G2
	yy = *(*int32)(unsafe.Add(a, uint32(yx)))
	yz = *(*int32)(unsafe.Add(a, uint32(yy)))
	f1 = yz
	goto iQ
iR:
	kE = m.G0
	f2 = kE - 16
	m.G0 = f2
	*(*int32)(unsafe.Add(a, uint32(f2)+12)) = dy
	f3 = kE
	f4 = f2
	goto iS
iT:
	m.StepsLeft = b - 1
	yC = Fn7558(m, 120)
	a = m.M
	b = m.StepsLeft
	yD = m.G1
	if yD == 1 {
		kJ = f3
		kK = f0
		kL = 0
		goto V
	}
	bb = yC
	goto iU
iV:
	kG = bb + 16
	yF = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+1)))
	if yF&32 != 0 {
		goto i0
	}
	kH = kG
i1:
	f5 = kH
	goto iW
i0:
	yG = *(*int32)(unsafe.Add(a, uint32(kG)))
	kH = yG
	goto i1
iX:
	m.StepsLeft = b - 1
	Fn7445(m, bb, f5, fZ, dy)
	a = m.M
	b = m.StepsLeft
	kI = 1
	yI = m.G1
	if yI == kI {
		kJ = bb
		kK = f5
		kL = kI
		goto V
	}
	goto iY
iZ:
	m.G0 = f4 + 16
	kM = bb
	goto U
cP:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = c + 72
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = c + 68
	yV = *(*int32)(unsafe.Add(a, _consts[62]))
	bK = yV
	goto cQ
cR:
	kN = 0
	yX = m.G1
	if yX == 2 {
		goto i2
	}
	f7 = bK
	f8 = dz
	kO = kN
i3:
	y5 = m.G1
	if y5 == 2 {
		goto i4
	}
	f9 = kN
i5:
	zc = m.G1
	if zc == 0 {
		goto i6
	}
	dA = f8
	dB = kO
i7:
	zf = m.G1
	kP = 0
	if base.B2i32(zf == kP)|base.B2i32(f9 == kP) != 0 {
		goto i8
	}
	kQ = dA
i9:
	zi = m.G1
	if zi != 0 {
		goto ja
	}
	dC = dB + 8
jb:
	zj = m.G1
	if base.B2i32(zj == 0)|base.B2i32(f9 == 1) != 0 {
		goto jc
	}
	kR = dC
jd:
	zm = m.G1
	if zm == 0 {
		goto je
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	zw = m.G1
	if zw == 1 {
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
	dD = kU
	goto cS
i2:
	yY = m.G2
	yZ = m.G2
	y0 = *(*int32)(unsafe.Add(a, uint32(yZ)))
	*(*int32)(unsafe.Add(a, uint32(yY))) = y0 - 12
	y1 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(y1)))
	y2 = *(*int32)(unsafe.Add(a, uint32(f6)))
	y3 = *(*int32)(unsafe.Add(a, uint32(f6)+8))
	y4 = *(*int32)(unsafe.Add(a, uint32(f6)+4))
	f7 = y2
	f8 = y4
	kO = y3
	goto i3
X:
	zn = m.G2
	zo = *(*int32)(unsafe.Add(a, uint32(zn)))
	*(*int32)(unsafe.Add(a, uint32(zo))) = kT
	zp = m.G2
	zq = m.G2
	zr = *(*int32)(unsafe.Add(a, uint32(zq)))
	*(*int32)(unsafe.Add(a, uint32(zp))) = zr + 4
	zs = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(zs)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = f7
	*(*int32)(unsafe.Add(a, uint32(gb)+4)) = kS
	*(*int32)(unsafe.Add(a, uint32(gb)+8)) = dB
	zt = m.G2
	zu = m.G2
	zv = *(*int32)(unsafe.Add(a, uint32(zu)))
	*(*int32)(unsafe.Add(a, uint32(zt))) = zv + 12
	kU = 0
	goto W
i4:
	y6 = m.G2
	y7 = m.G2
	y8 = *(*int32)(unsafe.Add(a, uint32(y7)))
	*(*int32)(unsafe.Add(a, uint32(y6))) = y8 - 4
	y9 = m.G2
	za = *(*int32)(unsafe.Add(a, uint32(y9)))
	zb = *(*int32)(unsafe.Add(a, uint32(za)))
	f9 = zb
	goto i5
i6:
	zd = m.G0
	bL = zd - 16
	m.G0 = bL
	*(*int32)(unsafe.Add(a, uint32(bL)+8)) = f8
	ze = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bL)+12)) = ze
	dA = bL + 8
	dB = bL
	goto i7
i8:
	m.StepsLeft = b - 1
	zg = Fn7606(m, dA)
	a = m.M
	b = m.StepsLeft
	zh = m.G1
	if zh == 1 {
		kS = dA
		kT = 0
		goto X
	}
	kQ = zg
	goto i9
ja:
	dC = kQ
	goto jb
jc:
	ga = 1
	m.StepsLeft = b - 1
	zk = Fn6087(m, ga, dC, f7)
	a = m.M
	b = m.StepsLeft
	zl = m.G1
	if zl == ga {
		kS = dC
		kT = ga
		goto X
	}
	kR = zk
	goto jd
je:
	m.G0 = dB + 16
	kU = kR
	goto W
cT:
	zy = m.G1
	if zy == 2 {
		goto jf
	}
	gc = dD
jg:
	zF = m.G1
	zG = m.G1
	if zG == 2 {
		goto jh
	}
	kV = 0
ji:
	if base.B2i32(zF == 0)|base.B2i32(kV == 0) != 0 {
		goto jj
	}
jk:
	zO = m.G1
	if zO == 0 {
		goto jl
	}
jm:
	zZ = m.G1
	if zZ == 1 {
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
	zz = m.G2
	zA = m.G2
	zB = *(*int32)(unsafe.Add(a, uint32(zA)))
	*(*int32)(unsafe.Add(a, uint32(zz))) = zB - 4
	zC = m.G2
	zD = *(*int32)(unsafe.Add(a, uint32(zC)))
	zE = *(*int32)(unsafe.Add(a, uint32(zD)))
	gc = zE
	goto jg
jn:
	zP = m.G2
	zQ = *(*int32)(unsafe.Add(a, uint32(zP)))
	*(*int32)(unsafe.Add(a, uint32(zQ))) = 0
	zR = m.G2
	zS = m.G2
	zT = *(*int32)(unsafe.Add(a, uint32(zS)))
	kW = 4
	*(*int32)(unsafe.Add(a, uint32(zR))) = zT + kW
	zU = m.G2
	zV = *(*int32)(unsafe.Add(a, uint32(zU)))
	*(*int32)(unsafe.Add(a, uint32(zV))) = gc
	zW = m.G2
	zX = m.G2
	zY = *(*int32)(unsafe.Add(a, uint32(zX)))
	*(*int32)(unsafe.Add(a, uint32(zW))) = zY + kW
	goto jm
jh:
	zH = m.G2
	zI = m.G2
	zJ = *(*int32)(unsafe.Add(a, uint32(zI)))
	*(*int32)(unsafe.Add(a, uint32(zH))) = zJ - 4
	zK = m.G2
	zL = *(*int32)(unsafe.Add(a, uint32(zK)))
	zM = *(*int32)(unsafe.Add(a, uint32(zL)))
	kV = zM
	goto ji
jj:
	m.StepsLeft = b - 1
	Fn4134(m, gc, 6, 10)
	a = m.M
	b = m.StepsLeft
	zN = m.G1
	if zN == 1 {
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
	z2 = *(*int32)(unsafe.Add(a, _consts[19]))
	dE = z2
	goto cY
cZ:
	m.StepsLeft = b - 1
	Fn3993(m, dE, 16895885, 0)
	a = m.M
	b = m.StepsLeft
	z4 = m.G1
	if z4 == 1 {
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
	kY = 0
	z7 = m.G1
	if z7 == 2 {
		goto jo
	}
	bc = dG
	gx = dF
	gy = dH
	gz = kY
jp:
	Ag = m.G1
	if Ag == 2 {
		goto jq
	}
	bM = kY
jr:
	An = m.G1
	kZ = 0
	if base.B2i32(An == kZ)|base.B2i32(bM == kZ) != 0 {
		goto js
	}
	aF = gz
jt:
	Aq = m.G1
	if base.B2i32(Aq == 0)|base.B2i32(bM == 1) != 0 {
		goto ju
	}
jv:
	As = m.G1
	if base.B2i32(As == 0)|base.B2i32(bM == 2) != 0 {
		goto jw
	}
	k2 = bc
jx:
	Av = m.G1
	if Av == 0 {
		goto jy
	}
	dJ = k2
jz:
	Ax = m.G1
	if base.B2i32(Ax == 0)|base.B2i32(bM == 3) != 0 {
		goto jA
	}
	k3 = dJ
jB:
	AA = m.G1
	if AA == 0 {
		goto jC
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	AK = m.G1
	if AK == 1 {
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
	gA = k4
	goto c3
jo:
	z8 = m.G2
	z9 = m.G2
	Aa = *(*int32)(unsafe.Add(a, uint32(z9)))
	*(*int32)(unsafe.Add(a, uint32(z8))) = Aa - 16
	Ab = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(Ab)))
	Ac = *(*int32)(unsafe.Add(a, uint32(dI)))
	Ad = *(*int32)(unsafe.Add(a, uint32(dI)+8))
	Ae = *(*int32)(unsafe.Add(a, uint32(dI)+12))
	Af = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	bc = Ac
	gx = Af
	gy = Ad
	gz = Ae
	goto jp
e:
	AB = m.G2
	AC = *(*int32)(unsafe.Add(a, uint32(AB)))
	*(*int32)(unsafe.Add(a, uint32(AC))) = dM
	AD = m.G2
	AE = m.G2
	AF = *(*int32)(unsafe.Add(a, uint32(AE)))
	*(*int32)(unsafe.Add(a, uint32(AD))) = AF + 4
	AG = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(AG)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dK
	*(*int32)(unsafe.Add(a, uint32(dN)+4)) = gx
	*(*int32)(unsafe.Add(a, uint32(dN)+8)) = gy
	*(*int32)(unsafe.Add(a, uint32(dN)+12)) = dL
	AH = m.G2
	AI = m.G2
	AJ = *(*int32)(unsafe.Add(a, uint32(AI)))
	*(*int32)(unsafe.Add(a, uint32(AH))) = AJ + 16
	k4 = 0
	goto Y
jq:
	Ah = m.G2
	Ai = m.G2
	Aj = *(*int32)(unsafe.Add(a, uint32(Ai)))
	*(*int32)(unsafe.Add(a, uint32(Ah))) = Aj - 4
	Ak = m.G2
	Al = *(*int32)(unsafe.Add(a, uint32(Ak)))
	Am = *(*int32)(unsafe.Add(a, uint32(Al)))
	bM = Am
	goto jr
js:
	m.StepsLeft = b - 1
	Ao = Fn7551(m, 16976865, 26)
	a = m.M
	b = m.StepsLeft
	Ap = m.G1
	if Ap == 1 {
		dK = bc
		dL = gz
		dM = 0
		goto e
	}
	aF = Ao
	goto jt
ju:
	m.StepsLeft = b - 1
	Fn8356(m, bc, gx, gy, aF)
	a = m.M
	b = m.StepsLeft
	k0 = 1
	Ar = m.G1
	if Ar == k0 {
		dK = bc
		dL = aF
		dM = k0
		goto e
	}
	goto jv
jw:
	k1 = 1
	m.StepsLeft = b - 1
	At = Fn7565(m, aF, 16976825, k1)
	a = m.M
	b = m.StepsLeft
	Au = m.G1
	if Au == k1 {
		dK = bc
		dL = aF
		dM = 2
		goto e
	}
	k2 = At
	goto jx
jy:
	Aw = *(*int32)(unsafe.Add(a, _consts[71]))
	dJ = Aw
	goto jz
jA:
	m.StepsLeft = b - 1
	Ay = Fn3997(m, dJ, aF)
	a = m.M
	b = m.StepsLeft
	Az = m.G1
	if Az == 1 {
		dK = dJ
		dL = aF
		dM = 3
		goto e
	}
	k3 = Ay
	goto jB
jC:
	k4 = k3
	goto Y
c4:
	*(*int32)(unsafe.Add(a, uint32(aE)+52)) = aE + 76
	*(*int32)(unsafe.Add(a, uint32(aE)+52)) = aE + 72
	goto c5
c6:
	AN = m.G1
	if AN == 2 {
		goto jD
	}
	gB = gA
jE:
	AU = m.G1
	AV = m.G1
	if AV == 2 {
		goto jF
	}
	k5 = 0
jG:
	if base.B2i32(AU == 0)|base.B2i32(k5 == 0) != 0 {
		goto jH
	}
jI:
	A3 = m.G1
	if A3 == 0 {
		goto jJ
	}
jK:
	Be = m.G1
	if Be == 1 {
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
	AO = m.G2
	AP = m.G2
	AQ = *(*int32)(unsafe.Add(a, uint32(AP)))
	*(*int32)(unsafe.Add(a, uint32(AO))) = AQ - 4
	AR = m.G2
	AS = *(*int32)(unsafe.Add(a, uint32(AR)))
	AT = *(*int32)(unsafe.Add(a, uint32(AS)))
	gB = AT
	goto jE
jL:
	A4 = m.G2
	A5 = *(*int32)(unsafe.Add(a, uint32(A4)))
	*(*int32)(unsafe.Add(a, uint32(A5))) = 0
	A6 = m.G2
	A7 = m.G2
	A8 = *(*int32)(unsafe.Add(a, uint32(A7)))
	k6 = 4
	*(*int32)(unsafe.Add(a, uint32(A6))) = A8 + k6
	A9 = m.G2
	Ba = *(*int32)(unsafe.Add(a, uint32(A9)))
	*(*int32)(unsafe.Add(a, uint32(Ba))) = gB
	Bb = m.G2
	Bc = m.G2
	Bd = *(*int32)(unsafe.Add(a, uint32(Bc)))
	*(*int32)(unsafe.Add(a, uint32(Bb))) = Bd + k6
	goto jK
jF:
	AW = m.G2
	AX = m.G2
	AY = *(*int32)(unsafe.Add(a, uint32(AX)))
	*(*int32)(unsafe.Add(a, uint32(AW))) = AY - 4
	AZ = m.G2
	A0 = *(*int32)(unsafe.Add(a, uint32(AZ)))
	A1 = *(*int32)(unsafe.Add(a, uint32(A0)))
	k5 = A1
	goto jG
jH:
	m.StepsLeft = b - 1
	Fn4134(m, gB, 6, 10)
	a = m.M
	b = m.StepsLeft
	A2 = m.G1
	if A2 == 1 {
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
func Fn8975(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, ia, ib, ic, id, ie, aw, ig, ih, ii, ij, ik, il, im, in, io int32
	var f, g, h, i, ds, dt, fo, fp, fq, ip, iq, ir, is, it, iu, iv int32
	var j, iw, b3, al, bm, du, ix, fr, iy, iz, dv, dw, b4, dx, dy, iA int32
	var by, d, k, b5, n, iB, fs, dz, iC, bz, b6, p, r, iD, ft, iE int32
	var iF, iG, iH, iI, B, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT int32
	var iU, iV, iW, iX, iY, iZ, i0, b7, a8, dA, dB, b8, D, dC, b9, dD int32
	var dE, dF, l, s, dG, q, dH, dI, dJ, i1, i2, i3, i4, i5, i6, i7 int32
	var w, i8, fu, ca, i9, ja, jb, jc, jd, dK, je, jf, jg, bf, fv, fw int32
	var jh, ji, jj, jk, jl, jm, jn, dL, jo, fx, fy, jp, jq, dM, jr, dN int32
	var bA, fz, js, jt, ju, cb, jv, fA, dO, jw, fB, jx, jy, jz, dP, jA int32
	var jB, fC, jC, cc, jD, jE, jF, fD, jG, fE, fF, jH, fG, fH, jI, jJ int32
	var jK, jL, jM, jN, dQ, jO, jP, jQ, fI, jR, z, jS, fJ, fK, fL, fM int32
	var fN, fO, fP, fQ, fR, bn, cd, e, c, dR, bB, bg, o, A, t, u int32
	var jT, ce, fS, fT, dS, dT, cf, jU, dU, cg, fU, fV, a9, ch, ax, J int32
	var bC, jV, fW, jW, jX, fX, jY, dV, bD, ay, jZ, ci, j0, fY, fZ, cj int32
	var j1, j2, ck, dW, j3, f0, j4, j5, j6, j7, j8, j9, ka, ba, kb, kc int32
	var kd, ke, kf, kg, kh, f1, ki, f2, kj, kk, kl, f3, km, kn, f4, f5 int32
	var ko, kp, kq, kr, ks, kt, f6, ku, kv, kw, kx, ky, f7, kz, af, kA int32
	var f8, kB, f9, ga, gb, kC, dX, kD, dY, kE, dZ, bo, d0, gc, bE, gd int32
	var ge, kF, kG, gf, kH, kI, kJ, gg, kK, d1, gh, gi, kL, kM, gj, kN int32
	var d2, gk, gl, bb, bp, H, kO, d3, gm, bF, d4, gn, d5, bq, gp, gq int32
	var gr, bG, gs, gt, gu, d6, d7, gv, gw, d8, d9, ea, eb, ec, cl, cm int32
	var br, kP, gx, cn, co, bH, cp, kQ, ed, ee, cq, ef, eg, kR, kS, kT int32
	var bh, bi, az, F, eh, ei, bI, cr, kU, ej, kV, ek, gy, el, gz, kW int32
	var gA, kX, gB, gC, aA, am, an, bJ, ao, kY, gD, kZ, gE, gF, v, av int32
	var k0, k1, k2, gG, k3, em, bc, k4, cs, k5, k6, k7, ct, k8, gH, k9 int32
	var la, lb, lc, ld, le, lf, bd, lg, lh, li, lj, lk, ll, lm, gI, ln int32
	var gJ, lo, lp, lq, gK, lr, ls, gL, gM, lt, lu, lv, lw, lx, ly, gN int32
	var lz, lA, lB, lC, lD, gO, lE, ap, lF, gP, gQ, lG, gR, lH, en, lI int32
	var eo, lJ, ep, aB, gS, gT, bK, gU, gV, bL, gW, gX, lK, lL, gY, lM int32
	var lN, lO, gZ, lP, bM, g0, lQ, eq, g1, g2, lR, lS, g3, g4, er, cu int32
	var es, et, eu, g5, g6, g7, g8, g9, ha, hb, bj, bN, K, bs, be, cv int32
	var lT, ev, hc, bO, ew, hd, ex, bt, he, hf, hg, bP, hh, hi, hj, ey int32
	var ez, hk, hl, eA, eB, eC, eD, eE, cw, cx, bu, cy, cz, eF, lU, hm int32
	var cA, cB, bQ, cC, cD, cE, lV, eG, eH, cF, eI, eJ, eK, eL, lW, lX int32
	var lY, eM, eN, eO, eP, eQ, eR, hn, cG, eS, eT, cH, cI, eU, eV, eW int32
	var eX, eY, eZ, e0, e1, cJ, e2, cK, e3, e4, cL, e5, e6, e7, lZ, cM int32
	var l6, l7, l8, ho, P, Q, R, S, T, U, aq, ar, as, at, I, au int32
	var ag, ah, V, W, X, Y, G, Z, L, ai, N, aa, O, ab, ac, ad int32
	var ae, l9, e8, cN, hp, cO, hq, bv, bk, hr, cP, ma, mb, mc, md, e9 int32
	var hs, ht, hu, bw, hv, fa, hw, hx, fb, hy, hz, hA, hB, hC, hD, bR int32
	var bS, bT, bU, bV, bW, cQ, cR, cS, cT, cU, cV, cW, cX, cY, bX, bY int32
	var bZ, cZ, b0, c0, c1, c2, c3, c4, c5, c6, c7, c8, me, hE, mf, mg int32
	var mh, mi, mj, mk, ml, hF, mm, mn, mo, mp, mq, mr, ms, hG, mt, mu int32
	var hH, hI, fc, mv, hJ, hK, mw, mx, my, mz, mA, mB, mC, hL, mD, mE int32
	var mF, mG, mH, mI, mJ, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, mK, mL, mM, mN, mO, mP, C, mQ, mR, mS, c9, da, db, dc int32
	var dd, de, df, fd, dg, dh, mT, hM, hN, hO, hP, hQ, hR, hS, hT, hU int32
	var hV, mU, b1, di, dj, dk, dl, bl, fe, ff, fg, b2, mV, fh, mW, bx int32
	var fi, fj, mX, mY, hW, mZ, hX, m0, hY, hZ, h0, h1, h2, h3, h4, h5 int32
	var h6, h7, m1, m2, m3, m4, m5, m6, a5, m7, m8, m9 int32
	var h8, na, nb, fk, fl, dm, h9, x, y, dn, do, fm, fn, aj, ak, dp int64
	var dq, dr, a6, a7 int64
	E = 0
	h8 = 0
	ia = m.G1
	if ia == 2 {
		goto y
	}
	f = l0
	g = l1
	h = l2
	i = l3
	ds = l4
	dt = l5
	fo = E
	fp = E
	fq = E
z:
	ip = m.G1
	if ip == 2 {
		goto A
	}
	j = E
B:
	iw = m.G1
	if iw == 0 {
		goto C
	}
	by = ds
	d = dt
	k = fo
	b5 = fp
	n = fq
D:
	iB = m.G1
	if iB == 0 {
		goto E
	}
	p = by
	r = b5
F:
	iD = m.G1
	ft = 0
	if base.B2i32(iD == ft)|base.B2i32(j == ft) != 0 {
		goto G
	}
	hM = f
	hN = g
	hO = h
	hP = i
	hQ = p
	hR = d
	hS = k
	hT = j
	hU = r
	hV = n
H:
	mU = m.G1
	if mU == 0 {
		goto I
	}
	b1 = hM
	di = hN
	dj = hO
	dk = hP
	dl = hQ
	bl = hR
	fe = hS
	ff = hT
	fg = hU
	b2 = hV
j:
	mV = m.G1
	if mV == 0 {
		goto J
	}
	fi = dl
	fj = fg
K:
	mX = m.G1
	if base.B2i32(mX == 0)|base.B2i32(ff == 1) != 0 {
		goto L
	}
	hX = b1
M:
	m0 = m.G1
	if m0 == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id - 36
	ie = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(ie)))
	ig = *(*int32)(unsafe.Add(a, uint32(aw)))
	ih = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ii = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	ij = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	ik = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	il = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	im = *(*int32)(unsafe.Add(a, uint32(aw)+24))
	in = *(*int32)(unsafe.Add(a, uint32(aw)+28))
	io = *(*int32)(unsafe.Add(a, uint32(aw)+32))
	f = ig
	g = ih
	h = ii
	i = ij
	ds = ik
	dt = il
	fo = io
	fp = im
	fq = in
	goto z
k:
	m1 = m.G2
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	*(*int32)(unsafe.Add(a, uint32(m2))) = h7
	m3 = m.G2
	m4 = m.G2
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	*(*int32)(unsafe.Add(a, uint32(m3))) = m5 + 4
	m6 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(m6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = hY
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = hZ
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = h0
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = h1
	*(*int32)(unsafe.Add(a, uint32(a5)+16)) = h2
	*(*int32)(unsafe.Add(a, uint32(a5)+20)) = h3
	*(*int32)(unsafe.Add(a, uint32(a5)+24)) = h5
	*(*int32)(unsafe.Add(a, uint32(a5)+28)) = h6
	*(*int32)(unsafe.Add(a, uint32(a5)+32)) = h4
	m7 = m.G2
	m8 = m.G2
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	*(*int32)(unsafe.Add(a, uint32(m7))) = m9 + 36
	m.StepsLeft = b
	return 0
A:
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is - 4
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	j = iv
	goto B
C:
	b3 = ds
	al = dt
	bm = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	du = al & 3
	switch du - 1 {
	case 0, 2:
		goto g
	default:
	}
	if al&255 == 14 {
		goto g
	}
	if al == 0 {
		goto l
	}
	if du != 0 {
		goto l
	}
	ix = *(*int32)(unsafe.Add(a, uint32(al)))
	if ix&31 == 20 {
		goto g
	}
l:
	fr = al + 20
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(al+16))))
	if iy&1 == 0 {
		goto O
	}
	dv = fr
P:
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(dv))))
	if dw&2048 != 0 {
		goto Q
	}
	b4 = bm
R:
	dx = dv + 4
	dy = int32(uint32(dw&512) >> 9)
	switch dw&255 - 1 {
	case 0:
		goto S
	case 1, 2:
		goto T
	default:
	}
	b3 = dy
	al = dx | 1
	bm = b4
	goto f
U:
	by = b3
	d = al
	k = bm
	b5 = base.B2i32(bm == 0)
	n = du
	goto D
g:
	goto U
O:
	iz = *(*int32)(unsafe.Add(a, uint32(fr)))
	dv = iz
	goto P
Q:
	b4 = al
	goto R
T:
	iA = *(*int32)(unsafe.Add(a, uint32(dx)))
	b3 = dy
	al = iA
	bm = b4
	goto f
S:
	b3 = dy
	al = dx | 3
	bm = b4
	goto f
E:
	if b5 != 0 {
		b1 = f
		di = g
		dj = h
		dk = i
		dl = by
		bl = d
		fe = k
		ff = j
		fg = b5
		b2 = n
		goto j
	}
	fs = d & 3
	switch fs - 1 {
	case 0:
		bz = E
		goto c
	default:
	case 2:
		goto V
	}
	if d&255 != 14 {
		goto W
	}
X:
	b6 = 2
Y:
	if b6 != 0 {
		b1 = f
		di = g
		dj = h
		dk = i
		dl = by
		bl = d
		fe = k
		ff = j
		fg = b6
		b2 = n
		goto j
	}
	p = by & 1
	r = b6
	goto F
c:
	b6 = bz
	goto Y
V:
	bz = 1
	goto c
W:
	dz = 3
	if d == 0 {
		bz = dz
		goto c
	}
	if fs != 0 {
		bz = dz
		goto c
	}
	iC = *(*int32)(unsafe.Add(a, uint32(d)))
	if iC&31 != 20 {
		bz = dz
		goto c
	}
	goto X
G:
	iE = m.G1
	if iE == 2 {
		goto Z
	}
	b7 = d
	a8 = i
	dA = E
	dB = E
	b8 = k
	D = h
	dC = E
	b9 = E
	dD = E
	dE = E
	dF = E
	l = f
	s = g
	dG = E
	q = p
	dH = E
	dI = E
	dJ = E
	fk = h8
	fl = h8
aa:
	i1 = m.G1
	if i1 == 2 {
		goto ab
	}
	w = E
ac:
	i8 = m.G1
	fu = 0
	if base.B2i32(i8 == fu)|base.B2i32(w == fu) != 0 {
		goto ad
	}
	z = dJ
ae:
	jS = m.G1
	if jS == 0 {
		goto af
	}
	bn = b7
	cd = dA
	e = dB
	c = b8
	dR = dC
	bB = dD
	bg = dE
	o = dF
	A = dG
	t = dH
	u = dI
	x = fk
	y = fl
ag:
	jT = m.G1
	if jT == 0 {
		goto ah
	}
	a9 = bn
	ch = cd
	ax = dR
	J = b9
	bC = bB
ai:
	jV = m.G1
	if base.B2i32(jV == 0)|base.B2i32(w == 1) != 0 {
		goto aj
	}
ak:
	jX = m.G1
	if jX == 0 {
		goto al
	}
	dV = a8
	bD = ch
	ay = bg
am:
	jZ = m.G1
	if jZ == 0 {
		goto an
	}
	ci = dV
ao:
	j0 = m.G1
	if j0 == 0 {
		goto ap
	}
	ck = ci
	dW = bD
aq:
	j3 = m.G1
	if base.B2i32(j3 == 0)|base.B2i32(w == 2) != 0 {
		goto ar
	}
	af = a9
as:
	kA = m.G1
	if kA == 0 {
		goto at
	}
	gk = ck
	gl = dW
au:
	bb = af
	bp = gk
	H = gl
e:
	kO = m.G1
	if kO == 0 {
		goto av
	}
	cl = bb
	cm = bp
	br = H
aw:
	kP = m.G1
	if kP == 0 {
		goto ax
	}
	cn = cl
	co = cm
	bH = br
	cp = bC
ay:
	kQ = m.G1
	if kQ == 0 {
		goto az
	}
	ed = cn
	ee = co
	cq = bH
	ef = D
	eg = cp
aA:
	kR = m.G1
	if base.B2i32(kR == 0)|base.B2i32(w == 3) != 0 {
		goto aB
	}
aC:
	kT = m.G1
	if kT == 0 {
		goto aD
	}
	bh = ed
	bi = ee
	az = cq
	F = ef
	eh = ax
	ei = J
	bI = eg
	cr = ay
m:
	kU = m.G1
	if kU == 0 {
		goto aE
	}
	aA = bh
	am = eh
	an = ei
	bJ = bI
	ao = cr
aF:
	kY = m.G1
	if kY == 0 {
		goto aG
	}
	v = e
	av = bJ
aH:
	k0 = m.G1
	if base.B2i32(k0 == 0)|base.B2i32(w == 4) != 0 {
		goto aI
	}
aJ:
	k2 = m.G1
	if k2 == 0 {
		goto aK
	}
	em = bi
	bc = az
aL:
	k4 = m.G1
	if k4 == 0 {
		goto aM
	}
	cs = em
aN:
	k5 = m.G1
	if k5 == 0 {
		goto aO
	}
	ct = cs
aP:
	k8 = m.G1
	if base.B2i32(k8 == 0)|base.B2i32(w == 5) != 0 {
		goto aQ
	}
	ap = ct
aR:
	lF = m.G1
	if lF == 0 {
		goto aS
	}
	g6 = aA
	g7 = ap
	g8 = bc
	g9 = am
	ha = an
	hb = av
aT:
	bj = g6
	bN = g7
	K = g8
	bs = g9
	be = ha
	cv = hb
h:
	lT = m.G1
	if lT == 0 {
		goto aU
	}
	cw = bj
	cx = bN
	bu = K
	cy = bs
	cz = be
	eF = cv
aV:
	lU = m.G1
	if lU == 0 {
		goto aW
	}
	cA = cw
	cB = cx
	bQ = bu
	cC = cy
	cD = cz
	cE = eF
aX:
	lV = m.G1
	if lV == 0 {
		goto aY
	}
	eG = cA
	eH = cB
	cF = bQ
	eI = F
	eJ = cC
	eK = cD
	eL = cE
aZ:
	lW = m.G1
	if base.B2i32(lW == 0)|base.B2i32(w == 6) != 0 {
		goto a0
	}
a1:
	lY = m.G1
	if lY == 0 {
		goto a2
	}
	eM = f
	eN = g
	eO = h
	eP = i
	eQ = p
	eR = d
	hn = eG
	cG = eH
	eS = cF
	eT = v
	cH = c
	cI = eI
	eU = eJ
	eV = eK
	eW = eL
	eX = k
	eY = j
	eZ = r
	e0 = ao
	e1 = n
	cJ = o
	e2 = w
	cK = l
	e3 = s
	e4 = A
	cL = q
	e5 = t
	e6 = u
	e7 = z
	fm = x
	fn = y
a3:
	lZ = m.G1
	if lZ != 0 {
		goto a4
	}
	cM = cL ^ 1
a5:
	l6 = m.G1
	if base.B2i32(l6 == 0)|base.B2i32(e2 == 7) != 0 {
		goto a6
	}
	ho = eW
a7:
	P = eM
	Q = eN
	R = eO
	S = eP
	T = eQ
	U = eR
	aq = cM
	ar = cG
	as = eS
	at = eT
	I = cH
	au = cI
	ag = eU
	ah = eV
	V = ho
	W = eX
	X = eY
	Y = eZ
	G = e0
	Z = e1
	L = cJ
	ai = e2
	N = cK
	aa = e3
	O = e4
	ab = cL
	ac = e5
	ad = e6
	ae = e7
	aj = fm
	ak = fn
a:
	l9 = m.G1
	if l9 == 0 {
		goto a8
	}
	bR = P
	bS = Q
	bT = R
	bU = S
	bV = T
	bW = U
	cQ = aq
	cR = ar
	cS = as
	cT = at
	cU = I
	cV = au
	cW = ag
	cX = ah
	cY = V
	bX = W
	bY = X
	bZ = Y
	cZ = G
	b0 = Z
	c0 = L
	c1 = ai
	c2 = N
	c3 = aa
	c4 = O
	c5 = ab
	c6 = ac
	c7 = ad
	c8 = ae
	dq = aj
	dr = ak
i:
	me = m.G1
	if base.B2i32(me == 0)|base.B2i32(c1 == 8) != 0 {
		goto a9
	}
ba:
	mJ = m.G1
	if mJ == 0 {
		goto bb
	}
	c9 = bR
	da = bS
	db = bT
	dc = bU
	dd = bV
	de = bW
	df = bX
	fd = bY
	dg = bZ
	dh = b0
n:
	mT = m.G1
	if mT == 1 {
		hY = c9
		hZ = da
		h0 = db
		h1 = dc
		h2 = dd
		h3 = de
		h4 = df
		h5 = dg
		h6 = dh
		h7 = 0
		goto k
	}
	hM = c9
	hN = da
	hO = db
	hP = dc
	hQ = dd
	hR = de
	hS = df
	hT = fd
	hU = dg
	hV = dh
	goto H
Z:
	iF = m.G2
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = iH - 88
	iI = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(iI)))
	iJ = *(*int32)(unsafe.Add(a, uint32(B)))
	iK = *(*int32)(unsafe.Add(a, uint32(B)+8))
	iL = *(*int32)(unsafe.Add(a, uint32(B)+12))
	iM = *(*int32)(unsafe.Add(a, uint32(B)+16))
	iN = *(*int32)(unsafe.Add(a, uint32(B)+24))
	iO = *(*int32)(unsafe.Add(a, uint32(B)+28))
	iP = *(*int32)(unsafe.Add(a, uint32(B)+32))
	iQ = *(*int32)(unsafe.Add(a, uint32(B)+36))
	iR = *(*int32)(unsafe.Add(a, uint32(B)+40))
	iS = *(*int32)(unsafe.Add(a, uint32(B)+44))
	iT = *(*int32)(unsafe.Add(a, uint32(B)+48))
	iU = *(*int32)(unsafe.Add(a, uint32(B)+52))
	iV = *(*int32)(unsafe.Add(a, uint32(B)+56))
	na = *(*int64)(unsafe.Add(a, uint32(B)+60))
	iW = *(*int32)(unsafe.Add(a, uint32(B)+68))
	iX = *(*int32)(unsafe.Add(a, uint32(B)+72))
	iY = *(*int32)(unsafe.Add(a, uint32(B)+76))
	nb = *(*int64)(unsafe.Add(a, uint32(B)+80))
	iZ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	i0 = *(*int32)(unsafe.Add(a, uint32(B)+20))
	b7 = i0
	a8 = iL
	dA = iO
	dB = iP
	b8 = iN
	D = iK
	dC = iQ
	b9 = iR
	dD = iS
	dE = iT
	dF = iU
	l = iJ
	s = iZ
	dG = iV
	q = iM
	dH = iW
	dI = iX
	dJ = iY
	fk = na
	fl = nb
	goto aa
b:
	mK = m.G2
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	*(*int32)(unsafe.Add(a, uint32(mL))) = a4
	mM = m.G2
	mN = m.G2
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	*(*int32)(unsafe.Add(a, uint32(mM))) = mO + 4
	mP = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(mP)))
	*(*int32)(unsafe.Add(a, uint32(C))) = aX
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aJ
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = a0
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = aI
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = aM
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = aK
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = aL
	*(*int32)(unsafe.Add(a, uint32(C)+36)) = aO
	*(*int32)(unsafe.Add(a, uint32(C)+40)) = aP
	*(*int32)(unsafe.Add(a, uint32(C)+44)) = aQ
	*(*int32)(unsafe.Add(a, uint32(C)+48)) = aU
	*(*int32)(unsafe.Add(a, uint32(C)+52)) = aW
	*(*int32)(unsafe.Add(a, uint32(C)+56)) = aZ
	*(*int64)(unsafe.Add(a, uint32(C)+60)) = a6
	*(*int32)(unsafe.Add(a, uint32(C)+68)) = a1
	*(*int32)(unsafe.Add(a, uint32(C)+72)) = a2
	*(*int32)(unsafe.Add(a, uint32(C)+76)) = a3
	*(*int64)(unsafe.Add(a, uint32(C)+80)) = a7
	mQ = m.G2
	mR = m.G2
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	*(*int32)(unsafe.Add(a, uint32(mQ))) = mS + 88
	c9 = aC
	da = aD
	db = aE
	dc = aF
	dd = aG
	de = aH
	df = aR
	fd = aS
	dg = aT
	dh = aV
	goto n
ab:
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 - 4
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	w = i7
	goto ac
ad:
	ca = 0
	i9 = m.G1
	if i9 == 2 {
		goto bc
	}
	bf = b8
	fv = ca
	fw = ca
bd:
	jh = m.G1
	if jh == 2 {
		goto be
	}
	dL = ca
bf:
	jo = m.G1
	if jo == 0 {
		goto bg
	}
	dN = fv
	bA = fw
	fz = ca
bh:
	js = m.G1
	if js == 0 {
		goto bi
	}
	cb = dN
bj:
	jv = m.G1
	if cb != 0 {
		goto bk
	}
	fA = 1
bl:
	dO = 0
	jw = m.G1
	if base.B2i32(jw == dO)|base.B2i32(dL == dO) != 0 {
		goto bm
	}
	fB = dO
bn:
	if fB != 0 {
		goto bo
	}
bp:
	jy = m.G1
	if jy == 0 {
		goto bq
	}
	dP = bA
br:
	jA = m.G1
	if base.B2i32(jA == 0)|base.B2i32(dL == 1) != 0 {
		goto bs
	}
	cc = bf
bt:
	jD = m.G1
	if jD == 0 {
		goto bu
	}
	fE = cb
bv:
	fF = fE
bw:
	jH = m.G1
	if jH == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	jR = m.G1
	if jR == 1 {
		aC = f
		aD = g
		aE = h
		aF = i
		aG = p
		aH = d
		aI = b7
		aJ = a8
		aK = dA
		aL = dB
		aM = b8
		aN = D
		aO = dC
		aP = b9
		aQ = dD
		aR = k
		aS = j
		aT = r
		aU = dE
		aV = n
		aW = dF
		aX = l
		aY = s
		aZ = dG
		a0 = q
		a1 = dH
		a2 = dI
		a3 = dJ
		a6 = fk
		a7 = fl
		a4 = 0
		goto b
	}
	z = fI
	goto ae
bc:
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc - 12
	jd = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(jd)))
	je = *(*int32)(unsafe.Add(a, uint32(dK)))
	jf = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	jg = *(*int32)(unsafe.Add(a, uint32(dK)+8))
	bf = je
	fv = jg
	fw = jf
	goto bd
p:
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = fH
	jK = m.G2
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = jM + 4
	jN = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = bf
	*(*int32)(unsafe.Add(a, uint32(dQ)+4)) = fG
	*(*int32)(unsafe.Add(a, uint32(dQ)+8)) = cb
	jO = m.G2
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = jQ + 12
	fI = 0
	goto o
be:
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk - 4
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	dL = jn
	goto bf
bg:
	fx = bf + 20
	fy = 0
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(bf+16))))
	if jp&1 == fy {
		goto by
	}
	dM = fx
bz:
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(dM)+1)))
	dN = fy
	bA = dM
	fz = base.B2i32(jr&8 == 0)
	goto bh
by:
	jq = *(*int32)(unsafe.Add(a, uint32(fx)))
	dM = jq
	goto bz
bi:
	if fz != 0 {
		fF = dN
		goto bw
	}
	jt = *(*int32)(unsafe.Add(a, uint32(bA+12)))
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(jt)+2)))
	cb = ju & 64
	goto bj
bk:
	fA = jv
	goto bl
bm:
	fB = fA
	goto bn
bo:
	m.StepsLeft = b - 1
	Fn6407(m, bf, bA)
	a = m.M
	b = m.StepsLeft
	jx = m.G1
	if jx == 1 {
		fG = bA
		fH = 0
		goto p
	}
	goto bp
bq:
	jz = *(*int32)(unsafe.Add(a, _consts[72]))
	dP = jz
	goto br
bs:
	m.StepsLeft = b - 1
	jB = Fn8487(m, bf, dP)
	a = m.M
	b = m.StepsLeft
	fC = 1
	jC = m.G1
	if jC == fC {
		fG = dP
		fH = fC
		goto p
	}
	cc = jB
	goto bt
bu:
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+1)))
	if jE&32 != 0 {
		goto bA
	}
	jF = *(*int32)(unsafe.Add(a, uint32(cc+20)))
	fD = jF
bB:
	jG = *(*int32)(unsafe.Add(a, uint32(fD+4)))
	fE = jG
	goto bv
bA:
	fD = cc + 12
	goto bB
bx:
	fI = fF
	goto o
af:
	fJ = b7 & -4
	fK = *(*int32)(unsafe.Add(a, uint32(fJ+8)))
	fL = 4
	fM = *(*int32)(unsafe.Add(a, uint32(fK+fL)))
	fN = 16
	fO = fM + fN
	dm = *(*int64)(unsafe.Add(a, uint32(fO)))
	fP = base.I32_wrap_i64(dm)
	h9 = dm & 1
	fQ = *(*int32)(unsafe.Add(a, uint32(s+fL)))
	fR = *(*int32)(unsafe.Add(a, uint32(D+fN)))
	bn = fM
	cd = fP
	e = int32(uint32(fP) >> 24)
	c = fQ - fR<<2
	dR = fO
	bB = base.B2i32(h9 == 0)
	bg = base.I32_wrap_i64(int64(uint64(dm) >> 40))
	o = fK
	A = fJ
	t = fQ
	u = fR
	x = dm
	y = h9
	goto ag
ah:
	if bB != 0 {
		bh = bn
		bi = a8
		az = cd
		F = D
		eh = dR
		ei = b9
		bI = bB
		cr = bg
		goto m
	}
	ce = base.I32_wrap_i64(int64(uint64(x) >> 8))
	fS = ce & 24958
	if fS != 0 {
		bh = bn
		bi = a8
		az = cd
		F = D
		eh = fS
		ei = ce
		bI = bB
		cr = bg
		goto m
	}
	fT = 8
	dS = *(*int32)(unsafe.Add(a, uint32(l+fT)))
	dT = 28
	cf = dS - dT
	jU = *(*int32)(unsafe.Add(a, uint32(bn+fT)))
	dU = 2
	cg = jU<<(uint(dU)%32) + c
	fU = *(*int32)(unsafe.Add(a, uint32(bn+4)))
	fV = base.B2i32(uint32(cf) <= uint32(cg+fU<<(uint(dU)%32)+dT))
	if uint32(cf) <= uint32(cg+fU<<(uint(dU)%32)+dT) {
		bR = f
		bS = g
		bT = h
		bU = i
		bV = p
		bW = d
		cQ = fV
		cR = a8
		cS = dS
		cT = e
		cU = c
		cV = D
		cW = cf
		cX = ce
		cY = cg
		bX = k
		bY = j
		bZ = r
		cZ = bg
		b0 = n
		c0 = o
		c1 = w
		c2 = l
		c3 = s
		c4 = A
		c5 = q
		c6 = t
		c7 = u
		c8 = z
		dq = x
		dr = y
		goto i
	}
	a9 = fV
	ch = dS
	ax = cf
	J = ce
	bC = cg
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn8908(m, ch, D, a8, e)
	a = m.M
	b = m.StepsLeft
	fW = 1
	jW = m.G1
	if jW == fW {
		aC = f
		aD = g
		aE = h
		aF = i
		aG = p
		aH = d
		aI = a9
		aJ = a8
		aK = ch
		aL = e
		aM = c
		aN = D
		aO = ax
		aP = J
		aQ = bC
		aR = k
		aS = j
		aT = r
		aU = bg
		aV = n
		aW = o
		aX = l
		aY = s
		aZ = A
		a0 = q
		a1 = t
		a2 = u
		a3 = z
		a6 = x
		a7 = y
		a4 = fW
		goto b
	}
	goto ak
al:
	fX = D + 16
	jY = *(*int32)(unsafe.Add(a, uint32(fX)))
	dV = fX
	bD = jY
	ay = bg & 255
	goto am
an:
	if q != 0 {
		cl = a9
		cm = dV
		br = bD
		goto aw
	}
	ci = base.B2i32(bD != 1)
	goto ao
ap:
	if ci != 0 {
		bb = a9
		bp = ci
		H = bD
		goto e
	}
	fY = 0
	fZ = base.B2i32(J&128 == fY)
	if fZ == fY {
		goto bC
	}
	cj = 1
	j1 = base.B2i32(J&cj == 0)
	if J&cj == 0 {
		bb = a9
		bp = j1
		H = cj
		goto e
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(c)))
	ck = j2
	dW = cj
	goto aq
bC:
	bb = a9
	bp = fZ
	H = 1
	goto e
ar:
	f0 = 0
	j4 = m.G1
	if j4 == 2 {
		goto bD
	}
	ba = ck
bE:
	kb = m.G1
	if kb == 2 {
		goto bF
	}
	f1 = f0
bG:
	ki = m.G1
	if ki != 0 {
		goto bH
	}
	f2 = base.B2i32(ba == 0)
bI:
	kj = m.G1
	if kj == 0 {
		goto bJ
	}
bK:
	kl = m.G1
	f3 = 0
	if base.B2i32(kl == f3)|base.B2i32(f1 == f3) != 0 {
		goto bL
	}
	f4 = ba
bM:
	f5 = f4
bN:
	ko = m.G1
	if ko == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	kz = m.G1
	if kz == 1 {
		aC = f
		aD = g
		aE = h
		aF = i
		aG = p
		aH = d
		aI = a9
		aJ = ck
		aK = dW
		aL = e
		aM = c
		aN = D
		aO = ax
		aP = J
		aQ = bC
		aR = k
		aS = j
		aT = r
		aU = ay
		aV = n
		aW = o
		aX = l
		aY = s
		aZ = A
		a0 = q
		a1 = t
		a2 = u
		a3 = z
		a6 = x
		a7 = y
		a4 = 2
		goto b
	}
	af = f7
	goto as
bD:
	j5 = m.G2
	j6 = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(j5))) = j7 - 4
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	ba = ka
	goto bE
bP:
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(kq))) = 0
	kr = m.G2
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	f6 = 4
	*(*int32)(unsafe.Add(a, uint32(kr))) = kt + f6
	ku = m.G2
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	*(*int32)(unsafe.Add(a, uint32(kv))) = ba
	kw = m.G2
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = ky + f6
	f7 = 0
	goto q
bF:
	kc = m.G2
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = ke - 4
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	f1 = kh
	goto bG
bH:
	f2 = f0
	goto bI
bJ:
	if f2 != 0 {
		goto r
	}
	if ba&3 != 0 {
		goto r
	}
	kk = *(*int32)(unsafe.Add(a, uint32(ba)))
	if kk&31 == 7 {
		f5 = ba
		goto bN
	}
r:
	goto bK
bL:
	m.StepsLeft = b - 1
	km = Fn6096(m, ba, 7, 16781400, 3361)
	a = m.M
	b = m.StepsLeft
	kn = m.G1
	if kn == 1 {
		goto bP
	}
	f4 = km
	goto bM
bO:
	f7 = f5
	goto q
at:
	if af == 2 {
		goto bQ
	}
	f9 = D + 16
	ga = 0
	gb = *(*int32)(unsafe.Add(a, uint32(af)))
	if gb&8192 != 0 {
		goto bR
	}
	kC = *(*int32)(unsafe.Add(a, uint32(af+12)))
	dX = kC
bS:
	kD = *(*int32)(unsafe.Add(a, uint32(o+4)))
	dY = *(*int32)(unsafe.Add(a, uint32(kD+16)))
	if dY&1 == 0 {
		goto bT
	}
	dZ = int32(uint32(dY) >> 24)
bU:
	if dX < dZ {
		goto bV
	}
	bo = dZ
bW:
	if bo <= 0 {
		goto bX
	}
	d0 = af + 12
	if bo != 1 {
		goto bY
	}
	gh = ga
bZ:
	gi = gh << 2
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(af)+1)))
	if kL&32 != 0 {
		goto b0
	}
	kM = *(*int32)(unsafe.Add(a, uint32(af+20)))
	gj = kM
b1:
	kN = *(*int32)(unsafe.Add(a, uint32(gj+gi)))
	*(*int32)(unsafe.Add(a, uint32(c+gi))) = kN
b2:
	d2 = bo
b3:
	*(*int32)(unsafe.Add(a, uint32(f9))) = d2
	gk = f9
	gl = d2
	goto au
bQ:
	f8 = D + 16
	kB = *(*int32)(unsafe.Add(a, uint32(f8)))
	bb = af
	bp = f8
	H = kB
	goto e
bR:
	dX = int32(uint32(gb)>>15) & 127
	goto bS
bT:
	kE = *(*int32)(unsafe.Add(a, uint32(dY+8)))
	dZ = kE
	goto bU
bV:
	bo = dX
	goto bW
bX:
	d2 = 0
	goto b3
bY:
	gc = af + 20
	bE = 4
	gd = ga
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ge = c + bE
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(af)+1)))
	if kF&32 != 0 {
		goto b5
	}
	kG = *(*int32)(unsafe.Add(a, uint32(gc)))
	gf = kG
b6:
	kH = *(*int32)(unsafe.Add(a, uint32(gf+bE-4)))
	*(*int32)(unsafe.Add(a, uint32(ge-4))) = kH
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(af)+1)))
	if kI&32 != 0 {
		goto b7
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(gc)))
	gg = kJ
b8:
	kK = *(*int32)(unsafe.Add(a, uint32(gg+bE)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = kK
	d1 = gd + 2
	if bo&2147483646 != d1 {
		bE = bE + 8
		gd = d1
		goto b4
	}
	if bo&1 == 0 {
		goto b2
	}
	gh = d1
	goto bZ
b5:
	gf = d0
	goto b6
b7:
	gg = d0
	goto b8
b0:
	gj = d0
	goto b1
av:
	d3 = 0
	if H == e {
		P = f
		Q = g
		R = h
		S = i
		T = p
		U = d
		aq = bb
		ar = bp
		as = H
		at = e
		I = c
		au = D
		ag = ax
		ah = J
		V = d3
		W = k
		X = j
		Y = r
		G = ay
		Z = n
		L = o
		ai = w
		N = l
		aa = s
		O = A
		ab = q
		ac = t
		ad = u
		ae = z
		aj = x
		ak = y
		goto a
	}
	gm = base.B2i32(e <= H)
	if e <= H {
		cn = bb
		co = gm
		bH = H
		cp = d3
		goto ay
	}
	bF = e - H
	if bF <= 0 {
		d9 = bb
		ea = gm
		eb = bF
		ec = J
		goto s
	}
	d4 = bF & 7
	if uint32(H-e) <= 4294967288 {
		goto b9
	}
	gs = bF
	gt = J
	gu = 0
ca:
	d6 = 2
	d7 = t + (gu<<(uint(d6)%32) + H<<(uint(d6)%32) - u<<(uint(d6)%32))
	gv = d4
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = 2
	gw = d7 + 4
	d8 = gv - 1
	if d8 != 0 {
		d7 = gw
		gv = d8
		goto cb
	}
	d9 = gw
	ea = d8
	eb = gs
	ec = gt
s:
	*(*int32)(unsafe.Add(a, uint32(D+16))) = e
	P = f
	Q = g
	R = h
	S = i
	T = p
	U = d
	aq = d9
	ar = ea
	as = H
	at = e
	I = c
	au = D
	ag = eb
	ah = ec
	V = d3
	W = k
	X = j
	Y = r
	G = ay
	Z = n
	L = o
	ai = w
	N = l
	aa = s
	O = A
	ab = q
	ac = t
	ad = u
	ae = z
	aj = x
	ak = y
	goto a
b9:
	gn = 0
	d5 = gn - bF&2147483640
	bq = c + H<<2
	gp = gn
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dn = 8589934594
	*(*int64)(unsafe.Add(a, uint32(bq))) = dn
	*(*int64)(unsafe.Add(a, uint32(bq+24))) = dn
	*(*int64)(unsafe.Add(a, uint32(bq+16))) = dn
	gq = 8
	*(*int64)(unsafe.Add(a, uint32(bq+gq))) = dn
	gr = bq + 32
	bG = gp - gq
	if bG != d5 {
		bq = gr
		gp = bG
		goto cc
	}
	if d4 == 0 {
		d9 = gr
		ea = d4
		eb = d5
		ec = bG
		goto s
	}
	gs = d5
	gt = bG
	gu = 0 - bG
	goto ca
ax:
	gx = base.B2i32(br != e)
	if br != e {
		ed = cl
		ee = cm
		cq = br
		ef = gx
		eg = bC
		goto aA
	}
	P = f
	Q = g
	R = h
	S = i
	T = p
	U = d
	aq = cl
	ar = cm
	as = br
	at = e
	I = c
	au = gx
	ag = ax
	ah = J
	V = 0
	W = k
	X = j
	Y = r
	G = ay
	Z = n
	L = o
	ai = w
	N = l
	aa = s
	O = A
	ab = q
	ac = t
	ad = u
	ae = z
	aj = x
	ak = y
	goto a
az:
	if uint32(bH) <= uint32(e) {
		P = f
		Q = g
		R = h
		S = i
		T = p
		U = d
		aq = cn
		ar = co
		as = bH
		at = e
		I = c
		au = D
		ag = ax
		ah = J
		V = cp
		W = k
		X = j
		Y = r
		G = ay
		Z = n
		L = o
		ai = w
		N = l
		aa = s
		O = A
		ab = q
		ac = t
		ad = u
		ae = z
		aj = x
		ak = y
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(D+16))) = e
	P = f
	Q = g
	R = h
	S = i
	T = p
	U = d
	aq = cn
	ar = co
	as = bH
	at = e
	I = c
	au = D
	ag = ax
	ah = J
	V = cp
	W = k
	X = j
	Y = r
	G = ay
	Z = n
	L = o
	ai = w
	N = l
	aa = s
	O = A
	ab = q
	ac = t
	ad = u
	ae = z
	aj = x
	ak = y
	goto a
aB:
	m.StepsLeft = b - 1
	Fn8938(m, l, o, 0, cq, e, e)
	a = m.M
	b = m.StepsLeft
	kS = m.G1
	if kS == 1 {
		aC = f
		aD = g
		aE = h
		aF = i
		aG = p
		aH = d
		aI = ed
		aJ = ee
		aK = cq
		aL = e
		aM = c
		aN = ef
		aO = ax
		aP = J
		aQ = eg
		aR = k
		aS = j
		aT = r
		aU = ay
		aV = n
		aW = o
		aX = l
		aY = s
		aZ = A
		a0 = q
		a1 = t
		a2 = u
		a3 = z
		a6 = x
		a7 = y
		a4 = 3
		goto b
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	ej = base.I32_wrap_i64(y)
	if ej == 0 {
		goto cd
	}
	ek = cr & 255
ce:
	gy = 8
	el = *(*int32)(unsafe.Add(a, uint32(l+gy)))
	gz = 28
	kW = *(*int32)(unsafe.Add(a, uint32(bh+gy)))
	gA = 2
	kX = *(*int32)(unsafe.Add(a, uint32(bh+4)))
	if uint32(el-gz) <= uint32(kW<<(uint(gA)%32)+c+kX<<(uint(gA)%32)+gz) {
		bR = f
		bS = g
		bT = h
		bU = i
		bV = p
		bW = d
		cQ = bh
		cR = bi
		cS = az
		cT = e
		cU = c
		cV = F
		cW = el
		cX = ej
		cY = bI
		bX = k
		bY = j
		bZ = r
		cZ = ek
		b0 = n
		c0 = o
		c1 = w
		c2 = l
		c3 = s
		c4 = A
		c5 = q
		c6 = t
		c7 = u
		c8 = z
		dq = x
		dr = y
		goto i
	}
	if bI != 0 {
		goto cf
	}
	gB = bh + 17
cg:
	gC = int32(*(*uint16)(unsafe.Add(a, uint32(gB))))
	aA = gC
	am = el
	an = ej
	bJ = gC & 24958
	ao = ek
	goto aF
cd:
	kV = *(*int32)(unsafe.Add(a, uint32(az+4)))
	ek = kV
	goto ce
cf:
	gB = az
	goto cg
aG:
	if bJ != 0 {
		eM = f
		eN = g
		eO = h
		eP = i
		eQ = p
		eR = d
		hn = aA
		cG = bi
		eS = az
		eT = e
		cH = c
		cI = F
		eU = am
		eV = an
		eW = bJ
		eX = k
		eY = j
		eZ = r
		e0 = ao
		e1 = n
		cJ = o
		e2 = w
		cK = l
		e3 = s
		e4 = A
		cL = q
		e5 = t
		e6 = u
		e7 = z
		fm = x
		fn = y
		goto a3
	}
	if an != 0 {
		goto ch
	}
	gD = az + 8
	kZ = *(*int32)(unsafe.Add(a, uint32(gD)))
	gE = gD
	gF = kZ
ci:
	v = gF
	av = gE
	goto aH
ch:
	gE = bJ
	gF = e
	goto ci
aI:
	m.StepsLeft = b - 1
	Fn8908(m, am, F, bi, v)
	a = m.M
	b = m.StepsLeft
	k1 = m.G1
	if k1 == 1 {
		aC = f
		aD = g
		aE = h
		aF = i
		aG = p
		aH = d
		aI = aA
		aJ = bi
		aK = az
		aL = v
		aM = c
		aN = F
		aO = am
		aP = an
		aQ = av
		aR = k
		aS = j
		aT = r
		aU = ao
		aV = n
		aW = o
		aX = l
		aY = s
		aZ = A
		a0 = q
		a1 = t
		a2 = u
		a3 = z
		a6 = x
		a7 = y
		a4 = 4
		goto b
	}
	goto aJ
aK:
	gG = F + 16
	k3 = *(*int32)(unsafe.Add(a, uint32(gG)))
	em = gG
	bc = k3
	goto aL
aM:
	if q != 0 {
		cw = aA
		cx = em
		bu = bc
		cy = am
		cz = an
		eF = av
		goto aV
	}
	cs = base.B2i32(aA&129 != 1)
	goto aN
aO:
	if cs != 0 {
		bj = aA
		bN = cs
		K = bc
		bs = am
		be = an
		cv = av
		goto h
	}
	k6 = base.B2i32(bc != 1)
	if bc != 1 {
		bj = aA
		bN = k6
		K = bc
		bs = am
		be = an
		cv = av
		goto h
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(c)))
	ct = k7
	goto aP
aQ:
	gH = 0
	k9 = m.G1
	if k9 == 2 {
		goto cj
	}
	bd = ct
ck:
	lg = m.G1
	if lg == 2 {
		goto cl
	}
	gI = gH
cm:
	ln = m.G1
	if ln != 0 {
		goto cn
	}
	gJ = base.B2i32(bd == 0)
co:
	lo = m.G1
	if lo == 0 {
		goto cp
	}
cq:
	lq = m.G1
	gK = 0
	if base.B2i32(lq == gK)|base.B2i32(gI == gK) != 0 {
		goto cr
	}
	gL = bd
cs:
	gM = gL
ct:
	lt = m.G1
	if lt == 0 {
		goto cu
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	lE = m.G1
	if lE == 1 {
		aC = f
		aD = g
		aE = h
		aF = i
		aG = p
		aH = d
		aI = aA
		aJ = ct
		aK = bc
		aL = v
		aM = c
		aN = F
		aO = am
		aP = an
		aQ = av
		aR = k
		aS = j
		aT = r
		aU = ao
		aV = n
		aW = o
		aX = l
		aY = s
		aZ = A
		a0 = q
		a1 = t
		a2 = u
		a3 = z
		a6 = x
		a7 = y
		a4 = 5
		goto b
	}
	ap = gO
	goto aR
cj:
	la = m.G2
	lb = m.G2
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(la))) = lc - 4
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	bd = lf
	goto ck
cv:
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lv))) = 0
	lw = m.G2
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	gN = 4
	*(*int32)(unsafe.Add(a, uint32(lw))) = ly + gN
	lz = m.G2
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = bd
	lB = m.G2
	lC = m.G2
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	*(*int32)(unsafe.Add(a, uint32(lB))) = lD + gN
	gO = 0
	goto t
cl:
	lh = m.G2
	li = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(lh))) = lj - 4
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	gI = lm
	goto cm
cn:
	gJ = gH
	goto co
cp:
	if gJ != 0 {
		goto u
	}
	if bd&3 != 0 {
		goto u
	}
	lp = *(*int32)(unsafe.Add(a, uint32(bd)))
	if lp&31 == 7 {
		gM = bd
		goto ct
	}
u:
	goto cq
cr:
	m.StepsLeft = b - 1
	lr = Fn6096(m, bd, 7, 16781400, 3361)
	a = m.M
	b = m.StepsLeft
	ls = m.G1
	if ls == 1 {
		goto cv
	}
	gL = lr
	goto cs
cu:
	gO = gM
	goto t
aS:
	gP = base.B2i32(ap != 2)
	if gP == 0 {
		goto cw
	}
	gR = *(*int32)(unsafe.Add(a, uint32(ap)))
	if gR&8192 != 0 {
		goto cx
	}
	lH = *(*int32)(unsafe.Add(a, uint32(ap+12)))
	en = lH
cy:
	lI = *(*int32)(unsafe.Add(a, uint32(o+4)))
	eo = *(*int32)(unsafe.Add(a, uint32(lI+16)))
	if eo&1 == 0 {
		goto cz
	}
	ep = int32(uint32(eo) >> 24)
cA:
	if en < ep {
		goto cB
	}
	aB = ep
cC:
	gS = 0
	gT = base.B2i32(gS < aB)
	if gT == gS {
		goto cD
	}
	bK = ap + 12
	gU = 0
	if aB != 1 {
		goto cE
	}
	eq = gU
	g1 = av
cF:
	g2 = eq << 2
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+1)))
	if lR&32 != 0 {
		goto cG
	}
	lS = *(*int32)(unsafe.Add(a, uint32(ap+20)))
	g3 = lS
cH:
	g4 = *(*int32)(unsafe.Add(a, uint32(g3+g2)))
	*(*int32)(unsafe.Add(a, uint32(c+g2))) = g4
	er = g4
	cu = aB
	es = bK
	et = eq
	eu = g1
v:
	g5 = F + 16
	*(*int32)(unsafe.Add(a, uint32(g5))) = cu
	g6 = er
	g7 = g5
	g8 = cu
	g9 = es
	ha = et
	hb = eu
	goto aT
cw:
	gQ = F + 16
	lG = *(*int32)(unsafe.Add(a, uint32(gQ)))
	bj = gP
	bN = gQ
	K = lG
	bs = am
	be = an
	cv = av
	goto h
cx:
	en = int32(uint32(gR)>>15) & 127
	goto cy
cz:
	lJ = *(*int32)(unsafe.Add(a, uint32(eo+8)))
	ep = lJ
	goto cA
cB:
	aB = en
	goto cC
cD:
	er = gT
	cu = 0
	es = am
	et = an
	eu = av
	goto v
cE:
	gV = ap + 20
	bL = 4
	gW = gU
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gX = bL + c
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+1)))
	if lK&32 != 0 {
		goto cJ
	}
	lL = *(*int32)(unsafe.Add(a, uint32(gV)))
	gY = lL
cK:
	lM = *(*int32)(unsafe.Add(a, uint32(gY+bL-4)))
	*(*int32)(unsafe.Add(a, uint32(gX-4))) = lM
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+1)))
	if lN&32 != 0 {
		goto cL
	}
	lO = *(*int32)(unsafe.Add(a, uint32(gV)))
	gZ = lO
cM:
	lP = *(*int32)(unsafe.Add(a, uint32(gZ+bL)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = lP
	bM = gW + 2
	g0 = base.B2i32(aB&2147483646 != bM)
	if aB&2147483646 != bM {
		bL = bL + 8
		gW = bM
		goto cI
	}
	lQ = base.B2i32(aB&1 == 0)
	if aB&1 == 0 {
		er = lQ
		cu = aB
		es = bK
		et = bM
		eu = g0
		goto v
	}
	eq = bM
	g1 = g0
	goto cF
cJ:
	gY = bK
	goto cK
cL:
	gZ = bK
	goto cM
cG:
	g3 = bK
	goto cH
aU:
	ev = 0
	if K == v {
		P = f
		Q = g
		R = h
		S = i
		T = p
		U = d
		aq = bj
		ar = bN
		as = K
		at = v
		I = c
		au = F
		ag = bs
		ah = be
		V = ev
		W = k
		X = j
		Y = r
		G = ao
		Z = n
		L = o
		ai = w
		N = l
		aa = s
		O = A
		ab = q
		ac = t
		ad = u
		ae = z
		aj = x
		ak = y
		goto a
	}
	hc = base.B2i32(v <= K)
	if v <= K {
		cA = bj
		cB = hc
		bQ = K
		cC = bs
		cD = be
		cE = ev
		goto aX
	}
	bO = v - K
	if bO <= 0 {
		eB = bj
		eC = hc
		eD = bO
		eE = be
		goto w
	}
	ew = bO & 7
	if uint32(K-v) <= 4294967288 {
		goto cN
	}
	hh = bO
	hi = be
	hj = 0
cO:
	ey = 2
	ez = t + (hj<<(uint(ey)%32) + K<<(uint(ey)%32) - u<<(uint(ey)%32))
	hk = ew
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ez))) = 2
	hl = ez + 4
	eA = hk - 1
	if eA != 0 {
		ez = hl
		hk = eA
		goto cP
	}
	eB = hl
	eC = eA
	eD = hh
	eE = hi
w:
	*(*int32)(unsafe.Add(a, uint32(F+16))) = v
	P = f
	Q = g
	R = h
	S = i
	T = p
	U = d
	aq = eB
	ar = eC
	as = K
	at = v
	I = c
	au = F
	ag = eD
	ah = eE
	V = ev
	W = k
	X = j
	Y = r
	G = ao
	Z = n
	L = o
	ai = w
	N = l
	aa = s
	O = A
	ab = q
	ac = t
	ad = u
	ae = z
	aj = x
	ak = y
	goto a
cN:
	hd = 0
	ex = hd - bO&2147483640
	bt = c + K<<2
	he = hd
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	do = 8589934594
	*(*int64)(unsafe.Add(a, uint32(bt))) = do
	*(*int64)(unsafe.Add(a, uint32(bt+24))) = do
	*(*int64)(unsafe.Add(a, uint32(bt+16))) = do
	hf = 8
	*(*int64)(unsafe.Add(a, uint32(bt+hf))) = do
	hg = bt + 32
	bP = he - hf
	if bP != ex {
		bt = hg
		he = bP
		goto cQ
	}
	if ew == 0 {
		eB = hg
		eC = ew
		eD = ex
		eE = bP
		goto w
	}
	hh = ex
	hi = bP
	hj = 0 - bP
	goto cO
aW:
	hm = base.B2i32(bu != v)
	if bu != v {
		eG = cw
		eH = cx
		cF = bu
		eI = hm
		eJ = cy
		eK = cz
		eL = eF
		goto aZ
	}
	P = f
	Q = g
	R = h
	S = i
	T = p
	U = d
	aq = cw
	ar = cx
	as = bu
	at = v
	I = c
	au = hm
	ag = cy
	ah = cz
	V = 0
	W = k
	X = j
	Y = r
	G = ao
	Z = n
	L = o
	ai = w
	N = l
	aa = s
	O = A
	ab = q
	ac = t
	ad = u
	ae = z
	aj = x
	ak = y
	goto a
aY:
	if bQ <= v {
		P = f
		Q = g
		R = h
		S = i
		T = p
		U = d
		aq = cA
		ar = cB
		as = bQ
		at = v
		I = c
		au = F
		ag = cC
		ah = cD
		V = cE
		W = k
		X = j
		Y = r
		G = ao
		Z = n
		L = o
		ai = w
		N = l
		aa = s
		O = A
		ab = q
		ac = t
		ad = u
		ae = z
		aj = x
		ak = y
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(F+16))) = v
	P = f
	Q = g
	R = h
	S = i
	T = p
	U = d
	aq = cA
	ar = cB
	as = bQ
	at = v
	I = c
	au = F
	ag = cC
	ah = cD
	V = cE
	W = k
	X = j
	Y = r
	G = ao
	Z = n
	L = o
	ai = w
	N = l
	aa = s
	O = A
	ab = q
	ac = t
	ad = u
	ae = z
	aj = x
	ak = y
	goto a
a0:
	m.StepsLeft = b - 1
	Fn8938(m, l, o, 0, cF, v, v)
	a = m.M
	b = m.StepsLeft
	lX = m.G1
	if lX == 1 {
		aC = f
		aD = g
		aE = h
		aF = i
		aG = p
		aH = d
		aI = eG
		aJ = eH
		aK = cF
		aL = v
		aM = c
		aN = eI
		aO = eJ
		aP = eK
		aQ = eL
		aR = k
		aS = j
		aT = r
		aU = ao
		aV = n
		aW = o
		aX = l
		aY = s
		aZ = A
		a0 = q
		a1 = t
		a2 = u
		a3 = z
		a6 = x
		a7 = y
		a4 = 6
		goto b
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	cM = hn
	goto a5
a6:
	m.StepsLeft = b - 1
	l7 = Fn8942(m, cK, cJ, cI, cG, cH, cM)
	a = m.M
	b = m.StepsLeft
	l8 = m.G1
	if l8 == 1 {
		aC = eM
		aD = eN
		aE = eO
		aF = eP
		aG = eQ
		aH = eR
		aI = cM
		aJ = cG
		aK = eS
		aL = eT
		aM = cH
		aN = cI
		aO = eU
		aP = eV
		aQ = eW
		aR = eX
		aS = eY
		aT = eZ
		aU = e0
		aV = e1
		aW = cJ
		aX = cK
		aY = e3
		aZ = e4
		a0 = cL
		a1 = e5
		a2 = e6
		a3 = e7
		a6 = fm
		a7 = fn
		a4 = 7
		goto b
	}
	ho = l7
	goto a7
a8:
	e8 = 4
	*(*int32)(unsafe.Add(a, uint32(aa+e8))) = I
	cN = *(*int32)(unsafe.Add(a, uint32(L+e8)))
	hp = 8
	cO = *(*int32)(unsafe.Add(a, uint32(cN+hp)))
	hq = 2
	bv = I + cO<<(uint(hq)%32)
	bk = *(*int32)(unsafe.Add(a, uint32(N+hp)))
	hr = 28
	cP = bk - hr
	ma = *(*int32)(unsafe.Add(a, uint32(cN+e8)))
	if uint32(cP) <= uint32(bv+ma<<(uint(hq)%32)+hr) {
		bR = P
		bS = Q
		bT = R
		bU = S
		bV = T
		bW = U
		cQ = cO
		cR = bv
		cS = cP
		cT = bk
		cU = I
		cV = cN
		cW = ag
		cX = ah
		cY = V
		bX = W
		bY = X
		bZ = Y
		cZ = G
		b0 = Z
		c0 = L
		c1 = ai
		c2 = N
		c3 = aa
		c4 = O
		c5 = ab
		c6 = ac
		c7 = ad
		c8 = ae
		dq = aj
		dr = ak
		goto i
	}
	mb = *(*int32)(unsafe.Add(a, uint32(O+4)))
	mc = *(*int32)(unsafe.Add(a, uint32(cN)))
	md = *(*int32)(unsafe.Add(a, uint32(O)))
	e9 = cO - G
	if e9 <= 0 {
		goto x
	}
	hs = e9 & 7
	if uint32(G-cO) <= 4294967288 {
		goto cR
	}
	hw = 0
cS:
	hx = 2
	fb = ac + (G<<2 + hw<<(uint(hx)%32) - ad<<(uint(hx)%32))
	hy = hs
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(fb))) = 2
	hz = hy - 1
	if hz != 0 {
		fb = fb + 4
		hy = hz
		goto cT
	}
x:
	*(*int32)(unsafe.Add(a, uint32(bv))) = ae
	hA = bv + 8
	if ab != 0 {
		goto cU
	}
	hB = 572653569
cV:
	*(*int32)(unsafe.Add(a, uint32(hA))) = hB
	*(*int32)(unsafe.Add(a, uint32(bv+4))) = mb | 1
	hC = 8
	*(*int64)(unsafe.Add(a, uint32(bk-hC))) = 0
	hD = 12
	*(*int32)(unsafe.Add(a, uint32(bk-hD))) = hA
	*(*int32)(unsafe.Add(a, uint32(bk-20))) = L
	*(*int32)(unsafe.Add(a, uint32(bk-24))) = bv + hD
	*(*int32)(unsafe.Add(a, uint32(cP))) = mc + V<<2
	*(*int32)(unsafe.Add(a, uint32(bk-16))) = md
	*(*int32)(unsafe.Add(a, uint32(N+hC))) = cP
	c9 = P
	da = Q
	db = R
	dc = S
	dd = T
	de = U
	df = W
	fd = X
	dg = Y
	dh = Z
	goto n
cR:
	ht = 0
	hu = ht
	bw = I + G<<2
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dp = 8589934594
	*(*int64)(unsafe.Add(a, uint32(bw))) = dp
	*(*int64)(unsafe.Add(a, uint32(bw+24))) = dp
	*(*int64)(unsafe.Add(a, uint32(bw+16))) = dp
	hv = 8
	*(*int64)(unsafe.Add(a, uint32(bw+hv))) = dp
	fa = hu - hv
	if fa != ht-e9&2147483640 {
		hu = fa
		bw = bw + 32
		goto cW
	}
	if hs == 0 {
		goto x
	}
	hw = 0 - fa
	goto cS
cU:
	hB = 572653825
	goto cV
a9:
	hE = 0
	mf = m.G1
	if mf == 2 {
		goto cX
	}
	hF = hE
cY:
	mm = m.G1
	if mm == 2 {
		goto cZ
	}
	hG = hE
c0:
	mt = m.G1
	if mt == 0 {
		goto c1
	}
	fc = hF
c2:
	mv = m.G1
	hJ = 0
	if base.B2i32(mv == hJ)|base.B2i32(hG == hJ) != 0 {
		goto c3
	}
c4:
	mx = m.G1
	if mx == 0 {
		goto c5
	}
c6:
	mI = m.G1
	if mI == 1 {
		aC = bR
		aD = bS
		aE = bT
		aF = bU
		aG = bV
		aH = bW
		aI = cQ
		aJ = cR
		aK = cS
		aL = cT
		aM = cU
		aN = cV
		aO = cW
		aP = cX
		aQ = cY
		aR = bX
		aS = bY
		aT = bZ
		aU = cZ
		aV = b0
		aW = c0
		aX = c2
		aY = c3
		aZ = c4
		a0 = c5
		a1 = c6
		a2 = c7
		a3 = c8
		a6 = dq
		a7 = dr
		a4 = 8
		goto b
	}
	goto ba
cX:
	mg = m.G2
	mh = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	*(*int32)(unsafe.Add(a, uint32(mg))) = mi - 4
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	hF = ml
	goto cY
c7:
	my = m.G2
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	*(*int32)(unsafe.Add(a, uint32(mz))) = 0
	mA = m.G2
	mB = m.G2
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	hL = 4
	*(*int32)(unsafe.Add(a, uint32(mA))) = mC + hL
	mD = m.G2
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	*(*int32)(unsafe.Add(a, uint32(mE))) = fc
	mF = m.G2
	mG = m.G2
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	*(*int32)(unsafe.Add(a, uint32(mF))) = mH + hL
	goto c6
cZ:
	mn = m.G2
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(mn))) = mp - 4
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	hG = ms
	goto c0
c1:
	mu = m.G0
	hH = mu - 16
	m.G0 = hH
	hI = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(hH)+12)) = hI
	fc = hI
	goto c2
c3:
	hK = 1
	m.StepsLeft = b - 1
	Fn8597(m, fc, hK)
	a = m.M
	b = m.StepsLeft
	mw = m.G1
	if mw == hK {
		goto c7
	}
	goto c4
c5:
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	m.StepsLeft = b
	return 10
J:
	switch b2 - 1 {
	case 0:
		goto c8
	default:
	case 2:
		bx = 4706
		goto d
	}
	if bl&255 != 14 {
		goto c9
	}
da:
	bx = 4709
d:
	fi = dl & 1
	fj = bx
	goto K
c8:
	bx = 4707
	goto d
c9:
	fh = 4708
	if bl == 0 {
		bx = fh
		goto d
	}
	if b2 != 0 {
		bx = fh
		goto d
	}
	mW = *(*int32)(unsafe.Add(a, uint32(bl)))
	if mW&31 != 20 {
		bx = fh
		goto d
	}
	goto da
L:
	m.StepsLeft = b - 1
	mY = m.T0[fj].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, b1, di, dj, dk, fi, bl)
	a = m.M
	b = m.StepsLeft
	hW = 1
	mZ = m.G1
	if mZ == hW {
		hY = b1
		hZ = di
		h0 = dj
		h1 = dk
		h2 = fi
		h3 = bl
		h4 = fe
		h5 = fj
		h6 = b2
		h7 = hW
		goto k
	}
	hX = mY
	goto M
N:
	m.StepsLeft = b
	return hX
}
func Fn9041(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var i, ec, ed, ee, ef, eg, v, eh, ei, ej, ek, el, em, en, eo, ep int32
	var f, S, bf, c, cD, cE, cF, bg, cG, eq, er, es, et, eu, ev, ew int32
	var h, ex, cH, cI, bh, b, cJ, ey, ez, eA, bi, cK, cL, eB, cM, T int32
	var bj, bk, aj, eC, ak, eD, eE, cN, al, bl, bm, eF, cO, eG, eH, eI int32
	var eJ, eK, I, eL, eM, eN, eO, eP, eQ, cP, J, cQ, am, cR, bn, eR int32
	var eS, eT, eU, eV, eW, eX, an, eY, eZ, bo, ao, ap, bp, e0, cS, e1 int32
	var e2, bq, e3, br, e4, e5, bs, bt, e6, bu, e7, e8, U, e9, bv, fa int32
	var fb, fc, bw, fd, bx, by, bz, fe, ff, fg, fh, fi, fj, K, fk, fl int32
	var fm, cT, fn, cU, fo, cV, fp, cW, cX, cY, u, g, cZ, fq, fr, c0 int32
	var c1, L, aq, V, fs, N, ft, fu, c2, fv, ar, as, fw, fx, W, c3 int32
	var fy, fz, B, c4, c5, at, au, bA, fA, bB, fB, c6, av, bC, fC, aw int32
	var fD, c7, fE, bD, c8, X, c9, fF, fG, C, da, ax, bE, bF, bG, fH int32
	var db, fI, bH, bI, bJ, bK, fJ, dc, fK, e, ay, dd, z, az, fL, aA int32
	var fM, aB, de, df, dg, fN, fO, Y, fP, dh, fQ, di, fR, aC, aD, j int32
	var A, fS, fT, dj, aE, aF, fU, dk, fV, dl, aG, fW, aH, fX, dm, fY int32
	var bL, dn, do, aI, bM, bN, fZ, dp, f0, bO, bP, bQ, f1, dq, bR, f2 int32
	var bS, bT, f3, f4, bU, f5, dr, bV, aJ, f6, f7, Z, f8, ds, f9, aK int32
	var aL, aa, D, ga, gb, bW, gc, bX, bY, gd, ge, bZ, gf, dt, aM, aN int32
	var gg, b0, gh, du, ab, b1, gi, gj, dv, aO, aP, gk, dw, gl, dx, dy int32
	var gm, dz, gn, aQ, ac, gp, aR, gq, dA, gr, dB, dC, b2, O, ad, gs int32
	var ae, gt, gu, gv, gw, gx, P, gy, gz, gA, gB, gC, gD, dD, Q, dE int32
	var aS, dF, b3, gE, gF, gG, gH, gI, gJ, gK, aT, gL, gM, b4, aU, aV int32
	var b5, gN, dG, gO, gP, b6, gQ, b7, gR, gS, b8, b9, gT, ca, gU, gV int32
	var af, gW, cb, gX, gY, gZ, cc, g0, cd, ce, cf, g1, g2, g3, g4, g5 int32
	var g6, R, g7, g8, g9, dH, ha, w, hb, hc, dI, hd, aW, dJ, cg, he int32
	var ch, ci, hf, hg, cj, hh, dK, aX, aY, hi, ck, hj, dL, ag, cl, hk int32
	var hl, dM, aZ, cm, cn, co, hm, dN, hn, a0, a1, a2, a3, a4, ho, dO int32
	var hp, x, dP, dQ, E, F, a5, cp, hq, hr, dR, hs, a6, a7, ht, hu int32
	var ah, dS, hv, hw, G, dT, a8, a9, cq, hx, dU, hy, dV, ba, cr, hz int32
	var bb, hA, dW, hB, cs, dX, ai, dY, hC, hD, H, dZ, bc, ct, cu, cv int32
	var hE, d0, hF, cw, cx, cy, cz, hG, d1, hH, bd, d2, d3, be, d4, d5 int32
	var d6, hI, hJ, cA, hK, d7, d8, cB, cC, d9, ea, hL, eb, hM, hN, k int32
	var l, n, o, p, q, r, s, t, hO, hP, hQ, hR, hS, hT, y, hU int32
	var hV, hW int32
	var hX, hY int64
	_, _ = fb, gY
	i = 0
	ec = m.G1
	if ec == 2 {
		goto u
	}
	f = l0
	S = l1
	bf = l2
	c = l3
	cD = i
	cE = i
	cF = i
	bg = i
	cG = i
v:
	eq = m.G1
	if eq == 2 {
		goto w
	}
	h = i
x:
	ex = m.G1
	if ex == 0 {
		goto y
	}
	bh = bf
	b = cD
	cJ = cE
z:
	ey = m.G1
	if ey == 0 {
		goto A
	}
	T = bh
	bj = cJ
	bk = cF
	aj = cG
B:
	eC = m.G1
	if eC == 0 {
		goto C
	}
	al = bj
	bl = bk
	bm = aj
D:
	eF = m.G1
	cO = 0
	if base.B2i32(eF == cO)|base.B2i32(h == cO) != 0 {
		goto E
	}
	cU = bl
F:
	fo = m.G1
	if fo == 0 {
		goto G
	}
	cW = T
	cX = al
H:
	cY = cW
	u = cX
	g = cU
	cZ = bm
I:
	fq = m.G1
	if fq == 0 {
		goto J
	}
	L = cY
	aq = bg
	V = cZ
K:
	fs = m.G1
	if fs == 0 {
		goto L
	}
	N = aq
M:
	ft = m.G1
	if ft == 0 {
		goto N
	}
	ar = S
	as = L
O:
	fw = m.G1
	if fw == 0 {
		goto P
	}
	at = ar
	au = as
	bA = V
Q:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(h == 1) != 0 {
		goto R
	}
S:
	c6 = at
	av = au
	bC = bA
T:
	fC = m.G1
	if fC != 0 {
		goto U
	}
	aw = base.B2i32(g == 0)
V:
	fD = m.G1
	if fD == 0 {
		goto W
	}
	ax = f
	bE = aw
	bF = av
	bG = u
X:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(h == 2) != 0 {
		goto Y
	}
Z:
	bH = ax
	bI = bE
	bJ = bF
	bK = bG
n:
	fJ = m.G1
	if fJ == 0 {
		goto aa
	}
	e = bH
	ay = bI
	dd = bJ
	z = bK
	az = bC
ab:
	fL = m.G1
	if fL != 0 {
		goto ac
	}
	aA = base.B2i32(az&64 == 0)
ad:
	fM = m.G1
	if fM == 0 {
		goto ae
	}
	aC = ay
	aD = aA
	j = N
	A = az
af:
	fS = m.G1
	if fS == 0 {
		goto ag
	}
	aE = aC
	aF = aD
ah:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(h == 3) != 0 {
		goto ai
	}
aj:
	dl = aE
	aG = aF
ak:
	fW = m.G1
	if fW != 0 {
		goto al
	}
	aH = base.B2i32(g == 0)
am:
	fX = m.G1
	if fX == 0 {
		goto an
	}
	aI = aH
	bM = aG
	bN = z
ao:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(h == 4) != 0 {
		goto ap
	}
aq:
	bO = aI
	bP = bM
	bQ = bN
o:
	f1 = m.G1
	if f1 == 0 {
		goto ar
	}
	aK = bO
	aL = bP
	aa = bQ
	D = g
as:
	ga = m.G1
	if ga == 0 {
		goto at
	}
	aO = aK
	aP = aL
au:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(h == 5) != 0 {
		goto av
	}
aw:
	dx = aO
	dy = aP
ax:
	gm = m.G1
	if gm == 0 {
		goto ay
	}
	aQ = dx
	ac = dy
az:
	gp = m.G1
	if gp == 0 {
		goto aA
	}
	b2 = aQ
	O = aa
	ad = D
aB:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(h == 6) != 0 {
		goto aC
	}
	w = ac
aD:
	hb = m.G1
	if hb == 0 {
		goto aE
	}
	aZ = e
	cm = b2
	cn = O
	co = ad
aF:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(h == 7) != 0 {
		goto aG
	}
aH:
	a0 = aZ
	a1 = cm
	a2 = w
	a3 = cn
	a4 = co
k:
	ho = m.G1
	if ho == 0 {
		goto aI
	}
	x = a0
	dP = a1
	dQ = a2
	E = a3
	F = a4
	a5 = j
	cp = A
aJ:
	hq = m.G1
	if hq == 0 {
		goto aK
	}
	a6 = dP
	a7 = dQ
aL:
	ht = m.G1
	if ht == 0 {
		goto aM
	}
	a8 = a6
	a9 = a7
	cq = cp
aN:
	hx = m.G1
	if base.B2i32(hx == 0)|base.B2i32(h == 8) != 0 {
		goto aO
	}
aP:
	dV = a8
	ba = a9
	cr = cq
aQ:
	hz = m.G1
	if hz != 0 {
		goto aR
	}
	bb = base.B2i32(F == 0)
aS:
	hA = m.G1
	if hA == 0 {
		goto aT
	}
	bc = x
	ct = bb
	cu = ba
	cv = E
aU:
	hE = m.G1
	if base.B2i32(hE == 0)|base.B2i32(h == 9) != 0 {
		goto aV
	}
aW:
	cw = bc
	cx = ct
	cy = cu
	cz = cv
p:
	hG = m.G1
	if hG == 0 {
		goto aX
	}
	bd = cw
	d2 = cx
	d3 = cy
	be = cz
	d4 = F
	d5 = a5
	d6 = cr
aY:
	hI = m.G1
	if hI == 0 {
		goto aZ
	}
	cB = bd
	cC = d2
	d9 = d3
	ea = c
a0:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(h == 10) != 0 {
		goto a1
	}
a:
	hN = m.G1
	if hN == 0 {
		goto a2
	}
a3:
	m.StepsLeft = d
	return
u:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 36
	eg = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(eg)))
	eh = *(*int32)(unsafe.Add(a, uint32(v)))
	ei = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ej = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ek = *(*int32)(unsafe.Add(a, uint32(v)+16))
	el = *(*int32)(unsafe.Add(a, uint32(v)+20))
	em = *(*int32)(unsafe.Add(a, uint32(v)+24))
	en = *(*int32)(unsafe.Add(a, uint32(v)+28))
	eo = *(*int32)(unsafe.Add(a, uint32(v)+32))
	ep = *(*int32)(unsafe.Add(a, uint32(v)+4))
	f = eh
	S = ep
	bf = ei
	c = ej
	cD = ek
	cE = el
	cF = em
	bg = en
	cG = eo
	goto v
b:
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = t
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS + 4
	hT = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(y))) = k
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = s
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW + 36
	m.StepsLeft = d
	return
w:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 4
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	h = ew
	goto x
y:
	cH = m.G0
	cI = cH - 48
	m.G0 = cI
	bh = base.B2i32(bf != 6)
	b = cI
	cJ = cH
	goto z
A:
	if bh == 0 {
		goto a4
	}
a5:
	bi = 8
	cK = *(*int32)(unsafe.Add(a, uint32(f+bi)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK+bi)))
	eB = *(*int32)(unsafe.Add(a, uint32(cL+bi)))
	cM = 0
	T = cL
	bj = cK
	bk = cM
	aj = base.B2i32(eB == cM)
	goto B
a4:
	ez = *(*int32)(unsafe.Add(a, uint32(c+4)))
	eA = *(*int32)(unsafe.Add(a, _consts[73]))
	if ez == eA {
		goto a
	}
	goto a5
C:
	if aj != 0 {
		cY = T
		u = bj
		g = bk
		cZ = aj
		goto I
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f+28)))
	eD = base.B2i32(ak == 0)
	if ak == 0 {
		goto a6
	}
	eE = *(*int32)(unsafe.Add(a, uint32(ak+12)))
	cN = eE
a7:
	al = cN
	bl = ak
	bm = eD
	goto D
a6:
	cN = 0
	goto a7
E:
	eG = m.G1
	if eG == 2 {
		goto a8
	}
	cP = i
	J = al
	cQ = i
	am = T
	cR = i
	bn = i
a9:
	eR = m.G1
	if eR == 2 {
		goto ba
	}
	an = i
bb:
	eY = m.G1
	if eY == 0 {
		goto bc
	}
	ao = cP
	ap = cQ
	bp = cR
bd:
	e0 = m.G1
	cS = 0
	if base.B2i32(e0 == cS)|base.B2i32(an == cS) != 0 {
		goto be
	}
	bq = ao
bf:
	e3 = m.G1
	if e3 != 0 {
		goto bg
	}
	br = base.B2i32(bq == 0)
bh:
	e4 = m.G1
	if e4 == 0 {
		goto bi
	}
	bt = br
bj:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(an == 1) != 0 {
		goto bk
	}
	U = bt
bl:
	e9 = m.G1
	if e9 == 0 {
		goto bm
	}
	bv = J
bn:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(an == 2) != 0 {
		goto bo
	}
bp:
	bw = U
q:
	fd = m.G1
	if fd == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	fn = m.G1
	if fn == 1 {
		k = f
		l = S
		n = T
		o = c
		p = al
		q = bl
		r = bg
		s = bm
		t = 0
		goto b
	}
	cU = cT
	goto F
a8:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 24
	eK = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(eK)))
	eL = *(*int32)(unsafe.Add(a, uint32(I)))
	eM = *(*int32)(unsafe.Add(a, uint32(I)+8))
	eN = *(*int32)(unsafe.Add(a, uint32(I)+16))
	eO = *(*int32)(unsafe.Add(a, uint32(I)+20))
	eP = *(*int32)(unsafe.Add(a, uint32(I)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(I)+12))
	cP = eQ
	J = eP
	cQ = eN
	am = eL
	cR = eO
	bn = eM
	goto a9
l:
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = bz
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 4
	fj = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(K))) = am
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = bx
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = bp
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 24
	cT = 0
	goto r
ba:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 4
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	an = eX
	goto bb
bc:
	eZ = m.G0
	bo = eZ - 16
	m.G0 = bo
	ao = J + 36
	ap = bo
	bp = bo + 12
	goto bd
be:
	m.StepsLeft = d - 1
	e1 = Fn7464(m, ao, am, bp)
	a = m.M
	d = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		bx = ao
		by = J
		bz = 0
		goto l
	}
	bq = e1
	goto bf
bg:
	br = bq
	goto bh
bi:
	if br == 0 {
		goto br
	}
	bs = 0
	if bn == bs {
		bw = bs
		goto q
	}
	bt = bs
	goto bj
br:
	e5 = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	bw = e5
	goto q
bk:
	bu = 1
	m.StepsLeft = d - 1
	e7 = Fn4475(m, bu, 20)
	a = m.M
	d = m.StepsLeft
	e8 = m.G1
	if e8 == bu {
		bx = bt
		by = J
		bz = bu
		goto l
	}
	U = e7
	goto bl
bm:
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = 1
	bv = J + 36
	goto bn
bo:
	m.StepsLeft = d - 1
	fb = Fn7467(m, bv, am, U)
	a = m.M
	d = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		bx = U
		by = bv
		bz = 2
		goto l
	}
	goto bp
bq:
	m.G0 = ap + 16
	cT = bw
	goto r
G:
	cV = f + 8
	fp = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = cV
	cX = fp
	goto H
J:
	fr = *(*int32)(unsafe.Add(a, uint32(u+16)))
	c0 = *(*int32)(unsafe.Add(a, uint32(fr)))
	c1 = c0 & 2147418113
	L = c1
	aq = base.B2i32(c1 == 858980353)
	V = c0
	goto K
L:
	if aq != 0 {
		bd = f
		d2 = S
		d3 = L
		be = u
		d4 = g
		d5 = aq
		d6 = V
		goto aY
	}
	N = base.B2i32(L == 572653569)
	goto M
N:
	if N != 0 {
		e = f
		ay = S
		dd = L
		z = u
		az = V
		goto ab
	}
	if L != 286326785 {
		goto a
	}
	fu = *(*int32)(unsafe.Add(a, uint32(f+28)))
	c2 = *(*int32)(unsafe.Add(a, uint32(fu+12)))
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(c2+20))))
	ar = base.B2i32(fv&16 == 0)
	as = c2
	goto O
P:
	if ar != 0 {
		c6 = ar
		av = as
		bC = V
		goto T
	}
	fx = *(*int32)(unsafe.Add(a, uint32(u+12)))
	W = 2
	if c == 0 {
		B = W
		goto c
	}
	if c&3 != 0 {
		B = W
		goto c
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if c3&31 != 26 {
		B = W
		goto c
	}
	fy = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if fy != 2 {
		B = W
		goto c
	}
	if c3&262144 != 0 {
		B = W
		goto c
	}
	fz = *(*int32)(unsafe.Add(a, uint32(c+4)))
	B = fz
c:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 10
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fx
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c4
	c5 = 16
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c5
	at = b + 4
	au = as + c5
	bA = B
	goto Q
R:
	bB = 1
	m.StepsLeft = d - 1
	Fn9101(m, at, au, bB)
	a = m.M
	d = m.StepsLeft
	fB = m.G1
	if fB == bB {
		k = f
		l = at
		n = au
		o = c
		p = u
		q = g
		r = N
		s = bA
		t = bB
		goto b
	}
	goto S
U:
	aw = c6
	goto V
W:
	if aw != 0 {
		bH = f
		bI = aw
		bJ = av
		bK = u
		goto n
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(g+4))))
	fE = base.B2i32(c7&16 == 0)
	if c7&16 == 0 {
		bH = f
		bI = fE
		bJ = av
		bK = u
		goto n
	}
	bD = *(*int32)(unsafe.Add(a, uint32(f+8)))
	c8 = *(*int32)(unsafe.Add(a, uint32(bD+12)))
	X = 2
	if c == 0 {
		C = X
		goto d
	}
	if c&3 != 0 {
		C = X
		goto d
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if c9&31 != 26 {
		C = X
		goto d
	}
	fF = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if fF != 2 {
		C = X
		goto d
	}
	if c9&262144 != 0 {
		C = X
		goto d
	}
	fG = *(*int32)(unsafe.Add(a, uint32(c+4)))
	C = fG
d:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 10
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = da
	ax = b + 4
	bE = C
	bF = bD
	bG = c8
	goto X
Y:
	db = 1
	m.StepsLeft = d - 1
	Fn9101(m, ax, g, db)
	a = m.M
	d = m.StepsLeft
	fI = m.G1
	if fI == db {
		k = ax
		l = bE
		n = bF
		o = c
		p = bG
		q = g
		r = N
		s = bC
		t = 2
		goto b
	}
	goto Z
aa:
	if c == 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(c)))
	if dc&31 != 26 {
		goto a
	}
	fK = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if fK != 2 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dc | 262144
	goto a
ac:
	aA = dd
	goto ad
ae:
	if aA != 0 {
		x = e
		dP = ay
		dQ = aA
		E = z
		F = g
		a5 = N
		cp = az
		goto aJ
	}
	aB = 2
	de = 0
	df = base.B2i32(c == de) | base.B2i32(c&3 != de)
	if df != 0 {
		Y = aB
		goto g
	}
	dg = *(*int32)(unsafe.Add(a, uint32(c)))
	if dg&31 != 26 {
		Y = aB
		goto g
	}
	if dg&262144 != 0 {
		Y = aB
		goto g
	}
	fN = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if fN != 2 {
		Y = aB
		goto g
	}
	fO = *(*int32)(unsafe.Add(a, uint32(c+4)))
	Y = fO
g:
	if ay != 0 {
		goto bs
	}
	dh = Y
bt:
	fQ = *(*int32)(unsafe.Add(a, uint32(e+28)))
	di = *(*int32)(unsafe.Add(a, uint32(fQ+12)))
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(di+21))))
	aC = base.B2i32(fR&2 == 0)
	aD = di
	j = dh
	A = df
	goto af
bs:
	fP = *(*int32)(unsafe.Add(a, uint32(c+4)))
	dh = fP
	goto bt
ag:
	if aC != 0 {
		dl = aC
		aG = aD
		goto ak
	}
	fT = *(*int32)(unsafe.Add(a, uint32(z+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 10
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fT
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 512
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dj
	aE = b + 4
	aF = aD + 16
	goto ah
ai:
	dk = 1
	m.StepsLeft = d - 1
	Fn9101(m, aE, aF, dk)
	a = m.M
	d = m.StepsLeft
	fV = m.G1
	if fV == dk {
		k = e
		l = aE
		n = aF
		o = c
		p = z
		q = g
		r = j
		s = A
		t = 3
		goto b
	}
	goto aj
al:
	aH = dl
	goto am
an:
	if aH != 0 {
		bO = aH
		bP = aG
		bQ = z
		goto o
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(g+5))))
	fY = base.B2i32(dm&2 == 0)
	if dm&2 == 0 {
		bO = fY
		bP = aG
		bQ = z
		goto o
	}
	bL = *(*int32)(unsafe.Add(a, uint32(e+8)))
	dn = *(*int32)(unsafe.Add(a, uint32(bL+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 10
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	do = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dn
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 512
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = do
	aI = b + 4
	bM = bL
	bN = dn
	goto ao
ap:
	dp = 1
	m.StepsLeft = d - 1
	Fn9101(m, aI, g, dp)
	a = m.M
	d = m.StepsLeft
	f0 = m.G1
	if f0 == dp {
		k = e
		l = aI
		n = bM
		o = c
		p = bN
		q = g
		r = j
		s = A
		t = 4
		goto b
	}
	goto aq
ar:
	dq = *(*int32)(unsafe.Add(a, uint32(e+8)))
	bR = *(*int32)(unsafe.Add(a, uint32(dq+16)))
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	if f2&2 == 0 {
		goto bu
	}
	dr = bR
bv:
	bV = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(dr-8)))
	if aJ == bV {
		Z = bV
		goto h
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	switch int32(uint32(f6)>>12)&31 - 2 {
	case 0:
		goto bw
	default:
		Z = bV
	case 4:
		goto bx
	}
h:
	f8 = *(*int32)(unsafe.Add(a, uint32(e+28)))
	ds = *(*int32)(unsafe.Add(a, uint32(f8+12)))
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(ds+20))))
	aK = base.B2i32(f9&16 == 0)
	aL = ds
	aa = Z
	D = dq
	goto as
bu:
	bS = bR
by:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	bT = *(*int32)(unsafe.Add(a, uint32(bS-8)))
	if bT != 0 {
		goto bz
	}
bA:
	f4 = *(*int32)(unsafe.Add(a, uint32(bS-4)))
	bU = f4 & -4
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	if f5&2 == 0 {
		bS = bU
		goto by
	}
	dr = bU
	goto bv
bz:
	f3 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if f3&126976 == 24576 {
		Z = bT
		goto h
	}
	goto bA
bw:
	f7 = *(*int32)(unsafe.Add(a, uint32(aJ+4)))
	Z = f7
	goto h
bx:
	Z = aJ
	goto h
at:
	if aK != 0 {
		dx = aK
		dy = aL
		goto ax
	}
	gb = *(*int32)(unsafe.Add(a, uint32(D+12)))
	bW = *(*int32)(unsafe.Add(a, uint32(D+16)))
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	if gc&2 == 0 {
		goto bB
	}
	dt = bW
bC:
	aM = 0
	aN = *(*int32)(unsafe.Add(a, uint32(dt-8)))
	if aN == aM {
		ab = aM
		goto i
	}
	gg = *(*int32)(unsafe.Add(a, uint32(aN)))
	switch int32(uint32(gg)>>12)&31 - 2 {
	case 0:
		goto bD
	default:
		ab = aM
	case 4:
		goto bE
	}
i:
	b1 = ab
bF:
	gi = *(*int32)(unsafe.Add(a, uint32(b1+8)))
	gj = *(*int32)(unsafe.Add(a, uint32(gi+32)))
	hX = *(*int64)(unsafe.Add(a, uint32(b1+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 10
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hX
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gj
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gb
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	dv = 16
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dv
	aO = b + 4
	aP = aL + dv
	goto au
bB:
	bX = bW
bG:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	bY = *(*int32)(unsafe.Add(a, uint32(bX-8)))
	if bY != 0 {
		goto bH
	}
bI:
	ge = *(*int32)(unsafe.Add(a, uint32(bX-4)))
	bZ = ge & -4
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	if gf&2 == 0 {
		bX = bZ
		goto bG
	}
	dt = bZ
	goto bC
bH:
	gd = *(*int32)(unsafe.Add(a, uint32(bY)))
	if gd&126976 == 24576 {
		ab = bY
		goto i
	}
	goto bI
bD:
	b0 = *(*int32)(unsafe.Add(a, uint32(aN+4)))
	if b0 == 0 {
		ab = aM
		goto i
	}
	gh = *(*int32)(unsafe.Add(a, uint32(b0)))
	if gh&126976 == 24576 {
		goto bJ
	}
	du = 0
bK:
	ab = du
	goto i
bE:
	b1 = aN
	goto bF
bJ:
	du = b0
	goto bK
av:
	dw = 1
	m.StepsLeft = d - 1
	Fn9101(m, aO, aP, dw)
	a = m.M
	d = m.StepsLeft
	gl = m.G1
	if gl == dw {
		k = e
		l = aO
		n = aP
		o = c
		p = aa
		q = D
		r = j
		s = A
		t = 5
		goto b
	}
	goto aw
ay:
	dz = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	gn = *(*int32)(unsafe.Add(a, uint32(dz+24)))
	aQ = base.B2i32(gn == 0)
	ac = dz
	goto az
aA:
	if aQ != 0 {
		a0 = e
		a1 = aQ
		a2 = ac
		a3 = aa
		a4 = D
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e+28)))
	gq = base.B2i32(aR == 0)
	if aR == 0 {
		goto bL
	}
	dA = aR + 12
	gr = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = dA
	dC = gr
bM:
	b2 = dB
	O = dC
	ad = aR
	goto aB
bL:
	dB = gq
	dC = 0
	goto bM
aC:
	ae = 0
	gt = m.G1
	if gt == 2 {
		goto bN
	}
	dD = ae
	Q = O
	dE = ae
	aS = ac
	dF = ae
	b3 = ae
bO:
	gE = m.G1
	if gE == 2 {
		goto bP
	}
	aT = ae
bQ:
	gL = m.G1
	if gL == 0 {
		goto bR
	}
	aU = dD
	aV = dE
	b5 = dF
bS:
	gN = m.G1
	dG = 0
	if base.B2i32(gN == dG)|base.B2i32(aT == dG) != 0 {
		goto bT
	}
	b6 = aU
bU:
	gQ = m.G1
	if gQ != 0 {
		goto bV
	}
	b7 = base.B2i32(b6 == 0)
bW:
	gR = m.G1
	if gR == 0 {
		goto bX
	}
	b9 = b7
bY:
	gT = m.G1
	if base.B2i32(gT == 0)|base.B2i32(aT == 1) != 0 {
		goto bZ
	}
	af = b9
b0:
	gW = m.G1
	if gW == 0 {
		goto b1
	}
	cb = Q
b2:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(aT == 2) != 0 {
		goto b3
	}
b4:
	cc = af
s:
	g0 = m.G1
	if g0 == 0 {
		goto b5
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ha = m.G1
	if ha == 1 {
		k = e
		l = b2
		n = ac
		o = c
		p = O
		q = ad
		r = j
		s = A
		t = 6
		goto b
	}
	w = dH
	goto aD
bN:
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw - 24
	gx = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(gx)))
	gy = *(*int32)(unsafe.Add(a, uint32(P)))
	gz = *(*int32)(unsafe.Add(a, uint32(P)+8))
	gA = *(*int32)(unsafe.Add(a, uint32(P)+16))
	gB = *(*int32)(unsafe.Add(a, uint32(P)+20))
	gC = *(*int32)(unsafe.Add(a, uint32(P)+4))
	gD = *(*int32)(unsafe.Add(a, uint32(P)+12))
	dD = gD
	Q = gC
	dE = gA
	aS = gy
	dF = gB
	b3 = gz
	goto bO
m:
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = cf
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 + 4
	g6 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aS
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = ce
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = b3
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = cd
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = aV
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = b5
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + 24
	dH = 0
	goto t
bP:
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH - 4
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	aT = gK
	goto bQ
bR:
	gM = m.G0
	b4 = gM - 16
	m.G0 = b4
	aU = Q + 36
	aV = b4
	b5 = b4 + 12
	goto bS
bT:
	m.StepsLeft = d - 1
	gO = Fn7464(m, aU, aS, b5)
	a = m.M
	d = m.StepsLeft
	gP = m.G1
	if gP == 1 {
		cd = aU
		ce = Q
		cf = 0
		goto m
	}
	b6 = gO
	goto bU
bV:
	b7 = b6
	goto bW
bX:
	if b7 == 0 {
		goto b6
	}
	b8 = 0
	if b3 == b8 {
		cc = b8
		goto s
	}
	b9 = b8
	goto bY
b6:
	gS = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	cc = gS
	goto s
bZ:
	ca = 1
	m.StepsLeft = d - 1
	gU = Fn4475(m, ca, 20)
	a = m.M
	d = m.StepsLeft
	gV = m.G1
	if gV == ca {
		cd = b9
		ce = Q
		cf = ca
		goto m
	}
	af = gU
	goto b0
b1:
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = 2
	cb = Q + 36
	goto b2
b3:
	m.StepsLeft = d - 1
	gY = Fn7467(m, cb, aS, af)
	a = m.M
	d = m.StepsLeft
	gZ = m.G1
	if gZ == 1 {
		cd = af
		ce = cb
		cf = 2
		goto m
	}
	goto b4
b5:
	m.G0 = aV + 16
	dH = cc
	goto t
aE:
	hc = base.B2i32(w == 0)
	if w == 0 {
		a0 = e
		a1 = hc
		a2 = w
		a3 = O
		a4 = ad
		goto k
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(w+4))))
	hd = base.B2i32(dI&16 == 0)
	if dI&16 == 0 {
		a0 = e
		a1 = hd
		a2 = w
		a3 = O
		a4 = ad
		goto k
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e+8)))
	dJ = *(*int32)(unsafe.Add(a, uint32(aW+12)))
	cg = *(*int32)(unsafe.Add(a, uint32(aW+16)))
	he = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	if he&2 == 0 {
		goto b7
	}
	dK = cg
b8:
	aX = 0
	aY = *(*int32)(unsafe.Add(a, uint32(dK-8)))
	if aY == aX {
		ag = aX
		goto j
	}
	hi = *(*int32)(unsafe.Add(a, uint32(aY)))
	switch int32(uint32(hi)>>12)&31 - 2 {
	case 0:
		goto b9
	default:
		ag = aX
	case 4:
		goto ca
	}
j:
	cl = ag
cb:
	hk = *(*int32)(unsafe.Add(a, uint32(cl+8)))
	hl = *(*int32)(unsafe.Add(a, uint32(hk+32)))
	dM = cl + 12
	hY = *(*int64)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 10
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hY
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hl
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	aZ = b + 4
	cm = dM
	cn = aW
	co = dJ
	goto aF
b7:
	ch = cg
cc:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ch-8)))
	if ci != 0 {
		goto cd
	}
ce:
	hg = *(*int32)(unsafe.Add(a, uint32(ch-4)))
	cj = hg & -4
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	if hh&2 == 0 {
		ch = cj
		goto cc
	}
	dK = cj
	goto b8
cd:
	hf = *(*int32)(unsafe.Add(a, uint32(ci)))
	if hf&126976 == 24576 {
		ag = ci
		goto j
	}
	goto ce
b9:
	ck = *(*int32)(unsafe.Add(a, uint32(aY+4)))
	if ck == 0 {
		ag = aX
		goto j
	}
	hj = *(*int32)(unsafe.Add(a, uint32(ck)))
	if hj&126976 == 24576 {
		goto cf
	}
	dL = 0
cg:
	ag = dL
	goto j
ca:
	cl = aY
	goto cb
cf:
	dL = ck
	goto cg
aG:
	dN = 1
	m.StepsLeft = d - 1
	Fn9101(m, aZ, w, dN)
	a = m.M
	d = m.StepsLeft
	hn = m.G1
	if hn == dN {
		k = aZ
		l = cm
		n = w
		o = c
		p = cn
		q = co
		r = j
		s = A
		t = 7
		goto b
	}
	goto aH
aI:
	if A != 0 {
		goto a
	}
	dO = *(*int32)(unsafe.Add(a, uint32(c)))
	if dO&31 != 26 {
		goto a
	}
	hp = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if hp != 2 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dO | 262144
	goto a
aK:
	hr = *(*int32)(unsafe.Add(a, uint32(x+28)))
	dR = *(*int32)(unsafe.Add(a, uint32(hr+12)))
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(dR+21))))
	a6 = base.B2i32(hs&2 == 0)
	a7 = dR
	goto aL
aM:
	if a6 != 0 {
		dV = a6
		ba = a7
		cr = cp
		goto aQ
	}
	hu = *(*int32)(unsafe.Add(a, uint32(E+12)))
	ah = 2
	if c == 0 {
		G = ah
		goto e
	}
	if c&3 != 0 {
		G = ah
		goto e
	}
	dS = *(*int32)(unsafe.Add(a, uint32(c)))
	if dS&31 != 26 {
		G = ah
		goto e
	}
	hv = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if hv != 2 {
		G = ah
		goto e
	}
	if dS&262144 != 0 {
		G = ah
		goto e
	}
	hw = *(*int32)(unsafe.Add(a, uint32(c+4)))
	G = hw
e:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 10
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hu
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 512
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dT
	a8 = b + 4
	a9 = a7 + 16
	cq = G
	goto aN
aO:
	dU = 1
	m.StepsLeft = d - 1
	Fn9101(m, a8, a9, dU)
	a = m.M
	d = m.StepsLeft
	hy = m.G1
	if hy == dU {
		k = x
		l = a8
		n = a9
		o = c
		p = E
		q = F
		r = a5
		s = cq
		t = 8
		goto b
	}
	goto aP
aR:
	bb = dV
	goto aS
aT:
	if bb != 0 {
		cw = x
		cx = bb
		cy = ba
		cz = E
		goto p
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(F+5))))
	hB = base.B2i32(dW&2 == 0)
	if dW&2 == 0 {
		cw = x
		cx = hB
		cy = ba
		cz = E
		goto p
	}
	cs = *(*int32)(unsafe.Add(a, uint32(x+8)))
	dX = *(*int32)(unsafe.Add(a, uint32(cs+12)))
	ai = 2
	if c == 0 {
		H = ai
		goto f
	}
	if c&3 != 0 {
		H = ai
		goto f
	}
	dY = *(*int32)(unsafe.Add(a, uint32(c)))
	if dY&31 != 26 {
		H = ai
		goto f
	}
	hC = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if hC != 2 {
		H = ai
		goto f
	}
	if dY&262144 != 0 {
		H = ai
		goto f
	}
	hD = *(*int32)(unsafe.Add(a, uint32(c+4)))
	H = hD
f:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 10
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dX
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 512
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dZ
	bc = b + 4
	ct = H
	cu = cs
	cv = dX
	goto aU
aV:
	d0 = 1
	m.StepsLeft = d - 1
	Fn9101(m, bc, F, d0)
	a = m.M
	d = m.StepsLeft
	hF = m.G1
	if hF == d0 {
		k = bc
		l = ct
		n = cu
		o = c
		p = cv
		q = F
		r = a5
		s = cr
		t = 9
		goto b
	}
	goto aW
aX:
	if c == 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if d1&31 != 26 {
		goto a
	}
	hH = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if hH != 2 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d1 | 262144
	goto a
aZ:
	hJ = *(*int32)(unsafe.Add(a, uint32(bd+28)))
	cA = *(*int32)(unsafe.Add(a, uint32(hJ+12)))
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(cA+20))))
	if hK&4 == 0 {
		goto a
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(be+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 10
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 8589934592
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d7
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bd
	d8 = 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d8
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	cB = b + d8
	cC = cA + 16
	d9 = cA
	ea = d7
	goto a0
a1:
	eb = 1
	m.StepsLeft = d - 1
	Fn9101(m, cB, cC, eb)
	a = m.M
	d = m.StepsLeft
	hM = m.G1
	if hM == eb {
		k = cB
		l = cC
		n = d9
		o = ea
		p = be
		q = d4
		r = d5
		s = d6
		t = 10
		goto b
	}
	goto a
a2:
	m.G0 = b + 48
	goto a3
}
func Fn9590(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, hk, hl, hm, hn, ho, f, hp, hq, hr, hs, ht, hu, hv, hw, hx int32
	var hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, j, i, ai, d, bz int32
	var eh, bA, cR, cS, bB, cT, ei, ej, ek, cU, cV, cW, aj, ak, al, hJ int32
	var hK, hL, hM, hN, hO, hP, o, hQ, hR, el, cX, k, hS, bC, bD, bE int32
	var bF, em, cY, bG, cZ, en, hT, c0, eo, hU, hV, ep, eq, hW, er, c1 int32
	var es, c2, et, eu, ev, ew, ex, ey, ez, eA, c3, c4, bH, eB, c5, c6 int32
	var c7, q, c8, hX, c9, N, eC, Y, eD, eE, eF, eG, eH, eI, eJ, bI int32
	var eK, eL, bJ, da, eM, eN, db, dc, be, bf, eO, bg, bK, bL, bM, eP int32
	var dd, aD, am, eQ, eR, eS, eT, an, ao, aE, eU, S, eV, eW, bN, ap int32
	var aq, ar, hY, de, bO, bP, bQ, L, hZ, T, h0, eX, h1, h2, h3, h4 int32
	var h5, h6, h7, eY, h8, eZ, e0, h9, ia, e1, ib, ic, e2, id, ie, e3 int32
	var e4, ig, ih, ii, df, ij, e5, ik, il, im, in, io, ip, iq, bh, ir int32
	var aF, is, e6, dg, bR, it, e7, iu, iv, e8, bi, bS, bj, iw, dh, ix int32
	var iy, bT, e9, fa, iz, fb, fc, fd, fe, aV, di, Z, dj, iA, iB, ff int32
	var bU, bV, bW, as, bX, at, iC, iD, iE, iF, iG, iH, iI, iJ, fg, iK int32
	var fh, fi, iL, iM, fj, iN, iO, fk, iP, iQ, fl, fm, iR, iS, iT, dk int32
	var iU, fn, iV, iW, iX, iY, iZ, i0, i1, bk, i2, bY, i3, fo, fp, dl int32
	var bZ, fq, dm, fr, dn, i4, i5, i6, b0, b1, b2, i7, i8, bl, au, aW int32
	var aX, aY, aZ, a0, i9, fs, ft, ja, c, fu, l, aG, do, dp, dq, b3 int32
	var fv, b4, b5, b6, b7, jb, fw, b8, dr, jc, fx, jd, fy, ds, b9, fz int32
	var ca, fA, fB, fC, a1, fD, cb, bm, je, dt, fE, fF, du, a2, jf, jg int32
	var jh, cc, ji, bn, jj, jk, jl, jm, jn, aH, jo, jp, jq, jr, js, jt int32
	var ju, aI, dv, dw, fG, fH, fI, fJ, jv, jw, jx, jy, jz, jA, jB, fK int32
	var jC, jD, fL, fM, fN, dx, dy, av, dz, jE, dA, jF, jG, dB, dC, jH int32
	var fO, jI, jJ, jK, jL, jM, jN, jO, jP, jQ, aJ, jR, jS, jT, jU, cd int32
	var jV, dD, fP, fQ, dE, fR, fS, fT, jW, r, fU, e, ce, dF, dG, dH int32
	var p, jX, jY, cf, jZ, fV, fW, V, aw, aa, ab, ax, fX, O, fY, fZ int32
	var bo, ac, dI, ad, j0, dJ, cg, a3, ch, P, j1, Q, j2, j3, j4, W int32
	var j5, j6, f0, f1, ci, cj, j7, bp, j8, j9, ka, kb, kc, aK, kd, ke int32
	var kf, kg, kh, ki, kj, aL, dK, dL, f2, f3, f4, f5, kk, kl, km, kn int32
	var ko, kp, kq, f6, kr, ks, f7, f8, f9, dM, dN, ay, dO, kt, dP, ku int32
	var kv, dQ, dR, kw, ga, kx, ky, kz, kA, kB, kC, kD, kE, kF, aM, kG int32
	var kH, kI, kJ, gb, a4, kK, gc, dS, ck, kL, gd, kM, kN, ge, bq, cl int32
	var kO, gf, kP, kQ, gg, gh, kR, gi, gj, a5, gk, gl, ae, dT, dU, kS int32
	var kT, gm, cm, cn, co, cp, cq, br, kU, kV, kW, cr, kX, gn, gp, gq int32
	var dV, cs, gr, gs, dW, kY, kZ, k0, ct, cu, cv, k1, k2, bs, az, a6 int32
	var a7, a8, a9, ba, k3, gt, gu, gv, dX, k4, gw, dY, gx, gy, gz, gA int32
	var gB, gC, gD, gE, gF, gG, gH, k5, gI, gJ, aN, af, aA, aB, aO, gK int32
	var X, gL, gM, bt, aP, dZ, aQ, k6, d0, d1, gN, gO, bb, R, k7, k8 int32
	var cw, U, k9, la, lb, ag, lc, ld, gP, gQ, cx, cy, le, bu, lf, lg int32
	var lh, li, lj, aR, lk, ll, lm, ln, lo, lp, lq, aS, d2, d3, gR, gS int32
	var gT, gU, lr, ls, lt, lu, lv, lw, lx, gV, ly, lz, gW, gX, gY, d4 int32
	var d5, aC, d6, lA, d7, lB, lC, d8, d9, lD, gZ, lE, lF, lG, lH, lI int32
	var lJ, lK, lL, lM, aT, lN, lO, lP, lQ, g0, cz, lR, cA, lS, g1, g2 int32
	var bc, g3, g4, ah, ea, eb, lT, lU, g5, cB, cC, cD, cE, cF, bv, lV int32
	var lW, lX, cG, lY, g6, g7, g8, cH, bw, g9, ha, cI, lZ, l5, l6, cJ int32
	var bx, by, l7, l8, l9, hb, cK, hc, hd, ec, ed, ma, he, mb, mc, hf int32
	var ee, ef, cL, md, hg, me, mf, hh, bd, cM, cN, cO, cP, cQ, mg, hi int32
	var mh, hj, g, mi, s, t, u, v, w, x, y, z, A, B, C, D int32
	var E, F, G, H, I, J, K, mj, mk, ml, mm, mn, mo, h, mp, mq int32
	var mr int32
	var ms, mt, mu, mv, mw, aU, mx, my, mz, eg, mA, mB, mC, mD, mE, mF int64
	var mG, mH, mI, mJ, mK, mL, mM, mN, mO, mP, mQ, mR, mS int64
	n = 0
	hk = m.G1
	if hk == 2 {
		goto v
	}
	j = l0
	i = l1
	ai = l2
	d = l3
	bz = l4
	eh = n
	bA = n
	cR = n
	cS = n
	bB = n
	cT = n
	ei = n
	ej = n
	ek = n
	cU = n
	cV = n
	cW = n
	aj = n
	ak = n
	al = n
w:
	hJ = m.G1
	if hJ == 2 {
		goto x
	}
	o = n
y:
	hQ = m.G1
	if hQ == 0 {
		goto z
	}
	cX = eh
	k = ei
A:
	hS = m.G1
	if hS == 0 {
		goto B
	}
	c3 = ai
	c4 = cX
	bH = bA
	eB = cR
	c5 = cS
	c6 = bB
	c7 = cT
	q = ej
	c8 = ek
C:
	hX = m.G1
	if hX == 0 {
		goto D
	}
	aD = c3
	am = bz
	eQ = c4
	eR = bH
	eS = eB
	eT = c7
	an = c8
	ao = cU
	aE = cV
E:
	eU = j
	S = eQ
	eV = eR
	eW = eS
	bN = c5
	ap = c6
	aq = eT
	ar = cW
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hY = m.G1
	if hY == 0 {
		goto G
	}
	bP = eU
	bQ = eV
	L = eW
H:
	hZ = m.G1
	if hZ == 0 {
		goto I
	}
	T = bP
J:
	h0 = m.G1
	eX = 0
	if base.B2i32(h0 == eX)|base.B2i32(o == eX) != 0 {
		goto K
	}
	aF = bQ
L:
	is = m.G1
	if is == 0 {
		goto M
	}
	bR = bN
N:
	it = m.G1
	if it == 0 {
		goto O
	}
	bi = T
	bS = aF
	bj = bR
P:
	iw = m.G1
	if base.B2i32(iw == 0)|base.B2i32(o == 1) != 0 {
		goto Q
	}
R:
	iy = m.G1
	if iy == 0 {
		goto S
	}
	bT = bi
	e9 = bS
	fa = bj
T:
	iz = m.G1
	if iz == 0 {
		goto U
	}
	fb = fa
	fc = aq
V:
	fd = S
	fe = e9
	aV = fb
	di = ap
	Z = fc
	dj = ar
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iA = m.G1
	if iA == 0 {
		goto X
	}
	bU = fd
	bV = fe
	bW = aV
	as = di
	bX = Z
	at = dj
Y:
	iC = m.G1
	if base.B2i32(iC == 0)|base.B2i32(o == 2) != 0 {
		goto Z
	}
	bY = as
aa:
	i3 = m.G1
	if i3 == 0 {
		goto ab
	}
	fp = bY
ac:
	dl = bU
	bZ = bV
	fq = bW
	dm = fp
	fr = bX
	dn = at
ad:
	i4 = m.G1
	if i4 == 0 {
		goto ae
	}
	b0 = bT
	b1 = fq
	b2 = fr
af:
	i7 = m.G1
	if base.B2i32(i7 == 0)|base.B2i32(o == 3) != 0 {
		goto ag
	}
ah:
	bl = b0
	au = dl
	aW = bZ
	aX = b1
	aY = dm
	aZ = b2
	a0 = dn
e:
	i9 = m.G1
	if i9 == 0 {
		goto ai
	}
	ft = bl
aj:
	ja = m.G1
	if ja == 0 {
		goto ak
	}
	c = ft
	fu = aD
	l = am
	aG = au
	do = aW
	dp = L
	dq = aX
	b3 = aY
	fv = aZ
	b4 = an
	b5 = ao
	b6 = aE
	b7 = a0
al:
	jb = m.G1
	if jb == 0 {
		goto am
	}
	b8 = fu
	dr = fv
an:
	jc = m.G1
	if jc == 0 {
		goto ao
	}
	ds = b8
	b9 = d
	fz = aG
	ca = dp
	fA = dq
	fB = dr
ap:
	fC = i
	a1 = fz
	fD = do
	cb = fA
	bm = fB
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	je = m.G1
	if je == 0 {
		goto ar
	}
	du = fC
	a2 = fD
as:
	jf = m.G1
	if jf == 0 {
		goto at
	}
	cc = du
au:
	ji = m.G1
	if base.B2i32(ji == 0)|base.B2i32(o == 4) != 0 {
		goto av
	}
aw:
	cd = cc
n:
	jV = m.G1
	if jV == 0 {
		goto ax
	}
	fR = a1
	fS = cb
	fT = bm
ay:
	jW = m.G1
	if jW == 0 {
		g = ca
		goto a
	}
	r = cd
	fU = ds
	e = b9
	ce = fR
	dF = a2
	dG = ca
	dH = fS
	p = fT
az:
	jX = m.G1
	if jX == 0 {
		goto aA
	}
	cf = fU
aB:
	jZ = m.G1
	if jZ == 0 {
		goto aC
	}
	fW = cf
	V = b5
	aw = b6
	aa = aj
	ab = ak
	ax = al
aD:
	fX = fW
	O = ce
	fY = dF
	fZ = dG
	bo = dH
	ac = b3
	dI = b4
	ad = b7
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j0 = m.G1
	if j0 == 0 {
		goto aF
	}
	a3 = fX
	ch = fY
	P = fZ
aG:
	j1 = m.G1
	if j1 == 0 {
		goto aH
	}
	Q = dI
aI:
	j2 = m.G1
	if base.B2i32(j2 == 0)|base.B2i32(o == 5) != 0 {
		goto aJ
	}
	W = ch
aK:
	j5 = m.G1
	if j5 == 0 {
		goto aL
	}
	ci = a3
	cj = bo
aM:
	j7 = m.G1
	if base.B2i32(j7 == 0)|base.B2i32(o == 6) != 0 {
		goto aN
	}
aO:
	gb = ci
	a4 = cj
aP:
	kK = m.G1
	if kK == 0 {
		goto aQ
	}
	ck = gb
aR:
	kL = m.G1
	if kL == 0 {
		goto aS
	}
	bq = ck
	cl = W
aT:
	kO = m.G1
	if base.B2i32(kO == 0)|base.B2i32(o == 7) != 0 {
		goto aU
	}
aV:
	kQ = m.G1
	if kQ == 0 {
		goto aW
	}
	gg = bq
	gh = cl
aX:
	kR = m.G1
	if kR == 0 {
		goto aY
	}
	gi = gg
	gj = a4
aZ:
	a5 = gi
	gk = O
	gl = gh
	ae = gj
	dT = ac
	dU = ad
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kS = m.G1
	if kS == 0 {
		goto a1
	}
	cm = a5
	cn = gk
	co = gl
	cp = ae
	cq = dT
	br = dU
a2:
	kU = m.G1
	if base.B2i32(kU == 0)|base.B2i32(o == 8) != 0 {
		goto a3
	}
	cr = cq
a4:
	kX = m.G1
	if kX == 0 {
		goto a5
	}
	gp = cr
a6:
	gq = cm
	dV = cn
	cs = co
	gr = cp
	gs = gp
	dW = br
a7:
	kY = m.G1
	if kY == 0 {
		goto a8
	}
	ct = gq
	cu = gr
	cv = gs
a9:
	k1 = m.G1
	if base.B2i32(k1 == 0)|base.B2i32(o == 9) != 0 {
		goto ba
	}
bb:
	bs = ct
	az = dV
	a6 = cs
	a7 = cu
	a8 = cv
	a9 = Q
	ba = dW
f:
	k3 = m.G1
	if k3 == 0 {
		goto bc
	}
	gv = bs
	dX = P
bd:
	k4 = m.G1
	if k4 == 0 {
		g = dX
		goto a
	}
	gw = gv
	dY = az
	gx = a6
	gy = dX
	gz = a7
	gA = a8
	gB = a9
	gC = V
	gD = aw
	gE = ba
	gF = aa
	gG = ab
	gH = ax
be:
	k5 = m.G1
	if k5 == 0 {
		goto bf
	}
	gJ = gw
	aN = gC
	af = gD
	aA = gF
	aB = gG
	aO = gH
bg:
	gK = gJ
	X = dY
	gL = gx
	gM = gy
	bt = gz
	aP = gA
	dZ = gB
	aQ = gE
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k6 = m.G1
	if k6 == 0 {
		goto bi
	}
	gO = gK
	bb = gL
	R = gM
bj:
	k7 = m.G1
	if k7 == 0 {
		goto bk
	}
	cw = gO
	U = dZ
bl:
	k9 = m.G1
	if base.B2i32(k9 == 0)|base.B2i32(o == 10) != 0 {
		goto bm
	}
	ag = bb
bn:
	lc = m.G1
	if lc == 0 {
		goto bo
	}
	cx = cw
	cy = bt
bp:
	le = m.G1
	if base.B2i32(le == 0)|base.B2i32(o == 11) != 0 {
		goto bq
	}
br:
	g0 = cx
	cz = cy
bs:
	lR = m.G1
	if lR == 0 {
		goto bt
	}
	cA = g0
bu:
	lS = m.G1
	if lS == 0 {
		goto bv
	}
	g1 = cA
	g2 = cz
bw:
	bc = g1
	g3 = X
	g4 = ag
	ah = g2
	ea = aP
	eb = aQ
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lT = m.G1
	if lT == 0 {
		goto by
	}
	cB = bc
	cC = g3
	cD = g4
	cE = ah
	cF = ea
	bv = eb
bz:
	lV = m.G1
	if base.B2i32(lV == 0)|base.B2i32(o == 12) != 0 {
		goto bA
	}
	cG = cF
bB:
	lY = m.G1
	if lY == 0 {
		goto bC
	}
	g7 = cG
bD:
	g8 = cB
	cH = cC
	bw = cD
	g9 = cE
	ha = g7
	cI = bv
bE:
	lZ = m.G1
	if lZ == 0 {
		goto bF
	}
	cJ = g8
	bx = g9
	by = ha
bG:
	l7 = m.G1
	if base.B2i32(l7 == 0)|base.B2i32(o == 13) != 0 {
		goto bH
	}
bI:
	l9 = m.G1
	if l9 == 0 {
		bd = cH
		cM = bw
		cN = bx
		cO = by
		cP = U
		cQ = cI
		goto g
	}
	hb = cJ
	cK = cH
	hc = bw
	hd = bx
	ec = by
	ed = cI
bJ:
	ma = m.G1
	if ma == 0 {
		goto bK
	}
	ee = hb
	ef = hc
	cL = hd
bL:
	md = m.G1
	if base.B2i32(md == 0)|base.B2i32(o == 14) != 0 {
		goto bM
	}
bN:
	mf = m.G1
	if mf != 0 {
		goto bO
	}
	hh = cK + 1
bP:
	bd = hh
	cM = ef
	cN = cL
	cO = ec
	cP = U
	cQ = ed
g:
	mg = m.G1
	if mg == 0 {
		goto bQ
	}
	hj = R
bR:
	g = hj
a:
	mi = m.G1
	if mi == 0 {
		goto bS
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn - 80
	ho = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ho)))
	hp = *(*int32)(unsafe.Add(a, uint32(f)))
	hq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	hr = *(*int32)(unsafe.Add(a, uint32(f)+12))
	hs = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ht = *(*int32)(unsafe.Add(a, uint32(f)+20))
	hu = *(*int32)(unsafe.Add(a, uint32(f)+24))
	hv = *(*int32)(unsafe.Add(a, uint32(f)+28))
	hw = *(*int32)(unsafe.Add(a, uint32(f)+32))
	hx = *(*int32)(unsafe.Add(a, uint32(f)+36))
	hy = *(*int32)(unsafe.Add(a, uint32(f)+40))
	hz = *(*int32)(unsafe.Add(a, uint32(f)+44))
	hA = *(*int32)(unsafe.Add(a, uint32(f)+48))
	hB = *(*int32)(unsafe.Add(a, uint32(f)+52))
	hC = *(*int32)(unsafe.Add(a, uint32(f)+56))
	hD = *(*int32)(unsafe.Add(a, uint32(f)+60))
	hE = *(*int32)(unsafe.Add(a, uint32(f)+64))
	hF = *(*int32)(unsafe.Add(a, uint32(f)+68))
	hG = *(*int32)(unsafe.Add(a, uint32(f)+72))
	hH = *(*int32)(unsafe.Add(a, uint32(f)+76))
	hI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = hp
	i = hI
	ai = hq
	d = hr
	bz = hs
	eh = ht
	bA = hu
	cR = hv
	cS = hw
	bB = hx
	cT = hy
	ei = hz
	ej = hA
	ek = hB
	cU = hC
	cV = hD
	cW = hE
	aj = hF
	ak = hG
	al = hH
	goto w
b:
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	*(*int32)(unsafe.Add(a, uint32(mk))) = K
	ml = m.G2
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = mn + 4
	mo = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+76)) = J
	mp = m.G2
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mp))) = mr + 80
	m.StepsLeft = b
	return 0
x:
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM - 4
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	o = hP
	goto y
z:
	hR = m.G0
	el = hR - 32
	m.G0 = el
	cX = base.B2i32(0 < d)
	k = el
	goto A
B:
	if cX == 0 {
		goto bT
	}
	bC = j + 496
	bD = j + 544
	ms = *(*int64)(unsafe.Add(a, uint32(bD)))
	if ms == 0 {
		goto o
	}
	mt = *(*int64)(unsafe.Add(a, uint32(ai)))
	mu = *(*int64)(unsafe.Add(a, uint32(bC)))
	if mt != mu {
		goto o
	}
	mv = *(*int64)(unsafe.Add(a, uint32(ai+8)))
	mw = *(*int64)(unsafe.Add(a, uint32(j+504)))
	if mv == mw {
		ew = bA
		ex = cR
		ey = cS
		ez = bB
		eA = cT
		goto bU
	}
o:
	bE = j + 528
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(bE))) = aU
	bF = j + 512
	*(*int64)(unsafe.Add(a, uint32(bF))) = aU
	*(*int64)(unsafe.Add(a, uint32(j+568))) = aU
	*(*int64)(unsafe.Add(a, uint32(j+560))) = aU
	*(*int64)(unsafe.Add(a, uint32(j+552))) = aU
	*(*int64)(unsafe.Add(a, uint32(j+536))) = aU
	*(*int64)(unsafe.Add(a, uint32(j+520))) = aU
	*(*int64)(unsafe.Add(a, uint32(bD))) = 1
	em = 1
	*(*uint8)(unsafe.Add(a, uint32(bE))) = uint8(em)
	*(*uint8)(unsafe.Add(a, uint32(bF))) = uint8(em)
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if cY != 0 {
		goto bV
	}
	et = bA
	eu = cY
	ev = bB
bW:
	my = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	*(*int64)(unsafe.Add(a, uint32(bC)+8)) = my
	mz = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(bC))) = mz
	ew = et
	ex = eu
	ey = bF
	ez = ev
	eA = bE
bU:
	c3 = base.B2i32(uint32(d) < 8)
	c4 = 0
	bH = ew
	eB = ex
	c5 = ey
	c6 = ez
	c7 = eA
	q = bD
	c8 = bC
	goto C
bT:
	g = 0
	goto a
bV:
	bG = ai
	cZ = cY
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	en = bF + cZ&15
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(en))))
	c0 = 1
	eo = 4
	hU = int32(int64(hT) | int64(c0<<(uint(int32(uint32(cZ&240)>>(uint(eo)%32)))%32)))
	*(*uint8)(unsafe.Add(a, uint32(en))) = uint8(hU)
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	ep = int32(uint32(hV) >> (uint(eo) % 32))
	eq = bE + ep
	hW = c0 << (uint(ep) % 32)
	*(*uint8)(unsafe.Add(a, uint32(eq))) = uint8(hW)
	er = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	c1 = bD + int32(uint32(er)>>3)&24
	mx = *(*int64)(unsafe.Add(a, uint32(c1)))
	*(*int64)(unsafe.Add(a, uint32(c1))) = mx | int64(1)<<(uint(base.I64_extend_i32_u(er))%64)
	es = bG + c0
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(es))))
	if c2 != 0 {
		bG = es
		cZ = c2
		goto bX
	}
	et = c1
	eu = c2
	ev = eq
	goto bW
D:
	if c3 == 0 {
		goto bY
	}
	eN = c4
	db = bH
	dc = c7
bZ:
	be = eN
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = int32(*(*int8)(unsafe.Add(a, uint32(i+be))))
	if bf < 0 {
		bg = be
		bK = db
		bL = bf
		bM = dc
		goto p
	}
	mI = *(*int64)(unsafe.Add(a, uint32(q+int32(uint32(bf)>>3)&536870904)))
	if base.I32_wrap_i64(int64(uint64(mI)>>(uint(base.I64_extend_i32_u(bf))%64)))&1 != 0 {
		dd = be
		goto h
	}
	eO = be + 1
	if eO != d {
		be = eO
		goto b0
	}
	bg = d
	bK = db
	bL = bf
	bM = dc
p:
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(j+486))))
	if eP != 0 {
		c = j
		fu = eP
		l = bz
		aG = bg
		do = bK
		dp = bL
		dq = c5
		b3 = c6
		fv = bM
		b4 = c8
		b5 = cU
		b6 = cV
		b7 = cW
		goto al
	}
	if !(uint32(bg) < uint32(d)) {
		g = 0
		goto a
	}
	aD = bz - 1
	am = j + 172
	eQ = bg
	eR = bK
	eS = bL
	eT = bM
	an = j + 276
	ao = j + 4
	aE = j + 336
	goto E
h:
	g = i + dd
	goto a
b1:
	dd = N + 7
	goto h
b2:
	g = i + (N + 6)
	goto a
b3:
	g = i + (N + 5)
	goto a
b4:
	g = i + (N + 4)
	goto a
b5:
	g = i + (N + 3)
	goto a
b6:
	g = i + (N + 2)
	goto a
b7:
	g = i + (N + 1)
	goto a
bY:
	c9 = d & 2147483640
	N = 0
	eC = bH
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = i + N
	eg = *(*int64)(unsafe.Add(a, uint32(Y)))
	if eg&-9187201950435737472 != 0 {
		bJ = N
		da = eC
		eM = Y
		goto b9
	}
	mA = *(*int64)(unsafe.Add(a, uint32(q+int32(uint32(base.I32_wrap_i64(eg))>>3)&8)))
	if base.I32_wrap_i64(int64(uint64(mA)>>(uint(eg)%64)))&1 != 0 {
		dd = N
		goto h
	}
	eD = 1
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(Y+eD))))
	mB = *(*int64)(unsafe.Add(a, uint32(q+int32(uint32(eE)>>3)&24)))
	if base.I32_wrap_i64(int64(uint64(mB)>>(uint(base.I64_extend_i32_u(eE))%64)))&eD != 0 {
		goto b7
	}
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(Y+2))))
	mC = *(*int64)(unsafe.Add(a, uint32(q+int32(uint32(eF)>>3)&24)))
	if base.I32_wrap_i64(int64(uint64(mC)>>(uint(base.I64_extend_i32_u(eF))%64)))&1 != 0 {
		goto b6
	}
	eG = 3
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(Y+eG))))
	mD = *(*int64)(unsafe.Add(a, uint32(q+int32(uint32(eH)>>(uint(eG)%32))&24)))
	if base.I32_wrap_i64(int64(uint64(mD)>>(uint(base.I64_extend_i32_u(eH))%64)))&1 != 0 {
		goto b5
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(Y+4))))
	mE = *(*int64)(unsafe.Add(a, uint32(q+int32(uint32(eI)>>3)&24)))
	if base.I32_wrap_i64(int64(uint64(mE)>>(uint(base.I64_extend_i32_u(eI))%64)))&1 != 0 {
		goto b4
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(Y+5))))
	mF = *(*int64)(unsafe.Add(a, uint32(q+int32(uint32(eJ)>>3)&24)))
	if base.I32_wrap_i64(int64(uint64(mF)>>(uint(base.I64_extend_i32_u(eJ))%64)))&1 != 0 {
		goto b3
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(Y+6))))
	mG = *(*int64)(unsafe.Add(a, uint32(q+int32(uint32(bI)>>3)&24)))
	if base.I32_wrap_i64(int64(uint64(mG)>>(uint(base.I64_extend_i32_u(bI))%64)))&1 != 0 {
		goto b2
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(Y+7))))
	mH = *(*int64)(unsafe.Add(a, uint32(q+int32(uint32(eK)>>3)&24)))
	if base.I32_wrap_i64(int64(uint64(mH)>>(uint(base.I64_extend_i32_u(eK))%64)))&1 != 0 {
		goto b1
	}
	eL = N + 16
	if uint32(eL) <= uint32(d) {
		N = N + 8
		eC = bI
		goto b8
	}
	bJ = c9
	da = bI
	eM = eL
b9:
	if uint32(d) <= uint32(bJ) {
		bg = bJ
		bK = da
		bL = eM
		bM = c9
		goto p
	}
	eN = bJ
	db = da
	dc = c9
	goto bZ
G:
	de = i + S
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(de))))
	mJ = *(*int64)(unsafe.Add(a, uint32(q+int32(uint32(bO)>>3)&24)))
	if base.I32_wrap_i64(int64(uint64(mJ)>>(uint(base.I64_extend_i32_u(bO))%64)))&1 != 0 {
		g = de
		goto a
	}
	bP = base.B2i32(base.I32_extend8_s(bO) < 0)
	bQ = bO
	L = de
	goto H
I:
	if bP != 0 {
		T = d - S
		goto J
	}
	bl = bP
	au = S + 1
	aW = bQ
	aX = bN
	aY = ap
	aZ = aq
	a0 = ar
	goto e
K:
	h1 = m.G1
	if h1 == 2 {
		goto ca
	}
	eY = 0
cb:
	h8 = m.G1
	eZ = 0
	if base.B2i32(h8 == eZ)&base.B2i32(eZ <= T) != 0 {
		goto cc
	}
	ij = m.G1
	e5 = 0
	if base.B2i32(ij == e5)|base.B2i32(eY == e5) != 0 {
		goto cd
	}
ce:
	il = m.G1
	if il == 0 {
		goto cf
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ir = m.G1
	if ir == 1 {
		s = T
		t = i
		u = aD
		v = d
		w = am
		x = S
		y = bQ
		z = L
		A = bN
		B = ap
		C = aq
		D = an
		E = ao
		F = aE
		G = ar
		H = aj
		I = ak
		J = al
		K = 0
		goto b
	}
	aF = bh
	goto L
cg:
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(in))) = 0
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq + 4
	bh = 0
	goto c
ca:
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 - 4
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	eY = h7
	goto cb
cc:
	e0 = 0
	if T == e0 {
		df = e0
		goto q
	}
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(h9)+uint32(_consts[74]))))
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(ia)+uint32(_consts[75]))))
	if e1 == 0 {
		goto ch
	}
	if T == 1 {
		goto i
	}
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(L+1))))
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(ib)+uint32(_consts[74]))))
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(ic+e1<<4)+uint32(_consts[75]))))
	if e2 == 0 {
		goto ci
	}
	if T == 2 {
		goto i
	}
	id = int32(*(*uint8)(unsafe.Add(a, uint32(L+2))))
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(id)+uint32(_consts[74]))))
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(ie+e2<<4)+uint32(_consts[75]))))
	if e3 == 0 {
		goto cj
	}
	if T == 3 {
		goto i
	}
	e4 = 4
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(L+3))))
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(ig)+uint32(_consts[74]))))
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(ih+e3<<(uint(e4)%32))+uint32(_consts[75]))))
	if ii == 0 {
		df = e4
		goto q
	}
i:
	df = 0
q:
	bh = df
	goto c
ch:
	bh = 1
	goto c
ci:
	bh = 2
	goto c
cj:
	bh = 3
	goto c
cd:
	m.StepsLeft = b - 1
	Fn9753(m, 16951989, 16908904, 365, 16856397)
	a = m.M
	b = m.StepsLeft
	ik = m.G1
	if ik == 1 {
		goto cg
	}
	goto ce
cf:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	e6 = 0
	dg = base.B2i32(aF == e6)
	if dg != e6 {
		bR = dg
		goto N
	}
	bl = T
	au = S + aF
	aW = aF
	aX = dg
	aY = ap
	aZ = aq
	a0 = ar
	goto e
O:
	switch aD {
	case 0:
	case 1:
		goto ck
	default:
		bT = T
		e9 = aF
		fa = bR
		goto T
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aE)))
	iu = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = iu
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(e7+9))))
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = iv
	e8 = *(*int32)(unsafe.Add(a, uint32(am)))
	mK = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = mK
	bi = k + 16
	bS = e8
	bj = L - e8
	goto P
ck:
	bl = T
	au = S + 1
	aW = aF
	aX = bR
	aY = ap
	aZ = aq
	a0 = ar
	goto e
Q:
	dh = 1
	m.StepsLeft = b - 1
	Fn9231(m, ao, an, bj, dh, 153, bi)
	a = m.M
	b = m.StepsLeft
	ix = m.G1
	if ix == dh {
		s = bi
		t = i
		u = aD
		v = d
		w = am
		x = S
		y = bS
		z = L
		A = bj
		B = ap
		C = aq
		D = an
		E = ao
		F = aE
		G = ar
		H = aj
		I = ak
		J = al
		K = dh
		goto b
	}
	goto R
S:
	bl = bi
	au = S + 1
	aW = bS
	aX = bj
	aY = ap
	aZ = aq
	a0 = ar
	goto e
U:
	fb = -1
	fc = S + 1
	goto V
X:
	iB = base.B2i32(uint32(d) <= uint32(Z))
	if uint32(d) <= uint32(Z) {
		dl = Z
		bZ = aV
		fq = iB
		dm = di
		fr = Z
		dn = dj
		goto ad
	}
	ff = 1
	bU = Z
	bV = aV
	bW = aV - ff
	as = bT + aV
	bX = Z + ff
	at = i + Z
	goto Y
Z:
	iD = m.G1
	if iD == 2 {
		goto cl
	}
	fg = 0
cm:
	iK = m.G1
	fh = 0
	if base.B2i32(iK == fh)&base.B2i32(fh <= as) != 0 {
		goto cn
	}
	iU = m.G1
	fn = 0
	if base.B2i32(iU == fn)|base.B2i32(fg == fn) != 0 {
		goto co
	}
cp:
	iW = m.G1
	if iW == 0 {
		goto cq
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	i2 = m.G1
	if i2 == 1 {
		s = bT
		t = i
		u = aD
		v = d
		w = am
		x = bU
		y = bV
		z = L
		A = bW
		B = as
		C = bX
		D = an
		E = ao
		F = aE
		G = at
		H = aj
		I = ak
		J = al
		K = 2
		goto b
	}
	bY = bk
	goto aa
cr:
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = 0
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 + 4
	bk = 0
	goto d
cl:
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG - 4
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	fg = iJ
	goto cm
cn:
	fi = 0
	if as == fi {
		dk = fi
		goto r
	}
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(iL)+uint32(_consts[74]))))
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(iM)+uint32(_consts[75]))))
	if fj == 0 {
		goto cs
	}
	if as == 1 {
		goto j
	}
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(at+1))))
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(iN)+uint32(_consts[74]))))
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(iO+fj<<4)+uint32(_consts[75]))))
	if fk == 0 {
		goto ct
	}
	if as == 2 {
		goto j
	}
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(at+2))))
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(iP)+uint32(_consts[74]))))
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(iQ+fk<<4)+uint32(_consts[75]))))
	if fl == 0 {
		goto cu
	}
	if as == 3 {
		goto j
	}
	fm = 4
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(at+3))))
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(iR)+uint32(_consts[74]))))
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(iS+fl<<(uint(fm)%32))+uint32(_consts[75]))))
	if iT == 0 {
		dk = fm
		goto r
	}
j:
	dk = 0
r:
	bk = dk
	goto d
cs:
	bk = 1
	goto d
ct:
	bk = 2
	goto d
cu:
	bk = 3
	goto d
co:
	m.StepsLeft = b - 1
	Fn9753(m, 16951989, 16908904, 365, 16856397)
	a = m.M
	b = m.StepsLeft
	iV = m.G1
	if iV == 1 {
		goto cr
	}
	goto cp
cq:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	fo = base.B2i32(bY == 0)
	if bY == 0 {
		fd = bU
		fe = bV
		aV = bW
		di = fo
		Z = bX
		dj = at
		goto W
	}
	fp = fo
	goto ac
ae:
	i5 = *(*int32)(unsafe.Add(a, uint32(am)))
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	b0 = i6
	b1 = 0 - bZ
	b2 = L - i5
	goto af
ag:
	m.StepsLeft = b - 1
	Fn9228(m, ao, an, b2, b1, 154, b0)
	a = m.M
	b = m.StepsLeft
	i8 = m.G1
	if i8 == 1 {
		s = b0
		t = i
		u = aD
		v = d
		w = am
		x = dl
		y = bZ
		z = L
		A = b1
		B = dm
		C = b2
		D = an
		E = ao
		F = aE
		G = dn
		H = aj
		I = ak
		J = al
		K = 3
		goto b
	}
	goto ah
ai:
	fs = base.B2i32(uint32(au) < uint32(d))
	if uint32(au) < uint32(d) {
		eU = fs
		S = au
		eV = aW
		eW = L
		bN = aX
		ap = aY
		aq = aZ
		ar = a0
		goto F
	}
	ft = fs
	goto aj
ak:
	g = 0
	goto a
am:
	fw = *(*int32)(unsafe.Add(a, uint32(c+336)))
	b8 = base.B2i32(fw != 18098568)
	dr = fw
	goto an
ao:
	if b8 != 0 {
		r = i
		fU = b8
		e = d
		ce = aG
		dF = do
		dG = dp
		dH = dq
		p = dr
		goto az
	}
	fx = 0
	jd = base.B2i32(uint32(d) <= uint32(aG))
	if uint32(d) <= uint32(aG) {
		g = fx
		goto a
	}
	fy = i + aG
	ds = jd
	b9 = c + 172
	fz = fy
	ca = fx
	fA = d - aG
	fB = fy
	goto ap
ar:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	mL = *(*int64)(unsafe.Add(a, uint32(q+int32(uint32(dt)>>3)&24)))
	fE = 0
	fF = base.B2i32(base.I32_wrap_i64(int64(uint64(mL)>>(uint(base.I64_extend_i32_u(dt))%64)))&1 == fE)
	if fF != fE {
		du = fF
		a2 = dt
		goto as
	}
	g = a1
	goto a
at:
	if l != 0 {
		cd = du
		goto n
	}
	jg = base.B2i32(0 <= base.I32_extend8_s(a2))
	if 0 <= base.I32_extend8_s(a2) {
		cd = jg
		goto n
	}
	jh = *(*int32)(unsafe.Add(a, uint32(b9)))
	cc = bm - jh
	goto au
av:
	bn = 0
	jj = m.G1
	if jj == 2 {
		goto cv
	}
	aI = c
	dv = cc
	dw = 1
	fG = bn
	fH = bn
	fI = bn
	fJ = bn
cw:
	jv = m.G1
	if jv == 2 {
		goto cx
	}
	fK = bn
cy:
	jC = m.G1
	if jC == 0 {
		goto cz
	}
	dx = fG
	dy = fH
	av = fI
	dz = fJ
cA:
	jE = m.G1
	if jE == 0 {
		goto cB
	}
	dB = dy
	dC = dz
cC:
	jH = m.G1
	fO = 0
	if base.B2i32(jH == fO)|base.B2i32(fK == fO) != 0 {
		goto cD
	}
k:
	jJ = m.G1
	if jJ == 0 {
		goto cE
	}
s:
	jU = m.G1
	if jU == 1 {
		s = c
		t = cc
		u = ds
		v = b9
		w = l
		x = a1
		y = a2
		z = ca
		A = cb
		B = b3
		C = bm
		D = b4
		E = b5
		F = b6
		G = b7
		H = aj
		I = ak
		J = al
		K = 4
		goto b
	}
	goto aw
cv:
	jk = m.G2
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = jm - 28
	jn = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(jn)))
	jo = *(*int32)(unsafe.Add(a, uint32(aH)))
	jp = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	jq = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	jr = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	js = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	jt = *(*int32)(unsafe.Add(a, uint32(aH)+20))
	ju = *(*int32)(unsafe.Add(a, uint32(aH)+24))
	aI = jo
	dv = jp
	dw = jq
	fG = ju
	fH = jr
	fI = js
	fJ = jt
	goto cw
cF:
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = 0
	jN = m.G2
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = jP + 4
	jQ = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aI
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = dv
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = dw
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = dB
	*(*int32)(unsafe.Add(a, uint32(aJ)+16)) = av
	*(*int32)(unsafe.Add(a, uint32(aJ)+20)) = dC
	*(*int32)(unsafe.Add(a, uint32(aJ)+24)) = dx
	jR = m.G2
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = jT + 28
	goto s
cx:
	jw = m.G2
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(jw))) = jy - 4
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	fK = jB
	goto cy
cz:
	jD = m.G0
	fL = jD - 16
	m.G0 = fL
	fM = aI + 456
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	dx = fM
	dy = base.B2i32(fN == 0)
	av = fL
	dz = fN
	goto cA
cB:
	if dy != 0 {
		goto k
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aI+336)))
	if dz == dA {
		goto k
	}
	jF = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = jF
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(dA+9))))
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = jG
	mM = *(*int64)(unsafe.Add(a, uint32(av)+8))
	*(*int64)(unsafe.Add(a, uint32(av))) = mM
	dB = aI + 4
	dC = aI + 276
	goto cC
cD:
	m.StepsLeft = b - 1
	Fn9231(m, dB, dC, dv, dw, 187, av)
	a = m.M
	b = m.StepsLeft
	jI = m.G1
	if jI == 1 {
		goto cF
	}
	goto k
cE:
	jK = *(*int32)(unsafe.Add(a, uint32(aI+336)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = jK
	m.G0 = av + 16
	goto s
ax:
	dD = 1
	fP = bm + dD
	fQ = a1 + dD
	dE = cb - dD
	if dE != 0 {
		fC = cd
		a1 = fQ
		fD = a2
		cb = dE
		bm = fP
		goto aq
	}
	fR = fQ
	fS = dE
	fT = fP
	goto ay
aA:
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(p+8))))
	cf = base.B2i32(uint32(jY) < 2)
	goto aB
aC:
	if cf != 0 {
		gw = cf
		dY = ce
		gx = dF
		gy = dG
		gz = dH
		gA = b3
		gB = b4
		gC = b5
		gD = b6
		gE = b7
		gF = aj
		gG = ak
		gH = al
		goto be
	}
	fV = base.B2i32(uint32(ce) < uint32(e))
	if fV != 0 {
		fW = fV
		V = c + 172
		aw = l - 1
		aa = c + 276
		ab = c + 4
		ax = c + 336
		goto aD
	}
	g = 0
	goto a
aF:
	dJ = r + O
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(dJ))))
	mN = *(*int64)(unsafe.Add(a, uint32(q+int32(uint32(cg)>>3)&24)))
	if base.I32_wrap_i64(int64(uint64(mN)>>(uint(base.I64_extend_i32_u(cg))%64)))&1 != 0 {
		g = dJ
		goto a
	}
	a3 = base.B2i32(base.I32_extend8_s(cg) < 0)
	ch = cg
	P = dJ
	goto aG
aH:
	if a3 != 0 {
		Q = e - O
		goto aI
	}
	bs = a3
	az = O + 1
	a6 = ch
	a7 = bo
	a8 = ac
	a9 = dI
	ba = ad
	goto f
aJ:
	m.StepsLeft = b - 1
	j3 = Fn9237(m, p, P, Q)
	a = m.M
	b = m.StepsLeft
	j4 = m.G1
	if j4 == 1 {
		s = c
		t = r
		u = a3
		v = e
		w = l
		x = O
		y = ch
		z = P
		A = bo
		B = ac
		C = p
		D = Q
		E = V
		F = aw
		G = ad
		H = aa
		I = ab
		J = ax
		K = 5
		goto b
	}
	W = j3
	goto aK
aL:
	if l != 0 {
		gb = a3
		a4 = bo
		goto aP
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(V)))
	f0 = 1
	if uint32(W) <= uint32(f0) {
		goto cG
	}
	f1 = W
cH:
	ci = f1
	cj = P - j6
	goto aM
cG:
	f1 = f0
	goto cH
aN:
	bp = 0
	j8 = m.G1
	if j8 == 2 {
		goto cI
	}
	aL = c
	dK = cj
	dL = ci
	f2 = bp
	f3 = bp
	f4 = bp
	f5 = bp
cJ:
	kk = m.G1
	if kk == 2 {
		goto cK
	}
	f6 = bp
cL:
	kr = m.G1
	if kr == 0 {
		goto cM
	}
	dM = f2
	dN = f3
	ay = f4
	dO = f5
cN:
	kt = m.G1
	if kt == 0 {
		goto cO
	}
	dQ = dN
	dR = dO
cP:
	kw = m.G1
	ga = 0
	if base.B2i32(kw == ga)|base.B2i32(f6 == ga) != 0 {
		goto cQ
	}
l:
	ky = m.G1
	if ky == 0 {
		goto cR
	}
t:
	kJ = m.G1
	if kJ == 1 {
		s = c
		t = r
		u = ci
		v = e
		w = l
		x = O
		y = W
		z = P
		A = cj
		B = ac
		C = p
		D = Q
		E = V
		F = aw
		G = ad
		H = aa
		I = ab
		J = ax
		K = 6
		goto b
	}
	goto aO
cI:
	j9 = m.G2
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = kb - 28
	kc = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(kc)))
	kd = *(*int32)(unsafe.Add(a, uint32(aK)))
	ke = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	kf = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	kg = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	kh = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	ki = *(*int32)(unsafe.Add(a, uint32(aK)+20))
	kj = *(*int32)(unsafe.Add(a, uint32(aK)+24))
	aL = kd
	dK = ke
	dL = kf
	f2 = kj
	f3 = kg
	f4 = kh
	f5 = ki
	goto cJ
cS:
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = 0
	kC = m.G2
	kD = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(kC))) = kE + 4
	kF = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aL
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = dK
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = dL
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = dQ
	*(*int32)(unsafe.Add(a, uint32(aM)+16)) = ay
	*(*int32)(unsafe.Add(a, uint32(aM)+20)) = dR
	*(*int32)(unsafe.Add(a, uint32(aM)+24)) = dM
	kG = m.G2
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(kG))) = kI + 28
	goto t
cK:
	kl = m.G2
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = kn - 4
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	f6 = kq
	goto cL
cM:
	ks = m.G0
	f7 = ks - 16
	m.G0 = f7
	f8 = aL + 456
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	dM = f8
	dN = base.B2i32(f9 == 0)
	ay = f7
	dO = f9
	goto cN
cO:
	if dN != 0 {
		goto l
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aL+336)))
	if dO == dP {
		goto l
	}
	ku = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = ku
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(dP+9))))
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = kv
	mO = *(*int64)(unsafe.Add(a, uint32(ay)+8))
	*(*int64)(unsafe.Add(a, uint32(ay))) = mO
	dQ = aL + 4
	dR = aL + 276
	goto cP
cQ:
	m.StepsLeft = b - 1
	Fn9231(m, dQ, dR, dK, dL, 187, ay)
	a = m.M
	b = m.StepsLeft
	kx = m.G1
	if kx == 1 {
		goto cS
	}
	goto l
cR:
	kz = *(*int32)(unsafe.Add(a, uint32(aL+336)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = kz
	m.G0 = ay + 16
	goto t
aQ:
	gc = 0
	dS = base.B2i32(W == gc)
	if dS != gc {
		ck = dS
		goto aR
	}
	bs = dS
	az = O + W
	a6 = W
	a7 = a4
	a8 = ac
	a9 = Q
	ba = ad
	goto f
aS:
	switch aw {
	case 0:
	case 1:
		goto cT
	default:
		gg = ck
		gh = W
		goto aX
	}
	gd = *(*int32)(unsafe.Add(a, uint32(ax)))
	kM = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = kM
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(gd+9))))
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = kN
	ge = *(*int32)(unsafe.Add(a, uint32(V)))
	mP = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(k))) = mP
	bq = P - ge
	cl = ge
	goto aT
cT:
	bs = ck
	az = O + 1
	a6 = W
	a7 = a4
	a8 = ac
	a9 = Q
	ba = ad
	goto f
aU:
	gf = 1
	m.StepsLeft = b - 1
	Fn9231(m, ab, aa, bq, gf, 153, k)
	a = m.M
	b = m.StepsLeft
	kP = m.G1
	if kP == gf {
		s = c
		t = r
		u = bq
		v = e
		w = l
		x = O
		y = cl
		z = P
		A = a4
		B = ac
		C = p
		D = Q
		E = V
		F = aw
		G = ad
		H = aa
		I = ab
		J = ax
		K = 7
		goto b
	}
	goto aV
aW:
	bs = bq
	az = O + 1
	a6 = cl
	a7 = a4
	a8 = ac
	a9 = Q
	ba = ad
	goto f
aY:
	gi = -1
	gj = O + 1
	goto aZ
a1:
	kT = base.B2i32(uint32(e) <= uint32(ae))
	if uint32(e) <= uint32(ae) {
		gq = kT
		dV = ae
		cs = a5
		gr = ae
		gs = dT
		dW = dU
		goto a7
	}
	gm = 1
	cm = a5 - gm
	cn = ae
	co = a5
	cp = ae + gm
	cq = a5 + Q
	br = r + ae
	goto a2
a3:
	m.StepsLeft = b - 1
	kV = Fn9237(m, p, br, cq)
	a = m.M
	b = m.StepsLeft
	kW = m.G1
	if kW == 1 {
		s = c
		t = r
		u = cm
		v = e
		w = l
		x = cn
		y = co
		z = P
		A = cp
		B = cq
		C = p
		D = Q
		E = V
		F = aw
		G = br
		H = aa
		I = ab
		J = ax
		K = 8
		goto b
	}
	cr = kV
	goto a4
a5:
	gn = base.B2i32(cr == 0)
	if cr == 0 {
		a5 = cm
		gk = cn
		gl = co
		ae = cp
		dT = gn
		dU = br
		goto a0
	}
	gp = gn
	goto a6
a8:
	kZ = *(*int32)(unsafe.Add(a, uint32(V)))
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	ct = k0
	cu = 0 - cs
	cv = P - kZ
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn9228(m, ab, aa, cv, cu, 154, ct)
	a = m.M
	b = m.StepsLeft
	k2 = m.G1
	if k2 == 1 {
		s = c
		t = r
		u = ct
		v = e
		w = l
		x = dV
		y = cs
		z = P
		A = cu
		B = cv
		C = p
		D = Q
		E = V
		F = aw
		G = dW
		H = aa
		I = ab
		J = ax
		K = 9
		goto b
	}
	goto bb
bc:
	gt = 0
	gu = base.B2i32(uint32(az) < uint32(e))
	if uint32(az) < uint32(e) {
		fX = gu
		O = az
		fY = a6
		fZ = gt
		bo = a7
		ac = a8
		dI = a9
		ad = ba
		goto aE
	}
	gv = gu
	dX = gt
	goto bd
bf:
	gI = base.B2i32(uint32(dY) < uint32(e))
	if gI != 0 {
		gJ = gI
		aN = base.B2i32(l == 2)
		af = c + 172
		aA = c + 276
		aB = c + 4
		aO = c + 336
		goto bg
	}
	g = 0
	goto a
bi:
	d0 = r + X
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(d0))))
	mQ = *(*int64)(unsafe.Add(a, uint32(q+int32(uint32(d1)>>3)&24)))
	gN = base.I32_wrap_i64(int64(uint64(mQ)>>(uint(base.I64_extend_i32_u(d1))%64))) & 1
	if gN != 0 {
		g = d0
		goto a
	}
	gO = gN
	bb = d1
	R = d0
	goto bj
bk:
	if aN == 0 {
		goto cU
	}
cV:
	bd = X + 1
	cM = bb
	cN = bt
	cO = aP
	cP = dZ
	cQ = aQ
	goto g
cW:
	cw = k8
	U = e - X
	goto bl
cU:
	k8 = base.B2i32(base.I32_extend8_s(bb) < 0)
	if base.I32_extend8_s(bb) < 0 {
		goto cW
	}
	goto cV
bm:
	m.StepsLeft = b - 1
	la = Fn9237(m, p, R, U)
	a = m.M
	b = m.StepsLeft
	lb = m.G1
	if lb == 1 {
		s = c
		t = r
		u = cw
		v = e
		w = l
		x = X
		y = bb
		z = R
		A = bt
		B = aP
		C = p
		D = U
		E = aN
		F = af
		G = aQ
		H = aA
		I = aB
		J = aO
		K = 10
		goto b
	}
	ag = la
	goto bn
bo:
	if l != 0 {
		g0 = cw
		cz = bt
		goto bs
	}
	ld = *(*int32)(unsafe.Add(a, uint32(af)))
	gP = 1
	if uint32(ag) <= uint32(gP) {
		goto cX
	}
	gQ = ag
cY:
	cx = gQ
	cy = R - ld
	goto bp
cX:
	gQ = gP
	goto cY
bq:
	bu = 0
	lf = m.G1
	if lf == 2 {
		goto cZ
	}
	aS = c
	d2 = cy
	d3 = cx
	gR = bu
	gS = bu
	gT = bu
	gU = bu
c0:
	lr = m.G1
	if lr == 2 {
		goto c1
	}
	gV = bu
c2:
	ly = m.G1
	if ly == 0 {
		goto c3
	}
	d4 = gR
	d5 = gS
	aC = gT
	d6 = gU
c4:
	lA = m.G1
	if lA == 0 {
		goto c5
	}
	d8 = d5
	d9 = d6
c6:
	lD = m.G1
	gZ = 0
	if base.B2i32(lD == gZ)|base.B2i32(gV == gZ) != 0 {
		goto c7
	}
m:
	lF = m.G1
	if lF == 0 {
		goto c8
	}
u:
	lQ = m.G1
	if lQ == 1 {
		s = c
		t = r
		u = cx
		v = e
		w = l
		x = X
		y = ag
		z = R
		A = cy
		B = aP
		C = p
		D = U
		E = aN
		F = af
		G = aQ
		H = aA
		I = aB
		J = aO
		K = 11
		goto b
	}
	goto br
cZ:
	lg = m.G2
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = li - 28
	lj = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(lj)))
	lk = *(*int32)(unsafe.Add(a, uint32(aR)))
	ll = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	lm = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	ln = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	lo = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	lp = *(*int32)(unsafe.Add(a, uint32(aR)+20))
	lq = *(*int32)(unsafe.Add(a, uint32(aR)+24))
	aS = lk
	d2 = ll
	d3 = lm
	gR = lq
	gS = ln
	gT = lo
	gU = lp
	goto c0
c9:
	lH = m.G2
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	*(*int32)(unsafe.Add(a, uint32(lI))) = 0
	lJ = m.G2
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lJ))) = lL + 4
	lM = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aS
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = d2
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = d3
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = d8
	*(*int32)(unsafe.Add(a, uint32(aT)+16)) = aC
	*(*int32)(unsafe.Add(a, uint32(aT)+20)) = d9
	*(*int32)(unsafe.Add(a, uint32(aT)+24)) = d4
	lN = m.G2
	lO = m.G2
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	*(*int32)(unsafe.Add(a, uint32(lN))) = lP + 28
	goto u
c1:
	ls = m.G2
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = lu - 4
	lv = m.G2
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	gV = lx
	goto c2
c3:
	lz = m.G0
	gW = lz - 16
	m.G0 = gW
	gX = aS + 456
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	d4 = gX
	d5 = base.B2i32(gY == 0)
	aC = gW
	d6 = gY
	goto c4
c5:
	if d5 != 0 {
		goto m
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aS+336)))
	if d6 == d7 {
		goto m
	}
	lB = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = lB
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(d7+9))))
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = lC
	mR = *(*int64)(unsafe.Add(a, uint32(aC)+8))
	*(*int64)(unsafe.Add(a, uint32(aC))) = mR
	d8 = aS + 4
	d9 = aS + 276
	goto c6
c7:
	m.StepsLeft = b - 1
	Fn9231(m, d8, d9, d2, d3, 187, aC)
	a = m.M
	b = m.StepsLeft
	lE = m.G1
	if lE == 1 {
		goto c9
	}
	goto m
c8:
	lG = *(*int32)(unsafe.Add(a, uint32(aS+336)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = lG
	m.G0 = aC + 16
	goto u
bt:
	if ag == 0 {
		cA = base.B2i32(l == 1)
		goto bu
	}
	bd = X + ag
	cM = ag
	cN = cz
	cO = aP
	cP = U
	cQ = aQ
	goto g
bv:
	if cA != 0 {
		hb = cA
		cK = X
		hc = ag
		hd = cz
		ec = aP
		ed = aQ
		goto bJ
	}
	g1 = -1
	g2 = X + 1
	goto bw
by:
	lU = base.B2i32(uint32(e) <= uint32(ah))
	if uint32(e) <= uint32(ah) {
		g8 = lU
		cH = ah
		bw = bc
		g9 = ah
		ha = ea
		cI = eb
		goto bE
	}
	g5 = 1
	cB = bc - g5
	cC = ah
	cD = bc
	cE = ah + g5
	cF = bc + U
	bv = r + ah
	goto bz
bA:
	m.StepsLeft = b - 1
	lW = Fn9237(m, p, bv, cF)
	a = m.M
	b = m.StepsLeft
	lX = m.G1
	if lX == 1 {
		s = c
		t = r
		u = cB
		v = e
		w = l
		x = cC
		y = cD
		z = R
		A = cE
		B = cF
		C = p
		D = U
		E = aN
		F = af
		G = bv
		H = aA
		I = aB
		J = aO
		K = 12
		goto b
	}
	cG = lW
	goto bB
bC:
	g6 = base.B2i32(cG == 0)
	if cG == 0 {
		bc = cB
		g3 = cC
		g4 = cD
		ah = cE
		ea = g6
		eb = bv
		goto bx
	}
	g7 = g6
	goto bD
bF:
	l5 = *(*int32)(unsafe.Add(a, uint32(af)))
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	cJ = l6
	bx = 0 - bw
	by = R - l5
	goto bG
bH:
	m.StepsLeft = b - 1
	Fn9228(m, aB, aA, by, bx, 154, cJ)
	a = m.M
	b = m.StepsLeft
	l8 = m.G1
	if l8 == 1 {
		s = c
		t = r
		u = cJ
		v = e
		w = l
		x = cH
		y = bw
		z = R
		A = bx
		B = by
		C = p
		D = U
		E = aN
		F = af
		G = cI
		H = aA
		I = aB
		J = aO
		K = 13
		goto b
	}
	goto bI
bK:
	he = *(*int32)(unsafe.Add(a, uint32(aO)))
	mb = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = mb
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(he+9))))
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = mc
	hf = *(*int32)(unsafe.Add(a, uint32(af)))
	mS = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = mS
	ee = k + 8
	ef = hf
	cL = R - hf
	goto bL
bM:
	hg = 1
	m.StepsLeft = b - 1
	Fn9231(m, aB, aA, cL, hg, 153, ee)
	a = m.M
	b = m.StepsLeft
	me = m.G1
	if me == hg {
		s = c
		t = r
		u = ee
		v = e
		w = l
		x = cK
		y = ef
		z = R
		A = cL
		B = ec
		C = p
		D = U
		E = aN
		F = af
		G = ed
		H = aA
		I = aB
		J = aO
		K = 14
		goto b
	}
	goto bN
bO:
	hh = cK
	goto bP
bQ:
	hi = 0
	mh = base.B2i32(uint32(bd) < uint32(e))
	if uint32(bd) < uint32(e) {
		gK = mh
		X = bd
		gL = cM
		gM = hi
		bt = cN
		aP = cO
		dZ = cP
		aQ = cQ
		goto bh
	}
	hj = hi
	goto bR
bS:
	m.G0 = k + 32
	m.StepsLeft = b
	return g
}
func Fn9628(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	hl = *(*int32)(unsafe.Add(a, _consts[76]))
	bV = hl
	goto bb
bc:
	m.StepsLeft = b - 1
	hn = Fn3063(m, bV, aH)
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
	hF = *(*int32)(unsafe.Add(a, _consts[77]))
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
	hX = Fn6086(m, aO, bY, bZ, dT)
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
	id = Fn6077(m, O)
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
	ii = *(*int32)(unsafe.Add(a, _consts[77]))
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
	iA = Fn6086(m, aS, b2, b3, d2)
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
	iQ = Fn6077(m, ac)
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
	iT = *(*int32)(unsafe.Add(a, _consts[78]))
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
	jb = Fn6086(m, aV, b6, b7, d9)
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
	jr = Fn6077(m, P)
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
	ju = Fn3077(m, w, P)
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
	jA = Fn6077(m, w)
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
		jG = *(*int32)(unsafe.Add(a, _consts[77]))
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
	jY = Fn6086(m, aZ, ch, ci, el)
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
	kd = Fn6077(m, ag)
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
	kx = *(*int32)(unsafe.Add(a, _consts[76]))
	cl = kx
	goto cy
cz:
	m.StepsLeft = b - 1
	kz = Fn3063(m, cl, a3)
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
	Fn9753(m, 16983047, 16908959, 2071, 16877670)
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
	k9 = *(*int32)(unsafe.Add(a, uint32(cp<<2)+uint32(_consts[79])))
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
	lC = Fn9840(m, ah)
	a = m.M
	b = m.StepsLeft
	lD = *(*int32)(unsafe.Add(a, _consts[6]))
	cs = lC
	ct = lD
	goto d0
d1:
	eM = 0
	m.StepsLeft = b - 1
	lF = Fn7938(m, ah, cs, ct, eM)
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
	lT = Fn7945(m, cv)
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
	ml = *(*int32)(unsafe.Add(a, _consts[62]))
	bb = ml
	goto ec
ed:
	eR = 0
	m.StepsLeft = b - 1
	Fn3993(m, bb, 16845613, eR)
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
	mq = *(*int32)(unsafe.Add(a, _consts[80]))
	m.StepsLeft = b - 1
	mr = Fn9840(m, ai)
	a = m.M
	b = m.StepsLeft
	cA = mr
	cB = mq
	goto ei
ej:
	m.StepsLeft = b - 1
	mt = Fn7527(m, cB, ai, cA, a9)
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
	mH = Fn6077(m, bd)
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
	mM = *(*int32)(unsafe.Add(a, _consts[77]))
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
	m4 = Fn6086(m, bh, cD, cE, e0)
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
	nk = Fn6077(m, E)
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
	no = int32(*(*uint8)(unsafe.Add(a, uint32(nn*e6)+uint32(_consts[81]))))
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
	cG = *(*int32)(unsafe.Add(a, _consts[82]))
	if cG != 0 {
		F = cG
		goto b
	}
	cH = cG
	goto c1
c2:
	m.StepsLeft = b - 1
	nr = Fn7939(m, 16782945, 6)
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
	*(*int32)(unsafe.Add(a, _consts[82])) = bi
	F = bi
	goto b
c6:
	cI = *(*int32)(unsafe.Add(a, _consts[83]))
	if cI != 0 {
		F = cI
		goto b
	}
	cJ = cI
	goto c7
c8:
	m.StepsLeft = b - 1
	nw = Fn7939(m, 16791134, 8)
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
	*(*int32)(unsafe.Add(a, _consts[83])) = bj
	F = bj
	goto b
dc:
	cK = *(*int32)(unsafe.Add(a, _consts[84]))
	if cK != 0 {
		F = cK
		goto b
	}
	cL = cK
	goto dd
de:
	m.StepsLeft = b - 1
	nB = Fn7939(m, 16903278, 4)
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
	*(*int32)(unsafe.Add(a, _consts[84])) = bk
	F = bk
	goto b
di:
	cM = *(*int32)(unsafe.Add(a, _consts[85]))
	if cM != 0 {
		F = cM
		goto b
	}
	cN = cM
	goto dj
dk:
	m.StepsLeft = b - 1
	nG = Fn7939(m, 16855214, 5)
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
	*(*int32)(unsafe.Add(a, _consts[85])) = bl
	F = bl
	goto b
do:
	cO = *(*int32)(unsafe.Add(a, _consts[86]))
	if cO != 0 {
		F = cO
		goto b
	}
	cP = cO
	goto dp
dq:
	fb = 22
	m.StepsLeft = b - 1
	nL = Fn7939(m, 16777997, fb)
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
	*(*int32)(unsafe.Add(a, _consts[86])) = cQ
	goto dt
du:
	m.StepsLeft = b - 1
	nP = Fn7945(m, F)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = nP
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = x
	nQ = *(*int32)(unsafe.Add(a, _consts[87]))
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
	n8 = Fn6086(m, bo, cS, cT, fd)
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
	oo = Fn6077(m, R)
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
	or = Fn3077(m, t, R)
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
	ox = Fn6077(m, t)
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
	oR = *(*int32)(unsafe.Add(a, _consts[76]))
	cY = oR
	goto eN
eO:
	m.StepsLeft = b - 1
	oT = Fn3063(m, cY, br)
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
	Fn9753(m, 16983047, 16908959, 2071, 16877670)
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
	pt = *(*int32)(unsafe.Add(a, uint32(c2<<2)+uint32(_consts[79])))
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
	pW = Fn9840(m, ap)
	a = m.M
	b = m.StepsLeft
	pX = *(*int32)(unsafe.Add(a, _consts[6]))
	c5 = pW
	c6 = pX
	goto fR
fS:
	fJ = 0
	m.StepsLeft = b - 1
	pZ = Fn7938(m, ap, c5, c6, fJ)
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
	qd = Fn7945(m, c8)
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
	qz = *(*int32)(unsafe.Add(a, _consts[62]))
	bz = qz
	goto f3
f4:
	fO = 0
	m.StepsLeft = b - 1
	Fn3993(m, bz, 16845613, fO)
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
	qE = *(*int32)(unsafe.Add(a, _consts[80]))
	m.StepsLeft = b - 1
	qF = Fn9840(m, aq)
	a = m.M
	b = m.StepsLeft
	dd = qF
	de = qE
	goto f9
ga:
	m.StepsLeft = b - 1
	qH = Fn7527(m, de, aq, dd, bx)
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
	qV = Fn6077(m, bB)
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
	q0 = *(*int32)(unsafe.Add(a, _consts[77]))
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
	ri = Fn6086(m, bF, dg, dh, fX)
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
	ry = Fn6077(m, S)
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
	rC = int32(*(*uint8)(unsafe.Add(a, uint32(rB*f3)+uint32(_consts[81]))))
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
	f5 = *(*int32)(unsafe.Add(a, _consts[88]))
	if f5 != 0 {
		bJ = f5
		T = G
		goto q
	}
	f6 = 18734488
	f7 = 16872531
	goto w
gn:
	f4 = *(*int32)(unsafe.Add(a, _consts[89]))
	if f4 != 0 {
		bJ = f4
		T = G
		goto q
	}
	f6 = 18734484
	f7 = 16794028
	goto w
fh:
	m.StepsLeft = b - 1
	rF = Fn7939(m, bH, 7)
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
	rJ = Fn7945(m, bJ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = rJ
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = B
	rK = *(*int32)(unsafe.Add(a, _consts[90]))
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
	r2 = Fn6086(m, bM, dl, dm, f9)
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
	si = Fn6077(m, U)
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
	sl = Fn3077(m, u, U)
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
	sr = Fn6077(m, u)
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
	sL = Fn6086(m, bN, dt, du, gm)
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
	s1 = Fn6077(m, aA)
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
	s5 = *(*int32)(unsafe.Add(a, _consts[91]))
	bP = s5
	bQ = c + 16
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn3993(m, bP, 16784428, bQ)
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
	ta = *(*int32)(unsafe.Add(a, _consts[91]))
	dD = ta
	goto a2
a3:
	m.StepsLeft = b - 1
	Fn3993(m, dD, 16784428, c)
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
func Fn9644(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	B = aa
	Y = e3
	Z = e3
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
	B = ft
	Y = iF
	Z = iG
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
	cJ = 18112312
	goto k
m:
	cN = O * 20
	fE = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[92])))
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
	fG = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[93])))
	cP = 0
	Q = aA + 18112320
	R = fG
	S = aZ << 2
	T = aA + 18112332
	U = aA + 18112328
	V = aA + 18112324
	W = aA + 18112316
	X = aA + 18112312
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
		w = B
		y = Y
		z = Z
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
		w = B
		y = Y
		z = Z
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
		w = B
		y = Y
		z = Z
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
		w = B
		y = Y
		z = Z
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
		w = B
		y = Y
		z = Z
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
		w = B
		y = Y
		z = Z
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
		w = B
		y = Y
		z = Z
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
		w = B
		y = Y
		z = Z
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
		w = B
		y = Y
		z = Z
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
		w = B
		y = Y
		z = Z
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
		w = B
		y = Y
		z = Z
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
		w = B
		y = Y
		z = Z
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
		w = B
		y = Y
		z = Z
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
		w = B
		y = Y
		z = Z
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
		w = B
		y = Y
		z = Z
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
		w = B
		y = Y
		z = Z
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
	dq = 18141740
	dr = 0
	goto aN
aP:
	aC = ac * 24
	gY = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[94])))
	b9 = gY & 7
	dF = 1
	if uint32(dF) < uint32(b9) {
		goto cw
	}
	dG = dF
cx:
	dH = ac & 536870911
	e6 = int64(1) << (uint(base.I64_extend_i32_u(dH)) % 64)
	ap = aC + 18141752
	dI = b9
	dJ = 0
	ad = aC + 18141748
	ae = aC + 18141728
	af = base.B2i32(dH == 6)
	ab = dG << 2
	ag = aC + 18141760
	ah = aC + 18141764
	ai = aC + 18141756
	aj = aC + 18141744
	ak = aC + 18141740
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
		w = B
		y = L
		z = J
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
		w = B
		y = L
		z = J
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
		w = B
		y = L
		z = J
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
		w = B
		y = L
		z = J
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
		w = B
		y = L
		z = J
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
		w = B
		y = L
		z = J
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
		w = B
		y = L
		z = J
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
		w = B
		y = L
		z = J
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
	hJ = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, 304, 18143120, 2, d)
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
		w = B
		y = L
		z = J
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
	ee = 18143168
	goto bH
bJ:
	aD = al * 28
	hN = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[95])))
	et = hN & 7
	eu = 1
	if uint32(eu) < uint32(et) {
		goto cO
	}
	ev = eu
cP:
	ew = 5
	ex = al & 13
	aB = aD + 18143184
	ey = ex
	ez = 0
	ar = aD + 18143152
	as = aD + 18143172
	at = ex - ew
	au = al&1073741823 - ew
	av = aD + 18143192
	aw = aD + 18143188
	ax = aD + 18143180
	ay = aD + 18143168
	an = ev << 2
	az = aD + 18143176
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
		w = az
		y = L
		z = J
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
		w = az
		y = L
		z = J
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
		w = az
		y = L
		z = J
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
		w = az
		y = L
		z = J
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
		w = az
		y = L
		z = J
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
		w = az
		y = L
		z = J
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
		w = az
		y = L
		z = J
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
		w = az
		y = L
		z = J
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
