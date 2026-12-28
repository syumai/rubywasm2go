package p66

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p56"
	"unsafe"
)

func Fn531(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	lT = Fn535(m, V, L, d, 4)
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
	mr = Fn3990(m, cp, 18082768)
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
	mx = Fn7943(m, hB, cq, a6+12)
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
	nb = Fn3990(m, N, 18082768)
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
	ng = Fn7946(m, af, a8)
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
	nj = Fn7938(m, 0)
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
	no = Fn7944(m, cu, a8, ae)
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
	Fn4071(m, bc)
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
	nY = Fn5895(m, cC, cE)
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
	Fn3962(m, cG, 16975469, cH)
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
	Fn3962(m, cI, 16975522, aE)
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
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 16977388
	oo = *(*int32)(unsafe.Add(a, _consts[3]))
	cJ = oo
	cK = c + 16
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn3962(m, cJ, 16819443, cK)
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
	oR = Fn3990(m, cN, 18082768)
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
	oX = Fn7943(m, h5, cO, bg+12)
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
	pB = Fn3990(m, O, 18082768)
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
	pG = Fn7946(m, aj, bi)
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
	pJ = Fn7938(m, 0)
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
	pO = Fn7944(m, cS, bi, ai)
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
	Fn4071(m, bm)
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
	qo = Fn5895(m, c1, c3)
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
	Fn3962(m, c5, 16975469, c6)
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
	Fn3962(m, c7, 16975522, aJ)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 16836092
	qO = *(*int32)(unsafe.Add(a, _consts[3]))
	c8 = qO
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn3962(m, c8, 16819443, c)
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
	rb = Fn525(m, f, ja)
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
	rg = Fn525(m, f, dm)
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
	rI = Fn525(m, n, dt)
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
	sp = Fn525(m, o, dA)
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
	Fn3982(m, 16953356, 0)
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
	ts = Fn3990(m, dF, 18082768)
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
	ty = Fn7943(m, ka, dG, bN+12)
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
	uc = Fn3990(m, Q, 18082768)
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
	uh = Fn7946(m, an, bQ)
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
	uk = Fn7938(m, 0)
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
	up = Fn7944(m, dJ, bQ, am)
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
	Fn4071(m, bU)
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
	uX = Fn5895(m, dS, kq)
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
	vz = Fn3990(m, dU, 18082768)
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
	vF = Fn7943(m, kC, dV, bY+12)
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
	wj = Fn3990(m, R, 18082768)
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
	wo = Fn7946(m, ap, b1)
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
	wr = Fn7938(m, 0)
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
	ww = Fn7944(m, dY, b1, ao)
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
	Fn4071(m, b5)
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
	w6 = Fn5895(m, d6, d8)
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
	Fn3962(m, ea, 16975469, eb)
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
	Fn3962(m, ec, 16975522, aY)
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
	xX = Fn3990(m, S, 18082768)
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
	x2 = Fn7946(m, as, ca)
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
	x5 = Fn7938(m, 0)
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
	ya = Fn7944(m, ef, ca, ar)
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
	Fn4071(m, ce)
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
	yR = Fn3990(m, T, 18082768)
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
	yW = Fn7946(m, au, ch)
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
	yZ = Fn7938(m, 0)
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
	y4 = Fn7944(m, ep, ch, at)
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
	Fn4071(m, cl)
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
	ha = 372
	hb = g7
	hc = 373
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
	zH = Fn4118(m, hf, ha, hb, hc, hd)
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
func Fn554(m *base.Module) {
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
	B = 16795575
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
	eL = Fn9825(m, B)
	a = m.M
	b = m.StepsLeft
	eM = *(*int32)(unsafe.Add(a, _consts[6]))
	bq = eL
	br = eM
	goto ao
ap:
	cH = 0
	m.StepsLeft = b - 1
	eO = Fn7907(m, B, bq, br, cH)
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
	C = 16870556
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
	fj = Fn9825(m, C)
	a = m.M
	b = m.StepsLeft
	fk = *(*int32)(unsafe.Add(a, _consts[6]))
	bv = fj
	bw = fk
	goto ay
az:
	cO = 0
	m.StepsLeft = b - 1
	fm = Fn7907(m, C, bv, bw, cO)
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
	D = 16856520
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
	fR = Fn9825(m, D)
	a = m.M
	b = m.StepsLeft
	fS = *(*int32)(unsafe.Add(a, _consts[6]))
	bA = fR
	bB = fS
	goto aI
aJ:
	cW = 0
	m.StepsLeft = b - 1
	fU = Fn7907(m, D, bA, bB, cW)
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
	E = 16787302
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
	gq = Fn9825(m, E)
	a = m.M
	b = m.StepsLeft
	gr = *(*int32)(unsafe.Add(a, _consts[6]))
	bF = gq
	bG = gr
	goto aS
aT:
	c3 = 0
	m.StepsLeft = b - 1
	gt = Fn7907(m, E, bF, bG, c3)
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
	F = 16787299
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
	gY = Fn9825(m, F)
	a = m.M
	b = m.StepsLeft
	gZ = *(*int32)(unsafe.Add(a, _consts[6]))
	bK = gY
	bL = gZ
	goto a2
a3:
	da = 0
	m.StepsLeft = b - 1
	g1 = Fn7907(m, F, bK, bL, da)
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
	G = 16855652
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
	hw = Fn9825(m, G)
	a = m.M
	b = m.StepsLeft
	hx = *(*int32)(unsafe.Add(a, _consts[6]))
	bP = hw
	bQ = hx
	goto bc
bd:
	dh = 0
	m.StepsLeft = b - 1
	hz = Fn7907(m, G, bP, bQ, dh)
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
	hO = Fn7908(m, 16909134, 8)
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
	ia = Fn7908(m, 16787309, 6)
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
	id = Fn3396(m, H, s)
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
	n = 16885157
	aQ = 375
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
	iE = Fn7909(m, n)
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
	Fn8651(m, q, u, aQ, aR, 2)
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
	iJ = Fn3402(m, q, 0, 10)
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
	iM = Fn7909(m, n)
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
	Fn8651(m, aS, bY, aQ, aR, ds)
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
	i3 = Fn7908(m, 16889415, 8)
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
	i6 = Fn3396(m, P, Q)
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
	ja = Fn7908(m, 16870556, 6)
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
	Fn3437(m, v, R, 376, dt)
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
	jh = Fn7908(m, 16941169, 2)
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
	Fn3437(m, S, w, 376, du)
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
	aV = 16856520
	b0 = 377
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
	jF = Fn7909(m, aV)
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
	Fn8651(m, bZ, b3, b0, b1, 2)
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
	jW = Fn7908(m, 16795575, 5)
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
	Fn3437(m, T, U, 378, 0)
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
	j3 = Fn7908(m, 16855652, 13)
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
	Fn3437(m, V, W, 379, 0)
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
	ka = Fn7908(m, 16855742, 12)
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
	Fn3437(m, X, Y, 380, 0)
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
	kh = Fn7908(m, 16941134, 2)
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
	Fn3437(m, Z, aa, 381, dA)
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
	ko = Fn7908(m, 16797330, 7)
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
	Fn3437(m, ab, ac, 382, 0)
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
	kv = Fn7908(m, 16783752, 3)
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
	Fn3437(m, ad, ae, 383, 0)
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
	kC = Fn7908(m, 16787302, 6)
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
	Fn3437(m, af, ag, 384, -1)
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
	kJ = Fn7908(m, 16982690, 7)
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
	Fn3437(m, ah, ai, 385, 0)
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
	kQ = Fn7908(m, 16787299, 9)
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
	Fn3437(m, aj, ak, 386, -1)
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
	kX = Fn7908(m, 16982687, 10)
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
	Fn3437(m, al, am, 387, 0)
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
	k4 = Fn7908(m, 16810978, 4)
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
	Fn3437(m, an, ao, 388, 0)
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
	lb = Fn7908(m, 16855851, 6)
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
	Fn3437(m, ap, aq, 389, 0)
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
	li = Fn7908(m, 16864160, 4)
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
	Fn3437(m, ar, as, 389, 0)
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
	lp = Fn7908(m, 16803799, 5)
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
	lK = Fn3392(m, b5, b6, aX)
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
	Fn8774(m, aY)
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
	l1 = Fn7908(m, 16864709, 10)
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
	Fn3437(m, x, aZ, 390, 0)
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
	Fn3399(m, b9, ca, dI)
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
	av = 16787302
	cb = 391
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
	mT = Fn3402(m, a3, dL, 10)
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
	mW = Fn7909(m, av)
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
	Fn8651(m, a5, cd, cb, cc, dN)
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
	aw = 16787299
	ch = 392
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
	nu = Fn3402(m, a9, dP, 10)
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
	nx = Fn7909(m, aw)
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
	Fn8651(m, bb, cj, ch, ci, dR)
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
	nO = Fn7908(m, 16873327, 4)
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
	n9 = Fn3392(m, co, cp, bd)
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
	Fn8774(m, be)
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
	bf = 393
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
	Fn3368(m, j, 4698, bf)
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
	Fn3965(m, j, 2)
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
	Fn3962(m, cs, 16803640, 0)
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
	o5 = Fn7908(m, 16779573, 15)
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
	Fn3437(m, aA, aB, 394, d7)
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
	pc = Fn7908(m, 16795575, 5)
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
	Fn3437(m, aC, aD, 395, 0)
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
	pj = Fn7908(m, 16870556, 6)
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
	Fn3437(m, aE, aF, 396, d8)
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
	pq = Fn7908(m, 16941169, 2)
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
	Fn3437(m, aG, z, 396, d9)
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
	bk = 16856520
	cw = 397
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
	pO = Fn7909(m, bk)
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
	Fn8651(m, cv, cz, cw, cx, 2)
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
	p5 = Fn7908(m, 16855652, 13)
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
	Fn3437(m, aH, aI, 398, 0)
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
	qc = Fn7908(m, 16855742, 12)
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
	Fn3437(m, bm, cA, 399, 0)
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
func Fn674(m *base.Module, l0 int32) int32 {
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
	f4 = Fn7914(m, aO)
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
	b9 = Fn7908(m, 16928396, 6)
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
	ch = Fn7908(m, 16916480, 8)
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
	cl = Fn7914(m, l)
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
	cq = Fn7908(m, 16917320, 7)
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
	cu = Fn7914(m, o)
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
	cz = Fn7908(m, 16928873, 8)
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
	cD = Fn7914(m, q)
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
	cI = Fn7908(m, 16916496, 7)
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
	cM = Fn7914(m, s)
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
	cR = Fn7908(m, 16926342, 8)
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
	cV = Fn7914(m, u)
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
	c0 = Fn7908(m, 16921428, 8)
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
	c4 = Fn7914(m, w)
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
	c9 = Fn7908(m, 16913402, ba)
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
	dd = Fn7914(m, y)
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
	di = Fn7908(m, 16925930, 6)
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
	dm = Fn7914(m, A)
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
	dr = Fn7908(m, 16916356, 8)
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
	dv = Fn7914(m, C)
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
	dA = Fn7908(m, 16923946, 8)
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
	dE = Fn7914(m, E)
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
	dJ = Fn7908(m, 16928950, 6)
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
	dN = Fn7914(m, G)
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
	dS = Fn7908(m, 16936236, 6)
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
	dW = Fn7914(m, I)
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
	d1 = Fn7908(m, 16925962, 7)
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
	d5 = Fn7914(m, K)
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
	ea = Fn7908(m, 16913688, 9)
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
	ee = Fn7914(m, N)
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
	ej = Fn7908(m, 16925202, 10)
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
	en = Fn7914(m, P)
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
	es = Fn7908(m, 16924494, 5)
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
	ew = Fn7914(m, R)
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
	eB = Fn7908(m, 16927631, 6)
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
	eF = Fn7914(m, T)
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
	eK = Fn7908(m, 16928000, 7)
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
	eO = Fn7914(m, V)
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
	eT = Fn7908(m, 16924130, 8)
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
	eX = Fn7914(m, X)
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
	e2 = Fn7908(m, 16923937, 8)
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
	e6 = Fn7914(m, Z)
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
	fb = Fn7908(m, 16927110, 7)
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
	ff = Fn7914(m, ab)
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
	fk = Fn7908(m, 16921745, 7)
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
	fo = Fn7914(m, ad)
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
	ft = Fn7908(m, 16929827, 6)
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
	fx = Fn7914(m, af)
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
	fC = Fn7908(m, 16917376, 8)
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
	fG = Fn7914(m, ah)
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
	fL = Fn7908(m, 16934859, 7)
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
	fP = Fn7914(m, aj)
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
	fU = Fn7908(m, 16929242, 8)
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
	fY = Fn7914(m, al)
	a = m.M
	b = m.StepsLeft
	c = fY
	goto a
cW:
	*(*int32)(unsafe.Add(a, uint32(h))) = am
	goto cX
cY:
	m.StepsLeft = b - 1
	Fn3982(m, 16967581, h)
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
func Fn1614(m *base.Module, l0 int32) int32 {
	return 64
}
func Fn1861(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 16945594
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 79308
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 16837834
	bT = c - -64
	bU = 11
	goto A
B:
	m.StepsLeft = b - 1
	Fn1651(m, 11, 16912267, bT)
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
	Fn1808(m, f)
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
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16945594
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 79323
	*(*int32)(unsafe.Add(a, uint32(c))) = 16837834
	bY = 11
	goto L
M:
	m.StepsLeft = b - 1
	Fn1651(m, 11, 16912267, c)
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
	g1 = Fn1746(m, Z)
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
	g8 = Fn1747(m, Z)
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
	hc = Fn1748(m, Z)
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
	hG = Fn1665(m, ck, dd)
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
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 16945594
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 79396
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 16837834
	cq = c + 32
	cr = 11
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn1651(m, 11, 16912267, cq)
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
	hZ = Fn2005(m, d, E, 0, cu)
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
	h9 = Fn1979(m, ai, E, cx)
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
	iY = Fn1746(m, Y)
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
	i5 = Fn1747(m, Y)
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
	i9 = Fn1748(m, Y)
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
	Fn1712(m, bO)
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
	Fn1712(m, cV)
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
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 16945594
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 79468
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 16837834
	c0 = c + 48
	c1 = 11
	goto ck
cl:
	m.StepsLeft = b - 1
	Fn1651(m, 11, 16912267, c0)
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
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 16945594
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 79488
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 16837834
	d6 = c + 16
	d7 = 11
	goto cu
cv:
	m.StepsLeft = b - 1
	Fn1651(m, 11, 16912267, d6)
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
func Fn2344(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	cp = Fn2513(m, c, S)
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
	cx = Fn2513(m, c, W)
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
	cF = Fn2513(m, c, aa)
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
	cL = Fn2513(m, c, ac)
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
	cQ = Fn2513(m, c, ad)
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
	Fn2344(m, c, ag, bz)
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
	c9 = Fn2513(m, c, ak)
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
func Fn2513(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn1718(m, T, 16905207, f)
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
	Fn1718(m, T, 16897865, 0)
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
	ep = Fn2304(m, x, aP, cx, cx)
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
	Fn1657(m, x, d)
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
	eK = Fn1875(m, aR, d)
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
	eQ = Fn1875(m, aT, ap)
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
	cE = 17927117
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
	eY = Fn2497(m, aV, d, aU)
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
	Fn2376(m, e4, aY, as)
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
	Fn2376(m, e6, aY, as)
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
	Fn1657(m, x, c)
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
	Fn1657(m, av, c)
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
	fs = Fn2513(m, e, a2)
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
	fx = Fn2513(m, e, a3)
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
	Fn2344(m, e, A, c2)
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
	fM = Fn2513(m, e, a5)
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
	fT = Fn2513(m, e, a8)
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
	f1 = Fn2513(m, e, bb)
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
	ga = Fn2513(m, e, be)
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
func Fn2593(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	fA = Fn2224(m, g, 54, c, f)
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
	fY = Fn1677(m, e, 60)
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
	f2 = Fn2304(m, e, c, d4, d4)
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
	Fn1657(m, e, V)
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
	ge = Fn2304(m, e, c, d8, d8)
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
	gl = Fn2304(m, e, c, ed, ed)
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
	gr = Fn1677(m, bI, 52)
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
	Fn1718(m, g, 16968314, aU)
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
	Fn1657(m, bN, ad)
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
	g1 = Fn1677(m, bP, 72)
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
	Fn1657(m, bP, aX)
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
	hm = Fn1677(m, bQ, 52)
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
	Fn1718(m, g, 16968314, aY)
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
	Fn1657(m, bW, af)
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
	hV = Fn1677(m, bX, 72)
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
	Fn1657(m, bX, a1)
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
	iH = Fn1678(m, S, B, ds)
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
	Fn1857(m, S, B)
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
	Fn1657(m, S, a5)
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
	i7 = Fn2304(m, e, f, eL, eL)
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
	je = Fn1677(m, b3, 59)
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
	Fn1718(m, g, 16968314, b5)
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
	jr = Fn1677(m, b7, 52)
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
	Fn1718(m, g, 16968314, ca)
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
	Fn2264(m, g, w)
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
	Fn1657(m, cd, ah)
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
	Fn1857(m, e, z)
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
	jR = Fn1677(m, cf, 52)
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
	Fn1718(m, g, 16968314, A)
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
	Fn1657(m, cl, aE)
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
	j7 = Fn2224(m, g, 54, c, x)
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
	ka = Fn2261(m, g, dr, G)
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
func Fn2663(m *base.Module, l0 int32) int32 {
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
	cj = Fn1845(m, cg, dc, fZ)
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
	f4 = Fn2317(m, y, Z)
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
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = 1203
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = 1204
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
	Fn1718(m, y, 16968314, bm)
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
	gj = Fn1837(m, bn, ab)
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
	Fn2327(m, e, aP, aQ)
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
	gE = Fn2435(m, f, aS, 0)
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
	Fn1657(m, f, bw)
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
	gW = Fn2237(m, e, aX, h, at, at, at, at, at, at)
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
	Fn2327(m, e, D, 0)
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
	Fn2113(m, f, D, ex)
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
	Fn2327(m, e, bP, 0)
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
	hH = Fn2295(m, bR, bS)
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
	hQ = Fn2294(m, bU, bV)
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
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 1204
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = a7
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cZ & -134254609
	e1 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = e1
	if cZ&524288 != 0 {
		goto cy
	}
	e2 = 1203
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
	Fn1718(m, a8, 16968314, c)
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
	h7 = Fn1837(m, bZ, J)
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
	ii = Fn2294(m, b3, b4)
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
	io = Fn2294(m, b5, bc)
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
	it = Fn2294(m, b7, bd)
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
	iy = Fn2295(m, b9, be)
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
	iF = Fn2295(m, cc, cd)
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
	Fn2112(m, f, i)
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
func Fn2733(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn2191(m, b, c, ct, cp, bT)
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
	Fn2191(m, b, cD, cC, ge, ge)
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
	mF = Fn2192(m, hJ, s, hI, id, bg, ie)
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
	Fn2191(m, b, aP, cf, im, im)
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
	mN = Fn2733(m, b, cg, f, z, I)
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
	Fn2191(m, b, t, io, io, c2)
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
	Fn2191(m, b, t, it, it, c3)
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
	nb = Fn2733(m, b, c5, f, z, I)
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
	nE = Fn2181(m, u, R, da+12, fa)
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
	nI = Fn2202(m, u, R, fc)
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
func Fn2917(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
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
	fr = ad
	ap = ad
	fs = ad
	aG = ad
	n = ad
	ig = ie
	ih = ie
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
	bB = fr
	f = fs
	fd = ig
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
	er = g0
	fj = im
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
	bV = O
	bW = Q
	bX = er
	cn = fj
	co = cl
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
		bn = k
		bo = ew
		bp = bV
		aQ = f
		bq = bW
		br = bX
		bw = cn
		bx = co
		goto g
	}
	c1 = a2
	c2 = cZ
	b1 = bS
	c3 = bY
	a3 = eu
	b2 = ev
	c4 = bU
	c5 = ew
	c6 = bV
	c7 = bW
	c8 = bX
	dz = cn
	dA = co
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
	o = c5
	b3 = c6
	aw = c7
	ah = c8
	bt = dz
	bu = dA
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
	b4 = dc
	aD = bt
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
		eA = de
		eB = ah
		fm = aD
		fn = bv
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = b5
	*(*uint32)(unsafe.Add(a, uint32(c)+160)) = uint32(aD)
	lj = *(*int32)(unsafe.Add(a, uint32(c)+156))
	hg = lj
a5:
	df = b5
	ey = de
	fk = aD
	fl = bv
	dg = hg
a6:
	lk = m.G1
	if lk == 0 {
		goto a7
	}
	ez = df
	eA = ey
	eB = dg
	fm = fk
	fn = fl
n:
	lm = m.G1
	if lm == 0 {
		goto a8
	}
a9:
	eC = au
	b6 = ez
	b7 = eA
	b8 = eB
	cp = fm
	cq = fn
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
		cd = b7
		ce = b8
		cr = cp
		cs = cq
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
	cd = b7
	ce = b8
	cr = cp
	cs = cq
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
	ay = k
	ba = o
	az = cd
	aA = f
	aB = aw
	aC = ce
	aE = cr
	aF = cs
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
	bn = ay
	bo = eW
	bp = az
	aQ = aA
	bq = cf
	br = aC
	bw = aE
	bx = aF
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
	e7 = bn
	e8 = bo
	e9 = bp
	fa = aQ
	fb = bq
	fc = br
	fo = bw
	fp = bx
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
	fr = iE
	ap = iF
	fs = iG
	aG = iH
	n = iI
	ig = mq
	ih = mr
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
	bB = ft
	f = ae + 44
	fd = ii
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
	iX = *(*int32)(unsafe.Add(a, _consts[54]))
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
	i0 = Fn1661(m)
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
		E = bB
		F = ap
		G = f
		H = aG
		I = n
		L = ao
		N = p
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
	i4 = Fn1662(m, ao)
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
		E = bB
		F = ap
		G = f
		H = aG
		I = n
		L = ao
		N = p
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
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 1280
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
	Fn2916(m, f, c)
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
		E = q
		F = ap
		G = f
		H = aG
		I = n
		L = P
		N = p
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
		e7 = k
		e8 = q
		e9 = ap
		fa = f
		fb = aG
		fc = n
		fo = P
		fp = p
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
		bV = ap
		bW = aG
		bX = n
		cn = P
		co = p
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
		ay = k
		ba = q
		az = ap
		aA = f
		aB = dN
		aC = n
		aE = P
		aF = p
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
		ay = k
		ba = q
		az = cA
		aA = f
		aB = dN
		aC = n
		aE = P
		aF = p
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
		c5 = q
		c6 = O
		c7 = Q
		c8 = n
		dz = du
		dA = dv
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
	jl = Fn2927(m, O, g, d)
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
		E = q
		F = O
		G = f
		H = Q
		I = n
		L = P
		N = p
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
	jB = *(*int32)(unsafe.Add(a, _consts[54]))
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
	jw = Fn2073(m, l+jv, base.I64_extend_i32_u(aq))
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
	jE = Fn1661(m)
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
		E = q
		F = O
		G = f
		H = Q
		I = n
		L = P
		N = p
		J = 4
		goto a
	}
	cC = jE
	goto cU
cV:
	fY = jG
	goto cW
cc:
	jI = *(*int32)(unsafe.Add(a, _consts[55]))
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
	jK = *(*int32)(unsafe.Add(a, _consts[56]))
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
		E = q
		F = O
		G = f
		H = Q
		I = n
		L = P
		N = p
		J = 5
		goto a
	}
	aX = jM
	goto ch
ci:
	jP = *(*int32)(unsafe.Add(a, _consts[57]))
	if uint32(jP) <= 11 {
		goto cX
	}
cY:
	ff = *(*int64)(unsafe.Add(a, _consts[58]))
	if ff <= 0 {
		ds = ff
		dt = p
		goto j
	}
	aR = base.I64_extend_i32_s(aX)
	aS = int64(*(*uint32)(unsafe.Add(a, _consts[59])))
	if ff-aR <= aS {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, _consts[60])) = 0
	ds = aS
	dt = aR
j:
	jR = *(*int32)(unsafe.Add(a, _consts[61]))
	cF = jR
	aT = ds
	aU = dt
	goto cj
cX:
	*(*int32)(unsafe.Add(a, _consts[57])) = 12
	goto cY
cZ:
	*(*int32)(unsafe.Add(a, _consts[60])) = 1
	fg = *(*int64)(unsafe.Add(a, _consts[62]))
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
		E = q
		F = O
		G = f
		H = Q
		I = n
		L = aT
		N = aU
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
	jX = *(*int32)(unsafe.Add(a, _consts[47]))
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
		E = q
		F = O
		G = f
		H = Q
		I = n
		L = aT
		N = aU
		J = 7
		goto a
	}
	dV = jZ
	goto cp
cq:
	j2 = 18705640
	j3 = *(*int32)(unsafe.Add(a, _consts[59]))
	dW = j3 + dV
	*(*int32)(unsafe.Add(a, _consts[59])) = dW
	j4 = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(j4) < uint32(dW) {
		goto c0
	}
c1:
	j5 = 18705676
	j6 = *(*int32)(unsafe.Add(a, _consts[64]))
	aY = j6 + 1
	*(*int32)(unsafe.Add(a, _consts[64])) = aY
	f0 = *(*int32)(unsafe.Add(a, _consts[65]))
	f1 = base.B2i32(uint32(aY) <= uint32(f0))
	if uint32(aY) <= uint32(f0) {
		c1 = i
		c2 = h
		b1 = X
		c3 = Y
		a3 = af
		b2 = Z
		c4 = aY
		c5 = q
		c6 = f1
		c7 = Q
		c8 = n
		dz = aT
		dA = aU
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[65])) = aY
	c1 = i
	c2 = h
	b1 = X
	c3 = Y
	a3 = af
	b2 = Z
	c4 = aY
	c5 = q
	c6 = f1
	c7 = Q
	c8 = n
	dz = aT
	dA = aU
	goto h
c0:
	*(*int32)(unsafe.Add(a, _consts[63])) = dW
	goto c1
cs:
	j8 = *(*int32)(unsafe.Add(a, _consts[61]))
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
		E = q
		F = O
		G = f
		H = Q
		I = n
		L = du
		N = dv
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
	o = q
	b3 = O
	aw = Q
	ah = n
	bt = fh
	bu = fi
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
	ku = *(*int32)(unsafe.Add(a, _consts[54]))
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
	kx = Fn1661(m)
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
		E = q
		F = O
		G = f
		H = Q
		I = bK
		L = bs
		N = cl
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
	kC = Fn1662(m, cm)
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
		E = q
		F = O
		G = f
		H = Q
		I = bK
		L = cm
		N = cl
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
	er = bK
	fj = dy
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
	kO = Fn2073(m, ar+kN, base.I64_extend_i32_u(as))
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
	o = q
	b3 = O
	aw = Q
	ah = er
	bt = fj
	bu = cl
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
		bn = k
		bo = q
		bp = bV
		aQ = f
		bq = bW
		br = bX
		bw = cn
		bx = co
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
	Fn2936(m, e, a2, b0)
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
		E = b0
		F = bV
		G = f
		H = bW
		I = bX
		L = cn
		N = co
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
		cd = b3
		ce = ah
		cr = bt
		cs = bu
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
		b7 = b3
		b8 = ah
		cp = bt
		cq = bu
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
	k8 = *(*int32)(unsafe.Add(a, _consts[54]))
	k9 = *(*int32)(unsafe.Add(a, uint32(c)+152))
	a4 = k9
	b4 = k8
	aD = dB
	bv = in
	goto aX
dD:
	k7 = *(*int32)(unsafe.Add(a, uint32(c)+152))
	df = k7
	ey = dc
	fk = bt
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
		eA = dd
		eB = ah
		fm = aD
		fn = bv
		goto n
	}
	de = dd
	goto a1
dH:
	m.StepsLeft = b - 1
	lc = Fn1661(m)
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
		E = o
		F = b4
		G = f
		H = aw
		I = ah
		L = aD
		N = bv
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
	lg = Fn1665(m, a4, aD)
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
		E = o
		F = de
		G = f
		H = aw
		I = ah
		L = aD
		N = bv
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
	b7 = ey
	b8 = dg
	cp = fk
	cq = fl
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
	Fn2904(m, e, o)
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
		E = o
		F = b7
		G = f
		H = aw
		I = b8
		L = cp
		N = cq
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
	lF = Fn2895(m, dn, dm+8)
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
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = 1283
	hO = eP
	hP = eO
	goto bk
d6:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = 1281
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
	ay = k
	ba = o
	az = cd
	aA = f
	aB = aw
	aC = ce
	aE = cr
	aF = cs
	goto c
d7:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = 1282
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
	ay = k
	ba = o
	az = cd
	aA = f
	aB = aw
	aC = ce
	aE = cr
	aF = cs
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
		bn = ay
		bo = ba
		bp = az
		aQ = aA
		bq = aB
		br = aC
		bw = aE
		bx = aF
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
	Fn2936(m, ab, aN, aM)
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
		E = bc
		F = az
		G = aA
		H = cf
		I = aC
		L = aE
		N = aF
		J = 15
		goto a
	}
	goto d9
bz:
	m.StepsLeft = b - 1
	Fn2910(m, ab, ac, am, al, aN, aM)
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
		E = bc
		F = az
		G = aA
		H = cf
		I = aC
		L = aE
		N = aF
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
		e7 = bn
		e8 = bo
		e9 = bp
		fa = aQ
		fb = bq
		fc = br
		fo = bw
		fp = bx
		goto r
	}
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn2925(m, aO, aP)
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
		E = bo
		F = bp
		G = aQ
		H = bq
		I = br
		L = bw
		N = bx
		J = 17
		goto a
	}
	goto bK
bL:
	m.StepsLeft = b
	return
bM:
	m.StepsLeft = b - 1
	Fn2870(m, dr)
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
		E = e8
		F = e9
		G = fa
		H = fb
		I = fc
		L = fo
		N = fp
		J = 18
		goto a
	}
	goto bN
bO:
	*(*int32)(unsafe.Add(a, uint32(dq))) = 0
	goto bP
}
func Fn3379(m *base.Module, l0 int32, l1 int32) int32 {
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
	in = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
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
	iG = *(*int32)(unsafe.Add(a, _consts[67]))
	a5 = iG
	a6 = ek
	goto dP
dQ:
	if a5 == 0 {
		goto dW
	}
	iI = *(*int32)(unsafe.Add(a, _consts[68]))
	if iI == 0 {
		cX = a5
		goto u
	}
	el = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = el
	a7 = el
	goto dR
dW:
	cX = 18715472
	goto u
dS:
	m.StepsLeft = c - 1
	iK = Fn8833(m, a7)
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
	jf = *(*int32)(unsafe.Add(a, _consts[67]))
	a9 = jf
	ba = ev
	goto d2
d3:
	if a9 == 0 {
		goto d9
	}
	jh = *(*int32)(unsafe.Add(a, _consts[68]))
	if jh == 0 {
		c0 = a9
		goto w
	}
	ew = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = ew
	bb = ew
	goto d4
d9:
	c0 = 18715472
	goto w
d5:
	m.StepsLeft = c - 1
	jj = Fn8833(m, bb)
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
	jO = *(*int32)(unsafe.Add(a, _consts[67]))
	bc = jO
	bd = eG
	goto ef
eg:
	if bc == 0 {
		goto em
	}
	jQ = *(*int32)(unsafe.Add(a, _consts[68]))
	if jQ == 0 {
		c5 = bc
		goto y
	}
	eH = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = eH
	be = eH
	goto eh
em:
	c5 = 18715472
	goto y
ei:
	m.StepsLeft = c - 1
	jS = Fn8833(m, be)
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
	j9 = Fn3374(m, 2, eN, bf, eN)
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
	kg = Fn3379(m, b, 10)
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
	Fn4436(m, d, bh)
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
	kF = Fn4561(m, 16)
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
	kK = Fn4444(m, di, bk)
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
	li = *(*int32)(unsafe.Add(a, _consts[67]))
	bl = li
	bm = fd
	goto eJ
eK:
	if bl == 0 {
		goto eQ
	}
	lk = *(*int32)(unsafe.Add(a, _consts[68]))
	if lk == 0 {
		dn = bl
		goto D
	}
	fe = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = fe
	bn = fe
	goto eL
eQ:
	dn = 18715472
	goto D
eM:
	m.StepsLeft = c - 1
	lm = Fn8833(m, bn)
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
	lH = Fn7433(m, aE, bq, aF)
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
	l8 = *(*int32)(unsafe.Add(a, _consts[67]))
	bx = l8
	by = fx
	goto eZ
e0:
	if bx == 0 {
		goto e6
	}
	ma = *(*int32)(unsafe.Add(a, _consts[68]))
	if ma == 0 {
		ds = bx
		goto G
	}
	fy = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = fy
	bz = fy
	goto e1
e6:
	ds = 18715472
	goto G
e2:
	m.StepsLeft = c - 1
	mc = Fn8833(m, bz)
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
	mw = Fn7433(m, aH, bC, aI)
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
	mE = Fn3372(m, d, bI, 0)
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
	Fn8546(m, d, b)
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
	m2 = *(*int32)(unsafe.Add(a, _consts[67]))
	bJ = m2
	bK = fP
	goto ff
fg:
	if bJ == 0 {
		goto fm
	}
	m4 = *(*int32)(unsafe.Add(a, _consts[68]))
	if m4 == 0 {
		dx = bJ
		goto J
	}
	fQ = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = fQ
	bL = fQ
	goto fh
fm:
	dx = 18715472
	goto J
fi:
	m.StepsLeft = c - 1
	m6 = Fn8833(m, bL)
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
	nr = Fn7433(m, aJ, bO, aK)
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
	nz = *(*int32)(unsafe.Add(a, _consts[69]))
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
	f8 = *(*int32)(unsafe.Add(a, _consts[70]))
	f9 = *(*int32)(unsafe.Add(a, _consts[69]))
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
	gh = *(*int32)(unsafe.Add(a, _consts[69]))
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
	Fn9054(m, dA, b0, bX)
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
	ow = *(*int32)(unsafe.Add(a, _consts[67]))
	b3 = ow
	b4 = gu
	goto fG
fH:
	if b3 == 0 {
		goto fN
	}
	oy = *(*int32)(unsafe.Add(a, _consts[68]))
	if oy == 0 {
		dF = b3
		goto Q
	}
	gv = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b4)+12)) = gv
	b5 = gv
	goto fI
fN:
	dF = 18715472
	goto Q
fJ:
	m.StepsLeft = c - 1
	oA = Fn8833(m, b5)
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
	oV = Fn7433(m, aO, b8, aP)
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
	pk = Fn4561(m, 16)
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
	pp = Fn4444(m, dN, ce)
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
	pX = *(*int32)(unsafe.Add(a, _consts[67]))
	cg = pX
	ch = g3
	goto f7
f8:
	if cg == 0 {
		goto ge
	}
	pZ = *(*int32)(unsafe.Add(a, _consts[68]))
	if pZ == 0 {
		dR = cg
		goto W
	}
	g4 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ch)+12)) = g4
	ci = g4
	goto f9
ge:
	dR = 18715472
	goto W
ga:
	m.StepsLeft = c - 1
	p1 = Fn8833(m, ci)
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
	ql = Fn7433(m, aS, ck, aT)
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
	Fn7947(m, cq, 1797, cr)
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
	qv = *(*int32)(unsafe.Add(a, _consts[69]))
	if qv == 0 {
		goto gf
	}
gg:
	hf = d + 36
	*(*int32)(unsafe.Add(a, uint32(hf))) = ae
	hg = hf
	goto cI
gf:
	cs = *(*int32)(unsafe.Add(a, _consts[70]))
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
	Fn4436(m, d, e)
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
	q0 = *(*int32)(unsafe.Add(a, _consts[67]))
	cu = q0
	cv = ho
	goto gs
gt:
	if cu == 0 {
		goto gz
	}
	q2 = *(*int32)(unsafe.Add(a, _consts[68]))
	if q2 == 0 {
		dZ = cu
		goto Z
	}
	hp = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(cv)+12)) = hp
	cw = hp
	goto gu
gz:
	dZ = 18715472
	goto Z
gv:
	m.StepsLeft = c - 1
	q4 = Fn8833(m, cw)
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
	rp = Fn7433(m, aZ, cz, a0)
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
	Fn7947(m, cF, 1796, aw)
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
	rS = *(*int32)(unsafe.Add(a, _consts[67]))
	cG = rS
	cH = hH
	goto gI
gJ:
	if cG == 0 {
		goto gP
	}
	rU = *(*int32)(unsafe.Add(a, _consts[68]))
	if rU == 0 {
		d4 = cG
		goto ac
	}
	hI = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(cH)+12)) = hI
	cI = hI
	goto gK
gP:
	d4 = 18715472
	goto ac
gL:
	m.StepsLeft = c - 1
	rW = Fn8833(m, cI)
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
	sg = Fn7433(m, a1, cK, a2)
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
	Fn3382(m, d, b)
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
	Fn4436(m, d8, d)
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
func Fn3380(m *base.Module, l0 int32, l1 int32) {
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
	jb = *(*int32)(unsafe.Add(a, _consts[67]))
	aV = jb
	aW = eq
	goto dY
dZ:
	if aV == 0 {
		goto d5
	}
	jd = *(*int32)(unsafe.Add(a, _consts[68]))
	if jd == 0 {
		cW = aV
		goto z
	}
	er = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = er
	aX = er
	goto d0
d5:
	cW = 18715472
	goto z
d1:
	m.StepsLeft = b - 1
	jf = Fn8833(m, aX)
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
	jA = Fn7433(m, az, a0, aA)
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
	j1 = *(*int32)(unsafe.Add(a, _consts[67]))
	a7 = j1
	a8 = eK
	goto ee
ef:
	if a7 == 0 {
		goto el
	}
	j3 = *(*int32)(unsafe.Add(a, _consts[68]))
	if j3 == 0 {
		c0 = a7
		goto C
	}
	eL = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = eL
	a9 = eL
	goto eg
el:
	c0 = 18715472
	goto C
eh:
	m.StepsLeft = b - 1
	j5 = Fn8833(m, a9)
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
	kq = Fn7433(m, aB, bc, aC)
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
	Fn7948(m, bj, 2767, eZ)
	a = m.M
	b = m.StepsLeft
	kN = m.G1
	if kN == 1 {
		goto et
	}
	goto er
es:
	m.StepsLeft = b - 1
	Fn7940(m, bj)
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
	lk = *(*int32)(unsafe.Add(a, _consts[67]))
	bl = lk
	bm = e5
	goto ez
eA:
	if bl == 0 {
		goto eG
	}
	lm = *(*int32)(unsafe.Add(a, _consts[68]))
	if lm == 0 {
		c2 = bl
		goto G
	}
	e6 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = e6
	bn = e6
	goto eB
eG:
	c2 = 18715472
	goto G
eC:
	m.StepsLeft = b - 1
	lo = Fn8833(m, bn)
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
	lE = Fn3361(m, d, z)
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
	l3 = *(*int32)(unsafe.Add(a, _consts[67]))
	bq = l3
	br = fl
	goto eP
eQ:
	if bq == 0 {
		goto eW
	}
	l5 = *(*int32)(unsafe.Add(a, _consts[68]))
	if l5 == 0 {
		da = bq
		goto I
	}
	fm = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = fm
	bs = fm
	goto eR
eW:
	da = 18715472
	goto I
eS:
	m.StepsLeft = b - 1
	l7 = Fn8833(m, bs)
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
	ms = Fn7433(m, aE, bv, aF)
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
	mT = *(*int32)(unsafe.Add(a, _consts[67]))
	bC = mT
	bD = fE
	goto e5
e6:
	if bC == 0 {
		goto fc
	}
	mV = *(*int32)(unsafe.Add(a, _consts[68]))
	if mV == 0 {
		de = bC
		goto L
	}
	fF = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = fF
	bE = fF
	goto e7
fc:
	de = 18715472
	goto L
e8:
	m.StepsLeft = b - 1
	mX = Fn8833(m, bE)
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
	ni = Fn7433(m, aG, bH, aH)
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
	nJ = Fn4442(m, fV, 16, 18077568)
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
	nP = Fn6600(m, N)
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
	nU = Fn4444(m, ga, bS)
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
	du = 1798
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
	Fn7947(m, dx, du, dv)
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
	o1 = *(*int32)(unsafe.Add(a, _consts[67]))
	bX = o1
	bY = gp
	goto fQ
fR:
	if bX == 0 {
		goto fX
	}
	o3 = *(*int32)(unsafe.Add(a, _consts[68]))
	if o3 == 0 {
		dz = bX
		goto R
	}
	gq = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bY)+12)) = gq
	bZ = gq
	goto fS
fX:
	dz = 18715472
	goto R
fT:
	m.StepsLeft = b - 1
	o5 = Fn8833(m, bZ)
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
	pl = Fn3361(m, d, C)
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
	Fn4436(m, d, n)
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
	pL = *(*int32)(unsafe.Add(a, _consts[67]))
	b2 = pL
	b3 = gC
	goto f6
f7:
	if b2 == 0 {
		goto gd
	}
	pN = *(*int32)(unsafe.Add(a, _consts[68]))
	if pN == 0 {
		dI = b2
		goto T
	}
	gD = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b3)+12)) = gD
	b4 = gD
	goto f8
gd:
	dI = 18715472
	goto T
f9:
	m.StepsLeft = b - 1
	pP = Fn8833(m, b4)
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
	qa = Fn7433(m, aJ, b7, aK)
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
	Fn4510(m, qg)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4510(m, gQ)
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
	qA = *(*int32)(unsafe.Add(a, _consts[67]))
	ce = qA
	cf = gV
	goto gj
gk:
	if ce == 0 {
		goto gr
	}
	qC = *(*int32)(unsafe.Add(a, _consts[68]))
	if qC == 0 {
		dK = ce
		goto W
	}
	gW = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(cf)+12)) = gW
	cg = gW
	goto gl
gr:
	dK = 18715472
	goto W
gm:
	m.StepsLeft = b - 1
	qE = Fn8833(m, cg)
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
	qU = Fn3361(m, d, E)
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
	Fn8546(m, d, c)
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
	rk = *(*int32)(unsafe.Add(a, _consts[67]))
	ci = rk
	cj = hb
	goto gA
gB:
	if ci == 0 {
		goto gH
	}
	rm = *(*int32)(unsafe.Add(a, _consts[68]))
	if rm == 0 {
		dT = ci
		goto Y
	}
	hc = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(cj)+12)) = hc
	ck = hc
	goto gC
gH:
	dT = 18715472
	goto Y
gD:
	m.StepsLeft = b - 1
	ro = Fn8833(m, ck)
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
	rJ = Fn7433(m, aM, cn, aN)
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
	sa = *(*int32)(unsafe.Add(a, _consts[67]))
	cu = sa
	cv = hu
	goto gQ
gR:
	if cu == 0 {
		goto gX
	}
	sc = *(*int32)(unsafe.Add(a, _consts[68]))
	if sc == 0 {
		dY = cu
		goto ab
	}
	hv = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(cv)+12)) = hv
	cw = hv
	goto gS
gX:
	dY = 18715472
	goto ab
gT:
	m.StepsLeft = b - 1
	se = Fn8833(m, cw)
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
	sx = Fn7433(m, aP, cy, aQ)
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
	sD = *(*int32)(unsafe.Add(a, _consts[69]))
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
	hL = *(*int32)(unsafe.Add(a, _consts[70]))
	hM = *(*int32)(unsafe.Add(a, _consts[69]))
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
	hU = *(*int32)(unsafe.Add(a, _consts[69]))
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
	Fn9054(m, d3, cK, cH)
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
	tA = Fn4561(m, 16)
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
	tF = Fn4444(m, eb, cN)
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
	Fn7947(m, Q, 1797, ax)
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
	tX = *(*int32)(unsafe.Add(a, _consts[69]))
	if tX == 0 {
		goto ho
	}
hp:
	t2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	aT = t2 & 64
	goto dE
ho:
	cO = *(*int32)(unsafe.Add(a, _consts[70]))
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
	ul = *(*int32)(unsafe.Add(a, _consts[67]))
	cP = ul
	cQ = in
	goto hD
hE:
	if cP == 0 {
		goto hK
	}
	un = *(*int32)(unsafe.Add(a, _consts[68]))
	if un == 0 {
		ef = cP
		goto al
	}
	io = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(cQ)+12)) = io
	cR = io
	goto hF
hK:
	ef = 18715472
	goto al
hG:
	m.StepsLeft = b - 1
	up = Fn8833(m, cR)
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
	uG = Fn3361(m, d, U)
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
	Fn4513(m, d)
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
func Fn4639(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, kf, kg, kh, ki, kj, e, kk, kl, km, kn, ko, kp, kq, kr, ks int32
	var kt, ku, kv, kw, kx, ky, kz, kA, kB, kC, kD, kE, kF, kG, kH, kI int32
	var kJ, kK, kL, g, gX, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn int32
	var bo, bp, bq, x, y, z, as, A, B, C, D, E, F, G, H, kM int32
	var kN, kO, kP, kQ, kR, kS, I, kT, kU, br, kV, gY, kW, gZ, kX, ey int32
	var kY, kZ, g0, k0, ch, k1, g1, g2, k2, ez, k3, g3, g4, k4, g5, g6 int32
	var bs, bt, g7, g8, eA, eB, eC, eD, eE, eF, eG, eH, g9, eI, aA, ha int32
	var k5, eJ, hb, ci, eK, ax, k6, hc, hd, eL, eM, eN, eO, he, eP, eQ int32
	var eR, J, eS, k7, k8, hf, bu, cj, k9, hg, la, ck, cl, hh, cm, hi int32
	var cn, hj, hk, bv, eT, bw, lb, hl, lc, ld, hm, eU, co, le, hn, bx int32
	var ay, ho, lf, cp, lg, lh, hp, eV, li, lj, eW, lk, hq, eX, hr, hs int32
	var ht, eY, eZ, ll, hu, cq, hv, hw, hx, hy, e0, e1, e2, e3, e4, e5 int32
	var e6, e7, e8, lm, cr, hz, hA, hB, e9, cs, ct, cu, cv, cw, cx, cy int32
	var cz, cA, cB, ln, lo, lp, cC, hC, hD, hE, hF, by, hG, bz, bA, bB int32
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, lq, lr, ls, lt, aB, K, lu int32
	var lv, lw, lx, ly, bL, lz, aC, fa, lA, hH, lB, hI, hJ, hK, hL, hM int32
	var hN, hO, hP, cD, hQ, fb, fc, fd, fe, ff, fg, fh, hR, fi, fj, fk int32
	var fl, fm, fn, fo, cE, fp, hS, fq, cF, cG, fr, fs, ft, fu, fv, fw int32
	var lC, lD, fx, hT, cH, fy, fz, lE, hU, cI, hV, cJ, cK, cL, cM, cN int32
	var cO, cP, j, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2 int32
	var c3, fA, c4, c5, c6, c7, lF, hW, lG, bM, lH, lI, fB, hX, hY, lJ int32
	var hZ, h0, h1, h2, h3, h4, h5, h6, h7, bN, h8, h9, ia, fC, fD, ib int32
	var bO, fE, ic, bP, fF, fG, fH, id, fI, fJ, ie, c8, ig, fK, ih, ii int32
	var fL, c9, fM, fN, fO, fP, lK, fQ, lL, ij, lM, ik, il, da, fR, fS int32
	var fT, lN, im, in, h, bQ, fU, aD, bR, aE, aF, aG, aH, aI, lO, db int32
	var lP, lQ, dc, io, bS, dd, lR, ip, lS, lT, lU, lV, k, L, lW, de int32
	var l, N, w, aJ, O, lX, lY, aK, iq, ir, df, lZ, is, it, l1, iu int32
	var l2, bT, iv, iw, dg, fV, ix, iy, fW, l3, iz, iA, fX, iB, iC, l4 int32
	var aL, iD, iE, iF, fY, l5, aM, iG, bU, iH, l6, fZ, iI, l7, bV, iJ int32
	var dh, l8, iK, iL, di, l9, iM, iN, ma, iO, mb, iP, mc, md, iQ, me int32
	var mf, iR, mg, iS, mh, iT, mi, f0, mj, f1, iU, iV, f2, f3, mk, ml int32
	var iW, mm, iX, bW, bX, bY, bZ, b0, mn, iY, mo, aN, aO, at, au, av int32
	var n, mp, mq, mr, dj, f4, iZ, ms, mt, mu, aP, mv, i0, dk, f5, dl int32
	var f6, mw, i1, i2, i3, i4, i5, i6, i7, i8, i9, o, p, q, r, s int32
	var t, u, v, mx, ja, jb, jc, f7, jd, je, jf, jg, f8, f9, ga, gb int32
	var gc, gd, ge, gf, gg, gh, my, jh, dm, ji, jj, jk, jl, dn, gi, do int32
	var dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE int32
	var aQ, dF, dG, dH, dI, dJ, dK, dL, dM, dN, mz, dO, jm, jn, jo, b1 int32
	var jp, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3 int32
	var gj, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, mA, ef, jq, gk int32
	var gl, mB, mC, c, b2, b3, b4, b5, b6, b7, b8, b9, aR, ca, aS, aT int32
	var cb, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var mD, mE, mF, gm, mG, jr, js, jt, gn, mH, az, gp, gq, gr, cc, gs int32
	var ju, jv, gt, jw, jx, jy, mI, jz, jA, jB, jC, cd, mJ, mK, mL, mM int32
	var mN, mO, mP, mQ, mR, mS, jD, jE, gu, mT, mU, mV, mW, mX, jF, mY int32
	var gv, eg, mZ, aw, a9, ba, gw, eh, bb, m0, m1, gx, m2, jG, ei, jH int32
	var m3, m4, jI, gy, bc, gz, m5, ej, m6, jJ, jK, gA, jL, jM, gB, jN int32
	var gC, jO, gD, jP, jQ, jR, jS, m7, m8, ek, el, m9, jT, em, en, eo int32
	var ep, eq, er, es, na, nb, gE, nc, jU, jV, jW, nd, ne, gF, nf, jX int32
	var ce, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, ng, nh, ni, nj, nk int32
	var jY, jZ, nl, et, nm, nn, no, np, nq, eu, nr, ns, nt, nu, cf, j0 int32
	var j1, j2, nv, nw, nx, ny, nz, nA, nB, j3, nC, nD, cg, gQ, nE, nF int32
	var j4, nG, i, gR, gS, nH, ev, gT, nI, j5, nJ, nK, gU, gV, nL, j6 int32
	var j7, nM, nN, nO, nP, nQ, nR, nS, nT, nU, ew, nV, nW, nX, nY, P int32
	var Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, nZ, n0, n1, n2 int32
	var n3, n4, f, n5, n6, n7 int32
	var n8, n9, oa, ob, oc, j8 int64
	var od, oe, ex, j9, of, ka, kb, gW, kc, kd, ke, og float64
	d = 0
	kf = m.G1
	if kf == 2 {
		goto r
	}
	g = l0
	gX = d
	bd = d
	be = d
	bf = d
	bg = d
	bh = d
	bi = d
	bj = d
	bk = d
	bl = d
	bm = d
	bn = d
	bo = d
	bp = d
	bq = d
	x = d
	y = d
	z = d
	as = d
	A = d
	B = d
	C = d
	D = d
	E = d
	F = d
	G = d
	H = d
s:
	kM = m.G1
	if kM == 2 {
		goto t
	}
	I = d
u:
	kT = m.G1
	if kT == 0 {
		goto v
	}
	br = gX
w:
	kV = m.G1
	if br != 0 {
		goto x
	}
	gY = 1
y:
	if gY != 0 {
		goto z
	}
	hF = br
	by = bd
	hG = be
	bz = bf
	bA = bg
	bB = bh
	bC = bi
	bD = bj
	bE = bk
	bF = bl
	bG = bm
	bH = bn
	bI = bo
	bJ = bp
	bK = bq
A:
	lq = m.G1
	if lq == 0 {
		goto B
	}
	aB = hF
	K = hG
C:
	lu = m.G1
	if lu == 0 {
		goto D
	}
	hI = aB
	hJ = K
	hK = x
	hL = y
	hM = as
	hN = A
	hO = B
	hP = C
E:
	cD = g
	hQ = hI
	fb = by
	fc = hJ
	fd = bz
	fe = bA
	ff = bB
	fg = bC
	fh = bD
	hR = bE
	fi = bF
	fj = bG
	fk = bH
	fl = bI
	fm = I
	fn = bJ
	fo = bK
	cE = hK
	fp = hL
	hS = z
	fq = hM
	cF = hN
	cG = hO
	fr = hP
	fs = D
	ft = E
	fu = F
	fv = G
	fw = H
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lC = m.G1
	if lC == 0 {
		goto G
	}
	cH = hQ
	fy = hR
	fz = hS
H:
	lE = m.G1
	if cH != 0 {
		goto I
	}
	hU = 1
J:
	if hU != 0 {
		goto K
	}
	b1 = cD
	jp = cH
	dP = fb
	dQ = fc
	dR = fd
	dS = fe
	dT = ff
	dU = fg
	dV = fh
	dW = fy
	dX = fi
	dY = fj
	dZ = fk
	d0 = fl
	d1 = fm
	d2 = fn
	d3 = fo
	gj = cE
	d4 = fp
	d5 = fz
	d6 = fq
	d7 = cF
	d8 = cG
	d9 = fr
	ea = fs
	eb = ft
	ec = fu
	ed = fv
	ee = fw
L:
	mA = m.G1
	if mA == 0 {
		goto M
	}
	gk = jp
	gl = gj
N:
	mB = m.G1
	if base.B2i32(mB == 0)|base.B2i32(d1 == 5) != 0 {
		goto O
	}
P:
	c = b1
	b2 = gk
	b3 = dP
	b4 = dQ
	b5 = dR
	b6 = dS
	b7 = dT
	b8 = dU
	b9 = dV
	aR = dW
	ca = dX
	aS = dY
	aT = dZ
	cb = d0
	aU = d1
	aV = d2
	aW = d3
	aX = gl
	aY = d4
	aZ = d5
	a0 = d6
	a1 = d7
	a2 = d8
	a3 = d9
	a4 = ea
	a5 = eb
	a6 = ec
	a7 = ed
	a8 = ee
f:
	mD = m.G1
	if base.B2i32(mD == 0)|base.B2i32(aU == 6) != 0 {
		goto Q
	}
R:
	mF = m.G1
	if mF == 0 {
		goto S
	}
	ce = c
	gG = b2
	gH = b3
	gI = b4
	gJ = b5
	gK = b6
	gL = b7
	gM = b8
	gN = b9
	gO = ca
	gP = cb
T:
	ng = m.G1
	if base.B2i32(ng == 0)|base.B2i32(aU == 7) != 0 {
		goto U
	}
V:
	ni = m.G1
	nj = m.G1
	if nj != 0 {
		goto W
	}
	nk = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	jY = base.B2i32(nk&2 == 0)
X:
	if jY != 0 {
		goto Y
	}
	jZ = 1
Z:
	if jZ != 0 {
		goto aa
	}
ab:
	m.StepsLeft = b
	return
r:
	kg = m.G2
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = ki - 112
	kj = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(kj)))
	kk = *(*int32)(unsafe.Add(a, uint32(e)))
	kl = *(*int32)(unsafe.Add(a, uint32(e)+8))
	km = *(*int32)(unsafe.Add(a, uint32(e)+12))
	kn = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ko = *(*int32)(unsafe.Add(a, uint32(e)+20))
	kp = *(*int32)(unsafe.Add(a, uint32(e)+24))
	kq = *(*int32)(unsafe.Add(a, uint32(e)+28))
	kr = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ks = *(*int32)(unsafe.Add(a, uint32(e)+36))
	kt = *(*int32)(unsafe.Add(a, uint32(e)+40))
	ku = *(*int32)(unsafe.Add(a, uint32(e)+44))
	kv = *(*int32)(unsafe.Add(a, uint32(e)+48))
	kw = *(*int32)(unsafe.Add(a, uint32(e)+52))
	kx = *(*int32)(unsafe.Add(a, uint32(e)+56))
	ky = *(*int32)(unsafe.Add(a, uint32(e)+60))
	kz = *(*int32)(unsafe.Add(a, uint32(e)+64))
	kA = *(*int32)(unsafe.Add(a, uint32(e)+68))
	kB = *(*int32)(unsafe.Add(a, uint32(e)+72))
	kC = *(*int32)(unsafe.Add(a, uint32(e)+76))
	kD = *(*int32)(unsafe.Add(a, uint32(e)+80))
	kE = *(*int32)(unsafe.Add(a, uint32(e)+84))
	kF = *(*int32)(unsafe.Add(a, uint32(e)+88))
	kG = *(*int32)(unsafe.Add(a, uint32(e)+92))
	kH = *(*int32)(unsafe.Add(a, uint32(e)+96))
	kI = *(*int32)(unsafe.Add(a, uint32(e)+100))
	kJ = *(*int32)(unsafe.Add(a, uint32(e)+104))
	kK = *(*int32)(unsafe.Add(a, uint32(e)+108))
	kL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = kk
	gX = kL
	bd = kl
	be = km
	bf = kn
	bg = ko
	bh = kp
	bi = kq
	bj = kr
	bk = ks
	bl = kt
	bm = ku
	bn = kv
	bo = kw
	bp = kx
	bq = ky
	x = kz
	y = kA
	z = kB
	as = kC
	A = kD
	B = kE
	C = kF
	D = kG
	E = kH
	F = kI
	G = kJ
	H = kK
	goto s
a:
	nZ = m.G2
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	*(*int32)(unsafe.Add(a, uint32(n0))) = ar
	n1 = m.G2
	n2 = m.G2
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	*(*int32)(unsafe.Add(a, uint32(n1))) = n3 + 4
	n4 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(n4)))
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = W
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = X
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = aa
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = ab
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = ac
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = ad
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = ae
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = af
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = ag
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = ah
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = ai
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = aj
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = ak
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = al
	*(*int32)(unsafe.Add(a, uint32(f)+92)) = am
	*(*int32)(unsafe.Add(a, uint32(f)+96)) = an
	*(*int32)(unsafe.Add(a, uint32(f)+100)) = ao
	*(*int32)(unsafe.Add(a, uint32(f)+104)) = ap
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = aq
	n5 = m.G2
	n6 = m.G2
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	*(*int32)(unsafe.Add(a, uint32(n5))) = n7 + 112
	m.StepsLeft = b
	return
t:
	kN = m.G2
	kO = m.G2
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(kN))) = kP - 4
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	I = kS
	goto u
v:
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(g+1400))))
	br = base.B2i32(kU != 1)
	goto w
x:
	gY = kV
	goto y
z:
	kW = m.G1
	gZ = 0
	if base.B2i32(kW == gZ)|base.B2i32(I == gZ) != 0 {
		goto ac
	}
ad:
	ey = br
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kY = m.G1
	if base.B2i32(kY == 0)|base.B2i32(I == 1) != 0 {
		goto af
	}
	ch = ey
ag:
	k1 = m.G1
	if k1 == 0 {
		goto ah
	}
	g2 = ch
ai:
	k2 = m.G1
	if k2 == 0 {
		goto aj
	}
	g5 = g2
	g6 = be
	bs = bf
	bt = bo
	g7 = bp
ak:
	g8 = g5
	eA = bd
	eB = g6
	eC = bg
	eD = bh
	eE = bi
	eF = bj
	eG = bk
	eH = bl
	g9 = bm
	eI = bn
	aA = g7
	ha = bq
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k5 = m.G1
	if k5 == 0 {
		goto am
	}
	ci = g8
	eK = g9
	ax = ha
an:
	k6 = m.G1
	if ci != 0 {
		goto ao
	}
	hc = 1
ap:
	if hc != 0 {
		goto aq
	}
	e9 = ci
	cs = eA
	ct = eB
	cu = eC
	cv = eD
	cw = eE
	cx = eF
	cy = eG
	cz = eH
	cA = eK
	cB = eI
ar:
	ln = m.G1
	if base.B2i32(ln == 0)|base.B2i32(I == 3) != 0 {
		goto as
	}
at:
	lp = m.G1
	if lp == 0 {
		goto au
	}
	hD = e9
	hE = aA
av:
	hF = hD
	by = cs
	hG = ct
	bz = bs
	bA = cu
	bB = cv
	bC = cw
	bD = cx
	bE = cy
	bF = cz
	bG = cA
	bH = cB
	bI = bt
	bJ = hE
	bK = ax
	goto A
ac:
	m.StepsLeft = b - 1
	Fn4647(m, g)
	a = m.M
	b = m.StepsLeft
	kX = m.G1
	if kX == 1 {
		P = g
		Q = br
		R = bd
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
		ac = bo
		ad = bp
		ae = bq
		af = x
		ag = y
		ah = z
		ai = as
		aj = A
		ak = B
		al = C
		am = D
		an = E
		ao = F
		ap = G
		aq = H
		ar = 0
		goto a
	}
	goto ad
af:
	m.StepsLeft = b - 1
	kZ = Fn4636(m, g, 2147483647)
	a = m.M
	b = m.StepsLeft
	g0 = 1
	k0 = m.G1
	if k0 == g0 {
		P = g
		Q = ey
		R = bd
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
		ac = bo
		ad = bp
		ae = bq
		af = x
		ag = y
		ah = z
		ai = as
		aj = A
		ak = B
		al = C
		am = D
		an = E
		ao = F
		ap = G
		aq = H
		ar = g0
		goto a
	}
	ch = kZ
	goto ag
ah:
	g1 = base.B2i32(ch == 0)
	if ch == 0 {
		ey = g1
		goto ae
	}
	g2 = g1
	goto ai
aj:
	ez = g + 1400
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(ez))))
	g3 = 0
	g4 = base.B2i32(k3 == g3)
	if g4 == g3 {
		goto aw
	}
ax:
	g5 = g4
	g6 = ez
	bs = g + 776
	bt = g + 780
	g7 = 0
	goto ak
aw:
	k4 = 0
	*(*uint8)(unsafe.Add(a, uint32(ez))) = uint8(k4)
	goto ax
am:
	eJ = aA*88 + g + 80
	hb = *(*int32)(unsafe.Add(a, uint32(eJ)))
	ci = base.B2i32(hb == eJ)
	eK = hb
	ax = eJ
	goto an
ao:
	hc = k6
	goto ap
aq:
	hd = ci
	eL = eA
	eM = eB
	eN = eC
	eO = eD
	he = eE
	eP = eF
	eQ = eG
	eR = eH
	J = eK
	eS = eI
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k7 = m.G1
	if k7 == 0 {
		goto az
	}
	bu = hd
	cj = he
aA:
	k9 = m.G1
	if k9 == 0 {
		goto aB
	}
	ck = eN
	cl = eO
	hh = cj
	cm = eP
	hi = eR
	cn = eS
aC:
	hj = eL
	hk = eM
	bv = hh
	eT = eQ
	bw = hi
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lb = m.G1
	if lb == 0 {
		goto aE
	}
	eU = hj
	co = hk
aF:
	le = m.G1
	if le == 0 {
		goto aG
	}
	hn = co
aH:
	bx = eU
	ay = hn
	ho = eT
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lf = m.G1
	if lf != 0 {
		goto aJ
	}
	cp = base.B2i32(bx&1 == 0)
aK:
	lg = m.G1
	if lg == 0 {
		goto aL
	}
	eV = cp
aM:
	li = m.G1
	if base.B2i32(li == 0)|base.B2i32(I == 2) != 0 {
		goto aN
	}
aO:
	eW = eV
aP:
	lk = m.G1
	if lk == 0 {
		goto aQ
	}
	hr = bx
	hs = ay
aR:
	ht = hr
	eY = hs
	eZ = eW
aS:
	ll = m.G1
	if ll == 0 {
		goto aT
	}
	hw = ht
	hx = bv
	hy = bw
aU:
	e0 = hw
	e1 = eY
	e2 = ck
	e3 = cl
	e4 = hx
	e5 = cm
	e6 = eZ
	e7 = hy
	e8 = cn
aV:
	lm = m.G1
	if lm == 0 {
		goto aW
	}
	hA = bu
	hB = J
aX:
	e9 = hA
	cs = e0
	ct = e1
	cu = e2
	cv = e3
	cw = e4
	cx = e5
	cy = e6
	cz = e7
	cA = hB
	cB = e8
	goto ar
az:
	k8 = int32(*(*uint16)(unsafe.Add(a, uint32(J-34))))
	hf = int32(uint32(k8+31) >> 5)
	bu = hf
	cj = base.B2i32(hf == 0)
	goto aA
aB:
	if cj != 0 {
		e0 = eL
		e1 = eM
		e2 = eN
		e3 = eO
		e4 = cj
		e5 = eP
		e6 = eQ
		e7 = eR
		e8 = eS
		goto aV
	}
	hg = int32(*(*int16)(unsafe.Add(a, uint32(J-36))))
	la = *(*int32)(unsafe.Add(a, uint32(J-48)))
	ck = J + 8
	cl = hg
	hh = la
	cm = J + 264
	hi = 0
	cn = hg << 5
	goto aC
aE:
	hl = bw << 2
	lc = *(*int32)(unsafe.Add(a, uint32(hl+ck)))
	ld = *(*int32)(unsafe.Add(a, uint32(hl+cm)))
	hm = lc & ld
	eU = hm
	co = base.B2i32(hm == 0)
	goto aF
aG:
	if co != 0 {
		ht = eU
		eY = co
		eZ = eT
		goto aS
	}
	hn = bv
	goto aH
aJ:
	cp = ho
	goto aK
aL:
	if cp != 0 {
		eW = cp
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = ay
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	hp = int32(uint32(lh)>>5) & 1
	*(*uint8)(unsafe.Add(a, uint32(bs))) = uint8(hp)
	eV = hp
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn4562(m, ay)
	a = m.M
	b = m.StepsLeft
	lj = m.G1
	if lj == 1 {
		P = g
		Q = bu
		R = bx
		S = ay
		T = bs
		U = ck
		V = cl
		W = bv
		X = cm
		Y = eV
		Z = bw
		aa = J
		ab = cn
		ac = bt
		ad = aA
		ae = ax
		af = x
		ag = y
		ah = z
		ai = as
		aj = A
		ak = B
		al = C
		am = D
		an = E
		ao = F
		ap = G
		aq = H
		ar = 2
		goto a
	}
	goto aO
aQ:
	hq = ay + cl
	eX = int32(uint32(bx) >> 1)
	if eX != 0 {
		bx = eX
		ay = hq
		ho = eW
		goto aI
	}
	hr = eX
	hs = hq
	goto aR
aT:
	hu = bv + cn
	cq = bw + 1
	hv = base.B2i32(cq != bu)
	if cq != bu {
		hj = hv
		hk = eY
		bv = hu
		eT = eZ
		bw = cq
		goto aD
	}
	hw = hv
	hx = hu
	hy = cq
	goto aU
aW:
	cr = *(*int32)(unsafe.Add(a, uint32(J)))
	hz = base.B2i32(ax != cr)
	if ax != cr {
		hd = hz
		eL = e0
		eM = e1
		eN = e2
		eO = e3
		he = e4
		eP = e5
		eQ = e6
		eR = e7
		J = cr
		eS = e8
		goto ay
	}
	hA = hz
	hB = cr
	goto aX
as:
	m.StepsLeft = b - 1
	Fn4638(m, g)
	a = m.M
	b = m.StepsLeft
	lo = m.G1
	if lo == 1 {
		P = g
		Q = e9
		R = cs
		S = ct
		T = bs
		U = cu
		V = cv
		W = cw
		X = cx
		Y = cy
		Z = cz
		aa = cA
		ab = cB
		ac = bt
		ad = aA
		ae = ax
		af = x
		ag = y
		ah = z
		ai = as
		aj = A
		ak = B
		al = C
		am = D
		an = E
		ao = F
		ap = G
		aq = H
		ar = 3
		goto a
	}
	goto at
au:
	cC = aA + 1
	hC = base.B2i32(cC != 5)
	if cC != 5 {
		g8 = hC
		eA = cs
		eB = ct
		eC = cu
		eD = cv
		eE = cw
		eF = cx
		eG = cy
		eH = cz
		g9 = cA
		eI = cB
		aA = cC
		ha = ax
		goto al
	}
	hD = hC
	hE = cC
	goto av
B:
	lr = 0
	*(*uint8)(unsafe.Add(a, uint32(g+520))) = uint8(lr)
	ls = *(*int32)(unsafe.Add(a, _consts[70]))
	lt = *(*int32)(unsafe.Add(a, _consts[69]))
	aB = lt
	K = ls
	goto C
D:
	if aB == 0 {
		goto aY
	}
aZ:
	lw = *(*int32)(unsafe.Add(a, uint32(K+584)))
	if lw != 0 {
		aC = K
		goto d
	}
	lx = *(*int32)(unsafe.Add(a, _consts[72]))
	if lx != 0 {
		aC = K
		goto d
	}
	ly = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	if ly&1 != 0 {
		aC = K
		goto d
	}
	bL = *(*int32)(unsafe.Add(a, uint32(K+32)))
	if bL == 0 {
		c = g
		b2 = aB
		b3 = by
		b4 = bL
		b5 = bz
		b6 = bA
		b7 = bB
		b8 = bC
		b9 = bD
		aR = bE
		ca = bF
		aS = bG
		aT = bH
		cb = bI
		aU = I
		aV = bJ
		aW = bK
		aX = x
		aY = y
		aZ = z
		a0 = as
		a1 = A
		a2 = B
		a3 = C
		a4 = D
		a5 = E
		a6 = F
		a7 = G
		a8 = H
		goto f
	}
	lz = *(*int32)(unsafe.Add(a, uint32(bL+332)))
	if lz == 0 {
		c = g
		b2 = aB
		b3 = by
		b4 = bL
		b5 = bz
		b6 = bA
		b7 = bB
		b8 = bC
		b9 = bD
		aR = bE
		ca = bF
		aS = bG
		aT = bH
		cb = bI
		aU = I
		aV = bJ
		aW = bK
		aX = x
		aY = y
		aZ = z
		a0 = as
		a1 = A
		a2 = B
		a3 = C
		a4 = D
		a5 = E
		a6 = F
		a7 = G
		a8 = H
		goto f
	}
	aC = bL
d:
	fa = g + 16
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(fa))))
	if lA&128 != 0 {
		c = g
		b2 = aB
		b3 = by
		b4 = aC
		b5 = bz
		b6 = bA
		b7 = bB
		b8 = bC
		b9 = bD
		aR = bE
		ca = bF
		aS = bG
		aT = bH
		cb = bI
		aU = I
		aV = bJ
		aW = bK
		aX = x
		aY = y
		aZ = z
		a0 = fa
		a1 = A
		a2 = B
		a3 = C
		a4 = D
		a5 = E
		a6 = F
		a7 = G
		a8 = H
		goto f
	}
	hH = g + 520
	lB = 1
	*(*uint8)(unsafe.Add(a, uint32(hH))) = uint8(lB)
	hI = hH
	hJ = aC
	hK = 0
	hL = g + 12
	hM = fa
	hN = g + 776
	hO = g + 780
	hP = g + 17
	goto E
aY:
	lv = *(*int32)(unsafe.Add(a, uint32(K+24)))
	if lv != 1 {
		aC = K
		goto d
	}
	goto aZ
G:
	lD = 0
	*(*uint8)(unsafe.Add(a, uint32(cF))) = uint8(lD)
	*(*int32)(unsafe.Add(a, uint32(cG))) = 10
	fx = cE*88 + cD + 80
	hT = *(*int32)(unsafe.Add(a, uint32(fx)))
	cH = base.B2i32(hT == fx)
	fy = hT
	fz = fx
	goto H
I:
	hU = lE
	goto J
K:
	cI = cD
	hV = cH
	cJ = fb
	cK = fc
	cL = fd
	cM = fe
	cN = ff
	cO = fg
	cP = fh
	j = fy
	cQ = fi
	cR = fj
	cS = fk
	cT = fl
	cU = fm
	cV = fn
	cW = fo
	cX = cE
	cY = fp
	cZ = fz
	c0 = fq
	c1 = cF
	c2 = cG
	c3 = fr
	fA = fs
	c4 = ft
	c5 = fu
	c6 = fv
	c7 = fw
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lF = m.G1
	if lF == 0 {
		goto a1
	}
	bM = hV
a2:
	lH = m.G1
	if lH == 0 {
		goto a3
	}
	hZ = bM
	h0 = cO
	h1 = cQ
	h2 = cT
	h3 = fA
	h4 = c4
	h5 = c5
	h6 = c6
	h7 = c7
a4:
	bN = cI
	h8 = hZ
	h9 = cJ
	ia = cK
	fC = cL
	fD = cM
	ib = cN
	bO = h0
	fE = cP
	ic = j
	bP = h1
	fF = cR
	fG = cS
	fH = h2
	id = cU
	fI = cV
	fJ = cW
	ie = cX
	c8 = cY
	ig = cZ
	fK = c0
	ih = c1
	ii = c2
	fL = c3
	c9 = h3
	fM = h4
	fN = h5
	fO = h6
	fP = h7
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lK = m.G1
	if lK == 0 {
		goto a6
	}
	da = h8
	fR = h9
	fS = ia
	fT = ib
a7:
	lN = m.G1
	if lN == 0 {
		goto a8
	}
	im = fR
a9:
	in = da
	h = im
	bQ = fS
	fU = fC
	aD = fD
	bR = fT
	aE = fE
	aF = fF
	aG = fG
	aH = fI
	aI = fJ
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lO = m.G1
	if lO != 0 {
		goto bb
	}
	db = base.B2i32(bQ&1 == 0)
bc:
	lP = m.G1
	if lP == 0 {
		goto bd
	}
	bS = db
	dd = fU
be:
	lR = m.G1
	if bS != 0 {
		goto bf
	}
	ip = 1
bg:
	if ip != 0 {
		goto bh
	}
bi:
	lV = m.G1
	if lV == 0 {
		goto bj
	}
	i2 = bS
	i3 = dd
	i4 = aD
	i5 = aE
	i6 = aF
	i7 = aG
	i8 = aH
	i9 = aI
bk:
	o = i2
	p = i3
	q = i4
	r = i5
	s = i6
	t = i7
	u = i8
	v = i9
b:
	mx = m.G1
	if mx == 0 {
		goto bl
	}
	jd = h
	je = bQ
	jf = bR
bm:
	jg = o
	f8 = jd
	f9 = je
	ga = p
	gb = q
	gc = jf
	gd = r
	ge = s
	gf = t
	gg = u
	gh = v
bn:
	my = m.G1
	if my == 0 {
		goto bo
	}
	jj = jg
	jk = bO
	jl = bP
bp:
	dn = bN
	gi = jj
	do = f8
	dp = f9
	dq = ga
	dr = gb
	ds = gc
	dt = jk
	du = gd
	dv = ic
	dw = jl
	dx = ge
	dy = gf
	dz = fH
	dA = id
	dB = gg
	dC = gh
	dD = ie
	dE = c8
	aQ = ig
	dF = fK
	dG = ih
	dH = ii
	dI = fL
	dJ = c9
	dK = fM
	dL = fN
	dM = fO
	dN = fP
h:
	mz = m.G1
	if mz == 0 {
		goto bq
	}
	jn = gi
	jo = dv
br:
	b1 = dn
	jp = jn
	dP = do
	dQ = dp
	dR = dq
	dS = dr
	dT = ds
	dU = dt
	dV = du
	dW = jo
	dX = dw
	dY = dx
	dZ = dy
	d0 = dz
	d1 = dA
	d2 = dB
	d3 = dC
	gj = dD
	d4 = dE
	d5 = aQ
	d6 = dF
	d7 = dG
	d8 = dH
	d9 = dI
	ea = dJ
	eb = dK
	ec = dL
	ed = dM
	ee = dN
	goto L
a1:
	hW = 24
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(j-hW))))
	bM = base.B2i32(lG&hW == 0)
	goto a2
a3:
	if bM != 0 {
		dn = cI
		gi = bM
		do = cJ
		dp = cK
		dq = cL
		dr = cM
		ds = cN
		dt = cO
		du = cP
		dv = j
		dw = cQ
		dx = cR
		dy = cS
		dz = cT
		dA = cU
		dB = cV
		dC = cW
		dD = cX
		dE = cY
		aQ = cZ
		dF = c0
		dG = c1
		dH = c2
		dI = c3
		dJ = fA
		dK = c4
		dL = c5
		dM = c6
		dN = c7
		goto h
	}
	lI = int32(*(*uint16)(unsafe.Add(a, uint32(j-34))))
	fB = int32(uint32(lI+31) >> 5)
	if fB == 0 {
		dn = cI
		gi = bM
		do = cJ
		dp = cK
		dq = cL
		dr = cM
		ds = cN
		dt = cO
		du = cP
		dv = j
		dw = cQ
		dx = cR
		dy = cS
		dz = cT
		dA = cU
		dB = cV
		dC = cW
		dD = cX
		dE = cY
		aQ = cZ
		dF = c0
		dG = c1
		dH = c2
		dI = c3
		dJ = fB
		dK = c4
		dL = c5
		dM = c6
		dN = c7
		goto h
	}
	hX = int32(*(*int16)(unsafe.Add(a, uint32(j-36))))
	hY = j - 48
	lJ = *(*int32)(unsafe.Add(a, uint32(hY)))
	hZ = hY
	h0 = lJ
	h1 = 0
	h2 = hX
	h3 = fB
	h4 = j + 264
	h5 = j + 1288
	h6 = j + 1544
	h7 = hX << 5
	goto a4
a6:
	fQ = bP << 2
	lL = *(*int32)(unsafe.Add(a, uint32(fN+fQ)))
	ij = *(*int32)(unsafe.Add(a, uint32(fQ+fO)))
	lM = *(*int32)(unsafe.Add(a, uint32(fQ+fM)))
	ik = lM ^ -1
	il = (lL | ij) & ik
	da = base.B2i32(il == 0)
	fR = ik
	fS = il
	fT = ij
	goto a7
a8:
	if da != 0 {
		jg = da
		f8 = fR
		f9 = fS
		ga = fC
		gb = fD
		gc = fT
		gd = fE
		ge = fF
		gf = fG
		gg = fI
		gh = fJ
		goto bn
	}
	im = bO
	goto a9
bb:
	db = in
	goto bc
bd:
	if db != 0 {
		o = db
		p = fU
		q = aD
		r = aE
		s = aF
		t = aG
		u = aH
		v = aI
		goto b
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(h)))
	dc = lQ & 31
	if uint32(dc) <= 30 {
		goto bs
	}
bt:
	bS = base.B2i32(bR&1 == 0)
	dd = dc
	goto be
bs:
	io = int32(1) << (uint(dc) % 32) & 1610612737
	if io != 0 {
		o = io
		p = dc
		q = aD
		r = aE
		s = aF
		t = aG
		u = aH
		v = aI
		goto b
	}
	goto bt
bf:
	ip = lR
	goto bg
bh:
	lS = m.G1
	if base.B2i32(lS == 0)|base.B2i32(id == 4) != 0 {
		goto bu
	}
bv:
	lU = m.G1
	if lU == 0 {
		o = bS
		p = dd
		q = aD
		r = aE
		s = aF
		t = aG
		u = aH
		v = aI
		goto b
	}
	goto bi
bu:
	m.StepsLeft = b - 1
	Fn4481(m, bN, h)
	a = m.M
	b = m.StepsLeft
	lT = m.G1
	if lT == 1 {
		P = bN
		Q = bS
		R = h
		S = bQ
		T = dd
		U = aD
		V = bR
		W = bO
		X = aE
		Y = ic
		Z = bP
		aa = aF
		ab = aG
		ac = fH
		ad = aH
		ae = aI
		af = ie
		ag = c8
		ah = ig
		ai = fK
		aj = ih
		ak = ii
		al = fL
		am = c9
		an = fM
		ao = fN
		ap = fO
		aq = fP
		ar = 4
		goto a
	}
	goto bv
bj:
	k = h & -65536
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	n8 = *(*int64)(unsafe.Add(a, uint32(L+8)))
	lW = *(*int32)(unsafe.Add(a, uint32(L+4)))
	de = base.I32_wrap_i64(int64(uint64(n8*base.I64_extend_i32_u(h-lW)) >> 48))
	l = int32(1) << (uint(de) % 32)
	N = int32(uint32(de) >> 5)
	w = L + N<<2
	aJ = w + 316
	O = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if l&O != 0 {
		o = de
		p = L
		q = l
		r = w
		s = O
		t = aJ
		u = k
		v = N
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = int32(int64(l) | int64(O))
	lX = *(*int32)(unsafe.Add(a, uint32(w+60)))
	if lX&l == 0 {
		goto bw
	}
	mh = *(*int32)(unsafe.Add(a, uint32(L+36)))
	iT = mh + 800
	mi = *(*int32)(unsafe.Add(a, uint32(iT)))
	f0 = mi + 1
	*(*int32)(unsafe.Add(a, uint32(iT))) = f0
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	if mj != 0 {
		bW = f0
		bX = w
		bY = O
		bZ = aJ
		b0 = N
		goto c
	}
	aN = f0
	aO = w
	at = O
	au = aJ
	av = N
i:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(fK))))
	mp = base.B2i32(n&256 == 0)
	if n&256 == 0 {
		o = mp
		p = n
		q = aN
		r = aO
		s = at
		t = au
		u = k
		v = av
		goto b
	}
	mq = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	if mq != 0 {
		goto bx
	}
	mt = base.B2i32(n&64 == 0)
	if n&64 == 0 {
		o = mt
		p = n
		q = aN
		r = aO
		s = at
		t = au
		u = k
		v = av
		goto b
	}
	mu = *(*int32)(unsafe.Add(a, uint32(k)))
	aP = mu
by:
	oc = *(*int64)(unsafe.Add(a, uint32(aP+8)))
	mv = *(*int32)(unsafe.Add(a, uint32(aP+4)))
	i0 = base.I32_wrap_i64(int64(uint64(oc*base.I64_extend_i32_u(h-mv)) >> 48))
	dk = int32(1) << (uint(i0) % 32)
	f5 = aP + int32(uint32(i0)>>3)&8188 + 1852
	dl = *(*int32)(unsafe.Add(a, uint32(f5)))
	if dk&dl != 0 {
		o = f5
		p = aP
		q = dk
		r = dl
		s = at
		t = au
		u = k
		v = av
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f5))) = int32(int64(dk) | int64(dl))
	f6 = aP + 24
	mw = int32(*(*uint16)(unsafe.Add(a, uint32(f6))))
	i1 = mw + 1
	*(*uint16)(unsafe.Add(a, uint32(f6))) = uint16(i1)
	i2 = i1
	i3 = f6
	i4 = dk
	i5 = dl
	i6 = at
	i7 = au
	i8 = k
	i9 = av
	goto bk
c:
	mn = *(*int32)(unsafe.Add(a, uint32(L+36)))
	iY = mn + 504
	mo = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = mo + 1
	aN = bW
	aO = bX
	at = bY
	au = bZ
	av = b0
	goto i
j:
	f3 = f2<<2 + f1 + 572
	mk = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = mk | iU
	ml = *(*int32)(unsafe.Add(a, uint32(f1+36)))
	iW = ml + 804
	mm = *(*int32)(unsafe.Add(a, uint32(iW)))
	iX = mm + 1
	*(*int32)(unsafe.Add(a, uint32(iW))) = iX
	bW = iX
	bX = f3
	bY = is
	bZ = iV
	b0 = f2
	goto c
bz:
	*(*int32)(unsafe.Add(a, uint32(h))) = iu | 32
	f1 = L
	iU = l
	iV = df
	f2 = N
	goto j
bw:
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	if lY == 0 {
		aN = l
		aO = w
		at = O
		au = aJ
		av = N
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if aK&32 == 0 {
		goto bA
	}
	md = int32(*(*uint8)(unsafe.Add(a, uint32(fL))))
	if md&8 != 0 {
		bW = l
		bX = w
		bY = O
		bZ = aK
		b0 = N
		goto c
	}
	iQ = w + 572
	me = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = int32(int64(me) | int64(l))
	mf = *(*int32)(unsafe.Add(a, uint32(L+36)))
	iR = mf + 804
	mg = *(*int32)(unsafe.Add(a, uint32(iR)))
	iS = mg + 1
	*(*int32)(unsafe.Add(a, uint32(iR))) = iS
	bW = iS
	bX = w
	bY = O
	bZ = aK
	b0 = N
	goto c
bA:
	if base.B2i32(aK&30 != 2)&base.B2i32(aK&31 != 28) == 0 {
		goto bB
	}
	iA = h & -65536
	fX = *(*int32)(unsafe.Add(a, uint32(iA)))
	iB = fX + 2108
	oa = *(*int64)(unsafe.Add(a, uint32(fX+8)))
	iC = 4
	l4 = *(*int32)(unsafe.Add(a, uint32(fX+iC)))
	aL = base.I32_wrap_i64(int64(uint64(oa*base.I64_extend_i32_u(h-l4)) >> 48))
	iD = 2
	iE = int32(uint32(aL) >> (uint(iD) % 32))
	iF = iB + iE&16376
	fY = iB + (iE|iC)&16380
	l5 = *(*int32)(unsafe.Add(a, uint32(fY)))
	aM = 1
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	bU = int32(uint32(l5)>>(uint(aL)%32))<<(uint(aM)%32)&iD | int32(uint32(iG)>>(uint(aL)%32))&aM + aM
	iH = base.I32_rotl(int32(-2), aL)
	*(*int32)(unsafe.Add(a, uint32(iF))) = int32(int64(bU&aM<<(uint(aL)%32)) | int64(iG&iH))
	l6 = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = int32(int64(l6&iH) | int64(int32(uint32(bU)>>(uint(aM)%32))&aM<<(uint(aL)%32)))
	fZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if fZ&256 != 0 {
		goto bC
	}
	if bU == 3 {
		goto bD
	}
	iL = fZ & -289
bE:
	*(*int32)(unsafe.Add(a, uint32(h))) = iL
k:
	if bU == 3 {
		goto bF
	}
bG:
	bW = l
	bX = w
	bY = O
	bZ = aK
	b0 = N
	goto c
bB:
	iq = L + 2108
	ir = int32(uint32(de) >> 2)
	df = iq + ir&16376
	lZ = *(*int32)(unsafe.Add(a, uint32(df)))
	is = int32(int64(lZ) | int64(l))
	*(*int32)(unsafe.Add(a, uint32(df))) = is
	it = iq + (ir|4)&16380
	l1 = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(it))) = int32(int64(l1) | int64(l))
	iu = *(*int32)(unsafe.Add(a, uint32(h)))
	if iu&256 == 0 {
		goto bz
	}
	l2 = *(*int32)(unsafe.Add(a, uint32(h)))
	bT = l2
	iv = df
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iw = bT | 32
	if bT != iw {
		goto bI
	}
	iy = iv
bJ:
	fW = *(*int32)(unsafe.Add(a, uint32(k)))
	n9 = *(*int64)(unsafe.Add(a, uint32(fW+8)))
	l3 = *(*int32)(unsafe.Add(a, uint32(fW+4)))
	iz = base.I32_wrap_i64(int64(uint64(n9*base.I64_extend_i32_u(h-l3)) >> 48))
	f1 = fW
	iU = int32(1) << (uint(iz) % 32)
	iV = iy
	f2 = int32(uint32(iz) >> 5)
	goto j
bI:
	dg = *(*int32)(unsafe.Add(a, uint32(h)))
	fV = base.B2i32(dg == bT)
	if dg == bT {
		goto bK
	}
	ix = dg
bL:
	*(*int32)(unsafe.Add(a, uint32(h))) = ix
	if fV == 0 {
		bT = dg
		iv = fV
		goto bH
	}
	iy = fV
	goto bJ
bK:
	ix = iw
	goto bL
bC:
	if bU == 3 {
		goto bM
	}
	iI = 0
bN:
	l7 = *(*int32)(unsafe.Add(a, uint32(h)))
	bV = l7
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iJ = bV&-33 | iI
	if iJ == bV {
		goto k
	}
	dh = *(*int32)(unsafe.Add(a, uint32(h)))
	l8 = base.B2i32(bV == dh)
	if bV == dh {
		goto bP
	}
	iK = dh
bQ:
	*(*int32)(unsafe.Add(a, uint32(h))) = iK
	if l8 == 0 {
		bV = dh
		goto bO
	}
	goto k
bM:
	iI = 32
	goto bN
bP:
	iK = iJ
	goto bQ
bD:
	iL = fZ | 32
	goto bE
bF:
	di = *(*int32)(unsafe.Add(a, uint32(iA)))
	ob = *(*int64)(unsafe.Add(a, uint32(di+8)))
	l9 = *(*int32)(unsafe.Add(a, uint32(di+4)))
	iM = base.I32_wrap_i64(int64(uint64(ob*base.I64_extend_i32_u(h-l9)) >> 48))
	iN = di + int32(uint32(iM)>>3)&8188 + 572
	ma = *(*int32)(unsafe.Add(a, uint32(iN)))
	iO = 1
	*(*int32)(unsafe.Add(a, uint32(iN))) = int32(int64(ma) | int64(iO<<(uint(iM)%32)))
	mb = *(*int32)(unsafe.Add(a, uint32(di+36)))
	iP = mb + 804
	mc = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = mc + iO
	goto bG
bx:
	mr = base.B2i32(n&64 == 0)
	if n&64 == 0 {
		o = mr
		p = n
		q = aN
		r = aO
		s = at
		t = au
		u = k
		v = av
		goto b
	}
	dj = 0
	f4 = *(*int32)(unsafe.Add(a, uint32(k)))
	iZ = *(*int32)(unsafe.Add(a, uint32(f4+36)))
	ms = base.B2i32(base.B2i32(n&128 == dj)&base.B2i32(iZ != bN) == dj)
	if base.B2i32(n&128 == dj)&base.B2i32(iZ != bN) == dj {
		aP = f4
		goto by
	}
	o = ms
	p = f4
	q = aN
	r = aO
	s = at
	t = au
	u = k
	v = av
	goto b
bl:
	ja = 1
	jb = int32(uint32(bR) >> (uint(ja) % 32))
	jc = h + fH
	f7 = int32(uint32(bQ) >> (uint(ja) % 32))
	if f7 != 0 {
		in = o
		h = jc
		bQ = f7
		fU = p
		aD = q
		bR = jb
		aE = r
		aF = s
		aG = t
		aH = u
		aI = v
		goto ba
	}
	jd = jc
	je = f7
	jf = jb
	goto bm
bo:
	jh = bO + fP
	dm = bP + 1
	ji = base.B2i32(c9 != dm)
	if c9 != dm {
		h8 = ji
		h9 = f8
		ia = f9
		fC = ga
		fD = gb
		ib = gc
		bO = jh
		fE = gd
		bP = dm
		fF = ge
		fG = gf
		fI = gg
		fJ = gh
		goto a5
	}
	jj = ji
	jk = jh
	jl = dm
	goto bp
bq:
	dO = *(*int32)(unsafe.Add(a, uint32(dv)))
	jm = base.B2i32(aQ != dO)
	if aQ != dO {
		cI = dn
		hV = jm
		cJ = do
		cK = dp
		cL = dq
		cM = dr
		cN = ds
		cO = dt
		cP = du
		j = dO
		cQ = dw
		cR = dx
		cS = dy
		cT = dz
		cU = dA
		cV = dB
		cW = dC
		cX = dD
		cY = dE
		cZ = aQ
		c0 = dF
		c1 = dG
		c2 = dH
		c3 = dI
		fA = dJ
		c4 = dK
		c5 = dL
		c6 = dM
		c7 = dN
		goto a0
	}
	jn = jm
	jo = dO
	goto br
M:
	ef = gj + 1
	jq = base.B2i32(ef != 5)
	if ef != 5 {
		cD = b1
		hQ = jq
		fb = dP
		fc = dQ
		fd = dR
		fe = dS
		ff = dT
		fg = dU
		fh = dV
		hR = dW
		fi = dX
		fj = dY
		fk = dZ
		fl = d0
		fm = d1
		fn = d2
		fo = d3
		cE = ef
		fp = d4
		hS = d5
		fq = d6
		cF = d7
		cG = d8
		fr = d9
		fs = ea
		ft = eb
		fu = ec
		fv = ed
		fw = ee
		goto F
	}
	gk = jq
	gl = ef
	goto N
O:
	m.StepsLeft = b - 1
	Fn4638(m, b1)
	a = m.M
	b = m.StepsLeft
	mC = m.G1
	if mC == 1 {
		P = b1
		Q = gk
		R = dP
		S = dQ
		T = dR
		U = dS
		V = dT
		W = dU
		X = dV
		Y = dW
		Z = dX
		aa = dY
		ab = dZ
		ac = d0
		ad = d2
		ae = d3
		af = gl
		ag = d4
		ah = d5
		ai = d6
		aj = d7
		ak = d8
		al = d9
		am = ea
		an = eb
		ao = ec
		ap = ed
		aq = ee
		ar = 5
		goto a
	}
	goto P
Q:
	m.StepsLeft = b - 1
	Fn4649(m, c)
	a = m.M
	b = m.StepsLeft
	mE = m.G1
	if mE == 1 {
		P = c
		Q = b2
		R = b3
		S = b4
		T = b5
		U = b6
		V = b7
		W = b8
		X = b9
		Y = aR
		Z = ca
		aa = aS
		ab = aT
		ac = cb
		ad = aV
		ae = aW
		af = aX
		ag = aY
		ah = aZ
		ai = a0
		aj = a1
		ak = a2
		al = a3
		am = a4
		an = a5
		ao = a6
		ap = a7
		aq = a8
		ar = 6
		goto a
	}
	goto R
S:
	gm = *(*int32)(unsafe.Add(a, _consts[75]))
	if c == gm {
		goto bR
	}
	gn = 1
bS:
	mH = int32(*(*uint16)(unsafe.Add(a, uint32(c+16))))
	az = *(*int32)(unsafe.Add(a, uint32(c+504)))
	gp = *(*int32)(unsafe.Add(a, uint32(c+460)))
	gq = *(*int32)(unsafe.Add(a, uint32(c+372)))
	gr = *(*int32)(unsafe.Add(a, uint32(c+284)))
	cc = *(*int32)(unsafe.Add(a, uint32(c+196)))
	gs = *(*int32)(unsafe.Add(a, uint32(c+108)))
	ju = *(*int32)(unsafe.Add(a, _consts[76]))
	od = *(*float64)(unsafe.Add(a, _consts[77]))
	jv = 0
	gt = gp + (gq + (gr + (cc + gs)))
	jw = gt - az
	jx = *(*int32)(unsafe.Add(a, _consts[75]))
	if jx == c {
		goto bT
	}
	jB = 1
bU:
	if c == jx {
		goto bV
	}
	jC = 18697468
bW:
	cd = *(*int32)(unsafe.Add(a, uint32(jC)))
	mJ = int32(*(*int16)(unsafe.Add(a, uint32(c+376))))
	mK = base.I32_div_u_s(cd, mJ)
	mL = int32(*(*int16)(unsafe.Add(a, uint32(c+112))))
	mM = base.I32_div_u_s(cd, mL)
	mN = int32(*(*int16)(unsafe.Add(a, uint32(c+24))))
	mO = base.I32_div_u_s(cd, mN)
	mP = int32(*(*int16)(unsafe.Add(a, uint32(c+200))))
	mQ = base.I32_div_u_s(cd, mP)
	mR = int32(*(*int16)(unsafe.Add(a, uint32(c+288))))
	mS = base.I32_div_u_s(cd, mR)
	jD = jB * (mK + (mM + mO + mQ + mS))
	oe = *(*float64)(unsafe.Add(a, _consts[78]))
	jE = base.I32_trunc_sat_f64_u(base.F64_mul(oe, base.F64_convert_i32_u(gt)))
	if uint32(jE) < uint32(jD) {
		goto bX
	}
	gu = jE
bY:
	if uint32(jw) <= uint32(gu) {
		gv = jv
		goto l
	}
	mT = *(*int32)(unsafe.Add(a, uint32(c+456)))
	mU = *(*int32)(unsafe.Add(a, uint32(c+368)))
	mV = *(*int32)(unsafe.Add(a, uint32(c+280)))
	mW = *(*int32)(unsafe.Add(a, uint32(c+192)))
	mX = *(*int32)(unsafe.Add(a, uint32(c+104)))
	jF = mT + (mU + (mV + (mW + mX)))
	if jF == 0 {
		gv = jv
		goto l
	}
	mY = base.I32_div_u_s(jF*(jw-gu), gt)
	gv = mY
l:
	*(*int32)(unsafe.Add(a, uint32(c+544))) = gv
	eg = mH & 2048
	mZ = *(*int32)(unsafe.Add(a, uint32(c+548)))
	if mZ != 0 {
		gB = gs
		jN = gp
		gC = gq
		jO = gn
		gD = gr
		goto m
	}
	aw = gp + (gq + (gr + (gs + cc)))
	a9 = aw - az
	ex = base.F64_convert_i32_u(aw)
	ba = base.I32_trunc_sat_f64_u(base.F64_mul(od, ex))
	gw = ju * gn
	eh = base.B2i32(uint32(ba) < uint32(gw))
	if uint32(ba) < uint32(gw) {
		goto bZ
	}
	bb = ba
b0:
	if uint32(bb) <= uint32(a9) {
		gB = eh
		jN = aw
		gC = ba
		jO = bb
		gD = a9
		goto m
	}
	if eg == 0 {
		goto n
	}
	if uint32(int32(uint32(bb*7)>>3)) <= uint32(a9) {
		em = eh
		en = aw
		eo = ba
		ep = bb
		eq = cc
		er = a9
		es = az
		goto g
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(c+712)))
	m1 = *(*int32)(unsafe.Add(a, uint32(c+788)))
	if uint32(m0-m1) < 3 {
		goto n
	}
	gx = c + 784
	m2 = *(*int32)(unsafe.Add(a, uint32(gx)))
	jG = m2 | 1
	*(*int32)(unsafe.Add(a, uint32(gx))) = jG
	em = jG
	en = gx
	eo = ba
	ep = bb
	eq = cc
	er = a9
	es = az
g:
	na = *(*int32)(unsafe.Add(a, uint32(c+792)))
	nb = *(*int32)(unsafe.Add(a, uint32(c+796)))
	if uint32(nb) < uint32(na) {
		goto b1
	}
	jV = em
	jW = en
b2:
	nd = *(*int32)(unsafe.Add(a, uint32(c+804)))
	ne = *(*int32)(unsafe.Add(a, uint32(c+808)))
	if uint32(ne) < uint32(nd) {
		goto b3
	}
	jX = jW
b4:
	ce = base.B2i32(eg == 0)
	gG = jV
	gH = jX
	gI = eg
	gJ = eo
	gK = ju
	gL = ep
	gM = eq
	gN = gm
	gO = er
	gP = es
	goto T
bR:
	mG = *(*int32)(unsafe.Add(a, _consts[70]))
	jr = *(*int32)(unsafe.Add(a, uint32(mG+24)))
	js = 8
	if uint32(jr) < uint32(js) {
		goto b5
	}
	jt = js
b6:
	gn = jt
	goto bS
b5:
	jt = jr
	goto b6
bT:
	jy = 8
	mI = *(*int32)(unsafe.Add(a, _consts[70]))
	jz = *(*int32)(unsafe.Add(a, uint32(mI+24)))
	if uint32(jy) <= uint32(jz) {
		goto b7
	}
	jA = jz
b8:
	jB = jA
	goto bU
b7:
	jA = jy
	goto b8
bV:
	jC = 18697464
	goto bW
bX:
	gu = jD
	goto bY
o:
	kd = *(*float64)(unsafe.Add(a, _consts[79]))
	m7 = *(*int32)(unsafe.Add(a, uint32(c+804)))
	ke = base.F64_convert_i32_u(m7)
	*(*int32)(unsafe.Add(a, uint32(c+808))) = base.I32_trunc_sat_f64_u(base.F64_mul(kd, ke))
	m8 = *(*int32)(unsafe.Add(a, uint32(c+792)))
	ek = base.I32_trunc_sat_f64_u(base.F64_mul(kd, base.F64_convert_i32_u(m8)))
	og = *(*float64)(unsafe.Add(a, _consts[80]))
	el = base.I32_trunc_sat_f64_u(base.F64_mul(og, ke))
	m9 = base.B2i32(uint32(el) < uint32(ek))
	if uint32(el) < uint32(ek) {
		goto b9
	}
	jT = el
ca:
	*(*int32)(unsafe.Add(a, uint32(c+796))) = jT
	em = jP
	en = ek
	eo = jQ
	ep = el
	eq = m9
	er = jR
	es = jS
	goto g
m:
	if eg != 0 {
		em = gB
		en = jN
		eo = gC
		ep = jO
		eq = cc
		er = gD
		es = az
		goto g
	}
	jP = gB
	jQ = gC
	jR = gD
	jS = az
	goto o
bZ:
	bb = gw
	goto b0
n:
	ei = int32(*(*int16)(unsafe.Add(a, uint32(c+24))))
	j9 = *(*float64)(unsafe.Add(a, _consts[81]))
	if base.F64_eq(j9, float64(0)) != 0 {
		goto cb
	}
	if aw == 0 {
		goto cc
	}
	ka = base.F64_div(base.F64_convert_i32_u(az), base.F64_mul(base.F64_sub(float64(1), j9), ex))
	kb = *(*float64)(unsafe.Add(a, _consts[82]))
	if base.F64_gt(ka, kb) != 0 {
		goto cd
	}
	gW = ka
ce:
	jI = base.F64_lt(gW, float64(1))
	if jI != 0 {
		goto cf
	}
	kc = gW
cg:
	gy = jI
	bc = base.I32_trunc_sat_f64_u(base.F64_mul(kc, ex))
p:
	gz = *(*int32)(unsafe.Add(a, _consts[83]))
	if gz != 0 {
		goto ch
	}
	jK = gy
	gA = bc
	jL = gz
ci:
	if aw == gA {
		goto cj
	}
	jM = gA - aw
ck:
	*(*int32)(unsafe.Add(a, uint32(c+548))) = ei * jM
	jP = jK
	jQ = ei
	jR = a9
	jS = jL
	goto o
cb:
	of = *(*float64)(unsafe.Add(a, _consts[82]))
	gy = eh
	bc = base.I32_trunc_sat_f64_u(base.F64_mul(of, ex))
	goto p
cc:
	if c == gm {
		goto cl
	}
	jH = 18697468
cm:
	m3 = *(*int32)(unsafe.Add(a, uint32(jH)))
	m4 = base.I32_div_u_s(m3, ei)
	gy = eh
	bc = m4
	goto p
cl:
	jH = 18697464
	goto cm
cd:
	gW = kb
	goto ce
cf:
	kc = float64(1.1)
	goto cg
ch:
	m5 = base.I32_div_u_s(gz, ei)
	ej = aw + m5
	m6 = base.B2i32(uint32(bc) < uint32(ej))
	if uint32(bc) < uint32(ej) {
		goto cn
	}
	jJ = ej
co:
	jK = m6
	gA = jJ
	jL = ej
	goto ci
cn:
	jJ = bc
	goto co
cj:
	jM = 1
	goto ck
b9:
	jT = ek
	goto ca
b1:
	gE = c + 784
	nc = *(*int32)(unsafe.Add(a, uint32(gE)))
	jU = nc | 4
	*(*int32)(unsafe.Add(a, uint32(gE))) = jU
	jV = jU
	jW = gE
	goto b2
b3:
	gF = c + 784
	nf = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = nf | 2
	jX = gF
	goto b4
U:
	m.StepsLeft = b - 1
	Fn6658(m, ce)
	a = m.M
	b = m.StepsLeft
	nh = m.G1
	if nh == 1 {
		P = ce
		Q = gG
		R = gH
		S = gI
		T = gJ
		U = gK
		V = gL
		W = gM
		X = gN
		Y = aR
		Z = gO
		aa = aS
		ab = aT
		ac = gP
		ad = aV
		ae = aW
		af = aX
		ag = aY
		ah = aZ
		ai = a0
		aj = a1
		ak = a2
		al = a3
		am = a4
		an = a5
		ao = a6
		ap = a7
		aq = a8
		ar = 7
		goto a
	}
	goto V
W:
	jY = ce
	goto X
Y:
	jZ = ni
	goto Z
aa:
	nl = m.G1
	if base.B2i32(nl == 0)|base.B2i32(aU == 8) != 0 {
		goto cp
	}
cq:
	goto ab
cp:
	et = 0
	nm = m.G1
	if nm == 2 {
		goto cr
	}
	cf = 33554432
	j0 = et
	j1 = et
	j2 = et
cs:
	nv = m.G1
	if nv == 2 {
		goto ct
	}
	j3 = et
cu:
	nC = m.G1
	if nC == 0 {
		goto cv
	}
	i = j0
	gR = j1
	gS = j2
cw:
	nH = m.G1
	if nH == 0 {
		goto cx
	}
	gU = cf
	gV = gS
cy:
	nL = m.G1
	j6 = 0
	if base.B2i32(nL == j6)|base.B2i32(j3 == j6) != 0 {
		goto cz
	}
e:
	nN = m.G1
	if nN == 0 {
		goto cA
	}
q:
	nY = m.G1
	if nY == 1 {
		P = ce
		Q = gG
		R = gH
		S = gI
		T = gJ
		U = gK
		V = gL
		W = gM
		X = gN
		Y = aR
		Z = gO
		aa = aS
		ab = aT
		ac = gP
		ad = aV
		ae = aW
		af = aX
		ag = aY
		ah = aZ
		ai = a0
		aj = a1
		ak = a2
		al = a3
		am = a4
		an = a5
		ao = a6
		ap = a7
		aq = a8
		ar = 8
		goto a
	}
	goto cq
cr:
	nn = m.G2
	no = m.G2
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(nn))) = np - 16
	nq = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(nq)))
	nr = *(*int32)(unsafe.Add(a, uint32(eu)))
	ns = *(*int32)(unsafe.Add(a, uint32(eu)+4))
	nt = *(*int32)(unsafe.Add(a, uint32(eu)+8))
	nu = *(*int32)(unsafe.Add(a, uint32(eu)+12))
	cf = nr
	j0 = ns
	j1 = nu
	j2 = nt
	goto cs
cB:
	nP = m.G2
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	*(*int32)(unsafe.Add(a, uint32(nQ))) = j7
	nR = m.G2
	nS = m.G2
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	*(*int32)(unsafe.Add(a, uint32(nR))) = nT + 4
	nU = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(nU)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = gU
	*(*int32)(unsafe.Add(a, uint32(ew)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(ew)+8)) = gV
	*(*int32)(unsafe.Add(a, uint32(ew)+12)) = gR
	nV = m.G2
	nW = m.G2
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	*(*int32)(unsafe.Add(a, uint32(nV))) = nX + 16
	goto q
ct:
	nw = m.G2
	nx = m.G2
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	*(*int32)(unsafe.Add(a, uint32(nw))) = ny - 4
	nz = m.G2
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	j3 = nB
	goto cu
cv:
	nD = m.G0
	cg = nD - 48
	m.G0 = cg
	gQ = 0
	*(*int32)(unsafe.Add(a, uint32(cg)+4)) = gQ
	nE = *(*int32)(unsafe.Add(a, _consts[69]))
	if nE == gQ {
		goto cC
	}
	j4 = gQ
cD:
	nG = *(*int32)(unsafe.Add(a, _consts[84]))
	i = cg
	gR = j4
	gS = base.B2i32(nG&cf == 0)
	goto cw
cC:
	m.StepsLeft = b - 1
	Fn9055(m, cg+4)
	a = m.M
	b = m.StepsLeft
	nF = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	j4 = nF
	goto cD
cx:
	if gS != 0 {
		goto e
	}
	ev = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ev
	gT = *(*int32)(unsafe.Add(a, uint32(ev+8)))
	if gT == 0 {
		goto e
	}
	nI = *(*int32)(unsafe.Add(a, uint32(ev+28)))
	j5 = *(*int32)(unsafe.Add(a, uint32(nI+16)))
	nJ = *(*int32)(unsafe.Add(a, uint32(j5+524)))
	if nJ&cf == 0 {
		goto e
	}
	nK = *(*int32)(unsafe.Add(a, uint32(gT+12)))
	j8 = 0
	*(*int64)(unsafe.Add(a, uint32(i)+20)) = j8
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = nK
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = gT
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ev
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = cf
	*(*int64)(unsafe.Add(a, uint32(i)+28)) = j8
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = 10
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = 0
	gU = i + 4
	gV = j5 + 520
	goto cy
cz:
	j7 = 0
	m.StepsLeft = b - 1
	Fn9069(m, gU, gV, j7)
	a = m.M
	b = m.StepsLeft
	nM = m.G1
	if nM == 1 {
		goto cB
	}
	goto e
cA:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = gR
	nO = *(*int32)(unsafe.Add(a, _consts[69]))
	if nO == 0 {
		goto cE
	}
cF:
	m.G0 = i + 48
	goto q
cE:
	m.StepsLeft = b - 1
	Fn9056(m, i+4)
	a = m.M
	b = m.StepsLeft
	goto cF
}
func Fn6679(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, gX, gY, gZ, g0, g1, g, g2, g3, g4, g5, g6, g7, g8, g9, ha int32
	var hb, hc, hd, he, hf, hg, al, am, aF, aW, aX, aY, d1, d2, bW, aZ int32
	var bX, bY, a0, a1, a2, hh, hi, hj, hk, hl, hm, hn, a3, ho, hp, d3 int32
	var hq, bZ, hr, d4, d5, d6, d7, hs, b0, ht, i, a4, hu, d8, d9, ea int32
	var a5, hv, b1, b2, eb, ec, b3, a6, b4, b5, b6, hw, ed, ee, ef, eg int32
	var L, U, V, ac, ad, eh, N, ei, d, ae, af, R, W, X, Y, ej int32
	var hx, ek, hy, el, em, hz, b7, hA, b8, a7, ag, hB, a8, hC, en, aG int32
	var hD, hE, hF, hG, hH, a9, hI, hJ, hK, hL, ba, eo, ep, eq, hM, hN int32
	var hO, hP, hQ, hR, hS, er, hT, hU, b9, es, et, eu, ev, ew, hV, bb int32
	var hW, ex, bc, ey, bd, hX, ez, hY, eA, eB, eC, eD, eE, hZ, ca, cb int32
	var h0, eF, h1, h2, h3, h4, h5, h6, h7, h8, be, h9, ia, ib, ic, eG int32
	var id, ie, eH, ig, eI, eJ, bf, ih, eK, ii, eL, eM, bg, cc, eN, ij int32
	var cd, ik, il, im, in, io, ip, ce, iq, ir, is, it, iu, ah, eO, cf int32
	var bh, bi, iv, iw, eP, ix, cg, iy, an, ch, iz, bj, iA, iB, iC, iD int32
	var iE, eQ, iF, iG, eR, eS, iH, iI, iJ, iK, iL, iM, iN, eT, iO, eU int32
	var eV, eW, aH, bk, iP, ci, bl, cj, eX, eY, iQ, iR, iS, iT, iU, eZ int32
	var iV, iW, iX, iY, e0, iZ, i0, e1, i1, i2, e2, ck, i3, i4, i5, i6 int32
	var i7, i8, i9, e3, ja, jb, jc, e4, jd, cl, e5, je, e6, O, k, j int32
	var e, c, cm, f, E, P, F, G, H, I, l, Z, jf, jg, bm, jh int32
	var ji, cn, jj, e7, jk, ao, jl, e8, jm, e9, fa, co, cp, bn, bo, bp int32
	var jn, jo, jp, cq, jq, fb, fc, fd, jr, fe, ff, bq, fg, fh, cr, cs int32
	var fi, fj, fk, fl, fm, ap, js, jt, br, ju, jv, bs, aq, fn, ar, fo int32
	var jw, fp, fq, ai, bt, aI, bu, aJ, aa, jx, bv, jy, fr, jz, jA, jB int32
	var jC, jD, bw, jE, jF, jG, jH, ct, cu, aK, fs, jI, jJ, jK, jL, jM int32
	var jN, jO, ft, jP, jQ, cv, cw, jR, fu, jS, jT, fv, jU, jV, jW, jX int32
	var jY, jZ, j0, bx, j1, j2, j3, fw, j4, fx, j5, fy, fz, as, j6, by int32
	var j7, bz, bA, fA, fB, fC, fD, aL, bB, fE, j8, j9, ka, kb, cx, fF int32
	var bC, bD, bE, kc, fG, kd, ke, kf, kg, kh, bF, ki, kj, kk, kl, cy int32
	var cz, aM, fH, km, kn, ko, kp, kq, kr, ks, fI, kt, ku, cA, cB, kv int32
	var fJ, kw, kx, fK, ky, kz, kA, kB, kC, kD, kE, bG, kF, kG, kH, fL int32
	var kI, cC, kJ, fM, cD, fN, fO, fP, cE, cF, cG, fQ, cH, cI, kK, kL int32
	var fR, fS, cJ, bH, aN, cK, bI, S, bJ, kM, kN, bK, kO, fT, bL, bM int32
	var kP, cL, kQ, kR, kS, kT, kU, at, kV, kW, kX, kY, kZ, k0, cM, cN int32
	var cO, bN, fU, fV, k1, k2, k3, k4, k5, k6, k7, fW, k8, k9, cP, fX int32
	var cQ, cR, la, fY, lb, lc, fZ, ld, le, lf, lg, lh, li, lj, au, lk int32
	var ll, lm, f0, ln, f1, f2, cS, lo, lp, f3, lq, cT, cU, lr, aO, ls int32
	var lt, lu, lv, lw, aP, lx, ly, lz, lA, lB, T, bO, f4, f5, f6, lC int32
	var lD, lE, lF, lG, lH, lI, f7, lJ, cV, f8, lK, lL, lM, f9, ga, gb int32
	var gc, cW, bP, cX, cY, gd, lN, cZ, lO, lP, bQ, lQ, ge, lR, lS, gf int32
	var lT, lU, lV, lW, lX, lY, lZ, l5, l6, aQ, l7, l8, l9, gg, ma, gh int32
	var av, aw, ax, ay, aj, az, aA, aB, mb, aC, aD, aE, aR, gi, gj, ak int32
	var ab, mc, gk, gl, c0, c1, bR, md, me, mf, bS, mg, bT, c2, gm, gn int32
	var c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di int32
	var mh, mi, mj, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv int32
	var dw, dx, dy, mk, ml, mm, dz, dA, dB, dC, dD, bU, dE, dF, dG, dH int32
	var dI, dJ, dK, dL, dM, dN, mn, dO, mo, mp, mq, mr, ms, gp, mt, mu int32
	var aS, gq, mv, mw, mx, my, mz, mA, mB, dP, mC, mD, gr, aT, gs, mE int32
	var mF, gt, mG, mH, mI, mJ, dQ, mK, gu, mL, mM, gv, gw, mN, mO, mP int32
	var mQ, mR, mS, gx, mT, mU, mV, mW, mX, gy, gz, gA, gB, gC, dR, gD int32
	var gE, gF, gG, gH, gI, gJ, gK, gL, gM, mY, dS, mZ, m0, m1, m2, m3 int32
	var gN, m4, m5, aU, gO, m6, m7, m8, m9, na, nb, nc, dT, nd, ne, gP int32
	var aV, gQ, nf, ng, gR, nh, ni, nj, nk, dU, nl, gS, nm, nn, gT, gU int32
	var no, np, nq, nr, ns, nt, gV, nu, nv, nw, nx, ny, n, o, p, q int32
	var r, s, t, u, v, w, x, y, z, A, B, C, nz, nA, nB, nC int32
	var nD, nE, h, nF, nG, nH int32
	var nI, bV, dV, dW, nJ, Q, nK, nL, J, dX, dY, dZ, d0, gW, D int64
	K = 0
	gX = m.G1
	if gX == 2 {
		goto v
	}
	al = l0
	am = l1
	aF = l2
	aW = l3
	aX = l4
	aY = K
	d1 = K
	d2 = K
	bW = K
	aZ = K
	bX = K
	bY = K
	a0 = K
	a1 = K
	a2 = K
	bV = 0
w:
	hh = m.G1
	if hh == 2 {
		goto x
	}
	a3 = K
y:
	ho = m.G1
	if ho == 0 {
		goto z
	}
	i = d1
	a4 = d2
A:
	hu = m.G1
	if hu == 0 {
		goto B
	}
	b3 = aY
	a6 = a4
	b4 = bW
	b5 = bX
	b6 = bY
C:
	hw = m.G1
	if hw == 0 {
		goto D
	}
	ed = a6
	ee = aZ
	ef = a0
	eg = a1
E:
	L = al
	U = am
	V = aF
	ac = aW
	ad = aX
	eh = b3
	N = i
	ei = ed
	d = b4
	ae = a3
	af = ee
	R = b5
	W = b6
	X = ef
	Y = eg
	ej = a2
	dW = bV
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hx = m.G1
	if hx == 0 {
		goto G
	}
	b8 = eh
	a7 = ei
	ag = ej
H:
	hB = m.G1
	if hB == 0 {
		goto I
	}
	a8 = a7
J:
	hC = m.G1
	en = 0
	if base.B2i32(hC == en)|base.B2i32(ae == en) != 0 {
		goto K
	}
L:
	eG = a8
M:
	id = m.G1
	if id == 0 {
		goto N
	}
	Q = dW
O:
	ie = m.G1
	if ie == 0 {
		goto P
	}
	bh = b8
	bi = eG
Q:
	iv = m.G1
	if base.B2i32(iv == 0)|base.B2i32(ae == 1) != 0 {
		goto R
	}
	cg = bi
S:
	iy = m.G1
	if iy == 0 {
		O = U
		k = V
		j = ac
		e = ad
		c = N
		cm = cg
		f = d
		E = ae
		P = af
		F = R
		G = W
		H = X
		I = Y
		l = ag
		J = Q
		Z = 1
		goto d
	}
	an = bh
	ch = cg
T:
	iz = m.G1
	if base.B2i32(iz == 0)|base.B2i32(ae == 2) != 0 {
		goto U
	}
	cl = ch
V:
	if cl != 0 {
		goto W
	}
	e5 = 3
X:
	je = m.G1
	if je != 0 {
		goto Y
	}
	e6 = e5
Z:
	O = U
	k = V
	j = ac
	e = ad
	c = N
	cm = cl
	f = d
	E = ae
	P = af
	F = R
	G = W
	H = X
	I = Y
	l = ag
	J = Q
	Z = e6
d:
	jf = m.G1
	if jf == 0 {
		goto aa
	}
	ao = cm
ab:
	jl = m.G1
	if ao != 0 {
		goto ac
	}
	e8 = 1
ad:
	if e8 != 0 {
		goto ae
	}
	aC = L
	aD = O
	aE = k
	aR = j
	gi = Z
	gj = ao
	ak = f
	ab = P
af:
	mc = m.G1
	if mc == 0 {
		goto ag
	}
	c1 = gi
	bR = gj
ah:
	md = m.G1
	if base.B2i32(md == 0)|base.B2i32(E == 8) != 0 {
		goto ai
	}
	bS = bR
aj:
	mg = m.G1
	if mg == 0 {
		goto ak
	}
	gm = c1
	gn = ak
al:
	c3 = aC
	c4 = aD
	c5 = aE
	c6 = aR
	c7 = e
	c8 = gm
	c9 = c
	da = bS
	db = gn
	dc = E
	dd = ab
	de = F
	df = G
	dg = H
	dh = I
	di = l
	dY = J
am:
	mh = m.G1
	if base.B2i32(mh == 0)|base.B2i32(dc == 9) != 0 {
		goto an
	}
ao:
	mj = m.G1
	if mj == 0 {
		goto ap
	}
	dj = c3
	dk = c4
	dl = c5
	dm = c6
	dn = c7
	do = c8
	dp = c9
	dq = da
	dr = db
	ds = dc
	dt = dd
	du = de
	dv = df
	dw = dg
	dx = dh
	dy = di
	dZ = dY
aq:
	mk = m.G1
	if base.B2i32(mk == 0)|base.B2i32(ds == 10) != 0 {
		goto ar
	}
as:
	mm = m.G1
	if mm == 0 {
		goto at
	}
	dz = dj
	dA = dk
	dB = dl
	dC = dm
	dD = dn
	bU = do
	dE = dp
	dF = dq
	dG = dr
	dH = ds
	dI = dt
	dJ = du
	dK = dv
	dL = dw
	dM = dx
	dN = dy
	d0 = dZ
au:
	mn = m.G1
	if base.B2i32(mn == 0)|base.B2i32(dH == 11) != 0 {
		goto av
	}
aw:
	mX = m.G1
	if mX == 0 {
		goto ax
	}
	gy = dz
	gz = dA
	gA = dB
	gB = dC
	gC = dD
	dR = bU
	gD = dE
	gE = dF
	gF = dG
	gG = dH
	gH = dI
	gI = dJ
	gJ = dK
	gK = dL
	gL = dM
	gM = dN
	gW = d0
ay:
	mY = m.G1
	if base.B2i32(mY == 0)|base.B2i32(gG == 12) != 0 {
		goto az
	}
aA:
	ny = m.G1
	if ny == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 - 68
	g1 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(g1)))
	g2 = *(*int32)(unsafe.Add(a, uint32(g)))
	g3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	g4 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	g5 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	g6 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	g7 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	g8 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	g9 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	ha = *(*int32)(unsafe.Add(a, uint32(g)+36))
	nI = *(*int64)(unsafe.Add(a, uint32(g)+40))
	hb = *(*int32)(unsafe.Add(a, uint32(g)+48))
	hc = *(*int32)(unsafe.Add(a, uint32(g)+52))
	hd = *(*int32)(unsafe.Add(a, uint32(g)+56))
	he = *(*int32)(unsafe.Add(a, uint32(g)+60))
	hf = *(*int32)(unsafe.Add(a, uint32(g)+64))
	hg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	al = g2
	am = hg
	aF = g3
	aW = g4
	aX = g5
	aY = g6
	d1 = g7
	d2 = g8
	bW = g9
	aZ = ha
	bX = hb
	bY = hc
	a0 = hd
	a1 = he
	a2 = hf
	bV = nI
	goto w
a:
	nz = m.G2
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	*(*int32)(unsafe.Add(a, uint32(nA))) = C
	nB = m.G2
	nC = m.G2
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	*(*int32)(unsafe.Add(a, uint32(nB))) = nD + 4
	nE = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(nE)))
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = w
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = B
	nF = m.G2
	nG = m.G2
	nH = *(*int32)(unsafe.Add(a, uint32(nG)))
	*(*int32)(unsafe.Add(a, uint32(nF))) = nH + 68
	m.StepsLeft = b
	return 0
x:
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk - 4
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	a3 = hn
	goto y
z:
	hp = m.G0
	d3 = hp - 80
	m.G0 = d3
	hq = m.G0
	bZ = hq - 16
	m.G0 = bZ
	hr = *(*int32)(unsafe.Add(a, _consts[70]))
	d4 = *(*int32)(unsafe.Add(a, _consts[69]))
	if d4 != 0 {
		b0 = d4
		goto e
	}
	d5 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bZ)+12)) = d5
	d6 = 0
	d7 = *(*int32)(unsafe.Add(a, uint32(d5+28)))
	if d7 == d6 {
		b0 = d6
		goto e
	}
	hs = *(*int32)(unsafe.Add(a, uint32(d7+12)))
	b0 = hs
e:
	ht = *(*int32)(unsafe.Add(a, uint32(hr+44)))
	m.G0 = bZ + 16
	i = d3
	a4 = base.B2i32(ht == b0)
	goto A
B:
	if a4 != 0 {
		dj = al
		dk = am
		dl = aF
		dm = aW
		dn = aX
		do = aY
		dp = i
		dq = a4
		dr = bW
		ds = a3
		dt = aZ
		du = bX
		dv = bY
		dw = a0
		dx = a1
		dy = a2
		dZ = bV
		goto aq
	}
	d8 = *(*int32)(unsafe.Add(a, _consts[69]))
	if d8 != 0 {
		b1 = aY
		b2 = d8
		goto f
	}
	d9 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = d9
	ea = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(d9+28)))
	if a5 == ea {
		b1 = a5
		b2 = ea
		goto f
	}
	hv = *(*int32)(unsafe.Add(a, uint32(a5+12)))
	b1 = a5
	b2 = hv
f:
	eb = 1
	dV = 0
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = dV
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = 10
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = aF
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = am
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = al
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = dV
	*(*int64)(unsafe.Add(a, uint32(i)+56)) = dV
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = 2
	m.StepsLeft = b - 1
	ec = Fn9835(m, eb, 64)
	a = m.M
	b = m.StepsLeft
	b3 = b1
	a6 = base.B2i32(ec == 0)
	b4 = ec
	b5 = b2
	b6 = eb
	goto C
D:
	if a6 != 0 {
		c3 = al
		c4 = am
		c5 = aF
		c6 = aW
		c7 = aX
		c8 = b3
		c9 = i
		da = a6
		db = b4
		dc = a3
		dd = aZ
		de = b5
		df = b6
		dg = a0
		dh = a1
		di = a2
		dY = bV
		goto am
	}
	ed = i + 24
	ee = i + 40
	ef = al + 80
	eg = am + 8
	goto E
G:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = 10
	ek = 0
	*(*int32)(unsafe.Add(a, uint32(d+60))) = ek
	hy = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(d+32))) = hy
	el = 4
	em = d + el
	hz = 18697600
	*(*int32)(unsafe.Add(a, uint32(em))) = hz
	b7 = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, uint32(d))) = b7
	*(*int32)(unsafe.Add(a, _consts[85])) = d
	*(*int32)(unsafe.Add(a, uint32(b7+el))) = d
	*(*int32)(unsafe.Add(a, uint32(d+24))) = V
	*(*int32)(unsafe.Add(a, uint32(d+20))) = U
	*(*int32)(unsafe.Add(a, uint32(d+16))) = L
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = ek
	hA = *(*int32)(unsafe.Add(a, _consts[69]))
	b8 = b7
	a7 = hA
	ag = em
	goto H
I:
	if a7 != 0 {
		eG = a7
		goto M
	}
	a8 = N + 68
	goto J
K:
	aG = 0
	hD = m.G1
	if hD == 2 {
		goto aC
	}
	ba = a8
	eo = aG
	ep = aG
	eq = aG
aD:
	hM = m.G1
	if hM == 2 {
		goto aE
	}
	er = aG
aF:
	hT = m.G1
	if hT == 0 {
		goto aG
	}
	ex = aG
	bc = eo
	ey = ep
	bd = eq
aH:
	hX = m.G1
	if hX == 0 {
		goto aI
	}
	cb = ey
aJ:
	h0 = m.G1
	eF = 0
	if base.B2i32(h0 == eF)|base.B2i32(er == eF) != 0 {
		goto aK
	}
g:
	h2 = m.G1
	if h2 == 0 {
		goto aL
	}
h:
	ic = m.G1
	if ic == 1 {
		n = L
		o = U
		p = V
		q = ac
		r = ad
		s = b8
		t = N
		u = a8
		v = d
		w = af
		x = R
		y = W
		z = X
		A = Y
		B = ag
		D = dW
		C = 0
		goto a
	}
	goto L
aC:
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG - 16
	hH = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(hH)))
	hI = *(*int32)(unsafe.Add(a, uint32(a9)))
	hJ = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	hK = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	hL = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	ba = hI
	eo = hL
	ep = hJ
	eq = hK
	goto aD
aM:
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = 0
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 + 4
	h8 = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(be))) = ba
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = cb
	*(*int32)(unsafe.Add(a, uint32(be)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = bc
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib + 16
	goto h
aE:
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP - 4
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	er = hS
	goto aF
aG:
	hU = m.G0
	b9 = hU - 16
	m.G0 = b9
	es = *(*int32)(unsafe.Add(a, _consts[70]))
	et = *(*int32)(unsafe.Add(a, _consts[69]))
	if et != 0 {
		bb = et
		goto i
	}
	eu = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b9)+8)) = eu
	ev = 0
	ew = *(*int32)(unsafe.Add(a, uint32(eu+28)))
	if ew == ev {
		bb = ev
		goto i
	}
	hV = *(*int32)(unsafe.Add(a, uint32(ew+12)))
	bb = hV
i:
	hW = *(*int32)(unsafe.Add(a, uint32(es+44)))
	ex = base.B2i32(bb != hW)
	bc = b9
	ey = bb
	bd = es
	goto aH
aI:
	if ex == 0 {
		goto aN
	}
	eB = *(*int32)(unsafe.Add(a, _consts[69]))
	if eB != 0 {
		ca = eB
		goto j
	}
	eC = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = eC
	eD = 0
	eE = *(*int32)(unsafe.Add(a, uint32(eC+28)))
	if eE == eD {
		ca = eD
		goto j
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(eE+12)))
	ca = hZ
j:
	cb = ca
	goto aJ
aN:
	ez = bd + 48
	hY = *(*int32)(unsafe.Add(a, uint32(ez)))
	eA = hY + 1
	*(*int32)(unsafe.Add(a, uint32(ez))) = eA
	*(*int32)(unsafe.Add(a, uint32(ba))) = eA
	goto g
aK:
	m.StepsLeft = b - 1
	Fn9054(m, cb, bd, ba)
	a = m.M
	b = m.StepsLeft
	h1 = m.G1
	if h1 == 1 {
		goto aM
	}
	goto g
aL:
	m.G0 = bc + 16
	goto h
N:
	nJ = *(*int64)(unsafe.Add(a, uint32(X)))
	Q = nJ
	goto O
P:
	if W == 0 {
		goto aO
	}
	ih = *(*int32)(unsafe.Add(a, uint32(L)))
	if ih&8223 != 8194 {
		goto k
	}
	eK = *(*int32)(unsafe.Add(a, _consts[70]))
	if Q == 0 {
		goto aP
	}
	eL = eK + 8
	eM = eL
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = *(*int32)(unsafe.Add(a, uint32(eM)))
	if bg == eL {
		goto aR
	}
	nL = *(*int64)(unsafe.Add(a, uint32(bg-260)))
	if nL != Q {
		eM = bg
		goto aQ
	}
	cc = bg - 268
aS:
	if cc != 0 {
		ah = cc
		goto c
	}
aR:
	eN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if eN == 0 {
		goto k
	}
	ij = m.G0
	cd = ij - 16
	m.G0 = cd
	ik = *(*int32)(unsafe.Add(a, _consts[69]))
	if ik == 0 {
		goto aT
	}
aU:
	im = *(*int32)(unsafe.Add(a, uint32(eN&-65536)))
	in = *(*int32)(unsafe.Add(a, uint32(im+36)))
	io = *(*int32)(unsafe.Add(a, uint32(in+1404)))
	m.G0 = cd + 16
	ah = io
c:
	eO = 0
	cf = base.B2i32(ah != R)
	if cf == eO {
		O = U
		k = V
		j = ac
		e = ad
		c = N
		cm = cf
		f = d
		E = ae
		P = af
		F = R
		G = W
		H = X
		I = Y
		l = ag
		J = Q
		Z = eO
		goto d
	}
	if ah != 0 {
		an = ah
		ch = cf
		goto T
	}
aV:
	bh = N + 24
	bi = N + 20
	goto Q
aO:
	eH = *(*int32)(unsafe.Add(a, _consts[70]))
	if Q == 0 {
		goto aW
	}
	eI = eH + 8
	eJ = eI
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if bf == eI {
		goto aV
	}
	nK = *(*int64)(unsafe.Add(a, uint32(bf-260)))
	if nK != Q {
		eJ = bf
		goto aX
	}
	ah = bf - 268
	goto c
aW:
	ig = *(*int32)(unsafe.Add(a, uint32(eH+32)))
	ah = ig
	goto c
k:
	ip = m.G0
	ce = ip - 16
	m.G0 = ce
	iq = *(*int32)(unsafe.Add(a, _consts[69]))
	if iq == 0 {
		goto aY
	}
aZ:
	is = *(*int32)(unsafe.Add(a, uint32(L&-65536)))
	it = *(*int32)(unsafe.Add(a, uint32(is+36)))
	iu = *(*int32)(unsafe.Add(a, uint32(it+1404)))
	m.G0 = ce + 16
	ah = iu
	goto c
aP:
	ii = *(*int32)(unsafe.Add(a, uint32(eK+32)))
	cc = ii
	goto aS
aT:
	il = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(cd)+12)) = il
	goto aU
aY:
	ir = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ce)+12)) = ir
	goto aZ
R:
	m.StepsLeft = b - 1
	iw = Fn4117(m, 3687, bh, bi)
	a = m.M
	b = m.StepsLeft
	eP = 1
	ix = m.G1
	if ix == eP {
		n = L
		o = U
		p = V
		q = ac
		r = ad
		s = bh
		t = N
		u = bi
		v = d
		w = af
		x = R
		y = W
		z = X
		A = Y
		B = ag
		D = Q
		C = eP
		goto a
	}
	cg = iw
	goto S
U:
	bj = 0
	iA = m.G1
	if iA == 2 {
		goto a0
	}
	eR = bj
	eS = bj
a1:
	iH = m.G1
	if iH == 2 {
		goto a2
	}
	eT = bj
a3:
	iO = m.G1
	if iO == 0 {
		goto a4
	}
	eW = bj
	aH = eR
	bk = eS
a5:
	iP = m.G1
	if iP == 0 {
		goto a6
	}
a7:
	i0 = m.G1
	e1 = 0
	if base.B2i32(i0 == e1)|base.B2i32(eT == e1) != 0 {
		goto a8
	}
a9:
	i2 = m.G1
	if i2 != 0 {
		goto ba
	}
	e2 = 1
bb:
	ck = e2
l:
	i3 = m.G1
	if i3 == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	jd = m.G1
	if jd == 1 {
		n = L
		o = U
		p = V
		q = ac
		r = ad
		s = an
		t = N
		u = ch
		v = d
		w = af
		x = R
		y = W
		z = X
		A = Y
		B = ag
		D = Q
		C = 2
		goto a
	}
	cl = e4
	goto V
a0:
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD - 8
	iE = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(iE)))
	iF = *(*int32)(unsafe.Add(a, uint32(eQ)))
	iG = *(*int32)(unsafe.Add(a, uint32(eQ)+4))
	eR = iF
	eS = iG
	goto a1
bd:
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = 0
	i6 = m.G2
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = i8 + 4
	i9 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = aH
	*(*int32)(unsafe.Add(a, uint32(e3)+4)) = bk
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc + 8
	e4 = 0
	goto m
a2:
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK - 4
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	eT = iN
	goto a3
a4:
	eU = 0
	eV = *(*int32)(unsafe.Add(a, uint32(an+232)))
	eW = base.B2i32(eV == eU)
	aH = eU
	bk = eV
	goto a5
a6:
	if eW != 0 {
		ck = aH
		goto l
	}
	ci = an + 248
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = *(*int32)(unsafe.Add(a, uint32(ci)))
	if bl == 1 {
		ck = aH
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d+8))) = bl
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	if cj == bl {
		goto bf
	}
	eX = cj
bg:
	*(*int32)(unsafe.Add(a, uint32(ci))) = eX
	if bl != cj {
		goto be
	}
	eY = *(*int32)(unsafe.Add(a, _consts[0]))
	if eY != 0 {
		goto bh
	}
bi:
	iT = *(*int32)(unsafe.Add(a, _consts[86]))
	iU = *(*int32)(unsafe.Add(a, uint32(an)))
	m.StepsLeft = b - 1
	Fn9108(m, iT, iU)
	a = m.M
	b = m.StepsLeft
	eZ = *(*int32)(unsafe.Add(a, _consts[0]))
	if eZ != 0 {
		goto bj
	}
bk:
	iY = *(*int32)(unsafe.Add(a, uint32(bk+24)))
	e0 = iY + 16
	iZ = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = iZ | 4
	goto a7
bf:
	eX = d
	goto bg
bh:
	iQ = *(*int32)(unsafe.Add(a, uint32(eY+28)))
	iR = *(*int32)(unsafe.Add(a, uint32(iQ+12)))
	iS = 1
	*(*uint8)(unsafe.Add(a, uint32(iR+320))) = uint8(iS)
	goto bi
bj:
	iV = *(*int32)(unsafe.Add(a, uint32(eZ+28)))
	iW = *(*int32)(unsafe.Add(a, uint32(iV+12)))
	iX = 0
	*(*uint8)(unsafe.Add(a, uint32(iW+320))) = uint8(iX)
	goto bk
a8:
	m.StepsLeft = b - 1
	Fn8051(m, bk)
	a = m.M
	b = m.StepsLeft
	i1 = m.G1
	if i1 == 1 {
		goto bd
	}
	goto a9
ba:
	e2 = aH
	goto bb
bc:
	e4 = ck
	goto m
W:
	e5 = 2
	goto X
Y:
	e6 = an
	goto Z
aa:
	jg = *(*int32)(unsafe.Add(a, _consts[69]))
	if jg == 0 {
		goto bl
	}
bm:
	ao = base.B2i32(Z == 3)
	goto ab
bl:
	bm = *(*int32)(unsafe.Add(a, _consts[70]))
	jh = *(*int32)(unsafe.Add(a, uint32(bm+184)))
	ji = *(*int32)(unsafe.Add(a, uint32(bm+44)))
	if jh == ji {
	}
	cn = bm + 48
	jj = *(*int32)(unsafe.Add(a, uint32(cn)))
	e7 = jj - 1
	*(*int32)(unsafe.Add(a, uint32(cn))) = e7
	*(*int32)(unsafe.Add(a, uint32(c+68))) = e7
	jk = *(*int32)(unsafe.Add(a, uint32(cn)))
	if jk == 0 {
		goto bn
	}
bo:
	goto bm
bn:
	*(*int32)(unsafe.Add(a, uint32(bm+44))) = 0
	goto bo
ac:
	e8 = jl
	goto ad
ae:
	jm = m.G1
	if jm == 0 {
		goto bp
	}
	bn = L
	bo = Z
	bp = ao
bq:
	jn = m.G1
	if base.B2i32(jn == 0)|base.B2i32(E == 3) != 0 {
		goto br
	}
	cq = bn
bs:
	jq = m.G1
	if jq == 0 {
		fl = cq
		fm = bo
		ap = bp
		goto bt
	}
	fb = cq
	fc = bo
	fd = bp
bu:
	jr = m.G1
	if jr == 0 {
		goto bv
	}
	fi = fb
	fj = fc
	fk = fd
bw:
	fl = fi
	fm = fj
	ap = fk
bt:
	js = m.G1
	if js == 0 {
		goto bx
	}
	ai = fl
	bt = O
	aI = fm
	bu = ap
	aJ = f
	aa = P
by:
	jx = m.G1
	if jx == 0 {
		goto bz
	}
	bv = bt
bA:
	jy = m.G1
	if base.B2i32(jy == 0)|base.B2i32(E == 4) != 0 {
		goto bB
	}
	fx = bv
bC:
	j5 = m.G1
	if j5 != 0 {
		goto bD
	}
	fy = ai - 4
bE:
	fz = fx
	as = fy
bF:
	j6 = m.G1
	if j6 != 0 {
		goto bG
	}
	by = base.B2i32(ai <= as)
bH:
	j7 = m.G1
	if j7 == 0 {
		goto bI
	}
	bz = by
	bA = k
	fA = aI
	fB = as
bJ:
	fC = ai
	fD = j
	aL = fA
	bB = fB
	fE = aJ
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j8 = m.G1
	if j8 == 0 {
		goto bL
	}
	bC = fC
	bD = fD
	bE = fE
bM:
	kc = m.G1
	if base.B2i32(kc == 0)|base.B2i32(E == 5) != 0 {
		goto bN
	}
	cC = bC
bO:
	kJ = m.G1
	if kJ == 0 {
		goto bP
	}
	fN = aL
	fO = bB
bQ:
	fP = cC
	cE = bz
	cF = bA
	cG = bD
	fQ = fN
	cH = fO
	cI = bE
bR:
	kK = m.G1
	if kK == 0 {
		goto bS
	}
	fS = fP
	cJ = cE
	bH = cF
	aN = cG
	cK = fQ
	bI = cH
	S = cI
	bJ = aa
bT:
	kM = m.G1
	if kM == 0 {
		goto bU
	}
	bK = fS
bV:
	kO = m.G1
	if kO == 0 {
		goto bW
	}
	bL = bK
	bM = cJ
bX:
	kP = m.G1
	if base.B2i32(kP == 0)|base.B2i32(E == 6) != 0 {
		goto bY
	}
	f1 = bL
bZ:
	f2 = f1
	cS = bM
b0:
	lo = m.G1
	if lo == 0 {
		goto b1
	}
	cT = f2
	cU = cK
b2:
	lr = m.G1
	if base.B2i32(lr == 0)|base.B2i32(E == 7) != 0 {
		goto b3
	}
	gh = cT
b4:
	av = gh
	aw = cS
	ax = bH
	ay = aN
	aj = cU
	az = bI
	aA = S
	aB = bJ
b:
	mb = m.G1
	if mb == 0 {
		goto b5
	}
	aC = av
	aD = aw
	aE = ax
	aR = ay
	gi = aj
	gj = az
	ak = aA
	ab = aB
	goto af
bp:
	switch Z - 1 {
	case 0:
		fb = L
		fc = Z
		fd = ao
		goto bu
	case 1:
		fS = L
		cJ = O
		bH = k
		aN = j
		cK = Z
		bI = ao
		S = f
		bJ = P
		goto bT
	default:
	}
	e9 = 4
	fa = *(*int32)(unsafe.Add(a, uint32(f+e9)))
	co = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = co
	*(*int32)(unsafe.Add(a, uint32(co+e9))) = fa
	cp = *(*int32)(unsafe.Add(a, uint32(f+48)))
	if cp != 0 {
		goto b6
	}
b7:
	m.StepsLeft = b - 1
	Fn9834(m, f)
	a = m.M
	b = m.StepsLeft
	bn = c + 24
	bo = cp
	bp = co
	goto bq
b6:
	m.StepsLeft = b - 1
	Fn9834(m, cp)
	a = m.M
	b = m.StepsLeft
	goto b7
br:
	m.StepsLeft = b - 1
	jo = Fn6614(m, bn)
	a = m.M
	b = m.StepsLeft
	jp = m.G1
	if jp == 1 {
		n = bn
		o = O
		p = k
		q = j
		r = e
		s = bo
		t = c
		u = bp
		v = f
		w = P
		x = F
		y = G
		z = H
		A = I
		B = l
		D = J
		C = 3
		goto a
	}
	cq = jo
	goto bs
bv:
	fe = 4
	ff = *(*int32)(unsafe.Add(a, uint32(f+fe)))
	bq = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = bq
	*(*int32)(unsafe.Add(a, uint32(bq+fe))) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(f+48)))
	fh = 0
	cr = base.B2i32(fg == fh)
	if cr == fh {
		goto b8
	}
b9:
	m.StepsLeft = b - 1
	Fn9834(m, f)
	a = m.M
	b = m.StepsLeft
	cs = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if cs != 0 {
		dz = cr
		dA = O
		dB = k
		dC = j
		dD = e
		bU = cs
		dE = c
		dF = bq
		dG = f
		dH = E
		dI = P
		dJ = F
		dK = G
		dL = H
		dM = I
		dN = l
		d0 = J
		goto au
	}
	fi = cr
	fj = cs
	fk = bq
	goto bw
b8:
	m.StepsLeft = b - 1
	Fn9834(m, fg)
	a = m.M
	b = m.StepsLeft
	goto b9
bx:
	jt = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(j))) = jt
	br = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ju = base.B2i32(e == 0)
	if e == 0 {
		av = ju
		aw = O
		ax = k
		ay = j
		aj = br
		az = ap
		aA = f
		aB = P
		goto b
	}
	jv = base.B2i32(br != 2)
	if br != 2 {
		av = jv
		aw = O
		ax = k
		ay = j
		aj = br
		az = ap
		aA = f
		aB = P
		goto b
	}
	bs = 2
	aq = *(*int32)(unsafe.Add(a, uint32(c)+44))
	fn = base.B2i32(aq == bs)
	if aq == bs {
		av = fn
		aw = O
		ax = k
		ay = j
		aj = bs
		az = ap
		aA = aq
		aB = P
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ar
	if ar == 0 {
		goto ca
	}
	fo = *(*int32)(unsafe.Add(a, uint32(ar)))
	if fo&8192 != 0 {
		goto cb
	}
	jw = *(*int32)(unsafe.Add(a, uint32(ar+12)))
	fp = jw
cc:
	fq = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ai = fp
	bt = base.B2i32(fq < 19)
	aI = fq
	bu = 0
	aJ = aq
	aa = ar
	goto by
ca:
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	av = fn
	aw = O
	ax = k
	ay = j
	aj = bs
	az = ap
	aA = aq
	aB = ar
	goto b
cb:
	fp = int32(uint32(fo)>>15) & 127
	goto cc
bz:
	if bt != 0 {
		fz = bt
		as = bu
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aI - 13
	bv = c + 16
	goto bA
bB:
	fr = 0
	jz = m.G1
	if jz == 2 {
		goto cd
	}
	ct = aJ
	cu = 16955961
	aK = bv
	fs = fr
ce:
	jI = m.G1
	if jI == 2 {
		goto cf
	}
	ft = fr
cg:
	jP = m.G1
	if jP == 0 {
		goto ch
	}
	cw = fs
ci:
	jR = m.G1
	fu = 0
	if base.B2i32(jR == fu)|base.B2i32(ft == fu) != 0 {
		goto cj
	}
	fv = aK
ck:
	jU = m.G1
	if jU == 0 {
		goto cl
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	j4 = m.G1
	if j4 == 1 {
		n = ai
		o = bv
		p = k
		q = j
		r = e
		s = aI
		t = c
		u = bu
		v = aJ
		w = aa
		x = F
		y = G
		z = H
		A = I
		B = l
		D = J
		C = 4
		goto a
	}
	fx = fw
	goto bC
cd:
	jA = m.G2
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jC - 16
	jD = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(jD)))
	jE = *(*int32)(unsafe.Add(a, uint32(bw)))
	jF = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	jG = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	jH = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	ct = jE
	cu = jF
	aK = jG
	fs = jH
	goto ce
cm:
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = 0
	jX = m.G2
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = jZ + 4
	j0 = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = ct
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = cu
	*(*int32)(unsafe.Add(a, uint32(bx)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(bx)+12)) = cw
	j1 = m.G2
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = j3 + 16
	fw = 0
	goto n
cf:
	jJ = m.G2
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = jL - 4
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	ft = jO
	goto cg
ch:
	jQ = m.G0
	cv = jQ - 16
	m.G0 = cv
	*(*int32)(unsafe.Add(a, uint32(cv)+12)) = aK
	cw = cv
	goto ci
cj:
	m.StepsLeft = b - 1
	jS = Fn7409(m, ct, cu, aK)
	a = m.M
	b = m.StepsLeft
	jT = m.G1
	if jT == 1 {
		goto cm
	}
	fv = jS
	goto ck
cl:
	m.G0 = cw + 16
	fw = fv
	goto n
bD:
	fy = bu
	goto bE
bG:
	by = fz
	goto bH
bI:
	if by != 0 {
		fP = ai
		cE = by
		cF = k
		cG = j
		fQ = aI
		cH = as
		cI = aJ
		goto bR
	}
	bz = aa + 12
	bA = aa + 20
	fA = as << 2
	fB = ai - as
	goto bJ
bL:
	j9 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+1)))
	if ka&32 == 0 {
		goto cn
	}
	cx = bz
co:
	fF = *(*int32)(unsafe.Add(a, uint32(aL+cx)))
	*(*int32)(unsafe.Add(a, uint32(c))) = fF
	bC = j9
	bD = fF
	bE = cx
	goto bM
cn:
	kb = *(*int32)(unsafe.Add(a, uint32(bA)))
	cx = kb
	goto co
bN:
	fG = 0
	kd = m.G1
	if kd == 2 {
		goto cp
	}
	cy = bC
	cz = 16995888
	aM = c
	fH = fG
cq:
	km = m.G1
	if km == 2 {
		goto cr
	}
	fI = fG
cs:
	kt = m.G1
	if kt == 0 {
		goto ct
	}
	cB = fH
cu:
	kv = m.G1
	fJ = 0
	if base.B2i32(kv == fJ)|base.B2i32(fI == fJ) != 0 {
		goto cv
	}
	fK = aM
cw:
	ky = m.G1
	if ky == 0 {
		goto cx
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	kI = m.G1
	if kI == 1 {
		n = bC
		o = bz
		p = bA
		q = bD
		r = e
		s = aL
		t = c
		u = bB
		v = bE
		w = aa
		x = F
		y = G
		z = H
		A = I
		B = l
		D = J
		C = 5
		goto a
	}
	cC = fL
	goto bO
cp:
	ke = m.G2
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = kg - 16
	kh = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(kh)))
	ki = *(*int32)(unsafe.Add(a, uint32(bF)))
	kj = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	kk = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	kl = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	cy = ki
	cz = kj
	aM = kk
	fH = kl
	goto cq
cy:
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = 0
	kB = m.G2
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = kD + 4
	kE = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = cy
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = cz
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(bG)+12)) = cB
	kF = m.G2
	kG = m.G2
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	*(*int32)(unsafe.Add(a, uint32(kF))) = kH + 16
	fL = 0
	goto o
cr:
	kn = m.G2
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(kn))) = kp - 4
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	fI = ks
	goto cs
ct:
	ku = m.G0
	cA = ku - 16
	m.G0 = cA
	*(*int32)(unsafe.Add(a, uint32(cA)+12)) = aM
	cB = cA
	goto cu
cv:
	m.StepsLeft = b - 1
	kw = Fn7409(m, cy, cz, aM)
	a = m.M
	b = m.StepsLeft
	kx = m.G1
	if kx == 1 {
		goto cy
	}
	fK = kw
	goto cw
cx:
	m.G0 = cB + 16
	fL = fK
	goto o
bP:
	fM = aL + 4
	cD = bB - 1
	if cD != 0 {
		fC = cC
		fD = bD
		aL = fM
		bB = cD
		fE = bE
		goto bK
	}
	fN = fM
	fO = cD
	goto bQ
bS:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = c + 68
	kL = *(*int32)(unsafe.Add(a, uint32(c)+40))
	fR = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(e))) = fR
	av = fR
	aw = cE
	ax = cF
	ay = cG
	aj = kL
	az = cH
	aA = cI
	aB = aa
	goto b
bU:
	kN = *(*int32)(unsafe.Add(a, uint32(S+60)))
	bK = base.B2i32(kN == 1)
	goto bV
bW:
	if bK != 0 {
		f2 = bK
		cS = cJ
		goto b0
	}
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = S
	fT = c + 68
	bL = fT
	bM = fT
	goto bX
bY:
	cL = 0
	kQ = m.G1
	if kQ == 2 {
		goto cz
	}
	cM = 3718
	cN = bM
	cO = 3719
	bN = bL
	fU = cL
	fV = cL
cA:
	k1 = m.G1
	if k1 == 2 {
		goto cB
	}
	fW = cL
cC:
	k8 = m.G1
	if k8 == 0 {
		goto cD
	}
	cQ = fU
	cR = fV
cE:
	la = m.G1
	fY = 0
	if base.B2i32(la == fY)|base.B2i32(fW == fY) != 0 {
		goto cF
	}
	fZ = bN
cG:
	ld = m.G1
	if ld == 0 {
		goto cH
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ln = m.G1
	if ln == 1 {
		n = bL
		o = bM
		p = bH
		q = aN
		r = e
		s = cK
		t = c
		u = bI
		v = S
		w = bJ
		x = F
		y = G
		z = H
		A = I
		B = l
		D = J
		C = 6
		goto a
	}
	f1 = f0
	goto bZ
cz:
	kR = m.G2
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = kT - 24
	kU = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(kU)))
	kV = *(*int32)(unsafe.Add(a, uint32(at)))
	kW = *(*int32)(unsafe.Add(a, uint32(at)+4))
	kX = *(*int32)(unsafe.Add(a, uint32(at)+8))
	kY = *(*int32)(unsafe.Add(a, uint32(at)+12))
	kZ = *(*int32)(unsafe.Add(a, uint32(at)+16))
	k0 = *(*int32)(unsafe.Add(a, uint32(at)+20))
	cM = kV
	cN = kW
	cO = kX
	bN = kY
	fU = k0
	fV = kZ
	goto cA
cI:
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = 0
	lg = m.G2
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = li + 4
	lj = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(au))) = cM
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = cN
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = cO
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = bN
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = cR
	*(*int32)(unsafe.Add(a, uint32(au)+20)) = cQ
	lk = m.G2
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = lm + 24
	f0 = 0
	goto p
cB:
	k2 = m.G2
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = k4 - 4
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	fW = k7
	goto cC
cD:
	k9 = m.G0
	cP = k9 - 16
	m.G0 = cP
	fX = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(cP)+12)) = fX
	cQ = fX
	cR = cP
	goto cE
cF:
	m.StepsLeft = b - 1
	lb = Fn4118(m, cQ, cM, cN, cO, bN)
	a = m.M
	b = m.StepsLeft
	lc = m.G1
	if lc == 1 {
		goto cI
	}
	fZ = lb
	goto cG
cH:
	m.G0 = cR + 16
	f0 = fZ
	goto p
b1:
	lp = *(*int32)(unsafe.Add(a, uint32(S+12)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = lp
	f3 = S + 28
	lq = *(*int32)(unsafe.Add(a, uint32(f3)))
	cT = f3
	cU = lq
	goto b2
b3:
	aO = 0
	ls = m.G1
	if ls == 2 {
		goto cJ
	}
	T = S
	bO = e
	f4 = aO
	f5 = aO
	f6 = aO
cK:
	lC = m.G1
	if lC == 2 {
		goto cL
	}
	f7 = aO
cM:
	lJ = m.G1
	if lJ == 0 {
		goto cN
	}
	cW = T
	bP = f4
	cX = f5
	cY = f6
	gd = aO
cO:
	lN = m.G1
	if lN == 0 {
		goto cP
	}
	cZ = cW
cQ:
	lO = m.G1
	if lO == 0 {
		goto cR
	}
	bQ = cZ
cS:
	lQ = m.G1
	ge = 0
	if base.B2i32(lQ == ge)|base.B2i32(f7 == ge) != 0 {
		goto cT
	}
	gf = bQ
cU:
	lT = m.G1
	if lT == 0 {
		goto cV
	}
q:
	lU = m.G1
	if lU == 0 {
		goto cW
	}
r:
	lV = m.G1
	if lV == 0 {
		goto cX
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ma = m.G1
	if ma == 1 {
		n = cT
		o = cS
		p = bH
		q = aN
		r = e
		s = cU
		t = c
		u = bI
		v = S
		w = bJ
		x = F
		y = G
		z = H
		A = I
		B = l
		D = J
		C = 7
		goto a
	}
	gh = gg
	goto b4
cJ:
	lt = m.G2
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lt))) = lv - 20
	lw = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(lw)))
	lx = *(*int32)(unsafe.Add(a, uint32(aP)))
	ly = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	lz = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	lA = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	lB = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	T = lx
	bO = lB
	f4 = ly
	f5 = lz
	f6 = lA
	goto cK
cY:
	lW = m.G2
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	*(*int32)(unsafe.Add(a, uint32(lX))) = 0
	lY = m.G2
	lZ = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	*(*int32)(unsafe.Add(a, uint32(lY))) = l5 + 4
	l6 = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bQ
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = bP
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = cX
	*(*int32)(unsafe.Add(a, uint32(aQ)+16)) = cY
	l7 = m.G2
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = l9 + 20
	gg = 0
	goto s
cL:
	lD = m.G2
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(lD))) = lF - 4
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	f7 = lI
	goto cM
cN:
	cV = T + 48
	f8 = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = 0
	lK = *(*int32)(unsafe.Add(a, uint32(T+56)))
	lL = *(*int32)(unsafe.Add(a, uint32(T+52)))
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(T+44))))
	f9 = 4
	ga = *(*int32)(unsafe.Add(a, uint32(T+f9)))
	gb = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gb
	*(*int32)(unsafe.Add(a, uint32(gb+f9))) = ga
	gc = *(*int32)(unsafe.Add(a, uint32(cV)))
	if gc != 0 {
		goto cZ
	}
c0:
	m.StepsLeft = b - 1
	Fn9834(m, T)
	a = m.M
	b = m.StepsLeft
	cW = base.B2i32(f8 == 0)
	bP = f8
	cX = lL
	cY = lM
	gd = lK
	goto cO
cZ:
	m.StepsLeft = b - 1
	Fn9834(m, gc)
	a = m.M
	b = m.StepsLeft
	goto c0
cP:
	if cW != 0 {
		goto r
	}
	cZ = base.B2i32(bO == 0)
	goto cQ
cR:
	if cZ != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	lP = Fn3544(m, gd)
	a = m.M
	b = m.StepsLeft
	bQ = lP
	goto cS
cT:
	m.StepsLeft = b - 1
	lR = Fn7515(m, bP, cX, bQ)
	a = m.M
	b = m.StepsLeft
	lS = m.G1
	if lS == 1 {
		goto cY
	}
	gf = lR
	goto cU
cV:
	*(*int32)(unsafe.Add(a, uint32(bO))) = gf
	goto q
cW:
	m.StepsLeft = b - 1
	Fn9834(m, bP)
	a = m.M
	b = m.StepsLeft
	goto r
cX:
	gg = cY & 1
	goto s
b5:
	m.G0 = c + 80
	m.StepsLeft = b
	return aj
ag:
	gk = *(*int32)(unsafe.Add(a, uint32(l)))
	gl = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gl
	*(*int32)(unsafe.Add(a, uint32(gl+4))) = gk
	c0 = *(*int32)(unsafe.Add(a, uint32(ak+48)))
	if c0 != 0 {
		goto c1
	}
c2:
	m.StepsLeft = b - 1
	Fn9834(m, ak)
	a = m.M
	b = m.StepsLeft
	c1 = c0
	bR = c + 20
	goto ah
c1:
	m.StepsLeft = b - 1
	Fn9834(m, c0)
	a = m.M
	b = m.StepsLeft
	goto c2
ai:
	m.StepsLeft = b - 1
	me = Fn4117(m, 3720, 2, bR)
	a = m.M
	b = m.StepsLeft
	mf = m.G1
	if mf == 1 {
		n = aC
		o = aD
		p = aE
		q = aR
		r = e
		s = c1
		t = c
		u = bR
		v = ak
		w = ab
		x = F
		y = G
		z = H
		A = I
		B = l
		D = J
		C = 8
		goto a
	}
	bS = me
	goto aj
ak:
	bT = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bT != 0 {
		gy = aC
		gz = aD
		gA = aE
		gB = aR
		gC = e
		dR = bT
		gD = c
		gE = bS
		gF = ak
		gG = E
		gH = ab
		gI = F
		gJ = G
		gK = H
		gL = I
		gM = l
		gW = J
		goto ay
	}
	dX = 0
	*(*int64)(unsafe.Add(a, uint32(ab))) = dX
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = dX
	*(*int64)(unsafe.Add(a, uint32(ab)+16)) = dX
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 10
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aE
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aC
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 2
	m.StepsLeft = b - 1
	c2 = Fn9835(m, 1, 64)
	a = m.M
	b = m.StepsLeft
	if c2 != 0 {
		L = aC
		U = aD
		V = aE
		ac = aR
		ad = e
		eh = bT
		N = c
		ei = bS
		d = c2
		ae = E
		af = ab
		R = F
		W = G
		X = H
		Y = I
		ej = l
		dW = J
		goto F
	}
	gm = bT
	gn = c2
	goto al
an:
	m.StepsLeft = b - 1
	Fn3982(m, 16778748, 0)
	a = m.M
	b = m.StepsLeft
	mi = m.G1
	if mi == 1 {
		n = c3
		o = c4
		p = c5
		q = c6
		r = c7
		s = c8
		t = c9
		u = da
		v = db
		w = dd
		x = de
		y = df
		z = dg
		A = dh
		B = di
		D = dY
		C = 9
		goto a
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	m.StepsLeft = b - 1
	Fn3982(m, 16893254, 0)
	a = m.M
	b = m.StepsLeft
	ml = m.G1
	if ml == 1 {
		n = dj
		o = dk
		p = dl
		q = dm
		r = dn
		s = do
		t = dp
		u = dq
		v = dr
		w = dt
		x = du
		y = dv
		z = dw
		A = dx
		B = dy
		D = dZ
		C = 10
		goto a
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	dO = 0
	mo = m.G1
	if mo == 2 {
		goto c3
	}
	aS = bU
	gq = dO
c4:
	mv = m.G1
	if mv == 2 {
		goto c5
	}
	dP = dO
c6:
	mC = m.G1
	if mC == 0 {
		goto c7
	}
	aT = gq
	gs = dO
c8:
	mE = m.G1
	if mE == 0 {
		goto c9
	}
da:
	mF = m.G1
	gt = 0
	if base.B2i32(mF == gt)|base.B2i32(dP == gt) != 0 {
		goto db
	}
dc:
	mH = m.G1
	if mH == 0 {
		goto dd
	}
de:
	mI = m.G1
	if mI == 0 {
		goto df
	}
	dQ = aT
dg:
	mK = m.G1
	if base.B2i32(mK == 0)|base.B2i32(dP == 1) != 0 {
		goto dh
	}
di:
	mM = m.G1
	if mM == 0 {
		goto dj
	}
dk:
	mW = m.G1
	if mW == 1 {
		n = dz
		o = dA
		p = dB
		q = dC
		r = dD
		s = bU
		t = dE
		u = dF
		v = dG
		w = dI
		x = dJ
		y = dK
		z = dL
		A = dM
		B = dN
		D = d0
		C = 11
		goto a
	}
	goto aw
c3:
	mp = m.G2
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mp))) = mr - 8
	ms = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(ms)))
	mt = *(*int32)(unsafe.Add(a, uint32(gp)))
	mu = *(*int32)(unsafe.Add(a, uint32(gp)+4))
	aS = mt
	gq = mu
	goto c4
t:
	mN = m.G2
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	*(*int32)(unsafe.Add(a, uint32(mO))) = gw
	mP = m.G2
	mQ = m.G2
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	*(*int32)(unsafe.Add(a, uint32(mP))) = mR + 4
	mS = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(mS)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = aS
	*(*int32)(unsafe.Add(a, uint32(gx)+4)) = gv
	mT = m.G2
	mU = m.G2
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = mV + 8
	goto dk
c5:
	mw = m.G2
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(mw))) = my - 4
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	dP = mB
	goto c6
c7:
	mD = m.G0
	gr = mD - 16
	m.G0 = gr
	aT = gr
	gs = base.B2i32(4294967287 < uint32(aS-9))
	goto c8
c9:
	if gs != 0 {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = aS
	goto da
db:
	m.StepsLeft = b - 1
	Fn3982(m, 16904625, aT)
	a = m.M
	b = m.StepsLeft
	mG = m.G1
	if mG == 1 {
		gv = aT
		gw = 0
		goto t
	}
	goto dc
dd:
	base.Wasm_trap_unreachable()
	for {
	}
df:
	m.StepsLeft = b - 1
	mJ = Fn4096(m)
	a = m.M
	b = m.StepsLeft
	dQ = mJ
	goto dg
dh:
	m.StepsLeft = b - 1
	Fn4111(m, dQ, aS)
	a = m.M
	b = m.StepsLeft
	gu = 1
	mL = m.G1
	if mL == gu {
		gv = dQ
		gw = gu
		goto t
	}
	goto di
dj:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	dS = 0
	mZ = m.G1
	if mZ == 2 {
		goto dl
	}
	aU = dR
	gO = dS
dm:
	m6 = m.G1
	if m6 == 2 {
		goto dn
	}
	dT = dS
do:
	nd = m.G1
	if nd == 0 {
		goto dp
	}
	aV = gO
	gQ = dS
dq:
	nf = m.G1
	if nf == 0 {
		goto dr
	}
ds:
	ng = m.G1
	gR = 0
	if base.B2i32(ng == gR)|base.B2i32(dT == gR) != 0 {
		goto dt
	}
du:
	ni = m.G1
	if ni == 0 {
		goto dv
	}
dw:
	nj = m.G1
	if nj == 0 {
		goto dx
	}
	dU = aV
dy:
	nl = m.G1
	if base.B2i32(nl == 0)|base.B2i32(dT == 1) != 0 {
		goto dz
	}
dA:
	nn = m.G1
	if nn == 0 {
		goto dB
	}
dC:
	nx = m.G1
	if nx == 1 {
		n = gy
		o = gz
		p = gA
		q = gB
		r = gC
		s = dR
		t = gD
		u = gE
		v = gF
		w = gH
		x = gI
		y = gJ
		z = gK
		A = gL
		B = gM
		D = gW
		C = 12
		goto a
	}
	goto aA
dl:
	m0 = m.G2
	m1 = m.G2
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	*(*int32)(unsafe.Add(a, uint32(m0))) = m2 - 8
	m3 = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(m3)))
	m4 = *(*int32)(unsafe.Add(a, uint32(gN)))
	m5 = *(*int32)(unsafe.Add(a, uint32(gN)+4))
	aU = m4
	gO = m5
	goto dm
u:
	no = m.G2
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(np))) = gU
	nq = m.G2
	nr = m.G2
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	*(*int32)(unsafe.Add(a, uint32(nq))) = ns + 4
	nt = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(nt)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = aU
	*(*int32)(unsafe.Add(a, uint32(gV)+4)) = gT
	nu = m.G2
	nv = m.G2
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	*(*int32)(unsafe.Add(a, uint32(nu))) = nw + 8
	goto dC
dn:
	m7 = m.G2
	m8 = m.G2
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	*(*int32)(unsafe.Add(a, uint32(m7))) = m9 - 4
	na = m.G2
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	dT = nc
	goto do
dp:
	ne = m.G0
	gP = ne - 16
	m.G0 = gP
	aV = gP
	gQ = base.B2i32(4294967287 < uint32(aU-9))
	goto dq
dr:
	if gQ != 0 {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = aU
	goto ds
dt:
	m.StepsLeft = b - 1
	Fn3982(m, 16904625, aV)
	a = m.M
	b = m.StepsLeft
	nh = m.G1
	if nh == 1 {
		gT = aV
		gU = 0
		goto u
	}
	goto du
dv:
	base.Wasm_trap_unreachable()
	for {
	}
dx:
	m.StepsLeft = b - 1
	nk = Fn4096(m)
	a = m.M
	b = m.StepsLeft
	dU = nk
	goto dy
dz:
	m.StepsLeft = b - 1
	Fn4111(m, dU, aU)
	a = m.M
	b = m.StepsLeft
	gS = 1
	nm = m.G1
	if nm == gS {
		gT = dU
		gU = gS
		goto u
	}
	goto dA
dB:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7144(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = 4132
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
	h5 = Fn7412(m, b2, bZ, b0)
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
	ip = Fn7077(m, ab)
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
	iu = Fn7071(m, J, L, I)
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
	iB = Fn7071(m, J, L, I)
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
	cr = 16782958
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
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 4132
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
	jf = Fn7412(m, ct, cr, bp)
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
	jx = Fn7077(m, br)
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
	jR = Fn7071(m, al, L, I)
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
	cQ = 16782958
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
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 4132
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
	kO = Fn7412(m, cS, cQ, bH)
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
	k6 = Fn7077(m, cW)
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
	a4 = 16819443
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
	mp = Fn8697(m)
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
	mt = Fn8798(m, bQ)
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
	my = Fn3969(m, 0, bR, bS, a4, aL)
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
	mB = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = di
	mC = *(*int32)(unsafe.Add(a, _consts[88]))
	dj = mB
	dk = mC
	dl = af + 12
	goto dj
dk:
	gp = 1
	m.StepsLeft = b - 1
	mE = Fn8681(m, dj, dk, gp, dl)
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
	bW = 16819443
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
	nd = Fn8697(m)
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
	nh = Fn3969(m, gu, bU, bV, bW, a7)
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
	nk = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = dt
	nl = *(*int32)(unsafe.Add(a, _consts[88]))
	du = nl
	dv = aM + 12
	dw = nk
	goto dx
dy:
	dx = 1
	m.StepsLeft = b - 1
	nn = Fn8681(m, dw, du, dx, dv)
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
	gC = *(*int32)(unsafe.Add(a, _consts[69]))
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
	nH = Fn4117(m, 3898, dD, dE)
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
func Fn8287(m *base.Module, l0 int32, l1 int32) {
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
	iB = *(*int32)(unsafe.Add(a, _consts[89]))
	bw = iB
	bx = eG ^ aY - eG
	goto ct
cu:
	cM = 1
	m.StepsLeft = b - 1
	iD = Fn3221(m, bw, cM, cM)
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
	iV = Fn3283(m, J, 3801)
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
	i0 = Fn8594(m, J, 45, eR, bB)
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
	Fn8269(m, u, 801, bD, a1)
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
	i8 = Fn5870(m, a2)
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
		cS = 18080928
		goto v
	}
	eY = cR + 1900
	eZ = 100
	e0 = base.I32_div_u_s(eY, eZ)
	if eY != e0*eZ {
		cS = 18080896
		goto v
	}
	if e0&3 != 0 {
		goto cG
	}
	e1 = 18080896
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
	e1 = 18080928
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
	jA = *(*int32)(unsafe.Add(a, _consts[89]))
	bI = jA
	bJ = e9 ^ a4 - e9
	goto cP
cQ:
	cZ = 1
	m.StepsLeft = b - 1
	jC = Fn3221(m, bI, cZ, cZ)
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
		j7 = *(*int32)(unsafe.Add(a, _consts[89]))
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
	j9 = Fn3221(m, bM, 2, fq)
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
	ks = Fn3284(m, L, 195)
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
	kx = Fn8594(m, aF, 42, fz, bQ)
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
	kS = *(*int32)(unsafe.Add(a, _consts[89]))
	bV = kS
	bW = fJ ^ a6 - fJ
	goto dn
do:
	da = 1
	m.StepsLeft = b - 1
	kU = Fn3221(m, bV, da, da)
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
	lc = Fn3278(m, N, E)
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
	lh = Fn8594(m, aH, 43, fT, b0)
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
		lA = *(*int32)(unsafe.Add(a, _consts[89]))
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
	lC = Fn3221(m, b3, 2, f4)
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
	lV = Fn3284(m, P, 731)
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
	l2 = Fn8594(m, aJ, 42, gd, b7)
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
	mn = *(*int32)(unsafe.Add(a, _consts[89]))
	cd = mn
	ce = gp ^ a7 - gp
	goto dV
dW:
	do = 1
	m.StepsLeft = b - 1
	mp = Fn3221(m, cd, do, do)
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
	mH = Fn3278(m, Q, F)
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
	mM = Fn8594(m, aK, 43, gz, ci)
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
	Fn8180(m, cl, aL, C)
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
	ng = Fn6067(m, cm)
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
	nY = Fn6067(m, bb)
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
	n4 = Fn3241(m, dU, cq, dT, dD, dE, dF, dG, dH)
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
	Fn8180(m, cs, ct, cr)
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
	Fn8180(m, cu, cv, be)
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
	Fn8181(m, aW, aO, aP)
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
	oS = Fn6067(m, cx)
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
	pA = Fn6067(m, bh)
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
	pG = Fn3241(m, em, cB, el, d5, d6, d7, d8, d9)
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
	Fn8181(m, eo, ep, c)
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
func Fn8311(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, gJ, gK, gL, gM, gN, c, gO, gP, gQ, gR, gS, gT, gU, gV, gW int32
	var gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc int32
	var hd, he, hf, hg, hh, hi, hj, hk, k, aB, cn, aC, co, P, dJ, dK int32
	var dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0 int32
	var d1, d2, d3, d4, d5, d6, d7, d8, d9, hl, hm, hn, ho, hp, hq, hr int32
	var p, hs, ht, Q, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, g int32
	var el, i, n, s, D, R, L, T, an, ao, ap, aq, aD, aE, aF, bi int32
	var bj, bk, bl, cp, cq, cr, cs, ct, f, aG, aH, aI, aJ, aK, E, q int32
	var hu, hv, U, hw, hx, em, aL, bm, bn, aM, cu, hy, en, eo, ep, hz int32
	var cv, hA, eq, cw, cx, bo, cy, cz, N, hB, er, es, cA, et, hC, eu int32
	var ev, hD, cB, ew, hE, aN, ex, ey, cC, cD, V, hF, bp, hG, aO, ar int32
	var as, hH, hI, ez, cE, cF, hJ, eA, cG, cH, cI, cJ, cK, cL, eB, hK int32
	var hL, hM, bq, eC, eD, cM, cN, cO, cP, cQ, hN, br, aP, cR, t, F int32
	var G, H, hO, bs, eE, hP, bt, aQ, hQ, eF, hR, hS, aR, hT, eG, eH int32
	var cS, at, bu, hU, bv, hV, bw, hW, bx, au, hX, hY, eI, hZ, aS, h0 int32
	var eJ, eK, cT, by, bz, h1, eL, eM, eN, cU, bA, aT, h2, aU, h3, h4 int32
	var h5, cV, h6, eO, eP, cW, eQ, cX, h7, bB, h8, h9, ia, aV, ib, eR int32
	var eS, aW, r, W, X, Y, Z, aa, ic, id, ie, ig, ih, aX, eT, eU int32
	var eV, eW, ii, ij, eX, eY, eZ, e0, e1, O, h, I, J, u, l, j int32
	var ik, il, bC, im, e2, cY, cZ, in, io, ip, e3, c0, c1, iq, ir, is int32
	var bD, it, c2, bE, bF, bG, iu, iv, iw, bH, ix, e4, iy, iz, iA, iB int32
	var iC, e5, iD, iE, bI, e6, iF, c3, iG, iH, iI, iJ, iK, iL, iM, iN int32
	var e7, iO, iP, c4, iQ, e8, e9, fa, iR, iS, fb, iT, iU, iV, iW, iX int32
	var iY, fc, iZ, i0, i1, fd, i2, fe, i3, c5, c6, aY, aZ, ff, fg, fh int32
	var fi, c7, c8, fj, bJ, fk, fl, fm, fn, fo, fp, c9, da, bK, i4, fq int32
	var fr, bL, a0, a1, bM, i5, i6, i7, bN, i8, fs, ft, fu, db, dc, dd int32
	var i9, fv, fw, fx, bO, bP, a2, ja, jb, a3, jc, fy, de, df, jd, je int32
	var jf, fz, dg, dh, jg, jh, ji, bQ, jj, di, bR, bS, bT, jk, jl, jm int32
	var bU, jn, fA, jo, jp, jq, jr, js, fB, jt, ju, bV, fC, jv, dj, jw int32
	var jx, jy, jz, jA, jB, jC, jD, fD, jE, jF, dk, jG, fE, fF, fG, jH int32
	var jI, fH, jJ, jK, jL, jM, jN, jO, fI, jP, jQ, jR, fJ, jS, fK, jT int32
	var dl, dm, a4, a5, fL, fM, fN, fO, dn, do, fP, bW, fQ, fR, fS, fT int32
	var fU, fV, dp, dq, bX, jU, fW, fX, bY, av, aw, a6, jV, jW, jX, bZ int32
	var jY, fY, fZ, f0, f1, f2, jZ, j0, j1, f3, dr, ds, a7, a8, f4, f5 int32
	var f6, f7, dt, du, f8, f9, a9, ba, b0, bb, j2, bc, bd, be, j3, j4 int32
	var j5, ab, j6, j7, j8, ga, j9, gb, gc, ac, dv, K, S, b1, ka, b2 int32
	var kb, gd, ge, gf, ax, ad, gg, gh, kc, gi, gj, gk, b3, dw, kd, dx int32
	var ke, kf, kg, kh, ki, ay, kj, kk, kl, km, kn, ko, ae, b4, dy, b5 int32
	var gl, gm, kp, kq, kr, ks, kt, ku, kv, gn, kw, kx, gp, b6, o, ky int32
	var gq, gr, kz, gs, dz, dA, dB, kA, gt, kB, kC, dC, kD, kE, kF, dD int32
	var kG, kH, kI, kJ, kK, kL, kM, az, kN, kO, kP, gu, kQ, gv, kR, b7 int32
	var kS, b8, kT, b9, kU, ca, kV, dE, aA, gw, gx, gy, gz, dF, gA, gB int32
	var gC, dG, gD, gE, kW, bf, gF, cb, af, kX, kY, kZ, cc, k0, k1, cd int32
	var gG, ce, gH, cf, cg, ch, ci, k2, k3, gI, ag, ah, ai, aj, ak, al int32
	var am, k4, cj, dH, ck, cl, bg, bh, cm, k5, k6, v, w, x, y, z int32
	var A, B, C, k7, k8, k9, la, lb, lc, d, ld, le, lf int32
	var dI, lg, lh int64
	e = 0
	gJ = m.G1
	if gJ == 2 {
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
	hl = m.G1
	if hl == 2 {
		goto y
	}
	p = e
z:
	hs = m.G1
	if hs == 0 {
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
	hu = m.G1
	if hu == 0 {
		goto C
	}
	U = aI
D:
	hw = m.G1
	if hw == 0 {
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
	hO = m.G1
	if hO == 0 {
		goto G
	}
	bt = br
	aQ = cR
H:
	hQ = m.G1
	eF = 0
	if base.B2i32(hQ == eF)|base.B2i32(p == eF) != 0 {
		goto I
	}
	aR = aP
J:
	hT = m.G1
	if hT == 0 {
		goto K
	}
	eH = bt
L:
	cS = eH
	at = aR
	bu = aQ
i:
	hU = m.G1
	if hU != 0 {
		goto M
	}
	bv = t | base.B2i32(T == 0)
N:
	hV = m.G1
	if hV == 0 {
		goto O
	}
	bx = bv
	au = bu
P:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(p == 1) != 0 {
		goto Q
	}
	aS = at
R:
	h0 = m.G1
	if h0 == 0 {
		goto S
	}
	cT = bx
	by = aS
	bz = au
T:
	h1 = m.G1
	if h1 == 0 {
		goto U
	}
	eN = cT
V:
	cU = eN
	bA = by
	aT = bz
j:
	h2 = m.G1
	if h2 != 0 {
		goto W
	}
	aU = g + 48
X:
	h3 = m.G1
	if base.B2i32(h3 == 0)|base.B2i32(p == 2) != 0 {
		goto Y
	}
	cV = bA
Z:
	h6 = m.G1
	if h6 == 0 {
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
	h7 = m.G1
	if h7 != 0 {
		goto ac
	}
	bB = g + 48
ad:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(p == 3) != 0 {
		goto ae
	}
	aV = cX
af:
	ib = m.G1
	if ib == 0 {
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
	ic = m.G1
	if ic == 0 {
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
	ik = m.G1
	if ik == 0 {
		goto ak
	}
	bC = O
al:
	im = m.G1
	if im == 0 {
		goto am
	}
	cY = bC
	cZ = I
an:
	in = m.G1
	if in == 0 {
		goto ao
	}
	c2 = cY
	bE = cZ
	bF = J
	bG = u
ap:
	iu = m.G1
	if iu == 0 {
		goto aq
	}
	bH = c2
ar:
	ix = m.G1
	if base.B2i32(ix == 0)|base.B2i32(p == 4) != 0 {
		goto as
	}
	fe = bH
at:
	i3 = m.G1
	if i3 != 0 {
		goto au
	}
	c5 = bE
	c6 = 16944982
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
	fk = 16777226
aH:
	if bJ != 0 {
		goto aI
	}
	fl = 16944982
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
	i4 = m.G1
	if i4 == 0 {
		goto aO
	}
	fr = bG
aP:
	bL = bK
	a0 = c9
	a1 = da
	bM = fr
aQ:
	i5 = m.G1
	if base.B2i32(i5 == 0)|base.B2i32(p == 5) != 0 {
		goto aR
	}
	bN = bL
aS:
	i8 = m.G1
	if i8 == 0 {
		goto aT
	}
	ft = bN
aU:
	fu = ft
	db = a0
	dc = a1
	dd = bM
aV:
	i9 = m.G1
	if i9 == 0 {
		goto aW
	}
	fw = fu
aX:
	fx = fw
	bO = db
	bP = dc
	a2 = dd
aY:
	ja = m.G1
	if ja == 0 {
		goto aZ
	}
	a3 = fx
a0:
	jc = m.G1
	if jc == 0 {
		goto a1
	}
	de = a3
	df = bO
a2:
	jd = m.G1
	if jd == 0 {
		goto a3
	}
	di = de
	bR = df
	bS = bP
	bT = a2
a4:
	jk = m.G1
	if jk == 0 {
		goto a5
	}
	bU = di
a6:
	jn = m.G1
	if base.B2i32(jn == 0)|base.B2i32(p == 6) != 0 {
		goto a7
	}
	fK = bU
a8:
	jT = m.G1
	if jT != 0 {
		goto a9
	}
	dl = bR
	dm = 16944982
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
	fQ = 16777226
bm:
	if bW != 0 {
		goto bn
	}
	fR = 16944982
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
	jU = m.G1
	if jU == 0 {
		goto bt
	}
	fX = bT
bu:
	bY = dp
	av = bX
	aw = dq
	a6 = fX
bv:
	jV = m.G1
	if base.B2i32(jV == 0)|base.B2i32(p == 7) != 0 {
		goto bw
	}
	bZ = bY
bx:
	jY = m.G1
	if jY == 0 {
		goto by
	}
	fZ = bZ
	f0 = av
	f1 = aw
	f2 = a6
bz:
	jZ = m.G1
	if jZ == 0 {
		goto bA
	}
	a9 = fZ
	ba = f0
	b0 = f1
	bb = f2
bB:
	j2 = m.G1
	if j2 == 0 {
		goto bC
	}
	bc = b0
	bd = l
	be = j
bD:
	j3 = m.G1
	if base.B2i32(j3 == 0)|base.B2i32(p == 8) != 0 {
		goto bE
	}
	ab = bb
bF:
	j6 = m.G1
	if j6 == 0 {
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
	ka = m.G1
	if ka != 0 {
		goto bJ
	}
	b2 = ac & 3
bK:
	kb = m.G1
	if kb == 0 {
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
	kc = m.G1
	if kc == 0 {
		goto bO
	}
	b3 = gg
	dw = gh
bP:
	kd = m.G1
	if base.B2i32(kd == 0)|base.B2i32(p == 9) != 0 {
		goto bQ
	}
	gv = b3
bR:
	kR = m.G1
	if kR == 0 {
		goto bS
	}
	cb = gv
	af = dw
bT:
	kX = m.G1
	if base.B2i32(kX == 0)|base.B2i32(p == 10) != 0 {
		goto bU
	}
	cc = cb
bV:
	k0 = m.G1
	if k0 == 0 {
		goto bW
	}
	cf = ax
	cg = ad
	ch = cc
	ci = af
k:
	k2 = m.G1
	if k2 == 0 {
		goto bX
	}
	gI = f
bY:
	ag = gI
	ah = cf
	ai = cg
	aj = ch
	ak = K
	al = S
	am = ci
c:
	k4 = m.G1
	if k4 == 0 {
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
	k5 = m.G1
	if k5 == 0 {
		goto b0
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM - 132
	gN = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(gN)))
	gO = *(*int32)(unsafe.Add(a, uint32(c)))
	gP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	gU = *(*int32)(unsafe.Add(a, uint32(c)+28))
	gV = *(*int32)(unsafe.Add(a, uint32(c)+32))
	gW = *(*int32)(unsafe.Add(a, uint32(c)+36))
	gX = *(*int32)(unsafe.Add(a, uint32(c)+40))
	gY = *(*int32)(unsafe.Add(a, uint32(c)+44))
	gZ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	g1 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	g2 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	g3 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	g4 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	g5 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	g6 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	g7 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	g9 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	ha = *(*int32)(unsafe.Add(a, uint32(c)+92))
	hb = *(*int32)(unsafe.Add(a, uint32(c)+96))
	hc = *(*int32)(unsafe.Add(a, uint32(c)+100))
	hd = *(*int32)(unsafe.Add(a, uint32(c)+104))
	he = *(*int32)(unsafe.Add(a, uint32(c)+108))
	hf = *(*int32)(unsafe.Add(a, uint32(c)+112))
	hg = *(*int32)(unsafe.Add(a, uint32(c)+116))
	hh = *(*int32)(unsafe.Add(a, uint32(c)+120))
	hi = *(*int32)(unsafe.Add(a, uint32(c)+124))
	hj = *(*int32)(unsafe.Add(a, uint32(c)+128))
	hk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = gO
	aB = hk
	cn = gP
	aC = gQ
	co = gR
	P = gS
	dJ = gT
	dK = gU
	dL = gV
	dM = gW
	dN = gX
	dO = gY
	dP = gZ
	dQ = g0
	dR = g1
	dS = g2
	dT = g3
	dU = g4
	dV = g5
	dW = g6
	dX = g7
	dY = g8
	dZ = g9
	d0 = ha
	d1 = hb
	d2 = hc
	d3 = hd
	d4 = he
	d5 = hf
	d6 = hg
	d7 = hh
	d8 = hi
	d9 = hj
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
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho - 4
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	p = hr
	goto z
A:
	ht = m.G0
	Q = ht - 1072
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
	if aC != 0 {
		goto b5
	}
	ef = Q + 8
b6:
	eg = Q + 8
	if aB != 0 {
		goto b7
	}
	eh = eg
b8:
	if P&131072 != 0 {
		goto b9
	}
	ei = 4
ca:
	ej = eg
	ek = ed
	g = Q
	el = eb
	i = ef
	n = ec
	s = k + 72
	D = eh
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
	cp = ei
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
	ef = aC
	goto b6
b7:
	eh = aB
	goto b8
b9:
	ei = 3
	goto ca
C:
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = 0
	dI = 0
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = dI
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = dI
	*(*int64)(unsafe.Add(a, uint32(s))) = dI
	hv = *(*int32)(unsafe.Add(a, uint32(an)))
	U = hv
	goto D
E:
	if U == 0 {
		goto cb
	}
	ey = 1
	cC = *(*int32)(unsafe.Add(a, uint32(ao)))
	cD = cC + U*24
	V = *(*int32)(unsafe.Add(a, uint32(cD-16)))
	hF = base.B2i32(V == 0)
	if V == 0 {
		cM = cD
		cN = U
		cO = ey
		cP = hF
		cQ = q
		goto h
	}
	bp = *(*int32)(unsafe.Add(a, uint32(cD-12)))
	hG = base.B2i32(bp == V)
	if bp == V {
		cM = bp
		cN = U
		cO = ey
		cP = hG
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
	hJ = *(*int32)(unsafe.Add(a, uint32(cF)))
	eA = as + hJ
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
	hN = *(*int32)(unsafe.Add(a, uint32(aD)))
	br = base.B2i32(hN == 0)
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
	hK = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aO + hK
	hL = *(*int32)(unsafe.Add(a, uint32(ao)))
	hM = *(*int32)(unsafe.Add(a, uint32(an)))
	bq = hL + hM*24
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
	hx = *(*int32)(unsafe.Add(a, uint32(aD)))
	if hx == 0 {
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
	hz = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = hz + bm
	cv = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = cv
	*(*int32)(unsafe.Add(a, uint32(R))) = cv
	hA = base.B2i32(T == 0)
	if T != 0 {
		eq = 5
		*(*int32)(unsafe.Add(a, uint32(s))) = eq
		O = hA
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
	hB = base.B2i32(N == 0)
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
	J = hB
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
	hy = *(*int32)(unsafe.Add(a, uint32(R)))
	en = aM + hy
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
	hC = base.B2i32(N == 0)
	if N == 0 {
		goto cm
	}
	eu = 0
	ev = base.B2i32(N == eu)
	if ev == eu {
		goto cn
	}
co:
	hD = *(*int32)(unsafe.Add(a, uint32(i)))
	cB = ev
	ew = hD
cp:
	*(*int32)(unsafe.Add(a, uint32(i))) = ew + N
	hE = *(*int32)(unsafe.Add(a, uint32(D)))
	aN = N + hE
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
	cB = hC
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
	hH = *(*int32)(unsafe.Add(a, uint32(ao)))
	hI = *(*int32)(unsafe.Add(a, uint32(an)))
	ez = hI
	cE = hH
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
	hP = base.B2i32(bs == eE)
	if bs == eE {
		cS = hP
		at = aP
		bu = bs
		goto i
	}
	bt = g + 48
	aQ = bs
	goto H
I:
	m.StepsLeft = b - 1
	hR = Fn8312(m, f, R, aQ, i, n, cs, bt)
	a = m.M
	b = m.StepsLeft
	hS = m.G1
	if hS == 1 {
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
	aR = hR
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
	hW = base.B2i32(L == bw)
	if L == bw {
		cU = hW
		bA = at
		aT = bw
		goto j
	}
	bx = g + 48
	au = bw
	goto P
Q:
	m.StepsLeft = b - 1
	hY = Fn8312(m, f, D, au, i, n, cr, bx)
	a = m.M
	b = m.StepsLeft
	eI = 1
	hZ = m.G1
	if hZ == eI {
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
	aS = hY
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
	h4 = Fn8312(m, f, D, L, i, n, P, aU)
	a = m.M
	b = m.StepsLeft
	h5 = m.G1
	if h5 == 1 {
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
	cV = h4
	goto Z
ac:
	bB = eQ
	goto ad
ae:
	m.StepsLeft = b - 1
	h9 = Fn8312(m, f, D, L, i, n, cq, bB)
	a = m.M
	b = m.StepsLeft
	ia = m.G1
	if ia == 1 {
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
	aV = h9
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
	id = base.B2i32(6 < uint32(r))
	if 6 < uint32(r) {
		O = id
		h = r
		I = W
		J = X
		u = Y
		l = Z
		j = aa
		goto b
	}
	ie = base.B2i32(int32(1)<<(uint(r)%32)&67 == 0)
	if int32(1)<<(uint(r)%32)&67 == 0 {
		O = ie
		h = r
		I = W
		J = X
		u = Y
		l = Z
		j = aa
		goto b
	}
	ig = *(*int32)(unsafe.Add(a, uint32(ao)))
	ih = *(*int32)(unsafe.Add(a, uint32(g)+48))
	aX = *(*int32)(unsafe.Add(a, uint32(ig+ih*24)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = aX
	eT = *(*int32)(unsafe.Add(a, uint32(aX)))
	lg = *(*int64)(unsafe.Add(a, uint32(eT)))
	*(*int64)(unsafe.Add(a, uint32(bi))) = lg
	eU = 36
	eV = aX + eU
	eW = *(*int32)(unsafe.Add(a, uint32(eT+eU)))
	ii = base.B2i32(eW < 9)
	if eW < 9 {
		goto cs
	}
	ij = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = ij
ct:
	*(*int32)(unsafe.Add(a, uint32(aF))) = eX
	eY = aX + 28
	lh = *(*int64)(unsafe.Add(a, uint32(eY)))
	*(*int64)(unsafe.Add(a, uint32(bj))) = lh
	eZ = eY
	e0 = aX
	e1 = ii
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
	il = *(*int32)(unsafe.Add(a, uint32(f)))
	bC = base.B2i32(il&15 != 2)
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
	e3 = 17012021
	c0 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if c0 == 0 {
		bD = e3
		goto q
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	iq = *(*int32)(unsafe.Add(a, uint32(c1+44)))
	if iq == 2 {
		goto cv
	}
	is = *(*int32)(unsafe.Add(a, uint32(c1+4)))
	bD = is
q:
	it = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	c2 = c0
	bE = bD
	bF = e3
	bG = it
	goto ap
cu:
	io = *(*int32)(unsafe.Add(a, uint32(f+28)))
	ip = *(*int32)(unsafe.Add(a, uint32(aq)))
	bL = ip
	a0 = cZ
	a1 = io
	bM = u
	goto aQ
cv:
	ir = *(*int32)(unsafe.Add(a, uint32(c1)))
	bD = ir
	goto q
aq:
	if bG != 0 {
		iv = *(*int32)(unsafe.Add(a, uint32(c2)))
		iw = *(*int32)(unsafe.Add(a, uint32(iv+4)))
		bH = iw
		goto ar
	}
	c9 = 16939142
	da = bF
	bK = 1
	goto aN
as:
	e4 = 0
	iy = m.G1
	if iy == 2 {
		goto cw
	}
	bI = bH
	e6 = e4
cx:
	iF = m.G1
	if iF != 0 {
		goto cy
	}
	c3 = 0
cz:
	iG = m.G1
	iH = m.G1
	if iH == 2 {
		goto cA
	}
	e7 = e4
cB:
	if base.B2i32(iG == 0)|base.B2i32(e7 == 0) != 0 {
		goto cC
	}
	c4 = bI
cD:
	iQ = m.G1
	if iQ == 0 {
		goto cE
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	i2 = m.G1
	if i2 == 1 {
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
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = 0
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX + 4
	iY = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = bI
	*(*int32)(unsafe.Add(a, uint32(fc)+4)) = c3
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 + 8
	fd = 0
	goto r
cw:
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB - 8
	iC = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(iC)))
	iD = *(*int32)(unsafe.Add(a, uint32(e5)))
	iE = *(*int32)(unsafe.Add(a, uint32(e5)+4))
	bI = iD
	e6 = iE
	goto cx
cy:
	c3 = e6
	goto cz
cA:
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK - 4
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	e7 = iN
	goto cB
cC:
	m.StepsLeft = b - 1
	iO = Fn3538(m, bI)
	a = m.M
	b = m.StepsLeft
	iP = m.G1
	if iP == 1 {
		goto cF
	}
	c4 = iO
	goto cD
cE:
	e8 = 0
	if e8 < c4 {
		goto cG
	}
	e9 = e8
cH:
	fa = e9 & 16777215
	iR = *(*int32)(unsafe.Add(a, _consts[90]))
	if fa < iR {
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
	iS = *(*int32)(unsafe.Add(a, uint32(fa<<4)+uint32(_consts[91])))
	fb = iS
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
	fk = 16939142
	goto aH
aI:
	fl = 16925729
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
	i6 = Fn8313(m, f, a0, bL, a1)
	a = m.M
	b = m.StepsLeft
	i7 = m.G1
	if i7 == 1 {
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
	bN = i6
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
	jb = *(*int32)(unsafe.Add(a, uint32(f)))
	a3 = jb&240 - 32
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
	fz = 17012021
	dg = *(*int32)(unsafe.Add(a, uint32(bk)))
	if dg == 0 {
		bQ = fz
		goto s
	}
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	jg = *(*int32)(unsafe.Add(a, uint32(dh+44)))
	if jg == 2 {
		goto cP
	}
	ji = *(*int32)(unsafe.Add(a, uint32(dh+4)))
	bQ = ji
s:
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	di = dg
	bR = bQ
	bS = fz
	bT = jj
	goto a4
cO:
	je = *(*int32)(unsafe.Add(a, uint32(f+28)))
	jf = *(*int32)(unsafe.Add(a, uint32(aq)))
	bY = de
	av = jf
	aw = je
	a6 = a2
	goto bv
cP:
	jh = *(*int32)(unsafe.Add(a, uint32(dh)))
	bQ = jh
	goto s
a5:
	if bT != 0 {
		jl = *(*int32)(unsafe.Add(a, uint32(di)))
		jm = *(*int32)(unsafe.Add(a, uint32(jl+4)))
		bU = jm
		goto a6
	}
	dp = 16939142
	dq = bS
	bX = 1
	goto bs
a7:
	fA = 0
	jo = m.G1
	if jo == 2 {
		goto cQ
	}
	bV = bU
	fC = fA
cR:
	jv = m.G1
	if jv != 0 {
		goto cS
	}
	dj = 0
cT:
	jw = m.G1
	jx = m.G1
	if jx == 2 {
		goto cU
	}
	fD = fA
cV:
	if base.B2i32(jw == 0)|base.B2i32(fD == 0) != 0 {
		goto cW
	}
	dk = bV
cX:
	jG = m.G1
	if jG == 0 {
		goto cY
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	jS = m.G1
	if jS == 1 {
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
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = 0
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN + 4
	jO = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = bV
	*(*int32)(unsafe.Add(a, uint32(fI)+4)) = dj
	jP = m.G2
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = jR + 8
	fJ = 0
	goto t
cQ:
	jp = m.G2
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = jr - 8
	js = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(js)))
	jt = *(*int32)(unsafe.Add(a, uint32(fB)))
	ju = *(*int32)(unsafe.Add(a, uint32(fB)+4))
	bV = jt
	fC = ju
	goto cR
cS:
	dj = fC
	goto cT
cU:
	jy = m.G2
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = jA - 4
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	fD = jD
	goto cV
cW:
	m.StepsLeft = b - 1
	jE = Fn3538(m, bV)
	a = m.M
	b = m.StepsLeft
	jF = m.G1
	if jF == 1 {
		goto cZ
	}
	dk = jE
	goto cX
cY:
	fE = 0
	if fE < dk {
		goto c0
	}
	fF = fE
c1:
	fG = fF & 16777215
	jH = *(*int32)(unsafe.Add(a, _consts[90]))
	if fG < jH {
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
	jI = *(*int32)(unsafe.Add(a, uint32(fG<<4)+uint32(_consts[91])))
	fH = jI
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
	fQ = 16939142
	goto bm
bn:
	fR = 16925729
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
	jW = Fn8313(m, f, bY, av, aw)
	a = m.M
	b = m.StepsLeft
	jX = m.G1
	if jX == 1 {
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
	bZ = jW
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
	j0 = *(*int32)(unsafe.Add(a, uint32(bj)))
	j1 = *(*int32)(unsafe.Add(a, uint32(aF)))
	f3 = *(*int32)(unsafe.Add(a, uint32(bi)))
	dr = f3
	ds = 16933709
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
	a9 = j0
	ba = f3
	b0 = f9
	bb = j1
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
	j4 = Fn8314(m, ba, 16933709, bb, a9, bc, 1024, bd, be)
	a = m.M
	b = m.StepsLeft
	j5 = m.G1
	if j5 == 1 {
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
	ab = j4
	goto bF
bG:
	j7 = base.B2i32(ab == 0)
	if ab == 0 {
		ag = f
		ah = j7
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
	j8 = *(*int32)(unsafe.Add(a, uint32(aF)))
	ga = base.B2i32(ab == j8)
do:
	j9 = *(*int32)(unsafe.Add(a, uint32(g)+44))
	gb = j9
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
	ke = m.G1
	if ke == 2 {
		goto dp
	}
	ae = b3
	b4 = 16
	dy = 16941294
	b5 = g
	gl = dx
	gm = dx
dq:
	kp = m.G1
	if kp == 2 {
		goto dr
	}
	gn = dx
ds:
	kw = m.G1
	if kw == 0 {
		goto dt
	}
	b6 = gl
	o = gm
du:
	ky = m.G1
	if ky == 0 {
		goto dv
	}
	dA = b4
	dB = b6
dw:
	kA = m.G1
	gt = 0
	if base.B2i32(kA == gt)|base.B2i32(gn == gt) != 0 {
		goto dx
	}
	dC = dB
dy:
	kD = m.G1
	if kD == 0 {
		goto dz
	}
dA:
	dD = dC
u:
	kG = m.G1
	if kG == 0 {
		goto dB
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	kQ = m.G1
	if kQ == 1 {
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
	kf = m.G2
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kh - 24
	ki = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ki)))
	kj = *(*int32)(unsafe.Add(a, uint32(ay)))
	kk = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	kl = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	km = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	kn = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	ko = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	ae = kj
	b4 = kk
	dy = kl
	b5 = km
	gl = ko
	gm = kn
	goto dq
dC:
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(kI))) = 0
	kJ = m.G2
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = kL + 4
	kM = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(kM)))
	*(*int32)(unsafe.Add(a, uint32(az))) = ae
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = dA
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = dy
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = b5
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(az)+20)) = dB
	kN = m.G2
	kO = m.G2
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(kN))) = kP + 24
	gu = 0
	goto v
dr:
	kq = m.G2
	kr = m.G2
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	*(*int32)(unsafe.Add(a, uint32(kq))) = ks - 4
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	gn = kv
	goto ds
dt:
	kx = m.G0
	gp = kx - 32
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
	kz = 520
	*(*uint16)(unsafe.Add(a, uint32(o)+12)) = uint16(kz)
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 4132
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
	kB = Fn7412(m, dA, dy, b5)
	a = m.M
	b = m.StepsLeft
	kC = m.G1
	if kC == 1 {
		goto dC
	}
	dC = kB
	goto dy
dz:
	if ae == 0 {
		dD = dC
		goto u
	}
	kE = *(*int32)(unsafe.Add(a, uint32(o)+4))
	kF = 0
	*(*uint8)(unsafe.Add(a, uint32(kE))) = uint8(kF)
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
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	if kS == 0 {
		goto dH
	}
	b8 = g + 17
	if b8&3 == 0 {
		aA = b8
		goto f
	}
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	if kT == 0 {
		bf = b8
		goto g
	}
	b9 = g + 18
	if b9&3 == 0 {
		aA = b9
		goto f
	}
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	if kU == 0 {
		bf = b9
		goto g
	}
	ca = g + 19
	if ca&3 == 0 {
		aA = ca
		goto f
	}
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	if kV == 0 {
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
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(dG))))
	if kW != 0 {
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
	kY = Fn8313(m, f, cb, af, 16925729)
	a = m.M
	b = m.StepsLeft
	kZ = m.G1
	if kZ == 1 {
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
	cc = kY
	goto bV
bW:
	k1 = base.B2i32(cc == -1)
	if cc == -1 {
		cf = ax
		cg = ad
		ch = k1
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
	k3 = *(*int32)(unsafe.Add(a, uint32(g)+40))
	m.StepsLeft = b - 1
	Fn4584(m, K)
	a = m.M
	b = m.StepsLeft
	gI = k3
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
	k6 = *(*int32)(unsafe.Add(a, uint32(g)+40))
	m.StepsLeft = b - 1
	Fn4584(m, bg)
	a = m.M
	b = m.StepsLeft
	f = cj
	aG = k6
	aH = h
	aI = ck
	aJ = cl
	aK = bg
	E = bh
	q = cm
	goto d
}
func Fn8346(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, ll, lm, ln, lo, lp, D, lq, lr, ls, lt, lu, lv, lw, lx, ly int32
	var lz, lA, lB, lC, aa, Y, d, dS, gJ, K, L, aG, N, O, P, Q int32
	var R, lD, lE, lF, lG, lH, lI, lJ, e, lK, lL, gK, c, lM, gL, bQ int32
	var lN, lO, lP, lQ, lR, bR, lS, lT, lU, lV, ab, aH, bd, gM, lW, lX int32
	var lY, lZ, l3, l4, l5, dT, l6, aI, l7, l8, gN, gO, gP, bS, bT, l9 int32
	var dU, gQ, ma, gR, mb, mc, md, gS, me, gT, bU, bV, mf, mg, dV, mh int32
	var gU, mi, mj, gV, gW, gX, gY, mk, ml, mm, mn, mo, mp, bW, mq, mr int32
	var ms, gZ, mt, bX, mu, bY, mv, mw, bZ, mx, g0, my, mz, mA, mB, mC int32
	var mD, mE, ac, mF, mG, mH, mI, mJ, mK, mL, g1, mM, g2, mN, mO, mP int32
	var g3, mQ, mR, g4, g5, mS, mT, mU, mV, mW, mX, g6, mY, mZ, m0, m1 int32
	var m2, g7, g8, m3, u, m4, g9, be, m5, b0, m6, m7, m8, m9, na, b1 int32
	var nb, nc, nd, ne, ad, aJ, bf, ha, nf, ng, nh, ni, nj, nk, nl, dW int32
	var nm, aK, nn, no, hb, hc, hd, b2, b3, np, dX, he, nq, hf, nr, ns int32
	var nt, hg, nu, hh, b4, b5, nv, nw, dY, nx, hi, ny, nz, hj, hk, hl int32
	var hm, nA, nB, nC, nD, nE, nF, b6, nG, nH, nI, hn, nJ, b7, nK, ho int32
	var hp, hq, nL, hr, hs, dZ, aL, nM, nN, nO, y, nP, ht, hu, d0, nQ int32
	var d1, b8, d2, nR, nS, nT, d3, nU, d4, hv, hw, hx, hy, x, z, v int32
	var hz, hA, bg, B, ae, G, w, nV, hB, hC, hD, nW, hE, b9, ca, nX int32
	var hF, nY, nZ, hG, cb, d5, hH, hI, n0, bh, cc, n1, hJ, n2, n3, n4 int32
	var n5, n6, n7, n8, af, n9, oa, ob, oc, od, oe, of, hK, og, hL, oh int32
	var oi, oj, hM, ok, ol, hN, hO, om, on, oo, op, oq, or, hP, os, ot int32
	var ou, ov, ow, hQ, ox, A, oy, cd, oz, hR, hS, d6, oA, d7, oB, hT int32
	var oC, oD, hU, d8, hV, oE, ce, cf, d9, oF, oG, oH, aM, oI, ap, oJ int32
	var hW, hX, oK, oL, bi, hY, cg, ch, oM, ea, oN, oO, oP, oQ, oR, hZ int32
	var oS, oT, ci, h0, oU, oV, oW, oX, oY, oZ, o0, h1, o1, h2, aq, h3 int32
	var o2, o3, o4, h4, o5, o6, eb, o7, h5, o8, o9, pa, pb, pc, pd, pe int32
	var h6, pf, pg, ph, h7, pi, cj, pj, h8, pk, pl, pm, pn, po, h9, pp int32
	var pq, ar, ia, pr, ps, pt, pu, pv, pw, px, ib, py, pz, ec, pA, pB int32
	var ed, pC, ic, id, pD, pE, ie, ig, pF, pG, pH, pI, pJ, pK, pL, ih int32
	var pM, pN, pO, ii, pP, ee, pQ, ck, cl, pR, cm, pS, pT, pU, pV, pW int32
	var ef, pX, pY, pZ, bj, ij, ik, p0, p1, p2, p3, p4, p5, p6, bk, p7 int32
	var p8, il, im, as, in, bl, p9, qa, qb, io, qc, qd, eg, qe, cn, qf int32
	var bm, qg, qh, ip, qi, co, qj, iq, qk, cp, ql, qm, qn, eh, qo, ei int32
	var qp, qq, qr, cq, cr, cs, qs, qt, qu, qv, qw, qx, ej, qy, qz, qA int32
	var ir, qB, ek, qC, is, el, qD, qE, it, ag, ah, qF, iu, qG, qH, iv int32
	var em, iw, qI, ct, cu, qJ, qK, qL, aN, qM, at, qN, ix, iy, qO, qP int32
	var bn, iz, cv, cw, qQ, en, qR, qS, qT, qU, qV, iA, qW, qX, cx, iB int32
	var qY, qZ, q0, q1, q2, q3, q4, iC, q5, iD, au, iE, q6, q7, q8, iF int32
	var q9, ra, eo, rb, iG, rc, rd, re, rf, rg, rh, ri, iH, rj, rk, rl int32
	var iI, rm, cy, rn, iJ, ro, rp, rq, rr, rs, iK, rt, ru, av, iL, rv int32
	var rw, rx, ry, rz, rA, rB, iM, rC, rD, ep, rE, rF, eq, rG, iN, iO int32
	var rH, rI, iP, iQ, rJ, rK, rL, rM, rN, rO, rP, iR, rQ, rR, rS, iS int32
	var rT, er, rU, bo, cz, rV, cA, rW, rX, rY, rZ, r0, es, r1, r2, r3 int32
	var bp, iT, iU, r4, r5, r6, r7, r8, r9, sa, bq, sb, sc, iV, iW, aw int32
	var iX, br, sd, se, sf, iY, sg, sh, et, si, cB, sj, bs, sk, sl, iZ int32
	var sm, cC, sn, i0, so, cD, sp, sq, sr, eu, ss, ev, st, su, sv, cE int32
	var cF, cG, sw, sx, sy, sz, sA, sB, ew, sC, sD, sE, i1, sF, ex, sG int32
	var i2, i3, cH, sH, i4, sI, i5, i6, ey, ez, eA, sJ, eB, cI, sK, cJ int32
	var sL, sM, sN, sO, sP, eC, sQ, sR, sS, bt, i7, i8, sT, sU, sV, sW int32
	var sX, sY, sZ, bu, s0, s1, i9, ja, ax, jb, bv, s2, s3, s4, jc, s5 int32
	var s6, eD, s7, cK, s8, bw, s9, ta, jd, tb, cL, tc, je, td, cM, te int32
	var tf, tg, eE, th, eF, ti, tj, tk, cN, cO, cP, tl, tm, tn, to, tp int32
	var tq, eG, tr, ts, tt, jf, tu, jg, ay, eH, C, H, I, tv, tw, tx int32
	var E, ai, ty, jh, tz, tA, tB, cQ, tC, ji, bx, tD, cR, tE, tF, tG int32
	var tH, tI, by, tJ, tK, tL, tM, tN, eI, cS, jj, eJ, jk, tO, tP, tQ int32
	var tR, tS, tT, tU, eK, tV, jl, eL, eM, eN, tW, jm, tX, tY, aO, tZ int32
	var jn, t0, t1, jo, eO, t2, jp, t3, t4, jq, jr, js, t5, t6, t7, t8 int32
	var t9, ua, bz, ub, uc, ud, jt, ue, cT, uf, ug, bA, uh, ju, ui, uj int32
	var uk, ul, um, eP, un, uo, up, eQ, eR, jv, uq, ur, us, ut, uu, uv int32
	var uw, eS, ux, uy, bB, uz, cU, cV, uA, jw, uB, uC, jx, uD, cW, uE int32
	var eT, uF, uG, jy, uH, jz, jA, uI, uJ, uK, uL, uM, uN, eU, uO, uP int32
	var uQ, jB, uR, cX, uS, uT, uU, uV, uW, uX, uY, uZ, eV, u0, u1, u2 int32
	var u3, u4, u5, u6, u7, jC, u8, u9, va, vb, vc, vd, ve, jD, vf, vg int32
	var vh, vi, vj, vk, vl, aj, bC, aP, vm, cY, vn, vo, vp, cZ, vq, jE int32
	var jF, jG, jH, jI, vr, vs, vt, vu, jJ, jK, vv, vw, jL, jM, jN, jO int32
	var jP, jQ, eW, eX, eY, eZ, e0, e1, e2, vx, bD, jR, jS, e3, e4, e5 int32
	var e6, e7, c0, vy, vz, vA, jT, c1, e8, e9, aQ, az, fa, fb, fc, fd int32
	var S, fe, ff, fg, fh, vB, aR, aS, T, ak, U, V, W, X, vC, vD int32
	var vE, c2, vF, vG, vH, vI, vJ, c3, vK, vL, vM, vN, al, aT, bE, jU int32
	var vO, vP, vQ, vR, vS, vT, vU, fi, vV, aU, vW, vX, jV, jW, jX, c4 int32
	var c5, vY, fj, jY, vZ, jZ, v0, v1, v2, j0, v3, j1, c6, c7, v4, v5 int32
	var fk, v6, j2, v7, v8, j3, j4, j5, j6, v9, wa, wb, wc, wd, we, c8 int32
	var wf, wg, wh, j7, wi, c9, wj, wk, wl, wm, wn, da, aV, am, an, wo int32
	var wp, wq, aA, wr, db, ws, wt, wu, wv, ww, dc, wx, wy, wz, wA, ao int32
	var aW, bF, j8, wB, wC, wD, wE, wF, wG, wH, fl, wI, aX, wJ, wK, j9 int32
	var ka, kb, dd, de, wL, fm, kc, wM, kd, wN, wO, wP, ke, wQ, kf, df int32
	var dg, wR, wS, fn, wT, kg, wU, wV, kh, ki, kj, kk, wW, wX, wY, wZ int32
	var w0, w1, dh, w2, w3, w4, kl, w5, fo, w6, aY, w7, bG, w8, km, w9 int32
	var aZ, xa, xb, xc, xd, xe, a0, xf, xg, xh, xi, xj, xk, Z, kn, fp int32
	var ko, kp, kq, xl, xm, xn, xo, xp, xq, xr, kr, xs, xt, xu, xv, ks int32
	var kt, xw, fq, ku, fr, xx, kv, kw, di, bH, fs, kx, xy, xz, xA, ft int32
	var xB, ky, xC, xD, xE, xF, fu, kz, xG, xH, xI, xJ, xK, xL, xM, xN int32
	var xO, xP, a1, xQ, xR, xS, xT, xU, xV, dj, xW, xX, xY, dk, fv, xZ int32
	var aB, kA, bI, kB, dl, dm, dn, do, dp, dq, dr, x0, x1, x2, a2, a3 int32
	var x3, x4, x5, kC, x6, x7, x8, ds, x9, kD, kE, ya, yb, fw, kF, fx int32
	var yc, yd, dt, ye, yf, du, yg, yh, yi, dv, yj, kG, kH, yk, yl, fy int32
	var kI, kJ, ym, kK, yn, kL, fz, fA, kM, yo, kN, fB, fC, fD, fE, fF int32
	var fG, fH, fI, fJ, fK, yp, yq, dw, yr, ys, yt, kO, fL, fM, fN, fO int32
	var fP, fQ, fR, fS, fT, fU, yu, yv, dx, yw, yx, yy, kP, fV, fW, fX int32
	var fY, fZ, f0, f1, f2, f3, f4, yz, yA, dy, yB, yC, yD, f5, dz, aC int32
	var a4, aD, a5, a6, a7, a8, a9, ba, yE, dA, yF, dB, yG, yH, yI, yJ int32
	var yK, bJ, yL, yM, yN, yO, yP, f6, dC, kQ, f7, kR, yQ, yR, yS, yT int32
	var yU, yV, yW, f8, yX, kS, f9, ga, gb, yY, kT, yZ, y0, bb, y1, kU int32
	var y2, y3, kV, gc, y4, kW, y5, y6, kX, kY, kZ, y7, y8, y9, za, zb int32
	var zc, bK, zd, ze, zf, k0, zg, dD, zh, zi, bL, zj, k1, zk, zl, zm int32
	var zn, zo, gd, zp, zq, zr, ge, gf, k2, zs, zt, zu, zv, zw, zx, zy int32
	var gg, zz, zA, bM, zB, dE, dF, zC, k3, zD, zE, k4, zF, dG, zG, gh int32
	var zH, zI, k5, zJ, k6, k7, zK, zL, zM, zN, zO, zP, gi, zQ, zR, zS int32
	var k8, zT, dH, zU, zV, zW, zX, zY, zZ, z0, z1, gj, z2, z3, z4, z5 int32
	var z6, z7, z8, z9, k9, Aa, Ab, Ac, Ad, Ae, Af, Ag, la, Ah, Ai, Aj int32
	var Ak, Al, Am, An, lb, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, Ao int32
	var Ap, dI, Aq, Ar, As, gv, dJ, gw, dK, aE, dL, gx, gy, gz, gA, gB int32
	var gC, gD, At, lc, Au, Av, Aw, Ax, Ay, dM, Az, AA, AB, AC, bc, gE int32
	var gF, gG, AD, AE, AF, AG, AH, AI, AJ, bN, AK, ld, AL, AM, aF, AN int32
	var le, AO, AP, lf, AQ, AR, lg, AS, AT, dN, AU, AV, AW, lh, AX, dO int32
	var dP, dQ, AY, AZ, A0, A1, A2, A3, dR, A4, A5, A6, li, A7, gH, A8 int32
	var A9, Ba, Bb, Bc, Bd, Be, Bf, Bg, gI, Bh, Bi, Bj, Bk, Bl, Bm, Bn int32
	var Bo, lj, Bp, Bq, Br, Bs, Bt, Bu, Bv, lk, Bw, Bx, By, Bz, BA, BB int32
	var BC, f, g, h, i, j, k, l, n, o, p, q, r, s, t, BD int32
	var BE, BF, BG, BH, BI, F, BJ, BK, BL int32
	var bO, bP int64
	J = 0
	ll = m.G1
	if ll == 2 {
		goto ac
	}
	aa = l0
	Y = l1
	d = l2
	dS = J
	gJ = J
	K = J
	L = J
	aG = J
	N = J
	O = J
	P = J
	Q = J
	R = J
ad:
	lD = m.G1
	if lD == 2 {
		goto ae
	}
	e = J
af:
	lK = m.G1
	if lK == 0 {
		goto ag
	}
	c = gJ
ah:
	lM = m.G1
	gL = 0
	if base.B2i32(lM == gL)|base.B2i32(e == gL) != 0 {
		goto ai
	}
	bX = dS
aj:
	mu = m.G1
	if mu == 0 {
		goto ak
	}
	bY = bX
al:
	mv = m.G1
	if mv == 0 {
		goto am
	}
	bZ = bY
an:
	mx = m.G1
	if base.B2i32(mx == 0)|base.B2i32(e == 1) != 0 {
		goto ao
	}
	u = aG
ap:
	m4 = m.G1
	if m4 == 0 {
		goto aq
	}
	be = bZ
ar:
	m5 = m.G1
	if base.B2i32(m5 == 0)|base.B2i32(e == 2) != 0 {
		goto as
	}
	b7 = aa
at:
	nK = m.G1
	if nK == 0 {
		goto au
	}
	dZ = b7
	aL = Y
av:
	nM = m.G1
	if base.B2i32(nM == 0)|base.B2i32(e == 3) != 0 {
		goto aw
	}
	y = dZ
ax:
	nP = m.G1
	if nP == 0 {
		goto ay
	}
	b8 = aL
	d2 = be
az:
	nR = m.G1
	if base.B2i32(nR == 0)|base.B2i32(e == 4) != 0 {
		goto aA
	}
	d3 = b8
aB:
	nU = m.G1
	if nU == 0 {
		goto aC
	}
	hv = d3
	hw = O
	hx = P
	hy = Q
	x = R
aD:
	z = y
	v = hv
	hz = d2
	hA = K
	bg = L
	B = N
	ae = hw
	G = hx
	w = hy
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nV = m.G1
	if nV == 0 {
		goto aF
	}
	b9 = hz
	ca = hA
aG:
	nX = m.G1
	if nX == 0 {
		goto aH
	}
	cc = b9
aI:
	n1 = m.G1
	if base.B2i32(n1 == 0)|base.B2i32(e == 5) != 0 {
		goto aJ
	}
	A = ca
aK:
	oy = m.G1
	if oy != 0 {
		goto aL
	}
	cd = base.B2i32(A == 2)
aM:
	oz = m.G1
	if oz == 0 {
		goto aN
	}
	cf = cd
	d9 = bg
aO:
	oF = m.G1
	if base.B2i32(oF == 0)|base.B2i32(e == 6) != 0 {
		goto aP
	}
	aM = cf
aQ:
	oI = m.G1
	if oI != 0 {
		goto aR
	}
	ap = base.B2i32(aM < 0)
aS:
	oJ = m.G1
	if oJ == 0 {
		goto aT
	}
	cg = aM
	ch = ae
aU:
	oM = m.G1
	if base.B2i32(oM == 0)|base.B2i32(e == 7) != 0 {
		goto aV
	}
	cj = cg
aW:
	pj = m.G1
	if base.B2i32(pj == 0)|base.B2i32(e == 8) != 0 {
		goto aX
	}
	ee = cj
aY:
	pQ = m.G1
	if pQ == 0 {
		goto aZ
	}
	ck = ee
	cl = ch
a0:
	pR = m.G1
	if base.B2i32(pR == 0)|base.B2i32(e == 9) != 0 {
		goto a1
	}
	ek = ck
a2:
	qC = m.G1
	if qC == 0 {
		ag = ek
		ah = cl
		goto a3
	}
	is = ek
	el = cl
a4:
	qD = m.G1
	if qD == 0 {
		goto a5
	}
	it = is
a6:
	ag = it
	ah = el
a3:
	qF = m.G1
	if qF == 0 {
		goto a7
	}
	cu = A
a8:
	qJ = m.G1
	if base.B2i32(qJ == 0)|base.B2i32(e == 10) != 0 {
		goto a9
	}
	aN = cu
ba:
	qM = m.G1
	if qM != 0 {
		goto bb
	}
	at = base.B2i32(aN < 0)
bc:
	qN = m.G1
	if qN == 0 {
		goto bd
	}
	cv = aN
	cw = G
be:
	qQ = m.G1
	if base.B2i32(qQ == 0)|base.B2i32(e == 11) != 0 {
		goto bf
	}
	cy = cv
bg:
	rn = m.G1
	if base.B2i32(rn == 0)|base.B2i32(e == 12) != 0 {
		goto bh
	}
	er = cy
bi:
	rU = m.G1
	if rU == 0 {
		goto bj
	}
	bo = er
	cz = cw
bk:
	rV = m.G1
	if base.B2i32(rV == 0)|base.B2i32(e == 13) != 0 {
		goto bl
	}
	ex = at
bm:
	sG = m.G1
	if sG == 0 {
		ay = ag
		eH = bo
		C = ex
		H = ah
		I = cz
		goto k
	}
	i2 = bo
	i3 = ex
	cH = cz
bn:
	sH = m.G1
	if sH == 0 {
		goto bo
	}
	i5 = ag
	i6 = i2
	ey = i3
	ez = ah
	eA = cH
bp:
	sJ = m.G1
	if sJ == 0 {
		goto bq
	}
	eB = i5
	cI = i6
br:
	sK = m.G1
	if base.B2i32(sK == 0)|base.B2i32(e == 14) != 0 {
		goto bs
	}
	jg = ey
bt:
	ay = eB
	eH = cI
	C = jg
	H = ez
	I = eA
k:
	tv = m.G1
	if tv == 0 {
		goto bu
	}
	E = eH
	ai = B
bv:
	ty = m.G1
	if ai != 0 {
		goto bw
	}
	jh = 1
bx:
	if jh != 0 {
		goto by
	}
	aj = z
	bC = v
	aP = ay
bz:
	vm = m.G1
	if vm == 0 {
		goto bA
	}
	cY = ai
bB:
	vn = m.G1
	if base.B2i32(vn == 0)|base.B2i32(e == 19) != 0 {
		goto bC
	}
	cZ = cY
bD:
	vq = m.G1
	if vq == 0 {
		goto bE
	}
	jM = aP
	jN = E
	jO = C
	jP = cZ
	jQ = w
bF:
	eW = aj
	eX = bC
	eY = jM
	eZ = jN
	e0 = jO
	e1 = jP
	e2 = jQ
bG:
	vx = m.G1
	if vx == 0 {
		goto bH
	}
	bD = eW
	jR = eX
	jS = eY
	e3 = eZ
	e4 = e0
	e5 = e1
	e6 = H
	e7 = I
	c0 = e2
bI:
	vy = m.G1
	if vy == 0 {
		goto bJ
	}
	aQ = bD
	az = jR
	fa = jS
	fb = e3
	fc = e4
	fd = u
	S = e5
	fe = e6
	ff = e7
	fg = c0
	fh = x
l:
	vB = m.G1
	if vB == 0 {
		goto bK
	}
	aR = fa
	aS = fb
	T = fc
	ak = fd
	U = fe
	V = ff
	W = fg
	X = fh
bL:
	vC = m.G1
	if base.B2i32(vC == 0)|base.B2i32(e == 20) != 0 {
		goto bM
	}
bN:
	vE = m.G1
	if base.B2i32(vE == 0)|base.B2i32(e == 21) != 0 {
		goto bO
	}
	c9 = aQ
bP:
	wj = m.G1
	if wj == 0 {
		goto bQ
	}
	da = c9
	aV = az
	am = aR
	an = aS
bR:
	wo = m.G1
	if base.B2i32(wo == 0)|base.B2i32(e == 22) != 0 {
		goto bS
	}
	aA = da
bT:
	wr = m.G1
	if base.B2i32(wr == 0)|base.B2i32(e == 23) != 0 {
		goto bU
	}
	fo = ak
bV:
	w6 = m.G1
	if w6 != 0 {
		goto bW
	}
	aY = base.B2i32(fo == 0)
bX:
	w7 = m.G1
	if w7 == 0 {
		goto bY
	}
	bG = aV
bZ:
	w8 = m.G1
	if bG != 0 {
		goto b0
	}
	km = 1
b1:
	if km != 0 {
		goto b2
	}
b3:
	xU = m.G1
	if xU == 0 {
		goto b4
	}
	dj = aA
b5:
	xW = m.G1
	if base.B2i32(xW == 0)|base.B2i32(e == 25) != 0 {
		goto b6
	}
b7:
	xY = m.G1
	if xY == 0 {
		goto b8
	}
	dk = dj
	fv = bG
b9:
	xZ = m.G1
	if xZ|dk == 0 {
		gv = dk
		dJ = fv
		gw = d
		dK = am
		aE = c
		dL = an
		gx = T
		gy = aY
		gz = S
		gA = U
		gB = V
		gC = W
		gD = X
		goto ca
	}
	aB = dk
	kA = fv
	bI = am
	kB = an
	dl = T
	dm = aY
	dn = S
	do = U
	dp = V
	dq = W
	dr = X
cb:
	x0 = m.G1
	if x0 == 0 {
		goto cc
	}
	a2 = kA
	a3 = kB
cd:
	x3 = m.G1
	if x3|a3 == 0 {
		goto ce
	}
	x5 = m.G1
	if a2 != 0 {
		goto cf
	}
	kC = 1
cg:
	if kC != 0 {
		goto ch
	}
	fx = a2
ci:
	yc = m.G1
	if yc == 0 {
		goto cj
	}
	dt = bI
ck:
	ye = m.G1
	if ye == 0 {
		goto cl
	}
	du = dt
cm:
	yg = m.G1
	if base.B2i32(yg == 0)|base.B2i32(e == 27) != 0 {
		goto cn
	}
	dv = du
co:
	yj = m.G1
	if yj == 0 {
		goto cp
	}
	kI = dv
cq:
	kJ = kI
cr:
	ym = m.G1
	if ym == 0 {
		goto cs
	}
	kL = a3
ct:
	fz = fx
	fA = kJ
	kM = kL
cu:
	yo = m.G1
	if yo == 0 {
		goto cv
	}
	kN = aB
	fB = fz
	fC = fA
	fD = kM
	fE = dl
	fF = dm
	fG = dn
	fH = do
	fI = dp
	fJ = dq
	fK = dr
cw:
	yp = m.G1
	if yp == 0 {
		goto cx
	}
	dw = kN
cy:
	yr = m.G1
	if base.B2i32(yr == 0)|base.B2i32(e == 28) != 0 {
		goto cz
	}
cA:
	yt = m.G1
	if yt == 0 {
		goto cB
	}
	kO = dw
	fL = fB
	fM = fC
	fN = fD
	fO = fE
	fP = fF
	fQ = fG
	fR = fH
	fS = fI
	fT = fJ
	fU = fK
cC:
	yu = m.G1
	if yu == 0 {
		goto cD
	}
	dx = kO
cE:
	yw = m.G1
	if base.B2i32(yw == 0)|base.B2i32(e == 29) != 0 {
		goto cF
	}
cG:
	yy = m.G1
	if yy == 0 {
		goto cH
	}
	kP = dx
	fV = fL
	fW = fM
	fX = fN
	fY = fO
	fZ = fP
	f0 = fQ
	f1 = fR
	f2 = fS
	f3 = fT
	f4 = fU
cI:
	yz = m.G1
	if yz == 0 {
		goto cJ
	}
	dy = kP
cK:
	yB = m.G1
	if base.B2i32(yB == 0)|base.B2i32(e == 30) != 0 {
		goto cL
	}
cM:
	yD = m.G1
	if yD == 0 {
		goto cN
	}
	f5 = dy
	dz = fV
	aC = fW
	a4 = fX
	aD = fY
	a5 = fZ
	a6 = f0
	a7 = f1
	a8 = f2
	a9 = f3
	ba = f4
m:
	yE = m.G1
	if yE == 0 {
		goto cO
	}
	dA = f5
cP:
	yF = m.G1
	if base.B2i32(yF == 0)|base.B2i32(e == 31) != 0 {
		goto cQ
	}
	dD = dA
cR:
	zh = m.G1
	if zh == 0 {
		goto cS
	}
	bL = dz
cT:
	zj = m.G1
	if base.B2i32(zj == 0)|base.B2i32(e == 32) != 0 {
		goto cU
	}
	dH = dD
cV:
	zU = m.G1
	if base.B2i32(zU == 0)|base.B2i32(e == 33) != 0 {
		goto cW
	}
cX:
	An = m.G1
	if An == 0 {
		goto cY
	}
	lb = dH
	gk = bL
	gl = aC
	gm = a4
	gn = aD
	gp = a5
	gq = a6
	gr = a7
	gs = a8
	gt = a9
	gu = ba
cZ:
	Ao = m.G1
	if Ao == 0 {
		goto c0
	}
	dI = lb
c1:
	Aq = m.G1
	if base.B2i32(Aq == 0)|base.B2i32(e == 34) != 0 {
		goto c2
	}
c3:
	As = m.G1
	if As == 0 {
		goto c4
	}
	gv = dI
	dJ = gk
	gw = d
	dK = gl
	aE = c
	dL = gm
	gx = gn
	gy = gp
	gz = gq
	gA = gr
	gB = gs
	gC = gt
	gD = gu
ca:
	At = m.G1
	if base.B2i32(At == 0)|base.B2i32(e == 35) != 0 {
		goto c5
	}
	gH = gv
c6:
	A8 = m.G1
	if A8 == 0 {
		goto c7
	}
c8:
	A9 = m.G1
	if base.B2i32(A9 == 0)|base.B2i32(e == 36) != 0 {
		goto c9
	}
da:
	BC = m.G1
	if BC == 0 {
		goto db
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	lm = m.G2
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(lm))) = lo - 52
	lp = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(lp)))
	lq = *(*int32)(unsafe.Add(a, uint32(D)))
	lr = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ls = *(*int32)(unsafe.Add(a, uint32(D)+12))
	lt = *(*int32)(unsafe.Add(a, uint32(D)+16))
	lu = *(*int32)(unsafe.Add(a, uint32(D)+20))
	lv = *(*int32)(unsafe.Add(a, uint32(D)+24))
	lw = *(*int32)(unsafe.Add(a, uint32(D)+28))
	lx = *(*int32)(unsafe.Add(a, uint32(D)+32))
	ly = *(*int32)(unsafe.Add(a, uint32(D)+36))
	lz = *(*int32)(unsafe.Add(a, uint32(D)+40))
	lA = *(*int32)(unsafe.Add(a, uint32(D)+44))
	lB = *(*int32)(unsafe.Add(a, uint32(D)+48))
	lC = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aa = lq
	Y = lC
	d = lr
	dS = ls
	gJ = lt
	K = lu
	L = lv
	aG = lw
	N = lx
	O = ly
	P = lz
	Q = lA
	R = lB
	goto ad
a:
	BD = m.G2
	BE = *(*int32)(unsafe.Add(a, uint32(BD)))
	*(*int32)(unsafe.Add(a, uint32(BE))) = t
	BF = m.G2
	BG = m.G2
	BH = *(*int32)(unsafe.Add(a, uint32(BG)))
	*(*int32)(unsafe.Add(a, uint32(BF))) = BH + 4
	BI = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(BI)))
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
	BJ = m.G2
	BK = m.G2
	BL = *(*int32)(unsafe.Add(a, uint32(BK)))
	*(*int32)(unsafe.Add(a, uint32(BJ))) = BL + 52
	m.StepsLeft = b
	return 0
ae:
	lE = m.G2
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(lE))) = lG - 4
	lH = m.G2
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	e = lJ
	goto af
ag:
	lL = m.G0
	gK = lL - 80
	m.G0 = gK
	c = gK
	goto ah
ai:
	bQ = 0
	lN = m.G1
	if lN == 2 {
		goto dc
	}
	ab = d
	aH = 18081392
	bd = bQ
	gM = bQ
dd:
	lW = m.G1
	if lW == 2 {
		goto de
	}
	dT = bQ
df:
	l6 = m.G1
	if l6 != 0 {
		goto dg
	}
	aI = base.B2i32(ab == 0)
dh:
	l7 = m.G1
	if l7 == 0 {
		goto di
	}
	gP = bQ
	bS = bd
	bT = aI
dj:
	l9 = m.G1
	if l9 == 0 {
		goto dk
	}
dl:
	ma = m.G1
	gR = 0
	if base.B2i32(ma == gR)|base.B2i32(dT == gR) != 0 {
		goto dm
	}
dn:
	mc = m.G1
	if mc == 0 {
		goto do
	}
dp:
	md = m.G1
	if md == 0 {
		goto dq
	}
	bU = bS
	bV = bT
f:
	mf = m.G1
	if mf == 0 {
		goto dr
	}
	dV = aH
ds:
	mh = m.G1
	if base.B2i32(mh == 0)|base.B2i32(dT == 1) != 0 {
		goto dt
	}
du:
	mj = m.G1
	if mj == 0 {
		goto dv
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	mt = m.G1
	if mt == 1 {
		f = aa
		g = Y
		h = d
		i = dS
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
	bX = gZ
	goto aj
dc:
	lO = m.G2
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = lQ - 16
	lR = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(lR)))
	lS = *(*int32)(unsafe.Add(a, uint32(bR)))
	lT = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	lU = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	lV = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	ab = lS
	aH = lT
	bd = lV
	gM = lU
	goto dd
o:
	mk = m.G2
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = gY
	mm = m.G2
	mn = m.G2
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = mo + 4
	mp = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(mp)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = ab
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = gV
	*(*int32)(unsafe.Add(a, uint32(bW)+8)) = gX
	*(*int32)(unsafe.Add(a, uint32(bW)+12)) = gW
	mq = m.G2
	mr = m.G2
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	*(*int32)(unsafe.Add(a, uint32(mq))) = ms + 16
	gZ = 0
	goto n
de:
	lX = m.G2
	lY = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	*(*int32)(unsafe.Add(a, uint32(lX))) = lZ - 4
	l3 = m.G2
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	dT = l5
	goto df
dg:
	aI = gM
	goto dh
di:
	if aI != 0 {
		bU = bd
		bV = aI
		goto f
	}
	if ab&3 != 0 {
		bU = bd
		bV = aI
		goto f
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if l8&31 != 12 {
		bU = bd
		bV = aI
		goto f
	}
	gN = *(*int32)(unsafe.Add(a, uint32(ab+16)))
	gO = gN & -2
	gP = gO
	bS = gN
	bT = gO
	goto dj
dk:
	dU = gP
dw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aH == dU {
		goto dp
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(dU+52)))
	if gQ != 0 {
		dU = gQ
		goto dw
	}
	goto dl
dm:
	m.StepsLeft = b - 1
	Fn3988(m, bT, aH)
	a = m.M
	b = m.StepsLeft
	mb = m.G1
	if mb == 1 {
		gV = aH
		gW = bS
		gX = bT
		gY = 0
		goto o
	}
	goto dn
do:
	base.Wasm_trap_unreachable()
	for {
	}
dq:
	gS = ab + 20
	if bS&1 != 0 {
		goto dx
	}
	me = *(*int32)(unsafe.Add(a, uint32(gS)))
	gT = me
dy:
	gZ = gT
	goto n
dx:
	gT = gS
	goto dy
dr:
	mg = *(*int32)(unsafe.Add(a, uint32(aH)))
	dV = mg
	goto ds
dt:
	m.StepsLeft = b - 1
	Fn3989(m, ab, dV)
	a = m.M
	b = m.StepsLeft
	gU = 1
	mi = m.G1
	if mi == gU {
		gV = dV
		gW = bU
		gX = bV
		gY = gU
		goto o
	}
	goto du
dv:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	if bX != 0 {
		kN = aa
		fB = Y
		fC = bX
		fD = K
		fE = L
		fF = aG
		fG = N
		fH = O
		fI = P
		fJ = Q
		fK = R
		goto cw
	}
	bY = base.B2i32(aa != 1)
	goto al
am:
	if bY != 0 {
		aQ = aa
		az = Y
		fa = bY
		fb = K
		fc = L
		fd = aG
		S = N
		fe = O
		ff = P
		fg = Q
		fh = R
		goto l
	}
	mw = *(*int32)(unsafe.Add(a, uint32(Y)))
	bZ = mw
	goto an
ao:
	g0 = 0
	my = m.G1
	if my == 2 {
		goto dz
	}
	ac = bZ
dA:
	mF = m.G1
	if mF == 2 {
		goto dB
	}
	g1 = g0
dC:
	mM = m.G1
	if mM != 0 {
		goto dD
	}
	g2 = base.B2i32(ac == 0)
dE:
	mN = m.G1
	if mN == 0 {
		goto dF
	}
dG:
	mP = m.G1
	g3 = 0
	if base.B2i32(mP == g3)|base.B2i32(g1 == g3) != 0 {
		goto dH
	}
	g4 = ac
dI:
	g5 = g4
dJ:
	mS = m.G1
	if mS == 0 {
		goto dK
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	g8 = 1
	m3 = m.G1
	if m3 == g8 {
		f = aa
		g = Y
		h = d
		i = bZ
		j = c
		k = K
		l = L
		n = aG
		o = N
		p = O
		q = P
		r = Q
		s = R
		t = g8
		goto a
	}
	u = g7
	goto ap
dz:
	mz = m.G2
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	*(*int32)(unsafe.Add(a, uint32(mz))) = mB - 4
	mC = m.G2
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	ac = mE
	goto dA
dL:
	mT = m.G2
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	*(*int32)(unsafe.Add(a, uint32(mU))) = 0
	mV = m.G2
	mW = m.G2
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	g6 = 4
	*(*int32)(unsafe.Add(a, uint32(mV))) = mX + g6
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = ac
	m0 = m.G2
	m1 = m.G2
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	*(*int32)(unsafe.Add(a, uint32(m0))) = m2 + g6
	g7 = 0
	goto p
dB:
	mG = m.G2
	mH = m.G2
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	*(*int32)(unsafe.Add(a, uint32(mG))) = mI - 4
	mJ = m.G2
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	g1 = mL
	goto dC
dD:
	g2 = g0
	goto dE
dF:
	if g2 != 0 {
		goto q
	}
	if ac&3 != 0 {
		goto q
	}
	mO = *(*int32)(unsafe.Add(a, uint32(ac)))
	if mO&31 == 7 {
		g5 = ac
		goto dJ
	}
q:
	goto dG
dH:
	m.StepsLeft = b - 1
	mQ = Fn6065(m, ac, 7, 16781379, 3361)
	a = m.M
	b = m.StepsLeft
	mR = m.G1
	if mR == 1 {
		goto dL
	}
	g4 = mQ
	goto dI
dK:
	g7 = g5
	goto p
aq:
	g9 = base.B2i32(u == 2)
	if u == 2 {
		aQ = aa
		az = Y
		fa = g9
		fb = K
		fc = L
		fd = u
		S = N
		fe = O
		ff = P
		fg = Q
		fh = R
		goto l
	}
	be = g9
	goto ar
as:
	b0 = 0
	m6 = m.G1
	if m6 == 2 {
		goto dM
	}
	ad = d
	aJ = 18081392
	bf = b0
	ha = b0
dN:
	nf = m.G1
	if nf == 2 {
		goto dO
	}
	dW = b0
dP:
	nm = m.G1
	if nm != 0 {
		goto dQ
	}
	aK = base.B2i32(ad == 0)
dR:
	nn = m.G1
	if nn == 0 {
		goto dS
	}
	hd = b0
	b2 = bf
	b3 = aK
dT:
	np = m.G1
	if np == 0 {
		goto dU
	}
dV:
	nq = m.G1
	hf = 0
	if base.B2i32(nq == hf)|base.B2i32(dW == hf) != 0 {
		goto dW
	}
dX:
	ns = m.G1
	if ns == 0 {
		goto dY
	}
dZ:
	nt = m.G1
	if nt == 0 {
		goto d0
	}
	b4 = b2
	b5 = b3
g:
	nv = m.G1
	if nv == 0 {
		goto d1
	}
	dY = aJ
d2:
	nx = m.G1
	if base.B2i32(nx == 0)|base.B2i32(dW == 1) != 0 {
		goto d3
	}
d4:
	nz = m.G1
	if nz == 0 {
		goto d5
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	nJ = m.G1
	if nJ == 1 {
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
	b7 = hn
	goto at
dM:
	m7 = m.G2
	m8 = m.G2
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	*(*int32)(unsafe.Add(a, uint32(m7))) = m9 - 16
	na = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(na)))
	nb = *(*int32)(unsafe.Add(a, uint32(b1)))
	nc = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	nd = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	ne = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	ad = nb
	aJ = nc
	bf = ne
	ha = nd
	goto dN
s:
	nA = m.G2
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	*(*int32)(unsafe.Add(a, uint32(nB))) = hm
	nC = m.G2
	nD = m.G2
	nE = *(*int32)(unsafe.Add(a, uint32(nD)))
	*(*int32)(unsafe.Add(a, uint32(nC))) = nE + 4
	nF = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(nF)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = ad
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = hj
	*(*int32)(unsafe.Add(a, uint32(b6)+8)) = hl
	*(*int32)(unsafe.Add(a, uint32(b6)+12)) = hk
	nG = m.G2
	nH = m.G2
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	*(*int32)(unsafe.Add(a, uint32(nG))) = nI + 16
	hn = 0
	goto r
dO:
	ng = m.G2
	nh = m.G2
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	*(*int32)(unsafe.Add(a, uint32(ng))) = ni - 4
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	dW = nl
	goto dP
dQ:
	aK = ha
	goto dR
dS:
	if aK != 0 {
		b4 = bf
		b5 = aK
		goto g
	}
	if ad&3 != 0 {
		b4 = bf
		b5 = aK
		goto g
	}
	no = *(*int32)(unsafe.Add(a, uint32(ad)))
	if no&31 != 12 {
		b4 = bf
		b5 = aK
		goto g
	}
	hb = *(*int32)(unsafe.Add(a, uint32(ad+16)))
	hc = hb & -2
	hd = hc
	b2 = hb
	b3 = hc
	goto dT
dU:
	dX = hd
d6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aJ == dX {
		goto dZ
	}
	he = *(*int32)(unsafe.Add(a, uint32(dX+52)))
	if he != 0 {
		dX = he
		goto d6
	}
	goto dV
dW:
	m.StepsLeft = b - 1
	Fn3988(m, b3, aJ)
	a = m.M
	b = m.StepsLeft
	nr = m.G1
	if nr == 1 {
		hj = aJ
		hk = b2
		hl = b3
		hm = 0
		goto s
	}
	goto dX
dY:
	base.Wasm_trap_unreachable()
	for {
	}
d0:
	hg = ad + 20
	if b2&1 != 0 {
		goto d7
	}
	nu = *(*int32)(unsafe.Add(a, uint32(hg)))
	hh = nu
d8:
	hn = hh
	goto r
d7:
	hh = hg
	goto d8
d1:
	nw = *(*int32)(unsafe.Add(a, uint32(aJ)))
	dY = nw
	goto d2
d3:
	m.StepsLeft = b - 1
	Fn3989(m, ad, dY)
	a = m.M
	b = m.StepsLeft
	hi = 1
	ny = m.G1
	if ny == hi {
		hj = dY
		hk = b4
		hl = b5
		hm = hi
		goto s
	}
	goto d4
d5:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	if b7 != 0 {
		kO = b7
		fL = Y
		fM = be
		fN = K
		fO = L
		fP = u
		fQ = N
		fR = O
		fS = P
		fT = Q
		fU = R
		goto cC
	}
	ho = *(*int32)(unsafe.Add(a, uint32(u)))
	if ho&8192 != 0 {
		goto d9
	}
	hq = u + 12
	nL = *(*int32)(unsafe.Add(a, uint32(hq)))
	hr = hq
	hs = nL
ea:
	dZ = hr
	aL = hs
	goto av
d9:
	hp = int32(uint32(ho) >> 15)
	hr = hp
	hs = hp & 127
	goto ea
aw:
	m.StepsLeft = b - 1
	nN = Fn4561(m, 108)
	a = m.M
	b = m.StepsLeft
	nO = m.G1
	if nO == 1 {
		f = dZ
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
	y = nN
	goto ax
ay:
	ht = 17012021
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = ht
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = ht
	bO = 0
	*(*int64)(unsafe.Add(a, uint32(y))) = bO
	hu = 0
	*(*int32)(unsafe.Add(a, uint32(y)+52)) = hu
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = bO
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = bO
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = bO
	*(*int64)(unsafe.Add(a, uint32(y)+40)) = bO
	*(*int32)(unsafe.Add(a, uint32(y)+60)) = hu
	d0 = 1
	nQ = base.B2i32(d0 < aL)
	if d0 < aL {
		goto eb
	}
	d1 = d0
ec:
	*(*int32)(unsafe.Add(a, uint32(y)+56)) = d1
	b8 = d1
	d2 = nQ
	goto az
eb:
	d1 = aL
	goto ec
aA:
	m.StepsLeft = b - 1
	nS = Fn4506(m, b8, 24)
	a = m.M
	b = m.StepsLeft
	nT = m.G1
	if nT == 1 {
		f = y
		g = b8
		h = d
		i = d2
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
	d3 = nS
	goto aB
aC:
	bP = 0
	*(*int64)(unsafe.Add(a, uint32(y)+76)) = bP
	*(*int64)(unsafe.Add(a, uint32(y)+84)) = bP
	*(*int64)(unsafe.Add(a, uint32(y)+92)) = bP
	*(*int64)(unsafe.Add(a, uint32(y)+100)) = bP
	*(*int32)(unsafe.Add(a, uint32(y)+72)) = 3
	*(*int64)(unsafe.Add(a, uint32(y)+64)) = bP
	*(*int32)(unsafe.Add(a, uint32(y)+48)) = d3
	*(*int32)(unsafe.Add(a, uint32(d+20))) = y
	d4 = 0
	hv = d4
	hw = d4
	hx = d4
	hy = 1
	x = u + 12
	goto aD
aF:
	hB = *(*int32)(unsafe.Add(a, uint32(u)))
	hC = 0
	hD = base.B2i32(hB&8192 == hC)
	if hD == hC {
		goto ed
	}
	nW = *(*int32)(unsafe.Add(a, uint32(x)))
	hE = nW
ee:
	b9 = base.B2i32(hE <= v)
	ca = hD
	goto aG
ed:
	hE = int32(uint32(hB)>>15) & 127
	goto ee
aH:
	if b9 != 0 {
		bD = z
		jR = v
		jS = b9
		e3 = ca
		e4 = bg
		e5 = B
		e6 = ae
		e7 = G
		c0 = w
		goto bI
	}
	hF = *(*int32)(unsafe.Add(a, uint32(u)))
	if hF&8192 != 0 {
		goto ef
	}
	nY = *(*int32)(unsafe.Add(a, uint32(u+20)))
	nZ = *(*int32)(unsafe.Add(a, uint32(u+12)))
	hG = nY
	cb = nZ
eg:
	d5 = 2
	if cb == 0 {
		bh = d5
		goto h
	}
	if v < 0 {
		goto eh
	}
	if cb <= v {
		bh = d5
		goto h
	}
	hI = v
ei:
	n0 = *(*int32)(unsafe.Add(a, uint32(hG+hI<<2)))
	bh = n0
h:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bh
	cc = bh
	goto aI
ef:
	hG = u + 12
	cb = int32(uint32(hF)>>15) & 127
	goto eg
eh:
	hH = cb + v
	if 0 <= hH {
		hI = hH
		goto ei
	}
	bh = d5
	goto h
aJ:
	hJ = 0
	n2 = m.G1
	if n2 == 2 {
		goto ej
	}
	af = cc
ek:
	n9 = m.G1
	if n9 == 2 {
		goto el
	}
	hK = hJ
em:
	og = m.G1
	if og != 0 {
		goto en
	}
	hL = base.B2i32(af == 0)
eo:
	oh = m.G1
	if oh == 0 {
		goto ep
	}
eq:
	oj = m.G1
	hM = 0
	if base.B2i32(oj == hM)|base.B2i32(hK == hM) != 0 {
		goto er
	}
	hN = af
es:
	hO = hN
et:
	om = m.G1
	if om == 0 {
		goto eu
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ox = m.G1
	if ox == 1 {
		f = z
		g = v
		h = d
		i = cc
		j = c
		k = ca
		l = bg
		n = u
		o = B
		p = ae
		q = G
		r = w
		s = x
		t = 5
		goto a
	}
	A = hQ
	goto aK
ej:
	n3 = m.G2
	n4 = m.G2
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	*(*int32)(unsafe.Add(a, uint32(n3))) = n5 - 4
	n6 = m.G2
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	af = n8
	goto ek
ev:
	on = m.G2
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	*(*int32)(unsafe.Add(a, uint32(oo))) = 0
	op = m.G2
	oq = m.G2
	or = *(*int32)(unsafe.Add(a, uint32(oq)))
	hP = 4
	*(*int32)(unsafe.Add(a, uint32(op))) = or + hP
	os = m.G2
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	*(*int32)(unsafe.Add(a, uint32(ot))) = af
	ou = m.G2
	ov = m.G2
	ow = *(*int32)(unsafe.Add(a, uint32(ov)))
	*(*int32)(unsafe.Add(a, uint32(ou))) = ow + hP
	hQ = 0
	goto t
el:
	oa = m.G2
	ob = m.G2
	oc = *(*int32)(unsafe.Add(a, uint32(ob)))
	*(*int32)(unsafe.Add(a, uint32(oa))) = oc - 4
	od = m.G2
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	of = *(*int32)(unsafe.Add(a, uint32(oe)))
	hK = of
	goto em
en:
	hL = hJ
	goto eo
ep:
	if hL != 0 {
		goto u
	}
	if af&3 != 0 {
		goto u
	}
	oi = *(*int32)(unsafe.Add(a, uint32(af)))
	if oi&31 == 7 {
		hO = af
		goto et
	}
u:
	goto eq
er:
	m.StepsLeft = b - 1
	ok = Fn6065(m, af, 7, 16781379, 3361)
	a = m.M
	b = m.StepsLeft
	ol = m.G1
	if ol == 1 {
		goto ev
	}
	hN = ok
	goto es
eu:
	hQ = hO
	goto t
aL:
	cd = cc
	goto aM
aN:
	if cd != 0 {
		i5 = cd
		i6 = A
		ey = bg
		ez = ae
		eA = G
		goto bp
	}
	hR = *(*int32)(unsafe.Add(a, uint32(A)))
	hS = 0
	d6 = base.B2i32(hR&8192 == hS)
	if d6 == hS {
		goto ew
	}
	oA = *(*int32)(unsafe.Add(a, uint32(A+12)))
	d7 = oA
ex:
	oB = base.B2i32(d7 != 2)
	if d7 != 2 {
		kP = z
		fV = v
		fW = oB
		fX = A
		fY = d6
		fZ = u
		f0 = B
		f1 = ae
		f2 = G
		f3 = w
		f4 = x
		goto cI
	}
	hT = *(*int32)(unsafe.Add(a, uint32(A)))
	if hT&8192 != 0 {
		goto ey
	}
	oC = *(*int32)(unsafe.Add(a, uint32(A+20)))
	oD = *(*int32)(unsafe.Add(a, uint32(A+12)))
	hU = oC
	d8 = oD
ez:
	hV = 2
	if d8 == 0 {
		ce = hV
		goto v
	}
	if d8 <= 0 {
		ce = hV
		goto v
	}
	oE = *(*int32)(unsafe.Add(a, uint32(hU+0)))
	ce = oE
v:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ce
	cf = ce
	d9 = d6
	goto aO
ew:
	d7 = int32(uint32(hR)>>15) & 127
	goto ex
ey:
	hU = A + 12
	d8 = int32(uint32(hT)>>15) & 127
	goto ez
aP:
	m.StepsLeft = b - 1
	oG = Fn3535(m, cf)
	a = m.M
	b = m.StepsLeft
	oH = m.G1
	if oH == 1 {
		f = z
		g = v
		h = d
		i = cf
		j = c
		k = A
		l = d9
		n = u
		o = B
		p = ae
		q = G
		r = w
		s = x
		t = 6
		goto a
	}
	aM = oG
	goto aQ
aR:
	ap = d9
	goto aS
aT:
	if ap == 0 {
		goto eA
	}
	hY = ae
eB:
	cg = c + 72
	ch = hY
	goto aU
eA:
	hW = 0
	if aM < hW {
		bi = hW
		goto w
	}
	hX = aM & 16777215
	oK = *(*int32)(unsafe.Add(a, _consts[90]))
	if oK <= hX {
		bi = 0
		goto w
	}
	oL = *(*int32)(unsafe.Add(a, uint32(hX<<4)+uint32(_consts[91])))
	bi = oL
w:
	if bi != 0 {
		is = aM
		el = bi
		goto a4
	}
	hY = bi
	goto eB
aV:
	ea = 0
	oN = m.G1
	if oN == 2 {
		goto eC
	}
	ci = cg
	h0 = ea
eD:
	oU = m.G1
	if oU == 2 {
		goto eE
	}
	h1 = ea
eF:
	o1 = m.G1
	if o1 == 0 {
		goto eG
	}
	aq = h0
	h3 = ea
eH:
	o2 = m.G1
	if o2 == 0 {
		goto eI
	}
eJ:
	o4 = m.G1
	h4 = 0
	if base.B2i32(o4 == h4)|base.B2i32(h1 == h4) != 0 {
		goto eK
	}
	eb = aq
eL:
	o7 = m.G1
	if o7 == 0 {
		goto eM
	}
eN:
	h5 = eb
eO:
	o8 = m.G1
	if o8 == 0 {
		goto eP
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	pi = m.G1
	if pi == 1 {
		f = z
		g = v
		h = d
		i = cg
		j = c
		k = A
		l = ap
		n = u
		o = B
		p = ch
		q = G
		r = w
		s = x
		t = 7
		goto a
	}
	cj = h7
	goto aW
eC:
	oO = m.G2
	oP = m.G2
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	*(*int32)(unsafe.Add(a, uint32(oO))) = oQ - 8
	oR = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(oR)))
	oS = *(*int32)(unsafe.Add(a, uint32(hZ)))
	oT = *(*int32)(unsafe.Add(a, uint32(hZ)+4))
	ci = oS
	h0 = oT
	goto eD
eQ:
	o9 = m.G2
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	*(*int32)(unsafe.Add(a, uint32(pa))) = 0
	pb = m.G2
	pc = m.G2
	pd = *(*int32)(unsafe.Add(a, uint32(pc)))
	*(*int32)(unsafe.Add(a, uint32(pb))) = pd + 4
	pe = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(pe)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = ci
	*(*int32)(unsafe.Add(a, uint32(h6)+4)) = aq
	pf = m.G2
	pg = m.G2
	ph = *(*int32)(unsafe.Add(a, uint32(pg)))
	*(*int32)(unsafe.Add(a, uint32(pf))) = ph + 8
	h7 = 0
	goto x
eE:
	oV = m.G2
	oW = m.G2
	oX = *(*int32)(unsafe.Add(a, uint32(oW)))
	*(*int32)(unsafe.Add(a, uint32(oV))) = oX - 4
	oY = m.G2
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)))
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	h1 = o0
	goto eF
eG:
	h2 = *(*int32)(unsafe.Add(a, uint32(ci)))
	aq = h2
	h3 = base.B2i32(h2 == 0)
	goto eH
eI:
	if h3 != 0 {
		goto y
	}
	if aq&3 != 0 {
		goto y
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if o3&31 == 5 {
		h5 = aq
		goto eO
	}
y:
	goto eJ
eK:
	m.StepsLeft = b - 1
	o5 = Fn6063(m, aq, 5, 16860276, 3377)
	a = m.M
	b = m.StepsLeft
	o6 = m.G1
	if o6 == 1 {
		goto eQ
	}
	eb = o5
	goto eL
eM:
	*(*int32)(unsafe.Add(a, uint32(ci))) = eb
	goto eN
eP:
	h7 = h5
	goto x
aX:
	h8 = 0
	pk = m.G1
	if pk == 2 {
		goto eR
	}
	ar = cj
	ia = h8
eS:
	pr = m.G1
	if pr == 2 {
		goto eT
	}
	ib = h8
eU:
	py = m.G1
	if py == 0 {
		goto eV
	}
	ec = ia
eW:
	pA = m.G1
	if pA == 0 {
		goto eX
	}
	ed = ec
eY:
	pC = m.G1
	ic = 0
	if base.B2i32(pC == ic)|base.B2i32(ib == ic) != 0 {
		goto eZ
	}
	ie = ar
e0:
	ig = ie
e1:
	pF = m.G1
	if pF == 0 {
		goto e2
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	pP = m.G1
	if pP == 1 {
		f = z
		g = v
		h = d
		i = cj
		j = c
		k = A
		l = ap
		n = u
		o = B
		p = ch
		q = G
		r = w
		s = x
		t = 8
		goto a
	}
	ee = ii
	goto aY
eR:
	pl = m.G2
	pm = m.G2
	pn = *(*int32)(unsafe.Add(a, uint32(pm)))
	*(*int32)(unsafe.Add(a, uint32(pl))) = pn - 8
	po = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(po)))
	pp = *(*int32)(unsafe.Add(a, uint32(h9)))
	pq = *(*int32)(unsafe.Add(a, uint32(h9)+4))
	ar = pp
	ia = pq
	goto eS
e3:
	pG = m.G2
	pH = *(*int32)(unsafe.Add(a, uint32(pG)))
	*(*int32)(unsafe.Add(a, uint32(pH))) = 0
	pI = m.G2
	pJ = m.G2
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)))
	*(*int32)(unsafe.Add(a, uint32(pI))) = pK + 4
	pL = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(pL)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ar
	*(*int32)(unsafe.Add(a, uint32(ih)+4)) = ed
	pM = m.G2
	pN = m.G2
	pO = *(*int32)(unsafe.Add(a, uint32(pN)))
	*(*int32)(unsafe.Add(a, uint32(pM))) = pO + 8
	ii = 0
	goto z
eT:
	ps = m.G2
	pt = m.G2
	pu = *(*int32)(unsafe.Add(a, uint32(pt)))
	*(*int32)(unsafe.Add(a, uint32(ps))) = pu - 4
	pv = m.G2
	pw = *(*int32)(unsafe.Add(a, uint32(pv)))
	px = *(*int32)(unsafe.Add(a, uint32(pw)))
	ib = px
	goto eU
eV:
	pz = *(*int32)(unsafe.Add(a, uint32(ar)))
	ec = base.B2i32(pz&18432 == 2048)
	goto eW
eX:
	if ec != 0 {
		ig = ar
		goto e1
	}
	m.StepsLeft = b - 1
	pB = Fn6026(m, ar)
	a = m.M
	b = m.StepsLeft
	ed = pB
	goto eY
eZ:
	id = 1
	m.StepsLeft = b - 1
	pD = Fn7501(m, ed, ar, id)
	a = m.M
	b = m.StepsLeft
	pE = m.G1
	if pE == id {
		goto e3
	}
	ie = pD
	goto e0
e2:
	ii = ig
	goto z
aZ:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ee
	ck = c + 72
	cl = 0
	goto a0
a1:
	cm = 0
	pS = m.G1
	if pS == 2 {
		goto e4
	}
	bj = ck
	ij = cm
	ik = cm
e5:
	p0 = m.G1
	if p0 == 2 {
		goto e6
	}
	bk = cm
e7:
	p7 = m.G1
	if p7 == 0 {
		goto e8
	}
	as = ij
	in = cm
	bl = ik
e9:
	p9 = m.G1
	if p9 == 0 {
		goto fa
	}
fb:
	qb = m.G1
	io = 0
	if base.B2i32(qb == io)|base.B2i32(bk == io) != 0 {
		goto fc
	}
	eg = as
fd:
	qe = m.G1
	if qe == 0 {
		goto fe
	}
ff:
	cn = eg
fg:
	qf = m.G1
	if qf != 0 {
		goto fh
	}
	bm = bl + 12
fi:
	qg = m.G1
	if base.B2i32(qg == 0)|base.B2i32(bk == 1) != 0 {
		goto fj
	}
	co = cn
fk:
	qj = m.G1
	if qj == 0 {
		goto fl
	}
	cp = co
fm:
	ql = m.G1
	if base.B2i32(ql == 0)|base.B2i32(bk == 2) != 0 {
		goto fn
	}
fo:
	qn = m.G1
	if qn == 0 {
		goto fp
	}
	eh = cp
fq:
	qo = m.G1
	if qo == 0 {
		goto fr
	}
	ei = eh
fs:
	qp = m.G1
	if base.B2i32(qp == 0)|base.B2i32(bk == 3) != 0 {
		goto ft
	}
fu:
	qr = m.G1
	if qr == 0 {
		goto fv
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	qB = m.G1
	if qB == 1 {
		f = z
		g = v
		h = d
		i = ck
		j = c
		k = A
		l = ap
		n = u
		o = B
		p = cl
		q = G
		r = w
		s = x
		t = 9
		goto a
	}
	ek = ir
	goto a2
e4:
	pT = m.G2
	pU = m.G2
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	*(*int32)(unsafe.Add(a, uint32(pT))) = pV - 12
	pW = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(pW)))
	pX = *(*int32)(unsafe.Add(a, uint32(ef)))
	pY = *(*int32)(unsafe.Add(a, uint32(ef)+4))
	pZ = *(*int32)(unsafe.Add(a, uint32(ef)+8))
	bj = pX
	ij = pY
	ik = pZ
	goto e5
b:
	qs = m.G2
	qt = *(*int32)(unsafe.Add(a, uint32(qs)))
	*(*int32)(unsafe.Add(a, uint32(qt))) = cs
	qu = m.G2
	qv = m.G2
	qw = *(*int32)(unsafe.Add(a, uint32(qv)))
	*(*int32)(unsafe.Add(a, uint32(qu))) = qw + 4
	qx = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(qx)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = cq
	*(*int32)(unsafe.Add(a, uint32(ej)+4)) = cr
	*(*int32)(unsafe.Add(a, uint32(ej)+8)) = bl
	qy = m.G2
	qz = m.G2
	qA = *(*int32)(unsafe.Add(a, uint32(qz)))
	*(*int32)(unsafe.Add(a, uint32(qy))) = qA + 12
	ir = 0
	goto A
e6:
	p1 = m.G2
	p2 = m.G2
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)))
	*(*int32)(unsafe.Add(a, uint32(p1))) = p3 - 4
	p4 = m.G2
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)))
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)))
	bk = p6
	goto e7
e8:
	p8 = m.G0
	il = p8 - 16
	m.G0 = il
	im = *(*int32)(unsafe.Add(a, uint32(bj)))
	as = im
	in = base.B2i32(im == 0)
	bl = il
	goto e9
fa:
	if in != 0 {
		goto B
	}
	if as&3 != 0 {
		goto B
	}
	qa = *(*int32)(unsafe.Add(a, uint32(as)))
	if qa&31 == 5 {
		cn = as
		goto fg
	}
B:
	goto fb
fc:
	m.StepsLeft = b - 1
	qc = Fn6063(m, as, 5, 16860276, 3377)
	a = m.M
	b = m.StepsLeft
	qd = m.G1
	if qd == 1 {
		cq = bj
		cr = as
		cs = 0
		goto b
	}
	eg = qc
	goto fd
fe:
	*(*int32)(unsafe.Add(a, uint32(bj))) = eg
	goto ff
fh:
	bm = bj
	goto fi
fj:
	m.StepsLeft = b - 1
	qh = Fn7583(m, cn, bm)
	a = m.M
	b = m.StepsLeft
	ip = 1
	qi = m.G1
	if qi == ip {
		cq = bm
		cr = cn
		cs = ip
		goto b
	}
	co = qh
	goto fk
fl:
	if co != 0 {
		eh = co
		goto fq
	}
	iq = *(*int32)(unsafe.Add(a, _consts[92]))
	qk = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	if qk != 0 {
		ei = iq
		goto fs
	}
	cp = iq
	goto fm
fn:
	m.StepsLeft = b - 1
	Fn3962(m, cp, 16867534, 0)
	a = m.M
	b = m.StepsLeft
	qm = m.G1
	if qm == 1 {
		cq = bm
		cr = cp
		cs = 2
		goto b
	}
	goto fo
fp:
	base.Wasm_trap_unreachable()
	for {
	}
fr:
	m.G0 = bl + 16
	ir = eh
	goto A
ft:
	m.StepsLeft = b - 1
	Fn3962(m, ei, 16831703, 0)
	a = m.M
	b = m.StepsLeft
	qq = m.G1
	if qq == 1 {
		cq = bm
		cr = ei
		cs = 3
		goto b
	}
	goto fu
fv:
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	qE = *(*int32)(unsafe.Add(a, uint32(el+4)))
	it = qE
	goto a6
a7:
	iu = *(*int32)(unsafe.Add(a, uint32(A)))
	if iu&8192 != 0 {
		goto fw
	}
	qG = *(*int32)(unsafe.Add(a, uint32(A+20)))
	qH = *(*int32)(unsafe.Add(a, uint32(A+12)))
	iv = qG
	em = qH
fx:
	iw = 2
	if em == 0 {
		ct = iw
		goto C
	}
	if em <= 1 {
		ct = iw
		goto C
	}
	qI = *(*int32)(unsafe.Add(a, uint32(iv+4)))
	ct = qI
C:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ct
	cu = ct
	goto a8
fw:
	iv = A + 12
	em = int32(uint32(iu)>>15) & 127
	goto fx
a9:
	m.StepsLeft = b - 1
	qK = Fn3535(m, cu)
	a = m.M
	b = m.StepsLeft
	qL = m.G1
	if qL == 1 {
		f = z
		g = v
		h = d
		i = ag
		j = c
		k = cu
		l = ap
		n = u
		o = B
		p = ah
		q = G
		r = w
		s = x
		t = 10
		goto a
	}
	aN = qK
	goto ba
bb:
	at = ap
	goto bc
bd:
	if at == 0 {
		goto fy
	}
	iz = G
fz:
	cv = c + 68
	cw = iz
	goto be
fy:
	ix = 0
	if aN < ix {
		bn = ix
		goto D
	}
	iy = aN & 16777215
	qO = *(*int32)(unsafe.Add(a, _consts[90]))
	if qO <= iy {
		bn = 0
		goto D
	}
	qP = *(*int32)(unsafe.Add(a, uint32(iy<<4)+uint32(_consts[91])))
	bn = qP
D:
	if bn != 0 {
		i2 = aN
		i3 = at
		cH = bn
		goto bn
	}
	iz = bn
	goto fz
bf:
	en = 0
	qR = m.G1
	if qR == 2 {
		goto fA
	}
	cx = cv
	iB = en
fB:
	qY = m.G1
	if qY == 2 {
		goto fC
	}
	iC = en
fD:
	q5 = m.G1
	if q5 == 0 {
		goto fE
	}
	au = iB
	iE = en
fF:
	q6 = m.G1
	if q6 == 0 {
		goto fG
	}
fH:
	q8 = m.G1
	iF = 0
	if base.B2i32(q8 == iF)|base.B2i32(iC == iF) != 0 {
		goto fI
	}
	eo = au
fJ:
	rb = m.G1
	if rb == 0 {
		goto fK
	}
fL:
	iG = eo
fM:
	rc = m.G1
	if rc == 0 {
		goto fN
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	rm = m.G1
	if rm == 1 {
		f = z
		g = v
		h = d
		i = ag
		j = c
		k = cv
		l = at
		n = u
		o = B
		p = ah
		q = cw
		r = w
		s = x
		t = 11
		goto a
	}
	cy = iI
	goto bg
fA:
	qS = m.G2
	qT = m.G2
	qU = *(*int32)(unsafe.Add(a, uint32(qT)))
	*(*int32)(unsafe.Add(a, uint32(qS))) = qU - 8
	qV = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(qV)))
	qW = *(*int32)(unsafe.Add(a, uint32(iA)))
	qX = *(*int32)(unsafe.Add(a, uint32(iA)+4))
	cx = qW
	iB = qX
	goto fB
fO:
	rd = m.G2
	re = *(*int32)(unsafe.Add(a, uint32(rd)))
	*(*int32)(unsafe.Add(a, uint32(re))) = 0
	rf = m.G2
	rg = m.G2
	rh = *(*int32)(unsafe.Add(a, uint32(rg)))
	*(*int32)(unsafe.Add(a, uint32(rf))) = rh + 4
	ri = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(ri)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = cx
	*(*int32)(unsafe.Add(a, uint32(iH)+4)) = au
	rj = m.G2
	rk = m.G2
	rl = *(*int32)(unsafe.Add(a, uint32(rk)))
	*(*int32)(unsafe.Add(a, uint32(rj))) = rl + 8
	iI = 0
	goto E
fC:
	qZ = m.G2
	q0 = m.G2
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)))
	*(*int32)(unsafe.Add(a, uint32(qZ))) = q1 - 4
	q2 = m.G2
	q3 = *(*int32)(unsafe.Add(a, uint32(q2)))
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)))
	iC = q4
	goto fD
fE:
	iD = *(*int32)(unsafe.Add(a, uint32(cx)))
	au = iD
	iE = base.B2i32(iD == 0)
	goto fF
fG:
	if iE != 0 {
		goto F
	}
	if au&3 != 0 {
		goto F
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(au)))
	if q7&31 == 5 {
		iG = au
		goto fM
	}
F:
	goto fH
fI:
	m.StepsLeft = b - 1
	q9 = Fn6063(m, au, 5, 16860276, 3377)
	a = m.M
	b = m.StepsLeft
	ra = m.G1
	if ra == 1 {
		goto fO
	}
	eo = q9
	goto fJ
fK:
	*(*int32)(unsafe.Add(a, uint32(cx))) = eo
	goto fL
fN:
	iI = iG
	goto E
bh:
	iJ = 0
	ro = m.G1
	if ro == 2 {
		goto fP
	}
	av = cy
	iL = iJ
fQ:
	rv = m.G1
	if rv == 2 {
		goto fR
	}
	iM = iJ
fS:
	rC = m.G1
	if rC == 0 {
		goto fT
	}
	ep = iL
fU:
	rE = m.G1
	if rE == 0 {
		goto fV
	}
	eq = ep
fW:
	rG = m.G1
	iN = 0
	if base.B2i32(rG == iN)|base.B2i32(iM == iN) != 0 {
		goto fX
	}
	iP = av
fY:
	iQ = iP
fZ:
	rJ = m.G1
	if rJ == 0 {
		goto f0
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	rT = m.G1
	if rT == 1 {
		f = z
		g = v
		h = d
		i = ag
		j = c
		k = cy
		l = at
		n = u
		o = B
		p = ah
		q = cw
		r = w
		s = x
		t = 12
		goto a
	}
	er = iS
	goto bi
fP:
	rp = m.G2
	rq = m.G2
	rr = *(*int32)(unsafe.Add(a, uint32(rq)))
	*(*int32)(unsafe.Add(a, uint32(rp))) = rr - 8
	rs = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(rs)))
	rt = *(*int32)(unsafe.Add(a, uint32(iK)))
	ru = *(*int32)(unsafe.Add(a, uint32(iK)+4))
	av = rt
	iL = ru
	goto fQ
f1:
	rK = m.G2
	rL = *(*int32)(unsafe.Add(a, uint32(rK)))
	*(*int32)(unsafe.Add(a, uint32(rL))) = 0
	rM = m.G2
	rN = m.G2
	rO = *(*int32)(unsafe.Add(a, uint32(rN)))
	*(*int32)(unsafe.Add(a, uint32(rM))) = rO + 4
	rP = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(rP)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = av
	*(*int32)(unsafe.Add(a, uint32(iR)+4)) = eq
	rQ = m.G2
	rR = m.G2
	rS = *(*int32)(unsafe.Add(a, uint32(rR)))
	*(*int32)(unsafe.Add(a, uint32(rQ))) = rS + 8
	iS = 0
	goto G
fR:
	rw = m.G2
	rx = m.G2
	ry = *(*int32)(unsafe.Add(a, uint32(rx)))
	*(*int32)(unsafe.Add(a, uint32(rw))) = ry - 4
	rz = m.G2
	rA = *(*int32)(unsafe.Add(a, uint32(rz)))
	rB = *(*int32)(unsafe.Add(a, uint32(rA)))
	iM = rB
	goto fS
fT:
	rD = *(*int32)(unsafe.Add(a, uint32(av)))
	ep = base.B2i32(rD&18432 == 2048)
	goto fU
fV:
	if ep != 0 {
		iQ = av
		goto fZ
	}
	m.StepsLeft = b - 1
	rF = Fn6026(m, av)
	a = m.M
	b = m.StepsLeft
	eq = rF
	goto fW
fX:
	iO = 1
	m.StepsLeft = b - 1
	rH = Fn7501(m, eq, av, iO)
	a = m.M
	b = m.StepsLeft
	rI = m.G1
	if rI == iO {
		goto f1
	}
	iP = rH
	goto fY
f0:
	iS = iQ
	goto G
bj:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = er
	bo = c + 68
	cz = 0
	goto bk
bl:
	cA = 0
	rW = m.G1
	if rW == 2 {
		goto f2
	}
	bp = bo
	iT = cA
	iU = cA
f3:
	r4 = m.G1
	if r4 == 2 {
		goto f4
	}
	bq = cA
f5:
	sb = m.G1
	if sb == 0 {
		goto f6
	}
	aw = iT
	iX = cA
	br = iU
f7:
	sd = m.G1
	if sd == 0 {
		goto f8
	}
f9:
	sf = m.G1
	iY = 0
	if base.B2i32(sf == iY)|base.B2i32(bq == iY) != 0 {
		goto ga
	}
	et = aw
gb:
	si = m.G1
	if si == 0 {
		goto gc
	}
gd:
	cB = et
ge:
	sj = m.G1
	if sj != 0 {
		goto gf
	}
	bs = br + 12
gg:
	sk = m.G1
	if base.B2i32(sk == 0)|base.B2i32(bq == 1) != 0 {
		goto gh
	}
	cC = cB
gi:
	sn = m.G1
	if sn == 0 {
		goto gj
	}
	cD = cC
gk:
	sp = m.G1
	if base.B2i32(sp == 0)|base.B2i32(bq == 2) != 0 {
		goto gl
	}
gm:
	sr = m.G1
	if sr == 0 {
		goto gn
	}
	eu = cD
gp:
	ss = m.G1
	if ss == 0 {
		goto gq
	}
	ev = eu
gr:
	st = m.G1
	if base.B2i32(st == 0)|base.B2i32(bq == 3) != 0 {
		goto gs
	}
gt:
	sv = m.G1
	if sv == 0 {
		goto gu
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	sF = m.G1
	if sF == 1 {
		f = z
		g = v
		h = d
		i = ag
		j = c
		k = bo
		l = at
		n = u
		o = B
		p = ah
		q = cz
		r = w
		s = x
		t = 13
		goto a
	}
	ex = i1
	goto bm
f2:
	rX = m.G2
	rY = m.G2
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)))
	*(*int32)(unsafe.Add(a, uint32(rX))) = rZ - 12
	r0 = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(r0)))
	r1 = *(*int32)(unsafe.Add(a, uint32(es)))
	r2 = *(*int32)(unsafe.Add(a, uint32(es)+4))
	r3 = *(*int32)(unsafe.Add(a, uint32(es)+8))
	bp = r1
	iT = r2
	iU = r3
	goto f3
c:
	sw = m.G2
	sx = *(*int32)(unsafe.Add(a, uint32(sw)))
	*(*int32)(unsafe.Add(a, uint32(sx))) = cG
	sy = m.G2
	sz = m.G2
	sA = *(*int32)(unsafe.Add(a, uint32(sz)))
	*(*int32)(unsafe.Add(a, uint32(sy))) = sA + 4
	sB = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(sB)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = cE
	*(*int32)(unsafe.Add(a, uint32(ew)+4)) = cF
	*(*int32)(unsafe.Add(a, uint32(ew)+8)) = br
	sC = m.G2
	sD = m.G2
	sE = *(*int32)(unsafe.Add(a, uint32(sD)))
	*(*int32)(unsafe.Add(a, uint32(sC))) = sE + 12
	i1 = 0
	goto H
f4:
	r5 = m.G2
	r6 = m.G2
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)))
	*(*int32)(unsafe.Add(a, uint32(r5))) = r7 - 4
	r8 = m.G2
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)))
	sa = *(*int32)(unsafe.Add(a, uint32(r9)))
	bq = sa
	goto f5
f6:
	sc = m.G0
	iV = sc - 16
	m.G0 = iV
	iW = *(*int32)(unsafe.Add(a, uint32(bp)))
	aw = iW
	iX = base.B2i32(iW == 0)
	br = iV
	goto f7
f8:
	if iX != 0 {
		goto I
	}
	if aw&3 != 0 {
		goto I
	}
	se = *(*int32)(unsafe.Add(a, uint32(aw)))
	if se&31 == 5 {
		cB = aw
		goto ge
	}
I:
	goto f9
ga:
	m.StepsLeft = b - 1
	sg = Fn6063(m, aw, 5, 16860276, 3377)
	a = m.M
	b = m.StepsLeft
	sh = m.G1
	if sh == 1 {
		cE = bp
		cF = aw
		cG = 0
		goto c
	}
	et = sg
	goto gb
gc:
	*(*int32)(unsafe.Add(a, uint32(bp))) = et
	goto gd
gf:
	bs = bp
	goto gg
gh:
	m.StepsLeft = b - 1
	sl = Fn7583(m, cB, bs)
	a = m.M
	b = m.StepsLeft
	iZ = 1
	sm = m.G1
	if sm == iZ {
		cE = bs
		cF = cB
		cG = iZ
		goto c
	}
	cC = sl
	goto gi
gj:
	if cC != 0 {
		eu = cC
		goto gp
	}
	i0 = *(*int32)(unsafe.Add(a, _consts[92]))
	so = *(*int32)(unsafe.Add(a, uint32(br)+12))
	if so != 0 {
		ev = i0
		goto gr
	}
	cD = i0
	goto gk
gl:
	m.StepsLeft = b - 1
	Fn3962(m, cD, 16867534, 0)
	a = m.M
	b = m.StepsLeft
	sq = m.G1
	if sq == 1 {
		cE = bs
		cF = cD
		cG = 2
		goto c
	}
	goto gm
gn:
	base.Wasm_trap_unreachable()
	for {
	}
gq:
	m.G0 = br + 16
	i1 = eu
	goto H
gs:
	m.StepsLeft = b - 1
	Fn3962(m, ev, 16831703, 0)
	a = m.M
	b = m.StepsLeft
	su = m.G1
	if su == 1 {
		cE = bs
		cF = ev
		cG = 3
		goto c
	}
	goto gt
gu:
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	i4 = cH + 4
	sI = *(*int32)(unsafe.Add(a, uint32(i4)))
	ay = ag
	eH = i4
	C = sI
	H = ah
	I = cH
	goto k
bq:
	eB = 17012021
	cI = c + 76
	goto br
bs:
	cJ = 0
	sL = m.G1
	if sL == 2 {
		goto gv
	}
	bt = cI
	i7 = cJ
	i8 = cJ
gw:
	sT = m.G1
	if sT == 2 {
		goto gx
	}
	bu = cJ
gy:
	s0 = m.G1
	if s0 == 0 {
		goto gz
	}
	ax = i7
	jb = cJ
	bv = i8
gA:
	s2 = m.G1
	if s2 == 0 {
		goto gB
	}
gC:
	s4 = m.G1
	jc = 0
	if base.B2i32(s4 == jc)|base.B2i32(bu == jc) != 0 {
		goto gD
	}
	eD = ax
gE:
	s7 = m.G1
	if s7 == 0 {
		goto gF
	}
gG:
	cK = eD
gH:
	s8 = m.G1
	if s8 != 0 {
		goto gI
	}
	bw = bv + 12
gJ:
	s9 = m.G1
	if base.B2i32(s9 == 0)|base.B2i32(bu == 1) != 0 {
		goto gK
	}
	cL = cK
gL:
	tc = m.G1
	if tc == 0 {
		goto gM
	}
	cM = cL
gN:
	te = m.G1
	if base.B2i32(te == 0)|base.B2i32(bu == 2) != 0 {
		goto gO
	}
gP:
	tg = m.G1
	if tg == 0 {
		goto gQ
	}
	eE = cM
gR:
	th = m.G1
	if th == 0 {
		goto gS
	}
	eF = eE
gT:
	ti = m.G1
	if base.B2i32(ti == 0)|base.B2i32(bu == 3) != 0 {
		goto gU
	}
gV:
	tk = m.G1
	if tk == 0 {
		goto gW
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	tu = m.G1
	if tu == 1 {
		f = z
		g = v
		h = d
		i = eB
		j = c
		k = cI
		l = ey
		n = u
		o = B
		p = ez
		q = eA
		r = w
		s = x
		t = 14
		goto a
	}
	jg = jf
	goto bt
gv:
	sM = m.G2
	sN = m.G2
	sO = *(*int32)(unsafe.Add(a, uint32(sN)))
	*(*int32)(unsafe.Add(a, uint32(sM))) = sO - 12
	sP = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(sP)))
	sQ = *(*int32)(unsafe.Add(a, uint32(eC)))
	sR = *(*int32)(unsafe.Add(a, uint32(eC)+4))
	sS = *(*int32)(unsafe.Add(a, uint32(eC)+8))
	bt = sQ
	i7 = sR
	i8 = sS
	goto gw
d:
	tl = m.G2
	tm = *(*int32)(unsafe.Add(a, uint32(tl)))
	*(*int32)(unsafe.Add(a, uint32(tm))) = cP
	tn = m.G2
	to = m.G2
	tp = *(*int32)(unsafe.Add(a, uint32(to)))
	*(*int32)(unsafe.Add(a, uint32(tn))) = tp + 4
	tq = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(tq)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = cN
	*(*int32)(unsafe.Add(a, uint32(eG)+4)) = cO
	*(*int32)(unsafe.Add(a, uint32(eG)+8)) = bv
	tr = m.G2
	ts = m.G2
	tt = *(*int32)(unsafe.Add(a, uint32(ts)))
	*(*int32)(unsafe.Add(a, uint32(tr))) = tt + 12
	jf = 0
	goto J
gx:
	sU = m.G2
	sV = m.G2
	sW = *(*int32)(unsafe.Add(a, uint32(sV)))
	*(*int32)(unsafe.Add(a, uint32(sU))) = sW - 4
	sX = m.G2
	sY = *(*int32)(unsafe.Add(a, uint32(sX)))
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)))
	bu = sZ
	goto gy
gz:
	s1 = m.G0
	i9 = s1 - 16
	m.G0 = i9
	ja = *(*int32)(unsafe.Add(a, uint32(bt)))
	ax = ja
	jb = base.B2i32(ja == 0)
	bv = i9
	goto gA
gB:
	if jb != 0 {
		goto K
	}
	if ax&3 != 0 {
		goto K
	}
	s3 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if s3&31 == 5 {
		cK = ax
		goto gH
	}
K:
	goto gC
gD:
	m.StepsLeft = b - 1
	s5 = Fn6063(m, ax, 5, 16860276, 3377)
	a = m.M
	b = m.StepsLeft
	s6 = m.G1
	if s6 == 1 {
		cN = bt
		cO = ax
		cP = 0
		goto d
	}
	eD = s5
	goto gE
gF:
	*(*int32)(unsafe.Add(a, uint32(bt))) = eD
	goto gG
gI:
	bw = bt
	goto gJ
gK:
	m.StepsLeft = b - 1
	ta = Fn7583(m, cK, bw)
	a = m.M
	b = m.StepsLeft
	jd = 1
	tb = m.G1
	if tb == jd {
		cN = bw
		cO = cK
		cP = jd
		goto d
	}
	cL = ta
	goto gL
gM:
	if cL != 0 {
		eE = cL
		goto gR
	}
	je = *(*int32)(unsafe.Add(a, _consts[92]))
	td = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	if td != 0 {
		eF = je
		goto gT
	}
	cM = je
	goto gN
gO:
	m.StepsLeft = b - 1
	Fn3962(m, cM, 16867534, 0)
	a = m.M
	b = m.StepsLeft
	tf = m.G1
	if tf == 1 {
		cN = bw
		cO = cM
		cP = 2
		goto d
	}
	goto gP
gQ:
	base.Wasm_trap_unreachable()
	for {
	}
gS:
	m.G0 = bv + 16
	jf = eE
	goto J
gU:
	m.StepsLeft = b - 1
	Fn3962(m, eF, 16831703, 0)
	a = m.M
	b = m.StepsLeft
	tj = m.G1
	if tj == 1 {
		cN = bw
		cO = eF
		cP = 3
		goto d
	}
	goto gV
gW:
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	tw = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	tx = *(*int32)(unsafe.Add(a, uint32(z)+60))
	E = tx
	ai = tw
	goto bv
bw:
	jh = ty
	goto bx
by:
	tz = m.G1
	if base.B2i32(tz == 0)|base.B2i32(e == 15) != 0 {
		goto gX
	}
	cQ = ay
gY:
	tC = m.G1
	if tC == 0 {
		goto gZ
	}
	bx = cQ
g0:
	tD = m.G1
	if base.B2i32(tD == 0)|base.B2i32(e == 16) != 0 {
		goto g1
	}
	cT = z
g2:
	uf = m.G1
	if uf == 0 {
		goto g3
	}
	bA = v
g4:
	uh = m.G1
	if base.B2i32(uh == 0)|base.B2i32(e == 17) != 0 {
		goto g5
	}
	cX = cT
g6:
	uS = m.G1
	if base.B2i32(uS == 0)|base.B2i32(e == 18) != 0 {
		goto g7
	}
g8:
	vl = m.G1
	if vl == 0 {
		goto g9
	}
	aj = cX
	bC = bA
	aP = bx
	goto bz
gX:
	m.StepsLeft = b - 1
	tA = Fn8308(m, z, ay, C, E)
	a = m.M
	b = m.StepsLeft
	tB = m.G1
	if tB == 1 {
		f = z
		g = v
		h = d
		i = ay
		j = c
		k = E
		l = C
		n = u
		o = ai
		p = H
		q = I
		r = w
		s = x
		t = 15
		goto a
	}
	cQ = tA
	goto gY
gZ:
	ji = base.B2i32(cQ != -1)
	if cQ != -1 {
		eW = z
		eX = v
		eY = ji
		eZ = E
		e0 = C
		e1 = ai
		e2 = w
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	bx = ji
	goto g0
g1:
	cR = 0
	tE = m.G1
	if tE == 2 {
		goto ha
	}
	eI = 16818374
	cS = c
	jj = cR
	eJ = cR
	jk = cR
hb:
	tO = m.G1
	if tO == 2 {
		goto hc
	}
	eK = cR
hd:
	tV = m.G1
	if tV == 0 {
		goto he
	}
	eM = jj
	eN = jk
hf:
	tW = m.G1
	jm = 0
	if base.B2i32(tW == jm)|base.B2i32(eK == jm) != 0 {
		goto hg
	}
	aO = eM
hh:
	tZ = m.G1
	if tZ == 0 {
		goto hi
	}
	eO = eJ
hj:
	t2 = m.G1
	if base.B2i32(t2 == 0)|base.B2i32(eK == 1) != 0 {
		goto hk
	}
hl:
	t4 = m.G1
	if t4 == 0 {
		goto hm
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	ue = m.G1
	if ue == 1 {
		f = z
		g = v
		h = d
		i = bx
		j = c
		k = E
		l = C
		n = u
		o = ai
		p = H
		q = I
		r = w
		s = x
		t = 16
		goto a
	}
	cT = jt
	goto g2
ha:
	tF = m.G2
	tG = m.G2
	tH = *(*int32)(unsafe.Add(a, uint32(tG)))
	*(*int32)(unsafe.Add(a, uint32(tF))) = tH - 20
	tI = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(tI)))
	tJ = *(*int32)(unsafe.Add(a, uint32(by)))
	tK = *(*int32)(unsafe.Add(a, uint32(by)+8))
	tL = *(*int32)(unsafe.Add(a, uint32(by)+12))
	tM = *(*int32)(unsafe.Add(a, uint32(by)+16))
	tN = *(*int32)(unsafe.Add(a, uint32(by)+4))
	eI = tJ
	cS = tN
	jj = tK
	eJ = tL
	jk = tM
	goto hb
M:
	t5 = m.G2
	t6 = *(*int32)(unsafe.Add(a, uint32(t5)))
	*(*int32)(unsafe.Add(a, uint32(t6))) = js
	t7 = m.G2
	t8 = m.G2
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)))
	*(*int32)(unsafe.Add(a, uint32(t7))) = t9 + 4
	ua = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(ua)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = eI
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = cS
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = jq
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = jr
	*(*int32)(unsafe.Add(a, uint32(bz)+16)) = eN
	ub = m.G2
	uc = m.G2
	ud = *(*int32)(unsafe.Add(a, uint32(uc)))
	*(*int32)(unsafe.Add(a, uint32(ub))) = ud + 20
	jt = 0
	goto L
hc:
	tP = m.G2
	tQ = m.G2
	tR = *(*int32)(unsafe.Add(a, uint32(tQ)))
	*(*int32)(unsafe.Add(a, uint32(tP))) = tR - 4
	tS = m.G2
	tT = *(*int32)(unsafe.Add(a, uint32(tS)))
	tU = *(*int32)(unsafe.Add(a, uint32(tT)))
	eK = tU
	goto hd
he:
	jl = m.G0
	eL = jl - 16
	m.G0 = eL
	*(*int32)(unsafe.Add(a, uint32(eL)+12)) = cS
	eM = jl
	eN = eL
	goto hf
hg:
	m.StepsLeft = b - 1
	tX = Fn7527(m, 120)
	a = m.M
	b = m.StepsLeft
	tY = m.G1
	if tY == 1 {
		jq = eM
		jr = eJ
		js = 0
		goto M
	}
	aO = tX
	goto hh
hi:
	jn = aO + 16
	t0 = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+1)))
	if t0&32 != 0 {
		goto hn
	}
	jo = jn
ho:
	eO = jo
	goto hj
hn:
	t1 = *(*int32)(unsafe.Add(a, uint32(jn)))
	jo = t1
	goto ho
hk:
	m.StepsLeft = b - 1
	Fn7414(m, aO, eO, eI, cS)
	a = m.M
	b = m.StepsLeft
	jp = 1
	t3 = m.G1
	if t3 == jp {
		jq = aO
		jr = eO
		js = jp
		goto M
	}
	goto hl
hm:
	m.G0 = eN + 16
	jt = aO
	goto L
g3:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = c + 72
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = c + 68
	ug = *(*int32)(unsafe.Add(a, _consts[92]))
	bA = ug
	goto g4
g5:
	ju = 0
	ui = m.G1
	if ui == 2 {
		goto hp
	}
	eQ = bA
	eR = cT
	jv = ju
hq:
	uq = m.G1
	if uq == 2 {
		goto hr
	}
	eS = ju
hs:
	ux = m.G1
	if ux == 0 {
		goto ht
	}
	cU = eR
	cV = jv
hu:
	uA = m.G1
	jw = 0
	if base.B2i32(uA == jw)|base.B2i32(eS == jw) != 0 {
		goto hv
	}
	jx = cU
hw:
	uD = m.G1
	if uD != 0 {
		goto hx
	}
	cW = cV + 8
hy:
	uE = m.G1
	if base.B2i32(uE == 0)|base.B2i32(eS == 1) != 0 {
		goto hz
	}
	jy = cW
hA:
	uH = m.G1
	if uH == 0 {
		goto hB
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	uR = m.G1
	if uR == 1 {
		f = cT
		g = bA
		h = d
		i = bx
		j = c
		k = E
		l = C
		n = u
		o = ai
		p = H
		q = I
		r = w
		s = x
		t = 17
		goto a
	}
	cX = jB
	goto g6
hp:
	uj = m.G2
	uk = m.G2
	ul = *(*int32)(unsafe.Add(a, uint32(uk)))
	*(*int32)(unsafe.Add(a, uint32(uj))) = ul - 12
	um = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(um)))
	un = *(*int32)(unsafe.Add(a, uint32(eP)))
	uo = *(*int32)(unsafe.Add(a, uint32(eP)+8))
	up = *(*int32)(unsafe.Add(a, uint32(eP)+4))
	eQ = un
	eR = up
	jv = uo
	goto hq
O:
	uI = m.G2
	uJ = *(*int32)(unsafe.Add(a, uint32(uI)))
	*(*int32)(unsafe.Add(a, uint32(uJ))) = jA
	uK = m.G2
	uL = m.G2
	uM = *(*int32)(unsafe.Add(a, uint32(uL)))
	*(*int32)(unsafe.Add(a, uint32(uK))) = uM + 4
	uN = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(uN)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eQ
	*(*int32)(unsafe.Add(a, uint32(eU)+4)) = jz
	*(*int32)(unsafe.Add(a, uint32(eU)+8)) = cV
	uO = m.G2
	uP = m.G2
	uQ = *(*int32)(unsafe.Add(a, uint32(uP)))
	*(*int32)(unsafe.Add(a, uint32(uO))) = uQ + 12
	jB = 0
	goto N
hr:
	ur = m.G2
	us = m.G2
	ut = *(*int32)(unsafe.Add(a, uint32(us)))
	*(*int32)(unsafe.Add(a, uint32(ur))) = ut - 4
	uu = m.G2
	uv = *(*int32)(unsafe.Add(a, uint32(uu)))
	uw = *(*int32)(unsafe.Add(a, uint32(uv)))
	eS = uw
	goto hs
ht:
	uy = m.G0
	bB = uy - 16
	m.G0 = bB
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = eR
	uz = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = uz
	cU = bB + 8
	cV = bB
	goto hu
hv:
	m.StepsLeft = b - 1
	uB = Fn7575(m, cU)
	a = m.M
	b = m.StepsLeft
	uC = m.G1
	if uC == 1 {
		jz = cU
		jA = 0
		goto O
	}
	jx = uB
	goto hw
hx:
	cW = jx
	goto hy
hz:
	eT = 1
	m.StepsLeft = b - 1
	uF = Fn6056(m, eT, cW, eQ)
	a = m.M
	b = m.StepsLeft
	uG = m.G1
	if uG == eT {
		jz = cW
		jA = eT
		goto O
	}
	jy = uF
	goto hA
hB:
	m.G0 = cV + 16
	jB = jy
	goto N
g7:
	uT = m.G1
	if uT == 2 {
		goto hC
	}
	eV = cX
hD:
	u0 = m.G1
	u1 = m.G1
	if u1 == 2 {
		goto hE
	}
	jC = 0
hF:
	if base.B2i32(u0 == 0)|base.B2i32(jC == 0) != 0 {
		goto hG
	}
hH:
	u9 = m.G1
	if u9 == 0 {
		goto hI
	}
hJ:
	vk = m.G1
	if vk == 1 {
		f = cX
		g = bA
		h = d
		i = bx
		j = c
		k = E
		l = C
		n = u
		o = ai
		p = H
		q = I
		r = w
		s = x
		t = 18
		goto a
	}
	goto g8
hC:
	uU = m.G2
	uV = m.G2
	uW = *(*int32)(unsafe.Add(a, uint32(uV)))
	*(*int32)(unsafe.Add(a, uint32(uU))) = uW - 4
	uX = m.G2
	uY = *(*int32)(unsafe.Add(a, uint32(uX)))
	uZ = *(*int32)(unsafe.Add(a, uint32(uY)))
	eV = uZ
	goto hD
hK:
	va = m.G2
	vb = *(*int32)(unsafe.Add(a, uint32(va)))
	*(*int32)(unsafe.Add(a, uint32(vb))) = 0
	vc = m.G2
	vd = m.G2
	ve = *(*int32)(unsafe.Add(a, uint32(vd)))
	jD = 4
	*(*int32)(unsafe.Add(a, uint32(vc))) = ve + jD
	vf = m.G2
	vg = *(*int32)(unsafe.Add(a, uint32(vf)))
	*(*int32)(unsafe.Add(a, uint32(vg))) = eV
	vh = m.G2
	vi = m.G2
	vj = *(*int32)(unsafe.Add(a, uint32(vi)))
	*(*int32)(unsafe.Add(a, uint32(vh))) = vj + jD
	goto hJ
hE:
	u2 = m.G2
	u3 = m.G2
	u4 = *(*int32)(unsafe.Add(a, uint32(u3)))
	*(*int32)(unsafe.Add(a, uint32(u2))) = u4 - 4
	u5 = m.G2
	u6 = *(*int32)(unsafe.Add(a, uint32(u5)))
	u7 = *(*int32)(unsafe.Add(a, uint32(u6)))
	jC = u7
	goto hF
hG:
	m.StepsLeft = b - 1
	Fn4103(m, eV, 6, 10)
	a = m.M
	b = m.StepsLeft
	u8 = m.G1
	if u8 == 1 {
		goto hK
	}
	goto hH
hI:
	base.Wasm_trap_unreachable()
	for {
	}
g9:
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aj
	cY = c + 56
	goto bB
bC:
	m.StepsLeft = b - 1
	vo = Fn8306(m, aP, C, 4617, cY)
	a = m.M
	b = m.StepsLeft
	vp = m.G1
	if vp == 1 {
		f = aj
		g = bC
		h = d
		i = aP
		j = c
		k = E
		l = C
		n = u
		o = cY
		p = H
		q = I
		r = w
		s = x
		t = 19
		goto a
	}
	cZ = vo
	goto bD
bE:
	if cZ == -1 {
		f5 = aj
		dz = bC
		aC = aP
		a4 = E
		aD = C
		a5 = u
		a6 = cZ
		a7 = H
		a8 = I
		a9 = w
		ba = x
		goto m
	}
	jE = *(*int32)(unsafe.Add(a, uint32(c)+64))
	jF = base.B2i32(jE == -1)
	if jE == -1 {
		f5 = aj
		dz = bC
		aC = aP
		a4 = E
		aD = C
		a5 = u
		a6 = jF
		a7 = H
		a8 = I
		a9 = w
		ba = x
		goto m
	}
	jG = *(*int32)(unsafe.Add(a, uint32(aj)+48))
	jH = 0
	jI = base.B2i32(w == jH)
	if jI == jH {
		goto hL
	}
hM:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = I
	vu = *(*int32)(unsafe.Add(a, uint32(aj)+60))
	jJ = 24
	jK = vu * jJ
	vv = *(*int32)(unsafe.Add(a, uint32(jK+jG-jJ)))
	vw = *(*int32)(unsafe.Add(a, uint32(vv)))
	jL = *(*int32)(unsafe.Add(a, uint32(vw+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = jL
	jM = jL
	jN = jK
	jO = jI
	jP = jF
	jQ = 0
	goto bF
hL:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = H
	vr = *(*int32)(unsafe.Add(a, uint32(E*24+jG)))
	vs = *(*int32)(unsafe.Add(a, uint32(vr)))
	vt = *(*int32)(unsafe.Add(a, uint32(vs)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = vt
	goto hM
bH:
	z = eW
	v = eX + 1
	hz = eY
	hA = eZ
	bg = e0
	B = e1
	ae = H
	G = I
	w = e2
	goto aE
bJ:
	if c0 == 0 {
		goto hN
	}
	jT = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = jT
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = jT
	c1 = 17012021
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = c1
	e8 = c1
	e9 = c1
hO:
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = e9
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = e8
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 2
	aB = bD
	kA = e9
	bI = e8
	kB = e3
	dl = e4
	dm = u
	dn = e5
	do = e6
	dp = e7
	dq = c0
	dr = x
	goto cb
hN:
	vz = *(*int32)(unsafe.Add(a, uint32(c)+48))
	vA = *(*int32)(unsafe.Add(a, uint32(c)+44))
	e8 = vz
	e9 = vA
	goto hO
bK:
	aR = c + 76
	aS = c + 72
	T = c + 44
	ak = c + 48
	U = c + 40
	V = c + 36
	W = c + 68
	X = c + 56
	goto bL
bM:
	m.StepsLeft = b - 1
	Fn8370(m, aQ, az, aR, aS, ak, T, U, V, W, X)
	a = m.M
	b = m.StepsLeft
	vD = m.G1
	if vD == 1 {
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
	goto bN
bO:
	c2 = 0
	vF = m.G1
	if vF == 2 {
		goto hP
	}
	al = d
	aT = 18081392
	bE = c2
	jU = c2
hQ:
	vO = m.G1
	if vO == 2 {
		goto hR
	}
	fi = c2
hS:
	vV = m.G1
	if vV != 0 {
		goto hT
	}
	aU = base.B2i32(al == 0)
hU:
	vW = m.G1
	if vW == 0 {
		goto hV
	}
	jX = c2
	c4 = bE
	c5 = aU
hW:
	vY = m.G1
	if vY == 0 {
		goto hX
	}
hY:
	vZ = m.G1
	jZ = 0
	if base.B2i32(vZ == jZ)|base.B2i32(fi == jZ) != 0 {
		goto hZ
	}
h0:
	v1 = m.G1
	if v1 == 0 {
		goto h1
	}
h2:
	v2 = m.G1
	if v2 == 0 {
		goto h3
	}
	c6 = c4
	c7 = c5
i:
	v4 = m.G1
	if v4 == 0 {
		goto h4
	}
	fk = aT
h5:
	v6 = m.G1
	if base.B2i32(v6 == 0)|base.B2i32(fi == 1) != 0 {
		goto h6
	}
h7:
	v8 = m.G1
	if v8 == 0 {
		goto h8
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	wi = m.G1
	if wi == 1 {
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
	c9 = j7
	goto bP
hP:
	vG = m.G2
	vH = m.G2
	vI = *(*int32)(unsafe.Add(a, uint32(vH)))
	*(*int32)(unsafe.Add(a, uint32(vG))) = vI - 16
	vJ = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(vJ)))
	vK = *(*int32)(unsafe.Add(a, uint32(c3)))
	vL = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	vM = *(*int32)(unsafe.Add(a, uint32(c3)+8))
	vN = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	al = vK
	aT = vL
	bE = vN
	jU = vM
	goto hQ
Q:
	v9 = m.G2
	wa = *(*int32)(unsafe.Add(a, uint32(v9)))
	*(*int32)(unsafe.Add(a, uint32(wa))) = j6
	wb = m.G2
	wc = m.G2
	wd = *(*int32)(unsafe.Add(a, uint32(wc)))
	*(*int32)(unsafe.Add(a, uint32(wb))) = wd + 4
	we = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(we)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = al
	*(*int32)(unsafe.Add(a, uint32(c8)+4)) = j3
	*(*int32)(unsafe.Add(a, uint32(c8)+8)) = j5
	*(*int32)(unsafe.Add(a, uint32(c8)+12)) = j4
	wf = m.G2
	wg = m.G2
	wh = *(*int32)(unsafe.Add(a, uint32(wg)))
	*(*int32)(unsafe.Add(a, uint32(wf))) = wh + 16
	j7 = 0
	goto P
hR:
	vP = m.G2
	vQ = m.G2
	vR = *(*int32)(unsafe.Add(a, uint32(vQ)))
	*(*int32)(unsafe.Add(a, uint32(vP))) = vR - 4
	vS = m.G2
	vT = *(*int32)(unsafe.Add(a, uint32(vS)))
	vU = *(*int32)(unsafe.Add(a, uint32(vT)))
	fi = vU
	goto hS
hT:
	aU = jU
	goto hU
hV:
	if aU != 0 {
		c6 = bE
		c7 = aU
		goto i
	}
	if al&3 != 0 {
		c6 = bE
		c7 = aU
		goto i
	}
	vX = *(*int32)(unsafe.Add(a, uint32(al)))
	if vX&31 != 12 {
		c6 = bE
		c7 = aU
		goto i
	}
	jV = *(*int32)(unsafe.Add(a, uint32(al+16)))
	jW = jV & -2
	jX = jW
	c4 = jV
	c5 = jW
	goto hW
hX:
	fj = jX
h9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aT == fj {
		goto h2
	}
	jY = *(*int32)(unsafe.Add(a, uint32(fj+52)))
	if jY != 0 {
		fj = jY
		goto h9
	}
	goto hY
hZ:
	m.StepsLeft = b - 1
	Fn3988(m, c5, aT)
	a = m.M
	b = m.StepsLeft
	v0 = m.G1
	if v0 == 1 {
		j3 = aT
		j4 = c4
		j5 = c5
		j6 = 0
		goto Q
	}
	goto h0
h1:
	base.Wasm_trap_unreachable()
	for {
	}
h3:
	j0 = al + 20
	if c4&1 != 0 {
		goto ia
	}
	v3 = *(*int32)(unsafe.Add(a, uint32(j0)))
	j1 = v3
ib:
	j7 = j1
	goto P
ia:
	j1 = j0
	goto ib
h4:
	v5 = *(*int32)(unsafe.Add(a, uint32(aT)))
	fk = v5
	goto h5
h6:
	m.StepsLeft = b - 1
	Fn3989(m, al, fk)
	a = m.M
	b = m.StepsLeft
	j2 = 1
	v7 = m.G1
	if v7 == j2 {
		j3 = fk
		j4 = c6
		j5 = c7
		j6 = j2
		goto Q
	}
	goto h7
h8:
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	if c9 != 0 {
		lb = c9
		gk = az
		gl = aR
		gm = aS
		gn = T
		gp = ak
		gq = S
		gr = U
		gs = V
		gt = W
		gu = X
		goto cZ
	}
	wk = *(*int32)(unsafe.Add(a, uint32(c)+48))
	wl = *(*int32)(unsafe.Add(a, uint32(c)+44))
	wm = *(*int32)(unsafe.Add(a, uint32(c)+68))
	wn = *(*int32)(unsafe.Add(a, uint32(c)+56))
	da = wn
	aV = wl
	am = wk
	an = wm
	goto bR
bS:
	m.StepsLeft = b - 1
	wp = Fn8329(m, am, aV, an, da)
	a = m.M
	b = m.StepsLeft
	wq = m.G1
	if wq == 1 {
		f = da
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
	aA = wp
	goto bT
bU:
	db = 0
	ws = m.G1
	if ws == 2 {
		goto ic
	}
	ao = d
	aW = 18081392
	bF = db
	j8 = db
id:
	wB = m.G1
	if wB == 2 {
		goto ie
	}
	fl = db
ig:
	wI = m.G1
	if wI != 0 {
		goto ih
	}
	aX = base.B2i32(ao == 0)
ii:
	wJ = m.G1
	if wJ == 0 {
		goto ij
	}
	kb = db
	dd = bF
	de = aX
ik:
	wL = m.G1
	if wL == 0 {
		goto il
	}
im:
	wM = m.G1
	kd = 0
	if base.B2i32(wM == kd)|base.B2i32(fl == kd) != 0 {
		goto in
	}
io:
	wO = m.G1
	if wO == 0 {
		goto ip
	}
iq:
	wP = m.G1
	if wP == 0 {
		goto ir
	}
	df = dd
	dg = de
j:
	wR = m.G1
	if wR == 0 {
		goto is
	}
	fn = aW
it:
	wT = m.G1
	if base.B2i32(wT == 0)|base.B2i32(fl == 1) != 0 {
		goto iu
	}
iv:
	wV = m.G1
	if wV == 0 {
		goto iw
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	w5 = m.G1
	if w5 == 1 {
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
	fo = kl
	goto bV
ic:
	wt = m.G2
	wu = m.G2
	wv = *(*int32)(unsafe.Add(a, uint32(wu)))
	*(*int32)(unsafe.Add(a, uint32(wt))) = wv - 16
	ww = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(ww)))
	wx = *(*int32)(unsafe.Add(a, uint32(dc)))
	wy = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	wz = *(*int32)(unsafe.Add(a, uint32(dc)+8))
	wA = *(*int32)(unsafe.Add(a, uint32(dc)+12))
	ao = wx
	aW = wy
	bF = wA
	j8 = wz
	goto id
S:
	wW = m.G2
	wX = *(*int32)(unsafe.Add(a, uint32(wW)))
	*(*int32)(unsafe.Add(a, uint32(wX))) = kk
	wY = m.G2
	wZ = m.G2
	w0 = *(*int32)(unsafe.Add(a, uint32(wZ)))
	*(*int32)(unsafe.Add(a, uint32(wY))) = w0 + 4
	w1 = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(w1)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = ao
	*(*int32)(unsafe.Add(a, uint32(dh)+4)) = kh
	*(*int32)(unsafe.Add(a, uint32(dh)+8)) = kj
	*(*int32)(unsafe.Add(a, uint32(dh)+12)) = ki
	w2 = m.G2
	w3 = m.G2
	w4 = *(*int32)(unsafe.Add(a, uint32(w3)))
	*(*int32)(unsafe.Add(a, uint32(w2))) = w4 + 16
	kl = 0
	goto R
ie:
	wC = m.G2
	wD = m.G2
	wE = *(*int32)(unsafe.Add(a, uint32(wD)))
	*(*int32)(unsafe.Add(a, uint32(wC))) = wE - 4
	wF = m.G2
	wG = *(*int32)(unsafe.Add(a, uint32(wF)))
	wH = *(*int32)(unsafe.Add(a, uint32(wG)))
	fl = wH
	goto ig
ih:
	aX = j8
	goto ii
ij:
	if aX != 0 {
		df = bF
		dg = aX
		goto j
	}
	if ao&3 != 0 {
		df = bF
		dg = aX
		goto j
	}
	wK = *(*int32)(unsafe.Add(a, uint32(ao)))
	if wK&31 != 12 {
		df = bF
		dg = aX
		goto j
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(ao+16)))
	ka = j9 & -2
	kb = ka
	dd = j9
	de = ka
	goto ik
il:
	fm = kb
ix:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aW == fm {
		goto iq
	}
	kc = *(*int32)(unsafe.Add(a, uint32(fm+52)))
	if kc != 0 {
		fm = kc
		goto ix
	}
	goto im
in:
	m.StepsLeft = b - 1
	Fn3988(m, de, aW)
	a = m.M
	b = m.StepsLeft
	wN = m.G1
	if wN == 1 {
		kh = aW
		ki = dd
		kj = de
		kk = 0
		goto S
	}
	goto io
ip:
	base.Wasm_trap_unreachable()
	for {
	}
ir:
	ke = ao + 20
	if dd&1 != 0 {
		goto iy
	}
	wQ = *(*int32)(unsafe.Add(a, uint32(ke)))
	kf = wQ
iz:
	kl = kf
	goto R
iy:
	kf = ke
	goto iz
is:
	wS = *(*int32)(unsafe.Add(a, uint32(aW)))
	fn = wS
	goto it
iu:
	m.StepsLeft = b - 1
	Fn3989(m, ao, fn)
	a = m.M
	b = m.StepsLeft
	kg = 1
	wU = m.G1
	if wU == kg {
		kh = fn
		ki = df
		kj = dg
		kk = kg
		goto S
	}
	goto iv
iw:
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	aY = fo
	goto bX
bY:
	if aY != 0 {
		dk = aA
		fv = aV
		goto b9
	}
	bG = base.B2i32(aA == 0)
	goto bZ
b0:
	km = w8
	goto b1
b2:
	w9 = m.G1
	if base.B2i32(w9 == 0)|base.B2i32(e == 24) != 0 {
		goto iA
	}
iB:
	goto b3
iA:
	aZ = 0
	xa = m.G1
	if xa == 2 {
		goto iC
	}
	Z = aA
	kn = aZ
	fp = aZ
	ko = aZ
	kp = aZ
	kq = aZ
iD:
	xl = m.G1
	if xl == 2 {
		goto iE
	}
	kr = aZ
iF:
	xs = m.G1
	if xs == 0 {
		goto iG
	}
	fq = kn
	ku = fp
	fr = kq
iH:
	xx = m.G1
	if xx == 0 {
		goto iI
	}
	kv = fq
	kw = ku
	di = kp
iJ:
	bH = kv
	fs = kw
	kx = ko
iK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xy = m.G1
	if xy == 0 {
		goto iL
	}
	ft = kx
iM:
	xB = m.G1
	ky = 0
	if base.B2i32(xB == ky)|base.B2i32(kr == ky) != 0 {
		goto iN
	}
iO:
	xD = m.G1
	if xD == 0 {
		goto iP
	}
T:
	xH = m.G1
	if xH == 0 {
		goto iQ
	}
U:
	xT = m.G1
	if xT == 1 {
		f = aA
		g = bG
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
	goto iB
iC:
	xb = m.G2
	xc = m.G2
	xd = *(*int32)(unsafe.Add(a, uint32(xc)))
	*(*int32)(unsafe.Add(a, uint32(xb))) = xd - 24
	xe = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(xe)))
	xf = *(*int32)(unsafe.Add(a, uint32(a0)))
	xg = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	xh = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	xi = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	xj = *(*int32)(unsafe.Add(a, uint32(a0)+20))
	xk = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	Z = xf
	kn = xk
	fp = xg
	ko = xh
	kp = xi
	kq = xj
	goto iD
iR:
	xK = m.G2
	xL = *(*int32)(unsafe.Add(a, uint32(xK)))
	*(*int32)(unsafe.Add(a, uint32(xL))) = 0
	xM = m.G2
	xN = m.G2
	xO = *(*int32)(unsafe.Add(a, uint32(xN)))
	*(*int32)(unsafe.Add(a, uint32(xM))) = xO + 4
	xP = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(xP)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = Z
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = fs
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = ft
	*(*int32)(unsafe.Add(a, uint32(a1)+16)) = di
	*(*int32)(unsafe.Add(a, uint32(a1)+20)) = fr
	xQ = m.G2
	xR = m.G2
	xS = *(*int32)(unsafe.Add(a, uint32(xR)))
	*(*int32)(unsafe.Add(a, uint32(xQ))) = xS + 24
	goto U
iE:
	xm = m.G2
	xn = m.G2
	xo = *(*int32)(unsafe.Add(a, uint32(xn)))
	*(*int32)(unsafe.Add(a, uint32(xm))) = xo - 4
	xp = m.G2
	xq = *(*int32)(unsafe.Add(a, uint32(xp)))
	xr = *(*int32)(unsafe.Add(a, uint32(xq)))
	kr = xr
	goto iF
iG:
	xt = *(*int32)(unsafe.Add(a, uint32(Z+52)))
	if xt != 0 {
		goto iS
	}
	ks = fp
iT:
	kt = Z + 60
	xw = *(*int32)(unsafe.Add(a, uint32(kt)))
	fq = base.B2i32(xw <= 0)
	ku = ks
	fr = kt
	goto iH
iS:
	xu = *(*int32)(unsafe.Add(a, uint32(Z+16)))
	xv = *(*int32)(unsafe.Add(a, uint32(Z+24)))
	m.StepsLeft = b - 1
	Fn4584(m, xu)
	a = m.M
	b = m.StepsLeft
	ks = xv
	goto iT
iI:
	if fq != 0 {
		goto T
	}
	kv = 16
	kw = 0
	di = Z + 48
	goto iJ
iL:
	xz = *(*int32)(unsafe.Add(a, uint32(di)))
	xA = *(*int32)(unsafe.Add(a, uint32(xz+bH-16)))
	ft = xA
	goto iM
iN:
	m.StepsLeft = b - 1
	Fn8310(m, ft)
	a = m.M
	b = m.StepsLeft
	xC = m.G1
	if xC == 1 {
		goto iR
	}
	goto iO
iP:
	xE = *(*int32)(unsafe.Add(a, uint32(di)))
	xF = *(*int32)(unsafe.Add(a, uint32(xE+bH-12)))
	m.StepsLeft = b - 1
	Fn4584(m, xF)
	a = m.M
	b = m.StepsLeft
	fu = fs + 1
	kz = *(*int32)(unsafe.Add(a, uint32(fr)))
	xG = base.B2i32(fu < kz)
	if fu < kz {
		bH = bH + 24
		fs = fu
		kx = xG
		goto iK
	}
	goto T
iQ:
	xI = *(*int32)(unsafe.Add(a, uint32(Z+32)))
	m.StepsLeft = b - 1
	Fn4584(m, xI)
	a = m.M
	b = m.StepsLeft
	xJ = *(*int32)(unsafe.Add(a, uint32(Z+48)))
	m.StepsLeft = b - 1
	Fn4584(m, xJ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4584(m, Z)
	a = m.M
	b = m.StepsLeft
	goto U
b4:
	xV = *(*int32)(unsafe.Add(a, _consts[19]))
	dj = xV
	goto b5
b6:
	m.StepsLeft = b - 1
	Fn3962(m, dj, 16895195, 0)
	a = m.M
	b = m.StepsLeft
	xX = m.G1
	if xX == 1 {
		f = dj
		g = bG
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
	goto b7
b8:
	base.Wasm_trap_unreachable()
	for {
	}
cc:
	x1 = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	x2 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	a2 = x2
	a3 = x1
	goto cd
ce:
	x4 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	fz = a2
	fA = x4
	kM = a3
	goto cu
cf:
	kC = x5
	goto cg
ch:
	x6 = m.G1
	if base.B2i32(x6 == 0)|base.B2i32(e == 26) != 0 {
		goto iU
	}
	ds = a2
iV:
	x9 = m.G1
	if x9 != 0 {
		goto iW
	}
	kD = 0
	if ds < kD {
		fw = kD
		goto V
	}
	kE = ds & 16777215
	ya = *(*int32)(unsafe.Add(a, _consts[90]))
	if ya <= kE {
		fw = 0
		goto V
	}
	yb = *(*int32)(unsafe.Add(a, uint32(kE<<4)+uint32(_consts[91])))
	fw = yb
V:
	kF = fw
iX:
	fx = kF
	goto ci
iU:
	m.StepsLeft = b - 1
	x7 = Fn3553(m, bI)
	a = m.M
	b = m.StepsLeft
	x8 = m.G1
	if x8 == 1 {
		f = aB
		g = a2
		h = d
		i = bI
		j = c
		k = a3
		l = dl
		n = dm
		o = dn
		p = do
		q = dp
		r = dq
		s = dr
		t = 26
		goto a
	}
	ds = x7
	goto iV
iW:
	kF = ds
	goto iX
cj:
	yd = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dt = yd
	goto ck
cl:
	if dt != 0 {
		kJ = dt
		goto cr
	}
	yf = *(*int32)(unsafe.Add(a, uint32(c)+44))
	du = yf
	goto cm
cn:
	m.StepsLeft = b - 1
	yh = Fn3553(m, du)
	a = m.M
	b = m.StepsLeft
	yi = m.G1
	if yi == 1 {
		f = aB
		g = fx
		h = d
		i = du
		j = c
		k = a3
		l = dl
		n = dm
		o = dn
		p = do
		q = dp
		r = dq
		s = dr
		t = 27
		goto a
	}
	dv = yh
	goto co
cp:
	kG = 0
	if dv < kG {
		fy = kG
		goto W
	}
	kH = dv & 16777215
	yk = *(*int32)(unsafe.Add(a, _consts[90]))
	if yk <= kH {
		fy = 0
		goto W
	}
	yl = *(*int32)(unsafe.Add(a, uint32(kH<<4)+uint32(_consts[91])))
	fy = yl
W:
	kI = fy
	goto cq
cs:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = c + 76
	kK = c + 72
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = kK
	yn = *(*int32)(unsafe.Add(a, uint32(kK)))
	kL = yn
	goto ct
cv:
	*(*int32)(unsafe.Add(a, uint32(aB+104))) = fA
	*(*int32)(unsafe.Add(a, uint32(aB+100))) = fz
	*(*int32)(unsafe.Add(a, uint32(d+20))) = aB
	m.G0 = c + 80
	m.StepsLeft = b
	return d
cx:
	yq = *(*int32)(unsafe.Add(a, _consts[19]))
	dw = yq
	goto cy
cz:
	m.StepsLeft = b - 1
	Fn3962(m, dw, 16895195, 0)
	a = m.M
	b = m.StepsLeft
	ys = m.G1
	if ys == 1 {
		f = dw
		g = fB
		h = d
		i = fC
		j = c
		k = fD
		l = fE
		n = fF
		o = fG
		p = fH
		q = fI
		r = fJ
		s = fK
		t = 28
		goto a
	}
	goto cA
cB:
	base.Wasm_trap_unreachable()
	for {
	}
cD:
	yv = *(*int32)(unsafe.Add(a, _consts[19]))
	dx = yv
	goto cE
cF:
	m.StepsLeft = b - 1
	Fn3962(m, dx, 16895195, 0)
	a = m.M
	b = m.StepsLeft
	yx = m.G1
	if yx == 1 {
		f = dx
		g = fL
		h = d
		i = fM
		j = c
		k = fN
		l = fO
		n = fP
		o = fQ
		p = fR
		q = fS
		r = fT
		s = fU
		t = 29
		goto a
	}
	goto cG
cH:
	base.Wasm_trap_unreachable()
	for {
	}
cJ:
	yA = *(*int32)(unsafe.Add(a, _consts[92]))
	dy = yA
	goto cK
cL:
	m.StepsLeft = b - 1
	Fn3962(m, dy, 16855982, 0)
	a = m.M
	b = m.StepsLeft
	yC = m.G1
	if yC == 1 {
		f = dy
		g = fV
		h = d
		i = fW
		j = c
		k = fX
		l = fY
		n = fZ
		o = f0
		p = f1
		q = f2
		r = f3
		s = f4
		t = 30
		goto a
	}
	goto cM
cN:
	base.Wasm_trap_unreachable()
	for {
	}
cO:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aC
	dA = c + 16
	goto cP
cQ:
	dB = 0
	yG = m.G1
	if yG == 2 {
		goto iY
	}
	f6 = 16813315
	dC = dA
	kQ = dB
	f7 = dB
	kR = dB
iZ:
	yQ = m.G1
	if yQ == 2 {
		goto i0
	}
	f8 = dB
i1:
	yX = m.G1
	if yX == 0 {
		goto i2
	}
	ga = kQ
	gb = kR
i3:
	yY = m.G1
	kT = 0
	if base.B2i32(yY == kT)|base.B2i32(f8 == kT) != 0 {
		goto i4
	}
	bb = ga
i5:
	y1 = m.G1
	if y1 == 0 {
		goto i6
	}
	gc = f7
i7:
	y4 = m.G1
	if base.B2i32(y4 == 0)|base.B2i32(f8 == 1) != 0 {
		goto i8
	}
i9:
	y6 = m.G1
	if y6 == 0 {
		goto ja
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	zg = m.G1
	if zg == 1 {
		f = dA
		g = dz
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
	dD = k0
	goto cR
iY:
	yH = m.G2
	yI = m.G2
	yJ = *(*int32)(unsafe.Add(a, uint32(yI)))
	*(*int32)(unsafe.Add(a, uint32(yH))) = yJ - 20
	yK = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(yK)))
	yL = *(*int32)(unsafe.Add(a, uint32(bJ)))
	yM = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	yN = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	yO = *(*int32)(unsafe.Add(a, uint32(bJ)+16))
	yP = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	f6 = yL
	dC = yP
	kQ = yM
	f7 = yN
	kR = yO
	goto iZ
Y:
	y7 = m.G2
	y8 = *(*int32)(unsafe.Add(a, uint32(y7)))
	*(*int32)(unsafe.Add(a, uint32(y8))) = kZ
	y9 = m.G2
	za = m.G2
	zb = *(*int32)(unsafe.Add(a, uint32(za)))
	*(*int32)(unsafe.Add(a, uint32(y9))) = zb + 4
	zc = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(zc)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = f6
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = dC
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = kX
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = kY
	*(*int32)(unsafe.Add(a, uint32(bK)+16)) = gb
	zd = m.G2
	ze = m.G2
	zf = *(*int32)(unsafe.Add(a, uint32(ze)))
	*(*int32)(unsafe.Add(a, uint32(zd))) = zf + 20
	k0 = 0
	goto X
i0:
	yR = m.G2
	yS = m.G2
	yT = *(*int32)(unsafe.Add(a, uint32(yS)))
	*(*int32)(unsafe.Add(a, uint32(yR))) = yT - 4
	yU = m.G2
	yV = *(*int32)(unsafe.Add(a, uint32(yU)))
	yW = *(*int32)(unsafe.Add(a, uint32(yV)))
	f8 = yW
	goto i1
i2:
	kS = m.G0
	f9 = kS - 16
	m.G0 = f9
	*(*int32)(unsafe.Add(a, uint32(f9)+12)) = dC
	ga = kS
	gb = f9
	goto i3
i4:
	m.StepsLeft = b - 1
	yZ = Fn7527(m, 120)
	a = m.M
	b = m.StepsLeft
	y0 = m.G1
	if y0 == 1 {
		kX = ga
		kY = f7
		kZ = 0
		goto Y
	}
	bb = yZ
	goto i5
i6:
	kU = bb + 16
	y2 = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+1)))
	if y2&32 != 0 {
		goto jb
	}
	kV = kU
jc:
	gc = kV
	goto i7
jb:
	y3 = *(*int32)(unsafe.Add(a, uint32(kU)))
	kV = y3
	goto jc
i8:
	m.StepsLeft = b - 1
	Fn7414(m, bb, gc, f6, dC)
	a = m.M
	b = m.StepsLeft
	kW = 1
	y5 = m.G1
	if y5 == kW {
		kX = bb
		kY = gc
		kZ = kW
		goto Y
	}
	goto i9
ja:
	m.G0 = gb + 16
	k0 = bb
	goto X
cS:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = c + 72
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = c + 68
	zi = *(*int32)(unsafe.Add(a, _consts[92]))
	bL = zi
	goto cT
cU:
	k1 = 0
	zk = m.G1
	if zk == 2 {
		goto jd
	}
	ge = bL
	gf = dD
	k2 = k1
je:
	zs = m.G1
	if zs == 2 {
		goto jf
	}
	gg = k1
jg:
	zz = m.G1
	if zz == 0 {
		goto jh
	}
	dE = gf
	dF = k2
ji:
	zC = m.G1
	k3 = 0
	if base.B2i32(zC == k3)|base.B2i32(gg == k3) != 0 {
		goto jj
	}
	k4 = dE
jk:
	zF = m.G1
	if zF != 0 {
		goto jl
	}
	dG = dF + 8
jm:
	zG = m.G1
	if base.B2i32(zG == 0)|base.B2i32(gg == 1) != 0 {
		goto jn
	}
	k5 = dG
jo:
	zJ = m.G1
	if zJ == 0 {
		goto jp
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	zT = m.G1
	if zT == 1 {
		f = dD
		g = bL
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
	dH = k8
	goto cV
jd:
	zl = m.G2
	zm = m.G2
	zn = *(*int32)(unsafe.Add(a, uint32(zm)))
	*(*int32)(unsafe.Add(a, uint32(zl))) = zn - 12
	zo = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(zo)))
	zp = *(*int32)(unsafe.Add(a, uint32(gd)))
	zq = *(*int32)(unsafe.Add(a, uint32(gd)+8))
	zr = *(*int32)(unsafe.Add(a, uint32(gd)+4))
	ge = zp
	gf = zr
	k2 = zq
	goto je
aa:
	zK = m.G2
	zL = *(*int32)(unsafe.Add(a, uint32(zK)))
	*(*int32)(unsafe.Add(a, uint32(zL))) = k7
	zM = m.G2
	zN = m.G2
	zO = *(*int32)(unsafe.Add(a, uint32(zN)))
	*(*int32)(unsafe.Add(a, uint32(zM))) = zO + 4
	zP = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(zP)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = ge
	*(*int32)(unsafe.Add(a, uint32(gi)+4)) = k6
	*(*int32)(unsafe.Add(a, uint32(gi)+8)) = dF
	zQ = m.G2
	zR = m.G2
	zS = *(*int32)(unsafe.Add(a, uint32(zR)))
	*(*int32)(unsafe.Add(a, uint32(zQ))) = zS + 12
	k8 = 0
	goto Z
jf:
	zt = m.G2
	zu = m.G2
	zv = *(*int32)(unsafe.Add(a, uint32(zu)))
	*(*int32)(unsafe.Add(a, uint32(zt))) = zv - 4
	zw = m.G2
	zx = *(*int32)(unsafe.Add(a, uint32(zw)))
	zy = *(*int32)(unsafe.Add(a, uint32(zx)))
	gg = zy
	goto jg
jh:
	zA = m.G0
	bM = zA - 16
	m.G0 = bM
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = gf
	zB = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bM)+12)) = zB
	dE = bM + 8
	dF = bM
	goto ji
jj:
	m.StepsLeft = b - 1
	zD = Fn7575(m, dE)
	a = m.M
	b = m.StepsLeft
	zE = m.G1
	if zE == 1 {
		k6 = dE
		k7 = 0
		goto aa
	}
	k4 = zD
	goto jk
jl:
	dG = k4
	goto jm
jn:
	gh = 1
	m.StepsLeft = b - 1
	zH = Fn6056(m, gh, dG, ge)
	a = m.M
	b = m.StepsLeft
	zI = m.G1
	if zI == gh {
		k6 = dG
		k7 = gh
		goto aa
	}
	k5 = zH
	goto jo
jp:
	m.G0 = dF + 16
	k8 = k5
	goto Z
cW:
	zV = m.G1
	if zV == 2 {
		goto jq
	}
	gj = dH
jr:
	z2 = m.G1
	z3 = m.G1
	if z3 == 2 {
		goto js
	}
	k9 = 0
jt:
	if base.B2i32(z2 == 0)|base.B2i32(k9 == 0) != 0 {
		goto ju
	}
jv:
	Ab = m.G1
	if Ab == 0 {
		goto jw
	}
jx:
	Am = m.G1
	if Am == 1 {
		f = dH
		g = bL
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
	goto cX
jq:
	zW = m.G2
	zX = m.G2
	zY = *(*int32)(unsafe.Add(a, uint32(zX)))
	*(*int32)(unsafe.Add(a, uint32(zW))) = zY - 4
	zZ = m.G2
	z0 = *(*int32)(unsafe.Add(a, uint32(zZ)))
	z1 = *(*int32)(unsafe.Add(a, uint32(z0)))
	gj = z1
	goto jr
jy:
	Ac = m.G2
	Ad = *(*int32)(unsafe.Add(a, uint32(Ac)))
	*(*int32)(unsafe.Add(a, uint32(Ad))) = 0
	Ae = m.G2
	Af = m.G2
	Ag = *(*int32)(unsafe.Add(a, uint32(Af)))
	la = 4
	*(*int32)(unsafe.Add(a, uint32(Ae))) = Ag + la
	Ah = m.G2
	Ai = *(*int32)(unsafe.Add(a, uint32(Ah)))
	*(*int32)(unsafe.Add(a, uint32(Ai))) = gj
	Aj = m.G2
	Ak = m.G2
	Al = *(*int32)(unsafe.Add(a, uint32(Ak)))
	*(*int32)(unsafe.Add(a, uint32(Aj))) = Al + la
	goto jx
js:
	z4 = m.G2
	z5 = m.G2
	z6 = *(*int32)(unsafe.Add(a, uint32(z5)))
	*(*int32)(unsafe.Add(a, uint32(z4))) = z6 - 4
	z7 = m.G2
	z8 = *(*int32)(unsafe.Add(a, uint32(z7)))
	z9 = *(*int32)(unsafe.Add(a, uint32(z8)))
	k9 = z9
	goto jt
ju:
	m.StepsLeft = b - 1
	Fn4103(m, gj, 6, 10)
	a = m.M
	b = m.StepsLeft
	Aa = m.G1
	if Aa == 1 {
		goto jy
	}
	goto jv
jw:
	base.Wasm_trap_unreachable()
	for {
	}
cY:
	base.Wasm_trap_unreachable()
	for {
	}
c0:
	Ap = *(*int32)(unsafe.Add(a, _consts[19]))
	dI = Ap
	goto c1
c2:
	m.StepsLeft = b - 1
	Fn3962(m, dI, 16895195, 0)
	a = m.M
	b = m.StepsLeft
	Ar = m.G1
	if Ar == 1 {
		f = dI
		g = gk
		h = d
		i = gl
		j = c
		k = gm
		l = gn
		n = gp
		o = gq
		p = gr
		q = gs
		r = gt
		s = gu
		t = 34
		goto a
	}
	goto c3
c4:
	base.Wasm_trap_unreachable()
	for {
	}
c5:
	lc = 0
	Au = m.G1
	if Au == 2 {
		goto jz
	}
	bc = dK
	gE = dJ
	gF = dL
	gG = lc
jA:
	AD = m.G1
	if AD == 2 {
		goto jB
	}
	bN = lc
jC:
	AK = m.G1
	ld = 0
	if base.B2i32(AK == ld)|base.B2i32(bN == ld) != 0 {
		goto jD
	}
	aF = gG
jE:
	AN = m.G1
	if base.B2i32(AN == 0)|base.B2i32(bN == 1) != 0 {
		goto jF
	}
jG:
	AP = m.G1
	if base.B2i32(AP == 0)|base.B2i32(bN == 2) != 0 {
		goto jH
	}
	lg = bc
jI:
	AS = m.G1
	if AS == 0 {
		goto jJ
	}
	dN = lg
jK:
	AU = m.G1
	if base.B2i32(AU == 0)|base.B2i32(bN == 3) != 0 {
		goto jL
	}
	lh = dN
jM:
	AX = m.G1
	if AX == 0 {
		goto jN
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	A7 = m.G1
	if A7 == 1 {
		f = gv
		g = dJ
		h = gw
		i = dK
		j = aE
		k = dL
		l = gx
		n = gy
		o = gz
		p = gA
		q = gB
		r = gC
		s = gD
		t = 35
		goto a
	}
	gH = li
	goto c6
jz:
	Av = m.G2
	Aw = m.G2
	Ax = *(*int32)(unsafe.Add(a, uint32(Aw)))
	*(*int32)(unsafe.Add(a, uint32(Av))) = Ax - 16
	Ay = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(Ay)))
	Az = *(*int32)(unsafe.Add(a, uint32(dM)))
	AA = *(*int32)(unsafe.Add(a, uint32(dM)+8))
	AB = *(*int32)(unsafe.Add(a, uint32(dM)+12))
	AC = *(*int32)(unsafe.Add(a, uint32(dM)+4))
	bc = Az
	gE = AC
	gF = AA
	gG = AB
	goto jA
e:
	AY = m.G2
	AZ = *(*int32)(unsafe.Add(a, uint32(AY)))
	*(*int32)(unsafe.Add(a, uint32(AZ))) = dQ
	A0 = m.G2
	A1 = m.G2
	A2 = *(*int32)(unsafe.Add(a, uint32(A1)))
	*(*int32)(unsafe.Add(a, uint32(A0))) = A2 + 4
	A3 = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(A3)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dO
	*(*int32)(unsafe.Add(a, uint32(dR)+4)) = gE
	*(*int32)(unsafe.Add(a, uint32(dR)+8)) = gF
	*(*int32)(unsafe.Add(a, uint32(dR)+12)) = dP
	A4 = m.G2
	A5 = m.G2
	A6 = *(*int32)(unsafe.Add(a, uint32(A5)))
	*(*int32)(unsafe.Add(a, uint32(A4))) = A6 + 16
	li = 0
	goto ab
jB:
	AE = m.G2
	AF = m.G2
	AG = *(*int32)(unsafe.Add(a, uint32(AF)))
	*(*int32)(unsafe.Add(a, uint32(AE))) = AG - 4
	AH = m.G2
	AI = *(*int32)(unsafe.Add(a, uint32(AH)))
	AJ = *(*int32)(unsafe.Add(a, uint32(AI)))
	bN = AJ
	goto jC
jD:
	m.StepsLeft = b - 1
	AL = Fn7520(m, 16975053, 26)
	a = m.M
	b = m.StepsLeft
	AM = m.G1
	if AM == 1 {
		dO = bc
		dP = gG
		dQ = 0
		goto e
	}
	aF = AL
	goto jE
jF:
	m.StepsLeft = b - 1
	Fn8325(m, bc, gE, gF, aF)
	a = m.M
	b = m.StepsLeft
	le = 1
	AO = m.G1
	if AO == le {
		dO = bc
		dP = aF
		dQ = le
		goto e
	}
	goto jG
jH:
	lf = 1
	m.StepsLeft = b - 1
	AQ = Fn7534(m, aF, 16975013, lf)
	a = m.M
	b = m.StepsLeft
	AR = m.G1
	if AR == lf {
		dO = bc
		dP = aF
		dQ = 2
		goto e
	}
	lg = AQ
	goto jI
jJ:
	AT = *(*int32)(unsafe.Add(a, _consts[93]))
	dN = AT
	goto jK
jL:
	m.StepsLeft = b - 1
	AV = Fn3966(m, dN, aF)
	a = m.M
	b = m.StepsLeft
	AW = m.G1
	if AW == 1 {
		dO = dN
		dP = aF
		dQ = 3
		goto e
	}
	lh = AV
	goto jM
jN:
	li = lh
	goto ab
c7:
	*(*int32)(unsafe.Add(a, uint32(aE)+52)) = aE + 76
	*(*int32)(unsafe.Add(a, uint32(aE)+52)) = aE + 72
	goto c8
c9:
	Ba = m.G1
	if Ba == 2 {
		goto jO
	}
	gI = gH
jP:
	Bh = m.G1
	Bi = m.G1
	if Bi == 2 {
		goto jQ
	}
	lj = 0
jR:
	if base.B2i32(Bh == 0)|base.B2i32(lj == 0) != 0 {
		goto jS
	}
jT:
	Bq = m.G1
	if Bq == 0 {
		goto jU
	}
jV:
	BB = m.G1
	if BB == 1 {
		f = gH
		g = dJ
		h = gw
		i = dK
		j = aE
		k = dL
		l = gx
		n = gy
		o = gz
		p = gA
		q = gB
		r = gC
		s = gD
		t = 36
		goto a
	}
	goto da
jO:
	Bb = m.G2
	Bc = m.G2
	Bd = *(*int32)(unsafe.Add(a, uint32(Bc)))
	*(*int32)(unsafe.Add(a, uint32(Bb))) = Bd - 4
	Be = m.G2
	Bf = *(*int32)(unsafe.Add(a, uint32(Be)))
	Bg = *(*int32)(unsafe.Add(a, uint32(Bf)))
	gI = Bg
	goto jP
jW:
	Br = m.G2
	Bs = *(*int32)(unsafe.Add(a, uint32(Br)))
	*(*int32)(unsafe.Add(a, uint32(Bs))) = 0
	Bt = m.G2
	Bu = m.G2
	Bv = *(*int32)(unsafe.Add(a, uint32(Bu)))
	lk = 4
	*(*int32)(unsafe.Add(a, uint32(Bt))) = Bv + lk
	Bw = m.G2
	Bx = *(*int32)(unsafe.Add(a, uint32(Bw)))
	*(*int32)(unsafe.Add(a, uint32(Bx))) = gI
	By = m.G2
	Bz = m.G2
	BA = *(*int32)(unsafe.Add(a, uint32(Bz)))
	*(*int32)(unsafe.Add(a, uint32(By))) = BA + lk
	goto jV
jQ:
	Bj = m.G2
	Bk = m.G2
	Bl = *(*int32)(unsafe.Add(a, uint32(Bk)))
	*(*int32)(unsafe.Add(a, uint32(Bj))) = Bl - 4
	Bm = m.G2
	Bn = *(*int32)(unsafe.Add(a, uint32(Bm)))
	Bo = *(*int32)(unsafe.Add(a, uint32(Bn)))
	lj = Bo
	goto jR
jS:
	m.StepsLeft = b - 1
	Fn4103(m, gI, 6, 10)
	a = m.M
	b = m.StepsLeft
	Bp = m.G1
	if Bp == 1 {
		goto jW
	}
	goto jT
jU:
	base.Wasm_trap_unreachable()
	for {
	}
db:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8943(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	Fn6376(m, bf, bA)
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
	jz = *(*int32)(unsafe.Add(a, _consts[94]))
	dP = jz
	goto br
bs:
	m.StepsLeft = b - 1
	jB = Fn8456(m, bf, dP)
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
	Fn8876(m, ch, D, a8, e)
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
	km = Fn6065(m, ba, 7, 16781379, 3361)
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
	Fn8906(m, l, o, 0, cq, e, e)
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
	Fn8876(m, am, F, bi, v)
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
	lr = Fn6065(m, bd, 7, 16781379, 3361)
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
	Fn8906(m, l, o, 0, cF, v, v)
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
	l7 = Fn8910(m, cK, cJ, cI, cG, cH, cM)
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
	Fn8566(m, fc, hK)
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
		bx = 4683
		goto d
	}
	if bl&255 != 14 {
		goto c9
	}
da:
	bx = 4686
d:
	fi = dl & 1
	fj = bx
	goto K
c8:
	bx = 4684
	goto d
c9:
	fh = 4685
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
func Fn9558(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(h9)+uint32(_consts[95]))))
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(ia)+uint32(_consts[96]))))
	if e1 == 0 {
		goto ch
	}
	if T == 1 {
		goto i
	}
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(L+1))))
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(ib)+uint32(_consts[95]))))
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(ic+e1<<4)+uint32(_consts[96]))))
	if e2 == 0 {
		goto ci
	}
	if T == 2 {
		goto i
	}
	id = int32(*(*uint8)(unsafe.Add(a, uint32(L+2))))
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(id)+uint32(_consts[95]))))
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(ie+e2<<4)+uint32(_consts[96]))))
	if e3 == 0 {
		goto cj
	}
	if T == 3 {
		goto i
	}
	e4 = 4
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(L+3))))
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(ig)+uint32(_consts[95]))))
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(ih+e3<<(uint(e4)%32))+uint32(_consts[96]))))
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
	Fn9721(m, 16950255, 16908125, 365, 16855909)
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
	Fn9199(m, ao, an, bj, dh, 153, bi)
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
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(iL)+uint32(_consts[95]))))
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(iM)+uint32(_consts[96]))))
	if fj == 0 {
		goto cs
	}
	if as == 1 {
		goto j
	}
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(at+1))))
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(iN)+uint32(_consts[95]))))
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(iO+fj<<4)+uint32(_consts[96]))))
	if fk == 0 {
		goto ct
	}
	if as == 2 {
		goto j
	}
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(at+2))))
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(iP)+uint32(_consts[95]))))
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(iQ+fk<<4)+uint32(_consts[96]))))
	if fl == 0 {
		goto cu
	}
	if as == 3 {
		goto j
	}
	fm = 4
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(at+3))))
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(iR)+uint32(_consts[95]))))
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(iS+fl<<(uint(fm)%32))+uint32(_consts[96]))))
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
	Fn9721(m, 16950255, 16908125, 365, 16855909)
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
	Fn9196(m, ao, an, b2, b1, 154, b0)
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
	b8 = base.B2i32(fw != 18092008)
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
	Fn9199(m, dB, dC, dv, dw, 187, av)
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
	j3 = Fn9205(m, p, P, Q)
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
	Fn9199(m, dQ, dR, dK, dL, 187, ay)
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
	Fn9199(m, ab, aa, bq, gf, 153, k)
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
	kV = Fn9205(m, p, br, cq)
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
	Fn9196(m, ab, aa, cv, cu, 154, ct)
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
	la = Fn9205(m, p, R, U)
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
	Fn9199(m, d8, d9, d2, d3, 187, aC)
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
	lW = Fn9205(m, p, bv, cF)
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
	Fn9196(m, aB, aA, by, bx, 154, cJ)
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
	Fn9199(m, aB, aA, cL, hg, 153, ee)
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
func Fn9596(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	hl = *(*int32)(unsafe.Add(a, _consts[97]))
	bV = hl
	goto bb
bc:
	m.StepsLeft = b - 1
	hn = Fn3032(m, bV, aH)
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
	hF = *(*int32)(unsafe.Add(a, _consts[98]))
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
	hX = Fn6055(m, aO, bY, bZ, dT)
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
	id = Fn6046(m, O)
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
	ii = *(*int32)(unsafe.Add(a, _consts[98]))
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
	iA = Fn6055(m, aS, b2, b3, d2)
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
	iQ = Fn6046(m, ac)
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
	iT = *(*int32)(unsafe.Add(a, _consts[99]))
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
	jb = Fn6055(m, aV, b6, b7, d9)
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
	jr = Fn6046(m, P)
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
	ju = Fn3046(m, w, P)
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
	jA = Fn6046(m, w)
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
		jG = *(*int32)(unsafe.Add(a, _consts[98]))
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
	jY = Fn6055(m, aZ, ch, ci, el)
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
	kd = Fn6046(m, ag)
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
	kx = *(*int32)(unsafe.Add(a, _consts[97]))
	cl = kx
	goto cy
cz:
	m.StepsLeft = b - 1
	kz = Fn3032(m, cl, a3)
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
	Fn9721(m, 16981192, 16908180, 2071, 16877105)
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
	k9 = *(*int32)(unsafe.Add(a, uint32(cp<<2)+uint32(_consts[100])))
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
	lC = Fn9825(m, ah)
	a = m.M
	b = m.StepsLeft
	lD = *(*int32)(unsafe.Add(a, _consts[6]))
	cs = lC
	ct = lD
	goto d0
d1:
	eM = 0
	m.StepsLeft = b - 1
	lF = Fn7907(m, ah, cs, ct, eM)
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
	lT = Fn7914(m, cv)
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
	ml = *(*int32)(unsafe.Add(a, _consts[92]))
	bb = ml
	goto ec
ed:
	eR = 0
	m.StepsLeft = b - 1
	Fn3962(m, bb, 16845251, eR)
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
	mq = *(*int32)(unsafe.Add(a, _consts[101]))
	m.StepsLeft = b - 1
	mr = Fn9825(m, ai)
	a = m.M
	b = m.StepsLeft
	cA = mr
	cB = mq
	goto ei
ej:
	m.StepsLeft = b - 1
	mt = Fn7496(m, cB, ai, cA, a9)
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
	mH = Fn6046(m, bd)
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
	mM = *(*int32)(unsafe.Add(a, _consts[98]))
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
	m4 = Fn6055(m, bh, cD, cE, e0)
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
	nk = Fn6046(m, E)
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
	no = int32(*(*uint8)(unsafe.Add(a, uint32(nn*e6)+uint32(_consts[102]))))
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
	cG = *(*int32)(unsafe.Add(a, _consts[103]))
	if cG != 0 {
		F = cG
		goto b
	}
	cH = cG
	goto c1
c2:
	m.StepsLeft = b - 1
	nr = Fn7908(m, 16782927, 6)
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
	*(*int32)(unsafe.Add(a, _consts[103])) = bi
	F = bi
	goto b
c6:
	cI = *(*int32)(unsafe.Add(a, _consts[104]))
	if cI != 0 {
		F = cI
		goto b
	}
	cJ = cI
	goto c7
c8:
	m.StepsLeft = b - 1
	nw = Fn7908(m, 16791100, 8)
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
	*(*int32)(unsafe.Add(a, _consts[104])) = bj
	F = bj
	goto b
dc:
	cK = *(*int32)(unsafe.Add(a, _consts[105]))
	if cK != 0 {
		F = cK
		goto b
	}
	cL = cK
	goto dd
de:
	m.StepsLeft = b - 1
	nB = Fn7908(m, 16902542, 4)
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
	*(*int32)(unsafe.Add(a, _consts[105])) = bk
	F = bk
	goto b
di:
	cM = *(*int32)(unsafe.Add(a, _consts[106]))
	if cM != 0 {
		F = cM
		goto b
	}
	cN = cM
	goto dj
dk:
	m.StepsLeft = b - 1
	nG = Fn7908(m, 16854726, 5)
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
	*(*int32)(unsafe.Add(a, _consts[106])) = bl
	F = bl
	goto b
do:
	cO = *(*int32)(unsafe.Add(a, _consts[107]))
	if cO != 0 {
		F = cO
		goto b
	}
	cP = cO
	goto dp
dq:
	fb = 22
	m.StepsLeft = b - 1
	nL = Fn7908(m, 16777976, fb)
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
	*(*int32)(unsafe.Add(a, _consts[107])) = cQ
	goto dt
du:
	m.StepsLeft = b - 1
	nP = Fn7914(m, F)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = nP
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = x
	nQ = *(*int32)(unsafe.Add(a, _consts[108]))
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
	n8 = Fn6055(m, bo, cS, cT, fd)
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
	oo = Fn6046(m, R)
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
	or = Fn3046(m, t, R)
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
	ox = Fn6046(m, t)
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
	oR = *(*int32)(unsafe.Add(a, _consts[97]))
	cY = oR
	goto eN
eO:
	m.StepsLeft = b - 1
	oT = Fn3032(m, cY, br)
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
	Fn9721(m, 16981192, 16908180, 2071, 16877105)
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
	pt = *(*int32)(unsafe.Add(a, uint32(c2<<2)+uint32(_consts[100])))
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
	pW = Fn9825(m, ap)
	a = m.M
	b = m.StepsLeft
	pX = *(*int32)(unsafe.Add(a, _consts[6]))
	c5 = pW
	c6 = pX
	goto fR
fS:
	fJ = 0
	m.StepsLeft = b - 1
	pZ = Fn7907(m, ap, c5, c6, fJ)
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
	qd = Fn7914(m, c8)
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
	qz = *(*int32)(unsafe.Add(a, _consts[92]))
	bz = qz
	goto f3
f4:
	fO = 0
	m.StepsLeft = b - 1
	Fn3962(m, bz, 16845251, fO)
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
	qE = *(*int32)(unsafe.Add(a, _consts[101]))
	m.StepsLeft = b - 1
	qF = Fn9825(m, aq)
	a = m.M
	b = m.StepsLeft
	dd = qF
	de = qE
	goto f9
ga:
	m.StepsLeft = b - 1
	qH = Fn7496(m, de, aq, dd, bx)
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
	qV = Fn6046(m, bB)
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
	q0 = *(*int32)(unsafe.Add(a, _consts[98]))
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
	ri = Fn6055(m, bF, dg, dh, fX)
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
	ry = Fn6046(m, S)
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
	rC = int32(*(*uint8)(unsafe.Add(a, uint32(rB*f3)+uint32(_consts[102]))))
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
	f5 = *(*int32)(unsafe.Add(a, _consts[109]))
	if f5 != 0 {
		bJ = f5
		T = G
		goto q
	}
	f6 = 18740760
	f7 = 16871986
	goto w
gn:
	f4 = *(*int32)(unsafe.Add(a, _consts[110]))
	if f4 != 0 {
		bJ = f4
		T = G
		goto q
	}
	f6 = 18740756
	f7 = 16793994
	goto w
fh:
	m.StepsLeft = b - 1
	rF = Fn7908(m, bH, 7)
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
	rJ = Fn7914(m, bJ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = rJ
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = B
	rK = *(*int32)(unsafe.Add(a, _consts[111]))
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
	r2 = Fn6055(m, bM, dl, dm, f9)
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
	si = Fn6046(m, U)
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
	sl = Fn3046(m, u, U)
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
	sr = Fn6046(m, u)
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
	sL = Fn6055(m, bN, dt, du, gm)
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
	s1 = Fn6046(m, aA)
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
	s5 = *(*int32)(unsafe.Add(a, _consts[112]))
	bP = s5
	bQ = c + 16
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn3962(m, bP, 16784410, bQ)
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
	ta = *(*int32)(unsafe.Add(a, _consts[112]))
	dD = ta
	goto a2
a3:
	m.StepsLeft = b - 1
	Fn3962(m, dD, 16784410, c)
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
