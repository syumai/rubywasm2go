package p52

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p42"
	"unsafe"
)

func Fn93(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn908(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aN, oY, oZ, o0, o1, o2, V, o3, o4, o5, o6, o7, o8, o9, pa, pb int32
	var pc, pd, pe, pf, pg, ph, pi, pj, pk, pl, pm, hm, cE, kf, kg, kh int32
	var ki, kj, kk, kl, km, kn, ko, kp, kq, kr, ks, kt, ku, kv, kw, pn int32
	var po, pp, pq, pr, ps, pt, kx, pu, pv, ky, hn, kz, kA, kB, kC, kD int32
	var kE, kF, kG, kH, kI, kJ, kK, kL, kM, b, av, s, e, h, g, f int32
	var aw, ar, as, am, q, d, r, i, k, j, l, o, p, n, pw, kN int32
	var px, eo, db, py, pz, kO, kP, kQ, ho, hp, pA, kR, pB, pC, hq, pD int32
	var kS, kT, pE, kU, kV, kW, dc, pF, cV, kX, kY, pG, pH, kZ, bA, cW int32
	var cb, cf, k0, pI, k1, k2, cX, cY, hr, hs, pJ, dd, pK, pL, pM, pN int32
	var ep, pO, a7, ht, R, cF, t, pP, pQ, k3, de, pR, k4, hu, pS, pT int32
	var pU, pV, k5, pW, df, cg, pX, dg, pY, ch, dh, eq, pZ, p0, p1, hv int32
	var hw, er, p2, p3, cc, di, p4, p5, dj, p6, p7, es, p8, p9, et, qa int32
	var k6, qb, eu, ev, qc, qd, k7, k8, k9, hx, hy, qe, qf, la, qg, ew int32
	var qh, qi, lb, lc, bB, qj, ld, le, an, ex, bq, qk, ql, qm, lf, lg int32
	var qn, qo, ey, lh, qp, li, qq, ez, dk, qr, qs, qt, qu, qv, qw, hz int32
	var qx, qy, qz, eA, hA, hB, qA, qB, qC, qD, qE, qF, qG, qH, lj, lk int32
	var qI, qJ, ll, qK, qL, qM, qN, qO, qP, qQ, hC, qR, qS, qT, lm, qU int32
	var eB, qV, cZ, dl, qW, ln, hD, lo, lp, lq, lr, ls, lt, hE, lu, dm int32
	var ci, qX, c0, qY, lv, qZ, lw, q0, q1, eC, lx, q2, ly, q3, eD, eE int32
	var dn, q4, q5, q6, q7, q8, q9, hF, ra, rb, rc, eF, hG, hH, rd, re int32
	var rf, rg, rh, ri, rj, rk, lz, lA, rl, rm, lB, rn, ro, rp, rq, rr int32
	var rs, rt, hI, ru, rv, rw, lC, rx, eG, ry, lD, lE, hJ, c1, rz, hK int32
	var rA, lF, rB, rC, eH, lG, rD, lH, rE, eI, eJ, do, rF, rG, rH, rI int32
	var rJ, rK, hL, rL, rM, rN, eK, hM, hN, rO, rP, rQ, rR, rS, rT, rU int32
	var rV, lI, lJ, rW, rX, lK, rY, rZ, r0, r1, r2, r3, r4, hO, r5, r6 int32
	var r7, lL, r8, eL, r9, hP, hQ, hR, cG, sa, lM, sb, sc, lN, eM, lO int32
	var sd, lP, se, eN, eO, dp, sf, sg, sh, si, sj, sk, hS, sl, sm, sn int32
	var eP, hT, hU, so, sp, sq, sr, ss, st, su, sv, lQ, lR, sw, sx, lS int32
	var sy, sz, sA, sB, sC, sD, sE, hV, sF, sG, sH, lT, sI, eQ, sJ, eR int32
	var eS, eT, sK, sL, sM, bC, eU, aO, cj, sN, eV, sO, dq, sP, lU, hW int32
	var sQ, sR, sS, sT, hX, lV, lW, eW, dr, eX, hY, hZ, sU, sV, sW, ds int32
	var sX, lX, h0, lY, h1, dt, h2, du, sY, sZ, lZ, dv, s0, s1, eY, eZ int32
	var h3, s2, s3, s4, s5, s6, s7, h4, s8, s9, ta, e0, h5, h6, tb, tc int32
	var td, te, tf, tg, th, ti, l7, l8, tj, tk, l9, tl, tm, tn, to, tp int32
	var tq, tr, h7, ts, tt, tu, ma, tv, h8, tw, mb, mc, md, h9, me, ia int32
	var tx, e1, ty, mf, ib, tz, mg, ic, mh, e2, cH, bj, cI, cJ, tA, e3 int32
	var tB, e4, e5, tC, mi, tD, tE, tF, tG, tH, id, tI, tJ, tK, bD, ie int32
	var mj, tL, tM, tN, tO, tP, tQ, tR, mk, tS, ml, tT, mm, tU, ig, ih int32
	var tV, mn, tW, e6, ii, tX, mo, mp, tY, tZ, mq, t0, t1, t2, t3, t4 int32
	var t5, t6, ij, t7, t8, t9, ua, ub, ik, uc, ud, ue, uf, ug, il, mr int32
	var ms, e7, dw, uh, im, mt, cK, ui, mu, mv, in, e8, uj, uk, ul, e9 int32
	var um, un, mw, mx, a8, uo, my, mz, cd, br, bE, up, fa, mA, uq, mB int32
	var mC, mD, io, mE, mF, ip, fb, c2, ur, iq, mG, ir, is, mH, it, c3 int32
	var us, ut, mI, uu, iu, mJ, iv, dx, cL, iw, fc, uv, uw, mK, dy, ux int32
	var uy, fd, fe, ix, uz, uA, uB, uC, uD, uE, iy, uF, uG, uH, ff, iz int32
	var iA, uI, uJ, uK, uL, uM, uN, uO, uP, mL, mM, uQ, uR, mN, uS, uT int32
	var uU, uV, uW, uX, uY, iB, uZ, u0, u1, mO, u2, iC, u3, u4, mP, mQ int32
	var mR, mS, dz, dA, c4, ck, u5, mT, mU, u6, mV, mW, dB, iD, iE, iF int32
	var u7, mX, mY, fg, c5, fh, fi, fj, u8, mZ, u9, va, m0, m1, vb, iG int32
	var dC, fk, cM, vc, m2, fl, vd, ve, vf, vg, vh, vi, iH, vj, vk, vl int32
	var fm, iI, iJ, vm, vn, vo, vp, vq, vr, vs, vt, m3, m4, vu, vv, m5 int32
	var vw, vx, vy, vz, vA, vB, vC, iK, vD, vE, vF, m6, vG, iL, vH, vI int32
	var m7, fn, c6, vJ, iM, fo, m8, vK, m9, vL, fp, dD, fq, vM, vN, vO int32
	var vP, vQ, vR, iN, vS, vT, vU, fr, iO, iP, vV, vW, vX, vY, vZ, v0 int32
	var v1, v2, na, nb, v3, v4, nc, v5, v6, v7, v8, v9, wa, wb, iQ, wc int32
	var wd, we, nd, wf, fs, wg, iR, dE, cl, cN, cO, wh, wi, wj, ft, dF int32
	var wk, wl, wm, wn, fu, wo, ne, wp, wq, wr, ws, wt, fv, wu, wv, ww int32
	var wx, fw, iS, iT, nf, wy, wz, wA, wB, wC, wD, wE, ng, wF, wG, iU int32
	var wH, nh, wI, wJ, ni, wK, wL, wM, wN, wO, wP, wQ, fx, wR, wS, wT int32
	var nj, wU, iV, wV, wW, wX, fy, dG, dH, wY, nk, wZ, w0, nl, w1, w2 int32
	var w3, nm, iW, at, nn, bF, a9, ba, w4, c7, w5, w6, w7, w8, w9, no int32
	var np, nq, fz, fA, iX, xa, nr, xb, xc, fB, ns, xd, nt, xe, fC, fD int32
	var xf, xg, xh, xi, xj, xk, iY, xl, xm, xn, fE, iZ, i0, xo, xp, xq int32
	var xr, xs, xt, xu, xv, nu, nv, xw, xx, nw, xy, xz, xA, xB, xC, xD int32
	var xE, i1, xF, xG, xH, nx, xI, i2, xJ, i3, fF, xK, xL, dI, xM, xN int32
	var xO, i4, xP, Q, ny, xQ, fG, fH, fI, xR, xS, nz, i5, i6, fJ, fK int32
	var xT, nA, xU, xV, xW, xX, xY, i7, xZ, x0, x1, bG, i8, nB, x2, x3 int32
	var x4, x5, x6, x7, x8, nC, x9, nD, ya, nE, yb, i9, ja, yc, nF, yd int32
	var fL, jb, ye, nG, nH, yf, yg, nI, yh, yi, yj, yk, yl, ym, yn, jc int32
	var yo, yp, yq, yr, ys, yt, yu, nJ, jd, yv, yw, nK, yx, je, fM, nL int32
	var jf, jg, jh, yy, nM, ao, nN, cm, cn, co, cp, cq, fN, ji, fO, fP int32
	var cr, bs, cs, ct, cu, cv, cw, cx, cy, cz, yz, fQ, yA, jj, yB, yC int32
	var yD, yE, yF, fR, yG, yH, yI, yJ, bk, fS, nO, nP, yK, yL, yM, yN int32
	var yO, yP, yQ, dJ, yR, yS, nQ, fT, yT, nR, yU, fU, dK, dL, yV, yW int32
	var fV, yX, nS, yY, yZ, y0, fW, y1, y2, nT, y3, jk, y4, y5, y6, fX int32
	var dM, y7, nU, y8, y9, nV, za, zb, nW, jl, zc, zd, ze, nX, nY, zf int32
	var zg, nZ, zh, fY, fZ, f0, zi, zj, zk, zl, zm, zn, f1, zo, zp, zq int32
	var n0, zr, n1, zs, dN, zt, n2, zu, jm, n3, jn, dO, jo, cP, f2, zv int32
	var zw, n4, dP, zx, zy, f3, f4, jp, zz, zA, zB, zC, zD, zE, jq, zF int32
	var zG, zH, f5, jr, js, zI, zJ, zK, zL, zM, zN, zO, zP, n5, n6, zQ int32
	var zR, n7, zS, zT, zU, zV, zW, zX, zY, jt, zZ, z0, z1, n8, z2, ju int32
	var z3, z4, n9, oa, ob, oc, dQ, dR, c8, cA, z5, od, oe, of, f6, f7 int32
	var f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, dS, gi, gj, gk, gl, gm int32
	var gn, gp, gq, z6, W, bt, aA, aB, aC, ax, ay, bu, bl, bm, aD, aE int32
	var ap, aP, aF, aG, aH, aI, aJ, aK, aL, z7, cQ, z8, gr, og, oh, oi int32
	var z9, Aa, oj, Ab, ok, dT, gs, dU, gt, jv, Ac, jw, Ad, Ae, Af, Ag int32
	var Ah, dV, Ai, Aj, Ak, Al, Am, dW, gu, dX, ol, jx, An, Ao, Ap, Aq int32
	var Ar, As, At, gv, Au, Av, jy, dY, Aw, om, Ax, Ay, gw, Az, AA, AB int32
	var dZ, gx, AC, on, AD, AE, oo, AF, jz, AG, jA, AH, AI, op, AJ, AK int32
	var AL, AM, AN, jB, jC, jD, jE, AO, AP, AQ, AR, AS, AT, d0, AU, AV int32
	var AW, AX, AY, bH, bv, bI, bJ, bK, bL, bM, cR, bw, bN, bO, bP, bQ int32
	var bR, bS, bx, bT, bU, bV, bW, bX, AZ, oq, or, by, cS, bY, bZ, b0 int32
	var bz, bn, d1, d2, c9, b1, b2, bb, cB, b3, b4, b5, b6, b7, b8, b9 int32
	var A0, cT, cC, jF, jG, os, A1, ot, d3, gy, gz, gA, jH, A2, jI, A3 int32
	var A4, A5, A6, A7, d4, A8, A9, Ba, Bb, Bc, d5, gB, d6, ou, jJ, Bd int32
	var Be, Bf, Bg, Bh, Bi, Bj, gC, Bk, Bl, jK, d7, Bm, ov, Bn, Bo, gD int32
	var Bp, Bq, Br, d8, gE, Bs, ow, Bt, Bu, ox, Bv, jL, Bw, jM, Bx, By int32
	var oy, Bz, BA, BB, BC, BD, jN, jO, jP, jQ, BE, BF, BG, BH, BI, BJ int32
	var d9, BK, BL, BM, BN, BO, ca, ce, gF, gG, gH, ea, eb, oz, oA, gI int32
	var gJ, gK, ec, gL, gM, gN, gO, gP, gQ, gR, gS, BP, oB, jR, oC, BQ int32
	var BR, oD, jS, BS, BT, oE, BU, X, bc, aa, ab, ac, Y, U, aq, aQ int32
	var aM, ad, ae, S, au, af, ag, ah, ai, aj, ak, al, BV, BW, cU, cD int32
	var jT, jU, oF, oG, oH, gT, gU, gV, gW, jV, BX, jW, BY, BZ, B0, B1 int32
	var B2, ed, B3, B4, B5, B6, B7, ee, gX, ef, oI, jX, B8, B9, Ca, Cb int32
	var Cc, Cd, Ce, gY, Cf, Cg, jY, eg, Ch, oJ, Ci, Cj, gZ, Ck, Cl, Cm int32
	var eh, g0, Cn, oK, Co, Cp, oL, Cq, jZ, Cr, j0, Cs, Ct, oM, Cu, Cv int32
	var Cw, Cx, Cy, j1, j2, j3, j4, Cz, CA, CB, CC, CD, CE, ei, CF, CG int32
	var CH, CI, CJ, T, bo, aR, aS, aT, aU, aV, az, bp, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, bd, a5, a6, CK, oN, CL, oO, CM, g1, g2, CN int32
	var oP, CO, g3, g4, CP, CQ, CR, CS, CT, CU, j5, CV, CW, CX, g5, j6 int32
	var j7, CY, CZ, C0, C1, C2, C3, C4, C5, oQ, oR, C6, C7, oS, C8, C9 int32
	var Da, Db, Dc, Dd, De, j8, Df, Dg, Dh, oT, Di, j9, Dj, ka, kb, Dk int32
	var ej, ek, g6, g7, g8, el, em, kc, g9, ha, hb, hc, da, hd, he, hf int32
	var hg, hh, hi, hj, hk, Dl, en, Dm, Dn, Do, hl, Dp, oU, oV, Dq, be int32
	var bf, bg, bh, bi, Dr, oW, oX, kd, ke, Ds, u, v, w, x, y, z int32
	var A, B, C, D, E, F, G, H, I, J, K, L, N, O, P, Dt int32
	var Du, Dv, Dw, Dx, Dy, Z, Dz, DA, DB int32
	_, _, _ = AJ, Bz, Cu
	aN = 0
	oY = m.G1
	if oY == 2 {
		goto af
	}
	hm = l0
	cE = l1
	kf = l2
	kg = l3
	kh = l4
	ki = l5
	kj = l6
	kk = aN
	kl = aN
	km = aN
	kn = aN
	ko = aN
	kp = aN
	kq = aN
	kr = aN
	ks = aN
	kt = aN
	ku = aN
	kv = aN
	kw = aN
ag:
	pn = m.G1
	if pn == 2 {
		goto ah
	}
	kx = aN
ai:
	pu = m.G1
	if pu == 0 {
		goto aj
	}
	kC = kk
	kD = kl
	kE = ko
	kF = kp
	kG = kq
	kH = kr
	kI = ks
	kJ = kt
	kK = ku
	kL = kv
	kM = kw
ak:
	b = hm
	av = cE
	s = kf
	e = kg
	h = kh
	g = ki
	f = kj
	aw = kC
	ar = kD
	as = km
	am = kn
	q = kx
	d = kE
	r = kF
	i = kG
	k = kH
	j = kI
	l = kJ
	o = kK
	p = kL
	n = kM
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	pw = m.G1
	if pw == 0 {
		goto al
	}
	eo = av
	db = aw
am:
	py = m.G1
	if py == 0 {
		goto an
	}
	hp = eo
ao:
	pA = m.G1
	kR = 0
	if base.B2i32(pA == kR)|base.B2i32(q == kR) != 0 {
		goto ap
	}
	hq = hp
aq:
	pD = m.G1
	if pD == 0 {
		goto ar
	}
	kU = hq
	kV = db
as:
	kW = kU
	dc = kV
at:
	pF = m.G1
	if pF == 0 {
		goto au
	}
	a7 = kW
	ht = dc
	R = ar
	cF = as
	t = am
av:
	pP = m.G1
	if pP == 0 {
		goto aw
	}
	de = ht
ax:
	pR = m.G1
	if pR == 0 {
		goto ay
	}
	eu = a7
	ev = de
az:
	qc = m.G1
	if qc == 0 {
		goto aA
	}
	hy = eu
aB:
	qe = m.G1
	if base.B2i32(qe == 0)|base.B2i32(q == 1) != 0 {
		goto aC
	}
	ew = hy
aD:
	qh = m.G1
	if qh == 0 {
		goto aE
	}
	lb = R
aF:
	lc = ew
	bB = lb
aG:
	qj = m.G1
	if qj == 0 {
		goto aH
	}
	an = lc
	ex = ev
	bq = cF
aI:
	qk = m.G1
	if qk == 0 {
		goto aJ
	}
	ez = ex
	dk = bB
aK:
	qr = m.G1
	if base.B2i32(qr == 0)|base.B2i32(q == 2) != 0 {
		goto aL
	}
	eB = ez
aM:
	qV = m.G1
	if qV == 0 {
		goto aN
	}
	cZ = eB
	dl = dk
aO:
	qW = m.G1
	if qW == 0 {
		goto aP
	}
	lr = an
	ls = cZ
	lt = bq
aQ:
	hE = lr
	lu = ls
	dm = dl
	ci = lt
aR:
	qX = m.G1
	if qX == 0 {
		goto aS
	}
	eD = hE
	eE = lu
	dn = dm
aT:
	q4 = m.G1
	if base.B2i32(q4 == 0)|base.B2i32(q == 3) != 0 {
		goto aU
	}
	eG = eD
aV:
	ry = m.G1
	if ry == 0 {
		goto aW
	}
	lD = eG
	lE = eE
	hJ = dn
	c1 = ci
aX:
	rz = m.G1
	if rz == 0 {
		goto aY
	}
	eI = lD
	eJ = lE
	do = hJ
aZ:
	rF = m.G1
	if base.B2i32(rF == 0)|base.B2i32(q == 4) != 0 {
		goto a0
	}
	eL = eI
a1:
	r9 = m.G1
	if r9 == 0 {
		goto a2
	}
	hP = eL
	hQ = eJ
	hR = do
	cG = c1
a3:
	sa = m.G1
	if sa == 0 {
		goto a4
	}
	eN = hP
	eO = hQ
	dp = hR
a5:
	sf = m.G1
	if base.B2i32(sf == 0)|base.B2i32(q == 5) != 0 {
		goto a6
	}
	eQ = eN
a7:
	sJ = m.G1
	if sJ == 0 {
		goto a8
	}
	eR = eQ
	eS = eO
	eT = dp
a9:
	sK = m.G1
	if base.B2i32(sK == 0)|base.B2i32(q == 6) != 0 {
		goto ba
	}
bb:
	sM = m.G1
	if sM == 0 {
		av = eR
		aw = eS
		ar = eT
		as = cG
		am = t
		goto b
	}
	bC = eR
	eU = eS
	aO = eT
	cj = cG
o:
	sN = m.G1
	if sN != 0 {
		goto bc
	}
	eV = base.B2i32(l == 0)
bd:
	sO = m.G1
	if sO == 0 {
		goto be
	}
	dq = eV
bf:
	sP = m.G1
	if sP == 0 {
		goto bg
	}
	eX = bC
	hY = dq
	hZ = aO
bh:
	sU = m.G1
	if base.B2i32(sU == 0)|base.B2i32(q == 7) != 0 {
		goto bi
	}
	ds = hZ
bj:
	sX = m.G1
	if sX == 0 {
		goto bk
	}
	h1 = eX
	dt = hY
	h2 = cj
	du = t
bl:
	sY = m.G1
	if sY == 0 {
		goto bm
	}
	eY = h1
	eZ = dt
	h3 = h2
bn:
	s2 = m.G1
	if base.B2i32(s2 == 0)|base.B2i32(q == 8) != 0 {
		goto bo
	}
	h8 = eY
bp:
	tw = m.G1
	if tw == 0 {
		goto bq
	}
	mc = eZ
	md = h3
br:
	h9 = h8
	me = mc
	ia = md
bs:
	tx = m.G1
	if tx == 0 {
		goto bt
	}
	e2 = h9
	cH = me
	bj = ds
	cI = ia
	cJ = du
C:
	tA = m.G1
	if tA != 0 {
		goto bu
	}
	e3 = base.B2i32(e2 != s)
bv:
	tB = m.G1
	if tB == 0 {
		goto bw
	}
	e5 = e3
bx:
	tC = m.G1
	if base.B2i32(tC == 0)|base.B2i32(q == 9) != 0 {
		goto by
	}
bz:
	ub = m.G1
	if ub == 0 {
		av = e5
		aw = cH
		ar = bj
		as = cI
		am = cJ
		goto b
	}
	ik = e5
D:
	uc = m.G1
	if uc == 0 {
		goto bA
	}
	im = ik
	mt = cH
	cK = bj
bB:
	ui = m.G1
	if ui|im == 0 {
		goto bC
	}
	in = im
	e8 = mt
bD:
	uj = m.G1
	if base.B2i32(uj == 0)|base.B2i32(q == 10) != 0 {
		goto bE
	}
	e9 = in
bF:
	um = m.G1
	if um != 0 {
		goto bG
	}
	if e9 != 0 {
		iR = e9
		dE = e8
		cl = cK
		cN = cI
		cO = cJ
		goto E
	}
	un = *(*int32)(unsafe.Add(a, uint32(b)+40))
	mw = un
bH:
	mx = e8
	a8 = mw
bI:
	uo = m.G1
	if uo == 0 {
		goto bJ
	}
	cd = mx
	br = cI
	bE = cJ
bK:
	up = m.G1
	if up == 0 {
		goto bL
	}
	iv = a8
	dx = cd
	cL = cK
	iw = br
	fc = bE
bM:
	uv = m.G1
	if uv == 0 {
		goto bN
	}
	fd = iv
	fe = dx
	ix = iw
bO:
	uz = m.G1
	if base.B2i32(uz == 0)|base.B2i32(q == 11) != 0 {
		goto bP
	}
	iC = fc
bQ:
	u3 = m.G1
	if u3 != 0 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = iC
	u4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	mP = *(*int32)(unsafe.Add(a, uint32(d)+60))
	mQ = u4
	mR = mP
	mS = mP + 1
bS:
	dz = mQ
	dA = mR
	c4 = iC
	ck = mS
bT:
	u5 = m.G1
	if u5 == 0 {
		goto bU
	}
	mW = ck
	dB = dz
	iD = cL
	iE = dA
	iF = c4
bV:
	u7 = m.G1
	if u7 == 0 {
		goto bW
	}
	mY = mW
bX:
	fg = mY
	c5 = dB
	fh = iD
	fi = iE
	fj = iF
p:
	u8 = m.G1
	if u8 == 0 {
		goto bY
	}
	iG = fg
	dC = fh
	fk = fi
	cM = fj
bZ:
	vc = m.G1
	if vc == 0 {
		goto b0
	}
	fl = iG
b1:
	vd = m.G1
	if base.B2i32(vd == 0)|base.B2i32(q == 12) != 0 {
		goto b2
	}
	iL = dC
b3:
	vH = m.G1
	if vH == 0 {
		goto b4
	}
	m7 = fl
b5:
	fn = m7
	c6 = iL
b6:
	vJ = m.G1
	if vJ == 0 {
		goto b7
	}
	fp = fn
	dD = c5
	fq = fk
b8:
	vM = m.G1
	if base.B2i32(vM == 0)|base.B2i32(q == 13) != 0 {
		goto b9
	}
	fs = fp
ca:
	wg = m.G1
	if wg == 0 {
		goto cb
	}
	iR = fs
	dE = dD
	cl = c6
	cN = fq
	cO = cM
E:
	wh = m.G1
	if wh == 0 {
		goto cc
	}
	ft = iR
	dF = s
cd:
	wk = m.G1
	if base.B2i32(wk == 0)|base.B2i32(q == 14) != 0 {
		goto ce
	}
cf:
	wm = m.G1
	if wm == 0 {
		goto cg
	}
	fu = ft
ch:
	wo = m.G1
	if base.B2i32(wo == 0)|base.B2i32(q == 15) != 0 {
		goto ci
	}
	iV = fu
cj:
	wV = m.G1
	if wV == 0 {
		goto ck
	}
	fy = iV
	dG = dF
	dH = dE
cl:
	wY = m.G1
	if base.B2i32(wY == 0)|base.B2i32(q == 16) != 0 {
		goto cm
	}
	nl = fy
cn:
	w1 = m.G1
	if w1 == 0 {
		goto co
	}
	iW = nl
	at = dG
	nn = dH
	bF = cl
	a9 = cN
	ba = cO
cp:
	w4 = m.G1
	if w4 != 0 {
		goto cq
	}
	c7 = base.B2i32(i == 0)
cr:
	w5 = m.G1
	if w5 == 0 {
		goto cs
	}
	fA = iW
	iX = c7
ct:
	xa = m.G1
	if xa == 0 {
		goto cu
	}
	fC = fA
	fD = iX
cv:
	xf = m.G1
	if base.B2i32(xf == 0)|base.B2i32(q == 17) != 0 {
		goto cw
	}
	i2 = fC
cx:
	xJ = m.G1
	if xJ == 0 {
		goto cy
	}
cz:
	i3 = i2
	fF = fD
F:
	xK = m.G1
	if xK == 0 {
		goto cA
	}
	dI = i3
cB:
	xM = m.G1
	if base.B2i32(xM == 0)|base.B2i32(q == 18) != 0 {
		goto cC
	}
	i4 = fF
cD:
	xP = m.G1
	if xP == 0 {
		X = b
		bc = dI
		aa = at
		ab = e
		ac = h
		Y = g
		U = f
		aq = i4
		aQ = bF
		aM = a9
		ad = ba
		ae = q
		S = d
		au = r
		af = i
		ag = k
		ah = j
		ai = l
		aj = o
		ak = p
		al = n
		goto c
	}
	Q = dI
	ny = i4
cE:
	xQ = m.G1
	if xQ == 0 {
		goto cF
	}
	fJ = ny
	fK = bF
cG:
	xT = m.G1
	if base.B2i32(xT == 0)|base.B2i32(q == 19) != 0 {
		goto cH
	}
cI:
	ys = m.G1
	if ys == 0 {
		goto cJ
	}
	je = Q
	fM = at
	nL = fJ
	jf = fK
	jg = a9
	jh = ba
cK:
	yy = m.G1
	if yy == 0 {
		goto cL
	}
	ao = b
	nN = je
	cm = fM
	cn = e
	co = h
	cp = g
	cq = f
	fN = nL
	ji = jf
	fO = jg
	fP = jh
	cr = q
	bs = d
	cs = r
	ct = i
	cu = k
	cv = j
	cw = l
	cx = o
	cy = p
	cz = n
cM:
	yz = m.G1
	if yz != 0 {
		goto cN
	}
	fQ = bs + 60
cO:
	yA = m.G1
	if base.B2i32(yA == 0)|base.B2i32(cr == 20) != 0 {
		goto cP
	}
	n1 = fQ
cQ:
	zs = m.G1
	if zs == 0 {
		goto cR
	}
	jn = n1
	dO = fN
	jo = ji
	cP = fO
	f2 = fP
cS:
	zv = m.G1
	if zv == 0 {
		goto cT
	}
	f3 = jn
	f4 = dO
	jp = jo
cU:
	zz = m.G1
	if base.B2i32(zz == 0)|base.B2i32(cr == 21) != 0 {
		goto cV
	}
	ju = f2
cW:
	z3 = m.G1
	if z3 != 0 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(ao)+124)) = ju
	z4 = *(*int32)(unsafe.Add(a, uint32(ao)+104))
	n9 = *(*int32)(unsafe.Add(a, uint32(bs)+60))
	oa = z4
	ob = n9
	oc = n9 + 2
cY:
	dQ = oa
	dR = ob
	c8 = ju
	cA = oc
cZ:
	z5 = m.G1
	if z5 == 0 {
		goto c0
	}
	f6 = ao
	f7 = cA
	f8 = cm
	f9 = cn
	ga = co
	gb = cp
	gc = cq
	gd = dQ
	ge = dR
	gf = cP
	gg = c8
	gh = cr
	dS = bs
	gi = cs
	gj = ct
	gk = cu
	gl = cv
	gm = cw
	gn = cx
	gp = cy
	gq = cz
q:
	z6 = m.G1
	if z6 == 0 {
		goto c1
	}
	W = f6
	bt = f7
	aA = f8
	aB = f9
	aC = ga
	ax = gb
	ay = gc
	bu = gd
	bl = ge
	bm = gf
	aD = gg
	aE = gh
	ap = dS
	aP = gi
	aF = gj
	aG = gk
	aH = gl
	aI = gm
	aJ = gn
	aK = gp
	aL = gq
f:
	z7 = m.G1
	if z7 == 0 {
		goto c2
	}
	dT = bt
	gs = bu
	dU = bl
	gt = bm
	jv = aP
c3:
	Ac = m.G1
	if base.B2i32(Ac == 0)|base.B2i32(aE == 22) != 0 {
		goto c4
	}
c5:
	AY = m.G1
	if AY == 0 {
		goto c6
	}
	bH = W
	bv = dT
	bI = aA
	bJ = aB
	bK = aC
	bL = ax
	bM = ay
	cR = gs
	bw = dU
	bN = gt
	bO = aD
	bP = aE
	bQ = ap
	bR = jv
	bS = aF
	bx = aG
	bT = aH
	bU = aI
	bV = aJ
	bW = aK
	bX = aL
g:
	AZ = m.G1
	if AZ == 0 {
		goto c7
	}
	by = bH
	cS = bv
	bY = bI
	bZ = bJ
	b0 = bK
	bz = bL
	bn = bM
	d1 = cR
	d2 = bw
	c9 = bN
	b1 = bO
	b2 = bP
	bb = bQ
	cB = bR
	b3 = bS
	b4 = bx
	b5 = bT
	b6 = bU
	b7 = bV
	b8 = bW
	b9 = bX
k:
	A0 = m.G1
	if A0 == 0 {
		goto c8
	}
	d3 = cS
	gy = d1
	gz = d2
	gA = c9
	jH = cB
c9:
	A2 = m.G1
	if base.B2i32(A2 == 0)|base.B2i32(b2 == 23) != 0 {
		goto da
	}
db:
	BO = m.G1
	if BO == 0 {
		goto dc
	}
	ca = by
	ce = d3
	gF = bY
	gG = bZ
	gH = b0
	ea = bz
	eb = bn
	oz = gy
	oA = gz
	gI = gA
	gJ = b1
	gK = b2
	ec = bb
	gL = jH
	gM = b3
	gN = b4
	gO = b5
	gP = b6
	gQ = b7
	gR = b8
	gS = b9
dd:
	BP = m.G1
	if BP == 0 {
		goto de
	}
	X = ca
	bc = ce
	aa = gF
	ab = gG
	ac = gH
	Y = ea
	U = eb
	aq = oz
	aQ = oA
	aM = gI
	ad = gJ
	ae = gK
	S = ec
	au = gL
	af = gM
	ag = gN
	ah = gO
	ai = gP
	aj = gQ
	ak = gR
	al = gS
c:
	BV = m.G1
	if BV == 0 {
		goto df
	}
	gT = bc
	gU = aq
	gV = aQ
	gW = aM
	jV = au
dg:
	BX = m.G1
	if base.B2i32(BX == 0)|base.B2i32(ae == 24) != 0 {
		goto dh
	}
di:
	CJ = m.G1
	if CJ == 0 {
		goto dj
	}
	T = X
	bo = gT
	aR = aa
	aS = ab
	aT = ac
	aU = Y
	aV = U
	az = gU
	bp = gV
	aW = gW
	aX = ad
	aY = ae
	aZ = S
	a0 = jV
	a1 = af
	a2 = ag
	a3 = ah
	a4 = ai
	bd = aj
	a5 = ak
	a6 = al
e:
	CK = m.G1
	if CK == 0 {
		goto dk
	}
	g1 = bo
	g2 = bp
dl:
	CN = m.G1
	if CN == 0 {
		goto dm
	}
	g3 = g1
	g4 = g2
dn:
	CP = m.G1
	if base.B2i32(CP == 0)|base.B2i32(aY == 25) != 0 {
		goto do
	}
	j9 = g3
dp:
	Dj = m.G1
	if Dj == 0 {
		goto dq
	}
dr:
	ka = j9
	kb = g4
ds:
	Dk = m.G1
	if Dk == 0 {
		goto dt
	}
	ej = T
	ek = ka
	g6 = aR
	g7 = aS
	g8 = aT
	el = aU
	em = aV
	kc = az
	g9 = kb
	ha = aW
	hb = aX
	hc = aY
	da = aZ
	hd = a0
	he = a1
	hf = a2
	hg = a3
	hh = a4
	hi = bd
	hj = a5
	hk = a6
G:
	Dl = m.G1
	if Dl != 0 {
		goto du
	}
	en = -1
dv:
	Dm = m.G1
	if base.B2i32(Dm == 0)|base.B2i32(hc == 26) != 0 {
		goto dw
	}
	hl = ek
dx:
	Dp = m.G1
	if Dp == 0 {
		goto dy
	}
	oV = hl
dz:
	Dq = m.G1
	if Dq == 0 {
		kd = en
		ke = da
		goto H
	}
	be = oV
	bf = el
	bg = em
	bh = en
	bi = da
d:
	Dr = m.G1
	if Dr == 0 {
		goto dA
	}
	oX = bh
dB:
	kd = oX
	ke = bi
H:
	Ds = m.G1
	if Ds == 0 {
		goto dC
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	oZ = m.G2
	o0 = m.G2
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	*(*int32)(unsafe.Add(a, uint32(oZ))) = o1 - 80
	o2 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(o2)))
	o3 = *(*int32)(unsafe.Add(a, uint32(V)))
	o4 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	o5 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	o6 = *(*int32)(unsafe.Add(a, uint32(V)+16))
	o7 = *(*int32)(unsafe.Add(a, uint32(V)+20))
	o8 = *(*int32)(unsafe.Add(a, uint32(V)+24))
	o9 = *(*int32)(unsafe.Add(a, uint32(V)+28))
	pa = *(*int32)(unsafe.Add(a, uint32(V)+32))
	pb = *(*int32)(unsafe.Add(a, uint32(V)+36))
	pc = *(*int32)(unsafe.Add(a, uint32(V)+40))
	pd = *(*int32)(unsafe.Add(a, uint32(V)+44))
	pe = *(*int32)(unsafe.Add(a, uint32(V)+48))
	pf = *(*int32)(unsafe.Add(a, uint32(V)+52))
	pg = *(*int32)(unsafe.Add(a, uint32(V)+56))
	ph = *(*int32)(unsafe.Add(a, uint32(V)+60))
	pi = *(*int32)(unsafe.Add(a, uint32(V)+64))
	pj = *(*int32)(unsafe.Add(a, uint32(V)+68))
	pk = *(*int32)(unsafe.Add(a, uint32(V)+72))
	pl = *(*int32)(unsafe.Add(a, uint32(V)+76))
	pm = *(*int32)(unsafe.Add(a, uint32(V)+4))
	hm = o3
	cE = pm
	kf = o4
	kg = o5
	kh = o6
	ki = o7
	kj = o8
	kk = o9
	kl = pa
	km = pb
	kn = pc
	ko = pd
	kp = pe
	kq = pf
	kr = pg
	ks = ph
	kt = pi
	ku = pj
	kv = pk
	kw = pl
	goto ag
a:
	Dt = m.G2
	Du = *(*int32)(unsafe.Add(a, uint32(Dt)))
	*(*int32)(unsafe.Add(a, uint32(Du))) = P
	Dv = m.G2
	Dw = m.G2
	Dx = *(*int32)(unsafe.Add(a, uint32(Dw)))
	*(*int32)(unsafe.Add(a, uint32(Dv))) = Dx + 4
	Dy = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Dy)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = u
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(Z)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(Z)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(Z)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(Z)+32)) = C
	*(*int32)(unsafe.Add(a, uint32(Z)+36)) = D
	*(*int32)(unsafe.Add(a, uint32(Z)+40)) = E
	*(*int32)(unsafe.Add(a, uint32(Z)+44)) = F
	*(*int32)(unsafe.Add(a, uint32(Z)+48)) = G
	*(*int32)(unsafe.Add(a, uint32(Z)+52)) = H
	*(*int32)(unsafe.Add(a, uint32(Z)+56)) = I
	*(*int32)(unsafe.Add(a, uint32(Z)+60)) = J
	*(*int32)(unsafe.Add(a, uint32(Z)+64)) = K
	*(*int32)(unsafe.Add(a, uint32(Z)+68)) = L
	*(*int32)(unsafe.Add(a, uint32(Z)+72)) = N
	*(*int32)(unsafe.Add(a, uint32(Z)+76)) = O
	Dz = m.G2
	DA = m.G2
	DB = *(*int32)(unsafe.Add(a, uint32(DA)))
	*(*int32)(unsafe.Add(a, uint32(Dz))) = DB + 80
	m.StepsLeft = c
	return 0
ah:
	po = m.G2
	pp = m.G2
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	*(*int32)(unsafe.Add(a, uint32(po))) = pq - 4
	pr = m.G2
	ps = *(*int32)(unsafe.Add(a, uint32(pr)))
	pt = *(*int32)(unsafe.Add(a, uint32(ps)))
	kx = pt
	goto ai
aj:
	pv = m.G0
	ky = pv + -64
	m.G0 = ky
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+112))
	kz = hn + 1
	if hn != 0 {
		goto dD
	}
	kA = 0
dE:
	kB = 0
	kC = hn
	kD = kz
	kE = ky
	kF = kB
	kG = cE & 2
	kH = cE & 8
	kI = cE & 1
	kJ = cE & 4
	kK = kB
	kL = kA
	kM = cE & 32
	goto ak
dD:
	kA = kz
	goto dE
al:
	kN = *(*int32)(unsafe.Add(a, uint32(b)+40))
	px = *(*int32)(unsafe.Add(a, uint32(b)+44))
	eo = base.B2i32(uint32(px) <= uint32(kN))
	db = kN
	goto am
an:
	if eo != 0 {
		ho = eo
		goto I
	}
	pz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+240)))
	kO = pz & 64
	if kO != 0 {
		ho = kO
		goto I
	}
	kP = *(*int32)(unsafe.Add(a, uint32(b)+32))
	kQ = base.B2i32(uint32(kP) < 2)
	if uint32(kP) < 2 {
		kW = kQ
		dc = db
		goto at
	}
	ho = kQ
I:
	hp = ho
	goto ao
ap:
	m.StepsLeft = c - 1
	pB = Fn899(m, b)
	a = m.M
	c = m.StepsLeft
	pC = m.G1
	if pC == 1 {
		u = b
		v = hp
		w = s
		x = e
		y = h
		z = g
		A = f
		B = db
		C = ar
		D = as
		E = am
		F = d
		G = r
		H = i
		I = k
		J = j
		K = l
		L = o
		N = p
		O = n
		P = 0
		goto a
	}
	hq = pB
	goto aq
ar:
	kS = 0
	kT = base.B2i32(hq == kS)
	if kT != kS {
		pE = *(*int32)(unsafe.Add(a, uint32(b)+40))
		kU = kT
		kV = pE
		goto as
	}
	be = -1
	bf = g
	bg = f
	bh = db
	bi = d
	goto d
au:
	cV = dc + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cV
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(dc))))
	if kX != 13 {
		bA = kX
		cW = cV
		goto r
	}
	kY = 13
	pG = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(pG) <= uint32(cV) {
		bA = kY
		cW = cV
		goto r
	}
	pH = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	if pH != 10 {
		bA = kY
		cW = cV
		goto r
	}
	kZ = dc + 2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = kZ
	bA = 10
	cW = kZ
r:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cb <= 0 {
		hr = cb
		hs = am
		goto J
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cf == -1 {
		goto dF
	}
	switch bA - 9 {
	case 0:
		goto dG
	case 1:
		cX = 0
		cY = cb
		goto i
	default:
	case 23:
		goto dH
	}
	k1 = -1
	k2 = base.B2i32(cb <= cf)
	if cb <= cf {
		cX = k1
		cY = k2
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cf
	cX = k1
	cY = k2
i:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cX
	hr = cY
	hs = cf
J:
	if o == 0 {
		goto K
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if p != pJ {
		goto K
	}
	dd = cW - 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dd
	pK = int32(*(*uint16)(unsafe.Add(a, uint32(b)+240)))
	pL = pK & 65471
	*(*uint16)(unsafe.Add(a, uint32(b)+240)) = uint16(pL)
	pM = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(dd) <= uint32(pM) {
		be = bA
		bf = g
		bg = f
		bh = dd
		bi = d
		goto d
	}
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(dd))))
	if pN != 10 {
		be = bA
		bf = g
		bg = f
		bh = dd
		bi = d
		goto d
	}
	ep = cW - 2
	pO = int32(*(*uint8)(unsafe.Add(a, uint32(ep))))
	if pO != 13 {
		be = bA
		bf = g
		bg = f
		bh = ep
		bi = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ep
	be = bA
	bf = g
	bg = f
	bh = ep
	bi = d
	goto d
dF:
	if bA != 10 {
		hr = cb
		hs = cf
		goto J
	}
	cX = 0
	cY = cb
	goto i
dG:
	k0 = 8
	pI = base.I32_div_s(cf, k0)
	cX = pI<<3 + k0
	cY = cb
	goto i
dH:
	cX = cf + 1
	cY = cb
	goto i
K:
	a7 = bA
	ht = base.B2i32(e == 0)
	R = cW
	cF = hr
	t = hs
	goto av
aw:
	if ht != 0 {
		goto dI
	}
	if a7 == e {
		pQ = *(*int32)(unsafe.Add(a, uint32(h)))
		k3 = pQ + 1
		*(*int32)(unsafe.Add(a, uint32(h))) = k3
		X = b
		bc = k3
		aa = s
		ab = e
		ac = h
		Y = g
		U = f
		aq = e
		aQ = R
		aM = cF
		ad = t
		ae = q
		S = d
		au = r
		af = i
		ag = k
		ah = j
		ai = l
		aj = o
		ak = p
		al = n
		goto c
	}
dI:
	de = base.B2i32(a7 != s)
	goto ax
ay:
	if de == 0 {
		goto dJ
	}
	if i == 0 {
		goto L
	}
	if a7 != 35 {
		goto L
	}
	df = R + 1
	cg = *(*int32)(unsafe.Add(a, uint32(b)+44))
	pX = base.B2i32(uint32(cg) <= uint32(df))
	if uint32(cg) <= uint32(df) {
		bH = b
		bv = a7
		bI = s
		bJ = e
		bK = h
		bL = g
		bM = f
		cR = df
		bw = R
		bN = cg
		bO = pX
		bP = q
		bQ = d
		bR = r
		bS = i
		bx = k
		bT = j
		bU = l
		bV = o
		bW = p
		bX = n
		goto g
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if dg != 36 {
		goto dK
	}
	ch = int32(*(*int8)(unsafe.Add(a, uint32(df))))
	dh = base.B2i32(ch != 45)
	if dh == 0 {
		goto dL
	}
	if 4294967202 <= uint32(ch-127) {
		goto dM
	}
	if uint32(ch-58) < 4294967286 {
		cc = ch
		di = dh
		goto j
	}
h:
	dj = R - 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dj
	p6 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+240)))
	p7 = p6 & 65471
	*(*uint16)(unsafe.Add(a, uint32(b)+240)) = uint16(p7)
	es = 35
	p8 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(dj) <= uint32(p8) {
		be = es
		bf = g
		bg = f
		bh = dj
		bi = d
		goto d
	}
	p9 = int32(*(*uint8)(unsafe.Add(a, uint32(dj))))
	if p9 != 10 {
		be = es
		bf = g
		bg = f
		bh = dj
		bi = d
		goto d
	}
	et = R - 2
	qa = int32(*(*uint8)(unsafe.Add(a, uint32(et))))
	if qa != 13 {
		be = es
		bf = g
		bg = f
		bh = et
		bi = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = et
	be = es
	bf = g
	bg = f
	bh = et
	bi = d
	goto d
dJ:
	if h != 0 {
		goto dN
	}
dO:
	hu = R - 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hu
	pS = int32(*(*uint16)(unsafe.Add(a, uint32(b)+240)))
	pT = pS & 65471
	*(*uint16)(unsafe.Add(a, uint32(b)+240)) = uint16(pT)
	pU = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(hu) <= uint32(pU) {
		goto s
	}
	pV = int32(*(*uint8)(unsafe.Add(a, uint32(hu))))
	if pV != 10 {
		goto s
	}
	k5 = R - 2
	pW = int32(*(*uint8)(unsafe.Add(a, uint32(k5))))
	if pW != 13 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k5
s:
	be = s
	bf = g
	bg = f
	bh = de
	bi = d
	goto d
dN:
	k4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if k4 != 0 {
		je = k4
		fM = s
		nL = de
		jf = R
		jg = cF
		jh = t
		goto cK
	}
	goto dO
L:
	k6 = base.B2i32(a7 != 92)
	if a7 != 92 {
		bH = b
		bv = a7
		bI = s
		bJ = e
		bK = h
		bL = g
		bM = f
		cR = k6
		bw = R
		bN = cF
		bO = t
		bP = q
		bQ = d
		bR = r
		bS = i
		bx = k
		bT = j
		bU = l
		bV = o
		bW = p
		bX = n
		goto g
	}
	qb = *(*int32)(unsafe.Add(a, uint32(b)+44))
	eu = base.B2i32(uint32(qb) <= uint32(R))
	ev = k6
	goto az
j:
	if 127 < uint32(cc) {
		goto h
	}
	p4 = base.B2i32(cc == 95)
	if cc == 95 {
		goto h
	}
	p5 = base.B2i32(uint32(cc&95-91) < 4294967270)
	if uint32(cc&95-91) < 4294967270 {
		bH = b
		bv = a7
		bI = s
		bJ = e
		bK = h
		bL = g
		bM = f
		cR = p5
		bw = R
		bN = p4
		bO = di
		bP = q
		bQ = d
		bR = r
		bS = i
		bx = k
		bT = j
		bU = l
		bV = o
		bW = p
		bX = n
		goto g
	}
	goto h
dP:
	hv = int32(*(*int8)(unsafe.Add(a, uint32(df))))
	hw = base.B2i32(hv != 64)
	if hv != 64 {
		cc = hv
		di = hw
		goto j
	}
	er = R + 2
	p2 = base.B2i32(uint32(cg) <= uint32(er))
	if uint32(cg) <= uint32(er) {
		bH = b
		bv = a7
		bI = s
		bJ = e
		bK = h
		bL = g
		bM = f
		cR = er
		bw = R
		bN = p2
		bO = hw
		bP = q
		bQ = d
		bR = r
		bS = i
		bx = k
		bT = j
		bU = l
		bV = o
		bW = p
		bX = n
		goto g
	}
	p3 = int32(*(*int8)(unsafe.Add(a, uint32(er))))
	cc = p3
	di = hw
	goto j
dK:
	if dg == 64 {
		goto dP
	}
	pY = base.B2i32(dg == 123)
	if dg == 123 {
		goto h
	}
	bH = b
	bv = a7
	bI = s
	bJ = e
	bK = h
	bL = g
	bM = f
	cR = pY
	bw = R
	bN = cg
	bO = dg
	bP = q
	bQ = d
	bR = r
	bS = i
	bx = k
	bT = j
	bU = l
	bV = o
	bW = p
	bX = n
	goto g
dL:
	eq = R + 2
	pZ = base.B2i32(uint32(cg) <= uint32(eq))
	if uint32(cg) <= uint32(eq) {
		bH = b
		bv = a7
		bI = s
		bJ = e
		bK = h
		bL = g
		bM = f
		cR = eq
		bw = R
		bN = pZ
		bO = dh
		bP = q
		bQ = d
		bR = r
		bS = i
		bx = k
		bT = j
		bU = l
		bV = o
		bW = p
		bX = n
		goto g
	}
	p0 = int32(*(*int8)(unsafe.Add(a, uint32(eq))))
	cc = p0
	di = dh
	goto j
dM:
	p1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ch-32)>>3)&536870908)+uint32(_consts[0])))
	if int32(uint32(p1)>>(uint(ch)%32))&1 != 0 {
		goto h
	}
	if uint32(ch-58) < 4294967286 {
		cc = ch
		di = dh
		goto j
	}
	goto h
aA:
	if eu != 0 {
		hx = eu
		goto M
	}
	qd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+240)))
	k7 = qd & 64
	if k7 != 0 {
		hx = k7
		goto M
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	k9 = base.B2i32(uint32(k8) < 2)
	if uint32(k8) < 2 {
		lc = k9
		bB = R
		goto aG
	}
	hx = k9
M:
	hy = hx
	goto aB
aC:
	m.StepsLeft = c - 1
	qf = Fn899(m, b)
	a = m.M
	c = m.StepsLeft
	la = 1
	qg = m.G1
	if qg == la {
		u = b
		v = hy
		w = s
		x = e
		y = h
		z = g
		A = f
		B = ev
		C = R
		D = cF
		E = t
		F = d
		G = r
		H = i
		I = k
		J = j
		K = l
		L = o
		N = p
		O = n
		P = la
		goto a
	}
	ew = qf
	goto aD
aE:
	if ew != 0 {
		f6 = b
		f7 = ew
		f8 = s
		f9 = e
		ga = h
		gb = g
		gc = f
		gd = ev
		ge = R
		gf = cF
		gg = t
		gh = q
		dS = d
		gi = r
		gj = i
		gk = k
		gl = j
		gm = l
		gn = o
		gp = p
		gq = n
		goto q
	}
	qi = *(*int32)(unsafe.Add(a, uint32(b)+40))
	lb = qi
	goto aF
aH:
	ld = bB + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ld
	le = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	an = le
	ex = ld
	bq = le - 10
	goto aI
aJ:
	switch bq {
	case 0:
		hE = an
		lu = ex
		dm = bB
		ci = bq
		goto aR
	case 1, 2:
		goto dQ
	case 3:
		cZ = ex
		dl = bB
		goto aO
	default:
	}
	ql = base.B2i32(an == 92)
	if an == 92 {
		lD = an
		lE = ql
		hJ = bB
		c1 = bq
		goto aX
	}
	qm = base.B2i32(an == 117)
	if an == 117 {
		hP = an
		hQ = qm
		hR = bB
		cG = bq
		goto a3
	}
dQ:
	lf = base.B2i32(0 <= base.I32_extend8_s(an))
	if 0 <= base.I32_extend8_s(an) {
		bC = an
		eU = lf
		aO = bB
		cj = bq
		goto o
	}
	if i != 0 {
		by = b
		cS = an
		bY = s
		bZ = e
		b0 = h
		bz = g
		bn = f
		d1 = lf
		d2 = bB
		c9 = bq
		b1 = t
		b2 = q
		bb = d
		cB = r
		b3 = i
		b4 = k
		b5 = j
		b6 = l
		b7 = o
		b8 = p
		b9 = n
		goto k
	}
	lg = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = lg + 1
	qn = *(*int32)(unsafe.Add(a, uint32(b)+124))
	qo = 92
	*(*uint8)(unsafe.Add(a, uint32(qn+lg))) = uint8(qo)
	ey = *(*int32)(unsafe.Add(a, uint32(b)+108))
	lh = *(*int32)(unsafe.Add(a, uint32(b)+104))
	qp = base.B2i32(lh < ey)
	if lh < ey {
		by = b
		cS = an
		bY = s
		bZ = e
		b0 = h
		bz = g
		bn = f
		d1 = ey
		d2 = qp
		c9 = bq
		b1 = t
		b2 = q
		bb = d
		cB = r
		b3 = i
		b4 = k
		b5 = j
		b6 = l
		b7 = o
		b8 = p
		b9 = n
		goto k
	}
	li = ey << 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = li
	qq = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ez = li
	dk = qq
	goto aK
aL:
	qs = m.G1
	if qs == 2 {
		goto dR
	}
	eA = dk
	hA = ez
	hB = 1
dS:
	qA = m.G1
	qB = m.G1
	if qB == 2 {
		goto dT
	}
	lj = 0
dU:
	if base.B2i32(qA == 0)|base.B2i32(lj == 0) != 0 {
		goto dV
	}
	ll = eA
dW:
	qK = m.G1
	if qK == 0 {
		goto dX
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	qU = m.G1
	if qU == 1 {
		u = b
		v = an
		w = s
		x = e
		y = h
		z = g
		A = f
		B = ez
		C = dk
		D = bq
		E = t
		F = d
		G = r
		H = i
		I = k
		J = j
		K = l
		L = o
		N = p
		O = n
		P = 2
		goto a
	}
	eB = lm
	goto aM
dR:
	qt = m.G2
	qu = m.G2
	qv = *(*int32)(unsafe.Add(a, uint32(qu)))
	*(*int32)(unsafe.Add(a, uint32(qt))) = qv - 12
	qw = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(qw)))
	qx = *(*int32)(unsafe.Add(a, uint32(hz)))
	qy = *(*int32)(unsafe.Add(a, uint32(hz)+4))
	qz = *(*int32)(unsafe.Add(a, uint32(hz)+8))
	eA = qx
	hA = qy
	hB = qz
	goto dS
dY:
	qL = m.G2
	qM = *(*int32)(unsafe.Add(a, uint32(qL)))
	*(*int32)(unsafe.Add(a, uint32(qM))) = lk
	qN = m.G2
	qO = m.G2
	qP = *(*int32)(unsafe.Add(a, uint32(qO)))
	*(*int32)(unsafe.Add(a, uint32(qN))) = qP + 4
	qQ = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(qQ)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = eA
	*(*int32)(unsafe.Add(a, uint32(hC)+4)) = hA
	*(*int32)(unsafe.Add(a, uint32(hC)+8)) = hB
	qR = m.G2
	qS = m.G2
	qT = *(*int32)(unsafe.Add(a, uint32(qS)))
	*(*int32)(unsafe.Add(a, uint32(qR))) = qT + 12
	lm = 0
	goto N
dT:
	qC = m.G2
	qD = m.G2
	qE = *(*int32)(unsafe.Add(a, uint32(qD)))
	*(*int32)(unsafe.Add(a, uint32(qC))) = qE - 4
	qF = m.G2
	qG = *(*int32)(unsafe.Add(a, uint32(qF)))
	qH = *(*int32)(unsafe.Add(a, uint32(qG)))
	lj = qH
	goto dU
dV:
	lk = 0
	m.StepsLeft = c - 1
	qI = Fn4582(m, eA, hA, hB, lk)
	a = m.M
	c = m.StepsLeft
	qJ = m.G1
	if qJ == 1 {
		goto dY
	}
	ll = qI
	goto dW
dX:
	lm = ll
	goto N
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eB
	by = b
	cS = an
	bY = s
	bZ = e
	b0 = h
	bz = g
	bn = f
	d1 = eB
	d2 = dk
	c9 = bq
	b1 = t
	b2 = q
	bb = d
	cB = r
	b3 = i
	b4 = k
	b5 = j
	b6 = l
	b7 = o
	b8 = p
	b9 = n
	goto k
aP:
	ln = *(*int32)(unsafe.Add(a, uint32(b)+44))
	hD = base.B2i32(uint32(ln) <= uint32(cZ))
	if uint32(ln) <= uint32(cZ) {
		bC = an
		eU = cZ
		aO = dl
		cj = hD
		goto o
	}
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	lp = base.B2i32(lo != 10)
	if lo != 10 {
		bC = an
		eU = lp
		aO = dl
		cj = hD
		goto o
	}
	lq = dl + 2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = lq
	lr = lq
	ls = lp
	lt = hD
	goto aQ
aS:
	c0 = 10
	if k != 0 {
		T = b
		bo = hE
		aR = s
		aS = e
		aT = h
		aU = g
		aV = f
		az = c0
		bp = dm
		aW = ci
		aX = t
		aY = q
		aZ = d
		a0 = r
		a1 = i
		a2 = k
		a3 = j
		a4 = l
		bd = o
		a5 = p
		a6 = n
		goto e
	}
	if i == 0 {
		goto dZ
	}
	qY = base.B2i32(n == 0)
	if n == 0 {
		av = qY
		aw = c0
		ar = dm
		as = ci
		am = t
		goto b
	}
	lv = *(*int32)(unsafe.Add(a, uint32(b)+116))
	qZ = base.B2i32(lv < 0)
	if lv < 0 {
		av = qZ
		aw = c0
		ar = dm
		as = ci
		am = t
		goto b
	}
	if s == 10 {
		be = 92
		bf = g
		bg = f
		bh = c0
		bi = d
		goto d
	}
dZ:
	lw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = lw + 1
	q0 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	q1 = 92
	*(*uint8)(unsafe.Add(a, uint32(q0+lw))) = uint8(q1)
	eC = *(*int32)(unsafe.Add(a, uint32(b)+108))
	lx = *(*int32)(unsafe.Add(a, uint32(b)+104))
	q2 = base.B2i32(lx < eC)
	if lx < eC {
		T = b
		bo = eC
		aR = s
		aS = e
		aT = h
		aU = g
		aV = f
		az = c0
		bp = q2
		aW = ci
		aX = t
		aY = q
		aZ = d
		a0 = r
		a1 = i
		a2 = k
		a3 = j
		a4 = l
		bd = o
		a5 = p
		a6 = n
		goto e
	}
	ly = eC << 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ly
	q3 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	eD = ly
	eE = c0
	dn = q3
	goto aT
aU:
	q5 = m.G1
	if q5 == 2 {
		goto d0
	}
	eF = dn
	hG = eD
	hH = 1
d1:
	rd = m.G1
	re = m.G1
	if re == 2 {
		goto d2
	}
	lz = 0
d3:
	if base.B2i32(rd == 0)|base.B2i32(lz == 0) != 0 {
		goto d4
	}
	lB = eF
d5:
	rn = m.G1
	if rn == 0 {
		goto d6
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	rx = m.G1
	if rx == 1 {
		u = b
		v = eD
		w = s
		x = e
		y = h
		z = g
		A = f
		B = eE
		C = dn
		D = ci
		E = t
		F = d
		G = r
		H = i
		I = k
		J = j
		K = l
		L = o
		N = p
		O = n
		P = 3
		goto a
	}
	eG = lC
	goto aV
d0:
	q6 = m.G2
	q7 = m.G2
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)))
	*(*int32)(unsafe.Add(a, uint32(q6))) = q8 - 12
	q9 = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(q9)))
	ra = *(*int32)(unsafe.Add(a, uint32(hF)))
	rb = *(*int32)(unsafe.Add(a, uint32(hF)+4))
	rc = *(*int32)(unsafe.Add(a, uint32(hF)+8))
	eF = ra
	hG = rb
	hH = rc
	goto d1
d7:
	ro = m.G2
	rp = *(*int32)(unsafe.Add(a, uint32(ro)))
	*(*int32)(unsafe.Add(a, uint32(rp))) = lA
	rq = m.G2
	rr = m.G2
	rs = *(*int32)(unsafe.Add(a, uint32(rr)))
	*(*int32)(unsafe.Add(a, uint32(rq))) = rs + 4
	rt = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(rt)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = eF
	*(*int32)(unsafe.Add(a, uint32(hI)+4)) = hG
	*(*int32)(unsafe.Add(a, uint32(hI)+8)) = hH
	ru = m.G2
	rv = m.G2
	rw = *(*int32)(unsafe.Add(a, uint32(rv)))
	*(*int32)(unsafe.Add(a, uint32(ru))) = rw + 12
	lC = 0
	goto O
d2:
	rf = m.G2
	rg = m.G2
	rh = *(*int32)(unsafe.Add(a, uint32(rg)))
	*(*int32)(unsafe.Add(a, uint32(rf))) = rh - 4
	ri = m.G2
	rj = *(*int32)(unsafe.Add(a, uint32(ri)))
	rk = *(*int32)(unsafe.Add(a, uint32(rj)))
	lz = rk
	goto d3
d4:
	lA = 0
	m.StepsLeft = c - 1
	rl = Fn4582(m, eF, hG, hH, lA)
	a = m.M
	c = m.StepsLeft
	rm = m.G1
	if rm == 1 {
		goto d7
	}
	lB = rl
	goto d5
d6:
	lC = lB
	goto O
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eG
	T = b
	bo = eG
	aR = s
	aS = e
	aT = h
	aU = g
	aV = f
	az = eE
	bp = dn
	aW = ci
	aX = t
	aY = q
	aZ = d
	a0 = r
	a1 = i
	a2 = k
	a3 = j
	a4 = l
	bd = o
	a5 = p
	a6 = n
	goto e
aY:
	hK = 92
	rA = base.B2i32(j == 0)
	if j == 0 {
		T = b
		bo = rA
		aR = s
		aS = e
		aT = h
		aU = g
		aV = f
		az = hK
		bp = hJ
		aW = c1
		aX = t
		aY = q
		aZ = d
		a0 = r
		a1 = i
		a2 = k
		a3 = j
		a4 = l
		bd = o
		a5 = p
		a6 = n
		goto e
	}
	lF = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = lF + 1
	rB = *(*int32)(unsafe.Add(a, uint32(b)+124))
	rC = 92
	*(*uint8)(unsafe.Add(a, uint32(rB+lF))) = uint8(rC)
	eH = *(*int32)(unsafe.Add(a, uint32(b)+108))
	lG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	rD = base.B2i32(lG < eH)
	if lG < eH {
		T = b
		bo = eH
		aR = s
		aS = e
		aT = h
		aU = g
		aV = f
		az = hK
		bp = rD
		aW = c1
		aX = t
		aY = q
		aZ = d
		a0 = r
		a1 = i
		a2 = k
		a3 = j
		a4 = l
		bd = o
		a5 = p
		a6 = n
		goto e
	}
	lH = eH << 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = lH
	rE = *(*int32)(unsafe.Add(a, uint32(b)+124))
	eI = lH
	eJ = hK
	do = rE
	goto aZ
a0:
	rG = m.G1
	if rG == 2 {
		goto d8
	}
	eK = do
	hM = eI
	hN = 1
d9:
	rO = m.G1
	rP = m.G1
	if rP == 2 {
		goto ea
	}
	lI = 0
eb:
	if base.B2i32(rO == 0)|base.B2i32(lI == 0) != 0 {
		goto ec
	}
	lK = eK
ed:
	rY = m.G1
	if rY == 0 {
		goto ee
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	r8 = m.G1
	if r8 == 1 {
		u = b
		v = eI
		w = s
		x = e
		y = h
		z = g
		A = f
		B = eJ
		C = do
		D = c1
		E = t
		F = d
		G = r
		H = i
		I = k
		J = j
		K = l
		L = o
		N = p
		O = n
		P = 4
		goto a
	}
	eL = lL
	goto a1
d8:
	rH = m.G2
	rI = m.G2
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)))
	*(*int32)(unsafe.Add(a, uint32(rH))) = rJ - 12
	rK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(rK)))
	rL = *(*int32)(unsafe.Add(a, uint32(hL)))
	rM = *(*int32)(unsafe.Add(a, uint32(hL)+4))
	rN = *(*int32)(unsafe.Add(a, uint32(hL)+8))
	eK = rL
	hM = rM
	hN = rN
	goto d9
ef:
	rZ = m.G2
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)))
	*(*int32)(unsafe.Add(a, uint32(r0))) = lJ
	r1 = m.G2
	r2 = m.G2
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)))
	*(*int32)(unsafe.Add(a, uint32(r1))) = r3 + 4
	r4 = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(r4)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = eK
	*(*int32)(unsafe.Add(a, uint32(hO)+4)) = hM
	*(*int32)(unsafe.Add(a, uint32(hO)+8)) = hN
	r5 = m.G2
	r6 = m.G2
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)))
	*(*int32)(unsafe.Add(a, uint32(r5))) = r7 + 12
	lL = 0
	goto P
ea:
	rQ = m.G2
	rR = m.G2
	rS = *(*int32)(unsafe.Add(a, uint32(rR)))
	*(*int32)(unsafe.Add(a, uint32(rQ))) = rS - 4
	rT = m.G2
	rU = *(*int32)(unsafe.Add(a, uint32(rT)))
	rV = *(*int32)(unsafe.Add(a, uint32(rU)))
	lI = rV
	goto eb
ec:
	lJ = 0
	m.StepsLeft = c - 1
	rW = Fn4582(m, eK, hM, hN, lJ)
	a = m.M
	c = m.StepsLeft
	rX = m.G1
	if rX == 1 {
		goto ef
	}
	lK = rW
	goto ed
ee:
	lL = lK
	goto P
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eL
	T = b
	bo = eL
	aR = s
	aS = e
	aT = h
	aU = g
	aV = f
	az = eJ
	bp = do
	aW = c1
	aX = t
	aY = q
	aZ = d
	a0 = r
	a1 = i
	a2 = k
	a3 = j
	a4 = l
	bd = o
	a5 = p
	a6 = n
	goto e
a4:
	if i != 0 {
		eR = hP
		eS = hQ
		eT = hR
		goto a9
	}
	lM = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = lM + 1
	sb = *(*int32)(unsafe.Add(a, uint32(b)+124))
	sc = 92
	*(*uint8)(unsafe.Add(a, uint32(sb+lM))) = uint8(sc)
	lN = 117
	eM = *(*int32)(unsafe.Add(a, uint32(b)+108))
	lO = *(*int32)(unsafe.Add(a, uint32(b)+104))
	sd = base.B2i32(lO < eM)
	if lO < eM {
		T = b
		bo = eM
		aR = s
		aS = e
		aT = h
		aU = g
		aV = f
		az = lN
		bp = sd
		aW = cG
		aX = t
		aY = q
		aZ = d
		a0 = r
		a1 = i
		a2 = k
		a3 = j
		a4 = l
		bd = o
		a5 = p
		a6 = n
		goto e
	}
	lP = eM << 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = lP
	se = *(*int32)(unsafe.Add(a, uint32(b)+124))
	eN = lP
	eO = lN
	dp = se
	goto a5
a6:
	sg = m.G1
	if sg == 2 {
		goto eg
	}
	eP = dp
	hT = eN
	hU = 1
eh:
	so = m.G1
	sp = m.G1
	if sp == 2 {
		goto ei
	}
	lQ = 0
ej:
	if base.B2i32(so == 0)|base.B2i32(lQ == 0) != 0 {
		goto ek
	}
	lS = eP
el:
	sy = m.G1
	if sy == 0 {
		goto em
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	sI = m.G1
	if sI == 1 {
		u = b
		v = eN
		w = s
		x = e
		y = h
		z = g
		A = f
		B = eO
		C = dp
		D = cG
		E = t
		F = d
		G = r
		H = i
		I = k
		J = j
		K = l
		L = o
		N = p
		O = n
		P = 5
		goto a
	}
	eQ = lT
	goto a7
eg:
	sh = m.G2
	si = m.G2
	sj = *(*int32)(unsafe.Add(a, uint32(si)))
	*(*int32)(unsafe.Add(a, uint32(sh))) = sj - 12
	sk = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(sk)))
	sl = *(*int32)(unsafe.Add(a, uint32(hS)))
	sm = *(*int32)(unsafe.Add(a, uint32(hS)+4))
	sn = *(*int32)(unsafe.Add(a, uint32(hS)+8))
	eP = sl
	hT = sm
	hU = sn
	goto eh
en:
	sz = m.G2
	sA = *(*int32)(unsafe.Add(a, uint32(sz)))
	*(*int32)(unsafe.Add(a, uint32(sA))) = lR
	sB = m.G2
	sC = m.G2
	sD = *(*int32)(unsafe.Add(a, uint32(sC)))
	*(*int32)(unsafe.Add(a, uint32(sB))) = sD + 4
	sE = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(sE)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = eP
	*(*int32)(unsafe.Add(a, uint32(hV)+4)) = hT
	*(*int32)(unsafe.Add(a, uint32(hV)+8)) = hU
	sF = m.G2
	sG = m.G2
	sH = *(*int32)(unsafe.Add(a, uint32(sG)))
	*(*int32)(unsafe.Add(a, uint32(sF))) = sH + 12
	lT = 0
	goto Q
ei:
	sq = m.G2
	sr = m.G2
	ss = *(*int32)(unsafe.Add(a, uint32(sr)))
	*(*int32)(unsafe.Add(a, uint32(sq))) = ss - 4
	st = m.G2
	su = *(*int32)(unsafe.Add(a, uint32(st)))
	sv = *(*int32)(unsafe.Add(a, uint32(su)))
	lQ = sv
	goto ej
ek:
	lR = 0
	m.StepsLeft = c - 1
	sw = Fn4582(m, eP, hT, hU, lR)
	a = m.M
	c = m.StepsLeft
	sx = m.G1
	if sx == 1 {
		goto en
	}
	lS = sw
	goto el
em:
	lT = lS
	goto Q
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eQ
	T = b
	bo = eQ
	aR = s
	aS = e
	aT = h
	aU = g
	aV = f
	az = eO
	bp = dp
	aW = cG
	aX = t
	aY = q
	aZ = d
	a0 = r
	a1 = i
	a2 = k
	a3 = j
	a4 = l
	bd = o
	a5 = p
	a6 = n
	goto e
ba:
	m.StepsLeft = c - 1
	Fn919(m, b, f, s, l)
	a = m.M
	c = m.StepsLeft
	sL = m.G1
	if sL == 1 {
		u = b
		v = eR
		w = s
		x = e
		y = h
		z = g
		A = f
		B = eS
		C = eT
		D = cG
		E = t
		F = d
		G = r
		H = i
		I = k
		J = j
		K = l
		L = o
		N = p
		O = n
		P = 6
		goto a
	}
	goto bb
bc:
	eV = eU
	goto bd
be:
	if eV != 0 {
		iW = bC
		at = s
		nn = eV
		bF = aO
		a9 = cj
		ba = t
		goto cp
	}
	dq = bC - 67
	goto bf
bg:
	switch dq {
	case 0, 10:
		hW = dq
		goto eo
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		e2 = bC
		cH = dq
		bj = aO
		cI = cj
		cJ = t
		goto C
	default:
	}
	lU = base.B2i32(bC != 99)
	if bC != 99 {
		e2 = bC
		cH = lU
		bj = aO
		cI = cj
		cJ = t
		goto C
	}
	hW = lU
eo:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aO
	sQ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+240)))
	sR = sQ & 65471
	*(*uint16)(unsafe.Add(a, uint32(b)+240)) = uint16(sR)
	sS = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(aO) <= uint32(sS) {
		eW = hW
		dr = aO
		goto t
	}
	sT = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if sT != 10 {
		eW = hW
		dr = aO
		goto t
	}
	hX = aO - 1
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(hX))))
	lW = base.B2i32(lV != 13)
	if lV != 13 {
		eW = lW
		dr = aO
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hX
	eW = lW
	dr = hX
t:
	eX = dr - 1
	hY = eW
	hZ = dr
	goto bh
bi:
	m.StepsLeft = c - 1
	sV = Fn921(m, b, 0, eX)
	a = m.M
	c = m.StepsLeft
	sW = m.G1
	if sW == 1 {
		u = b
		v = eX
		w = s
		x = e
		y = h
		z = g
		A = f
		B = hY
		C = hZ
		D = cj
		E = t
		F = d
		G = r
		H = i
		I = k
		J = j
		K = l
		L = o
		N = p
		O = n
		P = 7
		goto a
	}
	ds = sV
	goto bj
bk:
	lX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	h0 = lX + 4
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h0
	lY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	h1 = lY
	dt = h0
	h2 = lX
	du = base.B2i32(lY <= h0)
	goto bl
bm:
	if du == 0 {
		goto ep
	}
	lZ = h1
eq:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dv = lZ << 1
	s0 = base.B2i32(dv <= dt)
	if dv <= dt {
		lZ = dv
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dv
	s1 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	eY = dv
	eZ = s1
	h3 = s0
	goto bn
ep:
	sZ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	h9 = sZ
	me = dt
	ia = h2
	goto bs
bo:
	s3 = m.G1
	if s3 == 2 {
		goto er
	}
	e0 = eZ
	h5 = eY
	h6 = 1
es:
	tb = m.G1
	tc = m.G1
	if tc == 2 {
		goto et
	}
	l7 = 0
eu:
	if base.B2i32(tb == 0)|base.B2i32(l7 == 0) != 0 {
		goto ev
	}
	l9 = e0
ew:
	tl = m.G1
	if tl == 0 {
		goto ex
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	tv = m.G1
	if tv == 1 {
		u = b
		v = eY
		w = s
		x = e
		y = h
		z = g
		A = f
		B = eZ
		C = ds
		D = h3
		E = du
		F = d
		G = r
		H = i
		I = k
		J = j
		K = l
		L = o
		N = p
		O = n
		P = 8
		goto a
	}
	h8 = ma
	goto bp
er:
	s4 = m.G2
	s5 = m.G2
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)))
	*(*int32)(unsafe.Add(a, uint32(s4))) = s6 - 12
	s7 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(s7)))
	s8 = *(*int32)(unsafe.Add(a, uint32(h4)))
	s9 = *(*int32)(unsafe.Add(a, uint32(h4)+4))
	ta = *(*int32)(unsafe.Add(a, uint32(h4)+8))
	e0 = s8
	h5 = s9
	h6 = ta
	goto es
ey:
	tm = m.G2
	tn = *(*int32)(unsafe.Add(a, uint32(tm)))
	*(*int32)(unsafe.Add(a, uint32(tn))) = l8
	to = m.G2
	tp = m.G2
	tq = *(*int32)(unsafe.Add(a, uint32(tp)))
	*(*int32)(unsafe.Add(a, uint32(to))) = tq + 4
	tr = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(tr)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = e0
	*(*int32)(unsafe.Add(a, uint32(h7)+4)) = h5
	*(*int32)(unsafe.Add(a, uint32(h7)+8)) = h6
	ts = m.G2
	tt = m.G2
	tu = *(*int32)(unsafe.Add(a, uint32(tt)))
	*(*int32)(unsafe.Add(a, uint32(ts))) = tu + 12
	ma = 0
	goto R
et:
	td = m.G2
	te = m.G2
	tf = *(*int32)(unsafe.Add(a, uint32(te)))
	*(*int32)(unsafe.Add(a, uint32(td))) = tf - 4
	tg = m.G2
	th = *(*int32)(unsafe.Add(a, uint32(tg)))
	ti = *(*int32)(unsafe.Add(a, uint32(th)))
	l7 = ti
	goto eu
ev:
	l8 = 0
	m.StepsLeft = c - 1
	tj = Fn4582(m, e0, h5, h6, l8)
	a = m.M
	c = m.StepsLeft
	tk = m.G1
	if tk == 1 {
		goto ey
	}
	l9 = tj
	goto ew
ex:
	ma = l9
	goto R
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = h8
	mb = *(*int32)(unsafe.Add(a, uint32(b)+104))
	mc = mb
	md = mb - 4
	goto br
bt:
	e1 = h9 + ia
	ty = 30812
	*(*uint16)(unsafe.Add(a, uint32(e1))) = uint16(ty)
	mf = ds & 15
	if uint32(mf) < 10 {
		goto ez
	}
	ib = 55
eA:
	tz = mf + ib
	*(*uint8)(unsafe.Add(a, uint32(e1)+3)) = uint8(tz)
	mg = int32(uint32(ds)>>4) & 15
	if uint32(mg) < 10 {
		goto eB
	}
	ic = 55
eC:
	mh = mg + ic
	*(*uint8)(unsafe.Add(a, uint32(e1)+2)) = uint8(mh)
	av = e1
	aw = mh
	ar = ic
	as = ib
	am = du
	goto b
ez:
	ib = 48
	goto eA
eB:
	ic = 48
	goto eC
bu:
	e3 = e2
	goto bv
bw:
	if e3 != 0 {
		ik = e3
		goto D
	}
	switch s - 36 {
	case 0, 5, 6, 7, 10, 26, 27, 57, 58, 88, 89:
		e4 = 1
		goto eD
	default:
	}
	e4 = 0
eD:
	if e4 != 0 {
		ik = e4
		goto D
	}
	e5 = e4
	goto bx
by:
	mi = 0
	tD = m.G1
	if tD == 2 {
		goto eE
	}
	bD = b
	ie = s
	mj = mi
eF:
	tL = m.G1
	if tL == 2 {
		goto eG
	}
	mk = mi
eH:
	tS = m.G1
	if tS == 0 {
		goto eI
	}
	ig = ie
	ih = mj
eJ:
	tV = m.G1
	if tV == 0 {
		goto eK
	}
	e6 = ig
	ii = ih
eL:
	tX = m.G1
	mo = 0
	if base.B2i32(tX == mo)|base.B2i32(mk == mo) != 0 {
		goto eM
	}
	mq = e6
eN:
	t0 = m.G1
	if t0 == 0 {
		goto eO
	}
u:
	ua = m.G1
	if ua == 1 {
		u = b
		v = e5
		w = s
		x = e
		y = h
		z = g
		A = f
		B = cH
		C = bj
		D = cI
		E = cJ
		F = d
		G = r
		H = i
		I = k
		J = j
		K = l
		L = o
		N = p
		O = n
		P = 9
		goto a
	}
	goto bz
eE:
	tE = m.G2
	tF = m.G2
	tG = *(*int32)(unsafe.Add(a, uint32(tF)))
	*(*int32)(unsafe.Add(a, uint32(tE))) = tG - 12
	tH = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(tH)))
	tI = *(*int32)(unsafe.Add(a, uint32(id)))
	tJ = *(*int32)(unsafe.Add(a, uint32(id)+4))
	tK = *(*int32)(unsafe.Add(a, uint32(id)+8))
	bD = tI
	ie = tJ
	mj = tK
	goto eF
eP:
	t1 = m.G2
	t2 = *(*int32)(unsafe.Add(a, uint32(t1)))
	*(*int32)(unsafe.Add(a, uint32(t2))) = 0
	t3 = m.G2
	t4 = m.G2
	t5 = *(*int32)(unsafe.Add(a, uint32(t4)))
	*(*int32)(unsafe.Add(a, uint32(t3))) = t5 + 4
	t6 = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(t6)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = bD
	*(*int32)(unsafe.Add(a, uint32(ij)+4)) = e6
	*(*int32)(unsafe.Add(a, uint32(ij)+8)) = ii
	t7 = m.G2
	t8 = m.G2
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)))
	*(*int32)(unsafe.Add(a, uint32(t7))) = t9 + 12
	goto u
eG:
	tM = m.G2
	tN = m.G2
	tO = *(*int32)(unsafe.Add(a, uint32(tN)))
	*(*int32)(unsafe.Add(a, uint32(tM))) = tO - 4
	tP = m.G2
	tQ = *(*int32)(unsafe.Add(a, uint32(tP)))
	tR = *(*int32)(unsafe.Add(a, uint32(tQ)))
	mk = tR
	goto eH
eI:
	ml = *(*int32)(unsafe.Add(a, uint32(bD)+104))
	*(*int32)(unsafe.Add(a, uint32(bD)+104)) = ml + 1
	tT = *(*int32)(unsafe.Add(a, uint32(bD)+124))
	*(*uint8)(unsafe.Add(a, uint32(tT+ml))) = uint8(ie)
	mm = *(*int32)(unsafe.Add(a, uint32(bD)+108))
	tU = *(*int32)(unsafe.Add(a, uint32(bD)+104))
	ig = mm
	ih = base.B2i32(tU < mm)
	goto eJ
eK:
	if ih != 0 {
		goto u
	}
	mn = ig << 1
	*(*int32)(unsafe.Add(a, uint32(bD)+108)) = mn
	tW = *(*int32)(unsafe.Add(a, uint32(bD)+124))
	e6 = mn
	ii = tW
	goto eL
eM:
	mp = 1
	m.StepsLeft = c - 1
	tY = Fn4583(m, ii, e6, mp)
	a = m.M
	c = m.StepsLeft
	tZ = m.G1
	if tZ == mp {
		goto eP
	}
	mq = tY
	goto eN
eO:
	*(*int32)(unsafe.Add(a, uint32(bD)+124)) = mq
	goto u
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bj
	ud = int32(*(*uint16)(unsafe.Add(a, uint32(b)+240)))
	ue = ud & 65471
	*(*uint16)(unsafe.Add(a, uint32(b)+240)) = uint16(ue)
	uf = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(bj) <= uint32(uf) {
		e7 = cH
		dw = bj
		goto v
	}
	ug = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if ug != 10 {
		e7 = cH
		dw = bj
		goto v
	}
	il = bj - 1
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(il))))
	ms = base.B2i32(mr != 13)
	if mr != 13 {
		e7 = ms
		dw = bj
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = il
	e7 = ms
	dw = il
v:
	uh = *(*int32)(unsafe.Add(a, uint32(b)+44))
	im = base.B2i32(uint32(uh) <= uint32(dw))
	mt = e7
	cK = dw
	goto bB
bC:
	mu = *(*int32)(unsafe.Add(a, uint32(b)+32))
	mv = base.B2i32(uint32(mu) < 2)
	if uint32(mu) < 2 {
		mx = mv
		a8 = cK
		goto bI
	}
	in = cK
	e8 = mv
	goto bD
bE:
	m.StepsLeft = c - 1
	uk = Fn899(m, b)
	a = m.M
	c = m.StepsLeft
	ul = m.G1
	if ul == 1 {
		u = b
		v = in
		w = s
		x = e
		y = h
		z = g
		A = f
		B = e8
		C = cK
		D = cI
		E = cJ
		F = d
		G = r
		H = i
		I = k
		J = j
		K = l
		L = o
		N = p
		O = n
		P = 10
		goto a
	}
	e9 = uk
	goto bF
bG:
	mw = e9
	goto bH
bJ:
	my = a8 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = my
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	cd = mz
	br = my
	bE = base.B2i32(uint32(mz-48) < 8)
	goto bK
bL:
	if bE == 0 {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a8
	io = 8
	mE = d + 60
	mF = d + 56
	*(*int32)(unsafe.Add(a, uint32(mF))) = 0
	ip = 3
	fb = 0
	c2 = a8
S:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ur = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	iq = int32(*(*int8)(unsafe.Add(a, uint32(ur)+uint32(_consts[1]))))
	if iq == -1 {
		goto eR
	}
	if io <= iq {
		goto eS
	}
	mG = io * fb
	ir = mG + iq
	if base.B2i32(int64(uint64(base.I64_extend_i32_u(io)*base.I64_extend_i32_u(fb))>>32) == 0)&base.B2i32(uint32(mG) <= uint32(ir)) == 0 {
		goto eT
	}
eU:
	is = c2 + 1
	if ip < 0 {
		fb = ir
		c2 = is
		goto S
	}
	mH = ip - 1
	if mH != 0 {
		ip = mH
		fb = ir
		c2 = is
		goto S
	}
	it = is
T:
	*(*int32)(unsafe.Add(a, uint32(mE))) = it - a8
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+60))
	us = base.B2i32(c3 == 0)
	if c3 == 0 {
		iR = us
		dE = mE
		cl = cK
		cN = c3
		cO = bE
		goto E
	}
	ut = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c3 + ut
	mI = c3 + 1
	uu = *(*int32)(unsafe.Add(a, uint32(b)+104))
	iu = mI + uu
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = iu
	mJ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	iv = mJ
	dx = iu
	cL = mI
	iw = c3
	fc = base.B2i32(mJ <= iu)
	goto bM
eQ:
	fa = cd - 10
	switch fa {
	case 0:
		W = b
		bt = a8
		aA = s
		aB = e
		aC = h
		ax = g
		ay = f
		bu = cd
		bl = fa
		bm = br
		aD = bE
		aE = q
		ap = d
		aP = r
		aF = i
		aG = k
		aH = j
		aI = l
		aJ = o
		aK = p
		aL = n
		goto f
	case 1, 2:
		fg = a8
		c5 = cd
		fh = fa
		fi = br
		fj = bE
		goto p
	case 3:
	default:
		mW = a8
		dB = cd
		iD = fa
		iE = br
		iF = bE
		goto bV
	}
	mA = *(*int32)(unsafe.Add(a, uint32(b)+44))
	uq = base.B2i32(uint32(mA) <= uint32(br))
	if uint32(mA) <= uint32(br) {
		fg = a8
		c5 = cd
		fh = uq
		fi = br
		fj = bE
		goto p
	}
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	mC = base.B2i32(mB != 10)
	if mB != 10 {
		fg = a8
		c5 = cd
		fh = mC
		fi = br
		fj = bE
		goto p
	}
	mD = a8 + 2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = mD
	W = b
	bt = mD
	aA = s
	aB = e
	aC = h
	ax = g
	ay = f
	bu = cd
	bl = mC
	bm = br
	aD = bE
	aE = q
	ap = d
	aP = r
	aF = i
	aG = k
	aH = j
	aI = l
	aJ = o
	aK = p
	aL = n
	goto f
eR:
	it = c2
	goto T
eS:
	it = c2
	goto T
eT:
	*(*int32)(unsafe.Add(a, uint32(mF))) = 1
	goto eU
bN:
	if fc == 0 {
		goto eV
	}
	mK = iv
eW:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dy = mK << 1
	ux = base.B2i32(dy <= dx)
	if dy <= dx {
		mK = dy
		goto eW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dy
	uy = *(*int32)(unsafe.Add(a, uint32(b)+124))
	fd = dy
	fe = uy
	ix = ux
	goto bO
eV:
	uw = *(*int32)(unsafe.Add(a, uint32(b)+124))
	dz = dx
	dA = iw
	c4 = uw
	ck = cL
	goto bT
bP:
	uA = m.G1
	if uA == 2 {
		goto eX
	}
	ff = fe
	iz = fd
	iA = 1
eY:
	uI = m.G1
	uJ = m.G1
	if uJ == 2 {
		goto eZ
	}
	mL = 0
e0:
	if base.B2i32(uI == 0)|base.B2i32(mL == 0) != 0 {
		goto e1
	}
	mN = ff
e2:
	uS = m.G1
	if uS == 0 {
		goto e3
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	u2 = m.G1
	if u2 == 1 {
		u = b
		v = fd
		w = s
		x = e
		y = h
		z = g
		A = f
		B = fe
		C = cL
		D = ix
		E = fc
		F = d
		G = r
		H = i
		I = k
		J = j
		K = l
		L = o
		N = p
		O = n
		P = 11
		goto a
	}
	iC = mO
	goto bQ
eX:
	uB = m.G2
	uC = m.G2
	uD = *(*int32)(unsafe.Add(a, uint32(uC)))
	*(*int32)(unsafe.Add(a, uint32(uB))) = uD - 12
	uE = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(uE)))
	uF = *(*int32)(unsafe.Add(a, uint32(iy)))
	uG = *(*int32)(unsafe.Add(a, uint32(iy)+4))
	uH = *(*int32)(unsafe.Add(a, uint32(iy)+8))
	ff = uF
	iz = uG
	iA = uH
	goto eY
e4:
	uT = m.G2
	uU = *(*int32)(unsafe.Add(a, uint32(uT)))
	*(*int32)(unsafe.Add(a, uint32(uU))) = mM
	uV = m.G2
	uW = m.G2
	uX = *(*int32)(unsafe.Add(a, uint32(uW)))
	*(*int32)(unsafe.Add(a, uint32(uV))) = uX + 4
	uY = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(uY)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = ff
	*(*int32)(unsafe.Add(a, uint32(iB)+4)) = iz
	*(*int32)(unsafe.Add(a, uint32(iB)+8)) = iA
	uZ = m.G2
	u0 = m.G2
	u1 = *(*int32)(unsafe.Add(a, uint32(u0)))
	*(*int32)(unsafe.Add(a, uint32(uZ))) = u1 + 12
	mO = 0
	goto U
eZ:
	uK = m.G2
	uL = m.G2
	uM = *(*int32)(unsafe.Add(a, uint32(uL)))
	*(*int32)(unsafe.Add(a, uint32(uK))) = uM - 4
	uN = m.G2
	uO = *(*int32)(unsafe.Add(a, uint32(uN)))
	uP = *(*int32)(unsafe.Add(a, uint32(uO)))
	mL = uP
	goto e0
e1:
	mM = 0
	m.StepsLeft = c - 1
	uQ = Fn4582(m, ff, iz, iA, mM)
	a = m.M
	c = m.StepsLeft
	uR = m.G1
	if uR == 1 {
		goto e4
	}
	mN = uQ
	goto e2
e3:
	mO = mN
	goto U
bR:
	mQ = fe
	mR = ix
	mS = fd
	goto bS
bU:
	if ck == 0 {
		W = b
		bt = ck
		aA = s
		aB = e
		aC = h
		ax = g
		ay = f
		bu = dz
		bl = cL
		bm = dA
		aD = c4
		aE = q
		ap = d
		aP = r
		aF = i
		aG = k
		aH = j
		aI = l
		aJ = o
		aK = p
		aL = n
		goto f
	}
	if ck == 0 {
		W = b
		bt = ck
		aA = s
		aB = e
		aC = h
		ax = g
		ay = f
		bu = dz
		bl = cL
		bm = dA
		aD = c4
		aE = q
		ap = d
		aP = r
		aF = i
		aG = k
		aH = j
		aI = l
		aJ = o
		aK = p
		aL = n
		goto f
	}
	mT = c4 + (dz - cL)
	mU = dA ^ -1
	u6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	mV = mU + u6
	base.MemoryCopy(m, mT, mV, ck)
	W = b
	bt = ck
	aA = s
	aB = e
	aC = h
	ax = g
	ay = f
	bu = mT
	bl = mV
	bm = mU
	aD = c4
	aE = q
	ap = d
	aP = r
	aF = i
	aG = k
	aH = j
	aI = l
	aJ = o
	aK = p
	aL = n
	goto f
bW:
	mX = base.B2i32(dB == 120)
	if dB == 120 {
		ao = b
		nN = mX
		cm = s
		cn = e
		co = h
		cp = g
		cq = f
		fN = dB
		ji = iD
		fO = iE
		fP = iF
		cr = q
		bs = d
		cs = r
		ct = i
		cu = k
		cv = j
		cw = l
		cx = o
		cy = p
		cz = n
		goto cM
	}
	mY = mX
	goto bX
bY:
	mZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = mZ + 1
	u9 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	va = 92
	*(*uint8)(unsafe.Add(a, uint32(u9+mZ))) = uint8(va)
	m0 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	m1 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	vb = *(*int32)(unsafe.Add(a, uint32(b)+124))
	iG = m0
	dC = vb
	fk = m1
	cM = base.B2i32(m0 < m1)
	goto bZ
b0:
	if cM != 0 {
		fn = iG
		c6 = dC
		goto b6
	}
	m2 = fk << 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = m2
	fl = m2
	goto b1
b2:
	ve = m.G1
	if ve == 2 {
		goto e5
	}
	fm = dC
	iI = fl
	iJ = 1
e6:
	vm = m.G1
	vn = m.G1
	if vn == 2 {
		goto e7
	}
	m3 = 0
e8:
	if base.B2i32(vm == 0)|base.B2i32(m3 == 0) != 0 {
		goto e9
	}
	m5 = fm
fa:
	vw = m.G1
	if vw == 0 {
		goto fb
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	vG = m.G1
	if vG == 1 {
		u = b
		v = fl
		w = s
		x = e
		y = h
		z = g
		A = f
		B = c5
		C = dC
		D = fk
		E = cM
		F = d
		G = r
		H = i
		I = k
		J = j
		K = l
		L = o
		N = p
		O = n
		P = 12
		goto a
	}
	iL = m6
	goto b3
e5:
	vf = m.G2
	vg = m.G2
	vh = *(*int32)(unsafe.Add(a, uint32(vg)))
	*(*int32)(unsafe.Add(a, uint32(vf))) = vh - 12
	vi = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(vi)))
	vj = *(*int32)(unsafe.Add(a, uint32(iH)))
	vk = *(*int32)(unsafe.Add(a, uint32(iH)+4))
	vl = *(*int32)(unsafe.Add(a, uint32(iH)+8))
	fm = vj
	iI = vk
	iJ = vl
	goto e6
fc:
	vx = m.G2
	vy = *(*int32)(unsafe.Add(a, uint32(vx)))
	*(*int32)(unsafe.Add(a, uint32(vy))) = m4
	vz = m.G2
	vA = m.G2
	vB = *(*int32)(unsafe.Add(a, uint32(vA)))
	*(*int32)(unsafe.Add(a, uint32(vz))) = vB + 4
	vC = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(vC)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = fm
	*(*int32)(unsafe.Add(a, uint32(iK)+4)) = iI
	*(*int32)(unsafe.Add(a, uint32(iK)+8)) = iJ
	vD = m.G2
	vE = m.G2
	vF = *(*int32)(unsafe.Add(a, uint32(vE)))
	*(*int32)(unsafe.Add(a, uint32(vD))) = vF + 12
	m6 = 0
	goto V
e7:
	vo = m.G2
	vp = m.G2
	vq = *(*int32)(unsafe.Add(a, uint32(vp)))
	*(*int32)(unsafe.Add(a, uint32(vo))) = vq - 4
	vr = m.G2
	vs = *(*int32)(unsafe.Add(a, uint32(vr)))
	vt = *(*int32)(unsafe.Add(a, uint32(vs)))
	m3 = vt
	goto e8
e9:
	m4 = 0
	m.StepsLeft = c - 1
	vu = Fn4582(m, fm, iI, iJ, m4)
	a = m.M
	c = m.StepsLeft
	vv = m.G1
	if vv == 1 {
		goto fc
	}
	m5 = vu
	goto fa
fb:
	m6 = m5
	goto V
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = iL
	vI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	m7 = vI
	goto b5
b7:
	iM = fn + 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = iM
	*(*uint8)(unsafe.Add(a, uint32(fn+c6))) = uint8(c5)
	fo = *(*int32)(unsafe.Add(a, uint32(b)+108))
	m8 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	vK = base.B2i32(m8 < fo)
	if m8 < fo {
		W = b
		bt = fo
		aA = s
		aB = e
		aC = h
		ax = g
		ay = f
		bu = vK
		bl = c6
		bm = iM
		aD = cM
		aE = q
		ap = d
		aP = r
		aF = i
		aG = k
		aH = j
		aI = l
		aJ = o
		aK = p
		aL = n
		goto f
	}
	m9 = fo << 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = m9
	vL = *(*int32)(unsafe.Add(a, uint32(b)+124))
	fp = m9
	dD = vL
	fq = iM
	goto b8
b9:
	vN = m.G1
	if vN == 2 {
		goto fd
	}
	fr = dD
	iO = fp
	iP = 1
fe:
	vV = m.G1
	vW = m.G1
	if vW == 2 {
		goto ff
	}
	na = 0
fg:
	if base.B2i32(vV == 0)|base.B2i32(na == 0) != 0 {
		goto fh
	}
	nc = fr
fi:
	v5 = m.G1
	if v5 == 0 {
		goto fj
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	wf = m.G1
	if wf == 1 {
		u = b
		v = fp
		w = s
		x = e
		y = h
		z = g
		A = f
		B = dD
		C = c6
		D = fq
		E = cM
		F = d
		G = r
		H = i
		I = k
		J = j
		K = l
		L = o
		N = p
		O = n
		P = 13
		goto a
	}
	fs = nd
	goto ca
fd:
	vO = m.G2
	vP = m.G2
	vQ = *(*int32)(unsafe.Add(a, uint32(vP)))
	*(*int32)(unsafe.Add(a, uint32(vO))) = vQ - 12
	vR = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(vR)))
	vS = *(*int32)(unsafe.Add(a, uint32(iN)))
	vT = *(*int32)(unsafe.Add(a, uint32(iN)+4))
	vU = *(*int32)(unsafe.Add(a, uint32(iN)+8))
	fr = vS
	iO = vT
	iP = vU
	goto fe
fk:
	v6 = m.G2
	v7 = *(*int32)(unsafe.Add(a, uint32(v6)))
	*(*int32)(unsafe.Add(a, uint32(v7))) = nb
	v8 = m.G2
	v9 = m.G2
	wa = *(*int32)(unsafe.Add(a, uint32(v9)))
	*(*int32)(unsafe.Add(a, uint32(v8))) = wa + 4
	wb = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(wb)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = fr
	*(*int32)(unsafe.Add(a, uint32(iQ)+4)) = iO
	*(*int32)(unsafe.Add(a, uint32(iQ)+8)) = iP
	wc = m.G2
	wd = m.G2
	we = *(*int32)(unsafe.Add(a, uint32(wd)))
	*(*int32)(unsafe.Add(a, uint32(wc))) = we + 12
	nd = 0
	goto W
ff:
	vX = m.G2
	vY = m.G2
	vZ = *(*int32)(unsafe.Add(a, uint32(vY)))
	*(*int32)(unsafe.Add(a, uint32(vX))) = vZ - 4
	v0 = m.G2
	v1 = *(*int32)(unsafe.Add(a, uint32(v0)))
	v2 = *(*int32)(unsafe.Add(a, uint32(v1)))
	na = v2
	goto fg
fh:
	nb = 0
	m.StepsLeft = c - 1
	v3 = Fn4582(m, fr, iO, iP, nb)
	a = m.M
	c = m.StepsLeft
	v4 = m.G1
	if v4 == 1 {
		goto fk
	}
	nc = v3
	goto fi
fj:
	nd = nc
	goto W
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fs
	W = b
	bt = fs
	aA = s
	aB = e
	aC = h
	ax = g
	ay = f
	bu = dD
	bl = c6
	bm = fq
	aD = cM
	aE = q
	ap = d
	aP = r
	aF = i
	aG = k
	aH = j
	aI = l
	aJ = o
	aK = p
	aL = n
	goto f
cc:
	wi = *(*int32)(unsafe.Add(a, uint32(b)+40))
	wj = *(*int32)(unsafe.Add(a, uint32(b)+156))
	ft = wj
	dF = wi - cl
	goto cd
ce:
	m.StepsLeft = c - 1
	Fn910(m, b, ft, dF)
	a = m.M
	c = m.StepsLeft
	wl = m.G1
	if wl == 1 {
		u = b
		v = ft
		w = dF
		x = e
		y = h
		z = g
		A = f
		B = dE
		C = cl
		D = cN
		E = cO
		F = d
		G = r
		H = i
		I = k
		J = j
		K = l
		L = o
		N = p
		O = n
		P = 14
		goto a
	}
	goto cf
cg:
	wn = *(*int32)(unsafe.Add(a, uint32(b)+156))
	fu = wn
	goto ch
ci:
	ne = 0
	wp = m.G1
	if wp == 2 {
		goto fl
	}
	fw = 16782849
	iS = 31
	iT = fu
	nf = ne
fm:
	wy = m.G1
	if wy == 2 {
		goto fn
	}
	ng = ne
fo:
	wF = m.G1
	if wF == 0 {
		goto fp
	}
	iU = nf
fq:
	wH = m.G1
	nh = 0
	if base.B2i32(wH == nh)|base.B2i32(ng == nh) != 0 {
		goto fr
	}
	ni = fw
fs:
	wK = m.G1
	if wK == 0 {
		goto ft
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	wU = m.G1
	if wU == 1 {
		u = b
		v = fu
		w = dF
		x = e
		y = h
		z = g
		A = f
		B = dE
		C = cl
		D = cN
		E = cO
		F = d
		G = r
		H = i
		I = k
		J = j
		K = l
		L = o
		N = p
		O = n
		P = 15
		goto a
	}
	iV = nj
	goto cj
fl:
	wq = m.G2
	wr = m.G2
	ws = *(*int32)(unsafe.Add(a, uint32(wr)))
	*(*int32)(unsafe.Add(a, uint32(wq))) = ws - 16
	wt = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(wt)))
	wu = *(*int32)(unsafe.Add(a, uint32(fv)))
	wv = *(*int32)(unsafe.Add(a, uint32(fv)+4))
	ww = *(*int32)(unsafe.Add(a, uint32(fv)+8))
	wx = *(*int32)(unsafe.Add(a, uint32(fv)+12))
	fw = wu
	iS = wv
	iT = ww
	nf = wx
	goto fm
fu:
	wL = m.G2
	wM = *(*int32)(unsafe.Add(a, uint32(wL)))
	*(*int32)(unsafe.Add(a, uint32(wM))) = 0
	wN = m.G2
	wO = m.G2
	wP = *(*int32)(unsafe.Add(a, uint32(wO)))
	*(*int32)(unsafe.Add(a, uint32(wN))) = wP + 4
	wQ = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(wQ)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fw
	*(*int32)(unsafe.Add(a, uint32(fx)+4)) = iS
	*(*int32)(unsafe.Add(a, uint32(fx)+8)) = iT
	*(*int32)(unsafe.Add(a, uint32(fx)+12)) = iU
	wR = m.G2
	wS = m.G2
	wT = *(*int32)(unsafe.Add(a, uint32(wS)))
	*(*int32)(unsafe.Add(a, uint32(wR))) = wT + 16
	nj = 0
	goto X
fn:
	wz = m.G2
	wA = m.G2
	wB = *(*int32)(unsafe.Add(a, uint32(wA)))
	*(*int32)(unsafe.Add(a, uint32(wz))) = wB - 4
	wC = m.G2
	wD = *(*int32)(unsafe.Add(a, uint32(wC)))
	wE = *(*int32)(unsafe.Add(a, uint32(wD)))
	ng = wE
	goto fo
fp:
	wG = *(*int32)(unsafe.Add(a, _consts[2]))
	iU = wG
	goto fq
fr:
	m.StepsLeft = c - 1
	wI = Fn7496(m, iU, fw, iS, iT)
	a = m.M
	c = m.StepsLeft
	wJ = m.G1
	if wJ == 1 {
		goto fu
	}
	ni = wI
	goto fs
ft:
	nj = ni
	goto X
ck:
	wW = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = iV
	wX = *(*int32)(unsafe.Add(a, _consts[3]))
	fy = wX
	dG = d + 48
	dH = wW
	goto cl
cm:
	nk = 1
	m.StepsLeft = c - 1
	wZ = Fn8594(m, dH, fy, nk, dG)
	a = m.M
	c = m.StepsLeft
	w0 = m.G1
	if w0 == nk {
		u = b
		v = fy
		w = dG
		x = e
		y = h
		z = g
		A = f
		B = dH
		C = cl
		D = cN
		E = cO
		F = d
		G = r
		H = i
		I = k
		J = j
		K = l
		L = o
		N = p
		O = n
		P = 16
		goto a
	}
	nl = wZ
	goto cn
co:
	w2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w2
	w3 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+240)))
	nm = w3 | 4096
	*(*uint16)(unsafe.Add(a, uint32(b)+240)) = uint16(nm)
	f6 = b
	f7 = nm
	f8 = dG
	f9 = e
	ga = h
	gb = g
	gc = f
	gd = dH
	ge = cl
	gf = cN
	gg = cO
	gh = q
	dS = d
	gi = r
	gj = i
	gk = k
	gl = j
	gm = l
	gn = o
	gp = p
	gq = n
	goto q
cq:
	c7 = nn
	goto cr
cs:
	if c7 != 0 {
		Q = iW
		ny = c7
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bF
	w6 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+240)))
	w7 = w6 & 65471
	*(*uint16)(unsafe.Add(a, uint32(b)+240)) = uint16(w7)
	w8 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(bF) <= uint32(w8) {
		fz = c7
		goto w
	}
	w9 = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	if w9 != 10 {
		fz = c7
		goto w
	}
	no = bF - 1
	np = int32(*(*uint8)(unsafe.Add(a, uint32(no))))
	nq = base.B2i32(np != 13)
	if np != 13 {
		fz = nq
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = no
	fz = nq
w:
	fA = base.B2i32(j == 0)
	iX = fz
	goto ct
cu:
	if fA != 0 {
		i3 = fA
		fF = iX
		goto F
	}
	nr = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = nr + 1
	xb = *(*int32)(unsafe.Add(a, uint32(b)+124))
	xc = 92
	*(*uint8)(unsafe.Add(a, uint32(xb+nr))) = uint8(xc)
	fB = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ns = *(*int32)(unsafe.Add(a, uint32(b)+104))
	xd = base.B2i32(ns < fB)
	if ns < fB {
		i3 = fB
		fF = xd
		goto F
	}
	nt = fB << 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = nt
	xe = *(*int32)(unsafe.Add(a, uint32(b)+124))
	fC = nt
	fD = xe
	goto cv
cw:
	xg = m.G1
	if xg == 2 {
		goto fv
	}
	fE = fD
	iZ = fC
	i0 = 1
fw:
	xo = m.G1
	xp = m.G1
	if xp == 2 {
		goto fx
	}
	nu = 0
fy:
	if base.B2i32(xo == 0)|base.B2i32(nu == 0) != 0 {
		goto fz
	}
	nw = fE
fA:
	xy = m.G1
	if xy == 0 {
		goto fB
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	xI = m.G1
	if xI == 1 {
		u = b
		v = fC
		w = at
		x = e
		y = h
		z = g
		A = f
		B = fD
		C = bF
		D = a9
		E = ba
		F = d
		G = r
		H = i
		I = k
		J = j
		K = l
		L = o
		N = p
		O = n
		P = 17
		goto a
	}
	i2 = nx
	goto cx
fv:
	xh = m.G2
	xi = m.G2
	xj = *(*int32)(unsafe.Add(a, uint32(xi)))
	*(*int32)(unsafe.Add(a, uint32(xh))) = xj - 12
	xk = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(xk)))
	xl = *(*int32)(unsafe.Add(a, uint32(iY)))
	xm = *(*int32)(unsafe.Add(a, uint32(iY)+4))
	xn = *(*int32)(unsafe.Add(a, uint32(iY)+8))
	fE = xl
	iZ = xm
	i0 = xn
	goto fw
fC:
	xz = m.G2
	xA = *(*int32)(unsafe.Add(a, uint32(xz)))
	*(*int32)(unsafe.Add(a, uint32(xA))) = nv
	xB = m.G2
	xC = m.G2
	xD = *(*int32)(unsafe.Add(a, uint32(xC)))
	*(*int32)(unsafe.Add(a, uint32(xB))) = xD + 4
	xE = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(xE)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = fE
	*(*int32)(unsafe.Add(a, uint32(i1)+4)) = iZ
	*(*int32)(unsafe.Add(a, uint32(i1)+8)) = i0
	xF = m.G2
	xG = m.G2
	xH = *(*int32)(unsafe.Add(a, uint32(xG)))
	*(*int32)(unsafe.Add(a, uint32(xF))) = xH + 12
	nx = 0
	goto Y
fx:
	xq = m.G2
	xr = m.G2
	xs = *(*int32)(unsafe.Add(a, uint32(xr)))
	*(*int32)(unsafe.Add(a, uint32(xq))) = xs - 4
	xt = m.G2
	xu = *(*int32)(unsafe.Add(a, uint32(xt)))
	xv = *(*int32)(unsafe.Add(a, uint32(xu)))
	nu = xv
	goto fy
fz:
	nv = 0
	m.StepsLeft = c - 1
	xw = Fn4582(m, fE, iZ, i0, nv)
	a = m.M
	c = m.StepsLeft
	xx = m.G1
	if xx == 1 {
		goto fC
	}
	nw = xw
	goto fA
fB:
	nx = nw
	goto Y
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = i2
	goto cz
cA:
	xL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dI = xL - 1
	goto cB
cC:
	m.StepsLeft = c - 1
	xN = Fn921(m, b, 0, dI)
	a = m.M
	c = m.StepsLeft
	xO = m.G1
	if xO == 1 {
		u = b
		v = dI
		w = at
		x = e
		y = h
		z = g
		A = f
		B = fF
		C = bF
		D = a9
		E = ba
		F = d
		G = r
		H = i
		I = k
		J = j
		K = l
		L = o
		N = p
		O = n
		P = 18
		goto a
	}
	i4 = xN
	goto cD
cF:
	if k != 0 {
		goto fD
	}
	if Q == at {
		goto fE
	}
	fH = base.B2i32(Q == e)
	fI = 0
	xR = base.B2i32(fH&base.B2i32(e != fI) == fI)
	if fH&base.B2i32(e != fI) == fI {
		i5 = xR
		i6 = fH
		goto x
	}
	X = b
	bc = Q
	aa = at
	ab = e
	ac = h
	Y = g
	U = f
	aq = Q
	aQ = fH
	aM = a9
	ad = ba
	ae = q
	S = d
	au = r
	af = i
	ag = k
	ah = j
	ai = l
	aj = o
	ak = p
	al = n
	goto c
x:
	fJ = i5
	fK = i6
	goto cG
fF:
	xS = base.B2i32(e == 0)
	if e == 0 {
		i5 = xS
		i6 = fG
		goto x
	}
	nz = base.B2i32(e == Q)
	if e == Q {
		X = b
		bc = Q
		aa = at
		ab = e
		ac = h
		Y = g
		U = f
		aq = e
		aQ = nz
		aM = a9
		ad = ba
		ae = q
		S = d
		au = r
		af = i
		ag = k
		ah = j
		ai = l
		aj = o
		ak = p
		al = n
		goto c
	}
	i5 = e
	i6 = nz
	goto x
fD:
	fG = base.B2i32(at == Q)
	if at == Q {
		X = b
		bc = Q
		aa = at
		ab = e
		ac = h
		Y = g
		U = f
		aq = at
		aQ = fG
		aM = a9
		ad = ba
		ae = q
		S = d
		au = r
		af = i
		ag = k
		ah = j
		ai = l
		aj = o
		ak = p
		al = n
		goto c
	}
	if uint32(Q-9) < 5 {
		goto fG
	}
	if Q != 32 {
		goto fF
	}
	X = b
	bc = Q
	aa = at
	ab = e
	ac = h
	Y = g
	U = f
	aq = Q
	aQ = fG
	aM = a9
	ad = ba
	ae = q
	S = d
	au = r
	af = i
	ag = k
	ah = j
	ai = l
	aj = o
	ak = p
	al = n
	goto c
fG:
	X = b
	bc = Q
	aa = at
	ab = e
	ac = h
	Y = g
	U = f
	aq = Q
	aQ = fG
	aM = a9
	ad = ba
	ae = q
	S = d
	au = r
	af = i
	ag = k
	ah = j
	ai = l
	aj = o
	ak = p
	al = n
	goto c
fE:
	X = b
	bc = Q
	aa = at
	ab = e
	ac = h
	Y = g
	U = f
	aq = Q
	aQ = bF
	aM = a9
	ad = ba
	ae = q
	S = d
	au = r
	af = i
	ag = k
	ah = j
	ai = l
	aj = o
	ak = p
	al = n
	goto c
cH:
	nA = 0
	xU = m.G1
	if xU == 2 {
		goto fH
	}
	bG = b
	i8 = 92
	nB = nA
fI:
	x2 = m.G1
	if x2 == 2 {
		goto fJ
	}
	nC = nA
fK:
	x9 = m.G1
	if x9 == 0 {
		goto fL
	}
	i9 = i8
	ja = nB
fM:
	yc = m.G1
	if yc == 0 {
		goto fN
	}
	fL = i9
	jb = ja
fO:
	ye = m.G1
	nG = 0
	if base.B2i32(ye == nG)|base.B2i32(nC == nG) != 0 {
		goto fP
	}
	nI = fL
fQ:
	yh = m.G1
	if yh == 0 {
		goto fR
	}
y:
	yr = m.G1
	if yr == 1 {
		u = b
		v = Q
		w = at
		x = e
		y = h
		z = g
		A = f
		B = fJ
		C = fK
		D = a9
		E = ba
		F = d
		G = r
		H = i
		I = k
		J = j
		K = l
		L = o
		N = p
		O = n
		P = 19
		goto a
	}
	goto cI
fH:
	xV = m.G2
	xW = m.G2
	xX = *(*int32)(unsafe.Add(a, uint32(xW)))
	*(*int32)(unsafe.Add(a, uint32(xV))) = xX - 12
	xY = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(xY)))
	xZ = *(*int32)(unsafe.Add(a, uint32(i7)))
	x0 = *(*int32)(unsafe.Add(a, uint32(i7)+4))
	x1 = *(*int32)(unsafe.Add(a, uint32(i7)+8))
	bG = xZ
	i8 = x0
	nB = x1
	goto fI
fS:
	yi = m.G2
	yj = *(*int32)(unsafe.Add(a, uint32(yi)))
	*(*int32)(unsafe.Add(a, uint32(yj))) = 0
	yk = m.G2
	yl = m.G2
	ym = *(*int32)(unsafe.Add(a, uint32(yl)))
	*(*int32)(unsafe.Add(a, uint32(yk))) = ym + 4
	yn = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(yn)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = bG
	*(*int32)(unsafe.Add(a, uint32(jc)+4)) = fL
	*(*int32)(unsafe.Add(a, uint32(jc)+8)) = jb
	yo = m.G2
	yp = m.G2
	yq = *(*int32)(unsafe.Add(a, uint32(yp)))
	*(*int32)(unsafe.Add(a, uint32(yo))) = yq + 12
	goto y
fJ:
	x3 = m.G2
	x4 = m.G2
	x5 = *(*int32)(unsafe.Add(a, uint32(x4)))
	*(*int32)(unsafe.Add(a, uint32(x3))) = x5 - 4
	x6 = m.G2
	x7 = *(*int32)(unsafe.Add(a, uint32(x6)))
	x8 = *(*int32)(unsafe.Add(a, uint32(x7)))
	nC = x8
	goto fK
fL:
	nD = *(*int32)(unsafe.Add(a, uint32(bG)+104))
	*(*int32)(unsafe.Add(a, uint32(bG)+104)) = nD + 1
	ya = *(*int32)(unsafe.Add(a, uint32(bG)+124))
	*(*uint8)(unsafe.Add(a, uint32(ya+nD))) = uint8(i8)
	nE = *(*int32)(unsafe.Add(a, uint32(bG)+108))
	yb = *(*int32)(unsafe.Add(a, uint32(bG)+104))
	i9 = nE
	ja = base.B2i32(yb < nE)
	goto fM
fN:
	if ja != 0 {
		goto y
	}
	nF = i9 << 1
	*(*int32)(unsafe.Add(a, uint32(bG)+108)) = nF
	yd = *(*int32)(unsafe.Add(a, uint32(bG)+124))
	fL = nF
	jb = yd
	goto fO
fP:
	nH = 1
	m.StepsLeft = c - 1
	yf = Fn4583(m, jb, fL, nH)
	a = m.M
	c = m.StepsLeft
	yg = m.G1
	if yg == nH {
		goto fS
	}
	nI = yf
	goto fQ
fR:
	*(*int32)(unsafe.Add(a, uint32(bG)+124)) = nI
	goto y
cJ:
	if Q == -1 {
		goto l
	}
	yt = int32(*(*uint16)(unsafe.Add(a, uint32(b)+240)))
	yu = yt & 65471
	*(*uint16)(unsafe.Add(a, uint32(b)+240)) = uint16(yu)
	nJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	jd = nJ - 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jd
	yv = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(jd) <= uint32(yv) {
		goto l
	}
	yw = int32(*(*uint8)(unsafe.Add(a, uint32(jd))))
	if yw != 10 {
		goto l
	}
	nK = nJ - 2
	yx = int32(*(*uint8)(unsafe.Add(a, uint32(nK))))
	if yx != 13 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = nK
l:
	av = Q
	s = at
	aw = fJ
	ar = fK
	as = a9
	am = ba
	goto b
cL:
	nM = je - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = nM
	X = b
	bc = nM
	aa = fM
	ab = e
	ac = h
	Y = g
	U = f
	aq = fM
	aQ = jf
	aM = jg
	ad = jh
	ae = q
	S = d
	au = r
	af = i
	ag = k
	ah = j
	ai = l
	aj = o
	ak = p
	al = n
	goto c
cN:
	fQ = nN
	goto cO
cP:
	jj = 0
	yB = m.G1
	if yB == 2 {
		goto fT
	}
	bk = ao
	fS = fQ
	nO = jj
	nP = jj
fU:
	yK = m.G1
	if yK == 2 {
		goto fV
	}
	dJ = jj
fW:
	yR = m.G1
	if yR == 0 {
		goto fX
	}
	fU = fS
	dK = nO
	dL = nP
fY:
	yV = m.G1
	if yV == 0 {
		goto fZ
	}
	fV = fU
f0:
	yX = m.G1
	nS = 0
	if base.B2i32(yX == nS)|base.B2i32(dJ == nS) != 0 {
		goto f1
	}
f2:
	yZ = m.G1
	if yZ == 0 {
		goto f3
	}
	fW = fV
f4:
	y1 = m.G1
	if base.B2i32(y1 == 0)|base.B2i32(dJ == 1) != 0 {
		goto f5
	}
	jk = fW
f6:
	y4 = m.G1
	if y4 == 0 {
		goto f7
	}
	fX = jk
	dM = dL
f8:
	y7 = m.G1
	if base.B2i32(y7 == 0)|base.B2i32(dJ == 2) != 0 {
		goto f9
	}
	nV = fX
ga:
	za = m.G1
	if za == 0 {
		goto gb
	}
	jl = nV
gc:
	zc = m.G1
	if base.B2i32(zc == 0)|base.B2i32(dJ == 3) != 0 {
		goto gd
	}
ge:
	ze = m.G1
	if ze == 0 {
		goto gf
	}
	nX = jl
	nY = dM
gg:
	zf = m.G1
	if zf == 0 {
		goto gh
	}
gi:
	nZ = nY
gj:
	zh = m.G1
	if zh == 0 {
		goto gk
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	zr = m.G1
	if zr == 1 {
		u = ao
		v = fQ
		w = cm
		x = cn
		y = co
		z = cp
		A = cq
		B = fN
		C = ji
		D = fO
		E = fP
		F = bs
		G = cs
		H = ct
		I = cu
		J = cv
		K = cw
		L = cx
		N = cy
		O = cz
		P = 20
		goto a
	}
	n1 = n0
	goto cQ
fT:
	yC = m.G2
	yD = m.G2
	yE = *(*int32)(unsafe.Add(a, uint32(yD)))
	*(*int32)(unsafe.Add(a, uint32(yC))) = yE - 16
	yF = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(yF)))
	yG = *(*int32)(unsafe.Add(a, uint32(fR)))
	yH = *(*int32)(unsafe.Add(a, uint32(fR)+8))
	yI = *(*int32)(unsafe.Add(a, uint32(fR)+12))
	yJ = *(*int32)(unsafe.Add(a, uint32(fR)+4))
	bk = yG
	fS = yJ
	nO = yH
	nP = yI
	goto fU
m:
	zi = m.G2
	zj = *(*int32)(unsafe.Add(a, uint32(zi)))
	*(*int32)(unsafe.Add(a, uint32(zj))) = f0
	zk = m.G2
	zl = m.G2
	zm = *(*int32)(unsafe.Add(a, uint32(zl)))
	*(*int32)(unsafe.Add(a, uint32(zk))) = zm + 4
	zn = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(zn)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = bk
	*(*int32)(unsafe.Add(a, uint32(f1)+4)) = fY
	*(*int32)(unsafe.Add(a, uint32(f1)+8)) = dK
	*(*int32)(unsafe.Add(a, uint32(f1)+12)) = fZ
	zo = m.G2
	zp = m.G2
	zq = *(*int32)(unsafe.Add(a, uint32(zp)))
	*(*int32)(unsafe.Add(a, uint32(zo))) = zq + 16
	n0 = 0
	goto Z
fV:
	yL = m.G2
	yM = m.G2
	yN = *(*int32)(unsafe.Add(a, uint32(yM)))
	*(*int32)(unsafe.Add(a, uint32(yL))) = yN - 4
	yO = m.G2
	yP = *(*int32)(unsafe.Add(a, uint32(yO)))
	yQ = *(*int32)(unsafe.Add(a, uint32(yP)))
	dJ = yQ
	goto fW
fX:
	yS = m.G0
	nQ = 16
	fT = yS - nQ
	m.G0 = fT
	yT = *(*int32)(unsafe.Add(a, uint32(bk)+40))
	m.StepsLeft = c - 1
	nR = Fn8376(m, yT, 2, nQ, fS, fT+12)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(fT)+12)) = nR
	yU = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = yU
	dK = fT
	dL = nR
	goto fY
fZ:
	if fU != 0 {
		nX = fU
		nY = dL
		goto gg
	}
	yW = *(*int32)(unsafe.Add(a, uint32(bk)+156))
	fV = yW
	goto f0
f1:
	m.StepsLeft = c - 1
	Fn910(m, bk, fV, 2)
	a = m.M
	c = m.StepsLeft
	yY = m.G1
	if yY == 1 {
		fY = fV
		fZ = dL
		f0 = 0
		goto m
	}
	goto f2
f3:
	y0 = *(*int32)(unsafe.Add(a, uint32(bk)+156))
	fW = y0
	goto f4
f5:
	m.StepsLeft = c - 1
	y2 = Fn7515(m, 16875090, 18, fW)
	a = m.M
	c = m.StepsLeft
	nT = 1
	y3 = m.G1
	if y3 == nT {
		fY = fW
		fZ = dL
		f0 = nT
		goto m
	}
	jk = y2
	goto f6
f7:
	y5 = *(*int32)(unsafe.Add(a, uint32(bk)+256))
	*(*int32)(unsafe.Add(a, uint32(dK))) = jk
	y6 = *(*int32)(unsafe.Add(a, _consts[3]))
	fX = y6
	dM = y5
	goto f8
f9:
	nU = 1
	m.StepsLeft = c - 1
	y8 = Fn8594(m, dM, fX, nU, dK)
	a = m.M
	c = m.StepsLeft
	y9 = m.G1
	if y9 == nU {
		fY = fX
		fZ = dM
		f0 = 2
		goto m
	}
	nV = y8
	goto ga
gb:
	zb = int32(*(*uint16)(unsafe.Add(a, uint32(bk)+240)))
	nW = zb | 4096
	*(*uint16)(unsafe.Add(a, uint32(bk)+240)) = uint16(nW)
	jl = nW
	goto gc
gd:
	m.StepsLeft = c - 1
	Fn761(m, bk, 321)
	a = m.M
	c = m.StepsLeft
	zd = m.G1
	if zd == 1 {
		fY = jl
		fZ = dM
		f0 = 3
		goto m
	}
	goto ge
gf:
	nZ = 0
	goto gj
gh:
	zg = *(*int32)(unsafe.Add(a, uint32(bk)+40))
	*(*int32)(unsafe.Add(a, uint32(bk)+40)) = zg + nX
	goto gi
gk:
	m.G0 = dK + 16
	n0 = nZ
	goto Z
cR:
	dN = *(*int32)(unsafe.Add(a, uint32(bs)+60))
	zt = base.B2i32(dN == 0)
	if dN == 0 {
		f6 = ao
		f7 = zt
		f8 = cm
		f9 = cn
		ga = co
		gb = cp
		gc = cq
		gd = fN
		ge = dN
		gf = fO
		gg = fP
		gh = cr
		dS = bs
		gi = cs
		gj = ct
		gk = cu
		gl = cv
		gm = cw
		gn = cx
		gp = cy
		gq = cz
		goto q
	}
	n2 = dN + 2
	zu = *(*int32)(unsafe.Add(a, uint32(ao)+104))
	jm = n2 + zu
	*(*int32)(unsafe.Add(a, uint32(ao)+104)) = jm
	n3 = *(*int32)(unsafe.Add(a, uint32(ao)+108))
	jn = n3
	dO = jm
	jo = dN
	cP = n2
	f2 = base.B2i32(n3 <= jm)
	goto cS
cT:
	if f2 == 0 {
		goto gl
	}
	n4 = jn
gm:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dP = n4 << 1
	zx = base.B2i32(dP <= dO)
	if dP <= dO {
		n4 = dP
		goto gm
	}
	*(*int32)(unsafe.Add(a, uint32(ao)+108)) = dP
	zy = *(*int32)(unsafe.Add(a, uint32(ao)+124))
	f3 = dP
	f4 = zy
	jp = zx
	goto cU
gl:
	zw = *(*int32)(unsafe.Add(a, uint32(ao)+124))
	dQ = dO
	dR = jo
	c8 = zw
	cA = cP
	goto cZ
cV:
	zA = m.G1
	if zA == 2 {
		goto gn
	}
	f5 = f4
	jr = f3
	js = 1
gp:
	zI = m.G1
	zJ = m.G1
	if zJ == 2 {
		goto gq
	}
	n5 = 0
gr:
	if base.B2i32(zI == 0)|base.B2i32(n5 == 0) != 0 {
		goto gs
	}
	n7 = f5
gt:
	zS = m.G1
	if zS == 0 {
		goto gu
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	z2 = m.G1
	if z2 == 1 {
		u = ao
		v = f3
		w = cm
		x = cn
		y = co
		z = cp
		A = cq
		B = f4
		C = jp
		D = cP
		E = f2
		F = bs
		G = cs
		H = ct
		I = cu
		J = cv
		K = cw
		L = cx
		N = cy
		O = cz
		P = 21
		goto a
	}
	ju = n8
	goto cW
gn:
	zB = m.G2
	zC = m.G2
	zD = *(*int32)(unsafe.Add(a, uint32(zC)))
	*(*int32)(unsafe.Add(a, uint32(zB))) = zD - 12
	zE = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(zE)))
	zF = *(*int32)(unsafe.Add(a, uint32(jq)))
	zG = *(*int32)(unsafe.Add(a, uint32(jq)+4))
	zH = *(*int32)(unsafe.Add(a, uint32(jq)+8))
	f5 = zF
	jr = zG
	js = zH
	goto gp
gv:
	zT = m.G2
	zU = *(*int32)(unsafe.Add(a, uint32(zT)))
	*(*int32)(unsafe.Add(a, uint32(zU))) = n6
	zV = m.G2
	zW = m.G2
	zX = *(*int32)(unsafe.Add(a, uint32(zW)))
	*(*int32)(unsafe.Add(a, uint32(zV))) = zX + 4
	zY = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(zY)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = f5
	*(*int32)(unsafe.Add(a, uint32(jt)+4)) = jr
	*(*int32)(unsafe.Add(a, uint32(jt)+8)) = js
	zZ = m.G2
	z0 = m.G2
	z1 = *(*int32)(unsafe.Add(a, uint32(z0)))
	*(*int32)(unsafe.Add(a, uint32(zZ))) = z1 + 12
	n8 = 0
	goto aa
gq:
	zK = m.G2
	zL = m.G2
	zM = *(*int32)(unsafe.Add(a, uint32(zL)))
	*(*int32)(unsafe.Add(a, uint32(zK))) = zM - 4
	zN = m.G2
	zO = *(*int32)(unsafe.Add(a, uint32(zN)))
	zP = *(*int32)(unsafe.Add(a, uint32(zO)))
	n5 = zP
	goto gr
gs:
	n6 = 0
	m.StepsLeft = c - 1
	zQ = Fn4582(m, f5, jr, js, n6)
	a = m.M
	c = m.StepsLeft
	zR = m.G1
	if zR == 1 {
		goto gv
	}
	n7 = zQ
	goto gt
gu:
	n8 = n7
	goto aa
cX:
	oa = f4
	ob = jp
	oc = f3
	goto cY
c0:
	if cA == 0 {
		W = ao
		bt = cA
		aA = cm
		aB = cn
		aC = co
		ax = cp
		ay = cq
		bu = dQ
		bl = dR
		bm = cP
		aD = c8
		aE = cr
		ap = bs
		aP = cs
		aF = ct
		aG = cu
		aH = cv
		aI = cw
		aJ = cx
		aK = cy
		aL = cz
		goto f
	}
	if cA == 0 {
		W = ao
		bt = cA
		aA = cm
		aB = cn
		aC = co
		ax = cp
		ay = cq
		bu = dQ
		bl = dR
		bm = cP
		aD = c8
		aE = cr
		ap = bs
		aP = cs
		aF = ct
		aG = cu
		aH = cv
		aI = cw
		aJ = cx
		aK = cy
		aL = cz
		goto f
	}
	od = c8 + (dQ - cP)
	oe = *(*int32)(unsafe.Add(a, uint32(ao)+40))
	of = oe - dR - 2
	base.MemoryCopy(m, od, of, cA)
	W = ao
	bt = cA
	aA = cm
	aB = cn
	aC = co
	ax = cp
	ay = cq
	bu = od
	bl = of
	bm = oe
	aD = c8
	aE = cr
	ap = bs
	aP = cs
	aF = ct
	aG = cu
	aH = cv
	aI = cw
	aJ = cx
	aK = cy
	aL = cz
	goto f
c1:
	kd = -1
	ke = dS
	goto H
c2:
	cQ = *(*int32)(unsafe.Add(a, uint32(ay)))
	z8 = base.B2i32(cQ == 0)
	if cQ == 0 {
		b = W
		av = cQ
		s = aA
		e = aB
		h = aC
		g = ax
		f = ay
		aw = z8
		ar = bl
		as = bm
		am = aD
		q = aE
		d = ap
		r = aP
		i = aF
		k = aG
		j = aH
		l = aI
		o = aJ
		p = aK
		n = aL
		goto b
	}
	gr = *(*int32)(unsafe.Add(a, uint32(ax)))
	og = base.B2i32(cQ != gr)
	oh = aP | og
	oi = (aP | base.B2i32(gr == cQ)) & 1
	if oi != 0 {
		b = W
		av = cQ
		s = aA
		e = aB
		h = aC
		g = ax
		f = ay
		aw = gr
		ar = oi
		as = og
		am = aD
		q = aE
		d = ap
		r = oh
		i = aF
		k = aG
		j = aH
		l = aI
		o = aJ
		p = aK
		n = aL
		goto b
	}
	z9 = *(*int32)(unsafe.Add(a, uint32(W)+40))
	Aa = *(*int32)(unsafe.Add(a, uint32(W)+48))
	oj = Aa + 2
	*(*int32)(unsafe.Add(a, uint32(W)+40)) = oj
	Ab = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	ok = *(*int32)(unsafe.Add(a, uint32(gr)+4))
	*(*int32)(unsafe.Add(a, uint32(ap)+36)) = ok
	*(*int32)(unsafe.Add(a, uint32(ap)+32)) = Ab
	dT = ap + 32
	gs = ok
	dU = z9
	gt = oj
	jv = oh
	goto c3
c4:
	jw = 0
	Ad = m.G1
	if Ad == 2 {
		goto gw
	}
	dW = W
	gu = 16888105
	dX = dT
	ol = jw
	jx = jw
gx:
	An = m.G1
	if An == 2 {
		goto gy
	}
	gv = jw
gz:
	Au = m.G1
	if Au == 0 {
		goto gA
	}
	dY = ol
gB:
	Aw = m.G1
	om = 0
	if base.B2i32(Aw == om)|base.B2i32(gv == om) != 0 {
		goto gC
	}
	gw = gu
gD:
	Az = m.G1
	if Az == 0 {
		goto gE
	}
	dZ = dX
	gx = jx
gF:
	AC = m.G1
	if dZ != 0 {
		goto gG
	}
	on = 1
gH:
	if on != 0 {
		goto gI
	}
	jA = dZ
gJ:
	AH = m.G1
	if AH == 0 {
		goto gK
	}
gL:
	AI = m.G1
	if base.B2i32(AI == 0)|base.B2i32(gv == 2) != 0 {
		goto gM
	}
gN:
	AL = m.G1
	if AL == 0 {
		goto gO
	}
ab:
	AX = m.G1
	if AX == 1 {
		u = W
		v = dT
		w = aA
		x = aB
		y = aC
		z = ax
		A = ay
		B = gs
		C = dU
		D = gt
		E = aD
		F = ap
		G = jv
		H = aF
		I = aG
		J = aH
		K = aI
		L = aJ
		N = aK
		O = aL
		P = 22
		goto a
	}
	goto c5
gw:
	Ae = m.G2
	Af = m.G2
	Ag = *(*int32)(unsafe.Add(a, uint32(Af)))
	*(*int32)(unsafe.Add(a, uint32(Ae))) = Ag - 20
	Ah = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(Ah)))
	Ai = *(*int32)(unsafe.Add(a, uint32(dV)))
	Aj = *(*int32)(unsafe.Add(a, uint32(dV)+8))
	Ak = *(*int32)(unsafe.Add(a, uint32(dV)+12))
	Al = *(*int32)(unsafe.Add(a, uint32(dV)+16))
	Am = *(*int32)(unsafe.Add(a, uint32(dV)+4))
	dW = Ai
	gu = Am
	dX = Aj
	ol = Ak
	jx = Al
	goto gx
z:
	AO = m.G2
	AP = *(*int32)(unsafe.Add(a, uint32(AO)))
	*(*int32)(unsafe.Add(a, uint32(AP))) = jE
	AQ = m.G2
	AR = m.G2
	AS = *(*int32)(unsafe.Add(a, uint32(AR)))
	*(*int32)(unsafe.Add(a, uint32(AQ))) = AS + 4
	AT = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(AT)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = dW
	*(*int32)(unsafe.Add(a, uint32(d0)+4)) = jB
	*(*int32)(unsafe.Add(a, uint32(d0)+8)) = jC
	*(*int32)(unsafe.Add(a, uint32(d0)+12)) = dY
	*(*int32)(unsafe.Add(a, uint32(d0)+16)) = jD
	AU = m.G2
	AV = m.G2
	AW = *(*int32)(unsafe.Add(a, uint32(AV)))
	*(*int32)(unsafe.Add(a, uint32(AU))) = AW + 20
	goto ab
gy:
	Ao = m.G2
	Ap = m.G2
	Aq = *(*int32)(unsafe.Add(a, uint32(Ap)))
	*(*int32)(unsafe.Add(a, uint32(Ao))) = Aq - 4
	Ar = m.G2
	As = *(*int32)(unsafe.Add(a, uint32(Ar)))
	At = *(*int32)(unsafe.Add(a, uint32(As)))
	gv = At
	goto gz
gA:
	Av = m.G0
	jy = Av - 16
	m.G0 = jy
	*(*int32)(unsafe.Add(a, uint32(jy)+12)) = dX
	dY = jy
	goto gB
gC:
	m.StepsLeft = c - 1
	Ax = Fn7417(m, gu, dX)
	a = m.M
	c = m.StepsLeft
	Ay = m.G1
	if Ay == 1 {
		jB = gu
		jC = dX
		jD = jx
		jE = 0
		goto z
	}
	gw = Ax
	goto gD
gE:
	AA = *(*int32)(unsafe.Add(a, uint32(dW)+256))
	AB = *(*int32)(unsafe.Add(a, _consts[4]))
	dZ = AB
	gx = AA
	goto gF
gG:
	on = AC
	goto gH
gI:
	AD = m.G1
	if base.B2i32(AD == 0)|base.B2i32(gv == 1) != 0 {
		goto gP
	}
	jz = dZ
gQ:
	AG = m.G1
	if AG == 0 {
		goto gR
	}
gS:
	jA = jz
	goto gJ
gP:
	m.StepsLeft = c - 1
	AE = Fn7908(m, 16823867, 13)
	a = m.M
	c = m.StepsLeft
	oo = 1
	AF = m.G1
	if AF == oo {
		jB = gw
		jC = dZ
		jD = gx
		jE = oo
		goto z
	}
	jz = AE
	goto gQ
gR:
	*(*int32)(unsafe.Add(a, _consts[4])) = jz
	goto gS
gK:
	*(*int32)(unsafe.Add(a, uint32(dY))) = gw
	goto gL
gM:
	op = 1
	m.StepsLeft = c - 1
	AJ = Fn8594(m, gx, jA, op, dY)
	a = m.M
	c = m.StepsLeft
	AK = m.G1
	if AK == op {
		jB = gw
		jC = jA
		jD = gx
		jE = 2
		goto z
	}
	goto gN
gO:
	AM = int32(*(*uint16)(unsafe.Add(a, uint32(dW)+240)))
	AN = AM | 4096
	*(*uint16)(unsafe.Add(a, uint32(dW)+240)) = uint16(AN)
	m.G0 = dY + 16
	goto ab
c6:
	*(*int32)(unsafe.Add(a, uint32(W)+40)) = dU
	b = W
	av = dT
	s = aA
	e = aB
	h = aC
	g = ax
	f = ay
	aw = gs
	ar = dU
	as = gt
	am = aD
	q = aE
	d = ap
	r = 1
	i = aF
	k = aG
	j = aH
	l = aI
	o = aJ
	p = aK
	n = aL
	goto b
c7:
	oq = int32(*(*int8)(unsafe.Add(a, uint32(bw-1))))
	or = base.B2i32(oq < 0)
	if oq < 0 {
		by = bH
		cS = bv
		bY = bI
		bZ = bJ
		b0 = bK
		bz = bL
		bn = bM
		d1 = or
		d2 = bw
		c9 = bN
		b1 = bO
		b2 = bP
		bb = bQ
		cB = bR
		b3 = bS
		b4 = bx
		b5 = bT
		b6 = bU
		b7 = bV
		b8 = bW
		b9 = bX
		goto k
	}
	if bx != 0 {
		ca = bH
		ce = bv
		gF = bI
		gG = bJ
		gH = bK
		ea = bL
		eb = bM
		oz = or
		oA = bw
		gI = bN
		gJ = bO
		gK = bP
		ec = bQ
		gL = bR
		gM = bS
		gN = bx
		gO = bT
		gP = bU
		gQ = bV
		gR = bW
		gS = bX
		goto dd
	}
	X = bH
	bc = bv
	aa = bI
	ab = bJ
	ac = bK
	Y = bL
	U = bM
	aq = bv
	aQ = bw
	aM = bN
	ad = bO
	ae = bP
	S = bQ
	au = bR
	af = bS
	ag = bx
	ah = bT
	ai = bU
	aj = bV
	ak = bW
	al = bX
	goto c
c8:
	cT = *(*int32)(unsafe.Add(a, uint32(bz)))
	cC = *(*int32)(unsafe.Add(a, uint32(bn)))
	if cC == 0 {
		goto gT
	}
	jF = base.B2i32(cT == cC)
	if cT == cC {
		ej = by
		ek = cS
		g6 = bY
		g7 = bZ
		g8 = b0
		el = bz
		em = bn
		kc = cT
		g9 = cC
		ha = jF
		hb = b1
		hc = b2
		da = bb
		hd = cB
		he = b3
		hf = b4
		hg = b5
		hh = b6
		hi = b7
		hj = b8
		hk = b9
		goto G
	}
	jG = 1
	os = cB & jG
	if os != 0 {
		b = by
		av = os
		s = bY
		e = bZ
		h = b0
		g = bz
		f = bn
		aw = cT
		ar = cC
		as = jF
		am = b1
		q = b2
		d = bb
		r = jG
		i = b3
		k = b4
		j = b5
		l = b6
		o = b7
		p = b8
		n = b9
		goto b
	}
	A1 = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	ot = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	*(*int32)(unsafe.Add(a, uint32(bb)+20)) = ot
	*(*int32)(unsafe.Add(a, uint32(bb)+16)) = A1
	d3 = bb + 16
	gy = ot
	gz = cC
	gA = jF
	jH = jG
	goto c9
gT:
	*(*int32)(unsafe.Add(a, uint32(bn))) = cT
	ej = by
	ek = cS
	g6 = bY
	g7 = bZ
	g8 = b0
	el = bz
	em = bn
	kc = cT
	g9 = cC
	ha = c9
	hb = b1
	hc = b2
	da = bb
	hd = cB
	he = b3
	hf = b4
	hg = b5
	hh = b6
	hi = b7
	hj = b8
	hk = b9
	goto G
da:
	jI = 0
	A3 = m.G1
	if A3 == 2 {
		goto gU
	}
	d5 = by
	gB = 16888105
	d6 = d3
	ou = jI
	jJ = jI
gV:
	Bd = m.G1
	if Bd == 2 {
		goto gW
	}
	gC = jI
gX:
	Bk = m.G1
	if Bk == 0 {
		goto gY
	}
	d7 = ou
gZ:
	Bm = m.G1
	ov = 0
	if base.B2i32(Bm == ov)|base.B2i32(gC == ov) != 0 {
		goto g0
	}
	gD = gB
g1:
	Bp = m.G1
	if Bp == 0 {
		goto g2
	}
	d8 = d6
	gE = jJ
g3:
	Bs = m.G1
	if d8 != 0 {
		goto g4
	}
	ow = 1
g5:
	if ow != 0 {
		goto g6
	}
	jM = d8
g7:
	Bx = m.G1
	if Bx == 0 {
		goto g8
	}
g9:
	By = m.G1
	if base.B2i32(By == 0)|base.B2i32(gC == 2) != 0 {
		goto ha
	}
hb:
	BB = m.G1
	if BB == 0 {
		goto hc
	}
ac:
	BN = m.G1
	if BN == 1 {
		u = by
		v = d3
		w = bY
		x = bZ
		y = b0
		z = bz
		A = bn
		B = gy
		C = gz
		D = gA
		E = b1
		F = bb
		G = jH
		H = b3
		I = b4
		J = b5
		K = b6
		L = b7
		N = b8
		O = b9
		P = 23
		goto a
	}
	goto db
gU:
	A4 = m.G2
	A5 = m.G2
	A6 = *(*int32)(unsafe.Add(a, uint32(A5)))
	*(*int32)(unsafe.Add(a, uint32(A4))) = A6 - 20
	A7 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(A7)))
	A8 = *(*int32)(unsafe.Add(a, uint32(d4)))
	A9 = *(*int32)(unsafe.Add(a, uint32(d4)+8))
	Ba = *(*int32)(unsafe.Add(a, uint32(d4)+12))
	Bb = *(*int32)(unsafe.Add(a, uint32(d4)+16))
	Bc = *(*int32)(unsafe.Add(a, uint32(d4)+4))
	d5 = A8
	gB = Bc
	d6 = A9
	ou = Ba
	jJ = Bb
	goto gV
A:
	BE = m.G2
	BF = *(*int32)(unsafe.Add(a, uint32(BE)))
	*(*int32)(unsafe.Add(a, uint32(BF))) = jQ
	BG = m.G2
	BH = m.G2
	BI = *(*int32)(unsafe.Add(a, uint32(BH)))
	*(*int32)(unsafe.Add(a, uint32(BG))) = BI + 4
	BJ = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(BJ)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = d5
	*(*int32)(unsafe.Add(a, uint32(d9)+4)) = jN
	*(*int32)(unsafe.Add(a, uint32(d9)+8)) = jO
	*(*int32)(unsafe.Add(a, uint32(d9)+12)) = d7
	*(*int32)(unsafe.Add(a, uint32(d9)+16)) = jP
	BK = m.G2
	BL = m.G2
	BM = *(*int32)(unsafe.Add(a, uint32(BL)))
	*(*int32)(unsafe.Add(a, uint32(BK))) = BM + 20
	goto ac
gW:
	Be = m.G2
	Bf = m.G2
	Bg = *(*int32)(unsafe.Add(a, uint32(Bf)))
	*(*int32)(unsafe.Add(a, uint32(Be))) = Bg - 4
	Bh = m.G2
	Bi = *(*int32)(unsafe.Add(a, uint32(Bh)))
	Bj = *(*int32)(unsafe.Add(a, uint32(Bi)))
	gC = Bj
	goto gX
gY:
	Bl = m.G0
	jK = Bl - 16
	m.G0 = jK
	*(*int32)(unsafe.Add(a, uint32(jK)+12)) = d6
	d7 = jK
	goto gZ
g0:
	m.StepsLeft = c - 1
	Bn = Fn7417(m, gB, d6)
	a = m.M
	c = m.StepsLeft
	Bo = m.G1
	if Bo == 1 {
		jN = gB
		jO = d6
		jP = jJ
		jQ = 0
		goto A
	}
	gD = Bn
	goto g1
g2:
	Bq = *(*int32)(unsafe.Add(a, uint32(d5)+256))
	Br = *(*int32)(unsafe.Add(a, _consts[4]))
	d8 = Br
	gE = Bq
	goto g3
g4:
	ow = Bs
	goto g5
g6:
	Bt = m.G1
	if base.B2i32(Bt == 0)|base.B2i32(gC == 1) != 0 {
		goto hd
	}
	jL = d8
he:
	Bw = m.G1
	if Bw == 0 {
		goto hf
	}
hg:
	jM = jL
	goto g7
hd:
	m.StepsLeft = c - 1
	Bu = Fn7908(m, 16823867, 13)
	a = m.M
	c = m.StepsLeft
	ox = 1
	Bv = m.G1
	if Bv == ox {
		jN = gD
		jO = d8
		jP = gE
		jQ = ox
		goto A
	}
	jL = Bu
	goto he
hf:
	*(*int32)(unsafe.Add(a, _consts[4])) = jL
	goto hg
g8:
	*(*int32)(unsafe.Add(a, uint32(d7))) = gD
	goto g9
ha:
	oy = 1
	m.StepsLeft = c - 1
	Bz = Fn8594(m, gE, jM, oy, d7)
	a = m.M
	c = m.StepsLeft
	BA = m.G1
	if BA == oy {
		jN = gD
		jO = jM
		jP = gE
		jQ = 2
		goto A
	}
	goto hb
hc:
	BC = int32(*(*uint16)(unsafe.Add(a, uint32(d5)+240)))
	BD = BC | 4096
	*(*uint16)(unsafe.Add(a, uint32(d5)+240)) = uint16(BD)
	m.G0 = d7 + 16
	goto ac
dc:
	b = by
	av = d3
	s = bY
	e = bZ
	h = b0
	g = bz
	f = bn
	aw = gy
	ar = gz
	as = gA
	am = b1
	q = b2
	d = bb
	r = 1
	i = b3
	k = b4
	j = b5
	l = b6
	o = b7
	p = b8
	n = b9
	goto b
de:
	oB = ce - 9
	jR = base.B2i32(uint32(oB) <= 23)
	if jR == 0 {
		goto hh
	}
	oC = int32(1) << (uint(oB) % 32) & 8388639
	if oC == 0 {
		goto hi
	}
	if ce == -1 {
		goto n
	}
	BQ = int32(*(*uint16)(unsafe.Add(a, uint32(ca)+240)))
	BR = BQ & 65471
	*(*uint16)(unsafe.Add(a, uint32(ca)+240)) = uint16(BR)
	oD = *(*int32)(unsafe.Add(a, uint32(ca)+40))
	jS = oD - 1
	*(*int32)(unsafe.Add(a, uint32(ca)+40)) = jS
	BS = *(*int32)(unsafe.Add(a, uint32(ca)+36))
	if uint32(jS) <= uint32(BS) {
		goto n
	}
	BT = int32(*(*uint8)(unsafe.Add(a, uint32(jS))))
	if BT != 10 {
		goto n
	}
	oE = oD - 2
	BU = int32(*(*uint8)(unsafe.Add(a, uint32(oE))))
	if BU != 13 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(ca)+40)) = oE
n:
	be = ce
	bf = ea
	bg = eb
	bh = oC
	bi = ec
	goto d
hh:
	X = ca
	bc = ce
	aa = gF
	ab = gG
	ac = gH
	Y = ea
	U = eb
	aq = ce
	aQ = jR
	aM = gI
	ad = gJ
	ae = gK
	S = ec
	au = gL
	af = gM
	ag = gN
	ah = gO
	ai = gP
	aj = gQ
	ak = gR
	al = gS
	goto c
hi:
	X = ca
	bc = ce
	aa = gF
	ab = gG
	ac = gH
	Y = ea
	U = eb
	aq = ce
	aQ = jR
	aM = gI
	ad = gJ
	ae = gK
	S = ec
	au = gL
	af = gM
	ag = gN
	ah = gO
	ai = gP
	aj = gQ
	ak = gR
	al = gS
	goto c
df:
	BW = base.B2i32(aq&128 == 0)
	if aq&128 == 0 {
		T = X
		bo = BW
		aR = aa
		aS = ab
		aT = ac
		aU = Y
		aV = U
		az = aq
		bp = aQ
		aW = aM
		aX = ad
		aY = ae
		aZ = S
		a0 = au
		a1 = af
		a2 = ag
		a3 = ah
		a4 = ai
		bd = aj
		a5 = ak
		a6 = al
		goto e
	}
	cU = *(*int32)(unsafe.Add(a, uint32(Y)))
	cD = *(*int32)(unsafe.Add(a, uint32(U)))
	if cD == 0 {
		goto hj
	}
	jT = base.B2i32(cU == cD)
	if cU == cD {
		T = X
		bo = cU
		aR = aa
		aS = ab
		aT = ac
		aU = Y
		aV = U
		az = aq
		bp = cD
		aW = jT
		aX = ad
		aY = ae
		aZ = S
		a0 = au
		a1 = af
		a2 = ag
		a3 = ah
		a4 = ai
		bd = aj
		a5 = ak
		a6 = al
		goto e
	}
	jU = 1
	oF = au & jU
	if oF != 0 {
		b = X
		av = cU
		s = aa
		e = ab
		h = ac
		g = Y
		f = U
		aw = oF
		ar = cD
		as = jT
		am = ad
		q = ae
		d = S
		r = jU
		i = af
		k = ag
		j = ah
		l = ai
		o = aj
		p = ak
		n = al
		goto b
	}
	oG = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	oH = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = oH
	*(*int32)(unsafe.Add(a, uint32(S))) = oG
	gT = oH
	gU = oG
	gV = cD
	gW = jT
	jV = jU
	goto dg
hj:
	*(*int32)(unsafe.Add(a, uint32(U))) = cU
	T = X
	bo = cU
	aR = aa
	aS = ab
	aT = ac
	aU = Y
	aV = U
	az = aq
	bp = cD
	aW = aM
	aX = ad
	aY = ae
	aZ = S
	a0 = au
	a1 = af
	a2 = ag
	a3 = ah
	a4 = ai
	bd = aj
	a5 = ak
	a6 = al
	goto e
dh:
	jW = 0
	BY = m.G1
	if BY == 2 {
		goto hk
	}
	ee = X
	gX = 16888105
	ef = S
	oI = jW
	jX = jW
hl:
	B8 = m.G1
	if B8 == 2 {
		goto hm
	}
	gY = jW
hn:
	Cf = m.G1
	if Cf == 0 {
		goto ho
	}
	eg = oI
hp:
	Ch = m.G1
	oJ = 0
	if base.B2i32(Ch == oJ)|base.B2i32(gY == oJ) != 0 {
		goto hq
	}
	gZ = gX
hr:
	Ck = m.G1
	if Ck == 0 {
		goto hs
	}
	eh = ef
	g0 = jX
ht:
	Cn = m.G1
	if eh != 0 {
		goto hu
	}
	oK = 1
hv:
	if oK != 0 {
		goto hw
	}
	j0 = eh
hx:
	Cs = m.G1
	if Cs == 0 {
		goto hy
	}
hz:
	Ct = m.G1
	if base.B2i32(Ct == 0)|base.B2i32(gY == 2) != 0 {
		goto hA
	}
hB:
	Cw = m.G1
	if Cw == 0 {
		goto hC
	}
ad:
	CI = m.G1
	if CI == 1 {
		u = X
		v = gT
		w = aa
		x = ab
		y = ac
		z = Y
		A = U
		B = gU
		C = gV
		D = gW
		E = ad
		F = S
		G = jV
		H = af
		I = ag
		J = ah
		K = ai
		L = aj
		N = ak
		O = al
		P = 24
		goto a
	}
	goto di
hk:
	BZ = m.G2
	B0 = m.G2
	B1 = *(*int32)(unsafe.Add(a, uint32(B0)))
	*(*int32)(unsafe.Add(a, uint32(BZ))) = B1 - 20
	B2 = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(B2)))
	B3 = *(*int32)(unsafe.Add(a, uint32(ed)))
	B4 = *(*int32)(unsafe.Add(a, uint32(ed)+8))
	B5 = *(*int32)(unsafe.Add(a, uint32(ed)+12))
	B6 = *(*int32)(unsafe.Add(a, uint32(ed)+16))
	B7 = *(*int32)(unsafe.Add(a, uint32(ed)+4))
	ee = B3
	gX = B7
	ef = B4
	oI = B5
	jX = B6
	goto hl
B:
	Cz = m.G2
	CA = *(*int32)(unsafe.Add(a, uint32(Cz)))
	*(*int32)(unsafe.Add(a, uint32(CA))) = j4
	CB = m.G2
	CC = m.G2
	CD = *(*int32)(unsafe.Add(a, uint32(CC)))
	*(*int32)(unsafe.Add(a, uint32(CB))) = CD + 4
	CE = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(CE)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ee
	*(*int32)(unsafe.Add(a, uint32(ei)+4)) = j1
	*(*int32)(unsafe.Add(a, uint32(ei)+8)) = j2
	*(*int32)(unsafe.Add(a, uint32(ei)+12)) = eg
	*(*int32)(unsafe.Add(a, uint32(ei)+16)) = j3
	CF = m.G2
	CG = m.G2
	CH = *(*int32)(unsafe.Add(a, uint32(CG)))
	*(*int32)(unsafe.Add(a, uint32(CF))) = CH + 20
	goto ad
hm:
	B9 = m.G2
	Ca = m.G2
	Cb = *(*int32)(unsafe.Add(a, uint32(Ca)))
	*(*int32)(unsafe.Add(a, uint32(B9))) = Cb - 4
	Cc = m.G2
	Cd = *(*int32)(unsafe.Add(a, uint32(Cc)))
	Ce = *(*int32)(unsafe.Add(a, uint32(Cd)))
	gY = Ce
	goto hn
ho:
	Cg = m.G0
	jY = Cg - 16
	m.G0 = jY
	*(*int32)(unsafe.Add(a, uint32(jY)+12)) = ef
	eg = jY
	goto hp
hq:
	m.StepsLeft = c - 1
	Ci = Fn7417(m, gX, ef)
	a = m.M
	c = m.StepsLeft
	Cj = m.G1
	if Cj == 1 {
		j1 = gX
		j2 = ef
		j3 = jX
		j4 = 0
		goto B
	}
	gZ = Ci
	goto hr
hs:
	Cl = *(*int32)(unsafe.Add(a, uint32(ee)+256))
	Cm = *(*int32)(unsafe.Add(a, _consts[4]))
	eh = Cm
	g0 = Cl
	goto ht
hu:
	oK = Cn
	goto hv
hw:
	Co = m.G1
	if base.B2i32(Co == 0)|base.B2i32(gY == 1) != 0 {
		goto hD
	}
	jZ = eh
hE:
	Cr = m.G1
	if Cr == 0 {
		goto hF
	}
hG:
	j0 = jZ
	goto hx
hD:
	m.StepsLeft = c - 1
	Cp = Fn7908(m, 16823867, 13)
	a = m.M
	c = m.StepsLeft
	oL = 1
	Cq = m.G1
	if Cq == oL {
		j1 = gZ
		j2 = eh
		j3 = g0
		j4 = oL
		goto B
	}
	jZ = Cp
	goto hE
hF:
	*(*int32)(unsafe.Add(a, _consts[4])) = jZ
	goto hG
hy:
	*(*int32)(unsafe.Add(a, uint32(eg))) = gZ
	goto hz
hA:
	oM = 1
	m.StepsLeft = c - 1
	Cu = Fn8594(m, g0, j0, oM, eg)
	a = m.M
	c = m.StepsLeft
	Cv = m.G1
	if Cv == oM {
		j1 = gZ
		j2 = j0
		j3 = g0
		j4 = 2
		goto B
	}
	goto hB
hC:
	Cx = int32(*(*uint16)(unsafe.Add(a, uint32(ee)+240)))
	Cy = Cx | 4096
	*(*uint16)(unsafe.Add(a, uint32(ee)+240)) = uint16(Cy)
	m.G0 = eg + 16
	goto ad
dj:
	b = X
	av = gT
	s = aa
	e = ab
	h = ac
	g = Y
	f = U
	aw = gU
	ar = gV
	as = gW
	am = ad
	q = ae
	d = S
	r = 1
	i = af
	k = ag
	j = ah
	l = ai
	o = aj
	p = ak
	n = al
	goto b
dk:
	oN = *(*int32)(unsafe.Add(a, uint32(T)+104))
	*(*int32)(unsafe.Add(a, uint32(T)+104)) = oN + 1
	CL = *(*int32)(unsafe.Add(a, uint32(T)+124))
	*(*uint8)(unsafe.Add(a, uint32(CL+oN))) = uint8(az)
	oO = *(*int32)(unsafe.Add(a, uint32(T)+108))
	CM = *(*int32)(unsafe.Add(a, uint32(T)+104))
	g1 = oO
	g2 = base.B2i32(CM < oO)
	goto dl
dm:
	if g2 != 0 {
		ka = g1
		kb = g2
		goto ds
	}
	oP = g1 << 1
	*(*int32)(unsafe.Add(a, uint32(T)+108)) = oP
	CO = *(*int32)(unsafe.Add(a, uint32(T)+124))
	g3 = oP
	g4 = CO
	goto dn
do:
	CQ = m.G1
	if CQ == 2 {
		goto hH
	}
	g5 = g4
	j6 = g3
	j7 = 1
hI:
	CY = m.G1
	CZ = m.G1
	if CZ == 2 {
		goto hJ
	}
	oQ = 0
hK:
	if base.B2i32(CY == 0)|base.B2i32(oQ == 0) != 0 {
		goto hL
	}
	oS = g5
hM:
	C8 = m.G1
	if C8 == 0 {
		goto hN
	}
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	Di = m.G1
	if Di == 1 {
		u = T
		v = g3
		w = aR
		x = aS
		y = aT
		z = aU
		A = aV
		B = az
		C = g4
		D = aW
		E = aX
		F = aZ
		G = a0
		H = a1
		I = a2
		J = a3
		K = a4
		L = bd
		N = a5
		O = a6
		P = 25
		goto a
	}
	j9 = oT
	goto dp
hH:
	CR = m.G2
	CS = m.G2
	CT = *(*int32)(unsafe.Add(a, uint32(CS)))
	*(*int32)(unsafe.Add(a, uint32(CR))) = CT - 12
	CU = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(CU)))
	CV = *(*int32)(unsafe.Add(a, uint32(j5)))
	CW = *(*int32)(unsafe.Add(a, uint32(j5)+4))
	CX = *(*int32)(unsafe.Add(a, uint32(j5)+8))
	g5 = CV
	j6 = CW
	j7 = CX
	goto hI
hO:
	C9 = m.G2
	Da = *(*int32)(unsafe.Add(a, uint32(C9)))
	*(*int32)(unsafe.Add(a, uint32(Da))) = oR
	Db = m.G2
	Dc = m.G2
	Dd = *(*int32)(unsafe.Add(a, uint32(Dc)))
	*(*int32)(unsafe.Add(a, uint32(Db))) = Dd + 4
	De = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(De)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = g5
	*(*int32)(unsafe.Add(a, uint32(j8)+4)) = j6
	*(*int32)(unsafe.Add(a, uint32(j8)+8)) = j7
	Df = m.G2
	Dg = m.G2
	Dh = *(*int32)(unsafe.Add(a, uint32(Dg)))
	*(*int32)(unsafe.Add(a, uint32(Df))) = Dh + 12
	oT = 0
	goto ae
hJ:
	C0 = m.G2
	C1 = m.G2
	C2 = *(*int32)(unsafe.Add(a, uint32(C1)))
	*(*int32)(unsafe.Add(a, uint32(C0))) = C2 - 4
	C3 = m.G2
	C4 = *(*int32)(unsafe.Add(a, uint32(C3)))
	C5 = *(*int32)(unsafe.Add(a, uint32(C4)))
	oQ = C5
	goto hK
hL:
	oR = 0
	m.StepsLeft = c - 1
	C6 = Fn4582(m, g5, j6, j7, oR)
	a = m.M
	c = m.StepsLeft
	C7 = m.G1
	if C7 == 1 {
		goto hO
	}
	oS = C6
	goto hM
hN:
	oT = oS
	goto ae
dq:
	*(*int32)(unsafe.Add(a, uint32(T)+124)) = j9
	goto dr
dt:
	b = T
	av = ka
	s = aR
	e = aS
	h = aT
	g = aU
	f = aV
	aw = az
	ar = kb
	as = aW
	am = aX
	q = aY
	d = aZ
	r = a0
	i = a1
	k = a2
	j = a3
	l = a4
	o = base.B2i32(az == 10)
	p = a5
	n = a6
	goto b
du:
	en = kc
	goto dv
dw:
	m.StepsLeft = c - 1
	Dn = Fn920(m, ej, ek)
	a = m.M
	c = m.StepsLeft
	Do = m.G1
	if Do == 1 {
		u = ej
		v = ek
		w = g6
		x = g7
		y = g8
		z = el
		A = em
		B = en
		C = g9
		D = ha
		E = hb
		F = da
		G = hd
		H = he
		I = hf
		J = hg
		K = hh
		L = hi
		N = hj
		O = hk
		P = 26
		goto a
	}
	hl = Dn
	goto dx
dy:
	oU = base.B2i32(hl != -1)
	if hl != -1 {
		b = ej
		av = oU
		s = g6
		e = g7
		h = g8
		g = el
		f = em
		aw = en
		ar = g9
		as = ha
		am = hb
		q = hc
		d = da
		r = hd
		i = he
		k = hf
		j = hg
		l = hh
		o = hi
		p = hj
		n = hk
		goto b
	}
	oV = oU
	goto dz
dA:
	oW = *(*int32)(unsafe.Add(a, uint32(bg)))
	if oW != 0 {
		goto hP
	}
hQ:
	oX = be
	goto dB
hP:
	*(*int32)(unsafe.Add(a, uint32(bf))) = oW
	goto hQ
dC:
	m.G0 = ke - -64
	m.StepsLeft = c
	return kd
}
func Fn973(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var o, kQ, kR, kS, kT, kU, k, kV, kW, kX, kY, kZ, k0, k1, k2, k3 int32
	var k4, k5, k6, k7, k8, k9, la, b, b3, fs, ft, fu, fv, bs, bt, aB int32
	var aC, am, aD, ad, ae, af, ag, lb, lc, ld, le, lf, lg, lh, q, li int32
	var lj, fw, fx, fy, lk, b4, c, do, b5, ll, fz, lm, fA, ln, lo, fB int32
	var b6, dp, aE, b7, bu, lp, fC, an, lq, fD, ao, lr, ls, b8, fE, lt int32
	var fF, dq, aW, lu, fG, b9, fH, ca, dr, cb, cc, cd, lv, fI, lw, fJ int32
	var fK, lx, ly, ds, lz, lA, fL, aX, lB, fM, ah, ce, p, lC, lD, cf int32
	var lE, lF, fN, cg, lG, dt, fO, du, fP, ch, bv, fQ, ci, dv, bw, cj int32
	var bx, lH, fR, lI, dw, lJ, lK, dx, lL, lM, fS, aY, lN, dy, aZ, lO int32
	var lP, lQ, lR, ck, lS, lT, cl, lU, dz, fT, dA, fU, cm, by, bz, fV int32
	var dB, dC, dD, lV, dE, fW, lW, lX, lY, cn, lZ, l2, fX, co, l3, dF int32
	var fY, dG, fZ, cp, bA, f0, cq, dH, bB, cr, cs, ct, l4, f1, l5, f2 int32
	var l6, l7, dI, l8, l9, f3, a0, ma, f4, cu, f5, mb, cv, mc, md, me int32
	var f6, cw, mf, dJ, f7, dK, f8, cx, bC, f9, ga, gb, gc, gd, ge, gf int32
	var gg, gh, gi, gj, gk, gl, gm, dL, mg, cy, bD, bE, bF, bG, bH, N int32
	var O, mh, mi, bI, mj, gn, mk, gp, ml, mm, cz, mn, mo, gq, gr, mp int32
	var gs, gt, gu, ap, aq, ar, as, at, au, dM, dN, dO, bJ, mq, bK, dP int32
	var dQ, mr, cA, ms, mt, cB, dR, dS, gv, dT, gw, bL, a1, dU, dV, cC int32
	var cD, cE, mu, gx, mv, mw, cF, mx, gy, my, gz, gA, gB, gC, R, cG int32
	var gD, gE, mz, ai, gF, mA, mB, mC, mD, mE, gG, mF, mG, cH, mH, mI int32
	var gH, dW, dX, gI, dY, gJ, cI, bM, gK, cJ, dZ, bN, cK, mJ, gL, mK int32
	var gM, mL, mM, d0, mN, mO, gN, cL, mP, mQ, gO, gP, gQ, gR, gS, gT int32
	var gU, gV, gW, gX, gY, gZ, g0, mR, g1, g2, g3, g4, g5, g6, g7, g8 int32
	var g9, ha, hb, hc, hd, mS, he, hf, hg, hh, hi, hj, hk, hl, hm, hn int32
	var ho, hp, hq, mT, av, a2, d1, a3, a4, S, a5, a6, a7, a8, a9, ba int32
	var bb, mU, bc, hr, hs, mV, ht, mW, hu, hv, d2, hw, hx, hy, hz, d3 int32
	var hA, hB, hC, hD, hE, hF, hG, mX, mY, hH, bd, be, cM, P, T, U int32
	var V, W, X, Y, Z, aa, ab, mZ, m0, cN, m1, hI, m2, m3, m4, d4 int32
	var m5, hJ, m6, hK, hL, t, d5, m7, bf, hM, cO, m8, hN, m9, hO, na int32
	var nb, nc, d6, nd, ne, hP, hQ, nf, d7, ng, cP, nh, ni, cQ, cR, d8 int32
	var hR, d9, hS, bO, bP, bg, hT, hU, hV, hW, hX, aF, aG, aH, aI, e int32
	var aj, f, r, s, l, i, j, L, nj, hY, hZ, h0, nk, cS, bQ, bR int32
	var bS, nl, nm, nn, ea, no, np, bT, nq, h1, nr, h2, ns, nt, cT, nu int32
	var nv, h3, h4, nw, h5, eb, ec, aJ, aw, aK, nx, ny, nz, ed, nA, cU int32
	var bU, ee, nB, nC, nD, nE, ef, cV, eg, nF, eh, h6, ei, nG, nH, bh int32
	var nI, h7, ej, nJ, nK, nL, h8, h9, nM, ek, nN, ia, cW, el, em, ib int32
	var ic, id, ie, nO, cX, ig, en, ih, eo, nP, nQ, aL, nR, ii, ep, nS int32
	var nT, nU, nV, ij, ik, il, im, in, eq, io, nW, nX, nY, ip, nZ, bV int32
	var n0, er, cY, es, et, iq, ir, is, it, n1, cZ, iu, eu, iv, ev, n2 int32
	var n3, aM, n4, iw, ew, n5, n6, n7, n8, ix, iy, iz, iA, iB, ex, iC int32
	var n9, oa, ob, iD, ey, oc, iE, iF, ez, iG, iH, iI, iJ, bi, ac, ak int32
	var iK, iL, od, iM, ax, bW, oe, c0, eA, iN, iO, of, iP, iQ, iR, iS int32
	var eB, eC, og, bX, eD, Q, oh, iT, oi, oj, ok, c1, ol, om, iU, iV int32
	var on, oo, op, c2, eE, oq, eF, iW, eG, or, os, bj, ot, iX, eH, ou int32
	var ov, ow, iY, iZ, aN, eI, ox, oy, aO, oz, i0, i1, oA, i2, i3, oB int32
	var i4, i5, eJ, oC, oD, i6, oE, oF, eK, eL, oG, oH, oI, i7, i8, oJ int32
	var oK, eM, eN, i9, ja, jb, oL, oM, oN, bk, oO, c3, bY, bZ, c4, oP int32
	var oQ, oR, c5, oS, ay, az, bl, bm, oT, jc, oU, c6, c7, oV, c8, eO int32
	var oW, eP, jd, eQ, oX, oY, bn, oZ, je, eR, o0, o1, o2, jf, jg, jh int32
	var o3, bo, eS, c9, ji, jj, o4, jk, o5, eT, jl, o6, jm, o7, eU, jn int32
	var o8, jo, o9, eV, jp, pa, eW, jq, jr, js, pb, eX, pc, pd, jt, b0 int32
	var eY, da, pe, ju, pf, jv, pg, ph, eZ, pi, jw, pj, jx, pk, jy, jz int32
	var jA, pl, jB, jC, jD, jE, jF, pm, jG, jH, jI, jJ, jK, pn, jL, jM int32
	var jN, jO, jP, po, e0, e1, e2, e3, bp, pp, db, e4, e5, jQ, jR, jS int32
	var jT, pq, dc, jU, e6, jV, e7, pr, ps, aP, pt, jW, e8, pu, pv, pw int32
	var px, jX, jY, jZ, j0, j1, e9, j2, py, pz, pA, j3, pB, dd, fa, fb int32
	var j4, j5, j6, j7, pC, de, j8, fc, j9, fd, pD, pE, aQ, pF, ka, fe int32
	var pG, pH, pI, pJ, kb, kc, kd, ke, kf, ff, kg, pK, pL, pM, kh, pN int32
	var pO, pP, ki, kj, pQ, kk, kl, al, fg, pR, aR, bq, df, fh, dg, br int32
	var pS, fi, km, fj, pT, pU, aS, pV, pW, pX, pY, pZ, p0, p1, p2, aT int32
	var dh, fk, fl, kn, p3, p4, p5, ko, kp, kq, p6, kr, p7, aU, di, ks int32
	var kt, p8, ku, p9, qa, qb, qc, qd, kv, qe, qf, u, kw, qg, qh, qi int32
	var qj, qk, ql, qm, kx, qn, dj, qo, qp, dk, dl, ky, qq, kz, qr, qs int32
	var b1, qt, kA, kB, kC, qu, qv, qw, qx, qy, qz, qA, qB, kD, qC, qD int32
	var qE, qF, kE, fm, kF, kG, qG, dm, fn, kH, qH, dn, fo, kI, qI, v int32
	var aA, aV, qJ, qK, qL, h, g, qM, kJ, kK, kL, kM, fp, fq, qN, w int32
	var x, y, z, A, B, C, D, E, F, G, H, I, J, K, qO, qP int32
	var qQ, qR, qS, qT, n, qU, qV, qW int32
	var qX, qY, fr, kN, kO, kP, qZ, q0, q1, q2, q3, q4, q5, q6, q7, q8 int64
	var q9, ra, rb, rc, b2, rd, re int64
	o = 0
	kQ = m.G1
	if kQ == 2 {
		goto I
	}
	b = l0
	b3 = l1
	fs = o
	ft = o
	fu = o
	fv = o
	bs = o
	bt = o
	aB = o
	aC = o
	am = o
	aD = o
	ad = o
	ae = o
	af = o
	ag = o
J:
	lb = m.G1
	if lb == 2 {
		goto K
	}
	q = o
L:
	li = m.G1
	if li == 0 {
		goto M
	}
	b4 = fs
	c = ft
	do = fu
	b5 = fv
N:
	ll = m.G1
	if ll == 0 {
		goto O
	}
	aE = b4
	b7 = do
	bu = b5
P:
	lp = m.G1
	if lp == 0 {
		goto Q
	}
	ca = aE
	dr = b7
	cb = bu
	cc = bs
	cd = bt
R:
	lv = m.G1
	if cb != 0 {
		goto S
	}
	fI = 1
T:
	if fI != 0 {
		goto U
	}
	aX = ca
V:
	lB = m.G1
	if lB == 0 {
		goto W
	}
	ah = dr
	ce = cb
	p = aB
X:
	lC = m.G1
	if lC == 0 {
		goto Y
	}
	ci = aX
	dv = ce
	bw = cc
	cj = cd
	bx = aC
Z:
	lH = m.G1
	if bw != 0 {
		goto aa
	}
	fR = 1
ab:
	if fR != 0 {
		goto ac
	}
	aY = ci
ad:
	lN = m.G1
	if lN == 0 {
		goto ae
	}
	bz = aY
	fV = dv
	dB = bw
	dC = cj
	dD = bx
af:
	lV = m.G1
	if lV == 0 {
		goto ag
	}
	cq = bz
	dH = fV
	bB = dB
	cr = dC
	cs = dD
	ct = aD
ah:
	l4 = m.G1
	if bB != 0 {
		goto ai
	}
	f1 = 1
aj:
	if f1 != 0 {
		goto ak
	}
	a0 = cq
al:
	ma = m.G1
	if ma != 0 {
		goto am
	}
	f4 = ah - 48
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	f5 = cu - 43
	switch f5 {
	case 0, 2:
		goto an
	default:
		cy = a0
		bD = cu
		bE = f5
		bF = bB
		bG = cr
		bH = cs
		N = f4
		O = ct
	}
l:
	mh = m.G1
	if mh == 0 {
		goto ao
	}
	bI = cy
ap:
	mj = m.G1
	if bI != 0 {
		goto aq
	}
	gn = 1
ar:
	if gn != 0 {
		goto as
	}
	gr = bI
at:
	mp = m.G1
	if mp == 0 {
		goto au
	}
	gu = gr
	ap = bG
	aq = bH
	ar = ad
	as = ae
	at = af
	au = ag
av:
	dM = gu
	dN = bD
	dO = bE
	bJ = bF
u:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	mq = m.G1
	if mq == 0 {
		goto aw
	}
	dV = dM
	cC = dN
	cD = dO
	cE = bJ
ax:
	mu = m.G1
	if base.B2i32(mu == 0)|base.B2i32(q == 4) != 0 {
		goto ay
	}
	cF = dV
az:
	mx = m.G1
	if cF != 0 {
		goto aA
	}
	gy = 1
aB:
	if gy == 0 {
		dM = cF
		dN = cC
		dO = cD
		bJ = cE
		goto u
	}
	my = m.G1
	if my == 0 {
		h = b
		g = c
		goto a
	}
	gz = cF
	gA = cC
	gB = cD
	gC = cE
aC:
	R = gz
	cG = gA
	gD = gB
	gE = gC
aD:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	mz = m.G1
	if mz == 0 {
		goto aE
	}
	cJ = R
	dZ = cG
	bN = gD
	cK = gE
aF:
	mJ = m.G1
	if bN != 0 {
		goto aG
	}
	gL = 1
aH:
	if gL != 0 {
		goto aI
	}
	cL = cJ
aJ:
	mP = m.G1
	if mP == 0 {
		goto aK
	}
	gO = cL
	gP = dZ
	gQ = bN
	gR = cK
	gS = ap
	gT = p
	gU = aq
	gV = N
	gW = O
	gX = ar
	gY = as
	gZ = at
	g0 = au
aL:
	mR = m.G1
	if mR == 0 {
		goto aM
	}
	g1 = gO
	g2 = gP
	g3 = gQ
	g4 = gR
	g5 = gS
	g6 = gT
	g7 = gU
	g8 = gV
	g9 = gW
	ha = gX
	hb = gY
	hc = gZ
	hd = g0
aN:
	mS = m.G1
	if mS == 0 {
		goto aO
	}
	he = g1
	hf = g2
	hg = g3
	hh = g4
	hi = g5
	hj = g6
	hk = g7
	hl = g8
	hm = g9
	hn = ha
	ho = hb
	hp = hc
	hq = hd
aP:
	mT = m.G1
	if mT == 0 {
		goto aQ
	}
	av = he
	a2 = hf
	d1 = hg
	a3 = hh
	a4 = hi
	S = hj
	a5 = hk
	a6 = hl
	a7 = hm
	a8 = hn
	a9 = ho
	ba = hp
	bb = hq
v:
	mU = m.G1
	if mU == 0 {
		goto aR
	}
	hu = a2
	hv = d1
aS:
	d2 = av
	hw = hu
	hx = hv
	hy = a3
	hz = a4
	d3 = S
	hA = a5
	hB = a6
	hC = a7
	hD = a8
	hE = a9
	hF = ba
	hG = bb
aT:
	mX = m.G1
	if mX == 0 {
		goto aU
	}
	hH = hw
aV:
	bd = d2
	be = hH
	cM = hx
	P = hy
	T = hz
	U = d3
	V = hA
	W = hB
	X = hC
	Y = hD
	Z = hE
	aa = hF
	ab = hG
m:
	mZ = m.G1
	if mZ == 0 {
		goto aW
	}
	cN = cM
aX:
	m1 = m.G1
	if cN != 0 {
		goto aY
	}
	hI = 1
aZ:
	if hI != 0 {
		goto a0
	}
	t = bd
	d5 = be
a1:
	m7 = m.G1
	if m7 == 0 {
		goto a2
	}
	hU = t
	hV = d5
	hW = cN
	hX = P
a3:
	aF = hU
	aG = hV
	aH = hW
	aI = hX
	e = T
	aj = U
	f = V
	r = W
	s = X
	l = Y
	i = Z
	j = aa
	L = ab
c:
	nj = m.G1
	if nj == 0 {
		goto a4
	}
	cS = aF
	bQ = aG
	bR = aH
	bS = aI
a5:
	nl = m.G1
	if base.B2i32(nl == 0)|base.B2i32(q == 7) != 0 {
		goto a6
	}
	ea = cS
a7:
	no = m.G1
	if no == 0 {
		goto a8
	}
	bT = ea
a9:
	nq = m.G1
	if bT != 0 {
		goto ba
	}
	h1 = 1
bb:
	if h1 != 0 {
		goto bc
	}
	h4 = bT
bd:
	nw = m.G1
	if nw != 0 {
		goto be
	}
	h5 = 0
bf:
	eb = h4
	ec = bQ
	aJ = bR
	aw = h5
	aK = aj
bg:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	nx = m.G1
	if nx == 0 {
		goto bh
	}
	iH = eb
	iI = ec
	iJ = aJ
	bi = aw
bi:
	ac = iH
	ak = iI
	iK = iJ
	iL = aK
bj:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	od = m.G1
	if od == 0 {
		goto bk
	}
	ax = iK
	bW = iL
bl:
	oe = m.G1
	if oe == 0 {
		goto bm
	}
	bX = ac
	eD = ax
	Q = bW
bn:
	oh = m.G1
	if bX != 0 {
		goto bo
	}
	iT = 1
bp:
	if iT != 0 {
		goto bq
	}
	iV = bX
br:
	on = m.G1
	if on == 0 {
		goto bs
	}
	c3 = iV
	bY = ak
	bZ = eD
	c4 = Q
bt:
	oP = m.G1
	if base.B2i32(oP == 0)|base.B2i32(q == 10) != 0 {
		goto bu
	}
	c5 = c3
bv:
	oS = m.G1
	if oS == 0 {
		goto bw
	}
	ay = c5
	az = bY
	bl = bZ
	bm = c4
d:
	oT = m.G1
	if oT == 0 {
		goto bx
	}
	c6 = bl
	c7 = bm
by:
	oV = m.G1
	if oV == 0 {
		goto bz
	}
	b0 = ay
	eY = az
	da = c6
bA:
	pe = m.G1
	if b0 != 0 {
		goto bB
	}
	ju = 1
bC:
	if ju != 0 {
		goto bD
	}
	jw = b0
bE:
	pj = m.G1
	if pj == 0 {
		goto bF
	}
	jy = jw
	jz = eY
	jA = da
bG:
	pl = m.G1
	if pl == 0 {
		goto bH
	}
	jB = jy
	jC = jz
	jD = jA
	jE = bi
	jF = c7
bI:
	pm = m.G1
	if pm == 0 {
		goto bJ
	}
	jG = jB
	jH = jC
	jI = jD
	jJ = jE
	jK = jF
bK:
	pn = m.G1
	if pn == 0 {
		goto bL
	}
	jL = jG
	jM = jH
	jN = jI
	jO = jJ
	jP = jK
bM:
	po = m.G1
	if po == 0 {
		goto bN
	}
	e0 = jL
	e1 = jM
	e2 = jN
	e3 = jO
	bp = jP
w:
	pp = m.G1
	if pp == 0 {
		goto bO
	}
	di = b
	ks = e0
	kt = e1
bP:
	p8 = m.G1
	if base.B2i32(p8 == 0)|base.B2i32(q == 12) != 0 {
		goto bQ
	}
bR:
	kE = di
	fm = c
	kF = bp
bS:
	kG = 0
	qG = m.G1
	if qG == kG {
		fp = fm
		fq = kG
		goto x
	}
	dm = kE
	fn = fm
	kH = kF
bT:
	qH = m.G1
	if qH == 0 {
		goto bU
	}
	dn = dm
	fo = fn
	kI = kH
bV:
	qI = m.G1
	if qI == 0 {
		goto bW
	}
	v = dn
	aA = fo
	aV = kI
e:
	qJ = m.G1
	if qJ == 0 {
		goto bX
	}
bY:
	h = v
	g = aA
a:
	qM = m.G1
	if qM != 0 {
		goto bZ
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(g)+120))
	if kJ != 0 {
		goto b0
	}
b1:
	*(*int32)(unsafe.Add(a, uint32(g)+128)) = 0
	*(*int64)(unsafe.Add(a, uint32(g)+120)) = 0
	kK = *(*int32)(unsafe.Add(a, uint32(g)+104))
	if kK != 0 {
		goto b2
	}
b3:
	*(*int32)(unsafe.Add(a, uint32(g)+112)) = 0
	*(*int64)(unsafe.Add(a, uint32(g)+104)) = 0
	kL = *(*int32)(unsafe.Add(a, uint32(g)+88))
	if kL != 0 {
		goto b4
	}
b5:
	kM = 0
b6:
	fp = g
	fq = kM
x:
	qN = m.G1
	if qN == 0 {
		goto b7
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	kR = m.G2
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = kT + -64
	kU = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(kU)))
	kV = *(*int32)(unsafe.Add(a, uint32(k)))
	kW = *(*int32)(unsafe.Add(a, uint32(k)+8))
	kX = *(*int32)(unsafe.Add(a, uint32(k)+12))
	kY = *(*int32)(unsafe.Add(a, uint32(k)+16))
	kZ = *(*int32)(unsafe.Add(a, uint32(k)+20))
	k0 = *(*int32)(unsafe.Add(a, uint32(k)+24))
	k1 = *(*int32)(unsafe.Add(a, uint32(k)+28))
	k2 = *(*int32)(unsafe.Add(a, uint32(k)+32))
	k3 = *(*int32)(unsafe.Add(a, uint32(k)+36))
	k4 = *(*int32)(unsafe.Add(a, uint32(k)+40))
	k5 = *(*int32)(unsafe.Add(a, uint32(k)+44))
	k6 = *(*int32)(unsafe.Add(a, uint32(k)+48))
	k7 = *(*int32)(unsafe.Add(a, uint32(k)+52))
	k8 = *(*int32)(unsafe.Add(a, uint32(k)+56))
	k9 = *(*int32)(unsafe.Add(a, uint32(k)+60))
	la = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b = kV
	b3 = la
	fs = kW
	ft = kX
	fu = kY
	fv = kZ
	bs = k0
	bt = k1
	aB = k2
	aC = k3
	am = k4
	aD = k5
	ad = k6
	ae = k7
	af = k9
	ag = k8
	goto J
b:
	qO = m.G2
	qP = *(*int32)(unsafe.Add(a, uint32(qO)))
	*(*int32)(unsafe.Add(a, uint32(qP))) = K
	qQ = m.G2
	qR = m.G2
	qS = *(*int32)(unsafe.Add(a, uint32(qR)))
	*(*int32)(unsafe.Add(a, uint32(qQ))) = qS + 4
	qT = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(qT)))
	*(*int32)(unsafe.Add(a, uint32(n))) = w
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = b3
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = C
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = D
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = E
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = F
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = G
	*(*int32)(unsafe.Add(a, uint32(n)+52)) = H
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = J
	*(*int32)(unsafe.Add(a, uint32(n)+60)) = I
	qU = m.G2
	qV = m.G2
	qW = *(*int32)(unsafe.Add(a, uint32(qV)))
	*(*int32)(unsafe.Add(a, uint32(qU))) = qW - -64
	m.StepsLeft = d
	return 0
K:
	lc = m.G2
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = le - 4
	lf = m.G2
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	q = lh
	goto L
M:
	lj = m.G0
	fw = lj - 160
	m.G0 = fw
	fx = *(*int32)(unsafe.Add(a, uint32(b)+188))
	fy = fx - 24
	lk = *(*int32)(unsafe.Add(a, uint32(fy)))
	b4 = fx
	c = fw
	do = fy
	b5 = base.B2i32(lk == 0)
	goto N
O:
	if b5 != 0 {
		fB = b5
		goto y
	}
	fz = *(*int32)(unsafe.Add(a, uint32(b4-20)))
	lm = base.B2i32(fz == 0)
	if fz == 0 {
		fB = lm
		goto y
	}
	fA = b4 - 12
	ln = *(*int32)(unsafe.Add(a, uint32(fA)+8))
	qX = *(*int64)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 16780518
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = qX
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ln
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16977599
	qY = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = qY
	lo = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = lo
	kE = b
	fm = c
	kF = aB
	goto bS
y:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 1
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(do))) = b6
	fr = 0
	*(*int64)(unsafe.Add(a, uint32(c)+124)) = fr
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = b6
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = fr
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = b6
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = fr
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = b6
	m.StepsLeft = d - 1
	dp = Fn9833(m, 16)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = dp
	aE = dp
	b7 = base.B2i32(dp == 0)
	bu = fB
	goto P
Q:
	if b7 != 0 {
		gO = aE
		gP = b7
		gQ = bu
		gR = bs
		gS = bt
		gT = aB
		gU = aC
		gV = am
		gW = aD
		gX = ad
		gY = ae
		gZ = af
		g0 = ag
		goto aL
	}
	kN = 0
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = kN
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = aE
	fC = 16
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = aE + fC
	*(*int64)(unsafe.Add(a, uint32(aE))) = kN
	m.StepsLeft = d - 1
	an = Fn9833(m, fC)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = an
	lq = base.B2i32(an == 0)
	if an == 0 {
		g1 = an
		g2 = lq
		g3 = bu
		g4 = bs
		g5 = bt
		g6 = aB
		g7 = aC
		g8 = am
		g9 = aD
		ha = ad
		hb = ae
		hc = af
		hd = ag
		goto aN
	}
	kO = 0
	*(*int64)(unsafe.Add(a, uint32(an)+8)) = kO
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = an
	fD = 16
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = an + fD
	*(*int64)(unsafe.Add(a, uint32(an))) = kO
	m.StepsLeft = d - 1
	ao = Fn9833(m, fD)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = ao
	lr = base.B2i32(ao == 0)
	if ao == 0 {
		he = ao
		hf = lr
		hg = bu
		hh = bs
		hi = bt
		hj = aB
		hk = aC
		hl = am
		hm = aD
		hn = ad
		ho = ae
		hp = af
		hq = ag
		goto aP
	}
	kP = 0
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = kP
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = ao
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = ao + 16
	*(*int64)(unsafe.Add(a, uint32(ao))) = kP
	qZ = *(*int64)(unsafe.Add(a, uint32(b)+112))
	ls = *(*int32)(unsafe.Add(a, uint32(b)+112))
	b8 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ls + b8
	fE = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fE + b8
	lt = *(*int32)(unsafe.Add(a, uint32(b)+84))
	fF = lt - b8
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fF
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = qZ
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = fE
	dq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(dq))))
	lu = base.B2i32(0 <= base.I32_extend8_s(aW))
	if 0 <= base.I32_extend8_s(aW) {
		b9 = b8
		goto n
	}
	if aW&224 == 192 {
		b9 = 2
		goto n
	}
	if aW&240 == 224 {
		b9 = 3
		goto n
	}
	if aW&248 == 240 {
		goto b8
	}
	fG = 0
b9:
	b9 = fG
n:
	fH = b9 + dq
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fH
	ca = fH
	dr = dq
	cb = fF
	cc = aW
	cd = lu
	goto R
b8:
	fG = 4
	goto b9
S:
	fI = lv
	goto T
U:
	lw = m.G1
	fJ = 0
	if base.B2i32(lw == fJ)|base.B2i32(q == fJ) != 0 {
		goto ca
	}
	ds = ca
cb:
	lz = m.G1
	if lz != 0 {
		goto cc
	}
	if ds == 0 {
		h = b
		g = c
		goto a
	}
	lA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	fL = lA
cd:
	aX = fL
	goto V
ca:
	fK = 1
	m.StepsLeft = d - 1
	lx = Fn759(m, b, fK)
	a = m.M
	d = m.StepsLeft
	ly = m.G1
	if ly == fK {
		w = b
		x = ca
		y = dr
		z = cb
		A = cc
		B = cd
		C = aB
		D = aC
		E = am
		F = aD
		G = ad
		H = ae
		I = af
		J = ag
		K = 0
		goto b
	}
	ds = lx
	goto cb
cc:
	fL = ds
	goto cd
W:
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	ah = fM
	ce = fM - 43
	p = b + 112
	goto X
z:
	mg = m.G1
	if mg == 0 {
		goto ce
	}
cf:
	cy = dL
	bD = gg
	bE = gh
	bF = gi
	bG = gj
	bH = gk
	N = gl
	O = gm
	goto l
Y:
	switch ce {
	case 0, 2:
	default:
		bz = aX
		fV = ce
		dB = cc
		dC = cd
		dD = aC
		goto af
	}
	lD = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cf = 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = lD + cf
	lE = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = lE + cf
	lF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	fN = lF - cf
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fN
	cg = int32(*(*int8)(unsafe.Add(a, uint32(aX))))
	lG = base.B2i32(0 <= cg)
	if 0 <= cg {
		ch = cg
		bv = cf
		goto o
	}
	dt = cg & 255
	fO = base.B2i32(dt&224 != 192)
	if fO == 0 {
		ch = fO
		bv = 2
		goto o
	}
	du = base.B2i32(dt&240 != 224)
	if du == 0 {
		ch = du
		bv = 3
		goto o
	}
	if dt&248 == 240 {
		goto cg
	}
	fP = 0
ch:
	ch = du
	bv = fP
o:
	fQ = bv + aX
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fQ
	ci = fQ
	dv = bv
	bw = fN
	cj = ch
	bx = lG
	goto Z
cg:
	fP = 4
	goto ch
aa:
	fR = lH
	goto ab
ac:
	lI = m.G1
	if base.B2i32(lI == 0)|base.B2i32(q == 1) != 0 {
		goto ci
	}
	dx = ci
cj:
	lL = m.G1
	if lL != 0 {
		goto ck
	}
	if dx == 0 {
		h = b
		g = c
		goto a
	}
	lM = *(*int32)(unsafe.Add(a, uint32(b)+76))
	fS = lM
cl:
	aY = fS
	goto ad
ci:
	dw = 1
	m.StepsLeft = d - 1
	lJ = Fn759(m, b, dw)
	a = m.M
	d = m.StepsLeft
	lK = m.G1
	if lK == dw {
		w = b
		x = ci
		y = ah
		z = dv
		A = bw
		B = cj
		C = p
		D = bx
		E = am
		F = aD
		G = ad
		H = ae
		I = af
		J = ag
		K = dw
		goto b
	}
	dx = lJ
	goto cj
ck:
	fS = dx
	goto cl
ae:
	if ah == 43 {
		goto cm
	}
	dy = -1
cn:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	lO = base.B2i32(9 < uint32((aZ-48)&255))
	if 9 < uint32((aZ-48)&255) {
		cy = aY
		bD = aZ
		bE = lO
		bF = bw
		bG = cj
		bH = bx
		N = 0
		O = dy
		goto l
	}
	if aZ == 48 {
		goto co
	}
	lR = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ck = 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = lR + ck
	lS = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = lS + ck
	lT = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = lT - ck
	cl = int32(*(*int8)(unsafe.Add(a, uint32(aY))))
	lU = base.B2i32(0 <= cl)
	if 0 <= cl {
		cm = cl
		by = ck
		goto p
	}
	dz = cl & 255
	fT = base.B2i32(dz&224 != 192)
	if fT == 0 {
		cm = fT
		by = 2
		goto p
	}
	dA = base.B2i32(dz&240 != 224)
	if dA == 0 {
		cm = dA
		by = 3
		goto p
	}
	if dz&248 == 240 {
		goto cp
	}
	fU = 0
cq:
	cm = dA
	by = fU
p:
	gg = aZ
	gh = by
	gi = cm
	gj = lU
	gk = bx
	gl = aZ - 48
	gm = dy
	dL = by + aY
	goto z
cm:
	dy = 1
	goto cn
co:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 16831534
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	q0 = *(*int64)(unsafe.Add(a, uint32(c)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q0
	lP = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = lP
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16950031
	q1 = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q1
	lQ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = lQ
	h = b
	g = c
	goto a
cp:
	fU = 4
	goto cq
ag:
	dE = 0
	fW = base.B2i32(uint32((ah-48)&255) <= 9)
	if fW == dE {
		goto cr
	}
	if ah == 48 {
		goto cs
	}
	lY = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cn = 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = lY + cn
	lZ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = lZ + cn
	l2 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	fX = l2 - cn
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fX
	co = int32(*(*int8)(unsafe.Add(a, uint32(bz))))
	l3 = base.B2i32(0 <= co)
	if 0 <= co {
		cp = co
		bA = cn
		goto q
	}
	dF = co & 255
	fY = base.B2i32(dF&224 != 192)
	if fY == 0 {
		cp = fY
		bA = 2
		goto q
	}
	dG = base.B2i32(dF&240 != 224)
	if dG == 0 {
		cp = dG
		bA = 3
		goto q
	}
	if dF&248 == 240 {
		goto ct
	}
	fZ = 0
cu:
	cp = dG
	bA = fZ
q:
	f0 = bA + bz
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f0
	cq = f0
	dH = bA
	bB = fX
	cr = cp
	cs = l3
	ct = dE
	goto ah
cr:
	cy = bz
	bD = ah
	bE = fW
	bF = dB
	bG = dC
	bH = dD
	N = 0
	O = dE
	goto l
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 16831534
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	q2 = *(*int64)(unsafe.Add(a, uint32(c)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q2
	lW = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = lW
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16950031
	q3 = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q3
	lX = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = lX
	h = b
	g = c
	goto a
ct:
	fZ = 4
	goto cu
ai:
	f1 = l4
	goto aj
ak:
	l5 = m.G1
	if base.B2i32(l5 == 0)|base.B2i32(q == 2) != 0 {
		goto cv
	}
	dI = cq
cw:
	l8 = m.G1
	if l8 != 0 {
		goto cx
	}
	if dI == 0 {
		h = b
		g = c
		goto a
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f3 = l9
cy:
	a0 = f3
	goto al
cv:
	f2 = 1
	m.StepsLeft = d - 1
	l6 = Fn759(m, b, f2)
	a = m.M
	d = m.StepsLeft
	l7 = m.G1
	if l7 == f2 {
		w = b
		x = cq
		y = ah
		z = dH
		A = bB
		B = cr
		C = p
		D = cs
		E = am
		F = ct
		G = ad
		H = ae
		I = af
		J = ag
		K = 2
		goto b
	}
	dI = l6
	goto cw
cx:
	f3 = dI
	goto cy
am:
	f9 = ah
	ga = dH
	gb = bB
	gc = cr
	gd = am
	ge = ct
	gf = a0
cz:
	gg = f9
	gh = ga
	gi = gb
	gj = gc
	gk = cs
	gl = gd
	gm = ge
	dL = gf
	goto z
an:
	mb = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cv = 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = mb + cv
	mc = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = mc + cv
	md = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = md - cv
	me = base.B2i32(cu == 43)
	if cu == 43 {
		goto cA
	}
	f6 = -1
cB:
	cw = int32(*(*int8)(unsafe.Add(a, uint32(a0))))
	mf = base.B2i32(0 <= cw)
	if 0 <= cw {
		cx = cw
		bC = 1
		goto r
	}
	dJ = cw & 255
	f7 = base.B2i32(dJ&224 != 192)
	if f7 == 0 {
		cx = f7
		bC = 2
		goto r
	}
	dK = base.B2i32(dJ&240 != 224)
	if dK == 0 {
		cx = dK
		bC = 3
		goto r
	}
	if dJ&248 == 240 {
		goto cC
	}
	f8 = 0
cD:
	cx = dK
	bC = f8
r:
	f9 = bC
	ga = me
	gb = cx
	gc = mf
	gd = f4
	ge = f6
	gf = bC + a0
	goto cz
cA:
	f6 = cv
	goto cB
cC:
	f8 = 4
	goto cD
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dL
	goto cf
ao:
	mi = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bI = mi
	goto ap
aq:
	gn = mj
	goto ar
as:
	mk = m.G1
	if base.B2i32(mk == 0)|base.B2i32(q == 3) != 0 {
		goto cE
	}
	cz = bI
cF:
	mn = m.G1
	if mn == 0 {
		goto cG
	}
	gq = cz
cH:
	gr = gq
	goto at
cE:
	gp = 1
	m.StepsLeft = d - 1
	ml = Fn759(m, b, gp)
	a = m.M
	d = m.StepsLeft
	mm = m.G1
	if mm == gp {
		w = b
		x = bI
		y = bD
		z = bE
		A = bF
		B = bG
		C = p
		D = bH
		E = N
		F = O
		G = ad
		H = ae
		I = af
		J = ag
		K = 3
		goto b
	}
	cz = ml
	goto cF
cG:
	mo = base.B2i32(cz == 0)
	if cz == 0 {
		h = b
		g = c
		goto a
	}
	gq = mo
	goto cH
au:
	gs = 4
	gt = c + 88
	gu = gt
	ap = c + 124
	aq = c + 128
	ar = c + 104 | gs
	as = c + 112
	at = c + 96
	au = gt | gs
	goto av
aw:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	dQ = dP - 9
	switch dQ {
	case 0, 23:
	default:
		av = bK
		a2 = dP
		d1 = dQ
		a3 = bJ
		a4 = ap
		S = p
		a5 = aq
		a6 = N
		a7 = O
		a8 = ar
		a9 = as
		ba = at
		bb = au
		goto v
	case 26:
		gz = bK
		gA = dP
		gB = dQ
		gC = bJ
		goto aC
	}
	mr = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cA = 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = mr + cA
	ms = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ms + cA
	mt = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cB = mt - cA
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cB
	dR = int32(*(*int8)(unsafe.Add(a, uint32(bK))))
	if 0 <= dR {
		bL = dR
		a1 = cA
		goto s
	}
	dS = dR & 255
	gv = base.B2i32(dS&224 != 192)
	if gv == 0 {
		bL = gv
		a1 = 2
		goto s
	}
	dT = base.B2i32(dS&240 != 224)
	if dT == 0 {
		bL = dT
		a1 = 3
		goto s
	}
	if dS&248 == 240 {
		goto cI
	}
	gw = 0
cJ:
	bL = dT
	a1 = gw
s:
	dU = a1 + bK
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dU
	if cB != 0 {
		dM = dU
		dN = a1
		dO = cB
		bJ = bL
		goto u
	}
	dV = dU
	cC = a1
	cD = cB
	cE = bL
	goto ax
cI:
	gw = 4
	goto cJ
ay:
	gx = 1
	m.StepsLeft = d - 1
	mv = Fn759(m, b, gx)
	a = m.M
	d = m.StepsLeft
	mw = m.G1
	if mw == gx {
		w = b
		x = dV
		y = cC
		z = cD
		A = cE
		B = ap
		C = p
		D = aq
		E = N
		F = O
		G = ar
		H = as
		I = at
		J = au
		K = 4
		goto b
	}
	cF = mv
	goto az
aA:
	gy = mx
	goto aB
aE:
	ai = cG & 255
	gF = base.B2i32(ai == 194)
	if gF == 0 {
		goto cK
	}
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(R)+1)))
	if mD == 133 {
		bd = R
		be = 194
		cM = ai
		P = gF
		T = ap
		U = p
		V = aq
		W = N
		X = O
		Y = ar
		Z = as
		aa = at
		ab = au
		goto m
	}
h:
	mG = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cH = 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = mG + cH
	mH = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = mH + cH
	mI = *(*int32)(unsafe.Add(a, uint32(b)+84))
	gH = mI - cH
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gH
	dW = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	if 0 <= dW {
		cI = dW
		bM = cH
		goto t
	}
	dX = dW & 255
	gI = base.B2i32(dX&224 != 192)
	if gI == 0 {
		cI = gI
		bM = 2
		goto t
	}
	dY = base.B2i32(dX&240 != 224)
	if dY == 0 {
		cI = dY
		bM = 3
		goto t
	}
	if dX&248 == 240 {
		goto cL
	}
	gJ = 0
cM:
	cI = dY
	bM = gJ
t:
	gK = bM + R
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gK
	cJ = gK
	dZ = bM
	bN = gH
	cK = cI
	goto aF
cN:
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(R)+1)))
	if mE != 128 {
		goto h
	}
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(R)+2)))
	mF = base.B2i32(gG&254 == 168)
	if gG&254 == 168 {
		d2 = R
		hw = mF
		hx = ai
		hy = mA
		hz = ap
		d3 = p
		hA = aq
		hB = N
		hC = O
		hD = ar
		hE = as
		hF = at
		hG = au
		goto aT
	}
	goto h
cK:
	mA = base.B2i32(ai == 226)
	if ai == 226 {
		goto cN
	}
	mB = base.B2i32(13 < uint32(ai))
	if 13 < uint32(ai) {
		goto h
	}
	mC = base.B2i32(int32(1)<<(uint(ai)%32)&9217 == 0)
	if int32(1)<<(uint(ai)%32)&9217 == 0 {
		goto h
	}
	av = R
	a2 = cG
	d1 = mC
	a3 = mB
	a4 = ap
	S = p
	a5 = aq
	a6 = N
	a7 = O
	a8 = ar
	a9 = as
	ba = at
	bb = au
	goto v
cL:
	gJ = 4
	goto cM
aG:
	gL = mJ
	goto aH
aI:
	mK = m.G1
	if base.B2i32(mK == 0)|base.B2i32(q == 5) != 0 {
		goto cO
	}
	d0 = cJ
cP:
	mN = m.G1
	if mN != 0 {
		goto cQ
	}
	if d0 == 0 {
		h = b
		g = c
		goto a
	}
	mO = *(*int32)(unsafe.Add(a, uint32(b)+76))
	gN = mO
cR:
	cL = gN
	goto aJ
cO:
	gM = 1
	m.StepsLeft = d - 1
	mL = Fn759(m, b, gM)
	a = m.M
	d = m.StepsLeft
	mM = m.G1
	if mM == gM {
		w = b
		x = cJ
		y = dZ
		z = bN
		A = cK
		B = ap
		C = p
		D = aq
		E = N
		F = O
		G = ar
		H = as
		I = at
		J = au
		K = 5
		goto b
	}
	d0 = mL
	goto cP
cQ:
	gN = d0
	goto cR
aK:
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	R = cL
	cG = mQ
	gD = bN
	gE = cK
	goto aD
aM:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	h = b
	g = c
	goto a
aO:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	h = b
	g = c
	goto a
aQ:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	h = b
	g = c
	goto a
aR:
	bc = a2 & 255
	switch bc {
	case 0:
		aF = av
		aG = a2
		aH = bc
		aI = a3
		e = a4
		aj = S
		f = a5
		r = a6
		s = a7
		l = a8
		i = a9
		j = ba
		L = bb
		goto c
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12:
		v = b
		aA = c
		aV = S
		goto e
	case 10, 13:
		bd = av
		be = a2
		cM = bc
		P = a3
		T = a4
		U = S
		V = a5
		W = a6
		X = a7
		Y = a8
		Z = a9
		aa = ba
		ab = bb
		goto m
	default:
	}
	if bc != 226 {
		goto cS
	}
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(av)+1)))
	mW = base.B2i32(ht != 128)
	if ht != 128 {
		v = b
		aA = c
		aV = S
		goto e
	}
	hu = mW
	hv = bc
	goto aS
cS:
	hr = 194
	if bc != hr {
		v = b
		aA = c
		aV = S
		goto e
	}
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(av)+1)))
	mV = base.B2i32(hs == 133)
	if hs == 133 {
		bd = av
		be = hr
		cM = mV
		P = a3
		T = a4
		U = S
		V = a5
		W = a6
		X = a7
		Y = a8
		Z = a9
		aa = ba
		ab = bb
		goto m
	}
	v = b
	aA = c
	aV = S
	goto e
aU:
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(d2)+2)))
	if mY&254 != 168 {
		v = b
		aA = c
		aV = d3
		goto e
	}
	hH = 226
	goto aV
aW:
	m0 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cN = base.B2i32(1 < uint32(m0))
	goto aX
aY:
	hI = m1
	goto aZ
a0:
	m2 = m.G1
	if base.B2i32(m2 == 0)|base.B2i32(q == 6) != 0 {
		goto cT
	}
	d4 = bd
cU:
	m5 = m.G1
	if m5 != 0 {
		goto cV
	}
	if d4 == 0 {
		h = b
		g = c
		goto a
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(hJ))))
	hK = hJ
	hL = m6
cW:
	t = hK
	d5 = hL
	goto a1
cT:
	m.StepsLeft = d - 1
	m3 = Fn759(m, b, 2)
	a = m.M
	d = m.StepsLeft
	m4 = m.G1
	if m4 == 1 {
		w = b
		x = bd
		y = be
		z = cN
		A = P
		B = T
		C = U
		D = V
		E = W
		F = X
		G = Y
		H = Z
		I = aa
		J = ab
		K = 6
		goto b
	}
	d4 = m3
	goto cU
cV:
	hK = d4
	hL = be
	goto cW
a2:
	bf = d5 & 255
	hM = bf - 10
	switch hM {
	case 0:
		goto i
	case 1, 2:
		aF = t
		aG = bf
		aH = hM
		aI = P
		e = T
		aj = U
		f = V
		r = W
		s = X
		l = Y
		i = Z
		j = aa
		L = ab
		goto c
	case 3:
		goto cX
	default:
	}
	cO = base.B2i32(bf == 194)
	if bf == 194 {
		goto cY
	}
	m8 = base.B2i32(bf != 226)
	if bf != 226 {
		aF = t
		aG = m8
		aH = cO
		aI = P
		e = T
		aj = U
		f = V
		r = W
		s = X
		l = Y
		i = Z
		j = aa
		L = ab
		goto c
	}
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	m9 = base.B2i32(hN != 128)
	if hN != 128 {
		aF = t
		aG = m9
		aH = cO
		aI = P
		e = T
		aj = U
		f = V
		r = W
		s = X
		l = Y
		i = Z
		j = aa
		L = ab
		goto c
	}
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	na = base.B2i32(hO&254 == 168)
	if hO&254 == 168 {
		goto i
	}
	aF = t
	aG = na
	aH = cO
	aI = P
	e = T
	aj = U
	f = V
	r = W
	s = X
	l = Y
	i = Z
	j = aa
	L = ab
	goto c
f:
	hT = bg + t
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hT
	hU = hT
	hV = bg
	hW = bO
	hX = bP
	goto a3
i:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d7
	ng = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cP = 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ng + cP
	nh = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = nh + cP
	ni = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ni - cP
	cQ = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	cR = base.B2i32(d7 <= cQ)
	if d7 <= cQ {
		bO = cQ
		bP = cR
		bg = cP
		goto f
	}
	d8 = cQ & 255
	hR = base.B2i32(d8&224 != 192)
	if hR == 0 {
		bO = hR
		bP = cR
		bg = 2
		goto f
	}
	d9 = base.B2i32(d8&240 != 224)
	if d9 == 0 {
		bO = d9
		bP = cR
		bg = 3
		goto f
	}
	if d8&248 == 240 {
		goto cZ
	}
	hS = 0
c0:
	bO = d9
	bP = cR
	bg = hS
	goto f
cY:
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	nf = base.B2i32(hQ != 133)
	if hQ != 133 {
		aF = t
		aG = nf
		aH = cO
		aI = P
		e = T
		aj = U
		f = V
		r = W
		s = X
		l = Y
		i = Z
		j = aa
		L = ab
		goto c
	}
	goto i
cX:
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if nb != 10 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	nc = *(*int32)(unsafe.Add(a, uint32(b)+112))
	d6 = 2
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = nc + d6
	nd = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = nd + 1
	ne = *(*int32)(unsafe.Add(a, uint32(b)+84))
	hP = ne - d6
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hP
	bO = hP
	bP = P
	bg = d6
	goto f
cZ:
	hS = 4
	goto c0
a4:
	if r != 0 {
		goto c1
	}
c2:
	nk = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = nk
	q4 = *(*int64)(unsafe.Add(a, uint32(c)+144))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = q4
	cS = c + 84
	bQ = c + 88
	bR = c + 16
	bS = c + 132
	goto a5
c1:
	hY = *(*int32)(unsafe.Add(a, uint32(b)+172))
	hZ = 0
	if hZ < hY {
		goto c3
	}
	h0 = hZ
c4:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = r + h0
	goto c2
c3:
	h0 = hY
	goto c4
a6:
	m.StepsLeft = d - 1
	nm = Fn978(m, b, cS, bQ, bR, bS)
	a = m.M
	d = m.StepsLeft
	nn = m.G1
	if nn == 1 {
		w = b
		x = cS
		y = bQ
		z = bR
		A = bS
		B = e
		C = aj
		D = f
		E = r
		F = s
		G = l
		H = i
		I = j
		J = L
		K = 7
		goto b
	}
	ea = nm
	goto a7
a8:
	if ea == 0 {
		h = b
		g = c
		goto a
	}
	np = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bT = np
	goto a9
ba:
	h1 = nq
	goto bb
bc:
	nr = m.G1
	if base.B2i32(nr == 0)|base.B2i32(q == 8) != 0 {
		goto c5
	}
	cT = bT
c6:
	nu = m.G1
	if nu == 0 {
		goto c7
	}
	h3 = cT
c8:
	h4 = h3
	goto bd
c5:
	h2 = 1
	m.StepsLeft = d - 1
	ns = Fn759(m, b, h2)
	a = m.M
	d = m.StepsLeft
	nt = m.G1
	if nt == h2 {
		w = b
		x = bT
		y = bQ
		z = bR
		A = bS
		B = e
		C = aj
		D = f
		E = r
		F = s
		G = l
		H = i
		I = j
		J = L
		K = 8
		goto b
	}
	cT = ns
	goto c6
c7:
	nv = base.B2i32(cT == 0)
	if cT == 0 {
		h = b
		g = c
		goto a
	}
	h3 = nv
	goto c8
be:
	h5 = bS
	goto bf
bh:
	ny = *(*int32)(unsafe.Add(a, uint32(b)+120))
	nz = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if ny != nz {
		e0 = eb
		e1 = ec
		e2 = aJ
		e3 = aw
		bp = aK
		goto w
	}
	ed = 1
	nA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(nA))))
	switch cU {
	case 0:
		e0 = cU
		e1 = ed
		e2 = aJ
		e3 = aw
		bp = aK
		goto w
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto c9
	case 9:
		bU = ed
		goto A
	default:
	}
	if cU == 32 {
		bU = ed
		goto A
	}
c9:
	bU = 0
A:
	if b3 != 0 {
		ia = cU
		goto B
	}
	ee = *(*int32)(unsafe.Add(a, uint32(c)+104))
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(ee))))
	if (aw|base.B2i32(nB != 10)|bU)&1 != 0 {
		ia = ee
		goto B
	}
	nC = *(*int32)(unsafe.Add(a, uint32(c)+88))
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(nC))))
	if nD != 0 {
		bV = ee
		goto da
	}
	nE = *(*int32)(unsafe.Add(a, uint32(c)+124))
	ef = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if uint32(nE) <= uint32(ef+5) {
		goto db
	}
	ek = ef
dc:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = ek + 1
	nN = 32
	*(*uint8)(unsafe.Add(a, uint32(ek))) = uint8(nN)
dd:
	nZ = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bV = nZ
da:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = bV
	n0 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	er = n0 - bV
	if er != 0 {
		goto de
	}
df:
	cY = c + 120
	es = c + 88
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	iq = *(*int32)(unsafe.Add(a, uint32(j)))
	if et != iq {
		goto dg
	}
dh:
	iD = 1
di:
	if iD == 0 {
		jB = bV
		jC = er
		jD = aJ
		jE = aw
		jF = aK
		goto bI
	}
	ey = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = ey
	oc = *(*int32)(unsafe.Add(a, uint32(c)+92))
	iE = oc - ey
	if iE != 0 {
		goto dj
	}
dk:
	iF = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(iF))))
	iG = base.B2i32(ez == 32)
	iH = iF
	iI = ez
	iJ = iG
	bi = iG | base.B2i32(ez == 9)
	goto bi
B:
	cW = c + 120
	el = c + 104
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	ib = *(*int32)(unsafe.Add(a, uint32(i)))
	if em != ib {
		goto dl
	}
dm:
	ip = 1
dn:
	if ip == 0 {
		jG = ia
		jH = bU
		jI = aJ
		jJ = aw
		jK = aK
		goto bK
	}
	goto dd
db:
	cV = c + 120
	eg = 1
	nF = *(*int32)(unsafe.Add(a, uint32(e)))
	eh = *(*int32)(unsafe.Add(a, uint32(cV)))
	h6 = (nF - eh) << (uint(eg) % 32)
	if uint32(h6) <= uint32(eg) {
		goto do
	}
	ei = h6
dp:
	if eh != 0 {
		goto dq
	}
	m.StepsLeft = d - 1
	nH = Fn9833(m, ei)
	a = m.M
	d = m.StepsLeft
	bh = nH
dr:
	if bh == 0 {
		goto ds
	}
	nI = *(*int32)(unsafe.Add(a, uint32(e)))
	h7 = *(*int32)(unsafe.Add(a, uint32(cV)))
	ej = nI - h7
	if ej != 0 {
		goto dt
	}
du:
	nJ = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = bh + (nJ - h7)
	nK = *(*int32)(unsafe.Add(a, uint32(e)))
	nL = *(*int32)(unsafe.Add(a, uint32(cV)))
	h8 = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bh + (nK-nL)<<(uint(h8)%32)
	*(*int32)(unsafe.Add(a, uint32(cV))) = bh
	h9 = h8
dv:
	if h9 == 0 {
		jL = ef
		jM = bU
		jN = aJ
		jO = aw
		jP = aK
		goto bM
	}
	nM = *(*int32)(unsafe.Add(a, uint32(c)+128))
	ek = nM
	goto dc
do:
	ei = eg
	goto dp
dq:
	m.StepsLeft = d - 1
	nG = Fn9836(m, eh, ei)
	a = m.M
	d = m.StepsLeft
	bh = nG
	goto dr
ds:
	h9 = 0
	goto dv
dt:
	base.MemoryFill(m, bh+ej, int32(0), ej)
	goto du
dl:
	ic = ib - em
	id = *(*int32)(unsafe.Add(a, uint32(e)))
	ie = *(*int32)(unsafe.Add(a, uint32(f)))
	if id-ie <= ic {
		goto dw
	}
	in = em
	eq = ic
	io = ie
dx:
	if eq != 0 {
		goto dy
	}
dz:
	nW = *(*int32)(unsafe.Add(a, uint32(f)))
	nX = *(*int32)(unsafe.Add(a, uint32(i)))
	nY = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(f))) = nW + (nX - nY)
	goto dm
dw:
	nO = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = nO
	ig = id
dA:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	en = 1
	ih = (ig - cX) << (uint(en) % 32)
	if uint32(ih) <= uint32(en) {
		goto dB
	}
	eo = ih
dC:
	if cX != 0 {
		goto dD
	}
	m.StepsLeft = d - 1
	nQ = Fn9833(m, eo)
	a = m.M
	d = m.StepsLeft
	aL = nQ
dE:
	if aL == 0 {
		goto dF
	}
	nR = *(*int32)(unsafe.Add(a, uint32(e)))
	ii = *(*int32)(unsafe.Add(a, uint32(cW)))
	ep = nR - ii
	if ep != 0 {
		goto dG
	}
dH:
	nS = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aL + (nS - ii)
	nT = *(*int32)(unsafe.Add(a, uint32(e)))
	nU = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aL + (nT-nU)<<1
	*(*int32)(unsafe.Add(a, uint32(cW))) = aL
	nV = *(*int32)(unsafe.Add(a, uint32(i)))
	ij = *(*int32)(unsafe.Add(a, uint32(el)))
	ik = nV - ij
	il = *(*int32)(unsafe.Add(a, uint32(e)))
	im = *(*int32)(unsafe.Add(a, uint32(f)))
	if il-im <= ik {
		cX = aL
		ig = il
		goto dA
	}
	in = ij
	eq = ik
	io = im
	goto dx
dB:
	eo = en
	goto dC
dD:
	m.StepsLeft = d - 1
	nP = Fn9836(m, cX, eo)
	a = m.M
	d = m.StepsLeft
	aL = nP
	goto dE
dF:
	ip = 0
	goto dn
dG:
	base.MemoryFill(m, aL+ep, int32(0), ep)
	goto dH
dy:
	base.MemoryCopy(m, io, in, eq)
	goto dz
de:
	base.MemoryFill(m, bV, int32(0), er)
	goto df
dg:
	ir = iq - et
	is = *(*int32)(unsafe.Add(a, uint32(e)))
	it = *(*int32)(unsafe.Add(a, uint32(f)))
	if is-it <= ir {
		goto dI
	}
	iB = et
	ex = ir
	iC = it
dJ:
	if ex != 0 {
		goto dK
	}
dL:
	n9 = *(*int32)(unsafe.Add(a, uint32(f)))
	oa = *(*int32)(unsafe.Add(a, uint32(j)))
	ob = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(f))) = n9 + (oa - ob)
	goto dh
dI:
	n1 = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = n1
	iu = is
dM:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	eu = 1
	iv = (iu - cZ) << (uint(eu) % 32)
	if uint32(iv) <= uint32(eu) {
		goto dN
	}
	ev = iv
dO:
	if cZ != 0 {
		goto dP
	}
	m.StepsLeft = d - 1
	n3 = Fn9833(m, ev)
	a = m.M
	d = m.StepsLeft
	aM = n3
dQ:
	if aM == 0 {
		goto dR
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(e)))
	iw = *(*int32)(unsafe.Add(a, uint32(cY)))
	ew = n4 - iw
	if ew != 0 {
		goto dS
	}
dT:
	n5 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aM + (n5 - iw)
	n6 = *(*int32)(unsafe.Add(a, uint32(e)))
	n7 = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aM + (n6-n7)<<1
	*(*int32)(unsafe.Add(a, uint32(cY))) = aM
	n8 = *(*int32)(unsafe.Add(a, uint32(j)))
	ix = *(*int32)(unsafe.Add(a, uint32(es)))
	iy = n8 - ix
	iz = *(*int32)(unsafe.Add(a, uint32(e)))
	iA = *(*int32)(unsafe.Add(a, uint32(f)))
	if iz-iA <= iy {
		cZ = aM
		iu = iz
		goto dM
	}
	iB = ix
	ex = iy
	iC = iA
	goto dJ
dN:
	ev = eu
	goto dO
dP:
	m.StepsLeft = d - 1
	n2 = Fn9836(m, cZ, ev)
	a = m.M
	d = m.StepsLeft
	aM = n2
	goto dQ
dR:
	iD = 0
	goto di
dS:
	base.MemoryFill(m, aM+ew, int32(0), ew)
	goto dT
dK:
	base.MemoryCopy(m, iC, iB, ex)
	goto dL
dj:
	base.MemoryFill(m, ey, int32(0), iE)
	goto dk
bk:
	iM = ak & 255
	ax = iM
	bW = base.B2i32(iM == 194)
	goto bl
bm:
	if bW == 0 {
		goto dU
	}
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+1)))
	iS = base.B2i32(iR != 133)
	if iR != 133 {
		ay = ac
		az = ak
		bl = iS
		bm = bW
		goto d
	}
	eB = iS
	eC = bW
C:
	og = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bX = base.B2i32(1 < uint32(og))
	eD = eB
	Q = eC
	goto bn
dU:
	c0 = base.B2i32(ax == 226)
	if c0 == 0 {
		goto dV
	}
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+1)))
	of = base.B2i32(iO != 128)
	if iO != 128 {
		ay = ac
		az = ak
		bl = of
		bm = c0
		goto d
	}
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+2)))
	iQ = base.B2i32(iP&254 == 168)
	if iP&254 == 168 {
		eB = iQ
		eC = c0
		goto C
	}
	ay = ac
	az = ak
	bl = iQ
	bm = c0
	goto d
dV:
	eA = base.B2i32(13 < uint32(ax))
	if 13 < uint32(ax) {
		ay = ac
		az = ak
		bl = ax
		bm = eA
		goto d
	}
	iN = base.B2i32(int32(1)<<(uint(ax)%32)&9217 == 0)
	if int32(1)<<(uint(ax)%32)&9217 == 0 {
		ay = ac
		az = ak
		bl = iN
		bm = eA
		goto d
	}
	eB = iN
	eC = eA
	goto C
bo:
	iT = oh
	goto bp
bq:
	oi = m.G1
	if base.B2i32(oi == 0)|base.B2i32(q == 9) != 0 {
		goto dW
	}
	c1 = bX
dX:
	ol = m.G1
	if ol == 0 {
		goto dY
	}
	iU = c1
dZ:
	iV = iU
	goto br
dW:
	m.StepsLeft = d - 1
	oj = Fn759(m, b, 2)
	a = m.M
	d = m.StepsLeft
	ok = m.G1
	if ok == 1 {
		w = b
		x = bX
		y = ak
		z = eD
		A = bi
		B = e
		C = Q
		D = f
		E = r
		F = s
		G = l
		H = i
		I = j
		J = L
		K = 9
		goto b
	}
	c1 = oj
	goto dX
dY:
	om = base.B2i32(c1 == 0)
	if c1 == 0 {
		h = b
		g = c
		goto a
	}
	iU = om
	goto dZ
bs:
	oo = *(*int32)(unsafe.Add(a, uint32(c)+108))
	op = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if uint32(op+5) < uint32(oo) {
		goto d0
	}
	c2 = c + 104
	eE = 1
	oq = *(*int32)(unsafe.Add(a, uint32(l)))
	eF = *(*int32)(unsafe.Add(a, uint32(c2)))
	iW = (oq - eF) << (uint(eE) % 32)
	if uint32(iW) <= uint32(eE) {
		goto d1
	}
	eG = iW
d2:
	if eF != 0 {
		goto d3
	}
	m.StepsLeft = d - 1
	os = Fn9833(m, eG)
	a = m.M
	d = m.StepsLeft
	bj = os
d4:
	if bj == 0 {
		goto d5
	}
	ot = *(*int32)(unsafe.Add(a, uint32(l)))
	iX = *(*int32)(unsafe.Add(a, uint32(c2)))
	eH = ot - iX
	if eH != 0 {
		goto d6
	}
d7:
	ou = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = bj + (ou - iX)
	ov = *(*int32)(unsafe.Add(a, uint32(l)))
	ow = *(*int32)(unsafe.Add(a, uint32(c2)))
	iY = 1
	*(*int32)(unsafe.Add(a, uint32(l))) = bj + (ov-ow)<<(uint(iY)%32)
	*(*int32)(unsafe.Add(a, uint32(c2))) = bj
	iZ = iY
d8:
	if iZ == 0 {
		*(*int32)(unsafe.Add(a, uint32(b))) = 1
		h = b
		g = c
		goto a
	}
d0:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+76))
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	switch eI - 10 {
	case 0:
		goto d9
	case 1, 2:
		bk = Q
		goto g
	case 3:
		goto ea
	default:
	}
	if eI == 194 {
		goto eb
	}
	if eI != 226 {
		bk = Q
		goto g
	}
	ox = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+1)))
	if ox != 128 {
		bk = Q
		goto g
	}
	oy = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+2)))
	if oy&254 != 168 {
		bk = Q
		goto g
	}
	aO = 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aN + aO
	oz = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	i0 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = i0 + aO
	*(*uint8)(unsafe.Add(a, uint32(i0))) = uint8(oz)
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i1 + aO
	oA = int32(*(*uint8)(unsafe.Add(a, uint32(i1))))
	i2 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = i2 + aO
	*(*uint8)(unsafe.Add(a, uint32(i2))) = uint8(oA)
	i3 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i3 + aO
	oB = int32(*(*uint8)(unsafe.Add(a, uint32(i3))))
	i4 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	i5 = i4 + aO
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = i5
	*(*uint8)(unsafe.Add(a, uint32(i4))) = uint8(oB)
	eM = i5
	eN = aO
D:
	i9 = eN
	ja = eM
	jb = -1
ec:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	oL = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i9 + oL
	oM = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = oM + 1
	oN = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = oN + jb
	bk = ja
g:
	oO = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = oO
	q5 = *(*int64)(unsafe.Add(a, uint32(c)+144))
	*(*int64)(unsafe.Add(a, uint32(c))) = q5
	c3 = c + 84
	bY = c + 88
	bZ = c + 132
	c4 = bk
	goto bt
d1:
	eG = eE
	goto d2
d3:
	m.StepsLeft = d - 1
	or = Fn9836(m, eF, eG)
	a = m.M
	d = m.StepsLeft
	bj = or
	goto d4
d5:
	iZ = 0
	goto d8
d6:
	base.MemoryFill(m, bj+eH, int32(0), eH)
	goto d7
eb:
	oI = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+1)))
	if oI != 133 {
		bk = Q
		goto g
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	i8 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = i7 + i8
	oJ = 10
	*(*uint8)(unsafe.Add(a, uint32(i7))) = uint8(oJ)
	oK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = oK + 2
	eM = Q
	eN = i8
	goto D
E:
	eL = 1
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = eK + eL
	oG = 10
	*(*uint8)(unsafe.Add(a, uint32(eK))) = uint8(oG)
	oH = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = oH + eL
	eM = Q
	eN = eL
	goto D
d9:
	oF = *(*int32)(unsafe.Add(a, uint32(c)+112))
	eK = oF
	goto E
ea:
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+112))
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+1)))
	if oC != 10 {
		eK = eJ
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = eJ + 1
	oD = 10
	*(*uint8)(unsafe.Add(a, uint32(eJ))) = uint8(oD)
	i6 = 2
	oE = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = oE + i6
	i9 = i6
	ja = Q
	jb = -2
	goto ec
bu:
	m.StepsLeft = d - 1
	oQ = Fn978(m, b, c3, bY, c, bZ)
	a = m.M
	d = m.StepsLeft
	oR = m.G1
	if oR == 1 {
		w = b
		x = c3
		y = bY
		z = bZ
		A = bi
		B = e
		C = c4
		D = f
		E = r
		F = s
		G = l
		H = i
		I = j
		J = L
		K = 10
		goto b
	}
	c5 = oQ
	goto bv
bw:
	if c5 != 0 {
		eb = c5
		ec = bY
		aJ = bZ
		aw = bi
		aK = c4
		goto bg
	}
	h = b
	g = c
	goto a
bx:
	jc = *(*int32)(unsafe.Add(a, uint32(c)+124))
	oU = *(*int32)(unsafe.Add(a, uint32(c)+128))
	c6 = base.B2i32(uint32(oU+5) < uint32(jc))
	c7 = jc
	goto by
bz:
	if c6 == 0 {
		goto ed
	}
	bo = ay
	eS = az
ee:
	if base.I32_extend8_s(eS) < 0 {
		goto ef
	}
	eV = bo
eg:
	jp = 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eV + jp
	pa = int32(*(*uint8)(unsafe.Add(a, uint32(eV))))
	eW = *(*int32)(unsafe.Add(a, uint32(c)+128))
	jq = eW + jp
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = jq
	*(*uint8)(unsafe.Add(a, uint32(eW))) = uint8(pa)
	jr = eW
	js = jq
eh:
	pb = *(*int32)(unsafe.Add(a, uint32(b)+112))
	eX = 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = pb + eX
	pc = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = pc + eX
	pd = *(*int32)(unsafe.Add(a, uint32(b)+84))
	jt = pd - eX
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jt
	b0 = jt
	eY = jr
	da = js
	goto bA
ed:
	c8 = c + 120
	eO = 1
	oW = *(*int32)(unsafe.Add(a, uint32(e)))
	eP = *(*int32)(unsafe.Add(a, uint32(c8)))
	jd = (oW - eP) << (uint(eO) % 32)
	if uint32(jd) <= uint32(eO) {
		goto ei
	}
	eQ = jd
ej:
	if eP != 0 {
		goto ek
	}
	m.StepsLeft = d - 1
	oY = Fn9833(m, eQ)
	a = m.M
	d = m.StepsLeft
	bn = oY
el:
	if bn == 0 {
		goto em
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(e)))
	je = *(*int32)(unsafe.Add(a, uint32(c8)))
	eR = oZ - je
	if eR != 0 {
		goto en
	}
eo:
	o0 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = bn + (o0 - je)
	o1 = *(*int32)(unsafe.Add(a, uint32(e)))
	o2 = *(*int32)(unsafe.Add(a, uint32(c8)))
	jf = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn + (o1-o2)<<(uint(jf)%32)
	*(*int32)(unsafe.Add(a, uint32(c8))) = bn
	jg = jf
ep:
	if jg == 0 {
		jy = ay
		jz = az
		jA = c6
		goto bG
	}
	jh = *(*int32)(unsafe.Add(a, uint32(b)+76))
	o3 = int32(*(*uint8)(unsafe.Add(a, uint32(jh))))
	bo = jh
	eS = o3
	goto ee
ei:
	eQ = eO
	goto ej
ek:
	m.StepsLeft = d - 1
	oX = Fn9836(m, eP, eQ)
	a = m.M
	d = m.StepsLeft
	bn = oX
	goto el
em:
	jg = 0
	goto ep
en:
	base.MemoryFill(m, bn+eR, int32(0), eR)
	goto eo
ef:
	c9 = eS & 255
	if c9&224 != 192 {
		goto eq
	}
	eU = bo
er:
	jn = 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eU + jn
	o8 = int32(*(*uint8)(unsafe.Add(a, uint32(eU))))
	jo = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = jo + jn
	*(*uint8)(unsafe.Add(a, uint32(jo))) = uint8(o8)
	o9 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	eV = o9
	goto eg
eq:
	ji = base.B2i32(c9&240 == 224)
	if ji == 0 {
		goto es
	}
	eT = bo
et:
	jl = 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eT + jl
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(eT))))
	jm = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = jm + jl
	*(*uint8)(unsafe.Add(a, uint32(jm))) = uint8(o6)
	o7 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	eU = o7
	goto er
es:
	if c9&248 != 240 {
		jr = c9
		js = ji
		goto eh
	}
	jj = 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bo + jj
	o4 = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	jk = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = jk + jj
	*(*uint8)(unsafe.Add(a, uint32(jk))) = uint8(o4)
	o5 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	eT = o5
	goto et
bB:
	ju = pe
	goto bC
bD:
	pf = m.G1
	if base.B2i32(pf == 0)|base.B2i32(q == 11) != 0 {
		goto eu
	}
	eZ = b0
ev:
	pi = m.G1
	if pi|eZ == 0 {
		h = b
		g = c
		goto a
	}
	jw = eZ
	goto bE
eu:
	jv = 1
	m.StepsLeft = d - 1
	pg = Fn759(m, b, jv)
	a = m.M
	d = m.StepsLeft
	ph = m.G1
	if ph == jv {
		w = b
		x = b0
		y = eY
		z = da
		A = bi
		B = e
		C = c7
		D = f
		E = r
		F = s
		G = l
		H = i
		I = j
		J = L
		K = 11
		goto b
	}
	eZ = pg
	goto ev
bF:
	jx = *(*int32)(unsafe.Add(a, uint32(b)+76))
	pk = int32(*(*uint8)(unsafe.Add(a, uint32(jx))))
	ac = jx
	ak = pk
	iK = da
	iL = c7
	goto bj
bH:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	h = b
	g = c
	goto a
bJ:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	h = b
	g = c
	goto a
bL:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	h = b
	g = c
	goto a
bN:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	h = b
	g = c
	goto a
bO:
	if s == -1 {
		goto F
	}
	db = c + 120
	e4 = c + 104
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	jQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if e5 != jQ {
		goto ew
	}
ex:
	j3 = 1
ey:
	if j3 == 0 {
		dm = b
		fn = c
		kH = bp
		goto bT
	}
	pB = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = pB
	if s != 1 {
		goto F
	}
	dd = c + 120
	fa = c + 88
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	j4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if fb != j4 {
		goto ez
	}
eA:
	kh = 1
eB:
	if kh == 0 {
		dn = b
		fo = c
		kI = bp
		goto bV
	}
	pN = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = pN
F:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 21
	q6 = *(*int64)(unsafe.Add(a, uint32(c)+144))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = q6
	pO = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = pO
	q7 = *(*int64)(unsafe.Add(a, uint32(c)+132))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = q7
	pP = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = pP
	ki = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ki
	if b3 != 0 {
		goto eC
	}
	kj = 5
eD:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = kj
	pQ = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = pQ - ki
	kk = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if kk != 0 {
		goto eE
	}
eF:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 0
	kl = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if kl != 0 {
		goto eG
	}
eH:
	al = b + 148
	fg = *(*int32)(unsafe.Add(a, uint32(b)+148))
	pR = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if fg == pR {
		goto eI
	}
	aU = fg
eJ:
	*(*int32)(unsafe.Add(a, uint32(al))) = aU + 40
	q8 = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(aU)+32)) = q8
	q9 = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(aU)+24)) = q9
	ra = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(aU)+16)) = ra
	rb = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(aU)+8)) = rb
	rc = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(aU))) = rc
	fp = c
	fq = 1
	goto x
ew:
	jR = jQ - e5
	jS = *(*int32)(unsafe.Add(a, uint32(e)))
	jT = *(*int32)(unsafe.Add(a, uint32(f)))
	if jS-jT <= jR {
		goto eK
	}
	j1 = e5
	e9 = jR
	j2 = jT
eL:
	if e9 != 0 {
		goto eM
	}
eN:
	py = *(*int32)(unsafe.Add(a, uint32(f)))
	pz = *(*int32)(unsafe.Add(a, uint32(i)))
	pA = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(f))) = py + (pz - pA)
	goto ex
eK:
	pq = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = pq
	jU = jS
eO:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	e6 = 1
	jV = (jU - dc) << (uint(e6) % 32)
	if uint32(jV) <= uint32(e6) {
		goto eP
	}
	e7 = jV
eQ:
	if dc != 0 {
		goto eR
	}
	m.StepsLeft = d - 1
	ps = Fn9833(m, e7)
	a = m.M
	d = m.StepsLeft
	aP = ps
eS:
	if aP == 0 {
		goto eT
	}
	pt = *(*int32)(unsafe.Add(a, uint32(e)))
	jW = *(*int32)(unsafe.Add(a, uint32(db)))
	e8 = pt - jW
	if e8 != 0 {
		goto eU
	}
eV:
	pu = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aP + (pu - jW)
	pv = *(*int32)(unsafe.Add(a, uint32(e)))
	pw = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aP + (pv-pw)<<1
	*(*int32)(unsafe.Add(a, uint32(db))) = aP
	px = *(*int32)(unsafe.Add(a, uint32(i)))
	jX = *(*int32)(unsafe.Add(a, uint32(e4)))
	jY = px - jX
	jZ = *(*int32)(unsafe.Add(a, uint32(e)))
	j0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if jZ-j0 <= jY {
		dc = aP
		jU = jZ
		goto eO
	}
	j1 = jX
	e9 = jY
	j2 = j0
	goto eL
eP:
	e7 = e6
	goto eQ
eR:
	m.StepsLeft = d - 1
	pr = Fn9836(m, dc, e7)
	a = m.M
	d = m.StepsLeft
	aP = pr
	goto eS
eT:
	j3 = 0
	goto ey
eU:
	base.MemoryFill(m, aP+e8, int32(0), e8)
	goto eV
eM:
	base.MemoryCopy(m, j2, j1, e9)
	goto eN
ez:
	j5 = j4 - fb
	j6 = *(*int32)(unsafe.Add(a, uint32(e)))
	j7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if j6-j7 <= j5 {
		goto eW
	}
	kf = fb
	ff = j5
	kg = j7
eX:
	if ff != 0 {
		goto eY
	}
eZ:
	pK = *(*int32)(unsafe.Add(a, uint32(f)))
	pL = *(*int32)(unsafe.Add(a, uint32(j)))
	pM = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(f))) = pK + (pL - pM)
	goto eA
eW:
	pC = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = pC
	j8 = j6
e0:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	fc = 1
	j9 = (j8 - de) << (uint(fc) % 32)
	if uint32(j9) <= uint32(fc) {
		goto e1
	}
	fd = j9
e2:
	if de != 0 {
		goto e3
	}
	m.StepsLeft = d - 1
	pE = Fn9833(m, fd)
	a = m.M
	d = m.StepsLeft
	aQ = pE
e4:
	if aQ == 0 {
		goto e5
	}
	pF = *(*int32)(unsafe.Add(a, uint32(e)))
	ka = *(*int32)(unsafe.Add(a, uint32(dd)))
	fe = pF - ka
	if fe != 0 {
		goto e6
	}
e7:
	pG = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ + (pG - ka)
	pH = *(*int32)(unsafe.Add(a, uint32(e)))
	pI = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ + (pH-pI)<<1
	*(*int32)(unsafe.Add(a, uint32(dd))) = aQ
	pJ = *(*int32)(unsafe.Add(a, uint32(j)))
	kb = *(*int32)(unsafe.Add(a, uint32(fa)))
	kc = pJ - kb
	kd = *(*int32)(unsafe.Add(a, uint32(e)))
	ke = *(*int32)(unsafe.Add(a, uint32(f)))
	if kd-ke <= kc {
		de = aQ
		j8 = kd
		goto e0
	}
	kf = kb
	ff = kc
	kg = ke
	goto eX
e1:
	fd = fc
	goto e2
e3:
	m.StepsLeft = d - 1
	pD = Fn9836(m, de, fd)
	a = m.M
	d = m.StepsLeft
	aQ = pD
	goto e4
e5:
	kh = 0
	goto eB
e6:
	base.MemoryFill(m, aQ+fe, int32(0), fe)
	goto e7
eY:
	base.MemoryCopy(m, kg, kf, ff)
	goto eZ
eC:
	kj = 4
	goto eD
eE:
	m.StepsLeft = d - 1
	Fn9834(m, kk)
	a = m.M
	d = m.StepsLeft
	goto eF
eG:
	m.StepsLeft = d - 1
	Fn9834(m, kl)
	a = m.M
	d = m.StepsLeft
	goto eH
e8:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	di = c + 32
	ks = fg
	kt = al
	goto bP
eI:
	aR = b + 136
	bq = b + 144
	df = b + 140
	fh = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = *(*int32)(unsafe.Add(a, uint32(al)))
	br = *(*int32)(unsafe.Add(a, uint32(aR)))
	pS = *(*int32)(unsafe.Add(a, uint32(bq)))
	if br != pS {
		aT = fh
		dh = br
		fk = dg
		goto G
	}
	if fh != dg {
		aT = fh
		dh = br
		fk = dg
		goto G
	}
	fi = 1
	km = (dg - br) << (uint(fi) % 32)
	if uint32(km) <= uint32(fi) {
		goto e9
	}
	fj = km
fa:
	if br != 0 {
		goto fb
	}
	m.StepsLeft = d - 1
	pU = Fn9833(m, fj)
	a = m.M
	d = m.StepsLeft
	aS = pU
fc:
	if aS == 0 {
		goto fd
	}
	pV = *(*int32)(unsafe.Add(a, uint32(bq)))
	pW = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = aS + (pV - pW)
	pX = *(*int32)(unsafe.Add(a, uint32(al)))
	pY = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(al))) = aS + (pX - pY)
	pZ = *(*int32)(unsafe.Add(a, uint32(df)))
	p0 = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(df))) = aS + (pZ-p0)<<1
	*(*int32)(unsafe.Add(a, uint32(aR))) = aS
	p1 = *(*int32)(unsafe.Add(a, uint32(df)))
	p2 = *(*int32)(unsafe.Add(a, uint32(al)))
	aT = p1
	dh = aS
	fk = p2
G:
	if aT == fk {
		goto fe
	}
ff:
	kr = 1
fg:
	if kr == 0 {
		goto e8
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(al)))
	aU = p7
	goto eJ
e9:
	fj = fi
	goto fa
fb:
	m.StepsLeft = d - 1
	pT = Fn9836(m, br, fj)
	a = m.M
	d = m.StepsLeft
	aS = pT
	goto fc
fd:
	kr = 0
	goto fg
fe:
	fl = *(*int32)(unsafe.Add(a, uint32(bq)))
	if aT == fl {
		goto fh
	}
	kn = aT - fl
	if kn != 0 {
		goto fi
	}
fj:
	p3 = *(*int32)(unsafe.Add(a, uint32(aR)))
	p4 = *(*int32)(unsafe.Add(a, uint32(bq)))
	p5 = *(*int32)(unsafe.Add(a, uint32(al)))
	ko = p4
	kp = p3
	kq = p5
fk:
	*(*int32)(unsafe.Add(a, uint32(al))) = kq - ko + kp
	p6 = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = p6
	goto ff
fh:
	ko = aT
	kp = dh
	kq = aT
	goto fk
fi:
	base.MemoryCopy(m, dh, fl, kn)
	goto fj
bQ:
	ku = 0
	p9 = m.G1
	if p9 == 2 {
		goto fl
	}
	u = di
	kw = ku
fm:
	qg = m.G1
	if qg == 2 {
		goto fn
	}
	kx = ku
fo:
	qn = m.G1
	if qn != 0 {
		goto fp
	}
	dj = base.B2i32(u == 0)
fq:
	qo = m.G1
	if dj|qo == 0 {
		goto fr
	}
	qq = m.G1
	kz = 0
	if base.B2i32(qq == kz)|base.B2i32(kx == kz) != 0 {
		goto fs
	}
ft:
	qs = m.G1
	if qs == 0 {
		goto fu
	}
	b1 = dj
j:
	qt = m.G1
	if qt == 0 {
		goto fv
	}
	kB = b1
fw:
	kC = kB
fx:
	qu = m.G1
	if qu == 0 {
		goto fy
	}
k:
	qv = m.G1
	if qv == 0 {
		goto fz
	}
H:
	qF = m.G1
	if qF == 1 {
		w = di
		x = ks
		y = kt
		z = e2
		A = e3
		B = e
		C = bp
		D = f
		E = r
		F = s
		G = l
		H = i
		I = j
		J = L
		K = 12
		goto b
	}
	goto bR
fl:
	qa = m.G2
	qb = m.G2
	qc = *(*int32)(unsafe.Add(a, uint32(qb)))
	*(*int32)(unsafe.Add(a, uint32(qa))) = qc - 8
	qd = m.G2
	kv = *(*int32)(unsafe.Add(a, uint32(qd)))
	qe = *(*int32)(unsafe.Add(a, uint32(kv)))
	qf = *(*int32)(unsafe.Add(a, uint32(kv)+4))
	u = qe
	kw = qf
	goto fm
fA:
	qw = m.G2
	qx = *(*int32)(unsafe.Add(a, uint32(qw)))
	*(*int32)(unsafe.Add(a, uint32(qx))) = 0
	qy = m.G2
	qz = m.G2
	qA = *(*int32)(unsafe.Add(a, uint32(qz)))
	*(*int32)(unsafe.Add(a, uint32(qy))) = qA + 4
	qB = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(qB)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = u
	*(*int32)(unsafe.Add(a, uint32(kD)+4)) = dj
	qC = m.G2
	qD = m.G2
	qE = *(*int32)(unsafe.Add(a, uint32(qD)))
	*(*int32)(unsafe.Add(a, uint32(qC))) = qE + 8
	goto H
fn:
	qh = m.G2
	qi = m.G2
	qj = *(*int32)(unsafe.Add(a, uint32(qi)))
	*(*int32)(unsafe.Add(a, uint32(qh))) = qj - 4
	qk = m.G2
	ql = *(*int32)(unsafe.Add(a, uint32(qk)))
	qm = *(*int32)(unsafe.Add(a, uint32(ql)))
	kx = qm
	goto fo
fp:
	dj = kw
	goto fq
fr:
	qp = *(*int32)(unsafe.Add(a, uint32(u)))
	switch qp - 4 {
	case 0:
		goto fB
	default:
		goto k
	case 14, 15, 17:
	case 16:
		goto fC
	}
	ky = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if ky == 0 {
		goto k
	}
	kC = ky
	goto fx
fC:
	dl = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if dl == 0 {
		b1 = dl
		goto j
	}
	m.StepsLeft = d - 1
	Fn9834(m, dl)
	a = m.M
	d = m.StepsLeft
	b1 = dl
	goto j
fB:
	dk = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if dk == 0 {
		b1 = dk
		goto j
	}
	m.StepsLeft = d - 1
	Fn9834(m, dk)
	a = m.M
	d = m.StepsLeft
	b1 = dk
	goto j
fs:
	m.StepsLeft = d - 1
	Fn9721(m, 16846344, 16908092, 586, 16868035)
	a = m.M
	d = m.StepsLeft
	qr = m.G1
	if qr == 1 {
		goto fA
	}
	goto ft
fu:
	base.Wasm_trap_unreachable()
	for {
	}
fv:
	kA = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if kA == 0 {
		goto k
	}
	kB = kA
	goto fw
fy:
	m.StepsLeft = d - 1
	Fn9834(m, kC)
	a = m.M
	d = m.StepsLeft
	goto k
fz:
	b2 = 0
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = b2
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = b2
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = b2
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = b2
	*(*int64)(unsafe.Add(a, uint32(u))) = b2
	goto H
bU:
	*(*int32)(unsafe.Add(a, uint32(dm))) = 1
	h = dm
	g = fn
	goto a
bW:
	*(*int32)(unsafe.Add(a, uint32(dn))) = 1
	h = dn
	g = fo
	goto a
bX:
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = 16831534
	*(*int32)(unsafe.Add(a, uint32(v))) = 3
	rd = *(*int64)(unsafe.Add(a, uint32(aA)+144))
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = rd
	qK = *(*int32)(unsafe.Add(a, uint32(aA)+152))
	*(*int32)(unsafe.Add(a, uint32(v)+40)) = qK
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 16854991
	re = *(*int64)(unsafe.Add(a, uint32(aV)))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = re
	qL = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = qL
	goto bY
bZ:
	kM = h
	goto b6
b0:
	m.StepsLeft = d - 1
	Fn9834(m, kJ)
	a = m.M
	d = m.StepsLeft
	goto b1
b2:
	m.StepsLeft = d - 1
	Fn9834(m, kK)
	a = m.M
	d = m.StepsLeft
	goto b3
b4:
	m.StepsLeft = d - 1
	Fn9834(m, kL)
	a = m.M
	d = m.StepsLeft
	goto b5
b7:
	m.G0 = fp + 160
	m.StepsLeft = d
	return fq
}
func Fn1180(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var F, e0, e1, e2, e3, e4, aG, e5, e6, e7, e8, e9, aH, a8, a9, ba int32
	var bb, fa, fb, fc, fd, fe, ff, fg, fh, cV, fi, fj, fk, fl, fm, p int32
	var fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, u, cW, k int32
	var O, bS, b, X, Y, bT, bc, G, bd, cX, fA, fB, fC, fD, fE, fF int32
	var fG, Z, fH, fI, cY, fJ, be, i, fK, cZ, fL, fM, d, fN, c0, fO int32
	var bf, bg, fP, fQ, c1, fR, fS, c2, fT, c3, c4, f, fU, bU, fV, fW int32
	var fX, fY, c5, c6, H, aI, fZ, P, f0, aa, j, f1, f2, f3, f4, bh int32
	var f5, bi, f6, R, bj, f7, aJ, c7, f8, bV, c8, I, f9, c9, aK, ga int32
	var da, bW, db, aL, gb, aM, gc, bk, dc, dd, bX, gd, bl, bm, ap, aN int32
	var ge, gf, gg, de, df, bn, gh, gi, bY, dg, aq, dh, di, bo, bp, bZ int32
	var aO, b0, b1, bq, J, dj, dk, dl, b2, gj, gk, br, dm, dn, b3, bs int32
	var do, gl, bt, dp, B, bu, bv, dq, gm, dr, gn, gp, gq, ds, bw, K int32
	var gr, gs, dt, b4, du, aP, dv, b5, dw, aQ, dx, b6, dy, aR, dz, b7 int32
	var dA, bx, dB, b8, dC, by, dD, b9, dE, bz, dF, ca, dG, bA, dH, dI int32
	var cb, cc, aS, cd, ce, cf, bB, v, dJ, dK, dL, dM, gt, gu, bC, dN int32
	var dO, cg, aT, gv, bD, dP, ch, dQ, ab, S, bE, bF, bG, ci, gw, cj int32
	var gx, gy, gz, gA, gB, dR, dS, gC, bH, gD, gE, gF, g, ck, dT, gG int32
	var cl, dU, gH, gI, cm, aU, dV, gJ, cn, dW, gK, gL, co, aV, dX, gM int32
	var cp, dY, gN, gO, cq, aW, dZ, gP, cr, d0, gQ, gR, cs, aX, d1, gS int32
	var ct, d2, gT, gU, cu, aY, d3, d4, gV, cv, d5, gW, gX, aZ, d6, d7 int32
	var d8, gY, cw, d9, gZ, ac, ea, g0, g1, g2, g3, cx, a0, eb, ar, cy int32
	var g4, ad, Q, g5, cz, g6, g7, g8, g9, ec, a1, a2, ae, af, ag, ah int32
	var o, w, q, x, y, ed, ha, l, bI, cA, ai, z, as, at, hb, hc int32
	var hd, r, he, hf, hg, hh, hi, ee, ef, bJ, a3, hj, hk, hl, T, aj int32
	var eg, hm, ak, bK, cB, eh, ei, hn, ho, hp, ej, a4, hq, U, ek, hr int32
	var el, hs, ht, hu, cC, C, L, V, hv, hw, cD, hx, em, en, cE, hy int32
	var eo, cF, hz, ep, eq, cG, hA, bL, N, hB, hC, hD, A, D, E, er int32
	var hE, n, a5, cH, au, cI, bM, hF, hG, hH, s, hI, hJ, hK, hL, hM int32
	var cJ, cK, av, a6, cL, hN, hO, hP, al, am, an, es, hQ, bN, et, eu int32
	var ev, ew, hR, hS, hT, ex, ey, hU, W, bO, bP, bQ, cM, hV, cN, hW int32
	var hX, hY, hZ, h0, ez, eA, h1, bR, h2, h3, h4, h, eB, cO, ao, eC int32
	var eD, h5, eE, h6, cP, eF, h7, eG, h8, cQ, eH, h9, eI, ia, cR, eJ int32
	var ib, eK, ic, eL, cS, id, eM, ie, eN, cT, ig, eO, ih, eP, cU, ii int32
	var eQ, e, ij, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, ik, il, im int32
	var in, io, ip, t, iq, ir, is, eR, eS, eT, eU, eV, eW, it, eX, iu int32
	var iv, iw, ix, iy, iz, iA, a7, iB, iC, iD int32
	var eY, eZ int64
	F = 0
	e0 = m.G1
	if e0 == 2 {
		goto r
	}
	aH = l0
	a8 = l1
	a9 = l2
	ba = l3
	bb = l4
s:
	fa = m.G1
	fb = m.G1
	if fb == 2 {
		goto t
	}
	cV = 0
u:
	if base.B2i32(fa == 0)|base.B2i32(cV == 0) != 0 {
		goto v
	}
	eX = aH
w:
	iu = m.G1
	if iu == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 20
	e4 = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(e4)))
	e5 = *(*int32)(unsafe.Add(a, uint32(aG)))
	e6 = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	e8 = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	e9 = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	aH = e5
	a8 = e6
	a9 = e7
	ba = e8
	bb = e9
	goto s
y:
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = 0
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz + 4
	iA = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = eR
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = eS
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = eT
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = eU
	*(*int32)(unsafe.Add(a, uint32(a7)+16)) = eV
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD + 20
	m.StepsLeft = c
	return 0
t:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 4
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	cV = fh
	goto u
v:
	fi = m.G1
	if fi == 2 {
		goto z
	}
	u = a9
	cW = F
	k = bb
	O = a8
	bS = F
	b = ba
	X = F
	Y = aH
	bT = F
	bc = F
	G = F
	bd = F
	cX = F
A:
	fA = m.G1
	if fA == 2 {
		goto B
	}
	Z = F
C:
	fH = m.G1
	if fH == 0 {
		goto D
	}
	be = cW
	i = cX
E:
	fK = m.G1
	cZ = 0
	if base.B2i32(fK == cZ)|base.B2i32(Z == cZ) != 0 {
		goto F
	}
	d = bT
G:
	fN = m.G1
	if fN == 0 {
		goto H
	}
	bf = be
	bg = bS
I:
	fP = m.G1
	if fP|bf == 0 {
		goto J
	}
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(Z == 1) != 0 {
		goto K
	}
	c3 = bg
L:
	c4 = bf
	f = c3
M:
	fU = m.G1
	if fU != 0 {
		goto N
	}
	bU = base.B2i32(125152 < uint32(d-65))
O:
	fV = m.G1
	if fV == 0 {
		goto P
	}
	l = bU
	bI = O
	cA = X
	ai = Y
	z = bc
	as = G
	at = bd
Q:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(Z == 2) != 0 {
		goto R
	}
	r = bI
S:
	he = m.G1
	hf = m.G1
	if hf != 0 {
		goto T
	}
	if 125152 < uint32(r-65) {
		T = r
		aj = as
		goto g
	}
	hg = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(r)>>13)&524286)+uint32(_consts[9]))))
	hh = int32(*(*uint16)(unsafe.Add(a, uint32(r&127<<1)+uint32(_consts[10]))))
	hi = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(r)>>6)&254)+uint32(_consts[9]))))
	ee = hg + (hh + hi)
	if 3205 < uint32(ee) {
		T = r
		aj = as
		goto g
	}
	ef = int32(*(*int16)(unsafe.Add(a, uint32(ee<<1)+uint32(_consts[11]))))
	if ef < 0 {
		T = r
		aj = as
		goto g
	}
	bJ = ef * 20
	a3 = bJ + 18532436
	if a3 == 0 {
		T = r
		aj = a3
		goto g
	}
	hj = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[12])))
	if hj != r {
		T = r
		aj = a3
		goto g
	}
	hk = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[13])))
	if hk&7 != 1 {
		T = r
		aj = a3
		goto g
	}
	hl = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[14])))
	T = hl
	aj = a3
g:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = T
	eg = *(*int32)(unsafe.Add(a, uint32(k+8)))
	hm = *(*int32)(unsafe.Add(a, uint32(k+12)))
	ak = T
	bK = eg
	cB = aj
	eh = base.B2i32(eg == hm)
U:
	if eh != 0 {
		goto V
	}
	ei = 1
W:
	if ei != 0 {
		goto X
	}
	a4 = bK
Y:
	hq = m.G1
	if hq == 0 {
		goto Z
	}
	n = l
	a5 = ak
	cH = f
	au = ai
	cI = d
	bM = cB
aa:
	hF = m.G1
	if base.B2i32(hF == 0)|base.B2i32(Z == 4) != 0 {
		goto ab
	}
	s = cH
ac:
	hI = m.G1
	hJ = m.G1
	if hJ != 0 {
		goto ad
	}
	if 125152 < uint32(s-65) {
		al = s
		am = au
		an = z
		goto h
	}
	hK = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(s)>>13)&524286)+uint32(_consts[9]))))
	hL = int32(*(*uint16)(unsafe.Add(a, uint32(s&127<<1)+uint32(_consts[10]))))
	hM = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(s)>>6)&254)+uint32(_consts[9]))))
	cJ = hK + (hL + hM)
	if 3205 < uint32(cJ) {
		al = s
		am = cJ
		an = z
		goto h
	}
	cK = int32(*(*int16)(unsafe.Add(a, uint32(cJ<<1)+uint32(_consts[11]))))
	if cK < 0 {
		al = s
		am = cK
		an = z
		goto h
	}
	av = cK * 20
	a6 = av + 18532436
	if a6 == 0 {
		al = s
		am = av
		an = a6
		goto h
	}
	cL = av + 18532432
	hN = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[12])))
	if s != hN {
		al = s
		am = cL
		an = a6
		goto h
	}
	hO = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[13])))
	if hO&7 != 1 {
		al = s
		am = cL
		an = a6
		goto h
	}
	hP = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[14])))
	al = hP
	am = cL
	an = a6
h:
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = al
	es = *(*int32)(unsafe.Add(a, uint32(k+8)))
	hQ = *(*int32)(unsafe.Add(a, uint32(k+12)))
	bN = es
	et = am
	eu = an
	ev = base.B2i32(es == hQ)
ae:
	if ev != 0 {
		goto af
	}
	ew = 1
ag:
	if ew != 0 {
		goto ah
	}
	ey = bN
ai:
	hU = m.G1
	if hU == 0 {
		goto aj
	}
	eQ = n
ak:
	e = eQ
a:
	ij = m.G1
	if ij == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	it = m.G1
	if it == 1 {
		goto y
	}
	eX = eW
	goto w
z:
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl - 52
	fm = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(fm)))
	fn = *(*int32)(unsafe.Add(a, uint32(p)))
	fo = *(*int32)(unsafe.Add(a, uint32(p)+8))
	fp = *(*int32)(unsafe.Add(a, uint32(p)+12))
	fq = *(*int32)(unsafe.Add(a, uint32(p)+16))
	fr = *(*int32)(unsafe.Add(a, uint32(p)+24))
	fs = *(*int32)(unsafe.Add(a, uint32(p)+28))
	ft = *(*int32)(unsafe.Add(a, uint32(p)+32))
	fu = *(*int32)(unsafe.Add(a, uint32(p)+36))
	fv = *(*int32)(unsafe.Add(a, uint32(p)+40))
	fw = *(*int32)(unsafe.Add(a, uint32(p)+44))
	fx = *(*int32)(unsafe.Add(a, uint32(p)+48))
	fy = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(p)+20))
	u = fp
	cW = fz
	k = fn
	O = fo
	bS = fr
	b = fq
	X = fs
	Y = fy
	bT = ft
	bc = fu
	G = fv
	bd = fw
	cX = fx
	goto A
i:
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(il))) = aF
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io + 4
	ip = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(t))) = k
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = aw
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = ay
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = az
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = aB
	*(*int32)(unsafe.Add(a, uint32(t)+36)) = aC
	*(*int32)(unsafe.Add(a, uint32(t)+40)) = aD
	*(*int32)(unsafe.Add(a, uint32(t)+44)) = aE
	*(*int32)(unsafe.Add(a, uint32(t)+48)) = i
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is + 52
	eR = aH
	eS = a8
	eT = a9
	eU = ba
	eV = bb
	eW = 0
	goto m
B:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 4
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	Z = fG
	goto C
D:
	fI = m.G0
	cY = fI + -64
	m.G0 = cY
	fJ = *(*int32)(unsafe.Add(a, uint32(k+20)))
	be = fJ
	i = cY
	goto E
F:
	m.StepsLeft = c - 1
	fL = m.T0[be].(func(*base.Module, int32, int32, int32) int32)(m, O, u, k)
	a = m.M
	c = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		aw = be
		ax = O
		ay = bS
		az = X
		aA = Y
		aB = bT
		aC = bc
		aD = G
		aE = bd
		aF = 0
		goto i
	}
	d = fL
	goto G
H:
	c0 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	fO = *(*int32)(unsafe.Add(a, uint32(k+12)))
	bf = base.B2i32(c0 != fO)
	bg = c0
	goto I
J:
	fQ = base.B2i32(uint32(O) < uint32(u))
	if uint32(O) < uint32(u) {
		goto am
	}
	c1 = 0
an:
	c4 = fQ
	f = c1
	goto M
am:
	c1 = bg
	goto an
K:
	m.StepsLeft = c - 1
	fS = Fn7071(m, O, u, k)
	a = m.M
	c = m.StepsLeft
	c2 = 1
	fT = m.G1
	if fT == c2 {
		aw = bf
		ax = O
		ay = bg
		az = X
		aA = Y
		aB = d
		aC = bc
		aD = G
		aE = bd
		aF = c2
		goto i
	}
	c3 = fS
	goto L
N:
	bU = c4
	goto O
P:
	if bU != 0 {
		ac = X
		goto j
	}
	fW = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>13)&524286)+uint32(_consts[9]))))
	fX = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>6)&254)+uint32(_consts[9]))))
	fY = int32(*(*uint16)(unsafe.Add(a, uint32(d&127<<1)+uint32(_consts[10]))))
	c5 = fW + (fX + fY)
	if 3205 < uint32(c5) {
		ac = X
		goto j
	}
	c6 = int32(*(*int16)(unsafe.Add(a, uint32(c5<<1)+uint32(_consts[11]))))
	if c6 < 0 {
		ac = X
		goto j
	}
	H = c6 * 20
	aI = H + 18532436
	if aI == 0 {
		ac = aI
		goto j
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[12])))
	if d != fZ {
		ac = aI
		goto j
	}
	P = 1
	f0 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[13])))
	aa = f0 & 7
	if aa == P {
		goto ao
	}
	bX = 0
	gd = base.B2i32(Y&1073741824 == bX)
	if Y&1073741824 == bX {
		ae = bX
		af = aI
		ag = aa
		ah = gd
		goto f
	}
	bl = 0
	bm = i + 16
ap:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(bl+(H+18532440))))
	*(*int32)(unsafe.Add(a, uint32(bm))) = ap
	aN = 1
	if 125154 < uint32(ap-97) {
		aq = aN
		goto k
	}
	ge = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(ap)>>13)&524286)+uint32(_consts[5]))))
	gf = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(ap)>>6)&254)+uint32(_consts[7]))))
	gg = int32(*(*uint16)(unsafe.Add(a, uint32(ap&127<<1)+uint32(_consts[6]))))
	de = ge + (gf + gg)
	if 2901 < uint32(de) {
		aq = aN
		goto k
	}
	df = int32(*(*int16)(unsafe.Add(a, uint32(de<<1)+uint32(_consts[8]))))
	if df < 0 {
		aq = aN
		goto k
	}
	bn = df * 20
	if bn+18105748 == 0 {
		aq = aN
		goto k
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[15])))
	if gh != ap {
		aq = aN
		goto k
	}
	gi = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[16])))
	bY = gi & 7
	if bY == 0 {
		goto n
	}
	dg = bY << 2
	if dg == 0 {
		goto n
	}
	base.MemoryCopy(m, bm+4, bn+18105752, dg)
n:
	aq = bY + 1
k:
	dh = 4
	*(*int32)(unsafe.Add(a, uint32(i+dh+bl))) = aq
	di = bl + dh
	if aa<<2 != di {
		bl = di
		bm = bm + 16
		goto ap
	}
	bo = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aa != 2 {
		goto aq
	}
	if bo <= 0 {
		goto ar
	}
	bp = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bZ = 0
	aO = bZ
	b0 = bZ
as:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if bp <= 0 {
		bt = aO
		goto o
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(i+16+b0<<2)))
	if bp != 1 {
		goto at
	}
	dn = 0
	b3 = aO
au:
	bs = b + b3*20
	*(*int32)(unsafe.Add(a, uint32(bs))) = f
	*(*int32)(unsafe.Add(a, uint32(bs+8))) = b1
	do = 2
	*(*int32)(unsafe.Add(a, uint32(bs+4))) = do
	gl = *(*int32)(unsafe.Add(a, uint32(i+32+dn<<(uint(do)%32))))
	*(*int32)(unsafe.Add(a, uint32(bs+12))) = gl
	bt = b3 + 1
o:
	dp = b0 + 1
	if bo != dp {
		aO = bt
		b0 = dp
		goto as
	}
	B = bt
av:
	bu = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[14])))
	if 7963 < uint32(bu-97) {
		e = B
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[17])))
	if 7963 < uint32(bv-97) {
		e = B
		goto a
	}
	dq = 7
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bu)>>(uint(dq)%32)))+uint32(_consts[18]))))
	dr = 127
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(bu&dr)+uint32(_consts[18]))))
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bv)>>(uint(dq)%32)))+uint32(_consts[18]))))
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(bv&dr)+uint32(_consts[18]))))
	ds = gm + (gn + (gp + gq)) + 3
	if 78 < uint32(ds) {
		e = B
		goto a
	}
	bw = int32(*(*int16)(unsafe.Add(a, uint32(ds<<1)+uint32(_consts[19]))))
	if bw < 0 {
		e = B
		goto a
	}
	K = bw * 24
	gr = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[20])))
	if gr != bu {
		e = B
		goto a
	}
	if K+18135168 == -8 {
		e = B
		goto a
	}
	gs = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[21])))
	if bv != gs {
		e = B
		goto a
	}
	eY = base.I64_extend_i32_u(bw) & 65535
	dt = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[22])))
	if dt != d {
		goto aw
	}
	aP = B
ax:
	if int64(1)<<(uint(eY)%64)&540431957423390527 != 0 {
		e = aP
		goto a
	}
	dv = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[23])))
	if dv != d {
		goto ay
	}
	aQ = aP
az:
	if int64(1)<<(uint(eY)%64)&36028794880032896 != 0 {
		e = aQ
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[24])))
	if dx != d {
		goto aA
	}
	aR = aQ
aB:
	if bw == 6 {
		e = aR
		goto a
	}
	dz = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[25])))
	if dz != d {
		goto aC
	}
	bx = aR
aD:
	dB = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[26])))
	if dB != d {
		goto aE
	}
	by = bx
aF:
	dD = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[27])))
	if dD != d {
		goto aG
	}
	bz = by
aH:
	dF = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[28])))
	if d == dF {
		e = bz
		goto a
	}
	ca = b + bz*20
	*(*int32)(unsafe.Add(a, uint32(ca))) = f
	*(*int32)(unsafe.Add(a, uint32(ca+8))) = dF
	dG = 1
	*(*int32)(unsafe.Add(a, uint32(ca+4))) = dG
	e = bz + dG
	goto a
b:
	if Y&1073741824 == 0 {
		e = o
		goto a
	}
	ed = O + f
	if uint32(u) <= uint32(ed) {
		e = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = q
	ha = *(*int32)(unsafe.Add(a, uint32(k+20)))
	l = o
	bI = ha
	cA = w
	ai = ed
	z = q
	as = x
	at = y
	goto Q
f:
	o = ae
	w = af
	q = d
	x = ag
	y = ah
	goto b
j:
	ea = 0
	g0 = base.B2i32(125154 < uint32(d-97))
	if 125154 < uint32(d-97) {
		ae = ea
		af = ac
		ag = G
		ah = g0
		goto f
	}
	g1 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>13)&524286)+uint32(_consts[5]))))
	g2 = int32(*(*uint16)(unsafe.Add(a, uint32(d&127<<1)+uint32(_consts[6]))))
	g3 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>6)&254)+uint32(_consts[7]))))
	cx = g1 + (g2 + g3)
	a0 = base.B2i32(2901 < uint32(cx))
	if 2901 < uint32(cx) {
		ae = ea
		af = ac
		ag = G
		ah = a0
		goto f
	}
	eb = int32(*(*int16)(unsafe.Add(a, uint32(cx<<1)+uint32(_consts[8]))))
	if eb < 0 {
		a1 = ac
		a2 = a0
		goto l
	}
	ar = eb * 20
	cy = ar + 18105748
	if cy == 0 {
		a1 = cy
		a2 = a0
		goto l
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[15])))
	if d != g4 {
		a1 = cy
		a2 = a0
		goto l
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[16])))
	if ad&4 != 0 {
		a1 = ad
		a2 = a0
		goto l
	}
	Q = ad & 3
	g5 = base.B2i32(Q == 0)
	if Q == 0 {
		a1 = ad
		a2 = g5
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	cz = 1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = cz
	g6 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b+8))) = g6
	g7 = base.B2i32(Q == cz)
	if Q == cz {
		ae = Q
		af = ad
		ag = G
		ah = g7
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 1
	*(*int32)(unsafe.Add(a, uint32(b+20))) = f
	g8 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b+28))) = g8
	g9 = base.B2i32(Q == 2)
	if Q == 2 {
		ae = Q
		af = ad
		ag = G
		ah = g9
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+44))) = 1
	*(*int32)(unsafe.Add(a, uint32(b+40))) = f
	ec = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ec
	ae = Q
	af = ad
	ag = G
	ah = ec
	goto f
ao:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	*(*int32)(unsafe.Add(a, uint32(b+4))) = 1
	j = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b+8))) = j
	f1 = base.B2i32(125154 < uint32(j-97))
	if 125154 < uint32(j-97) {
		o = P
		w = aI
		q = j
		x = aa
		y = f1
		goto b
	}
	f2 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(j)>>13)&524286)+uint32(_consts[5]))))
	f3 = int32(*(*uint16)(unsafe.Add(a, uint32(j&127<<1)+uint32(_consts[6]))))
	f4 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(j)>>6)&254)+uint32(_consts[7]))))
	bh = f2 + (f3 + f4)
	f5 = base.B2i32(2901 < uint32(bh))
	if 2901 < uint32(bh) {
		o = P
		w = bh
		q = j
		x = aa
		y = f5
		goto b
	}
	bi = int32(*(*int16)(unsafe.Add(a, uint32(bh<<1)+uint32(_consts[8]))))
	f6 = base.B2i32(bi < 0)
	if bi < 0 {
		o = P
		w = bi
		q = j
		x = aa
		y = f6
		goto b
	}
	R = bi * 20
	bj = R + 18105748
	f7 = base.B2i32(bj == 0)
	if bj == 0 {
		o = P
		w = R
		q = j
		x = bj
		y = f7
		goto b
	}
	aJ = R + 18105744
	c7 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[15])))
	f8 = base.B2i32(j != c7)
	if j != c7 {
		o = P
		w = aJ
		q = j
		x = bj
		y = f8
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[16])))
	c8 = bV & 4
	if c8 != 0 {
		o = P
		w = aJ
		q = j
		x = bV
		y = c8
		goto b
	}
	I = bV & 3
	f9 = base.B2i32(I == 0)
	if I == 0 {
		o = P
		w = aJ
		q = j
		x = I
		y = f9
		goto b
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[29])))
	if d != c9 {
		goto aI
	}
	aK = P
aJ:
	ga = base.B2i32(I == 1)
	if I == 1 {
		o = aK
		w = aJ
		q = j
		x = I
		y = ga
		goto b
	}
	da = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[30])))
	if d != da {
		goto aK
	}
	aL = aK
aL:
	gb = base.B2i32(I == 2)
	if I == 2 {
		o = aL
		w = aJ
		q = j
		x = I
		y = gb
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[31])))
	gc = base.B2i32(d == aM)
	if d == aM {
		o = aL
		w = aM
		q = j
		x = I
		y = gc
		goto b
	}
	bk = aL*20 + b
	*(*int32)(unsafe.Add(a, uint32(bk))) = f
	*(*int32)(unsafe.Add(a, uint32(bk+8))) = aM
	dc = bk + 4
	dd = 1
	*(*int32)(unsafe.Add(a, uint32(dc))) = dd
	o = aL + dd
	w = aM
	q = j
	x = bk
	y = dc
	goto b
aI:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = c9
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 1
	*(*int32)(unsafe.Add(a, uint32(b+20))) = f
	aK = 2
	goto aJ
aK:
	bW = aK*20 + b
	*(*int32)(unsafe.Add(a, uint32(bW))) = f
	*(*int32)(unsafe.Add(a, uint32(bW+8))) = da
	db = 1
	*(*int32)(unsafe.Add(a, uint32(bW+4))) = db
	aL = aK + db
	goto aL
p:
	S = 0
	bE = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[14])))
	if 867 < uint32(bE-102) {
		g = S
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[17])))
	if 867 < uint32(bF-102) {
		g = S
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[32])))
	if 867 < uint32(bG-102) {
		g = S
		goto d
	}
	ci = 7
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(ci)%32)))+uint32(_consts[33]))))
	cj = 127
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(bE&cj)+uint32(_consts[33]))))
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bF)>>(uint(ci)%32)))+uint32(_consts[33]))))
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(bF&cj)+uint32(_consts[33]))))
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(bG&cj)+uint32(_consts[33]))))
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bG)>>(uint(ci)%32)))+uint32(_consts[33]))))
	dR = gw + (gx + (gy + (gz + (gA + gB))))
	if 25 < uint32(dR) {
		g = S
		goto d
	}
	dS = dR + 21
	if int64(1)<<(uint(base.I64_extend_i32_u(dS))%64)&106102737862656 == 0 {
		g = S
		goto d
	}
	gC = int32(*(*int16)(unsafe.Add(a, uint32(dS<<1)+uint32(_consts[34]))))
	bH = gC * 28
	gD = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[35])))
	if bE != gD {
		g = S
		goto d
	}
	gE = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[36])))
	if bF != gE {
		g = S
		goto d
	}
	gF = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[37])))
	if bG != gF {
		g = S
		goto d
	}
	g = bH + 18136604
d:
	if g == 0 {
		e = ab
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(g)))
	if ck&4 != 0 {
		e = ab
		goto a
	}
	if ck&3 == 0 {
		e = ab
		goto a
	}
	dT = g + 4
	gG = *(*int32)(unsafe.Add(a, uint32(dT)))
	if gG != d {
		goto aM
	}
	cm = ck
	aU = ab
aN:
	if cm&6 == 0 {
		e = aU
		goto a
	}
	dV = g + 8
	gJ = *(*int32)(unsafe.Add(a, uint32(dV)))
	if gJ != d {
		goto aO
	}
	co = cm
	aV = aU
aP:
	if uint32(co&7) < 3 {
		e = aV
		goto a
	}
	dX = g + 12
	gM = *(*int32)(unsafe.Add(a, uint32(dX)))
	if gM != d {
		goto aQ
	}
	cq = co
	aW = aV
aR:
	if cq&4 == 0 {
		e = aW
		goto a
	}
	dZ = g + 16
	gP = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if gP != d {
		goto aS
	}
	cs = cq
	aX = aW
aT:
	if uint32(cs&7) < 5 {
		e = aX
		goto a
	}
	d1 = g + 20
	gS = *(*int32)(unsafe.Add(a, uint32(d1)))
	if gS != d {
		goto aU
	}
	cu = cs
	aY = aX
aV:
	d3 = 6
	if cu&d3 != d3 {
		e = aY
		goto a
	}
	d4 = g + 24
	gV = *(*int32)(unsafe.Add(a, uint32(d4)))
	if gV != d {
		goto aW
	}
	aZ = aY
	d6 = cu
aX:
	d7 = 7
	if d6&d7 != d7 {
		e = aZ
		goto a
	}
	d8 = g + 28
	gY = *(*int32)(unsafe.Add(a, uint32(d8)))
	if d == gY {
		e = aZ
		goto a
	}
	cw = b + aZ*20
	*(*int32)(unsafe.Add(a, uint32(cw))) = f
	d9 = 1
	*(*int32)(unsafe.Add(a, uint32(cw+4))) = d9
	gZ = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(cw+8))) = gZ
	e = aZ + d9
	goto a
aY:
	bA = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dH = 0
	dI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cb = dH
	cc = F
aZ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if 0 < dI {
		goto a0
	}
	ch = cb
a1:
	dQ = cc + 1
	if dQ != bo {
		cb = ch
		cc = dQ
		goto aZ
	}
	ab = ch
	goto p
aq:
	if 0 < bo {
		goto aY
	}
	ab = 0
	goto p
ar:
	B = 0
	goto av
at:
	bq = i + 36
	J = b + aO*20
	dj = 0
a2:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = f
	dk = 8
	*(*int32)(unsafe.Add(a, uint32(J+dk))) = b1
	dl = 4
	b2 = 2
	*(*int32)(unsafe.Add(a, uint32(J+dl))) = b2
	*(*int32)(unsafe.Add(a, uint32(J+28))) = b1
	*(*int32)(unsafe.Add(a, uint32(J+24))) = b2
	*(*int32)(unsafe.Add(a, uint32(J+20))) = f
	gj = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(J+32))) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(bq-dl)))
	*(*int32)(unsafe.Add(a, uint32(J+12))) = gk
	br = dj - b2
	if bZ-bp&2147483646 != br {
		bq = bq + dk
		J = J + 40
		dj = br
		goto a2
	}
	dm = aO - br
	if bp&1 == 0 {
		bt = dm
		goto o
	}
	dn = 0 - br
	b3 = dm
	goto au
aw:
	b4 = b + B*20
	*(*int32)(unsafe.Add(a, uint32(b4))) = f
	*(*int32)(unsafe.Add(a, uint32(b4+8))) = dt
	du = 1
	*(*int32)(unsafe.Add(a, uint32(b4+4))) = du
	aP = B + du
	goto ax
ay:
	b5 = b + aP*20
	*(*int32)(unsafe.Add(a, uint32(b5))) = f
	*(*int32)(unsafe.Add(a, uint32(b5+8))) = dv
	dw = 1
	*(*int32)(unsafe.Add(a, uint32(b5+4))) = dw
	aQ = aP + dw
	goto az
aA:
	b6 = b + aQ*20
	*(*int32)(unsafe.Add(a, uint32(b6))) = f
	*(*int32)(unsafe.Add(a, uint32(b6+8))) = dx
	dy = 1
	*(*int32)(unsafe.Add(a, uint32(b6+4))) = dy
	aR = aQ + dy
	goto aB
aC:
	b7 = b + aR*20
	*(*int32)(unsafe.Add(a, uint32(b7))) = f
	*(*int32)(unsafe.Add(a, uint32(b7+8))) = dz
	dA = 1
	*(*int32)(unsafe.Add(a, uint32(b7+4))) = dA
	bx = aR + dA
	goto aD
aE:
	b8 = b + bx*20
	*(*int32)(unsafe.Add(a, uint32(b8))) = f
	*(*int32)(unsafe.Add(a, uint32(b8+8))) = dB
	dC = 1
	*(*int32)(unsafe.Add(a, uint32(b8+4))) = dC
	by = bx + dC
	goto aF
aG:
	b9 = b + by*20
	*(*int32)(unsafe.Add(a, uint32(b9))) = f
	*(*int32)(unsafe.Add(a, uint32(b9+8))) = dD
	dE = 1
	*(*int32)(unsafe.Add(a, uint32(b9+4))) = dE
	bz = by + dE
	goto aH
a0:
	aS = cb
	cd = 0
a3:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if bA <= 0 {
		bD = aS
		goto q
	}
	ce = *(*int32)(unsafe.Add(a, uint32(i+32+cd<<2)))
	cf = *(*int32)(unsafe.Add(a, uint32(i+16+cc<<2)))
	if bA != 1 {
		goto a4
	}
	dO = 0
	cg = aS
a5:
	aT = b + cg*20
	*(*int32)(unsafe.Add(a, uint32(aT))) = f
	*(*int32)(unsafe.Add(a, uint32(aT+12))) = ce
	*(*int32)(unsafe.Add(a, uint32(aT+8))) = cf
	*(*int32)(unsafe.Add(a, uint32(aT+4))) = 3
	gv = *(*int32)(unsafe.Add(a, uint32(i+48+dO<<2)))
	*(*int32)(unsafe.Add(a, uint32(aT+16))) = gv
	bD = cg + 1
q:
	dP = cd + 1
	if dI != dP {
		aS = bD
		cd = dP
		goto a3
	}
	ch = bD
	goto a1
a4:
	bB = i + 52
	v = b + aS*20
	dJ = 0
a6:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = f
	*(*int32)(unsafe.Add(a, uint32(v+12))) = ce
	dK = 8
	*(*int32)(unsafe.Add(a, uint32(v+dK))) = cf
	dL = 4
	dM = 3
	*(*int32)(unsafe.Add(a, uint32(v+dL))) = dM
	*(*int32)(unsafe.Add(a, uint32(v+32))) = ce
	*(*int32)(unsafe.Add(a, uint32(v+28))) = cf
	*(*int32)(unsafe.Add(a, uint32(v+24))) = dM
	*(*int32)(unsafe.Add(a, uint32(v+20))) = f
	gt = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(v+36))) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(bB-dL)))
	*(*int32)(unsafe.Add(a, uint32(v+16))) = gu
	bC = dJ - 2
	if bC != dH-bA&2147483646 {
		bB = bB + dK
		v = v + 40
		dJ = bC
		goto a6
	}
	dN = aS - bC
	if bA&1 == 0 {
		bD = dN
		goto q
	}
	dO = 0 - bC
	cg = dN
	goto a5
aM:
	cl = b + ab*20
	*(*int32)(unsafe.Add(a, uint32(cl))) = f
	dU = 1
	*(*int32)(unsafe.Add(a, uint32(cl+4))) = dU
	gH = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(cl+8))) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(g)))
	cm = gI
	aU = ab + dU
	goto aN
aO:
	cn = b + aU*20
	*(*int32)(unsafe.Add(a, uint32(cn))) = f
	dW = 1
	*(*int32)(unsafe.Add(a, uint32(cn+4))) = dW
	gK = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(cn+8))) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(g)))
	co = gL
	aV = aU + dW
	goto aP
aQ:
	cp = b + aV*20
	*(*int32)(unsafe.Add(a, uint32(cp))) = f
	dY = 1
	*(*int32)(unsafe.Add(a, uint32(cp+4))) = dY
	gN = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(cp+8))) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(g)))
	cq = gO
	aW = aV + dY
	goto aR
aS:
	cr = b + aW*20
	*(*int32)(unsafe.Add(a, uint32(cr))) = f
	d0 = 1
	*(*int32)(unsafe.Add(a, uint32(cr+4))) = d0
	gQ = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(cr+8))) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(g)))
	cs = gR
	aX = aW + d0
	goto aT
aU:
	ct = b + aX*20
	*(*int32)(unsafe.Add(a, uint32(ct))) = f
	d2 = 1
	*(*int32)(unsafe.Add(a, uint32(ct+4))) = d2
	gT = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(ct+8))) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(g)))
	cu = gU
	aY = aX + d2
	goto aV
aW:
	cv = b + aY*20
	*(*int32)(unsafe.Add(a, uint32(cv))) = f
	d5 = 1
	*(*int32)(unsafe.Add(a, uint32(cv+4))) = d5
	gW = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(cv+8))) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(g)))
	aZ = aY + d5
	d6 = gX
	goto aX
l:
	ae = 0
	af = a1
	ag = G
	ah = a2
	goto f
R:
	m.StepsLeft = c - 1
	hc = m.T0[bI].(func(*base.Module, int32, int32, int32) int32)(m, ai, u, k)
	a = m.M
	c = m.StepsLeft
	hd = m.G1
	if hd == 1 {
		aw = l
		ax = bI
		ay = f
		az = cA
		aA = ai
		aB = d
		aC = z
		aD = as
		aE = at
		aF = 2
		goto i
	}
	r = hc
	goto S
T:
	ak = r
	bK = cA
	cB = as
	eh = at
	goto U
V:
	ei = he
	goto W
X:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(Z == 3) != 0 {
		goto a7
	}
	ej = bK
a8:
	a4 = ej
	goto Y
a7:
	m.StepsLeft = c - 1
	ho = Fn7071(m, ai, u, k)
	a = m.M
	c = m.StepsLeft
	hp = m.G1
	if hp == 1 {
		aw = l
		ax = ak
		ay = f
		az = bK
		aA = ai
		aB = d
		aC = z
		aD = cB
		aE = at
		aF = 3
		goto i
	}
	ej = ho
	goto a8
Z:
	U = f + a4
	if 7963 < uint32(z-97) {
		A = l
		D = f
		E = d
		goto c
	}
	if 7963 < uint32(ak-97) {
		A = l
		D = f
		E = d
		goto c
	}
	ek = 7
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(ek)%32)))+uint32(_consts[18]))))
	el = 127
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(z&el)+uint32(_consts[18]))))
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(ek)%32)))+uint32(_consts[18]))))
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(ak&el)+uint32(_consts[18]))))
	cC = hr + (hs + (ht + hu)) + 3
	if 78 < uint32(cC) {
		A = l
		D = cC
		E = d
		goto c
	}
	C = int32(*(*int16)(unsafe.Add(a, uint32(cC<<1)+uint32(_consts[19]))))
	if C < 0 {
		A = l
		D = C
		E = d
		goto c
	}
	L = C * 24
	V = L + 18135168
	hv = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[20])))
	if z != hv {
		A = l
		D = C
		E = V
		goto c
	}
	if V == -8 {
		A = l
		D = C
		E = V
		goto c
	}
	hw = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[21])))
	if hw != ak {
		A = l
		D = C
		E = V
		goto c
	}
	cD = b + l*20
	*(*int32)(unsafe.Add(a, uint32(cD))) = U
	hx = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(cD+8))) = hx
	em = 1
	*(*int32)(unsafe.Add(a, uint32(cD+4))) = em
	en = l + em
	eZ = int64(1) << (uint(base.I64_extend_i32_u(C)) % 64)
	if eZ&540431957423390527 != 0 {
		goto a9
	}
	cE = b + en*20
	*(*int32)(unsafe.Add(a, uint32(cE))) = U
	hy = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(cE+8))) = hy
	*(*int32)(unsafe.Add(a, uint32(cE+4))) = 1
	eo = l + 2
	if eZ&36028794880032896 != 0 {
		goto ba
	}
	cF = b + eo*20
	*(*int32)(unsafe.Add(a, uint32(cF))) = U
	hz = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(cF+8))) = hz
	*(*int32)(unsafe.Add(a, uint32(cF+4))) = 1
	ep = l + 3
	if C == 6 {
		goto bb
	}
	eq = 20
	cG = b + ep*eq
	*(*int32)(unsafe.Add(a, uint32(cG))) = U
	hA = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(cG+8))) = hA
	bL = 1
	*(*int32)(unsafe.Add(a, uint32(cG+4))) = bL
	N = b + l*eq
	hB = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(N+128))) = hB
	*(*int32)(unsafe.Add(a, uint32(N+124))) = bL
	*(*int32)(unsafe.Add(a, uint32(N+120))) = U
	hC = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(N+108))) = hC
	*(*int32)(unsafe.Add(a, uint32(N+104))) = bL
	*(*int32)(unsafe.Add(a, uint32(N+100))) = U
	hD = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(N+88))) = hD
	*(*int32)(unsafe.Add(a, uint32(N+84))) = bL
	*(*int32)(unsafe.Add(a, uint32(N+80))) = U
	A = l + 7
	D = N
	E = V
c:
	er = a4 + ai
	if uint32(u) <= uint32(er) {
		e = A
		goto a
	}
	hE = *(*int32)(unsafe.Add(a, uint32(k+20)))
	n = A
	a5 = er
	cH = D
	au = hE
	cI = E
	bM = U
	goto aa
a9:
	A = en
	D = C
	E = V
	goto c
ba:
	A = eo
	D = C
	E = V
	goto c
bb:
	A = ep
	D = C
	E = V
	goto c
ab:
	m.StepsLeft = c - 1
	hG = m.T0[au].(func(*base.Module, int32, int32, int32) int32)(m, a5, u, k)
	a = m.M
	c = m.StepsLeft
	hH = m.G1
	if hH == 1 {
		aw = n
		ax = a5
		ay = cH
		az = a4
		aA = au
		aB = cI
		aC = z
		aD = bM
		aE = at
		aF = 4
		goto i
	}
	s = hG
	goto ac
ad:
	bN = s
	et = au
	eu = z
	ev = au
	goto ae
af:
	ew = hI
	goto ag
ah:
	hR = m.G1
	if base.B2i32(hR == 0)|base.B2i32(Z == 5) != 0 {
		goto bc
	}
	ex = bN
bd:
	ey = ex
	goto ai
bc:
	m.StepsLeft = c - 1
	hS = Fn7071(m, a5, u, k)
	a = m.M
	c = m.StepsLeft
	hT = m.G1
	if hT == 1 {
		aw = n
		ax = a5
		ay = bN
		az = a4
		aA = et
		aB = cI
		aC = eu
		aD = bM
		aE = at
		aF = 5
		goto i
	}
	ex = hS
	goto bd
aj:
	W = 0
	bO = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if 867 < uint32(bO-102) {
		h = W
		goto e
	}
	bP = *(*int32)(unsafe.Add(a, uint32(i+20)))
	if 867 < uint32(bP-102) {
		h = W
		goto e
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(i+24)))
	if 867 < uint32(bQ-102) {
		h = W
		goto e
	}
	cM = 7
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bO)>>(uint(cM)%32)))+uint32(_consts[33]))))
	cN = 127
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(bO&cN)+uint32(_consts[33]))))
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bP)>>(uint(cM)%32)))+uint32(_consts[33]))))
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(bP&cN)+uint32(_consts[33]))))
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(bQ&cN)+uint32(_consts[33]))))
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bQ)>>(uint(cM)%32)))+uint32(_consts[33]))))
	ez = hV + (hW + (hX + (hY + (hZ + h0))))
	if 25 < uint32(ez) {
		h = W
		goto e
	}
	eA = ez + 21
	if int64(1)<<(uint(base.I64_extend_i32_u(eA))%64)&106102737862656 == 0 {
		h = W
		goto e
	}
	h1 = int32(*(*int16)(unsafe.Add(a, uint32(eA<<1)+uint32(_consts[34]))))
	bR = h1 * 28
	h2 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[35])))
	if bO != h2 {
		h = W
		goto e
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[36])))
	if bP != h3 {
		h = W
		goto e
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[37])))
	if bQ != h4 {
		h = W
		goto e
	}
	h = bR + 18136604
e:
	if h == 0 {
		e = n
		goto a
	}
	eB = *(*int32)(unsafe.Add(a, uint32(h)))
	if eB&4 != 0 {
		e = n
		goto a
	}
	if eB&3 == 0 {
		e = n
		goto a
	}
	cO = b + n*20
	ao = ey + bM
	*(*int32)(unsafe.Add(a, uint32(cO))) = ao
	eC = 4
	eD = 1
	*(*int32)(unsafe.Add(a, uint32(cO+eC))) = eD
	h5 = *(*int32)(unsafe.Add(a, uint32(h+eC)))
	*(*int32)(unsafe.Add(a, uint32(cO+8))) = h5
	eE = n + eD
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if h6&6 == 0 {
		goto be
	}
	cP = b + eE*20
	*(*int32)(unsafe.Add(a, uint32(cP))) = ao
	*(*int32)(unsafe.Add(a, uint32(cP+4))) = 1
	eF = 8
	h7 = *(*int32)(unsafe.Add(a, uint32(h+eF)))
	*(*int32)(unsafe.Add(a, uint32(cP+eF))) = h7
	eG = n + 2
	h8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(h8&7) < 3 {
		goto bf
	}
	cQ = b + eG*20
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ao
	eH = 4
	*(*int32)(unsafe.Add(a, uint32(cQ+eH))) = 1
	h9 = *(*int32)(unsafe.Add(a, uint32(h+12)))
	*(*int32)(unsafe.Add(a, uint32(cQ+8))) = h9
	eI = n + 3
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ia&eH == 0 {
		goto bg
	}
	cR = b + eI*20
	*(*int32)(unsafe.Add(a, uint32(cR))) = ao
	eJ = 4
	*(*int32)(unsafe.Add(a, uint32(cR+eJ))) = 1
	ib = *(*int32)(unsafe.Add(a, uint32(h+16)))
	*(*int32)(unsafe.Add(a, uint32(cR+8))) = ib
	eK = n + eJ
	ic = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(ic&7) < 5 {
		goto bh
	}
	eL = 20
	cS = b + eK*eL
	*(*int32)(unsafe.Add(a, uint32(cS))) = ao
	*(*int32)(unsafe.Add(a, uint32(cS+4))) = 1
	id = *(*int32)(unsafe.Add(a, uint32(h+eL)))
	*(*int32)(unsafe.Add(a, uint32(cS+8))) = id
	eM = n + 5
	ie = *(*int32)(unsafe.Add(a, uint32(h)))
	eN = 6
	if ie&eN != eN {
		goto bi
	}
	cT = b + eM*20
	*(*int32)(unsafe.Add(a, uint32(cT))) = ao
	*(*int32)(unsafe.Add(a, uint32(cT+4))) = 1
	ig = *(*int32)(unsafe.Add(a, uint32(h+24)))
	*(*int32)(unsafe.Add(a, uint32(cT+8))) = ig
	eO = n + 6
	ih = *(*int32)(unsafe.Add(a, uint32(h)))
	eP = 7
	if ih&eP != eP {
		goto bj
	}
	cU = b + eO*20
	*(*int32)(unsafe.Add(a, uint32(cU))) = ao
	*(*int32)(unsafe.Add(a, uint32(cU+4))) = 1
	ii = *(*int32)(unsafe.Add(a, uint32(h+28)))
	*(*int32)(unsafe.Add(a, uint32(cU+8))) = ii
	eQ = n + 7
	goto ak
be:
	e = eE
	goto a
bf:
	e = eG
	goto a
bg:
	e = eI
	goto a
bh:
	e = eK
	goto a
bi:
	e = eM
	goto a
bj:
	e = eO
	goto a
al:
	m.G0 = i - -64
	eR = aH
	eS = a8
	eT = a9
	eU = ba
	eV = bb
	eW = e
	goto m
x:
	m.StepsLeft = c
	return eX
}
func Fn2000(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, nP, nQ, nR, nS, nT, W, nU, nV, nW, nX, nY, nZ, n0, n1, n2 int32
	var n3, n4, n5, n6, n7, n8, n9, oa, ob, oc, od, oe, of, og, cP, d int32
	var e, f, j, jg, jh, cQ, eC, cR, ji, bo, jj, bp, jk, bq, br, jl int32
	var jm, bs, bt, bu, bv, oh, oi, oj, ok, ol, om, on, h, oo, op, jn int32
	var jo, oq, gQ, jp, jq, jr, js, gR, eD, c, k, ca, g, i, or, eE int32
	var eF, os, jt, ot, ou, bw, bS, ov, eG, ow, cS, cT, ox, oy, eH, oz int32
	var oA, ju, oB, cU, oC, jv, jw, jx, oD, jy, bx, eI, bT, oE, gS, oF int32
	var oG, eJ, bb, be, oH, cV, jz, oI, jA, jB, eK, eL, oJ, oK, oL, gT int32
	var oM, gU, gV, gW, oN, gX, jC, oO, eM, cb, cW, oP, jD, oQ, oR, oS int32
	var gY, oT, gZ, oU, oV, oW, jE, cX, g0, g1, oX, jF, jG, jH, jI, oY int32
	var g2, jJ, jK, oZ, jL, jM, jN, jO, jP, jQ, jR, aG, jS, jT, jU, bf int32
	var cY, jV, cc, jW, R, cd, ce, cf, p, cg, o0, eN, o1, o2, jX, o3 int32
	var eO, o4, o5, jY, o6, g3, jZ, g4, o7, j0, g5, eP, ch, ci, P, n int32
	var o8, j1, j2, eQ, eR, o9, pa, pb, g6, j3, pc, cZ, pd, pe, pf, eS int32
	var pg, j4, c0, ph, j5, pi, j6, pj, j7, j8, j9, c1, eT, by, l, c2 int32
	var U, S, V, Q, pk, g7, pl, pm, eU, aP, aS, pn, c3, ka, po, kb int32
	var kc, g8, eV, pp, pq, pr, g9, ps, ha, eW, pt, hb, kd, pu, eX, cj int32
	var c4, pv, ke, pw, px, py, hc, pz, hd, pA, pB, pC, kf, c5, eY, eZ int32
	var pD, pE, kg, kh, ki, he, pF, pG, kj, kk, e0, hf, bU, bV, o, pH int32
	var pI, kl, c6, pJ, c7, e1, pK, pL, pM, ac, c8, pN, e2, pO, pP, hg int32
	var pQ, pR, e3, aQ, aR, pS, c9, km, pT, kn, ko, hh, e4, pU, pV, pW int32
	var hi, pX, hj, e5, pY, kp, kq, pZ, e6, ck, p0, kr, p1, p2, p3, hk int32
	var p4, hl, p5, p6, p7, ks, da, e7, p8, kt, e8, hm, p9, qa, qb, ku int32
	var kv, hn, qc, qd, e9, aT, aU, qe, db, kw, qf, kx, ky, ho, fa, qg int32
	var qh, qi, hp, qj, hq, fb, qk, kz, kA, ql, fc, cl, qm, kB, qn, qo int32
	var qp, hr, qq, hs, qr, qs, qt, kC, dc, fd, qu, kD, kE, kF, qv, qw int32
	var qx, kG, kH, kI, kJ, kK, cm, qy, fe, kL, kM, kN, kO, kP, kQ, ht int32
	var dd, cn, ad, ae, af, ag, qz, de, ff, qA, qB, qC, aN, fg, qD, df int32
	var qE, qF, qG, dg, qH, kR, hu, qI, qJ, fh, aH, ai, aI, qK, dh, kS int32
	var qL, kT, kU, hv, fi, qM, qN, qO, hw, qP, hx, fj, qQ, kV, kW, qR int32
	var fk, co, qS, kX, qT, qU, qV, hy, qW, hz, qX, qY, qZ, kY, cp, hA int32
	var q0, kZ, k0, fl, fm, q1, q2, q3, q4, q5, q6, q7, q8, fn, q9, ra int32
	var rb, rc, rd, re, rf, k1, rg, di, rh, fo, ri, rj, hB, rk, k2, rl int32
	var rm, rn, ro, rp, rq, k3, rr, rs, rt, ru, rv, rw, rx, hC, hD, ry int32
	var rz, rA, rB, hE, k4, k5, hF, k6, k7, rC, rD, k8, k9, fp, fq, cq int32
	var rE, rF, rG, rH, rI, rJ, rK, rL, fr, rM, rN, rO, rP, rQ, rR, rS int32
	var la, rT, dj, rU, fs, rV, rW, hG, rX, lb, rY, rZ, r0, r1, r2, r3 int32
	var lc, r4, r5, r6, r7, r8, r9, sa, dk, sb, dl, sc, hH, sd, se, sf int32
	var sg, sh, hI, si, sj, sk, bg, ld, le, sl, sm, sn, so, sp, sq, sr int32
	var ft, ss, st, su, fu, cr, sv, lf, lg, lh, li, hJ, hK, sw, lj, sx int32
	var sy, hL, sz, cs, hM, bz, sA, sB, fv, sC, sD, lk, sE, fw, ll, lm int32
	var sF, sG, ln, sH, hN, sI, hO, sJ, sK, sL, lo, lp, sM, hP, hQ, hR int32
	var hS, sN, sO, sP, sQ, sR, sS, hT, sT, sU, sV, dm, sW, fx, sX, dn int32
	var lq, lr, hU, sY, ls, do, fy, fz, Y, fA, ct, bA, dp, aa, bh, ab int32
	var sZ, dq, hV, hW, fB, lt, lu, lv, lw, fC, lx, ly, lz, lA, dr, hX int32
	var lB, lC, lD, fD, lE, ds, s0, hY, hZ, h0, lF, cu, dt, du, dv, lG int32
	var lH, lI, lJ, lK, dw, fE, aX, dx, dy, aj, aJ, s1, lL, lM, dz, fF int32
	var fG, s2, s3, s4, aK, cv, lN, s5, s6, h1, s7, s8, fH, aV, aY, s9 int32
	var dA, lO, ta, lP, lQ, h2, fI, tb, tc, td, h3, te, h4, fJ, tf, lR int32
	var lS, tg, fK, cw, th, lT, ti, tj, tk, h5, tl, h6, tm, tn, to, lU int32
	var dB, fL, tp, lV, lW, lX, tq, h7, tr, lY, fM, dC, bW, ts, cx, tt int32
	var fN, tu, cy, bi, lZ, dD, fO, l5, l6, h8, tv, l7, l8, dE, h9, fP int32
	var tw, fQ, fR, ia, tx, l9, fS, ib, ma, mb, mc, md, me, mf, mg, bX int32
	var bY, bZ, b0, b1, b2, ic, id, b3, dF, bB, b4, bC, ty, tz, tA, dG int32
	var tB, mh, mi, tC, tD, dH, tE, ie, tF, tG, tH, tI, tJ, ig, tK, tL int32
	var tM, bj, mj, mk, tN, tO, tP, tQ, tR, tS, tT, fT, tU, tV, tW, fU int32
	var cz, tX, ml, mm, mn, mo, ih, ii, tY, mp, tZ, t0, ij, t1, cA, ik int32
	var bD, t2, t3, fV, t4, t5, mq, t6, fW, mr, ms, t7, t8, mt, t9, il int32
	var ua, im, ub, uc, ud, mu, mv, ue, in, io, ip, iq, uf, ug, uh, ui int32
	var uj, uk, ir, ul, um, un, dI, uo, fX, up, mw, uq, fY, ur, us, ut int32
	var uu, uv, uw, ux, uy, fZ, uz, uA, uB, uC, uD, uE, uF, mx, uG, dJ int32
	var uH, f0, uI, uJ, is, uK, my, uL, uM, uN, uO, uP, uQ, mz, uR, uS int32
	var uT, uU, uV, uW, uX, mA, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT int32
	var dU, dV, cB, uY, mB, mC, bE, bF, dW, cC, b5, bG, bH, b6, bI, bJ int32
	var bK, bL, bM, uZ, f1, u0, cD, u1, mD, mE, dX, mF, u2, mG, it, f2 int32
	var u3, u4, dY, iu, dZ, f3, u5, iv, mH, iw, ix, iy, iz, u6, T, cE int32
	var aZ, mI, a0, a1, a2, a3, bN, a4, a5, a6, a7, a8, a9, u7, iA, u8 int32
	var u9, va, cF, f4, aW, bc, vb, mJ, mK, iB, mL, mM, f5, f6, vc, vd int32
	var ve, iC, vf, cG, iD, iE, vg, iF, mN, vh, cH, d0, f7, vi, mO, vj int32
	var vk, vl, iG, vm, iH, vn, vo, vp, mP, iI, iJ, d1, vq, vr, mQ, mR int32
	var mS, mT, ba, vs, mU, vt, vu, mV, mW, mX, vv, mY, bd, d2, bk, bl int32
	var vw, mZ, m0, vx, vy, m1, m2, m3, m4, m5, f8, f9, iK, vz, vA, vB int32
	var d3, vC, m6, vD, cI, d4, vE, iL, vF, vG, vH, vI, vJ, iM, vK, vL int32
	var vM, bm, m7, m8, vN, vO, vP, vQ, vR, vS, vT, ga, vU, vV, vW, gb int32
	var cJ, vX, m9, na, nb, nc, iN, iO, vY, nd, vZ, v0, iP, v1, cK, iQ int32
	var bO, v2, v3, gc, v4, v5, ne, v6, gd, nf, ng, v7, v8, nh, v9, iR int32
	var wa, iS, wb, wc, wd, ni, nj, we, iT, iU, iV, iW, wf, wg, wh, wi int32
	var wj, wk, iX, wl, wm, wn, d5, wo, d6, wp, wq, wr, ws, wt, wu, wv int32
	var ww, ge, wx, wy, wz, wA, wB, wC, wD, nk, wE, d7, wF, gf, wG, wH int32
	var iY, wI, nl, wJ, wK, wL, wM, wN, wO, nm, wP, wQ, wR, wS, wT, wU int32
	var wV, d8, nn, wW, wX, wY, no, np, nq, b7, cL, b8, wZ, w0, nr, ns int32
	var nt, gg, d9, w1, w2, w3, ea, w4, w5, w6, gh, w7, iZ, w8, w9, xa int32
	var xb, xc, i0, xd, xe, xf, bn, nu, nv, xg, xh, xi, xj, xk, xl, xm int32
	var gi, xn, xo, xp, gj, cM, xq, nw, nx, ny, nz, i1, i2, xr, nA, xs int32
	var xt, i3, xu, cN, i4, bP, xv, xw, gk, xx, xy, nB, xz, gl, nC, nD int32
	var xA, xB, nE, xC, i5, xD, i6, xE, xF, xG, nF, nG, xH, i7, i8, i9 int32
	var ja, xI, xJ, xK, xL, xM, xN, jb, xO, xP, xQ, eb, xR, ec, xS, gm int32
	var xT, xU, gn, xV, xW, xX, xY, xZ, x0, x1, x2, gp, x3, x4, x5, x6 int32
	var x7, x8, x9, nH, ya, ed, yb, gq, yc, yd, jc, ye, nI, yf, yg, yh int32
	var yi, yj, yk, nJ, yl, ym, yn, yo, yp, yq, yr, gr, ys, yt, jd, nK int32
	var yu, yv, je, gs, gt, gu, gv, gw, gx, gy, gz, gA, cO, gB, gC, gD int32
	var gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, yw, nL, nM, aO, ak, al int32
	var aL, am, an, ao, ap, aq, ar, ah, as, at, aM, au, av, aw, ax, ay int32
	var az, aA, aB, aC, aD, yx, ee, yy, ef, nN, yz, nO, gO, yA, yB, eg int32
	var eh, ei, ej, ek, bQ, el, em, en, eo, ep, bR, eq, er, es, b9, et int32
	var eu, ev, ew, ex, ey, ez, eA, yC, eB, yD, gP, yE, yF, jf, yG, yH int32
	var aE, aF, yI, q, r, s, t, u, v, w, x, y, z, A, B, C int32
	var D, E, F, G, H, I, J, K, L, N, O, yJ, yK, yL, yM, yN int32
	var yO, X, yP, yQ, yR int32
	_ = s0
	Z = 0
	nP = m.G1
	if nP == 2 {
		goto W
	}
	cP = l0
	d = l1
	e = l2
	f = l3
	j = l4
	jg = Z
	jh = Z
	cQ = Z
	eC = Z
	cR = Z
	ji = Z
	bo = Z
	jj = Z
	bp = Z
	jk = Z
	bq = Z
	br = Z
	jl = Z
	jm = Z
	bs = Z
	bt = Z
	bu = Z
	bv = Z
X:
	oh = m.G1
	if oh == 2 {
		goto Y
	}
	h = Z
Z:
	oo = m.G1
	if oo == 0 {
		goto aa
	}
	gR = jg
	eD = jh
	c = ji
	k = jj
	ca = jk
	g = jl
	i = jm
ab:
	or = m.G1
	if or == 0 {
		goto ac
	}
	eE = cP
	eF = gR
ad:
	os = m.G1
	jt = 0
	if base.B2i32(os == jt)|base.B2i32(h == jt) != 0 {
		goto ae
	}
af:
	ou = m.G1
	if ou == 0 {
		aE = eF
		aF = c
		goto b
	}
	bw = eE
	bS = eF
ag:
	ov = m.G1
	if ov != 0 {
		goto ah
	}
	eG = base.B2i32(k == 0)
ai:
	ow = m.G1
	if ow == 0 {
		goto aj
	}
	cS = eG
	cT = eC
ak:
	ox = m.G1
	if ox == 0 {
		goto al
	}
	eH = cS
am:
	oz = m.G1
	if base.B2i32(oz == 0)|base.B2i32(h == 1) != 0 {
		goto an
	}
	cU = bS
ao:
	oC = m.G1
	if oC == 0 {
		goto ap
	}
	jw = cU
	jx = eH
aq:
	oD = m.G1
	if oD != 0 {
		goto ar
	}
	jy = 1
as:
	bx = jw
	eI = jx
	bT = jy
r:
	oE = m.G1
	if oE == 0 {
		goto at
	}
	eJ = eI
	bb = cQ
	be = cR
au:
	oH = m.G1
	if oH == 0 {
		goto av
	}
	eK = eJ
	eL = ca
aw:
	oJ = m.G1
	if base.B2i32(oJ == 0)|base.B2i32(h == 2) != 0 {
		goto ax
	}
	gT = bx
ay:
	oM = m.G1
	if oM == 0 {
		cX = gT
		g0 = eK
		g1 = eL
		goto x
	}
	gU = gT
	gV = eK
	gW = eL
y:
	oN = m.G1
	if oN == 0 {
		goto az
	}
	eM = gU
	cb = gV
	cW = gW
aA:
	oP = m.G1
	if cb != 0 {
		goto aB
	}
	jD = 1
aC:
	if jD != 0 {
		goto aD
	}
	gZ = eM
aE:
	oU = m.G1
	if base.B2i32(oU == 0)|base.B2i32(h == 4) != 0 {
		goto aF
	}
	jE = gZ
aG:
	cX = jE
	g0 = cb
	g1 = cW
x:
	oX = m.G1
	if cX != 0 {
		goto aH
	}
	jF = 1
aI:
	if jF == 0 {
		aE = cX
		aF = c
		goto b
	}
	jG = cX
	jH = g0
	jI = g1
aJ:
	oY = m.G1
	if oY == 0 {
		goto aK
	}
	jN = jG
	jO = jH
	jP = be
	jQ = jI
	jR = bu
aL:
	aG = bw
	jS = jN
	jT = jO
	jU = bb
	bf = bT
	cY = jP
	jV = bo
	cc = bp
	jW = jQ
	R = bq
	cd = br
	ce = bs
	cf = bt
	p = jR
	cg = bv
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o0 = m.G1
	if o0 == 0 {
		goto aN
	}
	g5 = jS
	eP = jT
	ch = jU
	ci = cY
	P = jV
	n = jW
aO:
	o8 = m.G1
	if o8 == 0 {
		goto aP
	}
	eQ = g5
	eR = eP
aQ:
	o9 = m.G1
	if base.B2i32(o9 == 0)|base.B2i32(h == 5) != 0 {
		goto aR
	}
aS:
	pb = m.G1
	if pb == 0 {
		eg = aG
		eh = d
		ei = e
		ej = f
		ek = j
		bQ = eQ
		el = eR
		em = ch
		en = bf
		eo = h
		ep = ci
		bR = c
		eq = P
		er = k
		es = cc
		b9 = n
		et = R
		eu = cd
		ev = g
		ew = i
		ex = ce
		ey = cf
		ez = p
		eA = cg
		goto i
	}
	g6 = eQ
	j3 = eR
aT:
	pc = m.G1
	if pc != 0 {
		goto aU
	}
	cZ = c + 92
aV:
	pd = m.G1
	if base.B2i32(pd == 0)|base.B2i32(h == 6) != 0 {
		goto aW
	}
	eS = g6
aX:
	pg = m.G1
	if pg == 0 {
		goto aY
	}
	c1 = eS
	eT = cZ
	by = ch
	l = ci
	c2 = cc
	U = cd
	S = ce
	V = cf
	Q = cg
aZ:
	pk = m.G1
	if pk == 0 {
		goto a0
	}
	eU = eT
	aP = bf
	aS = c2
a1:
	pn = m.G1
	if pn == 0 {
		goto a2
	}
	g8 = c1
	eV = eU
a3:
	pp = m.G1
	if base.B2i32(pp == 0)|base.B2i32(h == 7) != 0 {
		goto a4
	}
	g9 = g8
a5:
	ps = m.G1
	if ps == 0 {
		c5 = g9
		eY = eV
		eZ = by
		goto z
	}
	ha = g9
	eW = eV
A:
	pt = m.G1
	if pt == 0 {
		goto a6
	}
	eX = ha
	cj = eW
	c4 = by
a7:
	pv = m.G1
	if cj != 0 {
		goto a8
	}
	ke = 1
a9:
	if ke != 0 {
		goto ba
	}
	hd = eX
bb:
	pA = m.G1
	if base.B2i32(pA == 0)|base.B2i32(h == 9) != 0 {
		goto bc
	}
	kf = hd
bd:
	c5 = kf
	eY = cj
	eZ = c4
z:
	pD = m.G1
	if pD == 0 {
		goto be
	}
	kg = eZ
bf:
	kh = c5
	ki = eY
	he = kg
bg:
	pF = m.G1
	if pF == 0 {
		goto bh
	}
	e0 = kh
	hf = ki
	bU = he
	bV = aP
	o = aS
B:
	pH = m.G1
	if pH == 0 {
		goto bi
	}
	c6 = hf
bj:
	pJ = m.G1
	if pJ == 0 {
		goto bk
	}
	c7 = aG
	e1 = e0
bl:
	pK = m.G1
	if base.B2i32(pK == 0)|base.B2i32(h == 10) != 0 {
		goto bm
	}
bn:
	pM = m.G1
	if pM == 0 {
		aO = c7
		ak = d
		al = e
		aL = f
		am = j
		an = e1
		ao = c6
		ap = bU
		aq = bV
		ar = h
		ah = l
		as = c
		at = P
		aM = k
		au = o
		av = n
		aw = R
		ax = U
		ay = g
		az = i
		aA = S
		aB = V
		aC = p
		aD = Q
		goto c
	}
	ac = c7
	c8 = e1
bo:
	pN = m.G1
	if pN != 0 {
		goto bp
	}
	e2 = base.B2i32(S == 0)
bq:
	pO = m.G1
	if pO == 0 {
		goto br
	}
	e3 = e2
	aQ = bU
	aR = bV
bs:
	pS = m.G1
	if pS == 0 {
		goto bt
	}
	hh = c8
	e4 = e3
bu:
	pU = m.G1
	if base.B2i32(pU == 0)|base.B2i32(h == 11) != 0 {
		goto bv
	}
	hi = hh
bw:
	pX = m.G1
	if pX == 0 {
		da = hi
		e7 = e4
		goto C
	}
	hj = hi
	e5 = e4
D:
	pY = m.G1
	if pY == 0 {
		goto bx
	}
	e6 = hj
	ck = e5
by:
	p0 = m.G1
	if ck != 0 {
		goto bz
	}
	kr = 1
bA:
	if kr != 0 {
		goto bB
	}
	hl = e6
bC:
	p5 = m.G1
	if base.B2i32(p5 == 0)|base.B2i32(h == 13) != 0 {
		goto bD
	}
	ks = hl
bE:
	da = ks
	e7 = ck
C:
	p8 = m.G1
	if da != 0 {
		goto bF
	}
	kt = 1
bG:
	if kt == 0 {
		aO = ac
		ak = d
		al = e
		aL = f
		am = j
		an = da
		ao = e7
		ap = aQ
		aq = aR
		ar = h
		ah = l
		as = c
		at = P
		aM = k
		au = o
		av = n
		aw = R
		ax = U
		ay = g
		az = i
		aA = S
		aB = V
		aC = p
		aD = Q
		goto c
	}
	e8 = da
	hm = e7
bH:
	p9 = m.G1
	if p9 == 0 {
		goto bI
	}
	e9 = hm
	aT = aQ
	aU = aR
bJ:
	qe = m.G1
	if qe == 0 {
		goto bK
	}
	ho = e8
	fa = e9
bL:
	qg = m.G1
	if base.B2i32(qg == 0)|base.B2i32(h == 14) != 0 {
		goto bM
	}
	hp = ho
bN:
	qj = m.G1
	if qj == 0 {
		dc = hp
		fd = fa
		goto E
	}
	hq = hp
	fb = fa
F:
	qk = m.G1
	if qk == 0 {
		goto bO
	}
	fc = hq
	cl = fb
bP:
	qm = m.G1
	if cl != 0 {
		goto bQ
	}
	kB = 1
bR:
	if kB != 0 {
		goto bS
	}
	hs = fc
bT:
	qr = m.G1
	if base.B2i32(qr == 0)|base.B2i32(h == 16) != 0 {
		goto bU
	}
	kC = hs
bV:
	dc = kC
	fd = cl
E:
	qu = m.G1
	if dc != 0 {
		goto bW
	}
	kD = 1
bX:
	if kD == 0 {
		aO = ac
		ak = d
		al = e
		aL = f
		am = j
		an = dc
		ao = fd
		ap = aT
		aq = aU
		ar = h
		ah = l
		as = c
		at = P
		aM = k
		au = o
		av = n
		aw = R
		ax = U
		ay = g
		az = i
		aA = S
		aB = V
		aC = p
		aD = Q
		goto c
	}
	kE = dc
	kF = fd
bY:
	qv = m.G1
	if qv == 0 {
		goto bZ
	}
	kI = kE
	kJ = kF
	kK = aT
	cm = aU
b0:
	qy = m.G1
	if qy == 0 {
		goto b1
	}
	ht = kI
	dd = kJ
	cn = kK
	ad = R
	ae = U
	af = S
	ag = V
b2:
	qz = m.G1
	if qz == 0 {
		goto b3
	}
	de = ac
	ff = ht
b4:
	qA = m.G1
	if base.B2i32(qA == 0)|base.B2i32(h == 17) != 0 {
		goto b5
	}
b6:
	qC = m.G1
	if qC == 0 {
		aO = de
		ak = d
		al = e
		aL = f
		am = j
		an = ff
		ao = dd
		ap = cn
		aq = cm
		ar = h
		ah = l
		as = c
		at = P
		aM = k
		au = o
		av = n
		aw = ad
		ax = ae
		ay = g
		az = i
		aA = af
		aB = ag
		aC = p
		aD = Q
		goto c
	}
	aN = de
	fg = ff
b7:
	qD = m.G1
	if qD != 0 {
		goto b8
	}
	df = c + 88
b9:
	qE = m.G1
	if base.B2i32(qE == 0)|base.B2i32(h == 18) != 0 {
		goto ca
	}
	dg = fg
cb:
	qH = m.G1
	if qH == 0 {
		goto cc
	}
	fh = df
	aH = cn
	ai = cm
	aI = P
cd:
	qK = m.G1
	if qK == 0 {
		goto ce
	}
	hv = dg
	fi = fh
cf:
	qM = m.G1
	if base.B2i32(qM == 0)|base.B2i32(h == 19) != 0 {
		goto cg
	}
	hw = hv
ch:
	qP = m.G1
	if qP == 0 {
		cp = hw
		hA = fi
		goto G
	}
	hx = hw
	fj = fi
H:
	qQ = m.G1
	if qQ == 0 {
		goto ci
	}
	fk = hx
	co = fj
cj:
	qS = m.G1
	if co != 0 {
		goto ck
	}
	kX = 1
cl:
	if kX != 0 {
		goto cm
	}
	hz = fk
cn:
	qX = m.G1
	if base.B2i32(qX == 0)|base.B2i32(h == 21) != 0 {
		goto co
	}
	kY = hz
cp:
	cp = kY
	hA = co
G:
	q0 = m.G1
	if q0 == 0 {
		goto cq
	}
	k0 = hA
cr:
	fl = cp
	fm = k0
cs:
	q1 = m.G1
	if base.B2i32(q1 == 0)|base.B2i32(h == 22) != 0 {
		goto ct
	}
cu:
	rx = m.G1
	if rx == 0 {
		aO = aN
		ak = d
		al = e
		aL = f
		am = j
		an = fl
		ao = fm
		ap = aH
		aq = ai
		ar = h
		ah = l
		as = c
		at = aI
		aM = k
		au = o
		av = n
		aw = ad
		ax = ae
		ay = g
		az = i
		aA = af
		aB = ag
		aC = p
		aD = Q
		goto c
	}
	hC = fl
	hD = fm
I:
	ry = m.G1
	if ry == 0 {
		goto cv
	}
	fp = hC
	fq = hD
	cq = Q
cw:
	rE = m.G1
	if base.B2i32(rE == 0)|base.B2i32(h == 23) != 0 {
		goto cx
	}
cy:
	sa = m.G1
	if sa == 0 {
		goto cz
	}
	dl = fq
cA:
	sc = m.G1
	if base.B2i32(sc == 0)|base.B2i32(h == 24) != 0 {
		goto cB
	}
	fx = fp
cC:
	sX = m.G1
	if sX == 0 {
		goto cD
	}
	lq = fx
cE:
	lr = lq
	hU = dl
cF:
	sY = m.G1
	if sY == 0 {
		goto cG
	}
	do = aN
	fy = lr
	fz = hU
	Y = aH
	fA = ai
	ct = aI
	bA = ad
	dp = ae
	aa = af
	bh = ag
	ab = cq
J:
	sZ = m.G1
	if sZ == 0 {
		goto cH
	}
	dw = fy
	fE = fz
	aX = fA
	dx = ct
	dy = bA
	aj = dp
	aJ = bh
cI:
	s1 = m.G1
	if s1 == 0 {
		goto cJ
	}
	dz = do
	fF = dw
	fG = fE
cK:
	s2 = m.G1
	if base.B2i32(s2 == 0)|base.B2i32(h == 25) != 0 {
		goto cL
	}
cM:
	s4 = m.G1
	if s4 == 0 {
		je = dz
		gs = d
		gt = e
		gu = f
		gv = j
		gw = fF
		gx = fG
		gy = Y
		gz = aX
		gA = h
		cO = l
		gB = c
		gC = dx
		gD = k
		gE = o
		gF = n
		gG = dy
		gH = aj
		gI = g
		gJ = i
		gK = aa
		gL = aJ
		gM = p
		gN = ab
		goto K
	}
	aK = dz
	cv = fF
	lN = fG
cN:
	s5 = m.G1
	if s5 == 0 {
		goto cO
	}
	fH = lN
	aV = dx
	aY = dy
cP:
	s9 = m.G1
	if s9 == 0 {
		goto cQ
	}
	h2 = cv
	fI = fH
cR:
	tb = m.G1
	if base.B2i32(tb == 0)|base.B2i32(h == 26) != 0 {
		goto cS
	}
	h3 = h2
cT:
	te = m.G1
	if te == 0 {
		dB = h3
		fL = fI
		goto L
	}
	h4 = h3
	fJ = fI
M:
	tf = m.G1
	if tf == 0 {
		goto cU
	}
	fK = h4
	cw = fJ
cV:
	th = m.G1
	if cw != 0 {
		goto cW
	}
	lT = 1
cX:
	if lT != 0 {
		goto cY
	}
	h6 = fK
cZ:
	tm = m.G1
	if base.B2i32(tm == 0)|base.B2i32(h == 28) != 0 {
		goto c0
	}
	lU = h6
c1:
	dB = lU
	fL = cw
L:
	tp = m.G1
	if dB != 0 {
		goto c2
	}
	lV = 1
c3:
	if lV == 0 {
		aO = aK
		ak = d
		al = e
		aL = f
		am = j
		an = dB
		ao = fL
		ap = Y
		aq = aX
		ar = h
		ah = l
		as = c
		at = aV
		aM = k
		au = o
		av = n
		aw = aY
		ax = aj
		ay = g
		az = i
		aA = aa
		aB = aJ
		aC = p
		aD = ab
		goto c
	}
	lW = dB
	lX = fL
c4:
	tq = m.G1
	if tq == 0 {
		goto c5
	}
	ic = lW
	id = lX
	b3 = Y
	dF = aX
	bB = aV
	b4 = o
	bC = aY
c6:
	ty = m.G1
	if base.B2i32(ty == 0)|base.B2i32(h == 29) != 0 {
		goto c7
	}
	dG = ic
c8:
	tB = m.G1
	if tB == 0 {
		goto c9
	}
	dH = id
da:
	tE = m.G1
	if base.B2i32(tE == 0)|base.B2i32(h == 30) != 0 {
		goto db
	}
	fX = dG
dc:
	up = m.G1
	if up == 0 {
		goto dd
	}
	fY = dH
de:
	ur = m.G1
	if base.B2i32(ur == 0)|base.B2i32(h == 31) != 0 {
		goto df
	}
dg:
	uX = m.G1
	if uX != 0 {
		goto dh
	}
	mA = d
di:
	dK = aK
	dL = fX
	dM = fY
	dN = dF
	dO = l
	dP = bB
	dQ = b4
	dR = bC
	dS = aj
	dT = aa
	dU = aJ
	dV = ab
	cB = mA
j:
	uY = m.G1
	if uY == 0 {
		goto dj
	}
	mC = dN
dk:
	bE = dK
	bF = dL
	dW = dM
	cC = cB
	b5 = mC
	bG = dO
	bH = dP
	b6 = dQ
	bI = dR
	bJ = dS
	bK = dT
	bL = dU
	bM = dV
k:
	uZ = m.G1
	if uZ != 0 {
		goto dl
	}
	f1 = base.B2i32(n == 0)
dm:
	u0 = m.G1
	if u0 == 0 {
		goto dn
	}
	it = f1
	f2 = cC
do:
	u3 = m.G1
	if base.B2i32(u3 == 0)|base.B2i32(h == 32) != 0 {
		goto dp
	}
dq:
	dY = it
	iu = f2
	dZ = b6
	f3 = n
N:
	u5 = m.G1
	if u5 == 0 {
		goto dr
	}
	ix = iu
	iy = b5
	iz = p
ds:
	u6 = m.G1
	if u6 == 0 {
		goto dt
	}
	T = bE
	cE = bF
	aZ = dY
	mI = ix
	a0 = iy
	a1 = bG
	a2 = bH
	a3 = dZ
	bN = f3
	a4 = bI
	a5 = bJ
	a6 = bK
	a7 = bL
	a8 = iz
	a9 = bM
du:
	u7 = m.G1
	if u7 == 0 {
		goto dv
	}
	cF = f
	f4 = j
	aW = mI
	bc = k
dw:
	vb = m.G1
	if vb == 0 {
		goto dx
	}
	f5 = cF
	f6 = f4
dy:
	vc = m.G1
	if base.B2i32(vc == 0)|base.B2i32(h == 33) != 0 {
		goto dz
	}
	iC = cE
dA:
	vf = m.G1
	if vf == 0 {
		iI = f5
		iJ = f6
		d1 = iC
		goto O
	}
	cG = f5
	iD = f6
	iE = iC
P:
	vg = m.G1
	if vg == 0 {
		goto dB
	}
	cH = cG
	d0 = iD
	f7 = iE
dC:
	vi = m.G1
	if cH != 0 {
		goto dD
	}
	mO = 1
dE:
	if mO != 0 {
		goto dF
	}
	iH = f7
dG:
	vn = m.G1
	if base.B2i32(vn == 0)|base.B2i32(h == 35) != 0 {
		goto dH
	}
	mP = iH
dI:
	iI = cH
	iJ = d0
	d1 = mP
O:
	vq = m.G1
	if vq == 0 {
		goto dJ
	}
	mQ = i
dK:
	mR = iI
	mS = iJ
	mT = d1
	ba = mQ
dL:
	vs = m.G1
	if vs == 0 {
		goto dM
	}
	bd = mR
	d2 = mS
	bk = mT
	bl = g
dN:
	vw = m.G1
	if vw == 0 {
		goto dO
	}
	f9 = d2
	iK = bc
dP:
	vz = m.G1
	if base.B2i32(vz == 0)|base.B2i32(h == 36) != 0 {
		goto dQ
	}
	d3 = bk
dR:
	vC = m.G1
	if vC == 0 {
		goto dS
	}
	cI = f9
	d4 = iK
dT:
	vE = m.G1
	if base.B2i32(vE == 0)|base.B2i32(h == 37) != 0 {
		goto dU
	}
	d6 = d3
dV:
	wp = m.G1
	if base.B2i32(wp == 0)|base.B2i32(h == 38) != 0 {
		goto dW
	}
dX:
	wV = m.G1
	if wV == 0 {
		goto dY
	}
	np = d6
	nq = d4
dZ:
	b7 = cI
	cL = np
	b8 = nq
s:
	wZ = m.G1
	if wZ == 0 {
		goto d0
	}
	gg = cL
	d9 = bN
d1:
	w1 = m.G1
	if base.B2i32(w1 == 0)|base.B2i32(h == 39) != 0 {
		goto d2
	}
	ea = gg
d3:
	w4 = m.G1
	if w4 == 0 {
		goto d4
	}
	gh = e
d5:
	w7 = m.G1
	if base.B2i32(w7 == 0)|base.B2i32(h == 40) != 0 {
		goto d6
	}
	ec = ea
d7:
	xS = m.G1
	if xS != 0 {
		goto d8
	}
	gm = base.B2i32(ec == 0)
d9:
	xT = m.G1
	if xT == 0 {
		goto ea
	}
	gn = T
eb:
	xV = m.G1
	if base.B2i32(xV == 0)|base.B2i32(h == 41) != 0 {
		goto ec
	}
ed:
	yr = m.G1
	if yr == 0 {
		goto ee
	}
	gr = gn
ef:
	ys = m.G1
	if ys == 0 {
		goto eg
	}
	je = gr
	gs = d
	gt = gm
	gu = bd
	gv = b7
	gw = ec
	gx = aZ
	gy = aW
	gz = a0
	gA = h
	cO = a1
	gB = c
	gC = a2
	gD = b8
	gE = a3
	gF = d9
	gG = a4
	gH = a5
	gI = bl
	gJ = ba
	gK = a6
	gL = a7
	gM = a8
	gN = a9
K:
	yw = m.G1
	if yw == 0 {
		goto eh
	}
	nM = je
ei:
	aO = nM
	ak = gs
	al = gt
	aL = gu
	am = gv
	an = gw
	ao = gx
	ap = gy
	aq = gz
	ar = gA
	ah = cO
	as = gB
	at = gC
	aM = gD
	au = gE
	av = gF
	aw = gG
	ax = gH
	ay = gI
	az = gJ
	aA = gK
	aB = gL
	aC = gM
	aD = gN
c:
	yx = m.G1
	if yx == 0 {
		goto ej
	}
	gO = aO
ek:
	yA = m.G1
	if base.B2i32(yA == 0)|base.B2i32(ar == 42) != 0 {
		goto el
	}
em:
	eg = gO
	eh = ak
	ei = al
	ej = aL
	ek = am
	bQ = an
	el = ao
	em = ap
	en = aq
	eo = ar
	ep = ah
	bR = as
	eq = at
	er = aM
	es = au
	b9 = av
	et = aw
	eu = ax
	ev = ay
	ew = az
	ex = aA
	ey = aB
	ez = aC
	eA = aD
i:
	yC = m.G1
	if yC == 0 {
		goto en
	}
	jf = eg
eo:
	yG = m.G1
	if base.B2i32(yG == 0)|base.B2i32(eo == 43) != 0 {
		goto ep
	}
eq:
	aE = bQ
	aF = bR
b:
	yI = m.G1
	if yI == 0 {
		goto er
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	nQ = m.G2
	nR = m.G2
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	*(*int32)(unsafe.Add(a, uint32(nQ))) = nS - 92
	nT = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(nT)))
	nU = *(*int32)(unsafe.Add(a, uint32(W)))
	nV = *(*int32)(unsafe.Add(a, uint32(W)+8))
	nW = *(*int32)(unsafe.Add(a, uint32(W)+12))
	nX = *(*int32)(unsafe.Add(a, uint32(W)+16))
	nY = *(*int32)(unsafe.Add(a, uint32(W)+20))
	nZ = *(*int32)(unsafe.Add(a, uint32(W)+24))
	n0 = *(*int32)(unsafe.Add(a, uint32(W)+28))
	n1 = *(*int32)(unsafe.Add(a, uint32(W)+32))
	n2 = *(*int32)(unsafe.Add(a, uint32(W)+36))
	n3 = *(*int32)(unsafe.Add(a, uint32(W)+40))
	n4 = *(*int32)(unsafe.Add(a, uint32(W)+44))
	n5 = *(*int32)(unsafe.Add(a, uint32(W)+48))
	n6 = *(*int32)(unsafe.Add(a, uint32(W)+52))
	n7 = *(*int32)(unsafe.Add(a, uint32(W)+56))
	n8 = *(*int32)(unsafe.Add(a, uint32(W)+60))
	n9 = *(*int32)(unsafe.Add(a, uint32(W)+64))
	oa = *(*int32)(unsafe.Add(a, uint32(W)+68))
	ob = *(*int32)(unsafe.Add(a, uint32(W)+72))
	oc = *(*int32)(unsafe.Add(a, uint32(W)+76))
	od = *(*int32)(unsafe.Add(a, uint32(W)+80))
	oe = *(*int32)(unsafe.Add(a, uint32(W)+84))
	of = *(*int32)(unsafe.Add(a, uint32(W)+88))
	og = *(*int32)(unsafe.Add(a, uint32(W)+4))
	cP = nU
	d = og
	e = nV
	f = nW
	j = nX
	jg = nY
	jh = nZ
	cQ = n0
	eC = n1
	cR = n2
	ji = n3
	bo = n4
	jj = n5
	bp = n6
	jk = n7
	bq = n8
	br = n9
	jl = oa
	jm = ob
	bs = oc
	bt = od
	bu = oe
	bv = of
	goto X
a:
	yJ = m.G2
	yK = *(*int32)(unsafe.Add(a, uint32(yJ)))
	*(*int32)(unsafe.Add(a, uint32(yK))) = O
	yL = m.G2
	yM = m.G2
	yN = *(*int32)(unsafe.Add(a, uint32(yM)))
	*(*int32)(unsafe.Add(a, uint32(yL))) = yN + 4
	yO = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(yO)))
	*(*int32)(unsafe.Add(a, uint32(X))) = q
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(X)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(X)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(X)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(X)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(X)+40)) = A
	*(*int32)(unsafe.Add(a, uint32(X)+44)) = B
	*(*int32)(unsafe.Add(a, uint32(X)+48)) = C
	*(*int32)(unsafe.Add(a, uint32(X)+52)) = D
	*(*int32)(unsafe.Add(a, uint32(X)+56)) = E
	*(*int32)(unsafe.Add(a, uint32(X)+60)) = F
	*(*int32)(unsafe.Add(a, uint32(X)+64)) = G
	*(*int32)(unsafe.Add(a, uint32(X)+68)) = H
	*(*int32)(unsafe.Add(a, uint32(X)+72)) = I
	*(*int32)(unsafe.Add(a, uint32(X)+76)) = J
	*(*int32)(unsafe.Add(a, uint32(X)+80)) = K
	*(*int32)(unsafe.Add(a, uint32(X)+84)) = L
	*(*int32)(unsafe.Add(a, uint32(X)+88)) = N
	yP = m.G2
	yQ = m.G2
	yR = *(*int32)(unsafe.Add(a, uint32(yQ)))
	*(*int32)(unsafe.Add(a, uint32(yP))) = yR + 92
	m.StepsLeft = b
	return 0
Y:
	oi = m.G2
	oj = m.G2
	ok = *(*int32)(unsafe.Add(a, uint32(oj)))
	*(*int32)(unsafe.Add(a, uint32(oi))) = ok - 4
	ol = m.G2
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	on = *(*int32)(unsafe.Add(a, uint32(om)))
	h = on
	goto Z
aa:
	op = m.G0
	jn = op - 96
	m.G0 = jn
	jo = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	oq = *(*int32)(unsafe.Add(a, uint32(jo)+56))
	gQ = *(*int32)(unsafe.Add(a, uint32(oq)+36))
	jp = 16711935
	jq = base.I32_rotr(gQ&jp, int32(8))
	jr = jq | base.I32_rotr(gQ, int32(24))&jp
	js = *(*int32)(unsafe.Add(a, uint32(cP)+48))
	gR = gQ
	eD = base.B2i32(uint32(jr) < uint32(js))
	c = jn
	k = jr
	ca = jq
	g = jo
	i = js
	goto ab
ac:
	if eD != 0 {
		bw = cP
		bS = gR
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 16945594
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 80709
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 16837834
	eE = c - -64
	eF = 11
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn1651(m, 11, 16912267, eE)
	a = m.M
	b = m.StepsLeft
	ot = m.G1
	if ot == 1 {
		q = eE
		r = d
		s = e
		t = f
		u = j
		v = eF
		w = eD
		x = cQ
		y = eC
		z = cR
		A = c
		B = bo
		C = k
		D = bp
		E = ca
		F = bq
		G = br
		H = g
		I = i
		J = bs
		K = bt
		L = bu
		N = bv
		O = 0
		goto a
	}
	goto af
ah:
	eG = eD
	goto ai
aj:
	if eG != 0 {
		T = bw
		cE = bS
		aZ = eG
		mI = cQ
		a0 = eC
		a1 = cR
		a2 = bo
		a3 = bp
		bN = ca
		a4 = bq
		a5 = br
		a6 = bs
		a7 = bt
		a8 = bu
		a9 = bv
		goto du
	}
	cS = j - 1
	cT = 0
	goto ak
al:
	switch cS {
	case 0:
	case 1:
		jw = bS
		jx = cS
		goto aq
	default:
		bx = bS
		eI = cS
		bT = cT
		goto r
	}
	oy = base.B2i32(uint32(i) < uint32(f))
	if uint32(i) < uint32(f) {
		bx = bS
		eI = oy
		bT = cT
		goto r
	}
	eH = c + 92
	goto am
an:
	m.StepsLeft = b - 1
	oA = Fn1999(m, bw, f, eH, 0)
	a = m.M
	b = m.StepsLeft
	ju = 1
	oB = m.G1
	if oB == ju {
		q = bw
		r = d
		s = e
		t = f
		u = j
		v = bS
		w = eH
		x = cQ
		y = cT
		z = cR
		A = c
		B = bo
		C = k
		D = bp
		E = ca
		F = bq
		G = br
		H = g
		I = i
		J = bs
		K = bt
		L = bu
		N = bv
		O = ju
		goto a
	}
	cU = oA
	goto ao
ap:
	if cU != 0 {
		aE = cU
		aF = c
		goto b
	}
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+92)))
	bx = cU
	eI = jv
	bT = base.B2i32(jv == 2)
	goto r
ar:
	jy = cT
	goto as
at:
	gS = *(*int32)(unsafe.Add(a, uint32(g)+72))
	oF = *(*int32)(unsafe.Add(a, uint32(gS)+20))
	oG = int32(*(*uint8)(unsafe.Add(a, uint32(gS)+28)))
	eJ = base.B2i32(oG&4 == 0)
	bb = oF
	be = gS
	goto au
av:
	if eJ != 0 {
		gU = bx
		gV = eJ
		gW = ca
		goto y
	}
	cV = *(*int32)(unsafe.Add(a, uint32(bb)+28))
	jz = *(*int32)(unsafe.Add(a, uint32(be)+24))
	oI = base.B2i32(uint32(cV) < uint32(jz))
	if uint32(cV) < uint32(jz) {
		gU = bx
		gV = oI
		gW = cV
		goto y
	}
	jA = *(*int32)(unsafe.Add(a, uint32(bb)+104))
	jB = base.B2i32(jA == 0)
	if jA == 0 {
		jG = bx
		jH = jB
		jI = cV
		goto aJ
	}
	eK = jB
	eL = cV
	goto aw
ax:
	m.StepsLeft = b - 1
	oK = Fn1746(m, be)
	a = m.M
	b = m.StepsLeft
	oL = m.G1
	if oL == 1 {
		q = bw
		r = d
		s = e
		t = f
		u = j
		v = bx
		w = eK
		x = bb
		y = bT
		z = be
		A = c
		B = bo
		C = k
		D = bp
		E = eL
		F = bq
		G = br
		H = g
		I = i
		J = bs
		K = bt
		L = bu
		N = bv
		O = 2
		goto a
	}
	gT = oK
	goto ay
az:
	gX = *(*int32)(unsafe.Add(a, uint32(bb)+44))
	if gX != 0 {
		aE = gX
		aF = c
		goto b
	}
	jC = *(*int32)(unsafe.Add(a, uint32(bb)+156))
	oO = *(*int32)(unsafe.Add(a, uint32(bb)+168))
	eM = gX
	cb = base.B2i32(uint32(jC) <= uint32(oO))
	cW = jC
	goto aA
aB:
	jD = oP
	goto aC
aD:
	oQ = m.G1
	if base.B2i32(oQ == 0)|base.B2i32(h == 3) != 0 {
		goto es
	}
	gY = eM
et:
	oT = m.G1
	if oT == 0 {
		cX = gY
		g0 = cb
		g1 = cW
		goto x
	}
	gZ = gY
	goto aE
es:
	m.StepsLeft = b - 1
	oR = Fn1747(m, be)
	a = m.M
	b = m.StepsLeft
	oS = m.G1
	if oS == 1 {
		q = bw
		r = d
		s = e
		t = f
		u = j
		v = eM
		w = cb
		x = bb
		y = bT
		z = be
		A = c
		B = bo
		C = k
		D = bp
		E = cW
		F = bq
		G = br
		H = g
		I = i
		J = bs
		K = bt
		L = bu
		N = bv
		O = 3
		goto a
	}
	gY = oR
	goto et
aF:
	m.StepsLeft = b - 1
	oV = Fn1748(m, be)
	a = m.M
	b = m.StepsLeft
	oW = m.G1
	if oW == 1 {
		q = bw
		r = d
		s = e
		t = f
		u = j
		v = gZ
		w = cb
		x = bb
		y = bT
		z = be
		A = c
		B = bo
		C = k
		D = bp
		E = cW
		F = bq
		G = br
		H = g
		I = i
		J = bs
		K = bt
		L = bu
		N = bv
		O = 4
		goto a
	}
	jE = oV
	goto aG
aH:
	jF = oX
	goto aI
aK:
	g2 = k - 1
	jJ = 16711935
	jK = base.I32_rotr(g2&jJ, int32(8))
	oZ = *(*int32)(unsafe.Add(a, uint32(g)+56))
	jL = jK | base.I32_rotr(g2, int32(24))&jJ
	*(*int32)(unsafe.Add(a, uint32(oZ)+36)) = jL
	jM = 0
	jN = g2
	jO = jL
	jP = jM
	jQ = jK
	jR = jM
	goto aL
aN:
	if cY != 0 {
		goto eu
	}
	eO = *(*int32)(unsafe.Add(a, uint32(g)+56))
	o4 = int32(*(*uint8)(unsafe.Add(a, uint32(eO)+33)))
	o5 = int32(*(*uint8)(unsafe.Add(a, uint32(eO)+32)))
	jY = o4<<16 | o5<<24
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(eO)+34)))
	g3 = jY | o6<<8
	jZ = jY
	g4 = eO + 35
ev:
	o7 = int32(*(*uint8)(unsafe.Add(a, uint32(g4))))
	j0 = o7 | g3
	g5 = g4
	eP = base.B2i32(uint32(i) < uint32(j0))
	ch = g3
	ci = jZ
	P = j0
	n = cY
	goto aO
eu:
	eN = *(*int32)(unsafe.Add(a, uint32(cY)+56))
	o1 = int32(*(*uint8)(unsafe.Add(a, uint32(eN)+1)))
	o2 = int32(*(*uint8)(unsafe.Add(a, uint32(eN))))
	jX = o1<<16 | o2<<24
	o3 = int32(*(*uint8)(unsafe.Add(a, uint32(eN)+2)))
	g3 = jX | o3<<8
	jZ = jX
	g4 = eN + 3
	goto ev
aP:
	if eP == 0 {
		goto ew
	}
	j2 = eP
ex:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16945594
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 80765
	*(*int32)(unsafe.Add(a, uint32(c))) = 16837834
	eQ = 11
	eR = j2
	goto aQ
ew:
	j1 = base.B2i32(uint32(p) <= uint32(k))
	if uint32(p) <= uint32(k) {
		g6 = g5
		j3 = j1
		goto aT
	}
	j2 = j1
	goto ex
aR:
	m.StepsLeft = b - 1
	Fn1651(m, 11, 16912267, c)
	a = m.M
	b = m.StepsLeft
	pa = m.G1
	if pa == 1 {
		q = aG
		r = d
		s = e
		t = f
		u = j
		v = eQ
		w = eR
		x = ch
		y = bf
		z = ci
		A = c
		B = P
		C = k
		D = cc
		E = n
		F = R
		G = cd
		H = g
		I = i
		J = ce
		K = cf
		L = p
		N = cg
		O = 5
		goto a
	}
	goto aS
aU:
	cZ = j3
	goto aV
aW:
	m.StepsLeft = b - 1
	pe = Fn2006(m, aG, P, cZ, 0)
	a = m.M
	b = m.StepsLeft
	pf = m.G1
	if pf == 1 {
		q = aG
		r = d
		s = e
		t = f
		u = j
		v = g6
		w = cZ
		x = ch
		y = bf
		z = ci
		A = c
		B = P
		C = k
		D = cc
		E = n
		F = R
		G = cd
		H = g
		I = i
		J = ce
		K = cf
		L = p
		N = cg
		O = 6
		goto a
	}
	eS = pe
	goto aX
aY:
	if eS != 0 {
		eg = aG
		eh = d
		ei = e
		ej = f
		ek = j
		bQ = eS
		el = cZ
		em = ch
		en = bf
		eo = h
		ep = ci
		bR = c
		eq = P
		er = k
		es = cc
		b9 = n
		et = R
		eu = cd
		ev = g
		ew = i
		ex = ce
		ey = cf
		ez = p
		eA = cg
		goto i
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	c0 = *(*int32)(unsafe.Add(a, uint32(j4)+56))
	ph = int32(*(*uint8)(unsafe.Add(a, uint32(c0)+5)))
	j5 = ph << 16
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(c0)+4)))
	j6 = pi << 24
	pj = int32(*(*uint8)(unsafe.Add(a, uint32(c0)+6)))
	j7 = pj << 8
	j8 = j5 | j6 | j7
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(c0)+7)))
	c1 = j5
	eT = j8
	by = c0
	l = j4
	c2 = j8 | j9
	U = j6
	S = bf & 255
	V = j7
	Q = j9
	goto aZ
a0:
	if S != 0 {
		e0 = c1
		hf = eT
		bU = by
		bV = bf
		o = c2
		goto B
	}
	if c2 != 0 {
		e0 = c1
		hf = eT
		bU = by
		bV = bf
		o = c2
		goto B
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(l)+72))
	pl = *(*int32)(unsafe.Add(a, uint32(g7)+20))
	pm = int32(*(*uint8)(unsafe.Add(a, uint32(g7)+28)))
	eU = base.B2i32(pm&4 == 0)
	aP = pl
	aS = g7
	goto a1
a2:
	if eU != 0 {
		ha = c1
		eW = eU
		goto A
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aP)+28))
	ka = *(*int32)(unsafe.Add(a, uint32(aS)+24))
	po = base.B2i32(uint32(c3) < uint32(ka))
	if uint32(c3) < uint32(ka) {
		ha = c3
		eW = po
		goto A
	}
	kb = *(*int32)(unsafe.Add(a, uint32(aP)+104))
	kc = base.B2i32(kb == 0)
	if kb == 0 {
		kh = c3
		ki = kc
		he = by
		goto bg
	}
	g8 = c3
	eV = kc
	goto a3
a4:
	m.StepsLeft = b - 1
	pq = Fn1746(m, aS)
	a = m.M
	b = m.StepsLeft
	pr = m.G1
	if pr == 1 {
		q = aG
		r = d
		s = e
		t = f
		u = j
		v = g8
		w = eV
		x = by
		y = aP
		z = l
		A = c
		B = P
		C = k
		D = aS
		E = n
		F = R
		G = U
		H = g
		I = i
		J = S
		K = V
		L = p
		N = Q
		O = 7
		goto a
	}
	g9 = pq
	goto a5
a6:
	hb = *(*int32)(unsafe.Add(a, uint32(aP)+44))
	if hb != 0 {
		aO = aG
		ak = d
		al = e
		aL = f
		am = j
		an = hb
		ao = eW
		ap = by
		aq = aP
		ar = h
		ah = l
		as = c
		at = P
		aM = k
		au = aS
		av = n
		aw = R
		ax = U
		ay = g
		az = i
		aA = S
		aB = V
		aC = p
		aD = Q
		goto c
	}
	kd = *(*int32)(unsafe.Add(a, uint32(aP)+156))
	pu = *(*int32)(unsafe.Add(a, uint32(aP)+168))
	eX = hb
	cj = base.B2i32(uint32(kd) <= uint32(pu))
	c4 = kd
	goto a7
a8:
	ke = pv
	goto a9
ba:
	pw = m.G1
	if base.B2i32(pw == 0)|base.B2i32(h == 8) != 0 {
		goto ey
	}
	hc = eX
ez:
	pz = m.G1
	if pz == 0 {
		c5 = hc
		eY = cj
		eZ = c4
		goto z
	}
	hd = hc
	goto bb
ey:
	m.StepsLeft = b - 1
	px = Fn1747(m, aS)
	a = m.M
	b = m.StepsLeft
	py = m.G1
	if py == 1 {
		q = aG
		r = d
		s = e
		t = f
		u = j
		v = eX
		w = cj
		x = c4
		y = aP
		z = l
		A = c
		B = P
		C = k
		D = aS
		E = n
		F = R
		G = U
		H = g
		I = i
		J = S
		K = V
		L = p
		N = Q
		O = 8
		goto a
	}
	hc = px
	goto ez
bc:
	m.StepsLeft = b - 1
	pB = Fn1748(m, aS)
	a = m.M
	b = m.StepsLeft
	pC = m.G1
	if pC == 1 {
		q = aG
		r = d
		s = e
		t = f
		u = j
		v = hd
		w = cj
		x = c4
		y = aP
		z = l
		A = c
		B = P
		C = k
		D = aS
		E = n
		F = R
		G = U
		H = g
		I = i
		J = S
		K = V
		L = p
		N = Q
		O = 9
		goto a
	}
	kf = pB
	goto bd
be:
	if c5 != 0 {
		aO = aG
		ak = d
		al = e
		aL = f
		am = j
		an = c5
		ao = eY
		ap = eZ
		aq = aP
		ar = h
		ah = l
		as = c
		at = P
		aM = k
		au = aS
		av = n
		aw = R
		ax = U
		ay = g
		az = i
		aA = S
		aB = V
		aC = p
		aD = Q
		goto c
	}
	pE = *(*int32)(unsafe.Add(a, uint32(l)+56))
	kg = pE
	goto bf
bh:
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	pG = *(*int32)(unsafe.Add(a, uint32(g)+56))
	kj = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(pG)+32)) = kj
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	kk = 0
	dK = aG
	dL = kk
	dM = kj
	dN = aP
	dO = kk
	dP = P
	dQ = aS
	dR = R
	dS = U
	dT = S
	dU = V
	dV = Q
	cB = c + 92
	goto j
bi:
	pI = *(*int32)(unsafe.Add(a, uint32(aG)+40))
	kl = 2
	c6 = base.B2i32(uint32(o) <= uint32(int32(uint32(pI)>>(uint(kl)%32))-kl))
	goto bj
bk:
	if c6 != 0 {
		ac = aG
		c8 = e0
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 16945594
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 80794
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 16837834
	c7 = c + 16
	e1 = 11
	goto bl
bm:
	m.StepsLeft = b - 1
	Fn1651(m, 11, 16912267, c7)
	a = m.M
	b = m.StepsLeft
	pL = m.G1
	if pL == 1 {
		q = c7
		r = d
		s = e
		t = f
		u = j
		v = e1
		w = c6
		x = bU
		y = bV
		z = l
		A = c
		B = P
		C = k
		D = o
		E = n
		F = R
		G = U
		H = g
		I = i
		J = S
		K = V
		L = p
		N = Q
		O = 10
		goto a
	}
	goto bn
bp:
	e2 = c6
	goto bq
br:
	if e2 != 0 {
		do = ac
		fy = c8
		fz = e2
		Y = bU
		fA = bV
		ct = P
		bA = R
		dp = U
		aa = S
		bh = V
		ab = Q
		goto J
	}
	if f != P {
		goto eA
	}
eB:
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	hg = *(*int32)(unsafe.Add(a, uint32(l)+72))
	pQ = *(*int32)(unsafe.Add(a, uint32(hg)+20))
	pR = int32(*(*uint8)(unsafe.Add(a, uint32(hg)+28)))
	e3 = base.B2i32(pR&4 == 0)
	aQ = pQ
	aR = hg
	goto bs
eA:
	pP = base.B2i32(base.B2i32(j == 2)&base.B2i32(uint32(P) < uint32(f)) == 0)
	if base.B2i32(j == 2)&base.B2i32(uint32(P) < uint32(f)) == 0 {
		do = ac
		fy = c8
		fz = pP
		Y = bU
		fA = bV
		ct = P
		bA = R
		dp = U
		aa = S
		bh = V
		ab = Q
		goto J
	}
	goto eB
bt:
	if e3 != 0 {
		hj = c8
		e5 = e3
		goto D
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(aQ)+28))
	km = *(*int32)(unsafe.Add(a, uint32(aR)+24))
	pT = base.B2i32(uint32(c9) < uint32(km))
	if uint32(c9) < uint32(km) {
		hj = c9
		e5 = pT
		goto D
	}
	kn = *(*int32)(unsafe.Add(a, uint32(aQ)+104))
	ko = base.B2i32(kn == 0)
	if kn == 0 {
		e8 = c9
		hm = ko
		goto bH
	}
	hh = c9
	e4 = ko
	goto bu
bv:
	m.StepsLeft = b - 1
	pV = Fn1746(m, aR)
	a = m.M
	b = m.StepsLeft
	pW = m.G1
	if pW == 1 {
		q = ac
		r = d
		s = e
		t = f
		u = j
		v = hh
		w = e4
		x = aQ
		y = aR
		z = l
		A = c
		B = P
		C = k
		D = o
		E = n
		F = R
		G = U
		H = g
		I = i
		J = S
		K = V
		L = p
		N = Q
		O = 11
		goto a
	}
	hi = pV
	goto bw
bx:
	kp = *(*int32)(unsafe.Add(a, uint32(aQ)+44))
	if kp != 0 {
		aO = ac
		ak = d
		al = e
		aL = f
		am = j
		an = kp
		ao = e5
		ap = aQ
		aq = aR
		ar = h
		ah = l
		as = c
		at = P
		aM = k
		au = o
		av = n
		aw = R
		ax = U
		ay = g
		az = i
		aA = S
		aB = V
		aC = p
		aD = Q
		goto c
	}
	kq = *(*int32)(unsafe.Add(a, uint32(aQ)+156))
	pZ = *(*int32)(unsafe.Add(a, uint32(aQ)+168))
	e6 = kq
	ck = base.B2i32(uint32(kq) <= uint32(pZ))
	goto by
bz:
	kr = p0
	goto bA
bB:
	p1 = m.G1
	if base.B2i32(p1 == 0)|base.B2i32(h == 12) != 0 {
		goto eC
	}
	hk = e6
eD:
	p4 = m.G1
	if p4 == 0 {
		da = hk
		e7 = ck
		goto C
	}
	hl = hk
	goto bC
eC:
	m.StepsLeft = b - 1
	p2 = Fn1747(m, aR)
	a = m.M
	b = m.StepsLeft
	p3 = m.G1
	if p3 == 1 {
		q = ac
		r = d
		s = e
		t = f
		u = j
		v = e6
		w = ck
		x = aQ
		y = aR
		z = l
		A = c
		B = P
		C = k
		D = o
		E = n
		F = R
		G = U
		H = g
		I = i
		J = S
		K = V
		L = p
		N = Q
		O = 12
		goto a
	}
	hk = p2
	goto eD
bD:
	m.StepsLeft = b - 1
	p6 = Fn1748(m, aR)
	a = m.M
	b = m.StepsLeft
	p7 = m.G1
	if p7 == 1 {
		q = ac
		r = d
		s = e
		t = f
		u = j
		v = hl
		w = ck
		x = aQ
		y = aR
		z = l
		A = c
		B = P
		C = k
		D = o
		E = n
		F = R
		G = U
		H = g
		I = i
		J = S
		K = V
		L = p
		N = Q
		O = 13
		goto a
	}
	ks = p6
	goto bE
bF:
	kt = p8
	goto bG
bI:
	if o != 0 {
		kI = e8
		kJ = hm
		kK = aQ
		cm = aR
		goto b0
	}
	if n != 0 {
		hn = *(*int32)(unsafe.Add(a, uint32(n)+72))
		qc = *(*int32)(unsafe.Add(a, uint32(hn)+20))
		qd = int32(*(*uint8)(unsafe.Add(a, uint32(hn)+28)))
		e9 = base.B2i32(qd&4 == 0)
		aT = qc
		aU = hn
		goto bJ
	}
	qa = *(*int32)(unsafe.Add(a, uint32(g)+56))
	qb = *(*int32)(unsafe.Add(a, uint32(l)+56))
	ku = *(*int32)(unsafe.Add(a, uint32(qb)))
	*(*int32)(unsafe.Add(a, uint32(qa)+32)) = ku
	kv = 0
	dK = ac
	dL = kv
	dM = ku
	dN = aR
	dO = kv
	dP = P
	dQ = o
	dR = R
	dS = U
	dT = S
	dU = V
	dV = Q
	cB = c + 92
	goto j
bK:
	if e9 != 0 {
		hq = e8
		fb = e9
		goto F
	}
	db = *(*int32)(unsafe.Add(a, uint32(aT)+28))
	kw = *(*int32)(unsafe.Add(a, uint32(aU)+24))
	qf = base.B2i32(uint32(db) < uint32(kw))
	if uint32(db) < uint32(kw) {
		hq = db
		fb = qf
		goto F
	}
	kx = *(*int32)(unsafe.Add(a, uint32(aT)+104))
	ky = base.B2i32(kx == 0)
	if kx == 0 {
		kE = db
		kF = ky
		goto bY
	}
	ho = db
	fa = ky
	goto bL
bM:
	m.StepsLeft = b - 1
	qh = Fn1746(m, aU)
	a = m.M
	b = m.StepsLeft
	qi = m.G1
	if qi == 1 {
		q = ac
		r = d
		s = e
		t = f
		u = j
		v = ho
		w = fa
		x = aT
		y = aU
		z = l
		A = c
		B = P
		C = k
		D = o
		E = n
		F = R
		G = U
		H = g
		I = i
		J = S
		K = V
		L = p
		N = Q
		O = 14
		goto a
	}
	hp = qh
	goto bN
bO:
	kz = *(*int32)(unsafe.Add(a, uint32(aT)+44))
	if kz != 0 {
		aO = ac
		ak = d
		al = e
		aL = f
		am = j
		an = kz
		ao = fb
		ap = aT
		aq = aU
		ar = h
		ah = l
		as = c
		at = P
		aM = k
		au = o
		av = n
		aw = R
		ax = U
		ay = g
		az = i
		aA = S
		aB = V
		aC = p
		aD = Q
		goto c
	}
	kA = *(*int32)(unsafe.Add(a, uint32(aT)+156))
	ql = *(*int32)(unsafe.Add(a, uint32(aT)+168))
	fc = kA
	cl = base.B2i32(uint32(kA) <= uint32(ql))
	goto bP
bQ:
	kB = qm
	goto bR
bS:
	qn = m.G1
	if base.B2i32(qn == 0)|base.B2i32(h == 15) != 0 {
		goto eE
	}
	hr = fc
eF:
	qq = m.G1
	if qq == 0 {
		dc = hr
		fd = cl
		goto E
	}
	hs = hr
	goto bT
eE:
	m.StepsLeft = b - 1
	qo = Fn1747(m, aU)
	a = m.M
	b = m.StepsLeft
	qp = m.G1
	if qp == 1 {
		q = ac
		r = d
		s = e
		t = f
		u = j
		v = fc
		w = cl
		x = aT
		y = aU
		z = l
		A = c
		B = P
		C = k
		D = o
		E = n
		F = R
		G = U
		H = g
		I = i
		J = S
		K = V
		L = p
		N = Q
		O = 15
		goto a
	}
	hr = qo
	goto eF
bU:
	m.StepsLeft = b - 1
	qs = Fn1748(m, aU)
	a = m.M
	b = m.StepsLeft
	qt = m.G1
	if qt == 1 {
		q = ac
		r = d
		s = e
		t = f
		u = j
		v = hs
		w = cl
		x = aT
		y = aU
		z = l
		A = c
		B = P
		C = k
		D = o
		E = n
		F = R
		G = U
		H = g
		I = i
		J = S
		K = V
		L = p
		N = Q
		O = 16
		goto a
	}
	kC = qs
	goto bV
bW:
	kD = qu
	goto bX
bZ:
	qw = *(*int32)(unsafe.Add(a, uint32(n)+56))
	qx = *(*int32)(unsafe.Add(a, uint32(l)+56))
	kG = *(*int32)(unsafe.Add(a, uint32(qx)))
	*(*int32)(unsafe.Add(a, uint32(qw))) = kG
	kH = 0
	dK = ac
	dL = kH
	dM = kG
	dN = aU
	dO = kH
	dP = P
	dQ = o
	dR = R
	dS = U
	dT = S
	dU = V
	dV = Q
	cB = c + 92
	goto j
b1:
	fe = *(*int32)(unsafe.Add(a, uint32(l)+56))
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(fe)+9)))
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(fe)+11)))
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(fe)+8)))
	kO = kL<<16 | kN<<24
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(fe)+10)))
	kQ = kM | (kO | kP<<8)
	ht = kQ
	dd = base.B2i32(uint32(kQ) <= uint32(i))
	cn = kO
	ad = kL
	ae = kN
	af = kP
	ag = kM
	goto b2
b3:
	if dd != 0 {
		aN = ac
		fg = ht
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 16945594
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 80828
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 16837834
	de = c + 48
	ff = 11
	goto b4
b5:
	m.StepsLeft = b - 1
	Fn1651(m, 11, 16912267, de)
	a = m.M
	b = m.StepsLeft
	qB = m.G1
	if qB == 1 {
		q = de
		r = d
		s = e
		t = f
		u = j
		v = ff
		w = dd
		x = cn
		y = cm
		z = l
		A = c
		B = P
		C = k
		D = o
		E = n
		F = ad
		G = ae
		H = g
		I = i
		J = af
		K = ag
		L = p
		N = Q
		O = 17
		goto a
	}
	goto b6
b8:
	df = dd
	goto b9
ca:
	m.StepsLeft = b - 1
	qF = Fn2006(m, aN, fg, df, 0)
	a = m.M
	b = m.StepsLeft
	qG = m.G1
	if qG == 1 {
		q = aN
		r = d
		s = e
		t = f
		u = j
		v = fg
		w = df
		x = cn
		y = cm
		z = l
		A = c
		B = P
		C = k
		D = o
		E = n
		F = ad
		G = ae
		H = g
		I = i
		J = af
		K = ag
		L = p
		N = Q
		O = 18
		goto a
	}
	dg = qF
	goto cb
cc:
	if dg != 0 {
		aO = aN
		ak = d
		al = e
		aL = f
		am = j
		an = dg
		ao = df
		ap = cn
		aq = cm
		ar = h
		ah = l
		as = c
		at = P
		aM = k
		au = o
		av = n
		aw = ad
		ax = ae
		ay = g
		az = i
		aA = af
		aB = ag
		aC = p
		aD = Q
		goto c
	}
	kR = *(*int32)(unsafe.Add(a, uint32(c)+88))
	hu = *(*int32)(unsafe.Add(a, uint32(kR)+72))
	qI = *(*int32)(unsafe.Add(a, uint32(hu)+20))
	qJ = int32(*(*uint8)(unsafe.Add(a, uint32(hu)+28)))
	fh = base.B2i32(qJ&4 == 0)
	aH = kR
	ai = qI
	aI = hu
	goto cd
ce:
	if fh != 0 {
		hx = dg
		fj = fh
		goto H
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ai)+28))
	kS = *(*int32)(unsafe.Add(a, uint32(aI)+24))
	qL = base.B2i32(uint32(dh) < uint32(kS))
	if uint32(dh) < uint32(kS) {
		hx = dh
		fj = qL
		goto H
	}
	kT = *(*int32)(unsafe.Add(a, uint32(ai)+104))
	kU = base.B2i32(kT == 0)
	if kT == 0 {
		hC = dh
		hD = kU
		goto I
	}
	hv = dh
	fi = kU
	goto cf
cg:
	m.StepsLeft = b - 1
	qN = Fn1746(m, aI)
	a = m.M
	b = m.StepsLeft
	qO = m.G1
	if qO == 1 {
		q = aN
		r = d
		s = e
		t = f
		u = j
		v = hv
		w = fi
		x = aH
		y = ai
		z = l
		A = c
		B = aI
		C = k
		D = o
		E = n
		F = ad
		G = ae
		H = g
		I = i
		J = af
		K = ag
		L = p
		N = Q
		O = 19
		goto a
	}
	hw = qN
	goto ch
ci:
	kV = *(*int32)(unsafe.Add(a, uint32(ai)+44))
	if kV != 0 {
		fl = kV
		fm = fj
		goto cs
	}
	kW = *(*int32)(unsafe.Add(a, uint32(ai)+156))
	qR = *(*int32)(unsafe.Add(a, uint32(ai)+168))
	fk = kW
	co = base.B2i32(uint32(kW) <= uint32(qR))
	goto cj
ck:
	kX = qS
	goto cl
cm:
	qT = m.G1
	if base.B2i32(qT == 0)|base.B2i32(h == 20) != 0 {
		goto eG
	}
	hy = fk
eH:
	qW = m.G1
	if qW == 0 {
		cp = hy
		hA = co
		goto G
	}
	hz = hy
	goto cn
eG:
	m.StepsLeft = b - 1
	qU = Fn1747(m, aI)
	a = m.M
	b = m.StepsLeft
	qV = m.G1
	if qV == 1 {
		q = aN
		r = d
		s = e
		t = f
		u = j
		v = fk
		w = co
		x = aH
		y = ai
		z = l
		A = c
		B = aI
		C = k
		D = o
		E = n
		F = ad
		G = ae
		H = g
		I = i
		J = af
		K = ag
		L = p
		N = Q
		O = 20
		goto a
	}
	hy = qU
	goto eH
co:
	m.StepsLeft = b - 1
	qY = Fn1748(m, aI)
	a = m.M
	b = m.StepsLeft
	qZ = m.G1
	if qZ == 1 {
		q = aN
		r = d
		s = e
		t = f
		u = j
		v = hz
		w = co
		x = aH
		y = ai
		z = l
		A = c
		B = aI
		C = k
		D = o
		E = n
		F = ad
		G = ae
		H = g
		I = i
		J = af
		K = ag
		L = p
		N = Q
		O = 21
		goto a
	}
	kY = qY
	goto cp
cq:
	kZ = base.B2i32(cp == 0)
	if cp == 0 {
		hC = cp
		hD = kZ
		goto I
	}
	k0 = kZ
	goto cr
ct:
	q2 = m.G1
	if q2 == 2 {
		goto eI
	}
	fn = aH
eJ:
	q9 = m.G1
	if q9 == 2 {
		goto eK
	}
	k1 = 0
eL:
	rg = m.G1
	if rg == 0 {
		goto eM
	}
	hB = fn
eN:
	rk = m.G1
	k2 = 0
	if base.B2i32(rk == k2)|base.B2i32(k1 == k2) != 0 {
		goto eO
	}
l:
	rw = m.G1
	if rw == 1 {
		q = aN
		r = d
		s = e
		t = f
		u = j
		v = fl
		w = fm
		x = aH
		y = ai
		z = l
		A = c
		B = aI
		C = k
		D = o
		E = n
		F = ad
		G = ae
		H = g
		I = i
		J = af
		K = ag
		L = p
		N = Q
		O = 22
		goto a
	}
	goto cu
eI:
	q3 = m.G2
	q4 = m.G2
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)))
	*(*int32)(unsafe.Add(a, uint32(q3))) = q5 - 4
	q6 = m.G2
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)))
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)))
	fn = q8
	goto eJ
eP:
	rm = m.G2
	rn = *(*int32)(unsafe.Add(a, uint32(rm)))
	*(*int32)(unsafe.Add(a, uint32(rn))) = 0
	ro = m.G2
	rp = m.G2
	rq = *(*int32)(unsafe.Add(a, uint32(rp)))
	k3 = 4
	*(*int32)(unsafe.Add(a, uint32(ro))) = rq + k3
	rr = m.G2
	rs = *(*int32)(unsafe.Add(a, uint32(rr)))
	*(*int32)(unsafe.Add(a, uint32(rs))) = hB
	rt = m.G2
	ru = m.G2
	rv = *(*int32)(unsafe.Add(a, uint32(ru)))
	*(*int32)(unsafe.Add(a, uint32(rt))) = rv + k3
	goto l
eK:
	ra = m.G2
	rb = m.G2
	rc = *(*int32)(unsafe.Add(a, uint32(rb)))
	*(*int32)(unsafe.Add(a, uint32(ra))) = rc - 4
	rd = m.G2
	re = *(*int32)(unsafe.Add(a, uint32(rd)))
	rf = *(*int32)(unsafe.Add(a, uint32(re)))
	k1 = rf
	goto eL
eM:
	if fn == 0 {
		goto l
	}
	di = *(*int32)(unsafe.Add(a, uint32(fn)+72))
	rh = int32(*(*uint8)(unsafe.Add(a, uint32(di)+28)))
	if rh&32 == 0 {
		hB = di
		goto eN
	}
	fo = *(*int32)(unsafe.Add(a, uint32(di)+20))
	ri = *(*int32)(unsafe.Add(a, uint32(fo)+144))
	*(*int32)(unsafe.Add(a, uint32(fo)+144)) = di
	*(*int32)(unsafe.Add(a, uint32(di)+16)) = ri
	rj = *(*int32)(unsafe.Add(a, uint32(fo)+128))
	*(*int32)(unsafe.Add(a, uint32(fo)+128)) = rj - 1
	goto l
eO:
	m.StepsLeft = b - 1
	Fn1712(m, hB)
	a = m.M
	b = m.StepsLeft
	rl = m.G1
	if rl == 1 {
		goto eP
	}
	goto l
cv:
	rz = *(*int32)(unsafe.Add(a, uint32(aH)+56))
	rA = *(*int32)(unsafe.Add(a, uint32(l)+56))
	rB = *(*int32)(unsafe.Add(a, uint32(rA)))
	*(*int32)(unsafe.Add(a, uint32(rz))) = rB
	hE = o - 1
	k4 = 16711935
	k5 = *(*int32)(unsafe.Add(a, uint32(aH)+56))
	*(*int32)(unsafe.Add(a, uint32(k5)+4)) = base.I32_rotr(hE&k4, int32(8)) | base.I32_rotr(hE, int32(24))&k4
	hF = hE << 2
	k6 = 0
	k7 = base.B2i32(hF == k6)
	if k7 == k6 {
		goto eQ
	}
	k9 = k7
eR:
	fp = hF
	fq = k9
	cq = k5
	goto cw
eQ:
	rC = *(*int32)(unsafe.Add(a, uint32(aH)+56))
	rD = *(*int32)(unsafe.Add(a, uint32(l)+56))
	k8 = rD + 12
	base.MemoryCopy(m, rC+8, k8, hF)
	k9 = k8
	goto eR
cx:
	rF = m.G1
	if rF == 2 {
		goto eS
	}
	fr = aH
eT:
	rM = m.G1
	if rM == 2 {
		goto eU
	}
	la = 0
eV:
	rT = m.G1
	if rT == 0 {
		goto eW
	}
	hG = fr
eX:
	rX = m.G1
	lb = 0
	if base.B2i32(rX == lb)|base.B2i32(la == lb) != 0 {
		goto eY
	}
m:
	r9 = m.G1
	if r9 == 1 {
		q = aN
		r = d
		s = e
		t = f
		u = j
		v = fp
		w = fq
		x = aH
		y = ai
		z = l
		A = c
		B = aI
		C = k
		D = o
		E = n
		F = ad
		G = ae
		H = g
		I = i
		J = af
		K = ag
		L = p
		N = cq
		O = 23
		goto a
	}
	goto cy
eS:
	rG = m.G2
	rH = m.G2
	rI = *(*int32)(unsafe.Add(a, uint32(rH)))
	*(*int32)(unsafe.Add(a, uint32(rG))) = rI - 4
	rJ = m.G2
	rK = *(*int32)(unsafe.Add(a, uint32(rJ)))
	rL = *(*int32)(unsafe.Add(a, uint32(rK)))
	fr = rL
	goto eT
eZ:
	rZ = m.G2
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)))
	*(*int32)(unsafe.Add(a, uint32(r0))) = 0
	r1 = m.G2
	r2 = m.G2
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)))
	lc = 4
	*(*int32)(unsafe.Add(a, uint32(r1))) = r3 + lc
	r4 = m.G2
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)))
	*(*int32)(unsafe.Add(a, uint32(r5))) = hG
	r6 = m.G2
	r7 = m.G2
	r8 = *(*int32)(unsafe.Add(a, uint32(r7)))
	*(*int32)(unsafe.Add(a, uint32(r6))) = r8 + lc
	goto m
eU:
	rN = m.G2
	rO = m.G2
	rP = *(*int32)(unsafe.Add(a, uint32(rO)))
	*(*int32)(unsafe.Add(a, uint32(rN))) = rP - 4
	rQ = m.G2
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)))
	rS = *(*int32)(unsafe.Add(a, uint32(rR)))
	la = rS
	goto eV
eW:
	if fr == 0 {
		goto m
	}
	dj = *(*int32)(unsafe.Add(a, uint32(fr)+72))
	rU = int32(*(*uint8)(unsafe.Add(a, uint32(dj)+28)))
	if rU&32 == 0 {
		hG = dj
		goto eX
	}
	fs = *(*int32)(unsafe.Add(a, uint32(dj)+20))
	rV = *(*int32)(unsafe.Add(a, uint32(fs)+144))
	*(*int32)(unsafe.Add(a, uint32(fs)+144)) = dj
	*(*int32)(unsafe.Add(a, uint32(dj)+16)) = rV
	rW = *(*int32)(unsafe.Add(a, uint32(fs)+128))
	*(*int32)(unsafe.Add(a, uint32(fs)+128)) = rW - 1
	goto m
eY:
	m.StepsLeft = b - 1
	Fn1712(m, hG)
	a = m.M
	b = m.StepsLeft
	rY = m.G1
	if rY == 1 {
		goto eZ
	}
	goto m
cz:
	if n != 0 {
		sb = *(*int32)(unsafe.Add(a, uint32(n)+72))
		dl = sb
		goto cA
	}
	dk = *(*int32)(unsafe.Add(a, uint32(g)+56))
	*(*uint8)(unsafe.Add(a, uint32(dk)+35)) = uint8(ag)
	*(*uint8)(unsafe.Add(a, uint32(dk)+34)) = uint8(af)
	*(*uint8)(unsafe.Add(a, uint32(dk)+33)) = uint8(ad)
	*(*uint8)(unsafe.Add(a, uint32(dk)+32)) = uint8(ae)
	lr = dk
	hU = fq
	goto cF
cB:
	hH = 0
	sd = m.G1
	if sd == 2 {
		goto e0
	}
	bg = dl
	ld = hH
	le = hH
e1:
	sl = m.G1
	if sl == 2 {
		goto e2
	}
	ft = hH
e3:
	ss = m.G1
	if ss == 0 {
		goto e4
	}
	fu = ld
	cr = le
e5:
	sv = m.G1
	if sv == 0 {
		goto e6
	}
	hJ = fu
	hK = cr
e7:
	sw = m.G1
	lj = 0
	if base.B2i32(sw == lj)|base.B2i32(ft == lj) != 0 {
		goto e8
	}
	hL = bg
e9:
	sz = m.G1
	if sz == 0 {
		goto fa
	}
	cs = hL
	hM = hJ
	bz = hK
Q:
	sA = m.G1
	if sA == 0 {
		goto fb
	}
	fv = hM
fc:
	sC = m.G1
	sD = m.G1
	if sD != 0 {
		goto fd
	}
	if fv != 0 {
		lp = fv
		goto fe
	}
	lk = *(*int32)(unsafe.Add(a, uint32(bz)+156))
	sE = *(*int32)(unsafe.Add(a, uint32(bz)+168))
	fw = lk
	ll = base.B2i32(uint32(lk) <= uint32(sE))
ff:
	if ll != 0 {
		goto fg
	}
	lm = 1
fh:
	if lm != 0 {
		goto fi
	}
	hO = cs
fj:
	sJ = m.G1
	if base.B2i32(sJ == 0)|base.B2i32(ft == 2) != 0 {
		goto fk
	}
	lo = fw
fl:
	lp = lo
fe:
	sM = m.G1
	if sM == 0 {
		goto fm
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	sW = m.G1
	if sW == 1 {
		q = aN
		r = d
		s = e
		t = f
		u = j
		v = fp
		w = dl
		x = aH
		y = ai
		z = l
		A = c
		B = aI
		C = k
		D = o
		E = n
		F = ad
		G = ae
		H = g
		I = i
		J = af
		K = ag
		L = p
		N = cq
		O = 24
		goto a
	}
	fx = dm
	goto cC
e0:
	se = m.G2
	sf = m.G2
	sg = *(*int32)(unsafe.Add(a, uint32(sf)))
	*(*int32)(unsafe.Add(a, uint32(se))) = sg - 12
	sh = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(sh)))
	si = *(*int32)(unsafe.Add(a, uint32(hI)))
	sj = *(*int32)(unsafe.Add(a, uint32(hI)+8))
	sk = *(*int32)(unsafe.Add(a, uint32(hI)+4))
	bg = si
	ld = sk
	le = sj
	goto e1
t:
	sN = m.G2
	sO = *(*int32)(unsafe.Add(a, uint32(sN)))
	*(*int32)(unsafe.Add(a, uint32(sO))) = hS
	sP = m.G2
	sQ = m.G2
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)))
	*(*int32)(unsafe.Add(a, uint32(sP))) = sR + 4
	sS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(sS)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hP
	*(*int32)(unsafe.Add(a, uint32(hT)+4)) = hQ
	*(*int32)(unsafe.Add(a, uint32(hT)+8)) = hR
	sT = m.G2
	sU = m.G2
	sV = *(*int32)(unsafe.Add(a, uint32(sU)))
	*(*int32)(unsafe.Add(a, uint32(sT))) = sV + 12
	dm = 0
	goto e
e2:
	sm = m.G2
	sn = m.G2
	so = *(*int32)(unsafe.Add(a, uint32(sn)))
	*(*int32)(unsafe.Add(a, uint32(sm))) = so - 4
	sp = m.G2
	sq = *(*int32)(unsafe.Add(a, uint32(sp)))
	sr = *(*int32)(unsafe.Add(a, uint32(sq)))
	ft = sr
	goto e3
e4:
	st = *(*int32)(unsafe.Add(a, uint32(bg)+20))
	su = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+28)))
	fu = base.B2i32(su&4 == 0)
	cr = st
	goto e5
e6:
	if fu != 0 {
		cs = bg
		hM = fu
		bz = cr
		goto Q
	}
	lf = *(*int32)(unsafe.Add(a, uint32(cr)+28))
	lg = *(*int32)(unsafe.Add(a, uint32(bg)+24))
	lh = base.B2i32(uint32(lf) < uint32(lg))
	if uint32(lf) < uint32(lg) {
		cs = bg
		hM = lh
		bz = cr
		goto Q
	}
	li = *(*int32)(unsafe.Add(a, uint32(cr)+104))
	if li != 0 {
		hJ = lh
		hK = li
		goto e7
	}
	dm = 0
	goto e
e8:
	m.StepsLeft = b - 1
	sx = Fn1746(m, bg)
	a = m.M
	b = m.StepsLeft
	sy = m.G1
	if sy == 1 {
		hP = bg
		hQ = hJ
		hR = hK
		hS = 0
		goto t
	}
	hL = sx
	goto e9
fa:
	dm = hL
	goto e
fb:
	sB = *(*int32)(unsafe.Add(a, uint32(bz)+44))
	fv = sB
	goto fc
fd:
	fw = fv
	ll = bz
	goto ff
fg:
	lm = sC
	goto fh
fi:
	sF = m.G1
	if base.B2i32(sF == 0)|base.B2i32(ft == 1) != 0 {
		goto fn
	}
	hN = cs
fo:
	sI = m.G1
	if sI == 0 {
		goto fp
	}
	hO = hN
	goto fj
fn:
	m.StepsLeft = b - 1
	sG = Fn1747(m, cs)
	a = m.M
	b = m.StepsLeft
	ln = 1
	sH = m.G1
	if sH == ln {
		hP = cs
		hQ = fw
		hR = bz
		hS = ln
		goto t
	}
	hN = sG
	goto fo
fp:
	dm = hN
	goto e
fk:
	m.StepsLeft = b - 1
	sK = Fn1748(m, hO)
	a = m.M
	b = m.StepsLeft
	sL = m.G1
	if sL == 1 {
		hP = hO
		hQ = fw
		hR = bz
		hS = 2
		goto t
	}
	lo = sK
	goto fl
fm:
	dm = lp
	goto e
cD:
	if fx != 0 {
		aO = aN
		ak = d
		al = e
		aL = f
		am = j
		an = fx
		ao = dl
		ap = aH
		aq = ai
		ar = h
		ah = l
		as = c
		at = aI
		aM = k
		au = o
		av = n
		aw = ad
		ax = ae
		ay = g
		az = i
		aA = af
		aB = ag
		aC = p
		aD = cq
		goto c
	}
	dn = *(*int32)(unsafe.Add(a, uint32(n)+56))
	*(*uint8)(unsafe.Add(a, uint32(dn)+3)) = uint8(ag)
	*(*uint8)(unsafe.Add(a, uint32(dn)+2)) = uint8(af)
	*(*uint8)(unsafe.Add(a, uint32(dn)+1)) = uint8(ad)
	*(*uint8)(unsafe.Add(a, uint32(dn))) = uint8(ae)
	lq = dn
	goto cE
cG:
	ls = 0
	dK = aN
	dL = ls
	dM = hU
	dN = ai
	dO = ls
	dP = aI
	dQ = o
	dR = ad
	dS = ae
	dT = af
	dU = ag
	dV = cq
	cB = c + 92
	goto j
cH:
	if o == 0 {
		goto fq
	}
	dq = 0
	if f == dq {
		cu = dq
		dt = ct
		du = bA
		dv = bh
		goto n
	}
	if j == 2 {
		goto fr
	}
	if o == 1 {
		cu = dq
		dt = ct
		du = bA
		dv = bh
		goto n
	}
	lv = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	lw = 16711935
	fC = base.I32_rotr(lv&lw, int32(8)) | base.I32_rotr(lv, int32(24))&lw - f
	if fC == -2147483648 {
		goto fs
	}
	lx = 0 - fC
ft:
	if fC < 0 {
		goto fu
	}
	ly = fC
fv:
	lz = ab + (bh + (fy + dp)) - 1
	lA = dq
	dr = ly
	hX = Y + 15
	lB = 0
fw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lC = *(*int32)(unsafe.Add(a, uint32(hX-3)))
	lD = 16711935
	fD = base.I32_rotr(lC&lD, int32(8)) | base.I32_rotr(lC, int32(24))&lD - f
	if fD == -2147483648 {
		goto fx
	}
	lE = 0 - fD
fy:
	if fD < 0 {
		goto fz
	}
	ds = fD
fA:
	s0 = base.B2i32(uint32(ds) < uint32(dr))
	if uint32(ds) < uint32(dr) {
		goto fB
	}
	hY = dr
fC:
	hZ = lB + 1
	if uint32(ds) < uint32(dr) {
		goto fD
	}
	h0 = lA
fE:
	lF = hX + 4
	if hZ != lz {
		lA = h0
		dr = hY
		hX = lF
		lB = hZ
		goto fw
	}
	cu = h0
	dt = hY
	du = lF
	dv = lz
n:
	lG = 8
	lH = Y + cu<<2 + lG
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	lJ = 16711935
	lK = base.I32_rotr(lI&lJ, lG) | base.I32_rotr(lI, int32(24))&lJ
	dw = lK
	fE = base.B2i32(uint32(i) < uint32(lK))
	aX = cu
	dx = dt
	dy = du
	aj = lH
	aJ = dv
	goto cI
fq:
	bE = do
	bF = 0
	dW = fz
	cC = Y
	b5 = fA
	bG = l
	bH = ct
	b6 = o
	bI = bA
	bJ = dp
	bK = aa
	bL = bh
	bM = ab
	goto k
fr:
	hV = Y + 11
	hW = dq
fF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fB = *(*int32)(unsafe.Add(a, uint32(hV-3)))
	lt = 16711935
	if uint32(base.I32_rotr(fB&lt, int32(8))|base.I32_rotr(fB, int32(24))&lt) <= uint32(f) {
		cu = hW
		dt = fB
		du = bA
		dv = bh
		goto n
	}
	lu = hW + 1
	if o != lu {
		hV = hV + 4
		hW = lu
		goto fF
	}
	cu = 0
	dt = fB
	du = bA
	dv = bh
	goto n
fs:
	lx = 2147483647
	goto ft
fu:
	ly = lx
	goto fv
fx:
	lE = 2147483647
	goto fy
fz:
	ds = lE
	goto fA
fB:
	hY = ds
	goto fC
fD:
	h0 = hZ
	goto fE
cJ:
	if fE == 0 {
		goto fG
	}
	lM = fE
fH:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 16945594
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 80893
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 16837834
	dz = c + 32
	fF = 11
	fG = lM
	goto cK
fG:
	lL = base.B2i32(1 < uint32(dw))
	if 1 < uint32(dw) {
		aK = do
		cv = dw
		lN = lL
		goto cN
	}
	lM = lL
	goto fH
cL:
	m.StepsLeft = b - 1
	Fn1651(m, 11, 16912267, dz)
	a = m.M
	b = m.StepsLeft
	s3 = m.G1
	if s3 == 1 {
		q = dz
		r = d
		s = e
		t = f
		u = j
		v = fF
		w = fG
		x = Y
		y = aX
		z = l
		A = c
		B = dx
		C = k
		D = o
		E = n
		F = dy
		G = aj
		H = g
		I = i
		J = aa
		K = aJ
		L = p
		N = ab
		O = 25
		goto a
	}
	goto cM
cO:
	if f == cv {
		goto R
	}
	if base.B2i32(j != 2)|base.B2i32(uint32(f) <= uint32(cv)) == 0 {
		goto R
	}
	s6 = base.B2i32(aa == 0)
	if aa != 0 {
		bE = aK
		bF = 0
		dW = s6
		cC = Y
		b5 = 1
		bG = l
		bH = dx
		b6 = o
		bI = dy
		bJ = aj
		bK = aa
		bL = aJ
		bM = ab
		goto k
	}
R:
	*(*int32)(unsafe.Add(a, uint32(e))) = cv
	h1 = *(*int32)(unsafe.Add(a, uint32(l)+72))
	s7 = *(*int32)(unsafe.Add(a, uint32(h1)+20))
	s8 = int32(*(*uint8)(unsafe.Add(a, uint32(h1)+28)))
	fH = base.B2i32(s8&4 == 0)
	aV = s7
	aY = h1
	goto cP
cQ:
	if fH != 0 {
		h4 = cv
		fJ = fH
		goto M
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aV)+28))
	lO = *(*int32)(unsafe.Add(a, uint32(aY)+24))
	ta = base.B2i32(uint32(dA) < uint32(lO))
	if uint32(dA) < uint32(lO) {
		h4 = dA
		fJ = ta
		goto M
	}
	lP = *(*int32)(unsafe.Add(a, uint32(aV)+104))
	lQ = base.B2i32(lP == 0)
	if lP == 0 {
		lW = dA
		lX = lQ
		goto c4
	}
	h2 = dA
	fI = lQ
	goto cR
cS:
	m.StepsLeft = b - 1
	tc = Fn1746(m, aY)
	a = m.M
	b = m.StepsLeft
	td = m.G1
	if td == 1 {
		q = aK
		r = d
		s = e
		t = f
		u = j
		v = h2
		w = fI
		x = Y
		y = aX
		z = l
		A = c
		B = aV
		C = k
		D = o
		E = n
		F = aY
		G = aj
		H = g
		I = i
		J = aa
		K = aJ
		L = p
		N = ab
		O = 26
		goto a
	}
	h3 = tc
	goto cT
cU:
	lR = *(*int32)(unsafe.Add(a, uint32(aV)+44))
	if lR != 0 {
		aO = aK
		ak = d
		al = e
		aL = f
		am = j
		an = lR
		ao = fJ
		ap = Y
		aq = aX
		ar = h
		ah = l
		as = c
		at = aV
		aM = k
		au = o
		av = n
		aw = aY
		ax = aj
		ay = g
		az = i
		aA = aa
		aB = aJ
		aC = p
		aD = ab
		goto c
	}
	lS = *(*int32)(unsafe.Add(a, uint32(aV)+156))
	tg = *(*int32)(unsafe.Add(a, uint32(aV)+168))
	fK = lS
	cw = base.B2i32(uint32(lS) <= uint32(tg))
	goto cV
cW:
	lT = th
	goto cX
cY:
	ti = m.G1
	if base.B2i32(ti == 0)|base.B2i32(h == 27) != 0 {
		goto fI
	}
	h5 = fK
fJ:
	tl = m.G1
	if tl == 0 {
		dB = h5
		fL = cw
		goto L
	}
	h6 = h5
	goto cZ
fI:
	m.StepsLeft = b - 1
	tj = Fn1747(m, aY)
	a = m.M
	b = m.StepsLeft
	tk = m.G1
	if tk == 1 {
		q = aK
		r = d
		s = e
		t = f
		u = j
		v = fK
		w = cw
		x = Y
		y = aX
		z = l
		A = c
		B = aV
		C = k
		D = o
		E = n
		F = aY
		G = aj
		H = g
		I = i
		J = aa
		K = aJ
		L = p
		N = ab
		O = 27
		goto a
	}
	h5 = tj
	goto fJ
c0:
	m.StepsLeft = b - 1
	tn = Fn1748(m, aY)
	a = m.M
	b = m.StepsLeft
	to = m.G1
	if to == 1 {
		q = aK
		r = d
		s = e
		t = f
		u = j
		v = h6
		w = cw
		x = Y
		y = aX
		z = l
		A = c
		B = aV
		C = k
		D = o
		E = n
		F = aY
		G = aj
		H = g
		I = i
		J = aa
		K = aJ
		L = p
		N = ab
		O = 28
		goto a
	}
	lU = tn
	goto c1
c2:
	lV = tp
	goto c3
c5:
	h7 = o - 1
	if uint32(aX) < uint32(h7) {
		goto fK
	}
fL:
	lY = 16711935
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = base.I32_rotr(h7, int32(24))&lY | base.I32_rotr(h7&lY, int32(8))
	fM = *(*int32)(unsafe.Add(a, uint32(e)))
	dC = 1
	bW = *(*int32)(unsafe.Add(a, uint32(aK)+64))
	ts = base.B2i32(bW == 0)
	if bW == 0 {
		bX = bW
		bY = ts
		bZ = Y
		b0 = aX
		b1 = o
		b2 = dC
		goto d
	}
	cx = *(*int32)(unsafe.Add(a, uint32(bW)))
	tt = base.B2i32(uint32(cx) < uint32(fM))
	if uint32(cx) < uint32(fM) {
		mc = bW
		md = tt
		me = Y
		mf = cx
		mg = o
		goto S
	}
	fN = fM - 1
	tu = base.B2i32(uint32(cx) <= uint32(fN))
	if uint32(cx) <= uint32(fN) {
		bX = bW
		bY = tu
		bZ = fN
		b0 = cx
		b1 = o
		b2 = dC
		goto d
	}
	cy = bW
	bi = fN
	lZ = o
fM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dD = *(*int32)(unsafe.Add(a, uint32(cy)+8))
	if dD == 0 {
		goto fN
	}
	fO = base.I32_div_u_s(bi, dD)
	l5 = bi - fO*dD
	l6 = cy + fO<<2
	h8 = *(*int32)(unsafe.Add(a, uint32(l6)+12))
	if h8 != 0 {
		cy = h8
		bi = l5
		lZ = fO
		goto fM
	}
	bX = h8
	bY = l6
	bZ = l5
	b0 = dD
	b1 = fO
	b2 = dC
d:
	ic = bX
	id = bY
	b3 = bZ
	dF = b0
	bB = fM
	b4 = b1
	bC = b2
	goto c6
fK:
	tr = *(*int32)(unsafe.Add(a, uint32(Y+o<<2+4)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = tr
	goto fL
S:
	bX = mc
	bY = md
	bZ = me
	b0 = mf
	b1 = mg
	b2 = 0
	goto d
fN:
	tv = *(*int32)(unsafe.Add(a, uint32(cy)))
	if uint32(tv) <= 4000 {
		goto fO
	}
	dE = cy + 12
	h9 = base.I32_rem_u_s(bi, int32(125))
	fP = *(*int32)(unsafe.Add(a, uint32(dE+h9<<2)))
	tw = base.B2i32(fP == 0)
	if fP == 0 {
		bX = fP
		bY = tw
		bZ = bi
		b0 = h9
		b1 = dE
		b2 = dC
		goto d
	}
	fQ = bi + 1
	fR = fP
	ia = h9
fP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tx = base.B2i32(fR == fQ)
	if fR == fQ {
		mc = fR
		md = tx
		me = fQ
		mf = ia
		mg = dE
		goto S
	}
	l9 = ia + 1
	if l9 == 125 {
		goto fQ
	}
	fS = l9
fR:
	ib = *(*int32)(unsafe.Add(a, uint32(dE+fS<<2)))
	ma = 0
	mb = base.B2i32(ib == ma)
	if mb == ma {
		fR = ib
		ia = fS
		goto fP
	}
	bX = ib
	bY = mb
	bZ = fQ
	b0 = fS
	b1 = dE
	b2 = dC
	goto d
fO:
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(cy+int32(uint32(bi)>>3))+12)))
	l8 = int32(uint32(l7)>>(uint(bi&7)%32)) ^ -1
	bX = l7
	bY = l8
	bZ = bi
	b0 = dD
	b1 = lZ
	b2 = l8 & 1
	goto d
fQ:
	fS = 0
	goto fR
c7:
	m.StepsLeft = b - 1
	tz = Fn2006(m, aK, bB, d, bC)
	a = m.M
	b = m.StepsLeft
	tA = m.G1
	if tA == 1 {
		q = aK
		r = d
		s = e
		t = f
		u = j
		v = ic
		w = id
		x = b3
		y = dF
		z = l
		A = c
		B = bB
		C = k
		D = b4
		E = n
		F = bC
		G = aj
		H = g
		I = i
		J = aa
		K = aJ
		L = p
		N = ab
		O = 29
		goto a
	}
	dG = tz
	goto c8
c9:
	mh = 0
	mi = base.B2i32(dG == mh)
	if mi != mh {
		tC = *(*int32)(unsafe.Add(a, uint32(d)))
		tD = *(*int32)(unsafe.Add(a, uint32(tC)+72))
		dH = tD
		goto da
	}
	bE = aK
	bF = dG
	dW = mi
	cC = b3
	b5 = 0
	bG = l
	bH = bB
	b6 = b4
	bI = bC
	bJ = aj
	bK = aa
	bL = aJ
	bM = ab
	goto k
db:
	ie = 0
	tF = m.G1
	if tF == 2 {
		goto fS
	}
	bj = dH
	mj = ie
	mk = ie
fT:
	tN = m.G1
	if tN == 2 {
		goto fU
	}
	fT = ie
fV:
	tU = m.G1
	if tU == 0 {
		goto fW
	}
	fU = mj
	cz = mk
fX:
	tX = m.G1
	if tX == 0 {
		goto fY
	}
	ih = fU
	ii = cz
fZ:
	tY = m.G1
	mp = 0
	if base.B2i32(tY == mp)|base.B2i32(fT == mp) != 0 {
		goto f0
	}
	ij = bj
f1:
	t1 = m.G1
	if t1 == 0 {
		goto f2
	}
	cA = ij
	ik = ih
	bD = ii
T:
	t2 = m.G1
	if t2 == 0 {
		goto f3
	}
	fV = ik
f4:
	t4 = m.G1
	t5 = m.G1
	if t5 != 0 {
		goto f5
	}
	if fV != 0 {
		mv = fV
		goto f6
	}
	mq = *(*int32)(unsafe.Add(a, uint32(bD)+156))
	t6 = *(*int32)(unsafe.Add(a, uint32(bD)+168))
	fW = mq
	mr = base.B2i32(uint32(mq) <= uint32(t6))
f7:
	if mr != 0 {
		goto f8
	}
	ms = 1
f9:
	if ms != 0 {
		goto ga
	}
	im = cA
gb:
	ub = m.G1
	if base.B2i32(ub == 0)|base.B2i32(fT == 2) != 0 {
		goto gc
	}
	mu = fW
gd:
	mv = mu
f6:
	ue = m.G1
	if ue == 0 {
		goto ge
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	uo = m.G1
	if uo == 1 {
		q = aK
		r = d
		s = e
		t = f
		u = j
		v = dG
		w = dH
		x = b3
		y = dF
		z = l
		A = c
		B = bB
		C = k
		D = b4
		E = n
		F = bC
		G = aj
		H = g
		I = i
		J = aa
		K = aJ
		L = p
		N = ab
		O = 30
		goto a
	}
	fX = dI
	goto dc
fS:
	tG = m.G2
	tH = m.G2
	tI = *(*int32)(unsafe.Add(a, uint32(tH)))
	*(*int32)(unsafe.Add(a, uint32(tG))) = tI - 12
	tJ = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(tJ)))
	tK = *(*int32)(unsafe.Add(a, uint32(ig)))
	tL = *(*int32)(unsafe.Add(a, uint32(ig)+8))
	tM = *(*int32)(unsafe.Add(a, uint32(ig)+4))
	bj = tK
	mj = tM
	mk = tL
	goto fT
u:
	uf = m.G2
	ug = *(*int32)(unsafe.Add(a, uint32(uf)))
	*(*int32)(unsafe.Add(a, uint32(ug))) = iq
	uh = m.G2
	ui = m.G2
	uj = *(*int32)(unsafe.Add(a, uint32(ui)))
	*(*int32)(unsafe.Add(a, uint32(uh))) = uj + 4
	uk = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(uk)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = in
	*(*int32)(unsafe.Add(a, uint32(ir)+4)) = io
	*(*int32)(unsafe.Add(a, uint32(ir)+8)) = ip
	ul = m.G2
	um = m.G2
	un = *(*int32)(unsafe.Add(a, uint32(um)))
	*(*int32)(unsafe.Add(a, uint32(ul))) = un + 12
	dI = 0
	goto f
fU:
	tO = m.G2
	tP = m.G2
	tQ = *(*int32)(unsafe.Add(a, uint32(tP)))
	*(*int32)(unsafe.Add(a, uint32(tO))) = tQ - 4
	tR = m.G2
	tS = *(*int32)(unsafe.Add(a, uint32(tR)))
	tT = *(*int32)(unsafe.Add(a, uint32(tS)))
	fT = tT
	goto fV
fW:
	tV = *(*int32)(unsafe.Add(a, uint32(bj)+20))
	tW = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+28)))
	fU = base.B2i32(tW&4 == 0)
	cz = tV
	goto fX
fY:
	if fU != 0 {
		cA = bj
		ik = fU
		bD = cz
		goto T
	}
	ml = *(*int32)(unsafe.Add(a, uint32(cz)+28))
	mm = *(*int32)(unsafe.Add(a, uint32(bj)+24))
	mn = base.B2i32(uint32(ml) < uint32(mm))
	if uint32(ml) < uint32(mm) {
		cA = bj
		ik = mn
		bD = cz
		goto T
	}
	mo = *(*int32)(unsafe.Add(a, uint32(cz)+104))
	if mo != 0 {
		ih = mn
		ii = mo
		goto fZ
	}
	dI = 0
	goto f
f0:
	m.StepsLeft = b - 1
	tZ = Fn1746(m, bj)
	a = m.M
	b = m.StepsLeft
	t0 = m.G1
	if t0 == 1 {
		in = bj
		io = ih
		ip = ii
		iq = 0
		goto u
	}
	ij = tZ
	goto f1
f2:
	dI = ij
	goto f
f3:
	t3 = *(*int32)(unsafe.Add(a, uint32(bD)+44))
	fV = t3
	goto f4
f5:
	fW = fV
	mr = bD
	goto f7
f8:
	ms = t4
	goto f9
ga:
	t7 = m.G1
	if base.B2i32(t7 == 0)|base.B2i32(fT == 1) != 0 {
		goto gf
	}
	il = cA
gg:
	ua = m.G1
	if ua == 0 {
		goto gh
	}
	im = il
	goto gb
gf:
	m.StepsLeft = b - 1
	t8 = Fn1747(m, cA)
	a = m.M
	b = m.StepsLeft
	mt = 1
	t9 = m.G1
	if t9 == mt {
		in = cA
		io = fW
		ip = bD
		iq = mt
		goto u
	}
	il = t8
	goto gg
gh:
	dI = il
	goto f
gc:
	m.StepsLeft = b - 1
	uc = Fn1748(m, im)
	a = m.M
	b = m.StepsLeft
	ud = m.G1
	if ud == 1 {
		in = im
		io = fW
		ip = bD
		iq = 2
		goto u
	}
	mu = uc
	goto gd
ge:
	dI = mv
	goto f
dd:
	if fX != 0 {
		uq = *(*int32)(unsafe.Add(a, uint32(d)))
		fY = uq
		goto de
	}
	mw = 0
	bE = aK
	bF = mw
	dW = dH
	cC = b3
	b5 = mw
	bG = l
	bH = bB
	b6 = b4
	bI = bC
	bJ = aj
	bK = aa
	bL = aJ
	bM = ab
	goto k
df:
	us = m.G1
	if us == 2 {
		goto gi
	}
	fZ = fY
gj:
	uz = m.G1
	if uz == 2 {
		goto gk
	}
	mx = 0
gl:
	uG = m.G1
	if uG == 0 {
		goto gm
	}
	is = fZ
gn:
	uK = m.G1
	my = 0
	if base.B2i32(uK == my)|base.B2i32(mx == my) != 0 {
		goto gp
	}
o:
	uW = m.G1
	if uW == 1 {
		q = aK
		r = d
		s = e
		t = f
		u = j
		v = fX
		w = fY
		x = b3
		y = dF
		z = l
		A = c
		B = bB
		C = k
		D = b4
		E = n
		F = bC
		G = aj
		H = g
		I = i
		J = aa
		K = aJ
		L = p
		N = ab
		O = 31
		goto a
	}
	goto dg
gi:
	ut = m.G2
	uu = m.G2
	uv = *(*int32)(unsafe.Add(a, uint32(uu)))
	*(*int32)(unsafe.Add(a, uint32(ut))) = uv - 4
	uw = m.G2
	ux = *(*int32)(unsafe.Add(a, uint32(uw)))
	uy = *(*int32)(unsafe.Add(a, uint32(ux)))
	fZ = uy
	goto gj
gq:
	uM = m.G2
	uN = *(*int32)(unsafe.Add(a, uint32(uM)))
	*(*int32)(unsafe.Add(a, uint32(uN))) = 0
	uO = m.G2
	uP = m.G2
	uQ = *(*int32)(unsafe.Add(a, uint32(uP)))
	mz = 4
	*(*int32)(unsafe.Add(a, uint32(uO))) = uQ + mz
	uR = m.G2
	uS = *(*int32)(unsafe.Add(a, uint32(uR)))
	*(*int32)(unsafe.Add(a, uint32(uS))) = is
	uT = m.G2
	uU = m.G2
	uV = *(*int32)(unsafe.Add(a, uint32(uU)))
	*(*int32)(unsafe.Add(a, uint32(uT))) = uV + mz
	goto o
gk:
	uA = m.G2
	uB = m.G2
	uC = *(*int32)(unsafe.Add(a, uint32(uB)))
	*(*int32)(unsafe.Add(a, uint32(uA))) = uC - 4
	uD = m.G2
	uE = *(*int32)(unsafe.Add(a, uint32(uD)))
	uF = *(*int32)(unsafe.Add(a, uint32(uE)))
	mx = uF
	goto gl
gm:
	if fZ == 0 {
		goto o
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(fZ)+72))
	uH = int32(*(*uint8)(unsafe.Add(a, uint32(dJ)+28)))
	if uH&32 == 0 {
		is = dJ
		goto gn
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(dJ)+20))
	uI = *(*int32)(unsafe.Add(a, uint32(f0)+144))
	*(*int32)(unsafe.Add(a, uint32(f0)+144)) = dJ
	*(*int32)(unsafe.Add(a, uint32(dJ)+16)) = uI
	uJ = *(*int32)(unsafe.Add(a, uint32(f0)+128))
	*(*int32)(unsafe.Add(a, uint32(f0)+128)) = uJ - 1
	goto o
gp:
	m.StepsLeft = b - 1
	Fn1712(m, is)
	a = m.M
	b = m.StepsLeft
	uL = m.G1
	if uL == 1 {
		goto gq
	}
	goto o
dh:
	mA = b3
	goto di
dj:
	mB = 0
	*(*int32)(unsafe.Add(a, uint32(cB))) = mB
	mC = mB
	goto dk
dl:
	f1 = dW
	goto dm
dn:
	if f1 != 0 {
		dY = f1
		iu = cC
		dZ = b6
		f3 = n
		goto N
	}
	cD = *(*int32)(unsafe.Add(a, uint32(n)+72))
	u1 = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+28)))
	mD = 0
	mE = base.B2i32(u1&32 == mD)
	if mE != mD {
		it = mE
		f2 = cD
		goto do
	}
	dX = *(*int32)(unsafe.Add(a, uint32(cD)+20))
	mF = *(*int32)(unsafe.Add(a, uint32(dX)+144))
	*(*int32)(unsafe.Add(a, uint32(dX)+144)) = cD
	*(*int32)(unsafe.Add(a, uint32(cD)+16)) = mF
	u2 = *(*int32)(unsafe.Add(a, uint32(dX)+128))
	mG = u2 - 1
	*(*int32)(unsafe.Add(a, uint32(dX)+128)) = mG
	dY = mG
	iu = cD
	dZ = dX
	f3 = mF
	goto N
dp:
	m.StepsLeft = b - 1
	Fn1712(m, f2)
	a = m.M
	b = m.StepsLeft
	u4 = m.G1
	if u4 == 1 {
		q = bE
		r = d
		s = e
		t = f
		u = j
		v = bF
		w = it
		x = f2
		y = b5
		z = bG
		A = c
		B = bH
		C = k
		D = b6
		E = n
		F = bI
		G = bJ
		H = g
		I = i
		J = bK
		K = bL
		L = p
		N = bM
		O = 32
		goto a
	}
	goto dq
dr:
	iv = 1
	mH = p + iv
	iw = b5 & 255
	if iw != 0 {
		aG = bE
		jS = bF
		jT = dY
		jU = iw
		bf = iv
		cY = bG
		jV = bH
		cc = dZ
		jW = f3
		R = bI
		cd = bJ
		ce = bK
		cf = bL
		p = mH
		cg = bM
		goto aM
	}
	ix = iw
	iy = iv
	iz = mH
	goto ds
dt:
	je = bE
	gs = d
	gt = e
	gu = f
	gv = j
	gw = bF
	gx = dY
	gy = ix
	gz = iy
	gA = h
	cO = bG
	gB = c
	gC = bH
	gD = k
	gE = dZ
	gF = 0
	gG = bI
	gH = bJ
	gI = g
	gJ = i
	gK = bK
	gL = bL
	gM = iz
	gN = bM
	goto K
dv:
	iA = *(*int32)(unsafe.Add(a, uint32(g)+72))
	u8 = *(*int32)(unsafe.Add(a, uint32(iA)+20))
	u9 = int32(*(*uint8)(unsafe.Add(a, uint32(T)+19)))
	va = int32(*(*uint8)(unsafe.Add(a, uint32(iA)+28)))
	cF = u8
	f4 = base.B2i32(va&4 == 0)
	aW = u9
	bc = iA
	goto dw
dx:
	if f4 != 0 {
		cG = cF
		iD = f4
		iE = cE
		goto P
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(bc)+24))
	mK = *(*int32)(unsafe.Add(a, uint32(cF)+28))
	iB = base.B2i32(uint32(mK) < uint32(mJ))
	if uint32(mK) < uint32(mJ) {
		cG = cF
		iD = iB
		iE = cE
		goto P
	}
	mL = *(*int32)(unsafe.Add(a, uint32(cF)+104))
	mM = base.B2i32(mL == 0)
	if mL == 0 {
		mR = mM
		mS = iB
		mT = cE
		ba = i
		goto dL
	}
	f5 = mM
	f6 = iB
	goto dy
dz:
	m.StepsLeft = b - 1
	vd = Fn1746(m, bc)
	a = m.M
	b = m.StepsLeft
	ve = m.G1
	if ve == 1 {
		q = T
		r = d
		s = e
		t = f5
		u = f6
		v = cE
		w = aZ
		x = aW
		y = a0
		z = a1
		A = c
		B = a2
		C = bc
		D = a3
		E = bN
		F = a4
		G = a5
		H = g
		I = i
		J = a6
		K = a7
		L = a8
		N = a9
		O = 33
		goto a
	}
	iC = vd
	goto dA
dB:
	iF = *(*int32)(unsafe.Add(a, uint32(cG)+44))
	if iF != 0 {
		aE = iF
		aF = c
		goto b
	}
	mN = *(*int32)(unsafe.Add(a, uint32(cG)+156))
	vh = *(*int32)(unsafe.Add(a, uint32(cG)+168))
	cH = base.B2i32(uint32(mN) <= uint32(vh))
	d0 = mN
	f7 = iF
	goto dC
dD:
	mO = vi
	goto dE
dF:
	vj = m.G1
	if base.B2i32(vj == 0)|base.B2i32(h == 34) != 0 {
		goto gr
	}
	iG = f7
gs:
	vm = m.G1
	if vm == 0 {
		iI = cH
		iJ = d0
		d1 = iG
		goto O
	}
	iH = iG
	goto dG
gr:
	m.StepsLeft = b - 1
	vk = Fn1747(m, bc)
	a = m.M
	b = m.StepsLeft
	vl = m.G1
	if vl == 1 {
		q = T
		r = d
		s = e
		t = cH
		u = d0
		v = f7
		w = aZ
		x = aW
		y = a0
		z = a1
		A = c
		B = a2
		C = bc
		D = a3
		E = bN
		F = a4
		G = a5
		H = g
		I = i
		J = a6
		K = a7
		L = a8
		N = a9
		O = 34
		goto a
	}
	iG = vk
	goto gs
dH:
	m.StepsLeft = b - 1
	vo = Fn1748(m, bc)
	a = m.M
	b = m.StepsLeft
	vp = m.G1
	if vp == 1 {
		q = T
		r = d
		s = e
		t = cH
		u = d0
		v = iH
		w = aZ
		x = aW
		y = a0
		z = a1
		A = c
		B = a2
		C = bc
		D = a3
		E = bN
		F = a4
		G = a5
		H = g
		I = i
		J = a6
		K = a7
		L = a8
		N = a9
		O = 35
		goto a
	}
	mP = vo
	goto dI
dJ:
	if d1 != 0 {
		aE = d1
		aF = c
		goto b
	}
	vr = *(*int32)(unsafe.Add(a, uint32(T)+48))
	mQ = vr
	goto dK
dM:
	mU = ba + 1
	*(*int32)(unsafe.Add(a, uint32(T)+48)) = mU
	vt = *(*int32)(unsafe.Add(a, _consts[38]))
	vu = *(*int32)(unsafe.Add(a, uint32(T)+36))
	mV = base.I32_div_u_s(vt, vu)
	if mV == ba {
		goto gt
	}
	mX = mU
gu:
	vv = int32(*(*uint8)(unsafe.Add(a, uint32(T)+17)))
	mY = 0
	bd = base.B2i32(aW == mY)
	d2 = base.B2i32(vv == mY)
	bk = mX
	bl = mV
	goto dN
gt:
	mW = ba + 2
	*(*int32)(unsafe.Add(a, uint32(T)+48)) = mW
	mX = mW
	goto gu
dO:
	if d2 != 0 {
		b7 = d2
		cL = bk
		b8 = bc
		goto s
	}
	if 2 <= uint32(bk) {
		goto gv
	}
	m5 = d2
	f8 = 0
gw:
	if bk != f8 {
		b7 = m5
		cL = bk
		b8 = f8
		goto s
	}
	f9 = c + 92
	iK = f8
	goto dP
gv:
	mZ = 2
	m0 = bk - mZ
	vx = *(*int32)(unsafe.Add(a, uint32(T)+40))
	vy = base.I32_div_u_s(vx, int32(5))
	m1 = 1
	m2 = base.I32_rem_u_s(m0, vy+m1)
	m3 = m0 - m2
	if bl == m3+m1 {
		goto gx
	}
	m4 = mZ
gy:
	m5 = m2
	f8 = m4 + m3
	goto gw
gx:
	m4 = 3
	goto gy
dQ:
	m.StepsLeft = b - 1
	vA = Fn2006(m, T, bk, f9, bd)
	a = m.M
	b = m.StepsLeft
	vB = m.G1
	if vB == 1 {
		q = T
		r = d
		s = e
		t = bd
		u = f9
		v = bk
		w = aZ
		x = aW
		y = a0
		z = a1
		A = c
		B = a2
		C = iK
		D = a3
		E = bN
		F = a4
		G = a5
		H = bl
		I = ba
		J = a6
		K = a7
		L = a8
		N = a9
		O = 36
		goto a
	}
	d3 = vA
	goto dR
dS:
	if d3 != 0 {
		aE = d3
		aF = c
		goto b
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	vD = *(*int32)(unsafe.Add(a, uint32(m6)+72))
	cI = vD
	d4 = m6
	goto dT
dU:
	iL = 0
	vF = m.G1
	if vF == 2 {
		goto gz
	}
	bm = cI
	m7 = iL
	m8 = iL
gA:
	vN = m.G1
	if vN == 2 {
		goto gB
	}
	ga = iL
gC:
	vU = m.G1
	if vU == 0 {
		goto gD
	}
	gb = m7
	cJ = m8
gE:
	vX = m.G1
	if vX == 0 {
		goto gF
	}
	iN = gb
	iO = cJ
gG:
	vY = m.G1
	nd = 0
	if base.B2i32(vY == nd)|base.B2i32(ga == nd) != 0 {
		goto gH
	}
	iP = bm
gI:
	v1 = m.G1
	if v1 == 0 {
		goto gJ
	}
	cK = iP
	iQ = iN
	bO = iO
U:
	v2 = m.G1
	if v2 == 0 {
		goto gK
	}
	gc = iQ
gL:
	v4 = m.G1
	v5 = m.G1
	if v5 != 0 {
		goto gM
	}
	if gc != 0 {
		nj = gc
		goto gN
	}
	ne = *(*int32)(unsafe.Add(a, uint32(bO)+156))
	v6 = *(*int32)(unsafe.Add(a, uint32(bO)+168))
	gd = ne
	nf = base.B2i32(uint32(ne) <= uint32(v6))
gO:
	if nf != 0 {
		goto gP
	}
	ng = 1
gQ:
	if ng != 0 {
		goto gR
	}
	iS = cK
gS:
	wb = m.G1
	if base.B2i32(wb == 0)|base.B2i32(ga == 2) != 0 {
		goto gT
	}
	ni = gd
gU:
	nj = ni
gN:
	we = m.G1
	if we == 0 {
		goto gV
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	wo = m.G1
	if wo == 1 {
		q = T
		r = d
		s = e
		t = bd
		u = cI
		v = d3
		w = aZ
		x = aW
		y = a0
		z = a1
		A = c
		B = a2
		C = d4
		D = a3
		E = bN
		F = a4
		G = a5
		H = bl
		I = ba
		J = a6
		K = a7
		L = a8
		N = a9
		O = 37
		goto a
	}
	d6 = d5
	goto dV
gz:
	vG = m.G2
	vH = m.G2
	vI = *(*int32)(unsafe.Add(a, uint32(vH)))
	*(*int32)(unsafe.Add(a, uint32(vG))) = vI - 12
	vJ = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(vJ)))
	vK = *(*int32)(unsafe.Add(a, uint32(iM)))
	vL = *(*int32)(unsafe.Add(a, uint32(iM)+8))
	vM = *(*int32)(unsafe.Add(a, uint32(iM)+4))
	bm = vK
	m7 = vM
	m8 = vL
	goto gA
v:
	wf = m.G2
	wg = *(*int32)(unsafe.Add(a, uint32(wf)))
	*(*int32)(unsafe.Add(a, uint32(wg))) = iW
	wh = m.G2
	wi = m.G2
	wj = *(*int32)(unsafe.Add(a, uint32(wi)))
	*(*int32)(unsafe.Add(a, uint32(wh))) = wj + 4
	wk = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(wk)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iT
	*(*int32)(unsafe.Add(a, uint32(iX)+4)) = iU
	*(*int32)(unsafe.Add(a, uint32(iX)+8)) = iV
	wl = m.G2
	wm = m.G2
	wn = *(*int32)(unsafe.Add(a, uint32(wm)))
	*(*int32)(unsafe.Add(a, uint32(wl))) = wn + 12
	d5 = 0
	goto g
gB:
	vO = m.G2
	vP = m.G2
	vQ = *(*int32)(unsafe.Add(a, uint32(vP)))
	*(*int32)(unsafe.Add(a, uint32(vO))) = vQ - 4
	vR = m.G2
	vS = *(*int32)(unsafe.Add(a, uint32(vR)))
	vT = *(*int32)(unsafe.Add(a, uint32(vS)))
	ga = vT
	goto gC
gD:
	vV = *(*int32)(unsafe.Add(a, uint32(bm)+20))
	vW = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+28)))
	gb = base.B2i32(vW&4 == 0)
	cJ = vV
	goto gE
gF:
	if gb != 0 {
		cK = bm
		iQ = gb
		bO = cJ
		goto U
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(cJ)+28))
	na = *(*int32)(unsafe.Add(a, uint32(bm)+24))
	nb = base.B2i32(uint32(m9) < uint32(na))
	if uint32(m9) < uint32(na) {
		cK = bm
		iQ = nb
		bO = cJ
		goto U
	}
	nc = *(*int32)(unsafe.Add(a, uint32(cJ)+104))
	if nc != 0 {
		iN = nb
		iO = nc
		goto gG
	}
	d5 = 0
	goto g
gH:
	m.StepsLeft = b - 1
	vZ = Fn1746(m, bm)
	a = m.M
	b = m.StepsLeft
	v0 = m.G1
	if v0 == 1 {
		iT = bm
		iU = iN
		iV = iO
		iW = 0
		goto v
	}
	iP = vZ
	goto gI
gJ:
	d5 = iP
	goto g
gK:
	v3 = *(*int32)(unsafe.Add(a, uint32(bO)+44))
	gc = v3
	goto gL
gM:
	gd = gc
	nf = bO
	goto gO
gP:
	ng = v4
	goto gQ
gR:
	v7 = m.G1
	if base.B2i32(v7 == 0)|base.B2i32(ga == 1) != 0 {
		goto gW
	}
	iR = cK
gX:
	wa = m.G1
	if wa == 0 {
		goto gY
	}
	iS = iR
	goto gS
gW:
	m.StepsLeft = b - 1
	v8 = Fn1747(m, cK)
	a = m.M
	b = m.StepsLeft
	nh = 1
	v9 = m.G1
	if v9 == nh {
		iT = cK
		iU = gd
		iV = bO
		iW = nh
		goto v
	}
	iR = v8
	goto gX
gY:
	d5 = iR
	goto g
gT:
	m.StepsLeft = b - 1
	wc = Fn1748(m, iS)
	a = m.M
	b = m.StepsLeft
	wd = m.G1
	if wd == 1 {
		iT = iS
		iU = gd
		iV = bO
		iW = 2
		goto v
	}
	ni = wc
	goto gU
gV:
	d5 = nj
	goto g
dW:
	wq = m.G1
	if wq == 2 {
		goto gZ
	}
	ge = d4
g0:
	wx = m.G1
	if wx == 2 {
		goto g1
	}
	nk = 0
g2:
	wE = m.G1
	if wE == 0 {
		goto g3
	}
	iY = ge
g4:
	wI = m.G1
	nl = 0
	if base.B2i32(wI == nl)|base.B2i32(nk == nl) != 0 {
		goto g5
	}
p:
	wU = m.G1
	if wU == 1 {
		q = T
		r = d
		s = e
		t = bd
		u = cI
		v = d6
		w = aZ
		x = aW
		y = a0
		z = a1
		A = c
		B = a2
		C = d4
		D = a3
		E = bN
		F = a4
		G = a5
		H = bl
		I = ba
		J = a6
		K = a7
		L = a8
		N = a9
		O = 38
		goto a
	}
	goto dX
gZ:
	wr = m.G2
	ws = m.G2
	wt = *(*int32)(unsafe.Add(a, uint32(ws)))
	*(*int32)(unsafe.Add(a, uint32(wr))) = wt - 4
	wu = m.G2
	wv = *(*int32)(unsafe.Add(a, uint32(wu)))
	ww = *(*int32)(unsafe.Add(a, uint32(wv)))
	ge = ww
	goto g0
g6:
	wK = m.G2
	wL = *(*int32)(unsafe.Add(a, uint32(wK)))
	*(*int32)(unsafe.Add(a, uint32(wL))) = 0
	wM = m.G2
	wN = m.G2
	wO = *(*int32)(unsafe.Add(a, uint32(wN)))
	nm = 4
	*(*int32)(unsafe.Add(a, uint32(wM))) = wO + nm
	wP = m.G2
	wQ = *(*int32)(unsafe.Add(a, uint32(wP)))
	*(*int32)(unsafe.Add(a, uint32(wQ))) = iY
	wR = m.G2
	wS = m.G2
	wT = *(*int32)(unsafe.Add(a, uint32(wS)))
	*(*int32)(unsafe.Add(a, uint32(wR))) = wT + nm
	goto p
g1:
	wy = m.G2
	wz = m.G2
	wA = *(*int32)(unsafe.Add(a, uint32(wz)))
	*(*int32)(unsafe.Add(a, uint32(wy))) = wA - 4
	wB = m.G2
	wC = *(*int32)(unsafe.Add(a, uint32(wB)))
	wD = *(*int32)(unsafe.Add(a, uint32(wC)))
	nk = wD
	goto g2
g3:
	if ge == 0 {
		goto p
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(ge)+72))
	wF = int32(*(*uint8)(unsafe.Add(a, uint32(d7)+28)))
	if wF&32 == 0 {
		iY = d7
		goto g4
	}
	gf = *(*int32)(unsafe.Add(a, uint32(d7)+20))
	wG = *(*int32)(unsafe.Add(a, uint32(gf)+144))
	*(*int32)(unsafe.Add(a, uint32(gf)+144)) = d7
	*(*int32)(unsafe.Add(a, uint32(d7)+16)) = wG
	wH = *(*int32)(unsafe.Add(a, uint32(gf)+128))
	*(*int32)(unsafe.Add(a, uint32(gf)+128)) = wH - 1
	goto p
g5:
	m.StepsLeft = b - 1
	Fn1712(m, iY)
	a = m.M
	b = m.StepsLeft
	wJ = m.G1
	if wJ == 1 {
		goto g6
	}
	goto p
dY:
	if d6 != 0 {
		aE = d6
		aF = c
		goto b
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(T)+48))
	nn = d8 + 1
	*(*int32)(unsafe.Add(a, uint32(T)+48)) = nn
	wW = *(*int32)(unsafe.Add(a, _consts[38]))
	wX = *(*int32)(unsafe.Add(a, uint32(T)+36))
	wY = base.I32_div_u_s(wW, wX)
	if d8 != wY {
		b7 = cI
		cL = nn
		b8 = d8
		goto s
	}
	no = d8 + 2
	*(*int32)(unsafe.Add(a, uint32(T)+48)) = no
	np = no
	nq = d8
	goto dZ
d0:
	w0 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	nr = *(*int32)(unsafe.Add(a, uint32(w0)+56))
	ns = 16711935
	*(*int32)(unsafe.Add(a, uint32(nr)+28)) = base.I32_rotr(cL, int32(24))&ns | base.I32_rotr(cL&ns, int32(8))
	nt = *(*int32)(unsafe.Add(a, uint32(T)+48))
	*(*int32)(unsafe.Add(a, uint32(e))) = nt
	gg = nt
	d9 = nr
	goto d1
d2:
	m.StepsLeft = b - 1
	w2 = Fn2006(m, T, gg, d, bd)
	a = m.M
	b = m.StepsLeft
	w3 = m.G1
	if w3 == 1 {
		q = T
		r = d
		s = e
		t = bd
		u = b7
		v = gg
		w = aZ
		x = aW
		y = a0
		z = a1
		A = c
		B = a2
		C = b8
		D = a3
		E = d9
		F = a4
		G = a5
		H = bl
		I = ba
		J = a6
		K = a7
		L = a8
		N = a9
		O = 39
		goto a
	}
	ea = w2
	goto d3
d4:
	if ea != 0 {
		aE = ea
		aF = c
		goto b
	}
	w5 = *(*int32)(unsafe.Add(a, uint32(d)))
	w6 = *(*int32)(unsafe.Add(a, uint32(w5)+72))
	gh = w6
	goto d5
d6:
	iZ = 0
	w8 = m.G1
	if w8 == 2 {
		goto g7
	}
	bn = gh
	nu = iZ
	nv = iZ
g8:
	xg = m.G1
	if xg == 2 {
		goto g9
	}
	gi = iZ
ha:
	xn = m.G1
	if xn == 0 {
		goto hb
	}
	gj = nu
	cM = nv
hc:
	xq = m.G1
	if xq == 0 {
		goto hd
	}
	i1 = gj
	i2 = cM
he:
	xr = m.G1
	nA = 0
	if base.B2i32(xr == nA)|base.B2i32(gi == nA) != 0 {
		goto hf
	}
	i3 = bn
hg:
	xu = m.G1
	if xu == 0 {
		goto hh
	}
	cN = i3
	i4 = i1
	bP = i2
V:
	xv = m.G1
	if xv == 0 {
		goto hi
	}
	gk = i4
hj:
	xx = m.G1
	xy = m.G1
	if xy != 0 {
		goto hk
	}
	if gk != 0 {
		nG = gk
		goto hl
	}
	nB = *(*int32)(unsafe.Add(a, uint32(bP)+156))
	xz = *(*int32)(unsafe.Add(a, uint32(bP)+168))
	gl = nB
	nC = base.B2i32(uint32(nB) <= uint32(xz))
hm:
	if nC != 0 {
		goto hn
	}
	nD = 1
ho:
	if nD != 0 {
		goto hp
	}
	i6 = cN
hq:
	xE = m.G1
	if base.B2i32(xE == 0)|base.B2i32(gi == 2) != 0 {
		goto hr
	}
	nF = gl
hs:
	nG = nF
hl:
	xH = m.G1
	if xH == 0 {
		goto ht
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	xR = m.G1
	if xR == 1 {
		q = T
		r = d
		s = gh
		t = bd
		u = b7
		v = ea
		w = aZ
		x = aW
		y = a0
		z = a1
		A = c
		B = a2
		C = b8
		D = a3
		E = d9
		F = a4
		G = a5
		H = bl
		I = ba
		J = a6
		K = a7
		L = a8
		N = a9
		O = 40
		goto a
	}
	ec = eb
	goto d7
g7:
	w9 = m.G2
	xa = m.G2
	xb = *(*int32)(unsafe.Add(a, uint32(xa)))
	*(*int32)(unsafe.Add(a, uint32(w9))) = xb - 12
	xc = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(xc)))
	xd = *(*int32)(unsafe.Add(a, uint32(i0)))
	xe = *(*int32)(unsafe.Add(a, uint32(i0)+8))
	xf = *(*int32)(unsafe.Add(a, uint32(i0)+4))
	bn = xd
	nu = xf
	nv = xe
	goto g8
w:
	xI = m.G2
	xJ = *(*int32)(unsafe.Add(a, uint32(xI)))
	*(*int32)(unsafe.Add(a, uint32(xJ))) = ja
	xK = m.G2
	xL = m.G2
	xM = *(*int32)(unsafe.Add(a, uint32(xL)))
	*(*int32)(unsafe.Add(a, uint32(xK))) = xM + 4
	xN = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(xN)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = i7
	*(*int32)(unsafe.Add(a, uint32(jb)+4)) = i8
	*(*int32)(unsafe.Add(a, uint32(jb)+8)) = i9
	xO = m.G2
	xP = m.G2
	xQ = *(*int32)(unsafe.Add(a, uint32(xP)))
	*(*int32)(unsafe.Add(a, uint32(xO))) = xQ + 12
	eb = 0
	goto h
g9:
	xh = m.G2
	xi = m.G2
	xj = *(*int32)(unsafe.Add(a, uint32(xi)))
	*(*int32)(unsafe.Add(a, uint32(xh))) = xj - 4
	xk = m.G2
	xl = *(*int32)(unsafe.Add(a, uint32(xk)))
	xm = *(*int32)(unsafe.Add(a, uint32(xl)))
	gi = xm
	goto ha
hb:
	xo = *(*int32)(unsafe.Add(a, uint32(bn)+20))
	xp = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+28)))
	gj = base.B2i32(xp&4 == 0)
	cM = xo
	goto hc
hd:
	if gj != 0 {
		cN = bn
		i4 = gj
		bP = cM
		goto V
	}
	nw = *(*int32)(unsafe.Add(a, uint32(cM)+28))
	nx = *(*int32)(unsafe.Add(a, uint32(bn)+24))
	ny = base.B2i32(uint32(nw) < uint32(nx))
	if uint32(nw) < uint32(nx) {
		cN = bn
		i4 = ny
		bP = cM
		goto V
	}
	nz = *(*int32)(unsafe.Add(a, uint32(cM)+104))
	if nz != 0 {
		i1 = ny
		i2 = nz
		goto he
	}
	eb = 0
	goto h
hf:
	m.StepsLeft = b - 1
	xs = Fn1746(m, bn)
	a = m.M
	b = m.StepsLeft
	xt = m.G1
	if xt == 1 {
		i7 = bn
		i8 = i1
		i9 = i2
		ja = 0
		goto w
	}
	i3 = xs
	goto hg
hh:
	eb = i3
	goto h
hi:
	xw = *(*int32)(unsafe.Add(a, uint32(bP)+44))
	gk = xw
	goto hj
hk:
	gl = gk
	nC = bP
	goto hm
hn:
	nD = xx
	goto ho
hp:
	xA = m.G1
	if base.B2i32(xA == 0)|base.B2i32(gi == 1) != 0 {
		goto hu
	}
	i5 = cN
hv:
	xD = m.G1
	if xD == 0 {
		goto hw
	}
	i6 = i5
	goto hq
hu:
	m.StepsLeft = b - 1
	xB = Fn1747(m, cN)
	a = m.M
	b = m.StepsLeft
	nE = 1
	xC = m.G1
	if xC == nE {
		i7 = cN
		i8 = gl
		i9 = bP
		ja = nE
		goto w
	}
	i5 = xB
	goto hv
hw:
	eb = i5
	goto h
hr:
	m.StepsLeft = b - 1
	xF = Fn1748(m, i6)
	a = m.M
	b = m.StepsLeft
	xG = m.G1
	if xG == 1 {
		i7 = i6
		i8 = gl
		i9 = bP
		ja = 2
		goto w
	}
	nF = xF
	goto hs
ht:
	eb = nG
	goto h
d8:
	gm = gh
	goto d9
ea:
	if gm != 0 {
		gr = T
		goto ef
	}
	xU = *(*int32)(unsafe.Add(a, uint32(d)))
	gn = xU
	goto eb
ec:
	xW = m.G1
	if xW == 2 {
		goto hx
	}
	gp = gn
hy:
	x3 = m.G1
	if x3 == 2 {
		goto hz
	}
	nH = 0
hA:
	ya = m.G1
	if ya == 0 {
		goto hB
	}
	jc = gp
hC:
	ye = m.G1
	nI = 0
	if base.B2i32(ye == nI)|base.B2i32(nH == nI) != 0 {
		goto hD
	}
q:
	yq = m.G1
	if yq == 1 {
		q = gn
		r = d
		s = gm
		t = bd
		u = b7
		v = ec
		w = aZ
		x = aW
		y = a0
		z = a1
		A = c
		B = a2
		C = b8
		D = a3
		E = d9
		F = a4
		G = a5
		H = bl
		I = ba
		J = a6
		K = a7
		L = a8
		N = a9
		O = 41
		goto a
	}
	goto ed
hx:
	xX = m.G2
	xY = m.G2
	xZ = *(*int32)(unsafe.Add(a, uint32(xY)))
	*(*int32)(unsafe.Add(a, uint32(xX))) = xZ - 4
	x0 = m.G2
	x1 = *(*int32)(unsafe.Add(a, uint32(x0)))
	x2 = *(*int32)(unsafe.Add(a, uint32(x1)))
	gp = x2
	goto hy
hE:
	yg = m.G2
	yh = *(*int32)(unsafe.Add(a, uint32(yg)))
	*(*int32)(unsafe.Add(a, uint32(yh))) = 0
	yi = m.G2
	yj = m.G2
	yk = *(*int32)(unsafe.Add(a, uint32(yj)))
	nJ = 4
	*(*int32)(unsafe.Add(a, uint32(yi))) = yk + nJ
	yl = m.G2
	ym = *(*int32)(unsafe.Add(a, uint32(yl)))
	*(*int32)(unsafe.Add(a, uint32(ym))) = jc
	yn = m.G2
	yo = m.G2
	yp = *(*int32)(unsafe.Add(a, uint32(yo)))
	*(*int32)(unsafe.Add(a, uint32(yn))) = yp + nJ
	goto q
hz:
	x4 = m.G2
	x5 = m.G2
	x6 = *(*int32)(unsafe.Add(a, uint32(x5)))
	*(*int32)(unsafe.Add(a, uint32(x4))) = x6 - 4
	x7 = m.G2
	x8 = *(*int32)(unsafe.Add(a, uint32(x7)))
	x9 = *(*int32)(unsafe.Add(a, uint32(x8)))
	nH = x9
	goto hA
hB:
	if gp == 0 {
		goto q
	}
	ed = *(*int32)(unsafe.Add(a, uint32(gp)+72))
	yb = int32(*(*uint8)(unsafe.Add(a, uint32(ed)+28)))
	if yb&32 == 0 {
		jc = ed
		goto hC
	}
	gq = *(*int32)(unsafe.Add(a, uint32(ed)+20))
	yc = *(*int32)(unsafe.Add(a, uint32(gq)+144))
	*(*int32)(unsafe.Add(a, uint32(gq)+144)) = ed
	*(*int32)(unsafe.Add(a, uint32(ed)+16)) = yc
	yd = *(*int32)(unsafe.Add(a, uint32(gq)+128))
	*(*int32)(unsafe.Add(a, uint32(gq)+128)) = yd - 1
	goto q
hD:
	m.StepsLeft = b - 1
	Fn1712(m, jc)
	a = m.M
	b = m.StepsLeft
	yf = m.G1
	if yf == 1 {
		goto hE
	}
	goto q
ee:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	aE = ec
	aF = c
	goto b
eg:
	yt = int32(*(*uint8)(unsafe.Add(a, uint32(gr)+24)))
	if yt&12 == 0 {
		goto hF
	}
	jd = 0
	nK = *(*int32)(unsafe.Add(a, uint32(gr)+36))
	if nK == jd {
		aE = jd
		aF = c
		goto b
	}
	yu = *(*int32)(unsafe.Add(a, uint32(d)))
	yv = *(*int32)(unsafe.Add(a, uint32(yu)+56))
	base.MemoryFill(m, yv, int32(0), nK)
	aE = jd
	aF = c
	goto b
hF:
	aE = 0
	aF = c
	goto b
eh:
	nL = base.B2i32(cO == 0)
	if cO == 0 {
		eg = nL
		eh = gs
		ei = gt
		ej = gu
		ek = gv
		bQ = gw
		el = gx
		em = gy
		en = gz
		eo = gA
		ep = cO
		bR = gB
		eq = gC
		er = gD
		es = gE
		b9 = gF
		et = gG
		eu = gH
		ev = gI
		ew = gJ
		ex = gK
		ey = gL
		ez = gM
		eA = gN
		goto i
	}
	nM = nL
	goto ei
ej:
	ee = *(*int32)(unsafe.Add(a, uint32(ah)+72))
	yy = int32(*(*uint8)(unsafe.Add(a, uint32(ee)+28)))
	if yy&32 == 0 {
		gO = ee
		goto ek
	}
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+20))
	nN = *(*int32)(unsafe.Add(a, uint32(ef)+144))
	*(*int32)(unsafe.Add(a, uint32(ef)+144)) = ee
	*(*int32)(unsafe.Add(a, uint32(ee)+16)) = nN
	yz = *(*int32)(unsafe.Add(a, uint32(ef)+128))
	nO = yz - 1
	*(*int32)(unsafe.Add(a, uint32(ef)+128)) = nO
	eg = nO
	eh = ak
	ei = al
	ej = ef
	ek = am
	bQ = an
	el = ao
	em = ap
	en = aq
	eo = ar
	ep = ah
	bR = as
	eq = at
	er = nN
	es = au
	b9 = av
	et = aw
	eu = ax
	ev = ay
	ew = az
	ex = aA
	ey = aB
	ez = aC
	eA = aD
	goto i
el:
	m.StepsLeft = b - 1
	Fn1712(m, gO)
	a = m.M
	b = m.StepsLeft
	yB = m.G1
	if yB == 1 {
		q = gO
		r = ak
		s = al
		t = aL
		u = am
		v = an
		w = ao
		x = ap
		y = aq
		z = ah
		A = as
		B = at
		C = aM
		D = au
		E = av
		F = aw
		G = ax
		H = ay
		I = az
		J = aA
		K = aB
		L = aC
		N = aD
		O = 42
		goto a
	}
	goto em
en:
	if b9 == 0 {
		aE = bQ
		aF = bR
		goto b
	}
	eB = *(*int32)(unsafe.Add(a, uint32(b9)+72))
	yD = int32(*(*uint8)(unsafe.Add(a, uint32(eB)+28)))
	if yD&32 == 0 {
		jf = eB
		goto eo
	}
	gP = *(*int32)(unsafe.Add(a, uint32(eB)+20))
	yE = *(*int32)(unsafe.Add(a, uint32(gP)+144))
	*(*int32)(unsafe.Add(a, uint32(gP)+144)) = eB
	*(*int32)(unsafe.Add(a, uint32(eB)+16)) = yE
	yF = *(*int32)(unsafe.Add(a, uint32(gP)+128))
	*(*int32)(unsafe.Add(a, uint32(gP)+128)) = yF - 1
	aE = bQ
	aF = bR
	goto b
ep:
	m.StepsLeft = b - 1
	Fn1712(m, jf)
	a = m.M
	b = m.StepsLeft
	yH = m.G1
	if yH == 1 {
		q = jf
		r = eh
		s = ei
		t = ej
		u = ek
		v = bQ
		w = el
		x = em
		y = en
		z = ep
		A = bR
		B = eq
		C = er
		D = es
		E = b9
		F = et
		G = eu
		H = ev
		I = ew
		J = ex
		K = ey
		L = ez
		N = eA
		O = 43
		goto a
	}
	goto eq
er:
	m.G0 = aF + 96
	m.StepsLeft = b
	return aE
}
func Fn2525(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, nK, nL, nM, nN, nO, c, nP, nQ, nR, nS, nT, nU, nV, nW, nX int32
	var nY, nZ, n0, n1, n2, n3, n4, n5, n6, n7, n8, n9, oa, ob, oc, od int32
	var oe, of, og, oh, oi, oj, ok, ol, om, on, oo, aM, cL, jT, jU, jV int32
	var cB, bO, cC, bP, hM, bQ, jW, fo, jX, bR, fp, fq, jY, jZ, j0, hN int32
	var fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, op int32
	var oq, or, os, ot, ou, ov, fG, ow, ox, j1, fH, cM, oy, j2, oz, oA int32
	var oB, oC, fI, oD, em, bS, fJ, en, eo, dx, cN, oE, fK, j3, oF, j4 int32
	var dy, ep, dz, fL, oG, hO, oH, j5, oI, oJ, hP, oK, hQ, eq, fM, er int32
	var j6, hR, hS, hT, oL, oM, fN, fO, hU, j7, oN, hV, hW, oO, j8, hX int32
	var j9, ka, kb, kc, kd, ke, hY, kf, fP, dA, hZ, oP, kg, fQ, kh, ki int32
	var fR, es, kj, et, dB, eu, dC, dD, dE, kk, ev, ew, ex, ey, ez, eA int32
	var oQ, kl, fS, fT, fU, fV, fW, fX, eB, h0, km, oR, fY, kn, ko, oS int32
	var fZ, h1, eC, h2, f0, f1, h3, h4, cO, eD, h5, dF, cP, cQ, oT, kp int32
	var oU, oV, cR, oW, h6, oX, h7, h8, kq, cD, kr, h9, ia, ib, ic, id int32
	var oY, ie, ig, oZ, ks, kt, ih, ii, o0, ku, kv, kw, ij, ik, il, im int32
	var in, f2, io, o1, kx, f3, ky, kz, f4, kA, kB, kC, kD, kE, kF, kG int32
	var kH, kI, kJ, kK, kL, kM, f5, kN, cE, f6, f7, f8, f9, ga, gb, kO int32
	var dG, gc, gd, eE, ge, gf, gg, gh, gi, gj, gk, bT, gl, gm, gn, gp int32
	var eF, gq, gr, gs, gt, gu, gv, eG, gw, gx, o2, kP, gy, kQ, kR, ip int32
	var kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1, gz, iq, k2, k3, ir, is int32
	var it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH, iI int32
	var iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, o3 int32
	var k4, gA, iY, o4, k5, h, j, k6, V, eH, gB, eI, eJ, g, F, l int32
	var G, dH, n, H, I, J, i, K, q, k, v, L, aN, N, O, o int32
	var P, w, Q, x, y, s, z, R, A, B, o5, gC, o6, o7, eK, o8 int32
	var o9, pa, bD, bE, pb, pc, bI, bJ, cS, pd, pe, dI, k7, pf, gD, gE int32
	var iZ, aT, gF, pg, ph, pi, gG, eL, eM, pj, pk, k8, pl, i0, pm, k9 int32
	var la, lb, pn, S, lc, ld, po, le, lf, pp, pq, pr, gH, lg, lh, li int32
	var i1, lj, lk, ll, lm, i2, ps, ln, lo, gI, lp, lq, lr, i3, ls, lt int32
	var lu, lv, i4, pt, lw, i5, lx, ly, lz, lA, lB, lC, lD, gJ, lE, lF int32
	var lG, i6, lH, lI, lJ, pu, lK, lL, eN, cT, cU, pv, pw, i7, T, t int32
	var aX, U, lM, px, lN, gK, py, lO, i8, gL, gM, pz, gN, pA, i9, pB int32
	var lP, pC, pD, lQ, lR, pE, pF, pG, pH, pI, pJ, eO, aY, dJ, bF, lS int32
	var lT, lU, lV, lW, ja, pK, pL, jb, jc, lX, lY, lZ, cF, jd, gO, eP int32
	var gP, je, pM, l2, l3, l4, gQ, cV, eQ, l5, eR, gR, l6, gS, pN, gT int32
	var pO, l7, l8, gU, bU, bV, eS, dK, pP, l9, eT, ma, jf, eU, jg, jh int32
	var mb, mc, pQ, ji, jj, jk, md, me, mf, mg, mh, mi, mj, mk, ml, mm int32
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB int32
	var aC, aD, aE, aF, pR, jl, mn, bW, dL, mo, jm, eV, dM, dN, dO, jn int32
	var dP, bX, bG, eW, dQ, eX, dR, dS, bY, dT, dU, dV, dW, gV, dX, gW int32
	var dY, dZ, eY, d0, jo, d1, d2, d3, d4, d5, d6, d7, pS, mp, gX, mq int32
	var mr, gY, eZ, pT, ms, mt, gZ, mu, jp, jq, g0, g1, g2, g3, pU, e0 int32
	var g4, mv, g5, g6, g7, cG, mw, mx, my, mz, g8, mA, pV, pW, mB, e1 int32
	var mC, pX, g9, mD, mE, mF, mG, ha, mH, mI, mJ, mK, mL, mM, mN, mO int32
	var mP, mQ, mR, mS, f, d8, jr, d9, e2, ea, bZ, b0, hb, r, u, C int32
	var b1, p, b2, b3, b4, b5, bK, b6, b7, b8, b9, ca, cb, cc, cd, ce int32
	var cf, cg, ch, ci, cj, ck, cl, cm, cn, pY, pZ, eb, p0, p1, mT, mU int32
	var p2, p3, p4, hc, hd, e3, e4, p5, p6, p7, he, p8, p9, hf, mV, qa int32
	var mW, mX, e5, ec, e6, bL, qb, mY, qc, mZ, hg, aO, cW, qd, m0, m1 int32
	var js, aU, co, qe, m2, m3, qf, hh, qg, jt, qh, qi, hi, hj, ed, m4 int32
	var hk, qj, hl, hm, e7, e8, qk, ql, qm, ju, qn, m5, qo, m6, qp, m7 int32
	var m8, qq, m9, cX, e9, ee, qr, qs, qt, qu, na, nb, aV, aP, D, aG int32
	var aW, aH, qv, qw, qx, qy, nc, qz, hn, fa, fb, qA, qB, qC, ho, qD int32
	var qE, qF, qG, qH, cp, cq, ef, cr, cs, ct, qI, qJ, nd, hp, aQ, qK int32
	var qL, qM, qN, qO, qP, ne, nf, jv, qQ, qR, qS, jw, qT, qU, hq, qV int32
	var qW, hr, qX, qY, qZ, jx, q0, q1, q2, q3, q4, ng, nh, ni, jy, q5 int32
	var q6, hs, q7, q8, q9, fc, cY, cZ, fd, c0, c1, c2, c3, c4, E, c5 int32
	var c6, c7, bH, c8, c9, da, db, cu, dc, dd, de, df, dg, dh, di, dj int32
	var dk, dl, dm, dn, do, dp, dq, dr, ds, dt, ra, rb, rc, nj, ht, aR int32
	var rd, re, rf, rg, rh, ri, nk, nl, jz, rj, rk, rl, jA, rm, rn, hu int32
	var ro, rp, hv, rq, rr, rs, jB, rt, ru, rv, rw, rx, nm, nn, no, np int32
	var ry, rz, jC, rA, rB, cv, rC, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int32
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn int32
	var bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, rD, rE, rF, rG int32
	var rH, rI, d, rJ, rK, rL int32
	var jD, rM, rN, rO, nq, cw, cH, fe, ff, eg, cI, cJ, nr, jE, fg, fh int64
	var fi, jF, ns, eh, ei, fj, fk, hw, hx, fl, hy, hz, hA, hB, hC, hD int64
	var jG, jH, jI, cK, nt, jJ, rP, nu, bM, fm, aS, rQ, hE, jK, nv, hF int64
	var jL, nw, jM, nx, hG, ny, hH, jN, nz, hI, jO, nA, jP, nB, hJ, nC int64
	var nD, nE, jQ, nF, hK, jR, nG, jS, nH, fn, aI, bN, rR, hL, cx, rS int64
	var rT, rU, nI, nJ, aJ, aK, aL, ej, ek, el, cy, cz, cA, rV, rW, rX int64
	var du, dv, dw, bA, bB, bC int64
	_, _, _, _ = q1, q3, ru, rw
	e = 0
	jD = 0
	nK = m.G1
	if nK == 2 {
		goto F
	}
	aM = l0
	cL = l1
	jT = e
	jU = e
	jV = e
	cB = e
	bO = e
	cC = e
	bP = e
	hM = e
	bQ = e
	jW = e
	fo = e
	jX = e
	bR = e
	fp = e
	fq = e
	jY = e
	jZ = e
	j0 = e
	hN = e
	fr = e
	fs = e
	ft = e
	fu = e
	fv = e
	fw = e
	fx = e
	fy = e
	fz = e
	fA = e
	fB = e
	fC = e
	fD = e
	fE = e
	fF = e
	nq = jD
	cw = jD
	cH = jD
G:
	op = m.G1
	if op == 2 {
		goto H
	}
	fG = e
I:
	ow = m.G1
	if ow == 0 {
		goto J
	}
	fZ = jT
	h1 = jU
	eC = jV
	h2 = cB
	f0 = bO
	f1 = cC
	h3 = bP
	h4 = bQ
	cO = jW
	eD = jX
	h5 = bR
	dF = jY
	cP = jZ
	cQ = j0
	fl = nq
	hy = cw
	hz = cH
K:
	oT = m.G1
	kp = 0
	if base.B2i32(oT == kp)|base.B2i32(fG == kp) != 0 {
		goto L
	}
	cR = hM
M:
	oW = m.G1
	if oW != 0 {
		goto N
	}
	h6 = base.B2i32(cR == 0)
O:
	oX = m.G1
	if oX == 0 {
		goto P
	}
	ik = h6
	il = h1
	im = h2
	in = h3
	f2 = h5
	io = hN
Q:
	o1 = m.G1
	if o1 == 0 {
		goto R
	}
	kA = il
	kB = fp
	kC = fr
	kD = fs
	kE = ft
	kF = fu
	kG = fw
	kH = fz
	kI = fA
	kJ = fB
	kK = fC
	kL = fD
S:
	kM = aM
	f5 = cL
	kN = ik
	cE = kA
	f6 = eC
	f7 = im
	f8 = f0
	f9 = f1
	ga = in
	gb = cR
	kO = h4
	dG = cO
	gc = fo
	gd = eD
	eE = f2
	ge = fG
	gf = kB
	gg = fq
	gh = dF
	gi = cP
	gj = cQ
	gk = io
	bT = kC
	gl = kD
	gm = kE
	gn = kF
	gp = fv
	eF = kG
	gq = fx
	gr = fy
	gs = kH
	gt = kI
	gu = kJ
	gv = kK
	eG = kL
	gw = fE
	gx = fF
	hB = fl
	hC = hy
	hD = hz
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o2 = m.G1
	if o2 == 0 {
		goto U
	}
	kT = kN
	kU = ga
	kV = kO
	kW = gg
	kX = gp
	kY = gq
	kZ = gr
	k0 = gw
	k1 = gx
V:
	gz = kM
	iq = f5
	k2 = kT
	k3 = cE
	ir = f6
	is = f7
	it = f8
	iu = f9
	iv = kU
	iw = gb
	ix = kV
	iy = dG
	iz = gc
	iA = gd
	iB = eE
	iC = ge
	iD = gf
	iE = kW
	iF = gh
	iG = gi
	iH = gj
	iI = gk
	iJ = bT
	iK = gl
	iL = gm
	iM = gn
	iN = kX
	iO = eF
	iP = kY
	iQ = kZ
	iR = gs
	iS = gt
	iT = gu
	iU = gv
	iV = eG
	iW = k0
	iX = k1
	jG = hB
	jH = hC
	jI = hD
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o3 = m.G1
	if o3 == 0 {
		goto X
	}
	gA = k2
	iY = k3
Y:
	o4 = m.G1
	if gA != 0 {
		goto Z
	}
	k5 = 1
aa:
	if k5 != 0 {
		goto ab
	}
	bW = gz
	dL = iq
	mo = gA
	jm = iY
	eV = ir
	dM = is
	dN = it
	dO = iu
	jn = iv
	dP = iw
	bX = ix
	bG = iy
	eW = iz
	dQ = iA
	eX = iB
	dR = iC
	dS = iD
	bY = iE
	dT = iF
	dU = iG
	dV = iH
	dW = iI
	gV = iJ
	dX = iK
	gW = iL
	dY = iM
	dZ = iN
	eY = iO
	d0 = iP
	jo = iQ
	d1 = iR
	d2 = iS
	d3 = iT
	d4 = iU
	d5 = iV
	d6 = iW
	d7 = iX
	ej = jG
	ek = jH
	el = jI
ac:
	pS = m.G1
	if pS == 0 {
		goto ad
	}
	mr = mo
	gY = jn
	eZ = jo
ae:
	pT = m.G1
	if pT == 0 {
		goto af
	}
	jp = mr
	jq = jm
	g0 = eX
	g1 = gV
	g2 = gW
	g3 = eY
ag:
	pU = m.G1
	if pU == 0 {
		goto ah
	}
	mK = jp
	mL = jq
	mM = eV
	mN = dM
	mO = dN
	mP = dO
	mQ = gY
	mR = eW
	mS = d0
ai:
	f = bW
	d8 = dL
	jr = mK
	d9 = mL
	e2 = mM
	ea = mN
	bZ = mO
	b0 = mP
	hb = mQ
	r = dP
	u = bX
	C = bG
	b1 = mR
	p = dQ
	b2 = g0
	b3 = dR
	b4 = dS
	b5 = bY
	bK = dT
	b6 = dU
	b7 = dV
	b8 = dW
	b9 = g1
	ca = dX
	cb = g2
	cc = dY
	cd = dZ
	ce = g3
	cf = mS
	cg = eZ
	ch = d1
	ci = d2
	cj = d3
	ck = d4
	cl = d5
	cm = d6
	cn = d7
	cy = ej
	cz = ek
	cA = el
r:
	pY = m.G1
	if pY == 0 {
		goto aj
	}
	eb = jr
ak:
	p0 = m.G1
	if p0 == 0 {
		goto al
	}
	hc = d8
	hd = eb
	e3 = d9
	e4 = ea
am:
	p5 = m.G1
	if base.B2i32(p5 == 0)|base.B2i32(b3 == 2) != 0 {
		goto an
	}
	he = hc
ao:
	p8 = m.G1
	if p8 == 0 {
		goto ap
	}
	mW = he
	mX = hd
aq:
	e5 = mW
	ec = mX
	e6 = e3
	bL = e4
h:
	qb = m.G1
	if qb == 0 {
		goto ar
	}
	hg = e5
	aO = e6
	cW = hb
as:
	qd = m.G1
	if qd == 0 {
		goto at
	}
	js = hg
	aU = ec
	co = e2
au:
	qe = m.G1
	if qe == 0 {
		goto av
	}
	hh = js
aw:
	qg = m.G1
	if qg == 0 {
		goto ax
	}
	hl = hh
	hm = co
	e7 = bL
	e8 = cW
ay:
	qk = m.G1
	if base.B2i32(qk == 0)|base.B2i32(b3 == 3) != 0 {
		goto az
	}
	ju = hl
aA:
	qn = m.G1
	if qn == 0 {
		goto aB
	}
	m9 = ju
	cX = hm
	e9 = e7
	ee = e8
aC:
	qr = m.G1
	if qr == 0 {
		goto aD
	}
	nb = m9
aE:
	aV = nb
	aP = aU
	D = aO
	aG = cX
	aW = e9
	aH = ee
c:
	qv = m.G1
	if qv == 0 {
		goto aF
	}
	hn = aV
	fa = aP
	fb = aW
aG:
	qA = m.G1
	if base.B2i32(qA == 0)|base.B2i32(b3 == 4) != 0 {
		goto aH
	}
	ho = hn
aI:
	qD = m.G1
	if qD == 0 {
		goto aJ
	}
aK:
	cp = ho
	cq = fa
	ef = D
	cr = aG
	cs = fb
	ct = aH
f:
	qI = m.G1
	if qI == 0 {
		goto aL
	}
	hp = f
	aQ = ef
aM:
	qK = m.G1
	if qK == 0 {
		goto aN
	}
	jv = hp
aO:
	qQ = m.G1
	if base.B2i32(qQ == 0)|base.B2i32(b3 == 5) != 0 {
		goto aP
	}
aQ:
	qS = m.G1
	if qS == 0 {
		cv = p
		goto d
	}
	jw = jv
s:
	qT = m.G1
	if qT == 0 {
		goto aR
	}
	hq = jw
aS:
	qV = m.G1
	if qV == 0 {
		goto aT
	}
	hr = hq
aU:
	qX = m.G1
	if base.B2i32(qX == 0)|base.B2i32(b3 == 6) != 0 {
		goto aV
	}
	jx = aQ
aW:
	q0 = m.G1
	if q0 == 0 {
		goto aX
	}
	nh = hr
aY:
	ni = nh
	jy = jx
aZ:
	q5 = m.G1
	if q5 == 0 {
		goto a0
	}
	hs = ni
a1:
	q7 = m.G1
	if base.B2i32(q7 == 0)|base.B2i32(b3 == 7) != 0 {
		goto a2
	}
a3:
	q9 = m.G1
	if q9 == 0 {
		cv = p
		goto d
	}
	fc = hs
	cY = cp
	cZ = cq
	fd = jy
	c0 = cr
	c1 = cs
	c2 = bZ
	c3 = b0
	c4 = ct
	E = r
	c5 = u
	c6 = C
	c7 = b1
	bH = p
	c8 = b2
	c9 = b3
	da = b4
	db = b5
	cu = bK
	dc = b6
	dd = b7
	de = b8
	df = b9
	dg = ca
	dh = cb
	di = cc
	dj = cd
	dk = ce
	dl = cf
	dm = cg
	dn = ch
	do = ci
	dp = cj
	dq = ck
	dr = cl
	ds = cm
	dt = cn
	du = cy
	dv = cz
	dw = cA
m:
	ra = m.G1
	if base.B2i32(ra == 0)|base.B2i32(c9 == 8) != 0 {
		goto a4
	}
a5:
	rc = m.G1
	if rc == 0 {
		goto a6
	}
	ht = fc
	aR = fd
a7:
	rd = m.G1
	if rd == 0 {
		goto a8
	}
	jz = ht
a9:
	rj = m.G1
	if base.B2i32(rj == 0)|base.B2i32(c9 == 9) != 0 {
		goto ba
	}
bb:
	rl = m.G1
	if rl == 0 {
		cv = bH
		goto d
	}
	jA = jz
t:
	rm = m.G1
	if rm == 0 {
		goto bc
	}
	hu = jA
bd:
	ro = m.G1
	if ro == 0 {
		goto be
	}
	hv = hu
bf:
	rq = m.G1
	if base.B2i32(rq == 0)|base.B2i32(c9 == 10) != 0 {
		goto bg
	}
	jB = aR
bh:
	rt = m.G1
	if rt == 0 {
		goto bi
	}
	nn = hv
bj:
	no = nn
	np = jB
bk:
	ry = m.G1
	if ry == 0 {
		goto bl
	}
	jC = no
bm:
	rA = m.G1
	if base.B2i32(rA == 0)|base.B2i32(c9 == 11) != 0 {
		goto bn
	}
bo:
	cv = bH
d:
	rC = m.G1
	if rC == 0 {
		goto bp
	}
bq:
	m.StepsLeft = b
	return
F:
	nL = m.G2
	nM = m.G2
	nN = *(*int32)(unsafe.Add(a, uint32(nM)))
	*(*int32)(unsafe.Add(a, uint32(nL))) = nN - 168
	nO = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(nO)))
	nP = *(*int32)(unsafe.Add(a, uint32(c)))
	nQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	nR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	nS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	nT = *(*int32)(unsafe.Add(a, uint32(c)+20))
	nU = *(*int32)(unsafe.Add(a, uint32(c)+24))
	nV = *(*int32)(unsafe.Add(a, uint32(c)+28))
	rM = *(*int64)(unsafe.Add(a, uint32(c)+32))
	nW = *(*int32)(unsafe.Add(a, uint32(c)+40))
	nX = *(*int32)(unsafe.Add(a, uint32(c)+44))
	nY = *(*int32)(unsafe.Add(a, uint32(c)+48))
	nZ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	n0 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	n1 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	n2 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	rN = *(*int64)(unsafe.Add(a, uint32(c)+68))
	n3 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	n4 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	n5 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	n6 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	n7 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	n8 = *(*int32)(unsafe.Add(a, uint32(c)+96))
	n9 = *(*int32)(unsafe.Add(a, uint32(c)+100))
	rO = *(*int64)(unsafe.Add(a, uint32(c)+104))
	oa = *(*int32)(unsafe.Add(a, uint32(c)+112))
	ob = *(*int32)(unsafe.Add(a, uint32(c)+116))
	oc = *(*int32)(unsafe.Add(a, uint32(c)+120))
	od = *(*int32)(unsafe.Add(a, uint32(c)+124))
	oe = *(*int32)(unsafe.Add(a, uint32(c)+128))
	of = *(*int32)(unsafe.Add(a, uint32(c)+132))
	og = *(*int32)(unsafe.Add(a, uint32(c)+136))
	oh = *(*int32)(unsafe.Add(a, uint32(c)+140))
	oi = *(*int32)(unsafe.Add(a, uint32(c)+144))
	oj = *(*int32)(unsafe.Add(a, uint32(c)+148))
	ok = *(*int32)(unsafe.Add(a, uint32(c)+152))
	ol = *(*int32)(unsafe.Add(a, uint32(c)+156))
	om = *(*int32)(unsafe.Add(a, uint32(c)+160))
	on = *(*int32)(unsafe.Add(a, uint32(c)+164))
	oo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = nP
	cL = oo
	jT = nQ
	jU = nR
	jV = nS
	cB = nT
	bO = nU
	cC = nV
	bP = nW
	hM = nX
	bQ = nY
	jW = nZ
	fo = n0
	jX = n1
	bR = n2
	fp = n3
	fq = n4
	jY = n5
	jZ = n6
	j0 = n7
	hN = n8
	fr = n9
	fs = oa
	ft = ob
	fu = oc
	fv = od
	fw = oe
	fx = of
	fy = og
	fz = oh
	fA = oi
	fB = oj
	fC = ok
	fD = ol
	fE = om
	fF = on
	nq = rM
	cw = rN
	cH = rO
	goto G
b:
	rD = m.G2
	rE = *(*int32)(unsafe.Add(a, uint32(rD)))
	*(*int32)(unsafe.Add(a, uint32(rE))) = bz
	rF = m.G2
	rG = m.G2
	rH = *(*int32)(unsafe.Add(a, uint32(rG)))
	*(*int32)(unsafe.Add(a, uint32(rF))) = rH + 4
	rI = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(rI)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a2
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = a3
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = a4
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = a5
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = a6
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bA
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = a7
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = a8
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = a9
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ba
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = bb
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = bc
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = bd
	*(*int64)(unsafe.Add(a, uint32(d)+68)) = bB
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = be
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = bf
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = bg
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = bh
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = bi
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = bj
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = bk
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = bC
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = bl
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = bm
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = bn
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = bo
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = bp
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = bq
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = br
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = bs
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = bt
	*(*int32)(unsafe.Add(a, uint32(d)+148)) = bu
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = bv
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = bw
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = bx
	*(*int32)(unsafe.Add(a, uint32(d)+164)) = by
	rJ = m.G2
	rK = m.G2
	rL = *(*int32)(unsafe.Add(a, uint32(rK)))
	*(*int32)(unsafe.Add(a, uint32(rJ))) = rL + 168
	m.StepsLeft = b
	return
H:
	oq = m.G2
	or = m.G2
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	*(*int32)(unsafe.Add(a, uint32(oq))) = os - 4
	ot = m.G2
	ou = *(*int32)(unsafe.Add(a, uint32(ot)))
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	fG = ov
	goto I
J:
	ox = m.G0
	j1 = ox - 16
	m.G0 = j1
	fH = *(*int32)(unsafe.Add(a, uint32(aM)))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+44)))
	if uint32(cM) < 2 {
		fS = cB
		fT = bO
		fU = cC
		fV = bP
		fW = bQ
		fX = bR
		hw = cw
		hx = cH
		eB = 1
		goto n
	}
	if cM == 2 {
		fS = cB
		fT = bO
		fU = cC
		fV = bP
		fW = bQ
		fX = bR
		hw = cw
		hx = cH
		eB = 5
		goto n
	}
	oy = *(*int32)(unsafe.Add(a, uint32(fH)+40))
	if oy != 0 {
		fS = cB
		fT = bO
		fU = cC
		fV = bP
		fW = bQ
		fX = bR
		hw = cw
		hx = cH
		eB = 1
		goto n
	}
	if uint32(cM) < 4 {
		ev = cB
		ew = bO
		ex = cC
		ey = bP
		ez = bQ
		eA = bR
		fj = cw
		fk = cH
		goto i
	}
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+48)))
	if j2&16 != 0 {
		ev = cB
		ew = bO
		ex = cC
		ey = bP
		ez = bQ
		eA = bR
		fj = cw
		fk = cH
		goto i
	}
	oz = *(*int32)(unsafe.Add(a, uint32(fH)))
	oA = int32(*(*uint8)(unsafe.Add(a, uint32(oz)+123)))
	if oA&32 != 0 {
		ev = cB
		ew = bO
		ex = cC
		ey = bP
		ez = bQ
		eA = bR
		fj = cw
		fk = cH
		goto i
	}
	oB = j2 | 16
	*(*uint8)(unsafe.Add(a, uint32(aM)+48)) = uint8(oB)
	oC = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	fI = oC + 8
	oD = *(*int32)(unsafe.Add(a, uint32(aM)+60))
	em = oD
	bS = 0
	fJ = bO
	en = bP
	eo = bQ
	dx = bR
	fe = 1
	ff = cw
	eg = 0
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = fI + bS*48
	oE = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+12)))
	if oE&34 != 0 {
		goto bs
	}
	if em != 0 {
		dy = em
		goto u
	}
	et = 0
	dB = fJ
	eu = cN
	dC = en
	dD = eo
	dE = dx
	eh = ff
	ei = eg
j:
	kk = bS + 1
	if cM != kk {
		em = et
		bS = kk
		fJ = dB
		en = dC
		eo = dD
		dx = dE
		fe = fe << 1
		ff = eh
		eg = ei
		goto br
	}
	ev = fI
	ew = dB
	ex = eu
	ey = dC
	ez = dD
	eA = dE
	fj = eh
	fk = ei
i:
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+48)))
	if oQ&32 != 0 {
		goto bt
	}
	kl = 12
bu:
	fS = ev
	fT = ew
	fU = ex
	fV = ey
	fW = ez
	fX = eA
	hw = fj
	hx = fk
	eB = kl
n:
	h0 = 0
	if cL == h0 {
		fY = h0
		goto v
	}
	km = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	if km == 0 {
		fY = h0
		goto v
	}
	oR = *(*int32)(unsafe.Add(a, uint32(km)))
	fY = oR
v:
	kn = cM << 2
	ko = (fY + eB*(kn+32)) << 1
	oS = *(*int32)(unsafe.Add(a, uint32(fH)))
	fZ = oS
	h1 = ko
	eC = kn
	h2 = fS
	f0 = fT
	f1 = fU
	h3 = fV
	h4 = fW
	cO = cM
	eD = j1
	h5 = fX
	dF = fH
	cP = fY
	cQ = eB
	fl = base.I64_extend_i32_s(ko)
	hy = hw
	hz = hx
	goto K
u:
	ep = dy
	dz = 0
	fL = dx
	cI = 0
	cJ = eg
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oG = int32(*(*uint8)(unsafe.Add(a, uint32(ep)+16)))
	hO = oG*48 + fI
	oH = int32(*(*uint8)(unsafe.Add(a, uint32(hO)+12)))
	j5 = oH & 34
	if j5 == 0 {
		goto bw
	}
	hR = dz
	hS = j5
	hT = fL
	fi = cI
	jF = cJ
bx:
	if hR < 3 {
		et = dy
		dB = hR
		eu = cN
		dC = hO
		dD = hS
		dE = hT
		eh = fi
		ei = jF
		goto j
	}
	oL = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+48)))
	oM = oL | 32
	*(*uint8)(unsafe.Add(a, uint32(aM)+48)) = uint8(oM)
	fN = dy
	fO = 32768
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(fN)+16)))
	j7 = base.B2i32(uint32(hU) < uint32(bS))
	if j7 == 0 {
		goto bz
	}
	hX = fO
	j9 = j7
bA:
	ka = *(*int32)(unsafe.Add(a, uint32(fN)+56))
	if ka != 0 {
		fN = ka
		fO = hX
		goto by
	}
	kb = hX
	kc = j9
bB:
	kd = base.I32_extend16_s(kb) + 1
	ke = 32767
	if kd < ke {
		goto bC
	}
	hY = ke
bD:
	kf = -32768
	if kf < hY {
		goto bE
	}
	fP = kf
bF:
	dA = dy
	hZ = kc
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ns = *(*int64)(unsafe.Add(a, uint32(dA)+8))
	oP = base.B2i32(fi&ns == 0)
	if fi&ns == 0 {
		fR = oP
		es = hZ
		goto o
	}
	kg = int32(*(*uint16)(unsafe.Add(a, uint32(dA)+44)))
	if kg != 0 {
		fR = kg
		es = hZ
		goto o
	}
	fQ = base.I32_extend16_s(fP)
	kh = int32(*(*int16)(unsafe.Add(a, uint32(dA)+20)))
	ki = base.B2i32(fQ <= kh)
	if fQ <= kh {
		fR = ki
		es = fQ
		goto o
	}
	*(*uint16)(unsafe.Add(a, uint32(dA)+20)) = uint16(fP)
	fR = ki
	es = fQ
o:
	kj = *(*int32)(unsafe.Add(a, uint32(dA)+56))
	if kj != 0 {
		dA = kj
		hZ = es
		goto bG
	}
	et = dy
	dB = fR
	eu = es
	dC = fP
	dD = hS
	dE = hT
	eh = fi
	ei = jF
	goto j
bs:
	if uint32(cM) < uint32(bS+3) {
		ev = fI
		ew = fJ
		ex = cN
		ey = en
		ez = eo
		eA = dx
		fj = ff
		fk = eg
		goto i
	}
	if em == 0 {
		goto bH
	}
	fK = em
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(fK)+16)))
	oF = base.B2i32(uint32(bS&255) < uint32(j3))
	if uint32(bS&255) < uint32(j3) {
		dy = fK
		goto u
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(fK)+56))
	if j4 != 0 {
		fK = j4
		goto bI
	}
	et = 0
	dB = oF
	eu = cN
	dC = en
	dD = eo
	dE = dx
	eh = ff
	ei = eg
	goto j
bH:
	et = 0
	dB = fJ
	eu = cN
	dC = en
	dD = eo
	dE = dx
	eh = ff
	ei = eg
	goto j
bw:
	nr = *(*int64)(unsafe.Add(a, uint32(ep)))
	oI = base.B2i32(nr&fe == 0)
	if nr&fe == 0 {
		eq = dz
		fM = oI
		er = fL
		fg = cI
		fh = cJ
		goto p
	}
	jE = *(*int64)(unsafe.Add(a, uint32(ep)+8))
	oJ = base.B2i32(jE&(cI|cJ) != 0)
	if jE&(cI|cJ) != 0 {
		eq = dz
		fM = oJ
		er = fL
		fg = cI
		fh = cJ
		goto p
	}
	hP = *(*int32)(unsafe.Add(a, uint32(cN)+8))
	oK = *(*int32)(unsafe.Add(a, uint32(hO)+8))
	hQ = base.B2i32(hP != oK)
	if hQ == 0 {
		goto bJ
	}
	eq = dz + 1
	fM = hQ
	er = hP
	fg = jE | cI
	fh = cJ
p:
	j6 = *(*int32)(unsafe.Add(a, uint32(ep)+56))
	if j6 != 0 {
		ep = j6
		dz = eq
		fL = er
		cI = fg
		cJ = fh
		goto bv
	}
	hR = eq
	hS = fM
	hT = er
	fi = fg
	jF = fh
	goto bx
bJ:
	eq = dz
	fM = hQ
	er = hP
	fg = cI
	fh = fe | cJ
	goto p
bz:
	oN = base.B2i32(uint32(bS) < uint32(hU))
	if uint32(bS) < uint32(hU) {
		kb = fO
		kc = oN
		goto bB
	}
	hV = base.I32_extend16_s(fO)
	hW = int32(*(*int16)(unsafe.Add(a, uint32(fN)+20)))
	oO = base.B2i32(hV < hW)
	if hV < hW {
		goto bK
	}
	j8 = hV
bL:
	hX = j8
	j9 = oO
	goto bA
bK:
	j8 = hW
	goto bL
bC:
	hY = kd
	goto bD
bE:
	fP = hY
	goto bF
bt:
	kl = 18
	goto bu
L:
	m.StepsLeft = b - 1
	oU = Fn1677(m, fZ, fl)
	a = m.M
	b = m.StepsLeft
	oV = m.G1
	if oV == 1 {
		aZ = aM
		a0 = cL
		a1 = fZ
		a2 = h1
		a3 = eC
		a4 = h2
		a5 = f0
		a6 = f1
		a7 = h3
		a8 = hM
		a9 = h4
		ba = cO
		bb = fo
		bc = eD
		bd = h5
		be = fp
		bf = fq
		bg = dF
		bh = cP
		bi = cQ
		bj = hN
		bk = fr
		bl = fs
		bm = ft
		bn = fu
		bo = fv
		bp = fw
		bq = fx
		br = fy
		bs = fz
		bt = fA
		bu = fB
		bv = fC
		bw = fD
		bx = fE
		by = fF
		bA = fl
		bB = hy
		bC = hz
		bz = 0
		goto b
	}
	cR = oU
	goto M
N:
	h6 = fZ
	goto O
P:
	if h6 != 0 {
		cv = eD
		goto d
	}
	h7 = 1
	h8 = cP << (uint(h7) % 32)
	kq = cQ << 5
	cD = cR + kq
	hA = 0
	*(*int64)(unsafe.Add(a, uint32(cD)+24)) = hA
	*(*int64)(unsafe.Add(a, uint32(cD)+16)) = hA
	*(*int64)(unsafe.Add(a, uint32(cD)+8)) = hA
	*(*int64)(unsafe.Add(a, uint32(cD))) = hA
	kr = cQ<<(uint(h7)%32) | h7
	h9 = cR + 24
	ia = kq + cD
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(h9))) = ia
	ib = eC + ia
	ic = 1
	id = kr - ic
	oY = base.B2i32(uint32(ic) < uint32(id))
	if uint32(ic) < uint32(id) {
		kr = id
		h9 = h9 + 32
		ia = ib
		goto bM
	}
	if cP == 0 {
		goto bN
	}
	if h8 != 0 {
		goto bO
	}
bP:
	if cO != 0 {
		goto bQ
	}
	kt = cP
bR:
	*(*uint8)(unsafe.Add(a, uint32(cD)+22)) = uint8(kt)
	ih = int32(*(*int16)(unsafe.Add(a, uint32(dF)+16)))
	ii = 48
	o0 = base.B2i32(ih < ii)
	if ih < ii {
		goto bS
	}
	ku = ii
bT:
	kv = o0
	kw = ib
	ij = ku
bU:
	*(*uint16)(unsafe.Add(a, uint32(cD)+16)) = uint16(ij)
	ik = kv
	il = ij
	im = oY
	in = h8
	f2 = cD
	io = kw
	goto Q
bN:
	ie = int32(*(*int16)(unsafe.Add(a, uint32(dF)+16)))
	ig = 48
	oZ = base.B2i32(ie < ig)
	if ie < ig {
		goto bV
	}
	ks = ig
bW:
	kv = oZ
	kw = 0
	ij = ks
	goto bU
bV:
	ks = ie
	goto bW
bO:
	base.MemoryFill(m, ib, int32(0), h8)
	goto bP
bQ:
	kt = -1
	goto bR
bS:
	ku = ih
	goto bT
R:
	if cO != 0 {
		kx = 10
		f3 = 1
		ky = cQ - f3
		kz = cO - f3
		f4 = 0
		kA = cR
		kB = f4
		kC = f4
		kD = f4
		kE = kz
		kF = f4
		kG = f3
		kH = cL - kx
		kI = ky & -2
		kJ = ky & f3
		kK = base.B2i32(kx < cL)
		kL = kz
		goto S
	}
	f = aM
	d8 = cL
	jr = ik
	d9 = il
	e2 = eC
	ea = im
	bZ = f0
	b0 = f1
	hb = in
	r = cR
	u = f2
	C = cO
	b1 = fo
	p = eD
	b2 = f2
	b3 = fG
	b4 = fp
	b5 = fq
	bK = dF
	b6 = cP
	b7 = cQ
	b8 = io
	b9 = fr
	ca = fs
	cb = ft
	cc = fu
	cd = fv
	ce = fw
	cf = fx
	cg = fy
	ch = fz
	ci = fA
	cj = fB
	ck = fC
	cl = fD
	cm = fE
	cn = fF
	cy = fl
	cz = hy
	cA = hz
	goto r
U:
	kP = 0
	gy = base.B2i32(kP < eF)
	if gy != kP {
		kS = 0
		kT = gy
		kU = eE
		kV = cE
		kW = kS
		kX = bT << 2
		kY = base.B2i32(bT == eG)
		kZ = kS
		k0 = cE + 84
		k1 = bT & 65535
		goto V
	}
	kQ = base.B2i32(dG == bT+1)
	if dG == bT+1 {
		fc = kQ
		cY = f5
		cZ = gy
		fd = cE
		c0 = f6
		c1 = f7
		c2 = f8
		c3 = f9
		c4 = ga
		E = gb
		c5 = cE
		c6 = dG
		c7 = gc
		bH = gd
		c8 = eE
		c9 = ge
		da = gf
		db = gg
		cu = gh
		dc = gi
		dd = gj
		de = gk
		df = bT
		dg = gl
		dh = gm
		di = gn
		dj = gp
		dk = eF
		dl = gq
		dm = gr
		dn = gs
		do = gt
		dp = gu
		dq = gv
		dr = eG
		ds = gw
		dt = gx
		du = hB
		dv = hC
		dw = hD
		goto m
	}
	kR = gm
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ip = kR - 1
	if ip != 0 {
		kR = ip
		goto bX
	}
	fc = kQ
	cY = f5
	cZ = gy
	fd = cE
	c0 = f6
	c1 = f7
	c2 = f8
	c3 = f9
	c4 = ga
	E = gb
	c5 = cE
	c6 = dG
	c7 = gc
	bH = gd
	c8 = eE
	c9 = ge
	da = gf
	db = gg
	cu = gh
	dc = gi
	dd = gj
	de = gk
	df = bT
	dg = gl
	dh = ip
	di = gn
	dj = gp
	dk = eF
	dl = gq
	dm = gr
	dn = gs
	do = gt
	dp = gu
	dq = gv
	dr = eG
	ds = gw
	dt = gx
	du = hB
	dv = hC
	dw = hD
	goto m
X:
	k4 = *(*int32)(unsafe.Add(a, uint32(gz)+60))
	gA = base.B2i32(k4 == 0)
	iY = k4
	goto Y
Z:
	k5 = o4
	goto aa
ab:
	h = gz
	j = iq
	k6 = gA
	V = iY
	eH = ir
	gB = is
	eI = it
	eJ = iu
	g = iv
	F = iw
	l = ix
	G = iy
	dH = iz
	n = iA
	H = iB
	I = iC
	J = iD
	i = iE
	K = iF
	q = iG
	k = iH
	v = iI
	L = iJ
	aN = iK
	N = iL
	O = iM
	o = iN
	P = iO
	w = iP
	Q = iQ
	x = iR
	y = iS
	s = iT
	z = iU
	R = iV
	A = iW
	B = iX
	cK = jG
	nt = jH
	jJ = jI
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o5 = m.G1
	if o5 == 0 {
		goto bZ
	}
	gC = k6
	bM = nt
b0:
	o6 = m.G1
	if o6 == 0 {
		goto b1
	}
	gD = gC
	gE = eH
	iZ = gB
	aT = eI
	gF = eJ
	aS = jJ
b2:
	pg = m.G1
	if pg == 0 {
		goto b3
	}
	gG = iZ
	eL = gF
	eM = dH
b4:
	pj = m.G1
	if base.B2i32(pj == 0)|base.B2i32(I == 1) != 0 {
		goto b5
	}
	i0 = gG
b6:
	pm = m.G1
	if pm == 0 {
		S = i0
		lc = eL
		ld = eM
		goto b7
	}
	k9 = i0
	la = eL
	lb = eM
b8:
	pn = m.G1
	if pn == 0 {
		goto b9
	}
ca:
	S = k9
	lc = la
	ld = lb
b7:
	po = m.G1
	if po == 0 {
		goto cb
	}
	md = gD
	me = gE
	mf = S
	mg = aT
	mh = lc
	mi = ld
	mj = J
	mk = i
	ml = aN
	mm = O
	nI = cK
	nJ = bM
cc:
	W = h
	X = j
	Y = md
	Z = me
	aa = mf
	ab = mg
	ac = mh
	ad = g
	ae = F
	af = l
	ag = G
	ah = mi
	ai = n
	aj = H
	ak = I
	al = mj
	am = mk
	an = K
	ao = q
	ap = k
	aq = v
	ar = L
	as = ml
	at = N
	au = mm
	av = o
	aw = P
	ax = w
	ay = Q
	az = x
	aA = y
	aB = s
	aC = z
	aD = R
	aE = A
	aF = B
	aJ = nI
	aK = nJ
	aL = aS
a:
	pR = m.G1
	if pR == 0 {
		goto cd
	}
	mn = V
ce:
	bW = W
	dL = X
	mo = Y
	jm = mn
	eV = Z
	dM = aa
	dN = ab
	dO = ac
	jn = ad
	dP = ae
	bX = af
	bG = ag
	eW = ah
	dQ = ai
	eX = aj
	dR = ak
	dS = al
	bY = am
	dT = an
	dU = ao
	dV = ap
	dW = aq
	gV = ar
	dX = as
	gW = at
	dY = au
	dZ = av
	eY = aw
	d0 = ax
	jo = ay
	d1 = az
	d2 = aA
	d3 = aB
	d4 = aC
	d5 = aD
	d6 = aE
	d7 = aF
	ej = aJ
	ek = aK
	el = aL
	goto ac
bZ:
	rP = *(*int64)(unsafe.Add(a, uint32(V)))
	nu = *(*int64)(unsafe.Add(a, uint32(g)))
	gC = base.B2i32(rP&(nu^-1) != 0)
	bM = nu
	goto b0
b1:
	if gC != 0 {
		W = h
		X = j
		Y = gC
		Z = eH
		aa = gB
		ab = eI
		ac = eJ
		ad = g
		ae = F
		af = l
		ag = G
		ah = dH
		ai = n
		aj = H
		ak = I
		al = J
		am = i
		an = K
		ao = q
		ap = k
		aq = v
		ar = L
		as = aN
		at = N
		au = O
		av = o
		aw = P
		ax = w
		ay = Q
		az = x
		aA = y
		aB = s
		aC = z
		aD = R
		aE = A
		aF = B
		aJ = cK
		aK = bM
		aL = jJ
		goto a
	}
	fm = *(*int64)(unsafe.Add(a, uint32(V)+8))
	o7 = base.B2i32(fm&bM != 0)
	if fm&bM != 0 {
		W = h
		X = j
		Y = o7
		Z = eH
		aa = gB
		ab = eI
		ac = eJ
		ad = g
		ae = F
		af = l
		ag = G
		ah = dH
		ai = n
		aj = H
		ak = I
		al = J
		am = i
		an = K
		ao = q
		ap = k
		aq = v
		ar = L
		as = aN
		at = N
		au = O
		av = o
		aw = P
		ax = w
		ay = Q
		az = x
		aA = y
		aB = s
		aC = z
		aD = R
		aE = A
		aF = B
		aJ = cK
		aK = bM
		aL = fm
		goto a
	}
	eK = int32(*(*int16)(unsafe.Add(a, uint32(g)+16)))
	o8 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+41)))
	if o8&64 != 0 {
		goto cf
	}
cg:
	pa = int32(*(*uint16)(unsafe.Add(a, uint32(V)+20)))
	bD = base.I32_extend16_s(pa + eK)
	bE = int32(*(*int16)(unsafe.Add(a, uint32(V)+18)))
	if bE == 0 {
		bI = bD
		goto e
	}
	if bD <= bE {
		goto ch
	}
	if bE+49 < bD {
		bI = bD
		goto e
	}
	if bE+31 < bD {
		goto ci
	}
	pc = int32(*(*uint8)(unsafe.Add(a, uint32(bD-bE)+uint32(_consts[39]))))
	bI = pc + bD
e:
	bJ = int32(*(*int16)(unsafe.Add(a, uint32(g)+20)))
	cS = base.I32_extend16_s(bI)
	if bJ <= cS {
		goto cj
	}
	if cS+49 < bJ {
		dI = bJ
		goto g
	}
	if cS+31 < bJ {
		goto ck
	}
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(bJ-cS)+uint32(_consts[39]))))
	dI = pe + bJ
g:
	k7 = int32(*(*int8)(unsafe.Add(a, uint32(g)+22)))
	pf = int32(*(*uint16)(unsafe.Add(a, uint32(V)+22)))
	gD = eK
	gE = pf
	iZ = k7
	aT = dI
	gF = base.B2i32(0 <= k7)
	aS = fm
	goto b2
cf:
	o9 = base.B2i32(eK < 3)
	if eK < 3 {
		W = h
		X = j
		Y = eK
		Z = eH
		aa = o9
		ab = eI
		ac = eJ
		ad = g
		ae = F
		af = l
		ag = G
		ah = dH
		ai = n
		aj = H
		ak = I
		al = J
		am = i
		an = K
		ao = q
		ap = k
		aq = v
		ar = L
		as = aN
		at = N
		au = O
		av = o
		aw = P
		ax = w
		ay = Q
		az = x
		aA = y
		aB = s
		aC = z
		aD = R
		aE = A
		aF = B
		aJ = cK
		aK = bM
		aL = fm
		goto a
	}
	goto cg
ch:
	if bD+49 < bE {
		goto cl
	}
	if bD+31 < bE {
		goto cm
	}
	pb = int32(*(*uint8)(unsafe.Add(a, uint32(bE-bD)+uint32(_consts[39]))))
	bI = bE + pb
	goto e
cl:
	bI = bE
	goto e
cm:
	bI = bE + 1
	goto e
ci:
	bI = bD + 1
	goto e
cj:
	if bJ+49 < cS {
		goto cn
	}
	if bJ+31 < cS {
		goto co
	}
	pd = int32(*(*uint8)(unsafe.Add(a, uint32(cS-bJ)+uint32(_consts[39]))))
	dI = pd + bI
	goto g
cn:
	dI = bI
	goto g
co:
	dI = bI + 1
	goto g
ck:
	dI = bJ + 1
	goto g
b3:
	if gF != 0 {
		k9 = iZ
		la = gF
		lb = dH
		goto b8
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 0
	ph = int32(*(*uint16)(unsafe.Add(a, uint32(h)+40)))
	pi = *(*int32)(unsafe.Add(a, uint32(h)+8))
	gG = pi
	eL = ph
	eM = n + 8
	goto b4
b5:
	m.StepsLeft = b - 1
	pk = Fn2548(m, h, gG, g, eL, B, V, eM)
	a = m.M
	b = m.StepsLeft
	k8 = 1
	pl = m.G1
	if pl == k8 {
		aZ = h
		a0 = j
		a1 = gD
		a2 = V
		a3 = gE
		a4 = gG
		a5 = aT
		a6 = eL
		a7 = g
		a8 = F
		a9 = l
		ba = G
		bb = eM
		bc = n
		bd = H
		be = J
		bf = i
		bg = K
		bh = q
		bi = k
		bj = v
		bk = L
		bl = aN
		bm = N
		bn = O
		bo = o
		bp = P
		bq = w
		br = Q
		bs = x
		bt = y
		bu = s
		bv = z
		bw = R
		bx = A
		by = B
		bA = cK
		bB = bM
		bC = aS
		bz = k8
		goto b
	}
	i0 = pk
	goto b6
b9:
	rQ = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = rQ
	goto ca
cb:
	if S < 0 {
		goto w
	}
	if q <= S {
		goto w
	}
	le = v + S<<1
	lf = int32(*(*uint16)(unsafe.Add(a, uint32(le))))
	if lf == 0 {
		goto cp
	}
	eN = lf
	fn = cK
cq:
	cT = base.I32_extend16_s(aT)
	cU = base.I32_extend16_s(eN)
	if cU <= cT {
		goto cr
	}
	if cT+49 < cU {
		i7 = eN
		goto x
	}
	if cT+31 < cU {
		goto cs
	}
	pw = int32(*(*uint8)(unsafe.Add(a, uint32(cU-cT)+uint32(_consts[39]))))
	i7 = pw + eN
x:
	T = aT
	t = i7 + 3
	aI = fn
k:
	aX = base.I32_extend16_s(gD + gE)
	if 0 < i {
		goto ct
	}
	hL = bM
cu:
	gK = base.B2i32(i < k)
	if i < k {
		i8 = i
		goto y
	}
	py = base.B2i32(base.I32_extend16_s(J) < base.I32_extend16_s(t))
	if base.I32_extend16_s(J) < base.I32_extend16_s(t) {
		W = h
		X = j
		Y = py
		Z = gK
		aa = S
		ab = T
		ac = t
		ad = g
		ae = F
		af = l
		ag = G
		ah = aX
		ai = n
		aj = H
		ak = I
		al = J
		am = i
		an = K
		ao = q
		ap = k
		aq = v
		ar = L
		as = aN
		at = N
		au = O
		av = o
		aw = P
		ax = w
		ay = Q
		az = x
		aA = y
		aB = s
		aC = z
		aD = R
		aE = A
		aF = B
		aJ = aI
		aK = hL
		aL = aS
		goto a
	}
	lO = 65535
	if t&lO != J&lO {
		i8 = O
		goto y
	}
	if base.I32_extend16_s(aN) <= base.I32_extend16_s(T) {
		W = h
		X = j
		Y = O
		Z = gK
		aa = S
		ab = T
		ac = t
		ad = g
		ae = F
		af = l
		ag = G
		ah = aX
		ai = n
		aj = H
		ak = I
		al = J
		am = i
		an = K
		ao = q
		ap = k
		aq = v
		ar = L
		as = aN
		at = N
		au = O
		av = o
		aw = P
		ax = w
		ay = Q
		az = x
		aA = y
		aB = s
		aC = z
		aD = R
		aE = A
		aF = B
		aJ = aI
		aK = hL
		aL = aS
		goto a
	}
	i8 = O
y:
	aY = l + i8<<5
	dJ = gK
	bF = gK + i
	cx = hL
l:
	rS = *(*int64)(unsafe.Add(a, uint32(V)+8))
	rT = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(aY))) = rS | rT
	*(*uint8)(unsafe.Add(a, uint32(aY)+22)) = uint8(S)
	*(*uint16)(unsafe.Add(a, uint32(aY)+20)) = uint16(T)
	*(*uint16)(unsafe.Add(a, uint32(aY)+18)) = uint16(t)
	*(*uint16)(unsafe.Add(a, uint32(aY)+16)) = uint16(aX)
	rU = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(aY)+8)) = rU
	lS = 0
	lT = base.B2i32(o == lS)
	if lT == lS {
		goto cv
	}
	lW = lT
	ja = T
cw:
	pK = *(*int32)(unsafe.Add(a, uint32(aY)+24))
	*(*int32)(unsafe.Add(a, uint32(o+pK))) = V
	pL = base.B2i32(bF < k)
	if bF < k {
		W = h
		X = j
		Y = pL
		Z = dJ
		aa = lW
		ab = ja
		ac = t
		ad = g
		ae = F
		af = l
		ag = G
		ah = aX
		ai = n
		aj = H
		ak = I
		al = J
		am = bF
		an = K
		ao = q
		ap = k
		aq = v
		ar = L
		as = aN
		at = N
		au = O
		av = o
		aw = P
		ax = w
		ay = Q
		az = x
		aA = y
		aB = s
		aC = z
		aD = R
		aE = A
		aF = B
		aJ = aI
		aK = cx
		aL = aS
		goto a
	}
	jb = int32(*(*uint16)(unsafe.Add(a, uint32(l)+16)))
	jc = int32(*(*uint16)(unsafe.Add(a, uint32(l)+18)))
	lX = 0
	lY = base.B2i32(2 <= uint32(k))
	if lY == lX {
		goto cx
	}
	lZ = 0
	cF = A
	jd = lZ
	gO = lZ
	eP = jc
	gP = jb
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	je = int32(*(*int16)(unsafe.Add(a, uint32(cF-34))))
	if base.I32_extend16_s(eP) < je {
		goto cz
	}
	l2 = 65535
	if je&l2 != eP&l2 {
		gQ = jd
		cV = eP
		eQ = gP
		goto z
	}
	l3 = int32(*(*int16)(unsafe.Add(a, uint32(cF-32))))
	if l3 <= base.I32_extend16_s(gP) {
		gQ = jd
		cV = eP
		eQ = gP
		goto z
	}
	l4 = l3
cA:
	gQ = gO + 1
	cV = je
	eQ = l4
z:
	l5 = 2
	eR = gO + l5
	gR = int32(*(*int16)(unsafe.Add(a, uint32(cF-l5))))
	l6 = base.B2i32(base.I32_extend16_s(cV) < gR)
	if l6 == 0 {
		goto cB
	}
	pO = int32(*(*uint16)(unsafe.Add(a, uint32(cF))))
	l7 = l6
	l8 = pO
cC:
	gU = eR
	bU = gR
	bV = l8
	eS = l7
A:
	dK = cF - -64
	if eR != y {
		cF = dK
		jd = gU
		gO = eR
		eP = bU
		gP = bV
		goto cy
	}
	pP = base.B2i32(s == 0)
	if s == 0 {
		ji = dK
		jj = eR
		jk = pP
		goto q
	}
	l9 = gO + 3
	eT = int32(*(*int16)(unsafe.Add(a, uint32(dK-34))))
	ma = base.B2i32(base.I32_extend16_s(bU) < eT)
	if ma == 0 {
		goto cD
	}
	mc = dK - 32
	pQ = int32(*(*uint16)(unsafe.Add(a, uint32(mc))))
	W = h
	X = j
	Y = mc
	Z = eR
	aa = bU
	ab = ma
	ac = bV
	ad = g
	ae = F
	af = l
	ag = G
	ah = eS
	ai = n
	aj = H
	ak = I
	al = eT
	am = bF
	an = K
	ao = q
	ap = k
	aq = v
	ar = L
	as = pQ
	at = N
	au = l9
	av = o
	aw = P
	ax = w
	ay = Q
	az = x
	aA = y
	aB = s
	aC = z
	aD = R
	aE = A
	aF = B
	aJ = aI
	aK = cx
	aL = aS
	goto a
w:
	T = aT - 2
	t = aT
	aI = cK
	goto k
cp:
	pp = *(*int32)(unsafe.Add(a, uint32(h)+16))
	pq = *(*int32)(unsafe.Add(a, uint32(pp)+20))
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	gH = base.I32_div_s(pr+59, int32(30))
	hE = base.I64_extend_i32_s(gH)
	if 8 <= uint32(gH) {
		goto cE
	}
	if uint32(gH) < 2 {
		ny = hE
		ln = 0
		goto cF
	}
	ll = 40
	jM = hE
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nx = jM << 1
	lm = ll - 10
	if uint64(jM) < 4 {
		ll = lm
		jM = nx
		goto cG
	}
	i2 = lm
	hG = nx
B:
	ps = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(hG)&7<<1)+uint32(_consts[40]))))
	ny = hG
	ln = ps + i2 - 10
cF:
	lo = ln + j
	if S != 0 {
		goto cH
	}
	i5 = lo
	nD = ny
cI:
	lx = int32(*(*uint16)(unsafe.Add(a, uint32(h)+40)))
	if lx&16384 != 0 {
		goto cJ
	}
	if int32(uint32(lx&256)>>8) != 0 {
		goto cK
	}
	lB = j
cL:
	if z != 0 {
		goto cM
	}
	lC = j
cN:
	lD = i5
	gJ = lC
cO:
	if 11 <= base.I32_extend16_s(gJ) {
		goto cP
	}
	nH = nD
	lK = 0
cQ:
	lL = lK + lD
	*(*uint16)(unsafe.Add(a, uint32(le))) = uint16(lL)
	eN = lL
	fn = nH
	goto cq
cE:
	lg = 40
	if 256 <= uint32(gH) {
		goto cR
	}
	i1 = lg
	hF = hE
cS:
	if uint64(hF) < 16 {
		i2 = i1
		hG = hF
		goto B
	}
	lj = i1
	jL = hF
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nw = int64(uint64(jL) >> 1)
	lk = lj + 10
	if 31 < uint64(jL) {
		lj = lk
		jL = nw
		goto cT
	}
	i2 = lk
	hG = nw
	goto B
cR:
	lh = lg
	jK = hE
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nv = int64(uint64(jK) >> 4)
	li = lh + 40
	if 4095 < uint64(jK) {
		lh = li
		jK = nv
		goto cU
	}
	i1 = li
	hF = nv
	goto cS
cH:
	gI = base.I32_div_s((q-S)*100, q)
	hH = base.I64_extend_i32_s(gI)
	if 8 <= uint32(gI) {
		goto cV
	}
	if uint32(gI) < 2 {
		nC = hH
		lw = 65470
		goto cW
	}
	lu = 40
	jP = hH
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nB = jP << 1
	lv = lu - 10
	if uint64(jP) < 4 {
		lu = lv
		jP = nB
		goto cX
	}
	i4 = lv
	hJ = nB
C:
	pt = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(hJ)&7<<1)+uint32(_consts[40]))))
	nC = hJ
	lw = pt + i4 - 76
cW:
	i5 = lw + lo
	nD = nC
	goto cI
cV:
	lp = 40
	if 256 <= uint32(gI) {
		goto cY
	}
	i3 = lp
	hI = hH
cZ:
	if uint64(hI) < 16 {
		i4 = i3
		hJ = hI
		goto C
	}
	ls = i3
	jO = hI
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nA = int64(uint64(jO) >> 1)
	lt = ls + 10
	if 31 < uint64(jO) {
		ls = lt
		jO = nA
		goto c0
	}
	i4 = lt
	hJ = nA
	goto C
cY:
	lq = lp
	jN = hH
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nz = int64(uint64(jN) >> 4)
	lr = lq + 40
	if 4095 < uint64(jN) {
		lq = lr
		jN = nz
		goto c1
	}
	i3 = lr
	hI = nz
	goto cZ
cJ:
	if S != 0 {
		goto c2
	}
	ly = 10
c3:
	lz = int32(*(*int16)(unsafe.Add(a, uint32(h)+42)))
	if lz < j {
		goto c4
	}
	lA = j
c5:
	lD = i5 + ly
	gJ = lA
	goto cO
c2:
	ly = 16
	goto c3
c4:
	lA = lz
	goto c5
cK:
	lB = x
	goto cL
cM:
	lC = lB
	goto cN
cP:
	nE = base.I64_extend_i32_u(gJ) & 65535
	lE = 40
	if 256 <= uint32(gJ&65535) {
		goto c6
	}
	i6 = lE
	hK = nE
c7:
	if 16 <= uint64(hK) {
		goto c8
	}
	lJ = i6
	jS = hK
c9:
	pu = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(jS)&7<<1)+uint32(_consts[40]))))
	nH = jS
	lK = pu + lJ - 43
	goto cQ
c6:
	lF = lE
	jQ = nE
da:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nF = int64(uint64(jQ) >> 4)
	lG = lF + 40
	if 4095 < uint64(jQ) {
		lF = lG
		jQ = nF
		goto da
	}
	i6 = lG
	hK = nF
	goto c7
c8:
	lH = i6
	jR = hK
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lI = lH + 10
	nG = int64(uint64(jR) >> 1)
	if 31 < uint64(jR) {
		lH = lI
		jR = nG
		goto db
	}
	lJ = lI
	jS = nG
	goto c9
cr:
	if cU+49 < cT {
		i7 = aT
		goto x
	}
	if !(cU+31 < cT) {
		pv = int32(*(*uint8)(unsafe.Add(a, uint32(cT-cU)+uint32(_consts[39]))))
		T = aT
		t = aT + pv + 3
		aI = fn
		goto k
	}
	T = aT
	t = aT + 4
	aI = fn
	goto k
cs:
	T = aT
	t = eN + 4
	aI = fn
	goto k
D:
	gL = int32(*(*int16)(unsafe.Add(a, uint32(U+18))))
	if gL < base.I32_extend16_s(t) {
		W = h
		X = j
		Y = U
		Z = gL
		aa = S
		ab = T
		ac = t
		ad = g
		ae = F
		af = l
		ag = G
		ah = aX
		ai = n
		aj = H
		ak = I
		al = J
		am = i
		an = K
		ao = q
		ap = k
		aq = v
		ar = L
		as = aN
		at = N
		au = O
		av = o
		aw = P
		ax = w
		ay = Q
		az = x
		aA = y
		aB = s
		aC = z
		aD = R
		aE = A
		aF = B
		aJ = aI
		aK = bN
		aL = aS
		goto a
	}
	gM = 65535
	pz = base.B2i32(gL&gM != t&gM)
	if gL&gM != t&gM {
		aY = U
		dJ = pz
		bF = i
		cx = bN
		goto l
	}
	gN = int32(*(*int16)(unsafe.Add(a, uint32(U+16))))
	if gN < aX {
		W = h
		X = j
		Y = U
		Z = gN
		aa = S
		ab = T
		ac = t
		ad = g
		ae = F
		af = l
		ag = G
		ah = aX
		ai = n
		aj = H
		ak = I
		al = J
		am = i
		an = K
		ao = q
		ap = k
		aq = v
		ar = L
		as = aN
		at = N
		au = O
		av = o
		aw = P
		ax = w
		ay = Q
		az = x
		aA = y
		aB = s
		aC = z
		aD = R
		aE = A
		aF = B
		aJ = aI
		aK = bN
		aL = aS
		goto a
	}
	pA = base.B2i32(gN != aX)
	if gN != aX {
		aY = U
		dJ = pA
		bF = i
		cx = bN
		goto l
	}
	i9 = U + 20
	pB = int32(*(*int16)(unsafe.Add(a, uint32(i9))))
	if pB < base.I32_extend16_s(T) {
		W = h
		X = j
		Y = U
		Z = i9
		aa = S
		ab = T
		ac = t
		ad = g
		ae = F
		af = l
		ag = G
		ah = aX
		ai = n
		aj = H
		ak = I
		al = J
		am = i
		an = K
		ao = q
		ap = k
		aq = v
		ar = L
		as = aN
		at = N
		au = O
		av = o
		aw = P
		ax = w
		ay = Q
		az = x
		aA = y
		aB = s
		aC = z
		aD = R
		aE = A
		aF = B
		aJ = aI
		aK = bN
		aL = aS
		goto a
	}
	lP = int32(*(*uint16)(unsafe.Add(a, uint32(i9))))
	pC = base.B2i32(lP != T&65535)
	if lP != T&65535 {
		aY = U
		dJ = pC
		bF = i
		cx = bN
		goto l
	}
	pD = *(*int32)(unsafe.Add(a, uint32(U+24)))
	lQ = *(*int32)(unsafe.Add(a, uint32(o+pD)))
	lR = 1
	pE = int32(*(*uint8)(unsafe.Add(a, uint32(V)+41)))
	if pE&2 == 0 {
		eO = lR
		goto E
	}
	pF = int32(*(*uint8)(unsafe.Add(a, uint32(lQ)+41)))
	if pF&2 == 0 {
		eO = lR
		goto E
	}
	pG = *(*int32)(unsafe.Add(a, uint32(V)+32))
	pH = int32(*(*int16)(unsafe.Add(a, uint32(pG)+48)))
	pI = *(*int32)(unsafe.Add(a, uint32(lQ)+32))
	pJ = int32(*(*int16)(unsafe.Add(a, uint32(pI)+48)))
	eO = base.B2i32(pJ <= pH)
E:
	if eO != 0 {
		W = h
		X = j
		Y = U
		Z = eO
		aa = S
		ab = T
		ac = t
		ad = g
		ae = F
		af = l
		ag = G
		ah = aX
		ai = n
		aj = H
		ak = I
		al = J
		am = i
		an = K
		ao = q
		ap = k
		aq = v
		ar = L
		as = aN
		at = N
		au = O
		av = o
		aw = P
		ax = w
		ay = Q
		az = x
		aA = y
		aB = s
		aC = z
		aD = R
		aE = A
		aF = B
		aJ = aI
		aK = bN
		aL = aS
		goto a
	}
	aY = U
	dJ = eO
	bF = i
	cx = bN
	goto l
ct:
	bN = bM | aS
	U = l
	lM = i
dc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rR = *(*int64)(unsafe.Add(a, uint32(U)))
	if rR == bN {
		goto dd
	}
de:
	lN = lM - 1
	if lN != 0 {
		U = U + 32
		lM = lN
		goto dc
	}
	hL = bN
	goto cu
dd:
	px = int32(*(*uint8)(unsafe.Add(a, uint32(U+22))))
	if 0 <= base.I32_extend8_s(px^S) {
		goto D
	}
	if w != 0 {
		goto D
	}
	goto de
cv:
	lU = *(*int32)(unsafe.Add(a, uint32(aY)+24))
	lV = *(*int32)(unsafe.Add(a, uint32(g)+24))
	base.MemoryCopy(m, lU, lV, o)
	lW = lU
	ja = lV
	goto cw
cx:
	W = h
	X = j
	Y = lY
	Z = dJ
	aa = jc
	ab = ja
	ac = jb
	ad = g
	ae = F
	af = l
	ag = G
	ah = aX
	ai = n
	aj = H
	ak = I
	al = jc
	am = bF
	an = K
	ao = q
	ap = k
	aq = v
	ar = L
	as = jb
	at = N
	au = lX
	av = o
	aw = P
	ax = w
	ay = Q
	az = x
	aA = y
	aB = s
	aC = z
	aD = R
	aE = A
	aF = B
	aJ = aI
	aK = cx
	aL = aS
	goto a
cz:
	pM = int32(*(*uint16)(unsafe.Add(a, uint32(cF-32))))
	l4 = pM
	goto cA
cB:
	gS = 65535
	pN = base.B2i32(cV&gS != gR&gS)
	if cV&gS != gR&gS {
		gU = gQ
		bU = cV
		bV = eQ
		eS = pN
		goto A
	}
	gT = int32(*(*int16)(unsafe.Add(a, uint32(cF))))
	if gT <= base.I32_extend16_s(eQ) {
		gU = gQ
		bU = cV
		bV = eQ
		eS = gT
		goto A
	}
	l7 = gT
	l8 = gT
	goto cC
q:
	md = ji
	me = jj
	mf = bU
	mg = jk
	mh = bV
	mi = eS
	mj = bU
	mk = bF
	ml = bV
	mm = gU
	nI = aI
	nJ = cx
	goto cc
cD:
	jf = 65535
	eU = bU & jf
	jg = base.B2i32(eU != eT&jf)
	if eU != eT&jf {
		ji = dK
		jj = eU
		jk = jg
		goto q
	}
	jh = int32(*(*int16)(unsafe.Add(a, uint32(dK-32))))
	mb = base.B2i32(jh <= base.I32_extend16_s(bV))
	if jh <= base.I32_extend16_s(bV) {
		ji = mb
		jj = eU
		jk = jg
		goto q
	}
	W = h
	X = j
	Y = mb
	Z = eU
	aa = bU
	ab = jg
	ac = bV
	ad = g
	ae = F
	af = l
	ag = G
	ah = eS
	ai = n
	aj = H
	ak = I
	al = eT
	am = bF
	an = K
	ao = q
	ap = k
	aq = v
	ar = L
	as = jh
	at = N
	au = l9
	av = o
	aw = P
	ax = w
	ay = Q
	az = x
	aA = y
	aB = s
	aC = z
	aD = R
	aE = A
	aF = B
	aJ = aI
	aK = cx
	aL = aS
	goto a
cd:
	jl = *(*int32)(unsafe.Add(a, uint32(V)+56))
	if jl != 0 {
		h = W
		j = X
		k6 = Y
		V = jl
		eH = Z
		gB = aa
		eI = ab
		eJ = ac
		g = ad
		F = ae
		l = af
		G = ag
		dH = ah
		n = ai
		H = aj
		I = ak
		J = al
		i = am
		K = an
		q = ao
		k = ap
		v = aq
		L = ar
		aN = as
		N = at
		O = au
		o = av
		P = aw
		w = ax
		Q = ay
		x = az
		y = aA
		s = aB
		z = aC
		R = aD
		A = aE
		B = aF
		cK = aJ
		nt = aK
		jJ = aL
		goto bY
	}
	mn = jl
	goto ce
ad:
	mp = jn + 32
	gX = jo + 1
	mq = base.B2i32(gX != eY)
	if gX != eY {
		gz = bW
		iq = dL
		k2 = mq
		k3 = jm
		ir = eV
		is = dM
		it = dN
		iu = dO
		iv = mp
		iw = dP
		ix = bX
		iy = bG
		iz = eW
		iA = dQ
		iB = eX
		iC = dR
		iD = dS
		iE = bY
		iF = dT
		iG = dU
		iH = dV
		iI = dW
		iJ = gV
		iK = dX
		iL = gW
		iM = dY
		iN = dZ
		iO = eY
		iP = d0
		iQ = gX
		iR = d1
		iS = d2
		iT = d3
		iU = d4
		iV = d5
		iW = d6
		iX = d7
		jG = ej
		jH = ek
		jI = el
		goto W
	}
	mr = mq
	gY = mp
	eZ = gX
	goto ae
af:
	ms = 1
	mt = gW - ms
	gZ = gV + ms
	mu = base.B2i32(gZ != bG)
	if gZ != bG {
		kM = bW
		f5 = dL
		kN = mu
		cE = eX
		f6 = eV
		f7 = dM
		f8 = dN
		f9 = dO
		ga = gY
		gb = dP
		kO = bX
		dG = bG
		gc = eW
		gd = dQ
		eE = bX
		ge = dR
		gf = dS
		gg = bY
		gh = dT
		gi = dU
		gj = dV
		gk = dW
		bT = gZ
		gl = dX
		gm = mt
		gn = dY
		gp = dZ
		eF = bY
		gq = d0
		gr = eZ
		gs = d1
		gt = d2
		gu = d3
		gv = d4
		eG = d5
		gw = d6
		gx = d7
		hB = ej
		hC = ek
		hD = el
		goto T
	}
	jp = mu
	jq = eX
	g0 = bX
	g1 = gZ
	g2 = mt
	g3 = bY
	goto ag
ah:
	if bY == 0 {
		fc = bW
		cY = dL
		cZ = jp
		fd = jq
		c0 = eV
		c1 = dM
		c2 = dN
		c3 = dO
		c4 = gY
		E = dP
		c5 = bX
		c6 = bG
		c7 = eW
		bH = dQ
		c8 = g0
		c9 = dR
		da = dS
		db = bY
		cu = dT
		dc = dU
		dd = dV
		de = dW
		df = g1
		dg = dX
		dh = g2
		di = dY
		dj = dZ
		dk = g3
		dl = d0
		dm = eZ
		dn = d1
		do = d2
		dp = d3
		dq = d4
		dr = d5
		ds = d6
		dt = d7
		du = ej
		dv = ek
		dw = el
		goto m
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	g4 = *(*int32)(unsafe.Add(a, uint32(bX)+24))
	mv = 0
	if bG != 1 {
		goto df
	}
	g9 = mv
	mD = dM
	mE = dN
	mF = dO
	mG = d0
dg:
	ha = bW + 760 + g9*104
	mH = *(*int32)(unsafe.Add(a, uint32(g4+g9<<2)))
	*(*int32)(unsafe.Add(a, uint32(ha)+88)) = mH
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(mH)+16)))
	*(*uint8)(unsafe.Add(a, uint32(ha)+68)) = uint8(mI)
	mJ = *(*int32)(unsafe.Add(a, uint32(e0+mI*48)+24))
	*(*int32)(unsafe.Add(a, uint32(ha)+4)) = mJ
	mK = mJ
	mL = ha
	mM = g9
	mN = mD
	mO = mE
	mP = mF
	mQ = e0
	mR = g4
	mS = mG
	goto ai
df:
	g5 = bG & 1
	g6 = bG & 254
	g7 = g4
	cG = bW
	mw = mv
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mx = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(cG+848))) = mx
	my = int32(*(*uint8)(unsafe.Add(a, uint32(mx)+16)))
	*(*uint8)(unsafe.Add(a, uint32(cG+828))) = uint8(my)
	mz = *(*int32)(unsafe.Add(a, uint32(g7+4)))
	*(*int32)(unsafe.Add(a, uint32(cG+952))) = mz
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(mz)+16)))
	*(*uint8)(unsafe.Add(a, uint32(cG+932))) = uint8(g8)
	mA = 48
	pV = *(*int32)(unsafe.Add(a, uint32(e0+my*mA)+24))
	*(*int32)(unsafe.Add(a, uint32(cG+764))) = pV
	pW = *(*int32)(unsafe.Add(a, uint32(e0+g8*mA)+24))
	*(*int32)(unsafe.Add(a, uint32(cG+868))) = pW
	mB = cG + 208
	e1 = mw + 2
	mC = base.B2i32(g6 != e1)
	if g6 != e1 {
		g7 = g7 + 8
		cG = mB
		mw = e1
		goto dh
	}
	pX = base.B2i32(g5 == 0)
	if g5 == 0 {
		f = bW
		d8 = dL
		jr = pX
		d9 = mB
		e2 = e1
		ea = mC
		bZ = g8
		b0 = g6
		hb = e0
		r = dP
		u = bX
		C = bG
		b1 = g4
		p = dQ
		b2 = g0
		b3 = dR
		b4 = dS
		b5 = bY
		bK = dT
		b6 = dU
		b7 = dV
		b8 = dW
		b9 = g1
		ca = dX
		cb = g2
		cc = dY
		cd = dZ
		ce = g3
		cf = g5
		cg = eZ
		ch = d1
		ci = d2
		cj = d3
		ck = d4
		cl = d5
		cm = d6
		cn = d7
		cy = ej
		cz = ek
		cA = el
		goto r
	}
	g9 = e1
	mD = mC
	mE = g8
	mF = g6
	mG = g5
	goto dg
aj:
	pZ = int32(*(*uint16)(unsafe.Add(a, uint32(f)+40)))
	eb = base.B2i32(pZ&384 != 256)
	goto ak
al:
	if eb != 0 {
		e5 = d8
		ec = eb
		e6 = d9
		bL = ea
		goto h
	}
	p1 = base.B2i32(d8 == 0)
	if d8 == 0 {
		e5 = p1
		ec = eb
		e6 = d9
		bL = ea
		goto h
	}
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+47)))
	if mT != 0 {
		e5 = mT
		ec = eb
		e6 = d9
		bL = ea
		goto h
	}
	mU = C - 1
	p2 = *(*int32)(unsafe.Add(a, uint32(u)+24))
	p3 = *(*int32)(unsafe.Add(a, uint32(p2+mU<<2)))
	p4 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	hc = p4
	hd = mU & 65535
	e3 = p3
	e4 = p + 8
	goto am
an:
	m.StepsLeft = b - 1
	p6 = Fn2548(m, f, hc, u, 128, hd, e3, e4)
	a = m.M
	b = m.StepsLeft
	p7 = m.G1
	if p7 == 1 {
		aZ = f
		a0 = hc
		a1 = hd
		a2 = e3
		a3 = e2
		a4 = e4
		a5 = bZ
		a6 = b0
		a7 = hb
		a8 = r
		a9 = u
		ba = C
		bb = b1
		bc = p
		bd = b2
		be = b4
		bf = b5
		bg = bK
		bh = b6
		bi = b7
		bj = b8
		bk = b9
		bl = ca
		bm = cb
		bn = cc
		bo = cd
		bp = ce
		bq = cf
		br = cg
		bs = ch
		bt = ci
		bu = cj
		bv = ck
		bw = cl
		bx = cm
		by = cn
		bA = cy
		bB = cz
		bC = cA
		bz = 2
		goto b
	}
	he = p6
	goto ao
ap:
	p9 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	hf = *(*int32)(unsafe.Add(a, uint32(p9)))
	mV = base.B2i32(hf != he)
	if hf != he {
		e5 = mV
		ec = hf
		e6 = e3
		bL = e4
		goto h
	}
	qa = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(qa)
	mW = mV
	mX = hf
	goto aq
ar:
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+48)))
	qc = mY & 251
	*(*uint8)(unsafe.Add(a, uint32(f)+48)) = uint8(qc)
	mZ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	hg = base.B2i32(mZ == 0)
	aO = mZ
	cW = mY
	goto as
at:
	if hg != 0 {
		cp = hg
		cq = ec
		ef = aO
		cr = e2
		cs = bL
		ct = cW
		goto f
	}
	m0 = int32(*(*int8)(unsafe.Add(a, uint32(u)+22)))
	*(*uint8)(unsafe.Add(a, uint32(f)+45)) = uint8(m0)
	m1 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+40)))
	js = base.B2i32(m1&128 == 0)
	aU = m1
	co = m0
	goto au
av:
	if js != 0 {
		rV = *(*int64)(unsafe.Add(a, uint32(u)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+72)) = rV
		hh = base.B2i32(0 < co)
		goto aw
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(aO)))
	m3 = base.B2i32(co != m2)
	if co != m2 {
		aV = m3
		aP = aU
		D = aO
		aG = co
		aW = bL
		aH = cW
		goto c
	}
	qf = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(qf)
	aV = m3
	aP = aU
	D = aO
	aG = co
	aW = bL
	aH = cW
	goto c
ax:
	if hh != 0 {
		m9 = hh
		cX = co
		e9 = bL
		ee = cW
		goto aC
	}
	jt = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+45)) = uint8(jt)
	qh = base.B2i32(C == jt)
	if C == jt {
		aV = qh
		aP = aU
		D = aO
		aG = co
		aW = bL
		aH = cW
		goto c
	}
	qi = *(*int32)(unsafe.Add(a, uint32(u)+24))
	hi = C - 1
	hj = *(*int32)(unsafe.Add(a, uint32(qi+hi<<2)))
	ed = *(*int32)(unsafe.Add(a, uint32(hj)+40))
	m4 = ed & 4096
	if m4 != 0 {
		aV = m4
		aP = aU
		D = aO
		aG = ed
		aW = hj
		aH = hi
		goto c
	}
	hk = 260
	qj = base.B2i32(ed&hk == hk)
	if ed&hk == hk {
		aV = qj
		aP = aU
		D = aO
		aG = ed
		aW = hj
		aH = hi
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 0
	hl = p + 8
	hm = ed
	e7 = hj
	e8 = hi
	goto ay
az:
	m.StepsLeft = b - 1
	ql = Fn2548(m, f, aO, u, 2048, e8, e7, hl)
	a = m.M
	b = m.StepsLeft
	qm = m.G1
	if qm == 1 {
		aZ = f
		a0 = hl
		a1 = aU
		a2 = aO
		a3 = hm
		a4 = e7
		a5 = bZ
		a6 = b0
		a7 = e8
		a8 = r
		a9 = u
		ba = C
		bb = b1
		bc = p
		bd = b2
		be = b4
		bf = b5
		bg = bK
		bh = b6
		bi = b7
		bj = b8
		bk = b9
		bl = ca
		bm = cb
		bn = cc
		bo = cd
		bp = ce
		bq = cf
		br = cg
		bs = ch
		bt = ci
		bu = cj
		bv = ck
		bw = cl
		bx = cm
		by = cn
		bA = cy
		bB = cz
		bC = cA
		bz = 3
		goto b
	}
	ju = ql
	goto aA
aB:
	m5 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	qo = *(*int32)(unsafe.Add(a, uint32(m5)))
	m6 = base.B2i32(qo != ju)
	if m6 == 0 {
		goto di
	}
	m8 = m6
dj:
	qq = int32(*(*uint16)(unsafe.Add(a, uint32(f)+40)))
	aV = m8
	aP = qq
	D = m5
	aG = hm
	aW = e7
	aH = e8
	goto c
di:
	rW = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+72)) = rW
	qp = int32(*(*uint8)(unsafe.Add(a, uint32(f)+48)))
	m7 = qp | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+48)) = uint8(m7)
	m8 = m7
	goto dj
aD:
	qs = base.B2i32(cX != 1)
	if cX != 1 {
		aV = qs
		aP = aU
		D = aO
		aG = cX
		aW = e9
		aH = ee
		goto c
	}
	qt = base.B2i32(aU&3 == 0)
	if aU&3 == 0 {
		aV = qt
		aP = aU
		D = aO
		aG = cX
		aW = e9
		aH = ee
		goto c
	}
	qu = base.B2i32(C == 0)
	if C == 0 {
		aV = qu
		aP = aU
		D = aO
		aG = cX
		aW = e9
		aH = ee
		goto c
	}
	na = ee | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+48)) = uint8(na)
	nb = na
	goto aE
aF:
	if aP&512 == 0 {
		cp = aV
		cq = aP
		ef = D
		cr = aG
		cs = aW
		ct = aH
		goto f
	}
	if C == 0 {
		cp = aV
		cq = aP
		ef = D
		cr = aG
		cs = aW
		ct = aH
		goto f
	}
	qw = *(*int32)(unsafe.Add(a, uint32(D)))
	qx = int32(*(*int8)(unsafe.Add(a, uint32(f)+45)))
	if qw != qx {
		cp = aV
		cq = aP
		ef = D
		cr = aG
		cs = aW
		ct = aH
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 0
	qy = *(*int32)(unsafe.Add(a, uint32(u)+24))
	nc = C - 1
	qz = *(*int32)(unsafe.Add(a, uint32(qy+nc<<2)))
	hn = qz
	fa = nc
	fb = p + 8
	goto aG
aH:
	m.StepsLeft = b - 1
	qB = Fn2548(m, f, D, u, 0, fa, hn, fb)
	a = m.M
	b = m.StepsLeft
	qC = m.G1
	if qC == 1 {
		aZ = f
		a0 = hn
		a1 = fa
		a2 = D
		a3 = aG
		a4 = fb
		a5 = bZ
		a6 = b0
		a7 = aH
		a8 = r
		a9 = u
		ba = C
		bb = b1
		bc = p
		bd = b2
		be = b4
		bf = b5
		bg = bK
		bh = b6
		bi = b7
		bj = b8
		bk = b9
		bl = ca
		bm = cb
		bn = cc
		bo = cd
		bp = ce
		bq = cf
		br = cg
		bs = ch
		bt = ci
		bu = cj
		bv = ck
		bw = cl
		bx = cm
		by = cn
		bA = cy
		bB = cz
		bC = cA
		bz = 4
		goto b
	}
	ho = qB
	goto aI
aJ:
	qE = *(*int32)(unsafe.Add(a, uint32(f)+8))
	qF = *(*int32)(unsafe.Add(a, uint32(qE)))
	if qF != ho {
		cp = ho
		cq = fa
		ef = D
		cr = aG
		cs = fb
		ct = aH
		goto f
	}
	rX = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+72)) = rX
	qG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+48)))
	qH = qG | 8
	*(*uint8)(unsafe.Add(a, uint32(f)+48)) = uint8(qH)
	goto aK
aL:
	qJ = int32(*(*uint16)(unsafe.Add(a, uint32(u)+16)))
	*(*uint16)(unsafe.Add(a, uint32(f)+50)) = uint16(qJ)
	nd = *(*int32)(unsafe.Add(a, uint32(bK)))
	hp = base.B2i32(nd == 0)
	aQ = nd
	goto aM
aN:
	if hp != 0 {
		jw = hp
		goto s
	}
	qL = *(*int32)(unsafe.Add(a, uint32(aQ)+380))
	if uint32(qL) <= uint32(r) {
		goto dk
	}
	qM = *(*int32)(unsafe.Add(a, uint32(aQ)+372))
	if uint32(qM) <= uint32(r) {
		goto dl
	}
	qO = *(*int32)(unsafe.Add(a, uint32(aQ)+376))
	if !(uint32(r) < uint32(qO)) {
		qP = *(*int32)(unsafe.Add(a, uint32(aQ)+360))
		*(*int32)(unsafe.Add(a, uint32(r))) = qP
		*(*int32)(unsafe.Add(a, uint32(aQ)+360)) = r
		cv = p
		goto d
	}
dk:
	ne = *(*int32)(unsafe.Add(a, uint32(aQ)+552))
	nf = base.B2i32(ne == 0)
	if ne == 0 {
		jw = nf
		goto s
	}
	jv = nf
	goto aO
dl:
	qN = *(*int32)(unsafe.Add(a, uint32(aQ)+368))
	*(*int32)(unsafe.Add(a, uint32(r))) = qN
	*(*int32)(unsafe.Add(a, uint32(aQ)+368)) = r
	cv = p
	goto d
aP:
	m.StepsLeft = b - 1
	Fn1656(m, aQ, r)
	a = m.M
	b = m.StepsLeft
	qR = m.G1
	if qR == 1 {
		aZ = jv
		a0 = cp
		a1 = cq
		a2 = aQ
		a3 = cr
		a4 = cs
		a5 = bZ
		a6 = b0
		a7 = ct
		a8 = r
		a9 = u
		ba = C
		bb = b1
		bc = p
		bd = b2
		be = b4
		bf = b5
		bg = bK
		bh = b6
		bi = b7
		bj = b8
		bk = b9
		bl = ca
		bm = cb
		bn = cc
		bo = cd
		bp = ce
		bq = cf
		br = cg
		bs = ch
		bt = ci
		bu = cj
		bv = ck
		bw = cl
		bx = cm
		by = cn
		bA = cy
		bB = cz
		bC = cA
		bz = 5
		goto b
	}
	goto aQ
aR:
	qU = *(*int32)(unsafe.Add(a, _consts[41]))
	hq = base.B2i32(qU == 0)
	goto aS
aT:
	if hq != 0 {
		ni = hq
		jy = aQ
		goto aZ
	}
	qW = *(*int32)(unsafe.Add(a, _consts[42]))
	hr = qW
	goto aU
aV:
	m.StepsLeft = b - 1
	qY = m.T0[hr].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	b = m.StepsLeft
	qZ = m.G1
	if qZ == 1 {
		aZ = hr
		a0 = cp
		a1 = cq
		a2 = aQ
		a3 = cr
		a4 = cs
		a5 = bZ
		a6 = b0
		a7 = ct
		a8 = r
		a9 = u
		ba = C
		bb = b1
		bc = p
		bd = b2
		be = b4
		bf = b5
		bg = bK
		bh = b6
		bi = b7
		bj = b8
		bk = b9
		bl = ca
		bm = cb
		bn = cc
		bo = cd
		bp = ce
		bq = cf
		br = cg
		bs = ch
		bt = ci
		bu = cj
		bv = ck
		bw = cl
		bx = cm
		by = cn
		bA = cy
		bB = cz
		bC = cA
		bz = 6
		goto b
	}
	jx = qY
	goto aW
aX:
	q1 = 18705640
	q2 = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, _consts[43])) = q2 - jx
	q3 = 18705676
	q4 = *(*int32)(unsafe.Add(a, _consts[44]))
	ng = q4 - 1
	*(*int32)(unsafe.Add(a, _consts[44])) = ng
	nh = ng
	goto aY
a0:
	q6 = *(*int32)(unsafe.Add(a, _consts[45]))
	hs = q6
	goto a1
a2:
	m.StepsLeft = b - 1
	m.T0[hs].(func(*base.Module, int32))(m, r)
	a = m.M
	b = m.StepsLeft
	q8 = m.G1
	if q8 == 1 {
		aZ = hs
		a0 = cp
		a1 = cq
		a2 = jy
		a3 = cr
		a4 = cs
		a5 = bZ
		a6 = b0
		a7 = ct
		a8 = r
		a9 = u
		ba = C
		bb = b1
		bc = p
		bd = b2
		be = b4
		bf = b5
		bg = bK
		bh = b6
		bi = b7
		bj = b8
		bk = b9
		bl = ca
		bm = cb
		bn = cc
		bo = cd
		bp = ce
		bq = cf
		br = cg
		bs = ch
		bt = ci
		bu = cj
		bv = ck
		bw = cl
		bx = cm
		by = cn
		bA = cy
		bB = cz
		bC = cA
		bz = 7
		goto b
	}
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn1718(m, cu, 16837775, 0)
	a = m.M
	b = m.StepsLeft
	rb = m.G1
	if rb == 1 {
		aZ = fc
		a0 = cY
		a1 = cZ
		a2 = fd
		a3 = c0
		a4 = c1
		a5 = c2
		a6 = c3
		a7 = c4
		a8 = E
		a9 = c5
		ba = c6
		bb = c7
		bc = bH
		bd = c8
		be = da
		bf = db
		bg = cu
		bh = dc
		bi = dd
		bj = de
		bk = df
		bl = dg
		bm = dh
		bn = di
		bo = dj
		bp = dk
		bq = dl
		br = dm
		bs = dn
		bt = do
		bu = dp
		bv = dq
		bw = dr
		bx = ds
		by = dt
		bA = du
		bB = dv
		bC = dw
		bz = 8
		goto b
	}
	goto a5
a6:
	nj = *(*int32)(unsafe.Add(a, uint32(cu)))
	ht = base.B2i32(nj == 0)
	aR = nj
	goto a7
a8:
	if ht != 0 {
		jA = ht
		goto t
	}
	re = *(*int32)(unsafe.Add(a, uint32(aR)+380))
	if uint32(re) <= uint32(E) {
		goto dm
	}
	rf = *(*int32)(unsafe.Add(a, uint32(aR)+372))
	if uint32(rf) <= uint32(E) {
		goto dn
	}
	rh = *(*int32)(unsafe.Add(a, uint32(aR)+376))
	if !(uint32(E) < uint32(rh)) {
		ri = *(*int32)(unsafe.Add(a, uint32(aR)+360))
		*(*int32)(unsafe.Add(a, uint32(E))) = ri
		*(*int32)(unsafe.Add(a, uint32(aR)+360)) = E
		cv = bH
		goto d
	}
dm:
	nk = *(*int32)(unsafe.Add(a, uint32(aR)+552))
	nl = base.B2i32(nk == 0)
	if nk == 0 {
		jA = nl
		goto t
	}
	jz = nl
	goto a9
dn:
	rg = *(*int32)(unsafe.Add(a, uint32(aR)+368))
	*(*int32)(unsafe.Add(a, uint32(E))) = rg
	*(*int32)(unsafe.Add(a, uint32(aR)+368)) = E
	cv = bH
	goto d
ba:
	m.StepsLeft = b - 1
	Fn1656(m, aR, E)
	a = m.M
	b = m.StepsLeft
	rk = m.G1
	if rk == 1 {
		aZ = jz
		a0 = cY
		a1 = cZ
		a2 = aR
		a3 = c0
		a4 = c1
		a5 = c2
		a6 = c3
		a7 = c4
		a8 = E
		a9 = c5
		ba = c6
		bb = c7
		bc = bH
		bd = c8
		be = da
		bf = db
		bg = cu
		bh = dc
		bi = dd
		bj = de
		bk = df
		bl = dg
		bm = dh
		bn = di
		bo = dj
		bp = dk
		bq = dl
		br = dm
		bs = dn
		bt = do
		bu = dp
		bv = dq
		bw = dr
		bx = ds
		by = dt
		bA = du
		bB = dv
		bC = dw
		bz = 9
		goto b
	}
	goto bb
bc:
	rn = *(*int32)(unsafe.Add(a, _consts[41]))
	hu = base.B2i32(rn == 0)
	goto bd
be:
	if hu != 0 {
		no = hu
		np = aR
		goto bk
	}
	rp = *(*int32)(unsafe.Add(a, _consts[42]))
	hv = rp
	goto bf
bg:
	m.StepsLeft = b - 1
	rr = m.T0[hv].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	b = m.StepsLeft
	rs = m.G1
	if rs == 1 {
		aZ = hv
		a0 = cY
		a1 = cZ
		a2 = aR
		a3 = c0
		a4 = c1
		a5 = c2
		a6 = c3
		a7 = c4
		a8 = E
		a9 = c5
		ba = c6
		bb = c7
		bc = bH
		bd = c8
		be = da
		bf = db
		bg = cu
		bh = dc
		bi = dd
		bj = de
		bk = df
		bl = dg
		bm = dh
		bn = di
		bo = dj
		bp = dk
		bq = dl
		br = dm
		bs = dn
		bt = do
		bu = dp
		bv = dq
		bw = dr
		bx = ds
		by = dt
		bA = du
		bB = dv
		bC = dw
		bz = 10
		goto b
	}
	jB = rr
	goto bh
bi:
	ru = 18705640
	rv = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, _consts[43])) = rv - jB
	rw = 18705676
	rx = *(*int32)(unsafe.Add(a, _consts[44]))
	nm = rx - 1
	*(*int32)(unsafe.Add(a, _consts[44])) = nm
	nn = nm
	goto bj
bl:
	rz = *(*int32)(unsafe.Add(a, _consts[45]))
	jC = rz
	goto bm
bn:
	m.StepsLeft = b - 1
	m.T0[jC].(func(*base.Module, int32))(m, E)
	a = m.M
	b = m.StepsLeft
	rB = m.G1
	if rB == 1 {
		aZ = jC
		a0 = cY
		a1 = cZ
		a2 = np
		a3 = c0
		a4 = c1
		a5 = c2
		a6 = c3
		a7 = c4
		a8 = E
		a9 = c5
		ba = c6
		bb = c7
		bc = bH
		bd = c8
		be = da
		bf = db
		bg = cu
		bh = dc
		bi = dd
		bj = de
		bk = df
		bl = dg
		bm = dh
		bn = di
		bo = dj
		bp = dk
		bq = dl
		br = dm
		bs = dn
		bt = do
		bu = dp
		bv = dq
		bw = dr
		bx = ds
		by = dt
		bA = du
		bB = dv
		bC = dw
		bz = 11
		goto b
	}
	goto bo
bp:
	m.G0 = cv + 16
	goto bq
}
func Fn2542(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aj, k8, k9, la, lb, lc, I, ld, le, lf, lg, lh, li, lj, lk, ll int32
	var lm, ln, lo, lp, lq, lr, ls, lt, lu, lv, lw, lx, ly, d, k, F int32
	var ac, dj, am, aF, dk, gv, gw, gx, cg, ch, dl, dm, gy, e, f, g int32
	var h, gz, i, lz, lA, lB, lC, lD, lE, lF, l, lG, gA, gB, gC, lH int32
	var b, dn, ad, a1, eG, lI, lJ, ci, lK, gD, lL, gE, eH, lM, lN, eI int32
	var lO, gF, lP, gG, cj, gH, gI, gJ, gK, gL, ck, lQ, lR, lS, gM, gN int32
	var lT, gO, gP, do, ay, dp, a2, lU, lV, gQ, lW, eJ, lX, gR, lY, bu int32
	var bv, cl, lZ, gS, l8, l9, ma, eK, mb, dq, mc, gT, bw, gU, gV, gW int32
	var gX, gY, md, eL, me, mf, mg, gZ, mh, mi, mj, dr, cm, cn, a3, mk int32
	var g0, ml, mm, mn, eM, mo, ds, mp, g1, bx, g2, g3, g4, dt, mq, g5 int32
	var mr, by, co, ms, g6, mt, g7, mu, mv, eN, mw, eO, mx, g8, cp, g9 int32
	var ha, hb, eP, eQ, du, at, au, av, j, my, mz, mA, eR, eS, mB, hc int32
	var bz, dv, mC, hd, mD, bA, cq, mE, he, mF, hf, mG, mH, eT, mI, eU int32
	var mJ, hg, hh, bB, hi, hj, eV, az, aA, mK, mL, aB, mM, eW, mN, hk int32
	var hl, hm, hn, ho, mO, hp, hq, hr, mP, hs, ht, mQ, mR, hu, mS, mT int32
	var ag, ak, cr, bC, an, cs, aw, mU, hv, mV, mW, mX, eX, mY, eY, mZ int32
	var hw, bD, hx, hy, eZ, e0, e1, m0, m1, dw, m2, m3, m4, hz, m5, dx int32
	var bE, bF, bG, ct, m6, hA, m7, e2, m8, m9, na, nb, nc, a4, nd, ne int32
	var nf, ng, nh, ni, nj, aG, dy, dz, dA, dB, e3, hB, nk, nl, nm, nn int32
	var no, np, nq, hC, nr, ns, hD, nt, dC, hE, hF, nu, hG, nv, nw, e4 int32
	var nx, dD, ny, nz, a5, e5, e6, nA, nB, nC, nD, hH, nE, nF, nG, nH int32
	var nI, nJ, nK, a6, nL, nM, nN, hI, nO, e7, nP, dE, nQ, hJ, bH, hK int32
	var hL, e8, e9, aR, aS, aT, nR, hM, nS, dF, cu, nT, hN, nU, nV, nW int32
	var fa, nX, dG, nY, hO, bI, hP, hQ, hR, hS, hT, nZ, hU, n0, dH, cv int32
	var n1, hV, n2, n3, n4, fb, n5, dI, n6, hW, bJ, hX, hY, hZ, cw, n7 int32
	var h0, n8, n9, fc, oa, ob, dJ, oc, h1, h2, h3, fd, cx, cy, cz, cA int32
	var cB, cC, cD, od, oe, h4, of, cE, bK, bL, og, h5, oh, h6, oi, oj int32
	var fe, ok, dK, ol, om, cF, h7, ai, ax, a7, h8, h9, ia, ff, fg, ib int32
	var aH, on, ic, oo, id, ie, op, ig, oq, or, os, al, cG, dL, dM, ot int32
	var ou, ov, ih, ow, ox, oy, ii, oz, oA, dN, aC, aD, aE, cH, oB, ij int32
	var oC, fh, oD, oE, oF, oG, oH, a8, oI, oJ, oK, oL, oM, oN, oO, aI int32
	var dO, dP, dQ, dR, fi, ik, oP, oQ, oR, oS, oT, oU, oV, il, oW, oX int32
	var im, oY, dS, in, io, oZ, ip, o0, o1, fj, o2, dT, o3, o4, a9, fk int32
	var fl, o5, o6, o7, o8, iq, o9, pa, pb, pc, pd, pe, pf, ba, pg, ph int32
	var pi, ir, pj, fm, pk, dU, pl, is, bM, it, iu, iv, bb, pm, iw, dV int32
	var aU, pn, po, pp, dW, cI, pq, fn, pr, ps, pt, pu, pv, bc, pw, px int32
	var py, pz, pA, pB, pC, bd, dX, dY, dZ, d0, d1, fo, pD, pE, pF, pG int32
	var pH, pI, pJ, ix, pK, pL, iy, pM, cJ, iz, iA, pN, iB, pO, pP, fp int32
	var pQ, fq, pR, pS, be, pT, pU, pV, pW, pX, pY, pZ, p0, bf, p1, p2 int32
	var p3, fr, p4, fs, p5, bN, p6, p7, p8, p9, qa, bg, qb, qc, qd, qe int32
	var qf, qg, qh, bh, ft, d2, cK, iC, iD, fu, qi, qj, qk, ql, qm, qn int32
	var qo, fv, qp, qq, iE, qr, fw, d3, qs, qt, d4, qu, iF, qv, qw, fx int32
	var qx, qy, iG, qz, d5, fy, fz, qA, qB, iH, qC, qD, qE, iI, iJ, iK int32
	var iL, iM, qF, qG, qH, qI, qJ, qK, bi, qL, qM, qN, qO, iN, cL, qP int32
	var qQ, d6, qR, iO, iP, fA, d7, fB, iQ, iR, iS, cM, cN, cO, cP, qS int32
	var qT, qU, fC, qV, iT, qW, cQ, bj, bk, bl, bm, bO, qX, iU, qY, qZ int32
	var q0, fD, q1, d8, q2, q3, bP, ao, cR, bn, iV, iW, iX, bQ, iY, bR int32
	var bS, q4, bT, iZ, i0, q5, i1, i2, q6, i3, i4, i5, cS, i6, i7, i8 int32
	var fE, q7, i9, q8, cT, cU, aV, aW, cV, aX, q9, ja, ra, rb, rc, fF int32
	var rd, d9, re, jb, rf, bU, jc, jd, je, cW, rg, rh, jf, ri, cX, bV int32
	var bW, rj, jg, rk, jh, rl, rm, fG, rn, ea, ro, rp, cY, ae, bX, aY int32
	var ji, jj, fH, bY, jk, jl, jm, rq, eb, cZ, bZ, ec, jn, jo, fI, jp int32
	var fJ, jq, fK, ed, rr, jr, js, jt, ju, rs, jv, rt, fL, fM, ee, ru int32
	var jw, b0, jx, jy, jz, jA, fN, jB, jC, jD, jE, jF, ef, jG, jH, c0 int32
	var c1, c2, c3, c4, c5, rv, rw, jI, rx, ry, eg, bo, b1, bp, rz, jJ int32
	var rA, rB, rC, fO, rD, eh, rE, rF, b2, jK, c6, fP, fQ, fR, fS, fT int32
	var fU, fV, fW, fX, fY, fZ, rG, f0, jL, jM, jN, jO, jP, jQ, Y, aJ int32
	var c7, f1, f2, G, f3, aZ, af, aa, ah, bq, ap, rH, rI, rJ, jR, rK int32
	var jS, aK, ei, b3, aq, ar, as, rL, jT, rM, rN, rO, f4, rP, ej, rQ int32
	var rR, b4, jU, f5, rS, rT, ek, rU, jV, rV, c8, b5, c9, rW, jW, rX int32
	var rY, rZ, f6, r0, f7, r1, jX, b6, jY, jZ, j0, f8, el, em, r2, en int32
	var r3, j1, j2, j3, da, b7, j4, eo, j5, r4, j6, r5, r6, r7, ep, b8 int32
	var db, r8, j7, r9, sa, sb, f9, sc, eq, sd, j8, b9, j9, ka, kb, ga int32
	var gb, se, kc, kd, ke, gc, kf, kg, kh, ki, aL, aM, aN, aO, aP, sf int32
	var kj, sg, er, dc, sh, kk, si, sj, sk, gd, sl, es, sm, kl, ca, km int32
	var kn, ko, kp, kq, sn, kr, so, et, dd, sp, ks, sq, sr, ss, ge, st int32
	var eu, su, kt, cb, ku, kv, kw, a0, sv, sw, kx, sx, ev, ky, kz, sy int32
	var gf, sz, sA, sB, sC, sD, br, sE, sF, sG, sH, sI, sJ, sK, aQ, ew int32
	var ex, ey, ez, gg, kA, sL, sM, sN, sO, sP, sQ, sR, kB, sS, sT, kC int32
	var sU, eA, kD, kE, sV, kF, sW, sX, gh, sY, eB, sZ, s0, bs, gi, gj int32
	var s1, s2, s3, s4, kG, s5, s6, s7, s8, s9, ta, tb, bt, tc, td, te int32
	var kH, tf, gk, tg, eC, th, ti, cc, kI, kJ, tj, gl, tk, tl, eD, tm int32
	var kK, kL, kM, kN, kO, ab, Z, J, H, K, L, N, O, P, Q, R int32
	var S, T, U, V, W, tn, kP, cd, eE, to, kQ, tp, de, ce, tq, kR int32
	var tr, ts, tt, gm, tu, gn, tv, kS, cf, kT, kU, kV, gp, gq, gr, tw int32
	var kW, gs, tx, ty, df, dg, dh, tz, kX, tA, tB, tC, tD, tE, tF, kY int32
	var kZ, k0, k1, di, gt, tG, tH, tI, k2, k3, tJ, k4, tK, tL, k5, tM int32
	var gu, tN, tO, eF, tP, k6, k7, tQ, n, o, p, q, r, s, t, u int32
	var v, w, x, y, z, A, B, C, D, E, tR, tS, tT, tU, tV, tW int32
	var X, tX, tY, tZ int32
	_ = qB
	aj = 0
	k8 = m.G1
	if k8 == 2 {
		goto u
	}
	d = l0
	k = l1
	F = l2
	ac = l3
	dj = l4
	am = l5
	aF = l6
	dk = l7
	gv = aj
	gw = aj
	gx = aj
	cg = aj
	ch = aj
	dl = aj
	dm = aj
	gy = aj
	e = aj
	f = aj
	g = aj
	h = aj
	gz = aj
	i = aj
v:
	lz = m.G1
	if lz == 2 {
		goto w
	}
	l = aj
x:
	lG = m.G1
	if lG == 0 {
		goto y
	}
	b = gv
	dn = gw
	ad = gx
	a1 = gy
	eG = gz
z:
	lI = m.G1
	if lI == 0 {
		goto A
	}
	ci = dn
B:
	lK = m.G1
	if ci != 0 {
		goto C
	}
	gD = 1
D:
	if gD != 0 {
		goto E
	}
	gF = ch
F:
	lP = m.G1
	if lP == 0 {
		goto G
	}
	gH = ci
	gI = cg
	gJ = gF
H:
	gK = gH
	gL = gI
	ck = gJ
I:
	lQ = m.G1
	if lQ == 0 {
		goto J
	}
	do = gK
	ay = gL
	dp = dl
	a2 = dm
K:
	lU = m.G1
	if base.B2i32(lU == 0)|base.B2i32(l == 1) != 0 {
		goto L
	}
	eJ = aF
M:
	lX = m.G1
	if lX == 0 {
		goto N
	}
	bu = eJ
	bv = do
	cl = dp
O:
	lZ = m.G1
	if cl != 0 {
		goto P
	}
	gS = 1
Q:
	if gS != 0 {
		goto R
	}
	dq = bu
S:
	mc = m.G1
	if mc == 0 {
		goto T
	}
	gU = bv
	gV = cl
U:
	gW = dq
	gX = gU
	gY = gV
V:
	md = m.G1
	if md == 0 {
		goto W
	}
	dr = gW
	cm = gX
	cn = ck
	a3 = gY
X:
	mk = m.G1
	if cn != 0 {
		goto Y
	}
	g0 = 1
Z:
	if g0 != 0 {
		goto aa
	}
	ds = dr
ab:
	mp = m.G1
	if mp == 0 {
		goto ac
	}
	g2 = ds
	g3 = cn
ad:
	g4 = g2
	dt = g3
ae:
	mq = m.G1
	if mq == 0 {
		goto af
	}
	by = g4
	co = cm
ag:
	ms = m.G1
	if co != 0 {
		goto ah
	}
	g6 = 1
ai:
	if g6 != 0 {
		goto aj
	}
	eO = am
ak:
	mx = m.G1
	if mx == 0 {
		goto al
	}
	ha = by
	hb = co
am:
	eP = eO
	eQ = ha
	du = hb
	at = ay
	au = dt
	av = a3
	j = a2
f:
	my = m.G1
	if my == 0 {
		goto an
	}
	eR = eP
	eS = eQ
ao:
	mB = m.G1
	if mB == 0 {
		goto ap
	}
	bz = eR
	dv = eS
aq:
	mC = m.G1
	if mC == 0 {
		goto ar
	}
	bA = dv
	cq = du
as:
	mE = m.G1
	if cq != 0 {
		goto at
	}
	he = 1
au:
	if he != 0 {
		goto av
	}
	eU = bz
aw:
	mJ = m.G1
	if mJ == 0 {
		goto ax
	}
	hi = bA
	hj = cq
ay:
	eV = eU
	az = hi
	aA = hj
g:
	mK = m.G1
	if mK == 0 {
		goto az
	}
	aB = eV
aA:
	mM = m.G1
	if mM == 0 {
		goto aB
	}
	ag = aB
	ak = az
	cr = aA
	bC = ad
	an = at
	cs = au
	aw = av
aC:
	mU = m.G1
	if cs != 0 {
		goto aD
	}
	hv = 1
aE:
	if hv != 0 {
		goto aF
	}
	eY = cr
aG:
	mZ = m.G1
	if mZ == 0 {
		goto aH
	}
	hx = bC
	hy = cs
aI:
	eZ = eY
	e0 = hx
	e1 = hy
aJ:
	m0 = m.G1
	if m0 == 0 {
		goto aK
	}
	dw = ac
aL:
	m2 = m.G1
	if m2 == 0 {
		goto aM
	}
	dx = F
	bE = dw
	bF = eZ
	bG = e0
	ct = e1
aN:
	m6 = m.G1
	if ct != 0 {
		goto aO
	}
	hA = 1
aP:
	if hA != 0 {
		goto aQ
	}
	dE = dx
aR:
	nQ = m.G1
	if nQ == 0 {
		goto aS
	}
	hK = dE
	hL = ct
aT:
	e8 = hK
	e9 = bE
	aR = bF
	aS = bG
	aT = hL
h:
	nR = m.G1
	if nR == 0 {
		goto aU
	}
	dF = e8
	cu = e9
aV:
	nT = m.G1
	if cu != 0 {
		goto aW
	}
	hN = 1
aX:
	if hN != 0 {
		goto aY
	}
	dG = dF
aZ:
	nY = m.G1
	if nY == 0 {
		goto a0
	}
	hQ = dG
	hR = cu
a1:
	hS = hQ
	hT = hR
a2:
	nZ = m.G1
	if nZ == 0 {
		goto a3
	}
	dH = hS
	cv = hT
a4:
	n1 = m.G1
	if cv != 0 {
		goto a5
	}
	hV = 1
a6:
	if hV != 0 {
		goto a7
	}
	dI = dH
a8:
	n6 = m.G1
	if n6 == 0 {
		goto a9
	}
	hX = dI
	hY = cv
ba:
	hZ = hX
	cw = hY
bb:
	n7 = m.G1
	if n7 == 0 {
		goto bc
	}
	h3 = hZ
	fd = cw
	cx = ag
	cy = ak
	cz = aR
	cA = aS
	cB = an
	cC = aT
	cD = aw
bd:
	od = m.G1
	if od == 0 {
		goto be
	}
	cE = d
	bK = h3
	bL = fd
bf:
	og = m.G1
	if bL != 0 {
		goto bg
	}
	h5 = 1
bh:
	if h5 != 0 {
		goto bi
	}
	dK = cE
bj:
	ol = m.G1
	if ol == 0 {
		goto bk
	}
	ai = dK
	ax = bK
	a7 = bL
	h8 = cx
	h9 = cy
	ia = cz
	ff = cA
	fg = cB
	ib = cC
	aH = cD
bl:
	on = m.G1
	if on == 0 {
		goto bm
	}
	al = h8
	cG = h9
	dL = ia
	dM = ib
bn:
	ot = m.G1
	if base.B2i32(ot == 0)|base.B2i32(l == 11) != 0 {
		goto bo
	}
	ih = cG
bp:
	ow = m.G1
	if ow == 0 {
		goto bq
	}
	dN = ih
	aC = dL
	aD = ff
	aE = fg
	cH = dM
br:
	oB = m.G1
	if cH != 0 {
		goto bs
	}
	ij = 1
bt:
	if ij != 0 {
		goto bu
	}
	dU = dN
bv:
	pl = m.G1
	if pl == 0 {
		goto bw
	}
	it = dU
	iu = cH
bx:
	iv = it
	bb = iu
by:
	pm = m.G1
	if pm == 0 {
		goto bz
	}
	dV = a7
	aU = iv
bA:
	pn = m.G1
	if pn == 0 {
		goto bB
	}
	dW = ax
	cI = dV
bC:
	pq = m.G1
	if base.B2i32(pq == 0)|base.B2i32(l == 13) != 0 {
		goto bD
	}
	fs = dW
bE:
	p5 = m.G1
	if base.B2i32(p5 == 0)|base.B2i32(l == 14) != 0 {
		goto bF
	}
bG:
	iN = fs
	cL = cI
bH:
	qP = m.G1
	if qP == 0 {
		goto bI
	}
	fA = ai
	d7 = iN
	fB = cL
	iQ = al
	iR = aU
	iS = aC
	cM = aD
	cN = aE
	cO = bb
	cP = aH
bJ:
	qS = m.G1
	if qS == 0 {
		goto bK
	}
	cQ = fA
	bj = d7
	bk = fB
	bl = iQ
	bm = iR
	bO = iS
bL:
	qX = m.G1
	if bO != 0 {
		goto bM
	}
	iU = 1
bN:
	if iU != 0 {
		goto bO
	}
	d8 = cQ
bP:
	q2 = m.G1
	if q2 == 0 {
		goto bQ
	}
	ao = d8
	cR = bj
	bn = bk
	iV = bl
	iW = bm
	iX = bO
	bQ = cM
	iY = cN
	bR = cO
	bS = cP
bR:
	q4 = m.G1
	if q4 == 0 {
		goto bS
	}
	cT = ao
	cU = cR
	aV = iV
	aW = iW
	cV = iX
	aX = iY
bT:
	q9 = m.G1
	if cV != 0 {
		goto bU
	}
	ja = 1
bV:
	if ja != 0 {
		goto bW
	}
	d9 = cT
bX:
	re = m.G1
	if re == 0 {
		goto bY
	}
	jc = d9
	jd = cV
bZ:
	je = jc
	cW = jd
b0:
	rg = m.G1
	if rg == 0 {
		goto b1
	}
	cX = je
	bV = cU
	bW = bn
b2:
	rj = m.G1
	if bW != 0 {
		goto b3
	}
	jg = 1
b4:
	if jg != 0 {
		goto b5
	}
	ea = cX
b6:
	ro = m.G1
	if ro == 0 {
		goto b7
	}
	ae = ea
	bX = bV
	aY = bW
	ji = aV
	jj = aW
	fH = cW
	bY = bQ
	jk = aX
	jl = bR
	jm = bS
b8:
	rq = m.G1
	if rq == 0 {
		goto b9
	}
	jF = ae
	ef = bX
	jG = aY
	jH = ji
	c0 = jj
	c1 = fH
	c2 = bY
	c3 = jk
	c4 = jl
	c5 = jm
ca:
	rv = m.G1
	if rv == 0 {
		goto cb
	}
	eg = jF
	bo = ef
	b1 = jG
	bp = jH
cc:
	rz = m.G1
	if b1 != 0 {
		goto cd
	}
	jJ = 1
ce:
	if jJ != 0 {
		goto cf
	}
	eh = eg
cg:
	rE = m.G1
	if rE == 0 {
		goto ch
	}
	c6 = eh
	fP = bo
	fQ = b1
	fR = bp
	fS = c0
	fT = c1
	fU = c2
	fV = c3
	fW = c4
	fX = c5
	fY = j
	fZ = e
i:
	rG = m.G1
	if rG == 0 {
		goto ci
	}
	jN = fR
	jO = fT
	jP = fX
	jQ = f
cj:
	Y = c6
	aJ = fP
	c7 = fQ
	f1 = jN
	f2 = fS
	G = jO
	f3 = fU
	aZ = fV
	af = fW
	aa = jP
	ah = fY
	bq = fZ
	ap = jQ
j:
	rH = m.G1
	if rH == 0 {
		goto ck
	}
	aK = f1
	ei = f2
	b3 = f3
	aq = g
	ar = h
	as = i
cl:
	rL = m.G1
	jT = 0
	if as&base.B2i32(rL == jT) == jT {
		goto cm
	}
	ej = ei
cn:
	rQ = m.G1
	if rQ == 0 {
		goto co
	}
	jU = ej
cp:
	f5 = jU
cq:
	rS = m.G1
	if rS == 0 {
		goto cr
	}
	ek = c7
cs:
	rU = m.G1
	if rU == 0 {
		goto ct
	}
	c8 = ek
	b5 = f5
	c9 = b3
cu:
	rW = m.G1
	if c9 != 0 {
		goto cv
	}
	jW = 1
cw:
	if jW != 0 {
		goto cx
	}
	f7 = c8
cy:
	r1 = m.G1
	if r1 == 0 {
		goto cz
	}
	jZ = b5
	j0 = c9
cA:
	f8 = f7
	el = jZ
	em = j0
k:
	r2 = m.G1
	if r2 != 0 {
		goto cB
	}
	en = base.B2i32(aZ <= 0)
cC:
	r3 = m.G1
	if r3 == 0 {
		goto cD
	}
	j1 = aK
	j2 = el
cE:
	j3 = en
	da = j1
	b7 = j2
	j4 = em
	eo = aZ
	j5 = bq
cF:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	r4 = m.G1
	if r4 == 0 {
		goto cG
	}
	ep = j3
	b8 = j4
	db = j5
cH:
	r8 = m.G1
	if db != 0 {
		goto cI
	}
	j7 = 1
cJ:
	if j7 != 0 {
		goto cK
	}
	eq = ep
cL:
	sd = m.G1
	if sd == 0 {
		goto cM
	}
	ka = eq
	kb = db
cN:
	ga = ka
	gb = kb
cO:
	se = m.G1
	if se == 0 {
		goto cP
	}
	kf = da
	kg = b7
	kh = eo
cQ:
	ki = ga
	aL = kf
	aM = kg
	aN = b8
	aO = kh
	aP = gb
cR:
	sf = m.G1
	if sf == 0 {
		goto cS
	}
	er = aJ
	dc = ki
cT:
	sh = m.G1
	if dc != 0 {
		goto cU
	}
	kk = 1
cV:
	if kk != 0 {
		goto cW
	}
	es = er
cX:
	sm = m.G1
	if sm == 0 {
		goto cY
	}
	kn = es
	ko = dc
cZ:
	kp = kn
	kq = ko
c0:
	sn = m.G1
	if sn == 0 {
		goto c1
	}
	et = kp
	dd = kq
c2:
	sp = m.G1
	if dd != 0 {
		goto c3
	}
	ks = 1
c4:
	if ks != 0 {
		goto c5
	}
	eu = et
c6:
	su = m.G1
	if su == 0 {
		goto c7
	}
	ku = eu
	kv = dd
c8:
	kw = ku
	a0 = kv
c9:
	sv = m.G1
	sw = m.G1
	if sw != 0 {
		goto da
	}
	kx = *(*int32)(unsafe.Add(a, uint32(b)+108))
	sx = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ev = kx
	ky = base.B2i32(kx < sx)
db:
	if ky != 0 {
		goto dc
	}
	kz = 1
dd:
	if kz != 0 {
		goto de
	}
	eC = ev
df:
	th = m.G1
	if th == 0 {
		goto dg
	}
	kI = eC
dh:
	kJ = kI
di:
	tj = m.G1
	if tj == 0 {
		goto dj
	}
	kO = kJ
dk:
	ab = Y
	Z = kO
	J = a0
	H = aL
	K = aM
	L = G
	N = aN
	O = aO
	P = af
	Q = aa
	R = ah
	S = aP
	T = ap
	U = aq
	V = ar
	W = as
b:
	tn = m.G1
	if tn == 0 {
		goto dl
	}
	cd = ab
	eE = k
dm:
	to = m.G1
	if to == 0 {
		goto dn
	}
	de = eE
	ce = Z
do:
	tq = m.G1
	if de != 0 {
		goto dp
	}
	kR = 1
dq:
	if kR != 0 {
		goto dr
	}
	gn = cd
ds:
	tv = m.G1
	if tv == 0 {
		goto dt
	}
	kU = de
	kV = ce
du:
	gp = gn
	gq = kU
	gr = kV
l:
	tw = m.G1
	if tw == 0 {
		goto dv
	}
	df = gp
	dg = gq
	dh = gr
dw:
	tz = m.G1
	if dg != 0 {
		goto dx
	}
	kX = 1
dy:
	if kX != 0 {
		goto dz
	}
dA:
	tE = m.G1
	if tE == 0 {
		goto dB
	}
	k0 = df
	k1 = dg
dC:
	di = k0
	gt = k1
dD:
	tG = m.G1
	tH = m.G1
	if tH != 0 {
		goto dE
	}
	tI = *(*int32)(unsafe.Add(a, uint32(b)+112))
	k2 = base.B2i32(di < tI)
dF:
	if k2 != 0 {
		goto dG
	}
	k3 = 1
dH:
	if k3 != 0 {
		goto dI
	}
	gu = di
dJ:
	tN = m.G1
	if tN == 0 {
		goto dK
	}
m:
	tP = m.G1
	if tP != 0 {
		goto dL
	}
	k6 = a1
dM:
	k7 = k6
dN:
	tQ = m.G1
	if tQ == 0 {
		goto dO
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	k9 = m.G2
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(k9))) = lb - 88
	lc = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(lc)))
	ld = *(*int32)(unsafe.Add(a, uint32(I)))
	le = *(*int32)(unsafe.Add(a, uint32(I)+8))
	lf = *(*int32)(unsafe.Add(a, uint32(I)+12))
	lg = *(*int32)(unsafe.Add(a, uint32(I)+16))
	lh = *(*int32)(unsafe.Add(a, uint32(I)+20))
	li = *(*int32)(unsafe.Add(a, uint32(I)+24))
	lj = *(*int32)(unsafe.Add(a, uint32(I)+28))
	lk = *(*int32)(unsafe.Add(a, uint32(I)+32))
	ll = *(*int32)(unsafe.Add(a, uint32(I)+36))
	lm = *(*int32)(unsafe.Add(a, uint32(I)+40))
	ln = *(*int32)(unsafe.Add(a, uint32(I)+44))
	lo = *(*int32)(unsafe.Add(a, uint32(I)+48))
	lp = *(*int32)(unsafe.Add(a, uint32(I)+52))
	lq = *(*int32)(unsafe.Add(a, uint32(I)+56))
	lr = *(*int32)(unsafe.Add(a, uint32(I)+60))
	ls = *(*int32)(unsafe.Add(a, uint32(I)+64))
	lt = *(*int32)(unsafe.Add(a, uint32(I)+68))
	lu = *(*int32)(unsafe.Add(a, uint32(I)+72))
	lv = *(*int32)(unsafe.Add(a, uint32(I)+76))
	lw = *(*int32)(unsafe.Add(a, uint32(I)+80))
	lx = *(*int32)(unsafe.Add(a, uint32(I)+84))
	ly = *(*int32)(unsafe.Add(a, uint32(I)+4))
	d = ld
	k = ly
	F = le
	ac = lf
	dj = lg
	am = lh
	aF = li
	dk = lj
	gv = lk
	gw = ll
	gx = lm
	cg = ln
	ch = lo
	dl = lp
	dm = lq
	gy = lr
	e = ls
	f = lt
	g = lu
	h = lv
	gz = lw
	i = lx
	goto v
a:
	tR = m.G2
	tS = *(*int32)(unsafe.Add(a, uint32(tR)))
	*(*int32)(unsafe.Add(a, uint32(tS))) = E
	tT = m.G2
	tU = m.G2
	tV = *(*int32)(unsafe.Add(a, uint32(tU)))
	*(*int32)(unsafe.Add(a, uint32(tT))) = tV + 4
	tW = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(tW)))
	*(*int32)(unsafe.Add(a, uint32(X))) = n
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = dj
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(X)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(X)+28)) = dk
	*(*int32)(unsafe.Add(a, uint32(X)+32)) = b
	*(*int32)(unsafe.Add(a, uint32(X)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(X)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(X)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(X)+48)) = w
	*(*int32)(unsafe.Add(a, uint32(X)+52)) = x
	*(*int32)(unsafe.Add(a, uint32(X)+56)) = y
	*(*int32)(unsafe.Add(a, uint32(X)+60)) = a1
	*(*int32)(unsafe.Add(a, uint32(X)+64)) = z
	*(*int32)(unsafe.Add(a, uint32(X)+68)) = A
	*(*int32)(unsafe.Add(a, uint32(X)+72)) = B
	*(*int32)(unsafe.Add(a, uint32(X)+76)) = C
	*(*int32)(unsafe.Add(a, uint32(X)+80)) = eG
	*(*int32)(unsafe.Add(a, uint32(X)+84)) = D
	tX = m.G2
	tY = m.G2
	tZ = *(*int32)(unsafe.Add(a, uint32(tY)))
	*(*int32)(unsafe.Add(a, uint32(tX))) = tZ + 88
	m.StepsLeft = c
	return 0
w:
	lA = m.G2
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = lC - 4
	lD = m.G2
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	l = lF
	goto x
y:
	gA = *(*int32)(unsafe.Add(a, uint32(d)+64))
	gB = gA - 1
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	lH = *(*int32)(unsafe.Add(a, uint32(gC)+108))
	b = gC
	dn = base.B2i32(am == 0)
	ad = gB
	a1 = lH
	eG = gA
	goto z
A:
	if dn != 0 {
		eP = am
		eQ = aF
		du = dn
		at = cg
		au = ch
		av = dl
		j = dm
		goto f
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ci = base.B2i32(a1 < lJ)
	goto B
C:
	gD = lK
	goto D
E:
	lL = m.G1
	gE = 0
	if base.B2i32(lL == gE)|base.B2i32(l == gE) != 0 {
		goto dP
	}
	eI = ch
dQ:
	lO = m.G1
	if lO == 0 {
		gK = ci
		gL = cg
		ck = eI
		goto I
	}
	gF = eI
	goto F
dP:
	eH = 0
	m.StepsLeft = c - 1
	lM = Fn1851(m, b, 17, am, eH, eH)
	a = m.M
	c = m.StepsLeft
	lN = m.G1
	if lN == 1 {
		n = d
		o = k
		p = F
		q = ac
		r = am
		s = aF
		t = ci
		u = ad
		v = cg
		w = ch
		x = dl
		y = dm
		z = e
		A = f
		B = g
		C = h
		D = i
		E = eH
		goto a
	}
	eI = lM
	goto dQ
G:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a1 + 1
	gG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cj = gG + a1*20
	*(*int32)(unsafe.Add(a, uint32(cj)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(cj)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(cj)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(cj))) = 17
	gH = gG
	gI = cj
	gJ = a1
	goto H
J:
	lR = *(*int32)(unsafe.Add(a, uint32(F)+16))
	lS = *(*int32)(unsafe.Add(a, uint32(F)+12))
	gM = 0
	gN = base.B2i32(aF == gM)
	if gN == gM {
		goto dR
	}
	gP = gN
dS:
	do = lR
	ay = am + 1
	dp = lS
	a2 = gP
	goto K
dR:
	lT = *(*int32)(unsafe.Add(a, uint32(aF)))
	gO = lT + 1
	*(*int32)(unsafe.Add(a, uint32(aF))) = gO
	gP = gO
	goto dS
L:
	m.StepsLeft = c - 1
	lV = Fn2282(m, b, 91, dp, ay, do, aF, -9)
	a = m.M
	c = m.StepsLeft
	gQ = 1
	lW = m.G1
	if lW == gQ {
		n = d
		o = k
		p = F
		q = ac
		r = am
		s = aF
		t = do
		u = ad
		v = ay
		w = ck
		x = dp
		y = a2
		z = e
		A = f
		B = g
		C = h
		D = i
		E = gQ
		goto a
	}
	eJ = lV
	goto M
N:
	gR = *(*int32)(unsafe.Add(a, uint32(b)+108))
	lY = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bu = eJ + 2
	bv = gR
	cl = base.B2i32(gR < lY)
	goto O
P:
	gS = lZ
	goto Q
R:
	l8 = m.G1
	if base.B2i32(l8 == 0)|base.B2i32(l == 2) != 0 {
		goto dT
	}
	eK = bu
dU:
	mb = m.G1
	if mb == 0 {
		gW = eK
		gX = bv
		gY = cl
		goto V
	}
	dq = eK
	goto S
dT:
	m.StepsLeft = c - 1
	l9 = Fn1851(m, b, 14, bu, ad, bu)
	a = m.M
	c = m.StepsLeft
	ma = m.G1
	if ma == 1 {
		n = d
		o = k
		p = F
		q = ac
		r = am
		s = bu
		t = bv
		u = ad
		v = ay
		w = ck
		x = cl
		y = a2
		z = e
		A = f
		B = g
		C = h
		D = i
		E = 2
		goto a
	}
	eK = l9
	goto dU
T:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bv + 1
	gT = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bw = gT + bv*20
	*(*int32)(unsafe.Add(a, uint32(bw)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = dq
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = dq
	*(*int32)(unsafe.Add(a, uint32(bw))) = 14
	gU = bw
	gV = gT
	goto U
W:
	eL = *(*int32)(unsafe.Add(a, uint32(b)+108))
	me = *(*int32)(unsafe.Add(a, uint32(b)))
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(me)+83)))
	if mf != 0 {
		goto dV
	}
	mg = *(*int32)(unsafe.Add(a, uint32(b)+104))
	gZ = mg + ck*20
dW:
	*(*int32)(unsafe.Add(a, uint32(gZ)+8)) = eL
	mh = *(*int32)(unsafe.Add(a, uint32(F)+12))
	mi = *(*int32)(unsafe.Add(a, uint32(b)+112))
	mj = *(*int32)(unsafe.Add(a, uint32(F)+16))
	dr = eL
	cm = mj - 1
	cn = base.B2i32(eL < mi)
	a3 = mh
	goto X
dV:
	gZ = 18706056
	goto dW
Y:
	g0 = mk
	goto Z
aa:
	ml = m.G1
	if base.B2i32(ml == 0)|base.B2i32(l == 3) != 0 {
		goto dX
	}
	eM = dr
dY:
	mo = m.G1
	if mo == 0 {
		g4 = eM
		dt = cn
		goto ae
	}
	ds = eM
	goto ab
dX:
	m.StepsLeft = c - 1
	mm = Fn1851(m, b, 81, a3, ay, cm)
	a = m.M
	c = m.StepsLeft
	mn = m.G1
	if mn == 1 {
		n = d
		o = k
		p = F
		q = ac
		r = am
		s = dr
		t = cm
		u = ad
		v = ay
		w = cn
		x = a3
		y = a2
		z = e
		A = f
		B = g
		C = h
		D = i
		E = 3
		goto a
	}
	eM = mm
	goto dY
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ds + 1
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bx = g1 + ds*20
	*(*int32)(unsafe.Add(a, uint32(bx)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(bx)+12)) = cm
	*(*int32)(unsafe.Add(a, uint32(bx)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(bx))) = 81
	g2 = bx
	g3 = g1
	goto ad
af:
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	mr = *(*int32)(unsafe.Add(a, uint32(b)+112))
	by = g5
	co = base.B2i32(g5 < mr)
	goto ag
ah:
	g6 = ms
	goto ai
aj:
	mt = m.G1
	if base.B2i32(mt == 0)|base.B2i32(l == 4) != 0 {
		goto dZ
	}
	eN = am
d0:
	mw = m.G1
	if mw == 0 {
		eP = eN
		eQ = by
		du = co
		at = ay
		au = dt
		av = a3
		j = a2
		goto f
	}
	eO = eN
	goto ak
dZ:
	g7 = 1
	m.StepsLeft = c - 1
	mu = Fn1851(m, b, 72, g7, am, 0)
	a = m.M
	c = m.StepsLeft
	mv = m.G1
	if mv == g7 {
		n = d
		o = k
		p = F
		q = ac
		r = am
		s = by
		t = co
		u = ad
		v = ay
		w = dt
		x = a3
		y = a2
		z = e
		A = f
		B = g
		C = h
		D = i
		E = 4
		goto a
	}
	eN = mu
	goto d0
al:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = by + 1
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cp = g8 + by*20
	g9 = 0
	*(*int32)(unsafe.Add(a, uint32(cp)+16)) = g9
	*(*int32)(unsafe.Add(a, uint32(cp)+12)) = g9
	*(*int32)(unsafe.Add(a, uint32(cp)+8)) = eO
	*(*int64)(unsafe.Add(a, uint32(cp))) = 4294967368
	ha = cp
	hb = g8
	goto am
an:
	mz = *(*int32)(unsafe.Add(a, uint32(d)))
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(mz)+83)))
	eR = 0
	eS = mA
	goto ao
ap:
	if eS != 0 {
		k7 = eR
		goto dN
	}
	hc = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bz = hc
	dv = base.B2i32(hc <= 0)
	goto aq
ar:
	if dv != 0 {
		eV = bz
		az = dv
		aA = du
		goto g
	}
	hd = *(*int32)(unsafe.Add(a, uint32(b)+108))
	mD = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bA = hd
	cq = base.B2i32(hd < mD)
	goto as
at:
	he = mE
	goto au
av:
	mF = m.G1
	if base.B2i32(mF == 0)|base.B2i32(l == 5) != 0 {
		goto d1
	}
	eT = bz
d2:
	mI = m.G1
	if mI == 0 {
		eV = eT
		az = bA
		aA = cq
		goto g
	}
	eU = eT
	goto aw
d1:
	hf = 1
	m.StepsLeft = c - 1
	mG = Fn1851(m, b, 60, bz, ad, hf)
	a = m.M
	c = m.StepsLeft
	mH = m.G1
	if mH == hf {
		n = d
		o = k
		p = F
		q = ac
		r = bz
		s = bA
		t = cq
		u = ad
		v = at
		w = au
		x = av
		y = j
		z = e
		A = f
		B = g
		C = h
		D = i
		E = 5
		goto a
	}
	eT = mG
	goto d2
ax:
	hg = 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bA + hg
	hh = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bB = hh + bA*20
	*(*int32)(unsafe.Add(a, uint32(bB)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = hg
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = eU
	*(*int32)(unsafe.Add(a, uint32(bB))) = 60
	hi = bB
	hj = hh
	goto ay
az:
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	aB = mL - 1
	goto aA
aB:
	switch aB {
	case 0:
		h3 = F
		fd = ac
		cx = aB
		cy = az
		cz = aA
		cA = ad
		cB = at
		cC = au
		cD = av
		goto bd
	case 1:
		ab = d
		Z = F
		J = ac
		H = aB
		K = az
		L = aA
		N = ad
		O = at
		P = au
		Q = av
		R = j
		S = e
		T = f
		U = g
		V = h
		W = i
		goto b
	case 2, 5, 9, 11:
	case 3, 4:
		ae = d
		bX = F
		aY = ac
		ji = aB
		jj = az
		fH = aA
		bY = ad
		jk = at
		jl = au
		jm = av
		goto b8
	default:
		jF = d
		ef = F
		jG = ac
		jH = aB
		c0 = az
		c1 = aA
		c2 = ad
		c3 = at
		c4 = au
		c5 = av
		goto ca
	case 7:
		fA = d
		d7 = F
		fB = ac
		iQ = aB
		iR = az
		iS = aA
		cM = ad
		cN = at
		cO = au
		cP = av
		goto bJ
	case 8:
		ai = d
		ax = F
		a7 = ac
		h8 = aB
		h9 = az
		ia = aA
		ff = ad
		fg = at
		ib = au
		aH = av
		goto bl
	case 10:
		ao = d
		cR = F
		bn = ac
		iV = aB
		iW = az
		iX = aA
		bQ = ad
		iY = at
		bR = au
		bS = av
		goto bR
	}
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if eW == 0 {
		goto d3
	}
	hl = eW - 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(hl)
	hm = hl & 255
	hn = *(*int32)(unsafe.Add(a, uint32(hm<<2+d)+132))
	if hm != 0 {
		goto d4
	}
	ho = hn
d5:
	mO = *(*int32)(unsafe.Add(a, uint32(d)+48))
	hp = mO + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = hp
	hs = ho
	ht = hp
d6:
	mQ = *(*int32)(unsafe.Add(a, uint32(F)+12))
	mR = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	hu = *(*int32)(unsafe.Add(a, uint32(b)+108))
	mS = *(*int32)(unsafe.Add(a, uint32(b)+112))
	mT = *(*int32)(unsafe.Add(a, uint32(F)+16))
	ag = hs
	ak = ht
	cr = mT
	bC = hu
	an = mR
	cs = base.B2i32(hu < mS)
	aw = mQ
	goto aC
d4:
	hq = 2
	hr = eW - hq
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(hr)
	mP = *(*int32)(unsafe.Add(a, uint32(hr&255<<(uint(hq)%32)+d)+132))
	hs = hn
	ht = mP
	goto d6
d3:
	mN = *(*int32)(unsafe.Add(a, uint32(d)+48))
	hk = mN + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = hk
	ho = hk
	goto d5
aD:
	hv = mU
	goto aE
aF:
	mV = m.G1
	if base.B2i32(mV == 0)|base.B2i32(l == 6) != 0 {
		goto d7
	}
	eX = cr
d8:
	mY = m.G1
	if mY == 0 {
		eZ = eX
		e0 = bC
		e1 = cs
		goto aJ
	}
	eY = eX
	goto aG
d7:
	m.StepsLeft = c - 1
	mW = Fn1851(m, b, 98, aw, cr, ag)
	a = m.M
	c = m.StepsLeft
	mX = m.G1
	if mX == 1 {
		n = d
		o = k
		p = F
		q = ac
		r = ag
		s = ak
		t = cr
		u = bC
		v = an
		w = cs
		x = aw
		y = j
		z = e
		A = f
		B = g
		C = h
		D = i
		E = 6
		goto a
	}
	eX = mW
	goto d8
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bC + 1
	hw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bD = hw + bC*20
	*(*int32)(unsafe.Add(a, uint32(bD)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = eY
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(bD))) = 98
	hx = bD
	hy = hw
	goto aI
aK:
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	dw = base.B2i32(m1 != 3)
	goto aL
aM:
	if dw != 0 {
		e8 = F
		e9 = dw
		aR = eZ
		aS = e0
		aT = e1
		goto h
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(F)+16))
	m4 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	hz = *(*int32)(unsafe.Add(a, uint32(b)+108))
	m5 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dx = hz
	bE = an + 1
	bF = m4
	bG = m3
	ct = base.B2i32(hz < m5)
	goto aN
aO:
	hA = m6
	goto aP
aQ:
	m7 = m.G1
	if base.B2i32(m7 == 0)|base.B2i32(l == 7) != 0 {
		goto d9
	}
	e7 = dx
ea:
	nP = m.G1
	if nP == 0 {
		e8 = e7
		e9 = bE
		aR = bF
		aS = bG
		aT = ct
		goto h
	}
	dE = e7
	goto aR
d9:
	e2 = 0
	m8 = m.G1
	if m8 == 2 {
		goto eb
	}
	aG = b
	dy = 140
	dz = bE
	dA = ag
	dB = bF
	e3 = bG
	hB = e2
ec:
	nk = m.G1
	if nk == 2 {
		goto ed
	}
	hC = e2
ee:
	nr = m.G1
	ns = m.G1
	if ns != 0 {
		goto ef
	}
	hD = *(*int32)(unsafe.Add(a, uint32(aG)+108))
	nt = *(*int32)(unsafe.Add(a, uint32(aG)+112))
	dC = hD
	hE = base.B2i32(hD < nt)
eg:
	if hE != 0 {
		goto eh
	}
	hF = 1
ei:
	if hF != 0 {
		goto ej
	}
	dD = dC
ek:
	ny = m.G1
	if ny == 0 {
		goto el
	}
em:
	e6 = dD
en:
	nA = m.G1
	if nA == 0 {
		goto eo
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	nO = m.G1
	if nO == 1 {
		n = d
		o = k
		p = dx
		q = bE
		r = ag
		s = ak
		t = bF
		u = bG
		v = an
		w = ct
		x = aw
		y = j
		z = e
		A = f
		B = g
		C = h
		D = i
		E = 7
		goto a
	}
	e7 = hI
	goto ea
eb:
	m9 = m.G2
	na = m.G2
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	*(*int32)(unsafe.Add(a, uint32(m9))) = nb - 28
	nc = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(nc)))
	nd = *(*int32)(unsafe.Add(a, uint32(a4)))
	ne = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	nf = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	ng = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	nh = *(*int32)(unsafe.Add(a, uint32(a4)+16))
	ni = *(*int32)(unsafe.Add(a, uint32(a4)+20))
	nj = *(*int32)(unsafe.Add(a, uint32(a4)+24))
	aG = nd
	dy = ne
	dz = nf
	dA = ng
	dB = nh
	e3 = ni
	hB = nj
	goto ec
ep:
	nF = m.G2
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	*(*int32)(unsafe.Add(a, uint32(nG))) = 0
	nH = m.G2
	nI = m.G2
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	*(*int32)(unsafe.Add(a, uint32(nH))) = nJ + 4
	nK = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(nK)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = aG
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = dy
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = dz
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = dA
	*(*int32)(unsafe.Add(a, uint32(a6)+16)) = dB
	*(*int32)(unsafe.Add(a, uint32(a6)+20)) = e3
	*(*int32)(unsafe.Add(a, uint32(a6)+24)) = dC
	nL = m.G2
	nM = m.G2
	nN = *(*int32)(unsafe.Add(a, uint32(nM)))
	*(*int32)(unsafe.Add(a, uint32(nL))) = nN + 28
	hI = 0
	goto n
ed:
	nl = m.G2
	nm = m.G2
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	*(*int32)(unsafe.Add(a, uint32(nl))) = nn - 4
	no = m.G2
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	nq = *(*int32)(unsafe.Add(a, uint32(np)))
	hC = nq
	goto ee
ef:
	dC = hB
	hE = e2
	goto eg
eh:
	hF = nr
	goto ei
ej:
	nu = m.G1
	hG = 0
	if base.B2i32(nu == hG)|base.B2i32(hC == hG) != 0 {
		goto eq
	}
	e4 = dC
er:
	nx = m.G1
	if nx == 0 {
		e6 = e4
		goto en
	}
	dD = e4
	goto ek
eq:
	m.StepsLeft = c - 1
	nv = Fn1851(m, aG, dy, dz, dA, dB)
	a = m.M
	c = m.StepsLeft
	nw = m.G1
	if nw == 1 {
		goto ep
	}
	e4 = nv
	goto er
el:
	*(*int32)(unsafe.Add(a, uint32(aG)+108)) = dD + 1
	nz = *(*int32)(unsafe.Add(a, uint32(aG)+104))
	a5 = nz + dD*20
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(a5)+16)) = e5
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = dB
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = dA
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = dz
	*(*uint16)(unsafe.Add(a, uint32(a5)+2)) = uint16(e5)
	*(*uint8)(unsafe.Add(a, uint32(a5))) = uint8(dy)
	*(*uint8)(unsafe.Add(a, uint32(a5)+1)) = uint8(e5)
	goto em
eo:
	nB = *(*int32)(unsafe.Add(a, uint32(aG)))
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(nB)+83)))
	if nC == 0 {
		goto es
	}
et:
	hI = e6
	goto n
es:
	nD = *(*int32)(unsafe.Add(a, uint32(aG)+104))
	hH = nD + e6*20
	*(*int32)(unsafe.Add(a, uint32(hH)+16)) = e3
	nE = 253
	*(*uint8)(unsafe.Add(a, uint32(hH)+1)) = uint8(nE)
	goto et
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dE + 1
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bH = hJ + dE*20
	*(*int32)(unsafe.Add(a, uint32(bH)+16)) = bG
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = bF
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = bE
	*(*int32)(unsafe.Add(a, uint32(bH))) = 64908
	hK = bH
	hL = hJ
	goto aT
aU:
	hM = *(*int32)(unsafe.Add(a, uint32(b)+108))
	nS = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dF = hM
	cu = base.B2i32(hM < nS)
	goto aV
aW:
	hN = nT
	goto aX
aY:
	nU = m.G1
	if base.B2i32(nU == 0)|base.B2i32(l == 8) != 0 {
		goto eu
	}
	fa = dF
ev:
	nX = m.G1
	if nX == 0 {
		hS = fa
		hT = cu
		goto a2
	}
	dG = fa
	goto aZ
eu:
	m.StepsLeft = c - 1
	nV = Fn1851(m, b, 128, an, ak, 0)
	a = m.M
	c = m.StepsLeft
	nW = m.G1
	if nW == 1 {
		n = d
		o = k
		p = dF
		q = cu
		r = ag
		s = ak
		t = aR
		u = aS
		v = an
		w = aT
		x = aw
		y = j
		z = e
		A = f
		B = g
		C = h
		D = i
		E = 8
		goto a
	}
	fa = nV
	goto ev
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dG + 1
	hO = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bI = hO + dG*20
	hP = 0
	*(*int32)(unsafe.Add(a, uint32(bI)+16)) = hP
	*(*int32)(unsafe.Add(a, uint32(bI)+12)) = hP
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(bI))) = 128
	hQ = bI
	hR = hO
	goto a1
a3:
	hU = *(*int32)(unsafe.Add(a, uint32(b)+108))
	n0 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dH = hU
	cv = base.B2i32(hU < n0)
	goto a4
a5:
	hV = n1
	goto a6
a7:
	n2 = m.G1
	if base.B2i32(n2 == 0)|base.B2i32(l == 9) != 0 {
		goto ew
	}
	fb = dH
ex:
	n5 = m.G1
	if n5 == 0 {
		hZ = fb
		cw = cv
		goto bb
	}
	dI = fb
	goto a8
ew:
	m.StepsLeft = c - 1
	n3 = Fn1851(m, b, 129, an, ag, ak)
	a = m.M
	c = m.StepsLeft
	n4 = m.G1
	if n4 == 1 {
		n = d
		o = k
		p = dH
		q = cv
		r = ag
		s = ak
		t = aR
		u = aS
		v = an
		w = aT
		x = aw
		y = j
		z = e
		A = f
		B = g
		C = h
		D = i
		E = 9
		goto a
	}
	fb = n3
	goto ex
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dI + 1
	hW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bJ = hW + dI*20
	*(*int32)(unsafe.Add(a, uint32(bJ)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(bJ)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(bJ)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 129
	hX = bJ
	hY = hW
	goto ba
bc:
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if 0 < h0 {
		goto ey
	}
ez:
	if ak == 0 {
		goto o
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if 7 < uint32(fc) {
		goto o
	}
	oa = fc + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(oa)
	*(*int32)(unsafe.Add(a, uint32(fc<<2+d)+132)) = ak
o:
	ob = base.B2i32(ag == 0)
	if ag == 0 {
		ab = d
		Z = ob
		J = cw
		H = ag
		K = ak
		L = aR
		N = aS
		O = an
		P = aT
		Q = aw
		R = j
		S = e
		T = f
		U = g
		V = h
		W = i
		goto b
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if 7 < uint32(dJ) {
		ab = d
		Z = dJ
		J = cw
		H = ag
		K = ak
		L = aR
		N = aS
		O = an
		P = aT
		Q = aw
		R = j
		S = e
		T = f
		U = g
		V = h
		W = i
		goto b
	}
	oc = dJ + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(oc)
	h1 = dJ << 2
	h2 = h1 + d
	*(*int32)(unsafe.Add(a, uint32(h2)+132)) = ag
	ab = h2
	Z = h1
	J = cw
	H = ag
	K = ak
	L = aR
	N = aS
	O = an
	P = aT
	Q = aw
	R = j
	S = e
	T = f
	U = g
	V = h
	W = i
	goto b
ey:
	n8 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	n9 = 8
	*(*uint16)(unsafe.Add(a, uint32(n8+h0*20-18))) = uint16(n9)
	goto ez
be:
	oe = *(*int32)(unsafe.Add(a, uint32(fd)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	of = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cE = oe
	bK = h4
	bL = base.B2i32(h4 < of)
	goto bf
bg:
	h5 = og
	goto bh
bi:
	oh = m.G1
	if base.B2i32(oh == 0)|base.B2i32(l == 10) != 0 {
		goto eA
	}
	fe = cE
eB:
	ok = m.G1
	if ok == 0 {
		ab = fe
		Z = bK
		J = bL
		H = cx
		K = cy
		L = cz
		N = cA
		O = cB
		P = cC
		Q = cD
		R = j
		S = e
		T = f
		U = g
		V = h
		W = i
		goto b
	}
	dK = fe
	goto bj
eA:
	h6 = 1
	m.StepsLeft = c - 1
	oi = Fn1851(m, b, 72, h6, cE, 0)
	a = m.M
	c = m.StepsLeft
	oj = m.G1
	if oj == h6 {
		n = cE
		o = k
		p = bK
		q = bL
		r = cx
		s = cy
		t = cz
		u = cA
		v = cB
		w = cC
		x = cD
		y = j
		z = e
		A = f
		B = g
		C = h
		D = i
		E = 10
		goto a
	}
	fe = oi
	goto eB
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bK + 1
	om = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cF = om + bK*20
	h7 = 0
	*(*int32)(unsafe.Add(a, uint32(cF)+16)) = h7
	*(*int32)(unsafe.Add(a, uint32(cF)+12)) = h7
	*(*int32)(unsafe.Add(a, uint32(cF)+8)) = dK
	*(*int64)(unsafe.Add(a, uint32(cF))) = 4294967368
	ab = dK
	Z = cF
	J = bL
	H = cx
	K = cy
	L = cz
	N = cA
	O = cB
	P = cC
	Q = cD
	R = j
	S = e
	T = f
	U = g
	V = h
	W = i
	goto b
bm:
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+19)))
	if ic == 0 {
		goto eC
	}
	ie = ic - 1
	*(*uint8)(unsafe.Add(a, uint32(ai)+19)) = uint8(ie)
	op = *(*int32)(unsafe.Add(a, uint32(ie&255<<2+ai)+132))
	ig = op
eD:
	oq = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	or = *(*int32)(unsafe.Add(a, uint32(a7)+20))
	os = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	al = ig
	cG = os
	dL = oq
	dM = or
	goto bn
eC:
	oo = *(*int32)(unsafe.Add(a, uint32(ai)+48))
	id = oo + 1
	*(*int32)(unsafe.Add(a, uint32(ai)+48)) = id
	ig = id
	goto eD
bo:
	m.StepsLeft = c - 1
	ou = Fn2282(m, b, 98, dL, cG, al, dM, cG)
	a = m.M
	c = m.StepsLeft
	ov = m.G1
	if ov == 1 {
		n = ai
		o = k
		p = ax
		q = a7
		r = al
		s = cG
		t = dL
		u = ff
		v = fg
		w = dM
		x = aH
		y = j
		z = e
		A = f
		B = g
		C = h
		D = i
		E = 11
		goto a
	}
	ih = ou
	goto bp
bq:
	ox = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	oy = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	ii = *(*int32)(unsafe.Add(a, uint32(b)+108))
	oz = *(*int32)(unsafe.Add(a, uint32(b)+112))
	oA = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	dN = ii
	aC = oA
	aD = oy
	aE = ox
	cH = base.B2i32(ii < oz)
	goto br
bs:
	ij = oB
	goto bt
bu:
	oC = m.G1
	if base.B2i32(oC == 0)|base.B2i32(l == 12) != 0 {
		goto eE
	}
	fm = dN
eF:
	pk = m.G1
	if pk == 0 {
		iv = fm
		bb = cH
		goto by
	}
	dU = fm
	goto bv
eE:
	fh = 0
	oD = m.G1
	if oD == 2 {
		goto eG
	}
	aI = b
	dO = 140
	dP = aC
	dQ = al
	dR = aD
	fi = aE
	ik = fh
eH:
	oP = m.G1
	if oP == 2 {
		goto eI
	}
	il = fh
eJ:
	oW = m.G1
	oX = m.G1
	if oX != 0 {
		goto eK
	}
	im = *(*int32)(unsafe.Add(a, uint32(aI)+108))
	oY = *(*int32)(unsafe.Add(a, uint32(aI)+112))
	dS = im
	in = base.B2i32(im < oY)
eL:
	if in != 0 {
		goto eM
	}
	io = 1
eN:
	if io != 0 {
		goto eO
	}
	dT = dS
eP:
	o3 = m.G1
	if o3 == 0 {
		goto eQ
	}
eR:
	fl = dT
eS:
	o5 = m.G1
	if o5 == 0 {
		goto eT
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	pj = m.G1
	if pj == 1 {
		n = ai
		o = k
		p = ax
		q = a7
		r = al
		s = dN
		t = aC
		u = aD
		v = aE
		w = cH
		x = aH
		y = j
		z = e
		A = f
		B = g
		C = h
		D = i
		E = 12
		goto a
	}
	fm = ir
	goto eF
eG:
	oE = m.G2
	oF = m.G2
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	*(*int32)(unsafe.Add(a, uint32(oE))) = oG - 28
	oH = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(oH)))
	oI = *(*int32)(unsafe.Add(a, uint32(a8)))
	oJ = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	oK = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	oL = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	oM = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	oN = *(*int32)(unsafe.Add(a, uint32(a8)+20))
	oO = *(*int32)(unsafe.Add(a, uint32(a8)+24))
	aI = oI
	dO = oJ
	dP = oK
	dQ = oL
	dR = oM
	fi = oN
	ik = oO
	goto eH
eU:
	pa = m.G2
	pb = *(*int32)(unsafe.Add(a, uint32(pa)))
	*(*int32)(unsafe.Add(a, uint32(pb))) = 0
	pc = m.G2
	pd = m.G2
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	*(*int32)(unsafe.Add(a, uint32(pc))) = pe + 4
	pf = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(pf)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = aI
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = dO
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = dP
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = dQ
	*(*int32)(unsafe.Add(a, uint32(ba)+16)) = dR
	*(*int32)(unsafe.Add(a, uint32(ba)+20)) = fi
	*(*int32)(unsafe.Add(a, uint32(ba)+24)) = dS
	pg = m.G2
	ph = m.G2
	pi = *(*int32)(unsafe.Add(a, uint32(ph)))
	*(*int32)(unsafe.Add(a, uint32(pg))) = pi + 28
	ir = 0
	goto p
eI:
	oQ = m.G2
	oR = m.G2
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	*(*int32)(unsafe.Add(a, uint32(oQ))) = oS - 4
	oT = m.G2
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	il = oV
	goto eJ
eK:
	dS = ik
	in = fh
	goto eL
eM:
	io = oW
	goto eN
eO:
	oZ = m.G1
	ip = 0
	if base.B2i32(oZ == ip)|base.B2i32(il == ip) != 0 {
		goto eV
	}
	fj = dS
eW:
	o2 = m.G1
	if o2 == 0 {
		fl = fj
		goto eS
	}
	dT = fj
	goto eP
eV:
	m.StepsLeft = c - 1
	o0 = Fn1851(m, aI, dO, dP, dQ, dR)
	a = m.M
	c = m.StepsLeft
	o1 = m.G1
	if o1 == 1 {
		goto eU
	}
	fj = o0
	goto eW
eQ:
	*(*int32)(unsafe.Add(a, uint32(aI)+108)) = dT + 1
	o4 = *(*int32)(unsafe.Add(a, uint32(aI)+104))
	a9 = o4 + dT*20
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(a9)+16)) = fk
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = dR
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = dQ
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = dP
	*(*uint16)(unsafe.Add(a, uint32(a9)+2)) = uint16(fk)
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(dO)
	*(*uint8)(unsafe.Add(a, uint32(a9)+1)) = uint8(fk)
	goto eR
eT:
	o6 = *(*int32)(unsafe.Add(a, uint32(aI)))
	o7 = int32(*(*uint8)(unsafe.Add(a, uint32(o6)+83)))
	if o7 == 0 {
		goto eX
	}
eY:
	ir = fl
	goto p
eX:
	o8 = *(*int32)(unsafe.Add(a, uint32(aI)+104))
	iq = o8 + fl*20
	*(*int32)(unsafe.Add(a, uint32(iq)+16)) = fi
	o9 = 253
	*(*uint8)(unsafe.Add(a, uint32(iq)+1)) = uint8(o9)
	goto eY
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dU + 1
	is = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bM = is + dU*20
	*(*int32)(unsafe.Add(a, uint32(bM)+16)) = aE
	*(*int32)(unsafe.Add(a, uint32(bM)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(bM))) = 64908
	it = bM
	iu = is
	goto bx
bz:
	iw = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	dV = base.B2i32(iw <= 0)
	aU = iw
	goto bA
bB:
	if dV != 0 {
		iN = ax
		cL = dV
		goto bH
	}
	po = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	pp = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	dW = pp
	cI = po
	goto bC
bD:
	fn = 0
	pr = m.G1
	if pr == 2 {
		goto eZ
	}
	bd = b
	dX = 187
	dY = aU
	dZ = fn
	d0 = cI
	d1 = dW
	fo = fn
e0:
	pD = m.G1
	if pD == 2 {
		goto e1
	}
	ix = fn
e2:
	pK = m.G1
	pL = m.G1
	if pL != 0 {
		goto e3
	}
	iy = *(*int32)(unsafe.Add(a, uint32(bd)+108))
	pM = *(*int32)(unsafe.Add(a, uint32(bd)+112))
	cJ = iy
	iz = base.B2i32(iy < pM)
e4:
	if iz != 0 {
		goto e5
	}
	iA = 1
e6:
	if iA != 0 {
		goto e7
	}
	fq = bd
e8:
	pR = m.G1
	if pR == 0 {
		goto e9
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	p4 = m.G1
	if p4 == 1 {
		n = ai
		o = k
		p = dW
		q = cI
		r = al
		s = aU
		t = aC
		u = aD
		v = aE
		w = bb
		x = aH
		y = j
		z = e
		A = f
		B = g
		C = h
		D = i
		E = 13
		goto a
	}
	fs = fr
	goto bE
eZ:
	ps = m.G2
	pt = m.G2
	pu = *(*int32)(unsafe.Add(a, uint32(pt)))
	*(*int32)(unsafe.Add(a, uint32(ps))) = pu - 28
	pv = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(pv)))
	pw = *(*int32)(unsafe.Add(a, uint32(bc)))
	px = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	py = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	pz = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	pA = *(*int32)(unsafe.Add(a, uint32(bc)+16))
	pB = *(*int32)(unsafe.Add(a, uint32(bc)+20))
	pC = *(*int32)(unsafe.Add(a, uint32(bc)+24))
	bd = pw
	dX = px
	dY = py
	dZ = pz
	d0 = pA
	d1 = pB
	fo = pC
	goto e0
fa:
	pV = m.G2
	pW = *(*int32)(unsafe.Add(a, uint32(pV)))
	*(*int32)(unsafe.Add(a, uint32(pW))) = 0
	pX = m.G2
	pY = m.G2
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)))
	*(*int32)(unsafe.Add(a, uint32(pX))) = pZ + 4
	p0 = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(p0)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bd
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = dX
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = dY
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = dZ
	*(*int32)(unsafe.Add(a, uint32(bf)+16)) = d0
	*(*int32)(unsafe.Add(a, uint32(bf)+20)) = d1
	*(*int32)(unsafe.Add(a, uint32(bf)+24)) = cJ
	p1 = m.G2
	p2 = m.G2
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)))
	*(*int32)(unsafe.Add(a, uint32(p1))) = p3 + 28
	fr = 0
	goto c
e1:
	pE = m.G2
	pF = m.G2
	pG = *(*int32)(unsafe.Add(a, uint32(pF)))
	*(*int32)(unsafe.Add(a, uint32(pE))) = pG - 4
	pH = m.G2
	pI = *(*int32)(unsafe.Add(a, uint32(pH)))
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)))
	ix = pJ
	goto e2
e3:
	cJ = fo
	iz = fo
	goto e4
e5:
	iA = pK
	goto e6
e7:
	pN = m.G1
	iB = 0
	if base.B2i32(pN == iB)|base.B2i32(ix == iB) != 0 {
		goto fb
	}
	fp = bd
fc:
	pQ = m.G1
	if pQ == 0 {
		goto fd
	}
	fq = fp
	goto e8
fb:
	m.StepsLeft = c - 1
	pO = Fn1839(m, bd, dX, dY, dZ, d0, d1)
	a = m.M
	c = m.StepsLeft
	pP = m.G1
	if pP == 1 {
		goto fa
	}
	fp = pO
	goto fc
fd:
	fr = fp
	goto c
e9:
	*(*int32)(unsafe.Add(a, uint32(fq)+108)) = cJ + 1
	pS = *(*int32)(unsafe.Add(a, uint32(fq)+104))
	be = pS + cJ*20
	*(*int32)(unsafe.Add(a, uint32(be)+16)) = d1
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = d0
	*(*int32)(unsafe.Add(a, uint32(be)+8)) = dZ
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = dY
	pT = 0
	*(*uint16)(unsafe.Add(a, uint32(be)+2)) = uint16(pT)
	*(*uint8)(unsafe.Add(a, uint32(be))) = uint8(dX)
	pU = 253
	*(*uint8)(unsafe.Add(a, uint32(be)+1)) = uint8(pU)
	fr = cJ
	goto c
bF:
	bN = 0
	p6 = m.G1
	if p6 == 2 {
		goto fe
	}
	bh = ai
	ft = bN
	d2 = 16920085
	cK = bN
	iC = bN
	iD = bN
	fu = bN
ff:
	qi = m.G1
	if qi == 2 {
		goto fg
	}
	fv = bN
fh:
	qp = m.G1
	if qp == 0 {
		goto fi
	}
	fw = iC
	d3 = iD
fj:
	qs = m.G1
	if qs == 0 {
		goto fk
	}
	d4 = fw
fl:
	qu = m.G1
	iF = 0
	if base.B2i32(qu == iF)|base.B2i32(fv == iF) != 0 {
		goto fm
	}
	fx = cK
fn:
	qx = m.G1
	if qx == 0 {
		goto fo
	}
	d5 = d2
	fy = d4
	fz = fu
fp:
	qA = m.G1
	if base.B2i32(qA == 0)|base.B2i32(fv == 1) != 0 {
		goto fq
	}
fr:
	qD = m.G1
	if qD == 0 {
		goto fs
	}
d:
	qE = m.G1
	if qE == 0 {
		goto ft
	}
q:
	qO = m.G1
	if qO == 1 {
		n = ai
		o = k
		p = fs
		q = cI
		r = al
		s = aU
		t = aC
		u = aD
		v = aE
		w = bb
		x = aH
		y = j
		z = e
		A = f
		B = g
		C = h
		D = i
		E = 14
		goto a
	}
	goto bG
fe:
	p7 = m.G2
	p8 = m.G2
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)))
	*(*int32)(unsafe.Add(a, uint32(p7))) = p9 - 28
	qa = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(qa)))
	qb = *(*int32)(unsafe.Add(a, uint32(bg)))
	qc = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	qd = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	qe = *(*int32)(unsafe.Add(a, uint32(bg)+16))
	qf = *(*int32)(unsafe.Add(a, uint32(bg)+20))
	qg = *(*int32)(unsafe.Add(a, uint32(bg)+24))
	qh = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	bh = qb
	ft = qh
	d2 = qc
	cK = qd
	iC = qe
	iD = qf
	fu = qg
	goto ff
r:
	qF = m.G2
	qG = *(*int32)(unsafe.Add(a, uint32(qF)))
	*(*int32)(unsafe.Add(a, uint32(qG))) = iM
	qH = m.G2
	qI = m.G2
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)))
	*(*int32)(unsafe.Add(a, uint32(qH))) = qJ + 4
	qK = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(qK)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bh
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = ft
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = iI
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = iJ
	*(*int32)(unsafe.Add(a, uint32(bi)+16)) = iK
	*(*int32)(unsafe.Add(a, uint32(bi)+20)) = d3
	*(*int32)(unsafe.Add(a, uint32(bi)+24)) = iL
	qL = m.G2
	qM = m.G2
	qN = *(*int32)(unsafe.Add(a, uint32(qM)))
	*(*int32)(unsafe.Add(a, uint32(qL))) = qN + 28
	goto q
fg:
	qj = m.G2
	qk = m.G2
	ql = *(*int32)(unsafe.Add(a, uint32(qk)))
	*(*int32)(unsafe.Add(a, uint32(qj))) = ql - 4
	qm = m.G2
	qn = *(*int32)(unsafe.Add(a, uint32(qm)))
	qo = *(*int32)(unsafe.Add(a, uint32(qn)))
	fv = qo
	goto fh
fi:
	qq = m.G0
	iE = qq - 16
	m.G0 = iE
	qr = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+241)))
	fw = base.B2i32(qr != 2)
	d3 = iE
	goto fj
fk:
	if fw != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d3)+12)) = cK
	qt = *(*int32)(unsafe.Add(a, uint32(bh)))
	d4 = qt
	goto fl
fm:
	m.StepsLeft = c - 1
	qv = Fn1733(m, d4, d2, cK)
	a = m.M
	c = m.StepsLeft
	qw = m.G1
	if qw == 1 {
		iI = d2
		iJ = cK
		iK = d4
		iL = fu
		iM = 0
		goto r
	}
	fx = qv
	goto fn
fo:
	qy = *(*int32)(unsafe.Add(a, uint32(bh)+252))
	iG = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	qz = *(*int32)(unsafe.Add(a, uint32(iG)+108))
	d5 = qz
	fy = iG
	fz = qy
	goto fp
fq:
	m.StepsLeft = c - 1
	qB = Fn2282(m, fy, 192, d5, fz, 0, fx, -7)
	a = m.M
	c = m.StepsLeft
	iH = 1
	qC = m.G1
	if qC == iH {
		iI = d5
		iJ = fx
		iK = fy
		iL = fz
		iM = iH
		goto r
	}
	goto fr
fs:
	if ft == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(bh)+252)) = d5
	goto d
ft:
	m.G0 = d3 + 16
	goto q
bI:
	qQ = base.B2i32(al == 0)
	if al == 0 {
		ab = ai
		Z = qQ
		J = cL
		H = al
		K = aU
		L = aC
		N = aD
		O = aE
		P = bb
		Q = aH
		R = j
		S = e
		T = f
		U = g
		V = h
		W = i
		goto b
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+19)))
	if 7 < uint32(d6) {
		ab = ai
		Z = d6
		J = cL
		H = al
		K = aU
		L = aC
		N = aD
		O = aE
		P = bb
		Q = aH
		R = j
		S = e
		T = f
		U = g
		V = h
		W = i
		goto b
	}
	qR = d6 + 1
	*(*uint8)(unsafe.Add(a, uint32(ai)+19)) = uint8(qR)
	iO = d6 << 2
	iP = iO + ai
	*(*int32)(unsafe.Add(a, uint32(iP)+132)) = al
	ab = iP
	Z = iO
	J = cL
	H = al
	K = aU
	L = aC
	N = aD
	O = aE
	P = bb
	Q = aH
	R = j
	S = e
	T = f
	U = g
	V = h
	W = i
	goto b
bK:
	qT = *(*int32)(unsafe.Add(a, uint32(d7)+16))
	qU = *(*int32)(unsafe.Add(a, uint32(fB)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(fA)+8))
	qV = *(*int32)(unsafe.Add(a, uint32(fC)+112))
	iT = *(*int32)(unsafe.Add(a, uint32(fC)+108))
	qW = *(*int32)(unsafe.Add(a, uint32(d7)+12))
	cQ = fC
	bj = qW
	bk = iT
	bl = qT
	bm = qU
	bO = base.B2i32(iT < qV)
	goto bL
bM:
	iU = qX
	goto bN
bO:
	qY = m.G1
	if base.B2i32(qY == 0)|base.B2i32(l == 15) != 0 {
		goto fu
	}
	fD = cQ
fv:
	q1 = m.G1
	if q1 == 0 {
		ab = fD
		Z = bj
		J = bk
		H = bl
		K = bm
		L = bO
		N = cM
		O = cN
		P = cO
		Q = cP
		R = j
		S = e
		T = f
		U = g
		V = h
		W = i
		goto b
	}
	d8 = fD
	goto bP
fu:
	m.StepsLeft = c - 1
	qZ = Fn1851(m, cQ, 80, bj, bm, bl)
	a = m.M
	c = m.StepsLeft
	q0 = m.G1
	if q0 == 1 {
		n = cQ
		o = k
		p = bj
		q = bk
		r = bl
		s = bm
		t = bO
		u = cM
		v = cN
		w = cO
		x = cP
		y = j
		z = e
		A = f
		B = g
		C = h
		D = i
		E = 15
		goto a
	}
	fD = qZ
	goto fv
bQ:
	*(*int32)(unsafe.Add(a, uint32(d8)+108)) = bk + 1
	q3 = *(*int32)(unsafe.Add(a, uint32(d8)+104))
	bP = q3 + bk*20
	*(*int32)(unsafe.Add(a, uint32(bP)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(bP)+12)) = bl
	*(*int32)(unsafe.Add(a, uint32(bP)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(bP)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(bP))) = 80
	ab = bP
	Z = bj
	J = bk
	H = bl
	K = bm
	L = bO
	N = cM
	O = cN
	P = cO
	Q = cP
	R = j
	S = e
	T = f
	U = g
	V = h
	W = i
	goto b
bS:
	bT = *(*int32)(unsafe.Add(a, uint32(cR)+16))
	iZ = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	if iZ == 0 {
		goto fw
	}
	i7 = bT
	i8 = iZ
fx:
	fE = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	q7 = *(*int32)(unsafe.Add(a, uint32(fE)+112))
	i9 = *(*int32)(unsafe.Add(a, uint32(fE)+108))
	q8 = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	cT = fE
	cU = q8
	aV = i7
	aW = i8
	cV = base.B2i32(i9 < q7)
	aX = i9
	goto bT
fw:
	if bT == 1 {
		goto fy
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(ao)+32))
	if bT <= i3 {
		goto fz
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(ao)+48))
	*(*int32)(unsafe.Add(a, uint32(ao)+48)) = i5 + bT
	cS = i5 + 1
e:
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = cS
	i6 = *(*int32)(unsafe.Add(a, uint32(cR)+16))
	*(*int32)(unsafe.Add(a, uint32(bn)+16)) = i6
	i7 = i6
	i8 = cS
	goto fx
fy:
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+19)))
	if i0 != 0 {
		i2 = i0 - 1
		*(*uint8)(unsafe.Add(a, uint32(ao)+19)) = uint8(i2)
		q6 = *(*int32)(unsafe.Add(a, uint32(ao+i2&255<<2)+132))
		cS = q6
		goto e
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(ao)+48))
	i1 = q5 + 1
	*(*int32)(unsafe.Add(a, uint32(ao)+48)) = i1
	cS = i1
	goto e
fz:
	*(*int32)(unsafe.Add(a, uint32(ao)+32)) = i3 - bT
	i4 = *(*int32)(unsafe.Add(a, uint32(ao)+36))
	*(*int32)(unsafe.Add(a, uint32(ao)+36)) = i4 + bT
	cS = i4
	goto e
bU:
	ja = q9
	goto bV
bW:
	ra = m.G1
	if base.B2i32(ra == 0)|base.B2i32(l == 16) != 0 {
		goto fA
	}
	fF = cT
fB:
	rd = m.G1
	if rd == 0 {
		je = fF
		cW = cV
		goto b0
	}
	d9 = fF
	goto bX
fA:
	m.StepsLeft = c - 1
	rb = Fn1851(m, cT, 80, cU, aW, aV)
	a = m.M
	c = m.StepsLeft
	rc = m.G1
	if rc == 1 {
		n = cT
		o = k
		p = cU
		q = bn
		r = aV
		s = aW
		t = cV
		u = bQ
		v = aX
		w = bR
		x = bS
		y = j
		z = e
		A = f
		B = g
		C = h
		D = i
		E = 16
		goto a
	}
	fF = rb
	goto fB
bY:
	*(*int32)(unsafe.Add(a, uint32(d9)+108)) = aX + 1
	jb = aX * 20
	rf = *(*int32)(unsafe.Add(a, uint32(d9)+104))
	bU = jb + rf
	*(*int32)(unsafe.Add(a, uint32(bU)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(bU)+12)) = aV
	*(*int32)(unsafe.Add(a, uint32(bU)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = cU
	*(*int32)(unsafe.Add(a, uint32(bU))) = 80
	jc = bU
	jd = jb
	goto bZ
b1:
	rh = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	jf = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ri = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cX = rh
	bV = jf
	bW = base.B2i32(jf < ri)
	goto b2
b3:
	jg = rj
	goto b4
b5:
	rk = m.G1
	if base.B2i32(rk == 0)|base.B2i32(l == 17) != 0 {
		goto fC
	}
	fG = cX
fD:
	rn = m.G1
	if rn == 0 {
		ab = fG
		Z = bV
		J = bW
		H = aV
		K = aW
		L = cW
		N = bQ
		O = aX
		P = bR
		Q = bS
		R = j
		S = e
		T = f
		U = g
		V = h
		W = i
		goto b
	}
	ea = fG
	goto b6
fC:
	jh = 0
	m.StepsLeft = c - 1
	rl = Fn1851(m, b, 12, cX, jh, jh)
	a = m.M
	c = m.StepsLeft
	rm = m.G1
	if rm == 1 {
		n = cX
		o = k
		p = bV
		q = bW
		r = aV
		s = aW
		t = cW
		u = bQ
		v = aX
		w = bR
		x = bS
		y = j
		z = e
		A = f
		B = g
		C = h
		D = i
		E = 17
		goto a
	}
	fG = rl
	goto fD
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bV + 1
	rp = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cY = rp + bV*20
	*(*int32)(unsafe.Add(a, uint32(cY)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(cY)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(cY)+4)) = ea
	*(*int32)(unsafe.Add(a, uint32(cY))) = 12
	ab = ea
	Z = cY
	J = bW
	H = aV
	K = aW
	L = cW
	N = bQ
	O = aX
	P = bR
	Q = bS
	R = j
	S = e
	T = f
	U = g
	V = h
	W = i
	goto b
b9:
	eb = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(aY)+24))
	bZ = *(*int32)(unsafe.Add(a, uint32(cZ)))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+19)))
	jn = 0
	jo = base.B2i32(ec == jn)
	if jo == jn {
		goto fE
	}
	rt = *(*int32)(unsafe.Add(a, uint32(ae)+48))
	fL = 1
	fM = rt + fL
	*(*int32)(unsafe.Add(a, uint32(ae)+48)) = fM
	ee = bZ + 2
	ru = base.B2i32(ee == fL)
	if ee == fL {
		c6 = ae
		fP = bX
		fQ = aY
		fR = ru
		fS = jo
		fT = fH
		fU = bY
		fV = bZ
		fW = fM
		fX = ee
		fY = eb
		fZ = cZ
		goto i
	}
	jw = fM
	b0 = ee
fF:
	jx = *(*int32)(unsafe.Add(a, uint32(ae)+32))
	jy = base.B2i32(jx < b0)
	if jy == 0 {
		goto fG
	}
	fN = *(*int32)(unsafe.Add(a, uint32(ae)+48))
	jB = b0 + fN
	*(*int32)(unsafe.Add(a, uint32(ae)+48)) = jB
	jC = fN
	jD = jB
	jE = fN + 1
fH:
	Y = ae
	aJ = bX
	c7 = aY
	f1 = jC
	f2 = jD
	G = jE
	f3 = bY
	aZ = bZ
	af = jw
	aa = b0
	ah = eb
	bq = cZ
	ap = 0
	goto j
fE:
	fI = 1
	jp = ec - fI
	*(*uint8)(unsafe.Add(a, uint32(ae)+19)) = uint8(jp)
	fJ = jp & 255
	jq = 2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ<<(uint(jq)%32)+ae)+132))
	ed = bZ + jq
	rr = base.B2i32(ed != fI)
	if ed != fI {
		jw = fK
		b0 = ed
		goto fF
	}
	jr = base.B2i32(fJ == 0)
	if fJ == 0 {
		c6 = ae
		fP = bX
		fQ = aY
		fR = ec
		fS = jr
		fT = rr
		fU = bY
		fV = bZ
		fW = fK
		fX = ed
		fY = eb
		fZ = cZ
		goto i
	}
	js = 2
	jt = ec - js
	*(*uint8)(unsafe.Add(a, uint32(ae)+19)) = uint8(jt)
	ju = jt&255<<(uint(js)%32) + ae
	rs = *(*int32)(unsafe.Add(a, uint32(ju)+132))
	jv = 1
	Y = ae
	aJ = bX
	c7 = aY
	f1 = ju
	f2 = jr
	G = rs
	f3 = bY
	aZ = bZ
	af = fK
	aa = jv
	ah = eb
	bq = cZ
	ap = jv
	goto j
fG:
	*(*int32)(unsafe.Add(a, uint32(ae)+32)) = jx - b0
	jz = *(*int32)(unsafe.Add(a, uint32(ae)+36))
	jA = b0 + jz
	*(*int32)(unsafe.Add(a, uint32(ae)+36)) = jA
	jC = jA
	jD = jy
	jE = jz
	goto fH
cb:
	rw = *(*int32)(unsafe.Add(a, uint32(ef)+16))
	jI = *(*int32)(unsafe.Add(a, uint32(b)+108))
	rx = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ry = *(*int32)(unsafe.Add(a, uint32(ef)+12))
	eg = jI
	bo = ry
	b1 = base.B2i32(jI < rx)
	bp = rw
	goto cc
cd:
	jJ = rz
	goto ce
cf:
	rA = m.G1
	if base.B2i32(rA == 0)|base.B2i32(l == 18) != 0 {
		goto fI
	}
	fO = eg
fJ:
	rD = m.G1
	if rD == 0 {
		ab = fO
		Z = bo
		J = b1
		H = bp
		K = c0
		L = c1
		N = c2
		O = c3
		P = c4
		Q = c5
		R = j
		S = e
		T = f
		U = g
		V = h
		W = i
		goto b
	}
	eh = fO
	goto cg
fI:
	m.StepsLeft = c - 1
	rB = Fn1851(m, b, 85, bo, bp, 0)
	a = m.M
	c = m.StepsLeft
	rC = m.G1
	if rC == 1 {
		n = eg
		o = k
		p = bo
		q = b1
		r = bp
		s = c0
		t = c1
		u = c2
		v = c3
		w = c4
		x = c5
		y = j
		z = e
		A = f
		B = g
		C = h
		D = i
		E = 18
		goto a
	}
	fO = rB
	goto fJ
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eh + 1
	rF = *(*int32)(unsafe.Add(a, uint32(b)+104))
	b2 = rF + eh*20
	jK = 0
	*(*int32)(unsafe.Add(a, uint32(b2)+16)) = jK
	*(*int32)(unsafe.Add(a, uint32(b2)+12)) = jK
	*(*int32)(unsafe.Add(a, uint32(b2)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(b2))) = 85
	ab = b2
	Z = bo
	J = b1
	H = bp
	K = c0
	L = c1
	N = c2
	O = c3
	P = c4
	Q = c5
	R = j
	S = e
	T = f
	U = g
	V = h
	W = i
	goto b
ci:
	f0 = 1
	jL = *(*int32)(unsafe.Add(a, uint32(c6)+48))
	jM = jL + f0
	*(*int32)(unsafe.Add(a, uint32(c6)+48)) = jM
	jN = jL
	jO = jM
	jP = f0
	jQ = f0
	goto cj
ck:
	rI = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	rJ = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	jR = *(*int32)(unsafe.Add(a, uint32(b)+108))
	rK = *(*int32)(unsafe.Add(a, uint32(b)+112))
	jS = G + aZ
	aK = jS + 1
	ei = jR
	b3 = rI
	aq = rJ
	ar = jS
	as = base.B2i32(jR < rK)
	goto cl
cm:
	rM = m.G1
	if base.B2i32(rM == 0)|base.B2i32(l == 19) != 0 {
		goto fK
	}
	f4 = ei
fL:
	rP = m.G1
	if rP == 0 {
		f5 = f4
		goto cq
	}
	ej = f4
	goto cn
fK:
	m.StepsLeft = c - 1
	rN = Fn1851(m, b, 98, aq, b3, aK)
	a = m.M
	c = m.StepsLeft
	rO = m.G1
	if rO == 1 {
		n = Y
		o = k
		p = aJ
		q = c7
		r = aK
		s = ei
		t = G
		u = b3
		v = aZ
		w = af
		x = aa
		y = ah
		z = bq
		A = ap
		B = aq
		C = ar
		D = as
		E = 19
		goto a
	}
	f4 = rN
	goto fL
co:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ej + 1
	rR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	b4 = rR + ej*20
	*(*int32)(unsafe.Add(a, uint32(b4)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b4)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(b4)+8)) = b3
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(b4))) = 98
	jU = b4
	goto cp
cr:
	rT = int32(*(*uint8)(unsafe.Add(a, uint32(c7))))
	ek = base.B2i32(rT != 4)
	goto cs
ct:
	if ek != 0 {
		f8 = ek
		el = f5
		em = b3
		goto k
	}
	jV = *(*int32)(unsafe.Add(a, uint32(b)+108))
	rV = *(*int32)(unsafe.Add(a, uint32(b)+112))
	c8 = ah + 1
	b5 = jV
	c9 = base.B2i32(jV < rV)
	goto cu
cv:
	jW = rW
	goto cw
cx:
	rX = m.G1
	if base.B2i32(rX == 0)|base.B2i32(l == 20) != 0 {
		goto fM
	}
	f6 = c8
fN:
	r0 = m.G1
	if r0 == 0 {
		f8 = f6
		el = b5
		em = c9
		goto k
	}
	f7 = f6
	goto cy
fM:
	m.StepsLeft = c - 1
	rY = Fn1851(m, b, 140, c8, aK, 0)
	a = m.M
	c = m.StepsLeft
	rZ = m.G1
	if rZ == 1 {
		n = Y
		o = k
		p = aJ
		q = c8
		r = aK
		s = b5
		t = G
		u = c9
		v = aZ
		w = af
		x = aa
		y = ah
		z = bq
		A = ap
		B = aq
		C = ar
		D = as
		E = 20
		goto a
	}
	f6 = rY
	goto fN
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b5 + 1
	jX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	b6 = jX + b5*20
	jY = 0
	*(*int32)(unsafe.Add(a, uint32(b6)+16)) = jY
	*(*int32)(unsafe.Add(a, uint32(b6)+12)) = jY
	*(*int32)(unsafe.Add(a, uint32(b6)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = f7
	*(*int32)(unsafe.Add(a, uint32(b6))) = 140
	jZ = b6
	j0 = jX
	goto cA
cB:
	en = f8
	goto cC
cD:
	if en != 0 {
		ki = en
		aL = aK
		aM = el
		aN = em
		aO = aZ
		aP = bq
		goto cR
	}
	j1 = bq + 20
	j2 = G
	goto cE
cG:
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	r5 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	r6 = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	r7 = int32(*(*uint16)(unsafe.Add(a, uint32(da))))
	ep = j6
	b8 = r6 + r7 - 1
	db = base.B2i32(j6 < r5)
	goto cH
cI:
	j7 = r8
	goto cJ
cK:
	r9 = m.G1
	if base.B2i32(r9 == 0)|base.B2i32(l == 21) != 0 {
		goto fO
	}
	f9 = ep
fP:
	sc = m.G1
	if sc == 0 {
		ga = f9
		gb = db
		goto cO
	}
	eq = f9
	goto cL
fO:
	m.StepsLeft = c - 1
	sa = Fn1851(m, b, 82, b8, b7, 0)
	a = m.M
	c = m.StepsLeft
	sb = m.G1
	if sb == 1 {
		n = Y
		o = k
		p = aJ
		q = ep
		r = da
		s = b7
		t = G
		u = b8
		v = eo
		w = af
		x = aa
		y = ah
		z = db
		A = ap
		B = aq
		C = ar
		D = as
		E = 21
		goto a
	}
	f9 = sa
	goto fP
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eq + 1
	j8 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	b9 = j8 + eq*20
	j9 = 0
	*(*int32)(unsafe.Add(a, uint32(b9)+16)) = j9
	*(*int32)(unsafe.Add(a, uint32(b9)+12)) = j9
	*(*int32)(unsafe.Add(a, uint32(b9)+8)) = b7
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = b8
	*(*int32)(unsafe.Add(a, uint32(b9))) = 82
	ka = b9
	kb = j8
	goto cN
cP:
	kc = da + 16
	kd = 1
	ke = b7 + kd
	gc = eo - kd
	if gc != 0 {
		j3 = ga
		da = kc
		b7 = ke
		j4 = b8
		eo = gc
		j5 = gb
		goto cF
	}
	kf = kc
	kg = ke
	kh = gc
	goto cQ
cS:
	kj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	sg = *(*int32)(unsafe.Add(a, uint32(b)+112))
	er = kj
	dc = base.B2i32(kj < sg)
	goto cT
cU:
	kk = sh
	goto cV
cW:
	si = m.G1
	if base.B2i32(si == 0)|base.B2i32(l == 22) != 0 {
		goto fQ
	}
	gd = er
fR:
	sl = m.G1
	if sl == 0 {
		kp = gd
		kq = dc
		goto c0
	}
	es = gd
	goto cX
fQ:
	m.StepsLeft = c - 1
	sj = Fn1851(m, b, 127, ah, ar, 0)
	a = m.M
	c = m.StepsLeft
	sk = m.G1
	if sk == 1 {
		n = Y
		o = k
		p = er
		q = dc
		r = aL
		s = aM
		t = G
		u = aN
		v = aO
		w = af
		x = aa
		y = ah
		z = aP
		A = ap
		B = aq
		C = ar
		D = as
		E = 22
		goto a
	}
	gd = sj
	goto fR
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = es + 1
	kl = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ca = kl + es*20
	km = 0
	*(*int32)(unsafe.Add(a, uint32(ca)+16)) = km
	*(*int32)(unsafe.Add(a, uint32(ca)+12)) = km
	*(*int32)(unsafe.Add(a, uint32(ca)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(ca)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(ca))) = 127
	kn = ca
	ko = kl
	goto cZ
c1:
	kr = *(*int32)(unsafe.Add(a, uint32(b)+108))
	so = *(*int32)(unsafe.Add(a, uint32(b)+112))
	et = kr
	dd = base.B2i32(kr < so)
	goto c2
c3:
	ks = sp
	goto c4
c5:
	sq = m.G1
	if base.B2i32(sq == 0)|base.B2i32(l == 23) != 0 {
		goto fS
	}
	ge = et
fT:
	st = m.G1
	if st == 0 {
		kw = ge
		a0 = dd
		goto c9
	}
	eu = ge
	goto c6
fS:
	m.StepsLeft = c - 1
	sr = Fn1851(m, b, 98, G, aa, af)
	a = m.M
	c = m.StepsLeft
	ss = m.G1
	if ss == 1 {
		n = Y
		o = k
		p = et
		q = dd
		r = aL
		s = aM
		t = G
		u = aN
		v = aO
		w = af
		x = aa
		y = ah
		z = aP
		A = ap
		B = aq
		C = ar
		D = as
		E = 23
		goto a
	}
	ge = sr
	goto fT
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eu + 1
	kt = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cb = kt + eu*20
	*(*int32)(unsafe.Add(a, uint32(cb)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(cb)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(cb)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(cb)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(cb))) = 98
	ku = cb
	kv = kt
	goto c8
da:
	ev = kw
	ky = a0
	goto db
dc:
	kz = sv
	goto dd
de:
	sy = m.G1
	if base.B2i32(sy == 0)|base.B2i32(l == 24) != 0 {
		goto fU
	}
	gk = ev
fV:
	tg = m.G1
	if tg == 0 {
		kJ = gk
		goto di
	}
	eC = gk
	goto df
fU:
	gf = 0
	sz = m.G1
	if sz == 2 {
		goto fW
	}
	aQ = b
	ew = 140
	ex = ah
	ey = af
	ez = G
	gg = aa
	kA = gf
fX:
	sL = m.G1
	if sL == 2 {
		goto fY
	}
	kB = gf
fZ:
	sS = m.G1
	sT = m.G1
	if sT != 0 {
		goto f0
	}
	kC = *(*int32)(unsafe.Add(a, uint32(aQ)+108))
	sU = *(*int32)(unsafe.Add(a, uint32(aQ)+112))
	eA = kC
	kD = base.B2i32(kC < sU)
f1:
	if kD != 0 {
		goto f2
	}
	kE = 1
f3:
	if kE != 0 {
		goto f4
	}
	eB = eA
f5:
	sZ = m.G1
	if sZ == 0 {
		goto f6
	}
f7:
	gj = eB
f8:
	s1 = m.G1
	if s1 == 0 {
		goto f9
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	tf = m.G1
	if tf == 1 {
		n = Y
		o = k
		p = ev
		q = a0
		r = aL
		s = aM
		t = G
		u = aN
		v = aO
		w = af
		x = aa
		y = ah
		z = aP
		A = ap
		B = aq
		C = ar
		D = as
		E = 24
		goto a
	}
	gk = kH
	goto fV
fW:
	sA = m.G2
	sB = m.G2
	sC = *(*int32)(unsafe.Add(a, uint32(sB)))
	*(*int32)(unsafe.Add(a, uint32(sA))) = sC - 28
	sD = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(sD)))
	sE = *(*int32)(unsafe.Add(a, uint32(br)))
	sF = *(*int32)(unsafe.Add(a, uint32(br)+4))
	sG = *(*int32)(unsafe.Add(a, uint32(br)+8))
	sH = *(*int32)(unsafe.Add(a, uint32(br)+12))
	sI = *(*int32)(unsafe.Add(a, uint32(br)+16))
	sJ = *(*int32)(unsafe.Add(a, uint32(br)+20))
	sK = *(*int32)(unsafe.Add(a, uint32(br)+24))
	aQ = sE
	ew = sF
	ex = sG
	ey = sH
	ez = sI
	gg = sJ
	kA = sK
	goto fX
ga:
	s6 = m.G2
	s7 = *(*int32)(unsafe.Add(a, uint32(s6)))
	*(*int32)(unsafe.Add(a, uint32(s7))) = 0
	s8 = m.G2
	s9 = m.G2
	ta = *(*int32)(unsafe.Add(a, uint32(s9)))
	*(*int32)(unsafe.Add(a, uint32(s8))) = ta + 4
	tb = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(tb)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = aQ
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = ew
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = ex
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = ey
	*(*int32)(unsafe.Add(a, uint32(bt)+16)) = ez
	*(*int32)(unsafe.Add(a, uint32(bt)+20)) = gg
	*(*int32)(unsafe.Add(a, uint32(bt)+24)) = eA
	tc = m.G2
	td = m.G2
	te = *(*int32)(unsafe.Add(a, uint32(td)))
	*(*int32)(unsafe.Add(a, uint32(tc))) = te + 28
	kH = 0
	goto s
fY:
	sM = m.G2
	sN = m.G2
	sO = *(*int32)(unsafe.Add(a, uint32(sN)))
	*(*int32)(unsafe.Add(a, uint32(sM))) = sO - 4
	sP = m.G2
	sQ = *(*int32)(unsafe.Add(a, uint32(sP)))
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)))
	kB = sR
	goto fZ
f0:
	eA = kA
	kD = gf
	goto f1
f2:
	kE = sS
	goto f3
f4:
	sV = m.G1
	kF = 0
	if base.B2i32(sV == kF)|base.B2i32(kB == kF) != 0 {
		goto gb
	}
	gh = eA
gc:
	sY = m.G1
	if sY == 0 {
		gj = gh
		goto f8
	}
	eB = gh
	goto f5
gb:
	m.StepsLeft = c - 1
	sW = Fn1851(m, aQ, ew, ex, ey, ez)
	a = m.M
	c = m.StepsLeft
	sX = m.G1
	if sX == 1 {
		goto ga
	}
	gh = sW
	goto gc
f6:
	*(*int32)(unsafe.Add(a, uint32(aQ)+108)) = eB + 1
	s0 = *(*int32)(unsafe.Add(a, uint32(aQ)+104))
	bs = s0 + eB*20
	gi = 0
	*(*int32)(unsafe.Add(a, uint32(bs)+16)) = gi
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = ez
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = ey
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = ex
	*(*uint16)(unsafe.Add(a, uint32(bs)+2)) = uint16(gi)
	*(*uint8)(unsafe.Add(a, uint32(bs))) = uint8(ew)
	*(*uint8)(unsafe.Add(a, uint32(bs)+1)) = uint8(gi)
	goto f7
f9:
	s2 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	s3 = int32(*(*uint8)(unsafe.Add(a, uint32(s2)+83)))
	if s3 == 0 {
		goto gd
	}
ge:
	kH = gj
	goto s
gd:
	s4 = *(*int32)(unsafe.Add(a, uint32(aQ)+104))
	kG = s4 + gj*20
	*(*int32)(unsafe.Add(a, uint32(kG)+16)) = gg
	s5 = 253
	*(*uint8)(unsafe.Add(a, uint32(kG)+1)) = uint8(s5)
	goto ge
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eC + 1
	ti = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cc = ti + eC*20
	*(*int32)(unsafe.Add(a, uint32(cc)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(cc)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(cc)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(cc)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(cc))) = 64908
	kI = cc
	goto dh
dj:
	if af == 0 {
		goto t
	}
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+19)))
	if 7 < uint32(gl) {
		goto t
	}
	tk = gl + 1
	*(*uint8)(unsafe.Add(a, uint32(Y)+19)) = uint8(tk)
	*(*int32)(unsafe.Add(a, uint32(gl<<2+Y)+132)) = af
t:
	if ap != 0 {
		goto gf
	}
	kM = *(*int32)(unsafe.Add(a, uint32(Y)+32))
	kN = base.B2i32(aa <= kM)
	if aa <= kM {
		ab = Y
		Z = kN
		J = a0
		H = aL
		K = aM
		L = G
		N = aN
		O = aO
		P = af
		Q = aa
		R = ah
		S = aP
		T = ap
		U = aq
		V = ar
		W = as
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+36)) = G
	*(*int32)(unsafe.Add(a, uint32(Y)+32)) = aa
	kO = kN
	goto dk
gf:
	tl = base.B2i32(G == 0)
	if G == 0 {
		ab = Y
		Z = tl
		J = a0
		H = aL
		K = aM
		L = G
		N = aN
		O = aO
		P = af
		Q = aa
		R = ah
		S = aP
		T = ap
		U = aq
		V = ar
		W = as
		goto b
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+19)))
	if 7 < uint32(eD) {
		ab = Y
		Z = eD
		J = a0
		H = aL
		K = aM
		L = G
		N = aN
		O = aO
		P = af
		Q = aa
		R = ah
		S = aP
		T = ap
		U = aq
		V = ar
		W = as
		goto b
	}
	tm = eD + 1
	*(*uint8)(unsafe.Add(a, uint32(Y)+19)) = uint8(tm)
	kK = eD << 2
	kL = kK + Y
	*(*int32)(unsafe.Add(a, uint32(kL)+132)) = G
	ab = kL
	Z = kK
	J = a0
	H = aL
	K = aM
	L = G
	N = aN
	O = aO
	P = af
	Q = aa
	R = ah
	S = aP
	T = ap
	U = aq
	V = ar
	W = as
	goto b
dl:
	kP = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cd = kP
	eE = base.B2i32(kP == 0)
	goto dm
dn:
	if eE != 0 {
		gp = cd
		gq = eE
		gr = Z
		goto l
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	tp = *(*int32)(unsafe.Add(a, uint32(b)+112))
	de = base.B2i32(kQ < tp)
	ce = kQ
	goto do
dp:
	kR = tq
	goto dq
dr:
	tr = m.G1
	if base.B2i32(tr == 0)|base.B2i32(l == 25) != 0 {
		goto gg
	}
	gm = cd
gh:
	tu = m.G1
	if tu == 0 {
		gp = gm
		gq = de
		gr = ce
		goto l
	}
	gn = gm
	goto ds
gg:
	m.StepsLeft = c - 1
	ts = Fn1851(m, b, 62, cd, dk, 0)
	a = m.M
	c = m.StepsLeft
	tt = m.G1
	if tt == 1 {
		n = cd
		o = de
		p = ce
		q = J
		r = H
		s = K
		t = L
		u = N
		v = O
		w = P
		x = Q
		y = R
		z = S
		A = T
		B = U
		C = V
		D = W
		E = 25
		goto a
	}
	gm = ts
	goto gh
dt:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ce + 1
	kS = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cf = kS + ce*20
	kT = 0
	*(*int32)(unsafe.Add(a, uint32(cf)+16)) = kT
	*(*int32)(unsafe.Add(a, uint32(cf)+12)) = kT
	*(*int32)(unsafe.Add(a, uint32(cf)+8)) = dk
	*(*int32)(unsafe.Add(a, uint32(cf)+4)) = gn
	*(*int32)(unsafe.Add(a, uint32(cf))) = 62
	kU = kS
	kV = cf
	goto du
dv:
	kW = 0
	gs = *(*int32)(unsafe.Add(a, uint32(b)+12))
	tx = *(*int32)(unsafe.Add(a, uint32(gs)+64))
	ty = *(*int32)(unsafe.Add(a, uint32(gs)+68))
	df = gs
	dg = base.B2i32(kW <= tx+ty)
	dh = kW - eG
	goto dw
dx:
	kX = tz
	goto dy
dz:
	tA = m.G1
	if base.B2i32(tA == 0)|base.B2i32(l == 26) != 0 {
		goto gi
	}
gj:
	tC = m.G1
	if tC == 0 {
		goto gk
	}
	goto dA
gi:
	m.StepsLeft = c - 1
	Fn2430(m, df, b, dh)
	a = m.M
	c = m.StepsLeft
	tB = m.G1
	if tB == 1 {
		n = df
		o = dg
		p = dh
		q = J
		r = H
		s = K
		t = L
		u = N
		v = O
		w = P
		x = Q
		y = R
		z = S
		A = T
		B = U
		C = V
		D = W
		E = 26
		goto a
	}
	goto gj
gk:
	tD = *(*int32)(unsafe.Add(a, uint32(b)+108))
	di = tD
	gt = dg
	goto dD
dB:
	tF = *(*int32)(unsafe.Add(a, uint32(df)+72))
	kY = tF + dh<<2
	kZ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(kY))) = kZ
	k0 = kZ
	k1 = kY
	goto dC
dE:
	k2 = gt
	goto dF
dG:
	k3 = tG
	goto dH
dI:
	tJ = m.G1
	if base.B2i32(tJ == 0)|base.B2i32(l == 27) != 0 {
		goto gl
	}
	k5 = di
gm:
	tM = m.G1
	if tM == 0 {
		goto m
	}
	gu = k5
	goto dJ
gl:
	k4 = 0
	m.StepsLeft = c - 1
	tK = Fn1851(m, b, 68, dj, k4, k4)
	a = m.M
	c = m.StepsLeft
	tL = m.G1
	if tL == 1 {
		n = di
		o = gt
		p = dh
		q = J
		r = H
		s = K
		t = L
		u = N
		v = O
		w = P
		x = Q
		y = R
		z = S
		A = T
		B = U
		C = V
		D = W
		E = 27
		goto a
	}
	k5 = tK
	goto gm
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gu + 1
	tO = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eF = tO + gu*20
	*(*int32)(unsafe.Add(a, uint32(eF)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(eF)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(eF)+4)) = dj
	*(*int32)(unsafe.Add(a, uint32(eF))) = 68
	goto m
dL:
	k6 = H
	goto dM
dO:
	m.StepsLeft = c
	return k7
}
func Fn2582(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, fZ, f0, f1, f2, f3, K, f4, f5, f6, f7, f8, f9, ga, gb, gc int32
	var gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, f, ad, aV, bw, dZ int32
	var d0, d1, O, d2, bx, c8, by, P, Q, R, S, T, b3, U, V, gp int32
	var gq, gr, gs, gt, gu, gv, i, gw, gx, d3, d4, d5, d6, c9, d7, gy int32
	var da, bz, c, H, gz, b4, gA, d8, d9, gB, gC, db, gD, gE, bg, gF int32
	var gG, ea, gH, d, gI, b5, eb, dc, h, gJ, gK, gL, g, gM, ec, bA int32
	var dd, gN, ed, gO, gP, de, b6, b7, gQ, b8, gR, gS, gT, gU, ee, bh int32
	var bB, gV, gW, gX, gY, ef, gZ, eg, df, bC, g0, b9, g1, g2, g3, bD int32
	var g4, eh, g5, ei, ej, ek, bi, e, g6, ca, g7, cb, g8, el, g9, ha int32
	var hb, hc, hd, cc, he, hf, hg, hh, dg, dh, bE, em, hi, hj, hk, hl int32
	var hm, hn, ho, en, hp, hq, di, dj, hr, eo, hs, ht, ep, hu, hv, hw int32
	var hx, hy, hz, hA, cd, hB, hC, hD, eq, hE, G, hF, er, hG, ce, N int32
	var hH, hI, hJ, hK, es, hL, et, hM, bF, hN, eu, hO, hP, hQ, hR, hS int32
	var cf, hT, hU, cg, hV, hW, hX, dk, hY, hZ, h0, h1, h2, ev, ew, ex int32
	var ch, h3, h4, bG, h5, h6, h7, ey, ez, h8, h9, ia, eA, eB, ib, dl int32
	var aW, bH, ic, bI, id, ie, ig, ci, ih, eC, ii, eD, eE, eF, ae, az int32
	var ac, aA, ij, ik, bj, il, bk, im, eG, in, io, af, ip, iq, cj, ir int32
	var ck, is, it, iu, cl, iv, iw, eH, cm, cn, ix, iy, dm, bJ, iz, eI int32
	var dn, iA, iB, do, dp, F, iC, eJ, co, dq, iD, iE, iF, C, E, I int32
	var J, eK, D, eL, aM, aB, aC, aa, iG, iH, eM, eN, bK, aN, iI, iJ int32
	var eO, iK, iL, iM, iN, iO, cp, iP, iQ, iR, iS, dr, ds, bL, eP, iT int32
	var iU, iV, iW, iX, iY, iZ, eQ, i0, i1, dt, du, i2, eR, i3, i4, eS int32
	var i5, i6, i7, i8, i9, ja, jb, cq, jc, jd, je, eT, jf, cr, jg, eU int32
	var jh, ji, eV, eW, jj, jk, bl, jl, jm, bm, cs, jn, jo, jp, aD, jq int32
	var jr, ct, js, jt, ju, bM, jv, eX, cu, cv, jw, eY, jx, eZ, jy, jz int32
	var e0, cw, jA, jB, aX, aY, jC, jD, jE, e1, jF, cx, bN, jG, e2, jH int32
	var dv, jI, jJ, dw, jK, cy, jL, e3, bO, jM, e4, e5, dx, cz, bP, jN int32
	var jO, aO, cA, jP, jQ, jR, aZ, jS, jT, cB, jU, jV, jW, aE, jX, jY int32
	var cC, jZ, j0, j1, aP, j2, j3, j4, aQ, cD, j5, j6, j7, a0, j8, j9 int32
	var ka, e6, kb, cE, bQ, kc, e7, kd, dy, ke, kf, dz, kg, cF, kh, e8 int32
	var bR, ki, e9, fa, dA, dB, aR, aS, kj, kk, bS, cG, kl, km, kn, aT int32
	var ko, fb, cH, aU, kp, fc, kq, fd, kr, ks, fe, cI, kt, cJ, ku, kv int32
	var kw, ff, kx, cK, bT, ky, fg, kz, dC, kA, kB, dD, kC, cL, kD, fh int32
	var bU, kE, fi, dE, dF, bn, bo, bp, kF, kG, cM, kH, kI, kJ, aF, kK int32
	var kL, cN, bq, kM, kN, kO, fj, kP, fk, dG, kQ, fl, kR, aG, aH, aI int32
	var aJ, aK, aL, kS, dH, fm, fn, dI, dJ, ag, ah, ai, aj, ak, al, am int32
	var an, kT, cO, kU, dK, kV, kW, bV, br, bs, kX, fo, kY, kZ, k0, k1 int32
	var k2, fp, k3, fq, dL, dM, bt, k4, fr, k5, bW, bu, k6, fs, k7, dN int32
	var k8, k9, dO, la, ft, lb, fu, bX, lc, fv, fw, fx, fy, ld, le, cP int32
	var lf, lg, fz, lh, fA, cQ, ab, li, fB, bv, Y, lj, lk, ll, lm, ln int32
	var lo, fC, fD, cR, lp, lq, lr, dP, ls, lt, cS, lu, lv, cT, lw, lx int32
	var ly, dQ, lz, lA, lB, lC, lD, fE, fF, fG, dR, lE, lF, cU, lG, lH int32
	var bY, bZ, lI, lJ, fH, b0, cV, b1, lK, lL, cW, cX, lM, lN, lO, fI int32
	var fJ, fK, cY, lP, lQ, fL, cZ, lR, lS, lT, a1, ao, dS, c0, ap, aq int32
	var ar, as, at, au, av, aw, ax, ay, lU, lV, lW, lX, lY, c1, lZ, fM int32
	var c2, W, Z, l4, l5, l6, fN, l7, fO, fP, fQ, c3, l8, l9, ma, dT int32
	var mb, mc, c4, md, me, c5, mf, mg, mh, dU, mi, mj, mk, ml, mm, fR int32
	var fS, fT, dV, mn, mo, c6, mp, mq, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var ba, bb, bc, bd, be, bf, mr, dW, ms, mt, c7, mu, j, k, l, n int32
	var o, p, q, r, s, t, u, v, w, x, y, z, A, B, mv, mw int32
	var mx, my, mz, mA, L, mB, mC, mD int32
	var dX, dY, b2, fU, fV, fW, fX, fY, mE int64
	_, _, _, _, _, _ = hZ, h1, lA, lC, mj, ml
	X = 0
	fZ = m.G1
	if fZ == 2 {
		goto n
	}
	f = l0
	ad = l1
	aV = l2
	bw = l3
	dZ = X
	d0 = X
	d1 = X
	O = X
	d2 = X
	bx = X
	c8 = X
	by = X
	P = X
	Q = X
	R = X
	S = X
	T = X
	b3 = X
	U = X
	V = X
o:
	gp = m.G1
	if gp == 2 {
		goto p
	}
	i = X
q:
	gw = m.G1
	if gw == 0 {
		goto r
	}
	da = dZ
	bz = d0
	c = d1
	H = d2
s:
	gz = m.G1
	if gz == 0 {
		goto t
	}
	b4 = c8
u:
	gA = m.G1
	d8 = 0
	if base.B2i32(gA == d8)|base.B2i32(i == d8) != 0 {
		goto v
	}
w:
	gC = m.G1
	if gC == 0 {
		c7 = b4
		goto f
	}
	db = b4
x:
	gD = m.G1
	if gD == 0 {
		goto y
	}
	bg = da
z:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(i == 1) != 0 {
		goto A
	}
	d = db
B:
	gI = m.G1
	if gI == 0 {
		goto C
	}
	dc = bz
	h = b3
D:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(i == 2) != 0 {
		goto E
	}
	g = by
F:
	gM = m.G1
	if gM == 0 {
		goto G
	}
	de = bg
	b6 = dc
	b7 = bx
H:
	gQ = m.G1
	if gQ == 0 {
		goto I
	}
	b8 = b6
J:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(i == 3) != 0 {
		goto K
	}
L:
	gT = m.G1
	if gT == 0 {
		goto M
	}
	ee = b7
N:
	bh = b8
	bB = ee
O:
	gV = m.G1
	if gV == 0 {
		goto P
	}
	df = aV
	bC = de
Q:
	g0 = m.G1
	if g0 == 0 {
		goto R
	}
	b9 = df
S:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(i == 4) != 0 {
		goto T
	}
	bD = bB
U:
	g4 = m.G1
	if g4 == 0 {
		goto V
	}
	ei = b9
	ej = bC
W:
	ek = ei
	bi = ej
	e = bD
X:
	g6 = m.G1
	if g6 != 0 {
		goto Y
	}
	ca = base.B2i32(bi == 0)
Z:
	g7 = m.G1
	if g7 == 0 {
		goto aa
	}
	cb = ca
ab:
	g8 = m.G1
	if base.B2i32(g8 == 0)|base.B2i32(i == 5) != 0 {
		goto ac
	}
	G = bi
ad:
	hF = m.G1
	if hF == 0 {
		goto ae
	}
	ce = cb
	N = bh
af:
	hH = m.G1
	if hH == 0 {
		goto ag
	}
	bF = ce
ah:
	hN = m.G1
	if bF != 0 {
		goto ai
	}
	eu = 1
aj:
	if eu != 0 {
		goto ak
	}
al:
	hR = m.G1
	if hR == 0 {
		goto am
	}
	cf = bF
an:
	hT = m.G1
	if hT == 0 {
		goto ao
	}
	cg = cf
ap:
	hV = m.G1
	if base.B2i32(hV == 0)|base.B2i32(i == 7) != 0 {
		goto aq
	}
	dk = N
ar:
	hY = m.G1
	if hY == 0 {
		goto as
	}
	ew = cg
at:
	ex = ew
	ch = dk
au:
	h3 = m.G1
	if h3 == 0 {
		goto av
	}
	bG = ex
aw:
	h5 = m.G1
	if base.B2i32(h5 == 0)|base.B2i32(i == 8) != 0 {
		goto ax
	}
ay:
	h7 = m.G1
	if h7 == 0 {
		ae = bG
		az = G
		ac = ch
		aA = R
		goto b
	}
	ey = bG
	ez = ch
az:
	h8 = m.G1
	if h8 == 0 {
		goto aA
	}
	dl = ey
	aW = ez
	bH = R
aB:
	ic = m.G1
	if ic == 0 {
		goto aC
	}
	bI = dl
aD:
	id = m.G1
	if base.B2i32(id == 0)|base.B2i32(i == 9) != 0 {
		goto aE
	}
aF:
	ig = m.G1
	if ig == 0 {
		ae = bI
		az = G
		ac = aW
		aA = bH
		goto b
	}
	ci = bI
aG:
	ih = m.G1
	if ih == 0 {
		goto aH
	}
	eE = ci
	eF = bH
aI:
	ae = eE
	az = G
	ac = aW
	aA = eF
b:
	ij = m.G1
	if ij == 0 {
		goto aJ
	}
	bj = az
aK:
	il = m.G1
	if il == 0 {
		goto aL
	}
	bk = aA
aM:
	im = m.G1
	if base.B2i32(im == 0)|base.B2i32(i == 10) != 0 {
		goto aN
	}
	af = bj
aO:
	ip = m.G1
	if ip == 0 {
		goto aP
	}
	cj = ae
aQ:
	ir = m.G1
	if ir == 0 {
		goto aR
	}
	ck = cj
aS:
	is = m.G1
	if base.B2i32(is == 0)|base.B2i32(i == 11) != 0 {
		goto aT
	}
	cl = ck
aU:
	iv = m.G1
	if iv == 0 {
		goto aV
	}
	cm = cl
	cn = bk
aW:
	ix = m.G1
	if base.B2i32(ix == 0)|base.B2i32(i == 12) != 0 {
		goto aX
	}
aY:
	dm = cm
	bJ = cn
g:
	iz = m.G1
	if iz == 0 {
		goto aZ
	}
	dn = dm
a0:
	iA = m.G1
	if base.B2i32(iA == 0)|base.B2i32(i == 13) != 0 {
		goto a1
	}
a2:
	do = dn
	dp = af
	F = bJ
h:
	iC = m.G1
	if iC == 0 {
		goto a3
	}
	co = do
	dq = dp
a4:
	iD = m.G1
	if iD == 0 {
		goto a5
	}
	C = ac
	E = H
	I = U
	J = V
a6:
	eK = co
	D = dq
	eL = O
	aM = P
	aB = Q
	aC = S
	aa = T
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iG = m.G1
	if iG == 0 {
		goto a8
	}
	bK = eK
	aN = eL
a9:
	iI = m.G1
	if iI == 0 {
		goto ba
	}
bb:
	iJ = m.G1
	if base.B2i32(iJ == 0)|base.B2i32(i == 14) != 0 {
		goto bc
	}
	cr = bK
bd:
	jg = m.G1
	if base.B2i32(jg == 0)|base.B2i32(i == 15) != 0 {
		goto be
	}
	eV = cr
bf:
	eW = eV
bg:
	jj = m.G1
	if jj == 0 {
		goto bh
	}
	bl = eW
bi:
	jl = m.G1
	if jl == 0 {
		goto bj
	}
	bm = bl
	cs = aN
bk:
	jn = m.G1
	if base.B2i32(jn == 0)|base.B2i32(i == 16) != 0 {
		goto bl
	}
	aD = aM
bm:
	jq = m.G1
	if jq == 0 {
		goto bn
	}
	ct = cs
bo:
	js = m.G1
	if base.B2i32(js == 0)|base.B2i32(i == 17) != 0 {
		goto bp
	}
	bM = ct
bq:
	jv = m.G1
	if jv == 0 {
		goto br
	}
	cu = aB
	cv = aC
bs:
	jw = m.G1
	if cv != 0 {
		goto bt
	}
	eY = 1
bu:
	if eY != 0 {
		goto bv
	}
	cw = bm
bw:
	jA = m.G1
	if jA == 0 {
		goto bx
	}
	aX = cu
	aY = cv
by:
	jC = m.G1
	if base.B2i32(jC == 0)|base.B2i32(i == 19) != 0 {
		goto bz
	}
bA:
	jE = m.G1
	if jE == 0 {
		goto bB
	}
	cx = cw
	bN = bM
bC:
	jG = m.G1
	if bN != 0 {
		goto bD
	}
	e2 = 1
bE:
	if e2 != 0 {
		goto bF
	}
	cy = cx
bG:
	jL = m.G1
	if jL == 0 {
		goto bH
	}
	e4 = cy
	e5 = bN
	dx = aD
	cz = aX
	bP = aY
bI:
	jN = m.G1
	if jN == 0 {
		goto bJ
	}
	aO = e4
	cA = e5
bK:
	jP = m.G1
	if base.B2i32(jP == 0)|base.B2i32(i == 21) != 0 {
		goto bL
	}
	aZ = cA
bM:
	jS = m.G1
	if jS == 0 {
		goto bN
	}
	cB = dx
bO:
	jU = m.G1
	if base.B2i32(jU == 0)|base.B2i32(i == 22) != 0 {
		goto bP
	}
	aE = cB
bQ:
	jX = m.G1
	if jX == 0 {
		goto bR
	}
	cC = cz
bS:
	jZ = m.G1
	if base.B2i32(jZ == 0)|base.B2i32(i == 23) != 0 {
		goto bT
	}
	aP = cC
bU:
	j2 = m.G1
	if j2 == 0 {
		goto bV
	}
	aQ = bP
	cD = aa
bW:
	j5 = m.G1
	if base.B2i32(j5 == 0)|base.B2i32(i == 24) != 0 {
		goto bX
	}
	a0 = cD
bY:
	j8 = m.G1
	if base.B2i32(j8 == 0)|base.B2i32(i == 25) != 0 {
		goto bZ
	}
b0:
	ka = m.G1
	if ka == 0 {
		goto b1
	}
	cE = aO
	bQ = aZ
b2:
	kc = m.G1
	if bQ != 0 {
		goto b3
	}
	e7 = 1
b4:
	if e7 != 0 {
		goto b5
	}
	cF = cE
b6:
	kh = m.G1
	if kh == 0 {
		goto b7
	}
	e9 = cF
	fa = bQ
	dA = aE
	dB = aP
	aR = aQ
	aS = a0
b8:
	kj = m.G1
	if kj == 0 {
		goto b9
	}
	bS = e9
	cG = fa
ca:
	kl = m.G1
	if base.B2i32(kl == 0)|base.B2i32(i == 27) != 0 {
		goto cb
	}
	aT = dA
cc:
	ko = m.G1
	if ko == 0 {
		goto cd
	}
	cH = cG
	aU = dB
ce:
	kp = m.G1
	if aU != 0 {
		goto cf
	}
	fc = 1
cg:
	if fc != 0 {
		goto ch
	}
	cI = bS
ci:
	kt = m.G1
	if kt != 0 {
		goto cj
	}
	cJ = c + 32
ck:
	ku = m.G1
	if base.B2i32(ku == 0)|base.B2i32(i == 29) != 0 {
		goto cl
	}
cm:
	kw = m.G1
	if kw == 0 {
		goto cn
	}
	cK = cI
	bT = cJ
co:
	ky = m.G1
	if bT != 0 {
		goto cp
	}
	fg = 1
cq:
	if fg != 0 {
		goto cr
	}
	cL = cK
cs:
	kD = m.G1
	if kD == 0 {
		goto ct
	}
	fi = cL
	dE = bT
	dF = aT
	bn = aU
	bo = aR
	bp = aS
cu:
	kF = m.G1
	if kF == 0 {
		goto cv
	}
	cM = fi
cw:
	kH = m.G1
	if base.B2i32(kH == 0)|base.B2i32(i == 31) != 0 {
		goto cx
	}
	aF = cM
cy:
	kK = m.G1
	if kK == 0 {
		goto cz
	}
	cN = dE
	bq = dF
cA:
	kM = m.G1
	if base.B2i32(kM == 0)|base.B2i32(i == 32) != 0 {
		goto cB
	}
	fj = cN
cC:
	kP = m.G1
	if kP == 0 {
		goto cD
	}
	dG = fj
cE:
	kQ = m.G1
	if base.B2i32(kQ == 0)|base.B2i32(i == 33) != 0 {
		goto cF
	}
cG:
	aG = aF
	aH = dG
	aI = bq
	aJ = bn
	aK = bo
	aL = bp
c:
	kS = m.G1
	if kS == 0 {
		goto cH
	}
	fm = D
cI:
	fn = aG
	dI = fm
	dJ = C
	ag = aH
	ah = E
	ai = aI
	aj = aJ
	ak = aK
	al = aL
	am = I
	an = J
cJ:
	kT = m.G1
	if kT != 0 {
		goto cK
	}
	cO = base.B2i32(F == 0)
cL:
	kU = m.G1
	if kU == 0 {
		goto cM
	}
	bV = cO
	br = dI
	bs = dJ
cN:
	kX = m.G1
	if bV != 0 {
		goto cO
	}
	fo = 1
cP:
	if fo != 0 {
		goto cQ
	}
cR:
	k1 = m.G1
	if k1 == 0 {
		goto cS
	}
	fq = bV
cT:
	dL = fq
	dM = br
	bt = bs
i:
	k4 = m.G1
	if k4 == 0 {
		goto cU
	}
	bW = dL
	bu = dM
cV:
	k6 = m.G1
	if bW != 0 {
		goto cW
	}
	fs = 1
cX:
	if fs != 0 {
		goto cY
	}
	ft = bW
cZ:
	lb = m.G1
	if lb == 0 {
		goto c0
	}
	fv = ft
	fw = bu
c1:
	fx = fv
	fy = fw
c2:
	ld = m.G1
	if ld == 0 {
		goto c3
	}
	cP = fx
c4:
	lf = m.G1
	if lf == 0 {
		goto c5
	}
	cQ = cP
	ab = fy
c6:
	li = m.G1
	if li == 0 {
		goto c7
	}
	bv = cQ
	Y = bt
c8:
	lj = m.G1
	if lj == 0 {
		goto c9
	}
	cR = bv
da:
	lp = m.G1
	if base.B2i32(lp == 0)|base.B2i32(i == 36) != 0 {
		goto db
	}
dc:
	lr = m.G1
	if lr == 0 {
		bY = cR
		bZ = Y
		goto e
	}
	dP = cR
j:
	ls = m.G1
	if ls == 0 {
		goto dd
	}
	cS = dP
de:
	lu = m.G1
	if lu == 0 {
		goto df
	}
	cT = cS
dg:
	lw = m.G1
	if base.B2i32(lw == 0)|base.B2i32(i == 37) != 0 {
		goto dh
	}
	dQ = Y
di:
	lz = m.G1
	if lz == 0 {
		goto dj
	}
	fF = cT
dk:
	fG = fF
	dR = dQ
dl:
	lE = m.G1
	if lE == 0 {
		goto dm
	}
	cU = fG
dn:
	lG = m.G1
	if base.B2i32(lG == 0)|base.B2i32(i == 38) != 0 {
		goto do
	}
dp:
	bY = cU
	bZ = dR
e:
	lI = m.G1
	if lI == 0 {
		goto dq
	}
	fH = ab
dr:
	b0 = bY
	cV = fH
	b1 = bZ
ds:
	lK = m.G1
	if lK == 0 {
		goto dt
	}
	cW = f
	cX = cV
du:
	lM = m.G1
	if base.B2i32(lM == 0)|base.B2i32(i == 39) != 0 {
		goto dv
	}
dw:
	lO = m.G1
	if lO == 0 {
		goto dx
	}
	fJ = cW
dy:
	fK = fJ
	cY = cX
dz:
	lP = m.G1
	if lP == 0 {
		goto dA
	}
	cZ = fK
dB:
	lR = m.G1
	if base.B2i32(lR == 0)|base.B2i32(i == 40) != 0 {
		goto dC
	}
dD:
	lT = m.G1
	if lT == 0 {
		a2 = cZ
		a3 = b0
		a4 = cY
		a5 = b1
		a6 = ag
		a7 = ah
		a8 = e
		a9 = ai
		ba = aj
		bb = F
		bc = ak
		bd = al
		be = am
		bf = an
		goto d
	}
	a1 = cZ
	ao = b0
	dS = cY
	c0 = b1
	ap = ag
	aq = ah
	ar = e
	as = ai
	at = aj
	au = F
	av = ak
	aw = al
	ax = am
	ay = an
dE:
	lU = m.G1
	if lU == 0 {
		goto dF
	}
	c2 = a1
	W = dS
	Z = c0
dG:
	l4 = m.G1
	if l4 == 0 {
		goto dH
	}
	c3 = c2
dI:
	l8 = m.G1
	if base.B2i32(l8 == 0)|base.B2i32(i == 41) != 0 {
		goto dJ
	}
dK:
	ma = m.G1
	if ma == 0 {
		a2 = c3
		a3 = ao
		a4 = W
		a5 = Z
		a6 = ap
		a7 = aq
		a8 = ar
		a9 = as
		ba = at
		bb = au
		bc = av
		bd = aw
		be = ax
		bf = ay
		goto d
	}
	dT = c3
k:
	mb = m.G1
	if mb == 0 {
		goto dL
	}
	c4 = dT
dM:
	md = m.G1
	if md == 0 {
		goto dN
	}
	c5 = c4
dO:
	mf = m.G1
	if base.B2i32(mf == 0)|base.B2i32(i == 42) != 0 {
		goto dP
	}
	dU = Z
dQ:
	mi = m.G1
	if mi == 0 {
		goto dR
	}
	fS = c5
dS:
	fT = fS
	dV = dU
dT:
	mn = m.G1
	if mn == 0 {
		goto dU
	}
	c6 = fT
dV:
	mp = m.G1
	if base.B2i32(mp == 0)|base.B2i32(i == 43) != 0 {
		goto dW
	}
dX:
	a2 = c6
	a3 = ao
	a4 = W
	a5 = dV
	a6 = ap
	a7 = aq
	a8 = ar
	a9 = as
	ba = at
	bb = au
	bc = av
	bd = aw
	be = ax
	bf = ay
d:
	mr = m.G1
	if mr != 0 {
		goto dY
	}
	dW = c + 32
dZ:
	ms = m.G1
	if base.B2i32(ms == 0)|base.B2i32(i == 44) != 0 {
		goto d0
	}
d1:
	c7 = d
f:
	mu = m.G1
	if mu == 0 {
		goto d2
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 - 80
	f3 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(f3)))
	f4 = *(*int32)(unsafe.Add(a, uint32(K)))
	f5 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	f6 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	f7 = *(*int32)(unsafe.Add(a, uint32(K)+16))
	f8 = *(*int32)(unsafe.Add(a, uint32(K)+20))
	f9 = *(*int32)(unsafe.Add(a, uint32(K)+24))
	ga = *(*int32)(unsafe.Add(a, uint32(K)+28))
	gb = *(*int32)(unsafe.Add(a, uint32(K)+32))
	gc = *(*int32)(unsafe.Add(a, uint32(K)+36))
	gd = *(*int32)(unsafe.Add(a, uint32(K)+40))
	ge = *(*int32)(unsafe.Add(a, uint32(K)+44))
	gf = *(*int32)(unsafe.Add(a, uint32(K)+48))
	gg = *(*int32)(unsafe.Add(a, uint32(K)+52))
	gh = *(*int32)(unsafe.Add(a, uint32(K)+56))
	gi = *(*int32)(unsafe.Add(a, uint32(K)+60))
	gj = *(*int32)(unsafe.Add(a, uint32(K)+64))
	gk = *(*int32)(unsafe.Add(a, uint32(K)+68))
	gl = *(*int32)(unsafe.Add(a, uint32(K)+72))
	gm = *(*int32)(unsafe.Add(a, uint32(K)+76))
	gn = *(*int32)(unsafe.Add(a, uint32(K)+4))
	f = f4
	ad = gn
	aV = f5
	bw = f6
	dZ = f7
	d0 = f8
	d1 = f9
	O = ga
	d2 = gb
	bx = gc
	c8 = gd
	by = ge
	P = gh
	Q = gf
	R = gg
	S = gi
	T = gl
	b3 = gj
	U = gk
	V = gm
	goto o
a:
	mv = m.G2
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	*(*int32)(unsafe.Add(a, uint32(mw))) = B
	mx = m.G2
	my = m.G2
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	*(*int32)(unsafe.Add(a, uint32(mx))) = mz + 4
	mA = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(mA)))
	*(*int32)(unsafe.Add(a, uint32(L))) = j
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = bw
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(L)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(L)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(L)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(L)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(L)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(L)+48)) = u
	*(*int32)(unsafe.Add(a, uint32(L)+52)) = v
	*(*int32)(unsafe.Add(a, uint32(L)+56)) = t
	*(*int32)(unsafe.Add(a, uint32(L)+60)) = w
	*(*int32)(unsafe.Add(a, uint32(L)+64)) = y
	*(*int32)(unsafe.Add(a, uint32(L)+68)) = z
	*(*int32)(unsafe.Add(a, uint32(L)+72)) = x
	*(*int32)(unsafe.Add(a, uint32(L)+76)) = A
	mB = m.G2
	mC = m.G2
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	*(*int32)(unsafe.Add(a, uint32(mB))) = mD + 80
	m.StepsLeft = b
	return 0
p:
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs - 4
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	i = gv
	goto q
r:
	gx = m.G0
	d3 = gx - 400
	m.G0 = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(f)))
	d5 = -1
	d6 = f
d3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c9 = d5 + 1
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+164))
	if d7 != 0 {
		d5 = c9
		d6 = d7
		goto d3
	}
	gy = *(*int32)(unsafe.Add(a, uint32(d4)+168))
	da = c9
	bz = base.B2i32(c9 < gy)
	c = d3
	H = d4
	goto s
t:
	if bz != 0 {
		db = c8
		goto x
	}
	b4 = 0
	goto u
v:
	d9 = 0
	m.StepsLeft = b - 1
	Fn1718(m, f, 16833838, d9)
	a = m.M
	b = m.StepsLeft
	gB = m.G1
	if gB == 1 {
		j = f
		k = aV
		l = da
		n = bz
		o = O
		p = H
		q = bx
		r = b4
		s = by
		t = P
		u = Q
		v = R
		w = S
		x = T
		y = b3
		z = U
		A = V
		B = d9
		goto a
	}
	goto w
y:
	gE = *(*int32)(unsafe.Add(a, uint32(f)+112))
	bg = gE
	goto z
A:
	m.StepsLeft = b - 1
	gG = Fn1677(m, H, 24)
	a = m.M
	b = m.StepsLeft
	ea = 1
	gH = m.G1
	if gH == ea {
		j = f
		k = aV
		l = bg
		n = bz
		o = O
		p = H
		q = bx
		r = db
		s = by
		t = P
		u = Q
		v = R
		w = S
		x = T
		y = b3
		z = U
		A = V
		B = ea
		goto a
	}
	d = gG
	goto B
C:
	if d == 0 {
		goto d4
	}
	dX = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = dX
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = dX
	*(*int64)(unsafe.Add(a, uint32(d))) = dX
	if bg != 0 {
		goto d5
	}
	b5 = f
d6:
	eb = *(*int32)(unsafe.Add(a, uint32(b5)+120))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = eb
	*(*int32)(unsafe.Add(a, uint32(b5)+120)) = d
	dc = eb
	h = b5
	goto D
d4:
	c7 = 0
	goto f
d5:
	b5 = bg
	goto d6
E:
	m.StepsLeft = b - 1
	gK = Fn1677(m, H, 28)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == 1 {
		j = f
		k = aV
		l = bg
		n = dc
		o = O
		p = H
		q = bx
		r = d
		s = by
		t = P
		u = Q
		v = R
		w = S
		x = T
		y = h
		z = U
		A = V
		B = 2
		goto a
	}
	g = gK
	goto F
G:
	if g != 0 {
		bA = 0
		*(*int32)(unsafe.Add(a, uint32(g)+24)) = bA
		dY = 0
		*(*int64)(unsafe.Add(a, uint32(g)+16)) = dY
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = dY
		*(*int64)(unsafe.Add(a, uint32(g))) = dY
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = -1
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = bw
		*(*int32)(unsafe.Add(a, uint32(d))) = ad
		dd = *(*int32)(unsafe.Add(a, uint32(h)+8))
		gN = *(*int32)(unsafe.Add(a, uint32(dd)+228))
		*(*int32)(unsafe.Add(a, uint32(dd)+228)) = g
		*(*int32)(unsafe.Add(a, uint32(g)+24)) = gN
		ed = c + 32
		base.MemoryFill(m, ed|4, bA, int32(128))
		base.MemoryFill(m, c+236, bA, int32(100))
		*(*int32)(unsafe.Add(a, uint32(c)+32)) = H
		gO = *(*int32)(unsafe.Add(a, uint32(H)+288))
		*(*int32)(unsafe.Add(a, uint32(c)+196)) = gO
		*(*int32)(unsafe.Add(a, uint32(H)+288)) = ed
		gP = int32(*(*uint8)(unsafe.Add(a, uint32(H)+83)))
		de = dd
		b6 = base.B2i32(gP == bA)
		b7 = bA
		goto H
	}
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ec
	c7 = ec
	goto f
I:
	if b6 != 0 {
		bh = b6
		bB = b7
		goto O
	}
	b8 = c + 32
	goto J
K:
	m.StepsLeft = b - 1
	Fn1718(m, b8, 16779097, 0)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		j = f
		k = aV
		l = de
		n = b8
		o = O
		p = H
		q = b7
		r = d
		s = g
		t = P
		u = Q
		v = R
		w = S
		x = T
		y = h
		z = U
		A = V
		B = 3
		goto a
	}
	goto L
M:
	gU = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ee = gU
	goto N
P:
	b2 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+364)) = b2
	*(*int64)(unsafe.Add(a, uint32(c)+356)) = b2
	*(*int64)(unsafe.Add(a, uint32(c)+348)) = b2
	*(*int64)(unsafe.Add(a, uint32(c)+340)) = b2
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = aV
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = b2
	gW = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(gW)
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+22)))
	*(*uint8)(unsafe.Add(a, uint32(c)+54)) = uint8(gX)
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = ad
	gY = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = gY
	ef = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = ef
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+8)))
	*(*uint8)(unsafe.Add(a, uint32(c)+57)) = uint8(gZ)
	eg = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = eg
	df = eg
	bC = ef
	goto Q
R:
	if bB != 0 {
		ek = df
		bi = bC
		e = bB
		goto X
	}
	b9 = c + 32
	goto S
T:
	m.StepsLeft = b - 1
	g2 = Fn1838(m, b9)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		j = f
		k = b9
		l = bC
		n = bh
		o = O
		p = H
		q = bB
		r = d
		s = g
		t = P
		u = Q
		v = R
		w = S
		x = T
		y = h
		z = U
		A = V
		B = 4
		goto a
	}
	bD = g2
	goto U
V:
	eh = base.B2i32(bD == 0)
	if bD == 0 {
		a1 = f
		ao = eh
		dS = bC
		c0 = bh
		ap = O
		aq = H
		ar = bD
		as = P
		at = Q
		au = R
		av = S
		aw = T
		ax = U
		ay = V
		goto dE
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	ei = eh
	ej = g5
	goto W
Y:
	ca = ek
	goto Z
aa:
	if ca != 0 {
		ae = ca
		az = bi
		ac = bh
		aA = R
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bi
	cb = c + 16
	goto ab
ac:
	el = 0
	g9 = m.G1
	if g9 == 2 {
		goto d7
	}
	dg = H
	dh = 16814842
	bE = cb
	em = el
d8:
	hi = m.G1
	if hi == 2 {
		goto d9
	}
	en = el
ea:
	hp = m.G1
	if hp == 0 {
		goto eb
	}
	dj = em
ec:
	hr = m.G1
	eo = 0
	if base.B2i32(hr == eo)|base.B2i32(en == eo) != 0 {
		goto ed
	}
	ep = bE
ee:
	hu = m.G1
	if hu == 0 {
		goto ef
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	hE = m.G1
	if hE == 1 {
		j = f
		k = cb
		l = bi
		n = bh
		o = O
		p = H
		q = e
		r = d
		s = g
		t = P
		u = Q
		v = R
		w = S
		x = T
		y = h
		z = U
		A = V
		B = 5
		goto a
	}
	G = eq
	goto ad
d7:
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc - 16
	hd = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(hd)))
	he = *(*int32)(unsafe.Add(a, uint32(cc)))
	hf = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	hg = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	hh = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	dg = he
	dh = hf
	bE = hg
	em = hh
	goto d8
eg:
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = 0
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz + 4
	hA = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = dg
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = dh
	*(*int32)(unsafe.Add(a, uint32(cd)+8)) = bE
	*(*int32)(unsafe.Add(a, uint32(cd)+12)) = dj
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD + 16
	eq = 0
	goto l
d9:
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl - 4
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	en = ho
	goto ea
eb:
	hq = m.G0
	di = hq - 16
	m.G0 = di
	*(*int32)(unsafe.Add(a, uint32(di)+12)) = bE
	dj = di
	goto ec
ed:
	m.StepsLeft = b - 1
	hs = Fn1733(m, dg, dh, bE)
	a = m.M
	b = m.StepsLeft
	ht = m.G1
	if ht == 1 {
		goto eg
	}
	ep = hs
	goto ee
ef:
	m.G0 = dj + 16
	eq = ep
	goto l
ae:
	er = *(*int32)(unsafe.Add(a, uint32(e)))
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(er)+83)))
	ce = base.B2i32(hG == 0)
	N = er
	goto af
ag:
	if ce != 0 {
		ey = ce
		ez = N
		goto az
	}
	hI = base.B2i32(G == 0)
	if G == 0 {
		ae = hI
		az = G
		ac = N
		aA = R
		goto b
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(N)+380))
	if uint32(hJ) <= uint32(G) {
		goto eh
	}
	hK = *(*int32)(unsafe.Add(a, uint32(N)+372))
	if uint32(hK) <= uint32(G) {
		goto ei
	}
	hL = *(*int32)(unsafe.Add(a, uint32(N)+376))
	if !(uint32(G) < uint32(hL)) {
		et = *(*int32)(unsafe.Add(a, uint32(N)+360))
		*(*int32)(unsafe.Add(a, uint32(G))) = et
		*(*int32)(unsafe.Add(a, uint32(N)+360)) = G
		ae = et
		az = G
		ac = N
		aA = R
		goto b
	}
eh:
	hM = *(*int32)(unsafe.Add(a, uint32(N)+552))
	bF = base.B2i32(hM == 0)
	goto ah
ei:
	es = *(*int32)(unsafe.Add(a, uint32(N)+368))
	*(*int32)(unsafe.Add(a, uint32(G))) = es
	*(*int32)(unsafe.Add(a, uint32(N)+368)) = G
	ae = es
	az = G
	ac = N
	aA = R
	goto b
ai:
	eu = hN
	goto aj
ak:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(i == 6) != 0 {
		goto ej
	}
ek:
	hQ = m.G1
	if hQ == 0 {
		ae = bF
		az = G
		ac = N
		aA = R
		goto b
	}
	goto al
ej:
	m.StepsLeft = b - 1
	Fn1656(m, N, G)
	a = m.M
	b = m.StepsLeft
	hP = m.G1
	if hP == 1 {
		j = f
		k = bF
		l = G
		n = N
		o = O
		p = H
		q = e
		r = d
		s = g
		t = P
		u = Q
		v = R
		w = S
		x = T
		y = h
		z = U
		A = V
		B = 6
		goto a
	}
	goto ek
am:
	hS = *(*int32)(unsafe.Add(a, _consts[41]))
	cf = base.B2i32(hS == 0)
	goto an
ao:
	if cf != 0 {
		ex = cf
		ch = N
		goto au
	}
	hU = *(*int32)(unsafe.Add(a, _consts[42]))
	cg = hU
	goto ap
aq:
	m.StepsLeft = b - 1
	hW = m.T0[cg].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	b = m.StepsLeft
	hX = m.G1
	if hX == 1 {
		j = f
		k = cg
		l = G
		n = N
		o = O
		p = H
		q = e
		r = d
		s = g
		t = P
		u = Q
		v = R
		w = S
		x = T
		y = h
		z = U
		A = V
		B = 7
		goto a
	}
	dk = hW
	goto ar
as:
	hZ = 18705640
	h0 = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, _consts[43])) = h0 - dk
	h1 = 18705676
	h2 = *(*int32)(unsafe.Add(a, _consts[44]))
	ev = h2 - 1
	*(*int32)(unsafe.Add(a, _consts[44])) = ev
	ew = ev
	goto at
av:
	h4 = *(*int32)(unsafe.Add(a, _consts[45]))
	bG = h4
	goto aw
ax:
	m.StepsLeft = b - 1
	m.T0[bG].(func(*base.Module, int32))(m, G)
	a = m.M
	b = m.StepsLeft
	h6 = m.G1
	if h6 == 1 {
		j = f
		k = bG
		l = G
		n = ch
		o = O
		p = H
		q = e
		r = d
		s = g
		t = P
		u = Q
		v = R
		w = S
		x = T
		y = h
		z = U
		A = V
		B = 8
		goto a
	}
	goto ay
aA:
	h9 = *(*int32)(unsafe.Add(a, uint32(e)+104))
	ia = *(*int32)(unsafe.Add(a, uint32(e)+108))
	eA = h9 + ia*20
	eB = eA - 19
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(eB))))
	dl = eB
	aW = eA
	bH = base.B2i32(ib == 0)
	goto aB
aC:
	if bH != 0 {
		ci = dl
		goto aG
	}
	bI = aW - 20
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn1841(m, e, bI, G, -7)
	a = m.M
	b = m.StepsLeft
	ie = m.G1
	if ie == 1 {
		j = f
		k = bI
		l = G
		n = aW
		o = O
		p = H
		q = e
		r = d
		s = g
		t = P
		u = Q
		v = bH
		w = S
		x = T
		y = h
		z = U
		A = V
		B = 9
		goto a
	}
	goto aF
aH:
	eC = base.B2i32(G == 0)
	if G == 0 {
		ae = ci
		az = G
		ac = aW
		aA = eC
		goto b
	}
	ii = 249
	*(*uint8)(unsafe.Add(a, uint32(ci))) = uint8(ii)
	eD = aW - 4
	*(*int32)(unsafe.Add(a, uint32(eD))) = G
	eE = eD
	eF = eC
	goto aI
aJ:
	ik = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	bj = ik
	goto aK
aL:
	if bj != 0 {
		bk = 0
		goto aM
	}
	do = ae
	dp = bj
	F = 0
	goto h
aN:
	eG = 0
	m.StepsLeft = b - 1
	in = Fn2304(m, H, bj, eG, eG)
	a = m.M
	b = m.StepsLeft
	io = m.G1
	if io == 1 {
		j = f
		k = ae
		l = bj
		n = ac
		o = O
		p = H
		q = e
		r = d
		s = g
		t = P
		u = Q
		v = bk
		w = S
		x = T
		y = h
		z = U
		A = V
		B = 10
		goto a
	}
	af = in
	goto aO
aP:
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(H)+83)))
	cj = iq
	goto aQ
aR:
	if cj != 0 {
		dm = cj
		bJ = bk
		goto g
	}
	ck = c + 336
	goto aS
aT:
	m.StepsLeft = b - 1
	it = Fn2295(m, ck, af)
	a = m.M
	b = m.StepsLeft
	iu = m.G1
	if iu == 1 {
		j = f
		k = ck
		l = af
		n = ac
		o = O
		p = H
		q = e
		r = d
		s = g
		t = P
		u = Q
		v = bk
		w = S
		x = T
		y = h
		z = U
		A = V
		B = 11
		goto a
	}
	cl = it
	goto aU
aV:
	if cl != 0 {
		dm = cl
		bJ = bk
		goto g
	}
	iw = *(*int32)(unsafe.Add(a, uint32(c)+96))
	eH = iw - 1
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = eH
	cm = c + 32
	cn = eH
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn2366(m, cm, af, cn, 16)
	a = m.M
	b = m.StepsLeft
	iy = m.G1
	if iy == 1 {
		j = f
		k = cm
		l = af
		n = ac
		o = O
		p = H
		q = e
		r = d
		s = g
		t = P
		u = Q
		v = cn
		w = S
		x = T
		y = h
		z = U
		A = V
		B = 12
		goto a
	}
	goto aY
aZ:
	eI = base.B2i32(af == 0)
	if af == 0 {
		do = eI
		dp = af
		F = bJ
		goto h
	}
	dn = eI
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn1657(m, H, af)
	a = m.M
	b = m.StepsLeft
	iB = m.G1
	if iB == 1 {
		j = f
		k = dn
		l = af
		n = ac
		o = O
		p = H
		q = e
		r = d
		s = g
		t = P
		u = Q
		v = bJ
		w = S
		x = T
		y = h
		z = U
		A = V
		B = 13
		goto a
	}
	goto a2
a3:
	eJ = *(*int32)(unsafe.Add(a, uint32(ad)+32))
	co = base.B2i32(eJ == 0)
	dq = eJ
	goto a4
a5:
	if co != 0 {
		fn = co
		dI = dq
		dJ = ac
		ag = O
		ah = H
		ai = P
		aj = Q
		ak = S
		al = T
		am = U
		an = V
		goto cJ
	}
	iE = *(*int32)(unsafe.Add(a, uint32(c)+32))
	iF = *(*int32)(unsafe.Add(a, uint32(c)+40))
	C = iF
	E = iE
	I = c + 376
	J = base.B2i32(bw != 11)
	goto a6
a8:
	if J != 0 {
		goto el
	}
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	eM = iH
em:
	*(*uint8)(unsafe.Add(a, uint32(c)+58)) = uint8(eM)
	eN = *(*int32)(unsafe.Add(a, uint32(D)+32))
	bK = eN
	aN = base.B2i32(eN == 0)
	goto a9
el:
	eM = bw
	goto em
ba:
	if aN != 0 {
		eW = bK
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bK
	goto bb
bc:
	eO = 0
	iK = m.G1
	if iK == 2 {
		goto en
	}
	dr = E
	ds = 16819136
	bL = c
	eP = eO
eo:
	iT = m.G1
	if iT == 2 {
		goto ep
	}
	eQ = eO
eq:
	i0 = m.G1
	if i0 == 0 {
		goto er
	}
	du = eP
es:
	i2 = m.G1
	eR = 0
	if base.B2i32(i2 == eR)|base.B2i32(eQ == eR) != 0 {
		goto et
	}
	eS = bL
eu:
	i5 = m.G1
	if i5 == 0 {
		goto ev
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	jf = m.G1
	if jf == 1 {
		j = f
		k = bK
		l = D
		n = C
		o = aN
		p = E
		q = e
		r = d
		s = g
		t = aM
		u = aB
		v = F
		w = aC
		x = aa
		y = h
		z = I
		A = J
		B = 14
		goto a
	}
	cr = eT
	goto bd
en:
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN - 16
	iO = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(iO)))
	iP = *(*int32)(unsafe.Add(a, uint32(cp)))
	iQ = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	iR = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	iS = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	dr = iP
	ds = iQ
	bL = iR
	eP = iS
	goto eo
ew:
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = 0
	i8 = m.G2
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = ja + 4
	jb = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = dr
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = ds
	*(*int32)(unsafe.Add(a, uint32(cq)+8)) = bL
	*(*int32)(unsafe.Add(a, uint32(cq)+12)) = du
	jc = m.G2
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = je + 16
	eT = 0
	goto m
ep:
	iU = m.G2
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = iW - 4
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	eQ = iZ
	goto eq
er:
	i1 = m.G0
	dt = i1 - 16
	m.G0 = dt
	*(*int32)(unsafe.Add(a, uint32(dt)+12)) = bL
	du = dt
	goto es
et:
	m.StepsLeft = b - 1
	i3 = Fn1733(m, dr, ds, bL)
	a = m.M
	b = m.StepsLeft
	i4 = m.G1
	if i4 == 1 {
		goto ew
	}
	eS = i3
	goto eu
ev:
	m.G0 = du + 16
	eT = eS
	goto m
be:
	eU = 1
	m.StepsLeft = b - 1
	jh = Fn2282(m, C, 188, 2147483647, eU, 0, cr, -7)
	a = m.M
	b = m.StepsLeft
	ji = m.G1
	if ji == eU {
		j = f
		k = cr
		l = D
		n = C
		o = aN
		p = E
		q = e
		r = d
		s = g
		t = aM
		u = aB
		v = F
		w = aC
		x = aa
		y = h
		z = I
		A = J
		B = 15
		goto a
	}
	eV = jh
	goto bf
bh:
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	bl = jk - 128
	goto bi
bj:
	switch bl {
	case 0:
		e4 = bl
		e5 = aN
		dx = aM
		cz = aB
		bP = aC
		goto bI
	case 1:
		e9 = bl
		fa = aN
		dA = aM
		dB = aB
		aR = aC
		aS = aa
		goto b8
	case 2:
	default:
		fi = bl
		dE = aN
		dF = aM
		bn = aB
		bo = aC
		bp = aa
		goto cu
	}
	jm = *(*int32)(unsafe.Add(a, uint32(D)+12))
	bm = 0
	cs = jm
	goto bk
bl:
	m.StepsLeft = b - 1
	jo = Fn2435(m, E, cs, 0)
	a = m.M
	b = m.StepsLeft
	jp = m.G1
	if jp == 1 {
		j = f
		k = bm
		l = D
		n = C
		o = cs
		p = E
		q = e
		r = d
		s = g
		t = aM
		u = aB
		v = F
		w = aC
		x = aa
		y = h
		z = I
		A = J
		B = 16
		goto a
	}
	aD = jo
	goto bm
bn:
	jr = *(*int32)(unsafe.Add(a, uint32(D)+20))
	ct = jr
	goto bo
bp:
	m.StepsLeft = b - 1
	jt = Fn2323(m, E, ct, 0)
	a = m.M
	b = m.StepsLeft
	ju = m.G1
	if ju == 1 {
		j = f
		k = bm
		l = D
		n = C
		o = ct
		p = E
		q = e
		r = d
		s = g
		t = aD
		u = aB
		v = F
		w = aC
		x = aa
		y = h
		z = I
		A = J
		B = 17
		goto a
	}
	bM = jt
	goto bq
br:
	eX = *(*int32)(unsafe.Add(a, uint32(D)+16))
	cu = eX
	cv = base.B2i32(eX == 0)
	goto bs
bt:
	eY = jw
	goto bu
bv:
	jx = m.G1
	if base.B2i32(jx == 0)|base.B2i32(i == 18) != 0 {
		goto ex
	}
	e0 = bm
ey:
	cw = e0
	goto bw
ex:
	eZ = 0
	m.StepsLeft = b - 1
	jy = Fn2304(m, E, cu, eZ, eZ)
	a = m.M
	b = m.StepsLeft
	jz = m.G1
	if jz == 1 {
		j = f
		k = bm
		l = D
		n = C
		o = bM
		p = E
		q = e
		r = d
		s = g
		t = aD
		u = cu
		v = F
		w = cv
		x = aa
		y = h
		z = I
		A = J
		B = 18
		goto a
	}
	e0 = jy
	goto ey
bx:
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+58)))
	aX = c + 32
	aY = jB
	goto by
bz:
	m.StepsLeft = b - 1
	Fn2250(m, aX, aD, bM, cw, aY, 0)
	a = m.M
	b = m.StepsLeft
	jD = m.G1
	if jD == 1 {
		j = f
		k = cw
		l = D
		n = C
		o = bM
		p = E
		q = e
		r = d
		s = g
		t = aD
		u = aX
		v = F
		w = aY
		x = aa
		y = h
		z = I
		A = J
		B = 19
		goto a
	}
	goto bA
bB:
	e1 = *(*int32)(unsafe.Add(a, uint32(C)+108))
	jF = *(*int32)(unsafe.Add(a, uint32(C)+112))
	cx = e1
	bN = base.B2i32(e1 < jF)
	goto bC
bD:
	e2 = jG
	goto bE
bF:
	jH = m.G1
	if base.B2i32(jH == 0)|base.B2i32(i == 20) != 0 {
		goto ez
	}
	dw = cx
eA:
	jK = m.G1
	if jK == 0 {
		aG = dw
		aH = bN
		aI = aD
		aJ = aX
		aK = aY
		aL = aa
		goto c
	}
	cy = dw
	goto bG
ez:
	dv = 0
	m.StepsLeft = b - 1
	jI = Fn1851(m, C, 132, dv, dv, dv)
	a = m.M
	b = m.StepsLeft
	jJ = m.G1
	if jJ == 1 {
		j = f
		k = cx
		l = D
		n = C
		o = bN
		p = E
		q = e
		r = d
		s = g
		t = aD
		u = aX
		v = F
		w = aY
		x = aa
		y = h
		z = I
		A = J
		B = 20
		goto a
	}
	dw = jI
	goto eA
bH:
	*(*int32)(unsafe.Add(a, uint32(C)+108)) = cy + 1
	e3 = *(*int32)(unsafe.Add(a, uint32(C)+104))
	bO = e3 + cy*20
	fU = 0
	*(*int64)(unsafe.Add(a, uint32(bO)+1)) = fU
	jM = 132
	*(*uint8)(unsafe.Add(a, uint32(bO))) = uint8(jM)
	*(*int64)(unsafe.Add(a, uint32(bO)+9)) = fU
	*(*int32)(unsafe.Add(a, uint32(bO)+16)) = 0
	aG = bO
	aH = e3
	aI = aD
	aJ = aX
	aK = aY
	aL = aa
	goto c
bJ:
	jO = *(*int32)(unsafe.Add(a, uint32(D)+12))
	aO = c + 32
	cA = jO
	goto bK
bL:
	m.StepsLeft = b - 1
	jQ = Fn2435(m, E, cA, 0)
	a = m.M
	b = m.StepsLeft
	jR = m.G1
	if jR == 1 {
		j = f
		k = aO
		l = D
		n = C
		o = cA
		p = E
		q = e
		r = d
		s = g
		t = dx
		u = cz
		v = F
		w = bP
		x = aa
		y = h
		z = I
		A = J
		B = 21
		goto a
	}
	aZ = jQ
	goto bM
bN:
	jT = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cB = jT
	goto bO
bP:
	m.StepsLeft = b - 1
	jV = Fn2322(m, E, cB, 0)
	a = m.M
	b = m.StepsLeft
	jW = m.G1
	if jW == 1 {
		j = f
		k = aO
		l = D
		n = C
		o = aZ
		p = E
		q = e
		r = d
		s = g
		t = cB
		u = cz
		v = F
		w = bP
		x = aa
		y = h
		z = I
		A = J
		B = 22
		goto a
	}
	aE = jV
	goto bQ
bR:
	jY = *(*int32)(unsafe.Add(a, uint32(D)+24))
	cC = jY
	goto bS
bT:
	m.StepsLeft = b - 1
	j0 = Fn2483(m, E, cC)
	a = m.M
	b = m.StepsLeft
	j1 = m.G1
	if j1 == 1 {
		j = f
		k = aO
		l = D
		n = C
		o = aZ
		p = E
		q = e
		r = d
		s = g
		t = aE
		u = cC
		v = F
		w = bP
		x = aa
		y = h
		z = I
		A = J
		B = 23
		goto a
	}
	aP = j0
	goto bU
bV:
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+58)))
	j4 = *(*int32)(unsafe.Add(a, uint32(D)+28))
	aQ = j3
	cD = j4
	goto bW
bX:
	m.StepsLeft = b - 1
	j6 = Fn2588(m, E, cD)
	a = m.M
	b = m.StepsLeft
	j7 = m.G1
	if j7 == 1 {
		j = f
		k = aO
		l = D
		n = C
		o = aZ
		p = E
		q = e
		r = d
		s = g
		t = aE
		u = aP
		v = F
		w = aQ
		x = cD
		y = h
		z = I
		A = J
		B = 24
		goto a
	}
	a0 = j6
	goto bY
bZ:
	m.StepsLeft = b - 1
	Fn2252(m, aO, aZ, aE, aP, aQ, a0)
	a = m.M
	b = m.StepsLeft
	j9 = m.G1
	if j9 == 1 {
		j = f
		k = aO
		l = D
		n = C
		o = aZ
		p = E
		q = e
		r = d
		s = g
		t = aE
		u = aP
		v = F
		w = aQ
		x = a0
		y = h
		z = I
		A = J
		B = 25
		goto a
	}
	goto b0
b1:
	e6 = *(*int32)(unsafe.Add(a, uint32(C)+108))
	kb = *(*int32)(unsafe.Add(a, uint32(C)+112))
	cE = e6
	bQ = base.B2i32(e6 < kb)
	goto b2
b3:
	e7 = kc
	goto b4
b5:
	kd = m.G1
	if base.B2i32(kd == 0)|base.B2i32(i == 26) != 0 {
		goto eB
	}
	dz = cE
eC:
	kg = m.G1
	if kg == 0 {
		aG = dz
		aH = bQ
		aI = aE
		aJ = aP
		aK = aQ
		aL = a0
		goto c
	}
	cF = dz
	goto b6
eB:
	dy = 0
	m.StepsLeft = b - 1
	ke = Fn1851(m, C, 132, dy, dy, dy)
	a = m.M
	b = m.StepsLeft
	kf = m.G1
	if kf == 1 {
		j = f
		k = cE
		l = D
		n = C
		o = bQ
		p = E
		q = e
		r = d
		s = g
		t = aE
		u = aP
		v = F
		w = aQ
		x = a0
		y = h
		z = I
		A = J
		B = 26
		goto a
	}
	dz = ke
	goto eC
b7:
	*(*int32)(unsafe.Add(a, uint32(C)+108)) = cF + 1
	e8 = *(*int32)(unsafe.Add(a, uint32(C)+104))
	bR = e8 + cF*20
	fV = 0
	*(*int64)(unsafe.Add(a, uint32(bR)+1)) = fV
	ki = 132
	*(*uint8)(unsafe.Add(a, uint32(bR))) = uint8(ki)
	*(*int64)(unsafe.Add(a, uint32(bR)+9)) = fV
	*(*int32)(unsafe.Add(a, uint32(bR)+16)) = 0
	aG = bR
	aH = e8
	aI = aE
	aJ = aP
	aK = aQ
	aL = a0
	goto c
b9:
	kk = *(*int32)(unsafe.Add(a, uint32(D)+12))
	bS = 0
	cG = kk
	goto ca
cb:
	m.StepsLeft = b - 1
	km = Fn2435(m, E, cG, 0)
	a = m.M
	b = m.StepsLeft
	kn = m.G1
	if kn == 1 {
		j = f
		k = bS
		l = D
		n = C
		o = cG
		p = E
		q = e
		r = d
		s = g
		t = dA
		u = dB
		v = F
		w = aR
		x = aS
		y = h
		z = I
		A = J
		B = 27
		goto a
	}
	aT = km
	goto cc
cd:
	fb = *(*int32)(unsafe.Add(a, uint32(D)+16))
	cH = fb
	aU = base.B2i32(fb == 0)
	goto ce
cf:
	fc = kp
	goto cg
ch:
	kq = m.G1
	if base.B2i32(kq == 0)|base.B2i32(i == 28) != 0 {
		goto eD
	}
	fe = bS
eE:
	cI = fe
	goto ci
eD:
	fd = 0
	m.StepsLeft = b - 1
	kr = Fn2304(m, E, cH, fd, fd)
	a = m.M
	b = m.StepsLeft
	ks = m.G1
	if ks == 1 {
		j = f
		k = bS
		l = D
		n = C
		o = cH
		p = E
		q = e
		r = d
		s = g
		t = aT
		u = aU
		v = F
		w = aR
		x = aS
		y = h
		z = I
		A = J
		B = 28
		goto a
	}
	fe = kr
	goto eE
cj:
	cJ = cH
	goto ck
cl:
	m.StepsLeft = b - 1
	Fn2247(m, cJ, aT, cI)
	a = m.M
	b = m.StepsLeft
	kv = m.G1
	if kv == 1 {
		j = f
		k = cI
		l = D
		n = C
		o = cJ
		p = E
		q = e
		r = d
		s = g
		t = aT
		u = aU
		v = F
		w = aR
		x = aS
		y = h
		z = I
		A = J
		B = 29
		goto a
	}
	goto cm
cn:
	ff = *(*int32)(unsafe.Add(a, uint32(C)+108))
	kx = *(*int32)(unsafe.Add(a, uint32(C)+112))
	cK = ff
	bT = base.B2i32(ff < kx)
	goto co
cp:
	fg = ky
	goto cq
cr:
	kz = m.G1
	if base.B2i32(kz == 0)|base.B2i32(i == 30) != 0 {
		goto eF
	}
	dD = cK
eG:
	kC = m.G1
	if kC == 0 {
		aG = dD
		aH = bT
		aI = aT
		aJ = aU
		aK = aR
		aL = aS
		goto c
	}
	cL = dD
	goto cs
eF:
	dC = 0
	m.StepsLeft = b - 1
	kA = Fn1851(m, C, 132, dC, dC, dC)
	a = m.M
	b = m.StepsLeft
	kB = m.G1
	if kB == 1 {
		j = f
		k = cK
		l = D
		n = C
		o = bT
		p = E
		q = e
		r = d
		s = g
		t = aT
		u = aU
		v = F
		w = aR
		x = aS
		y = h
		z = I
		A = J
		B = 30
		goto a
	}
	dD = kA
	goto eG
ct:
	*(*int32)(unsafe.Add(a, uint32(C)+108)) = cL + 1
	fh = *(*int32)(unsafe.Add(a, uint32(C)+104))
	bU = fh + cL*20
	fW = 0
	*(*int64)(unsafe.Add(a, uint32(bU)+1)) = fW
	kE = 132
	*(*uint8)(unsafe.Add(a, uint32(bU))) = uint8(kE)
	*(*int64)(unsafe.Add(a, uint32(bU)+9)) = fW
	*(*int32)(unsafe.Add(a, uint32(bU)+16)) = 0
	aG = bU
	aH = fh
	aI = aT
	aJ = aU
	aK = aR
	aL = aS
	goto c
cv:
	kG = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cM = kG
	goto cw
cx:
	m.StepsLeft = b - 1
	kI = Fn2322(m, E, cM, 0)
	a = m.M
	b = m.StepsLeft
	kJ = m.G1
	if kJ == 1 {
		j = f
		k = cM
		l = D
		n = C
		o = dE
		p = E
		q = e
		r = d
		s = g
		t = dF
		u = bn
		v = F
		w = bo
		x = bp
		y = h
		z = I
		A = J
		B = 31
		goto a
	}
	aF = kI
	goto cy
cz:
	fX = 0
	*(*int64)(unsafe.Add(a, uint32(I))) = fX
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = fX
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = 0
	kL = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+372)) = uint8(kL)
	cN = c + 32
	bq = c + 372
	goto cA
cB:
	m.StepsLeft = b - 1
	kN = Fn2233(m, cN, aF, bq)
	a = m.M
	b = m.StepsLeft
	kO = m.G1
	if kO == 1 {
		j = f
		k = aF
		l = D
		n = C
		o = cN
		p = E
		q = e
		r = d
		s = g
		t = bq
		u = bn
		v = F
		w = bo
		x = bp
		y = h
		z = I
		A = J
		B = 32
		goto a
	}
	fj = kN
	goto cC
cD:
	fk = base.B2i32(aF == 0)
	if aF == 0 {
		aG = aF
		aH = fk
		aI = bq
		aJ = bn
		aK = bo
		aL = bp
		goto c
	}
	dG = fk
	goto cE
cF:
	fl = 1
	m.StepsLeft = b - 1
	Fn2113(m, E, aF, fl)
	a = m.M
	b = m.StepsLeft
	kR = m.G1
	if kR == fl {
		j = f
		k = aF
		l = D
		n = C
		o = dG
		p = E
		q = e
		r = d
		s = g
		t = bq
		u = bn
		v = F
		w = bo
		x = bp
		y = h
		z = I
		A = J
		B = 33
		goto a
	}
	goto cG
cH:
	dH = *(*int32)(unsafe.Add(a, uint32(D)+36))
	if dH != 0 {
		eK = aG
		D = dH
		eL = aH
		aM = aI
		aB = aJ
		aC = aK
		aa = aL
		goto a7
	}
	fm = dH
	goto cI
cK:
	cO = fn
	goto cL
cM:
	if cO != 0 {
		dL = cO
		dM = dI
		bt = dJ
		goto i
	}
	dK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	kV = *(*int32)(unsafe.Add(a, uint32(dK)+64))
	kW = *(*int32)(unsafe.Add(a, uint32(dK)+68))
	bV = base.B2i32(0 <= kV+kW)
	br = dK
	bs = F ^ -1
	goto cN
cO:
	fo = kX
	goto cP
cQ:
	kY = m.G1
	if base.B2i32(kY == 0)|base.B2i32(i == 34) != 0 {
		goto eH
	}
eI:
	k0 = m.G1
	if k0 == 0 {
		dL = bV
		dM = br
		bt = bs
		goto i
	}
	goto cR
eH:
	m.StepsLeft = b - 1
	Fn2430(m, br, e, bs)
	a = m.M
	b = m.StepsLeft
	kZ = m.G1
	if kZ == 1 {
		j = f
		k = bV
		l = br
		n = bs
		o = ag
		p = ah
		q = e
		r = d
		s = g
		t = ai
		u = aj
		v = F
		w = ak
		x = al
		y = h
		z = am
		A = an
		B = 34
		goto a
	}
	goto eI
cS:
	k2 = *(*int32)(unsafe.Add(a, uint32(br)+72))
	fp = k2 + bs<<2
	k3 = *(*int32)(unsafe.Add(a, uint32(e)+108))
	*(*int32)(unsafe.Add(a, uint32(fp))) = k3
	fq = fp
	goto cT
cU:
	fr = *(*int32)(unsafe.Add(a, uint32(e)+108))
	k5 = *(*int32)(unsafe.Add(a, uint32(e)+112))
	bW = base.B2i32(fr < k5)
	bu = fr
	goto cV
cW:
	fs = k6
	goto cX
cY:
	k7 = m.G1
	if base.B2i32(k7 == 0)|base.B2i32(i == 35) != 0 {
		goto eJ
	}
	dO = bW
eK:
	la = m.G1
	if la == 0 {
		fx = dO
		fy = bu
		goto c2
	}
	ft = dO
	goto cZ
eJ:
	dN = 0
	m.StepsLeft = b - 1
	k8 = Fn1851(m, e, 71, dN, dN, dN)
	a = m.M
	b = m.StepsLeft
	k9 = m.G1
	if k9 == 1 {
		j = f
		k = bW
		l = bu
		n = bt
		o = ag
		p = ah
		q = e
		r = d
		s = g
		t = ai
		u = aj
		v = F
		w = ak
		x = al
		y = h
		z = am
		A = an
		B = 35
		goto a
	}
	dO = k8
	goto eK
c0:
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = bu + 1
	fu = *(*int32)(unsafe.Add(a, uint32(e)+104))
	bX = fu + bu*20
	fY = 0
	*(*int64)(unsafe.Add(a, uint32(bX)+1)) = fY
	lc = 71
	*(*uint8)(unsafe.Add(a, uint32(bX))) = uint8(lc)
	*(*int64)(unsafe.Add(a, uint32(bX)+9)) = fY
	*(*int32)(unsafe.Add(a, uint32(bX)+16)) = 0
	fv = fu
	fw = bX
	goto c1
c3:
	le = *(*int32)(unsafe.Add(a, uint32(f)+40))
	cP = le
	goto c4
c5:
	if cP != 0 {
		fA = *(*int32)(unsafe.Add(a, uint32(c)+36))
		cQ = base.B2i32(fA == 0)
		ab = fA
		goto c6
	}
	lg = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = lg
	fz = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = fz
	lh = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = lh
	b0 = cP
	cV = fz
	b1 = bt
	goto ds
c7:
	if cQ != 0 {
		bY = cQ
		bZ = bt
		goto e
	}
	fB = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bv = base.B2i32(fB == 0)
	Y = fB
	goto c8
c9:
	if bv != 0 {
		dP = bv
		goto j
	}
	lk = *(*int32)(unsafe.Add(a, uint32(Y)+380))
	if uint32(lk) <= uint32(ab) {
		goto eL
	}
	ll = *(*int32)(unsafe.Add(a, uint32(Y)+372))
	if uint32(ll) <= uint32(ab) {
		goto eM
	}
	ln = *(*int32)(unsafe.Add(a, uint32(Y)+376))
	if !(uint32(ab) < uint32(ln)) {
		lo = *(*int32)(unsafe.Add(a, uint32(Y)+360))
		*(*int32)(unsafe.Add(a, uint32(ab))) = lo
		*(*int32)(unsafe.Add(a, uint32(Y)+360)) = ab
		bY = bv
		bZ = Y
		goto e
	}
eL:
	fC = *(*int32)(unsafe.Add(a, uint32(Y)+552))
	fD = base.B2i32(fC == 0)
	if fC == 0 {
		dP = fD
		goto j
	}
	cR = fD
	goto da
eM:
	lm = *(*int32)(unsafe.Add(a, uint32(Y)+368))
	*(*int32)(unsafe.Add(a, uint32(ab))) = lm
	*(*int32)(unsafe.Add(a, uint32(Y)+368)) = ab
	bY = bv
	bZ = Y
	goto e
db:
	m.StepsLeft = b - 1
	Fn1656(m, Y, ab)
	a = m.M
	b = m.StepsLeft
	lq = m.G1
	if lq == 1 {
		j = f
		k = cR
		l = ab
		n = Y
		o = ag
		p = ah
		q = e
		r = d
		s = g
		t = ai
		u = aj
		v = F
		w = ak
		x = al
		y = h
		z = am
		A = an
		B = 36
		goto a
	}
	goto dc
dd:
	lt = *(*int32)(unsafe.Add(a, _consts[41]))
	cS = base.B2i32(lt == 0)
	goto de
df:
	if cS != 0 {
		fG = cS
		dR = Y
		goto dl
	}
	lv = *(*int32)(unsafe.Add(a, _consts[42]))
	cT = lv
	goto dg
dh:
	m.StepsLeft = b - 1
	lx = m.T0[cT].(func(*base.Module, int32) int32)(m, ab)
	a = m.M
	b = m.StepsLeft
	ly = m.G1
	if ly == 1 {
		j = f
		k = cT
		l = ab
		n = Y
		o = ag
		p = ah
		q = e
		r = d
		s = g
		t = ai
		u = aj
		v = F
		w = ak
		x = al
		y = h
		z = am
		A = an
		B = 37
		goto a
	}
	dQ = lx
	goto di
dj:
	lA = 18705640
	lB = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, _consts[43])) = lB - dQ
	lC = 18705676
	lD = *(*int32)(unsafe.Add(a, _consts[44]))
	fE = lD - 1
	*(*int32)(unsafe.Add(a, _consts[44])) = fE
	fF = fE
	goto dk
dm:
	lF = *(*int32)(unsafe.Add(a, _consts[45]))
	cU = lF
	goto dn
do:
	m.StepsLeft = b - 1
	m.T0[cU].(func(*base.Module, int32))(m, ab)
	a = m.M
	b = m.StepsLeft
	lH = m.G1
	if lH == 1 {
		j = f
		k = cU
		l = ab
		n = dR
		o = ag
		p = ah
		q = e
		r = d
		s = g
		t = ai
		u = aj
		v = F
		w = ak
		x = al
		y = h
		z = am
		A = an
		B = 38
		goto a
	}
	goto dp
dq:
	lJ = *(*int32)(unsafe.Add(a, uint32(f)+40))
	fH = lJ
	goto dr
dt:
	if cV != 0 {
		fK = f
		cY = cV
		goto dz
	}
	lL = *(*int32)(unsafe.Add(a, uint32(e)+104))
	cW = h + 96
	cX = lL
	goto du
dv:
	m.StepsLeft = b - 1
	Fn1856(m, e, cW)
	a = m.M
	b = m.StepsLeft
	lN = m.G1
	if lN == 1 {
		j = cW
		k = b0
		l = cX
		n = b1
		o = ag
		p = ah
		q = e
		r = d
		s = g
		t = ai
		u = aj
		v = F
		w = ak
		x = al
		y = h
		z = am
		A = an
		B = 39
		goto a
	}
	goto dw
dx:
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = cX
	fI = *(*int32)(unsafe.Add(a, uint32(e)+108))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = fI
	fJ = fI
	goto dy
dA:
	mE = *(*int64)(unsafe.Add(a, uint32(c)+76))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_rotl(mE, int64(32))
	lQ = *(*int32)(unsafe.Add(a, uint32(c)+200))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = lQ
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ad
	fL = *(*int32)(unsafe.Add(a, uint32(c)+204))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = fL
	cZ = fL
	goto dB
dC:
	m.StepsLeft = b - 1
	Fn1654(m, e)
	a = m.M
	b = m.StepsLeft
	lS = m.G1
	if lS == 1 {
		j = cZ
		k = b0
		l = cY
		n = b1
		o = ag
		p = ah
		q = e
		r = d
		s = g
		t = ai
		u = aj
		v = F
		w = ak
		x = al
		y = h
		z = am
		A = an
		B = 40
		goto a
	}
	goto dD
dF:
	lV = *(*int32)(unsafe.Add(a, uint32(a1)+40))
	if lV == 0 {
		goto eN
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	lZ = base.B2i32(c1 == 0)
	if c1 == 0 {
		a2 = lZ
		a3 = ao
		a4 = c1
		a5 = c0
		a6 = ap
		a7 = aq
		a8 = ar
		a9 = as
		ba = at
		bb = au
		bc = av
		bd = aw
		be = ax
		bf = ay
		goto d
	}
	fM = *(*int32)(unsafe.Add(a, uint32(c)+32))
	c2 = base.B2i32(fM == 0)
	W = c1
	Z = fM
	goto dG
eN:
	lW = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = lW
	lX = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(a1)+40)) = lX
	lY = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = lY
	a2 = a1
	a3 = ao
	a4 = dS
	a5 = c0
	a6 = ap
	a7 = aq
	a8 = ar
	a9 = as
	ba = at
	bb = au
	bc = av
	bd = aw
	be = ax
	bf = ay
	goto d
dH:
	if c2 != 0 {
		dT = c2
		goto k
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(Z)+380))
	if uint32(l5) <= uint32(W) {
		goto eO
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(Z)+372))
	if uint32(l6) <= uint32(W) {
		goto eP
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(Z)+376))
	if !(uint32(W) < uint32(l7)) {
		fO = *(*int32)(unsafe.Add(a, uint32(Z)+360))
		*(*int32)(unsafe.Add(a, uint32(W))) = fO
		*(*int32)(unsafe.Add(a, uint32(Z)+360)) = W
		a2 = fO
		a3 = ao
		a4 = W
		a5 = Z
		a6 = ap
		a7 = aq
		a8 = ar
		a9 = as
		ba = at
		bb = au
		bc = av
		bd = aw
		be = ax
		bf = ay
		goto d
	}
eO:
	fP = *(*int32)(unsafe.Add(a, uint32(Z)+552))
	fQ = base.B2i32(fP == 0)
	if fP == 0 {
		dT = fQ
		goto k
	}
	c3 = fQ
	goto dI
eP:
	fN = *(*int32)(unsafe.Add(a, uint32(Z)+368))
	*(*int32)(unsafe.Add(a, uint32(W))) = fN
	*(*int32)(unsafe.Add(a, uint32(Z)+368)) = W
	a2 = fN
	a3 = ao
	a4 = W
	a5 = Z
	a6 = ap
	a7 = aq
	a8 = ar
	a9 = as
	ba = at
	bb = au
	bc = av
	bd = aw
	be = ax
	bf = ay
	goto d
dJ:
	m.StepsLeft = b - 1
	Fn1656(m, Z, W)
	a = m.M
	b = m.StepsLeft
	l9 = m.G1
	if l9 == 1 {
		j = c3
		k = ao
		l = W
		n = Z
		o = ap
		p = aq
		q = ar
		r = d
		s = g
		t = as
		u = at
		v = au
		w = av
		x = aw
		y = h
		z = ax
		A = ay
		B = 41
		goto a
	}
	goto dK
dL:
	mc = *(*int32)(unsafe.Add(a, _consts[41]))
	c4 = base.B2i32(mc == 0)
	goto dM
dN:
	if c4 != 0 {
		fT = c4
		dV = Z
		goto dT
	}
	me = *(*int32)(unsafe.Add(a, _consts[42]))
	c5 = me
	goto dO
dP:
	m.StepsLeft = b - 1
	mg = m.T0[c5].(func(*base.Module, int32) int32)(m, W)
	a = m.M
	b = m.StepsLeft
	mh = m.G1
	if mh == 1 {
		j = c5
		k = ao
		l = W
		n = Z
		o = ap
		p = aq
		q = ar
		r = d
		s = g
		t = as
		u = at
		v = au
		w = av
		x = aw
		y = h
		z = ax
		A = ay
		B = 42
		goto a
	}
	dU = mg
	goto dQ
dR:
	mj = 18705640
	mk = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, _consts[43])) = mk - dU
	ml = 18705676
	mm = *(*int32)(unsafe.Add(a, _consts[44]))
	fR = mm - 1
	*(*int32)(unsafe.Add(a, _consts[44])) = fR
	fS = fR
	goto dS
dU:
	mo = *(*int32)(unsafe.Add(a, _consts[45]))
	c6 = mo
	goto dV
dW:
	m.StepsLeft = b - 1
	m.T0[c6].(func(*base.Module, int32))(m, W)
	a = m.M
	b = m.StepsLeft
	mq = m.G1
	if mq == 1 {
		j = c6
		k = ao
		l = W
		n = dV
		o = ap
		p = aq
		q = ar
		r = d
		s = g
		t = as
		u = at
		v = au
		w = av
		x = aw
		y = h
		z = ax
		A = ay
		B = 43
		goto a
	}
	goto dX
dY:
	dW = a2
	goto dZ
d0:
	m.StepsLeft = b - 1
	Fn1736(m, dW)
	a = m.M
	b = m.StepsLeft
	mt = m.G1
	if mt == 1 {
		j = dW
		k = a3
		l = a4
		n = a5
		o = a6
		p = a7
		q = a8
		r = d
		s = g
		t = a9
		u = ba
		v = bb
		w = bc
		x = bd
		y = h
		z = be
		A = bf
		B = 44
		goto a
	}
	goto d1
d2:
	m.G0 = c + 400
	m.StepsLeft = b
	return c7
}
func Fn2889(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, qu, qv, qw, qx, qy, G, qz, qA, qB, qC, qD, qE, qF, qG, qH int32
	var qI, qJ, qK, qL, qM, qN, qO, gI, gJ, j3, j4, gK, j5, j6, j7, gL int32
	var j8, j9, ka, kb, kc, kd, ke, qP, qQ, qR, qS, qT, qU, qV, kf, qW int32
	var qX, kg, gM, ec, gN, qY, kh, ki, gO, gP, gQ, kj, kk, kl, km, kn int32
	var gR, ed, ko, qZ, kp, kq, kr, q0, ks, kt, ku, kv, kw, kx, ky, kz int32
	var gS, gT, cC, kA, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5 int32
	var g6, q1, kB, kC, kD, kE, aI, au, g7, kF, g8, g9, ha, L, hb, av int32
	var aw, aJ, kG, hc, am, ax, hd, q2, kH, q3, ee, W, q4, kI, ay, kJ int32
	var kK, he, ef, hf, an, hg, q5, kL, q6, eg, az, q7, hh, hi, hj, hk int32
	var kM, kN, kO, kP, hl, cD, kQ, kR, kS, kT, kU, kV, kW, bS, kX, kY int32
	var eh, q8, kZ, q9, O, hm, ei, ra, k0, k1, cE, ej, k2, k3, k4, rb int32
	var cF, ek, el, rc, k5, rd, k6, re, rf, rg, rh, aK, em, a6, ri, hn int32
	var rj, rk, k7, k8, rl, rm, en, k9, eo, rn, la, lb, lc, cG, cH, cI int32
	var ro, ho, rp, ld, le, ep, a7, cJ, cK, rq, hp, lf, rr, hq, hr, hs int32
	var rs, lg, lh, li, lj, ht, cL, hu, lk, ll, lm, hv, hw, bT, aL, rt int32
	var cM, ru, hx, ln, hy, lo, lp, rv, P, cN, eq, bU, rw, lq, rx, ry int32
	var rz, rA, rB, aM, er, a8, rC, lr, rD, rE, ls, lt, rF, rG, es, lu int32
	var et, rH, lv, lw, lx, cO, cP, a9, rI, hz, eu, hA, ly, lz, cQ, bV int32
	var bW, bX, bY, bZ, rJ, ev, lA, lB, lC, lD, rK, rL, lE, b0, lF, ew int32
	var b1, ex, ey, ez, eA, rM, eB, lG, lH, hB, rN, lI, lJ, hC, cR, lK int32
	var hD, lL, hE, lM, lN, lO, hF, lP, lQ, lR, lS, lT, lU, lV, rO, hG int32
	var rP, lW, lX, lY, lZ, l2, l3, E, hH, cS, aN, aO, hI, aA, eC, d int32
	var h, H, aB, i, aC, F, aD, rQ, rR, l4, l5, l6, hJ, ao, c, rS int32
	var rT, rU, l7, rV, rW, l8, l9, rX, rY, b2, cT, cU, rZ, ma, r0, r1 int32
	var r2, eD, r3, mb, eE, r4, mc, hK, r5, r6, r7, cV, r8, r9, sa, md int32
	var eF, eG, hL, f, sb, me, mf, mg, mh, eH, hM, hN, sc, mi, mj, mk int32
	var cW, ml, X, mm, hO, ba, bb, ap, bc, sd, hP, mn, se, eI, eJ, sf int32
	var mo, eK, eL, eM, sg, sh, si, bd, sj, sk, be, Y, sl, sm, sn, eN int32
	var so, sp, eO, sq, sr, ss, hQ, st, su, sv, sw, sx, mp, mq, mr, eP int32
	var sy, sz, cX, sA, sB, sC, hR, ms, sD, sE, mt, mu, hS, mv, mw, sF int32
	var hT, mx, my, mz, mA, mB, mC, eQ, mD, eR, bf, bg, sG, aE, b3, b4 int32
	var sH, mE, mF, mG, sI, mH, mI, mJ, eS, eT, mK, mL, mM, mN, mO, mP int32
	var mQ, hU, mR, mS, mT, mU, mV, mW, mX, aq, sJ, aF, g, hV, eU, eV int32
	var eW, eX, aP, sK, mY, mZ, eY, hW, m0, m1, hX, ab, eZ, hY, m2, sL int32
	var e0, sM, m3, m4, sN, m5, sO, sP, cY, cZ, e1, m6, m7, m8, m9, hZ int32
	var h0, h1, bh, bi, sQ, sR, na, sS, nb, e2, c0, bj, sT, nc, sU, sV int32
	var c1, b5, sW, nd, sX, sY, sZ, e3, s0, ne, c2, s1, s2, s3, c3, s4 int32
	var nf, ng, s5, h2, s6, h3, nh, s7, s8, s9, e4, ni, ta, tb, tc, h4 int32
	var td, nj, nk, te, e5, nl, tf, tg, th, h5, ti, tj, nm, nn, no, h6 int32
	var h7, c4, tk, tl, ar, e6, tm, h8, e7, e8, tn, np, to, nq, nr, h9 int32
	var ns, nt, bk, bl, bm, bn, bo, bp, bq, br, bs, tp, nu, c5, b6, b7 int32
	var c6, ac, b8, c7, ad, ae, tq, tr, nv, e9, ia, as, ts, nw, nx, ny int32
	var bt, c8, b9, ib, tt, tu, fa, tv, fb, tw, tx, fc, ca, ty, tz, fd int32
	var tA, tB, tC, ic, tD, tE, tF, tG, tH, nz, nA, nB, id, tI, tJ, fe int32
	var tK, tL, tM, tN, nC, ie, cb, ff, tO, nD, fg, nE, nF, nG, nH, nI int32
	var c9, cc, cd, ce, tP, fh, tQ, tR, fi, tS, tT, fj, tU, tV, tW, ig int32
	var tX, tY, tZ, t0, t1, nJ, nK, nL, ih, t2, t3, fk, t4, t5, nM, fl int32
	var t6, nN, nO, bu, nP, nQ, ii, nR, N, bv, bw, bx, by, bz, bA, bB int32
	var bC, bD, bE, t7, da, ij, db, t8, t9, nS, fm, at, fn, bF, cf, ua int32
	var ub, nT, uc, ud, dc, cg, ue, nU, uf, ug, uh, fo, ui, nV, ik, uj int32
	var uk, ul, ch, um, nW, un, nX, nY, nZ, il, im, uo, up, n0, n1, in int32
	var dd, de, df, dg, bG, dh, di, dj, dk, fp, dl, dm, dn, do, dp, dq int32
	var uq, n2, n3, io, ip, ur, iq, fq, ir, fr, is, it, iu, iv, iw, fs int32
	var ix, iy, iz, iA, iB, iC, iD, us, ft, fu, fv, fw, fx, iE, fy, fz int32
	var fA, fB, fC, fD, fE, fF, fG, fH, fI, ut, iF, iG, iH, iI, iJ, iK int32
	var iL, iM, iN, iO, fJ, iP, iQ, iR, iS, iT, iU, uu, n4, n5, dr, Z int32
	var ds, ci, aQ, V, bH, bI, bJ, S, af, aR, aS, I, aT, ag, aU, uv int32
	var n6, iV, dt, uw, n7, fK, aV, ux, uy, du, ah, uz, n8, uA, uB, uC int32
	var fL, uD, n9, iW, uE, uF, uG, uH, fM, uI, oa, ob, uJ, oc, uK, fN int32
	var uL, od, oe, uM, of, iX, uN, og, K, iY, iZ, i0, dv, uO, aG, i1 int32
	var oh, dw, oi, oj, cj, i2, i3, i4, uP, uQ, uR, uS, i5, uT, ok, ol int32
	var om, on, oo, op, oq, or, dx, fO, dy, dz, uU, i6, os, ot, ou, dA int32
	var aW, uV, ov, ow, uW, uX, uY, uZ, ck, dB, ox, bK, oy, oz, aa, u0 int32
	var u1, i7, oA, u2, u3, u4, fP, oB, u5, u6, u7, i8, u8, oC, oD, u9 int32
	var fQ, oE, va, vb, vc, i9, vd, ve, bL, ja, oF, oG, cl, oH, cm, vf int32
	var oI, oJ, oK, oL, oM, oN, fR, oO, jb, jc, oP, oQ, oR, oS, jd, oT int32
	var je, oU, vg, jf, oV, oW, oX, jg, oY, oZ, o0, o1, o2, o3, jh, fS int32
	var fT, fU, fV, fW, cn, vh, o4, o5, vi, o6, o7, o8, o9, pa, pb, vj int32
	var vk, dC, fX, ji, fY, jj, jk, jl, jm, jn, jo, jp, vl, vm, fZ, vn int32
	var vo, f0, vp, vq, vr, jq, vs, vt, vu, vv, vw, pc, pd, pe, vx, vy int32
	var f1, vz, vA, pf, vB, dD, pg, ph, f2, f3, f4, vC, vD, pi, f5, pj int32
	var pk, f6, f7, jr, vE, pl, pm, js, vF, pn, vG, po, pp, pq, pr, ps int32
	var vH, pt, jt, ju, f8, jv, vI, vJ, pu, dE, pv, pw, px, py, dF, dG int32
	var co, dH, vK, jw, jx, vL, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, vM, vN, vO, vP, vQ, vR, J, vS, vT int32
	var vU int32
	var jy, vV, vW, vX, pz, f9, pA, dI, pB, dJ, ga, gb, vY, pC, pD, pE int64
	var pF, jz, jA, jB, jC, jD, aX, e, gc, pG, dK, dL, dM, dN, pH, jE int64
	var gd, ge, cp, aY, pI, dO, dP, dQ, pJ, dR, gf, gg, pK, aZ, gh, cq int64
	var a0, pL, bM, vZ, pM, cr, cs, gi, gj, gk, pN, pO, T, a1, U, dS int64
	var gl, jF, v0, aH, pP, dT, pQ, pR, gm, gn, jG, v1, pS, pT, jH, dU int64
	var ct, bN, v2, dV, pU, gp, jI, pV, pW, pX, pY, gq, jJ, Q, gr, pZ int64
	var jK, gs, p0, a2, cu, p1, p2, jL, p3, p4, dW, p5, dX, cv, cw, bO int64
	var bP, bQ, ai, aj, ak, gt, gu, bR, gv, p6, a3, cx, p7, p8, dY, dZ int64
	var d0, jM, jN, jO, gw, gx, gy, jP, jQ, jR, al, a4, a5, d1, jS, jT int64
	var p9, gz, jU, v3, qa, qb, qc, d2, v4, qd, qe, cy, jV, v5, v6, cz int64
	var gA, v7, jW, qf, jX, cA, v8, jY, qg, qh, d3, qi, d4, jZ, d5, gB int64
	var d6, cB, d7, gC, d8, d9, j0, qj, qk, ea, eb, ql, qm, qn, v9, qo int64
	var wa, gD, gE, gF, wb, qp, qq, qr, gG, j1, j2, gH, qs, qt, wc, B int64
	var C, D int64
	_, _, _, _, _, _, _, _ = su, sw, tE, tG, tY, t0, vt, vv
	R = 0
	jy = 0
	qu = m.G1
	if qu == 2 {
		goto I
	}
	gI = l0
	gJ = l1
	j3 = R
	j4 = R
	gK = R
	j5 = R
	j6 = R
	j7 = R
	gL = R
	j8 = R
	j9 = R
	ka = R
	kb = R
	kc = R
	kd = R
	ke = R
	pz = jy
	f9 = jy
	pA = jy
J:
	qP = m.G1
	if qP == 2 {
		goto K
	}
	kf = R
L:
	qW = m.G1
	if qW == 0 {
		goto M
	}
	ks = j3
	kt = j4
	ku = gK
	kv = j7
	kw = gL
	kx = j8
	ky = j9
	kz = kd
	pE = pz
	pF = f9
N:
	gS = gI
	gT = gJ
	cC = ks
	kA = kt
	gU = ku
	gV = j5
	gW = j6
	gX = kv
	gY = kw
	gZ = kx
	g0 = ky
	g1 = kf
	g2 = ka
	g3 = kb
	g4 = kc
	g5 = kz
	g6 = ke
	jz = pE
	jA = pF
	jB = pA
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q1 = m.G1
	if q1 == 0 {
		goto P
	}
	kC = kA
	kD = gV
	kE = g4
Q:
	aI = gS
	au = gT
	g7 = cC
	kF = kC
	g8 = gU
	g9 = kD
	ha = gW
	L = gX
	hb = gY
	av = gZ
	aw = g0
	aJ = g1
	kG = g2
	hc = g3
	am = kE
	ax = g5
	hd = g6
	jC = jz
	jD = jA
	aX = jB
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q2 = m.G1
	if q2 == 0 {
		goto S
	}
	ee = kF
	W = kG
T:
	q4 = m.G1
	if q4 == 0 {
		goto U
	}
	kI = hb
	ay = hd
V:
	kJ = g7
	kK = ee
	he = g8
	ef = g9
	hf = ha
	an = kI
	hg = hc
	e = jC
	gc = jD
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q5 = m.G1
	if q5 == 0 {
		goto X
	}
	eg = kJ
	az = kK
Y:
	q7 = m.G1
	if q7 == 0 {
		goto Z
	}
	kS = eg
	kT = he
	kU = hf
	kV = hg
	pH = gc
aa:
	kW = kS
	bS = kT
	kX = ef
	kY = kU
	eh = kV
	jE = pH
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q8 = m.G1
	if q8 == 0 {
		goto ac
	}
	O = kW
	hm = kX
	ei = kY
ad:
	ra = m.G1
	if ra == 0 {
		goto ae
	}
	cF = hm
	ek = ei
	el = eh
	ge = jE
af:
	rc = m.G1
	if cF != 0 {
		goto ag
	}
	k5 = 1
ah:
	if k5 != 0 {
		goto ai
	}
aj:
	rg = m.G1
	if rg == 0 {
		goto ak
	}
	aK = cF
al:
	em = ek
	a6 = el
	cp = ge
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ri = m.G1
	if base.B2i32(ri == 0)|base.B2i32(aJ == 1) != 0 {
		goto am
	}
an:
	rk = m.G1
	if rk == 0 {
		goto ao
	}
	lb = em
	lc = a6
	pI = cp
ap:
	cG = aK
	cH = lb
	cI = lc
	dO = pI
c:
	ro = m.G1
	if ro == 0 {
		goto aq
	}
	ld = O
	le = cG
ar:
	ep = ld
	a7 = le
	cJ = cH
	cK = cI
	dP = dO
l:
	rq = m.G1
	if rq|a7 == 0 {
		goto as
	}
	lf = bS
at:
	rr = m.G1
	if rr == 0 {
		goto au
	}
	lm = ep
	hv = lf
	hw = a7
	bT = cJ
	aL = cK
	pK = dP
av:
	rt = m.G1
	if rt == 0 {
		goto aw
	}
	P = lm
	cN = az
	eq = hv
	bU = hw
	gh = pK
ax:
	rw = m.G1
	if cN != 0 {
		goto ay
	}
	lq = 1
az:
	if lq != 0 {
		goto aA
	}
aB:
	rA = m.G1
	if rA == 0 {
		goto aC
	}
	aM = cN
aD:
	er = eq
	a8 = bT
	cq = gh
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rC = m.G1
	if base.B2i32(rC == 0)|base.B2i32(aJ == 3) != 0 {
		goto aE
	}
aF:
	rE = m.G1
	if rE == 0 {
		goto aG
	}
	lw = er
	lx = a8
	pL = cq
aH:
	cO = aM
	cP = lw
	a9 = lx
	bM = pL
d:
	rI = m.G1
	if rI == 0 {
		goto aI
	}
	ly = cO
	lz = cP
	pM = e
aJ:
	cQ = P
	bV = ly
	bW = lz
	bX = bU
	bY = a9
	bZ = aL
	cr = pM
	cs = bM
e:
	rJ = m.G1
	if rJ == 0 {
		goto aK
	}
	lC = cQ
	lD = an
aL:
	rK = m.G1
	if rK == 0 {
		goto aM
	}
	lE = lC
aN:
	b0 = lE
	lF = bV
	ew = bW
	b1 = bX
	ex = bY
	ey = lD
	ez = bZ
	eA = ay
	gi = cr
	gj = cs
aO:
	rM = m.G1
	if rM == 0 {
		goto aP
	}
	lH = lF
	hB = am
aQ:
	rN = m.G1
	if rN == 0 {
		goto aR
	}
	lJ = lH
aS:
	hC = aI
	cR = au
	lK = b0
	hD = lJ
	lL = ew
	hE = b1
	lM = ex
	lN = L
	lO = ey
	hF = av
	lP = aw
	lQ = aJ
	lR = W
	lS = ez
	lT = hB
	lU = ax
	lV = eA
	gk = gi
	pN = gj
	pO = aX
aT:
	rO = m.G1
	if rO == 0 {
		goto aU
	}
	lX = hC
	lY = lP
	lZ = lS
	l2 = lU
aV:
	l3 = lX
	E = cR
	hH = lK
	cS = hD
	aN = lL
	aO = hE
	hI = lM
	aA = lN
	eC = lO
	d = hF
	h = lY
	H = lQ
	aB = lR
	i = lZ
	aC = lT
	F = l2
	aD = lV
	T = gk
	a1 = pN
	U = pO
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rQ = m.G1
	if rQ == 0 {
		goto aX
	}
	hJ = l3
	ao = hH
	c = hI
aY:
	rS = m.G1
	if rS == 0 {
		goto aZ
	}
	b2 = hJ
	cT = cS
	cU = eC
a0:
	rZ = m.G1
	if cT != 0 {
		goto a1
	}
	ma = 1
a2:
	if ma != 0 {
		goto a3
	}
	eE = cT
a4:
	r4 = m.G1
	if r4 == 0 {
		goto a5
	}
	hK = ao
	dS = a1
a6:
	r5 = m.G1
	if base.B2i32(r5 == 0)|base.B2i32(H == 5) != 0 {
		goto a7
	}
	cV = cU
a8:
	r8 = m.G1
	if r8 == 0 {
		goto a9
	}
	md = hK
ba:
	eF = b2
	eG = md
	hL = eE
	f = cV
	gl = dS
n:
	sb = m.G1
	if sb == 0 {
		goto bb
	}
	eH = eG
	hM = hL
	hN = aN
bc:
	sc = m.G1
	if sc == 0 {
		goto bd
	}
	mj = hM
	mk = aC
be:
	cW = eF
	ml = eH
	X = mj
	mm = hN
	hO = aO
	ba = aA
	bb = aB
	ap = mk
	bc = aD
	jF = gl
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sd = m.G1
	if sd == 0 {
		goto bg
	}
	eI = ml
	eJ = mm
bh:
	sf = m.G1
	if sf == 0 {
		goto bi
	}
	eK = eI
	eL = eJ
	eM = hO
	aH = jF
bj:
	sg = m.G1
	if base.B2i32(sg == 0)|base.B2i32(H == 6) != 0 {
		goto bk
	}
	bd = eM
bl:
	sj = m.G1
	if sj == 0 {
		goto bm
	}
	be = eK
	Y = eL
bn:
	sl = m.G1
	if sl == 0 {
		goto bo
	}
	eN = cW
bp:
	so = m.G1
	if so == 0 {
		goto bq
	}
	eO = eN
br:
	sq = m.G1
	if base.B2i32(sq == 0)|base.B2i32(H == 7) != 0 {
		goto bs
	}
	hQ = be
bt:
	st = m.G1
	if st == 0 {
		goto bu
	}
	mq = eO
bv:
	mr = mq
	eP = hQ
bw:
	sy = m.G1
	if sy == 0 {
		goto bx
	}
	cX = mr
by:
	sA = m.G1
	if base.B2i32(sA == 0)|base.B2i32(H == 8) != 0 {
		goto bz
	}
bA:
	sC = m.G1
	if sC == 0 {
		c5 = cX
		b6 = eP
		b7 = X
		c6 = Y
		ac = bd
		b8 = ba
		c7 = bb
		ad = ap
		ae = bc
		ai = T
		aj = aH
		ak = U
		goto f
	}
	hR = cX
	ms = eP
bB:
	sD = m.G1
	if sD == 0 {
		goto bC
	}
	mu = hR
	hS = ms
	mv = Y
	mw = bd
	pP = aH
bD:
	sF = m.G1
	if sF != 0 {
		goto bE
	}
	hT = *(*int32)(unsafe.Add(a, uint32(hS+36)))
	mx = *(*int32)(unsafe.Add(a, uint32(hT)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = mx
	my = *(*int32)(unsafe.Add(a, uint32(hT)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = my
	mz = hT
	mA = mx
	mB = my
	mC = 0
bF:
	eQ = mu
	mD = mz
	eR = mA
	bf = mB
	dT = pP
	bg = mC
bG:
	sG = m.G1
	if sG == 0 {
		goto bH
	}
	mL = mD
	mM = X
	mN = eR
	mO = bb
	mP = ap
	mQ = bc
bI:
	hU = eQ
	mR = mL
	mS = mM
	mT = mN
	mU = bf
	mV = bg
	mW = mO
	mX = mP
	aq = mQ
	pR = dT
bJ:
	sJ = m.G1
	if sJ == 0 {
		goto bK
	}
	aF = mU
	g = mV
bL:
	hV = hU
	eU = mR
	eV = mS
	eW = mT
	eX = mW
	aP = mX
	gm = T
	gn = pR
	jG = U
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sK = m.G1
	if sK == 0 {
		goto bM
	}
	hZ = hV
	h0 = eU
	h1 = eV
	bh = eW
	bi = eX
	gq = gm
	jJ = gn
	Q = jG
bN:
	sQ = m.G1
	if sQ == 0 {
		goto bO
	}
	e2 = hZ
	c0 = h0
	bj = h1
	jK = jJ
bP:
	sT = m.G1
	if sT == 0 {
		goto bQ
	}
	c1 = e2
	b5 = c0
	a2 = gq
	cu = jK
bR:
	sW = m.G1
	if c1 != 0 {
		goto bS
	}
	nd = 1
bT:
	if nd == 0 {
		c2 = c1
		goto p
	}
	sX = m.G1
	if base.B2i32(sX == 0)|base.B2i32(H == 9) != 0 {
		goto bU
	}
	e3 = c1
bV:
	s0 = m.G1
	if s0 == 0 {
		goto bW
	}
	c2 = e3
p:
	s1 = m.G1
	if base.B2i32(s1 == 0)|base.B2i32(H == 10) != 0 {
		goto bX
	}
	c3 = b5
bY:
	s4 = m.G1
	if s4 == 0 {
		goto bZ
	}
b0:
	nf = c2
	ng = c3
	p1 = a2
	p2 = cu
b1:
	s5 = m.G1
	if s5 == 0 {
		goto b2
	}
	nm = nf
	nn = bh
b3:
	no = nm
	h6 = ng
	h7 = bj
	c4 = nn
	cv = p1
	cw = p2
b4:
	tk = m.G1
	if tk == 0 {
		goto b5
	}
	bk = no
	bl = h6
	bm = h7
	bn = c4
	bo = aF
	bp = g
	bq = bi
	br = aP
	bs = aq
	bO = cv
	bP = cw
	bQ = Q
b:
	tp = m.G1
	if tp != 0 {
		goto b6
	}
	nu = 0
b7:
	c5 = bk
	b6 = bl
	b7 = bm
	c6 = bn
	ac = nu
	b8 = bp
	c7 = bq
	ad = br
	ae = bs
	ai = bO
	aj = bP
	ak = bQ
f:
	tq = m.G1
	if tq == 0 {
		goto b8
	}
	e9 = c5
	ia = c6
	as = c7
b9:
	ts = m.G1
	if ts == 0 {
		goto ca
	}
	nw = b6
	nx = b7
cb:
	ny = e9
	bt = nw
	c8 = nx
	b9 = ia
	ib = b8
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tt = m.G1
	if tt == 0 {
		goto cd
	}
	fa = ny
ce:
	tv = m.G1
	if tv == 0 {
		goto cf
	}
	fc = fa
	ca = ib
cg:
	ty = m.G1
	if ty == 0 {
		goto ch
	}
	fd = fc
ci:
	tA = m.G1
	if base.B2i32(tA == 0)|base.B2i32(H == 11) != 0 {
		goto cj
	}
	ic = b9
ck:
	tD = m.G1
	if tD == 0 {
		goto cl
	}
	nA = fd
cm:
	nB = nA
	id = ic
cn:
	tI = m.G1
	if tI == 0 {
		goto co
	}
	fe = nB
cp:
	tK = m.G1
	if base.B2i32(tK == 0)|base.B2i32(H == 12) != 0 {
		goto cq
	}
cr:
	tM = m.G1
	if tM == 0 {
		goto cs
	}
	nC = id
ct:
	ie = fe
	cb = nC
	ff = ca
q:
	tO = m.G1
	if tO == 0 {
		goto cu
	}
	nF = ie
	nG = bt
	nH = c8
cv:
	nI = nF
	c9 = nG
	cc = nH
	cd = cb
	ce = ff
cw:
	tP = m.G1
	if tP != 0 {
		goto cx
	}
	fh = base.B2i32(f == d+32)
cy:
	tQ = m.G1
	if tQ == 0 {
		goto cz
	}
	fi = fh
cA:
	tS = m.G1
	if tS == 0 {
		goto cB
	}
	fj = fi
cC:
	tU = m.G1
	if base.B2i32(tU == 0)|base.B2i32(H == 13) != 0 {
		goto cD
	}
	ig = c9
cE:
	tX = m.G1
	if tX == 0 {
		goto cF
	}
	nK = fj
cG:
	nL = nK
	ih = ig
cH:
	t2 = m.G1
	if t2 == 0 {
		goto cI
	}
	fk = nL
cJ:
	t4 = m.G1
	if base.B2i32(t4 == 0)|base.B2i32(H == 14) != 0 {
		goto cK
	}
cL:
	nM = fk
	fl = ih
cM:
	t6 = m.G1
	if t6 == 0 {
		goto cN
	}
	nO = nM
	bu = E
	nP = fl
	nQ = cc
	ii = cd
	nR = ac
	N = c
	bv = ce
	bw = f
	bx = d
	by = h
	bz = H
	bA = as
	bB = i
	bC = ad
	bD = F
	bE = ae
	gt = ai
	gu = aj
	bR = ak
cO:
	t7 = m.G1
	if t7 == 0 {
		goto cP
	}
	fm = nO
	at = nP
	fn = nQ
	bF = ii
	cf = nR
cQ:
	ua = m.G1
	if ua == 0 {
		goto cR
	}
	dc = fm
	cg = fn
	a3 = gt
	cx = gu
cS:
	ue = m.G1
	if dc != 0 {
		goto cT
	}
	nU = 1
cU:
	if nU != 0 {
		goto cV
	}
	ik = dc
cW:
	uj = m.G1
	if base.B2i32(uj == 0)|base.B2i32(bz == 16) != 0 {
		goto cX
	}
	ch = cg
cY:
	um = m.G1
	if um != 0 {
		goto cZ
	}
	nW = base.B2i32(ch == 0)
	if ch == 0 {
		iF = nW
		iG = bu
		iH = at
		iI = ch
		iJ = bF
		iK = cf
		iL = N
		iM = bv
		iN = bw
		iO = bx
		fJ = by
		iP = bz
		iQ = bA
		iR = bB
		iS = bC
		iT = bD
		iU = bE
		jP = a3
		jQ = cx
		jR = bR
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = ch
	*(*uint32)(unsafe.Add(a, uint32(N)+12)) = uint32(a3)
	un = *(*int32)(unsafe.Add(a, uint32(N)+8))
	nX = nW
	nY = un
c0:
	nZ = nX
	il = ch
	p7 = a3
	p8 = cx
	im = nY
c1:
	uo = m.G1
	if uo == 0 {
		goto c2
	}
	n1 = nZ
c3:
	in = n1
	dd = bu
	de = at
	df = il
	dg = bF
	bG = cf
	dh = N
	di = im
	dj = bw
	dk = bx
	fp = by
	dl = bz
	dm = bA
	dn = bB
	do = bC
	dp = bD
	dq = bE
	dY = p7
	dZ = p8
	d0 = bR
s:
	uq = m.G1
	if uq == 0 {
		goto c4
	}
	io = in
	ip = fp
c5:
	ur = m.G1
	if ur == 0 {
		dr = io
		Z = dd
		ds = de
		ci = df
		aQ = dg
		V = bG
		bH = dh
		bI = di
		bJ = dj
		S = dk
		af = ip
		aR = dl
		aS = dm
		I = dn
		aT = do
		ag = dp
		aU = dq
		al = dY
		a4 = dZ
		a5 = d0
		goto g
	}
	iq = io
	fq = dd
	ir = de
	fr = df
	is = dg
	it = bG
	iu = dh
	iv = di
	iw = dj
	fs = dk
	ix = ip
	iy = dl
	iz = dm
	iA = dn
	iB = do
	iC = dp
	iD = dq
	jM = dY
	jN = dZ
	jO = d0
t:
	us = m.G1
	if us == 0 {
		goto c6
	}
	ft = iq
	fu = fq
	fv = ir
	fw = fr
	fx = is
	iE = it
	fy = iu
	fz = iv
	fA = iw
	fB = fs
	fC = ix
	fD = iy
	fE = iz
	fF = iA
	fG = iB
	fH = iC
	fI = iD
	gw = jM
	gx = jN
	gy = jO
u:
	ut = m.G1
	if ut == 0 {
		goto c7
	}
	iF = ft
	iG = fu
	iH = fv
	iI = fw
	iJ = fx
	iK = iE
	iL = fy
	iM = fz
	iN = fA
	iO = fB
	fJ = fC
	iP = fD
	iQ = fE
	iR = fF
	iS = fG
	iT = fH
	iU = fI
	jP = gw
	jQ = gx
	jR = gy
r:
	uu = m.G1
	if uu == 0 {
		goto c8
	}
	n4 = iK
	n5 = fJ
c9:
	dr = iF
	Z = iG
	ds = iH
	ci = iI
	aQ = iJ
	V = n4
	bH = iL
	bI = iM
	bJ = iN
	S = iO
	af = n5
	aR = iP
	aS = iQ
	I = iR
	aT = iS
	ag = iT
	aU = iU
	al = jP
	a4 = jQ
	a5 = jR
g:
	uv = m.G1
	if uv == 0 {
		goto da
	}
	iV = dr
	dt = ds
db:
	uw = m.G1
	if uw == 0 {
		goto dc
	}
	fK = iV
	aV = ci
dd:
	ux = m.G1
	if ux == 0 {
		goto de
	}
	du = fK
	ah = dt
df:
	uz = m.G1
	if du != 0 {
		goto dg
	}
	n8 = 1
dh:
	if n8 != 0 {
		goto di
	}
	iW = du
dj:
	uE = m.G1
	if uE != 0 {
		goto dk
	}
	d1 = base.I64_extend_i32_u(ah)
dl:
	uF = m.G1
	if base.B2i32(uF == 0)|base.B2i32(aR == 18) != 0 {
		goto dm
	}
	fM = iW
dn:
	uI = m.G1
	if fM != 0 {
		goto do
	}
	oa = 1
dp:
	if oa == 0 {
		fN = fM
		jT = d1
		goto dq
	}
	ob = fM
	jS = d1
dr:
	uJ = m.G1
	if uJ == 0 {
		goto ds
	}
	fN = ob
	jT = jS
dq:
	uL = m.G1
	if uL == 0 {
		goto dt
	}
	of = fN
	iX = ah
	p9 = jT
du:
	uN = m.G1
	if uN == 0 {
		goto dv
	}
	og = of
dw:
	K = og
	iY = iX
	iZ = aV
	i0 = V
	dv = af
	gz = p9
v:
	uO = m.G1
	if uO == 0 {
		goto dx
	}
	dC = iY
	fX = iZ
	ji = aQ
	fY = i0
	jj = bH
	jk = bI
	jl = bJ
	jm = dv
	jn = aS
	jo = aT
	jp = aU
	gG = al
	j1 = gz
	j2 = a5
dy:
	vl = m.G1
	if vl == 0 {
		goto dz
	}
	fZ = fX
dA:
	vn = m.G1
	if vn == 0 {
		goto dB
	}
	f0 = fZ
dC:
	vp = m.G1
	if base.B2i32(vp == 0)|base.B2i32(aR == 19) != 0 {
		goto dD
	}
	jq = f0
dE:
	vs = m.G1
	if vs == 0 {
		goto dF
	}
	pd = jq
dG:
	pe = pd
dH:
	vx = m.G1
	if vx == 0 {
		goto dI
	}
	f1 = pe
dJ:
	vz = m.G1
	if base.B2i32(vz == 0)|base.B2i32(aR == 20) != 0 {
		goto dK
	}
dL:
	pf = f1
dM:
	vB = m.G1
	if vB == 0 {
		goto dN
	}
	pg = pf
	ph = fY
dO:
	f2 = dC
	f3 = pg
	f4 = ph
	gH = gG
i:
	vC = m.G1
	if vC == 0 {
		goto dP
	}
	pi = f2
dQ:
	f5 = Z
	pj = pi
	pk = f3
	f6 = f4
	f7 = S
	jr = I
	qs = gH
dR:
	vE = m.G1
	if vE == 0 {
		goto dS
	}
	po = f5
	pp = pk
	pq = f6
	pr = f7
	ps = jr
	qt = qs
dT:
	vH = m.G1
	if vH == 0 {
		goto dU
	}
	px = pp
	py = pq
dV:
	dF = po
	dG = px
	co = py
	dH = pr
h:
	vK = m.G1
	if vK == 0 {
		goto dW
	}
dX:
	jw = co
	jx = dH
w:
	vL = m.G1
	if vL == 0 {
		goto dY
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	qv = m.G2
	qw = m.G2
	qx = *(*int32)(unsafe.Add(a, uint32(qw)))
	*(*int32)(unsafe.Add(a, uint32(qv))) = qx - 88
	qy = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(qy)))
	qz = *(*int32)(unsafe.Add(a, uint32(G)))
	qA = *(*int32)(unsafe.Add(a, uint32(G)+8))
	qB = *(*int32)(unsafe.Add(a, uint32(G)+12))
	qC = *(*int32)(unsafe.Add(a, uint32(G)+16))
	qD = *(*int32)(unsafe.Add(a, uint32(G)+20))
	vV = *(*int64)(unsafe.Add(a, uint32(G)+24))
	qE = *(*int32)(unsafe.Add(a, uint32(G)+32))
	vW = *(*int64)(unsafe.Add(a, uint32(G)+36))
	qF = *(*int32)(unsafe.Add(a, uint32(G)+44))
	qG = *(*int32)(unsafe.Add(a, uint32(G)+48))
	qH = *(*int32)(unsafe.Add(a, uint32(G)+52))
	qI = *(*int32)(unsafe.Add(a, uint32(G)+56))
	qJ = *(*int32)(unsafe.Add(a, uint32(G)+60))
	qK = *(*int32)(unsafe.Add(a, uint32(G)+64))
	qL = *(*int32)(unsafe.Add(a, uint32(G)+68))
	qM = *(*int32)(unsafe.Add(a, uint32(G)+72))
	qN = *(*int32)(unsafe.Add(a, uint32(G)+76))
	vX = *(*int64)(unsafe.Add(a, uint32(G)+80))
	qO = *(*int32)(unsafe.Add(a, uint32(G)+4))
	gI = qz
	gJ = qO
	j3 = qA
	j4 = qB
	gK = qC
	j5 = qD
	j6 = qE
	j7 = qF
	gL = qG
	j8 = qH
	j9 = qI
	ka = qJ
	kb = qK
	kc = qL
	kd = qM
	ke = qN
	pz = vV
	f9 = vW
	pA = vX
	goto J
a:
	vM = m.G2
	vN = *(*int32)(unsafe.Add(a, uint32(vM)))
	*(*int32)(unsafe.Add(a, uint32(vN))) = A
	vO = m.G2
	vP = m.G2
	vQ = *(*int32)(unsafe.Add(a, uint32(vP)))
	*(*int32)(unsafe.Add(a, uint32(vO))) = vQ + 4
	vR = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(vR)))
	*(*int32)(unsafe.Add(a, uint32(J))) = j
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = p
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(J)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(J)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(J)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(J)+48)) = s
	*(*int32)(unsafe.Add(a, uint32(J)+52)) = t
	*(*int32)(unsafe.Add(a, uint32(J)+56)) = u
	*(*int32)(unsafe.Add(a, uint32(J)+60)) = v
	*(*int32)(unsafe.Add(a, uint32(J)+64)) = w
	*(*int32)(unsafe.Add(a, uint32(J)+68)) = x
	*(*int32)(unsafe.Add(a, uint32(J)+72)) = y
	*(*int32)(unsafe.Add(a, uint32(J)+76)) = z
	*(*int64)(unsafe.Add(a, uint32(J)+80)) = D
	vS = m.G2
	vT = m.G2
	vU = *(*int32)(unsafe.Add(a, uint32(vT)))
	*(*int32)(unsafe.Add(a, uint32(vS))) = vU + 88
	m.StepsLeft = b
	return 0
K:
	qQ = m.G2
	qR = m.G2
	qS = *(*int32)(unsafe.Add(a, uint32(qR)))
	*(*int32)(unsafe.Add(a, uint32(qQ))) = qS - 4
	qT = m.G2
	qU = *(*int32)(unsafe.Add(a, uint32(qT)))
	qV = *(*int32)(unsafe.Add(a, uint32(qU)))
	kf = qV
	goto L
M:
	qX = m.G0
	kg = qX - 224
	m.G0 = kg
	gM = *(*int32)(unsafe.Add(a, uint32(gI)+12))
	ec = *(*int32)(unsafe.Add(a, uint32(gJ)+32))
	gN = *(*int32)(unsafe.Add(a, uint32(ec)+12))
	qY = *(*int32)(unsafe.Add(a, uint32(gN)+40))
	kh = 0
	ki = base.B2i32(qY == kh)
	if ki == kh {
		goto dZ
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(gN)+36))
	vY = *(*int64)(unsafe.Add(a, uint32(qZ)))
	kp = ki
	kq = gK
	kr = gL
	pC = vY
	pD = f9
d0:
	q0 = *(*int32)(unsafe.Add(a, uint32(ec)+8))
	ks = q0
	kt = kp
	ku = kq
	kv = gM
	kw = kr
	kx = kg
	ky = ec
	kz = ec + 12
	pE = pC
	pF = pD
	goto N
dZ:
	gO = gN + 20
	gP = 0
	dI = 0
	pB = f9
d1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(gO)+16))
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(gQ)+16)))
	if kj != 0 {
		gR = gQ
		ed = gP
		ga = dI
		gb = pB
		goto x
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(gQ)))
	kk = 0
	kl = base.B2i32(gP == kk)
	if kl == kk {
		goto d2
	}
	kn = kl
d3:
	gR = kn
	ed = 1
	ga = dJ
	gb = dJ
x:
	ko = *(*int32)(unsafe.Add(a, uint32(gO)+20))
	if ko != 0 {
		gO = ko
		gP = ed
		dI = ga
		pB = gb
		goto d1
	}
	kp = gR
	kq = ed
	kr = kj
	pC = ga
	pD = gb
	goto d0
d2:
	km = base.B2i32(gM == base.B2i32(dJ < dI))
	if gM == base.B2i32(dJ < dI) {
		gR = km
		ed = 1
		ga = dI
		gb = dJ
		goto x
	}
	kn = km
	goto d3
P:
	kB = base.B2i32(cC <= 0)
	if cC <= 0 {
		hC = gS
		cR = gT
		lK = cC
		hD = kB
		lL = gU
		hE = gV
		lM = gW
		lN = gX
		lO = gY
		hF = gZ
		lP = g0
		lQ = g1
		lR = g2
		lS = g3
		lT = g4
		lU = g5
		lV = g6
		gk = jz
		pN = jA
		pO = jB
		goto aT
	}
	kC = kB
	kD = 1
	kE = 0
	goto Q
S:
	kH = *(*int32)(unsafe.Add(a, uint32(ax+am<<2)))
	q3 = *(*int32)(unsafe.Add(a, uint32(kH)+16))
	ee = base.B2i32(q3 <= 0)
	W = kH
	goto T
U:
	if ee != 0 {
		b0 = g7
		lF = ee
		ew = g8
		b1 = g9
		ex = ha
		ey = hb
		ez = hc
		eA = hd
		gi = jC
		gj = jD
		goto aO
	}
	kI = 0
	ay = W + 20
	goto V
X:
	kL = ay + an*24
	q6 = *(*int32)(unsafe.Add(a, uint32(kL)+20))
	eg = base.B2i32(q6 == 0)
	az = kL
	goto Y
Z:
	if eg != 0 {
		lm = eg
		hv = he
		hw = ef
		bT = hf
		aL = hg
		pK = gc
		goto av
	}
	hh = az
	hi = 0
	pG = gc
	dK = 0
d4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hj = *(*int32)(unsafe.Add(a, uint32(hh)+16))
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(hj)+16)))
	if hk != 0 {
		hl = hj
		cD = hi
		dM = pG
		dN = dK
		goto y
	}
	dL = *(*int64)(unsafe.Add(a, uint32(hj)))
	kM = 0
	kN = base.B2i32(hi == kM)
	if kN == kM {
		goto d5
	}
	kP = kN
d6:
	hl = kP
	cD = 1
	dM = dL
	dN = dL
y:
	kQ = *(*int32)(unsafe.Add(a, uint32(hh)+20))
	if kQ != 0 {
		hh = kQ
		hi = cD
		pG = dM
		dK = dN
		goto d4
	}
	kR = base.B2i32(e == dN)
	if e == dN {
		cQ = kR
		bV = az
		bW = hl
		bX = ef
		bY = cD
		bZ = hk
		cr = e
		cs = dM
		goto e
	}
	kS = kR
	kT = az
	kU = cD
	kV = hk
	pH = dM
	goto aa
d5:
	kO = base.B2i32(L == base.B2i32(dL < dK))
	if L == base.B2i32(dL < dK) {
		hl = kO
		cD = 1
		dM = dL
		dN = dK
		goto y
	}
	kP = kO
	goto d6
ac:
	kZ = *(*int32)(unsafe.Add(a, uint32(bS)+16))
	q9 = int32(*(*uint8)(unsafe.Add(a, uint32(kZ)+16)))
	O = kZ
	hm = 0
	ei = q9
	goto ad
ae:
	if ei != 0 {
		ep = O
		a7 = hm
		cJ = ei
		cK = eh
		dP = jE
		goto l
	}
	gd = *(*int64)(unsafe.Add(a, uint32(O)))
	k0 = base.B2i32(gd < e)
	k1 = 0
	if k0&base.B2i32(L == k1) == k1 {
		goto d7
	}
	k3 = k0
	k4 = eh
d8:
	rb = *(*int32)(unsafe.Add(a, uint32(O)+52))
	cF = rb
	ek = k3
	el = k4
	ge = gd
	goto af
d7:
	cE = 0
	ej = base.B2i32(e < gd)
	k2 = base.B2i32(ej&base.B2i32(L != cE) == cE)
	if ej&base.B2i32(L != cE) == cE {
		ep = O
		a7 = cE
		cJ = k2
		cK = ej
		dP = gd
		goto l
	}
	k3 = k2
	k4 = ej
	goto d8
ag:
	k5 = rc
	goto ah
ai:
	rd = m.G1
	k6 = 0
	if base.B2i32(rd == k6)|base.B2i32(aJ == k6) != 0 {
		goto d9
	}
ea:
	rf = m.G1
	if rf == 0 {
		cG = cF
		cH = ek
		cI = el
		dO = ge
		goto c
	}
	goto aj
d9:
	m.StepsLeft = b - 1
	Fn2886(m, O, e)
	a = m.M
	b = m.StepsLeft
	re = m.G1
	if re == 1 {
		j = aI
		k = au
		l = O
		n = az
		o = bS
		p = cF
		q = ek
		r = L
		s = an
		t = av
		u = aw
		v = W
		w = el
		x = am
		y = ax
		z = ay
		B = e
		C = ge
		D = aX
		A = 0
		goto a
	}
	goto ea
ak:
	rh = *(*int32)(unsafe.Add(a, uint32(O)+28))
	aK = rh
	goto al
am:
	hn = 1
	m.StepsLeft = b - 1
	Fn2887(m, aK, O, hn, e)
	a = m.M
	b = m.StepsLeft
	rj = m.G1
	if rj == hn {
		j = aI
		k = au
		l = O
		n = az
		o = bS
		p = aK
		q = em
		r = L
		s = an
		t = av
		u = aw
		v = W
		w = a6
		x = am
		y = ax
		z = ay
		B = e
		C = cp
		D = aX
		A = hn
		goto a
	}
	goto an
ao:
	k7 = *(*int32)(unsafe.Add(a, uint32(aK)+44))
	if k7 != 0 {
		cG = aK
		cH = k7
		cI = a6
		dO = cp
		goto c
	}
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(O)+16)))
	if k8 != 0 {
		cG = aK
		cH = k8
		cI = a6
		dO = cp
		goto c
	}
	rl = *(*int32)(unsafe.Add(a, uint32(O)+72))
	rm = int32(*(*uint16)(unsafe.Add(a, uint32(rl)+4)))
	aY = *(*int64)(unsafe.Add(a, uint32(rm*104+O)+168))
	en = *(*int32)(unsafe.Add(a, uint32(O)+56))
	if en == 0 {
		goto eb
	}
	eo = a6
ec:
	rn = base.B2i32(en == 0)
	if en == 0 {
		em = rn
		a6 = eo
		cp = aY
		goto k
	}
	la = base.B2i32(e < aY)
	if e < aY {
		em = la
		a6 = eo
		cp = aY
		goto k
	}
	lb = la
	lc = eo
	pI = aY
	goto ap
eb:
	k9 = base.B2i32(e <= aY)
	if e <= aY {
		cG = aK
		cH = en
		cI = k9
		dO = aY
		goto c
	}
	eo = k9
	goto ec
aq:
	ho = *(*int32)(unsafe.Add(a, uint32(O)+28))
	rp = *(*int32)(unsafe.Add(a, uint32(ho)+44))
	*(*int32)(unsafe.Add(a, uint32(ho)+44)) = 0
	ld = ho
	le = rp
	goto ar
as:
	hp = *(*int32)(unsafe.Add(a, uint32(bS)+20))
	if hp != 0 {
		kW = ep
		bS = hp
		kX = a7
		kY = cJ
		eh = cK
		jE = dP
		goto ab
	}
	lf = hp
	goto at
au:
	if a7 == 0 {
		goto ed
	}
	ll = a7
ee:
	*(*int64)(unsafe.Add(a, uint32(au)+4)) = 1
	jw = ll
	jx = av
	goto w
ed:
	hq = az
	hr = 0
	dQ = 0
	pJ = dP
ef:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hs = *(*int32)(unsafe.Add(a, uint32(hq)+16))
	rs = int32(*(*uint8)(unsafe.Add(a, uint32(hs)+16)))
	if rs != 0 {
		ht = hs
		cL = hr
		gf = dQ
		gg = pJ
		goto z
	}
	dR = *(*int64)(unsafe.Add(a, uint32(hs)))
	lg = 0
	lh = base.B2i32(hr == lg)
	if lh == lg {
		goto eg
	}
	lj = lh
eh:
	ht = lj
	cL = 1
	gf = dR
	gg = dR
z:
	hu = *(*int32)(unsafe.Add(a, uint32(hq)+20))
	if hu != 0 {
		hq = hu
		hr = cL
		dQ = gf
		pJ = gg
		goto ef
	}
	lk = 0
	if cL != 0 {
		cQ = ht
		bV = hu
		bW = cL
		bX = lk
		bY = cJ
		bZ = cK
		cr = gf
		cs = gg
		goto e
	}
	ll = lk
	goto ee
eg:
	li = base.B2i32(L == base.B2i32(dR < dQ))
	if L == base.B2i32(dR < dQ) {
		ht = li
		cL = 1
		gf = dQ
		gg = dR
		goto z
	}
	lj = li
	goto eh
aw:
	cM = *(*int32)(unsafe.Add(a, uint32(az)+16))
	aZ = *(*int64)(unsafe.Add(a, uint32(cM)))
	ru = base.B2i32(aZ == e)
	if aZ == e {
		cQ = cM
		bV = ru
		bW = hv
		bX = hw
		bY = bT
		bZ = aL
		cr = e
		cs = aZ
		goto e
	}
	hx = 0
	ln = base.B2i32(aZ < e)
	if ln&base.B2i32(L == hx) != 0 {
		lp = ln
		goto A
	}
	hy = base.B2i32(e < aZ)
	lo = hy & base.B2i32(L != 0)
	if lo != 0 {
		lp = hy
		goto A
	}
	cQ = cM
	bV = lo
	bW = hy
	bX = hx
	bY = bT
	bZ = aL
	cr = aZ
	cs = aZ
	goto e
A:
	rv = *(*int32)(unsafe.Add(a, uint32(cM)+52))
	P = cM
	cN = rv
	eq = lp
	bU = hx
	gh = aZ
	goto ax
ay:
	lq = rw
	goto az
aA:
	rx = m.G1
	if base.B2i32(rx == 0)|base.B2i32(aJ == 2) != 0 {
		goto ei
	}
ej:
	rz = m.G1
	if rz == 0 {
		cO = cN
		cP = eq
		a9 = bT
		bM = gh
		goto d
	}
	goto aB
ei:
	m.StepsLeft = b - 1
	Fn2886(m, P, e)
	a = m.M
	b = m.StepsLeft
	ry = m.G1
	if ry == 1 {
		j = aI
		k = au
		l = P
		n = cN
		o = eq
		p = bU
		q = bT
		r = L
		s = an
		t = av
		u = aw
		v = W
		w = aL
		x = am
		y = ax
		z = ay
		B = e
		C = gh
		D = aX
		A = 2
		goto a
	}
	goto ej
aC:
	rB = *(*int32)(unsafe.Add(a, uint32(P)+28))
	aM = rB
	goto aD
aE:
	lr = 1
	m.StepsLeft = b - 1
	Fn2887(m, aM, P, lr, e)
	a = m.M
	b = m.StepsLeft
	rD = m.G1
	if rD == lr {
		j = aI
		k = au
		l = P
		n = aM
		o = er
		p = bU
		q = a8
		r = L
		s = an
		t = av
		u = aw
		v = W
		w = aL
		x = am
		y = ax
		z = ay
		B = e
		C = cq
		D = aX
		A = 3
		goto a
	}
	goto aF
aG:
	ls = *(*int32)(unsafe.Add(a, uint32(aM)+44))
	if ls != 0 {
		cO = aM
		cP = ls
		a9 = a8
		bM = cq
		goto d
	}
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(P)+16)))
	if lt != 0 {
		cO = aM
		cP = lt
		a9 = a8
		bM = cq
		goto d
	}
	rF = *(*int32)(unsafe.Add(a, uint32(P)+72))
	rG = int32(*(*uint16)(unsafe.Add(a, uint32(rF)+4)))
	a0 = *(*int64)(unsafe.Add(a, uint32(rG*104+P)+168))
	es = *(*int32)(unsafe.Add(a, uint32(P)+56))
	if es == 0 {
		goto ek
	}
	et = a8
el:
	rH = base.B2i32(es == 0)
	if es == 0 {
		er = rH
		a8 = et
		cq = a0
		goto m
	}
	lv = base.B2i32(e < a0)
	if e < a0 {
		er = lv
		a8 = et
		cq = a0
		goto m
	}
	lw = lv
	lx = et
	pL = a0
	goto aH
ek:
	lu = base.B2i32(e <= a0)
	if e <= a0 {
		cO = aM
		cP = es
		a9 = lu
		bM = a0
		goto d
	}
	et = lu
	goto el
aI:
	hz = *(*int32)(unsafe.Add(a, uint32(P)+28))
	eu = *(*int32)(unsafe.Add(a, uint32(hz)+44))
	*(*int32)(unsafe.Add(a, uint32(hz)+44)) = 0
	if eu != 0 {
		iq = aI
		fq = au
		ir = P
		fr = eu
		is = hz
		it = bU
		iu = a9
		iv = L
		iw = an
		fs = av
		ix = aw
		iy = aJ
		iz = W
		iA = aL
		iB = am
		iC = ax
		iD = ay
		jM = e
		jN = bM
		jO = aX
		goto t
	}
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(P)+16)))
	if hA != 0 {
		iq = aI
		fq = au
		ir = P
		fr = eu
		is = hA
		it = bU
		iu = a9
		iv = L
		iw = an
		fs = av
		ix = aw
		iy = aJ
		iz = W
		iA = aL
		iB = am
		iC = ax
		iD = ay
		jM = e
		jN = bM
		jO = aX
		goto t
	}
	vZ = *(*int64)(unsafe.Add(a, uint32(P)))
	ly = eu
	lz = hA
	pM = vZ
	goto aJ
aK:
	ev = an + 1
	lA = *(*int32)(unsafe.Add(a, uint32(W)+16))
	lB = base.B2i32(ev < lA)
	if ev < lA {
		kJ = lB
		kK = bV
		he = bW
		ef = bX
		hf = bY
		an = ev
		hg = bZ
		e = cr
		gc = cs
		goto W
	}
	lC = lB
	lD = ev
	goto aL
aM:
	rL = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	lE = rL
	goto aN
aP:
	eB = am + 1
	lG = base.B2i32(eB < b0)
	if eB < b0 {
		g7 = b0
		kF = lG
		g8 = ew
		g9 = b1
		ha = ex
		hb = ey
		kG = W
		hc = ez
		am = eB
		hd = eA
		jC = gi
		jD = gj
		goto R
	}
	lH = lG
	hB = eB
	goto aQ
aR:
	lI = base.B2i32(b1 == 0)
	if b1 == 0 {
		gS = aI
		gT = au
		cC = b0
		kA = lI
		gU = ew
		gV = b1
		gW = ex
		gX = L
		gY = ey
		gZ = av
		g0 = aw
		g1 = aJ
		g2 = W
		g3 = ez
		g4 = hB
		g5 = ax
		g6 = eA
		jz = gi
		jA = gj
		jB = aX
		goto O
	}
	lJ = lI
	goto aS
aU:
	*(*int64)(unsafe.Add(a, uint32(cR)+24)) = gk
	hG = *(*int32)(unsafe.Add(a, uint32(cR)+32))
	rP = *(*int32)(unsafe.Add(a, uint32(hC)+4))
	lW = *(*int32)(unsafe.Add(a, uint32(rP)+68))
	if lW != 0 {
		po = cR
		pp = hD
		pq = hE
		pr = hF
		ps = hG
		qt = gk
		goto dT
	}
	lX = lW
	lY = 0
	lZ = hG
	l2 = hG + 12
	goto aV
aX:
	rR = *(*int32)(unsafe.Add(a, uint32(i)+8))
	l4 = base.B2i32(h < rR)
	if l4 != 0 {
		l5 = *(*int32)(unsafe.Add(a, uint32(F+h<<2)))
		l6 = *(*int32)(unsafe.Add(a, uint32(l5)+16))
		hJ = base.B2i32(1 < l6)
		ao = l6
		c = l5
		goto aY
	}
	dr = l4
	Z = E
	ds = hH
	ci = cS
	aQ = aN
	V = 0
	bH = hI
	bI = aA
	bJ = eC
	S = d
	af = h
	aR = H
	aS = aB
	I = i
	aT = aC
	ag = F
	aU = aD
	al = T
	a4 = a1
	a5 = U
	goto g
aZ:
	if hJ == 0 {
		goto em
	}
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	l9 = d + 32
	rX = base.B2i32(uint32(ao) < 5)
	if uint32(ao) < 5 {
		eF = l8
		eG = ao
		hL = rX
		f = l9
		gl = a1
		goto n
	}
	rY = *(*int32)(unsafe.Add(a, _consts[46]))
	b2 = l8
	cT = rY
	cU = l9
	goto a0
em:
	rT = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if rT != 0 {
		goto B
	}
	rU = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if rU != 0 {
		goto B
	}
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	rV = base.B2i32(l7 == 0)
	if l7 == 0 {
		nO = rV
		bu = E
		nP = ao
		nQ = cS
		ii = aN
		nR = aO
		N = c
		bv = aA
		bw = eC
		bx = d
		by = h
		bz = H
		bA = aB
		bB = i
		bC = aC
		bD = F
		bE = aD
		gt = T
		gu = a1
		bR = U
		goto cO
	}
B:
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	rW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	eF = rW
	eG = ao
	hL = cS
	f = d + 32
	gl = a1
	goto n
a1:
	ma = rZ
	goto a2
a3:
	r0 = m.G1
	if base.B2i32(r0 == 0)|base.B2i32(H == 4) != 0 {
		goto en
	}
	eD = cT
eo:
	r3 = m.G1
	if eD != 0 {
		goto ep
	}
	mb = 1
eq:
	if mb == 0 {
		ft = b2
		fu = E
		fv = ao
		fw = eD
		fx = aN
		iE = aO
		fy = c
		fz = aA
		fA = cU
		fB = d
		fC = h
		fD = H
		fE = aB
		fF = i
		fG = aC
		fH = F
		fI = aD
		gw = T
		gx = a1
		gy = U
		goto u
	}
	eE = eD
	goto a4
en:
	m.StepsLeft = b - 1
	r1 = Fn1661(m)
	a = m.M
	b = m.StepsLeft
	r2 = m.G1
	if r2 == 1 {
		j = b2
		k = E
		l = ao
		n = cT
		o = aN
		p = aO
		q = c
		r = aA
		s = cU
		t = d
		u = h
		v = aB
		w = i
		x = aC
		y = F
		z = aD
		B = T
		C = a1
		D = U
		A = 4
		goto a
	}
	eD = r1
	goto eo
ep:
	mb = r3
	goto eq
a5:
	mc = ao * 24
	hK = mc
	dS = base.I64_extend_i32_u(mc)
	goto a6
a7:
	m.StepsLeft = b - 1
	r6 = Fn1662(m, dS)
	a = m.M
	b = m.StepsLeft
	r7 = m.G1
	if r7 == 1 {
		j = b2
		k = E
		l = hK
		n = eE
		o = aN
		p = aO
		q = c
		r = aA
		s = cU
		t = d
		u = h
		v = aB
		w = i
		x = aC
		y = F
		z = aD
		B = T
		C = dS
		D = U
		A = 5
		goto a
	}
	cV = r6
	goto a8
a9:
	r9 = base.B2i32(cV == 0)
	if cV == 0 {
		ft = b2
		fu = E
		fv = r9
		fw = eE
		fx = aN
		iE = aO
		fy = c
		fz = aA
		fA = cV
		fB = d
		fC = h
		fD = H
		fE = aB
		fF = i
		fG = aC
		fH = F
		fI = aD
		gw = T
		gx = dS
		gy = U
		goto u
	}
	sa = *(*int32)(unsafe.Add(a, uint32(c)+16))
	md = sa
	goto ba
bb:
	me = eG * 24
	mf = 0
	mg = base.B2i32(me == mf)
	if mg == mf {
		goto er
	}
es:
	mh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eH = base.B2i32(mh <= 0)
	hM = mg
	hN = mh
	goto bc
er:
	base.MemoryFill(m, f, int32(0), me)
	goto es
bd:
	if eH != 0 {
		hU = eF
		mR = eH
		mS = hM
		mT = hN
		mU = aO
		mV = aA
		mW = aB
		mX = aC
		aq = aD
		pR = gl
		goto bJ
	}
	mi = 0
	mj = mi
	mk = mi
	goto be
bg:
	hP = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = hP
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = hP
	mn = X + c
	se = *(*int32)(unsafe.Add(a, uint32(mn+40)))
	eI = mn
	eJ = base.B2i32(se == hP)
	goto bh
bi:
	if eJ != 0 {
		mu = cW
		hS = eI
		mv = eJ
		mw = hO
		pP = jF
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	mo = 20
	v0 = *(*int64)(unsafe.Add(a, uint32(E)+24))
	eK = eI + mo
	eL = d + 16
	eM = d + mo
	aH = v0
	goto bj
bk:
	m.StepsLeft = b - 1
	sh = Fn2814(m, eK, aH, d, eL, eM)
	a = m.M
	b = m.StepsLeft
	si = m.G1
	if si == 1 {
		j = cW
		k = E
		l = eK
		n = X
		o = eL
		p = eM
		q = c
		r = ba
		s = f
		t = d
		u = h
		v = bb
		w = i
		x = ap
		y = F
		z = bc
		B = T
		C = aH
		D = U
		A = 6
		goto a
	}
	bd = sh
	goto bl
bm:
	sk = *(*int32)(unsafe.Add(a, uint32(d)+16))
	be = base.B2i32(bd == 0)
	Y = sk
	goto bn
bo:
	if be != 0 {
		hR = cW
		ms = be
		goto bB
	}
	sm = base.B2i32(Y == 0)
	if Y == 0 {
		c5 = sm
		b6 = be
		b7 = X
		c6 = Y
		ac = bd
		b8 = ba
		c7 = bb
		ad = ap
		ae = bc
		ai = T
		aj = aH
		ak = U
		goto f
	}
	sn = *(*int32)(unsafe.Add(a, _consts[41]))
	eN = base.B2i32(sn == 0)
	goto bp
bq:
	if eN != 0 {
		mr = eN
		eP = be
		goto bw
	}
	sp = *(*int32)(unsafe.Add(a, _consts[42]))
	eO = sp
	goto br
bs:
	m.StepsLeft = b - 1
	sr = m.T0[eO].(func(*base.Module, int32) int32)(m, Y)
	a = m.M
	b = m.StepsLeft
	ss = m.G1
	if ss == 1 {
		j = eO
		k = E
		l = be
		n = X
		o = Y
		p = bd
		q = c
		r = ba
		s = f
		t = d
		u = h
		v = bb
		w = i
		x = ap
		y = F
		z = bc
		B = T
		C = aH
		D = U
		A = 7
		goto a
	}
	hQ = sr
	goto bt
bu:
	su = 18705640
	sv = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, _consts[43])) = sv - hQ
	sw = 18705676
	sx = *(*int32)(unsafe.Add(a, _consts[44]))
	mp = sx - 1
	*(*int32)(unsafe.Add(a, _consts[44])) = mp
	mq = mp
	goto bv
bx:
	sz = *(*int32)(unsafe.Add(a, _consts[45]))
	cX = sz
	goto by
bz:
	m.StepsLeft = b - 1
	m.T0[cX].(func(*base.Module, int32))(m, Y)
	a = m.M
	b = m.StepsLeft
	sB = m.G1
	if sB == 1 {
		j = cX
		k = E
		l = eP
		n = X
		o = Y
		p = bd
		q = c
		r = ba
		s = f
		t = d
		u = h
		v = bb
		w = i
		x = ap
		y = F
		z = bc
		B = T
		C = aH
		D = U
		A = 8
		goto a
	}
	goto bA
bC:
	sE = *(*int32)(unsafe.Add(a, uint32(d)+20))
	mt = *(*int32)(unsafe.Add(a, uint32(d)))
	eQ = hR
	mD = mt
	eR = Y
	bf = sE
	dT = aH
	bg = base.B2i32(Y == mt)
	goto bG
bE:
	mz = hS
	mA = mv
	mB = mw
	mC = ba
	goto bF
bH:
	aE = X + f
	*(*int32)(unsafe.Add(a, uint32(aE))) = eR
	b3 = aE + 16
	pQ = 0
	*(*int64)(unsafe.Add(a, uint32(b3))) = pQ
	b4 = aE + 8
	*(*int64)(unsafe.Add(a, uint32(b4))) = pQ
	*(*int32)(unsafe.Add(a, uint32(aE+4))) = bf
	m.StepsLeft = b - 1
	sH = Fn2901(m, eR, bf, b4, b3)
	a = m.M
	b = m.StepsLeft
	mE = 0
	mF = base.B2i32(sH == mE)
	if mF == mE {
		goto et
	}
	mH = aE + 12
	*(*uint8)(unsafe.Add(a, uint32(mH))) = uint8(bg)
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(aE+13))))
	if mI != 0 {
		bk = eQ
		bl = mI
		bm = X
		bn = mH
		bo = bf
		bp = bg
		bq = b3
		br = ap
		bs = b4
		bO = T
		bP = dT
		bQ = U
		goto b
	}
	mJ = X + 24
	eS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eT = ap + 1
	mK = base.B2i32(eT < eS)
	if eT < eS {
		cW = eQ
		ml = mK
		X = mJ
		mm = eS
		hO = bf
		ba = bg
		bb = b3
		ap = eT
		bc = b4
		jF = dT
		goto bf
	}
	mL = mK
	mM = mJ
	mN = eS
	mO = b3
	mP = eT
	mQ = b4
	goto bI
et:
	*(*uint8)(unsafe.Add(a, uint32(aE+12))) = uint8(bg)
	mG = aE + 13
	sI = 1
	*(*uint8)(unsafe.Add(a, uint32(mG))) = uint8(sI)
	bk = mG
	bl = aE
	bm = X
	bn = mF
	bo = bf
	bp = bg
	bq = b3
	br = ap
	bs = b4
	bO = T
	bP = dT
	bQ = U
	goto b
bK:
	aF = hU & 255
	g = c + 4
	goto bL
bM:
	v1 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	mY = eU
	mZ = eV
	eY = eW
	hW = eX
	pS = gm
	pT = gn
	jH = v1
eu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < eY {
		goto ev
	}
	m6 = mY
	m7 = mZ
	m8 = eY
	m9 = hW
	pW = pS
	pX = pT
	pY = jH
ew:
	hZ = base.B2i32(aF == 0)
	h0 = m6
	h1 = m7
	bh = m8
	bi = m9
	gq = pW
	jJ = pX
	Q = pY
	goto bN
ev:
	m0 = 1
	m1 = eY
	hX = hW
	dU = 0
	ct = jH
ex:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = dU + ct
	ab = f + base.I32_wrap_i64(dU)*24
	v2 = *(*int64)(unsafe.Add(a, uint32(ab)+16))
	if bN != v2 {
		goto ey
	}
	cY = m0
	cZ = m1
	e1 = hX
	gp = ct
ez:
	jI = base.I64_extend_i32_s(cZ)
	pV = dU + 1
	if pV < jI {
		m0 = cY
		m1 = cZ
		hX = e1
		dU = pV
		ct = gp
		goto ex
	}
	if cY == 0 {
		mY = ab
		mZ = cY
		eY = cZ
		hW = e1
		pS = bN
		pT = jI
		jH = gp
		goto eu
	}
	m6 = ab
	m7 = cY
	m8 = cZ
	m9 = e1
	pW = bN
	pX = jI
	pY = gp
	goto ew
ey:
	eZ = ab + 16
	hY = ab + 8
	m2 = hX
eA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dV = *(*int64)(unsafe.Add(a, uint32(eZ)))
	if bN <= dV {
		goto eB
	}
	sL = *(*int32)(unsafe.Add(a, uint32(ab)))
	e0 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	m.StepsLeft = b - 1
	sM = Fn2901(m, sL, e0, hY, eZ)
	a = m.M
	b = m.StepsLeft
	m3 = 0
	m4 = base.B2i32(sM == m3)
	if m4 == m3 {
		goto eC
	}
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+13)))
	sO = base.B2i32(m5 == 0)
	if m5 == 0 {
		m2 = e0
		goto eA
	}
	bk = sO
	bl = ab
	bm = eZ
	bn = hY
	bo = aF
	bp = g
	bq = e0
	br = aP
	bs = aq
	bO = bN
	bP = dV
	bQ = ct
	goto b
eB:
	if bN < dV {
		goto eD
	}
	pU = ct
eE:
	sP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cY = 0
	cZ = sP
	e1 = m2
	gp = pU
	goto ez
eC:
	sN = 1
	*(*uint8)(unsafe.Add(a, uint32(ab)+13)) = uint8(sN)
	bk = m4
	bl = ab
	bm = eZ
	bn = hY
	bo = aF
	bp = g
	bq = e0
	br = aP
	bs = aq
	bO = bN
	bP = dV
	bQ = ct
	goto b
eD:
	pU = dV - dU
	goto eE
bO:
	if hZ == 0 {
		goto eF
	}
	pZ = jJ
eG:
	na = *(*int32)(unsafe.Add(a, uint32(c)+12))
	sS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	nb = sS + 15
	e2 = base.B2i32(uint32(nb) <= uint32(na))
	c0 = na
	bj = nb
	jK = pZ
	goto bP
eF:
	gr = Q & 2147483647
	sR = base.B2i32(gr != 0)
	if gr != 0 {
		no = sR
		h6 = h0
		h7 = h1
		c4 = bh
		cv = gq
		cw = gr
		goto b4
	}
	pZ = gr
	goto eG
bQ:
	if e2 != 0 {
		nf = e2
		ng = c0
		p1 = gq
		p2 = jK
		goto b1
	}
	if c0 != 0 {
		goto eH
	}
	nc = 64
eI:
	gs = base.I64_extend_i32_s(nc)
eJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p0 = gs << 1
	if uint64(gs) < uint64(base.I64_extend_i32_u(bj)) {
		gs = p0
		goto eJ
	}
	sU = *(*int32)(unsafe.Add(a, uint32(g)))
	sV = *(*int32)(unsafe.Add(a, _consts[46]))
	c1 = sV
	b5 = sU
	a2 = gs
	cu = p0
	goto bR
eH:
	nc = c0
	goto eI
bS:
	nd = sW
	goto bT
bU:
	m.StepsLeft = b - 1
	sY = Fn1661(m)
	a = m.M
	b = m.StepsLeft
	sZ = m.G1
	if sZ == 1 {
		j = c1
		k = E
		l = b5
		n = bj
		o = bh
		p = aF
		q = c
		r = g
		s = f
		t = d
		u = h
		v = bi
		w = i
		x = aP
		y = F
		z = aq
		B = a2
		C = cu
		D = Q
		A = 9
		goto a
	}
	e3 = sY
	goto bV
bW:
	ne = base.B2i32(e3 == 0)
	if e3 == 0 {
		c2 = ne
		goto p
	}
	c5 = ne
	b6 = b5
	b7 = bj
	c6 = bh
	ac = 7
	b8 = g
	c7 = bi
	ad = aP
	ae = aq
	ai = a2
	aj = cu
	ak = Q
	goto f
bX:
	m.StepsLeft = b - 1
	s2 = Fn1665(m, b5, a2)
	a = m.M
	b = m.StepsLeft
	s3 = m.G1
	if s3 == 1 {
		j = c2
		k = E
		l = b5
		n = bj
		o = bh
		p = aF
		q = c
		r = g
		s = f
		t = d
		u = h
		v = bi
		w = i
		x = aP
		y = F
		z = aq
		B = a2
		C = cu
		D = Q
		A = 10
		goto a
	}
	c3 = s2
	goto bY
bZ:
	if c3 != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = c3
		*(*uint32)(unsafe.Add(a, uint32(c)+12)) = uint32(a2)
		goto b0
	}
	c5 = c2
	b6 = c3
	b7 = bj
	c6 = bh
	ac = 7
	b8 = g
	c7 = bi
	ad = aP
	ae = aq
	ai = a2
	aj = cu
	ak = Q
	goto f
b2:
	h2 = d + 24
	jL = *(*int64)(unsafe.Add(a, uint32(h2)))
	if jL <= Q {
		goto eK
	}
eL:
	tj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	nm = h2
	nn = tj
	goto b3
eK:
	p3 = 9223372032559808512
	p4 = Q & p3
	if p4 == jL&p3 {
		goto eM
	}
	h3 = 1
	nh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = nh + h3
	s7 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*uint8)(unsafe.Add(a, uint32(nh+s7))) = uint8(h3)
	s8 = *(*int32)(unsafe.Add(a, uint32(g)))
	s9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e4 = s8 + s9
	dW = Q >> 32
	if uint64(dW) <= 127 {
		goto eN
	}
	if uint64(dW) <= 16383 {
		goto eO
	}
	m.StepsLeft = b - 1
	tc = Fn2073(m, e4, dW)
	a = m.M
	b = m.StepsLeft
	h4 = tc
C:
	td = *(*int32)(unsafe.Add(a, uint32(g)+4))
	nj = td + h4
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = nj
	nk = nj
	p5 = p4
eP:
	te = *(*int32)(unsafe.Add(a, uint32(g)))
	e5 = te + nk
	dX = Q - p5 + 2
	if uint64(dX) <= 127 {
		goto eQ
	}
	if uint64(dX) <= 16383 {
		goto eR
	}
	m.StepsLeft = b - 1
	th = Fn2073(m, e5, dX)
	a = m.M
	b = m.StepsLeft
	h5 = th
D:
	*(*int64)(unsafe.Add(a, uint32(h2))) = Q
	ti = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ti + h5
	goto eL
eM:
	s6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	nk = s6
	p5 = jL
	goto eP
eN:
	*(*uint8)(unsafe.Add(a, uint32(e4))) = uint8(dW)
	h4 = h3
	goto C
eO:
	ni = base.I32_wrap_i64(dW)
	ta = ni & 127
	*(*uint8)(unsafe.Add(a, uint32(e4)+1)) = uint8(ta)
	tb = int32(uint32(ni)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(e4))) = uint8(tb)
	h4 = 2
	goto C
eQ:
	*(*uint8)(unsafe.Add(a, uint32(e5))) = uint8(dX)
	h5 = 1
	goto D
eR:
	nl = base.I32_wrap_i64(dX)
	tf = nl & 127
	*(*uint8)(unsafe.Add(a, uint32(e5)+1)) = uint8(tf)
	tg = int32(uint32(nl)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(e5))) = uint8(tg)
	h5 = 2
	goto D
b5:
	tl = base.B2i32(c4 <= 0)
	if c4 <= 0 {
		hV = tl
		eU = h6
		eV = h7
		eW = c4
		eX = bi
		gm = cv
		gn = cw
		jG = Q
		goto o
	}
	ar = f
	e6 = 0
eS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tm = *(*int32)(unsafe.Add(a, uint32(ar)))
	h8 = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	e7 = ar + 8
	e8 = ar + 16
	m.StepsLeft = b - 1
	tn = Fn2901(m, tm, h8, e7, e8)
	a = m.M
	b = m.StepsLeft
	if tn != 0 {
		goto eT
	}
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(ar+13))))
	if nq != 0 {
		bk = nq
		bl = ar
		bm = e6
		bn = h8
		bo = aF
		bp = g
		bq = e7
		br = e8
		bs = aq
		bO = cv
		bP = cw
		bQ = Q
		goto b
	}
	nr = ar + 24
	h9 = e6 + 1
	ns = *(*int32)(unsafe.Add(a, uint32(c)+16))
	nt = base.B2i32(ns <= h9)
	if nt == 0 {
		ar = nr
		e6 = h9
		goto eS
	}
	hV = nt
	eU = nr
	eV = h9
	eW = ns
	eX = e7
	aP = e8
	gm = cv
	gn = cw
	jG = Q
	goto o
eT:
	np = ar + 13
	to = 1
	*(*uint8)(unsafe.Add(a, uint32(np))) = uint8(to)
	bk = np
	bl = ar
	bm = e6
	bn = h8
	bo = aF
	bp = g
	bq = e7
	br = e8
	bs = aq
	bO = cv
	bP = cw
	bQ = Q
	goto b
b6:
	nu = bo
	goto b7
b8:
	tr = *(*int32)(unsafe.Add(a, uint32(c)+8))
	nv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e9 = base.B2i32(nv <= 0)
	ia = nv
	as = tr
	goto b9
ca:
	if e9 != 0 {
		nI = e9
		c9 = b6
		cc = b7
		cd = ia
		ce = b8
		goto cw
	}
	nw = f
	nx = 0
	goto cb
cd:
	tu = int32(*(*uint8)(unsafe.Add(a, uint32(bt+12))))
	fa = base.B2i32(tu == 0)
	goto ce
cf:
	if fa != 0 {
		ie = fa
		cb = b9
		ff = ib
		goto q
	}
	fb = *(*int32)(unsafe.Add(a, uint32(bt)))
	tw = base.B2i32(fb == 0)
	if fb == 0 {
		ie = tw
		cb = b9
		ff = fb
		goto q
	}
	tx = *(*int32)(unsafe.Add(a, _consts[41]))
	fc = base.B2i32(tx == 0)
	ca = fb
	goto cg
ch:
	if fc != 0 {
		nB = fc
		id = b9
		goto cn
	}
	tz = *(*int32)(unsafe.Add(a, _consts[42]))
	fd = tz
	goto ci
cj:
	m.StepsLeft = b - 1
	tB = m.T0[fd].(func(*base.Module, int32) int32)(m, ca)
	a = m.M
	b = m.StepsLeft
	tC = m.G1
	if tC == 1 {
		j = fd
		k = E
		l = bt
		n = c8
		o = b9
		p = ac
		q = c
		r = ca
		s = f
		t = d
		u = h
		v = as
		w = i
		x = ad
		y = F
		z = ae
		B = ai
		C = aj
		D = ak
		A = 11
		goto a
	}
	ic = tB
	goto ck
cl:
	tE = 18705640
	tF = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, _consts[43])) = tF - ic
	tG = 18705676
	tH = *(*int32)(unsafe.Add(a, _consts[44]))
	nz = tH - 1
	*(*int32)(unsafe.Add(a, _consts[44])) = nz
	nA = nz
	goto cm
co:
	tJ = *(*int32)(unsafe.Add(a, _consts[45]))
	fe = tJ
	goto cp
cq:
	m.StepsLeft = b - 1
	m.T0[fe].(func(*base.Module, int32))(m, ca)
	a = m.M
	b = m.StepsLeft
	tL = m.G1
	if tL == 1 {
		j = fe
		k = E
		l = bt
		n = c8
		o = id
		p = ac
		q = c
		r = ca
		s = f
		t = d
		u = h
		v = as
		w = i
		x = ad
		y = F
		z = ae
		B = ai
		C = aj
		D = ak
		A = 12
		goto a
	}
	goto cr
cs:
	tN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	nC = tN
	goto ct
cu:
	nD = bt + 24
	fg = c8 + 1
	nE = base.B2i32(fg < cb)
	if fg < cb {
		ny = nE
		bt = nD
		c8 = fg
		b9 = cb
		ib = ff
		goto cc
	}
	nF = nE
	nG = nD
	nH = fg
	goto cv
cx:
	fh = nI
	goto cy
cz:
	if fh != 0 {
		nM = fh
		fl = c9
		goto cM
	}
	tR = *(*int32)(unsafe.Add(a, _consts[41]))
	fi = base.B2i32(tR == 0)
	goto cA
cB:
	if fi != 0 {
		nL = fi
		ih = c9
		goto cH
	}
	tT = *(*int32)(unsafe.Add(a, _consts[42]))
	fj = tT
	goto cC
cD:
	m.StepsLeft = b - 1
	tV = m.T0[fj].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	tW = m.G1
	if tW == 1 {
		j = fj
		k = E
		l = c9
		n = cc
		o = cd
		p = ac
		q = c
		r = ce
		s = f
		t = d
		u = h
		v = as
		w = i
		x = ad
		y = F
		z = ae
		B = ai
		C = aj
		D = ak
		A = 13
		goto a
	}
	ig = tV
	goto cE
cF:
	tY = 18705640
	tZ = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, _consts[43])) = tZ - ig
	t0 = 18705676
	t1 = *(*int32)(unsafe.Add(a, _consts[44]))
	nJ = t1 - 1
	*(*int32)(unsafe.Add(a, _consts[44])) = nJ
	nK = nJ
	goto cG
cI:
	t3 = *(*int32)(unsafe.Add(a, _consts[45]))
	fk = t3
	goto cJ
cK:
	m.StepsLeft = b - 1
	m.T0[fk].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	t5 = m.G1
	if t5 == 1 {
		j = fk
		k = E
		l = ih
		n = cc
		o = cd
		p = ac
		q = c
		r = ce
		s = f
		t = d
		u = h
		v = as
		w = i
		x = ad
		y = F
		z = ae
		B = ai
		C = aj
		D = ak
		A = 14
		goto a
	}
	goto cL
cN:
	nN = base.B2i32(0 < as)
	if 0 < as {
		in = nN
		dd = E
		de = fl
		df = cc
		dg = cd
		bG = ac
		dh = c
		di = ce
		dj = f
		dk = d
		fp = h
		dl = H
		dm = as
		dn = i
		do = ad
		dp = F
		dq = ae
		dY = ai
		dZ = aj
		d0 = ak
		goto s
	}
	dr = nN
	Z = E
	ds = fl
	ci = cc
	aQ = cd
	V = ac
	bH = c
	bI = ce
	bJ = f
	S = d
	af = h
	aR = H
	aS = as
	I = i
	aT = ad
	ag = F
	aU = ae
	al = ai
	a4 = aj
	a5 = ak
	goto g
cP:
	da = 0
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = da
	ij = *(*int32)(unsafe.Add(a, uint32(N)+36))
	db = *(*int32)(unsafe.Add(a, uint32(ij)+12))
	t8 = base.B2i32(db == da)
	if db == da {
		in = t8
		dd = bu
		de = db
		df = ij
		dg = ii
		bG = da
		dh = N
		di = bv
		dj = bw
		dk = bx
		fp = by
		dl = bz
		dm = bA
		dn = bB
		do = bC
		dp = bD
		dq = bE
		dY = gt
		dZ = gu
		d0 = bR
		goto s
	}
	t9 = *(*int32)(unsafe.Add(a, uint32(ij)+8))
	nS = *(*int32)(unsafe.Add(a, uint32(N)+12))
	fm = base.B2i32(uint32(nS) < uint32(db))
	at = db
	fn = nS
	bF = t9
	cf = da
	goto cQ
cR:
	if fm == 0 {
		goto eU
	}
	if fn != 0 {
		goto eV
	}
	nT = 64
eW:
	gv = base.I64_extend_i32_s(nT)
eX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p6 = gv << 1
	if uint64(gv) < uint64(base.I64_extend_i32_u(at)) {
		gv = p6
		goto eX
	}
	uc = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ud = *(*int32)(unsafe.Add(a, _consts[46]))
	dc = ud
	cg = uc
	a3 = gv
	cx = p6
	goto cS
eU:
	ub = *(*int32)(unsafe.Add(a, uint32(N)+4))
	nZ = fm
	il = ub
	p7 = gt
	p8 = gu
	im = 0
	goto c1
eV:
	nT = fn
	goto eW
cT:
	nU = ue
	goto cU
cV:
	uf = m.G1
	if base.B2i32(uf == 0)|base.B2i32(bz == 15) != 0 {
		goto eY
	}
	fo = dc
eZ:
	ui = m.G1
	if fo != 0 {
		goto e0
	}
	nV = 1
e1:
	if nV == 0 {
		iF = fo
		iG = bu
		iH = at
		iI = cg
		iJ = bF
		iK = cf
		iL = N
		iM = bv
		iN = bw
		iO = bx
		fJ = by
		iP = bz
		iQ = bA
		iR = bB
		iS = bC
		iT = bD
		iU = bE
		jP = a3
		jQ = cx
		jR = bR
		goto r
	}
	ik = fo
	goto cW
eY:
	m.StepsLeft = b - 1
	ug = Fn1661(m)
	a = m.M
	b = m.StepsLeft
	uh = m.G1
	if uh == 1 {
		j = dc
		k = bu
		l = at
		n = cg
		o = bF
		p = cf
		q = N
		r = bv
		s = bw
		t = bx
		u = by
		v = bA
		w = bB
		x = bC
		y = bD
		z = bE
		B = a3
		C = cx
		D = bR
		A = 15
		goto a
	}
	fo = ug
	goto eZ
e0:
	nV = ui
	goto e1
cX:
	m.StepsLeft = b - 1
	uk = Fn1665(m, cg, a3)
	a = m.M
	b = m.StepsLeft
	ul = m.G1
	if ul == 1 {
		j = ik
		k = bu
		l = at
		n = cg
		o = bF
		p = cf
		q = N
		r = bv
		s = bw
		t = bx
		u = by
		v = bA
		w = bB
		x = bC
		y = bD
		z = bE
		B = a3
		C = cx
		D = bR
		A = 16
		goto a
	}
	ch = uk
	goto cY
cZ:
	nX = ik
	nY = bv
	goto c0
c2:
	if at != 0 {
		goto e2
	}
e3:
	up = *(*int32)(unsafe.Add(a, uint32(N)+8))
	n0 = at + up
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = n0
	n1 = n0
	goto c3
e2:
	base.MemoryCopy(m, il+im, bF, at)
	goto e3
c4:
	n2 = fp + 1
	n3 = base.B2i32(bG == 0)
	if bG == 0 {
		l3 = n3
		E = dd
		hH = de
		cS = df
		aN = dg
		aO = bG
		hI = dh
		aA = di
		eC = dj
		d = dk
		h = n2
		H = dl
		aB = dm
		i = dn
		aC = do
		F = dp
		aD = dq
		T = dY
		a1 = dZ
		U = d0
		goto aW
	}
	io = n3
	ip = n2
	goto c5
c6:
	*(*int32)(unsafe.Add(a, uint32(fq)+4)) = 1
	jw = fr
	jx = fs
	goto w
c7:
	dr = ft
	Z = fu
	ds = fv
	ci = fw
	aQ = fx
	V = 7
	bH = fy
	bI = fz
	bJ = fA
	S = fB
	af = fC
	aR = fD
	aS = fE
	I = fF
	aT = fG
	ag = fH
	aU = fI
	al = gw
	a4 = gx
	a5 = gy
	goto g
c8:
	n4 = 7
	n5 = fJ + 1
	goto c9
da:
	n6 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	iV = base.B2i32(af != n6)
	dt = n6
	goto db
dc:
	if iV != 0 {
		f5 = Z
		pj = dt
		pk = ci
		f6 = V
		f7 = S
		jr = I
		qs = al
		goto dR
	}
	n7 = 0
	if af == 1 {
		dF = Z
		dG = n7
		co = V
		dH = S
		goto h
	}
	fK = base.B2i32(af < 5)
	aV = n7
	goto dd
de:
	if fK != 0 {
		of = fK
		iX = dt
		p9 = a4
		goto du
	}
	if V != 0 {
		f2 = dt
		f3 = aV
		f4 = V
		gH = al
		goto i
	}
	uy = *(*int32)(unsafe.Add(a, _consts[46]))
	du = uy
	ah = af * 48
	goto df
dg:
	n8 = uz
	goto dh
di:
	uA = m.G1
	if base.B2i32(uA == 0)|base.B2i32(aR == 17) != 0 {
		goto e4
	}
	fL = du
e5:
	uD = m.G1
	if fL != 0 {
		goto e6
	}
	n9 = 1
e7:
	if n9 == 0 {
		ob = fL
		jS = a4
		goto dr
	}
	iW = fL
	goto dj
e4:
	m.StepsLeft = b - 1
	uB = Fn1661(m)
	a = m.M
	b = m.StepsLeft
	uC = m.G1
	if uC == 1 {
		j = du
		k = Z
		l = ah
		n = aV
		o = aQ
		p = V
		q = bH
		r = bI
		s = bJ
		t = S
		u = af
		v = aS
		w = I
		x = aT
		y = ag
		z = aU
		B = al
		C = a4
		D = a5
		A = 17
		goto a
	}
	fL = uB
	goto e5
e6:
	n9 = uD
	goto e7
dk:
	d1 = a4
	goto dl
dm:
	m.StepsLeft = b - 1
	uG = Fn1662(m, d1)
	a = m.M
	b = m.StepsLeft
	uH = m.G1
	if uH == 1 {
		j = iW
		k = Z
		l = ah
		n = aV
		o = aQ
		p = V
		q = bH
		r = bI
		s = bJ
		t = S
		u = af
		v = aS
		w = I
		x = aT
		y = ag
		z = aU
		B = al
		C = d1
		D = a5
		A = 18
		goto a
	}
	fM = uG
	goto dn
do:
	oa = uI
	goto dp
ds:
	oc = 7
	if ah != 0 {
		f2 = ah
		f3 = aV
		f4 = oc
		gH = al
		goto i
	}
	uK = *(*int32)(unsafe.Add(a, uint32(I)+8))
	K = 0
	iY = ah
	iZ = aV
	i0 = oc
	dv = uK
	gz = jS
	goto v
dt:
	od = 0
	oe = base.B2i32(ah == od)
	if oe == od {
		goto e8
	}
e9:
	uM = *(*int32)(unsafe.Add(a, uint32(I)+8))
	K = fN
	iY = ah
	iZ = oe
	i0 = V
	dv = uM
	gz = jT
	goto v
e8:
	base.MemoryFill(m, fN, int32(0), ah)
	goto e9
dv:
	base.MemoryFill(m, S+32, int32(0), int32(192))
	if V != 0 {
		f2 = iX
		f3 = aV
		f4 = V
		gH = al
		goto i
	}
	og = S + 32
	goto dw
dx:
	if 0 < dv {
		goto fa
	}
	ok = aQ
	ol = aS
	om = aT
	on = aU
fb:
	oo = K + 24
	op = K + 168
	oq = K + 32
	or = ok
	dx = dv
	fO = ol
	dy = om
	dz = on
	qc = gz
	d2 = a5
fc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uU = *(*int32)(unsafe.Add(a, uint32(I)+8))
	v4 = *(*int64)(unsafe.Add(a, uint32(K)+16))
	i6 = uU
	os = or
	qd = qc
	qe = v4
fd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i6 <= 0 {
		o3 = os
		qo = qd
		goto E
	}
	ot = i6
	ou = 1
	dA = 0
	cy = qe
fe:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = dA*48 + K
	jV = *(*int64)(unsafe.Add(a, uint32(aW)+16))
	v5 = int64(*(*int32)(unsafe.Add(a, uint32(I))))
	uV = *(*int32)(unsafe.Add(a, uint32(ag+dA<<2)))
	v6 = int64(*(*int32)(unsafe.Add(a, uint32(uV)+16)))
	cz = cy - (v5 + v6)
	if base.B2i32(jV <= cy)&base.B2i32(cz <= jV) == 0 {
		goto ff
	}
	ck = ot
	dB = ou
	jX = cy
fg:
	ox = dA + 1
	if ox < ck {
		ot = ck
		ou = dB
		dA = ox
		cy = jX
		goto fe
	}
	if dB == 0 {
		i6 = ck
		os = dB
		qd = cz
		qe = jX
		goto fd
	}
	if ck <= 0 {
		o3 = dB
		qo = cz
		goto E
	}
	bK = oq
	oy = ck
	oz = 0
fh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = *(*int64)(unsafe.Add(a, uint32(bK-16)))
	aa = *(*int32)(unsafe.Add(a, uint32(bK+8)))
	u0 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if u0 != 0 {
		goto fi
	}
fj:
	jY = *(*int64)(unsafe.Add(a, uint32(bK)))
	if jY <= cA {
		goto fk
	}
fl:
	ve = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bL = ve
fm:
	ja = oz + 1
	if ja < bL {
		bK = bK + 48
		oy = bL
		oz = ja
		goto fh
	}
	jZ = *(*int64)(unsafe.Add(a, uint32(K)+24))
	if bL <= 0 {
		goto fn
	}
	oF = bL & 3
	oG = 0
	if uint32(bL) < 4 {
		goto fo
	}
	cl = oG
	oH = 0
	cm = op
	d5 = jZ
fp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gB = *(*int64)(unsafe.Add(a, uint32(cm-144)))
	vf = base.B2i32(gB < d5)
	if gB < d5 {
		goto fq
	}
	d6 = d5
fr:
	cB = *(*int64)(unsafe.Add(a, uint32(cm-96)))
	oI = base.B2i32(cB < d6)
	if cB < d6 {
		goto fs
	}
	d7 = d6
ft:
	gC = *(*int64)(unsafe.Add(a, uint32(cm-48)))
	oJ = base.B2i32(gC < d7)
	if gC < d7 {
		goto fu
	}
	d8 = d7
fv:
	d9 = *(*int64)(unsafe.Add(a, uint32(cm)))
	oK = base.B2i32(d9 < d8)
	if d9 < d8 {
		goto fw
	}
	j0 = d8
fx:
	if gB < d5 {
		goto fy
	}
	oL = oH
fz:
	if cB < d6 {
		goto fA
	}
	oM = oL
fB:
	if gC < d7 {
		goto fC
	}
	oN = oM
fD:
	if d9 < d8 {
		goto fE
	}
	fR = oN
fF:
	oO = cm + 192
	jb = cl + 4
	if bL&2147483644 != jb {
		cl = jb
		oH = fR
		cm = oO
		d5 = j0
		goto fp
	}
	if oF == 0 {
		jg = fR
		oY = oO
		oZ = oK
		o0 = vf
		o1 = oJ
		o2 = oI
		qm = d9
		qn = cB
		goto fG
	}
	jc = jb
	oP = fR
	oQ = oK
	oR = oJ
	oS = oI
	qj = j0
	qk = cB
fH:
	jd = jc
	oT = oP
	je = oo + jc*48
	oU = oF
	ea = qj
fI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eb = *(*int64)(unsafe.Add(a, uint32(je)))
	vg = base.B2i32(eb < ea)
	if eb < ea {
		goto fJ
	}
	ql = ea
fK:
	if eb < ea {
		goto fL
	}
	jf = oT
fM:
	oV = je + 48
	oW = 1
	oX = oU - oW
	if oX != 0 {
		jd = jd + oW
		oT = jf
		je = oV
		oU = oX
		ea = ql
		goto fI
	}
	jg = jf
	oY = oV
	oZ = oQ
	o0 = vg
	o1 = oR
	o2 = oS
	qm = eb
	qn = qk
fG:
	v9 = *(*int64)(unsafe.Add(a, uint32(jg*48+K)+24))
	jh = jg
	fS = oY
	fT = oZ
	fU = o0
	fV = o1
	fW = o2
	gD = v9
	gE = qm
	gF = qn
F:
	cn = jh*48 + K
	*(*int64)(unsafe.Add(a, uint32(cn)+16)) = gD
	vh = *(*int32)(unsafe.Add(a, uint32(cn)))
	o4 = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	o5 = cn + 24
	m.StepsLeft = b - 1
	vi = Fn2901(m, vh, o4, cn+8, o5)
	a = m.M
	b = m.StepsLeft
	if vi != 0 {
		goto fN
	}
fO:
	wb = *(*int64)(unsafe.Add(a, uint32(cn)+16))
	if wb != 4611686018427387904 {
		or = fS
		dx = fT
		fO = fU
		dy = fV
		dz = fW
		qc = gE
		d2 = gF
		goto fc
	}
	o6 = fS
	o7 = o4
	o8 = fT
	o9 = fU
	pa = fV
	pb = fW
	qp = gD
	qq = gE
	qr = gF
fP:
	vj = *(*int32)(unsafe.Add(a, uint32(K)+40))
	vk = *(*int32)(unsafe.Add(a, uint32(vj)+4))
	dC = vk
	fX = base.B2i32(S+32 == K)
	ji = o6
	fY = o7
	jj = oq
	jk = oo
	jl = op
	jm = o8
	jn = o9
	jo = pa
	jp = pb
	gG = qp
	j1 = qq
	j2 = qr
	goto dy
fa:
	aG = K
	i1 = ag
	oh = 0
fQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dw = *(*int32)(unsafe.Add(a, uint32(i1)))
	oi = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	oj = *(*int32)(unsafe.Add(a, uint32(dw)+8))
	cj = aG + 24
	jU = 0
	*(*int64)(unsafe.Add(a, uint32(cj))) = jU
	i2 = aG + 16
	*(*int64)(unsafe.Add(a, uint32(i2))) = jU
	i3 = aG + 8
	*(*int64)(unsafe.Add(a, uint32(i3))) = jU
	i4 = aG + 4
	*(*int32)(unsafe.Add(a, uint32(i4))) = oj
	*(*int32)(unsafe.Add(a, uint32(aG))) = oi
	m.StepsLeft = b - 1
	uP = Fn2901(m, oi, oj, i3, cj)
	a = m.M
	b = m.StepsLeft
	if uP == 0 {
		goto fR
	}
	qa = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(cj))) = qa
	qb = qa
fS:
	*(*int64)(unsafe.Add(a, uint32(i2))) = qb
	uQ = *(*int32)(unsafe.Add(a, uint32(aG)))
	uR = *(*int32)(unsafe.Add(a, uint32(i4)))
	m.StepsLeft = b - 1
	uS = Fn2901(m, uQ, uR, i3, cj)
	a = m.M
	b = m.StepsLeft
	if uS != 0 {
		goto fT
	}
fU:
	*(*int32)(unsafe.Add(a, uint32(dw)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aG+40))) = dw + 4
	i5 = oh + 1
	uT = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if i5 < uT {
		aG = aG + 48
		i1 = i1 + 4
		oh = i5
		goto fQ
	}
	ok = dw
	ol = i5
	om = i4
	on = i2
	goto fb
fR:
	v3 = *(*int64)(unsafe.Add(a, uint32(cj)))
	qb = v3
	goto fS
fT:
	*(*int64)(unsafe.Add(a, uint32(cj))) = 4611686018427387904
	goto fU
E:
	wa = *(*int64)(unsafe.Add(a, uint32(K)+24))
	jh = 0
	fS = o3
	fT = dx
	fU = fO
	fV = dy
	fW = dz
	gD = wa
	gE = qo
	gF = d2
	goto F
ff:
	ov = aW + 8
	ow = aW + 24
	gA = jV
fV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cz <= gA {
		goto fW
	}
	v7 = *(*int64)(unsafe.Add(a, uint32(aW)+24))
	*(*int64)(unsafe.Add(a, uint32(aW)+16)) = v7
	uW = *(*int32)(unsafe.Add(a, uint32(aW)))
	uX = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	m.StepsLeft = b - 1
	uY = Fn2901(m, uW, uX, ov, ow)
	a = m.M
	b = m.StepsLeft
	if uY != 0 {
		goto fX
	}
fY:
	jW = *(*int64)(unsafe.Add(a, uint32(aW)+16))
	if jW != 4611686018427387904 {
		gA = jW
		goto fV
	}
	o6 = ov
	o7 = dA
	o8 = dx
	o9 = fO
	pa = dy
	pb = dz
	qp = jW
	qq = cz
	qr = d2
	goto fP
fW:
	if cy < gA {
		goto fZ
	}
	qf = cy
f0:
	uZ = *(*int32)(unsafe.Add(a, uint32(I)+8))
	ck = uZ
	dB = 0
	jX = qf
	goto fg
fX:
	*(*int64)(unsafe.Add(a, uint32(ow))) = 4611686018427387904
	goto fY
fZ:
	qf = gA
	goto f0
fi:
	v8 = *(*int64)(unsafe.Add(a, uint32(bK)))
	if v8 == cA {
		bL = oy
		goto fm
	}
	goto fj
fk:
	qg = 9223372032559808512
	qh = cA & qg
	if qh == jY&qg {
		goto f1
	}
	i7 = 1
	oA = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = oA + i7
	u2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*uint8)(unsafe.Add(a, uint32(oA+u2))) = uint8(i7)
	u3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	u4 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	fP = u3 + u4
	d3 = cA >> 32
	if uint64(d3) <= 127 {
		goto f2
	}
	if uint64(d3) <= 16383 {
		goto f3
	}
	m.StepsLeft = b - 1
	u7 = Fn2073(m, fP, d3)
	a = m.M
	b = m.StepsLeft
	i8 = u7
G:
	u8 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	oC = u8 + i8
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = oC
	oD = oC
	qi = qh
f4:
	u9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	fQ = u9 + oD
	d4 = cA - qi + 2
	if uint64(d4) <= 127 {
		goto f5
	}
	if uint64(d4) <= 16383 {
		goto f6
	}
	m.StepsLeft = b - 1
	vc = Fn2073(m, fQ, d4)
	a = m.M
	b = m.StepsLeft
	i9 = vc
H:
	*(*int64)(unsafe.Add(a, uint32(bK))) = cA
	vd = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = vd + i9
	goto fl
f1:
	u1 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	oD = u1
	qi = jY
	goto f4
f2:
	*(*uint8)(unsafe.Add(a, uint32(fP))) = uint8(d3)
	i8 = i7
	goto G
f3:
	oB = base.I32_wrap_i64(d3)
	u5 = oB & 127
	*(*uint8)(unsafe.Add(a, uint32(fP)+1)) = uint8(u5)
	u6 = int32(uint32(oB)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(fP))) = uint8(u6)
	i8 = 2
	goto G
f5:
	*(*uint8)(unsafe.Add(a, uint32(fQ))) = uint8(d4)
	i9 = 1
	goto H
f6:
	oE = base.I32_wrap_i64(d4)
	va = oE & 127
	*(*uint8)(unsafe.Add(a, uint32(fQ)+1)) = uint8(va)
	vb = int32(uint32(oE)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(fQ))) = uint8(vb)
	i9 = 2
	goto H
fn:
	jh = 0
	fS = ja
	fT = dx
	fU = fO
	fV = dy
	fW = dz
	gD = jZ
	gE = cz
	gF = d2
	goto F
fo:
	jc = oG
	oP = 0
	oQ = dx
	oR = dy
	oS = dz
	qj = jZ
	qk = d2
	goto fH
fq:
	d6 = gB
	goto fr
fs:
	d7 = cB
	goto ft
fu:
	d8 = gC
	goto fv
fw:
	j0 = d9
	goto fx
fy:
	oL = cl
	goto fz
fA:
	oM = cl + 1
	goto fB
fC:
	oN = cl + 2
	goto fD
fE:
	fR = cl + 3
	goto fF
fJ:
	ql = eb
	goto fK
fL:
	jf = jd
	goto fM
fN:
	*(*int64)(unsafe.Add(a, uint32(o5))) = 4611686018427387904
	goto fO
dz:
	if fX != 0 {
		pf = fX
		goto dM
	}
	vm = *(*int32)(unsafe.Add(a, _consts[41]))
	fZ = base.B2i32(vm == 0)
	goto dA
dB:
	if fZ != 0 {
		pe = fZ
		goto dH
	}
	vo = *(*int32)(unsafe.Add(a, _consts[42]))
	f0 = vo
	goto dC
dD:
	m.StepsLeft = b - 1
	vq = m.T0[f0].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	b = m.StepsLeft
	vr = m.G1
	if vr == 1 {
		j = K
		k = Z
		l = dC
		n = f0
		o = ji
		p = fY
		q = jj
		r = jk
		s = jl
		t = S
		u = jm
		v = jn
		w = I
		x = jo
		y = ag
		z = jp
		B = gG
		C = j1
		D = j2
		A = 19
		goto a
	}
	jq = vq
	goto dE
dF:
	vt = 18705640
	vu = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, _consts[43])) = vu - jq
	vv = 18705676
	vw = *(*int32)(unsafe.Add(a, _consts[44]))
	pc = vw - 1
	*(*int32)(unsafe.Add(a, _consts[44])) = pc
	pd = pc
	goto dG
dI:
	vy = *(*int32)(unsafe.Add(a, _consts[45]))
	f1 = vy
	goto dJ
dK:
	m.StepsLeft = b - 1
	m.T0[f1].(func(*base.Module, int32))(m, K)
	a = m.M
	b = m.StepsLeft
	vA = m.G1
	if vA == 1 {
		j = K
		k = Z
		l = dC
		n = f1
		o = ji
		p = fY
		q = jj
		r = jk
		s = jl
		t = S
		u = jm
		v = jn
		w = I
		x = jo
		y = ag
		z = jp
		B = gG
		C = j1
		D = j2
		A = 20
		goto a
	}
	goto dL
dN:
	dD = 0
	if dD < dC {
		dF = Z
		dG = dD
		co = dD
		dH = S
		goto h
	}
	pg = dD
	ph = dD
	goto dO
dP:
	vD = *(*int32)(unsafe.Add(a, uint32(I)+8))
	pi = vD
	goto dQ
dS:
	pl = 1
	if pj <= 0 {
		dF = f5
		dG = pl
		co = f6
		dH = f7
		goto h
	}
	pm = 0
	js = ag
f7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vF = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(vF)+8)) = 0
	pn = pm + 1
	vG = *(*int32)(unsafe.Add(a, uint32(jr)+8))
	if pn < vG {
		pm = pn
		js = js + 4
		goto f7
	}
	dF = f5
	dG = pl
	co = f6
	dH = f7
	goto h
dU:
	pt = 0
	jt = *(*int32)(unsafe.Add(a, uint32(ps)+12))
	*(*int32)(unsafe.Add(a, uint32(jt)+8)) = pt
	ju = jt + 20
	f8 = pt
f8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jv = *(*int32)(unsafe.Add(a, uint32(ju)+16))
	vI = int32(*(*uint8)(unsafe.Add(a, uint32(jv)+16)))
	if vI != 0 {
		dE = f8
		goto j
	}
	wc = *(*int64)(unsafe.Add(a, uint32(jv)))
	if wc != qt {
		dE = f8
		goto j
	}
	vJ = *(*int32)(unsafe.Add(a, uint32(jv)+12))
	if vJ <= 0 {
		dE = f8
		goto j
	}
	pu = 1
	*(*int32)(unsafe.Add(a, uint32(jt)+8)) = pu
	dE = pu
j:
	pv = *(*int32)(unsafe.Add(a, uint32(ju)+20))
	if pv != 0 {
		ju = pv
		f8 = dE
		goto f8
	}
	pw = 0
	px = base.B2i32(dE == pw)
	py = pw
	goto dV
dW:
	*(*int32)(unsafe.Add(a, uint32(dF)+8)) = dG & base.B2i32(co == 0)
	goto dX
dY:
	m.G0 = jx + 224
	m.StepsLeft = b
	return jw
}
func Fn2970(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, hz, hA, hB, hC, hD, K, hE, hF, hG, hH, hI, hJ, hK, hL, hM int32
	var hN, hO, hP, hQ, hR, hS, hT, bc, ad, i, j, ex, fG, bS, fH, fI int32
	var c3, aQ, E, F, G, H, I, hU, hV, hW, hX, hY, hZ, h0, k, h1 int32
	var h2, fJ, fK, h3, c4, e, c, h4, fL, h5, h6, c5, h7, h8, h9, bT int32
	var bU, ia, fM, ib, ic, fN, id, c6, ie, ig, ey, ih, fO, fP, ez, bV int32
	var ii, ij, ik, d, il, c7, fQ, im, in, fR, c8, J, af, g, io, ip int32
	var fS, iq, fT, ir, is, it, bW, bd, h, iu, fU, iv, iw, ix, c9, iy int32
	var fV, fW, iz, iA, da, iB, iC, db, iD, iE, iF, bu, iG, iH, iI, bv int32
	var iJ, iK, iL, ao, iM, iN, iO, dc, iP, iQ, iR, eA, iS, iT, iU, eB int32
	var iV, iW, iX, bw, fX, fY, fZ, dd, eC, iY, iZ, de, i0, i1, i2, bX int32
	var i3, f0, f1, eD, be, f, i4, i5, bY, i6, f2, i7, i8, i9, df, ja int32
	var f3, f4, jb, jc, dg, jd, je, dh, jf, jg, jh, bx, ji, jj, jk, jl int32
	var di, jm, jn, jo, ap, jp, jq, jr, dj, js, jt, ju, eE, jv, jw, jx int32
	var eF, jy, jz, jA, by, f5, f6, f7, dk, jB, jC, dl, jD, jE, jF, dm int32
	var jG, f8, bZ, b0, jH, bz, aR, ah, jI, jJ, b1, jK, f9, jL, jM, jN int32
	var dn, jO, ga, gb, jP, jQ, do, jR, jS, dp, jT, jU, jV, bA, jW, jX int32
	var jY, jZ, dq, j0, j1, j2, aq, j3, j4, j5, dr, j6, j7, j8, eG, j9 int32
	var ka, kb, eH, kc, kd, ke, bB, gc, gd, ge, ds, kf, kg, dt, kh, ki int32
	var kj, du, kk, gf, b2, b3, kl, ag, aS, ai, km, kn, b4, ko, gg, kp int32
	var kq, kr, dv, ks, gh, gi, kt, ku, dw, kv, kw, dx, kx, ky, kz, bC int32
	var kA, kB, kC, kD, dy, kE, kF, kG, ar, kH, kI, kJ, dz, kK, kL, kM int32
	var eI, kN, kO, kP, eJ, kQ, kR, kS, bD, gj, gk, gl, dA, kT, kU, dB int32
	var kV, kW, kX, dC, kY, gm, dD, b5, kZ, gn, aT, dE, bE, k0, gp, gq int32
	var dF, eK, k1, k2, k3, b6, k4, k5, k6, gr, k7, aj, b7, b8, k8, gs int32
	var k9, la, lb, dG, lc, gt, eL, ld, le, lf, lg, dH, lh, gu, gv, li int32
	var lj, eM, eN, gw, gx, b9, lk, gy, eO, ll, gz, gA, gB, dI, ca, cb int32
	var cc, lm, ln, dJ, lo, gC, gD, gE, bf, gF, eP, dK, as, eQ, dL, eR int32
	var lp, gG, lq, gH, eS, lr, ls, dM, dN, aU, bg, lt, lu, lv, bF, lw int32
	var gI, gJ, dO, dP, cd, lx, bG, gK, gL, eT, ly, lz, lA, dQ, dR, lB int32
	var gM, lC, lD, bh, lE, eU, eV, ce, lF, gN, gO, gP, gQ, dS, bH, bi int32
	var bI, lG, gR, gS, lH, gT, gU, eW, eX, gV, gW, gX, cf, W, X, Y int32
	var Z, aa, lI, lJ, dT, cg, lK, gY, lL, lM, lN, dU, lO, gZ, ch, lP int32
	var lQ, dV, lR, lS, dW, lT, lU, lV, bJ, lW, lX, lY, dX, ci, lZ, l4 int32
	var l5, aV, l6, l7, dY, l8, l9, ma, eY, mb, mc, md, eZ, me, mf, mg int32
	var e0, mh, g0, g1, cj, dZ, mi, mj, d0, mk, ml, mm, d1, mn, g2, g3 int32
	var e1, g4, e2, e3, e4, e5, e6, mo, mp, ak, e7, e8, e9, fa, fb, fc int32
	var fd, mq, g5, g6, ab, bj, at, au, av, aw, ax, ay, mr, ms, fe, mt int32
	var ck, g7, mu, mv, mw, ff, fg, aW, az, N, O, P, Q, R, S, mx int32
	var my, d2, mz, mA, mB, g8, bK, d3, mC, mD, d4, mE, mF, d5, mG, mH int32
	var mI, fh, mJ, mK, mL, mM, mN, g9, ha, hb, mO, mP, d6, mQ, mR, bL int32
	var mS, mT, d7, mU, mV, d8, mW, mX, mY, fi, mZ, m0, m1, m2, m3, hc int32
	var hd, he, m4, m5, d9, m6, m7, m8, m9, cl, na, nb, nc, ea, aA, al int32
	var am, fj, aB, ac, aC, cm, aD, aE, aF, aG, aH, aI, aJ, aK, nd, ne int32
	var nf, eb, ng, hf, hg, ec, ed, nh, ni, hh, fk, fl, nj, nk, nl, an int32
	var nm, hi, hj, nn, hk, fm, no, np, nq, bM, nr, hl, fn, ns, cn, co int32
	var cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, nt int32
	var hm, cE, cF, cG, cH, cI, cJ, bN, cK, cL, cM, cN, cO, cP, cQ, cR int32
	var cS, cT, nu, nv, nw, bk, bl, aX, aY, aL, aZ, U, a0, bO, aM, a1 int32
	var a2, a3, a4, a5, a6, a7, nx, ny, ee, nz, nA, nB, nC, ef, hn, ho int32
	var nD, nE, eg, fo, eh, nF, nG, ei, nH, nI, nJ, fp, nK, nL, nM, nN int32
	var nO, hp, hq, hr, hs, nP, nQ, fq, nR, nS, ej, ek, nT, l, n, o int32
	var p, q, r, s, t, u, v, w, x, y, z, A, B, C, nU, nV int32
	var nW, nX, nY, nZ, L, n0, n1, n2 int32
	var n3, el, em, n4, fr, aN, fs, ht, bP, hu, en, bm, eo, bn, ft, fu int64
	var fv, bo, fw, ep, bp, eq, cU, a8, fx, fy, bq, fz, er, br, es, cV int64
	var a9, cW, fA, fB, bs, fC, et, bt, eu, cX, ba, hv, cY, ev, hw, ae int64
	var fD, hx, bQ, hy, ew, bR, cZ, fE, fF, c0, aO, n5, T, aP, c1, c2 int64
	var bb, D int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = iT, iW, jw, jz, ka, kd, kO, kR, mc, mf, mK, mM, m0, m2, nL, nN
	V = 0
	hz = m.G1
	if hz == 2 {
		goto z
	}
	bc = l0
	ad = l1
	i = l2
	j = l3
	ex = V
	fG = V
	bS = V
	fH = V
	fI = V
	c3 = V
	aQ = V
	E = V
	F = V
	G = V
	H = V
	I = V
	el = 0
A:
	hU = m.G1
	if hU == 2 {
		goto B
	}
	k = V
C:
	h1 = m.G1
	if h1 == 0 {
		goto D
	}
	c4 = fG
	e = fH
	c = fI
E:
	h4 = m.G1
	fL = 0
	if base.B2i32(h4 == fL)|base.B2i32(k == fL) != 0 {
		goto F
	}
	c5 = ex
G:
	h7 = m.G1
	if h7 == 0 {
		goto H
	}
	bT = c5
	bU = c4
I:
	ia = m.G1
	if bT != 0 {
		goto J
	}
	fM = 1
K:
	if fM == 0 {
		ey = bT
		goto v
	}
	ib = m.G1
	if base.B2i32(ib == 0)|base.B2i32(k == 1) != 0 {
		goto L
	}
	c6 = bT
M:
	ie = m.G1
	if ie == 0 {
		goto N
	}
	ey = c6
v:
	ih = m.G1
	if ih == 0 {
		goto O
	}
	ez = ey
	bV = c3
	em = el
P:
	ii = m.G1
	if base.B2i32(ii == 0)|base.B2i32(k == 2) != 0 {
		goto Q
	}
	d = bU
R:
	il = m.G1
	if il == 0 {
		goto S
	}
	c8 = bc
	J = ez
	af = bS
	g = bV
	aN = em
T:
	io = m.G1
	if io == 0 {
		goto U
	}
	bW = c8
	bd = ad
	h = aQ
V:
	iu = m.G1
	if bW != 0 {
		goto W
	}
	fU = 1
X:
	if fU != 0 {
		goto Y
	}
	fW = bW
Z:
	iz = m.G1
	if iz == 0 {
		goto aa
	}
	da = fW
ab:
	iB = m.G1
	if iB == 0 {
		goto ac
	}
	db = da
ad:
	iD = m.G1
	if base.B2i32(iD == 0)|base.B2i32(k == 4) != 0 {
		goto ae
	}
	bu = db
af:
	iG = m.G1
	if iG == 0 {
		goto ag
	}
	bv = bd
	bm = aN
ah:
	iJ = m.G1
	if base.B2i32(iJ == 0)|base.B2i32(k == 5) != 0 {
		goto ai
	}
	ao = af
aj:
	iM = m.G1
	if iM == 0 {
		goto ak
	}
	dc = bu
al:
	iP = m.G1
	if base.B2i32(iP == 0)|base.B2i32(k == 6) != 0 {
		goto am
	}
	eA = dc
an:
	iS = m.G1
	if iS == 0 {
		goto ao
	}
	fZ = eA
	dd = bv
	eC = ao
	eo = bm
ap:
	iY = m.G1
	if iY == 0 {
		goto aq
	}
	de = fZ
ar:
	i0 = m.G1
	if base.B2i32(i0 == 0)|base.B2i32(k == 7) != 0 {
		goto as
	}
	bX = eC
at:
	i3 = m.G1
	if i3 == 0 {
		goto au
	}
	f1 = de
av:
	eD = f1
	be = dd
	f = bX
	bn = eo
w:
	i4 = m.G1
	if i4 == 0 {
		goto aw
	}
	bY = eD
ax:
	i6 = m.G1
	if bY != 0 {
		goto ay
	}
	f2 = 1
az:
	if f2 != 0 {
		goto aA
	}
	f4 = bY
aB:
	jb = m.G1
	if jb == 0 {
		goto aC
	}
	dg = f4
aD:
	jd = m.G1
	if jd == 0 {
		goto aE
	}
	dh = dg
aF:
	jf = m.G1
	if base.B2i32(jf == 0)|base.B2i32(k == 9) != 0 {
		goto aG
	}
	bx = dh
aH:
	ji = m.G1
	if ji == 0 {
		goto aI
	}
	di = be
	bp = bn
aJ:
	jm = m.G1
	if base.B2i32(jm == 0)|base.B2i32(k == 10) != 0 {
		goto aK
	}
	ap = bx
aL:
	jp = m.G1
	if jp == 0 {
		goto aM
	}
	dj = di
aN:
	js = m.G1
	if base.B2i32(js == 0)|base.B2i32(k == 11) != 0 {
		goto aO
	}
	eE = dj
aP:
	jv = m.G1
	if jv == 0 {
		goto aQ
	}
	f7 = ap
	dk = eE
	eq = bp
aR:
	jB = m.G1
	if jB == 0 {
		goto aS
	}
	dl = f7
aT:
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(k == 12) != 0 {
		goto aU
	}
	dm = dl
aV:
	jG = m.G1
	if dm != 0 {
		goto aW
	}
	f8 = 1
aX:
	if f8 == 0 {
		bz = dm
		aR = dk
		ah = J
		a8 = eq
		goto f
	}
	bZ = dm
	b0 = dk
	cU = eq
g:
	jH = m.G1
	if jH == 0 {
		goto aY
	}
	bz = bZ
	aR = b0
	ah = J
	a8 = cU
f:
	jI = m.G1
	if jI == 0 {
		goto aZ
	}
	b1 = bz
a0:
	jK = m.G1
	if b1 != 0 {
		goto a1
	}
	f9 = 1
a2:
	if f9 != 0 {
		goto a3
	}
	gb = b1
a4:
	jP = m.G1
	if jP == 0 {
		goto a5
	}
	do = gb
a6:
	jR = m.G1
	if jR == 0 {
		goto a7
	}
	dp = do
a8:
	jT = m.G1
	if base.B2i32(jT == 0)|base.B2i32(k == 14) != 0 {
		goto a9
	}
	bA = dp
ba:
	jW = m.G1
	if jW == 0 {
		goto bb
	}
	dq = aR
	br = a8
bc:
	j0 = m.G1
	if base.B2i32(j0 == 0)|base.B2i32(k == 15) != 0 {
		goto bd
	}
	aq = bA
be:
	j3 = m.G1
	if j3 == 0 {
		goto bf
	}
	dr = dq
bg:
	j6 = m.G1
	if base.B2i32(j6 == 0)|base.B2i32(k == 16) != 0 {
		goto bh
	}
	eG = dr
bi:
	j9 = m.G1
	if j9 == 0 {
		goto bj
	}
	ge = aq
	ds = eG
	es = br
bk:
	kf = m.G1
	if kf == 0 {
		goto bl
	}
	dt = ge
bm:
	kh = m.G1
	if base.B2i32(kh == 0)|base.B2i32(k == 17) != 0 {
		goto bn
	}
	du = dt
bo:
	kk = m.G1
	if du != 0 {
		goto bp
	}
	gf = 1
bq:
	if gf == 0 {
		ag = du
		aS = ds
		ai = ah
		a9 = es
		goto h
	}
	b2 = du
	b3 = ds
	cV = es
i:
	kl = m.G1
	if kl == 0 {
		goto br
	}
	ag = b2
	aS = b3
	ai = ah
	a9 = cV
h:
	km = m.G1
	if km == 0 {
		goto bs
	}
	b4 = ag
bt:
	ko = m.G1
	if b4 != 0 {
		goto bu
	}
	gg = 1
bv:
	if gg != 0 {
		goto bw
	}
	gi = b4
bx:
	kt = m.G1
	if kt == 0 {
		goto by
	}
	dw = gi
bz:
	kv = m.G1
	if kv == 0 {
		goto bA
	}
	dx = dw
bB:
	kx = m.G1
	if base.B2i32(kx == 0)|base.B2i32(k == 19) != 0 {
		goto bC
	}
	bC = dx
bD:
	kA = m.G1
	if kA == 0 {
		goto bE
	}
	dy = aS
	bt = a9
bF:
	kE = m.G1
	if base.B2i32(kE == 0)|base.B2i32(k == 20) != 0 {
		goto bG
	}
	ar = bC
bH:
	kH = m.G1
	if kH == 0 {
		goto bI
	}
	dz = dy
bJ:
	kK = m.G1
	if base.B2i32(kK == 0)|base.B2i32(k == 21) != 0 {
		goto bK
	}
	eI = dz
bL:
	kN = m.G1
	if kN == 0 {
		goto bM
	}
	gl = ar
	dA = eI
	eu = bt
bN:
	kT = m.G1
	if kT == 0 {
		goto bO
	}
	dB = gl
bP:
	kV = m.G1
	if base.B2i32(kV == 0)|base.B2i32(k == 22) != 0 {
		goto bQ
	}
	dC = dB
bR:
	kY = m.G1
	if dC != 0 {
		goto bS
	}
	gm = 1
bT:
	if gm == 0 {
		aT = dC
		dE = dA
		bE = ai
		ba = eu
		goto j
	}
	dD = dC
	b5 = dA
	cX = eu
k:
	kZ = m.G1
	if kZ == 0 {
		goto bU
	}
	aT = dD
	dE = b5
	bE = ai
	ba = cX
j:
	k0 = m.G1
	if k0 == 0 {
		goto bV
	}
	dF = aT
	eK = dE
bW:
	k1 = m.G1
	if k1 == 0 {
		goto bX
	}
	aj = dF
	b7 = eK
	b8 = bE
bY:
	k8 = m.G1
	if b8 != 0 {
		goto bZ
	}
	gs = 1
b0:
	if gs != 0 {
		goto b1
	}
	eL = b8
b2:
	ld = m.G1
	if ld != 0 {
		goto b3
	}
	cY = base.I64_extend_i32_u(aj)
b4:
	le = m.G1
	if base.B2i32(le == 0)|base.B2i32(k == 24) != 0 {
		goto b5
	}
	dH = eL
b6:
	lh = m.G1
	if dH != 0 {
		goto b7
	}
	gu = 1
b8:
	if gu == 0 {
		b9 = dH
		hw = cY
		goto b9
	}
	gv = dH
	ev = cY
ca:
	li = m.G1
	if li == 0 {
		goto cb
	}
	b9 = gv
	hw = ev
b9:
	lk = m.G1
	if lk == 0 {
		goto cc
	}
	gA = aj
	gB = E
cd:
	dI = gA
	ca = b7
	cb = b9
	cc = gB
	ae = hw
l:
	lm = m.G1
	if lm == 0 {
		goto ce
	}
	dJ = dI
cf:
	lo = m.G1
	if lo == 0 {
		goto cg
	}
	gD = dJ
	gE = cc
	bf = H
ch:
	gF = gD
	eP = ca
	dK = cb
	as = gE
	eQ = F
	dL = G
	eR = I
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lp = m.G1
	if lp == 0 {
		goto cj
	}
	dM = gF
	dN = eP
	aU = eQ
	bg = eR
ck:
	lt = m.G1
	if base.B2i32(lt == 0)|base.B2i32(k == 25) != 0 {
		goto cl
	}
	bF = dK
cm:
	lw = m.G1
	if lw == 0 {
		goto cn
	}
	dO = dM
	dP = dN
	cd = dL
co:
	lx = m.G1
	if lx == 0 {
		goto cp
	}
cq:
	bG = dO
	gK = dP
	gL = bF
	eT = cd
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ly = m.G1
	if ly == 0 {
		goto cs
	}
	dQ = gK
	dR = gL
ct:
	lB = m.G1
	if base.B2i32(lB == 0)|base.B2i32(k == 26) != 0 {
		goto cu
	}
	bh = dR
cv:
	lE = m.G1
	if lE == 0 {
		goto cw
	}
	gO = bG
	gP = dQ
	gQ = eT
cx:
	dS = gO
	bH = gP
	bi = bh
	bI = gQ
m:
	lG = m.G1
	if lG == 0 {
		goto cy
	}
	gW = dS
	gX = bH
	cf = bi
	W = as
	X = aU
	Y = bI
	Z = bf
	aa = bg
cz:
	lI = m.G1
	if lI == 0 {
		goto cA
	}
	dT = gW
	cg = gX
cB:
	lK = m.G1
	if cg != 0 {
		goto cC
	}
	gY = 1
cD:
	if gY == 0 {
		ch = cg
		goto x
	}
	lL = m.G1
	if base.B2i32(lL == 0)|base.B2i32(k == 27) != 0 {
		goto cE
	}
	dU = cg
cF:
	lO = m.G1
	if lO == 0 {
		goto cG
	}
	ch = dU
x:
	lP = m.G1
	if lP == 0 {
		goto cH
	}
	dV = dT
cI:
	lR = m.G1
	if lR == 0 {
		goto cJ
	}
	dW = dV
cK:
	lT = m.G1
	if base.B2i32(lT == 0)|base.B2i32(k == 28) != 0 {
		goto cL
	}
	bJ = ch
cM:
	lW = m.G1
	if lW == 0 {
		goto cN
	}
	dX = dW
	ci = cf
	bR = ae
cO:
	lZ = m.G1
	if base.B2i32(lZ == 0)|base.B2i32(k == 29) != 0 {
		goto cP
	}
	aV = bJ
cQ:
	l6 = m.G1
	if l6 == 0 {
		goto cR
	}
	dY = dX
cS:
	l8 = m.G1
	if base.B2i32(l8 == 0)|base.B2i32(k == 30) != 0 {
		goto cT
	}
	eY = dY
cU:
	mb = m.G1
	if mb == 0 {
		goto cV
	}
	g1 = eY
	cj = aV
	dZ = ci
	cZ = bR
cW:
	mi = m.G1
	if mi == 0 {
		goto cX
	}
	d0 = g1
cY:
	mk = m.G1
	if base.B2i32(mk == 0)|base.B2i32(k == 31) != 0 {
		goto cZ
	}
	d1 = d0
c0:
	mn = m.G1
	if mn == 0 {
		goto c1
	}
	g3 = d1
	e1 = cj
	g4 = dZ
	e2 = W
	e3 = X
	e4 = Y
	e5 = Z
	e6 = aa
	fE = cZ
c2:
	mo = m.G1
	if mo == 0 {
		goto c3
	}
	ak = g3
	e7 = e1
	e8 = g4
	e9 = e2
	fa = e3
	fb = e4
	fc = e5
	fd = e6
	fF = fE
y:
	mq = m.G1
	if mq != 0 {
		goto c4
	}
	g5 = 0
	*(*int32)(unsafe.Add(a, uint32(ak)+40)) = g5
	c0 = 0
	*(*int64)(unsafe.Add(a, uint32(ak)+32)) = c0
	*(*int64)(unsafe.Add(a, uint32(ak)+24)) = c0
	*(*int64)(unsafe.Add(a, uint32(ak)+16)) = c0
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = c0
	*(*int64)(unsafe.Add(a, uint32(ak))) = c0
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	g6 = g5
c5:
	ab = ak
	bj = e7
	at = e9
	au = fa
	av = fb
	aw = fc
	ax = fd
	aO = fF
	ay = g6
c:
	mr = m.G1
	if mr == 0 {
		goto c6
	}
	aW = ab
	az = bj
	N = ay
	O = at
	P = au
	Q = av
	R = aw
	S = ax
	T = aO
b:
	mx = m.G1
	if mx == 0 {
		goto c7
	}
	d2 = aW
c8:
	mz = m.G1
	if base.B2i32(mz == 0)|base.B2i32(k == 32) != 0 {
		goto c9
	}
da:
	mB = m.G1
	if mB == 0 {
		goto db
	}
	bK = d2
	d3 = az
dc:
	mC = m.G1
	if mC == 0 {
		goto dd
	}
	d4 = d3
de:
	mE = m.G1
	if mE == 0 {
		goto df
	}
	d5 = d4
dg:
	mG = m.G1
	if base.B2i32(mG == 0)|base.B2i32(k == 33) != 0 {
		goto dh
	}
	fh = d5
di:
	mJ = m.G1
	if mJ == 0 {
		goto dj
	}
	ha = fh
dk:
	hb = ha
dl:
	mO = m.G1
	if mO == 0 {
		goto dm
	}
	d6 = hb
dn:
	mQ = m.G1
	if base.B2i32(mQ == 0)|base.B2i32(k == 34) != 0 {
		goto do
	}
dp:
	bL = d6
dq:
	mS = m.G1
	if mS == 0 {
		goto dr
	}
	d7 = bK
ds:
	mU = m.G1
	if mU == 0 {
		goto dt
	}
	d8 = d7
du:
	mW = m.G1
	if base.B2i32(mW == 0)|base.B2i32(k == 35) != 0 {
		goto dv
	}
	fi = d8
dw:
	mZ = m.G1
	if mZ == 0 {
		goto dx
	}
	hd = fi
dy:
	he = hd
dz:
	m4 = m.G1
	if m4 == 0 {
		goto dA
	}
	d9 = he
dB:
	m6 = m.G1
	if base.B2i32(m6 == 0)|base.B2i32(k == 36) != 0 {
		goto dC
	}
dD:
	m8 = m.G1
	if m8 == 0 {
		goto dE
	}
	cl = d9
dF:
	na = m.G1
	if base.B2i32(na == 0)|base.B2i32(k == 37) != 0 {
		goto dG
	}
dH:
	nc = m.G1
	if nc == 0 {
		goto dI
	}
dJ:
	ea = cl
	aA = bL
	al = i
	am = j
	fj = N
	aB = k
	ac = d
	aC = f
	cm = e
	aD = c
	aE = g
	aF = h
	aG = O
	aH = P
	aI = Q
	aJ = R
	aK = S
	aP = T
dK:
	nd = m.G1
	if base.B2i32(nd == 0)|base.B2i32(aB == 38) != 0 {
		goto dL
	}
	eb = fj
dM:
	ng = m.G1
	if eb != 0 {
		goto dN
	}
	hf = 1
dO:
	if hf == 0 {
		bk = ea
		bl = aA
		aX = al
		aY = am
		aL = eb
		aZ = aB
		U = ac
		a0 = aC
		bO = cm
		aM = aD
		a1 = aE
		a2 = aF
		a3 = aG
		a4 = aH
		a5 = aI
		a6 = aJ
		a7 = aK
		bb = aP
		goto d
	}
	hg = ea
	ec = eb
	ed = cm
dP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nh = m.G1
	if nh == 0 {
		goto dQ
	}
	fl = hg
dR:
	nj = m.G1
	if base.B2i32(nj == 0)|base.B2i32(aB == 39) != 0 {
		goto dS
	}
	an = ed
dT:
	nm = m.G1
	if nm == 0 {
		goto dU
	}
	fm = fl
dV:
	no = m.G1
	if base.B2i32(no == 0)|base.B2i32(aB == 40) != 0 {
		goto dW
	}
	bM = ec
dX:
	nr = m.G1
	if nr == 0 {
		goto dY
	}
	fn = fm
dZ:
	ns = m.G1
	if ns == 0 {
		bk = fn
		bl = aA
		aX = al
		aY = am
		aL = bM
		aZ = aB
		U = ac
		a0 = aC
		bO = an
		aM = aD
		a1 = aE
		a2 = aF
		a3 = aG
		a4 = aH
		a5 = aI
		a6 = aJ
		a7 = aK
		bb = aP
		goto d
	}
	cn = fn
	co = aA
	cp = al
	cq = am
	cr = bM
	cs = aB
	ct = ac
	cu = aC
	cv = an
	cw = aD
	cx = aE
	cy = aF
	cz = aG
	cA = aH
	cB = aI
	cC = aJ
	cD = aK
	c1 = aP
e:
	nt = m.G1
	if nt != 0 {
		goto d0
	}
	hm = 7
d1:
	cE = cn
	cF = co
	cG = cp
	cH = cq
	cI = hm
	cJ = cs
	bN = ct
	cK = cu
	cL = cv
	cM = cw
	cN = cx
	cO = cy
	cP = cz
	cQ = cA
	cR = cB
	cS = cC
	cT = cD
	c2 = c1
n:
	nu = m.G1
	if base.B2i32(nu == 0)|base.B2i32(cJ == 41) != 0 {
		goto d2
	}
d3:
	nw = m.G1
	if nw == 0 {
		goto d4
	}
d5:
	bk = cE
	bl = cF
	aX = cG
	aY = cH
	aL = cI
	aZ = cJ
	U = bN
	a0 = cK
	bO = cL
	aM = cM
	a1 = cN
	a2 = cO
	a3 = cP
	a4 = cQ
	a5 = cR
	a6 = cS
	a7 = cT
	bb = c2
d:
	nx = m.G1
	if nx == 0 {
		goto d6
	}
	ee = bO
d7:
	nz = m.G1
	if base.B2i32(nz == 0)|base.B2i32(aZ == 42) != 0 {
		goto d8
	}
d9:
	nB = m.G1
	if nB == 0 {
		goto ea
	}
	eg = bk
	fo = bl
	eh = ee
eb:
	nF = m.G1
	if nF == 0 {
		goto ec
	}
	ei = eg
ed:
	nH = m.G1
	if base.B2i32(nH == 0)|base.B2i32(aZ == 43) != 0 {
		goto ee
	}
	fp = eh
ef:
	nK = m.G1
	if nK == 0 {
		goto eg
	}
	hq = ei
eh:
	hr = hq
	hs = fp
ei:
	nP = m.G1
	if nP == 0 {
		goto ej
	}
	fq = hr
ek:
	nR = m.G1
	if base.B2i32(nR == 0)|base.B2i32(aZ == 44) != 0 {
		goto el
	}
em:
	ej = aL
	ek = aM
o:
	nT = m.G1
	if nT == 0 {
		goto en
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC - 72
	hD = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(hD)))
	hE = *(*int32)(unsafe.Add(a, uint32(K)))
	hF = *(*int32)(unsafe.Add(a, uint32(K)+8))
	hG = *(*int32)(unsafe.Add(a, uint32(K)+12))
	hH = *(*int32)(unsafe.Add(a, uint32(K)+16))
	hI = *(*int32)(unsafe.Add(a, uint32(K)+20))
	n3 = *(*int64)(unsafe.Add(a, uint32(K)+24))
	hJ = *(*int32)(unsafe.Add(a, uint32(K)+32))
	hK = *(*int32)(unsafe.Add(a, uint32(K)+36))
	hL = *(*int32)(unsafe.Add(a, uint32(K)+40))
	hM = *(*int32)(unsafe.Add(a, uint32(K)+44))
	hN = *(*int32)(unsafe.Add(a, uint32(K)+48))
	hO = *(*int32)(unsafe.Add(a, uint32(K)+52))
	hP = *(*int32)(unsafe.Add(a, uint32(K)+56))
	hQ = *(*int32)(unsafe.Add(a, uint32(K)+60))
	hR = *(*int32)(unsafe.Add(a, uint32(K)+64))
	hS = *(*int32)(unsafe.Add(a, uint32(K)+68))
	hT = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bc = hE
	ad = hT
	i = hF
	j = hG
	ex = hH
	fG = hI
	bS = hJ
	fH = hK
	fI = hL
	c3 = hM
	aQ = hN
	E = hO
	F = hP
	G = hQ
	H = hR
	I = hS
	el = n3
	goto A
a:
	nU = m.G2
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	*(*int32)(unsafe.Add(a, uint32(nV))) = C
	nW = m.G2
	nX = m.G2
	nY = *(*int32)(unsafe.Add(a, uint32(nX)))
	*(*int32)(unsafe.Add(a, uint32(nW))) = nY + 4
	nZ = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(nZ)))
	*(*int32)(unsafe.Add(a, uint32(L))) = l
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = r
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(L)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(L)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(L)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(L)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(L)+48)) = w
	*(*int32)(unsafe.Add(a, uint32(L)+52)) = x
	*(*int32)(unsafe.Add(a, uint32(L)+56)) = y
	*(*int32)(unsafe.Add(a, uint32(L)+60)) = z
	*(*int32)(unsafe.Add(a, uint32(L)+64)) = A
	*(*int32)(unsafe.Add(a, uint32(L)+68)) = B
	n0 = m.G2
	n1 = m.G2
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)))
	*(*int32)(unsafe.Add(a, uint32(n0))) = n2 + 72
	m.StepsLeft = b
	return 0
B:
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX - 4
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	k = h0
	goto C
D:
	h2 = m.G0
	fJ = h2 - 16
	m.G0 = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(bc)))
	h3 = *(*int32)(unsafe.Add(a, uint32(fK)+12))
	c4 = h3
	e = fK
	c = fJ
	goto E
F:
	m.StepsLeft = b - 1
	h5 = Fn2795(m, e)
	a = m.M
	b = m.StepsLeft
	h6 = m.G1
	if h6 == 1 {
		l = bc
		n = ad
		o = i
		p = j
		q = ex
		r = c4
		s = bS
		t = e
		u = c
		v = c3
		w = aQ
		x = E
		y = F
		z = G
		A = H
		B = I
		D = el
		C = 0
		goto a
	}
	c5 = h5
	goto G
H:
	if c5 != 0 {
		ej = c5
		ek = c
		goto o
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(c4)+16))
	h9 = *(*int32)(unsafe.Add(a, _consts[46]))
	bT = h9
	bU = h8
	goto I
J:
	fM = ia
	goto K
L:
	m.StepsLeft = b - 1
	ic = Fn1661(m)
	a = m.M
	b = m.StepsLeft
	fN = 1
	id = m.G1
	if id == fN {
		l = bc
		n = ad
		o = i
		p = j
		q = bT
		r = bU
		s = bS
		t = e
		u = c
		v = c3
		w = aQ
		x = E
		y = F
		z = G
		A = H
		B = I
		D = el
		C = fN
		goto a
	}
	c6 = ic
	goto M
N:
	ig = base.B2i32(c6 == 0)
	if c6 == 0 {
		ey = ig
		goto v
	}
	ej = 7
	ek = c
	goto o
O:
	fO = bU << 2
	fP = fO + 120
	ez = fO
	bV = fP
	em = base.I64_extend_i32_u(fP)
	goto P
Q:
	m.StepsLeft = b - 1
	ij = Fn1662(m, em)
	a = m.M
	b = m.StepsLeft
	ik = m.G1
	if ik == 1 {
		l = bc
		n = ad
		o = i
		p = j
		q = ez
		r = bU
		s = bS
		t = e
		u = c
		v = bV
		w = aQ
		x = E
		y = F
		z = G
		A = H
		B = I
		D = em
		C = 2
		goto a
	}
	d = ij
	goto R
S:
	if d == 0 {
		goto eo
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if bV != 0 {
		goto ep
	}
eq:
	fQ = d + 120
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = fQ
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 9223372036854775807
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = int64(-9223372036854775807 - 1)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	im = *(*int32)(unsafe.Add(a, uint32(c7)+52))
	*(*int32)(unsafe.Add(a, uint32(c7)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = im
	n4 = *(*int64)(unsafe.Add(a, uint32(c7)+32))
	fr = n4 + 1
	*(*int64)(unsafe.Add(a, uint32(c7)+32)) = fr
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = fr
	in = *(*int32)(unsafe.Add(a, uint32(bc)+52))
	fR = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = fR
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	c8 = base.B2i32(ad < fR)
	J = 25
	af = fQ
	g = in
	aN = fr
	goto T
eo:
	ej = 7
	ek = c
	goto o
ep:
	base.MemoryFill(m, d, int32(0), bV)
	goto eq
U:
	if c8 != 0 {
		cE = c8
		cF = ad
		cG = i
		cH = j
		cI = J
		cJ = k
		bN = d
		cK = af
		cL = e
		cM = c
		cN = g
		cO = aQ
		cP = E
		cQ = F
		cR = G
		cS = H
		cT = I
		c2 = aN
		goto n
	}
	ip = base.B2i32(g == 0)
	if g == 0 {
		cE = ip
		cF = ad
		cG = i
		cH = j
		cI = J
		cJ = k
		bN = d
		cK = af
		cL = e
		cM = c
		cN = g
		cO = aQ
		cP = E
		cQ = F
		cR = G
		cS = H
		cT = I
		c2 = aN
		goto n
	}
	fS = *(*int32)(unsafe.Add(a, uint32(g)+16))
	iq = base.B2i32(fS <= ad)
	if fS <= ad {
		cE = iq
		cF = ad
		cG = i
		cH = j
		cI = J
		cJ = k
		bN = d
		cK = af
		cL = e
		cM = c
		cN = g
		cO = aQ
		cP = E
		cQ = F
		cR = G
		cS = H
		cT = I
		c2 = aN
		goto n
	}
	fT = ad << 2
	ir = *(*int32)(unsafe.Add(a, uint32(g)+20))
	is = *(*int32)(unsafe.Add(a, uint32(fT+ir)))
	it = *(*int32)(unsafe.Add(a, _consts[46]))
	bW = it
	bd = fT
	h = is
	goto V
W:
	fU = iu
	goto X
Y:
	iv = m.G1
	if base.B2i32(iv == 0)|base.B2i32(k == 3) != 0 {
		goto er
	}
	c9 = bW
es:
	iy = m.G1
	if c9 != 0 {
		goto et
	}
	fV = 1
eu:
	if fV == 0 {
		cn = c9
		co = bd
		cp = i
		cq = j
		cr = J
		cs = k
		ct = d
		cu = af
		cv = e
		cw = c
		cx = g
		cy = h
		cz = E
		cA = F
		cB = G
		cC = H
		cD = I
		c1 = aN
		goto e
	}
	fW = c9
	goto Z
er:
	m.StepsLeft = b - 1
	iw = Fn1661(m)
	a = m.M
	b = m.StepsLeft
	ix = m.G1
	if ix == 1 {
		l = bW
		n = bd
		o = i
		p = j
		q = J
		r = d
		s = af
		t = e
		u = c
		v = g
		w = h
		x = E
		y = F
		z = G
		A = H
		B = I
		D = aN
		C = 3
		goto a
	}
	c9 = iw
	goto es
et:
	fV = iy
	goto eu
aa:
	iA = *(*int32)(unsafe.Add(a, _consts[41]))
	da = base.B2i32(iA == 0)
	goto ab
ac:
	if da != 0 {
		fZ = da
		dd = bd
		eC = af
		eo = aN
		goto ap
	}
	iC = *(*int32)(unsafe.Add(a, _consts[47]))
	db = iC
	goto ad
ae:
	m.StepsLeft = b - 1
	iE = m.T0[db].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	b = m.StepsLeft
	iF = m.G1
	if iF == 1 {
		l = db
		n = bd
		o = i
		p = j
		q = J
		r = d
		s = af
		t = e
		u = c
		v = g
		w = h
		x = E
		y = F
		z = G
		A = H
		B = I
		D = aN
		C = 4
		goto a
	}
	bu = iE
	goto af
ag:
	iH = *(*int32)(unsafe.Add(a, _consts[48]))
	if uint32(iH) <= 23 {
		goto ev
	}
ew:
	fs = *(*int64)(unsafe.Add(a, _consts[49]))
	if fs <= 0 {
		en = fs
		goto p
	}
	ht = base.I64_extend_i32_s(bu)
	bP = int64(*(*uint32)(unsafe.Add(a, _consts[43])))
	if fs-ht <= bP {
		goto ex
	}
	*(*int32)(unsafe.Add(a, _consts[50])) = 0
	en = bP
p:
	iI = *(*int32)(unsafe.Add(a, _consts[51]))
	bv = iI
	bm = en
	goto ah
ev:
	*(*int32)(unsafe.Add(a, _consts[48])) = 24
	goto ew
ex:
	*(*int32)(unsafe.Add(a, _consts[50])) = 1
	hu = *(*int64)(unsafe.Add(a, _consts[52]))
	if hu == 0 {
		en = bP
		goto p
	}
	if bP < hu-ht {
		en = bP
		goto p
	}
	cn = bu
	co = bd
	cp = i
	cq = j
	cr = J
	cs = k
	ct = d
	cu = af
	cv = e
	cw = c
	cx = g
	cy = h
	cz = E
	cA = F
	cB = G
	cC = H
	cD = I
	c1 = bP
	goto e
ai:
	m.StepsLeft = b - 1
	iK = m.T0[bv].(func(*base.Module, int32) int32)(m, bu)
	a = m.M
	b = m.StepsLeft
	iL = m.G1
	if iL == 1 {
		l = bu
		n = bv
		o = i
		p = j
		q = J
		r = d
		s = af
		t = e
		u = c
		v = g
		w = h
		x = E
		y = F
		z = G
		A = H
		B = I
		D = bm
		C = 5
		goto a
	}
	ao = iK
	goto aj
ak:
	iN = base.B2i32(ao == 0)
	if ao == 0 {
		cn = iN
		co = bv
		cp = i
		cq = j
		cr = J
		cs = k
		ct = d
		cu = ao
		cv = e
		cw = c
		cx = g
		cy = h
		cz = E
		cA = F
		cB = G
		cC = H
		cD = I
		c1 = bm
		goto e
	}
	iO = *(*int32)(unsafe.Add(a, _consts[42]))
	dc = iO
	goto al
am:
	m.StepsLeft = b - 1
	iQ = m.T0[dc].(func(*base.Module, int32) int32)(m, ao)
	a = m.M
	b = m.StepsLeft
	iR = m.G1
	if iR == 1 {
		l = dc
		n = bv
		o = i
		p = j
		q = J
		r = d
		s = ao
		t = e
		u = c
		v = g
		w = h
		x = E
		y = F
		z = G
		A = H
		B = I
		D = bm
		C = 6
		goto a
	}
	eA = iQ
	goto an
ao:
	iT = 18705640
	iU = *(*int32)(unsafe.Add(a, _consts[43]))
	eB = iU + eA
	*(*int32)(unsafe.Add(a, _consts[43])) = eB
	iV = *(*int32)(unsafe.Add(a, _consts[53]))
	if uint32(iV) < uint32(eB) {
		goto ey
	}
ez:
	iW = 18705676
	iX = *(*int32)(unsafe.Add(a, _consts[44]))
	bw = iX + 1
	*(*int32)(unsafe.Add(a, _consts[44])) = bw
	fX = *(*int32)(unsafe.Add(a, _consts[54]))
	fY = base.B2i32(uint32(bw) <= uint32(fX))
	if uint32(bw) <= uint32(fX) {
		eD = bw
		be = fY
		f = ao
		bn = bm
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = bw
	eD = bw
	be = fY
	f = ao
	bn = bm
	goto w
ey:
	*(*int32)(unsafe.Add(a, _consts[53])) = eB
	goto ez
aq:
	iZ = *(*int32)(unsafe.Add(a, _consts[51]))
	de = iZ
	goto ar
as:
	m.StepsLeft = b - 1
	i1 = m.T0[de].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	b = m.StepsLeft
	i2 = m.G1
	if i2 == 1 {
		l = de
		n = dd
		o = i
		p = j
		q = J
		r = d
		s = eC
		t = e
		u = c
		v = g
		w = h
		x = E
		y = F
		z = G
		A = H
		B = I
		D = eo
		C = 7
		goto a
	}
	bX = i1
	goto at
au:
	f0 = base.B2i32(bX == 0)
	if bX == 0 {
		cn = f0
		co = dd
		cp = i
		cq = j
		cr = J
		cs = k
		ct = d
		cu = bX
		cv = e
		cw = c
		cx = g
		cy = h
		cz = E
		cA = F
		cB = G
		cC = H
		cD = I
		c1 = eo
		goto e
	}
	f1 = f0
	goto av
aw:
	ft = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ft
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ft
	*(*int64)(unsafe.Add(a, uint32(f))) = ft
	i5 = *(*int32)(unsafe.Add(a, _consts[46]))
	bY = i5
	goto ax
ay:
	f2 = i6
	goto az
aA:
	i7 = m.G1
	if base.B2i32(i7 == 0)|base.B2i32(k == 8) != 0 {
		goto eA
	}
	df = bY
eB:
	ja = m.G1
	if df != 0 {
		goto eC
	}
	f3 = 1
eD:
	if f3 == 0 {
		bZ = df
		b0 = be
		cU = bn
		goto g
	}
	f4 = df
	goto aB
eA:
	m.StepsLeft = b - 1
	i8 = Fn1661(m)
	a = m.M
	b = m.StepsLeft
	i9 = m.G1
	if i9 == 1 {
		l = bY
		n = be
		o = i
		p = j
		q = J
		r = d
		s = f
		t = e
		u = c
		v = g
		w = h
		x = E
		y = F
		z = G
		A = H
		B = I
		D = bn
		C = 8
		goto a
	}
	df = i8
	goto eB
eC:
	f3 = ja
	goto eD
aC:
	jc = *(*int32)(unsafe.Add(a, _consts[41]))
	dg = base.B2i32(jc == 0)
	goto aD
aE:
	if dg != 0 {
		f7 = dg
		dk = be
		eq = bn
		goto aR
	}
	je = *(*int32)(unsafe.Add(a, _consts[47]))
	dh = je
	goto aF
aG:
	m.StepsLeft = b - 1
	jg = m.T0[dh].(func(*base.Module, int32) int32)(m, 4)
	a = m.M
	b = m.StepsLeft
	jh = m.G1
	if jh == 1 {
		l = dh
		n = be
		o = i
		p = j
		q = J
		r = d
		s = f
		t = e
		u = c
		v = g
		w = h
		x = E
		y = F
		z = G
		A = H
		B = I
		D = bn
		C = 9
		goto a
	}
	bx = jg
	goto aH
aI:
	jj = *(*int32)(unsafe.Add(a, _consts[48]))
	if uint32(jj) <= 3 {
		goto eE
	}
eF:
	fu = *(*int64)(unsafe.Add(a, _consts[49]))
	if fu <= 0 {
		ep = fu
		goto q
	}
	fv = base.I64_extend_i32_s(bx)
	bo = int64(*(*uint32)(unsafe.Add(a, _consts[43])))
	if fu-fv <= bo {
		goto eG
	}
	*(*int32)(unsafe.Add(a, _consts[50])) = 0
	ep = bo
q:
	jl = *(*int32)(unsafe.Add(a, _consts[51]))
	di = jl
	bp = ep
	goto aJ
eE:
	*(*int32)(unsafe.Add(a, _consts[48])) = 4
	goto eF
eG:
	*(*int32)(unsafe.Add(a, _consts[50])) = 1
	fw = *(*int64)(unsafe.Add(a, _consts[52]))
	if fw == 0 {
		ep = bo
		goto q
	}
	jk = base.B2i32(bo < fw-fv)
	if bo < fw-fv {
		ep = bo
		goto q
	}
	bZ = bx
	b0 = jk
	cU = bo
	goto g
aK:
	m.StepsLeft = b - 1
	jn = m.T0[di].(func(*base.Module, int32) int32)(m, bx)
	a = m.M
	b = m.StepsLeft
	jo = m.G1
	if jo == 1 {
		l = bx
		n = di
		o = i
		p = j
		q = J
		r = d
		s = f
		t = e
		u = c
		v = g
		w = h
		x = E
		y = F
		z = G
		A = H
		B = I
		D = bp
		C = 10
		goto a
	}
	ap = jn
	goto aL
aM:
	jq = base.B2i32(ap == 0)
	if ap == 0 {
		bZ = ap
		b0 = jq
		cU = bp
		goto g
	}
	jr = *(*int32)(unsafe.Add(a, _consts[42]))
	dj = jr
	goto aN
aO:
	m.StepsLeft = b - 1
	jt = m.T0[dj].(func(*base.Module, int32) int32)(m, ap)
	a = m.M
	b = m.StepsLeft
	ju = m.G1
	if ju == 1 {
		l = ap
		n = dj
		o = i
		p = j
		q = J
		r = d
		s = f
		t = e
		u = c
		v = g
		w = h
		x = E
		y = F
		z = G
		A = H
		B = I
		D = bp
		C = 11
		goto a
	}
	eE = jt
	goto aP
aQ:
	jw = 18705640
	jx = *(*int32)(unsafe.Add(a, _consts[43]))
	eF = jx + eE
	*(*int32)(unsafe.Add(a, _consts[43])) = eF
	jy = *(*int32)(unsafe.Add(a, _consts[53]))
	if uint32(jy) < uint32(eF) {
		goto eH
	}
eI:
	jz = 18705676
	jA = *(*int32)(unsafe.Add(a, _consts[44]))
	by = jA + 1
	*(*int32)(unsafe.Add(a, _consts[44])) = by
	f5 = *(*int32)(unsafe.Add(a, _consts[54]))
	f6 = base.B2i32(uint32(by) <= uint32(f5))
	if uint32(by) <= uint32(f5) {
		bz = ap
		aR = by
		ah = f6
		a8 = bp
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = by
	bz = ap
	aR = by
	ah = f6
	a8 = bp
	goto f
eH:
	*(*int32)(unsafe.Add(a, _consts[53])) = eF
	goto eI
aS:
	jC = *(*int32)(unsafe.Add(a, _consts[51]))
	dl = jC
	goto aT
aU:
	m.StepsLeft = b - 1
	jE = m.T0[dl].(func(*base.Module, int32) int32)(m, 4)
	a = m.M
	b = m.StepsLeft
	jF = m.G1
	if jF == 1 {
		l = dl
		n = dk
		o = i
		p = j
		q = J
		r = d
		s = f
		t = e
		u = c
		v = g
		w = h
		x = E
		y = F
		z = G
		A = H
		B = I
		D = eq
		C = 12
		goto a
	}
	dm = jE
	goto aV
aW:
	f8 = jG
	goto aX
aY:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 0
	aW = bZ
	az = b0
	N = 7
	O = E
	P = F
	Q = G
	R = H
	S = I
	T = cU
	goto b
aZ:
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = bz
	jJ = *(*int32)(unsafe.Add(a, _consts[46]))
	b1 = jJ
	goto a0
a1:
	f9 = jK
	goto a2
a3:
	jL = m.G1
	if base.B2i32(jL == 0)|base.B2i32(k == 13) != 0 {
		goto eJ
	}
	dn = b1
eK:
	jO = m.G1
	if dn != 0 {
		goto eL
	}
	ga = 1
eM:
	if ga == 0 {
		b2 = dn
		b3 = aR
		cV = a8
		goto i
	}
	gb = dn
	goto a4
eJ:
	m.StepsLeft = b - 1
	jM = Fn1661(m)
	a = m.M
	b = m.StepsLeft
	jN = m.G1
	if jN == 1 {
		l = b1
		n = aR
		o = i
		p = j
		q = ah
		r = d
		s = f
		t = e
		u = c
		v = g
		w = h
		x = E
		y = F
		z = G
		A = H
		B = I
		D = a8
		C = 13
		goto a
	}
	dn = jM
	goto eK
eL:
	ga = jO
	goto eM
a5:
	jQ = *(*int32)(unsafe.Add(a, _consts[41]))
	do = base.B2i32(jQ == 0)
	goto a6
a7:
	if do != 0 {
		ge = do
		ds = aR
		es = a8
		goto bk
	}
	jS = *(*int32)(unsafe.Add(a, _consts[47]))
	dp = jS
	goto a8
a9:
	m.StepsLeft = b - 1
	jU = m.T0[dp].(func(*base.Module, int32) int32)(m, 44)
	a = m.M
	b = m.StepsLeft
	jV = m.G1
	if jV == 1 {
		l = dp
		n = aR
		o = i
		p = j
		q = ah
		r = d
		s = f
		t = e
		u = c
		v = g
		w = h
		x = E
		y = F
		z = G
		A = H
		B = I
		D = a8
		C = 14
		goto a
	}
	bA = jU
	goto ba
bb:
	jX = *(*int32)(unsafe.Add(a, _consts[48]))
	if uint32(jX) <= 43 {
		goto eN
	}
eO:
	fx = *(*int64)(unsafe.Add(a, _consts[49]))
	if fx <= 0 {
		er = fx
		goto r
	}
	fy = base.I64_extend_i32_s(bA)
	bq = int64(*(*uint32)(unsafe.Add(a, _consts[43])))
	if fx-fy <= bq {
		goto eP
	}
	*(*int32)(unsafe.Add(a, _consts[50])) = 0
	er = bq
r:
	jZ = *(*int32)(unsafe.Add(a, _consts[51]))
	dq = jZ
	br = er
	goto bc
eN:
	*(*int32)(unsafe.Add(a, _consts[48])) = 44
	goto eO
eP:
	*(*int32)(unsafe.Add(a, _consts[50])) = 1
	fz = *(*int64)(unsafe.Add(a, _consts[52]))
	if fz == 0 {
		er = bq
		goto r
	}
	jY = base.B2i32(bq < fz-fy)
	if bq < fz-fy {
		er = bq
		goto r
	}
	b2 = bA
	b3 = jY
	cV = bq
	goto i
bd:
	m.StepsLeft = b - 1
	j1 = m.T0[dq].(func(*base.Module, int32) int32)(m, bA)
	a = m.M
	b = m.StepsLeft
	j2 = m.G1
	if j2 == 1 {
		l = bA
		n = dq
		o = i
		p = j
		q = ah
		r = d
		s = f
		t = e
		u = c
		v = g
		w = h
		x = E
		y = F
		z = G
		A = H
		B = I
		D = br
		C = 15
		goto a
	}
	aq = j1
	goto be
bf:
	j4 = base.B2i32(aq == 0)
	if aq == 0 {
		b2 = aq
		b3 = j4
		cV = br
		goto i
	}
	j5 = *(*int32)(unsafe.Add(a, _consts[42]))
	dr = j5
	goto bg
bh:
	m.StepsLeft = b - 1
	j7 = m.T0[dr].(func(*base.Module, int32) int32)(m, aq)
	a = m.M
	b = m.StepsLeft
	j8 = m.G1
	if j8 == 1 {
		l = aq
		n = dr
		o = i
		p = j
		q = ah
		r = d
		s = f
		t = e
		u = c
		v = g
		w = h
		x = E
		y = F
		z = G
		A = H
		B = I
		D = br
		C = 16
		goto a
	}
	eG = j7
	goto bi
bj:
	ka = 18705640
	kb = *(*int32)(unsafe.Add(a, _consts[43]))
	eH = kb + eG
	*(*int32)(unsafe.Add(a, _consts[43])) = eH
	kc = *(*int32)(unsafe.Add(a, _consts[53]))
	if uint32(kc) < uint32(eH) {
		goto eQ
	}
eR:
	kd = 18705676
	ke = *(*int32)(unsafe.Add(a, _consts[44]))
	bB = ke + 1
	*(*int32)(unsafe.Add(a, _consts[44])) = bB
	gc = *(*int32)(unsafe.Add(a, _consts[54]))
	gd = base.B2i32(uint32(bB) <= uint32(gc))
	if uint32(bB) <= uint32(gc) {
		ag = aq
		aS = bB
		ai = gd
		a9 = br
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = bB
	ag = aq
	aS = bB
	ai = gd
	a9 = br
	goto h
eQ:
	*(*int32)(unsafe.Add(a, _consts[53])) = eH
	goto eR
bl:
	kg = *(*int32)(unsafe.Add(a, _consts[51]))
	dt = kg
	goto bm
bn:
	m.StepsLeft = b - 1
	ki = m.T0[dt].(func(*base.Module, int32) int32)(m, 44)
	a = m.M
	b = m.StepsLeft
	kj = m.G1
	if kj == 1 {
		l = dt
		n = ds
		o = i
		p = j
		q = ah
		r = d
		s = f
		t = e
		u = c
		v = g
		w = h
		x = E
		y = F
		z = G
		A = H
		B = I
		D = es
		C = 17
		goto a
	}
	du = ki
	goto bo
bp:
	gf = kk
	goto bq
br:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	aW = b2
	az = b3
	N = 7
	O = E
	P = F
	Q = G
	R = H
	S = I
	T = cV
	goto b
bs:
	*(*int32)(unsafe.Add(a, uint32(ag)+40)) = 0
	cW = 0
	*(*int64)(unsafe.Add(a, uint32(ag)+32)) = cW
	*(*int64)(unsafe.Add(a, uint32(ag)+24)) = cW
	*(*int64)(unsafe.Add(a, uint32(ag)+16)) = cW
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = cW
	*(*int64)(unsafe.Add(a, uint32(ag))) = cW
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ag
	kn = *(*int32)(unsafe.Add(a, _consts[46]))
	b4 = kn
	goto bt
bu:
	gg = ko
	goto bv
bw:
	kp = m.G1
	if base.B2i32(kp == 0)|base.B2i32(k == 18) != 0 {
		goto eS
	}
	dv = b4
eT:
	ks = m.G1
	if dv != 0 {
		goto eU
	}
	gh = 1
eV:
	if gh == 0 {
		dD = dv
		b5 = aS
		cX = a9
		goto k
	}
	gi = dv
	goto bx
eS:
	m.StepsLeft = b - 1
	kq = Fn1661(m)
	a = m.M
	b = m.StepsLeft
	kr = m.G1
	if kr == 1 {
		l = b4
		n = aS
		o = i
		p = j
		q = ai
		r = d
		s = f
		t = e
		u = c
		v = g
		w = h
		x = E
		y = F
		z = G
		A = H
		B = I
		D = a9
		C = 18
		goto a
	}
	dv = kq
	goto eT
eU:
	gh = ks
	goto eV
by:
	ku = *(*int32)(unsafe.Add(a, _consts[41]))
	dw = base.B2i32(ku == 0)
	goto bz
bA:
	if dw != 0 {
		gl = dw
		dA = aS
		eu = a9
		goto bN
	}
	kw = *(*int32)(unsafe.Add(a, _consts[47]))
	dx = kw
	goto bB
bC:
	m.StepsLeft = b - 1
	ky = m.T0[dx].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	b = m.StepsLeft
	kz = m.G1
	if kz == 1 {
		l = dx
		n = aS
		o = i
		p = j
		q = ai
		r = d
		s = f
		t = e
		u = c
		v = g
		w = h
		x = E
		y = F
		z = G
		A = H
		B = I
		D = a9
		C = 19
		goto a
	}
	bC = ky
	goto bD
bE:
	kB = *(*int32)(unsafe.Add(a, _consts[48]))
	if uint32(kB) <= 19 {
		goto eW
	}
eX:
	fA = *(*int64)(unsafe.Add(a, _consts[49]))
	if fA <= 0 {
		et = fA
		goto s
	}
	fB = base.I64_extend_i32_s(bC)
	bs = int64(*(*uint32)(unsafe.Add(a, _consts[43])))
	if fA-fB <= bs {
		goto eY
	}
	*(*int32)(unsafe.Add(a, _consts[50])) = 0
	et = bs
s:
	kD = *(*int32)(unsafe.Add(a, _consts[51]))
	dy = kD
	bt = et
	goto bF
eW:
	*(*int32)(unsafe.Add(a, _consts[48])) = 20
	goto eX
eY:
	*(*int32)(unsafe.Add(a, _consts[50])) = 1
	fC = *(*int64)(unsafe.Add(a, _consts[52]))
	if fC == 0 {
		et = bs
		goto s
	}
	kC = base.B2i32(bs < fC-fB)
	if bs < fC-fB {
		et = bs
		goto s
	}
	dD = bC
	b5 = kC
	cX = bs
	goto k
bG:
	m.StepsLeft = b - 1
	kF = m.T0[dy].(func(*base.Module, int32) int32)(m, bC)
	a = m.M
	b = m.StepsLeft
	kG = m.G1
	if kG == 1 {
		l = bC
		n = dy
		o = i
		p = j
		q = ai
		r = d
		s = f
		t = e
		u = c
		v = g
		w = h
		x = E
		y = F
		z = G
		A = H
		B = I
		D = bt
		C = 20
		goto a
	}
	ar = kF
	goto bH
bI:
	kI = base.B2i32(ar == 0)
	if ar == 0 {
		dD = ar
		b5 = kI
		cX = bt
		goto k
	}
	kJ = *(*int32)(unsafe.Add(a, _consts[42]))
	dz = kJ
	goto bJ
bK:
	m.StepsLeft = b - 1
	kL = m.T0[dz].(func(*base.Module, int32) int32)(m, ar)
	a = m.M
	b = m.StepsLeft
	kM = m.G1
	if kM == 1 {
		l = ar
		n = dz
		o = i
		p = j
		q = ai
		r = d
		s = f
		t = e
		u = c
		v = g
		w = h
		x = E
		y = F
		z = G
		A = H
		B = I
		D = bt
		C = 21
		goto a
	}
	eI = kL
	goto bL
bM:
	kO = 18705640
	kP = *(*int32)(unsafe.Add(a, _consts[43]))
	eJ = kP + eI
	*(*int32)(unsafe.Add(a, _consts[43])) = eJ
	kQ = *(*int32)(unsafe.Add(a, _consts[53]))
	if uint32(kQ) < uint32(eJ) {
		goto eZ
	}
e0:
	kR = 18705676
	kS = *(*int32)(unsafe.Add(a, _consts[44]))
	bD = kS + 1
	*(*int32)(unsafe.Add(a, _consts[44])) = bD
	gj = *(*int32)(unsafe.Add(a, _consts[54]))
	gk = base.B2i32(uint32(bD) <= uint32(gj))
	if uint32(bD) <= uint32(gj) {
		aT = ar
		dE = bD
		bE = gk
		ba = bt
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = bD
	aT = ar
	dE = bD
	bE = gk
	ba = bt
	goto j
eZ:
	*(*int32)(unsafe.Add(a, _consts[53])) = eJ
	goto e0
bO:
	kU = *(*int32)(unsafe.Add(a, _consts[51]))
	dB = kU
	goto bP
bQ:
	m.StepsLeft = b - 1
	kW = m.T0[dB].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	b = m.StepsLeft
	kX = m.G1
	if kX == 1 {
		l = dB
		n = dA
		o = i
		p = j
		q = ai
		r = d
		s = f
		t = e
		u = c
		v = g
		w = h
		x = E
		y = F
		z = G
		A = H
		B = I
		D = eu
		C = 22
		goto a
	}
	dC = kW
	goto bR
bS:
	gm = kY
	goto bT
bU:
	gn = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(gn)+32)) = 0
	aW = gn
	az = b5
	N = 7
	O = E
	P = F
	Q = G
	R = H
	S = I
	T = cX
	goto b
bV:
	gp = 0
	*(*int32)(unsafe.Add(a, uint32(aT)+16)) = gp
	hv = 0
	*(*int64)(unsafe.Add(a, uint32(aT)+8)) = hv
	*(*int64)(unsafe.Add(a, uint32(aT))) = hv
	gq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(gq)+32)) = aT
	dF = base.B2i32(h == gp)
	eK = gq
	goto bW
bX:
	if dF != 0 {
		dI = dF
		ca = eK
		cb = bE
		cc = E
		ae = ba
		goto l
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(h)))
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)+32))
	b6 = *(*int32)(unsafe.Add(a, uint32(k3)+4))
	k4 = base.B2i32(b6 == 0)
	if b6 == 0 {
		dI = k4
		ca = b6
		cb = bE
		cc = E
		ae = ba
		goto l
	}
	k5 = *(*int32)(unsafe.Add(a, _consts[46]))
	k6 = *(*int32)(unsafe.Add(a, uint32(b6)))
	gr = 2
	k7 = base.I32_div_s(k6+gr, gr)
	aj = k7 << 3
	b7 = b6
	b8 = k5
	goto bY
bZ:
	gs = k8
	goto b0
b1:
	k9 = m.G1
	if base.B2i32(k9 == 0)|base.B2i32(k == 23) != 0 {
		goto e1
	}
	dG = b8
e2:
	lc = m.G1
	if dG != 0 {
		goto e3
	}
	gt = 1
e4:
	if gt == 0 {
		gv = dG
		ev = ba
		goto ca
	}
	eL = dG
	goto b2
e1:
	m.StepsLeft = b - 1
	la = Fn1661(m)
	a = m.M
	b = m.StepsLeft
	lb = m.G1
	if lb == 1 {
		l = aj
		n = b7
		o = i
		p = j
		q = b8
		r = d
		s = f
		t = e
		u = c
		v = g
		w = h
		x = E
		y = F
		z = G
		A = H
		B = I
		D = ba
		C = 23
		goto a
	}
	dG = la
	goto e2
e3:
	gt = lc
	goto e4
b3:
	cY = ba
	goto b4
b5:
	m.StepsLeft = b - 1
	lf = Fn1662(m, cY)
	a = m.M
	b = m.StepsLeft
	lg = m.G1
	if lg == 1 {
		l = aj
		n = b7
		o = i
		p = j
		q = eL
		r = d
		s = f
		t = e
		u = c
		v = g
		w = h
		x = E
		y = F
		z = G
		A = H
		B = I
		D = cY
		C = 24
		goto a
	}
	dH = lf
	goto b6
b7:
	gu = lh
	goto b8
cb:
	lj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	eM = *(*int32)(unsafe.Add(a, uint32(lj)+32))
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(eM)+4)) = eN
	gw = 7
	gx = base.B2i32(aj == eN)
	if aj == eN {
		dI = gx
		ca = eM
		cb = gw
		cc = E
		ae = ev
		goto l
	}
	aW = gx
	az = eM
	N = gw
	O = E
	P = F
	Q = G
	R = H
	S = I
	T = ev
	goto b
cc:
	gy = 0
	eO = base.B2i32(aj == gy)
	if eO == gy {
		goto e5
	}
e6:
	if eO == 0 {
		goto e7
	}
e8:
	ll = *(*int32)(unsafe.Add(a, uint32(f)+8))
	gz = *(*int32)(unsafe.Add(a, uint32(ll)+32))
	*(*int32)(unsafe.Add(a, uint32(gz)+4)) = b9
	gA = gz
	gB = eO
	goto cd
e5:
	base.MemoryFill(m, b9, int32(0), aj)
	goto e6
e7:
	base.MemoryCopy(m, b9, b7, aj)
	goto e8
ce:
	ln = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dJ = base.B2i32(ln == 0)
	goto cf
cg:
	if dJ != 0 {
		gW = dJ
		gX = ca
		cf = cb
		W = cc
		X = F
		Y = G
		Z = H
		aa = I
		goto cz
	}
	gC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = gC
	gD = gC
	gE = 0
	bf = h + 20
	goto ch
cj:
	gG = *(*int32)(unsafe.Add(a, uint32(h)+16))
	lq = base.B2i32(gG <= as)
	if gG <= as {
		g3 = lq
		e1 = eP
		g4 = dK
		e2 = as
		e3 = eQ
		e4 = dL
		e5 = bf
		e6 = eR
		fE = ae
		goto c2
	}
	gH = as * 24
	eS = bf + gH
	lr = *(*int32)(unsafe.Add(a, uint32(eS)+4))
	ls = *(*int32)(unsafe.Add(a, uint32(eS)+12))
	dM = lr
	dN = ls
	aU = eS
	bg = gH
	goto ck
cl:
	m.StepsLeft = b - 1
	lu = Fn2885(m, c, 0, dM, dN, e, e)
	a = m.M
	b = m.StepsLeft
	lv = m.G1
	if lv == 1 {
		l = dM
		n = dN
		o = i
		p = j
		q = dK
		r = d
		s = f
		t = e
		u = c
		v = g
		w = h
		x = as
		y = aU
		z = dL
		A = bf
		B = bg
		D = ae
		C = 25
		goto a
	}
	bF = lu
	goto cm
cn:
	gI = *(*int32)(unsafe.Add(a, uint32(aU)+20))
	gJ = 0
	dO = gI
	dP = base.B2i32(bF == gJ)
	cd = base.B2i32(gI == gJ)
	goto co
cp:
	if cd != 0 {
		dS = dO
		bH = dP
		bi = bF
		bI = cd
		goto m
	}
	if bF != 0 {
		dS = dO
		bH = dP
		bi = bF
		bI = cd
		goto m
	}
	goto cq
cs:
	lz = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	lA = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	dQ = lA
	dR = lz
	goto ct
cu:
	gM = 1
	m.StepsLeft = b - 1
	lC = Fn2885(m, c, gM, dQ, dR, e, e)
	a = m.M
	b = m.StepsLeft
	lD = m.G1
	if lD == gM {
		l = bG
		n = dQ
		o = i
		p = j
		q = dR
		r = d
		s = f
		t = e
		u = c
		v = g
		w = h
		x = as
		y = aU
		z = eT
		A = bf
		B = bg
		D = ae
		C = 26
		goto a
	}
	bh = lC
	goto cv
cw:
	eU = 0
	eV = base.B2i32(bh == eU)
	ce = *(*int32)(unsafe.Add(a, uint32(bG)+20))
	lF = base.B2i32(ce == eU)
	if ce == eU {
		dS = ce
		bH = eV
		bi = bh
		bI = lF
		goto m
	}
	gN = base.B2i32(bh == 0)
	if bh == 0 {
		bG = ce
		gK = eV
		gL = bh
		eT = gN
		goto cr
	}
	gO = ce
	gP = eV
	gQ = gN
	goto cx
cy:
	gR = 0
	gS = base.B2i32(bH == gR)
	if gS == gR {
		goto e9
	}
	eW = gS
	eX = bH
fa:
	gV = as + 1
	if bi != 0 {
		aW = eW
		az = eX
		N = bi
		O = gV
		P = aU
		Q = bI
		R = bf
		S = bg
		T = ae
		goto b
	}
	gF = eW
	eP = eX
	dK = bi
	as = gV
	eQ = aU
	dL = bI
	eR = bg
	goto ci
e9:
	lH = *(*int32)(unsafe.Add(a, uint32(c)))
	gT = bg + lH
	gU = int32(*(*uint16)(unsafe.Add(a, uint32(aU))))
	*(*uint16)(unsafe.Add(a, uint32(gT)+20)) = uint16(gU)
	eW = gT
	eX = gU
	goto fa
cA:
	lJ = *(*int32)(unsafe.Add(a, _consts[46]))
	dT = 0
	cg = lJ
	goto cB
cC:
	gY = lK
	goto cD
cE:
	m.StepsLeft = b - 1
	lM = Fn1661(m)
	a = m.M
	b = m.StepsLeft
	lN = m.G1
	if lN == 1 {
		l = dT
		n = cg
		o = i
		p = j
		q = cf
		r = d
		s = f
		t = e
		u = c
		v = g
		w = h
		x = W
		y = X
		z = Y
		A = Z
		B = aa
		D = ae
		C = 27
		goto a
	}
	dU = lM
	goto cF
cG:
	gZ = base.B2i32(dU == 0)
	if dU == 0 {
		ch = gZ
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	ab = dT
	bj = gZ
	at = W
	au = X
	av = Y
	aw = Z
	ax = aa
	aO = ae
	ay = 7
	goto c
cH:
	lQ = *(*int32)(unsafe.Add(a, _consts[41]))
	dV = base.B2i32(lQ == 0)
	goto cI
cJ:
	if dV != 0 {
		g1 = dV
		cj = ch
		dZ = cf
		cZ = ae
		goto cW
	}
	lS = *(*int32)(unsafe.Add(a, _consts[47]))
	dW = lS
	goto cK
cL:
	m.StepsLeft = b - 1
	lU = m.T0[dW].(func(*base.Module, int32) int32)(m, 44)
	a = m.M
	b = m.StepsLeft
	lV = m.G1
	if lV == 1 {
		l = dW
		n = ch
		o = i
		p = j
		q = cf
		r = d
		s = f
		t = e
		u = c
		v = g
		w = h
		x = W
		y = X
		z = Y
		A = Z
		B = aa
		D = ae
		C = 28
		goto a
	}
	bJ = lU
	goto cM
cN:
	lX = *(*int32)(unsafe.Add(a, _consts[48]))
	if uint32(lX) <= 43 {
		goto fb
	}
fc:
	fD = *(*int64)(unsafe.Add(a, _consts[49]))
	if fD <= 0 {
		ew = fD
		goto t
	}
	hx = base.I64_extend_i32_s(bJ)
	bQ = int64(*(*uint32)(unsafe.Add(a, _consts[43])))
	if fD-hx <= bQ {
		goto fd
	}
	*(*int32)(unsafe.Add(a, _consts[50])) = 0
	ew = bQ
t:
	lY = *(*int32)(unsafe.Add(a, _consts[51]))
	dX = 0
	ci = lY
	bR = ew
	goto cO
fb:
	*(*int32)(unsafe.Add(a, _consts[48])) = 44
	goto fc
fd:
	*(*int32)(unsafe.Add(a, _consts[50])) = 1
	hy = *(*int64)(unsafe.Add(a, _consts[52]))
	if hy == 0 {
		ew = bQ
		goto t
	}
	if bQ < hy-hx {
		ew = bQ
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	ab = 0
	bj = bJ
	at = W
	au = X
	av = Y
	aw = Z
	ax = aa
	aO = bQ
	ay = 7
	goto c
cP:
	m.StepsLeft = b - 1
	l4 = m.T0[ci].(func(*base.Module, int32) int32)(m, bJ)
	a = m.M
	b = m.StepsLeft
	l5 = m.G1
	if l5 == 1 {
		l = dX
		n = bJ
		o = i
		p = j
		q = ci
		r = d
		s = f
		t = e
		u = c
		v = g
		w = h
		x = W
		y = X
		z = Y
		A = Z
		B = aa
		D = bR
		C = 29
		goto a
	}
	aV = l4
	goto cQ
cR:
	if aV != 0 {
		l7 = *(*int32)(unsafe.Add(a, _consts[42]))
		dY = l7
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	ab = dX
	bj = aV
	at = W
	au = X
	av = Y
	aw = Z
	ax = aa
	aO = bR
	ay = 7
	goto c
cT:
	m.StepsLeft = b - 1
	l9 = m.T0[dY].(func(*base.Module, int32) int32)(m, aV)
	a = m.M
	b = m.StepsLeft
	ma = m.G1
	if ma == 1 {
		l = dY
		n = aV
		o = i
		p = j
		q = ci
		r = d
		s = f
		t = e
		u = c
		v = g
		w = h
		x = W
		y = X
		z = Y
		A = Z
		B = aa
		D = bR
		C = 30
		goto a
	}
	eY = l9
	goto cU
cV:
	mc = 18705640
	md = *(*int32)(unsafe.Add(a, _consts[43]))
	eZ = md + eY
	*(*int32)(unsafe.Add(a, _consts[43])) = eZ
	me = *(*int32)(unsafe.Add(a, _consts[53]))
	if uint32(me) < uint32(eZ) {
		goto fe
	}
ff:
	mf = 18705676
	mg = *(*int32)(unsafe.Add(a, _consts[44]))
	e0 = mg + 1
	*(*int32)(unsafe.Add(a, _consts[44])) = e0
	mh = *(*int32)(unsafe.Add(a, _consts[54]))
	g0 = base.B2i32(uint32(e0) <= uint32(mh))
	if g0 == 0 {
		goto fg
	}
fh:
	ak = aV
	e7 = aV
	e8 = g0
	e9 = W
	fa = X
	fb = Y
	fc = Z
	fd = aa
	fF = bR
	goto y
fe:
	*(*int32)(unsafe.Add(a, _consts[53])) = eZ
	goto ff
fg:
	*(*int32)(unsafe.Add(a, _consts[54])) = e0
	goto fh
cX:
	mj = *(*int32)(unsafe.Add(a, _consts[51]))
	d0 = mj
	goto cY
cZ:
	m.StepsLeft = b - 1
	ml = m.T0[d0].(func(*base.Module, int32) int32)(m, 44)
	a = m.M
	b = m.StepsLeft
	mm = m.G1
	if mm == 1 {
		l = d0
		n = cj
		o = i
		p = j
		q = dZ
		r = d
		s = f
		t = e
		u = c
		v = g
		w = h
		x = W
		y = X
		z = Y
		A = Z
		B = aa
		D = cZ
		C = 31
		goto a
	}
	d1 = ml
	goto c0
c1:
	if d1 != 0 {
		ak = d1
		e7 = cj
		e8 = dZ
		e9 = W
		fa = X
		fb = Y
		fc = Z
		fd = aa
		fF = cZ
		goto y
	}
	g2 = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = g2
	ab = g2
	bj = cj
	at = W
	au = X
	av = Y
	aw = Z
	ax = aa
	aO = cZ
	ay = 7
	goto c
c3:
	mp = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = mp
	bj = e1
	at = e2
	au = e3
	av = e4
	aw = e5
	ax = e6
	aO = fE
	ay = 0
	goto c
c4:
	g6 = e8
	goto c5
c6:
	if ay != 0 {
		aW = ab
		az = bj
		N = ay
		O = at
		P = au
		Q = av
		R = aw
		S = ax
		T = aO
		goto b
	}
	ms = base.B2i32(ab == 0)
	if ab == 0 {
		aW = ab
		az = ms
		N = ay
		O = at
		P = au
		Q = av
		R = aw
		S = ax
		T = aO
		goto b
	}
	fe = 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = fe
	mt = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(mt))) = ab
	ck = *(*int32)(unsafe.Add(a, uint32(f)+8))
	g7 = *(*int32)(unsafe.Add(a, uint32(ck)+32))
	*(*int32)(unsafe.Add(a, uint32(g7)+8)) = fe
	n5 = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(f))) = n5
	*(*int32)(unsafe.Add(a, uint32(ab))) = ck
	*(*int32)(unsafe.Add(a, uint32(g7)+12)) = ab
	mu = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if mu != fe {
		goto u
	}
	mv = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if mv != 0 {
		goto u
	}
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(h)+21)))
	if mw != 0 {
		goto u
	}
	ff = 4
	fg = 1276
fi:
	*(*int32)(unsafe.Add(a, uint32(ck)+16)) = fg
	*(*int32)(unsafe.Add(a, uint32(ck))) = ff
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = f
	ea = fg
	aA = ck
	al = i
	am = j
	fj = ff
	aB = k
	ac = d
	aC = f
	cm = e
	aD = c
	aE = g
	aF = h
	aG = at
	aH = au
	aI = av
	aJ = aw
	aK = ax
	aP = aO
	goto dK
u:
	ff = 9
	fg = 1275
	goto fi
c7:
	my = *(*int32)(unsafe.Add(a, uint32(f)+8))
	d2 = my
	goto c8
c9:
	m.StepsLeft = b - 1
	Fn2809(m, d2)
	a = m.M
	b = m.StepsLeft
	mA = m.G1
	if mA == 1 {
		l = d2
		n = az
		o = i
		p = j
		q = N
		r = d
		s = f
		t = e
		u = c
		v = g
		w = h
		x = O
		y = P
		z = Q
		A = R
		B = S
		D = T
		C = 32
		goto a
	}
	goto da
db:
	g8 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bK = g8
	d3 = base.B2i32(g8 == 0)
	goto dc
dd:
	if d3 != 0 {
		bL = d3
		goto dq
	}
	mD = *(*int32)(unsafe.Add(a, _consts[41]))
	d4 = base.B2i32(mD == 0)
	goto de
df:
	if d4 != 0 {
		hb = d4
		goto dl
	}
	mF = *(*int32)(unsafe.Add(a, _consts[42]))
	d5 = mF
	goto dg
dh:
	m.StepsLeft = b - 1
	mH = m.T0[d5].(func(*base.Module, int32) int32)(m, bK)
	a = m.M
	b = m.StepsLeft
	mI = m.G1
	if mI == 1 {
		l = bK
		n = d5
		o = i
		p = j
		q = N
		r = d
		s = f
		t = e
		u = c
		v = g
		w = h
		x = O
		y = P
		z = Q
		A = R
		B = S
		D = T
		C = 33
		goto a
	}
	fh = mH
	goto di
dj:
	mK = 18705640
	mL = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, _consts[43])) = mL - fh
	mM = 18705676
	mN = *(*int32)(unsafe.Add(a, _consts[44]))
	g9 = mN - 1
	*(*int32)(unsafe.Add(a, _consts[44])) = g9
	ha = g9
	goto dk
dm:
	mP = *(*int32)(unsafe.Add(a, _consts[45]))
	d6 = mP
	goto dn
do:
	m.StepsLeft = b - 1
	m.T0[d6].(func(*base.Module, int32))(m, bK)
	a = m.M
	b = m.StepsLeft
	mR = m.G1
	if mR == 1 {
		l = bK
		n = d6
		o = i
		p = j
		q = N
		r = d
		s = f
		t = e
		u = c
		v = g
		w = h
		x = O
		y = P
		z = Q
		A = R
		B = S
		D = T
		C = 34
		goto a
	}
	goto dp
dr:
	mT = *(*int32)(unsafe.Add(a, _consts[41]))
	d7 = base.B2i32(mT == 0)
	goto ds
dt:
	if d7 != 0 {
		he = d7
		goto dz
	}
	mV = *(*int32)(unsafe.Add(a, _consts[42]))
	d8 = mV
	goto du
dv:
	m.StepsLeft = b - 1
	mX = m.T0[d8].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	mY = m.G1
	if mY == 1 {
		l = d8
		n = bL
		o = i
		p = j
		q = N
		r = d
		s = f
		t = e
		u = c
		v = g
		w = h
		x = O
		y = P
		z = Q
		A = R
		B = S
		D = T
		C = 35
		goto a
	}
	fi = mX
	goto dw
dx:
	m0 = 18705640
	m1 = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, _consts[43])) = m1 - fi
	m2 = 18705676
	m3 = *(*int32)(unsafe.Add(a, _consts[44]))
	hc = m3 - 1
	*(*int32)(unsafe.Add(a, _consts[44])) = hc
	hd = hc
	goto dy
dA:
	m5 = *(*int32)(unsafe.Add(a, _consts[45]))
	d9 = m5
	goto dB
dC:
	m.StepsLeft = b - 1
	m.T0[d9].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	m7 = m.G1
	if m7 == 1 {
		l = d9
		n = bL
		o = i
		p = j
		q = N
		r = d
		s = f
		t = e
		u = c
		v = g
		w = h
		x = O
		y = P
		z = Q
		A = R
		B = S
		D = T
		C = 36
		goto a
	}
	goto dD
dE:
	m9 = *(*int32)(unsafe.Add(a, uint32(c)))
	cl = m9
	goto dF
dG:
	m.StepsLeft = b - 1
	Fn2868(m, cl)
	a = m.M
	b = m.StepsLeft
	nb = m.G1
	if nb == 1 {
		l = cl
		n = bL
		o = i
		p = j
		q = N
		r = d
		s = f
		t = e
		u = c
		v = g
		w = h
		x = O
		y = P
		z = Q
		A = R
		B = S
		D = T
		C = 37
		goto a
	}
	goto dH
dI:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = 0
	if N != 0 {
		bk = cl
		bl = bL
		aX = i
		aY = j
		aL = N
		aZ = k
		U = d
		a0 = f
		bO = e
		aM = c
		a1 = g
		a2 = h
		a3 = O
		a4 = P
		a5 = Q
		a6 = R
		a7 = S
		bb = T
		goto d
	}
	goto dJ
dL:
	m.StepsLeft = b - 1
	ne = Fn2805(m, cm, ac, 0)
	a = m.M
	b = m.StepsLeft
	nf = m.G1
	if nf == 1 {
		l = ea
		n = aA
		o = al
		p = am
		q = fj
		r = ac
		s = aC
		t = cm
		u = aD
		v = aE
		w = aF
		x = aG
		y = aH
		z = aI
		A = aJ
		B = aK
		D = aP
		C = 38
		goto a
	}
	eb = ne
	goto dM
dN:
	hf = ng
	goto dO
dQ:
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+60)))
	hh = 0
	fk = base.B2i32(ni&1 == hh)
	if fk != hh {
		fl = fk
		goto dR
	}
	bk = fk
	bl = aA
	aX = al
	aY = am
	aL = 0
	aZ = aB
	U = ac
	a0 = aC
	bO = ed
	aM = aD
	a1 = aE
	a2 = aF
	a3 = aG
	a4 = aH
	a5 = aI
	a6 = aJ
	a7 = aK
	bb = aP
	goto d
dS:
	m.StepsLeft = b - 1
	nk = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, 17948836, ac, al)
	a = m.M
	b = m.StepsLeft
	nl = m.G1
	if nl == 1 {
		l = fl
		n = aA
		o = al
		p = am
		q = ec
		r = ac
		s = aC
		t = ed
		u = aD
		v = aE
		w = aF
		x = aG
		y = aH
		z = aI
		A = aJ
		B = aK
		D = aP
		C = 39
		goto a
	}
	an = nk
	goto dT
dU:
	hi = 0
	hj = base.B2i32(an == hi)
	if hj != hi {
		fm = hj
		goto dV
	}
	nn = base.B2i32(an == 101)
	if an == 101 {
		goto fj
	}
	hk = an
fk:
	bk = nn
	bl = aA
	aX = al
	aY = am
	aL = hk
	aZ = aB
	U = ac
	a0 = aC
	bO = an
	aM = aD
	a1 = aE
	a2 = aF
	a3 = aG
	a4 = aH
	a5 = aI
	a6 = aJ
	a7 = aK
	bb = aP
	goto d
fj:
	hk = 0
	goto fk
dW:
	m.StepsLeft = b - 1
	np = Fn2808(m, ac)
	a = m.M
	b = m.StepsLeft
	nq = m.G1
	if nq == 1 {
		l = fm
		n = aA
		o = al
		p = am
		q = ec
		r = ac
		s = aC
		t = an
		u = aD
		v = aE
		w = aF
		x = aG
		y = aH
		z = aI
		A = aJ
		B = aK
		D = aP
		C = 40
		goto a
	}
	bM = np
	goto dX
dY:
	hl = base.B2i32(bM == 0)
	if bM == 0 {
		hg = hl
		ec = bM
		ed = an
		goto dP
	}
	fn = hl
	goto dZ
d0:
	hm = cr
	goto d1
d2:
	m.StepsLeft = b - 1
	Fn2868(m, 0)
	a = m.M
	b = m.StepsLeft
	nv = m.G1
	if nv == 1 {
		l = cE
		n = cF
		o = cG
		p = cH
		q = cI
		r = bN
		s = cK
		t = cL
		u = cM
		v = cN
		w = cO
		x = cP
		y = cQ
		z = cR
		A = cS
		B = cT
		D = c2
		C = 41
		goto a
	}
	goto d3
d4:
	*(*int32)(unsafe.Add(a, uint32(bN)+52)) = 0
	goto d5
d6:
	ny = *(*int32)(unsafe.Add(a, uint32(U)))
	ee = ny
	goto d7
d8:
	m.StepsLeft = b - 1
	Fn2797(m, U)
	a = m.M
	b = m.StepsLeft
	nA = m.G1
	if nA == 1 {
		l = bk
		n = bl
		o = aX
		p = aY
		q = aL
		r = U
		s = a0
		t = ee
		u = aM
		v = a1
		w = a2
		x = a3
		y = a4
		z = a5
		A = a6
		B = a7
		D = bb
		C = 42
		goto a
	}
	goto d9
ea:
	nC = *(*int32)(unsafe.Add(a, uint32(ee)+24))
	ef = nC + 52
fl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hn = *(*int32)(unsafe.Add(a, uint32(ef)))
	ho = hn + 4
	if hn != U {
		ef = ho
		goto fl
	}
	nD = *(*int32)(unsafe.Add(a, uint32(U)+4))
	*(*int32)(unsafe.Add(a, uint32(ef))) = nD
	nE = *(*int32)(unsafe.Add(a, _consts[41]))
	eg = base.B2i32(nE == 0)
	fo = ef
	eh = ho
	goto eb
ec:
	if eg != 0 {
		hr = eg
		hs = eh
		goto ei
	}
	nG = *(*int32)(unsafe.Add(a, _consts[42]))
	ei = nG
	goto ed
ee:
	m.StepsLeft = b - 1
	nI = m.T0[ei].(func(*base.Module, int32) int32)(m, U)
	a = m.M
	b = m.StepsLeft
	nJ = m.G1
	if nJ == 1 {
		l = ei
		n = fo
		o = aX
		p = aY
		q = aL
		r = U
		s = a0
		t = eh
		u = aM
		v = a1
		w = a2
		x = a3
		y = a4
		z = a5
		A = a6
		B = a7
		D = bb
		C = 43
		goto a
	}
	fp = nI
	goto ef
eg:
	nL = 18705640
	nM = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, _consts[43])) = nM - fp
	nN = 18705676
	nO = *(*int32)(unsafe.Add(a, _consts[44]))
	hp = nO - 1
	*(*int32)(unsafe.Add(a, _consts[44])) = hp
	hq = hp
	goto eh
ej:
	nQ = *(*int32)(unsafe.Add(a, _consts[45]))
	fq = nQ
	goto ek
el:
	m.StepsLeft = b - 1
	m.T0[fq].(func(*base.Module, int32))(m, U)
	a = m.M
	b = m.StepsLeft
	nS = m.G1
	if nS == 1 {
		l = fq
		n = fo
		o = aX
		p = aY
		q = aL
		r = U
		s = a0
		t = hs
		u = aM
		v = a1
		w = a2
		x = a3
		y = a4
		z = a5
		A = a6
		B = a7
		D = bb
		C = 44
		goto a
	}
	goto em
en:
	m.G0 = ek + 16
	m.StepsLeft = b
	return ej
}
func Fn3250(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, pp, pq, pr, ps, pt, E, pu, pv, pw, px, py, pz, pA, pB, pC int32
	var pD, pE, pF, pG, pH, pI, ab, bp, h, g, aK, W, jU, jV, jW, dX int32
	var jX, jY, jZ, j0, q, pJ, pK, pL, pM, pN, pO, pP, Q, pQ, pR, ga int32
	var gb, gc, gd, o, d, pS, ge, gf, gg, j1, dY, gh, j2, gi, dZ, gj int32
	var ca, j3, cb, d0, j4, j5, j6, j7, j8, d1, d2, d3, d4, d5, d6, f int32
	var gk, e, dc, bq, F, a3, pT, pU, j9, pV, dd, ka, kb, kc, kd, ke int32
	var kf, kg, pW, kh, ki, d7, pX, gl, kj, pY, kk, pZ, d8, p0, kl, gm int32
	var km, p1, kn, p2, d9, p3, ko, gn, kp, p4, kq, p5, ea, p6, kr, ks int32
	var cc, gp, kt, p7, eb, gq, gr, p8, ku, kv, p9, qa, qb, qc, qd, kw int32
	var qe, qf, gs, kx, qg, qh, qi, qj, qk, ql, qm, ky, qn, qo, gt, qp int32
	var gu, gv, qq, kz, qr, qs, qt, qu, qv, qw, qx, qy, kA, qz, qA, qB int32
	var qC, qD, gw, gx, gy, gz, gA, qE, kB, kC, kD, y, t, z, A, B int32
	var C, qF, kE, a4, X, kF, ac, kG, R, qG, de, qH, ec, ad, K, L int32
	var df, a5, kH, qI, cd, qJ, kI, qK, dg, qL, qM, kJ, gB, gC, G, N int32
	var O, ce, a6, cf, ed, qN, kK, kL, kM, kN, kO, gD, gE, cg, ch, qO int32
	var gF, kP, ee, gG, kQ, gH, gI, kR, kS, qP, dh, br, gJ, k, gK, kT int32
	var qQ, aL, ef, kU, qR, qS, eg, qT, eh, gL, ei, aM, gM, qU, qV, ej int32
	var kV, kW, kX, gN, qW, kY, ci, cj, ck, a7, bs, di, gO, dj, gP, gQ int32
	var kZ, ek, el, em, en, k0, dk, aN, a8, a9, ba, gR, eo, gS, k1, k2 int32
	var k3, cl, bt, bu, cm, k4, k5, gT, k6, k7, gU, qX, k8, ep, Y, aO int32
	var dl, aP, T, aQ, aR, qY, gV, k9, la, lb, qZ, dm, eq, er, gW, q0 int32
	var q1, lc, q2, bb, q3, q4, q5, gX, q6, ld, dn, es, cn, q7, gY, co int32
	var bv, le, lf, lg, lh, et, cp, q8, gZ, li, q9, lj, cq, cr, do, ra int32
	var lk, rb, rc, rd, re, rf, rg, bw, rh, ri, rj, rk, rl, rm, rn, dp int32
	var g0, g1, g2, ll, eu, ev, ro, rp, rq, rr, rs, rt, ru, lm, rv, rw int32
	var g3, rx, ln, ry, rz, dq, rA, rB, rC, ew, lo, dr, g4, rD, lp, cs int32
	var g5, aS, g6, ex, lq, lr, ls, lt, lu, ey, bx, lv, lw, lx, ly, lz int32
	var g7, g8, g9, lA, lB, rE, rF, rG, rH, rI, rJ, by, rK, rL, rM, lC int32
	var rN, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, lD, lE, lF, hk, lG int32
	var hl, hm, lH, lI, hn, lJ, ho, hp, lK, lL, lM, lN, lO, lP, rO, ez int32
	var eA, hq, hr, eB, hs, eC, eD, ht, eE, lQ, lR, lS, hu, lT, hv, hw int32
	var lU, lV, eF, lW, hx, hy, lX, lY, lZ, l6, l7, l8, rP, ct, rQ, rR int32
	var rS, rT, rU, i, rV, rW, rX, rY, rZ, r0, r1, r2, r3, r4, r5, r6 int32
	var r7, r8, r9, sa, sb, sc, sd, se, sf, sg, sh, si, sj, ae, l9, af int32
	var eG, ma, ag, eH, l, eI, cu, bz, mb, Z, mc, bA, bB, bC, ds, bD int32
	var bE, bF, bG, bH, bI, hz, sk, sl, sm, sn, so, sp, sq, aa, sr, ss int32
	var eJ, md, bJ, hA, cv, cw, st, me, su, eK, eL, sv, mf, dt, sw, sx int32
	var sy, sz, sA, bK, sB, sC, sD, sE, sF, sG, sH, hB, du, hC, mg, mh int32
	var eM, eN, sI, sJ, sK, sL, sM, sN, sO, eO, sP, sQ, mi, eP, eQ, sR int32
	var sS, eR, sT, mj, mk, sU, sV, dv, sW, ml, eS, sX, mm, sY, mn, sZ int32
	var cx, s0, mo, s1, mp, hD, hE, s2, s3, s4, hF, s5, hG, hH, hI, hJ int32
	var hK, s6, s7, s8, s9, ta, tb, bL, tc, td, te, mq, tf, mr, ms, bM int32
	var tg, mt, hL, th, hM, dw, bc, bd, ti, tj, eT, tk, hN, tl, tm, p int32
	var tn, hO, to, tp, mu, dx, eU, hP, hQ, hR, tq, tr, ts, tt, tu, tv int32
	var tw, tx, mv, ty, tz, cy, mw, tA, dy, mx, eV, my, mz, mA, tB, tC int32
	var be, eW, tD, tE, mB, tF, hS, hT, tG, hU, mC, tH, mD, mE, tI, tJ int32
	var tK, tL, tM, tN, tO, tP, tQ, mF, eX, hV, dz, dA, tR, tS, mG, mH int32
	var hW, hX, dB, dC, tT, mI, eY, mJ, mK, eZ, e0, e1, tU, hY, hZ, h0 int32
	var h1, h2, h3, e2, tV, mL, tW, tX, tY, tZ, t0, mM, t1, t2, h4, mN int32
	var t3, t4, t5, t6, t7, t8, t9, mO, ua, ub, e3, uc, h5, h6, ud, mP int32
	var ue, uf, ug, uh, ui, uj, uk, ul, mQ, um, un, uo, up, uq, e4, e5 int32
	var e6, h7, cz, e7, e8, e9, fa, ur, fb, us, mR, h8, mS, mT, mU, mV int32
	var bf, h9, ia, mW, ib, mX, ic, mY, id, U, ie, mZ, ig, V, ih, s int32
	var ii, m0, ij, m1, ik, m2, il, m3, im, m4, in, cA, io, m5, ip, m6 int32
	var iq, m7, ir, m8, is, m9, it, na, iu, ut, iv, nb, nc, n, S, nd int32
	var ah, ne, ai, aj, ak, aT, r, P, aU, iw, nf, cB, ix, iy, dD, uu int32
	var fc, uv, ng, uw, ux, nh, ni, H, fd, dE, dF, uy, nj, uz, uA, uB int32
	var uC, uD, cC, uE, uF, uG, uH, uI, uJ, cD, cE, bN, aV, cF, bg, uK int32
	var uL, uM, uN, uO, uP, uQ, fe, uR, nk, uS, uT, nl, uU, uV, uW, uX int32
	var nm, uY, uZ, u0, nn, u1, iz, u2, u3, u4, u5, u6, u7, cG, u8, u9 int32
	var va, vb, vc, no, iA, al, iB, aW, bO, ff, fg, fh, np, iC, iD, iE int32
	var nq, iF, nr, iG, iH, iI, ns, nt, dG, nu, nv, aX, iJ, iK, nw, nx int32
	var iL, iM, vd, ny, nz, iN, nA, iO, nB, iP, fi, fj, ve, iQ, vf, nC int32
	var vg, nD, vh, nE, nF, fk, nG, nH, fl, nI, iR, nJ, iS, iT, vi, fm int32
	var vj, nK, vk, vl, nL, nM, I, fn, dH, dI, dJ, vm, nN, vn, vo, vp int32
	var vq, vr, cH, vs, vt, vu, vv, vw, vx, cI, cJ, bP, aY, cK, bh, vy int32
	var vz, vA, vB, vC, vD, vE, fo, vF, nO, vG, vH, nP, vI, vJ, vK, vL int32
	var nQ, vM, vN, vO, nR, vP, iU, vQ, vR, vS, vT, vU, vV, cL, vW, vX int32
	var vY, vZ, v0, nS, iV, am, iW, aZ, bQ, fp, fq, fr, nT, iX, iY, iZ int32
	var nU, i0, nV, i1, i2, i3, nW, nX, dK, nY, nZ, a0, i4, i5, n0, n1 int32
	var i6, i7, v1, n2, n3, i8, n4, i9, n5, ja, fs, ft, v2, jb, v3, n6 int32
	var v4, n7, v5, n8, n9, fu, oa, ob, fv, oc, fw, jc, fx, fy, fz, v6 int32
	var v7, od, oe, of, og, bi, fA, bj, bk, bl, v8, oh, oi, oj, fB, ok int32
	var jd, dL, je, dM, dN, v9, cM, wa, wb, wc, fC, wd, ol, fD, jf, jg int32
	var jh, ji, jj, jk, jl, jm, jn, jo, we, om, wf, wg, wh, wi, wj, on int32
	var wk, wl, jp, oo, wm, wn, wo, wp, wq, wr, ws, op, wt, wu, fE, wv int32
	var jq, jr, ww, oq, wx, wy, wz, wA, wB, wC, wD, wE, or, wF, wG, wH int32
	var wI, wJ, js, fF, fG, cN, fH, jt, fI, fJ, fK, fL, fM, fN, fO, fP int32
	var fQ, fR, fS, fT, fU, fV, fW, wK, wL, os, ju, fX, wM, jv, jw, jx int32
	var bm, fY, jy, wN, wO, wP, cO, wQ, wR, wS, jz, ot, wT, jA, wU, ou int32
	var ov, ow, wV, ox, wW, oy, wX, wY, wZ, w0, w1, oz, w2, w3, jB, oA int32
	var w4, w5, w6, w7, w8, w9, xa, oB, xb, xc, fZ, xd, jC, jD, xe, oC int32
	var xf, xg, xh, xi, xj, xk, xl, xm, oD, xn, xo, xp, xq, xr, an, ao int32
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var aF, aG, aH, aI, aJ, xs, xt, xu, xv, xw, xx, j, xy, xz, xA, oE int32
	var xB, oF, cP, cQ, cR, bR, cS, cT, cU, cV, cW, cX, bS, cY, cZ, c0 int32
	var c1, c2, xC, xD, xE, jE, xF, a1, f0, c3, c4, dO, dP, dQ, c5, c6 int32
	var dR, a2, c7, dS, dT, c8, dU, xG, oG, oH, oI, jF, xH, oJ, xI, xJ int32
	var xK, xL, xM, oK, xN, xO, f1, oL, xP, xQ, xR, xS, xT, xU, xV, oM int32
	var xW, xX, f2, xY, oN, jG, xZ, x0, c9, x1, oO, x2, oP, x3, x4, x5 int32
	var x6, x7, x8, oQ, x9, ya, yb, oR, yc, dV, yd, ye, yf, yg, yh, jH int32
	var yi, u, v, D, w, x, yj, da, db, bT, yk, yl, bn, bo, ym, bU int32
	var bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, yn int32
	var yo, yp, yq, yr, ys, J, yt, yu, yv int32
	var jI, oS, jJ, f3, dW, oT, f4, oU, yw, oV, oW, jK, oX, yx, oY, yy int64
	var f5, oZ, yz, o0, yA, o1, o2, f6, yB, jL, f7, o3, o4, jM, jN, jO int64
	var o5, yC, yD, o6, yE, yF, o7, o8, jP, o9, yG, yH, pa, f8, pb, yI int64
	var pc, pd, jQ, pe, jR, pf, yJ, yK, pg, yL, yM, ph, pi, jS, pj, yN int64
	var yO, pk, f9, pl, yP, pm, pn, jT, po int64
	c = 0
	pp = m.G1
	if pp == 2 {
		goto ak
	}
	ab = l0
	bp = l1
	h = l2
	g = l3
	aK = l4
	W = l5
	jU = c
	jV = c
	jW = c
	dX = c
	jX = c
	jY = c
	jZ = c
	j0 = c
	q = c
al:
	pJ = m.G1
	if pJ == 2 {
		goto am
	}
	Q = c
an:
	pQ = m.G1
	if pQ == 0 {
		goto ao
	}
	gc = jU
	gd = jV
	o = jW
	d = jX
ap:
	pS = m.G1
	if pS == 0 {
		goto aq
	}
	f = bp
	gk = gc
	e = gd
	dc = dX
	bq = jY
	F = jZ
	a3 = j0
ar:
	pT = m.G1
	if pT == 0 {
		goto as
	}
	eb = aK
	gq = gk
	gr = q
at:
	p8 = m.G1
	ku = 0
	if base.B2i32(p8 == ku)|base.B2i32(Q == ku) != 0 {
		goto au
	}
av:
	qD = m.G1
	if qD == 0 {
		goto aw
	}
	gw = f
	gx = eb
	gy = gq
	gz = o
	gA = gr
z:
	qE = m.G1
	if qE == 0 {
		goto ax
	}
	kC = gx
	kD = e
ay:
	y = gw
	t = kC
	z = gy
	A = kD
	B = gz
	C = gA
a:
	qF = m.G1
	if qF != 0 {
		goto az
	}
	kE = t - 2
aA:
	a4 = y
	X = t
	kF = z
	ac = A
	kG = B
	R = kE
aB:
	qG = m.G1
	if qG == 0 {
		goto aC
	}
	dh = ab
	br = a4
	gJ = kF
	k = ac
	gK = kG
	kT = dc
aD:
	qQ = m.G1
	if qQ == 0 {
		goto aE
	}
	ep = dh
	Y = br
	aO = W
	dl = gJ
	aP = gK
	T = kT
	aQ = bq
	aR = a3
aF:
	qY = m.G1
	if qY == 0 {
		goto aG
	}
	dm = ep
	eq = h
	er = g
	gW = X
aH:
	q0 = m.G1
	if base.B2i32(q0 == 0)|base.B2i32(Q == 1) != 0 {
		goto aI
	}
	bb = er
aJ:
	q3 = m.G1
	if q3 == 0 {
		goto aK
	}
	lg = dm
	lh = eq
	et = bb
	cp = gW
aL:
	q8 = m.G1
	if q8 == 0 {
		goto aM
	}
	cq = lg
	cr = lh
	do = dl
aN:
	ra = m.G1
	if cr != 0 {
		goto aO
	}
	lk = 1
aP:
	if lk != 0 {
		goto aQ
	}
	ez = cq
	eA = Y
	hq = cr
	hr = et
	eB = cp
	hs = aO
	eC = do
	eD = k
	ht = aP
	eE = T
	lQ = c
	lR = c
	lS = c
	hu = d
	lT = c
	hv = aQ
	hw = Q
	lU = c
	lV = c
	eF = F
	lW = c
	hx = aR
	hy = R
	lX = c
	lY = c
	lZ = c
	l6 = c
	l7 = c
	l8 = c
aR:
	rP = m.G1
	if base.B2i32(rP == 0)|base.B2i32(hw == 3) != 0 {
		goto aS
	}
	oF = hr
aT:
	cP = ez
	cQ = eA
	cR = hq
	bR = oF
	cS = eB
	cT = hs
	cU = eC
	cV = eD
	cW = ht
	cX = eE
	bS = hu
	cY = hv
	cZ = hw
	c0 = eF
	c1 = hx
	c2 = hy
j:
	xC = m.G1
	if base.B2i32(xC == 0)|base.B2i32(cZ == 4) != 0 {
		goto aU
	}
	jE = cW
aV:
	xF = m.G1
	if xF == 0 {
		bn = jE
		bo = bS
		goto e
	}
	a1 = cP
	f0 = cQ
	c3 = cR
	c4 = bR
	dO = cS
	dP = cT
	dQ = cU
	c5 = cV
	c6 = jE
	dR = cX
	a2 = bS
	c7 = cY
	dS = cZ
	dT = c0
	c8 = c1
	dU = c2
m:
	xG = m.G1
	if xG == 0 {
		goto aW
	}
	jF = f0
aX:
	xH = m.G1
	if base.B2i32(xH == 0)|base.B2i32(dS == 5) != 0 {
		goto aY
	}
	dV = jF
aZ:
	yd = m.G1
	if yd == 0 {
		goto a0
	}
a1:
	yf = m.G1
	if base.B2i32(yf == 0)|base.B2i32(dS == 6) != 0 {
		goto a2
	}
	jH = c6
a3:
	yi = m.G1
	if yi == 0 {
		bn = jH
		bo = a2
		goto e
	}
	u = c3
	v = c4
	D = c5
	w = jH
	x = a2
b:
	yj = m.G1
	if yj == 0 {
		goto a4
	}
a5:
	da = v
	db = w
	bT = x
k:
	yk = m.G1
	if yk == 0 {
		goto a6
	}
a7:
	bn = db
	bo = bT
e:
	ym = m.G1
	if ym == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	pq = m.G2
	pr = m.G2
	ps = *(*int32)(unsafe.Add(a, uint32(pr)))
	*(*int32)(unsafe.Add(a, uint32(pq))) = ps - 60
	pt = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(pt)))
	pu = *(*int32)(unsafe.Add(a, uint32(E)))
	pv = *(*int32)(unsafe.Add(a, uint32(E)+8))
	pw = *(*int32)(unsafe.Add(a, uint32(E)+12))
	px = *(*int32)(unsafe.Add(a, uint32(E)+16))
	py = *(*int32)(unsafe.Add(a, uint32(E)+20))
	pz = *(*int32)(unsafe.Add(a, uint32(E)+24))
	pA = *(*int32)(unsafe.Add(a, uint32(E)+28))
	pB = *(*int32)(unsafe.Add(a, uint32(E)+32))
	pC = *(*int32)(unsafe.Add(a, uint32(E)+36))
	pD = *(*int32)(unsafe.Add(a, uint32(E)+40))
	pE = *(*int32)(unsafe.Add(a, uint32(E)+44))
	pF = *(*int32)(unsafe.Add(a, uint32(E)+48))
	pG = *(*int32)(unsafe.Add(a, uint32(E)+52))
	pH = *(*int32)(unsafe.Add(a, uint32(E)+56))
	pI = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ab = pu
	bp = pI
	h = pv
	g = pw
	aK = px
	W = py
	jU = pz
	jV = pA
	jW = pB
	dX = pC
	jX = pD
	jY = pE
	jZ = pF
	j0 = pG
	q = pH
	goto al
f:
	yn = m.G2
	yo = *(*int32)(unsafe.Add(a, uint32(yn)))
	*(*int32)(unsafe.Add(a, uint32(yo))) = b9
	yp = m.G2
	yq = m.G2
	yr = *(*int32)(unsafe.Add(a, uint32(yq)))
	*(*int32)(unsafe.Add(a, uint32(yp))) = yr + 4
	ys = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(ys)))
	*(*int32)(unsafe.Add(a, uint32(J))) = bU
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = bW
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = bX
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = bY
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = bZ
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = b0
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = b1
	*(*int32)(unsafe.Add(a, uint32(J)+32)) = b2
	*(*int32)(unsafe.Add(a, uint32(J)+36)) = b3
	*(*int32)(unsafe.Add(a, uint32(J)+40)) = b4
	*(*int32)(unsafe.Add(a, uint32(J)+44)) = b5
	*(*int32)(unsafe.Add(a, uint32(J)+48)) = b6
	*(*int32)(unsafe.Add(a, uint32(J)+52)) = b7
	*(*int32)(unsafe.Add(a, uint32(J)+56)) = b8
	yt = m.G2
	yu = m.G2
	yv = *(*int32)(unsafe.Add(a, uint32(yu)))
	*(*int32)(unsafe.Add(a, uint32(yt))) = yv + 60
	m.StepsLeft = b
	return 0
am:
	pK = m.G2
	pL = m.G2
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	*(*int32)(unsafe.Add(a, uint32(pK))) = pM - 4
	pN = m.G2
	pO = *(*int32)(unsafe.Add(a, uint32(pN)))
	pP = *(*int32)(unsafe.Add(a, uint32(pO)))
	Q = pP
	goto an
ao:
	pR = m.G0
	ga = pR - 16
	m.G0 = ga
	gb = 0
	*(*int32)(unsafe.Add(a, uint32(ga)+8)) = gb
	gc = base.B2i32(ab == gb)
	gd = gb
	o = 2
	d = ga
	goto ap
aq:
	if gc != 0 {
		u = h
		v = g
		D = gd
		w = o
		x = d
		goto b
	}
	ge = 1
	gf = 8192
	if bp == 0 {
		goto A
	}
	if W&1 == 0 {
		goto A
	}
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if gg == 32 {
		goto B
	}
	if 4294967291 <= uint32(base.I32_extend8_s(gg)-14) {
		goto B
	}
	ca = bp
	j3 = gg
	cb = ab
	d0 = dX
a9:
	j4 = 0
	switch j3 - 43 {
	case 0:
		goto ba
	default:
		d1 = ca
		d2 = cb
		d3 = d0
		d4 = j4
		d5 = ge
		d6 = gf
	case 2:
		goto bb
	}
n:
	f = d1
	gk = base.B2i32(0 < aK)
	e = d2
	dc = d3
	bq = d4
	F = d5
	a3 = d6
	goto ar
A:
	d1 = bp
	d2 = ab
	d3 = dX
	d4 = 0
	d5 = ge
	d6 = gf
	goto n
B:
	j1 = ab + bp - 1
	dY = bp
	gh = ab
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dY == 1 {
		goto bc
	}
	j2 = 1
	gi = dY - j2
	dZ = gh + j2
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(dZ))))
	if gj == 32 {
		dY = gi
		gh = dZ
		goto C
	}
	if 4294967290 < uint32(base.I32_extend8_s(gj)-14) {
		dY = gi
		gh = dZ
		goto C
	}
	ca = gi
	j3 = gj
	cb = dZ
	d0 = j1
	goto a9
bc:
	u = h
	v = g
	D = j1
	w = o
	x = d
	goto b
bb:
	j6 = 1
	if ca == j6 {
		u = h
		v = g
		D = cb
		w = o
		x = d
		goto b
	}
	j7 = 1
	j8 = 0
	d1 = ca - j7
	d2 = cb + j7
	d3 = d0
	d4 = j6
	d5 = j8
	d6 = j8
	goto n
ba:
	if ca == 1 {
		u = h
		v = g
		D = cb
		w = o
		x = d
		goto b
	}
	j5 = 1
	d1 = ca - j5
	d2 = cb + j5
	d3 = d0
	d4 = j4
	d5 = ge
	d6 = gf
	goto n
as:
	if gk == 0 {
		goto bd
	}
	if W&4 == 0 {
		cc = aK
		goto o
	}
	if uint32(f) < 2 {
		cc = aK
		goto o
	}
	switch base.I32_rotl(aK-2, int32(31)) {
	case 0:
		goto be
	default:
		cc = aK
	case 3:
		goto bf
	case 4:
		goto bg
	case 7:
		goto bh
	}
o:
	gp = cc - 2
	kt = base.B2i32(35 <= uint32(gp))
	if kt == 0 {
		goto bi
	}
	eb = cc
	gq = kt
	gr = gp
	goto at
D:
	if -1 <= aK {
		goto bj
	}
	ks = 0 - aK
bk:
	cc = ks
	goto o
bd:
	pU = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if pU != 48 {
		goto D
	}
	if f < 2 {
		goto D
	}
	j9 = 8
	pV = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	dd = pV - 66
	switch dd {
	case 0, 32:
		goto bl
	default:
		y = f
		t = j9
		z = dd
		A = e
		B = o
		C = q
		goto a
	case 2, 34:
	case 13, 45:
		goto bm
	case 22, 54:
		goto bn
	}
	if uint32(f) < 3 {
		goto bo
	}
	ke = 2
	y = f - ke
	t = 10
	z = dd
	A = e + ke
	B = o
	C = q
	goto a
bm:
	kc = base.B2i32(3 <= uint32(f))
	if kc == 0 {
		goto bp
	}
	kd = 2
	y = f - kd
	t = j9
	z = kc
	A = e + kd
	B = o
	C = q
	goto a
bl:
	kb = base.B2i32(3 <= uint32(f))
	if kb == 0 {
		goto bq
	}
	gw = f - 2
	gx = kb
	gy = dd
	gz = o
	gA = q
	goto z
bn:
	if !(uint32(f) < 3) {
		ka = 2
		y = f - ka
		t = 16
		z = dd
		A = e + ka
		B = o
		C = q
		goto a
	}
	u = h
	v = g
	D = e
	w = 2
	x = d
	goto b
bq:
	u = h
	v = g
	D = e
	w = 2
	x = d
	goto b
bp:
	u = h
	v = g
	D = e
	w = 2
	x = d
	goto b
bo:
	u = h
	v = g
	D = e
	w = 2
	x = d
	goto b
bh:
	gn = 16
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	p4 = base.B2i32(kp != 48)
	if kp != 48 {
		y = f
		t = gn
		z = p4
		A = e
		B = o
		C = q
		goto a
	}
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	p5 = base.B2i32(kq|32 != 120)
	if kq|32 != 120 {
		y = f
		t = gn
		z = p5
		A = e
		B = o
		C = q
		goto a
	}
	ea = 2
	p6 = base.B2i32(f == ea)
	if f == ea {
		u = h
		v = g
		D = e
		w = ea
		x = d
		goto b
	}
	kr = 2
	y = f - kr
	t = gn
	z = p6
	A = e + kr
	B = ea
	C = q
	goto a
bg:
	gm = 10
	km = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	p1 = base.B2i32(km != 48)
	if km != 48 {
		y = f
		t = gm
		z = p1
		A = e
		B = o
		C = q
		goto a
	}
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	p2 = base.B2i32(kn|32 != 100)
	if kn|32 != 100 {
		y = f
		t = gm
		z = p2
		A = e
		B = o
		C = q
		goto a
	}
	d9 = 2
	p3 = base.B2i32(f == d9)
	if f == d9 {
		u = h
		v = g
		D = e
		w = d9
		x = d
		goto b
	}
	ko = 2
	y = f - ko
	t = gm
	z = p3
	A = e + ko
	B = d9
	C = q
	goto a
bf:
	gl = 8
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	pY = base.B2i32(kj != 48)
	if kj != 48 {
		y = f
		t = gl
		z = pY
		A = e
		B = o
		C = q
		goto a
	}
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	pZ = base.B2i32(kk|32 != 111)
	if kk|32 != 111 {
		y = f
		t = gl
		z = pZ
		A = e
		B = o
		C = q
		goto a
	}
	d8 = 2
	p0 = base.B2i32(f == d8)
	if f == d8 {
		u = h
		v = g
		D = e
		w = d8
		x = d
		goto b
	}
	kl = 2
	y = f - kl
	t = gl
	z = p0
	A = e + kl
	B = d8
	C = q
	goto a
be:
	kf = 2
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	pW = base.B2i32(kg != 48)
	if kg != 48 {
		y = f
		t = kf
		z = pW
		A = e
		B = o
		C = q
		goto a
	}
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	ki = base.B2i32(kh|32 != 98)
	if kh|32 != 98 {
		y = f
		t = kf
		z = ki
		A = e
		B = o
		C = q
		goto a
	}
	d7 = 2
	pX = base.B2i32(f == d7)
	if f == d7 {
		u = h
		v = g
		D = e
		w = d7
		x = d
		goto b
	}
	gw = f - 2
	gx = pX
	gy = ki
	gz = d7
	gA = q
	goto z
bj:
	ks = 10
	goto bk
bi:
	p7 = base.B2i32(f == 0)
	if f == 0 {
		u = h
		v = g
		D = e
		w = o
		x = d
		goto b
	}
	a4 = f
	X = cc
	kF = p7
	ac = e
	kG = o
	R = gp
	goto aB
au:
	kv = 0
	p9 = m.G1
	if p9 == 2 {
		goto br
	}
	gs = eb
	kx = kv
bs:
	qg = m.G1
	if qg == 2 {
		goto bt
	}
	ky = kv
bu:
	qn = m.G1
	if qn == 0 {
		goto bv
	}
	gu = gs
	gv = kx
bw:
	qq = m.G1
	kz = 0
	if base.B2i32(qq == kz)|base.B2i32(ky == kz) != 0 {
		goto bx
	}
by:
	qs = m.G1
	if qs == 0 {
		goto bz
	}
bA:
	qC = m.G1
	if qC == 1 {
		bU = ab
		bV = f
		bW = h
		bX = g
		bY = eb
		bZ = W
		b0 = gq
		b1 = e
		b2 = o
		b3 = dc
		b4 = d
		b5 = bq
		b6 = F
		b7 = a3
		b8 = gr
		b9 = 0
		goto f
	}
	goto av
br:
	qa = m.G2
	qb = m.G2
	qc = *(*int32)(unsafe.Add(a, uint32(qb)))
	*(*int32)(unsafe.Add(a, uint32(qa))) = qc - 8
	qd = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(qd)))
	qe = *(*int32)(unsafe.Add(a, uint32(kw)))
	qf = *(*int32)(unsafe.Add(a, uint32(kw)+4))
	gs = qe
	kx = qf
	goto bs
bB:
	qt = m.G2
	qu = *(*int32)(unsafe.Add(a, uint32(qt)))
	*(*int32)(unsafe.Add(a, uint32(qu))) = 0
	qv = m.G2
	qw = m.G2
	qx = *(*int32)(unsafe.Add(a, uint32(qw)))
	*(*int32)(unsafe.Add(a, uint32(qv))) = qx + 4
	qy = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(qy)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = gu
	*(*int32)(unsafe.Add(a, uint32(kA)+4)) = gv
	qz = m.G2
	qA = m.G2
	qB = *(*int32)(unsafe.Add(a, uint32(qA)))
	*(*int32)(unsafe.Add(a, uint32(qz))) = qB + 8
	goto bA
bt:
	qh = m.G2
	qi = m.G2
	qj = *(*int32)(unsafe.Add(a, uint32(qi)))
	*(*int32)(unsafe.Add(a, uint32(qh))) = qj - 4
	qk = m.G2
	ql = *(*int32)(unsafe.Add(a, uint32(qk)))
	qm = *(*int32)(unsafe.Add(a, uint32(ql)))
	ky = qm
	goto bu
bv:
	qo = m.G0
	gt = qo - 16
	m.G0 = gt
	*(*int32)(unsafe.Add(a, uint32(gt))) = gs
	qp = *(*int32)(unsafe.Add(a, _consts[55]))
	gu = qp
	gv = gt
	goto bw
bx:
	m.StepsLeft = b - 1
	Fn3962(m, gu, 16904395, gv)
	a = m.M
	b = m.StepsLeft
	qr = m.G1
	if qr == 1 {
		goto bB
	}
	goto by
bz:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	kB = 2
	kC = kB
	kD = e + kB
	goto ay
az:
	kE = C
	goto aA
aC:
	de = ac - ab
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = de
	qH = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if qH != 48 {
		ce = a4
		a6 = ac
		cf = de
		ed = dc
		goto p
	}
	if a4 == 1 {
		ce = a4
		a6 = ac
		cf = de
		ed = dc
		goto p
	}
	ec = 0
	if ec <= a4 {
		goto bC
	}
	ad = ec
bD:
	if ac == ad {
		G = ac
		N = de
		O = ec
		goto c
	}
	K = ac
	L = de
	df = ec
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = K + 1
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if kH == 48 {
		goto bF
	}
	if W&2 == 0 {
		G = K
		N = L
		O = df
		goto c
	}
	if kH != 95 {
		G = K
		N = L
		O = df
		goto c
	}
	if df != 0 {
		G = K
		N = L
		O = df
		goto c
	}
	qK = base.B2i32(ad == a5)
	if ad == a5 {
		G = K
		N = L
		O = qK
		goto c
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	qL = base.B2i32(dg == 0)
	if dg == 0 {
		G = K
		N = L
		O = qL
		goto c
	}
	qM = base.B2i32(dg == 32)
	if dg == 32 {
		G = K
		N = L
		O = qM
		goto c
	}
	kJ = 1
	if 4294967290 < uint32(base.I32_extend8_s(dg)-14) {
		G = K
		N = L
		O = kJ
		goto c
	}
	gB = L
	gC = kJ
bG:
	if a5 != ad {
		K = a5
		L = gB
		df = gC
		goto bE
	}
	G = ad
	N = gB
	O = gC
c:
	if ad == 0 {
		ce = a4
		a6 = G
		cf = N
		ed = O
		goto p
	}
	ce = ad - G
	a6 = G
	cf = N
	ed = O
p:
	qN = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	kK = int32(*(*int8)(unsafe.Add(a, uint32(qN)+uint32(_consts[1]))))
	kL = 0
	if base.B2i32(kL <= kK)&base.B2i32(kK < X) == kL {
		goto bH
	}
	if g != 0 {
		goto bI
	}
bJ:
	kO = d + 12
	gD = 0
	*(*int32)(unsafe.Add(a, uint32(kO))) = gD
	if ce != 0 {
		goto bK
	}
	kR = gD
	kS = gD
bL:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = kS
	qP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dh = kR
	br = ce
	gJ = qP
	k = a6
	gK = cf
	kT = ed
	goto aD
bC:
	ad = a4 + ac
	goto bD
bF:
	qI = base.B2i32(ad == a5)
	if ad == a5 {
		G = K
		N = L
		O = qI
		goto c
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if cd == 0 {
		G = K
		N = L
		O = cd
		goto c
	}
	if cd == 32 {
		G = K
		N = L
		O = cd
		goto c
	}
	qJ = base.B2i32(4294967290 < uint32(base.I32_extend8_s(cd)-14))
	if 4294967290 < uint32(base.I32_extend8_s(cd)-14) {
		G = K
		N = L
		O = qJ
		goto c
	}
	kI = L + 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = kI
	gB = kI
	gC = 0
	goto bG
bH:
	if cf != 0 {
		goto bM
	}
	kM = 2
bN:
	if h != 0 {
		goto bO
	}
	kN = 2
bP:
	u = h
	v = g
	D = a6
	w = kN
	x = d
	goto b
bM:
	kM = 1
	goto bN
bO:
	kN = kM
	goto bP
bI:
	*(*int32)(unsafe.Add(a, uint32(g))) = cf
	goto bJ
bK:
	gE = ce
	cg = 0
	ch = a6
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qO = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	gF = int32(*(*int8)(unsafe.Add(a, uint32(qO)+uint32(_consts[1]))))
	if gF == -1 {
		goto bQ
	}
	if X <= gF {
		goto bR
	}
	kP = X * cg
	ee = kP + gF
	if base.B2i32(int64(uint64(base.I64_extend_i32_u(X)*base.I64_extend_i32_u(cg))>>32) == 0)&base.B2i32(uint32(kP) <= uint32(ee)) == 0 {
		goto bS
	}
bT:
	gG = ch + 1
	if gE < 0 {
		cg = ee
		ch = gG
		goto E
	}
	kQ = gE - 1
	if kQ != 0 {
		gE = kQ
		cg = ee
		ch = gG
		goto E
	}
	gH = ee
	gI = gG
F:
	kR = gH
	kS = gI - a6
	goto bL
bQ:
	gH = cg
	gI = ch
	goto F
bR:
	gH = cg
	gI = ch
	goto F
bS:
	*(*int32)(unsafe.Add(a, uint32(kO))) = 1
	goto bT
aE:
	if gJ != 0 {
		kX = gK
		goto G
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ef = aL + k
	kU = base.B2i32(aL == 0)
	if aL == 0 {
		goto H
	}
	if W&2 == 0 {
		goto H
	}
	qR = int32(*(*uint8)(unsafe.Add(a, uint32(ef))))
	if qR == 95 {
		kX = kU
		goto G
	}
H:
	if h != 0 {
		goto bU
	}
bV:
	if g != 0 {
		goto bW
	}
bX:
	if h != 0 {
		a1 = dh
		f0 = br
		c3 = h
		c4 = g
		dO = X
		dP = W
		dQ = ef
		c5 = k
		c6 = kU
		dR = aL
		a2 = d
		c7 = bq
		dS = Q
		dT = F
		c8 = a3
		dU = R
		goto m
	}
	eg = 2
	qT = base.B2i32(aL == 0)
	if aL == 0 {
		bn = eg
		bo = d
		goto e
	}
	eh = br + k
	gL = base.B2i32(0 <= br)
	ei = qT
	aM = ef
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gL == 0 {
		goto bY
	}
	qU = base.B2i32(uint32(eh) <= uint32(aM))
	if uint32(eh) <= uint32(aM) {
		a1 = dh
		f0 = qU
		c3 = ei
		c4 = g
		dO = eh
		dP = W
		dQ = aM
		c5 = gL
		c6 = eg
		dR = aL
		a2 = d
		c7 = bq
		dS = Q
		dT = F
		c8 = a3
		dU = R
		goto m
	}
	qV = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	ej = qV
bZ:
	kV = aM + 1
	kW = base.B2i32(ej&255 == 32)
	if ej&255 == 32 {
		ei = kW
		aM = kV
		goto I
	}
	if 4294967291 <= uint32(base.I32_extend8_s(ej)-14) {
		ei = kW
		aM = kV
		goto I
	}
	bn = eg
	bo = d
	goto e
G:
	if br == 0 {
		goto b0
	}
	if h != 0 {
		goto J
	}
	qW = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if qW != 95 {
		goto J
	}
	da = g
	db = 2
	bT = d
	goto k
bU:
	*(*int32)(unsafe.Add(a, uint32(h))) = ef
	goto bV
bW:
	qS = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aL + qS
	goto bX
bY:
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if gM != 0 {
		ej = gM
		goto bZ
	}
	a1 = dh
	f0 = gM
	c3 = ei
	c4 = g
	dO = eh
	dP = W
	dQ = aM
	c5 = gL
	c6 = eg
	dR = aL
	a2 = d
	c7 = bq
	dS = Q
	dT = F
	c8 = a3
	dU = R
	goto m
K:
	if h != 0 {
		goto b1
	}
b2:
	if g != 0 {
		goto b3
	}
b4:
	k8 = X - 1
	ep = k8 & X
	Y = gU + k
	aO = k4
	dl = k8
	aP = k5
	T = gT
	aQ = k6
	aR = k7
	goto aF
b0:
	gN = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = gN
	k4 = W
	k5 = kX
	gT = gN
	k6 = bq
	k7 = a3
	gU = gN
	goto K
J:
	kY = 0
	ci = br
	cj = kY
	ck = k
	a7 = kY
	bs = k
	di = a3
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gO = ck + 1
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	if dj != 95 {
		goto b5
	}
	kZ = 95
	if cj&255 == 0 {
		ek = kZ
		el = a7
		em = bs
		en = di
		goto M
	}
	if h != 0 {
		cl = kZ
		bt = a7
		bu = bs
		cm = di
		goto g
	}
	da = g
	db = 2
	bT = d
	goto k
g:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bt
	k4 = cl
	k5 = ck
	gT = bt
	k6 = bu
	k7 = cm
	gU = bu - k
	goto K
l:
	if h != 0 {
		goto N
	}
	if aN&255 == 0 {
		goto N
	}
	da = g
	db = 2
	bT = d
	goto k
b6:
	dk = 0
	aN = ek
	a8 = el
	a9 = em
	ba = en
	goto l
M:
	if ci <= 0 {
		cj = ek
		ck = gO
		a7 = el
		bs = em
		di = en
		goto L
	}
	k0 = ci - 1
	if k0 != 0 {
		ci = k0
		cj = ek
		ck = gO
		a7 = el
		bs = em
		di = en
		goto L
	}
	goto b6
b5:
	if dj == 0 {
		dk = ci
		aN = cj
		a8 = a7
		a9 = bs
		ba = di
		goto l
	}
	gP = int32(*(*int8)(unsafe.Add(a, uint32(dj)+uint32(_consts[1]))))
	gQ = base.B2i32(gP < 0)
	if gP < 0 {
		dk = ci
		aN = cj
		a8 = a7
		a9 = bs
		ba = gQ
		goto l
	}
	if X <= gP {
		dk = ci
		aN = cj
		a8 = a7
		a9 = bs
		ba = gQ
		goto l
	}
	ek = 0
	el = a7 + 1
	em = gO
	en = gQ
	goto M
N:
	if dj == 0 {
		cl = aN
		bt = a8
		bu = a9
		cm = ba
		goto g
	}
	if h != 0 {
		cl = aN
		bt = a8
		bu = a9
		cm = ba
		goto g
	}
	if dk == 0 {
		cl = aN
		bt = a8
		bu = a9
		cm = ba
		goto g
	}
	gR = dj
	eo = dk
	gS = ck + 1
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gR&255 == 32 {
		goto O
	}
	if uint32(base.I32_extend8_s(gR)-9) <= 4 {
		goto O
	}
	u = h
	v = g
	D = k
	w = 2
	x = d
	goto b
b8:
	cl = aN
	bt = a8
	bu = a9
	cm = ba
	goto g
O:
	if 0 < eo {
		goto b9
	}
	k2 = eo
ca:
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(gS))))
	if k3 != 0 {
		gR = k3
		eo = k2
		gS = gS + 1
		goto b7
	}
	goto b8
b9:
	k1 = eo - 1
	if k1 == 0 {
		cl = aN
		bt = a8
		bu = a9
		cm = ba
		goto g
	}
	k2 = k1
	goto ca
b1:
	*(*int32)(unsafe.Add(a, uint32(h))) = gU + k
	goto b2
b3:
	qX = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = gT + qX
	goto b4
aG:
	if ep != 0 {
		lg = ep
		lh = h
		et = g
		cp = X
		goto aL
	}
	gV = 32 - base.I32_clz(dl)
	k9 = 31
	la = 5
	lb = int32(uint32(T)>>(uint(la)%32)) * gV
	qZ = *(*int32)(unsafe.Add(a, _consts[56]))
	dm = gV
	eq = qZ
	er = int32(uint32(gV*(T&k9)+k9)>>(uint(la)%32)) + lb
	gW = lb
	goto aH
aI:
	m.StepsLeft = b - 1
	q1 = Fn3221(m, eq, er, F)
	a = m.M
	b = m.StepsLeft
	lc = 1
	q2 = m.G1
	if q2 == lc {
		bU = dm
		bV = Y
		bW = eq
		bX = er
		bY = gW
		bZ = aO
		b0 = dl
		b1 = k
		b2 = aP
		b3 = T
		b4 = d
		b5 = aQ
		b6 = F
		b7 = aR
		b8 = R
		b9 = lc
		goto f
	}
	bb = q1
	goto aJ
aK:
	q4 = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+1)))
	if q4&64 != 0 {
		goto cb
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(bb+16)))
	gX = q5
cc:
	q6 = base.B2i32(uint32(Y) <= uint32(k))
	if uint32(Y) <= uint32(k) {
		cP = dm
		cQ = Y
		cR = q6
		bR = bb
		cS = gX
		cT = aO
		cU = dl
		cV = k
		cW = aP
		cX = T
		bS = d
		cY = aQ
		cZ = Q
		c0 = F
		c1 = aR
		c2 = R
		goto j
	}
	ld = Y
	dn = gX
	es = 0
	jI = 0
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cn = ld - 1
	q7 = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	oS = int64(*(*int8)(unsafe.Add(a, uint32(q7)+uint32(_consts[1]))))
	if oS < 0 {
		co = dn
		bv = es
		f3 = jI
		goto P
	}
	jJ = oS<<(uint(base.I64_extend_i32_u(es))%64) | jI
	gY = dm + es
	if gY < 32 {
		co = dn
		bv = gY
		f3 = jJ
		goto P
	}
	*(*uint32)(unsafe.Add(a, uint32(dn))) = uint32(jJ)
	co = dn + 4
	bv = gY - 32
	f3 = int64(uint64(jJ) >> 32)
P:
	le = base.B2i32(uint32(k) < uint32(cn))
	if uint32(k) < uint32(cn) {
		ld = cn
		dn = co
		es = bv
		jI = f3
		goto cd
	}
	lf = base.B2i32(bv == 0)
	if bv == 0 {
		cP = lf
		cQ = cn
		cR = le
		bR = bb
		cS = co
		cT = aO
		cU = bv
		cV = k
		cW = aP
		cX = T
		bS = d
		cY = aQ
		cZ = Q
		c0 = F
		c1 = aR
		c2 = R
		goto j
	}
	*(*uint32)(unsafe.Add(a, uint32(co))) = uint32(f3)
	cP = lf
	cQ = cn
	cR = le
	bR = bb
	cS = co
	cT = aO
	cU = bv
	cV = k
	cW = aP
	cX = T
	bS = d
	cY = aQ
	cZ = Q
	c0 = F
	c1 = aR
	c2 = R
	goto j
cb:
	gX = bb + 12
	goto cc
aM:
	gZ = *(*int32)(unsafe.Add(a, uint32(R<<2)+uint32(_consts[57])))
	li = 1
	q9 = base.I32_div_u_s(T+gZ-li, gZ)
	lj = q9 << (uint(li) % 32)
	cq = lj
	cr = base.B2i32(69 < uint32(lj))
	do = gZ
	goto aN
aO:
	lk = ra
	goto aP
aQ:
	rb = m.G1
	if base.B2i32(rb == 0)|base.B2i32(Q == 2) != 0 {
		goto ce
	}
	ha = cq
	hb = Y
	hc = cr
	hd = et
	he = cp
	hf = aO
	hg = do
	hh = k
	hi = aP
	hj = T
	lD = c
	lE = c
	lF = c
	hk = d
	lG = c
	hl = aQ
	hm = Q
	lH = c
	lI = c
	hn = F
	lJ = c
	ho = aR
	hp = R
	lK = c
	lL = c
	lM = c
	lN = c
	lO = c
	lP = c
cf:
	rO = m.G1
	if rO == 0 {
		cP = ha
		cQ = hb
		cR = hc
		bR = hd
		cS = he
		cT = hf
		cU = hg
		cV = hh
		cW = hi
		cX = hj
		bS = hk
		cY = hl
		cZ = hm
		c0 = hn
		c1 = ho
		c2 = hp
		goto j
	}
	ez = ha
	eA = hb
	hq = hc
	hr = hd
	eB = he
	hs = hf
	eC = hg
	eD = hh
	ht = hi
	eE = hj
	lQ = lD
	lR = lE
	lS = lF
	hu = hk
	lT = lG
	hv = hl
	hw = hm
	lU = lH
	lV = lI
	eF = hn
	lW = lJ
	hx = ho
	hy = hp
	lX = lK
	lY = lL
	lZ = lM
	l6 = lN
	l7 = lO
	l8 = lP
	goto aR
ce:
	rc = m.G1
	if rc == 2 {
		goto cg
	}
	dp = cq
	g0 = cp
	g1 = F
	g2 = c
	ll = c
	eu = k
	ev = Y
ch:
	ro = m.G1
	if ro == 2 {
		goto ci
	}
	lm = 0
cj:
	rv = m.G1
	if rv == 0 {
		goto ck
	}
	g3 = ll
cl:
	rx = m.G1
	ln = 0
	if base.B2i32(rx == ln)|base.B2i32(lm == ln) != 0 {
		goto cm
	}
	dq = g2
cn:
	rA = m.G1
	if rA == 0 {
		goto co
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	rN = m.G1
	if rN == 1 {
		bU = cq
		bV = Y
		bW = cr
		bX = et
		bY = cp
		bZ = aO
		b0 = do
		b1 = k
		b2 = aP
		b3 = T
		b4 = d
		b5 = aQ
		b6 = F
		b7 = aR
		b8 = R
		b9 = 2
		goto f
	}
	ha = cq
	hb = Y
	hc = cr
	hd = lC
	he = cp
	hf = aO
	hg = do
	hh = k
	hi = aP
	hj = T
	lD = c
	lE = c
	lF = c
	hk = d
	lG = c
	hl = aQ
	hm = Q
	lH = c
	lI = c
	hn = F
	lJ = c
	ho = aR
	hp = R
	lK = c
	lL = c
	lM = c
	lN = c
	lO = c
	lP = c
	goto cf
cg:
	rd = m.G2
	re = m.G2
	rf = *(*int32)(unsafe.Add(a, uint32(re)))
	*(*int32)(unsafe.Add(a, uint32(rd))) = rf - 28
	rg = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(rg)))
	rh = *(*int32)(unsafe.Add(a, uint32(bw)))
	ri = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	rj = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	rk = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	rl = *(*int32)(unsafe.Add(a, uint32(bw)+16))
	rm = *(*int32)(unsafe.Add(a, uint32(bw)+20))
	rn = *(*int32)(unsafe.Add(a, uint32(bw)+24))
	dp = rk
	g0 = rl
	g1 = rh
	g2 = rn
	ll = rm
	eu = ri
	ev = rj
	goto ch
cp:
	rE = m.G2
	rF = *(*int32)(unsafe.Add(a, uint32(rE)))
	*(*int32)(unsafe.Add(a, uint32(rF))) = 0
	rG = m.G2
	rH = m.G2
	rI = *(*int32)(unsafe.Add(a, uint32(rH)))
	*(*int32)(unsafe.Add(a, uint32(rG))) = rI + 4
	rJ = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(rJ)))
	*(*int32)(unsafe.Add(a, uint32(by))) = g1
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = eu
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = ev
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = dp
	*(*int32)(unsafe.Add(a, uint32(by)+16)) = g0
	*(*int32)(unsafe.Add(a, uint32(by)+20)) = g3
	*(*int32)(unsafe.Add(a, uint32(by)+24)) = g2
	rK = m.G2
	rL = m.G2
	rM = *(*int32)(unsafe.Add(a, uint32(rL)))
	*(*int32)(unsafe.Add(a, uint32(rK))) = rM + 28
	lC = 0
	goto Q
ci:
	rp = m.G2
	rq = m.G2
	rr = *(*int32)(unsafe.Add(a, uint32(rq)))
	*(*int32)(unsafe.Add(a, uint32(rp))) = rr - 4
	rs = m.G2
	rt = *(*int32)(unsafe.Add(a, uint32(rs)))
	ru = *(*int32)(unsafe.Add(a, uint32(rt)))
	lm = ru
	goto cj
ck:
	rw = *(*int32)(unsafe.Add(a, _consts[56]))
	g3 = rw
	goto cl
cm:
	m.StepsLeft = b - 1
	ry = Fn3221(m, g3, dp, g1)
	a = m.M
	b = m.StepsLeft
	rz = m.G1
	if rz == 1 {
		goto cp
	}
	dq = ry
	goto cn
co:
	rB = int32(*(*uint8)(unsafe.Add(a, uint32(dq)+1)))
	if rB&64 != 0 {
		goto cq
	}
	rC = *(*int32)(unsafe.Add(a, uint32(dq+16)))
	ew = rC
cr:
	if dp == 0 {
		goto R
	}
	lo = dp << 2
	if lo == 0 {
		goto R
	}
	base.MemoryFill(m, ew, int32(0), lo)
R:
	if uint32(eu) < uint32(ev) {
		goto cs
	}
ct:
	lC = dq
	goto Q
cq:
	ew = dq + 12
	goto cr
cs:
	dW = base.I64_extend_i32_s(g0)
	dr = 1
	g4 = eu
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rD = int32(*(*uint8)(unsafe.Add(a, uint32(g4))))
	oT = int64(*(*int8)(unsafe.Add(a, uint32(rD)+uint32(_consts[1]))))
	if 0 <= oT {
		goto cv
	}
	lA = dr
cw:
	lB = g4 + 1
	if ev != lB {
		dr = lA
		g4 = lB
		goto cu
	}
	goto ct
cv:
	lp = 0
	cs = dr
	g5 = dr
	aS = lp
	g6 = lp
	f4 = oT
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(cs) <= uint32(aS) {
		g8 = aS
		f6 = f4
		goto S
	}
	if (cs-aS)&3 != 0 {
		goto cy
	}
	ey = aS
	jK = f4
cz:
	if uint32(g6+(dr-1)-aS) < 3 {
		g8 = ey
		f6 = jK
		goto S
	}
	bx = ew + ey<<2
	lv = ey
	oX = jK
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yx = int64(*(*uint32)(unsafe.Add(a, uint32(bx))))
	oY = dW*yx + oX
	*(*uint32)(unsafe.Add(a, uint32(bx))) = uint32(oY)
	lw = 4
	lx = bx + lw
	yy = int64(*(*uint32)(unsafe.Add(a, uint32(lx))))
	f5 = 32
	oZ = dW*yy + int64(uint64(oY)>>(uint(f5)%64))
	*(*uint32)(unsafe.Add(a, uint32(lx))) = uint32(oZ)
	ly = bx + 8
	yz = int64(*(*uint32)(unsafe.Add(a, uint32(ly))))
	o0 = dW*yz + int64(uint64(oZ)>>(uint(f5)%64))
	*(*uint32)(unsafe.Add(a, uint32(ly))) = uint32(o0)
	lz = bx + 12
	yA = int64(*(*uint32)(unsafe.Add(a, uint32(lz))))
	o1 = dW*yA + int64(uint64(o0)>>(uint(f5)%64))
	*(*uint32)(unsafe.Add(a, uint32(lz))) = uint32(o1)
	o2 = int64(uint64(o1) >> (uint(f5) % 64))
	g7 = lv + lw
	if uint32(g7) < uint32(cs) {
		bx = bx + 16
		lv = g7
		oX = o2
		goto cA
	}
	g8 = g7
	f6 = o2
S:
	g9 = 1
	if f6 != 0 {
		cs = cs + g9
		g5 = g5 + g9
		aS = g8
		g6 = g6 + g9
		f4 = f6
		goto cx
	}
	lA = cs
	goto cw
cy:
	ex = ew + aS<<2
	lq = (g5 - aS) & 3
	lr = aS
	oU = f4
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yw = int64(*(*uint32)(unsafe.Add(a, uint32(ex))))
	oV = dW*yw + oU
	*(*uint32)(unsafe.Add(a, uint32(ex))) = uint32(oV)
	ls = 1
	lt = lr + ls
	oW = int64(uint64(oV) >> 32)
	lu = lq - ls
	if lu != 0 {
		ex = ex + 4
		lq = lu
		lr = lt
		oU = oW
		goto cB
	}
	ey = lt
	jK = oW
	goto cz
aS:
	ct = 0
	rQ = m.G1
	if rQ == 2 {
		goto cC
	}
	ae = eA
	l9 = ct
	af = eE
	eG = ct
	ma = ct
	ag = eD
	eH = ct
	l = ez
	eI = ct
	cu = lQ
	bz = lR
	mb = lS
	Z = eC
	mc = ct
	bA = lU
	bB = lV
	bC = lW
	ds = eB
	bD = lX
	bE = lY
	bF = lZ
	bG = l6
	bH = l7
	bI = l8
	hz = eF
cD:
	sk = m.G1
	if sk == 2 {
		goto cE
	}
	aa = lT
cF:
	sr = m.G1
	if sr == 0 {
		goto cG
	}
	bJ = l9
	hA = ma
	cv = mb
	cw = mc
cH:
	st = m.G1
	if st == 0 {
		goto cI
	}
	eK = eG
	eL = hA
cJ:
	sv = m.G1
	mf = 0
	if base.B2i32(sv == mf)|base.B2i32(aa == mf) != 0 {
		goto cK
	}
	mr = eL
cL:
	ms = eK
	bM = mr
cM:
	tg = m.G1
	if tg == 0 {
		goto cN
	}
	hM = ms
	dw = eH
	bc = eI
	bd = cv
cO:
	ti = m.G1
	if ti == 0 {
		goto cP
	}
	eT = hM
cQ:
	tk = m.G1
	if base.B2i32(tk == 0)|base.B2i32(aa == 1) != 0 {
		goto cR
	}
	p = bJ
cS:
	tn = m.G1
	if tn == 0 {
		goto cT
	}
	hP = eT
	hQ = dw
	hR = cu
cU:
	tq = m.G1
	if base.B2i32(tq == 0)|base.B2i32(aa == 2) != 0 {
		goto cV
	}
cW:
	tQ = m.G1
	if tQ != 0 {
		goto cX
	}
	mF = p
cY:
	eX = p
	hV = hP
	dz = mF
	dA = hR
T:
	tR = m.G1
	if tR == 0 {
		goto cZ
	}
	hY = eX
	hZ = hV
	h0 = bM
	h1 = dz
	h2 = bc
	h3 = dA
	e2 = bd
c0:
	tV = m.G1
	if base.B2i32(tV == 0)|base.B2i32(aa == 3) != 0 {
		goto c1
	}
c2:
	uq = m.G1
	if uq == 0 {
		goto c3
	}
	e4 = ae
	e5 = hY
	e6 = af
	h7 = hZ
	cz = h0
	e7 = h1
	e8 = h2
	e9 = h3
	fa = e2
U:
	ur = m.G1
	if ur != 0 {
		goto c4
	}
	fb = base.B2i32(3 <= uint32(l))
c5:
	us = m.G1
	if us == 0 {
		goto c6
	}
	mS = e4
	mT = fb
	mU = e8
	mV = bB
	bf = bH
c7:
	ia = mS
	ib = e5
	ic = e6
	id = h7
	ie = cz
	ig = mT
	ih = e7
	ii = mU
	ij = e9
	ik = bz
	il = fa
	im = Z
	in = bA
	io = mV
	ip = bC
	iq = bD
	ir = bE
	is = bF
	it = bG
	iu = bI
	h9 = ia
	mW = ib
	mX = ic
	mY = id
	U = ie
	mZ = ig
	V = ih
	s = ii
	m0 = ij
	m1 = ik
	m2 = il
	m3 = im
	m4 = in
	cA = io
	m5 = ip
	m6 = iq
	m7 = ir
	m8 = is
	m9 = it
	na = iu
c8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ut = m.G1
	if ut == 0 {
		goto c9
	}
	nb = h9
	nc = mW
	n = mX
	S = mY
	nd = mZ
	ah = m2
	ne = m3
	ai = m6
	aj = m7
	ak = m8
	aT = na
da:
	r = nb
	P = nc
	aU = nd
	iw = m0
	nf = m1
	cB = ne
	ix = m4
	iy = m5
	dD = m9
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uu = m.G1
	if uu != 0 {
		goto dc
	}
	fc = base.B2i32(uint32(r) < uint32(n))
dd:
	uv = m.G1
	if uv == 0 {
		goto de
	}
	H = iw
	fd = fc
	dE = ix
	dF = iy
df:
	uy = m.G1
	if base.B2i32(uy == 0)|base.B2i32(aa == 4) != 0 {
		goto dg
	}
dh:
	vc = m.G1
	if vc == 0 {
		goto di
	}
	iR = H
	nJ = fd
	iS = dE
	iT = dF
dj:
	vi = m.G1
	if vi != 0 {
		goto dk
	}
	fm = base.B2i32(uint32(r) < uint32(s))
dl:
	vj = m.G1
	if vj == 0 {
		goto dm
	}
	I = iR
	fn = fm
	dH = iS
	dI = iT
	dJ = dD
dn:
	vm = m.G1
	if base.B2i32(vm == 0)|base.B2i32(aa == 5) != 0 {
		goto do
	}
dp:
	v0 = m.G1
	if v0 == 0 {
		goto dq
	}
	fw = I
	jc = fn
	fx = dH
	fy = dI
	fz = dJ
dr:
	v6 = m.G1
	if v6 == 0 {
		goto ds
	}
	of = fw
	og = jc
dt:
	bi = of
	fA = og
	bj = fx
	bk = fy
	bl = fz
q:
	v8 = m.G1
	if v8 == 0 {
		goto du
	}
	jd = r
	dL = P
	je = aU
	dM = fA
	dN = cB
dv:
	v9 = m.G1
	if v9 != 0 {
		goto dw
	}
	cM = cA + 1
dx:
	wa = m.G1
	if base.B2i32(wa == 0)|base.B2i32(aa == 6) != 0 {
		goto dy
	}
	fC = V
dz:
	wd = m.G1
	if wd == 0 {
		goto dA
	}
	fD = jd
	jf = dL
	jg = je
	jh = fC
	ji = bi
	jj = dM
	jk = dN
	jl = bj
	jm = cM
	jn = bk
	jo = bl
dB:
	we = m.G1
	if base.B2i32(we == 0)|base.B2i32(aa == 7) != 0 {
		goto dC
	}
dD:
	wJ = m.G1
	if wJ == 0 {
		goto dE
	}
	js = fD
	fF = jf
	fG = n
	cN = S
	fH = U
	jt = jg
	fI = jh
	fJ = s
	fK = ji
	fL = jj
	fM = ah
	fN = jk
	fO = jl
	fP = jm
	fQ = jn
	fR = ai
	fS = aj
	fT = ak
	fU = jo
	fV = bf
	fW = aT
V:
	wK = m.G1
	if wK == 0 {
		goto dF
	}
	bm = js
	fY = jt
	jy = l
dG:
	wN = m.G1
	if base.B2i32(wN == 0)|base.B2i32(aa == 8) != 0 {
		goto dH
	}
	cO = fG
dI:
	wQ = m.G1
	if wQ == 0 {
		goto dJ
	}
	ox = fF
dK:
	wW = m.G1
	if base.B2i32(wW == 0)|base.B2i32(aa == 9) != 0 {
		goto dL
	}
dM:
	xr = m.G1
	if xr == 0 {
		goto dN
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	xB = m.G1
	if xB == 1 {
		bU = ez
		bV = eA
		bW = hq
		bX = hr
		bY = eB
		bZ = hs
		b0 = eC
		b1 = eD
		b2 = ht
		b3 = eE
		b4 = hu
		b5 = hv
		b6 = eF
		b7 = hx
		b8 = hy
		b9 = 3
		goto f
	}
	oF = oE
	goto aT
cC:
	rR = m.G2
	rS = m.G2
	rT = *(*int32)(unsafe.Add(a, uint32(rS)))
	*(*int32)(unsafe.Add(a, uint32(rR))) = rT - 100
	rU = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(rU)))
	rV = *(*int32)(unsafe.Add(a, uint32(i)))
	rW = *(*int32)(unsafe.Add(a, uint32(i)+12))
	rX = *(*int32)(unsafe.Add(a, uint32(i)+16))
	rY = *(*int32)(unsafe.Add(a, uint32(i)+20))
	rZ = *(*int32)(unsafe.Add(a, uint32(i)+24))
	r0 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	r1 = *(*int32)(unsafe.Add(a, uint32(i)+32))
	r2 = *(*int32)(unsafe.Add(a, uint32(i)+36))
	r3 = *(*int32)(unsafe.Add(a, uint32(i)+40))
	r4 = *(*int32)(unsafe.Add(a, uint32(i)+44))
	r5 = *(*int32)(unsafe.Add(a, uint32(i)+48))
	r6 = *(*int32)(unsafe.Add(a, uint32(i)+52))
	r7 = *(*int32)(unsafe.Add(a, uint32(i)+56))
	r8 = *(*int32)(unsafe.Add(a, uint32(i)+60))
	r9 = *(*int32)(unsafe.Add(a, uint32(i)+64))
	sa = *(*int32)(unsafe.Add(a, uint32(i)+68))
	sb = *(*int32)(unsafe.Add(a, uint32(i)+72))
	sc = *(*int32)(unsafe.Add(a, uint32(i)+76))
	sd = *(*int32)(unsafe.Add(a, uint32(i)+80))
	se = *(*int32)(unsafe.Add(a, uint32(i)+84))
	sf = *(*int32)(unsafe.Add(a, uint32(i)+88))
	sg = *(*int32)(unsafe.Add(a, uint32(i)+92))
	sh = *(*int32)(unsafe.Add(a, uint32(i)+96))
	si = *(*int32)(unsafe.Add(a, uint32(i)+4))
	sj = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ae = sj
	l9 = r0
	af = rW
	eG = r2
	ma = r1
	ag = si
	eH = r3
	l = rX
	eI = r7
	cu = r4
	bz = r5
	mb = r6
	Z = rY
	mc = r9
	bA = r8
	bB = sa
	bC = sb
	ds = rZ
	bD = sc
	bE = sd
	bF = se
	bG = sf
	bH = sg
	bI = sh
	hz = rV
	goto cD
d:
	xs = m.G2
	xt = *(*int32)(unsafe.Add(a, uint32(xs)))
	*(*int32)(unsafe.Add(a, uint32(xt))) = aJ
	xu = m.G2
	xv = m.G2
	xw = *(*int32)(unsafe.Add(a, uint32(xv)))
	*(*int32)(unsafe.Add(a, uint32(xu))) = xw + 4
	xx = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(xx)))
	*(*int32)(unsafe.Add(a, uint32(j))) = hz
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = au
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = az
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = ds
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = ao
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = ar
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = aq
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = at
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = aw
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = ax
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = ay
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = av
	*(*int32)(unsafe.Add(a, uint32(j)+60)) = aA
	*(*int32)(unsafe.Add(a, uint32(j)+64)) = cw
	*(*int32)(unsafe.Add(a, uint32(j)+68)) = aB
	*(*int32)(unsafe.Add(a, uint32(j)+72)) = aC
	*(*int32)(unsafe.Add(a, uint32(j)+76)) = aD
	*(*int32)(unsafe.Add(a, uint32(j)+80)) = aE
	*(*int32)(unsafe.Add(a, uint32(j)+84)) = aF
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = aG
	*(*int32)(unsafe.Add(a, uint32(j)+92)) = aH
	*(*int32)(unsafe.Add(a, uint32(j)+96)) = aI
	xy = m.G2
	xz = m.G2
	xA = *(*int32)(unsafe.Add(a, uint32(xz)))
	*(*int32)(unsafe.Add(a, uint32(xy))) = xA + 100
	oE = 0
	goto W
cE:
	sl = m.G2
	sm = m.G2
	sn = *(*int32)(unsafe.Add(a, uint32(sm)))
	*(*int32)(unsafe.Add(a, uint32(sl))) = sn - 4
	so = m.G2
	sp = *(*int32)(unsafe.Add(a, uint32(so)))
	sq = *(*int32)(unsafe.Add(a, uint32(sp)))
	aa = sq
	goto cF
cG:
	ss = m.G0
	eJ = ss - 16
	m.G0 = eJ
	*(*int32)(unsafe.Add(a, uint32(eJ)+12)) = 0
	md = l << 1
	bJ = eJ
	hA = base.B2i32(255 < uint32(md))
	cv = md
	cw = eJ
	goto cH
cI:
	if hA == 0 {
		goto dO
	}
	su = base.B2i32(1073741824 <= uint32(cv))
	if 1073741824 <= uint32(cv) {
		hY = bJ
		hZ = eG
		h0 = su
		h1 = eH
		h2 = eI
		h3 = cu
		e2 = cv
		goto c0
	}
	eK = l << 3
	eL = cw + 12
	goto cJ
dO:
	me = bJ - (l<<3+15)&-16
	m.G0 = me
	ms = eG
	bM = me
	goto cM
cK:
	dt = 0
	sw = m.G1
	if sw == 2 {
		goto dP
	}
	hB = eL
	du = eK
	hC = 1
	mg = dt
	mh = dt
	eM = dt
	eN = dt
dQ:
	sI = m.G1
	if sI == 2 {
		goto dR
	}
	eO = dt
dS:
	sP = m.G1
	if sP == 0 {
		goto dT
	}
	eP = mg
	eQ = mh
dU:
	sR = m.G1
	if sR == 0 {
		goto dV
	}
	eR = hB
dW:
	sT = m.G1
	mj = 0
	if base.B2i32(sT == mj)|base.B2i32(eO == mj) != 0 {
		goto dX
	}
dY:
	sV = m.G1
	if sV == 0 {
		goto dZ
	}
	dv = eR
d0:
	sW = m.G1
	if sW == 0 {
		goto d1
	}
	eS = eP
d2:
	sX = m.G1
	if base.B2i32(sX == 0)|base.B2i32(eO == 1) != 0 {
		goto d3
	}
	cx = eS
d4:
	s0 = m.G1
	if s0 == 0 {
		goto d5
	}
	hD = eM
	hE = eN
d6:
	s2 = m.G1
	if base.B2i32(s2 == 0)|base.B2i32(eO == 2) != 0 {
		goto d7
	}
	hF = dv
d8:
	s5 = m.G1
	if s5 == 0 {
		goto d9
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	tf = m.G1
	if tf == 1 {
		an = ae
		ao = bJ
		ap = af
		aq = eK
		ar = eL
		as = ag
		at = eH
		au = l
		av = eI
		aw = cu
		ax = bz
		ay = cv
		az = Z
		aA = bA
		aB = bB
		aC = bC
		aD = bD
		aE = bE
		aF = bF
		aG = bG
		aH = bH
		aI = bI
		aJ = 0
		goto d
	}
	mr = mq
	goto cL
dP:
	sx = m.G2
	sy = m.G2
	sz = *(*int32)(unsafe.Add(a, uint32(sy)))
	*(*int32)(unsafe.Add(a, uint32(sx))) = sz - 28
	sA = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(sA)))
	sB = *(*int32)(unsafe.Add(a, uint32(bK)))
	sC = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	sD = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	sE = *(*int32)(unsafe.Add(a, uint32(bK)+16))
	sF = *(*int32)(unsafe.Add(a, uint32(bK)+20))
	sG = *(*int32)(unsafe.Add(a, uint32(bK)+24))
	sH = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	hB = sB
	du = sH
	hC = sC
	mg = sD
	mh = sE
	eM = sF
	eN = sG
	goto dQ
r:
	s6 = m.G2
	s7 = *(*int32)(unsafe.Add(a, uint32(s6)))
	*(*int32)(unsafe.Add(a, uint32(s7))) = hK
	s8 = m.G2
	s9 = m.G2
	ta = *(*int32)(unsafe.Add(a, uint32(s9)))
	*(*int32)(unsafe.Add(a, uint32(s8))) = ta + 4
	tb = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(tb)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = hG
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = du
	*(*int32)(unsafe.Add(a, uint32(bL)+8)) = hC
	*(*int32)(unsafe.Add(a, uint32(bL)+12)) = hH
	*(*int32)(unsafe.Add(a, uint32(bL)+16)) = eQ
	*(*int32)(unsafe.Add(a, uint32(bL)+20)) = hI
	*(*int32)(unsafe.Add(a, uint32(bL)+24)) = hJ
	tc = m.G2
	td = m.G2
	te = *(*int32)(unsafe.Add(a, uint32(td)))
	*(*int32)(unsafe.Add(a, uint32(tc))) = te + 28
	mq = 0
	goto X
dR:
	sJ = m.G2
	sK = m.G2
	sL = *(*int32)(unsafe.Add(a, uint32(sK)))
	*(*int32)(unsafe.Add(a, uint32(sJ))) = sL - 4
	sM = m.G2
	sN = *(*int32)(unsafe.Add(a, uint32(sM)))
	sO = *(*int32)(unsafe.Add(a, uint32(sN)))
	eO = sO
	goto dS
dT:
	sQ = m.G0
	mi = sQ - 16
	m.G0 = mi
	eP = base.B2i32(0 <= du)
	eQ = mi
	goto dU
dV:
	if eP != 0 {
		dv = hB
		goto d0
	}
	sS = *(*int32)(unsafe.Add(a, _consts[55]))
	eR = sS
	goto dW
dX:
	mk = 0
	m.StepsLeft = b - 1
	Fn3962(m, eR, 16964780, mk)
	a = m.M
	b = m.StepsLeft
	sU = m.G1
	if sU == 1 {
		hG = eR
		hH = eP
		hI = eM
		hJ = eN
		hK = mk
		goto r
	}
	goto dY
dZ:
	base.Wasm_trap_unreachable()
	for {
	}
d1:
	ml = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(eQ)+12)) = ml
	eS = ml
	goto d2
d3:
	mm = 0
	m.StepsLeft = b - 1
	sY = Fn4428(m, eS, mm, 32794, 1610612736, mm, 16)
	a = m.M
	b = m.StepsLeft
	mn = 1
	sZ = m.G1
	if sZ == mn {
		hG = dv
		hH = eS
		hI = eM
		hJ = eN
		hK = mn
		goto r
	}
	cx = sY
	goto d4
d5:
	m.StepsLeft = b - 1
	Fn4438(m)
	a = m.M
	b = m.StepsLeft
	mo = cx + 12
	s1 = 0
	*(*uint8)(unsafe.Add(a, uint32(mo))) = uint8(s1)
	mp = cx + 4
	*(*int64)(unsafe.Add(a, uint32(mp))) = 0
	*(*int32)(unsafe.Add(a, uint32(dv))) = cx
	hD = mo
	hE = mp
	goto d6
d7:
	m.StepsLeft = b - 1
	s3 = Fn4561(m, du)
	a = m.M
	b = m.StepsLeft
	s4 = m.G1
	if s4 == 1 {
		hG = dv
		hH = cx
		hI = hD
		hJ = hE
		hK = 2
		goto r
	}
	hF = s3
	goto d8
d9:
	*(*int32)(unsafe.Add(a, uint32(cx+8))) = du
	*(*int32)(unsafe.Add(a, uint32(hE))) = hF
	*(*uint8)(unsafe.Add(a, uint32(hD))) = uint8(hC)
	m.G0 = eQ + 16
	mq = hF
	goto X
cN:
	mt = ds - 2
	hL = mt * 132
	th = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[59])))
	hM = hL
	dw = th
	bc = hL + 18706208
	bd = mt
	goto cO
cP:
	if dw != 0 {
		eX = bJ
		hV = hM
		dz = dw
		dA = cu
		goto T
	}
	tj = *(*int32)(unsafe.Add(a, _consts[56]))
	eT = tj
	goto cQ
cR:
	hN = 1
	m.StepsLeft = b - 1
	tl = Fn3221(m, eT, 2, hN)
	a = m.M
	b = m.StepsLeft
	tm = m.G1
	if tm == hN {
		an = ae
		ao = bJ
		ap = af
		aq = eT
		ar = bM
		as = ag
		at = dw
		au = l
		av = bc
		aw = cu
		ax = bz
		ay = bd
		az = Z
		aA = bA
		aB = bB
		aC = bC
		aD = bD
		aE = bE
		aF = bF
		aG = bG
		aH = bH
		aI = bI
		aJ = hN
		goto d
	}
	p = tl
	goto cS
cT:
	hO = *(*int32)(unsafe.Add(a, uint32(bd<<2)+uint32(_consts[57])))
	yB = *(*int64)(unsafe.Add(a, uint32(bd<<3)+uint32(_consts[60])))
	to = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if to&64 != 0 {
		goto ea
	}
	tp = *(*int32)(unsafe.Add(a, uint32(p+16)))
	mu = tp
eb:
	*(*int64)(unsafe.Add(a, uint32(mu))) = yB
	if p == 0 {
		goto Y
	}
	if p&3 != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(p+4))) = 0
Y:
	*(*int32)(unsafe.Add(a, uint32(bd*132)+uint32(_consts[61]))) = hO
	dx = *(*int32)(unsafe.Add(a, uint32(bc)))
	if dx != 0 {
		goto ec
	}
	eU = p
ed:
	*(*int32)(unsafe.Add(a, uint32(bc))) = eU
	if dx != 0 {
		eX = p
		hV = eU
		dz = dx
		dA = hO
		goto T
	}
	hP = eU
	hQ = dx
	hR = hO
	goto cU
ea:
	mu = p + 12
	goto eb
ec:
	eU = dx
	goto ed
cV:
	tr = m.G1
	if tr == 2 {
		goto ee
	}
	mv = 0
ef:
	ty = m.G1
	if ty == 0 {
		goto eg
	}
eh:
	tH = m.G1
	mD = 0
	if base.B2i32(tH == mD)|base.B2i32(mv == mD) != 0 {
		goto ei
	}
ej:
	tJ = m.G1
	if tJ == 0 {
		goto ek
	}
Z:
	tP = m.G1
	if tP == 1 {
		an = ae
		ao = p
		ap = af
		aq = hP
		ar = bM
		as = ag
		at = hQ
		au = l
		av = bc
		aw = hR
		ax = bz
		ay = bd
		az = Z
		aA = bA
		aB = bB
		aC = bC
		aD = bD
		aE = bE
		aF = bF
		aG = bG
		aH = bH
		aI = bI
		aJ = 2
		goto d
	}
	goto cW
el:
	tK = m.G2
	tL = *(*int32)(unsafe.Add(a, uint32(tK)))
	*(*int32)(unsafe.Add(a, uint32(tL))) = mE
	tM = m.G2
	tN = m.G2
	tO = *(*int32)(unsafe.Add(a, uint32(tN)))
	*(*int32)(unsafe.Add(a, uint32(tM))) = tO + 4
	goto Z
ee:
	ts = m.G2
	tt = m.G2
	tu = *(*int32)(unsafe.Add(a, uint32(tt)))
	*(*int32)(unsafe.Add(a, uint32(ts))) = tu - 4
	tv = m.G2
	tw = *(*int32)(unsafe.Add(a, uint32(tv)))
	tx = *(*int32)(unsafe.Add(a, uint32(tw)))
	mv = tx
	goto ef
eg:
	tz = m.G0
	cy = tz - 16
	m.G0 = cy
	*(*int32)(unsafe.Add(a, uint32(cy)+8)) = p
	if p == 0 {
		goto s
	}
	if p&3 != 0 {
		goto s
	}
	mw = *(*int32)(unsafe.Add(a, uint32(p)))
	if mw&30 != 2 {
		goto aa
	}
	if mw&4096 != 0 {
		goto s
	}
	tA = *(*int32)(unsafe.Add(a, uint32(p)))
	dy = tA
em:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mx = dy | 4096
	if mx == dy {
		goto aa
	}
	eV = *(*int32)(unsafe.Add(a, uint32(p)))
	if dy == eV {
		goto en
	}
	my = eV
eo:
	*(*int32)(unsafe.Add(a, uint32(p))) = my
	if dy != eV {
		dy = eV
		goto em
	}
aa:
	mz = *(*int32)(unsafe.Add(a, _consts[62]))
	if mz == 0 {
		goto ep
	}
	be = mz
eq:
	eW = *(*int32)(unsafe.Add(a, uint32(be+132)))
	tD = *(*int32)(unsafe.Add(a, uint32(be+136)))
	if eW != tD {
		goto er
	}
	mB = be + 128
	tF = *(*int32)(unsafe.Add(a, uint32(mB)))
	if eW != 0 {
		goto es
	}
	hS = 64
et:
	m.StepsLeft = b - 1
	hT = Fn9836(m, tF, hS<<2)
	a = m.M
	b = m.StepsLeft
	if hT == 0 {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(be+136))) = hS
	*(*int32)(unsafe.Add(a, uint32(mB))) = hT
	tG = *(*int32)(unsafe.Add(a, uint32(be+132)))
	hU = tG
	mC = hT
eu:
	*(*int32)(unsafe.Add(a, uint32(be+132))) = hU + 1
	*(*int32)(unsafe.Add(a, uint32(mC+hU<<2))) = p
	*(*int32)(unsafe.Add(a, uint32(cy)+4)) = cy + 8
s:
	m.G0 = cy + 16
	goto Z
en:
	my = mx
	goto eo
ep:
	mA = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(cy)+12)) = mA
	tB = *(*int32)(unsafe.Add(a, uint32(mA+28)))
	tC = *(*int32)(unsafe.Add(a, uint32(tB+12)))
	be = tC
	goto eq
er:
	tE = *(*int32)(unsafe.Add(a, uint32(be+128)))
	hU = eW
	mC = tE
	goto eu
es:
	hS = eW << 1
	goto et
ei:
	mE = 0
	m.StepsLeft = b - 1
	Fn3982(m, 16778779, mE)
	a = m.M
	b = m.StepsLeft
	tI = m.G1
	if tI == 1 {
		goto el
	}
	goto ej
ek:
	base.Wasm_trap_unreachable()
	for {
	}
cX:
	mF = hQ
	goto cY
cZ:
	tS = base.B2i32(uint32(ae) <= uint32(ag))
	if uint32(ae) <= uint32(ag) {
		e4 = ae
		e5 = eX
		e6 = af
		h7 = tS
		cz = bM
		e7 = dz
		e8 = bc
		e9 = dA
		fa = bd
		goto U
	}
	if uint32(af) < uint32(Z) {
		goto ev
	}
	mG = Z
ew:
	mH = ae
	hW = mG
	hX = af
	dB = 0
	jL = 0
	f7 = 1
ex:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dC = mH - 1
	tT = int32(*(*uint8)(unsafe.Add(a, uint32(dC))))
	o3 = int64(*(*int8)(unsafe.Add(a, uint32(tT)+uint32(_consts[1]))))
	if o3 < 0 {
		eZ = hW
		e0 = hX
		e1 = dB
		jM = jL
		jN = f7
		goto ab
	}
	mI = 1
	eY = hX - mI
	o4 = f7*o3 + jL
	mJ = hW - mI
	if mJ != 0 {
		goto ey
	}
	*(*int64)(unsafe.Add(a, uint32(bM+dB<<2))) = o4
	if uint32(eY) < uint32(Z) {
		goto ez
	}
	mK = Z
eA:
	eZ = mK
	e0 = eY
	e1 = dB + 2
	jM = 0
	jN = 1
ab:
	tU = base.B2i32(uint32(ag) < uint32(dC))
	if uint32(ag) < uint32(dC) {
		mH = dC
		hW = eZ
		hX = e0
		dB = e1
		jL = jM
		f7 = jN
		goto ex
	}
	e4 = dC
	e5 = eZ
	e6 = e0
	h7 = tU
	cz = bM
	e7 = dz
	e8 = bc
	e9 = dA
	fa = e1
	goto U
ev:
	mG = af
	goto ew
ey:
	eZ = mJ
	e0 = eY
	e1 = dB
	jM = o4
	jN = f7 * base.I64_extend_i32_s(ds)
	goto ab
ez:
	mK = eY
	goto eA
c1:
	mL = 0
	tW = m.G1
	if tW == 2 {
		goto eB
	}
	h4 = e2
	mN = mL
eC:
	t3 = m.G1
	if t3 == 2 {
		goto eD
	}
	mO = mL
eE:
	ua = m.G1
	if ua == 0 {
		goto eF
	}
	h5 = h4
	h6 = mN
eG:
	ud = m.G1
	mP = 0
	if base.B2i32(ud == mP)|base.B2i32(mO == mP) != 0 {
		goto eH
	}
eI:
	uf = m.G1
	if uf == 0 {
		goto eJ
	}
eK:
	up = m.G1
	if up == 1 {
		an = ae
		ao = hY
		ap = af
		aq = hZ
		ar = h0
		as = ag
		at = h1
		au = l
		av = h2
		aw = h3
		ax = bz
		ay = e2
		az = Z
		aA = bA
		aB = bB
		aC = bC
		aD = bD
		aE = bE
		aF = bF
		aG = bG
		aH = bH
		aI = bI
		aJ = 3
		goto d
	}
	goto c2
eB:
	tX = m.G2
	tY = m.G2
	tZ = *(*int32)(unsafe.Add(a, uint32(tY)))
	*(*int32)(unsafe.Add(a, uint32(tX))) = tZ - 8
	t0 = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(t0)))
	t1 = *(*int32)(unsafe.Add(a, uint32(mM)))
	t2 = *(*int32)(unsafe.Add(a, uint32(mM)+4))
	h4 = t1
	mN = t2
	goto eC
eL:
	ug = m.G2
	uh = *(*int32)(unsafe.Add(a, uint32(ug)))
	*(*int32)(unsafe.Add(a, uint32(uh))) = 0
	ui = m.G2
	uj = m.G2
	uk = *(*int32)(unsafe.Add(a, uint32(uj)))
	*(*int32)(unsafe.Add(a, uint32(ui))) = uk + 4
	ul = m.G2
	mQ = *(*int32)(unsafe.Add(a, uint32(ul)))
	*(*int32)(unsafe.Add(a, uint32(mQ))) = h5
	*(*int32)(unsafe.Add(a, uint32(mQ)+4)) = h6
	um = m.G2
	un = m.G2
	uo = *(*int32)(unsafe.Add(a, uint32(un)))
	*(*int32)(unsafe.Add(a, uint32(um))) = uo + 8
	goto eK
eD:
	t4 = m.G2
	t5 = m.G2
	t6 = *(*int32)(unsafe.Add(a, uint32(t5)))
	*(*int32)(unsafe.Add(a, uint32(t4))) = t6 - 4
	t7 = m.G2
	t8 = *(*int32)(unsafe.Add(a, uint32(t7)))
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)))
	mO = t9
	goto eE
eF:
	ub = m.G0
	e3 = ub - 16
	m.G0 = e3
	*(*int32)(unsafe.Add(a, uint32(e3))) = h4
	*(*int32)(unsafe.Add(a, uint32(e3)+4)) = 4
	uc = *(*int32)(unsafe.Add(a, _consts[55]))
	h5 = uc
	h6 = e3
	goto eG
eH:
	m.StepsLeft = b - 1
	Fn3962(m, h5, 16957968, h6)
	a = m.M
	b = m.StepsLeft
	ue = m.G1
	if ue == 1 {
		goto eL
	}
	goto eI
eJ:
	base.Wasm_trap_unreachable()
	for {
	}
c3:
	base.Wasm_trap_unreachable()
	for {
	}
c4:
	fb = ag
	goto c5
c6:
	if fb != 0 {
		mR = 2
		h8 = l << (uint(mR) % 32)
		mS = cz + h8
		mT = h8
		mU = mR
		mV = 0
		bf = h8
		goto c7
	}
	js = e4
	fF = e5
	fG = e6
	cN = cz
	fH = cz
	jt = fb
	fI = e7
	fJ = e8
	fK = e9
	fL = bz
	fM = fa
	fN = Z
	fO = bA
	fP = bB
	fQ = bC
	fR = bD
	fS = bE
	fT = bF
	fU = bG
	fV = bH
	fW = bI
	goto V
c9:
	iv = 0
	nb = l
	nc = iv
	n = s << 1
	S = h9
	nd = bf
	ah = s << 3
	ne = iv
	ai = V + 12
	aj = U + s<<2
	ak = V + 16
	aT = iv - s
	goto da
dc:
	fc = nf
	goto dd
de:
	if fc != 0 {
		iR = iw
		nJ = fc
		iS = ix
		iT = iy
		goto dj
	}
	ng = *(*int32)(unsafe.Add(a, uint32(V)))
	if ng&16384 == 0 {
		goto eM
	}
	nh = int32(uint32(ng)>>15) & 511
	ni = ai
eN:
	H = P + S
	fd = ni
	dE = nh
	dF = P + aj
	goto df
eM:
	uw = *(*int32)(unsafe.Add(a, uint32(V+12)))
	ux = *(*int32)(unsafe.Add(a, uint32(ak)))
	nh = uw
	ni = ux
	goto eN
dg:
	nj = 0
	uz = m.G1
	if uz == 2 {
		goto eO
	}
	cD = H
	cE = n
	bN = fd
	aV = dE
	cF = dF
	bg = s
eP:
	uK = m.G1
	if uK == 2 {
		goto eQ
	}
	fe = nj
eR:
	uR = m.G1
	if uR != 0 {
		goto eS
	}
	nk = base.B2i32(uint32(bg) < uint32(aV))
eT:
	uS = m.G1
	if uS == 0 {
		goto eU
	}
eV:
	uT = m.G1
	nl = 0
	if base.B2i32(uT == nl)|base.B2i32(fe == nl) != 0 {
		goto eW
	}
eX:
	uV = m.G1
	if uV == 0 {
		goto h
	}
eY:
	uW = m.G1
	if base.B2i32(uW == 0)&base.B2i32(69 < uint32(bg)) != 0 {
		goto ac
	}
	uX = m.G1
	if base.B2i32(uX == 0)|base.B2i32(fe == 1) != 0 {
		goto eZ
	}
e0:
	uZ = m.G1
	if uZ == 0 {
		goto h
	}
ac:
	u0 = m.G1
	if base.B2i32(u0 == 0)|base.B2i32(fe == 2) != 0 {
		goto e1
	}
h:
	vb = m.G1
	if vb == 1 {
		an = r
		ao = P
		ap = n
		aq = S
		ar = U
		as = aU
		at = V
		au = l
		av = s
		aw = H
		ax = fd
		ay = ah
		az = cB
		aA = dE
		aB = cA
		aC = dF
		aD = ai
		aE = aj
		aF = ak
		aG = dD
		aH = bf
		aI = aT
		aJ = 4
		goto d
	}
	goto dh
eO:
	uA = m.G2
	uB = m.G2
	uC = *(*int32)(unsafe.Add(a, uint32(uB)))
	*(*int32)(unsafe.Add(a, uint32(uA))) = uC - 24
	uD = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(uD)))
	uE = *(*int32)(unsafe.Add(a, uint32(cC)))
	uF = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	uG = *(*int32)(unsafe.Add(a, uint32(cC)+8))
	uH = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	uI = *(*int32)(unsafe.Add(a, uint32(cC)+16))
	uJ = *(*int32)(unsafe.Add(a, uint32(cC)+20))
	cD = uE
	cE = uF
	bN = uG
	aV = uH
	cF = uI
	bg = uJ
	goto eP
t:
	u2 = m.G2
	u3 = *(*int32)(unsafe.Add(a, uint32(u2)))
	*(*int32)(unsafe.Add(a, uint32(u3))) = iz
	u4 = m.G2
	u5 = m.G2
	u6 = *(*int32)(unsafe.Add(a, uint32(u5)))
	*(*int32)(unsafe.Add(a, uint32(u4))) = u6 + 4
	u7 = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(u7)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cD
	*(*int32)(unsafe.Add(a, uint32(cG)+4)) = cE
	*(*int32)(unsafe.Add(a, uint32(cG)+8)) = bN
	*(*int32)(unsafe.Add(a, uint32(cG)+12)) = aV
	*(*int32)(unsafe.Add(a, uint32(cG)+16)) = cF
	*(*int32)(unsafe.Add(a, uint32(cG)+20)) = bg
	u8 = m.G2
	u9 = m.G2
	va = *(*int32)(unsafe.Add(a, uint32(u9)))
	*(*int32)(unsafe.Add(a, uint32(u8))) = va + 24
	goto h
eQ:
	uL = m.G2
	uM = m.G2
	uN = *(*int32)(unsafe.Add(a, uint32(uM)))
	*(*int32)(unsafe.Add(a, uint32(uL))) = uN - 4
	uO = m.G2
	uP = *(*int32)(unsafe.Add(a, uint32(uO)))
	uQ = *(*int32)(unsafe.Add(a, uint32(uP)))
	fe = uQ
	goto eR
eS:
	nk = nj
	goto eT
eU:
	if nk != 0 {
		goto eY
	}
	if 69 < uint32(aV) {
		goto ac
	}
	if bN != cF {
		goto e2
	}
	if aV == bg {
		m.StepsLeft = b - 1
		Fn3222(m, cD, cE, bN, aV)
		a = m.M
		b = m.StepsLeft
		goto h
	}
e2:
	goto eV
eW:
	m.StepsLeft = b - 1
	Fn3312(m, cD, cE, bN, aV, cF, bg)
	a = m.M
	b = m.StepsLeft
	uU = m.G1
	if uU == 1 {
		iz = 0
		goto t
	}
	goto eX
eZ:
	m.StepsLeft = b - 1
	Fn3312(m, cD, cE, cF, bg, bN, aV)
	a = m.M
	b = m.StepsLeft
	nm = 1
	uY = m.G1
	if uY == nm {
		iz = nm
		goto t
	}
	goto e0
e1:
	nn = 0
	m.StepsLeft = b - 1
	Fn3223(m, cD, cE, bN, aV, cF, bg, nn, nn)
	a = m.M
	b = m.StepsLeft
	u1 = m.G1
	if u1 == 1 {
		iz = 2
		goto t
	}
	goto h
di:
	no = P + U
	iA = 0
	if uint32(n) <= uint32(s) {
		goto e3
	}
	al = n
	iB = no
	aW = s
	bO = H
e4:
	jO = base.I64_extend_i32_u(iA)
	if aW == 0 {
		f8 = jO
		goto ad
	}
	if aW != 1 {
		goto e5
	}
	nq = iA
	o9 = jO
e6:
	iF = nq << 2
	yG = int64(*(*uint32)(unsafe.Add(a, uint32(iF+bO))))
	yH = int64(*(*uint32)(unsafe.Add(a, uint32(iB+iF))))
	pa = yG + (o9 + yH)
	*(*uint32)(unsafe.Add(a, uint32(H+iF))) = uint32(pa)
	f8 = int64(uint64(pa) >> 32)
ad:
	if uint32(aW) < uint32(al) {
		goto e7
	}
	dG = aW
	jQ = f8
e8:
	if uint32(dG) < uint32(n) {
		goto e9
	}
	pe = jQ
fa:
	fl = base.B2i32(pe != 0)
u:
	nI = fl
fb:
	bi = H
	fA = nI
	bj = dE
	bk = dF
	bl = dD
	goto q
e3:
	al = s
	iB = H
	aW = n
	bO = no
	goto e4
e5:
	ff = iB
	fg = H
	fh = bO
	np = iA
	o5 = jO
fc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yC = int64(*(*uint32)(unsafe.Add(a, uint32(fh))))
	yD = int64(*(*uint32)(unsafe.Add(a, uint32(ff))))
	o6 = yC + (o5 + yD)
	*(*uint32)(unsafe.Add(a, uint32(fg))) = uint32(o6)
	iC = 4
	yE = int64(*(*uint32)(unsafe.Add(a, uint32(fh+iC))))
	yF = int64(*(*uint32)(unsafe.Add(a, uint32(ff+iC))))
	o7 = 32
	o8 = yE + (yF + int64(uint64(o6)>>(uint(o7)%64)))
	*(*uint32)(unsafe.Add(a, uint32(fg+iC))) = uint32(o8)
	jP = int64(uint64(o8) >> (uint(o7) % 64))
	iD = 8
	iE = np + 2
	if aW&-2 != iE {
		ff = ff + iD
		fg = fg + iD
		fh = fh + iD
		np = iE
		o5 = jP
		goto fc
	}
	if aW&1 == 0 {
		f8 = jP
		goto ad
	}
	nq = iE
	o9 = jP
	goto e6
v:
	iJ = 0
	if base.B2i32(H == bO)&base.B2i32(n == al) != 0 {
		fl = iJ
		goto u
	}
	if uint32(aX) < uint32(al) {
		goto fd
	}
	fk = aX
fe:
	if uint32(n) <= uint32(fk) {
		fl = iJ
		goto u
	}
	nG = (n - fk) << 2
	if nG == 0 {
		fl = iJ
		goto u
	}
	nH = 0
	base.MemoryFill(m, H+fk<<2, nH, nG)
	nI = nH
	goto fb
e7:
	nr = aW << 2
	iG = bO + nr
	iH = H + nr
	iI = aW
	pb = f8
ff:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if pb == 0 {
		aX = iI
		goto v
	}
	yI = int64(*(*uint32)(unsafe.Add(a, uint32(iG))))
	pc = yI + 1
	*(*uint32)(unsafe.Add(a, uint32(iH))) = uint32(pc)
	ns = 4
	pd = int64(uint64(pc) >> 32)
	nt = iI + 1
	if al != nt {
		iG = iG + ns
		iH = iH + ns
		iI = nt
		pb = pd
		goto ff
	}
	dG = al
	jQ = pd
	goto e8
e9:
	if jQ == 0 {
		aX = dG
		goto v
	}
	nu = 1
	*(*int32)(unsafe.Add(a, uint32(H+dG<<2))) = nu
	nv = dG + nu
	if nv != n {
		aX = nv
		goto v
	}
	pe = 0
	goto fa
fd:
	iK = (al - aX) & 3
	if iK != 0 {
		goto fg
	}
	iN = aX
fh:
	if uint32(aX-al) <= 4294967292 {
		goto fi
	}
fj:
	fk = al
	goto fe
fg:
	nw = aX << 2
	nx = iK
	iL = bO + nw
	iM = H + nw
fk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vd = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = vd
	ny = 4
	nz = nx - 1
	if nz != 0 {
		nx = nz
		iL = iL + ny
		iM = iM + ny
		goto fk
	}
	iN = iK + aX
	goto fh
fi:
	nA = iN << 2
	iO = H
	nB = al - iN
	iP = bO
fl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fi = iO + nA
	fj = nA + iP
	ve = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = ve
	iQ = 4
	vf = *(*int32)(unsafe.Add(a, uint32(fj+iQ)))
	*(*int32)(unsafe.Add(a, uint32(fi+iQ))) = vf
	nC = 8
	vg = *(*int32)(unsafe.Add(a, uint32(fj+nC)))
	*(*int32)(unsafe.Add(a, uint32(fi+nC))) = vg
	nD = 12
	vh = *(*int32)(unsafe.Add(a, uint32(fj+nD)))
	*(*int32)(unsafe.Add(a, uint32(fi+nD))) = vh
	nE = 16
	nF = nB - iQ
	if nF != 0 {
		iO = iO + nE
		nB = nF
		iP = iP + nE
		goto fl
	}
	goto fj
dk:
	fm = nJ
	goto dl
dm:
	if fm != 0 {
		fw = iR
		jc = fm
		fx = iS
		fy = iT
		fz = dD
		goto dr
	}
	nK = *(*int32)(unsafe.Add(a, uint32(V)))
	if nK&16384 == 0 {
		goto fm
	}
	nL = int32(uint32(nK)>>15) & 511
	nM = ai
fn:
	I = P + S
	fn = nM
	dH = nL
	dI = P + aj
	dJ = r + aT
	goto dn
fm:
	vk = *(*int32)(unsafe.Add(a, uint32(V+12)))
	vl = *(*int32)(unsafe.Add(a, uint32(ak)))
	nL = vk
	nM = vl
	goto fn
do:
	nN = 0
	vn = m.G1
	if vn == 2 {
		goto fo
	}
	cI = I
	cJ = r
	bP = fn
	aY = dH
	cK = dI
	bh = dJ
fp:
	vy = m.G1
	if vy == 2 {
		goto fq
	}
	fo = nN
fr:
	vF = m.G1
	if vF != 0 {
		goto fs
	}
	nO = base.B2i32(uint32(bh) < uint32(aY))
ft:
	vG = m.G1
	if vG == 0 {
		goto fu
	}
fv:
	vH = m.G1
	nP = 0
	if base.B2i32(vH == nP)|base.B2i32(fo == nP) != 0 {
		goto fw
	}
fx:
	vJ = m.G1
	if vJ == 0 {
		goto i
	}
fy:
	vK = m.G1
	if base.B2i32(vK == 0)&base.B2i32(69 < uint32(bh)) != 0 {
		goto ae
	}
	vL = m.G1
	if base.B2i32(vL == 0)|base.B2i32(fo == 1) != 0 {
		goto fz
	}
fA:
	vN = m.G1
	if vN == 0 {
		goto i
	}
ae:
	vO = m.G1
	if base.B2i32(vO == 0)|base.B2i32(fo == 2) != 0 {
		goto fB
	}
i:
	vZ = m.G1
	if vZ == 1 {
		an = r
		ao = P
		ap = n
		aq = S
		ar = U
		as = aU
		at = V
		au = l
		av = s
		aw = I
		ax = fn
		ay = ah
		az = cB
		aA = dH
		aB = cA
		aC = dI
		aD = ai
		aE = aj
		aF = ak
		aG = dJ
		aH = bf
		aI = aT
		aJ = 5
		goto d
	}
	goto dp
fo:
	vo = m.G2
	vp = m.G2
	vq = *(*int32)(unsafe.Add(a, uint32(vp)))
	*(*int32)(unsafe.Add(a, uint32(vo))) = vq - 24
	vr = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(vr)))
	vs = *(*int32)(unsafe.Add(a, uint32(cH)))
	vt = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	vu = *(*int32)(unsafe.Add(a, uint32(cH)+8))
	vv = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	vw = *(*int32)(unsafe.Add(a, uint32(cH)+16))
	vx = *(*int32)(unsafe.Add(a, uint32(cH)+20))
	cI = vs
	cJ = vt
	bP = vu
	aY = vv
	cK = vw
	bh = vx
	goto fp
w:
	vQ = m.G2
	vR = *(*int32)(unsafe.Add(a, uint32(vQ)))
	*(*int32)(unsafe.Add(a, uint32(vR))) = iU
	vS = m.G2
	vT = m.G2
	vU = *(*int32)(unsafe.Add(a, uint32(vT)))
	*(*int32)(unsafe.Add(a, uint32(vS))) = vU + 4
	vV = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(vV)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cI
	*(*int32)(unsafe.Add(a, uint32(cL)+4)) = cJ
	*(*int32)(unsafe.Add(a, uint32(cL)+8)) = bP
	*(*int32)(unsafe.Add(a, uint32(cL)+12)) = aY
	*(*int32)(unsafe.Add(a, uint32(cL)+16)) = cK
	*(*int32)(unsafe.Add(a, uint32(cL)+20)) = bh
	vW = m.G2
	vX = m.G2
	vY = *(*int32)(unsafe.Add(a, uint32(vX)))
	*(*int32)(unsafe.Add(a, uint32(vW))) = vY + 24
	goto i
fq:
	vz = m.G2
	vA = m.G2
	vB = *(*int32)(unsafe.Add(a, uint32(vA)))
	*(*int32)(unsafe.Add(a, uint32(vz))) = vB - 4
	vC = m.G2
	vD = *(*int32)(unsafe.Add(a, uint32(vC)))
	vE = *(*int32)(unsafe.Add(a, uint32(vD)))
	fo = vE
	goto fr
fs:
	nO = nN
	goto ft
fu:
	if nO != 0 {
		goto fy
	}
	if 69 < uint32(aY) {
		goto ae
	}
	if bP != cK {
		goto fC
	}
	if aY == bh {
		m.StepsLeft = b - 1
		Fn3222(m, cI, cJ, bP, aY)
		a = m.M
		b = m.StepsLeft
		goto i
	}
fC:
	goto fv
fw:
	m.StepsLeft = b - 1
	Fn3312(m, cI, cJ, bP, aY, cK, bh)
	a = m.M
	b = m.StepsLeft
	vI = m.G1
	if vI == 1 {
		iU = 0
		goto w
	}
	goto fx
fz:
	m.StepsLeft = b - 1
	Fn3312(m, cI, cJ, cK, bh, bP, aY)
	a = m.M
	b = m.StepsLeft
	nQ = 1
	vM = m.G1
	if vM == nQ {
		iU = nQ
		goto w
	}
	goto fA
fB:
	nR = 0
	m.StepsLeft = b - 1
	Fn3223(m, cI, cJ, bP, aY, cK, bh, nR, nR)
	a = m.M
	b = m.StepsLeft
	vP = m.G1
	if vP == 1 {
		iU = 2
		goto w
	}
	goto i
dq:
	nS = P + U
	iV = 0
	if uint32(r) <= uint32(s) {
		goto fD
	}
	am = r
	iW = nS
	aZ = s
	bQ = I
fE:
	jR = base.I64_extend_i32_u(iV)
	if aZ == 0 {
		f9 = jR
		goto af
	}
	if aZ != 1 {
		goto fF
	}
	nU = iV
	pj = jR
fG:
	i0 = nU << 2
	yN = int64(*(*uint32)(unsafe.Add(a, uint32(i0+bQ))))
	yO = int64(*(*uint32)(unsafe.Add(a, uint32(iW+i0))))
	pk = yN + (pj + yO)
	*(*uint32)(unsafe.Add(a, uint32(I+i0))) = uint32(pk)
	f9 = int64(uint64(pk) >> 32)
af:
	if uint32(aZ) < uint32(am) {
		goto fH
	}
	dK = aZ
	jT = f9
fI:
	if uint32(dK) < uint32(r) {
		goto fJ
	}
	po = jT
fK:
	fv = base.B2i32(po != 0)
x:
	oc = fv
fL:
	bi = I
	fA = oc
	bj = dH
	bk = dI
	bl = dJ
	goto q
fD:
	am = s
	iW = I
	aZ = r
	bQ = nS
	goto fE
fF:
	fp = iW
	fq = I
	fr = bQ
	nT = iV
	pf = jR
fM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yJ = int64(*(*uint32)(unsafe.Add(a, uint32(fr))))
	yK = int64(*(*uint32)(unsafe.Add(a, uint32(fp))))
	pg = yJ + (pf + yK)
	*(*uint32)(unsafe.Add(a, uint32(fq))) = uint32(pg)
	iX = 4
	yL = int64(*(*uint32)(unsafe.Add(a, uint32(fr+iX))))
	yM = int64(*(*uint32)(unsafe.Add(a, uint32(fp+iX))))
	ph = 32
	pi = yL + (yM + int64(uint64(pg)>>(uint(ph)%64)))
	*(*uint32)(unsafe.Add(a, uint32(fq+iX))) = uint32(pi)
	jS = int64(uint64(pi) >> (uint(ph) % 64))
	iY = 8
	iZ = nT + 2
	if aZ&-2 != iZ {
		fp = fp + iY
		fq = fq + iY
		fr = fr + iY
		nT = iZ
		pf = jS
		goto fM
	}
	if aZ&1 == 0 {
		f9 = jS
		goto af
	}
	nU = iZ
	pj = jS
	goto fG
y:
	i4 = 0
	if base.B2i32(I == bQ)&base.B2i32(r == am) != 0 {
		fv = i4
		goto x
	}
	if uint32(a0) < uint32(am) {
		goto fN
	}
	fu = a0
fO:
	if uint32(r) <= uint32(fu) {
		fv = i4
		goto x
	}
	oa = (r - fu) << 2
	if oa == 0 {
		fv = i4
		goto x
	}
	ob = 0
	base.MemoryFill(m, I+fu<<2, ob, oa)
	oc = ob
	goto fL
fH:
	nV = aZ << 2
	i1 = bQ + nV
	i2 = I + nV
	i3 = aZ
	pl = f9
fP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if pl == 0 {
		a0 = i3
		goto y
	}
	yP = int64(*(*uint32)(unsafe.Add(a, uint32(i1))))
	pm = yP + 1
	*(*uint32)(unsafe.Add(a, uint32(i2))) = uint32(pm)
	nW = 4
	pn = int64(uint64(pm) >> 32)
	nX = i3 + 1
	if am != nX {
		i1 = i1 + nW
		i2 = i2 + nW
		i3 = nX
		pl = pn
		goto fP
	}
	dK = am
	jT = pn
	goto fI
fJ:
	if jT == 0 {
		a0 = dK
		goto y
	}
	nY = 1
	*(*int32)(unsafe.Add(a, uint32(I+dK<<2))) = nY
	nZ = dK + nY
	if nZ != r {
		a0 = nZ
		goto y
	}
	po = 0
	goto fK
fN:
	i5 = (am - a0) & 3
	if i5 != 0 {
		goto fQ
	}
	i8 = a0
fR:
	if uint32(a0-am) <= 4294967292 {
		goto fS
	}
fT:
	fu = am
	goto fO
fQ:
	n0 = a0 << 2
	n1 = i5
	i6 = bQ + n0
	i7 = I + n0
fU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v1 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = v1
	n2 = 4
	n3 = n1 - 1
	if n3 != 0 {
		n1 = n3
		i6 = i6 + n2
		i7 = i7 + n2
		goto fU
	}
	i8 = i5 + a0
	goto fR
fS:
	n4 = i8 << 2
	i9 = I
	n5 = am - i8
	ja = bQ
fV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fs = i9 + n4
	ft = n4 + ja
	v2 = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = v2
	jb = 4
	v3 = *(*int32)(unsafe.Add(a, uint32(ft+jb)))
	*(*int32)(unsafe.Add(a, uint32(fs+jb))) = v3
	n6 = 8
	v4 = *(*int32)(unsafe.Add(a, uint32(ft+n6)))
	*(*int32)(unsafe.Add(a, uint32(fs+n6))) = v4
	n7 = 12
	v5 = *(*int32)(unsafe.Add(a, uint32(ft+n7)))
	*(*int32)(unsafe.Add(a, uint32(fs+n7))) = v5
	n8 = 16
	n9 = n5 - jb
	if n9 != 0 {
		i9 = i9 + n8
		n5 = n9
		ja = ja + n8
		goto fV
	}
	goto fT
ds:
	if 1073741824 <= uint32(r) {
		fD = r
		jf = P
		jg = aU
		jh = V
		ji = fw
		jj = jc
		jk = cB
		jl = fx
		jm = cA
		jn = fy
		jo = fz
		goto dB
	}
	v7 = base.B2i32(aU == 0)
	if aU == 0 {
		bi = fw
		fA = v7
		bj = fx
		bk = fy
		bl = fz
		goto q
	}
	od = P + S
	oe = P + U
	base.MemoryCopy(m, od, oe, aU)
	of = oe
	og = od
	goto dt
du:
	oh = aU - ah
	oi = P + ah
	oj = r - n
	fB = n + cB
	ok = base.B2i32(uint32(fB) < uint32(l))
	if uint32(fB) < uint32(l) {
		r = oj
		P = oi
		aU = oh
		iw = bi
		nf = ok
		cB = fB
		ix = bj
		iy = bk
		dD = bl
		goto db
	}
	jd = oj
	dL = oi
	je = oh
	dM = ok
	dN = fB
	goto dv
dw:
	cM = cA
	goto dx
dy:
	m.StepsLeft = b - 1
	wb = Fn3253(m, ds, cM, 0)
	a = m.M
	b = m.StepsLeft
	wc = m.G1
	if wc == 1 {
		an = jd
		ao = dL
		ap = n
		aq = S
		ar = U
		as = je
		at = V
		au = l
		av = s
		aw = bi
		ax = dM
		ay = ah
		az = dN
		aA = bj
		aB = cM
		aC = bk
		aD = ai
		aE = aj
		aF = ak
		aG = bl
		aH = bf
		aI = aT
		aJ = 6
		goto d
	}
	fC = wb
	goto dz
dA:
	ol = base.B2i32(uint32(l) <= uint32(n))
	if uint32(l) <= uint32(n) {
		js = U
		fF = dL
		fG = n
		cN = S
		fH = S
		jt = ol
		fI = fC
		fJ = n
		fK = bi
		fL = dM
		fM = ah
		fN = dN
		fO = bj
		fP = cM
		fQ = bk
		fR = ai
		fS = aj
		fT = ak
		fU = bl
		fV = bf
		fW = aT
		goto V
	}
	ia = U
	ib = dL
	ic = n
	id = S
	ie = S
	ig = ol
	ih = fC
	ii = n
	ij = bi
	ik = dM
	il = ah
	im = dN
	in = bj
	io = cM
	ip = bk
	iq = ai
	ir = aj
	is = ak
	it = bl
	iu = aT
	h9 = ia
	mW = ib
	mX = ic
	mY = id
	U = ie
	mZ = ig
	V = ih
	s = ii
	m0 = ij
	m1 = ik
	m2 = il
	m3 = im
	m4 = in
	cA = io
	m5 = ip
	m6 = iq
	m7 = ir
	m8 = is
	m9 = it
	na = iu
	goto c8
dC:
	om = 0
	wf = m.G1
	if wf == 2 {
		goto fW
	}
	jp = 4
	oo = om
fX:
	wm = m.G1
	if wm == 2 {
		goto fY
	}
	op = om
fZ:
	wt = m.G1
	if wt == 0 {
		goto f0
	}
	jq = jp
	jr = oo
f1:
	ww = m.G1
	oq = 0
	if base.B2i32(ww == oq)|base.B2i32(op == oq) != 0 {
		goto f2
	}
f3:
	wy = m.G1
	if wy == 0 {
		goto f4
	}
f5:
	wI = m.G1
	if wI == 1 {
		an = fD
		ao = jf
		ap = n
		aq = S
		ar = U
		as = jg
		at = jh
		au = l
		av = s
		aw = ji
		ax = jj
		ay = ah
		az = jk
		aA = jl
		aB = jm
		aC = jn
		aD = ai
		aE = aj
		aF = ak
		aG = jo
		aH = bf
		aI = aT
		aJ = 7
		goto d
	}
	goto dD
fW:
	wg = m.G2
	wh = m.G2
	wi = *(*int32)(unsafe.Add(a, uint32(wh)))
	*(*int32)(unsafe.Add(a, uint32(wg))) = wi - 8
	wj = m.G2
	on = *(*int32)(unsafe.Add(a, uint32(wj)))
	wk = *(*int32)(unsafe.Add(a, uint32(on)))
	wl = *(*int32)(unsafe.Add(a, uint32(on)+4))
	jp = wk
	oo = wl
	goto fX
f6:
	wz = m.G2
	wA = *(*int32)(unsafe.Add(a, uint32(wz)))
	*(*int32)(unsafe.Add(a, uint32(wA))) = 0
	wB = m.G2
	wC = m.G2
	wD = *(*int32)(unsafe.Add(a, uint32(wC)))
	*(*int32)(unsafe.Add(a, uint32(wB))) = wD + 4
	wE = m.G2
	or = *(*int32)(unsafe.Add(a, uint32(wE)))
	*(*int32)(unsafe.Add(a, uint32(or))) = jq
	*(*int32)(unsafe.Add(a, uint32(or)+4)) = jr
	wF = m.G2
	wG = m.G2
	wH = *(*int32)(unsafe.Add(a, uint32(wG)))
	*(*int32)(unsafe.Add(a, uint32(wF))) = wH + 8
	goto f5
fY:
	wn = m.G2
	wo = m.G2
	wp = *(*int32)(unsafe.Add(a, uint32(wo)))
	*(*int32)(unsafe.Add(a, uint32(wn))) = wp - 4
	wq = m.G2
	wr = *(*int32)(unsafe.Add(a, uint32(wq)))
	ws = *(*int32)(unsafe.Add(a, uint32(wr)))
	op = ws
	goto fZ
f0:
	wu = m.G0
	fE = wu - 16
	m.G0 = fE
	*(*int32)(unsafe.Add(a, uint32(fE))) = jp
	*(*int32)(unsafe.Add(a, uint32(fE)+4)) = fD
	wv = *(*int32)(unsafe.Add(a, _consts[55]))
	jq = wv
	jr = fE
	goto f1
f2:
	m.StepsLeft = b - 1
	Fn3962(m, jq, 16957968, jr)
	a = m.M
	b = m.StepsLeft
	wx = m.G1
	if wx == 1 {
		goto f6
	}
	goto f3
f4:
	base.Wasm_trap_unreachable()
	for {
	}
dE:
	base.Wasm_trap_unreachable()
	for {
	}
dF:
	wL = *(*int32)(unsafe.Add(a, _consts[56]))
	os = 0
	if l == os {
		jw = l
		jx = os
		goto ag
	}
	ju = cN + l<<2 - 4
	fX = l
f7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wM = *(*int32)(unsafe.Add(a, uint32(ju)))
	if wM != 0 {
		jw = fX
		jx = fX
		goto ag
	}
	jv = fX - 1
	if jv != 0 {
		ju = ju - 4
		fX = jv
		goto f7
	}
	jw = jv
	jx = 0
ag:
	bm = jx
	fY = wL
	jy = jw
	goto dG
dH:
	m.StepsLeft = b - 1
	wO = Fn3221(m, fY, bm, hz)
	a = m.M
	b = m.StepsLeft
	wP = m.G1
	if wP == 1 {
		an = bm
		ao = fF
		ap = fG
		aq = cN
		ar = fH
		as = fY
		at = fI
		au = jy
		av = fJ
		aw = fK
		ax = fL
		ay = fM
		az = fN
		aA = fO
		aB = fP
		aC = fQ
		aD = fR
		aE = fS
		aF = fT
		aG = fU
		aH = fV
		aI = fW
		aJ = 8
		goto d
	}
	cO = wO
	goto dI
dJ:
	wR = int32(*(*uint8)(unsafe.Add(a, uint32(cO)+1)))
	if wR&64 != 0 {
		goto f8
	}
	wS = *(*int32)(unsafe.Add(a, uint32(cO+16)))
	jz = wS
f9:
	if uint32(bm) < 1073741824 {
		goto ga
	}
	ox = jz
	goto dK
f8:
	jz = cO + 12
	goto f9
ga:
	if bm == 0 {
		goto ah
	}
	ot = bm << 2
	if ot == 0 {
		goto ah
	}
	base.MemoryCopy(m, jz, cN, ot)
ah:
	wT = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	if wT != 0 {
		goto gb
	}
gc:
	m.G0 = cw + 16
	oE = cO
	goto W
gb:
	jA = cw + 12
	wU = *(*int32)(unsafe.Add(a, uint32(jA)))
	if wU == 0 {
		goto ai
	}
	ou = *(*int32)(unsafe.Add(a, uint32(jA)))
	ov = 0
	*(*int32)(unsafe.Add(a, uint32(jA))) = ov
	if ou == ov {
		goto ai
	}
	ow = ou + 4
	wV = *(*int32)(unsafe.Add(a, uint32(ow)))
	*(*int64)(unsafe.Add(a, uint32(ow))) = 0
	m.StepsLeft = b - 1
	Fn4584(m, wV)
	a = m.M
	b = m.StepsLeft
ai:
	goto gc
dL:
	oy = 0
	wX = m.G1
	if wX == 2 {
		goto gd
	}
	jB = 4
	oA = oy
ge:
	w4 = m.G1
	if w4 == 2 {
		goto gf
	}
	oB = oy
gg:
	xb = m.G1
	if xb == 0 {
		goto gh
	}
	jC = jB
	jD = oA
gi:
	xe = m.G1
	oC = 0
	if base.B2i32(xe == oC)|base.B2i32(oB == oC) != 0 {
		goto gj
	}
gk:
	xg = m.G1
	if xg == 0 {
		goto gl
	}
gm:
	xq = m.G1
	if xq == 1 {
		an = bm
		ao = ox
		ap = cO
		aq = cN
		ar = fH
		as = fY
		at = fI
		au = jy
		av = fJ
		aw = fK
		ax = fL
		ay = fM
		az = fN
		aA = fO
		aB = fP
		aC = fQ
		aD = fR
		aE = fS
		aF = fT
		aG = fU
		aH = fV
		aI = fW
		aJ = 9
		goto d
	}
	goto dM
gd:
	wY = m.G2
	wZ = m.G2
	w0 = *(*int32)(unsafe.Add(a, uint32(wZ)))
	*(*int32)(unsafe.Add(a, uint32(wY))) = w0 - 8
	w1 = m.G2
	oz = *(*int32)(unsafe.Add(a, uint32(w1)))
	w2 = *(*int32)(unsafe.Add(a, uint32(oz)))
	w3 = *(*int32)(unsafe.Add(a, uint32(oz)+4))
	jB = w2
	oA = w3
	goto ge
gn:
	xh = m.G2
	xi = *(*int32)(unsafe.Add(a, uint32(xh)))
	*(*int32)(unsafe.Add(a, uint32(xi))) = 0
	xj = m.G2
	xk = m.G2
	xl = *(*int32)(unsafe.Add(a, uint32(xk)))
	*(*int32)(unsafe.Add(a, uint32(xj))) = xl + 4
	xm = m.G2
	oD = *(*int32)(unsafe.Add(a, uint32(xm)))
	*(*int32)(unsafe.Add(a, uint32(oD))) = jC
	*(*int32)(unsafe.Add(a, uint32(oD)+4)) = jD
	xn = m.G2
	xo = m.G2
	xp = *(*int32)(unsafe.Add(a, uint32(xo)))
	*(*int32)(unsafe.Add(a, uint32(xn))) = xp + 8
	goto gm
gf:
	w5 = m.G2
	w6 = m.G2
	w7 = *(*int32)(unsafe.Add(a, uint32(w6)))
	*(*int32)(unsafe.Add(a, uint32(w5))) = w7 - 4
	w8 = m.G2
	w9 = *(*int32)(unsafe.Add(a, uint32(w8)))
	xa = *(*int32)(unsafe.Add(a, uint32(w9)))
	oB = xa
	goto gg
gh:
	xc = m.G0
	fZ = xc - 16
	m.G0 = fZ
	*(*int32)(unsafe.Add(a, uint32(fZ))) = jB
	*(*int32)(unsafe.Add(a, uint32(fZ)+4)) = bm
	xd = *(*int32)(unsafe.Add(a, _consts[55]))
	jC = xd
	jD = fZ
	goto gi
gj:
	m.StepsLeft = b - 1
	Fn3962(m, jC, 16957968, jD)
	a = m.M
	b = m.StepsLeft
	xf = m.G1
	if xf == 1 {
		goto gn
	}
	goto gk
gl:
	base.Wasm_trap_unreachable()
	for {
	}
dN:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	m.StepsLeft = b - 1
	xD = Fn3236(m, bR)
	a = m.M
	b = m.StepsLeft
	xE = m.G1
	if xE == 1 {
		bU = cP
		bV = cQ
		bW = cR
		bX = bR
		bY = cS
		bZ = cT
		b0 = cU
		b1 = cV
		b2 = cW
		b3 = cX
		b4 = bS
		b5 = cY
		b6 = c0
		b7 = c1
		b8 = c2
		b9 = 4
		goto f
	}
	jE = xD
	goto aV
aW:
	oG = base.B2i32(1073741823 < uint32(a1))
	if oG != 0 {
		jF = oG
		goto aX
	}
	if c7 != 0 {
		oI = 1
		bn = oI - a1<<(uint(oI)%32)
		bo = a2
		goto e
	}
	oH = 1
	bn = a1<<(uint(oH)%32) | oH
	bo = a2
	goto e
aY:
	oJ = 0
	xI = m.G1
	if xI == 2 {
		goto gp
	}
	f1 = a1
	oL = oJ
gq:
	xP = m.G1
	if xP == 2 {
		goto gr
	}
	oM = oJ
gs:
	xW = m.G1
	if xW == 0 {
		goto gt
	}
	f2 = oL
gu:
	xY = m.G1
	oN = 0
	if base.B2i32(xY == oN)|base.B2i32(oM == oN) != 0 {
		goto gv
	}
	c9 = f2
gw:
	x1 = m.G1
	if x1 == 0 {
		goto gx
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	yc = m.G1
	if yc == 1 {
		bU = a1
		bV = jF
		bW = c3
		bX = c4
		bY = dO
		bZ = dP
		b0 = dQ
		b1 = c5
		b2 = c6
		b3 = dR
		b4 = a2
		b5 = c7
		b6 = dT
		b7 = c8
		b8 = dU
		b9 = 5
		goto f
	}
	dV = oR
	goto aZ
gp:
	xJ = m.G2
	xK = m.G2
	xL = *(*int32)(unsafe.Add(a, uint32(xK)))
	*(*int32)(unsafe.Add(a, uint32(xJ))) = xL - 8
	xM = m.G2
	oK = *(*int32)(unsafe.Add(a, uint32(xM)))
	xN = *(*int32)(unsafe.Add(a, uint32(oK)))
	xO = *(*int32)(unsafe.Add(a, uint32(oK)+4))
	f1 = xN
	oL = xO
	goto gq
gy:
	x3 = m.G2
	x4 = *(*int32)(unsafe.Add(a, uint32(x3)))
	*(*int32)(unsafe.Add(a, uint32(x4))) = 0
	x5 = m.G2
	x6 = m.G2
	x7 = *(*int32)(unsafe.Add(a, uint32(x6)))
	*(*int32)(unsafe.Add(a, uint32(x5))) = x7 + 4
	x8 = m.G2
	oQ = *(*int32)(unsafe.Add(a, uint32(x8)))
	*(*int32)(unsafe.Add(a, uint32(oQ))) = f1
	*(*int32)(unsafe.Add(a, uint32(oQ)+4)) = f2
	x9 = m.G2
	ya = m.G2
	yb = *(*int32)(unsafe.Add(a, uint32(ya)))
	*(*int32)(unsafe.Add(a, uint32(x9))) = yb + 8
	oR = 0
	goto aj
gr:
	xQ = m.G2
	xR = m.G2
	xS = *(*int32)(unsafe.Add(a, uint32(xR)))
	*(*int32)(unsafe.Add(a, uint32(xQ))) = xS - 4
	xT = m.G2
	xU = *(*int32)(unsafe.Add(a, uint32(xT)))
	xV = *(*int32)(unsafe.Add(a, uint32(xU)))
	oM = xV
	goto gs
gt:
	xX = *(*int32)(unsafe.Add(a, _consts[56]))
	f2 = xX
	goto gu
gv:
	jG = 1
	m.StepsLeft = b - 1
	xZ = Fn3221(m, f2, jG, jG)
	a = m.M
	b = m.StepsLeft
	x0 = m.G1
	if x0 == jG {
		goto gy
	}
	c9 = xZ
	goto gw
gx:
	oO = *(*int32)(unsafe.Add(a, uint32(c9)))
	if oO&16384 != 0 {
		goto gz
	}
	x2 = *(*int32)(unsafe.Add(a, uint32(c9+16)))
	*(*int32)(unsafe.Add(a, uint32(x2))) = f1
	oP = 1
gA:
	*(*int32)(unsafe.Add(a, uint32(c9+12))) = oP
	oR = c9
	goto aj
gz:
	*(*int32)(unsafe.Add(a, uint32(c9))) = oO&-16744449 | 32768
	oP = f1
	goto gA
a0:
	ye = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = c8 | ye&-8193
	goto a1
a2:
	m.StepsLeft = b - 1
	yg = Fn3236(m, dV)
	a = m.M
	b = m.StepsLeft
	yh = m.G1
	if yh == 1 {
		bU = a1
		bV = dV
		bW = c3
		bX = c4
		bY = dO
		bZ = dP
		b0 = dQ
		b1 = c5
		b2 = c6
		b3 = dR
		b4 = a2
		b5 = c7
		b6 = dT
		b7 = c8
		b8 = dU
		b9 = 6
		goto f
	}
	jH = yg
	goto a3
a4:
	if u == 0 {
		da = v
		db = w
		bT = x
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D
	goto a5
a6:
	if da == 0 {
		bn = db
		bo = bT
		goto e
	}
	yl = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	*(*int32)(unsafe.Add(a, uint32(da))) = yl
	goto a7
a8:
	m.G0 = bo + 16
	m.StepsLeft = b
	return bn
}
func Fn3400(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, nO, nP, nQ, nR, nS, N, nT, nU, nV, nW, nX, nY, nZ, n0, n1 int32
	var n2, n3, n4, n5, n6, n7, n8, n9, oa, ob, oc, K, bT, az, bU, bV int32
	var fP, fQ, hO, bW, aJ, hP, bX, bY, bZ, b0, b1, b2, b3, b4, cQ, od int32
	var oe, of, og, oh, oi, oj, e, ok, ol, hQ, om, cR, F, on, fR, hR int32
	var fS, oo, hS, fT, op, oq, or, os, ot, hT, ou, ov, hU, hV, ow, ox int32
	var oy, oz, oA, oB, oC, hW, oD, oE, hX, oF, cS, cT, oG, oH, hY, cU int32
	var oI, hZ, oJ, oK, h0, fU, oL, oM, oN, oO, oP, oQ, oR, h1, oS, oT int32
	var oU, h2, oV, af, oW, oX, oY, oZ, h3, aK, cV, o0, cW, o1, o2, cX int32
	var b5, b6, o3, o4, h4, o5, cY, o6, h5, o7, h6, h7, aL, cZ, c0, c1 int32
	var o8, h8, h9, ia, ib, fV, c2, c3, b7, o9, ic, pa, b8, fW, d, pb int32
	var id, pc, pd, pe, c4, pf, pg, fX, ph, c5, ie, ig, ih, ii, ij, h int32
	var ik, f, G, c, il, c6, fY, aM, aN, aO, I, aP, P, aQ, aR, pi int32
	var pj, pk, aS, c7, pl, fZ, im, in, f0, aT, pm, f1, pn, po, pp, pq int32
	var pr, io, ps, pt, ip, iq, pu, pv, pw, px, py, pz, pA, ir, pB, pC int32
	var is, pD, c8, c9, pE, pF, it, da, pG, iu, pH, pI, iv, f2, pJ, pK int32
	var pL, pM, pN, pO, pP, iw, pQ, pR, pS, ix, pT, ag, pU, pV, iy, pW int32
	var pX, iz, aU, db, pY, dc, pZ, p0, b9, dd, ca, p1, p2, p3, de, p4 int32
	var iA, p5, iB, iC, aV, df, dg, dh, iD, p6, iE, cb, cc, di, cd, p7 int32
	var dj, p8, iF, iG, U, iH, J, iI, dk, iJ, f3, at, ab, W, p9, f4 int32
	var qa, iK, iL, ce, X, cf, aW, qb, iM, f5, dl, qc, f6, iN, iO, f7 int32
	var aX, qd, f8, qe, qf, qg, qh, qi, iP, qj, qk, iQ, iR, ql, qm, qn int32
	var qo, qp, qq, qr, iS, qs, qt, iT, qu, dm, dn, qv, qw, iU, do, qx int32
	var iV, qy, qz, iW, f9, qA, qB, qC, qD, qE, qF, qG, iX, qH, qI, qJ int32
	var iY, qK, ah, qL, qM, qN, qO, iZ, aY, dp, qP, dq, qQ, qR, dr, cg int32
	var ch, qS, qT, qU, ds, qV, i0, qW, i1, i2, aZ, dt, du, dv, qX, i3 int32
	var i4, i5, i6, ga, gb, dw, dx, qY, qZ, q0, a0, aA, dy, q1, gc, i7 int32
	var i8, gd, a1, q2, ge, q3, q4, q5, q6, q7, i9, q8, q9, ja, jb, ra int32
	var rb, rc, rd, re, rf, rg, jc, rh, ri, jd, rj, dz, dA, rk, rl, je int32
	var dB, rm, jf, rn, ro, jg, gf, rp, rq, rr, rs, rt, ru, rv, jh, rw int32
	var rx, ry, ji, rz, ai, rA, rB, jj, rC, rD, jk, a2, dC, rE, dD, rF int32
	var rG, dE, ci, cj, rH, rI, rJ, dF, rK, jl, rL, jm, jn, a3, dG, dH int32
	var dI, jo, rM, jp, ck, a4, a5, a6, rN, rO, jq, rP, gg, jr, js, jt int32
	var ju, jv, jw, rQ, jx, dJ, cl, dK, a7, a8, a9, rR, dL, rS, gh, gi int32
	var jy, jz, gj, ba, rT, gk, rU, rV, rW, rX, rY, jA, rZ, r0, jB, jC int32
	var r1, r2, r3, r4, r5, r6, r7, jD, r8, r9, jE, sa, dM, dN, sb, sc int32
	var jF, dO, sd, jG, se, sf, jH, gl, sg, sh, si, sj, sk, sl, sm, jI int32
	var sn, so, sp, jJ, sq, aj, sr, ss, jK, st, jL, bb, dP, su, dQ, sv int32
	var sw, dR, cm, cn, sx, sy, sz, dS, sA, jM, sB, jN, jO, bc, dT, dU int32
	var dV, jP, sC, jQ, dW, dX, dY, dZ, d0, sD, gm, jR, d1, bd, co, aB int32
	var aC, A, B, C, D, sE, sF, gn, sG, gp, jS, jT, gq, be, sH, gr int32
	var sI, sJ, sK, sL, sM, jU, sN, sO, jV, jW, sP, sQ, sR, sS, sT, sU int32
	var sV, jX, sW, sX, jY, sY, d2, d3, sZ, s0, jZ, d4, s1, j0, s2, s3 int32
	var j1, gs, s4, s5, s6, s7, s8, s9, ta, j2, tb, tc, td, j3, te, ak int32
	var tf, tg, th, ti, j4, bf, d5, tj, d6, tk, tl, cp, d7, cq, tm, tn int32
	var to, d8, tp, j5, tq, j6, j7, bg, d9, ea, eb, tr, j8, j9, ka, kb int32
	var ec, gt, bh, ed, ts, tt, tu, tv, T, ee, tw, gu, gv, kc, kd, gw int32
	var bi, tx, gx, ty, tz, tA, tB, tC, ke, tD, tE, kf, kg, tF, tG, tH int32
	var tI, tJ, tK, tL, kh, tM, tN, ki, tO, ef, eg, tP, tQ, kj, eh, tR int32
	var kk, tS, tT, kl, gy, tU, tV, tW, tX, tY, tZ, t0, km, t1, t2, t3 int32
	var kn, t4, al, t5, t6, t7, t8, ko, bj, ei, t9, ej, ua, ub, ek, cr int32
	var cs, uc, ud, ue, el, uf, kp, ug, kq, kr, bk, em, en, eo, uh, ks int32
	var kt, ku, kv, gz, ac, H, ep, ui, kw, ad, eq, uj, kx, uk, ky, kz int32
	var ct, ul, kA, um, kB, kC, un, kD, gA, gB, er, gC, uo, up, uq, kE int32
	var Y, E, ur, us, ut, es, uu, uv, uw, g, ux, kF, gD, uy, kG, uz int32
	var uA, uB, uC, gE, uD, gF, kH, kI, gG, bl, uE, gH, uF, uG, uH, uI int32
	var uJ, kJ, uK, uL, kK, kL, uM, uN, uO, uP, uQ, uR, uS, kM, uT, uU int32
	var kN, uV, et, eu, uW, uX, kO, ev, uY, kP, uZ, u0, kQ, gI, u1, u2 int32
	var u3, u4, u5, u6, u7, kR, u8, u9, va, kS, vb, am, vc, vd, ve, vf int32
	var kT, bm, ew, vg, ex, vh, vi, cu, ey, cv, vj, vk, vl, ez, vm, kU int32
	var vn, kV, kW, bn, eA, eB, eC, vo, kX, kY, kZ, k0, aD, bo, au, eD int32
	var vp, vq, cw, vr, k1, vs, k2, vt, k3, vu, vv, vw, vx, vy, vz, vA int32
	var eE, vB, vC, vD, vE, vF, vG, vH, vI, k4, k5, vJ, vK, k6, vL, vM int32
	var vN, vO, vP, vQ, k7, vR, vS, vT, vU, vV, k8, vW, k9, aE, vX, vY int32
	var gJ, vZ, gK, la, lb, gL, bp, v0, gM, v1, v2, v3, v4, v5, lc, v6 int32
	var v7, ld, le, v8, v9, wa, wb, wc, wd, we, lf, wf, wg, lg, wh, eF int32
	var eG, wi, wj, lh, eH, wk, li, wl, wm, lj, gN, wn, wo, wp, wq, wr int32
	var ws, wt, lk, wu, wv, ww, ll, wx, an, wy, wz, wA, wB, lm, bq, eI int32
	var wC, eJ, wD, wE, cx, eK, cy, wF, wG, wH, eL, wI, ln, wJ, lo, lp int32
	var br, eM, eN, eO, wK, lq, lr, ls, lt, cz, cA, cB, eP, wL, wM, eQ int32
	var wN, lu, gO, wO, wP, wQ, wR, wS, cC, wT, wU, wV, wW, wX, Z, gP int32
	var cD, lv, lw, wY, wZ, w0, w1, w2, w3, w4, gQ, w5, lx, ly, lz, w6 int32
	var lA, gR, eR, w7, lB, w8, w9, gS, xa, lC, xb, xc, lD, lE, lF, lG int32
	var xd, xe, xf, xg, xh, xi, cE, xj, xk, xl, gT, xm, gU, xn, gV, bs int32
	var gW, ao, L, xo, lH, bt, xp, gX, lI, xq, bu, xr, lJ, xs, lK, lL int32
	var lM, lN, lO, xt, ae, eS, aa, xu, xv, gY, xw, xx, xy, xz, xA, lP int32
	var xB, xC, lQ, lR, xD, xE, xF, xG, xH, xI, xJ, lS, xK, xL, lT, xM int32
	var eT, eU, xN, xO, lU, eV, xP, lV, xQ, xR, lW, gZ, xS, xT, xU, xV int32
	var xW, xX, xY, lX, xZ, x0, x1, lY, x2, av, x3, x4, lZ, g0, g1, g2 int32
	var x5, x6, x7, l6, ap, eW, x8, eX, x9, g3, g4, ya, yb, bv, yc, eY int32
	var yd, ye, eZ, yf, yg, g5, yh, yi, yj, yk, yl, l7, ym, yn, l8, l9 int32
	var yo, yp, yq, yr, ys, yt, yu, ma, yv, yw, mb, yx, e0, e1, yy, yz int32
	var mc, e2, yA, md, yB, yC, me, g6, yD, yE, yF, yG, yH, yI, yJ, mf int32
	var yK, yL, yM, mg, yN, aw, yO, yP, mh, g7, g8, g9, yQ, yR, yS, mi int32
	var ha, e3, yT, hb, yU, mj, mk, ml, mm, e4, yV, yW, e5, yX, yY, hc int32
	var yZ, y0, y1, y2, y3, mn, y4, y5, mo, mp, y6, y7, y8, y9, za, zb int32
	var zc, mq, zd, ze, mr, zf, e6, e7, zg, zh, ms, e8, zi, mt, zj, zk int32
	var mu, hd, zl, zm, zn, zo, zp, zq, zr, mv, zs, zt, zu, mw, zv, ax int32
	var zw, zx, mx, he, hf, hg, zy, zz, zA, my, hh, e9, zB, hi, zC, mz int32
	var hj, hk, zD, zE, zF, mA, aF, V, aG, S, Q, zG, zH, mB, zI, mC int32
	var cF, hl, zJ, zK, zL, zM, mD, fa, bw, zN, hm, hn, zO, mE, zP, zQ int32
	var zR, zS, zT, mF, zU, zV, fb, mG, zW, zX, zY, zZ, z0, z1, z2, ho int32
	var z3, z4, cG, z5, mH, z6, mI, z7, z8, hp, z9, hq, Aa, Ab, mJ, Ac int32
	var mK, Ad, mL, mM, Ae, Af, Ag, Ah, Ai, Aj, mN, Ak, Al, Am, mO, An int32
	var bx, Ao, Ap, fc, Aq, hr, hs, mP, mQ, ht, by, Ar, hu, As, At, Au int32
	var Av, Aw, mR, Ax, Ay, mS, mT, Az, AA, AB, AC, AD, AE, AF, mU, AG int32
	var AH, mV, AI, fd, fe, AJ, AK, mW, ff, AL, mX, AM, AN, mY, hv, AO int32
	var AP, AQ, AR, AS, AT, AU, mZ, AV, AW, AX, m0, AY, aq, AZ, A0, A1 int32
	var A2, m1, bz, fg, A3, fh, A4, A5, fi, cH, cI, A6, A7, A8, fj, A9 int32
	var m2, Ba, m3, m4, bA, fk, fl, fm, Bb, m5, m6, m7, m8, hw, fn, fo int32
	var cJ, Bc, Bd, fp, Be, Bf, hx, cK, fq, bB, ay, Bg, Bh, hy, Bi, hz int32
	var m9, na, hA, bC, Bj, hB, Bk, Bl, Bm, Bn, Bo, nb, Bp, Bq, nc, nd int32
	var Br, Bs, Bt, Bu, Bv, Bw, Bx, ne, By, Bz, nf, BA, fr, fs, BB, BC int32
	var ng, ft, BD, nh, BE, BF, ni, hC, BG, BH, BI, BJ, BK, BL, BM, nj int32
	var BN, BO, BP, nk, BQ, ar, BR, BS, BT, BU, nl, bD, fu, BV, fv, BW int32
	var BX, cL, fw, cM, BY, BZ, B0, fx, B1, nm, B2, nn, no, bE, fy, fz int32
	var fA, B3, np, nq, nr, ns, bF, hD, bG, fB, B4, bH, B5, nt, nu, fC int32
	var hE, B6, B7, bI, fD, bJ, cN, aH, bK, bL, bM, bN, aI, bO, bP, B8 int32
	var B9, hF, Ca, hG, nv, nw, hH, bQ, Cb, hI, Cc, Cd, Ce, Cf, Cg, nx int32
	var Ch, Ci, ny, nz, Cj, Ck, Cl, Cm, Cn, Co, Cp, nA, Cq, Cr, nB, Cs int32
	var fE, fF, Ct, Cu, nC, fG, Cv, nD, Cw, Cx, nE, hJ, Cy, Cz, CA, CB int32
	var CC, CD, CE, nF, CF, CG, CH, nG, CI, as, CJ, CK, CL, CM, nH, bR int32
	var fH, CN, fI, CO, CP, cO, fJ, cP, CQ, CR, CS, fK, CT, nI, CU, nJ int32
	var nK, bS, fL, fM, fN, nL, CV, nM, hK, hL, hM, fO, CW, nN, hN, CX int32
	var i, j, k, l, n, o, p, q, r, s, t, u, v, w, x, y int32
	var z, CY, CZ, C0, C1, C2, C3, O, C4, C5, C6 int32
	var C7 int64
	_ = tt
	R = 0
	nO = m.G1
	if nO == 2 {
		goto aL
	}
	K = l0
	bT = l1
	az = l2
	bU = l3
	bV = l4
	fP = l5
	fQ = R
	hO = R
	bW = R
	aJ = R
	hP = R
	bX = R
	bY = R
	bZ = R
	b0 = R
	b1 = R
	b2 = R
	b3 = R
	b4 = R
	cQ = R
aM:
	od = m.G1
	if od == 2 {
		goto aN
	}
	e = R
aO:
	ok = m.G1
	if ok == 0 {
		goto aP
	}
	cR = hO
	F = hP
aQ:
	on = m.G1
	if on == 0 {
		goto aR
	}
	fS = cR
aS:
	oo = m.G1
	hS = 0
	if base.B2i32(oo == hS)|base.B2i32(e == hS) != 0 {
		goto aT
	}
	af = fS
aU:
	oW = m.G1
	if oW == 0 {
		goto aV
	}
	aK = fQ
	cV = b0
aW:
	o0 = m.G1
	if o0 == 0 {
		goto aX
	}
	cX = af
	b5 = aJ
	b6 = cV
aY:
	o3 = m.G1
	if base.B2i32(o3 == 0)|base.B2i32(e == 1) != 0 {
		goto aZ
	}
	cY = cX
a0:
	o6 = m.G1
	if o6 == 0 {
		goto a1
	}
	h6 = aK
	h7 = cY
a2:
	aL = h6
	cZ = h7
	c0 = b5
	c1 = b6
d:
	o8 = m.G1
	if o8 != 0 {
		goto a3
	}
	h8 = K + 16
	if aL != 0 {
		goto a4
	}
	h9 = h8
a5:
	ia = h8
	ib = h9
a6:
	fV = ia
	c2 = c0
	c3 = c1
	b7 = ib
x:
	o9 = m.G1
	if o9 == 0 {
		goto a7
	}
	b8 = bV
	fW = fV
	d = cQ
a8:
	pb = m.G1
	if b8 != 0 {
		goto a9
	}
	id = 1
ba:
	if id == 0 {
		fX = b8
		goto y
	}
	pc = m.G1
	if base.B2i32(pc == 0)|base.B2i32(e == 2) != 0 {
		goto bb
	}
	c4 = b8
bc:
	pf = m.G1
	if pf == 0 {
		goto bd
	}
	fX = c4
y:
	ph = m.G1
	if ph == 0 {
		goto be
	}
	ih = fX
	ii = fW
	ij = bY
	h = c3
	ik = b1
	f = b3
bf:
	G = bT
	c = az
	il = ih
	c6 = b7
	fY = ii
	aM = bW
	aN = c2
	aO = bX
	I = ij
	aP = bZ
	P = ik
	aQ = b2
	aR = b4
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pi = m.G1
	if pi == 0 {
		goto bh
	}
	aS = il
	c7 = fY
bi:
	pl = m.G1
	if pl == 0 {
		goto bj
	}
	f0 = c6
	aT = c7
bk:
	pm = m.G1
	if base.B2i32(pm == 0)|base.B2i32(e == 3) != 0 {
		goto bl
	}
	ag = f0
bm:
	pU = m.G1
	if pU == 0 {
		goto bn
	}
	aU = aS
	db = aM
bo:
	pY = m.G1
	if pY == 0 {
		goto bp
	}
	b9 = ag
	dd = aT
	ca = db
bq:
	p1 = m.G1
	if base.B2i32(p1 == 0)|base.B2i32(e == 4) != 0 {
		goto br
	}
	de = dd
bs:
	p4 = m.G1
	if p4 == 0 {
		goto bt
	}
	iB = aU
	iC = de
bu:
	aV = iB
	df = b9
	dg = iC
	dh = ca
e:
	if aV != 0 {
		goto bv
	}
	iD = h
bw:
	p6 = m.G1
	if p6 != 0 {
		goto bx
	}
	iE = iD
by:
	cb = iE
	cc = df
	di = dg
	cd = dh
f:
	p7 = m.G1
	if p7 == 0 {
		goto bz
	}
	iF = cb
	iG = di
	U = cd
	iH = aR
bA:
	J = iF
	iI = cc
	dk = iG
	iJ = aN
	f3 = aO
	at = aP
	ab = aQ
	W = iH
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p9 = m.G1
	if p9 == 0 {
		goto bC
	}
	ce = iI
	X = dk
	cf = iJ
	aW = f3
bD:
	qb = m.G1
	if qb == 0 {
		goto bE
	}
	f5 = ce
	dl = cf
bF:
	qc = m.G1
	if qc == 0 {
		goto bG
	}
	f7 = f5
	aX = aW
bH:
	qd = m.G1
	if base.B2i32(qd == 0)|base.B2i32(e == 5) != 0 {
		goto bI
	}
	ah = dl
bJ:
	qL = m.G1
	if qL == 0 {
		goto bK
	}
	aY = f7
	dp = at
bL:
	qP = m.G1
	if qP == 0 {
		goto bM
	}
	dr = ah
	cg = aX
	ch = dp
bN:
	qS = m.G1
	if base.B2i32(qS == 0)|base.B2i32(e == 6) != 0 {
		goto bO
	}
	ds = dr
bP:
	qV = m.G1
	if qV == 0 {
		goto bQ
	}
	i1 = aY
	i2 = ds
bR:
	aZ = i1
	dt = i2
	du = cg
	dv = ch
g:
	qX = m.G1
	if qX != 0 {
		goto bS
	}
	i3 = J + 16
	if aZ != 0 {
		goto bT
	}
	i4 = i3
bU:
	i5 = i3
	i6 = i4
bV:
	ga = i5
	gb = du
	dw = dv
	dx = i6
z:
	qY = m.G1
	if qY == 0 {
		goto bW
	}
	a0 = dx
	aA = ga
	dy = gb
bX:
	q1 = m.G1
	if q1 == 0 {
		goto bY
	}
	gd = dy
	a1 = dw
bZ:
	q2 = m.G1
	if base.B2i32(q2 == 0)|base.B2i32(e == 7) != 0 {
		goto b0
	}
	ai = gd
b1:
	rA = m.G1
	if rA == 0 {
		goto b2
	}
	a2 = a0
	dC = ab
b3:
	rE = m.G1
	if rE == 0 {
		goto b4
	}
	dE = ai
	ci = a1
	cj = dC
b5:
	rH = m.G1
	if base.B2i32(rH == 0)|base.B2i32(e == 8) != 0 {
		goto b6
	}
	dF = dE
b7:
	rK = m.G1
	if rK == 0 {
		goto b8
	}
	jm = a2
	jn = dF
b9:
	a3 = jm
	dG = jn
	dH = ci
	dI = cj
h:
	if a3 != 0 {
		goto ca
	}
	jo = U
cb:
	rM = m.G1
	if rM != 0 {
		goto cc
	}
	jp = jo
cd:
	ck = jp
	a4 = dG
	a5 = dH
	a6 = dI
i:
	rN = m.G1
	if rN == 0 {
		goto ce
	}
	js = ck
	jt = aA
	ju = a4
	jv = a5
	jw = a6
cf:
	rQ = m.G1
	if rQ != 0 {
		goto cg
	}
	jx = 1
ch:
	dJ = js
	cl = jt
	dK = ju
	a7 = jv
	a8 = jw
	a9 = jx
A:
	rR = m.G1
	if rR != 0 {
		goto ci
	}
	dL = base.B2i32(dJ&65536 == 0)
cj:
	rS = m.G1
	if rS == 0 {
		goto ck
	}
	gj = dL
	ba = dK
cl:
	rT = m.G1
	if base.B2i32(rT == 0)|base.B2i32(e == 9) != 0 {
		goto cm
	}
	aj = cl
cn:
	sr = m.G1
	if sr == 0 {
		goto co
	}
	bb = gj
	dP = a7
cp:
	su = m.G1
	if su == 0 {
		goto cq
	}
	dR = aj
	cm = ba
	cn = dP
cr:
	sx = m.G1
	if base.B2i32(sx == 0)|base.B2i32(e == 10) != 0 {
		goto cs
	}
	dS = dR
ct:
	sA = m.G1
	if sA == 0 {
		goto cu
	}
	jN = bb
	jO = dS
cv:
	bc = jN
	dT = jO
	dU = cm
	dV = cn
j:
	if bc != 0 {
		goto cw
	}
	jP = J + 16
cx:
	sC = m.G1
	if sC != 0 {
		goto cy
	}
	jQ = jP
cz:
	dW = bc
	dX = dT
	dY = dU
	dZ = dV
	d0 = jQ
B:
	sD = m.G1
	if sD == 0 {
		goto cA
	}
	jR = d0
cB:
	d1 = jR
	bd = dW
	co = X
	aB = U
	aC = dX
	A = dY
	B = dZ
	C = a8
	D = a9
k:
	sE = m.G1
	if sE == 0 {
		goto cC
	}
	gn = d1
cD:
	sG = m.G1
	if sG == 0 {
		goto cE
	}
	gq = gn
	be = co
cF:
	sH = m.G1
	if base.B2i32(sH == 0)|base.B2i32(e == 11) != 0 {
		goto cG
	}
	ak = bd
cH:
	tf = m.G1
	if tf == 0 {
		goto cI
	}
	bf = gq
	d5 = aB
cJ:
	tj = m.G1
	if tj == 0 {
		goto cK
	}
	cp = ak
	d7 = be
	cq = d5
cL:
	tm = m.G1
	if base.B2i32(tm == 0)|base.B2i32(e == 12) != 0 {
		goto cM
	}
	d8 = d7
cN:
	tp = m.G1
	if tp == 0 {
		goto cO
	}
	j6 = bf
	j7 = d8
cP:
	bg = j6
	d9 = cp
	ea = j7
	eb = cq
l:
	tr = m.G1
	if tr != 0 {
		goto cQ
	}
	j8 = G + 16
	if bg != 0 {
		goto cR
	}
	j9 = j8
cS:
	ka = j8
	kb = j9
cT:
	ec = d9
	gt = ka
	bh = eb
	ed = kb
C:
	ts = m.G1
	if ts == 0 {
		goto cU
	}
	T = ed
	ee = gt
cV:
	tw = m.G1
	if tw == 0 {
		goto cW
	}
	gw = ee
	bi = aC
cX:
	tx = m.G1
	if base.B2i32(tx == 0)|base.B2i32(e == 13) != 0 {
		goto cY
	}
	al = gw
cZ:
	t5 = m.G1
	if t5 == 0 {
		goto c0
	}
	bj = ec
	ei = bh
c1:
	t9 = m.G1
	if t9 == 0 {
		goto c2
	}
	ek = al
	cr = ei
	cs = bi
c3:
	uc = m.G1
	if base.B2i32(uc == 0)|base.B2i32(e == 14) != 0 {
		goto c4
	}
	el = ek
c5:
	uf = m.G1
	if uf == 0 {
		goto c6
	}
	kq = bj
	kr = el
c7:
	bk = kq
	em = kr
	en = cr
	eo = cs
m:
	uh = m.G1
	if uh != 0 {
		goto c8
	}
	ks = c + 16
	if bk != 0 {
		goto c9
	}
	kt = ks
da:
	ku = ks
	kv = kt
db:
	gz = ku
	ac = en
	H = eo
	ep = kv
D:
	ui = m.G1
	if ui == 0 {
		goto dc
	}
	ad = ep
	eq = gz
dd:
	uj = m.G1
	if uj == 0 {
		goto de
	}
	er = eq
	gC = P
df:
	uo = m.G1
	if base.B2i32(uo == 0)|base.B2i32(e == 15) != 0 {
		goto dg
	}
dh:
	uq = m.G1
	if uq != 0 {
		goto di
	}
	kE = 1
dj:
	Y = er
	E = kE
b:
	ur = m.G1
	if base.B2i32(ur == 0)|base.B2i32(e == 16) != 0 {
		goto dk
	}
	es = T
dl:
	uu = m.G1
	if base.B2i32(uu == 0)|base.B2i32(e == 17) != 0 {
		goto dm
	}
	g = G
dn:
	ux = m.G1
	if ux == 0 {
		goto do
	}
	gD = es
dp:
	uy = m.G1
	kG = 0
	if f&base.B2i32(uy == kG) == kG {
		goto dq
	}
dr:
	uB = m.G1
	if uB == 0 {
		goto ds
	}
	gE = gD
dt:
	uD = m.G1
	if uD == 0 {
		goto du
	}
	gG = gE
	bl = Y
dv:
	uE = m.G1
	if base.B2i32(uE == 0)|base.B2i32(e == 19) != 0 {
		goto dw
	}
	am = ad
dx:
	vc = m.G1
	if vc == 0 {
		goto dy
	}
	bm = gG
	ew = ac
dz:
	vg = m.G1
	if vg == 0 {
		goto dA
	}
	cu = am
	ey = bl
	cv = ew
dB:
	vj = m.G1
	if base.B2i32(vj == 0)|base.B2i32(e == 20) != 0 {
		goto dC
	}
	ez = ey
dD:
	vm = m.G1
	if vm == 0 {
		goto dE
	}
	kV = bm
	kW = ez
dF:
	bn = kV
	eA = cu
	eB = kW
	eC = cv
n:
	vo = m.G1
	if vo != 0 {
		goto dG
	}
	kX = c + 16
	if bn != 0 {
		goto dH
	}
	kY = kX
dI:
	kZ = kX
	k0 = kY
dJ:
	aD = eA
	bo = kZ
	au = eC
	eD = k0
E:
	vp = m.G1
	if vp == 0 {
		goto dK
	}
	cw = eD
dL:
	vr = m.G1
	if cw != 0 {
		goto dM
	}
	k1 = 1
dN:
	if k1 != 0 {
		goto dO
	}
	gV = cw
	bs = aD
	gW = bo
	ao = au
	L = I
dP:
	xo = m.G1
	if xo == 0 {
		goto dQ
	}
	ae = gV
	eS = bs
	aa = gW
dR:
	xu = m.G1
	if xu|eS == 0 {
		ap = ao
		eW = ae + 16
		goto F
	}
	xv = m.G1
	if base.B2i32(xv == 0)|base.B2i32(e == 25) != 0 {
		goto dS
	}
	av = eS
dT:
	x3 = m.G1
	if x3 == 0 {
		goto dU
	}
	g2 = ao
dV:
	x5 = m.G1
	if base.B2i32(x5 == 0)|base.B2i32(e == 26) != 0 {
		goto dW
	}
	l6 = av
dX:
	ap = g2
	eW = l6
F:
	x8 = m.G1
	if x8 == 0 {
		goto dY
	}
	eX = eW
dZ:
	x9 = m.G1
	if x9 == 0 {
		goto d0
	}
	g4 = eX
d1:
	ya = m.G1
	if base.B2i32(ya == 0)|base.B2i32(e == 27) != 0 {
		goto d2
	}
d3:
	bv = g4
G:
	yc = m.G1
	if yc != 0 {
		goto d4
	}
	eY = base.B2i32(g == ae)
d5:
	yd = m.G1
	if yd == 0 {
		goto d6
	}
	eZ = eY
d7:
	yf = m.G1
	if yf|eZ == 0 {
		ha = bv
		e3 = g + 16
		goto H
	}
	yg = m.G1
	if base.B2i32(yg == 0)|base.B2i32(e == 28) != 0 {
		goto d8
	}
	aw = eZ
d9:
	yO = m.G1
	if yO == 0 {
		goto ea
	}
	g9 = bv
eb:
	yQ = m.G1
	if base.B2i32(yQ == 0)|base.B2i32(e == 29) != 0 {
		goto ec
	}
	mi = aw
ed:
	ha = g9
	e3 = mi
H:
	yT = m.G1
	if yT == 0 {
		goto ee
	}
	mk = e3
	ml = ha
ef:
	mm = mk
	e4 = ml
eg:
	yV = m.G1
	if yV == 0 {
		goto eh
	}
	e5 = mm
ei:
	yX = m.G1
	if yX|e5 == 0 {
		hh = e4
		e9 = g + 16
		goto I
	}
	yY = m.G1
	if base.B2i32(yY == 0)|base.B2i32(e == 30) != 0 {
		goto ej
	}
	ax = e5
ek:
	zw = m.G1
	if zw == 0 {
		goto el
	}
	hg = e4
em:
	zy = m.G1
	if base.B2i32(zy == 0)|base.B2i32(e == 31) != 0 {
		goto en
	}
	my = ax
eo:
	hh = hg
	e9 = my
I:
	zB = m.G1
	if zB == 0 {
		goto ep
	}
	hj = e9
	hk = hh
eq:
	zD = m.G1
	if base.B2i32(zD == 0)|base.B2i32(e == 32) != 0 {
		goto er
	}
	mA = hj
es:
	aF = mA
	V = hk
	aG = aa
	S = ap
	Q = L
c:
	zG = m.G1
	if zG == 0 {
		goto et
	}
	cF = aF
	hl = aG
eu:
	zJ = m.G1
	if zJ == 0 {
		goto ev
	}
ew:
	zK = m.G1
	if base.B2i32(zK == 0)|base.B2i32(e == 33) != 0 {
		goto ex
	}
J:
	zM = m.G1
	if zM == 0 {
		goto ey
	}
	fa = cF
	bw = hl
ez:
	zN = m.G1
	if zN == 0 {
		goto eA
	}
	hn = fa
eB:
	zO = m.G1
	if base.B2i32(zO == 0)|base.B2i32(e == 34) != 0 {
		goto eC
	}
	bx = hn
eD:
	Ao = m.G1
	if Ao == 0 {
		goto eE
	}
	fc = bw
eF:
	Aq = m.G1
	if Aq == 0 {
		goto eG
	}
	ht = fc
	by = H
eH:
	Ar = m.G1
	if base.B2i32(Ar == 0)|base.B2i32(e == 35) != 0 {
		goto eI
	}
	aq = ht
eJ:
	AZ = m.G1
	if AZ == 0 {
		goto eK
	}
	bz = V
	fg = S
eL:
	A3 = m.G1
	if A3 == 0 {
		goto eM
	}
	fi = aq
	cH = fg
	cI = by
eN:
	A6 = m.G1
	if base.B2i32(A6 == 0)|base.B2i32(e == 36) != 0 {
		goto eO
	}
	fj = fi
eP:
	A9 = m.G1
	if A9 == 0 {
		goto eQ
	}
	m3 = bz
	m4 = fj
eR:
	bA = m3
	fk = m4
	fl = cH
	fm = cI
o:
	Bb = m.G1
	if Bb != 0 {
		goto eS
	}
	m5 = c + 16
	if bA != 0 {
		goto eT
	}
	m6 = m5
eU:
	m7 = m5
	m8 = m6
eV:
	hw = m7
	fn = fl
	fo = fm
	cJ = m8
K:
	Bc = m.G1
	if Bc == 0 {
		goto eW
	}
	fp = hw
eX:
	Be = m.G1
	if base.B2i32(Be == 0)|base.B2i32(e == 37) != 0 {
		goto eY
	}
eZ:
	hx = bx
	cK = cJ
	fq = fp
	bB = fn
	ay = fo
L:
	Bg = m.G1
	if Bg == 0 {
		goto e0
	}
	hy = hx
e1:
	Bi = m.G1
	if Bi == 0 {
		goto e2
	}
	hA = hy
	bC = fq
e3:
	Bj = m.G1
	if base.B2i32(Bj == 0)|base.B2i32(e == 38) != 0 {
		goto e4
	}
	ar = cK
e5:
	BR = m.G1
	if BR == 0 {
		goto e6
	}
	bD = hA
	fu = bB
e7:
	BV = m.G1
	if BV == 0 {
		goto e8
	}
	cL = ar
	fw = bC
	cM = fu
e9:
	BY = m.G1
	if base.B2i32(BY == 0)|base.B2i32(e == 39) != 0 {
		goto fa
	}
	fx = fw
fb:
	B1 = m.G1
	if B1 == 0 {
		goto fc
	}
	nn = bD
	no = fx
fd:
	bE = nn
	fy = cL
	fz = no
	fA = cM
p:
	B3 = m.G1
	if B3 != 0 {
		goto fe
	}
	np = c + 16
	if bE != 0 {
		goto ff
	}
	nq = np
fg:
	nr = np
	ns = nq
fh:
	bF = fy
	hD = nr
	bG = fA
	fB = ns
M:
	B4 = m.G1
	if B4 == 0 {
		goto fi
	}
	fC = fB
	hE = hD
fj:
	B6 = m.G1
	if base.B2i32(B6 == 0)|base.B2i32(e == 40) != 0 {
		goto fk
	}
fl:
	bI = g
	fD = fC
	bJ = bF
	cN = hE
	aH = bG
	bK = ay
	bL = A
	bM = Q
	bN = B
	aI = E
	bO = C
	bP = D
q:
	B8 = m.G1
	if B8 == 0 {
		goto fm
	}
	hF = fD
fn:
	Ca = m.G1
	if Ca == 0 {
		goto fo
	}
	hH = hF
	bQ = cN
fp:
	Cb = m.G1
	if base.B2i32(Cb == 0)|base.B2i32(e == 41) != 0 {
		goto fq
	}
	as = bJ
fr:
	CJ = m.G1
	if CJ == 0 {
		goto fs
	}
	bR = hH
	fH = aH
ft:
	CN = m.G1
	if CN == 0 {
		goto fu
	}
	cO = as
	fJ = bQ
	cP = fH
fv:
	CQ = m.G1
	if base.B2i32(CQ == 0)|base.B2i32(e == 42) != 0 {
		goto fw
	}
	fK = fJ
fx:
	CT = m.G1
	if CT == 0 {
		goto fy
	}
	nJ = bR
	nK = fK
fz:
	bS = nJ
	fL = cO
	fM = nK
	fN = cP
r:
	if bS != 0 {
		goto fA
	}
	nL = c + 16
fB:
	CV = m.G1
	if CV != 0 {
		goto fC
	}
	nM = nL
fD:
	hK = fL
	hL = fM
	hM = fN
	fO = nM
N:
	CW = m.G1
	if CW == 0 {
		goto fE
	}
fF:
	hN = aI
O:
	CX = m.G1
	if CX == 0 {
		goto fG
	}
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	nP = m.G2
	nQ = m.G2
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	*(*int32)(unsafe.Add(a, uint32(nP))) = nR - 80
	nS = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(nS)))
	nT = *(*int32)(unsafe.Add(a, uint32(N)))
	nU = *(*int32)(unsafe.Add(a, uint32(N)+8))
	nV = *(*int32)(unsafe.Add(a, uint32(N)+12))
	nW = *(*int32)(unsafe.Add(a, uint32(N)+16))
	nX = *(*int32)(unsafe.Add(a, uint32(N)+20))
	nY = *(*int32)(unsafe.Add(a, uint32(N)+24))
	nZ = *(*int32)(unsafe.Add(a, uint32(N)+28))
	n0 = *(*int32)(unsafe.Add(a, uint32(N)+32))
	n1 = *(*int32)(unsafe.Add(a, uint32(N)+36))
	n2 = *(*int32)(unsafe.Add(a, uint32(N)+40))
	n3 = *(*int32)(unsafe.Add(a, uint32(N)+44))
	n4 = *(*int32)(unsafe.Add(a, uint32(N)+48))
	n5 = *(*int32)(unsafe.Add(a, uint32(N)+52))
	n6 = *(*int32)(unsafe.Add(a, uint32(N)+56))
	n7 = *(*int32)(unsafe.Add(a, uint32(N)+60))
	n8 = *(*int32)(unsafe.Add(a, uint32(N)+64))
	n9 = *(*int32)(unsafe.Add(a, uint32(N)+68))
	oa = *(*int32)(unsafe.Add(a, uint32(N)+72))
	ob = *(*int32)(unsafe.Add(a, uint32(N)+76))
	oc = *(*int32)(unsafe.Add(a, uint32(N)+4))
	K = nT
	bT = oc
	az = nU
	bU = nV
	bV = nW
	fP = nX
	fQ = nY
	hO = nZ
	bW = n0
	aJ = n1
	hP = n2
	bX = n3
	bY = n5
	bZ = n4
	b0 = n6
	b1 = n7
	b2 = n8
	b3 = n9
	b4 = oa
	cQ = ob
	goto aM
a:
	CY = m.G2
	CZ = *(*int32)(unsafe.Add(a, uint32(CY)))
	*(*int32)(unsafe.Add(a, uint32(CZ))) = z
	C0 = m.G2
	C1 = m.G2
	C2 = *(*int32)(unsafe.Add(a, uint32(C1)))
	*(*int32)(unsafe.Add(a, uint32(C0))) = C2 + 4
	C3 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(C3)))
	*(*int32)(unsafe.Add(a, uint32(O))) = K
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = bU
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = fP
	*(*int32)(unsafe.Add(a, uint32(O)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(O)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(O)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(O)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(O)+40)) = F
	*(*int32)(unsafe.Add(a, uint32(O)+44)) = q
	*(*int32)(unsafe.Add(a, uint32(O)+48)) = s
	*(*int32)(unsafe.Add(a, uint32(O)+52)) = r
	*(*int32)(unsafe.Add(a, uint32(O)+56)) = t
	*(*int32)(unsafe.Add(a, uint32(O)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(O)+64)) = v
	*(*int32)(unsafe.Add(a, uint32(O)+68)) = w
	*(*int32)(unsafe.Add(a, uint32(O)+72)) = x
	*(*int32)(unsafe.Add(a, uint32(O)+76)) = y
	C4 = m.G2
	C5 = m.G2
	C6 = *(*int32)(unsafe.Add(a, uint32(C5)))
	*(*int32)(unsafe.Add(a, uint32(C4))) = C6 + 80
	m.StepsLeft = b
	return 0
aN:
	oe = m.G2
	of = m.G2
	og = *(*int32)(unsafe.Add(a, uint32(of)))
	*(*int32)(unsafe.Add(a, uint32(oe))) = og - 4
	oh = m.G2
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	e = oj
	goto aO
aP:
	ol = m.G0
	hQ = ol - 16
	m.G0 = hQ
	om = int32(*(*uint8)(unsafe.Add(a, uint32(K)+2)))
	cR = base.B2i32(om&1 == 0)
	F = hQ
	goto aQ
aR:
	if cR == 0 {
		goto fH
	}
	hR = cR
fI:
	fV = hR
	c2 = aJ
	c3 = b0
	b7 = K + 16
	goto x
fJ:
	fS = fR
	goto aS
fH:
	fR = *(*int32)(unsafe.Add(a, uint32(K+96)))
	if fR != 0 {
		goto fJ
	}
	hR = fR
	goto fI
aT:
	fT = 0
	op = m.G1
	if op == 2 {
		goto fK
	}
	hU = fT
	hV = fT
fL:
	ow = m.G1
	if ow == 2 {
		goto fM
	}
	hW = fT
fN:
	oD = m.G1
	if oD == 0 {
		goto fO
	}
	cS = hU
	cT = hV
fP:
	oG = m.G1
	if oG == 0 {
		goto fQ
	}
	cU = cS
fR:
	oI = m.G1
	hZ = 0
	if base.B2i32(oI == hZ)|base.B2i32(hW == hZ) != 0 {
		goto fS
	}
	h0 = cU
fT:
	fU = h0
P:
	oL = m.G1
	if oL == 0 {
		goto fU
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	oV = m.G1
	if oV == 1 {
		i = bT
		j = az
		k = bV
		l = fQ
		n = fS
		o = bW
		p = aJ
		q = bX
		r = bY
		s = bZ
		t = b0
		u = b1
		v = b2
		w = b3
		x = b4
		y = cQ
		z = 0
		goto a
	}
	af = h2
	goto aU
fK:
	oq = m.G2
	or = m.G2
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	*(*int32)(unsafe.Add(a, uint32(oq))) = os - 8
	ot = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(ot)))
	ou = *(*int32)(unsafe.Add(a, uint32(hT)))
	ov = *(*int32)(unsafe.Add(a, uint32(hT)+4))
	hU = ou
	hV = ov
	goto fL
fV:
	oM = m.G2
	oN = *(*int32)(unsafe.Add(a, uint32(oM)))
	*(*int32)(unsafe.Add(a, uint32(oN))) = 0
	oO = m.G2
	oP = m.G2
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	*(*int32)(unsafe.Add(a, uint32(oO))) = oQ + 4
	oR = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(oR)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = cU
	*(*int32)(unsafe.Add(a, uint32(h1)+4)) = cT
	oS = m.G2
	oT = m.G2
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	*(*int32)(unsafe.Add(a, uint32(oS))) = oU + 8
	h2 = 0
	goto Q
fM:
	ox = m.G2
	oy = m.G2
	oz = *(*int32)(unsafe.Add(a, uint32(oy)))
	*(*int32)(unsafe.Add(a, uint32(ox))) = oz - 4
	oA = m.G2
	oB = *(*int32)(unsafe.Add(a, uint32(oA)))
	oC = *(*int32)(unsafe.Add(a, uint32(oB)))
	hW = oC
	goto fN
fO:
	oE = m.G0
	hX = oE - 16
	m.G0 = hX
	oF = *(*int32)(unsafe.Add(a, _consts[63]))
	cS = oF
	cT = hX
	goto fP
fQ:
	if cS == 0 {
		goto fW
	}
	oH = *(*int32)(unsafe.Add(a, _consts[64]))
	if oH == 0 {
		fU = cS
		goto P
	}
	hY = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(cT)+12)) = hY
	cU = hY
	goto fR
fW:
	fU = 18715472
	goto P
fS:
	m.StepsLeft = b - 1
	oJ = Fn8833(m, cU)
	a = m.M
	b = m.StepsLeft
	oK = m.G1
	if oK == 1 {
		goto fV
	}
	h0 = oJ
	goto fT
fU:
	m.G0 = cT + 16
	h2 = fU
	goto Q
aV:
	if af == 0 {
		goto R
	}
	oX = int32(*(*uint8)(unsafe.Add(a, uint32(af+72))))
	if oX != 0 {
		goto R
	}
	oY = int32(*(*uint8)(unsafe.Add(a, uint32(af+73))))
	if oY == 0 {
		fV = af
		c2 = aJ
		c3 = b0
		b7 = K + 16
		goto x
	}
R:
	oZ = int32(*(*uint8)(unsafe.Add(a, uint32(K)+2)))
	h3 = 0
	aK = h3
	cV = base.B2i32(oZ&1 == h3)
	goto aW
aX:
	if cV != 0 {
		aL = aK
		cZ = af
		c0 = aJ
		c1 = cV
		goto d
	}
	cW = *(*int32)(unsafe.Add(a, uint32(K+96)))
	o1 = base.B2i32(cW == 0)
	if cW == 0 {
		aL = aK
		cZ = af
		c0 = cW
		c1 = o1
		goto d
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(af)))
	cX = o2
	b5 = cW
	b6 = F + 4
	goto aY
aZ:
	m.StepsLeft = b - 1
	o4 = Fn7433(m, b5, cX, b6)
	a = m.M
	b = m.StepsLeft
	h4 = 1
	o5 = m.G1
	if o5 == h4 {
		i = bT
		j = az
		k = bV
		l = aK
		n = cX
		o = bW
		p = b5
		q = bX
		r = bY
		s = bZ
		t = b6
		u = b1
		v = b2
		w = b3
		x = b4
		y = cQ
		z = h4
		goto a
	}
	cY = o4
	goto a0
a1:
	h5 = base.B2i32(cY == 0)
	if cY == 0 {
		aL = aK
		cZ = h5
		c0 = b5
		c1 = b6
		goto d
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	h6 = o7
	h7 = h5
	goto a2
a3:
	ia = cZ
	ib = aL
	goto a6
a4:
	h9 = aL
	goto a5
a7:
	ic = b7 + 44
	pa = *(*int32)(unsafe.Add(a, uint32(ic)))
	b8 = base.B2i32(bV == 0)
	fW = ic
	d = pa
	goto a8
a9:
	id = pb
	goto ba
bb:
	m.StepsLeft = b - 1
	pd = Fn3404(m, K, az)
	a = m.M
	b = m.StepsLeft
	pe = m.G1
	if pe == 1 {
		i = bT
		j = az
		k = b8
		l = b7
		n = fW
		o = bW
		p = c2
		q = bX
		r = bY
		s = bZ
		t = c3
		u = b1
		v = b2
		w = b3
		x = b4
		y = d
		z = 2
		goto a
	}
	c4 = pd
	goto bc
bd:
	pg = base.B2i32(c4 == 0)
	if c4 == 0 {
		fX = pg
		goto y
	}
	hN = -1
	goto O
be:
	if az != 0 {
		c5 = 0
		ie = base.B2i32(K == c5)
		ig = base.B2i32(K&3 != c5)
		ih = ie
		ii = ig
		ij = c5
		h = K + 16
		ik = c5
		f = ie | ig
		goto bf
	}
	hN = 0
	goto O
bh:
	if bU == 0 {
		goto fX
	}
fY:
	pk = int32(*(*uint8)(unsafe.Add(a, uint32(K)+2)))
	aS = h
	c7 = base.B2i32(pk&1 == 0)
	goto bi
fX:
	pj = base.B2i32(G == d)
	if G == d {
		d1 = pj
		bd = c6
		co = fY
		aB = aM
		aC = aN
		A = aO
		B = aP
		C = aQ
		D = aR
		goto k
	}
	goto fY
bj:
	if c7 != 0 {
		cb = aS
		cc = c6
		di = c7
		cd = aM
		goto f
	}
	fZ = K + 96
	im = *(*int32)(unsafe.Add(a, uint32(fZ)))
	in = base.B2i32(im == 0)
	if im == 0 {
		cb = aS
		cc = in
		di = fZ
		cd = aM
		goto f
	}
	f0 = in
	aT = fZ
	goto bk
bl:
	f1 = 0
	pn = m.G1
	if pn == 2 {
		goto fZ
	}
	ip = f1
	iq = f1
f0:
	pu = m.G1
	if pu == 2 {
		goto f1
	}
	ir = f1
f2:
	pB = m.G1
	if pB == 0 {
		goto f3
	}
	c8 = ip
	c9 = iq
f4:
	pE = m.G1
	if pE == 0 {
		goto f5
	}
	da = c8
f6:
	pG = m.G1
	iu = 0
	if base.B2i32(pG == iu)|base.B2i32(ir == iu) != 0 {
		goto f7
	}
	iv = da
f8:
	f2 = iv
S:
	pJ = m.G1
	if pJ == 0 {
		goto f9
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	pT = m.G1
	if pT == 1 {
		i = G
		j = c
		k = aS
		l = f0
		n = aT
		o = aM
		p = aN
		q = aO
		r = I
		s = aP
		t = h
		u = P
		v = aQ
		w = f
		x = aR
		y = d
		z = 3
		goto a
	}
	ag = ix
	goto bm
fZ:
	po = m.G2
	pp = m.G2
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	*(*int32)(unsafe.Add(a, uint32(po))) = pq - 8
	pr = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(pr)))
	ps = *(*int32)(unsafe.Add(a, uint32(io)))
	pt = *(*int32)(unsafe.Add(a, uint32(io)+4))
	ip = ps
	iq = pt
	goto f0
ga:
	pK = m.G2
	pL = *(*int32)(unsafe.Add(a, uint32(pK)))
	*(*int32)(unsafe.Add(a, uint32(pL))) = 0
	pM = m.G2
	pN = m.G2
	pO = *(*int32)(unsafe.Add(a, uint32(pN)))
	*(*int32)(unsafe.Add(a, uint32(pM))) = pO + 4
	pP = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(pP)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = da
	*(*int32)(unsafe.Add(a, uint32(iw)+4)) = c9
	pQ = m.G2
	pR = m.G2
	pS = *(*int32)(unsafe.Add(a, uint32(pR)))
	*(*int32)(unsafe.Add(a, uint32(pQ))) = pS + 8
	ix = 0
	goto T
f1:
	pv = m.G2
	pw = m.G2
	px = *(*int32)(unsafe.Add(a, uint32(pw)))
	*(*int32)(unsafe.Add(a, uint32(pv))) = px - 4
	py = m.G2
	pz = *(*int32)(unsafe.Add(a, uint32(py)))
	pA = *(*int32)(unsafe.Add(a, uint32(pz)))
	ir = pA
	goto f2
f3:
	pC = m.G0
	is = pC - 16
	m.G0 = is
	pD = *(*int32)(unsafe.Add(a, _consts[63]))
	c8 = pD
	c9 = is
	goto f4
f5:
	if c8 == 0 {
		goto gb
	}
	pF = *(*int32)(unsafe.Add(a, _consts[64]))
	if pF == 0 {
		f2 = c8
		goto S
	}
	it = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(c9)+12)) = it
	da = it
	goto f6
gb:
	f2 = 18715472
	goto S
f7:
	m.StepsLeft = b - 1
	pH = Fn8833(m, da)
	a = m.M
	b = m.StepsLeft
	pI = m.G1
	if pI == 1 {
		goto ga
	}
	iv = pH
	goto f8
f9:
	m.G0 = c9 + 16
	ix = f2
	goto T
bn:
	if ag == 0 {
		goto U
	}
	pV = int32(*(*uint8)(unsafe.Add(a, uint32(ag+72))))
	if pV != 0 {
		goto U
	}
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(ag+73))))
	pW = base.B2i32(iy != 1)
	if iy != 1 {
		cb = aS
		cc = ag
		di = aT
		cd = pW
		goto f
	}
U:
	pX = int32(*(*uint8)(unsafe.Add(a, uint32(K)+2)))
	iz = 0
	aU = iz
	db = base.B2i32(pX&1 == iz)
	goto bo
bp:
	if db != 0 {
		aV = aU
		df = ag
		dg = aT
		dh = db
		goto e
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aT)))
	pZ = base.B2i32(dc == 0)
	if dc == 0 {
		aV = aU
		df = ag
		dg = dc
		dh = pZ
		goto e
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(ag)))
	b9 = p0
	dd = dc
	ca = F + 4
	goto bq
br:
	m.StepsLeft = b - 1
	p2 = Fn7433(m, dd, b9, ca)
	a = m.M
	b = m.StepsLeft
	p3 = m.G1
	if p3 == 1 {
		i = G
		j = c
		k = aU
		l = b9
		n = dd
		o = ca
		p = aN
		q = aO
		r = I
		s = aP
		t = h
		u = P
		v = aQ
		w = f
		x = aR
		y = d
		z = 4
		goto a
	}
	de = p2
	goto bs
bt:
	iA = base.B2i32(de == 0)
	if de == 0 {
		aV = aU
		df = b9
		dg = iA
		dh = ca
		goto e
	}
	p5 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	iB = p5
	iC = iA
	goto bu
bv:
	iD = aV
	goto bw
bx:
	iE = aV
	goto by
bz:
	dj = *(*int32)(unsafe.Add(a, uint32(cb+4)))
	p8 = base.B2i32(dj == 0)
	if dj == 0 {
		d1 = dj
		bd = cc
		co = p8
		aB = cd
		aC = aN
		A = aO
		B = aP
		C = aQ
		D = aR
		goto k
	}
	iF = dj
	iG = base.B2i32(K == G)
	U = c + 16
	iH = 0
	goto bA
bC:
	f4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if bU == 0 {
		goto gc
	}
gd:
	iK = f4 & 31
	if G == J {
		goto ge
	}
	iL = dk
gf:
	ce = f4
	X = iL
	cf = iK
	aW = base.B2i32(iK == 2)
	goto bD
gc:
	qa = base.B2i32(J == d)
	if J == d {
		d1 = J
		bd = f4
		co = dk
		aB = U
		aC = qa
		A = f3
		B = at
		C = ab
		D = W
		goto k
	}
	goto gd
ge:
	iL = 1
	goto gf
bE:
	if aW != 0 {
		js = ce
		jt = cf
		ju = aW
		jv = at
		jw = ab
		goto cf
	}
	iM = base.B2i32(cf != 28)
	if cf != 28 {
		dJ = ce
		cl = iM
		dK = aW
		a7 = at
		a8 = ab
		a9 = W
		goto A
	}
	f5 = base.B2i32(ce&65536 == 0)
	dl = iM
	goto bF
bG:
	if f5 == 0 {
		goto gg
	}
	iO = aW
gh:
	ga = dl
	gb = iO
	dw = at
	dx = J + 16
	goto z
gi:
	f7 = iN
	aX = f6
	goto bH
gg:
	f6 = J + 96
	iN = *(*int32)(unsafe.Add(a, uint32(f6)))
	if iN != 0 {
		goto gi
	}
	iO = f6
	goto gh
bI:
	f8 = 0
	qe = m.G1
	if qe == 2 {
		goto gj
	}
	iQ = f8
	iR = f8
gk:
	ql = m.G1
	if ql == 2 {
		goto gl
	}
	iS = f8
gm:
	qs = m.G1
	if qs == 0 {
		goto gn
	}
	dm = iQ
	dn = iR
gp:
	qv = m.G1
	if qv == 0 {
		goto gq
	}
	do = dm
gr:
	qx = m.G1
	iV = 0
	if base.B2i32(qx == iV)|base.B2i32(iS == iV) != 0 {
		goto gs
	}
	iW = do
gt:
	f9 = iW
V:
	qA = m.G1
	if qA == 0 {
		goto gu
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	qK = m.G1
	if qK == 1 {
		i = G
		j = c
		k = J
		l = f7
		n = X
		o = U
		p = dl
		q = aX
		r = I
		s = at
		t = h
		u = P
		v = ab
		w = f
		x = W
		y = d
		z = 5
		goto a
	}
	ah = iY
	goto bJ
gj:
	qf = m.G2
	qg = m.G2
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	*(*int32)(unsafe.Add(a, uint32(qf))) = qh - 8
	qi = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(qi)))
	qj = *(*int32)(unsafe.Add(a, uint32(iP)))
	qk = *(*int32)(unsafe.Add(a, uint32(iP)+4))
	iQ = qj
	iR = qk
	goto gk
gv:
	qB = m.G2
	qC = *(*int32)(unsafe.Add(a, uint32(qB)))
	*(*int32)(unsafe.Add(a, uint32(qC))) = 0
	qD = m.G2
	qE = m.G2
	qF = *(*int32)(unsafe.Add(a, uint32(qE)))
	*(*int32)(unsafe.Add(a, uint32(qD))) = qF + 4
	qG = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(qG)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = do
	*(*int32)(unsafe.Add(a, uint32(iX)+4)) = dn
	qH = m.G2
	qI = m.G2
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)))
	*(*int32)(unsafe.Add(a, uint32(qH))) = qJ + 8
	iY = 0
	goto W
gl:
	qm = m.G2
	qn = m.G2
	qo = *(*int32)(unsafe.Add(a, uint32(qn)))
	*(*int32)(unsafe.Add(a, uint32(qm))) = qo - 4
	qp = m.G2
	qq = *(*int32)(unsafe.Add(a, uint32(qp)))
	qr = *(*int32)(unsafe.Add(a, uint32(qq)))
	iS = qr
	goto gm
gn:
	qt = m.G0
	iT = qt - 16
	m.G0 = iT
	qu = *(*int32)(unsafe.Add(a, _consts[63]))
	dm = qu
	dn = iT
	goto gp
gq:
	if dm == 0 {
		goto gw
	}
	qw = *(*int32)(unsafe.Add(a, _consts[64]))
	if qw == 0 {
		f9 = dm
		goto V
	}
	iU = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(dn)+12)) = iU
	do = iU
	goto gr
gw:
	f9 = 18715472
	goto V
gs:
	m.StepsLeft = b - 1
	qy = Fn8833(m, do)
	a = m.M
	b = m.StepsLeft
	qz = m.G1
	if qz == 1 {
		goto gv
	}
	iW = qy
	goto gt
gu:
	m.G0 = dn + 16
	iY = f9
	goto W
bK:
	if ah == 0 {
		goto X
	}
	qM = int32(*(*uint8)(unsafe.Add(a, uint32(ah+72))))
	if qM != 0 {
		goto X
	}
	qN = int32(*(*uint8)(unsafe.Add(a, uint32(ah+73))))
	if qN == 0 {
		ga = ah
		gb = aX
		dw = at
		dx = J + 16
		goto z
	}
X:
	qO = int32(*(*uint8)(unsafe.Add(a, uint32(J)+2)))
	iZ = 0
	aY = iZ
	dp = base.B2i32(qO&1 == iZ)
	goto bL
bM:
	if dp != 0 {
		aZ = aY
		dt = ah
		du = aX
		dv = dp
		goto g
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aX)))
	qQ = base.B2i32(dq == 0)
	if dq == 0 {
		aZ = aY
		dt = ah
		du = dq
		dv = qQ
		goto g
	}
	qR = *(*int32)(unsafe.Add(a, uint32(ah)))
	dr = qR
	cg = dq
	ch = F + 4
	goto bN
bO:
	m.StepsLeft = b - 1
	qT = Fn7433(m, cg, dr, ch)
	a = m.M
	b = m.StepsLeft
	qU = m.G1
	if qU == 1 {
		i = G
		j = c
		k = J
		l = aY
		n = X
		o = U
		p = dr
		q = cg
		r = I
		s = ch
		t = h
		u = P
		v = ab
		w = f
		x = W
		y = d
		z = 6
		goto a
	}
	ds = qT
	goto bP
bQ:
	i0 = base.B2i32(ds == 0)
	if ds == 0 {
		aZ = aY
		dt = i0
		du = cg
		dv = ch
		goto g
	}
	qW = *(*int32)(unsafe.Add(a, uint32(F)+4))
	i1 = qW
	i2 = i0
	goto bR
bS:
	i5 = dt
	i6 = aZ
	goto bV
bT:
	i4 = aZ
	goto bU
bW:
	qZ = *(*int32)(unsafe.Add(a, uint32(dx+16)))
	q0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	a0 = U
	aA = qZ
	dy = base.B2i32(q0&1 == 0)
	goto bX
bY:
	if dy != 0 {
		ck = a0
		a4 = dy
		a5 = dw
		a6 = ab
		goto i
	}
	gc = c + 96
	i7 = *(*int32)(unsafe.Add(a, uint32(gc)))
	i8 = base.B2i32(i7 == 0)
	if i7 == 0 {
		ck = a0
		a4 = i8
		a5 = gc
		a6 = ab
		goto i
	}
	gd = i8
	a1 = gc
	goto bZ
b0:
	ge = 0
	q3 = m.G1
	if q3 == 2 {
		goto gx
	}
	ja = ge
	jb = ge
gy:
	ra = m.G1
	if ra == 2 {
		goto gz
	}
	jc = ge
gA:
	rh = m.G1
	if rh == 0 {
		goto gB
	}
	dz = ja
	dA = jb
gC:
	rk = m.G1
	if rk == 0 {
		goto gD
	}
	dB = dz
gE:
	rm = m.G1
	jf = 0
	if base.B2i32(rm == jf)|base.B2i32(jc == jf) != 0 {
		goto gF
	}
	jg = dB
gG:
	gf = jg
Y:
	rp = m.G1
	if rp == 0 {
		goto gH
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	rz = m.G1
	if rz == 1 {
		i = G
		j = c
		k = J
		l = a0
		n = X
		o = U
		p = aA
		q = gd
		r = I
		s = a1
		t = h
		u = P
		v = ab
		w = f
		x = W
		y = d
		z = 7
		goto a
	}
	ai = ji
	goto b1
gx:
	q4 = m.G2
	q5 = m.G2
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)))
	*(*int32)(unsafe.Add(a, uint32(q4))) = q6 - 8
	q7 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(q7)))
	q8 = *(*int32)(unsafe.Add(a, uint32(i9)))
	q9 = *(*int32)(unsafe.Add(a, uint32(i9)+4))
	ja = q8
	jb = q9
	goto gy
gI:
	rq = m.G2
	rr = *(*int32)(unsafe.Add(a, uint32(rq)))
	*(*int32)(unsafe.Add(a, uint32(rr))) = 0
	rs = m.G2
	rt = m.G2
	ru = *(*int32)(unsafe.Add(a, uint32(rt)))
	*(*int32)(unsafe.Add(a, uint32(rs))) = ru + 4
	rv = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(rv)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = dB
	*(*int32)(unsafe.Add(a, uint32(jh)+4)) = dA
	rw = m.G2
	rx = m.G2
	ry = *(*int32)(unsafe.Add(a, uint32(rx)))
	*(*int32)(unsafe.Add(a, uint32(rw))) = ry + 8
	ji = 0
	goto Z
gz:
	rb = m.G2
	rc = m.G2
	rd = *(*int32)(unsafe.Add(a, uint32(rc)))
	*(*int32)(unsafe.Add(a, uint32(rb))) = rd - 4
	re = m.G2
	rf = *(*int32)(unsafe.Add(a, uint32(re)))
	rg = *(*int32)(unsafe.Add(a, uint32(rf)))
	jc = rg
	goto gA
gB:
	ri = m.G0
	jd = ri - 16
	m.G0 = jd
	rj = *(*int32)(unsafe.Add(a, _consts[63]))
	dz = rj
	dA = jd
	goto gC
gD:
	if dz == 0 {
		goto gJ
	}
	rl = *(*int32)(unsafe.Add(a, _consts[64]))
	if rl == 0 {
		gf = dz
		goto Y
	}
	je = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(dA)+12)) = je
	dB = je
	goto gE
gJ:
	gf = 18715472
	goto Y
gF:
	m.StepsLeft = b - 1
	rn = Fn8833(m, dB)
	a = m.M
	b = m.StepsLeft
	ro = m.G1
	if ro == 1 {
		goto gI
	}
	jg = rn
	goto gG
gH:
	m.G0 = dA + 16
	ji = gf
	goto Z
b2:
	if ai == 0 {
		goto aa
	}
	rB = int32(*(*uint8)(unsafe.Add(a, uint32(ai+72))))
	if rB != 0 {
		goto aa
	}
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(ai+73))))
	rC = base.B2i32(jj != 1)
	if jj != 1 {
		ck = a0
		a4 = ai
		a5 = a1
		a6 = rC
		goto i
	}
aa:
	rD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	jk = 0
	a2 = jk
	dC = base.B2i32(rD&1 == jk)
	goto b3
b4:
	if dC != 0 {
		a3 = a2
		dG = ai
		dH = a1
		dI = dC
		goto h
	}
	dD = *(*int32)(unsafe.Add(a, uint32(a1)))
	rF = base.B2i32(dD == 0)
	if dD == 0 {
		a3 = a2
		dG = ai
		dH = dD
		dI = rF
		goto h
	}
	rG = *(*int32)(unsafe.Add(a, uint32(ai)))
	dE = rG
	ci = dD
	cj = F + 4
	goto b5
b6:
	m.StepsLeft = b - 1
	rI = Fn7433(m, ci, dE, cj)
	a = m.M
	b = m.StepsLeft
	rJ = m.G1
	if rJ == 1 {
		i = G
		j = c
		k = J
		l = a2
		n = X
		o = U
		p = aA
		q = dE
		r = I
		s = ci
		t = h
		u = P
		v = cj
		w = f
		x = W
		y = d
		z = 8
		goto a
	}
	dF = rI
	goto b7
b8:
	jl = base.B2i32(dF == 0)
	if dF == 0 {
		a3 = a2
		dG = jl
		dH = ci
		dI = cj
		goto h
	}
	rL = *(*int32)(unsafe.Add(a, uint32(F)+4))
	jm = rL
	jn = jl
	goto b9
ca:
	jo = a3
	goto cb
cc:
	jp = a3
	goto cd
ce:
	rO = *(*int32)(unsafe.Add(a, uint32(ck+16)))
	jq = base.B2i32(aA == rO)
	if jq == 0 {
		goto gK
	}
	if X != 0 {
		goto gL
	}
	gg = G
gM:
	if W != 0 {
		goto gN
	}
	jr = gg
gO:
	bI = jr
	fD = gg
	bJ = jq
	cN = X
	aH = U
	bK = aA
	bL = a4
	bM = I
	bN = a5
	aI = P
	bO = a6
	bP = W
	goto q
gK:
	rP = *(*int32)(unsafe.Add(a, uint32(J)))
	dJ = rP
	cl = aA
	dK = a4
	a7 = a5
	a8 = a6
	a9 = W
	goto A
gL:
	gg = J
	goto gM
gN:
	jr = G
	goto gO
cg:
	jx = W
	goto ch
ci:
	dL = dJ
	goto cj
ck:
	if dL == 0 {
		goto gP
	}
	jy = dL
	jz = dK
gQ:
	dW = jy
	dX = cl
	dY = jz
	dZ = a7
	d0 = J + 16
	goto B
gR:
	gj = gi
	ba = gh
	goto cl
gP:
	gh = J + 96
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	if gi != 0 {
		goto gR
	}
	jy = gi
	jz = gh
	goto gQ
cm:
	gk = 0
	rU = m.G1
	if rU == 2 {
		goto gS
	}
	jB = gk
	jC = gk
gT:
	r1 = m.G1
	if r1 == 2 {
		goto gU
	}
	jD = gk
gV:
	r8 = m.G1
	if r8 == 0 {
		goto gW
	}
	dM = jB
	dN = jC
gX:
	sb = m.G1
	if sb == 0 {
		goto gY
	}
	dO = dM
gZ:
	sd = m.G1
	jG = 0
	if base.B2i32(sd == jG)|base.B2i32(jD == jG) != 0 {
		goto g0
	}
	jH = dO
g1:
	gl = jH
ab:
	sg = m.G1
	if sg == 0 {
		goto g2
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	sq = m.G1
	if sq == 1 {
		i = G
		j = c
		k = J
		l = gj
		n = X
		o = U
		p = cl
		q = ba
		r = I
		s = a7
		t = h
		u = P
		v = a8
		w = f
		x = a9
		y = d
		z = 9
		goto a
	}
	aj = jJ
	goto cn
gS:
	rV = m.G2
	rW = m.G2
	rX = *(*int32)(unsafe.Add(a, uint32(rW)))
	*(*int32)(unsafe.Add(a, uint32(rV))) = rX - 8
	rY = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(rY)))
	rZ = *(*int32)(unsafe.Add(a, uint32(jA)))
	r0 = *(*int32)(unsafe.Add(a, uint32(jA)+4))
	jB = rZ
	jC = r0
	goto gT
g3:
	sh = m.G2
	si = *(*int32)(unsafe.Add(a, uint32(sh)))
	*(*int32)(unsafe.Add(a, uint32(si))) = 0
	sj = m.G2
	sk = m.G2
	sl = *(*int32)(unsafe.Add(a, uint32(sk)))
	*(*int32)(unsafe.Add(a, uint32(sj))) = sl + 4
	sm = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(sm)))
	*(*int32)(unsafe.Add(a, uint32(jI))) = dO
	*(*int32)(unsafe.Add(a, uint32(jI)+4)) = dN
	sn = m.G2
	so = m.G2
	sp = *(*int32)(unsafe.Add(a, uint32(so)))
	*(*int32)(unsafe.Add(a, uint32(sn))) = sp + 8
	jJ = 0
	goto ac
gU:
	r2 = m.G2
	r3 = m.G2
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)))
	*(*int32)(unsafe.Add(a, uint32(r2))) = r4 - 4
	r5 = m.G2
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)))
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)))
	jD = r7
	goto gV
gW:
	r9 = m.G0
	jE = r9 - 16
	m.G0 = jE
	sa = *(*int32)(unsafe.Add(a, _consts[63]))
	dM = sa
	dN = jE
	goto gX
gY:
	if dM == 0 {
		goto g4
	}
	sc = *(*int32)(unsafe.Add(a, _consts[64]))
	if sc == 0 {
		gl = dM
		goto ab
	}
	jF = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(dN)+12)) = jF
	dO = jF
	goto gZ
g4:
	gl = 18715472
	goto ab
g0:
	m.StepsLeft = b - 1
	se = Fn8833(m, dO)
	a = m.M
	b = m.StepsLeft
	sf = m.G1
	if sf == 1 {
		goto g3
	}
	jH = se
	goto g1
g2:
	m.G0 = dN + 16
	jJ = gl
	goto ac
co:
	if aj == 0 {
		goto ad
	}
	ss = int32(*(*uint8)(unsafe.Add(a, uint32(aj+72))))
	if ss != 0 {
		goto ad
	}
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(aj+73))))
	if jK == 0 {
		dW = jK
		dX = aj
		dY = ba
		dZ = a7
		d0 = J + 16
		goto B
	}
ad:
	st = int32(*(*uint8)(unsafe.Add(a, uint32(J)+2)))
	jL = 0
	bb = jL
	dP = base.B2i32(st&1 == jL)
	goto cp
cq:
	if dP != 0 {
		bc = bb
		dT = aj
		dU = ba
		dV = dP
		goto j
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(ba)))
	sv = base.B2i32(dQ == 0)
	if dQ == 0 {
		bc = bb
		dT = aj
		dU = dQ
		dV = sv
		goto j
	}
	sw = *(*int32)(unsafe.Add(a, uint32(aj)))
	dR = sw
	cm = dQ
	cn = F + 4
	goto cr
cs:
	m.StepsLeft = b - 1
	sy = Fn7433(m, cm, dR, cn)
	a = m.M
	b = m.StepsLeft
	sz = m.G1
	if sz == 1 {
		i = G
		j = c
		k = J
		l = bb
		n = X
		o = U
		p = dR
		q = cm
		r = I
		s = cn
		t = h
		u = P
		v = a8
		w = f
		x = a9
		y = d
		z = 10
		goto a
	}
	dS = sy
	goto ct
cu:
	jM = base.B2i32(dS == 0)
	if dS == 0 {
		bc = bb
		dT = jM
		dU = cm
		dV = cn
		goto j
	}
	sB = *(*int32)(unsafe.Add(a, uint32(F)+4))
	jN = sB
	jO = jM
	goto cv
cw:
	jP = bc
	goto cx
cy:
	jQ = J
	goto cz
cA:
	gm = *(*int32)(unsafe.Add(a, uint32(d0+4)))
	if gm != 0 {
		J = gm
		iI = dW
		dk = X
		iJ = dX
		f3 = dY
		at = dZ
		ab = a8
		W = a9
		goto bB
	}
	jR = gm
	goto cB
cC:
	sF = int32(*(*uint8)(unsafe.Add(a, uint32(G)+2)))
	gn = base.B2i32(sF&1 == 0)
	goto cD
cE:
	if gn == 0 {
		goto g5
	}
	jT = co
g6:
	ec = bd
	gt = jT
	bh = aB
	ed = G + 16
	goto C
g7:
	gq = jS
	be = gp
	goto cF
g5:
	gp = G + 96
	jS = *(*int32)(unsafe.Add(a, uint32(gp)))
	if jS != 0 {
		goto g7
	}
	jT = gp
	goto g6
cG:
	gr = 0
	sI = m.G1
	if sI == 2 {
		goto g8
	}
	jV = gr
	jW = gr
g9:
	sP = m.G1
	if sP == 2 {
		goto ha
	}
	jX = gr
hb:
	sW = m.G1
	if sW == 0 {
		goto hc
	}
	d2 = jV
	d3 = jW
hd:
	sZ = m.G1
	if sZ == 0 {
		goto he
	}
	d4 = d2
hf:
	s1 = m.G1
	j0 = 0
	if base.B2i32(s1 == j0)|base.B2i32(jX == j0) != 0 {
		goto hg
	}
	j1 = d4
hh:
	gs = j1
ae:
	s4 = m.G1
	if s4 == 0 {
		goto hi
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	te = m.G1
	if te == 1 {
		i = G
		j = c
		k = gq
		l = bd
		n = be
		o = aB
		p = aC
		q = A
		r = I
		s = B
		t = h
		u = P
		v = C
		w = f
		x = D
		y = d
		z = 11
		goto a
	}
	ak = j3
	goto cH
g8:
	sJ = m.G2
	sK = m.G2
	sL = *(*int32)(unsafe.Add(a, uint32(sK)))
	*(*int32)(unsafe.Add(a, uint32(sJ))) = sL - 8
	sM = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(sM)))
	sN = *(*int32)(unsafe.Add(a, uint32(jU)))
	sO = *(*int32)(unsafe.Add(a, uint32(jU)+4))
	jV = sN
	jW = sO
	goto g9
hj:
	s5 = m.G2
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)))
	*(*int32)(unsafe.Add(a, uint32(s6))) = 0
	s7 = m.G2
	s8 = m.G2
	s9 = *(*int32)(unsafe.Add(a, uint32(s8)))
	*(*int32)(unsafe.Add(a, uint32(s7))) = s9 + 4
	ta = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(ta)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = d4
	*(*int32)(unsafe.Add(a, uint32(j2)+4)) = d3
	tb = m.G2
	tc = m.G2
	td = *(*int32)(unsafe.Add(a, uint32(tc)))
	*(*int32)(unsafe.Add(a, uint32(tb))) = td + 8
	j3 = 0
	goto af
ha:
	sQ = m.G2
	sR = m.G2
	sS = *(*int32)(unsafe.Add(a, uint32(sR)))
	*(*int32)(unsafe.Add(a, uint32(sQ))) = sS - 4
	sT = m.G2
	sU = *(*int32)(unsafe.Add(a, uint32(sT)))
	sV = *(*int32)(unsafe.Add(a, uint32(sU)))
	jX = sV
	goto hb
hc:
	sX = m.G0
	jY = sX - 16
	m.G0 = jY
	sY = *(*int32)(unsafe.Add(a, _consts[63]))
	d2 = sY
	d3 = jY
	goto hd
he:
	if d2 == 0 {
		goto hk
	}
	s0 = *(*int32)(unsafe.Add(a, _consts[64]))
	if s0 == 0 {
		gs = d2
		goto ae
	}
	jZ = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(d3)+12)) = jZ
	d4 = jZ
	goto hf
hk:
	gs = 18715472
	goto ae
hg:
	m.StepsLeft = b - 1
	s2 = Fn8833(m, d4)
	a = m.M
	b = m.StepsLeft
	s3 = m.G1
	if s3 == 1 {
		goto hj
	}
	j1 = s2
	goto hh
hi:
	m.G0 = d3 + 16
	j3 = gs
	goto af
cI:
	if ak == 0 {
		goto ag
	}
	tg = int32(*(*uint8)(unsafe.Add(a, uint32(ak+72))))
	if tg != 0 {
		goto ag
	}
	th = int32(*(*uint8)(unsafe.Add(a, uint32(ak+73))))
	if th == 0 {
		ec = ak
		gt = be
		bh = aB
		ed = G + 16
		goto C
	}
ag:
	ti = int32(*(*uint8)(unsafe.Add(a, uint32(G)+2)))
	j4 = 0
	bf = j4
	d5 = base.B2i32(ti&1 == j4)
	goto cJ
cK:
	if d5 != 0 {
		bg = bf
		d9 = ak
		ea = be
		eb = d5
		goto l
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(be)))
	tk = base.B2i32(d6 == 0)
	if d6 == 0 {
		bg = bf
		d9 = ak
		ea = d6
		eb = tk
		goto l
	}
	tl = *(*int32)(unsafe.Add(a, uint32(ak)))
	cp = tl
	d7 = d6
	cq = F + 4
	goto cL
cM:
	m.StepsLeft = b - 1
	tn = Fn7433(m, d7, cp, cq)
	a = m.M
	b = m.StepsLeft
	to = m.G1
	if to == 1 {
		i = G
		j = c
		k = bf
		l = cp
		n = d7
		o = cq
		p = aC
		q = A
		r = I
		s = B
		t = h
		u = P
		v = C
		w = f
		x = D
		y = d
		z = 12
		goto a
	}
	d8 = tn
	goto cN
cO:
	j5 = base.B2i32(d8 == 0)
	if d8 == 0 {
		bg = bf
		d9 = cp
		ea = j5
		eb = cq
		goto l
	}
	tq = *(*int32)(unsafe.Add(a, uint32(F)+4))
	j6 = tq
	j7 = j5
	goto cP
cQ:
	ka = ea
	kb = bg
	goto cT
cR:
	j9 = bg
	goto cS
cU:
	tt = 18698000
	C7 = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, _consts[65])) = C7 + 1
	tu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	tv = *(*int32)(unsafe.Add(a, uint32(ed+4)))
	T = tv
	ee = base.B2i32(tu&1 == 0)
	goto cV
cW:
	if ee == 0 {
		goto hl
	}
	kc = ee
	kd = aC
hm:
	gz = kc
	ac = bh
	H = kd
	ep = c + 16
	goto D
hn:
	gw = gv
	bi = gu
	goto cX
hl:
	gu = c + 96
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	if gv != 0 {
		goto hn
	}
	kc = gv
	kd = gu
	goto hm
cY:
	gx = 0
	ty = m.G1
	if ty == 2 {
		goto ho
	}
	kf = gx
	kg = gx
hp:
	tF = m.G1
	if tF == 2 {
		goto hq
	}
	kh = gx
hr:
	tM = m.G1
	if tM == 0 {
		goto hs
	}
	ef = kf
	eg = kg
ht:
	tP = m.G1
	if tP == 0 {
		goto hu
	}
	eh = ef
hv:
	tR = m.G1
	kk = 0
	if base.B2i32(tR == kk)|base.B2i32(kh == kk) != 0 {
		goto hw
	}
	kl = eh
hx:
	gy = kl
ah:
	tU = m.G1
	if tU == 0 {
		goto hy
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	t4 = m.G1
	if t4 == 1 {
		i = G
		j = c
		k = T
		l = ec
		n = gw
		o = bh
		p = bi
		q = A
		r = I
		s = B
		t = h
		u = P
		v = C
		w = f
		x = D
		y = d
		z = 13
		goto a
	}
	al = kn
	goto cZ
ho:
	tz = m.G2
	tA = m.G2
	tB = *(*int32)(unsafe.Add(a, uint32(tA)))
	*(*int32)(unsafe.Add(a, uint32(tz))) = tB - 8
	tC = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(tC)))
	tD = *(*int32)(unsafe.Add(a, uint32(ke)))
	tE = *(*int32)(unsafe.Add(a, uint32(ke)+4))
	kf = tD
	kg = tE
	goto hp
hz:
	tV = m.G2
	tW = *(*int32)(unsafe.Add(a, uint32(tV)))
	*(*int32)(unsafe.Add(a, uint32(tW))) = 0
	tX = m.G2
	tY = m.G2
	tZ = *(*int32)(unsafe.Add(a, uint32(tY)))
	*(*int32)(unsafe.Add(a, uint32(tX))) = tZ + 4
	t0 = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(t0)))
	*(*int32)(unsafe.Add(a, uint32(km))) = eh
	*(*int32)(unsafe.Add(a, uint32(km)+4)) = eg
	t1 = m.G2
	t2 = m.G2
	t3 = *(*int32)(unsafe.Add(a, uint32(t2)))
	*(*int32)(unsafe.Add(a, uint32(t1))) = t3 + 8
	kn = 0
	goto ai
hq:
	tG = m.G2
	tH = m.G2
	tI = *(*int32)(unsafe.Add(a, uint32(tH)))
	*(*int32)(unsafe.Add(a, uint32(tG))) = tI - 4
	tJ = m.G2
	tK = *(*int32)(unsafe.Add(a, uint32(tJ)))
	tL = *(*int32)(unsafe.Add(a, uint32(tK)))
	kh = tL
	goto hr
hs:
	tN = m.G0
	ki = tN - 16
	m.G0 = ki
	tO = *(*int32)(unsafe.Add(a, _consts[63]))
	ef = tO
	eg = ki
	goto ht
hu:
	if ef == 0 {
		goto hA
	}
	tQ = *(*int32)(unsafe.Add(a, _consts[64]))
	if tQ == 0 {
		gy = ef
		goto ah
	}
	kj = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(eg)+12)) = kj
	eh = kj
	goto hv
hA:
	gy = 18715472
	goto ah
hw:
	m.StepsLeft = b - 1
	tS = Fn8833(m, eh)
	a = m.M
	b = m.StepsLeft
	tT = m.G1
	if tT == 1 {
		goto hz
	}
	kl = tS
	goto hx
hy:
	m.G0 = eg + 16
	kn = gy
	goto ai
c0:
	if al == 0 {
		goto aj
	}
	t6 = int32(*(*uint8)(unsafe.Add(a, uint32(al+72))))
	if t6 != 0 {
		goto aj
	}
	t7 = int32(*(*uint8)(unsafe.Add(a, uint32(al+73))))
	if t7 == 0 {
		gz = al
		ac = bh
		H = bi
		ep = c + 16
		goto D
	}
aj:
	t8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	ko = 0
	bj = ko
	ei = base.B2i32(t8&1 == ko)
	goto c1
c2:
	if ei != 0 {
		bk = bj
		em = al
		en = ei
		eo = bi
		goto m
	}
	ej = *(*int32)(unsafe.Add(a, uint32(bi)))
	ua = base.B2i32(ej == 0)
	if ej == 0 {
		bk = bj
		em = al
		en = ua
		eo = ej
		goto m
	}
	ub = *(*int32)(unsafe.Add(a, uint32(al)))
	ek = ub
	cr = F + 4
	cs = ej
	goto c3
c4:
	m.StepsLeft = b - 1
	ud = Fn7433(m, cs, ek, cr)
	a = m.M
	b = m.StepsLeft
	ue = m.G1
	if ue == 1 {
		i = G
		j = c
		k = T
		l = bj
		n = ek
		o = cr
		p = cs
		q = A
		r = I
		s = B
		t = h
		u = P
		v = C
		w = f
		x = D
		y = d
		z = 14
		goto a
	}
	el = ud
	goto c5
c6:
	kp = base.B2i32(el == 0)
	if el == 0 {
		bk = bj
		em = kp
		en = cr
		eo = cs
		goto m
	}
	ug = *(*int32)(unsafe.Add(a, uint32(F)+4))
	kq = ug
	kr = kp
	goto c7
c8:
	ku = em
	kv = bk
	goto db
c9:
	kt = bk
	goto da
dc:
	kw = *(*int32)(unsafe.Add(a, uint32(ep+16)))
	ad = kw
	eq = base.B2i32(kw == 0)
	goto dd
de:
	if eq != 0 {
		Y = eq
		E = P
		goto b
	}
	kx = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	uk = base.B2i32(kx == 0)
	if kx == 0 {
		Y = uk
		E = P
		goto b
	}
	ky = 0
	kz = base.B2i32(bU == ky)
	if kz == ky {
		goto hB
	}
	if f == 0 {
		goto hC
	}
	kD = P
hD:
	gA = kD
	gB = K
ak:
	er = gB
	gC = gA
	goto df
hB:
	ct = 1
	if fP != 0 {
		Y = kz
		E = ct
		goto b
	}
	ul = base.B2i32(T == 0)
	if T == 0 {
		Y = ul
		E = ct
		goto b
	}
	if T&3 != 0 {
		gA = ct
		gB = T
		goto ak
	}
	kA = *(*int32)(unsafe.Add(a, uint32(T)))
	um = base.B2i32(kA&31 == 3)
	if kA&31 == 3 {
		Y = um
		E = ct
		goto b
	}
	gA = ct
	gB = T
	goto ak
hC:
	kB = 1
	kC = *(*int32)(unsafe.Add(a, uint32(K)))
	un = base.B2i32(kC&31 == 3)
	if kC&31 == 3 {
		Y = un
		E = kB
		goto b
	}
	kD = kB
	goto hD
dg:
	m.StepsLeft = b - 1
	Fn7947(m, ad, 1802, er)
	a = m.M
	b = m.StepsLeft
	up = m.G1
	if up == 1 {
		i = G
		j = c
		k = T
		l = ad
		n = er
		o = ac
		p = H
		q = A
		r = I
		s = B
		t = h
		u = gC
		v = C
		w = f
		x = D
		y = d
		z = 15
		goto a
	}
	goto dh
di:
	kE = gC
	goto dj
dk:
	m.StepsLeft = b - 1
	us = Fn3397(m, c, T)
	a = m.M
	b = m.StepsLeft
	ut = m.G1
	if ut == 1 {
		i = G
		j = c
		k = T
		l = ad
		n = Y
		o = ac
		p = H
		q = A
		r = I
		s = B
		t = h
		u = E
		v = C
		w = f
		x = D
		y = d
		z = 16
		goto a
	}
	es = us
	goto dl
dm:
	m.StepsLeft = b - 1
	uv = Fn3372(m, G, es, 0)
	a = m.M
	b = m.StepsLeft
	uw = m.G1
	if uw == 1 {
		i = G
		j = c
		k = es
		l = ad
		n = Y
		o = ac
		p = H
		q = A
		r = I
		s = B
		t = h
		u = E
		v = C
		w = f
		x = D
		y = d
		z = 17
		goto a
	}
	g = uv
	goto dn
do:
	kF = g + 68
	*(*int32)(unsafe.Add(a, uint32(kF))) = K
	gD = kF
	goto dp
dq:
	uz = m.G1
	if base.B2i32(uz == 0)|base.B2i32(e == 18) != 0 {
		goto hE
	}
hF:
	goto dr
hE:
	m.StepsLeft = b - 1
	Fn4436(m, g, K)
	a = m.M
	b = m.StepsLeft
	uA = m.G1
	if uA == 1 {
		i = g
		j = c
		k = gD
		l = ad
		n = Y
		o = ac
		p = H
		q = A
		r = I
		s = B
		t = h
		u = E
		v = C
		w = f
		x = D
		y = d
		z = 18
		goto a
	}
	goto hF
ds:
	uC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	gE = base.B2i32(uC&1 == 0)
	goto dt
du:
	if gE == 0 {
		goto hG
	}
	kI = Y
hH:
	aD = ad
	bo = kI
	au = ac
	eD = c + 16
	goto E
hI:
	gG = kH
	bl = gF
	goto dv
hG:
	gF = c + 96
	kH = *(*int32)(unsafe.Add(a, uint32(gF)))
	if kH != 0 {
		goto hI
	}
	kI = gF
	goto hH
dw:
	gH = 0
	uF = m.G1
	if uF == 2 {
		goto hJ
	}
	kK = gH
	kL = gH
hK:
	uM = m.G1
	if uM == 2 {
		goto hL
	}
	kM = gH
hM:
	uT = m.G1
	if uT == 0 {
		goto hN
	}
	et = kK
	eu = kL
hO:
	uW = m.G1
	if uW == 0 {
		goto hP
	}
	ev = et
hQ:
	uY = m.G1
	kP = 0
	if base.B2i32(uY == kP)|base.B2i32(kM == kP) != 0 {
		goto hR
	}
	kQ = ev
hS:
	gI = kQ
al:
	u1 = m.G1
	if u1 == 0 {
		goto hT
	}
	base.Wasm_trap_unreachable()
	for {
	}
am:
	vb = m.G1
	if vb == 1 {
		i = g
		j = c
		k = gG
		l = ad
		n = bl
		o = ac
		p = H
		q = A
		r = I
		s = B
		t = h
		u = E
		v = C
		w = f
		x = D
		y = d
		z = 19
		goto a
	}
	am = kS
	goto dx
hJ:
	uG = m.G2
	uH = m.G2
	uI = *(*int32)(unsafe.Add(a, uint32(uH)))
	*(*int32)(unsafe.Add(a, uint32(uG))) = uI - 8
	uJ = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(uJ)))
	uK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	uL = *(*int32)(unsafe.Add(a, uint32(kJ)+4))
	kK = uK
	kL = uL
	goto hK
hU:
	u2 = m.G2
	u3 = *(*int32)(unsafe.Add(a, uint32(u2)))
	*(*int32)(unsafe.Add(a, uint32(u3))) = 0
	u4 = m.G2
	u5 = m.G2
	u6 = *(*int32)(unsafe.Add(a, uint32(u5)))
	*(*int32)(unsafe.Add(a, uint32(u4))) = u6 + 4
	u7 = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(u7)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = ev
	*(*int32)(unsafe.Add(a, uint32(kR)+4)) = eu
	u8 = m.G2
	u9 = m.G2
	va = *(*int32)(unsafe.Add(a, uint32(u9)))
	*(*int32)(unsafe.Add(a, uint32(u8))) = va + 8
	kS = 0
	goto am
hL:
	uN = m.G2
	uO = m.G2
	uP = *(*int32)(unsafe.Add(a, uint32(uO)))
	*(*int32)(unsafe.Add(a, uint32(uN))) = uP - 4
	uQ = m.G2
	uR = *(*int32)(unsafe.Add(a, uint32(uQ)))
	uS = *(*int32)(unsafe.Add(a, uint32(uR)))
	kM = uS
	goto hM
hN:
	uU = m.G0
	kN = uU - 16
	m.G0 = kN
	uV = *(*int32)(unsafe.Add(a, _consts[63]))
	et = uV
	eu = kN
	goto hO
hP:
	if et == 0 {
		goto hV
	}
	uX = *(*int32)(unsafe.Add(a, _consts[64]))
	if uX == 0 {
		gI = et
		goto al
	}
	kO = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(eu)+12)) = kO
	ev = kO
	goto hQ
hV:
	gI = 18715472
	goto al
hR:
	m.StepsLeft = b - 1
	uZ = Fn8833(m, ev)
	a = m.M
	b = m.StepsLeft
	u0 = m.G1
	if u0 == 1 {
		goto hU
	}
	kQ = uZ
	goto hS
hT:
	m.G0 = eu + 16
	kS = gI
	goto am
dy:
	if am == 0 {
		goto an
	}
	vd = int32(*(*uint8)(unsafe.Add(a, uint32(am+72))))
	if vd != 0 {
		goto an
	}
	ve = int32(*(*uint8)(unsafe.Add(a, uint32(am+73))))
	if ve == 0 {
		aD = am
		bo = bl
		au = ac
		eD = c + 16
		goto E
	}
an:
	vf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	kT = 0
	bm = kT
	ew = base.B2i32(vf&1 == kT)
	goto dz
dA:
	if ew != 0 {
		bn = bm
		eA = am
		eB = bl
		eC = ew
		goto n
	}
	ex = *(*int32)(unsafe.Add(a, uint32(bl)))
	vh = base.B2i32(ex == 0)
	if ex == 0 {
		bn = bm
		eA = am
		eB = ex
		eC = vh
		goto n
	}
	vi = *(*int32)(unsafe.Add(a, uint32(am)))
	cu = vi
	ey = ex
	cv = F + 4
	goto dB
dC:
	m.StepsLeft = b - 1
	vk = Fn7433(m, ey, cu, cv)
	a = m.M
	b = m.StepsLeft
	vl = m.G1
	if vl == 1 {
		i = g
		j = c
		k = bm
		l = cu
		n = ey
		o = cv
		p = H
		q = A
		r = I
		s = B
		t = h
		u = E
		v = C
		w = f
		x = D
		y = d
		z = 20
		goto a
	}
	ez = vk
	goto dD
dE:
	kU = base.B2i32(ez == 0)
	if ez == 0 {
		bn = bm
		eA = cu
		eB = kU
		eC = cv
		goto n
	}
	vn = *(*int32)(unsafe.Add(a, uint32(F)+4))
	kV = vn
	kW = kU
	goto dF
dG:
	kZ = eB
	k0 = bn
	goto dJ
dH:
	kY = bn
	goto dI
dK:
	vq = *(*int32)(unsafe.Add(a, uint32(eD+44)))
	cw = base.B2i32(vq == c)
	goto dL
dM:
	k1 = vr
	goto dN
dO:
	vs = m.G1
	if I != 0 {
		goto hW
	}
	k2 = 1
hX:
	if k2 != 0 {
		goto hY
	}
	aE = I
hZ:
	vX = m.G1
	if vX == 0 {
		goto h0
	}
	gJ = cw
h1:
	vZ = m.G1
	if vZ == 0 {
		goto h2
	}
	gL = gJ
	bp = bo
h3:
	v0 = m.G1
	if base.B2i32(v0 == 0)|base.B2i32(e == 22) != 0 {
		goto h4
	}
	an = aD
h5:
	wy = m.G1
	if wy == 0 {
		goto h6
	}
	bq = gL
	eI = au
h7:
	wC = m.G1
	if wC == 0 {
		goto h8
	}
	cx = an
	eK = bp
	cy = eI
h9:
	wF = m.G1
	if base.B2i32(wF == 0)|base.B2i32(e == 23) != 0 {
		goto ia
	}
	eL = eK
ib:
	wI = m.G1
	if wI == 0 {
		goto ic
	}
	lo = bq
	lp = eL
id:
	br = lo
	eM = cx
	eN = lp
	eO = cy
s:
	wK = m.G1
	if wK != 0 {
		goto ie
	}
	lq = c + 16
	if br != 0 {
		goto ig
	}
	lr = lq
ih:
	ls = lq
	lt = lr
ii:
	cz = eM
	cA = ls
	cB = eO
	eP = lt
ao:
	wL = m.G1
	if wL == 0 {
		goto ij
	}
	eQ = eP
ik:
	wN = m.G1
	if base.B2i32(wN == 0)|base.B2i32(e == 24) != 0 {
		goto il
	}
	gU = eQ
im:
	xn = m.G1
	if xn == 0 {
		aF = gU
		V = cz
		aG = cA
		S = cB
		Q = aE
		goto c
	}
	gV = gU
	bs = cz
	gW = cA
	ao = cB
	L = aE
	goto dP
hW:
	k2 = vs
	goto hX
hY:
	vt = m.G1
	if base.B2i32(vt == 0)|base.B2i32(e == 21) != 0 {
		goto in
	}
	k9 = I
io:
	aE = k9
	goto hZ
in:
	k3 = 2
	vu = m.G1
	if vu == k3 {
		goto ip
	}
	eE = k3
iq:
	vB = m.G1
	vC = m.G1
	if vC == 2 {
		goto ir
	}
	k4 = 0
is:
	if base.B2i32(vB == 0)|base.B2i32(k4 == 0) != 0 {
		goto it
	}
	k6 = eE
iu:
	vL = m.G1
	if vL == 0 {
		goto iv
	}
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	vW = m.G1
	if vW == 1 {
		i = g
		j = c
		k = cw
		l = aD
		n = bo
		o = au
		p = H
		q = A
		r = I
		s = B
		t = h
		u = E
		v = C
		w = f
		x = D
		y = d
		z = 21
		goto a
	}
	k9 = k8
	goto io
ip:
	vv = m.G2
	vw = m.G2
	vx = *(*int32)(unsafe.Add(a, uint32(vw)))
	*(*int32)(unsafe.Add(a, uint32(vv))) = vx - 4
	vy = m.G2
	vz = *(*int32)(unsafe.Add(a, uint32(vy)))
	vA = *(*int32)(unsafe.Add(a, uint32(vz)))
	eE = vA
	goto iq
iw:
	vM = m.G2
	vN = *(*int32)(unsafe.Add(a, uint32(vM)))
	*(*int32)(unsafe.Add(a, uint32(vN))) = k5
	vO = m.G2
	vP = m.G2
	vQ = *(*int32)(unsafe.Add(a, uint32(vP)))
	k7 = 4
	*(*int32)(unsafe.Add(a, uint32(vO))) = vQ + k7
	vR = m.G2
	vS = *(*int32)(unsafe.Add(a, uint32(vR)))
	*(*int32)(unsafe.Add(a, uint32(vS))) = eE
	vT = m.G2
	vU = m.G2
	vV = *(*int32)(unsafe.Add(a, uint32(vU)))
	*(*int32)(unsafe.Add(a, uint32(vT))) = vV + k7
	k8 = 0
	goto ap
ir:
	vD = m.G2
	vE = m.G2
	vF = *(*int32)(unsafe.Add(a, uint32(vE)))
	*(*int32)(unsafe.Add(a, uint32(vD))) = vF - 4
	vG = m.G2
	vH = *(*int32)(unsafe.Add(a, uint32(vG)))
	vI = *(*int32)(unsafe.Add(a, uint32(vH)))
	k4 = vI
	goto is
it:
	k5 = 0
	m.StepsLeft = b - 1
	vJ = Fn3032(m, k5, eE)
	a = m.M
	b = m.StepsLeft
	vK = m.G1
	if vK == 1 {
		goto iw
	}
	k6 = vJ
	goto iu
iv:
	k8 = k6
	goto ap
h0:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = g
	vY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	gJ = base.B2i32(vY&1 == 0)
	goto h1
h2:
	if gJ == 0 {
		goto ix
	}
	lb = bo
iy:
	cz = aD
	cA = lb
	cB = au
	eP = c + 16
	goto ao
iz:
	gL = la
	bp = gK
	goto h3
ix:
	gK = c + 96
	la = *(*int32)(unsafe.Add(a, uint32(gK)))
	if la != 0 {
		goto iz
	}
	lb = gK
	goto iy
h4:
	gM = 0
	v1 = m.G1
	if v1 == 2 {
		goto iA
	}
	ld = gM
	le = gM
iB:
	v8 = m.G1
	if v8 == 2 {
		goto iC
	}
	lf = gM
iD:
	wf = m.G1
	if wf == 0 {
		goto iE
	}
	eF = ld
	eG = le
iF:
	wi = m.G1
	if wi == 0 {
		goto iG
	}
	eH = eF
iH:
	wk = m.G1
	li = 0
	if base.B2i32(wk == li)|base.B2i32(lf == li) != 0 {
		goto iI
	}
	lj = eH
iJ:
	gN = lj
aq:
	wn = m.G1
	if wn == 0 {
		goto iK
	}
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	wx = m.G1
	if wx == 1 {
		i = g
		j = c
		k = gL
		l = aD
		n = bp
		o = au
		p = H
		q = A
		r = aE
		s = B
		t = h
		u = E
		v = C
		w = f
		x = D
		y = d
		z = 22
		goto a
	}
	an = ll
	goto h5
iA:
	v2 = m.G2
	v3 = m.G2
	v4 = *(*int32)(unsafe.Add(a, uint32(v3)))
	*(*int32)(unsafe.Add(a, uint32(v2))) = v4 - 8
	v5 = m.G2
	lc = *(*int32)(unsafe.Add(a, uint32(v5)))
	v6 = *(*int32)(unsafe.Add(a, uint32(lc)))
	v7 = *(*int32)(unsafe.Add(a, uint32(lc)+4))
	ld = v6
	le = v7
	goto iB
iL:
	wo = m.G2
	wp = *(*int32)(unsafe.Add(a, uint32(wo)))
	*(*int32)(unsafe.Add(a, uint32(wp))) = 0
	wq = m.G2
	wr = m.G2
	ws = *(*int32)(unsafe.Add(a, uint32(wr)))
	*(*int32)(unsafe.Add(a, uint32(wq))) = ws + 4
	wt = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(wt)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = eH
	*(*int32)(unsafe.Add(a, uint32(lk)+4)) = eG
	wu = m.G2
	wv = m.G2
	ww = *(*int32)(unsafe.Add(a, uint32(wv)))
	*(*int32)(unsafe.Add(a, uint32(wu))) = ww + 8
	ll = 0
	goto ar
iC:
	v9 = m.G2
	wa = m.G2
	wb = *(*int32)(unsafe.Add(a, uint32(wa)))
	*(*int32)(unsafe.Add(a, uint32(v9))) = wb - 4
	wc = m.G2
	wd = *(*int32)(unsafe.Add(a, uint32(wc)))
	we = *(*int32)(unsafe.Add(a, uint32(wd)))
	lf = we
	goto iD
iE:
	wg = m.G0
	lg = wg - 16
	m.G0 = lg
	wh = *(*int32)(unsafe.Add(a, _consts[63]))
	eF = wh
	eG = lg
	goto iF
iG:
	if eF == 0 {
		goto iM
	}
	wj = *(*int32)(unsafe.Add(a, _consts[64]))
	if wj == 0 {
		gN = eF
		goto aq
	}
	lh = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(eG)+12)) = lh
	eH = lh
	goto iH
iM:
	gN = 18715472
	goto aq
iI:
	m.StepsLeft = b - 1
	wl = Fn8833(m, eH)
	a = m.M
	b = m.StepsLeft
	wm = m.G1
	if wm == 1 {
		goto iL
	}
	lj = wl
	goto iJ
iK:
	m.G0 = eG + 16
	ll = gN
	goto ar
h6:
	if an == 0 {
		goto as
	}
	wz = int32(*(*uint8)(unsafe.Add(a, uint32(an+72))))
	if wz != 0 {
		goto as
	}
	wA = int32(*(*uint8)(unsafe.Add(a, uint32(an+73))))
	if wA == 0 {
		cz = an
		cA = bp
		cB = au
		eP = c + 16
		goto ao
	}
as:
	wB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	lm = 0
	bq = lm
	eI = base.B2i32(wB&1 == lm)
	goto h7
h8:
	if eI != 0 {
		br = bq
		eM = an
		eN = bp
		eO = eI
		goto s
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(bp)))
	wD = base.B2i32(eJ == 0)
	if eJ == 0 {
		br = bq
		eM = an
		eN = eJ
		eO = wD
		goto s
	}
	wE = *(*int32)(unsafe.Add(a, uint32(an)))
	cx = wE
	eK = eJ
	cy = F + 12
	goto h9
ia:
	m.StepsLeft = b - 1
	wG = Fn7433(m, eK, cx, cy)
	a = m.M
	b = m.StepsLeft
	wH = m.G1
	if wH == 1 {
		i = g
		j = c
		k = bq
		l = cx
		n = eK
		o = cy
		p = H
		q = A
		r = aE
		s = B
		t = h
		u = E
		v = C
		w = f
		x = D
		y = d
		z = 23
		goto a
	}
	eL = wG
	goto ib
ic:
	ln = base.B2i32(eL == 0)
	if eL == 0 {
		br = bq
		eM = cx
		eN = ln
		eO = cy
		goto s
	}
	wJ = *(*int32)(unsafe.Add(a, uint32(F)+12))
	lo = wJ
	lp = ln
	goto id
ie:
	ls = eN
	lt = br
	goto ii
ig:
	lr = br
	goto ih
ij:
	wM = *(*int32)(unsafe.Add(a, uint32(eP+44)))
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = wM
	eQ = F + 4
	goto ik
il:
	lu = 2
	gO = 0
	wO = m.G1
	if wO == lu {
		goto iN
	}
	Z = aE
	gP = eQ
	cD = lu
	lv = gO
	lw = gO
iO:
	wY = m.G1
	if wY == 2 {
		goto iP
	}
	gQ = gO
iQ:
	w5 = m.G1
	if w5 == 0 {
		goto iR
	}
	gR = lv
	eR = lw
iS:
	w7 = m.G1
	lB = 0
	if base.B2i32(w7 == lB)|base.B2i32(gQ == lB) != 0 {
		goto iT
	}
	gS = gR
iU:
	xa = m.G1
	if base.B2i32(xa == 0)|base.B2i32(gQ == 1) != 0 {
		goto iV
	}
iW:
	xc = m.G1
	if xc == 0 {
		goto iX
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	xm = m.G1
	if xm == 1 {
		i = g
		j = c
		k = eQ
		l = cz
		n = cA
		o = cB
		p = H
		q = A
		r = aE
		s = B
		t = h
		u = E
		v = C
		w = f
		x = D
		y = d
		z = 24
		goto a
	}
	gU = gT
	goto im
iN:
	wP = m.G2
	wQ = m.G2
	wR = *(*int32)(unsafe.Add(a, uint32(wQ)))
	*(*int32)(unsafe.Add(a, uint32(wP))) = wR - 20
	wS = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(wS)))
	wT = *(*int32)(unsafe.Add(a, uint32(cC)))
	wU = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	wV = *(*int32)(unsafe.Add(a, uint32(cC)+8))
	wW = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	wX = *(*int32)(unsafe.Add(a, uint32(cC)+16))
	Z = wT
	gP = wU
	cD = wV
	lv = wX
	lw = wW
	goto iO
at:
	xd = m.G2
	xe = *(*int32)(unsafe.Add(a, uint32(xd)))
	*(*int32)(unsafe.Add(a, uint32(xe))) = lG
	xf = m.G2
	xg = m.G2
	xh = *(*int32)(unsafe.Add(a, uint32(xg)))
	*(*int32)(unsafe.Add(a, uint32(xf))) = xh + 4
	xi = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(xi)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = Z
	*(*int32)(unsafe.Add(a, uint32(cE)+4)) = gP
	*(*int32)(unsafe.Add(a, uint32(cE)+8)) = cD
	*(*int32)(unsafe.Add(a, uint32(cE)+12)) = eR
	*(*int32)(unsafe.Add(a, uint32(cE)+16)) = lF
	xj = m.G2
	xk = m.G2
	xl = *(*int32)(unsafe.Add(a, uint32(xk)))
	*(*int32)(unsafe.Add(a, uint32(xj))) = xl + 20
	gT = 0
	goto t
iP:
	wZ = m.G2
	w0 = m.G2
	w1 = *(*int32)(unsafe.Add(a, uint32(w0)))
	*(*int32)(unsafe.Add(a, uint32(wZ))) = w1 - 4
	w2 = m.G2
	w3 = *(*int32)(unsafe.Add(a, uint32(w2)))
	w4 = *(*int32)(unsafe.Add(a, uint32(w3)))
	gQ = w4
	goto iQ
iR:
	lx = *(*int32)(unsafe.Add(a, uint32(Z)))
	ly = 0
	lz = base.B2i32(lx&8192 == ly)
	if lz == ly {
		goto iY
	}
	w6 = *(*int32)(unsafe.Add(a, uint32(Z+12)))
	lA = w6
iZ:
	gR = lz
	eR = lA
	goto iS
iY:
	lA = int32(uint32(lx)>>15) & 127
	goto iZ
iT:
	m.StepsLeft = b - 1
	w8 = Fn3047(m, Z, cD)
	a = m.M
	b = m.StepsLeft
	w9 = m.G1
	if w9 == 1 {
		lF = gR
		lG = 0
		goto at
	}
	gS = w8
	goto iU
iV:
	m.StepsLeft = b - 1
	Fn3036(m, Z, eR, cD, gP, gS)
	a = m.M
	b = m.StepsLeft
	lC = 1
	xb = m.G1
	if xb == lC {
		lF = gS
		lG = lC
		goto at
	}
	goto iW
iX:
	lD = cD + eR
	lE = *(*int32)(unsafe.Add(a, uint32(Z)))
	if lE&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(Z+12))) = lD
		gT = Z
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = lE&-4161537 | lD<<15
	gT = Z
	goto t
dQ:
	if L == 0 {
		goto i0
	}
	lH = *(*int32)(unsafe.Add(a, uint32(L)))
	if lH&8192 == 0 {
		goto i1
	}
	bu = int32(uint32(lH)>>15) & 127
	xr = base.B2i32(uint32(bu) <= 1)
	if uint32(bu) <= 1 {
		aF = bu
		V = bs
		aG = xr
		S = ao
		Q = L
		goto c
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(L+bu<<2+8)))
	xs = base.B2i32(lJ != c)
	if lJ != c {
		aF = bu
		V = bs
		aG = xs
		S = ao
		Q = L
		goto c
	}
	lK = bu
	lL = L + 12
i2:
	lM = 2
	lN = lK - lM
	lO = *(*int32)(unsafe.Add(a, uint32(lL+lN<<(uint(lM)%32))))
	xt = int32(*(*uint8)(unsafe.Add(a, uint32(lO)+1)))
	ae = lO
	eS = base.B2i32(xt&64 == 0)
	aa = lN
	goto dR
i0:
	aF = gV
	V = bs
	aG = gW
	S = ao
	Q = 0
	goto c
i1:
	bt = *(*int32)(unsafe.Add(a, uint32(L+12)))
	xp = base.B2i32(bt <= 1)
	if bt <= 1 {
		aF = bt
		V = bs
		aG = xp
		S = ao
		Q = L
		goto c
	}
	gX = *(*int32)(unsafe.Add(a, uint32(L+20)))
	lI = *(*int32)(unsafe.Add(a, uint32(gX+bt<<2-4)))
	xq = base.B2i32(lI == c)
	if lI == c {
		lK = bt
		lL = gX
		goto i2
	}
	aF = bt
	V = gX
	aG = xq
	S = ao
	Q = L
	goto c
dS:
	gY = 0
	xw = m.G1
	if xw == 2 {
		goto i3
	}
	lQ = gY
	lR = gY
i4:
	xD = m.G1
	if xD == 2 {
		goto i5
	}
	lS = gY
i6:
	xK = m.G1
	if xK == 0 {
		goto i7
	}
	eT = lQ
	eU = lR
i8:
	xN = m.G1
	if xN == 0 {
		goto i9
	}
	eV = eT
ja:
	xP = m.G1
	lV = 0
	if base.B2i32(xP == lV)|base.B2i32(lS == lV) != 0 {
		goto jb
	}
	lW = eV
jc:
	gZ = lW
au:
	xS = m.G1
	if xS == 0 {
		goto jd
	}
	base.Wasm_trap_unreachable()
	for {
	}
av:
	x2 = m.G1
	if x2 == 1 {
		i = g
		j = c
		k = ae
		l = eS
		n = aa
		o = ao
		p = H
		q = A
		r = L
		s = B
		t = h
		u = E
		v = C
		w = f
		x = D
		y = d
		z = 25
		goto a
	}
	av = lY
	goto dT
i3:
	xx = m.G2
	xy = m.G2
	xz = *(*int32)(unsafe.Add(a, uint32(xy)))
	*(*int32)(unsafe.Add(a, uint32(xx))) = xz - 8
	xA = m.G2
	lP = *(*int32)(unsafe.Add(a, uint32(xA)))
	xB = *(*int32)(unsafe.Add(a, uint32(lP)))
	xC = *(*int32)(unsafe.Add(a, uint32(lP)+4))
	lQ = xB
	lR = xC
	goto i4
je:
	xT = m.G2
	xU = *(*int32)(unsafe.Add(a, uint32(xT)))
	*(*int32)(unsafe.Add(a, uint32(xU))) = 0
	xV = m.G2
	xW = m.G2
	xX = *(*int32)(unsafe.Add(a, uint32(xW)))
	*(*int32)(unsafe.Add(a, uint32(xV))) = xX + 4
	xY = m.G2
	lX = *(*int32)(unsafe.Add(a, uint32(xY)))
	*(*int32)(unsafe.Add(a, uint32(lX))) = eV
	*(*int32)(unsafe.Add(a, uint32(lX)+4)) = eU
	xZ = m.G2
	x0 = m.G2
	x1 = *(*int32)(unsafe.Add(a, uint32(x0)))
	*(*int32)(unsafe.Add(a, uint32(xZ))) = x1 + 8
	lY = 0
	goto av
i5:
	xE = m.G2
	xF = m.G2
	xG = *(*int32)(unsafe.Add(a, uint32(xF)))
	*(*int32)(unsafe.Add(a, uint32(xE))) = xG - 4
	xH = m.G2
	xI = *(*int32)(unsafe.Add(a, uint32(xH)))
	xJ = *(*int32)(unsafe.Add(a, uint32(xI)))
	lS = xJ
	goto i6
i7:
	xL = m.G0
	lT = xL - 16
	m.G0 = lT
	xM = *(*int32)(unsafe.Add(a, _consts[63]))
	eT = xM
	eU = lT
	goto i8
i9:
	if eT == 0 {
		goto jf
	}
	xO = *(*int32)(unsafe.Add(a, _consts[64]))
	if xO == 0 {
		gZ = eT
		goto au
	}
	lU = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(eU)+12)) = lU
	eV = lU
	goto ja
jf:
	gZ = 18715472
	goto au
jb:
	m.StepsLeft = b - 1
	xQ = Fn8833(m, eV)
	a = m.M
	b = m.StepsLeft
	xR = m.G1
	if xR == 1 {
		goto je
	}
	lW = xQ
	goto jc
jd:
	m.G0 = eU + 16
	lY = gZ
	goto av
dU:
	x4 = base.B2i32(av == 0)
	if av == 0 {
		g1 = x4
		goto u
	}
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(av+72))))
	if lZ != 0 {
		g1 = lZ
		goto u
	}
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(av+73))))
	if g0 != 0 {
		g1 = g0
		goto u
	}
	ap = g0
	eW = ae + 16
	goto F
u:
	g2 = g1
	goto dV
dW:
	m.StepsLeft = b - 1
	x6 = Fn3361(m, ae, av)
	a = m.M
	b = m.StepsLeft
	x7 = m.G1
	if x7 == 1 {
		i = g
		j = c
		k = ae
		l = av
		n = aa
		o = g2
		p = H
		q = A
		r = L
		s = B
		t = h
		u = E
		v = C
		w = f
		x = D
		y = d
		z = 26
		goto a
	}
	l6 = x6
	goto dX
dY:
	*(*int32)(unsafe.Add(a, uint32(eW+44))) = g
	eX = base.B2i32(g == 0)
	goto dZ
d0:
	if eX != 0 {
		bv = eX
		goto G
	}
	g3 = g & 3
	if g3 != 0 {
		bv = g3
		goto G
	}
	g4 = g3
	goto d1
d2:
	m.StepsLeft = b - 1
	Fn4436(m, ae, g)
	a = m.M
	b = m.StepsLeft
	yb = m.G1
	if yb == 1 {
		i = g
		j = c
		k = ae
		l = g4
		n = aa
		o = ap
		p = H
		q = A
		r = L
		s = B
		t = h
		u = E
		v = C
		w = f
		x = D
		y = d
		z = 27
		goto a
	}
	goto d3
d4:
	eY = ae
	goto d5
d6:
	if eY != 0 {
		mm = eY
		e4 = bv
		goto eg
	}
	ye = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	eZ = base.B2i32(ye&64 == 0)
	goto d7
d8:
	g5 = 0
	yh = m.G1
	if yh == 2 {
		goto jg
	}
	l8 = g5
	l9 = g5
jh:
	yo = m.G1
	if yo == 2 {
		goto ji
	}
	ma = g5
jj:
	yv = m.G1
	if yv == 0 {
		goto jk
	}
	e0 = l8
	e1 = l9
jl:
	yy = m.G1
	if yy == 0 {
		goto jm
	}
	e2 = e0
jn:
	yA = m.G1
	md = 0
	if base.B2i32(yA == md)|base.B2i32(ma == md) != 0 {
		goto jo
	}
	me = e2
jp:
	g6 = me
aw:
	yD = m.G1
	if yD == 0 {
		goto jq
	}
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	yN = m.G1
	if yN == 1 {
		i = g
		j = c
		k = eZ
		l = bv
		n = aa
		o = ap
		p = H
		q = A
		r = L
		s = B
		t = h
		u = E
		v = C
		w = f
		x = D
		y = d
		z = 28
		goto a
	}
	aw = mg
	goto d9
jg:
	yi = m.G2
	yj = m.G2
	yk = *(*int32)(unsafe.Add(a, uint32(yj)))
	*(*int32)(unsafe.Add(a, uint32(yi))) = yk - 8
	yl = m.G2
	l7 = *(*int32)(unsafe.Add(a, uint32(yl)))
	ym = *(*int32)(unsafe.Add(a, uint32(l7)))
	yn = *(*int32)(unsafe.Add(a, uint32(l7)+4))
	l8 = ym
	l9 = yn
	goto jh
jr:
	yE = m.G2
	yF = *(*int32)(unsafe.Add(a, uint32(yE)))
	*(*int32)(unsafe.Add(a, uint32(yF))) = 0
	yG = m.G2
	yH = m.G2
	yI = *(*int32)(unsafe.Add(a, uint32(yH)))
	*(*int32)(unsafe.Add(a, uint32(yG))) = yI + 4
	yJ = m.G2
	mf = *(*int32)(unsafe.Add(a, uint32(yJ)))
	*(*int32)(unsafe.Add(a, uint32(mf))) = e2
	*(*int32)(unsafe.Add(a, uint32(mf)+4)) = e1
	yK = m.G2
	yL = m.G2
	yM = *(*int32)(unsafe.Add(a, uint32(yL)))
	*(*int32)(unsafe.Add(a, uint32(yK))) = yM + 8
	mg = 0
	goto ax
ji:
	yp = m.G2
	yq = m.G2
	yr = *(*int32)(unsafe.Add(a, uint32(yq)))
	*(*int32)(unsafe.Add(a, uint32(yp))) = yr - 4
	ys = m.G2
	yt = *(*int32)(unsafe.Add(a, uint32(ys)))
	yu = *(*int32)(unsafe.Add(a, uint32(yt)))
	ma = yu
	goto jj
jk:
	yw = m.G0
	mb = yw - 16
	m.G0 = mb
	yx = *(*int32)(unsafe.Add(a, _consts[63]))
	e0 = yx
	e1 = mb
	goto jl
jm:
	if e0 == 0 {
		goto js
	}
	yz = *(*int32)(unsafe.Add(a, _consts[64]))
	if yz == 0 {
		g6 = e0
		goto aw
	}
	mc = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(e1)+12)) = mc
	e2 = mc
	goto jn
js:
	g6 = 18715472
	goto aw
jo:
	m.StepsLeft = b - 1
	yB = Fn8833(m, e2)
	a = m.M
	b = m.StepsLeft
	yC = m.G1
	if yC == 1 {
		goto jr
	}
	me = yB
	goto jp
jq:
	m.G0 = e1 + 16
	mg = g6
	goto ax
ea:
	yP = base.B2i32(aw == 0)
	if aw == 0 {
		g8 = yP
		goto v
	}
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(aw+72))))
	if mh != 0 {
		g8 = mh
		goto v
	}
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(aw+73))))
	if g7 != 0 {
		g8 = g7
		goto v
	}
	ha = g7
	e3 = g + 16
	goto H
v:
	g9 = g8
	goto eb
ec:
	m.StepsLeft = b - 1
	yR = Fn3361(m, g, aw)
	a = m.M
	b = m.StepsLeft
	yS = m.G1
	if yS == 1 {
		i = g
		j = c
		k = aw
		l = g9
		n = aa
		o = ap
		p = H
		q = A
		r = L
		s = B
		t = h
		u = E
		v = C
		w = f
		x = D
		y = d
		z = 29
		goto a
	}
	mi = yR
	goto ed
ee:
	hb = e3 + 78
	yU = int32(*(*uint8)(unsafe.Add(a, uint32(hb))))
	mj = yU | 4
	*(*uint8)(unsafe.Add(a, uint32(hb))) = uint8(mj)
	mk = hb
	ml = mj
	goto ef
eh:
	yW = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	e5 = base.B2i32(yW&64 == 0)
	goto ei
ej:
	hc = 0
	yZ = m.G1
	if yZ == 2 {
		goto jt
	}
	mo = hc
	mp = hc
ju:
	y6 = m.G1
	if y6 == 2 {
		goto jv
	}
	mq = hc
jw:
	zd = m.G1
	if zd == 0 {
		goto jx
	}
	e6 = mo
	e7 = mp
jy:
	zg = m.G1
	if zg == 0 {
		goto jz
	}
	e8 = e6
jA:
	zi = m.G1
	mt = 0
	if base.B2i32(zi == mt)|base.B2i32(mq == mt) != 0 {
		goto jB
	}
	mu = e8
jC:
	hd = mu
ay:
	zl = m.G1
	if zl == 0 {
		goto jD
	}
	base.Wasm_trap_unreachable()
	for {
	}
az:
	zv = m.G1
	if zv == 1 {
		i = g
		j = c
		k = e5
		l = e4
		n = aa
		o = ap
		p = H
		q = A
		r = L
		s = B
		t = h
		u = E
		v = C
		w = f
		x = D
		y = d
		z = 30
		goto a
	}
	ax = mw
	goto ek
jt:
	y0 = m.G2
	y1 = m.G2
	y2 = *(*int32)(unsafe.Add(a, uint32(y1)))
	*(*int32)(unsafe.Add(a, uint32(y0))) = y2 - 8
	y3 = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(y3)))
	y4 = *(*int32)(unsafe.Add(a, uint32(mn)))
	y5 = *(*int32)(unsafe.Add(a, uint32(mn)+4))
	mo = y4
	mp = y5
	goto ju
jE:
	zm = m.G2
	zn = *(*int32)(unsafe.Add(a, uint32(zm)))
	*(*int32)(unsafe.Add(a, uint32(zn))) = 0
	zo = m.G2
	zp = m.G2
	zq = *(*int32)(unsafe.Add(a, uint32(zp)))
	*(*int32)(unsafe.Add(a, uint32(zo))) = zq + 4
	zr = m.G2
	mv = *(*int32)(unsafe.Add(a, uint32(zr)))
	*(*int32)(unsafe.Add(a, uint32(mv))) = e8
	*(*int32)(unsafe.Add(a, uint32(mv)+4)) = e7
	zs = m.G2
	zt = m.G2
	zu = *(*int32)(unsafe.Add(a, uint32(zt)))
	*(*int32)(unsafe.Add(a, uint32(zs))) = zu + 8
	mw = 0
	goto az
jv:
	y7 = m.G2
	y8 = m.G2
	y9 = *(*int32)(unsafe.Add(a, uint32(y8)))
	*(*int32)(unsafe.Add(a, uint32(y7))) = y9 - 4
	za = m.G2
	zb = *(*int32)(unsafe.Add(a, uint32(za)))
	zc = *(*int32)(unsafe.Add(a, uint32(zb)))
	mq = zc
	goto jw
jx:
	ze = m.G0
	mr = ze - 16
	m.G0 = mr
	zf = *(*int32)(unsafe.Add(a, _consts[63]))
	e6 = zf
	e7 = mr
	goto jy
jz:
	if e6 == 0 {
		goto jF
	}
	zh = *(*int32)(unsafe.Add(a, _consts[64]))
	if zh == 0 {
		hd = e6
		goto ay
	}
	ms = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(e7)+12)) = ms
	e8 = ms
	goto jA
jF:
	hd = 18715472
	goto ay
jB:
	m.StepsLeft = b - 1
	zj = Fn8833(m, e8)
	a = m.M
	b = m.StepsLeft
	zk = m.G1
	if zk == 1 {
		goto jE
	}
	mu = zj
	goto jC
jD:
	m.G0 = e7 + 16
	mw = hd
	goto az
el:
	zx = base.B2i32(ax == 0)
	if ax == 0 {
		hf = zx
		goto w
	}
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(ax+72))))
	if mx != 0 {
		hf = mx
		goto w
	}
	he = int32(*(*uint8)(unsafe.Add(a, uint32(ax+73))))
	if he != 0 {
		hf = he
		goto w
	}
	hh = he
	e9 = g + 16
	goto I
w:
	hg = hf
	goto em
en:
	m.StepsLeft = b - 1
	zz = Fn3361(m, g, ax)
	a = m.M
	b = m.StepsLeft
	zA = m.G1
	if zA == 1 {
		i = g
		j = c
		k = ax
		l = hg
		n = aa
		o = ap
		p = H
		q = A
		r = L
		s = B
		t = h
		u = E
		v = C
		w = f
		x = D
		y = d
		z = 31
		goto a
	}
	my = zz
	goto eo
ep:
	hi = e9 + 78
	zC = int32(*(*uint8)(unsafe.Add(a, uint32(hi))))
	mz = zC | 8
	*(*uint8)(unsafe.Add(a, uint32(hi))) = uint8(mz)
	hj = hi
	hk = mz
	goto eq
er:
	m.StepsLeft = b - 1
	zE = Fn3066(m, L, aa)
	a = m.M
	b = m.StepsLeft
	zF = m.G1
	if zF == 1 {
		i = g
		j = c
		k = hj
		l = hk
		n = aa
		o = ap
		p = H
		q = A
		r = L
		s = B
		t = h
		u = E
		v = C
		w = f
		x = D
		y = d
		z = 32
		goto a
	}
	mA = zE
	goto es
et:
	zH = *(*int32)(unsafe.Add(a, uint32(c)))
	mB = base.B2i32(zH&31 != 28)
	if mB == 0 {
		goto jG
	}
	mC = c
jH:
	cF = mC
	hl = mB
	goto eu
jG:
	zI = *(*int32)(unsafe.Add(a, uint32(c+4)))
	mC = zI
	goto jH
ev:
	switch cF {
	case 0, 10:
		goto J
	default:
	}
	goto ew
ex:
	m.StepsLeft = b - 1
	Fn3367(m, cF, g)
	a = m.M
	b = m.StepsLeft
	zL = m.G1
	if zL == 1 {
		i = g
		j = c
		k = cF
		l = V
		n = hl
		o = S
		p = H
		q = A
		r = Q
		s = B
		t = h
		u = E
		v = C
		w = f
		x = D
		y = d
		z = 33
		goto a
	}
	goto J
ey:
	mD = *(*int32)(unsafe.Add(a, uint32(K)))
	fa = mD
	bw = base.B2i32(mD&31 != 3)
	goto ez
eA:
	if bw != 0 {
		hx = fa
		cK = V
		fq = bw
		bB = S
		ay = H
		goto L
	}
	hm = f | base.B2i32(fa&8192 == 0)
	if hm != 0 {
		hx = hm
		cK = V
		fq = bw
		bB = S
		ay = H
		goto L
	}
	hn = hm
	goto eB
eC:
	mE = 0
	zP = m.G1
	if zP == 2 {
		goto jI
	}
	fb = K
	mG = mE
jJ:
	zW = m.G1
	if zW == 2 {
		goto jK
	}
	ho = mE
jL:
	z3 = m.G1
	if z3 == 0 {
		goto jM
	}
	cG = mG
jN:
	z5 = m.G1
	if cG != 0 {
		goto jO
	}
	mH = 1
jP:
	if mH != 0 {
		goto jQ
	}
	hq = cG
jR:
	Aa = m.G1
	if base.B2i32(Aa == 0)|base.B2i32(ho == 1) != 0 {
		goto jS
	}
	mK = fb
jT:
	Ad = m.G1
	if Ad == 0 {
		goto jU
	}
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	An = m.G1
	if An == 1 {
		i = g
		j = c
		k = hn
		l = V
		n = bw
		o = S
		p = H
		q = A
		r = Q
		s = B
		t = h
		u = E
		v = C
		w = f
		x = D
		y = d
		z = 34
		goto a
	}
	bx = mO
	goto eD
jI:
	zQ = m.G2
	zR = m.G2
	zS = *(*int32)(unsafe.Add(a, uint32(zR)))
	*(*int32)(unsafe.Add(a, uint32(zQ))) = zS - 8
	zT = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(zT)))
	zU = *(*int32)(unsafe.Add(a, uint32(mF)))
	zV = *(*int32)(unsafe.Add(a, uint32(mF)+4))
	fb = zU
	mG = zV
	goto jJ
aB:
	Ae = m.G2
	Af = *(*int32)(unsafe.Add(a, uint32(Ae)))
	*(*int32)(unsafe.Add(a, uint32(Af))) = mM
	Ag = m.G2
	Ah = m.G2
	Ai = *(*int32)(unsafe.Add(a, uint32(Ah)))
	*(*int32)(unsafe.Add(a, uint32(Ag))) = Ai + 4
	Aj = m.G2
	mN = *(*int32)(unsafe.Add(a, uint32(Aj)))
	*(*int32)(unsafe.Add(a, uint32(mN))) = fb
	*(*int32)(unsafe.Add(a, uint32(mN)+4)) = mL
	Ak = m.G2
	Al = m.G2
	Am = *(*int32)(unsafe.Add(a, uint32(Al)))
	*(*int32)(unsafe.Add(a, uint32(Ak))) = Am + 8
	mO = 0
	goto aA
jK:
	zX = m.G2
	zY = m.G2
	zZ = *(*int32)(unsafe.Add(a, uint32(zY)))
	*(*int32)(unsafe.Add(a, uint32(zX))) = zZ - 4
	z0 = m.G2
	z1 = *(*int32)(unsafe.Add(a, uint32(z0)))
	z2 = *(*int32)(unsafe.Add(a, uint32(z1)))
	ho = z2
	goto jL
jM:
	z4 = *(*int32)(unsafe.Add(a, _consts[66]))
	cG = z4
	goto jN
jO:
	mH = z5
	goto jP
jQ:
	z6 = m.G1
	mI = 0
	if base.B2i32(z6 == mI)|base.B2i32(ho == mI) != 0 {
		goto jV
	}
	hp = cG
jW:
	z9 = m.G1
	if z9 == 0 {
		goto jX
	}
jY:
	hq = hp
	goto jR
jV:
	m.StepsLeft = b - 1
	z7 = Fn7908(m, 16911756, 17)
	a = m.M
	b = m.StepsLeft
	z8 = m.G1
	if z8 == 1 {
		mL = cG
		mM = 0
		goto aB
	}
	hp = z7
	goto jW
jX:
	*(*int32)(unsafe.Add(a, _consts[66])) = hp
	goto jY
jS:
	m.StepsLeft = b - 1
	Ab = Fn8456(m, fb, hq)
	a = m.M
	b = m.StepsLeft
	mJ = 1
	Ac = m.G1
	if Ac == mJ {
		mL = hq
		mM = mJ
		goto aB
	}
	mK = Ab
	goto jT
jU:
	mO = mK
	goto aA
eE:
	Ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	fc = base.B2i32(Ap&1 == 0)
	goto eF
eG:
	if fc == 0 {
		goto jZ
	}
	mP = fc
	mQ = H
j0:
	hw = mP
	fn = S
	fo = mQ
	cJ = c + 16
	goto K
j1:
	ht = hs
	by = hr
	goto eH
jZ:
	hr = c + 96
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	if hs != 0 {
		goto j1
	}
	mP = hs
	mQ = hr
	goto j0
eI:
	hu = 0
	As = m.G1
	if As == 2 {
		goto j2
	}
	mS = hu
	mT = hu
j3:
	Az = m.G1
	if Az == 2 {
		goto j4
	}
	mU = hu
j5:
	AG = m.G1
	if AG == 0 {
		goto j6
	}
	fd = mS
	fe = mT
j7:
	AJ = m.G1
	if AJ == 0 {
		goto j8
	}
	ff = fd
j9:
	AL = m.G1
	mX = 0
	if base.B2i32(AL == mX)|base.B2i32(mU == mX) != 0 {
		goto ka
	}
	mY = ff
kb:
	hv = mY
aC:
	AO = m.G1
	if AO == 0 {
		goto kc
	}
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	AY = m.G1
	if AY == 1 {
		i = g
		j = c
		k = bx
		l = V
		n = ht
		o = S
		p = by
		q = A
		r = Q
		s = B
		t = h
		u = E
		v = C
		w = f
		x = D
		y = d
		z = 35
		goto a
	}
	aq = m0
	goto eJ
j2:
	At = m.G2
	Au = m.G2
	Av = *(*int32)(unsafe.Add(a, uint32(Au)))
	*(*int32)(unsafe.Add(a, uint32(At))) = Av - 8
	Aw = m.G2
	mR = *(*int32)(unsafe.Add(a, uint32(Aw)))
	Ax = *(*int32)(unsafe.Add(a, uint32(mR)))
	Ay = *(*int32)(unsafe.Add(a, uint32(mR)+4))
	mS = Ax
	mT = Ay
	goto j3
kd:
	AP = m.G2
	AQ = *(*int32)(unsafe.Add(a, uint32(AP)))
	*(*int32)(unsafe.Add(a, uint32(AQ))) = 0
	AR = m.G2
	AS = m.G2
	AT = *(*int32)(unsafe.Add(a, uint32(AS)))
	*(*int32)(unsafe.Add(a, uint32(AR))) = AT + 4
	AU = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(AU)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = ff
	*(*int32)(unsafe.Add(a, uint32(mZ)+4)) = fe
	AV = m.G2
	AW = m.G2
	AX = *(*int32)(unsafe.Add(a, uint32(AW)))
	*(*int32)(unsafe.Add(a, uint32(AV))) = AX + 8
	m0 = 0
	goto aD
j4:
	AA = m.G2
	AB = m.G2
	AC = *(*int32)(unsafe.Add(a, uint32(AB)))
	*(*int32)(unsafe.Add(a, uint32(AA))) = AC - 4
	AD = m.G2
	AE = *(*int32)(unsafe.Add(a, uint32(AD)))
	AF = *(*int32)(unsafe.Add(a, uint32(AE)))
	mU = AF
	goto j5
j6:
	AH = m.G0
	mV = AH - 16
	m.G0 = mV
	AI = *(*int32)(unsafe.Add(a, _consts[63]))
	fd = AI
	fe = mV
	goto j7
j8:
	if fd == 0 {
		goto ke
	}
	AK = *(*int32)(unsafe.Add(a, _consts[64]))
	if AK == 0 {
		hv = fd
		goto aC
	}
	mW = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(fe)+12)) = mW
	ff = mW
	goto j9
ke:
	hv = 18715472
	goto aC
ka:
	m.StepsLeft = b - 1
	AM = Fn8833(m, ff)
	a = m.M
	b = m.StepsLeft
	AN = m.G1
	if AN == 1 {
		goto kd
	}
	mY = AM
	goto kb
kc:
	m.G0 = fe + 16
	m0 = hv
	goto aD
eK:
	if aq == 0 {
		goto aE
	}
	A0 = int32(*(*uint8)(unsafe.Add(a, uint32(aq+72))))
	if A0 != 0 {
		goto aE
	}
	A1 = int32(*(*uint8)(unsafe.Add(a, uint32(aq+73))))
	if A1 == 0 {
		hw = aq
		fn = S
		fo = by
		cJ = c + 16
		goto K
	}
aE:
	A2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	m1 = 0
	bz = m1
	fg = base.B2i32(A2&1 == m1)
	goto eL
eM:
	if fg != 0 {
		bA = bz
		fk = aq
		fl = fg
		fm = by
		goto o
	}
	fh = *(*int32)(unsafe.Add(a, uint32(by)))
	A4 = base.B2i32(fh == 0)
	if fh == 0 {
		bA = bz
		fk = aq
		fl = A4
		fm = fh
		goto o
	}
	A5 = *(*int32)(unsafe.Add(a, uint32(aq)))
	fi = A5
	cH = F + 4
	cI = fh
	goto eN
eO:
	m.StepsLeft = b - 1
	A7 = Fn7433(m, cI, fi, cH)
	a = m.M
	b = m.StepsLeft
	A8 = m.G1
	if A8 == 1 {
		i = g
		j = c
		k = bx
		l = bz
		n = fi
		o = cH
		p = cI
		q = A
		r = Q
		s = B
		t = h
		u = E
		v = C
		w = f
		x = D
		y = d
		z = 36
		goto a
	}
	fj = A7
	goto eP
eQ:
	m2 = base.B2i32(fj == 0)
	if fj == 0 {
		bA = bz
		fk = m2
		fl = cH
		fm = cI
		goto o
	}
	Ba = *(*int32)(unsafe.Add(a, uint32(F)+4))
	m3 = Ba
	m4 = m2
	goto eR
eS:
	m7 = fk
	m8 = bA
	goto eV
eT:
	m6 = bA
	goto eU
eW:
	Bd = *(*int32)(unsafe.Add(a, uint32(cJ+16)))
	fp = Bd
	goto eX
eY:
	m.StepsLeft = b - 1
	Fn7947(m, fp, 1803, bx)
	a = m.M
	b = m.StepsLeft
	Bf = m.G1
	if Bf == 1 {
		i = g
		j = c
		k = bx
		l = cJ
		n = fp
		o = fn
		p = fo
		q = A
		r = Q
		s = B
		t = h
		u = E
		v = C
		w = f
		x = D
		y = d
		z = 37
		goto a
	}
	goto eZ
e0:
	Bh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	hy = base.B2i32(Bh&1 == 0)
	goto e1
e2:
	if hy == 0 {
		goto kf
	}
	na = fq
kg:
	bF = cK
	hD = na
	bG = bB
	fB = c + 16
	goto M
kh:
	hA = m9
	bC = hz
	goto e3
kf:
	hz = c + 96
	m9 = *(*int32)(unsafe.Add(a, uint32(hz)))
	if m9 != 0 {
		goto kh
	}
	na = hz
	goto kg
e4:
	hB = 0
	Bk = m.G1
	if Bk == 2 {
		goto ki
	}
	nc = hB
	nd = hB
kj:
	Br = m.G1
	if Br == 2 {
		goto kk
	}
	ne = hB
kl:
	By = m.G1
	if By == 0 {
		goto km
	}
	fr = nc
	fs = nd
kn:
	BB = m.G1
	if BB == 0 {
		goto ko
	}
	ft = fr
kp:
	BD = m.G1
	nh = 0
	if base.B2i32(BD == nh)|base.B2i32(ne == nh) != 0 {
		goto kq
	}
	ni = ft
kr:
	hC = ni
aF:
	BG = m.G1
	if BG == 0 {
		goto ks
	}
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	BQ = m.G1
	if BQ == 1 {
		i = g
		j = c
		k = hA
		l = cK
		n = bC
		o = bB
		p = ay
		q = A
		r = Q
		s = B
		t = h
		u = E
		v = C
		w = f
		x = D
		y = d
		z = 38
		goto a
	}
	ar = nk
	goto e5
ki:
	Bl = m.G2
	Bm = m.G2
	Bn = *(*int32)(unsafe.Add(a, uint32(Bm)))
	*(*int32)(unsafe.Add(a, uint32(Bl))) = Bn - 8
	Bo = m.G2
	nb = *(*int32)(unsafe.Add(a, uint32(Bo)))
	Bp = *(*int32)(unsafe.Add(a, uint32(nb)))
	Bq = *(*int32)(unsafe.Add(a, uint32(nb)+4))
	nc = Bp
	nd = Bq
	goto kj
kt:
	BH = m.G2
	BI = *(*int32)(unsafe.Add(a, uint32(BH)))
	*(*int32)(unsafe.Add(a, uint32(BI))) = 0
	BJ = m.G2
	BK = m.G2
	BL = *(*int32)(unsafe.Add(a, uint32(BK)))
	*(*int32)(unsafe.Add(a, uint32(BJ))) = BL + 4
	BM = m.G2
	nj = *(*int32)(unsafe.Add(a, uint32(BM)))
	*(*int32)(unsafe.Add(a, uint32(nj))) = ft
	*(*int32)(unsafe.Add(a, uint32(nj)+4)) = fs
	BN = m.G2
	BO = m.G2
	BP = *(*int32)(unsafe.Add(a, uint32(BO)))
	*(*int32)(unsafe.Add(a, uint32(BN))) = BP + 8
	nk = 0
	goto aG
kk:
	Bs = m.G2
	Bt = m.G2
	Bu = *(*int32)(unsafe.Add(a, uint32(Bt)))
	*(*int32)(unsafe.Add(a, uint32(Bs))) = Bu - 4
	Bv = m.G2
	Bw = *(*int32)(unsafe.Add(a, uint32(Bv)))
	Bx = *(*int32)(unsafe.Add(a, uint32(Bw)))
	ne = Bx
	goto kl
km:
	Bz = m.G0
	nf = Bz - 16
	m.G0 = nf
	BA = *(*int32)(unsafe.Add(a, _consts[63]))
	fr = BA
	fs = nf
	goto kn
ko:
	if fr == 0 {
		goto ku
	}
	BC = *(*int32)(unsafe.Add(a, _consts[64]))
	if BC == 0 {
		hC = fr
		goto aF
	}
	ng = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(fs)+12)) = ng
	ft = ng
	goto kp
ku:
	hC = 18715472
	goto aF
kq:
	m.StepsLeft = b - 1
	BE = Fn8833(m, ft)
	a = m.M
	b = m.StepsLeft
	BF = m.G1
	if BF == 1 {
		goto kt
	}
	ni = BE
	goto kr
ks:
	m.G0 = fs + 16
	nk = hC
	goto aG
e6:
	if ar == 0 {
		goto aH
	}
	BS = int32(*(*uint8)(unsafe.Add(a, uint32(ar+72))))
	if BS != 0 {
		goto aH
	}
	BT = int32(*(*uint8)(unsafe.Add(a, uint32(ar+73))))
	if BT == 0 {
		bF = ar
		hD = bC
		bG = bB
		fB = c + 16
		goto M
	}
aH:
	BU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	nl = 0
	bD = nl
	fu = base.B2i32(BU&1 == nl)
	goto e7
e8:
	if fu != 0 {
		bE = bD
		fy = ar
		fz = bC
		fA = fu
		goto p
	}
	fv = *(*int32)(unsafe.Add(a, uint32(bC)))
	BW = base.B2i32(fv == 0)
	if fv == 0 {
		bE = bD
		fy = ar
		fz = fv
		fA = BW
		goto p
	}
	BX = *(*int32)(unsafe.Add(a, uint32(ar)))
	cL = BX
	fw = fv
	cM = F + 4
	goto e9
fa:
	m.StepsLeft = b - 1
	BZ = Fn7433(m, fw, cL, cM)
	a = m.M
	b = m.StepsLeft
	B0 = m.G1
	if B0 == 1 {
		i = g
		j = c
		k = bD
		l = cL
		n = fw
		o = cM
		p = ay
		q = A
		r = Q
		s = B
		t = h
		u = E
		v = C
		w = f
		x = D
		y = d
		z = 39
		goto a
	}
	fx = BZ
	goto fb
fc:
	nm = base.B2i32(fx == 0)
	if fx == 0 {
		bE = bD
		fy = cL
		fz = nm
		fA = cM
		goto p
	}
	B2 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	nn = B2
	no = nm
	goto fd
fe:
	nr = fz
	ns = bE
	goto fh
ff:
	nq = bE
	goto fg
fi:
	bH = *(*int32)(unsafe.Add(a, uint32(fB+20)))
	B5 = base.B2i32(bH == 0)
	if bH == 0 {
		bI = g
		fD = bH
		bJ = bF
		cN = B5
		aH = bG
		bK = ay
		bL = A
		bM = Q
		bN = B
		aI = E
		bO = C
		bP = D
		goto q
	}
	nt = *(*int32)(unsafe.Add(a, uint32(bH+4)))
	nu = base.B2i32(nt == 0)
	if nt == 0 {
		bI = g
		fD = bH
		bJ = bF
		cN = nu
		aH = bG
		bK = ay
		bL = A
		bM = Q
		bN = B
		aI = E
		bO = C
		bP = D
		goto q
	}
	fC = bH
	hE = nu
	goto fj
fk:
	m.StepsLeft = b - 1
	Fn7947(m, fC, 1804, 0)
	a = m.M
	b = m.StepsLeft
	B7 = m.G1
	if B7 == 1 {
		i = g
		j = c
		k = fC
		l = bF
		n = hE
		o = bG
		p = ay
		q = A
		r = Q
		s = B
		t = h
		u = E
		v = C
		w = f
		x = D
		y = d
		z = 40
		goto a
	}
	goto fl
fm:
	B9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	hF = base.B2i32(B9&1 == 0)
	goto fn
fo:
	if hF == 0 {
		goto kv
	}
	nw = cN
kw:
	hK = bJ
	hL = nw
	hM = aH
	fO = c + 16
	goto N
kx:
	hH = nv
	bQ = hG
	goto fp
kv:
	hG = c + 96
	nv = *(*int32)(unsafe.Add(a, uint32(hG)))
	if nv != 0 {
		goto kx
	}
	nw = hG
	goto kw
fq:
	hI = 0
	Cc = m.G1
	if Cc == 2 {
		goto ky
	}
	ny = hI
	nz = hI
kz:
	Cj = m.G1
	if Cj == 2 {
		goto kA
	}
	nA = hI
kB:
	Cq = m.G1
	if Cq == 0 {
		goto kC
	}
	fE = ny
	fF = nz
kD:
	Ct = m.G1
	if Ct == 0 {
		goto kE
	}
	fG = fE
kF:
	Cv = m.G1
	nD = 0
	if base.B2i32(Cv == nD)|base.B2i32(nA == nD) != 0 {
		goto kG
	}
	nE = fG
kH:
	hJ = nE
aI:
	Cy = m.G1
	if Cy == 0 {
		goto kI
	}
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	CI = m.G1
	if CI == 1 {
		i = bI
		j = c
		k = hH
		l = bJ
		n = bQ
		o = aH
		p = bK
		q = bL
		r = bM
		s = bN
		t = h
		u = aI
		v = bO
		w = f
		x = bP
		y = d
		z = 41
		goto a
	}
	as = nG
	goto fr
ky:
	Cd = m.G2
	Ce = m.G2
	Cf = *(*int32)(unsafe.Add(a, uint32(Ce)))
	*(*int32)(unsafe.Add(a, uint32(Cd))) = Cf - 8
	Cg = m.G2
	nx = *(*int32)(unsafe.Add(a, uint32(Cg)))
	Ch = *(*int32)(unsafe.Add(a, uint32(nx)))
	Ci = *(*int32)(unsafe.Add(a, uint32(nx)+4))
	ny = Ch
	nz = Ci
	goto kz
kJ:
	Cz = m.G2
	CA = *(*int32)(unsafe.Add(a, uint32(Cz)))
	*(*int32)(unsafe.Add(a, uint32(CA))) = 0
	CB = m.G2
	CC = m.G2
	CD = *(*int32)(unsafe.Add(a, uint32(CC)))
	*(*int32)(unsafe.Add(a, uint32(CB))) = CD + 4
	CE = m.G2
	nF = *(*int32)(unsafe.Add(a, uint32(CE)))
	*(*int32)(unsafe.Add(a, uint32(nF))) = fG
	*(*int32)(unsafe.Add(a, uint32(nF)+4)) = fF
	CF = m.G2
	CG = m.G2
	CH = *(*int32)(unsafe.Add(a, uint32(CG)))
	*(*int32)(unsafe.Add(a, uint32(CF))) = CH + 8
	nG = 0
	goto aJ
kA:
	Ck = m.G2
	Cl = m.G2
	Cm = *(*int32)(unsafe.Add(a, uint32(Cl)))
	*(*int32)(unsafe.Add(a, uint32(Ck))) = Cm - 4
	Cn = m.G2
	Co = *(*int32)(unsafe.Add(a, uint32(Cn)))
	Cp = *(*int32)(unsafe.Add(a, uint32(Co)))
	nA = Cp
	goto kB
kC:
	Cr = m.G0
	nB = Cr - 16
	m.G0 = nB
	Cs = *(*int32)(unsafe.Add(a, _consts[63]))
	fE = Cs
	fF = nB
	goto kD
kE:
	if fE == 0 {
		goto kK
	}
	Cu = *(*int32)(unsafe.Add(a, _consts[64]))
	if Cu == 0 {
		hJ = fE
		goto aI
	}
	nC = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(fF)+12)) = nC
	fG = nC
	goto kF
kK:
	hJ = 18715472
	goto aI
kG:
	m.StepsLeft = b - 1
	Cw = Fn8833(m, fG)
	a = m.M
	b = m.StepsLeft
	Cx = m.G1
	if Cx == 1 {
		goto kJ
	}
	nE = Cw
	goto kH
kI:
	m.G0 = fF + 16
	nG = hJ
	goto aJ
fs:
	if as == 0 {
		goto aK
	}
	CK = int32(*(*uint8)(unsafe.Add(a, uint32(as+72))))
	if CK != 0 {
		goto aK
	}
	CL = int32(*(*uint8)(unsafe.Add(a, uint32(as+73))))
	if CL == 0 {
		hK = as
		hL = bQ
		hM = aH
		fO = c + 16
		goto N
	}
aK:
	CM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	nH = 0
	bR = nH
	fH = base.B2i32(CM&1 == nH)
	goto ft
fu:
	if fH != 0 {
		bS = bR
		fL = as
		fM = bQ
		fN = fH
		goto r
	}
	fI = *(*int32)(unsafe.Add(a, uint32(bQ)))
	CO = base.B2i32(fI == 0)
	if fI == 0 {
		bS = bR
		fL = as
		fM = fI
		fN = CO
		goto r
	}
	CP = *(*int32)(unsafe.Add(a, uint32(as)))
	cO = CP
	fJ = fI
	cP = F + 4
	goto fv
fw:
	m.StepsLeft = b - 1
	CR = Fn7433(m, fJ, cO, cP)
	a = m.M
	b = m.StepsLeft
	CS = m.G1
	if CS == 1 {
		i = bI
		j = c
		k = bR
		l = cO
		n = fJ
		o = cP
		p = bK
		q = bL
		r = bM
		s = bN
		t = h
		u = aI
		v = bO
		w = f
		x = bP
		y = d
		z = 42
		goto a
	}
	fK = CR
	goto fx
fy:
	nI = base.B2i32(fK == 0)
	if fK == 0 {
		bS = bR
		fL = cO
		fM = nI
		fN = cP
		goto r
	}
	CU = *(*int32)(unsafe.Add(a, uint32(F)+4))
	nJ = CU
	nK = nI
	goto fz
fA:
	nL = bS
	goto fB
fC:
	nM = bS
	goto fD
fE:
	nN = *(*int32)(unsafe.Add(a, uint32(fO+4)))
	if nN != 0 {
		G = bI
		c = nN
		il = fO
		c6 = hK
		fY = hL
		aM = hM
		aN = bK
		aO = bL
		I = bM
		aP = bN
		P = aI
		aQ = bO
		aR = bP
		goto bg
	}
	goto fF
fG:
	m.G0 = F + 16
	m.StepsLeft = b
	return hN
}
func Fn4562(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, iY, iZ, i0, i1, i2, O, i3, i4, i5, i6, i7, i8, i9, ja, jb int32
	var jc, B, gm, gn, gp, gq, gr, gs, gt, d4, d5, jd, je, jf, jg, jh int32
	var ji, jj, q, jk, jl, ad, d6, gu, d7, gv, gw, jm, aT, gx, jn, bB int32
	var d8, jo, jp, gy, jq, jr, js, jt, gz, ju, gA, jv, bC, d9, gB, jw int32
	var ea, gC, jx, gD, gE, y, D, c, al, bD, F, G, jy, gF, ae, gG int32
	var gH, gI, aU, U, ax, ay, eb, gJ, gK, bE, bF, jz, ec, ed, gL, ee int32
	var ef, jA, eg, eh, gM, ei, ej, ek, el, em, en, eo, jB, gN, jC, jD int32
	var jE, jF, jG, bG, jH, jI, jJ, jK, bH, gO, gP, gQ, jL, jM, jN, jO int32
	var jP, jQ, jR, ep, jS, jT, bI, gR, jU, jV, bJ, bK, eq, jW, gS, jX int32
	var jY, gT, jZ, j0, gU, er, es, j1, gV, j2, gW, j3, j4, gX, gY, gZ int32
	var j5, j6, j7, j8, j9, ka, bL, kb, kc, kd, ke, kf, kg, g0, H, az int32
	var E, r, p, kh, aA, ki, kj, g1, kk, kl, km, bM, kn, ko, kp, t int32
	var kq, g2, am, bN, kr, g3, ks, V, kt, g4, ku, kv, kw, kx, ky, kz int32
	var bO, bP, kA, kB, kC, v, w, x, kD, g5, z, u, kE, kF, kG, bQ int32
	var bR, kH, kI, et, bS, kJ, kK, bT, kL, kM, g6, kN, bU, bV, kO, kP int32
	var g7, bW, kQ, bX, kR, kS, kT, eu, kU, kV, bY, bZ, kW, kX, kY, aB int32
	var g8, b0, kZ, b1, k0, k1, k2, ev, k3, k4, b2, b3, k5, k6, k7, b4 int32
	var g9, b5, k8, b6, k9, ha, af, b7, la, hb, hc, lb, b8, lc, ld, le int32
	var b9, lf, ca, lg, lh, li, aV, hd, lj, lk, ll, cb, he, lm, ln, lo int32
	var hf, hg, an, hh, aW, hi, aC, hj, aD, aX, aE, lp, hk, ag, cc, lq int32
	var hl, lr, W, ls, hm, lt, lu, lv, lw, lx, ly, cd, ce, lz, lA, lB int32
	var aY, aZ, a0, lC, hn, ew, ho, hp, lD, cf, hq, ex, ey, ez, eA, eB int32
	var eC, lE, cg, lF, eD, lG, lH, lI, lJ, lK, a1, lL, lM, lN, lO, lP int32
	var hr, ao, aF, eE, ch, lQ, lR, lS, lT, lU, lV, lW, ci, lX, lY, hs int32
	var cj, lZ, ht, l1, l2, hu, l3, hv, eF, aG, l4, hw, l5, ap, a2, l6 int32
	var l7, ck, l8, hx, l9, ma, hy, mb, mc, md, eG, eH, me, mf, mg, eI int32
	var eJ, eK, eL, eM, eN, mh, mi, mj, mk, ml, mm, a3, mn, mo, mp, mq int32
	var mr, eO, hz, eP, eQ, eR, eS, eT, eU, ms, mt, cl, cm, mu, mv, mw int32
	var eV, hA, cn, co, cp, a4, cq, cr, mx, hB, hC, my, aH, cs, mz, ct int32
	var mA, mB, mC, hD, mD, cu, mE, mF, mG, aq, hE, hF, hG, cv, cw, cx int32
	var cy, mH, hH, mI, mJ, hI, mK, cz, X, a5, mL, mM, mN, mO, hJ, mP int32
	var mQ, cA, cB, mR, eW, mS, mT, mU, hK, a6, hL, ar, hM, eX, hN, a7 int32
	var aI, mV, hO, aJ, as, cC, mW, eY, mX, cD, Y, mY, hP, mZ, m0, m1 int32
	var m2, m3, m4, cE, cF, m5, m6, m7, a8, cG, a9, m8, hQ, cH, hR, hS int32
	var hT, hU, m9, hV, aK, eZ, e0, e1, e2, e3, na, nb, e4, nc, nd, ne int32
	var ah, e5, hW, e6, e7, hX, e8, e9, nf, fa, hY, ng, fb, cI, cJ, nh int32
	var ni, fc, nj, nk, nl, hZ, h0, at, h1, ba, aL, h2, h3, aM, bb, aN int32
	var nm, h4, ai, cK, nn, h5, no, Z, np, h6, nq, nr, ns, nt, nu, nv int32
	var cL, cM, nw, nx, ny, bc, bd, be, nz, h7, fd, h8, h9, nA, fe, ff int32
	var fg, fh, fi, fj, fk, fl, nB, nC, cN, cO, nD, nE, nF, fm, ia, ib int32
	var I, J, K, L, N, nG, ic, id, nH, A, cP, cQ, nI, nJ, nK, nL int32
	var nM, cR, cS, nN, nO, nP, nQ, nR, cT, cU, nS, nT, nU, nV, nW, cV int32
	var cW, nX, nY, nZ, n0, n1, cX, cY, n2, n3, n4, n5, n6, cZ, c0, n7 int32
	var n8, n9, oa, ob, c1, c2, oc, od, oe, of, og, c3, bf, oh, oi, oj int32
	var ok, ol, c4, c5, om, on, oo, fn, ie, fo, fp, fq, fr, fs, ft, op int32
	var oq, c6, c7, or, os, ot, bg, ig, ih, aj, c8, c9, da, db, dc, dd int32
	var de, ou, ov, df, bh, ow, ox, oy, ii, dg, dh, oz, oA, oB, bi, ij int32
	var ik, au, di, dj, dk, dl, dm, dn, do, oC, oD, dp, bj, oE, oF, oG int32
	var oH, dq, dr, oI, oJ, oK, bk, il, im, av, ds, dt, du, dv, dw, dx int32
	var dy, oL, oM, dz, bl, oN, oO, oP, oQ, dA, dB, oR, oS, oT, P, fu int32
	var fv, Q, aO, fw, dC, dD, dE, dF, dG, oU, oV, oW, oX, oY, oZ, o0 int32
	var o1, dH, o2, o3, o4, o5, o6, o7, o8, fx, o9, in, pa, pb, aP, pc int32
	var pd, pe, io, pf, ip, pg, iq, ir, ph, pi, pj, pk, pl, is, pm, pn int32
	var po, pp, pq, fy, pr, dI, ps, pt, pu, it, fz, dJ, pv, pw, px, bm int32
	var aw, aQ, bn, iu, iv, aR, aS, py, iw, dK, ak, pz, ix, pA, aa, pB int32
	var iy, pC, pD, pE, pF, pG, pH, dL, dM, pI, pJ, pK, bo, bp, bq, pL int32
	var iz, fA, iA, iB, iC, fB, fC, fD, fE, fF, fG, fH, pM, pN, dN, dO int32
	var pO, pP, pQ, fI, fJ, fK, br, fL, fM, fN, fO, fP, fQ, fR, pR, dP int32
	var pS, pT, pU, fS, fT, fU, bs, fV, fW, fX, fY, fZ, f0, f1, pV, dQ int32
	var pW, pX, pY, f2, f3, f4, bt, f5, f6, f7, f8, f9, ga, gb, pZ, dR int32
	var p0, p1, p2, bu, iD, bv, ab, dS, dT, dU, dV, dW, dX, dY, p3, p4 int32
	var dZ, p5, d0, p6, p7, p8, p9, qa, bw, qb, qc, qd, qe, qf, bx, R int32
	var iE, iF, iG, qg, qh, qi, qj, qk, ql, qm, iH, qn, qo, by, gc, qp int32
	var qq, d1, iI, qr, iJ, gd, ac, ge, gf, qs, iK, qt, qu, gg, qv, bz int32
	var iL, gh, qw, qx, iM, S, qy, qz, qA, qB, qC, qD, qE, bA, qF, qG int32
	var qH, iN, qI, d2, qJ, gi, gj, qK, qL, qM, gk, iO, iP, d3, iQ, iR int32
	var iS, iT, iU, iV, iW, qN, gl, qO, qP, s, qQ, d, e, f, g, h int32
	var i, j, k, l, n, o, qR, qS, qT, qU, qV, qW, T, qX, qY, qZ int32
	var iX int64
	C = 0
	iY = m.G1
	if iY == 2 {
		goto y
	}
	B = l0
	gm = C
	gn = C
	gp = C
	gq = C
	gr = C
	gs = C
	gt = C
	d4 = C
	d5 = C
z:
	jd = m.G1
	if jd == 2 {
		goto A
	}
	q = C
B:
	jk = m.G1
	if jk == 0 {
		goto C
	}
	y = gm
	D = gn
	c = gp
	al = gq
	bD = gr
	F = gs
	G = gt
D:
	jy = m.G1
	if jy == 0 {
		goto E
	}
	el = al
	em = bD
	en = d4
	eo = d5
F:
	jB = m.G1
	gN = 0
	if base.B2i32(jB == gN)|base.B2i32(q == gN) != 0 {
		goto G
	}
H:
	kf = m.G1
	if kf == 0 {
		goto I
	}
	g0 = D
J:
	H = g0
	az = el
	E = em
	r = en
	p = eo
d:
	kh = m.G1
	if kh != 0 {
		goto K
	}
	aA = H&31 - 4
L:
	ki = m.G1
	if ki == 0 {
		goto M
	}
N:
	kj = m.G1
	if base.B2i32(kj == 0)|base.B2i32(q == 1) != 0 {
		goto O
	}
P:
	kl = m.G1
	if kl == 0 {
		goto Q
	}
R:
	km = m.G1
	if km == 0 {
		goto S
	}
	bM = B
T:
	kn = m.G1
	if base.B2i32(kn == 0)|base.B2i32(q == 2) != 0 {
		goto U
	}
V:
	kp = m.G1
	if kp == 0 {
		goto W
	}
	t = bM
X:
	kq = m.G1
	if kq == 0 {
		goto Y
	}
	am = H
	bN = aA
Z:
	kr = m.G1
	if kr == 0 {
		goto aa
	}
	V = bN
ab:
	kt = m.G1
	if V != 0 {
		goto ac
	}
	g4 = 1
ad:
	if g4 != 0 {
		goto ae
	}
af:
	kx = m.G1
	if kx == 0 {
		goto ag
	}
	bO = E
	bP = G
ah:
	kA = m.G1
	if base.B2i32(kA == 0)|base.B2i32(q == 4) != 0 {
		goto ai
	}
aj:
	kC = m.G1
	if kC == 0 {
		goto ak
	}
al:
	v = V
	w = bO
	x = bP
h:
	kD = m.G1
	if kD == 0 {
		goto am
	}
	z = am
	u = F
an:
	kE = m.G1
	if kE == 0 {
		goto ao
	}
	bQ = y
	bR = z
ap:
	kH = m.G1
	if base.B2i32(kH == 0)|base.B2i32(q == 5) != 0 {
		goto aq
	}
ar:
	et = bQ
	bS = bR
r:
	kJ = m.G1
	if kJ == 0 {
		goto as
	}
	bT = et
at:
	kL = m.G1
	if kL == 0 {
		goto au
	}
	bU = bT
	bV = bS
av:
	kO = m.G1
	if base.B2i32(kO == 0)|base.B2i32(q == 6) != 0 {
		goto aw
	}
ax:
	g7 = bU
	bW = bV
ay:
	kQ = m.G1
	if kQ != 0 {
		goto az
	}
	bX = c + 88
aA:
	kR = m.G1
	if base.B2i32(kR == 0)|base.B2i32(q == 7) != 0 {
		goto aB
	}
aC:
	kT = m.G1
	if kT == 0 {
		goto aD
	}
	bY = t
	bZ = bX
aE:
	kW = m.G1
	if base.B2i32(kW == 0)|base.B2i32(q == 8) != 0 {
		goto aF
	}
aG:
	kY = m.G1
	if kY == 0 {
		s = c
		goto b
	}
	aB = bY
	g8 = bZ
	b0 = bW
aH:
	kZ = m.G1
	if kZ == 0 {
		goto aI
	}
	b1 = g8
aJ:
	k0 = m.G1
	if base.B2i32(k0 == 0)|base.B2i32(q == 9) != 0 {
		goto aK
	}
aL:
	k2 = m.G1
	if k2 == 0 {
		goto aM
	}
	b2 = aB
	b3 = b1
aN:
	k5 = m.G1
	if base.B2i32(k5 == 0)|base.B2i32(q == 10) != 0 {
		goto aO
	}
aP:
	k7 = m.G1
	if k7 == 0 {
		s = c
		goto b
	}
	b4 = b2
	g9 = b3
	b5 = b0
aQ:
	k8 = m.G1
	if k8 != 0 {
		goto aR
	}
	b6 = base.B2i32(u&4096 == 0)
aS:
	k9 = m.G1
	if k9 == 0 {
		goto aT
	}
	af = b4
	b7 = b6
aU:
	la = m.G1
	if la == 0 {
		goto aV
	}
	b8 = b7
aW:
	lc = m.G1
	if base.B2i32(lc == 0)|base.B2i32(q == 11) != 0 {
		goto aX
	}
aY:
	le = m.G1
	if le == 0 {
		s = c
		goto b
	}
	b9 = b8
i:
	lf = m.G1
	if lf != 0 {
		goto aZ
	}
	ca = c + 76
a0:
	lg = m.G1
	if base.B2i32(lg == 0)|base.B2i32(q == 12) != 0 {
		goto a1
	}
a2:
	li = m.G1
	if li == 0 {
		s = c
		goto b
	}
	aV = af
	hd = ca
a3:
	lj = m.G1
	if lj == 0 {
		goto a4
	}
	hf = aV
	hg = hd
	an = b5
	hh = u
	aW = x
a5:
	hi = hf
	aC = hg
	hj = v
	aD = w
	aX = hh
	aE = r
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lp = m.G1
	if lp == 0 {
		goto a7
	}
	ag = hi
	cc = hj
a8:
	lq = m.G1
	if lq == 0 {
		goto a9
	}
	W = cc
ba:
	ls = m.G1
	if W != 0 {
		goto bb
	}
	hm = 1
bc:
	if hm != 0 {
		goto bd
	}
be:
	lw = m.G1
	if lw == 0 {
		goto bf
	}
	cd = aD
	ce = aE
bg:
	lz = m.G1
	if base.B2i32(lz == 0)|base.B2i32(q == 14) != 0 {
		goto bh
	}
bi:
	lB = m.G1
	if lB == 0 {
		goto bj
	}
bk:
	aY = W
	aZ = cd
	a0 = ce
j:
	lC = m.G1
	if lC == 0 {
		goto bl
	}
	ho = aC
	hp = aX
bm:
	lD = m.G1
	if lD == 0 {
		s = c
		goto b
	}
	cf = ag
	hq = ho
	ex = an
	ey = aY
	ez = aZ
	eA = hp
	eB = aW
	eC = a0
bn:
	lE = m.G1
	if lE != 0 {
		goto bo
	}
	cg = c + 76
bp:
	lF = m.G1
	if base.B2i32(lF == 0)|base.B2i32(q == 15) != 0 {
		goto bq
	}
br:
	mr = m.G1
	if mr == 0 {
		s = c
		goto b
	}
	eO = cf
	hz = cg
	eP = ex
	eQ = ey
	eR = ez
	eS = eA
	eT = eB
	eU = eC
bs:
	ms = m.G1
	if ms == 0 {
		goto bt
	}
	cl = eO
	cm = hz
bu:
	mu = m.G1
	if base.B2i32(mu == 0)|base.B2i32(q == 16) != 0 {
		goto bv
	}
bw:
	mw = m.G1
	if mw == 0 {
		s = c
		goto b
	}
	eV = cl
	hA = cm
	cn = eP
	co = eQ
	cp = eR
	a4 = eS
	cq = eT
	cr = eU
bx:
	mx = m.G1
	if mx == 0 {
		goto by
	}
	aH = eV
	cs = hA
bz:
	mz = m.G1
	if mz == 0 {
		goto bA
	}
	ct = cs
bB:
	mA = m.G1
	if base.B2i32(mA == 0)|base.B2i32(q == 17) != 0 {
		goto bC
	}
bD:
	mC = m.G1
	if mC == 0 {
		s = c
		goto b
	}
	hD = ct
bE:
	mD = m.G1
	if mD != 0 {
		goto bF
	}
	cu = c + 76
bG:
	mE = m.G1
	if base.B2i32(mE == 0)|base.B2i32(q == 18) != 0 {
		goto bH
	}
bI:
	mG = m.G1
	if mG == 0 {
		s = c
		goto b
	}
	aq = aH
	hE = cu
	hF = cn
	hG = co
	cv = cp
	cw = a4
	cx = cq
	cy = cr
bJ:
	mH = m.G1
	if mH == 0 {
		goto bK
	}
	cz = hE
	X = hF
	a5 = hG
bL:
	mL = m.G1
	if base.B2i32(mL == 0)|base.B2i32(q == 19) != 0 {
		goto bM
	}
bN:
	mN = m.G1
	if mN == 0 {
		goto bO
	}
	cA = aq
	cB = cz
bP:
	mR = m.G1
	if mR == 0 {
		goto bQ
	}
	hK = cA
	a6 = a5
	hL = cw
	ar = cx
bR:
	hM = hK
	eX = cB
	hN = cv
	a7 = hL
	aI = cy
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mV = m.G1
	if mV == 0 {
		goto bT
	}
	aJ = hM
	as = eX
	cC = hN
bU:
	mW = m.G1
	if mW == 0 {
		goto bV
	}
	cD = cC
	Y = a7
bW:
	mY = m.G1
	if Y != 0 {
		goto bX
	}
	hP = 1
bY:
	if hP != 0 {
		goto bZ
	}
b0:
	m2 = m.G1
	if m2 == 0 {
		goto b1
	}
	cE = cD
	cF = aI
b2:
	m5 = m.G1
	if base.B2i32(m5 == 0)|base.B2i32(q == 21) != 0 {
		goto b3
	}
b4:
	m7 = m.G1
	if m7 == 0 {
		goto b5
	}
b6:
	a8 = cE
	cG = Y
	a9 = cF
k:
	m8 = m.G1
	if m8 == 0 {
		goto b7
	}
	hS = aJ
	hT = as
	hU = cG
b8:
	m9 = m.G1
	if m9 == 0 {
		s = c
		goto b
	}
	hV = hS
	aK = hT
	eZ = a6
	e0 = a8
	e1 = hU
	e2 = ar
	e3 = a9
b9:
	na = m.G1
	if na == 0 {
		goto ca
	}
	e4 = hV
cb:
	nc = m.G1
	if base.B2i32(nc == 0)|base.B2i32(q == 22) != 0 {
		goto cc
	}
cd:
	ne = m.G1
	if ne == 0 {
		s = c
		goto b
	}
	ah = e4
	e5 = aK
	hW = X
	e6 = eZ
	e7 = e0
	hX = e1
	e8 = e2
	e9 = e3
ce:
	nf = m.G1
	if nf == 0 {
		goto cf
	}
	cI = hW
	cJ = hX
cg:
	nh = m.G1
	if nh == 0 {
		goto ch
	}
	hZ = ah
	h0 = e5
	at = cI
	h1 = cJ
	ba = e8
ci:
	aL = hZ
	h2 = h0
	h3 = e6
	aM = e7
	bb = h1
	aN = e9
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nm = m.G1
	if nm == 0 {
		goto ck
	}
	ai = h2
	cK = h3
cl:
	nn = m.G1
	if nn == 0 {
		goto cm
	}
	Z = cK
cn:
	np = m.G1
	if Z != 0 {
		goto co
	}
	h6 = 1
cp:
	if h6 != 0 {
		goto cq
	}
cr:
	nt = m.G1
	if nt == 0 {
		goto cs
	}
	cL = aM
	cM = aN
ct:
	nw = m.G1
	if base.B2i32(nw == 0)|base.B2i32(q == 24) != 0 {
		goto cu
	}
cv:
	ny = m.G1
	if ny == 0 {
		goto cw
	}
cx:
	bc = Z
	bd = cL
	be = cM
l:
	nz = m.G1
	if nz == 0 {
		goto cy
	}
	h8 = aL
	h9 = bb
cz:
	nA = m.G1
	if nA == 0 {
		s = c
		goto b
	}
	fe = h8
	ff = ai
	fg = at
	fh = bc
	fi = bd
	fj = h9
	fk = ba
	fl = be
cA:
	nB = m.G1
	if nB == 0 {
		goto cB
	}
	cN = fe
	cO = ff
cC:
	nD = m.G1
	if base.B2i32(nD == 0)|base.B2i32(q == 25) != 0 {
		goto cD
	}
cE:
	nF = m.G1
	if nF == 0 {
		s = c
		goto b
	}
	fm = cN
	ia = cO
	ib = fg
	I = fh
	J = fi
	K = fj
	L = fk
	N = fl
cF:
	nG = m.G1
	if nG == 0 {
		goto cG
	}
	A = fm
	cP = ia
	cQ = ib
cH:
	nI = m.G1
	if base.B2i32(nI == 0)|base.B2i32(q == 26) != 0 {
		goto cI
	}
cJ:
	nK = m.G1
	if nK == 0 {
		goto cK
	}
	cR = cP
	cS = cQ
cL:
	nN = m.G1
	if base.B2i32(nN == 0)|base.B2i32(q == 27) != 0 {
		goto cM
	}
cN:
	nP = m.G1
	if nP == 0 {
		goto cO
	}
	cT = cR
	cU = cS
cP:
	nS = m.G1
	if base.B2i32(nS == 0)|base.B2i32(q == 28) != 0 {
		goto cQ
	}
cR:
	nU = m.G1
	if nU == 0 {
		goto cS
	}
	cV = cT
	cW = cU
cT:
	nX = m.G1
	if base.B2i32(nX == 0)|base.B2i32(q == 29) != 0 {
		goto cU
	}
cV:
	nZ = m.G1
	if nZ == 0 {
		goto cW
	}
	cX = cV
	cY = cW
cX:
	n2 = m.G1
	if base.B2i32(n2 == 0)|base.B2i32(q == 30) != 0 {
		goto cY
	}
cZ:
	n4 = m.G1
	if n4 == 0 {
		goto c0
	}
	cZ = cX
	c0 = cY
c1:
	n7 = m.G1
	if base.B2i32(n7 == 0)|base.B2i32(q == 31) != 0 {
		goto c2
	}
c3:
	n9 = m.G1
	if n9 == 0 {
		goto c4
	}
	c1 = cZ
	c2 = c0
c5:
	oc = m.G1
	if base.B2i32(oc == 0)|base.B2i32(q == 32) != 0 {
		goto c6
	}
c7:
	oe = m.G1
	if oe == 0 {
		goto c8
	}
	c3 = c1
	bf = c2
c9:
	oh = m.G1
	if base.B2i32(oh == 0)|base.B2i32(q == 33) != 0 {
		goto da
	}
db:
	oj = m.G1
	if oj == 0 {
		goto dc
	}
	c4 = A
	c5 = c3
dd:
	om = m.G1
	if base.B2i32(om == 0)|base.B2i32(q == 34) != 0 {
		goto de
	}
df:
	oo = m.G1
	if oo == 0 {
		s = c
		goto b
	}
	fn = c4
	ie = c5
	fo = bf
	fp = I
	fq = J
	fr = K
	fs = L
	ft = N
dg:
	op = m.G1
	if op == 0 {
		goto dh
	}
	c6 = fn
	c7 = ie
di:
	or = m.G1
	if base.B2i32(or == 0)|base.B2i32(q == 35) != 0 {
		goto dj
	}
dk:
	ot = m.G1
	if ot == 0 {
		s = c
		goto b
	}
	bg = c6
	ig = c7
	ih = fo
	aj = c
	c8 = q
	c9 = fp
	da = fq
	db = fr
	dc = fs
	dd = ft
	de = p
dl:
	ou = m.G1
	if ou == 0 {
		goto dm
	}
	df = ig
	bh = ih
dn:
	ow = m.G1
	if base.B2i32(ow == 0)|base.B2i32(c8 == 36) != 0 {
		goto do
	}
dp:
	oy = m.G1
	if oy == 0 {
		goto dq
	}
	dg = bg
	dh = df
dr:
	oz = m.G1
	if base.B2i32(oz == 0)|base.B2i32(c8 == 37) != 0 {
		goto ds
	}
dt:
	oB = m.G1
	if oB == 0 {
		s = aj
		goto b
	}
	bi = dg
	ij = dh
	ik = bh
	au = aj
	di = c8
	dj = c9
	dk = da
	dl = db
	dm = dc
	dn = dd
	do = de
du:
	oC = m.G1
	if oC == 0 {
		goto dv
	}
	dp = ij
	bj = ik
dw:
	oE = m.G1
	if base.B2i32(oE == 0)|base.B2i32(di == 38) != 0 {
		goto dx
	}
dy:
	oG = m.G1
	if oG == 0 {
		goto dz
	}
	dq = bi
	dr = dp
dA:
	oI = m.G1
	if base.B2i32(oI == 0)|base.B2i32(di == 39) != 0 {
		goto dB
	}
dC:
	oK = m.G1
	if oK == 0 {
		s = au
		goto b
	}
	bk = dq
	il = dr
	im = bj
	av = au
	ds = di
	dt = dj
	du = dk
	dv = dl
	dw = dm
	dx = dn
	dy = do
dD:
	oL = m.G1
	if oL == 0 {
		goto dE
	}
	dz = il
	bl = im
dF:
	oN = m.G1
	if base.B2i32(oN == 0)|base.B2i32(ds == 40) != 0 {
		goto dG
	}
dH:
	oP = m.G1
	if oP == 0 {
		goto dI
	}
	dA = bk
	dB = dz
dJ:
	oR = m.G1
	if base.B2i32(oR == 0)|base.B2i32(ds == 41) != 0 {
		goto dK
	}
dL:
	oT = m.G1
	if oT == 0 {
		s = av
		goto b
	}
	P = dA
	fu = dB
	fv = bl
	Q = av
	aO = ds
	fw = dt
	dC = du
	dD = dv
	dE = dw
	dF = dx
	dG = dy
dM:
	oU = m.G1
	if base.B2i32(oU == 0)|base.B2i32(aO == 42) != 0 {
		goto dN
	}
	dI = fv
dO:
	ps = m.G1
	if ps == 0 {
		goto dP
	}
	fz = fu
	dJ = fw
dQ:
	pv = m.G1
	if pv == 0 {
		goto dR
	}
	bm = dJ
	aw = dE
dS:
	aQ = fz
	bn = dI
	iu = dC
	iv = dD
	aR = dF
	aS = dG
dT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	py = m.G1
	if py == 0 {
		goto dU
	}
	dK = iu
	ak = iv
dV:
	pz = m.G1
	if pz == 0 {
		goto dW
	}
	aa = dK
dX:
	pB = m.G1
	if aa != 0 {
		goto dY
	}
	iy = 1
dZ:
	if iy != 0 {
		goto d0
	}
d1:
	pF = m.G1
	if pF == 0 {
		goto d2
	}
	dL = aR
	dM = aS
d3:
	pI = m.G1
	if base.B2i32(pI == 0)|base.B2i32(aO == 44) != 0 {
		goto d4
	}
d5:
	pK = m.G1
	if pK == 0 {
		goto d6
	}
d7:
	bo = aa
	bp = dL
	bq = dM
m:
	pL = m.G1
	if pL == 0 {
		goto d8
	}
	iA = aQ
	iB = bn
d9:
	iC = iA
	fB = iB
	fC = bm
	fD = bo
	fE = ak
	fF = aw
	fG = bp
	fH = bq
ea:
	pM = m.G1
	if pM == 0 {
		goto eb
	}
	dN = P
	dO = iC
ec:
	pO = m.G1
	if base.B2i32(pO == 0)|base.B2i32(aO == 45) != 0 {
		goto ed
	}
ee:
	pQ = m.G1
	if pQ == 0 {
		s = Q
		goto b
	}
	fI = dN
	fJ = dO
	fK = fB
	br = Q
	fL = aO
	fM = fC
	fN = fD
	fO = fE
	fP = fF
	fQ = fG
	fR = fH
ef:
	pR = m.G1
	if pR == 0 {
		goto eg
	}
	dP = fI
eh:
	pS = m.G1
	if base.B2i32(pS == 0)|base.B2i32(fL == 46) != 0 {
		goto ei
	}
ej:
	pU = m.G1
	if pU == 0 {
		goto ek
	}
	fS = dP
	fT = fJ
	fU = fK
	bs = br
	fV = fL
	fW = fM
	fX = fN
	fY = fO
	fZ = fP
	f0 = fQ
	f1 = fR
el:
	pV = m.G1
	if pV == 0 {
		goto em
	}
	dQ = fS
en:
	pW = m.G1
	if base.B2i32(pW == 0)|base.B2i32(fV == 47) != 0 {
		goto eo
	}
ep:
	pY = m.G1
	if pY == 0 {
		goto eq
	}
	f2 = dQ
	f3 = fT
	f4 = fU
	bt = bs
	f5 = fV
	f6 = fW
	f7 = fX
	f8 = fY
	f9 = fZ
	ga = f0
	gb = f1
er:
	pZ = m.G1
	if pZ == 0 {
		goto es
	}
	dR = f2
et:
	p0 = m.G1
	if base.B2i32(p0 == 0)|base.B2i32(f5 == 48) != 0 {
		goto eu
	}
ev:
	p2 = m.G1
	if p2 == 0 {
		goto ew
	}
	bu = dR
	iD = f3
	bv = f4
	ab = bt
	dS = f5
	dT = f6
	dU = f7
	dV = f8
	dW = f9
	dX = ga
	dY = gb
ex:
	p3 = m.G1
	if p3 == 0 {
		goto ey
	}
	dZ = iD
ez:
	p5 = m.G1
	if base.B2i32(p5 == 0)|base.B2i32(dS == 49) != 0 {
		goto eA
	}
	d2 = dZ
eB:
	qJ = m.G1
	if qJ == 0 {
		goto eC
	}
	gj = bu
eD:
	qK = m.G1
	if base.B2i32(qK == 0)|base.B2i32(dS == 50) != 0 {
		goto eE
	}
eF:
	qM = m.G1
	if qM == 0 {
		goto eG
	}
	gk = gj
	iO = d2
	iP = bv
	d3 = ab
	iQ = dS
	iR = dT
	iS = dU
	iT = dV
	iU = dW
	iV = dX
	iW = dY
eH:
	qN = m.G1
	if qN != 0 {
		goto eI
	}
	gl = d3 + 76
eJ:
	qO = m.G1
	if base.B2i32(qO == 0)|base.B2i32(iQ == 51) != 0 {
		goto eK
	}
eL:
	s = d3
b:
	qQ = m.G1
	if qQ == 0 {
		goto eM
	}
eN:
	m.StepsLeft = b
	return
y:
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 - 40
	i2 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(i2)))
	i3 = *(*int32)(unsafe.Add(a, uint32(O)))
	i4 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	i5 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	i6 = *(*int32)(unsafe.Add(a, uint32(O)+16))
	i7 = *(*int32)(unsafe.Add(a, uint32(O)+20))
	i8 = *(*int32)(unsafe.Add(a, uint32(O)+24))
	i9 = *(*int32)(unsafe.Add(a, uint32(O)+28))
	ja = *(*int32)(unsafe.Add(a, uint32(O)+32))
	jb = *(*int32)(unsafe.Add(a, uint32(O)+36))
	jc = *(*int32)(unsafe.Add(a, uint32(O)+4))
	B = i3
	gm = jc
	gn = i4
	gp = i5
	gq = i6
	gr = i7
	gs = i8
	gt = i9
	d4 = ja
	d5 = jb
	goto z
a:
	qR = m.G2
	qS = *(*int32)(unsafe.Add(a, uint32(qR)))
	*(*int32)(unsafe.Add(a, uint32(qS))) = o
	qT = m.G2
	qU = m.G2
	qV = *(*int32)(unsafe.Add(a, uint32(qU)))
	*(*int32)(unsafe.Add(a, uint32(qT))) = qV + 4
	qW = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(qW)))
	*(*int32)(unsafe.Add(a, uint32(T))) = d
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(T)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(T)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(T)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(T)+36)) = n
	qX = m.G2
	qY = m.G2
	qZ = *(*int32)(unsafe.Add(a, uint32(qY)))
	*(*int32)(unsafe.Add(a, uint32(qX))) = qZ + 40
	m.StepsLeft = b
	return
A:
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg - 4
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	q = jj
	goto B
C:
	jl = m.G0
	ad = jl - 96
	m.G0 = ad
	d6 = 0
	gu = *(*int32)(unsafe.Add(a, _consts[62]))
	if gu == d6 {
		goto eO
	}
	aT = gu
eP:
	gx = aT + 156
	if aT != 0 {
		goto eQ
	}
eR:
	bB = aT
	d8 = gx
s:
	jo = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if jo == 1 {
		goto eS
	}
eT:
	if bB == 0 {
		goto eU
	}
	gz = bB + 328
eV:
	ju = *(*int32)(unsafe.Add(a, uint32(gz)))
	gA = ju
eW:
	bC = d8
	d9 = gA
eX:
	*(*int32)(unsafe.Add(a, uint32(ad)+76)) = d9
	*(*int32)(unsafe.Add(a, uint32(ad)+80)) = bC
	gB = *(*int32)(unsafe.Add(a, uint32(bC)))
	if gB != 0 {
		goto eY
	}
	ea = 0
eZ:
	gC = 0
	*(*uint16)(unsafe.Add(a, uint32(ad)+85)) = uint16(gC)
	*(*uint8)(unsafe.Add(a, uint32(ad)+87)) = uint8(gC)
	jx = ea & 1
	*(*uint8)(unsafe.Add(a, uint32(ad)+84)) = uint8(jx)
	gD = *(*int32)(unsafe.Add(a, uint32(B)))
	gE = gD & 31
	y = ea
	D = gD
	c = ad
	al = gE
	bD = gE - 9
	F = bC
	G = d9
	goto D
e0:
	jv = *(*int32)(unsafe.Add(a, uint32(aT+328)))
	bC = gx
	d9 = jv
	goto eX
eO:
	d7 = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(ad)+76)) = d7
	gv = 156
	if d7 == 0 {
		bB = d6
		d8 = gv
		goto s
	}
	gw = *(*int32)(unsafe.Add(a, uint32(d7+28)))
	if gw == 0 {
		bB = d6
		d8 = gv
		goto s
	}
	jm = *(*int32)(unsafe.Add(a, uint32(gw+12)))
	aT = jm
	goto eP
eQ:
	jn = *(*int32)(unsafe.Add(a, _consts[68]))
	if jn == 0 {
		goto e0
	}
	goto eR
eS:
	jp = *(*int32)(unsafe.Add(a, _consts[69]))
	gy = jp + 616
	jq = *(*int32)(unsafe.Add(a, uint32(gy)))
	if jq != 0 {
		gz = gy
		goto eV
	}
	goto eT
eU:
	jr = *(*int32)(unsafe.Add(a, _consts[69]))
	js = *(*int32)(unsafe.Add(a, uint32(jr+32)))
	jt = *(*int32)(unsafe.Add(a, uint32(js+328)))
	gA = jt
	goto eW
eY:
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(gB+8))))
	ea = jw
	goto eZ
E:
	switch bD {
	case 0, 3:
		H = D
		az = al
		E = bD
		r = d4
		p = d5
		goto d
	default:
	}
	gF = 0
	ae = base.B2i32(B == gF) | base.B2i32(B&3 != gF)
	if ae != 0 {
		goto e1
	}
	aU = al
e2:
	U = base.B2i32(uint32(aU) < 4)
	if uint32(aU) < 4 {
		H = D
		az = al
		E = aU
		r = ae
		p = U
		goto d
	}
	ax = base.B2i32(aU != 26)
	if ax == 0 {
		goto e3
	}
	if ae != 0 {
		bE = ax
		bF = U
		goto f
	}
	if al != 26 {
		bE = ax
		bF = U
		goto f
	}
	if D&127002 == 53274 {
		bE = ax
		bF = U
		goto f
	}
	if D&131072 != 0 {
		goto e4
	}
	gK = 1610612736
e5:
	ec = ax
	ed = U
	gL = gK
e6:
	ee = gL & 67633151
	if ee != 0 {
		ei = ee
		ej = ec
		ek = ed
		goto n
	}
	H = D
	az = ee
	E = ec
	r = ae
	p = ed
	goto d
n:
	el = ei
	em = ej
	en = ae
	eo = ek
	goto F
t:
	gM = base.B2i32(eh&67633151 == 0)
	if eh&67633151 == 0 {
		H = D
		az = gM
		E = eg
		r = ae
		p = U
		goto d
	}
	ei = gM
	ej = eg
	ek = U
	goto n
o:
	jA = *(*int32)(unsafe.Add(a, uint32(B+8)))
	eg = ef
	eh = jA
	goto t
f:
	jz = *(*int32)(unsafe.Add(a, uint32(B+8)))
	ec = bE
	ed = bF
	gL = jz
	goto e6
e1:
	gG = base.I32_rotl(B, int32(31))
	gH = base.B2i32(5 < uint32(gG))
	if gH == 0 {
		goto e7
	}
e8:
	aU = B&1 | 20
	goto e2
e7:
	gI = int32(1) << (uint(gG) % 32) & 43
	if gI != 0 {
		bE = gI
		bF = gH
		goto f
	}
	goto e8
e3:
	if ae != 0 {
		ef = ax
		goto o
	}
	ay = base.B2i32(D&127007 != 53274)
	if ay == 0 {
		goto e9
	}
	if al != 26 {
		ef = ay
		goto o
	}
	if D&127002 == 53274 {
		ef = ay
		goto o
	}
	if D&131072 != 0 {
		goto fa
	}
	gJ = 1610612736
fb:
	eg = ay
	eh = gJ
	goto t
e9:
	eb = D & 131072
	if eb != 0 {
		ei = eb
		ej = ay
		ek = U
		goto n
	}
	H = D
	az = eb
	E = ay
	r = ae
	p = U
	goto d
fa:
	gJ = 1879048193
	goto fb
e4:
	gK = 1879048193
	goto e5
G:
	jC = m.G1
	if jC == 2 {
		goto fc
	}
	bH = B
	gO = C
	gP = C
	gQ = C
fd:
	jL = m.G1
	if jL == 2 {
		goto fe
	}
	ep = C
ff:
	jS = m.G1
	if jS == 0 {
		goto fg
	}
	bJ = gO
	bK = gP
	eq = gQ
fh:
	jW = m.G1
	gS = 0
	if base.B2i32(jW == gS)|base.B2i32(ep == gS) != 0 {
		goto fi
	}
	gT = bH
fj:
	jZ = m.G1
	if jZ == 0 {
		goto fk
	}
	er = gT
	es = bK
fl:
	j1 = m.G1
	if es != 0 {
		goto fm
	}
	gV = 1
fn:
	if gV != 0 {
		goto fo
	}
fp:
	j4 = m.G1
	if j4 == 0 {
		goto fq
	}
u:
	ke = m.G1
	if ke == 1 {
		d = B
		e = y
		f = D
		g = c
		h = el
		i = em
		j = F
		k = G
		l = en
		n = eo
		o = 0
		goto a
	}
	goto H
fc:
	jD = m.G2
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = jF - 16
	jG = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(jG)))
	jH = *(*int32)(unsafe.Add(a, uint32(bG)))
	jI = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	jJ = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	jK = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	bH = jH
	gO = jK
	gP = jI
	gQ = jJ
	goto fd
v:
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = gZ
	j7 = m.G2
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = j9 + 4
	ka = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = gX
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = gY
	*(*int32)(unsafe.Add(a, uint32(bL)+8)) = bJ
	*(*int32)(unsafe.Add(a, uint32(bL)+12)) = eq
	kb = m.G2
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = kd + 16
	goto u
fe:
	jM = m.G2
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = jO - 4
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	ep = jR
	goto ff
fg:
	jT = m.G0
	bI = jT - 16
	m.G0 = bI
	gR = 0
	*(*int32)(unsafe.Add(a, uint32(bI)+12)) = gR
	jU = *(*int32)(unsafe.Add(a, _consts[62]))
	if jU != gR {
	}
	jV = *(*int32)(unsafe.Add(a, _consts[70]))
	bJ = bI
	bK = jV
	eq = bI + 12
	goto fh
fi:
	m.StepsLeft = b - 1
	jX = Fn7433(m, bK, bH, eq)
	a = m.M
	b = m.StepsLeft
	jY = m.G1
	if jY == 1 {
		gX = bH
		gY = bK
		gZ = 0
		goto v
	}
	gT = jX
	goto fj
fk:
	j0 = *(*int32)(unsafe.Add(a, _consts[62]))
	if j0 != 0 {
	}
	gU = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	er = gU
	es = base.B2i32(gU == 0)
	goto fl
fm:
	gV = j1
	goto fn
fo:
	j2 = m.G1
	if base.B2i32(j2 == 0)|base.B2i32(ep == 1) != 0 {
		goto fr
	}
fs:
	goto fp
fr:
	m.StepsLeft = b - 1
	Fn4480(m, er)
	a = m.M
	b = m.StepsLeft
	gW = 1
	j3 = m.G1
	if j3 == gW {
		gX = er
		gY = es
		gZ = gW
		goto v
	}
	goto fs
fq:
	m.G0 = bJ + 16
	goto u
I:
	kg = *(*int32)(unsafe.Add(a, uint32(B)))
	g0 = kg
	goto J
K:
	aA = az
	goto L
M:
	switch aA {
	case 0, 6:
		s = c
		goto b
	default:
		t = B
		goto X
	case 13, 17:
	case 22:
		gk = B
		iO = y
		iP = H
		d3 = c
		iQ = q
		iR = aA
		iS = E
		iT = F
		iU = G
		iV = r
		iW = p
		goto eH
	case 23:
		goto R
	}
	goto N
O:
	m.StepsLeft = b - 1
	Fn3982(m, 16797843, 0)
	a = m.M
	b = m.StepsLeft
	g1 = 1
	kk = m.G1
	if kk == g1 {
		d = B
		e = y
		f = H
		g = c
		h = aA
		i = E
		j = F
		k = G
		l = r
		n = p
		o = g1
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 27
	bM = c - -64
	goto T
U:
	m.StepsLeft = b - 1
	Fn3982(m, 16781904, bM)
	a = m.M
	b = m.StepsLeft
	ko = m.G1
	if ko == 1 {
		d = bM
		e = y
		f = H
		g = c
		h = aA
		i = E
		j = F
		k = G
		l = r
		n = p
		o = 2
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	g2 = *(*int32)(unsafe.Add(a, uint32(t+4)))
	am = g2
	bN = base.B2i32(g2 == 0)
	goto Z
aa:
	if bN != 0 {
		v = bN
		w = E
		x = G
		goto h
	}
	g3 = am & 3
	if g3 != 0 {
		v = g3
		w = E
		x = G
		goto h
	}
	ks = *(*int32)(unsafe.Add(a, uint32(F)))
	V = ks
	goto ab
ac:
	g4 = kt
	goto ad
ae:
	ku = m.G1
	if base.B2i32(ku == 0)|base.B2i32(q == 3) != 0 {
		goto ft
	}
fu:
	kw = m.G1
	if kw == 0 {
		v = V
		w = E
		x = G
		goto h
	}
	goto af
ft:
	m.StepsLeft = b - 1
	Fn4481(m, G, am)
	a = m.M
	b = m.StepsLeft
	kv = m.G1
	if kv == 1 {
		d = t
		e = y
		f = am
		g = c
		h = V
		i = E
		j = F
		k = G
		l = r
		n = p
		o = 3
		goto a
	}
	goto fu
ag:
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	ky = *(*int32)(unsafe.Add(a, uint32(V+4)))
	kz = *(*int32)(unsafe.Add(a, uint32(V)))
	bO = kz
	bP = ky
	goto ah
ai:
	m.StepsLeft = b - 1
	m.T0[bP].(func(*base.Module, int32, int32))(m, am, bO)
	a = m.M
	b = m.StepsLeft
	kB = m.G1
	if kB == 1 {
		d = t
		e = y
		f = am
		g = c
		h = V
		i = bO
		j = F
		k = bP
		l = r
		n = p
		o = 4
		goto a
	}
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(F))) = V
	goto al
am:
	g5 = *(*int32)(unsafe.Add(a, uint32(t)))
	z = g5 & 31
	u = g5
	goto an
ao:
	switch z {
	case 0:
		fS = t
		fT = y
		fU = z
		bs = c
		fV = q
		fW = v
		fX = w
		fY = u
		fZ = x
		f0 = r
		f1 = p
		goto el
	case 1:
		ah = t
		e5 = y
		hW = z
		e6 = v
		e7 = w
		hX = u
		e8 = x
		e9 = r
		goto ce
	case 2:
	case 3:
		et = y
		bS = z
		goto r
	default:
		bu = t
		iD = y
		bv = z
		ab = c
		dS = q
		dT = v
		dU = w
		dV = u
		dW = x
		dX = r
		dY = p
		goto ex
	case 5:
		eV = t
		hA = y
		cn = z
		co = v
		cp = w
		a4 = u
		cq = x
		cr = r
		goto bx
	case 6:
		fn = t
		ie = y
		fo = z
		fp = v
		fq = w
		fr = u
		fs = x
		ft = r
		goto dg
	case 7:
		b4 = t
		g9 = y
		b5 = z
		goto aQ
	case 8:
		cf = t
		hq = y
		ex = z
		ey = v
		ez = w
		eA = u
		eB = x
		eC = r
		goto bn
	case 9:
		P = t
		fu = y
		fv = z
		Q = c
		aO = q
		fw = v
		dC = w
		dD = u
		dE = x
		dF = r
		dG = p
		goto dM
	case 11:
		fm = t
		ia = y
		ib = z
		I = v
		J = w
		K = u
		L = x
		N = r
		goto cF
	case 12:
		aq = t
		hE = y
		hF = z
		hG = v
		cv = w
		cw = u
		cx = x
		cy = r
		goto bJ
	case 13:
		bg = t
		ig = y
		ih = z
		aj = c
		c8 = q
		c9 = v
		da = w
		db = u
		dc = x
		dd = r
		de = p
		goto dl
	case 14:
		bk = t
		il = y
		im = z
		av = c
		ds = q
		dt = v
		du = w
		dv = u
		dw = x
		dx = r
		dy = p
		goto dD
	case 15:
		bi = t
		ij = y
		ik = z
		au = c
		di = q
		dj = v
		dk = w
		dl = u
		dm = x
		dn = r
		do = p
		goto du
	case 20:
		eO = t
		hz = y
		eP = z
		eQ = v
		eR = w
		eS = u
		eT = x
		eU = r
		goto bs
	case 28:
		aB = t
		g8 = y
		b0 = z
		goto aH
	case 29:
		f2 = t
		f3 = y
		f4 = z
		bt = c
		f5 = q
		f6 = v
		f7 = w
		f8 = u
		f9 = x
		ga = r
		gb = p
		goto er
	case 30:
		fI = t
		fJ = y
		fK = z
		br = c
		fL = q
		fM = v
		fN = w
		fO = u
		fP = x
		fQ = r
		fR = p
		goto ef
	}
	kF = base.B2i32(u&8192 == 0)
	if u&8192 == 0 {
		et = kF
		bS = z
		goto r
	}
	kG = *(*int32)(unsafe.Add(a, uint32(t+68)))
	bQ = c + 76
	bR = kG
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn4482(m, bQ, bR)
	a = m.M
	b = m.StepsLeft
	kI = m.G1
	if kI == 1 {
		d = t
		e = bQ
		f = bR
		g = c
		h = v
		i = w
		j = u
		k = x
		l = r
		n = p
		o = 5
		goto a
	}
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = c + 76
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(t+94))))
	bT = base.B2i32(kK&32 == 0)
	goto at
au:
	if bT != 0 {
		g7 = bT
		bW = bS
		goto ay
	}
	kM = *(*int32)(unsafe.Add(a, uint32(t)))
	if kM&65536 != 0 {
		goto fv
	}
	g6 = 96
fw:
	kN = *(*int32)(unsafe.Add(a, uint32(g6+t)))
	bU = c + 76
	bV = kN
	goto av
fv:
	g6 = 104
	goto fw
aw:
	m.StepsLeft = b - 1
	Fn4482(m, bU, bV)
	a = m.M
	b = m.StepsLeft
	kP = m.G1
	if kP == 1 {
		d = t
		e = bU
		f = bV
		g = c
		h = v
		i = w
		j = u
		k = x
		l = r
		n = p
		o = 6
		goto a
	}
	goto ax
az:
	bX = g7
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn3362(m, t, 2532, bX)
	a = m.M
	b = m.StepsLeft
	kS = m.G1
	if kS == 1 {
		d = t
		e = bX
		f = bW
		g = c
		h = v
		i = w
		j = u
		k = x
		l = r
		n = p
		o = 7
		goto a
	}
	goto aC
aD:
	eu = *(*int32)(unsafe.Add(a, uint32(t+16)))
	if eu == 0 {
		s = c
		goto b
	}
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(eu+73))))
	if kU != 1 {
		s = c
		goto b
	}
	kV = *(*int32)(unsafe.Add(a, uint32(eu)))
	bY = kV
	bZ = c + 76
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn4482(m, bZ, bY)
	a = m.M
	b = m.StepsLeft
	kX = m.G1
	if kX == 1 {
		d = bY
		e = bZ
		f = bW
		g = c
		h = v
		i = w
		j = u
		k = x
		l = r
		n = p
		o = 8
		goto a
	}
	goto aG
aI:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = aB
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = c + 76
	b1 = c + 88
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn3362(m, aB, 2533, b1)
	a = m.M
	b = m.StepsLeft
	k1 = m.G1
	if k1 == 1 {
		d = aB
		e = b1
		f = b0
		g = c
		h = v
		i = w
		j = u
		k = x
		l = r
		n = p
		o = 9
		goto a
	}
	goto aL
aM:
	ev = *(*int32)(unsafe.Add(a, uint32(aB+16)))
	if ev == 0 {
		s = c
		goto b
	}
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(ev+73))))
	if k3 != 1 {
		s = c
		goto b
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(ev)))
	b2 = k4
	b3 = c + 76
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn4482(m, b3, b2)
	a = m.M
	b = m.StepsLeft
	k6 = m.G1
	if k6 == 1 {
		d = b2
		e = b3
		f = b0
		g = c
		h = v
		i = w
		j = u
		k = x
		l = r
		n = p
		o = 10
		goto a
	}
	goto aP
aR:
	b6 = g9
	goto aS
aT:
	if b6 != 0 {
		aV = b4
		hd = b6
		goto a3
	}
	ha = *(*int32)(unsafe.Add(a, uint32(b4+16)))
	af = ha
	b7 = base.B2i32(ha == 0)
	goto aU
aV:
	if b7 != 0 {
		b9 = b7
		goto i
	}
	hb = af & 3
	if hb != 0 {
		b9 = hb
		goto i
	}
	hc = *(*int32)(unsafe.Add(a, uint32(af)))
	lb = base.B2i32(hc&31 != 7)
	if hc&31 != 7 {
		b9 = lb
		goto i
	}
	b8 = c + 76
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn4482(m, b8, af)
	a = m.M
	b = m.StepsLeft
	ld = m.G1
	if ld == 1 {
		d = af
		e = b8
		f = b5
		g = c
		h = v
		i = w
		j = u
		k = x
		l = r
		n = p
		o = 11
		goto a
	}
	goto aY
aZ:
	ca = b9
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn4484(m, ca, af)
	a = m.M
	b = m.StepsLeft
	lh = m.G1
	if lh == 1 {
		d = af
		e = ca
		f = b5
		g = c
		h = v
		i = w
		j = u
		k = x
		l = r
		n = p
		o = 12
		goto a
	}
	goto a2
a4:
	if u&8192 != 0 {
		goto fx
	}
	lk = *(*int32)(unsafe.Add(a, uint32(aV+12)))
	ll = *(*int32)(unsafe.Add(a, uint32(aV+20)))
	cb = lk
	he = ll
fy:
	lm = base.B2i32(cb <= 0)
	if cb <= 0 {
		s = c
		goto b
	}
	ln = *(*int32)(unsafe.Add(a, uint32(c)+76))
	lo = *(*int32)(unsafe.Add(a, uint32(c)+80))
	hf = lm
	hg = he
	an = lo
	hh = cb
	aW = ln
	goto a5
fx:
	cb = int32(uint32(u)>>15) & 127
	he = aV + 12
	goto fy
a7:
	hk = *(*int32)(unsafe.Add(a, uint32(aC)))
	ag = hk
	cc = base.B2i32(hk == 0)
	goto a8
a9:
	if cc != 0 {
		aY = cc
		aZ = aD
		a0 = aE
		goto j
	}
	hl = ag & 3
	if hl != 0 {
		aY = hl
		aZ = aD
		a0 = aE
		goto j
	}
	lr = *(*int32)(unsafe.Add(a, uint32(an)))
	W = lr
	goto ba
bb:
	hm = ls
	goto bc
bd:
	lt = m.G1
	if base.B2i32(lt == 0)|base.B2i32(q == 13) != 0 {
		goto fz
	}
fA:
	lv = m.G1
	if lv == 0 {
		aY = W
		aZ = aD
		a0 = aE
		goto j
	}
	goto be
fz:
	m.StepsLeft = b - 1
	Fn4481(m, aW, ag)
	a = m.M
	b = m.StepsLeft
	lu = m.G1
	if lu == 1 {
		d = ag
		e = aC
		f = an
		g = c
		h = W
		i = aD
		j = aX
		k = aW
		l = aE
		n = p
		o = 13
		goto a
	}
	goto fA
bf:
	*(*int32)(unsafe.Add(a, uint32(an))) = 0
	lx = *(*int32)(unsafe.Add(a, uint32(W+4)))
	ly = *(*int32)(unsafe.Add(a, uint32(W)))
	cd = ly
	ce = lx
	goto bg
bh:
	m.StepsLeft = b - 1
	m.T0[ce].(func(*base.Module, int32, int32))(m, ag, cd)
	a = m.M
	b = m.StepsLeft
	lA = m.G1
	if lA == 1 {
		d = ag
		e = aC
		f = an
		g = c
		h = W
		i = cd
		j = aX
		k = aW
		l = ce
		n = p
		o = 14
		goto a
	}
	goto bi
bj:
	*(*int32)(unsafe.Add(a, uint32(an))) = W
	goto bk
bl:
	hn = aC + 4
	ew = aX - 1
	if ew != 0 {
		hi = ag
		aC = hn
		hj = aY
		aD = aZ
		aX = ew
		aE = a0
		goto a6
	}
	ho = hn
	hp = ew
	goto bm
bo:
	cg = hq
	goto bp
bq:
	eD = 0
	lG = m.G1
	if lG == 2 {
		goto fB
	}
	hr = eD
	ao = cg
	aF = cf
	eE = eD
	ch = C
fC:
	lQ = m.G1
	if lQ == 2 {
		goto fD
	}
	ci = eD
fE:
	lX = m.G1
	if lX == 0 {
		goto fF
	}
	cj = hr
fG:
	lZ = m.G1
	ht = 0
	if base.B2i32(lZ == ht)|base.B2i32(ci == ht) != 0 {
		goto fH
	}
	hu = cj
fI:
	l3 = m.G1
	if l3 == 0 {
		goto fJ
	}
	eF = hu
	aG = aF
fK:
	l4 = m.G1
	if l4 == 0 {
		goto fL
	}
	ap = eF
	a2 = eE
fM:
	l6 = m.G1
	if l6 == 0 {
		goto fN
	}
	ck = ao
fO:
	l8 = m.G1
	if base.B2i32(l8 == 0)|base.B2i32(ci == 1) != 0 {
		goto fP
	}
fQ:
	ma = m.G1
	if ma == 0 {
		goto e
	}
	hy = ck
fR:
	mb = m.G1
	if mb == 0 {
		goto fS
	}
	eG = hy
	eH = ch
fT:
	me = m.G1
	if base.B2i32(me == 0)|base.B2i32(ci == 2) != 0 {
		goto fU
	}
fV:
	mg = m.G1
	if mg == 0 {
		goto fW
	}
e:
	mq = m.G1
	if mq == 1 {
		d = cf
		e = cg
		f = ex
		g = c
		h = ey
		i = ez
		j = eA
		k = eB
		l = eC
		n = p
		o = 15
		goto a
	}
	goto br
fB:
	lH = m.G2
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lH))) = lJ - 20
	lK = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(lK)))
	lL = *(*int32)(unsafe.Add(a, uint32(a1)))
	lM = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	lN = *(*int32)(unsafe.Add(a, uint32(a1)+16))
	lO = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	lP = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	hr = lP
	ao = lL
	aF = lO
	eE = lM
	ch = lN
	goto fC
p:
	mh = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	*(*int32)(unsafe.Add(a, uint32(mi))) = eN
	mj = m.G2
	mk = m.G2
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	*(*int32)(unsafe.Add(a, uint32(mj))) = ml + 4
	mm = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = eJ
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = eK
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = eI
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = eL
	*(*int32)(unsafe.Add(a, uint32(a3)+16)) = eM
	mn = m.G2
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(mn))) = mp + 20
	goto e
fD:
	lR = m.G2
	lS = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(lR))) = lT - 4
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	ci = lW
	goto fE
fF:
	lY = *(*int32)(unsafe.Add(a, uint32(aF)))
	if lY<<7>>31&6 != 0 {
		goto fX
	}
	hs = 2541
fY:
	cj = hs
	goto fG
fX:
	hs = 2540
	goto fY
fH:
	m.StepsLeft = b - 1
	l1 = Fn4702(m, aF, cj, ao)
	a = m.M
	b = m.StepsLeft
	l2 = m.G1
	if l2 == 1 {
		eI = cj
		eJ = ao
		eK = aF
		eL = eE
		eM = ch
		eN = 0
		goto p
	}
	hu = l1
	goto fI
fJ:
	hv = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	eF = base.B2i32(hv == 0)
	aG = hv
	goto fK
fL:
	if eF != 0 {
		goto e
	}
	if aG&3 != 0 {
		goto e
	}
	hw = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	l5 = *(*int32)(unsafe.Add(a, uint32(hw)))
	ap = l5
	a2 = hw
	goto fM
fN:
	if ap != 0 {
		hy = ao
		goto fR
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(ao)))
	ck = l7
	goto fO
fP:
	m.StepsLeft = b - 1
	Fn4481(m, ck, aG)
	a = m.M
	b = m.StepsLeft
	hx = 1
	l9 = m.G1
	if l9 == hx {
		eI = ap
		eJ = ck
		eK = aG
		eL = a2
		eM = ch
		eN = hx
		goto p
	}
	goto fQ
fS:
	*(*int32)(unsafe.Add(a, uint32(a2))) = 0
	mc = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	md = *(*int32)(unsafe.Add(a, uint32(ap)))
	eG = md
	eH = mc
	goto fT
fU:
	m.StepsLeft = b - 1
	m.T0[eH].(func(*base.Module, int32, int32))(m, aG, eG)
	a = m.M
	b = m.StepsLeft
	mf = m.G1
	if mf == 1 {
		eI = ap
		eJ = eG
		eK = aG
		eL = a2
		eM = eH
		eN = 2
		goto p
	}
	goto fV
fW:
	*(*int32)(unsafe.Add(a, uint32(a2))) = ap
	goto e
bt:
	mt = *(*int32)(unsafe.Add(a, uint32(eO+16)))
	cl = mt
	cm = c + 76
	goto bu
bv:
	m.StepsLeft = b - 1
	Fn4482(m, cm, cl)
	a = m.M
	b = m.StepsLeft
	mv = m.G1
	if mv == 1 {
		d = cl
		e = cm
		f = eP
		g = c
		h = eQ
		i = eR
		j = eS
		k = eT
		l = eU
		n = p
		o = 16
		goto a
	}
	goto bw
by:
	hB = 12288
	if a4&hB != hB {
		s = c
		goto b
	}
	hC = *(*int32)(unsafe.Add(a, uint32(eV+20)))
	my = int32(*(*uint8)(unsafe.Add(a, uint32(hC)+1)))
	aH = hC
	cs = my & 32
	goto bz
bA:
	if cs != 0 {
		hD = cs
		goto bE
	}
	ct = c + 76
	goto bB
bC:
	m.StepsLeft = b - 1
	Fn4484(m, ct, aH)
	a = m.M
	b = m.StepsLeft
	mB = m.G1
	if mB == 1 {
		d = aH
		e = ct
		f = cn
		g = c
		h = co
		i = cp
		j = a4
		k = cq
		l = cr
		n = p
		o = 17
		goto a
	}
	goto bD
bF:
	cu = hD
	goto bG
bH:
	m.StepsLeft = b - 1
	Fn4482(m, cu, aH)
	a = m.M
	b = m.StepsLeft
	mF = m.G1
	if mF == 1 {
		d = aH
		e = cu
		f = cn
		g = c
		h = co
		i = cp
		j = a4
		k = cq
		l = cr
		n = p
		o = 18
		goto a
	}
	goto bI
bK:
	hH = aq + 20
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(aq+16))))
	if mI&1 == 0 {
		goto fZ
	}
	hI = hH
f0:
	mK = *(*int32)(unsafe.Add(a, uint32(aq+12)))
	cz = c + 76
	X = hI
	a5 = mK
	goto bL
fZ:
	mJ = *(*int32)(unsafe.Add(a, uint32(hH)))
	hI = mJ
	goto f0
bM:
	m.StepsLeft = b - 1
	Fn4482(m, cz, a5)
	a = m.M
	b = m.StepsLeft
	mM = m.G1
	if mM == 1 {
		d = aq
		e = cz
		f = X
		g = c
		h = a5
		i = cv
		j = cw
		k = cx
		l = cy
		n = p
		o = 19
		goto a
	}
	goto bN
bO:
	if X == 0 {
		s = c
		goto b
	}
	mO = *(*int32)(unsafe.Add(a, uint32(aq+16)))
	hJ = mO & -2
	mP = *(*int32)(unsafe.Add(a, uint32(hJ+4)))
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(hJ+61))))
	cA = base.B2i32(mQ&64 == 0)
	cB = mP
	goto bP
bQ:
	if cA != 0 {
		hV = cA
		aK = cB
		eZ = a5
		e0 = cv
		e1 = cw
		e2 = cx
		e3 = cy
		goto b9
	}
	eW = *(*int32)(unsafe.Add(a, uint32(cB)))
	mS = base.B2i32(eW == -1)
	if eW == -1 {
		s = c
		goto b
	}
	mT = *(*int32)(unsafe.Add(a, uint32(c)+80))
	mU = *(*int32)(unsafe.Add(a, uint32(c)+76))
	hK = mS
	a6 = mU
	hL = eW
	ar = mT
	goto bR
bT:
	hO = *(*int32)(unsafe.Add(a, uint32(X+a7)))
	aJ = eX
	as = hO
	cC = base.B2i32(hO == 0)
	goto bU
bV:
	if cC != 0 {
		a8 = cC
		cG = a7
		a9 = aI
		goto k
	}
	eY = as & 3
	if eY != 0 {
		a8 = eY
		cG = a7
		a9 = aI
		goto k
	}
	mX = *(*int32)(unsafe.Add(a, uint32(ar)))
	cD = eY
	Y = mX
	goto bW
bX:
	hP = mY
	goto bY
bZ:
	mZ = m.G1
	if base.B2i32(mZ == 0)|base.B2i32(q == 20) != 0 {
		goto f1
	}
f2:
	m1 = m.G1
	if m1 == 0 {
		a8 = cD
		cG = Y
		a9 = aI
		goto k
	}
	goto b0
f1:
	m.StepsLeft = b - 1
	Fn4481(m, a6, as)
	a = m.M
	b = m.StepsLeft
	m0 = m.G1
	if m0 == 1 {
		d = aJ
		e = as
		f = X
		g = c
		h = a6
		i = cD
		j = Y
		k = ar
		l = aI
		n = p
		o = 20
		goto a
	}
	goto f2
b1:
	*(*int32)(unsafe.Add(a, uint32(ar))) = 0
	m3 = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	m4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	cE = m4
	cF = m3
	goto b2
b3:
	m.StepsLeft = b - 1
	m.T0[cF].(func(*base.Module, int32, int32))(m, as, cE)
	a = m.M
	b = m.StepsLeft
	m6 = m.G1
	if m6 == 1 {
		d = aJ
		e = as
		f = X
		g = c
		h = a6
		i = cE
		j = Y
		k = ar
		l = cF
		n = p
		o = 21
		goto a
	}
	goto b4
b5:
	*(*int32)(unsafe.Add(a, uint32(ar))) = Y
	goto b6
b7:
	hQ = aJ + 4
	cH = *(*int32)(unsafe.Add(a, uint32(aJ)))
	hR = base.B2i32(cH != -1)
	if cH != -1 {
		hM = hR
		eX = hQ
		hN = a8
		a7 = cH
		aI = a9
		goto bS
	}
	hS = hR
	hT = hQ
	hU = cH
	goto b8
ca:
	nb = base.B2i32(aK == 0)
	if aK == 0 {
		s = c
		goto b
	}
	e4 = nb
	goto cb
cc:
	m.StepsLeft = b - 1
	m.T0[aK].(func(*base.Module, int32))(m, X)
	a = m.M
	b = m.StepsLeft
	nd = m.G1
	if nd == 1 {
		d = e4
		e = aK
		f = X
		g = c
		h = eZ
		i = e0
		j = e1
		k = e2
		l = e3
		n = p
		o = 22
		goto a
	}
	goto cd
cf:
	if ah == 0 {
		goto g
	}
	if ah&3 != 0 {
		goto g
	}
	fa = *(*int32)(unsafe.Add(a, uint32(ah)))
	if fa&31 != 26 {
		goto g
	}
	if fa&127002 == 53274 {
		goto g
	}
	if fa&131072 != 0 {
		goto f3
	}
	hY = 1610612736
f4:
	fb = hY
f5:
	cI = fb & 1610612736
	cJ = fb
	goto cg
g:
	ng = *(*int32)(unsafe.Add(a, uint32(ah+8)))
	fb = ng
	goto f5
f3:
	hY = 1879048193
	goto f4
ch:
	if cI != 0 {
		fe = ah
		ff = e5
		fg = cI
		fh = e6
		fi = e7
		fj = cJ
		fk = e8
		fl = e9
		goto cA
	}
	ni = *(*int32)(unsafe.Add(a, _consts[71]))
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(ni+cJ&524287*20+16))))
	nj = base.B2i32(fc == 0)
	if fc == 0 {
		s = c
		goto b
	}
	nk = *(*int32)(unsafe.Add(a, uint32(c)+76))
	nl = *(*int32)(unsafe.Add(a, uint32(c)+80))
	hZ = ah + 12
	h0 = nj
	at = nl
	h1 = fc
	ba = nk
	goto ci
ck:
	h4 = *(*int32)(unsafe.Add(a, uint32(aL)))
	ai = h4
	cK = base.B2i32(h4 == 0)
	goto cl
cm:
	if cK != 0 {
		bc = cK
		bd = aM
		be = aN
		goto l
	}
	h5 = ai & 3
	if h5 != 0 {
		bc = h5
		bd = aM
		be = aN
		goto l
	}
	no = *(*int32)(unsafe.Add(a, uint32(at)))
	Z = no
	goto cn
co:
	h6 = np
	goto cp
cq:
	nq = m.G1
	if base.B2i32(nq == 0)|base.B2i32(q == 23) != 0 {
		goto f6
	}
f7:
	ns = m.G1
	if ns == 0 {
		bc = Z
		bd = aM
		be = aN
		goto l
	}
	goto cr
f6:
	m.StepsLeft = b - 1
	Fn4481(m, ba, ai)
	a = m.M
	b = m.StepsLeft
	nr = m.G1
	if nr == 1 {
		d = aL
		e = ai
		f = at
		g = c
		h = Z
		i = aM
		j = bb
		k = ba
		l = aN
		n = p
		o = 23
		goto a
	}
	goto f7
cs:
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	nu = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	nv = *(*int32)(unsafe.Add(a, uint32(Z)))
	cL = nv
	cM = nu
	goto ct
cu:
	m.StepsLeft = b - 1
	m.T0[cM].(func(*base.Module, int32, int32))(m, ai, cL)
	a = m.M
	b = m.StepsLeft
	nx = m.G1
	if nx == 1 {
		d = aL
		e = ai
		f = at
		g = c
		h = Z
		i = cL
		j = bb
		k = ba
		l = cM
		n = p
		o = 24
		goto a
	}
	goto cv
cw:
	*(*int32)(unsafe.Add(a, uint32(at))) = Z
	goto cx
cy:
	h7 = aL + 4
	fd = bb - 1
	if fd != 0 {
		aL = h7
		h2 = ai
		h3 = bc
		aM = bd
		bb = fd
		aN = be
		goto cj
	}
	h8 = h7
	h9 = fd
	goto cz
cB:
	if ff&1 != 0 {
		s = c
		goto b
	}
	nC = *(*int32)(unsafe.Add(a, uint32(fe+12)))
	cN = nC
	cO = c + 76
	goto cC
cD:
	m.StepsLeft = b - 1
	Fn4482(m, cO, cN)
	a = m.M
	b = m.StepsLeft
	nE = m.G1
	if nE == 1 {
		d = cN
		e = cO
		f = fg
		g = c
		h = fh
		i = fi
		j = fj
		k = fk
		l = fl
		n = p
		o = 25
		goto a
	}
	goto cE
cG:
	ic = fm + 12
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	if id == 0 {
		s = c
		goto b
	}
	nH = *(*int32)(unsafe.Add(a, uint32(id)))
	A = ic
	cP = nH
	cQ = c + 76
	goto cH
cI:
	m.StepsLeft = b - 1
	Fn4482(m, cQ, cP)
	a = m.M
	b = m.StepsLeft
	nJ = m.G1
	if nJ == 1 {
		d = A
		e = cP
		f = cQ
		g = c
		h = I
		i = J
		j = K
		k = L
		l = N
		n = p
		o = 26
		goto a
	}
	goto cJ
cK:
	nL = *(*int32)(unsafe.Add(a, uint32(A)))
	nM = *(*int32)(unsafe.Add(a, uint32(nL+24)))
	cR = c + 76
	cS = nM
	goto cL
cM:
	m.StepsLeft = b - 1
	Fn4482(m, cR, cS)
	a = m.M
	b = m.StepsLeft
	nO = m.G1
	if nO == 1 {
		d = A
		e = cR
		f = cS
		g = c
		h = I
		i = J
		j = K
		k = L
		l = N
		n = p
		o = 27
		goto a
	}
	goto cN
cO:
	nQ = *(*int32)(unsafe.Add(a, uint32(A)))
	nR = *(*int32)(unsafe.Add(a, uint32(nQ - -64)))
	cT = c + 76
	cU = nR
	goto cP
cQ:
	m.StepsLeft = b - 1
	Fn4482(m, cT, cU)
	a = m.M
	b = m.StepsLeft
	nT = m.G1
	if nT == 1 {
		d = A
		e = cT
		f = cU
		g = c
		h = I
		i = J
		j = K
		k = L
		l = N
		n = p
		o = 28
		goto a
	}
	goto cR
cS:
	nV = *(*int32)(unsafe.Add(a, uint32(A)))
	nW = *(*int32)(unsafe.Add(a, uint32(nV+108)))
	cV = c + 76
	cW = nW
	goto cT
cU:
	m.StepsLeft = b - 1
	Fn4482(m, cV, cW)
	a = m.M
	b = m.StepsLeft
	nY = m.G1
	if nY == 1 {
		d = A
		e = cV
		f = cW
		g = c
		h = I
		i = J
		j = K
		k = L
		l = N
		n = p
		o = 29
		goto a
	}
	goto cV
cW:
	n0 = *(*int32)(unsafe.Add(a, uint32(A)))
	n1 = *(*int32)(unsafe.Add(a, uint32(n0+120)))
	cX = c + 76
	cY = n1
	goto cX
cY:
	m.StepsLeft = b - 1
	Fn4482(m, cX, cY)
	a = m.M
	b = m.StepsLeft
	n3 = m.G1
	if n3 == 1 {
		d = A
		e = cX
		f = cY
		g = c
		h = I
		i = J
		j = K
		k = L
		l = N
		n = p
		o = 30
		goto a
	}
	goto cZ
c0:
	n5 = *(*int32)(unsafe.Add(a, uint32(A)))
	n6 = *(*int32)(unsafe.Add(a, uint32(n5+80)))
	cZ = c + 76
	c0 = n6
	goto c1
c2:
	m.StepsLeft = b - 1
	Fn4482(m, cZ, c0)
	a = m.M
	b = m.StepsLeft
	n8 = m.G1
	if n8 == 1 {
		d = A
		e = cZ
		f = c0
		g = c
		h = I
		i = J
		j = K
		k = L
		l = N
		n = p
		o = 31
		goto a
	}
	goto c3
c4:
	oa = *(*int32)(unsafe.Add(a, uint32(A)))
	ob = *(*int32)(unsafe.Add(a, uint32(oa+124)))
	c1 = c + 76
	c2 = ob
	goto c5
c6:
	m.StepsLeft = b - 1
	Fn4482(m, c1, c2)
	a = m.M
	b = m.StepsLeft
	od = m.G1
	if od == 1 {
		d = A
		e = c1
		f = c2
		g = c
		h = I
		i = J
		j = K
		k = L
		l = N
		n = p
		o = 32
		goto a
	}
	goto c7
c8:
	of = *(*int32)(unsafe.Add(a, uint32(A)))
	og = *(*int32)(unsafe.Add(a, uint32(of+128)))
	c3 = c + 76
	bf = og
	goto c9
da:
	m.StepsLeft = b - 1
	Fn4482(m, c3, bf)
	a = m.M
	b = m.StepsLeft
	oi = m.G1
	if oi == 1 {
		d = A
		e = c3
		f = bf
		g = c
		h = I
		i = J
		j = K
		k = L
		l = N
		n = p
		o = 33
		goto a
	}
	goto db
dc:
	ok = *(*int32)(unsafe.Add(a, uint32(A)))
	ol = *(*int32)(unsafe.Add(a, uint32(ok+144)))
	c4 = ol
	c5 = c + 76
	goto dd
de:
	m.StepsLeft = b - 1
	Fn4482(m, c5, c4)
	a = m.M
	b = m.StepsLeft
	on = m.G1
	if on == 1 {
		d = c4
		e = c5
		f = bf
		g = c
		h = I
		i = J
		j = K
		k = L
		l = N
		n = p
		o = 34
		goto a
	}
	goto df
dh:
	oq = *(*int32)(unsafe.Add(a, uint32(fn+12)))
	c6 = oq
	c7 = c + 76
	goto di
dj:
	m.StepsLeft = b - 1
	Fn4482(m, c7, c6)
	a = m.M
	b = m.StepsLeft
	os = m.G1
	if os == 1 {
		d = c6
		e = c7
		f = fo
		g = c
		h = fp
		i = fq
		j = fr
		k = fs
		l = ft
		n = p
		o = 35
		goto a
	}
	goto dk
dm:
	ov = *(*int32)(unsafe.Add(a, uint32(bg+16)))
	df = aj + 76
	bh = ov
	goto dn
do:
	m.StepsLeft = b - 1
	Fn4482(m, df, bh)
	a = m.M
	b = m.StepsLeft
	ox = m.G1
	if ox == 1 {
		d = bg
		e = df
		f = bh
		g = aj
		h = c9
		i = da
		j = db
		k = dc
		l = dd
		n = de
		o = 36
		goto a
	}
	goto dp
dq:
	ii = *(*int32)(unsafe.Add(a, uint32(bg+12)))
	if ii == 0 {
		s = aj
		goto b
	}
	dg = ii
	dh = aj + 76
	goto dr
ds:
	m.StepsLeft = b - 1
	Fn4482(m, dh, dg)
	a = m.M
	b = m.StepsLeft
	oA = m.G1
	if oA == 1 {
		d = dg
		e = dh
		f = bh
		g = aj
		h = c9
		i = da
		j = db
		k = dc
		l = dd
		n = de
		o = 37
		goto a
	}
	goto dt
dv:
	oD = *(*int32)(unsafe.Add(a, uint32(bi+12)))
	dp = au + 76
	bj = oD
	goto dw
dx:
	m.StepsLeft = b - 1
	Fn4482(m, dp, bj)
	a = m.M
	b = m.StepsLeft
	oF = m.G1
	if oF == 1 {
		d = bi
		e = dp
		f = bj
		g = au
		h = dj
		i = dk
		j = dl
		k = dm
		l = dn
		n = do
		o = 38
		goto a
	}
	goto dy
dz:
	oH = *(*int32)(unsafe.Add(a, uint32(bi+16)))
	dq = oH
	dr = au + 76
	goto dA
dB:
	m.StepsLeft = b - 1
	Fn4482(m, dr, dq)
	a = m.M
	b = m.StepsLeft
	oJ = m.G1
	if oJ == 1 {
		d = dq
		e = dr
		f = bj
		g = au
		h = dj
		i = dk
		j = dl
		k = dm
		l = dn
		n = do
		o = 39
		goto a
	}
	goto dC
dE:
	oM = *(*int32)(unsafe.Add(a, uint32(bk+12)))
	dz = av + 76
	bl = oM
	goto dF
dG:
	m.StepsLeft = b - 1
	Fn4482(m, dz, bl)
	a = m.M
	b = m.StepsLeft
	oO = m.G1
	if oO == 1 {
		d = bk
		e = dz
		f = bl
		g = av
		h = dt
		i = du
		j = dv
		k = dw
		l = dx
		n = dy
		o = 40
		goto a
	}
	goto dH
dI:
	oQ = *(*int32)(unsafe.Add(a, uint32(bk+16)))
	dA = oQ
	dB = av + 76
	goto dJ
dK:
	m.StepsLeft = b - 1
	Fn4482(m, dB, dA)
	a = m.M
	b = m.StepsLeft
	oS = m.G1
	if oS == 1 {
		d = dA
		e = dB
		f = bl
		g = av
		h = dt
		i = du
		j = dv
		k = dw
		l = dx
		n = dy
		o = 41
		goto a
	}
	goto dL
dN:
	oV = m.G1
	if oV == 2 {
		goto f8
	}
	dH = P
f9:
	o2 = m.G1
	if o2 == 2 {
		goto ga
	}
	fx = 0
gb:
	o9 = m.G1
	in = 0
	if base.B2i32(o9 == in)|base.B2i32(fx == in) != 0 {
		goto gc
	}
	aP = dH
gd:
	pc = m.G1
	if base.B2i32(pc == 0)&(aP&1) != 0 {
		goto ge
	}
	pd = m.G1
	if base.B2i32(pd == 0)|base.B2i32(fx == 1) != 0 {
		goto gf
	}
	ip = aP
gg:
	pg = m.G1
	if pg == 0 {
		goto gh
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	pr = m.G1
	if pr == 1 {
		d = P
		e = fu
		f = fv
		g = Q
		h = fw
		i = dC
		j = dD
		k = dE
		l = dF
		n = dG
		o = 42
		goto a
	}
	dI = fy
	goto dO
f8:
	oW = m.G2
	oX = m.G2
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	*(*int32)(unsafe.Add(a, uint32(oW))) = oY - 4
	oZ = m.G2
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	dH = o1
	goto f9
w:
	ph = m.G2
	pi = *(*int32)(unsafe.Add(a, uint32(ph)))
	*(*int32)(unsafe.Add(a, uint32(pi))) = ir
	pj = m.G2
	pk = m.G2
	pl = *(*int32)(unsafe.Add(a, uint32(pk)))
	is = 4
	*(*int32)(unsafe.Add(a, uint32(pj))) = pl + is
	pm = m.G2
	pn = *(*int32)(unsafe.Add(a, uint32(pm)))
	*(*int32)(unsafe.Add(a, uint32(pn))) = iq
	po = m.G2
	pp = m.G2
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	*(*int32)(unsafe.Add(a, uint32(po))) = pq + is
	fy = 0
	goto q
ga:
	o3 = m.G2
	o4 = m.G2
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	*(*int32)(unsafe.Add(a, uint32(o3))) = o5 - 4
	o6 = m.G2
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)))
	fx = o8
	goto gb
gc:
	m.StepsLeft = b - 1
	pa = Fn7865(m, dH)
	a = m.M
	b = m.StepsLeft
	pb = m.G1
	if pb == 1 {
		iq = dH
		ir = 0
		goto w
	}
	aP = pa
	goto gd
ge:
	fy = aP >> 1
	goto q
gf:
	m.StepsLeft = b - 1
	pe = Fn5870(m, aP)
	a = m.M
	b = m.StepsLeft
	io = 1
	pf = m.G1
	if pf == io {
		iq = aP
		ir = io
		goto w
	}
	ip = pe
	goto gg
gh:
	fy = ip
	goto q
dP:
	pt = int32(*(*uint16)(unsafe.Add(a, uint32(P)+1)))
	if pt&4064 != 0 {
		goto gi
	}
	pu = *(*int32)(unsafe.Add(a, uint32(P+20)))
	it = pu
gj:
	fz = it
	dJ = base.B2i32(dI <= 0)
	goto dQ
gi:
	it = P + 16
	goto gj
dR:
	if dJ != 0 {
		iC = fz
		fB = dI
		fC = dJ
		fD = dC
		fE = dD
		fF = dE
		fG = dF
		fH = dG
		goto ea
	}
	pw = *(*int32)(unsafe.Add(a, uint32(Q)+80))
	px = *(*int32)(unsafe.Add(a, uint32(Q)+76))
	bm = px
	aw = pw
	goto dS
dU:
	iw = *(*int32)(unsafe.Add(a, uint32(aQ)))
	dK = base.B2i32(iw == 0)
	ak = iw
	goto dV
dW:
	if dK != 0 {
		bo = dK
		bp = aR
		bq = aS
		goto m
	}
	ix = ak & 3
	if ix != 0 {
		bo = ix
		bp = aR
		bq = aS
		goto m
	}
	pA = *(*int32)(unsafe.Add(a, uint32(aw)))
	aa = pA
	goto dX
dY:
	iy = pB
	goto dZ
d0:
	pC = m.G1
	if base.B2i32(pC == 0)|base.B2i32(aO == 43) != 0 {
		goto gk
	}
gl:
	pE = m.G1
	if pE == 0 {
		bo = aa
		bp = aR
		bq = aS
		goto m
	}
	goto d1
gk:
	m.StepsLeft = b - 1
	Fn4481(m, bm, ak)
	a = m.M
	b = m.StepsLeft
	pD = m.G1
	if pD == 1 {
		d = P
		e = aQ
		f = bn
		g = Q
		h = bm
		i = aa
		j = ak
		k = aw
		l = aR
		n = aS
		o = 43
		goto a
	}
	goto gl
d2:
	*(*int32)(unsafe.Add(a, uint32(aw))) = 0
	pG = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	pH = *(*int32)(unsafe.Add(a, uint32(aa)))
	dL = pH
	dM = pG
	goto d3
d4:
	m.StepsLeft = b - 1
	m.T0[dM].(func(*base.Module, int32, int32))(m, ak, dL)
	a = m.M
	b = m.StepsLeft
	pJ = m.G1
	if pJ == 1 {
		d = P
		e = aQ
		f = bn
		g = Q
		h = bm
		i = aa
		j = ak
		k = aw
		l = dL
		n = dM
		o = 44
		goto a
	}
	goto d5
d6:
	*(*int32)(unsafe.Add(a, uint32(aw))) = aa
	goto d7
d8:
	iz = aQ + 4
	fA = bn - 1
	if fA != 0 {
		aQ = iz
		bn = fA
		iu = bo
		iv = ak
		aR = bp
		aS = bq
		goto dT
	}
	iA = iz
	iB = fA
	goto d9
eb:
	pN = *(*int32)(unsafe.Add(a, uint32(P+12)))
	dN = pN
	dO = Q + 76
	goto ec
ed:
	m.StepsLeft = b - 1
	Fn4482(m, dO, dN)
	a = m.M
	b = m.StepsLeft
	pP = m.G1
	if pP == 1 {
		d = dN
		e = dO
		f = fB
		g = Q
		h = fC
		i = fD
		j = fE
		k = fF
		l = fG
		n = fH
		o = 45
		goto a
	}
	goto ee
eg:
	*(*int32)(unsafe.Add(a, uint32(br)+16)) = fI
	dP = br + 16
	goto eh
ei:
	m.StepsLeft = b - 1
	Fn3982(m, 16934839, dP)
	a = m.M
	b = m.StepsLeft
	pT = m.G1
	if pT == 1 {
		d = dP
		e = fJ
		f = fK
		g = br
		h = fM
		i = fN
		j = fO
		k = fP
		l = fQ
		n = fR
		o = 46
		goto a
	}
	goto ej
ek:
	base.Wasm_trap_unreachable()
	for {
	}
em:
	*(*int32)(unsafe.Add(a, uint32(bs)+32)) = fS
	dQ = bs + 32
	goto en
eo:
	m.StepsLeft = b - 1
	Fn3982(m, 16928376, dQ)
	a = m.M
	b = m.StepsLeft
	pX = m.G1
	if pX == 1 {
		d = dQ
		e = fT
		f = fU
		g = bs
		h = fW
		i = fX
		j = fY
		k = fZ
		l = f0
		n = f1
		o = 47
		goto a
	}
	goto ep
eq:
	base.Wasm_trap_unreachable()
	for {
	}
es:
	*(*int32)(unsafe.Add(a, uint32(bt)+48)) = f2
	dR = bt + 48
	goto et
eu:
	m.StepsLeft = b - 1
	Fn3982(m, 16929222, dR)
	a = m.M
	b = m.StepsLeft
	p1 = m.G1
	if p1 == 1 {
		d = dR
		e = f3
		f = f4
		g = bt
		h = f6
		i = f7
		j = f8
		k = f9
		l = ga
		n = gb
		o = 48
		goto a
	}
	goto ev
ew:
	base.Wasm_trap_unreachable()
	for {
	}
ey:
	p4 = *(*int32)(unsafe.Add(a, uint32(ab)+76))
	dZ = p4
	goto ez
eA:
	d0 = 0
	p6 = m.G1
	if p6 == 2 {
		goto gm
	}
	bx = dZ
	R = bu
	iE = d0
	iF = d0
	iG = d0
gn:
	qg = m.G1
	if qg == 2 {
		goto gp
	}
	iH = d0
gq:
	qn = m.G1
	if qn == 0 {
		goto gr
	}
	by = iE
	gc = iF
gs:
	qp = m.G1
	if qp == 0 {
		goto gt
	}
	gd = bx
	ac = by
	ge = gc
	gf = iG
gu:
	qs = m.G1
	iK = 0
	if base.B2i32(qs == iK)|base.B2i32(iH == iK) != 0 {
		goto gv
	}
	gg = gd
gw:
	qv = m.G1
	if qv == 0 {
		goto gx
	}
	iM = ac
gy:
	S = iM
c:
	qy = m.G1
	if qy == 0 {
		goto gz
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	qI = m.G1
	if qI == 1 {
		d = bu
		e = dZ
		f = bv
		g = ab
		h = dT
		i = dU
		j = dV
		k = dW
		l = dX
		n = dY
		o = 49
		goto a
	}
	d2 = iN
	goto eB
gm:
	p7 = m.G2
	p8 = m.G2
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)))
	*(*int32)(unsafe.Add(a, uint32(p7))) = p9 - 20
	qa = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(qa)))
	qb = *(*int32)(unsafe.Add(a, uint32(bw)))
	qc = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	qd = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	qe = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	qf = *(*int32)(unsafe.Add(a, uint32(bw)+16))
	bx = qb
	R = qc
	iE = qf
	iF = qd
	iG = qe
	goto gn
gA:
	qz = m.G2
	qA = *(*int32)(unsafe.Add(a, uint32(qz)))
	*(*int32)(unsafe.Add(a, uint32(qA))) = 0
	qB = m.G2
	qC = m.G2
	qD = *(*int32)(unsafe.Add(a, uint32(qC)))
	*(*int32)(unsafe.Add(a, uint32(qB))) = qD + 4
	qE = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(qE)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = gd
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = ge
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = gf
	*(*int32)(unsafe.Add(a, uint32(bA)+16)) = ac
	qF = m.G2
	qG = m.G2
	qH = *(*int32)(unsafe.Add(a, uint32(qG)))
	*(*int32)(unsafe.Add(a, uint32(qF))) = qH + 20
	iN = 0
	goto x
gp:
	qh = m.G2
	qi = m.G2
	qj = *(*int32)(unsafe.Add(a, uint32(qi)))
	*(*int32)(unsafe.Add(a, uint32(qh))) = qj - 4
	qk = m.G2
	ql = *(*int32)(unsafe.Add(a, uint32(qk)))
	qm = *(*int32)(unsafe.Add(a, uint32(ql)))
	iH = qm
	goto gq
gr:
	qo = *(*int32)(unsafe.Add(a, uint32(bx+536)))
	by = 0
	gc = base.B2i32(uint32(R) < uint32(qo))
	goto gs
gt:
	if gc != 0 {
		S = by
		goto c
	}
	if R&3 != 0 {
		S = by
		goto c
	}
	qq = *(*int32)(unsafe.Add(a, uint32(bx+540)))
	if uint32(qq) < uint32(R) {
		S = by
		goto c
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(bx+524)))
	iI = 0
	if d1 != 0 {
		goto gB
	}
	iJ = iI
gC:
	gd = d1
	ac = iI
	ge = d1 + 8
	gf = iJ
	goto gu
gB:
	qr = *(*int32)(unsafe.Add(a, uint32(d1)))
	iJ = qr
	goto gC
gv:
	m.StepsLeft = b - 1
	qt = Fn9806(m, R, ge, gf, 4, 2505)
	a = m.M
	b = m.StepsLeft
	qu = m.G1
	if qu == 1 {
		goto gA
	}
	gg = qt
	goto gw
gx:
	if gg == 0 {
		S = ac
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(gg)))
	if bz == 0 {
		S = ac
		goto c
	}
	iL = int32(*(*uint16)(unsafe.Add(a, uint32(bz+18))))
	if iL == 0 {
		S = ac
		goto c
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bz+4)))
	if uint32(R) < uint32(gh) {
		S = ac
		goto c
	}
	qw = int32(*(*uint16)(unsafe.Add(a, uint32(bz+16))))
	if uint32(qw*iL+gh) <= uint32(R) {
		S = ac
		goto c
	}
	iX = *(*int64)(unsafe.Add(a, uint32(bz+8)))
	if uint64(iX) <= uint64(iX*base.I64_extend_i32_u(R-gh)&281474976710655) {
		S = ac
		goto c
	}
	qx = *(*int32)(unsafe.Add(a, uint32(R)))
	iM = int32(base.Ui32(int32(-1610612738)) >> (uint(qx) % 32))
	goto gy
gz:
	iN = S & 1
	goto x
eC:
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = bu
	*(*int32)(unsafe.Add(a, uint32(ab))) = bv
	if d2 != 0 {
		goto gD
	}
	gi = 16797832
gE:
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = gi
	gj = gi
	goto eD
gD:
	gi = 16798216
	goto gE
eE:
	m.StepsLeft = b - 1
	Fn3982(m, 16819357, ab)
	a = m.M
	b = m.StepsLeft
	qL = m.G1
	if qL == 1 {
		d = gj
		e = d2
		f = bv
		g = ab
		h = dT
		i = dU
		j = dV
		k = dW
		l = dX
		n = dY
		o = 50
		goto a
	}
	goto eF
eG:
	base.Wasm_trap_unreachable()
	for {
	}
eI:
	gl = iO
	goto eJ
eK:
	m.StepsLeft = b - 1
	Fn4930(m, gl, gk, 0)
	a = m.M
	b = m.StepsLeft
	qP = m.G1
	if qP == 1 {
		d = gk
		e = gl
		f = iP
		g = d3
		h = iR
		i = iS
		j = iT
		k = iU
		l = iV
		n = iW
		o = 51
		goto a
	}
	goto eL
eM:
	m.G0 = s + 96
	goto eN
}
