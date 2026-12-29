package p46

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p36"
	"unsafe"
)

func Fn916(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var a6, si, sj, sk, sl, sm, aC, sn, so, sp, sq, sr, ss, st, su, sv int32
	var sw, b, bP, lB, lC, cI, I, ab, w, g, lD, sx, sy, sz, sA, sB int32
	var sC, sD, f, sE, sF, lE, sG, eK, eL, e, sH, sI, eM, sJ, lF, sK int32
	var sL, lG, hK, hL, sM, sN, dL, sO, sP, hM, sQ, sR, hN, sS, dM, sT int32
	var sU, eN, sV, sW, sX, sY, sZ, s0, s1, hO, s2, s3, s4, eO, hP, hQ int32
	var s5, s6, s7, s8, s9, ta, tb, tc, lH, lI, td, te, lJ, tf, tg, th int32
	var ti, tj, tk, tl, hR, tm, tn, to, lK, tp, hS, tq, dN, tr, eP, ts int32
	var lL, lM, lN, tt, eQ, eR, dO, tu, lO, tv, eS, eT, tw, tx, ty, tz int32
	var tA, tB, hT, tC, tD, tE, eU, hU, hV, tF, tG, tH, tI, tJ, tK, tL int32
	var tM, lP, lQ, tN, tO, lR, tP, tQ, tR, tS, tT, tU, tV, hW, tW, tX int32
	var tY, lS, tZ, hX, t0, lT, hY, t1, lU, t2, eV, dP, t3, t4, lV, lW int32
	var lX, hZ, h0, t5, t6, t7, h1, t8, lY, lZ, t9, l2, l3, l4, bQ, ua int32
	var dQ, h2, ub, h3, uc, h4, l5, l6, dR, h5, cJ, cK, ud, ue, l7, uf int32
	var h6, eW, t, ug, uh, l8, ui, eX, uj, uk, ul, eY, um, un, l9, ma int32
	var bR, uo, bS, dS, h7, eZ, mb, up, mc, md, me, mf, mg, mh, cL, e0 int32
	var dT, dU, dV, uq, mi, mj, a7, aD, cg, ur, mk, cM, cN, us, ut, e1 int32
	var uu, uv, ml, mm, mn, h8, h9, e2, uw, ux, uy, e3, uz, uA, mo, mp int32
	var mq, a8, uB, ch, dW, mr, ms, uC, mt, mu, uD, mv, ia, mw, mx, my int32
	var mz, mA, a9, aE, dX, dY, aF, aG, uE, mB, cO, ib, uF, mC, mD, mE int32
	var e4, uG, mF, e5, mG, uH, mH, uI, e6, e7, ic, id, uJ, uK, uL, uM int32
	var uN, uO, ie, uP, uQ, uR, e8, ig, ih, uS, uT, uU, uV, uW, uX, uY int32
	var uZ, mI, mJ, u0, u1, mK, u2, u3, u4, u5, u6, u7, u8, ii, u9, va int32
	var vb, mL, vc, ij, vd, ik, e9, il, J, ve, mM, vf, fa, dZ, vg, vh int32
	var mN, mO, mP, im, in, vi, vj, vk, io, vl, mQ, ip, vm, mR, mS, mT int32
	var ba, vn, ci, iq, vo, mU, mV, vp, mW, mX, mY, mZ, ir, cP, d0, fb int32
	var cj, vq, vr, fc, vs, vt, m0, m1, m2, is, it, fd, vu, vv, vw, fe int32
	var vx, vy, m3, m4, m5, bb, vz, ck, d1, m6, m7, vA, m8, m9, vB, na int32
	var nb, nc, nd, ne, nf, ng, aH, aI, bT, d2, aJ, aK, vC, iu, vD, nh int32
	var ni, vE, ff, vF, nj, fg, nk, vG, nl, vH, fh, fi, iv, iw, vI, vJ int32
	var vK, vL, vM, vN, ix, vO, vP, vQ, fj, iy, iz, vR, vS, vT, vU, vV int32
	var vW, vX, vY, nm, nn, vZ, v0, no, v1, v2, v3, v4, v5, v6, v7, iA int32
	var v8, v9, wa, np, wb, iB, wc, iC, fk, iD, K, wd, nq, we, fl, d3 int32
	var wf, wg, nr, ns, nt, iE, iF, wh, wi, wj, iG, wk, nu, iH, wl, nv int32
	var nw, nx, bc, wm, cl, iI, wn, ny, nz, wo, nA, nB, nC, nD, iJ, cQ int32
	var d4, fm, cm, wp, wq, fn, wr, ws, nE, nF, nG, iK, iL, fo, wt, wu int32
	var wv, fp, ww, wx, nH, nI, nJ, bd, wy, cn, d5, nK, nL, wz, nM, nN int32
	var wA, nO, nP, nQ, nR, nS, nT, nU, aL, aM, bU, d6, aN, aO, wB, iM int32
	var wC, nV, nW, wD, fq, wE, nX, fr, nY, wF, nZ, wG, fs, ft, iN, iO int32
	var wH, wI, wJ, wK, wL, wM, iP, wN, wO, wP, fu, iQ, iR, wQ, wR, wS int32
	var wT, wU, wV, wW, wX, n0, n1, wY, wZ, n2, w0, w1, w2, w3, w4, w5 int32
	var w6, iS, w7, w8, w9, n3, xa, iT, xb, iU, fv, iV, L, xc, n4, xd int32
	var fw, d7, xe, xf, n5, n6, n7, iW, iX, xg, xh, xi, iY, xj, n8, iZ int32
	var xk, n9, oa, ob, be, xl, co, i0, xm, oc, od, xn, oe, of, og, oh int32
	var i1, oi, cR, i2, i3, xo, fx, oj, ok, ol, om, fy, i4, fz, d8, d9 int32
	var ea, xp, xq, eb, on, xr, i5, xs, xt, xu, xv, xw, i6, xx, xy, xz int32
	var ak, oo, op, xA, xB, xC, xD, xE, xF, xG, oq, xH, or, xI, fA, i7 int32
	var xJ, xK, os, xL, fB, xM, ot, xN, xO, i8, xP, xQ, ou, fC, ov, xR int32
	var i9, ow, xS, xT, ox, fD, xU, xV, xW, xX, xY, xZ, x0, ja, x1, x2 int32
	var x3, jb, x4, cp, x5, x6, oy, x7, oz, x8, jc, jd, x9, ya, yb, je int32
	var yc, fE, bV, jf, yd, oA, oB, oC, v, oD, oE, oF, oG, oH, oI, ye int32
	var oJ, ec, al, F, bf, am, an, yf, jg, yg, oK, oL, oM, yh, oN, fF int32
	var oO, yi, oP, yj, jh, fG, fH, yk, yl, ym, yn, yo, yp, ji, yq, yr int32
	var ys, fI, jj, jk, yt, yu, yv, yw, yx, yy, yz, yA, oQ, oR, yB, yC int32
	var oS, yD, yE, yF, yG, yH, yI, yJ, jl, yK, yL, yM, oT, yN, jm, yO int32
	var R, jn, ed, jo, yP, oU, yQ, fJ, ee, yR, yS, oV, oW, oX, jp, jq int32
	var yT, yU, yV, jr, yW, oY, oZ, yX, o0, o1, o2, bg, yY, cS, js, yZ int32
	var o3, o4, jt, o5, o6, fK, ju, jv, fL, o7, jw, jx, jy, y0, o8, z int32
	var cT, ac, bh, fM, ef, cU, bi, y1, y2, fN, y3, y4, y5, o9, jz, y6 int32
	var y7, pa, y8, cq, jA, y9, jB, jC, fO, fP, fQ, fR, za, zb, zc, fS int32
	var zd, ze, zf, jD, zg, aP, eg, pb, jE, jF, jG, zh, pc, zi, zj, pd int32
	var jH, zk, zl, pe, zm, jI, fT, cV, jJ, fU, jK, fV, fW, fX, fY, fZ int32
	var f0, zn, pf, pg, ph, pi, eh, f1, f2, f3, f4, f5, f6, f7, f8, f9 int32
	var ga, zo, gb, zp, zq, zr, zs, zt, ei, zu, zv, zw, zx, zy, cW, ej int32
	var pj, pk, pl, zz, zA, zB, zC, zD, zE, zF, jL, zG, zH, pm, zI, zJ int32
	var ek, gc, jM, zK, pn, zL, zM, jN, zN, zO, zP, jO, jP, zQ, jQ, zR int32
	var zS, zT, zU, zV, po, pp, pq, zW, zX, zY, zZ, z0, z1, el, z2, z3 int32
	var z4, z5, z6, D, aQ, pr, cX, cY, cZ, c0, c1, c2, c3, cr, z7, gd int32
	var z8, z9, ps, jR, jS, Aa, pt, Ab, Ac, Ad, Ae, Af, jT, Ag, Ah, Ai int32
	var aR, jU, pu, Aj, Ak, Al, Am, An, Ao, Ap, pv, Aq, pw, Ar, px, As int32
	var jV, jW, At, py, Au, ge, jX, Av, pz, pA, Aw, Ax, pB, Ay, Az, AA int32
	var AB, AC, AD, AE, jY, AF, AG, AH, AI, AJ, pC, AK, AL, AM, pD, jZ int32
	var AN, AO, pE, AP, pF, AQ, pG, AR, j0, gf, AS, AT, AU, gg, AV, AW int32
	var AX, j1, AY, d, bW, bX, bY, bZ, b0, A, b1, b2, b3, B, AZ, j2 int32
	var pH, pI, pJ, x, S, T, c4, u, y, G, C, A0, j3, A1, A2, j4 int32
	var pK, gh, gi, A3, pL, gj, pM, A4, pN, A5, gk, gl, gm, em, A6, A7 int32
	var A8, A9, Ba, Bb, j5, Bc, Bd, Be, gn, j6, j7, Bf, Bg, Bh, Bi, Bj int32
	var Bk, Bl, Bm, pO, pP, Bn, Bo, pQ, Bp, Bq, Br, Bs, Bt, Bu, Bv, j8 int32
	var Bw, Bx, By, pR, Bz, gp, BA, j9, aS, c5, gq, BB, pS, pT, BC, gr int32
	var gs, BD, BE, pU, pV, pW, ka, gt, BF, BG, BH, kb, BI, pX, pY, BJ int32
	var pZ, b4, p0, BK, kc, kd, BL, BM, p1, gu, c6, BN, gv, gw, gx, p2 int32
	var BO, p3, p4, p5, BP, p6, ke, BQ, BR, p7, p8, BS, kf, en, c7, gy int32
	var eo, ep, BT, p9, gz, BU, BV, BW, BX, BY, BZ, kg, B0, B1, B2, gA int32
	var kh, ki, B3, B4, B5, B6, B7, B8, B9, Ca, qa, qb, Cb, Cc, qc, Cd int32
	var Ce, Cf, Cg, Ch, Ci, Cj, kj, Ck, Cl, Cm, qd, Cn, kk, Co, Cp, qe int32
	var gB, kl, Cq, qf, qg, Cr, gC, gD, gE, Cs, qh, Ct, gF, gG, Cu, Cv int32
	var Cw, Cx, Cy, Cz, km, CA, CB, CC, gH, kn, ko, CD, CE, CF, CG, CH int32
	var CI, CJ, CK, qi, qj, CL, CM, qk, CN, CO, CP, CQ, CR, CS, CT, kp int32
	var CU, CV, CW, ql, CX, kq, CY, kr, qm, CZ, qn, cs, U, gI, ks, bj int32
	var H, C0, C1, gJ, gK, c8, gL, C2, kt, C3, qo, qp, qq, qr, C4, gM int32
	var gN, C5, C6, qs, qt, qu, ku, gO, C7, C8, C9, gP, Da, Db, qv, qw int32
	var b5, Dc, gQ, kv, Dd, De, qx, c9, da, Df, gR, kw, gS, Dg, kx, Dh int32
	var qy, qz, Di, qA, qB, Dj, ky, eq, aT, gT, er, Dk, qC, gU, Dl, Dm int32
	var Dn, Do, Dp, Dq, kz, Dr, Ds, Dt, gV, kA, kB, Du, Dv, Dw, Dx, Dy int32
	var Dz, DA, DB, qD, qE, DC, DD, qF, DE, DF, DG, DH, DI, DJ, DK, kC int32
	var DL, DM, DN, qG, DO, kD, DP, DQ, qH, gW, kE, DR, qI, qJ, DS, gX int32
	var gY, gZ, DT, qK, DU, g0, g1, DV, DW, DX, DY, DZ, D0, kF, D1, D2 int32
	var D3, g2, kG, kH, D4, D5, D6, D7, D8, D9, Ea, Eb, qL, qM, Ec, Ed int32
	var qN, Ee, Ef, Eg, Eh, Ei, Ej, Ek, kI, El, Em, En, qO, Eo, kJ, Ep int32
	var qP, qQ, Eq, kK, qR, kL, g3, kM, kN, kO, kP, Er, qS, es, ao, et int32
	var ct, ap, aq, ar, Es, qT, Et, kQ, eu, Eu, Ev, qU, Ew, g4, Ex, Ey int32
	var Ez, g5, EA, EB, qV, qW, bk, qX, EC, db, kR, ED, qY, qZ, kS, q0 int32
	var q1, kT, kU, kV, kW, kX, kY, kZ, EE, q2, dc, dd, de, df, dg, dh int32
	var di, EF, EG, EH, EI, q3, q4, q5, N, V, as, ad, W, X, Y, Z int32
	var EJ, b6, EK, q6, EL, g6, q7, q8, q9, ra, rb, cu, b7, cv, cw, cx int32
	var cy, cz, cA, EM, O, dj, bl, bm, dk, at, bn, bo, bp, bq, br, EN int32
	var ev, EO, EP, rc, rd, re, EQ, g7, rf, rg, rh, ri, ae, dl, au, aU int32
	var dm, dn, aV, b8, aW, cB, af, ER, rj, rk, ES, ET, do, dp, dq, EU int32
	var rl, EV, EW, EX, k0, EY, cC, EZ, g8, g9, ha, E0, E1, E2, hb, E3 int32
	var E4, E5, k1, E6, P, dr, bs, bt, ds, av, bu, bv, bw, bx, by, E7 int32
	var ew, E8, E9, rm, rn, ro, Fa, hc, rp, rq, rr, rs, ag, dt, aw, aX int32
	var du, dv, aY, b9, aZ, cD, ah, Fb, rt, ru, Fc, Fd, dw, dx, dy, Fe int32
	var rv, Ff, Fg, Fh, k2, Fi, cE, Fj, hd, he, hf, Fk, Fl, Fm, hg, Fn int32
	var Fo, Fp, k3, Fq, Q, dz, bz, bA, dA, ax, bB, bC, bD, bE, bF, Fr int32
	var ex, Fs, Ft, rw, rx, ry, Fu, hh, rz, rA, rB, rC, ai, dB, ay, a0 int32
	var dC, dD, a1, ca, a2, cF, aj, Fv, rD, rE, Fw, Fx, dE, dF, dG, Fy int32
	var rF, Fz, FA, FB, k4, FC, cG, FD, hi, hj, hk, FE, FF, FG, hl, FH int32
	var FI, FJ, k5, FK, a3, cb, a4, bG, bH, bI, bJ, bK, bL, bM, az, FL int32
	var hm, FM, k6, FN, FO, FP, FQ, FR, ey, FS, FT, FU, FV, FW, ez, hn int32
	var eA, rG, k7, FX, FY, FZ, F0, F1, F2, F3, ho, F4, F5, k8, eB, F6 int32
	var rH, F7, F8, hp, F9, Ga, Gb, eC, hq, Gc, rI, Gd, Ge, rJ, Gf, k9 int32
	var Gg, la, Gh, Gi, rK, Gj, Gk, Gl, Gm, Gn, lb, lc, ld, le, Go, Gp int32
	var Gq, Gr, Gs, Gt, eD, Gu, Gv, Gw, Gx, E, rL, rM, hr, dH, cc, cd int32
	var ce, cH, bN, aa, Gy, rN, Gz, rO, hs, lf, GA, rP, ht, hu, GB, GC int32
	var GD, cf, GE, hv, GF, GG, rQ, GH, rR, rS, rT, GI, eE, lg, dI, GJ int32
	var rU, GK, GL, GM, GN, GO, lh, GP, GQ, GR, hw, li, rV, GS, GT, GU int32
	var GV, GW, GX, GY, rW, GZ, G3, lj, G4, rX, G5, G6, rY, G7, G8, G9 int32
	var Ha, Hb, Hc, Hd, lk, He, Hf, Hg, rZ, Hh, eF, Hi, bO, Hj, hx, Hk int32
	var hy, Hl, r0, hz, Hm, ll, dJ, r1, r2, r3, r4, lm, r5, r6, r7, ln int32
	var r8, r9, Hn, eG, sa, Ho, hA, eH, eI, Hp, sb, Hq, Hr, Hs, Ht, Hu int32
	var hB, Hv, Hw, Hx, Hy, hC, lo, lp, sc, Hz, HA, HB, HC, HD, HE, HF int32
	var sd, HG, HH, lq, HI, se, HJ, HK, sf, HL, HM, HN, HO, HP, HQ, HR int32
	var hD, HS, HT, HU, sg, HV, lr, HW, HX, hE, HY, HZ, H0, H1, eJ, hF int32
	var hG, hH, hI, hJ, H2, H3, H4, ls, H5, dK, lt, lu, lv, lw, lx, ly int32
	var lz, H6, H7, H8, lA, H9, Ia, Ib, sh, aA, aB, Ic, h, i, j, k int32
	var l, n, o, p, q, r, s, Id, Ie, If, Ig, Ih, Ii, a5, Ij, Ik int32
	var Il int32
	var Im float64
	_, _, _, _, _ = zR, Gj, GG, HZ, Im
	a6 = 0
	si = m.G1
	if si == 2 {
		goto az
	}
	b = l0
	bP = l1
	lB = a6
	lC = a6
	cI = a6
	I = a6
	ab = a6
	w = a6
	g = a6
	lD = a6
aA:
	sx = m.G1
	if sx == 2 {
		goto aB
	}
	f = a6
aC:
	sE = m.G1
	if sE == 0 {
		goto aD
	}
	eK = lB
	eL = lC
	e = lD
aE:
	sH = m.G1
	if sH == 0 {
		goto aF
	}
	eM = eK
aG:
	sJ = m.G1
	lF = 0
	if base.B2i32(sJ == lF)|base.B2i32(f == lF) != 0 {
		goto aH
	}
	lG = eL
aI:
	hK = eM
	hL = lG
aJ:
	sM = m.G1
	if sM == 0 {
		goto aK
	}
	dL = hL
aL:
	sO = m.G1
	if sO == 0 {
		goto aM
	}
aN:
	sP = m.G1
	if base.B2i32(sP == 0)|base.B2i32(f == 1) != 0 {
		goto aO
	}
	hN = dL
aP:
	sS = m.G1
	if sS == 0 {
		goto aQ
	}
aR:
	dM = hN
aS:
	sT = m.G1
	if sT == 0 {
		goto aT
	}
	eN = hK
aU:
	sV = m.G1
	if sV == 0 {
		goto aV
	}
aW:
	sW = m.G1
	if base.B2i32(sW == 0)|base.B2i32(f == 2) != 0 {
		goto aX
	}
	hS = dM
aY:
	tq = m.G1
	if tq == 0 {
		goto aZ
	}
a0:
	dN = hS
a1:
	tr = m.G1
	if tr != 0 {
		goto a2
	}
	eP = bP - 43
a3:
	ts = m.G1
	if ts == 0 {
		goto a4
	}
	eQ = bP
	eR = eP
	dO = cI
a5:
	tu = m.G1
	if tu == 0 {
		goto a6
	}
	eS = eQ
	eT = eR
a7:
	tw = m.G1
	if base.B2i32(tw == 0)|base.B2i32(f == 3) != 0 {
		goto a8
	}
	hX = eS
a9:
	t0 = m.G1
	if t0 == 0 {
		goto ba
	}
bb:
	lT = hX
	hY = eT
bc:
	t1 = m.G1
	if t1 == 0 {
		goto bd
	}
	eV = lT
	dP = dN
be:
	t3 = m.G1
	if t3 == 0 {
		goto bf
	}
	h0 = eV
bg:
	t5 = m.G1
	if base.B2i32(t5 == 0)|base.B2i32(f == 4) != 0 {
		goto bh
	}
	h1 = h0
bi:
	t8 = m.G1
	if t8 == 0 {
		goto bj
	}
	l2 = h1
	l3 = dP
bk:
	l4 = l2
	bQ = l3
bl:
	ua = m.G1
	if ua == 0 {
		goto bm
	}
	dR = l4
	h5 = hY
	cJ = bQ
	cK = dO
E:
	ud = m.G1
	if ud == 0 {
		goto bn
	}
	h6 = dR
	eW = h5
	t = ab
bo:
	ug = m.G1
	if ug == 0 {
		goto bp
	}
	eX = h6
bq:
	uj = m.G1
	if base.B2i32(uj == 0)|base.B2i32(f == 5) != 0 {
		goto br
	}
	eY = eW
bs:
	um = m.G1
	if um == 0 {
		goto bt
	}
	l9 = eY
bu:
	ma = eX
	bR = l9
bv:
	uo = m.G1
	if uo == 0 {
		goto bw
	}
	me = ma
	mf = cJ
	mg = cK
	mh = I
bx:
	cL = me
	e0 = bR
	dT = mf
	dU = mg
	dV = mh
y:
	uq = m.G1
	if uq == 0 {
		goto by
	}
	mi = cL
	mj = e0
	a7 = dT
	aD = dU
	cg = dV
bz:
	ur = m.G1
	if ur == 0 {
		goto bA
	}
	cM = mi
	cN = mj
bB:
	us = m.G1
	if us == 0 {
		goto bC
	}
	e1 = cM
bD:
	uu = m.G1
	if uu == 0 {
		goto bE
	}
	h9 = e1
	e2 = cN
bF:
	uw = m.G1
	if base.B2i32(uw == 0)|base.B2i32(f == 6) != 0 {
		goto bG
	}
	e3 = h9
bH:
	uz = m.G1
	if uz == 0 {
		goto bI
	}
	mo = a7
bJ:
	mp = e3
	mq = e2
	a8 = mo
bK:
	uB = m.G1
	if uB == 0 {
		goto bL
	}
	mx = mp
	my = mq
	mz = aD
	mA = cg
bM:
	a9 = mx
	aE = my
	dX = a8
	dY = mz
	aF = mA
	aG = w
n:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	uE = m.G1
	if uE == 0 {
		goto bN
	}
	cO = dX
	ib = dY
bO:
	uF = m.G1
	if uF == 0 {
		goto bP
	}
	e6 = a9
	e7 = aE
	ic = cO
	id = ib
bQ:
	uJ = m.G1
	if base.B2i32(uJ == 0)|base.B2i32(f == 7) != 0 {
		goto bR
	}
	ij = e6
bS:
	vd = m.G1
	if vd == 0 {
		goto bT
	}
bU:
	ik = ij
	e9 = e7
	il = ic
	J = id
F:
	ve = m.G1
	if ve == 0 {
		goto bV
	}
	fa = ik
	dZ = il
bW:
	vg = m.G1
	if vg == 0 {
		goto bX
	}
	in = fa
bY:
	vi = m.G1
	if base.B2i32(vi == 0)|base.B2i32(f == 8) != 0 {
		goto bZ
	}
	io = in
b0:
	vl = m.G1
	if vl == 0 {
		goto b1
	}
	mR = io
	mS = dZ
b2:
	mT = mR
	ba = mS
b3:
	vn = m.G1
	if vn == 0 {
		goto b4
	}
	mZ = mT
	ir = e9
	cP = ba
	d0 = J
	fb = aF
	cj = aG
b5:
	vq = m.G1
	if vq == 0 {
		goto b6
	}
	fc = mZ
b7:
	vs = m.G1
	if vs == 0 {
		goto b8
	}
	it = fc
	fd = ir
b9:
	vu = m.G1
	if base.B2i32(vu == 0)|base.B2i32(f == 9) != 0 {
		goto ca
	}
	fe = it
cb:
	vx = m.G1
	if vx == 0 {
		goto cc
	}
	m3 = cP
cd:
	m4 = fe
	m5 = fd
	bb = m3
ce:
	vz = m.G1
	if vz == 0 {
		goto cf
	}
	nd = m4
	ne = m5
	nf = d0
	ng = fb
cg:
	aH = nd
	aI = ne
	bT = bb
	d2 = nf
	aJ = ng
	aK = cj
o:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	vC = m.G1
	if vC != 0 {
		goto ch
	}
	iu = base.B2i32(aH != 95)
ci:
	vD = m.G1
	if vD == 0 {
		goto cj
	}
	fh = aH
	fi = aI
	iv = bT
	iw = iu
ck:
	vI = m.G1
	if base.B2i32(vI == 0)|base.B2i32(f == 10) != 0 {
		goto cl
	}
	iB = fh
cm:
	wc = m.G1
	if wc == 0 {
		goto cn
	}
co:
	iC = iB
	fk = fi
	iD = iv
	K = iw
G:
	wd = m.G1
	if wd == 0 {
		goto cp
	}
	fl = iC
	d3 = iD
cq:
	wf = m.G1
	if wf == 0 {
		goto cr
	}
	iF = fl
cs:
	wh = m.G1
	if base.B2i32(wh == 0)|base.B2i32(f == 11) != 0 {
		goto ct
	}
	iG = iF
cu:
	wk = m.G1
	if wk == 0 {
		goto cv
	}
	nv = iG
	nw = d3
cw:
	nx = nv
	bc = nw
cx:
	wm = m.G1
	if wm == 0 {
		goto cy
	}
	nD = nx
	iJ = fk
	cQ = bc
	d4 = K
	fm = aJ
	cm = aK
cz:
	wp = m.G1
	if wp == 0 {
		goto cA
	}
	fn = nD
cB:
	wr = m.G1
	if wr == 0 {
		goto cC
	}
	iL = fn
	fo = iJ
cD:
	wt = m.G1
	if base.B2i32(wt == 0)|base.B2i32(f == 12) != 0 {
		goto cE
	}
	fp = iL
cF:
	ww = m.G1
	if ww == 0 {
		goto cG
	}
	nH = cQ
cH:
	nI = fp
	nJ = fo
	bd = nH
cI:
	wy = m.G1
	if wy == 0 {
		goto cJ
	}
	nR = nI
	nS = nJ
	nT = d4
	nU = fm
cK:
	aL = nR
	aM = nS
	bU = bd
	d6 = nT
	aN = nU
	aO = cm
p:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	wB = m.G1
	if wB != 0 {
		goto cL
	}
	iM = base.B2i32(aL&255 != 95)
cM:
	wC = m.G1
	if wC == 0 {
		goto cN
	}
	fs = aL
	ft = aM
	iN = bU
	iO = iM
cO:
	wH = m.G1
	if base.B2i32(wH == 0)|base.B2i32(f == 13) != 0 {
		goto cP
	}
	iT = fs
cQ:
	xb = m.G1
	if xb == 0 {
		goto cR
	}
cS:
	iU = iT
	fv = ft
	iV = iN
	L = iO
H:
	xc = m.G1
	if xc == 0 {
		goto cT
	}
	fw = iU
	d7 = iV
cU:
	xe = m.G1
	if xe == 0 {
		goto cV
	}
	iX = fw
cW:
	xg = m.G1
	if base.B2i32(xg == 0)|base.B2i32(f == 14) != 0 {
		goto cX
	}
	iY = iX
cY:
	xj = m.G1
	if xj == 0 {
		goto cZ
	}
	n9 = iY
	oa = d7
c0:
	ob = n9
	be = oa
c1:
	xl = m.G1
	if xl == 0 {
		goto c2
	}
	oh = ob
	i1 = fv
	oi = be
	cR = L
	i2 = aN
	i3 = aO
c3:
	xo = m.G1
	if xo == 0 {
		goto c4
	}
	ok = oh
	ol = oi
	om = cR
c5:
	fy = ok
	i4 = i1
	fz = ol
	d8 = om
	d9 = i2
	ea = i3
c6:
	xp = m.G1
	xq = m.G1
	if xq != 0 {
		goto c7
	}
	eb = base.B2i32(i4 != 79)
c8:
	if eb != 0 {
		goto c9
	}
	on = 1
da:
	if on == 0 {
		fE = b
		bV = fy
		jf = eb
		goto I
	}
	xr = m.G1
	if base.B2i32(xr == 0)|base.B2i32(f == 15) != 0 {
		goto db
	}
	cp = fy
dc:
	x5 = m.G1
	if x5 == 0 {
		goto dd
	}
	jc = cp
	jd = eb
de:
	x9 = m.G1
	if base.B2i32(x9 == 0)|base.B2i32(f == 16) != 0 {
		goto df
	}
	je = b
dg:
	yc = m.G1
	if yc == 0 {
		aA = je
		aB = e
		goto b
	}
	fE = je
	bV = jc
	jf = jd
I:
	yd = m.G1
	if yd == 0 {
		goto dh
	}
	oB = jf
	oC = fz
di:
	v = fE
	oD = bV
	oE = oB
	oF = oC
	oG = d8
	oH = d9
	oI = ea
dj:
	ye = m.G1
	if ye != 0 {
		goto dk
	}
	oJ = 0
dl:
	ec = oD
	al = oJ
	F = oF
	bf = oG
	am = oH
	an = oI
q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	yf = m.G1
	if yf != 0 {
		goto dm
	}
	jg = base.B2i32(F != 95)
dn:
	yg = m.G1
	if yg == 0 {
		goto do
	}
	jh = jg
	fG = al
	fH = F
dp:
	yk = m.G1
	if base.B2i32(yk == 0)|base.B2i32(f == 17) != 0 {
		goto dq
	}
	jm = fG
dr:
	yO = m.G1
	if yO == 0 {
		goto ds
	}
dt:
	R = jh
	jn = jm
	ed = fH
	jo = bf
J:
	yP = m.G1
	if yP == 0 {
		goto du
	}
	fJ = jn
	ee = jo
dv:
	yR = m.G1
	if yR == 0 {
		goto dw
	}
	jq = fJ
dx:
	yT = m.G1
	if base.B2i32(yT == 0)|base.B2i32(f == 18) != 0 {
		goto dy
	}
	jr = jq
dz:
	yW = m.G1
	if yW == 0 {
		goto dA
	}
	o0 = jr
	o1 = ee
dB:
	o2 = o0
	bg = o1
dC:
	yY = m.G1
	if yY == 0 {
		goto dD
	}
	fK = v
	ju = R
	jv = o2
	fL = ed
	o7 = bg
	jw = am
	jx = t
	jy = an
dE:
	y0 = m.G1
	if y0 == 0 {
		goto dF
	}
	z = fK
	cT = ju
	ac = jv
	bh = fL
	fM = o7
	ef = jw
	cU = jx
	bi = jy
z:
	y1 = m.G1
	if y1 == 0 {
		goto dG
	}
	fN = fM
dH:
	y3 = m.G1
	if y3 == 0 {
		goto dI
	}
	jC = cT
	fO = fN
	fP = ef
	fQ = cU
	fR = g
dJ:
	za = m.G1
	if base.B2i32(za == 0)|base.B2i32(f == 19) != 0 {
		goto dK
	}
	fS = jC
dL:
	zd = m.G1
	if base.B2i32(zd == 0)|base.B2i32(f == 20) != 0 {
		goto dM
	}
	jD = z
dN:
	zg = m.G1
	if zg == 0 {
		aA = jD
		aB = e
		goto b
	}
	aP = jD
	eg = fS
	pb = fO
	jE = fP
	jF = fQ
	jG = fR
dO:
	zh = m.G1
	if zh == 0 {
		goto dP
	}
	fT = aP
	cV = eg
	jJ = ac
	fU = bh
	jK = pb
	fV = jE
	fW = f
	fX = jF
	fY = bi
	fZ = jG
	f0 = e
K:
	zn = m.G1
	if zn == 0 {
		goto dQ
	}
	ph = jJ
	pi = jK
dR:
	eh = fT
	f1 = cV
	f2 = ph
	f3 = fU
	f4 = pi
	f5 = fV
	f6 = fW
	f7 = fX
	f8 = fY
	f9 = fZ
	ga = f0
dS:
	zo = m.G1
	if base.B2i32(zo == 0)|base.B2i32(f6 == 21) != 0 {
		goto dT
	}
dU:
	z6 = m.G1
	if z6 == 0 {
		d = eh
		bW = f1
		bX = f2
		bY = f3
		bZ = f4
		b0 = f5
		A = f6
		b1 = f7
		b2 = f8
		b3 = f9
		B = ga
		goto d
	}
	D = eh
	aQ = f1
	pr = f2
	cX = f3
	cY = f4
	cZ = f5
	c0 = f6
	c1 = f7
	c2 = f8
	c3 = f9
	cr = ga
dV:
	z7 = m.G1
	if z7 != 0 {
		goto dW
	}
	gd = base.B2i32(aQ == 46)
dX:
	z8 = m.G1
	if z8 == 0 {
		goto dY
	}
	jS = gd
dZ:
	Aa = m.G1
	if base.B2i32(Aa == 0)|base.B2i32(c0 == 22) != 0 {
		goto d0
	}
d1:
	AJ = m.G1
	if AJ == 0 {
		goto d2
	}
	pC = jS
d3:
	AK = m.G1
	if AK == 0 {
		goto d4
	}
	j0 = aQ
	gf = pC
d5:
	AS = m.G1
	if base.B2i32(AS == 0)|base.B2i32(c0 == 23) != 0 {
		goto d6
	}
	gg = j0
d7:
	AV = m.G1
	if base.B2i32(AV == 0)|base.B2i32(c0 == 24) != 0 {
		goto d8
	}
	j1 = D
d9:
	AY = m.G1
	if AY == 0 {
		aA = j1
		aB = cr
		goto b
	}
	d = j1
	bW = gg
	bX = gf
	bY = cX
	bZ = cY
	b0 = cZ
	A = c0
	b1 = c1
	b2 = c2
	b3 = c3
	B = cr
d:
	AZ = m.G1
	if AZ == 0 {
		goto ea
	}
	pH = b0
	pI = b1
	pJ = b3
eb:
	x = bW
	S = bX
	T = bY
	c4 = bZ
	u = pH
	y = pI
	G = b2
	C = pJ
f:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	A0 = m.G1
	if A0 != 0 {
		goto ec
	}
	j3 = base.B2i32(uint32(x-48) < 10)
ed:
	A1 = m.G1
	if A1 == 0 {
		goto ee
	}
	gk = x
	gl = S
	gm = T
	em = j3
ef:
	A6 = m.G1
	if base.B2i32(A6 == 0)|base.B2i32(A == 25) != 0 {
		goto eg
	}
	gp = gk
eh:
	BA = m.G1
	if BA == 0 {
		goto ei
	}
	j9 = gp
	aS = gl
	c5 = gm
	gq = em
ej:
	BB = m.G1
	if BB == 0 {
		goto ek
	}
	gr = j9
	gs = gq
el:
	BD = m.G1
	if BD == 0 {
		goto em
	}
	gt = gs
en:
	BF = m.G1
	if base.B2i32(BF == 0)|base.B2i32(A == 26) != 0 {
		goto eo
	}
	kb = gr
ep:
	BI = m.G1
	if BI == 0 {
		goto eq
	}
	pZ = kb
er:
	b4 = pZ
	p0 = gt
es:
	BK = m.G1
	if BK == 0 {
		goto et
	}
	kf = b4
	en = aS
	c7 = c5
	gy = p0
	eo = y
	ep = C
eu:
	BT = m.G1
	if BT == 0 {
		goto ev
	}
	gz = kf
ew:
	BU = m.G1
	if base.B2i32(BU == 0)|base.B2i32(A == 27) != 0 {
		goto ex
	}
	kk = en
ey:
	Co = m.G1
	if Co == 0 {
		goto ez
	}
	qe = gz
eA:
	gB = qe
	kl = kk
eB:
	Cq = m.G1
	if Cq == 0 {
		goto eC
	}
	gC = gB
	gD = kl
	gE = gy
eD:
	Cs = m.G1
	if Cs == 0 {
		goto eE
	}
	gF = gC
	gG = gD
eF:
	Cu = m.G1
	if base.B2i32(Cu == 0)|base.B2i32(A == 28) != 0 {
		goto eG
	}
	kq = gF
eH:
	CY = m.G1
	if CY == 0 {
		goto eI
	}
eJ:
	kr = kq
	qm = gG
eK:
	CZ = m.G1
	if CZ == 0 {
		goto eL
	}
	cs = kr
	U = qm
	gI = c7
	ks = gE
	bj = eo
	H = ep
L:
	C0 = m.G1
	if C0 == 0 {
		goto eM
	}
	gM = gI
	gN = ks
eN:
	C5 = m.G1
	if C5 == 0 {
		goto eO
	}
	gO = gM
eP:
	C7 = m.G1
	if base.B2i32(C7 == 0)|base.B2i32(A == 29) != 0 {
		goto eQ
	}
	gP = gN
eR:
	Da = m.G1
	if Da == 0 {
		goto eS
	}
	qv = gP
eT:
	qw = gO
	b5 = qv
eU:
	Dc = m.G1
	if Dc == 0 {
		goto eV
	}
	ky = cs
	eq = U
	aT = qw
	gT = b5
	er = bj
eW:
	Dk = m.G1
	if Dk == 0 {
		goto eX
	}
	gU = ky
eY:
	Dl = m.G1
	if base.B2i32(Dl == 0)|base.B2i32(A == 30) != 0 {
		goto eZ
	}
	kD = eq
e0:
	DP = m.G1
	if DP == 0 {
		goto e1
	}
	qH = gU
e2:
	gW = qH
	kE = kD
e3:
	DR = m.G1
	if DR == 0 {
		goto e4
	}
	gX = gW
	gY = kE
	gZ = gT
e5:
	DT = m.G1
	if DT == 0 {
		goto e6
	}
	g0 = gX
	g1 = gY
e7:
	DV = m.G1
	if base.B2i32(DV == 0)|base.B2i32(A == 31) != 0 {
		goto e8
	}
	kJ = g0
e9:
	Ep = m.G1
	if Ep == 0 {
		goto fa
	}
fb:
	qP = kJ
	qQ = g1
fc:
	Eq = m.G1
	if Eq == 0 {
		goto fd
	}
	kL = qP
	g3 = qQ
	kM = aT
	kN = gZ
	kO = er
	kP = H
fe:
	Er = m.G1
	if Er == 0 {
		goto ff
	}
	qS = g3
fg:
	es = kL
	ao = qS
	et = kM
	ct = kN
	ap = u
	aq = kO
	ar = kP
r:
	Es = m.G1
	if Es == 0 {
		goto fh
	}
	kQ = es
	eu = et
fi:
	Eu = m.G1
	if Eu == 0 {
		goto fj
	}
	g4 = kQ
fk:
	Ex = m.G1
	if base.B2i32(Ex == 0)|base.B2i32(A == 32) != 0 {
		goto fl
	}
	g5 = ct
fm:
	EA = m.G1
	if EA == 0 {
		goto fn
	}
	qV = eu
fo:
	qW = g4
	bk = qV
	qX = g5
fp:
	EC = m.G1
	if EC == 0 {
		goto fq
	}
	kT = qW
	kU = ao
	kV = bk
	kW = qX
	kX = ap
	kY = aq
	kZ = ar
M:
	EE = m.G1
	if EE != 0 {
		goto fr
	}
	q2 = 0
fs:
	dc = kT
	dd = kU
	de = kV
	df = kW
	dg = kX
	dh = q2
	di = kZ
g:
	EF = m.G1
	if EF == 0 {
		goto ft
	}
	q3 = dc
	q4 = de
	q5 = df
fu:
	N = q3
	V = dd
	as = q4
	ad = q5
	W = dg
	X = dh
	Y = G
	Z = di
c:
	EJ = m.G1
	if EJ == 0 {
		goto fv
	}
	q9 = N
	ra = as
	rb = ad
fw:
	cu = q9
	b7 = V
	cv = ra
	cw = rb
	cx = W
	cy = X
	cz = Y
	cA = Z
s:
	EM = m.G1
	if EM == 0 {
		goto fx
	}
	O = d
	dj = cu
	bl = b7
	bm = cv
	dk = cw
	at = cx
	bn = A
	bo = cy
	bp = cz
	bq = cA
	br = B
h:
	EN = m.G1
	if EN == 0 {
		goto fy
	}
	rh = dj
	ri = dk
fz:
	ae = O
	dl = rh
	au = bl
	aU = bm
	dm = ri
	dn = at
	aV = bn
	b8 = bo
	aW = bp
	cB = bq
	af = br
i:
	ER = m.G1
	if ER == 0 {
		goto fA
	}
	do = dl
	dp = dm
	dq = dn
fB:
	EU = m.G1
	if do != 0 {
		goto fC
	}
	rl = 1
fD:
	if rl != 0 {
		goto fE
	}
	cC = ae
fF:
	EZ = m.G1
	if EZ == 0 {
		goto fG
	}
	g9 = b8
	ha = cB
fH:
	E0 = m.G1
	if base.B2i32(E0 == 0)|base.B2i32(aV == 34) != 0 {
		goto fI
	}
	hb = do
fJ:
	E3 = m.G1
	if base.B2i32(E3 == 0)|base.B2i32(aV == 35) != 0 {
		goto fK
	}
	k1 = cC
fL:
	E6 = m.G1
	if E6 == 0 {
		aA = k1
		aB = af
		goto b
	}
	P = k1
	dr = hb
	bs = au
	bt = aU
	ds = dp
	av = dq
	bu = aV
	bv = g9
	bw = aW
	bx = ha
	by = af
j:
	E7 = m.G1
	if E7 == 0 {
		goto fM
	}
	rr = dr
	rs = ds
fN:
	ag = P
	dt = rr
	aw = bs
	aX = bt
	du = rs
	dv = av
	aY = bu
	b9 = bv
	aZ = bw
	cD = bx
	ah = by
k:
	Fb = m.G1
	if Fb == 0 {
		goto fO
	}
	dw = dt
	dx = du
	dy = dv
fP:
	Fe = m.G1
	if dw != 0 {
		goto fQ
	}
	rv = 1
fR:
	if rv != 0 {
		goto fS
	}
	cE = ag
fT:
	Fj = m.G1
	if Fj == 0 {
		goto fU
	}
	he = b9
	hf = cD
fV:
	Fk = m.G1
	if base.B2i32(Fk == 0)|base.B2i32(aY == 37) != 0 {
		goto fW
	}
	hg = dw
fX:
	Fn = m.G1
	if base.B2i32(Fn == 0)|base.B2i32(aY == 38) != 0 {
		goto fY
	}
	k3 = cE
fZ:
	Fq = m.G1
	if Fq == 0 {
		aA = k3
		aB = ah
		goto b
	}
	Q = k3
	dz = hg
	bz = aw
	bA = aX
	dA = dx
	ax = dy
	bB = aY
	bC = he
	bD = aZ
	bE = hf
	bF = ah
l:
	Fr = m.G1
	if Fr == 0 {
		goto f0
	}
	rB = dz
	rC = dA
f1:
	ai = Q
	dB = rB
	ay = bz
	a0 = bA
	dC = rC
	dD = ax
	a1 = bB
	ca = bC
	a2 = bD
	cF = bE
	aj = bF
m:
	Fv = m.G1
	if Fv == 0 {
		goto f2
	}
	dE = dB
	dF = dC
	dG = dD
f3:
	Fy = m.G1
	if dE != 0 {
		goto f4
	}
	rF = 1
f5:
	if rF != 0 {
		goto f6
	}
	cG = ai
f7:
	FD = m.G1
	if FD == 0 {
		goto f8
	}
	hj = ca
	hk = cF
f9:
	FE = m.G1
	if base.B2i32(FE == 0)|base.B2i32(a1 == 40) != 0 {
		goto ga
	}
	hl = dE
gb:
	FH = m.G1
	if base.B2i32(FH == 0)|base.B2i32(a1 == 41) != 0 {
		goto gc
	}
	k5 = cG
gd:
	FK = m.G1
	if FK == 0 {
		aA = k5
		aB = aj
		goto b
	}
	a3 = k5
	cb = hl
	a4 = ay
	bG = a0
	bH = dF
	bI = dG
	bJ = a1
	bK = hj
	bL = a2
	bM = hk
	az = aj
e:
	FL = m.G1
	if FL == 0 {
		goto ge
	}
	hm = cb
gf:
	FM = m.G1
	if base.B2i32(FM == 0)|base.B2i32(bJ == 42) != 0 {
		goto gg
	}
gh:
	E = a3
	rL = hm
	rM = a4
	hr = bG
	dH = bH
	cc = bI
	cd = bJ
	ce = bK
	cH = bL
	bN = bM
	aa = az
gi:
	Gy = m.G1
	if Gy == 0 {
		goto gj
	}
	hs = rL
	lf = rM
gk:
	GA = m.G1
	if GA == 0 {
		goto gl
	}
	ht = hs
	hu = lf
gm:
	GB = m.G1
	if base.B2i32(GB == 0)|base.B2i32(cd == 43) != 0 {
		goto gn
	}
	cf = hr
gp:
	GE = m.G1
	if GE != 0 {
		goto gq
	}
	hv = cf & 1
gr:
	GF = m.G1
	if GF == 0 {
		goto gs
	}
	eE = ht
	lg = hv
	dI = dH
gt:
	GJ = m.G1
	if base.B2i32(GJ == 0)|base.B2i32(cd == 44) != 0 {
		goto gu
	}
	eF = cc
gv:
	Hi = m.G1
	if Hi == 0 {
		goto gw
	}
	hA = lg
	eH = ce
	eI = cH
gx:
	Hp = m.G1
	if base.B2i32(Hp == 0)|base.B2i32(cd == 45) != 0 {
		goto gy
	}
	lr = hA
gz:
	HW = m.G1
	if HW == 0 {
		goto gA
	}
	hE = lr
gB:
	HY = m.G1
	if base.B2i32(HY == 0)|base.B2i32(cd == 46) != 0 {
		goto gC
	}
gD:
	H1 = m.G1
	if H1 == 0 {
		goto gE
	}
gF:
	eJ = eE
	hF = hE
	hG = dI
	hH = eF
	hI = eH
	hJ = eI
N:
	H2 = m.G1
	if base.B2i32(H2 == 0)|base.B2i32(cd == 47) != 0 {
		goto gG
	}
	ls = E
gH:
	H5 = m.G1
	if H5 == 0 {
		aA = ls
		aB = aa
		goto b
	}
	dK = ls
	lt = eJ
	lu = hF
	lv = cf
	lw = hG
	lx = hH
	ly = hI
	lz = hJ
gI:
	H6 = m.G1
	if base.B2i32(H6 == 0)|base.B2i32(cd == 48) != 0 {
		goto gJ
	}
	lA = lt
gK:
	H9 = m.G1
	if base.B2i32(H9 == 0)|base.B2i32(cd == 49) != 0 {
		goto gL
	}
	sh = dK
gM:
	aA = sh
	aB = aa
b:
	Ic = m.G1
	if Ic == 0 {
		goto gN
	}
	base.Wasm_trap_unreachable()
	for {
	}
az:
	sj = m.G2
	sk = m.G2
	sl = *(*int32)(unsafe.Add(a, uint32(sk)))
	*(*int32)(unsafe.Add(a, uint32(sj))) = sl - 40
	sm = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(sm)))
	sn = *(*int32)(unsafe.Add(a, uint32(aC)))
	so = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	sp = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	sq = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	sr = *(*int32)(unsafe.Add(a, uint32(aC)+20))
	ss = *(*int32)(unsafe.Add(a, uint32(aC)+24))
	st = *(*int32)(unsafe.Add(a, uint32(aC)+28))
	su = *(*int32)(unsafe.Add(a, uint32(aC)+32))
	sv = *(*int32)(unsafe.Add(a, uint32(aC)+36))
	sw = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	b = sn
	bP = sw
	lB = so
	lC = sp
	cI = sq
	I = sr
	ab = ss
	w = st
	g = su
	lD = sv
	goto aA
a:
	Id = m.G2
	Ie = *(*int32)(unsafe.Add(a, uint32(Id)))
	*(*int32)(unsafe.Add(a, uint32(Ie))) = s
	If = m.G2
	Ig = m.G2
	Ih = *(*int32)(unsafe.Add(a, uint32(Ig)))
	*(*int32)(unsafe.Add(a, uint32(If))) = Ih + 4
	Ii = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(Ii)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = h
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(a5)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(a5)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(a5)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(a5)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(a5)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(a5)+36)) = r
	Ij = m.G2
	Ik = m.G2
	Il = *(*int32)(unsafe.Add(a, uint32(Ik)))
	*(*int32)(unsafe.Add(a, uint32(Ij))) = Il + 40
	m.StepsLeft = c
	return 0
aB:
	sy = m.G2
	sz = m.G2
	sA = *(*int32)(unsafe.Add(a, uint32(sz)))
	*(*int32)(unsafe.Add(a, uint32(sy))) = sA - 4
	sB = m.G2
	sC = *(*int32)(unsafe.Add(a, uint32(sB)))
	sD = *(*int32)(unsafe.Add(a, uint32(sC)))
	f = sD
	goto aC
aD:
	sF = m.G0
	lE = sF - 32
	m.G0 = lE
	sG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+241)))
	eK = base.B2i32(sG&1 == 0)
	eL = 2
	e = lE
	goto aE
aF:
	if eK != 0 {
		hK = eK
		hL = eL
		goto aJ
	}
	sI = *(*int32)(unsafe.Add(a, uint32(b)+64))
	eM = sI
	goto aG
aH:
	m.StepsLeft = c - 1
	sK = Fn6203(m, b, eM, 2, 10057)
	a = m.M
	c = m.StepsLeft
	sL = m.G1
	if sL == 1 {
		h = b
		i = bP
		j = eM
		k = eL
		l = cI
		n = I
		o = ab
		p = w
		q = g
		r = e
		s = 0
		goto a
	}
	lG = sK
	goto aI
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hL
	sN = *(*int32)(unsafe.Add(a, uint32(b)+124))
	dL = sN
	goto aL
aM:
	if dL != 0 {
		dM = dL
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 60
	goto aN
aO:
	hM = 1
	m.StepsLeft = c - 1
	sQ = Fn4531(m, 60, hM)
	a = m.M
	c = m.StepsLeft
	sR = m.G1
	if sR == hM {
		h = b
		i = bP
		j = hK
		k = dL
		l = cI
		n = I
		o = ab
		p = w
		q = g
		r = e
		s = hM
		goto a
	}
	hN = sQ
	goto aP
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = hN
	goto aR
aT:
	sU = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eN = base.B2i32(sU < 4097)
	goto aU
aV:
	if eN != 0 {
		dN = dM
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 60
	goto aW
aX:
	sX = m.G1
	if sX == 2 {
		goto gO
	}
	eO = dM
	hP = 60
	hQ = 1
gP:
	s5 = m.G1
	s6 = m.G1
	if s6 == 2 {
		goto gQ
	}
	lH = 0
gR:
	if base.B2i32(s5 == 0)|base.B2i32(lH == 0) != 0 {
		goto gS
	}
	lJ = eO
gT:
	tf = m.G1
	if tf == 0 {
		goto gU
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	tp = m.G1
	if tp == 1 {
		h = b
		i = bP
		j = eN
		k = dM
		l = cI
		n = I
		o = ab
		p = w
		q = g
		r = e
		s = 2
		goto a
	}
	hS = lK
	goto aY
gO:
	sY = m.G2
	sZ = m.G2
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)))
	*(*int32)(unsafe.Add(a, uint32(sY))) = s0 - 12
	s1 = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(s1)))
	s2 = *(*int32)(unsafe.Add(a, uint32(hO)))
	s3 = *(*int32)(unsafe.Add(a, uint32(hO)+4))
	s4 = *(*int32)(unsafe.Add(a, uint32(hO)+8))
	eO = s2
	hP = s3
	hQ = s4
	goto gP
gV:
	tg = m.G2
	th = *(*int32)(unsafe.Add(a, uint32(tg)))
	*(*int32)(unsafe.Add(a, uint32(th))) = lI
	ti = m.G2
	tj = m.G2
	tk = *(*int32)(unsafe.Add(a, uint32(tj)))
	*(*int32)(unsafe.Add(a, uint32(ti))) = tk + 4
	tl = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(tl)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = eO
	*(*int32)(unsafe.Add(a, uint32(hR)+4)) = hP
	*(*int32)(unsafe.Add(a, uint32(hR)+8)) = hQ
	tm = m.G2
	tn = m.G2
	to = *(*int32)(unsafe.Add(a, uint32(tn)))
	*(*int32)(unsafe.Add(a, uint32(tm))) = to + 12
	lK = 0
	goto O
gQ:
	s7 = m.G2
	s8 = m.G2
	s9 = *(*int32)(unsafe.Add(a, uint32(s8)))
	*(*int32)(unsafe.Add(a, uint32(s7))) = s9 - 4
	ta = m.G2
	tb = *(*int32)(unsafe.Add(a, uint32(ta)))
	tc = *(*int32)(unsafe.Add(a, uint32(tb)))
	lH = tc
	goto gR
gS:
	lI = 0
	m.StepsLeft = c - 1
	td = Fn4607(m, eO, hP, hQ, lI)
	a = m.M
	c = m.StepsLeft
	te = m.G1
	if te == 1 {
		goto gV
	}
	lJ = td
	goto gT
gU:
	lK = lJ
	goto O
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = hS
	goto a0
a2:
	eP = eN
	goto a3
a4:
	switch eP {
	case 0, 2:
	default:
		dR = bP
		h5 = eP
		cJ = dN
		cK = cI
		goto E
	}
	lL = *(*int32)(unsafe.Add(a, uint32(b)+104))
	lM = lL + 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = lM
	*(*uint8)(unsafe.Add(a, uint32(lL+dN))) = uint8(bP)
	lN = *(*int32)(unsafe.Add(a, uint32(b)+108))
	tt = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eQ = lN
	eR = base.B2i32(tt < lN)
	dO = lM
	goto a5
a6:
	if eR != 0 {
		lT = eQ
		hY = eR
		goto bc
	}
	lO = eQ << 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = lO
	tv = *(*int32)(unsafe.Add(a, uint32(b)+124))
	eS = lO
	eT = tv
	goto a7
a8:
	tx = m.G1
	if tx == 2 {
		goto gW
	}
	eU = eT
	hU = eS
	hV = 1
gX:
	tF = m.G1
	tG = m.G1
	if tG == 2 {
		goto gY
	}
	lP = 0
gZ:
	if base.B2i32(tF == 0)|base.B2i32(lP == 0) != 0 {
		goto g0
	}
	lR = eU
g1:
	tP = m.G1
	if tP == 0 {
		goto g2
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	tZ = m.G1
	if tZ == 1 {
		h = b
		i = eS
		j = eT
		k = dN
		l = dO
		n = I
		o = ab
		p = w
		q = g
		r = e
		s = 3
		goto a
	}
	hX = lS
	goto a9
gW:
	ty = m.G2
	tz = m.G2
	tA = *(*int32)(unsafe.Add(a, uint32(tz)))
	*(*int32)(unsafe.Add(a, uint32(ty))) = tA - 12
	tB = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(tB)))
	tC = *(*int32)(unsafe.Add(a, uint32(hT)))
	tD = *(*int32)(unsafe.Add(a, uint32(hT)+4))
	tE = *(*int32)(unsafe.Add(a, uint32(hT)+8))
	eU = tC
	hU = tD
	hV = tE
	goto gX
g3:
	tQ = m.G2
	tR = *(*int32)(unsafe.Add(a, uint32(tQ)))
	*(*int32)(unsafe.Add(a, uint32(tR))) = lQ
	tS = m.G2
	tT = m.G2
	tU = *(*int32)(unsafe.Add(a, uint32(tT)))
	*(*int32)(unsafe.Add(a, uint32(tS))) = tU + 4
	tV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(tV)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = eU
	*(*int32)(unsafe.Add(a, uint32(hW)+4)) = hU
	*(*int32)(unsafe.Add(a, uint32(hW)+8)) = hV
	tW = m.G2
	tX = m.G2
	tY = *(*int32)(unsafe.Add(a, uint32(tX)))
	*(*int32)(unsafe.Add(a, uint32(tW))) = tY + 12
	lS = 0
	goto P
gY:
	tH = m.G2
	tI = m.G2
	tJ = *(*int32)(unsafe.Add(a, uint32(tI)))
	*(*int32)(unsafe.Add(a, uint32(tH))) = tJ - 4
	tK = m.G2
	tL = *(*int32)(unsafe.Add(a, uint32(tK)))
	tM = *(*int32)(unsafe.Add(a, uint32(tL)))
	lP = tM
	goto gZ
g0:
	lQ = 0
	m.StepsLeft = c - 1
	tN = Fn4607(m, eU, hU, hV, lQ)
	a = m.M
	c = m.StepsLeft
	tO = m.G1
	if tO == 1 {
		goto g3
	}
	lR = tN
	goto g1
g2:
	lS = lR
	goto P
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = hX
	goto bb
bd:
	lU = *(*int32)(unsafe.Add(a, uint32(b)+40))
	t2 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	eV = base.B2i32(uint32(t2) <= uint32(lU))
	dP = lU
	goto be
bf:
	if eV != 0 {
		hZ = eV
		goto Q
	}
	t4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+240)))
	lV = t4 & 64
	if lV != 0 {
		hZ = lV
		goto Q
	}
	lW = *(*int32)(unsafe.Add(a, uint32(b)+32))
	lX = base.B2i32(uint32(lW) < 2)
	if uint32(lW) < 2 {
		l4 = lX
		bQ = dP
		goto bl
	}
	hZ = lX
Q:
	h0 = hZ
	goto bg
bh:
	m.StepsLeft = c - 1
	t6 = Fn900(m, b)
	a = m.M
	c = m.StepsLeft
	t7 = m.G1
	if t7 == 1 {
		h = b
		i = h0
		j = hY
		k = dP
		l = dO
		n = I
		o = ab
		p = w
		q = g
		r = e
		s = 4
		goto a
	}
	h1 = t6
	goto bi
bj:
	lY = 0
	lZ = base.B2i32(h1 == lY)
	if lZ != lY {
		t9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
		l2 = lZ
		l3 = t9
		goto bk
	}
	d = b
	bW = -1
	bX = 0
	bY = dP
	bZ = dO
	b0 = I
	A = f
	b1 = ab
	b2 = w
	b3 = g
	B = e
	goto d
bm:
	dQ = bQ + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dQ
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	ub = base.B2i32(h2 != 13)
	if h2 != 13 {
		dR = h2
		h5 = ub
		cJ = bQ
		cK = dQ
		goto E
	}
	h3 = 0
	uc = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(uc) <= uint32(dQ) {
		goto g4
	}
	h4 = 10
	l5 = int32(*(*uint8)(unsafe.Add(a, uint32(dQ))))
	l6 = base.B2i32(l5 == h4)
	if l5 == h4 {
		fK = b
		ju = h4
		jv = h3
		fL = bQ
		o7 = l6
		jw = I
		jx = ab
		jy = w
		goto dE
	}
	d = b
	bW = 13
	bX = h3
	bY = bQ
	bZ = l6
	b0 = I
	A = f
	b1 = ab
	b2 = w
	b3 = g
	B = e
	goto d
g4:
	d = b
	bW = 13
	bX = h3
	bY = bQ
	bZ = dQ
	b0 = I
	A = f
	b1 = ab
	b2 = w
	b3 = g
	B = e
	goto d
bn:
	if dR == 48 {
		ue = *(*int32)(unsafe.Add(a, uint32(b)+104))
		l7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
		uf = *(*int32)(unsafe.Add(a, uint32(b)+44))
		h6 = base.B2i32(uint32(uf) <= uint32(l7))
		eW = l7
		t = ue
		goto bo
	}
	d = b
	bW = dR
	bX = 0
	bY = cJ
	bZ = cK
	b0 = I
	A = f
	b1 = ab
	b2 = w
	b3 = g
	B = e
	goto d
bp:
	if h6 != 0 {
		goto R
	}
	uh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+240)))
	if uh&64 != 0 {
		goto R
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ui = base.B2i32(uint32(l8) < 2)
	if uint32(l8) < 2 {
		ma = ui
		bR = eW
		goto bv
	}
R:
	eX = -1
	goto bq
br:
	m.StepsLeft = c - 1
	uk = Fn900(m, b)
	a = m.M
	c = m.StepsLeft
	ul = m.G1
	if ul == 1 {
		h = b
		i = eX
		j = eW
		k = cJ
		l = cK
		n = I
		o = t
		p = w
		q = g
		r = e
		s = 5
		goto a
	}
	eY = uk
	goto bs
bt:
	if eY != 0 {
		cL = eX
		e0 = eY
		dT = cJ
		dU = cK
		dV = I
		goto y
	}
	un = *(*int32)(unsafe.Add(a, uint32(b)+40))
	l9 = un
	goto bu
bw:
	bS = bR + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bS
	dS = 13
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	eZ = base.B2i32(h7 != dS)
	if h7 != dS {
		mi = dS
		mj = bR
		a7 = bS
		aD = h7
		cg = eZ
		goto bz
	}
	mb = *(*int32)(unsafe.Add(a, uint32(b)+44))
	up = base.B2i32(uint32(mb) <= uint32(bS))
	if uint32(mb) <= uint32(bS) {
		cL = dS
		e0 = bR
		dT = bS
		dU = up
		dV = eZ
		goto y
	}
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	md = base.B2i32(mc != 10)
	if mc != 10 {
		cL = dS
		e0 = bR
		dT = bS
		dU = md
		dV = eZ
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bR + 2
	me = 10
	mf = bS
	mg = md
	mh = eZ
	goto bx
by:
	fy = cL
	i4 = cL & -33
	fz = dT
	d8 = dU
	d9 = dV
	ea = w
	goto c6
bA:
	mk = aD & 223
	cM = mk - 66
	cN = mk
	goto bB
bC:
	switch cM {
	case 0:
		mZ = cM
		ir = cN
		cP = a7
		d0 = aD
		fb = cg
		cj = w
		goto b5
	default:
		oh = cM
		i1 = cN
		oi = a7
		cR = aD
		i2 = cg
		i3 = w
		goto c3
	case 2:
		nD = cM
		iJ = cN
		cQ = a7
		d4 = aD
		fm = cg
		cm = w
		goto cz
	case 22:
	}
	ut = *(*int32)(unsafe.Add(a, uint32(b)+44))
	e1 = base.B2i32(uint32(ut) <= uint32(a7))
	goto bD
bE:
	if e1 != 0 {
		h8 = e1
		goto S
	}
	uv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+240)))
	ml = uv & 64
	if ml != 0 {
		h8 = ml
		goto S
	}
	mm = *(*int32)(unsafe.Add(a, uint32(b)+32))
	mn = base.B2i32(uint32(mm) < 2)
	if uint32(mm) < 2 {
		mp = mn
		mq = cN
		a8 = a7
		goto bK
	}
	h8 = mn
S:
	h9 = h8
	e2 = 0
	goto bF
bG:
	m.StepsLeft = c - 1
	ux = Fn900(m, b)
	a = m.M
	c = m.StepsLeft
	uy = m.G1
	if uy == 1 {
		h = b
		i = h9
		j = e2
		k = a7
		l = aD
		n = cg
		o = t
		p = w
		q = g
		r = e
		s = 6
		goto a
	}
	e3 = ux
	goto bH
bI:
	if e3 != 0 {
		ai = b
		dB = e3
		ay = e2
		a0 = a7
		dC = aD
		dD = cg
		a1 = f
		ca = t
		a2 = w
		cF = g
		aj = e
		goto m
	}
	uA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	mo = uA
	goto bJ
bL:
	ch = a8 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ch
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	if dW == 13 {
		goto g5
	}
	if 245 < uint32((dW-58)&255) {
		mw = aD
		goto T
	}
	ia = dW&255 - 65
	switch ia {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		mw = ia
		goto T
	default:
		Q = b
		dz = dW
		bz = 0
		bA = a8
		dA = ia
		ax = ch
		bB = f
		bC = t
		bD = w
		bE = g
		bF = e
		goto l
	}
g5:
	mr = 0
	ms = *(*int32)(unsafe.Add(a, uint32(b)+44))
	uC = base.B2i32(uint32(ms) <= uint32(ch))
	if uint32(ms) <= uint32(ch) {
		Q = b
		dz = uC
		bz = mr
		bA = a8
		dA = aD
		ax = ch
		bB = f
		bC = t
		bD = w
		bE = g
		bF = e
		goto l
	}
	mt = a8 + 2
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+1)))
	uD = base.B2i32(mu == 10)
	if mu == 10 {
		goto g6
	}
	mv = ch
g7:
	Q = b
	dz = mt
	bz = mr
	bA = a8
	dA = uD
	ax = mv
	bB = f
	bC = t
	bD = w
	bE = g
	bF = e
	goto l
g6:
	mv = mt
	goto g7
T:
	mx = dW
	my = 0
	mz = mw
	mA = ch
	goto bM
bN:
	mB = a9 & 255
	cO = mB
	ib = base.B2i32(mB != 95)
	goto bO
bP:
	if ib == 0 {
		goto g8
	}
	if 245 < uint32((a9-58)&255) {
		goto U
	}
	mE = cO - 65
	switch mE {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto U
	default:
		Q = b
		dz = a9
		bz = aE
		bA = cO
		dA = mE
		ax = aF
		bB = f
		bC = t
		bD = aG
		bE = g
		bF = e
		goto l
	}
g8:
	mC = 95
	mD = base.B2i32(aE == 0)
	if aE == 0 {
		ik = mD
		e9 = aE
		il = cO
		J = mC
		goto F
	}
	Q = b
	dz = mD
	bz = aE
	bA = cO
	dA = mC
	ax = aF
	bB = f
	bC = t
	bD = aG
	bE = g
	bF = e
	goto l
U:
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e4 + 1
	uG = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*uint8)(unsafe.Add(a, uint32(e4+uG))) = uint8(a9)
	mF = 0
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	mG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	uH = base.B2i32(mG < e5)
	if mG < e5 {
		ik = e5
		e9 = uH
		il = e4
		J = mF
		goto F
	}
	mH = e5 << 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = mH
	uI = *(*int32)(unsafe.Add(a, uint32(b)+124))
	e6 = mH
	e7 = uI
	ic = e4
	id = mF
	goto bQ
bR:
	uK = m.G1
	if uK == 2 {
		goto g9
	}
	e8 = e7
	ig = e6
	ih = 1
ha:
	uS = m.G1
	uT = m.G1
	if uT == 2 {
		goto hb
	}
	mI = 0
hc:
	if base.B2i32(uS == 0)|base.B2i32(mI == 0) != 0 {
		goto hd
	}
	mK = e8
he:
	u2 = m.G1
	if u2 == 0 {
		goto hf
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	vc = m.G1
	if vc == 1 {
		h = b
		i = e6
		j = e7
		k = ic
		l = id
		n = aF
		o = t
		p = aG
		q = g
		r = e
		s = 7
		goto a
	}
	ij = mL
	goto bS
g9:
	uL = m.G2
	uM = m.G2
	uN = *(*int32)(unsafe.Add(a, uint32(uM)))
	*(*int32)(unsafe.Add(a, uint32(uL))) = uN - 12
	uO = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(uO)))
	uP = *(*int32)(unsafe.Add(a, uint32(ie)))
	uQ = *(*int32)(unsafe.Add(a, uint32(ie)+4))
	uR = *(*int32)(unsafe.Add(a, uint32(ie)+8))
	e8 = uP
	ig = uQ
	ih = uR
	goto ha
hg:
	u3 = m.G2
	u4 = *(*int32)(unsafe.Add(a, uint32(u3)))
	*(*int32)(unsafe.Add(a, uint32(u4))) = mJ
	u5 = m.G2
	u6 = m.G2
	u7 = *(*int32)(unsafe.Add(a, uint32(u6)))
	*(*int32)(unsafe.Add(a, uint32(u5))) = u7 + 4
	u8 = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(u8)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = e8
	*(*int32)(unsafe.Add(a, uint32(ii)+4)) = ig
	*(*int32)(unsafe.Add(a, uint32(ii)+8)) = ih
	u9 = m.G2
	va = m.G2
	vb = *(*int32)(unsafe.Add(a, uint32(va)))
	*(*int32)(unsafe.Add(a, uint32(u9))) = vb + 12
	mL = 0
	goto V
hb:
	uU = m.G2
	uV = m.G2
	uW = *(*int32)(unsafe.Add(a, uint32(uV)))
	*(*int32)(unsafe.Add(a, uint32(uU))) = uW - 4
	uX = m.G2
	uY = *(*int32)(unsafe.Add(a, uint32(uX)))
	uZ = *(*int32)(unsafe.Add(a, uint32(uY)))
	mI = uZ
	goto hc
hd:
	mJ = 0
	m.StepsLeft = c - 1
	u0 = Fn4607(m, e8, ig, ih, mJ)
	a = m.M
	c = m.StepsLeft
	u1 = m.G1
	if u1 == 1 {
		goto hg
	}
	mK = u0
	goto he
hf:
	mL = mK
	goto V
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ij
	goto bU
bV:
	mM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	vf = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fa = base.B2i32(uint32(vf) <= uint32(mM))
	dZ = mM
	goto bW
bX:
	if fa != 0 {
		im = fa
		goto W
	}
	vh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+240)))
	mN = vh & 64
	if mN != 0 {
		im = mN
		goto W
	}
	mO = *(*int32)(unsafe.Add(a, uint32(b)+32))
	mP = base.B2i32(uint32(mO) < 2)
	if uint32(mO) < 2 {
		mT = mP
		ba = dZ
		goto b3
	}
	im = mP
W:
	in = im
	goto bY
bZ:
	m.StepsLeft = c - 1
	vj = Fn900(m, b)
	a = m.M
	c = m.StepsLeft
	vk = m.G1
	if vk == 1 {
		h = b
		i = in
		j = e9
		k = dZ
		l = J
		n = aF
		o = t
		p = aG
		q = g
		r = e
		s = 8
		goto a
	}
	io = vj
	goto b0
b1:
	mQ = 0
	ip = base.B2i32(io == mQ)
	if ip != mQ {
		vm = *(*int32)(unsafe.Add(a, uint32(b)+40))
		mR = ip
		mS = vm
		goto b2
	}
	ai = b
	dB = ip
	ay = J
	a0 = dZ
	dC = J
	dD = aF
	a1 = f
	ca = t
	a2 = aG
	cF = g
	aj = e
	goto m
b4:
	ci = ba + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ci
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	vo = base.B2i32(iq != 13)
	if iq != 13 {
		a9 = iq
		aE = J
		dX = ba
		dY = J
		aF = ci
		aG = vo
		goto n
	}
	mU = 13
	mV = *(*int32)(unsafe.Add(a, uint32(b)+44))
	vp = base.B2i32(uint32(mV) <= uint32(ci))
	if uint32(mV) <= uint32(ci) {
		a9 = mU
		aE = J
		dX = ba
		dY = J
		aF = ci
		aG = vp
		goto n
	}
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	mX = base.B2i32(mW != 10)
	if mW != 10 {
		a9 = mU
		aE = J
		dX = ba
		dY = J
		aF = ci
		aG = mX
		goto n
	}
	mY = ba + 2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = mY
	a9 = 10
	aE = J
	dX = ba
	dY = J
	aF = mY
	aG = mX
	goto n
b6:
	vr = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fc = base.B2i32(uint32(vr) <= uint32(cP))
	goto b7
b8:
	if fc != 0 {
		is = fc
		goto X
	}
	vt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+240)))
	m0 = vt & 64
	if m0 != 0 {
		is = m0
		goto X
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	m2 = base.B2i32(uint32(m1) < 2)
	if uint32(m1) < 2 {
		m4 = m2
		m5 = ir
		bb = cP
		goto ce
	}
	is = m2
X:
	it = is
	fd = 0
	goto b9
ca:
	m.StepsLeft = c - 1
	vv = Fn900(m, b)
	a = m.M
	c = m.StepsLeft
	vw = m.G1
	if vw == 1 {
		h = b
		i = it
		j = fd
		k = cP
		l = d0
		n = fb
		o = t
		p = cj
		q = g
		r = e
		s = 9
		goto a
	}
	fe = vv
	goto cb
cc:
	if fe != 0 {
		ag = b
		dt = fe
		aw = fd
		aX = cP
		du = d0
		dv = fb
		aY = f
		b9 = t
		aZ = cj
		cD = g
		ah = e
		goto k
	}
	vy = *(*int32)(unsafe.Add(a, uint32(b)+40))
	m3 = vy
	goto cd
cf:
	ck = bb + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ck
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if d1 == 13 {
		goto hh
	}
	nb = 0
	nc = base.B2i32(d1&254 != 48)
	if d1&254 != 48 {
		P = b
		dr = d1
		bs = nb
		bt = bb
		ds = nc
		av = ck
		bu = f
		bv = t
		bw = cj
		bx = g
		by = e
		goto j
	}
	nd = d1
	ne = nb
	nf = nc
	ng = ck
	goto cg
hh:
	m6 = 0
	m7 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	vA = base.B2i32(uint32(m7) <= uint32(ck))
	if uint32(m7) <= uint32(ck) {
		P = b
		dr = vA
		bs = m6
		bt = bb
		ds = d0
		av = ck
		bu = f
		bv = t
		bw = cj
		bx = g
		by = e
		goto j
	}
	m8 = bb + 2
	m9 = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+1)))
	vB = base.B2i32(m9 == 10)
	if m9 == 10 {
		goto hi
	}
	na = ck
hj:
	P = b
	dr = m8
	bs = m6
	bt = bb
	ds = vB
	av = na
	bu = f
	bv = t
	bw = cj
	bx = g
	by = e
	goto j
hi:
	na = m8
	goto hj
ch:
	iu = d2
	goto ci
cj:
	if iu == 0 {
		goto hk
	}
	vE = base.B2i32(uint32(aH-50) < 4294967294)
	if uint32(aH-50) < 4294967294 {
		P = b
		dr = aH
		bs = aI
		bt = bT
		ds = vE
		av = aJ
		bu = f
		bv = t
		bw = aK
		bx = g
		by = e
		goto j
	}
	ff = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ff + 1
	vF = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*uint8)(unsafe.Add(a, uint32(ff+vF))) = uint8(aH)
	nj = 0
	fg = *(*int32)(unsafe.Add(a, uint32(b)+108))
	nk = *(*int32)(unsafe.Add(a, uint32(b)+104))
	vG = base.B2i32(nk < fg)
	if nk < fg {
		iC = fg
		fk = vG
		iD = ff
		K = nj
		goto G
	}
	nl = fg << 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = nl
	vH = *(*int32)(unsafe.Add(a, uint32(b)+124))
	fh = nl
	fi = vH
	iv = ff
	iw = nj
	goto ck
hk:
	nh = 95
	ni = base.B2i32(aI == 0)
	if aI == 0 {
		iC = ni
		fk = aI
		iD = bT
		K = nh
		goto G
	}
	P = b
	dr = ni
	bs = aI
	bt = bT
	ds = nh
	av = aJ
	bu = f
	bv = t
	bw = aK
	bx = g
	by = e
	goto j
cl:
	vJ = m.G1
	if vJ == 2 {
		goto hl
	}
	fj = fi
	iy = fh
	iz = 1
hm:
	vR = m.G1
	vS = m.G1
	if vS == 2 {
		goto hn
	}
	nm = 0
ho:
	if base.B2i32(vR == 0)|base.B2i32(nm == 0) != 0 {
		goto hp
	}
	no = fj
hq:
	v1 = m.G1
	if v1 == 0 {
		goto hr
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	wb = m.G1
	if wb == 1 {
		h = b
		i = fh
		j = fi
		k = iv
		l = iw
		n = aJ
		o = t
		p = aK
		q = g
		r = e
		s = 10
		goto a
	}
	iB = np
	goto cm
hl:
	vK = m.G2
	vL = m.G2
	vM = *(*int32)(unsafe.Add(a, uint32(vL)))
	*(*int32)(unsafe.Add(a, uint32(vK))) = vM - 12
	vN = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(vN)))
	vO = *(*int32)(unsafe.Add(a, uint32(ix)))
	vP = *(*int32)(unsafe.Add(a, uint32(ix)+4))
	vQ = *(*int32)(unsafe.Add(a, uint32(ix)+8))
	fj = vO
	iy = vP
	iz = vQ
	goto hm
hs:
	v2 = m.G2
	v3 = *(*int32)(unsafe.Add(a, uint32(v2)))
	*(*int32)(unsafe.Add(a, uint32(v3))) = nn
	v4 = m.G2
	v5 = m.G2
	v6 = *(*int32)(unsafe.Add(a, uint32(v5)))
	*(*int32)(unsafe.Add(a, uint32(v4))) = v6 + 4
	v7 = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(v7)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = fj
	*(*int32)(unsafe.Add(a, uint32(iA)+4)) = iy
	*(*int32)(unsafe.Add(a, uint32(iA)+8)) = iz
	v8 = m.G2
	v9 = m.G2
	wa = *(*int32)(unsafe.Add(a, uint32(v9)))
	*(*int32)(unsafe.Add(a, uint32(v8))) = wa + 12
	np = 0
	goto Y
hn:
	vT = m.G2
	vU = m.G2
	vV = *(*int32)(unsafe.Add(a, uint32(vU)))
	*(*int32)(unsafe.Add(a, uint32(vT))) = vV - 4
	vW = m.G2
	vX = *(*int32)(unsafe.Add(a, uint32(vW)))
	vY = *(*int32)(unsafe.Add(a, uint32(vX)))
	nm = vY
	goto ho
hp:
	nn = 0
	m.StepsLeft = c - 1
	vZ = Fn4607(m, fj, iy, iz, nn)
	a = m.M
	c = m.StepsLeft
	v0 = m.G1
	if v0 == 1 {
		goto hs
	}
	no = vZ
	goto hq
hr:
	np = no
	goto Y
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = iB
	goto co
cp:
	nq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	we = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fl = base.B2i32(uint32(we) <= uint32(nq))
	d3 = nq
	goto cq
cr:
	if fl != 0 {
		iE = fl
		goto Z
	}
	wg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+240)))
	nr = wg & 64
	if nr != 0 {
		iE = nr
		goto Z
	}
	ns = *(*int32)(unsafe.Add(a, uint32(b)+32))
	nt = base.B2i32(uint32(ns) < 2)
	if uint32(ns) < 2 {
		nx = nt
		bc = d3
		goto cx
	}
	iE = nt
Z:
	iF = iE
	goto cs
ct:
	m.StepsLeft = c - 1
	wi = Fn900(m, b)
	a = m.M
	c = m.StepsLeft
	wj = m.G1
	if wj == 1 {
		h = b
		i = iF
		j = fk
		k = d3
		l = K
		n = aJ
		o = t
		p = aK
		q = g
		r = e
		s = 11
		goto a
	}
	iG = wi
	goto cu
cv:
	nu = 0
	iH = base.B2i32(iG == nu)
	if iH != nu {
		wl = *(*int32)(unsafe.Add(a, uint32(b)+40))
		nv = iH
		nw = wl
		goto cw
	}
	ag = b
	dt = iH
	aw = K
	aX = d3
	du = K
	dv = aJ
	aY = f
	b9 = t
	aZ = aK
	cD = g
	ah = e
	goto k
cy:
	cl = bc + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cl
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	wn = base.B2i32(iI != 13)
	if iI != 13 {
		aH = iI
		aI = K
		bT = bc
		d2 = K
		aJ = cl
		aK = wn
		goto o
	}
	ny = 13
	nz = *(*int32)(unsafe.Add(a, uint32(b)+44))
	wo = base.B2i32(uint32(nz) <= uint32(cl))
	if uint32(nz) <= uint32(cl) {
		aH = ny
		aI = K
		bT = bc
		d2 = K
		aJ = cl
		aK = wo
		goto o
	}
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	nB = base.B2i32(nA != 10)
	if nA != 10 {
		aH = ny
		aI = K
		bT = bc
		d2 = K
		aJ = cl
		aK = nB
		goto o
	}
	nC = bc + 2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = nC
	aH = 10
	aI = K
	bT = bc
	d2 = K
	aJ = nC
	aK = nB
	goto o
cA:
	wq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fn = base.B2i32(uint32(wq) <= uint32(cQ))
	goto cB
cC:
	if fn != 0 {
		iK = fn
		goto aa
	}
	ws = int32(*(*uint8)(unsafe.Add(a, uint32(b)+240)))
	nE = ws & 64
	if nE != 0 {
		iK = nE
		goto aa
	}
	nF = *(*int32)(unsafe.Add(a, uint32(b)+32))
	nG = base.B2i32(uint32(nF) < 2)
	if uint32(nF) < 2 {
		nI = nG
		nJ = iJ
		bd = cQ
		goto cI
	}
	iK = nG
aa:
	iL = iK
	fo = 0
	goto cD
cE:
	m.StepsLeft = c - 1
	wu = Fn900(m, b)
	a = m.M
	c = m.StepsLeft
	wv = m.G1
	if wv == 1 {
		h = b
		i = iL
		j = fo
		k = cQ
		l = d4
		n = fm
		o = t
		p = cm
		q = g
		r = e
		s = 12
		goto a
	}
	fp = wu
	goto cF
cG:
	if fp != 0 {
		ae = b
		dl = fp
		au = fo
		aU = cQ
		dm = d4
		dn = fm
		aV = f
		b8 = t
		aW = cm
		cB = g
		af = e
		goto i
	}
	wx = *(*int32)(unsafe.Add(a, uint32(b)+40))
	nH = wx
	goto cH
cJ:
	cn = bd + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cn
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if d5 == 13 {
		goto ht
	}
	nP = 0
	nQ = base.B2i32(uint32((d5-58)&255) < 246)
	if uint32((d5-58)&255) < 246 {
		O = b
		dj = d5
		bl = nP
		bm = bd
		dk = nQ
		at = cn
		bn = f
		bo = t
		bp = cm
		bq = g
		br = e
		goto h
	}
	nR = d5
	nS = nP
	nT = nQ
	nU = cn
	goto cK
ht:
	nK = 0
	nL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	wz = base.B2i32(uint32(nL) <= uint32(cn))
	if uint32(nL) <= uint32(cn) {
		O = b
		dj = wz
		bl = nK
		bm = bd
		dk = d4
		at = cn
		bn = f
		bo = t
		bp = cm
		bq = g
		br = e
		goto h
	}
	nM = bd + 2
	nN = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+1)))
	wA = base.B2i32(nN == 10)
	if nN == 10 {
		goto hu
	}
	nO = cn
hv:
	O = b
	dj = nM
	bl = nK
	bm = bd
	dk = wA
	at = nO
	bn = f
	bo = t
	bp = cm
	bq = g
	br = e
	goto h
hu:
	nO = nM
	goto hv
cL:
	iM = d6
	goto cM
cN:
	if iM == 0 {
		goto hw
	}
	wD = base.B2i32(uint32((aL-58)&255) < 246)
	if uint32((aL-58)&255) < 246 {
		O = b
		dj = aL
		bl = aM
		bm = bU
		dk = wD
		at = aN
		bn = f
		bo = t
		bp = aO
		bq = g
		br = e
		goto h
	}
	fq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fq + 1
	wE = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*uint8)(unsafe.Add(a, uint32(fq+wE))) = uint8(aL)
	nX = 0
	fr = *(*int32)(unsafe.Add(a, uint32(b)+108))
	nY = *(*int32)(unsafe.Add(a, uint32(b)+104))
	wF = base.B2i32(nY < fr)
	if nY < fr {
		iU = fr
		fv = wF
		iV = fq
		L = nX
		goto H
	}
	nZ = fr << 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = nZ
	wG = *(*int32)(unsafe.Add(a, uint32(b)+124))
	fs = nZ
	ft = wG
	iN = fq
	iO = nX
	goto cO
hw:
	nV = 95
	nW = base.B2i32(aM == 0)
	if aM == 0 {
		iU = nW
		fv = aM
		iV = bU
		L = nV
		goto H
	}
	O = b
	dj = nW
	bl = aM
	bm = bU
	dk = nV
	at = aN
	bn = f
	bo = t
	bp = aO
	bq = g
	br = e
	goto h
cP:
	wI = m.G1
	if wI == 2 {
		goto hx
	}
	fu = ft
	iQ = fs
	iR = 1
hy:
	wQ = m.G1
	wR = m.G1
	if wR == 2 {
		goto hz
	}
	n0 = 0
hA:
	if base.B2i32(wQ == 0)|base.B2i32(n0 == 0) != 0 {
		goto hB
	}
	n2 = fu
hC:
	w0 = m.G1
	if w0 == 0 {
		goto hD
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	xa = m.G1
	if xa == 1 {
		h = b
		i = fs
		j = ft
		k = iN
		l = iO
		n = aN
		o = t
		p = aO
		q = g
		r = e
		s = 13
		goto a
	}
	iT = n3
	goto cQ
hx:
	wJ = m.G2
	wK = m.G2
	wL = *(*int32)(unsafe.Add(a, uint32(wK)))
	*(*int32)(unsafe.Add(a, uint32(wJ))) = wL - 12
	wM = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(wM)))
	wN = *(*int32)(unsafe.Add(a, uint32(iP)))
	wO = *(*int32)(unsafe.Add(a, uint32(iP)+4))
	wP = *(*int32)(unsafe.Add(a, uint32(iP)+8))
	fu = wN
	iQ = wO
	iR = wP
	goto hy
hE:
	w1 = m.G2
	w2 = *(*int32)(unsafe.Add(a, uint32(w1)))
	*(*int32)(unsafe.Add(a, uint32(w2))) = n1
	w3 = m.G2
	w4 = m.G2
	w5 = *(*int32)(unsafe.Add(a, uint32(w4)))
	*(*int32)(unsafe.Add(a, uint32(w3))) = w5 + 4
	w6 = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(w6)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = fu
	*(*int32)(unsafe.Add(a, uint32(iS)+4)) = iQ
	*(*int32)(unsafe.Add(a, uint32(iS)+8)) = iR
	w7 = m.G2
	w8 = m.G2
	w9 = *(*int32)(unsafe.Add(a, uint32(w8)))
	*(*int32)(unsafe.Add(a, uint32(w7))) = w9 + 12
	n3 = 0
	goto ab
hz:
	wS = m.G2
	wT = m.G2
	wU = *(*int32)(unsafe.Add(a, uint32(wT)))
	*(*int32)(unsafe.Add(a, uint32(wS))) = wU - 4
	wV = m.G2
	wW = *(*int32)(unsafe.Add(a, uint32(wV)))
	wX = *(*int32)(unsafe.Add(a, uint32(wW)))
	n0 = wX
	goto hA
hB:
	n1 = 0
	m.StepsLeft = c - 1
	wY = Fn4607(m, fu, iQ, iR, n1)
	a = m.M
	c = m.StepsLeft
	wZ = m.G1
	if wZ == 1 {
		goto hE
	}
	n2 = wY
	goto hC
hD:
	n3 = n2
	goto ab
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = iT
	goto cS
cT:
	n4 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	xd = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fw = base.B2i32(uint32(xd) <= uint32(n4))
	d7 = n4
	goto cU
cV:
	if fw != 0 {
		iW = fw
		goto ac
	}
	xf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+240)))
	n5 = xf & 64
	if n5 != 0 {
		iW = n5
		goto ac
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	n7 = base.B2i32(uint32(n6) < 2)
	if uint32(n6) < 2 {
		ob = n7
		be = d7
		goto c1
	}
	iW = n7
ac:
	iX = iW
	goto cW
cX:
	m.StepsLeft = c - 1
	xh = Fn900(m, b)
	a = m.M
	c = m.StepsLeft
	xi = m.G1
	if xi == 1 {
		h = b
		i = iX
		j = fv
		k = d7
		l = L
		n = aN
		o = t
		p = aO
		q = g
		r = e
		s = 14
		goto a
	}
	iY = xh
	goto cY
cZ:
	n8 = 0
	iZ = base.B2i32(iY == n8)
	if iZ != n8 {
		xk = *(*int32)(unsafe.Add(a, uint32(b)+40))
		n9 = iZ
		oa = xk
		goto c0
	}
	ae = b
	dl = iZ
	au = L
	aU = d7
	dm = L
	dn = aN
	aV = f
	b8 = t
	aW = aO
	cB = g
	af = e
	goto i
c2:
	co = be + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = co
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	xm = base.B2i32(i0 != 13)
	if i0 != 13 {
		aL = i0
		aM = L
		bU = be
		d6 = L
		aN = co
		aO = xm
		goto p
	}
	oc = 13
	od = *(*int32)(unsafe.Add(a, uint32(b)+44))
	xn = base.B2i32(uint32(od) <= uint32(co))
	if uint32(od) <= uint32(co) {
		aL = oc
		aM = L
		bU = be
		d6 = L
		aN = co
		aO = xn
		goto p
	}
	oe = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	of = base.B2i32(oe != 10)
	if oe != 10 {
		aL = oc
		aM = L
		bU = be
		d6 = L
		aN = co
		aO = of
		goto p
	}
	og = be + 2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = og
	aL = 10
	aM = L
	bU = be
	d6 = L
	aN = og
	aO = of
	goto p
c4:
	fx = 95
	oj = base.B2i32(cR == fx)
	if cR == fx {
		v = b
		oD = cR
		oE = i1
		oF = fx
		oG = oj
		oH = i2
		oI = i3
		goto dj
	}
	ok = cR
	ol = fx
	om = oj
	goto c5
c7:
	eb = i4
	goto c8
c9:
	on = xp
	goto da
db:
	i5 = 0
	xs = m.G1
	if xs == 2 {
		goto hF
	}
	ak = b
	oo = i5
	op = i5
hG:
	xA = m.G1
	if xA == 2 {
		goto hH
	}
	oq = i5
hI:
	xH = m.G1
	if xH == 0 {
		goto hJ
	}
	fA = oo
	i7 = op
hK:
	xJ = m.G1
	if xJ == 0 {
		goto hL
	}
	fB = i7
hM:
	xM = m.G1
	ot = 0
	if base.B2i32(xM == ot)|base.B2i32(oq == ot) != 0 {
		goto hN
	}
	i8 = fA
hO:
	xP = m.G1
	if xP == 0 {
		goto hP
	}
	ou = i8
hQ:
	fC = ou
	ov = fB
hR:
	xR = m.G1
	if xR == 0 {
		goto hS
	}
	ox = ov
hT:
	fD = ox
A:
	xU = m.G1
	if xU == 0 {
		goto hU
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	x4 = m.G1
	if x4 == 1 {
		h = b
		i = fy
		j = eb
		k = fz
		l = d8
		n = d9
		o = t
		p = ea
		q = g
		r = e
		s = 15
		goto a
	}
	cp = jb
	goto dc
hF:
	xt = m.G2
	xu = m.G2
	xv = *(*int32)(unsafe.Add(a, uint32(xu)))
	*(*int32)(unsafe.Add(a, uint32(xt))) = xv - 12
	xw = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(xw)))
	xx = *(*int32)(unsafe.Add(a, uint32(i6)))
	xy = *(*int32)(unsafe.Add(a, uint32(i6)+4))
	xz = *(*int32)(unsafe.Add(a, uint32(i6)+8))
	ak = xx
	oo = xz
	op = xy
	goto hG
hV:
	xV = m.G2
	xW = *(*int32)(unsafe.Add(a, uint32(xV)))
	*(*int32)(unsafe.Add(a, uint32(xW))) = 0
	xX = m.G2
	xY = m.G2
	xZ = *(*int32)(unsafe.Add(a, uint32(xY)))
	*(*int32)(unsafe.Add(a, uint32(xX))) = xZ + 4
	x0 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(x0)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = ak
	*(*int32)(unsafe.Add(a, uint32(ja)+4)) = fB
	*(*int32)(unsafe.Add(a, uint32(ja)+8)) = fA
	x1 = m.G2
	x2 = m.G2
	x3 = *(*int32)(unsafe.Add(a, uint32(x2)))
	*(*int32)(unsafe.Add(a, uint32(x1))) = x3 + 12
	jb = 0
	goto B
hH:
	xB = m.G2
	xC = m.G2
	xD = *(*int32)(unsafe.Add(a, uint32(xC)))
	*(*int32)(unsafe.Add(a, uint32(xB))) = xD - 4
	xE = m.G2
	xF = *(*int32)(unsafe.Add(a, uint32(xE)))
	xG = *(*int32)(unsafe.Add(a, uint32(xF)))
	oq = xG
	goto hI
hJ:
	or = *(*int32)(unsafe.Add(a, uint32(ak)+40))
	xI = *(*int32)(unsafe.Add(a, uint32(ak)+44))
	fA = or
	i7 = base.B2i32(uint32(xI) <= uint32(or))
	goto hK
hL:
	if i7 != 0 {
		goto ad
	}
	xK = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+240)))
	if xK&64 != 0 {
		goto ad
	}
	os = *(*int32)(unsafe.Add(a, uint32(ak)+32))
	xL = base.B2i32(uint32(os) < 2)
	if uint32(os) < 2 {
		fC = fA
		ov = xL
		goto hR
	}
ad:
	fB = -1
	goto hM
hN:
	m.StepsLeft = c - 1
	xN = Fn900(m, ak)
	a = m.M
	c = m.StepsLeft
	xO = m.G1
	if xO == 1 {
		goto hV
	}
	i8 = xN
	goto hO
hP:
	if i8 != 0 {
		fD = fB
		goto A
	}
	xQ = *(*int32)(unsafe.Add(a, uint32(ak)+40))
	ou = xQ
	goto hQ
hS:
	i9 = fC + 1
	*(*int32)(unsafe.Add(a, uint32(ak)+40)) = i9
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(fC))))
	if ow != 13 {
		fD = ow
		goto A
	}
	xS = *(*int32)(unsafe.Add(a, uint32(ak)+44))
	if uint32(xS) <= uint32(i9) {
		goto hW
	}
	xT = int32(*(*uint8)(unsafe.Add(a, uint32(i9))))
	if xT != 10 {
		fD = 13
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+40)) = fC + 2
	ox = 10
	goto hT
hW:
	jb = 13
	goto B
hU:
	jb = fD
	goto B
dd:
	if cp == -1 {
		goto ae
	}
	if cp == 95 {
		goto ae
	}
	x6 = base.B2i32(4294967285 < uint32(cp-58))
	if 4294967285 < uint32(cp-58) {
		fE = b
		bV = cp
		jf = x6
		goto I
	}
ae:
	oy = *(*int32)(unsafe.Add(a, uint32(b)+104))
	x7 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	oz = oy + x7
	x8 = 0
	*(*uint8)(unsafe.Add(a, uint32(oz))) = uint8(x8)
	jc = oz
	jd = oy
	goto de
df:
	m.StepsLeft = c - 1
	ya = Fn924(m, b)
	a = m.M
	c = m.StepsLeft
	yb = m.G1
	if yb == 1 {
		h = b
		i = jc
		j = jd
		k = fz
		l = d8
		n = d9
		o = t
		p = ea
		q = g
		r = e
		s = 16
		goto a
	}
	je = ya
	goto dg
dh:
	oA = base.B2i32(bV&-8 != 48)
	if bV&-8 != 48 {
		fT = fE
		cV = bV
		jJ = oA
		fU = bV
		jK = d8
		fV = d9
		fW = f
		fX = t
		fY = ea
		fZ = g
		f0 = e
		goto K
	}
	oB = oA
	oC = bV
	goto di
dk:
	oJ = oE
	goto dl
dm:
	jg = ec
	goto dn
do:
	if jg == 0 {
		goto hX
	}
	if uint32(F-58) < 4294967286 {
		goto hY
	}
	if 55 < uint32(F) {
		goto hZ
	}
	oM = *(*int32)(unsafe.Add(a, uint32(v)+104))
	*(*int32)(unsafe.Add(a, uint32(v)+104)) = oM + 1
	yh = *(*int32)(unsafe.Add(a, uint32(v)+124))
	*(*uint8)(unsafe.Add(a, uint32(yh+oM))) = uint8(F)
	oN = 0
	fF = *(*int32)(unsafe.Add(a, uint32(v)+108))
	oO = *(*int32)(unsafe.Add(a, uint32(v)+104))
	yi = base.B2i32(oO < fF)
	if oO < fF {
		R = oN
		jn = yi
		ed = fF
		jo = bf
		goto J
	}
	oP = fF << 1
	*(*int32)(unsafe.Add(a, uint32(v)+108)) = oP
	yj = *(*int32)(unsafe.Add(a, uint32(v)+124))
	jh = oN
	fG = yj
	fH = oP
	goto dp
hX:
	oK = 95
	oL = base.B2i32(al == 0)
	if al == 0 {
		R = oK
		jn = al
		ed = F
		jo = oL
		goto J
	}
	z = v
	cT = oK
	ac = al
	bh = F
	fM = oL
	ef = am
	cU = t
	bi = an
	goto z
hY:
	z = v
	cT = F
	ac = al
	bh = F
	fM = bf
	ef = am
	cU = t
	bi = an
	goto z
hZ:
	eh = v
	f1 = F
	f2 = al
	f3 = F
	f4 = bf
	f5 = am
	f6 = f
	f7 = t
	f8 = an
	f9 = g
	ga = e
	goto dS
dq:
	yl = m.G1
	if yl == 2 {
		goto h0
	}
	fI = fG
	jj = fH
	jk = 1
h1:
	yt = m.G1
	yu = m.G1
	if yu == 2 {
		goto h2
	}
	oQ = 0
h3:
	if base.B2i32(yt == 0)|base.B2i32(oQ == 0) != 0 {
		goto h4
	}
	oS = fI
h5:
	yD = m.G1
	if yD == 0 {
		goto h6
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	yN = m.G1
	if yN == 1 {
		h = v
		i = jh
		j = fG
		k = fH
		l = bf
		n = am
		o = t
		p = an
		q = g
		r = e
		s = 17
		goto a
	}
	jm = oT
	goto dr
h0:
	ym = m.G2
	yn = m.G2
	yo = *(*int32)(unsafe.Add(a, uint32(yn)))
	*(*int32)(unsafe.Add(a, uint32(ym))) = yo - 12
	yp = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(yp)))
	yq = *(*int32)(unsafe.Add(a, uint32(ji)))
	yr = *(*int32)(unsafe.Add(a, uint32(ji)+4))
	ys = *(*int32)(unsafe.Add(a, uint32(ji)+8))
	fI = yq
	jj = yr
	jk = ys
	goto h1
h7:
	yE = m.G2
	yF = *(*int32)(unsafe.Add(a, uint32(yE)))
	*(*int32)(unsafe.Add(a, uint32(yF))) = oR
	yG = m.G2
	yH = m.G2
	yI = *(*int32)(unsafe.Add(a, uint32(yH)))
	*(*int32)(unsafe.Add(a, uint32(yG))) = yI + 4
	yJ = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(yJ)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = fI
	*(*int32)(unsafe.Add(a, uint32(jl)+4)) = jj
	*(*int32)(unsafe.Add(a, uint32(jl)+8)) = jk
	yK = m.G2
	yL = m.G2
	yM = *(*int32)(unsafe.Add(a, uint32(yL)))
	*(*int32)(unsafe.Add(a, uint32(yK))) = yM + 12
	oT = 0
	goto af
h2:
	yv = m.G2
	yw = m.G2
	yx = *(*int32)(unsafe.Add(a, uint32(yw)))
	*(*int32)(unsafe.Add(a, uint32(yv))) = yx - 4
	yy = m.G2
	yz = *(*int32)(unsafe.Add(a, uint32(yy)))
	yA = *(*int32)(unsafe.Add(a, uint32(yz)))
	oQ = yA
	goto h3
h4:
	oR = 0
	m.StepsLeft = c - 1
	yB = Fn4607(m, fI, jj, jk, oR)
	a = m.M
	c = m.StepsLeft
	yC = m.G1
	if yC == 1 {
		goto h7
	}
	oS = yB
	goto h5
h6:
	oT = oS
	goto af
ds:
	*(*int32)(unsafe.Add(a, uint32(v)+124)) = jm
	goto dt
du:
	oU = *(*int32)(unsafe.Add(a, uint32(v)+40))
	yQ = *(*int32)(unsafe.Add(a, uint32(v)+44))
	fJ = base.B2i32(uint32(yQ) <= uint32(oU))
	ee = oU
	goto dv
dw:
	if fJ != 0 {
		jp = fJ
		goto ag
	}
	yS = int32(*(*uint8)(unsafe.Add(a, uint32(v)+240)))
	oV = yS & 64
	if oV != 0 {
		jp = oV
		goto ag
	}
	oW = *(*int32)(unsafe.Add(a, uint32(v)+32))
	oX = base.B2i32(uint32(oW) < 2)
	if uint32(oW) < 2 {
		o2 = oX
		bg = ee
		goto dC
	}
	jp = oX
ag:
	jq = jp
	goto dx
dy:
	m.StepsLeft = c - 1
	yU = Fn900(m, v)
	a = m.M
	c = m.StepsLeft
	yV = m.G1
	if yV == 1 {
		h = v
		i = R
		j = jq
		k = ed
		l = ee
		n = am
		o = t
		p = an
		q = g
		r = e
		s = 18
		goto a
	}
	jr = yU
	goto dz
dA:
	oY = 0
	oZ = base.B2i32(jr == oY)
	if oZ != oY {
		yX = *(*int32)(unsafe.Add(a, uint32(v)+40))
		o0 = oZ
		o1 = yX
		goto dB
	}
	z = v
	cT = -1
	ac = R
	bh = ed
	fM = ee
	ef = am
	cU = t
	bi = an
	goto z
dD:
	cS = bg + 1
	*(*int32)(unsafe.Add(a, uint32(v)+40)) = cS
	js = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	yZ = base.B2i32(js != 13)
	if js != 13 {
		ec = R
		al = R
		F = js
		bf = bg
		am = cS
		an = yZ
		goto q
	}
	o3 = 13
	o4 = *(*int32)(unsafe.Add(a, uint32(v)+44))
	jt = base.B2i32(uint32(o4) <= uint32(cS))
	if uint32(o4) <= uint32(cS) {
		ec = R
		al = R
		F = o3
		bf = bg
		am = cS
		an = jt
		goto q
	}
	o5 = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	o6 = base.B2i32(o5 != 10)
	if o5 != 10 {
		ec = R
		al = R
		F = o3
		bf = bg
		am = o6
		an = jt
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(v)+40)) = bg + 2
	ec = R
	al = R
	F = 10
	bf = bg
	am = o6
	an = jt
	goto q
dF:
	o8 = fL + 2
	*(*int32)(unsafe.Add(a, uint32(fK)+40)) = o8
	d = fK
	bW = ju
	bX = jv
	bY = fL
	bZ = o8
	b0 = jw
	A = f
	b1 = jx
	b2 = jy
	b3 = g
	B = e
	goto d
dG:
	y2 = *(*int32)(unsafe.Add(a, uint32(z)+104))
	fN = base.B2i32(y2 <= cU)
	goto dH
dI:
	if fN != 0 {
		aP = z
		eg = cT
		pb = fN
		jE = ef
		jF = cU
		jG = g
		goto dO
	}
	if cT == -1 {
		goto t
	}
	y4 = int32(*(*uint16)(unsafe.Add(a, uint32(z)+240)))
	y5 = y4 & 65471
	*(*uint16)(unsafe.Add(a, uint32(z)+240)) = uint16(y5)
	o9 = *(*int32)(unsafe.Add(a, uint32(z)+40))
	jz = o9 - 1
	*(*int32)(unsafe.Add(a, uint32(z)+40)) = jz
	y6 = *(*int32)(unsafe.Add(a, uint32(z)+36))
	if uint32(jz) <= uint32(y6) {
		goto t
	}
	y7 = int32(*(*uint8)(unsafe.Add(a, uint32(jz))))
	if y7 != 10 {
		goto t
	}
	pa = o9 - 2
	y8 = int32(*(*uint8)(unsafe.Add(a, uint32(pa))))
	if y8 != 13 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(z)+40)) = pa
t:
	cq = 0
	jA = *(*int32)(unsafe.Add(a, uint32(z)+104))
	y9 = *(*int32)(unsafe.Add(a, uint32(z)+124))
	jB = jA + y9
	*(*uint8)(unsafe.Add(a, uint32(jB))) = uint8(cq)
	if ac != 0 {
		a3 = z
		cb = jB
		a4 = ac
		bG = bh
		bH = jA
		bI = cq
		bJ = f
		bK = cq
		bL = bi
		bM = cq
		az = e
		goto e
	}
	jC = jB
	fO = jA
	fP = cq
	fQ = cq
	fR = cq
	goto dJ
dK:
	m.StepsLeft = c - 1
	zb = Fn925(m, z, 3)
	a = m.M
	c = m.StepsLeft
	zc = m.G1
	if zc == 1 {
		h = z
		i = jC
		j = ac
		k = bh
		l = fO
		n = fP
		o = fQ
		p = bi
		q = fR
		r = e
		s = 19
		goto a
	}
	fS = zb
	goto dL
dM:
	m.StepsLeft = c - 1
	ze = Fn926(m, z, 314, fS, 8, 0)
	a = m.M
	c = m.StepsLeft
	zf = m.G1
	if zf == 1 {
		h = z
		i = fS
		j = ac
		k = bh
		l = fO
		n = fP
		o = fQ
		p = bi
		q = fR
		r = e
		s = 20
		goto a
	}
	jD = ze
	goto dN
dP:
	pc = base.B2i32(ac == 0)
	if ac == 0 {
		fT = aP
		cV = eg
		jJ = ac
		fU = bh
		jK = pc
		fV = jE
		fW = f
		fX = jF
		fY = bi
		fZ = jG
		f0 = e
		goto K
	}
	if eg == -1 {
		goto u
	}
	zi = int32(*(*uint16)(unsafe.Add(a, uint32(aP)+240)))
	zj = zi & 65471
	*(*uint16)(unsafe.Add(a, uint32(aP)+240)) = uint16(zj)
	pd = *(*int32)(unsafe.Add(a, uint32(aP)+40))
	jH = pd - 1
	*(*int32)(unsafe.Add(a, uint32(aP)+40)) = jH
	zk = *(*int32)(unsafe.Add(a, uint32(aP)+36))
	if uint32(jH) <= uint32(zk) {
		goto u
	}
	zl = int32(*(*uint8)(unsafe.Add(a, uint32(jH))))
	if zl != 10 {
		goto u
	}
	pe = pd - 2
	zm = int32(*(*uint8)(unsafe.Add(a, uint32(pe))))
	if zm != 13 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(aP)+40)) = pe
u:
	jI = 0
	a3 = aP
	cb = eg
	a4 = ac
	bG = bh
	bH = pc
	bI = jI
	bJ = f
	bK = jI
	bL = bi
	bM = jI
	az = e
	goto e
dQ:
	pf = 0
	pg = base.B2i32(cV&-2 != 56)
	if cV&-2 != 56 {
		D = fT
		aQ = cV
		pr = pf
		cX = fU
		cY = pg
		cZ = fV
		c0 = fW
		c1 = fX
		c2 = fY
		c3 = fZ
		cr = f0
		goto dV
	}
	ph = pf
	pi = pg
	goto dR
dT:
	gb = 0
	zp = m.G1
	if zp == 2 {
		goto h8
	}
	cW = eh
	ej = 16794629
	pj = gb
	pk = gb
	pl = gb
h9:
	zz = m.G1
	if zz == 2 {
		goto ia
	}
	jL = gb
ib:
	zG = m.G1
	if zG == 0 {
		goto ic
	}
	ek = pj
	gc = pk
	jM = pl
id:
	zK = m.G1
	pn = 0
	if base.B2i32(zK == pn)|base.B2i32(jL == pn) != 0 {
		goto ie
	}
	jN = ej
ig:
	zN = m.G1
	if zN == 0 {
		goto ih
	}
	jO = jN
	jP = gc
ii:
	zQ = m.G1
	if base.B2i32(zQ == 0)|base.B2i32(jL == 1) != 0 {
		goto ij
	}
ik:
	zT = m.G1
	if zT == 0 {
		goto il
	}
ah:
	z5 = m.G1
	if z5 == 1 {
		h = eh
		i = f1
		j = f2
		k = f3
		l = f4
		n = f5
		o = f7
		p = f8
		q = f9
		r = ga
		s = 21
		goto a
	}
	goto dU
h8:
	zq = m.G2
	zr = m.G2
	zs = *(*int32)(unsafe.Add(a, uint32(zr)))
	*(*int32)(unsafe.Add(a, uint32(zq))) = zs - 20
	zt = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(zt)))
	zu = *(*int32)(unsafe.Add(a, uint32(ei)))
	zv = *(*int32)(unsafe.Add(a, uint32(ei)+8))
	zw = *(*int32)(unsafe.Add(a, uint32(ei)+12))
	zx = *(*int32)(unsafe.Add(a, uint32(ei)+16))
	zy = *(*int32)(unsafe.Add(a, uint32(ei)+4))
	cW = zu
	ej = zy
	pj = zv
	pk = zw
	pl = zx
	goto h9
ai:
	zW = m.G2
	zX = *(*int32)(unsafe.Add(a, uint32(zW)))
	*(*int32)(unsafe.Add(a, uint32(zX))) = pq
	zY = m.G2
	zZ = m.G2
	z0 = *(*int32)(unsafe.Add(a, uint32(zZ)))
	*(*int32)(unsafe.Add(a, uint32(zY))) = z0 + 4
	z1 = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(z1)))
	*(*int32)(unsafe.Add(a, uint32(el))) = cW
	*(*int32)(unsafe.Add(a, uint32(el)+4)) = po
	*(*int32)(unsafe.Add(a, uint32(el)+8)) = ek
	*(*int32)(unsafe.Add(a, uint32(el)+12)) = pp
	*(*int32)(unsafe.Add(a, uint32(el)+16)) = jM
	z2 = m.G2
	z3 = m.G2
	z4 = *(*int32)(unsafe.Add(a, uint32(z3)))
	*(*int32)(unsafe.Add(a, uint32(z2))) = z4 + 20
	goto ah
ia:
	zA = m.G2
	zB = m.G2
	zC = *(*int32)(unsafe.Add(a, uint32(zB)))
	*(*int32)(unsafe.Add(a, uint32(zA))) = zC - 4
	zD = m.G2
	zE = *(*int32)(unsafe.Add(a, uint32(zD)))
	zF = *(*int32)(unsafe.Add(a, uint32(zE)))
	jL = zF
	goto ib
ic:
	zH = m.G0
	pm = zH - 16
	m.G0 = pm
	m.StepsLeft = c - 1
	zI = Fn9834(m, ej)
	a = m.M
	c = m.StepsLeft
	zJ = *(*int32)(unsafe.Add(a, uint32(cW)+156))
	ek = pm
	gc = zI
	jM = zJ
	goto id
ie:
	m.StepsLeft = c - 1
	zL = Fn7540(m, ej, gc, jM)
	a = m.M
	c = m.StepsLeft
	zM = m.G1
	if zM == 1 {
		po = ej
		pp = gc
		pq = 0
		goto ai
	}
	jN = zL
	goto ig
ih:
	zO = *(*int32)(unsafe.Add(a, uint32(cW)+256))
	*(*int32)(unsafe.Add(a, uint32(ek))) = jN
	zP = *(*int32)(unsafe.Add(a, _consts[0]))
	jO = zP
	jP = zO
	goto ii
ij:
	jQ = 1
	m.StepsLeft = c - 1
	zR = Fn8619(m, jP, jO, jQ, ek)
	a = m.M
	c = m.StepsLeft
	zS = m.G1
	if zS == jQ {
		po = jO
		pp = jP
		pq = jQ
		goto ai
	}
	goto ik
il:
	zU = int32(*(*uint16)(unsafe.Add(a, uint32(cW)+240)))
	zV = zU | 4096
	*(*uint16)(unsafe.Add(a, uint32(cW)+240)) = uint16(zV)
	m.G0 = ek + 16
	goto ah
dW:
	gd = pr
	goto dX
dY:
	if gd != 0 {
		jR = gd
		goto aj
	}
	z9 = base.B2i32(aQ == 101)
	if aQ == 101 {
		jR = z9
		goto aj
	}
	ps = base.B2i32(aQ != 69)
	if aQ != 69 {
		pC = ps
		goto d3
	}
	jR = ps
aj:
	jS = jR
	goto dZ
d0:
	pt = 0
	Ab = m.G1
	if Ab == 2 {
		goto im
	}
	aR = D
	jU = 48
	pu = pt
in:
	Aj = m.G1
	if Aj == 2 {
		goto io
	}
	pv = pt
ip:
	Aq = m.G1
	if Aq == 0 {
		goto iq
	}
	jV = jU
	jW = pu
ir:
	At = m.G1
	if At == 0 {
		goto is
	}
	ge = jV
	jX = jW
it:
	Av = m.G1
	pz = 0
	if base.B2i32(Av == pz)|base.B2i32(pv == pz) != 0 {
		goto iu
	}
	pB = ge
iv:
	Ay = m.G1
	if Ay == 0 {
		goto iw
	}
C:
	AI = m.G1
	if AI == 1 {
		h = D
		i = aQ
		j = jS
		k = cX
		l = cY
		n = cZ
		o = c1
		p = c2
		q = c3
		r = cr
		s = 22
		goto a
	}
	goto d1
im:
	Ac = m.G2
	Ad = m.G2
	Ae = *(*int32)(unsafe.Add(a, uint32(Ad)))
	*(*int32)(unsafe.Add(a, uint32(Ac))) = Ae - 12
	Af = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(Af)))
	Ag = *(*int32)(unsafe.Add(a, uint32(jT)))
	Ah = *(*int32)(unsafe.Add(a, uint32(jT)+4))
	Ai = *(*int32)(unsafe.Add(a, uint32(jT)+8))
	aR = Ag
	jU = Ah
	pu = Ai
	goto in
ix:
	Az = m.G2
	AA = *(*int32)(unsafe.Add(a, uint32(Az)))
	*(*int32)(unsafe.Add(a, uint32(AA))) = 0
	AB = m.G2
	AC = m.G2
	AD = *(*int32)(unsafe.Add(a, uint32(AC)))
	*(*int32)(unsafe.Add(a, uint32(AB))) = AD + 4
	AE = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(AE)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = aR
	*(*int32)(unsafe.Add(a, uint32(jY)+4)) = ge
	*(*int32)(unsafe.Add(a, uint32(jY)+8)) = jX
	AF = m.G2
	AG = m.G2
	AH = *(*int32)(unsafe.Add(a, uint32(AG)))
	*(*int32)(unsafe.Add(a, uint32(AF))) = AH + 12
	goto C
io:
	Ak = m.G2
	Al = m.G2
	Am = *(*int32)(unsafe.Add(a, uint32(Al)))
	*(*int32)(unsafe.Add(a, uint32(Ak))) = Am - 4
	An = m.G2
	Ao = *(*int32)(unsafe.Add(a, uint32(An)))
	Ap = *(*int32)(unsafe.Add(a, uint32(Ao)))
	pv = Ap
	goto ip
iq:
	pw = *(*int32)(unsafe.Add(a, uint32(aR)+104))
	*(*int32)(unsafe.Add(a, uint32(aR)+104)) = pw + 1
	Ar = *(*int32)(unsafe.Add(a, uint32(aR)+124))
	*(*uint8)(unsafe.Add(a, uint32(Ar+pw))) = uint8(jU)
	px = *(*int32)(unsafe.Add(a, uint32(aR)+108))
	As = *(*int32)(unsafe.Add(a, uint32(aR)+104))
	jV = px
	jW = base.B2i32(As < px)
	goto ir
is:
	if jW != 0 {
		goto C
	}
	py = jV << 1
	*(*int32)(unsafe.Add(a, uint32(aR)+108)) = py
	Au = *(*int32)(unsafe.Add(a, uint32(aR)+124))
	ge = py
	jX = Au
	goto it
iu:
	pA = 1
	m.StepsLeft = c - 1
	Aw = Fn4608(m, jX, ge, pA)
	a = m.M
	c = m.StepsLeft
	Ax = m.G1
	if Ax == pA {
		goto ix
	}
	pB = Aw
	goto iv
iw:
	*(*int32)(unsafe.Add(a, uint32(aR)+124)) = pB
	goto C
d2:
	d = D
	bW = aQ
	bX = 0
	bY = cX
	bZ = cY
	b0 = cZ
	A = c0
	b1 = c1
	b2 = c2
	b3 = c3
	B = cr
	goto d
d4:
	if aQ == -1 {
		goto v
	}
	AL = int32(*(*uint16)(unsafe.Add(a, uint32(D)+240)))
	AM = AL & 65471
	*(*uint16)(unsafe.Add(a, uint32(D)+240)) = uint16(AM)
	pD = *(*int32)(unsafe.Add(a, uint32(D)+40))
	jZ = pD - 1
	*(*int32)(unsafe.Add(a, uint32(D)+40)) = jZ
	AN = *(*int32)(unsafe.Add(a, uint32(D)+36))
	if uint32(jZ) <= uint32(AN) {
		goto v
	}
	AO = int32(*(*uint8)(unsafe.Add(a, uint32(jZ))))
	if AO != 10 {
		goto v
	}
	pE = pD - 2
	AP = int32(*(*uint8)(unsafe.Add(a, uint32(pE))))
	if AP != 13 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(D)+40)) = pE
v:
	pF = *(*int32)(unsafe.Add(a, uint32(D)+104))
	AQ = *(*int32)(unsafe.Add(a, uint32(D)+124))
	pG = pF + AQ
	AR = 0
	*(*uint8)(unsafe.Add(a, uint32(pG))) = uint8(AR)
	j0 = pG
	gf = pF
	goto d5
d6:
	m.StepsLeft = c - 1
	AT = Fn925(m, D, 3)
	a = m.M
	c = m.StepsLeft
	AU = m.G1
	if AU == 1 {
		h = D
		i = j0
		j = gf
		k = cX
		l = cY
		n = cZ
		o = c1
		p = c2
		q = c3
		r = cr
		s = 23
		goto a
	}
	gg = AT
	goto d7
d8:
	m.StepsLeft = c - 1
	AW = Fn926(m, D, 314, gg, 10, 0)
	a = m.M
	c = m.StepsLeft
	AX = m.G1
	if AX == 1 {
		h = D
		i = gg
		j = gf
		k = cX
		l = cY
		n = cZ
		o = c1
		p = c2
		q = c3
		r = cr
		s = 24
		goto a
	}
	j1 = AW
	goto d9
ea:
	j2 = 0
	pH = j2
	pI = j2
	pJ = j2
	goto eb
ec:
	j3 = c4
	goto ed
ee:
	if j3 == 0 {
		goto iy
	}
	gi = *(*int32)(unsafe.Add(a, uint32(d)+104))
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = gi + 1
	A3 = *(*int32)(unsafe.Add(a, uint32(d)+124))
	*(*uint8)(unsafe.Add(a, uint32(gi+A3))) = uint8(x)
	pL = 0
	gj = *(*int32)(unsafe.Add(a, uint32(d)+108))
	pM = *(*int32)(unsafe.Add(a, uint32(d)+104))
	A4 = base.B2i32(pM < gj)
	if pM < gj {
		es = gj
		ao = pL
		et = gi
		ct = A4
		ap = u
		aq = y
		ar = C
		goto r
	}
	pN = gj << 1
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = pN
	A5 = *(*int32)(unsafe.Add(a, uint32(d)+124))
	gk = pN
	gl = pL
	gm = gi
	em = A5
	goto ef
iy:
	if x <= 94 {
		goto iz
	}
	gh = x - 95
	switch gh {
	case 0:
		kL = x
		g3 = S
		kM = T
		kN = gh
		kO = y
		kP = C
		goto fe
	default:
		dc = x
		dd = S
		de = T
		df = gh
		dg = u
		dh = y
		di = C
		goto g
	case 6:
		cs = x
		U = S
		gI = T
		ks = gh
		bj = y
		H = C
		goto L
	}
iz:
	A2 = base.B2i32(x == 46)
	if x == 46 {
		j9 = x
		aS = S
		c5 = T
		gq = A2
		goto ej
	}
	j4 = base.B2i32(x == 69)
	if x == 69 {
		cs = x
		U = S
		gI = T
		ks = j4
		bj = y
		H = C
		goto L
	}
	pK = base.B2i32(x != -1)
	if x != -1 {
		dc = pK
		dd = S
		de = T
		df = j4
		dg = u
		dh = y
		di = C
		goto g
	}
	cu = pK
	b7 = S
	cv = T
	cw = j4
	cx = u
	cy = y
	cz = G
	cA = C
	goto s
eg:
	A7 = m.G1
	if A7 == 2 {
		goto iA
	}
	gn = em
	j6 = gk
	j7 = 1
iB:
	Bf = m.G1
	Bg = m.G1
	if Bg == 2 {
		goto iC
	}
	pO = 0
iD:
	if base.B2i32(Bf == 0)|base.B2i32(pO == 0) != 0 {
		goto iE
	}
	pQ = gn
iF:
	Bp = m.G1
	if Bp == 0 {
		goto iG
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Bz = m.G1
	if Bz == 1 {
		h = d
		i = gk
		j = gl
		k = gm
		l = em
		n = u
		o = y
		p = G
		q = C
		r = B
		s = 25
		goto a
	}
	gp = pR
	goto eh
iA:
	A8 = m.G2
	A9 = m.G2
	Ba = *(*int32)(unsafe.Add(a, uint32(A9)))
	*(*int32)(unsafe.Add(a, uint32(A8))) = Ba - 12
	Bb = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(Bb)))
	Bc = *(*int32)(unsafe.Add(a, uint32(j5)))
	Bd = *(*int32)(unsafe.Add(a, uint32(j5)+4))
	Be = *(*int32)(unsafe.Add(a, uint32(j5)+8))
	gn = Bc
	j6 = Bd
	j7 = Be
	goto iB
iH:
	Bq = m.G2
	Br = *(*int32)(unsafe.Add(a, uint32(Bq)))
	*(*int32)(unsafe.Add(a, uint32(Br))) = pP
	Bs = m.G2
	Bt = m.G2
	Bu = *(*int32)(unsafe.Add(a, uint32(Bt)))
	*(*int32)(unsafe.Add(a, uint32(Bs))) = Bu + 4
	Bv = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(Bv)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = gn
	*(*int32)(unsafe.Add(a, uint32(j8)+4)) = j6
	*(*int32)(unsafe.Add(a, uint32(j8)+8)) = j7
	Bw = m.G2
	Bx = m.G2
	By = *(*int32)(unsafe.Add(a, uint32(Bx)))
	*(*int32)(unsafe.Add(a, uint32(Bw))) = By + 12
	pR = 0
	goto ak
iC:
	Bh = m.G2
	Bi = m.G2
	Bj = *(*int32)(unsafe.Add(a, uint32(Bi)))
	*(*int32)(unsafe.Add(a, uint32(Bh))) = Bj - 4
	Bk = m.G2
	Bl = *(*int32)(unsafe.Add(a, uint32(Bk)))
	Bm = *(*int32)(unsafe.Add(a, uint32(Bl)))
	pO = Bm
	goto iD
iE:
	pP = 0
	m.StepsLeft = c - 1
	Bn = Fn4607(m, gn, j6, j7, pP)
	a = m.M
	c = m.StepsLeft
	Bo = m.G1
	if Bo == 1 {
		goto iH
	}
	pQ = Bn
	goto iF
iG:
	pR = pQ
	goto ak
ei:
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = gp
	es = gp
	ao = gl
	et = gm
	ct = em
	ap = u
	aq = y
	ar = C
	goto r
ek:
	if aS != 0 {
		a3 = d
		cb = j9
		a4 = aS
		bG = c5
		bH = gq
		bI = u
		bJ = A
		bK = y
		bL = G
		bM = C
		az = B
		goto e
	}
	pS = y | C
	if pS != 0 {
		dc = pS
		dd = aS
		de = c5
		df = gq
		dg = u
		dh = y
		di = C
		goto g
	}
	pT = *(*int32)(unsafe.Add(a, uint32(d)+40))
	BC = *(*int32)(unsafe.Add(a, uint32(d)+44))
	gr = pT
	gs = base.B2i32(uint32(BC) <= uint32(pT))
	goto el
em:
	if gs != 0 {
		ka = gs
		goto al
	}
	BE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+240)))
	pU = BE & 64
	if pU != 0 {
		ka = pU
		goto al
	}
	pV = *(*int32)(unsafe.Add(a, uint32(d)+32))
	pW = base.B2i32(uint32(pV) < 2)
	if uint32(pV) < 2 {
		b4 = gr
		p0 = pW
		goto es
	}
	ka = pW
al:
	gt = ka
	goto en
eo:
	m.StepsLeft = c - 1
	BG = Fn900(m, d)
	a = m.M
	c = m.StepsLeft
	BH = m.G1
	if BH == 1 {
		h = d
		i = gr
		j = aS
		k = c5
		l = gt
		n = u
		o = y
		p = G
		q = C
		r = B
		s = 26
		goto a
	}
	kb = BG
	goto ep
eq:
	pX = 0
	pY = base.B2i32(kb == pX)
	if pY != pX {
		BJ = *(*int32)(unsafe.Add(a, uint32(d)+40))
		pZ = BJ
		goto er
	}
	kT = pY
	kU = aS
	kV = c5
	kW = gt
	kX = u
	kY = y
	kZ = 0
	goto M
et:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = b4 + 1
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	if kc == 13 {
		goto iI
	}
	if 245 < uint32((kc-58)&255) {
		goto iJ
	}
	gu = b4 + 1
am:
	c6 = gu - 1
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = c6
	BN = int32(*(*uint16)(unsafe.Add(a, uint32(d)+240)))
	gv = BN & -65
	*(*uint16)(unsafe.Add(a, uint32(d)+240)) = uint16(gv)
	gw = 0
	gx = *(*int32)(unsafe.Add(a, uint32(d)+36))
	p2 = base.B2i32(uint32(gx) < uint32(c6))
	if p2 == gw {
		goto iK
	}
	BO = int32(*(*uint8)(unsafe.Add(a, uint32(c6))))
	p3 = base.B2i32(BO == 10)
	if p3 == 0 {
		goto iL
	}
	p4 = gu - 2
	p5 = int32(*(*uint8)(unsafe.Add(a, uint32(p4))))
	BP = base.B2i32(p5 == 13)
	if p5 == 13 {
		goto iM
	}
	p6 = c6
iN:
	N = p6
	V = aS
	as = gv
	ad = gx
	W = u
	X = 0
	Y = BP
	Z = gw
	goto c
iJ:
	ke = *(*int32)(unsafe.Add(a, uint32(d)+104))
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = ke + 1
	BQ = *(*int32)(unsafe.Add(a, uint32(d)+124))
	BR = 46
	*(*uint8)(unsafe.Add(a, uint32(ke+BQ))) = uint8(BR)
	p7 = *(*int32)(unsafe.Add(a, uint32(d)+104))
	p8 = *(*int32)(unsafe.Add(a, uint32(d)+108))
	BS = *(*int32)(unsafe.Add(a, uint32(d)+124))
	kf = p7
	en = BS
	c7 = kc
	gy = p8
	eo = base.B2i32(p7 < p8)
	ep = ke
	goto eu
iI:
	kd = b4 + 1
	BL = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if uint32(BL) <= uint32(kd) {
		gu = kd
		goto am
	}
	BM = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+1)))
	if BM == 10 {
		goto iO
	}
	p1 = kd
iP:
	gu = p1
	goto am
iO:
	p1 = b4 + 2
	goto iP
iK:
	N = c6
	V = aS
	as = gv
	ad = gx
	W = u
	X = 0
	Y = p2
	Z = gw
	goto c
iL:
	N = c6
	V = aS
	as = gv
	ad = gx
	W = u
	X = 0
	Y = p3
	Z = gw
	goto c
iM:
	p6 = p4
	goto iN
ev:
	if eo != 0 {
		gB = kf
		kl = en
		goto eB
	}
	p9 = gy << 1
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = p9
	gz = p9
	goto ew
ex:
	BV = m.G1
	if BV == 2 {
		goto iQ
	}
	gA = en
	kh = gz
	ki = 1
iR:
	B3 = m.G1
	B4 = m.G1
	if B4 == 2 {
		goto iS
	}
	qa = 0
iT:
	if base.B2i32(B3 == 0)|base.B2i32(qa == 0) != 0 {
		goto iU
	}
	qc = gA
iV:
	Cd = m.G1
	if Cd == 0 {
		goto iW
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	Cn = m.G1
	if Cn == 1 {
		h = d
		i = gz
		j = en
		k = c7
		l = gy
		n = u
		o = eo
		p = G
		q = ep
		r = B
		s = 27
		goto a
	}
	kk = qd
	goto ey
iQ:
	BW = m.G2
	BX = m.G2
	BY = *(*int32)(unsafe.Add(a, uint32(BX)))
	*(*int32)(unsafe.Add(a, uint32(BW))) = BY - 12
	BZ = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(BZ)))
	B0 = *(*int32)(unsafe.Add(a, uint32(kg)))
	B1 = *(*int32)(unsafe.Add(a, uint32(kg)+4))
	B2 = *(*int32)(unsafe.Add(a, uint32(kg)+8))
	gA = B0
	kh = B1
	ki = B2
	goto iR
iX:
	Ce = m.G2
	Cf = *(*int32)(unsafe.Add(a, uint32(Ce)))
	*(*int32)(unsafe.Add(a, uint32(Cf))) = qb
	Cg = m.G2
	Ch = m.G2
	Ci = *(*int32)(unsafe.Add(a, uint32(Ch)))
	*(*int32)(unsafe.Add(a, uint32(Cg))) = Ci + 4
	Cj = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(Cj)))
	*(*int32)(unsafe.Add(a, uint32(kj))) = gA
	*(*int32)(unsafe.Add(a, uint32(kj)+4)) = kh
	*(*int32)(unsafe.Add(a, uint32(kj)+8)) = ki
	Ck = m.G2
	Cl = m.G2
	Cm = *(*int32)(unsafe.Add(a, uint32(Cl)))
	*(*int32)(unsafe.Add(a, uint32(Ck))) = Cm + 12
	qd = 0
	goto an
iS:
	B5 = m.G2
	B6 = m.G2
	B7 = *(*int32)(unsafe.Add(a, uint32(B6)))
	*(*int32)(unsafe.Add(a, uint32(B5))) = B7 - 4
	B8 = m.G2
	B9 = *(*int32)(unsafe.Add(a, uint32(B8)))
	Ca = *(*int32)(unsafe.Add(a, uint32(B9)))
	qa = Ca
	goto iT
iU:
	qb = 0
	m.StepsLeft = c - 1
	Cb = Fn4607(m, gA, kh, ki, qb)
	a = m.M
	c = m.StepsLeft
	Cc = m.G1
	if Cc == 1 {
		goto iX
	}
	qc = Cb
	goto iV
iW:
	qd = qc
	goto an
ez:
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = kk
	Cp = *(*int32)(unsafe.Add(a, uint32(d)+104))
	qe = Cp
	goto eA
eC:
	qf = gB + 1
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = qf
	*(*uint8)(unsafe.Add(a, uint32(gB+kl))) = uint8(c7)
	qg = *(*int32)(unsafe.Add(a, uint32(d)+108))
	Cr = *(*int32)(unsafe.Add(a, uint32(d)+104))
	gC = qg
	gD = base.B2i32(Cr < qg)
	gE = qf
	goto eD
eE:
	if gD != 0 {
		kr = gC
		qm = gD
		goto eK
	}
	qh = gC << 1
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = qh
	Ct = *(*int32)(unsafe.Add(a, uint32(d)+124))
	gF = qh
	gG = Ct
	goto eF
eG:
	Cv = m.G1
	if Cv == 2 {
		goto iY
	}
	gH = gG
	kn = gF
	ko = 1
iZ:
	CD = m.G1
	CE = m.G1
	if CE == 2 {
		goto i0
	}
	qi = 0
i1:
	if base.B2i32(CD == 0)|base.B2i32(qi == 0) != 0 {
		goto i2
	}
	qk = gH
i3:
	CN = m.G1
	if CN == 0 {
		goto i4
	}
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	CX = m.G1
	if CX == 1 {
		h = d
		i = gF
		j = gG
		k = c7
		l = gE
		n = u
		o = eo
		p = G
		q = ep
		r = B
		s = 28
		goto a
	}
	kq = ql
	goto eH
iY:
	Cw = m.G2
	Cx = m.G2
	Cy = *(*int32)(unsafe.Add(a, uint32(Cx)))
	*(*int32)(unsafe.Add(a, uint32(Cw))) = Cy - 12
	Cz = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(Cz)))
	CA = *(*int32)(unsafe.Add(a, uint32(km)))
	CB = *(*int32)(unsafe.Add(a, uint32(km)+4))
	CC = *(*int32)(unsafe.Add(a, uint32(km)+8))
	gH = CA
	kn = CB
	ko = CC
	goto iZ
i5:
	CO = m.G2
	CP = *(*int32)(unsafe.Add(a, uint32(CO)))
	*(*int32)(unsafe.Add(a, uint32(CP))) = qj
	CQ = m.G2
	CR = m.G2
	CS = *(*int32)(unsafe.Add(a, uint32(CR)))
	*(*int32)(unsafe.Add(a, uint32(CQ))) = CS + 4
	CT = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(CT)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = gH
	*(*int32)(unsafe.Add(a, uint32(kp)+4)) = kn
	*(*int32)(unsafe.Add(a, uint32(kp)+8)) = ko
	CU = m.G2
	CV = m.G2
	CW = *(*int32)(unsafe.Add(a, uint32(CV)))
	*(*int32)(unsafe.Add(a, uint32(CU))) = CW + 12
	ql = 0
	goto ao
i0:
	CF = m.G2
	CG = m.G2
	CH = *(*int32)(unsafe.Add(a, uint32(CG)))
	*(*int32)(unsafe.Add(a, uint32(CF))) = CH - 4
	CI = m.G2
	CJ = *(*int32)(unsafe.Add(a, uint32(CI)))
	CK = *(*int32)(unsafe.Add(a, uint32(CJ)))
	qi = CK
	goto i1
i2:
	qj = 0
	m.StepsLeft = c - 1
	CL = Fn4607(m, gH, kn, ko, qj)
	a = m.M
	c = m.StepsLeft
	CM = m.G1
	if CM == 1 {
		goto i5
	}
	qk = CL
	goto i3
i4:
	ql = qk
	goto ao
eI:
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = kq
	goto eJ
eL:
	qn = 0
	es = kr
	ao = qn
	et = c7
	ct = gE
	ap = u + 1
	aq = qn
	ar = ep
	goto r
eM:
	if U != 0 {
		goto i6
	}
	qp = 0
	qq = base.B2i32(bj == qp)
	if qq == qp {
		goto i7
	}
	qr = *(*int32)(unsafe.Add(a, uint32(d)+40))
	C4 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	gM = base.B2i32(uint32(C4) <= uint32(qr))
	gN = qr
	goto eN
i6:
	C1 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+240)))
	gJ = C1 & -65
	*(*uint16)(unsafe.Add(a, uint32(d)+240)) = uint16(gJ)
	gK = *(*int32)(unsafe.Add(a, uint32(d)+40))
	c8 = gK - 1
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = c8
	gL = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if uint32(c8) <= uint32(gL) {
		N = c8
		V = U
		as = gJ
		ad = gL
		W = u
		X = bj
		Y = gK
		Z = H
		goto c
	}
	C2 = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	if C2 != 10 {
		N = c8
		V = U
		as = gJ
		ad = gL
		W = u
		X = bj
		Y = gK
		Z = H
		goto c
	}
	kt = gK - 2
	C3 = int32(*(*uint8)(unsafe.Add(a, uint32(kt))))
	if C3 == 13 {
		goto i8
	}
	qo = c8
i9:
	N = qo
	V = U
	as = gJ
	ad = gL
	W = u
	X = bj
	Y = kt
	Z = H
	goto c
i8:
	qo = kt
	goto i9
i7:
	dc = cs
	dd = U
	de = gI
	df = qq
	dg = u
	dh = 1
	di = H
	goto g
eO:
	if gM != 0 {
		ku = gM
		goto ap
	}
	C6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+240)))
	qs = C6 & 64
	if qs != 0 {
		ku = qs
		goto ap
	}
	qt = *(*int32)(unsafe.Add(a, uint32(d)+32))
	qu = base.B2i32(uint32(qt) < 2)
	if uint32(qt) < 2 {
		qw = qu
		b5 = gN
		goto eU
	}
	ku = qu
ap:
	gO = ku
	goto eP
eQ:
	m.StepsLeft = c - 1
	C8 = Fn900(m, d)
	a = m.M
	c = m.StepsLeft
	C9 = m.G1
	if C9 == 1 {
		h = d
		i = cs
		j = U
		k = gO
		l = gN
		n = u
		o = bj
		p = G
		q = H
		r = B
		s = 29
		goto a
	}
	gP = C8
	goto eR
eS:
	if gP != 0 {
		kT = cs
		kU = U
		kV = gO
		kW = gP
		kX = u
		kY = bj
		kZ = H
		goto M
	}
	Db = *(*int32)(unsafe.Add(a, uint32(d)+40))
	qv = Db
	goto eT
eV:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = b5 + 1
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	switch gQ - 43 {
	case 0, 2:
		goto aq
	case 1:
		goto ar
	default:
	}
	if gQ != 13 {
		goto ar
	}
	kv = b5 + 1
	Dd = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if uint32(Dd) <= uint32(kv) {
		c9 = kv
		goto as
	}
	De = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+1)))
	if De == 10 {
		goto ja
	}
	qx = kv
jb:
	c9 = qx
as:
	da = c9 - 1
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = da
	Df = int32(*(*uint16)(unsafe.Add(a, uint32(d)+240)))
	gR = Df & -65
	*(*uint16)(unsafe.Add(a, uint32(d)+240)) = uint16(gR)
	kw = 0
	gS = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if uint32(da) <= uint32(gS) {
		N = da
		V = U
		as = gR
		ad = gS
		W = u
		X = kw
		Y = c9
		Z = H
		goto c
	}
	Dg = int32(*(*uint8)(unsafe.Add(a, uint32(da))))
	if Dg != 10 {
		N = da
		V = U
		as = gR
		ad = gS
		W = u
		X = kw
		Y = c9
		Z = H
		goto c
	}
	kx = c9 - 2
	Dh = int32(*(*uint8)(unsafe.Add(a, uint32(kx))))
	if Dh == 13 {
		goto jc
	}
	qy = da
jd:
	N = qy
	V = U
	as = gR
	ad = gS
	W = u
	X = kw
	Y = kx
	Z = H
	goto c
aq:
	qz = *(*int32)(unsafe.Add(a, uint32(d)+104))
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = qz + 1
	Di = *(*int32)(unsafe.Add(a, uint32(d)+124))
	*(*uint8)(unsafe.Add(a, uint32(qz+Di))) = uint8(cs)
	qA = *(*int32)(unsafe.Add(a, uint32(d)+104))
	qB = *(*int32)(unsafe.Add(a, uint32(d)+108))
	Dj = *(*int32)(unsafe.Add(a, uint32(d)+124))
	ky = qA
	eq = Dj
	aT = gQ
	gT = qB
	er = base.B2i32(qA < qB)
	goto eW
ar:
	if 245 < uint32((gQ-58)&255) {
		goto aq
	}
	c9 = b5 + 1
	goto as
ja:
	qx = b5 + 2
	goto jb
jc:
	qy = kx
	goto jd
eX:
	if er != 0 {
		gW = ky
		kE = eq
		goto e3
	}
	qC = gT << 1
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = qC
	gU = qC
	goto eY
eZ:
	Dm = m.G1
	if Dm == 2 {
		goto je
	}
	gV = eq
	kA = gU
	kB = 1
jf:
	Du = m.G1
	Dv = m.G1
	if Dv == 2 {
		goto jg
	}
	qD = 0
jh:
	if base.B2i32(Du == 0)|base.B2i32(qD == 0) != 0 {
		goto ji
	}
	qF = gV
jj:
	DE = m.G1
	if DE == 0 {
		goto jk
	}
	base.Wasm_trap_unreachable()
	for {
	}
at:
	DO = m.G1
	if DO == 1 {
		h = d
		i = gU
		j = eq
		k = aT
		l = gT
		n = u
		o = er
		p = G
		q = H
		r = B
		s = 30
		goto a
	}
	kD = qG
	goto e0
je:
	Dn = m.G2
	Do = m.G2
	Dp = *(*int32)(unsafe.Add(a, uint32(Do)))
	*(*int32)(unsafe.Add(a, uint32(Dn))) = Dp - 12
	Dq = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(Dq)))
	Dr = *(*int32)(unsafe.Add(a, uint32(kz)))
	Ds = *(*int32)(unsafe.Add(a, uint32(kz)+4))
	Dt = *(*int32)(unsafe.Add(a, uint32(kz)+8))
	gV = Dr
	kA = Ds
	kB = Dt
	goto jf
jl:
	DF = m.G2
	DG = *(*int32)(unsafe.Add(a, uint32(DF)))
	*(*int32)(unsafe.Add(a, uint32(DG))) = qE
	DH = m.G2
	DI = m.G2
	DJ = *(*int32)(unsafe.Add(a, uint32(DI)))
	*(*int32)(unsafe.Add(a, uint32(DH))) = DJ + 4
	DK = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(DK)))
	*(*int32)(unsafe.Add(a, uint32(kC))) = gV
	*(*int32)(unsafe.Add(a, uint32(kC)+4)) = kA
	*(*int32)(unsafe.Add(a, uint32(kC)+8)) = kB
	DL = m.G2
	DM = m.G2
	DN = *(*int32)(unsafe.Add(a, uint32(DM)))
	*(*int32)(unsafe.Add(a, uint32(DL))) = DN + 12
	qG = 0
	goto at
jg:
	Dw = m.G2
	Dx = m.G2
	Dy = *(*int32)(unsafe.Add(a, uint32(Dx)))
	*(*int32)(unsafe.Add(a, uint32(Dw))) = Dy - 4
	Dz = m.G2
	DA = *(*int32)(unsafe.Add(a, uint32(Dz)))
	DB = *(*int32)(unsafe.Add(a, uint32(DA)))
	qD = DB
	goto jh
ji:
	qE = 0
	m.StepsLeft = c - 1
	DC = Fn4607(m, gV, kA, kB, qE)
	a = m.M
	c = m.StepsLeft
	DD = m.G1
	if DD == 1 {
		goto jl
	}
	qF = DC
	goto jj
jk:
	qG = qF
	goto at
e1:
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = kD
	DQ = *(*int32)(unsafe.Add(a, uint32(d)+104))
	qH = DQ
	goto e2
e4:
	qI = gW + 1
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = qI
	*(*uint8)(unsafe.Add(a, uint32(gW+kE))) = uint8(aT)
	qJ = *(*int32)(unsafe.Add(a, uint32(d)+108))
	DS = *(*int32)(unsafe.Add(a, uint32(d)+104))
	gX = qJ
	gY = base.B2i32(DS < qJ)
	gZ = qI
	goto e5
e6:
	if gY != 0 {
		qP = gX
		qQ = gY
		goto fc
	}
	qK = gX << 1
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = qK
	DU = *(*int32)(unsafe.Add(a, uint32(d)+124))
	g0 = qK
	g1 = DU
	goto e7
e8:
	DW = m.G1
	if DW == 2 {
		goto jm
	}
	g2 = g1
	kG = g0
	kH = 1
jn:
	D4 = m.G1
	D5 = m.G1
	if D5 == 2 {
		goto jo
	}
	qL = 0
jp:
	if base.B2i32(D4 == 0)|base.B2i32(qL == 0) != 0 {
		goto jq
	}
	qN = g2
jr:
	Ee = m.G1
	if Ee == 0 {
		goto js
	}
	base.Wasm_trap_unreachable()
	for {
	}
au:
	Eo = m.G1
	if Eo == 1 {
		h = d
		i = g0
		j = g1
		k = aT
		l = gZ
		n = u
		o = er
		p = G
		q = H
		r = B
		s = 31
		goto a
	}
	kJ = qO
	goto e9
jm:
	DX = m.G2
	DY = m.G2
	DZ = *(*int32)(unsafe.Add(a, uint32(DY)))
	*(*int32)(unsafe.Add(a, uint32(DX))) = DZ - 12
	D0 = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(D0)))
	D1 = *(*int32)(unsafe.Add(a, uint32(kF)))
	D2 = *(*int32)(unsafe.Add(a, uint32(kF)+4))
	D3 = *(*int32)(unsafe.Add(a, uint32(kF)+8))
	g2 = D1
	kG = D2
	kH = D3
	goto jn
jt:
	Ef = m.G2
	Eg = *(*int32)(unsafe.Add(a, uint32(Ef)))
	*(*int32)(unsafe.Add(a, uint32(Eg))) = qM
	Eh = m.G2
	Ei = m.G2
	Ej = *(*int32)(unsafe.Add(a, uint32(Ei)))
	*(*int32)(unsafe.Add(a, uint32(Eh))) = Ej + 4
	Ek = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(Ek)))
	*(*int32)(unsafe.Add(a, uint32(kI))) = g2
	*(*int32)(unsafe.Add(a, uint32(kI)+4)) = kG
	*(*int32)(unsafe.Add(a, uint32(kI)+8)) = kH
	El = m.G2
	Em = m.G2
	En = *(*int32)(unsafe.Add(a, uint32(Em)))
	*(*int32)(unsafe.Add(a, uint32(El))) = En + 12
	qO = 0
	goto au
jo:
	D6 = m.G2
	D7 = m.G2
	D8 = *(*int32)(unsafe.Add(a, uint32(D7)))
	*(*int32)(unsafe.Add(a, uint32(D6))) = D8 - 4
	D9 = m.G2
	Ea = *(*int32)(unsafe.Add(a, uint32(D9)))
	Eb = *(*int32)(unsafe.Add(a, uint32(Ea)))
	qL = Eb
	goto jp
jq:
	qM = 0
	m.StepsLeft = c - 1
	Ec = Fn4607(m, g2, kG, kH, qM)
	a = m.M
	c = m.StepsLeft
	Ed = m.G1
	if Ed == 1 {
		goto jt
	}
	qN = Ec
	goto jr
js:
	qO = qN
	goto au
fa:
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = kJ
	goto fb
fd:
	if aT == 43 {
		goto ju
	}
	kK = 0
jv:
	if aT == 45 {
		goto jw
	}
	qR = kK
jx:
	es = kK
	ao = qR
	et = aT
	ct = gZ
	ap = u + 1
	aq = 1
	ar = H
	goto r
ju:
	kK = aT
	goto jv
jw:
	qR = aT
	goto jx
ff:
	if g3 != 0 {
		dc = kL
		dd = g3
		de = kM
		df = kN
		dg = u
		dh = kO
		di = kP
		goto g
	}
	qS = 95
	goto fg
fh:
	qT = *(*int32)(unsafe.Add(a, uint32(d)+40))
	Et = *(*int32)(unsafe.Add(a, uint32(d)+44))
	kQ = base.B2i32(uint32(Et) <= uint32(qT))
	eu = qT
	goto fi
fj:
	if kQ != 0 {
		goto av
	}
	Ev = int32(*(*uint8)(unsafe.Add(a, uint32(d)+240)))
	if Ev&64 != 0 {
		goto av
	}
	qU = *(*int32)(unsafe.Add(a, uint32(d)+32))
	Ew = base.B2i32(uint32(qU) < 2)
	if uint32(qU) < 2 {
		qW = Ew
		bk = eu
		qX = ct
		goto fp
	}
av:
	g4 = -1
	goto fk
fl:
	m.StepsLeft = c - 1
	Ey = Fn900(m, d)
	a = m.M
	c = m.StepsLeft
	Ez = m.G1
	if Ez == 1 {
		h = d
		i = g4
		j = ao
		k = eu
		l = ct
		n = ap
		o = aq
		p = G
		q = ar
		r = B
		s = 32
		goto a
	}
	g5 = Ey
	goto fm
fn:
	if g5 != 0 {
		x = g4
		S = ao
		T = eu
		c4 = g5
		u = ap
		y = aq
		C = ar
		goto f
	}
	EB = *(*int32)(unsafe.Add(a, uint32(d)+40))
	qV = EB
	goto fo
fq:
	db = bk + 1
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = db
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	ED = base.B2i32(kR != 13)
	if kR != 13 {
		x = kR
		S = ao
		T = bk
		c4 = db
		u = ap
		y = aq
		G = ED
		C = ar
		goto f
	}
	qY = 13
	qZ = *(*int32)(unsafe.Add(a, uint32(d)+44))
	kS = base.B2i32(uint32(qZ) <= uint32(db))
	if uint32(qZ) <= uint32(db) {
		x = qY
		S = ao
		T = bk
		c4 = db
		u = ap
		y = aq
		G = kS
		C = ar
		goto f
	}
	q0 = int32(*(*uint8)(unsafe.Add(a, uint32(db))))
	q1 = base.B2i32(q0 != 10)
	if q0 != 10 {
		x = qY
		S = ao
		T = bk
		c4 = q1
		u = ap
		y = aq
		G = kS
		C = ar
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = bk + 2
	x = 10
	S = ao
	T = bk
	c4 = q1
	u = ap
	y = aq
	G = kS
	C = ar
	goto f
fr:
	q2 = kY
	goto fs
ft:
	EG = int32(*(*uint16)(unsafe.Add(a, uint32(d)+240)))
	EH = *(*int32)(unsafe.Add(a, uint32(d)+36))
	EI = *(*int32)(unsafe.Add(a, uint32(d)+40))
	q3 = EI
	q4 = EG & -65
	q5 = EH
	goto fu
fv:
	*(*uint16)(unsafe.Add(a, uint32(d)+240)) = uint16(as)
	b6 = N - 1
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = b6
	EK = base.B2i32(uint32(b6) <= uint32(ad))
	if uint32(b6) <= uint32(ad) {
		cu = N
		b7 = V
		cv = b6
		cw = EK
		cx = W
		cy = X
		cz = Y
		cA = Z
		goto s
	}
	q6 = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	EL = base.B2i32(q6 != 10)
	if q6 != 10 {
		cu = N
		b7 = V
		cv = b6
		cw = EL
		cx = W
		cy = X
		cz = Y
		cA = Z
		goto s
	}
	g6 = N - 2
	q7 = int32(*(*uint8)(unsafe.Add(a, uint32(g6))))
	q8 = base.B2i32(q7 != 13)
	if q7 != 13 {
		cu = g6
		b7 = V
		cv = b6
		cw = q8
		cx = W
		cy = X
		cz = Y
		cA = Z
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = g6
	q9 = g6
	ra = b6
	rb = q8
	goto fw
fx:
	if b7 != 0 {
		a3 = d
		cb = cu
		a4 = b7
		bG = cv
		bH = cw
		bI = cx
		bJ = A
		bK = cy
		bL = cz
		bM = cA
		az = B
		goto e
	}
	E = d
	rL = cu
	rM = b7
	hr = cv
	dH = cw
	cc = cx
	cd = A
	ce = cy
	cH = cz
	bN = cA
	aa = B
	goto gi
fy:
	ev = at - 1
	*(*int32)(unsafe.Add(a, uint32(O)+40)) = ev
	EO = int32(*(*uint16)(unsafe.Add(a, uint32(O)+240)))
	EP = EO & 65471
	*(*uint16)(unsafe.Add(a, uint32(O)+240)) = uint16(EP)
	rc = *(*int32)(unsafe.Add(a, uint32(O)+36))
	rd = base.B2i32(uint32(ev) <= uint32(rc))
	if uint32(ev) <= uint32(rc) {
		ae = O
		dl = ev
		au = bl
		aU = bm
		dm = rd
		dn = at
		aV = bn
		b8 = bo
		aW = bp
		cB = bq
		af = br
		goto i
	}
	re = int32(*(*uint8)(unsafe.Add(a, uint32(ev))))
	EQ = base.B2i32(re != 10)
	if re != 10 {
		ae = O
		dl = EQ
		au = bl
		aU = bm
		dm = rd
		dn = at
		aV = bn
		b8 = bo
		aW = bp
		cB = bq
		af = br
		goto i
	}
	g7 = at - 2
	rf = int32(*(*uint8)(unsafe.Add(a, uint32(g7))))
	rg = base.B2i32(rf != 13)
	if rf != 13 {
		ae = O
		dl = g7
		au = bl
		aU = bm
		dm = rg
		dn = at
		aV = bn
		b8 = bo
		aW = bp
		cB = bq
		af = br
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(O)+40)) = g7
	rh = g7
	ri = rg
	goto fz
fA:
	rj = 0
	rk = *(*int32)(unsafe.Add(a, uint32(ae)+104))
	ES = *(*int32)(unsafe.Add(a, uint32(ae)+124))
	*(*uint8)(unsafe.Add(a, uint32(rk+ES))) = uint8(rj)
	ET = *(*int32)(unsafe.Add(a, uint32(ae)+104))
	do = base.B2i32(b8 != ET)
	dp = rk
	dq = rj
	goto fB
fC:
	rl = EU
	goto fD
fE:
	EV = m.G1
	if base.B2i32(EV == 0)|base.B2i32(aV == 33) != 0 {
		goto jy
	}
	k0 = ae
jz:
	EY = m.G1
	if EY == 0 {
		aA = k0
		aB = af
		goto b
	}
	cC = k0
	goto fF
jy:
	m.StepsLeft = c - 1
	EW = Fn924(m, ae)
	a = m.M
	c = m.StepsLeft
	EX = m.G1
	if EX == 1 {
		h = ae
		i = do
		j = au
		k = aU
		l = dp
		n = dq
		o = b8
		p = aW
		q = cB
		r = af
		s = 33
		goto a
	}
	k0 = EW
	goto jz
fG:
	g8 = 0
	if au != 0 {
		a3 = cC
		cb = do
		a4 = au
		bG = aU
		bH = dp
		bI = dq
		bJ = aV
		bK = g8
		bL = aW
		bM = g8
		az = af
		goto e
	}
	g9 = g8
	ha = g8
	goto fH
fI:
	m.StepsLeft = c - 1
	E1 = Fn925(m, cC, 3)
	a = m.M
	c = m.StepsLeft
	E2 = m.G1
	if E2 == 1 {
		h = cC
		i = do
		j = au
		k = aU
		l = dp
		n = dq
		o = g9
		p = aW
		q = ha
		r = af
		s = 34
		goto a
	}
	hb = E1
	goto fJ
fK:
	m.StepsLeft = c - 1
	E4 = Fn926(m, cC, 314, hb, 10, 0)
	a = m.M
	c = m.StepsLeft
	E5 = m.G1
	if E5 == 1 {
		h = cC
		i = hb
		j = au
		k = aU
		l = dp
		n = dq
		o = g9
		p = aW
		q = ha
		r = af
		s = 35
		goto a
	}
	k1 = E4
	goto fL
fM:
	ew = av - 1
	*(*int32)(unsafe.Add(a, uint32(P)+40)) = ew
	E8 = int32(*(*uint16)(unsafe.Add(a, uint32(P)+240)))
	E9 = E8 & 65471
	*(*uint16)(unsafe.Add(a, uint32(P)+240)) = uint16(E9)
	rm = *(*int32)(unsafe.Add(a, uint32(P)+36))
	rn = base.B2i32(uint32(ew) <= uint32(rm))
	if uint32(ew) <= uint32(rm) {
		ag = P
		dt = ew
		aw = bs
		aX = bt
		du = rn
		dv = av
		aY = bu
		b9 = bv
		aZ = bw
		cD = bx
		ah = by
		goto k
	}
	ro = int32(*(*uint8)(unsafe.Add(a, uint32(ew))))
	Fa = base.B2i32(ro != 10)
	if ro != 10 {
		ag = P
		dt = Fa
		aw = bs
		aX = bt
		du = rn
		dv = av
		aY = bu
		b9 = bv
		aZ = bw
		cD = bx
		ah = by
		goto k
	}
	hc = av - 2
	rp = int32(*(*uint8)(unsafe.Add(a, uint32(hc))))
	rq = base.B2i32(rp != 13)
	if rp != 13 {
		ag = P
		dt = hc
		aw = bs
		aX = bt
		du = rq
		dv = av
		aY = bu
		b9 = bv
		aZ = bw
		cD = bx
		ah = by
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(P)+40)) = hc
	rr = hc
	rs = rq
	goto fN
fO:
	rt = 0
	ru = *(*int32)(unsafe.Add(a, uint32(ag)+104))
	Fc = *(*int32)(unsafe.Add(a, uint32(ag)+124))
	*(*uint8)(unsafe.Add(a, uint32(ru+Fc))) = uint8(rt)
	Fd = *(*int32)(unsafe.Add(a, uint32(ag)+104))
	dw = base.B2i32(b9 != Fd)
	dx = ru
	dy = rt
	goto fP
fQ:
	rv = Fe
	goto fR
fS:
	Ff = m.G1
	if base.B2i32(Ff == 0)|base.B2i32(aY == 36) != 0 {
		goto jA
	}
	k2 = ag
jB:
	Fi = m.G1
	if Fi == 0 {
		aA = k2
		aB = ah
		goto b
	}
	cE = k2
	goto fT
jA:
	m.StepsLeft = c - 1
	Fg = Fn924(m, ag)
	a = m.M
	c = m.StepsLeft
	Fh = m.G1
	if Fh == 1 {
		h = ag
		i = dw
		j = aw
		k = aX
		l = dx
		n = dy
		o = b9
		p = aZ
		q = cD
		r = ah
		s = 36
		goto a
	}
	k2 = Fg
	goto jB
fU:
	hd = 0
	if aw != 0 {
		a3 = cE
		cb = dw
		a4 = aw
		bG = aX
		bH = dx
		bI = dy
		bJ = aY
		bK = hd
		bL = aZ
		bM = hd
		az = ah
		goto e
	}
	he = hd
	hf = hd
	goto fV
fW:
	m.StepsLeft = c - 1
	Fl = Fn925(m, cE, 3)
	a = m.M
	c = m.StepsLeft
	Fm = m.G1
	if Fm == 1 {
		h = cE
		i = dw
		j = aw
		k = aX
		l = dx
		n = dy
		o = he
		p = aZ
		q = hf
		r = ah
		s = 37
		goto a
	}
	hg = Fl
	goto fX
fY:
	m.StepsLeft = c - 1
	Fo = Fn926(m, cE, 314, hg, 2, 0)
	a = m.M
	c = m.StepsLeft
	Fp = m.G1
	if Fp == 1 {
		h = cE
		i = hg
		j = aw
		k = aX
		l = dx
		n = dy
		o = he
		p = aZ
		q = hf
		r = ah
		s = 38
		goto a
	}
	k3 = Fo
	goto fZ
f0:
	ex = ax - 1
	*(*int32)(unsafe.Add(a, uint32(Q)+40)) = ex
	Fs = int32(*(*uint16)(unsafe.Add(a, uint32(Q)+240)))
	Ft = Fs & 65471
	*(*uint16)(unsafe.Add(a, uint32(Q)+240)) = uint16(Ft)
	rw = *(*int32)(unsafe.Add(a, uint32(Q)+36))
	rx = base.B2i32(uint32(ex) <= uint32(rw))
	if uint32(ex) <= uint32(rw) {
		ai = Q
		dB = ex
		ay = bz
		a0 = bA
		dC = rx
		dD = ax
		a1 = bB
		ca = bC
		a2 = bD
		cF = bE
		aj = bF
		goto m
	}
	ry = int32(*(*uint8)(unsafe.Add(a, uint32(ex))))
	Fu = base.B2i32(ry != 10)
	if ry != 10 {
		ai = Q
		dB = Fu
		ay = bz
		a0 = bA
		dC = rx
		dD = ax
		a1 = bB
		ca = bC
		a2 = bD
		cF = bE
		aj = bF
		goto m
	}
	hh = ax - 2
	rz = int32(*(*uint8)(unsafe.Add(a, uint32(hh))))
	rA = base.B2i32(rz != 13)
	if rz != 13 {
		ai = Q
		dB = hh
		ay = bz
		a0 = bA
		dC = rA
		dD = ax
		a1 = bB
		ca = bC
		a2 = bD
		cF = bE
		aj = bF
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+40)) = hh
	rB = hh
	rC = rA
	goto f1
f2:
	rD = 0
	rE = *(*int32)(unsafe.Add(a, uint32(ai)+104))
	Fw = *(*int32)(unsafe.Add(a, uint32(ai)+124))
	*(*uint8)(unsafe.Add(a, uint32(rE+Fw))) = uint8(rD)
	Fx = *(*int32)(unsafe.Add(a, uint32(ai)+104))
	dE = base.B2i32(ca != Fx)
	dF = rE
	dG = rD
	goto f3
f4:
	rF = Fy
	goto f5
f6:
	Fz = m.G1
	if base.B2i32(Fz == 0)|base.B2i32(a1 == 39) != 0 {
		goto jC
	}
	k4 = ai
jD:
	FC = m.G1
	if FC == 0 {
		aA = k4
		aB = aj
		goto b
	}
	cG = k4
	goto f7
jC:
	m.StepsLeft = c - 1
	FA = Fn924(m, ai)
	a = m.M
	c = m.StepsLeft
	FB = m.G1
	if FB == 1 {
		h = ai
		i = dE
		j = ay
		k = a0
		l = dF
		n = dG
		o = ca
		p = a2
		q = cF
		r = aj
		s = 39
		goto a
	}
	k4 = FA
	goto jD
f8:
	hi = 0
	if ay != 0 {
		a3 = cG
		cb = dE
		a4 = ay
		bG = a0
		bH = dF
		bI = dG
		bJ = a1
		bK = hi
		bL = a2
		bM = hi
		az = aj
		goto e
	}
	hj = hi
	hk = hi
	goto f9
ga:
	m.StepsLeft = c - 1
	FF = Fn925(m, cG, 3)
	a = m.M
	c = m.StepsLeft
	FG = m.G1
	if FG == 1 {
		h = cG
		i = dE
		j = ay
		k = a0
		l = dF
		n = dG
		o = hj
		p = a2
		q = hk
		r = aj
		s = 40
		goto a
	}
	hl = FF
	goto gb
gc:
	m.StepsLeft = c - 1
	FI = Fn926(m, cG, 314, hl, 16, 0)
	a = m.M
	c = m.StepsLeft
	FJ = m.G1
	if FJ == 1 {
		h = cG
		i = hl
		j = ay
		k = a0
		l = dF
		n = dG
		o = hj
		p = a2
		q = hk
		r = aj
		s = 41
		goto a
	}
	k5 = FI
	goto gd
ge:
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = a4
	hm = az + 16
	goto gf
gg:
	k6 = 0
	FN = m.G1
	if FN == 2 {
		goto jE
	}
	ez = a3
	hn = 16830466
	eA = hm
	rG = k6
	k7 = k6
jF:
	FX = m.G1
	if FX == 2 {
		goto jG
	}
	ho = k6
jH:
	F4 = m.G1
	if F4 == 0 {
		goto jI
	}
	eB = rG
jJ:
	F6 = m.G1
	rH = 0
	if base.B2i32(F6 == rH)|base.B2i32(ho == rH) != 0 {
		goto jK
	}
	hp = hn
jL:
	F9 = m.G1
	if F9 == 0 {
		goto jM
	}
	eC = eA
	hq = k7
jN:
	Gc = m.G1
	if eC != 0 {
		goto jO
	}
	rI = 1
jP:
	if rI != 0 {
		goto jQ
	}
	la = eC
jR:
	Gh = m.G1
	if Gh == 0 {
		goto jS
	}
jT:
	Gi = m.G1
	if base.B2i32(Gi == 0)|base.B2i32(ho == 2) != 0 {
		goto jU
	}
jV:
	Gl = m.G1
	if Gl == 0 {
		goto jW
	}
aw:
	Gx = m.G1
	if Gx == 1 {
		h = a3
		i = hm
		j = a4
		k = bG
		l = bH
		n = bI
		o = bK
		p = bL
		q = bM
		r = az
		s = 42
		goto a
	}
	goto gh
jE:
	FO = m.G2
	FP = m.G2
	FQ = *(*int32)(unsafe.Add(a, uint32(FP)))
	*(*int32)(unsafe.Add(a, uint32(FO))) = FQ - 20
	FR = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(FR)))
	FS = *(*int32)(unsafe.Add(a, uint32(ey)))
	FT = *(*int32)(unsafe.Add(a, uint32(ey)+8))
	FU = *(*int32)(unsafe.Add(a, uint32(ey)+12))
	FV = *(*int32)(unsafe.Add(a, uint32(ey)+16))
	FW = *(*int32)(unsafe.Add(a, uint32(ey)+4))
	ez = FS
	hn = FW
	eA = FT
	rG = FU
	k7 = FV
	goto jF
D:
	Go = m.G2
	Gp = *(*int32)(unsafe.Add(a, uint32(Go)))
	*(*int32)(unsafe.Add(a, uint32(Gp))) = le
	Gq = m.G2
	Gr = m.G2
	Gs = *(*int32)(unsafe.Add(a, uint32(Gr)))
	*(*int32)(unsafe.Add(a, uint32(Gq))) = Gs + 4
	Gt = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(Gt)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = ez
	*(*int32)(unsafe.Add(a, uint32(eD)+4)) = lb
	*(*int32)(unsafe.Add(a, uint32(eD)+8)) = lc
	*(*int32)(unsafe.Add(a, uint32(eD)+12)) = eB
	*(*int32)(unsafe.Add(a, uint32(eD)+16)) = ld
	Gu = m.G2
	Gv = m.G2
	Gw = *(*int32)(unsafe.Add(a, uint32(Gv)))
	*(*int32)(unsafe.Add(a, uint32(Gu))) = Gw + 20
	goto aw
jG:
	FY = m.G2
	FZ = m.G2
	F0 = *(*int32)(unsafe.Add(a, uint32(FZ)))
	*(*int32)(unsafe.Add(a, uint32(FY))) = F0 - 4
	F1 = m.G2
	F2 = *(*int32)(unsafe.Add(a, uint32(F1)))
	F3 = *(*int32)(unsafe.Add(a, uint32(F2)))
	ho = F3
	goto jH
jI:
	F5 = m.G0
	k8 = F5 - 16
	m.G0 = k8
	*(*int32)(unsafe.Add(a, uint32(k8)+12)) = eA
	eB = k8
	goto jJ
jK:
	m.StepsLeft = c - 1
	F7 = Fn7442(m, hn, eA)
	a = m.M
	c = m.StepsLeft
	F8 = m.G1
	if F8 == 1 {
		lb = hn
		lc = eA
		ld = k7
		le = 0
		goto D
	}
	hp = F7
	goto jL
jM:
	Ga = *(*int32)(unsafe.Add(a, uint32(ez)+256))
	Gb = *(*int32)(unsafe.Add(a, _consts[1]))
	eC = Gb
	hq = Ga
	goto jN
jO:
	rI = Gc
	goto jP
jQ:
	Gd = m.G1
	if base.B2i32(Gd == 0)|base.B2i32(ho == 1) != 0 {
		goto jX
	}
	k9 = eC
jY:
	Gg = m.G1
	if Gg == 0 {
		goto jZ
	}
j0:
	la = k9
	goto jR
jX:
	m.StepsLeft = c - 1
	Ge = Fn7933(m, 16823963, 13)
	a = m.M
	c = m.StepsLeft
	rJ = 1
	Gf = m.G1
	if Gf == rJ {
		lb = hp
		lc = eC
		ld = hq
		le = rJ
		goto D
	}
	k9 = Ge
	goto jY
jZ:
	*(*int32)(unsafe.Add(a, _consts[1])) = k9
	goto j0
jS:
	*(*int32)(unsafe.Add(a, uint32(eB))) = hp
	goto jT
jU:
	rK = 1
	m.StepsLeft = c - 1
	Gj = Fn8619(m, hq, la, rK, eB)
	a = m.M
	c = m.StepsLeft
	Gk = m.G1
	if Gk == rK {
		lb = hp
		lc = la
		ld = hq
		le = 2
		goto D
	}
	goto jV
jW:
	Gm = int32(*(*uint16)(unsafe.Add(a, uint32(ez)+240)))
	Gn = Gm | 4096
	*(*uint16)(unsafe.Add(a, uint32(ez)+240)) = uint16(Gn)
	m.G0 = eB + 16
	goto aw
gj:
	rN = *(*int32)(unsafe.Add(a, uint32(E)+104))
	Gz = *(*int32)(unsafe.Add(a, uint32(E)+124))
	rO = 0
	*(*uint8)(unsafe.Add(a, uint32(rN+Gz))) = uint8(rO)
	hs = base.B2i32(cc == rO)
	lf = rN
	goto gk
gl:
	if hs != 0 {
		dK = E
		lt = hs
		lu = lf
		lv = hr
		lw = dH
		lx = cc
		ly = ce
		lz = cH
		goto gI
	}
	if ce != 0 {
		goto j1
	}
	rP = 3
j2:
	ht = 316
	hu = rP
	goto gm
j1:
	rP = 2
	goto j2
gn:
	m.StepsLeft = c - 1
	GC = Fn925(m, E, hu)
	a = m.M
	c = m.StepsLeft
	GD = m.G1
	if GD == 1 {
		h = E
		i = ht
		j = hu
		k = hr
		l = dH
		n = cc
		o = ce
		p = cH
		q = bN
		r = aa
		s = 43
		goto a
	}
	cf = GC
	goto gp
gq:
	hv = hu
	goto gr
gs:
	if hv != 0 {
		eJ = ht
		hF = hv
		hG = dH
		hH = cc
		hI = ce
		hJ = cH
		goto N
	}
	GG = 18889204
	rQ = 0
	*(*int32)(unsafe.Add(a, _consts[2])) = rQ
	GH = *(*int32)(unsafe.Add(a, uint32(E)+124))
	m.StepsLeft = c - 1
	Im = Fn8407(m, GH, rQ)
	a = m.M
	c = m.StepsLeft
	rR = 315
	rS = *(*int32)(unsafe.Add(a, _consts[2]))
	rT = base.B2i32(rS != 68)
	if rS != 68 {
		eJ = rR
		hF = rT
		hG = dH
		hH = cc
		hI = ce
		hJ = cH
		goto N
	}
	GI = *(*int32)(unsafe.Add(a, uint32(E)+256))
	eE = rR
	lg = rT
	dI = GI
	goto gt
gu:
	rU = 0
	GK = m.G1
	if GK == 2 {
		goto j3
	}
	hw = 16883904
	li = 21
	rV = rU
j4:
	GS = m.G1
	if GS == 2 {
		goto j5
	}
	rW = rU
j6:
	GZ = m.G1
	if GZ == 0 {
		goto j7
	}
	lj = rV
j8:
	G4 = m.G1
	rX = 0
	if base.B2i32(G4 == rX)|base.B2i32(rW == rX) != 0 {
		goto j9
	}
	rY = hw
ka:
	G7 = m.G1
	if G7 == 0 {
		goto kb
	}
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	Hh = m.G1
	if Hh == 1 {
		h = E
		i = eE
		j = lg
		k = cf
		l = dI
		n = cc
		o = ce
		p = cH
		q = bN
		r = aa
		s = 44
		goto a
	}
	eF = rZ
	goto gv
j3:
	GL = m.G2
	GM = m.G2
	GN = *(*int32)(unsafe.Add(a, uint32(GM)))
	*(*int32)(unsafe.Add(a, uint32(GL))) = GN - 12
	GO = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(GO)))
	GP = *(*int32)(unsafe.Add(a, uint32(lh)))
	GQ = *(*int32)(unsafe.Add(a, uint32(lh)+4))
	GR = *(*int32)(unsafe.Add(a, uint32(lh)+8))
	hw = GP
	li = GQ
	rV = GR
	goto j4
kc:
	G8 = m.G2
	G9 = *(*int32)(unsafe.Add(a, uint32(G8)))
	*(*int32)(unsafe.Add(a, uint32(G9))) = 0
	Ha = m.G2
	Hb = m.G2
	Hc = *(*int32)(unsafe.Add(a, uint32(Hb)))
	*(*int32)(unsafe.Add(a, uint32(Ha))) = Hc + 4
	Hd = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(Hd)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = hw
	*(*int32)(unsafe.Add(a, uint32(lk)+4)) = li
	*(*int32)(unsafe.Add(a, uint32(lk)+8)) = lj
	He = m.G2
	Hf = m.G2
	Hg = *(*int32)(unsafe.Add(a, uint32(Hf)))
	*(*int32)(unsafe.Add(a, uint32(He))) = Hg + 12
	rZ = 0
	goto ax
j5:
	GT = m.G2
	GU = m.G2
	GV = *(*int32)(unsafe.Add(a, uint32(GU)))
	*(*int32)(unsafe.Add(a, uint32(GT))) = GV - 4
	GW = m.G2
	GX = *(*int32)(unsafe.Add(a, uint32(GW)))
	GY = *(*int32)(unsafe.Add(a, uint32(GX)))
	rW = GY
	goto j6
j7:
	G3 = *(*int32)(unsafe.Add(a, _consts[3]))
	lj = G3
	goto j8
j9:
	m.StepsLeft = c - 1
	G5 = Fn7546(m, lj, hw, li, 2)
	a = m.M
	c = m.StepsLeft
	G6 = m.G1
	if G6 == 1 {
		goto kc
	}
	rY = G5
	goto ka
kb:
	rZ = rY
	goto ax
gw:
	bO = *(*int32)(unsafe.Add(a, uint32(E)+124))
	if bO&3 == 0 {
		dJ = bO
		goto w
	}
	Hj = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	if Hj == 0 {
		goto kd
	}
	hx = bO + 1
	if hx&3 == 0 {
		dJ = hx
		goto w
	}
	Hk = int32(*(*uint8)(unsafe.Add(a, uint32(hx))))
	if Hk == 0 {
		eG = hx
		goto x
	}
	hy = bO + 2
	if hy&3 == 0 {
		dJ = hy
		goto w
	}
	Hl = int32(*(*uint8)(unsafe.Add(a, uint32(hy))))
	if Hl == 0 {
		eG = hy
		goto x
	}
	r0 = 3
	hz = bO + r0
	if hz&r0 == 0 {
		dJ = hz
		goto w
	}
	Hm = int32(*(*uint8)(unsafe.Add(a, uint32(hz))))
	if Hm == 0 {
		eG = hz
		goto x
	}
	ll = bO + 4
	if ll&3 != 0 {
		eG = ll
		goto x
	}
	dJ = ll
w:
	r1 = dJ - 5
	r2 = dJ - 4
ke:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	r3 = 4
	r4 = r1 + r3
	lm = r2 + r3
	r5 = *(*int32)(unsafe.Add(a, uint32(lm)))
	r6 = -2139062144
	if (16843008-r5|r5)&r6 == r6 {
		r1 = r4
		r2 = lm
		goto ke
	}
	r7 = r4
	ln = lm
kf:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	r8 = 1
	r9 = r7 + r8
	Hn = int32(*(*uint8)(unsafe.Add(a, uint32(ln))))
	if Hn != 0 {
		r7 = r9
		ln = ln + r8
		goto kf
	}
	eG = r9
x:
	sa = eG - bO
kg:
	Ho = *(*int32)(unsafe.Add(a, uint32(E)+156))
	hA = bO
	eH = sa
	eI = Ho
	goto gx
kd:
	sa = 0
	goto kg
gy:
	sb = 0
	Hq = m.G1
	if Hq == 2 {
		goto kh
	}
	hC = hA
	lo = eH
	lp = eI
	sc = sb
ki:
	Hz = m.G1
	if Hz == 2 {
		goto kj
	}
	sd = sb
kk:
	HG = m.G1
	if HG == 0 {
		goto kl
	}
	lq = sc
km:
	HI = m.G1
	se = 0
	if base.B2i32(HI == se)|base.B2i32(sd == se) != 0 {
		goto kn
	}
	sf = hC
ko:
	HL = m.G1
	if HL == 0 {
		goto kp
	}
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	HV = m.G1
	if HV == 1 {
		h = E
		i = eE
		j = hA
		k = cf
		l = dI
		n = eF
		o = eH
		p = eI
		q = bN
		r = aa
		s = 45
		goto a
	}
	lr = sg
	goto gz
kh:
	Hr = m.G2
	Hs = m.G2
	Ht = *(*int32)(unsafe.Add(a, uint32(Hs)))
	*(*int32)(unsafe.Add(a, uint32(Hr))) = Ht - 16
	Hu = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(Hu)))
	Hv = *(*int32)(unsafe.Add(a, uint32(hB)))
	Hw = *(*int32)(unsafe.Add(a, uint32(hB)+4))
	Hx = *(*int32)(unsafe.Add(a, uint32(hB)+8))
	Hy = *(*int32)(unsafe.Add(a, uint32(hB)+12))
	hC = Hv
	lo = Hw
	lp = Hx
	sc = Hy
	goto ki
kq:
	HM = m.G2
	HN = *(*int32)(unsafe.Add(a, uint32(HM)))
	*(*int32)(unsafe.Add(a, uint32(HN))) = 0
	HO = m.G2
	HP = m.G2
	HQ = *(*int32)(unsafe.Add(a, uint32(HP)))
	*(*int32)(unsafe.Add(a, uint32(HO))) = HQ + 4
	HR = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(HR)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hC
	*(*int32)(unsafe.Add(a, uint32(hD)+4)) = lo
	*(*int32)(unsafe.Add(a, uint32(hD)+8)) = lp
	*(*int32)(unsafe.Add(a, uint32(hD)+12)) = lq
	HS = m.G2
	HT = m.G2
	HU = *(*int32)(unsafe.Add(a, uint32(HT)))
	*(*int32)(unsafe.Add(a, uint32(HS))) = HU + 16
	sg = 0
	goto ay
kj:
	HA = m.G2
	HB = m.G2
	HC = *(*int32)(unsafe.Add(a, uint32(HB)))
	*(*int32)(unsafe.Add(a, uint32(HA))) = HC - 4
	HD = m.G2
	HE = *(*int32)(unsafe.Add(a, uint32(HD)))
	HF = *(*int32)(unsafe.Add(a, uint32(HE)))
	sd = HF
	goto kk
kl:
	HH = *(*int32)(unsafe.Add(a, _consts[3]))
	lq = HH
	goto km
kn:
	m.StepsLeft = c - 1
	HJ = Fn7521(m, lq, hC, lo, lp)
	a = m.M
	c = m.StepsLeft
	HK = m.G1
	if HK == 1 {
		goto kq
	}
	sf = HJ
	goto ko
kp:
	sg = sf
	goto ay
gA:
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = lr
	*(*int32)(unsafe.Add(a, uint32(aa))) = eF
	HX = *(*int32)(unsafe.Add(a, _consts[4]))
	hE = HX
	goto gB
gC:
	m.StepsLeft = c - 1
	HZ = Fn8619(m, dI, hE, 2, aa)
	a = m.M
	c = m.StepsLeft
	H0 = m.G1
	if H0 == 1 {
		h = E
		i = eE
		j = hE
		k = cf
		l = dI
		n = eF
		o = eH
		p = eI
		q = bN
		r = aa
		s = 46
		goto a
	}
	goto gD
gE:
	*(*int32)(unsafe.Add(a, _consts[2])) = 0
	goto gF
gG:
	m.StepsLeft = c - 1
	H3 = Fn926(m, E, eJ, cf, 0, bN)
	a = m.M
	c = m.StepsLeft
	H4 = m.G1
	if H4 == 1 {
		h = E
		i = eJ
		j = hF
		k = cf
		l = hG
		n = hH
		o = hI
		p = hJ
		q = bN
		r = aa
		s = 47
		goto a
	}
	ls = H3
	goto gH
gJ:
	m.StepsLeft = c - 1
	H7 = Fn925(m, dK, 3)
	a = m.M
	c = m.StepsLeft
	H8 = m.G1
	if H8 == 1 {
		h = dK
		i = lt
		j = lu
		k = lv
		l = lw
		n = lx
		o = ly
		p = lz
		q = bN
		r = aa
		s = 48
		goto a
	}
	lA = H7
	goto gK
gL:
	m.StepsLeft = c - 1
	Ia = Fn926(m, dK, 314, lA, 10, 0)
	a = m.M
	c = m.StepsLeft
	Ib = m.G1
	if Ib == 1 {
		h = dK
		i = lA
		j = lu
		k = lv
		l = lw
		n = lx
		o = ly
		p = lz
		q = bN
		r = aa
		s = 49
		goto a
	}
	sh = Ia
	goto gM
gN:
	m.G0 = aB + 32
	m.StepsLeft = c
	return aA
}
func Fn2463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aa, pj, pk, pl, pm, pn, U, po, pp, pq, pr, ps, pt, pu, pv, pw int32
	var px, py, pz, pA, pB, pC, pD, pE, pF, pG, pH, pI, pJ, pK, pL, d int32
	var ab, T, S, eQ, g1, jb, bu, eR, a7, eS, at, bv, ai, co, eT, jc int32
	var jd, aj, a8, au, ak, J, K, pM, pN, pO, pP, pQ, pR, pS, h, pT int32
	var pU, eU, je, pV, pW, ay, Z, av, pX, jf, pY, pZ, eV, p0, jg, p1 int32
	var p2, jh, p3, e, p4, eW, ji, p5, jj, jk, p6, jl, p7, p8, g2, jm int32
	var jn, cp, dD, cq, aB, p9, jo, qa, qb, qc, g3, qd, g4, qe, qf, qg int32
	var jp, f, qh, jq, qi, eX, eY, qj, qk, ql, jr, eZ, b, e0, N, qm int32
	var qn, qo, aC, qp, qq, qr, g5, qs, js, jt, dE, g6, dF, e1, qt, ju int32
	var qu, g7, jv, qv, e2, jw, jx, jy, jz, e3, dG, g8, e4, qw, qx, qy int32
	var g9, qz, e5, ha, e6, a9, qA, dH, qB, jA, qC, qD, qE, hb, qF, jB int32
	var qG, hc, hd, qH, jC, jD, he, dI, dJ, e7, jE, qI, qJ, qK, dK, qL int32
	var qM, qN, jF, jG, jH, hf, jI, jJ, jK, ba, e8, P, bw, cr, qO, qP int32
	var jL, qQ, bb, dL, qR, jM, jN, qS, qT, e9, fa, ad, al, am, qU, qV int32
	var qW, an, qX, fb, qY, jO, qZ, jP, jQ, q0, jR, jS, q1, dM, cs, ct int32
	var q2, jT, q3, q4, q5, hg, q6, jU, q7, jV, jW, cu, jX, jY, jZ, hh int32
	var fc, fd, W, q8, q9, fe, ra, j0, bx, by, j1, j2, hi, ff, aM, fg int32
	var rb, j3, rc, fh, fi, rd, re, rf, a0, rg, rh, fj, j4, hj, j5, j6 int32
	var aN, ri, j7, j8, a1, dN, fk, rj, rk, j9, fl, cv, rl, rm, cw, rn int32
	var a2, ro, bz, fm, ka, rp, rq, kb, dO, dP, kc, rr, cx, dQ, dR, dS int32
	var rs, kd, rt, ru, rv, hk, rw, ke, rx, kf, cy, hl, hm, hn, ho, ry int32
	var aO, aP, aD, aw, rz, fn, rA, dT, rB, kg, kh, hp, hq, fo, ki, dU int32
	var rC, kj, rD, kk, dV, rE, rF, rG, kl, rH, fp, km, rI, dW, kn, ko int32
	var rJ, dX, rK, rL, rM, kp, rN, fq, rO, kq, kr, ks, kt, ku, hr, hs int32
	var rP, kv, rQ, kw, kx, ky, kz, kA, ht, fr, fs, rR, ft, kB, kC, kD int32
	var kE, kF, hu, dY, bc, bd, be, bf, bg, rS, fu, rT, kG, rU, dZ, cz int32
	var rV, kH, rW, rX, rY, hv, rZ, kI, r0, kJ, kK, cA, kL, kM, kN, kO int32
	var kP, kQ, fv, r1, kR, r2, d0, cB, r3, kS, r4, kT, r5, r6, hw, r7 int32
	var kU, r8, kV, kW, d1, kX, kY, kZ, k0, hx, bA, hy, hz, r9, k1, hA int32
	var sa, k2, d2, fw, cC, bh, sb, k3, sc, sd, se, sf, sg, k4, k5, k6 int32
	var k7, k8, d3, sh, si, cD, sj, sk, k9, aE, aF, aG, hB, cE, la, aQ int32
	var Q, aR, aH, az, aS, aI, aJ, aK, sl, fx, sm, cF, sn, lb, so, hC int32
	var sp, lc, hD, sq, ld, le, d4, bB, sr, hE, ss, st, su, sv, sw, cG int32
	var sx, sy, sz, sA, sB, sC, bC, fy, fz, fA, fB, hF, sD, sE, sF, sG int32
	var sH, sI, sJ, lf, sK, sL, lg, sM, d5, lh, li, sN, lj, sO, sP, hG int32
	var sQ, hH, sR, sS, bD, hI, sT, sU, sV, sW, sX, sY, cH, sZ, s0, s1 int32
	var hJ, s2, hK, s3, hL, s4, s5, hM, s6, fC, fD, hN, s7, s8, s9, lk int32
	var ta, ll, lm, hO, hP, hQ, tb, ln, lo, lp, aT, tc, cI, hR, lq, lr int32
	var ls, hS, lt, lu, hT, lv, lw, d6, td, lx, ly, hU, d7, lz, te, tf int32
	var hV, tg, hW, lA, lB, lC, hX, lD, th, hY, lE, fE, hZ, lF, lG, ti int32
	var lH, lI, h0, lJ, lK, lL, tj, h1, lM, tk, lN, lO, lP, fF, fG, fH int32
	var cJ, tl, lQ, lR, d8, lS, cK, fI, lT, lU, tm, tn, lV, to, fJ, d9 int32
	var cL, tp, lW, tq, tr, ts, h2, tt, fK, tu, lX, cM, lY, lZ, l4, h3 int32
	var h4, tv, l5, l6, l7, h5, l8, l9, ma, ae, g, ao, bi, bj, bE, O int32
	var bk, R, bF, bl, L, bm, Y, bG, aL, tw, tx, h6, mb, mc, fL, bH int32
	var af, ty, md, me, mf, bI, mg, mh, mi, tz, aU, ea, tA, mj, mk, h7 int32
	var tB, fM, tC, tD, tE, tF, ml, tG, tH, fN, fO, h8, mm, mn, mo, eb int32
	var mp, aV, mq, mr, aW, tI, ms, ec, fP, tJ, tK, mt, mu, ed, ee, tL int32
	var tM, tN, ef, a3, tO, cN, fQ, mv, tP, tQ, mw, eg, mx, tR, tS, cO int32
	var eh, ei, fR, tT, my, tU, tV, tW, h9, tX, ia, tY, mz, cP, mA, mB int32
	var mC, aX, bn, aY, aZ, tZ, fS, mD, ib, ic, id, ie, t0, t1, fT, cQ int32
	var ig, ap, aA, aq, t2, fU, t3, t4, mE, t5, cR, ej, bo, t6, mF, t7 int32
	var t8, t9, ih, ua, mG, ub, mH, mI, cS, mJ, mK, mL, fV, fW, mM, uc int32
	var mN, ud, ek, fX, ue, mO, uf, ii, ug, uh, ij, ui, el, uj, mP, mQ int32
	var em, uk, fY, cT, cU, en, cV, ul, um, fZ, un, uo, mR, mS, up, ik int32
	var mT, f0, mU, il, im, f1, uq, mV, ur, us, ut, uu, uv, bJ, uw, ux int32
	var uy, uz, uA, uB, uC, bK, f2, f3, f4, f5, f6, in, uD, uE, uF, uG int32
	var uH, uI, uJ, mW, uK, uL, mX, uM, eo, mY, mZ, uN, m0, uO, uP, io int32
	var uQ, ip, uR, uS, bL, uT, uU, uV, uW, uX, uY, uZ, u0, bM, u1, u2 int32
	var u3, iq, u4, m1, ir, ep, eq, u5, u6, f7, u7, m2, u8, u9, va, vb int32
	var vc, bN, vd, ve, vf, vg, vh, vi, vj, bO, f8, f9, ga, gb, gc, is int32
	var vk, vl, vm, vn, vo, vp, vq, m3, vr, vs, m4, vt, er, m5, m6, vu int32
	var m7, vv, vw, it, vx, iu, vy, vz, bP, vA, vB, vC, vD, vE, vF, vG int32
	var vH, bQ, vI, vJ, vK, iv, vL, iw, vM, ix, iy, iz, vN, vO, gd, vP int32
	var iA, vQ, vR, vS, vT, vU, bR, vV, vW, vX, vY, vZ, v0, v1, bS, ge int32
	var gf, gg, gh, gi, iB, v2, v3, v4, v5, v6, v7, v8, m8, v9, wa, m9 int32
	var wb, es, na, nb, wc, nc, wd, we, iC, wf, iD, wg, wh, bT, wi, wj int32
	var wk, wl, wm, wn, wo, wp, bU, wq, wr, ws, iE, wt, nd, ar, ag, gj int32
	var et, iF, X, ah, wu, gk, wv, gl, ww, ne, wx, cW, cX, eu, wy, nf int32
	var wz, wA, wB, iG, wC, ng, wD, nh, cY, ni, nj, nk, ev, bV, ew, wE int32
	var nl, wF, cZ, ex, wG, nm, wH, nn, wI, wJ, iH, wK, no, wL, np, nq int32
	var ey, nr, ns, nt, nu, gm, gn, iI, wM, gp, wN, iJ, wO, nv, c0, c1 int32
	var ez, gq, wP, nw, wQ, wR, wS, wT, wU, nx, ny, nz, nA, iK, bW, iL int32
	var c2, wV, wW, wX, bp, gr, bX, wY, wZ, eA, w0, gs, w1, w2, w3, iM int32
	var w4, eB, nB, w5, iN, nC, nD, c3, iO, c4, gt, w6, w7, eC, nE, w8 int32
	var w9, xa, iP, xb, gu, xc, nF, nG, c5, nH, nI, nJ, nK, gv, gw, nL int32
	var gx, xd, nM, nN, nO, gy, nP, nQ, nR, nS, gz, gA, gB, bq, a4, br int32
	var xe, nT, nU, bs, nV, a5, nW, nX, bY, nY, a6, gC, xf, nZ, xg, n0 int32
	var n1, xh, n2, gD, xi, n3, eD, xj, n4, xk, xl, xm, xn, n5, xo, xp int32
	var gE, gF, xq, ax, bt, gG, iQ, xr, xs, xt, xu, gH, n6, n7, xv, iR int32
	var n8, iS, gI, xw, xx, xy, gJ, xz, n9, eE, c6, xA, xB, xC, oa, c7 int32
	var ob, xD, oc, xE, xF, gK, bZ, eF, xG, od, xH, xI, xJ, iT, xK, gL int32
	var xL, oe, c8, of, og, oh, gM, xM, xN, gN, xO, xP, xQ, xR, xS, eG int32
	var xT, oi, oj, gO, gP, ok, ol, iU, om, on, oo, op, oq, or, gQ, c9 int32
	var da, db, dc, b0, dd, b1, de, b2, df, xU, os, xV, eH, dg, xW, ot int32
	var xX, ou, xY, xZ, iV, x0, ov, x1, ow, eI, ox, oy, oz, oA, iW, x2 int32
	var gR, x3, iX, x4, x5, eJ, eK, eL, x6, oB, x7, x8, x9, ya, yb, yc int32
	var oC, oD, oE, oF, oG, b3, yd, ye, eM, b4, yf, oH, yg, yh, yi, iY int32
	var yj, oI, yk, oJ, dh, oK, oL, oM, oN, oO, yl, oP, ym, eN, di, yn int32
	var oQ, yo, oR, yp, yq, iZ, yr, oS, ys, oT, eO, oU, oV, oW, i0, i1 int32
	var i2, yt, oX, yu, oY, oZ, o0, i3, o1, o2, o3, dj, dk, dl, dm, dn int32
	var do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, yv, yw int32
	var o4, o5, b5, b6, ac, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch int32
	var ci, cj, ck, cl, cm, yx, gS, yy, dC, yz, yA, yB, yC, yD, yE, o6 int32
	var o7, gT, yF, yG, yH, i4, yI, yJ, gU, yK, yL, gV, yM, yN, yO, i5 int32
	var yP, yQ, yR, yS, yT, o8, o9, pa, i6, yU, yV, gW, yW, yX, cn, eP int32
	var yY, pb, gX, as, yZ, y0, y1, y2, y3, y4, pc, pd, i7, y5, y6, y7 int32
	var i8, y8, y9, gY, za, zb, gZ, zc, zd, ze, i9, zf, zg, zh, zi, zj int32
	var pe, pf, pg, ph, zk, zl, ja, zm, zn, zo, j, k, l, n, o, p int32
	var q, r, s, t, u, v, w, x, y, z, A, B, C, D, E, F int32
	var G, H, zp, zq, zr, zs, zt, zu, V, zv, zw, zx int32
	var zy, g0, i, pi, I int64
	_, _, _, _, _ = xP, yQ, yS, zg, zi
	aa = 0
	pj = m.G1
	if pj == 2 {
		goto K
	}
	d = l0
	ab = l1
	T = l2
	S = l3
	eQ = aa
	g1 = aa
	jb = aa
	bu = aa
	eR = aa
	a7 = aa
	eS = aa
	at = aa
	bv = aa
	ai = aa
	co = aa
	eT = aa
	jc = aa
	jd = aa
	aj = aa
	a8 = aa
	au = aa
	ak = aa
	J = aa
	K = aa
	g0 = 0
L:
	pM = m.G1
	if pM == 2 {
		goto M
	}
	h = aa
N:
	pT = m.G1
	if pT == 0 {
		goto O
	}
	ay = jb
	Z = jc
	av = jd
P:
	pX = m.G1
	jf = 0
	if base.B2i32(pX == jf)|base.B2i32(h == jf) != 0 {
		goto Q
	}
	eV = g1
R:
	p0 = m.G1
	if eV != 0 {
		goto S
	}
	jg = 1
T:
	if jg == 0 {
		goto d
	}
	p1 = m.G1
	if base.B2i32(p1 == 0)|base.B2i32(h == 1) != 0 {
		goto U
	}
	e = eT
V:
	p4 = m.G1
	if p4 == 0 {
		goto W
	}
	cp = eQ
	dD = eV
	cq = eR
	aB = eS
	i = g0
X:
	p9 = m.G1
	if cq != 0 {
		goto Y
	}
	jo = 1
Z:
	if jo != 0 {
		goto aa
	}
	g4 = co
ab:
	qe = m.G1
	if base.B2i32(qe == 0)|base.B2i32(h == 3) != 0 {
		goto ac
	}
	jp = g4
ad:
	f = jp
ae:
	qh = m.G1
	if qh == 0 {
		goto af
	}
	eX = cp
	eY = dD
ag:
	qj = m.G1
	if qj == 0 {
		goto ah
	}
	eZ = eY
	b = bu
	e0 = cq
	N = bv
ai:
	qm = m.G1
	if base.B2i32(qm == 0)|base.B2i32(h == 4) != 0 {
		goto aj
	}
	aC = a8
ak:
	qp = m.G1
	if qp == 0 {
		goto al
	}
	dE = eX
	g6 = eZ
	dF = e0
	e1 = a7
am:
	qt = m.G1
	if qt == 0 {
		goto an
	}
	e3 = dE
	dG = g6
	g8 = dF
	e4 = e1
ao:
	qw = m.G1
	if base.B2i32(qw == 0)|base.B2i32(h == 5) != 0 {
		goto ap
	}
	g9 = g8
aq:
	qz = m.G1
	if qz == 0 {
		ba = e3
		e8 = dG
		P = g9
		bw = e4
		cr = at
		goto j
	}
	e5 = e3
	ha = dG
	e6 = g9
	a9 = e4
ar:
	qA = m.G1
	if qA == 0 {
		goto as
	}
	dH = ha
at:
	qB = m.G1
	if dH != 0 {
		goto au
	}
	jA = 1
av:
	if jA != 0 {
		goto aw
	}
	jB = e6
ax:
	qG = m.G1
	if qG == 0 {
		goto ay
	}
	jC = e5
	jD = dH
	he = jB
az:
	dI = jC
	dJ = jD
	e7 = a9
	jE = at
aA:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	qI = m.G1
	if qI == 0 {
		goto aB
	}
	dK = jE
aC:
	qL = m.G1
	if base.B2i32(qL == 0)|base.B2i32(h == 7) != 0 {
		goto aD
	}
aE:
	qN = m.G1
	if qN == 0 {
		goto aF
	}
	jI = dI
	jJ = dJ
	jK = e7
aG:
	ba = jI
	e8 = jJ
	P = he
	bw = jK
	cr = dK
j:
	qO = m.G1
	if qO == 0 {
		goto aH
	}
	bb = e8
	dL = ay
aI:
	qR = m.G1
	if qR == 0 {
		goto aJ
	}
	e9 = ab
	fa = dL
	ad = aB
	al = cr
	am = au
aK:
	qU = m.G1
	if base.B2i32(qU == 0)|base.B2i32(h == 8) != 0 {
		goto aL
	}
	an = bw
aM:
	qX = m.G1
	if qX != 0 {
		goto aN
	}
	fb = base.B2i32(T == S)
aO:
	qY = m.G1
	if qY == 0 {
		goto aP
	}
	dM = fb
	cs = ba
	ct = fa
aQ:
	q2 = m.G1
	if dM != 0 {
		goto aR
	}
	jT = 1
aS:
	if jT != 0 {
		goto aT
	}
	jU = dM
aU:
	q7 = m.G1
	if q7 == 0 {
		goto aV
	}
	jX = jU
	jY = cs
	jZ = bb
aW:
	hh = jX
	fc = jY
	fd = jZ
	W = ct
t:
	q8 = m.G1
	if q8 == 0 {
		goto aX
	}
	fe = hh
aY:
	ra = m.G1
	if ra == 0 {
		goto aZ
	}
	j0 = Z
	bx = aj
	by = aC
a0:
	j1 = fe
	j2 = fc
	hi = fd
	ff = ai
	aM = j0
	fg = ak
a1:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	rb = m.G1
	if rb == 0 {
		goto a2
	}
	fh = j1
	fi = j2
a3:
	rd = m.G1
	if base.B2i32(rd == 0)|base.B2i32(h == 10) != 0 {
		goto a4
	}
	a0 = fh
a5:
	rg = m.G1
	rh = m.G1
	if rh != 0 {
		goto a6
	}
	fj = base.B2i32(W == 0)
a7:
	if fj != 0 {
		goto a8
	}
	j4 = 1
a9:
	if j4 == 0 {
		aO = fi
		aP = fj
		aD = ff
		aw = fg
		goto b
	}
	hj = fi
	j5 = fj
	j6 = ff
	aN = fg
ba:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ri = m.G1
	if ri == 0 {
		goto bb
	}
	a1 = hj
	dN = j5
	fk = j6
bc:
	rj = m.G1
	if rj == 0 {
		goto bd
	}
	cx = a1
	dQ = dN
	dR = fk
	dS = aN
be:
	rs = m.G1
	if dQ != 0 {
		goto bf
	}
	kd = 1
bg:
	if kd != 0 {
		goto bh
	}
	ke = dQ
bi:
	rx = m.G1
	if rx == 0 {
		goto bj
	}
	hl = cx
	hm = ke
	hn = dR
	ho = dS
bk:
	ry = m.G1
	if ry == 0 {
		goto bl
	}
	aO = hl
	aP = hm
	aD = hn
	aw = ho
b:
	rz = m.G1
	if rz == 0 {
		goto bm
	}
	fo = aO
	ki = aP
	dU = aD
bn:
	rC = m.G1
	if rC == 0 {
		goto bo
	}
	dV = ki
bp:
	rE = m.G1
	if base.B2i32(rE == 0)|base.B2i32(h == 12) != 0 {
		goto bq
	}
	kl = a0
br:
	rH = m.G1
	if rH == 0 {
		goto bs
	}
	dW = kl
	kn = dV
bt:
	if dW == P {
		goto bu
	}
	ko = 53
bv:
	rJ = m.G1
	if rJ != 0 {
		goto bw
	}
	dX = ko
bx:
	rK = m.G1
	if base.B2i32(rK == 0)|base.B2i32(h == 13) != 0 {
		goto by
	}
	kp = dW
bz:
	rN = m.G1
	if rN != 0 {
		goto bA
	}
	fq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	rO = base.B2i32(fq <= 0)
	if fq <= 0 {
		ht = rO
		fr = fq
		fs = dX
		goto u
	}
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	kr = kq
	ks = fq
	kt = kq | 16
bB:
	ku = kr
	hr = ks
	hs = kt
bC:
	rP = m.G1
	if rP == 0 {
		goto bD
	}
	ky = ku
	kz = hr
	kA = hs
bE:
	ht = ky
	fr = kz
	fs = kA
u:
	rR = m.G1
	if rR == 0 {
		goto bF
	}
	kD = ht
	kE = aM
bG:
	kF = kD
	hu = fr
	dY = fs
	bc = dU
	bd = kE
	be = bx
	bf = by
	bg = aw
bH:
	rS = m.G1
	if rS != 0 {
		goto bI
	}
	fu = base.B2i32(W == 0)
bJ:
	rT = m.G1
	if rT == 0 {
		goto bK
	}
	dZ = fu
	cz = hu
bL:
	rV = m.G1
	if dZ != 0 {
		goto bM
	}
	kH = 1
bN:
	if kH != 0 {
		goto bO
	}
	kI = dZ
bP:
	r0 = m.G1
	if r0 == 0 {
		goto bQ
	}
	kM = kI
	kN = cz
	kO = dY
bR:
	kP = kM
	kQ = kN
	fv = kO
bS:
	r1 = m.G1
	if r1 == 0 {
		goto bT
	}
	d0 = kP
	cB = kQ
bU:
	r3 = m.G1
	if d0 != 0 {
		goto bV
	}
	kS = 1
bW:
	if kS != 0 {
		goto bX
	}
	kU = d0
bY:
	r8 = m.G1
	if r8 == 0 {
		goto bZ
	}
	kY = kU
	kZ = S
	k0 = cB
b0:
	hx = kY
	bA = kZ
	hy = k0
	hz = fv
v:
	r9 = m.G1
	if r9 == 0 {
		goto b1
	}
	d2 = hx
	fw = T
	cC = hy
	bh = hz
b2:
	sb = m.G1
	if d2 != 0 {
		goto b3
	}
	k3 = 1
b4:
	if k3 != 0 {
		goto b5
	}
b6:
	sf = m.G1
	if sf == 0 {
		goto b7
	}
	k6 = d2
	k7 = fw
b8:
	k8 = k6
	d3 = k7
b9:
	sh = m.G1
	if sh == 0 {
		goto ca
	}
	aE = k8
	aF = d3
	aG = bA
	hB = cC
	cE = bh
	la = W
	aQ = an
	Q = ad
	aR = al
	aH = bc
	az = bd
	aS = be
	aI = bf
	aJ = am
	aK = bg
cb:
	sl = m.G1
	if sl != 0 {
		goto cc
	}
	fx = base.B2i32(Q != 1)
cd:
	sm = m.G1
	if sm == 0 {
		goto ce
	}
	d4 = hB
	bB = fx
cf:
	sr = m.G1
	if base.B2i32(sr == 0)|base.B2i32(h == 17) != 0 {
		goto cg
	}
	hK = cE
ch:
	s3 = m.G1
	if base.B2i32(s3 == 0)|base.B2i32(h == 18) != 0 {
		goto ci
	}
	hM = hK
cj:
	s6 = m.G1
	if s6 == 0 {
		lo = d4
		lp = hM
		aT = bB
		goto ck
	}
	fC = d4
	fD = hM
	hN = bB
cl:
	s7 = m.G1
	if base.B2i32(s7 == 0)|base.B2i32(h == 19) != 0 {
		goto cm
	}
	lk = hN
cn:
	ta = m.G1
	if ta == 0 {
		goto co
	}
	lm = lk
cp:
	hO = fC
	hP = fD
	hQ = lm
w:
	tb = m.G1
	if tb != 0 {
		goto cq
	}
	ln = P
cr:
	lo = hO
	lp = hP
	aT = ln
ck:
	tc = m.G1
	if tc == 0 {
		goto cs
	}
	hU = lo
	d7 = lp
	lz = aT
ct:
	te = m.G1
	if te == 0 {
		goto cu
	}
	lB = hU
	lC = d7
	hX = lz
	lD = P
cv:
	th = m.G1
	if th == 0 {
		goto cw
	}
	fE = lB
	hZ = lC
	lF = hX
	lG = lD
cx:
	ti = m.G1
	if ti == 0 {
		goto cy
	}
	h0 = fE
	lJ = hZ
	lK = lF
	lL = lG
cz:
	tj = m.G1
	if tj == 0 {
		goto cA
	}
	lN = h0
	lO = lJ
	lP = lL
cB:
	fF = lN
	fG = lO
	fH = lK
	cJ = lP
k:
	tl = m.G1
	if tl == 0 {
		goto cC
	}
	lQ = fF
	lR = aQ
cD:
	d8 = lQ
	lS = fG
	cK = fH
	fI = lR
	lT = aR
	lU = aS
cE:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	tm = m.G1
	if tm == 0 {
		goto cF
	}
	fJ = lS
	d9 = lT
	cL = lU
cG:
	tp = m.G1
	if d9 != 0 {
		goto cH
	}
	lW = 1
cI:
	if lW != 0 {
		goto cJ
	}
	fK = fJ
cK:
	tu = m.G1
	if tu == 0 {
		goto cL
	}
	lZ = fK
	l4 = d9
cM:
	h3 = lZ
	h4 = l4
cN:
	tv = m.G1
	if tv == 0 {
		goto cO
	}
	l8 = d8
	l9 = cK
	ma = fI
cP:
	ae = aE
	g = aF
	ao = aG
	bi = l8
	bj = h3
	bE = l9
	O = cJ
	bk = ma
	R = Q
	bF = h4
	bl = aH
	L = az
	bm = cL
	Y = aI
	bG = aJ
	aL = aK
e:
	tw = m.G1
	if tw == 0 {
		goto cQ
	}
	fL = bE
	bH = bF
	af = bG
cR:
	ty = m.G1
	if ty == 0 {
		goto cS
	}
	md = fL
cT:
	me = bi
	mf = bj
	bI = md
	mg = bk
	mh = bl
	mi = bm
cU:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	tz = m.G1
	if tz == 0 {
		goto cV
	}
	mm = me
	mn = mf
	mo = mg
	eb = mh
	mp = mi
cW:
	aV = mm
	mq = mn
	mr = mo
	aW = mp
cX:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	tI = m.G1
	if tI == 0 {
		goto cY
	}
	ec = mq
	fP = mr
cZ:
	tJ = m.G1
	if tJ == 0 {
		goto c0
	}
	ed = ec
	ee = fP
c1:
	tL = m.G1
	if tL == 0 {
		goto c2
	}
	cO = aV
	eh = ed
	ei = ee
	fR = aW
c3:
	tT = m.G1
	if ei != 0 {
		goto c4
	}
	my = 1
c5:
	if my != 0 {
		goto c6
	}
	ia = eh
c7:
	tY = m.G1
	if tY == 0 {
		goto c8
	}
	mB = cO
	mC = ei
c9:
	aX = mB
	bn = ia
	aY = mC
	aZ = fR
c:
	tZ = m.G1
	if tZ == 0 {
		goto da
	}
	ib = aX
	ic = bn
	id = aY
	ie = aZ
db:
	t0 = m.G1
	if t0 == 0 {
		goto dc
	}
	fT = ib
	cQ = ic
	ig = bI
	ap = id
	aA = eb
	aq = ie
x:
	t2 = m.G1
	if t2 != 0 {
		goto dd
	}
	fU = base.B2i32(Y != 1)
de:
	t3 = m.G1
	if t3 == 0 {
		goto df
	}
	cR = fT
	ej = fU
	bo = bH
dg:
	t6 = m.G1
	if ej != 0 {
		goto dh
	}
	mF = 1
di:
	if mF != 0 {
		goto dj
	}
	mG = ej
dk:
	ub = m.G1
	if ub == 0 {
		goto dl
	}
	mJ = cR
	mK = cQ
	mL = mG
dm:
	fV = mJ
	fW = mK
	mM = mL
dn:
	uc = m.G1
	if uc == 0 {
		goto do
	}
	ek = mM
	fX = aL
dp:
	ue = m.G1
	if ek != 0 {
		goto dq
	}
	mO = 1
dr:
	if mO != 0 {
		goto ds
	}
	el = fX
dt:
	uj = m.G1
	if uj == 0 {
		goto du
	}
	fY = fV
	cT = fW
	cU = ek
	en = bo
	cV = el
dv:
	ul = m.G1
	if ul == 0 {
		goto dw
	}
	fZ = ao
dx:
	un = m.G1
	if un == 0 {
		goto dy
	}
	il = ae
	im = fZ
	f1 = fY
dz:
	uq = m.G1
	if base.B2i32(uq == 0)|base.B2i32(h == 24) != 0 {
		goto dA
	}
	m1 = il
dB:
	ir = m1
	ep = im
	eq = f1
y:
	u5 = m.G1
	if u5 == 0 {
		goto dC
	}
	f7 = ir
dD:
	u7 = m.G1
	if base.B2i32(u7 == 0)|base.B2i32(h == 25) != 0 {
		goto dE
	}
	iw = f7
dF:
	vM = m.G1
	if vM == 0 {
		dj = iw
		dk = g
		dl = ep
		dm = eq
		dn = cT
		do = cU
		dp = O
		dq = ap
		dr = R
		ds = en
		dt = N
		du = aA
		dv = L
		dw = aq
		dx = Y
		dy = af
		dz = cV
		dA = J
		dB = K
		goto f
	}
	ix = iw
	iy = ep
	iz = eq
dG:
	vN = m.G1
	if vN == 0 {
		goto dH
	}
	gd = en
dI:
	vP = m.G1
	if base.B2i32(vP == 0)|base.B2i32(h == 26) != 0 {
		goto dJ
	}
	nd = cV
dK:
	ar = ix
	ag = iy
	gj = iz
	et = cT
	iF = cU
	X = gd
	ah = nd
z:
	wu = m.G1
	if wu != 0 {
		goto dL
	}
	gk = base.B2i32(R != 1)
dM:
	wv = m.G1
	if wv == 0 {
		goto dN
	}
	cW = gj
	cX = et
	eu = gk
dO:
	wy = m.G1
	if eu != 0 {
		goto dP
	}
	nf = 1
dQ:
	if nf != 0 {
		goto dR
	}
	ng = eu
dS:
	wD = m.G1
	if wD == 0 {
		goto dT
	}
	nj = cX
	nk = ng
dU:
	ev = cW
	bV = nj
	ew = nk
l:
	wE = m.G1
	if wE == 0 {
		goto dV
	}
	cZ = ev
	ex = ew
dW:
	wG = m.G1
	if ex != 0 {
		goto dX
	}
	nm = 1
dY:
	if nm != 0 {
		goto dZ
	}
	no = ex
d0:
	wL = m.G1
	if wL == 0 {
		goto d1
	}
	ns = cZ
	nt = bV
	nu = no
d2:
	gm = ns
	gn = nt
	iI = nu
A:
	wM = m.G1
	if wM != 0 {
		goto d3
	}
	gp = base.B2i32(af == 0)
d4:
	wN = m.G1
	if wN == 0 {
		goto d5
	}
	c0 = gm
	c1 = gn
	ez = gp
	gq = N
d6:
	wP = m.G1
	if ez != 0 {
		goto d7
	}
	nw = 1
d8:
	if nw != 0 {
		goto d9
	}
ea:
	wT = m.G1
	if wT == 0 {
		goto eb
	}
	nz = c1
	nA = ez
ec:
	iK = c0
	bW = nz
	iL = nA
	c2 = gq
B:
	wV = m.G1
	if wV == 0 {
		goto ed
	}
	bp = iK
	gr = iL
	bX = aA
ee:
	wY = m.G1
	if wY == 0 {
		goto ef
	}
	eA = gr
eg:
	w0 = m.G1
	if w0 == 0 {
		goto eh
	}
	gs = J
ei:
	w1 = m.G1
	if base.B2i32(w1 == 0)|base.B2i32(h == 30) != 0 {
		goto ej
	}
	iM = bX
ek:
	w4 = m.G1
	if w4 == 0 {
		goto el
	}
	eB = iM
	nB = gs
em:
	w5 = m.G1
	if w5 == 0 {
		goto en
	}
	iO = eA
	c4 = eB
	gt = nB
C:
	w6 = m.G1
	w7 = m.G1
	if w7 != 0 {
		goto eo
	}
	eC = base.B2i32(c4 < bp)
ep:
	if eC != 0 {
		goto eq
	}
	nE = 1
er:
	if nE != 0 {
		goto es
	}
	gu = c4
et:
	xc = m.G1
	if xc == 0 {
		goto eu
	}
	nI = bp
	nJ = bW
	nK = eC
ev:
	gv = nI
	gw = nJ
	nL = nK
	gx = gu
ew:
	xd = m.G1
	if xd == 0 {
		goto ex
	}
	nQ = nL
	nR = Y
	nS = gt
ey:
	gz = gv
	gA = gw
	gB = nQ
	bq = gx
	a4 = nR
	br = nS
m:
	xe = m.G1
	if xe == 0 {
		goto ez
	}
	nT = gA
	nU = aq
	bs = af
eA:
	nV = gz
	a5 = nT
	nW = gB
	nX = ap
	bY = R
	nY = c2
	a6 = nU
	gC = K
eB:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	xf = m.G1
	if xf == 0 {
		goto eC
	}
	ax = nV
	bt = nW
	gG = nX
	iQ = nY
eD:
	xr = m.G1
	if xr == 0 {
		goto eE
	}
	iS = gG
	gI = iQ
eF:
	xw = m.G1
	if base.B2i32(xw == 0)|base.B2i32(h == 32) != 0 {
		goto eG
	}
	gJ = iS
eH:
	xz = m.G1
	if gJ != 0 {
		goto eI
	}
	n9 = 1
eJ:
	if n9 == 0 {
		c7 = gJ
		ob = gI
		goto eK
	}
	eE = gJ
	c6 = gI
n:
	xA = m.G1
	if base.B2i32(xA == 0)|base.B2i32(h == 33) != 0 {
		goto eL
	}
	oa = eE
eM:
	c7 = oa
	ob = c6
eK:
	xD = m.G1
	if xD == 0 {
		goto eN
	}
	gK = bt
	bZ = ob
	eF = gC
eO:
	xG = m.G1
	if eF != 0 {
		goto eP
	}
	od = 1
eQ:
	if od != 0 {
		goto eR
	}
	gL = gK
eS:
	xL = m.G1
	if xL == 0 {
		goto eT
	}
	of = gL
	og = eF
eU:
	oh = of
	gM = og
eV:
	xM = m.G1
	if xM == 0 {
		goto eW
	}
	gN = oh
eX:
	xO = m.G1
	if base.B2i32(xO == 0)|base.B2i32(h == 35) != 0 {
		goto eY
	}
eZ:
	xR = m.G1
	if xR == 0 {
		goto e0
	}
	om = a5
	on = gN
	oo = bY
	op = bZ
	oq = a6
e1:
	or = ax
	gQ = om
	c9 = on
	da = c7
	db = oo
	dc = op
	b0 = bq
	dd = oq
	b1 = a4
	de = bs
	b2 = br
	df = gM
e2:
	xU = m.G1
	if xU == 0 {
		goto e3
	}
	eH = ar
	dg = or
e4:
	xW = m.G1
	if eH != 0 {
		goto e5
	}
	ot = 1
e6:
	if ot != 0 {
		goto e7
	}
	ov = eH
e8:
	x1 = m.G1
	if x1 == 0 {
		goto e9
	}
	oy = ov
	oz = dg
fa:
	oA = oy
	iW = oz
fb:
	x2 = m.G1
	if x2 != 0 {
		goto fc
	}
	gR = base.B2i32(b2 == 0)
fd:
	x3 = m.G1
	if x3 == 0 {
		goto fe
	}
	eJ = gR
	eK = iW
	eL = gQ
ff:
	x6 = m.G1
	if eJ != 0 {
		goto fg
	}
	oB = 1
fh:
	if oB != 0 {
		goto fi
	}
fj:
	yb = m.G1
	if yb == 0 {
		goto fk
	}
	oE = eJ
	oF = eK
fl:
	oG = oE
	b3 = oF
fm:
	yd = m.G1
	if yd == 0 {
		goto fn
	}
	eM = oG
	b4 = eL
fo:
	yf = m.G1
	if eM != 0 {
		goto fp
	}
	oH = 1
fq:
	if oH != 0 {
		goto fr
	}
	oI = eM
fs:
	yk = m.G1
	if yk == 0 {
		goto ft
	}
	oL = oI
	oM = b3
fu:
	oN = oL
	oO = oM
fv:
	yl = m.G1
	if yl == 0 {
		goto fw
	}
	eN = oN
	di = oO
fx:
	yn = m.G1
	if eN != 0 {
		goto fy
	}
	oQ = 1
fz:
	if oQ != 0 {
		goto fA
	}
	oS = eN
fB:
	ys = m.G1
	if ys == 0 {
		goto fC
	}
	oV = oS
	oW = di
fD:
	i0 = oV
	i1 = oW
	i2 = b4
D:
	yt = m.G1
	if yt == 0 {
		goto fE
	}
	o1 = i0
	o2 = i1
	o3 = i2
fF:
	dj = o1
	dk = g
	dl = ag
	dm = o2
	dn = o3
	do = c9
	dp = O
	dq = da
	dr = db
	ds = X
	dt = dc
	du = b0
	dv = L
	dw = dd
	dx = b1
	dy = de
	dz = ah
	dA = b2
	dB = df
f:
	yv = m.G1
	if yv == 0 {
		goto fG
	}
	o4 = dm
fH:
	o5 = dj
	b5 = dk
	b6 = dl
	ac = o4
	b7 = dn
	b8 = do
	b9 = b
	ca = dp
	cb = dq
	cc = dr
	cd = ds
	ce = dt
	cf = du
	cg = dv
	ch = dw
	ci = dx
	cj = dy
	ck = dz
	cl = dA
	cm = dB
fI:
	yx = m.G1
	if yx != 0 {
		goto fJ
	}
	gS = base.B2i32(f == 0)
fK:
	yy = m.G1
	if yy == 0 {
		goto fL
	}
	dC = gS
fM:
	yz = m.G1
	if yz == 0 {
		goto fN
	}
	gT = dC
fO:
	yF = m.G1
	if base.B2i32(yF == 0)|base.B2i32(h == 40) != 0 {
		goto fP
	}
fQ:
	yH = m.G1
	if yH == 0 {
		cn = gT
		eP = ac
		goto i
	}
	i4 = gT
E:
	yI = m.G1
	if yI == 0 {
		goto fR
	}
	gU = i4
fS:
	yK = m.G1
	if yK == 0 {
		goto fT
	}
	gV = gU
fU:
	yM = m.G1
	if base.B2i32(yM == 0)|base.B2i32(h == 41) != 0 {
		goto fV
	}
	i5 = ac
fW:
	yP = m.G1
	if yP == 0 {
		goto fX
	}
	o9 = gV
fY:
	pa = o9
	i6 = i5
fZ:
	yU = m.G1
	if yU == 0 {
		goto f0
	}
	gW = pa
f1:
	yW = m.G1
	if base.B2i32(yW == 0)|base.B2i32(h == 42) != 0 {
		goto f2
	}
f3:
	cn = gW
	eP = i6
i:
	yY = m.G1
	if yY == 0 {
		goto f4
	}
	gX = d
	as = eP
f5:
	yZ = m.G1
	if yZ == 0 {
		goto f6
	}
	i7 = gX
f7:
	y5 = m.G1
	if base.B2i32(y5 == 0)|base.B2i32(h == 43) != 0 {
		goto f8
	}
f9:
	y7 = m.G1
	if y7 == 0 {
		goto d
	}
	i8 = i7
F:
	y8 = m.G1
	if y8 == 0 {
		goto ga
	}
	gY = i8
gb:
	za = m.G1
	if za == 0 {
		goto gc
	}
	gZ = gY
gd:
	zc = m.G1
	if base.B2i32(zc == 0)|base.B2i32(h == 44) != 0 {
		goto ge
	}
	i9 = as
gf:
	zf = m.G1
	if zf == 0 {
		goto gg
	}
	pf = gZ
gh:
	pg = pf
	ph = i9
gi:
	zk = m.G1
	if zk == 0 {
		goto gj
	}
	ja = pg
gk:
	zm = m.G1
	if base.B2i32(zm == 0)|base.B2i32(h == 45) != 0 {
		goto gl
	}
d:
	zo = m.G1
	if zo == 0 {
		goto gm
	}
gn:
	m.StepsLeft = c
	return
K:
	pk = m.G2
	pl = m.G2
	pm = *(*int32)(unsafe.Add(a, uint32(pl)))
	*(*int32)(unsafe.Add(a, uint32(pk))) = pm - 104
	pn = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(pn)))
	po = *(*int32)(unsafe.Add(a, uint32(U)))
	pp = *(*int32)(unsafe.Add(a, uint32(U)+8))
	pq = *(*int32)(unsafe.Add(a, uint32(U)+12))
	pr = *(*int32)(unsafe.Add(a, uint32(U)+16))
	ps = *(*int32)(unsafe.Add(a, uint32(U)+20))
	pt = *(*int32)(unsafe.Add(a, uint32(U)+24))
	pu = *(*int32)(unsafe.Add(a, uint32(U)+28))
	pv = *(*int32)(unsafe.Add(a, uint32(U)+32))
	pw = *(*int32)(unsafe.Add(a, uint32(U)+36))
	px = *(*int32)(unsafe.Add(a, uint32(U)+40))
	py = *(*int32)(unsafe.Add(a, uint32(U)+44))
	pz = *(*int32)(unsafe.Add(a, uint32(U)+48))
	pA = *(*int32)(unsafe.Add(a, uint32(U)+52))
	pB = *(*int32)(unsafe.Add(a, uint32(U)+56))
	pC = *(*int32)(unsafe.Add(a, uint32(U)+60))
	pD = *(*int32)(unsafe.Add(a, uint32(U)+64))
	pE = *(*int32)(unsafe.Add(a, uint32(U)+68))
	pF = *(*int32)(unsafe.Add(a, uint32(U)+72))
	pG = *(*int32)(unsafe.Add(a, uint32(U)+76))
	pH = *(*int32)(unsafe.Add(a, uint32(U)+80))
	pI = *(*int32)(unsafe.Add(a, uint32(U)+84))
	pJ = *(*int32)(unsafe.Add(a, uint32(U)+88))
	zy = *(*int64)(unsafe.Add(a, uint32(U)+92))
	pK = *(*int32)(unsafe.Add(a, uint32(U)+100))
	pL = *(*int32)(unsafe.Add(a, uint32(U)+4))
	d = po
	ab = pL
	T = pp
	S = pq
	eQ = pr
	g1 = ps
	jb = pt
	bu = pu
	eR = pv
	a7 = pw
	eS = px
	at = py
	bv = pz
	ai = pA
	co = pB
	eT = pD
	jc = pC
	jd = pE
	aj = pF
	a8 = pG
	au = pH
	ak = pI
	J = pJ
	K = pK
	g0 = zy
	goto L
a:
	zp = m.G2
	zq = *(*int32)(unsafe.Add(a, uint32(zp)))
	*(*int32)(unsafe.Add(a, uint32(zq))) = H
	zr = m.G2
	zs = m.G2
	zt = *(*int32)(unsafe.Add(a, uint32(zs)))
	*(*int32)(unsafe.Add(a, uint32(zr))) = zt + 4
	zu = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(zu)))
	*(*int32)(unsafe.Add(a, uint32(V))) = j
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(V)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(V)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(V)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(V)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(V)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(V)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(V)+48)) = w
	*(*int32)(unsafe.Add(a, uint32(V)+52)) = x
	*(*int32)(unsafe.Add(a, uint32(V)+56)) = y
	*(*int32)(unsafe.Add(a, uint32(V)+60)) = A
	*(*int32)(unsafe.Add(a, uint32(V)+64)) = z
	*(*int32)(unsafe.Add(a, uint32(V)+68)) = av
	*(*int32)(unsafe.Add(a, uint32(V)+72)) = B
	*(*int32)(unsafe.Add(a, uint32(V)+76)) = C
	*(*int32)(unsafe.Add(a, uint32(V)+80)) = D
	*(*int32)(unsafe.Add(a, uint32(V)+84)) = E
	*(*int32)(unsafe.Add(a, uint32(V)+88)) = F
	*(*int64)(unsafe.Add(a, uint32(V)+92)) = I
	*(*int32)(unsafe.Add(a, uint32(V)+100)) = G
	zv = m.G2
	zw = m.G2
	zx = *(*int32)(unsafe.Add(a, uint32(zw)))
	*(*int32)(unsafe.Add(a, uint32(zv))) = zx + 104
	m.StepsLeft = c
	return
M:
	pN = m.G2
	pO = m.G2
	pP = *(*int32)(unsafe.Add(a, uint32(pO)))
	*(*int32)(unsafe.Add(a, uint32(pN))) = pP - 4
	pQ = m.G2
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)))
	pS = *(*int32)(unsafe.Add(a, uint32(pR)))
	h = pS
	goto N
O:
	pU = m.G0
	eU = pU - 16
	m.G0 = eU
	je = 0
	*(*int32)(unsafe.Add(a, uint32(eU)+12)) = je
	*(*int32)(unsafe.Add(a, uint32(eU)+4)) = je
	pV = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	pW = int32(*(*uint16)(unsafe.Add(a, uint32(d)+27)))
	ay = pW
	Z = pV
	av = eU
	goto P
Q:
	m.StepsLeft = c - 1
	pY = Fn2470(m, d, ab)
	a = m.M
	c = m.StepsLeft
	pZ = m.G1
	if pZ == 1 {
		j = d
		k = ab
		l = T
		n = S
		o = eQ
		p = g1
		q = ay
		r = bu
		s = eR
		t = a7
		u = eS
		v = at
		w = bv
		x = ai
		y = co
		z = eT
		A = Z
		B = aj
		C = a8
		D = au
		E = ak
		F = J
		G = K
		I = g0
		H = 0
		goto a
	}
	eV = pY
	goto R
S:
	jg = p0
	goto T
U:
	m.StepsLeft = c - 1
	p2 = Fn2471(m, d, ab)
	a = m.M
	c = m.StepsLeft
	jh = 1
	p3 = m.G1
	if p3 == jh {
		j = d
		k = ab
		l = T
		n = S
		o = eQ
		p = eV
		q = ay
		r = bu
		s = eR
		t = a7
		u = eS
		v = at
		w = bv
		x = ai
		y = co
		z = eT
		A = Z
		B = aj
		C = a8
		D = au
		E = ak
		F = J
		G = K
		I = g0
		H = jh
		goto a
	}
	e = p2
	goto V
W:
	eW = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(eW))))
	if ji == 176 {
		goto gp
	}
	jj = ji
gq:
	jk = jj & 255
	if jk != 177 {
		goto gr
	}
	jl = eW
gs:
	p7 = *(*int32)(unsafe.Add(a, uint32(jl)+20))
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)))
	g2 = p8
gt:
	jm = g2 << 2
	jn = *(*int32)(unsafe.Add(a, uint32(d)))
	cp = jm
	dD = jn
	cq = base.B2i32(jn == 0)
	aB = g2
	i = base.I64_extend_i32_u(jm)
	goto X
gp:
	p5 = int32(*(*uint8)(unsafe.Add(a, uint32(eW)+2)))
	jj = p5
	goto gq
gr:
	if jk != 139 {
		g2 = 1
		goto gt
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(eW)+20))
	jl = p6
	goto gs
Y:
	jo = p9
	goto Z
aa:
	qa = m.G1
	if base.B2i32(qa == 0)|base.B2i32(h == 2) != 0 {
		goto gu
	}
	g3 = co
gv:
	qd = m.G1
	if qd == 0 {
		f = g3
		goto ae
	}
	g4 = g3
	goto ab
gu:
	m.StepsLeft = c - 1
	qb = Fn1678(m, dD, i)
	a = m.M
	c = m.StepsLeft
	qc = m.G1
	if qc == 1 {
		j = d
		k = ab
		l = T
		n = S
		o = cp
		p = dD
		q = ay
		r = bu
		s = cq
		t = a7
		u = aB
		v = at
		w = bv
		x = ai
		y = co
		z = e
		A = Z
		B = aj
		C = a8
		D = au
		E = ak
		F = J
		G = K
		I = i
		H = 2
		goto a
	}
	g3 = qb
	goto gv
ac:
	m.StepsLeft = c - 1
	qf = Fn1663(m, i)
	a = m.M
	c = m.StepsLeft
	qg = m.G1
	if qg == 1 {
		j = d
		k = ab
		l = T
		n = S
		o = cp
		p = dD
		q = ay
		r = bu
		s = cq
		t = a7
		u = aB
		v = at
		w = bv
		x = ai
		y = g4
		z = e
		A = Z
		B = aj
		C = a8
		D = au
		E = ak
		F = J
		G = K
		I = i
		H = 3
		goto a
	}
	jp = qf
	goto ad
af:
	if f == 0 {
		goto G
	}
	if cp == 0 {
		goto G
	}
	base.MemoryFill(m, f, int32(0), cp)
G:
	jq = *(*int32)(unsafe.Add(a, uint32(d)))
	qi = int32(*(*uint8)(unsafe.Add(a, uint32(jq)+83)))
	eX = jq
	eY = qi
	goto ag
ah:
	if eY != 0 {
		o5 = ab
		b5 = T
		b6 = S
		ac = eX
		b7 = eY
		b8 = ay
		b9 = bu
		ca = cq
		cb = a7
		cc = aB
		cd = at
		ce = bv
		cf = ai
		cg = Z
		ch = aj
		ci = a8
		cj = au
		ck = ak
		cl = J
		cm = K
		goto fI
	}
	qk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ql = base.B2i32(T != S)
	if T != S {
		goto gw
	}
	jr = 0
gx:
	eZ = jr
	b = qk
	e0 = av + 4
	N = ql
	goto ai
gw:
	jr = av + 12
	goto gx
aj:
	m.StepsLeft = c - 1
	qn = Fn2472(m, d, ab, 3, eZ, f, e0)
	a = m.M
	c = m.StepsLeft
	qo = m.G1
	if qo == 1 {
		j = d
		k = ab
		l = T
		n = S
		o = eX
		p = eZ
		q = ay
		r = b
		s = e0
		t = a7
		u = aB
		v = at
		w = N
		x = ai
		y = f
		z = e
		A = Z
		B = aj
		C = a8
		D = au
		E = ak
		F = J
		G = K
		I = i
		H = 4
		goto a
	}
	aC = qn
	goto ak
al:
	qq = int32(*(*uint16)(unsafe.Add(a, uint32(d)+27)))
	qr = qq & 65407
	*(*uint16)(unsafe.Add(a, uint32(d)+27)) = uint16(qr)
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if g5 == 176 {
		goto gy
	}
	js = g5
gz:
	jt = js & 255
	dE = jt
	g6 = g5
	dF = Z
	e1 = base.B2i32(jt == 177)
	goto am
gy:
	qs = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+2)))
	js = qs
	goto gz
an:
	if e1 != 0 {
		goto gA
	}
	ju = base.B2i32(dE != 139)
	if dE != 139 {
		jx = ju
		jy = dF
		jz = e1
		goto gB
	}
	qu = *(*int32)(unsafe.Add(a, uint32(dF)+20))
	g7 = ju
	jv = qu
gC:
	qv = *(*int32)(unsafe.Add(a, uint32(jv)+20))
	e2 = *(*int32)(unsafe.Add(a, uint32(qv)))
	jw = base.B2i32(e2 != 1)
	if e2 != 1 {
		e5 = g7
		ha = g6
		e6 = jw
		a9 = e2
		goto ar
	}
	jx = g7
	jy = jw
	jz = e2
gB:
	e3 = jx
	dG = av + 8
	g8 = jy
	e4 = jz
	goto ao
gA:
	g7 = dE
	jv = dF
	goto gC
ap:
	m.StepsLeft = c - 1
	qx = Fn2458(m, d, Z, dG)
	a = m.M
	c = m.StepsLeft
	qy = m.G1
	if qy == 1 {
		j = d
		k = ab
		l = T
		n = S
		o = e3
		p = dG
		q = ay
		r = b
		s = g8
		t = e4
		u = aB
		v = at
		w = N
		x = ai
		y = f
		z = e
		A = Z
		B = aj
		C = aC
		D = au
		E = ak
		F = J
		G = K
		I = i
		H = 5
		goto a
	}
	g9 = qx
	goto aq
as:
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = 0
	dH = base.B2i32(ha != 139)
	goto at
au:
	jA = qB
	goto av
aw:
	qC = m.G1
	if base.B2i32(qC == 0)|base.B2i32(h == 6) != 0 {
		goto gD
	}
	hb = e6
gE:
	qF = m.G1
	if qF == 0 {
		ba = e5
		e8 = dH
		P = hb
		bw = a9
		cr = at
		goto j
	}
	jB = hb
	goto ax
gD:
	m.StepsLeft = c - 1
	qD = Fn2457(m, d, Z)
	a = m.M
	c = m.StepsLeft
	qE = m.G1
	if qE == 1 {
		j = d
		k = ab
		l = T
		n = S
		o = e5
		p = dH
		q = ay
		r = b
		s = e6
		t = a9
		u = aB
		v = at
		w = N
		x = ai
		y = f
		z = e
		A = Z
		B = aj
		C = aC
		D = au
		E = ak
		F = J
		G = K
		I = i
		H = 6
		goto a
	}
	hb = qD
	goto gE
ay:
	hc = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = a9 + hc
	hd = hc + 1
	qH = base.B2i32(a9 <= 0)
	if a9 <= 0 {
		ba = hc
		e8 = qH
		P = hd
		bw = a9
		cr = at
		goto j
	}
	jC = 8
	jD = hd
	he = hd
	goto az
aB:
	qJ = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	qK = *(*int32)(unsafe.Add(a, uint32(qJ+dI)))
	dK = qK
	goto aC
aD:
	m.StepsLeft = c - 1
	Fn2415(m, d, dK, dJ)
	a = m.M
	c = m.StepsLeft
	qM = m.G1
	if qM == 1 {
		j = d
		k = ab
		l = T
		n = S
		o = dI
		p = dJ
		q = ay
		r = b
		s = he
		t = e7
		u = aB
		v = dK
		w = N
		x = ai
		y = f
		z = e
		A = Z
		B = aj
		C = aC
		D = au
		E = ak
		F = J
		G = K
		I = i
		H = 7
		goto a
	}
	goto aE
aF:
	jF = 1
	jG = dJ + jF
	jH = dI + 16
	hf = e7 - jF
	if hf != 0 {
		dI = jH
		dJ = jG
		e7 = hf
		jE = dK
		goto aA
	}
	jI = jH
	jJ = jG
	jK = hf
	goto aG
aH:
	qP = int32(*(*uint16)(unsafe.Add(a, uint32(d)+27)))
	jL = qP & 65407
	qQ = jL | ay&128
	*(*uint16)(unsafe.Add(a, uint32(d)+27)) = uint16(qQ)
	bb = jL
	dL = aC - 1
	goto aI
aJ:
	switch dL {
	case 0:
		ae = ab
		g = T
		ao = S
		bi = ba
		bj = bb
		bE = dL
		O = P
		bk = bw
		R = aB
		bF = cr
		bl = ai
		L = Z
		bm = aj
		Y = aC
		bG = au
		aL = ak
		goto e
	default:
		aE = ab
		aF = T
		aG = S
		hB = ba
		cE = bb
		la = dL
		aQ = bw
		Q = aB
		aR = cr
		aH = ai
		az = Z
		aS = aj
		aI = aC
		aJ = au
		aK = ak
		goto cb
	case 4:
	}
	jM = *(*int32)(unsafe.Add(a, uint32(d)+64))
	jN = jM - 1
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = jN
	qS = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	qT = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	e9 = qT
	fa = 0
	ad = qS
	al = jN
	am = jM
	goto aK
aL:
	m.StepsLeft = c - 1
	qV = Fn1876(m, d, e9)
	a = m.M
	c = m.StepsLeft
	qW = m.G1
	if qW == 1 {
		j = d
		k = e9
		l = T
		n = S
		o = ba
		p = bb
		q = fa
		r = b
		s = P
		t = bw
		u = ad
		v = al
		w = N
		x = ai
		y = f
		z = e
		A = Z
		B = aj
		C = aC
		D = am
		E = ak
		F = J
		G = K
		I = i
		H = 8
		goto a
	}
	an = qV
	goto aM
aN:
	fb = e9
	goto aO
aP:
	if fb != 0 {
		hh = fb
		fc = ba
		fd = bb
		W = fa
		goto t
	}
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if jO == 0 {
		goto gF
	}
	jQ = jO - 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(jQ)
	q0 = *(*int32)(unsafe.Add(a, uint32(jQ&255<<2+d)+132))
	jR = q0
gG:
	jS = *(*int32)(unsafe.Add(a, uint32(b)+108))
	q1 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dM = base.B2i32(jS < q1)
	cs = jS
	ct = jR
	goto aQ
gF:
	qZ = *(*int32)(unsafe.Add(a, uint32(d)+48))
	jP = qZ + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = jP
	jR = jP
	goto gG
aR:
	jT = q2
	goto aS
aT:
	q3 = m.G1
	if base.B2i32(q3 == 0)|base.B2i32(h == 9) != 0 {
		goto gH
	}
	hg = dM
gI:
	q6 = m.G1
	if q6 == 0 {
		hh = hg
		fc = cs
		fd = bb
		W = ct
		goto t
	}
	jU = hg
	goto aU
gH:
	m.StepsLeft = c - 1
	q4 = Fn1852(m, b, 103, P, P, ct)
	a = m.M
	c = m.StepsLeft
	q5 = m.G1
	if q5 == 1 {
		j = d
		k = dM
		l = T
		n = S
		o = cs
		p = bb
		q = ct
		r = b
		s = P
		t = an
		u = ad
		v = al
		w = N
		x = ai
		y = f
		z = e
		A = Z
		B = aj
		C = aC
		D = am
		E = ak
		F = J
		G = K
		I = i
		H = 9
		goto a
	}
	hg = q4
	goto gI
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cs + 1
	jV = *(*int32)(unsafe.Add(a, uint32(b)+104))
	jW = cs * 20
	cu = jV + jW
	*(*int32)(unsafe.Add(a, uint32(cu)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(cu)+12)) = ct
	*(*int32)(unsafe.Add(a, uint32(cu)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(cu)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(cu))) = 103
	jX = jV
	jY = cu
	jZ = jW
	goto aW
aX:
	q9 = *(*int32)(unsafe.Add(a, uint32(ad)))
	fe = base.B2i32(q9 <= 0)
	goto aY
aZ:
	if fe != 0 {
		kF = fe
		hu = fc
		dY = fd
		bc = ai
		bd = Z
		be = aj
		bf = aC
		bg = ak
		goto bH
	}
	j0 = 0
	bx = ad + 8
	by = d + 132
	goto a0
a2:
	j3 = bx + aM<<4
	rc = *(*int32)(unsafe.Add(a, uint32(j3)))
	fh = rc
	fi = j3
	goto a3
a4:
	m.StepsLeft = c - 1
	re = Fn2458(m, d, fh, av)
	a = m.M
	c = m.StepsLeft
	rf = m.G1
	if rf == 1 {
		j = d
		k = fh
		l = T
		n = S
		o = fi
		p = hi
		q = W
		r = b
		s = P
		t = an
		u = ad
		v = al
		w = N
		x = ff
		y = f
		z = e
		A = aM
		B = bx
		C = by
		D = am
		E = fg
		F = J
		G = K
		I = i
		H = 10
		goto a
	}
	a0 = re
	goto a5
a6:
	fj = hi
	goto a7
a8:
	j4 = rg
	goto a9
bb:
	j7 = *(*int32)(unsafe.Add(a, uint32(hj)))
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(j7))))
	a1 = j7
	dN = j8
	fk = base.B2i32(uint32(j8-173) < 2)
	goto bc
bd:
	if fk != 0 {
		hl = a1
		hm = dN
		hn = fk
		ho = aN
		goto bk
	}
	if dN == 176 {
		goto gJ
	}
	j9 = dN
gK:
	fl = j9 & 255
	cv = fl - 154
	switch cv {
	case 0, 1, 2:
		aO = a1
		aP = fl
		aD = cv
		aw = aN
		goto b
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		dO = cv
		dP = aN
		goto g
	case 14:
		goto gL
	default:
	}
	rl = base.B2i32(fl != 118)
	if fl != 118 {
		dO = cv
		dP = aN
		goto g
	}
	aO = a1
	aP = rl
	aD = cv
	aw = aN
	goto b
g:
	kc = *(*int32)(unsafe.Add(a, uint32(b)+108))
	rr = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cx = kc
	dQ = base.B2i32(kc < rr)
	dR = dO
	dS = dP
	goto be
gL:
	rm = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+6)))
	if rm&32 != 0 {
		dO = cv
		dP = aN
		goto g
	}
	cw = *(*int32)(unsafe.Add(a, uint32(a1)+44))
	rn = base.B2i32(cw == 0)
	if cw == 0 {
		dO = rn
		dP = aN
		goto g
	}
	a2 = int32(*(*int16)(unsafe.Add(a, uint32(a1)+32)))
	ro = base.B2i32(a2 < 0)
	if a2 < 0 {
		aO = a2
		aP = cw
		aD = ro
		aw = aN
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	fm = base.B2i32(bz == 0)
	if bz == 0 {
		aO = a2
		aP = cw
		aD = bz
		aw = fm
		goto b
	}
	ka = int32(*(*int16)(unsafe.Add(a, uint32(cw)+34)))
	rp = base.B2i32(ka <= a2)
	if ka <= a2 {
		aO = a2
		aP = rp
		aD = bz
		aw = fm
		goto b
	}
	rq = int32(*(*uint8)(unsafe.Add(a, uint32(bz+a2*12)+4)))
	kb = rq & 15
	if kb != 0 {
		aO = a2
		aP = kb
		aD = bz
		aw = fm
		goto b
	}
	dO = bz
	dP = fm
	goto g
gJ:
	rk = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+2)))
	j9 = rk
	goto gK
bf:
	kd = rs
	goto bg
bh:
	rt = m.G1
	if base.B2i32(rt == 0)|base.B2i32(h == 11) != 0 {
		goto gM
	}
	hk = dQ
gN:
	rw = m.G1
	if rw == 0 {
		aO = cx
		aP = hk
		aD = dR
		aw = dS
		goto b
	}
	ke = hk
	goto bi
gM:
	m.StepsLeft = c - 1
	ru = Fn1852(m, b, 103, W, a0, W)
	a = m.M
	c = m.StepsLeft
	rv = m.G1
	if rv == 1 {
		j = d
		k = a0
		l = T
		n = S
		o = cx
		p = dQ
		q = W
		r = b
		s = P
		t = an
		u = ad
		v = al
		w = N
		x = dR
		y = f
		z = e
		A = aM
		B = bx
		C = by
		D = am
		E = dS
		F = J
		G = K
		I = i
		H = 11
		goto a
	}
	hk = ru
	goto gN
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cx + 1
	kf = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cy = kf + cx*20
	*(*int32)(unsafe.Add(a, uint32(cy)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(cy)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(cy)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(cy)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(cy))) = 103
	aO = cy
	aP = kf
	aD = dR
	aw = dS
	goto b
bl:
	hj = hl + 12
	j5 = hm
	j6 = hn
	aN = ho
	goto ba
bm:
	fn = *(*int32)(unsafe.Add(a, uint32(av)))
	rA = base.B2i32(fn == 0)
	if fn == 0 {
		hp = rA
		hq = aD
		goto H
	}
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	rB = base.B2i32(7 < uint32(dT))
	if 7 < uint32(dT) {
		hp = dT
		hq = rB
		goto H
	}
	kg = dT + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(kg)
	kh = by + dT<<2
	*(*int32)(unsafe.Add(a, uint32(kh))) = fn
	hp = kh
	hq = kg
H:
	fo = fn
	ki = hp
	dU = hq
	goto bn
bo:
	if N == 0 {
		goto gO
	}
gP:
	if a0 == P {
		goto gQ
	}
	kk = 54
gR:
	dV = kk
	goto bp
gO:
	kj = *(*int32)(unsafe.Add(a, uint32(ad)))
	rD = base.B2i32(kj-1 <= aM)
	if kj-1 <= aM {
		dW = a0
		kn = rD
		goto bt
	}
	goto gP
gQ:
	kk = 52
	goto gR
bq:
	m.StepsLeft = c - 1
	rF = Fn2283(m, b, dV, P, al, a0, an, -2)
	a = m.M
	c = m.StepsLeft
	rG = m.G1
	if rG == 1 {
		j = d
		k = a0
		l = T
		n = S
		o = fo
		p = dV
		q = W
		r = b
		s = P
		t = an
		u = ad
		v = al
		w = N
		x = dU
		y = f
		z = e
		A = aM
		B = bx
		C = by
		D = am
		E = aw
		F = J
		G = K
		I = i
		H = 12
		goto a
	}
	kl = rF
	goto br
bs:
	fp = *(*int32)(unsafe.Add(a, uint32(b)+108))
	km = base.B2i32(fp <= 0)
	if fp <= 0 {
		ht = km
		fr = fp
		fs = dV
		goto u
	}
	rI = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	ku = km
	hr = fp
	hs = rI
	goto bC
bu:
	ko = 51
	goto bv
bw:
	dX = kn
	goto bx
by:
	m.StepsLeft = c - 1
	rL = Fn2283(m, b, dX, P, T, dW, an, -2)
	a = m.M
	c = m.StepsLeft
	rM = m.G1
	if rM == 1 {
		j = d
		k = dW
		l = T
		n = S
		o = fo
		p = dX
		q = W
		r = b
		s = P
		t = an
		u = ad
		v = al
		w = N
		x = dU
		y = f
		z = e
		A = aM
		B = bx
		C = by
		D = am
		E = aw
		F = J
		G = K
		I = i
		H = 13
		goto a
	}
	kp = rL
	goto bz
bA:
	kr = kp
	ks = fo
	kt = dX
	goto bB
bD:
	kv = hr * 20
	rQ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	kw = kv + rQ - 18
	kx = base.I32_extend8_s(hs)
	*(*uint16)(unsafe.Add(a, uint32(kw))) = uint16(kx)
	ky = kw
	kz = kv
	kA = kx
	goto bE
bF:
	ft = aM + 1
	kB = *(*int32)(unsafe.Add(a, uint32(ad)))
	kC = base.B2i32(ft < kB)
	if ft < kB {
		j1 = kC
		j2 = fr
		hi = fs
		ff = dU
		aM = ft
		fg = aw
		goto a1
	}
	kD = kC
	kE = ft
	goto bG
bI:
	fu = kF
	goto bJ
bK:
	if fu != 0 {
		hx = fu
		bA = S
		hy = hu
		hz = dY
		goto v
	}
	kG = *(*int32)(unsafe.Add(a, uint32(b)+108))
	rU = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dZ = base.B2i32(kG < rU)
	cz = kG
	goto bL
bM:
	kH = rV
	goto bN
bO:
	rW = m.G1
	if base.B2i32(rW == 0)|base.B2i32(h == 14) != 0 {
		goto gS
	}
	hv = dZ
gT:
	rZ = m.G1
	if rZ == 0 {
		kP = hv
		kQ = cz
		fv = dY
		goto bS
	}
	kI = hv
	goto bP
gS:
	m.StepsLeft = c - 1
	rX = Fn1852(m, b, 51, W, S, 0)
	a = m.M
	c = m.StepsLeft
	rY = m.G1
	if rY == 1 {
		j = d
		k = dZ
		l = T
		n = S
		o = cz
		p = dY
		q = W
		r = b
		s = P
		t = an
		u = ad
		v = al
		w = N
		x = bc
		y = f
		z = e
		A = bd
		B = be
		C = bf
		D = am
		E = bg
		F = J
		G = K
		I = i
		H = 14
		goto a
	}
	hv = rX
	goto gT
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cz + 1
	kJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	kK = cz * 20
	cA = kJ + kK
	kL = 0
	*(*int32)(unsafe.Add(a, uint32(cA)+16)) = kL
	*(*int32)(unsafe.Add(a, uint32(cA)+12)) = kL
	*(*int32)(unsafe.Add(a, uint32(cA)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(cA)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(cA))) = 51
	kM = kJ
	kN = cA
	kO = kK
	goto bR
bT:
	kR = *(*int32)(unsafe.Add(a, uint32(b)+108))
	r2 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	d0 = base.B2i32(kR < r2)
	cB = kR
	goto bU
bV:
	kS = r3
	goto bW
bX:
	r4 = m.G1
	if base.B2i32(r4 == 0)|base.B2i32(h == 15) != 0 {
		goto gU
	}
	hw = d0
gV:
	r7 = m.G1
	if r7 == 0 {
		hx = hw
		bA = S
		hy = cB
		hz = fv
		goto v
	}
	kU = hw
	goto bY
gU:
	kT = 0
	m.StepsLeft = c - 1
	r5 = Fn1852(m, b, 9, kT, T, kT)
	a = m.M
	c = m.StepsLeft
	r6 = m.G1
	if r6 == 1 {
		j = d
		k = d0
		l = T
		n = S
		o = cB
		p = fv
		q = W
		r = b
		s = P
		t = an
		u = ad
		v = al
		w = N
		x = bc
		y = f
		z = e
		A = bd
		B = be
		C = bf
		D = am
		E = bg
		F = J
		G = K
		I = i
		H = 15
		goto a
	}
	hw = r5
	goto gV
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cB + 1
	kV = *(*int32)(unsafe.Add(a, uint32(b)+104))
	kW = cB * 20
	d1 = kV + kW
	kX = 0
	*(*int32)(unsafe.Add(a, uint32(d1)+16)) = kX
	*(*int32)(unsafe.Add(a, uint32(d1)+12)) = kX
	*(*int32)(unsafe.Add(a, uint32(d1)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(d1))) = 9
	kY = kV
	kZ = kW
	k0 = d1
	goto b0
b1:
	k1 = 0
	hA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	sa = *(*int32)(unsafe.Add(a, uint32(hA)+64))
	k2 = *(*int32)(unsafe.Add(a, uint32(hA)+68))
	d2 = base.B2i32(k1 <= sa+k2)
	fw = k2
	cC = hA
	bh = k1 - am
	goto b2
b3:
	k3 = sb
	goto b4
b5:
	sc = m.G1
	if base.B2i32(sc == 0)|base.B2i32(h == 16) != 0 {
		goto gW
	}
gX:
	se = m.G1
	if se == 0 {
		k8 = d2
		d3 = fw
		goto b9
	}
	goto b6
gW:
	m.StepsLeft = c - 1
	Fn2431(m, cC, b, bh)
	a = m.M
	c = m.StepsLeft
	sd = m.G1
	if sd == 1 {
		j = d
		k = d2
		l = fw
		n = bA
		o = cC
		p = bh
		q = W
		r = b
		s = P
		t = an
		u = ad
		v = al
		w = N
		x = bc
		y = f
		z = e
		A = bd
		B = be
		C = bf
		D = am
		E = bg
		F = J
		G = K
		I = i
		H = 16
		goto a
	}
	goto gX
b7:
	sg = *(*int32)(unsafe.Add(a, uint32(cC)+72))
	k4 = sg + bh<<2
	k5 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(k4))) = k5
	k6 = k4
	k7 = k5
	goto b8
ca:
	si = base.B2i32(W == 0)
	if W == 0 {
		dj = si
		dk = d3
		dl = bA
		dm = cC
		dn = bh
		do = W
		dp = P
		dq = an
		dr = ad
		ds = al
		dt = N
		du = bc
		dv = bd
		dw = be
		dx = bf
		dy = am
		dz = bg
		dA = J
		dB = K
		goto f
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	sj = base.B2i32(7 < uint32(cD))
	if 7 < uint32(cD) {
		dj = sj
		dk = d3
		dl = bA
		dm = cD
		dn = bh
		do = W
		dp = P
		dq = an
		dr = ad
		ds = al
		dt = N
		du = bc
		dv = bd
		dw = be
		dx = bf
		dy = am
		dz = bg
		dA = J
		dB = K
		goto f
	}
	sk = cD + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(sk)
	k9 = cD<<2 + d
	*(*int32)(unsafe.Add(a, uint32(k9)+132)) = W
	dj = k9
	dk = d3
	dl = bA
	dm = cD
	dn = bh
	do = W
	dp = P
	dq = an
	dr = ad
	ds = al
	dt = N
	du = bc
	dv = bd
	dw = be
	dx = bf
	dy = am
	dz = bg
	dA = J
	dB = K
	goto f
cc:
	fx = la
	goto cd
ce:
	if fx != 0 {
		fC = hB
		fD = cE
		hN = fx
		goto cl
	}
	cF = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	sn = base.B2i32(cF < 66)
	if cF < 66 {
		hO = cF
		hP = cE
		hQ = sn
		goto w
	}
	m.StepsLeft = c - 1
	lb = Fn2386(m, az)
	a = m.M
	c = m.StepsLeft
	so = base.B2i32(lb == cF)
	if lb == cF {
		hO = cF
		hP = cE
		hQ = so
		goto w
	}
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if hC == 0 {
		goto gY
	}
	hD = hC - 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(hD)
	sq = *(*int32)(unsafe.Add(a, uint32(hD&255<<2+d)+132))
	ld = hD
	le = sq
gZ:
	d4 = ld
	bB = le
	goto cf
gY:
	sp = *(*int32)(unsafe.Add(a, uint32(d)+48))
	lc = sp + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = lc
	ld = hC
	le = lc
	goto gZ
cg:
	hE = 0
	ss = m.G1
	if ss == 2 {
		goto g0
	}
	bC = b
	fy = 81
	fz = P
	fA = bB
	fB = hE
	hF = hE
g1:
	sD = m.G1
	if sD == 2 {
		goto g2
	}
	lf = hE
g3:
	sK = m.G1
	sL = m.G1
	if sL != 0 {
		goto g4
	}
	lg = *(*int32)(unsafe.Add(a, uint32(bC)+108))
	sM = *(*int32)(unsafe.Add(a, uint32(bC)+112))
	d5 = lg
	lh = base.B2i32(lg < sM)
g5:
	if lh != 0 {
		goto g6
	}
	li = 1
g7:
	if li != 0 {
		goto g8
	}
	hH = bC
g9:
	sR = m.G1
	if sR == 0 {
		goto ha
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	s2 = m.G1
	if s2 == 1 {
		j = d
		k = aE
		l = aF
		n = aG
		o = d4
		p = cE
		q = bB
		r = b
		s = P
		t = aQ
		u = Q
		v = aR
		w = N
		x = aH
		y = f
		z = e
		A = az
		B = aS
		C = aI
		D = aJ
		E = aK
		F = J
		G = K
		I = i
		H = 17
		goto a
	}
	hK = hJ
	goto ch
g0:
	st = m.G2
	su = m.G2
	sv = *(*int32)(unsafe.Add(a, uint32(su)))
	*(*int32)(unsafe.Add(a, uint32(st))) = sv - 24
	sw = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(sw)))
	sx = *(*int32)(unsafe.Add(a, uint32(cG)))
	sy = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	sz = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	sA = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	sB = *(*int32)(unsafe.Add(a, uint32(cG)+16))
	sC = *(*int32)(unsafe.Add(a, uint32(cG)+20))
	bC = sx
	fy = sy
	fz = sz
	fA = sA
	fB = sB
	hF = sC
	goto g1
hb:
	sT = m.G2
	sU = *(*int32)(unsafe.Add(a, uint32(sT)))
	*(*int32)(unsafe.Add(a, uint32(sU))) = 0
	sV = m.G2
	sW = m.G2
	sX = *(*int32)(unsafe.Add(a, uint32(sW)))
	*(*int32)(unsafe.Add(a, uint32(sV))) = sX + 4
	sY = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(sY)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = bC
	*(*int32)(unsafe.Add(a, uint32(cH)+4)) = fy
	*(*int32)(unsafe.Add(a, uint32(cH)+8)) = fz
	*(*int32)(unsafe.Add(a, uint32(cH)+12)) = fA
	*(*int32)(unsafe.Add(a, uint32(cH)+16)) = fB
	*(*int32)(unsafe.Add(a, uint32(cH)+20)) = d5
	sZ = m.G2
	s0 = m.G2
	s1 = *(*int32)(unsafe.Add(a, uint32(s0)))
	*(*int32)(unsafe.Add(a, uint32(sZ))) = s1 + 24
	hJ = 0
	goto o
g2:
	sE = m.G2
	sF = m.G2
	sG = *(*int32)(unsafe.Add(a, uint32(sF)))
	*(*int32)(unsafe.Add(a, uint32(sE))) = sG - 4
	sH = m.G2
	sI = *(*int32)(unsafe.Add(a, uint32(sH)))
	sJ = *(*int32)(unsafe.Add(a, uint32(sI)))
	lf = sJ
	goto g3
g4:
	d5 = hF
	lh = hF
	goto g5
g6:
	li = sK
	goto g7
g8:
	sN = m.G1
	lj = 0
	if base.B2i32(sN == lj)|base.B2i32(lf == lj) != 0 {
		goto hc
	}
	hG = bC
hd:
	sQ = m.G1
	if sQ == 0 {
		goto he
	}
	hH = hG
	goto g9
hc:
	m.StepsLeft = c - 1
	sO = Fn1852(m, bC, fy, fz, fA, fB)
	a = m.M
	c = m.StepsLeft
	sP = m.G1
	if sP == 1 {
		goto hb
	}
	hG = sO
	goto hd
he:
	hJ = hG
	goto o
ha:
	*(*int32)(unsafe.Add(a, uint32(hH)+108)) = d5 + 1
	sS = *(*int32)(unsafe.Add(a, uint32(hH)+104))
	bD = sS + d5*20
	hI = 0
	*(*int32)(unsafe.Add(a, uint32(bD)+16)) = hI
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = fB
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = fA
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = fz
	*(*uint16)(unsafe.Add(a, uint32(bD)+2)) = uint16(hI)
	*(*uint8)(unsafe.Add(a, uint32(bD))) = uint8(fy)
	*(*uint8)(unsafe.Add(a, uint32(bD)+1)) = uint8(hI)
	hJ = d5
	goto o
ci:
	hL = 1
	m.StepsLeft = c - 1
	s4 = Fn2283(m, b, 97, bB, hL, 0, e, hL)
	a = m.M
	c = m.StepsLeft
	s5 = m.G1
	if s5 == hL {
		j = d
		k = aE
		l = aF
		n = aG
		o = d4
		p = hK
		q = bB
		r = b
		s = P
		t = aQ
		u = Q
		v = aR
		w = N
		x = aH
		y = f
		z = e
		A = az
		B = aS
		C = aI
		D = aJ
		E = aK
		F = J
		G = K
		I = i
		H = 18
		goto a
	}
	hM = s4
	goto cj
cm:
	m.StepsLeft = c - 1
	s8 = Fn2283(m, b, 97, P, Q, 0, e, Q)
	a = m.M
	c = m.StepsLeft
	s9 = m.G1
	if s9 == 1 {
		j = d
		k = aE
		l = aF
		n = aG
		o = fC
		p = fD
		q = hN
		r = b
		s = P
		t = aQ
		u = Q
		v = aR
		w = N
		x = aH
		y = f
		z = e
		A = az
		B = aS
		C = aI
		D = aJ
		E = aK
		F = J
		G = K
		I = i
		H = 19
		goto a
	}
	lk = s8
	goto cn
co:
	ll = base.B2i32(Q <= 0)
	if Q <= 0 {
		hU = fC
		d7 = fD
		lz = ll
		goto ct
	}
	lm = ll
	goto cp
cq:
	ln = hQ
	goto cr
cs:
	cI = 0
	hR = f
hf:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	lq = *(*int32)(unsafe.Add(a, uint32(hR)))
	lr = base.B2i32(lq != cI)
	if lq != cI {
		goto hg
	}
	ls = hR + 4
	hS = cI + 1
	if Q != hS {
		cI = hS
		hR = ls
		goto hf
	}
	ae = aE
	g = aF
	ao = aG
	bi = hS
	bj = ls
	bE = aT
	O = aT
	bk = aQ
	R = Q
	bF = aR
	bl = aH
	L = az
	bm = aS
	Y = aI
	bG = aJ
	aL = aK
	goto e
hg:
	lt = base.B2i32(cI != Q)
	if lt == 0 {
		goto hh
	}
	lu = base.B2i32(Q != 1)
	if lu == 0 {
		goto hi
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	td = base.B2i32(d6 < Q)
	if d6 < Q {
		lB = d6
		lC = td
		hX = aT
		lD = lr
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = d6 - Q
	lx = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ly = Q + lx
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ly
	fF = d6
	fG = ly
	fH = aT
	cJ = lx
	goto k
hh:
	ae = aE
	g = aF
	ao = aG
	bi = cI
	bj = lt
	bE = aT
	O = aT
	bk = aQ
	R = Q
	bF = aR
	bl = aH
	L = az
	bm = aS
	Y = aI
	bG = aJ
	aL = aK
	goto e
hi:
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if hT != 0 {
		h0 = hT
		lJ = lu
		lK = aT
		lL = lr
		goto cz
	}
	lv = *(*int32)(unsafe.Add(a, uint32(d)+48))
	lw = lv + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = lw
	fF = hT
	fG = lv
	fH = aT
	cJ = lw
	goto k
cu:
	tf = base.B2i32(Q == 0)
	if Q == 0 {
		ae = aE
		g = aF
		ao = aG
		bi = hU
		bj = d7
		bE = tf
		O = P
		bk = aQ
		R = Q
		bF = aR
		bl = aH
		L = az
		bm = aS
		Y = aI
		bG = aJ
		aL = aK
		goto e
	}
	hV = *(*int32)(unsafe.Add(a, uint32(d)+32))
	tg = base.B2i32(Q <= hV)
	if Q <= hV {
		fE = hV
		hZ = d7
		lF = tg
		lG = P
		goto cx
	}
	hW = *(*int32)(unsafe.Add(a, uint32(d)+48))
	lA = Q + hW
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = lA
	ae = aE
	g = aF
	ao = aG
	bi = hW
	bj = d7
	bE = lA
	O = hW + 1
	bk = aQ
	R = Q
	bF = aR
	bl = aH
	L = az
	bm = aS
	Y = aI
	bG = aJ
	aL = aK
	goto e
cw:
	hY = *(*int32)(unsafe.Add(a, uint32(d)+48))
	lE = Q + hY
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = lE
	fF = hY
	fG = lE
	fH = hX
	cJ = hY + 1
	goto k
cy:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = fE - Q
	lH = *(*int32)(unsafe.Add(a, uint32(d)+36))
	lI = Q + lH
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = lI
	ae = aE
	g = aF
	ao = aG
	bi = fE
	bj = hZ
	bE = lI
	O = lH
	bk = aQ
	R = Q
	bF = aR
	bl = aH
	L = az
	bm = aS
	Y = aI
	bG = aJ
	aL = aK
	goto e
cA:
	h1 = h0 - 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(h1)
	lM = h1&255<<2 + d
	tk = *(*int32)(unsafe.Add(a, uint32(lM)+132))
	lN = h1
	lO = lM
	lP = tk
	goto cB
cC:
	lQ = f
	lR = Q
	goto cD
cF:
	tn = *(*int32)(unsafe.Add(a, uint32(d8)))
	lV = *(*int32)(unsafe.Add(a, uint32(b)+108))
	to = *(*int32)(unsafe.Add(a, uint32(b)+112))
	fJ = lV
	d9 = base.B2i32(lV < to)
	cL = cJ + tn
	goto cG
cH:
	lW = tp
	goto cI
cJ:
	tq = m.G1
	if base.B2i32(tq == 0)|base.B2i32(h == 20) != 0 {
		goto hj
	}
	h2 = fJ
hk:
	tt = m.G1
	if tt == 0 {
		h3 = h2
		h4 = d9
		goto cN
	}
	fK = h2
	goto cK
hj:
	m.StepsLeft = c - 1
	tr = Fn1852(m, b, 81, cK, cL, 0)
	a = m.M
	c = m.StepsLeft
	ts = m.G1
	if ts == 1 {
		j = d
		k = aE
		l = aF
		n = aG
		o = d8
		p = fJ
		q = cK
		r = b
		s = cJ
		t = fI
		u = Q
		v = d9
		w = N
		x = aH
		y = f
		z = e
		A = az
		B = cL
		C = aI
		D = aJ
		E = aK
		F = J
		G = K
		I = i
		H = 20
		goto a
	}
	h2 = tr
	goto hk
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fK + 1
	lX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cM = lX + fK*20
	lY = 0
	*(*int32)(unsafe.Add(a, uint32(cM)+16)) = lY
	*(*int32)(unsafe.Add(a, uint32(cM)+12)) = lY
	*(*int32)(unsafe.Add(a, uint32(cM)+8)) = cL
	*(*int32)(unsafe.Add(a, uint32(cM)+4)) = cK
	*(*int32)(unsafe.Add(a, uint32(cM))) = 81
	lZ = cM
	l4 = lX
	goto cM
cO:
	l5 = 1
	l6 = cK + l5
	l7 = d8 + 4
	h5 = fI - l5
	if h5 != 0 {
		d8 = l7
		lS = h3
		cK = l6
		fI = h5
		lT = h4
		lU = cL
		goto cE
	}
	l8 = l7
	l9 = l6
	ma = h5
	goto cP
cQ:
	if g != ao {
		goto hl
	}
	mb = g
	mc = 0
hm:
	fL = base.B2i32(R <= 0)
	bH = mb
	af = mc
	goto cR
hl:
	tx = *(*int32)(unsafe.Add(a, uint32(d)+64))
	h6 = tx - 1
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = h6
	mb = h6
	mc = h6
	goto hm
cS:
	if fL != 0 {
		fT = bi
		cQ = bj
		ig = fL
		ap = bk
		aA = bl
		aq = bm
		goto x
	}
	md = 0
	goto cT
cV:
	aU = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if ea == 176 {
		goto hn
	}
	mj = ea
ho:
	mk = mj & 255
	h7 = base.B2i32(mk == 177)
	if h7 == 0 {
		goto hp
	}
	fM = aU
hq:
	tC = *(*int32)(unsafe.Add(a, uint32(fM)+20))
	tD = *(*int32)(unsafe.Add(a, uint32(tC)))
	if tD < 2 {
		fN = aU
		fO = fM
		goto I
	}
	if ea != 139 {
		goto hr
	}
hs:
	tF = *(*int32)(unsafe.Add(a, uint32(aU)+20))
	ml = tF
ht:
	tG = *(*int32)(unsafe.Add(a, uint32(ml)+20))
	tH = *(*int32)(unsafe.Add(a, uint32(tG+bI<<4)+8))
	fN = tH
	fO = fM
I:
	h8 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if h8 != 0 {
		dj = ae
		dk = g
		dl = ao
		dm = fN
		dn = h8
		do = bI
		dp = O
		dq = ea
		dr = R
		ds = bH
		dt = N
		du = h7
		dv = L
		dw = fO
		dx = Y
		dy = af
		dz = aL
		dA = J
		dB = K
		goto f
	}
	mm = fN
	mn = h8
	mo = ea
	eb = h7
	mp = fO
	goto cW
hn:
	tA = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+2)))
	mj = tA
	goto ho
hp:
	if mk != 139 {
		fN = aU
		fO = aU
		goto I
	}
	tB = *(*int32)(unsafe.Add(a, uint32(aU)+20))
	fM = tB
	goto hq
hr:
	tE = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+2)))
	if tE != 139 {
		ml = aU
		goto ht
	}
	goto hs
cY:
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	ec = ms
	fP = base.B2i32(uint32(ms-173) < 2)
	goto cZ
c0:
	if fP != 0 {
		ib = aV
		ic = ec
		id = fP
		ie = aW
		goto db
	}
	if ec == 176 {
		goto hu
	}
	mt = ec
hv:
	mu = mt & 255
	ed = mu
	ee = mu - 154
	goto c1
hu:
	tK = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+2)))
	mt = tK
	goto hv
c2:
	switch ee {
	case 0, 1, 2:
		aX = aV
		bn = ed
		aY = ee
		aZ = aW
		goto c
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		eg = aW
		goto h
	case 14:
		goto hw
	default:
	}
	tM = base.B2i32(ed != 118)
	if ed != 118 {
		eg = aW
		goto h
	}
	aX = aV
	bn = tM
	aY = ee
	aZ = aW
	goto c
h:
	mx = *(*int32)(unsafe.Add(a, uint32(b)+108))
	tR = *(*int32)(unsafe.Add(a, uint32(b)+112))
	tS = *(*int32)(unsafe.Add(a, uint32(f+bI<<2)))
	cO = mx
	eh = O + tS
	ei = base.B2i32(mx < tR)
	fR = eg
	goto c3
hw:
	tN = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+6)))
	if tN&32 != 0 {
		eg = aW
		goto h
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aV)+44))
	if ef == 0 {
		eg = aW
		goto h
	}
	a3 = int32(*(*int16)(unsafe.Add(a, uint32(aV)+32)))
	tO = base.B2i32(a3 < 0)
	if a3 < 0 {
		aX = a3
		bn = ef
		aY = tO
		aZ = aW
		goto c
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ef)+4))
	fQ = base.B2i32(cN == 0)
	if cN == 0 {
		aX = a3
		bn = ef
		aY = cN
		aZ = fQ
		goto c
	}
	mv = int32(*(*int16)(unsafe.Add(a, uint32(ef)+34)))
	tP = base.B2i32(mv <= a3)
	if mv <= a3 {
		aX = a3
		bn = tP
		aY = cN
		aZ = fQ
		goto c
	}
	tQ = int32(*(*uint8)(unsafe.Add(a, uint32(cN+a3*12)+4)))
	mw = tQ & 15
	if mw != 0 {
		aX = a3
		bn = mw
		aY = cN
		aZ = fQ
		goto c
	}
	eg = fQ
	goto h
c4:
	my = tT
	goto c5
c6:
	tU = m.G1
	if base.B2i32(tU == 0)|base.B2i32(h == 21) != 0 {
		goto hx
	}
	h9 = eh
hy:
	tX = m.G1
	if tX == 0 {
		aX = cO
		bn = h9
		aY = ei
		aZ = fR
		goto c
	}
	ia = h9
	goto c7
hx:
	m.StepsLeft = c - 1
	tV = Fn1852(m, b, 51, eh, bH, 0)
	a = m.M
	c = m.StepsLeft
	tW = m.G1
	if tW == 1 {
		j = d
		k = ae
		l = g
		n = ao
		o = cO
		p = eh
		q = bI
		r = b
		s = O
		t = ei
		u = R
		v = bH
		w = N
		x = eb
		y = f
		z = e
		A = L
		B = fR
		C = Y
		D = af
		E = aL
		F = J
		G = K
		I = i
		H = 21
		goto a
	}
	h9 = tV
	goto hy
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cO + 1
	mz = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cP = mz + cO*20
	mA = 0
	*(*int32)(unsafe.Add(a, uint32(cP)+16)) = mA
	*(*int32)(unsafe.Add(a, uint32(cP)+12)) = mA
	*(*int32)(unsafe.Add(a, uint32(cP)+8)) = bH
	*(*int32)(unsafe.Add(a, uint32(cP)+4)) = ia
	*(*int32)(unsafe.Add(a, uint32(cP))) = 51
	mB = cP
	mC = mz
	goto c9
da:
	fS = bI + 1
	mD = base.B2i32(R != fS)
	if R != fS {
		me = aX
		mf = mD
		bI = fS
		mg = aY
		mh = eb
		mi = aZ
		goto cU
	}
	fT = aX
	cQ = mD
	ig = fS
	ap = aY
	aA = eb
	aq = aZ
	goto x
dc:
	t1 = *(*int32)(unsafe.Add(a, uint32(ib)+12))
	aV = t1
	mq = ic
	mr = id
	aW = ie
	goto cX
dd:
	fU = ig
	goto de
df:
	if fU != 0 {
		fY = fT
		cT = cQ
		cU = fU
		en = bH
		cV = aL
		goto dv
	}
	t4 = *(*int32)(unsafe.Add(a, uint32(av)+4))
	mE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	t5 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cR = mE
	ej = base.B2i32(mE < t5)
	bo = t4
	goto dg
dh:
	mF = t6
	goto di
dj:
	t7 = m.G1
	if base.B2i32(t7 == 0)|base.B2i32(h == 22) != 0 {
		goto hz
	}
	ih = ej
hA:
	ua = m.G1
	if ua == 0 {
		fV = cR
		fW = cQ
		mM = ih
		goto dn
	}
	mG = ih
	goto dk
hz:
	m.StepsLeft = c - 1
	t8 = Fn1852(m, b, 29, bo, g, O)
	a = m.M
	c = m.StepsLeft
	t9 = m.G1
	if t9 == 1 {
		j = d
		k = ae
		l = g
		n = ao
		o = cR
		p = cQ
		q = ej
		r = b
		s = O
		t = ap
		u = R
		v = bo
		w = N
		x = aA
		y = f
		z = e
		A = L
		B = aq
		C = Y
		D = af
		E = aL
		F = J
		G = K
		I = i
		H = 22
		goto a
	}
	ih = t8
	goto hA
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cR + 1
	mH = cR * 20
	mI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cS = mH + mI
	*(*int32)(unsafe.Add(a, uint32(cS)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(cS)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(cS)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(cS)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(cS))) = 29
	mJ = cS
	mK = mH
	mL = mI
	goto dm
do:
	mN = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ud = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ek = base.B2i32(mN < ud)
	fX = mN
	goto dp
dq:
	mO = ue
	goto dr
ds:
	uf = m.G1
	if base.B2i32(uf == 0)|base.B2i32(h == 23) != 0 {
		goto hB
	}
	ij = fX
hC:
	ui = m.G1
	if ui == 0 {
		ar = ae
		ag = ao
		gj = fV
		et = fW
		iF = ek
		X = bo
		ah = ij
		goto z
	}
	el = ij
	goto dt
hB:
	ii = 0
	m.StepsLeft = c - 1
	ug = Fn1852(m, b, 9, ii, ii, ii)
	a = m.M
	c = m.StepsLeft
	uh = m.G1
	if uh == 1 {
		j = d
		k = ae
		l = g
		n = ao
		o = fV
		p = fW
		q = ek
		r = b
		s = O
		t = ap
		u = R
		v = bo
		w = N
		x = aA
		y = f
		z = e
		A = L
		B = aq
		C = Y
		D = af
		E = fX
		F = J
		G = K
		I = i
		H = 23
		goto a
	}
	ij = ug
	goto hC
du:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = el + 1
	mP = el * 20
	mQ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	em = mP + mQ
	pi = 0
	*(*int64)(unsafe.Add(a, uint32(em)+1)) = pi
	uk = 9
	*(*uint8)(unsafe.Add(a, uint32(em))) = uint8(uk)
	*(*int64)(unsafe.Add(a, uint32(em)+9)) = pi
	*(*int32)(unsafe.Add(a, uint32(em)+16)) = 0
	ar = ae
	ag = ao
	gj = em
	et = mP
	iF = mQ
	X = bo
	ah = el
	goto z
dw:
	if N != 0 {
		ix = ae
		iy = ao
		iz = fY
		goto dG
	}
	um = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+7)))
	fZ = base.B2i32(um&2 == 0)
	goto dx
dy:
	if fZ != 0 {
		ir = ae
		ep = fZ
		eq = fY
		goto y
	}
	uo = *(*int32)(unsafe.Add(a, uint32(b)))
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(uo)+83)))
	if mR != 0 {
		goto hD
	}
	mS = *(*int32)(unsafe.Add(a, uint32(b)+104))
	up = *(*int32)(unsafe.Add(a, uint32(ae)+44))
	ik = mS
	mT = mS + up*20
hE:
	f0 = *(*int32)(unsafe.Add(a, uint32(mT)+12))
	mU = base.B2i32(f0 <= 0)
	if f0 <= 0 {
		ir = mU
		ep = ik
		eq = f0
		goto y
	}
	il = mU
	im = ik
	f1 = f0
	goto dz
hD:
	ik = mR
	mT = 18698504
	goto hE
dA:
	mV = 0
	ur = m.G1
	if ur == 2 {
		goto hF
	}
	bK = b
	f2 = 65
	f3 = f1
	f4 = g
	f5 = O
	f6 = R
	in = mV
hG:
	uD = m.G1
	if uD == 2 {
		goto hH
	}
	mW = mV
hI:
	uK = m.G1
	uL = m.G1
	if uL != 0 {
		goto hJ
	}
	mX = *(*int32)(unsafe.Add(a, uint32(bK)+108))
	uM = *(*int32)(unsafe.Add(a, uint32(bK)+112))
	eo = mX
	mY = base.B2i32(mX < uM)
hK:
	if mY != 0 {
		goto hL
	}
	mZ = 1
hM:
	if mZ != 0 {
		goto hN
	}
	ip = bK
hO:
	uR = m.G1
	if uR == 0 {
		goto hP
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	u4 = m.G1
	if u4 == 1 {
		j = d
		k = il
		l = g
		n = im
		o = f1
		p = cT
		q = cU
		r = b
		s = O
		t = ap
		u = R
		v = en
		w = N
		x = aA
		y = f
		z = e
		A = L
		B = aq
		C = Y
		D = af
		E = cV
		F = J
		G = K
		I = i
		H = 24
		goto a
	}
	m1 = iq
	goto dB
hF:
	us = m.G2
	ut = m.G2
	uu = *(*int32)(unsafe.Add(a, uint32(ut)))
	*(*int32)(unsafe.Add(a, uint32(us))) = uu - 28
	uv = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(uv)))
	uw = *(*int32)(unsafe.Add(a, uint32(bJ)))
	ux = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	uy = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	uz = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	uA = *(*int32)(unsafe.Add(a, uint32(bJ)+16))
	uB = *(*int32)(unsafe.Add(a, uint32(bJ)+20))
	uC = *(*int32)(unsafe.Add(a, uint32(bJ)+24))
	bK = uw
	f2 = ux
	f3 = uy
	f4 = uz
	f5 = uA
	f6 = uB
	in = uC
	goto hG
hQ:
	uV = m.G2
	uW = *(*int32)(unsafe.Add(a, uint32(uV)))
	*(*int32)(unsafe.Add(a, uint32(uW))) = 0
	uX = m.G2
	uY = m.G2
	uZ = *(*int32)(unsafe.Add(a, uint32(uY)))
	*(*int32)(unsafe.Add(a, uint32(uX))) = uZ + 4
	u0 = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(u0)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bK
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = f2
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = f3
	*(*int32)(unsafe.Add(a, uint32(bM)+12)) = f4
	*(*int32)(unsafe.Add(a, uint32(bM)+16)) = f5
	*(*int32)(unsafe.Add(a, uint32(bM)+20)) = f6
	*(*int32)(unsafe.Add(a, uint32(bM)+24)) = eo
	u1 = m.G2
	u2 = m.G2
	u3 = *(*int32)(unsafe.Add(a, uint32(u2)))
	*(*int32)(unsafe.Add(a, uint32(u1))) = u3 + 28
	iq = 0
	goto p
hH:
	uE = m.G2
	uF = m.G2
	uG = *(*int32)(unsafe.Add(a, uint32(uF)))
	*(*int32)(unsafe.Add(a, uint32(uE))) = uG - 4
	uH = m.G2
	uI = *(*int32)(unsafe.Add(a, uint32(uH)))
	uJ = *(*int32)(unsafe.Add(a, uint32(uI)))
	mW = uJ
	goto hI
hJ:
	eo = in
	mY = in
	goto hK
hL:
	mZ = uK
	goto hM
hN:
	uN = m.G1
	m0 = 0
	if base.B2i32(uN == m0)|base.B2i32(mW == m0) != 0 {
		goto hR
	}
	io = bK
hS:
	uQ = m.G1
	if uQ == 0 {
		goto hT
	}
	ip = io
	goto hO
hR:
	m.StepsLeft = c - 1
	uO = Fn1840(m, bK, f2, f3, f4, f5, f6)
	a = m.M
	c = m.StepsLeft
	uP = m.G1
	if uP == 1 {
		goto hQ
	}
	io = uO
	goto hS
hT:
	iq = io
	goto p
hP:
	*(*int32)(unsafe.Add(a, uint32(ip)+108)) = eo + 1
	uS = *(*int32)(unsafe.Add(a, uint32(ip)+104))
	bL = uS + eo*20
	*(*int32)(unsafe.Add(a, uint32(bL)+16)) = f6
	*(*int32)(unsafe.Add(a, uint32(bL)+12)) = f5
	*(*int32)(unsafe.Add(a, uint32(bL)+8)) = f4
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = f3
	uT = 0
	*(*uint16)(unsafe.Add(a, uint32(bL)+2)) = uint16(uT)
	*(*uint8)(unsafe.Add(a, uint32(bL))) = uint8(f2)
	uU = 253
	*(*uint8)(unsafe.Add(a, uint32(bL)+1)) = uint8(uU)
	iq = eo
	goto p
dC:
	u6 = *(*int32)(unsafe.Add(a, uint32(av)+4))
	f7 = u6
	goto dD
dE:
	m2 = 0
	u8 = m.G1
	if u8 == 2 {
		goto hU
	}
	bO = b
	f8 = 27
	f9 = f7
	ga = g
	gb = O
	gc = R
	is = m2
hV:
	vk = m.G1
	if vk == 2 {
		goto hW
	}
	m3 = m2
hX:
	vr = m.G1
	vs = m.G1
	if vs != 0 {
		goto hY
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(bO)+108))
	vt = *(*int32)(unsafe.Add(a, uint32(bO)+112))
	er = m4
	m5 = base.B2i32(m4 < vt)
hZ:
	if m5 != 0 {
		goto h0
	}
	m6 = 1
h1:
	if m6 != 0 {
		goto h2
	}
	iu = bO
h3:
	vy = m.G1
	if vy == 0 {
		goto h4
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	vL = m.G1
	if vL == 1 {
		j = d
		k = f7
		l = g
		n = ep
		o = eq
		p = cT
		q = cU
		r = b
		s = O
		t = ap
		u = R
		v = en
		w = N
		x = aA
		y = f
		z = e
		A = L
		B = aq
		C = Y
		D = af
		E = cV
		F = J
		G = K
		I = i
		H = 25
		goto a
	}
	iw = iv
	goto dF
hU:
	u9 = m.G2
	va = m.G2
	vb = *(*int32)(unsafe.Add(a, uint32(va)))
	*(*int32)(unsafe.Add(a, uint32(u9))) = vb - 28
	vc = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(vc)))
	vd = *(*int32)(unsafe.Add(a, uint32(bN)))
	ve = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	vf = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	vg = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	vh = *(*int32)(unsafe.Add(a, uint32(bN)+16))
	vi = *(*int32)(unsafe.Add(a, uint32(bN)+20))
	vj = *(*int32)(unsafe.Add(a, uint32(bN)+24))
	bO = vd
	f8 = ve
	f9 = vf
	ga = vg
	gb = vh
	gc = vi
	is = vj
	goto hV
h5:
	vC = m.G2
	vD = *(*int32)(unsafe.Add(a, uint32(vC)))
	*(*int32)(unsafe.Add(a, uint32(vD))) = 0
	vE = m.G2
	vF = m.G2
	vG = *(*int32)(unsafe.Add(a, uint32(vF)))
	*(*int32)(unsafe.Add(a, uint32(vE))) = vG + 4
	vH = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(vH)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bO
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = f8
	*(*int32)(unsafe.Add(a, uint32(bQ)+8)) = f9
	*(*int32)(unsafe.Add(a, uint32(bQ)+12)) = ga
	*(*int32)(unsafe.Add(a, uint32(bQ)+16)) = gb
	*(*int32)(unsafe.Add(a, uint32(bQ)+20)) = gc
	*(*int32)(unsafe.Add(a, uint32(bQ)+24)) = er
	vI = m.G2
	vJ = m.G2
	vK = *(*int32)(unsafe.Add(a, uint32(vJ)))
	*(*int32)(unsafe.Add(a, uint32(vI))) = vK + 28
	iv = 0
	goto q
hW:
	vl = m.G2
	vm = m.G2
	vn = *(*int32)(unsafe.Add(a, uint32(vm)))
	*(*int32)(unsafe.Add(a, uint32(vl))) = vn - 4
	vo = m.G2
	vp = *(*int32)(unsafe.Add(a, uint32(vo)))
	vq = *(*int32)(unsafe.Add(a, uint32(vp)))
	m3 = vq
	goto hX
hY:
	er = is
	m5 = is
	goto hZ
h0:
	m6 = vr
	goto h1
h2:
	vu = m.G1
	m7 = 0
	if base.B2i32(vu == m7)|base.B2i32(m3 == m7) != 0 {
		goto h6
	}
	it = bO
h7:
	vx = m.G1
	if vx == 0 {
		goto h8
	}
	iu = it
	goto h3
h6:
	m.StepsLeft = c - 1
	vv = Fn1840(m, bO, f8, f9, ga, gb, gc)
	a = m.M
	c = m.StepsLeft
	vw = m.G1
	if vw == 1 {
		goto h5
	}
	it = vv
	goto h7
h8:
	iv = it
	goto q
h4:
	*(*int32)(unsafe.Add(a, uint32(iu)+108)) = er + 1
	vz = *(*int32)(unsafe.Add(a, uint32(iu)+104))
	bP = vz + er*20
	*(*int32)(unsafe.Add(a, uint32(bP)+16)) = gc
	*(*int32)(unsafe.Add(a, uint32(bP)+12)) = gb
	*(*int32)(unsafe.Add(a, uint32(bP)+8)) = ga
	*(*int32)(unsafe.Add(a, uint32(bP)+4)) = f9
	vA = 0
	*(*uint16)(unsafe.Add(a, uint32(bP)+2)) = uint16(vA)
	*(*uint8)(unsafe.Add(a, uint32(bP))) = uint8(f8)
	vB = 253
	*(*uint8)(unsafe.Add(a, uint32(bP)+1)) = uint8(vB)
	iv = er
	goto q
dH:
	vO = *(*int32)(unsafe.Add(a, uint32(av)+4))
	gd = vO
	goto dI
dJ:
	iA = 0
	vQ = m.G1
	if vQ == 2 {
		goto h9
	}
	bS = b
	ge = 28
	gf = gd
	gg = iA
	gh = O
	gi = R
	iB = iA
ia:
	v2 = m.G1
	if v2 == 2 {
		goto ib
	}
	m8 = iA
ic:
	v9 = m.G1
	wa = m.G1
	if wa != 0 {
		goto id
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(bS)+108))
	wb = *(*int32)(unsafe.Add(a, uint32(bS)+112))
	es = m9
	na = base.B2i32(m9 < wb)
ie:
	if na != 0 {
		goto ig
	}
	nb = 1
ih:
	if nb != 0 {
		goto ii
	}
	iD = bS
ij:
	wg = m.G1
	if wg == 0 {
		goto ik
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	wt = m.G1
	if wt == 1 {
		j = d
		k = ix
		l = g
		n = iy
		o = iz
		p = cT
		q = cU
		r = b
		s = O
		t = ap
		u = R
		v = gd
		w = N
		x = aA
		y = f
		z = e
		A = L
		B = aq
		C = Y
		D = af
		E = cV
		F = J
		G = K
		I = i
		H = 26
		goto a
	}
	nd = iE
	goto dK
h9:
	vR = m.G2
	vS = m.G2
	vT = *(*int32)(unsafe.Add(a, uint32(vS)))
	*(*int32)(unsafe.Add(a, uint32(vR))) = vT - 28
	vU = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(vU)))
	vV = *(*int32)(unsafe.Add(a, uint32(bR)))
	vW = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	vX = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	vY = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	vZ = *(*int32)(unsafe.Add(a, uint32(bR)+16))
	v0 = *(*int32)(unsafe.Add(a, uint32(bR)+20))
	v1 = *(*int32)(unsafe.Add(a, uint32(bR)+24))
	bS = vV
	ge = vW
	gf = vX
	gg = vY
	gh = vZ
	gi = v0
	iB = v1
	goto ia
il:
	wk = m.G2
	wl = *(*int32)(unsafe.Add(a, uint32(wk)))
	*(*int32)(unsafe.Add(a, uint32(wl))) = 0
	wm = m.G2
	wn = m.G2
	wo = *(*int32)(unsafe.Add(a, uint32(wn)))
	*(*int32)(unsafe.Add(a, uint32(wm))) = wo + 4
	wp = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(wp)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bS
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = ge
	*(*int32)(unsafe.Add(a, uint32(bU)+8)) = gf
	*(*int32)(unsafe.Add(a, uint32(bU)+12)) = gg
	*(*int32)(unsafe.Add(a, uint32(bU)+16)) = gh
	*(*int32)(unsafe.Add(a, uint32(bU)+20)) = gi
	*(*int32)(unsafe.Add(a, uint32(bU)+24)) = es
	wq = m.G2
	wr = m.G2
	ws = *(*int32)(unsafe.Add(a, uint32(wr)))
	*(*int32)(unsafe.Add(a, uint32(wq))) = ws + 28
	iE = 0
	goto r
ib:
	v3 = m.G2
	v4 = m.G2
	v5 = *(*int32)(unsafe.Add(a, uint32(v4)))
	*(*int32)(unsafe.Add(a, uint32(v3))) = v5 - 4
	v6 = m.G2
	v7 = *(*int32)(unsafe.Add(a, uint32(v6)))
	v8 = *(*int32)(unsafe.Add(a, uint32(v7)))
	m8 = v8
	goto ic
id:
	es = iB
	na = iB
	goto ie
ig:
	nb = v9
	goto ih
ii:
	wc = m.G1
	nc = 0
	if base.B2i32(wc == nc)|base.B2i32(m8 == nc) != 0 {
		goto im
	}
	iC = bS
in:
	wf = m.G1
	if wf == 0 {
		goto io
	}
	iD = iC
	goto ij
im:
	m.StepsLeft = c - 1
	wd = Fn1840(m, bS, ge, gf, gg, gh, gi)
	a = m.M
	c = m.StepsLeft
	we = m.G1
	if we == 1 {
		goto il
	}
	iC = wd
	goto in
io:
	iE = iC
	goto r
ik:
	*(*int32)(unsafe.Add(a, uint32(iD)+108)) = es + 1
	wh = *(*int32)(unsafe.Add(a, uint32(iD)+104))
	bT = wh + es*20
	*(*int32)(unsafe.Add(a, uint32(bT)+16)) = gi
	*(*int32)(unsafe.Add(a, uint32(bT)+12)) = gh
	*(*int32)(unsafe.Add(a, uint32(bT)+8)) = gg
	*(*int32)(unsafe.Add(a, uint32(bT)+4)) = gf
	wi = 0
	*(*uint16)(unsafe.Add(a, uint32(bT)+2)) = uint16(wi)
	*(*uint8)(unsafe.Add(a, uint32(bT))) = uint8(ge)
	wj = 253
	*(*uint8)(unsafe.Add(a, uint32(bT)+1)) = uint8(wj)
	iE = es
	goto r
dL:
	gk = iF
	goto dM
dN:
	if gk != 0 {
		ev = gj
		bV = et
		ew = gk
		goto l
	}
	gl = *(*int32)(unsafe.Add(a, uint32(av)+12))
	ww = base.B2i32(gl == 0)
	if gl == 0 {
		ev = gl
		bV = et
		ew = ww
		goto l
	}
	ne = *(*int32)(unsafe.Add(a, uint32(b)+108))
	wx = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cW = gl
	cX = ne
	eu = base.B2i32(ne < wx)
	goto dO
dP:
	nf = wy
	goto dQ
dR:
	wz = m.G1
	if base.B2i32(wz == 0)|base.B2i32(h == 27) != 0 {
		goto ip
	}
	iG = eu
iq:
	wC = m.G1
	if wC == 0 {
		ev = cW
		bV = cX
		ew = iG
		goto l
	}
	ng = iG
	goto dS
ip:
	m.StepsLeft = c - 1
	wA = Fn1852(m, b, 52, cW, g, 0)
	a = m.M
	c = m.StepsLeft
	wB = m.G1
	if wB == 1 {
		j = d
		k = ar
		l = g
		n = ag
		o = cW
		p = cX
		q = eu
		r = b
		s = O
		t = ap
		u = R
		v = X
		w = N
		x = aA
		y = f
		z = e
		A = L
		B = aq
		C = Y
		D = af
		E = ah
		F = J
		G = K
		I = i
		H = 27
		goto a
	}
	iG = wA
	goto iq
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cX + 1
	nh = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cY = nh + cX*20
	ni = 0
	*(*int32)(unsafe.Add(a, uint32(cY)+16)) = ni
	*(*int32)(unsafe.Add(a, uint32(cY)+12)) = ni
	*(*int32)(unsafe.Add(a, uint32(cY)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(cY)+4)) = cW
	*(*int32)(unsafe.Add(a, uint32(cY))) = 52
	nj = cY
	nk = nh
	goto dU
dV:
	if N != 0 {
		gm = ev
		gn = bV
		iI = ew
		goto A
	}
	nl = *(*int32)(unsafe.Add(a, uint32(b)+108))
	wF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cZ = nl
	ex = base.B2i32(nl < wF)
	goto dW
dX:
	nm = wG
	goto dY
dZ:
	wH = m.G1
	if base.B2i32(wH == 0)|base.B2i32(h == 28) != 0 {
		goto ir
	}
	iH = ex
is:
	wK = m.G1
	if wK == 0 {
		gm = cZ
		gn = bV
		iI = iH
		goto A
	}
	no = iH
	goto d0
ir:
	nn = 0
	m.StepsLeft = c - 1
	wI = Fn1852(m, b, 9, nn, g, nn)
	a = m.M
	c = m.StepsLeft
	wJ = m.G1
	if wJ == 1 {
		j = d
		k = ar
		l = g
		n = ag
		o = cZ
		p = bV
		q = ex
		r = b
		s = O
		t = ap
		u = R
		v = X
		w = N
		x = aA
		y = f
		z = e
		A = L
		B = aq
		C = Y
		D = af
		E = ah
		F = J
		G = K
		I = i
		H = 28
		goto a
	}
	iH = wI
	goto is
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cZ + 1
	np = cZ * 20
	nq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ey = np + nq
	nr = 0
	*(*int32)(unsafe.Add(a, uint32(ey)+16)) = nr
	*(*int32)(unsafe.Add(a, uint32(ey)+12)) = nr
	*(*int32)(unsafe.Add(a, uint32(ey)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(ey))) = 9
	ns = ey
	nt = np
	nu = nq
	goto d2
d3:
	gp = iI
	goto d4
d5:
	if gp != 0 {
		iK = gm
		bW = gn
		iL = gp
		c2 = N
		goto B
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	wO = *(*int32)(unsafe.Add(a, uint32(iJ)+64))
	nv = *(*int32)(unsafe.Add(a, uint32(iJ)+68))
	c0 = iJ
	c1 = af ^ -1
	ez = base.B2i32(0 <= wO+nv)
	gq = nv
	goto d6
d7:
	nw = wP
	goto d8
d9:
	wQ = m.G1
	if base.B2i32(wQ == 0)|base.B2i32(h == 29) != 0 {
		goto it
	}
iu:
	wS = m.G1
	if wS == 0 {
		iK = c0
		bW = c1
		iL = ez
		c2 = gq
		goto B
	}
	goto ea
it:
	m.StepsLeft = c - 1
	Fn2431(m, c0, b, c1)
	a = m.M
	c = m.StepsLeft
	wR = m.G1
	if wR == 1 {
		j = d
		k = ar
		l = g
		n = ag
		o = c0
		p = c1
		q = ez
		r = b
		s = O
		t = ap
		u = R
		v = X
		w = gq
		x = aA
		y = f
		z = e
		A = L
		B = aq
		C = Y
		D = af
		E = ah
		F = J
		G = K
		I = i
		H = 29
		goto a
	}
	goto iu
eb:
	wU = *(*int32)(unsafe.Add(a, uint32(c0)+72))
	nx = wU + c1<<2
	ny = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(nx))) = ny
	nz = ny
	nA = nx
	goto ec
ed:
	wW = *(*int32)(unsafe.Add(a, uint32(b)+112))
	wX = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bp = wW
	gr = base.B2i32(R != 1)
	bX = wX
	goto ee
ef:
	if gr != 0 {
		iO = gr
		c4 = bX
		gt = J
		goto C
	}
	wZ = base.B2i32(Y != 4)
	if Y != 4 {
		iO = wZ
		c4 = bX
		gt = J
		goto C
	}
	eA = base.B2i32(bX < bp)
	goto eg
eh:
	if eA != 0 {
		eB = bX
		nB = J
		goto em
	}
	gs = 0
	goto ei
ej:
	m.StepsLeft = c - 1
	w2 = Fn1852(m, b, 31, X, g, 0)
	a = m.M
	c = m.StepsLeft
	w3 = m.G1
	if w3 == 1 {
		j = d
		k = ar
		l = g
		n = ag
		o = bp
		p = bW
		q = eA
		r = b
		s = O
		t = ap
		u = R
		v = X
		w = c2
		x = bX
		y = f
		z = e
		A = L
		B = aq
		C = Y
		D = af
		E = ah
		F = gs
		G = K
		I = i
		H = 30
		goto a
	}
	iM = w2
	goto ek
el:
	gz = bp
	gA = bW
	gB = eA
	bq = iM
	a4 = g
	br = gs
	goto m
en:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eB + 1
	iN = 0
	nC = eB * 20
	nD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	c3 = nC + nD
	*(*int32)(unsafe.Add(a, uint32(c3)+16)) = iN
	*(*int32)(unsafe.Add(a, uint32(c3)+12)) = iN
	*(*int32)(unsafe.Add(a, uint32(c3)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c3)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(c3))) = 31
	gz = c3
	gA = nC
	gB = nD
	bq = eB
	a4 = g
	br = iN
	goto m
eo:
	eC = iO
	goto ep
eq:
	nE = w6
	goto er
es:
	w8 = m.G1
	if base.B2i32(w8 == 0)|base.B2i32(h == 31) != 0 {
		goto iv
	}
	iP = c4
iw:
	xb = m.G1
	if xb == 0 {
		gv = bp
		gw = bW
		nL = eC
		gx = iP
		goto ew
	}
	gu = iP
	goto et
iv:
	m.StepsLeft = c - 1
	w9 = Fn1852(m, b, 35, X, g, 0)
	a = m.M
	c = m.StepsLeft
	xa = m.G1
	if xa == 1 {
		j = d
		k = ar
		l = g
		n = ag
		o = bp
		p = bW
		q = eC
		r = b
		s = O
		t = ap
		u = R
		v = X
		w = c2
		x = c4
		y = f
		z = e
		A = L
		B = aq
		C = Y
		D = af
		E = ah
		F = gt
		G = K
		I = i
		H = 31
		goto a
	}
	iP = w9
	goto iw
eu:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gu + 1
	nF = gu * 20
	nG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	c5 = nF + nG
	nH = 0
	*(*int32)(unsafe.Add(a, uint32(c5)+16)) = nH
	*(*int32)(unsafe.Add(a, uint32(c5)+12)) = nH
	*(*int32)(unsafe.Add(a, uint32(c5)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c5)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(c5))) = 35
	nI = c5
	nJ = nF
	nK = nG
	goto ev
ex:
	if 2 <= R {
		goto ix
	}
	gy = 0
	nP = base.B2i32(R <= gy)
	if R <= gy {
		or = gv
		gQ = gw
		c9 = nP
		da = ap
		db = R
		dc = c2
		b0 = gx
		dd = aq
		b1 = g
		de = af
		b2 = gy
		df = K
		goto e2
	}
	nQ = nP
	nR = g
	nS = gy
	goto ey
ix:
	nM = *(*int32)(unsafe.Add(a, uint32(d)+64))
	nN = 1
	nO = nM - nN
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = nO
	gz = gv
	gA = gw
	gB = nM
	bq = gx
	a4 = nO
	br = nN
	goto m
ez:
	nT = f
	nU = 8
	bs = d + 132
	goto eA
eC:
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if nZ == 0 {
		goto iy
	}
	n1 = nZ - 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(n1)
	xh = *(*int32)(unsafe.Add(a, uint32(bs+n1&255<<2)))
	n2 = xh
iz:
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if gD == 139 {
		gE = L
		gF = gD
		goto s
	}
	if gD == 176 {
		goto iA
	}
	n3 = gD
iB:
	eD = n3 & 255
	if eD != 177 {
		goto iC
	}
	n4 = L
iD:
	xk = *(*int32)(unsafe.Add(a, uint32(n4)+20))
	xl = *(*int32)(unsafe.Add(a, uint32(xk)))
	if xl < 2 {
		gE = L
		gF = eD
		goto s
	}
	xm = int32(*(*uint8)(unsafe.Add(a, uint32(L)+2)))
	if xm == 139 {
		goto iE
	}
	n5 = L
iF:
	xo = *(*int32)(unsafe.Add(a, uint32(n5)+20))
	xp = *(*int32)(unsafe.Add(a, uint32(a6+xo)))
	gE = xp
	gF = eD
s:
	xq = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+5)))
	ax = n2
	bt = gE
	gG = gF
	iQ = xq & 16
	goto eD
iy:
	xg = *(*int32)(unsafe.Add(a, uint32(d)+48))
	n0 = xg + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = n0
	n2 = n0
	goto iz
iA:
	xi = int32(*(*uint8)(unsafe.Add(a, uint32(L)+2)))
	n3 = xi
	goto iB
iC:
	if eD != 139 {
		gE = L
		gF = eD
		goto s
	}
	xj = *(*int32)(unsafe.Add(a, uint32(L)+20))
	n4 = xj
	goto iD
iE:
	xn = *(*int32)(unsafe.Add(a, uint32(L)+20))
	n5 = xn
	goto iF
eE:
	if iQ == 0 {
		goto iG
	}
	xs = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+5)))
	if xs&2 != 0 {
		goto iH
	}
	xt = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	xu = *(*int32)(unsafe.Add(a, uint32(xt)+20))
	gH = *(*int32)(unsafe.Add(a, uint32(a6+xu)))
	n6 = 0
	n7 = base.B2i32(gH == n6)
	if n7 == n6 {
		goto iI
	}
	n8 = n7
iJ:
	iS = n8
	gI = gH
	goto eF
iG:
	eE = gG
	c6 = bt
	goto n
iH:
	eE = gG
	c6 = bt
	goto n
iI:
	xv = int32(*(*uint8)(unsafe.Add(a, uint32(gH)+5)))
	iR = xv & 2
	if iR != 0 {
		eE = iR
		c6 = gH
		goto n
	}
	n8 = iR
	goto iJ
eG:
	m.StepsLeft = c - 1
	xx = Fn1876(m, d, bt)
	a = m.M
	c = m.StepsLeft
	xy = m.G1
	if xy == 1 {
		j = d
		k = ar
		l = g
		n = ag
		o = ax
		p = a5
		q = bt
		r = b
		s = O
		t = iS
		u = bY
		v = X
		w = gI
		x = bq
		y = f
		z = e
		A = L
		B = a6
		C = a4
		D = bs
		E = ah
		F = br
		G = gC
		I = i
		H = 32
		goto a
	}
	gJ = xx
	goto eH
eI:
	n9 = xz
	goto eJ
eL:
	m.StepsLeft = c - 1
	xB = Fn1876(m, d, c6)
	a = m.M
	c = m.StepsLeft
	xC = m.G1
	if xC == 1 {
		j = d
		k = ar
		l = g
		n = ag
		o = ax
		p = a5
		q = bt
		r = b
		s = O
		t = eE
		u = bY
		v = X
		w = c6
		x = bq
		y = f
		z = e
		A = L
		B = a6
		C = a4
		D = bs
		E = ah
		F = br
		G = gC
		I = i
		H = 33
		goto a
	}
	oa = xB
	goto eM
eN:
	oc = *(*int32)(unsafe.Add(a, uint32(b)+108))
	xE = *(*int32)(unsafe.Add(a, uint32(b)+112))
	xF = *(*int32)(unsafe.Add(a, uint32(a5)))
	gK = oc
	bZ = xF
	eF = base.B2i32(oc < xE)
	goto eO
eP:
	od = xG
	goto eQ
eR:
	xH = m.G1
	if base.B2i32(xH == 0)|base.B2i32(h == 34) != 0 {
		goto iK
	}
	iT = gK
iL:
	xK = m.G1
	if xK == 0 {
		oh = iT
		gM = eF
		goto eV
	}
	gL = iT
	goto eS
iK:
	m.StepsLeft = c - 1
	xI = Fn1852(m, b, 95, X, bZ, ax)
	a = m.M
	c = m.StepsLeft
	xJ = m.G1
	if xJ == 1 {
		j = d
		k = ar
		l = g
		n = ag
		o = ax
		p = a5
		q = gK
		r = b
		s = O
		t = c7
		u = bY
		v = X
		w = bZ
		x = bq
		y = f
		z = e
		A = L
		B = a6
		C = a4
		D = bs
		E = ah
		F = br
		G = eF
		I = i
		H = 34
		goto a
	}
	iT = xI
	goto iL
eT:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gL + 1
	oe = *(*int32)(unsafe.Add(a, uint32(b)+104))
	c8 = oe + gL*20
	*(*int32)(unsafe.Add(a, uint32(c8)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c8)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(c8)+8)) = bZ
	*(*int32)(unsafe.Add(a, uint32(c8)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(c8))) = 95
	of = c8
	og = oe
	goto eU
eW:
	xN = *(*int32)(unsafe.Add(a, uint32(a5)))
	gN = O + xN
	goto eX
eY:
	m.StepsLeft = c - 1
	xP = Fn2283(m, b, 53, gN, a4, ax, c7, -2)
	a = m.M
	c = m.StepsLeft
	xQ = m.G1
	if xQ == 1 {
		j = d
		k = ar
		l = g
		n = ag
		o = ax
		p = a5
		q = gN
		r = b
		s = O
		t = c7
		u = bY
		v = X
		w = bZ
		x = bq
		y = f
		z = e
		A = L
		B = a6
		C = a4
		D = bs
		E = ah
		F = br
		G = gM
		I = i
		H = 35
		goto a
	}
	goto eZ
e0:
	xS = base.B2i32(ax == 0)
	if ax == 0 {
		gO = xS
		gP = bZ
		goto J
	}
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	xT = base.B2i32(7 < uint32(eG))
	if 7 < uint32(eG) {
		gO = eG
		gP = xT
		goto J
	}
	oi = eG + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(oi)
	oj = bs + eG<<2
	*(*int32)(unsafe.Add(a, uint32(oj))) = ax
	gO = oj
	gP = oi
J:
	ok = a6 + 16
	ol = a5 + 4
	iU = bY - 1
	if iU != 0 {
		nV = ax
		a5 = ol
		nW = gO
		nX = c7
		bY = iU
		nY = gP
		a6 = ok
		gC = gM
		goto eB
	}
	om = ol
	on = gO
	oo = iU
	op = gP
	oq = ok
	goto e1
e3:
	os = *(*int32)(unsafe.Add(a, uint32(b)+108))
	xV = *(*int32)(unsafe.Add(a, uint32(b)+112))
	eH = base.B2i32(os < xV)
	dg = os
	goto e4
e5:
	ot = xW
	goto e6
e7:
	xX = m.G1
	if base.B2i32(xX == 0)|base.B2i32(h == 36) != 0 {
		goto iM
	}
	iV = eH
iN:
	x0 = m.G1
	if x0 == 0 {
		oA = iV
		iW = dg
		goto fb
	}
	ov = iV
	goto e8
iM:
	ou = 0
	m.StepsLeft = c - 1
	xY = Fn1852(m, b, 9, ou, ag, ou)
	a = m.M
	c = m.StepsLeft
	xZ = m.G1
	if xZ == 1 {
		j = d
		k = eH
		l = g
		n = ag
		o = dg
		p = gQ
		q = c9
		r = b
		s = O
		t = da
		u = db
		v = X
		w = dc
		x = b0
		y = f
		z = e
		A = L
		B = dd
		C = b1
		D = de
		E = ah
		F = b2
		G = df
		I = i
		H = 36
		goto a
	}
	iV = xY
	goto iN
e9:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dg + 1
	ow = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eI = ow + dg*20
	ox = 0
	*(*int32)(unsafe.Add(a, uint32(eI)+16)) = ox
	*(*int32)(unsafe.Add(a, uint32(eI)+12)) = ox
	*(*int32)(unsafe.Add(a, uint32(eI)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(eI))) = 9
	oy = ow
	oz = eI
	goto fa
fc:
	gR = oA
	goto fd
fe:
	if gR != 0 {
		i0 = gR
		i1 = iW
		i2 = gQ
		goto D
	}
	iX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x4 = *(*int32)(unsafe.Add(a, uint32(iX)+64))
	x5 = *(*int32)(unsafe.Add(a, uint32(iX)+68))
	eJ = base.B2i32(0 <= x4+x5)
	eK = iX
	eL = b1 ^ -1
	goto ff
fg:
	oB = x6
	goto fh
fi:
	x7 = m.G1
	if base.B2i32(x7 == 0)|base.B2i32(h == 37) != 0 {
		goto iO
	}
iP:
	x9 = m.G1
	if x9 == 0 {
		goto iQ
	}
	goto fj
iO:
	m.StepsLeft = c - 1
	Fn2431(m, eK, b, eL)
	a = m.M
	c = m.StepsLeft
	x8 = m.G1
	if x8 == 1 {
		j = d
		k = eJ
		l = g
		n = ag
		o = eK
		p = eL
		q = c9
		r = b
		s = O
		t = da
		u = db
		v = X
		w = dc
		x = b0
		y = f
		z = e
		A = L
		B = dd
		C = b1
		D = de
		E = ah
		F = b2
		G = df
		I = i
		H = 37
		goto a
	}
	goto iP
iQ:
	ya = *(*int32)(unsafe.Add(a, uint32(b)+108))
	oG = eJ
	b3 = ya
	goto fm
fk:
	yc = *(*int32)(unsafe.Add(a, uint32(eK)+72))
	oC = yc + eL<<2
	oD = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(oC))) = oD
	oE = oC
	oF = oD
	goto fl
fn:
	ye = *(*int32)(unsafe.Add(a, uint32(b)+112))
	eM = base.B2i32(b3 < ye)
	b4 = b0 + 1
	goto fo
fp:
	oH = yf
	goto fq
fr:
	yg = m.G1
	if base.B2i32(yg == 0)|base.B2i32(h == 38) != 0 {
		goto iR
	}
	iY = eM
iS:
	yj = m.G1
	if yj == 0 {
		oN = iY
		oO = b3
		goto fv
	}
	oI = iY
	goto fs
iR:
	m.StepsLeft = c - 1
	yh = Fn1852(m, b, 39, X, b4, 0)
	a = m.M
	c = m.StepsLeft
	yi = m.G1
	if yi == 1 {
		j = d
		k = eM
		l = g
		n = ag
		o = b3
		p = b4
		q = c9
		r = b
		s = O
		t = da
		u = db
		v = X
		w = dc
		x = b0
		y = f
		z = e
		A = L
		B = dd
		C = b1
		D = de
		E = ah
		F = b2
		G = df
		I = i
		H = 38
		goto a
	}
	iY = yh
	goto iS
ft:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b3 + 1
	oJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dh = oJ + b3*20
	oK = 0
	*(*int32)(unsafe.Add(a, uint32(dh)+16)) = oK
	*(*int32)(unsafe.Add(a, uint32(dh)+12)) = oK
	*(*int32)(unsafe.Add(a, uint32(dh)+8)) = b4
	*(*int32)(unsafe.Add(a, uint32(dh)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(dh))) = 39
	oL = oJ
	oM = dh
	goto fu
fw:
	oP = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ym = *(*int32)(unsafe.Add(a, uint32(b)+112))
	eN = base.B2i32(oP < ym)
	di = oP
	goto fx
fy:
	oQ = yn
	goto fz
fA:
	yo = m.G1
	if base.B2i32(yo == 0)|base.B2i32(h == 39) != 0 {
		goto iT
	}
	iZ = eN
iU:
	yr = m.G1
	if yr == 0 {
		i0 = iZ
		i1 = di
		i2 = b4
		goto D
	}
	oS = iZ
	goto fB
iT:
	oR = 0
	m.StepsLeft = c - 1
	yp = Fn1852(m, b, 9, oR, g, oR)
	a = m.M
	c = m.StepsLeft
	yq = m.G1
	if yq == 1 {
		j = d
		k = eN
		l = g
		n = ag
		o = di
		p = b4
		q = c9
		r = b
		s = O
		t = da
		u = db
		v = X
		w = dc
		x = b0
		y = f
		z = e
		A = L
		B = dd
		C = b1
		D = de
		E = ah
		F = b2
		G = df
		I = i
		H = 39
		goto a
	}
	iZ = yp
	goto iU
fC:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = di + 1
	oT = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eO = oT + di*20
	oU = 0
	*(*int32)(unsafe.Add(a, uint32(eO)+16)) = oU
	*(*int32)(unsafe.Add(a, uint32(eO)+12)) = oU
	*(*int32)(unsafe.Add(a, uint32(eO)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(eO))) = 9
	oV = oT
	oW = eO
	goto fD
fE:
	oX = *(*int32)(unsafe.Add(a, uint32(b)+108))
	yu = *(*int32)(unsafe.Add(a, uint32(b)))
	oY = int32(*(*uint8)(unsafe.Add(a, uint32(yu)+83)))
	if oY == 0 {
		goto iV
	}
	o0 = oY
	i3 = 18698504
iW:
	*(*int32)(unsafe.Add(a, uint32(i3)+8)) = oX
	o1 = o0
	o2 = i3
	o3 = oX
	goto fF
iV:
	oZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	o0 = oZ
	i3 = oZ + ah*20
	goto iW
fG:
	yw = *(*int32)(unsafe.Add(a, uint32(d)))
	o4 = yw
	goto fH
fJ:
	gS = o5
	goto fK
fL:
	if gS != 0 {
		cn = gS
		eP = ac
		goto i
	}
	dC = base.B2i32(ac == 0)
	goto fM
fN:
	if dC != 0 {
		i4 = dC
		goto E
	}
	yA = *(*int32)(unsafe.Add(a, uint32(ac)+380))
	if uint32(yA) <= uint32(f) {
		goto iX
	}
	yB = *(*int32)(unsafe.Add(a, uint32(ac)+372))
	if uint32(yB) <= uint32(f) {
		goto iY
	}
	yD = *(*int32)(unsafe.Add(a, uint32(ac)+376))
	if !(uint32(f) < uint32(yD)) {
		yE = *(*int32)(unsafe.Add(a, uint32(ac)+360))
		*(*int32)(unsafe.Add(a, uint32(f))) = yE
		*(*int32)(unsafe.Add(a, uint32(ac)+360)) = f
		cn = dC
		eP = ac
		goto i
	}
iX:
	o6 = *(*int32)(unsafe.Add(a, uint32(ac)+552))
	o7 = base.B2i32(o6 == 0)
	if o6 == 0 {
		i4 = o7
		goto E
	}
	gT = o7
	goto fO
iY:
	yC = *(*int32)(unsafe.Add(a, uint32(ac)+368))
	*(*int32)(unsafe.Add(a, uint32(f))) = yC
	*(*int32)(unsafe.Add(a, uint32(ac)+368)) = f
	cn = dC
	eP = ac
	goto i
fP:
	m.StepsLeft = c - 1
	Fn1657(m, ac, f)
	a = m.M
	c = m.StepsLeft
	yG = m.G1
	if yG == 1 {
		j = d
		k = gT
		l = b5
		n = b6
		o = ac
		p = b7
		q = b8
		r = b9
		s = ca
		t = cb
		u = cc
		v = cd
		w = ce
		x = cf
		y = f
		z = e
		A = cg
		B = ch
		C = ci
		D = cj
		E = ck
		F = cl
		G = cm
		I = i
		H = 40
		goto a
	}
	goto fQ
fR:
	yJ = *(*int32)(unsafe.Add(a, _consts[5]))
	gU = base.B2i32(yJ == 0)
	goto fS
fT:
	if gU != 0 {
		pa = gU
		i6 = ac
		goto fZ
	}
	yL = *(*int32)(unsafe.Add(a, _consts[6]))
	gV = yL
	goto fU
fV:
	m.StepsLeft = c - 1
	yN = m.T0[gV].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	c = m.StepsLeft
	yO = m.G1
	if yO == 1 {
		j = d
		k = gV
		l = b5
		n = b6
		o = ac
		p = b7
		q = b8
		r = b9
		s = ca
		t = cb
		u = cc
		v = cd
		w = ce
		x = cf
		y = f
		z = e
		A = cg
		B = ch
		C = ci
		D = cj
		E = ck
		F = cl
		G = cm
		I = i
		H = 41
		goto a
	}
	i5 = yN
	goto fW
fX:
	yQ = 18698088
	yR = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, _consts[7])) = yR - i5
	yS = 18698124
	yT = *(*int32)(unsafe.Add(a, _consts[8]))
	o8 = yT - 1
	*(*int32)(unsafe.Add(a, _consts[8])) = o8
	o9 = o8
	goto fY
f0:
	yV = *(*int32)(unsafe.Add(a, _consts[9]))
	gW = yV
	goto f1
f2:
	m.StepsLeft = c - 1
	m.T0[gW].(func(*base.Module, int32))(m, f)
	a = m.M
	c = m.StepsLeft
	yX = m.G1
	if yX == 1 {
		j = d
		k = gW
		l = b5
		n = b6
		o = i6
		p = b7
		q = b8
		r = b9
		s = ca
		t = cb
		u = cc
		v = cd
		w = ce
		x = cf
		y = f
		z = e
		A = cg
		B = ch
		C = ci
		D = cj
		E = ck
		F = cl
		G = cm
		I = i
		H = 42
		goto a
	}
	goto f3
f4:
	if e == 0 {
		goto d
	}
	pb = *(*int32)(unsafe.Add(a, uint32(d)))
	gX = base.B2i32(pb == 0)
	as = pb
	goto f5
f6:
	if gX != 0 {
		i8 = gX
		goto F
	}
	y0 = *(*int32)(unsafe.Add(a, uint32(as)+380))
	if uint32(y0) <= uint32(e) {
		goto iZ
	}
	y1 = *(*int32)(unsafe.Add(a, uint32(as)+372))
	if uint32(y1) <= uint32(e) {
		goto i0
	}
	y3 = *(*int32)(unsafe.Add(a, uint32(as)+376))
	if !(uint32(e) < uint32(y3)) {
		y4 = *(*int32)(unsafe.Add(a, uint32(as)+360))
		*(*int32)(unsafe.Add(a, uint32(e))) = y4
		*(*int32)(unsafe.Add(a, uint32(as)+360)) = e
		goto d
	}
iZ:
	pc = *(*int32)(unsafe.Add(a, uint32(as)+552))
	pd = base.B2i32(pc == 0)
	if pc == 0 {
		i8 = pd
		goto F
	}
	i7 = pd
	goto f7
i0:
	y2 = *(*int32)(unsafe.Add(a, uint32(as)+368))
	*(*int32)(unsafe.Add(a, uint32(e))) = y2
	*(*int32)(unsafe.Add(a, uint32(as)+368)) = e
	goto d
f8:
	m.StepsLeft = c - 1
	Fn1657(m, as, e)
	a = m.M
	c = m.StepsLeft
	y6 = m.G1
	if y6 == 1 {
		j = i7
		k = cn
		l = b5
		n = b6
		o = as
		p = b7
		q = b8
		r = b9
		s = ca
		t = cb
		u = cc
		v = cd
		w = ce
		x = cf
		y = f
		z = e
		A = cg
		B = ch
		C = ci
		D = cj
		E = ck
		F = cl
		G = cm
		I = i
		H = 43
		goto a
	}
	goto f9
ga:
	y9 = *(*int32)(unsafe.Add(a, _consts[5]))
	gY = base.B2i32(y9 == 0)
	goto gb
gc:
	if gY != 0 {
		pg = gY
		ph = as
		goto gi
	}
	zb = *(*int32)(unsafe.Add(a, _consts[6]))
	gZ = zb
	goto gd
ge:
	m.StepsLeft = c - 1
	zd = m.T0[gZ].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	c = m.StepsLeft
	ze = m.G1
	if ze == 1 {
		j = gZ
		k = cn
		l = b5
		n = b6
		o = as
		p = b7
		q = b8
		r = b9
		s = ca
		t = cb
		u = cc
		v = cd
		w = ce
		x = cf
		y = f
		z = e
		A = cg
		B = ch
		C = ci
		D = cj
		E = ck
		F = cl
		G = cm
		I = i
		H = 44
		goto a
	}
	i9 = zd
	goto gf
gg:
	zg = 18698088
	zh = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, _consts[7])) = zh - i9
	zi = 18698124
	zj = *(*int32)(unsafe.Add(a, _consts[8]))
	pe = zj - 1
	*(*int32)(unsafe.Add(a, _consts[8])) = pe
	pf = pe
	goto gh
gj:
	zl = *(*int32)(unsafe.Add(a, _consts[9]))
	ja = zl
	goto gk
gl:
	m.StepsLeft = c - 1
	m.T0[ja].(func(*base.Module, int32))(m, e)
	a = m.M
	c = m.StepsLeft
	zn = m.G1
	if zn == 1 {
		j = ja
		k = cn
		l = b5
		n = b6
		o = ph
		p = b7
		q = b8
		r = b9
		s = ca
		t = cb
		u = cc
		v = cd
		w = ce
		x = cf
		y = f
		z = e
		A = cg
		B = ch
		C = ci
		D = cj
		E = ck
		F = cl
		G = cm
		I = i
		H = 45
		goto a
	}
	goto d
gm:
	m.G0 = av + 16
	goto gn
}
func Fn2479(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aj, mY, mZ, m0, m1, m2, Z, m3, m4, m5, m6, m7, m8, m9, na, nb int32
	var nc, nd, ne, nf, ng, nh, ni, nj, nk, nl, nm, O, N, an, aR, hv int32
	var hw, hx, hy, aS, aT, a6, hz, hA, au, S, T, V, aa, ae, Y, nn int32
	var no, np, nq, nr, ns, nt, d, nu, nv, hB, nw, hC, hD, a7, do, I int32
	var fH, fI, R, nx, dp, hE, dq, ck, bg, ny, nz, nA, hF, nB, dr, nC int32
	var hG, nD, nE, aW, nF, nG, nH, hH, fJ, nI, nJ, hI, nK, fK, nL, hJ int32
	var ds, dt, B, nM, hK, du, cl, nN, fL, nO, nP, a8, fM, nQ, nR, fN int32
	var fO, fP, nS, cm, bH, hL, dv, nT, dw, hM, nU, hN, nV, dx, hO, fQ int32
	var dy, hP, fR, fS, fT, dz, hQ, cn, co, hR, cp, cq, bI, bJ, bK, bL int32
	var nW, dA, dB, hS, hT, cr, fU, dC, dD, dE, dF, dG, nX, hU, nY, nZ int32
	var fV, n0, hV, fW, cs, hW, hX, hY, hZ, n1, n2, n3, h0, h1, h2, h3 int32
	var dH, dI, av, dJ, bM, aw, n4, h4, n5, ct, dK, n6, h5, n7, fX, n8 int32
	var n9, fY, oa, dL, ob, h6, h7, cu, oc, h8, h9, ia, ib, bN, fZ, f0 int32
	var od, oe, dM, of, og, oh, dN, oi, cv, oj, ok, ol, om, on, bh, oo int32
	var op, oq, or, os, ot, ou, bi, f1, dO, cw, ic, id, f2, ov, ow, ox int32
	var oy, oz, oA, oB, f3, oC, oD, ie, oE, f4, dP, oF, oG, dQ, oH, ig int32
	var oI, oJ, f5, oK, oL, ih, oM, dR, f6, f7, oN, oO, ii, oP, oQ, oR int32
	var ij, ik, il, im, in, oS, oT, oU, oV, oW, oX, bj, oY, oZ, o0, o1 int32
	var io, o2, o3, o4, ip, o5, cx, cy, bO, ax, o6, iq, o7, o8, o9, f8 int32
	var pa, ir, pb, is, it, bP, iu, iv, iw, ix, dS, iy, aX, pc, pd, iz int32
	var pe, cz, cA, bQ, pf, iA, pg, ph, pi, f9, pj, iB, pk, iC, iD, bR int32
	var iE, iF, iG, iH, iI, a9, iJ, pl, iK, pm, pn, iL, iM, ga, po, iN int32
	var dT, ba, af, bb, ac, bc, pp, dU, pq, pr, ps, iO, pt, iP, iQ, iR int32
	var dV, pu, pv, pw, gb, px, py, dW, pz, pA, dX, pB, pC, pD, gc, pE int32
	var pF, pG, pH, pI, iS, iT, iU, gd, pJ, pK, dY, pL, pM, dZ, d0, pN int32
	var pO, iV, cB, ap, pP, d1, pQ, pR, pS, pT, pU, pV, iW, iX, ge, pW int32
	var pX, pY, gf, pZ, p0, d2, p1, p2, d3, p3, p4, p5, gg, p6, p7, p8 int32
	var p9, qa, iY, iZ, i0, gh, qb, qc, d4, qd, qe, qf, i1, i2, i3, i4 int32
	var gi, i5, d5, d6, i6, i7, i8, i9, qg, ja, jb, cC, jc, jd, je, jf int32
	var bk, aY, bl, bS, gj, gk, aq, cD, bT, bU, bV, bW, qh, d7, qi, jg int32
	var qj, qk, ql, qm, jh, qn, cE, cF, qo, ji, qp, qq, qr, qs, qt, qu int32
	var jj, jk, qv, bX, d8, cG, qw, cH, qx, qy, qz, jl, qA, qB, jm, jn int32
	var bY, d9, ea, qC, jo, qD, cI, eb, qE, jp, qF, jq, gl, qG, qH, gm int32
	var qI, ec, qJ, jr, qK, cJ, qL, js, jt, G, z, A, az, ed, ee, D int32
	var J, bZ, ef, eg, E, aA, qM, cK, ju, qN, jv, gn, qO, qP, jw, qQ int32
	var qR, jx, jy, qS, W, cL, ar, eh, ei, qT, jz, qU, qV, qW, gp, qX int32
	var ej, qY, jA, b0, jB, jC, jD, jE, bd, F, qZ, q0, ek, q1, jF, q2 int32
	var q3, c, q4, q5, q6, el, C, q7, q8, q9, gq, gr, U, ra, em, rb int32
	var rc, rd, re, rf, bm, rg, rh, ri, rj, rk, rl, rm, bn, gs, en, cM int32
	var jG, jH, gt, rn, ro, rp, rq, rr, rs, rt, gu, ru, rv, jI, rw, gv int32
	var eo, rx, ry, ep, rz, jJ, rA, rB, gw, rC, rD, jK, rE, eq, gx, gy int32
	var rF, rG, jL, rH, rI, rJ, jM, jN, jO, jP, jQ, rK, rL, rM, rN, rO int32
	var rP, bo, rQ, rR, rS, rT, rU, jR, jS, rV, jT, gz, be, rW, rX, rY int32
	var gA, rZ, jU, er, r0, jV, jW, b1, jX, cN, bp, jY, bq, jZ, r1, es int32
	var r2, j0, cO, r3, j1, r4, r5, r6, r7, j2, r8, r9, et, cP, sa, br int32
	var eu, j3, sb, ev, j4, j5, sc, gB, j6, gC, cQ, sd, se, sf, bs, sg int32
	var j7, cR, cS, bt, sh, si, sj, b2, sk, j8, j9, gD, ka, kb, sl, kc int32
	var sm, kd, ke, kf, gE, gF, gG, gH, sn, kg, kh, gI, ki, kj, kk, cT int32
	var ew, bf, bu, ak, al, am, so, sp, sq, kl, km, sr, kn, ko, ss, cU int32
	var b3, ex, st, kp, su, sv, sw, gJ, sx, ey, sy, kq, sz, cV, kr, ks int32
	var kt, ku, gK, ay, sA, kv, sB, ez, cW, sC, cX, kw, kx, gL, aB, sD int32
	var sE, ky, sF, kz, sG, cY, bv, eA, sH, kA, sI, sJ, sK, sL, kB, sM int32
	var eB, cZ, sN, sO, eC, sP, sQ, sR, gM, sS, sT, sU, sV, sW, kC, kD int32
	var kE, eD, sX, sY, c0, sZ, s0, s1, kF, kG, kH, s2, kI, s3, kJ, kK int32
	var s4, eE, b4, gN, s5, kL, s6, s7, s8, s9, ta, tb, kM, aU, aC, H int32
	var X, tc, td, eF, c1, te, tf, tg, bw, th, kN, ti, eG, eH, tj, eI int32
	var tk, tl, tm, gO, tn, to, kO, kP, kQ, c2, aD, tp, tq, eJ, kR, tr int32
	var kS, ts, tt, tu, kT, ad, tv, kU, eK, ag, tw, eL, tx, ty, tz, kV int32
	var tA, kW, kX, kY, eM, tB, tC, tD, gP, tE, tF, eN, tG, tH, eO, tI int32
	var tJ, tK, gQ, tL, tM, tN, tO, tP, kZ, k0, k1, gR, tQ, tR, eP, tS int32
	var tT, c3, b5, tU, tV, b6, tW, gS, eQ, k2, k3, k4, k5, gT, eR, eS int32
	var eT, b7, b8, b9, tX, tY, k6, aZ, tZ, t0, t1, t2, t3, t4, eU, ca int32
	var t5, k7, t6, t7, t8, t9, ua, eV, ub, uc, eW, ud, ue, uf, gU, ug int32
	var uh, ui, uj, uk, k8, k9, la, gV, ul, um, eX, un, uo, up, gW, gX int32
	var uq, L, lb, eY, gY, K, c4, c5, c6, eZ, c7, c8, c9, ur, us, e0 int32
	var lc, ld, gZ, le, ut, e1, g0, g1, uu, uv, uw, g2, ux, g3, uy, lf int32
	var lg, e2, e3, lh, uz, li, lj, lk, ll, lm, ln, lo, uA, lp, lq, lr int32
	var ls, lt, e4, e5, ah, g4, g5, ai, uB, lu, lv, lw, lx, ly, lz, aE int32
	var aF, bx, aV, by, bz, uC, uD, lA, da, a0, e6, uE, uF, e7, uG, uH int32
	var uI, lB, uJ, uK, lC, lD, lE, uL, e8, cb, uM, lF, uN, g6, uO, lG int32
	var uP, e9, fa, db, cc, cd, uQ, uR, uS, uT, g7, lH, uU, g8, uV, uW int32
	var fb, dc, fc, fd, uX, uY, uZ, u0, g9, ha, hb, hc, hd, he, u1, u2 int32
	var lI, lJ, lK, dd, aG, bA, a1, a2, a3, u3, u4, u5, lL, u6, de, fe int32
	var u7, lM, u8, lN, u9, va, hf, vb, ff, vc, lO, lP, vd, ce, lQ, lR int32
	var lS, df, fg, ve, vf, vg, fh, vh, vi, vj, lT, fi, fj, vk, lU, vl int32
	var lV, lW, vm, lX, vn, dg, cf, vo, lY, vp, hg, vq, vr, vs, vt, vu int32
	var bB, vv, vw, vx, vy, vz, vA, vB, a4, fk, fl, fm, fn, hh, lZ, vC int32
	var vD, vE, vF, vG, vH, vI, l4, vJ, vK, l5, vL, fo, l6, l7, vM, l8 int32
	var vN, vO, hi, vP, fp, vQ, vR, bC, hj, hk, vS, vT, vU, vV, l9, vW int32
	var vX, vY, vZ, v0, v1, v2, bD, v3, v4, v5, ma, v6, hl, v7, mb, v8 int32
	var mc, md, v9, cg, me, mf, mg, hm, wa, mh, hn, fq, mi, mj, mk, ml int32
	var mm, mn, ho, fr, fs, ft, fu, fv, fw, fx, wb, dh, wc, hp, wd, ch int32
	var we, wf, mo, mp, mq, as, ci, bE, ao, P, at, Q, aH, aI, aJ, aK int32
	var aL, aM, aN, wg, wh, fy, wi, mr, wj, fz, di, wk, ms, mt, hq, aO int32
	var wl, wm, mu, wn, mv, wo, dj, bF, wp, mw, wq, wr, ws, wt, wu, fA int32
	var wv, ww, fB, wx, wy, wz, hr, wA, wB, wC, wD, wE, mx, my, mz, fC int32
	var wF, wG, dk, wH, wI, wJ, mA, mB, wK, mC, wL, mD, mE, wM, dl, bG int32
	var fD, wN, mF, wO, wP, wQ, wR, wS, aP, a5, aQ, wT, wU, mG, wV, cj int32
	var mH, mI, wW, mJ, wX, wY, hs, wZ, ht, w0, mK, dm, mL, mM, mN, mO int32
	var mP, w1, w2, hu, w3, w4, w5, mQ, w6, w7, w8, fE, fF, fG, mR, mS int32
	var w9, mT, xa, xb, xc, xd, mU, xe, dn, xf, mV, xg, e, f, g, h int32
	var i, j, k, l, n, o, p, q, r, s, t, u, v, w, x, y int32
	var xh, xi, xj, xk, xl, xm, ab, xn, xo, xp int32
	var mW, mX int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = oO, pF, pH, p7, p9, rG, sT, sV, tM, tO, uh, uj, wB, wD, xa
	aj = 0
	mY = m.G1
	if mY == 2 {
		goto F
	}
	O = l0
	N = l1
	an = l2
	aR = l3
	hv = aj
	hw = aj
	hx = aj
	hy = aj
	aS = aj
	aT = aj
	a6 = aj
	hz = aj
	hA = aj
	au = aj
	S = aj
	T = aj
	V = aj
	aa = aj
	ae = aj
	Y = aj
G:
	nn = m.G1
	if nn == 2 {
		goto H
	}
	d = aj
I:
	nu = m.G1
	if nu == 0 {
		goto J
	}
	a7 = hv
	do = hw
	I = hx
	fH = hy
	fI = hz
	R = hA
K:
	nx = m.G1
	if nx == 0 {
		goto L
	}
	dq = do
	ck = fH
	bg = fI
M:
	ny = m.G1
	if ny == 0 {
		goto N
	}
	dr = dq
O:
	nC = m.G1
	hG = 0
	if base.B2i32(nC == hG)|base.B2i32(d == hG) != 0 {
		goto P
	}
	aW = a7
Q:
	nF = m.G1
	if nF == 0 {
		goto R
	}
	fJ = dr
S:
	nI = m.G1
	if base.B2i32(nI == 0)|base.B2i32(d == 1) != 0 {
		goto T
	}
	fK = fJ
U:
	nL = m.G1
	if nL == 0 {
		goto V
	}
	hJ = bg
W:
	ds = aW
	dt = fK
	B = hJ
h:
	nM = m.G1
	if nM == 0 {
		goto X
	}
	du = ds
	cl = dt
Y:
	nN = m.G1
	if nN == 0 {
		goto Z
	}
	fL = du
aa:
	nO = m.G1
	if nO == 0 {
		goto ab
	}
	cr = fL
	fU = cl
	dC = ck
	dD = aS
	dE = aT
	dF = a6
	dG = au
ac:
	nX = m.G1
	if base.B2i32(nX == 0)|base.B2i32(d == 2) != 0 {
		goto ad
	}
	fV = fU
ae:
	n0 = m.G1
	if n0 == 0 {
		goto af
	}
	hV = cr
	fW = fV
	cs = dC
	hW = dD
	hX = dE
	hY = dF
	hZ = dG
ag:
	n1 = m.G1
	if n1 == 0 {
		goto ah
	}
	h1 = aR
ai:
	h2 = h1
	h3 = hV
	dH = fW
	dI = cs
	av = hW
	dJ = hX
	bM = hY
	aw = hZ
aj:
	n4 = m.G1
	if n4 == 0 {
		goto ak
	}
	ct = h2
	dK = h3
al:
	n6 = m.G1
	if ct != 0 {
		goto am
	}
	h5 = 1
an:
	if h5 != 0 {
		goto ao
	}
	dL = dK
ap:
	ob = m.G1
	if ob == 0 {
		goto aq
	}
	h8 = ct
	h9 = dH
	ia = dI
ar:
	ib = h8
	bN = dL
	fZ = h9
	f0 = ia
as:
	od = m.G1
	if od == 0 {
		goto at
	}
	dM = ib
au:
	of = m.G1
	if of == 0 {
		goto av
	}
	dN = dM
aw:
	oi = m.G1
	if base.B2i32(oi == 0)|base.B2i32(d == 4) != 0 {
		goto ax
	}
ay:
	io = dN
az:
	o2 = m.G1
	if o2 == 0 {
		goto aA
	}
	cx = io
	cy = fZ
	bO = f0
	ax = dJ
aB:
	o6 = m.G1
	if cx != 0 {
		goto aC
	}
	iq = 1
aD:
	if iq != 0 {
		goto aE
	}
	ir = cx
aF:
	pb = m.G1
	if pb == 0 {
		goto aG
	}
	iv = ir
	iw = bO
	ix = bM
aH:
	dS = iv
	iy = iw
	aX = ix
aI:
	pc = m.G1
	if pc == 0 {
		goto aJ
	}
	cz = N
	cA = cy
	bQ = iy
aK:
	pf = m.G1
	if cz != 0 {
		goto aL
	}
	iA = 1
aM:
	if iA != 0 {
		goto aN
	}
	iB = cz
aO:
	pk = m.G1
	if pk == 0 {
		goto aP
	}
	iF = iB
	iG = dS
	iH = bQ
aQ:
	iI = iF
	a9 = iG
	iJ = iH
aR:
	pl = m.G1
	if pl == 0 {
		goto aS
	}
	dT = iI
	ba = an
	af = bN
	bb = cA
	ac = I
	bc = iJ
aT:
	pp = m.G1
	if pp == 0 {
		goto aU
	}
	dU = dT
aV:
	pq = m.G1
	if pq == 0 {
		goto aW
	}
	dV = dU
aX:
	pu = m.G1
	if base.B2i32(pu == 0)|base.B2i32(d == 7) != 0 {
		goto aY
	}
aZ:
	pw = m.G1
	if pw == 0 {
		dZ = dV
		d0 = ac
		goto i
	}
	gb = dV
t:
	px = m.G1
	if px == 0 {
		goto a0
	}
	dW = gb
a1:
	pz = m.G1
	if pz == 0 {
		goto a2
	}
	dX = dW
a3:
	pB = m.G1
	if base.B2i32(pB == 0)|base.B2i32(d == 8) != 0 {
		goto a4
	}
	gc = ac
a5:
	pE = m.G1
	if pE == 0 {
		goto a6
	}
	iT = dX
a7:
	iU = iT
	gd = gc
a8:
	pJ = m.G1
	if pJ == 0 {
		goto a9
	}
	dY = iU
ba:
	pL = m.G1
	if base.B2i32(pL == 0)|base.B2i32(d == 9) != 0 {
		goto bb
	}
bc:
	dZ = dY
	d0 = gd
i:
	pN = m.G1
	if pN == 0 {
		goto bd
	}
	iV = d0
be:
	cB = dZ
	ap = iV
bf:
	pP = m.G1
	if pP != 0 {
		goto bg
	}
	d1 = base.B2i32(ap == 0)
bh:
	pQ = m.G1
	if pQ == 0 {
		goto bi
	}
	ge = d1
bj:
	pW = m.G1
	if base.B2i32(pW == 0)|base.B2i32(d == 10) != 0 {
		goto bk
	}
bl:
	pY = m.G1
	if pY == 0 {
		goto b
	}
	gf = ge
u:
	pZ = m.G1
	if pZ == 0 {
		goto bm
	}
	d2 = gf
bn:
	p1 = m.G1
	if p1 == 0 {
		goto bo
	}
	d3 = d2
bp:
	p3 = m.G1
	if base.B2i32(p3 == 0)|base.B2i32(d == 11) != 0 {
		goto bq
	}
	gg = ap
br:
	p6 = m.G1
	if p6 == 0 {
		goto bs
	}
	iZ = d3
bt:
	i0 = iZ
	gh = gg
bu:
	qb = m.G1
	if qb == 0 {
		goto bv
	}
	d4 = i0
bw:
	qd = m.G1
	if base.B2i32(qd == 0)|base.B2i32(d == 12) != 0 {
		goto bx
	}
by:
	qf = m.G1
	if qf == 0 {
		goto b
	}
	i1 = d4
	i2 = cB
	i3 = ba
	i4 = a9
	gi = af
	i5 = bb
	d5 = gh
	d6 = bc
	i6 = av
	i7 = ax
	i8 = aX
	i9 = aw
bz:
	qg = m.G1
	if qg == 0 {
		goto bA
	}
	jd = i5
	je = d6
	jf = i8
bB:
	bk = i1
	aY = i2
	bl = i3
	bS = i4
	gj = gi
	gk = jd
	aq = d5
	cD = je
	bT = i6
	bU = i7
	bV = jf
	bW = i9
bC:
	qh = m.G1
	if qh == 0 {
		goto bD
	}
	d7 = gk
bE:
	qi = m.G1
	if qi == 0 {
		goto bF
	}
	cE = gj
	cF = d7
bG:
	qo = m.G1
	if cF != 0 {
		goto bH
	}
	ji = 1
bI:
	if ji != 0 {
		goto bJ
	}
bK:
	qs = m.G1
	if qs == 0 {
		goto bL
	}
	bX = cE
	d8 = cF
	cG = cD
bM:
	qw = m.G1
	if qw == 0 {
		goto bN
	}
	cH = d8
bO:
	qx = m.G1
	if base.B2i32(qx == 0)|base.B2i32(d == 14) != 0 {
		goto bP
	}
bQ:
	qz = m.G1
	if qz == 0 {
		bY = bX
		d9 = cH
		ea = cG
		goto j
	}
	jl = cH
bR:
	qA = m.G1
	if qA == 0 {
		goto bS
	}
	jn = jl
bT:
	bY = bX
	d9 = jn
	ea = cG
j:
	qC = m.G1
	if qC == 0 {
		goto bU
	}
	cI = d9
	eb = ea
bV:
	qE = m.G1
	if cI != 0 {
		goto bW
	}
	jp = 1
bX:
	if jp != 0 {
		goto bY
	}
	ec = eb
bZ:
	qJ = m.G1
	if qJ == 0 {
		goto b0
	}
	js = bY
	jt = cI
b1:
	G = bk
	z = aY
	A = bl
	az = bS
	ed = js
	ee = jt
	D = aq
	J = ec
	bZ = bT
	ef = bU
	eg = bV
	E = B
	aA = bW
k:
	qM = m.G1
	if qM == 0 {
		goto b2
	}
	W = ed
	cL = ee
	ar = ef
	eh = eg
	ei = ae
b3:
	qT = m.G1
	if cL != 0 {
		goto b4
	}
	jz = 1
b5:
	if jz != 0 {
		goto b6
	}
	ej = ei
b7:
	qY = m.G1
	if qY == 0 {
		goto b8
	}
	jC = cL
	jD = eh
b9:
	jE = jC
	bd = jD
	F = ej
ca:
	qZ = m.G1
	if qZ == 0 {
		goto cb
	}
	ek = jE
cc:
	q1 = m.G1
	if base.B2i32(q1 == 0)|base.B2i32(d == 17) != 0 {
		goto cd
	}
	c = bZ
ce:
	q4 = m.G1
	if q4 == 0 {
		goto cf
	}
	el = ek
	C = aa
cg:
	q7 = m.G1
	if q7 == 0 {
		goto ch
	}
	gr = el
	U = Y
ci:
	ra = m.G1
	if base.B2i32(ra == 0)|base.B2i32(d == 18) != 0 {
		goto cj
	}
ck:
	rU = m.G1
	if rU == 0 {
		goto cl
	}
	gz = gr
	be = V
cm:
	rW = m.G1
	if base.B2i32(rW == 0)|base.B2i32(d == 19) != 0 {
		goto cn
	}
	gA = gz
co:
	rZ = m.G1
	if rZ == 0 {
		goto cp
	}
	er = gA
cq:
	r0 = m.G1
	if r0 == 0 {
		goto cr
	}
	jV = bd
	jW = S
cs:
	b1 = az
	jX = er
	cN = ar
	bp = jV
	jY = aA
	bq = jW
	jZ = T
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r1 = m.G1
	if r1 == 0 {
		goto cu
	}
	br = jX
	eu = jY
	j3 = jZ
cv:
	sb = m.G1
	if sb == 0 {
		goto cw
	}
	gC = eu
	cQ = j3
cx:
	sd = m.G1
	if base.B2i32(sd == 0)|base.B2i32(d == 20) != 0 {
		goto cy
	}
	bs = br
cz:
	sg = m.G1
	if sg == 0 {
		goto cA
	}
	cR = bs
	cS = gC
	bt = cQ
l:
	sh = m.G1
	if base.B2i32(sh == 0)|base.B2i32(d == 21) != 0 {
		goto cB
	}
	b2 = cR
cC:
	sk = m.G1
	if sk == 0 {
		goto cD
	}
	j9 = cS
cE:
	gD = b2
	ka = j9
	kb = bt
cF:
	sl = m.G1
	if sl == 0 {
		goto cG
	}
	ke = b1
	kf = gD
cH:
	gE = ke
	gF = kf
	gG = ka
	gH = kb
cI:
	sn = m.G1
	if sn == 0 {
		goto cJ
	}
	ki = cN
	kj = bp
	kk = bq
cK:
	cT = gE
	ew = gF
	bf = ki
	bu = kj
	ak = gG
	al = kk
	am = gH
cL:
	so = m.G1
	if so == 0 {
		goto cM
	}
	cU = cT
	b3 = W
	ex = be
cN:
	st = m.G1
	if cU != 0 {
		goto cO
	}
	kp = 1
cP:
	if kp != 0 {
		goto cQ
	}
	ey = ex
cR:
	sy = m.G1
	if sy == 0 {
		goto cS
	}
	ks = cU
	kt = ew
cT:
	ku = ks
	gK = kt
	ay = ey
cU:
	sA = m.G1
	if sA == 0 {
		goto cV
	}
	ez = ku
	cW = b3
cW:
	sC = m.G1
	if sC == 0 {
		goto cX
	}
	cY = ez
	bv = cW
	eA = gK
cY:
	sH = m.G1
	if cY != 0 {
		goto cZ
	}
	kA = 1
c0:
	if kA != 0 {
		goto c1
	}
c2:
	sL = m.G1
	if sL == 0 {
		goto c3
	}
	eB = cY
	cZ = eA
c4:
	sN = m.G1
	if sN == 0 {
		goto c5
	}
	eC = eB
c6:
	sP = m.G1
	if base.B2i32(sP == 0)|base.B2i32(d == 24) != 0 {
		goto c7
	}
	gM = bv
c8:
	sS = m.G1
	if sS == 0 {
		goto c9
	}
	kD = eC
da:
	kE = kD
	eD = gM
db:
	sX = m.G1
	if sX == 0 {
		goto dc
	}
	c0 = kE
dd:
	sZ = m.G1
	if base.B2i32(sZ == 0)|base.B2i32(d == 25) != 0 {
		goto de
	}
df:
	s1 = m.G1
	if s1 == 0 {
		aU = c0
		aC = eD
		H = cZ
		X = ay
		goto c
	}
	kF = c0
	kG = eD
	kH = cZ
dg:
	s2 = m.G1
	if s2 == 0 {
		goto dh
	}
	eE = kF
	b4 = kG
	gN = kH
di:
	s5 = m.G1
	if eE != 0 {
		goto dj
	}
	kL = 1
dk:
	if kL != 0 {
		goto dl
	}
dm:
	s9 = m.G1
	if s9 == 0 {
		goto dn
	}
v:
	tb = m.G1
	if tb != 0 {
		goto do
	}
	kM = 0
dp:
	aU = eE
	aC = b4
	H = kM
	X = ay
c:
	tc = m.G1
	if tc == 0 {
		goto dq
	}
	eF = aU
	c1 = bu
dr:
	te = m.G1
	if base.B2i32(te == 0)|base.B2i32(d == 27) != 0 {
		goto ds
	}
	bw = bf
dt:
	th = m.G1
	if th == 0 {
		goto du
	}
	eG = eF
	eH = aC
dv:
	tj = m.G1
	if tj == 0 {
		goto dw
	}
	eI = eG
dx:
	tk = m.G1
	if base.B2i32(tk == 0)|base.B2i32(d == 28) != 0 {
		goto dy
	}
	gO = eI
dz:
	tn = m.G1
	if tn == 0 {
		goto dA
	}
	kO = eH
	kP = c1
dB:
	kQ = gO
	c2 = kO
	aD = kP
dC:
	tp = m.G1
	tq = m.G1
	if tq != 0 {
		goto dD
	}
	eJ = base.B2i32(bw == 0)
dE:
	if eJ != 0 {
		goto dF
	}
	kR = 1
dG:
	if kR != 0 {
		goto dH
	}
	ad = c2
dI:
	tv = m.G1
	if tv == 0 {
		goto dJ
	}
	eK = eJ
	ag = bw
dK:
	tw = m.G1
	if tw == 0 {
		goto dL
	}
	eL = eK
dM:
	tx = m.G1
	if tx == 0 {
		goto dN
	}
	eM = eL
dO:
	tB = m.G1
	if base.B2i32(tB == 0)|base.B2i32(d == 30) != 0 {
		goto dP
	}
dQ:
	tD = m.G1
	if tD == 0 {
		c3 = eM
		b5 = ad
		goto f
	}
	gP = eM
w:
	tE = m.G1
	if tE == 0 {
		goto dR
	}
	eN = gP
dS:
	tG = m.G1
	if tG == 0 {
		goto dT
	}
	eO = eN
dU:
	tI = m.G1
	if base.B2i32(tI == 0)|base.B2i32(d == 31) != 0 {
		goto dV
	}
	gQ = ad
dW:
	tL = m.G1
	if tL == 0 {
		goto dX
	}
	k0 = eO
dY:
	k1 = k0
	gR = gQ
dZ:
	tQ = m.G1
	if tQ == 0 {
		goto d0
	}
	eP = k1
d1:
	tS = m.G1
	if base.B2i32(tS == 0)|base.B2i32(d == 32) != 0 {
		goto d2
	}
d3:
	c3 = eP
	b5 = gR
f:
	tU = m.G1
	if tU == 0 {
		goto d4
	}
	b7 = c3
	b8 = b5
	b9 = ag
d5:
	tX = m.G1
	if tX == 0 {
		goto d6
	}
	eU = G
	ca = D
d7:
	t5 = m.G1
	if eU != 0 {
		goto d8
	}
	k7 = 1
d9:
	if k7 != 0 {
		goto ea
	}
eb:
	t9 = m.G1
	if t9 == 0 {
		goto ec
	}
	eV = eU
ed:
	ub = m.G1
	if ub == 0 {
		goto ee
	}
	eW = eV
ef:
	ud = m.G1
	if base.B2i32(ud == 0)|base.B2i32(d == 34) != 0 {
		goto eg
	}
	gU = ca
eh:
	ug = m.G1
	if ug == 0 {
		goto ei
	}
	k9 = eW
ej:
	la = k9
	gV = gU
ek:
	ul = m.G1
	if ul == 0 {
		goto el
	}
	eX = la
em:
	un = m.G1
	if base.B2i32(un == 0)|base.B2i32(d == 35) != 0 {
		goto en
	}
eo:
	up = m.G1
	if up == 0 {
		goto b
	}
	gW = eX
	gX = gV
ep:
	uq = m.G1
	if uq == 0 {
		goto eq
	}
	L = gW
	lb = b7
	eY = b8
	gY = H
	K = gX
	c4 = b9
	c5 = aD
	c6 = ak
	eZ = al
	c7 = am
	c8 = X
	c9 = U
er:
	ur = m.G1
	if ur == 0 {
		goto es
	}
	e1 = lb
	g0 = eY
	g1 = gY
et:
	uu = m.G1
	if base.B2i32(uu == 0)|base.B2i32(d == 36) != 0 {
		goto eu
	}
	g2 = e1
ev:
	ux = m.G1
	if ux == 0 {
		goto ew
	}
	e4 = g2
	e5 = g0
	ah = g1
	g4 = c4
	g5 = c5
	ai = eZ
ex:
	uB = m.G1
	if uB == 0 {
		goto ey
	}
	lu = g4
	lv = g5
	lw = c7
ez:
	lx = e4
	ly = e5
	lz = J
	aE = lu
	aF = lv
	bx = c6
	aV = lw
	by = c8
	bz = c9
eA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uC = m.G1
	if uC == 0 {
		goto eB
	}
	da = lx
	a0 = ly
	e6 = lz
eC:
	uE = m.G1
	if uE == 0 {
		goto eD
	}
	e7 = da
eE:
	uG = m.G1
	if base.B2i32(uG == 0)|base.B2i32(d == 37) != 0 {
		goto eF
	}
	lB = e7
eG:
	uJ = m.G1
	if uJ == 0 {
		goto eH
	}
	e8 = lB
	cb = e6
eI:
	uM = m.G1
	if uM == 0 {
		goto eJ
	}
	e9 = e8
	fa = aF
	db = bx
	cc = by
	cd = bz
eK:
	uQ = m.G1
	if base.B2i32(uQ == 0)|base.B2i32(d == 38) != 0 {
		goto eL
	}
eM:
	uS = m.G1
	if uS == 0 {
		goto eN
	}
	fb = e9
	dc = cb
	fc = fa
	fd = db
eO:
	uX = m.G1
	if base.B2i32(uX == 0)|base.B2i32(d == 39) != 0 {
		goto eP
	}
eQ:
	uZ = m.G1
	if uZ == 0 {
		goto eR
	}
eS:
	g9 = fb
	ha = dc
	hb = fc
	hc = fd
	hd = cc
	he = cd
x:
	u1 = m.G1
	if u1 == 0 {
		goto eT
	}
	lJ = g9
	lK = ha
eU:
	dd = lJ
	aG = lK
	bA = hb
	a1 = hc
	a2 = hd
	a3 = he
m:
	u3 = m.G1
	if base.B2i32(u3 == 0)|base.B2i32(d == 40) != 0 {
		goto eV
	}
eW:
	u5 = m.G1
	if u5 == 0 {
		goto eX
	}
	de = dd
	fe = a0
eY:
	u7 = m.G1
	if de != 0 {
		goto eZ
	}
	lM = 1
e0:
	if lM != 0 {
		goto e1
	}
	ff = fe
e2:
	vc = m.G1
	if vc == 0 {
		goto e3
	}
	lQ = de
	lR = bA
e4:
	lS = lQ
	df = ff
	fg = lR
e5:
	ve = m.G1
	if ve == 0 {
		goto e6
	}
	fh = lS
e7:
	vh = m.G1
	if vh == 0 {
		goto e8
	}
	fi = fh
	fj = df
e9:
	vk = m.G1
	if base.B2i32(vk == 0)|base.B2i32(d == 42) != 0 {
		goto fa
	}
fb:
	lV = fi
	lW = fj
fc:
	vm = m.G1
	if vm == 0 {
		goto fd
	}
	dg = lV
	cf = lW
fe:
	vo = m.G1
	if dg != 0 {
		goto ff
	}
	lY = 1
fg:
	if lY != 0 {
		goto fh
	}
	mb = dg
fi:
	v8 = m.G1
	if v8 == 0 {
		goto fj
	}
	me = mb
	mf = cf
fk:
	mg = me
	hm = mf
fl:
	wa = m.G1
	if wa == 0 {
		goto fm
	}
	mj = mg
	mk = aE
	ml = fg
	mm = aV
fn:
	mn = mj
	ho = hm
	fr = aG
	fs = mk
	ft = ml
	fu = a1
	fv = mm
	fw = a2
	fx = a3
fo:
	wb = m.G1
	if wb == 0 {
		goto fp
	}
	mp = mn
	mq = ho
fq:
	as = L
	ci = mp
	bE = mq
	ao = ah
	P = K
	at = fr
	Q = c
	aH = fs
	aI = ft
	aJ = fu
	aK = ai
	aL = fv
	aM = fw
	aN = fx
e:
	wg = m.G1
	if wg == 0 {
		goto fr
	}
	fy = ci
fs:
	wi = m.G1
	if wi == 0 {
		goto ft
	}
	fz = fy
	di = bE
fu:
	wk = m.G1
	if wk == 0 {
		goto fv
	}
	dj = fz
	bF = di
fw:
	wp = m.G1
	if dj != 0 {
		goto fx
	}
	mw = 1
fy:
	if mw != 0 {
		goto fz
	}
fA:
	wt = m.G1
	if wt == 0 {
		goto fB
	}
	fA = dj
fC:
	wv = m.G1
	if wv == 0 {
		goto fD
	}
	fB = fA
fE:
	wx = m.G1
	if base.B2i32(wx == 0)|base.B2i32(d == 45) != 0 {
		goto fF
	}
	hr = bF
fG:
	wA = m.G1
	if wA == 0 {
		goto fH
	}
	my = fB
fI:
	mz = my
	fC = hr
fJ:
	wF = m.G1
	if wF == 0 {
		goto fK
	}
	dk = mz
fL:
	wH = m.G1
	if base.B2i32(wH == 0)|base.B2i32(d == 46) != 0 {
		goto fM
	}
fN:
	wJ = m.G1
	if wJ == 0 {
		aP = dk
		a5 = fC
		aQ = ao
		goto d
	}
	mA = dk
	mB = fC
fO:
	wK = m.G1
	if wK == 0 {
		goto fP
	}
	dl = mA
	bG = mB
	fD = ao
fQ:
	wN = m.G1
	if dl != 0 {
		goto fR
	}
	mF = 1
fS:
	if mF != 0 {
		goto fT
	}
fU:
	wR = m.G1
	if wR == 0 {
		goto fV
	}
fW:
	aP = dl
	a5 = bG
	aQ = fD
d:
	wT = m.G1
	wU = m.G1
	if wU != 0 {
		goto fX
	}
	if at == 0 {
		goto b
	}
	mG = *(*int32)(unsafe.Add(a, uint32(P)+108))
	wV = *(*int32)(unsafe.Add(a, uint32(P)+112))
	cj = mG
	mH = base.B2i32(mG < wV)
fY:
	if mH != 0 {
		goto fZ
	}
	mI = 1
f0:
	if mI != 0 {
		goto f1
	}
	ht = A
f2:
	w0 = m.G1
	if w0 == 0 {
		goto f3
	}
	mL = cj
	mM = aQ
f4:
	mN = ht
	mO = mL
	mP = mM
f5:
	w1 = m.G1
	w2 = m.G1
	if w2 != 0 {
		goto f6
	}
	hu = *(*int32)(unsafe.Add(a, uint32(P)+108))
	w3 = *(*int32)(unsafe.Add(a, uint32(P)))
	w4 = int32(*(*uint8)(unsafe.Add(a, uint32(w3)+83)))
	if w4 != 0 {
		goto f7
	}
	w5 = *(*int32)(unsafe.Add(a, uint32(P)+104))
	mQ = w5 + at*20
f8:
	*(*int32)(unsafe.Add(a, uint32(mQ)+8)) = hu
	w6 = *(*int32)(unsafe.Add(a, uint32(z)+44))
	w7 = *(*int32)(unsafe.Add(a, uint32(z)+48))
	w8 = *(*int32)(unsafe.Add(a, uint32(P)+112))
	fE = hu
	fF = w7
	fG = w6
	mR = base.B2i32(hu < w8)
f9:
	if mR != 0 {
		goto ga
	}
	mS = 1
gb:
	if mS != 0 {
		goto gc
	}
gd:
	xd = m.G1
	if xd == 0 {
		goto ge
	}
y:
	xf = m.G1
	if xf == 0 {
		goto gf
	}
b:
	xg = m.G1
	if xg == 0 {
		goto gg
	}
gh:
	m.StepsLeft = b
	return
F:
	mZ = m.G2
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = m1 - 80
	m2 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(m2)))
	m3 = *(*int32)(unsafe.Add(a, uint32(Z)))
	m4 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	m5 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	m6 = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	m7 = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	m8 = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	m9 = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	na = *(*int32)(unsafe.Add(a, uint32(Z)+32))
	nb = *(*int32)(unsafe.Add(a, uint32(Z)+36))
	nc = *(*int32)(unsafe.Add(a, uint32(Z)+40))
	nd = *(*int32)(unsafe.Add(a, uint32(Z)+44))
	ne = *(*int32)(unsafe.Add(a, uint32(Z)+48))
	nf = *(*int32)(unsafe.Add(a, uint32(Z)+52))
	ng = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	nh = *(*int32)(unsafe.Add(a, uint32(Z)+60))
	ni = *(*int32)(unsafe.Add(a, uint32(Z)+64))
	nj = *(*int32)(unsafe.Add(a, uint32(Z)+68))
	nk = *(*int32)(unsafe.Add(a, uint32(Z)+72))
	nl = *(*int32)(unsafe.Add(a, uint32(Z)+76))
	nm = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	O = m3
	N = nm
	an = m4
	aR = m5
	hv = m6
	hw = m7
	hx = m8
	hy = m9
	aS = na
	aT = nb
	a6 = nc
	hz = nd
	hA = ne
	au = nf
	S = ng
	T = nh
	V = ni
	aa = nj
	ae = nk
	Y = nl
	goto G
a:
	xh = m.G2
	xi = *(*int32)(unsafe.Add(a, uint32(xh)))
	*(*int32)(unsafe.Add(a, uint32(xi))) = y
	xj = m.G2
	xk = m.G2
	xl = *(*int32)(unsafe.Add(a, uint32(xk)))
	*(*int32)(unsafe.Add(a, uint32(xj))) = xl + 4
	xm = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(xm)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = e
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(ab)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(ab)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(ab)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(ab)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(ab)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(ab)+44)) = q
	*(*int32)(unsafe.Add(a, uint32(ab)+48)) = R
	*(*int32)(unsafe.Add(a, uint32(ab)+52)) = r
	*(*int32)(unsafe.Add(a, uint32(ab)+56)) = s
	*(*int32)(unsafe.Add(a, uint32(ab)+60)) = t
	*(*int32)(unsafe.Add(a, uint32(ab)+64)) = u
	*(*int32)(unsafe.Add(a, uint32(ab)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(ab)+72)) = w
	*(*int32)(unsafe.Add(a, uint32(ab)+76)) = x
	xn = m.G2
	xo = m.G2
	xp = *(*int32)(unsafe.Add(a, uint32(xo)))
	*(*int32)(unsafe.Add(a, uint32(xn))) = xp + 80
	m.StepsLeft = b
	return
H:
	no = m.G2
	np = m.G2
	nq = *(*int32)(unsafe.Add(a, uint32(np)))
	*(*int32)(unsafe.Add(a, uint32(no))) = nq - 4
	nr = m.G2
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	nt = *(*int32)(unsafe.Add(a, uint32(ns)))
	d = nt
	goto I
J:
	nv = m.G0
	hB = nv + -64
	m.G0 = hB
	nw = *(*int32)(unsafe.Add(a, uint32(O)+8))
	hC = 0
	hD = *(*int32)(unsafe.Add(a, uint32(N)+4))
	a7 = hD
	do = hD & 64
	I = nw
	fH = hC
	fI = hC
	R = hB
	goto K
L:
	if do != 0 {
		G = O
		z = N
		A = an
		az = aR
		ed = a7
		ee = do
		D = I
		J = fH
		bZ = aS
		ef = aT
		eg = a6
		E = fI
		aA = au
		goto k
	}
	dp = 0
	hE = *(*int32)(unsafe.Add(a, uint32(O)+56))
	if hE != 0 {
		G = O
		z = N
		A = an
		az = aR
		ed = a7
		ee = hE
		D = I
		J = dp
		bZ = aS
		ef = aT
		eg = a6
		E = dp
		aA = au
		goto k
	}
	dq = base.B2i32(a7&4096 == 0)
	ck = dp
	bg = dp
	goto M
N:
	if dq != 0 {
		ds = a7
		dt = dq
		B = bg
		goto h
	}
	nz = *(*int32)(unsafe.Add(a, uint32(N)+20))
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(nz)+4)))
	hF = nA & 2
	if hF != 0 {
		ds = a7
		dt = hF
		B = bg
		goto h
	}
	nB = *(*int32)(unsafe.Add(a, uint32(O)))
	dr = nB
	goto O
P:
	m.StepsLeft = b - 1
	nD = Fn1678(m, dr, 24)
	a = m.M
	b = m.StepsLeft
	nE = m.G1
	if nE == 1 {
		e = O
		f = N
		g = an
		h = aR
		i = a7
		j = dr
		k = I
		l = ck
		n = aS
		o = aT
		p = a6
		q = bg
		r = au
		s = S
		t = T
		u = V
		v = aa
		w = ae
		x = Y
		y = 0
		goto a
	}
	aW = nD
	goto Q
R:
	nG = base.B2i32(aW == 0)
	if aW == 0 {
		ds = aW
		dt = nG
		B = bg
		goto h
	}
	nH = *(*int32)(unsafe.Add(a, uint32(N)+20))
	hH = *(*int32)(unsafe.Add(a, uint32(nH)+16))
	*(*int32)(unsafe.Add(a, uint32(aW))) = hH
	fJ = hH
	goto S
T:
	m.StepsLeft = b - 1
	nJ = Fn2471(m, O, N)
	a = m.M
	b = m.StepsLeft
	hI = 1
	nK = m.G1
	if nK == hI {
		e = O
		f = N
		g = an
		h = aR
		i = aW
		j = fJ
		k = I
		l = ck
		n = aS
		o = aT
		p = a6
		q = bg
		r = au
		s = S
		t = T
		u = V
		v = aa
		w = ae
		x = Y
		y = hI
		goto a
	}
	fK = nJ
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = fK
	hJ = aW
	goto W
X:
	hK = *(*int32)(unsafe.Add(a, uint32(N)+4))
	du = hK & 33554432
	cl = hK
	goto Y
Z:
	if du != 0 {
		h2 = aR
		h3 = du
		dH = cl
		dI = ck
		av = aS
		dJ = aT
		bM = a6
		aw = au
		goto aj
	}
	fL = base.B2i32(B == 0)
	goto aa
ab:
	if fL != 0 {
		bI = aS
		bJ = aT
		bK = a6
		bL = au
		goto g
	}
	nP = int32(*(*uint8)(unsafe.Add(a, uint32(O)+24)))
	a8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if int32(uint32(nP)>>(uint(a8&7)%32))&1 == 0 {
		bI = aS
		bJ = aT
		bK = a8
		bL = au
		goto g
	}
	fM = *(*int32)(unsafe.Add(a, uint32(O)+8))
	nQ = *(*int32)(unsafe.Add(a, uint32(fM)))
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(nQ)+83)))
	if nR != 0 {
		bI = aS
		bJ = aT
		bK = a8
		bL = au
		goto g
	}
	fN = *(*int32)(unsafe.Add(a, uint32(fM)+104))
	fO = 20
	fP = fN + fO
	nS = *(*int32)(unsafe.Add(a, uint32(fM)+108))
	cm = fN + nS*fO - fO
	if uint32(cm) <= uint32(fP) {
		bI = fP
		bJ = cm
		bK = a8
		bL = au
		goto g
	}
	bH = fN + 36
	hL = fP
	dv = au
gi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nT = int32(*(*uint8)(unsafe.Add(a, uint32(bH-15))))
	if nT != 240 {
		cp = hL
		cq = dv
		goto n
	}
	dw = *(*int32)(unsafe.Add(a, uint32(bH)))
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(dw)+4)))
	nU = base.B2i32(hM == 0)
	if hM == 0 {
		cp = nU
		cq = dv
		goto n
	}
	hN = *(*int32)(unsafe.Add(a, uint32(dw)))
	nV = base.B2i32(a8 != hN)
	if a8 != hN {
		cp = nV
		cq = dv
		goto n
	}
	dx = *(*int32)(unsafe.Add(a, uint32(B)+8))
	hO = *(*int32)(unsafe.Add(a, uint32(dw)+8))
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(hO))))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(dx))))
	if dy == 0 {
		cn = fQ
		co = dy
		goto o
	}
	if fQ != dy {
		cn = fQ
		co = dy
		goto o
	}
	hP = 1
	fR = dx + hP
	fS = hO + hP
gj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(fS))))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(fR))))
	if dz == 0 {
		cn = fT
		co = dz
		goto o
	}
	hQ = 1
	if fT == dz {
		fR = fR + hQ
		fS = fS + hQ
		goto gj
	}
	cn = fT
	co = dz
o:
	hR = base.B2i32(co-cn == 0)
	if co-cn == 0 {
		hV = bH
		fW = cl
		cs = dw
		hW = hR
		hX = cm
		hY = a8
		hZ = dx
		goto ag
	}
	cp = hR
	cq = dx
n:
	if uint32(bH+4) < uint32(cm) {
		bH = bH + 20
		hL = cp
		dv = cq
		goto gi
	}
	bI = cp
	bJ = cm
	bK = a8
	bL = cq
g:
	nW = *(*int32)(unsafe.Add(a, uint32(O)+48))
	dA = nW + 1
	*(*int32)(unsafe.Add(a, uint32(O)+48)) = dA
	*(*int32)(unsafe.Add(a, uint32(N)+48)) = dA
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = cl | 33554432
	dB = *(*int32)(unsafe.Add(a, uint32(I)+108))
	hS = *(*int32)(unsafe.Add(a, uint32(I)+112))
	hT = base.B2i32(dB < hS)
	if dB < hS {
		i1 = O
		i2 = N
		i3 = an
		i4 = aR
		gi = dA
		i5 = hT
		d5 = I
		d6 = dB
		i6 = bI
		i7 = bJ
		i8 = bK
		i9 = bL
		goto bz
	}
	cr = dA
	fU = hT
	dC = dB
	dD = bI
	dE = bJ
	dF = bK
	dG = bL
	goto ac
ad:
	hU = 0
	m.StepsLeft = b - 1
	nY = Fn1852(m, I, 75, hU, cr, hU)
	a = m.M
	b = m.StepsLeft
	nZ = m.G1
	if nZ == 1 {
		e = O
		f = N
		g = an
		h = aR
		i = cr
		j = fU
		k = I
		l = dC
		n = dD
		o = dE
		p = dF
		q = B
		r = dG
		s = S
		t = T
		u = V
		v = aa
		w = ae
		x = Y
		y = 2
		goto a
	}
	fV = nY
	goto ae
af:
	bk = O
	aY = N
	bl = an
	bS = aR
	gj = cr
	gk = fV + 1
	aq = I
	cD = dC
	bT = dD
	bU = dE
	bV = dF
	bW = dG
	goto bC
ah:
	n2 = *(*int32)(unsafe.Add(a, uint32(cs)+16))
	*(*int32)(unsafe.Add(a, uint32(N)+44)) = n2
	n3 = *(*int32)(unsafe.Add(a, uint32(cs)+20))
	*(*int32)(unsafe.Add(a, uint32(N)+48)) = n3
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = fW | 33554432
	h0 = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	*(*int32)(unsafe.Add(a, uint32(N)+28)) = h0
	h1 = h0
	goto ai
ak:
	h4 = *(*int32)(unsafe.Add(a, uint32(I)+108))
	n5 = *(*int32)(unsafe.Add(a, uint32(I)+112))
	ct = base.B2i32(h4 < n5)
	dK = h4
	goto al
am:
	h5 = n6
	goto an
ao:
	n7 = m.G1
	if base.B2i32(n7 == 0)|base.B2i32(d == 3) != 0 {
		goto gk
	}
	fY = dK
gl:
	oa = m.G1
	if oa == 0 {
		ib = ct
		bN = fY
		fZ = dH
		f0 = dI
		goto as
	}
	dL = fY
	goto ap
gk:
	fX = 0
	m.StepsLeft = b - 1
	n8 = Fn1852(m, I, 15, fX, fX, fX)
	a = m.M
	b = m.StepsLeft
	n9 = m.G1
	if n9 == 1 {
		e = O
		f = N
		g = an
		h = ct
		i = dK
		j = dH
		k = I
		l = dI
		n = av
		o = dJ
		p = bM
		q = B
		r = aw
		s = S
		t = T
		u = V
		v = aa
		w = ae
		x = Y
		y = 3
		goto a
	}
	fY = n8
	goto gl
aq:
	*(*int32)(unsafe.Add(a, uint32(I)+108)) = dL + 1
	h6 = dL * 20
	h7 = *(*int32)(unsafe.Add(a, uint32(I)+104))
	cu = h6 + h7
	mW = 0
	*(*int64)(unsafe.Add(a, uint32(cu)+1)) = mW
	oc = 15
	*(*uint8)(unsafe.Add(a, uint32(cu))) = uint8(oc)
	*(*int64)(unsafe.Add(a, uint32(cu)+9)) = mW
	*(*int32)(unsafe.Add(a, uint32(cu)+16)) = 0
	h8 = h6
	h9 = h7
	ia = cu
	goto ar
at:
	oe = int32(*(*uint8)(unsafe.Add(a, uint32(N)+5)))
	dM = base.B2i32(oe&16 == 0)
	goto au
av:
	if dM != 0 {
		io = dM
		goto az
	}
	og = *(*int32)(unsafe.Add(a, uint32(N)+20))
	oh = *(*int32)(unsafe.Add(a, uint32(og)+16))
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = oh
	dN = R + 16
	goto aw
ax:
	cv = 0
	oj = m.G1
	if oj == 2 {
		goto gm
	}
	bi = O
	f1 = cv
	dO = 16905835
	cw = dN
	ic = cv
	id = cv
	f2 = cv
gn:
	ov = m.G1
	if ov == 2 {
		goto gp
	}
	f3 = cv
gq:
	oC = m.G1
	if oC == 0 {
		goto gr
	}
	f4 = ic
	dP = id
gs:
	oF = m.G1
	if oF == 0 {
		goto gt
	}
	dQ = f4
gu:
	oH = m.G1
	ig = 0
	if base.B2i32(oH == ig)|base.B2i32(f3 == ig) != 0 {
		goto gv
	}
	f5 = cw
gw:
	oK = m.G1
	if oK == 0 {
		goto gx
	}
	dR = dO
	f6 = dQ
	f7 = f2
gy:
	oN = m.G1
	if base.B2i32(oN == 0)|base.B2i32(f3 == 1) != 0 {
		goto gz
	}
gA:
	oQ = m.G1
	if oQ == 0 {
		goto gB
	}
p:
	oR = m.G1
	if oR == 0 {
		goto gC
	}
z:
	o1 = m.G1
	if o1 == 1 {
		e = O
		f = N
		g = an
		h = dN
		i = bN
		j = fZ
		k = I
		l = f0
		n = av
		o = dJ
		p = bM
		q = B
		r = aw
		s = S
		t = T
		u = V
		v = aa
		w = ae
		x = Y
		y = 4
		goto a
	}
	goto ay
gm:
	ok = m.G2
	ol = m.G2
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	*(*int32)(unsafe.Add(a, uint32(ok))) = om - 28
	on = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(on)))
	oo = *(*int32)(unsafe.Add(a, uint32(bh)))
	op = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	oq = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	or = *(*int32)(unsafe.Add(a, uint32(bh)+16))
	os = *(*int32)(unsafe.Add(a, uint32(bh)+20))
	ot = *(*int32)(unsafe.Add(a, uint32(bh)+24))
	ou = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	bi = oo
	f1 = ou
	dO = op
	cw = oq
	ic = or
	id = os
	f2 = ot
	goto gn
A:
	oS = m.G2
	oT = *(*int32)(unsafe.Add(a, uint32(oS)))
	*(*int32)(unsafe.Add(a, uint32(oT))) = in
	oU = m.G2
	oV = m.G2
	oW = *(*int32)(unsafe.Add(a, uint32(oV)))
	*(*int32)(unsafe.Add(a, uint32(oU))) = oW + 4
	oX = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(oX)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bi
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = f1
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = ij
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = ik
	*(*int32)(unsafe.Add(a, uint32(bj)+16)) = il
	*(*int32)(unsafe.Add(a, uint32(bj)+20)) = dP
	*(*int32)(unsafe.Add(a, uint32(bj)+24)) = im
	oY = m.G2
	oZ = m.G2
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	*(*int32)(unsafe.Add(a, uint32(oY))) = o0 + 28
	goto z
gp:
	ow = m.G2
	ox = m.G2
	oy = *(*int32)(unsafe.Add(a, uint32(ox)))
	*(*int32)(unsafe.Add(a, uint32(ow))) = oy - 4
	oz = m.G2
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	oB = *(*int32)(unsafe.Add(a, uint32(oA)))
	f3 = oB
	goto gq
gr:
	oD = m.G0
	ie = oD - 16
	m.G0 = ie
	oE = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+241)))
	f4 = base.B2i32(oE != 2)
	dP = ie
	goto gs
gt:
	if f4 != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(dP)+12)) = cw
	oG = *(*int32)(unsafe.Add(a, uint32(bi)))
	dQ = oG
	goto gu
gv:
	m.StepsLeft = b - 1
	oI = Fn1734(m, dQ, dO, cw)
	a = m.M
	b = m.StepsLeft
	oJ = m.G1
	if oJ == 1 {
		ij = dO
		ik = cw
		il = dQ
		im = f2
		in = 0
		goto A
	}
	f5 = oI
	goto gw
gx:
	oL = *(*int32)(unsafe.Add(a, uint32(bi)+252))
	ih = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	oM = *(*int32)(unsafe.Add(a, uint32(ih)+108))
	dR = oM
	f6 = ih
	f7 = oL
	goto gy
gz:
	m.StepsLeft = b - 1
	oO = Fn2283(m, f6, 192, dR, f7, 0, f5, -7)
	a = m.M
	b = m.StepsLeft
	ii = 1
	oP = m.G1
	if oP == ii {
		ij = dR
		ik = f5
		il = f6
		im = f7
		in = ii
		goto A
	}
	goto gA
gB:
	if f1 == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(bi)+252)) = dR
	goto p
gC:
	m.G0 = dP + 16
	goto z
aA:
	o3 = *(*int32)(unsafe.Add(a, uint32(N)+44))
	o4 = *(*int32)(unsafe.Add(a, uint32(N)+48))
	ip = *(*int32)(unsafe.Add(a, uint32(I)+108))
	o5 = *(*int32)(unsafe.Add(a, uint32(I)+112))
	cx = base.B2i32(ip < o5)
	cy = o3
	bO = ip
	ax = o4
	goto aB
aC:
	iq = o6
	goto aD
aE:
	o7 = m.G1
	if base.B2i32(o7 == 0)|base.B2i32(d == 5) != 0 {
		goto gD
	}
	f8 = cx
gE:
	pa = m.G1
	if pa == 0 {
		dS = f8
		iy = bO
		aX = bM
		goto aI
	}
	ir = f8
	goto aF
gD:
	m.StepsLeft = b - 1
	o8 = Fn1852(m, I, 10, ax, cy, 0)
	a = m.M
	b = m.StepsLeft
	o9 = m.G1
	if o9 == 1 {
		e = O
		f = N
		g = an
		h = cx
		i = bN
		j = cy
		k = I
		l = bO
		n = av
		o = ax
		p = bM
		q = B
		r = aw
		s = S
		t = T
		u = V
		v = aa
		w = ae
		x = Y
		y = 5
		goto a
	}
	f8 = o8
	goto gE
aG:
	*(*int32)(unsafe.Add(a, uint32(I)+108)) = bO + 1
	is = bO * 20
	it = *(*int32)(unsafe.Add(a, uint32(I)+104))
	bP = is + it
	iu = 0
	*(*int32)(unsafe.Add(a, uint32(bP)+16)) = iu
	*(*int32)(unsafe.Add(a, uint32(bP)+12)) = iu
	*(*int32)(unsafe.Add(a, uint32(bP)+8)) = cy
	*(*int32)(unsafe.Add(a, uint32(bP)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(bP))) = 10
	iv = is
	iw = bP
	ix = it
	goto aH
aJ:
	pd = *(*int32)(unsafe.Add(a, uint32(N)+28))
	iz = *(*int32)(unsafe.Add(a, uint32(I)+108))
	pe = *(*int32)(unsafe.Add(a, uint32(I)+112))
	cz = base.B2i32(iz < pe)
	cA = pd
	bQ = iz
	goto aK
aL:
	iA = pf
	goto aM
aN:
	pg = m.G1
	if base.B2i32(pg == 0)|base.B2i32(d == 6) != 0 {
		goto gF
	}
	f9 = cz
gG:
	pj = m.G1
	if pj == 0 {
		iI = f9
		a9 = dS
		iJ = bQ
		goto aR
	}
	iB = f9
	goto aO
gF:
	m.StepsLeft = b - 1
	ph = Fn1852(m, I, 116, an, cA, 0)
	a = m.M
	b = m.StepsLeft
	pi = m.G1
	if pi == 1 {
		e = O
		f = cz
		g = an
		h = dS
		i = bN
		j = cA
		k = I
		l = bQ
		n = av
		o = ax
		p = aX
		q = B
		r = aw
		s = S
		t = T
		u = V
		v = aa
		w = ae
		x = Y
		y = 6
		goto a
	}
	f9 = ph
	goto gG
aP:
	*(*int32)(unsafe.Add(a, uint32(I)+108)) = bQ + 1
	iC = bQ * 20
	iD = *(*int32)(unsafe.Add(a, uint32(I)+104))
	bR = iC + iD
	iE = 0
	*(*int32)(unsafe.Add(a, uint32(bR)+16)) = iE
	*(*int32)(unsafe.Add(a, uint32(bR)+12)) = iE
	*(*int32)(unsafe.Add(a, uint32(bR)+8)) = cA
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(bR))) = 116
	iF = iC
	iG = iD
	iH = bR
	goto aQ
aS:
	iK = *(*int32)(unsafe.Add(a, uint32(I)+108))
	pm = *(*int32)(unsafe.Add(a, uint32(I)))
	pn = int32(*(*uint8)(unsafe.Add(a, uint32(pm)+83)))
	if pn == 0 {
		goto gH
	}
	iM = an
	ga = 18698504
gI:
	*(*int32)(unsafe.Add(a, uint32(ga)+8)) = iK
	if B == 0 {
		goto b
	}
	po = *(*int32)(unsafe.Add(a, uint32(O)))
	iN = *(*int32)(unsafe.Add(a, uint32(B)+8))
	dT = base.B2i32(iN == 0)
	ba = iM
	af = iN
	bb = iK
	ac = po
	bc = ga
	goto aT
gH:
	iL = *(*int32)(unsafe.Add(a, uint32(I)+104))
	iM = iL
	ga = iL + bN*20
	goto gI
aU:
	if dT != 0 {
		cB = dT
		ap = ac
		goto bf
	}
	dU = base.B2i32(ac == 0)
	goto aV
aW:
	if dU != 0 {
		gb = dU
		goto t
	}
	pr = *(*int32)(unsafe.Add(a, uint32(ac)+380))
	if uint32(pr) <= uint32(af) {
		goto gJ
	}
	ps = *(*int32)(unsafe.Add(a, uint32(ac)+372))
	if uint32(ps) <= uint32(af) {
		goto gK
	}
	pt = *(*int32)(unsafe.Add(a, uint32(ac)+376))
	if !(uint32(af) < uint32(pt)) {
		iP = *(*int32)(unsafe.Add(a, uint32(ac)+360))
		*(*int32)(unsafe.Add(a, uint32(af))) = iP
		*(*int32)(unsafe.Add(a, uint32(ac)+360)) = af
		dZ = iP
		d0 = ac
		goto i
	}
gJ:
	iQ = *(*int32)(unsafe.Add(a, uint32(ac)+552))
	iR = base.B2i32(iQ == 0)
	if iQ == 0 {
		gb = iR
		goto t
	}
	dV = iR
	goto aX
gK:
	iO = *(*int32)(unsafe.Add(a, uint32(ac)+368))
	*(*int32)(unsafe.Add(a, uint32(af))) = iO
	*(*int32)(unsafe.Add(a, uint32(ac)+368)) = af
	dZ = iO
	d0 = ac
	goto i
aY:
	m.StepsLeft = b - 1
	Fn1657(m, ac, af)
	a = m.M
	b = m.StepsLeft
	pv = m.G1
	if pv == 1 {
		e = O
		f = dV
		g = ba
		h = a9
		i = af
		j = bb
		k = ac
		l = bc
		n = av
		o = ax
		p = aX
		q = B
		r = aw
		s = S
		t = T
		u = V
		v = aa
		w = ae
		x = Y
		y = 7
		goto a
	}
	goto aZ
a0:
	py = *(*int32)(unsafe.Add(a, _consts[5]))
	dW = base.B2i32(py == 0)
	goto a1
a2:
	if dW != 0 {
		iU = dW
		gd = ac
		goto a8
	}
	pA = *(*int32)(unsafe.Add(a, _consts[6]))
	dX = pA
	goto a3
a4:
	m.StepsLeft = b - 1
	pC = m.T0[dX].(func(*base.Module, int32) int32)(m, af)
	a = m.M
	b = m.StepsLeft
	pD = m.G1
	if pD == 1 {
		e = O
		f = dX
		g = ba
		h = a9
		i = af
		j = bb
		k = ac
		l = bc
		n = av
		o = ax
		p = aX
		q = B
		r = aw
		s = S
		t = T
		u = V
		v = aa
		w = ae
		x = Y
		y = 8
		goto a
	}
	gc = pC
	goto a5
a6:
	pF = 18698088
	pG = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, _consts[7])) = pG - gc
	pH = 18698124
	pI = *(*int32)(unsafe.Add(a, _consts[8]))
	iS = pI - 1
	*(*int32)(unsafe.Add(a, _consts[8])) = iS
	iT = iS
	goto a7
a9:
	pK = *(*int32)(unsafe.Add(a, _consts[9]))
	dY = pK
	goto ba
bb:
	m.StepsLeft = b - 1
	m.T0[dY].(func(*base.Module, int32))(m, af)
	a = m.M
	b = m.StepsLeft
	pM = m.G1
	if pM == 1 {
		e = O
		f = dY
		g = ba
		h = a9
		i = af
		j = bb
		k = gd
		l = bc
		n = av
		o = ax
		p = aX
		q = B
		r = aw
		s = S
		t = T
		u = V
		v = aa
		w = ae
		x = Y
		y = 9
		goto a
	}
	goto bc
bd:
	pO = *(*int32)(unsafe.Add(a, uint32(O)))
	iV = pO
	goto be
bg:
	d1 = O
	goto bh
bi:
	if d1 != 0 {
		gf = d1
		goto u
	}
	pR = *(*int32)(unsafe.Add(a, uint32(ap)+380))
	if uint32(pR) <= uint32(B) {
		goto gL
	}
	pS = *(*int32)(unsafe.Add(a, uint32(ap)+372))
	if uint32(pS) <= uint32(B) {
		goto gM
	}
	pU = *(*int32)(unsafe.Add(a, uint32(ap)+376))
	if !(uint32(B) < uint32(pU)) {
		pV = *(*int32)(unsafe.Add(a, uint32(ap)+360))
		*(*int32)(unsafe.Add(a, uint32(B))) = pV
		*(*int32)(unsafe.Add(a, uint32(ap)+360)) = B
		goto b
	}
gL:
	iW = *(*int32)(unsafe.Add(a, uint32(ap)+552))
	iX = base.B2i32(iW == 0)
	if iW == 0 {
		gf = iX
		goto u
	}
	ge = iX
	goto bj
gM:
	pT = *(*int32)(unsafe.Add(a, uint32(ap)+368))
	*(*int32)(unsafe.Add(a, uint32(B))) = pT
	*(*int32)(unsafe.Add(a, uint32(ap)+368)) = B
	goto b
bk:
	m.StepsLeft = b - 1
	Fn1657(m, ap, B)
	a = m.M
	b = m.StepsLeft
	pX = m.G1
	if pX == 1 {
		e = ge
		f = cB
		g = ba
		h = a9
		i = af
		j = bb
		k = ap
		l = bc
		n = av
		o = ax
		p = aX
		q = B
		r = aw
		s = S
		t = T
		u = V
		v = aa
		w = ae
		x = Y
		y = 10
		goto a
	}
	goto bl
bm:
	p0 = *(*int32)(unsafe.Add(a, _consts[5]))
	d2 = base.B2i32(p0 == 0)
	goto bn
bo:
	if d2 != 0 {
		i0 = d2
		gh = ap
		goto bu
	}
	p2 = *(*int32)(unsafe.Add(a, _consts[6]))
	d3 = p2
	goto bp
bq:
	m.StepsLeft = b - 1
	p4 = m.T0[d3].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	b = m.StepsLeft
	p5 = m.G1
	if p5 == 1 {
		e = d3
		f = cB
		g = ba
		h = a9
		i = af
		j = bb
		k = ap
		l = bc
		n = av
		o = ax
		p = aX
		q = B
		r = aw
		s = S
		t = T
		u = V
		v = aa
		w = ae
		x = Y
		y = 11
		goto a
	}
	gg = p4
	goto br
bs:
	p7 = 18698088
	p8 = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, _consts[7])) = p8 - gg
	p9 = 18698124
	qa = *(*int32)(unsafe.Add(a, _consts[8]))
	iY = qa - 1
	*(*int32)(unsafe.Add(a, _consts[8])) = iY
	iZ = iY
	goto bt
bv:
	qc = *(*int32)(unsafe.Add(a, _consts[9]))
	d4 = qc
	goto bw
bx:
	m.StepsLeft = b - 1
	m.T0[d4].(func(*base.Module, int32))(m, B)
	a = m.M
	b = m.StepsLeft
	qe = m.G1
	if qe == 1 {
		e = d4
		f = cB
		g = ba
		h = a9
		i = af
		j = bb
		k = gh
		l = bc
		n = av
		o = ax
		p = aX
		q = B
		r = aw
		s = S
		t = T
		u = V
		v = aa
		w = ae
		x = Y
		y = 12
		goto a
	}
	goto by
bA:
	ja = d6 + 1
	*(*int32)(unsafe.Add(a, uint32(d5)+108)) = ja
	jb = *(*int32)(unsafe.Add(a, uint32(d5)+104))
	cC = jb + d6*20
	jc = 0
	*(*int32)(unsafe.Add(a, uint32(cC)+16)) = jc
	*(*int32)(unsafe.Add(a, uint32(cC)+12)) = jc
	*(*int32)(unsafe.Add(a, uint32(cC)+8)) = gi
	*(*int64)(unsafe.Add(a, uint32(cC))) = 75
	jd = ja
	je = cC
	jf = jb
	goto bB
bD:
	*(*int32)(unsafe.Add(a, uint32(aY)+44)) = gk
	d7 = base.B2i32(B == 0)
	goto bE
bF:
	if d7 != 0 {
		bY = gj
		d9 = d7
		ea = cD
		goto j
	}
	jg = 0
	*(*uint8)(unsafe.Add(a, uint32(B)+4)) = uint8(jg)
	qj = *(*int32)(unsafe.Add(a, uint32(aY)+44))
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = qj
	qk = *(*int32)(unsafe.Add(a, uint32(aY)+48))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = bl
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = qk
	ql = *(*int32)(unsafe.Add(a, uint32(B)))
	qm = int32(1) << (uint(ql&7) % 32)
	*(*uint8)(unsafe.Add(a, uint32(bk)+24)) = uint8(qm)
	jh = *(*int32)(unsafe.Add(a, uint32(aq)))
	qn = int32(*(*uint8)(unsafe.Add(a, uint32(jh)+83)))
	cE = jh
	cF = base.B2i32(qn == jg)
	goto bG
bH:
	ji = qo
	goto bI
bJ:
	qp = m.G1
	if base.B2i32(qp == 0)|base.B2i32(d == 13) != 0 {
		goto gN
	}
gO:
	qr = m.G1
	if qr == 0 {
		bY = cE
		d9 = cF
		ea = cD
		goto j
	}
	goto bK
gN:
	m.StepsLeft = b - 1
	Fn1856(m, cE, -16, B)
	a = m.M
	b = m.StepsLeft
	qq = m.G1
	if qq == 1 {
		e = bk
		f = aY
		g = bl
		h = bS
		i = cE
		j = cF
		k = aq
		l = cD
		n = bT
		o = bU
		p = bV
		q = B
		r = bW
		s = S
		t = T
		u = V
		v = aa
		w = ae
		x = Y
		y = 13
		goto a
	}
	goto gO
bL:
	qt = *(*int32)(unsafe.Add(a, uint32(aq)+104))
	qu = *(*int32)(unsafe.Add(a, uint32(aq)+108))
	jj = qt + qu*20
	jk = jj - 19
	qv = int32(*(*uint8)(unsafe.Add(a, uint32(jk))))
	bX = jj
	d8 = base.B2i32(qv == 0)
	cG = jk
	goto bM
bN:
	if d8 != 0 {
		jl = d8
		goto bR
	}
	cH = bX - 20
	goto bO
bP:
	m.StepsLeft = b - 1
	Fn1842(m, aq, cH, B, -16)
	a = m.M
	b = m.StepsLeft
	qy = m.G1
	if qy == 1 {
		e = bk
		f = aY
		g = bl
		h = bS
		i = bX
		j = cH
		k = aq
		l = cG
		n = bT
		o = bU
		p = bV
		q = B
		r = bW
		s = S
		t = T
		u = V
		v = aa
		w = ae
		x = Y
		y = 14
		goto a
	}
	goto bQ
bS:
	qB = 240
	*(*uint8)(unsafe.Add(a, uint32(cG))) = uint8(qB)
	jm = bX - 4
	*(*int32)(unsafe.Add(a, uint32(jm))) = B
	jn = jm
	goto bT
bU:
	jo = *(*int32)(unsafe.Add(a, uint32(aq)+108))
	qD = *(*int32)(unsafe.Add(a, uint32(aq)+112))
	cI = base.B2i32(jo < qD)
	eb = jo
	goto bV
bW:
	jp = qE
	goto bX
bY:
	qF = m.G1
	if base.B2i32(qF == 0)|base.B2i32(d == 15) != 0 {
		goto gP
	}
	gm = eb
gQ:
	qI = m.G1
	if qI == 0 {
		G = bk
		z = aY
		A = bl
		az = bS
		ed = bY
		ee = cI
		D = aq
		J = gm
		bZ = bT
		ef = bU
		eg = bV
		E = B
		aA = bW
		goto k
	}
	ec = gm
	goto bZ
gP:
	jq = 15
	gl = 0
	m.StepsLeft = b - 1
	qG = Fn1852(m, aq, jq, gl, gl, gl)
	a = m.M
	b = m.StepsLeft
	qH = m.G1
	if qH == 1 {
		e = bk
		f = aY
		g = bl
		h = bS
		i = bY
		j = cI
		k = aq
		l = eb
		n = bT
		o = bU
		p = bV
		q = B
		r = bW
		s = S
		t = T
		u = V
		v = aa
		w = ae
		x = Y
		y = jq
		goto a
	}
	gm = qG
	goto gQ
b0:
	*(*int32)(unsafe.Add(a, uint32(aq)+108)) = ec + 1
	jr = ec * 20
	qK = *(*int32)(unsafe.Add(a, uint32(aq)+104))
	cJ = jr + qK
	mX = 0
	*(*int64)(unsafe.Add(a, uint32(cJ)+1)) = mX
	qL = 15
	*(*uint8)(unsafe.Add(a, uint32(cJ))) = uint8(qL)
	*(*int64)(unsafe.Add(a, uint32(cJ)+9)) = mX
	*(*int32)(unsafe.Add(a, uint32(cJ)+16)) = 0
	js = cJ
	jt = jr
	goto b1
b2:
	cK = *(*int32)(unsafe.Add(a, uint32(z)+12))
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	if ju == 176 {
		goto gR
	}
	jv = ju
gS:
	gn = jv & 255
	qO = base.B2i32(gn == 177)
	if gn == 177 {
		goto gT
	}
	if gn != 139 {
		jx = 1
		goto gU
	}
	qP = *(*int32)(unsafe.Add(a, uint32(cK)+20))
	jw = qP
gV:
	qQ = *(*int32)(unsafe.Add(a, uint32(jw)+20))
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	jx = qR
gU:
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = A
	jy = *(*int32)(unsafe.Add(a, uint32(D)+108))
	qS = *(*int32)(unsafe.Add(a, uint32(D)+112))
	W = cK
	cL = base.B2i32(jy < qS)
	ar = jx
	eh = qO
	ei = jy
	goto b3
gR:
	qN = int32(*(*uint8)(unsafe.Add(a, uint32(cK)+2)))
	jv = qN
	goto gS
gT:
	jw = cK
	goto gV
b4:
	jz = qT
	goto b5
b6:
	qU = m.G1
	if base.B2i32(qU == 0)|base.B2i32(d == 16) != 0 {
		goto gW
	}
	gp = ei
gX:
	qX = m.G1
	if qX == 0 {
		jE = cL
		bd = eh
		F = gp
		goto ca
	}
	ej = gp
	goto b7
gW:
	m.StepsLeft = b - 1
	qV = Fn1852(m, D, 119, A, ar, 0)
	a = m.M
	b = m.StepsLeft
	qW = m.G1
	if qW == 1 {
		e = G
		f = z
		g = A
		h = az
		i = W
		j = cL
		k = D
		l = J
		n = bZ
		o = ar
		p = eh
		q = E
		r = aA
		s = S
		t = T
		u = V
		v = aa
		w = ei
		x = Y
		y = 16
		goto a
	}
	gp = qV
	goto gX
b8:
	*(*int32)(unsafe.Add(a, uint32(D)+108)) = ej + 1
	jA = *(*int32)(unsafe.Add(a, uint32(D)+104))
	b0 = jA + ej*20
	jB = 0
	*(*int32)(unsafe.Add(a, uint32(b0)+16)) = jB
	*(*int32)(unsafe.Add(a, uint32(b0)+12)) = jB
	*(*int32)(unsafe.Add(a, uint32(b0)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(b0))) = 119
	jC = b0
	jD = jA
	goto b9
cb:
	q0 = *(*int32)(unsafe.Add(a, uint32(G)))
	ek = q0
	goto cc
cd:
	jF = 1
	m.StepsLeft = b - 1
	q2 = Fn2382(m, ek, ar, jF)
	a = m.M
	b = m.StepsLeft
	q3 = m.G1
	if q3 == jF {
		e = G
		f = z
		g = A
		h = az
		i = W
		j = ek
		k = D
		l = J
		n = bZ
		o = ar
		p = bd
		q = E
		r = aA
		s = S
		t = T
		u = V
		v = aa
		w = F
		x = Y
		y = 17
		goto a
	}
	c = q2
	goto ce
cf:
	if c == 0 {
		goto b
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(z)+20))
	q6 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+5)))
	el = base.B2i32(q6&16 == 0)
	C = q5
	goto cg
ch:
	if el != 0 {
		L = G
		lb = az
		eY = W
		gY = el
		K = D
		c4 = ar
		c5 = bd
		c6 = aA
		eZ = S
		c7 = T
		c8 = V
		c9 = Y
		goto er
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(C)+20))
	q9 = *(*int32)(unsafe.Add(a, uint32(C)+16))
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = q9
	if J != 0 {
		goto gY
	}
	gq = 16987528
gZ:
	*(*int32)(unsafe.Add(a, uint32(R))) = gq
	gr = gq
	U = q8
	goto ci
gY:
	gq = 17012733
	goto gZ
cj:
	em = 0
	rb = m.G1
	if rb == 2 {
		goto g0
	}
	bn = G
	gs = 1
	en = 16905816
	cM = R
	jG = em
	jH = em
	gt = em
g1:
	rn = m.G1
	if rn == 2 {
		goto g2
	}
	gu = em
g3:
	ru = m.G1
	if ru == 0 {
		goto g4
	}
	gv = jG
	eo = jH
g5:
	rx = m.G1
	if rx == 0 {
		goto g6
	}
	ep = gv
g7:
	rz = m.G1
	jJ = 0
	if base.B2i32(rz == jJ)|base.B2i32(gu == jJ) != 0 {
		goto g8
	}
	gw = cM
g9:
	rC = m.G1
	if rC == 0 {
		goto ha
	}
	eq = en
	gx = ep
	gy = gt
hb:
	rF = m.G1
	if base.B2i32(rF == 0)|base.B2i32(gu == 1) != 0 {
		goto hc
	}
hd:
	rI = m.G1
	if rI == 0 {
		goto he
	}
q:
	rJ = m.G1
	if rJ == 0 {
		goto hf
	}
B:
	rT = m.G1
	if rT == 1 {
		e = G
		f = z
		g = A
		h = az
		i = W
		j = gr
		k = D
		l = J
		n = c
		o = ar
		p = bd
		q = E
		r = aA
		s = S
		t = T
		u = V
		v = C
		w = F
		x = U
		y = 18
		goto a
	}
	goto ck
g0:
	rc = m.G2
	rd = m.G2
	re = *(*int32)(unsafe.Add(a, uint32(rd)))
	*(*int32)(unsafe.Add(a, uint32(rc))) = re - 28
	rf = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(rf)))
	rg = *(*int32)(unsafe.Add(a, uint32(bm)))
	rh = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	ri = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	rj = *(*int32)(unsafe.Add(a, uint32(bm)+16))
	rk = *(*int32)(unsafe.Add(a, uint32(bm)+20))
	rl = *(*int32)(unsafe.Add(a, uint32(bm)+24))
	rm = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	bn = rg
	gs = rm
	en = rh
	cM = ri
	jG = rj
	jH = rk
	gt = rl
	goto g1
C:
	rK = m.G2
	rL = *(*int32)(unsafe.Add(a, uint32(rK)))
	*(*int32)(unsafe.Add(a, uint32(rL))) = jQ
	rM = m.G2
	rN = m.G2
	rO = *(*int32)(unsafe.Add(a, uint32(rN)))
	*(*int32)(unsafe.Add(a, uint32(rM))) = rO + 4
	rP = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(rP)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bn
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = gs
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = jM
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = jN
	*(*int32)(unsafe.Add(a, uint32(bo)+16)) = jO
	*(*int32)(unsafe.Add(a, uint32(bo)+20)) = eo
	*(*int32)(unsafe.Add(a, uint32(bo)+24)) = jP
	rQ = m.G2
	rR = m.G2
	rS = *(*int32)(unsafe.Add(a, uint32(rR)))
	*(*int32)(unsafe.Add(a, uint32(rQ))) = rS + 28
	goto B
g2:
	ro = m.G2
	rp = m.G2
	rq = *(*int32)(unsafe.Add(a, uint32(rp)))
	*(*int32)(unsafe.Add(a, uint32(ro))) = rq - 4
	rr = m.G2
	rs = *(*int32)(unsafe.Add(a, uint32(rr)))
	rt = *(*int32)(unsafe.Add(a, uint32(rs)))
	gu = rt
	goto g3
g4:
	rv = m.G0
	jI = rv - 16
	m.G0 = jI
	rw = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+241)))
	gv = base.B2i32(rw != 2)
	eo = jI
	goto g5
g6:
	if gv != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(eo)+12)) = cM
	ry = *(*int32)(unsafe.Add(a, uint32(bn)))
	ep = ry
	goto g7
g8:
	m.StepsLeft = b - 1
	rA = Fn1734(m, ep, en, cM)
	a = m.M
	b = m.StepsLeft
	rB = m.G1
	if rB == 1 {
		jM = en
		jN = cM
		jO = ep
		jP = gt
		jQ = 0
		goto C
	}
	gw = rA
	goto g9
ha:
	rD = *(*int32)(unsafe.Add(a, uint32(bn)+252))
	jK = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	rE = *(*int32)(unsafe.Add(a, uint32(jK)+108))
	eq = rE
	gx = jK
	gy = rD
	goto hb
hc:
	m.StepsLeft = b - 1
	rG = Fn2283(m, gx, 192, eq, gy, 0, gw, -7)
	a = m.M
	b = m.StepsLeft
	jL = 1
	rH = m.G1
	if rH == jL {
		jM = eq
		jN = gw
		jO = gx
		jP = gy
		jQ = jL
		goto C
	}
	goto hd
he:
	if gs == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(bn)+252)) = eq
	goto q
hf:
	m.G0 = eo + 16
	goto B
cl:
	jR = *(*int32)(unsafe.Add(a, uint32(U)))
	jS = base.B2i32(ar != jR)
	if ar != jR {
		as = G
		ci = az
		bE = W
		ao = jS
		P = D
		at = J
		Q = c
		aH = ar
		aI = bd
		aJ = aA
		aK = S
		aL = T
		aM = V
		aN = U
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(R)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(R)+40)) = A
	rV = 9
	*(*uint8)(unsafe.Add(a, uint32(R)+36)) = uint8(rV)
	jT = 0
	*(*int32)(unsafe.Add(a, uint32(R)+52)) = jT
	gz = jS
	be = jT
	goto cm
cn:
	m.StepsLeft = b - 1
	rX = Fn2471(m, G, z)
	a = m.M
	b = m.StepsLeft
	rY = m.G1
	if rY == 1 {
		e = G
		f = z
		g = A
		h = az
		i = W
		j = gz
		k = D
		l = J
		n = c
		o = ar
		p = bd
		q = E
		r = aA
		s = S
		t = T
		u = be
		v = C
		w = F
		x = U
		y = 19
		goto a
	}
	gA = rX
	goto co
cp:
	jU = 0
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = jU
	*(*int32)(unsafe.Add(a, uint32(R)+56)) = gA
	er = base.B2i32(ar <= jU)
	goto cq
cr:
	if er != 0 {
		cT = az
		ew = er
		bf = ar
		bu = bd
		ak = aA
		al = S
		am = T
		goto cL
	}
	jV = c + 20
	jW = 8
	goto cs
cu:
	es = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if es == 139 {
		et = es
		cP = W
		goto r
	}
	if es == 176 {
		goto hg
	}
	j0 = es
hh:
	cO = j0 & 255
	if cO != 177 {
		goto hi
	}
	j1 = W
hj:
	r4 = *(*int32)(unsafe.Add(a, uint32(j1)+20))
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)))
	if r5 < 2 {
		et = cO
		cP = W
		goto r
	}
	r6 = int32(*(*uint8)(unsafe.Add(a, uint32(W)+2)))
	if r6 == 139 {
		goto hk
	}
	j2 = W
hl:
	r8 = *(*int32)(unsafe.Add(a, uint32(j2)+20))
	r9 = *(*int32)(unsafe.Add(a, uint32(bq+r8)))
	et = cO
	cP = r9
r:
	sa = int32(*(*uint8)(unsafe.Add(a, uint32(cP)+5)))
	br = cP
	eu = base.B2i32(sa&2 == 0)
	j3 = et
	goto cv
hg:
	r2 = int32(*(*uint8)(unsafe.Add(a, uint32(W)+2)))
	j0 = r2
	goto hh
hi:
	if cO != 139 {
		et = cO
		cP = W
		goto r
	}
	r3 = *(*int32)(unsafe.Add(a, uint32(W)+20))
	j1 = r3
	goto hj
hk:
	r7 = *(*int32)(unsafe.Add(a, uint32(W)+20))
	j2 = r7
	goto hl
cw:
	if eu == 0 {
		goto hm
	}
	ev = *(*int32)(unsafe.Add(a, uint32(bq+U)))
	j4 = 0
	j5 = base.B2i32(ev == j4)
	if j5 == j4 {
		goto hn
	}
	j6 = j5
ho:
	gC = j6
	cQ = ev
	goto cx
hm:
	cR = br
	cS = eu
	bt = br
	goto l
hn:
	sc = int32(*(*uint8)(unsafe.Add(a, uint32(ev)+5)))
	gB = sc & 2
	if gB != 0 {
		cR = br
		cS = gB
		bt = ev
		goto l
	}
	j6 = gB
	goto ho
cy:
	m.StepsLeft = b - 1
	se = Fn1876(m, G, br)
	a = m.M
	b = m.StepsLeft
	sf = m.G1
	if sf == 1 {
		e = G
		f = z
		g = A
		h = b1
		i = W
		j = br
		k = D
		l = J
		n = c
		o = cN
		p = bp
		q = E
		r = gC
		s = bq
		t = cQ
		u = be
		v = C
		w = F
		x = U
		y = 20
		goto a
	}
	bs = se
	goto cz
cA:
	j7 = base.B2i32(bs == 0)
	if bs == 0 {
		cR = bs
		cS = j7
		bt = cQ
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = bs
	gD = bs
	ka = j7
	kb = cQ
	goto cF
cB:
	m.StepsLeft = b - 1
	si = Fn1876(m, G, bt)
	a = m.M
	b = m.StepsLeft
	sj = m.G1
	if sj == 1 {
		e = G
		f = z
		g = A
		h = b1
		i = W
		j = cR
		k = D
		l = J
		n = c
		o = cN
		p = bp
		q = E
		r = cS
		s = bq
		t = bt
		u = be
		v = C
		w = F
		x = U
		y = 21
		goto a
	}
	b2 = si
	goto cC
cD:
	*(*int32)(unsafe.Add(a, uint32(bp))) = b2
	j8 = base.B2i32(b2 == 0)
	if b2 == 0 {
		gE = b1
		gF = b2
		gG = j8
		gH = bt
		goto cI
	}
	j9 = j8
	goto cE
cG:
	kc = *(*int32)(unsafe.Add(a, uint32(gD)+12))
	sm = base.B2i32(kc == 1158)
	if kc == 1158 {
		goto hp
	}
	kd = 0
hq:
	ke = kd
	kf = sm
	goto cH
hp:
	kd = b1
	goto hq
cJ:
	kg = bp + 4
	kh = bq + 16
	gI = cN - 1
	if gI != 0 {
		b1 = gE
		jX = gF
		cN = gI
		bp = kg
		jY = gG
		bq = kh
		jZ = gH
		goto ct
	}
	ki = gI
	kj = kg
	kk = kh
	goto cK
cM:
	if J == 0 {
		goto hr
	}
	if cT == 0 {
		goto hs
	}
	sp = *(*int32)(unsafe.Add(a, uint32(G)))
	sq = int32(*(*uint8)(unsafe.Add(a, uint32(sp)+122)))
	kl = 0
	km = base.B2i32(sq&8 == kl)
	if km == kl {
		goto ht
	}
	sr = *(*int32)(unsafe.Add(a, uint32(G)+48))
	kn = sr + 1
	*(*int32)(unsafe.Add(a, uint32(G)+48)) = kn
	ko = *(*int32)(unsafe.Add(a, uint32(D)+108))
	ss = *(*int32)(unsafe.Add(a, uint32(D)+112))
	cU = base.B2i32(ko < ss)
	b3 = kn
	ex = ko
	goto cN
hr:
	aU = cT
	aC = W
	H = c
	X = be
	goto c
hs:
	aU = cT
	aC = W
	H = c
	X = be
	goto c
ht:
	aU = km
	aC = W
	H = c
	X = be
	goto c
cO:
	kp = st
	goto cP
cQ:
	su = m.G1
	if base.B2i32(su == 0)|base.B2i32(d == 22) != 0 {
		goto hu
	}
	gJ = ex
hv:
	sx = m.G1
	if sx == 0 {
		ku = cU
		gK = ew
		ay = gJ
		goto cU
	}
	ey = gJ
	goto cR
hu:
	m.StepsLeft = b - 1
	sv = Fn1852(m, D, 78, 10000, b3, 0)
	a = m.M
	b = m.StepsLeft
	sw = m.G1
	if sw == 1 {
		e = G
		f = z
		g = A
		h = cU
		i = b3
		j = ew
		k = D
		l = J
		n = c
		o = bf
		p = bu
		q = E
		r = ak
		s = al
		t = am
		u = ex
		v = C
		w = F
		x = U
		y = 22
		goto a
	}
	gJ = sv
	goto hv
cS:
	*(*int32)(unsafe.Add(a, uint32(D)+108)) = ey + 1
	kq = ey * 20
	sz = *(*int32)(unsafe.Add(a, uint32(D)+104))
	cV = kq + sz
	kr = 0
	*(*int32)(unsafe.Add(a, uint32(cV)+16)) = kr
	*(*int32)(unsafe.Add(a, uint32(cV)+12)) = kr
	*(*int32)(unsafe.Add(a, uint32(cV)+8)) = b3
	*(*int64)(unsafe.Add(a, uint32(cV))) = 42949672960078
	ks = kq
	kt = cV
	goto cT
cV:
	*(*int32)(unsafe.Add(a, uint32(R)+44)) = b3
	kv = *(*int32)(unsafe.Add(a, uint32(D)))
	sB = int32(*(*uint8)(unsafe.Add(a, uint32(kv)+83)))
	ez = base.B2i32(sB == 0)
	cW = kv
	goto cW
cX:
	if ez != 0 {
		kF = ez
		kG = cW
		kH = gK
		goto dg
	}
	cX = 0
	kw = *(*int32)(unsafe.Add(a, uint32(cW)+552))
	if kw != 0 {
		aU = kw
		aC = cW
		H = cX
		X = ay
		goto c
	}
	kx = *(*int32)(unsafe.Add(a, uint32(c)))
	gL = kx - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = gL
	if gL != 0 {
		aU = kx
		aC = gL
		H = cX
		X = ay
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	sD = *(*int32)(unsafe.Add(a, uint32(aB)+380))
	if uint32(sD) <= uint32(c) {
		goto hw
	}
	sE = *(*int32)(unsafe.Add(a, uint32(aB)+372))
	if uint32(sE) <= uint32(c) {
		goto hx
	}
	sF = *(*int32)(unsafe.Add(a, uint32(aB)+376))
	if !(uint32(c) < uint32(sF)) {
		kz = *(*int32)(unsafe.Add(a, uint32(aB)+360))
		*(*int32)(unsafe.Add(a, uint32(c))) = kz
		*(*int32)(unsafe.Add(a, uint32(aB)+360)) = c
		aU = kz
		aC = aB
		H = cX
		X = ay
		goto c
	}
hw:
	sG = *(*int32)(unsafe.Add(a, uint32(aB)+552))
	cY = base.B2i32(sG == 0)
	bv = aB
	eA = cX
	goto cY
hx:
	ky = *(*int32)(unsafe.Add(a, uint32(aB)+368))
	*(*int32)(unsafe.Add(a, uint32(c))) = ky
	*(*int32)(unsafe.Add(a, uint32(aB)+368)) = c
	aU = ky
	aC = aB
	H = cX
	X = ay
	goto c
cZ:
	kA = sH
	goto c0
c1:
	sI = m.G1
	if base.B2i32(sI == 0)|base.B2i32(d == 23) != 0 {
		goto hy
	}
hz:
	sK = m.G1
	if sK == 0 {
		aU = cY
		aC = bv
		H = eA
		X = ay
		goto c
	}
	goto c2
hy:
	m.StepsLeft = b - 1
	Fn1657(m, bv, c)
	a = m.M
	b = m.StepsLeft
	sJ = m.G1
	if sJ == 1 {
		e = G
		f = z
		g = A
		h = cY
		i = bv
		j = eA
		k = D
		l = J
		n = c
		o = bf
		p = bu
		q = E
		r = ak
		s = al
		t = am
		u = ay
		v = C
		w = F
		x = U
		y = 23
		goto a
	}
	goto hz
c3:
	kB = 0
	sM = *(*int32)(unsafe.Add(a, _consts[5]))
	eB = base.B2i32(sM == kB)
	cZ = kB
	goto c4
c5:
	if eB != 0 {
		kE = eB
		eD = bv
		goto db
	}
	sO = *(*int32)(unsafe.Add(a, _consts[6]))
	eC = sO
	goto c6
c7:
	m.StepsLeft = b - 1
	sQ = m.T0[eC].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	sR = m.G1
	if sR == 1 {
		e = G
		f = z
		g = A
		h = eC
		i = bv
		j = cZ
		k = D
		l = J
		n = c
		o = bf
		p = bu
		q = E
		r = ak
		s = al
		t = am
		u = ay
		v = C
		w = F
		x = U
		y = 24
		goto a
	}
	gM = sQ
	goto c8
c9:
	sT = 18698088
	sU = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, _consts[7])) = sU - gM
	sV = 18698124
	sW = *(*int32)(unsafe.Add(a, _consts[8]))
	kC = sW - 1
	*(*int32)(unsafe.Add(a, _consts[8])) = kC
	kD = kC
	goto da
dc:
	sY = *(*int32)(unsafe.Add(a, _consts[9]))
	c0 = sY
	goto dd
de:
	m.StepsLeft = b - 1
	m.T0[c0].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	s0 = m.G1
	if s0 == 1 {
		e = G
		f = z
		g = A
		h = c0
		i = eD
		j = cZ
		k = D
		l = J
		n = c
		o = bf
		p = bu
		q = E
		r = ak
		s = al
		t = am
		u = ay
		v = C
		w = F
		x = U
		y = 25
		goto a
	}
	goto df
dh:
	kI = *(*int32)(unsafe.Add(a, uint32(D)+104))
	if F < 0 {
		goto hA
	}
	kJ = F
hB:
	kK = kI + kJ*20
	s4 = int32(*(*uint8)(unsafe.Add(a, uint32(kK)+1)))
	eE = base.B2i32(s4 == 0)
	b4 = kK
	gN = kI
	goto di
hA:
	s3 = *(*int32)(unsafe.Add(a, uint32(D)+108))
	kJ = s3 - 1
	goto hB
dj:
	kL = s5
	goto dk
dl:
	s6 = m.G1
	if base.B2i32(s6 == 0)|base.B2i32(d == 26) != 0 {
		goto hC
	}
hD:
	s8 = m.G1
	if s8 == 0 {
		goto v
	}
	goto dm
hC:
	m.StepsLeft = b - 1
	Fn1842(m, D, b4, c, -9)
	a = m.M
	b = m.StepsLeft
	s7 = m.G1
	if s7 == 1 {
		e = G
		f = z
		g = A
		h = eE
		i = b4
		j = gN
		k = D
		l = J
		n = c
		o = bf
		p = bu
		q = E
		r = ak
		s = al
		t = am
		u = ay
		v = C
		w = F
		x = U
		y = 26
		goto a
	}
	goto hD
dn:
	ta = 247
	*(*uint8)(unsafe.Add(a, uint32(b4)+1)) = uint8(ta)
	*(*int32)(unsafe.Add(a, uint32(b4)+16)) = c
	goto v
do:
	kM = gN
	goto dp
dq:
	td = *(*int32)(unsafe.Add(a, uint32(G)))
	eF = td
	c1 = 0
	goto dr
ds:
	m.StepsLeft = b - 1
	tf = Fn2323(m, eF, C, 0)
	a = m.M
	b = m.StepsLeft
	tg = m.G1
	if tg == 1 {
		e = G
		f = z
		g = A
		h = eF
		i = aC
		j = H
		k = D
		l = J
		n = c
		o = bf
		p = c1
		q = E
		r = ak
		s = al
		t = am
		u = X
		v = C
		w = F
		x = U
		y = 27
		goto a
	}
	bw = tf
	goto dt
du:
	kN = *(*int32)(unsafe.Add(a, uint32(G)))
	ti = int32(*(*uint8)(unsafe.Add(a, uint32(kN)+83)))
	eG = ti
	eH = kN
	goto dv
dw:
	if eG != 0 {
		kQ = eG
		c2 = eH
		aD = c1
		goto dC
	}
	eI = R + 36
	goto dx
dy:
	m.StepsLeft = b - 1
	tl = Fn2234(m, G, bw, eI)
	a = m.M
	b = m.StepsLeft
	tm = m.G1
	if tm == 1 {
		e = G
		f = z
		g = A
		h = eI
		i = eH
		j = H
		k = D
		l = J
		n = c
		o = bw
		p = c1
		q = E
		r = ak
		s = al
		t = am
		u = X
		v = C
		w = F
		x = U
		y = 28
		goto a
	}
	gO = tl
	goto dz
dA:
	to = *(*int32)(unsafe.Add(a, uint32(G)))
	kO = to
	kP = base.B2i32(gO == 0)
	goto dB
dD:
	eJ = kQ
	goto dE
dF:
	kR = tp
	goto dG
dH:
	tr = m.G1
	if base.B2i32(tr == 0)|base.B2i32(d == 29) != 0 {
		goto hE
	}
hF:
	tt = m.G1
	if tt != 0 {
		goto hG
	}
	tu = *(*int32)(unsafe.Add(a, uint32(G)))
	kT = tu
hH:
	ad = kT
	goto dI
hE:
	kS = 1
	m.StepsLeft = b - 1
	Fn2114(m, c2, bw, kS)
	a = m.M
	b = m.StepsLeft
	ts = m.G1
	if ts == kS {
		e = G
		f = z
		g = A
		h = eJ
		i = c2
		j = H
		k = D
		l = J
		n = c
		o = bw
		p = aD
		q = E
		r = ak
		s = al
		t = am
		u = X
		v = C
		w = F
		x = U
		y = 29
		goto a
	}
	goto hF
hG:
	kT = c2
	goto hH
dJ:
	kU = *(*int32)(unsafe.Add(a, uint32(R)+56))
	eK = base.B2i32(kU == 0)
	ag = kU
	goto dK
dL:
	if eK != 0 {
		c3 = eK
		b5 = ad
		goto f
	}
	eL = base.B2i32(ad == 0)
	goto dM
dN:
	if eL != 0 {
		gP = eL
		goto w
	}
	ty = *(*int32)(unsafe.Add(a, uint32(ad)+380))
	if uint32(ty) <= uint32(ag) {
		goto hI
	}
	tz = *(*int32)(unsafe.Add(a, uint32(ad)+372))
	if uint32(tz) <= uint32(ag) {
		goto hJ
	}
	tA = *(*int32)(unsafe.Add(a, uint32(ad)+376))
	if !(uint32(ag) < uint32(tA)) {
		kW = *(*int32)(unsafe.Add(a, uint32(ad)+360))
		*(*int32)(unsafe.Add(a, uint32(ag))) = kW
		*(*int32)(unsafe.Add(a, uint32(ad)+360)) = ag
		c3 = kW
		b5 = ad
		goto f
	}
hI:
	kX = *(*int32)(unsafe.Add(a, uint32(ad)+552))
	kY = base.B2i32(kX == 0)
	if kX == 0 {
		gP = kY
		goto w
	}
	eM = kY
	goto dO
hJ:
	kV = *(*int32)(unsafe.Add(a, uint32(ad)+368))
	*(*int32)(unsafe.Add(a, uint32(ag))) = kV
	*(*int32)(unsafe.Add(a, uint32(ad)+368)) = ag
	c3 = kV
	b5 = ad
	goto f
dP:
	m.StepsLeft = b - 1
	Fn1657(m, ad, ag)
	a = m.M
	b = m.StepsLeft
	tC = m.G1
	if tC == 1 {
		e = G
		f = z
		g = A
		h = eM
		i = ad
		j = H
		k = D
		l = J
		n = c
		o = ag
		p = aD
		q = E
		r = ak
		s = al
		t = am
		u = X
		v = C
		w = F
		x = U
		y = 30
		goto a
	}
	goto dQ
dR:
	tF = *(*int32)(unsafe.Add(a, _consts[5]))
	eN = base.B2i32(tF == 0)
	goto dS
dT:
	if eN != 0 {
		k1 = eN
		gR = ad
		goto dZ
	}
	tH = *(*int32)(unsafe.Add(a, _consts[6]))
	eO = tH
	goto dU
dV:
	m.StepsLeft = b - 1
	tJ = m.T0[eO].(func(*base.Module, int32) int32)(m, ag)
	a = m.M
	b = m.StepsLeft
	tK = m.G1
	if tK == 1 {
		e = G
		f = z
		g = A
		h = eO
		i = ad
		j = H
		k = D
		l = J
		n = c
		o = ag
		p = aD
		q = E
		r = ak
		s = al
		t = am
		u = X
		v = C
		w = F
		x = U
		y = 31
		goto a
	}
	gQ = tJ
	goto dW
dX:
	tM = 18698088
	tN = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, _consts[7])) = tN - gQ
	tO = 18698124
	tP = *(*int32)(unsafe.Add(a, _consts[8]))
	kZ = tP - 1
	*(*int32)(unsafe.Add(a, _consts[8])) = kZ
	k0 = kZ
	goto dY
d0:
	tR = *(*int32)(unsafe.Add(a, _consts[9]))
	eP = tR
	goto d1
d2:
	m.StepsLeft = b - 1
	m.T0[eP].(func(*base.Module, int32))(m, ag)
	a = m.M
	b = m.StepsLeft
	tT = m.G1
	if tT == 1 {
		e = G
		f = z
		g = A
		h = eP
		i = gR
		j = H
		k = D
		l = J
		n = c
		o = ag
		p = aD
		q = E
		r = ak
		s = al
		t = am
		u = X
		v = C
		w = F
		x = U
		y = 32
		goto a
	}
	goto d3
d4:
	tV = base.B2i32(X == 0)
	if X == 0 {
		eR = tV
		eS = b5
		eT = ag
		goto s
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(R)+44))
	tW = *(*int32)(unsafe.Add(a, uint32(D)))
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(tW)+83)))
	if gS == 0 {
		goto hK
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = b6
	if b6 != 0 {
		eR = gS
		eS = b6
		eT = ag
		goto s
	}
	k4 = gS
	k5 = ag
	gT = 18698504
hL:
	*(*int32)(unsafe.Add(a, uint32(gT)+4)) = 10
	eR = k4
	eS = gT
	eT = k5
s:
	b7 = eR
	b8 = eS
	b9 = eT
	goto d5
hK:
	eQ = *(*int32)(unsafe.Add(a, uint32(D)+104))
	k2 = eQ + J*20
	*(*int32)(unsafe.Add(a, uint32(k2)+12)) = b6
	if b6 != 0 {
		eR = k2
		eS = b6
		eT = eQ
		goto s
	}
	k3 = X * 20
	k4 = k3
	k5 = eQ
	gT = eQ + k3
	goto hL
d6:
	if aD != 0 {
		gW = G
		gX = D
		goto ep
	}
	if H == 0 {
		goto b
	}
	tY = *(*int32)(unsafe.Add(a, uint32(H)))
	k6 = tY - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = k6
	if k6 != 0 {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(H)+12))
	tZ = *(*int32)(unsafe.Add(a, uint32(aZ)+380))
	if uint32(tZ) <= uint32(H) {
		goto hM
	}
	t0 = *(*int32)(unsafe.Add(a, uint32(aZ)+372))
	if uint32(t0) <= uint32(H) {
		goto hN
	}
	t2 = *(*int32)(unsafe.Add(a, uint32(aZ)+376))
	if !(uint32(H) < uint32(t2)) {
		t3 = *(*int32)(unsafe.Add(a, uint32(aZ)+360))
		*(*int32)(unsafe.Add(a, uint32(H))) = t3
		*(*int32)(unsafe.Add(a, uint32(aZ)+360)) = H
		goto b
	}
hM:
	t4 = *(*int32)(unsafe.Add(a, uint32(aZ)+552))
	eU = base.B2i32(t4 == 0)
	ca = aZ
	goto d7
hN:
	t1 = *(*int32)(unsafe.Add(a, uint32(aZ)+368))
	*(*int32)(unsafe.Add(a, uint32(H))) = t1
	*(*int32)(unsafe.Add(a, uint32(aZ)+368)) = H
	goto b
d8:
	k7 = t5
	goto d9
ea:
	t6 = m.G1
	if base.B2i32(t6 == 0)|base.B2i32(d == 33) != 0 {
		goto hO
	}
hP:
	t8 = m.G1
	if t8 == 0 {
		goto b
	}
	goto eb
hO:
	m.StepsLeft = b - 1
	Fn1657(m, ca, H)
	a = m.M
	b = m.StepsLeft
	t7 = m.G1
	if t7 == 1 {
		e = eU
		f = z
		g = A
		h = b7
		i = b8
		j = H
		k = ca
		l = J
		n = c
		o = b9
		p = aD
		q = E
		r = ak
		s = al
		t = am
		u = X
		v = C
		w = F
		x = U
		y = 33
		goto a
	}
	goto hP
ec:
	ua = *(*int32)(unsafe.Add(a, _consts[5]))
	eV = base.B2i32(ua == 0)
	goto ed
ee:
	if eV != 0 {
		la = eV
		gV = ca
		goto ek
	}
	uc = *(*int32)(unsafe.Add(a, _consts[6]))
	eW = uc
	goto ef
eg:
	m.StepsLeft = b - 1
	ue = m.T0[eW].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	b = m.StepsLeft
	uf = m.G1
	if uf == 1 {
		e = eW
		f = z
		g = A
		h = b7
		i = b8
		j = H
		k = ca
		l = J
		n = c
		o = b9
		p = aD
		q = E
		r = ak
		s = al
		t = am
		u = X
		v = C
		w = F
		x = U
		y = 34
		goto a
	}
	gU = ue
	goto eh
ei:
	uh = 18698088
	ui = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, _consts[7])) = ui - gU
	uj = 18698124
	uk = *(*int32)(unsafe.Add(a, _consts[8]))
	k8 = uk - 1
	*(*int32)(unsafe.Add(a, _consts[8])) = k8
	k9 = k8
	goto ej
el:
	um = *(*int32)(unsafe.Add(a, _consts[9]))
	eX = um
	goto em
en:
	m.StepsLeft = b - 1
	m.T0[eX].(func(*base.Module, int32))(m, H)
	a = m.M
	b = m.StepsLeft
	uo = m.G1
	if uo == 1 {
		e = eX
		f = z
		g = A
		h = b7
		i = b8
		j = H
		k = gV
		l = J
		n = c
		o = b9
		p = aD
		q = E
		r = ak
		s = al
		t = am
		u = X
		v = C
		w = F
		x = U
		y = 35
		goto a
	}
	goto eo
eq:
	as = gW
	ci = b7
	bE = b8
	ao = H
	P = gX
	at = J
	Q = H
	aH = b9
	aI = aD
	aJ = ak
	aK = al
	aL = am
	aM = X
	aN = U
	goto e
es:
	us = base.B2i32(C == 0)
	if C == 0 {
		as = L
		ci = us
		bE = eY
		ao = gY
		P = K
		at = J
		Q = c
		aH = c4
		aI = c5
		aJ = c6
		aK = eZ
		aL = c7
		aM = c8
		aN = c9
		goto e
	}
	m.StepsLeft = b - 1
	e0 = Fn2386(m, eY)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(R)+35)) = uint8(e0)
	lc = 65
	if lc <= e0 {
		goto hQ
	}
	gZ = lc
hR:
	*(*uint8)(unsafe.Add(a, uint32(R)+35)) = uint8(gZ)
	le = gZ
hS:
	ut = *(*int32)(unsafe.Add(a, uint32(z)+12))
	e1 = ut
	g0 = e0
	g1 = le
	goto et
hQ:
	ld = 67
	if e0 != 69 {
		le = ld
		goto hS
	}
	gZ = ld
	goto hR
eu:
	m.StepsLeft = b - 1
	uv = Fn1876(m, L, e1)
	a = m.M
	b = m.StepsLeft
	uw = m.G1
	if uw == 1 {
		e = L
		f = z
		g = A
		h = e1
		i = g0
		j = g1
		k = K
		l = J
		n = c
		o = c4
		p = c5
		q = E
		r = c6
		s = eZ
		t = c7
		u = c8
		v = C
		w = F
		x = c9
		y = 36
		goto a
	}
	g2 = uv
	goto ev
ew:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g2
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(L)+19)))
	if g3 == 0 {
		goto hT
	}
	lg = g3 - 1
	*(*uint8)(unsafe.Add(a, uint32(L)+19)) = uint8(lg)
	e2 = L + 132
	e3 = lg & 255
	lh = *(*int32)(unsafe.Add(a, uint32(e2+e3<<2)))
	if e3 != 0 {
		goto hU
	}
	uz = *(*int32)(unsafe.Add(a, uint32(L)+48))
	li = uz
	lj = lh
	lk = e3
	ll = e2
hV:
	lm = li + 1
	*(*int32)(unsafe.Add(a, uint32(L)+48)) = lm
	lp = lj
	lq = lk
	lr = ll
	ls = lm
hW:
	lt = *(*int32)(unsafe.Add(a, uint32(C)))
	e4 = base.B2i32(lt <= 0)
	e5 = lt
	ah = lp
	g4 = lq
	g5 = lr
	ai = ls
	goto ex
hU:
	ln = 2
	lo = g3 - ln
	*(*uint8)(unsafe.Add(a, uint32(L)+19)) = uint8(lo)
	uA = *(*int32)(unsafe.Add(a, uint32(e2+lo&255<<(uint(ln)%32))))
	lp = lh
	lq = e3
	lr = e2
	ls = uA
	goto hW
hT:
	uy = *(*int32)(unsafe.Add(a, uint32(L)+48))
	lf = uy + 1
	li = lf
	lj = lf
	lk = c4
	ll = c5
	goto hV
ey:
	if e4 != 0 {
		mn = e4
		ho = e5
		fr = J
		fs = g4
		ft = g5
		fu = c6
		fv = c7
		fw = c8
		fx = c9
		goto fo
	}
	lu = C + 8
	lv = J
	lw = e5 + 1
	goto ez
eB:
	uD = *(*int32)(unsafe.Add(a, uint32(aE)))
	lA = 0
	da = base.B2i32(aF == lA)
	a0 = uD
	e6 = lA
	goto eC
eD:
	if da != 0 {
		dd = da
		aG = e6
		bA = aF
		a1 = bx
		a2 = by
		a3 = bz
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(R)+44)) = 1155
	*(*int32)(unsafe.Add(a, uint32(R)+40)) = 1156
	*(*int32)(unsafe.Add(a, uint32(R)+36)) = L
	uF = 1
	*(*uint16)(unsafe.Add(a, uint32(R)+56)) = uint16(uF)
	if a0 != 0 {
		e7 = R + 36
		goto eE
	}
	dd = da
	aG = aF
	bA = aF
	a1 = bx
	a2 = by
	a3 = bz
	goto m
eF:
	m.StepsLeft = b - 1
	uH = Fn1838(m, e7, a0)
	a = m.M
	b = m.StepsLeft
	uI = m.G1
	if uI == 1 {
		e = L
		f = z
		g = A
		h = e7
		i = a0
		j = ah
		k = K
		l = e6
		n = c
		o = aE
		p = aF
		q = E
		r = bx
		s = ai
		t = aV
		u = by
		v = C
		w = F
		x = bz
		y = 37
		goto a
	}
	lB = uH
	goto eG
eH:
	uK = int32(*(*uint16)(unsafe.Add(a, uint32(R)+56)))
	lC = 0
	lD = base.B2i32(uK == lC)
	if lD != lC {
		lE = *(*int32)(unsafe.Add(a, uint32(K)))
		uL = int32(*(*uint8)(unsafe.Add(a, uint32(lE)+83)))
		e8 = uL
		cb = lE
		goto eI
	}
	dd = lD
	aG = aF
	bA = aF
	a1 = bx
	a2 = by
	a3 = bz
	goto m
eJ:
	if e8 != 0 {
		g9 = e8
		ha = cb
		hb = aF
		hc = bx
		hd = by
		he = bz
		goto x
	}
	lF = aF * 20
	uN = *(*int32)(unsafe.Add(a, uint32(K)+104))
	g6 = lF + uN
	uO = int32(*(*int8)(unsafe.Add(a, uint32(g6-19))))
	lG = g6 - 4
	uP = *(*int32)(unsafe.Add(a, uint32(lG)))
	e9 = lG
	fa = g6
	db = lF
	cc = uO
	cd = uP
	goto eK
eL:
	m.StepsLeft = b - 1
	Fn1856(m, cb, cc, cd)
	a = m.M
	b = m.StepsLeft
	uR = m.G1
	if uR == 1 {
		e = L
		f = z
		g = A
		h = e9
		i = a0
		j = ah
		k = K
		l = cb
		n = c
		o = aE
		p = fa
		q = E
		r = db
		s = ai
		t = aV
		u = cc
		v = C
		w = F
		x = cd
		y = 38
		goto a
	}
	goto eM
eN:
	*(*int32)(unsafe.Add(a, uint32(e9))) = 0
	uT = 191
	*(*uint16)(unsafe.Add(a, uint32(fa-20))) = uint16(uT)
	g7 = *(*int32)(unsafe.Add(a, uint32(K)))
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(g7)+83)))
	if lH != 0 {
		g9 = lH
		ha = cb
		hb = g7
		hc = db
		hd = cc
		he = cd
		goto x
	}
	uU = *(*int32)(unsafe.Add(a, uint32(K)+104))
	g8 = db + uU
	uV = int32(*(*int8)(unsafe.Add(a, uint32(g8)+1)))
	uW = *(*int32)(unsafe.Add(a, uint32(g8)+16))
	fb = uW
	dc = g8
	fc = g7
	fd = uV
	goto eO
eP:
	m.StepsLeft = b - 1
	Fn1856(m, fc, fd, fb)
	a = m.M
	b = m.StepsLeft
	uY = m.G1
	if uY == 1 {
		e = L
		f = z
		g = A
		h = fb
		i = a0
		j = ah
		k = K
		l = dc
		n = c
		o = aE
		p = fc
		q = E
		r = fd
		s = ai
		t = aV
		u = cc
		v = C
		w = F
		x = cd
		y = 39
		goto a
	}
	goto eQ
eR:
	*(*int32)(unsafe.Add(a, uint32(dc)+16)) = 0
	u0 = 191
	*(*uint16)(unsafe.Add(a, uint32(dc))) = uint16(u0)
	goto eS
eT:
	u2 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	lI = u2 & -33554433
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = lI
	lJ = lI
	lK = 0
	goto eU
eV:
	m.StepsLeft = b - 1
	Fn2285(m, L, a0, ah)
	a = m.M
	b = m.StepsLeft
	u4 = m.G1
	if u4 == 1 {
		e = L
		f = z
		g = A
		h = dd
		i = a0
		j = ah
		k = K
		l = aG
		n = c
		o = aE
		p = bA
		q = E
		r = a1
		s = ai
		t = aV
		u = a2
		v = C
		w = F
		x = a3
		y = 40
		goto a
	}
	goto eW
eX:
	lL = *(*int32)(unsafe.Add(a, uint32(K)+108))
	u6 = *(*int32)(unsafe.Add(a, uint32(K)+112))
	de = base.B2i32(lL < u6)
	fe = lL
	goto eY
eZ:
	lM = u7
	goto e0
e1:
	u8 = m.G1
	if base.B2i32(u8 == 0)|base.B2i32(d == 41) != 0 {
		goto hX
	}
	hf = fe
hY:
	vb = m.G1
	if vb == 0 {
		lS = de
		df = hf
		fg = bA
		goto e5
	}
	ff = hf
	goto e2
hX:
	lN = 1
	m.StepsLeft = b - 1
	u9 = Fn1852(m, K, 98, ah, lN, ai)
	a = m.M
	b = m.StepsLeft
	va = m.G1
	if va == lN {
		e = L
		f = z
		g = A
		h = de
		i = fe
		j = ah
		k = K
		l = aG
		n = c
		o = aE
		p = bA
		q = E
		r = a1
		s = ai
		t = aV
		u = a2
		v = C
		w = F
		x = a3
		y = 41
		goto a
	}
	hf = u9
	goto hY
e3:
	lO = 1
	*(*int32)(unsafe.Add(a, uint32(K)+108)) = ff + lO
	lP = ff * 20
	vd = *(*int32)(unsafe.Add(a, uint32(K)+104))
	ce = lP + vd
	*(*int32)(unsafe.Add(a, uint32(ce)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(ce)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(ce)+8)) = lO
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(ce))) = 98
	lQ = lP
	lR = ce
	goto e4
e6:
	vf = *(*int32)(unsafe.Add(a, uint32(K)))
	vg = int32(*(*uint8)(unsafe.Add(a, uint32(vf)+83)))
	fh = vg
	goto e7
e8:
	if fh != 0 {
		lV = fh
		lW = df
		goto fc
	}
	vi = *(*int32)(unsafe.Add(a, uint32(K)+104))
	if df < 0 {
		goto hZ
	}
	lT = df
h0:
	fi = R + 35
	fj = vi + lT*20
	goto e9
hZ:
	vj = *(*int32)(unsafe.Add(a, uint32(K)+108))
	lT = vj - 1
	goto h0
fa:
	lU = 1
	m.StepsLeft = b - 1
	Fn1842(m, K, fj, fi, lU)
	a = m.M
	b = m.StepsLeft
	vl = m.G1
	if vl == lU {
		e = L
		f = z
		g = A
		h = fi
		i = fj
		j = ah
		k = K
		l = aG
		n = c
		o = aE
		p = fg
		q = E
		r = a1
		s = ai
		t = aV
		u = a2
		v = C
		w = F
		x = a3
		y = 42
		goto a
	}
	goto fb
fd:
	lX = *(*int32)(unsafe.Add(a, uint32(K)+108))
	vn = *(*int32)(unsafe.Add(a, uint32(K)+112))
	dg = base.B2i32(lX < vn)
	cf = lX
	goto fe
ff:
	lY = vo
	goto fg
fh:
	vp = m.G1
	if base.B2i32(vp == 0)|base.B2i32(d == 43) != 0 {
		goto h1
	}
	hl = dg
h2:
	v7 = m.G1
	if v7 == 0 {
		mg = hl
		hm = cf
		goto fl
	}
	mb = hl
	goto fi
h1:
	hg = 0
	vq = m.G1
	if vq == 2 {
		goto h3
	}
	a4 = K
	fk = 140
	fl = A
	fm = ai
	fn = ah
	hh = 1
	lZ = hg
h4:
	vC = m.G1
	if vC == 2 {
		goto h5
	}
	l4 = hg
h6:
	vJ = m.G1
	vK = m.G1
	if vK != 0 {
		goto h7
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(a4)+108))
	vL = *(*int32)(unsafe.Add(a, uint32(a4)+112))
	fo = l5
	l6 = base.B2i32(l5 < vL)
h8:
	if l6 != 0 {
		goto h9
	}
	l7 = 1
ia:
	if l7 != 0 {
		goto ib
	}
	fp = fo
ic:
	vQ = m.G1
	if vQ == 0 {
		goto id
	}
ie:
	hk = fp
ig:
	vS = m.G1
	if vS == 0 {
		goto ih
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	v6 = m.G1
	if v6 == 1 {
		e = L
		f = z
		g = A
		h = dg
		i = cf
		j = ah
		k = K
		l = aG
		n = c
		o = aE
		p = fg
		q = E
		r = a1
		s = ai
		t = aV
		u = a2
		v = C
		w = F
		x = a3
		y = 43
		goto a
	}
	hl = ma
	goto h2
h3:
	vr = m.G2
	vs = m.G2
	vt = *(*int32)(unsafe.Add(a, uint32(vs)))
	*(*int32)(unsafe.Add(a, uint32(vr))) = vt - 28
	vu = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(vu)))
	vv = *(*int32)(unsafe.Add(a, uint32(bB)))
	vw = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	vx = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	vy = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	vz = *(*int32)(unsafe.Add(a, uint32(bB)+16))
	vA = *(*int32)(unsafe.Add(a, uint32(bB)+20))
	vB = *(*int32)(unsafe.Add(a, uint32(bB)+24))
	a4 = vv
	fk = vw
	fl = vx
	fm = vy
	fn = vz
	hh = vA
	lZ = vB
	goto h4
ii:
	vX = m.G2
	vY = *(*int32)(unsafe.Add(a, uint32(vX)))
	*(*int32)(unsafe.Add(a, uint32(vY))) = 0
	vZ = m.G2
	v0 = m.G2
	v1 = *(*int32)(unsafe.Add(a, uint32(v0)))
	*(*int32)(unsafe.Add(a, uint32(vZ))) = v1 + 4
	v2 = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(v2)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = a4
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = fk
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = fl
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = fm
	*(*int32)(unsafe.Add(a, uint32(bD)+16)) = fn
	*(*int32)(unsafe.Add(a, uint32(bD)+20)) = hh
	*(*int32)(unsafe.Add(a, uint32(bD)+24)) = fo
	v3 = m.G2
	v4 = m.G2
	v5 = *(*int32)(unsafe.Add(a, uint32(v4)))
	*(*int32)(unsafe.Add(a, uint32(v3))) = v5 + 28
	ma = 0
	goto D
h5:
	vD = m.G2
	vE = m.G2
	vF = *(*int32)(unsafe.Add(a, uint32(vE)))
	*(*int32)(unsafe.Add(a, uint32(vD))) = vF - 4
	vG = m.G2
	vH = *(*int32)(unsafe.Add(a, uint32(vG)))
	vI = *(*int32)(unsafe.Add(a, uint32(vH)))
	l4 = vI
	goto h6
h7:
	fo = lZ
	l6 = hg
	goto h8
h9:
	l7 = vJ
	goto ia
ib:
	vM = m.G1
	l8 = 0
	if base.B2i32(vM == l8)|base.B2i32(l4 == l8) != 0 {
		goto ij
	}
	hi = fo
ik:
	vP = m.G1
	if vP == 0 {
		hk = hi
		goto ig
	}
	fp = hi
	goto ic
ij:
	m.StepsLeft = b - 1
	vN = Fn1852(m, a4, fk, fl, fm, fn)
	a = m.M
	b = m.StepsLeft
	vO = m.G1
	if vO == 1 {
		goto ii
	}
	hi = vN
	goto ik
id:
	*(*int32)(unsafe.Add(a, uint32(a4)+108)) = fp + 1
	vR = *(*int32)(unsafe.Add(a, uint32(a4)+104))
	bC = vR + fp*20
	hj = 0
	*(*int32)(unsafe.Add(a, uint32(bC)+16)) = hj
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = fn
	*(*int32)(unsafe.Add(a, uint32(bC)+8)) = fm
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = fl
	*(*uint16)(unsafe.Add(a, uint32(bC)+2)) = uint16(hj)
	*(*uint8)(unsafe.Add(a, uint32(bC))) = uint8(fk)
	*(*uint8)(unsafe.Add(a, uint32(bC)+1)) = uint8(hj)
	goto ie
ih:
	vT = *(*int32)(unsafe.Add(a, uint32(a4)))
	vU = int32(*(*uint8)(unsafe.Add(a, uint32(vT)+83)))
	if vU == 0 {
		goto il
	}
im:
	ma = hk
	goto D
il:
	vV = *(*int32)(unsafe.Add(a, uint32(a4)+104))
	l9 = vV + hk*20
	*(*int32)(unsafe.Add(a, uint32(l9)+16)) = hh
	vW = 253
	*(*uint8)(unsafe.Add(a, uint32(l9)+1)) = uint8(vW)
	goto im
fj:
	mc = 1
	*(*int32)(unsafe.Add(a, uint32(K)+108)) = cf + mc
	md = cf * 20
	v9 = *(*int32)(unsafe.Add(a, uint32(K)+104))
	cg = md + v9
	*(*int32)(unsafe.Add(a, uint32(cg)+16)) = mc
	*(*int32)(unsafe.Add(a, uint32(cg)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(cg)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(cg)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(cg))) = 64908
	me = md
	mf = cg
	goto fk
fm:
	mh = aE + 16
	hn = 1
	fq = aV - hn
	mi = base.B2i32(hn < fq)
	if hn < fq {
		lx = mi
		ly = hm
		lz = aG
		aE = mh
		aF = aG
		bx = a1
		aV = fq
		by = a2
		bz = a3
		goto eA
	}
	mj = mi
	mk = mh
	ml = aG
	mm = fq
	goto fn
fp:
	if ah == 0 {
		hp = ho
		goto E
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(L)+19)))
	if 7 < uint32(dh) {
		hp = dh
		goto E
	}
	wc = dh + 1
	*(*uint8)(unsafe.Add(a, uint32(L)+19)) = uint8(wc)
	*(*int32)(unsafe.Add(a, uint32(dh<<2+L)+132)) = ah
	hp = dh
E:
	wd = base.B2i32(ai == 0)
	if ai == 0 {
		as = L
		ci = wd
		bE = hp
		ao = ah
		P = K
		at = fr
		Q = c
		aH = fs
		aI = ft
		aJ = fu
		aK = ai
		aL = fv
		aM = fw
		aN = fx
		goto e
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(L)+19)))
	we = base.B2i32(7 < uint32(ch))
	if 7 < uint32(ch) {
		as = L
		ci = we
		bE = ch
		ao = ah
		P = K
		at = fr
		Q = c
		aH = fs
		aI = ft
		aJ = fu
		aK = ai
		aL = fv
		aM = fw
		aN = fx
		goto e
	}
	wf = ch + 1
	*(*uint8)(unsafe.Add(a, uint32(L)+19)) = uint8(wf)
	mo = ch<<2 + L
	*(*int32)(unsafe.Add(a, uint32(mo)+132)) = ai
	mp = mo
	mq = ch
	goto fq
fr:
	if E != 0 {
		goto in
	}
io:
	fy = base.B2i32(Q == 0)
	goto fs
in:
	wh = 1
	*(*uint8)(unsafe.Add(a, uint32(E)+4)) = uint8(wh)
	goto io
ft:
	if fy != 0 {
		aP = fy
		a5 = bE
		aQ = ao
		goto d
	}
	mr = *(*int32)(unsafe.Add(a, uint32(P)))
	wj = int32(*(*uint8)(unsafe.Add(a, uint32(mr)+83)))
	fz = base.B2i32(wj == 0)
	di = mr
	goto fu
fv:
	if fz != 0 {
		mA = fz
		mB = di
		goto fO
	}
	ms = *(*int32)(unsafe.Add(a, uint32(di)+552))
	if ms != 0 {
		aP = ms
		a5 = di
		aQ = ao
		goto d
	}
	mt = *(*int32)(unsafe.Add(a, uint32(Q)))
	hq = mt - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = hq
	if hq != 0 {
		aP = mt
		a5 = hq
		aQ = ao
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	wl = *(*int32)(unsafe.Add(a, uint32(aO)+380))
	if uint32(wl) <= uint32(Q) {
		goto ip
	}
	wm = *(*int32)(unsafe.Add(a, uint32(aO)+372))
	if uint32(wm) <= uint32(Q) {
		goto iq
	}
	wn = *(*int32)(unsafe.Add(a, uint32(aO)+376))
	if !(uint32(Q) < uint32(wn)) {
		mv = *(*int32)(unsafe.Add(a, uint32(aO)+360))
		*(*int32)(unsafe.Add(a, uint32(Q))) = mv
		*(*int32)(unsafe.Add(a, uint32(aO)+360)) = Q
		aP = mv
		a5 = aO
		aQ = ao
		goto d
	}
ip:
	wo = *(*int32)(unsafe.Add(a, uint32(aO)+552))
	dj = base.B2i32(wo == 0)
	bF = aO
	goto fw
iq:
	mu = *(*int32)(unsafe.Add(a, uint32(aO)+368))
	*(*int32)(unsafe.Add(a, uint32(Q))) = mu
	*(*int32)(unsafe.Add(a, uint32(aO)+368)) = Q
	aP = mu
	a5 = aO
	aQ = ao
	goto d
fx:
	mw = wp
	goto fy
fz:
	wq = m.G1
	if base.B2i32(wq == 0)|base.B2i32(d == 44) != 0 {
		goto ir
	}
is:
	ws = m.G1
	if ws == 0 {
		aP = dj
		a5 = bF
		aQ = ao
		goto d
	}
	goto fA
ir:
	m.StepsLeft = b - 1
	Fn1657(m, bF, Q)
	a = m.M
	b = m.StepsLeft
	wr = m.G1
	if wr == 1 {
		e = as
		f = z
		g = A
		h = dj
		i = bF
		j = ao
		k = P
		l = at
		n = Q
		o = aH
		p = aI
		q = E
		r = aJ
		s = aK
		t = aL
		u = aM
		v = C
		w = F
		x = aN
		y = 44
		goto a
	}
	goto is
fB:
	wu = *(*int32)(unsafe.Add(a, _consts[5]))
	fA = base.B2i32(wu == 0)
	goto fC
fD:
	if fA != 0 {
		mz = fA
		fC = bF
		goto fJ
	}
	ww = *(*int32)(unsafe.Add(a, _consts[6]))
	fB = ww
	goto fE
fF:
	m.StepsLeft = b - 1
	wy = m.T0[fB].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	b = m.StepsLeft
	wz = m.G1
	if wz == 1 {
		e = as
		f = z
		g = A
		h = fB
		i = bF
		j = ao
		k = P
		l = at
		n = Q
		o = aH
		p = aI
		q = E
		r = aJ
		s = aK
		t = aL
		u = aM
		v = C
		w = F
		x = aN
		y = 45
		goto a
	}
	hr = wy
	goto fG
fH:
	wB = 18698088
	wC = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, _consts[7])) = wC - hr
	wD = 18698124
	wE = *(*int32)(unsafe.Add(a, _consts[8]))
	mx = wE - 1
	*(*int32)(unsafe.Add(a, _consts[8])) = mx
	my = mx
	goto fI
fK:
	wG = *(*int32)(unsafe.Add(a, _consts[9]))
	dk = wG
	goto fL
fM:
	m.StepsLeft = b - 1
	m.T0[dk].(func(*base.Module, int32))(m, Q)
	a = m.M
	b = m.StepsLeft
	wI = m.G1
	if wI == 1 {
		e = as
		f = z
		g = A
		h = dk
		i = fC
		j = ao
		k = P
		l = at
		n = Q
		o = aH
		p = aI
		q = E
		r = aJ
		s = aK
		t = aL
		u = aM
		v = C
		w = F
		x = aN
		y = 46
		goto a
	}
	goto fN
fP:
	mC = *(*int32)(unsafe.Add(a, uint32(P)+104))
	if F < 0 {
		goto it
	}
	mD = F
iu:
	mE = mC + mD*20
	wM = int32(*(*uint8)(unsafe.Add(a, uint32(mE)+1)))
	dl = base.B2i32(wM == 0)
	bG = mE
	fD = mC
	goto fQ
it:
	wL = *(*int32)(unsafe.Add(a, uint32(P)+108))
	mD = wL - 1
	goto iu
fR:
	mF = wN
	goto fS
fT:
	wO = m.G1
	if base.B2i32(wO == 0)|base.B2i32(d == 47) != 0 {
		goto iv
	}
iw:
	wQ = m.G1
	if wQ == 0 {
		aP = dl
		a5 = bG
		aQ = fD
		goto d
	}
	goto fU
iv:
	m.StepsLeft = b - 1
	Fn1842(m, P, bG, Q, -9)
	a = m.M
	b = m.StepsLeft
	wP = m.G1
	if wP == 1 {
		e = as
		f = z
		g = A
		h = dl
		i = bG
		j = fD
		k = P
		l = at
		n = Q
		o = aH
		p = aI
		q = E
		r = aJ
		s = aK
		t = aL
		u = aM
		v = C
		w = F
		x = aN
		y = 47
		goto a
	}
	goto iw
fV:
	wS = 247
	*(*uint8)(unsafe.Add(a, uint32(bG)+1)) = uint8(wS)
	*(*int32)(unsafe.Add(a, uint32(bG)+16)) = Q
	goto fW
fX:
	cj = a5
	mH = aP
	goto fY
fZ:
	mI = wT
	goto f0
f1:
	wW = m.G1
	if base.B2i32(wW == 0)|base.B2i32(d == 48) != 0 {
		goto ix
	}
	hs = A
iy:
	wZ = m.G1
	if wZ == 0 {
		mN = hs
		mO = cj
		mP = aQ
		goto f5
	}
	ht = hs
	goto f2
ix:
	mJ = 0
	m.StepsLeft = b - 1
	wX = Fn1852(m, P, 138, A, mJ, mJ)
	a = m.M
	b = m.StepsLeft
	wY = m.G1
	if wY == 1 {
		e = as
		f = z
		g = A
		h = aP
		i = cj
		j = aQ
		k = P
		l = at
		n = Q
		o = aH
		p = aI
		q = E
		r = aJ
		s = aK
		t = aL
		u = aM
		v = C
		w = F
		x = aN
		y = 48
		goto a
	}
	hs = wX
	goto iy
f3:
	*(*int32)(unsafe.Add(a, uint32(P)+108)) = cj + 1
	mK = *(*int32)(unsafe.Add(a, uint32(P)+104))
	dm = mK + cj*20
	*(*int32)(unsafe.Add(a, uint32(dm)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(dm)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(dm)+4)) = ht
	*(*int32)(unsafe.Add(a, uint32(dm))) = 138
	mL = dm
	mM = mK
	goto f4
f6:
	fE = mO
	fF = mP
	fG = at
	mR = z
	goto f9
f7:
	mQ = 18698504
	goto f8
ga:
	mS = w1
	goto gb
gc:
	w9 = m.G1
	if base.B2i32(w9 == 0)|base.B2i32(d == 49) != 0 {
		goto iz
	}
iA:
	xc = m.G1
	if xc == 0 {
		goto y
	}
	goto gd
iz:
	mT = 1
	m.StepsLeft = b - 1
	xa = Fn1852(m, P, 68, fF, fG, mT)
	a = m.M
	b = m.StepsLeft
	xb = m.G1
	if xb == mT {
		e = as
		f = z
		g = mN
		h = aP
		i = fE
		j = fF
		k = P
		l = fG
		n = Q
		o = aH
		p = aI
		q = E
		r = aJ
		s = aK
		t = aL
		u = aM
		v = C
		w = F
		x = aN
		y = 49
		goto a
	}
	goto iA
ge:
	mU = 1
	*(*int32)(unsafe.Add(a, uint32(P)+108)) = fE + mU
	xe = *(*int32)(unsafe.Add(a, uint32(P)+104))
	dn = xe + fE*20
	*(*int32)(unsafe.Add(a, uint32(dn)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(dn)+12)) = mU
	*(*int32)(unsafe.Add(a, uint32(dn)+8)) = fG
	*(*int32)(unsafe.Add(a, uint32(dn)+4)) = fF
	*(*int32)(unsafe.Add(a, uint32(dn))) = 68
	goto y
gf:
	mV = 0
	*(*int32)(unsafe.Add(a, uint32(as)+32)) = mV
	*(*uint8)(unsafe.Add(a, uint32(as)+19)) = uint8(mV)
	goto b
gg:
	m.G0 = R - -64
	goto gh
}
func Fn5036(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, Di, Dj, Dk, Dl, Dm, ar, Dn, Do, Dp, Dq, Dr, Ds, Dt, Du, Dv int32
	var Dw, Dx, Dy, Dz, DA, DB, DC, DD, DE, DF, DG, DH, DI, DJ, DK, DL int32
	var DM, DN, DO, DP, DQ, DR, DS, DT, DU, DV, e5, ay, az, aa, t0, ck int32
	var e6, aI, aB, dp, aM, t1, cT, cU, cV, aN, aO, cW, cX, aP, aQ, aR int32
	var aS, aT, cY, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, DW, DX, DY int32
	var DZ, D0, D1, D2, a4, D3, t2, t3, oj, ax, D4, t4, D5, D6, jY, D7 int32
	var D8, hM, jZ, D9, Ea, t5, Eb, j0, Ec, Ed, j1, hN, a9, Ee, Ef, hO int32
	var Eg, t6, Eh, ok, Ei, Ej, Ek, El, Em, t7, En, Eo, t8, t9, Ep, Eq int32
	var Er, Es, Et, Eu, Ev, ua, Ew, Ex, j2, Ey, ol, ub, Ez, EA, om, on int32
	var j3, EB, uc, EC, ED, oo, EE, ud, EF, EG, ue, j4, EH, EI, EJ, EK int32
	var EL, EM, EN, uf, EO, EP, EQ, op, ER, ug, j5, ES, j6, ET, EU, EV int32
	var EW, EX, j7, EY, EZ, E0, E1, j8, oq, or, uh, E2, E3, E4, E5, E6 int32
	var E7, E8, ui, E9, Fa, Fb, os, ot, Fc, uj, Fd, Fe, uk, Ff, Fg, Fh int32
	var Fi, Fj, Fk, Fl, j9, Fm, Fn, Fo, ul, Fp, ou, Fq, bY, Fr, ka, Fs int32
	var um, Ft, un, Fu, uo, Fv, hP, Fw, up, Fx, ov, Fy, Fz, FA, FB, FC int32
	var uq, FD, FE, ur, us, FF, FG, FH, FI, FJ, FK, FL, ut, FM, FN, kb int32
	var FO, ow, uu, FP, FQ, ox, oy, kc, FR, uv, FS, FT, oz, FU, uw, FV int32
	var FW, ux, kd, FX, FY, FZ, F0, F1, F2, F3, uy, F4, F5, F6, oA, F7 int32
	var uz, dq, F8, uA, F9, Ga, oB, oC, Gb, Gc, Gd, Ge, Gf, Gg, a5, Gh int32
	var Gi, Gj, Gk, Gl, Gm, Gn, Go, Gp, Gq, Gr, Gs, Gt, Gu, Gv, Gw, Gx int32
	var uB, uC, uD, e7, uE, uF, uG, uH, uI, uJ, uK, uL, uM, uN, uO, uP int32
	var oD, Gy, Gz, GA, GB, GC, GD, GE, cG, GF, uQ, oE, oF, uR, uS, uT int32
	var cZ, dr, e8, uU, ke, oG, uV, hQ, uW, cl, oH, oI, bk, cH, oJ, cm int32
	var oK, GG, uX, bZ, kf, GH, kg, uY, GI, cI, GJ, uZ, hR, u0, u1, hS int32
	var GK, u2, hT, u3, u4, hU, GL, oL, hV, u5, u6, hW, GM, u7, u8, cn int32
	var co, ds, GN, kh, oM, GO, u9, va, vb, vc, oN, oO, ki, e9, fa, kj int32
	var vd, GP, ve, vf, hX, kk, vg, GQ, vh, kl, km, bl, kn, hY, ba, fb int32
	var c0, GR, ko, GS, vi, oP, GT, GU, GV, GW, GX, kp, GY, GZ, G3, G4 int32
	var kq, oQ, vj, vk, G5, G6, G7, G8, G9, Ha, Hb, vl, Hc, Hd, He, oR int32
	var oS, Hf, vm, Hg, Hh, vn, Hi, Hj, Hk, Hl, Hm, Hn, Ho, kr, Hp, Hq int32
	var Hr, vo, Hs, oT, Ht, Hu, Hv, vp, bm, Hw, ks, Hx, Hy, vq, Hz, vr int32
	var HA, dT, HB, HC, vs, vt, kt, vu, hZ, HD, HE, HF, dU, vv, HG, HH int32
	var HI, vw, vx, HJ, vy, vz, vA, ku, kv, kw, kx, HK, HL, HM, oU, HN int32
	var cJ, dV, dW, c1, dt, HO, HP, ky, h0, HQ, vB, HR, HS, oV, kz, kA int32
	var kB, HT, HU, HV, oW, HW, vC, oX, oY, oZ, o0, HX, HY, vD, kC, fc int32
	var fd, fe, ff, fg, fh, fi, fj, fk, HZ, vE, vF, kD, H0, o1, H1, H2 int32
	var H3, H4, H5, vG, H6, H7, vH, vI, H8, H9, Ia, Ib, Ic, Id, Ie, vJ int32
	var If, Ig, o2, vK, o3, o4, Ih, vL, Ii, Ij, Ik, Il, Im, In, Io, Ip int32
	var vM, Iq, Ir, Is, It, Iu, Iv, kE, Iw, Ix, Iy, kF, fl, Iz, IA, IB int32
	var kG, IC, vN, vO, vP, o5, vQ, vR, vS, vT, vU, vV, vW, vX, vY, ID int32
	var o6, vZ, v0, dX, o7, h1, o8, o9, pa, pb, pc, pd, pe, IE, IF, h2 int32
	var IG, v1, IH, pf, II, IJ, IK, IL, IM, v2, IN, IO, v3, v4, IP, IQ int32
	var IR, IS, IT, IU, IV, v5, IW, IX, kH, IY, pg, v6, IZ, I0, ph, pi int32
	var kI, I1, v7, I2, I3, pj, I4, v8, I5, I6, v9, kJ, I7, I8, I9, Ja int32
	var Jb, Jc, Jd, wa, Je, Jf, Jg, pk, Jh, wb, kK, Ji, Jj, Jk, Jl, Jm int32
	var Jn, wc, Jo, Jp, h3, h4, Jq, Jr, Js, Jt, Ju, Jv, Jw, pl, Jx, wd int32
	var Jy, we, wf, Jz, JA, wg, JB, pm, JC, JD, pn, JE, JF, wh, JG, JH int32
	var wi, wj, wk, JI, JJ, JK, JL, JM, JN, wl, JO, JP, JQ, JR, JS, wm int32
	var JT, JU, JV, wn, wo, JW, c2, c3, c4, c5, c6, c7, c8, c9, da, db int32
	var dc, dd, JX, JY, JZ, J0, J1, J2, a6, J3, J4, J5, wp, J6, po, J7 int32
	var bO, dY, aJ, J8, wq, J9, pp, h5, Ka, wr, Kb, pq, Kc, Kd, Ke, Kf int32
	var Kg, ws, Kh, Ki, wt, wu, Kj, Kk, Kl, Km, Kn, Ko, Kp, wv, Kq, Kr int32
	var kL, Ks, pr, ww, Kt, Ku, ps, pt, kM, Kv, wx, Kw, Kx, pu, Ky, wy int32
	var Kz, KA, wz, kN, KB, KC, KD, KE, KF, KG, KH, wA, KI, KJ, KK, pv int32
	var KL, wB, aA, KM, pw, wC, kO, du, b0, px, h6, cp, cq, KN, wD, KO int32
	var fm, bP, KP, wE, KQ, KR, KS, kP, wF, KT, KU, wG, wH, py, h7, KV int32
	var wI, pz, KW, KX, KY, KZ, K0, kQ, K1, K2, K3, K4, kR, pA, wJ, wK int32
	var K5, K6, K7, K8, K9, La, Lb, wL, Lc, Ld, Le, pB, pC, Lf, wM, Lg int32
	var Lh, wN, Li, Lj, Lk, Ll, Lm, Ln, Lo, kS, Lp, Lq, Lr, wO, Ls, kT int32
	var Lt, wP, Lu, Lv, Lw, Lx, Ly, pD, Lz, LA, LB, kU, pE, pF, LC, LD int32
	var LE, LF, LG, LH, LI, LJ, wQ, wR, LK, LL, wS, LM, LN, LO, LP, LQ int32
	var LR, LS, pG, LT, LU, LV, wT, LW, cr, LX, kV, LY, wU, LZ, pH, pI int32
	var L0, L2, kW, L6, wV, L9, Ma, wW, Mb, dZ, wX, fn, Mc, Md, kX, Me int32
	var wY, Mf, Mg, pJ, Mh, Mi, wZ, Mj, Mk, Ml, Mm, Mn, pK, Mo, Mp, Mq int32
	var kY, pL, pM, Mr, Ms, Mt, Mu, Mv, Mw, Mx, My, w0, w1, Mz, MA, w2 int32
	var MB, MC, MD, ME, MF, MG, MH, pN, MI, MJ, MK, w3, ML, d0, MM, w4 int32
	var MN, w5, w6, MO, pO, pP, cK, fo, MP, MQ, MR, fp, MS, kZ, MT, MU int32
	var MV, pQ, MW, k0, w7, w8, w9, xa, xb, xc, xd, xe, xf, MX, xg, fq int32
	var d1, pR, fr, fs, ft, d2, fu, MY, k1, MZ, k2, xh, xi, xj, pS, pT int32
	var pU, pV, pW, pX, pY, M0, M1, k3, M2, M3, M4, pZ, k4, p0, p1, p2 int32
	var p3, p4, p5, p6, p7, M5, xk, p8, xl, xm, xn, xo, xp, xq, xr, xs int32
	var xt, M6, xu, xv, xw, xx, xy, xz, xA, xB, p9, qa, k5, xC, M7, xD int32
	var xE, xF, xG, xH, xI, xJ, xK, xL, xM, xN, xO, xP, xQ, xR, xS, xT int32
	var xU, xV, xW, xX, qb, h8, h9, fv, ia, ib, ic, id, ie, ig, ih, ii int32
	var ij, ik, il, im, in, io, ip, iq, ir, is, it, iu, iv, iw, ix, iy int32
	var iz, iA, iB, iC, fw, fx, iD, iE, M8, M9, qc, Na, xY, xZ, qd, Nb int32
	var Nc, x0, bd, bn, aD, x1, qe, bo, bp, qf, d3, bb, qg, bq, br, aw int32
	var bs, bt, bu, bv, bw, bc, aE, aF, bx, be, by, bz, bA, bB, bC, bD int32
	var bE, bF, bG, bH, bf, Nd, x2, fy, k6, Ne, x3, Nf, x4, x5, Ng, k7 int32
	var qh, iF, av, at, Nh, Ni, qi, Nj, x6, Nk, x7, iG, x8, x9, iH, Nl int32
	var ya, iI, yb, yc, iJ, Nm, qj, iK, yd, ye, iL, Nn, yf, yg, cs, ct int32
	var dv, No, k8, qk, Np, yh, yi, yj, yk, ql, qm, k9, fz, fA, la, yl int32
	var Nq, ym, yn, fB, yo, lb, Nr, yp, cL, dw, qn, qo, Ns, Nt, Nu, iM int32
	var Nv, lc, Nw, yq, Nx, ld, Ny, Nz, NA, le, NB, lf, yr, ys, yt, yu int32
	var fC, yv, lg, NC, yw, qp, ND, qq, lh, cM, d4, NE, NF, yx, yy, iN int32
	var li, NG, qr, NH, NI, NJ, NK, NL, lj, NM, NN, NO, NP, lk, qs, yz int32
	var yA, NQ, NR, NS, NT, NU, NV, NW, yB, NX, NY, NZ, qt, qu, N0, yC int32
	var N1, N2, yD, N3, N4, N5, N6, N7, N8, N9, ll, Oa, Ob, Oc, yE, Od int32
	var qv, Oe, fD, de, df, cN, dg, Of, yF, lm, Og, qw, Oh, Oi, Oj, Ok int32
	var Ol, ln, Om, On, Oo, Op, lo, qx, yG, yH, Oq, Or, Os, Ot, Ou, Ov int32
	var Ow, yI, Ox, Oy, Oz, qy, qz, OA, yJ, OB, OC, yK, OD, OE, OF, OG int32
	var OH, OI, OJ, lp, OK, OL, OM, yL, ON, qA, OO, lq, qB, qC, lr, qD int32
	var OP, OQ, OR, yM, fE, yN, qE, qF, qG, OS, OT, OU, yO, qH, qI, qJ int32
	var ls, qK, OV, OW, OX, yP, yQ, iO, lt, d5, iP, OY, OZ, O0, yR, lu int32
	var O1, qL, lv, fF, lw, dx, dy, dz, dA, dB, O2, O3, O4, d6, O5, qM int32
	var yS, yT, yU, O6, yV, yW, lx, iQ, ly, O7, yX, O8, fG, O9, Pa, Pb int32
	var Pc, Pd, fH, Pe, Pf, Pg, Ph, Pi, Pj, cO, yY, qN, yZ, y0, y1, Pk int32
	var Pl, Pm, Pn, Po, Pp, Pq, y2, Pr, Ps, Pt, Pu, y3, y4, Pv, qO, y5 int32
	var qP, Pw, y6, y7, lz, iR, qQ, y8, Px, Py, Pz, qR, PA, y9, PB, PC int32
	var PD, PE, qS, za, PF, PG, PH, PI, PJ, PK, PL, PM, PN, PO, fI, PP int32
	var PQ, PR, PS, PT, PU, zb, zc, zd, ze, zf, qT, qU, qV, qW, zg, qX int32
	var lA, qY, qZ, q0, q1, q2, q3, q4, q5, q6, q7, q8, q9, ra, rb, rc int32
	var rd, re, rf, rg, rh, ri, rj, rk, rl, rm, rn, ro, rp, PV, zh, PW int32
	var lB, rq, rr, rs, rt, ru, rv, rw, rx, ry, rz, rA, rB, rC, rD, rE int32
	var rF, rG, rH, rI, rJ, rK, rL, rM, rN, rO, rP, rQ, rR, rS, rT, rU int32
	var rV, rW, rX, rY, PX, PY, PZ, P0, P1, P2, P3, P4, rZ, P5, P6, P7 int32
	var P8, P9, Qa, Qb, Qc, zi, Qd, Qe, Qf, Qg, Qh, Qi, Qj, zj, Qk, Ql int32
	var Qm, Qn, Qo, Qp, Qq, zk, aG, ab, U, zl, fJ, ac, d7, d8, d9, R int32
	var ea, P, ad, O, ae, S, T, af, ag, V, ah, ai, eb, W, aj, X int32
	var ak, Y, al, am, an, ao, ap, Z, aq, Qr, zm, au, lC, Qs, iS, Qt int32
	var zn, Qu, Qv, Qw, lD, Qx, Qy, Qz, lE, lF, QA, QB, QC, zo, iT, ec int32
	var cu, lG, ed, dC, ee, QD, QE, ef, QF, zp, zq, r0, QG, QH, QI, r1 int32
	var QJ, zr, r2, QK, zs, zt, zu, iU, QL, QM, QN, iV, r3, zv, r4, iW int32
	var lH, QO, zw, lI, lJ, r5, QP, zx, eg, cP, zy, dD, zz, QQ, zA, iX int32
	var zB, zC, iY, QR, zD, iZ, zE, zF, i0, QS, r6, i1, zG, zH, i2, QT int32
	var zI, zJ, cv, cw, dE, QU, lK, r7, QV, zK, zL, zM, zN, r8, r9, lL int32
	var fK, fL, lM, zO, QW, zP, zQ, lN, lO, sa, sb, sc, zR, QX, QY, zS int32
	var sd, zT, se, zU, lP, zV, sf, i3, sg, sh, fM, lQ, aK, cx, bg, a7 int32
	var QZ, i4, Q0, zW, Q1, fN, Q2, Q3, Q4, Q5, Q6, i5, Q7, Q8, Q9, Ra int32
	var Rb, lR, zX, zY, zZ, z0, Rc, Rd, Re, Rf, Rg, Rh, Ri, lS, Rj, Rk int32
	var z1, z2, z3, si, Rl, Rm, i6, i7, i8, lT, Rn, z4, lU, Ro, z5, Rp int32
	var Rq, i9, Rr, z6, fO, z7, Rs, z8, lV, Rt, Ru, z9, Rv, fP, Rw, sj int32
	var Rx, Aa, Ry, Rz, sk, RA, RB, Ab, RC, sl, sm, sn, so, RD, RE, RF int32
	var RG, RH, RI, ja, RJ, RK, RL, Ac, RM, Ad, lW, RN, RO, RP, Ae, RQ int32
	var RR, RS, Af, Ag, fQ, dh, RT, RU, lX, RV, RW, RX, dF, RY, lY, RZ int32
	var Ah, R0, fR, R1, R2, R3, R4, R5, jb, R6, R7, R8, R9, Sa, lZ, Ai int32
	var Aj, Ak, Al, Sb, Sc, Sd, Se, Sf, Sg, Sh, l4, Si, Sj, Am, An, Ao int32
	var sp, Sk, Sl, jc, jd, je, l5, Sm, Ap, l6, Sn, Aq, So, Sp, jf, Sq int32
	var Ar, fS, As, Sr, At, l7, Ss, St, Au, Su, fT, Sv, sq, Sw, Av, Sx int32
	var Sy, sr, Sz, SA, Aw, SB, ss, st, su, sv, SC, SD, SE, SF, SG, SH int32
	var jg, SI, SJ, SK, Ax, SL, Ay, di, SM, l8, SN, SO, SP, Az, SQ, sw int32
	var eh, l9, ma, SR, SS, ST, mb, SU, SV, SW, fU, fV, SX, SY, SZ, mc int32
	var S0, AA, sx, sy, sz, cy, sA, cz, cA, AB, cQ, sB, ei, ej, dj, S1 int32
	var md, S2, S3, S4, bI, S5, AC, AD, me, S6, AE, S7, fW, S8, S9, Ta int32
	var Tb, Tc, jh, Td, Te, Tf, Tg, Th, mf, AF, AG, AH, AI, Ti, Tj, Tk int32
	var Tl, Tm, Tn, To, mg, Tp, Tq, AJ, AK, AL, sC, Tr, Ts, ji, jj, jk int32
	var mh, Tt, AM, mi, Tu, AN, Tv, Tw, jl, Tx, AO, fX, AP, Ty, AQ, mj int32
	var Tz, TA, AR, TB, fY, TC, sD, TD, AS, TE, TF, sE, TG, TH, AT, TI int32
	var sF, sG, sH, sI, TJ, TK, TL, TM, TN, TO, jm, TP, TQ, TR, AU, TS int32
	var AV, dk, TT, mk, TU, TV, TW, AW, TX, sJ, TY, AX, AY, AZ, ek, el int32
	var ml, TZ, T1, T2, sK, T3, mm, T4, T5, jn, jo, T6, T7, T8, mn, T9 int32
	var A0, A1, sL, sM, sN, Ua, A2, sO, A3, sP, sQ, Ub, A4, Uc, A5, A6 int32
	var A7, A8, A9, Ba, Bb, Bc, Bd, Be, bQ, Bf, sR, cB, jp, sS, sT, dG int32
	var Ud, Bg, fZ, mo, Ue, Bh, Uf, Bi, Bj, Ug, mp, sU, jq, aC, bh, Uh int32
	var Ui, Bk, Uj, Bl, jr, Bm, Bn, js, Uk, Bo, jt, Bp, Bq, ju, Ul, sV int32
	var jv, Br, Bs, jw, Um, Bt, Bu, cC, cD, dH, Un, mq, sW, Uo, Bv, Bw int32
	var Bx, By, sX, sY, mr, f0, f1, ms, Bz, Up, BA, BB, mt, BC, BD, mu int32
	var Uq, BE, dl, dI, sZ, s0, Ur, Us, Ut, f2, Uu, s1, Uv, BF, Uw, mv int32
	var Ux, Uy, Uz, mw, UA, mx, BG, BH, BI, BJ, jx, BK, s2, UB, BL, BM int32
	var s3, s4, s5, s6, UC, BN, s7, s8, f3, bR, UD, BO, my, bi, UE, BP int32
	var mz, mA, UF, UG, UH, s9, UI, mB, mC, UJ, jy, UK, UL, UM, UN, UO int32
	var jz, UP, UQ, UR, US, UT, mD, BQ, BR, BS, BT, UU, UV, UW, UX, UY int32
	var UZ, U0, mE, U1, U2, BU, BV, BW, ta, U3, U4, jA, jB, jC, mF, U5 int32
	var BX, mG, U6, BY, U7, U8, jD, U9, BZ, f4, B0, Va, B1, mH, Vb, Vc int32
	var B2, Vd, f5, Ve, tb, Vf, B3, Vg, Vh, tc, Vi, Vj, B4, Vk, td, te int32
	var tf, tg, Vl, Vm, Vn, Vo, Vp, Vq, jE, Vr, Vs, Vt, B5, Vu, mI, Vv int32
	var Vw, Vx, B6, B7, dm, jF, Vy, f6, Vz, VA, th, mJ, B8, B9, jG, Ca int32
	var Cb, Cc, VB, Cd, Ce, Cf, VC, Cg, Ch, ti, jH, jI, jJ, jK, Ci, Cj int32
	var VD, mK, em, f7, en, eo, ep, eq, er, es, VE, Ck, Cl, tj, VF, VG int32
	var VH, mL, VI, Cm, tk, VJ, jL, jM, f8, f9, ga, et, gb, eu, gc, gd int32
	var ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu int32
	var gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, VK, VL, VM, tl, mM, mN int32
	var mO, mP, mQ, mR, mS, mT, mU, mV, mW, mX, mY, mZ, m0, m1, m2, m3 int32
	var m4, m5, m6, m7, m8, m9, na, nb, nc, nd, ne, nf, ng, nh, ni, nj int32
	var nk, VN, tm, VO, VP, VQ, VR, VS, Cn, VT, VU, Co, Cp, VV, VW, VX int32
	var VY, VZ, V0, V1, Cq, V2, V3, tn, Cr, to, tp, V4, Cs, V5, V6, V7 int32
	var V8, V9, Wa, Wb, Wc, Ct, Wd, We, Wf, Wg, Wh, Wi, nl, Wj, Wk, Wl int32
	var tq, nm, nn, no, np, nq, nr, ns, nt, nu, nv, nw, nx, ny, nz, nA int32
	var nB, nC, nD, nE, nF, nG, nH, nI, nJ, nK, nL, nM, nN, nO, nP, nQ int32
	var nR, nS, nT, nU, Wm, tr, Wn, Wo, Wp, Wq, Wr, Cu, Ws, Wt, Cv, Cw int32
	var Wu, Wv, Ww, Wx, Wy, Wz, WA, Cx, WB, WC, ts, Cy, tt, tu, WD, Cz int32
	var WE, WF, WG, WH, WI, WJ, WK, WL, CA, WM, WN, WO, WP, WQ, WR, nV int32
	var WS, WT, WU, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR int32
	var gS, ev, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6 int32
	var g7, g8, g9, ha, hb, hc, hd, WV, CB, ew, ex, ey, jN, ez, eA, eB int32
	var eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR int32
	var eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, dn, WW, WX, nW int32
	var cR, bS, bT, nX, jO, b1, aH, jP, b2, bj, b3, b4, bJ, bU, aL, b5 int32
	var b6, bK, bL, b7, b8, b9, ca, cb, bM, cc, bV, cd, bN, bW, bX, ce int32
	var cf, cg, ch, WY, nY, WZ, nZ, W0, CC, W1, CD, CE, W2, tv, CF, cE int32
	var n0, jQ, a8, W3, W4, W5, n1, W6, W7, CG, tw, W8, CH, CI, W9, jR int32
	var tx, ty, CJ, Xa, Xb, CK, tz, CL, tA, tB, Xc, Xd, tC, CM, Xe, CN int32
	var tD, tE, n2, jS, n3, n4, n5, n6, n7, Xf, Xg, Xh, he, e4, ci, hf int32
	var dJ, cj, Xi, CO, Xj, Xk, tF, Xl, n8, cS, dK, Xm, Xn, Xo, dL, Xp int32
	var CP, jT, Xq, Xr, Xs, n9, Xt, CQ, CR, CS, tG, tH, tI, tJ, tK, Xu int32
	var Xv, oa, Xw, Xx, Xy, hg, dM, dN, dO, dP, dQ, Xz, CT, tL, XA, XB int32
	var jU, hh, hi, do, dR, hj, hk, cF, hl, hm, hn, ho, dS, hp, hq, hr int32
	var hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH int32
	var hI, hJ, hK, hL, XC, XD, XE, jV, XF, CU, XG, tM, XH, XI, XJ, XK int32
	var XL, CV, XM, XN, CW, CX, XO, XP, XQ, XR, XS, XT, XU, CY, XV, XW int32
	var ob, XX, tN, CZ, XY, XZ, tO, tP, oc, X0, C0, X1, X2, tQ, X3, C1 int32
	var X4, X5, C2, od, X6, X7, X8, X9, Ya, Yb, Yc, C3, Yd, Ye, Yf, tR int32
	var Yg, C4, oe, Yh, Yi, Yj, Yk, Yl, Ym, C5, Yn, Yo, jW, jX, Yp, Yq int32
	var Yr, Ys, Yt, Yu, Yv, tS, Yw, C6, Yx, C7, C8, Yy, Yz, tT, YA, of int32
	var YB, YC, tU, YD, YE, C9, YF, Da, YG, Db, Dc, Dd, YH, YI, YJ, YK int32
	var YL, YM, De, YN, YO, YP, tV, YQ, Df, tW, tX, tY, og, tZ, YR, Dg int32
	var YS, Dh, oh, oi, YT, c, d, e, f, g, h, i, j, k, l, n int32
	var o, p, q, r, s, t, u, v, w, x, y, z, A, B, C, D int32
	var E, F, G, H, I, J, K, L, N, YU, YV, YW, YX, YY, YZ, as int32
	var Y0, Y1, Y2 int32
	_ = JF
	Q = 0
	Di = m.G1
	if Di == 2 {
		goto aN
	}
	e5 = l0
	ay = l1
	az = l2
	aa = l3
	t0 = Q
	ck = Q
	e6 = Q
	aI = Q
	aB = Q
	dp = Q
	aM = Q
	t1 = Q
	cT = Q
	cU = Q
	cV = Q
	aN = Q
	aO = Q
	cW = Q
	cX = Q
	aP = Q
	aQ = Q
	aR = Q
	aS = Q
	aT = Q
	cY = Q
	aU = Q
	aV = Q
	aW = Q
	aX = Q
	aY = Q
	aZ = Q
	a0 = Q
	a1 = Q
	a2 = Q
	a3 = Q
aO:
	DW = m.G1
	if DW == 2 {
		goto aP
	}
	a4 = Q
aQ:
	D3 = m.G1
	if D3 == 0 {
		goto aR
	}
	oj = t0
	ax = t1
aS:
	D4 = m.G1
	t4 = 0
	if base.B2i32(D4 == t4)|base.B2i32(a4 == t4) != 0 {
		goto aT
	}
aU:
	D6 = m.G1
	if D6 != 0 {
		goto aV
	}
	jY = base.B2i32(e5 != 2)
aW:
	D7 = m.G1
	if D7 == 0 {
		goto aX
	}
	hM = e5
	jZ = jY
aY:
	D9 = m.G1
	if base.B2i32(D9 == 0)|base.B2i32(a4 == 1) != 0 {
		goto aZ
	}
	j0 = e6
a0:
	Ec = m.G1
	if Ec == 0 {
		goto a1
	}
	j1 = hM
	hN = jZ
	a9 = j0
N:
	Ee = m.G1
	if Ee == 0 {
		goto a2
	}
	hO = j1
a3:
	Eg = m.G1
	if hO != 0 {
		goto a4
	}
	t6 = 1
a5:
	if t6 != 0 {
		goto a6
	}
	j5 = hO
a7:
	ES = m.G1
	if base.B2i32(ES == 0)|base.B2i32(a4 == 3) != 0 {
		goto a8
	}
	ou = j5
a9:
	Fq = m.G1
	if Fq == 0 {
		oh = ou
		oi = ax
		goto t
	}
	bY = ou
ba:
	Fr = m.G1
	if Fr != 0 {
		goto bb
	}
	ka = base.B2i32(0 <= ay)
bc:
	Fs = m.G1
	if Fs == 0 {
		goto bd
	}
	hP = ka
be:
	Fw = m.G1
	if hP != 0 {
		goto bf
	}
	up = 1
bg:
	if up != 0 {
		goto bh
	}
	dq = hP
bi:
	F8 = m.G1
	if F8 == 0 {
		goto bj
	}
	oC = ck
bk:
	Gb = m.G1
	if base.B2i32(Gb == 0)|base.B2i32(a4 == 5) != 0 {
		goto bl
	}
	po = bY
bm:
	J7 = m.G1
	if J7 == 0 {
		oh = po
		oi = ax
		goto t
	}
	bO = po
	dY = dq
	aJ = oC
g:
	J8 = m.G1
	if J8 == 0 {
		goto bn
	}
	pp = dY
	h5 = dp
bo:
	Ka = m.G1
	if h5 != 0 {
		goto bp
	}
	wr = 1
bq:
	if wr != 0 {
		goto br
	}
	aA = h5
bs:
	KM = m.G1
	if KM == 0 {
		goto bt
	}
	kO = pp
	du = cT
	b0 = cU
	px = cV
	h6 = cW
	cp = cX
	cq = cY
bu:
	KN = m.G1
	if KN == 0 {
		goto bv
	}
	fm = kO
	bP = px
bw:
	KP = m.G1
	if bP != 0 {
		goto bx
	}
	wE = 1
by:
	if wE != 0 {
		goto bz
	}
	dZ = bO
	wX = fm
	fn = h6
bA:
	Mc = m.G1
	if Mc == 0 {
		goto bB
	}
	kX = wX
bC:
	Me = m.G1
	if Me|kX == 0 {
		goto bD
	}
	Mi = m.G1
	if base.B2i32(Mi == 0)|base.B2i32(a4 == 11) != 0 {
		goto bE
	}
	d0 = dZ
bF:
	MM = m.G1
	if MM == 0 {
		goto bG
	}
	pP = kX
	cK = aI
	fo = du
bH:
	MP = m.G1
	if base.B2i32(MP == 0)|base.B2i32(a4 == 12) != 0 {
		goto bI
	}
	fp = aJ
bJ:
	MS = m.G1
	if MS != 0 {
		goto bK
	}
	kZ = ax + 4
bL:
	MT = m.G1
	if base.B2i32(MT == 0)|base.B2i32(a4 == 13) != 0 {
		goto bM
	}
	pQ = kZ
bN:
	MW = m.G1
	if MW == 0 {
		goto bO
	}
	w8 = fp
	w9 = aB
bP:
	xa = d0
	xb = pQ
	xc = w8
	xd = cK
	xe = w9
	xf = fo
bQ:
	MX = m.G1
	if MX != 0 {
		goto bR
	}
	xg = 0
bS:
	fq = xa
	d1 = xb
	pR = xc
	fr = xd
	fs = xe
	ft = xf
	d2 = bP
	fu = xg
O:
	MY = m.G1
	if MY == 0 {
		goto bT
	}
	xj = fq
	pS = d1
	pT = pR
	pU = fr
	pV = fs
	pW = ft
	pX = d2
	pY = fu
bU:
	M0 = m.G1
	if M0 == 0 {
		goto bV
	}
	k3 = xj
bW:
	M2 = m.G1
	if base.B2i32(M2 == 0)|base.B2i32(a4 == 14) != 0 {
		goto bX
	}
bY:
	M4 = m.G1
	if M4 == 0 {
		goto bZ
	}
	pZ = k3
	k4 = pS
	p0 = pT
	p1 = pU
	p2 = pV
	p3 = pW
	p4 = b0
	p5 = pX
	p6 = pY
	p7 = cq
P:
	M5 = m.G1
	if M5 != 0 {
		goto b0
	}
	xk = k4
b1:
	p8 = pZ
	xl = k4
	xm = p0
	xn = p1
	xo = p2
	xp = p3
	xq = xk
	xr = p5
	xs = p6
	xt = p7
b2:
	M6 = m.G1
	if M6 != 0 {
		goto b3
	}
	xu = p8
b4:
	xv = p8
	xw = xl
	xx = xm
	xy = xn
	xz = xo
	xA = xp
	xB = xq
	p9 = xr
	qa = xs
	k5 = xu
	xC = xt
b5:
	M7 = m.G1
	if M7 == 0 {
		goto b6
	}
	xG = xv
	xH = a9
	xI = aN
	xJ = aO
	xK = aP
	xL = aQ
	xM = aR
	xN = aT
	xO = aU
	xP = aV
	xQ = aW
	xR = aX
	xS = aY
	xT = aZ
	xU = a0
	xV = a1
	xW = a2
	xX = a3
b7:
	qb = xG
	h8 = ay
	h9 = az
	fv = aa
	ia = xw
	ib = xx
	ic = a4
	id = xH
	ie = xy
	ig = xz
	ih = aA
	ii = aM
	ij = ax
	ik = xA
	il = xB
	im = p9
	in = xI
	io = xJ
	ip = qa
	iq = k5
	ir = xK
	is = xL
	it = xM
	iu = aS
	iv = xN
	iw = xC
	ix = xO
	iy = xP
	iz = xQ
	iA = xR
	iB = xS
	iC = xT
	fw = xU
	fx = xV
	iD = xW
	iE = xX
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	M8 = m.G1
	if M8 == 0 {
		goto b8
	}
	qc = qb
b9:
	Na = m.G1
	if Na|qc == 0 {
		goto ca
	}
	qd = qc
cb:
	Nb = m.G1
	if base.B2i32(Nb == 0)|base.B2i32(ic == 15) != 0 {
		goto cc
	}
cd:
	x0 = qd
	bd = h8
	bn = h9
	aD = fv
	x1 = ia
	qe = ib
	bo = ic
	bp = id
	qf = ie
	d3 = ig
	bb = ih
	qg = ii
	bq = ij
	br = ik
	aw = il
	bs = im
	bt = in
	bu = io
	bv = ip
	bw = iq
	bc = ir
	aE = is
	aF = it
	bx = iu
	be = iv
	by = iw
	bz = ix
	bA = iy
	bB = iz
	bC = iA
	bD = iB
	bE = iC
	bF = fw
	bG = fx
	bH = iD
	bf = iE
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Nd = m.G1
	if Nd == 0 {
		goto cf
	}
	fy = x0
	k6 = x1
cg:
	Ne = m.G1
	if Ne == 0 {
		goto ch
	}
	k7 = fy
	qh = k6
	iF = qe
	av = qf
	at = qg
ci:
	Nh = m.G1
	if Nh == 0 {
		goto cj
	}
	qi = k7
ck:
	Nj = m.G1
	if Nj == 0 {
		goto cl
	}
	yp = qi
	cL = qh
cm:
	dw = yp
	qn = iF
	qo = d3
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ns = m.G1
	if base.B2i32(Ns == 0)|base.B2i32(bo == 16) != 0 {
		goto co
	}
	iM = qn
cp:
	Nv = m.G1
	if Nv != 0 {
		goto cq
	}
	lc = base.B2i32(0 < iM)
cr:
	Nw = m.G1
	if Nw == 0 {
		goto cs
	}
	ld = lc
ct:
	Ny = m.G1
	if base.B2i32(Ny == 0)|base.B2i32(bo == 17) != 0 {
		goto cu
	}
	le = ld
cv:
	NB = m.G1
	if NB == 0 {
		goto cw
	}
	ys = dw
	yt = iM
	yu = le
cx:
	fC = ys
	yv = yt
	lg = yu
cy:
	NC = m.G1
	if NC == 0 {
		goto cz
	}
	qp = yv
cA:
	ND = m.G1
	if ND == 0 {
		fD = fC
		de = cL
		df = qp
		cN = bp
		dg = lg
		goto h
	}
	qq = fC
	lh = cL
	cM = qp
	d4 = lg
R:
	NE = m.G1
	if NE == 0 {
		goto cB
	}
	iN = qq
	li = lh
cC:
	NG = m.G1
	if base.B2i32(NG == 0)|base.B2i32(bo == 18) != 0 {
		goto cD
	}
	qv = bp
cE:
	Oe = m.G1
	if Oe == 0 {
		fE = iN
		yN = li
		qE = cM
		qF = qv
		qG = d4
		goto cF
	}
	fD = iN
	de = li
	df = cM
	cN = qv
	dg = d4
h:
	Of = m.G1
	if Of == 0 {
		goto cG
	}
	lm = fD
cH:
	Og = m.G1
	if base.B2i32(Og == 0)|base.B2i32(bo == 19) != 0 {
		goto cI
	}
	qA = cN
cJ:
	OO = m.G1
	if OO == 0 {
		yQ = lm
		iO = de
		lt = df
		d5 = qA
		iP = dg
		goto cK
	}
	lq = lm
	qB = de
	qC = df
	lr = qA
	qD = dg
cL:
	OP = m.G1
	if base.B2i32(OP == 0)|base.B2i32(bo == 20) != 0 {
		goto cM
	}
	yM = qB
cN:
	fE = lq
	yN = yM
	qE = qC
	qF = lr
	qG = qD
cF:
	OS = m.G1
	if OS == 0 {
		goto cO
	}
	qH = fE
	qI = yN
	qJ = qE
	ls = qF
	qK = qG
cP:
	OV = m.G1
	if base.B2i32(OV == 0)|base.B2i32(bo == 21) != 0 {
		goto cQ
	}
	yP = qH
cR:
	yQ = yP
	iO = qI
	lt = qJ
	d5 = ls
	iP = qK
cK:
	OY = m.G1
	if OY == 0 {
		goto cS
	}
	lv = yQ
	fF = bd
	lw = iO
	dx = lt
	dy = d5
	dz = av
	dA = iP
	dB = at
S:
	O2 = m.G1
	if base.B2i32(O2 == 0)|base.B2i32(bo == 22) != 0 {
		goto cT
	}
	d6 = lv
cU:
	O5 = m.G1
	if O5 == 0 {
		goto cV
	}
	yT = d6
	yU = lw
cW:
	O6 = m.G1
	if O6 == 0 {
		goto cX
	}
	lx = yT
	iQ = fF
	ly = yU
cY:
	O7 = m.G1
	if iQ != 0 {
		goto cZ
	}
	yX = 1
c0:
	if yX != 0 {
		goto c1
	}
c2:
	PU = m.G1
	if PU == 0 {
		goto c3
	}
	zf = lx
	qT = iQ
	qU = bn
	qV = aD
	qW = ly
	zg = dx
	qX = bo
	lA = dy
	qY = dz
	qZ = dA
	q0 = bb
	q1 = dB
	q2 = bq
	q3 = br
	q4 = aw
	q5 = bs
	q6 = bt
	q7 = bu
	q8 = bv
	q9 = bw
	ra = bc
	rb = aE
	rc = aF
	rd = bx
	re = be
	rf = by
	rg = bz
	rh = bA
	ri = bB
	rj = bC
	rk = bD
	rl = bE
	rm = bF
	rn = bG
	ro = bH
	rp = bf
c4:
	PV = m.G1
	if PV == 0 {
		goto c5
	}
	lB = zf
	rq = qT
	rr = qU
	rs = qV
	rt = qW
	ru = zg
	rv = qX
	rw = lA
	rx = qY
	ry = qZ
	rz = q0
	rA = q1
	rB = q2
	rC = q3
	rD = q4
	rE = q5
	rF = q6
	rG = q7
	rH = q8
	rI = q9
	rJ = ra
	rK = rb
	rL = rc
	rM = rd
	rN = re
	rO = rf
	rP = rg
	rQ = rh
	rR = ri
	rS = rj
	rT = rk
	rU = rl
	rV = rm
	rW = rn
	rX = ro
	rY = rp
c6:
	PX = m.G1
	if base.B2i32(PX == 0)|base.B2i32(rv == 24) != 0 {
		goto c7
	}
c8:
	Qq = m.G1
	if Qq == 0 {
		goto c9
	}
	zk = lB
	aG = rq
	ab = rr
	U = rs
	zl = rt
	fJ = ru
	ac = rv
	d7 = rw
	d8 = rx
	d9 = ry
	R = rz
	ea = rA
	P = rB
	ad = rC
	O = rD
	ae = rE
	S = rF
	T = rG
	af = rH
	ag = rI
	V = rJ
	ah = rK
	ai = rL
	eb = rM
	W = rN
	aj = rO
	X = rP
	ak = rQ
	Y = rR
	al = rS
	am = rT
	an = rU
	ao = rV
	ap = rW
	Z = rX
	aq = rY
da:
	Qr = m.G1
	if Qr == 0 {
		goto db
	}
	au = zk
	lC = zl
dc:
	Qs = m.G1
	if Qs == 0 {
		goto dd
	}
	iS = lC
de:
	Qt = m.G1
	if iS != 0 {
		goto df
	}
	zn = 1
dg:
	if zn == 0 {
		sx = iS
		sy = fJ
		sz = d7
		cy = d8
		sA = d9
		cz = ea
		cA = eb
		goto T
	}
	Qu = m.G1
	if base.B2i32(Qu == 0)|base.B2i32(ac == 25) != 0 {
		goto dh
	}
	lD = iS
di:
	Qx = m.G1
	if Qx == 0 {
		goto dj
	}
	lE = lD
	lF = fJ
dk:
	QA = m.G1
	if base.B2i32(QA == 0)|base.B2i32(ac == 26) != 0 {
		goto dl
	}
	zo = lE
dm:
	iT = zo
	ec = lF
	cu = d7
	lG = d8
	ed = d9
	dC = ea
	ee = eb
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	QD = m.G1
	if QD == 0 {
		goto dn
	}
	ef = lG
do:
	QF = m.G1
	if QF == 0 {
		goto dp
	}
	r0 = iT
dq:
	QG = m.G1
	if base.B2i32(QG == 0)|base.B2i32(ac == 27) != 0 {
		goto dr
	}
	r1 = r0
ds:
	QJ = m.G1
	if QJ == 0 {
		goto dt
	}
	zs = r1
	zt = ef
du:
	zu = zs
	iU = zt
dv:
	QL = m.G1
	if QL == 0 {
		goto dw
	}
	fM = zu
	lQ = ec
	aK = iU
	cx = ed
	bg = dC
	a7 = ee
dx:
	QZ = m.G1
	if QZ == 0 {
		goto dy
	}
	i4 = lQ
dz:
	Q0 = m.G1
	if i4 != 0 {
		goto dA
	}
	zW = 1
dB:
	if zW != 0 {
		goto dC
	}
	lW = cu
dD:
	RN = m.G1
	if base.B2i32(RN == 0)|base.B2i32(ac == 29) != 0 {
		goto dE
	}
	Ae = i4
dF:
	RQ = m.G1
	if RQ == 0 {
		goto dG
	}
	Ag = Ae
dH:
	fQ = Ag
	dh = lW
dI:
	RT = m.G1
	if RT == 0 {
		goto dJ
	}
	lX = fM
dK:
	RV = m.G1
	if base.B2i32(RV == 0)|base.B2i32(ac == 30) != 0 {
		goto dL
	}
	dF = lX
dM:
	RY = m.G1
	if RY == 0 {
		goto dN
	}
	lY = fQ
dO:
	RZ = m.G1
	if lY != 0 {
		goto dP
	}
	Ah = 1
dQ:
	if Ah != 0 {
		goto dR
	}
	di = dh
dS:
	SM = m.G1
	if SM != 0 {
		goto dT
	}
	l8 = P + 9
dU:
	SN = m.G1
	if base.B2i32(SN == 0)|base.B2i32(ac == 32) != 0 {
		goto dV
	}
	Az = l8
dW:
	SQ = m.G1
	if SQ == 0 {
		goto dX
	}
	eh = dF
	l9 = Az
	ma = cx
dY:
	SR = m.G1
	if base.B2i32(SR == 0)|base.B2i32(ac == 33) != 0 {
		goto dZ
	}
	mb = l9
d0:
	SU = m.G1
	if SU == 0 {
		goto d1
	}
	fU = mb
	fV = ma
d2:
	SX = m.G1
	if base.B2i32(SX == 0)|base.B2i32(ac == 34) != 0 {
		goto d3
	}
	mc = eh
d4:
	S0 = m.G1
	if S0 == 0 {
		goto d5
	}
	sx = mc
	sy = fU
	sz = di
	cy = aK
	sA = fV
	cz = bg
	cA = a7
T:
	AB = au
	cQ = aG
	sB = sx
	ei = sy
	ej = sz
	dj = sA
d6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S1 = m.G1
	if S1 != 0 {
		goto d7
	}
	md = P + 9
d8:
	S2 = m.G1
	if base.B2i32(S2 == 0)|base.B2i32(ac == 35) != 0 {
		goto d9
	}
	bI = md
ea:
	S5 = m.G1
	if S5 == 0 {
		goto eb
	}
	me = sB
ec:
	S6 = m.G1
	if me != 0 {
		goto ed
	}
	AE = 1
ee:
	if AE != 0 {
		goto ef
	}
	dk = ej
eg:
	TT = m.G1
	if TT != 0 {
		goto eh
	}
	mk = P + 9
ei:
	TU = m.G1
	if base.B2i32(TU == 0)|base.B2i32(ac == 37) != 0 {
		goto ej
	}
	AW = mk
ek:
	TX = m.G1
	if TX != 0 {
		goto el
	}
	sJ = base.B2i32(cQ <= 0)
em:
	TY = m.G1
	if TY == 0 {
		goto en
	}
	ek = cQ
	el = sJ
	ml = ei
eo:
	TZ = m.G1
	if base.B2i32(TZ == 0)|base.B2i32(ac == 38) != 0 {
		goto ep
	}
	sK = ml
eq:
	T3 = m.G1
	if T3 != 0 {
		goto er
	}
	mm = base.B2i32(sK <= 0)
es:
	T4 = m.G1
	if T4 == 0 {
		goto et
	}
	jn = mm
	jo = dj
eu:
	T6 = m.G1
	if base.B2i32(T6 == 0)|base.B2i32(ac == 39) != 0 {
		goto ev
	}
	mn = el
ew:
	T9 = m.G1
	if T9 == 0 {
		goto ex
	}
	A1 = mn
ey:
	sL = A1
	sM = jn
	sN = jo
ez:
	Ua = m.G1
	if ek != 0 {
		goto eA
	}
	A2 = 1
eB:
	if A2 == 0 {
		AB = bI
		cQ = ek
		sB = sL
		ei = sM
		ej = dk
		dj = sN
		goto d6
	}
	sO = ek
	A3 = sL
	sP = sM
	sQ = sN
eC:
	Ub = m.G1
	if Ub == 0 {
		goto eD
	}
	A5 = bI
	A6 = sO
	A7 = A3
	A8 = sP
	A9 = dk
	Ba = cy
	Bb = sQ
	Bc = cz
	Bd = cA
eE:
	Be = A5
	bQ = A6
	Bf = A7
	sR = A8
	cB = A9
	jp = Ba
	sS = Bb
	sT = Bc
	dG = Bd
eF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ud = m.G1
	if Ud == 0 {
		goto eG
	}
	fZ = Be
	mo = Bf
eH:
	Ue = m.G1
	if Ue == 0 {
		goto eI
	}
	mp = fZ
	sU = mo
	jq = sR
	aC = sS
	bh = sT
eJ:
	Uh = m.G1
	if Uh == 0 {
		goto eK
	}
	BE = mp
	dl = sU
eL:
	dI = BE
	sZ = jq
	s0 = jp
eM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ur = m.G1
	if base.B2i32(Ur == 0)|base.B2i32(ac == 40) != 0 {
		goto eN
	}
	f2 = s0
eO:
	Uu = m.G1
	if Uu != 0 {
		goto eP
	}
	s1 = base.B2i32(0 < f2)
eQ:
	Uv = m.G1
	if Uv == 0 {
		goto eR
	}
	mv = s1
eS:
	Ux = m.G1
	if base.B2i32(Ux == 0)|base.B2i32(ac == 41) != 0 {
		goto eT
	}
	mw = mv
eU:
	UA = m.G1
	if UA == 0 {
		goto eV
	}
	BH = dI
	BI = mw
	BJ = f2
eW:
	jx = BH
	BK = BI
	s2 = BJ
eX:
	UB = m.G1
	if UB == 0 {
		goto eY
	}
	BM = BK
eZ:
	s3 = jx
	s4 = dl
	s5 = BM
	s6 = s2
U:
	UC = m.G1
	if UC != 0 {
		goto e0
	}
	BN = 0
e1:
	s7 = s3
	s8 = s4
	f3 = s5
	bR = BN
V:
	UD = m.G1
	if UD == 0 {
		goto e2
	}
	my = s7
	bi = s8
e3:
	UE = m.G1
	if UE == 0 {
		goto e4
	}
	mz = my
	mA = bh
e5:
	UF = m.G1
	if base.B2i32(UF == 0)|base.B2i32(ac == 42) != 0 {
		goto e6
	}
	s9 = mz
e7:
	UI = m.G1
	if UI == 0 {
		B7 = s9
		dm = cB
		jF = mA
		goto e8
	}
	mB = s9
	mC = mA
e9:
	UJ = m.G1
	if base.B2i32(UJ == 0)|base.B2i32(ac == 43) != 0 {
		goto fa
	}
	mI = cB
fb:
	Vv = m.G1
	if base.B2i32(Vv == 0)|base.B2i32(ac == 44) != 0 {
		goto fc
	}
fd:
	Vx = m.G1
	if Vx != 0 {
		goto fe
	}
	B6 = 0
ff:
	B7 = mB
	dm = mI
	jF = B6
e8:
	Vy = m.G1
	if Vy == 0 {
		goto fg
	}
	mK = B7
	em = bQ
	f7 = bi
	en = f3
	eo = dm
	ep = bR
	eq = aC
	er = jF
	es = dG
W:
	VE = m.G1
	if VE|mK == 0 {
		goto fh
	}
	tj = mK
fi:
	VF = m.G1
	if base.B2i32(VF == 0)|base.B2i32(ac == 45) != 0 {
		goto fj
	}
	mL = tj
fk:
	VI = m.G1
	if VI == 0 {
		goto fl
	}
	tk = mL
fm:
	VJ = m.G1
	if VJ == 0 {
		goto fn
	}
	jL = tk
	jM = em
	f8 = ab
	f9 = U
	ga = f7
	et = en
	gb = ac
	eu = eo
	gc = ep
	gd = eq
	ge = R
	gf = er
	gg = P
	gh = ad
	gi = O
	gj = ae
	gk = S
	gl = T
	gm = af
	gn = ag
	gp = V
	gq = ah
	gr = ai
	gs = es
	gt = W
	gu = aj
	gv = X
	gw = ak
	gx = Y
	gy = al
	gz = am
	gA = an
	gB = ao
	gC = ap
	gD = Z
	gE = aq
p:
	VK = m.G1
	if VK == 0 {
		goto fo
	}
	tl = jL
	mM = jM
	mN = f8
	mO = f9
	mP = ga
	mQ = et
	mR = gb
	mS = eu
	mT = gc
	mU = gd
	mV = ge
	mW = gf
	mX = gg
	mY = gh
	mZ = gi
	m0 = gj
	m1 = gk
	m2 = gl
	m3 = gm
	m4 = gn
	m5 = gp
	m6 = gq
	m7 = gr
	m8 = gs
	m9 = gt
	na = gu
	nb = gv
	nc = gw
	nd = gx
	ne = gy
	nf = gz
	ng = gA
	nh = gB
	ni = gC
	nj = gD
	nk = gE
fp:
	VN = m.G1
	if base.B2i32(VN == 0)|base.B2i32(mR == 46) != 0 {
		goto fq
	}
fr:
	Wh = m.G1
	if Wh == 0 {
		goto fs
	}
	nl = tl
ft:
	Wj = m.G1
	if base.B2i32(Wj == 0)|base.B2i32(mR == 47) != 0 {
		goto fu
	}
fv:
	Wl = m.G1
	if Wl == 0 {
		goto fw
	}
	tq = nl
	nm = mM
	nn = mN
	no = mO
	np = mP
	nq = mQ
	nr = mR
	ns = mS
	nt = mT
	nu = mU
	nv = mV
	nw = mW
	nx = mX
	ny = mY
	nz = mZ
	nA = m0
	nB = m1
	nC = m2
	nD = m3
	nE = m4
	nF = m5
	nG = m6
	nH = m7
	nI = m8
	nJ = m9
	nK = na
	nL = nb
	nM = nc
	nN = nd
	nO = ne
	nP = nf
	nQ = ng
	nR = nh
	nS = ni
	nT = nj
	nU = nk
fx:
	Wm = m.G1
	if base.B2i32(Wm == 0)|base.B2i32(nr == 48) != 0 {
		goto fy
	}
fz:
	WQ = m.G1
	if WQ == 0 {
		goto fA
	}
	nV = tq
fB:
	WS = m.G1
	if base.B2i32(WS == 0)|base.B2i32(nr == 49) != 0 {
		goto fC
	}
fD:
	WU = m.G1
	if WU == 0 {
		goto fE
	}
	gF = nV
	gG = nm
	gH = nn
	gI = no
	gJ = np
	gK = nq
	gL = nr
	gM = ns
	gN = nt
	gO = nu
	gP = nv
	gQ = nw
	gR = nx
	gS = ny
	ev = nz
	gT = nA
	gU = nB
	gV = nC
	gW = nD
	gX = nE
	gY = nF
	gZ = nG
	g0 = nH
	g1 = nI
	g2 = nJ
	g3 = nK
	g4 = nL
	g5 = nM
	g6 = nN
	g7 = nO
	g8 = nP
	g9 = nQ
	ha = nR
	hb = nS
	hc = nT
	hd = nU
i:
	WV = m.G1
	if WV != 0 {
		goto fF
	}
	CB = ev
fG:
	ew = gG
	ex = gH
	ey = gI
	jN = gJ
	ez = gK
	eA = gL
	eB = gM
	eC = gN
	eD = gO
	eE = gP
	eF = gQ
	eG = gR
	eH = gS
	eI = ev
	eJ = gT
	eK = gU
	eL = gV
	eM = gW
	eN = gX
	eO = gY
	eP = gZ
	eQ = g0
	eR = g1
	eS = g2
	eT = g3
	eU = g4
	eV = g5
	eW = g6
	eX = g7
	eY = g8
	eZ = g9
	e0 = ha
	e1 = hb
	e2 = hc
	e3 = hd
	dn = CB
q:
	WW = m.G1
	if WW == 0 {
		goto fH
	}
	nW = dn
	cR = ew
	bS = ex
	bT = ey
	nX = jN
	jO = ez
	b1 = eA
	aH = eB
	jP = eC
	b2 = eD
	bj = eE
	b3 = eF
	b4 = eG
	bJ = eH
	bU = eI
	aL = eJ
	b5 = eK
	b6 = eL
	bK = eM
	bL = eN
	b7 = eO
	b8 = eP
	b9 = eQ
	ca = eR
	cb = eS
	bM = eT
	cc = eU
	bV = eV
	cd = eW
	bN = eX
	bW = eY
	bX = eZ
	ce = e0
	cf = e1
	cg = e2
	ch = e3
X:
	WY = m.G1
	if WY != 0 {
		goto fI
	}
	nY = base.B2i32(nW != bU)
fJ:
	WZ = m.G1
	if WZ == 0 {
		goto fK
	}
	cE = nY
	n0 = nX
	jQ = jO
	a8 = jP
fL:
	W3 = m.G1
	if base.B2i32(W3 == 0)|base.B2i32(b1 == 50) != 0 {
		goto fM
	}
	n1 = n0
fN:
	W6 = m.G1
	if W6 == 0 {
		goto fO
	}
	jS = cE
	n3 = cR
	n4 = bS
	n5 = n1
	n6 = jQ
	n7 = a8
fP:
	Xf = m.G1
	if base.B2i32(Xf == 0)|base.B2i32(b1 == 51) != 0 {
		goto fQ
	}
fR:
	Xh = m.G1
	if Xh == 0 {
		hg = jS
		dM = n3
		dN = n4
		dO = n5
		dP = n6
		dQ = n7
		goto j
	}
	he = jS
	e4 = n3
	ci = n4
	hf = n5
	dJ = n6
	cj = n7
r:
	Xi = m.G1
	if Xi == 0 {
		goto fS
	}
	n8 = he
	cS = e4
	dK = hf
fT:
	Xm = m.G1
	if base.B2i32(Xm == 0)|base.B2i32(b1 == 52) != 0 {
		goto fU
	}
	dL = n8
fV:
	Xp = m.G1
	if Xp == 0 {
		goto fW
	}
	jT = dJ
fX:
	Xq = m.G1
	if base.B2i32(Xq == 0)|base.B2i32(b1 == 53) != 0 {
		goto fY
	}
	n9 = dL
fZ:
	Xt = m.G1
	if Xt == 0 {
		goto f0
	}
	CS = n9
	tG = cS
	tH = ci
	tI = dK
	tJ = jT
	tK = cj
f1:
	Xu = m.G1
	if Xu == 0 {
		goto f2
	}
	oa = CS
f3:
	Xw = m.G1
	if base.B2i32(Xw == 0)|base.B2i32(b1 == 54) != 0 {
		goto f4
	}
f5:
	Xy = m.G1
	if Xy == 0 {
		goto f6
	}
	hg = oa
	dM = tG
	dN = tH
	dO = tI
	dP = tJ
	dQ = tK
j:
	Xz = m.G1
	if Xz == 0 {
		goto f7
	}
	tL = hg
f8:
	XA = m.G1
	if base.B2i32(XA == 0)|base.B2i32(b1 == 55) != 0 {
		goto f9
	}
ga:
	jU = tL
	hh = dM
	hi = dN
	do = bT
	dR = dO
	hj = dP
	hk = b1
	cF = aH
	hl = dQ
	hm = b2
	hn = bj
	ho = b3
	dS = b4
	hp = bJ
	hq = bU
	hr = aL
	hs = b5
	ht = b6
	hu = bK
	hv = bL
	hw = b7
	hx = b8
	hy = b9
	hz = ca
	hA = cb
	hB = bM
	hC = cc
	hD = bV
	hE = cd
	hF = bN
	hG = bW
	hH = bX
	hI = ce
	hJ = cf
	hK = cg
	hL = ch
s:
	XC = m.G1
	if XC == 0 {
		goto gb
	}
	jV = jU
gc:
	XF = m.G1
	if jV != 0 {
		goto gd
	}
	CU = 1
ge:
	if CU != 0 {
		goto gf
	}
	oe = jV
gg:
	Yh = m.G1
	if base.B2i32(Yh == 0)|base.B2i32(hk == 57) != 0 {
		goto gh
	}
	Df = oe
gi:
	tW = Df
	tX = do
	tY = dR
	og = cF
	tZ = dS
Y:
	YR = m.G1
	if YR == 0 {
		goto gj
	}
	Dh = tW
gk:
	oh = Dh
	oi = tZ
t:
	YT = m.G1
	if YT == 0 {
		goto gl
	}
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	Dj = m.G2
	Dk = m.G2
	Dl = *(*int32)(unsafe.Add(a, uint32(Dk)))
	*(*int32)(unsafe.Add(a, uint32(Dj))) = Dl - 140
	Dm = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(Dm)))
	Dn = *(*int32)(unsafe.Add(a, uint32(ar)))
	Do = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	Dp = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	Dq = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	Dr = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	Ds = *(*int32)(unsafe.Add(a, uint32(ar)+24))
	Dt = *(*int32)(unsafe.Add(a, uint32(ar)+28))
	Du = *(*int32)(unsafe.Add(a, uint32(ar)+32))
	Dv = *(*int32)(unsafe.Add(a, uint32(ar)+36))
	Dw = *(*int32)(unsafe.Add(a, uint32(ar)+40))
	Dx = *(*int32)(unsafe.Add(a, uint32(ar)+44))
	Dy = *(*int32)(unsafe.Add(a, uint32(ar)+48))
	Dz = *(*int32)(unsafe.Add(a, uint32(ar)+52))
	DA = *(*int32)(unsafe.Add(a, uint32(ar)+56))
	DB = *(*int32)(unsafe.Add(a, uint32(ar)+60))
	DC = *(*int32)(unsafe.Add(a, uint32(ar)+64))
	DD = *(*int32)(unsafe.Add(a, uint32(ar)+68))
	DE = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	DF = *(*int32)(unsafe.Add(a, uint32(ar)+76))
	DG = *(*int32)(unsafe.Add(a, uint32(ar)+80))
	DH = *(*int32)(unsafe.Add(a, uint32(ar)+84))
	DI = *(*int32)(unsafe.Add(a, uint32(ar)+88))
	DJ = *(*int32)(unsafe.Add(a, uint32(ar)+92))
	DK = *(*int32)(unsafe.Add(a, uint32(ar)+96))
	DL = *(*int32)(unsafe.Add(a, uint32(ar)+100))
	DM = *(*int32)(unsafe.Add(a, uint32(ar)+104))
	DN = *(*int32)(unsafe.Add(a, uint32(ar)+108))
	DO = *(*int32)(unsafe.Add(a, uint32(ar)+112))
	DP = *(*int32)(unsafe.Add(a, uint32(ar)+116))
	DQ = *(*int32)(unsafe.Add(a, uint32(ar)+120))
	DR = *(*int32)(unsafe.Add(a, uint32(ar)+124))
	DS = *(*int32)(unsafe.Add(a, uint32(ar)+128))
	DT = *(*int32)(unsafe.Add(a, uint32(ar)+132))
	DU = *(*int32)(unsafe.Add(a, uint32(ar)+136))
	DV = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	e5 = Dn
	ay = DV
	az = Do
	aa = Dp
	t0 = Dq
	ck = Dr
	e6 = Dt
	aI = Ds
	aB = Du
	dp = Dv
	aM = Dw
	t1 = Dx
	cT = Dy
	cU = Dz
	cV = DA
	aN = DB
	aO = DC
	cW = DD
	cX = DE
	aP = DF
	aQ = DG
	aR = DH
	aS = DI
	aT = DJ
	cY = DK
	aU = DL
	aV = DM
	aW = DN
	aX = DO
	aY = DP
	aZ = DQ
	a0 = DR
	a1 = DS
	a2 = DT
	a3 = DU
	goto aO
a:
	YU = m.G2
	YV = *(*int32)(unsafe.Add(a, uint32(YU)))
	*(*int32)(unsafe.Add(a, uint32(YV))) = N
	YW = m.G2
	YX = m.G2
	YY = *(*int32)(unsafe.Add(a, uint32(YX)))
	*(*int32)(unsafe.Add(a, uint32(YW))) = YY + 4
	YZ = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(YZ)))
	*(*int32)(unsafe.Add(a, uint32(as))) = c
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(as)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(as)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(as)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(as)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(as)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(as)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(as)+44)) = o
	*(*int32)(unsafe.Add(a, uint32(as)+48)) = p
	*(*int32)(unsafe.Add(a, uint32(as)+52)) = q
	*(*int32)(unsafe.Add(a, uint32(as)+56)) = r
	*(*int32)(unsafe.Add(a, uint32(as)+60)) = s
	*(*int32)(unsafe.Add(a, uint32(as)+64)) = t
	*(*int32)(unsafe.Add(a, uint32(as)+68)) = u
	*(*int32)(unsafe.Add(a, uint32(as)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(as)+76)) = w
	*(*int32)(unsafe.Add(a, uint32(as)+80)) = x
	*(*int32)(unsafe.Add(a, uint32(as)+84)) = y
	*(*int32)(unsafe.Add(a, uint32(as)+88)) = z
	*(*int32)(unsafe.Add(a, uint32(as)+92)) = A
	*(*int32)(unsafe.Add(a, uint32(as)+96)) = B
	*(*int32)(unsafe.Add(a, uint32(as)+100)) = C
	*(*int32)(unsafe.Add(a, uint32(as)+104)) = D
	*(*int32)(unsafe.Add(a, uint32(as)+108)) = E
	*(*int32)(unsafe.Add(a, uint32(as)+112)) = F
	*(*int32)(unsafe.Add(a, uint32(as)+116)) = G
	*(*int32)(unsafe.Add(a, uint32(as)+120)) = H
	*(*int32)(unsafe.Add(a, uint32(as)+124)) = I
	*(*int32)(unsafe.Add(a, uint32(as)+128)) = J
	*(*int32)(unsafe.Add(a, uint32(as)+132)) = K
	*(*int32)(unsafe.Add(a, uint32(as)+136)) = L
	Y0 = m.G2
	Y1 = m.G2
	Y2 = *(*int32)(unsafe.Add(a, uint32(Y1)))
	*(*int32)(unsafe.Add(a, uint32(Y0))) = Y2 + 140
	m.StepsLeft = b
	return 0
aP:
	DX = m.G2
	DY = m.G2
	DZ = *(*int32)(unsafe.Add(a, uint32(DY)))
	*(*int32)(unsafe.Add(a, uint32(DX))) = DZ - 4
	D0 = m.G2
	D1 = *(*int32)(unsafe.Add(a, uint32(D0)))
	D2 = *(*int32)(unsafe.Add(a, uint32(D1)))
	a4 = D2
	goto aQ
aR:
	t2 = m.G0
	t3 = t2 - 16
	m.G0 = t3
	oj = t2
	ax = t3
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn5010(m, aa)
	a = m.M
	b = m.StepsLeft
	D5 = m.G1
	if D5 == 1 {
		c = e5
		d = ay
		e = az
		f = aa
		g = oj
		h = ck
		i = e6
		j = aI
		k = aB
		l = dp
		n = aM
		o = ax
		p = cT
		q = cU
		r = cV
		s = aN
		t = aO
		u = cW
		v = cX
		w = aP
		x = aQ
		y = aR
		z = aS
		A = aT
		B = cY
		C = aU
		D = aV
		E = aW
		F = aX
		G = aY
		H = aZ
		I = a0
		J = a1
		K = a2
		L = a3
		N = 0
		goto a
	}
	goto aU
aV:
	jY = oj
	goto aW
aX:
	if jY != 0 {
		j1 = e5
		hN = jY
		a9 = e6
		goto N
	}
	D8 = base.B2i32(0 <= ay)
	if 0 <= ay {
		j1 = e5
		hN = D8
		a9 = e6
		goto N
	}
	hM = 2
	jZ = 0
	goto aY
aZ:
	m.StepsLeft = b - 1
	Ea = Fn5038(m, aa, 0, 2)
	a = m.M
	b = m.StepsLeft
	t5 = 1
	Eb = m.G1
	if Eb == t5 {
		c = hM
		d = ay
		e = az
		f = aa
		g = jZ
		h = ck
		i = e6
		j = aI
		k = aB
		l = dp
		n = aM
		o = ax
		p = cT
		q = cU
		r = cV
		s = aN
		t = aO
		u = cW
		v = cX
		w = aP
		x = aQ
		y = aR
		z = aS
		A = aT
		B = cY
		C = aU
		D = aV
		E = aW
		F = aX
		G = aY
		H = aZ
		I = a0
		J = a1
		K = a2
		L = a3
		N = t5
		goto a
	}
	j0 = Ea
	goto a0
a1:
	Ed = *(*int32)(unsafe.Add(a, uint32(j0+12)))
	if Ed == 0 {
		oh = hM
		oi = ax
		goto t
	}
	tW = hM
	tX = aa
	tY = jZ
	og = j0
	tZ = ax
	goto Y
a2:
	if ay != 0 {
		bY = j1
		goto ba
	}
	Ef = *(*int32)(unsafe.Add(a, uint32(aa+68)))
	hO = Ef
	goto a3
a4:
	t6 = Eg
	goto a5
a6:
	Eh = m.G1
	if base.B2i32(Eh == 0)|base.B2i32(a4 == 2) != 0 {
		goto gm
	}
	ug = hO
gn:
	j5 = ug
	goto a7
gm:
	ok = 0
	Ei = m.G1
	if Ei == 2 {
		goto gp
	}
	t8 = ok
	t9 = ok
gq:
	Ep = m.G1
	if Ep == 2 {
		goto gr
	}
	ua = ok
gs:
	Ew = m.G1
	if Ew == 0 {
		goto gt
	}
	j2 = t9
gu:
	Ey = m.G1
	if Ey == 0 {
		goto gv
	}
	on = t8
	j3 = j2
gw:
	EB = m.G1
	uc = 0
	if base.B2i32(EB == uc)|base.B2i32(ua == uc) != 0 {
		goto gx
	}
	oo = on
gy:
	EE = m.G1
	if EE == 0 {
		goto gz
	}
	ue = j3
gA:
	j4 = ue
v:
	EH = m.G1
	if EH == 0 {
		goto gB
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	ER = m.G1
	if ER == 1 {
		c = hO
		d = ay
		e = az
		f = aa
		g = hN
		h = ck
		i = a9
		j = aI
		k = aB
		l = dp
		n = aM
		o = ax
		p = cT
		q = cU
		r = cV
		s = aN
		t = aO
		u = cW
		v = cX
		w = aP
		x = aQ
		y = aR
		z = aS
		A = aT
		B = cY
		C = aU
		D = aV
		E = aW
		F = aX
		G = aY
		H = aZ
		I = a0
		J = a1
		K = a2
		L = a3
		N = 2
		goto a
	}
	ug = op
	goto gn
gp:
	Ej = m.G2
	Ek = m.G2
	El = *(*int32)(unsafe.Add(a, uint32(Ek)))
	*(*int32)(unsafe.Add(a, uint32(Ej))) = El - 8
	Em = m.G2
	t7 = *(*int32)(unsafe.Add(a, uint32(Em)))
	En = *(*int32)(unsafe.Add(a, uint32(t7)))
	Eo = *(*int32)(unsafe.Add(a, uint32(t7)+4))
	t8 = Eo
	t9 = En
	goto gq
gC:
	EI = m.G2
	EJ = *(*int32)(unsafe.Add(a, uint32(EI)))
	*(*int32)(unsafe.Add(a, uint32(EJ))) = 0
	EK = m.G2
	EL = m.G2
	EM = *(*int32)(unsafe.Add(a, uint32(EL)))
	*(*int32)(unsafe.Add(a, uint32(EK))) = EM + 4
	EN = m.G2
	uf = *(*int32)(unsafe.Add(a, uint32(EN)))
	*(*int32)(unsafe.Add(a, uint32(uf))) = j3
	*(*int32)(unsafe.Add(a, uint32(uf)+4)) = on
	EO = m.G2
	EP = m.G2
	EQ = *(*int32)(unsafe.Add(a, uint32(EP)))
	*(*int32)(unsafe.Add(a, uint32(EO))) = EQ + 8
	op = 0
	goto w
gr:
	Eq = m.G2
	Er = m.G2
	Es = *(*int32)(unsafe.Add(a, uint32(Er)))
	*(*int32)(unsafe.Add(a, uint32(Eq))) = Es - 4
	Et = m.G2
	Eu = *(*int32)(unsafe.Add(a, uint32(Et)))
	Ev = *(*int32)(unsafe.Add(a, uint32(Eu)))
	ua = Ev
	goto gs
gt:
	Ex = *(*int32)(unsafe.Add(a, _consts[11]))
	j2 = Ex
	goto gu
gv:
	if j2 != 0 {
		j4 = j2
		goto v
	}
	ol = *(*int32)(unsafe.Add(a, _consts[12]))
	if !(0 <= ol) {
		on = ol
		j3 = 0
		goto gw
	}
	ub = ol & 16777215
	Ez = *(*int32)(unsafe.Add(a, _consts[13]))
	if ub < Ez {
		goto gD
	}
	om = 0
gE:
	*(*int32)(unsafe.Add(a, _consts[11])) = om
	op = om
	goto w
gD:
	EA = *(*int32)(unsafe.Add(a, uint32(ub<<4)+uint32(_consts[14])))
	om = EA
	goto gE
gx:
	m.StepsLeft = b - 1
	EC = Fn3608(m)
	a = m.M
	b = m.StepsLeft
	ED = m.G1
	if ED == 1 {
		goto gC
	}
	oo = EC
	goto gy
gz:
	if oo < 0 {
		j4 = j3
		goto v
	}
	ud = oo & 16777215
	EF = *(*int32)(unsafe.Add(a, _consts[13]))
	if EF <= ud {
		j4 = 0
		goto v
	}
	EG = *(*int32)(unsafe.Add(a, uint32(ud<<4)+uint32(_consts[14])))
	ue = EG
	goto gA
gB:
	op = j4
	goto w
a8:
	j6 = 0
	ET = m.G1
	if ET == 2 {
		goto gF
	}
	j8 = j6
	oq = j6
	or = j5
	uh = j6
gG:
	E2 = m.G1
	if E2 == 2 {
		goto gH
	}
	ui = j6
gI:
	E9 = m.G1
	if E9 == 0 {
		goto gJ
	}
	os = or
	ot = uh
gK:
	Fc = m.G1
	uj = 0
	if base.B2i32(Fc == uj)|base.B2i32(ui == uj) != 0 {
		goto gL
	}
	uk = j8
gM:
	Ff = m.G1
	if Ff == 0 {
		goto gN
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	Fp = m.G1
	if Fp == 1 {
		c = j5
		d = ay
		e = az
		f = aa
		g = hN
		h = ck
		i = a9
		j = aI
		k = aB
		l = dp
		n = aM
		o = ax
		p = cT
		q = cU
		r = cV
		s = aN
		t = aO
		u = cW
		v = cX
		w = aP
		x = aQ
		y = aR
		z = aS
		A = aT
		B = cY
		C = aU
		D = aV
		E = aW
		F = aX
		G = aY
		H = aZ
		I = a0
		J = a1
		K = a2
		L = a3
		N = 3
		goto a
	}
	ou = ul
	goto a9
gF:
	EU = m.G2
	EV = m.G2
	EW = *(*int32)(unsafe.Add(a, uint32(EV)))
	*(*int32)(unsafe.Add(a, uint32(EU))) = EW - 16
	EX = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(EX)))
	EY = *(*int32)(unsafe.Add(a, uint32(j7)))
	EZ = *(*int32)(unsafe.Add(a, uint32(j7)+4))
	E0 = *(*int32)(unsafe.Add(a, uint32(j7)+8))
	E1 = *(*int32)(unsafe.Add(a, uint32(j7)+12))
	j8 = EY
	oq = EZ
	or = E0
	uh = E1
	goto gG
gO:
	Fg = m.G2
	Fh = *(*int32)(unsafe.Add(a, uint32(Fg)))
	*(*int32)(unsafe.Add(a, uint32(Fh))) = 0
	Fi = m.G2
	Fj = m.G2
	Fk = *(*int32)(unsafe.Add(a, uint32(Fj)))
	*(*int32)(unsafe.Add(a, uint32(Fi))) = Fk + 4
	Fl = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(Fl)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = j8
	*(*int32)(unsafe.Add(a, uint32(j9)+4)) = oq
	*(*int32)(unsafe.Add(a, uint32(j9)+8)) = os
	*(*int32)(unsafe.Add(a, uint32(j9)+12)) = ot
	Fm = m.G2
	Fn = m.G2
	Fo = *(*int32)(unsafe.Add(a, uint32(Fn)))
	*(*int32)(unsafe.Add(a, uint32(Fm))) = Fo + 16
	ul = 0
	goto Z
gH:
	E3 = m.G2
	E4 = m.G2
	E5 = *(*int32)(unsafe.Add(a, uint32(E4)))
	*(*int32)(unsafe.Add(a, uint32(E3))) = E5 - 4
	E6 = m.G2
	E7 = *(*int32)(unsafe.Add(a, uint32(E6)))
	E8 = *(*int32)(unsafe.Add(a, uint32(E7)))
	ui = E8
	goto gI
gJ:
	Fa = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	Fb = Fn3558(m, or)
	a = m.M
	b = m.StepsLeft
	os = Fb
	ot = Fa
	goto gK
gL:
	m.StepsLeft = b - 1
	Fd = Fn7546(m, ot, j8, oq, os)
	a = m.M
	b = m.StepsLeft
	Fe = m.G1
	if Fe == 1 {
		goto gO
	}
	uk = Fd
	goto gM
gN:
	ul = uk
	goto Z
bb:
	ka = hN
	goto bc
bd:
	if ka != 0 {
		bO = bY
		dY = ka
		aJ = ck
		goto g
	}
	um = *(*int32)(unsafe.Add(a, _consts[15]))
	Ft = base.B2i32(um != bY)
	if um != bY {
		bO = bY
		dY = Ft
		aJ = ck
		goto g
	}
	un = *(*int32)(unsafe.Add(a, uint32(aa+72)))
	if un != 0 {
		bO = bY
		dY = un
		aJ = ck
		goto g
	}
	Fu = int32(*(*uint8)(unsafe.Add(a, uint32(aa+13))))
	uo = Fu & 16
	if uo != 0 {
		bO = bY
		dY = uo
		aJ = ck
		goto g
	}
	Fv = *(*int32)(unsafe.Add(a, uint32(aa+68)))
	hP = Fv
	goto be
bf:
	up = Fw
	goto bg
bh:
	Fx = m.G1
	if base.B2i32(Fx == 0)|base.B2i32(a4 == 4) != 0 {
		goto gP
	}
	uz = hP
gQ:
	dq = uz
	goto bi
gP:
	ov = 0
	Fy = m.G1
	if Fy == 2 {
		goto gR
	}
	ur = ov
	us = ov
gS:
	FF = m.G1
	if FF == 2 {
		goto gT
	}
	ut = ov
gU:
	FM = m.G1
	if FM == 0 {
		goto gV
	}
	kb = us
gW:
	FO = m.G1
	if FO == 0 {
		goto gX
	}
	oy = ur
	kc = kb
gY:
	FR = m.G1
	uv = 0
	if base.B2i32(FR == uv)|base.B2i32(ut == uv) != 0 {
		goto gZ
	}
	oz = oy
g0:
	FU = m.G1
	if FU == 0 {
		goto g1
	}
	ux = kc
g2:
	kd = ux
x:
	FX = m.G1
	if FX == 0 {
		goto g3
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	F7 = m.G1
	if F7 == 1 {
		c = bY
		d = ay
		e = az
		f = aa
		g = hP
		h = ck
		i = a9
		j = aI
		k = aB
		l = dp
		n = aM
		o = ax
		p = cT
		q = cU
		r = cV
		s = aN
		t = aO
		u = cW
		v = cX
		w = aP
		x = aQ
		y = aR
		z = aS
		A = aT
		B = cY
		C = aU
		D = aV
		E = aW
		F = aX
		G = aY
		H = aZ
		I = a0
		J = a1
		K = a2
		L = a3
		N = 4
		goto a
	}
	uz = oA
	goto gQ
gR:
	Fz = m.G2
	FA = m.G2
	FB = *(*int32)(unsafe.Add(a, uint32(FA)))
	*(*int32)(unsafe.Add(a, uint32(Fz))) = FB - 8
	FC = m.G2
	uq = *(*int32)(unsafe.Add(a, uint32(FC)))
	FD = *(*int32)(unsafe.Add(a, uint32(uq)))
	FE = *(*int32)(unsafe.Add(a, uint32(uq)+4))
	ur = FE
	us = FD
	goto gS
g4:
	FY = m.G2
	FZ = *(*int32)(unsafe.Add(a, uint32(FY)))
	*(*int32)(unsafe.Add(a, uint32(FZ))) = 0
	F0 = m.G2
	F1 = m.G2
	F2 = *(*int32)(unsafe.Add(a, uint32(F1)))
	*(*int32)(unsafe.Add(a, uint32(F0))) = F2 + 4
	F3 = m.G2
	uy = *(*int32)(unsafe.Add(a, uint32(F3)))
	*(*int32)(unsafe.Add(a, uint32(uy))) = kc
	*(*int32)(unsafe.Add(a, uint32(uy)+4)) = oy
	F4 = m.G2
	F5 = m.G2
	F6 = *(*int32)(unsafe.Add(a, uint32(F5)))
	*(*int32)(unsafe.Add(a, uint32(F4))) = F6 + 8
	oA = 0
	goto y
gT:
	FG = m.G2
	FH = m.G2
	FI = *(*int32)(unsafe.Add(a, uint32(FH)))
	*(*int32)(unsafe.Add(a, uint32(FG))) = FI - 4
	FJ = m.G2
	FK = *(*int32)(unsafe.Add(a, uint32(FJ)))
	FL = *(*int32)(unsafe.Add(a, uint32(FK)))
	ut = FL
	goto gU
gV:
	FN = *(*int32)(unsafe.Add(a, _consts[11]))
	kb = FN
	goto gW
gX:
	if kb != 0 {
		kd = kb
		goto x
	}
	ow = *(*int32)(unsafe.Add(a, _consts[12]))
	if !(0 <= ow) {
		oy = ow
		kc = 0
		goto gY
	}
	uu = ow & 16777215
	FP = *(*int32)(unsafe.Add(a, _consts[13]))
	if uu < FP {
		goto g5
	}
	ox = 0
g6:
	*(*int32)(unsafe.Add(a, _consts[11])) = ox
	oA = ox
	goto y
g5:
	FQ = *(*int32)(unsafe.Add(a, uint32(uu<<4)+uint32(_consts[14])))
	ox = FQ
	goto g6
gZ:
	m.StepsLeft = b - 1
	FS = Fn3608(m)
	a = m.M
	b = m.StepsLeft
	FT = m.G1
	if FT == 1 {
		goto g4
	}
	oz = FS
	goto g0
g1:
	if oz < 0 {
		kd = kc
		goto x
	}
	uw = oz & 16777215
	FV = *(*int32)(unsafe.Add(a, _consts[13]))
	if FV <= uw {
		kd = 0
		goto x
	}
	FW = *(*int32)(unsafe.Add(a, uint32(uw<<4)+uint32(_consts[14])))
	ux = FW
	goto g2
g3:
	oA = kd
	goto y
bj:
	uA = *(*int32)(unsafe.Add(a, uint32(dq+12)))
	F9 = base.B2i32(uA != 1)
	if uA != 1 {
		bO = bY
		dY = dq
		aJ = F9
		goto g
	}
	Ga = int32(*(*uint8)(unsafe.Add(a, uint32(dq+71))))
	oB = Ga & 1
	if oB != 0 {
		bO = bY
		dY = dq
		aJ = oB
		goto g
	}
	oC = oB
	goto bk
bl:
	Gc = m.G1
	if Gc == 2 {
		goto g7
	}
	uB = Q
	uC = Q
	uD = Q
	e7 = aa
	uE = Q
	uF = Q
	uG = Q
	uH = dq
	uI = Q
	uJ = Q
	uK = Q
	uL = Q
	uM = Q
	uN = Q
	uO = Q
	uP = Q
	oD = az
g8:
	Gy = m.G1
	if Gy == 2 {
		goto g9
	}
	cG = Q
ha:
	GF = m.G1
	if GF == 0 {
		goto hb
	}
	uR = uB
	uS = uC
	uT = uG
	cZ = uI
	dr = uK
	e8 = uL
	uU = uM
	ke = uO
	oG = uP
hc:
	uV = uR
	hQ = uS
	uW = uD
	cl = e7
	oH = uE
	oI = uF
	bk = uT
	cH = uH
	oJ = uJ
	cm = uU
	oK = uN
hd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	GG = m.G1
	if GG == 0 {
		goto he
	}
	bZ = uV
	kf = uW
hf:
	GH = m.G1
	if GH == 0 {
		goto hg
	}
	bl = bZ
	kn = kf
	hY = oH
	ba = oI
	fb = oJ
	c0 = oK
hh:
	GR = m.G1
	if GR == 0 {
		goto hi
	}
	ko = hQ
hj:
	GS = m.G1
	vi = 0
	if base.B2i32(GS == vi)|base.B2i32(cG == vi) != 0 {
		goto hk
	}
	oT = ko
hl:
	Ht = m.G1
	if Ht == 0 {
		goto hm
	}
	bm = oT
hn:
	Hw = m.G1
	if Hw != 0 {
		goto ho
	}
	ks = bl + bk - ba
hp:
	Hx = m.G1
	if base.B2i32(Hx == 0)|base.B2i32(cG == 1) != 0 {
		goto hq
	}
	vr = ks
hr:
	HA = m.G1
	if HA == 0 {
		goto hs
	}
	ku = vr
	kv = hY
	kw = cH
	kx = fb
ht:
	HK = m.G1
	if base.B2i32(HK == 0)|base.B2i32(cG == 2) != 0 {
		goto hu
	}
	oU = kw
hv:
	HN = m.G1
	if HN == 0 {
		v0 = bl
		dX = bm
		o7 = ku
		h1 = cl
		o8 = kv
		o9 = ba
		pa = bk
		pb = oU
		pc = kx
		pd = cm
		pe = c0
		goto hw
	}
	cJ = bm
	dV = ku
	dW = kv
	c1 = oU
	dt = kx
k:
	HO = m.G1
	if HO == 0 {
		goto hx
	}
	ky = bl
	h0 = bk
hy:
	HQ = m.G1
	if HQ == 0 {
		goto hz
	}
	kz = ky
	kA = dV
	kB = dW
hA:
	HT = m.G1
	if base.B2i32(HT == 0)|base.B2i32(cG == 3) != 0 {
		goto hB
	}
	oW = kz
hC:
	HW = m.G1
	if HW != 0 {
		goto hD
	}
	vC = oW + cm
hE:
	oX = oW
	oY = kA
	oZ = kB
	o0 = vC
hF:
	HX = m.G1
	if HX == 0 {
		goto hG
	}
	vD = oX
hH:
	kC = vD
	fc = cJ
	fd = oY
	fe = oZ
	ff = ba
	fg = h0
	fh = c1
	fi = dt
	fj = o0
	fk = c0
hI:
	HZ = m.G1
	if HZ == 0 {
		goto hJ
	}
	kD = kC
hK:
	H0 = m.G1
	if base.B2i32(H0 == 0)|base.B2i32(cG == 4) != 0 {
		goto hL
	}
hM:
	Iu = m.G1
	if Iu == 0 {
		goto hN
	}
	kE = cl
hO:
	Iw = m.G1
	if base.B2i32(Iw == 0)|base.B2i32(cG == 5) != 0 {
		goto hP
	}
hQ:
	Iy = m.G1
	if Iy == 0 {
		goto hR
	}
	kF = kD
	fl = kE
aa:
	Iz = m.G1
	if base.B2i32(Iz == 0)|base.B2i32(cG == 6) != 0 {
		goto hS
	}
	kG = kF
hT:
	IC = m.G1
	if IC == 0 {
		goto hU
	}
	vO = kG
hV:
	vP = vO
	o5 = fc
	vQ = fd
	vR = fl
	vS = fe
	vT = ff
	vU = fg
	vV = fh
	vW = fi
	vX = fj
	vY = fk
hW:
	ID = m.G1
	if ID == 0 {
		goto hX
	}
	vZ = vP
hY:
	v0 = vZ
	dX = o5
	o7 = vQ
	h1 = vR
	o8 = vS
	o9 = vT
	pa = vU
	pb = vV
	pc = vW
	pd = vX
	pe = vY
hw:
	IE = m.G1
	if IE == 0 {
		goto hZ
	}
	h2 = v0
h0:
	IG = m.G1
	if h2 != 0 {
		goto h1
	}
	v1 = 1
h2:
	if v1 != 0 {
		goto h3
	}
	kK = h2
h4:
	Ji = m.G1
	if base.B2i32(Ji == 0)|base.B2i32(cG == 8) != 0 {
		goto h5
	}
h6:
	JS = m.G1
	if JS != 0 {
		goto h7
	}
	wm = h1 + 20
	JT = *(*int32)(unsafe.Add(a, uint32(wm)))
	*(*int32)(unsafe.Add(a, uint32(wm))) = JT + 1
	JU = *(*int32)(unsafe.Add(a, uint32(e8)+12))
	JV = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = JU | JV&-3145729
	wn = dX
h8:
	wo = wn
h9:
	JW = m.G1
	if JW == 0 {
		goto ia
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	J6 = m.G1
	if J6 == 1 {
		c = bY
		d = ay
		e = az
		f = aa
		g = dq
		h = oC
		i = a9
		j = aI
		k = aB
		l = dp
		n = aM
		o = ax
		p = cT
		q = cU
		r = cV
		s = aN
		t = aO
		u = cW
		v = cX
		w = aP
		x = aQ
		y = aR
		z = aS
		A = aT
		B = cY
		C = aU
		D = aV
		E = aW
		F = aX
		G = aY
		H = aZ
		I = a0
		J = a1
		K = a2
		L = a3
		N = 5
		goto a
	}
	po = wp
	goto bm
g7:
	Gd = m.G2
	Ge = m.G2
	Gf = *(*int32)(unsafe.Add(a, uint32(Ge)))
	*(*int32)(unsafe.Add(a, uint32(Gd))) = Gf - 68
	Gg = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(Gg)))
	Gh = *(*int32)(unsafe.Add(a, uint32(a5)))
	Gi = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	Gj = *(*int32)(unsafe.Add(a, uint32(a5)+16))
	Gk = *(*int32)(unsafe.Add(a, uint32(a5)+20))
	Gl = *(*int32)(unsafe.Add(a, uint32(a5)+24))
	Gm = *(*int32)(unsafe.Add(a, uint32(a5)+28))
	Gn = *(*int32)(unsafe.Add(a, uint32(a5)+32))
	Go = *(*int32)(unsafe.Add(a, uint32(a5)+36))
	Gp = *(*int32)(unsafe.Add(a, uint32(a5)+40))
	Gq = *(*int32)(unsafe.Add(a, uint32(a5)+44))
	Gr = *(*int32)(unsafe.Add(a, uint32(a5)+48))
	Gs = *(*int32)(unsafe.Add(a, uint32(a5)+52))
	Gt = *(*int32)(unsafe.Add(a, uint32(a5)+56))
	Gu = *(*int32)(unsafe.Add(a, uint32(a5)+60))
	Gv = *(*int32)(unsafe.Add(a, uint32(a5)+64))
	Gw = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	Gx = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	uB = Gx
	uC = Gj
	uD = Gk
	e7 = Gh
	uE = Gl
	uF = Gm
	uG = Gn
	uH = Gw
	uI = Go
	uJ = Gp
	uK = Gq
	uL = Gr
	uM = Gs
	uN = Gt
	uO = Gu
	uP = Gv
	oD = Gi
	goto g8
b:
	JX = m.G2
	JY = *(*int32)(unsafe.Add(a, uint32(JX)))
	*(*int32)(unsafe.Add(a, uint32(JY))) = dd
	JZ = m.G2
	J0 = m.G2
	J1 = *(*int32)(unsafe.Add(a, uint32(J0)))
	*(*int32)(unsafe.Add(a, uint32(JZ))) = J1 + 4
	J2 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(J2)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = c5
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = c9
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = oD
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = c2
	*(*int32)(unsafe.Add(a, uint32(a6)+16)) = c3
	*(*int32)(unsafe.Add(a, uint32(a6)+20)) = c4
	*(*int32)(unsafe.Add(a, uint32(a6)+24)) = c6
	*(*int32)(unsafe.Add(a, uint32(a6)+28)) = c7
	*(*int32)(unsafe.Add(a, uint32(a6)+32)) = c8
	*(*int32)(unsafe.Add(a, uint32(a6)+36)) = cZ
	*(*int32)(unsafe.Add(a, uint32(a6)+40)) = da
	*(*int32)(unsafe.Add(a, uint32(a6)+44)) = dr
	*(*int32)(unsafe.Add(a, uint32(a6)+48)) = e8
	*(*int32)(unsafe.Add(a, uint32(a6)+52)) = db
	*(*int32)(unsafe.Add(a, uint32(a6)+56)) = dc
	*(*int32)(unsafe.Add(a, uint32(a6)+60)) = ke
	*(*int32)(unsafe.Add(a, uint32(a6)+64)) = oG
	J3 = m.G2
	J4 = m.G2
	J5 = *(*int32)(unsafe.Add(a, uint32(J4)))
	*(*int32)(unsafe.Add(a, uint32(J3))) = J5 + 68
	wp = 0
	goto ab
g9:
	Gz = m.G2
	GA = m.G2
	GB = *(*int32)(unsafe.Add(a, uint32(GA)))
	*(*int32)(unsafe.Add(a, uint32(Gz))) = GB - 4
	GC = m.G2
	GD = *(*int32)(unsafe.Add(a, uint32(GC)))
	GE = *(*int32)(unsafe.Add(a, uint32(GD)))
	cG = GE
	goto ha
hb:
	uQ = m.G0
	oE = uQ - 16
	m.G0 = oE
	oF = 0
	*(*int32)(unsafe.Add(a, uint32(oE)+12)) = oF
	uR = uQ
	uS = 2
	uT = oF
	cZ = e7 + 56
	dr = e7 + 52
	e8 = oE
	uU = oF
	ke = e7 + 48
	oG = e7 + 8
	goto hc
he:
	uX = *(*int32)(unsafe.Add(a, uint32(cZ)))
	bZ = uX
	kf = base.B2i32(uX <= 0)
	goto hf
hg:
	if kf != 0 {
		kC = bZ
		fc = hQ
		fd = kf
		fe = oH
		ff = oI
		fg = bk
		fh = cH
		fi = oJ
		fj = cm
		fk = oK
		goto hI
	}
	kg = 0
	uY = *(*int32)(unsafe.Add(a, uint32(dr)))
	GI = *(*int32)(unsafe.Add(a, uint32(ke)))
	cI = uY + GI
	if cI&3 == kg {
		goto ac
	}
	if bZ == 0 {
		goto ac
	}
	GJ = int32(*(*uint8)(unsafe.Add(a, uint32(cI))))
	if GJ == 10 {
		goto ib
	}
	uZ = 1
	hR = bZ - uZ
	u0 = 0
	u1 = base.B2i32(hR != u0)
	hS = cI + uZ
	if hS&3 == u0 {
		cn = hS
		co = hR
		ds = u1
		goto c
	}
	if hR == 0 {
		cn = hS
		co = hR
		ds = u1
		goto c
	}
	GK = int32(*(*uint8)(unsafe.Add(a, uint32(hS))))
	if GK == 10 {
		e9 = hS
		fa = hR
		goto l
	}
	u2 = 2
	hT = bZ - u2
	u3 = 0
	u4 = base.B2i32(hT != u3)
	hU = cI + u2
	if hU&3 == u3 {
		cn = hU
		co = hT
		ds = u4
		goto c
	}
	if hT == 0 {
		cn = hU
		co = hT
		ds = u4
		goto c
	}
	GL = int32(*(*uint8)(unsafe.Add(a, uint32(hU))))
	if GL == 10 {
		e9 = hU
		fa = hT
		goto l
	}
	oL = 3
	hV = bZ - oL
	u5 = 0
	u6 = base.B2i32(hV != u5)
	hW = cI + oL
	if hW&oL == u5 {
		cn = hW
		co = hV
		ds = u6
		goto c
	}
	if hV == 0 {
		cn = hW
		co = hV
		ds = u6
		goto c
	}
	GM = int32(*(*uint8)(unsafe.Add(a, uint32(hW))))
	if GM == 10 {
		e9 = hW
		fa = hV
		goto l
	}
	u7 = 4
	u8 = bZ - u7
	cn = cI + u7
	co = u8
	ds = base.B2i32(u8 != 0)
c:
	if ds == 0 {
		goto ad
	}
	GN = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	if GN == 10 {
		oO = cn
		ki = co
		goto ae
	}
	if uint32(co) < 4 {
		oO = cn
		ki = co
		goto ae
	}
	kh = cn
	oM = co
ic:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	GO = *(*int32)(unsafe.Add(a, uint32(kh)))
	u9 = GO ^ 168430090
	va = -2139062144
	if (16843008-u9|u9)&va != va {
		e9 = kh
		fa = oM
		goto l
	}
	vb = 4
	vc = kh + vb
	oN = oM - vb
	if 3 < uint32(oN) {
		kh = vc
		oM = oN
		goto ic
	}
	oO = vc
	ki = oN
ae:
	if ki == 0 {
		goto ad
	}
	e9 = oO
	fa = ki
l:
	kj = e9
	vd = fa
id:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	GP = int32(*(*uint8)(unsafe.Add(a, uint32(kj))))
	if 10 == GP {
		goto ie
	}
	ve = 1
	vf = vd - ve
	if vf != 0 {
		kj = kj + ve
		vd = vf
		goto id
	}
ad:
	hX = 0
ig:
	if hX == 0 {
		kl = bZ
		km = kg
		goto z
	}
	kk = hX - cI + 1
	if oD == 0 {
		kl = kk
		km = kg
		goto z
	}
	if kk < 2 {
		kl = kk
		km = 1
		goto z
	}
	vg = 1
	GQ = int32(*(*uint8)(unsafe.Add(a, uint32(hX-vg))))
	if GQ == 13 {
		goto ih
	}
	vh = vg
ii:
	kl = kk
	km = vh
z:
	bl = kl
	kn = base.B2i32(hQ != 2)
	hY = uY
	ba = km
	fb = cI
	c0 = hX
	goto hh
ac:
	cn = cI
	co = bZ
	ds = base.B2i32(bZ != kg)
	goto c
ib:
	e9 = cI
	fa = bZ
	goto l
ie:
	hX = kj
	goto ig
ih:
	vh = 2
	goto ii
hi:
	if kn != 0 {
		bm = hQ
		goto hn
	}
	ko = bl - ba
	goto hj
hk:
	oP = 0
	GT = m.G1
	if GT == 2 {
		goto ij
	}
	kq = fb
	oQ = ko
	vj = oP
	vk = oP
ik:
	G5 = m.G1
	if G5 == 2 {
		goto il
	}
	vl = oP
im:
	Hc = m.G1
	if Hc == 0 {
		goto in
	}
	oR = vj
	oS = vk
io:
	Hf = m.G1
	vm = 0
	if base.B2i32(Hf == vm)|base.B2i32(vl == vm) != 0 {
		goto ip
	}
	vn = kq
iq:
	Hi = m.G1
	if Hi == 0 {
		goto ir
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	Hs = m.G1
	if Hs == 1 {
		c2 = bl
		c3 = ko
		c4 = kn
		c5 = cl
		c6 = hY
		c7 = ba
		c8 = bk
		c9 = cH
		da = fb
		db = cm
		dc = c0
		dd = 0
		goto b
	}
	oT = vo
	goto hl
ij:
	GU = m.G2
	GV = m.G2
	GW = *(*int32)(unsafe.Add(a, uint32(GV)))
	*(*int32)(unsafe.Add(a, uint32(GU))) = GW - 16
	GX = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(GX)))
	GY = *(*int32)(unsafe.Add(a, uint32(kp)))
	GZ = *(*int32)(unsafe.Add(a, uint32(kp)+4))
	G3 = *(*int32)(unsafe.Add(a, uint32(kp)+8))
	G4 = *(*int32)(unsafe.Add(a, uint32(kp)+12))
	kq = GY
	oQ = GZ
	vj = G4
	vk = G3
	goto ik
is:
	Hj = m.G2
	Hk = *(*int32)(unsafe.Add(a, uint32(Hj)))
	*(*int32)(unsafe.Add(a, uint32(Hk))) = 0
	Hl = m.G2
	Hm = m.G2
	Hn = *(*int32)(unsafe.Add(a, uint32(Hm)))
	*(*int32)(unsafe.Add(a, uint32(Hl))) = Hn + 4
	Ho = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(Ho)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = kq
	*(*int32)(unsafe.Add(a, uint32(kr)+4)) = oQ
	*(*int32)(unsafe.Add(a, uint32(kr)+8)) = oS
	*(*int32)(unsafe.Add(a, uint32(kr)+12)) = oR
	Hp = m.G2
	Hq = m.G2
	Hr = *(*int32)(unsafe.Add(a, uint32(Hq)))
	*(*int32)(unsafe.Add(a, uint32(Hp))) = Hr + 16
	vo = 0
	goto af
il:
	G6 = m.G2
	G7 = m.G2
	G8 = *(*int32)(unsafe.Add(a, uint32(G7)))
	*(*int32)(unsafe.Add(a, uint32(G6))) = G8 - 4
	G9 = m.G2
	Ha = *(*int32)(unsafe.Add(a, uint32(G9)))
	Hb = *(*int32)(unsafe.Add(a, uint32(Ha)))
	vl = Hb
	goto im
in:
	Hd = *(*int32)(unsafe.Add(a, _consts[16]))
	He = *(*int32)(unsafe.Add(a, _consts[3]))
	oR = He
	oS = Hd
	goto io
ip:
	m.StepsLeft = b - 1
	Hg = Fn7521(m, oR, kq, oQ, oS)
	a = m.M
	b = m.StepsLeft
	Hh = m.G1
	if Hh == 1 {
		goto is
	}
	vn = Hg
	goto iq
ir:
	vo = vn
	goto af
hm:
	Hu = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = bl + Hu
	Hv = *(*int32)(unsafe.Add(a, uint32(cZ)))
	vp = Hv - bl
	*(*int32)(unsafe.Add(a, uint32(cZ))) = vp
	cJ = oT
	dV = vp
	dW = hY
	c1 = cH
	dt = fb
	goto k
ho:
	ks = kn
	goto hp
hq:
	m.StepsLeft = b - 1
	Hy = Fn7522(m, bm, ks)
	a = m.M
	b = m.StepsLeft
	vq = 1
	Hz = m.G1
	if Hz == vq {
		c2 = bl
		c3 = bm
		c4 = ks
		c5 = cl
		c6 = hY
		c7 = ba
		c8 = bk
		c9 = cH
		da = fb
		db = cm
		dc = c0
		dd = vq
		goto b
	}
	vr = Hy
	goto hr
hs:
	dT = bm + 16
	HB = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+1)))
	if HB&32 != 0 {
		goto it
	}
	vs = dT
iu:
	vt = *(*int32)(unsafe.Add(a, uint32(dr)))
	kt = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 0 < kt {
		goto iv
	}
	dU = kt
	vv = vt
iw:
	*(*int32)(unsafe.Add(a, uint32(cZ))) = dU - ba
	*(*int32)(unsafe.Add(a, uint32(dr))) = ba + vv
	HG = base.B2i32(bl != 1)
	if bl != 1 {
		cJ = bm
		dV = dT
		dW = HG
		c1 = cH
		dt = dU
		goto k
	}
	HH = base.B2i32(ba != 1)
	if ba != 1 {
		cJ = bm
		dV = dT
		dW = HH
		c1 = cH
		dt = dU
		goto k
	}
	HI = base.B2i32(bk <= 0)
	if bk <= 0 {
		cJ = bm
		dV = dT
		dW = HI
		c1 = cH
		dt = dU
		goto k
	}
	vw = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+1)))
	vx = base.B2i32(vw&32 == 0)
	if vw&32 == 0 {
		goto ix
	}
	HJ = *(*int32)(unsafe.Add(a, uint32(dT)))
	vy = HJ
iy:
	vz = int32(*(*uint8)(unsafe.Add(a, uint32(vy+bk-1))))
	vA = base.B2i32(vz != 13)
	if vz != 13 {
		cJ = bm
		dV = vA
		dW = vx
		c1 = cH
		dt = dU
		goto k
	}
	ku = vA
	kv = vx
	kw = bk - 1
	kx = dU
	goto ht
it:
	HC = *(*int32)(unsafe.Add(a, uint32(dT)))
	vs = HC
	goto iu
iv:
	vu = bl - ba
	if kt < vu {
		goto iz
	}
	hZ = vu
iA:
	if hZ != 0 {
		goto iB
	}
iC:
	HE = *(*int32)(unsafe.Add(a, uint32(dr)))
	HF = *(*int32)(unsafe.Add(a, uint32(cZ)))
	dU = HF - hZ
	vv = hZ + HE
	goto iw
iz:
	hZ = kt
	goto iA
iB:
	HD = *(*int32)(unsafe.Add(a, uint32(ke)))
	base.MemoryCopy(m, vs+bk, vt+HD, hZ)
	goto iC
ix:
	vy = dT
	goto iy
hu:
	m.StepsLeft = b - 1
	HL = Fn7522(m, bm, kw)
	a = m.M
	b = m.StepsLeft
	HM = m.G1
	if HM == 1 {
		c2 = bl
		c3 = bm
		c4 = ku
		c5 = cl
		c6 = kv
		c7 = ba
		c8 = bk
		c9 = kw
		da = kx
		db = cm
		dc = c0
		dd = 2
		goto b
	}
	oU = HL
	goto hv
hx:
	HP = *(*int32)(unsafe.Add(a, uint32(e8)+12))
	ky = base.B2i32(HP == 3145728)
	h0 = bk + (bl - ba)
	goto hy
hz:
	if ky != 0 {
		oX = ky
		oY = dV
		oZ = dW
		o0 = cm
		goto hF
	}
	vB = cJ + 16
	HR = int32(*(*uint8)(unsafe.Add(a, uint32(cJ)+1)))
	if HR&32 != 0 {
		goto iD
	}
	oV = vB
iE:
	kz = oV + h0
	kA = oV + cm
	kB = e8 + 12
	goto hA
iD:
	HS = *(*int32)(unsafe.Add(a, uint32(vB)))
	oV = HS
	goto iE
hB:
	m.StepsLeft = b - 1
	HU = Fn7533(m, kA, kz, c1, kB)
	a = m.M
	b = m.StepsLeft
	HV = m.G1
	if HV == 1 {
		c2 = kz
		c3 = cJ
		c4 = kA
		c5 = cl
		c6 = kB
		c7 = ba
		c8 = h0
		c9 = c1
		da = dt
		db = cm
		dc = c0
		dd = 3
		goto b
	}
	oW = HU
	goto hC
hD:
	vC = cm
	goto hE
hG:
	if c0 != 0 {
		vP = oX
		o5 = cJ
		vQ = oY
		vR = cl
		vS = oZ
		vT = ba
		vU = h0
		vV = c1
		vW = dt
		vX = o0
		vY = c0
		goto hW
	}
	HY = *(*int32)(unsafe.Add(a, uint32(cZ)))
	vD = HY
	goto hH
hJ:
	if kC != 0 {
		kF = kC
		fl = cl
		goto aa
	}
	vE = *(*int32)(unsafe.Add(a, uint32(oG)))
	vF = base.B2i32(0 <= vE)
	if 0 <= vE {
		kF = vF
		fl = cl
		goto aa
	}
	kD = vF
	goto hK
hL:
	o1 = 0
	H1 = m.G1
	if H1 == 2 {
		goto iF
	}
	vH = o1
	vI = o1
iG:
	H8 = m.G1
	if H8 == 2 {
		goto iH
	}
	vJ = o1
iI:
	If = m.G1
	if If == 0 {
		goto iJ
	}
	o3 = vH
	o4 = vI
iK:
	Ih = m.G1
	vL = 0
	if base.B2i32(Ih == vL)|base.B2i32(vJ == vL) != 0 {
		goto iL
	}
iM:
	Ij = m.G1
	if Ij == 0 {
		goto iN
	}
ag:
	It = m.G1
	if It == 1 {
		c2 = kD
		c3 = fc
		c4 = fd
		c5 = cl
		c6 = fe
		c7 = ff
		c8 = fg
		c9 = fh
		da = fi
		db = fj
		dc = fk
		dd = 4
		goto b
	}
	goto hM
iF:
	H2 = m.G2
	H3 = m.G2
	H4 = *(*int32)(unsafe.Add(a, uint32(H3)))
	*(*int32)(unsafe.Add(a, uint32(H2))) = H4 - 8
	H5 = m.G2
	vG = *(*int32)(unsafe.Add(a, uint32(H5)))
	H6 = *(*int32)(unsafe.Add(a, uint32(vG)))
	H7 = *(*int32)(unsafe.Add(a, uint32(vG)+4))
	vH = H7
	vI = H6
	goto iG
iO:
	Ik = m.G2
	Il = *(*int32)(unsafe.Add(a, uint32(Ik)))
	*(*int32)(unsafe.Add(a, uint32(Il))) = 0
	Im = m.G2
	In = m.G2
	Io = *(*int32)(unsafe.Add(a, uint32(In)))
	*(*int32)(unsafe.Add(a, uint32(Im))) = Io + 4
	Ip = m.G2
	vM = *(*int32)(unsafe.Add(a, uint32(Ip)))
	*(*int32)(unsafe.Add(a, uint32(vM))) = o4
	*(*int32)(unsafe.Add(a, uint32(vM)+4)) = o3
	Iq = m.G2
	Ir = m.G2
	Is = *(*int32)(unsafe.Add(a, uint32(Ir)))
	*(*int32)(unsafe.Add(a, uint32(Iq))) = Is + 8
	goto ag
iH:
	H9 = m.G2
	Ia = m.G2
	Ib = *(*int32)(unsafe.Add(a, uint32(Ia)))
	*(*int32)(unsafe.Add(a, uint32(H9))) = Ib - 4
	Ic = m.G2
	Id = *(*int32)(unsafe.Add(a, uint32(Ic)))
	Ie = *(*int32)(unsafe.Add(a, uint32(Id)))
	vJ = Ie
	goto iI
iJ:
	Ig = m.G0
	o2 = Ig - 16
	m.G0 = o2
	vK = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(o2)+12)) = vK
	o3 = vK
	o4 = o2
	goto iK
iL:
	m.StepsLeft = b - 1
	Fn8081(m, o3)
	a = m.M
	b = m.StepsLeft
	Ii = m.G1
	if Ii == 1 {
		goto iO
	}
	goto iM
iN:
	m.G0 = o4 + 16
	goto ag
hN:
	Iv = *(*int32)(unsafe.Add(a, _consts[18]))
	kE = Iv
	goto hO
hP:
	m.StepsLeft = b - 1
	Fn3987(m, kE, 17968112, 0)
	a = m.M
	b = m.StepsLeft
	Ix = m.G1
	if Ix == 1 {
		c2 = kD
		c3 = fc
		c4 = fd
		c5 = kE
		c6 = fe
		c7 = ff
		c8 = fg
		c9 = fh
		da = fi
		db = fj
		dc = fk
		dd = 5
		goto b
	}
	goto hQ
hR:
	base.Wasm_trap_unreachable()
	for {
	}
hS:
	m.StepsLeft = b - 1
	IA = Fn5028(m, fl)
	a = m.M
	b = m.StepsLeft
	IB = m.G1
	if IB == 1 {
		c2 = kF
		c3 = fc
		c4 = fd
		c5 = fl
		c6 = fe
		c7 = ff
		c8 = fg
		c9 = fh
		da = fi
		db = fj
		dc = fk
		dd = 6
		goto b
	}
	kG = IA
	goto hT
hU:
	vN = base.B2i32(0 <= kG)
	if 0 <= kG {
		uV = vN
		hQ = fc
		uW = fd
		cl = fl
		oH = fe
		oI = ff
		bk = fg
		cH = fh
		oJ = fi
		cm = fj
		oK = fk
		goto hd
	}
	vO = vN
	goto hV
hX:
	o6 = 2
	if o5 == o6 {
		wo = o6
		goto h9
	}
	vZ = o6
	goto hY
hZ:
	IF = *(*int32)(unsafe.Add(a, uint32(h1+68)))
	h2 = IF
	goto h0
h1:
	v1 = IG
	goto h2
h3:
	IH = m.G1
	if base.B2i32(IH == 0)|base.B2i32(cG == 7) != 0 {
		goto iP
	}
	wb = h2
iQ:
	kK = wb
	goto h4
iP:
	pf = 0
	II = m.G1
	if II == 2 {
		goto iR
	}
	v3 = pf
	v4 = pf
iS:
	IP = m.G1
	if IP == 2 {
		goto iT
	}
	v5 = pf
iU:
	IW = m.G1
	if IW == 0 {
		goto iV
	}
	kH = v4
iW:
	IY = m.G1
	if IY == 0 {
		goto iX
	}
	pi = v3
	kI = kH
iY:
	I1 = m.G1
	v7 = 0
	if base.B2i32(I1 == v7)|base.B2i32(v5 == v7) != 0 {
		goto iZ
	}
	pj = pi
i0:
	I4 = m.G1
	if I4 == 0 {
		goto i1
	}
	v9 = kI
i2:
	kJ = v9
A:
	I7 = m.G1
	if I7 == 0 {
		goto i3
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Jh = m.G1
	if Jh == 1 {
		c2 = h2
		c3 = dX
		c4 = o7
		c5 = h1
		c6 = o8
		c7 = o9
		c8 = pa
		c9 = pb
		da = pc
		db = pd
		dc = pe
		dd = 7
		goto b
	}
	wb = pk
	goto iQ
iR:
	IJ = m.G2
	IK = m.G2
	IL = *(*int32)(unsafe.Add(a, uint32(IK)))
	*(*int32)(unsafe.Add(a, uint32(IJ))) = IL - 8
	IM = m.G2
	v2 = *(*int32)(unsafe.Add(a, uint32(IM)))
	IN = *(*int32)(unsafe.Add(a, uint32(v2)))
	IO = *(*int32)(unsafe.Add(a, uint32(v2)+4))
	v3 = IO
	v4 = IN
	goto iS
i4:
	I8 = m.G2
	I9 = *(*int32)(unsafe.Add(a, uint32(I8)))
	*(*int32)(unsafe.Add(a, uint32(I9))) = 0
	Ja = m.G2
	Jb = m.G2
	Jc = *(*int32)(unsafe.Add(a, uint32(Jb)))
	*(*int32)(unsafe.Add(a, uint32(Ja))) = Jc + 4
	Jd = m.G2
	wa = *(*int32)(unsafe.Add(a, uint32(Jd)))
	*(*int32)(unsafe.Add(a, uint32(wa))) = kI
	*(*int32)(unsafe.Add(a, uint32(wa)+4)) = pi
	Je = m.G2
	Jf = m.G2
	Jg = *(*int32)(unsafe.Add(a, uint32(Jf)))
	*(*int32)(unsafe.Add(a, uint32(Je))) = Jg + 8
	pk = 0
	goto B
iT:
	IQ = m.G2
	IR = m.G2
	IS = *(*int32)(unsafe.Add(a, uint32(IR)))
	*(*int32)(unsafe.Add(a, uint32(IQ))) = IS - 4
	IT = m.G2
	IU = *(*int32)(unsafe.Add(a, uint32(IT)))
	IV = *(*int32)(unsafe.Add(a, uint32(IU)))
	v5 = IV
	goto iU
iV:
	IX = *(*int32)(unsafe.Add(a, _consts[11]))
	kH = IX
	goto iW
iX:
	if kH != 0 {
		kJ = kH
		goto A
	}
	pg = *(*int32)(unsafe.Add(a, _consts[12]))
	if !(0 <= pg) {
		pi = pg
		kI = 0
		goto iY
	}
	v6 = pg & 16777215
	IZ = *(*int32)(unsafe.Add(a, _consts[13]))
	if v6 < IZ {
		goto i5
	}
	ph = 0
i6:
	*(*int32)(unsafe.Add(a, _consts[11])) = ph
	pk = ph
	goto B
i5:
	I0 = *(*int32)(unsafe.Add(a, uint32(v6<<4)+uint32(_consts[14])))
	ph = I0
	goto i6
iZ:
	m.StepsLeft = b - 1
	I2 = Fn3608(m)
	a = m.M
	b = m.StepsLeft
	I3 = m.G1
	if I3 == 1 {
		goto i4
	}
	pj = I2
	goto i0
i1:
	if pj < 0 {
		kJ = kI
		goto A
	}
	v8 = pj & 16777215
	I5 = *(*int32)(unsafe.Add(a, _consts[13]))
	if I5 <= v8 {
		kJ = 0
		goto A
	}
	I6 = *(*int32)(unsafe.Add(a, uint32(v8<<4)+uint32(_consts[14])))
	v9 = I6
	goto i2
i3:
	pk = kJ
	goto B
h5:
	Jj = m.G1
	if Jj == 2 {
		goto i7
	}
	h3 = dX
	h4 = kK
i8:
	Jq = m.G1
	if Jq == 2 {
		goto i9
	}
	pl = 0
ja:
	Jx = m.G1
	if h4 != 0 {
		goto jb
	}
	wd = 1
jc:
	if wd != 0 {
		goto jd
	}
	pm = h3
je:
	JC = m.G1
	if JC == 0 {
		goto jf
	}
	pn = h4
jg:
	JE = m.G1
	if base.B2i32(JE == 0)|base.B2i32(pl == 1) != 0 {
		goto jh
	}
ji:
	JH = m.G1
	if JH == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	JR = m.G1
	if JR == 1 {
		c2 = kK
		c3 = dX
		c4 = o7
		c5 = h1
		c6 = o8
		c7 = o9
		c8 = pa
		c9 = pb
		da = pc
		db = pd
		dc = pe
		dd = 8
		goto b
	}
	goto h6
i7:
	Jk = m.G2
	Jl = m.G2
	Jm = *(*int32)(unsafe.Add(a, uint32(Jl)))
	*(*int32)(unsafe.Add(a, uint32(Jk))) = Jm - 8
	Jn = m.G2
	wc = *(*int32)(unsafe.Add(a, uint32(Jn)))
	Jo = *(*int32)(unsafe.Add(a, uint32(wc)))
	Jp = *(*int32)(unsafe.Add(a, uint32(wc)+4))
	h3 = Jo
	h4 = Jp
	goto i8
ah:
	JI = m.G2
	JJ = *(*int32)(unsafe.Add(a, uint32(JI)))
	*(*int32)(unsafe.Add(a, uint32(JJ))) = wk
	JK = m.G2
	JL = m.G2
	JM = *(*int32)(unsafe.Add(a, uint32(JL)))
	*(*int32)(unsafe.Add(a, uint32(JK))) = JM + 4
	JN = m.G2
	wl = *(*int32)(unsafe.Add(a, uint32(JN)))
	*(*int32)(unsafe.Add(a, uint32(wl))) = wi
	*(*int32)(unsafe.Add(a, uint32(wl)+4)) = wj
	JO = m.G2
	JP = m.G2
	JQ = *(*int32)(unsafe.Add(a, uint32(JP)))
	*(*int32)(unsafe.Add(a, uint32(JO))) = JQ + 8
	goto C
i9:
	Jr = m.G2
	Js = m.G2
	Jt = *(*int32)(unsafe.Add(a, uint32(Js)))
	*(*int32)(unsafe.Add(a, uint32(Jr))) = Jt - 4
	Ju = m.G2
	Jv = *(*int32)(unsafe.Add(a, uint32(Ju)))
	Jw = *(*int32)(unsafe.Add(a, uint32(Jv)))
	pl = Jw
	goto ja
jb:
	wd = Jx
	goto jc
jd:
	Jy = m.G1
	we = 0
	if base.B2i32(Jy == we)|base.B2i32(pl == we) != 0 {
		goto jj
	}
	wg = h3
jk:
	JB = m.G1
	if JB == 0 {
		goto C
	}
	pm = wg
	goto je
jj:
	wf = 0
	m.StepsLeft = b - 1
	Jz = Fn3591(m, h3, wf)
	a = m.M
	b = m.StepsLeft
	JA = m.G1
	if JA == 1 {
		wi = h3
		wj = h4
		wk = wf
		goto ah
	}
	wg = Jz
	goto jk
jf:
	JD = *(*int32)(unsafe.Add(a, uint32(h4+68)))
	pn = JD & 16777215
	goto jg
jh:
	m.StepsLeft = b - 1
	JF = Fn3591(m, pm, pn)
	a = m.M
	b = m.StepsLeft
	wh = 1
	JG = m.G1
	if JG == wh {
		wi = pm
		wj = pn
		wk = wh
		goto ah
	}
	goto ji
h7:
	wn = kK
	goto h8
ia:
	m.G0 = e8 + 16
	wp = wo
	goto ab
bn:
	wq = aa + 68
	J9 = *(*int32)(unsafe.Add(a, uint32(wq)))
	pp = wq
	h5 = J9
	goto bo
bp:
	wr = Ka
	goto bq
br:
	Kb = m.G1
	if base.B2i32(Kb == 0)|base.B2i32(a4 == 6) != 0 {
		goto jl
	}
	wB = h5
jm:
	aA = wB
	goto bs
jl:
	pq = 0
	Kc = m.G1
	if Kc == 2 {
		goto jn
	}
	wt = pq
	wu = pq
jo:
	Kj = m.G1
	if Kj == 2 {
		goto jp
	}
	wv = pq
jq:
	Kq = m.G1
	if Kq == 0 {
		goto jr
	}
	kL = wu
js:
	Ks = m.G1
	if Ks == 0 {
		goto jt
	}
	pt = wt
	kM = kL
ju:
	Kv = m.G1
	wx = 0
	if base.B2i32(Kv == wx)|base.B2i32(wv == wx) != 0 {
		goto jv
	}
	pu = pt
jw:
	Ky = m.G1
	if Ky == 0 {
		goto jx
	}
	wz = kM
jy:
	kN = wz
D:
	KB = m.G1
	if KB == 0 {
		goto jz
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	KL = m.G1
	if KL == 1 {
		c = bO
		d = ay
		e = az
		f = aa
		g = pp
		h = aJ
		i = a9
		j = aI
		k = aB
		l = h5
		n = aM
		o = ax
		p = cT
		q = cU
		r = cV
		s = aN
		t = aO
		u = cW
		v = cX
		w = aP
		x = aQ
		y = aR
		z = aS
		A = aT
		B = cY
		C = aU
		D = aV
		E = aW
		F = aX
		G = aY
		H = aZ
		I = a0
		J = a1
		K = a2
		L = a3
		N = 6
		goto a
	}
	wB = pv
	goto jm
jn:
	Kd = m.G2
	Ke = m.G2
	Kf = *(*int32)(unsafe.Add(a, uint32(Ke)))
	*(*int32)(unsafe.Add(a, uint32(Kd))) = Kf - 8
	Kg = m.G2
	ws = *(*int32)(unsafe.Add(a, uint32(Kg)))
	Kh = *(*int32)(unsafe.Add(a, uint32(ws)))
	Ki = *(*int32)(unsafe.Add(a, uint32(ws)+4))
	wt = Ki
	wu = Kh
	goto jo
jA:
	KC = m.G2
	KD = *(*int32)(unsafe.Add(a, uint32(KC)))
	*(*int32)(unsafe.Add(a, uint32(KD))) = 0
	KE = m.G2
	KF = m.G2
	KG = *(*int32)(unsafe.Add(a, uint32(KF)))
	*(*int32)(unsafe.Add(a, uint32(KE))) = KG + 4
	KH = m.G2
	wA = *(*int32)(unsafe.Add(a, uint32(KH)))
	*(*int32)(unsafe.Add(a, uint32(wA))) = kM
	*(*int32)(unsafe.Add(a, uint32(wA)+4)) = pt
	KI = m.G2
	KJ = m.G2
	KK = *(*int32)(unsafe.Add(a, uint32(KJ)))
	*(*int32)(unsafe.Add(a, uint32(KI))) = KK + 8
	pv = 0
	goto E
jp:
	Kk = m.G2
	Kl = m.G2
	Km = *(*int32)(unsafe.Add(a, uint32(Kl)))
	*(*int32)(unsafe.Add(a, uint32(Kk))) = Km - 4
	Kn = m.G2
	Ko = *(*int32)(unsafe.Add(a, uint32(Kn)))
	Kp = *(*int32)(unsafe.Add(a, uint32(Ko)))
	wv = Kp
	goto jq
jr:
	Kr = *(*int32)(unsafe.Add(a, _consts[11]))
	kL = Kr
	goto js
jt:
	if kL != 0 {
		kN = kL
		goto D
	}
	pr = *(*int32)(unsafe.Add(a, _consts[12]))
	if !(0 <= pr) {
		pt = pr
		kM = 0
		goto ju
	}
	ww = pr & 16777215
	Kt = *(*int32)(unsafe.Add(a, _consts[13]))
	if ww < Kt {
		goto jB
	}
	ps = 0
jC:
	*(*int32)(unsafe.Add(a, _consts[11])) = ps
	pv = ps
	goto E
jB:
	Ku = *(*int32)(unsafe.Add(a, uint32(ww<<4)+uint32(_consts[14])))
	ps = Ku
	goto jC
jv:
	m.StepsLeft = b - 1
	Kw = Fn3608(m)
	a = m.M
	b = m.StepsLeft
	Kx = m.G1
	if Kx == 1 {
		goto jA
	}
	pu = Kw
	goto jw
jx:
	if pu < 0 {
		kN = kM
		goto D
	}
	wy = pu & 16777215
	Kz = *(*int32)(unsafe.Add(a, _consts[13]))
	if Kz <= wy {
		kN = 0
		goto D
	}
	KA = *(*int32)(unsafe.Add(a, uint32(wy<<4)+uint32(_consts[14])))
	wz = KA
	goto jy
jz:
	pv = kN
	goto E
bt:
	pw = 0
	wC = 2
	kO = base.B2i32(bO == wC)
	du = pw
	b0 = -1
	px = pw
	h6 = pw
	cp = wC
	cq = az
	goto bu
bv:
	if kO != 0 {
		xv = bO
		xw = kO
		xx = aJ
		xy = aI
		xz = aB
		xA = du
		xB = b0
		p9 = px
		qa = h6
		k5 = cp
		xC = cq
		goto b5
	}
	wD = bO + 12
	KO = *(*int32)(unsafe.Add(a, uint32(wD)))
	fm = wD
	bP = KO
	goto bw
bx:
	wE = KP
	goto by
bz:
	KQ = m.G1
	if base.B2i32(KQ == 0)|base.B2i32(a4 == 7) != 0 {
		goto jD
	}
jE:
	KS = m.G1
	if KS == 0 {
		goto jF
	}
	py = bO
	h7 = h6
jG:
	KV = m.G1
	if base.B2i32(KV == 0)|base.B2i32(a4 == 8) != 0 {
		goto jH
	}
	kT = py
jI:
	Lt = m.G1
	if base.B2i32(Lt == 0)|base.B2i32(a4 == 9) != 0 {
		goto jJ
	}
	cr = kT
jK:
	LX = m.G1
	if LX != 0 {
		goto jL
	}
	kV = base.B2i32(cr == 0)
jM:
	LY = m.G1
	if LY == 0 {
		goto jN
	}
	pI = kV
jO:
	L0 = m.G1
	if base.B2i32(L0 == 0)|base.B2i32(a4 == 10) != 0 {
		goto jP
	}
jQ:
	kW = pI
F:
	L6 = m.G1
	if L6 == 0 {
		goto jR
	}
	dZ = cr
	wX = kW
	fn = h7
	goto bA
jD:
	m.StepsLeft = b - 1
	Fn5039(m, aa)
	a = m.M
	b = m.StepsLeft
	KR = m.G1
	if KR == 1 {
		c = bO
		d = ay
		e = az
		f = aa
		g = fm
		h = aJ
		i = a9
		j = aI
		k = aB
		l = aA
		n = aM
		o = ax
		p = du
		q = b0
		r = bP
		s = aN
		t = aO
		u = h6
		v = cp
		w = aP
		x = aQ
		y = aR
		z = aS
		A = aT
		B = cq
		C = aU
		D = aV
		E = aW
		F = aX
		G = aY
		H = aZ
		I = a0
		J = a1
		K = a2
		L = a3
		N = 7
		goto a
	}
	goto jE
jF:
	kP = 1
	wF = *(*int32)(unsafe.Add(a, uint32(aA+12)))
	KT = base.B2i32(wF != kP)
	if wF != kP {
		wH = KT
		goto ai
	}
	KU = int32(*(*uint8)(unsafe.Add(a, uint32(aA+71))))
	wG = KU & 1
	if wG != 0 {
		wH = wG
		goto ai
	}
	fq = 0
	d1 = 10
	pR = aJ
	fr = aI
	fs = aB
	ft = 17012729
	d2 = 2
	fu = kP
	goto O
ai:
	py = wH
	h7 = kP
	goto jG
jH:
	wI = 2
	pz = 0
	KW = m.G1
	if KW == wI {
		goto jS
	}
	kR = 17012729
	pA = wI
	wJ = pz
	wK = pz
jT:
	K5 = m.G1
	if K5 == 2 {
		goto jU
	}
	wL = pz
jV:
	Lc = m.G1
	if Lc == 0 {
		goto jW
	}
	pB = wJ
	pC = wK
jX:
	Lf = m.G1
	wM = 0
	if base.B2i32(Lf == wM)|base.B2i32(wL == wM) != 0 {
		goto jY
	}
	wN = kR
jZ:
	Li = m.G1
	if Li == 0 {
		goto j0
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	Ls = m.G1
	if Ls == 1 {
		c = py
		d = ay
		e = az
		f = aa
		g = fm
		h = aJ
		i = a9
		j = aI
		k = aB
		l = aA
		n = aM
		o = ax
		p = du
		q = b0
		r = bP
		s = aN
		t = aO
		u = h7
		v = cp
		w = aP
		x = aQ
		y = aR
		z = aS
		A = aT
		B = cq
		C = aU
		D = aV
		E = aW
		F = aX
		G = aY
		H = aZ
		I = a0
		J = a1
		K = a2
		L = a3
		N = 8
		goto a
	}
	kT = wO
	goto jI
jS:
	KX = m.G2
	KY = m.G2
	KZ = *(*int32)(unsafe.Add(a, uint32(KY)))
	*(*int32)(unsafe.Add(a, uint32(KX))) = KZ - 16
	K0 = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(K0)))
	K1 = *(*int32)(unsafe.Add(a, uint32(kQ)))
	K2 = *(*int32)(unsafe.Add(a, uint32(kQ)+4))
	K3 = *(*int32)(unsafe.Add(a, uint32(kQ)+8))
	K4 = *(*int32)(unsafe.Add(a, uint32(kQ)+12))
	kR = K1
	pA = K2
	wJ = K4
	wK = K3
	goto jT
j1:
	Lj = m.G2
	Lk = *(*int32)(unsafe.Add(a, uint32(Lj)))
	*(*int32)(unsafe.Add(a, uint32(Lk))) = 0
	Ll = m.G2
	Lm = m.G2
	Ln = *(*int32)(unsafe.Add(a, uint32(Lm)))
	*(*int32)(unsafe.Add(a, uint32(Ll))) = Ln + 4
	Lo = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(Lo)))
	*(*int32)(unsafe.Add(a, uint32(kS))) = kR
	*(*int32)(unsafe.Add(a, uint32(kS)+4)) = pA
	*(*int32)(unsafe.Add(a, uint32(kS)+8)) = pC
	*(*int32)(unsafe.Add(a, uint32(kS)+12)) = pB
	Lp = m.G2
	Lq = m.G2
	Lr = *(*int32)(unsafe.Add(a, uint32(Lq)))
	*(*int32)(unsafe.Add(a, uint32(Lp))) = Lr + 16
	wO = 0
	goto aj
jU:
	K6 = m.G2
	K7 = m.G2
	K8 = *(*int32)(unsafe.Add(a, uint32(K7)))
	*(*int32)(unsafe.Add(a, uint32(K6))) = K8 - 4
	K9 = m.G2
	La = *(*int32)(unsafe.Add(a, uint32(K9)))
	Lb = *(*int32)(unsafe.Add(a, uint32(La)))
	wL = Lb
	goto jV
jW:
	Ld = *(*int32)(unsafe.Add(a, _consts[19]))
	Le = *(*int32)(unsafe.Add(a, _consts[3]))
	pB = Le
	pC = Ld
	goto jX
jY:
	m.StepsLeft = b - 1
	Lg = Fn7521(m, pB, kR, pA, pC)
	a = m.M
	b = m.StepsLeft
	Lh = m.G1
	if Lh == 1 {
		goto j1
	}
	wN = Lg
	goto jZ
j0:
	wO = wN
	goto aj
jJ:
	wP = 0
	Lu = m.G1
	if Lu == 2 {
		goto j2
	}
	kU = kT
	pE = wP
	pF = aA
j3:
	LC = m.G1
	LD = m.G1
	if LD == 2 {
		goto j4
	}
	wQ = wP
j5:
	if base.B2i32(LC == 0)|base.B2i32(wQ == 0) != 0 {
		goto j6
	}
	wS = kU
j7:
	LM = m.G1
	if LM == 0 {
		goto j8
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	LW = m.G1
	if LW == 1 {
		c = kT
		d = ay
		e = az
		f = aa
		g = fm
		h = aJ
		i = a9
		j = aI
		k = aB
		l = aA
		n = aM
		o = ax
		p = du
		q = b0
		r = bP
		s = aN
		t = aO
		u = h7
		v = cp
		w = aP
		x = aQ
		y = aR
		z = aS
		A = aT
		B = cq
		C = aU
		D = aV
		E = aW
		F = aX
		G = aY
		H = aZ
		I = a0
		J = a1
		K = a2
		L = a3
		N = 9
		goto a
	}
	cr = wT
	goto jK
j2:
	Lv = m.G2
	Lw = m.G2
	Lx = *(*int32)(unsafe.Add(a, uint32(Lw)))
	*(*int32)(unsafe.Add(a, uint32(Lv))) = Lx - 12
	Ly = m.G2
	pD = *(*int32)(unsafe.Add(a, uint32(Ly)))
	Lz = *(*int32)(unsafe.Add(a, uint32(pD)))
	LA = *(*int32)(unsafe.Add(a, uint32(pD)+4))
	LB = *(*int32)(unsafe.Add(a, uint32(pD)+8))
	kU = Lz
	pE = LA
	pF = LB
	goto j3
j9:
	LN = m.G2
	LO = *(*int32)(unsafe.Add(a, uint32(LN)))
	*(*int32)(unsafe.Add(a, uint32(LO))) = wR
	LP = m.G2
	LQ = m.G2
	LR = *(*int32)(unsafe.Add(a, uint32(LQ)))
	*(*int32)(unsafe.Add(a, uint32(LP))) = LR + 4
	LS = m.G2
	pG = *(*int32)(unsafe.Add(a, uint32(LS)))
	*(*int32)(unsafe.Add(a, uint32(pG))) = kU
	*(*int32)(unsafe.Add(a, uint32(pG)+4)) = pE
	*(*int32)(unsafe.Add(a, uint32(pG)+8)) = pF
	LT = m.G2
	LU = m.G2
	LV = *(*int32)(unsafe.Add(a, uint32(LU)))
	*(*int32)(unsafe.Add(a, uint32(LT))) = LV + 12
	wT = 0
	goto ak
j4:
	LE = m.G2
	LF = m.G2
	LG = *(*int32)(unsafe.Add(a, uint32(LF)))
	*(*int32)(unsafe.Add(a, uint32(LE))) = LG - 4
	LH = m.G2
	LI = *(*int32)(unsafe.Add(a, uint32(LH)))
	LJ = *(*int32)(unsafe.Add(a, uint32(LI)))
	wQ = LJ
	goto j5
j6:
	wR = 0
	m.StepsLeft = b - 1
	LK = Fn7550(m, kU, pE, pF, wR, 2)
	a = m.M
	b = m.StepsLeft
	LL = m.G1
	if LL == 1 {
		goto j9
	}
	wS = LK
	goto j7
j8:
	wT = wS
	goto ak
jL:
	kV = fm
	goto jM
jN:
	if kV != 0 {
		kW = kV
		goto F
	}
	wU = cr & 3
	if wU != 0 {
		kW = wU
		goto F
	}
	LZ = int32(*(*uint8)(unsafe.Add(a, uint32(cr)+1)))
	pH = LZ & 8
	if pH != 0 {
		kW = pH
		goto F
	}
	pI = pH
	goto jO
jP:
	m.StepsLeft = b - 1
	Fn8425(m, cr)
	a = m.M
	b = m.StepsLeft
	L2 = m.G1
	if L2 == 1 {
		c = cr
		d = ay
		e = az
		f = aa
		g = pI
		h = aJ
		i = a9
		j = aI
		k = aB
		l = aA
		n = aM
		o = ax
		p = du
		q = b0
		r = bP
		s = aN
		t = aO
		u = h7
		v = cp
		w = aP
		x = aQ
		y = aR
		z = aS
		A = aT
		B = cq
		C = aU
		D = aV
		E = aW
		F = aX
		G = aY
		H = aZ
		I = a0
		J = a1
		K = a2
		L = a3
		N = 10
		goto a
	}
	goto jQ
jR:
	wV = cr + 16
	L9 = int32(*(*uint8)(unsafe.Add(a, uint32(cr)+1)))
	if L9&32 != 0 {
		goto ka
	}
	wW = wV
kb:
	Mb = *(*int32)(unsafe.Add(a, uint32(cr+12)))
	fq = cr
	d1 = 10
	pR = aJ
	fr = aI
	fs = aB
	ft = wW
	d2 = Mb
	fu = 1
	goto O
ka:
	Ma = *(*int32)(unsafe.Add(a, uint32(wV)))
	wW = Ma
	goto kb
bB:
	Md = *(*int32)(unsafe.Add(a, uint32(aA+12)))
	kX = base.B2i32(Md != 1)
	goto bC
bD:
	wY = dZ + 16
	Mf = int32(*(*uint8)(unsafe.Add(a, uint32(dZ)+1)))
	if Mf&32 != 0 {
		goto kc
	}
	pJ = wY
kd:
	Mh = int32(*(*uint8)(unsafe.Add(a, uint32(pJ+bP-1))))
	xa = dZ
	xb = Mh
	xc = aJ
	xd = aI
	xe = aB
	xf = pJ
	goto bQ
kc:
	Mg = *(*int32)(unsafe.Add(a, uint32(wY)))
	pJ = Mg
	goto kd
bE:
	wZ = 0
	Mj = m.G1
	if Mj == 2 {
		goto ke
	}
	kY = dZ
	pL = wZ
	pM = aA
kf:
	Mr = m.G1
	Ms = m.G1
	if Ms == 2 {
		goto kg
	}
	w0 = wZ
kh:
	if base.B2i32(Mr == 0)|base.B2i32(w0 == 0) != 0 {
		goto ki
	}
	w2 = kY
kj:
	MB = m.G1
	if MB == 0 {
		goto kk
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	ML = m.G1
	if ML == 1 {
		c = dZ
		d = ay
		e = az
		f = aa
		g = kX
		h = aJ
		i = a9
		j = aI
		k = aB
		l = aA
		n = aM
		o = ax
		p = du
		q = b0
		r = bP
		s = aN
		t = aO
		u = fn
		v = cp
		w = aP
		x = aQ
		y = aR
		z = aS
		A = aT
		B = cq
		C = aU
		D = aV
		E = aW
		F = aX
		G = aY
		H = aZ
		I = a0
		J = a1
		K = a2
		L = a3
		N = 11
		goto a
	}
	d0 = w3
	goto bF
ke:
	Mk = m.G2
	Ml = m.G2
	Mm = *(*int32)(unsafe.Add(a, uint32(Ml)))
	*(*int32)(unsafe.Add(a, uint32(Mk))) = Mm - 12
	Mn = m.G2
	pK = *(*int32)(unsafe.Add(a, uint32(Mn)))
	Mo = *(*int32)(unsafe.Add(a, uint32(pK)))
	Mp = *(*int32)(unsafe.Add(a, uint32(pK)+4))
	Mq = *(*int32)(unsafe.Add(a, uint32(pK)+8))
	kY = Mo
	pL = Mp
	pM = Mq
	goto kf
kl:
	MC = m.G2
	MD = *(*int32)(unsafe.Add(a, uint32(MC)))
	*(*int32)(unsafe.Add(a, uint32(MD))) = w1
	ME = m.G2
	MF = m.G2
	MG = *(*int32)(unsafe.Add(a, uint32(MF)))
	*(*int32)(unsafe.Add(a, uint32(ME))) = MG + 4
	MH = m.G2
	pN = *(*int32)(unsafe.Add(a, uint32(MH)))
	*(*int32)(unsafe.Add(a, uint32(pN))) = kY
	*(*int32)(unsafe.Add(a, uint32(pN)+4)) = pL
	*(*int32)(unsafe.Add(a, uint32(pN)+8)) = pM
	MI = m.G2
	MJ = m.G2
	MK = *(*int32)(unsafe.Add(a, uint32(MJ)))
	*(*int32)(unsafe.Add(a, uint32(MI))) = MK + 12
	w3 = 0
	goto al
kg:
	Mt = m.G2
	Mu = m.G2
	Mv = *(*int32)(unsafe.Add(a, uint32(Mu)))
	*(*int32)(unsafe.Add(a, uint32(Mt))) = Mv - 4
	Mw = m.G2
	Mx = *(*int32)(unsafe.Add(a, uint32(Mw)))
	My = *(*int32)(unsafe.Add(a, uint32(Mx)))
	w0 = My
	goto kh
ki:
	w1 = 0
	m.StepsLeft = b - 1
	Mz = Fn7550(m, kY, pL, pM, w1, 2)
	a = m.M
	b = m.StepsLeft
	MA = m.G1
	if MA == 1 {
		goto kl
	}
	w2 = Mz
	goto kj
kk:
	w3 = w2
	goto al
bG:
	w4 = d0 + 16
	MN = int32(*(*uint8)(unsafe.Add(a, uint32(d0)+1)))
	w5 = 0
	w6 = base.B2i32(MN&32 == w5)
	if w6 == w5 {
		goto km
	}
	pO = w4
kn:
	pP = w6
	cK = pO + bP
	fo = pO
	goto bH
km:
	MO = *(*int32)(unsafe.Add(a, uint32(w4)))
	pO = MO
	goto kn
bI:
	m.StepsLeft = b - 1
	MQ = Fn7099(m, aA, fo, cK, cK)
	a = m.M
	b = m.StepsLeft
	MR = m.G1
	if MR == 1 {
		c = d0
		d = ay
		e = az
		f = aa
		g = pP
		h = aJ
		i = a9
		j = cK
		k = aB
		l = aA
		n = aM
		o = ax
		p = fo
		q = b0
		r = bP
		s = aN
		t = aO
		u = fn
		v = cp
		w = aP
		x = aQ
		y = aR
		z = aS
		A = aT
		B = cq
		C = aU
		D = aV
		E = aW
		F = aX
		G = aY
		H = aZ
		I = a0
		J = a1
		K = a2
		L = a3
		N = 12
		goto a
	}
	fp = MQ
	goto bJ
bK:
	kZ = pP
	goto bL
bM:
	m.StepsLeft = b - 1
	MU = Fn3605(m, fp, cK, kZ, aA)
	a = m.M
	b = m.StepsLeft
	MV = m.G1
	if MV == 1 {
		c = d0
		d = ay
		e = az
		f = aa
		g = kZ
		h = fp
		i = a9
		j = cK
		k = aB
		l = aA
		n = aM
		o = ax
		p = fo
		q = b0
		r = bP
		s = aN
		t = aO
		u = fn
		v = cp
		w = aP
		x = aQ
		y = aR
		z = aS
		A = aT
		B = cq
		C = aU
		D = aV
		E = aW
		F = aX
		G = aY
		H = aZ
		I = a0
		J = a1
		K = a2
		L = a3
		N = 13
		goto a
	}
	pQ = MU
	goto bN
bO:
	k0 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	w7 = base.B2i32(cK != k0+fp)
	if cK != k0+fp {
		xj = d0
		pS = pQ
		pT = w7
		pU = cK
		pV = k0
		pW = fo
		pX = bP
		pY = fn
		goto bU
	}
	w8 = w7
	w9 = k0
	goto bP
bR:
	xg = fn
	goto bS
bT:
	k1 = 0
	MZ = base.B2i32(az == k1)
	if az == k1 {
		pZ = fq
		k4 = d1
		p0 = MZ
		p1 = fr
		p2 = fs
		p3 = ft
		p4 = b0
		p5 = d2
		p6 = fu
		p7 = k1
		goto P
	}
	k2 = 10
	xh = base.B2i32(d1 != k2)
	if d1 != k2 {
		pZ = fq
		k4 = d1
		p0 = xh
		p1 = fr
		p2 = fs
		p3 = ft
		p4 = k2
		p5 = d2
		p6 = fu
		p7 = k1
		goto P
	}
	xi = *(*int32)(unsafe.Add(a, uint32(aA+12)))
	p8 = fq
	xl = xi
	xm = xh
	xn = fr
	xo = fs
	xp = ft
	xq = k2
	xr = d2
	xs = fu
	xt = base.B2i32(d2 == xi)
	goto b2
bV:
	M1 = *(*int32)(unsafe.Add(a, _consts[20]))
	k3 = M1
	goto bW
bX:
	m.StepsLeft = b - 1
	Fn3987(m, k3, 16823564, 0)
	a = m.M
	b = m.StepsLeft
	M3 = m.G1
	if M3 == 1 {
		c = k3
		d = ay
		e = az
		f = aa
		g = pS
		h = pT
		i = a9
		j = pU
		k = pV
		l = aA
		n = aM
		o = ax
		p = pW
		q = b0
		r = pX
		s = aN
		t = aO
		u = pY
		v = cp
		w = aP
		x = aQ
		y = aR
		z = aS
		A = aT
		B = cq
		C = aU
		D = aV
		E = aW
		F = aX
		G = aY
		H = aZ
		I = a0
		J = a1
		K = a2
		L = a3
		N = 14
		goto a
	}
	goto bY
bZ:
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	xk = p4
	goto b1
b3:
	xu = cp
	goto b4
b6:
	xD = 16
	xE = 0
	xF = base.B2i32(k5 == xE)
	xG = xF
	xH = 2
	xI = aa + 56
	xJ = aa + 52
	xK = aA + 12
	xL = aa + 96
	xM = aa + 92
	xN = aA + 20
	xO = aa + 48
	xP = xD
	xQ = aa + 8
	xR = k5 + xD
	xS = xE - p9
	xT = qa | xF
	xU = aa + 72
	xV = aa + 13
	xW = aA + 28
	xX = aa + 88
	goto b7
b8:
	M9 = *(*int32)(unsafe.Add(a, uint32(fw)))
	qc = M9
	goto b9
ca:
	xY = int32(*(*uint8)(unsafe.Add(a, uint32(fx))))
	xZ = base.B2i32(xY&16 == 0)
	if xY&16 == 0 {
		zk = xZ
		aG = h8
		ab = h9
		U = fv
		zl = ia
		fJ = ib
		ac = ic
		d7 = id
		d8 = ie
		d9 = ig
		R = ih
		ea = ii
		P = ij
		ad = ik
		O = il
		ae = im
		S = in
		T = io
		af = ip
		ag = iq
		V = ir
		ah = is
		ai = it
		eb = iu
		W = iv
		aj = iw
		X = ix
		ak = iy
		Y = iz
		al = iA
		am = iB
		an = iC
		ao = fw
		ap = fx
		Z = iD
		aq = iE
		goto da
	}
	qd = xZ
	goto cb
cc:
	m.StepsLeft = b - 1
	Fn5040(m, fv, 0)
	a = m.M
	b = m.StepsLeft
	Nc = m.G1
	if Nc == 1 {
		c = qd
		d = h8
		e = h9
		f = fv
		g = ia
		h = ib
		i = id
		j = ie
		k = ig
		l = ih
		n = ii
		o = ij
		p = ik
		q = il
		r = im
		s = in
		t = io
		u = ip
		v = iq
		w = ir
		x = is
		y = it
		z = iu
		A = iv
		B = iw
		C = ix
		D = iy
		E = iz
		F = iA
		G = iB
		H = iC
		I = fw
		J = fx
		K = iD
		L = iE
		N = 15
		goto a
	}
	goto cd
cf:
	x2 = *(*int32)(unsafe.Add(a, uint32(aE)))
	fy = x2
	k6 = base.B2i32(x2 == 0)
	goto cg
ch:
	if k6 != 0 {
		lv = fy
		fF = bd
		lw = k6
		dx = qe
		dy = bp
		dz = qf
		dA = d3
		dB = qg
		goto S
	}
	if bd < fy {
		goto ko
	}
	x3 = fy
kp:
	Nf = base.B2i32(0 < bd)
	if 0 < bd {
		goto kq
	}
	x4 = fy
kr:
	x5 = *(*int32)(unsafe.Add(a, uint32(aF)))
	Ng = *(*int32)(unsafe.Add(a, uint32(bf)))
	k7 = base.B2i32(aw < 0)
	qh = x5
	iF = Nf
	av = x4
	at = x5 + Ng
	goto ci
ko:
	x3 = bd
	goto kp
kq:
	x4 = x3
	goto kr
cj:
	if k7 != 0 {
		fD = k7
		de = qh
		df = iF
		cN = bp
		dg = d3
		goto h
	}
	Ni = *(*int32)(unsafe.Add(a, uint32(bc)))
	qi = base.B2i32(Ni != 1)
	goto ck
cl:
	if qi == 0 {
		goto ks
	}
	lb = av + at
	Nr = base.B2i32(uint32(lb) <= uint32(at))
	if uint32(lb) <= uint32(at) {
		fD = Nr
		de = lb
		df = iF
		cN = bp
		dg = d3
		goto h
	}
	yp = at
	cL = lb
	goto cm
ks:
	x6 = 0
	if at&3 == x6 {
		goto am
	}
	if av == 0 {
		goto am
	}
	Nk = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if Nk == aw&255 {
		goto kt
	}
	x7 = 1
	iG = av - x7
	x8 = 0
	x9 = base.B2i32(iG != x8)
	iH = at + x7
	if iH&3 == x8 {
		cs = iH
		ct = iG
		dv = x9
		goto d
	}
	if iG == 0 {
		cs = iH
		ct = iG
		dv = x9
		goto d
	}
	Nl = int32(*(*uint8)(unsafe.Add(a, uint32(iH))))
	if Nl == aw&255 {
		fz = iH
		fA = iG
		goto m
	}
	ya = 2
	iI = av - ya
	yb = 0
	yc = base.B2i32(iI != yb)
	iJ = at + ya
	if iJ&3 == yb {
		cs = iJ
		ct = iI
		dv = yc
		goto d
	}
	if iI == 0 {
		cs = iJ
		ct = iI
		dv = yc
		goto d
	}
	Nm = int32(*(*uint8)(unsafe.Add(a, uint32(iJ))))
	if Nm == aw&255 {
		fz = iJ
		fA = iI
		goto m
	}
	qj = 3
	iK = av - qj
	yd = 0
	ye = base.B2i32(iK != yd)
	iL = at + qj
	if iL&qj == yd {
		cs = iL
		ct = iK
		dv = ye
		goto d
	}
	if iK == 0 {
		cs = iL
		ct = iK
		dv = ye
		goto d
	}
	Nn = int32(*(*uint8)(unsafe.Add(a, uint32(iL))))
	if Nn == aw&255 {
		fz = iL
		fA = iK
		goto m
	}
	yf = 4
	yg = av - yf
	cs = at + yf
	ct = yg
	dv = base.B2i32(yg != 0)
d:
	if dv == 0 {
		goto an
	}
	No = int32(*(*uint8)(unsafe.Add(a, uint32(cs))))
	if No == aw&255 {
		qm = cs
		k9 = ct
		goto ao
	}
	if uint32(ct) < 4 {
		qm = cs
		k9 = ct
		goto ao
	}
	k8 = cs
	qk = ct
ku:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Np = *(*int32)(unsafe.Add(a, uint32(k8)))
	yh = Np ^ aw&255*16843009
	yi = -2139062144
	if (16843008-yh|yh)&yi != yi {
		fz = k8
		fA = qk
		goto m
	}
	yj = 4
	yk = k8 + yj
	ql = qk - yj
	if 3 < uint32(ql) {
		k8 = yk
		qk = ql
		goto ku
	}
	qm = yk
	k9 = ql
ao:
	if k9 == 0 {
		goto an
	}
	fz = qm
	fA = k9
m:
	la = fz
	yl = fA
kv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Nq = int32(*(*uint8)(unsafe.Add(a, uint32(la))))
	if aw&255 == Nq {
		goto kw
	}
	ym = 1
	yn = yl - ym
	if yn != 0 {
		la = la + ym
		yl = yn
		goto kv
	}
an:
	fB = 0
kx:
	yo = base.B2i32(fB == 0)
	if fB == 0 {
		fD = fB
		de = yo
		df = iF
		cN = bp
		dg = d3
		goto h
	}
	qq = fB
	lh = yo
	cM = fB + 1
	d4 = d3
	goto R
am:
	cs = at
	ct = av
	dv = base.B2i32(av != x6)
	goto d
kt:
	fz = at
	fA = av
	goto m
kw:
	fB = la
	goto kx
co:
	m.StepsLeft = b - 1
	Nt = Fn3603(m, dw, cL, bb)
	a = m.M
	b = m.StepsLeft
	Nu = m.G1
	if Nu == 1 {
		c = dw
		d = bd
		e = bn
		f = aD
		g = cL
		h = qn
		i = bp
		j = av
		k = qo
		l = bb
		n = at
		o = bq
		p = br
		q = aw
		r = bs
		s = bt
		t = bu
		u = bv
		v = bw
		w = bc
		x = aE
		y = aF
		z = bx
		A = be
		B = by
		C = bz
		D = bA
		E = bB
		F = bC
		G = bD
		H = bE
		I = bF
		J = bG
		K = bH
		L = bf
		N = 16
		goto a
	}
	iM = Nt
	goto cp
cq:
	lc = qo
	goto cr
cs:
	if lc != 0 {
		Nx = *(*int32)(unsafe.Add(a, uint32(be)))
		ld = Nx
		goto ct
	}
	yq = *(*int32)(unsafe.Add(a, uint32(bc)))
	fC = yq + dw
	yv = yq
	lg = lc
	goto cy
cu:
	m.StepsLeft = b - 1
	Nz = m.T0[ld].(func(*base.Module, int32, int32, int32) int32)(m, dw, cL, bb)
	a = m.M
	b = m.StepsLeft
	NA = m.G1
	if NA == 1 {
		c = dw
		d = bd
		e = bn
		f = aD
		g = cL
		h = iM
		i = bp
		j = av
		k = ld
		l = bb
		n = at
		o = bq
		p = br
		q = aw
		r = bs
		s = bt
		t = bu
		u = bv
		v = bw
		w = bc
		x = aE
		y = aF
		z = bx
		A = be
		B = by
		C = bz
		D = bA
		E = bB
		F = bC
		G = bD
		H = bE
		I = bF
		J = bG
		K = bH
		L = bf
		N = 17
		goto a
	}
	le = Nz
	goto cv
cw:
	lf = dw + iM
	yr = base.B2i32(le == aw)
	if le == aw {
		qq = lf
		lh = cL
		cM = lf
		d4 = yr
		goto R
	}
	ys = lf
	yt = lf
	yu = yr
	goto cx
cz:
	yw = base.B2i32(uint32(fC) < uint32(cL))
	if uint32(fC) < uint32(cL) {
		dw = fC
		qn = yw
		qo = lg
		goto cn
	}
	qp = yw
	goto cA
cB:
	NF = base.B2i32(cM == 0)
	if cM == 0 {
		fD = NF
		de = lh
		df = cM
		cN = bp
		dg = d4
		goto h
	}
	yx = cM - at
	yy = base.B2i32(bp != 2)
	if bp != 2 {
		lq = yx
		qB = yy
		qC = cM
		lr = bp
		qD = d4
		goto cL
	}
	iN = yx
	li = yy
	goto cC
cD:
	qr = 0
	NH = m.G1
	if NH == 2 {
		goto ky
	}
	lk = at
	qs = iN
	yz = qr
	yA = qr
kz:
	NQ = m.G1
	if NQ == 2 {
		goto kA
	}
	yB = qr
kB:
	NX = m.G1
	if NX == 0 {
		goto kC
	}
	qt = yz
	qu = yA
kD:
	N0 = m.G1
	yC = 0
	if base.B2i32(N0 == yC)|base.B2i32(yB == yC) != 0 {
		goto kE
	}
	yD = lk
kF:
	N3 = m.G1
	if N3 == 0 {
		goto kG
	}
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	Od = m.G1
	if Od == 1 {
		c = iN
		d = bd
		e = bn
		f = aD
		g = li
		h = cM
		i = bp
		j = av
		k = d4
		l = bb
		n = at
		o = bq
		p = br
		q = aw
		r = bs
		s = bt
		t = bu
		u = bv
		v = bw
		w = bc
		x = aE
		y = aF
		z = bx
		A = be
		B = by
		C = bz
		D = bA
		E = bB
		F = bC
		G = bD
		H = bE
		I = bF
		J = bG
		K = bH
		L = bf
		N = 18
		goto a
	}
	qv = yE
	goto cE
ky:
	NI = m.G2
	NJ = m.G2
	NK = *(*int32)(unsafe.Add(a, uint32(NJ)))
	*(*int32)(unsafe.Add(a, uint32(NI))) = NK - 16
	NL = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(NL)))
	NM = *(*int32)(unsafe.Add(a, uint32(lj)))
	NN = *(*int32)(unsafe.Add(a, uint32(lj)+4))
	NO = *(*int32)(unsafe.Add(a, uint32(lj)+8))
	NP = *(*int32)(unsafe.Add(a, uint32(lj)+12))
	lk = NM
	qs = NN
	yz = NP
	yA = NO
	goto kz
kH:
	N4 = m.G2
	N5 = *(*int32)(unsafe.Add(a, uint32(N4)))
	*(*int32)(unsafe.Add(a, uint32(N5))) = 0
	N6 = m.G2
	N7 = m.G2
	N8 = *(*int32)(unsafe.Add(a, uint32(N7)))
	*(*int32)(unsafe.Add(a, uint32(N6))) = N8 + 4
	N9 = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(N9)))
	*(*int32)(unsafe.Add(a, uint32(ll))) = lk
	*(*int32)(unsafe.Add(a, uint32(ll)+4)) = qs
	*(*int32)(unsafe.Add(a, uint32(ll)+8)) = qu
	*(*int32)(unsafe.Add(a, uint32(ll)+12)) = qt
	Oa = m.G2
	Ob = m.G2
	Oc = *(*int32)(unsafe.Add(a, uint32(Ob)))
	*(*int32)(unsafe.Add(a, uint32(Oa))) = Oc + 16
	yE = 0
	goto ap
kA:
	NR = m.G2
	NS = m.G2
	NT = *(*int32)(unsafe.Add(a, uint32(NS)))
	*(*int32)(unsafe.Add(a, uint32(NR))) = NT - 4
	NU = m.G2
	NV = *(*int32)(unsafe.Add(a, uint32(NU)))
	NW = *(*int32)(unsafe.Add(a, uint32(NV)))
	yB = NW
	goto kB
kC:
	NY = *(*int32)(unsafe.Add(a, _consts[16]))
	NZ = *(*int32)(unsafe.Add(a, _consts[3]))
	qt = NZ
	qu = NY
	goto kD
kE:
	m.StepsLeft = b - 1
	N1 = Fn7521(m, qt, lk, qs, qu)
	a = m.M
	b = m.StepsLeft
	N2 = m.G1
	if N2 == 1 {
		goto kH
	}
	yD = N1
	goto kF
kG:
	yE = yD
	goto ap
cG:
	yF = base.B2i32(cN != 2)
	if cN != 2 {
		qH = yF
		qI = de
		qJ = df
		ls = cN
		qK = dg
		goto cP
	}
	lm = yF
	goto cH
cI:
	qw = 0
	Oh = m.G1
	if Oh == 2 {
		goto kI
	}
	lo = at
	qx = av
	yG = qw
	yH = qw
kJ:
	Oq = m.G1
	if Oq == 2 {
		goto kK
	}
	yI = qw
kL:
	Ox = m.G1
	if Ox == 0 {
		goto kM
	}
	qy = yG
	qz = yH
kN:
	OA = m.G1
	yJ = 0
	if base.B2i32(OA == yJ)|base.B2i32(yI == yJ) != 0 {
		goto kO
	}
	yK = lo
kP:
	OD = m.G1
	if OD == 0 {
		goto kQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	ON = m.G1
	if ON == 1 {
		c = lm
		d = bd
		e = bn
		f = aD
		g = de
		h = df
		i = cN
		j = av
		k = dg
		l = bb
		n = at
		o = bq
		p = br
		q = aw
		r = bs
		s = bt
		t = bu
		u = bv
		v = bw
		w = bc
		x = aE
		y = aF
		z = bx
		A = be
		B = by
		C = bz
		D = bA
		E = bB
		F = bC
		G = bD
		H = bE
		I = bF
		J = bG
		K = bH
		L = bf
		N = 19
		goto a
	}
	qA = yL
	goto cJ
kI:
	Oi = m.G2
	Oj = m.G2
	Ok = *(*int32)(unsafe.Add(a, uint32(Oj)))
	*(*int32)(unsafe.Add(a, uint32(Oi))) = Ok - 16
	Ol = m.G2
	ln = *(*int32)(unsafe.Add(a, uint32(Ol)))
	Om = *(*int32)(unsafe.Add(a, uint32(ln)))
	On = *(*int32)(unsafe.Add(a, uint32(ln)+4))
	Oo = *(*int32)(unsafe.Add(a, uint32(ln)+8))
	Op = *(*int32)(unsafe.Add(a, uint32(ln)+12))
	lo = Om
	qx = On
	yG = Op
	yH = Oo
	goto kJ
kR:
	OE = m.G2
	OF = *(*int32)(unsafe.Add(a, uint32(OE)))
	*(*int32)(unsafe.Add(a, uint32(OF))) = 0
	OG = m.G2
	OH = m.G2
	OI = *(*int32)(unsafe.Add(a, uint32(OH)))
	*(*int32)(unsafe.Add(a, uint32(OG))) = OI + 4
	OJ = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(OJ)))
	*(*int32)(unsafe.Add(a, uint32(lp))) = lo
	*(*int32)(unsafe.Add(a, uint32(lp)+4)) = qx
	*(*int32)(unsafe.Add(a, uint32(lp)+8)) = qz
	*(*int32)(unsafe.Add(a, uint32(lp)+12)) = qy
	OK = m.G2
	OL = m.G2
	OM = *(*int32)(unsafe.Add(a, uint32(OL)))
	*(*int32)(unsafe.Add(a, uint32(OK))) = OM + 16
	yL = 0
	goto aq
kK:
	Or = m.G2
	Os = m.G2
	Ot = *(*int32)(unsafe.Add(a, uint32(Os)))
	*(*int32)(unsafe.Add(a, uint32(Or))) = Ot - 4
	Ou = m.G2
	Ov = *(*int32)(unsafe.Add(a, uint32(Ou)))
	Ow = *(*int32)(unsafe.Add(a, uint32(Ov)))
	yI = Ow
	goto kL
kM:
	Oy = *(*int32)(unsafe.Add(a, _consts[16]))
	Oz = *(*int32)(unsafe.Add(a, _consts[3]))
	qy = Oz
	qz = Oy
	goto kN
kO:
	m.StepsLeft = b - 1
	OB = Fn7521(m, qy, lo, qx, qz)
	a = m.M
	b = m.StepsLeft
	OC = m.G1
	if OC == 1 {
		goto kR
	}
	yK = OB
	goto kP
kQ:
	yL = yK
	goto aq
cM:
	m.StepsLeft = b - 1
	OQ = Fn7559(m, lr, at, lq)
	a = m.M
	b = m.StepsLeft
	OR = m.G1
	if OR == 1 {
		c = lq
		d = bd
		e = bn
		f = aD
		g = qB
		h = qC
		i = lr
		j = av
		k = qD
		l = bb
		n = at
		o = bq
		p = br
		q = aw
		r = bs
		s = bt
		t = bu
		u = bv
		v = bw
		w = bc
		x = aE
		y = aF
		z = bx
		A = be
		B = by
		C = bz
		D = bA
		E = bB
		F = bC
		G = bD
		H = bE
		I = bF
		J = bG
		K = bH
		L = bf
		N = 20
		goto a
	}
	yM = OQ
	goto cN
cO:
	OT = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = OT + fE
	OU = *(*int32)(unsafe.Add(a, uint32(aE)))
	yO = OU - fE
	*(*int32)(unsafe.Add(a, uint32(aE))) = yO
	gF = fE
	gG = bd - fE
	gH = bn
	gI = aD
	gJ = yO
	gK = qE
	gL = bo
	gM = qF
	gN = av
	gO = qG
	gP = bb
	gQ = at
	gR = bq
	gS = br
	ev = aw
	gT = bs
	gU = bt
	gV = bu
	gW = bv
	gX = bw
	gY = bc
	gZ = aE
	g0 = aF
	g1 = bx
	g2 = be
	g3 = by
	g4 = bz
	g5 = bA
	g6 = bB
	g7 = bC
	g8 = bD
	g9 = bE
	ha = bF
	hb = bG
	hc = bH
	hd = bf
	goto i
cQ:
	m.StepsLeft = b - 1
	OW = Fn7559(m, ls, at, av)
	a = m.M
	b = m.StepsLeft
	OX = m.G1
	if OX == 1 {
		c = qH
		d = bd
		e = bn
		f = aD
		g = qI
		h = qJ
		i = ls
		j = av
		k = qK
		l = bb
		n = at
		o = bq
		p = br
		q = aw
		r = bs
		s = bt
		t = bu
		u = bv
		v = bw
		w = bc
		x = aE
		y = aF
		z = bx
		A = be
		B = by
		C = bz
		D = bA
		E = bB
		F = bC
		G = bD
		H = bE
		I = bF
		J = bG
		K = bH
		L = bf
		N = 21
		goto a
	}
	yP = OW
	goto cR
cS:
	OZ = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = av + OZ
	O0 = *(*int32)(unsafe.Add(a, uint32(aE)))
	yR = O0 - av
	*(*int32)(unsafe.Add(a, uint32(aE))) = yR
	lu = bd - av
	if lu != 0 {
		lv = yR
		fF = lu
		lw = iO
		dx = lt
		dy = d5
		dz = av
		dA = iP
		dB = at
		goto S
	}
	O1 = int32(*(*uint8)(unsafe.Add(a, uint32(d5)+1)))
	qL = O1 & 32
	if qL != 0 {
		zf = qL
		qT = lu
		qU = bn
		qV = aD
		qW = iO
		zg = lt
		qX = bo
		lA = d5
		qY = av
		qZ = iP
		q0 = bb
		q1 = at
		q2 = bq
		q3 = br
		q4 = aw
		q5 = bs
		q6 = bt
		q7 = bu
		q8 = bv
		q9 = bw
		ra = bc
		rb = aE
		rc = aF
		rd = bx
		re = be
		rf = by
		rg = bz
		rh = bA
		ri = bB
		rj = bC
		rk = bD
		rl = bE
		rm = bF
		rn = bG
		ro = bH
		rp = bf
		goto c4
	}
	jL = qL
	jM = lu
	f8 = bn
	f9 = aD
	ga = iO
	et = d5 + 16
	gb = bo
	eu = d5
	gc = av
	gd = iP
	ge = bb
	gf = at
	gg = bq
	gh = br
	gi = aw
	gj = bs
	gk = bt
	gl = bu
	gm = bv
	gn = bw
	gp = bc
	gq = aE
	gr = aF
	gs = bx
	gt = be
	gu = by
	gv = bz
	gw = bA
	gx = bB
	gy = bC
	gz = bD
	gA = bE
	gB = bF
	gC = bG
	gD = bH
	gE = bf
	goto p
cT:
	m.StepsLeft = b - 1
	O3 = Fn5029(m, aD, 262144)
	a = m.M
	b = m.StepsLeft
	O4 = m.G1
	if O4 == 1 {
		c = lv
		d = fF
		e = bn
		f = aD
		g = lw
		h = dx
		i = dy
		j = dz
		k = dA
		l = bb
		n = dB
		o = bq
		p = br
		q = aw
		r = bs
		s = bt
		t = bu
		u = bv
		v = bw
		w = bc
		x = aE
		y = aF
		z = bx
		A = be
		B = by
		C = bz
		D = bA
		E = bB
		F = bC
		G = bD
		H = bE
		I = bF
		J = bG
		K = bH
		L = bf
		N = 22
		goto a
	}
	d6 = O3
	goto cU
cV:
	qM = base.B2i32(d6&-5 != 2)
	if d6&-5 != 2 {
		lB = d6
		rq = fF
		rr = bn
		rs = aD
		rt = qM
		ru = dx
		rv = bo
		rw = dy
		rx = dz
		ry = dA
		rz = bb
		rA = dB
		rB = bq
		rC = br
		rD = aw
		rE = bs
		rF = bt
		rG = bu
		rH = bv
		rI = bw
		rJ = bc
		rK = aE
		rL = aF
		rM = bx
		rN = be
		rO = by
		rP = bz
		rQ = bA
		rR = bB
		rS = bC
		rT = bD
		rU = bE
		rV = bF
		rW = bG
		rX = bH
		rY = bf
		goto c6
	}
	yS = base.B2i32(d6 != 2)
	if d6 != 2 {
		x0 = yS
		bd = fF
		x1 = qM
		qe = dx
		bp = dy
		qf = dz
		d3 = dA
		qg = dB
		goto ce
	}
	yT = yS
	yU = qM
	goto cW
cX:
	yV = aD + 84
	yW = *(*int32)(unsafe.Add(a, uint32(yV)))
	lx = yV
	iQ = base.B2i32(yW == 0)
	ly = yW
	goto cY
cZ:
	yX = O7
	goto c0
c1:
	O8 = m.G1
	if base.B2i32(O8 == 0)|base.B2i32(bo == 23) != 0 {
		goto kS
	}
kT:
	PT = m.G1
	if PT == 0 {
		goto kU
	}
kV:
	goto c2
kS:
	fG = 0
	O9 = m.G1
	if O9 == 2 {
		goto kW
	}
	cO = ly
	yY = fG
	qN = fG
	yZ = fG
	y0 = fG
	y1 = fG
kX:
	Pk = m.G1
	if Pk == 2 {
		goto kY
	}
	y2 = fG
kZ:
	Pr = m.G1
	if Pr == 0 {
		goto k0
	}
	qO = yY
	y5 = qN
	qP = y1
k1:
	Pw = m.G1
	if Pw == 0 {
		goto k2
	}
	y6 = qO
	y7 = y5
	lz = y0
k3:
	iR = y6
	qQ = y7
	y8 = yZ
k4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Px = m.G1
	if Px == 0 {
		goto k5
	}
	qR = y8
k6:
	PA = m.G1
	y9 = 0
	if base.B2i32(PA == y9)|base.B2i32(y2 == y9) != 0 {
		goto k7
	}
k8:
	PC = m.G1
	if PC == 0 {
		goto k9
	}
ar:
	PG = m.G1
	if PG == 0 {
		goto la
	}
as:
	PS = m.G1
	if PS == 1 {
		c = lx
		d = iQ
		e = bn
		f = aD
		g = ly
		h = dx
		i = dy
		j = dz
		k = dA
		l = bb
		n = dB
		o = bq
		p = br
		q = aw
		r = bs
		s = bt
		t = bu
		u = bv
		v = bw
		w = bc
		x = aE
		y = aF
		z = bx
		A = be
		B = by
		C = bz
		D = bA
		E = bB
		F = bC
		G = bD
		H = bE
		I = bF
		J = bG
		K = bH
		L = bf
		N = 23
		goto a
	}
	goto kT
kW:
	Pa = m.G2
	Pb = m.G2
	Pc = *(*int32)(unsafe.Add(a, uint32(Pb)))
	*(*int32)(unsafe.Add(a, uint32(Pa))) = Pc - 24
	Pd = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(Pd)))
	Pe = *(*int32)(unsafe.Add(a, uint32(fH)))
	Pf = *(*int32)(unsafe.Add(a, uint32(fH)+8))
	Pg = *(*int32)(unsafe.Add(a, uint32(fH)+12))
	Ph = *(*int32)(unsafe.Add(a, uint32(fH)+16))
	Pi = *(*int32)(unsafe.Add(a, uint32(fH)+20))
	Pj = *(*int32)(unsafe.Add(a, uint32(fH)+4))
	cO = Pe
	yY = Pj
	qN = Pf
	yZ = Pg
	y0 = Ph
	y1 = Pi
	goto kX
lb:
	PJ = m.G2
	PK = *(*int32)(unsafe.Add(a, uint32(PJ)))
	*(*int32)(unsafe.Add(a, uint32(PK))) = 0
	PL = m.G2
	PM = m.G2
	PN = *(*int32)(unsafe.Add(a, uint32(PM)))
	*(*int32)(unsafe.Add(a, uint32(PL))) = PN + 4
	PO = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(PO)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = cO
	*(*int32)(unsafe.Add(a, uint32(fI)+4)) = iR
	*(*int32)(unsafe.Add(a, uint32(fI)+8)) = qQ
	*(*int32)(unsafe.Add(a, uint32(fI)+12)) = qR
	*(*int32)(unsafe.Add(a, uint32(fI)+16)) = lz
	*(*int32)(unsafe.Add(a, uint32(fI)+20)) = qP
	PP = m.G2
	PQ = m.G2
	PR = *(*int32)(unsafe.Add(a, uint32(PQ)))
	*(*int32)(unsafe.Add(a, uint32(PP))) = PR + 24
	goto as
kY:
	Pl = m.G2
	Pm = m.G2
	Pn = *(*int32)(unsafe.Add(a, uint32(Pm)))
	*(*int32)(unsafe.Add(a, uint32(Pl))) = Pn - 4
	Po = m.G2
	Pp = *(*int32)(unsafe.Add(a, uint32(Po)))
	Pq = *(*int32)(unsafe.Add(a, uint32(Pp)))
	y2 = Pq
	goto kZ
k0:
	Ps = *(*int32)(unsafe.Add(a, uint32(cO+52)))
	if Ps != 0 {
		goto lc
	}
	y3 = qN
ld:
	y4 = cO + 60
	Pv = *(*int32)(unsafe.Add(a, uint32(y4)))
	qO = base.B2i32(Pv <= 0)
	y5 = y3
	qP = y4
	goto k1
lc:
	Pt = *(*int32)(unsafe.Add(a, uint32(cO+16)))
	Pu = *(*int32)(unsafe.Add(a, uint32(cO+24)))
	m.StepsLeft = b - 1
	Fn4609(m, Pt)
	a = m.M
	b = m.StepsLeft
	y3 = Pu
	goto ld
k2:
	if qO != 0 {
		goto ar
	}
	y6 = 16
	y7 = 0
	lz = cO + 48
	goto k3
k5:
	Py = *(*int32)(unsafe.Add(a, uint32(lz)))
	Pz = *(*int32)(unsafe.Add(a, uint32(Py+iR-16)))
	qR = Pz
	goto k6
k7:
	m.StepsLeft = b - 1
	Fn8335(m, qR)
	a = m.M
	b = m.StepsLeft
	PB = m.G1
	if PB == 1 {
		goto lb
	}
	goto k8
k9:
	PD = *(*int32)(unsafe.Add(a, uint32(lz)))
	PE = *(*int32)(unsafe.Add(a, uint32(PD+iR-12)))
	m.StepsLeft = b - 1
	Fn4609(m, PE)
	a = m.M
	b = m.StepsLeft
	qS = qQ + 1
	za = *(*int32)(unsafe.Add(a, uint32(qP)))
	PF = base.B2i32(qS < za)
	if qS < za {
		iR = iR + 24
		qQ = qS
		y8 = PF
		goto k4
	}
	goto ar
la:
	PH = *(*int32)(unsafe.Add(a, uint32(cO+32)))
	m.StepsLeft = b - 1
	Fn4609(m, PH)
	a = m.M
	b = m.StepsLeft
	PI = *(*int32)(unsafe.Add(a, uint32(cO+48)))
	m.StepsLeft = b - 1
	Fn4609(m, PI)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4609(m, cO)
	a = m.M
	b = m.StepsLeft
	goto as
kU:
	*(*int32)(unsafe.Add(a, uint32(lx))) = 0
	goto kV
c3:
	zb = aD + 88
	zc = *(*int32)(unsafe.Add(a, uint32(zb)))
	if zc != 0 {
		goto le
	}
lf:
	zd = 0
	*(*int32)(unsafe.Add(a, uint32(aD+100))) = zd
	ze = aD + 92
	*(*int64)(unsafe.Add(a, uint32(ze))) = 0
	jU = ze
	hh = iQ
	hi = bn
	do = aD
	dR = zd
	hj = dx
	hk = bo
	cF = dy
	hl = dz
	hm = dA
	hn = bb
	ho = dB
	dS = bq
	hp = br
	hq = aw
	hr = bs
	hs = bt
	ht = bu
	hu = bv
	hv = bw
	hw = bc
	hx = aE
	hy = aF
	hz = bx
	hA = be
	hB = by
	hC = bz
	hD = bA
	hE = bB
	hF = bC
	hG = bD
	hH = bE
	hI = bF
	hJ = bG
	hK = bH
	hL = bf
	goto s
le:
	m.StepsLeft = b - 1
	Fn4609(m, zc)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(zb))) = 0
	goto lf
c5:
	zh = lA + 16
	PW = *(*int32)(unsafe.Add(a, uint32(zh)))
	jL = zh
	jM = qT
	f8 = qU
	f9 = qV
	ga = qW
	et = PW
	gb = qX
	eu = lA
	gc = qY
	gd = qZ
	ge = q0
	gf = q1
	gg = q2
	gh = q3
	gi = q4
	gj = q5
	gk = q6
	gl = q7
	gm = q8
	gn = q9
	gp = ra
	gq = rb
	gr = rc
	gs = rd
	gt = re
	gu = rf
	gv = rg
	gw = rh
	gx = ri
	gy = rj
	gz = rk
	gA = rl
	gB = rm
	gC = rn
	gD = ro
	gE = rp
	goto p
c7:
	PY = m.G1
	if PY == 2 {
		goto lg
	}
	rZ = lB
lh:
	P5 = m.G1
	P6 = m.G1
	if P6 == 2 {
		goto li
	}
	zi = 0
lj:
	if base.B2i32(P5 == 0)|base.B2i32(zi == 0) != 0 {
		goto lk
	}
ll:
	Qe = m.G1
	if Qe == 0 {
		goto lm
	}
ln:
	Qp = m.G1
	if Qp == 1 {
		c = lB
		d = rq
		e = rr
		f = rs
		g = rt
		h = ru
		i = rw
		j = rx
		k = ry
		l = rz
		n = rA
		o = rB
		p = rC
		q = rD
		r = rE
		s = rF
		t = rG
		u = rH
		v = rI
		w = rJ
		x = rK
		y = rL
		z = rM
		A = rN
		B = rO
		C = rP
		D = rQ
		E = rR
		F = rS
		G = rT
		H = rU
		I = rV
		J = rW
		K = rX
		L = rY
		N = 24
		goto a
	}
	goto c8
lg:
	PZ = m.G2
	P0 = m.G2
	P1 = *(*int32)(unsafe.Add(a, uint32(P0)))
	*(*int32)(unsafe.Add(a, uint32(PZ))) = P1 - 4
	P2 = m.G2
	P3 = *(*int32)(unsafe.Add(a, uint32(P2)))
	P4 = *(*int32)(unsafe.Add(a, uint32(P3)))
	rZ = P4
	goto lh
lo:
	Qf = m.G2
	Qg = *(*int32)(unsafe.Add(a, uint32(Qf)))
	*(*int32)(unsafe.Add(a, uint32(Qg))) = 0
	Qh = m.G2
	Qi = m.G2
	Qj = *(*int32)(unsafe.Add(a, uint32(Qi)))
	zj = 4
	*(*int32)(unsafe.Add(a, uint32(Qh))) = Qj + zj
	Qk = m.G2
	Ql = *(*int32)(unsafe.Add(a, uint32(Qk)))
	*(*int32)(unsafe.Add(a, uint32(Ql))) = rZ
	Qm = m.G2
	Qn = m.G2
	Qo = *(*int32)(unsafe.Add(a, uint32(Qn)))
	*(*int32)(unsafe.Add(a, uint32(Qm))) = Qo + zj
	goto ln
li:
	P7 = m.G2
	P8 = m.G2
	P9 = *(*int32)(unsafe.Add(a, uint32(P8)))
	*(*int32)(unsafe.Add(a, uint32(P7))) = P9 - 4
	Qa = m.G2
	Qb = *(*int32)(unsafe.Add(a, uint32(Qa)))
	Qc = *(*int32)(unsafe.Add(a, uint32(Qb)))
	zi = Qc
	goto lj
lk:
	m.StepsLeft = b - 1
	Fn4128(m, rZ, 6, 10)
	a = m.M
	b = m.StepsLeft
	Qd = m.G1
	if Qd == 1 {
		goto lo
	}
	goto ll
lm:
	base.Wasm_trap_unreachable()
	for {
	}
c9:
	base.Wasm_trap_unreachable()
	for {
	}
db:
	zm = *(*int32)(unsafe.Add(a, uint32(V)))
	au = zm
	lC = base.B2i32(zm == 1)
	goto dc
dd:
	if lC != 0 {
		A5 = au
		A6 = aG
		A7 = lC
		A8 = fJ
		A9 = d7
		Ba = d8
		Bb = d9
		Bc = ea
		Bd = eb
		goto eE
	}
	iS = base.B2i32(0 <= aG)
	goto de
df:
	zn = Qt
	goto dg
dh:
	m.StepsLeft = b - 1
	Qv = Fn3606(m, O, R)
	a = m.M
	b = m.StepsLeft
	Qw = m.G1
	if Qw == 1 {
		c = au
		d = aG
		e = ab
		f = U
		g = iS
		h = fJ
		i = d7
		j = d8
		k = d9
		l = R
		n = ea
		o = P
		p = ad
		q = O
		r = ae
		s = S
		t = T
		u = af
		v = ag
		w = V
		x = ah
		y = ai
		z = eb
		A = W
		B = aj
		C = X
		D = ak
		E = Y
		F = al
		G = am
		H = an
		I = ao
		J = ap
		K = Z
		L = aq
		N = 25
		goto a
	}
	lD = Qv
	goto di
dj:
	Qy = base.B2i32(au != lD)
	if au != lD {
		sx = Qy
		sy = fJ
		sz = d7
		cy = d8
		sA = d9
		cz = ea
		cA = eb
		goto T
	}
	Qz = *(*int32)(unsafe.Add(a, uint32(Z)))
	lE = P + 9
	lF = Qz
	goto dk
dl:
	m.StepsLeft = b - 1
	QB = m.T0[lF].(func(*base.Module, int32, int32, int32) int32)(m, O, lE, R)
	a = m.M
	b = m.StepsLeft
	QC = m.G1
	if QC == 1 {
		c = au
		d = aG
		e = ab
		f = U
		g = lE
		h = lF
		i = d7
		j = d8
		k = d9
		l = R
		n = ea
		o = P
		p = ad
		q = O
		r = ae
		s = S
		t = T
		u = af
		v = ag
		w = V
		x = ah
		y = ai
		z = eb
		A = W
		B = aj
		C = X
		D = ak
		E = Y
		F = al
		G = am
		H = an
		I = ao
		J = ap
		K = Z
		L = aq
		N = 26
		goto a
	}
	zo = QB
	goto dm
dn:
	QE = *(*int32)(unsafe.Add(a, uint32(S)))
	ef = QE
	goto do
dp:
	if ef != 0 {
		zu = iT
		iU = ef
		goto dv
	}
	zp = *(*int32)(unsafe.Add(a, uint32(Y)))
	zq = base.B2i32(zp < 0)
	if zp < 0 {
		tl = au
		mM = aG
		mN = ab
		mO = U
		mP = zq
		mQ = ec
		mR = ac
		mS = cu
		mT = ef
		mU = ed
		mV = R
		mW = dC
		mX = P
		mY = ad
		mZ = O
		m0 = ae
		m1 = S
		m2 = T
		m3 = af
		m4 = ag
		m5 = V
		m6 = ah
		m7 = ai
		m8 = ee
		m9 = W
		na = aj
		nb = X
		nc = ak
		nd = Y
		ne = al
		nf = am
		ng = an
		nh = ao
		ni = ap
		nj = Z
		nk = aq
		goto fp
	}
	r0 = zq
	goto dq
dr:
	m.StepsLeft = b - 1
	QH = Fn5028(m, U)
	a = m.M
	b = m.StepsLeft
	QI = m.G1
	if QI == 1 {
		c = au
		d = aG
		e = ab
		f = U
		g = r0
		h = ec
		i = cu
		j = ef
		k = ed
		l = R
		n = dC
		o = P
		p = ad
		q = O
		r = ae
		s = S
		t = T
		u = af
		v = ag
		w = V
		x = ah
		y = ai
		z = ee
		A = W
		B = aj
		C = X
		D = ak
		E = Y
		F = al
		G = am
		H = an
		I = ao
		J = ap
		K = Z
		L = aq
		N = 27
		goto a
	}
	r1 = QH
	goto ds
dt:
	zr = 0
	r2 = base.B2i32(zr <= r1)
	if r2 == zr {
		ew = aG
		ex = ab
		ey = U
		jN = r2
		ez = ec
		eA = ac
		eB = cu
		eC = ef
		eD = ed
		eE = R
		eF = dC
		eG = P
		eH = ad
		eI = O
		eJ = ae
		eK = S
		eL = T
		eM = af
		eN = ag
		eO = V
		eP = ah
		eQ = ai
		eR = ee
		eS = W
		eT = aj
		eU = X
		eV = ak
		eW = Y
		eX = al
		eY = am
		eZ = an
		e0 = ao
		e1 = ap
		e2 = Z
		e3 = aq
		dn = -1
		goto q
	}
	QK = *(*int32)(unsafe.Add(a, uint32(S)))
	zs = r2
	zt = QK
	goto du
dw:
	QM = *(*int32)(unsafe.Add(a, uint32(X)))
	QN = *(*int32)(unsafe.Add(a, uint32(T)))
	iV = QM + QN
	r3 = base.I32_rem_s(iU, au)
	zv = iU - r3
	r4 = 0
	if iU == r3 {
		i3 = r4
		sg = dC
		goto at
	}
	iW = zv + iV
	if au <= 0 {
		lI = r4
		goto au
	}
	lH = r4
lp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	QO = int32(*(*uint8)(unsafe.Add(a, uint32(P+9+lH))))
	if QO != 0 {
		lI = lH
		goto au
	}
	zw = lH + 1
	if zw != au {
		lH = zw
		goto lp
	}
	lI = au
au:
	if au != lI {
		goto lq
	}
	lJ = 0
lr:
	r5 = iV + lJ
	QP = base.B2i32(uint32(iW) <= uint32(r5))
	if uint32(iW) <= uint32(r5) {
		sf = QP
		goto av
	}
	zx = P + 9
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(zx+lJ))))
	cP = r5
	zy = zx
ls:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dD = iW - cP
	zz = 0
	if cP&3 == zz {
		goto aw
	}
	if dD == 0 {
		goto aw
	}
	QQ = int32(*(*uint8)(unsafe.Add(a, uint32(cP))))
	if QQ == eg&255 {
		goto lt
	}
	zA = 1
	iX = dD - zA
	zB = 0
	zC = base.B2i32(iX != zB)
	iY = cP + zA
	if iY&3 == zB {
		cv = iY
		cw = iX
		dE = zC
		goto e
	}
	if iX == 0 {
		cv = iY
		cw = iX
		dE = zC
		goto e
	}
	QR = int32(*(*uint8)(unsafe.Add(a, uint32(iY))))
	if QR == eg&255 {
		fK = iY
		fL = iX
		goto n
	}
	zD = 2
	iZ = dD - zD
	zE = 0
	zF = base.B2i32(iZ != zE)
	i0 = cP + zD
	if i0&3 == zE {
		cv = i0
		cw = iZ
		dE = zF
		goto e
	}
	if iZ == 0 {
		cv = i0
		cw = iZ
		dE = zF
		goto e
	}
	QS = int32(*(*uint8)(unsafe.Add(a, uint32(i0))))
	if QS == eg&255 {
		fK = i0
		fL = iZ
		goto n
	}
	r6 = 3
	i1 = dD - r6
	zG = 0
	zH = base.B2i32(i1 != zG)
	i2 = cP + r6
	if i2&r6 == zG {
		cv = i2
		cw = i1
		dE = zH
		goto e
	}
	if i1 == 0 {
		cv = i2
		cw = i1
		dE = zH
		goto e
	}
	QT = int32(*(*uint8)(unsafe.Add(a, uint32(i2))))
	if QT == eg&255 {
		fK = i2
		fL = i1
		goto n
	}
	zI = 4
	zJ = dD - zI
	cv = cP + zI
	cw = zJ
	dE = base.B2i32(zJ != 0)
e:
	if dE == 0 {
		goto ax
	}
	QU = int32(*(*uint8)(unsafe.Add(a, uint32(cv))))
	if QU == eg&255 {
		r9 = cv
		lL = cw
		goto ay
	}
	if uint32(cw) < 4 {
		r9 = cv
		lL = cw
		goto ay
	}
	lK = cv
	r7 = cw
lu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	QV = *(*int32)(unsafe.Add(a, uint32(lK)))
	zK = QV ^ eg&255*16843009
	zL = -2139062144
	if (16843008-zK|zK)&zL != zL {
		fK = lK
		fL = r7
		goto n
	}
	zM = 4
	zN = lK + zM
	r8 = r7 - zM
	if 3 < uint32(r8) {
		lK = zN
		r7 = r8
		goto lu
	}
	r9 = zN
	lL = r8
ay:
	if lL == 0 {
		goto ax
	}
	fK = r9
	fL = lL
n:
	lM = fK
	zO = fL
lv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	QW = int32(*(*uint8)(unsafe.Add(a, uint32(lM))))
	if eg&255 == QW {
		goto lw
	}
	zP = 1
	zQ = zO - zP
	if zQ != 0 {
		lM = lM + zP
		zO = zQ
		goto lv
	}
ax:
	lN = 0
lx:
	if lN == 0 {
		sf = zy
		goto av
	}
	lO = lN + (0 - lJ)
	sa = base.I32_rem_s(lO-iV, au)
	if uint32(iW) < uint32(au+lO) {
		lP = sa
		goto az
	}
	if sa != 0 {
		lP = sa
		goto az
	}
	if au != 0 {
		goto ly
	}
lz:
	se = 0
lA:
	zU = base.B2i32(se == 0)
	if se == 0 {
		i3 = lO
		sg = zU
		goto at
	}
	lP = zU
az:
	zV = lN + 1
	if uint32(zV) < uint32(iW) {
		cP = zV
		zy = lP
		goto ls
	}
	sf = lP
av:
	i3 = 0
	sg = sf
at:
	if i3 != 0 {
		goto lB
	}
	sh = zv
lC:
	fM = i3
	lQ = base.B2i32(sh <= 0)
	aK = sh
	cx = iV
	bg = sg
	a7 = r3
	goto dx
lq:
	lJ = lI
	goto lr
aw:
	cv = cP
	cw = dD
	dE = base.B2i32(dD != zz)
	goto e
lt:
	fK = cP
	fL = dD
	goto n
lw:
	lN = lM
	goto lx
ly:
	sb = lO
	sc = P + 9
	zR = au
lD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	QX = int32(*(*uint8)(unsafe.Add(a, uint32(sb))))
	QY = int32(*(*uint8)(unsafe.Add(a, uint32(sc))))
	zS = QX - QY
	if zS != 0 {
		se = zS
		goto lA
	}
	sd = 1
	zT = zR - sd
	if zT != 0 {
		sb = sb + sd
		sc = sc + sd
		zR = zT
		goto lD
	}
	goto lz
lB:
	sh = au - iV + i3
	goto lC
dy:
	if lQ != 0 {
		fQ = lQ
		dh = cu
		goto dI
	}
	i4 = base.B2i32(cu != 2)
	goto dz
dA:
	zW = Q0
	goto dB
dC:
	Q1 = m.G1
	if base.B2i32(Q1 == 0)|base.B2i32(ac == 28) != 0 {
		goto lE
	}
	Ad = cu
lF:
	lW = Ad
	goto dD
lE:
	fN = 0
	Q2 = m.G1
	if Q2 == 2 {
		goto lG
	}
	lR = fN
	zX = fN
	zY = fN
	zZ = fN
	z0 = fN
lH:
	Rc = m.G1
	if Rc == 2 {
		goto lI
	}
	lS = fN
lJ:
	Rj = m.G1
	if Rj == 0 {
		goto lK
	}
	i6 = zX
	i7 = zY
	i8 = zZ
	lT = z0
lL:
	Rn = m.G1
	if Rn == 0 {
		goto lM
	}
	lU = lR
lN:
	Ro = m.G1
	z5 = 0
	if base.B2i32(Ro == z5)|base.B2i32(lS == z5) != 0 {
		goto lO
	}
	i9 = i6
lP:
	Rr = m.G1
	if Rr == 0 {
		goto lQ
	}
	fO = lU
	z7 = i9
lR:
	Rs = m.G1
	if Rs == 0 {
		goto lS
	}
	lV = z7
lT:
	Rt = m.G1
	if base.B2i32(Rt == 0)|base.B2i32(lS == 1) != 0 {
		goto lU
	}
	fP = lV
lV:
	Rw = m.G1
	if Rw == 0 {
		goto lW
	}
	sj = i7
lX:
	Rx = m.G1
	if base.B2i32(Rx == 0)|base.B2i32(lS == 2) != 0 {
		goto lY
	}
	sk = fO
lZ:
	RA = m.G1
	if RA == 0 {
		goto l0
	}
l1:
	Ab = fP
l2:
	RC = m.G1
	if RC == 0 {
		goto l3
	}
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	RM = m.G1
	if RM == 1 {
		c = au
		d = aG
		e = ab
		f = U
		g = fM
		h = i4
		i = cu
		j = aK
		k = cx
		l = R
		n = bg
		o = P
		p = ad
		q = O
		r = ae
		s = S
		t = T
		u = af
		v = ag
		w = V
		x = ah
		y = ai
		z = a7
		A = W
		B = aj
		C = X
		D = ak
		E = Y
		F = al
		G = am
		H = an
		I = ao
		J = ap
		K = Z
		L = aq
		N = 28
		goto a
	}
	Ad = Ac
	goto lF
lG:
	Q3 = m.G2
	Q4 = m.G2
	Q5 = *(*int32)(unsafe.Add(a, uint32(Q4)))
	*(*int32)(unsafe.Add(a, uint32(Q3))) = Q5 - 20
	Q6 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(Q6)))
	Q7 = *(*int32)(unsafe.Add(a, uint32(i5)))
	Q8 = *(*int32)(unsafe.Add(a, uint32(i5)+8))
	Q9 = *(*int32)(unsafe.Add(a, uint32(i5)+12))
	Ra = *(*int32)(unsafe.Add(a, uint32(i5)+16))
	Rb = *(*int32)(unsafe.Add(a, uint32(i5)+4))
	lR = Q7
	zX = Rb
	zY = Q8
	zZ = Q9
	z0 = Ra
	goto lH
G:
	RD = m.G2
	RE = *(*int32)(unsafe.Add(a, uint32(RD)))
	*(*int32)(unsafe.Add(a, uint32(RE))) = so
	RF = m.G2
	RG = m.G2
	RH = *(*int32)(unsafe.Add(a, uint32(RG)))
	*(*int32)(unsafe.Add(a, uint32(RF))) = RH + 4
	RI = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(RI)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = sl
	*(*int32)(unsafe.Add(a, uint32(ja)+4)) = sm
	*(*int32)(unsafe.Add(a, uint32(ja)+8)) = sn
	*(*int32)(unsafe.Add(a, uint32(ja)+12)) = i8
	*(*int32)(unsafe.Add(a, uint32(ja)+16)) = lT
	RJ = m.G2
	RK = m.G2
	RL = *(*int32)(unsafe.Add(a, uint32(RK)))
	*(*int32)(unsafe.Add(a, uint32(RJ))) = RL + 20
	Ac = 0
	goto aA
lI:
	Rd = m.G2
	Re = m.G2
	Rf = *(*int32)(unsafe.Add(a, uint32(Re)))
	*(*int32)(unsafe.Add(a, uint32(Rd))) = Rf - 4
	Rg = m.G2
	Rh = *(*int32)(unsafe.Add(a, uint32(Rg)))
	Ri = *(*int32)(unsafe.Add(a, uint32(Rh)))
	lS = Ri
	goto lJ
lK:
	Rk = m.G0
	z1 = Rk - 16
	m.G0 = z1
	z2 = lR + 17
	z3 = 24
	if uint32(z3) < uint32(z2) {
		goto l4
	}
	si = z3
l5:
	m.StepsLeft = b - 1
	Rl = Fn4573(m, si)
	a = m.M
	b = m.StepsLeft
	Rm = *(*int32)(unsafe.Add(a, _consts[3]))
	i6 = base.B2i32(Rl == 0)
	i7 = si
	i8 = z1
	lT = Rm
	goto lL
l4:
	si = z2
	goto l5
lM:
	if i6 != 0 {
		fO = lR
		z7 = i6
		goto lR
	}
	z4 = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(i8)+8)) = z4
	lU = z4
	goto lN
lO:
	m.StepsLeft = b - 1
	Rp = Fn4456(m, lU, lT, 5, i7)
	a = m.M
	b = m.StepsLeft
	Rq = m.G1
	if Rq == 1 {
		sl = lU
		sm = i6
		sn = i7
		so = 0
		goto G
	}
	i9 = Rp
	goto lP
lQ:
	z6 = 0
	*(*uint8)(unsafe.Add(a, uint32(i9+16))) = uint8(z6)
	*(*int32)(unsafe.Add(a, uint32(i9+12))) = z6
	Ab = i9
	goto l2
lS:
	z8 = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(i8)+12)) = z8
	lV = z8
	goto lT
lU:
	m.StepsLeft = b - 1
	Ru = Fn4456(m, lV, lT, 8197, 24)
	a = m.M
	b = m.StepsLeft
	z9 = 1
	Rv = m.G1
	if Rv == z9 {
		sl = fO
		sm = lV
		sn = i7
		so = z9
		goto G
	}
	fP = Ru
	goto lV
lW:
	*(*int32)(unsafe.Add(a, uint32(fP+20))) = fO
	*(*int64)(unsafe.Add(a, uint32(fP+12))) = 0
	sj = fP + 16
	goto lX
lY:
	Aa = 1
	m.StepsLeft = b - 1
	Ry = Fn4611(m, fO, Aa)
	a = m.M
	b = m.StepsLeft
	Rz = m.G1
	if Rz == Aa {
		sl = fO
		sm = fP
		sn = sj
		so = 2
		goto G
	}
	sk = Ry
	goto lZ
l0:
	*(*int32)(unsafe.Add(a, uint32(sj))) = sk
	RB = 0
	*(*uint8)(unsafe.Add(a, uint32(sk))) = uint8(RB)
	goto l1
l3:
	m.G0 = i8 + 16
	Ac = Ab
	goto aA
dE:
	m.StepsLeft = b - 1
	RO = Fn7559(m, lW, cx, aK)
	a = m.M
	b = m.StepsLeft
	RP = m.G1
	if RP == 1 {
		c = au
		d = aG
		e = ab
		f = U
		g = fM
		h = i4
		i = lW
		j = aK
		k = cx
		l = R
		n = bg
		o = P
		p = ad
		q = O
		r = ae
		s = S
		t = T
		u = af
		v = ag
		w = V
		x = ah
		y = ai
		z = a7
		A = W
		B = aj
		C = X
		D = ak
		E = Y
		F = al
		G = am
		H = an
		I = ao
		J = ap
		K = Z
		L = aq
		N = 29
		goto a
	}
	Ae = RO
	goto dF
dG:
	RR = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aK + RR
	RS = *(*int32)(unsafe.Add(a, uint32(S)))
	Af = RS - aK
	*(*int32)(unsafe.Add(a, uint32(S))) = Af
	Ag = Af
	goto dH
dJ:
	if fM != 0 {
		gF = au
		gG = aG
		gH = ab
		gI = U
		gJ = fM
		gK = fQ
		gL = ac
		gM = dh
		gN = aK
		gO = cx
		gP = R
		gQ = bg
		gR = P
		gS = ad
		ev = O
		gT = ae
		gU = S
		gV = T
		gW = af
		gX = ag
		gY = V
		gZ = ah
		g0 = ai
		g1 = a7
		g2 = W
		g3 = aj
		g4 = X
		g5 = ak
		g6 = Y
		g7 = al
		g8 = am
		g9 = an
		ha = ao
		hb = ap
		hc = Z
		hd = aq
		goto i
	}
	RU = base.B2i32(a7 == 0)
	if a7 == 0 {
		iT = RU
		ec = fQ
		cu = dh
		lG = aK
		ed = cx
		dC = bg
		ee = a7
		goto u
	}
	lX = P + 9
	goto dK
dL:
	m.StepsLeft = b - 1
	RW = Fn5041(m, U, R, lX)
	a = m.M
	b = m.StepsLeft
	RX = m.G1
	if RX == 1 {
		c = au
		d = aG
		e = ab
		f = U
		g = lX
		h = fQ
		i = dh
		j = aK
		k = cx
		l = R
		n = bg
		o = P
		p = ad
		q = O
		r = ae
		s = S
		t = T
		u = af
		v = ag
		w = V
		x = ah
		y = ai
		z = a7
		A = W
		B = aj
		C = X
		D = ak
		E = Y
		F = al
		G = am
		H = an
		I = ao
		J = ap
		K = Z
		L = aq
		N = 30
		goto a
	}
	dF = RW
	goto dM
dN:
	if dF == 0 {
		ew = aG
		ex = ab
		ey = U
		jN = dF
		ez = fQ
		eA = ac
		eB = dh
		eC = aK
		eD = cx
		eE = R
		eF = bg
		eG = P
		eH = ad
		eI = O
		eJ = ae
		eK = S
		eL = T
		eM = af
		eN = ag
		eO = V
		eP = ah
		eQ = ai
		eR = a7
		eS = W
		eT = aj
		eU = X
		eV = ak
		eW = Y
		eX = al
		eY = am
		eZ = an
		e0 = ao
		e1 = ap
		e2 = Z
		e3 = aq
		dn = -1
		goto q
	}
	lY = base.B2i32(dh != 2)
	goto dO
dP:
	Ah = RZ
	goto dQ
dR:
	R0 = m.G1
	if base.B2i32(R0 == 0)|base.B2i32(ac == 31) != 0 {
		goto l6
	}
	Ay = dh
l7:
	di = Ay
	goto dS
l6:
	fR = 0
	R1 = m.G1
	if R1 == 2 {
		goto l8
	}
	lZ = fR
	Ai = fR
	Aj = fR
	Ak = fR
	Al = fR
l9:
	Sb = m.G1
	if Sb == 2 {
		goto ma
	}
	l4 = fR
mb:
	Si = m.G1
	if Si == 0 {
		goto mc
	}
	jc = Ai
	jd = Aj
	je = Ak
	l5 = Al
md:
	Sm = m.G1
	if Sm == 0 {
		goto me
	}
	l6 = lZ
mf:
	Sn = m.G1
	Aq = 0
	if base.B2i32(Sn == Aq)|base.B2i32(l4 == Aq) != 0 {
		goto mg
	}
	jf = jc
mh:
	Sq = m.G1
	if Sq == 0 {
		goto mi
	}
	fS = l6
	As = jf
mj:
	Sr = m.G1
	if Sr == 0 {
		goto mk
	}
	l7 = As
ml:
	Ss = m.G1
	if base.B2i32(Ss == 0)|base.B2i32(l4 == 1) != 0 {
		goto mm
	}
	fT = l7
mn:
	Sv = m.G1
	if Sv == 0 {
		goto mo
	}
	sq = jd
mp:
	Sw = m.G1
	if base.B2i32(Sw == 0)|base.B2i32(l4 == 2) != 0 {
		goto mq
	}
	sr = fS
mr:
	Sz = m.G1
	if Sz == 0 {
		goto ms
	}
mt:
	Aw = fT
mu:
	SB = m.G1
	if SB == 0 {
		goto mv
	}
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	SL = m.G1
	if SL == 1 {
		c = au
		d = aG
		e = ab
		f = U
		g = dF
		h = lY
		i = dh
		j = aK
		k = cx
		l = R
		n = bg
		o = P
		p = ad
		q = O
		r = ae
		s = S
		t = T
		u = af
		v = ag
		w = V
		x = ah
		y = ai
		z = a7
		A = W
		B = aj
		C = X
		D = ak
		E = Y
		F = al
		G = am
		H = an
		I = ao
		J = ap
		K = Z
		L = aq
		N = 31
		goto a
	}
	Ay = Ax
	goto l7
l8:
	R2 = m.G2
	R3 = m.G2
	R4 = *(*int32)(unsafe.Add(a, uint32(R3)))
	*(*int32)(unsafe.Add(a, uint32(R2))) = R4 - 20
	R5 = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(R5)))
	R6 = *(*int32)(unsafe.Add(a, uint32(jb)))
	R7 = *(*int32)(unsafe.Add(a, uint32(jb)+8))
	R8 = *(*int32)(unsafe.Add(a, uint32(jb)+12))
	R9 = *(*int32)(unsafe.Add(a, uint32(jb)+16))
	Sa = *(*int32)(unsafe.Add(a, uint32(jb)+4))
	lZ = R6
	Ai = Sa
	Aj = R7
	Ak = R8
	Al = R9
	goto l9
H:
	SC = m.G2
	SD = *(*int32)(unsafe.Add(a, uint32(SC)))
	*(*int32)(unsafe.Add(a, uint32(SD))) = sv
	SE = m.G2
	SF = m.G2
	SG = *(*int32)(unsafe.Add(a, uint32(SF)))
	*(*int32)(unsafe.Add(a, uint32(SE))) = SG + 4
	SH = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(SH)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = ss
	*(*int32)(unsafe.Add(a, uint32(jg)+4)) = st
	*(*int32)(unsafe.Add(a, uint32(jg)+8)) = su
	*(*int32)(unsafe.Add(a, uint32(jg)+12)) = je
	*(*int32)(unsafe.Add(a, uint32(jg)+16)) = l5
	SI = m.G2
	SJ = m.G2
	SK = *(*int32)(unsafe.Add(a, uint32(SJ)))
	*(*int32)(unsafe.Add(a, uint32(SI))) = SK + 20
	Ax = 0
	goto aB
ma:
	Sc = m.G2
	Sd = m.G2
	Se = *(*int32)(unsafe.Add(a, uint32(Sd)))
	*(*int32)(unsafe.Add(a, uint32(Sc))) = Se - 4
	Sf = m.G2
	Sg = *(*int32)(unsafe.Add(a, uint32(Sf)))
	Sh = *(*int32)(unsafe.Add(a, uint32(Sg)))
	l4 = Sh
	goto mb
mc:
	Sj = m.G0
	Am = Sj - 16
	m.G0 = Am
	An = lZ + 17
	Ao = 24
	if uint32(Ao) < uint32(An) {
		goto mw
	}
	sp = Ao
mx:
	m.StepsLeft = b - 1
	Sk = Fn4573(m, sp)
	a = m.M
	b = m.StepsLeft
	Sl = *(*int32)(unsafe.Add(a, _consts[3]))
	jc = base.B2i32(Sk == 0)
	jd = sp
	je = Am
	l5 = Sl
	goto md
mw:
	sp = An
	goto mx
me:
	if jc != 0 {
		fS = lZ
		As = jc
		goto mj
	}
	Ap = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(je)+8)) = Ap
	l6 = Ap
	goto mf
mg:
	m.StepsLeft = b - 1
	So = Fn4456(m, l6, l5, 5, jd)
	a = m.M
	b = m.StepsLeft
	Sp = m.G1
	if Sp == 1 {
		ss = l6
		st = jc
		su = jd
		sv = 0
		goto H
	}
	jf = So
	goto mh
mi:
	Ar = 0
	*(*uint8)(unsafe.Add(a, uint32(jf+16))) = uint8(Ar)
	*(*int32)(unsafe.Add(a, uint32(jf+12))) = Ar
	Aw = jf
	goto mu
mk:
	At = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(je)+12)) = At
	l7 = At
	goto ml
mm:
	m.StepsLeft = b - 1
	St = Fn4456(m, l7, l5, 8197, 24)
	a = m.M
	b = m.StepsLeft
	Au = 1
	Su = m.G1
	if Su == Au {
		ss = fS
		st = l7
		su = jd
		sv = Au
		goto H
	}
	fT = St
	goto mn
mo:
	*(*int32)(unsafe.Add(a, uint32(fT+20))) = fS
	*(*int64)(unsafe.Add(a, uint32(fT+12))) = 0
	sq = fT + 16
	goto mp
mq:
	Av = 1
	m.StepsLeft = b - 1
	Sx = Fn4611(m, fS, Av)
	a = m.M
	b = m.StepsLeft
	Sy = m.G1
	if Sy == Av {
		ss = fS
		st = fT
		su = sq
		sv = 2
		goto H
	}
	sr = Sx
	goto mr
ms:
	*(*int32)(unsafe.Add(a, uint32(sq))) = sr
	SA = 0
	*(*uint8)(unsafe.Add(a, uint32(sr))) = uint8(SA)
	goto mt
mv:
	m.G0 = je + 16
	Ax = Aw
	goto aB
dT:
	l8 = lY
	goto dU
dV:
	m.StepsLeft = b - 1
	SO = Fn7559(m, di, l8, dF)
	a = m.M
	b = m.StepsLeft
	SP = m.G1
	if SP == 1 {
		c = au
		d = aG
		e = ab
		f = U
		g = dF
		h = l8
		i = di
		j = aK
		k = cx
		l = R
		n = bg
		o = P
		p = ad
		q = O
		r = ae
		s = S
		t = T
		u = af
		v = ag
		w = V
		x = ah
		y = ai
		z = a7
		A = W
		B = aj
		C = X
		D = ak
		E = Y
		F = al
		G = am
		H = an
		I = ao
		J = ap
		K = Z
		L = aq
		N = 32
		goto a
	}
	Az = SO
	goto dW
dX:
	sw = P + 9
	eh = sw + dF
	l9 = sw
	ma = sw
	goto dY
dZ:
	m.StepsLeft = b - 1
	SS = Fn3603(m, l9, eh, R)
	a = m.M
	b = m.StepsLeft
	ST = m.G1
	if ST == 1 {
		c = au
		d = aG
		e = ab
		f = U
		g = eh
		h = l9
		i = di
		j = aK
		k = ma
		l = R
		n = bg
		o = P
		p = ad
		q = O
		r = ae
		s = S
		t = T
		u = af
		v = ag
		w = V
		x = ah
		y = ai
		z = a7
		A = W
		B = aj
		C = X
		D = ak
		E = Y
		F = al
		G = am
		H = an
		I = ao
		J = ap
		K = Z
		L = aq
		N = 33
		goto a
	}
	mb = SS
	goto d0
d1:
	SV = base.B2i32(mb <= 0)
	if mb <= 0 {
		iT = eh
		ec = SV
		cu = di
		lG = aK
		ed = ma
		dC = bg
		ee = a7
		goto u
	}
	SW = *(*int32)(unsafe.Add(a, uint32(W)))
	fU = P + 9
	fV = SW
	goto d2
d3:
	m.StepsLeft = b - 1
	SY = m.T0[fV].(func(*base.Module, int32, int32, int32) int32)(m, fU, eh, R)
	a = m.M
	b = m.StepsLeft
	SZ = m.G1
	if SZ == 1 {
		c = au
		d = aG
		e = ab
		f = U
		g = eh
		h = fU
		i = di
		j = aK
		k = fV
		l = R
		n = bg
		o = P
		p = ad
		q = O
		r = ae
		s = S
		t = T
		u = af
		v = ag
		w = V
		x = ah
		y = ai
		z = a7
		A = W
		B = aj
		C = X
		D = ak
		E = Y
		F = al
		G = am
		H = an
		I = ao
		J = ap
		K = Z
		L = aq
		N = 34
		goto a
	}
	mc = SY
	goto d4
d5:
	AA = base.B2i32(mc == O)
	if mc == O {
		gF = au
		gG = aG
		gH = ab
		gI = U
		gJ = AA
		gK = fU
		gL = ac
		gM = di
		gN = aK
		gO = fV
		gP = R
		gQ = bg
		gR = P
		gS = ad
		ev = O
		gT = ae
		gU = S
		gV = T
		gW = af
		gX = ag
		gY = V
		gZ = ah
		g0 = ai
		g1 = a7
		g2 = W
		g3 = aj
		g4 = X
		g5 = ak
		g6 = Y
		g7 = al
		g8 = am
		g9 = an
		ha = ao
		hb = ap
		hc = Z
		hd = aq
		goto i
	}
	iT = AA
	ec = fU
	cu = di
	lG = aK
	ed = fV
	dC = bg
	ee = a7
	goto u
d7:
	md = AB
	goto d8
d9:
	m.StepsLeft = b - 1
	S3 = Fn5041(m, U, R, md)
	a = m.M
	b = m.StepsLeft
	S4 = m.G1
	if S4 == 1 {
		c = md
		d = cQ
		e = ab
		f = U
		g = sB
		h = ei
		i = ej
		j = cy
		k = dj
		l = R
		n = cz
		o = P
		p = ad
		q = O
		r = ae
		s = S
		t = T
		u = af
		v = ag
		w = V
		x = ah
		y = ai
		z = cA
		A = W
		B = aj
		C = X
		D = ak
		E = Y
		F = al
		G = am
		H = an
		I = ao
		J = ap
		K = Z
		L = aq
		N = 35
		goto a
	}
	bI = S3
	goto ea
eb:
	AC = 0
	AD = base.B2i32(AC < bI)
	if AD == AC {
		ew = cQ
		ex = ab
		ey = U
		jN = AD
		ez = ei
		eA = ac
		eB = ej
		eC = cy
		eD = dj
		eE = R
		eF = cz
		eG = P
		eH = ad
		eI = O
		eJ = ae
		eK = S
		eL = T
		eM = af
		eN = ag
		eO = V
		eP = ah
		eQ = ai
		eR = cA
		eS = W
		eT = aj
		eU = X
		eV = ak
		eW = Y
		eX = al
		eY = am
		eZ = an
		e0 = ao
		e1 = ap
		e2 = Z
		e3 = aq
		dn = -1
		goto q
	}
	me = base.B2i32(ej != 2)
	goto ec
ed:
	AE = S6
	goto ee
ef:
	S7 = m.G1
	if base.B2i32(S7 == 0)|base.B2i32(ac == 36) != 0 {
		goto my
	}
	AV = ej
mz:
	dk = AV
	goto eg
my:
	fW = 0
	S8 = m.G1
	if S8 == 2 {
		goto mA
	}
	mf = fW
	AF = fW
	AG = fW
	AH = fW
	AI = fW
mB:
	Ti = m.G1
	if Ti == 2 {
		goto mC
	}
	mg = fW
mD:
	Tp = m.G1
	if Tp == 0 {
		goto mE
	}
	ji = AF
	jj = AG
	jk = AH
	mh = AI
mF:
	Tt = m.G1
	if Tt == 0 {
		goto mG
	}
	mi = mf
mH:
	Tu = m.G1
	AN = 0
	if base.B2i32(Tu == AN)|base.B2i32(mg == AN) != 0 {
		goto mI
	}
	jl = ji
mJ:
	Tx = m.G1
	if Tx == 0 {
		goto mK
	}
	fX = mi
	AP = jl
mL:
	Ty = m.G1
	if Ty == 0 {
		goto mM
	}
	mj = AP
mN:
	Tz = m.G1
	if base.B2i32(Tz == 0)|base.B2i32(mg == 1) != 0 {
		goto mO
	}
	fY = mj
mP:
	TC = m.G1
	if TC == 0 {
		goto mQ
	}
	sD = jj
mR:
	TD = m.G1
	if base.B2i32(TD == 0)|base.B2i32(mg == 2) != 0 {
		goto mS
	}
	sE = fX
mT:
	TG = m.G1
	if TG == 0 {
		goto mU
	}
mV:
	AT = fY
mW:
	TI = m.G1
	if TI == 0 {
		goto mX
	}
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	TS = m.G1
	if TS == 1 {
		c = bI
		d = cQ
		e = ab
		f = U
		g = me
		h = ei
		i = ej
		j = cy
		k = dj
		l = R
		n = cz
		o = P
		p = ad
		q = O
		r = ae
		s = S
		t = T
		u = af
		v = ag
		w = V
		x = ah
		y = ai
		z = cA
		A = W
		B = aj
		C = X
		D = ak
		E = Y
		F = al
		G = am
		H = an
		I = ao
		J = ap
		K = Z
		L = aq
		N = 36
		goto a
	}
	AV = AU
	goto mz
mA:
	S9 = m.G2
	Ta = m.G2
	Tb = *(*int32)(unsafe.Add(a, uint32(Ta)))
	*(*int32)(unsafe.Add(a, uint32(S9))) = Tb - 20
	Tc = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(Tc)))
	Td = *(*int32)(unsafe.Add(a, uint32(jh)))
	Te = *(*int32)(unsafe.Add(a, uint32(jh)+8))
	Tf = *(*int32)(unsafe.Add(a, uint32(jh)+12))
	Tg = *(*int32)(unsafe.Add(a, uint32(jh)+16))
	Th = *(*int32)(unsafe.Add(a, uint32(jh)+4))
	mf = Td
	AF = Th
	AG = Te
	AH = Tf
	AI = Tg
	goto mB
I:
	TJ = m.G2
	TK = *(*int32)(unsafe.Add(a, uint32(TJ)))
	*(*int32)(unsafe.Add(a, uint32(TK))) = sI
	TL = m.G2
	TM = m.G2
	TN = *(*int32)(unsafe.Add(a, uint32(TM)))
	*(*int32)(unsafe.Add(a, uint32(TL))) = TN + 4
	TO = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(TO)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = sF
	*(*int32)(unsafe.Add(a, uint32(jm)+4)) = sG
	*(*int32)(unsafe.Add(a, uint32(jm)+8)) = sH
	*(*int32)(unsafe.Add(a, uint32(jm)+12)) = jk
	*(*int32)(unsafe.Add(a, uint32(jm)+16)) = mh
	TP = m.G2
	TQ = m.G2
	TR = *(*int32)(unsafe.Add(a, uint32(TQ)))
	*(*int32)(unsafe.Add(a, uint32(TP))) = TR + 20
	AU = 0
	goto aC
mC:
	Tj = m.G2
	Tk = m.G2
	Tl = *(*int32)(unsafe.Add(a, uint32(Tk)))
	*(*int32)(unsafe.Add(a, uint32(Tj))) = Tl - 4
	Tm = m.G2
	Tn = *(*int32)(unsafe.Add(a, uint32(Tm)))
	To = *(*int32)(unsafe.Add(a, uint32(Tn)))
	mg = To
	goto mD
mE:
	Tq = m.G0
	AJ = Tq - 16
	m.G0 = AJ
	AK = mf + 17
	AL = 24
	if uint32(AL) < uint32(AK) {
		goto mY
	}
	sC = AL
mZ:
	m.StepsLeft = b - 1
	Tr = Fn4573(m, sC)
	a = m.M
	b = m.StepsLeft
	Ts = *(*int32)(unsafe.Add(a, _consts[3]))
	ji = base.B2i32(Tr == 0)
	jj = sC
	jk = AJ
	mh = Ts
	goto mF
mY:
	sC = AK
	goto mZ
mG:
	if ji != 0 {
		fX = mf
		AP = ji
		goto mL
	}
	AM = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(jk)+8)) = AM
	mi = AM
	goto mH
mI:
	m.StepsLeft = b - 1
	Tv = Fn4456(m, mi, mh, 5, jj)
	a = m.M
	b = m.StepsLeft
	Tw = m.G1
	if Tw == 1 {
		sF = mi
		sG = ji
		sH = jj
		sI = 0
		goto I
	}
	jl = Tv
	goto mJ
mK:
	AO = 0
	*(*uint8)(unsafe.Add(a, uint32(jl+16))) = uint8(AO)
	*(*int32)(unsafe.Add(a, uint32(jl+12))) = AO
	AT = jl
	goto mW
mM:
	AQ = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(jk)+12)) = AQ
	mj = AQ
	goto mN
mO:
	m.StepsLeft = b - 1
	TA = Fn4456(m, mj, mh, 8197, 24)
	a = m.M
	b = m.StepsLeft
	AR = 1
	TB = m.G1
	if TB == AR {
		sF = fX
		sG = mj
		sH = jj
		sI = AR
		goto I
	}
	fY = TA
	goto mP
mQ:
	*(*int32)(unsafe.Add(a, uint32(fY+20))) = fX
	*(*int64)(unsafe.Add(a, uint32(fY+12))) = 0
	sD = fY + 16
	goto mR
mS:
	AS = 1
	m.StepsLeft = b - 1
	TE = Fn4611(m, fX, AS)
	a = m.M
	b = m.StepsLeft
	TF = m.G1
	if TF == AS {
		sF = fX
		sG = fY
		sH = sD
		sI = 2
		goto I
	}
	sE = TE
	goto mT
mU:
	*(*int32)(unsafe.Add(a, uint32(sD))) = sE
	TH = 0
	*(*uint8)(unsafe.Add(a, uint32(sE))) = uint8(TH)
	goto mV
mX:
	m.G0 = jk + 16
	AU = AT
	goto aC
eh:
	mk = me
	goto ei
ej:
	m.StepsLeft = b - 1
	TV = Fn7559(m, dk, mk, bI)
	a = m.M
	b = m.StepsLeft
	TW = m.G1
	if TW == 1 {
		c = bI
		d = cQ
		e = ab
		f = U
		g = mk
		h = ei
		i = dk
		j = cy
		k = dj
		l = R
		n = cz
		o = P
		p = ad
		q = O
		r = ae
		s = S
		t = T
		u = af
		v = ag
		w = V
		x = ah
		y = ai
		z = cA
		A = W
		B = aj
		C = X
		D = ak
		E = Y
		F = al
		G = am
		H = an
		I = ao
		J = ap
		K = Z
		L = aq
		N = 37
		goto a
	}
	AW = TV
	goto ek
el:
	sJ = AW
	goto em
en:
	if sJ == 0 {
		goto m0
	}
	AY = cQ
m1:
	AZ = P + 9
	ek = AY
	el = AZ + bI
	ml = AZ
	goto eo
m0:
	AX = base.B2i32(uint32(bI) <= uint32(cQ))
	if AX != 0 {
		AY = cQ - bI
		goto m1
	}
	sO = 0
	A3 = AX
	sP = ei
	sQ = dj
	goto eC
ep:
	m.StepsLeft = b - 1
	T1 = Fn3603(m, ml, el, R)
	a = m.M
	b = m.StepsLeft
	T2 = m.G1
	if T2 == 1 {
		c = bI
		d = ek
		e = ab
		f = U
		g = el
		h = ml
		i = dk
		j = cy
		k = dj
		l = R
		n = cz
		o = P
		p = ad
		q = O
		r = ae
		s = S
		t = T
		u = af
		v = ag
		w = V
		x = ah
		y = ai
		z = cA
		A = W
		B = aj
		C = X
		D = ak
		E = Y
		F = al
		G = am
		H = an
		I = ao
		J = ap
		K = Z
		L = aq
		N = 38
		goto a
	}
	sK = T1
	goto eq
er:
	mm = sK
	goto es
et:
	if mm != 0 {
		sL = el
		sM = mm
		sN = dj
		goto ez
	}
	T5 = *(*int32)(unsafe.Add(a, uint32(W)))
	jn = P + 9
	jo = T5
	goto eu
ev:
	m.StepsLeft = b - 1
	T7 = m.T0[jo].(func(*base.Module, int32, int32, int32) int32)(m, jn, el, R)
	a = m.M
	b = m.StepsLeft
	T8 = m.G1
	if T8 == 1 {
		c = bI
		d = ek
		e = ab
		f = U
		g = el
		h = jn
		i = dk
		j = cy
		k = jo
		l = R
		n = cz
		o = P
		p = ad
		q = O
		r = ae
		s = S
		t = T
		u = af
		v = ag
		w = V
		x = ah
		y = ai
		z = cA
		A = W
		B = aj
		C = X
		D = ak
		E = Y
		F = al
		G = am
		H = an
		I = ao
		J = ap
		K = Z
		L = aq
		N = 39
		goto a
	}
	mn = T7
	goto ew
ex:
	A0 = base.B2i32(mn == O)
	if mn == O {
		gF = bI
		gG = ek
		gH = ab
		gI = U
		gJ = A0
		gK = jn
		gL = ac
		gM = dk
		gN = cy
		gO = jo
		gP = R
		gQ = cz
		gR = P
		gS = ad
		ev = O
		gT = ae
		gU = S
		gV = T
		gW = af
		gX = ag
		gY = V
		gZ = ah
		g0 = ai
		g1 = cA
		g2 = W
		g3 = aj
		g4 = X
		g5 = ak
		g6 = Y
		g7 = al
		g8 = am
		g9 = an
		ha = ao
		hb = ap
		hc = Z
		hd = aq
		goto i
	}
	A1 = A0
	goto ey
eA:
	A2 = Ua
	goto eB
eD:
	A4 = P + 9
	Uc = int32(*(*uint8)(unsafe.Add(a, uint32(A4+bI-1))))
	ew = sO
	ex = ab
	ey = U
	jN = A4
	ez = sP
	eA = ac
	eB = dk
	eC = cy
	eD = sQ
	eE = R
	eF = cz
	eG = P
	eH = ad
	eI = O
	eJ = ae
	eK = S
	eL = T
	eM = af
	eN = ag
	eO = V
	eP = ah
	eQ = ai
	eR = cA
	eS = W
	eT = aj
	eU = X
	eV = ak
	eW = Y
	eX = al
	eY = am
	eZ = an
	e0 = ao
	e1 = ap
	e2 = Z
	e3 = aq
	dn = Uc
	goto q
eG:
	Bg = *(*int32)(unsafe.Add(a, uint32(S)))
	fZ = Bg
	mo = base.B2i32(Bg <= 0)
	goto eH
eI:
	if mo != 0 {
		mK = fZ
		em = bQ
		f7 = mo
		en = sR
		eo = cB
		ep = jp
		eq = sS
		er = sT
		es = dG
		goto W
	}
	if fZ < bQ {
		goto m2
	}
	Bh = bQ
m3:
	Uf = base.B2i32(0 < bQ)
	if 0 < bQ {
		goto m4
	}
	Bi = fZ
m5:
	Bj = *(*int32)(unsafe.Add(a, uint32(T)))
	Ug = *(*int32)(unsafe.Add(a, uint32(X)))
	mp = base.B2i32(O < 0)
	sU = Bj
	jq = Uf
	aC = Bj + Ug
	bh = Bi
	goto eJ
m2:
	Bh = fZ
	goto m3
m4:
	Bi = Bh
	goto m5
eK:
	if mp != 0 {
		s3 = mp
		s4 = sU
		s5 = jq
		s6 = jp
		goto U
	}
	Ui = *(*int32)(unsafe.Add(a, uint32(V)))
	if Ui == 1 {
		goto m6
	}
	mu = aC + bh
	Uq = base.B2i32(uint32(mu) <= uint32(aC))
	if uint32(mu) <= uint32(aC) {
		s3 = Uq
		s4 = mu
		s5 = jq
		s6 = jp
		goto U
	}
	BE = aC
	dl = mu
	goto eL
m6:
	Bk = 0
	if aC&3 == Bk {
		goto aD
	}
	if bh == 0 {
		goto aD
	}
	Uj = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if Uj == O&255 {
		goto m7
	}
	Bl = 1
	jr = bh - Bl
	Bm = 0
	Bn = base.B2i32(jr != Bm)
	js = aC + Bl
	if js&3 == Bm {
		cC = js
		cD = jr
		dH = Bn
		goto f
	}
	if jr == 0 {
		cC = js
		cD = jr
		dH = Bn
		goto f
	}
	Uk = int32(*(*uint8)(unsafe.Add(a, uint32(js))))
	if Uk == O&255 {
		f0 = js
		f1 = jr
		goto o
	}
	Bo = 2
	jt = bh - Bo
	Bp = 0
	Bq = base.B2i32(jt != Bp)
	ju = aC + Bo
	if ju&3 == Bp {
		cC = ju
		cD = jt
		dH = Bq
		goto f
	}
	if jt == 0 {
		cC = ju
		cD = jt
		dH = Bq
		goto f
	}
	Ul = int32(*(*uint8)(unsafe.Add(a, uint32(ju))))
	if Ul == O&255 {
		f0 = ju
		f1 = jt
		goto o
	}
	sV = 3
	jv = bh - sV
	Br = 0
	Bs = base.B2i32(jv != Br)
	jw = aC + sV
	if jw&sV == Br {
		cC = jw
		cD = jv
		dH = Bs
		goto f
	}
	if jv == 0 {
		cC = jw
		cD = jv
		dH = Bs
		goto f
	}
	Um = int32(*(*uint8)(unsafe.Add(a, uint32(jw))))
	if Um == O&255 {
		f0 = jw
		f1 = jv
		goto o
	}
	Bt = 4
	Bu = bh - Bt
	cC = aC + Bt
	cD = Bu
	dH = base.B2i32(Bu != 0)
f:
	if dH == 0 {
		goto aE
	}
	Un = int32(*(*uint8)(unsafe.Add(a, uint32(cC))))
	if Un == O&255 {
		sY = cC
		mr = cD
		goto aF
	}
	if uint32(cD) < 4 {
		sY = cC
		mr = cD
		goto aF
	}
	mq = cC
	sW = cD
m8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Uo = *(*int32)(unsafe.Add(a, uint32(mq)))
	Bv = Uo ^ O&255*16843009
	Bw = -2139062144
	if (16843008-Bv|Bv)&Bw != Bw {
		f0 = mq
		f1 = sW
		goto o
	}
	Bx = 4
	By = mq + Bx
	sX = sW - Bx
	if 3 < uint32(sX) {
		mq = By
		sW = sX
		goto m8
	}
	sY = By
	mr = sX
aF:
	if mr == 0 {
		goto aE
	}
	f0 = sY
	f1 = mr
o:
	ms = f0
	Bz = f1
m9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Up = int32(*(*uint8)(unsafe.Add(a, uint32(ms))))
	if O&255 == Up {
		goto na
	}
	BA = 1
	BB = Bz - BA
	if BB != 0 {
		ms = ms + BA
		Bz = BB
		goto m9
	}
aE:
	mt = 0
nb:
	BC = mt + 1
	if mt != 0 {
		goto nc
	}
	BD = 0
nd:
	s7 = mt
	s8 = BC
	f3 = jq
	bR = BD
	goto V
aD:
	cC = aC
	cD = bh
	dH = base.B2i32(bh != Bk)
	goto f
m7:
	f0 = aC
	f1 = bh
	goto o
na:
	mt = ms
	goto nb
nc:
	BD = BC
	goto nd
eN:
	m.StepsLeft = b - 1
	Us = Fn3603(m, dI, dl, R)
	a = m.M
	b = m.StepsLeft
	Ut = m.G1
	if Ut == 1 {
		c = dI
		d = bQ
		e = ab
		f = U
		g = dl
		h = sZ
		i = cB
		j = s0
		k = aC
		l = R
		n = bh
		o = P
		p = ad
		q = O
		r = ae
		s = S
		t = T
		u = af
		v = ag
		w = V
		x = ah
		y = ai
		z = dG
		A = W
		B = aj
		C = X
		D = ak
		E = Y
		F = al
		G = am
		H = an
		I = ao
		J = ap
		K = Z
		L = aq
		N = 40
		goto a
	}
	f2 = Us
	goto eO
eP:
	s1 = sZ
	goto eQ
eR:
	if s1 != 0 {
		Uw = *(*int32)(unsafe.Add(a, uint32(W)))
		mv = Uw
		goto eS
	}
	BF = *(*int32)(unsafe.Add(a, uint32(V)))
	jx = BF + dI
	BK = BF
	s2 = f2
	goto eX
eT:
	m.StepsLeft = b - 1
	Uy = m.T0[mv].(func(*base.Module, int32, int32, int32) int32)(m, dI, dl, R)
	a = m.M
	b = m.StepsLeft
	Uz = m.G1
	if Uz == 1 {
		c = dI
		d = bQ
		e = ab
		f = U
		g = dl
		h = mv
		i = cB
		j = f2
		k = aC
		l = R
		n = bh
		o = P
		p = ad
		q = O
		r = ae
		s = S
		t = T
		u = af
		v = ag
		w = V
		x = ah
		y = ai
		z = dG
		A = W
		B = aj
		C = X
		D = ak
		E = Y
		F = al
		G = am
		H = an
		I = ao
		J = ap
		K = Z
		L = aq
		N = 41
		goto a
	}
	mw = Uy
	goto eU
eV:
	mx = dI + f2
	BG = base.B2i32(mw == O)
	if mw == O {
		s7 = mx
		s8 = dl
		f3 = BG
		bR = mx
		goto V
	}
	BH = mx
	BI = BG
	BJ = mx
	goto eW
eY:
	BL = base.B2i32(uint32(jx) < uint32(dl))
	if uint32(jx) < uint32(dl) {
		dI = jx
		sZ = BL
		s0 = s2
		goto eM
	}
	BM = BL
	goto eZ
e0:
	BN = s6
	goto e1
e2:
	if bR != 0 {
		goto ne
	}
	BO = bh
nf:
	my = base.B2i32(cB == 2)
	bi = BO
	goto e3
ne:
	BO = bR - aC
	goto nf
e4:
	if my != 0 {
		mB = my
		mC = bh
		goto e9
	}
	BP = *(*int32)(unsafe.Add(a, uint32(cB+12)))
	mz = BP + bi
	mA = BP
	goto e5
e6:
	m.StepsLeft = b - 1
	UG = Fn7522(m, cB, mz)
	a = m.M
	b = m.StepsLeft
	UH = m.G1
	if UH == 1 {
		c = mz
		d = bQ
		e = ab
		f = U
		g = bi
		h = f3
		i = cB
		j = bR
		k = aC
		l = R
		n = mA
		o = P
		p = ad
		q = O
		r = ae
		s = S
		t = T
		u = af
		v = ag
		w = V
		x = ah
		y = ai
		z = dG
		A = W
		B = aj
		C = X
		D = ak
		E = Y
		F = al
		G = am
		H = an
		I = ao
		J = ap
		K = Z
		L = aq
		N = 42
		goto a
	}
	s9 = UG
	goto e7
fa:
	jy = 0
	UK = m.G1
	if UK == 2 {
		goto ng
	}
	mD = bi
	BQ = jy
	BR = jy
	BS = jy
	BT = jy
nh:
	UU = m.G1
	if UU == 2 {
		goto ni
	}
	mE = jy
nj:
	U1 = m.G1
	if U1 == 0 {
		goto nk
	}
	jA = BQ
	jB = BR
	jC = BS
	mF = BT
nl:
	U5 = m.G1
	if U5 == 0 {
		goto nm
	}
	mG = mD
nn:
	U6 = m.G1
	BY = 0
	if base.B2i32(U6 == BY)|base.B2i32(mE == BY) != 0 {
		goto no
	}
	jD = jA
np:
	U9 = m.G1
	if U9 == 0 {
		goto nq
	}
	f4 = mG
	B0 = jD
nr:
	Va = m.G1
	if Va == 0 {
		goto ns
	}
	mH = B0
nt:
	Vb = m.G1
	if base.B2i32(Vb == 0)|base.B2i32(mE == 1) != 0 {
		goto nu
	}
	f5 = mH
nv:
	Ve = m.G1
	if Ve == 0 {
		goto nw
	}
	tb = jB
nx:
	Vf = m.G1
	if base.B2i32(Vf == 0)|base.B2i32(mE == 2) != 0 {
		goto ny
	}
	tc = f4
nz:
	Vi = m.G1
	if Vi == 0 {
		goto nA
	}
nB:
	B4 = f5
nC:
	Vk = m.G1
	if Vk == 0 {
		goto nD
	}
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	Vu = m.G1
	if Vu == 1 {
		c = mB
		d = bQ
		e = ab
		f = U
		g = bi
		h = f3
		i = cB
		j = bR
		k = aC
		l = R
		n = mC
		o = P
		p = ad
		q = O
		r = ae
		s = S
		t = T
		u = af
		v = ag
		w = V
		x = ah
		y = ai
		z = dG
		A = W
		B = aj
		C = X
		D = ak
		E = Y
		F = al
		G = am
		H = an
		I = ao
		J = ap
		K = Z
		L = aq
		N = 43
		goto a
	}
	mI = B5
	goto fb
ng:
	UL = m.G2
	UM = m.G2
	UN = *(*int32)(unsafe.Add(a, uint32(UM)))
	*(*int32)(unsafe.Add(a, uint32(UL))) = UN - 20
	UO = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(UO)))
	UP = *(*int32)(unsafe.Add(a, uint32(jz)))
	UQ = *(*int32)(unsafe.Add(a, uint32(jz)+8))
	UR = *(*int32)(unsafe.Add(a, uint32(jz)+12))
	US = *(*int32)(unsafe.Add(a, uint32(jz)+16))
	UT = *(*int32)(unsafe.Add(a, uint32(jz)+4))
	mD = UP
	BQ = UT
	BR = UQ
	BS = UR
	BT = US
	goto nh
J:
	Vl = m.G2
	Vm = *(*int32)(unsafe.Add(a, uint32(Vl)))
	*(*int32)(unsafe.Add(a, uint32(Vm))) = tg
	Vn = m.G2
	Vo = m.G2
	Vp = *(*int32)(unsafe.Add(a, uint32(Vo)))
	*(*int32)(unsafe.Add(a, uint32(Vn))) = Vp + 4
	Vq = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(Vq)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = td
	*(*int32)(unsafe.Add(a, uint32(jE)+4)) = te
	*(*int32)(unsafe.Add(a, uint32(jE)+8)) = tf
	*(*int32)(unsafe.Add(a, uint32(jE)+12)) = jC
	*(*int32)(unsafe.Add(a, uint32(jE)+16)) = mF
	Vr = m.G2
	Vs = m.G2
	Vt = *(*int32)(unsafe.Add(a, uint32(Vs)))
	*(*int32)(unsafe.Add(a, uint32(Vr))) = Vt + 20
	B5 = 0
	goto aG
ni:
	UV = m.G2
	UW = m.G2
	UX = *(*int32)(unsafe.Add(a, uint32(UW)))
	*(*int32)(unsafe.Add(a, uint32(UV))) = UX - 4
	UY = m.G2
	UZ = *(*int32)(unsafe.Add(a, uint32(UY)))
	U0 = *(*int32)(unsafe.Add(a, uint32(UZ)))
	mE = U0
	goto nj
nk:
	U2 = m.G0
	BU = U2 - 16
	m.G0 = BU
	BV = mD + 17
	BW = 24
	if uint32(BW) < uint32(BV) {
		goto nE
	}
	ta = BW
nF:
	m.StepsLeft = b - 1
	U3 = Fn4573(m, ta)
	a = m.M
	b = m.StepsLeft
	U4 = *(*int32)(unsafe.Add(a, _consts[3]))
	jA = base.B2i32(U3 == 0)
	jB = ta
	jC = BU
	mF = U4
	goto nl
nE:
	ta = BV
	goto nF
nm:
	if jA != 0 {
		f4 = mD
		B0 = jA
		goto nr
	}
	BX = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(jC)+8)) = BX
	mG = BX
	goto nn
no:
	m.StepsLeft = b - 1
	U7 = Fn4456(m, mG, mF, 5, jB)
	a = m.M
	b = m.StepsLeft
	U8 = m.G1
	if U8 == 1 {
		td = mG
		te = jA
		tf = jB
		tg = 0
		goto J
	}
	jD = U7
	goto np
nq:
	BZ = 0
	*(*uint8)(unsafe.Add(a, uint32(jD+16))) = uint8(BZ)
	*(*int32)(unsafe.Add(a, uint32(jD+12))) = BZ
	B4 = jD
	goto nC
ns:
	B1 = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(jC)+12)) = B1
	mH = B1
	goto nt
nu:
	m.StepsLeft = b - 1
	Vc = Fn4456(m, mH, mF, 8197, 24)
	a = m.M
	b = m.StepsLeft
	B2 = 1
	Vd = m.G1
	if Vd == B2 {
		td = f4
		te = mH
		tf = jB
		tg = B2
		goto J
	}
	f5 = Vc
	goto nv
nw:
	*(*int32)(unsafe.Add(a, uint32(f5+20))) = f4
	*(*int64)(unsafe.Add(a, uint32(f5+12))) = 0
	tb = f5 + 16
	goto nx
ny:
	B3 = 1
	m.StepsLeft = b - 1
	Vg = Fn4611(m, f4, B3)
	a = m.M
	b = m.StepsLeft
	Vh = m.G1
	if Vh == B3 {
		td = f4
		te = f5
		tf = tb
		tg = 2
		goto J
	}
	tc = Vg
	goto nz
nA:
	*(*int32)(unsafe.Add(a, uint32(tb))) = tc
	Vj = 0
	*(*uint8)(unsafe.Add(a, uint32(tc))) = uint8(Vj)
	goto nB
nD:
	m.G0 = jC + 16
	B5 = B4
	goto aG
fc:
	m.StepsLeft = b - 1
	Fn7555(m, mI, bi)
	a = m.M
	b = m.StepsLeft
	Vw = m.G1
	if Vw == 1 {
		c = mB
		d = bQ
		e = ab
		f = U
		g = bi
		h = f3
		i = mI
		j = bR
		k = aC
		l = R
		n = mC
		o = P
		p = ad
		q = O
		r = ae
		s = S
		t = T
		u = af
		v = ag
		w = V
		x = ah
		y = ai
		z = dG
		A = W
		B = aj
		C = X
		D = ak
		E = Y
		F = al
		G = am
		H = an
		I = ao
		J = ap
		K = Z
		L = aq
		N = 44
		goto a
	}
	goto fd
fe:
	B6 = mC
	goto ff
fg:
	f6 = dm + 16
	Vz = int32(*(*uint8)(unsafe.Add(a, uint32(dm)+1)))
	if Vz&32 != 0 {
		goto nG
	}
	th = f6
nH:
	mJ = *(*int32)(unsafe.Add(a, uint32(S)))
	B8 = 0
	B9 = base.B2i32(mJ <= B8)
	if B9 == B8 {
		goto nI
	}
	ti = mJ
	jH = th
	jI = jF
	jJ = B9
nJ:
	jK = bQ - bi
	if bR != 0 {
		gF = ti
		gG = jK
		gH = ab
		gI = U
		gJ = bi
		gK = f6
		gL = ac
		gM = dm
		gN = bR
		gO = jH
		gP = R
		gQ = jI
		gR = P
		gS = ad
		ev = O
		gT = ae
		gU = S
		gV = T
		gW = af
		gX = ag
		gY = V
		gZ = ah
		g0 = ai
		g1 = jJ
		g2 = W
		g3 = aj
		g4 = X
		g5 = ak
		g6 = Y
		g7 = al
		g8 = am
		g9 = an
		ha = ao
		hb = ap
		hc = Z
		hd = aq
		goto i
	}
	if jK != 0 {
		mK = ti
		em = jK
		f7 = bi
		en = f6
		eo = dm
		ep = bR
		eq = jH
		er = jI
		es = jJ
		goto W
	}
	Ci = int32(*(*uint8)(unsafe.Add(a, uint32(dm)+1)))
	Cj = base.B2i32(Ci&32 == 0)
	if Ci&32 == 0 {
		jL = Cj
		jM = jK
		f8 = ab
		f9 = U
		ga = bi
		et = f6
		gb = ac
		eu = dm
		gc = bR
		gd = jH
		ge = R
		gf = jI
		gg = P
		gh = ad
		gi = O
		gj = ae
		gk = S
		gl = T
		gm = af
		gn = ag
		gp = V
		gq = ah
		gr = ai
		gs = jJ
		gt = W
		gu = aj
		gv = X
		gw = ak
		gx = Y
		gy = al
		gz = am
		gA = an
		gB = ao
		gC = ap
		gD = Z
		gE = aq
		goto p
	}
	VD = *(*int32)(unsafe.Add(a, uint32(f6)))
	jL = Cj
	jM = jK
	f8 = ab
	f9 = U
	ga = bi
	et = VD
	gb = ac
	eu = dm
	gc = bR
	gd = jH
	ge = R
	gf = jI
	gg = P
	gh = ad
	gi = O
	gj = ae
	gk = S
	gl = T
	gm = af
	gn = ag
	gp = V
	gq = ah
	gr = ai
	gs = jJ
	gt = W
	gu = aj
	gv = X
	gw = ak
	gx = Y
	gy = al
	gz = am
	gA = an
	gB = ao
	gC = ap
	gD = Z
	gE = aq
	goto p
nG:
	VA = *(*int32)(unsafe.Add(a, uint32(f6)))
	th = VA
	goto nH
nI:
	if mJ < bi {
		goto nK
	}
	jG = bi
nL:
	Ca = 0
	Cb = base.B2i32(jG == Ca)
	if Cb == Ca {
		goto nM
	}
	Ce = jF
	Cf = Cb
nN:
	VC = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = VC + jG
	Cg = *(*int32)(unsafe.Add(a, uint32(S)))
	Ch = Cg - jG
	*(*int32)(unsafe.Add(a, uint32(S))) = Ch
	ti = Ch
	jH = Cg
	jI = Ce
	jJ = Cf
	goto nJ
nK:
	jG = mJ
	goto nL
nM:
	Cc = *(*int32)(unsafe.Add(a, uint32(T)))
	VB = *(*int32)(unsafe.Add(a, uint32(X)))
	Cd = Cc + VB
	base.MemoryCopy(m, th+jF, Cd, jG)
	Ce = Cd
	Cf = Cc
	goto nN
fh:
	Ck = *(*int32)(unsafe.Add(a, uint32(Y)))
	Cl = base.B2i32(Ck < 0)
	if Ck < 0 {
		tq = Cl
		nm = em
		nn = ab
		no = U
		np = f7
		nq = en
		nr = ac
		ns = eo
		nt = ep
		nu = eq
		nv = R
		nw = er
		nx = P
		ny = ad
		nz = O
		nA = ae
		nB = S
		nC = T
		nD = af
		nE = ag
		nF = V
		nG = ah
		nH = ai
		nI = es
		nJ = W
		nK = aj
		nL = X
		nM = ak
		nN = Y
		nO = al
		nP = am
		nQ = an
		nR = ao
		nS = ap
		nT = Z
		nU = aq
		goto fx
	}
	tj = Cl
	goto fi
fj:
	m.StepsLeft = b - 1
	VG = Fn5028(m, U)
	a = m.M
	b = m.StepsLeft
	VH = m.G1
	if VH == 1 {
		c = tj
		d = em
		e = ab
		f = U
		g = f7
		h = en
		i = eo
		j = ep
		k = eq
		l = R
		n = er
		o = P
		p = ad
		q = O
		r = ae
		s = S
		t = T
		u = af
		v = ag
		w = V
		x = ah
		y = ai
		z = es
		A = W
		B = aj
		C = X
		D = ak
		E = Y
		F = al
		G = am
		H = an
		I = ao
		J = ap
		K = Z
		L = aq
		N = 45
		goto a
	}
	mL = VG
	goto fk
fl:
	Cm = base.B2i32(0 <= mL)
	if 0 <= mL {
		Be = Cm
		bQ = em
		Bf = f7
		sR = en
		cB = eo
		jp = ep
		sS = eq
		sT = er
		dG = es
		goto eF
	}
	tk = Cm
	goto fm
fn:
	jU = tk
	hh = em
	hi = ab
	do = U
	dR = 0
	hj = en
	hk = ac
	cF = eo
	hl = ep
	hm = eq
	hn = R
	ho = er
	dS = P
	hp = ad
	hq = O
	hr = ae
	hs = S
	ht = T
	hu = af
	hv = ag
	hw = V
	hx = ah
	hy = ai
	hz = es
	hA = W
	hB = aj
	hC = X
	hD = ak
	hE = Y
	hF = al
	hG = am
	hH = an
	hI = ao
	hJ = ap
	hK = Z
	hL = aq
	goto s
fo:
	VL = *(*int32)(unsafe.Add(a, uint32(eu+12)))
	VM = int32(*(*uint8)(unsafe.Add(a, uint32(et+VL-1))))
	nW = VM
	cR = 0
	bS = f8
	bT = f9
	nX = ga
	jO = et
	b1 = gb
	aH = eu
	jP = gc
	b2 = gd
	bj = ge
	b3 = gf
	b4 = gg
	bJ = gh
	bU = gi
	aL = gj
	b5 = gk
	b6 = gl
	bK = gm
	bL = gn
	b7 = gp
	b8 = gq
	b9 = gr
	ca = gs
	cb = gt
	bM = gu
	cc = gv
	bV = gw
	cd = gx
	bN = gy
	bW = gz
	bX = gA
	ce = gB
	cf = gC
	cg = gD
	ch = gE
	goto X
fq:
	tm = 0
	VO = m.G1
	if VO == 2 {
		goto nO
	}
	Co = tm
	Cp = tm
nP:
	VV = m.G1
	if VV == 2 {
		goto nQ
	}
	Cq = tm
nR:
	V2 = m.G1
	if V2 == 0 {
		goto nS
	}
	to = Co
	tp = Cp
nT:
	V4 = m.G1
	Cs = 0
	if base.B2i32(V4 == Cs)|base.B2i32(Cq == Cs) != 0 {
		goto nU
	}
nV:
	V6 = m.G1
	if V6 == 0 {
		goto nW
	}
aH:
	Wg = m.G1
	if Wg == 1 {
		c = tl
		d = mM
		e = mN
		f = mO
		g = mP
		h = mQ
		i = mS
		j = mT
		k = mU
		l = mV
		n = mW
		o = mX
		p = mY
		q = mZ
		r = m0
		s = m1
		t = m2
		u = m3
		v = m4
		w = m5
		x = m6
		y = m7
		z = m8
		A = m9
		B = na
		C = nb
		D = nc
		E = nd
		F = ne
		G = nf
		H = ng
		I = nh
		J = ni
		K = nj
		L = nk
		N = 46
		goto a
	}
	goto fr
nO:
	VP = m.G2
	VQ = m.G2
	VR = *(*int32)(unsafe.Add(a, uint32(VQ)))
	*(*int32)(unsafe.Add(a, uint32(VP))) = VR - 8
	VS = m.G2
	Cn = *(*int32)(unsafe.Add(a, uint32(VS)))
	VT = *(*int32)(unsafe.Add(a, uint32(Cn)))
	VU = *(*int32)(unsafe.Add(a, uint32(Cn)+4))
	Co = VU
	Cp = VT
	goto nP
nX:
	V7 = m.G2
	V8 = *(*int32)(unsafe.Add(a, uint32(V7)))
	*(*int32)(unsafe.Add(a, uint32(V8))) = 0
	V9 = m.G2
	Wa = m.G2
	Wb = *(*int32)(unsafe.Add(a, uint32(Wa)))
	*(*int32)(unsafe.Add(a, uint32(V9))) = Wb + 4
	Wc = m.G2
	Ct = *(*int32)(unsafe.Add(a, uint32(Wc)))
	*(*int32)(unsafe.Add(a, uint32(Ct))) = tp
	*(*int32)(unsafe.Add(a, uint32(Ct)+4)) = to
	Wd = m.G2
	We = m.G2
	Wf = *(*int32)(unsafe.Add(a, uint32(We)))
	*(*int32)(unsafe.Add(a, uint32(Wd))) = Wf + 8
	goto aH
nQ:
	VW = m.G2
	VX = m.G2
	VY = *(*int32)(unsafe.Add(a, uint32(VX)))
	*(*int32)(unsafe.Add(a, uint32(VW))) = VY - 4
	VZ = m.G2
	V0 = *(*int32)(unsafe.Add(a, uint32(VZ)))
	V1 = *(*int32)(unsafe.Add(a, uint32(V0)))
	Cq = V1
	goto nR
nS:
	V3 = m.G0
	tn = V3 - 16
	m.G0 = tn
	Cr = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(tn)+12)) = Cr
	to = Cr
	tp = tn
	goto nT
nU:
	m.StepsLeft = b - 1
	Fn8081(m, to)
	a = m.M
	b = m.StepsLeft
	V5 = m.G1
	if V5 == 1 {
		goto nX
	}
	goto nV
nW:
	m.G0 = tp + 16
	goto aH
fs:
	Wi = *(*int32)(unsafe.Add(a, _consts[18]))
	nl = Wi
	goto ft
fu:
	m.StepsLeft = b - 1
	Fn3987(m, nl, 17968112, 0)
	a = m.M
	b = m.StepsLeft
	Wk = m.G1
	if Wk == 1 {
		c = nl
		d = mM
		e = mN
		f = mO
		g = mP
		h = mQ
		i = mS
		j = mT
		k = mU
		l = mV
		n = mW
		o = mX
		p = mY
		q = mZ
		r = m0
		s = m1
		t = m2
		u = m3
		v = m4
		w = m5
		x = m6
		y = m7
		z = m8
		A = m9
		B = na
		C = nb
		D = nc
		E = nd
		F = ne
		G = nf
		H = ng
		I = nh
		J = ni
		K = nj
		L = nk
		N = 47
		goto a
	}
	goto fv
fw:
	base.Wasm_trap_unreachable()
	for {
	}
fy:
	tr = 0
	Wn = m.G1
	if Wn == 2 {
		goto nY
	}
	Cv = tr
	Cw = tr
nZ:
	Wu = m.G1
	if Wu == 2 {
		goto n0
	}
	Cx = tr
n1:
	WB = m.G1
	if WB == 0 {
		goto n2
	}
	tt = Cv
	tu = Cw
n3:
	WD = m.G1
	Cz = 0
	if base.B2i32(WD == Cz)|base.B2i32(Cx == Cz) != 0 {
		goto n4
	}
n5:
	WF = m.G1
	if WF == 0 {
		goto n6
	}
aI:
	WP = m.G1
	if WP == 1 {
		c = tq
		d = nm
		e = nn
		f = no
		g = np
		h = nq
		i = ns
		j = nt
		k = nu
		l = nv
		n = nw
		o = nx
		p = ny
		q = nz
		r = nA
		s = nB
		t = nC
		u = nD
		v = nE
		w = nF
		x = nG
		y = nH
		z = nI
		A = nJ
		B = nK
		C = nL
		D = nM
		E = nN
		F = nO
		G = nP
		H = nQ
		I = nR
		J = nS
		K = nT
		L = nU
		N = 48
		goto a
	}
	goto fz
nY:
	Wo = m.G2
	Wp = m.G2
	Wq = *(*int32)(unsafe.Add(a, uint32(Wp)))
	*(*int32)(unsafe.Add(a, uint32(Wo))) = Wq - 8
	Wr = m.G2
	Cu = *(*int32)(unsafe.Add(a, uint32(Wr)))
	Ws = *(*int32)(unsafe.Add(a, uint32(Cu)))
	Wt = *(*int32)(unsafe.Add(a, uint32(Cu)+4))
	Cv = Wt
	Cw = Ws
	goto nZ
n7:
	WG = m.G2
	WH = *(*int32)(unsafe.Add(a, uint32(WG)))
	*(*int32)(unsafe.Add(a, uint32(WH))) = 0
	WI = m.G2
	WJ = m.G2
	WK = *(*int32)(unsafe.Add(a, uint32(WJ)))
	*(*int32)(unsafe.Add(a, uint32(WI))) = WK + 4
	WL = m.G2
	CA = *(*int32)(unsafe.Add(a, uint32(WL)))
	*(*int32)(unsafe.Add(a, uint32(CA))) = tu
	*(*int32)(unsafe.Add(a, uint32(CA)+4)) = tt
	WM = m.G2
	WN = m.G2
	WO = *(*int32)(unsafe.Add(a, uint32(WN)))
	*(*int32)(unsafe.Add(a, uint32(WM))) = WO + 8
	goto aI
n0:
	Wv = m.G2
	Ww = m.G2
	Wx = *(*int32)(unsafe.Add(a, uint32(Ww)))
	*(*int32)(unsafe.Add(a, uint32(Wv))) = Wx - 4
	Wy = m.G2
	Wz = *(*int32)(unsafe.Add(a, uint32(Wy)))
	WA = *(*int32)(unsafe.Add(a, uint32(Wz)))
	Cx = WA
	goto n1
n2:
	WC = m.G0
	ts = WC - 16
	m.G0 = ts
	Cy = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(ts)+12)) = Cy
	tt = Cy
	tu = ts
	goto n3
n4:
	m.StepsLeft = b - 1
	Fn8081(m, tt)
	a = m.M
	b = m.StepsLeft
	WE = m.G1
	if WE == 1 {
		goto n7
	}
	goto n5
n6:
	m.G0 = tu + 16
	goto aI
fA:
	WR = *(*int32)(unsafe.Add(a, _consts[18]))
	nV = WR
	goto fB
fC:
	m.StepsLeft = b - 1
	Fn3987(m, nV, 17968112, 0)
	a = m.M
	b = m.StepsLeft
	WT = m.G1
	if WT == 1 {
		c = nV
		d = nm
		e = nn
		f = no
		g = np
		h = nq
		i = ns
		j = nt
		k = nu
		l = nv
		n = nw
		o = nx
		p = ny
		q = nz
		r = nA
		s = nB
		t = nC
		u = nD
		v = nE
		w = nF
		x = nG
		y = nH
		z = nI
		A = nJ
		B = nK
		C = nL
		D = nM
		E = nN
		F = nO
		G = nP
		H = nQ
		I = nR
		J = nS
		K = nT
		L = nU
		N = 49
		goto a
	}
	goto fD
fE:
	base.Wasm_trap_unreachable()
	for {
	}
fF:
	CB = gF
	goto fG
fH:
	WX = base.B2i32(dn != -1)
	if dn != -1 {
		nW = dn
		cR = ew
		bS = ex
		bT = ey
		nX = WX
		jO = ez
		b1 = eA
		aH = eB
		jP = eC
		b2 = eD
		bj = eE
		b3 = eF
		b4 = eG
		bJ = eH
		bU = eI
		aL = eJ
		b5 = eK
		b6 = eL
		bK = eM
		bL = eN
		b7 = eO
		b8 = eP
		b9 = eQ
		ca = eR
		cb = eS
		bM = eT
		cc = eU
		bV = eV
		cd = eW
		bN = eX
		bW = eY
		bX = eZ
		ce = e0
		cf = e1
		cg = e2
		ch = e3
		goto X
	}
	jU = dn
	hh = ew
	hi = ex
	do = ey
	dR = 0
	hj = ez
	hk = eA
	cF = eB
	hl = eC
	hm = eD
	hn = eE
	ho = eF
	dS = eG
	hp = eH
	hq = eI
	hr = eJ
	hs = eK
	ht = eL
	hu = eM
	hv = eN
	hw = eO
	hx = eP
	hy = eQ
	hz = eR
	hA = eS
	hB = eT
	hC = eU
	hD = eV
	hE = eW
	hF = eX
	hG = eY
	hH = eZ
	hI = e0
	hJ = e1
	hK = e2
	hL = e3
	goto s
fI:
	nY = nW
	goto fJ
fK:
	if nY != 0 {
		he = nY
		e4 = cR
		ci = bS
		hf = nX
		dJ = jO
		cj = jP
		goto r
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(aH+12)))
	W0 = base.B2i32(nZ < aL)
	if nZ < aL {
		he = W0
		e4 = cR
		ci = bS
		hf = nZ
		dJ = jO
		cj = jP
		goto r
	}
	CC = aH + 16
	W1 = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+1)))
	CD = 0
	CE = base.B2i32(W1&32 == CD)
	if CE == CD {
		goto n8
	}
	tv = CC
n9:
	CF = tv + nZ
	cE = tv
	n0 = CF
	jQ = CE
	a8 = bW + CF
	goto fL
n8:
	W2 = *(*int32)(unsafe.Add(a, uint32(CC)))
	tv = W2
	goto n9
fM:
	m.StepsLeft = b - 1
	W4 = Fn7103(m, bj, cE, a8, n0)
	a = m.M
	b = m.StepsLeft
	W5 = m.G1
	if W5 == 1 {
		c = cE
		d = cR
		e = bS
		f = bT
		g = n0
		h = jQ
		i = aH
		j = a8
		k = b2
		l = bj
		n = b3
		o = b4
		p = bJ
		q = bU
		r = aL
		s = b5
		t = b6
		u = bK
		v = bL
		w = b7
		x = b8
		y = b9
		z = ca
		A = cb
		B = bM
		C = cc
		D = bV
		E = cd
		F = bN
		G = bW
		H = bX
		I = ce
		J = cf
		K = cg
		L = ch
		N = 50
		goto a
	}
	n1 = W4
	goto fN
fO:
	W7 = base.B2i32(n1 != a8)
	if n1 != a8 {
		he = cE
		e4 = cR
		ci = bS
		hf = W7
		dJ = jQ
		cj = a8
		goto r
	}
	if bX != 0 {
		jR = jQ
		goto aJ
	}
	CG = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+1)))
	tw = base.B2i32(CG&32 == 0)
	if CG&32 == 0 {
		goto oa
	}
	W8 = *(*int32)(unsafe.Add(a, uint32(bN)))
	CH = W8
ob:
	if CH == bJ {
		jR = tw
		goto aJ
	}
	CI = *(*int32)(unsafe.Add(a, uint32(bL+12)))
	W9 = base.B2i32(aL != CI)
	if aL != CI {
		CS = cE
		tG = cR
		tH = bS
		tI = W9
		tJ = tw
		tK = a8
		goto f1
	}
	jR = tw
aJ:
	if aL != 0 {
		goto oc
	}
od:
	tA = 0
oe:
	if tA != 0 {
		he = cE
		e4 = cR
		ci = bS
		hf = tA
		dJ = jR
		cj = a8
		goto r
	}
	tB = 0
	if bS == tB {
		hg = cE
		dM = cR
		dN = bS
		dO = tB
		dP = jR
		dQ = a8
		goto j
	}
	Xc = base.B2i32(bM == 0)
	if bM == 0 {
		tD = Xc
		tE = bS
		n2 = a8
		goto aK
	}
	Xd = base.B2i32(uint32(a8) <= uint32(cE))
	if uint32(a8) <= uint32(cE) {
		tD = Xd
		tE = bS
		n2 = a8
		goto aK
	}
	tC = a8 - 1
	CM = int32(*(*uint8)(unsafe.Add(a, uint32(tC))))
	Xe = base.B2i32(CM == 13)
	if CM == 13 {
		goto of
	}
	CN = a8
og:
	tD = tC
	tE = Xe
	n2 = CN
aK:
	jS = n2 - cE
	n3 = tD
	n4 = tE
	n5 = tB
	n6 = jR
	n7 = n2
	goto fP
oa:
	CH = bN
	goto ob
oc:
	tx = a8
	ty = bJ
	CJ = aL
oh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Xa = int32(*(*uint8)(unsafe.Add(a, uint32(tx))))
	Xb = int32(*(*uint8)(unsafe.Add(a, uint32(ty))))
	CK = Xa - Xb
	if CK != 0 {
		tA = CK
		goto oe
	}
	tz = 1
	CL = CJ - tz
	if CL != 0 {
		tx = tx + tz
		ty = ty + tz
		CJ = CL
		goto oh
	}
	goto od
of:
	CN = tC
	goto og
fQ:
	m.StepsLeft = b - 1
	Fn7555(m, aH, jS)
	a = m.M
	b = m.StepsLeft
	Xg = m.G1
	if Xg == 1 {
		c = jS
		d = n3
		e = n4
		f = bT
		g = n5
		h = n6
		i = aH
		j = n7
		k = b2
		l = bj
		n = b3
		o = b4
		p = bJ
		q = bU
		r = aL
		s = b5
		t = b6
		u = bK
		v = bL
		w = b7
		x = b8
		y = b9
		z = ca
		A = cb
		B = bM
		C = cc
		D = bV
		E = cd
		F = bN
		G = bW
		H = bX
		I = ce
		J = cf
		K = cg
		L = ch
		N = 51
		goto a
	}
	goto fR
fS:
	if e4 != 0 {
		qb = he
		h8 = e4
		h9 = ci
		fv = bT
		ia = hf
		ib = dJ
		ic = b1
		id = aH
		ie = cj
		ig = b2
		ih = bj
		ii = b3
		ij = b4
		ik = bJ
		il = bU
		im = aL
		in = b5
		io = b6
		ip = bK
		iq = bL
		ir = b7
		is = b8
		it = b9
		iu = ca
		iv = cb
		iw = bM
		ix = cc
		iy = bV
		iz = cd
		iA = bN
		iB = bW
		iC = bX
		fw = ce
		fx = cf
		iD = cg
		iE = ch
		goto Q
	}
	CO = aH + 16
	Xj = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+1)))
	if Xj&32 != 0 {
		goto oi
	}
	tF = CO
oj:
	Xl = *(*int32)(unsafe.Add(a, uint32(aH+12)))
	n8 = tF
	cS = Xl + tF
	dK = 1
	goto fT
oi:
	Xk = *(*int32)(unsafe.Add(a, uint32(CO)))
	tF = Xk
	goto oj
fU:
	m.StepsLeft = b - 1
	Xn = Fn7099(m, bj, n8, cS, cS)
	a = m.M
	b = m.StepsLeft
	Xo = m.G1
	if Xo == 1 {
		c = n8
		d = cS
		e = ci
		f = bT
		g = dK
		h = dJ
		i = aH
		j = cj
		k = b2
		l = bj
		n = b3
		o = b4
		p = bJ
		q = bU
		r = aL
		s = b5
		t = b6
		u = bK
		v = bL
		w = b7
		x = b8
		y = b9
		z = ca
		A = cb
		B = bM
		C = cc
		D = bV
		E = cd
		F = bN
		G = bW
		H = bX
		I = ce
		J = cf
		K = cg
		L = ch
		N = 52
		goto a
	}
	dL = Xn
	goto fV
fW:
	if bV == 0 {
		hg = dL
		dM = cS
		dN = ci
		dO = dK
		dP = dJ
		dQ = cj
		goto j
	}
	CP = base.B2i32(dL == 0)
	if dL == 0 {
		hg = dL
		dM = cS
		dN = ci
		dO = dK
		dP = CP
		dQ = cj
		goto j
	}
	jT = CP
	goto fX
fY:
	m.StepsLeft = b - 1
	Xr = Fn3603(m, dL, cS, bj)
	a = m.M
	b = m.StepsLeft
	Xs = m.G1
	if Xs == 1 {
		c = dL
		d = cS
		e = ci
		f = bT
		g = dK
		h = jT
		i = aH
		j = cj
		k = b2
		l = bj
		n = b3
		o = b4
		p = bJ
		q = bU
		r = aL
		s = b5
		t = b6
		u = bK
		v = bL
		w = b7
		x = b8
		y = b9
		z = ca
		A = cb
		B = bM
		C = cc
		D = bV
		E = cd
		F = bN
		G = bW
		H = bX
		I = ce
		J = cf
		K = cg
		L = ch
		N = 53
		goto a
	}
	n9 = Xr
	goto fZ
f0:
	CQ = base.B2i32(-2 < n9)
	if -2 < n9 {
		hg = CQ
		dM = cS
		dN = ci
		dO = dK
		dP = jT
		dQ = cj
		goto j
	}
	CR = 1
	qb = CQ
	h8 = CR
	h9 = ci
	fv = bT
	ia = dK
	ib = jT
	ic = b1
	id = aH
	ie = cj
	ig = b2
	ih = bj
	ii = b3
	ij = b4
	ik = bJ
	il = bU
	im = aL
	in = b5
	io = b6
	ip = bK
	iq = bL
	ir = b7
	is = b8
	it = b9
	iu = ca
	iv = cb
	iw = bM
	ix = cc
	iy = bV - CR
	iz = cd
	iA = bN
	iB = bW
	iC = bX
	fw = ce
	fx = cf
	iD = cg
	iE = ch
	goto Q
f2:
	Xv = *(*int32)(unsafe.Add(a, _consts[21]))
	oa = Xv
	goto f3
f4:
	m.StepsLeft = b - 1
	Fn3987(m, oa, 16901402, 0)
	a = m.M
	b = m.StepsLeft
	Xx = m.G1
	if Xx == 1 {
		c = oa
		d = tG
		e = tH
		f = bT
		g = tI
		h = tJ
		i = aH
		j = tK
		k = b2
		l = bj
		n = b3
		o = b4
		p = bJ
		q = bU
		r = aL
		s = b5
		t = b6
		u = bK
		v = bL
		w = b7
		x = b8
		y = b9
		z = ca
		A = cb
		B = bM
		C = cc
		D = bV
		E = cd
		F = bN
		G = bW
		H = bX
		I = ce
		J = cf
		K = cg
		L = ch
		N = 54
		goto a
	}
	goto f5
f6:
	base.Wasm_trap_unreachable()
	for {
	}
f7:
	CT = base.B2i32(bK == 0)
	if bK == 0 {
		jU = CT
		hh = dM
		hi = dN
		do = bT
		dR = dO
		hj = dP
		hk = b1
		cF = aH
		hl = dQ
		hm = b2
		hn = bj
		ho = b3
		dS = b4
		hp = bJ
		hq = bU
		hr = aL
		hs = b5
		ht = b6
		hu = bK
		hv = bL
		hw = b7
		hx = b8
		hy = b9
		hz = ca
		hA = cb
		hB = bM
		hC = cc
		hD = bV
		hE = cd
		hF = bN
		hG = bW
		hH = bX
		hI = ce
		hJ = cf
		hK = cg
		hL = ch
		goto s
	}
	tL = CT
	goto f8
f9:
	m.StepsLeft = b - 1
	Fn5039(m, bT)
	a = m.M
	b = m.StepsLeft
	XB = m.G1
	if XB == 1 {
		c = tL
		d = dM
		e = dN
		f = bT
		g = dO
		h = dP
		i = aH
		j = dQ
		k = b2
		l = bj
		n = b3
		o = b4
		p = bJ
		q = bU
		r = aL
		s = b5
		t = b6
		u = bK
		v = bL
		w = b7
		x = b8
		y = b9
		z = ca
		A = cb
		B = bM
		C = cc
		D = bV
		E = cd
		F = bN
		G = bW
		H = bX
		I = ce
		J = cf
		K = cg
		L = ch
		N = 55
		goto a
	}
	goto ga
gb:
	XD = base.B2i32(cF == 2)
	if cF == 2 {
		tW = XD
		tX = do
		tY = dR
		og = cF
		tZ = dS
		goto Y
	}
	XE = *(*int32)(unsafe.Add(a, uint32(do+68)))
	jV = XE
	goto gc
gd:
	CU = XF
	goto ge
gf:
	XG = m.G1
	if base.B2i32(XG == 0)|base.B2i32(hk == 56) != 0 {
		goto ok
	}
	C4 = jV
ol:
	oe = C4
	goto gg
ok:
	tM = 0
	XH = m.G1
	if XH == 2 {
		goto om
	}
	CW = tM
	CX = tM
on:
	XO = m.G1
	if XO == 2 {
		goto oo
	}
	CY = tM
op:
	XV = m.G1
	if XV == 0 {
		goto oq
	}
	ob = CX
or:
	XX = m.G1
	if XX == 0 {
		goto os
	}
	tP = CW
	oc = ob
ot:
	X0 = m.G1
	C0 = 0
	if base.B2i32(X0 == C0)|base.B2i32(CY == C0) != 0 {
		goto ou
	}
	tQ = tP
ov:
	X3 = m.G1
	if X3 == 0 {
		goto ow
	}
	C2 = oc
ox:
	od = C2
K:
	X6 = m.G1
	if X6 == 0 {
		goto oy
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Yg = m.G1
	if Yg == 1 {
		c = jV
		d = hh
		e = hi
		f = do
		g = dR
		h = hj
		i = cF
		j = hl
		k = hm
		l = hn
		n = ho
		o = dS
		p = hp
		q = hq
		r = hr
		s = hs
		t = ht
		u = hu
		v = hv
		w = hw
		x = hx
		y = hy
		z = hz
		A = hA
		B = hB
		C = hC
		D = hD
		E = hE
		F = hF
		G = hG
		H = hH
		I = hI
		J = hJ
		K = hK
		L = hL
		N = 56
		goto a
	}
	C4 = tR
	goto ol
om:
	XI = m.G2
	XJ = m.G2
	XK = *(*int32)(unsafe.Add(a, uint32(XJ)))
	*(*int32)(unsafe.Add(a, uint32(XI))) = XK - 8
	XL = m.G2
	CV = *(*int32)(unsafe.Add(a, uint32(XL)))
	XM = *(*int32)(unsafe.Add(a, uint32(CV)))
	XN = *(*int32)(unsafe.Add(a, uint32(CV)+4))
	CW = XN
	CX = XM
	goto on
oz:
	X7 = m.G2
	X8 = *(*int32)(unsafe.Add(a, uint32(X7)))
	*(*int32)(unsafe.Add(a, uint32(X8))) = 0
	X9 = m.G2
	Ya = m.G2
	Yb = *(*int32)(unsafe.Add(a, uint32(Ya)))
	*(*int32)(unsafe.Add(a, uint32(X9))) = Yb + 4
	Yc = m.G2
	C3 = *(*int32)(unsafe.Add(a, uint32(Yc)))
	*(*int32)(unsafe.Add(a, uint32(C3))) = oc
	*(*int32)(unsafe.Add(a, uint32(C3)+4)) = tP
	Yd = m.G2
	Ye = m.G2
	Yf = *(*int32)(unsafe.Add(a, uint32(Ye)))
	*(*int32)(unsafe.Add(a, uint32(Yd))) = Yf + 8
	tR = 0
	goto L
oo:
	XP = m.G2
	XQ = m.G2
	XR = *(*int32)(unsafe.Add(a, uint32(XQ)))
	*(*int32)(unsafe.Add(a, uint32(XP))) = XR - 4
	XS = m.G2
	XT = *(*int32)(unsafe.Add(a, uint32(XS)))
	XU = *(*int32)(unsafe.Add(a, uint32(XT)))
	CY = XU
	goto op
oq:
	XW = *(*int32)(unsafe.Add(a, _consts[11]))
	ob = XW
	goto or
os:
	if ob != 0 {
		od = ob
		goto K
	}
	tN = *(*int32)(unsafe.Add(a, _consts[12]))
	if !(0 <= tN) {
		tP = tN
		oc = 0
		goto ot
	}
	CZ = tN & 16777215
	XY = *(*int32)(unsafe.Add(a, _consts[13]))
	if CZ < XY {
		goto oA
	}
	tO = 0
oB:
	*(*int32)(unsafe.Add(a, _consts[11])) = tO
	tR = tO
	goto L
oA:
	XZ = *(*int32)(unsafe.Add(a, uint32(CZ<<4)+uint32(_consts[14])))
	tO = XZ
	goto oB
ou:
	m.StepsLeft = b - 1
	X1 = Fn3608(m)
	a = m.M
	b = m.StepsLeft
	X2 = m.G1
	if X2 == 1 {
		goto oz
	}
	tQ = X1
	goto ov
ow:
	if tQ < 0 {
		od = oc
		goto K
	}
	C1 = tQ & 16777215
	X4 = *(*int32)(unsafe.Add(a, _consts[13]))
	if X4 <= C1 {
		od = 0
		goto K
	}
	X5 = *(*int32)(unsafe.Add(a, uint32(C1<<4)+uint32(_consts[14])))
	C2 = X5
	goto ox
oy:
	tR = od
	goto L
gh:
	Yi = m.G1
	if Yi == 2 {
		goto oC
	}
	jW = cF
	jX = oe
oD:
	Yp = m.G1
	if Yp == 2 {
		goto oE
	}
	tS = 0
oF:
	Yw = m.G1
	if jX != 0 {
		goto oG
	}
	C6 = 1
oH:
	if C6 != 0 {
		goto oI
	}
	of = jW
oJ:
	YB = m.G1
	if YB == 0 {
		goto oK
	}
	tU = jX
oL:
	YD = m.G1
	if base.B2i32(YD == 0)|base.B2i32(tS == 1) != 0 {
		goto oM
	}
	Da = of
oN:
	YG = m.G1
	if YG == 0 {
		goto oO
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	YQ = m.G1
	if YQ == 1 {
		c = oe
		d = hh
		e = hi
		f = do
		g = dR
		h = hj
		i = cF
		j = hl
		k = hm
		l = hn
		n = ho
		o = dS
		p = hp
		q = hq
		r = hr
		s = hs
		t = ht
		u = hu
		v = hv
		w = hw
		x = hx
		y = hy
		z = hz
		A = hA
		B = hB
		C = hC
		D = hD
		E = hE
		F = hF
		G = hG
		H = hH
		I = hI
		J = hJ
		K = hK
		L = hL
		N = 57
		goto a
	}
	Df = tV
	goto gi
oC:
	Yj = m.G2
	Yk = m.G2
	Yl = *(*int32)(unsafe.Add(a, uint32(Yk)))
	*(*int32)(unsafe.Add(a, uint32(Yj))) = Yl - 8
	Ym = m.G2
	C5 = *(*int32)(unsafe.Add(a, uint32(Ym)))
	Yn = *(*int32)(unsafe.Add(a, uint32(C5)))
	Yo = *(*int32)(unsafe.Add(a, uint32(C5)+4))
	jW = Yn
	jX = Yo
	goto oD
aL:
	YH = m.G2
	YI = *(*int32)(unsafe.Add(a, uint32(YH)))
	*(*int32)(unsafe.Add(a, uint32(YI))) = Dd
	YJ = m.G2
	YK = m.G2
	YL = *(*int32)(unsafe.Add(a, uint32(YK)))
	*(*int32)(unsafe.Add(a, uint32(YJ))) = YL + 4
	YM = m.G2
	De = *(*int32)(unsafe.Add(a, uint32(YM)))
	*(*int32)(unsafe.Add(a, uint32(De))) = Db
	*(*int32)(unsafe.Add(a, uint32(De)+4)) = Dc
	YN = m.G2
	YO = m.G2
	YP = *(*int32)(unsafe.Add(a, uint32(YO)))
	*(*int32)(unsafe.Add(a, uint32(YN))) = YP + 8
	tV = 0
	goto M
oE:
	Yq = m.G2
	Yr = m.G2
	Ys = *(*int32)(unsafe.Add(a, uint32(Yr)))
	*(*int32)(unsafe.Add(a, uint32(Yq))) = Ys - 4
	Yt = m.G2
	Yu = *(*int32)(unsafe.Add(a, uint32(Yt)))
	Yv = *(*int32)(unsafe.Add(a, uint32(Yu)))
	tS = Yv
	goto oF
oG:
	C6 = Yw
	goto oH
oI:
	Yx = m.G1
	C7 = 0
	if base.B2i32(Yx == C7)|base.B2i32(tS == C7) != 0 {
		goto oP
	}
	tT = jW
oQ:
	YA = m.G1
	if YA == 0 {
		goto oR
	}
	of = tT
	goto oJ
oP:
	C8 = 0
	m.StepsLeft = b - 1
	Yy = Fn3591(m, jW, C8)
	a = m.M
	b = m.StepsLeft
	Yz = m.G1
	if Yz == 1 {
		Db = jW
		Dc = jX
		Dd = C8
		goto aL
	}
	tT = Yy
	goto oQ
oR:
	tV = tT
	goto M
oK:
	YC = *(*int32)(unsafe.Add(a, uint32(jX+68)))
	tU = YC & 16777215
	goto oL
oM:
	m.StepsLeft = b - 1
	YE = Fn3591(m, of, tU)
	a = m.M
	b = m.StepsLeft
	C9 = 1
	YF = m.G1
	if YF == C9 {
		Db = of
		Dc = tU
		Dd = C9
		goto aL
	}
	Da = YE
	goto oN
oO:
	tV = Da
	goto M
gj:
	if og == 2 {
		goto aM
	}
	if tY != 0 {
		goto aM
	}
	Dg = tX + 20
	YS = *(*int32)(unsafe.Add(a, uint32(Dg)))
	*(*int32)(unsafe.Add(a, uint32(Dg))) = YS + 1
aM:
	Dh = og
	goto gk
gl:
	m.G0 = oi + 16
	m.StepsLeft = b
	return oh
}
func Fn5409(m *base.Module, l0 int32, l1 int32) int32 {
	F := m.StepsLeft
	if F < 0 {
		F = base.StepsOut(m, F)
	}
	a := m.M
	var a0, o0, o1, o2, o3, o4, cl, o5, o6, o7, o8, o9, pa, pb, pc, pd int32
	var pe, ct, cE, iP, iQ, cX, iR, iS, cY, cZ, c0, pf, pg, ph, pi, pj int32
	var pk, pl, cF, pm, pn, iT, iU, po, pp, cG, cH, c1, cI, pq, iV, pr int32
	var iW, ps, pt, pu, pv, pw, a1, px, py, pz, pA, pB, pC, pD, pE, pF int32
	var pG, pH, pI, pJ, pK, pL, pM, pN, pO, pP, pQ, pR, pS, pT, pU, pV int32
	var pW, pX, pY, pZ, p0, p1, p2, p3, p4, p5, p6, p7, p8, p9, qa, qb int32
	var qc, iX, iY, iZ, i0, i1, dv, dW, i2, i3, i4, cJ, dX, dY, cK, i5 int32
	var dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee int32
	var ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, qd, qe, qf, qg, qh int32
	var qi, qj, eq, qk, ql, c2, i6, qm, gd, qn, i7, qo, qp, qq, ge, gf int32
	var cL, cM, cu, dw, dx, br, gg, er, dy, qr, i8, gh, qs, i9, ja, qt int32
	var qu, qv, qw, qx, jb, qy, qz, gi, jc, qA, qB, qC, qD, qE, qF, qG int32
	var jd, qH, qI, eX, qJ, gj, gk, qK, je, qL, qM, qN, qO, qP, qQ, qR int32
	var qS, jf, qT, qU, qV, qW, qX, gl, qY, jg, jh, gm, eY, ji, jj, qZ int32
	var dz, eZ, q0, es, q1, q2, q3, q4, q5, c3, q6, q7, q8, q9, ra, rb int32
	var rc, gn, et, gp, jk, jl, e0, e1, rd, re, rf, rg, rh, ri, rj, e2 int32
	var rk, rl, jm, e3, e4, rm, rn, e5, ro, jn, jo, rp, rq, eu, rr, jp int32
	var e6, rs, jq, rt, jr, ru, dA, rv, js, rw, jt, gq, gr, rx, ry, rz int32
	var gs, rA, gt, gu, gv, gw, gx, rB, rC, rD, rE, rF, rG, c4, rH, rI int32
	var rJ, ju, jv, rK, e7, rL, e8, rM, ev, rN, rO, rP, rQ, rR, c5, rS int32
	var rT, rU, rV, rW, rX, rY, gy, ew, gz, jw, jx, e9, fa, rZ, r0, r1 int32
	var r2, r3, r4, r5, fb, r6, r7, jy, fc, fd, r8, r9, fe, sa, jz, jA int32
	var sb, sc, ex, sd, jB, ff, se, jC, sf, jD, sg, dB, sh, jE, si, jF int32
	var gA, gB, sj, sk, sl, gC, sm, gD, gE, gF, gG, gH, sn, so, sp, sq int32
	var sr, ss, c6, st, su, sv, jG, sw, jH, sx, jI, sy, jJ, jK, dC, gI int32
	var jL, fg, gJ, jM, sz, ey, gK, sA, gL, jN, sB, ez, sC, sD, gM, sE int32
	var jO, fh, fi, fj, jP, gN, gO, jQ, jR, sF, jS, jT, sG, ba, sH, sI int32
	var sJ, sK, sL, sM, sN, sO, sP, sQ, sR, sS, sT, sU, sV, sW, sX, sY int32
	var sZ, s0, s1, jU, s2, gP, jV, s3, gQ, jW, jX, jY, jZ, j0, j1, j2 int32
	var j3, j4, j5, j6, j7, j8, j9, ka, kb, kc, kd, ke, kf, kg, kh, ki int32
	var kj, kk, kl, km, kn, ko, kp, kq, kr, G, H, ks, kt, cm, b, eA int32
	var be, I, bj, c, bs, e, J, d, K, L, N, O, P, Q, R, S int32
	var T, U, V, W, f, X, g, h, i, j, k, l, n, o, p, q int32
	var r, s, t, u, v, w, x, y, z, A, B, C, D, E, Y, s4 int32
	var ku, gR, dD, s5, fk, s6, fl, s7, s8, kv, s9, fm, ta, kw, kx, eB int32
	var dE, eC, tb, fn, c7, tc, ky, td, kz, a3, fo, c8, gS, te, tf, cn int32
	var kA, tg, kB, th, ti, dF, kC, kD, tj, fp, kE, kF, gT, eD, gU, tk int32
	var tl, tm, kG, tn, fq, kH, eE, kI, kJ, kK, a9, a6, to, kL, kM, bb int32
	var tp, gV, tq, dG, tr, c9, eF, ts, tt, tu, da, kN, kO, tv, kP, kQ int32
	var tw, gW, tx, ty, cv, tz, gX, kR, tA, tB, cw, tC, kS, tD, kT, tE int32
	var cN, tF, kU, tG, kV, tH, tI, db, kW, kX, tJ, kY, tK, dH, tL, kZ int32
	var gY, k0, tM, tN, k1, fr, gZ, g0, tO, tP, tQ, dc, tR, fs, k2, tS int32
	var k3, k4, g1, ft, k5, g2, k6, k7, g3, fu, k8, k9, dI, fv, fw, la int32
	var tT, lb, bo, lc, ld, bp, le, fx, tU, bq, cx, tV, lf, tW, cy, tX int32
	var tY, cO, tZ, lg, t0, lh, t1, cz, t2, bn, li, lj, t3, t4, lk, fy int32
	var t5, t6, ll, t7, lm, t8, t9, ln, g4, g5, g6, g7, g8, g9, ua, lo int32
	var lp, lq, lr, ls, ha, ub, lt, hb, dJ, fz, cP, dd, fA, uc, ud, ue int32
	var uf, ug, eG, fB, uh, lu, ui, uj, uk, ul, um, lv, un, uo, de, dK int32
	var up, uq, ur, us, ut, uu, uv, lw, uw, lx, ux, uy, ly, uz, uA, uB int32
	var uC, uD, uE, uF, uG, lz, uH, uI, uJ, lA, uK, hc, uL, lB, fC, hd int32
	var uM, uN, uO, lC, uP, fD, he, eH, lD, lE, df, dL, dg, cA, dh, di int32
	var uQ, lF, lG, a7, lH, lI, lJ, fE, lK, uR, lL, lM, uS, lN, lO, a8 int32
	var a4, a5, uT, hf, lP, uU, uV, lQ, lR, eI, bc, uW, uX, co, eJ, uY int32
	var fF, uZ, hg, u0, lS, hh, u1, lT, hi, u2, lU, hj, u3, lV, hk, u4 int32
	var lW, u5, lX, dM, u6, hl, u7, lY, hm, u8, lZ, hn, u9, l2, ho, va int32
	var l3, hp, vb, l4, hq, vc, l5, vd, hr, ve, vf, vg, vh, vi, fG, vj int32
	var vk, vl, vm, dj, l6, fH, fI, vn, vo, vp, vq, vr, vs, vt, l7, vu int32
	var vv, l8, dN, l9, vw, vx, ma, vy, vz, mb, hs, vA, mc, vB, vC, vD int32
	var ht, vE, vF, vG, md, vH, vI, vJ, vK, vL, vM, vN, vO, fJ, vP, vQ int32
	var vR, vS, vT, vU, hu, vV, me, vW, mf, hv, vX, mg, vY, hw, vZ, mh int32
	var v0, hx, v1, mi, v2, hy, v3, mj, v4, hz, v5, mk, v6, hA, v7, ml int32
	var v8, hB, v9, mm, wa, hC, wb, mn, mo, wc, wd, hD, we, hE, wf, mp int32
	var fK, hF, wg, mq, mr, dk, cQ, wh, wi, hG, hH, wj, ms, fL, eK, wk int32
	var mt, mu, mv, hI, wl, hJ, wm, mw, dO, eL, fM, cp, cq, eM, wn, wo int32
	var wp, mx, fN, hK, wq, wr, ws, dl, wt, fO, my, hL, mz, mA, mB, hM int32
	var wu, fP, mC, mD, bf, bk, bd, bg, bh, bi, wv, ww, mE, mF, dm, dP int32
	var cB, bl, cr, cC, wx, cR, wy, mG, wz, mH, wA, cD, fQ, wB, bm, cS int32
	var mI, wC, wD, mJ, eN, wE, mK, wF, mL, mM, dn, mN, wG, mO, wH, wI int32
	var hN, wJ, hO, hP, wK, wL, wM, fR, fS, hQ, fT, fU, wN, wO, wP, mP int32
	var wQ, fV, eO, mQ, mR, mS, mT, mU, ah, ai, aj, ac, aa, Z, ad, ab int32
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, ae, av, aw, af, ax int32
	var ay, az, aA, ag, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, wR, cT, do int32
	var wS, hR, mV, mW, hS, mX, hT, wT, mY, dQ, dp, mZ, dR, dS, dT, dq int32
	var eP, eQ, fW, fX, fY, eR, eS, hU, wU, m0, wV, m1, hV, fZ, f0, hW int32
	var m2, wW, wX, wY, m3, m4, hX, hY, hZ, h0, h1, wZ, m5, m6, m7, m8 int32
	var m9, na, h2, h3, nb, nc, nd, h4, ne, nf, h5, ng, h6, h7, f1, h8 int32
	var nh, ni, h9, ia, eT, ib, nj, ic, id, nk, ie, ig, ih, nl, nm, nn int32
	var no, np, nq, nr, ns, nt, nu, nv, nw, nx, ny, nz, nA, nB, nC, nD int32
	var nE, nF, nG, nH, nI, nJ, nK, ii, w0, w1, nL, nM, nN, f2, f3, nO int32
	var nP, nQ, nR, nS, f4, nT, nU, nV, nW, nX, nY, nZ, n0, n1, n2, w2 int32
	var n3, w3, f5, w4, w5, n4, n5, ij, ik, w6, n6, n7, n8, w7, il, w8 int32
	var n9, oa, ob, w9, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE int32
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU int32
	var bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca int32
	var cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, xa, xb, xc, xd, xe, xf int32
	var a2, xg, xh, xi, im, in, io, ip, iq, ir, is, it, iu, iv, oc, xj int32
	var f6, od, oe, of, og, iw, dU, oh, oi, oj, ok, xk, xl, ix, iy, cU int32
	var xm, ol, om, on, xn, xo, iz, oo, iA, op, f7, iB, xp, oq, iC, or int32
	var os, ot, eU, f8, xq, iD, xr, xs, iE, ou, iF, dr, eV, xt, xu, f9 int32
	var xv, ov, ow, ds, ga, dV, ox, xw, xx, oy, gb, xy, xz, xA, eW, xB int32
	var oz, xC, iG, oA, oB, gc, iH, iI, xD, oC, xE, oD, xF, cV, xG, oE int32
	var oF, oG, xH, iJ, iK, oH, oI, iL, iM, xI, iN, oJ, cW, dt, du, xJ int32
	var iO, xK, oK, xL, oL, xM, oM, oN, oO, xN, oP, oQ, oR, oS, oT, oU int32
	var oV, oW, oX, oY, oZ, xO, xP, xQ, xR, xS, xT, cs, xU, xV, xW int32
	_ = vB
	a0 = 0
	o0 = m.G1
	if o0 == 2 {
		goto L
	}
	ct = l0
	cE = l1
	iP = a0
	iQ = a0
	cX = a0
	iR = a0
	iS = a0
	cY = a0
	cZ = a0
	c0 = a0
M:
	pf = m.G1
	if pf == 2 {
		goto N
	}
	cF = a0
O:
	pm = m.G1
	if pm == 0 {
		goto P
	}
	cG = iP
	cH = iQ
	c1 = iR
	cI = iS
Q:
	pq = m.G1
	if cH != 0 {
		goto R
	}
	iV = 1
S:
	if iV != 0 {
		goto T
	}
	oN = cG
	oO = cI
U:
	xN = m.G1
	if xN == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	o1 = m.G2
	o2 = m.G2
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	*(*int32)(unsafe.Add(a, uint32(o1))) = o3 - 40
	o4 = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(o4)))
	o5 = *(*int32)(unsafe.Add(a, uint32(cl)))
	o6 = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	o7 = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	o8 = *(*int32)(unsafe.Add(a, uint32(cl)+16))
	o9 = *(*int32)(unsafe.Add(a, uint32(cl)+20))
	pa = *(*int32)(unsafe.Add(a, uint32(cl)+24))
	pb = *(*int32)(unsafe.Add(a, uint32(cl)+28))
	pc = *(*int32)(unsafe.Add(a, uint32(cl)+32))
	pd = *(*int32)(unsafe.Add(a, uint32(cl)+36))
	pe = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	ct = o5
	cE = pe
	iP = o6
	iQ = o7
	cX = o8
	iR = pa
	iS = o9
	cY = pb
	cZ = pc
	c0 = pd
	goto M
x:
	xO = m.G2
	xP = *(*int32)(unsafe.Add(a, uint32(xO)))
	*(*int32)(unsafe.Add(a, uint32(xP))) = oZ
	xQ = m.G2
	xR = m.G2
	xS = *(*int32)(unsafe.Add(a, uint32(xR)))
	*(*int32)(unsafe.Add(a, uint32(xQ))) = xS + 4
	xT = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(xT)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = oP
	*(*int32)(unsafe.Add(a, uint32(cs)+4)) = oQ
	*(*int32)(unsafe.Add(a, uint32(cs)+8)) = oR
	*(*int32)(unsafe.Add(a, uint32(cs)+12)) = oS
	*(*int32)(unsafe.Add(a, uint32(cs)+16)) = oT
	*(*int32)(unsafe.Add(a, uint32(cs)+20)) = oV
	*(*int32)(unsafe.Add(a, uint32(cs)+24)) = oU
	*(*int32)(unsafe.Add(a, uint32(cs)+28)) = oW
	*(*int32)(unsafe.Add(a, uint32(cs)+32)) = oX
	*(*int32)(unsafe.Add(a, uint32(cs)+36)) = oY
	xU = m.G2
	xV = m.G2
	xW = *(*int32)(unsafe.Add(a, uint32(xV)))
	*(*int32)(unsafe.Add(a, uint32(xU))) = xW + 40
	m.StepsLeft = F
	return 0
N:
	pg = m.G2
	ph = m.G2
	pi = *(*int32)(unsafe.Add(a, uint32(ph)))
	*(*int32)(unsafe.Add(a, uint32(pg))) = pi - 4
	pj = m.G2
	pk = *(*int32)(unsafe.Add(a, uint32(pj)))
	pl = *(*int32)(unsafe.Add(a, uint32(pk)))
	cF = pl
	goto O
P:
	pn = m.G0
	iT = pn - 16
	m.G0 = iT
	iU = ct + 8
	po = *(*int32)(unsafe.Add(a, uint32(iU)))
	pp = *(*int32)(unsafe.Add(a, uint32(po)))
	cG = 0
	cH = pp & -3
	c1 = iU
	cI = iT
	goto Q
R:
	iV = pq
	goto S
T:
	pr = m.G1
	iW = 0
	if base.B2i32(pr == iW)|base.B2i32(cF == iW) != 0 {
		goto W
	}
	f6 = ct
	od = cE
	oe = cG
	of = cH
	og = cX
	iw = c1
	dU = cI
	oh = cY
	oi = cZ
	oj = c0
	ok = cF
X:
	xk = m.G1
	if xk == 0 {
		goto Y
	}
	iy = od
	cU = oe
Z:
	xm = m.G1
	if xm == 0 {
		goto aa
	}
	iA = iy
	op = of
	f7 = oh
	iB = oj
ab:
	xp = m.G1
	if xp == 0 {
		goto ac
	}
	oq = iw
	iC = oi
ad:
	or = iA
	os = cU
	ot = op
	eU = og
	f8 = oq
ae:
	F--
	if F < 0 {
		F = base.StepsOut(m, F)
	}
	xq = m.G1
	if xq == 0 {
		goto af
	}
	iF = or
	dr = os
	eV = ot
ag:
	xt = m.G1
	if xt == 0 {
		goto ah
	}
	ov = iF
	ow = dr
	ds = eV
ai:
	ga = ov
	dV = ow
	ox = eU
aj:
	F--
	if F < 0 {
		F = base.StepsOut(m, F)
	}
	xw = m.G1
	if xw == 0 {
		goto ak
	}
	gb = ox
al:
	xy = m.G1
	if xy == 0 {
		goto am
	}
	gc = ga
	iH = dV
	iI = gb
an:
	xD = m.G1
	if base.B2i32(xD == 0)|base.B2i32(ok == 1) != 0 {
		goto ao
	}
	cV = iH
ap:
	xG = m.G1
	if xG == 0 {
		goto aq
	}
	oI = gc
	iL = cV
	iM = iI
ar:
	xI = m.G1
	if xI == 0 {
		goto as
	}
	oJ = iL
at:
	cW = oJ
	dt = ds
	du = iM
d:
	xJ = m.G1
	if xJ == 0 {
		goto au
	}
av:
	oK = cW
aw:
	xL = m.G1
	if xL == 0 {
		goto ax
	}
ay:
	oL = oK
az:
	xM = m.G1
	if xM != 0 {
		goto aA
	}
	oM = 1
aB:
	oN = oM
	oO = dU
	goto U
W:
	ps = m.G1
	if ps == 2 {
		goto aC
	}
	iX = a0
	iY = a0
	iZ = a0
	i0 = a0
	i1 = a0
	dv = a0
	dW = a0
	i2 = a0
	i3 = a0
	i4 = a0
	cJ = ct
	dX = a0
	dY = a0
	cK = cE
	i5 = a0
	dZ = a0
	d0 = a0
	d1 = a0
	d2 = a0
	d3 = a0
	d4 = a0
	d5 = a0
	d6 = a0
	d7 = a0
	d8 = a0
	d9 = a0
	ea = a0
	eb = a0
	ec = a0
	ed = a0
	ee = a0
	ef = a0
	eg = a0
	eh = a0
	ei = a0
	ej = a0
	ek = a0
	el = a0
	em = a0
	en = a0
	eo = a0
	ep = a0
aD:
	qd = m.G1
	if qd == 2 {
		goto aE
	}
	eq = a0
aF:
	qk = m.G1
	if qk == 0 {
		goto aG
	}
	cL = iX
	cM = iY
	cu = iZ
	dw = i0
	dx = i1
	br = i2
	gg = i3
	er = i4
	dy = i5
aH:
	qr = m.G1
	if qr == 0 {
		goto aI
	}
	gh = gg
aJ:
	qs = m.G1
	i9 = 0
	if base.B2i32(qs == i9)|base.B2i32(eq == i9) != 0 {
		goto aK
	}
aL:
	qX = m.G1
	if qX == 0 {
		goto aM
	}
	gl = gh
aN:
	qY = m.G1
	if qY == 0 {
		goto aO
	}
	jj = gl
aP:
	qZ = m.G1
	if qZ == 0 {
		goto aQ
	}
	dz = cL
	eZ = jj
aR:
	q0 = m.G1
	if base.B2i32(q0 == 0)|base.B2i32(eq == 1) != 0 {
		goto aS
	}
	e7 = er
aT:
	rL = m.G1
	if rL == 0 {
		goto aU
	}
	e8 = eZ
aV:
	rM = m.G1
	if base.B2i32(rM == 0)|base.B2i32(eq == 2) != 0 {
		goto aW
	}
	jH = e8
aX:
	sx = m.G1
	if sx == 0 {
		goto aY
	}
	jJ = dx
	jK = dv
aZ:
	dC = dz
	gI = jJ
	jL = jK
	fg = jH
	gJ = e7
	jM = dY
a0:
	sz = m.G1
	if sz == 0 {
		goto a1
	}
	jP = dC
	gN = fg
	gO = gJ
	jQ = dX
	jR = jM
a2:
	sF = m.G1
	if sF == 0 {
		goto a3
	}
	jW = jP
	jX = cM
	jY = gO
	jZ = jQ
	j0 = dy
	j1 = dZ
	j2 = d0
	j3 = d1
	j4 = d2
	j5 = d3
	j6 = d4
	j7 = d5
	j8 = d6
	j9 = d7
	ka = d8
	kb = d9
	kc = ea
	kd = eb
	ke = ec
	kf = ed
	kg = ee
	kh = ef
	ki = eg
	kj = eh
	kk = ei
	kl = ej
	km = ek
	kn = el
	ko = em
	kp = en
	kq = eo
	kr = ep
a4:
	G = ct
	H = cE
	ks = jW
	kt = jX
	cm = cu
	b = dw
	eA = gI
	be = jL
	I = cG
	bj = dW
	c = br
	bs = gN
	e = jY
	J = cH
	d = cJ
	K = eq
	L = cX
	N = c1
	O = jZ
	P = cI
	Q = jR
	R = cY
	S = cK
	T = j0
	U = cZ
	V = c0
	W = cF
	f = j1
	X = j2
	g = j3
	h = j4
	i = j5
	j = j6
	k = j7
	l = j8
	n = j9
	o = ka
	p = kb
	q = kc
	r = kd
	s = ke
	t = kf
	u = kg
	v = kh
	w = ki
	x = kj
	y = kk
	z = kl
	A = km
	B = kn
	C = ko
	D = kp
	E = kq
	Y = kr
a5:
	F--
	if F < 0 {
		F = base.StepsOut(m, F)
	}
	s4 = m.G1
	if s4 == 0 {
		goto a6
	}
	gR = ks
	dD = kt
a7:
	s5 = m.G1
	if s5 == 0 {
		goto a8
	}
	fk = gR
a9:
	s6 = m.G1
	if s6 == 0 {
		goto ba
	}
	fl = fk
bb:
	s7 = m.G1
	if base.B2i32(s7 == 0)|base.B2i32(K == 3) != 0 {
		goto bc
	}
bd:
	kv = fl
be:
	s9 = m.G1
	if s9 != 0 {
		goto bf
	}
	fm = base.B2i32(g == 0)
bg:
	ta = m.G1
	if ta == 0 {
		goto bh
	}
	eB = fm
	dE = dD
	eC = eA
bi:
	tb = m.G1
	if tb == 0 {
		goto bj
	}
	a3 = eB
	fo = dE
	c8 = cm
	gS = eC
bk:
	te = m.G1
	if te == 0 {
		goto bl
	}
	gT = fo
	eD = c8
	gU = gS
bm:
	tk = m.G1
	if base.B2i32(tk == 0)|base.B2i32(K == 4) != 0 {
		goto bn
	}
	kG = gT
bo:
	tn = m.G1
	if tn == 0 {
		goto bp
	}
	kK = kG
	a9 = eD
	a6 = gU
bq:
	to = m.G1
	if to == 0 {
		goto br
	}
	kM = kK
	bb = bj
bs:
	tp = m.G1
	if tp == 0 {
		goto bt
	}
	fr = kM
	gZ = a9
	g0 = be
bu:
	tO = m.G1
	if base.B2i32(tO == 0)|base.B2i32(K == 5) != 0 {
		goto bv
	}
	dc = gZ
bw:
	tR = m.G1
	if tR == 0 {
		goto bx
	}
	dI = fr
	fv = dc
	fw = g0
	la = bb
by:
	tT = m.G1
	if tT == 0 {
		goto bz
	}
	bo = a3
	lc = dI
	ld = fv
	bp = a6
	le = fw
	fx = la
bA:
	tU = m.G1
	if tU == 0 {
		goto bB
	}
	g4 = bo
	g5 = lc
	g6 = ld
	g7 = bp
	g8 = le
	g9 = fx
bC:
	ua = m.G1
	if ua == 0 {
		goto bD
	}
	lo = g4
	lp = g5
	lq = g6
	lr = g7
	ls = g8
	ha = g9
bE:
	ub = m.G1
	if ub != 0 {
		goto bF
	}
	lt = int32(uint32(ha) >> 17)
bG:
	hb = lo
	dJ = lp
	fz = lr
	cP = ls
	dd = ha
	fA = lt
bH:
	uc = m.G1
	if uc == 0 {
		goto bI
	}
	eG = hb
	fB = fA
bJ:
	uh = m.G1
	if base.B2i32(uh == 0)|base.B2i32(K == 6) != 0 {
		goto bK
	}
	hc = fB
bL:
	uL = m.G1
	if uL == 0 {
		goto bM
	}
	fC = eG
	hd = fz
bN:
	uM = m.G1
	if base.B2i32(uM == 0)|base.B2i32(K == 7) != 0 {
		goto bO
	}
	lC = fC
bP:
	uP = m.G1
	if uP == 0 {
		goto bQ
	}
	df = lC
	dL = dJ
	dg = hc
	cA = hd
	dh = cP
	di = dd
f:
	uQ = m.G1
	if uQ == 0 {
		goto bR
	}
	lG = dL
bS:
	a7 = df
	lH = lG
	lI = dg
	lJ = cA
	fE = dh
	lK = di
bT:
	uR = m.G1
	if uR == 0 {
		goto bU
	}
	lO = lH
	a8 = lI
	a4 = lJ
	a5 = lK
bV:
	uT = m.G1
	if uT == 0 {
		goto bW
	}
	eI = lO
	bc = fE
bX:
	uW = m.G1
	if uW == 0 {
		goto bY
	}
	dM = eI
bZ:
	u6 = m.G1
	if u6 == 0 {
		goto b0
	}
b1:
	vd = m.G1
	if base.B2i32(vd == 0)|base.B2i32(K == 8) != 0 {
		goto b2
	}
b3:
	vT = m.G1
	if vT == 0 {
		ah = G
		ai = H
		aj = a7
		ac = dM
		aa = a8
		Z = b
		ad = a4
		ab = bc
		ak = I
		al = a5
		am = c
		an = e
		ao = J
		ap = d
		aq = K
		ar = L
		as = N
		at = O
		au = P
		ae = Q
		av = R
		aw = S
		af = T
		ax = U
		ay = V
		az = W
		aA = f
		ag = X
		aB = g
		aC = h
		aD = i
		aE = j
		aF = k
		aG = l
		aH = n
		aI = o
		aJ = p
		aK = q
		aL = r
		aM = s
		aN = t
		aO = u
		aP = v
		aQ = w
		aR = x
		aS = y
		aT = z
		aU = A
		aV = B
		aW = C
		aX = D
		aY = E
		aZ = Y
		goto a
	}
b4:
	vU = m.G1
	if vU == 0 {
		goto b5
	}
b6:
	vW = m.G1
	if vW == 0 {
		goto b7
	}
b8:
	vY = m.G1
	if vY == 0 {
		goto b9
	}
ca:
	v0 = m.G1
	if v0 == 0 {
		goto cb
	}
cc:
	v2 = m.G1
	if v2 == 0 {
		goto cd
	}
ce:
	v4 = m.G1
	if v4 == 0 {
		goto cf
	}
cg:
	v6 = m.G1
	if v6 == 0 {
		goto ch
	}
ci:
	v8 = m.G1
	if v8 == 0 {
		goto cj
	}
ck:
	wa = m.G1
	if wa == 0 {
		goto cl
	}
	mo = dM
cm:
	wc = m.G1
	if wc == 0 {
		goto cn
	}
	fK = mo
	hF = bc
co:
	wg = m.G1
	if wg == 0 {
		goto cp
	}
	mr = fK
cq:
	dk = mr
	cQ = hF
g:
	wh = m.G1
	if wh == 0 {
		goto cr
	}
	hG = dk
	hH = cQ
y:
	wj = m.G1
	if wj != 0 {
		goto cs
	}
	ms = int32(uint32(a4)>>4) & 8191
ct:
	fL = ms
	eK = hH
z:
	wk = m.G1
	if wk == 0 {
		goto cu
	}
	mv = fL
	hI = eK
cv:
	wl = m.G1
	if wl == 0 {
		goto cw
	}
	dO = a7
	eL = mv
	fM = a8
	cp = a4
	cq = hI
	eM = a5
A:
	wn = m.G1
	if wn == 0 {
		goto cx
	}
	fN = eL
	hK = fM
cy:
	wq = m.G1
	if base.B2i32(wq == 0)|base.B2i32(K == 9) != 0 {
		goto cz
	}
	dl = hK
cA:
	wt = m.G1
	if wt == 0 {
		goto cB
	}
	bf = dO
	bk = fN
	bd = dl
	bg = cp
	bh = cq
	bi = eM
b:
	wv = m.G1
	if wv == 0 {
		goto cC
	}
	mF = bk
cD:
	dm = bf
	dP = mF
	cB = bd
	bl = bg
	cr = bh
	cC = bi
h:
	wx = m.G1
	if wx == 0 {
		goto cE
	}
	fR = dm
	fS = dP
	hQ = cB
	fT = cr
	fU = cC
cF:
	wN = m.G1
	if base.B2i32(wN == 0)|base.B2i32(K == 10) != 0 {
		goto cG
	}
	mP = fR
cH:
	wQ = m.G1
	if wQ == 0 {
		goto cI
	}
	mS = mP
	mT = fS
	mU = hQ
cJ:
	ah = G
	ai = H
	aj = mS
	ac = mT
	aa = mU
	Z = b
	ad = bl
	ab = fT
	ak = I
	al = fU
	am = c
	an = e
	ao = J
	ap = d
	aq = K
	ar = L
	as = N
	at = O
	au = P
	ae = Q
	av = R
	aw = S
	af = T
	ax = U
	ay = V
	az = W
	aA = f
	ag = X
	aB = g
	aC = h
	aD = i
	aE = j
	aF = k
	aG = l
	aH = n
	aI = o
	aJ = p
	aK = q
	aL = r
	aM = s
	aN = t
	aO = u
	aP = v
	aQ = w
	aR = x
	aS = y
	aT = z
	aU = A
	aV = B
	aW = C
	aX = D
	aY = E
	aZ = Y
a:
	wR = m.G1
	if wR == 0 {
		goto cK
	}
	m5 = aj
	m6 = ac
	m7 = aa
	m8 = ad
	m9 = ab
	na = bs
cL:
	h2 = ah
	h3 = ai
	nb = m5
	nc = m6
	nd = m7
	h4 = Z
	ne = m8
	nf = m9
	h5 = ak
	ng = al
	h6 = am
	h7 = na
	f1 = an
	h8 = ao
	nh = ap
	ni = aq
	h9 = ar
	ia = as
	eT = at
	ib = au
	nj = ae
	ic = av
	id = aw
	nk = af
	ie = ax
	ig = ay
	ih = az
	nl = aA
	nm = ag
	nn = aB
	no = aC
	np = aD
	nq = aE
	nr = aF
	ns = aG
	nt = aH
	nu = aI
	nv = aJ
	nw = aK
	nx = aL
	ny = aM
	nz = aN
	nA = aO
	nB = aP
	nC = aQ
	nD = aR
	nE = aS
	nF = aT
	nG = aU
	nH = aV
	nI = aW
	nJ = aX
	nK = aY
	ii = aZ
cM:
	w0 = m.G1
	if w0 == 0 {
		goto cN
	}
cO:
	nQ = h2
	nR = h3
	nS = h5
	f4 = h6
	nT = h7
	nU = h8
	nV = h9
	nW = ia
	nX = ib
	nY = ic
	nZ = id
	n0 = ie
	n1 = ig
	n2 = ih
cP:
	w2 = m.G1
	if w2 == 0 {
		goto cQ
	}
cR:
	im = nQ
	in = nR
	io = nS
	ip = nU
	iq = nV
	ir = nW
	is = nX
	it = nY
	iu = n0
	iv = n1
	oc = n2
cS:
	xj = m.G1
	if xj == 1 {
		oP = im
		oQ = in
		oR = io
		oS = ip
		oT = iq
		oU = ir
		oV = is
		oW = it
		oX = iu
		oY = iv
		oZ = 0
		goto x
	}
	f6 = im
	od = in
	oe = io
	of = ip
	og = iq
	iw = ir
	dU = is
	oh = it
	oi = iu
	oj = iv
	ok = oc
	goto X
aC:
	pt = m.G2
	pu = m.G2
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	*(*int32)(unsafe.Add(a, uint32(pt))) = pv - 168
	pw = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(pw)))
	px = *(*int32)(unsafe.Add(a, uint32(a1)))
	py = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	pz = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	pA = *(*int32)(unsafe.Add(a, uint32(a1)+20))
	pB = *(*int32)(unsafe.Add(a, uint32(a1)+24))
	pC = *(*int32)(unsafe.Add(a, uint32(a1)+28))
	pD = *(*int32)(unsafe.Add(a, uint32(a1)+32))
	pE = *(*int32)(unsafe.Add(a, uint32(a1)+36))
	pF = *(*int32)(unsafe.Add(a, uint32(a1)+40))
	pG = *(*int32)(unsafe.Add(a, uint32(a1)+44))
	pH = *(*int32)(unsafe.Add(a, uint32(a1)+48))
	pI = *(*int32)(unsafe.Add(a, uint32(a1)+52))
	pJ = *(*int32)(unsafe.Add(a, uint32(a1)+56))
	pK = *(*int32)(unsafe.Add(a, uint32(a1)+60))
	pL = *(*int32)(unsafe.Add(a, uint32(a1)+64))
	pM = *(*int32)(unsafe.Add(a, uint32(a1)+68))
	pN = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	pO = *(*int32)(unsafe.Add(a, uint32(a1)+76))
	pP = *(*int32)(unsafe.Add(a, uint32(a1)+80))
	pQ = *(*int32)(unsafe.Add(a, uint32(a1)+84))
	pR = *(*int32)(unsafe.Add(a, uint32(a1)+88))
	pS = *(*int32)(unsafe.Add(a, uint32(a1)+92))
	pT = *(*int32)(unsafe.Add(a, uint32(a1)+96))
	pU = *(*int32)(unsafe.Add(a, uint32(a1)+100))
	pV = *(*int32)(unsafe.Add(a, uint32(a1)+104))
	pW = *(*int32)(unsafe.Add(a, uint32(a1)+108))
	pX = *(*int32)(unsafe.Add(a, uint32(a1)+112))
	pY = *(*int32)(unsafe.Add(a, uint32(a1)+116))
	pZ = *(*int32)(unsafe.Add(a, uint32(a1)+120))
	p0 = *(*int32)(unsafe.Add(a, uint32(a1)+124))
	p1 = *(*int32)(unsafe.Add(a, uint32(a1)+128))
	p2 = *(*int32)(unsafe.Add(a, uint32(a1)+132))
	p3 = *(*int32)(unsafe.Add(a, uint32(a1)+136))
	p4 = *(*int32)(unsafe.Add(a, uint32(a1)+140))
	p5 = *(*int32)(unsafe.Add(a, uint32(a1)+144))
	p6 = *(*int32)(unsafe.Add(a, uint32(a1)+148))
	p7 = *(*int32)(unsafe.Add(a, uint32(a1)+152))
	p8 = *(*int32)(unsafe.Add(a, uint32(a1)+156))
	p9 = *(*int32)(unsafe.Add(a, uint32(a1)+160))
	qa = *(*int32)(unsafe.Add(a, uint32(a1)+164))
	qb = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	qc = *(*int32)(unsafe.Add(a, uint32(a1)+16))
	iX = py
	iY = pz
	iZ = qc
	i0 = pA
	i1 = pB
	dv = pC
	dW = pD
	i2 = pE
	i3 = pF
	i4 = pG
	cJ = px
	dX = pH
	dY = pI
	cK = qb
	i5 = pJ
	dZ = pK
	d0 = pL
	d1 = pM
	d2 = pN
	d3 = pO
	d4 = pP
	d5 = pQ
	d6 = pR
	d7 = pS
	d8 = pT
	d9 = pU
	ea = pV
	eb = pW
	ec = pX
	ed = pY
	ee = pZ
	ef = p0
	eg = p1
	eh = p2
	ei = p3
	ej = p4
	ek = p5
	el = p6
	em = p7
	en = p8
	eo = p9
	ep = qa
	goto aD
c:
	xa = m.G2
	xb = *(*int32)(unsafe.Add(a, uint32(xa)))
	*(*int32)(unsafe.Add(a, uint32(xb))) = ck
	xc = m.G2
	xd = m.G2
	xe = *(*int32)(unsafe.Add(a, uint32(xd)))
	*(*int32)(unsafe.Add(a, uint32(xc))) = xe + 4
	xf = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(xf)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = bH
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = bv
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = bw
	*(*int32)(unsafe.Add(a, uint32(a2)+16)) = bx
	*(*int32)(unsafe.Add(a, uint32(a2)+20)) = by
	*(*int32)(unsafe.Add(a, uint32(a2)+24)) = bz
	*(*int32)(unsafe.Add(a, uint32(a2)+28)) = bA
	*(*int32)(unsafe.Add(a, uint32(a2)+32)) = bC
	*(*int32)(unsafe.Add(a, uint32(a2)+36)) = bD
	*(*int32)(unsafe.Add(a, uint32(a2)+40)) = bE
	*(*int32)(unsafe.Add(a, uint32(a2)+44)) = bF
	*(*int32)(unsafe.Add(a, uint32(a2)+48)) = bK
	*(*int32)(unsafe.Add(a, uint32(a2)+52)) = bM
	*(*int32)(unsafe.Add(a, uint32(a2)+56)) = bP
	*(*int32)(unsafe.Add(a, uint32(a2)+60)) = bT
	*(*int32)(unsafe.Add(a, uint32(a2)+64)) = bU
	*(*int32)(unsafe.Add(a, uint32(a2)+68)) = bV
	*(*int32)(unsafe.Add(a, uint32(a2)+72)) = bW
	*(*int32)(unsafe.Add(a, uint32(a2)+76)) = bX
	*(*int32)(unsafe.Add(a, uint32(a2)+80)) = bY
	*(*int32)(unsafe.Add(a, uint32(a2)+84)) = bZ
	*(*int32)(unsafe.Add(a, uint32(a2)+88)) = b0
	*(*int32)(unsafe.Add(a, uint32(a2)+92)) = b1
	*(*int32)(unsafe.Add(a, uint32(a2)+96)) = b2
	*(*int32)(unsafe.Add(a, uint32(a2)+100)) = b3
	*(*int32)(unsafe.Add(a, uint32(a2)+104)) = b4
	*(*int32)(unsafe.Add(a, uint32(a2)+108)) = b5
	*(*int32)(unsafe.Add(a, uint32(a2)+112)) = b6
	*(*int32)(unsafe.Add(a, uint32(a2)+116)) = b7
	*(*int32)(unsafe.Add(a, uint32(a2)+120)) = b8
	*(*int32)(unsafe.Add(a, uint32(a2)+124)) = b9
	*(*int32)(unsafe.Add(a, uint32(a2)+128)) = ca
	*(*int32)(unsafe.Add(a, uint32(a2)+132)) = cb
	*(*int32)(unsafe.Add(a, uint32(a2)+136)) = cc
	*(*int32)(unsafe.Add(a, uint32(a2)+140)) = cd
	*(*int32)(unsafe.Add(a, uint32(a2)+144)) = ce
	*(*int32)(unsafe.Add(a, uint32(a2)+148)) = cf
	*(*int32)(unsafe.Add(a, uint32(a2)+152)) = cg
	*(*int32)(unsafe.Add(a, uint32(a2)+156)) = ch
	*(*int32)(unsafe.Add(a, uint32(a2)+160)) = ci
	*(*int32)(unsafe.Add(a, uint32(a2)+164)) = cj
	xg = m.G2
	xh = m.G2
	xi = *(*int32)(unsafe.Add(a, uint32(xh)))
	*(*int32)(unsafe.Add(a, uint32(xg))) = xi + 168
	im = bt
	in = bu
	io = bB
	ip = bG
	iq = bI
	ir = bJ
	is = bL
	it = bN
	iu = bQ
	iv = bR
	oc = bS
	goto cS
aE:
	qe = m.G2
	qf = m.G2
	qg = *(*int32)(unsafe.Add(a, uint32(qf)))
	*(*int32)(unsafe.Add(a, uint32(qe))) = qg - 4
	qh = m.G2
	qi = *(*int32)(unsafe.Add(a, uint32(qh)))
	qj = *(*int32)(unsafe.Add(a, uint32(qi)))
	eq = qj
	goto aF
aG:
	ql = m.G0
	c2 = ql - 112
	m.G0 = c2
	i6 = 4
	qm = *(*int32)(unsafe.Add(a, uint32(cK+i6)))
	gd = *(*int32)(unsafe.Add(a, uint32(cJ+i6)))
	qn = int32(*(*uint8)(unsafe.Add(a, uint32(gd+85))))
	i7 = *(*int32)(unsafe.Add(a, uint32(cJ+8)))
	qo = *(*int32)(unsafe.Add(a, uint32(i7+100)))
	qp = int32(*(*uint16)(unsafe.Add(a, uint32(qo))))
	qq = int32(*(*uint8)(unsafe.Add(a, uint32(gd+84))))
	ge = *(*int32)(unsafe.Add(a, uint32(i7+68)))
	gf = 0
	*(*int32)(unsafe.Add(a, uint32(c2)+108)) = gf
	*(*int32)(unsafe.Add(a, uint32(c2)+104)) = gf
	*(*int32)(unsafe.Add(a, uint32(c2)+92)) = gf
	*(*int32)(unsafe.Add(a, uint32(c2)+88)) = ge
	cL = ge
	cM = qq
	cu = qp
	dw = qm
	dx = gd
	br = c2
	gg = c2
	er = base.B2i32(uint32(ge) < 256)
	dy = qn
	goto aH
aI:
	if er != 0 {
		gl = gg
		goto aN
	}
	i8 = base.B2i32(uint32(cL) < 1073741824)
	if uint32(cL) < 1073741824 {
		jj = i8
		goto aP
	}
	gh = i8
	goto aJ
aK:
	ja = 0
	qt = m.G1
	if qt == 2 {
		goto cT
	}
	gi = cL
	jc = ja
cU:
	qA = m.G1
	if qA == 2 {
		goto cV
	}
	jd = ja
cW:
	qH = m.G1
	if qH == 0 {
		goto cX
	}
	gj = gi
	gk = jc
cY:
	qK = m.G1
	je = 0
	if base.B2i32(qK == je)|base.B2i32(jd == je) != 0 {
		goto cZ
	}
c0:
	qM = m.G1
	if qM == 0 {
		goto c1
	}
c2:
	qW = m.G1
	if qW == 1 {
		bt = ct
		bu = cE
		bv = cL
		bw = cM
		bx = cu
		by = dw
		bz = dx
		bA = dv
		bB = cG
		bC = dW
		bD = br
		bE = gh
		bF = er
		bG = cH
		bH = cJ
		bI = cX
		bJ = c1
		bK = dX
		bL = cI
		bM = dY
		bN = cY
		bO = cK
		bP = dy
		bQ = cZ
		bR = c0
		bS = cF
		bT = dZ
		bU = d0
		bV = d1
		bW = d2
		bX = d3
		bY = d4
		bZ = d5
		b0 = d6
		b1 = d7
		b2 = d8
		b3 = d9
		b4 = ea
		b5 = eb
		b6 = ec
		b7 = ed
		b8 = ee
		b9 = ef
		ca = eg
		cb = eh
		cc = ei
		cd = ej
		ce = ek
		cf = el
		cg = em
		ch = en
		ci = eo
		cj = ep
		ck = 0
		goto c
	}
	goto aL
cT:
	qu = m.G2
	qv = m.G2
	qw = *(*int32)(unsafe.Add(a, uint32(qv)))
	*(*int32)(unsafe.Add(a, uint32(qu))) = qw - 8
	qx = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(qx)))
	qy = *(*int32)(unsafe.Add(a, uint32(jb)))
	qz = *(*int32)(unsafe.Add(a, uint32(jb)+4))
	gi = qy
	jc = qz
	goto cU
c3:
	qN = m.G2
	qO = *(*int32)(unsafe.Add(a, uint32(qN)))
	*(*int32)(unsafe.Add(a, uint32(qO))) = 0
	qP = m.G2
	qQ = m.G2
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	*(*int32)(unsafe.Add(a, uint32(qP))) = qR + 4
	qS = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(qS)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = gj
	*(*int32)(unsafe.Add(a, uint32(jf)+4)) = gk
	qT = m.G2
	qU = m.G2
	qV = *(*int32)(unsafe.Add(a, uint32(qU)))
	*(*int32)(unsafe.Add(a, uint32(qT))) = qV + 8
	goto c2
cV:
	qB = m.G2
	qC = m.G2
	qD = *(*int32)(unsafe.Add(a, uint32(qC)))
	*(*int32)(unsafe.Add(a, uint32(qB))) = qD - 4
	qE = m.G2
	qF = *(*int32)(unsafe.Add(a, uint32(qE)))
	qG = *(*int32)(unsafe.Add(a, uint32(qF)))
	jd = qG
	goto cW
cX:
	qI = m.G0
	eX = qI - 16
	m.G0 = eX
	*(*int32)(unsafe.Add(a, uint32(eX))) = gi
	*(*int32)(unsafe.Add(a, uint32(eX)+4)) = 4
	qJ = *(*int32)(unsafe.Add(a, _consts[20]))
	gj = qJ
	gk = eX
	goto cY
cZ:
	m.StepsLeft = F - 1
	Fn3987(m, gj, 16958565, gk)
	a = m.M
	F = m.StepsLeft
	qL = m.G1
	if qL == 1 {
		goto c3
	}
	goto c0
c1:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	jg = 0
	*(*int32)(unsafe.Add(a, uint32(br)+108)) = jg
	jh = cL << 2
	gm = (jh + 15) & -16
	eY = gl - gm
	m.G0 = eY
	*(*int32)(unsafe.Add(a, uint32(br)+104)) = jg
	*(*int32)(unsafe.Add(a, uint32(br)+96)) = eY
	ji = eY - gm
	m.G0 = ji
	dC = jh
	gI = dx
	jL = dv
	fg = ji
	gJ = eY
	jM = gm
	goto a0
aQ:
	dz = cL << 2
	eZ = br + 108
	goto aR
aS:
	es = 0
	q1 = m.G1
	if q1 == 2 {
		goto c4
	}
	gn = eZ
	et = dz
	gp = 1
	jk = es
	jl = es
	e0 = es
	e1 = es
c5:
	rd = m.G1
	if rd == 2 {
		goto c6
	}
	e2 = es
c7:
	rk = m.G1
	if rk == 0 {
		goto c8
	}
	e3 = jk
	e4 = jl
c9:
	rm = m.G1
	if rm == 0 {
		goto da
	}
	e5 = gn
db:
	ro = m.G1
	jn = 0
	if base.B2i32(ro == jn)|base.B2i32(e2 == jn) != 0 {
		goto dc
	}
dd:
	rq = m.G1
	if rq == 0 {
		goto de
	}
	eu = e5
df:
	rr = m.G1
	if rr == 0 {
		goto dg
	}
	e6 = e3
dh:
	rs = m.G1
	if base.B2i32(rs == 0)|base.B2i32(e2 == 1) != 0 {
		goto di
	}
	dA = e6
dj:
	rv = m.G1
	if rv == 0 {
		goto dk
	}
	gq = e0
	gr = e1
dl:
	rx = m.G1
	if base.B2i32(rx == 0)|base.B2i32(e2 == 2) != 0 {
		goto dm
	}
	gs = eu
dn:
	rA = m.G1
	if rA == 0 {
		goto do
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	jv = 1
	rK = m.G1
	if rK == jv {
		bt = ct
		bu = cE
		bv = dz
		bw = cM
		bx = cu
		by = dw
		bz = dx
		bA = dv
		bB = cG
		bC = dW
		bD = br
		bE = eZ
		bF = er
		bG = cH
		bH = cJ
		bI = cX
		bJ = c1
		bK = dX
		bL = cI
		bM = dY
		bN = cY
		bO = cK
		bP = dy
		bQ = cZ
		bR = c0
		bS = cF
		bT = dZ
		bU = d0
		bV = d1
		bW = d2
		bX = d3
		bY = d4
		bZ = d5
		b0 = d6
		b1 = d7
		b2 = d8
		b3 = d9
		b4 = ea
		b5 = eb
		b6 = ec
		b7 = ed
		b8 = ee
		b9 = ef
		ca = eg
		cb = eh
		cc = ei
		cd = ej
		ce = ek
		cf = el
		cg = em
		ch = en
		ci = eo
		cj = ep
		ck = jv
		goto c
	}
	e7 = ju
	goto aT
c4:
	q2 = m.G2
	q3 = m.G2
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)))
	*(*int32)(unsafe.Add(a, uint32(q2))) = q4 - 28
	q5 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(q5)))
	q6 = *(*int32)(unsafe.Add(a, uint32(c3)))
	q7 = *(*int32)(unsafe.Add(a, uint32(c3)+8))
	q8 = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	q9 = *(*int32)(unsafe.Add(a, uint32(c3)+16))
	ra = *(*int32)(unsafe.Add(a, uint32(c3)+20))
	rb = *(*int32)(unsafe.Add(a, uint32(c3)+24))
	rc = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	gn = q6
	et = rc
	gp = q7
	jk = q8
	jl = q9
	e0 = ra
	e1 = rb
	goto c5
m:
	rB = m.G2
	rC = *(*int32)(unsafe.Add(a, uint32(rB)))
	*(*int32)(unsafe.Add(a, uint32(rC))) = gx
	rD = m.G2
	rE = m.G2
	rF = *(*int32)(unsafe.Add(a, uint32(rE)))
	*(*int32)(unsafe.Add(a, uint32(rD))) = rF + 4
	rG = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(rG)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = gt
	*(*int32)(unsafe.Add(a, uint32(c4)+4)) = et
	*(*int32)(unsafe.Add(a, uint32(c4)+8)) = gp
	*(*int32)(unsafe.Add(a, uint32(c4)+12)) = gu
	*(*int32)(unsafe.Add(a, uint32(c4)+16)) = e4
	*(*int32)(unsafe.Add(a, uint32(c4)+20)) = gv
	*(*int32)(unsafe.Add(a, uint32(c4)+24)) = gw
	rH = m.G2
	rI = m.G2
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)))
	*(*int32)(unsafe.Add(a, uint32(rH))) = rJ + 28
	ju = 0
	goto B
c6:
	re = m.G2
	rf = m.G2
	rg = *(*int32)(unsafe.Add(a, uint32(rf)))
	*(*int32)(unsafe.Add(a, uint32(re))) = rg - 4
	rh = m.G2
	ri = *(*int32)(unsafe.Add(a, uint32(rh)))
	rj = *(*int32)(unsafe.Add(a, uint32(ri)))
	e2 = rj
	goto c7
c8:
	rl = m.G0
	jm = rl - 16
	m.G0 = jm
	e3 = base.B2i32(0 <= et)
	e4 = jm
	goto c9
da:
	if e3 != 0 {
		eu = gn
		goto df
	}
	rn = *(*int32)(unsafe.Add(a, _consts[20]))
	e5 = rn
	goto db
dc:
	jo = 0
	m.StepsLeft = F - 1
	Fn3987(m, e5, 16965377, jo)
	a = m.M
	F = m.StepsLeft
	rp = m.G1
	if rp == 1 {
		gt = e5
		gu = e3
		gv = e0
		gw = e1
		gx = jo
		goto m
	}
	goto dd
de:
	base.Wasm_trap_unreachable()
	for {
	}
dg:
	jp = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(e4)+12)) = jp
	e6 = jp
	goto dh
di:
	jq = 0
	m.StepsLeft = F - 1
	rt = Fn4453(m, e6, jq, 32794, 1610612736, jq, 16)
	a = m.M
	F = m.StepsLeft
	jr = 1
	ru = m.G1
	if ru == jr {
		gt = eu
		gu = e6
		gv = e0
		gw = e1
		gx = jr
		goto m
	}
	dA = rt
	goto dj
dk:
	m.StepsLeft = F - 1
	Fn4463(m)
	a = m.M
	F = m.StepsLeft
	js = dA + 12
	rw = 0
	*(*uint8)(unsafe.Add(a, uint32(js))) = uint8(rw)
	jt = dA + 4
	*(*int64)(unsafe.Add(a, uint32(jt))) = 0
	*(*int32)(unsafe.Add(a, uint32(eu))) = dA
	gq = js
	gr = jt
	goto dl
dm:
	m.StepsLeft = F - 1
	ry = Fn4586(m, et)
	a = m.M
	F = m.StepsLeft
	rz = m.G1
	if rz == 1 {
		gt = eu
		gu = dA
		gv = gq
		gw = gr
		gx = 2
		goto m
	}
	gs = ry
	goto dn
do:
	*(*int32)(unsafe.Add(a, uint32(dA+8))) = et
	*(*int32)(unsafe.Add(a, uint32(gr))) = gs
	*(*uint8)(unsafe.Add(a, uint32(gq))) = uint8(gp)
	m.G0 = e4 + 16
	ju = gs
	goto B
aU:
	*(*int32)(unsafe.Add(a, uint32(br)+96)) = e7
	e8 = br + 104
	goto aV
aW:
	ev = 0
	rN = m.G1
	if rN == 2 {
		goto dp
	}
	gy = e8
	ew = dz
	gz = 1
	jw = ev
	jx = ev
	e9 = ev
	fa = ev
dq:
	rZ = m.G1
	if rZ == 2 {
		goto dr
	}
	fb = ev
ds:
	r6 = m.G1
	if r6 == 0 {
		goto dt
	}
	fc = jw
	fd = jx
du:
	r8 = m.G1
	if r8 == 0 {
		goto dv
	}
	fe = gy
dw:
	sa = m.G1
	jz = 0
	if base.B2i32(sa == jz)|base.B2i32(fb == jz) != 0 {
		goto dx
	}
dy:
	sc = m.G1
	if sc == 0 {
		goto dz
	}
	ex = fe
dA:
	sd = m.G1
	if sd == 0 {
		goto dB
	}
	ff = fc
dC:
	se = m.G1
	if base.B2i32(se == 0)|base.B2i32(fb == 1) != 0 {
		goto dD
	}
	dB = ff
dE:
	sh = m.G1
	if sh == 0 {
		goto dF
	}
	gA = e9
	gB = fa
dG:
	sj = m.G1
	if base.B2i32(sj == 0)|base.B2i32(fb == 2) != 0 {
		goto dH
	}
	gC = ex
dI:
	sm = m.G1
	if sm == 0 {
		goto dJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	sw = m.G1
	if sw == 1 {
		bt = ct
		bu = cE
		bv = dz
		bw = cM
		bx = cu
		by = dw
		bz = dx
		bA = dv
		bB = cG
		bC = dW
		bD = br
		bE = e8
		bF = e7
		bG = cH
		bH = cJ
		bI = cX
		bJ = c1
		bK = dX
		bL = cI
		bM = dY
		bN = cY
		bO = cK
		bP = dy
		bQ = cZ
		bR = c0
		bS = cF
		bT = dZ
		bU = d0
		bV = d1
		bW = d2
		bX = d3
		bY = d4
		bZ = d5
		b0 = d6
		b1 = d7
		b2 = d8
		b3 = d9
		b4 = ea
		b5 = eb
		b6 = ec
		b7 = ed
		b8 = ee
		b9 = ef
		ca = eg
		cb = eh
		cc = ei
		cd = ej
		ce = ek
		cf = el
		cg = em
		ch = en
		ci = eo
		cj = ep
		ck = 2
		goto c
	}
	jH = jG
	goto aX
dp:
	rO = m.G2
	rP = m.G2
	rQ = *(*int32)(unsafe.Add(a, uint32(rP)))
	*(*int32)(unsafe.Add(a, uint32(rO))) = rQ - 28
	rR = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(rR)))
	rS = *(*int32)(unsafe.Add(a, uint32(c5)))
	rT = *(*int32)(unsafe.Add(a, uint32(c5)+8))
	rU = *(*int32)(unsafe.Add(a, uint32(c5)+12))
	rV = *(*int32)(unsafe.Add(a, uint32(c5)+16))
	rW = *(*int32)(unsafe.Add(a, uint32(c5)+20))
	rX = *(*int32)(unsafe.Add(a, uint32(c5)+24))
	rY = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	gy = rS
	ew = rY
	gz = rT
	jw = rU
	jx = rV
	e9 = rW
	fa = rX
	goto dq
n:
	sn = m.G2
	so = *(*int32)(unsafe.Add(a, uint32(sn)))
	*(*int32)(unsafe.Add(a, uint32(so))) = gH
	sp = m.G2
	sq = m.G2
	sr = *(*int32)(unsafe.Add(a, uint32(sq)))
	*(*int32)(unsafe.Add(a, uint32(sp))) = sr + 4
	ss = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(ss)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = gD
	*(*int32)(unsafe.Add(a, uint32(c6)+4)) = ew
	*(*int32)(unsafe.Add(a, uint32(c6)+8)) = gz
	*(*int32)(unsafe.Add(a, uint32(c6)+12)) = gE
	*(*int32)(unsafe.Add(a, uint32(c6)+16)) = fd
	*(*int32)(unsafe.Add(a, uint32(c6)+20)) = gF
	*(*int32)(unsafe.Add(a, uint32(c6)+24)) = gG
	st = m.G2
	su = m.G2
	sv = *(*int32)(unsafe.Add(a, uint32(su)))
	*(*int32)(unsafe.Add(a, uint32(st))) = sv + 28
	jG = 0
	goto C
dr:
	r0 = m.G2
	r1 = m.G2
	r2 = *(*int32)(unsafe.Add(a, uint32(r1)))
	*(*int32)(unsafe.Add(a, uint32(r0))) = r2 - 4
	r3 = m.G2
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)))
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)))
	fb = r5
	goto ds
dt:
	r7 = m.G0
	jy = r7 - 16
	m.G0 = jy
	fc = base.B2i32(0 <= ew)
	fd = jy
	goto du
dv:
	if fc != 0 {
		ex = gy
		goto dA
	}
	r9 = *(*int32)(unsafe.Add(a, _consts[20]))
	fe = r9
	goto dw
dx:
	jA = 0
	m.StepsLeft = F - 1
	Fn3987(m, fe, 16965377, jA)
	a = m.M
	F = m.StepsLeft
	sb = m.G1
	if sb == 1 {
		gD = fe
		gE = fc
		gF = e9
		gG = fa
		gH = jA
		goto n
	}
	goto dy
dz:
	base.Wasm_trap_unreachable()
	for {
	}
dB:
	jB = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(fd)+12)) = jB
	ff = jB
	goto dC
dD:
	jC = 0
	m.StepsLeft = F - 1
	sf = Fn4453(m, ff, jC, 32794, 1610612736, jC, 16)
	a = m.M
	F = m.StepsLeft
	jD = 1
	sg = m.G1
	if sg == jD {
		gD = ex
		gE = ff
		gF = e9
		gG = fa
		gH = jD
		goto n
	}
	dB = sf
	goto dE
dF:
	m.StepsLeft = F - 1
	Fn4463(m)
	a = m.M
	F = m.StepsLeft
	jE = dB + 12
	si = 0
	*(*uint8)(unsafe.Add(a, uint32(jE))) = uint8(si)
	jF = dB + 4
	*(*int64)(unsafe.Add(a, uint32(jF))) = 0
	*(*int32)(unsafe.Add(a, uint32(ex))) = dB
	gA = jE
	gB = jF
	goto dG
dH:
	m.StepsLeft = F - 1
	sk = Fn4586(m, ew)
	a = m.M
	F = m.StepsLeft
	sl = m.G1
	if sl == 1 {
		gD = ex
		gE = dB
		gF = gA
		gG = gB
		gH = 2
		goto n
	}
	gC = sk
	goto dI
dJ:
	*(*int32)(unsafe.Add(a, uint32(dB+8))) = ew
	*(*int32)(unsafe.Add(a, uint32(gB))) = gC
	*(*uint8)(unsafe.Add(a, uint32(gA))) = uint8(gz)
	m.G0 = fd + 16
	jG = gC
	goto C
aY:
	jI = cJ + 4
	sy = *(*int32)(unsafe.Add(a, uint32(jI)))
	jJ = sy
	jK = jI
	goto aZ
a1:
	*(*int32)(unsafe.Add(a, uint32(br)+100)) = fg
	ey = 0
	gK = base.B2i32(dC == ey)
	if gK == ey {
		goto dK
	}
dL:
	if gK == 0 {
		goto dM
	}
dN:
	sA = int32(*(*uint8)(unsafe.Add(a, uint32(gI+84))))
	if sA&31 != 2 {
		fh = dC
		fi = 0
		fj = ey
		goto o
	}
	gL = 1
	jN = 4
	sB = *(*int32)(unsafe.Add(a, uint32(cK+jN)))
	ez = *(*int32)(unsafe.Add(a, uint32(sB+jN)))
	sC = *(*int32)(unsafe.Add(a, uint32(ez)))
	if sC != 2 {
		fh = ez
		fi = gL
		fj = ey
		goto o
	}
	sD = *(*int32)(unsafe.Add(a, uint32(ez+12)))
	if sD != 27 {
		fh = ez
		fi = gL
		fj = ey
		goto o
	}
	gM = *(*int32)(unsafe.Add(a, uint32(ez+4)))
	sE = *(*int32)(unsafe.Add(a, uint32(gM)))
	if sE == 1 {
		goto dO
	}
	jO = 0
dP:
	fh = gM
	fi = gL
	fj = jO
o:
	jP = fh
	gN = fi
	gO = base.B2i32(dw == 0)
	jQ = gK
	jR = fj
	goto a2
dK:
	base.MemoryFill(m, gJ, int32(0), dC)
	goto dL
dM:
	base.MemoryFill(m, fg, int32(0), dC)
	goto dN
dO:
	jO = gM
	goto dP
a3:
	if gO != 0 {
		nQ = ct
		nR = cE
		nS = cG
		f4 = br
		nT = gN
		nU = cH
		nV = cX
		nW = c1
		nX = cI
		nY = cY
		nZ = cK
		n0 = cZ
		n1 = c0
		n2 = cF
		goto cP
	}
	jS = 16
	jT = 2
	sG = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	ba = 1
	sH = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	sI = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	sJ = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	sK = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	sL = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	sM = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	sN = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	sO = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	sP = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	sQ = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	sR = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	sS = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	sT = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	sU = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	sV = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	sW = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	sX = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	sY = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	sZ = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	s0 = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	s1 = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	jU = 0
	s2 = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	gP = int32(uint32(cu)>>(uint(jT)%32)) & ba
	if int32(base.Ui32(int32(241))>>(uint(cM)%32))&ba != 0 {
		goto dQ
	}
	jV = gP
dR:
	s3 = base.B2i32(uint32(cM&31) < 8)
	if uint32(cM&31) < 8 {
		goto dS
	}
	gQ = gP
dT:
	jW = gP
	jX = s3
	jY = gQ
	jZ = jU
	j0 = dy & jS
	j1 = s2 - ba
	j2 = cu & jS
	j3 = cu & 8
	j4 = cu & jT
	j5 = sG - ba
	j6 = sH - ba
	j7 = sI - ba
	j8 = sJ - ba
	j9 = sK - ba
	ka = sL - ba
	kb = sM - ba
	kc = sN - ba
	kd = sO - ba
	ke = sP - ba
	kf = sQ - ba
	kg = sR - ba
	kh = sS - ba
	ki = sT - ba
	kj = sU - ba
	kk = sV - ba
	kl = sW - ba
	km = sX - ba
	kn = sY - ba
	ko = sZ - ba
	kp = s0 - ba
	kq = s1 - ba
	kr = gQ
	goto a4
dQ:
	jV = jU
	goto dR
dS:
	gQ = jV
	goto dT
a6:
	ku = *(*int32)(unsafe.Add(a, uint32(b)))
	gR = ku
	dD = base.B2i32(ku != 2)
	goto a7
a8:
	if dD != 0 {
		h2 = G
		h3 = H
		nb = gR
		nc = dD
		nd = cm
		h4 = b
		ne = eA
		nf = be
		h5 = I
		ng = bj
		h6 = c
		h7 = bs
		f1 = e
		h8 = J
		nh = d
		ni = K
		h9 = L
		ia = N
		eT = O
		ib = P
		nj = Q
		ic = R
		id = S
		nk = T
		ie = U
		ig = V
		ih = W
		nl = f
		nm = X
		nn = g
		no = h
		np = i
		nq = j
		nr = k
		ns = l
		nt = n
		nu = o
		nv = p
		nw = q
		nx = r
		ny = s
		nz = t
		nA = u
		nB = v
		nC = w
		nD = x
		nE = y
		nF = z
		nG = A
		nH = B
		nI = C
		nJ = D
		nK = E
		ii = Y
		goto cM
	}
	fk = base.B2i32(h == 0)
	goto a9
ba:
	if fk != 0 {
		kv = fk
		goto be
	}
	fl = c + 88
	goto bb
bc:
	m.StepsLeft = F - 1
	Fn5493(m, d, fl, b, e)
	a = m.M
	F = m.StepsLeft
	s8 = m.G1
	if s8 == 1 {
		bt = G
		bu = H
		bv = fl
		bw = dD
		bx = cm
		by = b
		bz = eA
		bA = be
		bB = I
		bC = bj
		bD = c
		bE = bs
		bF = e
		bG = J
		bH = d
		bI = L
		bJ = N
		bK = O
		bL = P
		bM = Q
		bN = R
		bO = S
		bP = T
		bQ = U
		bR = V
		bS = W
		bT = f
		bU = X
		bV = g
		bW = h
		bX = i
		bY = j
		bZ = k
		b0 = l
		b1 = n
		b2 = o
		b3 = p
		b4 = q
		b5 = r
		b6 = s
		b7 = t
		b8 = u
		b9 = v
		ca = w
		cb = x
		cc = y
		cd = z
		ce = A
		cf = B
		cg = C
		ch = D
		ci = E
		cj = Y
		ck = 3
		goto c
	}
	goto bd
bf:
	fm = kv
	goto bg
bh:
	if fm != 0 {
		ah = G
		ai = H
		aj = fm
		ac = dD
		aa = cm
		Z = b
		ad = eA
		ab = be
		ak = I
		al = bj
		am = c
		an = e
		ao = J
		ap = d
		aq = K
		ar = L
		as = N
		at = O
		au = P
		ae = Q
		av = R
		aw = S
		af = T
		ax = U
		ay = V
		az = W
		aA = f
		ag = X
		aB = g
		aC = h
		aD = i
		aE = j
		aF = k
		aG = l
		aH = n
		aI = o
		aJ = p
		aK = q
		aL = r
		aM = s
		aN = t
		aO = u
		aP = v
		aQ = w
		aR = x
		aS = y
		aT = z
		aU = A
		aV = B
		aW = C
		aX = D
		aY = E
		aZ = Y
		goto a
	}
	kw = b + 12
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	eB = kw
	dE = kx - 25
	eC = kx
	goto bi
bj:
	switch dE {
	case 0:
		a7 = eB
		lH = dE
		lI = cm
		lJ = eC
		fE = be
		lK = bj
		goto bT
	default:
		ah = G
		ai = H
		aj = eB
		ac = dE
		aa = cm
		Z = b
		ad = eC
		ab = be
		ak = I
		al = bj
		am = c
		an = e
		ao = J
		ap = d
		aq = K
		ar = L
		as = N
		at = O
		au = P
		ae = Q
		av = R
		aw = S
		af = T
		ax = U
		ay = V
		az = W
		aA = f
		ag = X
		aB = g
		aC = h
		aD = i
		aE = j
		aF = k
		aG = l
		aH = n
		aI = o
		aJ = p
		aK = q
		aL = r
		aM = s
		aN = t
		aO = u
		aP = v
		aQ = w
		aR = x
		aS = y
		aT = z
		aU = A
		aV = B
		aW = C
		aX = D
		aY = E
		aZ = Y
		goto a
	case 20:
	case 22:
		bo = eB
		lc = dE
		ld = cm
		bp = eC
		le = be
		fx = bj
		goto bA
	}
	fn = b + 4
	c7 = *(*int32)(unsafe.Add(a, uint32(fn)))
	tc = base.B2i32(c7 == 0)
	if c7 == 0 {
		ah = G
		ai = H
		aj = c7
		ac = tc
		aa = cm
		Z = b
		ad = fn
		ab = be
		ak = I
		al = bj
		am = c
		an = e
		ao = J
		ap = d
		aq = K
		ar = L
		as = N
		at = O
		au = P
		ae = Q
		av = R
		aw = S
		af = T
		ax = U
		ay = V
		az = W
		aA = f
		ag = X
		aB = g
		aC = h
		aD = i
		aE = j
		aF = k
		aG = l
		aH = n
		aI = o
		aJ = p
		aK = q
		aL = r
		aM = s
		aN = t
		aO = u
		aP = v
		aQ = w
		aR = x
		aS = y
		aT = z
		aU = A
		aV = B
		aW = C
		aX = D
		aY = E
		aZ = Y
		goto a
	}
	ky = *(*int32)(unsafe.Add(a, uint32(c7)))
	td = base.B2i32(ky != 2)
	if ky != 2 {
		ah = G
		ai = H
		aj = c7
		ac = td
		aa = cm
		Z = b
		ad = fn
		ab = be
		ak = I
		al = bj
		am = c
		an = e
		ao = J
		ap = d
		aq = K
		ar = L
		as = N
		at = O
		au = P
		ae = Q
		av = R
		aw = S
		af = T
		ax = U
		ay = V
		az = W
		aA = f
		ag = X
		aB = g
		aC = h
		aD = i
		aE = j
		aF = k
		aG = l
		aH = n
		aI = o
		aJ = p
		aK = q
		aL = r
		aM = s
		aN = t
		aO = u
		aP = v
		aQ = w
		aR = x
		aS = y
		aT = z
		aU = A
		aV = B
		aW = C
		aX = D
		aY = E
		aZ = Y
		goto a
	}
	kz = *(*int32)(unsafe.Add(a, uint32(c7+12)))
	a3 = c7
	fo = base.B2i32(kz != 25)
	c8 = kz
	gS = fn
	goto bk
bl:
	if fo != 0 {
		kK = fo
		a9 = c8
		a6 = gS
		goto bq
	}
	tf = *(*int32)(unsafe.Add(a, uint32(a3+24)))
	cn = *(*int32)(unsafe.Add(a, uint32(tf)))
	if cn&1 == 0 {
		goto dU
	}
	ti = base.B2i32(cn&270 != 256)
	if cn&270 != 256 {
		ah = G
		ai = H
		aj = a3
		ac = ti
		aa = c8
		Z = b
		ad = cn
		ab = be
		ak = I
		al = bj
		am = c
		an = e
		ao = J
		ap = d
		aq = K
		ar = L
		as = N
		at = O
		au = P
		ae = Q
		av = R
		aw = S
		af = T
		ax = U
		ay = V
		az = W
		aA = f
		ag = X
		aB = g
		aC = h
		aD = i
		aE = j
		aF = k
		aG = l
		aH = n
		aI = o
		aJ = p
		aK = q
		aL = r
		aM = s
		aN = t
		aO = u
		aP = v
		aQ = w
		aR = x
		aS = y
		aT = z
		aU = A
		aV = B
		aW = C
		aX = D
		aY = E
		aZ = Y
		goto a
	}
	dF = int32(uint32(cn) >> 17)
dV:
	kC = dF - 2817
	switch kC {
	case 0:
		goto dW
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		ah = G
		ai = H
		aj = a3
		ac = kC
		aa = c8
		Z = b
		ad = dF
		ab = be
		ak = I
		al = bj
		am = c
		an = e
		ao = J
		ap = d
		aq = K
		ar = L
		as = N
		at = O
		au = P
		ae = Q
		av = R
		aw = S
		af = T
		ax = U
		ay = V
		az = W
		aA = f
		ag = X
		aB = g
		aC = h
		aD = i
		aE = j
		aF = k
		aG = l
		aH = n
		aI = o
		aJ = p
		aK = q
		aL = r
		aM = s
		aN = t
		aO = u
		aP = v
		aQ = w
		aR = x
		aS = y
		aT = z
		aU = A
		aV = B
		aW = C
		aX = D
		aY = E
		aZ = Y
		goto a
	case 16:
		goto dX
	default:
	}
	kD = 3
	tj = base.B2i32(dF == 2801)
	if dF == 2801 {
		fp = kD
		goto p
	}
	ah = G
	ai = H
	aj = a3
	ac = tj
	aa = kD
	Z = b
	ad = dF
	ab = be
	ak = I
	al = bj
	am = c
	an = e
	ao = J
	ap = d
	aq = K
	ar = L
	as = N
	at = O
	au = P
	ae = Q
	av = R
	aw = S
	af = T
	ax = U
	ay = V
	az = W
	aA = f
	ag = X
	aB = g
	aC = h
	aD = i
	aE = j
	aF = k
	aG = l
	aH = n
	aI = o
	aJ = p
	aK = q
	aL = r
	aM = s
	aN = t
	aO = u
	aP = v
	aQ = w
	aR = x
	aS = y
	aT = z
	aU = A
	aV = B
	aW = C
	aX = D
	aY = E
	aZ = Y
	goto a
p:
	kE = *(*int32)(unsafe.Add(a, uint32(b+24)))
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = fp
	*(*int32)(unsafe.Add(a, uint32(c))) = kF
	gT = kE
	eD = fp
	gU = kF
	goto bm
dX:
	fp = 7
	goto p
dW:
	fp = 5
	goto p
dU:
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(cn+12))))
	tg = base.B2i32(kA&16 == 0)
	if kA&16 == 0 {
		ah = G
		ai = H
		aj = a3
		ac = tg
		aa = c8
		Z = b
		ad = cn
		ab = be
		ak = I
		al = bj
		am = c
		an = e
		ao = J
		ap = d
		aq = K
		ar = L
		as = N
		at = O
		au = P
		ae = Q
		av = R
		aw = S
		af = T
		ax = U
		ay = V
		az = W
		aA = f
		ag = X
		aB = g
		aC = h
		aD = i
		aE = j
		aF = k
		aG = l
		aH = n
		aI = o
		aJ = p
		aK = q
		aL = r
		aM = s
		aN = t
		aO = u
		aP = v
		aQ = w
		aR = x
		aS = y
		aT = z
		aU = A
		aV = B
		aW = C
		aX = D
		aY = E
		aZ = Y
		goto a
	}
	kB = *(*int32)(unsafe.Add(a, uint32(cn+16)))
	if kB != 0 {
		ah = G
		ai = H
		aj = a3
		ac = kB
		aa = c8
		Z = b
		ad = cn
		ab = be
		ak = I
		al = bj
		am = c
		an = e
		ao = J
		ap = d
		aq = K
		ar = L
		as = N
		at = O
		au = P
		ae = Q
		av = R
		aw = S
		af = T
		ax = U
		ay = V
		az = W
		aA = f
		ag = X
		aB = g
		aC = h
		aD = i
		aE = j
		aF = k
		aG = l
		aH = n
		aI = o
		aJ = p
		aK = q
		aL = r
		aM = s
		aN = t
		aO = u
		aP = v
		aQ = w
		aR = x
		aS = y
		aT = z
		aU = A
		aV = B
		aW = C
		aX = D
		aY = E
		aZ = Y
		goto a
	}
	th = *(*int32)(unsafe.Add(a, uint32(cn+8)))
	dF = th
	goto dV
bn:
	m.StepsLeft = F - 1
	tl = Fn5494(m, d, b, 77, 2, c)
	a = m.M
	F = m.StepsLeft
	tm = m.G1
	if tm == 1 {
		bt = G
		bu = H
		bv = a3
		bw = gT
		bx = eD
		by = b
		bz = gU
		bA = be
		bB = I
		bC = bj
		bD = c
		bE = bs
		bF = e
		bG = J
		bH = d
		bI = L
		bJ = N
		bK = O
		bL = P
		bM = Q
		bN = R
		bO = S
		bP = T
		bQ = U
		bR = V
		bS = W
		bT = f
		bU = X
		bV = g
		bW = h
		bX = i
		bY = j
		bZ = k
		b0 = l
		b1 = n
		b2 = o
		b3 = p
		b4 = q
		b5 = r
		b6 = s
		b7 = t
		b8 = u
		b9 = v
		ca = w
		cb = x
		cc = y
		cd = z
		ce = A
		cf = B
		cg = C
		ch = D
		ci = E
		cj = Y
		ck = 4
		goto c
	}
	kG = tl
	goto bo
bp:
	fq = *(*int32)(unsafe.Add(a, uint32(a3+8)))
	kH = 4
	eE = *(*int32)(unsafe.Add(a, uint32(a3+kH)))
	*(*int32)(unsafe.Add(a, uint32(fq+kH))) = eE
	kI = base.B2i32(eE == 0)
	if eE == 0 {
		ah = G
		ai = H
		aj = eE
		ac = kI
		aa = eD
		Z = b
		ad = fq
		ab = be
		ak = I
		al = bj
		am = c
		an = e
		ao = J
		ap = d
		aq = K
		ar = L
		as = N
		at = O
		au = P
		ae = Q
		av = R
		aw = S
		af = T
		ax = U
		ay = V
		az = W
		aA = f
		ag = X
		aB = g
		aC = h
		aD = i
		aE = j
		aF = k
		aG = l
		aH = n
		aI = o
		aJ = p
		aK = q
		aL = r
		aM = s
		aN = t
		aO = u
		aP = v
		aQ = w
		aR = x
		aS = y
		aT = z
		aU = A
		aV = B
		aW = C
		aX = D
		aY = E
		aZ = Y
		goto a
	}
	kJ = eE + 8
	*(*int32)(unsafe.Add(a, uint32(kJ))) = fq
	ah = G
	ai = H
	aj = kJ
	ac = kI
	aa = eD
	Z = b
	ad = fq
	ab = be
	ak = I
	al = bj
	am = c
	an = e
	ao = J
	ap = d
	aq = K
	ar = L
	as = N
	at = O
	au = P
	ae = Q
	av = R
	aw = S
	af = T
	ax = U
	ay = V
	az = W
	aA = f
	ag = X
	aB = g
	aC = h
	aD = i
	aE = j
	aF = k
	aG = l
	aH = n
	aI = o
	aJ = p
	aK = q
	aL = r
	aM = s
	aN = t
	aO = u
	aP = v
	aQ = w
	aR = x
	aS = y
	aT = z
	aU = A
	aV = B
	aW = C
	aX = D
	aY = E
	aZ = Y
	goto a
br:
	kL = a9 & -2
	kM = kL
	bb = base.B2i32(kL == 12)
	goto bs
bt:
	if bb == 0 {
		goto dY
	}
dZ:
	c9 = a3 + 4
	eF = *(*int32)(unsafe.Add(a, uint32(c9)))
	if eF == 0 {
		goto q
	}
	ts = *(*int32)(unsafe.Add(a, uint32(eF)))
	if ts != 2 {
		goto q
	}
	tt = *(*int32)(unsafe.Add(a, uint32(eF+12)))
	if tt != 25 {
		goto q
	}
	tu = *(*int32)(unsafe.Add(a, uint32(eF+24)))
	da = *(*int32)(unsafe.Add(a, uint32(tu)))
	kN = da & 1
	if kN != 0 {
		dI = da
		fv = a9
		fw = c9
		la = kN
		goto by
	}
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(da+12))))
	tv = base.B2i32(kO&16 == 0)
	if kO&16 == 0 {
		bf = a3
		bk = da
		bd = a9
		bg = a6
		bh = c9
		bi = tv
		goto b
	}
	kP = *(*int32)(unsafe.Add(a, uint32(da+16)))
	kQ = base.B2i32(kP != 1)
	if kP != 1 {
		bf = a3
		bk = da
		bd = a9
		bg = a6
		bh = c9
		bi = kQ
		goto b
	}
	tw = *(*int32)(unsafe.Add(a, uint32(da+8)))
	dO = a3
	eL = tw
	fM = a9
	cp = a6
	cq = c9
	eM = kQ
	goto A
D:
	tC = base.B2i32(cw == 0)
	if cw == 0 {
		bf = a3
		bk = cw
		bd = a9
		bg = a6
		bh = tC
		bi = bb
		goto b
	}
	kS = *(*int32)(unsafe.Add(a, uint32(cw)))
	tD = base.B2i32(kS != 2)
	if kS != 2 {
		bf = a3
		bk = cw
		bd = a9
		bg = a6
		bh = tD
		bi = bb
		goto b
	}
	kT = *(*int32)(unsafe.Add(a, uint32(cw+12)))
	tE = base.B2i32(kT != 28)
	if kT != 28 {
		bf = a3
		bk = cw
		bd = a9
		bg = a6
		bh = tE
		bi = bb
		goto b
	}
	cN = *(*int32)(unsafe.Add(a, uint32(cw+4)))
	tF = base.B2i32(cN == 0)
	if cN == 0 {
		bf = a3
		bk = cN
		bd = a9
		bg = a6
		bh = tF
		bi = bb
		goto b
	}
	kU = *(*int32)(unsafe.Add(a, uint32(cN)))
	tG = base.B2i32(kU != 2)
	if kU != 2 {
		bf = a3
		bk = cN
		bd = a9
		bg = a6
		bh = tG
		bi = bb
		goto b
	}
	kV = *(*int32)(unsafe.Add(a, uint32(cN+12)))
	tH = base.B2i32(kV != 25)
	if kV != 25 {
		bf = a3
		bk = cN
		bd = a9
		bg = a6
		bh = tH
		bi = bb
		goto b
	}
	tI = *(*int32)(unsafe.Add(a, uint32(cN+24)))
	db = *(*int32)(unsafe.Add(a, uint32(tI)))
	kW = db & 1
	if kW != 0 {
		bf = a3
		bk = db
		bd = a9
		bg = a6
		bh = kW
		bi = bb
		goto b
	}
	kX = *(*int32)(unsafe.Add(a, uint32(db+8)))
	tJ = base.B2i32(kX != 3809)
	if kX != 3809 {
		bf = a3
		bk = db
		bd = a9
		bg = a6
		bh = tJ
		bi = bb
		goto b
	}
	kY = *(*int32)(unsafe.Add(a, uint32(db+16)))
	tK = base.B2i32(kY != 2)
	if kY != 2 {
		bf = a3
		bk = db
		bd = a9
		bg = a6
		bh = tK
		bi = bb
		goto b
	}
	dH = *(*int32)(unsafe.Add(a, uint32(db+4)))
	tL = base.B2i32(dH == 0)
	if dH == 0 {
		bf = a3
		bk = dH
		bd = a9
		bg = a6
		bh = tL
		bi = bb
		goto b
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(dH)))
	gY = base.B2i32(kZ != 1)
	if kZ != 1 {
		bf = a3
		bk = dH
		bd = a9
		bg = a6
		bh = gY
		bi = bb
		goto b
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(dH+8)))
	tM = base.B2i32(k0 != 979214)
	if k0 != 979214 {
		bf = a3
		bk = tM
		bd = a9
		bg = a6
		bh = gY
		bi = bb
		goto b
	}
	tN = *(*int32)(unsafe.Add(a, uint32(b+24)))
	k1 = *(*int32)(unsafe.Add(a, uint32(tN)))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 11
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = k1 + 4
	fr = c + 32
	gZ = k1
	g0 = gY
	goto bu
k:
	tz = base.B2i32(cv == 0)
	if cv == 0 {
		dm = a3
		dP = cv
		cB = a9
		bl = a6
		cr = tz
		cC = bb
		goto h
	}
	gX = cv & 3
	if gX != 0 {
		dm = a3
		dP = cv
		cB = a9
		bl = a6
		cr = gX
		cC = bb
		goto h
	}
	kR = *(*int32)(unsafe.Add(a, uint32(cv)))
	tA = base.B2i32(kR&31 != 5)
	if kR&31 != 5 {
		dm = a3
		dP = tA
		cB = a9
		bl = a6
		cr = gX
		cC = bb
		goto h
	}
	tB = *(*int32)(unsafe.Add(a, uint32(a3+4)))
	cw = tB
	goto D
dY:
	gV = a9 - 7
	switch gV {
	case 0:
	case 1, 15, 21:
		dm = a3
		dP = gV
		cB = a9
		bl = a6
		cr = be
		cC = bb
		goto h
	default:
		ah = G
		ai = H
		aj = a3
		ac = gV
		aa = a9
		Z = b
		ad = a6
		ab = be
		ak = I
		al = bb
		am = c
		an = e
		ao = J
		ap = d
		aq = K
		ar = L
		as = N
		at = O
		au = P
		ae = Q
		av = R
		aw = S
		af = T
		ax = U
		ay = V
		az = W
		aA = f
		ag = X
		aB = g
		aC = h
		aD = i
		aE = j
		aF = k
		aG = l
		aH = n
		aI = o
		aJ = p
		aK = q
		aL = r
		aM = s
		aN = t
		aO = u
		aP = v
		aQ = w
		aR = x
		aS = y
		aT = z
		aU = A
		aV = B
		aW = C
		aX = D
		aY = E
		aZ = Y
		goto a
	}
	tq = *(*int32)(unsafe.Add(a, uint32(a3+24)))
	dG = *(*int32)(unsafe.Add(a, uint32(tq)))
	if dG == 0 {
		cv = dG
		goto k
	}
	if dG&3 != 0 {
		cv = dG
		goto k
	}
	tr = *(*int32)(unsafe.Add(a, uint32(dG)))
	if tr&31 != 5 {
		cv = dG
		goto k
	}
	goto dZ
q:
	if bb != 0 {
		cw = eF
		goto D
	}
	gW = a9 - 7
	switch gW {
	case 0:
	case 1:
		dm = a3
		dP = gW
		cB = a9
		bl = a6
		cr = c9
		cC = bb
		goto h
	default:
		ah = G
		ai = H
		aj = a3
		ac = gW
		aa = a9
		Z = b
		ad = a6
		ab = c9
		ak = I
		al = bb
		am = c
		an = e
		ao = J
		ap = d
		aq = K
		ar = L
		as = N
		at = O
		au = P
		ae = Q
		av = R
		aw = S
		af = T
		ax = U
		ay = V
		az = W
		aA = f
		ag = X
		aB = g
		aC = h
		aD = i
		aE = j
		aF = k
		aG = l
		aH = n
		aI = o
		aJ = p
		aK = q
		aL = r
		aM = s
		aN = t
		aO = u
		aP = v
		aQ = w
		aR = x
		aS = y
		aT = z
		aU = A
		aV = B
		aW = C
		aX = D
		aY = E
		aZ = Y
		goto a
	}
	tx = *(*int32)(unsafe.Add(a, uint32(a3+24)))
	ty = *(*int32)(unsafe.Add(a, uint32(tx)))
	cv = ty
	goto k
bv:
	m.StepsLeft = F - 1
	tP = Fn5494(m, d, b, 77, 2, fr)
	a = m.M
	F = m.StepsLeft
	tQ = m.G1
	if tQ == 1 {
		bt = G
		bu = H
		bv = a3
		bw = fr
		bx = gZ
		by = b
		bz = a6
		bA = g0
		bB = I
		bC = bb
		bD = c
		bE = bs
		bF = e
		bG = J
		bH = d
		bI = L
		bJ = N
		bK = O
		bL = P
		bM = Q
		bN = R
		bO = S
		bP = T
		bQ = U
		bR = V
		bS = W
		bT = f
		bU = X
		bV = g
		bW = h
		bX = i
		bY = j
		bZ = k
		b0 = l
		b1 = n
		b2 = o
		b3 = p
		b4 = q
		b5 = r
		b6 = s
		b7 = t
		b8 = u
		b9 = v
		ca = w
		cb = x
		cc = y
		cd = z
		ce = A
		cf = B
		cg = C
		ch = D
		ci = E
		cj = Y
		ck = 5
		goto c
	}
	dc = tP
	goto bw
bx:
	fs = 4
	k2 = a3 + fs
	tS = *(*int32)(unsafe.Add(a, uint32(k2)))
	k3 = *(*int32)(unsafe.Add(a, uint32(tS+fs)))
	k4 = *(*int32)(unsafe.Add(a, uint32(k3+8)))
	g1 = *(*int32)(unsafe.Add(a, uint32(k3+fs)))
	*(*int32)(unsafe.Add(a, uint32(k4+fs))) = g1
	if g1 != 0 {
		goto d0
	}
d1:
	ft = dc + 8
	k5 = *(*int32)(unsafe.Add(a, uint32(ft)))
	g2 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(k5+4))) = g2
	if g2 != 0 {
		goto d2
	}
d3:
	k6 = *(*int32)(unsafe.Add(a, uint32(k2)))
	k7 = k6 + 4
	g3 = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = g3
	*(*int32)(unsafe.Add(a, uint32(k7))) = dc
	*(*int32)(unsafe.Add(a, uint32(ft))) = k6
	fu = *(*int32)(unsafe.Add(a, uint32(a6)))
	k8 = base.B2i32(fu == 0)
	if fu == 0 {
		ah = G
		ai = H
		aj = fu
		ac = k8
		aa = dc
		Z = b
		ad = a6
		ab = g3
		ak = I
		al = ft
		am = c
		an = e
		ao = J
		ap = d
		aq = K
		ar = L
		as = N
		at = O
		au = P
		ae = Q
		av = R
		aw = S
		af = T
		ax = U
		ay = V
		az = W
		aA = f
		ag = X
		aB = g
		aC = h
		aD = i
		aE = j
		aF = k
		aG = l
		aH = n
		aI = o
		aJ = p
		aK = q
		aL = r
		aM = s
		aN = t
		aO = u
		aP = v
		aQ = w
		aR = x
		aS = y
		aT = z
		aU = A
		aV = B
		aW = C
		aX = D
		aY = E
		aZ = Y
		goto a
	}
	k9 = fu + 8
	*(*int32)(unsafe.Add(a, uint32(k9))) = dc
	ah = G
	ai = H
	aj = k9
	ac = k8
	aa = dc
	Z = b
	ad = a6
	ab = g3
	ak = I
	al = ft
	am = c
	an = e
	ao = J
	ap = d
	aq = K
	ar = L
	as = N
	at = O
	au = P
	ae = Q
	av = R
	aw = S
	af = T
	ax = U
	ay = V
	az = W
	aA = f
	ag = X
	aB = g
	aC = h
	aD = i
	aE = j
	aF = k
	aG = l
	aH = n
	aI = o
	aJ = p
	aK = q
	aL = r
	aM = s
	aN = t
	aO = u
	aP = v
	aQ = w
	aR = x
	aS = y
	aT = z
	aU = A
	aV = B
	aW = C
	aX = D
	aY = E
	aZ = Y
	goto a
d0:
	*(*int32)(unsafe.Add(a, uint32(g1+8))) = k4
	goto d1
d2:
	*(*int32)(unsafe.Add(a, uint32(g2+8))) = k5
	goto d3
bz:
	lb = base.B2i32(dI&270 == 258)
	if dI&270 == 258 {
		g4 = a3
		g5 = dI
		g6 = fv
		g7 = a6
		g8 = fw
		g9 = lb
		goto bC
	}
	bf = a3
	bk = dI
	bd = fv
	bg = a6
	bh = fw
	bi = lb
	goto b
bB:
	bq = b + 4
	cx = *(*int32)(unsafe.Add(a, uint32(bq)))
	tV = base.B2i32(cx == 0)
	if cx == 0 {
		ah = G
		ai = H
		aj = bo
		ac = bq
		aa = cx
		Z = b
		ad = bp
		ab = tV
		ak = I
		al = fx
		am = c
		an = e
		ao = J
		ap = d
		aq = K
		ar = L
		as = N
		at = O
		au = P
		ae = Q
		av = R
		aw = S
		af = T
		ax = U
		ay = V
		az = W
		aA = f
		ag = X
		aB = g
		aC = h
		aD = i
		aE = j
		aF = k
		aG = l
		aH = n
		aI = o
		aJ = p
		aK = q
		aL = r
		aM = s
		aN = t
		aO = u
		aP = v
		aQ = w
		aR = x
		aS = y
		aT = z
		aU = A
		aV = B
		aW = C
		aX = D
		aY = E
		aZ = Y
		goto a
	}
	lf = *(*int32)(unsafe.Add(a, uint32(cx)))
	tW = base.B2i32(lf != 2)
	if lf != 2 {
		ah = G
		ai = H
		aj = bo
		ac = bq
		aa = cx
		Z = b
		ad = bp
		ab = tW
		ak = I
		al = fx
		am = c
		an = e
		ao = J
		ap = d
		aq = K
		ar = L
		as = N
		at = O
		au = P
		ae = Q
		av = R
		aw = S
		af = T
		ax = U
		ay = V
		az = W
		aA = f
		ag = X
		aB = g
		aC = h
		aD = i
		aE = j
		aF = k
		aG = l
		aH = n
		aI = o
		aJ = p
		aK = q
		aL = r
		aM = s
		aN = t
		aO = u
		aP = v
		aQ = w
		aR = x
		aS = y
		aT = z
		aU = A
		aV = B
		aW = C
		aX = D
		aY = E
		aZ = Y
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(cx+12)))
	tX = base.B2i32(28 < uint32(cy))
	if 28 < uint32(cy) {
		ah = G
		ai = H
		aj = bo
		ac = bq
		aa = cx
		Z = b
		ad = bp
		ab = tX
		ak = I
		al = cy
		am = c
		an = e
		ao = J
		ap = d
		aq = K
		ar = L
		as = N
		at = O
		au = P
		ae = Q
		av = R
		aw = S
		af = T
		ax = U
		ay = V
		az = W
		aA = f
		ag = X
		aB = g
		aC = h
		aD = i
		aE = j
		aF = k
		aG = l
		aH = n
		aI = o
		aJ = p
		aK = q
		aL = r
		aM = s
		aN = t
		aO = u
		aP = v
		aQ = w
		aR = x
		aS = y
		aT = z
		aU = A
		aV = B
		aW = C
		aX = D
		aY = E
		aZ = Y
		goto a
	}
	tY = base.B2i32(int32(1)<<(uint(cy)%32)&272646528 == 0)
	if int32(1)<<(uint(cy)%32)&272646528 == 0 {
		ah = G
		ai = H
		aj = bo
		ac = bq
		aa = cx
		Z = b
		ad = bp
		ab = tY
		ak = I
		al = cy
		am = c
		an = e
		ao = J
		ap = d
		aq = K
		ar = L
		as = N
		at = O
		au = P
		ae = Q
		av = R
		aw = S
		af = T
		ax = U
		ay = V
		az = W
		aA = f
		ag = X
		aB = g
		aC = h
		aD = i
		aE = j
		aF = k
		aG = l
		aH = n
		aI = o
		aJ = p
		aK = q
		aL = r
		aM = s
		aN = t
		aO = u
		aP = v
		aQ = w
		aR = x
		aS = y
		aT = z
		aU = A
		aV = B
		aW = C
		aX = D
		aY = E
		aZ = Y
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, uint32(cx+4)))
	tZ = base.B2i32(cO == 0)
	if cO == 0 {
		ah = G
		ai = H
		aj = bo
		ac = bq
		aa = cO
		Z = b
		ad = bp
		ab = tZ
		ak = I
		al = cy
		am = c
		an = e
		ao = J
		ap = d
		aq = K
		ar = L
		as = N
		at = O
		au = P
		ae = Q
		av = R
		aw = S
		af = T
		ax = U
		ay = V
		az = W
		aA = f
		ag = X
		aB = g
		aC = h
		aD = i
		aE = j
		aF = k
		aG = l
		aH = n
		aI = o
		aJ = p
		aK = q
		aL = r
		aM = s
		aN = t
		aO = u
		aP = v
		aQ = w
		aR = x
		aS = y
		aT = z
		aU = A
		aV = B
		aW = C
		aX = D
		aY = E
		aZ = Y
		goto a
	}
	lg = *(*int32)(unsafe.Add(a, uint32(cO)))
	t0 = base.B2i32(lg != 2)
	if lg != 2 {
		ah = G
		ai = H
		aj = bo
		ac = bq
		aa = cO
		Z = b
		ad = bp
		ab = t0
		ak = I
		al = cy
		am = c
		an = e
		ao = J
		ap = d
		aq = K
		ar = L
		as = N
		at = O
		au = P
		ae = Q
		av = R
		aw = S
		af = T
		ax = U
		ay = V
		az = W
		aA = f
		ag = X
		aB = g
		aC = h
		aD = i
		aE = j
		aF = k
		aG = l
		aH = n
		aI = o
		aJ = p
		aK = q
		aL = r
		aM = s
		aN = t
		aO = u
		aP = v
		aQ = w
		aR = x
		aS = y
		aT = z
		aU = A
		aV = B
		aW = C
		aX = D
		aY = E
		aZ = Y
		goto a
	}
	lh = *(*int32)(unsafe.Add(a, uint32(cO+12)))
	t1 = base.B2i32(lh != 25)
	if lh != 25 {
		ah = G
		ai = H
		aj = bo
		ac = bq
		aa = cO
		Z = b
		ad = bp
		ab = t1
		ak = I
		al = cy
		am = c
		an = e
		ao = J
		ap = d
		aq = K
		ar = L
		as = N
		at = O
		au = P
		ae = Q
		av = R
		aw = S
		af = T
		ax = U
		ay = V
		az = W
		aA = f
		ag = X
		aB = g
		aC = h
		aD = i
		aE = j
		aF = k
		aG = l
		aH = n
		aI = o
		aJ = p
		aK = q
		aL = r
		aM = s
		aN = t
		aO = u
		aP = v
		aQ = w
		aR = x
		aS = y
		aT = z
		aU = A
		aV = B
		aW = C
		aX = D
		aY = E
		aZ = Y
		goto a
	}
	cz = cO
d4:
	F--
	if F < 0 {
		F = base.StepsOut(m, F)
	}
	t2 = *(*int32)(unsafe.Add(a, uint32(cz+24)))
	bn = *(*int32)(unsafe.Add(a, uint32(t2)))
	li = bn & 1
	if li == 0 {
		goto d5
	}
	if bn&256 == 0 {
		goto E
	}
	lk = int32(uint32(bn)>>1) & 7
d6:
	if lk != 0 {
		goto r
	}
	fy = *(*int32)(unsafe.Add(a, uint32(cz+4)))
	if fy == 0 {
		goto r
	}
	t5 = *(*int32)(unsafe.Add(a, uint32(fy)))
	if t5 != 2 {
		goto r
	}
	t6 = *(*int32)(unsafe.Add(a, uint32(fy+12)))
	if t6 == 25 {
		cz = fy
		goto d4
	}
r:
	if li != 0 {
		goto E
	}
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(bn+12))))
	t7 = base.B2i32(ll&16 == 0)
	if ll&16 == 0 {
		df = bo
		dL = bq
		dg = t7
		cA = bp
		dh = cz
		di = bn
		goto f
	}
	lm = *(*int32)(unsafe.Add(a, uint32(bn+16)))
	t8 = base.B2i32(lm != 1)
	if lm != 1 {
		df = bo
		dL = bq
		dg = t8
		cA = bp
		dh = cz
		di = bn
		goto f
	}
	t9 = *(*int32)(unsafe.Add(a, uint32(bn+8)))
	hb = bo
	dJ = bq
	fz = bp
	cP = cz
	dd = bn
	fA = t9
	goto bH
E:
	ln = base.B2i32(bn&270 == 258)
	if bn&270 == 258 {
		lo = bo
		lp = bq
		lq = ln
		lr = bp
		ls = cz
		ha = bn
		goto bE
	}
	df = bo
	dL = bq
	dg = ln
	cA = bp
	dh = cz
	di = bn
	goto f
d5:
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(bn+12))))
	t3 = base.B2i32(lj&16 == 0)
	if lj&16 == 0 {
		df = bo
		dL = bq
		dg = t3
		cA = bp
		dh = cz
		di = bn
		goto f
	}
	t4 = *(*int32)(unsafe.Add(a, uint32(bn+16)))
	lk = t4
	goto d6
bD:
	dO = g4
	eL = int32(uint32(g5) >> 17)
	fM = g6
	cp = g7
	cq = g8
	eM = g9
	goto A
bF:
	lt = lq
	goto bG
bI:
	ud = base.B2i32(fA != 152)
	if fA != 152 {
		df = hb
		dL = dJ
		dg = ud
		cA = fz
		dh = cP
		di = dd
		goto f
	}
	ue = *(*int32)(unsafe.Add(a, uint32(b+24)))
	uf = *(*int32)(unsafe.Add(a, uint32(ue)))
	ug = *(*int32)(unsafe.Add(a, _consts[45]))
	eG = uf
	fB = ug
	goto bJ
bK:
	lu = 0
	ui = m.G1
	if ui == 2 {
		goto d7
	}
	de = eG
	dK = fB
d8:
	up = m.G1
	if up == 2 {
		goto d9
	}
	lw = lu
ea:
	uw = m.G1
	if uw != 0 {
		goto eb
	}
	lx = base.B2i32(de == 0)
ec:
	ux = m.G1
	if ux == 0 {
		goto ed
	}
ee:
	uy = m.G1
	ly = 0
	if base.B2i32(uy == ly)|base.B2i32(lw == ly) != 0 {
		goto ef
	}
i:
	uA = m.G1
	if uA == 0 {
		goto eg
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	uK = m.G1
	if uK == 1 {
		bt = G
		bu = H
		bv = eG
		bw = dJ
		bx = fB
		by = b
		bz = fz
		bA = cP
		bB = I
		bC = dd
		bD = c
		bE = bs
		bF = e
		bG = J
		bH = d
		bI = L
		bJ = N
		bK = O
		bL = P
		bM = Q
		bN = R
		bO = S
		bP = T
		bQ = U
		bR = V
		bS = W
		bT = f
		bU = X
		bV = g
		bW = h
		bX = i
		bY = j
		bZ = k
		b0 = l
		b1 = n
		b2 = o
		b3 = p
		b4 = q
		b5 = r
		b6 = s
		b7 = t
		b8 = u
		b9 = v
		ca = w
		cb = x
		cc = y
		cd = z
		ce = A
		cf = B
		cg = C
		ch = D
		ci = E
		cj = Y
		ck = 6
		goto c
	}
	hc = lA
	goto bL
d7:
	uj = m.G2
	uk = m.G2
	ul = *(*int32)(unsafe.Add(a, uint32(uk)))
	*(*int32)(unsafe.Add(a, uint32(uj))) = ul - 8
	um = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(um)))
	un = *(*int32)(unsafe.Add(a, uint32(lv)))
	uo = *(*int32)(unsafe.Add(a, uint32(lv)+4))
	de = un
	dK = uo
	goto d8
eh:
	uB = m.G2
	uC = *(*int32)(unsafe.Add(a, uint32(uB)))
	*(*int32)(unsafe.Add(a, uint32(uC))) = 0
	uD = m.G2
	uE = m.G2
	uF = *(*int32)(unsafe.Add(a, uint32(uE)))
	*(*int32)(unsafe.Add(a, uint32(uD))) = uF + 4
	uG = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(uG)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = de
	*(*int32)(unsafe.Add(a, uint32(lz)+4)) = dK
	uH = m.G2
	uI = m.G2
	uJ = *(*int32)(unsafe.Add(a, uint32(uI)))
	*(*int32)(unsafe.Add(a, uint32(uH))) = uJ + 8
	lA = 0
	goto F
d9:
	uq = m.G2
	ur = m.G2
	us = *(*int32)(unsafe.Add(a, uint32(ur)))
	*(*int32)(unsafe.Add(a, uint32(uq))) = us - 4
	ut = m.G2
	uu = *(*int32)(unsafe.Add(a, uint32(ut)))
	uv = *(*int32)(unsafe.Add(a, uint32(uu)))
	lw = uv
	goto ea
eb:
	lx = lu
	goto ec
ed:
	if lx != 0 {
		goto i
	}
	if de&3 != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(de+4))) = dK
	if dK == 0 {
		goto i
	}
	if dK&3 != 0 {
		goto i
	}
	goto ee
ef:
	m.StepsLeft = F - 1
	Fn4461(m, de, dK)
	a = m.M
	F = m.StepsLeft
	uz = m.G1
	if uz == 1 {
		goto eh
	}
	goto i
eg:
	lA = de
	goto F
bM:
	m.StepsLeft = F - 1
	lB = Fn7939(m, 152)
	a = m.M
	F = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = lB
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = eG
	fC = c - -64
	hd = lB
	goto bN
bO:
	m.StepsLeft = F - 1
	uN = Fn5494(m, d, cP, 76, 3, fC)
	a = m.M
	F = m.StepsLeft
	uO = m.G1
	if uO == 1 {
		bt = G
		bu = H
		bv = fC
		bw = dJ
		bx = hc
		by = b
		bz = hd
		bA = cP
		bB = I
		bC = dd
		bD = c
		bE = bs
		bF = e
		bG = J
		bH = d
		bI = L
		bJ = N
		bK = O
		bL = P
		bM = Q
		bN = R
		bO = S
		bP = T
		bQ = U
		bR = V
		bS = W
		bT = f
		bU = X
		bV = g
		bW = h
		bX = i
		bY = j
		bZ = k
		b0 = l
		b1 = n
		b2 = o
		b3 = p
		b4 = q
		b5 = r
		b6 = s
		b7 = t
		b8 = u
		b9 = v
		ca = w
		cb = x
		cc = y
		cd = z
		ce = A
		cf = B
		cg = C
		ch = D
		ci = E
		cj = Y
		ck = 7
		goto c
	}
	lC = uN
	goto bP
bQ:
	fD = *(*int32)(unsafe.Add(a, uint32(b+8)))
	he = fD + 4
	eH = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(he))) = eH
	lD = base.B2i32(eH == 0)
	if eH == 0 {
		ah = G
		ai = H
		aj = eH
		ac = lD
		aa = he
		Z = b
		ad = fD
		ab = cP
		ak = I
		al = dd
		am = c
		an = e
		ao = J
		ap = d
		aq = K
		ar = L
		as = N
		at = O
		au = P
		ae = Q
		av = R
		aw = S
		af = T
		ax = U
		ay = V
		az = W
		aA = f
		ag = X
		aB = g
		aC = h
		aD = i
		aE = j
		aF = k
		aG = l
		aH = n
		aI = o
		aJ = p
		aK = q
		aL = r
		aM = s
		aN = t
		aO = u
		aP = v
		aQ = w
		aR = x
		aS = y
		aT = z
		aU = A
		aV = B
		aW = C
		aX = D
		aY = E
		aZ = Y
		goto a
	}
	lE = eH + 8
	*(*int32)(unsafe.Add(a, uint32(lE))) = fD
	ah = G
	ai = H
	aj = lE
	ac = lD
	aa = he
	Z = b
	ad = fD
	ab = cP
	ak = I
	al = dd
	am = c
	an = e
	ao = J
	ap = d
	aq = K
	ar = L
	as = N
	at = O
	au = P
	ae = Q
	av = R
	aw = S
	af = T
	ax = U
	ay = V
	az = W
	aA = f
	ag = X
	aB = g
	aC = h
	aD = i
	aE = j
	aF = k
	aG = l
	aH = n
	aI = o
	aJ = p
	aK = q
	aL = r
	aM = s
	aN = t
	aO = u
	aP = v
	aQ = w
	aR = x
	aS = y
	aT = z
	aU = A
	aV = B
	aW = C
	aX = D
	aY = E
	aZ = Y
	goto a
bR:
	lF = base.B2i32(cA != 25)
	if cA != 25 {
		ah = G
		ai = H
		aj = df
		ac = lF
		aa = dg
		Z = b
		ad = cA
		ab = dh
		ak = I
		al = di
		am = c
		an = e
		ao = J
		ap = d
		aq = K
		ar = L
		as = N
		at = O
		au = P
		ae = Q
		av = R
		aw = S
		af = T
		ax = U
		ay = V
		az = W
		aA = f
		ag = X
		aB = g
		aC = h
		aD = i
		aE = j
		aF = k
		aG = l
		aH = n
		aI = o
		aJ = p
		aK = q
		aL = r
		aM = s
		aN = t
		aO = u
		aP = v
		aQ = w
		aR = x
		aS = y
		aT = z
		aU = A
		aV = B
		aW = C
		aX = D
		aY = E
		aZ = Y
		goto a
	}
	lG = lF
	goto bS
bU:
	lL = *(*int32)(unsafe.Add(a, uint32(b+24)))
	lM = lL + 4
	uS = *(*int32)(unsafe.Add(a, uint32(lM)))
	lN = *(*int32)(unsafe.Add(a, uint32(lL)))
	lO = lM
	a8 = uS
	a4 = lN
	a5 = lN & 1
	goto bV
bW:
	if a5 == 0 {
		goto ei
	}
	uV = base.B2i32(a4&256 == 0)
	if a4&256 == 0 {
		hG = uV
		hH = fE
		goto y
	}
	lQ = fE
	lR = int32(uint32(a4)>>1) & 7
ej:
	eI = lR
	bc = lQ
	goto bX
ei:
	hf = *(*int32)(unsafe.Add(a, uint32(a4+12)))
	lP = base.B2i32(hf&16 == 0)
	if hf&16 == 0 {
		fL = hf
		eK = lP
		goto z
	}
	uU = *(*int32)(unsafe.Add(a, uint32(a4+16)))
	lQ = lP
	lR = uU
	goto ej
bY:
	switch eI {
	case 0:
		goto ek
	case 1:
	case 2:
		mo = eI
		goto cm
	default:
		dk = eI
		cQ = bc
		goto g
	}
	if a5 != 0 {
		goto el
	}
	u5 = *(*int32)(unsafe.Add(a, uint32(a4+8)))
	lX = u5
em:
	dM = lX - 37
	goto bZ
ek:
	if a5 != 0 {
		goto en
	}
	uX = *(*int32)(unsafe.Add(a, uint32(a4+8)))
	co = uX
eo:
	if co <= 3088 {
		goto ep
	}
	uY = base.B2i32(co == 3153)
	if co == 3153 {
		goto eq
	}
	fF = base.B2i32(co == 3121)
	if fF == 0 {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(b+16))) = k
	*(*int32)(unsafe.Add(a, uint32(a7))) = 105
	hh = b + 36
	u1 = int32(*(*uint16)(unsafe.Add(a, uint32(hh))))
	lT = u1 | 96
	*(*uint16)(unsafe.Add(a, uint32(hh))) = uint16(lT)
	ah = G
	ai = H
	aj = hh
	ac = lT
	aa = a8
	Z = b
	ad = a4
	ab = fF
	ak = I
	al = a5
	am = c
	an = e
	ao = J
	ap = d
	aq = K
	ar = L
	as = N
	at = O
	au = P
	ae = Q
	av = R
	aw = S
	af = T
	ax = U
	ay = V
	az = W
	aA = f
	ag = X
	aB = g
	aC = h
	aD = i
	aE = j
	aF = k
	aG = l
	aH = n
	aI = o
	aJ = p
	aK = q
	aL = r
	aM = s
	aN = t
	aO = u
	aP = v
	aQ = w
	aR = x
	aS = y
	aT = z
	aU = A
	aV = B
	aW = C
	aX = D
	aY = E
	aZ = Y
	goto a
eq:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = o
	*(*int32)(unsafe.Add(a, uint32(a7))) = 107
	hk = b + 36
	u4 = int32(*(*uint16)(unsafe.Add(a, uint32(hk))))
	lW = u4 | 96
	*(*uint16)(unsafe.Add(a, uint32(hk))) = uint16(lW)
	ah = G
	ai = H
	aj = hk
	ac = lW
	aa = a8
	Z = b
	ad = a4
	ab = uY
	ak = I
	al = a5
	am = c
	an = e
	ao = J
	ap = d
	aq = K
	ar = L
	as = N
	at = O
	au = P
	ae = Q
	av = R
	aw = S
	af = T
	ax = U
	ay = V
	az = W
	aA = f
	ag = X
	aB = g
	aC = h
	aD = i
	aE = j
	aF = k
	aG = l
	aH = n
	aI = o
	aJ = p
	aK = q
	aL = r
	aM = s
	aN = t
	aO = u
	aP = v
	aQ = w
	aR = x
	aS = y
	aT = z
	aU = A
	aV = B
	aW = C
	aX = D
	aY = E
	aZ = Y
	goto a
es:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = n
	*(*int32)(unsafe.Add(a, uint32(a7))) = 74
	hj = b + 36
	u3 = int32(*(*uint16)(unsafe.Add(a, uint32(hj))))
	lV = u3 | 96
	*(*uint16)(unsafe.Add(a, uint32(hj))) = uint16(lV)
	ah = G
	ai = H
	aj = hj
	ac = lV
	aa = a8
	Z = b
	ad = a4
	ab = eJ
	ak = I
	al = a5
	am = c
	an = e
	ao = J
	ap = d
	aq = K
	ar = L
	as = N
	at = O
	au = P
	ae = Q
	av = R
	aw = S
	af = T
	ax = U
	ay = V
	az = W
	aA = f
	ag = X
	aB = g
	aC = h
	aD = i
	aE = j
	aF = k
	aG = l
	aH = n
	aI = o
	aJ = p
	aK = q
	aL = r
	aM = s
	aN = t
	aO = u
	aP = v
	aQ = w
	aR = x
	aS = y
	aT = z
	aU = A
	aV = B
	aW = C
	aX = D
	aY = E
	aZ = Y
	goto a
et:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l
	*(*int32)(unsafe.Add(a, uint32(a7))) = 106
	hi = b + 36
	u2 = int32(*(*uint16)(unsafe.Add(a, uint32(hi))))
	lU = u2 | 96
	*(*uint16)(unsafe.Add(a, uint32(hi))) = uint16(lU)
	ah = G
	ai = H
	aj = hi
	ac = lU
	aa = a8
	Z = b
	ad = a4
	ab = eJ
	ak = I
	al = a5
	am = c
	an = e
	ao = J
	ap = d
	aq = K
	ar = L
	as = N
	at = O
	au = P
	ae = Q
	av = R
	aw = S
	af = T
	ax = U
	ay = V
	az = W
	aA = f
	ag = X
	aB = g
	aC = h
	aD = i
	aE = j
	aF = k
	aG = l
	aH = n
	aI = o
	aJ = p
	aK = q
	aL = r
	aM = s
	aN = t
	aO = u
	aP = v
	aQ = w
	aR = x
	aS = y
	aT = z
	aU = A
	aV = B
	aW = C
	aX = D
	aY = E
	aZ = Y
	goto a
en:
	co = int32(uint32(a4) >> 17)
	goto eo
ep:
	eJ = co - 151
	switch eJ {
	case 0:
		goto es
	case 1, 2, 3:
		dk = co
		cQ = eJ
		goto g
	case 4:
		goto et
	default:
		fK = co
		hF = eJ
		goto co
	}
er:
	uZ = base.B2i32(co != 3089)
	if co != 3089 {
		dk = uZ
		cQ = fF
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+16))) = j
	*(*int32)(unsafe.Add(a, uint32(a7))) = 104
	hg = b + 36
	u0 = int32(*(*uint16)(unsafe.Add(a, uint32(hg))))
	lS = u0 | 96
	*(*uint16)(unsafe.Add(a, uint32(hg))) = uint16(lS)
	ah = G
	ai = H
	aj = hg
	ac = lS
	aa = a8
	Z = b
	ad = a4
	ab = fF
	ak = I
	al = a5
	am = c
	an = e
	ao = J
	ap = d
	aq = K
	ar = L
	as = N
	at = O
	au = P
	ae = Q
	av = R
	aw = S
	af = T
	ax = U
	ay = V
	az = W
	aA = f
	ag = X
	aB = g
	aC = h
	aD = i
	aE = j
	aF = k
	aG = l
	aH = n
	aI = o
	aJ = p
	aK = q
	aL = r
	aM = s
	aN = t
	aO = u
	aP = v
	aQ = w
	aR = x
	aS = y
	aT = z
	aU = A
	aV = B
	aW = C
	aX = D
	aY = E
	aZ = Y
	goto a
el:
	lX = int32(uint32(a4) >> 17)
	goto em
b0:
	switch dM {
	case 0:
		goto eu
	case 1:
		goto ci
	default:
		dk = dM
		cQ = bc
		goto g
	case 5:
		goto ev
	case 6:
		goto ew
	case 8:
		goto ex
	case 10:
		goto ey
	case 23:
		goto b6
	case 25:
		goto ca
	case 87:
		goto ck
	case 99:
		goto ce
	case 101:
		goto b8
	case 102:
		goto cc
	case 103:
		goto ez
	case 105:
	case 106:
		goto b4
	case 108:
		goto cg
	}
	goto b1
ez:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = v
	*(*int32)(unsafe.Add(a, uint32(a7))) = 94
	hq = b + 36
	vc = int32(*(*uint16)(unsafe.Add(a, uint32(hq))))
	l5 = vc | 96
	*(*uint16)(unsafe.Add(a, uint32(hq))) = uint16(l5)
	ah = G
	ai = H
	aj = hq
	ac = l5
	aa = a8
	Z = b
	ad = a4
	ab = bc
	ak = I
	al = a5
	am = c
	an = e
	ao = J
	ap = d
	aq = K
	ar = L
	as = N
	at = O
	au = P
	ae = Q
	av = R
	aw = S
	af = T
	ax = U
	ay = V
	az = W
	aA = f
	ag = X
	aB = g
	aC = h
	aD = i
	aE = j
	aF = k
	aG = l
	aH = n
	aI = o
	aJ = p
	aK = q
	aL = r
	aM = s
	aN = t
	aO = u
	aP = v
	aQ = w
	aR = x
	aS = y
	aT = z
	aU = A
	aV = B
	aW = C
	aX = D
	aY = E
	aZ = Y
	goto a
eu:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = u
	*(*int32)(unsafe.Add(a, uint32(a7))) = 93
	hp = b + 36
	vb = int32(*(*uint16)(unsafe.Add(a, uint32(hp))))
	l4 = vb | 96
	*(*uint16)(unsafe.Add(a, uint32(hp))) = uint16(l4)
	ah = G
	ai = H
	aj = hp
	ac = l4
	aa = a8
	Z = b
	ad = a4
	ab = bc
	ak = I
	al = a5
	am = c
	an = e
	ao = J
	ap = d
	aq = K
	ar = L
	as = N
	at = O
	au = P
	ae = Q
	av = R
	aw = S
	af = T
	ax = U
	ay = V
	az = W
	aA = f
	ag = X
	aB = g
	aC = h
	aD = i
	aE = j
	aF = k
	aG = l
	aH = n
	aI = o
	aJ = p
	aK = q
	aL = r
	aM = s
	aN = t
	aO = u
	aP = v
	aQ = w
	aR = x
	aS = y
	aT = z
	aU = A
	aV = B
	aW = C
	aX = D
	aY = E
	aZ = Y
	goto a
ey:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = t
	*(*int32)(unsafe.Add(a, uint32(a7))) = 92
	ho = b + 36
	va = int32(*(*uint16)(unsafe.Add(a, uint32(ho))))
	l3 = va | 96
	*(*uint16)(unsafe.Add(a, uint32(ho))) = uint16(l3)
	ah = G
	ai = H
	aj = ho
	ac = l3
	aa = a8
	Z = b
	ad = a4
	ab = bc
	ak = I
	al = a5
	am = c
	an = e
	ao = J
	ap = d
	aq = K
	ar = L
	as = N
	at = O
	au = P
	ae = Q
	av = R
	aw = S
	af = T
	ax = U
	ay = V
	az = W
	aA = f
	ag = X
	aB = g
	aC = h
	aD = i
	aE = j
	aF = k
	aG = l
	aH = n
	aI = o
	aJ = p
	aK = q
	aL = r
	aM = s
	aN = t
	aO = u
	aP = v
	aQ = w
	aR = x
	aS = y
	aT = z
	aU = A
	aV = B
	aW = C
	aX = D
	aY = E
	aZ = Y
	goto a
ev:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = s
	*(*int32)(unsafe.Add(a, uint32(a7))) = 91
	hn = b + 36
	u9 = int32(*(*uint16)(unsafe.Add(a, uint32(hn))))
	l2 = u9 | 96
	*(*uint16)(unsafe.Add(a, uint32(hn))) = uint16(l2)
	ah = G
	ai = H
	aj = hn
	ac = l2
	aa = a8
	Z = b
	ad = a4
	ab = bc
	ak = I
	al = a5
	am = c
	an = e
	ao = J
	ap = d
	aq = K
	ar = L
	as = N
	at = O
	au = P
	ae = Q
	av = R
	aw = S
	af = T
	ax = U
	ay = V
	az = W
	aA = f
	ag = X
	aB = g
	aC = h
	aD = i
	aE = j
	aF = k
	aG = l
	aH = n
	aI = o
	aJ = p
	aK = q
	aL = r
	aM = s
	aN = t
	aO = u
	aP = v
	aQ = w
	aR = x
	aS = y
	aT = z
	aU = A
	aV = B
	aW = C
	aX = D
	aY = E
	aZ = Y
	goto a
ex:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = r
	*(*int32)(unsafe.Add(a, uint32(a7))) = 90
	hm = b + 36
	u8 = int32(*(*uint16)(unsafe.Add(a, uint32(hm))))
	lZ = u8 | 96
	*(*uint16)(unsafe.Add(a, uint32(hm))) = uint16(lZ)
	ah = G
	ai = H
	aj = hm
	ac = lZ
	aa = a8
	Z = b
	ad = a4
	ab = bc
	ak = I
	al = a5
	am = c
	an = e
	ao = J
	ap = d
	aq = K
	ar = L
	as = N
	at = O
	au = P
	ae = Q
	av = R
	aw = S
	af = T
	ax = U
	ay = V
	az = W
	aA = f
	ag = X
	aB = g
	aC = h
	aD = i
	aE = j
	aF = k
	aG = l
	aH = n
	aI = o
	aJ = p
	aK = q
	aL = r
	aM = s
	aN = t
	aO = u
	aP = v
	aQ = w
	aR = x
	aS = y
	aT = z
	aU = A
	aV = B
	aW = C
	aX = D
	aY = E
	aZ = Y
	goto a
ew:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = q
	*(*int32)(unsafe.Add(a, uint32(a7))) = 89
	hl = b + 36
	u7 = int32(*(*uint16)(unsafe.Add(a, uint32(hl))))
	lY = u7 | 96
	*(*uint16)(unsafe.Add(a, uint32(hl))) = uint16(lY)
	ah = G
	ai = H
	aj = hl
	ac = lY
	aa = a8
	Z = b
	ad = a4
	ab = bc
	ak = I
	al = a5
	am = c
	an = e
	ao = J
	ap = d
	aq = K
	ar = L
	as = N
	at = O
	au = P
	ae = Q
	av = R
	aw = S
	af = T
	ax = U
	ay = V
	az = W
	aA = f
	ag = X
	aB = g
	aC = h
	aD = i
	aE = j
	aF = k
	aG = l
	aH = n
	aI = o
	aJ = p
	aK = q
	aL = r
	aM = s
	aN = t
	aO = u
	aP = v
	aQ = w
	aR = x
	aS = y
	aT = z
	aU = A
	aV = B
	aW = C
	aX = D
	aY = E
	aZ = Y
	goto a
b2:
	hr = 0
	ve = m.G1
	if ve == 2 {
		goto eA
	}
	dj = b
	l6 = hr
	fH = 95
	fI = d
eB:
	vn = m.G1
	if vn == 2 {
		goto eC
	}
	l7 = hr
eD:
	vu = m.G1
	if vu == 0 {
		goto eE
	}
	dN = l6
	l9 = hr
eF:
	vw = m.G1
	if vw == 0 {
		goto eG
	}
	hs = fH
eH:
	vA = m.G1
	mc = 0
	if base.B2i32(vA == mc)|base.B2i32(l7 == mc) != 0 {
		goto eI
	}
eJ:
	vD = m.G1
	if vD == 0 {
		goto G
	}
	ht = hs
eK:
	vE = m.G1
	if vE == 0 {
		goto eL
	}
G:
	vG = m.G1
	if vG == 0 {
		goto eM
	}
H:
	vS = m.G1
	if vS == 1 {
		bt = G
		bu = H
		bv = a7
		bw = dM
		bx = a8
		by = b
		bz = a4
		bA = bc
		bB = I
		bC = a5
		bD = c
		bE = bs
		bF = e
		bG = J
		bH = d
		bI = L
		bJ = N
		bK = O
		bL = P
		bM = Q
		bN = R
		bO = S
		bP = T
		bQ = U
		bR = V
		bS = W
		bT = f
		bU = X
		bV = g
		bW = h
		bX = i
		bY = j
		bZ = k
		b0 = l
		b1 = n
		b2 = o
		b3 = p
		b4 = q
		b5 = r
		b6 = s
		b7 = t
		b8 = u
		b9 = v
		ca = w
		cb = x
		cc = y
		cd = z
		ce = A
		cf = B
		cg = C
		ch = D
		ci = E
		cj = Y
		ck = 8
		goto c
	}
	goto b3
eA:
	vf = m.G2
	vg = m.G2
	vh = *(*int32)(unsafe.Add(a, uint32(vg)))
	*(*int32)(unsafe.Add(a, uint32(vf))) = vh - 16
	vi = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(vi)))
	vj = *(*int32)(unsafe.Add(a, uint32(fG)))
	vk = *(*int32)(unsafe.Add(a, uint32(fG)+4))
	vl = *(*int32)(unsafe.Add(a, uint32(fG)+8))
	vm = *(*int32)(unsafe.Add(a, uint32(fG)+12))
	dj = vk
	l6 = vm
	fH = vl
	fI = vj
	goto eB
eN:
	vJ = m.G2
	vK = *(*int32)(unsafe.Add(a, uint32(vJ)))
	*(*int32)(unsafe.Add(a, uint32(vK))) = 0
	vL = m.G2
	vM = m.G2
	vN = *(*int32)(unsafe.Add(a, uint32(vM)))
	*(*int32)(unsafe.Add(a, uint32(vL))) = vN + 4
	vO = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(vO)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fI
	*(*int32)(unsafe.Add(a, uint32(fJ)+4)) = dj
	*(*int32)(unsafe.Add(a, uint32(fJ)+8)) = hs
	*(*int32)(unsafe.Add(a, uint32(fJ)+12)) = dN
	vP = m.G2
	vQ = m.G2
	vR = *(*int32)(unsafe.Add(a, uint32(vQ)))
	*(*int32)(unsafe.Add(a, uint32(vP))) = vR + 16
	goto H
eC:
	vo = m.G2
	vp = m.G2
	vq = *(*int32)(unsafe.Add(a, uint32(vp)))
	*(*int32)(unsafe.Add(a, uint32(vo))) = vq - 4
	vr = m.G2
	vs = *(*int32)(unsafe.Add(a, uint32(vr)))
	vt = *(*int32)(unsafe.Add(a, uint32(vs)))
	l7 = vt
	goto eD
eE:
	vv = m.G0
	l8 = vv - 16
	m.G0 = l8
	dN = l8
	l9 = base.B2i32(fH != 95)
	goto eF
eG:
	if l9 != 0 {
		ht = fH
		goto eK
	}
	vx = *(*int32)(unsafe.Add(a, uint32(fI+8)))
	ma = vx + 96
	vy = *(*int32)(unsafe.Add(a, uint32(ma)))
	*(*int32)(unsafe.Add(a, uint32(ma))) = vy + 1
	vz = *(*int32)(unsafe.Add(a, uint32(dj+24)))
	mb = *(*int32)(unsafe.Add(a, uint32(vz)))
	*(*int32)(unsafe.Add(a, uint32(dN)+4)) = mb
	*(*int32)(unsafe.Add(a, uint32(dN))) = 18350339
	hs = mb
	goto eH
eI:
	m.StepsLeft = F - 1
	vB = Fn5494(m, fI, dj, 95, 2, dN)
	a = m.M
	F = m.StepsLeft
	vC = m.G1
	if vC == 1 {
		goto eN
	}
	goto eJ
eL:
	*(*int32)(unsafe.Add(a, uint32(dj+12))) = ht
	vF = int32(*(*uint8)(unsafe.Add(a, uint32(ht)+uint32(_consts[46]))))
	*(*int32)(unsafe.Add(a, uint32(dj+16))) = vF - 1
	goto G
eM:
	md = dj + 36
	vH = int32(*(*uint16)(unsafe.Add(a, uint32(md))))
	vI = vH | 96
	*(*uint16)(unsafe.Add(a, uint32(md))) = uint16(vI)
	m.G0 = dN + 16
	goto H
b5:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = w
	*(*int32)(unsafe.Add(a, uint32(a7))) = 109
	hu = b + 36
	vV = int32(*(*uint16)(unsafe.Add(a, uint32(hu))))
	me = vV | 96
	*(*uint16)(unsafe.Add(a, uint32(hu))) = uint16(me)
	ah = G
	ai = H
	aj = hu
	ac = me
	aa = a8
	Z = b
	ad = a4
	ab = bc
	ak = I
	al = a5
	am = c
	an = e
	ao = J
	ap = d
	aq = K
	ar = L
	as = N
	at = O
	au = P
	ae = Q
	av = R
	aw = S
	af = T
	ax = U
	ay = V
	az = W
	aA = f
	ag = X
	aB = g
	aC = h
	aD = i
	aE = j
	aF = k
	aG = l
	aH = n
	aI = o
	aJ = p
	aK = q
	aL = r
	aM = s
	aN = t
	aO = u
	aP = v
	aQ = w
	aR = x
	aS = y
	aT = z
	aU = A
	aV = B
	aW = C
	aX = D
	aY = E
	aZ = Y
	goto a
b7:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = x
	mf = 96
	*(*int32)(unsafe.Add(a, uint32(a7))) = mf
	hv = b + 36
	vX = int32(*(*uint16)(unsafe.Add(a, uint32(hv))))
	mg = vX | mf
	*(*uint16)(unsafe.Add(a, uint32(hv))) = uint16(mg)
	ah = G
	ai = H
	aj = hv
	ac = mg
	aa = a8
	Z = b
	ad = a4
	ab = bc
	ak = I
	al = a5
	am = c
	an = e
	ao = J
	ap = d
	aq = K
	ar = L
	as = N
	at = O
	au = P
	ae = Q
	av = R
	aw = S
	af = T
	ax = U
	ay = V
	az = W
	aA = f
	ag = X
	aB = g
	aC = h
	aD = i
	aE = j
	aF = k
	aG = l
	aH = n
	aI = o
	aJ = p
	aK = q
	aL = r
	aM = s
	aN = t
	aO = u
	aP = v
	aQ = w
	aR = x
	aS = y
	aT = z
	aU = A
	aV = B
	aW = C
	aX = D
	aY = E
	aZ = Y
	goto a
b9:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = y
	*(*int32)(unsafe.Add(a, uint32(a7))) = 97
	hw = b + 36
	vZ = int32(*(*uint16)(unsafe.Add(a, uint32(hw))))
	mh = vZ | 96
	*(*uint16)(unsafe.Add(a, uint32(hw))) = uint16(mh)
	ah = G
	ai = H
	aj = hw
	ac = mh
	aa = a8
	Z = b
	ad = a4
	ab = bc
	ak = I
	al = a5
	am = c
	an = e
	ao = J
	ap = d
	aq = K
	ar = L
	as = N
	at = O
	au = P
	ae = Q
	av = R
	aw = S
	af = T
	ax = U
	ay = V
	az = W
	aA = f
	ag = X
	aB = g
	aC = h
	aD = i
	aE = j
	aF = k
	aG = l
	aH = n
	aI = o
	aJ = p
	aK = q
	aL = r
	aM = s
	aN = t
	aO = u
	aP = v
	aQ = w
	aR = x
	aS = y
	aT = z
	aU = A
	aV = B
	aW = C
	aX = D
	aY = E
	aZ = Y
	goto a
cb:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = z
	*(*int32)(unsafe.Add(a, uint32(a7))) = 98
	hx = b + 36
	v1 = int32(*(*uint16)(unsafe.Add(a, uint32(hx))))
	mi = v1 | 96
	*(*uint16)(unsafe.Add(a, uint32(hx))) = uint16(mi)
	ah = G
	ai = H
	aj = hx
	ac = mi
	aa = a8
	Z = b
	ad = a4
	ab = bc
	ak = I
	al = a5
	am = c
	an = e
	ao = J
	ap = d
	aq = K
	ar = L
	as = N
	at = O
	au = P
	ae = Q
	av = R
	aw = S
	af = T
	ax = U
	ay = V
	az = W
	aA = f
	ag = X
	aB = g
	aC = h
	aD = i
	aE = j
	aF = k
	aG = l
	aH = n
	aI = o
	aJ = p
	aK = q
	aL = r
	aM = s
	aN = t
	aO = u
	aP = v
	aQ = w
	aR = x
	aS = y
	aT = z
	aU = A
	aV = B
	aW = C
	aX = D
	aY = E
	aZ = Y
	goto a
cd:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = A
	*(*int32)(unsafe.Add(a, uint32(a7))) = 99
	hy = b + 36
	v3 = int32(*(*uint16)(unsafe.Add(a, uint32(hy))))
	mj = v3 | 96
	*(*uint16)(unsafe.Add(a, uint32(hy))) = uint16(mj)
	ah = G
	ai = H
	aj = hy
	ac = mj
	aa = a8
	Z = b
	ad = a4
	ab = bc
	ak = I
	al = a5
	am = c
	an = e
	ao = J
	ap = d
	aq = K
	ar = L
	as = N
	at = O
	au = P
	ae = Q
	av = R
	aw = S
	af = T
	ax = U
	ay = V
	az = W
	aA = f
	ag = X
	aB = g
	aC = h
	aD = i
	aE = j
	aF = k
	aG = l
	aH = n
	aI = o
	aJ = p
	aK = q
	aL = r
	aM = s
	aN = t
	aO = u
	aP = v
	aQ = w
	aR = x
	aS = y
	aT = z
	aU = A
	aV = B
	aW = C
	aX = D
	aY = E
	aZ = Y
	goto a
cf:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = B
	*(*int32)(unsafe.Add(a, uint32(a7))) = 100
	hz = b + 36
	v5 = int32(*(*uint16)(unsafe.Add(a, uint32(hz))))
	mk = v5 | 96
	*(*uint16)(unsafe.Add(a, uint32(hz))) = uint16(mk)
	ah = G
	ai = H
	aj = hz
	ac = mk
	aa = a8
	Z = b
	ad = a4
	ab = bc
	ak = I
	al = a5
	am = c
	an = e
	ao = J
	ap = d
	aq = K
	ar = L
	as = N
	at = O
	au = P
	ae = Q
	av = R
	aw = S
	af = T
	ax = U
	ay = V
	az = W
	aA = f
	ag = X
	aB = g
	aC = h
	aD = i
	aE = j
	aF = k
	aG = l
	aH = n
	aI = o
	aJ = p
	aK = q
	aL = r
	aM = s
	aN = t
	aO = u
	aP = v
	aQ = w
	aR = x
	aS = y
	aT = z
	aU = A
	aV = B
	aW = C
	aX = D
	aY = E
	aZ = Y
	goto a
ch:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = C
	*(*int32)(unsafe.Add(a, uint32(a7))) = 19
	hA = b + 36
	v7 = int32(*(*uint16)(unsafe.Add(a, uint32(hA))))
	ml = v7 | 96
	*(*uint16)(unsafe.Add(a, uint32(hA))) = uint16(ml)
	ah = G
	ai = H
	aj = hA
	ac = ml
	aa = a8
	Z = b
	ad = a4
	ab = bc
	ak = I
	al = a5
	am = c
	an = e
	ao = J
	ap = d
	aq = K
	ar = L
	as = N
	at = O
	au = P
	ae = Q
	av = R
	aw = S
	af = T
	ax = U
	ay = V
	az = W
	aA = f
	ag = X
	aB = g
	aC = h
	aD = i
	aE = j
	aF = k
	aG = l
	aH = n
	aI = o
	aJ = p
	aK = q
	aL = r
	aM = s
	aN = t
	aO = u
	aP = v
	aQ = w
	aR = x
	aS = y
	aT = z
	aU = A
	aV = B
	aW = C
	aX = D
	aY = E
	aZ = Y
	goto a
cj:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = D
	*(*int32)(unsafe.Add(a, uint32(a7))) = 101
	hB = b + 36
	v9 = int32(*(*uint16)(unsafe.Add(a, uint32(hB))))
	mm = v9 | 96
	*(*uint16)(unsafe.Add(a, uint32(hB))) = uint16(mm)
	ah = G
	ai = H
	aj = hB
	ac = mm
	aa = a8
	Z = b
	ad = a4
	ab = bc
	ak = I
	al = a5
	am = c
	an = e
	ao = J
	ap = d
	aq = K
	ar = L
	as = N
	at = O
	au = P
	ae = Q
	av = R
	aw = S
	af = T
	ax = U
	ay = V
	az = W
	aA = f
	ag = X
	aB = g
	aC = h
	aD = i
	aE = j
	aF = k
	aG = l
	aH = n
	aI = o
	aJ = p
	aK = q
	aL = r
	aM = s
	aN = t
	aO = u
	aP = v
	aQ = w
	aR = x
	aS = y
	aT = z
	aU = A
	aV = B
	aW = C
	aX = D
	aY = E
	aZ = Y
	goto a
cl:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = E
	*(*int32)(unsafe.Add(a, uint32(a7))) = 102
	hC = b + 36
	wb = int32(*(*uint16)(unsafe.Add(a, uint32(hC))))
	mn = wb | 96
	*(*uint16)(unsafe.Add(a, uint32(hC))) = uint16(mn)
	ah = G
	ai = H
	aj = hC
	ac = mn
	aa = a8
	Z = b
	ad = a4
	ab = bc
	ak = I
	al = a5
	am = c
	an = e
	ao = J
	ap = d
	aq = K
	ar = L
	as = N
	at = O
	au = P
	ae = Q
	av = R
	aw = S
	af = T
	ax = U
	ay = V
	az = W
	aA = f
	ag = X
	aB = g
	aC = h
	aD = i
	aE = j
	aF = k
	aG = l
	aH = n
	aI = o
	aJ = p
	aK = q
	aL = r
	aM = s
	aN = t
	aO = u
	aP = v
	aQ = w
	aR = x
	aS = y
	aT = z
	aU = A
	aV = B
	aW = C
	aX = D
	aY = E
	aZ = Y
	goto a
cn:
	if a5 != 0 {
		goto eO
	}
	wd = *(*int32)(unsafe.Add(a, uint32(a4+8)))
	hD = wd
eP:
	we = base.B2i32(hD != 146)
	if hD != 146 {
		dk = we
		cQ = bc
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+16))) = f
	*(*int32)(unsafe.Add(a, uint32(a7))) = 103
	hE = b + 36
	wf = int32(*(*uint16)(unsafe.Add(a, uint32(hE))))
	mp = wf | 96
	*(*uint16)(unsafe.Add(a, uint32(hE))) = uint16(mp)
	ah = G
	ai = H
	aj = hE
	ac = mp
	aa = a8
	Z = b
	ad = a4
	ab = bc
	ak = I
	al = a5
	am = c
	an = e
	ao = J
	ap = d
	aq = K
	ar = L
	as = N
	at = O
	au = P
	ae = Q
	av = R
	aw = S
	af = T
	ax = U
	ay = V
	az = W
	aA = f
	ag = X
	aB = g
	aC = h
	aD = i
	aE = j
	aF = k
	aG = l
	aH = n
	aI = o
	aJ = p
	aK = q
	aL = r
	aM = s
	aN = t
	aO = u
	aP = v
	aQ = w
	aR = x
	aS = y
	aT = z
	aU = A
	aV = B
	aW = C
	aX = D
	aY = E
	aZ = Y
	goto a
eO:
	hD = int32(uint32(a4) >> 17)
	goto eP
cp:
	mq = base.B2i32(fK == 33)
	if fK == 33 {
		mv = mq
		hI = hF
		goto cv
	}
	mr = mq
	goto cq
cr:
	if a5 != 0 {
		hG = dk
		hH = cQ
		goto y
	}
	wi = *(*int32)(unsafe.Add(a, uint32(a4+12)))
	fL = wi
	eK = cQ
	goto z
cs:
	ms = hG
	goto ct
cu:
	mt = a8 | fL&8194
	if mt != 0 {
		ah = G
		ai = H
		aj = a7
		ac = mt
		aa = a8
		Z = b
		ad = a4
		ab = eK
		ak = I
		al = a5
		am = c
		an = e
		ao = J
		ap = d
		aq = K
		ar = L
		as = N
		at = O
		au = P
		ae = Q
		av = R
		aw = S
		af = T
		ax = U
		ay = V
		az = W
		aA = f
		ag = X
		aB = g
		aC = h
		aD = i
		aE = j
		aF = k
		aG = l
		aH = n
		aI = o
		aJ = p
		aK = q
		aL = r
		aM = s
		aN = t
		aO = u
		aP = v
		aQ = w
		aR = x
		aS = y
		aT = z
		aU = A
		aV = B
		aW = C
		aX = D
		aY = E
		aZ = Y
		goto a
	}
	mu = b + 16
	*(*int32)(unsafe.Add(a, uint32(mu))) = i
	*(*int32)(unsafe.Add(a, uint32(a7))) = 6
	ah = G
	ai = H
	aj = a7
	ac = mu
	aa = a8
	Z = b
	ad = a4
	ab = eK
	ak = I
	al = a5
	am = c
	an = e
	ao = J
	ap = d
	aq = K
	ar = L
	as = N
	at = O
	au = P
	ae = Q
	av = R
	aw = S
	af = T
	ax = U
	ay = V
	az = W
	aA = f
	ag = X
	aB = g
	aC = h
	aD = i
	aE = j
	aF = k
	aG = l
	aH = n
	aI = o
	aJ = p
	aK = q
	aL = r
	aM = s
	aN = t
	aO = u
	aP = v
	aQ = w
	aR = x
	aS = y
	aT = z
	aU = A
	aV = B
	aW = C
	aX = D
	aY = E
	aZ = Y
	goto a
cw:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = p
	*(*int32)(unsafe.Add(a, uint32(a7))) = 108
	hJ = b + 36
	wm = int32(*(*uint16)(unsafe.Add(a, uint32(hJ))))
	mw = wm | 96
	*(*uint16)(unsafe.Add(a, uint32(hJ))) = uint16(mw)
	ah = G
	ai = H
	aj = hJ
	ac = mw
	aa = a8
	Z = b
	ad = a4
	ab = hI
	ak = I
	al = a5
	am = c
	an = e
	ao = J
	ap = d
	aq = K
	ar = L
	as = N
	at = O
	au = P
	ae = Q
	av = R
	aw = S
	af = T
	ax = U
	ay = V
	az = W
	aA = f
	ag = X
	aB = g
	aC = h
	aD = i
	aE = j
	aF = k
	aG = l
	aH = n
	aI = o
	aJ = p
	aK = q
	aL = r
	aM = s
	aN = t
	aO = u
	aP = v
	aQ = w
	aR = x
	aS = y
	aT = z
	aU = A
	aV = B
	aW = C
	aX = D
	aY = E
	aZ = Y
	goto a
cx:
	wo = base.B2i32(eL != 3809)
	if eL != 3809 {
		bf = dO
		bk = wo
		bd = fM
		bg = cp
		bh = cq
		bi = eM
		goto b
	}
	wp = *(*int32)(unsafe.Add(a, uint32(b+24)))
	mx = *(*int32)(unsafe.Add(a, uint32(wp)))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 9
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = mx + 2
	fN = c + 48
	hK = mx
	goto cy
cz:
	m.StepsLeft = F - 1
	wr = Fn5494(m, d, b, 77, 2, fN)
	a = m.M
	F = m.StepsLeft
	ws = m.G1
	if ws == 1 {
		bt = G
		bu = H
		bv = dO
		bw = fN
		bx = hK
		by = b
		bz = cp
		bA = cq
		bB = I
		bC = eM
		bD = c
		bE = bs
		bF = e
		bG = J
		bH = d
		bI = L
		bJ = N
		bK = O
		bL = P
		bM = Q
		bN = R
		bO = S
		bP = T
		bQ = U
		bR = V
		bS = W
		bT = f
		bU = X
		bV = g
		bW = h
		bX = i
		bY = j
		bZ = k
		b0 = l
		b1 = n
		b2 = o
		b3 = p
		b4 = q
		b5 = r
		b6 = s
		b7 = t
		b8 = u
		b9 = v
		ca = w
		cb = x
		cc = y
		cd = z
		ce = A
		cf = B
		cg = C
		ch = D
		ci = E
		cj = Y
		ck = 9
		goto c
	}
	dl = wr
	goto cA
cB:
	fO = dl + 8
	my = *(*int32)(unsafe.Add(a, uint32(fO)))
	hL = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(my+4))) = hL
	if hL != 0 {
		goto eQ
	}
eR:
	mz = *(*int32)(unsafe.Add(a, uint32(cq)))
	mA = *(*int32)(unsafe.Add(a, uint32(mz+8)))
	mB = 4
	hM = *(*int32)(unsafe.Add(a, uint32(mz+mB)))
	*(*int32)(unsafe.Add(a, uint32(mA+mB))) = hM
	if hM != 0 {
		goto eS
	}
eT:
	wu = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = wu
	*(*int32)(unsafe.Add(a, uint32(cq))) = dl
	*(*int32)(unsafe.Add(a, uint32(fO))) = dO
	fP = *(*int32)(unsafe.Add(a, uint32(cp)))
	mC = base.B2i32(fP == 0)
	if fP == 0 {
		ah = G
		ai = H
		aj = fP
		ac = mC
		aa = dl
		Z = b
		ad = cp
		ab = cq
		ak = I
		al = fO
		am = c
		an = e
		ao = J
		ap = d
		aq = K
		ar = L
		as = N
		at = O
		au = P
		ae = Q
		av = R
		aw = S
		af = T
		ax = U
		ay = V
		az = W
		aA = f
		ag = X
		aB = g
		aC = h
		aD = i
		aE = j
		aF = k
		aG = l
		aH = n
		aI = o
		aJ = p
		aK = q
		aL = r
		aM = s
		aN = t
		aO = u
		aP = v
		aQ = w
		aR = x
		aS = y
		aT = z
		aU = A
		aV = B
		aW = C
		aX = D
		aY = E
		aZ = Y
		goto a
	}
	mD = fP + 8
	*(*int32)(unsafe.Add(a, uint32(mD))) = dl
	ah = G
	ai = H
	aj = mD
	ac = mC
	aa = dl
	Z = b
	ad = cp
	ab = cq
	ak = I
	al = fO
	am = c
	an = e
	ao = J
	ap = d
	aq = K
	ar = L
	as = N
	at = O
	au = P
	ae = Q
	av = R
	aw = S
	af = T
	ax = U
	ay = V
	az = W
	aA = f
	ag = X
	aB = g
	aC = h
	aD = i
	aE = j
	aF = k
	aG = l
	aH = n
	aI = o
	aJ = p
	aK = q
	aL = r
	aM = s
	aN = t
	aO = u
	aP = v
	aQ = w
	aR = x
	aS = y
	aT = z
	aU = A
	aV = B
	aW = C
	aX = D
	aY = E
	aZ = Y
	goto a
eQ:
	*(*int32)(unsafe.Add(a, uint32(hL+8))) = my
	goto eR
eS:
	*(*int32)(unsafe.Add(a, uint32(hM+8))) = mA
	goto eT
cC:
	ww = base.B2i32(13 < uint32(bd))
	if 13 < uint32(bd) {
		ah = G
		ai = H
		aj = bf
		ac = ww
		aa = bd
		Z = b
		ad = bg
		ab = bh
		ak = I
		al = bi
		am = c
		an = e
		ao = J
		ap = d
		aq = K
		ar = L
		as = N
		at = O
		au = P
		ae = Q
		av = R
		aw = S
		af = T
		ax = U
		ay = V
		az = W
		aA = f
		ag = X
		aB = g
		aC = h
		aD = i
		aE = j
		aF = k
		aG = l
		aH = n
		aI = o
		aJ = p
		aK = q
		aL = r
		aM = s
		aN = t
		aO = u
		aP = v
		aQ = w
		aR = x
		aS = y
		aT = z
		aU = A
		aV = B
		aW = C
		aX = D
		aY = E
		aZ = Y
		goto a
	}
	mE = base.B2i32(int32(1)<<(uint(bd)%32)&12672 == 0)
	if int32(1)<<(uint(bd)%32)&12672 == 0 {
		ah = G
		ai = H
		aj = bf
		ac = mE
		aa = bd
		Z = b
		ad = bg
		ab = bh
		ak = I
		al = bi
		am = c
		an = e
		ao = J
		ap = d
		aq = K
		ar = L
		as = N
		at = O
		au = P
		ae = Q
		av = R
		aw = S
		af = T
		ax = U
		ay = V
		az = W
		aA = f
		ag = X
		aB = g
		aC = h
		aD = i
		aE = j
		aF = k
		aG = l
		aH = n
		aI = o
		aJ = p
		aK = q
		aL = r
		aM = s
		aN = t
		aO = u
		aP = v
		aQ = w
		aR = x
		aS = y
		aT = z
		aU = A
		aV = B
		aW = C
		aX = D
		aY = E
		aZ = Y
		goto a
	}
	mF = mE
	goto cD
cE:
	cR = *(*int32)(unsafe.Add(a, uint32(dm+4)))
	wy = base.B2i32(cR == 0)
	if cR == 0 {
		ah = G
		ai = H
		aj = cR
		ac = wy
		aa = cB
		Z = b
		ad = bl
		ab = cr
		ak = I
		al = cC
		am = c
		an = e
		ao = J
		ap = d
		aq = K
		ar = L
		as = N
		at = O
		au = P
		ae = Q
		av = R
		aw = S
		af = T
		ax = U
		ay = V
		az = W
		aA = f
		ag = X
		aB = g
		aC = h
		aD = i
		aE = j
		aF = k
		aG = l
		aH = n
		aI = o
		aJ = p
		aK = q
		aL = r
		aM = s
		aN = t
		aO = u
		aP = v
		aQ = w
		aR = x
		aS = y
		aT = z
		aU = A
		aV = B
		aW = C
		aX = D
		aY = E
		aZ = Y
		goto a
	}
	mG = *(*int32)(unsafe.Add(a, uint32(cR)))
	wz = base.B2i32(mG != 2)
	if mG != 2 {
		ah = G
		ai = H
		aj = cR
		ac = wz
		aa = cB
		Z = b
		ad = bl
		ab = cr
		ak = I
		al = cC
		am = c
		an = e
		ao = J
		ap = d
		aq = K
		ar = L
		as = N
		at = O
		au = P
		ae = Q
		av = R
		aw = S
		af = T
		ax = U
		ay = V
		az = W
		aA = f
		ag = X
		aB = g
		aC = h
		aD = i
		aE = j
		aF = k
		aG = l
		aH = n
		aI = o
		aJ = p
		aK = q
		aL = r
		aM = s
		aN = t
		aO = u
		aP = v
		aQ = w
		aR = x
		aS = y
		aT = z
		aU = A
		aV = B
		aW = C
		aX = D
		aY = E
		aZ = Y
		goto a
	}
	mH = *(*int32)(unsafe.Add(a, uint32(cR+12)))
	wA = base.B2i32(mH != 25)
	if mH != 25 {
		ah = G
		ai = H
		aj = cR
		ac = wA
		aa = cB
		Z = b
		ad = bl
		ab = cr
		ak = I
		al = cC
		am = c
		an = e
		ao = J
		ap = d
		aq = K
		ar = L
		as = N
		at = O
		au = P
		ae = Q
		av = R
		aw = S
		af = T
		ax = U
		ay = V
		az = W
		aA = f
		ag = X
		aB = g
		aC = h
		aD = i
		aE = j
		aF = k
		aG = l
		aH = n
		aI = o
		aJ = p
		aK = q
		aL = r
		aM = s
		aN = t
		aO = u
		aP = v
		aQ = w
		aR = x
		aS = y
		aT = z
		aU = A
		aV = B
		aW = C
		aX = D
		aY = E
		aZ = Y
		goto a
	}
	cD = cR
	fQ = cr
eU:
	F--
	if F < 0 {
		F = base.StepsOut(m, F)
	}
	wB = *(*int32)(unsafe.Add(a, uint32(cD+24)))
	bm = *(*int32)(unsafe.Add(a, uint32(wB)))
	cS = bm & 1
	if cS == 0 {
		goto eV
	}
	if bm&256 == 0 {
		hN = fQ
		goto I
	}
	mJ = int32(uint32(bm)>>1) & 7
eW:
	if mJ != 0 {
		dn = fQ
		goto s
	}
	eN = *(*int32)(unsafe.Add(a, uint32(cD+4)))
	wE = base.B2i32(eN == 0)
	if eN == 0 {
		dn = wE
		goto s
	}
	mK = *(*int32)(unsafe.Add(a, uint32(eN)))
	wF = base.B2i32(mK != 2)
	if mK != 2 {
		dn = wF
		goto s
	}
	mL = *(*int32)(unsafe.Add(a, uint32(eN+12)))
	mM = base.B2i32(mL == 25)
	if mL == 25 {
		cD = eN
		fQ = mM
		goto eU
	}
	dn = mM
s:
	if cS != 0 {
		hN = dn
		goto I
	}
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(bm+12))))
	wG = base.B2i32(mN&16 == 0)
	if mN&16 == 0 {
		ah = G
		ai = H
		aj = wG
		ac = cD
		aa = bm
		Z = b
		ad = bl
		ab = dn
		ak = I
		al = cS
		am = c
		an = e
		ao = J
		ap = d
		aq = K
		ar = L
		as = N
		at = O
		au = P
		ae = Q
		av = R
		aw = S
		af = T
		ax = U
		ay = V
		az = W
		aA = f
		ag = X
		aB = g
		aC = h
		aD = i
		aE = j
		aF = k
		aG = l
		aH = n
		aI = o
		aJ = p
		aK = q
		aL = r
		aM = s
		aN = t
		aO = u
		aP = v
		aQ = w
		aR = x
		aS = y
		aT = z
		aU = A
		aV = B
		aW = C
		aX = D
		aY = E
		aZ = Y
		goto a
	}
	mO = *(*int32)(unsafe.Add(a, uint32(bm+16)))
	wH = base.B2i32(mO != 1)
	if mO != 1 {
		ah = G
		ai = H
		aj = wH
		ac = cD
		aa = bm
		Z = b
		ad = bl
		ab = dn
		ak = I
		al = cS
		am = c
		an = e
		ao = J
		ap = d
		aq = K
		ar = L
		as = N
		at = O
		au = P
		ae = Q
		av = R
		aw = S
		af = T
		ax = U
		ay = V
		az = W
		aA = f
		ag = X
		aB = g
		aC = h
		aD = i
		aE = j
		aF = k
		aG = l
		aH = n
		aI = o
		aJ = p
		aK = q
		aL = r
		aM = s
		aN = t
		aO = u
		aP = v
		aQ = w
		aR = x
		aS = y
		aT = z
		aU = A
		aV = B
		aW = C
		aX = D
		aY = E
		aZ = Y
		goto a
	}
	wI = *(*int32)(unsafe.Add(a, uint32(bm+8)))
	hO = dn
	hP = wI
eX:
	wK = base.B2i32(hP != 152)
	if hP != 152 {
		ah = G
		ai = H
		aj = wK
		ac = cD
		aa = bm
		Z = b
		ad = bl
		ab = hO
		ak = I
		al = cS
		am = c
		an = e
		ao = J
		ap = d
		aq = K
		ar = L
		as = N
		at = O
		au = P
		ae = Q
		av = R
		aw = S
		af = T
		ax = U
		ay = V
		az = W
		aA = f
		ag = X
		aB = g
		aC = h
		aD = i
		aE = j
		aF = k
		aG = l
		aH = n
		aI = o
		aJ = p
		aK = q
		aL = r
		aM = s
		aN = t
		aO = u
		aP = v
		aQ = w
		aR = x
		aS = y
		aT = z
		aU = A
		aV = B
		aW = C
		aX = D
		aY = E
		aZ = Y
		goto a
	}
	wL = *(*int32)(unsafe.Add(a, uint32(b+24)))
	wM = *(*int32)(unsafe.Add(a, uint32(wL)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = wM + 2
	fR = c + 16
	fS = cD
	hQ = bm
	fT = hO
	fU = cS
	goto cF
I:
	wJ = base.B2i32(bm&270 != 258)
	if bm&270 != 258 {
		ah = G
		ai = H
		aj = wJ
		ac = cD
		aa = bm
		Z = b
		ad = bl
		ab = hN
		ak = I
		al = cS
		am = c
		an = e
		ao = J
		ap = d
		aq = K
		ar = L
		as = N
		at = O
		au = P
		ae = Q
		av = R
		aw = S
		af = T
		ax = U
		ay = V
		az = W
		aA = f
		ag = X
		aB = g
		aC = h
		aD = i
		aE = j
		aF = k
		aG = l
		aH = n
		aI = o
		aJ = p
		aK = q
		aL = r
		aM = s
		aN = t
		aO = u
		aP = v
		aQ = w
		aR = x
		aS = y
		aT = z
		aU = A
		aV = B
		aW = C
		aX = D
		aY = E
		aZ = Y
		goto a
	}
	hO = hN
	hP = int32(uint32(bm) >> 17)
	goto eX
eV:
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(bm+12))))
	wC = base.B2i32(mI&16 == 0)
	if mI&16 == 0 {
		ah = G
		ai = H
		aj = wC
		ac = cD
		aa = bm
		Z = b
		ad = bl
		ab = fQ
		ak = I
		al = cS
		am = c
		an = e
		ao = J
		ap = d
		aq = K
		ar = L
		as = N
		at = O
		au = P
		ae = Q
		av = R
		aw = S
		af = T
		ax = U
		ay = V
		az = W
		aA = f
		ag = X
		aB = g
		aC = h
		aD = i
		aE = j
		aF = k
		aG = l
		aH = n
		aI = o
		aJ = p
		aK = q
		aL = r
		aM = s
		aN = t
		aO = u
		aP = v
		aQ = w
		aR = x
		aS = y
		aT = z
		aU = A
		aV = B
		aW = C
		aX = D
		aY = E
		aZ = Y
		goto a
	}
	wD = *(*int32)(unsafe.Add(a, uint32(bm+16)))
	mJ = wD
	goto eW
cG:
	m.StepsLeft = F - 1
	wO = Fn5494(m, d, fS, 77, 2, fR)
	a = m.M
	F = m.StepsLeft
	wP = m.G1
	if wP == 1 {
		bt = G
		bu = H
		bv = fR
		bw = fS
		bx = hQ
		by = b
		bz = bl
		bA = fT
		bB = I
		bC = fU
		bD = c
		bE = bs
		bF = e
		bG = J
		bH = d
		bI = L
		bJ = N
		bK = O
		bL = P
		bM = Q
		bN = R
		bO = S
		bP = T
		bQ = U
		bR = V
		bS = W
		bT = f
		bU = X
		bV = g
		bW = h
		bX = i
		bY = j
		bZ = k
		b0 = l
		b1 = n
		b2 = o
		b3 = p
		b4 = q
		b5 = r
		b6 = s
		b7 = t
		b8 = u
		b9 = v
		ca = w
		cb = x
		cc = y
		cd = z
		ce = A
		cf = B
		cg = C
		ch = D
		ci = E
		cj = Y
		ck = 10
		goto c
	}
	mP = wO
	goto cH
cI:
	fV = *(*int32)(unsafe.Add(a, uint32(b+8)))
	eO = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(fV+4))) = eO
	mQ = base.B2i32(eO == 0)
	if eO == 0 {
		ah = G
		ai = H
		aj = eO
		ac = mQ
		aa = fV
		Z = b
		ad = bl
		ab = fT
		ak = I
		al = fU
		am = c
		an = e
		ao = J
		ap = d
		aq = K
		ar = L
		as = N
		at = O
		au = P
		ae = Q
		av = R
		aw = S
		af = T
		ax = U
		ay = V
		az = W
		aA = f
		ag = X
		aB = g
		aC = h
		aD = i
		aE = j
		aF = k
		aG = l
		aH = n
		aI = o
		aJ = p
		aK = q
		aL = r
		aM = s
		aN = t
		aO = u
		aP = v
		aQ = w
		aR = x
		aS = y
		aT = z
		aU = A
		aV = B
		aW = C
		aX = D
		aY = E
		aZ = Y
		goto a
	}
	mR = eO + 8
	*(*int32)(unsafe.Add(a, uint32(mR))) = fV
	mS = mR
	mT = mQ
	mU = fV
	goto cJ
cK:
	if ag == 0 {
		dR = ac
		dS = aa
		dT = ad
		dq = ab
		goto j
	}
	cT = *(*int32)(unsafe.Add(a, uint32(Z+24)))
	do = Z + 12
	wS = *(*int32)(unsafe.Add(a, uint32(do)))
	switch wS - 7 {
	case 0:
		goto eY
	default:
		dR = do
		dS = aa
		dT = cT
		dq = ab
	case 21:
		goto eZ
	case 22:
		goto e0
	}
j:
	if af == 0 {
		fY = dR
		eR = dS
		eS = dT
		goto t
	}
	eP = Z + 12
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	fW = eQ - 15
	switch fW {
	case 0:
		goto e1
	case 1, 2, 3, 4, 5, 7:
		fY = fW
		eR = eQ
		eS = eP
		goto t
	case 6:
		goto e2
	case 8:
		fX = 83
		goto u
	default:
	}
	if eQ != 82 {
		fY = fW
		eR = eQ
		eS = eP
		goto t
	}
	fX = 86
u:
	*(*int32)(unsafe.Add(a, uint32(eP))) = fX
	fY = fW
	eR = eQ
	eS = eP
t:
	if bs == 0 {
		goto e3
	}
	hU = *(*int32)(unsafe.Add(a, uint32(Z+12)))
	wU = base.B2i32(hU == 81)
	if hU == 81 {
		hX = wU
		hY = eR
		hZ = eS
		h0 = dq
		h1 = 0
		goto v
	}
	m0 = 1
	wV = int32(*(*uint16)(unsafe.Add(a, uint32(hU<<(uint(m0)%32))+uint32(_consts[47]))))
	m1 = Z + 24
	hV = wV + 17973312
	fZ = 0
	f0 = m0
e4:
	F--
	if F < 0 {
		F = base.StepsOut(m, F)
	}
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(hV))))
	m2 = base.B2i32(hW == 79)
	if m2 == 0 {
		goto e5
	}
	wX = *(*int32)(unsafe.Add(a, uint32(m1)))
	wY = *(*int32)(unsafe.Add(a, uint32(fZ+wX)))
	if ae != wY {
		goto e6
	}
	m3 = 0
e7:
	m4 = m3
e8:
	hV = hV + 1
	fZ = fZ + 4
	f0 = m4
	goto e4
e:
	mZ = Z + 16
	*(*int32)(unsafe.Add(a, uint32(mZ))) = dp
	*(*int32)(unsafe.Add(a, uint32(do))) = dQ
	dR = do
	dS = dp
	dT = cT
	dq = mZ
	goto j
eY:
	hT = 0
	wT = *(*int32)(unsafe.Add(a, uint32(cT)))
	mY = wT - 1
	switch mY {
	case 0:
		dQ = 4
		dp = hT
		goto e
	default:
		dR = do
		dS = hT
		dT = cT
		dq = mY
		goto j
	case 2:
		goto e9
	}
e0:
	hS = *(*int32)(unsafe.Add(a, uint32(cT+4)))
	mX = hS - 1
	switch mX {
	case 0:
		dQ = 2
		dp = hS
		goto e
	default:
		dR = do
		dS = hS
		dT = cT
		dq = mX
		goto j
	case 2:
		goto fa
	}
eZ:
	hR = *(*int32)(unsafe.Add(a, uint32(cT+4)))
	mV = hR - 1
	switch mV {
	case 0:
		dQ = 0
		dp = hR
		goto e
	default:
		dR = do
		dS = hR
		dT = cT
		dq = mV
		goto j
	case 2:
	}
	mW = 1
	dQ = mW
	dp = mW
	goto e
fa:
	dQ = 3
	dp = 1
	goto e
e9:
	dQ = 5
	dp = hT
	goto e
e1:
	fX = 85
	goto u
e2:
	fX = 84
	goto u
v:
	wZ = *(*int32)(unsafe.Add(a, uint32(Z)))
	m5 = wZ
	m6 = hX
	m7 = hY
	m8 = hZ
	m9 = h0
	na = h1
	goto cL
e3:
	hX = fY
	hY = eR
	hZ = eS
	h0 = dq
	h1 = 0
	goto v
e5:
	wW = base.B2i32(hW == 0)
	if hW == 0 {
		hX = m1
		hY = wW
		hZ = fZ
		h0 = m2
		h1 = f0
		goto v
	}
	m4 = f0
	goto e8
e6:
	m3 = f0
	goto e7
cN:
	if nb != 1 {
		f2 = f1
		f3 = eT
		goto w
	}
	w1 = int32(*(*uint8)(unsafe.Add(a, uint32(h4+32))))
	nL = 1
	switch int32(uint32(w1)>>(uint(nL)%32))&3 - nL {
	case 0:
		goto fb
	case 1:
		goto fc
	default:
		f2 = f1
		f3 = eT
	}
w:
	nO = h4 + 4
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	if nP != 0 {
		G = h2
		H = h3
		ks = nO
		kt = nc
		cm = nd
		b = nP
		eA = ne
		be = nf
		I = h5
		bj = ng
		c = h6
		bs = h7
		e = f2
		J = h8
		d = nh
		K = ni
		L = h9
		N = ia
		O = f3
		P = ib
		Q = nj
		R = ic
		S = id
		T = nk
		U = ie
		V = ig
		W = ih
		f = nl
		X = nm
		g = nn
		h = no
		i = np
		j = nq
		k = nr
		l = ns
		n = nt
		o = nu
		p = nv
		q = nw
		r = nx
		s = ny
		t = nz
		u = nA
		v = nB
		w = nC
		x = nD
		y = nE
		z = nF
		A = nG
		B = nH
		C = nI
		D = nJ
		E = nK
		Y = ii
		goto a5
	}
	goto cO
fc:
	nM = eT - 1
	if nM != 0 {
		goto fd
	}
	nN = ii
fe:
	f2 = nN
	f3 = nM
	goto w
fb:
	f2 = 0
	f3 = eT + 1
	goto w
fd:
	nN = f1
	goto fe
cQ:
	if nT == 0 {
		goto l
	}
	n3 = 4
	w3 = *(*int32)(unsafe.Add(a, uint32(nZ+n3)))
	f5 = *(*int32)(unsafe.Add(a, uint32(w3+n3)))
	w4 = *(*int32)(unsafe.Add(a, uint32(f5)))
	if w4 != 2 {
		goto l
	}
	w5 = *(*int32)(unsafe.Add(a, uint32(f5+12)))
	if w5 != 27 {
		goto l
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(f5+8)))
	n5 = 4
	ij = *(*int32)(unsafe.Add(a, uint32(f5+n5)))
	*(*int32)(unsafe.Add(a, uint32(n4+n5))) = ij
	if ij == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(ij+8))) = n4
l:
	ik = f4 + 108
	w6 = *(*int32)(unsafe.Add(a, uint32(ik)))
	if w6 == 0 {
		goto J
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(ik)))
	n7 = 0
	*(*int32)(unsafe.Add(a, uint32(ik))) = n7
	if n6 == n7 {
		goto J
	}
	n8 = n6 + 4
	w7 = *(*int32)(unsafe.Add(a, uint32(n8)))
	*(*int64)(unsafe.Add(a, uint32(n8))) = 0
	m.StepsLeft = F - 1
	Fn4609(m, w7)
	a = m.M
	F = m.StepsLeft
J:
	il = f4 + 104
	w8 = *(*int32)(unsafe.Add(a, uint32(il)))
	if w8 == 0 {
		goto K
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(il)))
	oa = 0
	*(*int32)(unsafe.Add(a, uint32(il))) = oa
	if n9 == oa {
		goto K
	}
	ob = n9 + 4
	w9 = *(*int32)(unsafe.Add(a, uint32(ob)))
	*(*int64)(unsafe.Add(a, uint32(ob))) = 0
	m.StepsLeft = F - 1
	Fn4609(m, w9)
	a = m.M
	F = m.StepsLeft
K:
	m.G0 = f4 + 112
	goto cR
Y:
	xl = *(*int32)(unsafe.Add(a, uint32(iw)))
	ix = *(*int32)(unsafe.Add(a, uint32(xl+4)))
	*(*int32)(unsafe.Add(a, uint32(dU)+12)) = ix
	iy = base.B2i32(ix == 2)
	cU = ix
	goto Z
aa:
	if iy != 0 {
		oL = cU
		goto az
	}
	ol = *(*int32)(unsafe.Add(a, uint32(cU)))
	om = 0
	on = base.B2i32(ol&8192 == om)
	if on == om {
		goto ff
	}
	xn = *(*int32)(unsafe.Add(a, uint32(cU+12)))
	xo = *(*int32)(unsafe.Add(a, uint32(cU+20)))
	iz = xn
	oo = xo
fg:
	iA = base.B2i32(iz == 0)
	op = on
	f7 = iz
	iB = oo
	goto ab
ff:
	iz = int32(uint32(ol)>>15) & 127
	oo = cU + 12
	goto fg
ac:
	if iA != 0 {
		oK = cU
		goto aw
	}
	oq = 0
	iC = f6 + 4
	goto ad
af:
	iD = *(*int32)(unsafe.Add(a, uint32(iB+f8<<2)))
	xr = int32(*(*uint8)(unsafe.Add(a, uint32(iD)+1)))
	if xr&32 != 0 {
		goto fh
	}
	xs = *(*int32)(unsafe.Add(a, uint32(iD+20)))
	iE = xs
fi:
	ou = *(*int32)(unsafe.Add(a, uint32(iE)))
	iF = ou
	dr = iE
	eV = base.B2i32(ou&65531 == 9)
	goto ag
fh:
	iE = iD + 12
	goto fi
ah:
	if eV != 0 {
		cW = dr
		dt = eV
		du = eU
		goto d
	}
	if iF&65535 == 11 {
		cW = dr
		dt = eV
		du = eU
		goto d
	}
	xu = *(*int32)(unsafe.Add(a, uint32(dr+8)))
	f9 = xu & -2
	if f9 == 0 {
		cW = dr
		dt = f9
		du = eU
		goto d
	}
	xv = *(*int32)(unsafe.Add(a, uint32(dr+16)))
	ov = xv & -2
	ow = f9
	ds = f9
	goto ai
ak:
	xx = *(*int32)(unsafe.Add(a, uint32(dV)))
	oy = xx - 1
	switch oy {
	case 0, 3:
	default:
		cW = dV
		dt = ds
		du = oy
		goto d
	}
	gb = base.B2i32(ga != dV)
	goto al
am:
	if gb != 0 {
		oI = ga
		iL = dV
		iM = gb
		goto ar
	}
	xz = *(*int32)(unsafe.Add(a, uint32(iC)))
	xA = *(*int32)(unsafe.Add(a, uint32(xz+36)))
	eW = ds
fj:
	F--
	if F < 0 {
		F = base.StepsOut(m, F)
	}
	xB = *(*int32)(unsafe.Add(a, uint32(eW)))
	oz = base.B2i32(xB != 2)
	if oz == 0 {
		goto fk
	}
	iG = *(*int32)(unsafe.Add(a, uint32(eW+8)))
	if iG != 0 {
		eW = iG
		goto fj
	}
	oA = xA
	oB = iG
fl:
	gc = oA
	iH = oB
	iI = oz
	goto an
fk:
	xC = *(*int32)(unsafe.Add(a, uint32(eW+28)))
	oA = xC
	oB = eW
	goto fl
ao:
	oC = 0
	m.StepsLeft = F - 1
	xE = Fn5408(m, f6, gc, -1, 27, oC, oC)
	a = m.M
	F = m.StepsLeft
	oD = 1
	xF = m.G1
	if xF == oD {
		oP = f6
		oQ = gc
		oR = iH
		oS = ds
		oT = iI
		oU = f8
		oV = dU
		oW = f7
		oX = iC
		oY = iB
		oZ = oD
		goto x
	}
	cV = xE
	goto ap
aq:
	oE = 4
	oF = cV + oE
	oG = ds + oE
	xH = *(*int32)(unsafe.Add(a, uint32(oG)))
	*(*int32)(unsafe.Add(a, uint32(oF))) = xH
	*(*int32)(unsafe.Add(a, uint32(oG))) = cV
	iJ = cV + 8
	*(*int32)(unsafe.Add(a, uint32(iJ))) = ds
	iK = *(*int32)(unsafe.Add(a, uint32(oF)))
	oH = base.B2i32(iK == 0)
	if iK == 0 {
		cW = cV
		dt = oH
		du = iJ
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(iK+8))) = cV
	cW = cV
	dt = oH
	du = iJ
	goto d
as:
	iN = *(*int32)(unsafe.Add(a, uint32(iL+4)))
	if iN != 0 {
		ga = oI
		dV = iN
		ox = iM
		goto aj
	}
	oJ = iN
	goto at
au:
	iO = f8 + 1
	xK = base.B2i32(f7 != iO)
	if f7 != iO {
		or = xK
		os = cW
		ot = dt
		eU = du
		f8 = iO
		goto ae
	}
	goto av
ax:
	*(*int32)(unsafe.Add(a, uint32(dU)+8)) = dU + 12
	goto ay
aA:
	oM = oL
	goto aB
V:
	m.G0 = oO + 16
	m.StepsLeft = F
	return oN
}
func Fn6671(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, pA, pB, pC, pD, pE, ag, pF, pG, pH, pI, pJ, pK, pL, pM, pN int32
	var pO, pP, pQ, pR, pS, dF, c, gm, jH, gn, aW, gp, E, jI, D, B int32
	var A, h, j, pT, pU, pV, pW, pX, pY, pZ, g, p0, p1, jJ, gq, e int32
	var p2, p3, gr, jK, jL, p4, dG, dH, cm, cn, p5, jM, p6, jN, dI, p7 int32
	var p8, p9, qa, qb, dJ, qc, qd, qe, qf, aF, jO, jP, jQ, qg, qh, qi int32
	var qj, qk, ql, qm, gs, qn, gt, jR, jS, gu, gv, dK, qo, jT, qp, qq int32
	var dL, qr, dM, qs, gw, jU, gx, gy, qt, jV, qu, qv, jW, jX, jY, qw int32
	var qx, qy, qz, qA, qB, dN, qC, qD, qE, qF, qG, qH, jZ, co, qI, qJ int32
	var aX, j0, cp, cq, qK, qL, qM, bv, dO, qN, qO, j1, qP, gz, qQ, qR int32
	var qS, cr, qT, j2, qU, j3, qV, qW, dP, qX, j4, j5, qY, gA, j6, j7 int32
	var qZ, dQ, dR, cs, ct, q0, j8, q1, dS, q2, q3, q4, q5, q6, dT, q7 int32
	var q8, q9, ra, aG, j9, ka, kb, rb, rc, rd, re, rf, rg, rh, gB, ri int32
	var gC, kc, kd, gD, gE, dU, rj, ke, rk, rl, dV, rm, dW, rn, gF, kf int32
	var gG, gH, ro, kg, rp, rq, kh, ki, kj, rr, rs, rt, ru, rv, rw, dX int32
	var rx, ry, rz, rA, rB, rC, kk, cu, rD, rE, d, kl, km, kn, rF, gI int32
	var ko, kp, rG, dY, dZ, aY, cv, rH, kq, rI, rJ, rK, rL, rM, rN, aZ int32
	var rO, rP, rQ, rR, rS, rT, rU, kr, aC, ks, gJ, gK, kt, gL, rV, rW int32
	var rX, rY, rZ, r0, r1, d0, r2, ku, kv, kw, kx, aH, gM, gN, r3, ky int32
	var r4, r5, cw, r6, kz, r7, d1, aI, d2, r8, kA, r9, gO, sa, kB, gP int32
	var gQ, kC, sb, cx, sc, sd, d3, se, kD, sf, d4, d5, sg, sh, si, sj int32
	var sk, sl, gR, sm, sn, so, d6, gS, gT, sp, sq, sr, ss, st, su, sv int32
	var sw, kE, kF, sx, sy, kG, sz, sA, sB, sC, sD, sE, sF, gU, sG, sH int32
	var sI, kH, kI, sJ, gV, sK, kJ, kK, gW, sL, kL, sM, sN, sO, sP, sQ int32
	var kM, sR, sS, gX, kN, sT, sU, sV, sW, sX, sY, sZ, kO, s0, s1, d7 int32
	var s2, gY, gZ, s3, kP, s4, s5, s6, s7, s8, s9, ta, tb, kQ, tc, td int32
	var te, tf, tg, g0, g1, g2, g3, g4, g5, g6, th, ti, tj, tk, tl, tm int32
	var a0, tn, to, tp, tq, tr, ts, kR, g7, tt, kS, cy, g8, kT, kU, tu int32
	var tv, cz, d8, d9, f, tw, tx, ty, kV, tz, tA, tB, g9, bw, tC, kW int32
	var tD, kX, tE, tF, kY, tG, ea, eb, ha, tH, tI, tJ, kZ, tK, k0, k1 int32
	var tL, k2, ak, aq, al, an, tM, tN, ec, tO, k3, tP, cA, tQ, tR, tS int32
	var tT, tU, ed, tV, tW, tX, tY, aJ, k4, k5, k6, tZ, t0, t1, t2, t3 int32
	var t4, t5, hb, t6, ee, t7, k7, ef, hc, hd, t8, k8, k9, he, eg, t9 int32
	var la, hf, ua, lb, ub, uc, hg, ud, ue, uf, lc, ld, hh, ug, le, uh int32
	var lf, lg, lh, ui, uj, uk, ul, um, un, eh, uo, up, uq, ur, us, ut int32
	var li, ei, uu, lj, lk, uv, ar, ej, ek, uw, ll, ux, uy, uz, lm, aK int32
	var uA, ln, lo, uB, uC, hi, lp, uD, aL, hj, uE, el, uF, uG, uH, uI int32
	var uJ, hk, uK, uL, uM, as, lq, lr, uN, uO, uP, uQ, uR, uS, uT, ls int32
	var uU, lt, em, hl, lu, uV, lv, lw, hm, en, uW, lx, hn, uX, ly, uY int32
	var uZ, ho, u0, u1, u2, u3, lz, lA, bx, hp, u4, lB, u5, hq, lC, u6 int32
	var u7, u8, u9, va, vb, vc, vd, ve, hr, vf, vg, vh, cB, vi, by, vj int32
	var vk, hs, vl, vm, lD, vn, ht, lE, vo, eo, vp, lF, vq, vr, cC, vs int32
	var lG, vt, vu, ep, eq, vv, lH, lI, lJ, er, cD, hu, vw, a1, vx, vy int32
	var lK, cE, es, vz, lL, hv, vA, lM, hw, vB, vC, vD, vE, vF, vG, vH int32
	var vI, vJ, vK, cF, lN, a2, lO, hx, cG, cH, vL, lP, lQ, vM, hy, et int32
	var hz, ay, vN, vO, vP, bz, vQ, vR, lR, lS, cI, cJ, lT, eu, bA, lU int32
	var vS, vT, vU, lV, vV, ev, bB, vW, vX, vY, hA, vZ, lW, ew, lX, hB int32
	var lY, hC, hD, hE, cK, a3, a4, v0, v1, ex, v2, v3, v4, a5, v5, hF int32
	var v6, hG, lZ, bC, hH, ey, ez, v7, eA, v8, v9, wa, l2, cL, wb, eB int32
	var wc, wd, we, eC, wf, aD, wg, wh, l3, cM, eD, wi, l4, hI, wj, l5 int32
	var eE, wk, wl, wm, wn, wo, wp, wq, wr, ws, hJ, wt, wu, wv, ww, wx int32
	var wy, hK, wz, l6, hL, l7, hM, hN, hO, hP, hQ, wA, hR, wB, l8, cN int32
	var eF, wC, l9, hS, wD, ma, hT, wE, wF, mb, bD, cO, bE, bF, bG, hU int32
	var eG, az, wG, wH, wI, wJ, wK, wL, wM, wN, eH, wO, wP, wQ, wR, wS int32
	var wT, wU, hV, wV, mc, wW, wX, bH, wY, wZ, w0, md, w1, me, w2, mf int32
	var mg, w3, w4, w5, w6, w7, mh, w8, w9, xa, xb, xc, hW, xd, U, xe int32
	var xf, xg, xh, aM, xi, xj, mi, mj, mk, a6, a7, aN, ml, mm, xk, cP int32
	var eI, xl, mn, xm, hX, xn, xo, xp, xq, xr, hY, xs, xt, xu, cQ, mo int32
	var mp, xv, xw, xx, xy, xz, xA, xB, mq, xC, mr, xD, eJ, eK, xE, ms int32
	var hZ, xF, xG, a8, xH, h0, mt, xI, mu, mv, xJ, xK, xL, xM, xN, xO int32
	var h1, xP, xQ, xR, mw, xS, mx, a9, xT, my, xU, xV, xW, xX, xY, h2 int32
	var xZ, x0, x1, ba, h3, mz, x2, x3, x4, x5, x6, x7, x8, h4, x9, ya int32
	var eL, eM, eN, yb, mA, mB, yc, yd, eO, ye, yf, yg, mC, yh, yi, h5 int32
	var yj, mD, yk, yl, mE, mF, ym, yn, yo, yp, yq, yr, h6, ys, yt, yu int32
	var mG, yv, eP, yw, yx, yy, h7, yz, mH, mI, eQ, mJ, mK, mL, cR, mM int32
	var cS, cT, mN, bI, yA, yB, eR, eS, cU, bb, yC, h8, yD, yE, yF, yG int32
	var yH, bJ, yI, yJ, yK, yL, yM, yN, h9, ia, I, ib, ic, mO, yO, yP int32
	var yQ, yR, yS, yT, yU, mP, yV, yW, mQ, eT, yX, mR, mS, bK, id, ie int32
	var yY, mT, yZ, y0, eU, y1, y2, mU, y3, y4, mV, y5, ig, ih, mW, eV int32
	var bL, eW, mX, y6, ii, y7, ij, y8, y9, ik, il, mY, mZ, za, zb, cV int32
	var zc, zd, ze, zf, cW, zg, im, zh, m0, in, io, m1, zi, cX, zj, zk int32
	var eX, zl, zm, zn, zo, zp, zq, zr, bM, zs, zt, zu, m2, zv, cY, zw int32
	var zx, eY, zy, zz, zA, eZ, zB, zC, cZ, zD, zE, zF, e0, zG, bN, zH int32
	var zI, ip, zJ, zK, zL, zM, zN, zO, zP, m3, c0, e1, zQ, m4, iq, zR int32
	var m5, ir, zS, zT, m6, is, m7, it, e2, e3, c1, c2, bO, zU, m8, m9 int32
	var na, zV, aO, e4, Q, zW, zX, zY, bc, zZ, nb, z0, e5, bd, z1, z2 int32
	var z3, be, z4, nc, z5, e6, bf, z6, z7, z8, bP, z9, nd, Aa, e7, bQ int32
	var Ab, Ac, Ad, c3, Ae, Af, e8, Ag, Ah, Ai, e9, Aj, bR, ne, aP, Ak int32
	var Al, iu, nf, c4, fa, Am, ng, iv, An, nh, iw, Ao, Ap, Aq, Ar, As int32
	var At, Au, Av, Aw, Ax, Ay, Az, ni, nj, fb, ix, iy, c5, c6, c7, c8 int32
	var c9, da, AA, nk, AB, fc, AC, nl, nm, db, fd, AD, nn, iz, AE, no int32
	var np, AF, AG, nq, AH, AI, nr, iA, iB, bS, fe, AJ, iC, AK, AL, AM int32
	var AN, AO, ns, AP, AQ, dc, nt, AR, AS, AT, AU, AV, AW, AX, nu, AY int32
	var nv, nw, ff, AZ, iD, nx, A0, A1, ny, A2, fg, A3, nz, nA, A4, A5 int32
	var nB, A6, A7, A8, A9, Ba, Bb, Bc, Bd, nC, Be, Bf, Bg, nD, Bh, fh int32
	var Bi, Bj, Bk, Bl, Bm, nE, dd, nF, de, bT, bU, bV, bW, bX, bY, bZ int32
	var Bn, nG, Bo, Bp, Bq, iE, nH, iF, Br, fi, Bs, fj, Bt, Bu, Bv, Bw int32
	var Bx, df, By, Bz, BA, BB, BC, bg, at, nI, dg, dh, BD, BE, BF, BG int32
	var BH, BI, BJ, di, BK, b0, BL, BM, nJ, nK, b1, iG, b2, BN, fk, iH int32
	var iI, BO, nL, BP, BQ, nM, BR, nN, BS, iJ, fl, nO, nP, fm, dj, dk int32
	var BT, BU, nQ, BV, dl, BW, iK, dm, b3, dn, do, dp, BX, BY, BZ, nR int32
	var iL, nS, nT, nU, B0, nV, B1, B2, B3, B4, B5, nW, B6, B7, iM, nX int32
	var B8, B9, Ca, Cb, Cc, Cd, Ce, nY, Cf, Cg, fn, Ch, iN, iO, Ci, nZ int32
	var Cj, Ck, Cl, Cm, Cn, Co, Cp, Cq, n0, Cr, Cs, Ct, Cu, Cv, fo, fp int32
	var fq, fr, fs, ft, Cw, Cx, Cy, Cz, CA, CB, dq, CC, CD, CE, n1, CF int32
	var fu, CG, iP, CH, CI, n2, CJ, CK, n3, aA, ah, aE, b4, aQ, ao, J int32
	var aR, R, C, S, K, L, N, O, CL, CM, b5, CN, CO, CP, CQ, fv int32
	var CR, CS, n4, n5, fw, dr, CT, CU, n6, ds, fx, CV, n7, iQ, CW, n8 int32
	var n9, fy, dt, CX, fz, CY, CZ, C0, C1, C2, fA, C3, C4, C5, C6, iR int32
	var oa, ob, oc, C7, C8, C9, Da, Db, Dc, Dd, iS, De, Df, iT, Dg, fB int32
	var fC, iU, fD, Dh, od, Di, Dj, fE, Dk, Dl, oe, of, Dm, Dn, og, Do int32
	var oh, oi, Dp, oj, ok, Dq, Dr, Ds, Dt, Du, Dv, fF, Dw, Dx, Dy, ol int32
	var Dz, fG, DA, DB, DC, DD, bh, G, ap, au, DE, om, du, fH, DF, on int32
	var iV, DG, oo, op, b6, av, DH, DI, fI, fJ, DJ, DK, DL, DM, DN, DO int32
	var fK, DP, DQ, DR, DS, fL, iW, iX, iY, DT, DU, DV, DW, DX, DY, DZ int32
	var D0, oq, or, D1, D2, os, D3, D4, D5, D6, D7, D8, D9, fM, Ea, Eb int32
	var Ec, ot, Ed, aS, Ee, Ef, ou, ov, ow, iZ, Eg, fN, i0, Eh, Ei, Ej int32
	var fO, ox, fP, Ek, El, fQ, Em, i1, En, Eo, Ep, Eq, Er, fR, Es, Et int32
	var Eu, Ev, fS, i2, i3, i4, Ew, Ex, Ey, Ez, EA, EB, EC, ED, oy, oz int32
	var EE, EF, oA, EG, EH, EI, EJ, EK, EL, EM, fT, EN, EO, EP, oB, EQ int32
	var i5, ER, fU, oC, fV, ES, ET, fW, EU, i6, EV, EW, EX, EY, EZ, fX int32
	var E0, E1, E2, E3, fY, i7, i8, i9, E4, E5, E6, E7, E8, E9, Fa, Fb int32
	var oD, oE, Fc, Fd, oF, Fe, Ff, Fg, Fh, Fi, Fj, Fk, fZ, Fl, Fm, Fn int32
	var oG, Fo, ja, Fp, f0, oH, f1, Fq, f2, Fr, b7, Fs, Ft, Fu, Fv, Fw int32
	var bi, Fx, Fy, Fz, FA, FB, FC, FD, jb, f3, f4, oI, oJ, oK, oL, FE int32
	var FF, FG, FH, FI, FJ, FK, oM, FL, FM, oN, oO, FN, oP, dv, dw, FO int32
	var FP, b8, jc, jd, FQ, oQ, FR, FS, oR, FT, je, oS, FU, oT, FV, oU int32
	var b9, FW, FX, FY, FZ, F0, F1, F2, bj, F3, F4, F5, oV, F6, oW, F7 int32
	var F8, f5, F9, Ga, Gb, oX, aB, ca, cb, Gc, Gd, Ge, f6, Gf, f7, Gg int32
	var Gh, jf, Gi, Gj, Gk, Gl, oY, oZ, jg, jh, ji, jj, jk, jl, jm, jn int32
	var jo, jp, jq, jr, js, jt, Gm, Gn, f8, Go, Gp, Gq, aw, ai, f9, ga int32
	var gb, bk, bl, aT, bm, bn, aU, aV, bo, bp, bq, Gr, cc, Gs, Gt, o0 int32
	var Gu, Gv, o1, dx, gc, Gw, o2, ju, Gx, o3, dy, Gy, Gz, o4, GA, o5 int32
	var dz, GB, jv, GC, o6, jw, jx, o7, GD, dA, GE, GF, gd, GG, ax, am int32
	var ge, gf, gg, br, cd, bs, bt, ce, cf, cg, ch, ci, cj, GH, bu, GI int32
	var GJ, o8, dB, gh, GK, o9, jy, GL, pa, dC, GM, GN, GO, GP, GQ, GR int32
	var pb, GS, pc, dD, GT, jz, GU, pd, jA, jB, pe, GV, dE, GW, GX, gi int32
	var GY, pf, pg, ph, H, i, V, W, X, Y, Z, P, aa, T, ab, ac int32
	var ad, ae, af, GZ, G3, jC, G4, jD, G5, pi, ck, pj, G6, G7, G8, cl int32
	var pk, G9, jE, Ha, jF, pl, pm, pn, po, Hb, pp, pq, pr, gj, jG, Hc int32
	var Hd, He, Hf, ps, Hg, Hh, pt, pu, Hi, Hj, gk, gl, Hk, k, l, n int32
	var o, p, q, r, s, t, u, v, w, x, y, z, Hl, Hm, Hn, Ho int32
	var Hp, Hq, aj, Hr, Hs, Ht int32
	var pv, pw, Hu, px, py, Hv, pz int64
	F = 0
	pA = m.G1
	if pA == 2 {
		goto aI
	}
	dF = l0
	c = l1
	gm = F
	jH = F
	gn = F
	aW = F
	gp = F
	E = F
	jI = F
	D = F
	B = F
	A = F
	h = F
	j = F
aJ:
	pT = m.G1
	if pT == 2 {
		goto aK
	}
	g = F
aL:
	p0 = m.G1
	if p0 == 0 {
		goto aM
	}
	gq = jH
	e = jI
aN:
	p2 = m.G1
	if p2 == 0 {
		goto aO
	}
	dG = dF
	dH = gq
	cm = gn
	cn = gp
aP:
	p5 = m.G1
	if dH != 0 {
		goto aQ
	}
	jM = 1
aR:
	if jM != 0 {
		goto aS
	}
	co = dG
aT:
	qI = m.G1
	if qI == 0 {
		goto aU
	}
	aX = co
	j0 = dH
	cp = cm
	cq = cn
aV:
	qK = m.G1
	if qK == 0 {
		goto aW
	}
	bv = gm
	dO = j0
aX:
	qN = m.G1
	if base.B2i32(qN == 0)|base.B2i32(g == 1) != 0 {
		goto aY
	}
	gz = dO
aZ:
	qQ = m.G1
	if qQ == 0 {
		goto a0
	}
	cr = gz
a1:
	qT = m.G1
	if cr != 0 {
		goto a2
	}
	j2 = 1
a3:
	if j2 != 0 {
		goto a4
	}
	j5 = cr
a5:
	qY = m.G1
	if qY == 0 {
		goto a6
	}
	dQ = aX
	dR = j5
	cs = cp
	ct = cq
a7:
	q0 = m.G1
	if dR != 0 {
		goto a8
	}
	j8 = 1
a9:
	if j8 != 0 {
		goto ba
	}
	cu = dQ
bb:
	rD = m.G1
	if rD == 0 {
		goto bc
	}
	d = cu
	kl = dR
	km = cs
	kn = ct
bd:
	rF = m.G1
	if rF == 0 {
		goto be
	}
	dY = bv
	dZ = kl
	aY = km
	cv = kn
bf:
	rH = m.G1
	if dZ != 0 {
		goto bg
	}
	kq = 1
bh:
	if kq != 0 {
		goto bi
	}
	g7 = dY
bj:
	tt = m.G1
	if tt == 0 {
		goto bk
	}
	cz = g7
	d8 = dZ
	d9 = aW
	f = cv
bl:
	tw = m.G1
	if base.B2i32(tw == 0)|base.B2i32(g == 5) != 0 {
		goto bm
	}
	kV = d8
bn:
	tz = m.G1
	if tz == 0 {
		goto bo
	}
	g9 = kV
	bw = aY
bp:
	tC = m.G1
	if tC == 0 {
		goto bq
	}
	ea = cz
	eb = g9
	ha = d9
br:
	tH = m.G1
	if base.B2i32(tH == 0)|base.B2i32(g == 6) != 0 {
		goto bs
	}
bt:
	tJ = m.G1
	if tJ == 0 {
		goto bu
	}
	ak = ea
	aq = eb
	al = bw
	an = ha
bv:
	tM = m.G1
	if tM == 0 {
		goto bw
	}
	ec = aq
bx:
	tO = m.G1
	if ec != 0 {
		goto by
	}
	k3 = 1
bz:
	if k3 != 0 {
		goto bA
	}
	ei = al
bB:
	uu = m.G1
	if uu == 0 {
		goto bC
	}
	ar = ak
	ej = ec
	ek = an
bD:
	uw = m.G1
	if ek != 0 {
		goto bE
	}
	ll = 1
bF:
	if ll != 0 {
		goto bG
	}
	aK = ej
bH:
	uA = m.G1
	if uA == 0 {
		goto bI
	}
	aL = ei
	hj = ek
bJ:
	uE = m.G1
	if base.B2i32(uE == 0)|base.B2i32(g == 9) != 0 {
		goto bK
	}
	by = E
bL:
	vj = m.G1
	if vj == 0 {
		goto bM
	}
	hs = hj
bN:
	vl = m.G1
	if vl == 0 {
		goto bO
	}
	eo = hs
bP:
	vp = m.G1
	if base.B2i32(vp == 0)|base.B2i32(g == 10) != 0 {
		goto bQ
	}
	cC = D
bR:
	vs = m.G1
	if vs == 0 {
		goto bS
	}
	lI = eo
	lJ = B
bT:
	er = lI
	cD = cC
	hu = lJ
K:
	vw = m.G1
	if vw == 0 {
		goto bU
	}
	cF = ar
	lN = aK
	a2 = aL
	lO = er
	hx = by
	cG = cD
	cH = hu
bV:
	vL = m.G1
	if vL == 0 {
		goto bW
	}
	hz = lN
	ay = lO
bX:
	vN = m.G1
	if base.B2i32(vN == 0)|base.B2i32(g == 11) != 0 {
		goto bY
	}
	bz = hx
bZ:
	vQ = m.G1
	if vQ == 0 {
		goto b0
	}
	lR = hz
	lS = a2
	cI = cG
	cJ = cH
b1:
	lT = cF
	eu = lR
	bA = lS
	lU = A
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vS = m.G1
	if vS == 0 {
		goto b3
	}
	ev = lT
	bB = lU
b4:
	vW = m.G1
	if base.B2i32(vW == 0)|base.B2i32(g == 12) != 0 {
		goto b5
	}
	hA = ev
b6:
	vZ = m.G1
	if vZ == 0 {
		goto b7
	}
	hB = hA
	lY = eu
	hC = bA
	hD = ay
	hE = bz
	cK = cI
	a3 = cJ
	a4 = bB
b8:
	v0 = m.G1
	if v0 == 0 {
		goto b9
	}
	ex = lY
ca:
	v2 = m.G1
	if base.B2i32(v2 == 0)|base.B2i32(g == 13) != 0 {
		goto cb
	}
	a5 = hE
cc:
	v5 = m.G1
	if v5 == 0 {
		goto cd
	}
	bC = hB
	hH = ex
	ey = hC
	ez = hD
ce:
	v7 = m.G1
	if v7 == 0 {
		goto cf
	}
	eA = hH
cg:
	v8 = m.G1
	if base.B2i32(v8 == 0)|base.B2i32(g == 14) != 0 {
		goto ch
	}
	l2 = eA
ci:
	cL = l2
cj:
	wb = m.G1
	if wb == 0 {
		goto ck
	}
	eB = ez
cl:
	wc = m.G1
	if base.B2i32(wc == 0)|base.B2i32(g == 15) != 0 {
		goto cm
	}
	eC = eB
cn:
	wf = m.G1
	if wf == 0 {
		goto co
	}
	l6 = bC
	hL = cL
	l7 = ey
	hM = eC
	hN = a5
	hO = cK
	hP = a3
	hQ = a4
cp:
	wA = m.G1
	if wA == 0 {
		goto cq
	}
	bD = l6
	cO = hL
	bE = l7
	bF = hM
	bG = hN
	hU = hO
	eG = hP
	az = hQ
cr:
	wG = m.G1
	if base.B2i32(wG == 0)|base.B2i32(g == 16) != 0 {
		goto cs
	}
	U = hU
ct:
	xe = m.G1
	if xe|U == 0 {
		goto cu
	}
	xf = m.G1
	if base.B2i32(xf == 0)|base.B2i32(g == 17) != 0 {
		goto cv
	}
	aM = eG
cw:
	xi = m.G1
	if xi == 0 {
		goto cx
	}
	mi = bD
	mj = cO
	mk = bE
cy:
	a6 = mi
	a7 = mj
	aN = mk
	ml = bF
	mm = bG
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xk = m.G1
	if xk == 0 {
		goto cA
	}
	cP = ml
	eI = mm
cB:
	xl = m.G1
	if cP != 0 {
		goto cC
	}
	mn = 1
cD:
	if mn != 0 {
		goto cE
	}
	a9 = eI
cF:
	xT = m.G1
	if base.B2i32(xT == 0)|base.B2i32(g == 19) != 0 {
		goto cG
	}
	eP = cP
cH:
	yw = m.G1
	if base.B2i32(yw == 0)|base.B2i32(g == 20) != 0 {
		goto cI
	}
	h7 = eP
cJ:
	yz = m.G1
	if yz == 0 {
		goto cK
	}
	mK = a6
	mL = a7
	cR = aN
	mM = h7
	cS = a9
	cT = U
	mN = aM
	bI = az
cL:
	yA = m.G1
	if yA == 0 {
		goto cM
	}
	eR = mK
	eS = mL
	cU = mM
	bb = mN
cN:
	yC = m.G1
	if base.B2i32(yC == 0)|base.B2i32(g == 21) != 0 {
		goto cO
	}
	cY = eR
cP:
	zw = m.G1
	if zw == 0 {
		goto cQ
	}
	eY = eS
cR:
	zy = m.G1
	if base.B2i32(zy == 0)|base.B2i32(g == 22) != 0 {
		goto cS
	}
	eZ = eY
cT:
	zB = m.G1
	if zB == 0 {
		goto cU
	}
	cZ = cU
cV:
	zD = m.G1
	if base.B2i32(zD == 0)|base.B2i32(g == 23) != 0 {
		goto cW
	}
	e0 = cS
cX:
	zG = m.G1
	if zG == 0 {
		goto cY
	}
	is = cY
	m7 = eZ
	it = cR
	e2 = cZ
	e3 = e0
	c1 = cT
	c2 = bb
	bO = bI
cZ:
	zU = m.G1
	if zU == 0 {
		goto c0
	}
	aO = is
	e4 = m7
	Q = it
c1:
	zW = m.G1
	if base.B2i32(zW == 0)|base.B2i32(g == 24) != 0 {
		goto c2
	}
	bc = e4
c3:
	zZ = m.G1
	if zZ == 0 {
		goto c4
	}
	e5 = e2
	bd = e3
c5:
	z1 = m.G1
	if base.B2i32(z1 == 0)|base.B2i32(g == 25) != 0 {
		goto c6
	}
	be = c1
c7:
	z4 = m.G1
	if z4 == 0 {
		goto c8
	}
	e6 = e5
	bf = c2
c9:
	z6 = m.G1
	if base.B2i32(z6 == 0)|base.B2i32(g == 26) != 0 {
		goto da
	}
	bP = e6
db:
	z9 = m.G1
	if z9 == 0 {
		goto dc
	}
	e7 = bO
	bQ = j
dd:
	Ab = m.G1
	if base.B2i32(Ab == 0)|base.B2i32(g == 27) != 0 {
		goto de
	}
	c3 = h
df:
	Ae = m.G1
	if Ae == 0 {
		goto dg
	}
	e8 = e7
dh:
	Ag = m.G1
	if base.B2i32(Ag == 0)|base.B2i32(g == 28) != 0 {
		goto di
	}
	e9 = e8
dj:
	Aj = m.G1
	if Aj == 0 {
		goto dk
	}
	nj = aO
	fb = bc
	ix = Q
	iy = bP
	c5 = bd
	c6 = be
	c7 = bf
	c8 = e9
	c9 = c3
	da = bQ
dl:
	AA = m.G1
	if AA == 0 {
		goto dm
	}
	iA = nj
	iB = fb
	bS = ix
	fe = iy
dn:
	AJ = m.G1
	if base.B2i32(AJ == 0)|base.B2i32(g == 29) != 0 {
		goto do
	}
	fh = iA
dp:
	Bi = m.G1
	if Bi == 0 {
		goto dq
	}
	dd = fh
	nF = iB
	de = bS
	bT = fe
	bU = c5
	bV = c6
	bW = c7
	bX = c8
	bY = c9
	bZ = da
dr:
	Bn = m.G1
	if Bn == 0 {
		goto ds
	}
	fi = nF
dt:
	Bs = m.G1
	if base.B2i32(Bs == 0)|base.B2i32(g == 30) != 0 {
		goto du
	}
	fu = de
dv:
	CG = m.G1
	if CG == 0 {
		goto dw
	}
	aA = d
	ah = c
	aE = dd
	b4 = fi
	aQ = fu
	ao = bT
	J = g
	aR = f
	R = bU
	C = e
	S = bV
	K = bW
	L = bX
	N = bY
	O = bZ
e:
	CL = m.G1
	if CL == 0 {
		goto dx
	}
	b5 = b4
dy:
	CN = m.G1
	if CN|b5 != 0 {
		goto dz
	}
	fw = aQ
	dr = 16865133
dA:
	CT = m.G1
	if CT == 0 {
		goto dB
	}
	fy = ah
	dt = aR
dC:
	CX = m.G1
	if base.B2i32(CX == 0)|base.B2i32(J == 32) != 0 {
		goto dD
	}
	fG = fy
dE:
	DA = m.G1
	if DA == 0 {
		goto dF
	}
dG:
	DB = m.G1
	if base.B2i32(DB == 0)|base.B2i32(J == 33) != 0 {
		goto dH
	}
dI:
	DD = m.G1
	if DD == 0 {
		goto dJ
	}
	bh = dr
	G = fG
	ap = fw
	au = dt
dK:
	DE = m.G1
	if DE == 0 {
		goto dL
	}
	b6 = aE
	av = b5
dM:
	DH = m.G1
	if DH == 0 {
		goto dN
	}
	fI = b6
	fJ = ao
dO:
	DJ = m.G1
	if base.B2i32(DJ == 0)|base.B2i32(J == 34) != 0 {
		goto dP
	}
	aS = fI
dQ:
	Ee = m.G1
	if Ee == 0 {
		goto dR
	}
	fN = bh
	i0 = fJ
dS:
	Eh = m.G1
	if base.B2i32(Eh == 0)|base.B2i32(J == 35) != 0 {
		goto dT
	}
dU:
	Ej = m.G1
	if Ej == 0 {
		goto dV
	}
	fO = fN
	ox = aS
	fP = i0
dW:
	Ek = m.G1
	if Ek == 0 {
		goto dX
	}
	fQ = ox
dY:
	Em = m.G1
	if base.B2i32(Em == 0)|base.B2i32(J == 36) != 0 {
		goto dZ
	}
	i5 = fQ
d0:
	ER = m.G1
	if ER == 0 {
		aB = fO
		ca = i5
		cb = fP
		goto x
	}
	fU = fO
	oC = i5
	fV = fP
d1:
	ES = m.G1
	if ES == 0 {
		goto d2
	}
	fW = oC
d3:
	EU = m.G1
	if base.B2i32(EU == 0)|base.B2i32(J == 37) != 0 {
		goto d4
	}
	ja = fW
d5:
	Fp = m.G1
	if Fp == 0 {
		aB = fU
		ca = ja
		cb = fV
		goto x
	}
	f0 = fU
	oH = ja
	f1 = fV
d6:
	Fq = m.G1
	if Fq != 0 {
		goto d7
	}
	f2 = C + 28
d8:
	Fr = m.G1
	if base.B2i32(Fr == 0)|base.B2i32(J == 38) != 0 {
		goto d9
	}
	oW = f2
ea:
	F7 = m.G1
	if F7 == 0 {
		goto eb
	}
	f5 = oW
ec:
	F9 = m.G1
	if base.B2i32(F9 == 0)|base.B2i32(J == 39) != 0 {
		goto ed
	}
	oX = f5
ee:
	aB = f0
	ca = oX
	cb = f1
x:
	Gc = m.G1
	if base.B2i32(Gc == 0)|base.B2i32(J == 40) != 0 {
		goto ef
	}
	f6 = R
eg:
	Gf = m.G1
	if Gf == 0 {
		goto eh
	}
	oZ = aB
	jg = G
	jh = ca
	ji = av
	jj = ap
	jk = cb
	jl = J
	jm = au
	jn = f6
	jo = C
	jp = S
	jq = K
	jr = L
	js = N
	jt = O
ei:
	Gm = m.G1
	if Gm == 0 {
		goto ej
	}
	f8 = oZ
ek:
	Go = m.G1
	if base.B2i32(Go == 0)|base.B2i32(jl == 41) != 0 {
		goto el
	}
em:
	Gq = m.G1
	if Gq == 0 {
		goto en
	}
	aw = f8
	ai = jg
	f9 = jh
	ga = ji
	gb = jj
	bk = jk
	bl = jl
	aT = jm
	bm = jn
	bn = jo
	aU = jp
	aV = jq
	bo = jr
	bp = js
	bq = jt
y:
	Gr = m.G1
	if Gr == 0 {
		goto eo
	}
	ax = aw
	am = ai
	ge = f9
	gf = ga
	gg = gb
	br = bk
	cd = bl
	bs = aT
	bt = bm
	ce = bn
	cf = aU
	cg = aV
	ch = bo
	ci = bp
	cj = bq
z:
	GH = m.G1
	if GH == 0 {
		goto ep
	}
	pf = ge
	pg = gf
	ph = gg
eq:
	H = ax
	i = am
	V = pf
	W = pg
	X = ph
	Y = br
	Z = cd
	P = bs
	aa = bt
	T = ce
	ab = cf
	ac = cg
	ad = ch
	ae = ci
	af = cj
b:
	GZ = m.G1
	if GZ == 0 {
		goto er
	}
	jC = W
es:
	G4 = m.G1
	if G4 == 0 {
		goto et
	}
	ck = jC
	pj = X
eu:
	G6 = m.G1
	if base.B2i32(G6 == 0)|base.B2i32(Z == 42) != 0 {
		goto ev
	}
ew:
	G8 = m.G1
	if G8 == 0 {
		goto ex
	}
c:
	Hh = m.G1
	if Hh == 0 {
		goto ey
	}
ez:
	gk = P
	gl = T
A:
	Hk = m.G1
	if Hk == 0 {
		goto eA
	}
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	pB = m.G2
	pC = m.G2
	pD = *(*int32)(unsafe.Add(a, uint32(pC)))
	*(*int32)(unsafe.Add(a, uint32(pB))) = pD - 56
	pE = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(pE)))
	pF = *(*int32)(unsafe.Add(a, uint32(ag)))
	pG = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	pH = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	pI = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	pJ = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	pK = *(*int32)(unsafe.Add(a, uint32(ag)+24))
	pL = *(*int32)(unsafe.Add(a, uint32(ag)+28))
	pM = *(*int32)(unsafe.Add(a, uint32(ag)+32))
	pN = *(*int32)(unsafe.Add(a, uint32(ag)+36))
	pO = *(*int32)(unsafe.Add(a, uint32(ag)+40))
	pP = *(*int32)(unsafe.Add(a, uint32(ag)+44))
	pQ = *(*int32)(unsafe.Add(a, uint32(ag)+48))
	pR = *(*int32)(unsafe.Add(a, uint32(ag)+52))
	pS = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	dF = pF
	c = pS
	gm = pH
	jH = pG
	gn = pI
	aW = pJ
	gp = pK
	E = pN
	jI = pL
	D = pM
	B = pO
	A = pP
	h = pR
	j = pQ
	goto aJ
a:
	Hl = m.G2
	Hm = *(*int32)(unsafe.Add(a, uint32(Hl)))
	*(*int32)(unsafe.Add(a, uint32(Hm))) = z
	Hn = m.G2
	Ho = m.G2
	Hp = *(*int32)(unsafe.Add(a, uint32(Ho)))
	*(*int32)(unsafe.Add(a, uint32(Hn))) = Hp + 4
	Hq = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(Hq)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = k
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(aj)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(aj)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(aj)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(aj)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(aj)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(aj)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(aj)+44)) = w
	*(*int32)(unsafe.Add(a, uint32(aj)+48)) = y
	*(*int32)(unsafe.Add(a, uint32(aj)+52)) = x
	Hr = m.G2
	Hs = m.G2
	Ht = *(*int32)(unsafe.Add(a, uint32(Hs)))
	*(*int32)(unsafe.Add(a, uint32(Hr))) = Ht + 56
	m.StepsLeft = b
	return 0
aK:
	pU = m.G2
	pV = m.G2
	pW = *(*int32)(unsafe.Add(a, uint32(pV)))
	*(*int32)(unsafe.Add(a, uint32(pU))) = pW - 4
	pX = m.G2
	pY = *(*int32)(unsafe.Add(a, uint32(pX)))
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)))
	g = pZ
	goto aL
aM:
	p1 = m.G0
	jJ = p1 - 48
	m.G0 = jJ
	gq = base.B2i32(c == 0)
	e = jJ
	goto aN
aO:
	if gq == 0 {
		goto eB
	}
eC:
	gr = *(*int32)(unsafe.Add(a, uint32(dF)))
	jK = gr + 20
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	p4 = *(*int32)(unsafe.Add(a, uint32(gr+24)))
	dG = jL
	dH = base.B2i32(jL != p4)
	cm = jK
	cn = gr
	goto aP
eB:
	p3 = base.B2i32(c&3 == 0)
	if c&3 == 0 {
		aX = dF
		j0 = p3
		cp = gn
		cq = gp
		goto aV
	}
	goto eC
aQ:
	jM = p5
	goto aR
aS:
	p6 = m.G1
	jN = 0
	if base.B2i32(p6 == jN)|base.B2i32(g == jN) != 0 {
		goto eD
	}
eE:
	qG = m.G1
	if qG != 0 {
		goto eF
	}
	qH = *(*int32)(unsafe.Add(a, uint32(cm)))
	jZ = qH
eG:
	co = jZ
	goto aT
eD:
	dI = 0
	p7 = m.G1
	if p7 == 2 {
		goto eH
	}
	aF = cn
	jO = dI
	jP = dI
	jQ = dI
eI:
	qg = m.G1
	if qg == 2 {
		goto eJ
	}
	gs = dI
eK:
	qn = m.G1
	if qn == 0 {
		goto eL
	}
	gu = jO
	gv = jP
	dK = jQ
eM:
	qo = m.G1
	jT = 0
	if base.B2i32(qo == jT)|base.B2i32(gs == jT) != 0 {
		goto eN
	}
	dL = gv
eO:
	qr = m.G1
	if qr == 0 {
		goto eP
	}
	gy = gu
eQ:
	qt = m.G1
	if base.B2i32(qt == 0)|base.B2i32(gs == 1) != 0 {
		goto eR
	}
eS:
	qv = m.G1
	if qv == 0 {
		goto eT
	}
L:
	qF = m.G1
	if qF == 1 {
		k = dG
		l = c
		n = gm
		o = dH
		p = cm
		q = aW
		r = cn
		s = E
		t = e
		u = D
		v = B
		w = A
		x = h
		y = j
		z = 0
		goto a
	}
	goto eE
eH:
	p8 = m.G2
	p9 = m.G2
	qa = *(*int32)(unsafe.Add(a, uint32(p9)))
	*(*int32)(unsafe.Add(a, uint32(p8))) = qa - 16
	qb = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(qb)))
	qc = *(*int32)(unsafe.Add(a, uint32(dJ)))
	qd = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	qe = *(*int32)(unsafe.Add(a, uint32(dJ)+12))
	qf = *(*int32)(unsafe.Add(a, uint32(dJ)+8))
	aF = qc
	jO = qd
	jP = qf
	jQ = qe
	goto eI
M:
	qw = m.G2
	qx = *(*int32)(unsafe.Add(a, uint32(qw)))
	*(*int32)(unsafe.Add(a, uint32(qx))) = jY
	qy = m.G2
	qz = m.G2
	qA = *(*int32)(unsafe.Add(a, uint32(qz)))
	*(*int32)(unsafe.Add(a, uint32(qy))) = qA + 4
	qB = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(qB)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = aF
	*(*int32)(unsafe.Add(a, uint32(dN)+4)) = jW
	*(*int32)(unsafe.Add(a, uint32(dN)+8)) = jX
	*(*int32)(unsafe.Add(a, uint32(dN)+12)) = dK
	qC = m.G2
	qD = m.G2
	qE = *(*int32)(unsafe.Add(a, uint32(qD)))
	*(*int32)(unsafe.Add(a, uint32(qC))) = qE + 16
	goto L
eJ:
	qh = m.G2
	qi = m.G2
	qj = *(*int32)(unsafe.Add(a, uint32(qi)))
	*(*int32)(unsafe.Add(a, uint32(qh))) = qj - 4
	qk = m.G2
	ql = *(*int32)(unsafe.Add(a, uint32(qk)))
	qm = *(*int32)(unsafe.Add(a, uint32(ql)))
	gs = qm
	goto eK
eL:
	gt = *(*int32)(unsafe.Add(a, uint32(aF+24)))
	jR = gt << 1
	if gt != 0 {
		goto eU
	}
	jS = 8
eV:
	gu = jR
	gv = gt
	dK = jS
	goto eM
eU:
	jS = jR
	goto eV
eN:
	m.StepsLeft = b - 1
	qp = Fn4531(m, dK, 4)
	a = m.M
	b = m.StepsLeft
	qq = m.G1
	if qq == 1 {
		jW = gu
		jX = gv
		jY = 0
		goto M
	}
	dL = qp
	goto eO
eP:
	dM = *(*int32)(unsafe.Add(a, uint32(aF+20)))
	if dM == 0 {
		goto eW
	}
	if 1073741824 <= uint32(dM) {
		goto eX
	}
	gw = *(*int32)(unsafe.Add(a, uint32(aF+16)))
	jU = dM << 2
	if jU == 0 {
		gx = gw
		goto N
	}
	base.MemoryCopy(m, dL, gw, jU)
	gx = gw
N:
	*(*int32)(unsafe.Add(a, uint32(aF+24))) = dK
	*(*int32)(unsafe.Add(a, uint32(aF+16))) = dL
	m.StepsLeft = b - 1
	Fn4535(m, gx)
	a = m.M
	b = m.StepsLeft
	goto L
eX:
	gy = dM
	goto eQ
eW:
	qs = *(*int32)(unsafe.Add(a, uint32(aF+16)))
	gx = qs
	goto N
eR:
	m.StepsLeft = b - 1
	Fn4540(m, 4, gy)
	a = m.M
	b = m.StepsLeft
	jV = 1
	qu = m.G1
	if qu == jV {
		jW = gy
		jX = dL
		jY = jV
		goto M
	}
	goto eS
eT:
	base.Wasm_trap_unreachable()
	for {
	}
eF:
	jZ = dG
	goto eG
aU:
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 1
	qJ = *(*int32)(unsafe.Add(a, uint32(cn+16)))
	*(*int32)(unsafe.Add(a, uint32(qJ+co<<2))) = c
	gk = co | -2147483648
	gl = e
	goto A
aW:
	qL = *(*int32)(unsafe.Add(a, uint32(aX)))
	qM = *(*int32)(unsafe.Add(a, uint32(qL+32)))
	bv = qM
	dO = e + 24
	goto aX
aY:
	m.StepsLeft = b - 1
	qO = Fn7458(m, bv, c, dO)
	a = m.M
	b = m.StepsLeft
	j1 = 1
	qP = m.G1
	if qP == j1 {
		k = aX
		l = c
		n = bv
		o = dO
		p = cp
		q = aW
		r = cq
		s = E
		t = e
		u = D
		v = B
		w = A
		x = h
		y = j
		z = j1
		goto a
	}
	gz = qO
	goto aZ
a0:
	if gz == 0 {
		qS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
		cr = qS & 1
		goto a1
	}
	qR = *(*int32)(unsafe.Add(a, uint32(e)+24))
	gk = qR - 1
	gl = e
	goto A
a2:
	j2 = qT
	goto a3
a4:
	qU = m.G1
	if base.B2i32(qU == 0)|base.B2i32(g == 2) != 0 {
		goto eY
	}
	dP = cr
eZ:
	qX = m.G1
	if dP != 0 {
		goto e0
	}
	j4 = 1
e1:
	if j4 == 0 {
		d = aX
		kl = dP
		km = cp
		kn = cq
		goto bd
	}
	j5 = dP
	goto a5
eY:
	j3 = 0
	m.StepsLeft = b - 1
	qV = Fn6654(m, c, 3710, j3, j3)
	a = m.M
	b = m.StepsLeft
	qW = m.G1
	if qW == 1 {
		k = aX
		l = c
		n = bv
		o = cr
		p = cp
		q = aW
		r = cq
		s = E
		t = e
		u = D
		v = B
		w = A
		x = h
		y = j
		z = 2
		goto a
	}
	dP = qV
	goto eZ
e0:
	j4 = qX
	goto e1
a6:
	gA = *(*int32)(unsafe.Add(a, uint32(aX)))
	j6 = gA + 20
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	qZ = *(*int32)(unsafe.Add(a, uint32(gA+24)))
	dQ = j7
	dR = base.B2i32(j7 != qZ)
	cs = j6
	ct = gA
	goto a7
a8:
	j8 = q0
	goto a9
ba:
	q1 = m.G1
	if base.B2i32(q1 == 0)|base.B2i32(g == 3) != 0 {
		goto e2
	}
e3:
	rB = m.G1
	if rB != 0 {
		goto e4
	}
	rC = *(*int32)(unsafe.Add(a, uint32(cs)))
	kk = rC
e5:
	cu = kk
	goto bb
e2:
	dS = 0
	q2 = m.G1
	if q2 == 2 {
		goto e6
	}
	aG = ct
	j9 = dS
	ka = dS
	kb = dS
e7:
	rb = m.G1
	if rb == 2 {
		goto e8
	}
	gB = dS
e9:
	ri = m.G1
	if ri == 0 {
		goto fa
	}
	gD = j9
	gE = ka
	dU = kb
fb:
	rj = m.G1
	ke = 0
	if base.B2i32(rj == ke)|base.B2i32(gB == ke) != 0 {
		goto fc
	}
	dV = gE
fd:
	rm = m.G1
	if rm == 0 {
		goto fe
	}
	gH = gD
ff:
	ro = m.G1
	if base.B2i32(ro == 0)|base.B2i32(gB == 1) != 0 {
		goto fg
	}
fh:
	rq = m.G1
	if rq == 0 {
		goto fi
	}
O:
	rA = m.G1
	if rA == 1 {
		k = dQ
		l = c
		n = bv
		o = dR
		p = cs
		q = aW
		r = ct
		s = E
		t = e
		u = D
		v = B
		w = A
		x = h
		y = j
		z = 3
		goto a
	}
	goto e3
e6:
	q3 = m.G2
	q4 = m.G2
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)))
	*(*int32)(unsafe.Add(a, uint32(q3))) = q5 - 16
	q6 = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(q6)))
	q7 = *(*int32)(unsafe.Add(a, uint32(dT)))
	q8 = *(*int32)(unsafe.Add(a, uint32(dT)+4))
	q9 = *(*int32)(unsafe.Add(a, uint32(dT)+12))
	ra = *(*int32)(unsafe.Add(a, uint32(dT)+8))
	aG = q7
	j9 = q8
	ka = ra
	kb = q9
	goto e7
P:
	rr = m.G2
	rs = *(*int32)(unsafe.Add(a, uint32(rr)))
	*(*int32)(unsafe.Add(a, uint32(rs))) = kj
	rt = m.G2
	ru = m.G2
	rv = *(*int32)(unsafe.Add(a, uint32(ru)))
	*(*int32)(unsafe.Add(a, uint32(rt))) = rv + 4
	rw = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(rw)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = aG
	*(*int32)(unsafe.Add(a, uint32(dX)+4)) = kh
	*(*int32)(unsafe.Add(a, uint32(dX)+8)) = ki
	*(*int32)(unsafe.Add(a, uint32(dX)+12)) = dU
	rx = m.G2
	ry = m.G2
	rz = *(*int32)(unsafe.Add(a, uint32(ry)))
	*(*int32)(unsafe.Add(a, uint32(rx))) = rz + 16
	goto O
e8:
	rc = m.G2
	rd = m.G2
	re = *(*int32)(unsafe.Add(a, uint32(rd)))
	*(*int32)(unsafe.Add(a, uint32(rc))) = re - 4
	rf = m.G2
	rg = *(*int32)(unsafe.Add(a, uint32(rf)))
	rh = *(*int32)(unsafe.Add(a, uint32(rg)))
	gB = rh
	goto e9
fa:
	gC = *(*int32)(unsafe.Add(a, uint32(aG+24)))
	kc = gC << 1
	if gC != 0 {
		goto fj
	}
	kd = 8
fk:
	gD = kc
	gE = gC
	dU = kd
	goto fb
fj:
	kd = kc
	goto fk
fc:
	m.StepsLeft = b - 1
	rk = Fn4531(m, dU, 4)
	a = m.M
	b = m.StepsLeft
	rl = m.G1
	if rl == 1 {
		kh = gD
		ki = gE
		kj = 0
		goto P
	}
	dV = rk
	goto fd
fe:
	dW = *(*int32)(unsafe.Add(a, uint32(aG+20)))
	if dW == 0 {
		goto fl
	}
	if 1073741824 <= uint32(dW) {
		goto fm
	}
	gF = *(*int32)(unsafe.Add(a, uint32(aG+16)))
	kf = dW << 2
	if kf == 0 {
		gG = gF
		goto Q
	}
	base.MemoryCopy(m, dV, gF, kf)
	gG = gF
Q:
	*(*int32)(unsafe.Add(a, uint32(aG+24))) = dU
	*(*int32)(unsafe.Add(a, uint32(aG+16))) = dV
	m.StepsLeft = b - 1
	Fn4535(m, gG)
	a = m.M
	b = m.StepsLeft
	goto O
fm:
	gH = dW
	goto ff
fl:
	rn = *(*int32)(unsafe.Add(a, uint32(aG+16)))
	gG = rn
	goto Q
fg:
	m.StepsLeft = b - 1
	Fn4540(m, 4, gH)
	a = m.M
	b = m.StepsLeft
	kg = 1
	rp = m.G1
	if rp == kg {
		kh = gH
		ki = dV
		kj = kg
		goto P
	}
	goto fh
fi:
	base.Wasm_trap_unreachable()
	for {
	}
e4:
	kk = dQ
	goto e5
bc:
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 1
	rE = *(*int32)(unsafe.Add(a, uint32(ct+16)))
	*(*int32)(unsafe.Add(a, uint32(rE+cu<<2))) = c
	gk = cu | -2147483648
	gl = e
	goto A
be:
	gI = *(*int32)(unsafe.Add(a, uint32(d)))
	ko = gI + 8
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	rG = *(*int32)(unsafe.Add(a, uint32(gI+12)))
	dY = kp
	dZ = base.B2i32(kp != rG)
	aY = ko
	cv = gI
	goto bf
bg:
	kq = rH
	goto bh
bi:
	rI = m.G1
	if base.B2i32(rI == 0)|base.B2i32(g == 4) != 0 {
		goto fn
	}
fo:
	tr = m.G1
	if tr != 0 {
		goto fp
	}
	ts = *(*int32)(unsafe.Add(a, uint32(aY)))
	kR = ts
fq:
	g7 = kR
	goto bj
fn:
	rJ = m.G1
	if rJ == 2 {
		goto fr
	}
	kr = F
	aC = cv
	ks = F
	gJ = F
	gK = F
	kt = F
	gL = F
fs:
	rV = m.G1
	if rV == 2 {
		goto ft
	}
	d0 = F
fu:
	r2 = m.G1
	if r2 == 0 {
		goto fv
	}
	aH = kr
	gM = ks
	gN = kt
fw:
	r3 = m.G1
	ky = 0
	if base.B2i32(r3 == ky)|base.B2i32(d0 == ky) != 0 {
		goto fx
	}
	cw = gJ
fy:
	r6 = m.G1
	if r6 == 0 {
		goto fz
	}
	d1 = gM
	aI = gK
	d2 = gL
fA:
	r8 = m.G1
	if r8 == 0 {
		goto fB
	}
	d4 = aC
	d5 = d1
fC:
	sg = m.G1
	if base.B2i32(sg == 0)|base.B2i32(d0 == 1) != 0 {
		goto fD
	}
	gV = aH
fE:
	sK = m.G1
	if sK == 0 {
		goto fF
	}
	kJ = gV
	kK = d4
	gW = d5
fG:
	sL = m.G1
	if base.B2i32(sL == 0)|base.B2i32(d0 == 2) != 0 {
		goto fH
	}
fI:
	tg = m.G1
	if tg == 0 {
		goto fJ
	}
R:
	tq = m.G1
	if tq == 1 {
		k = d
		l = c
		n = dY
		o = dZ
		p = aY
		q = aW
		r = cv
		s = E
		t = e
		u = D
		v = B
		w = A
		x = h
		y = j
		z = 4
		goto a
	}
	goto fo
fr:
	rK = m.G2
	rL = m.G2
	rM = *(*int32)(unsafe.Add(a, uint32(rL)))
	*(*int32)(unsafe.Add(a, uint32(rK))) = rM - 28
	rN = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(rN)))
	rO = *(*int32)(unsafe.Add(a, uint32(aZ)))
	rP = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	rQ = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	rR = *(*int32)(unsafe.Add(a, uint32(aZ)+16))
	rS = *(*int32)(unsafe.Add(a, uint32(aZ)+20))
	rT = *(*int32)(unsafe.Add(a, uint32(aZ)+24))
	rU = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	kr = rU
	aC = rO
	ks = rP
	gJ = rQ
	gK = rR
	kt = rT
	gL = rS
	goto fs
B:
	th = m.G2
	ti = *(*int32)(unsafe.Add(a, uint32(th)))
	*(*int32)(unsafe.Add(a, uint32(ti))) = g6
	tj = m.G2
	tk = m.G2
	tl = *(*int32)(unsafe.Add(a, uint32(tk)))
	*(*int32)(unsafe.Add(a, uint32(tj))) = tl + 4
	tm = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(tm)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = g1
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = g0
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = g2
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = g3
	*(*int32)(unsafe.Add(a, uint32(a0)+16)) = g4
	*(*int32)(unsafe.Add(a, uint32(a0)+20)) = g5
	*(*int32)(unsafe.Add(a, uint32(a0)+24)) = gN
	tn = m.G2
	to = m.G2
	tp = *(*int32)(unsafe.Add(a, uint32(to)))
	*(*int32)(unsafe.Add(a, uint32(tn))) = tp + 28
	goto R
ft:
	rW = m.G2
	rX = m.G2
	rY = *(*int32)(unsafe.Add(a, uint32(rX)))
	*(*int32)(unsafe.Add(a, uint32(rW))) = rY - 4
	rZ = m.G2
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)))
	r1 = *(*int32)(unsafe.Add(a, uint32(r0)))
	d0 = r1
	goto fu
fv:
	ku = aC + 12
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	kw = kv << 1
	if kv != 0 {
		goto fK
	}
	kx = 8
fL:
	aH = kx
	gM = kw
	gN = ku
	goto fw
fK:
	kx = kw
	goto fL
fx:
	m.StepsLeft = b - 1
	r4 = Fn4531(m, aH, 56)
	a = m.M
	b = m.StepsLeft
	r5 = m.G1
	if r5 == 1 {
		g0 = aH
		g1 = aC
		g2 = gM
		g3 = gJ
		g4 = gK
		g5 = gL
		g6 = 0
		goto B
	}
	cw = r4
	goto fy
fz:
	kz = *(*int32)(unsafe.Add(a, uint32(aC+8)))
	r7 = *(*int32)(unsafe.Add(a, uint32(aC)))
	d1 = kz
	aI = r7
	d2 = base.B2i32(kz == 0)
	goto fA
fB:
	if d2 != 0 {
		goto S
	}
	pv = base.I64_extend_i32_u(d1) * 56
	if base.I32_wrap_i64(int64(uint64(pv)>>32)) != 0 {
		kJ = aH
		kK = aC
		gW = d1
		goto fG
	}
	kA = base.I32_wrap_i64(pv)
	if kA == 0 {
		goto S
	}
	base.MemoryCopy(m, cw, aI, kA)
S:
	*(*int32)(unsafe.Add(a, uint32(aC))) = cw
	*(*int32)(unsafe.Add(a, uint32(gN))) = aH
	r9 = m.G0
	gO = r9 - 16
	m.G0 = gO
	if aI == 0 {
		goto C
	}
	sa = *(*int32)(unsafe.Add(a, _consts[48]))
	if sa != 0 {
		goto fM
	}
	m.StepsLeft = b - 1
	Fn9843(m, aI)
	a = m.M
	b = m.StepsLeft
C:
	m.G0 = gO + 16
	kD = aC + 4
	sf = *(*int32)(unsafe.Add(a, uint32(kD)))
	d4 = kD
	d5 = sf
	goto fC
fM:
	kB = *(*int32)(unsafe.Add(a, _consts[49]))
	if kB == 0 {
		goto fN
	}
	cx = kB
fO:
	if cx == 0 {
		d3 = cx
		goto h
	}
	sc = *(*int32)(unsafe.Add(a, _consts[50]))
	if sc != 0 {
		d3 = cx
		goto h
	}
	sd = *(*int32)(unsafe.Add(a, uint32(cx+328)))
	m.StepsLeft = b - 1
	Fn4532(m, sd, aI)
	a = m.M
	b = m.StepsLeft
	goto C
h:
	m.StepsLeft = b - 1
	se = Fn4442(m, d3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4532(m, se, aI)
	a = m.M
	b = m.StepsLeft
	goto C
fN:
	gP = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(gO)+12)) = gP
	gQ = 0
	if gP == gQ {
		d3 = gQ
		goto h
	}
	kC = *(*int32)(unsafe.Add(a, uint32(gP+28)))
	if kC == 0 {
		d3 = gQ
		goto h
	}
	sb = *(*int32)(unsafe.Add(a, uint32(kC+12)))
	cx = sb
	goto fO
fD:
	sh = m.G1
	if sh == 2 {
		goto fP
	}
	d6 = d5
	gS = aH
	gT = 4
fQ:
	sp = m.G1
	sq = m.G1
	if sq == 2 {
		goto fR
	}
	kE = 0
fS:
	if base.B2i32(sp == 0)|base.B2i32(kE == 0) != 0 {
		goto fT
	}
	kG = d6
fU:
	sz = m.G1
	if sz == 0 {
		goto fV
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	kI = 1
	sJ = m.G1
	if sJ == kI {
		g0 = aH
		g1 = d4
		g2 = d5
		g3 = cw
		g4 = aI
		g5 = d2
		g6 = kI
		goto B
	}
	gV = kH
	goto fE
fP:
	si = m.G2
	sj = m.G2
	sk = *(*int32)(unsafe.Add(a, uint32(sj)))
	*(*int32)(unsafe.Add(a, uint32(si))) = sk - 12
	sl = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(sl)))
	sm = *(*int32)(unsafe.Add(a, uint32(gR)))
	sn = *(*int32)(unsafe.Add(a, uint32(gR)+4))
	so = *(*int32)(unsafe.Add(a, uint32(gR)+8))
	d6 = sm
	gS = sn
	gT = so
	goto fQ
fW:
	sA = m.G2
	sB = *(*int32)(unsafe.Add(a, uint32(sA)))
	*(*int32)(unsafe.Add(a, uint32(sB))) = kF
	sC = m.G2
	sD = m.G2
	sE = *(*int32)(unsafe.Add(a, uint32(sD)))
	*(*int32)(unsafe.Add(a, uint32(sC))) = sE + 4
	sF = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(sF)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = d6
	*(*int32)(unsafe.Add(a, uint32(gU)+4)) = gS
	*(*int32)(unsafe.Add(a, uint32(gU)+8)) = gT
	sG = m.G2
	sH = m.G2
	sI = *(*int32)(unsafe.Add(a, uint32(sH)))
	*(*int32)(unsafe.Add(a, uint32(sG))) = sI + 12
	kH = 0
	goto T
fR:
	sr = m.G2
	ss = m.G2
	st = *(*int32)(unsafe.Add(a, uint32(ss)))
	*(*int32)(unsafe.Add(a, uint32(sr))) = st - 4
	su = m.G2
	sv = *(*int32)(unsafe.Add(a, uint32(su)))
	sw = *(*int32)(unsafe.Add(a, uint32(sv)))
	kE = sw
	goto fS
fT:
	kF = 0
	m.StepsLeft = b - 1
	sx = Fn4607(m, d6, gS, gT, kF)
	a = m.M
	b = m.StepsLeft
	sy = m.G1
	if sy == 1 {
		goto fW
	}
	kG = sx
	goto fU
fV:
	kH = kG
	goto T
fF:
	*(*int32)(unsafe.Add(a, uint32(d4))) = gV
	goto R
fH:
	kL = 0
	sM = m.G1
	if sM == 2 {
		goto fX
	}
	gX = 56
	kN = kL
fY:
	sT = m.G1
	if sT == 2 {
		goto fZ
	}
	kO = kL
f0:
	s0 = m.G1
	if s0 == 0 {
		goto f1
	}
	gY = gX
	gZ = kN
f2:
	s3 = m.G1
	kP = 0
	if base.B2i32(s3 == kP)|base.B2i32(kO == kP) != 0 {
		goto f3
	}
f4:
	s5 = m.G1
	if s5 == 0 {
		goto f5
	}
f6:
	tf = m.G1
	if tf == 1 {
		g0 = kJ
		g1 = kK
		g2 = gW
		g3 = cw
		g4 = aI
		g5 = d2
		g6 = 2
		goto B
	}
	goto fI
fX:
	sN = m.G2
	sO = m.G2
	sP = *(*int32)(unsafe.Add(a, uint32(sO)))
	*(*int32)(unsafe.Add(a, uint32(sN))) = sP - 8
	sQ = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(sQ)))
	sR = *(*int32)(unsafe.Add(a, uint32(kM)))
	sS = *(*int32)(unsafe.Add(a, uint32(kM)+4))
	gX = sR
	kN = sS
	goto fY
f7:
	s6 = m.G2
	s7 = *(*int32)(unsafe.Add(a, uint32(s6)))
	*(*int32)(unsafe.Add(a, uint32(s7))) = 0
	s8 = m.G2
	s9 = m.G2
	ta = *(*int32)(unsafe.Add(a, uint32(s9)))
	*(*int32)(unsafe.Add(a, uint32(s8))) = ta + 4
	tb = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(tb)))
	*(*int32)(unsafe.Add(a, uint32(kQ))) = gY
	*(*int32)(unsafe.Add(a, uint32(kQ)+4)) = gZ
	tc = m.G2
	td = m.G2
	te = *(*int32)(unsafe.Add(a, uint32(td)))
	*(*int32)(unsafe.Add(a, uint32(tc))) = te + 8
	goto f6
fZ:
	sU = m.G2
	sV = m.G2
	sW = *(*int32)(unsafe.Add(a, uint32(sV)))
	*(*int32)(unsafe.Add(a, uint32(sU))) = sW - 4
	sX = m.G2
	sY = *(*int32)(unsafe.Add(a, uint32(sX)))
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)))
	kO = sZ
	goto f0
f1:
	s1 = m.G0
	d7 = s1 - 16
	m.G0 = d7
	*(*int32)(unsafe.Add(a, uint32(d7))) = gX
	*(*int32)(unsafe.Add(a, uint32(d7)+4)) = gW
	s2 = *(*int32)(unsafe.Add(a, _consts[20]))
	gY = s2
	gZ = d7
	goto f2
f3:
	m.StepsLeft = b - 1
	Fn3987(m, gY, 16958565, gZ)
	a = m.M
	b = m.StepsLeft
	s4 = m.G1
	if s4 == 1 {
		goto f7
	}
	goto f4
f5:
	base.Wasm_trap_unreachable()
	for {
	}
fJ:
	base.Wasm_trap_unreachable()
	for {
	}
fp:
	kR = dY
	goto fq
bk:
	kS = *(*int32)(unsafe.Add(a, uint32(cv)))
	cy = kS + g7*56
	*(*int32)(unsafe.Add(a, uint32(cy+24))) = 2
	*(*int64)(unsafe.Add(a, uint32(cy+8))) = 0
	g8 = 0
	*(*int32)(unsafe.Add(a, uint32(cy))) = g8
	*(*int32)(unsafe.Add(a, uint32(cy+16))) = g8
	*(*uint8)(unsafe.Add(a, uint32(cy+4))) = uint8(g8)
	kT = *(*int32)(unsafe.Add(a, uint32(aY)))
	kU = kT + 1
	*(*int32)(unsafe.Add(a, uint32(aY))) = kU
	tu = *(*int32)(unsafe.Add(a, uint32(d)))
	tv = *(*int32)(unsafe.Add(a, uint32(tu+32)))
	cz = kU
	d8 = tv
	d9 = kS
	f = kT
	goto bl
bm:
	m.StepsLeft = b - 1
	tx = Fn7461(m, d8, c, cz)
	a = m.M
	b = m.StepsLeft
	ty = m.G1
	if ty == 1 {
		k = d
		l = c
		n = cz
		o = d8
		p = aY
		q = d9
		r = f
		s = E
		t = e
		u = D
		v = B
		w = A
		x = h
		y = j
		z = 5
		goto a
	}
	kV = tx
	goto bn
bo:
	tA = *(*int32)(unsafe.Add(a, uint32(c)))
	tB = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	g9 = tB
	bw = tA
	goto bp
bq:
	if g9 != 0 {
		goto U
	}
	if bw&31 != 11 {
		goto U
	}
	kW = *(*int32)(unsafe.Add(a, uint32(c+12)))
	tD = base.B2i32(kW == 0)
	if kW == 0 {
		oZ = d
		jg = c
		jh = cz
		ji = tD
		jj = bw
		jk = d9
		jl = g
		jm = f
		jn = E
		jo = e
		jp = D
		jq = B
		jr = A
		js = h
		jt = j
		goto ei
	}
U:
	kX = f * 56
	tE = *(*int32)(unsafe.Add(a, uint32(d)))
	tF = *(*int32)(unsafe.Add(a, uint32(tE)))
	kY = kX + tF + 4
	tG = int32(uint32(bw)>>11) & 1
	*(*uint8)(unsafe.Add(a, uint32(kY))) = uint8(tG)
	pw = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = pw
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = pw
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = d
	ea = kX
	eb = e + 28
	ha = kY
	goto br
bs:
	m.StepsLeft = b - 1
	Fn8507(m, c, 3720, eb)
	a = m.M
	b = m.StepsLeft
	tI = m.G1
	if tI == 1 {
		k = d
		l = c
		n = ea
		o = eb
		p = bw
		q = ha
		r = f
		s = E
		t = e
		u = D
		v = B
		w = A
		x = h
		y = j
		z = 6
		goto a
	}
	goto bt
bu:
	kZ = *(*int32)(unsafe.Add(a, uint32(d)))
	tK = *(*int32)(unsafe.Add(a, uint32(kZ)))
	k0 = tK + ea
	k1 = k0 + 8
	tL = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(k1))) = tL
	Hu = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(k0+12))) = Hu
	k2 = *(*int32)(unsafe.Add(a, uint32(c)))
	ak = k2&31 - 1
	aq = kZ
	al = k2
	an = k1
	goto bv
bw:
	switch ak {
	case 0:
		l6 = ak
		hL = aq
		l7 = al
		hM = an
		hN = E
		hO = D
		hP = B
		hQ = A
		goto cp
	default:
		aA = d
		ah = c
		aE = ak
		b4 = aq
		aQ = al
		ao = an
		J = g
		aR = f
		R = E
		C = e
		S = D
		K = B
		L = A
		N = h
		O = j
		goto e
	case 4:
	case 5:
		nj = ak
		fb = aq
		ix = al
		iy = an
		c5 = E
		c6 = D
		c7 = B
		c8 = A
		c9 = h
		da = j
		goto dl
	case 6:
		cF = ak
		lN = aq
		a2 = al
		lO = an
		hx = E
		cG = D
		cH = B
		goto bV
	case 7:
		hB = ak
		lY = aq
		hC = al
		hD = an
		hE = E
		cK = D
		a3 = B
		a4 = A
		goto b8
	case 8:
		bD = ak
		cO = aq
		bE = al
		bF = an
		bG = E
		hU = D
		eG = B
		az = A
		goto cr
	case 10:
		is = ak
		m7 = aq
		it = al
		e2 = an
		e3 = E
		c1 = D
		c2 = B
		bO = A
		goto cZ
	case 11:
		dd = ak
		nF = aq
		de = al
		bT = an
		bU = E
		bV = D
		bW = B
		bX = A
		bY = h
		bZ = j
		goto dr
	case 12:
		mK = ak
		mL = aq
		cR = al
		mM = an
		cS = E
		cT = D
		mN = B
		bI = A
		goto cL
	}
	tN = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	ec = tN
	goto bx
by:
	k3 = tO
	goto bz
bA:
	tP = m.G1
	if base.B2i32(tP == 0)|base.B2i32(g == 7) != 0 {
		goto f8
	}
f9:
	us = m.G1
	if us != 0 {
		goto ga
	}
	ut = *(*int32)(unsafe.Add(a, uint32(c)))
	li = ut
gb:
	ei = li
	goto bB
f8:
	cA = 0
	tQ = m.G1
	if tQ == 2 {
		goto gc
	}
	aJ = c
	k4 = cA
	k5 = cA
	k6 = cA
gd:
	tZ = m.G1
	if tZ == 2 {
		goto ge
	}
	hb = cA
gf:
	t6 = m.G1
	if t6 == 0 {
		goto gg
	}
	k7 = cA
	ef = k4
	hc = k5
	hd = k6
gh:
	t8 = m.G1
	if t8 == 0 {
		goto gi
	}
	he = ef
	eg = hd
gj:
	t9 = m.G1
	if eg != 0 {
		goto gk
	}
	la = 1
gl:
	hf = 0
	ua = m.G1
	if base.B2i32(ua == hf)|base.B2i32(hb == hf) != 0 {
		goto gm
	}
	lb = hf
gn:
	if lb != 0 {
		goto gp
	}
	hg = he
gq:
	ud = m.G1
	if ud == 0 {
		goto gr
	}
	lc = eg
gs:
	ld = hg
	hh = lc
gt:
	ug = m.G1
	if base.B2i32(ug == 0)|base.B2i32(hb == 1) != 0 {
		goto gu
	}
d:
	ur = m.G1
	if ur == 1 {
		k = d
		l = c
		n = ak
		o = ec
		p = al
		q = an
		r = f
		s = E
		t = e
		u = D
		v = B
		w = A
		x = h
		y = j
		z = 7
		goto a
	}
	goto f9
gc:
	tR = m.G2
	tS = m.G2
	tT = *(*int32)(unsafe.Add(a, uint32(tS)))
	*(*int32)(unsafe.Add(a, uint32(tR))) = tT - 16
	tU = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(tU)))
	tV = *(*int32)(unsafe.Add(a, uint32(ed)))
	tW = *(*int32)(unsafe.Add(a, uint32(ed)+4))
	tX = *(*int32)(unsafe.Add(a, uint32(ed)+8))
	tY = *(*int32)(unsafe.Add(a, uint32(ed)+12))
	aJ = tV
	k4 = tW
	k5 = tY
	k6 = tX
	goto gd
V:
	ui = m.G2
	uj = *(*int32)(unsafe.Add(a, uint32(ui)))
	*(*int32)(unsafe.Add(a, uint32(uj))) = lh
	uk = m.G2
	ul = m.G2
	um = *(*int32)(unsafe.Add(a, uint32(ul)))
	*(*int32)(unsafe.Add(a, uint32(uk))) = um + 4
	un = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(un)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = aJ
	*(*int32)(unsafe.Add(a, uint32(eh)+4)) = lf
	*(*int32)(unsafe.Add(a, uint32(eh)+8)) = lg
	*(*int32)(unsafe.Add(a, uint32(eh)+12)) = hc
	uo = m.G2
	up = m.G2
	uq = *(*int32)(unsafe.Add(a, uint32(up)))
	*(*int32)(unsafe.Add(a, uint32(uo))) = uq + 16
	goto d
ge:
	t0 = m.G2
	t1 = m.G2
	t2 = *(*int32)(unsafe.Add(a, uint32(t1)))
	*(*int32)(unsafe.Add(a, uint32(t0))) = t2 - 4
	t3 = m.G2
	t4 = *(*int32)(unsafe.Add(a, uint32(t3)))
	t5 = *(*int32)(unsafe.Add(a, uint32(t4)))
	hb = t5
	goto gf
gg:
	ee = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if ee&8192 == 0 {
		goto d
	}
	if aJ == 0 {
		goto d
	}
	if aJ&3 != 0 {
		goto d
	}
	if ee&1073745920 == 0 {
		goto d
	}
	t7 = *(*int32)(unsafe.Add(a, uint32(aJ+12)))
	k7 = base.B2i32(uint32(ee&532676608) < 12582912)
	ef = ee
	hc = t7
	hd = 1
	goto gh
gi:
	if k7 != 0 {
		ld = ef
		hh = hd
		goto gt
	}
	k8 = 127
	k9 = int32(uint32(ef)>>22) & k8
	he = k9
	eg = base.B2i32(k9 != k8)
	goto gj
gk:
	la = t9
	goto gl
gm:
	lb = la
	goto gn
gp:
	m.StepsLeft = b - 1
	ub = Fn3562(m, aJ)
	a = m.M
	b = m.StepsLeft
	uc = m.G1
	if uc == 1 {
		lf = he
		lg = eg
		lh = 0
		goto V
	}
	hg = ub
	goto gq
gr:
	m.StepsLeft = b - 1
	ue = Fn3569(m, hg)
	a = m.M
	b = m.StepsLeft
	uf = *(*int32)(unsafe.Add(a, uint32(ue+12)))
	lc = uf
	goto gs
gu:
	m.StepsLeft = b - 1
	Fn7515(m, aJ, hc, 0, hh)
	a = m.M
	b = m.StepsLeft
	le = 1
	uh = m.G1
	if uh == le {
		lf = ld
		lg = hh
		lh = le
		goto V
	}
	goto d
ga:
	li = al
	goto gb
bC:
	lj = 127
	lk = int32(uint32(ei)>>22) & lj
	uv = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ar = uv
	ej = lk
	ek = base.B2i32(lk != lj)
	goto bD
bE:
	ll = uw
	goto bF
bG:
	ux = m.G1
	if base.B2i32(ux == 0)|base.B2i32(g == 8) != 0 {
		goto gv
	}
	lm = ej
gw:
	aK = lm
	goto bH
gv:
	m.StepsLeft = b - 1
	uy = Fn3562(m, c)
	a = m.M
	b = m.StepsLeft
	uz = m.G1
	if uz == 1 {
		k = d
		l = c
		n = ar
		o = ej
		p = ei
		q = ek
		r = f
		s = E
		t = e
		u = D
		v = B
		w = A
		x = h
		y = j
		z = 8
		goto a
	}
	lm = uy
	goto gw
bI:
	ln = 0
	if aK < ln {
		hi = ln
		goto W
	}
	lo = aK & 16777215
	uB = *(*int32)(unsafe.Add(a, _consts[13]))
	if uB <= lo {
		hi = 0
		goto W
	}
	uC = *(*int32)(unsafe.Add(a, uint32(lo<<4)+uint32(_consts[14])))
	hi = uC
W:
	lp = hi + 12
	uD = *(*int32)(unsafe.Add(a, uint32(lp)))
	aL = uD
	hj = lp
	goto bJ
bK:
	el = 0
	uF = m.G1
	if uF == 2 {
		goto gx
	}
	as = c
	lq = el
	lr = el
gy:
	uN = m.G1
	if uN == 2 {
		goto gz
	}
	ls = el
gA:
	uU = m.G1
	if uU == 0 {
		goto gB
	}
	em = lq
	hl = lr
	lu = el
gC:
	uV = m.G1
	if uV == 0 {
		goto gD
	}
	hm = em
	en = hl
gE:
	uW = m.G1
	if en != 0 {
		goto gF
	}
	lx = 1
gG:
	hn = 0
	uX = m.G1
	if base.B2i32(uX == hn)|base.B2i32(ls == hn) != 0 {
		goto gH
	}
	ly = hn
gI:
	if ly != 0 {
		goto gJ
	}
	ho = hm
gK:
	u0 = m.G1
	if u0 == 0 {
		goto gL
	}
	lz = ho
	lA = en
gM:
	bx = lz
	hp = lA
gN:
	u4 = m.G1
	if u4 == 0 {
		goto gO
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	vi = m.G1
	if vi == 1 {
		k = d
		l = c
		n = ar
		o = aK
		p = aL
		q = hj
		r = f
		s = E
		t = e
		u = D
		v = B
		w = A
		x = h
		y = j
		z = 9
		goto a
	}
	by = cB
	goto bL
gx:
	uG = m.G2
	uH = m.G2
	uI = *(*int32)(unsafe.Add(a, uint32(uH)))
	*(*int32)(unsafe.Add(a, uint32(uG))) = uI - 12
	uJ = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(uJ)))
	uK = *(*int32)(unsafe.Add(a, uint32(hk)))
	uL = *(*int32)(unsafe.Add(a, uint32(hk)+4))
	uM = *(*int32)(unsafe.Add(a, uint32(hk)+8))
	as = uK
	lq = uL
	lr = uM
	goto gy
gP:
	u9 = m.G2
	va = *(*int32)(unsafe.Add(a, uint32(u9)))
	*(*int32)(unsafe.Add(a, uint32(va))) = 0
	vb = m.G2
	vc = m.G2
	vd = *(*int32)(unsafe.Add(a, uint32(vc)))
	*(*int32)(unsafe.Add(a, uint32(vb))) = vd + 4
	ve = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(ve)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = as
	*(*int32)(unsafe.Add(a, uint32(hr)+4)) = hm
	*(*int32)(unsafe.Add(a, uint32(hr)+8)) = en
	vf = m.G2
	vg = m.G2
	vh = *(*int32)(unsafe.Add(a, uint32(vg)))
	*(*int32)(unsafe.Add(a, uint32(vf))) = vh + 12
	cB = 0
	goto f
gz:
	uO = m.G2
	uP = m.G2
	uQ = *(*int32)(unsafe.Add(a, uint32(uP)))
	*(*int32)(unsafe.Add(a, uint32(uO))) = uQ - 4
	uR = m.G2
	uS = *(*int32)(unsafe.Add(a, uint32(uR)))
	uT = *(*int32)(unsafe.Add(a, uint32(uS)))
	ls = uT
	goto gA
gB:
	lt = *(*int32)(unsafe.Add(a, uint32(as)))
	em = lt
	hl = -17
	lu = base.B2i32(uint32(lt&532676608) < 12582912)
	goto gC
gD:
	if lu != 0 {
		bx = em
		hp = hl
		goto gN
	}
	lv = 127
	lw = int32(uint32(em)>>22) & lv
	hm = lw
	en = base.B2i32(lw != lv)
	goto gE
gF:
	lx = uW
	goto gG
gH:
	ly = lx
	goto gI
gJ:
	m.StepsLeft = b - 1
	uY = Fn3562(m, as)
	a = m.M
	b = m.StepsLeft
	uZ = m.G1
	if uZ == 1 {
		goto gP
	}
	ho = uY
	goto gK
gL:
	m.StepsLeft = b - 1
	u1 = Fn3569(m, ho)
	a = m.M
	b = m.StepsLeft
	u2 = *(*int32)(unsafe.Add(a, uint32(u1+12)))
	u3 = *(*int32)(unsafe.Add(a, uint32(as)))
	lz = u3
	lA = -16 - u2
	goto gM
gO:
	if bx&8192 == 0 {
		goto gQ
	}
	if bx&1073745920 != 0 {
		goto gR
	}
	u8 = *(*int32)(unsafe.Add(a, uint32(as+20)))
	cB = u8
	goto f
gQ:
	if as == 0 {
		goto i
	}
	if as&3 != 0 {
		goto i
	}
	if bx&31 != 26 {
		goto i
	}
	if bx&118810 == 53274 {
		goto i
	}
	if bx&131072 != 0 {
		goto gS
	}
	lB = 1610612736
gT:
	hq = lB
gU:
	lC = 66584576
	if hq&lC != lC {
		goto gV
	}
	m.StepsLeft = b - 1
	u6 = Fn4452(m, as)
	a = m.M
	b = m.StepsLeft
	cB = u6 + hp
	goto f
i:
	u5 = *(*int32)(unsafe.Add(a, uint32(as+8)))
	hq = u5
	goto gU
gS:
	lB = 1879048193
	goto gT
gV:
	cB = hp + (int32(uint32(hq)>>17)&508 + 12)
	goto f
gR:
	u7 = *(*int32)(unsafe.Add(a, uint32(as+12)))
	cB = u7
	goto f
bM:
	vk = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	hs = vk
	goto bN
bO:
	if hs != 0 {
		goto X
	}
	vm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if vm&32 == 0 {
		goto X
	}
	lD = 1
	if c == 0 {
		ht = lD
		goto Y
	}
	if c&3 != 0 {
		ht = lD
		goto Y
	}
	vn = *(*int32)(unsafe.Add(a, uint32(c)))
	ht = base.B2i32(vn&1073876992 == 0)
Y:
	if ht != 0 {
		lE = c + 16
		vo = *(*int32)(unsafe.Add(a, uint32(lE)))
		er = lE
		cD = vo
		hu = B
		goto K
	}
X:
	eo = aL + by
	goto bP
bQ:
	lF = 1
	m.StepsLeft = b - 1
	vq = Fn4531(m, eo, lF)
	a = m.M
	b = m.StepsLeft
	vr = m.G1
	if vr == lF {
		k = d
		l = c
		n = ar
		o = aK
		p = aL
		q = eo
		r = f
		s = by
		t = e
		u = D
		v = B
		w = A
		x = h
		y = j
		z = 10
		goto a
	}
	cC = vq
	goto bR
bS:
	if ar == 0 {
		eq = B
		goto Z
	}
	lG = c + 16
	vt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if vt&32 != 0 {
		goto gW
	}
	ep = lG
gX:
	if ar == 0 {
		eq = ep
		goto Z
	}
	base.MemoryCopy(m, cC, ep, ar)
	eq = ep
Z:
	vv = base.B2i32(aL == 0)
	if aL == 0 {
		er = vv
		cD = cC
		hu = eq
		goto K
	}
	lH = ar + cC
	base.MemoryFill(m, lH, int32(0), aL)
	lI = lH
	lJ = eq
	goto bT
gW:
	vu = *(*int32)(unsafe.Add(a, uint32(lG)))
	ep = vu
	goto gX
bU:
	a1 = f * 56
	vx = *(*int32)(unsafe.Add(a, uint32(d)))
	vy = *(*int32)(unsafe.Add(a, uint32(vx)))
	*(*int32)(unsafe.Add(a, uint32(a1+vy))) = 2
	if c == 0 {
		goto aa
	}
	if c&3 != 0 {
		goto aa
	}
	cE = c + 4
j:
	es = *(*int32)(unsafe.Add(a, uint32(cE)))
	if es == 0 {
		goto gY
	}
	vz = int32(*(*uint16)(unsafe.Add(a, uint32(es))))
	if vz&8220 != 0 {
		goto gZ
	}
	lM = es
g0:
	hw = lM
g1:
	vB = *(*int32)(unsafe.Add(a, uint32(d)))
	vC = *(*int32)(unsafe.Add(a, uint32(vB)))
	*(*int32)(unsafe.Add(a, uint32(a1+vC+40))) = hw
	vD = *(*int32)(unsafe.Add(a, uint32(d)))
	vE = *(*int32)(unsafe.Add(a, uint32(vD)))
	*(*int32)(unsafe.Add(a, uint32(a1+vE+24))) = cD
	vF = *(*int32)(unsafe.Add(a, uint32(d)))
	vG = *(*int32)(unsafe.Add(a, uint32(vF)))
	*(*int32)(unsafe.Add(a, uint32(a1+vG+28))) = ar
	vH = *(*int32)(unsafe.Add(a, uint32(d)))
	vI = *(*int32)(unsafe.Add(a, uint32(vH)))
	*(*int32)(unsafe.Add(a, uint32(a1+vI+32))) = by
	vJ = *(*int32)(unsafe.Add(a, uint32(d)))
	vK = *(*int32)(unsafe.Add(a, uint32(vJ)))
	*(*int32)(unsafe.Add(a, uint32(a1+vK+36))) = aK
	H = d
	i = c
	V = ar
	W = aK
	X = a1
	Y = er
	Z = g
	P = f
	aa = by
	T = e
	ab = cD
	ac = hw
	ad = A
	ae = h
	af = j
	goto b
aa:
	switch c {
	case 0:
		cE = 18723844
		goto j
	default:
	case 2:
		goto g2
	case 6:
		goto g3
	}
	if c&1 != 0 {
		goto g4
	}
	lK = 18725340
g5:
	cE = lK
	goto j
g3:
	cE = 18723840
	goto j
g2:
	cE = 18723836
	goto j
g4:
	lK = 18723772
	goto g5
gY:
	hw = 0
	goto g1
gZ:
	lL = es
g6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hv = *(*int32)(unsafe.Add(a, uint32(lL+20)))
	vA = int32(*(*uint16)(unsafe.Add(a, uint32(hv))))
	if vA&8220 != 0 {
		lL = hv
		goto g6
	}
	lM = hv
	goto g0
bW:
	if a2&8192 != 0 {
		goto g7
	}
	lQ = c + 12
	vM = *(*int32)(unsafe.Add(a, uint32(lQ)))
	hy = lQ
	et = vM
g8:
	if et == 0 {
		goto g9
	}
	hz = hy
	ay = et
	goto bX
g7:
	lP = int32(uint32(a2) >> 15)
	hy = lP
	et = lP & 127
	goto g8
g9:
	ax = d
	am = c
	ge = cF
	gf = hy
	gg = a2
	br = et
	cd = g
	bs = f
	bt = 0
	ce = e
	cf = cG
	cg = cH
	ch = A
	ci = h
	cj = j
	goto z
bY:
	m.StepsLeft = b - 1
	vO = Fn4531(m, ay, 4)
	a = m.M
	b = m.StepsLeft
	vP = m.G1
	if vP == 1 {
		k = d
		l = c
		n = cF
		o = hz
		p = a2
		q = ay
		r = f
		s = hx
		t = e
		u = cG
		v = cH
		w = A
		x = h
		y = j
		z = 11
		goto a
	}
	bz = vO
	goto bZ
b0:
	vR = base.B2i32(ay <= 0)
	if ay <= 0 {
		ax = d
		am = c
		ge = cF
		gf = vR
		gg = a2
		br = ay
		cd = g
		bs = f
		bt = bz
		ce = e
		cf = cG
		cg = cH
		ch = A
		ci = h
		cj = j
		goto z
	}
	lR = ay
	lS = 0
	cI = c + 12
	cJ = c + 20
	goto b1
b3:
	vT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if vT&32 != 0 {
		goto ha
	}
	vU = *(*int32)(unsafe.Add(a, uint32(cJ)))
	lV = vU
hb:
	vV = *(*int32)(unsafe.Add(a, uint32(lV+bA)))
	ev = vV
	bB = bA + bz
	goto b4
ha:
	lV = cI
	goto hb
b5:
	m.StepsLeft = b - 1
	vX = Fn6671(m, d, ev)
	a = m.M
	b = m.StepsLeft
	vY = m.G1
	if vY == 1 {
		k = d
		l = c
		n = ev
		o = eu
		p = bA
		q = ay
		r = f
		s = bz
		t = e
		u = cI
		v = cJ
		w = bB
		x = h
		y = j
		z = 12
		goto a
	}
	hA = vX
	goto b6
b7:
	*(*int32)(unsafe.Add(a, uint32(bB))) = hA
	lW = bA + 4
	ew = eu - 1
	lX = base.B2i32(ew == 0)
	if ew == 0 {
		ax = d
		am = c
		ge = lX
		gf = ew
		gg = lW
		br = ay
		cd = g
		bs = f
		bt = bz
		ce = e
		cf = cI
		cg = cJ
		ch = bB
		ci = h
		cj = j
		goto z
	}
	lT = lX
	eu = ew
	bA = lW
	lU = bB
	goto b2
b9:
	v1 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ex = v1
	goto ca
cb:
	m.StepsLeft = b - 1
	v3 = Fn6671(m, d, ex)
	a = m.M
	b = m.StepsLeft
	v4 = m.G1
	if v4 == 1 {
		k = d
		l = c
		n = hB
		o = ex
		p = hC
		q = hD
		r = f
		s = hE
		t = e
		u = cK
		v = a3
		w = a4
		x = h
		y = j
		z = 13
		goto a
	}
	a5 = v3
	goto cc
cd:
	hF = *(*int32)(unsafe.Add(a, uint32(c)))
	if hF&32768 == 0 {
		goto hc
	}
	v6 = *(*int32)(unsafe.Add(a, uint32(c+28)))
	hG = v6
hd:
	lZ = 0
	bC = hG
	hH = lZ
	ey = hF
	ez = base.B2i32(hG == lZ)
	goto ce
hc:
	hG = int32(uint32(hF)>>16) & 15
	goto hd
cf:
	if ez != 0 {
		cL = hH
		goto cj
	}
	eA = bC << 1
	goto cg
ch:
	m.StepsLeft = b - 1
	v9 = Fn4531(m, eA, 4)
	a = m.M
	b = m.StepsLeft
	wa = m.G1
	if wa == 1 {
		k = d
		l = c
		n = bC
		o = eA
		p = ey
		q = ez
		r = f
		s = a5
		t = e
		u = cK
		v = a3
		w = a4
		x = h
		y = j
		z = 14
		goto a
	}
	l2 = v9
	goto ci
ck:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = cL
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = d
	eB = e + 28
	goto cl
cm:
	m.StepsLeft = b - 1
	wd = Fn4727(m, c, 3721, eB)
	a = m.M
	b = m.StepsLeft
	we = m.G1
	if we == 1 {
		k = d
		l = c
		n = bC
		o = cL
		p = ey
		q = eB
		r = f
		s = a5
		t = e
		u = cK
		v = a3
		w = a4
		x = h
		y = j
		z = 15
		goto a
	}
	eC = wd
	goto cn
co:
	aD = f * 56
	wg = *(*int32)(unsafe.Add(a, uint32(d)))
	wh = *(*int32)(unsafe.Add(a, uint32(wg)))
	*(*int32)(unsafe.Add(a, uint32(aD+wh))) = 4
	if c == 0 {
		goto ab
	}
	if c&3 != 0 {
		goto ab
	}
	cM = c + 4
k:
	eD = *(*int32)(unsafe.Add(a, uint32(cM)))
	if eD == 0 {
		goto he
	}
	wi = int32(*(*uint16)(unsafe.Add(a, uint32(eD))))
	if wi&8220 != 0 {
		goto hf
	}
	l5 = eD
hg:
	eE = l5
hh:
	wk = *(*int32)(unsafe.Add(a, uint32(d)))
	wl = *(*int32)(unsafe.Add(a, uint32(wk)))
	*(*int32)(unsafe.Add(a, uint32(aD+wl+40))) = eE
	wm = *(*int32)(unsafe.Add(a, uint32(d)))
	wn = *(*int32)(unsafe.Add(a, uint32(wm)))
	*(*int32)(unsafe.Add(a, uint32(aD+wn+24))) = bC
	wo = *(*int32)(unsafe.Add(a, uint32(d)))
	wp = *(*int32)(unsafe.Add(a, uint32(wo)))
	*(*int32)(unsafe.Add(a, uint32(aD+wp+28))) = cL
	wq = *(*int32)(unsafe.Add(a, uint32(d)))
	wr = *(*int32)(unsafe.Add(a, uint32(wq)))
	*(*int32)(unsafe.Add(a, uint32(aD+wr+32))) = a5
	ws = *(*int32)(unsafe.Add(a, uint32(c)))
	hJ = ws << 7 >> 31 & 6
	wt = *(*int32)(unsafe.Add(a, uint32(d)))
	wu = *(*int32)(unsafe.Add(a, uint32(wt)))
	*(*uint8)(unsafe.Add(a, uint32(aD+wu+36))) = uint8(base.B2i32(hJ&-3 != 0))
	wv = *(*int32)(unsafe.Add(a, uint32(d)))
	ww = *(*int32)(unsafe.Add(a, uint32(wv)))
	wx = *(*int32)(unsafe.Add(a, uint32(c)))
	wy = int32(uint32(wx)>>14) & 1
	*(*uint8)(unsafe.Add(a, uint32(aD+ww+37))) = uint8(wy)
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	if hK != 0 {
		H = d
		i = c
		V = hJ
		W = hK
		X = aD
		Y = eC
		Z = g
		P = f
		aa = a5
		T = e
		ab = eE
		ac = a3
		ad = a4
		ae = h
		af = j
		goto b
	}
	wz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if wz&128 != 0 {
		goto hi
	}
hj:
	H = d
	i = c
	V = hJ
	W = hK
	X = aD
	Y = eC
	Z = g
	P = f
	aa = a5
	T = e
	ab = eE
	ac = a3
	ad = a4
	ae = h
	af = j
	goto b
ab:
	switch c {
	case 0:
		cM = 18723844
		goto k
	default:
	case 2:
		goto hk
	case 6:
		goto hl
	}
	if c&1 != 0 {
		goto hm
	}
	l3 = 18725340
hn:
	cM = l3
	goto k
hl:
	cM = 18723840
	goto k
hk:
	cM = 18723836
	goto k
hm:
	l3 = 18723772
	goto hn
he:
	eE = 0
	goto hh
hf:
	l4 = eD
ho:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hI = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	wj = int32(*(*uint16)(unsafe.Add(a, uint32(hI))))
	if wj&8220 != 0 {
		l4 = hI
		goto ho
	}
	l5 = hI
	goto hg
hi:
	m.StepsLeft = b - 1
	Fn7454(m, c+16)
	a = m.M
	b = m.StepsLeft
	goto hj
cq:
	hR = f * 56
	wB = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hR+wB))) = 5
	if c == 0 {
		goto ac
	}
	if c&3 != 0 {
		goto ac
	}
	cN = c + 4
l:
	eF = *(*int32)(unsafe.Add(a, uint32(cN)))
	if eF == 0 {
		goto hp
	}
	wC = int32(*(*uint16)(unsafe.Add(a, uint32(eF))))
	if wC&8220 != 0 {
		goto hq
	}
	ma = eF
hr:
	hT = ma
hs:
	wE = *(*int32)(unsafe.Add(a, uint32(d)))
	wF = *(*int32)(unsafe.Add(a, uint32(wE)))
	mb = hR + wF + 24
	*(*int32)(unsafe.Add(a, uint32(mb))) = hT
	H = d
	i = c
	V = hT
	W = mb
	X = hR
	Y = hM
	Z = g
	P = f
	aa = hN
	T = e
	ab = hO
	ac = hP
	ad = hQ
	ae = h
	af = j
	goto b
ac:
	switch c {
	case 0:
		cN = 18723844
		goto l
	default:
	case 2:
		goto ht
	case 6:
		goto hu
	}
	if c&1 != 0 {
		goto hv
	}
	l8 = 18725340
hw:
	cN = l8
	goto l
hu:
	cN = 18723840
	goto l
ht:
	cN = 18723836
	goto l
hv:
	l8 = 18723772
	goto hw
hp:
	hT = 0
	goto hs
hq:
	l9 = eF
hx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hS = *(*int32)(unsafe.Add(a, uint32(l9+20)))
	wD = int32(*(*uint16)(unsafe.Add(a, uint32(hS))))
	if wD&8220 != 0 {
		l9 = hS
		goto hx
	}
	ma = hS
	goto hr
cs:
	wH = m.G1
	if wH == 2 {
		goto hy
	}
	eH = c
hz:
	wO = m.G1
	if wO == 2 {
		goto hA
	}
	hV = 0
hB:
	wV = m.G1
	mc = 0
	if base.B2i32(wV == mc)|base.B2i32(hV == mc) != 0 {
		goto hC
	}
	bH = eH
hD:
	wY = m.G1
	if base.B2i32(wY == 0)&(bH&1) != 0 {
		goto hE
	}
	wZ = m.G1
	if base.B2i32(wZ == 0)|base.B2i32(hV == 1) != 0 {
		goto hF
	}
	me = bH
hG:
	w2 = m.G1
	if w2 == 0 {
		goto hH
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	xd = m.G1
	if xd == 1 {
		k = d
		l = c
		n = bD
		o = cO
		p = bE
		q = bF
		r = f
		s = bG
		t = e
		u = hU
		v = eG
		w = az
		x = h
		y = j
		z = 16
		goto a
	}
	U = hW
	goto ct
hy:
	wI = m.G2
	wJ = m.G2
	wK = *(*int32)(unsafe.Add(a, uint32(wJ)))
	*(*int32)(unsafe.Add(a, uint32(wI))) = wK - 4
	wL = m.G2
	wM = *(*int32)(unsafe.Add(a, uint32(wL)))
	wN = *(*int32)(unsafe.Add(a, uint32(wM)))
	eH = wN
	goto hz
ad:
	w3 = m.G2
	w4 = *(*int32)(unsafe.Add(a, uint32(w3)))
	*(*int32)(unsafe.Add(a, uint32(w4))) = mg
	w5 = m.G2
	w6 = m.G2
	w7 = *(*int32)(unsafe.Add(a, uint32(w6)))
	mh = 4
	*(*int32)(unsafe.Add(a, uint32(w5))) = w7 + mh
	w8 = m.G2
	w9 = *(*int32)(unsafe.Add(a, uint32(w8)))
	*(*int32)(unsafe.Add(a, uint32(w9))) = mf
	xa = m.G2
	xb = m.G2
	xc = *(*int32)(unsafe.Add(a, uint32(xb)))
	*(*int32)(unsafe.Add(a, uint32(xa))) = xc + mh
	hW = 0
	goto D
hA:
	wP = m.G2
	wQ = m.G2
	wR = *(*int32)(unsafe.Add(a, uint32(wQ)))
	*(*int32)(unsafe.Add(a, uint32(wP))) = wR - 4
	wS = m.G2
	wT = *(*int32)(unsafe.Add(a, uint32(wS)))
	wU = *(*int32)(unsafe.Add(a, uint32(wT)))
	hV = wU
	goto hB
hC:
	m.StepsLeft = b - 1
	wW = Fn7890(m, eH)
	a = m.M
	b = m.StepsLeft
	wX = m.G1
	if wX == 1 {
		mf = eH
		mg = 0
		goto ad
	}
	bH = wW
	goto hD
hE:
	hW = bH >> 1
	goto D
hF:
	m.StepsLeft = b - 1
	w0 = Fn5895(m, bH)
	a = m.M
	b = m.StepsLeft
	md = 1
	w1 = m.G1
	if w1 == md {
		mf = bH
		mg = md
		goto ad
	}
	me = w0
	goto hG
hH:
	hW = me
	goto D
cu:
	aw = d
	ai = c
	f9 = bD
	ga = cO
	gb = bE
	bk = bF
	bl = g
	aT = f
	bm = bG
	bn = e
	aU = U
	aV = 0
	bo = az
	bp = h
	bq = j
	goto y
cv:
	m.StepsLeft = b - 1
	xg = Fn4531(m, U, 4)
	a = m.M
	b = m.StepsLeft
	xh = m.G1
	if xh == 1 {
		k = d
		l = c
		n = bD
		o = cO
		p = bE
		q = bF
		r = f
		s = bG
		t = e
		u = U
		v = eG
		w = az
		x = h
		y = j
		z = 17
		goto a
	}
	aM = xg
	goto cw
cx:
	xj = base.B2i32(U <= 0)
	if U <= 0 {
		aw = d
		ai = c
		f9 = bD
		ga = xj
		gb = bE
		bk = bF
		bl = g
		aT = f
		bm = bG
		bn = e
		aU = U
		aV = aM
		bo = az
		bp = h
		bq = j
		goto y
	}
	mi = 1
	mj = aM
	mk = 0
	goto cy
cA:
	cP = base.B2i32(0 <= aN+1073741824)
	eI = a6
	goto cB
cC:
	mn = xl
	goto cD
cE:
	xm = m.G1
	if base.B2i32(xm == 0)|base.B2i32(g == 18) != 0 {
		goto hI
	}
	mx = eI
hJ:
	a9 = mx
	goto cF
hI:
	hX = 0
	xn = m.G1
	if xn == 2 {
		goto hK
	}
	cQ = aN
	mo = hX
	mp = hX
hL:
	xv = m.G1
	if xv == 2 {
		goto hM
	}
	mq = hX
hN:
	xC = m.G1
	if xC == 0 {
		goto hO
	}
	eJ = mo
	eK = mp
hP:
	xE = m.G1
	ms = 0
	if base.B2i32(xE == ms)|base.B2i32(mq == ms) != 0 {
		goto hQ
	}
	a8 = eJ
hR:
	xH = m.G1
	if xH == 0 {
		goto hS
	}
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	xS = m.G1
	if xS == 1 {
		k = d
		l = c
		n = a6
		o = a7
		p = aN
		q = cP
		r = f
		s = eI
		t = e
		u = U
		v = aM
		w = az
		x = h
		y = j
		z = 18
		goto a
	}
	mx = mw
	goto hJ
hK:
	xo = m.G2
	xp = m.G2
	xq = *(*int32)(unsafe.Add(a, uint32(xp)))
	*(*int32)(unsafe.Add(a, uint32(xo))) = xq - 12
	xr = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(xr)))
	xs = *(*int32)(unsafe.Add(a, uint32(hY)))
	xt = *(*int32)(unsafe.Add(a, uint32(hY)+4))
	xu = *(*int32)(unsafe.Add(a, uint32(hY)+8))
	cQ = xs
	mo = xt
	mp = xu
	goto hL
hT:
	xJ = m.G2
	xK = *(*int32)(unsafe.Add(a, uint32(xJ)))
	*(*int32)(unsafe.Add(a, uint32(xK))) = 0
	xL = m.G2
	xM = m.G2
	xN = *(*int32)(unsafe.Add(a, uint32(xM)))
	*(*int32)(unsafe.Add(a, uint32(xL))) = xN + 4
	xO = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(xO)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = cQ
	*(*int32)(unsafe.Add(a, uint32(h1)+4)) = eJ
	*(*int32)(unsafe.Add(a, uint32(h1)+8)) = eK
	xP = m.G2
	xQ = m.G2
	xR = *(*int32)(unsafe.Add(a, uint32(xQ)))
	*(*int32)(unsafe.Add(a, uint32(xP))) = xR + 12
	mw = 0
	goto ae
hM:
	xw = m.G2
	xx = m.G2
	xy = *(*int32)(unsafe.Add(a, uint32(xx)))
	*(*int32)(unsafe.Add(a, uint32(xw))) = xy - 4
	xz = m.G2
	xA = *(*int32)(unsafe.Add(a, uint32(xz)))
	xB = *(*int32)(unsafe.Add(a, uint32(xA)))
	mq = xB
	goto hN
hO:
	mr = cQ >> 31
	xD = *(*int32)(unsafe.Add(a, _consts[51]))
	eJ = xD
	eK = mr ^ cQ - mr
	goto hP
hQ:
	hZ = 1
	m.StepsLeft = b - 1
	xF = Fn3246(m, eJ, hZ, hZ)
	a = m.M
	b = m.StepsLeft
	xG = m.G1
	if xG == hZ {
		goto hT
	}
	a8 = xF
	goto hR
hS:
	h0 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if h0&16384 != 0 {
		goto hU
	}
	xI = *(*int32)(unsafe.Add(a, uint32(a8+16)))
	*(*int32)(unsafe.Add(a, uint32(xI))) = eK
	mu = h0
	mv = 1
hV:
	*(*int32)(unsafe.Add(a, uint32(a8+12))) = mv
	if cQ < 0 {
		goto hW
	}
hX:
	mw = a8
	goto ae
hU:
	mt = h0&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(a8))) = mt
	mu = mt
	mv = eK
	goto hV
hW:
	*(*int32)(unsafe.Add(a, uint32(a8))) = mu & -8193
	goto hX
cG:
	my = 0
	xU = m.G1
	if xU == 2 {
		goto hY
	}
	ba = c
	h3 = a9
	mz = my
hZ:
	x2 = m.G1
	if x2 == 2 {
		goto h0
	}
	h4 = my
h1:
	x9 = m.G1
	if x9 == 0 {
		goto h2
	}
	eM = h3
	eN = mz
h3:
	yb = m.G1
	mA = 0
	if base.B2i32(yb == mA)|base.B2i32(h4 == mA) != 0 {
		goto h4
	}
	eO = eM
h5:
	ye = m.G1
	if ye == 0 {
		goto h6
	}
	h5 = eO
h7:
	yj = m.G1
	if base.B2i32(yj == 0)|base.B2i32(h4 == 1) != 0 {
		goto h8
	}
h9:
	yl = m.G1
	if yl == 0 {
		goto ia
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	yv = m.G1
	if yv == 1 {
		k = d
		l = c
		n = a6
		o = a7
		p = aN
		q = cP
		r = f
		s = a9
		t = e
		u = U
		v = aM
		w = az
		x = h
		y = j
		z = 19
		goto a
	}
	eP = mG
	goto cH
hY:
	xV = m.G2
	xW = m.G2
	xX = *(*int32)(unsafe.Add(a, uint32(xW)))
	*(*int32)(unsafe.Add(a, uint32(xV))) = xX - 12
	xY = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(xY)))
	xZ = *(*int32)(unsafe.Add(a, uint32(h2)))
	x0 = *(*int32)(unsafe.Add(a, uint32(h2)+8))
	x1 = *(*int32)(unsafe.Add(a, uint32(h2)+4))
	ba = xZ
	h3 = x1
	mz = x0
	goto hZ
ag:
	ym = m.G2
	yn = *(*int32)(unsafe.Add(a, uint32(ym)))
	*(*int32)(unsafe.Add(a, uint32(yn))) = mF
	yo = m.G2
	yp = m.G2
	yq = *(*int32)(unsafe.Add(a, uint32(yp)))
	*(*int32)(unsafe.Add(a, uint32(yo))) = yq + 4
	yr = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(yr)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = ba
	*(*int32)(unsafe.Add(a, uint32(h6)+4)) = mE
	*(*int32)(unsafe.Add(a, uint32(h6)+8)) = eN
	ys = m.G2
	yt = m.G2
	yu = *(*int32)(unsafe.Add(a, uint32(yt)))
	*(*int32)(unsafe.Add(a, uint32(ys))) = yu + 12
	mG = 0
	goto af
h0:
	x3 = m.G2
	x4 = m.G2
	x5 = *(*int32)(unsafe.Add(a, uint32(x4)))
	*(*int32)(unsafe.Add(a, uint32(x3))) = x5 - 4
	x6 = m.G2
	x7 = *(*int32)(unsafe.Add(a, uint32(x6)))
	x8 = *(*int32)(unsafe.Add(a, uint32(x7)))
	h4 = x8
	goto h1
h2:
	ya = m.G0
	eL = ya - 16
	m.G0 = eL
	*(*int32)(unsafe.Add(a, uint32(eL)+12)) = h3
	eM = eL + 12
	eN = eL
	goto h3
h4:
	mB = 0
	m.StepsLeft = b - 1
	yc = Fn7886(m, ba, eM, mB)
	a = m.M
	b = m.StepsLeft
	yd = m.G1
	if yd == 1 {
		mE = eM
		mF = mB
		goto ag
	}
	eO = yc
	goto h5
h6:
	if !(0 <= eO) {
		yi = *(*int32)(unsafe.Add(a, uint32(eN)+12))
		h5 = yi
		goto h7
	}
	yf = int32(*(*uint16)(unsafe.Add(a, uint32(ba)+1)))
	if yf&4064 != 0 {
		goto ib
	}
	yg = *(*int32)(unsafe.Add(a, uint32(ba+20)))
	mC = yg
ic:
	yh = *(*int32)(unsafe.Add(a, uint32(mC+eO<<2)))
	m.G0 = eN + 16
	mG = yh
	goto af
ib:
	mC = ba + 16
	goto ic
h8:
	m.StepsLeft = b - 1
	Fn7887(m, ba, h5)
	a = m.M
	b = m.StepsLeft
	mD = 1
	yk = m.G1
	if yk == mD {
		mE = h5
		mF = mD
		goto ag
	}
	goto h9
ia:
	base.Wasm_trap_unreachable()
	for {
	}
cI:
	m.StepsLeft = b - 1
	yx = Fn6671(m, d, eP)
	a = m.M
	b = m.StepsLeft
	yy = m.G1
	if yy == 1 {
		k = d
		l = c
		n = a6
		o = a7
		p = aN
		q = eP
		r = f
		s = a9
		t = e
		u = U
		v = aM
		w = az
		x = h
		y = j
		z = 20
		goto a
	}
	h7 = yx
	goto cJ
cK:
	*(*int32)(unsafe.Add(a, uint32(a7))) = h7
	mH = a6 + 2
	mI = a7 + 4
	eQ = aN + 1
	mJ = base.B2i32(U == eQ)
	if U == eQ {
		aw = d
		ai = c
		f9 = mH
		ga = mI
		gb = eQ
		bk = mJ
		bl = g
		aT = f
		bm = a9
		bn = e
		aU = U
		aV = aM
		bo = az
		bp = h
		bq = j
		goto y
	}
	a6 = mH
	a7 = mI
	aN = eQ
	ml = mJ
	mm = a9
	goto cz
cM:
	yB = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	eR = e + 16
	eS = (yB ^ -1) & 1
	cU = e + 20
	bb = e + 28
	goto cN
cO:
	h8 = 0
	yD = m.G1
	if yD == 2 {
		goto id
	}
	h9 = bb
	ia = h8
	I = c
	ib = cU
	ic = eS
	mO = h8
ie:
	yO = m.G1
	if yO == 2 {
		goto ig
	}
	mP = h8
ih:
	yV = m.G1
	if yV == 0 {
		goto ii
	}
	bK = h9
	id = ib
	ie = mO
ij:
	yY = m.G1
	mT = 0
	if base.B2i32(yY == mT)|base.B2i32(mP == mT) != 0 {
		goto ik
	}
	eU = ia
il:
	y1 = m.G1
	if y1 == 0 {
		goto im
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	zv = m.G1
	if zv == 1 {
		k = d
		l = c
		n = eR
		o = eS
		p = cR
		q = cU
		r = f
		s = cS
		t = e
		u = cT
		v = bb
		w = bI
		x = h
		y = j
		z = 21
		goto a
	}
	cY = m2
	goto cP
id:
	yE = m.G2
	yF = m.G2
	yG = *(*int32)(unsafe.Add(a, uint32(yF)))
	*(*int32)(unsafe.Add(a, uint32(yE))) = yG - 24
	yH = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(yH)))
	yI = *(*int32)(unsafe.Add(a, uint32(bJ)))
	yJ = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	yK = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	yL = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	yM = *(*int32)(unsafe.Add(a, uint32(bJ)+16))
	yN = *(*int32)(unsafe.Add(a, uint32(bJ)+20))
	h9 = yJ
	ia = yN
	I = yI
	ib = yK
	ic = yL
	mO = yM
	goto ie
in:
	zm = m.G2
	zn = *(*int32)(unsafe.Add(a, uint32(zm)))
	*(*int32)(unsafe.Add(a, uint32(zn))) = 0
	zo = m.G2
	zp = m.G2
	zq = *(*int32)(unsafe.Add(a, uint32(zp)))
	*(*int32)(unsafe.Add(a, uint32(zo))) = zq + 4
	zr = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(zr)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = I
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = bK
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = id
	*(*int32)(unsafe.Add(a, uint32(bM)+12)) = ic
	*(*int32)(unsafe.Add(a, uint32(bM)+16)) = ie
	*(*int32)(unsafe.Add(a, uint32(bM)+20)) = ia
	zs = m.G2
	zt = m.G2
	zu = *(*int32)(unsafe.Add(a, uint32(zt)))
	*(*int32)(unsafe.Add(a, uint32(zs))) = zu + 24
	m2 = 0
	goto ah
ig:
	yP = m.G2
	yQ = m.G2
	yR = *(*int32)(unsafe.Add(a, uint32(yQ)))
	*(*int32)(unsafe.Add(a, uint32(yP))) = yR - 4
	yS = m.G2
	yT = *(*int32)(unsafe.Add(a, uint32(yS)))
	yU = *(*int32)(unsafe.Add(a, uint32(yT)))
	mP = yU
	goto ih
ii:
	yW = *(*int32)(unsafe.Add(a, uint32(I+16)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = yW
	mQ = I + 28
	eT = *(*int32)(unsafe.Add(a, uint32(mQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT
	yX = *(*int32)(unsafe.Add(a, uint32(I+12)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = yX
	mR = 1
	if eT != 0 {
		goto io
	}
	mS = mR
ip:
	bK = eT
	id = mS
	ie = mQ
	goto ij
io:
	mS = eT << (uint(mR) % 32)
	goto ip
ik:
	m.StepsLeft = b - 1
	yZ = Fn4531(m, id, 4)
	a = m.M
	b = m.StepsLeft
	y0 = m.G1
	if y0 == 1 {
		goto in
	}
	eU = yZ
	goto il
im:
	y2 = *(*int32)(unsafe.Add(a, uint32(I)))
	mU = y2 & 8192
	if mU != 0 {
		goto iq
	}
	mV = I + 36
	y5 = *(*int32)(unsafe.Add(a, uint32(ie)))
	ig = mV
	ih = mV + y5<<2
ir:
	if bK <= 0 {
		goto ai
	}
	mW = 0
	if bK != 1 {
		goto is
	}
	il = mW
it:
	mY = eU + il<<3
	mZ = il << 2
	za = *(*int32)(unsafe.Add(a, uint32(ig+mZ)))
	*(*int32)(unsafe.Add(a, uint32(mY))) = za
	zb = *(*int32)(unsafe.Add(a, uint32(mZ+ih)))
	*(*int32)(unsafe.Add(a, uint32(mY+4))) = zb
ai:
	if ic == 0 {
		goto aj
	}
	if mU != 0 {
		goto iu
	}
iv:
	cW = *(*int32)(unsafe.Add(a, uint32(I+24)))
	if cW == 0 {
		goto aj
	}
	zg = m.G0
	im = zg - 16
	m.G0 = im
	if cW == 0 {
		goto E
	}
	zh = *(*int32)(unsafe.Add(a, _consts[48]))
	if zh != 0 {
		goto iw
	}
	m.StepsLeft = b - 1
	Fn9843(m, cW)
	a = m.M
	b = m.StepsLeft
E:
	m.G0 = im + 16
	*(*int64)(unsafe.Add(a, uint32(I+20))) = 0
aj:
	m2 = eU
	goto ah
iq:
	y3 = *(*int32)(unsafe.Add(a, uint32(I+44)))
	y4 = *(*int32)(unsafe.Add(a, uint32(I+48)))
	ig = y3
	ih = y4
	goto ir
is:
	eV = ih
	bL = eU
	eW = ig
	mX = mW
ix:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y6 = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = y6
	ii = 4
	y7 = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(bL+ii))) = y7
	ij = 8
	y8 = *(*int32)(unsafe.Add(a, uint32(eW+ii)))
	*(*int32)(unsafe.Add(a, uint32(bL+ij))) = y8
	y9 = *(*int32)(unsafe.Add(a, uint32(eV+ii)))
	*(*int32)(unsafe.Add(a, uint32(bL+12))) = y9
	ik = mX + 2
	if bK&2147483646 != ik {
		eV = eV + ij
		bL = bL + 16
		eW = eW + ij
		mX = ik
		goto ix
	}
	if bK&1 == 0 {
		goto ai
	}
	il = ik
	goto it
iu:
	cV = I + 36
	if cV != 0 {
		goto iy
	}
iz:
	py = 0
	*(*int64)(unsafe.Add(a, uint32(I+44))) = py
	*(*int64)(unsafe.Add(a, uint32(cV))) = py
	zf = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = zf & -8193
	goto iv
iy:
	zc = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 0 < zc {
		goto iA
	}
iB:
	px = 0
	*(*int64)(unsafe.Add(a, uint32(cV)+8)) = px
	*(*int64)(unsafe.Add(a, uint32(cV))) = px
	goto iz
iA:
	zd = *(*int32)(unsafe.Add(a, uint32(I+44)))
	m.StepsLeft = b - 1
	Fn9843(m, zd)
	a = m.M
	b = m.StepsLeft
	ze = *(*int32)(unsafe.Add(a, uint32(I+48)))
	m.StepsLeft = b - 1
	Fn9843(m, ze)
	a = m.M
	b = m.StepsLeft
	goto iB
iw:
	m0 = *(*int32)(unsafe.Add(a, _consts[49]))
	if m0 == 0 {
		goto iC
	}
	cX = m0
iD:
	if cX == 0 {
		eX = cX
		goto m
	}
	zj = *(*int32)(unsafe.Add(a, _consts[50]))
	if zj != 0 {
		eX = cX
		goto m
	}
	zk = *(*int32)(unsafe.Add(a, uint32(cX+328)))
	m.StepsLeft = b - 1
	Fn4532(m, zk, cW)
	a = m.M
	b = m.StepsLeft
	goto E
m:
	m.StepsLeft = b - 1
	zl = Fn4442(m, eX)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4532(m, zl, cW)
	a = m.M
	b = m.StepsLeft
	goto E
iC:
	in = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(im)+12)) = in
	io = 0
	if in == io {
		eX = io
		goto m
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(in+28)))
	if m1 == 0 {
		eX = io
		goto m
	}
	zi = *(*int32)(unsafe.Add(a, uint32(m1+12)))
	cX = zi
	goto iD
cQ:
	zx = *(*int32)(unsafe.Add(a, uint32(e)+28))
	eY = zx
	goto cR
cS:
	m.StepsLeft = b - 1
	zz = Fn6671(m, d, eY)
	a = m.M
	b = m.StepsLeft
	zA = m.G1
	if zA == 1 {
		k = d
		l = c
		n = cY
		o = eY
		p = cR
		q = cU
		r = f
		s = cS
		t = e
		u = cT
		v = bb
		w = bI
		x = h
		y = j
		z = 22
		goto a
	}
	eZ = zz
	goto cT
cU:
	zC = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cZ = zC
	goto cV
cW:
	m.StepsLeft = b - 1
	zE = Fn6671(m, d, cZ)
	a = m.M
	b = m.StepsLeft
	zF = m.G1
	if zF == 1 {
		k = d
		l = c
		n = cY
		o = eZ
		p = cR
		q = cZ
		r = f
		s = cS
		t = e
		u = cT
		v = bb
		w = bI
		x = h
		y = j
		z = 23
		goto a
	}
	e0 = zE
	goto cX
cY:
	bN = f * 56
	zH = *(*int32)(unsafe.Add(a, uint32(d)))
	zI = *(*int32)(unsafe.Add(a, uint32(zH)))
	ip = bN + zI
	*(*int32)(unsafe.Add(a, uint32(ip+24))) = eZ
	*(*int32)(unsafe.Add(a, uint32(ip))) = 7
	zJ = *(*int32)(unsafe.Add(a, uint32(d)))
	zK = *(*int32)(unsafe.Add(a, uint32(zJ)))
	*(*int32)(unsafe.Add(a, uint32(bN+zK+28))) = e0
	zL = *(*int32)(unsafe.Add(a, uint32(d)))
	zM = *(*int32)(unsafe.Add(a, uint32(zL)))
	zN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(bN+zM+32))) = zN
	zO = *(*int32)(unsafe.Add(a, uint32(d)))
	zP = *(*int32)(unsafe.Add(a, uint32(zO)))
	*(*int32)(unsafe.Add(a, uint32(bN+zP+36))) = cY
	if c == 0 {
		goto ak
	}
	if c&3 != 0 {
		goto ak
	}
	c0 = c + 4
n:
	e1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if e1 == 0 {
		goto iE
	}
	zQ = int32(*(*uint16)(unsafe.Add(a, uint32(e1))))
	if zQ&8220 != 0 {
		goto iF
	}
	m5 = e1
iG:
	ir = m5
iH:
	zS = *(*int32)(unsafe.Add(a, uint32(d)))
	zT = *(*int32)(unsafe.Add(a, uint32(zS)))
	m6 = bN + zT + 40
	*(*int32)(unsafe.Add(a, uint32(m6))) = ir
	H = d
	i = c
	V = ir
	W = m6
	X = bN
	Y = cZ
	Z = g
	P = f
	aa = e0
	T = e
	ab = ip
	ac = bb
	ad = bI
	ae = h
	af = j
	goto b
ak:
	switch c {
	case 0:
		c0 = 18723844
		goto n
	default:
	case 2:
		goto iI
	case 6:
		goto iJ
	}
	if c&1 != 0 {
		goto iK
	}
	m3 = 18725340
iL:
	c0 = m3
	goto n
iJ:
	c0 = 18723840
	goto n
iI:
	c0 = 18723836
	goto n
iK:
	m3 = 18723772
	goto iL
iE:
	ir = 0
	goto iH
iF:
	m4 = e1
iM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iq = *(*int32)(unsafe.Add(a, uint32(m4+20)))
	zR = int32(*(*uint16)(unsafe.Add(a, uint32(iq))))
	if zR&8220 != 0 {
		m4 = iq
		goto iM
	}
	m5 = iq
	goto iG
c0:
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	if m8 != 0 {
		aA = d
		ah = c
		aE = is
		b4 = m8
		aQ = it
		ao = e2
		J = g
		aR = f
		R = e3
		C = e
		S = c1
		K = c2
		L = bO
		N = h
		O = j
		goto e
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	na = m9 + 24
	zV = *(*int32)(unsafe.Add(a, uint32(na)))
	aO = na
	e4 = zV
	Q = m9
	goto c1
c2:
	m.StepsLeft = b - 1
	zX = Fn6671(m, d, e4)
	a = m.M
	b = m.StepsLeft
	zY = m.G1
	if zY == 1 {
		k = d
		l = c
		n = aO
		o = e4
		p = Q
		q = e2
		r = f
		s = e3
		t = e
		u = c1
		v = c2
		w = bO
		x = h
		y = j
		z = 24
		goto a
	}
	bc = zX
	goto c3
c4:
	nb = Q + 80
	z0 = *(*int32)(unsafe.Add(a, uint32(nb)))
	e5 = z0
	bd = nb
	goto c5
c6:
	m.StepsLeft = b - 1
	z2 = Fn6671(m, d, e5)
	a = m.M
	b = m.StepsLeft
	z3 = m.G1
	if z3 == 1 {
		k = d
		l = c
		n = aO
		o = bc
		p = Q
		q = e5
		r = f
		s = bd
		t = e
		u = c1
		v = c2
		w = bO
		x = h
		y = j
		z = 25
		goto a
	}
	be = z2
	goto c7
c8:
	nc = Q + 120
	z5 = *(*int32)(unsafe.Add(a, uint32(nc)))
	e6 = z5
	bf = nc
	goto c9
da:
	m.StepsLeft = b - 1
	z7 = Fn6671(m, d, e6)
	a = m.M
	b = m.StepsLeft
	z8 = m.G1
	if z8 == 1 {
		k = d
		l = c
		n = aO
		o = bc
		p = Q
		q = e6
		r = f
		s = bd
		t = e
		u = be
		v = bf
		w = bO
		x = h
		y = j
		z = 26
		goto a
	}
	bP = z7
	goto db
dc:
	nd = Q + 108
	Aa = *(*int32)(unsafe.Add(a, uint32(nd)))
	e7 = Aa
	bQ = nd
	goto dd
de:
	m.StepsLeft = b - 1
	Ac = Fn6671(m, d, e7)
	a = m.M
	b = m.StepsLeft
	Ad = m.G1
	if Ad == 1 {
		k = d
		l = c
		n = aO
		o = bc
		p = Q
		q = bP
		r = f
		s = bd
		t = e
		u = be
		v = bf
		w = e7
		x = h
		y = bQ
		z = 27
		goto a
	}
	c3 = Ac
	goto df
dg:
	Af = *(*int32)(unsafe.Add(a, uint32(Q+128)))
	e8 = Af
	goto dh
di:
	m.StepsLeft = b - 1
	Ah = Fn6671(m, d, e8)
	a = m.M
	b = m.StepsLeft
	Ai = m.G1
	if Ai == 1 {
		k = d
		l = c
		n = aO
		o = bc
		p = Q
		q = bP
		r = f
		s = bd
		t = e
		u = be
		v = bf
		w = e8
		x = c3
		y = bQ
		z = 28
		goto a
	}
	e9 = Ah
	goto dj
dk:
	bR = 2
	*(*int32)(unsafe.Add(a, uint32(bf))) = bR
	*(*int32)(unsafe.Add(a, uint32(bd))) = bR
	*(*int32)(unsafe.Add(a, uint32(aO))) = bR
	*(*int32)(unsafe.Add(a, uint32(Q))) = bR
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bR
	*(*int32)(unsafe.Add(a, uint32(Q+144))) = bR
	*(*int64)(unsafe.Add(a, uint32(Q+124))) = 8589934594
	ne = 0
	*(*int32)(unsafe.Add(a, uint32(Q - -64))) = ne
	aP = f * 56
	Ak = *(*int32)(unsafe.Add(a, uint32(d)))
	Al = *(*int32)(unsafe.Add(a, uint32(Ak)))
	iu = aP + Al
	*(*int32)(unsafe.Add(a, uint32(iu))) = 8
	*(*int32)(unsafe.Add(a, uint32(iu+24))) = Q
	if c == ne {
		goto al
	}
	if c&3 != 0 {
		goto al
	}
	c4 = c + 4
o:
	fa = *(*int32)(unsafe.Add(a, uint32(c4)))
	if fa == 0 {
		goto iN
	}
	Am = int32(*(*uint16)(unsafe.Add(a, uint32(fa))))
	if Am&8220 != 0 {
		goto iO
	}
	nh = fa
iP:
	iw = nh
iQ:
	Ao = *(*int32)(unsafe.Add(a, uint32(d)))
	Ap = *(*int32)(unsafe.Add(a, uint32(Ao)))
	*(*int32)(unsafe.Add(a, uint32(Ap+aP+28))) = iw
	Aq = *(*int32)(unsafe.Add(a, uint32(d)))
	Ar = *(*int32)(unsafe.Add(a, uint32(Aq)))
	*(*int32)(unsafe.Add(a, uint32(Ar+aP+32))) = bc
	As = *(*int32)(unsafe.Add(a, uint32(d)))
	At = *(*int32)(unsafe.Add(a, uint32(As)))
	*(*int32)(unsafe.Add(a, uint32(aP+At+36))) = be
	Au = *(*int32)(unsafe.Add(a, uint32(d)))
	Av = *(*int32)(unsafe.Add(a, uint32(Au)))
	*(*int32)(unsafe.Add(a, uint32(aP+Av+40))) = bP
	Aw = *(*int32)(unsafe.Add(a, uint32(d)))
	Ax = *(*int32)(unsafe.Add(a, uint32(Aw)))
	*(*int32)(unsafe.Add(a, uint32(aP+Ax+44))) = c3
	Ay = *(*int32)(unsafe.Add(a, uint32(d)))
	Az = *(*int32)(unsafe.Add(a, uint32(Ay)))
	ni = aP + Az + 48
	*(*int32)(unsafe.Add(a, uint32(ni))) = e9
	H = d
	i = c
	V = aP
	W = ni
	X = iw
	Y = bP
	Z = g
	P = f
	aa = iu
	T = e
	ab = be
	ac = bf
	ad = e9
	ae = c3
	af = bQ
	goto b
al:
	switch c {
	case 0:
		c4 = 18723844
		goto o
	default:
	case 2:
		goto iR
	case 6:
		goto iS
	}
	if c&1 != 0 {
		goto iT
	}
	nf = 18725340
iU:
	c4 = nf
	goto o
iS:
	c4 = 18723840
	goto o
iR:
	c4 = 18723836
	goto o
iT:
	nf = 18723772
	goto iU
iN:
	iw = 0
	goto iQ
iO:
	ng = fa
iV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iv = *(*int32)(unsafe.Add(a, uint32(ng+20)))
	An = int32(*(*uint16)(unsafe.Add(a, uint32(iv))))
	if An&8220 != 0 {
		ng = iv
		goto iV
	}
	nh = iv
	goto iP
dm:
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	AB = base.B2i32(nk != 1)
	if nk != 1 {
		aA = d
		ah = c
		aE = AB
		b4 = fb
		aQ = ix
		ao = iy
		J = g
		aR = f
		R = c5
		C = e
		S = c6
		K = c7
		L = c8
		N = c9
		O = da
		goto e
	}
	fc = f * 56
	AC = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fc+AC))) = 9
	nl = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if c == 0 {
		goto am
	}
	if c&3 != 0 {
		goto am
	}
	db = c + 4
p:
	fd = *(*int32)(unsafe.Add(a, uint32(db)))
	if fd == 0 {
		goto iW
	}
	AD = int32(*(*uint16)(unsafe.Add(a, uint32(fd))))
	if AD&8220 != 0 {
		goto iX
	}
	no = fd
iY:
	np = no
iZ:
	AF = *(*int32)(unsafe.Add(a, uint32(d)))
	AG = *(*int32)(unsafe.Add(a, uint32(AF)))
	nq = fc + AG + 40
	*(*int32)(unsafe.Add(a, uint32(nq))) = np
	AH = *(*int32)(unsafe.Add(a, uint32(d)))
	AI = *(*int32)(unsafe.Add(a, uint32(AH)))
	nr = fc + AI + 24
	*(*int32)(unsafe.Add(a, uint32(nr))) = nl
	iA = nl
	iB = nr
	bS = fc
	fe = nq
	goto dn
am:
	switch c {
	case 0:
		db = 18723844
		goto p
	default:
	case 2:
		goto i0
	case 6:
		goto i1
	}
	if c&1 != 0 {
		goto i2
	}
	nm = 18725340
i3:
	db = nm
	goto p
i1:
	db = 18723840
	goto p
i0:
	db = 18723836
	goto p
i2:
	nm = 18723772
	goto i3
iW:
	np = 0
	goto iZ
iX:
	nn = fd
i4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iz = *(*int32)(unsafe.Add(a, uint32(nn+20)))
	AE = int32(*(*uint16)(unsafe.Add(a, uint32(iz))))
	if AE&8220 != 0 {
		nn = iz
		goto i4
	}
	no = iz
	goto iY
do:
	iC = 0
	AK = m.G1
	if AK == 2 {
		goto i5
	}
	dc = c
	nt = iC
i6:
	AR = m.G1
	if AR == 2 {
		goto i7
	}
	nu = iC
i8:
	AY = m.G1
	if AY == 0 {
		goto i9
	}
	nw = iC
	ff = nt
ja:
	AZ = m.G1
	if AZ == 0 {
		goto jb
	}
	fg = dc
jc:
	A3 = m.G1
	nz = 0
	if base.B2i32(A3 == nz)|base.B2i32(nu == nz) != 0 {
		goto jd
	}
je:
	A5 = m.G1
	if A5 == 0 {
		goto jf
	}
	nB = fg
jg:
	A6 = m.G1
	if A6 == 0 {
		goto jh
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	Bh = m.G1
	if Bh == 1 {
		k = d
		l = c
		n = iA
		o = iB
		p = bS
		q = fe
		r = f
		s = c5
		t = e
		u = c6
		v = c7
		w = c8
		x = c9
		y = da
		z = 29
		goto a
	}
	fh = nD
	goto dp
i5:
	AL = m.G2
	AM = m.G2
	AN = *(*int32)(unsafe.Add(a, uint32(AM)))
	*(*int32)(unsafe.Add(a, uint32(AL))) = AN - 8
	AO = m.G2
	ns = *(*int32)(unsafe.Add(a, uint32(AO)))
	AP = *(*int32)(unsafe.Add(a, uint32(ns)))
	AQ = *(*int32)(unsafe.Add(a, uint32(ns)+4))
	dc = AP
	nt = AQ
	goto i6
ji:
	A8 = m.G2
	A9 = *(*int32)(unsafe.Add(a, uint32(A8)))
	*(*int32)(unsafe.Add(a, uint32(A9))) = nA
	Ba = m.G2
	Bb = m.G2
	Bc = *(*int32)(unsafe.Add(a, uint32(Bb)))
	*(*int32)(unsafe.Add(a, uint32(Ba))) = Bc + 4
	Bd = m.G2
	nC = *(*int32)(unsafe.Add(a, uint32(Bd)))
	*(*int32)(unsafe.Add(a, uint32(nC))) = fg
	*(*int32)(unsafe.Add(a, uint32(nC)+4)) = ff
	Be = m.G2
	Bf = m.G2
	Bg = *(*int32)(unsafe.Add(a, uint32(Bf)))
	*(*int32)(unsafe.Add(a, uint32(Be))) = Bg + 8
	nD = 0
	goto an
i7:
	AS = m.G2
	AT = m.G2
	AU = *(*int32)(unsafe.Add(a, uint32(AT)))
	*(*int32)(unsafe.Add(a, uint32(AS))) = AU - 4
	AV = m.G2
	AW = *(*int32)(unsafe.Add(a, uint32(AV)))
	AX = *(*int32)(unsafe.Add(a, uint32(AW)))
	nu = AX
	goto i8
i9:
	nv = *(*int32)(unsafe.Add(a, uint32(dc)))
	nw = base.B2i32(nv&131072 == 0)
	ff = nv
	goto ja
jb:
	if nw != 0 {
		goto ao
	}
	iD = *(*int32)(unsafe.Add(a, uint32(dc+12)))
	if iD == 0 {
		goto ao
	}
	nx = iD + 16
	A0 = int32(*(*uint8)(unsafe.Add(a, uint32(iD)+1)))
	if A0&32 != 0 {
		goto jj
	}
	ny = nx
jk:
	if ny != 0 {
		nB = dc
		goto jg
	}
ao:
	A2 = *(*int32)(unsafe.Add(a, _consts[52]))
	fg = A2
	goto jc
jj:
	A1 = *(*int32)(unsafe.Add(a, uint32(nx)))
	ny = A1
	goto jk
jd:
	nA = 0
	m.StepsLeft = b - 1
	Fn3987(m, fg, 16832379, nA)
	a = m.M
	b = m.StepsLeft
	A4 = m.G1
	if A4 == 1 {
		goto ji
	}
	goto je
jf:
	base.Wasm_trap_unreachable()
	for {
	}
jh:
	A7 = *(*int32)(unsafe.Add(a, uint32(nB+72)))
	nD = A7&7 | (int32(uint32(ff)>>13)&32 | int32(uint32(ff)>>12)&16)
	goto an
dq:
	Bj = *(*int32)(unsafe.Add(a, uint32(d)))
	Bk = *(*int32)(unsafe.Add(a, uint32(Bj)))
	*(*int32)(unsafe.Add(a, uint32(bS+Bk+28))) = fh
	Bl = *(*int32)(unsafe.Add(a, uint32(d)))
	Bm = *(*int32)(unsafe.Add(a, uint32(Bl)))
	nE = c + 404
	Hv = *(*int64)(unsafe.Add(a, uint32(nE)))
	*(*int64)(unsafe.Add(a, uint32(bS+Bm+32))) = Hv
	H = d
	i = c
	V = fh
	W = nE
	X = bS
	Y = fe
	Z = g
	P = f
	aa = c5
	T = e
	ab = c6
	ac = c7
	ad = c8
	ae = c9
	af = da
	goto b
ds:
	nG = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	Bo = base.B2i32(nG != 1)
	if nG != 1 {
		aA = d
		ah = c
		aE = dd
		b4 = Bo
		aQ = de
		ao = bT
		J = g
		aR = f
		R = bU
		C = e
		S = bV
		K = bW
		L = bX
		N = bY
		O = bZ
		goto e
	}
	if c == 0 {
		goto F
	}
	if c&3 != 0 {
		goto F
	}
	Bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if Bp&31 != 12 {
		goto F
	}
	Bq = *(*int32)(unsafe.Add(a, uint32(c+16)))
	iE = Bq & -2
jl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if iE == 18089816 {
		iF = 1
		goto jm
	}
	nH = *(*int32)(unsafe.Add(a, uint32(iE+52)))
	if nH != 0 {
		iE = nH
		goto jl
	}
F:
	iF = 0
jm:
	Br = base.B2i32(iF == 0)
	if iF == 0 {
		aA = d
		ah = c
		aE = dd
		b4 = Br
		aQ = de
		ao = bT
		J = g
		aR = f
		R = bU
		C = e
		S = bV
		K = bW
		L = bX
		N = bY
		O = bZ
		goto e
	}
	fi = e + 28
	goto dt
du:
	fj = 0
	Bt = m.G1
	if Bt == 2 {
		goto jn
	}
	bg = fi
	at = c
	nI = fj
	dg = fj
	dh = fj
jo:
	BD = m.G1
	if BD == 2 {
		goto jp
	}
	di = fj
jq:
	BK = m.G1
	if BK != 0 {
		goto jr
	}
	b0 = base.B2i32(at == 0)
js:
	BL = m.G1
	if BL == 0 {
		goto jt
	}
	b1 = b0
	iG = dg
	b2 = dh
ju:
	BN = m.G1
	if BN == 0 {
		goto jv
	}
	iI = iG
jw:
	BO = m.G1
	nL = 0
	if base.B2i32(BO == nL)|base.B2i32(di == nL) != 0 {
		goto jx
	}
jy:
	BQ = m.G1
	if BQ == 0 {
		goto jz
	}
	nM = iI
jA:
	BR = m.G1
	if BR == 0 {
		goto jB
	}
	fm = bg
	dj = at
	dk = nM
jC:
	BT = m.G1
	if base.B2i32(BT == 0)|base.B2i32(di == 1) != 0 {
		goto jD
	}
	dl = fm
jE:
	BW = m.G1
	if BW == 0 {
		goto jF
	}
	dm = dl
	b3 = dj
	dn = b1
	do = dk
	dp = b2
G:
	BX = m.G1
	if base.B2i32(BX == 0)|base.B2i32(di == 2) != 0 {
		goto jG
	}
jH:
	BZ = m.G1
	if BZ == 0 {
		goto jI
	}
	nR = dm
	iL = b3
	nS = dn
	nT = do
	nU = dp
jJ:
	B0 = m.G1
	if base.B2i32(B0 == 0)|base.B2i32(di == 3) != 0 {
		goto jK
	}
jL:
	Cv = m.G1
	if Cv == 0 {
		goto jM
	}
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	CF = m.G1
	if CF == 1 {
		k = d
		l = c
		n = dd
		o = fi
		p = de
		q = bT
		r = f
		s = bU
		t = e
		u = bV
		v = bW
		w = bX
		x = bY
		y = bZ
		z = 30
		goto a
	}
	fu = n1
	goto dv
jn:
	Bu = m.G2
	Bv = m.G2
	Bw = *(*int32)(unsafe.Add(a, uint32(Bv)))
	*(*int32)(unsafe.Add(a, uint32(Bu))) = Bw - 20
	Bx = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(Bx)))
	By = *(*int32)(unsafe.Add(a, uint32(df)))
	Bz = *(*int32)(unsafe.Add(a, uint32(df)+8))
	BA = *(*int32)(unsafe.Add(a, uint32(df)+12))
	BB = *(*int32)(unsafe.Add(a, uint32(df)+16))
	BC = *(*int32)(unsafe.Add(a, uint32(df)+4))
	bg = BC
	at = By
	nI = BA
	dg = Bz
	dh = BB
	goto jo
q:
	Cw = m.G2
	Cx = *(*int32)(unsafe.Add(a, uint32(Cw)))
	*(*int32)(unsafe.Add(a, uint32(Cx))) = ft
	Cy = m.G2
	Cz = m.G2
	CA = *(*int32)(unsafe.Add(a, uint32(Cz)))
	*(*int32)(unsafe.Add(a, uint32(Cy))) = CA + 4
	CB = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(CB)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = fp
	*(*int32)(unsafe.Add(a, uint32(dq)+4)) = fo
	*(*int32)(unsafe.Add(a, uint32(dq)+8)) = fr
	*(*int32)(unsafe.Add(a, uint32(dq)+12)) = fq
	*(*int32)(unsafe.Add(a, uint32(dq)+16)) = fs
	CC = m.G2
	CD = m.G2
	CE = *(*int32)(unsafe.Add(a, uint32(CD)))
	*(*int32)(unsafe.Add(a, uint32(CC))) = CE + 20
	n1 = 0
	goto ap
jp:
	BE = m.G2
	BF = m.G2
	BG = *(*int32)(unsafe.Add(a, uint32(BF)))
	*(*int32)(unsafe.Add(a, uint32(BE))) = BG - 4
	BH = m.G2
	BI = *(*int32)(unsafe.Add(a, uint32(BH)))
	BJ = *(*int32)(unsafe.Add(a, uint32(BI)))
	di = BJ
	goto jq
jr:
	b0 = nI
	goto js
jt:
	if b0 != 0 {
		dm = bg
		b3 = at
		dn = b0
		do = dg
		dp = dh
		goto G
	}
	if at&3 != 0 {
		dm = bg
		b3 = at
		dn = b0
		do = dg
		dp = dh
		goto G
	}
	BM = *(*int32)(unsafe.Add(a, uint32(at)))
	if BM&31 != 12 {
		dm = bg
		b3 = at
		dn = b0
		do = dg
		dp = dh
		goto G
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(at+16)))
	nK = nJ & -2
	b1 = nK
	iG = nK
	b2 = nJ
	goto ju
jv:
	fk = iG
jN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fk == 18089816 {
		nM = fk
		goto jA
	}
	iH = *(*int32)(unsafe.Add(a, uint32(fk+52)))
	if iH != 0 {
		fk = iH
		goto jN
	}
	iI = iH
	goto jw
jx:
	m.StepsLeft = b - 1
	Fn4013(m, b1, 18089816)
	a = m.M
	b = m.StepsLeft
	BP = m.G1
	if BP == 1 {
		fo = bg
		fp = at
		fq = b1
		fr = iI
		fs = b2
		ft = 0
		goto q
	}
	goto jy
jz:
	base.Wasm_trap_unreachable()
	for {
	}
jB:
	nN = at + 20
	if b2&1 == 0 {
		goto jO
	}
	iJ = nN
jP:
	fl = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = fl
	nO = 1
	if fl <= nO {
		goto jQ
	}
	nP = fl
jR:
	fm = nP
	dj = fl
	dk = iJ
	goto jC
jO:
	BS = *(*int32)(unsafe.Add(a, uint32(nN)))
	iJ = BS
	goto jP
jQ:
	nP = nO
	goto jR
jD:
	m.StepsLeft = b - 1
	BU = Fn4531(m, fm, 12)
	a = m.M
	b = m.StepsLeft
	nQ = 1
	BV = m.G1
	if BV == nQ {
		fo = fm
		fp = dj
		fq = b1
		fr = dk
		fs = b2
		ft = nQ
		goto q
	}
	dl = BU
	goto jE
jF:
	pz = base.I64_extend_i32_u(dj) * 12
	if base.I32_wrap_i64(int64(uint64(pz)>>32)) != 0 {
		nR = dl
		iL = dj
		nS = b1
		nT = dk
		nU = b2
		goto jJ
	}
	iK = base.I32_wrap_i64(pz)
	if iK == 0 {
		goto aq
	}
	if iK == 0 {
		goto aq
	}
	base.MemoryCopy(m, dl, dk+12, iK)
aq:
	n1 = dl
	goto ap
jG:
	m.StepsLeft = b - 1
	Fn4014(m, b3, 16890363)
	a = m.M
	b = m.StepsLeft
	BY = m.G1
	if BY == 1 {
		fo = dm
		fp = b3
		fq = dn
		fr = do
		fs = dp
		ft = 2
		goto q
	}
	goto jH
jI:
	base.Wasm_trap_unreachable()
	for {
	}
jK:
	nV = 0
	B1 = m.G1
	if B1 == 2 {
		goto jS
	}
	iM = 12
	nX = nV
jT:
	B8 = m.G1
	if B8 == 2 {
		goto jU
	}
	nY = nV
jV:
	Cf = m.G1
	if Cf == 0 {
		goto jW
	}
	iN = iM
	iO = nX
jX:
	Ci = m.G1
	nZ = 0
	if base.B2i32(Ci == nZ)|base.B2i32(nY == nZ) != 0 {
		goto jY
	}
jZ:
	Ck = m.G1
	if Ck == 0 {
		goto j0
	}
j1:
	Cu = m.G1
	if Cu == 1 {
		fo = nR
		fp = iL
		fq = nS
		fr = nT
		fs = nU
		ft = 3
		goto q
	}
	goto jL
jS:
	B2 = m.G2
	B3 = m.G2
	B4 = *(*int32)(unsafe.Add(a, uint32(B3)))
	*(*int32)(unsafe.Add(a, uint32(B2))) = B4 - 8
	B5 = m.G2
	nW = *(*int32)(unsafe.Add(a, uint32(B5)))
	B6 = *(*int32)(unsafe.Add(a, uint32(nW)))
	B7 = *(*int32)(unsafe.Add(a, uint32(nW)+4))
	iM = B6
	nX = B7
	goto jT
j2:
	Cl = m.G2
	Cm = *(*int32)(unsafe.Add(a, uint32(Cl)))
	*(*int32)(unsafe.Add(a, uint32(Cm))) = 0
	Cn = m.G2
	Co = m.G2
	Cp = *(*int32)(unsafe.Add(a, uint32(Co)))
	*(*int32)(unsafe.Add(a, uint32(Cn))) = Cp + 4
	Cq = m.G2
	n0 = *(*int32)(unsafe.Add(a, uint32(Cq)))
	*(*int32)(unsafe.Add(a, uint32(n0))) = iN
	*(*int32)(unsafe.Add(a, uint32(n0)+4)) = iO
	Cr = m.G2
	Cs = m.G2
	Ct = *(*int32)(unsafe.Add(a, uint32(Cs)))
	*(*int32)(unsafe.Add(a, uint32(Cr))) = Ct + 8
	goto j1
jU:
	B9 = m.G2
	Ca = m.G2
	Cb = *(*int32)(unsafe.Add(a, uint32(Ca)))
	*(*int32)(unsafe.Add(a, uint32(B9))) = Cb - 4
	Cc = m.G2
	Cd = *(*int32)(unsafe.Add(a, uint32(Cc)))
	Ce = *(*int32)(unsafe.Add(a, uint32(Cd)))
	nY = Ce
	goto jV
jW:
	Cg = m.G0
	fn = Cg - 16
	m.G0 = fn
	*(*int32)(unsafe.Add(a, uint32(fn))) = iM
	*(*int32)(unsafe.Add(a, uint32(fn)+4)) = iL
	Ch = *(*int32)(unsafe.Add(a, _consts[20]))
	iN = Ch
	iO = fn
	goto jX
jY:
	m.StepsLeft = b - 1
	Fn3987(m, iN, 16958565, iO)
	a = m.M
	b = m.StepsLeft
	Cj = m.G1
	if Cj == 1 {
		goto j2
	}
	goto jZ
j0:
	base.Wasm_trap_unreachable()
	for {
	}
jM:
	base.Wasm_trap_unreachable()
	for {
	}
dw:
	iP = f * 56
	CH = *(*int32)(unsafe.Add(a, uint32(d)))
	CI = *(*int32)(unsafe.Add(a, uint32(CH)))
	n2 = iP + CI
	*(*int32)(unsafe.Add(a, uint32(n2+24))) = fu
	*(*int32)(unsafe.Add(a, uint32(n2))) = 1
	CJ = *(*int32)(unsafe.Add(a, uint32(d)))
	CK = *(*int32)(unsafe.Add(a, uint32(CJ)))
	n3 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(iP+CK+28))) = n3
	H = d
	i = c
	V = iP
	W = n3
	X = fu
	Y = bT
	Z = g
	P = f
	aa = bU
	T = e
	ab = bV
	ac = bW
	ad = bX
	ae = bY
	af = bZ
	goto b
dx:
	CM = int32(*(*uint8)(unsafe.Add(a, uint32(aA+4))))
	b5 = base.B2i32(CM == 1)
	goto dy
dz:
	CO = m.G1
	if base.B2i32(CO == 0)|base.B2i32(J == 31) != 0 {
		goto j3
	}
	fv = aQ
j4:
	CR = m.G1
	if CR != 0 {
		goto j5
	}
	if fv != 0 {
		bh = aA
		G = ah
		ap = fv
		au = aR
		goto dK
	}
	CS = int32(*(*uint8)(unsafe.Add(a, uint32(aA+4))))
	if CS != 0 {
		goto j6
	}
	n4 = 16865133
j7:
	n5 = n4
j8:
	fw = fv
	dr = n5
	goto dA
j3:
	m.StepsLeft = b - 1
	CP = Fn6672(m, ah)
	a = m.M
	b = m.StepsLeft
	CQ = m.G1
	if CQ == 1 {
		k = aA
		l = ah
		n = aE
		o = b5
		p = aQ
		q = ao
		r = aR
		s = R
		t = C
		u = S
		v = K
		w = L
		x = N
		y = O
		z = 31
		goto a
	}
	fv = CP
	goto j4
j5:
	n5 = aA
	goto j8
j6:
	n4 = 16779625
	goto j7
dB:
	CU = *(*int32)(unsafe.Add(a, _consts[53]))
	if ah == 0 {
		goto ar
	}
	if ah&3 != 0 {
		goto ar
	}
	ds = ah + 4
r:
	fx = *(*int32)(unsafe.Add(a, uint32(ds)))
	if fx == 0 {
		goto j9
	}
	CV = int32(*(*uint16)(unsafe.Add(a, uint32(fx))))
	if CV&8220 != 0 {
		goto ka
	}
	n8 = fx
kb:
	n9 = n8
kc:
	fy = n9
	dt = CU
	goto dC
ar:
	switch ah {
	case 0:
		ds = 18723844
		goto r
	default:
	case 2:
		goto kd
	case 6:
		goto ke
	}
	if ah&1 != 0 {
		goto kf
	}
	n6 = 18725340
kg:
	ds = n6
	goto r
ke:
	ds = 18723840
	goto r
kd:
	ds = 18723836
	goto r
kf:
	n6 = 18723772
	goto kg
j9:
	n9 = 0
	goto kc
ka:
	n7 = fx
kh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(n7+20)))
	CW = int32(*(*uint16)(unsafe.Add(a, uint32(iQ))))
	if CW&8220 != 0 {
		n7 = iQ
		goto kh
	}
	n8 = iQ
	goto kb
dD:
	fz = 0
	CY = m.G1
	if CY == 2 {
		goto ki
	}
	iR = fy
	oa = fz
	ob = fz
	oc = fz
kj:
	C7 = m.G1
	if C7 == 2 {
		goto kk
	}
	iS = fz
kl:
	De = m.G1
	if De == 0 {
		goto km
	}
	fB = iR
	fC = oa
	iU = ob
	fD = oc
kn:
	Dh = m.G1
	od = 0
	if base.B2i32(Dh == od)|base.B2i32(iS == od) != 0 {
		goto ko
	}
	fE = fB
kp:
	Dk = m.G1
	Dl = m.G1
	if Dl != 0 {
		goto kq
	}
	oe = base.B2i32(fE == 2)
kr:
	if oe != 0 {
		goto ks
	}
	of = 1
kt:
	if of != 0 {
		goto ku
	}
	oi = fC
kv:
	Dp = m.G1
	if Dp == 0 {
		goto kw
	}
	base.Wasm_trap_unreachable()
	for {
	}
as:
	Dz = m.G1
	if Dz == 1 {
		k = dr
		l = fy
		n = aE
		o = b5
		p = fw
		q = ao
		r = dt
		s = R
		t = C
		u = S
		v = K
		w = L
		x = N
		y = O
		z = 32
		goto a
	}
	fG = ol
	goto dE
ki:
	CZ = m.G2
	C0 = m.G2
	C1 = *(*int32)(unsafe.Add(a, uint32(C0)))
	*(*int32)(unsafe.Add(a, uint32(CZ))) = C1 - 16
	C2 = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(C2)))
	C3 = *(*int32)(unsafe.Add(a, uint32(fA)))
	C4 = *(*int32)(unsafe.Add(a, uint32(fA)+4))
	C5 = *(*int32)(unsafe.Add(a, uint32(fA)+12))
	C6 = *(*int32)(unsafe.Add(a, uint32(fA)+8))
	iR = C3
	oa = C6
	ob = C4
	oc = C5
	goto kj
at:
	Dq = m.G2
	Dr = *(*int32)(unsafe.Add(a, uint32(Dq)))
	*(*int32)(unsafe.Add(a, uint32(Dr))) = ok
	Ds = m.G2
	Dt = m.G2
	Du = *(*int32)(unsafe.Add(a, uint32(Dt)))
	*(*int32)(unsafe.Add(a, uint32(Ds))) = Du + 4
	Dv = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(Dv)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = oj
	*(*int32)(unsafe.Add(a, uint32(fF)+4)) = iU
	*(*int32)(unsafe.Add(a, uint32(fF)+8)) = fC
	*(*int32)(unsafe.Add(a, uint32(fF)+12)) = fD
	Dw = m.G2
	Dx = m.G2
	Dy = *(*int32)(unsafe.Add(a, uint32(Dx)))
	*(*int32)(unsafe.Add(a, uint32(Dw))) = Dy + 16
	ol = 0
	goto as
kk:
	C8 = m.G2
	C9 = m.G2
	Da = *(*int32)(unsafe.Add(a, uint32(C9)))
	*(*int32)(unsafe.Add(a, uint32(C8))) = Da - 4
	Db = m.G2
	Dc = *(*int32)(unsafe.Add(a, uint32(Db)))
	Dd = *(*int32)(unsafe.Add(a, uint32(Dc)))
	iS = Dd
	goto kl
km:
	Df = m.G0
	iT = Df - 16
	m.G0 = iT
	m.StepsLeft = b - 1
	Dg = Fn6050(m, iR)
	a = m.M
	b = m.StepsLeft
	fB = Dg
	fC = 2
	iU = iT
	fD = iT + 15
	goto kn
ko:
	m.StepsLeft = b - 1
	Di = Fn8424(m, fB, fD, 4638)
	a = m.M
	b = m.StepsLeft
	Dj = m.G1
	if Dj == 1 {
		oj = fB
		ok = 0
		goto at
	}
	fE = Di
	goto kp
kq:
	oe = fD
	goto kr
ks:
	of = Dk
	goto kt
ku:
	Dm = m.G1
	if base.B2i32(Dm == 0)|base.B2i32(iS == 1) != 0 {
		goto kx
	}
	oh = fC
ky:
	oi = oh
	goto kv
kx:
	m.StepsLeft = b - 1
	Dn = Fn7554(m, fE)
	a = m.M
	b = m.StepsLeft
	og = 1
	Do = m.G1
	if Do == og {
		oj = fE
		ok = og
		goto at
	}
	oh = Dn
	goto ky
kw:
	m.G0 = iU + 16
	ol = oi
	goto as
dF:
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = fG
	*(*int32)(unsafe.Add(a, uint32(C))) = dr
	goto dG
dH:
	m.StepsLeft = b - 1
	Fn3987(m, dt, 16798392, C)
	a = m.M
	b = m.StepsLeft
	DC = m.G1
	if DC == 1 {
		k = dr
		l = fG
		n = aE
		o = b5
		p = fw
		q = ao
		r = dt
		s = R
		t = C
		u = S
		v = K
		w = L
		x = N
		y = O
		z = 33
		goto a
	}
	goto dI
dJ:
	base.Wasm_trap_unreachable()
	for {
	}
dL:
	if G == 0 {
		goto au
	}
	if G&3 != 0 {
		goto au
	}
	du = G + 4
s:
	fH = *(*int32)(unsafe.Add(a, uint32(du)))
	if fH == 0 {
		goto kz
	}
	DF = int32(*(*uint16)(unsafe.Add(a, uint32(fH))))
	if DF&8220 != 0 {
		goto kA
	}
	oo = fH
kB:
	op = oo
kC:
	b6 = ap - 1
	av = op
	goto dM
au:
	switch G {
	case 0:
		du = 18723844
		goto s
	default:
	case 2:
		goto kD
	case 6:
		goto kE
	}
	if G&1 != 0 {
		goto kF
	}
	om = 18725340
kG:
	du = om
	goto s
kE:
	du = 18723840
	goto s
kD:
	du = 18723836
	goto s
kF:
	om = 18723772
	goto kG
kz:
	op = 0
	goto kC
kA:
	on = fH
kH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iV = *(*int32)(unsafe.Add(a, uint32(on+20)))
	DG = int32(*(*uint16)(unsafe.Add(a, uint32(iV))))
	if DG&8220 != 0 {
		on = iV
		goto kH
	}
	oo = iV
	goto kB
dN:
	switch b6 - 1 {
	case 0:
	case 1:
		f0 = bh
		oH = b6
		f1 = ao
		goto d6
	case 2:
		fU = bh
		oC = b6
		fV = ao
		goto d1
	default:
		fO = bh
		ox = b6
		fP = ao
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = -1
	DI = *(*int32)(unsafe.Add(a, _consts[54]))
	fI = C + 28
	fJ = DI
	goto dO
dP:
	DK = m.G1
	if DK == 2 {
		goto kI
	}
	fL = G
	iW = fJ
	iX = 1
	iY = fI
kJ:
	DT = m.G1
	DU = m.G1
	if DU == 2 {
		goto kK
	}
	oq = 0
kL:
	if base.B2i32(DT == 0)|base.B2i32(oq == 0) != 0 {
		goto kM
	}
	os = fL
kN:
	D3 = m.G1
	if D3 == 0 {
		goto kO
	}
	base.Wasm_trap_unreachable()
	for {
	}
av:
	Ed = m.G1
	if Ed == 1 {
		k = bh
		l = G
		n = fI
		o = av
		p = ap
		q = fJ
		r = au
		s = R
		t = C
		u = S
		v = K
		w = L
		x = N
		y = O
		z = 34
		goto a
	}
	aS = ot
	goto dQ
kI:
	DL = m.G2
	DM = m.G2
	DN = *(*int32)(unsafe.Add(a, uint32(DM)))
	*(*int32)(unsafe.Add(a, uint32(DL))) = DN - 16
	DO = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(DO)))
	DP = *(*int32)(unsafe.Add(a, uint32(fK)))
	DQ = *(*int32)(unsafe.Add(a, uint32(fK)+4))
	DR = *(*int32)(unsafe.Add(a, uint32(fK)+8))
	DS = *(*int32)(unsafe.Add(a, uint32(fK)+12))
	fL = DP
	iW = DQ
	iX = DR
	iY = DS
	goto kJ
kP:
	D4 = m.G2
	D5 = *(*int32)(unsafe.Add(a, uint32(D4)))
	*(*int32)(unsafe.Add(a, uint32(D5))) = 0
	D6 = m.G2
	D7 = m.G2
	D8 = *(*int32)(unsafe.Add(a, uint32(D7)))
	*(*int32)(unsafe.Add(a, uint32(D6))) = D8 + 4
	D9 = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(D9)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fL
	*(*int32)(unsafe.Add(a, uint32(fM)+4)) = iW
	*(*int32)(unsafe.Add(a, uint32(fM)+8)) = iX
	*(*int32)(unsafe.Add(a, uint32(fM)+12)) = iY
	Ea = m.G2
	Eb = m.G2
	Ec = *(*int32)(unsafe.Add(a, uint32(Eb)))
	*(*int32)(unsafe.Add(a, uint32(Ea))) = Ec + 16
	ot = 0
	goto av
kK:
	DV = m.G2
	DW = m.G2
	DX = *(*int32)(unsafe.Add(a, uint32(DW)))
	*(*int32)(unsafe.Add(a, uint32(DV))) = DX - 4
	DY = m.G2
	DZ = *(*int32)(unsafe.Add(a, uint32(DY)))
	D0 = *(*int32)(unsafe.Add(a, uint32(DZ)))
	oq = D0
	goto kL
kM:
	or = 1
	m.StepsLeft = b - 1
	D1 = Fn8643(m, fL, iW, iX, iY, or)
	a = m.M
	b = m.StepsLeft
	D2 = m.G1
	if D2 == or {
		goto kP
	}
	os = D1
	goto kN
kO:
	ot = os
	goto av
dR:
	Ef = base.B2i32(aS == 0)
	if aS == 0 {
		iZ = Ef
		goto aw
	}
	ou = aS & 3
	if ou != 0 {
		iZ = ou
		goto aw
	}
	ov = *(*int32)(unsafe.Add(a, uint32(aS)))
	ow = base.B2i32(ov&31 == 5)
	if ov&31 == 5 {
		aB = bh
		ca = aS
		cb = ow
		goto x
	}
	iZ = ow
aw:
	Eg = *(*int32)(unsafe.Add(a, _consts[52]))
	fN = Eg
	i0 = iZ
	goto dS
dT:
	m.StepsLeft = b - 1
	Fn3987(m, fN, 16859591, 0)
	a = m.M
	b = m.StepsLeft
	Ei = m.G1
	if Ei == 1 {
		k = fN
		l = G
		n = aS
		o = av
		p = ap
		q = i0
		r = au
		s = R
		t = C
		u = S
		v = K
		w = L
		x = N
		y = O
		z = 35
		goto a
	}
	goto dU
dV:
	base.Wasm_trap_unreachable()
	for {
	}
dX:
	El = *(*int32)(unsafe.Add(a, _consts[55]))
	fQ = El
	goto dY
dZ:
	i1 = 0
	En = m.G1
	if En == 2 {
		goto kQ
	}
	fS = G
	i2 = fQ
	i3 = i1
	i4 = i1
kR:
	Ew = m.G1
	Ex = m.G1
	if Ex == 2 {
		goto kS
	}
	oy = i1
kT:
	if base.B2i32(Ew == 0)|base.B2i32(oy == 0) != 0 {
		goto kU
	}
	oA = fS
kV:
	EG = m.G1
	if EG == 0 {
		goto kW
	}
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	EQ = m.G1
	if EQ == 1 {
		k = fO
		l = G
		n = fQ
		o = av
		p = ap
		q = fP
		r = au
		s = R
		t = C
		u = S
		v = K
		w = L
		x = N
		y = O
		z = 36
		goto a
	}
	i5 = oB
	goto d0
kQ:
	Eo = m.G2
	Ep = m.G2
	Eq = *(*int32)(unsafe.Add(a, uint32(Ep)))
	*(*int32)(unsafe.Add(a, uint32(Eo))) = Eq - 16
	Er = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(Er)))
	Es = *(*int32)(unsafe.Add(a, uint32(fR)))
	Et = *(*int32)(unsafe.Add(a, uint32(fR)+4))
	Eu = *(*int32)(unsafe.Add(a, uint32(fR)+8))
	Ev = *(*int32)(unsafe.Add(a, uint32(fR)+12))
	fS = Es
	i2 = Et
	i3 = Eu
	i4 = Ev
	goto kR
kX:
	EH = m.G2
	EI = *(*int32)(unsafe.Add(a, uint32(EH)))
	*(*int32)(unsafe.Add(a, uint32(EI))) = 0
	EJ = m.G2
	EK = m.G2
	EL = *(*int32)(unsafe.Add(a, uint32(EK)))
	*(*int32)(unsafe.Add(a, uint32(EJ))) = EL + 4
	EM = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(EM)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fS
	*(*int32)(unsafe.Add(a, uint32(fT)+4)) = i2
	*(*int32)(unsafe.Add(a, uint32(fT)+8)) = i3
	*(*int32)(unsafe.Add(a, uint32(fT)+12)) = i4
	EN = m.G2
	EO = m.G2
	EP = *(*int32)(unsafe.Add(a, uint32(EO)))
	*(*int32)(unsafe.Add(a, uint32(EN))) = EP + 16
	oB = 0
	goto ax
kS:
	Ey = m.G2
	Ez = m.G2
	EA = *(*int32)(unsafe.Add(a, uint32(Ez)))
	*(*int32)(unsafe.Add(a, uint32(Ey))) = EA - 4
	EB = m.G2
	EC = *(*int32)(unsafe.Add(a, uint32(EB)))
	ED = *(*int32)(unsafe.Add(a, uint32(EC)))
	oy = ED
	goto kT
kU:
	oz = 1
	m.StepsLeft = b - 1
	EE = Fn8643(m, fS, i2, i3, i4, oz)
	a = m.M
	b = m.StepsLeft
	EF = m.G1
	if EF == oz {
		goto kX
	}
	oA = EE
	goto kV
kW:
	oB = oA
	goto ax
d2:
	ET = *(*int32)(unsafe.Add(a, _consts[56]))
	fW = ET
	goto d3
d4:
	i6 = 0
	EV = m.G1
	if EV == 2 {
		goto kY
	}
	fY = G
	i7 = fW
	i8 = i6
	i9 = i6
kZ:
	E4 = m.G1
	E5 = m.G1
	if E5 == 2 {
		goto k0
	}
	oD = i6
k1:
	if base.B2i32(E4 == 0)|base.B2i32(oD == 0) != 0 {
		goto k2
	}
	oF = fY
k3:
	Fe = m.G1
	if Fe == 0 {
		goto k4
	}
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	Fo = m.G1
	if Fo == 1 {
		k = fU
		l = G
		n = fW
		o = av
		p = ap
		q = fV
		r = au
		s = R
		t = C
		u = S
		v = K
		w = L
		x = N
		y = O
		z = 37
		goto a
	}
	ja = oG
	goto d5
kY:
	EW = m.G2
	EX = m.G2
	EY = *(*int32)(unsafe.Add(a, uint32(EX)))
	*(*int32)(unsafe.Add(a, uint32(EW))) = EY - 16
	EZ = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(EZ)))
	E0 = *(*int32)(unsafe.Add(a, uint32(fX)))
	E1 = *(*int32)(unsafe.Add(a, uint32(fX)+4))
	E2 = *(*int32)(unsafe.Add(a, uint32(fX)+8))
	E3 = *(*int32)(unsafe.Add(a, uint32(fX)+12))
	fY = E0
	i7 = E1
	i8 = E2
	i9 = E3
	goto kZ
k5:
	Ff = m.G2
	Fg = *(*int32)(unsafe.Add(a, uint32(Ff)))
	*(*int32)(unsafe.Add(a, uint32(Fg))) = 0
	Fh = m.G2
	Fi = m.G2
	Fj = *(*int32)(unsafe.Add(a, uint32(Fi)))
	*(*int32)(unsafe.Add(a, uint32(Fh))) = Fj + 4
	Fk = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(Fk)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = fY
	*(*int32)(unsafe.Add(a, uint32(fZ)+4)) = i7
	*(*int32)(unsafe.Add(a, uint32(fZ)+8)) = i8
	*(*int32)(unsafe.Add(a, uint32(fZ)+12)) = i9
	Fl = m.G2
	Fm = m.G2
	Fn = *(*int32)(unsafe.Add(a, uint32(Fm)))
	*(*int32)(unsafe.Add(a, uint32(Fl))) = Fn + 16
	oG = 0
	goto ay
k0:
	E6 = m.G2
	E7 = m.G2
	E8 = *(*int32)(unsafe.Add(a, uint32(E7)))
	*(*int32)(unsafe.Add(a, uint32(E6))) = E8 - 4
	E9 = m.G2
	Fa = *(*int32)(unsafe.Add(a, uint32(E9)))
	Fb = *(*int32)(unsafe.Add(a, uint32(Fa)))
	oD = Fb
	goto k1
k2:
	oE = 1
	m.StepsLeft = b - 1
	Fc = Fn8643(m, fY, i7, i8, i9, oE)
	a = m.M
	b = m.StepsLeft
	Fd = m.G1
	if Fd == oE {
		goto k5
	}
	oF = Fc
	goto k3
k4:
	oG = oF
	goto ay
d7:
	f2 = oH
	goto d8
d9:
	b7 = 0
	Fs = m.G1
	if Fs == 2 {
		goto k6
	}
	jb = av
	f3 = f2
	f4 = b7
	oI = b7
	oJ = b7
	oK = b7
	oL = b7
k7:
	FE = m.G1
	if FE == 2 {
		goto k8
	}
	oM = b7
k9:
	FL = m.G1
	if FL == 0 {
		goto la
	}
	oP = jb
	dv = oJ
	dw = oK
lb:
	FO = m.G1
	if FO == 0 {
		goto lc
	}
	b8 = oP
	jc = oI
	jd = oL
ld:
	FQ = m.G1
	oQ = 0
	if base.B2i32(FQ == oQ)|base.B2i32(oM == oQ) != 0 {
		goto le
	}
	oR = dv
lf:
	FT = m.G1
	if FT == 0 {
		goto lg
	}
	oU = b8
lh:
	b9 = oU
g:
	FW = m.G1
	if FW == 0 {
		goto li
	}
	base.Wasm_trap_unreachable()
	for {
	}
az:
	F6 = m.G1
	if F6 == 1 {
		k = f0
		l = G
		n = f2
		o = av
		p = ap
		q = f1
		r = au
		s = R
		t = C
		u = S
		v = K
		w = L
		x = N
		y = O
		z = 38
		goto a
	}
	oW = oV
	goto ea
k6:
	Ft = m.G2
	Fu = m.G2
	Fv = *(*int32)(unsafe.Add(a, uint32(Fu)))
	*(*int32)(unsafe.Add(a, uint32(Ft))) = Fv - 28
	Fw = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(Fw)))
	Fx = *(*int32)(unsafe.Add(a, uint32(bi)))
	Fy = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	Fz = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	FA = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	FB = *(*int32)(unsafe.Add(a, uint32(bi)+16))
	FC = *(*int32)(unsafe.Add(a, uint32(bi)+20))
	FD = *(*int32)(unsafe.Add(a, uint32(bi)+24))
	jb = Fx
	f3 = Fy
	f4 = Fz
	oI = FD
	oJ = FA
	oK = FB
	oL = FC
	goto k7
lj:
	FX = m.G2
	FY = *(*int32)(unsafe.Add(a, uint32(FX)))
	*(*int32)(unsafe.Add(a, uint32(FY))) = 0
	FZ = m.G2
	F0 = m.G2
	F1 = *(*int32)(unsafe.Add(a, uint32(F0)))
	*(*int32)(unsafe.Add(a, uint32(FZ))) = F1 + 4
	F2 = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(F2)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = b8
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = f3
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = f4
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = dv
	*(*int32)(unsafe.Add(a, uint32(bj)+16)) = dw
	*(*int32)(unsafe.Add(a, uint32(bj)+20)) = jd
	*(*int32)(unsafe.Add(a, uint32(bj)+24)) = jc
	F3 = m.G2
	F4 = m.G2
	F5 = *(*int32)(unsafe.Add(a, uint32(F4)))
	*(*int32)(unsafe.Add(a, uint32(F3))) = F5 + 28
	oV = 0
	goto az
k8:
	FF = m.G2
	FG = m.G2
	FH = *(*int32)(unsafe.Add(a, uint32(FG)))
	*(*int32)(unsafe.Add(a, uint32(FF))) = FH - 4
	FI = m.G2
	FJ = *(*int32)(unsafe.Add(a, uint32(FI)))
	FK = *(*int32)(unsafe.Add(a, uint32(FJ)))
	oM = FK
	goto k9
la:
	FM = m.G0
	oN = FM - 16
	m.G0 = oN
	m.StepsLeft = b - 1
	oO = Fn6050(m, jb)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	FN = Fn8704(m, oO)
	a = m.M
	b = m.StepsLeft
	oP = oO
	dv = FN
	dw = oN
	goto lb
lc:
	if dv != 0 {
		FP = *(*int32)(unsafe.Add(a, _consts[57]))
		b8 = 0
		jc = dw + 12
		jd = FP
		goto ld
	}
	b9 = 0
	goto g
le:
	m.StepsLeft = b - 1
	FR = Fn7458(m, jd, dv, jc)
	a = m.M
	b = m.StepsLeft
	FS = m.G1
	if FS == 1 {
		goto lj
	}
	oR = FR
	goto lf
lg:
	if oR == 0 {
		b9 = b8
		goto g
	}
	je = *(*int32)(unsafe.Add(a, uint32(dw)+12))
	oS = *(*int32)(unsafe.Add(a, uint32(je+8)))
	if oS == 0 {
		b9 = b8
		goto g
	}
	FU = *(*int32)(unsafe.Add(a, uint32(je+12)))
	if FU == 0 {
		b9 = b8
		goto g
	}
	if f3 != 0 {
		goto lk
	}
ll:
	oT = 1
	if f4 == 0 {
		b9 = oT
		goto g
	}
	FV = *(*int32)(unsafe.Add(a, uint32(je+12)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = FV
	oU = oT
	goto lh
lk:
	*(*int32)(unsafe.Add(a, uint32(f3))) = oS
	goto ll
li:
	m.G0 = dw + 16
	oV = b9
	goto az
eb:
	F8 = *(*int32)(unsafe.Add(a, uint32(C)+28))
	f5 = F8
	goto ec
ed:
	m.StepsLeft = b - 1
	Ga = m.T0[f5].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	b = m.StepsLeft
	Gb = m.G1
	if Gb == 1 {
		k = f0
		l = G
		n = f5
		o = av
		p = ap
		q = f1
		r = au
		s = R
		t = C
		u = S
		v = K
		w = L
		x = N
		y = O
		z = 39
		goto a
	}
	oX = Ga
	goto ee
ef:
	m.StepsLeft = b - 1
	Gd = Fn6671(m, aB, ca)
	a = m.M
	b = m.StepsLeft
	Ge = m.G1
	if Ge == 1 {
		k = aB
		l = G
		n = ca
		o = av
		p = ap
		q = cb
		r = au
		s = R
		t = C
		u = S
		v = K
		w = L
		x = N
		y = O
		z = 40
		goto a
	}
	f6 = Gd
	goto eg
eh:
	f7 = au * 56
	Gg = *(*int32)(unsafe.Add(a, uint32(aB)))
	Gh = *(*int32)(unsafe.Add(a, uint32(Gg)))
	jf = f7 + Gh
	*(*int32)(unsafe.Add(a, uint32(jf+24))) = av
	*(*int32)(unsafe.Add(a, uint32(jf))) = 10
	Gi = *(*int32)(unsafe.Add(a, uint32(aB)))
	Gj = *(*int32)(unsafe.Add(a, uint32(Gi)))
	*(*int32)(unsafe.Add(a, uint32(f7+Gj+32))) = ap
	Gk = *(*int32)(unsafe.Add(a, uint32(aB)))
	Gl = *(*int32)(unsafe.Add(a, uint32(Gk)))
	oY = f7 + Gl + 28
	*(*int32)(unsafe.Add(a, uint32(oY))) = f6
	H = aB
	i = G
	V = f7
	W = oY
	X = ap
	Y = cb
	Z = J
	P = au
	aa = f6
	T = C
	ab = jf
	ac = K
	ad = L
	ae = N
	af = O
	goto b
ej:
	Gn = *(*int32)(unsafe.Add(a, _consts[53]))
	f8 = Gn
	goto ek
el:
	m.StepsLeft = b - 1
	Fn3987(m, f8, 16922618, 0)
	a = m.M
	b = m.StepsLeft
	Gp = m.G1
	if Gp == 1 {
		k = f8
		l = jg
		n = jh
		o = ji
		p = jj
		q = jk
		r = jm
		s = jn
		t = jo
		u = jp
		v = jq
		w = jr
		x = js
		y = jt
		z = 41
		goto a
	}
	goto em
en:
	base.Wasm_trap_unreachable()
	for {
	}
eo:
	cc = aT * 56
	Gs = *(*int32)(unsafe.Add(a, uint32(aw)))
	Gt = *(*int32)(unsafe.Add(a, uint32(Gs)))
	o0 = cc + Gt
	*(*int32)(unsafe.Add(a, uint32(o0+24))) = aU
	*(*int32)(unsafe.Add(a, uint32(o0))) = 6
	Gu = *(*int32)(unsafe.Add(a, uint32(aw)))
	Gv = *(*int32)(unsafe.Add(a, uint32(Gu)))
	*(*int32)(unsafe.Add(a, uint32(cc+Gv+28))) = aV
	if ai == 0 {
		goto aA
	}
	if ai&3 != 0 {
		goto aA
	}
	dx = ai + 4
t:
	gc = *(*int32)(unsafe.Add(a, uint32(dx)))
	if gc == 0 {
		goto lm
	}
	Gw = int32(*(*uint16)(unsafe.Add(a, uint32(gc))))
	if Gw&8220 != 0 {
		goto ln
	}
	o3 = gc
lo:
	dy = o3
lp:
	Gy = *(*int32)(unsafe.Add(a, uint32(aw)))
	Gz = *(*int32)(unsafe.Add(a, uint32(Gy)))
	*(*int32)(unsafe.Add(a, uint32(cc+Gz+32))) = dy
	o4 = int32(*(*uint8)(unsafe.Add(a, uint32(aw+4))))
	if o4 != 0 {
		H = aw
		i = ai
		V = dy
		W = o4
		X = cc
		Y = bk
		Z = bl
		P = aT
		aa = bm
		T = bn
		ab = aU
		ac = aV
		ad = bo
		ae = bp
		af = bq
		goto b
	}
	GA = int32(*(*uint16)(unsafe.Add(a, uint32(ai)+1)))
	o5 = GA & 4064
	if o5 != 0 {
		H = aw
		i = ai
		V = dy
		W = o5
		X = cc
		Y = bk
		Z = bl
		P = aT
		aa = bm
		T = bn
		ab = aU
		ac = aV
		ad = bo
		ae = bp
		af = bq
		goto b
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ai+20)))
	GB = m.G0
	jv = GB - 16
	m.G0 = jv
	if dz == 0 {
		goto H
	}
	GC = *(*int32)(unsafe.Add(a, _consts[48]))
	if GC != 0 {
		goto lq
	}
	m.StepsLeft = b - 1
	Fn9843(m, dz)
	a = m.M
	b = m.StepsLeft
H:
	m.G0 = jv + 16
	H = aw
	i = ai
	V = dy
	W = dz
	X = cc
	Y = bk
	Z = bl
	P = aT
	aa = bm
	T = bn
	ab = aU
	ac = aV
	ad = bo
	ae = bp
	af = bq
	goto b
aA:
	switch ai {
	case 0:
		dx = 18723844
		goto t
	default:
	case 2:
		goto lr
	case 6:
		goto ls
	}
	if ai&1 != 0 {
		goto lt
	}
	o1 = 18725340
lu:
	dx = o1
	goto t
ls:
	dx = 18723840
	goto t
lr:
	dx = 18723836
	goto t
lt:
	o1 = 18723772
	goto lu
lm:
	dy = 0
	goto lp
ln:
	o2 = gc
lv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ju = *(*int32)(unsafe.Add(a, uint32(o2+20)))
	Gx = int32(*(*uint16)(unsafe.Add(a, uint32(ju))))
	if Gx&8220 != 0 {
		o2 = ju
		goto lv
	}
	o3 = ju
	goto lo
lq:
	o6 = *(*int32)(unsafe.Add(a, _consts[49]))
	if o6 == 0 {
		goto lw
	}
	dA = o6
lx:
	if dA == 0 {
		gd = dA
		goto u
	}
	GE = *(*int32)(unsafe.Add(a, _consts[50]))
	if GE != 0 {
		gd = dA
		goto u
	}
	GF = *(*int32)(unsafe.Add(a, uint32(dA+328)))
	m.StepsLeft = b - 1
	Fn4532(m, GF, dz)
	a = m.M
	b = m.StepsLeft
	goto H
u:
	m.StepsLeft = b - 1
	GG = Fn4442(m, gd)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4532(m, GG, dz)
	a = m.M
	b = m.StepsLeft
	goto H
lw:
	jw = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(jv)+12)) = jw
	jx = 0
	if jw == jx {
		gd = jx
		goto u
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(jw+28)))
	if o7 == 0 {
		gd = jx
		goto u
	}
	GD = *(*int32)(unsafe.Add(a, uint32(o7+12)))
	dA = GD
	goto lx
ep:
	bu = bs * 56
	GI = *(*int32)(unsafe.Add(a, uint32(ax)))
	GJ = *(*int32)(unsafe.Add(a, uint32(GI)))
	*(*int32)(unsafe.Add(a, uint32(bu+GJ))) = 3
	if am == 0 {
		goto aB
	}
	if am&3 != 0 {
		goto aB
	}
	dB = am + 4
v:
	gh = *(*int32)(unsafe.Add(a, uint32(dB)))
	if gh == 0 {
		goto ly
	}
	GK = int32(*(*uint16)(unsafe.Add(a, uint32(gh))))
	if GK&8220 != 0 {
		goto lz
	}
	pa = gh
lA:
	dC = pa
lB:
	GM = *(*int32)(unsafe.Add(a, uint32(ax)))
	GN = *(*int32)(unsafe.Add(a, uint32(GM)))
	*(*int32)(unsafe.Add(a, uint32(bu+GN+32))) = dC
	GO = *(*int32)(unsafe.Add(a, uint32(ax)))
	GP = *(*int32)(unsafe.Add(a, uint32(GO)))
	*(*int32)(unsafe.Add(a, uint32(bu+GP+24))) = br
	GQ = *(*int32)(unsafe.Add(a, uint32(ax)))
	GR = *(*int32)(unsafe.Add(a, uint32(GQ)))
	*(*int32)(unsafe.Add(a, uint32(bu+GR+28))) = bt
	pb = int32(*(*uint8)(unsafe.Add(a, uint32(ax+4))))
	if pb != 0 {
		H = ax
		i = am
		V = dC
		W = pb
		X = bu
		Y = br
		Z = cd
		P = bs
		aa = bt
		T = ce
		ab = cf
		ac = cg
		ad = ch
		ae = ci
		af = cj
		goto b
	}
	GS = *(*int32)(unsafe.Add(a, uint32(am)))
	pc = GS & 16791552
	if pc != 0 {
		H = ax
		i = am
		V = dC
		W = pc
		X = bu
		Y = br
		Z = cd
		P = bs
		aa = bt
		T = ce
		ab = cf
		ac = cg
		ad = ch
		ae = ci
		af = cj
		goto b
	}
	dD = *(*int32)(unsafe.Add(a, uint32(am+20)))
	GT = m.G0
	jz = GT - 16
	m.G0 = jz
	if dD == 0 {
		goto I
	}
	GU = *(*int32)(unsafe.Add(a, _consts[48]))
	if GU != 0 {
		goto lC
	}
	m.StepsLeft = b - 1
	Fn9843(m, dD)
	a = m.M
	b = m.StepsLeft
I:
	m.G0 = jz + 16
	pf = dC
	pg = dD
	ph = bu
	goto eq
aB:
	switch am {
	case 0:
		dB = 18723844
		goto v
	default:
	case 2:
		goto lD
	case 6:
		goto lE
	}
	if am&1 != 0 {
		goto lF
	}
	o8 = 18725340
lG:
	dB = o8
	goto v
lE:
	dB = 18723840
	goto v
lD:
	dB = 18723836
	goto v
lF:
	o8 = 18723772
	goto lG
ly:
	dC = 0
	goto lB
lz:
	o9 = gh
lH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jy = *(*int32)(unsafe.Add(a, uint32(o9+20)))
	GL = int32(*(*uint16)(unsafe.Add(a, uint32(jy))))
	if GL&8220 != 0 {
		o9 = jy
		goto lH
	}
	pa = jy
	goto lA
lC:
	pd = *(*int32)(unsafe.Add(a, _consts[49]))
	if pd == 0 {
		goto lI
	}
	dE = pd
lJ:
	if dE == 0 {
		gi = dE
		goto w
	}
	GW = *(*int32)(unsafe.Add(a, _consts[50]))
	if GW != 0 {
		gi = dE
		goto w
	}
	GX = *(*int32)(unsafe.Add(a, uint32(dE+328)))
	m.StepsLeft = b - 1
	Fn4532(m, GX, dD)
	a = m.M
	b = m.StepsLeft
	goto I
w:
	m.StepsLeft = b - 1
	GY = Fn4442(m, gi)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4532(m, GY, dD)
	a = m.M
	b = m.StepsLeft
	goto I
lI:
	jA = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(jz)+12)) = jA
	jB = 0
	if jA == jB {
		gi = jB
		goto w
	}
	pe = *(*int32)(unsafe.Add(a, uint32(jA+28)))
	if pe == 0 {
		gi = jB
		goto w
	}
	GV = *(*int32)(unsafe.Add(a, uint32(pe+12)))
	dE = GV
	goto lJ
er:
	G3 = int32(*(*uint8)(unsafe.Add(a, uint32(H+4))))
	jC = G3
	goto es
et:
	if jC != 0 {
		goto c
	}
	jD = *(*int32)(unsafe.Add(a, uint32(i)))
	if jD&31 != 26 {
		goto aC
	}
	if jD&127002 == 53274 {
		goto aC
	}
	pi = 0
lK:
	ck = pi
	pj = jD
	goto eu
aC:
	G5 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	pi = G5 & 66584576
	goto lK
ev:
	m.StepsLeft = b - 1
	Fn8474(m, i)
	a = m.M
	b = m.StepsLeft
	G7 = m.G1
	if G7 == 1 {
		k = H
		l = i
		n = V
		o = ck
		p = pj
		q = Y
		r = P
		s = aa
		t = T
		u = ab
		v = ac
		w = ad
		x = ae
		y = af
		z = 42
		goto a
	}
	goto ew
ex:
	cl = *(*int32)(unsafe.Add(a, uint32(i)))
	switch cl&31 - 5 {
	case 0:
		goto lL
	default:
		jG = 1
	case 2:
		goto lM
	}
aD:
	Hc = *(*int32)(unsafe.Add(a, uint32(i)))
	Hd = *(*int32)(unsafe.Add(a, uint32(i&-65536)))
	He = int32(*(*uint16)(unsafe.Add(a, uint32(Hd+16))))
	Hf = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(i+8))) = ck | 134217728
	*(*int32)(unsafe.Add(a, uint32(i))) = Hc&160 | 2049
	*(*int32)(unsafe.Add(a, uint32(i+4))) = Hf
	if jG == 0 {
		goto c
	}
	ps = He - 12
	if ps == 0 {
		goto c
	}
	base.MemoryFill(m, i+12, int32(0), ps)
	goto c
lN:
	Hg = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(i+8))) = ck | 1744830464
	*(*int32)(unsafe.Add(a, uint32(i))) = cl | 2048
	*(*int32)(unsafe.Add(a, uint32(i+4))) = Hg
	goto c
lM:
	if cl&12288 != 0 {
		goto aE
	}
	if cl&16777216 != 0 {
		goto lN
	}
	if cl&2048 == 0 {
		goto aE
	}
	Hb = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(i+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(i+8))) = ck | 1744830464
	*(*int32)(unsafe.Add(a, uint32(i+4))) = Hb
	goto c
lL:
	if cl&8192 == 0 {
		goto aF
	}
	pk = 1
	if i == 0 {
		jE = pk
		goto aG
	}
	if i&3 != 0 {
		jE = pk
		goto aG
	}
	G9 = *(*int32)(unsafe.Add(a, uint32(i)))
	jE = base.B2i32(G9&1073876992 == 0)
aG:
	if jE != 0 {
		goto aF
	}
	Ha = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(i+4))) = Ha
	jF = *(*int32)(unsafe.Add(a, uint32(i)))
	pl = jF | 2048
	*(*int32)(unsafe.Add(a, uint32(i))) = pl
	if jF&31 != 26 {
		goto aH
	}
	if jF&127002 == 53274 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = pl & -131078
lO:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = 0
	goto c
aF:
	pm = *(*int32)(unsafe.Add(a, uint32(i)))
	if pm&8192 != 0 {
		goto lP
	}
	pn = 0
	po = base.B2i32(i&3 == pn) & (int32(uint32(pm)>>17) & base.B2i32(i != pn))
lQ:
	jG = po ^ 1
	goto aD
aH:
	*(*int32)(unsafe.Add(a, uint32(i+8))) = ck | 1744830464
	goto lO
lP:
	po = 0
	goto lQ
aE:
	pp = 0
	pq = *(*int32)(unsafe.Add(a, uint32(i)))
	if pq&8192 == pp {
		gj = pp
		goto J
	}
	pr = 1
	if i == 0 {
		gj = pr
		goto J
	}
	if i&3 != 0 {
		gj = pr
		goto J
	}
	gj = int32(uint32(pq&2048) >> 11)
J:
	jG = base.B2i32(gj == 0)
	goto aD
ey:
	pt = H + 8
	pu = *(*int32)(unsafe.Add(a, uint32(pt)))
	*(*int32)(unsafe.Add(a, uint32(pt))) = pu + 1
	Hi = *(*int32)(unsafe.Add(a, uint32(H)))
	Hj = *(*int32)(unsafe.Add(a, uint32(Hi+4)))
	*(*int32)(unsafe.Add(a, uint32(Hj+pu<<2))) = P
	goto ez
eA:
	m.G0 = gl + 48
	m.StepsLeft = b
	return gk
}
func Fn7065(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, xv, xw, xx, xy, xz, j, xA, xB, xC, xD, xE, xF, xG, xH, xI int32
	var xJ, xK, xL, xM, xN, xO, xP, xQ, xR, xS, xT, xU, xV, xW, xX, xY int32
	var xZ, x0, x1, x2, oK, oL, oM, f0, oN, oO, oP, oQ, oR, oS, oT, oU int32
	var oV, oW, oX, oY, oZ, o0, o1, o2, o3, o4, o5, o6, o7, o8, o9, pa int32
	var pb, x3, x4, x5, x6, x7, x8, x9, pc, ya, pd, pe, pf, pg, ph, pi int32
	var pj, bG, ck, b2, b3, f1, eS, f2, cl, cm, bH, b4, b5, cn, co, cp int32
	var cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, yb int32
	var pk, db, cO, yc, dc, yd, pl, pm, eT, eU, eV, eW, eX, kw, pn, po int32
	var f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi int32
	var gj, gk, gl, gm, gn, gp, ye, pp, yf, il, eY, yg, pq, yh, yi, gq int32
	var yj, gr, yk, yl, pr, av, t, aw, ax, d, ps, pt, ay, bI, ai, az int32
	var aA, aB, aC, aD, aj, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, ym, pu, dd, im, yn, yo, pv, yp, pw, yq, d0, bB, yr int32
	var ys, yt, yu, yv, yw, px, kx, yx, yy, yz, yA, yB, de, ky, yC, df int32
	var yD, yE, py, pz, kz, pA, yF, d1, bJ, yG, yH, yI, yJ, pB, kA, yK int32
	var yL, yM, yN, yO, d2, kB, yP, d3, yQ, d4, bK, yR, yS, yT, yU, pC int32
	var kC, yV, yW, yX, yY, yZ, d5, kD, y0, eZ, pD, gs, kE, gt, y1, d6 int32
	var y2, y3, y4, y5, y6, cP, y7, y8, y9, za, zb, zc, zd, ze, zf, pE int32
	var in, e0, kF, pF, pG, pH, kG, kH, zg, zh, zi, zj, zk, zl, zm, cQ int32
	var zn, zo, kI, zp, cF, gu, cG, gv, cR, gw, pI, kJ, d7, gx, pJ, zq int32
	var zr, pK, zs, zt, pL, zu, zv, pM, d8, io, d9, kK, ip, dg, gy, zw int32
	var zx, zy, zz, iq, ir, zA, zB, pN, gz, gA, e1, b6, pO, pP, is, zC int32
	var zD, pQ, it, gB, zE, zF, iu, zG, zH, pR, zI, iv, gC, zJ, pS, zK int32
	var zL, iw, zM, zN, pT, pU, zO, pV, zP, ix, gD, zQ, zR, pW, zS, iy int32
	var zT, zU, gE, e2, zV, kL, iz, pX, pY, pZ, kM, zW, iA, kN, kO, kP int32
	var p0, p1, kQ, zX, p2, iB, iC, iD, iE, p3, cS, kR, kS, zY, zZ, kT int32
	var z0, z1, p4, z2, iF, gF, z3, z4, z5, iG, z6, p5, p6, p7, z7, z8 int32
	var p8, iH, z9, kU, Aa, iI, gG, Ab, kV, iJ, p9, qa, qb, kW, Ac, gH int32
	var qc, qd, e3, qe, qf, qg, qh, Ad, qi, qj, qk, iK, ql, qm, Ae, Af int32
	var kX, Ag, qn, Ah, qo, Ai, qp, Aj, e4, qq, iL, ag, qr, iM, dh, e5 int32
	var Ak, qs, qt, ea, di, Al, Am, qu, An, Ao, cH, iN, e6, Ap, Aq, iO int32
	var Ar, As, At, iP, Au, qv, Av, qw, qx, iQ, qy, Aw, Ax, Ay, iR, gI int32
	var Az, AA, AB, iS, AC, AD, iT, AE, AF, AG, kY, AH, qz, qA, gJ, kZ int32
	var qB, k0, AI, qC, k1, AJ, AK, iU, iV, eb, iW, AL, AM, AN, bL, AO int32
	var qD, AP, e7, iX, AQ, AR, iY, AS, AT, AU, e8, AV, AW, qE, qF, k2 int32
	var k3, AX, qG, k4, qH, qI, k5, iZ, k6, k7, qJ, qK, qL, k8, AY, gK int32
	var i0, AZ, e9, k9, A0, qM, qN, qO, A1, A2, qP, qQ, qR, i1, i2, i3 int32
	var i4, A3, A4, qS, qT, la, qU, gL, A5, A6, A7, lb, qV, qW, qX, qY int32
	var lc, ld, qZ, A8, A9, le, q0, r, Ba, dj, dk, dl, dm, dn, do, dp int32
	var dq, dr, Bb, Bc, Bd, Be, Bf, Bg, cT, Bh, Bi, Bj, bC, q1, Bk, i5 int32
	var Bl, Bm, l, lf, Bn, q2, q3, Bo, Bp, b7, Bq, Br, q4, Bs, q5, q6 int32
	var Bt, Bu, Bv, q7, Bw, q8, q9, Bx, ra, gM, rb, gN, By, rc, Bz, BA int32
	var lg, BB, lh, li, lj, lk, ll, gO, lm, ln, lo, i6, lp, lq, lr, ls int32
	var lt, lu, lv, lw, lx, ly, lz, lA, lB, lC, lD, lE, lF, lG, lH, lI int32
	var BC, rd, aS, aT, aU, aV, bD, ak, al, am, aW, an, ao, ap, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be int32
	var BD, re, lJ, lK, rf, BE, rg, i7, lL, i8, rh, ri, i9, lM, lN, gP int32
	var ja, jb, lO, lP, lQ, lR, lS, lT, lU, lV, lW, lX, lY, lZ, l4, l5 int32
	var l6, l7, l8, l9, BF, jc, gQ, rj, ma, BG, BH, gR, BI, BJ, BK, fa int32
	var BL, mb, mc, BM, fb, u, md, rk, rl, me, mf, rm, rn, g, mg, mh int32
	var ro, b8, rp, rq, rr, rs, rt, ru, rv, rw, rx, ry, rz, rA, rB, rC int32
	var rD, rE, BN, BO, jd, mi, mj, mk, BP, je, rF, rG, rH, rI, rJ, rK int32
	var rL, rM, aq, ac, rN, bE, bM, bN, bO, rO, rP, rQ, ml, ad, fc, o int32
	var ar, fd, as, at, fe, ff, bP, bQ, bR, bS, b9, bT, bU, bV, BQ, rR int32
	var BR, BS, jf, gS, gT, BT, BU, BV, i, BW, BX, mm, rS, BY, gU, jg int32
	var jh, BZ, rT, B0, B1, B2, rU, B3, B4, rV, ec, p, B5, ji, B6, rW int32
	var rX, fg, ds, gV, rY, jj, B7, rZ, B8, r0, B9, Ca, Cb, jk, ed, Cc int32
	var Cd, Ce, jl, Cf, Cg, r1, jm, r2, gW, gX, Ch, r3, r4, mn, ee, ef int32
	var eg, eh, ei, Ci, bf, r5, Cj, mo, Ck, r6, mp, Cl, Cm, Cn, Co, Cp int32
	var ej, r7, gY, dt, r8, mq, cU, r9, sa, Cq, cV, Cr, ek, sb, sc, mr int32
	var sd, Cs, se, ms, mt, ca, mu, bW, Ct, el, cW, jn, sf, sg, sh, si int32
	var Cu, gZ, Cv, sj, Cw, Cx, mv, sk, Cy, jo, sl, Cz, CA, fh, sm, sn int32
	var so, jp, jq, jr, js, CB, mw, jt, CC, g0, g1, em, CD, sp, CE, CF int32
	var CG, ju, CH, mx, CI, sq, sr, ss, my, mz, CJ, bg, st, CK, mA, CL int32
	var su, mB, CM, CN, CO, CP, CQ, en, sv, du, mC, mD, mE, sw, CR, mF int32
	var cb, sx, eo, sy, ep, sz, dv, sA, sB, mG, sC, mH, cX, sD, sE, CS int32
	var g2, sF, sG, sH, sI, bh, bF, cI, eq, sJ, sK, sL, sM, cc, sN, mI int32
	var sO, mJ, sP, bi, er, fi, mK, fj, mL, sQ, mM, CT, mN, cY, sR, sS int32
	var CU, jv, sT, sU, CV, jw, cZ, s, dw, CW, sV, sW, fk, es, sX, sY int32
	var sZ, s0, CX, s1, CY, CZ, jx, jy, g3, et, C0, C1, C2, fl, C3, C4 int32
	var cd, bX, C5, eu, c0, jz, s2, s3, s4, s5, C6, g4, C7, s6, C8, C9 int32
	var mO, s7, Da, jA, s8, Db, Dc, jB, s9, jC, ta, tb, tc, td, te, tf int32
	var tg, th, ti, mP, ev, ew, ex, Dd, bY, tj, De, tk, mQ, c1, tl, tm int32
	var Df, jD, g5, cJ, cK, g6, Dg, tn, Dh, Di, Dj, mR, Dk, to, tp, tq int32
	var Dl, tr, ce, ts, ey, tt, tu, mS, tv, g7, mT, mU, mV, mW, mX, bj int32
	var tw, Dm, mY, Dn, tx, mZ, Do, Dp, Dq, Dr, Ds, ty, tz, tA, tB, tC int32
	var tD, tE, tF, jE, tG, tH, tI, Dt, bk, tJ, Du, m0, Dv, tK, m1, Dw int32
	var Dx, Dy, Dz, DA, jF, jG, jH, jI, jJ, fm, jK, jL, jM, jN, DB, bl int32
	var tL, DC, m2, DD, tM, m3, DE, DF, DG, DH, DI, ez, g8, c2, jO, dx int32
	var g9, eA, eB, eC, eD, eE, DJ, m4, tN, jP, tO, m5, tP, jQ, jR, DK int32
	var fn, tQ, tR, m6, tS, tT, tU, DL, m7, eF, tV, tW, m8, tX, DM, tY int32
	var tZ, t0, ha, jS, hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm int32
	var hn, ho, hp, hq, hr, hs, DN, jT, t1, t2, t3, DO, t4, dy, t5, ht int32
	var cf, hu, fo, cg, dz, dA, c3, hv, hw, hx, hy, hz, hA, hB, hC, hD int32
	var hE, jU, DP, DQ, hF, t6, DR, DS, DT, jV, DU, m9, DV, t7, t8, t9 int32
	var na, jW, DW, ua, c4, ub, uc, DX, fp, ud, nb, ch, fq, DY, DZ, D0 int32
	var jX, D1, nc, D2, bm, ue, D3, nd, D4, uf, ne, D5, D6, D7, D8, D9 int32
	var eG, ug, bn, uh, Ea, nf, Eb, ui, ng, Ec, Ed, Ee, Ef, Eg, bo, uj int32
	var Eh, nh, Ei, uk, ni, Ej, Ek, El, Em, En, nj, jY, eH, ul, um, nk int32
	var un, uo, up, uq, ur, bp, us, Eo, nl, Ep, ut, nm, Eq, Er, Es, Et int32
	var Eu, uu, uv, uw, ux, hG, hH, hI, hJ, hK, fr, eI, hL, hM, hN, hO int32
	var hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, Ev, bq, uy, Ew int32
	var nn, Ex, uz, no, Ey, Ez, EA, EB, EC, uA, uB, uC, uD, uE, np, jZ int32
	var uF, uG, nq, j0, uH, uI, uJ, uK, uL, uM, uN, uO, uP, uQ, uR, uS int32
	var uT, uU, uV, uW, uX, uY, uZ, ED, br, u0, EE, nr, EF, u1, ns, EG int32
	var EH, EI, EJ, EK, bs, u2, EL, nt, EM, u3, nu, EN, EO, EP, EQ, ER int32
	var bt, bZ, fs, b0, u4, nv, u5, dB, dC, ah, c5, c6, dD, dE, dF, dG int32
	var dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, ES, nw int32
	var u6, ft, eJ, h1, ET, EU, EV, nx, u7, u8, fu, u9, ny, nz, EW, EX int32
	var va, EY, EZ, vb, vc, E0, nA, vd, ve, j1, h2, vf, vg, h3, h4, j2 int32
	var E1, E2, E3, h5, E4, vh, E5, E6, E7, nB, E8, nC, vi, nD, vj, E9 int32
	var nE, vk, vl, fv, vm, nF, nG, Fa, Fb, vn, Fc, Fd, vo, vp, Fe, nH int32
	var vq, vr, j3, h6, vs, vt, h7, h8, j4, Ff, Fg, Fh, h9, Fi, vu, Fj int32
	var Fk, Fl, nI, Fm, au, c7, fw, cL, vv, nJ, vw, fx, eK, ae, eL, eM int32
	var fy, fz, fA, dV, ia, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL int32
	var fM, fN, Fn, nK, vx, fO, eN, j5, Fo, Fp, Fq, Fr, Fs, Ft, nL, vy int32
	var Fu, vz, vA, Fv, Fw, j6, c8, Fx, Fy, Fz, dW, FA, FB, FC, FD, FE int32
	var FF, FG, vB, FH, ib, vC, vD, FI, FJ, vE, vF, vG, vH, vI, vJ, nM int32
	var ic, nN, FK, vK, FL, j7, vL, nO, FM, nP, FN, vM, FO, j8, j9, nQ int32
	var ka, FP, FQ, FR, nR, FS, c, kb, id, fP, vN, vO, vP, ie, nS, bu int32
	var kc, kd, nT, nU, nV, nW, nX, nY, nZ, n0, n1, n2, n3, n4, n5, n6 int32
	var n7, n8, n9, oa, FT, vQ, FU, vR, FV, cM, fQ, ob, FW, vS, oc, FX int32
	var FY, FZ, ig, F0, vT, od, eO, ih, F1, oe, of, F2, vU, og, vV, F3 int32
	var F4, vW, vX, fR, oh, F5, ke, vY, oi, vZ, v0, v1, kf, oj, ok, F6 int32
	var v2, F7, F8, ol, om, on, F9, Ga, Gb, kg, Gc, oo, Gd, op, v3, v4 int32
	var v5, v6, c9, v7, v8, Ge, h, v9, Gf, wa, wb, kh, wc, ki, kj, wd int32
	var Gg, we, q, wf, kk, Gh, b1, Gi, eP, da, kl, wg, wh, wi, wj, Gj int32
	var ii, Gk, wk, Gl, Gm, oq, wl, Gn, km, wm, Go, Gp, kn, wn, Gq, Gr int32
	var ci, Gs, Gt, wo, Gu, wp, wq, Gv, Gw, Gx, wr, Gy, ws, wt, Gz, bv int32
	var wu, GA, or, GB, wv, os, GC, GD, GE, GF, GG, ww, GH, GI, cj, GJ int32
	var GK, wx, GL, wy, wz, GM, GN, GO, wA, GP, wB, wC, GQ, fS, wD, wE int32
	var ot, wF, ko, ou, bw, wG, GR, ov, GS, wH, ow, GT, GU, GV, GW, GX int32
	var fT, eQ, wI, wJ, kp, wK, wL, GY, wM, wN, GZ, wO, wP, wQ, wR, wS int32
	var wT, wU, fU, wV, ox, G3, G4, wW, wX, G5, wY, wZ, w0, w1, G6, G7 int32
	var w2, w3, w4, w5, w6, G8, G9, w7, w8, Ha, w9, kq, xa, Hb, xb, xc int32
	var xd, xe, fV, fW, fX, eR, fY, fZ, Hc, v, kr, ij, af, ik, ks, Hd int32
	var He, w, Hf, Hg, Hh, Hi, xf, Hj, xg, xh, Hk, Hl, Hm, xi, Hn, xj int32
	var xk, Ho, xl, bx, xm, Hp, oy, Hq, xn, oz, Hr, Hs, Ht, Hu, Hv, dX int32
	var dY, cN, dZ, Hw, by, xo, Hx, oA, Hy, xp, oB, Hz, HA, HB, HC, HD int32
	var oC, kt, oD, ku, HE, bz, xq, HF, oE, HG, xr, oF, HH, HI, HJ, HK int32
	var HL, oG, oH, kv, HM, bA, xs, HN, oI, HO, xt, oJ, HP, HQ, HR, HS int32
	var HT, xu, e, f, HU, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, HV, HW, HX, HY, HZ, H0, k, H1, H2, H3 int32
	var H4, H5, H6, H7, H8, H9, Ia, Ib, Ic, Id, Ie, If, Ig, Ih, Ii, Ij int64
	var Ik, Il, Im, In, Io, Ip, Iq, Ir, Is, It, Iu, Iv, Iw, Ix, Iy, Iz int64
	var IA, IB, IC, ID, IE, IF, IG, IH, II, IJ, IK, IL, IM, IN, IO, IP int64
	var IQ, IR, IS, IT, IU, IV, IW, IX, IY, IZ, I0, I1 int64
	_ = AY
	n = 0
	xv = m.G1
	if xv == 2 {
		goto bk
	}
	oK = l0
	oL = l1
	oM = l2
	f0 = l3
	oN = n
	oO = n
	oP = n
	oQ = n
	oR = n
	oS = n
	oT = n
	oU = n
	oV = n
	oW = n
	oX = n
	oY = n
	oZ = n
	o0 = n
	o1 = n
	o2 = n
	o3 = n
	o4 = n
	o5 = n
	o6 = n
	o7 = n
	o8 = n
	o9 = n
	pa = n
	pb = n
bl:
	x3 = m.G1
	if x3 == 2 {
		goto bm
	}
	pc = n
bn:
	ya = m.G1
	if ya == 0 {
		goto bo
	}
	pf = oN
	pg = oQ
	ph = oR
	pi = oS
	pj = oX
bp:
	bG = oK
	ck = oL
	b2 = oM
	b3 = f0
	f1 = pf
	eS = oO
	f2 = oP
	cl = pg
	cm = ph
	bH = pi
	b4 = oT
	b5 = oU
	cn = oV
	co = pc
	cp = oW
	cq = pj
	cr = oY
	cs = oZ
	ct = o0
	cu = o1
	cv = o2
	cw = o3
	cx = o4
	cy = o5
	cz = o6
	cA = o7
	cB = o8
	cC = o9
	cD = pa
	cE = pb
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yb = m.G1
	if yb == 0 {
		goto bq
	}
	db = f1
	cO = f2
br:
	yc = m.G1
	if yc == 0 {
		goto bs
	}
	dc = eS
bt:
	yd = m.G1
	if yd == 0 {
		goto bu
	}
	pl = db
	pm = cq
bv:
	eT = bG
	eU = ck
	eV = b2
	eW = b3
	eX = pl
	kw = dc
	pn = cO
	po = cl
	f3 = cm
	f4 = bH
	f5 = b4
	f6 = b5
	f7 = cn
	f8 = co
	f9 = cp
	ga = pm
	gb = cr
	gc = cs
	gd = ct
	ge = cu
	gf = cv
	gg = cw
	gh = cx
	gi = cy
	gj = cz
	gk = cA
	gl = cB
	gm = cC
	gn = cD
	gp = cE
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ye = m.G1
	if ye == 0 {
		goto bx
	}
	il = pn
	eY = po
by:
	yg = m.G1
	pq = 0
	if base.B2i32(yg == pq)|base.B2i32(f8 == pq) != 0 {
		goto bz
	}
	gq = kw
bA:
	yj = m.G1
	if yj != 0 {
		goto bB
	}
	gr = base.B2i32(eX == 0)
bC:
	yk = m.G1
	if yk == 0 {
		goto bD
	}
	pr = f3
bE:
	av = eT
	t = eU
	aw = eV
	ax = eW
	d = eX
	ps = gq
	pt = gr
	ay = eY
	bI = pr
	ai = f4
	az = f5
	aA = f6
	aB = f7
	aC = f8
	aD = f9
	aj = ga
	aE = gb
	aF = gc
	aG = gd
	aH = ge
	aI = gf
	aJ = gg
	aK = gh
	aL = gi
	aM = gj
	aN = gk
	aO = gl
	aP = gm
	aQ = gn
	aR = gp
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ym = m.G1
	if ym == 0 {
		goto bG
	}
	dd = ps
	im = pt
bH:
	yn = m.G1
	if yn == 0 {
		goto bI
	}
	gs = dd
	kE = im
	gt = bI
bJ:
	y1 = m.G1
	if base.B2i32(y1 == 0)|base.B2i32(aC == 1) != 0 {
		goto bK
	}
	i5 = kE
bL:
	Bl = m.G1
	if Bl == 0 {
		goto bM
	}
	gM = gs
	rb = i5
	gN = gt
bN:
	By = m.G1
	if By == 0 {
		goto bO
	}
	lh = av
	li = t
	lj = aw
	lk = ax
	ll = d
	gO = gM
	lm = rb
	ln = ay
	lo = gN
	i6 = ai
	lp = az
	lq = aA
	lr = aB
	ls = aC
	lt = aD
	lu = aj
	lv = aE
	lw = aF
	lx = aG
	ly = aH
	lz = aI
	lA = aJ
	lB = aK
	lC = aL
	lD = aM
	lE = aN
	lF = aO
	lG = aP
	lH = aQ
	lI = aR
ab:
	BC = m.G1
	if gO != 0 {
		goto bP
	}
	rd = 1
bQ:
	if rd == 0 {
		e = gO
		f = i6
		goto a
	}
	aS = lh
	aT = li
	aU = lj
	aV = lk
	bD = ll
	ak = gO
	al = lm
	am = ln
	aW = lo
	an = i6
	ao = lp
	ap = lq
	aX = lr
	aY = ls
	aZ = lt
	a0 = lu
	a1 = lv
	a2 = lw
	a3 = lx
	a4 = ly
	a5 = lz
	a6 = lA
	a7 = lB
	a8 = lC
	a9 = lD
	ba = lE
	bb = lF
	bc = lG
	bd = lH
	be = lI
e:
	BD = m.G1
	if BD == 0 {
		goto bR
	}
	lK = aS
	rf = bD
bS:
	BE = m.G1
	if BE == 0 {
		fV = lK
		fW = ak
		fX = al
		eR = an
		fY = ao
		fZ = ap
		goto C
	}
	rg = lK
	i7 = aT
	lL = aU
	i8 = aV
	rh = rf
	ri = ak
	i9 = al
	lM = am
	lN = aW
	gP = an
	ja = ao
	jb = ap
	lO = aX
	lP = aY
	lQ = aZ
	lR = a0
	lS = a1
	lT = a2
	lU = a3
	lV = a4
	lW = a5
	lX = a6
	lY = a7
	lZ = a8
	l4 = a9
	l5 = ba
	l6 = bb
	l7 = bc
	l8 = bd
	l9 = be
bT:
	BF = m.G1
	if BF != 0 {
		goto bU
	}
	jc = lL | 1
bV:
	gQ = rg
	rj = lL
	ma = ri
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	BG = m.G1
	if BG == 0 {
		goto bX
	}
	gR = rj
bY:
	BI = m.G1
	if base.B2i32(BI == 0)|base.B2i32(lP == 2) != 0 {
		goto bZ
	}
	fa = ma
b0:
	BL = m.G1
	if BL == 0 {
		goto b1
	}
	mc = gQ
b2:
	BM = m.G1
	if BM == 0 {
		fV = mc
		fW = fa
		fX = i9
		eR = gP
		fY = ja
		fZ = jb
		goto C
	}
	fb = mc
	u = i7
	md = gR
	rk = i8
	rl = jc
	me = fa
	mf = i9
	rm = lM
	rn = lN
	g = gP
	mg = ja
	mh = jb
	ro = lO
	b8 = lP
	rp = lQ
	rq = lR
	rr = lS
	rs = lT
	rt = lU
	ru = lV
	rv = lW
	rw = lX
	rx = lY
	ry = lZ
	rz = l4
	rA = l5
	rB = l6
	rC = l7
	rD = l8
	rE = l9
b3:
	BN = m.G1
	if BN == 0 {
		goto b4
	}
	rF = rk
	rG = rl
	rH = me
	rI = mf
	rJ = rn
	rK = mg
	rL = ro
	rM = rp
	aq = rq
	ac = rt
	rN = ry
	bE = rA
	bM = rB
	bN = rC
b5:
	bO = fb
	rO = md
	rP = rF
	rQ = rG
	ml = rH
	ad = rI
	fc = rm
	o = rJ
	ar = rK
	fd = mh
	as = rL
	at = rM
	fe = rr
	ff = rs
	bP = ru
	bQ = rv
	bR = rw
	bS = rx
	b9 = rN
	bT = rz
	bU = rD
	bV = rE
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	BQ = m.G1
	if BQ == 0 {
		goto b7
	}
	jf = rO
	gS = rP
	gT = rQ
b8:
	BT = m.G1
	if base.B2i32(BT == 0)|base.B2i32(b8 == 3) != 0 {
		goto b9
	}
	i = ml
ca:
	BW = m.G1
	if BW == 0 {
		goto cb
	}
	gU = jf
	jg = gS
	jh = gT
cc:
	BZ = m.G1
	if jh != 0 {
		goto cd
	}
	rT = 1
ce:
	if rT != 0 {
		goto cf
	}
	ec = gU
	p = jg
cg:
	B5 = m.G1
	if B5 != 0 {
		goto ch
	}
	ji = base.B2i32(i == 0)
ci:
	B6 = m.G1
	if B6 == 0 {
		goto cj
	}
	rW = ji
	rX = fc
	fg = fe
ck:
	ds = rW
	gV = rX
	rY = fd
	jj = ff
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B7 = m.G1
	if B7 == 0 {
		goto cm
	}
	jk = rY
	ed = jj
cn:
	Cc = m.G1
	if base.B2i32(Cc == 0)|base.B2i32(b8 == 5) != 0 {
		goto co
	}
	jl = jk
cp:
	Cf = m.G1
	if Cf == 0 {
		goto cq
	}
	gW = jl
	gX = ed
J:
	Ch = m.G1
	if Ch == 0 {
		goto cr
	}
	r4 = ec
cs:
	mn = r4
	ee = ds
	ef = gV
	eg = gW
	eh = fg
	ei = gX
ac:
	Ci = m.G1
	if Ci == 0 {
		goto ct
	}
	sn = mn
	so = ee
	jp = ef
	jq = eg
	jr = eh
	js = ei
cu:
	CB = m.G1
	if CB == 0 {
		goto cv
	}
	g0 = sn
	g1 = so
	em = b9
cw:
	CD = m.G1
	if g0 != 0 {
		goto cx
	}
	sp = 1
cy:
	if sp == 0 {
		my = g0
		mz = g1
		goto ad
	}
	CE = m.G1
	if base.B2i32(CE == 0)|base.B2i32(b8 == 6) != 0 {
		goto cz
	}
	ju = g0
cA:
	CH = m.G1
	if CH == 0 {
		goto cB
	}
	sr = ju
	ss = g1
cC:
	my = sr
	mz = ss
ad:
	CJ = m.G1
	if CJ == 0 {
		goto cD
	}
	sG = my
	sH = mz
	sI = jp
	bh = ar
	bF = jq
	cI = at
	eq = jr
	sJ = js
	sK = bP
	sL = bQ
	sM = bS
cE:
	cc = bO
	sN = sG
	mI = sH
	sO = ad
	mJ = sI
	sP = as
	bi = sJ
	er = sK
	fi = sL
	mK = bR
	fj = sM
	mL = bT
	sQ = bU
	mM = bV
cF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	CT = m.G1
	if CT == 0 {
		goto cG
	}
	jw = sN
	cZ = sO
	s = sP
	dw = sQ
cH:
	CW = m.G1
	if CW == 0 {
		goto cI
	}
	sV = jw
	sW = mI
cJ:
	fk = sV
	es = sW
	sX = mJ
	sY = mK
	sZ = mL
	s0 = mM
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	CX = m.G1
	if CX == 0 {
		goto cL
	}
	jx = sX
	jy = sY
	g3 = sZ
	et = s0
cM:
	C0 = m.G1
	if base.B2i32(C0 == 0)|base.B2i32(b8 == 7) != 0 {
		goto cN
	}
	fl = jx
cO:
	C3 = m.G1
	if C3 == 0 {
		goto cP
	}
	tc = fk
	td = es
	te = fl
	tf = jy
	tg = g3
cQ:
	th = tc
	ti = td
	mP = te
	ev = tf
	ew = tg
	ex = et
cR:
	Dd = m.G1
	if Dd == 0 {
		goto cS
	}
	g5 = th
	cJ = ti
	cK = cZ
	g6 = mP
cT:
	Dg = m.G1
	if g5 != 0 {
		goto cU
	}
	tn = 1
cV:
	if tn != 0 {
		goto cW
	}
	tE = cc
	tF = g5
	jE = cJ
	tG = g6
	tH = s
	tI = bi
cX:
	Dt = m.G1
	if Dt == 0 {
		goto cY
	}
cZ:
	jF = tE
	jG = tF
	jH = jE
	jI = cK
	jJ = tG
	fm = tH
	jK = tI
	jL = ev
	jM = ew
	jN = ex
K:
	DB = m.G1
	if DB == 0 {
		goto c0
	}
	ez = jF
	g8 = jG
	c2 = jH
	jO = jI
	dx = jJ
	g9 = fm
	eA = jK
	eB = er
	eC = jL
	eD = jM
	eE = jN
L:
	DJ = m.G1
	if DJ == 0 {
		goto c1
	}
	m5 = g8
	tP = jO
	jQ = fi
	jR = fj
c2:
	DK = m.G1
	if DK == 0 {
		goto c3
	}
	tY = m5
	tZ = tP
	t0 = g9
c4:
	ha = ez
	jS = tY
	hb = c2
	hc = i
	hd = tZ
	he = dx
	hf = bh
	hg = bF
	hh = t0
	hi = cI
	hj = eq
	hk = eA
	hl = eB
	hm = jQ
	hn = eC
	ho = jR
	hp = em
	hq = eD
	hr = dw
	hs = eE
M:
	DN = m.G1
	if DN == 0 {
		goto c5
	}
	t2 = jS
	t3 = o
c6:
	DO = m.G1
	if DO != 0 {
		goto c7
	}
	t4 = 0
c8:
	dy = ha
	t5 = t2
	ht = hc
	cf = hd
	hu = he
	fo = t3
	cg = hf
	dz = hg
	dA = hh
	c3 = hi
	hv = hj
	hw = hk
	hx = hl
	hy = hm
	hz = hn
	hA = ho
	hB = hp
	hC = hq
	hD = hr
	hE = hs
	jU = t4
c9:
	DP = m.G1
	DQ = m.G1
	if DQ != 0 {
		goto da
	}
	hF = base.B2i32(dA == 0)
db:
	if hF != 0 {
		goto dc
	}
	t6 = 1
dd:
	if t6 == 0 {
		na = hF
		jW = ht
		goto ae
	}
	DR = m.G1
	if base.B2i32(DR == 0)|base.B2i32(b8 == 9) != 0 {
		goto de
	}
	jV = hF
df:
	DU = m.G1
	if DU == 0 {
		goto dg
	}
	t8 = jV
	t9 = ht
dh:
	na = t8
	jW = t9
ae:
	DW = m.G1
	if DW == 0 {
		goto di
	}
	nb = na
	ch = jU
	fq = jW
dj:
	DY = m.G1
	if base.B2i32(DY == 0)|base.B2i32(b8 == 10) != 0 {
		goto dk
	}
	jX = u
dl:
	D1 = m.G1
	if D1 == 0 {
		goto dm
	}
	uu = jX
	uv = p
	uw = cf
	ux = c3
dn:
	hG = dy
	hH = uu
	hI = nb
	hJ = uv
	hK = ch
	fr = fq
	eI = uw
	hL = hu
	hM = fo
	hN = cg
	hO = dz
	hP = dA
	hQ = ux
	hR = hv
	hS = hw
	hT = hx
	hU = hy
	hV = hz
	hW = hA
	hX = hB
	hY = hC
	hZ = hD
	h0 = hE
F:
	Ev = m.G1
	if Ev == 0 {
		goto do
	}
	uA = hG
	uB = hH
	uC = hI
	uD = hJ
	uE = hK
	np = fr
	jZ = eI
	uF = hL
	uG = hM
	nq = g
	j0 = hN
	uH = hO
	uI = hP
	uJ = b8
	uK = hQ
	uL = aq
	uM = hR
	uN = hS
	uO = ac
	uP = hT
	uQ = hU
	uR = hV
	uS = hW
	uT = hX
	uU = hY
	uV = bE
	uW = bM
	uX = bN
	uY = hZ
	uZ = h0
dp:
	ED = m.G1
	if ED == 0 {
		goto dq
	}
	bt = uA
	bZ = uB
	fs = uC
	b0 = uD
	u4 = uE
	nv = np
	u5 = jZ
	dB = uF
	dC = uG
	ah = nq
	c5 = j0
	c6 = uH
	dD = uI
	dE = uJ
	dF = uK
	dG = uL
	dH = uM
	dI = uN
	dJ = uO
	dK = uP
	dL = uQ
	dM = uR
	dN = uS
	dO = uT
	dP = uU
	dQ = uV
	dR = uW
	dS = uX
	dT = uY
	dU = uZ
dr:
	ES = m.G1
	if ES == 0 {
		goto ds
	}
	ft = u4
	eJ = nv
	h1 = u5
dt:
	ET = m.G1
	if ET == 0 {
		goto du
	}
	h3 = fs
	h4 = ft
	j2 = h1
dv:
	E1 = m.G1
	if base.B2i32(E1 == 0)|base.B2i32(dE == 11) != 0 {
		goto dw
	}
	h5 = eJ
dx:
	E4 = m.G1
	if h5 != 0 {
		goto dy
	}
	vh = 1
dz:
	if vh == 0 {
		e = h5
		f = ah
		goto a
	}
	E5 = m.G1
	if base.B2i32(E5 == 0)|base.B2i32(dE == 12) != 0 {
		goto dA
	}
	nB = h5
dB:
	E8 = m.G1
	if E8 == 0 {
		e = nB
		f = ah
		goto a
	}
	nC = h3
	vi = h4
	nD = nB
	vj = j2
dC:
	E9 = m.G1
	if E9 == 0 {
		goto dD
	}
	h7 = nC
	h8 = vi
	j4 = vj
dE:
	Ff = m.G1
	if base.B2i32(Ff == 0)|base.B2i32(dE == 13) != 0 {
		goto dF
	}
	h9 = nD
dG:
	Fi = m.G1
	if h9 != 0 {
		goto dH
	}
	vu = 1
dI:
	if vu == 0 {
		e = h9
		f = ah
		goto a
	}
	Fj = m.G1
	if base.B2i32(Fj == 0)|base.B2i32(dE == 14) != 0 {
		goto dJ
	}
	nI = h9
dK:
	Fm = m.G1
	if Fm == 0 {
		e = nI
		f = ah
		goto a
	}
	au = bt
	c7 = bZ
	fw = h7
	cL = b0
	vv = h8
	nJ = nI
	vw = j4
	fx = dB
	eK = dC
	ae = ah
	eL = c5
	eM = c6
	fy = dD
	fz = dE
	fA = dF
	dV = dG
	ia = dH
	fB = dI
	fC = dJ
	fD = dK
	fE = dL
	fF = dM
	fG = dN
	fH = dO
	fI = dP
	fJ = dQ
	fK = dR
	fL = dS
	fM = dT
	fN = dU
dL:
	Fn = m.G1
	if Fn == 0 {
		goto dM
	}
	fO = vv
	eN = nJ
	j5 = vw
dN:
	Fo = m.G1
	if Fo == 0 {
		goto dO
	}
	j6 = fw
	c8 = fO
dP:
	Fx = m.G1
	if base.B2i32(Fx == 0)|base.B2i32(fz == 15) != 0 {
		goto dQ
	}
	dW = eN
dR:
	FA = m.G1
	if FA == 0 {
		goto dS
	}
	ib = j6
	vC = c8
	vD = dW
dT:
	FI = m.G1
	if FI == 0 {
		goto dU
	}
	j7 = ib
	vL = vC
	nO = vD
dV:
	FM = m.G1
	if FM == 0 {
		goto dW
	}
	j8 = au
	j9 = vL
	nQ = j5
	ka = fx
dX:
	FP = m.G1
	if base.B2i32(FP == 0)|base.B2i32(fz == 16) != 0 {
		goto dY
	}
	nR = nO
dZ:
	FS = m.G1
	if FS == 0 {
		goto d0
	}
	c = j8
	kb = c7
	id = j7
	fP = cL
	vN = j9
	vO = nR
	vP = nQ
	ie = ka
	nS = eK
	bu = ae
	kc = eL
	kd = eM
	nT = fy
	nU = fz
	nV = fA
	nW = dV
	nX = ia
	nY = fB
	nZ = fC
	n0 = fD
	n1 = fE
	n2 = fF
	n3 = fG
	n4 = fH
	n5 = fI
	n6 = fJ
	n7 = fK
	n8 = fL
	n9 = fM
	oa = fN
d1:
	FT = m.G1
	if FT == 0 {
		goto d2
	}
	cM = vN
	fQ = vO
	ob = vP
d3:
	FW = m.G1
	if FW|ob == 0 {
		goto d4
	}
	oc = ob
d5:
	FX = m.G1
	if base.B2i32(FX == 0)|base.B2i32(nU == 17) != 0 {
		goto d6
	}
	ig = fQ
d7:
	F0 = m.G1
	if F0 == 0 {
		goto d8
	}
	vZ = ig
	v0 = oc
	v1 = ie
d9:
	kf = vZ
	oj = v0
	ok = v1
af:
	F6 = m.G1
	if F6 == 0 {
		goto ea
	}
	om = id
	on = oj
eb:
	F9 = m.G1
	if base.B2i32(F9 == 0)|base.B2i32(nU == 18) != 0 {
		goto ec
	}
	kg = kf
ed:
	Gc = m.G1
	if Gc == 0 {
		goto ee
	}
	fT = c
	eQ = fP
	wI = kg
	wJ = on
	kp = bu
	wK = kc
	wL = kd
ef:
	GY = m.G1
	if GY == 0 {
		goto eg
	}
	xb = fT
	xc = wI
	xd = wJ
	xe = wL
eh:
	fV = xb
	fW = xc
	fX = xd
	eR = kp
	fY = wK
	fZ = xe
C:
	Hc = m.G1
	if Hc == 0 {
		goto ei
	}
	v = fV
	kr = fW
	ij = fX
	af = eR
	ik = fY
	ks = fZ
N:
	Hd = m.G1
	if Hd == 0 {
		goto ej
	}
	dX = kr
	dY = af
	cN = ik
	dZ = ks
y:
	Hw = m.G1
	if Hw == 0 {
		goto ek
	}
el:
	oC = dX
	kt = dY
	oD = cN
	ku = dZ
ag:
	HE = m.G1
	if HE == 0 {
		goto em
	}
	oG = oC
	oH = kt
	kv = oD
ah:
	HM = m.G1
	if HM == 0 {
		goto en
	}
	xu = oG
eo:
	e = xu
	f = oH
a:
	HU = m.G1
	if HU == 0 {
		goto ep
	}
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	xw = m.G2
	xx = m.G2
	xy = *(*int32)(unsafe.Add(a, uint32(xx)))
	*(*int32)(unsafe.Add(a, uint32(xw))) = xy - 116
	xz = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(xz)))
	xA = *(*int32)(unsafe.Add(a, uint32(j)))
	xB = *(*int32)(unsafe.Add(a, uint32(j)+8))
	xC = *(*int32)(unsafe.Add(a, uint32(j)+12))
	xD = *(*int32)(unsafe.Add(a, uint32(j)+16))
	xE = *(*int32)(unsafe.Add(a, uint32(j)+20))
	xF = *(*int32)(unsafe.Add(a, uint32(j)+24))
	xG = *(*int32)(unsafe.Add(a, uint32(j)+28))
	xH = *(*int32)(unsafe.Add(a, uint32(j)+32))
	xI = *(*int32)(unsafe.Add(a, uint32(j)+36))
	xJ = *(*int32)(unsafe.Add(a, uint32(j)+40))
	xK = *(*int32)(unsafe.Add(a, uint32(j)+44))
	xL = *(*int32)(unsafe.Add(a, uint32(j)+48))
	xM = *(*int32)(unsafe.Add(a, uint32(j)+52))
	xN = *(*int32)(unsafe.Add(a, uint32(j)+56))
	xO = *(*int32)(unsafe.Add(a, uint32(j)+60))
	xP = *(*int32)(unsafe.Add(a, uint32(j)+64))
	xQ = *(*int32)(unsafe.Add(a, uint32(j)+68))
	xR = *(*int32)(unsafe.Add(a, uint32(j)+72))
	xS = *(*int32)(unsafe.Add(a, uint32(j)+76))
	xT = *(*int32)(unsafe.Add(a, uint32(j)+80))
	xU = *(*int32)(unsafe.Add(a, uint32(j)+84))
	xV = *(*int32)(unsafe.Add(a, uint32(j)+88))
	xW = *(*int32)(unsafe.Add(a, uint32(j)+92))
	xX = *(*int32)(unsafe.Add(a, uint32(j)+96))
	xY = *(*int32)(unsafe.Add(a, uint32(j)+100))
	xZ = *(*int32)(unsafe.Add(a, uint32(j)+104))
	x0 = *(*int32)(unsafe.Add(a, uint32(j)+108))
	x1 = *(*int32)(unsafe.Add(a, uint32(j)+112))
	x2 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	oK = xA
	oL = x2
	oM = xB
	f0 = xC
	oN = xD
	oO = xF
	oP = xE
	oQ = xG
	oR = xH
	oS = xI
	oT = xJ
	oU = xL
	oV = xK
	oW = xM
	oX = xN
	oY = xO
	oZ = xP
	o0 = xQ
	o1 = xR
	o2 = xS
	o3 = xT
	o4 = xU
	o5 = xV
	o6 = xW
	o7 = xX
	o8 = xY
	o9 = xZ
	pa = x0
	pb = x1
	goto bl
c:
	HV = m.G2
	HW = *(*int32)(unsafe.Add(a, uint32(HV)))
	*(*int32)(unsafe.Add(a, uint32(HW))) = ab
	HX = m.G2
	HY = m.G2
	HZ = *(*int32)(unsafe.Add(a, uint32(HY)))
	*(*int32)(unsafe.Add(a, uint32(HX))) = HZ + 4
	H0 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(H0)))
	*(*int32)(unsafe.Add(a, uint32(k))) = x
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = F
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = G
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = H
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = J
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = I
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = K
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = L
	*(*int32)(unsafe.Add(a, uint32(k)+60)) = N
	*(*int32)(unsafe.Add(a, uint32(k)+64)) = O
	*(*int32)(unsafe.Add(a, uint32(k)+68)) = P
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = Q
	*(*int32)(unsafe.Add(a, uint32(k)+76)) = R
	*(*int32)(unsafe.Add(a, uint32(k)+80)) = S
	*(*int32)(unsafe.Add(a, uint32(k)+84)) = T
	*(*int32)(unsafe.Add(a, uint32(k)+88)) = U
	*(*int32)(unsafe.Add(a, uint32(k)+92)) = V
	*(*int32)(unsafe.Add(a, uint32(k)+96)) = W
	*(*int32)(unsafe.Add(a, uint32(k)+100)) = X
	*(*int32)(unsafe.Add(a, uint32(k)+104)) = Y
	*(*int32)(unsafe.Add(a, uint32(k)+108)) = Z
	*(*int32)(unsafe.Add(a, uint32(k)+112)) = aa
	H1 = m.G2
	H2 = m.G2
	H3 = *(*int32)(unsafe.Add(a, uint32(H2)))
	*(*int32)(unsafe.Add(a, uint32(H1))) = H3 + 116
	m.StepsLeft = b
	return 0
bm:
	x4 = m.G2
	x5 = m.G2
	x6 = *(*int32)(unsafe.Add(a, uint32(x5)))
	*(*int32)(unsafe.Add(a, uint32(x4))) = x6 - 4
	x7 = m.G2
	x8 = *(*int32)(unsafe.Add(a, uint32(x7)))
	x9 = *(*int32)(unsafe.Add(a, uint32(x8)))
	pc = x9
	goto bn
bo:
	pd = m.G0
	pe = pd - 320
	m.G0 = pe
	pf = pd
	pg = f0 + 60
	ph = f0 - -64
	pi = pe
	pj = f0 + 20
	goto bp
bq:
	pk = *(*int32)(unsafe.Add(a, uint32(bG)))
	db = pk
	cO = base.B2i32(pk == 6)
	goto br
bs:
	if cO != 0 {
		au = bG
		c7 = ck
		fw = b2
		cL = b3
		vv = db
		nJ = eS
		vw = cO
		fx = cl
		eK = cm
		ae = bH
		eL = b4
		eM = b5
		fy = cn
		fz = co
		fA = cp
		dV = cq
		ia = cr
		fB = cs
		fC = ct
		fD = cu
		fE = cv
		fF = cw
		fG = cx
		fH = cy
		fI = cz
		fJ = cA
		fK = cB
		fL = cC
		fM = cD
		fN = cE
		goto dL
	}
	dc = 0
	goto bt
bu:
	switch db {
	case 0:
		fb = bG
		u = ck
		md = b2
		rk = b3
		rl = db
		me = dc
		mf = cO
		rm = cl
		rn = cm
		g = bH
		mg = b4
		mh = b5
		ro = cn
		b8 = co
		rp = cp
		rq = cq
		rr = cr
		rs = cs
		rt = ct
		ru = cu
		rv = cv
		rw = cw
		rx = cx
		ry = cy
		rz = cz
		rA = cA
		rB = cB
		rC = cC
		rD = cD
		rE = cE
		goto b3
	default:
		e = dc
		f = bH
		goto a
	case 4:
		fT = bG
		eQ = b3
		wI = dc
		wJ = cO
		kp = bH
		wK = b4
		wL = b5
		goto ef
	case 5:
		c = bG
		kb = ck
		id = b2
		fP = b3
		vN = db
		vO = dc
		vP = cO
		ie = cl
		nS = cm
		bu = bH
		kc = b4
		kd = b5
		nT = cn
		nU = co
		nV = cp
		nW = cq
		nX = cr
		nY = cs
		nZ = ct
		n0 = cu
		n1 = cv
		n2 = cw
		n3 = cx
		n4 = cy
		n5 = cz
		n6 = cA
		n7 = cB
		n8 = cC
		n9 = cD
		oa = cE
		goto d1
	case 7:
		bt = bG
		bZ = ck
		fs = b2
		b0 = b3
		u4 = db
		nv = dc
		u5 = cO
		dB = cl
		dC = cm
		ah = bH
		c5 = b4
		c6 = b5
		dD = cn
		dE = co
		dF = cp
		dG = cq
		dH = cr
		dI = cs
		dJ = ct
		dK = cu
		dL = cv
		dM = cw
		dN = cx
		dO = cy
		dP = cz
		dQ = cA
		dR = cB
		dS = cC
		dT = cD
		dU = cE
		goto dr
	case 8:
	case 9:
		rg = bG
		i7 = ck
		lL = b2
		i8 = b3
		rh = db
		ri = dc
		i9 = cO
		lM = cl
		lN = cm
		gP = bH
		ja = b4
		jb = b5
		lO = cn
		lP = co
		lQ = cp
		lR = cq
		lS = cr
		lT = cs
		lU = ct
		lV = cu
		lW = cv
		lX = cw
		lY = cx
		lZ = cy
		l4 = cz
		l5 = cA
		l6 = cB
		l7 = cC
		l8 = cD
		l9 = cE
		goto bT
	}
	pl = 0
	pm = base.B2i32(127 < uint32(b2))
	goto bv
bx:
	pp = eT + 4
	yf = *(*int32)(unsafe.Add(a, uint32(pp)))
	il = yf
	eY = pp
	goto by
bz:
	m.StepsLeft = b - 1
	yh = Fn7065(m, il, eU, eV, eW)
	a = m.M
	b = m.StepsLeft
	yi = m.G1
	if yi == 1 {
		x = eT
		y = eU
		z = eV
		A = eW
		B = eX
		C = kw
		D = il
		E = eY
		F = f3
		G = f4
		H = f5
		I = f6
		J = f7
		K = f9
		L = ga
		N = gb
		O = gc
		P = gd
		Q = ge
		R = gf
		S = gg
		T = gh
		U = gi
		V = gj
		W = gk
		X = gl
		Y = gm
		Z = gn
		aa = gp
		ab = 0
		goto c
	}
	gq = yh
	goto bA
bB:
	gr = il
	goto bC
bD:
	if gr != 0 {
		lh = eT
		li = eU
		lj = eV
		lk = eW
		ll = eX
		gO = gq
		lm = gr
		ln = eY
		lo = f3
		i6 = f4
		lp = f5
		lq = f6
		lr = f7
		ls = f8
		lt = f9
		lu = ga
		lv = gb
		lw = gc
		lx = gd
		ly = ge
		lz = gf
		lA = gg
		lB = gh
		lC = gi
		lD = gj
		lE = gk
		lF = gl
		lG = gm
		lH = gn
		lI = gp
		goto ab
	}
	if gq != 0 {
		lh = eT
		li = eU
		lj = eV
		lk = eW
		ll = eX
		gO = gq
		lm = gr
		ln = eY
		lo = f3
		i6 = f4
		lp = f5
		lq = f6
		lr = f7
		ls = f8
		lt = f9
		lu = ga
		lv = gb
		lw = gc
		lx = gd
		ly = ge
		lz = gf
		lA = gg
		lB = gh
		lC = gi
		lD = gj
		lE = gk
		lF = gl
		lG = gm
		lH = gn
		lI = gp
		goto ab
	}
	yl = *(*int32)(unsafe.Add(a, uint32(eY)))
	pr = yl
	goto bE
bG:
	pu = *(*int32)(unsafe.Add(a, uint32(d)))
	dd = pu
	im = base.B2i32(pu == 6)
	goto bH
bI:
	if im != 0 {
		gM = dd
		rb = im
		gN = bI
		goto bN
	}
	yo = base.B2i32(dd != 5)
	if dd != 5 {
		aS = av
		aT = t
		aU = aw
		aV = ax
		bD = d
		ak = dd
		al = yo
		am = ay
		aW = bI
		an = ai
		ao = az
		ap = aA
		aX = aB
		aY = aC
		aZ = aD
		a0 = aj
		a1 = aE
		a2 = aF
		a3 = aG
		a4 = aH
		a5 = aI
		a6 = aJ
		a7 = aK
		a8 = aL
		a9 = aM
		ba = aN
		bb = aO
		bc = aP
		bd = aQ
		be = aR
		goto e
	}
	pv = *(*int32)(unsafe.Add(a, uint32(d+20)))
	yp = base.B2i32(pv == 0)
	if pv == 0 {
		aS = av
		aT = t
		aU = aw
		aV = ax
		bD = d
		ak = dd
		al = yp
		am = ay
		aW = bI
		an = ai
		ao = az
		ap = aA
		aX = aB
		aY = aC
		aZ = aD
		a0 = aj
		a1 = aE
		a2 = aF
		a3 = aG
		a4 = aH
		a5 = aI
		a6 = aJ
		a7 = aK
		a8 = aL
		a9 = aM
		ba = aN
		bb = aO
		bc = aP
		bd = aQ
		be = aR
		goto e
	}
	pw = *(*int32)(unsafe.Add(a, uint32(d+16)))
	yq = base.B2i32(pw != -1)
	if pw != -1 {
		aS = av
		aT = t
		aU = aw
		aV = ax
		bD = d
		ak = dd
		al = yq
		am = ay
		aW = bI
		an = ai
		ao = az
		ap = aA
		aX = aB
		aY = aC
		aZ = aD
		a0 = aj
		a1 = aE
		a2 = aF
		a3 = aG
		a4 = aH
		a5 = aI
		a6 = aJ
		a7 = aK
		a8 = aL
		a9 = aM
		ba = aN
		bb = aO
		bc = aP
		bd = aQ
		be = aR
		goto e
	}
	d0 = 0
	bB = bI
eq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yr = *(*int32)(unsafe.Add(a, uint32(bB)))
	switch yr {
	case 0:
		goto er
	case 1, 2:
		goto es
	default:
		de = d0
	case 5:
		goto et
	case 6:
		goto eu
	case 7:
		goto ev
	case 8:
		ky = 4
		goto O
	}
z:
	df = de
P:
	if df == 0 {
		goto ai
	}
	yD = *(*int32)(unsafe.Add(a, uint32(df+4)))
	yE = int32(*(*uint8)(unsafe.Add(a, uint32(yD))))
	if yE == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(d+32))) = df
ai:
	py = *(*int32)(unsafe.Add(a, uint32(d+12)))
	pz = base.B2i32(1 < py)
	if 1 < py {
		aS = av
		aT = t
		aU = aw
		aV = ax
		bD = d
		ak = df
		al = pz
		am = ay
		aW = bI
		an = ai
		ao = az
		ap = aA
		aX = aB
		aY = aC
		aZ = aD
		a0 = aj
		a1 = aE
		a2 = aF
		a3 = aG
		a4 = aH
		a5 = aI
		a6 = aJ
		a7 = aK
		a8 = aL
		a9 = aM
		ba = aN
		bb = aO
		bc = aP
		bd = aQ
		be = aR
		goto e
	}
	if aj != 0 {
		aS = av
		aT = t
		aU = aw
		aV = ax
		bD = d
		ak = df
		al = pz
		am = ay
		aW = bI
		an = ai
		ao = az
		ap = aA
		aX = aB
		aY = aC
		aZ = aD
		a0 = aj
		a1 = aE
		a2 = aF
		a3 = aG
		a4 = aH
		a5 = aI
		a6 = aJ
		a7 = aK
		a8 = aL
		a9 = aM
		ba = aN
		bb = aO
		bc = aP
		bd = aQ
		be = aR
		goto e
	}
	kz = *(*int32)(unsafe.Add(a, uint32(d+8)))
	pA = *(*int32)(unsafe.Add(a, uint32(kz)))
	yF = base.B2i32(4 < uint32(pA))
	if 4 < uint32(pA) {
		aS = av
		aT = t
		aU = aw
		aV = ax
		bD = d
		ak = kz
		al = yF
		am = ay
		aW = bI
		an = ai
		ao = az
		ap = aA
		aX = aB
		aY = aC
		aZ = aD
		a0 = aj
		a1 = aE
		a2 = aF
		a3 = aG
		a4 = aH
		a5 = aI
		a6 = aJ
		a7 = aK
		a8 = aL
		a9 = aM
		ba = aN
		bb = aO
		bc = aP
		bd = aQ
		be = aR
		goto e
	}
	d1 = 0
	bJ = kz
ew:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yG = *(*int32)(unsafe.Add(a, uint32(bJ)))
	switch yG {
	case 0:
		goto ex
	case 1, 2:
		goto ey
	default:
		d2 = d1
	case 5:
		goto ez
	case 6:
		goto eA
	case 7:
		goto eB
	case 8:
		kB = 4
		goto Q
	}
A:
	d3 = d2
aj:
	yQ = base.B2i32(d3 == 0)
	if d3 == 0 {
		aS = av
		aT = t
		aU = aw
		aV = ax
		bD = d
		ak = d3
		al = yQ
		am = ay
		aW = bI
		an = ai
		ao = az
		ap = aA
		aX = aB
		aY = aC
		aZ = aD
		a0 = aj
		a1 = aE
		a2 = aF
		a3 = aG
		a4 = aH
		a5 = aI
		a6 = aJ
		a7 = aK
		a8 = aL
		a9 = aM
		ba = aN
		bb = aO
		bc = aP
		bd = aQ
		be = aR
		goto e
	}
	d4 = 0
	bK = bI
eC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yR = *(*int32)(unsafe.Add(a, uint32(bK)))
	switch yR {
	case 0:
		goto eD
	case 1, 2:
		goto eE
	default:
		d5 = d4
	case 5:
		goto eF
	case 6:
		goto eG
	case 7:
		goto eH
	case 8:
		kD = 4
		goto R
	}
B:
	eZ = d5
ak:
	pD = base.B2i32(eZ == 0)
	if eZ == 0 {
		aS = av
		aT = t
		aU = aw
		aV = ax
		bD = d
		ak = d3
		al = pD
		am = ay
		aW = eZ
		an = ai
		ao = az
		ap = aA
		aX = aB
		aY = aC
		aZ = aD
		a0 = aj
		a1 = aE
		a2 = aF
		a3 = aG
		a4 = aH
		a5 = aI
		a6 = aJ
		a7 = aK
		a8 = aL
		a9 = aM
		ba = aN
		bb = aO
		bc = aP
		bd = aQ
		be = aR
		goto e
	}
	gs = d3
	kE = pD
	gt = eZ
	goto bJ
O:
	yC = *(*int32)(unsafe.Add(a, uint32(bB+ky)))
	bB = yC
	goto eq
al:
	ky = 8
	goto O
ev:
	yB = *(*int32)(unsafe.Add(a, uint32(bB+4)))
	if yB == 1024 {
		goto al
	}
	de = d0
	goto z
eI:
	kx = t + 52
	yx = *(*int32)(unsafe.Add(a, uint32(kx)))
	yy = *(*int32)(unsafe.Add(a, uint32(bB+16)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = yy
	yz = *(*int32)(unsafe.Add(a, uint32(bB+24)))
	m.StepsLeft = b - 1
	yA = Fn7073(m, yz, 1, t)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(kx))) = yx
	df = yA
	goto P
es:
	de = 0
	goto z
eu:
	px = *(*int32)(unsafe.Add(a, uint32(bB+8)))
	if base.I32_popcnt(px) != 1 {
		de = d0
		goto z
	}
	switch base.I32_ctz(px) {
	case 0, 2, 3:
		ky = 24
		goto O
	case 1:
		goto eI
	default:
		de = d0
		goto z
	}
et:
	yw = *(*int32)(unsafe.Add(a, uint32(bB+12)))
	if yw <= 0 {
		de = d0
		goto z
	}
	goto al
er:
	ys = *(*int32)(unsafe.Add(a, uint32(bB+8)))
	yt = *(*int32)(unsafe.Add(a, uint32(bB+4)))
	if uint32(ys) <= uint32(yt) {
		de = d0
		goto z
	}
	yu = int32(*(*uint8)(unsafe.Add(a, uint32(bB+12))))
	if yu&1 != 0 {
		goto eJ
	}
	yv = int32(*(*uint8)(unsafe.Add(a, uint32(t+52))))
	if yv&1 != 0 {
		de = d0
		goto z
	}
	df = bB
	goto P
eJ:
	df = bB
	goto P
Q:
	yP = *(*int32)(unsafe.Add(a, uint32(bJ+kB)))
	bJ = yP
	goto ew
am:
	kB = 8
	goto Q
eB:
	yO = *(*int32)(unsafe.Add(a, uint32(bJ+4)))
	if yO == 1024 {
		goto am
	}
	d2 = d1
	goto A
eK:
	kA = t + 52
	yK = *(*int32)(unsafe.Add(a, uint32(kA)))
	yL = *(*int32)(unsafe.Add(a, uint32(bJ+16)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = yL
	yM = *(*int32)(unsafe.Add(a, uint32(bJ+24)))
	m.StepsLeft = b - 1
	yN = Fn7073(m, yM, d1, t)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(kA))) = yK
	d3 = yN
	goto aj
ey:
	d2 = bJ
	goto A
eA:
	pB = *(*int32)(unsafe.Add(a, uint32(bJ+8)))
	if base.I32_popcnt(pB) != 1 {
		d2 = d1
		goto A
	}
	switch base.I32_ctz(pB) {
	case 0, 2, 3:
		kB = 24
		goto Q
	case 1:
		goto eK
	default:
		d2 = d1
		goto A
	}
ez:
	yJ = *(*int32)(unsafe.Add(a, uint32(bJ+12)))
	if yJ <= 0 {
		d2 = d1
		goto A
	}
	goto am
ex:
	yH = *(*int32)(unsafe.Add(a, uint32(bJ+8)))
	yI = *(*int32)(unsafe.Add(a, uint32(bJ+4)))
	if uint32(yH) <= uint32(yI) {
		d2 = d1
		goto A
	}
	d3 = bJ
	goto aj
R:
	y0 = *(*int32)(unsafe.Add(a, uint32(bK+kD)))
	bK = y0
	goto eC
an:
	kD = 8
	goto R
eH:
	yZ = *(*int32)(unsafe.Add(a, uint32(bK+4)))
	if yZ == 1024 {
		goto an
	}
	d5 = d4
	goto B
eL:
	kC = t + 52
	yV = *(*int32)(unsafe.Add(a, uint32(kC)))
	yW = *(*int32)(unsafe.Add(a, uint32(bK+16)))
	*(*int32)(unsafe.Add(a, uint32(kC))) = yW
	yX = *(*int32)(unsafe.Add(a, uint32(bK+24)))
	m.StepsLeft = b - 1
	yY = Fn7073(m, yX, d4, t)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(kC))) = yV
	eZ = yY
	goto ak
eE:
	d5 = bK
	goto B
eG:
	pC = *(*int32)(unsafe.Add(a, uint32(bK+8)))
	if base.I32_popcnt(pC) != 1 {
		d5 = d4
		goto B
	}
	switch base.I32_ctz(pC) {
	case 0, 2, 3:
		kD = 24
		goto R
	case 1:
		goto eL
	default:
		d5 = d4
		goto B
	}
eF:
	yU = *(*int32)(unsafe.Add(a, uint32(bK+12)))
	if yU <= 0 {
		d5 = d4
		goto B
	}
	goto an
eD:
	yS = *(*int32)(unsafe.Add(a, uint32(bK+8)))
	yT = *(*int32)(unsafe.Add(a, uint32(bK+4)))
	if uint32(yS) <= uint32(yT) {
		d5 = d4
		goto B
	}
	eZ = bK
	goto ak
bK:
	d6 = 0
	y2 = m.G1
	if y2 == 2 {
		goto eM
	}
	pE = d6
	in = gt
	e0 = t
	kF = gs
	pF = d6
	pG = d6
	pH = d6
	kG = d6
	kH = d6
eN:
	zg = m.G1
	if zg == 2 {
		goto eO
	}
	cQ = d6
eP:
	zn = m.G1
	if zn == 0 {
		goto eQ
	}
	kI = pF
eR:
	zp = m.G1
	if zp == 0 {
		goto eS
	}
	d8 = pE
	io = in
	d9 = kF
	kK = kI
	ip = pG
	dg = pH
	gy = kG
eT:
	zw = m.G1
	if zw == 0 {
		goto eU
	}
	iq = io
	ir = kK
eV:
	zA = m.G1
	if zA == 0 {
		goto eW
	}
	pN = d8
	gz = iq
	gA = d9
	e1 = ir
eX:
	b6 = pN
	pO = e0
	pP = ip
	is = dg
eY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zC = m.G1
	if zC == 0 {
		goto eZ
	}
	it = pO
	gB = pP
e0:
	zE = m.G1
	if zE == 0 {
		goto e1
	}
	iu = it
e2:
	zG = m.G1
	if zG == 0 {
		goto e3
	}
	iv = iu
	gC = gB
e4:
	zJ = m.G1
	pS = 0
	if base.B2i32(zJ == pS)|base.B2i32(cQ == pS) != 0 {
		goto e5
	}
	iw = iv
e6:
	zM = m.G1
	if zM == 0 {
		goto e7
	}
	pT = iw
	pU = gC
e8:
	zO = m.G1
	if zO == 0 {
		goto e9
	}
	ix = pT
	gD = pU
fa:
	zQ = m.G1
	if base.B2i32(zQ == 0)|base.B2i32(cQ == 1) != 0 {
		goto fb
	}
	iy = ix
fc:
	zT = m.G1
	if zT == 0 {
		goto fd
	}
	gE = iy
	e2 = gD
G:
	zV = m.G1
	if zV == 0 {
		goto fe
	}
	pY = b6
	pZ = gE
	kM = is
ff:
	zW = m.G1
	if zW == 0 {
		r = kM
		goto b
	}
	iA = pY
	kN = gz
	kO = pZ
	kP = gA
	p0 = e1
	p1 = e2
	kQ = kM
fg:
	zX = m.G1
	if zX == 0 {
		goto fh
	}
	p2 = kN
	iB = kO
	iC = kP
	iD = p0
	iE = p1
fi:
	p3 = iA
	cS = p2
	kR = kQ
	kS = gy
fj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zY = m.G1
	if zY == 0 {
		goto fk
	}
	kT = p3
fl:
	z0 = m.G1
	if z0 == 0 {
		goto fm
	}
	iF = kT
	gF = kS
fn:
	z3 = m.G1
	if base.B2i32(z3 == 0)|base.B2i32(cQ == 2) != 0 {
		goto fo
	}
	iG = iF
fp:
	z6 = m.G1
	if iG != 0 {
		goto fq
	}
	p5 = 1
fr:
	if p5 == 0 {
		iI = iG
		gG = gF
		goto S
	}
	p6 = iG
	p7 = gF
fs:
	z7 = m.G1
	if z7 == 0 {
		goto ft
	}
	iI = p6
	gG = p7
S:
	Ab = m.G1
	if Ab == 0 {
		goto fu
	}
	qa = iI
	qb = cS
	kW = kR
fv:
	Ac = m.G1
	if Ac == 0 {
		r = kW
		goto b
	}
	gH = qa
	qc = qb
	qd = iB
	e3 = iC
	qe = iD
	qf = iE
	qg = kW
	qh = gG
fw:
	Ad = m.G1
	if Ad == 0 {
		goto fx
	}
	e4 = gH
	qq = qc
	iL = qd
	ag = e3
	qr = qe
	iM = qf
	dh = qg
	e5 = qh
fy:
	Ak = m.G1
	if Ak == 0 {
		goto fz
	}
	ea = qq
	di = qr
fA:
	Al = m.G1
	if Al == 0 {
		goto fB
	}
	cH = e4
	iN = iL
	e6 = iM
fC:
	Ap = m.G1
	if Ap == 0 {
		goto fD
	}
	iO = iN
fE:
	Ar = m.G1
	if base.B2i32(Ar == 0)|base.B2i32(cQ == 3) != 0 {
		goto fF
	}
	iP = ea
fG:
	Au = m.G1
	if Au == 0 {
		goto fH
	}
	iQ = iP
	qy = iO
fI:
	Aw = m.G1
	if Aw == 0 {
		goto fJ
	}
	iR = qy
	gI = dh
fK:
	Az = m.G1
	if base.B2i32(Az == 0)|base.B2i32(cQ == 4) != 0 {
		goto fL
	}
	iS = iQ
fM:
	AC = m.G1
	if AC == 0 {
		goto fN
	}
	iT = iR
fO:
	AE = m.G1
	if base.B2i32(AE == 0)|base.B2i32(cQ == 5) != 0 {
		goto fP
	}
	kY = cH
fQ:
	AH = m.G1
	if AH == 0 {
		goto fR
	}
	qA = kY
	gJ = iS
	kZ = iT
	qB = e6
	k0 = gI
fS:
	AI = m.G1
	if AI == 0 {
		goto fT
	}
	iU = qA
	iV = kZ
	eb = di
	iW = qB
fU:
	AL = m.G1
	if base.B2i32(AL == 0)|base.B2i32(cQ == 6) != 0 {
		goto fV
	}
	bL = k0
fW:
	AO = m.G1
	if AO == 0 {
		goto fX
	}
	e7 = iU
	iX = gJ
fY:
	AQ = m.G1
	if AQ == 0 {
		goto fZ
	}
	iY = iX
f0:
	AS = m.G1
	if base.B2i32(AS == 0)|base.B2i32(cQ == 7) != 0 {
		goto f1
	}
	e8 = e7
f2:
	AV = m.G1
	if AV == 0 {
		goto f3
	}
	qF = iY
f4:
	k2 = e8
	k3 = qF
ao:
	AX = m.G1
	if AX == 0 {
		goto f5
	}
	qN = k2
	qO = k3
f6:
	A1 = m.G1
	if A1 == 0 {
		goto f7
	}
	qQ = qO
	qR = kH
f8:
	i1 = qN
	i2 = qQ
	i3 = eb
	i4 = qR
T:
	A3 = m.G1
	if A3 == 0 {
		goto f9
	}
	qT = i1
	la = i2
	qU = i3
	gL = bL
ga:
	A5 = m.G1
	if A5 == 0 {
		goto gb
	}
gc:
	r = gL
b:
	Ba = m.G1
	if Ba == 0 {
		bC = r
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	q1 = 1
	Bk = m.G1
	if Bk == q1 {
		x = av
		y = t
		z = aw
		A = ax
		B = d
		C = gs
		D = kE
		E = ay
		F = gt
		G = ai
		H = az
		I = aA
		J = aB
		K = aD
		L = aj
		N = aE
		O = aF
		P = aG
		Q = aH
		R = aI
		S = aJ
		T = aK
		U = aL
		V = aM
		W = aN
		X = aO
		Y = aP
		Z = aQ
		aa = aR
		ab = q1
		goto c
	}
	i5 = bC
	goto bL
eM:
	y3 = m.G2
	y4 = m.G2
	y5 = *(*int32)(unsafe.Add(a, uint32(y4)))
	*(*int32)(unsafe.Add(a, uint32(y3))) = y5 - 36
	y6 = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(y6)))
	y7 = *(*int32)(unsafe.Add(a, uint32(cP)))
	y8 = *(*int32)(unsafe.Add(a, uint32(cP)+8))
	y9 = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	za = *(*int32)(unsafe.Add(a, uint32(cP)+16))
	zb = *(*int32)(unsafe.Add(a, uint32(cP)+20))
	zc = *(*int32)(unsafe.Add(a, uint32(cP)+24))
	zd = *(*int32)(unsafe.Add(a, uint32(cP)+28))
	ze = *(*int32)(unsafe.Add(a, uint32(cP)+32))
	zf = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	pE = y9
	in = zf
	e0 = y8
	kF = y7
	pF = za
	pG = zb
	pH = zc
	kG = zd
	kH = ze
	goto eN
x:
	Bb = m.G2
	Bc = *(*int32)(unsafe.Add(a, uint32(Bb)))
	*(*int32)(unsafe.Add(a, uint32(Bc))) = dr
	Bd = m.G2
	Be = m.G2
	Bf = *(*int32)(unsafe.Add(a, uint32(Be)))
	*(*int32)(unsafe.Add(a, uint32(Bd))) = Bf + 4
	Bg = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(Bg)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = dm
	*(*int32)(unsafe.Add(a, uint32(cT)+4)) = dk
	*(*int32)(unsafe.Add(a, uint32(cT)+8)) = dl
	*(*int32)(unsafe.Add(a, uint32(cT)+12)) = dj
	*(*int32)(unsafe.Add(a, uint32(cT)+16)) = dn
	*(*int32)(unsafe.Add(a, uint32(cT)+20)) = do
	*(*int32)(unsafe.Add(a, uint32(cT)+24)) = dp
	*(*int32)(unsafe.Add(a, uint32(cT)+28)) = dq
	*(*int32)(unsafe.Add(a, uint32(cT)+32)) = kH
	Bh = m.G2
	Bi = m.G2
	Bj = *(*int32)(unsafe.Add(a, uint32(Bi)))
	*(*int32)(unsafe.Add(a, uint32(Bh))) = Bj + 36
	bC = 0
	goto d
eO:
	zh = m.G2
	zi = m.G2
	zj = *(*int32)(unsafe.Add(a, uint32(zi)))
	*(*int32)(unsafe.Add(a, uint32(zh))) = zj - 4
	zk = m.G2
	zl = *(*int32)(unsafe.Add(a, uint32(zk)))
	zm = *(*int32)(unsafe.Add(a, uint32(zl)))
	cQ = zm
	goto eP
eQ:
	zo = *(*int32)(unsafe.Add(a, uint32(in)))
	kI = zo
	goto eR
eS:
	gu = in
	gv = kF
	gw = kI
	kJ = kG
	cF = gu
	cG = gv
	cR = gw
	pI = kJ
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d7 = 0
	gx = *(*int32)(unsafe.Add(a, uint32(cG)))
	switch gx {
	case 0:
		e4 = cG
		qq = cF
		iL = e0
		ag = cF
		qr = gx
		iM = cR
		dh = d7
		e5 = pI
		goto fy
	case 1:
		goto gd
	case 2:
		goto ge
	default:
		r = d7
		goto b
	}
gf:
	d8 = cG
	io = cR - 1
	d9 = cF
	kK = gx
	ip = cR
	dg = d7
	gy = pM
	goto eT
gd:
	pM = base.B2i32(cR == 0)
	if cR == 0 {
		gu = cG
		gv = cF
		gw = gx
		kJ = pM
		cF = gu
		cG = gv
		cR = gw
		pI = kJ
		goto ap
	}
	goto gf
ge:
	if uint32(cR) < 2 {
		gu = cG
		gv = cF
		gw = gx
		cF = gu
		cG = gv
		cR = gw
		goto ap
	}
	if cR != 2 {
		r = d7
		goto b
	}
	pJ = 4
	zq = *(*int32)(unsafe.Add(a, uint32(cF+pJ)))
	zr = *(*int32)(unsafe.Add(a, uint32(cG+pJ)))
	if zq != zr {
		r = d7
		goto b
	}
	pK = 8
	zs = *(*int32)(unsafe.Add(a, uint32(cF+pK)))
	zt = *(*int32)(unsafe.Add(a, uint32(cG+pK)))
	if zs == zt {
		r = d7
		goto b
	}
	pL = 12
	zu = *(*int32)(unsafe.Add(a, uint32(cF+pL)))
	zv = *(*int32)(unsafe.Add(a, uint32(cG+pL)))
	if zu != zv {
		r = d7
		goto b
	}
	bC = 1
	goto d
eU:
	switch io {
	case 0:
		gH = d8
		qc = io
		qd = e0
		e3 = d9
		qe = kK
		qf = ip
		qg = dg
		qh = gy
		goto fw
	case 1:
	default:
		r = dg
		goto b
	}
	zx = *(*int32)(unsafe.Add(a, uint32(d9+4)))
	if zx != 12 {
		r = dg
		goto b
	}
	zy = *(*int32)(unsafe.Add(a, uint32(d9+8)))
	zz = *(*int32)(unsafe.Add(a, uint32(d8+40)))
	iq = zz
	ir = zy
	goto eV
eW:
	if ir != 0 {
		iA = d8
		kN = iq
		kO = e0
		kP = d9
		p0 = ir
		p1 = ip
		kQ = dg
		goto fg
	}
	if iq != 0 {
		r = dg
		goto b
	}
	zB = int32(*(*uint8)(unsafe.Add(a, uint32(d8+4))))
	if zB&1 != 0 {
		r = dg
		goto b
	}
	pN = 0
	gz = d8 + 8
	gA = d9 + 12
	e1 = e0 + 60
	goto eX
eZ:
	zD = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b6)>>3)+gz))))
	pQ = b6 & 7
	it = base.B2i32(int32(uint32(zD)>>(uint(pQ)%32))&1 == 0)
	gB = pQ
	goto e0
e1:
	if it != 0 {
		gE = it
		e2 = gB
		goto G
	}
	zF = *(*int32)(unsafe.Add(a, uint32(gA)))
	iu = base.B2i32(zF == 0)
	goto e2
e3:
	if iu != 0 {
		pT = iu
		pU = gB
		goto e8
	}
	zH = base.B2i32(127 < uint32(b6))
	if 127 < uint32(b6) {
		gE = zH
		e2 = gB
		goto G
	}
	pR = *(*int32)(unsafe.Add(a, uint32(e1)))
	zI = *(*int32)(unsafe.Add(a, uint32(pR+48)))
	iv = zI
	gC = pR
	goto e4
e5:
	m.StepsLeft = b - 1
	zK = m.T0[iv].(func(*base.Module, int32, int32, int32) int32)(m, b6, 12, gC)
	a = m.M
	b = m.StepsLeft
	zL = m.G1
	if zL == 1 {
		dj = b6
		dk = gz
		dl = iv
		dm = gA
		dn = e1
		do = gC
		dp = is
		dq = gy
		dr = 0
		goto x
	}
	iw = zK
	goto e6
e7:
	zN = base.B2i32(iw == 0)
	if iw == 0 {
		gE = zN
		e2 = gC
		goto G
	}
	bC = 0
	goto d
e9:
	pV = *(*int32)(unsafe.Add(a, uint32(e1)))
	zP = *(*int32)(unsafe.Add(a, uint32(pV+48)))
	ix = zP
	gD = pV
	goto fa
fb:
	m.StepsLeft = b - 1
	zR = m.T0[ix].(func(*base.Module, int32, int32, int32) int32)(m, b6, 12, gD)
	a = m.M
	b = m.StepsLeft
	pW = 1
	zS = m.G1
	if zS == pW {
		dj = b6
		dk = gz
		dl = ix
		dm = gA
		dn = e1
		do = gD
		dp = is
		dq = gy
		dr = pW
		goto x
	}
	iy = zR
	goto fc
fd:
	zU = base.B2i32(iy == 0)
	if iy == 0 {
		gE = zU
		e2 = gD
		goto G
	}
	bC = 0
	goto d
fe:
	kL = 1
	iz = b6 + kL
	pX = base.B2i32(iz != 256)
	if iz != 256 {
		b6 = iz
		pO = pX
		pP = e2
		is = kL
		goto eY
	}
	pY = iz
	pZ = pX
	kM = kL
	goto ff
fh:
	if kN != 0 {
		r = kQ
		goto b
	}
	p2 = 0
	iB = kO + 60
	iC = kP + 12
	iD = iA + 8
	iE = iA + 4
	goto fi
fk:
	zZ = *(*int32)(unsafe.Add(a, uint32(iC)))
	kT = base.B2i32(zZ == 0)
	goto fl
fm:
	if kT == 0 {
		goto gg
	}
gh:
	p4 = *(*int32)(unsafe.Add(a, uint32(iB)))
	z2 = *(*int32)(unsafe.Add(a, uint32(p4+48)))
	iF = p4
	gF = z2
	goto fn
gg:
	z1 = base.B2i32(127 < uint32(cS))
	if 127 < uint32(cS) {
		p6 = z1
		p7 = kS
		goto fs
	}
	goto gh
fo:
	m.StepsLeft = b - 1
	z4 = m.T0[gF].(func(*base.Module, int32, int32, int32) int32)(m, cS, 12, iF)
	a = m.M
	b = m.StepsLeft
	z5 = m.G1
	if z5 == 1 {
		dj = iF
		dk = cS
		dl = iB
		dm = iC
		dn = iD
		do = iE
		dp = kR
		dq = gF
		dr = 2
		goto x
	}
	iG = z4
	goto fp
fq:
	p5 = z6
	goto fr
ft:
	z8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cS)>>3)+iD))))
	p8 = 1
	iH = z8 & (p8 << (uint(cS&7) % 32))
	z9 = int32(*(*uint8)(unsafe.Add(a, uint32(iE))))
	kU = z9 & p8
	if kU == 0 {
		goto gi
	}
	if iH != 0 {
		iI = iH
		gG = kU
		goto S
	}
	bC = 0
	goto d
gi:
	Aa = base.B2i32(iH == 0)
	if iH == 0 {
		iI = Aa
		gG = kU
		goto S
	}
	bC = 0
	goto d
fu:
	kV = 1
	iJ = cS + kV
	p9 = base.B2i32(iJ != 256)
	if iJ != 256 {
		p3 = p9
		cS = iJ
		kR = kV
		kS = gG
		goto fj
	}
	qa = p9
	qb = iJ
	kW = kV
	goto fv
fx:
	qi = 8
	qj = 0
	qk = *(*int32)(unsafe.Add(a, uint32(gH+4)))
	iK = qj
gj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ql = int32(1) << (uint(iK&7) % 32)
	qm = int32(uint32(iK) >> 3)
	Ae = int32(*(*uint8)(unsafe.Add(a, uint32(gH+qi+qm))))
	if base.B2i32(ql&Ae == 0) == base.B2i32(qk&1 == qj) {
		goto aq
	}
	Af = int32(*(*uint8)(unsafe.Add(a, uint32(qm+(e3+qi)))))
	kX = 0
	Ag = int32(*(*uint8)(unsafe.Add(a, uint32(e3+4))))
	if base.B2i32(Af&ql == kX)^base.B2i32(Ag&1 == kX) == kX {
		goto aq
	}
	bC = 0
	goto d
gk:
	Ah = *(*int32)(unsafe.Add(a, uint32(gH+40)))
	if Ah == 0 {
		goto gl
	}
gm:
	Ai = *(*int32)(unsafe.Add(a, uint32(e3+40)))
	if Ai == 0 {
		goto gn
	}
gp:
	bC = 0
	goto d
aq:
	qn = iK + 1
	if qn != 256 {
		iK = qn
		goto gj
	}
	goto gk
gl:
	qo = 1
	if qk&qo == 0 {
		r = qo
		goto b
	}
	goto gm
gn:
	qp = 1
	Aj = int32(*(*uint8)(unsafe.Add(a, uint32(e3+4))))
	if Aj&qp == 0 {
		r = qp
		goto b
	}
	goto gp
fz:
	qs = *(*int32)(unsafe.Add(a, uint32(e4+4)))
	qt = *(*int32)(unsafe.Add(a, uint32(e4+8)))
	if qs == qt {
		r = dh
		goto b
	}
	ea = qs
	di = qt
	goto fA
fB:
	switch iM {
	case 0:
		qT = e4
		la = ea
		qU = di
		gL = dh
		goto ga
	case 1:
		qA = e4
		gJ = ea
		kZ = iL
		qB = iM
		k0 = dh
		goto fS
	case 2:
	default:
		r = dh
		goto b
	}
	Am = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	if Am != 12 {
		r = dh
		goto b
	}
	qu = iL + 60
	An = *(*int32)(unsafe.Add(a, uint32(qu)))
	Ao = *(*int32)(unsafe.Add(a, uint32(ag+12)))
	cH = An
	iN = base.B2i32(Ao == 0)
	e6 = qu
	goto fC
fD:
	if iN != 0 {
		iQ = ea
		qy = iN
		goto fI
	}
	Aq = *(*int32)(unsafe.Add(a, uint32(cH+20)))
	iO = Aq
	goto fE
fF:
	m.StepsLeft = b - 1
	As = m.T0[iO].(func(*base.Module, int32, int32, int32) int32)(m, ea, di, cH)
	a = m.M
	b = m.StepsLeft
	At = m.G1
	if At == 1 {
		dj = cH
		dk = ea
		dl = iO
		dm = ag
		dn = di
		do = e6
		dp = dh
		dq = e5
		dr = 3
		goto x
	}
	iP = As
	goto fG
fH:
	if uint32(iP) <= 127 {
		goto gq
	}
	qw = 0
gr:
	qx = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	if qw != 0 {
		r = qx
		goto b
	}
	bC = base.B2i32(qx == 0)
	goto d
gq:
	qv = 1
	Av = int32(*(*uint16)(unsafe.Add(a, uint32(iP<<(uint(qv)%32))+uint32(_consts[59]))))
	qw = int32(uint32(Av)>>12) & qv
	goto gr
fJ:
	Ax = *(*int32)(unsafe.Add(a, uint32(cH+48)))
	Ay = *(*int32)(unsafe.Add(a, uint32(cH+20)))
	iR = Ay
	gI = Ax
	goto fK
fL:
	m.StepsLeft = b - 1
	AA = m.T0[iR].(func(*base.Module, int32, int32, int32) int32)(m, iQ, di, cH)
	a = m.M
	b = m.StepsLeft
	AB = m.G1
	if AB == 1 {
		dj = cH
		dk = iQ
		dl = iR
		dm = ag
		dn = di
		do = e6
		dp = gI
		dq = e5
		dr = 4
		goto x
	}
	iS = AA
	goto fM
fN:
	AD = *(*int32)(unsafe.Add(a, uint32(e6)))
	iT = AD
	goto fO
fP:
	m.StepsLeft = b - 1
	AF = m.T0[gI].(func(*base.Module, int32, int32, int32) int32)(m, iS, 12, iT)
	a = m.M
	b = m.StepsLeft
	AG = m.G1
	if AG == 1 {
		dj = cH
		dk = iS
		dl = iT
		dm = ag
		dn = di
		do = e6
		dp = gI
		dq = e5
		dr = 5
		goto x
	}
	kY = AF
	goto fQ
fR:
	qz = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	if kY != 0 {
		r = qz
		goto b
	}
	bC = base.B2i32(qz == 0)
	goto d
fT:
	qC = kZ + 60
	k1 = *(*int32)(unsafe.Add(a, uint32(qC)))
	AJ = *(*int32)(unsafe.Add(a, uint32(k1+8)))
	AK = *(*int32)(unsafe.Add(a, uint32(k1+20)))
	iU = k1
	iV = AJ + gJ
	eb = qC
	iW = AK
	goto fU
fV:
	m.StepsLeft = b - 1
	AM = m.T0[iW].(func(*base.Module, int32, int32, int32) int32)(m, gJ, iV, iU)
	a = m.M
	b = m.StepsLeft
	AN = m.G1
	if AN == 1 {
		dj = iU
		dk = gJ
		dl = iV
		dm = ag
		dn = eb
		do = iW
		dp = k0
		dq = e5
		dr = 6
		goto x
	}
	bL = AM
	goto fW
fX:
	qD = *(*int32)(unsafe.Add(a, uint32(eb)))
	AP = *(*int32)(unsafe.Add(a, uint32(qD+12)))
	e7 = qD
	iX = base.B2i32(1 < AP)
	goto fY
fZ:
	if iX != 0 {
		k2 = e7
		k3 = iX
		goto ao
	}
	AR = *(*int32)(unsafe.Add(a, uint32(e7+24)))
	iY = AR
	goto f0
f1:
	m.StepsLeft = b - 1
	AT = m.T0[iY].(func(*base.Module, int32, int32) int32)(m, bL, e7)
	a = m.M
	b = m.StepsLeft
	AU = m.G1
	if AU == 1 {
		dj = e7
		dk = iY
		dl = iV
		dm = ag
		dn = eb
		do = iW
		dp = bL
		dq = e5
		dr = 7
		goto x
	}
	e8 = AT
	goto f2
f3:
	AW = base.B2i32(255 < uint32(bL))
	if 255 < uint32(bL) {
		k2 = e8
		k3 = AW
		goto ao
	}
	qE = base.B2i32(e8 < 2)
	if e8 < 2 {
		qN = e8
		qO = qE
		goto f6
	}
	qF = qE
	goto f4
f5:
	qG = ag + 40
	k4 = *(*int32)(unsafe.Add(a, uint32(qG)))
	if k4 == 0 {
		goto gs
	}
	qH = *(*int32)(unsafe.Add(a, uint32(k4)))
	qI = qH + 4
	k5 = 0
	iZ = *(*int32)(unsafe.Add(a, uint32(qH)))
	if iZ != 0 {
		goto gt
	}
	e9 = k5
	k9 = eb
gu:
	A0 = base.B2i32(uint32(iZ) <= uint32(e9))
	if uint32(iZ) <= uint32(e9) {
		i1 = e9
		i2 = A0
		i3 = k9
		i4 = k5
		goto T
	}
	qM = *(*int32)(unsafe.Add(a, uint32(qI+e9<<3)))
	i1 = e9
	i2 = qM
	i3 = k9
	i4 = base.B2i32(uint32(qM) <= uint32(bL))
	goto T
gs:
	i1 = k4
	i2 = qG
	i3 = eb
	i4 = 0
	goto T
gt:
	k6 = k5
	k7 = iZ
gv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qJ = k6 + k7
	qK = 1
	qL = int32(uint32(qJ) >> (uint(qK) % 32))
	k8 = *(*int32)(unsafe.Add(a, uint32(qJ<<2|4+qI)))
	AY = base.B2i32(uint32(k8) < uint32(bL))
	if uint32(k8) < uint32(bL) {
		goto gw
	}
	gK = k6
gx:
	if uint32(k8) < uint32(bL) {
		goto gy
	}
	i0 = qL
gz:
	AZ = base.B2i32(uint32(gK) < uint32(i0))
	if uint32(gK) < uint32(i0) {
		k6 = gK
		k7 = i0
		goto gv
	}
	e9 = gK
	k9 = AZ
	goto gu
gw:
	gK = qL + qK
	goto gx
gy:
	i0 = k7
	goto gz
f7:
	A2 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bL)>>3)+ag+8))))
	qP = int32(uint32(A2) >> (uint(bL&7) % 32))
	qQ = qP
	qR = qP & 1
	goto f8
f9:
	A4 = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	qS = 1
	bC = i4 ^ A4&qS ^ qS
	goto d
gb:
	A6 = int32(*(*uint8)(unsafe.Add(a, uint32(qT+12))))
	if A6&2 != 0 {
		r = gL
		goto b
	}
	A7 = int32(*(*uint8)(unsafe.Add(a, uint32(ag+12))))
	if A7&2 != 0 {
		r = gL
		goto b
	}
	lb = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	qV = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	if lb == qV {
		r = gL
		goto b
	}
	qW = qU - la
	qX = qV - lb
	if uint32(qW) < uint32(qX) {
		goto gA
	}
	qY = qX
gB:
	lc = lb
	ld = la
	qZ = qY
gC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A8 = int32(*(*uint8)(unsafe.Add(a, uint32(lc))))
	A9 = int32(*(*uint8)(unsafe.Add(a, uint32(ld))))
	if A8 != A9 {
		bC = 1
		goto d
	}
	le = 1
	q0 = qZ - le
	if q0 != 0 {
		lc = lc + le
		ld = ld + le
		qZ = q0
		goto gC
	}
	goto gc
gA:
	qY = qW
	goto gB
bM:
	Bm = base.B2i32(i5 == 0)
	if i5 == 0 {
		aS = av
		aT = t
		aU = aw
		aV = ax
		bD = d
		ak = gs
		al = Bm
		am = ay
		aW = gt
		an = ai
		ao = az
		ap = aA
		aX = aB
		aY = aC
		aZ = aD
		a0 = aj
		a1 = aE
		a2 = aF
		a3 = aG
		a4 = aH
		a5 = aI
		a6 = aJ
		a7 = aK
		a8 = aL
		a9 = aM
		ba = aN
		bb = aO
		bc = aP
		bd = aQ
		be = aR
		goto e
	}
	m.StepsLeft = b - 1
	l = Fn9842(m, 44)
	a = m.M
	b = m.StepsLeft
	if l != 0 {
		goto gD
	}
gE:
	if l == 0 {
		goto gF
	}
	lf = l + 4
	Bn = *(*int32)(unsafe.Add(a, uint32(lf)))
	q2 = Bn | 64
	*(*int32)(unsafe.Add(a, uint32(lf))) = q2
	q3 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	Bo = *(*int32)(unsafe.Add(a, uint32(l)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = Bo
	H4 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	H5 = *(*int64)(unsafe.Add(a, uint32(l)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = H5
	H6 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	H7 = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = H7
	H8 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	H9 = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = H9
	Ia = *(*int64)(unsafe.Add(a, uint32(d)+8))
	Ib = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = Ib
	Ic = *(*int64)(unsafe.Add(a, uint32(d)))
	Id = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(d))) = Id
	Bp = m.G0
	b7 = Bp - 48
	*(*int32)(unsafe.Add(a, uint32(b7)+40)) = q3
	*(*int64)(unsafe.Add(a, uint32(b7)+32)) = H4
	*(*int64)(unsafe.Add(a, uint32(b7)+24)) = H6
	*(*int64)(unsafe.Add(a, uint32(b7)+16)) = H8
	*(*int64)(unsafe.Add(a, uint32(b7)+8)) = Ia
	*(*int64)(unsafe.Add(a, uint32(b7))) = Ic
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = q3
	Ie = *(*int64)(unsafe.Add(a, uint32(b7)+32))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = Ie
	If = *(*int64)(unsafe.Add(a, uint32(b7)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = If
	Ig = *(*int64)(unsafe.Add(a, uint32(b7)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = Ig
	Ih = *(*int64)(unsafe.Add(a, uint32(b7)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = Ih
	Ii = *(*int64)(unsafe.Add(a, uint32(b7)))
	*(*int64)(unsafe.Add(a, uint32(l))) = Ii
	Bq = *(*int32)(unsafe.Add(a, uint32(d)))
	if Bq != 0 {
		goto ar
	}
	Br = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if Br != 0 {
		goto ar
	}
	q4 = d + 4
	Bs = *(*int32)(unsafe.Add(a, uint32(q4)))
	q5 = d + 20
	*(*int32)(unsafe.Add(a, uint32(q4))) = q5
	q6 = d + 8
	Bt = *(*int32)(unsafe.Add(a, uint32(q6)))
	*(*int32)(unsafe.Add(a, uint32(q6))) = q5 + (Bt - Bs)
ar:
	Bu = *(*int32)(unsafe.Add(a, uint32(l)))
	if Bu != 0 {
		goto as
	}
	Bv = *(*int32)(unsafe.Add(a, uint32(l+16)))
	if Bv != 0 {
		goto as
	}
	q7 = l + 4
	Bw = *(*int32)(unsafe.Add(a, uint32(q7)))
	q8 = l + 20
	*(*int32)(unsafe.Add(a, uint32(q7))) = q8
	q9 = l + 8
	Bx = *(*int32)(unsafe.Add(a, uint32(q9)))
	*(*int32)(unsafe.Add(a, uint32(q9))) = q8 + (Bx - Bw)
as:
	ra = d + 24
	*(*int32)(unsafe.Add(a, uint32(ra))) = l
	aS = av
	aT = t
	aU = aw
	aV = ax
	bD = ra
	ak = l
	al = q2
	am = ay
	aW = lf
	an = ai
	ao = az
	ap = aA
	aX = aB
	aY = aC
	aZ = aD
	a0 = aj
	a1 = aE
	a2 = aF
	a3 = aG
	a4 = aH
	a5 = aI
	a6 = aJ
	a7 = aK
	a8 = aL
	a9 = aM
	ba = aN
	bb = aO
	bc = aP
	bd = aQ
	be = aR
	goto e
gD:
	*(*int64)(unsafe.Add(a, uint32(l))) = 6
	*(*int32)(unsafe.Add(a, uint32(l+8))) = 4
	*(*int64)(unsafe.Add(a, uint32(l+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(l+40))) = 0
	*(*int64)(unsafe.Add(a, uint32(l+20))) = 4294967295
	goto gE
gF:
	e = -5
	f = ai
	goto a
bO:
	rc = *(*int32)(unsafe.Add(a, uint32(d+8)))
	Bz = base.B2i32(rc != 1)
	if rc != 1 {
		aS = av
		aT = t
		aU = aw
		aV = ax
		bD = d
		ak = gM
		al = Bz
		am = ay
		aW = gN
		an = ai
		ao = az
		ap = aA
		aX = aB
		aY = aC
		aZ = aD
		a0 = aj
		a1 = aE
		a2 = aF
		a3 = aG
		a4 = aH
		a5 = aI
		a6 = aJ
		a7 = aK
		a8 = aL
		a9 = aM
		ba = aN
		bb = aO
		bc = aP
		bd = aQ
		be = aR
		goto e
	}
	BA = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	lg = BA & 1
	if lg != 0 {
		aS = av
		aT = t
		aU = aw
		aV = ax
		bD = d
		ak = gM
		al = lg
		am = ay
		aW = gN
		an = ai
		ao = az
		ap = aA
		aX = aB
		aY = aC
		aZ = aD
		a0 = aj
		a1 = aE
		a2 = aF
		a3 = aG
		a4 = aH
		a5 = aI
		a6 = aJ
		a7 = aK
		a8 = aL
		a9 = aM
		ba = aN
		bb = aO
		bc = aP
		bd = aQ
		be = aR
		goto e
	}
	BB = *(*int32)(unsafe.Add(a, uint32(d+24)))
	d = BB
	ps = gM
	pt = lg
	bI = gN
	goto bF
bP:
	rd = BC
	goto bQ
bR:
	re = *(*int32)(unsafe.Add(a, uint32(am)))
	lJ = *(*int32)(unsafe.Add(a, uint32(aS+8)))
	if lJ != 0 {
		eT = lJ
		eU = aT
		eV = aU
		eW = aV
		eX = re
		kw = ak
		pn = al
		po = am
		f3 = aW
		f4 = an
		f5 = ao
		f6 = ap
		f7 = aX
		f8 = aY
		f9 = aZ
		ga = a0
		gb = a1
		gc = a2
		gd = a3
		ge = a4
		gf = a5
		gg = a6
		gh = a7
		gi = a8
		gj = a9
		gk = ba
		gl = bb
		gm = bc
		gn = bd
		gp = be
		goto bw
	}
	lK = lJ
	rf = re
	goto bS
bU:
	jc = rh
	goto bV
bX:
	BH = *(*int32)(unsafe.Add(a, uint32(gQ+4)))
	gR = BH
	goto bY
bZ:
	m.StepsLeft = b - 1
	BJ = Fn7065(m, gR, i7, jc, i8)
	a = m.M
	b = m.StepsLeft
	BK = m.G1
	if BK == 1 {
		x = gQ
		y = i7
		z = gR
		A = i8
		B = jc
		C = ma
		D = i9
		E = lM
		F = lN
		G = gP
		H = ja
		I = jb
		J = lO
		K = lQ
		L = lR
		N = lS
		O = lT
		P = lU
		Q = lV
		R = lW
		S = lX
		T = lY
		U = lZ
		V = l4
		W = l5
		X = l6
		Y = l7
		Z = l8
		aa = l9
		ab = 2
		goto c
	}
	fa = BJ
	goto b0
b1:
	if fa != 0 {
		e = fa
		f = gP
		goto a
	}
	mb = *(*int32)(unsafe.Add(a, uint32(gQ+8)))
	if mb != 0 {
		gQ = mb
		rj = gR
		ma = fa
		goto bW
	}
	mc = mb
	goto b2
b4:
	BO = int32(*(*uint8)(unsafe.Add(a, uint32(u+52))))
	if BO&1 == 0 {
		fV = fb
		fW = me
		fX = mf
		eR = g
		fY = mg
		fZ = mh
		goto C
	}
	jd = 0
	mi = *(*int32)(unsafe.Add(a, uint32(fb+12)))
	if mi&1 != 0 {
		e = jd
		f = g
		goto a
	}
	if mi&2 != 0 {
		e = jd
		f = g
		goto a
	}
	mj = *(*int32)(unsafe.Add(a, uint32(fb+4)))
	mk = *(*int32)(unsafe.Add(a, uint32(fb+8)))
	BP = base.B2i32(uint32(mk) <= uint32(mj))
	if uint32(mk) <= uint32(mj) {
		e = jd
		f = g
		goto a
	}
	je = 0
	rF = BP
	rG = mi
	rH = jd
	rI = je
	rJ = mj
	rK = je
	rL = je
	rM = je
	aq = u + 60
	ac = mk
	rN = 1
	bE = md & 64
	bM = g | 8
	bN = u + 72
	goto b5
b7:
	rR = *(*int32)(unsafe.Add(a, uint32(aq)))
	BR = *(*int32)(unsafe.Add(a, uint32(rR+40)))
	BS = *(*int32)(unsafe.Add(a, uint32(bN)))
	jf = BS
	gS = BR
	gT = rR
	goto b8
b9:
	m.StepsLeft = b - 1
	BU = m.T0[gS].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, jf, o, ac, g, gT)
	a = m.M
	b = m.StepsLeft
	BV = m.G1
	if BV == 1 {
		x = bO
		y = u
		z = jf
		A = gS
		B = gT
		C = ml
		D = ad
		E = fc
		F = o
		G = g
		H = ar
		I = fd
		J = as
		K = at
		L = aq
		N = fe
		O = ff
		P = ac
		Q = bP
		R = bQ
		S = bR
		T = bS
		U = b9
		V = bT
		W = bE
		X = bM
		Y = bN
		Z = bU
		aa = bV
		ab = 3
		goto c
	}
	i = BU
	goto ca
cb:
	BX = base.B2i32(i < 0)
	if i < 0 {
		hG = bO
		hH = u
		hI = BX
		hJ = gS
		hK = gT
		fr = i
		eI = ad
		hL = fc
		hM = o
		hN = ar
		hO = fd
		hP = as
		hQ = at
		hR = fe
		hS = ff
		hT = bP
		hU = bQ
		hV = bR
		hW = bS
		hX = b9
		hY = bT
		hZ = bU
		h0 = bV
		goto F
	}
	mm = *(*int32)(unsafe.Add(a, uint32(aq)))
	rS = *(*int32)(unsafe.Add(a, uint32(mm+8)))
	BY = *(*int32)(unsafe.Add(a, uint32(mm+12)))
	gU = mm
	jg = rS
	jh = base.B2i32(rS == BY)
	goto cc
cd:
	rT = BZ
	goto ce
cf:
	B0 = m.G1
	if base.B2i32(B0 == 0)|base.B2i32(b8 == 4) != 0 {
		goto gG
	}
	rU = jg
gH:
	B3 = m.G1
	if B3 != 0 {
		goto gI
	}
	B4 = *(*int32)(unsafe.Add(a, uint32(aq)))
	rV = B4
gJ:
	ec = rV
	p = rU
	goto cg
gG:
	m.StepsLeft = b - 1
	B1 = Fn7096(m, o, ac, gU)
	a = m.M
	b = m.StepsLeft
	B2 = m.G1
	if B2 == 1 {
		x = bO
		y = u
		z = gU
		A = jg
		B = jh
		C = i
		D = ad
		E = fc
		F = o
		G = g
		H = ar
		I = fd
		J = as
		K = at
		L = aq
		N = fe
		O = ff
		P = ac
		Q = bP
		R = bQ
		S = bR
		T = bS
		U = b9
		V = bT
		W = bE
		X = bM
		Y = bN
		Z = bU
		aa = bV
		ab = 4
		goto c
	}
	rU = B1
	goto gH
gI:
	rV = gU
	goto gJ
ch:
	ji = jh
	goto ci
cj:
	if ji != 0 {
		mn = ec
		ee = ji
		ef = fc
		eg = fd
		eh = fe
		ei = ff
		goto ac
	}
	rW = g
	rX = i
	fg = ec + 24
	goto ck
cm:
	rZ = *(*int32)(unsafe.Add(a, uint32(ds)))
	B8 = base.B2i32(rZ != p)
	if rZ != p {
		gW = B8
		gX = jj
		goto J
	}
	r0 = *(*int32)(unsafe.Add(a, uint32(ds+4)))
	B9 = base.B2i32(r0 != 1)
	if r0 != 1 {
		gW = B9
		gX = jj
		goto J
	}
	Ca = *(*int32)(unsafe.Add(a, uint32(fg)))
	Cb = *(*int32)(unsafe.Add(a, uint32(ds+8)))
	jk = Cb
	ed = Ca
	goto cn
co:
	m.StepsLeft = b - 1
	Cd = m.T0[ed].(func(*base.Module, int32, int32) int32)(m, jk, ec)
	a = m.M
	b = m.StepsLeft
	Ce = m.G1
	if Ce == 1 {
		x = bO
		y = u
		z = ec
		A = p
		B = ds
		C = i
		D = ad
		E = gV
		F = o
		G = g
		H = ar
		I = jk
		J = as
		K = at
		L = aq
		N = fg
		O = ed
		P = ac
		Q = bP
		R = bQ
		S = bR
		T = bS
		U = b9
		V = bT
		W = bE
		X = bM
		Y = bN
		Z = bU
		aa = bV
		ab = 5
		goto c
	}
	jl = Cd
	goto cp
cq:
	Cg = base.B2i32(p != jl)
	if p != jl {
		gW = Cg
		gX = ed
		goto J
	}
	r1 = ds + 20
	jm = gV - 1
	r2 = base.B2i32(jm == 0)
	if jm == 0 {
		mn = ec
		ee = r1
		ef = jm
		eg = r2
		eh = fg
		ei = ed
		goto ac
	}
	ds = r1
	gV = jm
	rY = r2
	jj = ed
	goto cl
cr:
	r3 = base.B2i32(bE == 0)
	if bE == 0 {
		sn = r3
		so = ds
		jp = gV
		jq = gW
		jr = fg
		js = gX
		goto cu
	}
	r4 = r3
	goto cs
ct:
	if as == 0 {
		goto gK
	}
	ms = ad
	mt = ar
	ca = as
	mu = at
gL:
	bW = p + o - o
	if 0 < bW {
		goto gM
	}
gN:
	fh = 0
at:
	sm = base.B2i32(fh == 0)
	if fh == 0 {
		ha = bO
		jS = sm
		hb = ee
		hc = fh
		hd = ms
		he = ef
		hf = mt
		hg = eg
		hh = ca
		hi = mu
		hj = eh
		hk = ei
		hl = bP
		hm = bQ
		hn = bR
		ho = bS
		hp = b9
		hq = bT
		hr = bU
		hs = bV
		goto M
	}
	hG = bO
	hH = u
	hI = sm
	hJ = p
	hK = ee
	fr = fh
	eI = ms
	hL = ef
	hM = o
	hN = mt
	hO = eg
	hP = ca
	hQ = mu
	hR = eh
	hS = ei
	hT = bP
	hU = bQ
	hV = bR
	hW = bS
	hX = b9
	hY = bT
	hZ = bU
	h0 = bV
	goto F
gK:
	if at != 0 {
		gY = ad
		dt = at
		goto au
	}
	if ar == 0 {
		gY = ad
		dt = at
		goto au
	}
	if ad == 0 {
		goto av
	}
	bf = ad
gO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r5 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 2 <= uint32(r5-8) {
		goto gP
	}
	Ck = *(*int32)(unsafe.Add(a, uint32(bf+4)))
	m.StepsLeft = b - 1
	Fn7152(m, Ck)
	a = m.M
	b = m.StepsLeft
	r6 = *(*int32)(unsafe.Add(a, uint32(bf+8)))
	m.StepsLeft = b - 1
	Fn9843(m, bf)
	a = m.M
	b = m.StepsLeft
	if r6 != 0 {
		bf = r6
		goto gO
	}
av:
	m.StepsLeft = b - 1
	ej = Fn9842(m, 44)
	a = m.M
	b = m.StepsLeft
	if ej == 0 {
		goto gQ
	}
	r7 = 8
	*(*int32)(unsafe.Add(a, uint32(ej))) = r7
	*(*int32)(unsafe.Add(a, uint32(ej+r7))) = 0
	*(*int32)(unsafe.Add(a, uint32(ej+4))) = ar
gQ:
	if ej == 0 {
		oG = i
		oH = g
		kv = ar
		goto ah
	}
	gY = ej
	dt = ej
au:
	r8 = -5
	mq = 0
	m.StepsLeft = b - 1
	cU = Fn9842(m, 44)
	a = m.M
	b = m.StepsLeft
	if cU == mq {
		goto gR
	}
	r9 = 0
	*(*int32)(unsafe.Add(a, uint32(cU))) = r9
	*(*int64)(unsafe.Add(a, uint32(cU+12))) = 0
	sa = cU + 20
	*(*int32)(unsafe.Add(a, uint32(cU+8))) = sa
	*(*int32)(unsafe.Add(a, uint32(cU+4))) = sa
	m.StepsLeft = b - 1
	Cq = Fn7158(m, cU, mq, mq)
	a = m.M
	b = m.StepsLeft
	if Cq == r9 {
		goto gS
	}
	m.StepsLeft = b - 1
	Fn7152(m, cU)
	a = m.M
	b = m.StepsLeft
	cV = 0
aw:
	Cr = base.B2i32(cV == 0)
	if cV == 0 {
		hG = bO
		hH = u
		hI = Cr
		hJ = p
		hK = ee
		fr = r8
		eI = gY
		hL = ef
		hM = o
		hN = cV
		hO = eg
		hP = as
		hQ = dt
		hR = eh
		hS = ei
		hT = bP
		hU = bQ
		hV = bR
		hW = bS
		hX = b9
		hY = bT
		hZ = bU
		h0 = bV
		goto F
	}
	if dt == 0 {
		goto gT
	}
	m.StepsLeft = b - 1
	ek = Fn9842(m, 44)
	a = m.M
	b = m.StepsLeft
	if ek == 0 {
		goto ax
	}
	sb = 8
	*(*int32)(unsafe.Add(a, uint32(ek))) = sb
	sc = 0
	*(*int32)(unsafe.Add(a, uint32(ek+sb))) = sc
	*(*int32)(unsafe.Add(a, uint32(ek+4))) = cV
	if dt == sc {
		goto ax
	}
	mr = dt
gU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sd = *(*int32)(unsafe.Add(a, uint32(mr+8)))
	if sd != 0 {
		mr = sd
		goto gU
	}
	*(*int32)(unsafe.Add(a, uint32(mr+8))) = ek
ax:
	Cs = base.B2i32(ek == 0)
	if ek == 0 {
		uA = bO
		uB = u
		uC = Cs
		uD = p
		uE = ee
		np = r8
		jZ = gY
		uF = ef
		uG = o
		nq = g
		j0 = cV
		uH = eg
		uI = as
		uJ = b8
		uK = dt
		uL = aq
		uM = eh
		uN = ei
		uO = ac
		uP = bP
		uQ = bQ
		uR = bR
		uS = bS
		uT = b9
		uU = bT
		uV = bE
		uW = bM
		uX = bN
		uY = bU
		uZ = bV
		goto dp
	}
	se = dt
gV:
	ms = gY
	mt = cV
	ca = cV
	mu = se
	goto gL
f:
	m.StepsLeft = b - 1
	Fn9843(m, bf)
	a = m.M
	b = m.StepsLeft
	goto av
gW:
	Cp = *(*int32)(unsafe.Add(a, uint32(bf+8)))
	m.StepsLeft = b - 1
	Fn7152(m, Cp)
	a = m.M
	b = m.StepsLeft
	goto f
gX:
	Co = *(*int32)(unsafe.Add(a, uint32(bf+36)))
	m.StepsLeft = b - 1
	Fn9843(m, Co)
	a = m.M
	b = m.StepsLeft
	goto f
gY:
	Cn = *(*int32)(unsafe.Add(a, uint32(bf+24)))
	m.StepsLeft = b - 1
	Fn7152(m, Cn)
	a = m.M
	b = m.StepsLeft
	goto f
gZ:
	Cm = *(*int32)(unsafe.Add(a, uint32(bf+8)))
	m.StepsLeft = b - 1
	Fn7152(m, Cm)
	a = m.M
	b = m.StepsLeft
	goto f
g0:
	mp = *(*int32)(unsafe.Add(a, uint32(bf+40)))
	if mp == 0 {
		goto f
	}
	Cl = *(*int32)(unsafe.Add(a, uint32(mp)))
	m.StepsLeft = b - 1
	Fn9843(m, Cl)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9843(m, mp)
	a = m.M
	b = m.StepsLeft
	goto f
gP:
	switch r5 {
	case 0:
	case 1:
		goto g0
	default:
		goto f
	case 4:
		goto gX
	case 5:
		goto gZ
	case 6:
		goto gY
	case 7:
		goto gW
	}
	Cj = *(*int32)(unsafe.Add(a, uint32(bf+16)))
	if Cj == 0 {
		goto f
	}
	mo = *(*int32)(unsafe.Add(a, uint32(bf+4)))
	if mo == 0 {
		goto f
	}
	if mo == bf+20 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn9843(m, mo)
	a = m.M
	b = m.StepsLeft
	goto f
gR:
	cV = 0
	goto aw
gS:
	cV = cU
	goto aw
gT:
	se = 0
	goto gV
gM:
	Ct = *(*int32)(unsafe.Add(a, uint32(ca+8)))
	el = *(*int32)(unsafe.Add(a, uint32(ca+4)))
	cW = Ct - el
	jn = cW + bW
	sf = *(*int32)(unsafe.Add(a, uint32(ca+16)))
	sg = 0
	if base.B2i32(jn < 24)&base.B2i32(sf <= sg) == sg {
		goto g1
	}
	sk = el + cW
	if bW != 0 {
		goto g2
	}
g3:
	Cy = 0
	*(*uint8)(unsafe.Add(a, uint32(bW+sk))) = uint8(Cy)
ay:
	CA = *(*int32)(unsafe.Add(a, uint32(ca+4)))
	*(*int32)(unsafe.Add(a, uint32(ca+8))) = CA + cW + bW
	goto gN
U:
	sl = jo + cW
	if bW != 0 {
		goto g4
	}
g5:
	Cz = 0
	*(*uint8)(unsafe.Add(a, uint32(bW+sl))) = uint8(Cz)
	*(*int32)(unsafe.Add(a, uint32(ca+16))) = sh
	*(*int32)(unsafe.Add(a, uint32(ca+4))) = jo
	goto ay
g1:
	sh = jn + 16
	if sh <= sf {
		goto g6
	}
	if ca+20 == el {
		goto g7
	}
	sj = jn + 17
	if el != 0 {
		goto g8
	}
	m.StepsLeft = b - 1
	Cx = Fn9842(m, sj)
	a = m.M
	b = m.StepsLeft
	mv = Cx
g9:
	if mv != 0 {
		jo = mv
		goto U
	}
	fh = -5
	goto at
g6:
	si = el + cW
	if bW != 0 {
		goto ha
	}
hb:
	Cu = 0
	*(*uint8)(unsafe.Add(a, uint32(bW+si))) = uint8(Cu)
	goto ay
ha:
	base.MemoryCopy(m, si, o, bW)
	goto hb
g7:
	m.StepsLeft = b - 1
	gZ = Fn9842(m, jn+17)
	a = m.M
	b = m.StepsLeft
	if gZ == 0 {
		goto hc
	}
	if cW <= 0 {
		jo = gZ
		goto U
	}
	if cW != 0 {
		goto hd
	}
he:
	Cv = 0
	*(*uint8)(unsafe.Add(a, uint32(gZ+cW))) = uint8(Cv)
	jo = gZ
	goto U
hc:
	fh = -5
	goto at
hd:
	base.MemoryCopy(m, gZ, el, cW)
	goto he
g8:
	m.StepsLeft = b - 1
	Cw = Fn9845(m, el, sj)
	a = m.M
	b = m.StepsLeft
	mv = Cw
	goto g9
g2:
	base.MemoryCopy(m, sk, o, bW)
	goto g3
g4:
	base.MemoryCopy(m, sl, o, bW)
	goto g5
cv:
	mw = 1
	jt = b9 * (i + mw)
	CC = base.B2i32(8 < jt)
	if 8 < jt {
		dy = bO
		t5 = CC
		ht = i
		cf = ad
		hu = jp
		fo = o
		cg = ar
		dz = jq
		dA = as
		c3 = at
		hv = jr
		hw = js
		hx = bP
		hy = bQ
		hz = bR
		hA = bS
		hB = jt
		hC = bT
		hD = bU
		hE = bV
		jU = mw
		goto c9
	}
	g0 = base.B2i32(as == 0)
	g1 = mw
	em = jt
	goto cw
cx:
	sp = CD
	goto cy
cz:
	m.StepsLeft = b - 1
	CF = Fn7075(m, u, as)
	a = m.M
	b = m.StepsLeft
	CG = m.G1
	if CG == 1 {
		x = bO
		y = u
		z = g0
		A = p
		B = g1
		C = i
		D = ad
		E = jp
		F = o
		G = g
		H = ar
		I = jq
		J = as
		K = at
		L = aq
		N = jr
		O = js
		P = ac
		Q = bP
		R = bQ
		S = bR
		T = bS
		U = em
		V = bT
		W = bE
		X = bM
		Y = bN
		Z = bU
		aa = bV
		ab = 6
		goto c
	}
	ju = CF
	goto cA
cB:
	if ju != 0 {
		my = ju
		mz = g1
		goto ad
	}
	mx = as + 12
	CI = *(*int32)(unsafe.Add(a, uint32(mx)))
	sq = CI | 2
	*(*int32)(unsafe.Add(a, uint32(mx))) = sq
	sr = sq
	ss = mx
	goto cC
cD:
	if at != 0 {
		goto hf
	}
	if ar == 0 {
		goto hg
	}
	if ad == 0 {
		goto az
	}
	bg = ad
hh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	st = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 2 <= uint32(st-8) {
		goto hi
	}
	CL = *(*int32)(unsafe.Add(a, uint32(bg+4)))
	m.StepsLeft = b - 1
	Fn7152(m, CL)
	a = m.M
	b = m.StepsLeft
	su = *(*int32)(unsafe.Add(a, uint32(bg+8)))
	m.StepsLeft = b - 1
	Fn9843(m, bg)
	a = m.M
	b = m.StepsLeft
	if su != 0 {
		bg = su
		goto hh
	}
az:
	m.StepsLeft = b - 1
	en = Fn9842(m, 44)
	a = m.M
	b = m.StepsLeft
	if en == 0 {
		goto hj
	}
	sv = 8
	*(*int32)(unsafe.Add(a, uint32(en))) = sv
	*(*int32)(unsafe.Add(a, uint32(en+sv))) = 0
	*(*int32)(unsafe.Add(a, uint32(en+4))) = ar
hj:
	if en == 0 {
		oG = i
		oH = g
		kv = ar
		goto ah
	}
	du = en
	mC = en
aA:
	mD = g
	mE = i
hk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sw = *(*int32)(unsafe.Add(a, uint32(mD)))
	CR = base.B2i32(p == sw)
	if p == sw {
		goto hl
	}
	m.StepsLeft = b - 1
	cb = Fn9842(m, 44)
	a = m.M
	b = m.StepsLeft
	if cb != 0 {
		goto hm
	}
hn:
	if cb == 0 {
		oC = i
		kt = g
		oD = cb
		ku = du
		goto ag
	}
	m.StepsLeft = b - 1
	eo = Fn9842(m, 44)
	a = m.M
	b = m.StepsLeft
	if eo != 0 {
		goto ho
	}
hp:
	if eo == 0 {
		dX = i
		dY = g
		cN = cb
		dZ = du
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(cb+4))) = eo
	m.StepsLeft = b - 1
	ep = Fn9842(m, 44)
	a = m.M
	b = m.StepsLeft
	if ep != 0 {
		goto hq
	}
hr:
	if ep == 0 {
		dX = i
		dY = g
		cN = cb
		dZ = du
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(eo+4))) = ep
	sB = mE
	mG = cb
	sC = cb
	mH = ep
hs:
	m.StepsLeft = b - 1
	cX = Fn9842(m, 44)
	a = m.M
	b = m.StepsLeft
	if cX == 0 {
		goto ht
	}
	sD = 0
	*(*int32)(unsafe.Add(a, uint32(cX))) = sD
	*(*int64)(unsafe.Add(a, uint32(cX+12))) = 0
	sE = cX + 20
	*(*int32)(unsafe.Add(a, uint32(cX+8))) = sE
	*(*int32)(unsafe.Add(a, uint32(cX+4))) = sE
	m.StepsLeft = b - 1
	CS = Fn7158(m, cX, o, p+o)
	a = m.M
	b = m.StepsLeft
	if CS == sD {
		goto hu
	}
	m.StepsLeft = b - 1
	Fn7152(m, cX)
	a = m.M
	b = m.StepsLeft
	g2 = 0
aB:
	if g2 == 0 {
		dX = i
		dY = g
		cN = mG
		dZ = du
		goto y
	}
	sF = mH + 4
	*(*int32)(unsafe.Add(a, uint32(sF))) = g2
	sG = sF
	sH = g2
	sI = sB
	bh = mG
	bF = du
	cI = mC
	eq = CR
	sJ = sC
	sK = mH
	sL = bM
	sM = 0
	goto cE
hf:
	du = ad
	mC = at
	goto aA
hg:
	du = ad
	mC = at
	goto aA
g:
	m.StepsLeft = b - 1
	Fn9843(m, bg)
	a = m.M
	b = m.StepsLeft
	goto az
hv:
	CQ = *(*int32)(unsafe.Add(a, uint32(bg+8)))
	m.StepsLeft = b - 1
	Fn7152(m, CQ)
	a = m.M
	b = m.StepsLeft
	goto g
hw:
	CP = *(*int32)(unsafe.Add(a, uint32(bg+36)))
	m.StepsLeft = b - 1
	Fn9843(m, CP)
	a = m.M
	b = m.StepsLeft
	goto g
hx:
	CO = *(*int32)(unsafe.Add(a, uint32(bg+24)))
	m.StepsLeft = b - 1
	Fn7152(m, CO)
	a = m.M
	b = m.StepsLeft
	goto g
hy:
	CN = *(*int32)(unsafe.Add(a, uint32(bg+8)))
	m.StepsLeft = b - 1
	Fn7152(m, CN)
	a = m.M
	b = m.StepsLeft
	goto g
hz:
	mB = *(*int32)(unsafe.Add(a, uint32(bg+40)))
	if mB == 0 {
		goto g
	}
	CM = *(*int32)(unsafe.Add(a, uint32(mB)))
	m.StepsLeft = b - 1
	Fn9843(m, CM)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9843(m, mB)
	a = m.M
	b = m.StepsLeft
	goto g
hi:
	switch st {
	case 0:
	case 1:
		goto hz
	default:
		goto g
	case 4:
		goto hw
	case 5:
		goto hy
	case 6:
		goto hx
	case 7:
		goto hv
	}
	CK = *(*int32)(unsafe.Add(a, uint32(bg+16)))
	if CK == 0 {
		goto g
	}
	mA = *(*int32)(unsafe.Add(a, uint32(bg+4)))
	if mA == 0 {
		goto g
	}
	if mA == bg+20 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn9843(m, mA)
	a = m.M
	b = m.StepsLeft
	goto g
hA:
	m.StepsLeft = b - 1
	dv = Fn9842(m, 44)
	a = m.M
	b = m.StepsLeft
	if dv != 0 {
		goto hB
	}
hC:
	if dv == 0 {
		oC = i
		kt = g
		oD = dv
		ku = du
		goto ag
	}
	sB = mF
	mG = dv
	sC = 0
	mH = dv
	goto hs
hl:
	mF = mE - 1
	if mF != 0 {
		mD = mD + 20
		mE = mF
		goto hk
	}
	goto hA
hm:
	*(*int32)(unsafe.Add(a, uint32(cb))) = 9
	sx = 0
	*(*int32)(unsafe.Add(a, uint32(cb+8))) = sx
	*(*int32)(unsafe.Add(a, uint32(cb+4))) = sx
	goto hn
ho:
	sy = 8
	*(*int32)(unsafe.Add(a, uint32(eo))) = sy
	*(*int32)(unsafe.Add(a, uint32(eo+sy))) = 0
	*(*int32)(unsafe.Add(a, uint32(eo+4))) = 0
	goto hp
hq:
	*(*int32)(unsafe.Add(a, uint32(ep))) = 9
	sz = 0
	*(*int32)(unsafe.Add(a, uint32(ep+8))) = sz
	*(*int32)(unsafe.Add(a, uint32(ep+4))) = sz
	goto hr
hB:
	*(*int32)(unsafe.Add(a, uint32(dv))) = 9
	sA = 0
	*(*int32)(unsafe.Add(a, uint32(dv+8))) = sA
	*(*int32)(unsafe.Add(a, uint32(dv+4))) = sA
	goto hC
ht:
	g2 = 0
	goto aB
hu:
	g2 = cX
	goto aB
cG:
	mN = 0
	m.StepsLeft = b - 1
	cY = Fn9842(m, 44)
	a = m.M
	b = m.StepsLeft
	if cY == mN {
		goto hD
	}
	sR = 0
	*(*int32)(unsafe.Add(a, uint32(cY))) = sR
	*(*int64)(unsafe.Add(a, uint32(cY+12))) = 0
	sS = cY + 20
	*(*int32)(unsafe.Add(a, uint32(cY+8))) = sS
	*(*int32)(unsafe.Add(a, uint32(cY+4))) = sS
	m.StepsLeft = b - 1
	CU = Fn7158(m, cY, mN, mN)
	a = m.M
	b = m.StepsLeft
	if CU == sR {
		goto hE
	}
	m.StepsLeft = b - 1
	Fn7152(m, cY)
	a = m.M
	b = m.StepsLeft
	jv = 0
aC:
	if jv == 0 {
		dX = i
		dY = g
		cN = bh
		dZ = bF
		goto y
	}
	sT = g + fj*20
	sU = sT + 4
	CV = *(*int32)(unsafe.Add(a, uint32(sU)))
	jw = base.B2i32(CV <= 0)
	cZ = sU
	s = jv
	dw = sT
	goto cH
hD:
	jv = 0
	goto aC
hE:
	jv = cY
	goto aC
cI:
	if jw != 0 {
		th = jw
		ti = mI
		mP = mJ
		ev = mK
		ew = mL
		ex = mM
		goto cR
	}
	sV = 0
	sW = fi
	goto cJ
cL:
	s1 = *(*int32)(unsafe.Add(a, uint32(aq)))
	CY = *(*int32)(unsafe.Add(a, uint32(s1+28)))
	CZ = *(*int32)(unsafe.Add(a, uint32(es)))
	jx = s1
	jy = CZ
	g3 = g + 272
	et = CY
	goto cM
cN:
	m.StepsLeft = b - 1
	C1 = m.T0[et].(func(*base.Module, int32, int32, int32) int32)(m, jy, g3, jx)
	a = m.M
	b = m.StepsLeft
	C2 = m.G1
	if C2 == 1 {
		x = cc
		y = u
		z = fk
		A = p
		B = es
		C = i
		D = cZ
		E = jx
		F = o
		G = g
		H = bh
		I = bF
		J = s
		K = cI
		L = aq
		N = eq
		O = bi
		P = ac
		Q = er
		R = fi
		S = jy
		T = fj
		U = em
		V = g3
		W = bE
		X = bM
		Y = bN
		Z = dw
		aa = et
		ab = 7
		goto c
	}
	fl = C1
	goto cO
cP:
	C4 = base.B2i32(fl < 0)
	if fl < 0 {
		jF = cc
		jG = fk
		jH = es
		jI = cZ
		jJ = fl
		fm = s
		jK = bi
		jL = C4
		jM = g3
		jN = et
		goto K
	}
	cd = g + 272
	bX = cd + fl - cd
	if 0 < bX {
		goto hF
	}
hG:
	jB = 0
aD:
	if jB != 0 {
		jF = cc
		jG = fk
		jH = es
		jI = cZ
		jJ = jB
		fm = s
		jK = bi
		jL = cd
		jM = cd
		jN = et
		goto K
	}
	s9 = es + 4
	jC = fk + 1
	ta = *(*int32)(unsafe.Add(a, uint32(cZ)))
	tb = base.B2i32(jC < ta)
	if jC < ta {
		fk = jC
		es = s9
		sX = tb
		sY = cd
		sZ = cd
		s0 = et
		goto cK
	}
	tc = jC
	td = s9
	te = tb
	tf = cd
	tg = cd
	goto cQ
hF:
	C5 = *(*int32)(unsafe.Add(a, uint32(s+8)))
	eu = *(*int32)(unsafe.Add(a, uint32(s+4)))
	c0 = C5 - eu
	jz = c0 + bX
	s2 = *(*int32)(unsafe.Add(a, uint32(s+16)))
	s3 = 0
	if base.B2i32(jz < 24)&base.B2i32(s2 <= s3) == s3 {
		goto hH
	}
	s7 = eu + c0
	if bX != 0 {
		goto hI
	}
hJ:
	Da = 0
	*(*uint8)(unsafe.Add(a, uint32(bX+s7))) = uint8(Da)
aE:
	Dc = *(*int32)(unsafe.Add(a, uint32(s+4)))
	*(*int32)(unsafe.Add(a, uint32(s+8))) = Dc + c0 + bX
	goto hG
V:
	s8 = jA + c0
	if bX != 0 {
		goto hK
	}
hL:
	Db = 0
	*(*uint8)(unsafe.Add(a, uint32(bX+s8))) = uint8(Db)
	*(*int32)(unsafe.Add(a, uint32(s+16))) = s4
	*(*int32)(unsafe.Add(a, uint32(s+4))) = jA
	goto aE
hH:
	s4 = jz + 16
	if s4 <= s2 {
		goto hM
	}
	if s+20 == eu {
		goto hN
	}
	s6 = jz + 17
	if eu != 0 {
		goto hO
	}
	m.StepsLeft = b - 1
	C9 = Fn9842(m, s6)
	a = m.M
	b = m.StepsLeft
	mO = C9
hP:
	if mO != 0 {
		jA = mO
		goto V
	}
	jB = -5
	goto aD
hM:
	s5 = eu + c0
	if bX != 0 {
		goto hQ
	}
hR:
	C6 = 0
	*(*uint8)(unsafe.Add(a, uint32(bX+s5))) = uint8(C6)
	goto aE
hQ:
	base.MemoryCopy(m, s5, cd, bX)
	goto hR
hN:
	m.StepsLeft = b - 1
	g4 = Fn9842(m, jz+17)
	a = m.M
	b = m.StepsLeft
	if g4 == 0 {
		goto hS
	}
	if c0 <= 0 {
		jA = g4
		goto V
	}
	if c0 != 0 {
		goto hT
	}
hU:
	C7 = 0
	*(*uint8)(unsafe.Add(a, uint32(g4+c0))) = uint8(C7)
	jA = g4
	goto V
hS:
	jB = -5
	goto aD
hT:
	base.MemoryCopy(m, g4, eu, c0)
	goto hU
hO:
	m.StepsLeft = b - 1
	C8 = Fn9845(m, eu, s6)
	a = m.M
	b = m.StepsLeft
	mO = C8
	goto hP
hI:
	base.MemoryCopy(m, s7, cd, bX)
	goto hJ
hK:
	base.MemoryCopy(m, s8, cd, bX)
	goto hL
cS:
	m.StepsLeft = b - 1
	bY = Fn9842(m, 44)
	a = m.M
	b = m.StepsLeft
	if bY != 0 {
		goto hV
	}
hW:
	De = base.B2i32(bY == 0)
	if bY == 0 {
		jF = cc
		jG = De
		jH = bY
		jI = cZ
		jJ = mP
		fm = s
		jK = bi
		jL = ev
		jM = ew
		jN = ex
		goto K
	}
	tk = *(*int32)(unsafe.Add(a, uint32(dw)))
	if p == tk {
		goto hX
	}
	mQ = tk + o
	if uint32(ac) <= uint32(mQ) {
		goto hY
	}
	m.StepsLeft = b - 1
	c1 = Fn9842(m, 44)
	a = m.M
	b = m.StepsLeft
	if c1 == 0 {
		goto hZ
	}
	tl = 0
	*(*int32)(unsafe.Add(a, uint32(c1))) = tl
	*(*int64)(unsafe.Add(a, uint32(c1+12))) = 0
	tm = c1 + 20
	*(*int32)(unsafe.Add(a, uint32(c1+8))) = tm
	*(*int32)(unsafe.Add(a, uint32(c1+4))) = tm
	m.StepsLeft = b - 1
	Df = Fn7158(m, c1, mQ, ac)
	a = m.M
	b = m.StepsLeft
	if Df == tl {
		goto h0
	}
	m.StepsLeft = b - 1
	Fn7152(m, c1)
	a = m.M
	b = m.StepsLeft
	jD = 0
aF:
	g5 = base.B2i32(jD == 0)
	cJ = bY
	cK = jD
	g6 = mQ
	goto cT
hV:
	*(*int32)(unsafe.Add(a, uint32(bY))) = 9
	tj = 0
	*(*int32)(unsafe.Add(a, uint32(bY+8))) = tj
	*(*int32)(unsafe.Add(a, uint32(bY+4))) = tj
	goto hW
hX:
	ez = cc
	g8 = er
	c2 = bY
	jO = cZ
	dx = s
	g9 = s
	eA = bi
	eB = bY
	eC = ev
	eD = ew
	eE = ex
	goto L
hY:
	ez = cc
	g8 = bi
	c2 = bY
	jO = cZ
	dx = s
	g9 = s
	eA = bY
	eB = er
	eC = ev
	eD = ew
	eE = ex
	goto L
hZ:
	jD = 0
	goto aF
h0:
	jD = c1
	goto aF
cU:
	tn = Dg
	goto cV
cW:
	Dh = m.G1
	if base.B2i32(Dh == 0)|base.B2i32(b8 == 8) != 0 {
		goto h1
	}
	mR = g5
h2:
	Dk = m.G1
	if Dk == 0 {
		goto h3
	}
	ty = cc
	tz = mR
	tA = cJ
	tB = g6
	tC = s
	tD = bi
h4:
	tE = ty
	tF = tz
	jE = tA
	tG = tB
	tH = tC
	tI = tD
	goto cX
h1:
	m.StepsLeft = b - 1
	Di = Fn7075(m, u, cK)
	a = m.M
	b = m.StepsLeft
	Dj = m.G1
	if Dj == 1 {
		x = cc
		y = u
		z = g5
		A = p
		B = cJ
		C = i
		D = cK
		E = g6
		F = o
		G = g
		H = bh
		I = bF
		J = s
		K = cI
		L = aq
		N = eq
		O = bi
		P = ac
		Q = er
		R = fi
		S = ev
		T = fj
		U = em
		V = ew
		W = bE
		X = bM
		Y = bN
		Z = dw
		aa = ex
		ab = 8
		goto c
	}
	mR = Di
	goto h2
h3:
	to = 0
	tp = base.B2i32(mR == to)
	if tp == to {
		goto h5
	}
	tq = cK + 12
	Dl = *(*int32)(unsafe.Add(a, uint32(tq)))
	tr = Dl | 6
	*(*int32)(unsafe.Add(a, uint32(tq))) = tr
	m.StepsLeft = b - 1
	ce = Fn9842(m, 44)
	a = m.M
	b = m.StepsLeft
	if ce == 0 {
		goto h6
	}
	ts = 8
	*(*int32)(unsafe.Add(a, uint32(ce))) = ts
	*(*int32)(unsafe.Add(a, uint32(ce+ts))) = 0
	*(*int32)(unsafe.Add(a, uint32(ce+4))) = s
h6:
	if ce == 0 {
		goto h7
	}
	m.StepsLeft = b - 1
	ey = Fn9842(m, 44)
	a = m.M
	b = m.StepsLeft
	if ey == 0 {
		goto aG
	}
	tt = 8
	*(*int32)(unsafe.Add(a, uint32(ey))) = tt
	tu = 0
	*(*int32)(unsafe.Add(a, uint32(ey+tt))) = tu
	*(*int32)(unsafe.Add(a, uint32(ey+4))) = cK
	if ce == tu {
		goto aG
	}
	mS = ce
h8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tv = *(*int32)(unsafe.Add(a, uint32(mS+8)))
	if tv != 0 {
		mS = tv
		goto h8
	}
	*(*int32)(unsafe.Add(a, uint32(mS+8))) = ey
aG:
	if ey != 0 {
		ez = cc
		g8 = bi
		c2 = cJ
		jO = cK
		dx = ce
		g9 = ey
		eA = cJ
		eB = er
		eC = ev
		eD = ew
		eE = ex
		goto L
	}
	g7 = cJ
	mT = bi
	mU = ce
	mV = ce
	mW = cK
	mX = cJ
aH:
	if g7 == 0 {
		goto aI
	}
	bj = g7
h9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tw = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 2 <= uint32(tw-8) {
		goto ia
	}
	Dn = *(*int32)(unsafe.Add(a, uint32(bj+4)))
	m.StepsLeft = b - 1
	Fn7152(m, Dn)
	a = m.M
	b = m.StepsLeft
	tx = *(*int32)(unsafe.Add(a, uint32(bj+8)))
	m.StepsLeft = b - 1
	Fn9843(m, bj)
	a = m.M
	b = m.StepsLeft
	if tx != 0 {
		bj = tx
		goto h9
	}
aI:
	ty = g7
	tz = mT
	tA = mU
	tB = mV
	tC = mW
	tD = mX
	goto h4
h5:
	g7 = cK
	mT = tp
	mU = cJ
	mV = g6
	mW = s
	mX = bi
	goto aH
h7:
	g7 = cJ
	mT = tr
	mU = cK
	mV = ce
	mW = s
	mX = bi
	goto aH
h:
	m.StepsLeft = b - 1
	Fn9843(m, bj)
	a = m.M
	b = m.StepsLeft
	goto aI
ib:
	Ds = *(*int32)(unsafe.Add(a, uint32(bj+8)))
	m.StepsLeft = b - 1
	Fn7152(m, Ds)
	a = m.M
	b = m.StepsLeft
	goto h
ic:
	Dr = *(*int32)(unsafe.Add(a, uint32(bj+36)))
	m.StepsLeft = b - 1
	Fn9843(m, Dr)
	a = m.M
	b = m.StepsLeft
	goto h
id:
	Dq = *(*int32)(unsafe.Add(a, uint32(bj+24)))
	m.StepsLeft = b - 1
	Fn7152(m, Dq)
	a = m.M
	b = m.StepsLeft
	goto h
ie:
	Dp = *(*int32)(unsafe.Add(a, uint32(bj+8)))
	m.StepsLeft = b - 1
	Fn7152(m, Dp)
	a = m.M
	b = m.StepsLeft
	goto h
ig:
	mZ = *(*int32)(unsafe.Add(a, uint32(bj+40)))
	if mZ == 0 {
		goto h
	}
	Do = *(*int32)(unsafe.Add(a, uint32(mZ)))
	m.StepsLeft = b - 1
	Fn9843(m, Do)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9843(m, mZ)
	a = m.M
	b = m.StepsLeft
	goto h
ia:
	switch tw {
	case 0:
	case 1:
		goto ig
	default:
		goto h
	case 4:
		goto ic
	case 5:
		goto ie
	case 6:
		goto id
	case 7:
		goto ib
	}
	Dm = *(*int32)(unsafe.Add(a, uint32(bj+16)))
	if Dm == 0 {
		goto h
	}
	mY = *(*int32)(unsafe.Add(a, uint32(bj+4)))
	if mY == 0 {
		goto h
	}
	if mY == bj+20 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn9843(m, mY)
	a = m.M
	b = m.StepsLeft
	goto h
cY:
	if jE == 0 {
		goto aJ
	}
	bk = jE
ih:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tJ = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 2 <= uint32(tJ-8) {
		goto ii
	}
	Dv = *(*int32)(unsafe.Add(a, uint32(bk+4)))
	m.StepsLeft = b - 1
	Fn7152(m, Dv)
	a = m.M
	b = m.StepsLeft
	tK = *(*int32)(unsafe.Add(a, uint32(bk+8)))
	m.StepsLeft = b - 1
	Fn9843(m, bk)
	a = m.M
	b = m.StepsLeft
	if tK != 0 {
		bk = tK
		goto ih
	}
aJ:
	goto cZ
i:
	m.StepsLeft = b - 1
	Fn9843(m, bk)
	a = m.M
	b = m.StepsLeft
	goto aJ
ij:
	DA = *(*int32)(unsafe.Add(a, uint32(bk+8)))
	m.StepsLeft = b - 1
	Fn7152(m, DA)
	a = m.M
	b = m.StepsLeft
	goto i
ik:
	Dz = *(*int32)(unsafe.Add(a, uint32(bk+36)))
	m.StepsLeft = b - 1
	Fn9843(m, Dz)
	a = m.M
	b = m.StepsLeft
	goto i
il:
	Dy = *(*int32)(unsafe.Add(a, uint32(bk+24)))
	m.StepsLeft = b - 1
	Fn7152(m, Dy)
	a = m.M
	b = m.StepsLeft
	goto i
im:
	Dx = *(*int32)(unsafe.Add(a, uint32(bk+8)))
	m.StepsLeft = b - 1
	Fn7152(m, Dx)
	a = m.M
	b = m.StepsLeft
	goto i
in:
	m1 = *(*int32)(unsafe.Add(a, uint32(bk+40)))
	if m1 == 0 {
		goto i
	}
	Dw = *(*int32)(unsafe.Add(a, uint32(m1)))
	m.StepsLeft = b - 1
	Fn9843(m, Dw)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9843(m, m1)
	a = m.M
	b = m.StepsLeft
	goto i
ii:
	switch tJ {
	case 0:
	case 1:
		goto in
	default:
		goto i
	case 4:
		goto ik
	case 5:
		goto im
	case 6:
		goto il
	case 7:
		goto ij
	}
	Du = *(*int32)(unsafe.Add(a, uint32(bk+16)))
	if Du == 0 {
		goto i
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(bk+4)))
	if m0 == 0 {
		goto i
	}
	if m0 == bk+20 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn9843(m, m0)
	a = m.M
	b = m.StepsLeft
	goto i
c0:
	if fm == 0 {
		goto aK
	}
	bl = fm
io:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tL = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 2 <= uint32(tL-8) {
		goto ip
	}
	DD = *(*int32)(unsafe.Add(a, uint32(bl+4)))
	m.StepsLeft = b - 1
	Fn7152(m, DD)
	a = m.M
	b = m.StepsLeft
	tM = *(*int32)(unsafe.Add(a, uint32(bl+8)))
	m.StepsLeft = b - 1
	Fn9843(m, bl)
	a = m.M
	b = m.StepsLeft
	if tM != 0 {
		bl = tM
		goto io
	}
aK:
	dX = i
	dY = g
	cN = bh
	dZ = bF
	goto y
j:
	m.StepsLeft = b - 1
	Fn9843(m, bl)
	a = m.M
	b = m.StepsLeft
	goto aK
iq:
	DI = *(*int32)(unsafe.Add(a, uint32(bl+8)))
	m.StepsLeft = b - 1
	Fn7152(m, DI)
	a = m.M
	b = m.StepsLeft
	goto j
ir:
	DH = *(*int32)(unsafe.Add(a, uint32(bl+36)))
	m.StepsLeft = b - 1
	Fn9843(m, DH)
	a = m.M
	b = m.StepsLeft
	goto j
is:
	DG = *(*int32)(unsafe.Add(a, uint32(bl+24)))
	m.StepsLeft = b - 1
	Fn7152(m, DG)
	a = m.M
	b = m.StepsLeft
	goto j
it:
	DF = *(*int32)(unsafe.Add(a, uint32(bl+8)))
	m.StepsLeft = b - 1
	Fn7152(m, DF)
	a = m.M
	b = m.StepsLeft
	goto j
iu:
	m3 = *(*int32)(unsafe.Add(a, uint32(bl+40)))
	if m3 == 0 {
		goto j
	}
	DE = *(*int32)(unsafe.Add(a, uint32(m3)))
	m.StepsLeft = b - 1
	Fn9843(m, DE)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9843(m, m3)
	a = m.M
	b = m.StepsLeft
	goto j
ip:
	switch tL {
	case 0:
	case 1:
		goto iu
	default:
		goto j
	case 4:
		goto ir
	case 5:
		goto it
	case 6:
		goto is
	case 7:
		goto iq
	}
	DC = *(*int32)(unsafe.Add(a, uint32(bl+16)))
	if DC == 0 {
		goto j
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(bl+4)))
	if m2 == 0 {
		goto j
	}
	if m2 == bl+20 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn9843(m, m2)
	a = m.M
	b = m.StepsLeft
	goto j
c1:
	m4 = c2 + 4
	*(*int32)(unsafe.Add(a, uint32(m4))) = dx
	*(*int32)(unsafe.Add(a, uint32(g8+8))) = c2
	tN = fi + 20
	jP = fj + 1
	tO = base.B2i32(jP != i)
	if jP != i {
		cc = ez
		sN = tO
		mI = c2
		sO = m4
		mJ = dx
		sP = g9
		bi = eA
		er = eB
		fi = tN
		mK = eC
		fj = jP
		mL = eD
		sQ = dw
		mM = eE
		goto cF
	}
	m5 = tO
	tP = m4
	jQ = tN
	jR = jP
	goto c2
c3:
	if eq == 0 {
		goto iv
	}
	m7 = 0
	if cI == m7 {
		goto iw
	}
	m.StepsLeft = b - 1
	eF = Fn9842(m, 44)
	a = m.M
	b = m.StepsLeft
	if eF == 0 {
		goto aL
	}
	tV = 8
	*(*int32)(unsafe.Add(a, uint32(eF))) = tV
	tW = 0
	*(*int32)(unsafe.Add(a, uint32(eF+tV))) = tW
	*(*int32)(unsafe.Add(a, uint32(eF+4))) = bh
	if cI == tW {
		goto aL
	}
	m8 = cI
ix:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tX = *(*int32)(unsafe.Add(a, uint32(m8+8)))
	if tX != 0 {
		m8 = tX
		goto ix
	}
	*(*int32)(unsafe.Add(a, uint32(m8+8))) = eF
aL:
	DM = base.B2i32(eF == 0)
	if eF == 0 {
		dX = i
		dY = g
		cN = bh
		dZ = bF
		goto y
	}
	tY = DM
	tZ = bF
	t0 = m7
	goto c4
iv:
	if cI != 0 {
		goto iy
	}
	tT = bh
iz:
	tU = bh + 4
	DL = *(*int32)(unsafe.Add(a, uint32(tU)))
	ha = ez
	jS = tU
	hb = c2
	hc = i
	hd = tT
	he = dx
	hf = bh
	hg = bF
	hh = 0
	hi = DL
	hj = eq
	hk = eA
	hl = eB
	hm = jQ
	hn = eC
	ho = jR
	hp = em
	hq = eD
	hr = dw
	hs = eE
	goto M
iy:
	m.StepsLeft = b - 1
	fn = Fn9842(m, 44)
	a = m.M
	b = m.StepsLeft
	if fn == 0 {
		goto aM
	}
	tQ = 8
	*(*int32)(unsafe.Add(a, uint32(fn))) = tQ
	tR = 0
	*(*int32)(unsafe.Add(a, uint32(fn+tQ))) = tR
	*(*int32)(unsafe.Add(a, uint32(fn+4))) = bh
	if cI == tR {
		goto aM
	}
	m6 = cI
iA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tS = *(*int32)(unsafe.Add(a, uint32(m6+8)))
	if tS != 0 {
		m6 = tS
		goto iA
	}
	*(*int32)(unsafe.Add(a, uint32(m6+8))) = fn
aM:
	if fn == 0 {
		dX = i
		dY = g
		cN = bh
		dZ = bF
		goto y
	}
	tT = bF
	goto iz
iw:
	ha = ez
	jS = m5
	hb = c2
	hc = i
	hd = bF
	he = dx
	hf = bh
	hg = bF
	hh = m7
	hi = 0
	hj = eq
	hk = eA
	hl = eB
	hm = jQ
	hn = eC
	ho = jR
	hp = em
	hq = eD
	hr = dw
	hs = eE
	goto M
c5:
	jT = p + o
	t1 = base.B2i32(uint32(jT) < uint32(ac))
	if uint32(jT) < uint32(ac) {
		bO = ha
		rO = t1
		rP = p
		rQ = hb
		ml = hc
		ad = hd
		fc = he
		o = jT
		ar = hf
		fd = hg
		as = hh
		at = hi
		fe = hj
		ff = hk
		bP = hl
		bQ = hm
		bR = hn
		bS = ho
		b9 = hp
		bT = hq
		bU = hr
		bV = hs
		goto b6
	}
	t2 = t1
	t3 = jT
	goto c6
c7:
	t4 = hb
	goto c8
da:
	hF = t5
	goto db
dc:
	t6 = DP
	goto dd
de:
	m.StepsLeft = b - 1
	DS = Fn7075(m, u, dA)
	a = m.M
	b = m.StepsLeft
	DT = m.G1
	if DT == 1 {
		x = dy
		y = u
		z = hF
		A = p
		B = jU
		C = ht
		D = cf
		E = hu
		F = fo
		G = g
		H = cg
		I = dz
		J = dA
		K = c3
		L = aq
		N = hv
		O = hw
		P = ac
		Q = hx
		R = hy
		S = hz
		T = hA
		U = hB
		V = hC
		W = bE
		X = bM
		Y = bN
		Z = hD
		aa = hE
		ab = 9
		goto c
	}
	jV = DS
	goto df
dg:
	if jV != 0 {
		na = jV
		jW = ht
		goto ae
	}
	m9 = dA + 12
	DV = *(*int32)(unsafe.Add(a, uint32(m9)))
	t7 = DV | 2
	*(*int32)(unsafe.Add(a, uint32(m9))) = t7
	t8 = t7
	t9 = m9
	goto dh
di:
	if jU == 0 {
		v = dy
		kr = jW
		ij = cf
		af = g
		ik = cg
		ks = dz
		goto N
	}
	ua = -5
	m.StepsLeft = b - 1
	c4 = Fn9842(m, 44)
	a = m.M
	b = m.StepsLeft
	if c4 == 0 {
		goto iB
	}
	ub = 0
	*(*int32)(unsafe.Add(a, uint32(c4))) = ub
	*(*int64)(unsafe.Add(a, uint32(c4+12))) = 0
	uc = c4 + 20
	*(*int32)(unsafe.Add(a, uint32(c4+8))) = uc
	*(*int32)(unsafe.Add(a, uint32(c4+4))) = uc
	m.StepsLeft = b - 1
	DX = Fn7158(m, c4, fo, ac)
	a = m.M
	b = m.StepsLeft
	if DX == ub {
		goto iC
	}
	m.StepsLeft = b - 1
	Fn7152(m, c4)
	a = m.M
	b = m.StepsLeft
	fp = 0
aN:
	ud = base.B2i32(fp == 0)
	if fp == 0 {
		hG = dy
		hH = u
		hI = ud
		hJ = p
		hK = fp
		fr = ua
		eI = cf
		hL = hu
		hM = fo
		hN = cg
		hO = dz
		hP = dA
		hQ = c3
		hR = hv
		hS = hw
		hT = hx
		hU = hy
		hV = hz
		hW = hA
		hX = hB
		hY = hC
		hZ = hD
		h0 = hE
		goto F
	}
	nb = ud
	ch = fp
	fq = ua
	goto dj
iB:
	fp = 0
	goto aN
iC:
	fp = c4
	goto aN
dk:
	m.StepsLeft = b - 1
	DZ = Fn7075(m, u, ch)
	a = m.M
	b = m.StepsLeft
	D0 = m.G1
	if D0 == 1 {
		x = dy
		y = u
		z = nb
		A = p
		B = ch
		C = fq
		D = cf
		E = hu
		F = fo
		G = g
		H = cg
		I = dz
		J = dA
		K = c3
		L = aq
		N = hv
		O = hw
		P = ac
		Q = hx
		R = hy
		S = hz
		T = hA
		U = hB
		V = hC
		W = bE
		X = bM
		Y = bN
		Z = hD
		aa = hE
		ab = 10
		goto c
	}
	jX = DZ
	goto dl
dm:
	if jX == 0 {
		goto iD
	}
	uo = jX
	up = p
	uq = cf
	ur = c3
iE:
	if ch == 0 {
		goto aO
	}
	bp = ch
iF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	us = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 2 <= uint32(us-8) {
		goto iG
	}
	Ep = *(*int32)(unsafe.Add(a, uint32(bp+4)))
	m.StepsLeft = b - 1
	Fn7152(m, Ep)
	a = m.M
	b = m.StepsLeft
	ut = *(*int32)(unsafe.Add(a, uint32(bp+8)))
	m.StepsLeft = b - 1
	Fn9843(m, bp)
	a = m.M
	b = m.StepsLeft
	if ut != 0 {
		bp = ut
		goto iF
	}
aO:
	uu = uo
	uv = up
	uw = uq
	ux = ur
	goto dn
iD:
	nc = ch + 12
	D2 = *(*int32)(unsafe.Add(a, uint32(nc)))
	*(*int32)(unsafe.Add(a, uint32(nc))) = D2 | 6
	if cg == 0 {
		goto aP
	}
	if c3 != 0 {
		goto aP
	}
	if cf == 0 {
		goto aQ
	}
	bm = cf
iH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ue = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 2 <= uint32(ue-8) {
		goto iI
	}
	D4 = *(*int32)(unsafe.Add(a, uint32(bm+4)))
	m.StepsLeft = b - 1
	Fn7152(m, D4)
	a = m.M
	b = m.StepsLeft
	uf = *(*int32)(unsafe.Add(a, uint32(bm+8)))
	m.StepsLeft = b - 1
	Fn9843(m, bm)
	a = m.M
	b = m.StepsLeft
	if uf != 0 {
		bm = uf
		goto iH
	}
aQ:
	m.StepsLeft = b - 1
	eG = Fn9842(m, 44)
	a = m.M
	b = m.StepsLeft
	if eG == 0 {
		goto iJ
	}
	ug = 8
	*(*int32)(unsafe.Add(a, uint32(eG))) = ug
	*(*int32)(unsafe.Add(a, uint32(eG+ug))) = 0
	*(*int32)(unsafe.Add(a, uint32(eG+4))) = cg
iJ:
	if eG != 0 {
		nj = eG
		jY = eG
		goto aR
	}
	if ch == 0 {
		goto aS
	}
	bn = ch
iK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uh = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 2 <= uint32(uh-8) {
		goto iL
	}
	Eb = *(*int32)(unsafe.Add(a, uint32(bn+4)))
	m.StepsLeft = b - 1
	Fn7152(m, Eb)
	a = m.M
	b = m.StepsLeft
	ui = *(*int32)(unsafe.Add(a, uint32(bn+8)))
	m.StepsLeft = b - 1
	Fn9843(m, bn)
	a = m.M
	b = m.StepsLeft
	if ui != 0 {
		bn = ui
		goto iK
	}
aS:
	if cg == 0 {
		goto aT
	}
	bo = cg
iM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uj = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 2 <= uint32(uj-8) {
		goto iN
	}
	Ei = *(*int32)(unsafe.Add(a, uint32(bo+4)))
	m.StepsLeft = b - 1
	Fn7152(m, Ei)
	a = m.M
	b = m.StepsLeft
	uk = *(*int32)(unsafe.Add(a, uint32(bo+8)))
	m.StepsLeft = b - 1
	Fn9843(m, bo)
	a = m.M
	b = m.StepsLeft
	if uk != 0 {
		bo = uk
		goto iM
	}
aT:
	e = fq
	f = g
	goto a
aR:
	m.StepsLeft = b - 1
	eH = Fn9842(m, 44)
	a = m.M
	b = m.StepsLeft
	if eH == 0 {
		goto aU
	}
	ul = 8
	*(*int32)(unsafe.Add(a, uint32(eH))) = ul
	um = 0
	*(*int32)(unsafe.Add(a, uint32(eH+ul))) = um
	*(*int32)(unsafe.Add(a, uint32(eH+4))) = ch
	if jY == um {
		goto aU
	}
	nk = jY
iO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	un = *(*int32)(unsafe.Add(a, uint32(nk+8)))
	if un != 0 {
		nk = un
		goto iO
	}
	*(*int32)(unsafe.Add(a, uint32(nk+8))) = eH
aU:
	if eH != 0 {
		v = dy
		kr = fq
		ij = nj
		af = g
		ik = cg
		ks = dz
		goto N
	}
	uo = eH
	up = nc
	uq = nj
	ur = jY
	goto iE
aP:
	if c3 != 0 {
		nj = cf
		jY = c3
		goto aR
	}
	v = dy
	kr = fq
	ij = cf
	af = g
	ik = ch
	ks = dz
	goto N
k:
	m.StepsLeft = b - 1
	Fn9843(m, bm)
	a = m.M
	b = m.StepsLeft
	goto aQ
iP:
	D9 = *(*int32)(unsafe.Add(a, uint32(bm+8)))
	m.StepsLeft = b - 1
	Fn7152(m, D9)
	a = m.M
	b = m.StepsLeft
	goto k
iQ:
	D8 = *(*int32)(unsafe.Add(a, uint32(bm+36)))
	m.StepsLeft = b - 1
	Fn9843(m, D8)
	a = m.M
	b = m.StepsLeft
	goto k
iR:
	D7 = *(*int32)(unsafe.Add(a, uint32(bm+24)))
	m.StepsLeft = b - 1
	Fn7152(m, D7)
	a = m.M
	b = m.StepsLeft
	goto k
iS:
	D6 = *(*int32)(unsafe.Add(a, uint32(bm+8)))
	m.StepsLeft = b - 1
	Fn7152(m, D6)
	a = m.M
	b = m.StepsLeft
	goto k
iT:
	ne = *(*int32)(unsafe.Add(a, uint32(bm+40)))
	if ne == 0 {
		goto k
	}
	D5 = *(*int32)(unsafe.Add(a, uint32(ne)))
	m.StepsLeft = b - 1
	Fn9843(m, D5)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9843(m, ne)
	a = m.M
	b = m.StepsLeft
	goto k
iI:
	switch ue {
	case 0:
	case 1:
		goto iT
	default:
		goto k
	case 4:
		goto iQ
	case 5:
		goto iS
	case 6:
		goto iR
	case 7:
		goto iP
	}
	D3 = *(*int32)(unsafe.Add(a, uint32(bm+16)))
	if D3 == 0 {
		goto k
	}
	nd = *(*int32)(unsafe.Add(a, uint32(bm+4)))
	if nd == 0 {
		goto k
	}
	if nd == bm+20 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn9843(m, nd)
	a = m.M
	b = m.StepsLeft
	goto k
l:
	m.StepsLeft = b - 1
	Fn9843(m, bn)
	a = m.M
	b = m.StepsLeft
	goto aS
iU:
	Eg = *(*int32)(unsafe.Add(a, uint32(bn+8)))
	m.StepsLeft = b - 1
	Fn7152(m, Eg)
	a = m.M
	b = m.StepsLeft
	goto l
iV:
	Ef = *(*int32)(unsafe.Add(a, uint32(bn+36)))
	m.StepsLeft = b - 1
	Fn9843(m, Ef)
	a = m.M
	b = m.StepsLeft
	goto l
iW:
	Ee = *(*int32)(unsafe.Add(a, uint32(bn+24)))
	m.StepsLeft = b - 1
	Fn7152(m, Ee)
	a = m.M
	b = m.StepsLeft
	goto l
iX:
	Ed = *(*int32)(unsafe.Add(a, uint32(bn+8)))
	m.StepsLeft = b - 1
	Fn7152(m, Ed)
	a = m.M
	b = m.StepsLeft
	goto l
iY:
	ng = *(*int32)(unsafe.Add(a, uint32(bn+40)))
	if ng == 0 {
		goto l
	}
	Ec = *(*int32)(unsafe.Add(a, uint32(ng)))
	m.StepsLeft = b - 1
	Fn9843(m, Ec)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9843(m, ng)
	a = m.M
	b = m.StepsLeft
	goto l
iL:
	switch uh {
	case 0:
	case 1:
		goto iY
	default:
		goto l
	case 4:
		goto iV
	case 5:
		goto iX
	case 6:
		goto iW
	case 7:
		goto iU
	}
	Ea = *(*int32)(unsafe.Add(a, uint32(bn+16)))
	if Ea == 0 {
		goto l
	}
	nf = *(*int32)(unsafe.Add(a, uint32(bn+4)))
	if nf == 0 {
		goto l
	}
	if nf == bn+20 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn9843(m, nf)
	a = m.M
	b = m.StepsLeft
	goto l
m:
	m.StepsLeft = b - 1
	Fn9843(m, bo)
	a = m.M
	b = m.StepsLeft
	goto aT
iZ:
	En = *(*int32)(unsafe.Add(a, uint32(bo+8)))
	m.StepsLeft = b - 1
	Fn7152(m, En)
	a = m.M
	b = m.StepsLeft
	goto m
i0:
	Em = *(*int32)(unsafe.Add(a, uint32(bo+36)))
	m.StepsLeft = b - 1
	Fn9843(m, Em)
	a = m.M
	b = m.StepsLeft
	goto m
i1:
	El = *(*int32)(unsafe.Add(a, uint32(bo+24)))
	m.StepsLeft = b - 1
	Fn7152(m, El)
	a = m.M
	b = m.StepsLeft
	goto m
i2:
	Ek = *(*int32)(unsafe.Add(a, uint32(bo+8)))
	m.StepsLeft = b - 1
	Fn7152(m, Ek)
	a = m.M
	b = m.StepsLeft
	goto m
i3:
	ni = *(*int32)(unsafe.Add(a, uint32(bo+40)))
	if ni == 0 {
		goto m
	}
	Ej = *(*int32)(unsafe.Add(a, uint32(ni)))
	m.StepsLeft = b - 1
	Fn9843(m, Ej)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9843(m, ni)
	a = m.M
	b = m.StepsLeft
	goto m
iN:
	switch uj {
	case 0:
	case 1:
		goto i3
	default:
		goto m
	case 4:
		goto i0
	case 5:
		goto i2
	case 6:
		goto i1
	case 7:
		goto iZ
	}
	Eh = *(*int32)(unsafe.Add(a, uint32(bo+16)))
	if Eh == 0 {
		goto m
	}
	nh = *(*int32)(unsafe.Add(a, uint32(bo+4)))
	if nh == 0 {
		goto m
	}
	if nh == bo+20 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn9843(m, nh)
	a = m.M
	b = m.StepsLeft
	goto m
n:
	m.StepsLeft = b - 1
	Fn9843(m, bp)
	a = m.M
	b = m.StepsLeft
	goto aO
i4:
	Eu = *(*int32)(unsafe.Add(a, uint32(bp+8)))
	m.StepsLeft = b - 1
	Fn7152(m, Eu)
	a = m.M
	b = m.StepsLeft
	goto n
i5:
	Et = *(*int32)(unsafe.Add(a, uint32(bp+36)))
	m.StepsLeft = b - 1
	Fn9843(m, Et)
	a = m.M
	b = m.StepsLeft
	goto n
i6:
	Es = *(*int32)(unsafe.Add(a, uint32(bp+24)))
	m.StepsLeft = b - 1
	Fn7152(m, Es)
	a = m.M
	b = m.StepsLeft
	goto n
i7:
	Er = *(*int32)(unsafe.Add(a, uint32(bp+8)))
	m.StepsLeft = b - 1
	Fn7152(m, Er)
	a = m.M
	b = m.StepsLeft
	goto n
i8:
	nm = *(*int32)(unsafe.Add(a, uint32(bp+40)))
	if nm == 0 {
		goto n
	}
	Eq = *(*int32)(unsafe.Add(a, uint32(nm)))
	m.StepsLeft = b - 1
	Fn9843(m, Eq)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9843(m, nm)
	a = m.M
	b = m.StepsLeft
	goto n
iG:
	switch us {
	case 0:
	case 1:
		goto i8
	default:
		goto n
	case 4:
		goto i5
	case 5:
		goto i7
	case 6:
		goto i6
	case 7:
		goto i4
	}
	Eo = *(*int32)(unsafe.Add(a, uint32(bp+16)))
	if Eo == 0 {
		goto n
	}
	nl = *(*int32)(unsafe.Add(a, uint32(bp+4)))
	if nl == 0 {
		goto n
	}
	if nl == bp+20 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn9843(m, nl)
	a = m.M
	b = m.StepsLeft
	goto n
do:
	if eI == 0 {
		goto aV
	}
	bq = eI
i9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uy = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 2 <= uint32(uy-8) {
		goto ja
	}
	Ex = *(*int32)(unsafe.Add(a, uint32(bq+4)))
	m.StepsLeft = b - 1
	Fn7152(m, Ex)
	a = m.M
	b = m.StepsLeft
	uz = *(*int32)(unsafe.Add(a, uint32(bq+8)))
	m.StepsLeft = b - 1
	Fn9843(m, bq)
	a = m.M
	b = m.StepsLeft
	if uz != 0 {
		bq = uz
		goto i9
	}
aV:
	e = fr
	f = g
	goto a
o:
	m.StepsLeft = b - 1
	Fn9843(m, bq)
	a = m.M
	b = m.StepsLeft
	goto aV
jb:
	EC = *(*int32)(unsafe.Add(a, uint32(bq+8)))
	m.StepsLeft = b - 1
	Fn7152(m, EC)
	a = m.M
	b = m.StepsLeft
	goto o
jc:
	EB = *(*int32)(unsafe.Add(a, uint32(bq+36)))
	m.StepsLeft = b - 1
	Fn9843(m, EB)
	a = m.M
	b = m.StepsLeft
	goto o
jd:
	EA = *(*int32)(unsafe.Add(a, uint32(bq+24)))
	m.StepsLeft = b - 1
	Fn7152(m, EA)
	a = m.M
	b = m.StepsLeft
	goto o
je:
	Ez = *(*int32)(unsafe.Add(a, uint32(bq+8)))
	m.StepsLeft = b - 1
	Fn7152(m, Ez)
	a = m.M
	b = m.StepsLeft
	goto o
jf:
	no = *(*int32)(unsafe.Add(a, uint32(bq+40)))
	if no == 0 {
		goto o
	}
	Ey = *(*int32)(unsafe.Add(a, uint32(no)))
	m.StepsLeft = b - 1
	Fn9843(m, Ey)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9843(m, no)
	a = m.M
	b = m.StepsLeft
	goto o
ja:
	switch uy {
	case 0:
	case 1:
		goto jf
	default:
		goto o
	case 4:
		goto jc
	case 5:
		goto je
	case 6:
		goto jd
	case 7:
		goto jb
	}
	Ew = *(*int32)(unsafe.Add(a, uint32(bq+16)))
	if Ew == 0 {
		goto o
	}
	nn = *(*int32)(unsafe.Add(a, uint32(bq+4)))
	if nn == 0 {
		goto o
	}
	if nn == bq+20 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn9843(m, nn)
	a = m.M
	b = m.StepsLeft
	goto o
dq:
	if j0 == 0 {
		goto aW
	}
	br = j0
jg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u0 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 2 <= uint32(u0-8) {
		goto jh
	}
	EF = *(*int32)(unsafe.Add(a, uint32(br+4)))
	m.StepsLeft = b - 1
	Fn7152(m, EF)
	a = m.M
	b = m.StepsLeft
	u1 = *(*int32)(unsafe.Add(a, uint32(br+8)))
	m.StepsLeft = b - 1
	Fn9843(m, br)
	a = m.M
	b = m.StepsLeft
	if u1 != 0 {
		br = u1
		goto jg
	}
aW:
	if jZ == 0 {
		goto aX
	}
	bs = jZ
ji:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u2 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 2 <= uint32(u2-8) {
		goto jj
	}
	EM = *(*int32)(unsafe.Add(a, uint32(bs+4)))
	m.StepsLeft = b - 1
	Fn7152(m, EM)
	a = m.M
	b = m.StepsLeft
	u3 = *(*int32)(unsafe.Add(a, uint32(bs+8)))
	m.StepsLeft = b - 1
	Fn9843(m, bs)
	a = m.M
	b = m.StepsLeft
	if u3 != 0 {
		bs = u3
		goto ji
	}
aX:
	e = np
	f = nq
	goto a
p:
	m.StepsLeft = b - 1
	Fn9843(m, br)
	a = m.M
	b = m.StepsLeft
	goto aW
jk:
	EK = *(*int32)(unsafe.Add(a, uint32(br+8)))
	m.StepsLeft = b - 1
	Fn7152(m, EK)
	a = m.M
	b = m.StepsLeft
	goto p
jl:
	EJ = *(*int32)(unsafe.Add(a, uint32(br+36)))
	m.StepsLeft = b - 1
	Fn9843(m, EJ)
	a = m.M
	b = m.StepsLeft
	goto p
jm:
	EI = *(*int32)(unsafe.Add(a, uint32(br+24)))
	m.StepsLeft = b - 1
	Fn7152(m, EI)
	a = m.M
	b = m.StepsLeft
	goto p
jn:
	EH = *(*int32)(unsafe.Add(a, uint32(br+8)))
	m.StepsLeft = b - 1
	Fn7152(m, EH)
	a = m.M
	b = m.StepsLeft
	goto p
jo:
	ns = *(*int32)(unsafe.Add(a, uint32(br+40)))
	if ns == 0 {
		goto p
	}
	EG = *(*int32)(unsafe.Add(a, uint32(ns)))
	m.StepsLeft = b - 1
	Fn9843(m, EG)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9843(m, ns)
	a = m.M
	b = m.StepsLeft
	goto p
jh:
	switch u0 {
	case 0:
	case 1:
		goto jo
	default:
		goto p
	case 4:
		goto jl
	case 5:
		goto jn
	case 6:
		goto jm
	case 7:
		goto jk
	}
	EE = *(*int32)(unsafe.Add(a, uint32(br+16)))
	if EE == 0 {
		goto p
	}
	nr = *(*int32)(unsafe.Add(a, uint32(br+4)))
	if nr == 0 {
		goto p
	}
	if nr == br+20 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn9843(m, nr)
	a = m.M
	b = m.StepsLeft
	goto p
q:
	m.StepsLeft = b - 1
	Fn9843(m, bs)
	a = m.M
	b = m.StepsLeft
	goto aX
jp:
	ER = *(*int32)(unsafe.Add(a, uint32(bs+8)))
	m.StepsLeft = b - 1
	Fn7152(m, ER)
	a = m.M
	b = m.StepsLeft
	goto q
jq:
	EQ = *(*int32)(unsafe.Add(a, uint32(bs+36)))
	m.StepsLeft = b - 1
	Fn9843(m, EQ)
	a = m.M
	b = m.StepsLeft
	goto q
jr:
	EP = *(*int32)(unsafe.Add(a, uint32(bs+24)))
	m.StepsLeft = b - 1
	Fn7152(m, EP)
	a = m.M
	b = m.StepsLeft
	goto q
js:
	EO = *(*int32)(unsafe.Add(a, uint32(bs+8)))
	m.StepsLeft = b - 1
	Fn7152(m, EO)
	a = m.M
	b = m.StepsLeft
	goto q
jt:
	nu = *(*int32)(unsafe.Add(a, uint32(bs+40)))
	if nu == 0 {
		goto q
	}
	EN = *(*int32)(unsafe.Add(a, uint32(nu)))
	m.StepsLeft = b - 1
	Fn9843(m, EN)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9843(m, nu)
	a = m.M
	b = m.StepsLeft
	goto q
jj:
	switch u2 {
	case 0:
	case 1:
		goto jt
	default:
		goto q
	case 4:
		goto jq
	case 5:
		goto js
	case 6:
		goto jr
	case 7:
		goto jp
	}
	EL = *(*int32)(unsafe.Add(a, uint32(bs+16)))
	if EL == 0 {
		goto q
	}
	nt = *(*int32)(unsafe.Add(a, uint32(bs+4)))
	if nt == 0 {
		goto q
	}
	if nt == bs+20 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn9843(m, nt)
	a = m.M
	b = m.StepsLeft
	goto q
ds:
	nw = *(*int32)(unsafe.Add(a, uint32(bt+4)))
	u6 = base.B2i32(base.I32_popcnt(nw) != 1)
	if base.I32_popcnt(nw) != 1 {
		fV = bt
		fW = nv
		fX = u6
		eR = ah
		fY = c5
		fZ = c6
		goto C
	}
	ft = base.I32_ctz(nw) - 10
	eJ = 0
	h1 = u6
	goto dt
du:
	switch ft {
	case 0:
		goto ju
	case 1:
		goto jv
	case 2:
	case 3:
		nC = fs
		vi = ft
		nD = eJ
		vj = h1
		goto dC
	default:
		e = eJ
		f = ah
		goto a
	}
	nx = *(*int32)(unsafe.Add(a, uint32(bt+8)))
	u7 = 3
	u8 = *(*int32)(unsafe.Add(a, uint32(nx)))
	if int32(1)<<(uint(u8)%32)&2031 == 0 {
		goto jw
	}
	fu = nx
	u9 = u8
jx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ny = 0
	switch u9 - 5 {
	case 0:
		vc = 8
		goto aY
	case 1:
		goto jy
	case 2:
		goto jz
	case 3, 4:
		goto jA
	default:
		j1 = ny
	}
W:
	h2 = j1
H:
	vf = 0
	vg = base.B2i32(h2 == vf)
	if vg == vf {
		goto jB
	}
	h3 = fs | 64
	h4 = nx
	j2 = vg
	goto dv
jv:
	EV = *(*int32)(unsafe.Add(a, uint32(bt+8)))
	bG = EV
	ck = bZ
	b2 = fs | 130
	b3 = b0
	f1 = ft
	eS = eJ
	f2 = h1
	cl = dB
	cm = dC
	bH = ah
	b4 = c5
	b5 = c6
	cn = dD
	co = dE
	cp = dF
	cq = dG
	cr = dH
	cs = dI
	ct = dJ
	cu = dK
	cv = dL
	cw = dM
	cx = dN
	cy = dO
	cz = dP
	cA = dQ
	cB = dR
	cC = dS
	cD = dT
	cE = dU
	goto E
ju:
	EU = *(*int32)(unsafe.Add(a, uint32(bt+8)))
	bG = EU
	ck = bZ
	b2 = fs | 128
	b3 = b0
	f1 = ft
	eS = eJ
	f2 = h1
	cl = dB
	cm = dC
	bH = ah
	b4 = c5
	b5 = c6
	cn = dD
	co = dE
	cp = dF
	cq = dG
	cr = dH
	cs = dI
	ct = dJ
	cu = dK
	cv = dL
	cw = dM
	cx = dN
	cy = dO
	cz = dP
	cA = dQ
	cB = dR
	cC = dS
	cD = dT
	cE = dU
	goto E
jw:
	h2 = 1
	goto H
aZ:
	vd = 1
	ve = *(*int32)(unsafe.Add(a, uint32(nA)))
	if vd<<(uint(ve)%32)&2031 != 0 {
		fu = nA
		u9 = ve
		goto jx
	}
	j1 = vd
	goto W
aY:
	E0 = *(*int32)(unsafe.Add(a, uint32(fu+vc)))
	nA = E0
	goto aZ
jz:
	EZ = *(*int32)(unsafe.Add(a, uint32(fu+4)))
	if EZ&78823 == 0 {
		goto jC
	}
	vb = *(*int32)(unsafe.Add(a, uint32(fu+8)))
	if vb != 0 {
		nA = vb
		goto aZ
	}
	j1 = ny
	goto W
jy:
	EY = *(*int32)(unsafe.Add(a, uint32(fu+8)))
	if EY&u7 != 0 {
		vc = 24
		goto aY
	}
	h2 = 1
	goto H
jA:
	nz = fu
jD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	EW = *(*int32)(unsafe.Add(a, uint32(nz+4)))
	m.StepsLeft = b - 1
	EX = Fn7076(m, EW, u7)
	a = m.M
	b = m.StepsLeft
	if EX != 0 {
		goto jE
	}
	va = *(*int32)(unsafe.Add(a, uint32(nz+8)))
	if va != 0 {
		nz = va
		goto jD
	}
	j1 = ny
	goto W
jE:
	h2 = 1
	goto H
jC:
	h2 = 1
	goto H
jB:
	e = -122
	f = ah
	goto a
dw:
	m.StepsLeft = b - 1
	E2 = Fn7065(m, h4, bZ, h3, b0)
	a = m.M
	b = m.StepsLeft
	E3 = m.G1
	if E3 == 1 {
		x = bt
		y = bZ
		z = h3
		A = b0
		B = h4
		C = eJ
		D = j2
		E = dB
		F = dC
		G = ah
		H = c5
		I = c6
		J = dD
		K = dF
		L = dG
		N = dH
		O = dI
		P = dJ
		Q = dK
		R = dL
		S = dM
		T = dN
		U = dO
		V = dP
		W = dQ
		X = dR
		Y = dS
		Z = dT
		aa = dU
		ab = 11
		goto c
	}
	h5 = E2
	goto dx
dy:
	vh = E4
	goto dz
dA:
	m.StepsLeft = b - 1
	E6 = Fn7077(m, bt, bZ, b0)
	a = m.M
	b = m.StepsLeft
	E7 = m.G1
	if E7 == 1 {
		x = bt
		y = bZ
		z = h3
		A = b0
		B = h4
		C = h5
		D = j2
		E = dB
		F = dC
		G = ah
		H = c5
		I = c6
		J = dD
		K = dF
		L = dG
		N = dH
		O = dI
		P = dJ
		Q = dK
		R = dL
		S = dM
		T = dN
		U = dO
		V = dP
		W = dQ
		X = dR
		Y = dS
		Z = dT
		aa = dU
		ab = 12
		goto c
	}
	nB = E6
	goto dB
dD:
	nE = *(*int32)(unsafe.Add(a, uint32(bt+8)))
	vk = 2
	vl = *(*int32)(unsafe.Add(a, uint32(nE)))
	if int32(1)<<(uint(vl)%32)&2031 == 0 {
		goto jF
	}
	fv = nE
	vm = vl
jG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nF = 0
	switch vm - 5 {
	case 0:
		vp = 8
		goto a0
	case 1:
		goto jH
	case 2:
		goto jI
	case 3, 4:
		goto jJ
	default:
		j3 = nF
	}
X:
	h6 = j3
I:
	vs = 0
	vt = base.B2i32(h6 == vs)
	if vt == vs {
		goto jK
	}
	h7 = nC | 66
	h8 = nE
	j4 = vt
	goto dE
jF:
	h6 = 1
	goto I
a1:
	vq = 1
	vr = *(*int32)(unsafe.Add(a, uint32(nH)))
	if vq<<(uint(vr)%32)&2031 != 0 {
		fv = nH
		vm = vr
		goto jG
	}
	j3 = vq
	goto X
a0:
	Fe = *(*int32)(unsafe.Add(a, uint32(fv+vp)))
	nH = Fe
	goto a1
jI:
	Fd = *(*int32)(unsafe.Add(a, uint32(fv+4)))
	if Fd&78823 == 0 {
		goto jL
	}
	vo = *(*int32)(unsafe.Add(a, uint32(fv+8)))
	if vo != 0 {
		nH = vo
		goto a1
	}
	j3 = nF
	goto X
jH:
	Fc = *(*int32)(unsafe.Add(a, uint32(fv+8)))
	if Fc&vk != 0 {
		vp = 24
		goto a0
	}
	h6 = 1
	goto I
jJ:
	nG = fv
jM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Fa = *(*int32)(unsafe.Add(a, uint32(nG+4)))
	m.StepsLeft = b - 1
	Fb = Fn7076(m, Fa, vk)
	a = m.M
	b = m.StepsLeft
	if Fb != 0 {
		goto jN
	}
	vn = *(*int32)(unsafe.Add(a, uint32(nG+8)))
	if vn != 0 {
		nG = vn
		goto jM
	}
	j3 = nF
	goto X
jN:
	h6 = 1
	goto I
jL:
	h6 = 1
	goto I
jK:
	e = -122
	f = ah
	goto a
dF:
	m.StepsLeft = b - 1
	Fg = Fn7065(m, h8, bZ, h7, b0)
	a = m.M
	b = m.StepsLeft
	Fh = m.G1
	if Fh == 1 {
		x = bt
		y = bZ
		z = h7
		A = b0
		B = h8
		C = nD
		D = j4
		E = dB
		F = dC
		G = ah
		H = c5
		I = c6
		J = dD
		K = dF
		L = dG
		N = dH
		O = dI
		P = dJ
		Q = dK
		R = dL
		S = dM
		T = dN
		U = dO
		V = dP
		W = dQ
		X = dR
		Y = dS
		Z = dT
		aa = dU
		ab = 13
		goto c
	}
	h9 = Fg
	goto dG
dH:
	vu = Fi
	goto dI
dJ:
	m.StepsLeft = b - 1
	Fk = Fn7077(m, bt, bZ, b0)
	a = m.M
	b = m.StepsLeft
	Fl = m.G1
	if Fl == 1 {
		x = bt
		y = bZ
		z = h7
		A = b0
		B = h8
		C = h9
		D = j4
		E = dB
		F = dC
		G = ah
		H = c5
		I = c6
		J = dD
		K = dF
		L = dG
		N = dH
		O = dI
		P = dJ
		Q = dK
		R = dL
		S = dM
		T = dN
		U = dO
		V = dP
		W = dQ
		X = dR
		Y = dS
		Z = dT
		aa = dU
		ab = 14
		goto c
	}
	nI = Fk
	goto dK
dM:
	nK = *(*int32)(unsafe.Add(a, uint32(au+8)))
	vx = base.B2i32(base.I32_popcnt(nK) != 1)
	if base.I32_popcnt(nK) != 1 {
		fV = au
		fW = nJ
		fX = vx
		eR = ae
		fY = eL
		fZ = eM
		goto C
	}
	fO = base.I32_ctz(nK)
	eN = 0
	j5 = vx
	goto dN
dO:
	switch fO {
	case 0:
		ib = fw
		vC = fO
		vD = eN
		goto dT
	case 1:
		j7 = fw
		vL = fO
		nO = eN
		goto dV
	case 2:
	case 3:
		goto jO
	case 4:
		vz = fO
		vA = j5
		goto a2
	default:
		e = eN
		f = ae
		goto a
	}
	Fw = *(*int32)(unsafe.Add(a, uint32(au+24)))
	j6 = fw | 128
	c8 = Fw
	goto dP
a2:
	Fv = *(*int32)(unsafe.Add(a, uint32(au+24)))
	bG = Fv
	ck = c7
	b2 = fw
	b3 = cL
	f1 = vz
	eS = eN
	f2 = vA
	cl = fx
	cm = eK
	bH = ae
	b4 = eL
	b5 = eM
	cn = fy
	co = fz
	cp = fA
	cq = dV
	cr = ia
	cs = fB
	ct = fC
	cu = fD
	cv = fE
	cw = fF
	cx = fG
	cy = fH
	cz = fI
	cA = fJ
	cB = fK
	cC = fL
	cD = fM
	cE = fN
	goto E
jO:
	Fp = int32(*(*uint8)(unsafe.Add(a, uint32(au+5))))
	if Fp&8 != 0 {
		goto Y
	}
	Fq = *(*int32)(unsafe.Add(a, uint32(eK)))
	if Fq <= 0 {
		goto Y
	}
	Fr = *(*int32)(unsafe.Add(a, uint32(cL+12)))
	Fs = int32(*(*uint8)(unsafe.Add(a, uint32(Fr+8))))
	if Fs&128 == 0 {
		goto Y
	}
	Ft = int32(*(*uint8)(unsafe.Add(a, uint32(cL)+1)))
	if Ft&1 == 0 {
		e = -209
		f = ae
		goto a
	}
Y:
	nL = *(*int32)(unsafe.Add(a, uint32(fx)))
	vy = *(*int32)(unsafe.Add(a, uint32(au+12)))
	Fu = base.B2i32(vy <= nL)
	if vy <= nL {
		vz = Fu
		vA = nL
		goto a2
	}
	e = -208
	f = ae
	goto a
dQ:
	m.StepsLeft = b - 1
	Fy = Fn7065(m, c8, c7, j6, cL)
	a = m.M
	b = m.StepsLeft
	Fz = m.G1
	if Fz == 1 {
		x = au
		y = c7
		z = j6
		A = cL
		B = c8
		C = eN
		D = j5
		E = fx
		F = eK
		G = ae
		H = eL
		I = eM
		J = fy
		K = fA
		L = dV
		N = ia
		O = fB
		P = fC
		Q = fD
		R = fE
		S = fF
		T = fG
		U = fH
		V = fI
		W = fJ
		X = fK
		Y = fL
		Z = fM
		aa = fN
		ab = 15
		goto c
	}
	dW = Fy
	goto dR
dS:
	FB = *(*int32)(unsafe.Add(a, uint32(c8)))
	if FB != 5 {
		e = dW
		f = ae
		goto a
	}
	FC = *(*int32)(unsafe.Add(a, uint32(c8+16)))
	if FC != -1 {
		e = dW
		f = ae
		goto a
	}
	FD = *(*int32)(unsafe.Add(a, uint32(c8+12)))
	if 1 < FD {
		e = dW
		f = ae
		goto a
	}
	FE = *(*int32)(unsafe.Add(a, uint32(c8+20)))
	if FE == 0 {
		e = dW
		f = ae
		goto a
	}
	FF = *(*int32)(unsafe.Add(a, uint32(c8+8)))
	FG = *(*int32)(unsafe.Add(a, uint32(FF)))
	if 4 < uint32(FG) {
		e = dW
		f = ae
		goto a
	}
	vB = au + 4
	FH = *(*int32)(unsafe.Add(a, uint32(vB)))
	*(*int32)(unsafe.Add(a, uint32(vB))) = FH | 64
	e = dW
	f = ae
	goto a
dU:
	if ib&27 != 0 {
		goto jP
	}
	vI = eM
jQ:
	vJ = 4
	nM = au + vJ
	ic = *(*int32)(unsafe.Add(a, uint32(nM)))
	nN = int32(uint32(ic)>>(uint(vJ)%32))&16 | ib
	FK = base.B2i32(ic&128 == 0)
	if ic&128 == 0 {
		goto jR
	}
	vK = nN | 32
jS:
	FL = *(*int32)(unsafe.Add(a, uint32(au+24)))
	bG = FL
	ck = c7
	b2 = vK
	b3 = cL
	f1 = ic
	eS = nN
	f2 = FK
	cl = fx
	cm = eK
	bH = ae
	b4 = eL
	b5 = vI
	cn = fy
	co = fz
	cp = fA
	cq = dV
	cr = nM
	cs = fB
	ct = fC
	cu = fD
	cv = fE
	cw = fF
	cx = fG
	cy = fH
	cz = fI
	cA = fJ
	cB = fK
	cC = fL
	cD = fM
	cE = fN
	goto E
jP:
	FJ = *(*int32)(unsafe.Add(a, uint32(dV)))
	vE = 1
	vF = *(*int32)(unsafe.Add(a, uint32(au+12)))
	vG = vE << (uint(vF) % 32)
	if 32 <= vF {
		goto jT
	}
	vH = vG
jU:
	*(*int32)(unsafe.Add(a, uint32(dV))) = FJ | vH
	vI = vG
	goto jQ
jT:
	vH = vE
	goto jU
jR:
	if ib&32 != 0 {
		goto jV
	}
jW:
	vK = nN
	goto jS
jV:
	*(*int32)(unsafe.Add(a, uint32(nM))) = ic | 128
	goto jW
dW:
	nP = c7 + 52
	FN = *(*int32)(unsafe.Add(a, uint32(nP)))
	vM = *(*int32)(unsafe.Add(a, uint32(au+16)))
	*(*int32)(unsafe.Add(a, uint32(nP))) = vM
	FO = *(*int32)(unsafe.Add(a, uint32(au+24)))
	j8 = FO
	j9 = nP
	nQ = vM
	ka = FN
	goto dX
dY:
	m.StepsLeft = b - 1
	FQ = Fn7065(m, j8, c7, j7, cL)
	a = m.M
	b = m.StepsLeft
	FR = m.G1
	if FR == 1 {
		x = j8
		y = c7
		z = j7
		A = cL
		B = j9
		C = nO
		D = nQ
		E = ka
		F = eK
		G = ae
		H = eL
		I = eM
		J = fy
		K = fA
		L = dV
		N = ia
		O = fB
		P = fC
		Q = fD
		R = fE
		S = fF
		T = fG
		U = fH
		V = fI
		W = fJ
		X = fK
		Y = fL
		Z = fM
		aa = fN
		ab = 16
		goto c
	}
	nR = FQ
	goto dZ
d0:
	*(*int32)(unsafe.Add(a, uint32(j9))) = ka
	e = nR
	f = ae
	goto a
d2:
	if id&4 != 0 {
		goto jX
	}
jY:
	vR = *(*int32)(unsafe.Add(a, uint32(c+16)))
	FV = *(*int32)(unsafe.Add(a, uint32(c+8)))
	cM = FV
	fQ = vR
	ob = base.B2i32(vR == -1)
	goto d3
jX:
	vQ = c + 4
	FU = *(*int32)(unsafe.Add(a, uint32(vQ)))
	*(*int32)(unsafe.Add(a, uint32(vQ))) = FU | 4096
	goto jY
d4:
	vS = base.B2i32(fQ <= 0)
	if fQ <= 0 {
		kf = fQ
		oj = vS
		ok = ie
		goto af
	}
	oc = vS
	goto d5
d6:
	m.StepsLeft = b - 1
	FY = Fn7078(m, cM, bu, fP)
	a = m.M
	b = m.StepsLeft
	FZ = m.G1
	if FZ == 1 {
		x = c
		y = kb
		z = id
		A = fP
		B = cM
		C = fQ
		D = oc
		E = ie
		F = nS
		G = bu
		H = kc
		I = kd
		J = nT
		K = nV
		L = nW
		N = nX
		O = nY
		P = nZ
		Q = n0
		R = n1
		S = n2
		T = n3
		U = n4
		V = n5
		W = n6
		X = n7
		Y = n8
		Z = n9
		aa = oa
		ab = 17
		goto c
	}
	ig = FY
	goto d7
d8:
	if ig != 0 {
		e = ig
		f = bu
		goto a
	}
	vT = *(*int32)(unsafe.Add(a, uint32(bu)))
	if vT != 0 {
		kf = ig
		oj = vT
		ok = ie
		goto af
	}
	od = c + 24
	*(*int32)(unsafe.Add(a, uint32(od))) = 1
	eO = cM
jZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ih = 0
	F1 = *(*int32)(unsafe.Add(a, uint32(eO)))
	switch F1 - 5 {
	case 0:
		goto j0
	case 1:
		goto j1
	default:
		fR = ih
	case 3, 4:
		goto j2
	case 5:
		goto j3
	}
D:
	ke = fR
j4:
	vY = 1
	if uint32(vY) < uint32(ke) {
		goto j5
	}
	oi = vY
j6:
	*(*int32)(unsafe.Add(a, uint32(od))) = oi
	vZ = od
	v0 = oi
	v1 = ke
	goto d9
Z:
	F5 = *(*int32)(unsafe.Add(a, uint32(eO+oh)))
	eO = F5
	goto jZ
j7:
	ke = 3
	goto j4
j1:
	vW = *(*int32)(unsafe.Add(a, uint32(eO+8)))
	if base.I32_popcnt(vW) != 1 {
		fR = ih
		goto D
	}
	vX = base.I32_ctz(vW)
	if uint32(vX-1) < 4 {
		goto j8
	}
	if vX != 0 {
		fR = ih
		goto D
	}
	fR = 2
	goto D
j0:
	F4 = *(*int32)(unsafe.Add(a, uint32(eO+16)))
	if F4 == 0 {
		fR = ih
		goto D
	}
	oh = 8
	goto Z
j3:
	F3 = int32(*(*uint8)(unsafe.Add(a, uint32(eO+4))))
	if F3&128 != 0 {
		goto j7
	}
	oh = 20
	goto Z
j2:
	oe = eO
	of = ih
j9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F2 = *(*int32)(unsafe.Add(a, uint32(oe+4)))
	m.StepsLeft = b - 1
	vU = Fn7079(m, F2)
	a = m.M
	b = m.StepsLeft
	if uint32(of) < uint32(vU) {
		goto ka
	}
	og = of
kb:
	vV = *(*int32)(unsafe.Add(a, uint32(oe+8)))
	if vV != 0 {
		oe = vV
		of = og
		goto j9
	}
	fR = og
	goto D
ka:
	og = vU
	goto kb
j8:
	oh = 24
	goto Z
j5:
	oi = ke
	goto j6
ea:
	v2 = 12
	F7 = *(*int32)(unsafe.Add(a, uint32(c+v2)))
	F8 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if F7 == F8 {
		goto kc
	}
	ol = v2
kd:
	om = ol | id
	on = ol
	goto eb
kc:
	ol = 4
	goto kd
ec:
	m.StepsLeft = b - 1
	Ga = Fn7065(m, cM, kb, om, fP)
	a = m.M
	b = m.StepsLeft
	Gb = m.G1
	if Gb == 1 {
		x = c
		y = kb
		z = om
		A = fP
		B = cM
		C = kf
		D = on
		E = ok
		F = nS
		G = bu
		H = kc
		I = kd
		J = nT
		K = nV
		L = nW
		N = nX
		O = nY
		P = nZ
		Q = n0
		R = n1
		S = n2
		T = n3
		U = n4
		V = n5
		W = n6
		X = n7
		Y = n8
		Z = n9
		aa = oa
		ab = 18
		goto c
	}
	kg = Ga
	goto ed
ee:
	if kg != 0 {
		e = kg
		f = bu
		goto a
	}
	oo = 0
	Gd = *(*int32)(unsafe.Add(a, uint32(cM)))
	if Gd != 0 {
		e = oo
		f = bu
		goto a
	}
	op = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if op < 2 {
		e = oo
		f = bu
		goto a
	}
	v3 = cM + 4
	v4 = *(*int32)(unsafe.Add(a, uint32(v3)))
	v5 = cM + 8
	v6 = *(*int32)(unsafe.Add(a, uint32(v5)))
	m.StepsLeft = b - 1
	c9 = Fn9842(m, 44)
	a = m.M
	b = m.StepsLeft
	if c9 == 0 {
		goto ke
	}
	v7 = 0
	*(*int32)(unsafe.Add(a, uint32(c9))) = v7
	*(*int64)(unsafe.Add(a, uint32(c9+12))) = 0
	v8 = c9 + 20
	*(*int32)(unsafe.Add(a, uint32(c9+8))) = v8
	*(*int32)(unsafe.Add(a, uint32(c9+4))) = v8
	m.StepsLeft = b - 1
	Ge = Fn7158(m, c9, v4, v6)
	a = m.M
	b = m.StepsLeft
	if Ge == v7 {
		goto kf
	}
	m.StepsLeft = b - 1
	Fn7152(m, c9)
	a = m.M
	b = m.StepsLeft
	h = 0
a3:
	if h == 0 {
		goto kg
	}
	v9 = 12
	Gf = *(*int32)(unsafe.Add(a, uint32(cM+v9)))
	*(*int32)(unsafe.Add(a, uint32(h+v9))) = Gf
	wa = v6 - v4
	wb = wa
	kh = 1
kh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if kh != op {
		goto ki
	}
	ki = op
kj:
	kj = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if base.B2i32(kj <= ki)&base.B2i32(kj != -1) != 0 {
		goto kk
	}
	wd = c + 12
	Gg = *(*int32)(unsafe.Add(a, uint32(wd)))
	*(*int32)(unsafe.Add(a, uint32(wd))) = Gg - ki
	if kj != -1 {
		goto kl
	}
km:
	we = -5
	m.StepsLeft = b - 1
	q = Fn9842(m, 44)
	a = m.M
	b = m.StepsLeft
	if q != 0 {
		goto kn
	}
ko:
	if q != 0 {
		goto kp
	}
	ko = h
	ou = we
a4:
	if ko == 0 {
		goto a5
	}
	bw = ko
kq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wG = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 2 <= uint32(wG-8) {
		goto kr
	}
	GS = *(*int32)(unsafe.Add(a, uint32(bw+4)))
	m.StepsLeft = b - 1
	Fn7152(m, GS)
	a = m.M
	b = m.StepsLeft
	wH = *(*int32)(unsafe.Add(a, uint32(bw+8)))
	m.StepsLeft = b - 1
	Fn9843(m, bw)
	a = m.M
	b = m.StepsLeft
	if wH != 0 {
		bw = wH
		goto kq
	}
a5:
	e = ou
	f = bu
	goto a
ke:
	h = 0
	goto a3
kf:
	h = c9
	goto a3
kg:
	e = -5
	f = bu
	goto a
kp:
	ww = *(*int32)(unsafe.Add(a, uint32(q)+40))
	GH = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(q)+40)) = GH
	Iy = *(*int64)(unsafe.Add(a, uint32(q)+32))
	Iz = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = Iz
	IA = *(*int64)(unsafe.Add(a, uint32(q)+24))
	IB = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = IB
	IC = *(*int64)(unsafe.Add(a, uint32(q)+16))
	ID = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = ID
	IE = *(*int64)(unsafe.Add(a, uint32(q)+8))
	IF = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = IF
	IG = *(*int64)(unsafe.Add(a, uint32(q)))
	IH = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(q))) = IH
	GI = m.G0
	cj = GI - 48
	*(*int32)(unsafe.Add(a, uint32(cj)+40)) = ww
	*(*int64)(unsafe.Add(a, uint32(cj)+32)) = Iy
	*(*int64)(unsafe.Add(a, uint32(cj)+24)) = IA
	*(*int64)(unsafe.Add(a, uint32(cj)+16)) = IC
	*(*int64)(unsafe.Add(a, uint32(cj)+8)) = IE
	*(*int64)(unsafe.Add(a, uint32(cj))) = IG
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ww
	II = *(*int64)(unsafe.Add(a, uint32(cj)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = II
	IJ = *(*int64)(unsafe.Add(a, uint32(cj)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = IJ
	IK = *(*int64)(unsafe.Add(a, uint32(cj)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = IK
	IL = *(*int64)(unsafe.Add(a, uint32(cj)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = IL
	IM = *(*int64)(unsafe.Add(a, uint32(cj)))
	*(*int64)(unsafe.Add(a, uint32(c))) = IM
	GJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if GJ != 0 {
		goto a6
	}
	GK = *(*int32)(unsafe.Add(a, uint32(q+16)))
	if GK != 0 {
		goto a6
	}
	wx = q + 4
	GL = *(*int32)(unsafe.Add(a, uint32(wx)))
	wy = q + 20
	*(*int32)(unsafe.Add(a, uint32(wx))) = wy
	wz = q + 8
	GM = *(*int32)(unsafe.Add(a, uint32(wz)))
	*(*int32)(unsafe.Add(a, uint32(wz))) = wy + (GM - GL)
a6:
	GN = *(*int32)(unsafe.Add(a, uint32(c)))
	if GN != 0 {
		goto a7
	}
	GO = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if GO != 0 {
		goto a7
	}
	wA = c + 4
	GP = *(*int32)(unsafe.Add(a, uint32(wA)))
	wB = c + 20
	*(*int32)(unsafe.Add(a, uint32(wA))) = wB
	wC = c + 8
	GQ = *(*int32)(unsafe.Add(a, uint32(wC)))
	*(*int32)(unsafe.Add(a, uint32(wC))) = wB + (GQ - GP)
a7:
	m.StepsLeft = b - 1
	fS = Fn9842(m, 44)
	a = m.M
	b = m.StepsLeft
	if fS == 0 {
		goto a8
	}
	wD = 8
	*(*int32)(unsafe.Add(a, uint32(fS))) = wD
	wE = 0
	*(*int32)(unsafe.Add(a, uint32(fS+wD))) = wE
	*(*int32)(unsafe.Add(a, uint32(fS+4))) = q
	if c == wE {
		goto a8
	}
	ot = c
ks:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wF = *(*int32)(unsafe.Add(a, uint32(ot+8)))
	if wF != 0 {
		ot = wF
		goto ks
	}
	*(*int32)(unsafe.Add(a, uint32(ot+8))) = fS
a8:
	if fS != 0 {
		e = 0
		f = bu
		goto a
	}
	ko = q
	ou = we
	goto a4
kk:
	wn = *(*int32)(unsafe.Add(a, uint32(h)+40))
	Gq = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = Gq
	Ij = *(*int64)(unsafe.Add(a, uint32(h)+32))
	Ik = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = Ik
	Il = *(*int64)(unsafe.Add(a, uint32(h)+24))
	Im = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = Im
	In = *(*int64)(unsafe.Add(a, uint32(h)+16))
	Io = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = Io
	Ip = *(*int64)(unsafe.Add(a, uint32(h)+8))
	Iq = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = Iq
	Ir = *(*int64)(unsafe.Add(a, uint32(h)))
	Is = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(h))) = Is
	Gr = m.G0
	ci = Gr - 48
	*(*int32)(unsafe.Add(a, uint32(ci)+40)) = wn
	*(*int64)(unsafe.Add(a, uint32(ci)+32)) = Ij
	*(*int64)(unsafe.Add(a, uint32(ci)+24)) = Il
	*(*int64)(unsafe.Add(a, uint32(ci)+16)) = In
	*(*int64)(unsafe.Add(a, uint32(ci)+8)) = Ip
	*(*int64)(unsafe.Add(a, uint32(ci))) = Ir
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = wn
	It = *(*int64)(unsafe.Add(a, uint32(ci)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = It
	Iu = *(*int64)(unsafe.Add(a, uint32(ci)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = Iu
	Iv = *(*int64)(unsafe.Add(a, uint32(ci)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Iv
	Iw = *(*int64)(unsafe.Add(a, uint32(ci)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = Iw
	Ix = *(*int64)(unsafe.Add(a, uint32(ci)))
	*(*int64)(unsafe.Add(a, uint32(c))) = Ix
	Gs = *(*int32)(unsafe.Add(a, uint32(h)))
	if Gs != 0 {
		goto a9
	}
	Gt = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if Gt != 0 {
		goto a9
	}
	wo = h + 4
	Gu = *(*int32)(unsafe.Add(a, uint32(wo)))
	wp = h + 20
	*(*int32)(unsafe.Add(a, uint32(wo))) = wp
	wq = h + 8
	Gv = *(*int32)(unsafe.Add(a, uint32(wq)))
	*(*int32)(unsafe.Add(a, uint32(wq))) = wp + (Gv - Gu)
a9:
	Gw = *(*int32)(unsafe.Add(a, uint32(c)))
	if Gw != 0 {
		goto ba
	}
	Gx = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if Gx != 0 {
		goto ba
	}
	wr = c + 4
	Gy = *(*int32)(unsafe.Add(a, uint32(wr)))
	ws = c + 20
	*(*int32)(unsafe.Add(a, uint32(wr))) = ws
	wt = c + 8
	Gz = *(*int32)(unsafe.Add(a, uint32(wt)))
	*(*int32)(unsafe.Add(a, uint32(wt))) = ws + (Gz - Gy)
ba:
	if h == 0 {
		goto bb
	}
	bv = h
kt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wu = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 2 <= uint32(wu-8) {
		goto ku
	}
	GB = *(*int32)(unsafe.Add(a, uint32(bv+4)))
	m.StepsLeft = b - 1
	Fn7152(m, GB)
	a = m.M
	b = m.StepsLeft
	wv = *(*int32)(unsafe.Add(a, uint32(bv+8)))
	m.StepsLeft = b - 1
	Fn9843(m, bv)
	a = m.M
	b = m.StepsLeft
	if wv != 0 {
		bv = wv
		goto kt
	}
bb:
	e = oo
	f = bu
	goto a
kv:
	ko = h
	ou = kn
	goto a4
kw:
	kk = *(*int32)(unsafe.Add(a, uint32(v3)))
	Gh = *(*int32)(unsafe.Add(a, uint32(v5)))
	b1 = Gh - kk
	if 0 < b1 {
		goto kx
	}
ky:
	kn = 0
bc:
	if kn == 0 {
		wb = wc
		kh = kh + 1
		goto kh
	}
	goto kv
ki:
	wc = wb + wa
	if uint32(wc) <= 100 {
		goto kw
	}
	ki = kh
	goto kj
kl:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = kj - ki
	goto km
kn:
	wf = 8
	*(*int32)(unsafe.Add(a, uint32(q))) = wf
	*(*int32)(unsafe.Add(a, uint32(q+wf))) = 0
	*(*int32)(unsafe.Add(a, uint32(q+4))) = h
	goto ko
kx:
	Gi = *(*int32)(unsafe.Add(a, uint32(h+8)))
	eP = *(*int32)(unsafe.Add(a, uint32(h+4)))
	da = Gi - eP
	kl = da + b1
	wg = *(*int32)(unsafe.Add(a, uint32(h+16)))
	wh = 0
	if base.B2i32(kl < 24)&base.B2i32(wg <= wh) == wh {
		goto kz
	}
	wl = eP + da
	if b1 != 0 {
		goto kA
	}
kB:
	Gn = 0
	*(*uint8)(unsafe.Add(a, uint32(b1+wl))) = uint8(Gn)
bd:
	Gp = *(*int32)(unsafe.Add(a, uint32(h+4)))
	*(*int32)(unsafe.Add(a, uint32(h+8))) = Gp + da + b1
	goto ky
aa:
	wm = km + da
	if b1 != 0 {
		goto kC
	}
kD:
	Go = 0
	*(*uint8)(unsafe.Add(a, uint32(b1+wm))) = uint8(Go)
	*(*int32)(unsafe.Add(a, uint32(h+16))) = wi
	*(*int32)(unsafe.Add(a, uint32(h+4))) = km
	goto bd
kz:
	wi = kl + 16
	if wi <= wg {
		goto kE
	}
	if h+20 == eP {
		goto kF
	}
	wk = kl + 17
	if eP != 0 {
		goto kG
	}
	m.StepsLeft = b - 1
	Gm = Fn9842(m, wk)
	a = m.M
	b = m.StepsLeft
	oq = Gm
kH:
	if oq != 0 {
		km = oq
		goto aa
	}
	kn = -5
	goto bc
kE:
	wj = eP + da
	if b1 != 0 {
		goto kI
	}
kJ:
	Gj = 0
	*(*uint8)(unsafe.Add(a, uint32(b1+wj))) = uint8(Gj)
	goto bd
kI:
	base.MemoryCopy(m, wj, kk, b1)
	goto kJ
kF:
	m.StepsLeft = b - 1
	ii = Fn9842(m, kl+17)
	a = m.M
	b = m.StepsLeft
	if ii == 0 {
		goto kK
	}
	if da <= 0 {
		km = ii
		goto aa
	}
	if da != 0 {
		goto kL
	}
kM:
	Gk = 0
	*(*uint8)(unsafe.Add(a, uint32(ii+da))) = uint8(Gk)
	km = ii
	goto aa
kK:
	kn = -5
	goto bc
kL:
	base.MemoryCopy(m, ii, eP, da)
	goto kM
kG:
	m.StepsLeft = b - 1
	Gl = Fn9845(m, eP, wk)
	a = m.M
	b = m.StepsLeft
	oq = Gl
	goto kH
kA:
	base.MemoryCopy(m, wl, kk, b1)
	goto kB
kC:
	base.MemoryCopy(m, wm, kk, b1)
	goto kD
r:
	m.StepsLeft = b - 1
	Fn9843(m, bv)
	a = m.M
	b = m.StepsLeft
	goto bb
kN:
	GG = *(*int32)(unsafe.Add(a, uint32(bv+8)))
	m.StepsLeft = b - 1
	Fn7152(m, GG)
	a = m.M
	b = m.StepsLeft
	goto r
kO:
	GF = *(*int32)(unsafe.Add(a, uint32(bv+36)))
	m.StepsLeft = b - 1
	Fn9843(m, GF)
	a = m.M
	b = m.StepsLeft
	goto r
kP:
	GE = *(*int32)(unsafe.Add(a, uint32(bv+24)))
	m.StepsLeft = b - 1
	Fn7152(m, GE)
	a = m.M
	b = m.StepsLeft
	goto r
kQ:
	GD = *(*int32)(unsafe.Add(a, uint32(bv+8)))
	m.StepsLeft = b - 1
	Fn7152(m, GD)
	a = m.M
	b = m.StepsLeft
	goto r
kR:
	os = *(*int32)(unsafe.Add(a, uint32(bv+40)))
	if os == 0 {
		goto r
	}
	GC = *(*int32)(unsafe.Add(a, uint32(os)))
	m.StepsLeft = b - 1
	Fn9843(m, GC)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9843(m, os)
	a = m.M
	b = m.StepsLeft
	goto r
ku:
	switch wu {
	case 0:
	case 1:
		goto kR
	default:
		goto r
	case 4:
		goto kO
	case 5:
		goto kQ
	case 6:
		goto kP
	case 7:
		goto kN
	}
	GA = *(*int32)(unsafe.Add(a, uint32(bv+16)))
	if GA == 0 {
		goto r
	}
	or = *(*int32)(unsafe.Add(a, uint32(bv+4)))
	if or == 0 {
		goto r
	}
	if or == bv+20 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn9843(m, or)
	a = m.M
	b = m.StepsLeft
	goto r
s:
	m.StepsLeft = b - 1
	Fn9843(m, bw)
	a = m.M
	b = m.StepsLeft
	goto a5
kS:
	GX = *(*int32)(unsafe.Add(a, uint32(bw+8)))
	m.StepsLeft = b - 1
	Fn7152(m, GX)
	a = m.M
	b = m.StepsLeft
	goto s
kT:
	GW = *(*int32)(unsafe.Add(a, uint32(bw+36)))
	m.StepsLeft = b - 1
	Fn9843(m, GW)
	a = m.M
	b = m.StepsLeft
	goto s
kU:
	GV = *(*int32)(unsafe.Add(a, uint32(bw+24)))
	m.StepsLeft = b - 1
	Fn7152(m, GV)
	a = m.M
	b = m.StepsLeft
	goto s
kV:
	GU = *(*int32)(unsafe.Add(a, uint32(bw+8)))
	m.StepsLeft = b - 1
	Fn7152(m, GU)
	a = m.M
	b = m.StepsLeft
	goto s
kW:
	ow = *(*int32)(unsafe.Add(a, uint32(bw+40)))
	if ow == 0 {
		goto s
	}
	GT = *(*int32)(unsafe.Add(a, uint32(ow)))
	m.StepsLeft = b - 1
	Fn9843(m, GT)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9843(m, ow)
	a = m.M
	b = m.StepsLeft
	goto s
kr:
	switch wG {
	case 0:
	case 1:
		goto kW
	default:
		goto s
	case 4:
		goto kT
	case 5:
		goto kV
	case 6:
		goto kU
	case 7:
		goto kS
	}
	GR = *(*int32)(unsafe.Add(a, uint32(bw+16)))
	if GR == 0 {
		goto s
	}
	ov = *(*int32)(unsafe.Add(a, uint32(bw+4)))
	if ov == 0 {
		goto s
	}
	if ov == bw+20 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn9843(m, ov)
	a = m.M
	b = m.StepsLeft
	goto s
eg:
	wM = 0
	wN = fT + 8
	GZ = *(*int32)(unsafe.Add(a, uint32(wN)))
	if GZ <= wM {
		e = wM
		f = kp
		goto a
	}
	wO = *(*int32)(unsafe.Add(a, uint32(fT+36)))
	if wO != 0 {
		goto kX
	}
	wP = fT + 12
kY:
	wQ = *(*int32)(unsafe.Add(a, uint32(eQ+104)))
	if wQ != 0 {
		goto kZ
	}
	wR = eQ + 72
k0:
	wS = eQ + 28
	wT = eQ + 20
	wU = eQ + 24
	fU = wP
	wV = 0
k1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ox = *(*int32)(unsafe.Add(a, uint32(fU)))
	G3 = *(*int32)(unsafe.Add(a, uint32(eQ+60)))
	if G3 < ox {
		goto k2
	}
	G4 = *(*int32)(unsafe.Add(a, uint32(wS)))
	wW = 1
	if 32 <= ox {
		goto k3
	}
	wX = wW << (uint(ox) % 32)
k4:
	*(*int32)(unsafe.Add(a, uint32(wS))) = G4 | wX
	G5 = *(*int32)(unsafe.Add(a, uint32(wT)))
	wY = 1
	wZ = *(*int32)(unsafe.Add(a, uint32(fU)))
	w0 = wY << (uint(wZ) % 32)
	if 32 <= wZ {
		goto k5
	}
	w1 = w0
k6:
	*(*int32)(unsafe.Add(a, uint32(wT))) = G5 | w1
	G6 = int32(*(*uint8)(unsafe.Add(a, uint32(fT+5))))
	if G6&32 != 0 {
		goto k7
	}
	w6 = w0
k8:
	G8 = *(*int32)(unsafe.Add(a, uint32(fU)))
	G9 = *(*int32)(unsafe.Add(a, uint32(wR+G8<<2)))
	w7 = 4
	w8 = G9 + w7
	Ha = *(*int32)(unsafe.Add(a, uint32(w8)))
	w9 = Ha | 32
	*(*int32)(unsafe.Add(a, uint32(w8))) = w9
	kq = wV + 1
	xa = *(*int32)(unsafe.Add(a, uint32(wN)))
	Hb = base.B2i32(kq < xa)
	if kq < xa {
		fU = fU + w7
		wV = kq
		goto k1
	}
	xb = Hb
	xc = kq
	xd = w9
	xe = w6
	goto eh
kX:
	wP = wO
	goto kY
kZ:
	wR = wQ
	goto k0
k2:
	e = -208
	f = kp
	goto a
k3:
	wX = wW
	goto k4
k5:
	w1 = wY
	goto k6
k7:
	G7 = *(*int32)(unsafe.Add(a, uint32(wU)))
	w2 = 1
	w3 = *(*int32)(unsafe.Add(a, uint32(fU)))
	w4 = w2 << (uint(w3) % 32)
	if 32 <= w3 {
		goto k9
	}
	w5 = w4
la:
	*(*int32)(unsafe.Add(a, uint32(wU))) = G7 | w5
	w6 = w4
	goto k8
k9:
	w5 = w2
	goto la
ei:
	e = 0
	f = eR
	goto a
ej:
	He = *(*int32)(unsafe.Add(a, uint32(v)+40))
	*(*int32)(unsafe.Add(a, uint32(af)+312)) = He
	IN = *(*int64)(unsafe.Add(a, uint32(v)+32))
	*(*int64)(unsafe.Add(a, uint32(af)+304)) = IN
	IO = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, uint32(af)+296)) = IO
	IP = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(af)+288)) = IP
	IQ = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(af)+280)) = IQ
	IR = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(af)+272)) = IR
	if ij != 0 {
		goto lb
	}
	w = ik
lc:
	Hf = *(*int32)(unsafe.Add(a, uint32(w)+40))
	*(*int32)(unsafe.Add(a, uint32(v)+40)) = Hf
	IS = *(*int64)(unsafe.Add(a, uint32(w)+32))
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = IS
	IT = *(*int64)(unsafe.Add(a, uint32(w)+24))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = IT
	IU = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = IU
	IV = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = IV
	IW = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(v))) = IW
	Hg = *(*int32)(unsafe.Add(a, uint32(af)+312))
	*(*int32)(unsafe.Add(a, uint32(w)+40)) = Hg
	IX = *(*int64)(unsafe.Add(a, uint32(af)+304))
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = IX
	IY = *(*int64)(unsafe.Add(a, uint32(af)+296))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = IY
	IZ = *(*int64)(unsafe.Add(a, uint32(af)+288))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = IZ
	I0 = *(*int64)(unsafe.Add(a, uint32(af)+280))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = I0
	I1 = *(*int64)(unsafe.Add(a, uint32(af)+272))
	*(*int64)(unsafe.Add(a, uint32(w))) = I1
	Hh = *(*int32)(unsafe.Add(a, uint32(v)))
	if Hh != 0 {
		goto be
	}
	Hi = *(*int32)(unsafe.Add(a, uint32(v+16)))
	if Hi != 0 {
		goto be
	}
	xf = v + 4
	Hj = *(*int32)(unsafe.Add(a, uint32(xf)))
	xg = v + 20
	*(*int32)(unsafe.Add(a, uint32(xf))) = xg
	xh = v + 8
	Hk = *(*int32)(unsafe.Add(a, uint32(xh)))
	*(*int32)(unsafe.Add(a, uint32(xh))) = xg + (Hk - Hj)
be:
	Hl = *(*int32)(unsafe.Add(a, uint32(w)))
	if Hl != 0 {
		goto bf
	}
	Hm = *(*int32)(unsafe.Add(a, uint32(w+16)))
	if Hm != 0 {
		goto bf
	}
	xi = w + 4
	Hn = *(*int32)(unsafe.Add(a, uint32(xi)))
	xj = w + 20
	*(*int32)(unsafe.Add(a, uint32(xi))) = xj
	xk = w + 8
	Ho = *(*int32)(unsafe.Add(a, uint32(xk)))
	*(*int32)(unsafe.Add(a, uint32(xk))) = xj + (Ho - Hn)
bf:
	xl = 0
	if w == xl {
		goto bg
	}
	bx = w
ld:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xm = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 2 <= uint32(xm-8) {
		goto le
	}
	Hq = *(*int32)(unsafe.Add(a, uint32(bx+4)))
	m.StepsLeft = b - 1
	Fn7152(m, Hq)
	a = m.M
	b = m.StepsLeft
	xn = *(*int32)(unsafe.Add(a, uint32(bx+8)))
	m.StepsLeft = b - 1
	Fn9843(m, bx)
	a = m.M
	b = m.StepsLeft
	if xn != 0 {
		bx = xn
		goto ld
	}
bg:
	e = xl
	f = af
	goto a
lb:
	w = ij
	goto lc
t:
	m.StepsLeft = b - 1
	Fn9843(m, bx)
	a = m.M
	b = m.StepsLeft
	goto bg
lf:
	Hv = *(*int32)(unsafe.Add(a, uint32(bx+8)))
	m.StepsLeft = b - 1
	Fn7152(m, Hv)
	a = m.M
	b = m.StepsLeft
	goto t
lg:
	Hu = *(*int32)(unsafe.Add(a, uint32(bx+36)))
	m.StepsLeft = b - 1
	Fn9843(m, Hu)
	a = m.M
	b = m.StepsLeft
	goto t
lh:
	Ht = *(*int32)(unsafe.Add(a, uint32(bx+24)))
	m.StepsLeft = b - 1
	Fn7152(m, Ht)
	a = m.M
	b = m.StepsLeft
	goto t
li:
	Hs = *(*int32)(unsafe.Add(a, uint32(bx+8)))
	m.StepsLeft = b - 1
	Fn7152(m, Hs)
	a = m.M
	b = m.StepsLeft
	goto t
lj:
	oz = *(*int32)(unsafe.Add(a, uint32(bx+40)))
	if oz == 0 {
		goto t
	}
	Hr = *(*int32)(unsafe.Add(a, uint32(oz)))
	m.StepsLeft = b - 1
	Fn9843(m, Hr)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9843(m, oz)
	a = m.M
	b = m.StepsLeft
	goto t
le:
	switch xm {
	case 0:
	case 1:
		goto lj
	default:
		goto t
	case 4:
		goto lg
	case 5:
		goto li
	case 6:
		goto lh
	case 7:
		goto lf
	}
	Hp = *(*int32)(unsafe.Add(a, uint32(bx+16)))
	if Hp == 0 {
		goto t
	}
	oy = *(*int32)(unsafe.Add(a, uint32(bx+4)))
	if oy == 0 {
		goto t
	}
	if oy == bx+20 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn9843(m, oy)
	a = m.M
	b = m.StepsLeft
	goto t
ek:
	if cN == 0 {
		goto bh
	}
	by = cN
lk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xo = *(*int32)(unsafe.Add(a, uint32(by)))
	if 2 <= uint32(xo-8) {
		goto ll
	}
	Hy = *(*int32)(unsafe.Add(a, uint32(by+4)))
	m.StepsLeft = b - 1
	Fn7152(m, Hy)
	a = m.M
	b = m.StepsLeft
	xp = *(*int32)(unsafe.Add(a, uint32(by+8)))
	m.StepsLeft = b - 1
	Fn9843(m, by)
	a = m.M
	b = m.StepsLeft
	if xp != 0 {
		by = xp
		goto lk
	}
bh:
	goto el
u:
	m.StepsLeft = b - 1
	Fn9843(m, by)
	a = m.M
	b = m.StepsLeft
	goto bh
lm:
	HD = *(*int32)(unsafe.Add(a, uint32(by+8)))
	m.StepsLeft = b - 1
	Fn7152(m, HD)
	a = m.M
	b = m.StepsLeft
	goto u
ln:
	HC = *(*int32)(unsafe.Add(a, uint32(by+36)))
	m.StepsLeft = b - 1
	Fn9843(m, HC)
	a = m.M
	b = m.StepsLeft
	goto u
lo:
	HB = *(*int32)(unsafe.Add(a, uint32(by+24)))
	m.StepsLeft = b - 1
	Fn7152(m, HB)
	a = m.M
	b = m.StepsLeft
	goto u
lp:
	HA = *(*int32)(unsafe.Add(a, uint32(by+8)))
	m.StepsLeft = b - 1
	Fn7152(m, HA)
	a = m.M
	b = m.StepsLeft
	goto u
lq:
	oB = *(*int32)(unsafe.Add(a, uint32(by+40)))
	if oB == 0 {
		goto u
	}
	Hz = *(*int32)(unsafe.Add(a, uint32(oB)))
	m.StepsLeft = b - 1
	Fn9843(m, Hz)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9843(m, oB)
	a = m.M
	b = m.StepsLeft
	goto u
ll:
	switch xo {
	case 0:
	case 1:
		goto lq
	default:
		goto u
	case 4:
		goto ln
	case 5:
		goto lp
	case 6:
		goto lo
	case 7:
		goto lm
	}
	Hx = *(*int32)(unsafe.Add(a, uint32(by+16)))
	if Hx == 0 {
		goto u
	}
	oA = *(*int32)(unsafe.Add(a, uint32(by+4)))
	if oA == 0 {
		goto u
	}
	if oA == by+20 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn9843(m, oA)
	a = m.M
	b = m.StepsLeft
	goto u
em:
	if ku == 0 {
		goto bi
	}
	bz = ku
lr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xq = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 2 <= uint32(xq-8) {
		goto ls
	}
	HG = *(*int32)(unsafe.Add(a, uint32(bz+4)))
	m.StepsLeft = b - 1
	Fn7152(m, HG)
	a = m.M
	b = m.StepsLeft
	xr = *(*int32)(unsafe.Add(a, uint32(bz+8)))
	m.StepsLeft = b - 1
	Fn9843(m, bz)
	a = m.M
	b = m.StepsLeft
	if xr != 0 {
		bz = xr
		goto lr
	}
bi:
	e = -5
	f = kt
	goto a
v:
	m.StepsLeft = b - 1
	Fn9843(m, bz)
	a = m.M
	b = m.StepsLeft
	goto bi
lt:
	HL = *(*int32)(unsafe.Add(a, uint32(bz+8)))
	m.StepsLeft = b - 1
	Fn7152(m, HL)
	a = m.M
	b = m.StepsLeft
	goto v
lu:
	HK = *(*int32)(unsafe.Add(a, uint32(bz+36)))
	m.StepsLeft = b - 1
	Fn9843(m, HK)
	a = m.M
	b = m.StepsLeft
	goto v
lv:
	HJ = *(*int32)(unsafe.Add(a, uint32(bz+24)))
	m.StepsLeft = b - 1
	Fn7152(m, HJ)
	a = m.M
	b = m.StepsLeft
	goto v
lw:
	HI = *(*int32)(unsafe.Add(a, uint32(bz+8)))
	m.StepsLeft = b - 1
	Fn7152(m, HI)
	a = m.M
	b = m.StepsLeft
	goto v
lx:
	oF = *(*int32)(unsafe.Add(a, uint32(bz+40)))
	if oF == 0 {
		goto v
	}
	HH = *(*int32)(unsafe.Add(a, uint32(oF)))
	m.StepsLeft = b - 1
	Fn9843(m, HH)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9843(m, oF)
	a = m.M
	b = m.StepsLeft
	goto v
ls:
	switch xq {
	case 0:
	case 1:
		goto lx
	default:
		goto v
	case 4:
		goto lu
	case 5:
		goto lw
	case 6:
		goto lv
	case 7:
		goto lt
	}
	HF = *(*int32)(unsafe.Add(a, uint32(bz+16)))
	if HF == 0 {
		goto v
	}
	oE = *(*int32)(unsafe.Add(a, uint32(bz+4)))
	if oE == 0 {
		goto v
	}
	if oE == bz+20 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn9843(m, oE)
	a = m.M
	b = m.StepsLeft
	goto v
en:
	if kv == 0 {
		goto bj
	}
	bA = kv
ly:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xs = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 2 <= uint32(xs-8) {
		goto lz
	}
	HO = *(*int32)(unsafe.Add(a, uint32(bA+4)))
	m.StepsLeft = b - 1
	Fn7152(m, HO)
	a = m.M
	b = m.StepsLeft
	xt = *(*int32)(unsafe.Add(a, uint32(bA+8)))
	m.StepsLeft = b - 1
	Fn9843(m, bA)
	a = m.M
	b = m.StepsLeft
	if xt != 0 {
		bA = xt
		goto ly
	}
bj:
	xu = -5
	goto eo
w:
	m.StepsLeft = b - 1
	Fn9843(m, bA)
	a = m.M
	b = m.StepsLeft
	goto bj
lA:
	HT = *(*int32)(unsafe.Add(a, uint32(bA+8)))
	m.StepsLeft = b - 1
	Fn7152(m, HT)
	a = m.M
	b = m.StepsLeft
	goto w
lB:
	HS = *(*int32)(unsafe.Add(a, uint32(bA+36)))
	m.StepsLeft = b - 1
	Fn9843(m, HS)
	a = m.M
	b = m.StepsLeft
	goto w
lC:
	HR = *(*int32)(unsafe.Add(a, uint32(bA+24)))
	m.StepsLeft = b - 1
	Fn7152(m, HR)
	a = m.M
	b = m.StepsLeft
	goto w
lD:
	HQ = *(*int32)(unsafe.Add(a, uint32(bA+8)))
	m.StepsLeft = b - 1
	Fn7152(m, HQ)
	a = m.M
	b = m.StepsLeft
	goto w
lE:
	oJ = *(*int32)(unsafe.Add(a, uint32(bA+40)))
	if oJ == 0 {
		goto w
	}
	HP = *(*int32)(unsafe.Add(a, uint32(oJ)))
	m.StepsLeft = b - 1
	Fn9843(m, HP)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9843(m, oJ)
	a = m.M
	b = m.StepsLeft
	goto w
lz:
	switch xs {
	case 0:
	case 1:
		goto lE
	default:
		goto w
	case 4:
		goto lB
	case 5:
		goto lD
	case 6:
		goto lC
	case 7:
		goto lA
	}
	HN = *(*int32)(unsafe.Add(a, uint32(bA+16)))
	if HN == 0 {
		goto w
	}
	oI = *(*int32)(unsafe.Add(a, uint32(bA+4)))
	if oI == 0 {
		goto w
	}
	if oI == bA+20 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn9843(m, oI)
	a = m.M
	b = m.StepsLeft
	goto w
ep:
	m.G0 = f + 320
	m.StepsLeft = b
	return e
}
func Fn8085(m *base.Module, l0 int32) {
	b := m.M
	var a int32
	a = m.G0
	*(*int32)(unsafe.Add(b, uint32(l0))) = a - 4
	return
}
func Fn9499(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, mf, mg, mh, mi, mj, ag, mk, ml, mm, mn, mo, mp, mq, mr, ms int32
	var mt, e, y, J, K, g2, g3, g4, L, N, D, mu, mv, mw, mx, my int32
	var mz, mA, t, mB, mC, g5, mD, F, G, d, mE, aM, g6, mF, g7, mG int32
	var cb, cc, aN, cd, aO, ce, cf, mH, g8, mI, mJ, mK, mL, d7, g9, ha int32
	var mM, bA, cg, aP, bB, d8, mN, hb, mO, hc, mP, ch, ci, mQ, mR, mS int32
	var mT, mU, mV, cj, mW, mX, mY, mZ, ck, d9, ea, eb, m0, m1, m2, m3 int32
	var m4, m5, m6, m7, hd, he, m8, m9, hf, na, nb, nc, nd, ne, nf, ng int32
	var cl, nh, ni, nj, hg, hh, nk, ec, nl, hi, hj, ed, cm, ee, ef, eg int32
	var nm, nn, no, eh, np, cn, hk, hl, hm, hn, ho, hp, hq, nq, nr, aQ int32
	var hr, hs, ht, ei, ej, ek, el, ns, hu, nt, hv, hw, em, en, nu, co int32
	var hx, nv, nw, cp, cq, cr, cs, nx, ny, hy, hz, hA, hB, nz, nA, aR int32
	var aS, hC, hD, hE, eo, ep, eq, er, nB, hF, nC, hG, hH, es, et, nD int32
	var ct, hI, nE, nF, cu, cv, cw, cx, nG, nH, hJ, hK, hL, hM, nI, nJ int32
	var ay, aT, hN, hO, hP, hQ, hR, hS, cy, nK, hT, hU, nL, eu, cz, hV int32
	var cA, bC, hW, ev, hX, nM, hY, hZ, ew, h0, cB, cC, cD, bD, bE, bF int32
	var nN, nO, nP, h1, h2, h3, nQ, cE, cF, ex, cG, nR, cH, nS, nT, nU int32
	var nV, nW, bb, nX, nY, nZ, n0, n1, n2, cI, ey, ez, eA, h4, eB, n3 int32
	var n4, n5, n6, n7, n8, n9, h5, oa, h6, aU, h7, ob, oc, eC, h8, h9 int32
	var cJ, od, ia, oe, of, ib, aV, og, oh, oi, oj, ok, ol, om, on, bc int32
	var oo, op, oq, ic, or, eD, os, id, cK, ie, ig, ih, ii, ij, ik, il int32
	var ot, ou, B, E, im, eE, eF, bd, be, cL, aW, ov, ow, cM, ox, cN int32
	var oy, eG, in, oz, bf, oA, oB, io, oC, eH, cO, ip, cP, bG, iq, eI int32
	var ir, oD, is, it, eJ, iu, bH, bI, bJ, bK, bL, oE, oF, oG, oH, oI int32
	var iv, bM, bN, bO, bP, bQ, oJ, iw, cQ, oK, bR, oL, oM, eK, bS, bg int32
	var oN, oO, oP, eL, eM, ix, iy, iz, oQ, eN, bT, oR, oS, eO, cR, oT int32
	var oU, ac, az, iA, iB, eP, bh, bi, bj, bk, oV, cS, aX, oW, iC, oX int32
	var oY, oZ, o0, o1, cT, o2, o3, o4, o5, cU, eQ, eR, eS, o6, o7, o8 int32
	var o9, pa, pb, pc, pd, iD, pe, pf, iE, pg, ph, pi, pj, pk, pl, pm int32
	var cV, pn, po, pp, iF, pq, aY, pr, ps, cW, iG, pt, iH, iI, pu, pv int32
	var bU, pw, px, py, cX, pz, pA, pB, iJ, pC, iK, cY, iL, iM, iN, iO int32
	var iP, iQ, iR, iS, iT, iU, iV, eT, iW, iX, iY, iZ, i0, i1, i2, i3 int32
	var i4, i5, pD, pE, cZ, aZ, i6, eU, i7, i8, i9, ja, eV, jb, jc, jd int32
	var eW, bV, eX, je, eY, jf, jg, jh, ji, jj, eZ, jk, pF, pG, pH, c0 int32
	var c1, c2, c3, pI, pJ, pK, c4, bl, c5, jl, jm, jn, jo, jp, e0, jq int32
	var jr, js, jt, bW, e1, ju, e2, jv, jw, jx, jy, jz, e3, jA, pL, jB int32
	var e4, pM, c6, c7, e5, pN, jC, pO, pP, e6, pQ, f, s, H, jD, jE int32
	var jF, jG, jH, v, jI, jJ, jK, e7, u, e8, jL, w, jM, jN, jO, jP int32
	var jQ, x, Z, pR, O, pS, pT, pU, aA, bX, bY, pV, pW, pX, jR, pY int32
	var pZ, p0, bm, bn, C, c8, p1, jS, p2, bZ, c9, p3, p4, p5, e9, p6 int32
	var b0, fa, jT, p7, jU, jV, bo, jW, da, p8, p9, jX, fb, aB, fc, qa int32
	var qb, qc, qd, qe, qf, qg, qh, jY, qi, jZ, j0, qj, qk, j1, ql, qm int32
	var j2, qn, qo, j3, j4, qp, qq, qr, fd, qs, j5, qt, qu, qv, qw, qx int32
	var qy, qz, b1, qA, j6, fe, bp, db, qB, j7, j8, j9, ar, ah, qC, ka int32
	var kb, kc, qD, a0, qE, kd, b2, dc, qF, aC, qG, qH, qI, qJ, qK, as int32
	var qL, qM, qN, qO, qP, qQ, qR, qS, qT, aa, dd, ke, kf, kg, ff, kh int32
	var fg, fh, qU, qV, qW, qX, qY, qZ, q0, fi, q1, q2, q3, fj, ki, kj int32
	var q4, fk, bq, b3, de, fl, q5, q6, q7, df, dg, dh, q8, kk, q9, ra int32
	var fm, rb, b4, kl, km, rc, fn, rd, re, fo, rf, kn, rg, rh, ko, kp int32
	var kq, kr, ks, kt, ri, rj, rk, rl, rm, rn, at, ro, rp, rq, ku, rr int32
	var di, rs, rt, ru, fp, rv, ai, fq, rw, dj, rx, kv, ry, rz, rA, dk int32
	var dl, dm, dn, rB, rC, fr, b5, b6, b7, rD, b8, rE, rF, rG, rH, rI int32
	var rJ, rK, rL, aj, rM, rN, rO, rP, rQ, rR, rS, rT, rU, rV, aD, kw int32
	var kx, ky, do, kz, kA, kB, kC, kD, rW, rX, rY, rZ, r0, r1, r2, kE int32
	var r3, r4, kF, aE, kG, kH, r5, kI, r6, kJ, r7, r8, r9, kK, kL, dp int32
	var fs, ft, fu, fv, fw, fx, fy, fz, fA, sa, kM, sb, sc, sd, se, sf int32
	var au, sg, sh, si, sj, sk, sl, sm, sn, so, dq, kN, fB, fC, fD, fE int32
	var fF, fG, fH, sp, sq, sr, ss, st, su, sv, kO, sw, kP, a1, kQ, sx int32
	var sy, fI, kR, kS, dr, sz, kT, sA, sB, kU, ak, sC, sD, sE, sF, sG int32
	var sH, sI, sJ, av, sK, sL, sM, kV, sN, ds, sO, sP, sQ, sR, sS, sT int32
	var sU, sV, al, sW, sX, sY, kW, sZ, fJ, s0, fK, fL, fM, fN, fO, fP int32
	var fQ, fR, fS, fT, fU, kX, s1, kY, s2, s3, s4, s5, s6, s7, s8, kZ int32
	var s9, ta, tb, tc, td, te, tf, k0, tg, th, br, fV, ti, k1, tj, tk int32
	var tl, tm, tn, to, tp, tq, k2, tr, ts, tt, tu, tv, tw, tx, fW, fX int32
	var fY, fZ, f0, f1, f2, f3, f4, f5, f6, k3, ty, k4, tz, tA, tB, tC int32
	var tD, tE, tF, k5, tG, tH, tI, tJ, tK, tL, tM, k6, tN, tO, bs, f7 int32
	var tP, k7, tQ, tR, tS, tT, tU, tV, tW, tX, k8, tY, tZ, t0, t1, t2 int32
	var t3, t4, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, k9, t5, la int32
	var t6, t7, t8, t9, ua, ub, uc, lb, ud, ue, uf, ug, uh, ui, uj, lc int32
	var uk, ul, bt, gj, um, ld, un, uo, up, uq, ur, us, ut, uu, le, uv int32
	var uw, ux, uy, uz, uA, uB, P, I, ad, S, T, U, V, Q, W, X int32
	var Y, ae, uC, lf, lg, gk, uD, aw, uE, uF, uG, uH, uI, am, uJ, uK int32
	var uL, uM, uN, uO, uP, uQ, uR, uS, R, lh, b9, gl, ab, li, lj, aF int32
	var bu, aG, uT, uU, uV, uW, uX, uY, uZ, ca, u0, u1, lk, u2, u3, dt int32
	var aH, ax, u4, ll, du, aI, u5, lm, u6, dv, u7, u8, dw, dx, aJ, u9 int32
	var va, ln, dy, vb, vc, vd, dz, gm, dA, dB, gn, dC, ve, lo, vf, bv int32
	var a2, a3, a4, a5, a6, vg, dD, vh, vi, vj, dE, dF, dG, dH, vk, lp int32
	var vl, lq, lr, ls, lt, vm, lu, vn, lv, lw, lx, gp, gq, bw, gr, gs int32
	var gt, vo, dI, vp, ly, lz, gu, vq, lA, vr, vs, vt, vu, vv, vw, vx int32
	var lB, vy, vz, vA, vB, vC, vD, vE, lC, vF, vG, bx, gv, vH, lD, vI int32
	var vJ, vK, vL, vM, vN, vO, vP, lE, vQ, vR, vS, vT, vU, vV, vW, gw int32
	var vX, lF, vY, lG, vZ, gx, v0, v1, v2, lH, dJ, gy, gz, gA, gB, gC int32
	var gD, gE, v3, lI, v4, v5, v6, v7, v8, an, v9, wa, wb, wc, wd, we int32
	var wf, wg, wh, wi, dK, lJ, gF, gG, gH, gI, gJ, gK, gL, gM, wj, wk int32
	var wl, wm, wn, wo, wp, lK, wq, lL, a7, lM, wr, ws, gN, lN, lO, dL int32
	var wt, lP, wu, wv, lQ, af, ww, wx, wy, wz, wA, wB, wC, wD, ao, wE int32
	var wF, wG, lR, wH, lS, wI, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV int32
	var wJ, wK, wL, wM, wN, wO, ap, wP, wQ, wR, lT, wS, gO, wT, aK, aL int32
	var gP, gQ, gR, dW, gS, a8, gT, dX, dY, wU, lU, wV, wW, dZ, d0, d1 int32
	var d2, d3, wX, wY, wZ, lV, w0, lW, w1, gU, gV, gW, w2, d4, w3, w4 int32
	var w5, w6, w7, by, w8, w9, xa, xb, xc, xd, d5, gX, gY, gZ, lX, g0 int32
	var xe, xf, xg, xh, xi, xj, xk, lY, xl, lZ, a9, l4, xm, xn, g1, l5 int32
	var l6, d6, xo, l7, xp, xq, l8, ba, xr, xs, xt, xu, xv, xw, xx, xy int32
	var bz, xz, xA, xB, l9, xC, ma, z, A, xD, g, h, i, j, k, l int32
	var n, o, p, q, r, xE, xF, xG, xH, xI, xJ, aq, xK, xL, xM int32
	var xN, mb, mc, xO, xP, xQ, xR, md, me, xS, xT, xU, xV, xW, xX, xY int64
	var xZ, x0, x1, x2, x3, x4, x5, x6, x7, x8 int64
	_, _, _, _ = tj, tQ, un, vI
	c = 0
	mf = m.G1
	if mf == 2 {
		goto D
	}
	e = l0
	y = l1
	J = l2
	K = l3
	g2 = c
	g3 = c
	g4 = c
	L = c
	N = c
	D = c
E:
	mu = m.G1
	if mu == 2 {
		goto F
	}
	t = c
G:
	mB = m.G1
	if mB == 0 {
		goto H
	}
	F = g2
	G = g3
	d = g4
I:
	mE = m.G1
	if mE == 0 {
		goto J
	}
	cb = y
	cc = J
	aN = K
	cd = F
	aO = G
	ce = L
	cf = N
K:
	mH = m.G1
	g8 = 0
	if base.B2i32(mH == g8)|base.B2i32(t == g8) != 0 {
		goto L
	}
M:
	mJ = m.G1
	if mJ == 0 {
		goto N
	}
	bA = cb
	cg = cc
	aP = cd
	bB = ce
	d8 = cf
O:
	mN = m.G1
	if mN == 0 {
		goto P
	}
	ch = d8
	ci = D
Q:
	mQ = m.G1
	if base.B2i32(mQ == 0)|base.B2i32(t == 1) != 0 {
		goto R
	}
	ec = cg
S:
	nl = m.G1
	if nl == 0 {
		goto T
	}
	hj = aO
U:
	ed = bA
	cm = ec
	ee = hj
	ef = ch
	eg = ci
V:
	nm = m.G1
	if base.B2i32(nm == 0)|base.B2i32(t == 2) != 0 {
		goto W
	}
	eh = ed
X:
	np = m.G1
	if np == 0 {
		z = eh
		A = d
		goto b
	}
	cn = eh
	hk = cm
	hl = aN
	hm = aP
	hn = ee
	ho = bB
	hp = ef
	hq = eg
Y:
	nq = m.G1
	if nq == 0 {
		goto Z
	}
	aQ = cn
	hr = hk
	hs = hl
	ht = hm
	ei = hn
	ej = ho
	ek = hp
	el = hq
aa:
	ns = m.G1
	if ns == 0 {
		goto ab
	}
	hw = hr
	em = hs
	en = ht
ac:
	nu = m.G1
	if nu == 0 {
		goto ad
	}
	cp = e
	cq = hw
	cr = em
	cs = en
ae:
	nx = m.G1
	if base.B2i32(nx == 0)|base.B2i32(t == 3) != 0 {
		goto af
	}
ag:
	hy = cp
	hz = cq
	hA = cr
	hB = cs
ah:
	nz = m.G1
	if nz == 0 {
		goto ai
	}
	aR = hy
	aS = aQ
	hC = hz
	hD = hA
	hE = hB
	eo = ei
	ep = ej
	eq = ek
	er = el
aj:
	nB = m.G1
	if nB == 0 {
		goto ak
	}
	hH = hC
	es = hD
	et = hE
al:
	nD = m.G1
	if nD == 0 {
		goto am
	}
	cu = aR
	cv = hH
	cw = es
	cx = et
an:
	nG = m.G1
	if base.B2i32(nG == 0)|base.B2i32(t == 4) != 0 {
		goto ao
	}
ap:
	hJ = cu
	hK = cv
	hL = cw
	hM = cx
aq:
	nI = m.G1
	if nI == 0 {
		goto ar
	}
	ay = hJ
	aT = aS
	hN = hK
	hO = hL
	hP = hM
	hQ = eo
	hR = ep
	hS = eq
	cy = er
as:
	nK = m.G1
	if nK == 0 {
		goto at
	}
	cB = hN
	cC = hO
	cD = hP
	bD = hQ
	bE = hR
	bF = hS
au:
	nN = m.G1
	if base.B2i32(nN == 0)|base.B2i32(t == 5) != 0 {
		goto av
	}
aw:
	nP = m.G1
	if nP == 0 {
		goto ax
	}
	cE = ay
	cF = cB
	ex = cC
	cG = cD
ay:
	nR = m.G1
	if base.B2i32(nR == 0)|base.B2i32(t == 6) != 0 {
		goto az
	}
	eD = aT
aA:
	os = m.G1
	if os == 0 {
		z = eD
		A = d
		goto b
	}
	id = cE
	cK = eD
	ie = cF
	ig = ex
	ih = cG
	ii = bD
	ij = bE
	ik = bF
	il = cy
aB:
	ot = m.G1
	if ot == 0 {
		goto aC
	}
	B = id
	E = cK
	im = ie
	eE = ig
	eF = ih
	bd = ii
	be = ij
	cL = ik
	aW = il
aD:
	ov = m.G1
	if ov == 0 {
		goto aE
	}
	cM = im
aF:
	ox = m.G1
	if ox == 0 {
		goto aG
	}
	bH = cM
	bI = eE
	bJ = eF
	bK = bd
	bL = be
aH:
	oE = m.G1
	if base.B2i32(oE == 0)|base.B2i32(t == 7) != 0 {
		goto aI
	}
aJ:
	oG = m.G1
	if base.B2i32(oG == 0)|base.B2i32(t == 8) != 0 {
		goto aK
	}
	iv = bH
aL:
	bM = iv
	bN = bI
	bO = bJ
	bP = bK
	bQ = bL
g:
	oJ = m.G1
	if oJ == 0 {
		goto aM
	}
	ac = B
	az = E
	iA = bM
	iB = bN
	eP = bO
	bh = bP
	bi = bQ
	bj = cL
	bk = aW
aN:
	oV = m.G1
	if oV == 0 {
		goto aO
	}
	cS = iA
	aX = iB
aP:
	oW = m.G1
	if base.B2i32(oW == 0)|base.B2i32(t == 9) != 0 {
		goto aQ
	}
	aY = eP
aR:
	pr = m.G1
	ps = m.G1
	if ps != 0 {
		goto aS
	}
	cW = base.B2i32(aY == 0)
aT:
	if cW != 0 {
		goto aU
	}
	iG = 1
aV:
	if iG != 0 {
		goto aW
	}
aX:
	pv = m.G1
	if pv != 0 {
		goto aY
	}
	bU = az + 8
aZ:
	pw = m.G1
	if base.B2i32(pw == 0)|base.B2i32(t == 11) != 0 {
		goto a0
	}
	cX = aY
a1:
	pz = m.G1
	if base.B2i32(pz == 0)|base.B2i32(t == 12) != 0 {
		goto a2
	}
	iJ = ac
a3:
	pC = m.G1
	if pC == 0 {
		goto a4
	}
	iK = iJ
	cY = az
	iL = bU
	iM = aX
	iN = cX
	iO = c
	iP = c
	iQ = c
	iR = t
	iS = c
	iT = c
	iU = c
	iV = bh
	eT = d
	iW = bi
	iX = c
	iY = bj
	iZ = c
	i0 = c
	i1 = c
	i2 = c
	i3 = c
	i4 = bk
	i5 = c
a5:
	pD = m.G1
	if pD == 0 {
		goto a6
	}
	cZ = iK
	aZ = cY
	i6 = iL
	eU = iM
	i7 = iN
	i8 = iO
	i9 = iP
	ja = iQ
	eV = iR
	jb = iS
	jc = iT
	jd = iU
	eW = iV
	bV = eT
	eX = iW
	je = iX
	eY = iY
	jf = iZ
	jg = i0
	jh = i1
	ji = i2
	jj = i3
	eZ = i4
	jk = i5
a7:
	pF = m.G1
	if pF == 0 {
		goto a8
	}
	c0 = cZ
	c1 = i6
	c2 = eU
	c3 = i7
a9:
	pI = m.G1
	if base.B2i32(pI == 0)|base.B2i32(eV == 13) != 0 {
		goto ba
	}
bb:
	pK = m.G1
	if pK == 0 {
		z = aZ
		A = bV
		goto b
	}
	c4 = c0
	bl = aZ
	c5 = c1
	jl = c2
	jm = c3
	jn = i8
	jo = i9
	jp = ja
	e0 = eV
	jq = jb
	jr = jc
	js = jd
	jt = eW
	bW = bV
	e1 = eX
	ju = je
	e2 = eY
	jv = jf
	jw = jg
	jx = jh
	jy = ji
	jz = jj
	e3 = eZ
	jA = jk
bc:
	pL = m.G1
	if pL == 0 {
		goto bd
	}
	c6 = jl
	c7 = jm
	e5 = jt
be:
	pN = m.G1
	if base.B2i32(pN == 0)|base.B2i32(e0 == 14) != 0 {
		goto bf
	}
	e6 = c4
bg:
	pQ = m.G1
	if pQ == 0 {
		goto bh
	}
	f = e6
	s = bl
	H = c5
	jD = c6
	jE = c7
	jF = jn
	jG = jo
	jH = jp
	v = e0
	jI = jq
	jJ = jr
	jK = js
	e7 = e5
	u = bW
	e8 = e1
	jL = ju
	w = e2
	jM = jv
	jN = jw
	jO = jx
	jP = jy
	jQ = jz
	x = e3
	Z = jA
bi:
	pR = m.G1
	if pR == 0 {
		goto bj
	}
	bm = jD
	bn = jE
	C = e7
	c8 = e8
bk:
	p1 = m.G1
	if p1 == 0 {
		goto bl
	}
	bZ = bm
	c9 = c8
bm:
	p3 = m.G1
	if base.B2i32(p3 == 0)|base.B2i32(v == 15) != 0 {
		goto bn
	}
	e9 = bn
bo:
	p6 = m.G1
	if p6 == 0 {
		fe = bZ
		bp = e9
		db = c9
		goto j
	}
	b0 = bZ
	fa = e9
	jT = c9
bp:
	p7 = m.G1
	if p7 == 0 {
		goto bq
	}
	jV = jT
br:
	bo = b0
	jW = fa
	da = jV
bs:
	p8 = m.G1
	if p8 == 0 {
		goto bt
	}
	fb = bo
	aB = jW
	fc = da
bu:
	qa = m.G1
	if base.B2i32(qa == 0)|base.B2i32(v == 16) != 0 {
		goto bv
	}
	j6 = aB
bw:
	fe = fb
	bp = j6
	db = fc
j:
	qB = m.G1
	if qB == 0 {
		goto bx
	}
	j8 = fe
by:
	j9 = j8
	ar = bp
	ah = db
bz:
	qC = m.G1
	if qC == 0 {
		goto bA
	}
	a0 = j9
bB:
	qE = m.G1
	if qE == 0 {
		goto bC
	}
	b2 = s
	dc = H
bD:
	qF = m.G1
	if base.B2i32(qF == 0)|base.B2i32(v == 17) != 0 {
		goto bE
	}
	di = dc
bF:
	rs = m.G1
	if base.B2i32(rs == 0)|base.B2i32(v == 18) != 0 {
		goto bG
	}
	fp = b2
bH:
	rv = m.G1
	if rv == 0 {
		z = fp
		A = u
		goto b
	}
	ai = fp
	fq = di
bI:
	rw = m.G1
	if rw != 0 {
		goto bJ
	}
	dj = base.B2i32(fq == 0)
bK:
	rx = m.G1
	if rx == 0 {
		goto bL
	}
	dk = dj
	dl = a0
	dm = ar
	dn = C
bM:
	rB = m.G1
	if base.B2i32(rB == 0)|base.B2i32(v == 19) != 0 {
		goto bN
	}
bO:
	fr = dk
	b5 = dl
	b6 = dm
	b7 = dn
k:
	rD = m.G1
	if rD != 0 {
		goto bP
	}
	b8 = ai + 28
bQ:
	rE = m.G1
	if base.B2i32(rE == 0)|base.B2i32(v == 20) != 0 {
		goto bR
	}
bS:
	rG = m.G1
	if base.B2i32(rG == 0)|base.B2i32(v == 21) != 0 {
		goto bT
	}
	fJ = ai
bU:
	s0 = m.G1
	if s0 == 0 {
		z = fJ
		A = u
		goto b
	}
	fK = f
	fL = fJ
	fM = b8
	fN = b5
	fO = b6
	fP = v
	fQ = b7
	fR = u
	fS = ah
	fT = w
	fU = x
	kX = Z
bV:
	s1 = m.G1
	if base.B2i32(s1 == 0)|base.B2i32(fP == 22) != 0 {
		goto bW
	}
bX:
	tx = m.G1
	if tx == 0 {
		goto bY
	}
	fW = fK
	fX = fL
	fY = fM
	fZ = fN
	f0 = fO
	f1 = fP
	f2 = fQ
	f3 = fR
	f4 = fS
	f5 = fT
	f6 = fU
	k3 = kX
bZ:
	ty = m.G1
	if base.B2i32(ty == 0)|base.B2i32(f1 == 23) != 0 {
		goto b0
	}
b1:
	t4 = m.G1
	if t4 == 0 {
		goto b2
	}
	f8 = fW
	f9 = fX
	ga = fY
	gb = fZ
	gc = f0
	gd = f1
	ge = f2
	gf = f3
	gg = f4
	gh = f5
	gi = f6
	k9 = k3
b3:
	t5 = m.G1
	if base.B2i32(t5 == 0)|base.B2i32(gd == 24) != 0 {
		goto b4
	}
b5:
	uB = m.G1
	if uB == 0 {
		goto b6
	}
	P = f8
	I = f9
	ad = ga
	S = gb
	T = gc
	U = gd
	V = ge
	Q = gf
	W = gg
	X = gh
	Y = gi
	ae = k9
c:
	uC = m.G1
	if uC == 0 {
		goto b7
	}
	gk = ad
b8:
	uD = m.G1
	if base.B2i32(uD == 0)|base.B2i32(U == 25) != 0 {
		goto b9
	}
	gO = I
ca:
	wT = m.G1
	if wT == 0 {
		z = gO
		A = Q
		goto b
	}
	aK = P
	aL = gO
	gP = gk
	gQ = S
	gR = T
	dW = U
	gS = V
	a8 = Q
	gT = W
	dX = X
	dY = Y
l:
	wU = m.G1
	if wU == 0 {
		goto cb
	}
	dZ = gP
	d0 = gQ
	d1 = gR
	d2 = gS
	d3 = gT
cc:
	wX = m.G1
	if base.B2i32(wX == 0)|base.B2i32(dW == 26) != 0 {
		goto cd
	}
ce:
	wZ = m.G1
	if wZ == 0 {
		goto cf
	}
	gU = aK
	gV = dZ
	gW = d0
cg:
	w2 = m.G1
	if base.B2i32(w2 == 0)|base.B2i32(dW == 27) != 0 {
		goto ch
	}
	ma = aL
ci:
	z = ma
	A = a8
b:
	xD = m.G1
	if xD == 0 {
		goto cj
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	mg = m.G2
	mh = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	*(*int32)(unsafe.Add(a, uint32(mg))) = mi - 40
	mj = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(mj)))
	mk = *(*int32)(unsafe.Add(a, uint32(ag)))
	ml = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	mm = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	mn = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	mo = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	mp = *(*int32)(unsafe.Add(a, uint32(ag)+24))
	mq = *(*int32)(unsafe.Add(a, uint32(ag)+28))
	mr = *(*int32)(unsafe.Add(a, uint32(ag)+32))
	ms = *(*int32)(unsafe.Add(a, uint32(ag)+36))
	mt = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	e = mk
	y = mt
	J = ml
	K = mm
	g2 = mn
	g3 = mo
	g4 = mp
	L = mq
	N = mr
	D = ms
	goto E
a:
	xE = m.G2
	xF = *(*int32)(unsafe.Add(a, uint32(xE)))
	*(*int32)(unsafe.Add(a, uint32(xF))) = r
	xG = m.G2
	xH = m.G2
	xI = *(*int32)(unsafe.Add(a, uint32(xH)))
	*(*int32)(unsafe.Add(a, uint32(xG))) = xI + 4
	xJ = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(xJ)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = g
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(aq)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(aq)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(aq)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(aq)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(aq)+36)) = q
	xK = m.G2
	xL = m.G2
	xM = *(*int32)(unsafe.Add(a, uint32(xL)))
	*(*int32)(unsafe.Add(a, uint32(xK))) = xM + 40
	m.StepsLeft = b
	return 0
F:
	mv = m.G2
	mw = m.G2
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	*(*int32)(unsafe.Add(a, uint32(mv))) = mx - 4
	my = m.G2
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	t = mA
	goto G
H:
	mC = m.G0
	g5 = mC - 48
	m.G0 = g5
	mD = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	F = 118
	G = mD - 10
	d = g5
	goto I
J:
	switch G {
	case 0, 102:
		ay = e
		aT = y
		hN = J
		hO = K
		hP = F
		hQ = G
		hR = L
		hS = N
		cy = D
		goto as
	default:
		aK = e
		aL = y
		gP = J
		gQ = K
		gR = F
		dW = t
		gS = G
		a8 = d
		gT = L
		dX = N
		dY = D
		goto l
	case 9:
		f = e
		s = y
		H = J
		jD = K
		jE = F
		jF = c
		jG = c
		jH = c
		v = t
		jI = c
		jJ = c
		jK = c
		e7 = G
		u = d
		e8 = L
		jL = c
		w = N
		jM = c
		jN = c
		jO = c
		jP = c
		jQ = c
		x = D
		Z = c
		goto bi
	case 20:
		cn = y
		hk = J
		hl = K
		hm = F
		hn = G
		ho = L
		hp = N
		hq = D
		goto Y
	case 27:
		aQ = y
		hr = J
		hs = K
		ht = F
		ei = G
		ej = L
		ek = N
		el = D
		goto aa
	case 32:
		aR = e
		aS = y
		hC = J
		hD = K
		hE = F
		eo = G
		ep = L
		eq = N
		er = D
		goto aj
	case 41:
		z = y
		A = d
		goto b
	case 42:
		goto ck
	case 53:
		id = e
		cK = y
		ie = J
		ig = K
		ih = F
		ii = G
		ij = L
		ik = N
		il = D
		goto aB
	case 70:
		iK = e
		cY = y
		iL = J
		iM = K
		iN = F
		iO = c
		iP = c
		iQ = c
		iR = t
		iS = c
		iT = c
		iU = c
		iV = G
		eT = d
		iW = L
		iX = c
		iY = N
		iZ = c
		i0 = c
		i1 = c
		i2 = c
		i3 = c
		i4 = D
		i5 = c
		goto a5
	case 79:
		ac = e
		az = y
		iA = J
		iB = K
		eP = F
		bh = G
		bi = L
		bj = N
		bk = D
		goto aN
	case 87:
		B = e
		E = y
		im = J
		eE = K
		eF = F
		bd = G
		be = L
		cL = N
		aW = D
		goto aD
	case 95:
		cZ = e
		aZ = y
		i6 = J
		eU = K
		i7 = F
		i8 = c
		i9 = c
		ja = c
		eV = t
		jb = c
		jc = c
		jd = c
		eW = G
		bV = d
		eX = L
		je = c
		eY = N
		jf = c
		jg = c
		jh = c
		ji = c
		jj = c
		eZ = D
		jk = c
		goto a7
	case 98:
		goto cl
	case 124:
		goto cm
	case 127:
		aM = F
	case 128:
		goto cn
	case 129:
		goto co
	case 130:
		c4 = e
		bl = y
		c5 = J
		jl = K
		jm = F
		jn = c
		jo = c
		jp = c
		e0 = t
		jq = c
		jr = c
		js = c
		jt = G
		bW = d
		e1 = L
		ju = c
		e2 = N
		jv = c
		jw = c
		jx = c
		jy = c
		jz = c
		e3 = D
		jA = c
		goto bc
	case 135:
		goto cp
	}
d:
	g6 = y + 8
	mF = *(*int32)(unsafe.Add(a, uint32(g6)))
	g7 = y + 12
	mG = *(*int32)(unsafe.Add(a, uint32(g7)))
	cb = mG
	cc = g7
	aN = g6
	cd = aM
	aO = e + 4
	ce = e + 276
	cf = mF
	goto K
cp:
	aM = 125
	goto d
cm:
	aM = 124
	goto d
cl:
	aM = 122
	goto d
co:
	aM = 121
	goto d
cn:
	aM = 120
	goto d
ck:
	aM = 119
	goto d
L:
	m.StepsLeft = b - 1
	Fn9221(m, aO, ce, cf, cb, cd)
	a = m.M
	b = m.StepsLeft
	mI = m.G1
	if mI == 1 {
		g = e
		h = cb
		i = cc
		j = aN
		k = cd
		l = aO
		n = d
		o = ce
		p = cf
		q = D
		r = 0
		goto a
	}
	goto M
N:
	mK = *(*int32)(unsafe.Add(a, uint32(e+172)))
	mL = *(*int32)(unsafe.Add(a, uint32(aN)))
	d7 = mK + mL
	g9 = *(*int32)(unsafe.Add(a, uint32(cc)))
	ha = e + 32
	mM = *(*int32)(unsafe.Add(a, uint32(ha)))
	bA = d7
	cg = g9
	aP = d7 + g9
	bB = ha
	d8 = base.B2i32(mM != d7)
	goto O
P:
	if d8 != 0 {
		goto cq
	}
	hb = *(*int32)(unsafe.Add(a, uint32(e+36)))
	mO = base.B2i32(hb != aP)
	if hb == aP {
		hc = e + 40
		mP = *(*int32)(unsafe.Add(a, uint32(hc)))
		ed = hc
		cm = mP
		ee = aO
		ef = mO
		eg = D
		goto V
	}
cq:
	ch = e + 40
	ci = e + 364
	goto Q
R:
	mR = m.G1
	if mR == 2 {
		goto cr
	}
	ck = aO
	d9 = ci
	ea = bA
	eb = cg
cs:
	m0 = m.G1
	m1 = m.G1
	if m1 == 2 {
		goto ct
	}
	hd = 0
cu:
	if base.B2i32(m0 == 0)|base.B2i32(hd == 0) != 0 {
		goto cv
	}
	hf = ck
cw:
	na = m.G1
	if na == 0 {
		goto cx
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	hh = 1
	nk = m.G1
	if nk == hh {
		g = e
		h = bA
		i = cg
		j = aN
		k = aP
		l = aO
		n = d
		o = bB
		p = ch
		q = ci
		r = hh
		goto a
	}
	ec = hg
	goto S
cr:
	mS = m.G2
	mT = m.G2
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	*(*int32)(unsafe.Add(a, uint32(mS))) = mU - 16
	mV = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(mV)))
	mW = *(*int32)(unsafe.Add(a, uint32(cj)))
	mX = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	mY = *(*int32)(unsafe.Add(a, uint32(cj)+8))
	mZ = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	ck = mW
	d9 = mX
	ea = mY
	eb = mZ
	goto cs
cy:
	nb = m.G2
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	*(*int32)(unsafe.Add(a, uint32(nc))) = he
	nd = m.G2
	ne = m.G2
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	*(*int32)(unsafe.Add(a, uint32(nd))) = nf + 4
	ng = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ng)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = ck
	*(*int32)(unsafe.Add(a, uint32(cl)+4)) = d9
	*(*int32)(unsafe.Add(a, uint32(cl)+8)) = ea
	*(*int32)(unsafe.Add(a, uint32(cl)+12)) = eb
	nh = m.G2
	ni = m.G2
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	*(*int32)(unsafe.Add(a, uint32(nh))) = nj + 16
	hg = 0
	goto m
ct:
	m2 = m.G2
	m3 = m.G2
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	*(*int32)(unsafe.Add(a, uint32(m2))) = m4 - 4
	m5 = m.G2
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	hd = m7
	goto cu
cv:
	he = 0
	m.StepsLeft = b - 1
	m8 = Fn9215(m, ck, d9, ea, eb, he)
	a = m.M
	b = m.StepsLeft
	m9 = m.G1
	if m9 == 1 {
		goto cy
	}
	hf = m8
	goto cw
cx:
	hg = hf
	goto m
T:
	*(*int32)(unsafe.Add(a, uint32(ch))) = ec
	hi = e + 36
	*(*int32)(unsafe.Add(a, uint32(hi))) = aP
	*(*int32)(unsafe.Add(a, uint32(bB))) = bA
	hj = hi
	goto U
W:
	m.StepsLeft = b - 1
	nn = Fn9466(m, e, aN, cm, 0)
	a = m.M
	b = m.StepsLeft
	no = m.G1
	if no == 1 {
		g = e
		h = ed
		i = cm
		j = aN
		k = aP
		l = ee
		n = d
		o = bB
		p = ef
		q = eg
		r = 2
		goto a
	}
	eh = nn
	goto X
Z:
	nr = 31
	*(*uint16)(unsafe.Add(a, uint32(cn))) = uint16(nr)
	z = cn
	A = d
	goto b
ab:
	hu = *(*int32)(unsafe.Add(a, uint32(e+316)))
	nt = *(*int32)(unsafe.Add(a, uint32(e+320)))
	hv = nt << 3
	hw = hu
	em = hv
	en = hu + hv
	goto ac
ad:
	co = en
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hx = *(*int32)(unsafe.Add(a, uint32(co)))
	switch hx {
	case 0, 7, 23, 34:
		hy = e
		hz = hx
		hA = em
		hB = co
		goto ah
	default:
	case 8, 9:
		goto cA
	}
	co = co - 8
	goto cz
cA:
	nv = *(*int32)(unsafe.Add(a, uint32(aQ+8)))
	nw = *(*int32)(unsafe.Add(a, uint32(aQ+12)))
	cp = e + 276
	cq = e + 4
	cr = nv
	cs = nw
	goto ae
af:
	m.StepsLeft = b - 1
	Fn9221(m, cq, cp, cr, cs, 297)
	a = m.M
	b = m.StepsLeft
	ny = m.G1
	if ny == 1 {
		g = cp
		h = aQ
		i = cq
		j = cr
		k = cs
		l = ei
		n = d
		o = ej
		p = ek
		q = el
		r = 3
		goto a
	}
	goto ag
ai:
	nA = 40
	*(*uint16)(unsafe.Add(a, uint32(aQ))) = uint16(nA)
	z = aQ
	A = d
	goto b
ak:
	hF = *(*int32)(unsafe.Add(a, uint32(aR+316)))
	nC = *(*int32)(unsafe.Add(a, uint32(aR+320)))
	hG = nC << 3
	hH = hF
	es = hG
	et = hF + hG
	goto al
am:
	ct = et
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hI = *(*int32)(unsafe.Add(a, uint32(ct)))
	switch hI {
	case 0, 7, 23, 34:
		hJ = aR
		hK = hI
		hL = es
		hM = ct
		goto aq
	default:
	case 8, 9:
		goto cC
	}
	ct = ct - 8
	goto cB
cC:
	nE = *(*int32)(unsafe.Add(a, uint32(aS+8)))
	nF = *(*int32)(unsafe.Add(a, uint32(aS+12)))
	cu = aR + 276
	cv = aR + 4
	cw = nE
	cx = nF
	goto an
ao:
	m.StepsLeft = b - 1
	Fn9221(m, cv, cu, cw, cx, 297)
	a = m.M
	b = m.StepsLeft
	nH = m.G1
	if nH == 1 {
		g = cu
		h = aS
		i = cv
		j = cw
		k = cx
		l = eo
		n = d
		o = ep
		p = eq
		q = er
		r = 4
		goto a
	}
	goto ap
ar:
	nJ = 43
	*(*uint16)(unsafe.Add(a, uint32(aS))) = uint16(nJ)
	z = aS
	A = d
	goto b
at:
	hT = aT + 8
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	nL = *(*int32)(unsafe.Add(a, uint32(ay+172)))
	eu = hU + nL
	cz = *(*int32)(unsafe.Add(a, uint32(aT+12)))
	if cz != 0 {
		goto cD
	}
	ew = 0
cE:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = eu
	if ew != 0 {
		goto cF
	}
	h0 = cz
cG:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = h0
	xO = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = xO
	cB = cz
	cC = ay + 4
	cD = ay + 276
	bD = hT
	bE = hU
	bF = d + 32
	goto au
cD:
	hV = 0
	cA = eu
	bC = cz
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bC) < 8 {
		goto cI
	}
	hW = 8
	xN = *(*int64)(unsafe.Add(a, uint32(cA)))
	mb = xN ^ base.I64_extend_i32_u(hV)*72340172838076673
	mc = -9187201950435737472
	if (72340172838076672-mb|mb)&mc == mc {
		cA = cA + hW
		bC = bC - hW
		goto cH
	}
cJ:
	ev = 0
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hX = ev + cA
	nM = int32(*(*uint8)(unsafe.Add(a, uint32(hX))))
	if nM == hV {
		hZ = hX
		goto cL
	}
	hY = ev + 1
	if bC != hY {
		ev = hY
		goto cK
	}
cM:
	hZ = 0
cL:
	ew = hZ
	goto cE
cI:
	if bC == 0 {
		goto cM
	}
	goto cJ
cF:
	h0 = ew - eu
	goto cG
av:
	m.StepsLeft = b - 1
	Fn9225(m, cC, cD, bE, cB, 298, bF)
	a = m.M
	b = m.StepsLeft
	nO = m.G1
	if nO == 1 {
		g = ay
		h = aT
		i = cB
		j = cC
		k = cD
		l = bD
		n = d
		o = bE
		p = bF
		q = cy
		r = 5
		goto a
	}
	goto aw
ax:
	h1 = ay + 28
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	h3 = h2 + 1
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3
	nQ = *(*int32)(unsafe.Add(a, uint32(ay)))
	xP = *(*int64)(unsafe.Add(a, uint32(bD)))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = xP
	cE = nQ
	cF = d + 24
	ex = h2
	cG = h3
	goto ay
az:
	cH = 0
	nS = m.G1
	if nS == 2 {
		goto cN
	}
	cI = cE
	ey = cG
	ez = cF
	eA = aT
	h4 = cH
	eB = cH
cO:
	n3 = m.G1
	if n3 == 2 {
		goto cP
	}
	h5 = cH
cQ:
	oa = m.G1
	if oa == 0 {
		goto cR
	}
	aU = h4
	h7 = cH
cS:
	ob = m.G1
	if ob == 0 {
		goto cT
	}
cU:
	od = m.G1
	ia = 0
	if base.B2i32(od == ia)|base.B2i32(h5 == ia) != 0 {
		goto cV
	}
	ib = aU
cW:
	aV = ib
cX:
	og = m.G1
	if og == 0 {
		goto cY
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	or = m.G1
	if or == 1 {
		g = cE
		h = aT
		i = cF
		j = ex
		k = cG
		l = bD
		n = d
		o = bE
		p = bF
		q = cy
		r = 6
		goto a
	}
	eD = ic
	goto aA
cN:
	nT = m.G2
	nU = m.G2
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	*(*int32)(unsafe.Add(a, uint32(nT))) = nV - 24
	nW = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(nW)))
	nX = *(*int32)(unsafe.Add(a, uint32(bb)))
	nY = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	nZ = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	n0 = *(*int32)(unsafe.Add(a, uint32(bb)+16))
	n1 = *(*int32)(unsafe.Add(a, uint32(bb)+20))
	n2 = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	cI = nX
	ey = n2
	ez = nZ
	eA = n0
	h4 = n1
	eB = nY
	goto cO
cZ:
	oi = m.G2
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	*(*int32)(unsafe.Add(a, uint32(oj))) = 0
	ok = m.G2
	ol = m.G2
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	*(*int32)(unsafe.Add(a, uint32(ok))) = om + 4
	on = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(on)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = cI
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = ey
	*(*int32)(unsafe.Add(a, uint32(bc)+8)) = eB
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = ez
	*(*int32)(unsafe.Add(a, uint32(bc)+16)) = eA
	*(*int32)(unsafe.Add(a, uint32(bc)+20)) = aU
	oo = m.G2
	op = m.G2
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	*(*int32)(unsafe.Add(a, uint32(oo))) = oq + 24
	ic = 0
	goto n
cP:
	n4 = m.G2
	n5 = m.G2
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	*(*int32)(unsafe.Add(a, uint32(n4))) = n6 - 4
	n7 = m.G2
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	h5 = n9
	goto cQ
cR:
	h6 = *(*int32)(unsafe.Add(a, uint32(cI)))
	aU = h6
	h7 = base.B2i32(h6 == 0)
	goto cS
cT:
	if h7 != 0 {
		goto o
	}
	oc = *(*int32)(unsafe.Add(a, uint32(aU+4)))
	eC = *(*int32)(unsafe.Add(a, uint32(aU+8)))
	h8 = oc - eC
	h9 = aU + eC
	cJ = (-12 - h9) & 3
	if uint32(h8) < uint32(cJ) {
		goto o
	}
	if !(uint32(h8-cJ) < 20) {
		*(*int32)(unsafe.Add(a, uint32(aU+8))) = cJ + eC + 20
		aV = cJ + (h9 + 12)
		goto cX
	}
o:
	goto cU
cV:
	m.StepsLeft = b - 1
	oe = Fn9176(m, cI, 20, 4)
	a = m.M
	b = m.StepsLeft
	of = m.G1
	if of == 1 {
		goto cZ
	}
	ib = oe
	goto cW
cY:
	*(*int32)(unsafe.Add(a, uint32(aV)+16)) = eA
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = ey
	*(*uint16)(unsafe.Add(a, uint32(aV)+2)) = uint16(eB)
	oh = 51
	*(*uint16)(unsafe.Add(a, uint32(aV))) = uint16(oh)
	xQ = *(*int64)(unsafe.Add(a, uint32(ez)))
	*(*int64)(unsafe.Add(a, uint32(aV)+8)) = xQ
	ic = aV
	goto n
aC:
	ou = 64
	*(*uint16)(unsafe.Add(a, uint32(cK))) = uint16(ou)
	z = cK
	A = d
	goto b
aE:
	ow = *(*int32)(unsafe.Add(a, uint32(E+12)))
	cM = base.B2i32(ow != 2)
	goto aF
aG:
	if cM != 0 {
		bM = cM
		bN = eE
		bO = eF
		bP = bd
		bQ = be
		goto g
	}
	cN = *(*int32)(unsafe.Add(a, uint32(E+8)))
	oy = *(*int32)(unsafe.Add(a, uint32(B+172)))
	eG = cN + oy
	in = int32(*(*uint8)(unsafe.Add(a, uint32(eG))))
	oz = base.B2i32(in != 95)
	if in != 95 {
		bM = oz
		bN = cN
		bO = eG
		bP = bd
		bQ = be
		goto g
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(eG+1))))
	oA = base.B2i32(bf == 48)
	if bf == 48 {
		bM = oA
		bN = cN
		bO = bf
		bP = bd
		bQ = be
		goto g
	}
	oB = base.B2i32(base.B2i32(uint32((bf-48)&255) < 10) == 0)
	if base.B2i32(uint32((bf-48)&255) < 10) == 0 {
		bM = oB
		bN = cN
		bO = bf
		bP = bd
		bQ = be
		goto g
	}
	io = *(*int32)(unsafe.Add(a, uint32(E+8)))
	oC = *(*int32)(unsafe.Add(a, uint32(B+172)))
	eH = io + oC
	cO = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if cO != 0 {
		goto c0
	}
	eJ = 0
c1:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = eH
	if eJ != 0 {
		goto c2
	}
	iu = cO
c3:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = iu
	xS = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = xS
	bH = B + 4
	bI = cO
	bJ = B + 276
	bK = io
	bL = d + 16
	goto aH
c0:
	ip = 0
	cP = eH
	bG = cO
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bG) < 8 {
		goto c5
	}
	iq = 8
	xR = *(*int64)(unsafe.Add(a, uint32(cP)))
	md = xR ^ base.I64_extend_i32_u(ip)*72340172838076673
	me = -9187201950435737472
	if (72340172838076672-md|md)&me == me {
		cP = cP + iq
		bG = bG - iq
		goto c4
	}
c6:
	eI = 0
c7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ir = eI + cP
	oD = int32(*(*uint8)(unsafe.Add(a, uint32(ir))))
	if oD == ip {
		it = ir
		goto c8
	}
	is = eI + 1
	if bG != is {
		eI = is
		goto c7
	}
c9:
	it = 0
c8:
	eJ = it
	goto c1
c5:
	if bG == 0 {
		goto c9
	}
	goto c6
c2:
	iu = eJ - eH
	goto c3
aI:
	m.StepsLeft = b - 1
	Fn9225(m, bH, bJ, bK, bI, 213, bL)
	a = m.M
	b = m.StepsLeft
	oF = m.G1
	if oF == 1 {
		g = B
		h = E
		i = bH
		j = bI
		k = bJ
		l = bK
		n = d
		o = bL
		p = cL
		q = aW
		r = 7
		goto a
	}
	goto aJ
aK:
	m.StepsLeft = b - 1
	oH = Fn9253(m, E, 5001, B)
	a = m.M
	b = m.StepsLeft
	oI = m.G1
	if oI == 1 {
		g = B
		h = E
		i = bH
		j = bI
		k = bJ
		l = bK
		n = d
		o = bL
		p = cL
		q = aW
		r = 8
		goto a
	}
	iv = oH
	goto aL
aM:
	iw = 0
	cQ = *(*int32)(unsafe.Add(a, uint32(E+16)))
	oK = *(*int32)(unsafe.Add(a, uint32(B+308)))
	bR = base.B2i32(uint32(oK) <= uint32(cQ))
	if bR == iw {
		goto da
	}
	eK = iw
db:
	bS = *(*int32)(unsafe.Add(a, uint32(B+288)))
	bg = *(*int32)(unsafe.Add(a, uint32(bS+12)))
	if uint32(bg) <= uint32(eK) {
		goto dc
	}
	eL = -1
dd:
	eM = *(*int32)(unsafe.Add(a, uint32(E+20)))
	ix = base.B2i32(eL != eM)
	if eL != eM {
		fK = B
		fL = E
		fM = cQ
		fN = ix
		fO = eM
		fP = t
		fQ = bR
		fR = d
		fS = bg
		fT = bS
		fU = aW
		kX = c
		goto bV
	}
	iy = 0
	if bR == iy {
		goto de
	}
	eN = ix
	bT = iy
df:
	oR = base.B2i32(uint32(bT) < uint32(bg))
	if uint32(bT) < uint32(bg) {
		fW = B
		fX = E
		fY = oR
		fZ = eN
		f0 = bT
		f1 = t
		f2 = bR
		f3 = d
		f4 = bg
		f5 = bS
		f6 = aW
		k3 = c
		goto bZ
	}
	oS = *(*int32)(unsafe.Add(a, uint32(B+292)))
	eO = oS + bT*24 + 12
	cR = *(*int32)(unsafe.Add(a, uint32(eO)))
	oT = base.B2i32(cR == 0)
	if cR == 0 {
		f8 = eO
		f9 = E
		ga = oT
		gb = eN
		gc = cR
		gd = t
		ge = bR
		gf = d
		gg = bg
		gh = bS
		gi = aW
		k9 = c
		goto b3
	}
	oU = 98
	*(*uint16)(unsafe.Add(a, uint32(E))) = uint16(oU)
	*(*int32)(unsafe.Add(a, uint32(eO))) = cR - 1
	z = E
	A = d
	goto b
da:
	oL = *(*int32)(unsafe.Add(a, uint32(B+304)))
	oM = *(*int32)(unsafe.Add(a, uint32(oL+cQ<<2)))
	eK = oM
	goto db
dc:
	oN = *(*int32)(unsafe.Add(a, uint32(bS+8)))
	oO = *(*int32)(unsafe.Add(a, uint32(B+292)))
	oP = *(*int32)(unsafe.Add(a, uint32(oO+eK*24+16)))
	eL = oN - oP
	goto dd
de:
	iz = *(*int32)(unsafe.Add(a, uint32(B+304)))
	oQ = *(*int32)(unsafe.Add(a, uint32(iz+cQ<<2)))
	eN = iz
	bT = oQ
	goto df
aO:
	cS = ac + 4
	aX = ac + 364
	goto aP
aQ:
	iC = 2
	oX = m.G1
	if oX == iC {
		goto dg
	}
	cU = cS
	eQ = aX
	eR = 16794915
	eS = iC
dh:
	o6 = m.G1
	o7 = m.G1
	if o7 == 2 {
		goto di
	}
	iD = 0
dj:
	if base.B2i32(o6 == 0)|base.B2i32(iD == 0) != 0 {
		goto dk
	}
	iE = cU
dl:
	pg = m.G1
	if pg == 0 {
		goto dm
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	pq = m.G1
	if pq == 1 {
		g = ac
		h = az
		i = cS
		j = aX
		k = eP
		l = bh
		n = d
		o = bi
		p = bj
		q = bk
		r = 9
		goto a
	}
	aY = iF
	goto aR
dg:
	oY = m.G2
	oZ = m.G2
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	*(*int32)(unsafe.Add(a, uint32(oY))) = o0 - 16
	o1 = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(o1)))
	o2 = *(*int32)(unsafe.Add(a, uint32(cT)))
	o3 = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	o4 = *(*int32)(unsafe.Add(a, uint32(cT)+8))
	o5 = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	cU = o2
	eQ = o3
	eR = o4
	eS = o5
	goto dh
dn:
	ph = m.G2
	pi = *(*int32)(unsafe.Add(a, uint32(ph)))
	*(*int32)(unsafe.Add(a, uint32(pi))) = 0
	pj = m.G2
	pk = m.G2
	pl = *(*int32)(unsafe.Add(a, uint32(pk)))
	*(*int32)(unsafe.Add(a, uint32(pj))) = pl + 4
	pm = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(pm)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cU
	*(*int32)(unsafe.Add(a, uint32(cV)+4)) = eQ
	*(*int32)(unsafe.Add(a, uint32(cV)+8)) = eR
	*(*int32)(unsafe.Add(a, uint32(cV)+12)) = eS
	pn = m.G2
	po = m.G2
	pp = *(*int32)(unsafe.Add(a, uint32(po)))
	*(*int32)(unsafe.Add(a, uint32(pn))) = pp + 16
	iF = 0
	goto p
di:
	o8 = m.G2
	o9 = m.G2
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	*(*int32)(unsafe.Add(a, uint32(o8))) = pa - 4
	pb = m.G2
	pc = *(*int32)(unsafe.Add(a, uint32(pb)))
	pd = *(*int32)(unsafe.Add(a, uint32(pc)))
	iD = pd
	goto dj
dk:
	m.StepsLeft = b - 1
	pe = Fn9215(m, cU, eQ, eR, eS, 2)
	a = m.M
	b = m.StepsLeft
	pf = m.G1
	if pf == 1 {
		goto dn
	}
	iE = pe
	goto dl
dm:
	iF = iE
	goto p
aS:
	cW = cS
	goto aT
aU:
	iG = pr
	goto aV
aW:
	pt = m.G1
	if base.B2i32(pt == 0)|base.B2i32(t == 10) != 0 {
		goto do
	}
dp:
	goto aX
do:
	iH = 0
	iI = 1
	m.StepsLeft = b - 1
	Fn9358(m, ac, aY, iH, iH, iI)
	a = m.M
	b = m.StepsLeft
	pu = m.G1
	if pu == iI {
		g = ac
		h = az
		i = cW
		j = aX
		k = aY
		l = bh
		n = d
		o = bi
		p = bj
		q = bk
		r = 10
		goto a
	}
	goto dp
aY:
	bU = cW
	goto aZ
a0:
	m.StepsLeft = b - 1
	px = Fn9466(m, ac, bU, aY, 0)
	a = m.M
	b = m.StepsLeft
	py = m.G1
	if py == 1 {
		g = ac
		h = az
		i = bU
		j = aX
		k = aY
		l = bh
		n = d
		o = bi
		p = bj
		q = bk
		r = 11
		goto a
	}
	cX = px
	goto a1
a2:
	m.StepsLeft = b - 1
	pA = Fn9253(m, az, 5001, ac)
	a = m.M
	b = m.StepsLeft
	pB = m.G1
	if pB == 1 {
		g = ac
		h = az
		i = bU
		j = aX
		k = cX
		l = bh
		n = d
		o = bi
		p = bj
		q = bk
		r = 12
		goto a
	}
	iJ = pA
	goto a3
a4:
	z = cX
	A = d
	goto b
a6:
	pE = 81
	*(*uint16)(unsafe.Add(a, uint32(cY))) = uint16(pE)
	z = cY
	A = eT
	goto b
a8:
	if eU == 0 {
		z = aZ
		A = bV
		goto b
	}
	pG = *(*int32)(unsafe.Add(a, uint32(aZ+8)))
	pH = *(*int32)(unsafe.Add(a, uint32(aZ+12)))
	c0 = cZ + 276
	c1 = cZ + 4
	c2 = pG
	c3 = pH
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn9221(m, c1, c0, c2, c3, 299)
	a = m.M
	b = m.StepsLeft
	pJ = m.G1
	if pJ == 1 {
		g = c0
		h = aZ
		i = c1
		j = c2
		k = c3
		l = eW
		n = bV
		o = eX
		p = eY
		q = eZ
		r = 13
		goto a
	}
	goto bb
bd:
	jB = bl + 24
	e4 = *(*int32)(unsafe.Add(a, uint32(jB)))
	pM = base.B2i32(e4 == 0)
	if e4 == 0 {
		z = bl
		A = bW
		goto b
	}
	c6 = e4
	c7 = jB
	e5 = pM
	goto be
bf:
	jC = 1
	m.StepsLeft = b - 1
	pO = Fn9499(m, c4, c6, c5, jC)
	a = m.M
	b = m.StepsLeft
	pP = m.G1
	if pP == jC {
		g = c4
		h = bl
		i = c5
		j = c6
		k = c7
		l = e5
		n = bW
		o = e1
		p = e2
		q = e3
		r = 14
		goto a
	}
	e6 = pO
	goto bg
bh:
	*(*int32)(unsafe.Add(a, uint32(c7))) = e6
	z = bl
	A = bW
	goto b
bj:
	O = *(*int32)(unsafe.Add(a, uint32(s+36)))
	pS = base.B2i32(O == 0)
	if O == 0 {
		P = f
		I = s
		ad = H
		S = pS
		T = O
		U = v
		V = e7
		Q = u
		W = e8
		X = w
		Y = x
		ae = Z
		goto c
	}
	pT = *(*int32)(unsafe.Add(a, uint32(f+172)))
	pU = *(*int32)(unsafe.Add(a, uint32(s+32)))
	aA = pT + pU
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(aA+O-1))))
	bY = base.B2i32(bX == 33)
	if bX == 33 {
		P = f
		I = s
		ad = H
		S = bX
		T = O
		U = v
		V = aA
		Q = u
		W = bY
		X = w
		Y = x
		ae = Z
		goto c
	}
	pV = base.B2i32(bX == 63)
	if bX == 63 {
		P = f
		I = s
		ad = H
		S = pV
		T = O
		U = v
		V = aA
		Q = u
		W = bY
		X = w
		Y = x
		ae = Z
		goto c
	}
	pW = *(*int32)(unsafe.Add(a, uint32(s+16)))
	if pW != 0 {
		goto dq
	}
	pY = base.B2i32(O <= 0)
	if O <= 0 {
		P = f
		I = s
		ad = H
		S = pY
		T = O
		U = v
		V = aA
		Q = u
		W = bY
		X = w
		Y = x
		ae = Z
		goto c
	}
dr:
	pZ = int32(*(*uint8)(unsafe.Add(a, uint32(f+486))))
	p0 = int32(*(*int8)(unsafe.Add(a, uint32(aA))))
	bm = p0
	bn = O
	C = aA
	c8 = base.B2i32(pZ != 1)
	goto bk
dq:
	pX = base.B2i32(O <= 0)
	if O <= 0 {
		P = f
		I = s
		ad = H
		S = pX
		T = O
		U = v
		V = aA
		Q = u
		W = bY
		X = w
		Y = x
		ae = Z
		goto c
	}
	jR = *(*int32)(unsafe.Add(a, uint32(s+24)))
	if jR != 0 {
		goto dr
	}
	P = f
	I = s
	ad = H
	S = jR
	T = O
	U = v
	V = aA
	Q = u
	W = bY
	X = w
	Y = x
	ae = Z
	goto c
bl:
	if c8 != 0 {
		b0 = bm
		fa = bn
		jT = c8
		goto bp
	}
	jS = base.B2i32(0 <= bm)
	if 0 <= bm {
		bo = bm
		jW = bn
		da = jS
		goto bs
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(f+336)))
	bZ = p2
	c9 = jS
	goto bm
bn:
	m.StepsLeft = b - 1
	p4 = Fn9231(m, bZ, C, bn)
	a = m.M
	b = m.StepsLeft
	p5 = m.G1
	if p5 == 1 {
		g = f
		h = s
		i = H
		j = bZ
		k = bn
		l = C
		n = u
		o = c9
		p = w
		q = x
		r = 15
		goto a
	}
	e9 = p4
	goto bo
bq:
	jU = base.B2i32(b0 < 0)
	if b0 < 0 {
		fb = b0
		aB = fa
		fc = jU
		goto bu
	}
	jV = jU
	goto br
bt:
	p9 = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+uint32(_consts[60]))))
	jX = p9 & 1
	if jX != 0 {
		j9 = bo
		ar = jX
		ah = da
		goto bz
	}
	fe = bo
	bp = base.B2i32(bo == 95)
	db = da
	goto j
bv:
	qb = m.G1
	if qb == 2 {
		goto ds
	}
	jY = 0
dt:
	qi = m.G1
	jZ = 0
	if base.B2i32(qi == jZ)&base.B2i32(jZ <= aB) != 0 {
		goto du
	}
	qs = m.G1
	j5 = 0
	if base.B2i32(qs == j5)|base.B2i32(jY == j5) != 0 {
		goto dv
	}
dw:
	qu = m.G1
	if qu == 0 {
		goto dx
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	qA = m.G1
	if qA == 1 {
		g = f
		h = s
		i = H
		j = fb
		k = aB
		l = C
		n = u
		o = fc
		p = w
		q = x
		r = 16
		goto a
	}
	j6 = b1
	goto bw
dy:
	qv = m.G2
	qw = *(*int32)(unsafe.Add(a, uint32(qv)))
	*(*int32)(unsafe.Add(a, uint32(qw))) = 0
	qx = m.G2
	qy = m.G2
	qz = *(*int32)(unsafe.Add(a, uint32(qy)))
	*(*int32)(unsafe.Add(a, uint32(qx))) = qz + 4
	b1 = 0
	goto e
ds:
	qc = m.G2
	qd = m.G2
	qe = *(*int32)(unsafe.Add(a, uint32(qd)))
	*(*int32)(unsafe.Add(a, uint32(qc))) = qe - 4
	qf = m.G2
	qg = *(*int32)(unsafe.Add(a, uint32(qf)))
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	jY = qh
	goto dt
du:
	j0 = 0
	if aB == j0 {
		fd = j0
		goto q
	}
	qj = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	qk = int32(*(*uint8)(unsafe.Add(a, uint32(qj)+uint32(_consts[61]))))
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(qk)+uint32(_consts[62]))))
	if j1 == 0 {
		goto dz
	}
	if aB == 1 {
		goto i
	}
	ql = int32(*(*uint8)(unsafe.Add(a, uint32(C+1))))
	qm = int32(*(*uint8)(unsafe.Add(a, uint32(ql)+uint32(_consts[61]))))
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(qm+j1<<4)+uint32(_consts[62]))))
	if j2 == 0 {
		goto dA
	}
	if aB == 2 {
		goto i
	}
	qn = int32(*(*uint8)(unsafe.Add(a, uint32(C+2))))
	qo = int32(*(*uint8)(unsafe.Add(a, uint32(qn)+uint32(_consts[61]))))
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(qo+j2<<4)+uint32(_consts[62]))))
	if j3 == 0 {
		goto dB
	}
	if aB == 3 {
		goto i
	}
	j4 = 4
	qp = int32(*(*uint8)(unsafe.Add(a, uint32(C+3))))
	qq = int32(*(*uint8)(unsafe.Add(a, uint32(qp)+uint32(_consts[61]))))
	qr = int32(*(*uint8)(unsafe.Add(a, uint32(qq+j3<<(uint(j4)%32))+uint32(_consts[62]))))
	if qr == 0 {
		fd = j4
		goto q
	}
i:
	fd = 0
q:
	b1 = fd
	goto e
dz:
	b1 = 1
	goto e
dA:
	b1 = 2
	goto e
dB:
	b1 = 3
	goto e
dv:
	m.StepsLeft = b - 1
	Fn9747(m, 16950852, 16908640, 365, 16856196)
	a = m.M
	b = m.StepsLeft
	qt = m.G1
	if qt == 1 {
		goto dy
	}
	goto dw
dx:
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	j7 = base.B2i32(bp == 0)
	if bp == 0 {
		P = f
		I = s
		ad = H
		S = j7
		T = bp
		U = v
		V = C
		Q = u
		W = db
		X = w
		Y = x
		ae = Z
		goto c
	}
	j8 = j7
	goto by
bA:
	ka = *(*int32)(unsafe.Add(a, uint32(s+44)))
	if ka != 0 {
		P = f
		I = s
		ad = H
		S = ka
		T = ar
		U = v
		V = C
		Q = u
		W = ah
		X = w
		Y = x
		ae = Z
		goto c
	}
	kb = *(*int32)(unsafe.Add(a, uint32(s+48)))
	if kb != 0 {
		P = f
		I = s
		ad = H
		S = kb
		T = ar
		U = v
		V = C
		Q = u
		W = ah
		X = w
		Y = x
		ae = Z
		goto c
	}
	kc = *(*int32)(unsafe.Add(a, uint32(s+68)))
	if kc != 0 {
		P = f
		I = s
		ad = H
		S = kc
		T = ar
		U = v
		V = C
		Q = u
		W = ah
		X = w
		Y = x
		ae = Z
		goto c
	}
	qD = *(*int32)(unsafe.Add(a, uint32(s+16)))
	a0 = qD
	goto bB
bC:
	if a0 != 0 {
		ai = s
		fq = H
		goto bI
	}
	xT = *(*int64)(unsafe.Add(a, uint32(s+32)))
	*(*int64)(unsafe.Add(a, uint32(u)+40)) = xT
	kd = u + 40
	b2 = kd
	dc = kd
	goto bD
bE:
	aC = 0
	qG = m.G1
	if qG == 2 {
		goto dC
	}
	aa = f
	dd = dc
	ke = aC
	kf = aC
	kg = aC
	ff = aC
	kh = aC
	fg = aC
	fh = aC
dD:
	qU = m.G1
	if qU == 2 {
		goto dE
	}
	fi = aC
dF:
	q1 = m.G1
	if q1 == 0 {
		goto dG
	}
	fk = dd
	bq = ke
	b3 = kf
	de = kg
	fl = kh
dH:
	q5 = m.G1
	if q5 == 0 {
		goto dI
	}
	df = fk
	dg = fg
	dh = fh
dJ:
	q8 = m.G1
	kk = 0
	if base.B2i32(q8 == kk)|base.B2i32(fi == kk) != 0 {
		goto dK
	}
	fm = df
dL:
	rb = m.G1
	if rb == 0 {
		goto dM
	}
dN:
	b4 = fm
	kl = dg
	km = dh
dO:
	rc = m.G1
	if rc != 0 {
		goto dP
	}
	fn = base.B2i32(b4 == 0)
dQ:
	rd = m.G1
	if rd == 0 {
		goto dR
	}
	fo = bq
dS:
	rf = m.G1
	if base.B2i32(rf == 0)|base.B2i32(fi == 1) != 0 {
		goto dT
	}
r:
	rh = m.G1
	if rh == 0 {
		goto dU
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	rr = m.G1
	if rr == 1 {
		g = f
		h = b2
		i = dc
		j = a0
		k = ar
		l = C
		n = u
		o = ah
		p = w
		q = x
		r = 17
		goto a
	}
	di = ku
	goto bF
dC:
	qH = m.G2
	qI = m.G2
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)))
	*(*int32)(unsafe.Add(a, uint32(qH))) = qJ - 36
	qK = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(qK)))
	qL = *(*int32)(unsafe.Add(a, uint32(as)))
	qM = *(*int32)(unsafe.Add(a, uint32(as)+8))
	qN = *(*int32)(unsafe.Add(a, uint32(as)+12))
	qO = *(*int32)(unsafe.Add(a, uint32(as)+16))
	qP = *(*int32)(unsafe.Add(a, uint32(as)+20))
	qQ = *(*int32)(unsafe.Add(a, uint32(as)+24))
	qR = *(*int32)(unsafe.Add(a, uint32(as)+28))
	qS = *(*int32)(unsafe.Add(a, uint32(as)+32))
	qT = *(*int32)(unsafe.Add(a, uint32(as)+4))
	aa = qL
	dd = qT
	ke = qN
	kf = qO
	kg = qP
	ff = qM
	kh = qQ
	fg = qR
	fh = qS
	goto dD
t:
	ri = m.G2
	rj = *(*int32)(unsafe.Add(a, uint32(ri)))
	*(*int32)(unsafe.Add(a, uint32(rj))) = kt
	rk = m.G2
	rl = m.G2
	rm = *(*int32)(unsafe.Add(a, uint32(rl)))
	*(*int32)(unsafe.Add(a, uint32(rk))) = rm + 4
	rn = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(rn)))
	*(*int32)(unsafe.Add(a, uint32(at))) = aa
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = ko
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = ff
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = kp
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = kq
	*(*int32)(unsafe.Add(a, uint32(at)+20)) = de
	*(*int32)(unsafe.Add(a, uint32(at)+24)) = fl
	*(*int32)(unsafe.Add(a, uint32(at)+28)) = kr
	*(*int32)(unsafe.Add(a, uint32(at)+32)) = ks
	ro = m.G2
	rp = m.G2
	rq = *(*int32)(unsafe.Add(a, uint32(rp)))
	*(*int32)(unsafe.Add(a, uint32(ro))) = rq + 36
	ku = 0
	goto s
dE:
	qV = m.G2
	qW = m.G2
	qX = *(*int32)(unsafe.Add(a, uint32(qW)))
	*(*int32)(unsafe.Add(a, uint32(qV))) = qX - 4
	qY = m.G2
	qZ = *(*int32)(unsafe.Add(a, uint32(qY)))
	q0 = *(*int32)(unsafe.Add(a, uint32(qZ)))
	fi = q0
	goto dF
dG:
	q2 = *(*int32)(unsafe.Add(a, uint32(aa+172)))
	q3 = *(*int32)(unsafe.Add(a, uint32(dd)))
	fj = q2 + q3
	ki = *(*int32)(unsafe.Add(a, uint32(dd+4)))
	kj = aa + 32
	q4 = *(*int32)(unsafe.Add(a, uint32(kj)))
	fk = base.B2i32(fj != q4)
	bq = fj
	b3 = fj + ki
	de = ki
	fl = kj
	goto dH
dI:
	if fk != 0 {
		goto dV
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(aa+36)))
	if b3 == q6 {
		q7 = *(*int32)(unsafe.Add(a, uint32(aa+40)))
		b4 = q7
		kl = fg
		km = fh
		goto dO
	}
dV:
	df = aa + 4
	dg = aa + 40
	dh = aa + 364
	goto dJ
dK:
	m.StepsLeft = b - 1
	q9 = Fn9214(m, df, dh, bq, de)
	a = m.M
	b = m.StepsLeft
	ra = m.G1
	if ra == 1 {
		ko = df
		kp = bq
		kq = b3
		kr = dg
		ks = dh
		kt = 0
		goto t
	}
	fm = q9
	goto dL
dM:
	*(*int32)(unsafe.Add(a, uint32(dg))) = fm
	*(*int32)(unsafe.Add(a, uint32(aa+36))) = b3
	*(*int32)(unsafe.Add(a, uint32(fl))) = bq
	goto dN
dP:
	fn = b3
	goto dQ
dR:
	if fn != 0 {
		goto r
	}
	re = *(*int32)(unsafe.Add(a, uint32(aa+172)))
	fo = bq - re
	goto dS
dT:
	m.StepsLeft = b - 1
	Fn9358(m, aa, b4, fo, de, ff)
	a = m.M
	b = m.StepsLeft
	kn = 1
	rg = m.G1
	if rg == kn {
		ko = b4
		kp = fo
		kq = fn
		kr = kl
		ks = km
		kt = kn
		goto t
	}
	goto r
dU:
	ku = b4
	goto s
bG:
	m.StepsLeft = b - 1
	rt = Fn9466(m, f, b2, di, 0)
	a = m.M
	b = m.StepsLeft
	ru = m.G1
	if ru == 1 {
		g = f
		h = b2
		i = di
		j = a0
		k = ar
		l = C
		n = u
		o = ah
		p = w
		q = x
		r = 18
		goto a
	}
	fp = rt
	goto bH
bJ:
	dj = fq
	goto bK
bL:
	if dj != 0 {
		fr = dj
		b5 = a0
		b6 = ar
		b7 = C
		goto k
	}
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(ai+2))))
	ry = base.B2i32(kv&4 == 0)
	if kv&4 == 0 {
		fr = ry
		b5 = a0
		b6 = ar
		b7 = C
		goto k
	}
	rz = *(*int32)(unsafe.Add(a, uint32(ai+8)))
	rA = *(*int32)(unsafe.Add(a, uint32(ai+12)))
	dk = f + 4
	dl = f + 276
	dm = rz
	dn = rA
	goto bM
bN:
	m.StepsLeft = b - 1
	Fn9221(m, dk, dl, dm, dn, 291)
	a = m.M
	b = m.StepsLeft
	rC = m.G1
	if rC == 1 {
		g = f
		h = ai
		i = dk
		j = dl
		k = dm
		l = dn
		n = u
		o = ah
		p = w
		q = x
		r = 19
		goto a
	}
	goto bO
bP:
	b8 = fr
	goto bQ
bR:
	m.StepsLeft = b - 1
	Fn9460(m, f, b8)
	a = m.M
	b = m.StepsLeft
	rF = m.G1
	if rF == 1 {
		g = f
		h = ai
		i = b8
		j = b5
		k = b6
		l = b7
		n = u
		o = ah
		p = w
		q = x
		r = 20
		goto a
	}
	goto bS
bT:
	rH = m.G1
	if rH == 2 {
		goto dW
	}
	aD = ai
	kw = jG
	kx = jI
	ky = jK
	do = f
	kz = jL
	kA = jM
	kB = jN
	kC = jO
	kD = jP
dX:
	rW = m.G1
	if rW == 2 {
		goto dY
	}
	kE = jF
dZ:
	r3 = m.G1
	if r3 == 0 {
		goto d0
	}
	dp = aD
	fs = kw
	ft = kx
	fu = ky
	fv = do
	fw = kz
	fx = kA
	fy = kB
	fz = kC
	fA = kD
d1:
	sa = m.G1
	kM = 0
	if base.B2i32(sa == kM)|base.B2i32(kE == kM) != 0 {
		goto d2
	}
	ds = dp
d3:
	sO = m.G1
	if sO == 0 {
		goto d4
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	sZ = m.G1
	if sZ == 1 {
		g = f
		h = ai
		i = b8
		j = b5
		k = b6
		l = b7
		n = u
		o = ah
		p = w
		q = x
		r = 21
		goto a
	}
	fJ = kW
	goto bU
dW:
	rI = m.G2
	rJ = m.G2
	rK = *(*int32)(unsafe.Add(a, uint32(rJ)))
	*(*int32)(unsafe.Add(a, uint32(rI))) = rK - 40
	rL = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(rL)))
	rM = *(*int32)(unsafe.Add(a, uint32(aj)))
	rN = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	rO = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	rP = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	rQ = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	rR = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	rS = *(*int32)(unsafe.Add(a, uint32(aj)+24))
	rT = *(*int32)(unsafe.Add(a, uint32(aj)+28))
	rU = *(*int32)(unsafe.Add(a, uint32(aj)+32))
	rV = *(*int32)(unsafe.Add(a, uint32(aj)+36))
	aD = rN
	kw = rV
	kx = rO
	ky = rP
	do = rM
	kz = rQ
	kA = rR
	kB = rS
	kC = rT
	kD = rU
	goto dX
d5:
	sQ = m.G2
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)))
	*(*int32)(unsafe.Add(a, uint32(sR))) = 0
	sS = m.G2
	sT = m.G2
	sU = *(*int32)(unsafe.Add(a, uint32(sT)))
	*(*int32)(unsafe.Add(a, uint32(sS))) = sU + 4
	sV = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(sV)))
	*(*int32)(unsafe.Add(a, uint32(al))) = fv
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = dp
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = ft
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = fu
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = fw
	*(*int32)(unsafe.Add(a, uint32(al)+20)) = fx
	*(*int32)(unsafe.Add(a, uint32(al)+24)) = fy
	*(*int32)(unsafe.Add(a, uint32(al)+28)) = fz
	*(*int32)(unsafe.Add(a, uint32(al)+32)) = fA
	*(*int32)(unsafe.Add(a, uint32(al)+36)) = fs
	sW = m.G2
	sX = m.G2
	sY = *(*int32)(unsafe.Add(a, uint32(sX)))
	*(*int32)(unsafe.Add(a, uint32(sW))) = sY + 40
	kW = 0
	goto u
dY:
	rX = m.G2
	rY = m.G2
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)))
	*(*int32)(unsafe.Add(a, uint32(rX))) = rZ - 4
	r0 = m.G2
	r1 = *(*int32)(unsafe.Add(a, uint32(r0)))
	r2 = *(*int32)(unsafe.Add(a, uint32(r1)))
	kE = r2
	goto dZ
d0:
	r4 = m.G0
	kF = 32
	aE = r4 - kF
	m.G0 = aE
	kG = 28
	kH = do + kG
	r5 = *(*int32)(unsafe.Add(a, uint32(kH)))
	kI = r5 + 1
	*(*int32)(unsafe.Add(a, uint32(kH))) = kI
	r6 = *(*int32)(unsafe.Add(a, uint32(aD+kG)))
	kJ = 16
	r7 = *(*int32)(unsafe.Add(a, uint32(aD+kJ)))
	r8 = int32(*(*uint16)(unsafe.Add(a, uint32(aD+2))))
	r9 = *(*int32)(unsafe.Add(a, uint32(do)))
	kK = 8
	kL = aD + kK
	xU = *(*int64)(unsafe.Add(a, uint32(kL)))
	*(*int64)(unsafe.Add(a, uint32(aE)+24)) = xU
	xV = *(*int64)(unsafe.Add(a, uint32(aD+20)))
	*(*int64)(unsafe.Add(a, uint32(aE)+16)) = xV
	xW = *(*int64)(unsafe.Add(a, uint32(aD+kF)))
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = xW
	dp = aE + 24
	fs = aE + kK
	ft = aE
	fu = kL
	fv = r9
	fw = kI
	fx = r6
	fy = r7
	fz = r8
	fA = aE + kJ
	goto d1
d2:
	sb = m.G1
	if sb == 2 {
		goto d6
	}
	dq = fv
	kN = jH
	fB = fw
	fC = fz
	fD = dp
	fE = fy
	fF = fA
	fG = fx
	fH = fs
d7:
	sp = m.G1
	if sp == 2 {
		goto d8
	}
	kO = jQ
d9:
	sw = m.G1
	if sw == 0 {
		goto ea
	}
	a1 = kN
	kQ = jJ
eb:
	sx = m.G1
	if sx == 0 {
		goto ec
	}
ed:
	sz = m.G1
	kT = 0
	if base.B2i32(sz == kT)|base.B2i32(kO == kT) != 0 {
		goto ee
	}
	kU = a1
ef:
	ak = kU
eg:
	sC = m.G1
	if sC == 0 {
		goto eh
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	sN = m.G1
	if sN == 1 {
		goto d5
	}
	ds = kV
	goto d3
d6:
	sc = m.G2
	sd = m.G2
	se = *(*int32)(unsafe.Add(a, uint32(sd)))
	*(*int32)(unsafe.Add(a, uint32(sc))) = se - 36
	sf = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(sf)))
	sg = *(*int32)(unsafe.Add(a, uint32(au)))
	sh = *(*int32)(unsafe.Add(a, uint32(au)+8))
	si = *(*int32)(unsafe.Add(a, uint32(au)+12))
	sj = *(*int32)(unsafe.Add(a, uint32(au)+16))
	sk = *(*int32)(unsafe.Add(a, uint32(au)+20))
	sl = *(*int32)(unsafe.Add(a, uint32(au)+24))
	sm = *(*int32)(unsafe.Add(a, uint32(au)+28))
	sn = *(*int32)(unsafe.Add(a, uint32(au)+32))
	so = *(*int32)(unsafe.Add(a, uint32(au)+4))
	dq = sg
	kN = sn
	fB = so
	fC = sh
	fD = si
	fE = sj
	fF = sk
	fG = sl
	fH = sm
	goto d7
ei:
	sE = m.G2
	sF = *(*int32)(unsafe.Add(a, uint32(sE)))
	*(*int32)(unsafe.Add(a, uint32(sF))) = 0
	sG = m.G2
	sH = m.G2
	sI = *(*int32)(unsafe.Add(a, uint32(sH)))
	*(*int32)(unsafe.Add(a, uint32(sG))) = sI + 4
	sJ = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(sJ)))
	*(*int32)(unsafe.Add(a, uint32(av))) = dq
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = fB
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = fC
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = fD
	*(*int32)(unsafe.Add(a, uint32(av)+16)) = fE
	*(*int32)(unsafe.Add(a, uint32(av)+20)) = fF
	*(*int32)(unsafe.Add(a, uint32(av)+24)) = fG
	*(*int32)(unsafe.Add(a, uint32(av)+28)) = fH
	*(*int32)(unsafe.Add(a, uint32(av)+32)) = a1
	sK = m.G2
	sL = m.G2
	sM = *(*int32)(unsafe.Add(a, uint32(sL)))
	*(*int32)(unsafe.Add(a, uint32(sK))) = sM + 36
	kV = 0
	goto v
d8:
	sq = m.G2
	sr = m.G2
	ss = *(*int32)(unsafe.Add(a, uint32(sr)))
	*(*int32)(unsafe.Add(a, uint32(sq))) = ss - 4
	st = m.G2
	su = *(*int32)(unsafe.Add(a, uint32(st)))
	sv = *(*int32)(unsafe.Add(a, uint32(su)))
	kO = sv
	goto d9
ea:
	kP = *(*int32)(unsafe.Add(a, uint32(dq)))
	a1 = kP
	kQ = base.B2i32(kP == 0)
	goto eb
ec:
	if kQ != 0 {
		goto w
	}
	sy = *(*int32)(unsafe.Add(a, uint32(a1+4)))
	fI = *(*int32)(unsafe.Add(a, uint32(a1+8)))
	kR = sy - fI
	kS = a1 + fI
	dr = (-12 - kS) & 3
	if uint32(kR) < uint32(dr) {
		goto w
	}
	if !(uint32(kR-dr) < 40) {
		*(*int32)(unsafe.Add(a, uint32(a1+8))) = dr + fI + 40
		ak = dr + (kS + 12)
		goto eg
	}
w:
	goto ed
ee:
	m.StepsLeft = b - 1
	sA = Fn9176(m, dq, 40, 4)
	a = m.M
	b = m.StepsLeft
	sB = m.G1
	if sB == 1 {
		goto ei
	}
	kU = sA
	goto ef
eh:
	*(*int32)(unsafe.Add(a, uint32(ak)+28)) = fG
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = fE
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = fB
	*(*uint16)(unsafe.Add(a, uint32(ak)+2)) = uint16(fC)
	sD = 22
	*(*uint16)(unsafe.Add(a, uint32(ak))) = uint16(sD)
	xX = *(*int64)(unsafe.Add(a, uint32(fH)))
	*(*int64)(unsafe.Add(a, uint32(ak)+32)) = xX
	xY = *(*int64)(unsafe.Add(a, uint32(fF)))
	*(*int64)(unsafe.Add(a, uint32(ak)+20)) = xY
	xZ = *(*int64)(unsafe.Add(a, uint32(fD)))
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = xZ
	kV = ak
	goto v
d4:
	sP = *(*int32)(unsafe.Add(a, uint32(ds+24)))
	if sP == 0 {
		goto ej
	}
ek:
	m.G0 = ft + 32
	kW = ds
	goto u
ej:
	x0 = *(*int64)(unsafe.Add(a, uint32(fu)))
	*(*int64)(unsafe.Add(a, uint32(ds+20))) = x0
	goto ek
bW:
	kY = 0
	s2 = m.G1
	if s2 == 2 {
		goto el
	}
	kZ = kY
em:
	s9 = m.G1
	if s9 == 2 {
		goto en
	}
	k0 = kY
eo:
	tg = m.G1
	if tg == 0 {
		goto ep
	}
	fV = kZ
eq:
	ti = m.G1
	k1 = 0
	if base.B2i32(ti == k1)|base.B2i32(k0 == k1) != 0 {
		goto er
	}
es:
	tl = m.G1
	if tl == 0 {
		goto et
	}
eu:
	tw = m.G1
	if tw == 1 {
		g = fK
		h = fL
		i = fM
		j = fN
		k = fO
		l = fQ
		n = fR
		o = fS
		p = fT
		q = fU
		r = 22
		goto a
	}
	goto bX
el:
	s3 = m.G2
	s4 = m.G2
	s5 = *(*int32)(unsafe.Add(a, uint32(s4)))
	*(*int32)(unsafe.Add(a, uint32(s3))) = s5 - 4
	s6 = m.G2
	s7 = *(*int32)(unsafe.Add(a, uint32(s6)))
	s8 = *(*int32)(unsafe.Add(a, uint32(s7)))
	kZ = s8
	goto em
ev:
	tm = m.G2
	tn = *(*int32)(unsafe.Add(a, uint32(tm)))
	*(*int32)(unsafe.Add(a, uint32(tn))) = 0
	to = m.G2
	tp = m.G2
	tq = *(*int32)(unsafe.Add(a, uint32(tp)))
	k2 = 4
	*(*int32)(unsafe.Add(a, uint32(to))) = tq + k2
	tr = m.G2
	ts = *(*int32)(unsafe.Add(a, uint32(tr)))
	*(*int32)(unsafe.Add(a, uint32(ts))) = fV
	tt = m.G2
	tu = m.G2
	tv = *(*int32)(unsafe.Add(a, uint32(tu)))
	*(*int32)(unsafe.Add(a, uint32(tt))) = tv + k2
	goto eu
en:
	ta = m.G2
	tb = m.G2
	tc = *(*int32)(unsafe.Add(a, uint32(tb)))
	*(*int32)(unsafe.Add(a, uint32(ta))) = tc - 4
	td = m.G2
	te = *(*int32)(unsafe.Add(a, uint32(td)))
	tf = *(*int32)(unsafe.Add(a, uint32(te)))
	k0 = tf
	goto eo
ep:
	th = m.G0
	br = th - 16
	m.G0 = br
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = 13614
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = 16796588
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = 16908559
	*(*int32)(unsafe.Add(a, uint32(br))) = 16855675
	fV = br
	goto eq
er:
	m.StepsLeft = b - 1
	tj = Fn9803(m, 18692832, 17010756, fV)
	a = m.M
	b = m.StepsLeft
	tk = m.G1
	if tk == 1 {
		goto ev
	}
	goto es
et:
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	k4 = 0
	tz = m.G1
	if tz == 2 {
		goto ew
	}
	k5 = k4
ex:
	tG = m.G1
	if tG == 2 {
		goto ey
	}
	k6 = k4
ez:
	tN = m.G1
	if tN == 0 {
		goto eA
	}
	f7 = k5
eB:
	tP = m.G1
	k7 = 0
	if base.B2i32(tP == k7)|base.B2i32(k6 == k7) != 0 {
		goto eC
	}
eD:
	tS = m.G1
	if tS == 0 {
		goto eE
	}
eF:
	t3 = m.G1
	if t3 == 1 {
		g = fW
		h = fX
		i = fY
		j = fZ
		k = f0
		l = f2
		n = f3
		o = f4
		p = f5
		q = f6
		r = 23
		goto a
	}
	goto b1
ew:
	tA = m.G2
	tB = m.G2
	tC = *(*int32)(unsafe.Add(a, uint32(tB)))
	*(*int32)(unsafe.Add(a, uint32(tA))) = tC - 4
	tD = m.G2
	tE = *(*int32)(unsafe.Add(a, uint32(tD)))
	tF = *(*int32)(unsafe.Add(a, uint32(tE)))
	k5 = tF
	goto ex
eG:
	tT = m.G2
	tU = *(*int32)(unsafe.Add(a, uint32(tT)))
	*(*int32)(unsafe.Add(a, uint32(tU))) = 0
	tV = m.G2
	tW = m.G2
	tX = *(*int32)(unsafe.Add(a, uint32(tW)))
	k8 = 4
	*(*int32)(unsafe.Add(a, uint32(tV))) = tX + k8
	tY = m.G2
	tZ = *(*int32)(unsafe.Add(a, uint32(tY)))
	*(*int32)(unsafe.Add(a, uint32(tZ))) = f7
	t0 = m.G2
	t1 = m.G2
	t2 = *(*int32)(unsafe.Add(a, uint32(t1)))
	*(*int32)(unsafe.Add(a, uint32(t0))) = t2 + k8
	goto eF
ey:
	tH = m.G2
	tI = m.G2
	tJ = *(*int32)(unsafe.Add(a, uint32(tI)))
	*(*int32)(unsafe.Add(a, uint32(tH))) = tJ - 4
	tK = m.G2
	tL = *(*int32)(unsafe.Add(a, uint32(tK)))
	tM = *(*int32)(unsafe.Add(a, uint32(tL)))
	k6 = tM
	goto ez
eA:
	tO = m.G0
	bs = tO - 16
	m.G0 = bs
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = 947
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = 16796700
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = 16908559
	*(*int32)(unsafe.Add(a, uint32(bs))) = 16825261
	f7 = bs
	goto eB
eC:
	m.StepsLeft = b - 1
	tQ = Fn9803(m, 18692832, 17010756, f7)
	a = m.M
	b = m.StepsLeft
	tR = m.G1
	if tR == 1 {
		goto eG
	}
	goto eD
eE:
	base.Wasm_trap_unreachable()
	for {
	}
b2:
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	la = 0
	t6 = m.G1
	if t6 == 2 {
		goto eH
	}
	lb = la
eI:
	ud = m.G1
	if ud == 2 {
		goto eJ
	}
	lc = la
eK:
	uk = m.G1
	if uk == 0 {
		goto eL
	}
	gj = lb
eM:
	um = m.G1
	ld = 0
	if base.B2i32(um == ld)|base.B2i32(lc == ld) != 0 {
		goto eN
	}
eO:
	up = m.G1
	if up == 0 {
		goto eP
	}
eQ:
	uA = m.G1
	if uA == 1 {
		g = f8
		h = f9
		i = ga
		j = gb
		k = gc
		l = ge
		n = gf
		o = gg
		p = gh
		q = gi
		r = 24
		goto a
	}
	goto b5
eH:
	t7 = m.G2
	t8 = m.G2
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)))
	*(*int32)(unsafe.Add(a, uint32(t7))) = t9 - 4
	ua = m.G2
	ub = *(*int32)(unsafe.Add(a, uint32(ua)))
	uc = *(*int32)(unsafe.Add(a, uint32(ub)))
	lb = uc
	goto eI
eR:
	uq = m.G2
	ur = *(*int32)(unsafe.Add(a, uint32(uq)))
	*(*int32)(unsafe.Add(a, uint32(ur))) = 0
	us = m.G2
	ut = m.G2
	uu = *(*int32)(unsafe.Add(a, uint32(ut)))
	le = 4
	*(*int32)(unsafe.Add(a, uint32(us))) = uu + le
	uv = m.G2
	uw = *(*int32)(unsafe.Add(a, uint32(uv)))
	*(*int32)(unsafe.Add(a, uint32(uw))) = gj
	ux = m.G2
	uy = m.G2
	uz = *(*int32)(unsafe.Add(a, uint32(uy)))
	*(*int32)(unsafe.Add(a, uint32(ux))) = uz + le
	goto eQ
eJ:
	ue = m.G2
	uf = m.G2
	ug = *(*int32)(unsafe.Add(a, uint32(uf)))
	*(*int32)(unsafe.Add(a, uint32(ue))) = ug - 4
	uh = m.G2
	ui = *(*int32)(unsafe.Add(a, uint32(uh)))
	uj = *(*int32)(unsafe.Add(a, uint32(ui)))
	lc = uj
	goto eK
eL:
	ul = m.G0
	bt = ul - 16
	m.G0 = bt
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = 971
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = 16903231
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = 16908559
	*(*int32)(unsafe.Add(a, uint32(bt))) = 16950698
	gj = bt
	goto eM
eN:
	m.StepsLeft = b - 1
	un = Fn9803(m, 18692832, 17010756, gj)
	a = m.M
	b = m.StepsLeft
	uo = m.G1
	if uo == 1 {
		goto eR
	}
	goto eO
eP:
	base.Wasm_trap_unreachable()
	for {
	}
b6:
	base.Wasm_trap_unreachable()
	for {
	}
b7:
	lf = int32(*(*uint16)(unsafe.Add(a, uint32(I+2))))
	lg = base.B2i32(lf&272 != 256)
	if lf&272 != 256 {
		aK = P
		aL = I
		gP = lg
		gQ = S
		gR = T
		dW = U
		gS = V
		a8 = Q
		gT = W
		dX = X
		dY = Y
		goto l
	}
	gk = lg
	goto b8
b9:
	aw = 0
	uE = m.G1
	if uE == 2 {
		goto eS
	}
	R = I
	lh = aw
	b9 = aw
	gl = aw
	ab = P
	li = aw
	lj = aw
	aF = aw
	bu = aw
	aG = aw
eT:
	uT = m.G1
	if uT == 2 {
		goto eU
	}
	ca = aw
eV:
	u0 = m.G1
	if u0 == 0 {
		goto eW
	}
	dt = lh
	aH = li
	ax = lj
eX:
	u4 = m.G1
	if u4 == 0 {
		goto eY
	}
	du = dt
	aI = gl
eZ:
	u5 = m.G1
	if u5 == 0 {
		goto e0
	}
	dz = du
	gm = b9
	dA = aI
	dB = aF
	gn = bu
	dC = aG
e1:
	ve = m.G1
	lo = 0
	if base.B2i32(ve == lo)|base.B2i32(ca == lo) != 0 {
		goto e2
	}
e3:
	bv = dz
	a2 = gm
	a3 = dA
	a4 = dB
	a5 = gn
	a6 = dC
f:
	vg = m.G1
	if vg != 0 {
		goto e4
	}
	dD = base.B2i32(aH == 0)
e5:
	vh = m.G1
	if vh == 0 {
		goto e6
	}
	dE = dD
	dF = a3
	dG = a4
	dH = a6
e7:
	vk = m.G1
	if base.B2i32(vk == 0)|base.B2i32(ca == 1) != 0 {
		goto e8
	}
e9:
	lq = dE
	lr = dF
	ls = dG
	lt = dH
fa:
	vm = m.G1
	if vm == 0 {
		goto fb
	}
	lv = lq
	lw = aH
fc:
	lx = lv
	gp = a2
	gq = lr
	bw = lw
	gr = ls
	gs = a5
	gt = lt
fd:
	vo = m.G1
	if vo != 0 {
		goto fe
	}
	dI = base.B2i32(bw == 0)
ff:
	vp = m.G1
	if vp == 0 {
		goto fg
	}
	gu = dI
fh:
	vq = m.G1
	if base.B2i32(vq == 0)|base.B2i32(ca == 2) != 0 {
		goto fi
	}
fj:
	vW = m.G1
	if vW == 0 {
		goto fk
	}
	gw = gu
x:
	vX = m.G1
	if vX == 0 {
		goto fl
	}
	dJ = R
	gy = gw
	gz = gp
	gA = gq
	gB = ab
	gC = gr
	gD = gs
	gE = gt
fm:
	v3 = m.G1
	if base.B2i32(v3 == 0)|base.B2i32(ca == 3) != 0 {
		goto fn
	}
	lS = dJ
fo:
	wI = m.G1
	if wI == 0 {
		goto fp
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	wS = m.G1
	if wS == 1 {
		g = P
		h = I
		i = gk
		j = S
		k = T
		l = V
		n = Q
		o = W
		p = X
		q = Y
		r = 25
		goto a
	}
	gO = lT
	goto ca
eS:
	uF = m.G2
	uG = m.G2
	uH = *(*int32)(unsafe.Add(a, uint32(uG)))
	*(*int32)(unsafe.Add(a, uint32(uF))) = uH - 40
	uI = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(uI)))
	uJ = *(*int32)(unsafe.Add(a, uint32(am)))
	uK = *(*int32)(unsafe.Add(a, uint32(am)+4))
	uL = *(*int32)(unsafe.Add(a, uint32(am)+8))
	uM = *(*int32)(unsafe.Add(a, uint32(am)+12))
	uN = *(*int32)(unsafe.Add(a, uint32(am)+16))
	uO = *(*int32)(unsafe.Add(a, uint32(am)+20))
	uP = *(*int32)(unsafe.Add(a, uint32(am)+24))
	uQ = *(*int32)(unsafe.Add(a, uint32(am)+28))
	uR = *(*int32)(unsafe.Add(a, uint32(am)+32))
	uS = *(*int32)(unsafe.Add(a, uint32(am)+36))
	R = uK
	lh = uL
	b9 = uS
	gl = uM
	ab = uJ
	li = uN
	lj = uO
	aF = uP
	bu = uQ
	aG = uR
	goto eT
h:
	wJ = m.G2
	wK = *(*int32)(unsafe.Add(a, uint32(wJ)))
	*(*int32)(unsafe.Add(a, uint32(wK))) = dV
	wL = m.G2
	wM = m.G2
	wN = *(*int32)(unsafe.Add(a, uint32(wM)))
	*(*int32)(unsafe.Add(a, uint32(wL))) = wN + 4
	wO = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(wO)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = dQ
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = dM
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = dN
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = dP
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = dR
	*(*int32)(unsafe.Add(a, uint32(ap)+20)) = ax
	*(*int32)(unsafe.Add(a, uint32(ap)+24)) = dS
	*(*int32)(unsafe.Add(a, uint32(ap)+28)) = dT
	*(*int32)(unsafe.Add(a, uint32(ap)+32)) = dU
	*(*int32)(unsafe.Add(a, uint32(ap)+36)) = dO
	wP = m.G2
	wQ = m.G2
	wR = *(*int32)(unsafe.Add(a, uint32(wQ)))
	*(*int32)(unsafe.Add(a, uint32(wP))) = wR + 40
	lT = 0
	goto y
eU:
	uU = m.G2
	uV = m.G2
	uW = *(*int32)(unsafe.Add(a, uint32(uV)))
	*(*int32)(unsafe.Add(a, uint32(uU))) = uW - 4
	uX = m.G2
	uY = *(*int32)(unsafe.Add(a, uint32(uX)))
	uZ = *(*int32)(unsafe.Add(a, uint32(uY)))
	ca = uZ
	goto eV
eW:
	u1 = m.G0
	lk = u1 - 32
	m.G0 = lk
	u2 = *(*int32)(unsafe.Add(a, uint32(R+68)))
	u3 = *(*int32)(unsafe.Add(a, uint32(ab+472)))
	dt = base.B2i32(uint32(u3) < 2)
	aH = u2
	ax = lk
	goto eX
eY:
	if dt != 0 {
		lx = dt
		gp = b9
		gq = gl
		bw = aH
		gr = aF
		gs = bu
		gt = aG
		goto fd
	}
	ll = *(*int32)(unsafe.Add(a, uint32(R+48)))
	du = base.B2i32(ll == 0)
	aI = ll
	goto eZ
e0:
	if du != 0 {
		bv = du
		a2 = b9
		a3 = aI
		a4 = aF
		a5 = bu
		a6 = aG
		goto f
	}
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(aI+2))))
	u6 = base.B2i32(lm&8 == 0)
	if lm&8 == 0 {
		bv = u6
		a2 = b9
		a3 = aI
		a4 = aF
		a5 = bu
		a6 = aG
		goto f
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aI+16)))
	u7 = base.B2i32(dv == 0)
	if dv == 0 {
		bv = u7
		a2 = dv
		a3 = aI
		a4 = aF
		a5 = bu
		a6 = aG
		goto f
	}
	u8 = *(*int32)(unsafe.Add(a, uint32(aI+20)))
	dw = dv
	dx = u8
fq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(dx)))
	u9 = base.B2i32(aJ == 0)
	if aJ == 0 {
		bv = u9
		a2 = dw
		a3 = dx
		a4 = aF
		a5 = aJ
		a6 = aG
		goto f
	}
	va = int32(*(*uint16)(unsafe.Add(a, uint32(aJ))))
	if va == 91 {
		vc = *(*int32)(unsafe.Add(a, uint32(aJ+8)))
		vd = *(*int32)(unsafe.Add(a, uint32(aJ+12)))
		dz = vd
		gm = dw
		dA = vc
		dB = ab + 276
		gn = aJ
		dC = ab + 4
		goto e1
	}
	ln = dx + 4
	dy = dw - 1
	vb = base.B2i32(dy == 0)
	if dy == 0 {
		bv = vb
		a2 = dy
		a3 = ln
		a4 = aF
		a5 = aJ
		a6 = aG
		goto f
	}
	dw = dy
	dx = ln
	goto fq
e2:
	m.StepsLeft = b - 1
	Fn9221(m, dC, dB, dA, dz, 286)
	a = m.M
	b = m.StepsLeft
	vf = m.G1
	if vf == 1 {
		dM = R
		dN = dz
		dO = gm
		dP = dA
		dQ = ab
		dR = aH
		dS = dB
		dT = gn
		dU = dC
		dV = 0
		goto h
	}
	goto e3
e4:
	dD = bv
	goto e5
e6:
	if dD != 0 {
		lq = dD
		lr = a3
		ls = a4
		lt = a6
		goto fa
	}
	vi = *(*int32)(unsafe.Add(a, uint32(aH+8)))
	vj = *(*int32)(unsafe.Add(a, uint32(aH+12)))
	dE = vj
	dF = vi
	dG = ab + 276
	dH = ab + 4
	goto e7
e8:
	m.StepsLeft = b - 1
	Fn9221(m, dH, dG, dF, dE, 285)
	a = m.M
	b = m.StepsLeft
	lp = 1
	vl = m.G1
	if vl == lp {
		dM = R
		dN = dE
		dO = a2
		dP = dF
		dQ = ab
		dR = aH
		dS = dG
		dT = a5
		dU = dH
		dV = lp
		goto h
	}
	goto e9
fb:
	lu = R + 68
	vn = *(*int32)(unsafe.Add(a, uint32(lu)))
	lv = lu
	lw = vn
	goto fc
fe:
	dI = lx
	goto ff
fg:
	if dI != 0 {
		gw = dI
		goto x
	}
	ly = int32(*(*uint16)(unsafe.Add(a, uint32(bw))))
	lz = base.B2i32(ly == 12)
	if ly == 12 {
		gw = lz
		goto x
	}
	gu = lz
	goto fh
fi:
	lA = 0
	vr = m.G1
	if vr == 2 {
		goto fr
	}
	lB = lA
fs:
	vy = m.G1
	if vy == 2 {
		goto ft
	}
	lC = lA
fu:
	vF = m.G1
	if vF == 0 {
		goto fv
	}
	gv = lB
fw:
	vH = m.G1
	lD = 0
	if base.B2i32(vH == lD)|base.B2i32(lC == lD) != 0 {
		goto fx
	}
fy:
	vK = m.G1
	if vK == 0 {
		goto fz
	}
fA:
	vV = m.G1
	if vV == 1 {
		dM = R
		dN = gu
		dO = gp
		dP = gq
		dQ = ab
		dR = bw
		dS = gr
		dT = gs
		dU = gt
		dV = 2
		goto h
	}
	goto fj
fr:
	vs = m.G2
	vt = m.G2
	vu = *(*int32)(unsafe.Add(a, uint32(vt)))
	*(*int32)(unsafe.Add(a, uint32(vs))) = vu - 4
	vv = m.G2
	vw = *(*int32)(unsafe.Add(a, uint32(vv)))
	vx = *(*int32)(unsafe.Add(a, uint32(vw)))
	lB = vx
	goto fs
fB:
	vL = m.G2
	vM = *(*int32)(unsafe.Add(a, uint32(vL)))
	*(*int32)(unsafe.Add(a, uint32(vM))) = 0
	vN = m.G2
	vO = m.G2
	vP = *(*int32)(unsafe.Add(a, uint32(vO)))
	lE = 4
	*(*int32)(unsafe.Add(a, uint32(vN))) = vP + lE
	vQ = m.G2
	vR = *(*int32)(unsafe.Add(a, uint32(vQ)))
	*(*int32)(unsafe.Add(a, uint32(vR))) = gv
	vS = m.G2
	vT = m.G2
	vU = *(*int32)(unsafe.Add(a, uint32(vT)))
	*(*int32)(unsafe.Add(a, uint32(vS))) = vU + lE
	goto fA
ft:
	vz = m.G2
	vA = m.G2
	vB = *(*int32)(unsafe.Add(a, uint32(vA)))
	*(*int32)(unsafe.Add(a, uint32(vz))) = vB - 4
	vC = m.G2
	vD = *(*int32)(unsafe.Add(a, uint32(vC)))
	vE = *(*int32)(unsafe.Add(a, uint32(vD)))
	lC = vE
	goto fu
fv:
	vG = m.G0
	bx = vG - 16
	m.G0 = bx
	*(*int32)(unsafe.Add(a, uint32(bx)+12)) = 3559
	*(*int32)(unsafe.Add(a, uint32(bx)+8)) = 16869186
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = 16908559
	*(*int32)(unsafe.Add(a, uint32(bx))) = 16971612
	gv = bx
	goto fw
fx:
	m.StepsLeft = b - 1
	vI = Fn9803(m, 18692832, 17010756, gv)
	a = m.M
	b = m.StepsLeft
	vJ = m.G1
	if vJ == 1 {
		goto fB
	}
	goto fy
fz:
	base.Wasm_trap_unreachable()
	for {
	}
fk:
	base.Wasm_trap_unreachable()
	for {
	}
fl:
	lF = ab + 28
	vY = *(*int32)(unsafe.Add(a, uint32(lF)))
	lG = vY + 1
	*(*int32)(unsafe.Add(a, uint32(lF))) = lG
	vZ = *(*int32)(unsafe.Add(a, uint32(R+48)))
	gx = 16
	v0 = *(*int32)(unsafe.Add(a, uint32(R+gx)))
	v1 = int32(*(*uint16)(unsafe.Add(a, uint32(R+2))))
	v2 = *(*int32)(unsafe.Add(a, uint32(ab)))
	lH = 8
	x1 = *(*int64)(unsafe.Add(a, uint32(R+lH)))
	*(*int64)(unsafe.Add(a, uint32(ax)+24)) = x1
	x2 = *(*int64)(unsafe.Add(a, uint32(R+40)))
	*(*int64)(unsafe.Add(a, uint32(ax)+16)) = x2
	x3 = *(*int64)(unsafe.Add(a, uint32(R+52)))
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = x3
	dJ = ax + lH
	gy = ax + gx
	gz = v0
	gA = lG
	gB = v2
	gC = ax + 24
	gD = vZ
	gE = v1 | gx
	goto fm
fn:
	lI = 0
	v4 = m.G1
	if v4 == 2 {
		goto fC
	}
	dK = gB
	lJ = lI
	gF = bw
	gG = gA
	gH = gE
	gI = gC
	gJ = gz
	gK = gy
	gL = gD
	gM = dJ
fD:
	wj = m.G1
	if wj == 2 {
		goto fE
	}
	lK = ae
fF:
	wq = m.G1
	if wq == 0 {
		goto fG
	}
	a7 = lJ
	lM = lI
fH:
	wr = m.G1
	if wr == 0 {
		goto fI
	}
fJ:
	wt = m.G1
	lP = 0
	if base.B2i32(wt == lP)|base.B2i32(lK == lP) != 0 {
		goto fK
	}
	lQ = a7
fL:
	af = lQ
fM:
	ww = m.G1
	if ww == 0 {
		goto fN
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	wH = m.G1
	if wH == 1 {
		dM = dJ
		dN = gy
		dO = gz
		dP = gA
		dQ = gB
		dR = bw
		dS = gC
		dT = gD
		dU = gE
		dV = 3
		goto h
	}
	lS = lR
	goto fo
fC:
	v5 = m.G2
	v6 = m.G2
	v7 = *(*int32)(unsafe.Add(a, uint32(v6)))
	*(*int32)(unsafe.Add(a, uint32(v5))) = v7 - 40
	v8 = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(v8)))
	v9 = *(*int32)(unsafe.Add(a, uint32(an)))
	wa = *(*int32)(unsafe.Add(a, uint32(an)+8))
	wb = *(*int32)(unsafe.Add(a, uint32(an)+12))
	wc = *(*int32)(unsafe.Add(a, uint32(an)+16))
	wd = *(*int32)(unsafe.Add(a, uint32(an)+20))
	we = *(*int32)(unsafe.Add(a, uint32(an)+24))
	wf = *(*int32)(unsafe.Add(a, uint32(an)+28))
	wg = *(*int32)(unsafe.Add(a, uint32(an)+32))
	wh = *(*int32)(unsafe.Add(a, uint32(an)+36))
	wi = *(*int32)(unsafe.Add(a, uint32(an)+4))
	dK = v9
	lJ = wh
	gF = wg
	gG = wi
	gH = wa
	gI = wb
	gJ = wc
	gK = wd
	gL = we
	gM = wf
	goto fD
fO:
	wy = m.G2
	wz = *(*int32)(unsafe.Add(a, uint32(wy)))
	*(*int32)(unsafe.Add(a, uint32(wz))) = 0
	wA = m.G2
	wB = m.G2
	wC = *(*int32)(unsafe.Add(a, uint32(wB)))
	*(*int32)(unsafe.Add(a, uint32(wA))) = wC + 4
	wD = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(wD)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = dK
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = gG
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = gH
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = gI
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = gJ
	*(*int32)(unsafe.Add(a, uint32(ao)+20)) = gK
	*(*int32)(unsafe.Add(a, uint32(ao)+24)) = gL
	*(*int32)(unsafe.Add(a, uint32(ao)+28)) = gM
	*(*int32)(unsafe.Add(a, uint32(ao)+32)) = gF
	*(*int32)(unsafe.Add(a, uint32(ao)+36)) = a7
	wE = m.G2
	wF = m.G2
	wG = *(*int32)(unsafe.Add(a, uint32(wF)))
	*(*int32)(unsafe.Add(a, uint32(wE))) = wG + 40
	lR = 0
	goto z
fE:
	wk = m.G2
	wl = m.G2
	wm = *(*int32)(unsafe.Add(a, uint32(wl)))
	*(*int32)(unsafe.Add(a, uint32(wk))) = wm - 4
	wn = m.G2
	wo = *(*int32)(unsafe.Add(a, uint32(wn)))
	wp = *(*int32)(unsafe.Add(a, uint32(wo)))
	lK = wp
	goto fF
fG:
	lL = *(*int32)(unsafe.Add(a, uint32(dK)))
	a7 = lL
	lM = base.B2i32(lL == 0)
	goto fH
fI:
	if lM != 0 {
		goto A
	}
	ws = *(*int32)(unsafe.Add(a, uint32(a7+4)))
	gN = *(*int32)(unsafe.Add(a, uint32(a7+8)))
	lN = ws - gN
	lO = a7 + gN
	dL = (-12 - lO) & 3
	if uint32(lN) < uint32(dL) {
		goto A
	}
	if !(uint32(lN-dL) < 44) {
		*(*int32)(unsafe.Add(a, uint32(a7+8))) = dL + gN + 44
		af = dL + (lO + 12)
		goto fM
	}
A:
	goto fJ
fK:
	m.StepsLeft = b - 1
	wu = Fn9176(m, dK, 44, 4)
	a = m.M
	b = m.StepsLeft
	wv = m.G1
	if wv == 1 {
		goto fO
	}
	lQ = wu
	goto fL
fN:
	*(*int32)(unsafe.Add(a, uint32(af)+40)) = gF
	*(*int32)(unsafe.Add(a, uint32(af)+28)) = gL
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = gJ
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = gG
	*(*uint16)(unsafe.Add(a, uint32(af)+2)) = uint16(gH)
	wx = 76
	*(*uint16)(unsafe.Add(a, uint32(af))) = uint16(wx)
	x4 = *(*int64)(unsafe.Add(a, uint32(gM)))
	*(*int64)(unsafe.Add(a, uint32(af)+32)) = x4
	x5 = *(*int64)(unsafe.Add(a, uint32(gK)))
	*(*int64)(unsafe.Add(a, uint32(af)+20)) = x5
	x6 = *(*int64)(unsafe.Add(a, uint32(gI)))
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = x6
	lR = af
	goto z
fp:
	m.G0 = ax + 32
	lT = lS
	goto y
cb:
	lU = aL + 8
	wV = *(*int32)(unsafe.Add(a, uint32(lU)))
	wW = *(*int32)(unsafe.Add(a, uint32(aL+12)))
	dZ = aK + 4
	d0 = aK + 276
	d1 = lU
	d2 = wV
	d3 = wW
	goto cc
cd:
	m.StepsLeft = b - 1
	Fn9221(m, dZ, d0, d2, d3, 299)
	a = m.M
	b = m.StepsLeft
	wY = m.G1
	if wY == 1 {
		g = aK
		h = aL
		i = dZ
		j = d0
		k = d1
		l = d2
		n = a8
		o = d3
		p = dX
		q = dY
		r = 26
		goto a
	}
	goto ce
cf:
	lV = aK + 28
	w0 = *(*int32)(unsafe.Add(a, uint32(lV)))
	lW = w0 + 1
	*(*int32)(unsafe.Add(a, uint32(lV))) = lW
	w1 = *(*int32)(unsafe.Add(a, uint32(aK)))
	x7 = *(*int64)(unsafe.Add(a, uint32(d1)))
	*(*int64)(unsafe.Add(a, uint32(a8)+8)) = x7
	gU = w1
	gV = a8 + 8
	gW = lW
	goto cg
ch:
	d4 = 0
	w3 = m.G1
	if w3 == 2 {
		goto fP
	}
	d5 = gU
	gX = gW
	gY = gV
	gZ = aL
	lX = d4
	g0 = d4
fQ:
	xe = m.G1
	if xe == 2 {
		goto fR
	}
	lY = d4
fS:
	xl = m.G1
	if xl == 0 {
		goto fT
	}
	a9 = lX
	l4 = d4
fU:
	xm = m.G1
	if xm == 0 {
		goto fV
	}
fW:
	xo = m.G1
	l7 = 0
	if base.B2i32(xo == l7)|base.B2i32(lY == l7) != 0 {
		goto fX
	}
	l8 = a9
fY:
	ba = l8
fZ:
	xr = m.G1
	if xr == 0 {
		goto f0
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	xC = m.G1
	if xC == 1 {
		g = gU
		h = aL
		i = gV
		j = gW
		k = d1
		l = d2
		n = a8
		o = d3
		p = dX
		q = dY
		r = 27
		goto a
	}
	ma = l9
	goto ci
fP:
	w4 = m.G2
	w5 = m.G2
	w6 = *(*int32)(unsafe.Add(a, uint32(w5)))
	*(*int32)(unsafe.Add(a, uint32(w4))) = w6 - 24
	w7 = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(w7)))
	w8 = *(*int32)(unsafe.Add(a, uint32(by)))
	w9 = *(*int32)(unsafe.Add(a, uint32(by)+8))
	xa = *(*int32)(unsafe.Add(a, uint32(by)+12))
	xb = *(*int32)(unsafe.Add(a, uint32(by)+16))
	xc = *(*int32)(unsafe.Add(a, uint32(by)+20))
	xd = *(*int32)(unsafe.Add(a, uint32(by)+4))
	d5 = w8
	gX = xd
	gY = xa
	gZ = xb
	lX = xc
	g0 = w9
	goto fQ
f1:
	xt = m.G2
	xu = *(*int32)(unsafe.Add(a, uint32(xt)))
	*(*int32)(unsafe.Add(a, uint32(xu))) = 0
	xv = m.G2
	xw = m.G2
	xx = *(*int32)(unsafe.Add(a, uint32(xw)))
	*(*int32)(unsafe.Add(a, uint32(xv))) = xx + 4
	xy = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(xy)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = d5
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = gX
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = g0
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = gY
	*(*int32)(unsafe.Add(a, uint32(bz)+16)) = gZ
	*(*int32)(unsafe.Add(a, uint32(bz)+20)) = a9
	xz = m.G2
	xA = m.G2
	xB = *(*int32)(unsafe.Add(a, uint32(xA)))
	*(*int32)(unsafe.Add(a, uint32(xz))) = xB + 24
	l9 = 0
	goto B
fR:
	xf = m.G2
	xg = m.G2
	xh = *(*int32)(unsafe.Add(a, uint32(xg)))
	*(*int32)(unsafe.Add(a, uint32(xf))) = xh - 4
	xi = m.G2
	xj = *(*int32)(unsafe.Add(a, uint32(xi)))
	xk = *(*int32)(unsafe.Add(a, uint32(xj)))
	lY = xk
	goto fS
fT:
	lZ = *(*int32)(unsafe.Add(a, uint32(d5)))
	a9 = lZ
	l4 = base.B2i32(lZ == 0)
	goto fU
fV:
	if l4 != 0 {
		goto C
	}
	xn = *(*int32)(unsafe.Add(a, uint32(a9+4)))
	g1 = *(*int32)(unsafe.Add(a, uint32(a9+8)))
	l5 = xn - g1
	l6 = a9 + g1
	d6 = (-12 - l6) & 3
	if uint32(l5) < uint32(d6) {
		goto C
	}
	if !(uint32(l5-d6) < 20) {
		*(*int32)(unsafe.Add(a, uint32(a9+8))) = d6 + g1 + 20
		ba = d6 + (l6 + 12)
		goto fZ
	}
C:
	goto fW
fX:
	m.StepsLeft = b - 1
	xp = Fn9176(m, d5, 20, 4)
	a = m.M
	b = m.StepsLeft
	xq = m.G1
	if xq == 1 {
		goto f1
	}
	l8 = xp
	goto fY
f0:
	*(*int32)(unsafe.Add(a, uint32(ba)+16)) = gZ
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = gX
	*(*uint16)(unsafe.Add(a, uint32(ba)+2)) = uint16(g0)
	xs = 51
	*(*uint16)(unsafe.Add(a, uint32(ba))) = uint16(xs)
	x8 = *(*int64)(unsafe.Add(a, uint32(gY)))
	*(*int64)(unsafe.Add(a, uint32(ba)+8)) = x8
	l9 = ba
	goto B
cj:
	m.G0 = A + 48
	m.StepsLeft = b
	return z
}
func Fn9539(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aE, sC, sD, sE, sF, sG, aA, sH, sI, sJ, sK, sL, sM, sN, sO, sP int32
	var sQ, sR, sS, sT, sU, sV, sW, sX, sY, sZ, s0, s1, s2, s3, s4, s5 int32
	var s6, gs, kf, kg, gt, dR, om, on, oo, gu, op, oq, or, gv, gw, gx int32
	var gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, s7, s8, s9, ta, tb int32
	var tc, td, gJ, te, tf, os, kh, ki, b7, tg, ot, kj, kk, ou, ov, ow int32
	var dS, kl, eH, gK, km, th, ti, tj, tk, gL, gM, gN, tl, ox, oy, tm int32
	var tn, to, tp, tq, gO, tr, ts, tt, tu, eI, kn, ko, oz, tv, tw, tx int32
	var ty, tz, tA, tB, oA, tC, oB, tD, tE, kp, kq, tF, oC, tG, tH, tI int32
	var tJ, tK, tL, tM, gP, tN, tO, tP, tQ, tR, bm, gQ, kr, tS, oD, oE int32
	var gR, ks, eJ, tT, oF, tU, kt, oG, oH, oI, oJ, oK, oL, oM, oN, oO int32
	var oP, oQ, oR, oS, oT, oU, oV, oW, bz, bG, O, P, ku, kv, dT, kw int32
	var aG, J, c, Q, d, g, I, h, K, R, S, T, U, L, V, W int32
	var X, N, Y, tV, gS, eK, dU, kx, tW, oX, ky, gT, gU, cw, eL, oY int32
	var tX, a2, b8, b9, aS, tY, gV, tZ, kz, t0, t1, gW, gX, gY, t2, oZ int32
	var t3, t4, cx, dm, dn, t5, t6, gZ, t7, g0, t8, t9, ua, eM, ub, eN int32
	var o0, o1, uc, ud, g1, g2, g3, kA, ue, uf, ug, eO, g4, g5, dV, uh int32
	var eP, o2, kB, ui, uj, g6, g7, kC, g8, uk, ul, um, o3, o4, o5, o6 int32
	var o7, un, uo, o8, aH, aT, a6, o9, pa, up, pb, uq, dW, bn, ur, g9 int32
	var us, cy, pc, ut, uu, bb, uv, pd, ca, ha, pe, pf, pg, eQ, eR, uw int32
	var cz, ph, hb, ux, uy, hc, pi, uz, pj, bc, bd, bo, be, uA, pk, pl int32
	var pm, pn, hd, aN, he, a7, hf, uB, hg, uC, uD, uE, hh, uF, po, uG int32
	var pp, kD, pq, kE, uH, hi, bp, uI, uJ, uK, hj, uL, pr, kF, kG, uM int32
	var cA, hk, uN, uO, uP, hl, uQ, hm, uR, uS, uT, hn, uU, ps, bq, kH int32
	var uV, ho, uW, uX, uY, hp, uZ, hq, u0, u1, u2, eS, u3, do, u4, pt int32
	var u5, eT, pu, dp, pv, hr, kI, kJ, u6, hs, u7, kK, u8, u9, ht, hu int32
	var hv, va, vb, vc, cB, dX, cb, vd, pw, px, hw, dY, dq, ve, vf, vg int32
	var vh, eU, vi, hx, vj, bA, vk, vl, vm, vn, vo, br, vp, vq, vr, vs int32
	var vt, vu, vv, vw, vx, vy, vz, vA, py, pz, pA, pB, eV, pC, pD, kL int32
	var pE, pF, pG, pH, vB, vC, vD, vE, vF, vG, vH, dr, vI, hy, dZ, vJ int32
	var hz, kM, vK, kN, vL, kO, kP, pI, pJ, pK, hA, pL, hB, a4, hC, hD int32
	var a5, ds, hE, hF, bs, eW, hG, vM, kQ, vN, kR, pM, pN, eX, kS, kT int32
	var vO, eY, dt, d0, vP, pO, d1, pP, hH, pQ, cc, eZ, vQ, pR, pS, pT int32
	var pU, vR, kU, kV, hI, kW, kX, kY, vS, pV, vT, pW, vU, cC, pX, hJ int32
	var cD, bf, cE, vV, hK, vW, pY, pZ, vX, kZ, hL, vY, p0, vZ, p1, v0 int32
	var p2, du, v1, v2, d2, p3, v3, v4, v5, v6, k0, p4, v7, k1, hM, v8 int32
	var v9, p5, wa, k2, k3, hN, k4, k5, k6, wb, hO, wc, p6, p7, p8, k7 int32
	var wd, we, hP, k8, hQ, hR, wf, wg, p9, wh, k9, qa, qb, la, wi, qc int32
	var hS, hT, hU, hV, hW, hX, e0, hY, hZ, wj, wk, wl, qd, qe, qf, h0 int32
	var cd, h1, h2, h3, h4, h5, wm, lb, h6, wn, h7, lc, wo, ld, wp, d3 int32
	var d4, d5, d6, d7, d8, d9, ea, eb, ec, wq, wr, ws, wt, wu, wv, bt int32
	var ww, wx, wy, ed, wz, h8, wA, e1, e2, e3, e4, e5, bH, e6, dv, e7 int32
	var e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, wB, qg, qh int32
	var qi, qj, le, fl, lf, fm, qk, ql, h9, qm, qn, wC, ee, ef, wD, lg int32
	var wE, wF, ia, ib, ic, wG, wH, wI, fn, id, qo, wJ, qp, ie, wK, lh int32
	var wL, wM, wN, wO, wP, ig, wQ, wR, wS, wT, ih, ii, qq, cF, wU, wV int32
	var wW, wX, wY, wZ, w0, fo, w1, ij, w2, qr, qs, w3, ik, li, w4, qt int32
	var w5, qu, w6, il, qv, w7, im, w8, in, w9, qw, xa, xb, eg, xc, qx int32
	var xd, fp, io, xe, xf, ip, xg, xh, qy, xi, iq, xj, lj, xk, xl, xm int32
	var xn, ir, is, it, iu, xo, xp, xq, xr, xs, xt, iv, xu, xv, xw, fq int32
	var xx, iw, xy, qz, qA, qB, qC, qD, qE, qF, qG, qH, qI, lk, qJ, qK int32
	var qL, qM, qN, qO, qP, qQ, qR, qS, qT, qU, qV, qW, qX, qY, xz, xA int32
	var qZ, ce, cG, cH, cI, q0, q1, ix, q2, q3, cJ, bg, cK, cL, cM, cf int32
	var cN, cg, bI, cO, ch, ci, cP, cQ, cR, cS, cT, cU, xB, xC, bh, q4 int32
	var xD, bi, fr, q5, q6, ll, xE, q7, iy, q8, q9, ra, fs, lm, rb, rc int32
	var ln, lo, ft, iz, iA, fu, iB, xF, xG, xH, iC, iD, iE, iF, iG, iH int32
	var iI, iJ, iK, iL, iM, iN, iO, iP, iQ, fv, iR, iS, iT, iU, iV, iW int32
	var iX, iY, iZ, i0, fw, xI, xJ, xK, fx, fy, fz, dw, eh, rd, cj, ck int32
	var cl, dx, a8, dy, cm, bJ, bK, cn, co, cp, dz, cV, cW, dA, cX, dB int32
	var dC, dD, dE, xL, i1, xM, re, i2, fA, xN, xO, xP, i3, xQ, rf, rg int32
	var dF, ei, rh, ej, fB, ri, xR, fC, xS, fD, lp, xT, fE, rj, lq, xU int32
	var xV, i4, i5, lr, i6, xW, xX, xY, fF, fG, fH, fI, xZ, rk, rl, ls int32
	var rm, rn, x0, ro, ek, fJ, lt, el, lu, lv, x1, x2, x3, rp, x4, x5 int32
	var rq, lw, bB, fK, bu, i7, x6, x7, i8, rr, x8, fL, fM, rs, dG, x9 int32
	var ya, yb, lx, ly, lz, i9, lA, lB, lC, yc, yd, fN, em, en, eo, ye int32
	var lD, lE, lF, lG, lH, lI, ja, lJ, lK, lL, jb, lM, lN, lO, lP, lQ int32
	var lR, lS, lT, lU, lV, lW, lX, lY, lZ, l5, l6, yf, ep, fO, cY, cZ int32
	var jc, rt, fP, c0, c1, c2, bC, c3, cq, bv, c4, bL, c5, c6, c7, c8 int32
	var c9, da, db, dc, dd, de, df, yg, cr, yh, yi, yj, jd, yk, fQ, ru int32
	var rv, yl, ym, je, jf, l7, jg, yn, yo, yp, fR, jh, ji, l8, yq, fS int32
	var rw, l9, yr, ys, jj, jk, ma, jl, yt, yu, yv, dH, dI, aO, aI, bM int32
	var mb, dg, mc, dJ, dh, aD, aU, aC, aF, aJ, aK, aP, aV, bw, aW, aX int32
	var aY, aZ, aQ, aR, a0, a1, yw, rx, eq, jm, yx, ry, yy, rz, rA, jn int32
	var md, yz, rB, cs, di, bN, er, bO, rC, rD, rE, yA, rF, es, jo, bP int32
	var yB, yC, rG, me, rH, et, yD, bQ, fT, jp, mf, yE, yF, yG, dj, yH int32
	var fU, rI, rJ, yI, yJ, jq, jr, js, mg, yK, yL, yM, dK, eu, mh, dL int32
	var yN, rK, yO, jt, rL, mi, yP, yQ, ju, jv, jw, mj, yR, yS, yT, bx int32
	var fV, rM, dM, ct, fW, jx, yU, rN, ev, ew, yV, yW, yX, yY, ex, yZ int32
	var y0, y1, y2, y3, mk, y4, y5, y6, rO, rP, rQ, y7, y8, y9, za, zb int32
	var zc, zd, rR, ze, zf, rS, zg, zh, rT, zi, zj, rU, rV, ml, dk, jy int32
	var ey, ez, rW, zk, zl, rX, rY, rZ, zm, r0, zn, r1, zo, zp, zq, zr int32
	var zs, zt, zu, zv, mm, zw, zx, zy, zz, zA, jz, jA, jB, fX, jC, jD int32
	var jE, eA, zB, r2, mn, r3, r4, jF, jG, jH, eB, jI, mo, jJ, jK, zC int32
	var r5, r6, mp, mq, jL, mr, ms, mt, mu, r7, zD, jM, jN, jO, jP, jQ int32
	var jR, jS, mv, zE, bR, cu, r8, mw, mx, r9, sa, sb, zF, eC, dl, jT int32
	var dN, cv, a9, dO, zG, sc, sd, se, jU, jV, sf, sg, my, jW, fY, jX int32
	var jY, jZ, fZ, j0, zH, sh, zI, zJ, j1, zK, f0, eD, f1, dP, eE, si int32
	var f2, f3, f4, f5, eF, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg int32
	var gh, gi, gj, gk, gl, zL, mz, sj, mA, mB, mC, mD, mE, mF, mG, mH int32
	var mI, j2, mJ, mK, mL, mM, mN, mO, mP, mQ, mR, mS, mT, mU, mV, mW int32
	var mX, mY, mZ, zM, m0, m1, m2, m3, m4, m5, m6, m7, m8, m9, na, nb int32
	var nc, nd, ne, nf, ng, nh, ni, nj, nk, nl, nm, nn, no, np, nq, zN int32
	var bD, bS, bT, bU, eG, nr, ns, dQ, gm, bV, a3, bW, bX, bY, bj, bZ int32
	var bk, by, b0, bE, bF, b1, b2, b3, b4, b5, b6, zO, sk, j3, gn, zP int32
	var zQ, zR, j4, zS, zT, zU, zV, sl, ba, sm, zW, bl, gp, sn, so, nt int32
	var zX, sp, j5, sq, sr, ss, gq, nu, st, su, nv, nw, nx, ny, nz, j6 int32
	var nA, zY, zZ, i, j, k, l, G, n, H, o, p, q, f, r, e int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, z0, j7 int32
	var sv, sw, sx, nB, j8, nC, j9, nD, nE, ka, nF, nG, nH, gr, nI, nJ int32
	var nK, nL, nM, nN, nO, nP, nQ, nR, nS, nT, nU, nV, nW, nX, z1, sy int32
	var kb, nY, nZ, n0, n1, n2, kc, n3, n4, kd, ke, n5, n6, n7, n8, n9 int32
	var oa, ob, oc, od, oe, of, og, oh, oi, oj, ok, z2, z3, ol, z4, z5 int32
	var sz, sA, z6, sB, aL, aM, z7, Z, aa, ab, ac, ad, ae, af, ag, ah int32
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax int32
	var ay, az, z8, z9, Aa, Ab, Ac, Ad, aB, Ae, Af, Ag int32
	var Ah, Ai, Aj, Ak int64
	_ = xl
	aE = 0
	sC = m.G1
	if sC == 2 {
		goto L
	}
	gs = l0
	kf = l1
	kg = l2
	gt = l3
	dR = l4
	om = aE
	on = aE
	oo = aE
	gu = aE
	op = aE
	oq = aE
	or = aE
	gv = aE
	gw = aE
	gx = aE
	gy = aE
	gz = aE
	gA = aE
	gB = aE
	gC = aE
	gD = aE
	gE = aE
	gF = aE
	gG = aE
	gH = aE
	gI = aE
M:
	s7 = m.G1
	if s7 == 2 {
		goto N
	}
	gJ = aE
O:
	te = m.G1
	if te == 0 {
		goto P
	}
	kh = om
	ki = op
	b7 = oq
Q:
	tg = m.G1
	if tg == 0 {
		goto R
	}
	dS = kh
	kl = on
	eH = oo
	gK = ki
	km = or
S:
	th = m.G1
	if th == 0 {
		goto T
	}
	gL = gs
	gM = kf
	gN = kg
U:
	tl = m.G1
	ox = 0
	if base.B2i32(tl == ox)|base.B2i32(gJ == ox) != 0 {
		goto V
	}
W:
	tR = m.G1
	if tR == 0 {
		goto X
	}
	bm = gL
	gQ = gM
	kr = gN
Y:
	tS = m.G1
	if tS == 0 {
		goto Z
	}
	gR = dS
	ks = kl
	eJ = km
aa:
	tT = m.G1
	if tT == 0 {
		goto ab
	}
	oH = dR
	oI = gK
	oJ = gv
	oK = gw
	oL = gx
	oM = gy
	oN = gz
	oO = gA
	oP = gB
	oQ = gC
	oR = gD
	oS = gE
	oT = gF
	oU = gG
	oV = gH
	oW = gI
ac:
	bz = bm
	bG = gQ
	O = kr
	P = gt
	ku = oH
	kv = gR
	dT = ks
	kw = eH
	aG = gu
	J = oI
	c = b7
	Q = gJ
	d = eJ
	g = oJ
	I = oK
	h = oL
	K = oM
	R = oN
	S = oO
	T = oP
	U = oQ
	L = oR
	V = oS
	W = oT
	X = oU
	N = oV
	Y = oW
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tV = m.G1
	if tV == 0 {
		goto ae
	}
	a2 = ku
	b8 = kv
	b9 = dT
	aS = kw
af:
	tY = m.G1
	if tY == 0 {
		goto ag
	}
	gV = b8
ah:
	tZ = m.G1
	if tZ == 0 {
		goto ai
	}
	gW = bz
	gX = bG
	gY = b9
aj:
	t2 = m.G1
	if base.B2i32(t2 == 0)|base.B2i32(Q == 1) != 0 {
		goto ak
	}
al:
	t4 = m.G1
	if t4 == 0 {
		goto am
	}
	cx = gW
	dm = gX
	dn = gY
an:
	t5 = m.G1
	if t5 == 0 {
		goto ao
	}
	gZ = gV
ap:
	t7 = m.G1
	if t7 == 0 {
		goto aq
	}
	g0 = gZ
ar:
	t8 = m.G1
	if base.B2i32(t8 == 0)|base.B2i32(Q == 2) != 0 {
		goto as
	}
	eM = g0
at:
	ub = m.G1
	if ub == 0 {
		goto au
	}
	g1 = cx
	g2 = dm
	g3 = a2
	kA = eM
av:
	ue = m.G1
	if base.B2i32(ue == 0)|base.B2i32(Q == 3) != 0 {
		goto aw
	}
ax:
	ug = m.G1
	if ug == 0 {
		goto ay
	}
	eO = g1
	g4 = g2
	g5 = g3
	dV = kA
az:
	uh = m.G1
	if uh == 0 {
		goto aA
	}
	g6 = eO
	g7 = g4
	kC = g5
	g8 = dn
aB:
	uk = m.G1
	if base.B2i32(uk == 0)|base.B2i32(Q == 4) != 0 {
		goto aC
	}
aD:
	um = m.G1
	if um == 0 {
		goto aE
	}
	o3 = g6
	o4 = g7
	o5 = kC
	o6 = dV
	o7 = g8
aF:
	un = m.G1
	if un == 0 {
		goto aG
	}
	o8 = o5
aH:
	aH = o3
	aT = o4
	a6 = o8
	o9 = o6
	pa = o7
aI:
	up = m.G1
	if up == 0 {
		goto aJ
	}
	dW = o9
	bn = pa
aK:
	ur = m.G1
	if ur == 0 {
		goto aL
	}
	hd = a6
	aN = dW
	he = bn
	a7 = aS
	hf = aG
aM:
	uB = m.G1
	if uB == 0 {
		goto aN
	}
	hg = hd
aO:
	uC = m.G1
	if base.B2i32(uC == 0)|base.B2i32(Q == 5) != 0 {
		goto aP
	}
	hh = hg
aQ:
	uF = m.G1
	if uF == 0 {
		goto aR
	}
	po = hh
aS:
	uG = m.G1
	if uG != 0 {
		goto aT
	}
	pp = 0
aU:
	kD = pp
	pq = he
	kE = hf
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uH = m.G1
	if uH == 0 {
		goto aW
	}
	hi = kD
	bp = pq
aX:
	uI = m.G1
	if base.B2i32(uI == 0)|base.B2i32(Q == 6) != 0 {
		goto aY
	}
	hj = hi
aZ:
	uL = m.G1
	if uL == 0 {
		goto a0
	}
	kF = hj
	kG = kE
a1:
	uM = m.G1
	if uM == 0 {
		goto a2
	}
	cA = kF
	hk = kG
a3:
	uN = m.G1
	if base.B2i32(uN == 0)|base.B2i32(Q == 7) != 0 {
		goto a4
	}
	hl = hk
a5:
	uQ = m.G1
	if uQ == 0 {
		goto a6
	}
	hm = hl
a7:
	uR = m.G1
	if base.B2i32(uR == 0)|base.B2i32(Q == 8) != 0 {
		goto a8
	}
	hn = hm
a9:
	uU = m.G1
	if hn != 0 {
		goto ba
	}
	ps = 1
bb:
	if ps == 0 {
		kD = cA
		pq = bp
		kE = hn
		goto aV
	}
	bq = cA
	kH = hn
q:
	uV = m.G1
	if uV != 0 {
		goto bc
	}
	ho = c + 32
bd:
	uW = m.G1
	if base.B2i32(uW == 0)|base.B2i32(Q == 9) != 0 {
		goto be
	}
	hp = ho
bf:
	uZ = m.G1
	if uZ == 0 {
		goto bg
	}
	hq = hp
bh:
	u0 = m.G1
	if base.B2i32(u0 == 0)|base.B2i32(Q == 10) != 0 {
		goto bi
	}
	eS = hq
bj:
	u3 = m.G1
	if u3 == 0 {
		goto bk
	}
	do = eS
r:
	u4 = m.G1
	if u4 == 0 {
		goto bl
	}
	dp = bq
	pv = aN
	hr = bp
	kI = a7
	kJ = do
bm:
	u6 = m.G1
	if u6 != 0 {
		goto bn
	}
	hs = base.B2i32(hr != d)
bo:
	u7 = m.G1
	if u7 == 0 {
		goto bp
	}
	ht = aH
	hu = aT
	hv = hr
bq:
	va = m.G1
	if base.B2i32(va == 0)|base.B2i32(Q == 11) != 0 {
		goto br
	}
bs:
	vc = m.G1
	if vc == 0 {
		goto bt
	}
	cB = ht
	dX = hu
	cb = hv
bu:
	vd = m.G1
	if vd == 0 {
		goto bv
	}
	hw = hs
	dY = kI
	dq = kJ
bw:
	ve = m.G1
	if base.B2i32(ve == 0)|base.B2i32(Q == 12) != 0 {
		goto bx
	}
by:
	vg = m.G1
	if vg == 0 {
		goto bz
	}
	eU = hw
bA:
	vi = m.G1
	if vi == 0 {
		goto bB
	}
	hx = dp
bC:
	vj = m.G1
	if base.B2i32(vj == 0)|base.B2i32(Q == 13) != 0 {
		goto bD
	}
	h8 = hx
bE:
	wA = m.G1
	if wA == 0 {
		goto bF
	}
	e1 = O
	e2 = P
	e3 = h8
	e4 = dq
	e5 = J
	bH = c
	e6 = Q
	dv = d
	e7 = g
	e8 = I
	e9 = h
	fa = K
	fb = R
	fc = S
	fd = T
	fe = U
	ff = L
	fg = V
	fh = W
	fi = X
	fj = N
	fk = Y
bG:
	wB = m.G1
	if wB == 0 {
		goto bH
	}
	ee = eU
	ef = dY
bI:
	wD = m.G1
	if wD == 0 {
		goto bJ
	}
	ia = cB
	ib = dX
	ic = cb
bK:
	wG = m.G1
	if base.B2i32(wG == 0)|base.B2i32(e6 == 14) != 0 {
		goto bL
	}
bM:
	wI = m.G1
	if wI == 0 {
		goto bN
	}
	fn = ia
	id = ib
	qo = ic
bO:
	wJ = m.G1
	if wJ == 0 {
		goto bP
	}
	ie = qo
bQ:
	wK = m.G1
	if base.B2i32(wK == 0)|base.B2i32(e6 == 15) != 0 {
		goto bR
	}
	iw = e3
bS:
	xy = m.G1
	if xy == 0 {
		goto bT
	}
	qz = fn
	qA = id
	qB = e1
	qC = e2
	qD = iw
	qE = ee
	qF = ie
	qG = ef
	qH = e4
	qI = e5
	lk = bH
	qJ = e6
	qK = dv
	qL = e7
	qM = e8
	qN = e9
	qO = fa
	qP = fb
	qQ = fc
	qR = fd
	qS = fe
	qT = ff
	qU = fg
	qV = fh
	qW = fi
	qX = fj
	qY = fk
bU:
	xz = m.G1
	if xz == 0 {
		goto bV
	}
	qZ = qF
bW:
	ce = qz
	cG = qA
	cH = qB
	cI = qC
	q0 = qD
	q1 = qE
	ix = qZ
	q2 = qG
	q3 = qH
	cJ = qI
	bg = lk
	cK = qJ
	cL = qK
	cM = qL
	cf = qM
	cN = qN
	cg = qO
	bI = qP
	cO = qQ
	ch = qR
	ci = qS
	cP = qT
	cQ = qU
	cR = qV
	cS = qW
	cT = qX
	cU = qY
bX:
	xB = m.G1
	if xB == 0 {
		goto bY
	}
	ft = q0
	iz = q1
	iA = ix
	fu = q2
	iB = q3
bZ:
	xF = m.G1
	if base.B2i32(xF == 0)|base.B2i32(cK == 16) != 0 {
		goto b0
	}
b1:
	xH = m.G1
	if xH == 0 {
		i = ce
		j = cG
		k = cH
		l = cI
		G = ft
		n = iz
		H = iA
		o = fu
		p = iB
		q = cJ
		f = bg
		r = cK
		e = cL
		s = cM
		t = cf
		u = cN
		v = cg
		w = bI
		x = cO
		y = ch
		z = ci
		A = cP
		B = cQ
		C = cR
		D = cS
		E = cT
		F = cU
		goto a
	}
	iC = ce
	iD = cG
	iE = cH
	iF = cI
	iG = ft
	iH = iz
	iI = iA
	iJ = fu
	iK = iB
	iL = cJ
	iM = bg
	iN = cK
	iO = cL
	iP = cM
	iQ = cf
	fv = cN
	iR = cg
	iS = bI
	iT = cO
	iU = ch
	iV = ci
	iW = cP
	iX = cQ
	iY = cR
	iZ = cS
	i0 = cT
	fw = cU
b2:
	xI = m.G1
	if xI == 0 {
		goto b3
	}
	fx = iC
	fy = iD
	fz = iE
	dw = iF
	eh = iG
	rd = iH
	cj = iI
	ck = iJ
	cl = iK
	dx = iL
	a8 = iM
	dy = iN
	cm = iO
	bJ = iP
	bK = iQ
	cn = fv
	co = iR
	cp = iS
	dz = iT
	cV = iU
	cW = iV
	dA = iW
	cX = iX
	dB = iY
	dC = iZ
	dD = i0
	dE = fw
b4:
	xL = m.G1
	if xL == 0 {
		goto b5
	}
	i2 = fz
	fA = rd
b6:
	xN = m.G1
	if base.B2i32(xN == 0)|base.B2i32(dy == 17) != 0 {
		goto b7
	}
b8:
	xP = m.G1
	if xP == 0 {
		goto b9
	}
	i3 = i2
ca:
	xQ = m.G1
	if xQ == 0 {
		goto cb
	}
	rf = eh
	rg = fA
cc:
	dF = fx
	ei = fy
	rh = i3
	ej = rf
	fB = rg
	ri = cj
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xR = m.G1
	if xR == 0 {
		goto ce
	}
	fD = rh
	lp = ri
cf:
	xT = m.G1
	if xT == 0 {
		goto cg
	}
	i4 = dF
	i5 = ei
	lr = fD
	i6 = lp
ch:
	xW = m.G1
	if base.B2i32(xW == 0)|base.B2i32(dy == 18) != 0 {
		goto ci
	}
cj:
	xY = m.G1
	if xY == 0 {
		goto ck
	}
	fF = i4
	fG = i5
	fH = lr
	fI = i6
k:
	xZ = m.G1
	if xZ == 0 {
		goto cl
	}
	rm = ej
	rn = fB
cm:
	x0 = m.G1
	if x0 != 0 {
		goto cn
	}
	ro = cm
co:
	ek = fF
	fJ = fG
	lt = fH
	el = ro
	lu = rn
	lv = fI
s:
	x1 = m.G1
	if x1 == 0 {
		goto cp
	}
	lw = lt
	bB = el
	fK = lu
	bu = lv
	i7 = dx
cq:
	x6 = m.G1
	if x6 == 0 {
		goto cr
	}
	i9 = lw
	lA = fK
	lB = ck
	lC = cl
cs:
	yc = m.G1
	if base.B2i32(yc == 0)|base.B2i32(dy == 19) != 0 {
		goto ct
	}
cu:
	fN = i9
	em = lA
	en = lB
	eo = lC
i:
	ye = m.G1
	if ye == 0 {
		goto cv
	}
	lD = ek
	lE = fJ
	lF = fN
	lG = dw
	lH = bB
	lI = em
	ja = bu
	lJ = en
	lK = eo
	lL = i7
	jb = a8
	lM = dy
	lN = cm
	lO = bJ
	lP = bK
	lQ = cn
	lR = co
	lS = cp
	lT = dz
	lU = cV
	lV = cW
	lW = dA
	lX = cX
	lY = dB
	lZ = dC
	l5 = dD
	l6 = dE
cw:
	yf = m.G1
	if yf == 0 {
		goto cx
	}
	ep = lD
	fO = lE
	cY = lF
	cZ = lG
	jc = lH
	rt = lI
	fP = ja
	c0 = lJ
	c1 = lK
	c2 = lL
	bC = jb
	c3 = lM
	cq = lN
	bv = lO
	c4 = lP
	bL = lQ
	c5 = lR
	c6 = lS
	c7 = lT
	c8 = lU
	c9 = lV
	da = lW
	db = lX
	dc = lY
	dd = lZ
	de = l5
	df = l6
cy:
	yg = m.G1
	if yg != 0 {
		goto cz
	}
	cr = cq - fP
cA:
	yh = m.G1
	if base.B2i32(yh == 0)|base.B2i32(c3 == 20) != 0 {
		goto cB
	}
	jd = fP
cC:
	yk = m.G1
	if yk == 0 {
		goto cD
	}
	je = ep
	jf = fO
	l7 = jc
	jg = jd
cE:
	yn = m.G1
	if base.B2i32(yn == 0)|base.B2i32(c3 == 21) != 0 {
		goto cF
	}
cG:
	yp = m.G1
	if yp == 0 {
		goto cH
	}
	fR = je
	jh = jf
	ji = l7
	l8 = jg
cI:
	yq = m.G1
	if yq == 0 {
		goto cJ
	}
	jj = fR
	jk = jh
	ma = ji
	jl = l8
cK:
	yt = m.G1
	if base.B2i32(yt == 0)|base.B2i32(c3 == 22) != 0 {
		goto cL
	}
cM:
	yv = m.G1
	if yv == 0 {
		goto cN
	}
	dH = jj
	dI = jk
	aO = cY
	aI = cZ
	bM = ma
	mb = cr
	dg = jl
	mc = c0
	dJ = c1
	dh = c2
	aD = bC
	aU = c3
	aC = cq
	aF = bv
	aJ = c4
	aK = bL
	aP = c5
	aV = c6
	bw = c7
	aW = c8
	aX = c9
	aY = da
	aZ = db
	aQ = dc
	aR = dd
	a0 = de
	a1 = df
cO:
	yw = m.G1
	if yw == 0 {
		goto cP
	}
	eq = mb
	jm = mc
cQ:
	yx = m.G1
	if yx == 0 {
		goto cR
	}
	jn = eq
	md = jm
cS:
	yz = m.G1
	if yz == 0 {
		goto cT
	}
	rB = jn
cU:
	cs = dH
	di = dI
	bN = bM
	er = rB
	bO = dg
	rC = md
	rD = dJ
	rE = dh
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yA = m.G1
	if yA == 0 {
		goto cW
	}
	es = rC
	jo = rD
	bP = rE
cX:
	yB = m.G1
	if yB == 0 {
		goto cY
	}
	bQ = er
	fT = es
	jp = jo
	mf = bP
cZ:
	yE = m.G1
	if base.B2i32(yE == 0)|base.B2i32(aU == 23) != 0 {
		goto c0
	}
	dj = mf
c1:
	yH = m.G1
	if yH == 0 {
		goto c2
	}
	jq = cs
	jr = di
	js = fT
	mg = jp
c3:
	yK = m.G1
	if base.B2i32(yK == 0)|base.B2i32(aU == 24) != 0 {
		goto c4
	}
c5:
	yM = m.G1
	if yM == 0 {
		goto c6
	}
	dK = jq
	eu = jr
	mh = js
	dL = mg
t:
	yN = m.G1
	if yN == 0 {
		goto c7
	}
	ju = dK
	jv = eu
	jw = bO
	mj = mh
c8:
	yR = m.G1
	if base.B2i32(yR == 0)|base.B2i32(aU == 25) != 0 {
		goto c9
	}
da:
	yT = m.G1
	if yT == 0 {
		goto db
	}
	bx = ju
	fV = jv
	rM = bQ
	dM = jw
	ct = mj
	fW = dL
	jx = dj
dc:
	yU = m.G1
	if yU == 0 {
		goto dd
	}
	ev = bN
	ew = rM
de:
	yV = m.G1
	if base.B2i32(yV == 0)|base.B2i32(aU == 26) != 0 {
		goto df
	}
dg:
	yX = m.G1
	if yX == 0 {
		goto dh
	}
di:
	yY = m.G1
	if base.B2i32(yY == 0)|base.B2i32(aU == 27) != 0 {
		goto dj
	}
dk:
	zA = m.G1
	if zA == 0 {
		goto dl
	}
	jz = bx
	jA = fV
	jB = ev
	fX = ew
	jC = dM
	jD = ct
	jE = fW
	eA = jx
l:
	zB = m.G1
	if zB == 0 {
		goto dm
	}
	r3 = fX
	r4 = jD
dn:
	jF = jz
	jG = jA
	jH = jB
	eB = r3
	jI = jC
	mo = r4
	jJ = jE
	jK = eA
u:
	zC = m.G1
	if zC == 0 {
		goto do
	}
	r6 = mo
dp:
	mp = jF
	mq = jG
	jL = jH
	mr = eB
	ms = jI
	mt = r6
	mu = jJ
	r7 = jK
dq:
	zD = m.G1
	if zD == 0 {
		goto dr
	}
	jM = mp
	jN = mq
	jO = jL
	jP = mr
	jQ = ms
	jR = mt
	jS = mu
	mv = r7
v:
	zE = m.G1
	if zE == 0 {
		goto ds
	}
	bR = jM
	cu = jN
	r8 = jO
	mw = jP
	mx = jQ
	r9 = jR
	sa = jS
	sb = mv
dt:
	zF = m.G1
	if zF == 0 {
		goto du
	}
	jW = r8
	fY = mw
	jX = mx
	jY = r9
	jZ = sa
	fZ = sb
	j0 = bw
dv:
	zH = m.G1
	if base.B2i32(zH == 0)|base.B2i32(aU == 28) != 0 {
		goto dw
	}
	j1 = jW
dx:
	zK = m.G1
	if zK == 0 {
		goto dy
	}
	f0 = bR
	eD = cu
	f1 = aO
	dP = aI
	eE = j1
	si = fY
	f2 = jX
	f3 = jY
	f4 = jZ
	f5 = fZ
	eF = aD
	f6 = aU
	f7 = aC
	f8 = aF
	f9 = aJ
	ga = aK
	gb = aP
	gc = aV
	gd = j0
	ge = aW
	gf = aX
	gg = aY
	gh = aZ
	gi = aQ
	gj = aR
	gk = a0
	gl = a1
dz:
	zL = m.G1
	if zL == 0 {
		goto dA
	}
	mA = f0
	mB = eD
	mC = f1
	mD = dP
	mE = eE
	mF = si
	mG = f2
	mH = f3
	mI = f4
	j2 = f5
	mJ = eF
	mK = f6
	mL = f7
	mM = f8
	mN = f9
	mO = ga
	mP = gb
	mQ = gc
	mR = gd
	mS = ge
	mT = gf
	mU = gg
	mV = gh
	mW = gi
	mX = gj
	mY = gk
	mZ = gl
dB:
	zM = m.G1
	if zM == 0 {
		goto dC
	}
	m0 = mA
	m1 = mB
	m2 = mC
	m3 = mD
	m4 = mE
	m5 = mF
	m6 = mG
	m7 = mH
	m8 = mI
	m9 = j2
	na = mJ
	nb = mK
	nc = mL
	nd = mM
	ne = mN
	nf = mO
	ng = mP
	nh = mQ
	ni = mR
	nj = mS
	nk = mT
	nl = mU
	nm = mV
	nn = mW
	no = mX
	np = mY
	nq = mZ
dD:
	zN = m.G1
	if zN == 0 {
		goto dE
	}
	bD = m0
	bS = m1
	bT = m2
	bU = m3
	eG = m4
	nr = m5
	ns = m6
	dQ = m7
	gm = m8
	bV = m9
	a3 = na
	bW = nb
	bX = nc
	bY = nd
	bj = ne
	bZ = nf
	bk = ng
	by = nh
	b0 = ni
	bE = nj
	bF = nk
	b1 = nl
	b2 = nm
	b3 = nn
	b4 = no
	b5 = np
	b6 = nq
w:
	zO = m.G1
	if zO == 0 {
		goto dF
	}
	j3 = nr
	gn = ns
dG:
	zP = m.G1
	if base.B2i32(zP == 0)|base.B2i32(bW == 29) != 0 {
		goto dH
	}
dI:
	zR = m.G1
	if zR == 0 {
		goto dJ
	}
	j4 = j3
dK:
	zS = m.G1
	if base.B2i32(zS == 0)|base.B2i32(bW == 30) != 0 {
		goto dL
	}
dM:
	zU = m.G1
	if zU == 0 {
		goto dN
	}
	nx = eG
	ny = j4
	nz = gn
	j6 = dQ
	nA = gm
dO:
	zY = m.G1
	if base.B2i32(zY == 0)|base.B2i32(bW == 31) != 0 {
		goto dP
	}
dQ:
	i = bD
	j = bS
	k = bT
	l = bU
	G = nx
	n = ny
	H = nz
	o = j6
	p = nA
	q = bV
	f = a3
	r = bW
	e = bX
	s = bY
	t = bj
	u = bZ
	v = bk
	w = by
	x = b0
	y = bE
	z = bF
	A = b1
	B = b2
	C = b3
	D = b4
	E = b5
	F = b6
a:
	z0 = m.G1
	if z0 == 0 {
		goto dR
	}
	sw = G
	sx = H
dS:
	nB = i
	j8 = j
	nC = k
	j9 = l
	nD = sw
	nE = n
	ka = sx
	nF = o
	nG = p
	nH = q
	gr = f
	nI = r
	nJ = e
	nK = s
	nL = t
	nM = u
	nN = v
	nO = w
	nP = x
	nQ = y
	nR = z
	nS = A
	nT = B
	nU = C
	nV = D
	nW = E
	nX = F
x:
	z1 = m.G1
	if z1 == 0 {
		goto dT
	}
	kb = nB
	nY = j8
	nZ = nC
	n0 = j9
	n1 = nD
	n2 = nE
	kc = ka
	n3 = nF
	n4 = nG
	kd = nH
	ke = gr
	n5 = nI
	n6 = nJ
	n7 = nK
	n8 = nL
	n9 = nM
	oa = nN
	ob = nO
	oc = nP
	od = nQ
	oe = nR
	of = nS
	og = nT
	oh = nU
	oi = nV
	oj = nW
	ok = nX
y:
	z2 = m.G1
	if z2 == 0 {
		goto dU
	}
	ol = kb
dV:
	z4 = m.G1
	if base.B2i32(z4 == 0)|base.B2i32(n5 == 32) != 0 {
		goto dW
	}
dX:
	sz = kd
	sA = ke
dY:
	z6 = m.G1
	if z6 != 0 {
		goto dZ
	}
	sB = 0
d0:
	aL = sB
	aM = sA
c:
	z7 = m.G1
	if z7 == 0 {
		goto d1
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	sD = m.G2
	sE = m.G2
	sF = *(*int32)(unsafe.Add(a, uint32(sE)))
	*(*int32)(unsafe.Add(a, uint32(sD))) = sF - 104
	sG = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(sG)))
	sH = *(*int32)(unsafe.Add(a, uint32(aA)))
	sI = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	sJ = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	sK = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	sL = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	sM = *(*int32)(unsafe.Add(a, uint32(aA)+24))
	sN = *(*int32)(unsafe.Add(a, uint32(aA)+28))
	sO = *(*int32)(unsafe.Add(a, uint32(aA)+32))
	sP = *(*int32)(unsafe.Add(a, uint32(aA)+36))
	sQ = *(*int32)(unsafe.Add(a, uint32(aA)+40))
	sR = *(*int32)(unsafe.Add(a, uint32(aA)+44))
	sS = *(*int32)(unsafe.Add(a, uint32(aA)+48))
	sT = *(*int32)(unsafe.Add(a, uint32(aA)+52))
	sU = *(*int32)(unsafe.Add(a, uint32(aA)+56))
	sV = *(*int32)(unsafe.Add(a, uint32(aA)+60))
	sW = *(*int32)(unsafe.Add(a, uint32(aA)+64))
	sX = *(*int32)(unsafe.Add(a, uint32(aA)+68))
	sY = *(*int32)(unsafe.Add(a, uint32(aA)+72))
	sZ = *(*int32)(unsafe.Add(a, uint32(aA)+76))
	s0 = *(*int32)(unsafe.Add(a, uint32(aA)+80))
	s1 = *(*int32)(unsafe.Add(a, uint32(aA)+84))
	s2 = *(*int32)(unsafe.Add(a, uint32(aA)+88))
	s3 = *(*int32)(unsafe.Add(a, uint32(aA)+92))
	s4 = *(*int32)(unsafe.Add(a, uint32(aA)+96))
	s5 = *(*int32)(unsafe.Add(a, uint32(aA)+100))
	s6 = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	gs = sH
	kf = s6
	kg = sI
	gt = sJ
	dR = sK
	om = sL
	on = sM
	oo = sN
	gu = sO
	op = sP
	oq = sQ
	or = sR
	gv = sS
	gw = sT
	gx = sU
	gy = sV
	gz = sW
	gA = sX
	gB = sY
	gC = sZ
	gD = s0
	gE = s1
	gF = s2
	gG = s3
	gH = s4
	gI = s5
	goto M
b:
	z8 = m.G2
	z9 = *(*int32)(unsafe.Add(a, uint32(z8)))
	*(*int32)(unsafe.Add(a, uint32(z9))) = az
	Aa = m.G2
	Ab = m.G2
	Ac = *(*int32)(unsafe.Add(a, uint32(Ab)))
	*(*int32)(unsafe.Add(a, uint32(Aa))) = Ac + 4
	Ad = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(Ad)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = Z
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(aB)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(aB)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(aB)+24)) = af
	*(*int32)(unsafe.Add(a, uint32(aB)+28)) = ag
	*(*int32)(unsafe.Add(a, uint32(aB)+32)) = ah
	*(*int32)(unsafe.Add(a, uint32(aB)+36)) = ai
	*(*int32)(unsafe.Add(a, uint32(aB)+40)) = aj
	*(*int32)(unsafe.Add(a, uint32(aB)+44)) = ak
	*(*int32)(unsafe.Add(a, uint32(aB)+48)) = al
	*(*int32)(unsafe.Add(a, uint32(aB)+52)) = am
	*(*int32)(unsafe.Add(a, uint32(aB)+56)) = an
	*(*int32)(unsafe.Add(a, uint32(aB)+60)) = ao
	*(*int32)(unsafe.Add(a, uint32(aB)+64)) = ap
	*(*int32)(unsafe.Add(a, uint32(aB)+68)) = aq
	*(*int32)(unsafe.Add(a, uint32(aB)+72)) = ar
	*(*int32)(unsafe.Add(a, uint32(aB)+76)) = as
	*(*int32)(unsafe.Add(a, uint32(aB)+80)) = at
	*(*int32)(unsafe.Add(a, uint32(aB)+84)) = au
	*(*int32)(unsafe.Add(a, uint32(aB)+88)) = av
	*(*int32)(unsafe.Add(a, uint32(aB)+92)) = aw
	*(*int32)(unsafe.Add(a, uint32(aB)+96)) = ax
	*(*int32)(unsafe.Add(a, uint32(aB)+100)) = ay
	Ae = m.G2
	Af = m.G2
	Ag = *(*int32)(unsafe.Add(a, uint32(Af)))
	*(*int32)(unsafe.Add(a, uint32(Ae))) = Ag + 104
	m.StepsLeft = b
	return 0
N:
	s8 = m.G2
	s9 = m.G2
	ta = *(*int32)(unsafe.Add(a, uint32(s9)))
	*(*int32)(unsafe.Add(a, uint32(s8))) = ta - 4
	tb = m.G2
	tc = *(*int32)(unsafe.Add(a, uint32(tb)))
	td = *(*int32)(unsafe.Add(a, uint32(tc)))
	gJ = td
	goto O
P:
	tf = m.G0
	os = tf - 48
	m.G0 = os
	kh = base.B2i32(4095 < uint32(dR))
	ki = 1
	b7 = os
	goto Q
R:
	if kh != 0 {
		aL = ki
		aM = b7
		goto c
	}
	ot = *(*int32)(unsafe.Add(a, uint32(gs)))
	kj = *(*int32)(unsafe.Add(a, uint32(ot)))
	kk = *(*int32)(unsafe.Add(a, uint32(kj+464)))
	ou = b7 - kk
	if uint32(b7) < uint32(kk) {
		goto d2
	}
	ov = ou
d3:
	ow = *(*int32)(unsafe.Add(a, uint32(kj+468)))
	dS = ot
	kl = ow
	eH = base.B2i32(uint32(ov) <= uint32(ow))
	gK = ou
	km = kj
	goto S
d2:
	ov = kk - b7
	goto d3
T:
	if eH != 0 {
		bm = gs
		gQ = kf
		kr = kg
		goto Y
	}
	ti = *(*int32)(unsafe.Add(a, uint32(dS+20)))
	tj = *(*int32)(unsafe.Add(a, uint32(dS+24)))
	tk = *(*int32)(unsafe.Add(a, uint32(dS)))
	gL = tk
	gM = ti
	gN = tj
	goto U
V:
	oy = 0
	tm = m.G1
	if tm == 2 {
		goto d4
	}
	eI = gL
	kn = gM
	ko = gN
	oz = oy
d5:
	tv = m.G1
	if tv == 2 {
		goto d6
	}
	oA = oy
d7:
	tC = m.G1
	if tC == 0 {
		goto d8
	}
	kp = eI
	kq = oz
d9:
	tF = m.G1
	oC = 0
	if base.B2i32(tF == oC)|base.B2i32(oA == oC) != 0 {
		goto ea
	}
m:
	tQ = m.G1
	if tQ == 1 {
		Z = gL
		aa = gM
		ab = gN
		ac = gt
		ad = dR
		ae = dS
		af = kl
		ag = eH
		ah = gu
		ai = gK
		aj = b7
		ak = km
		al = gv
		am = gw
		an = gx
		ao = gy
		ap = gz
		aq = gA
		ar = gB
		as = gC
		at = gD
		au = gE
		av = gF
		aw = gG
		ax = gH
		ay = gI
		az = 0
		goto b
	}
	goto W
d4:
	tn = m.G2
	to = m.G2
	tp = *(*int32)(unsafe.Add(a, uint32(to)))
	*(*int32)(unsafe.Add(a, uint32(tn))) = tp - 16
	tq = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(tq)))
	tr = *(*int32)(unsafe.Add(a, uint32(gO)))
	ts = *(*int32)(unsafe.Add(a, uint32(gO)+4))
	tt = *(*int32)(unsafe.Add(a, uint32(gO)+8))
	tu = *(*int32)(unsafe.Add(a, uint32(gO)+12))
	eI = tr
	kn = ts
	ko = tt
	oz = tu
	goto d5
eb:
	tH = m.G2
	tI = *(*int32)(unsafe.Add(a, uint32(tH)))
	*(*int32)(unsafe.Add(a, uint32(tI))) = 0
	tJ = m.G2
	tK = m.G2
	tL = *(*int32)(unsafe.Add(a, uint32(tK)))
	*(*int32)(unsafe.Add(a, uint32(tJ))) = tL + 4
	tM = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(tM)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = kp
	*(*int32)(unsafe.Add(a, uint32(gP)+4)) = kn
	*(*int32)(unsafe.Add(a, uint32(gP)+8)) = ko
	*(*int32)(unsafe.Add(a, uint32(gP)+12)) = kq
	tN = m.G2
	tO = m.G2
	tP = *(*int32)(unsafe.Add(a, uint32(tO)))
	*(*int32)(unsafe.Add(a, uint32(tN))) = tP + 16
	goto m
d6:
	tw = m.G2
	tx = m.G2
	ty = *(*int32)(unsafe.Add(a, uint32(tx)))
	*(*int32)(unsafe.Add(a, uint32(tw))) = ty - 4
	tz = m.G2
	tA = *(*int32)(unsafe.Add(a, uint32(tz)))
	tB = *(*int32)(unsafe.Add(a, uint32(tA)))
	oA = tB
	goto d7
d8:
	oB = eI + 490
	tD = int32(*(*uint8)(unsafe.Add(a, uint32(oB))))
	if tD != 0 {
		goto m
	}
	tE = 1
	*(*uint8)(unsafe.Add(a, uint32(oB))) = uint8(tE)
	kp = eI + 276
	kq = eI + 4
	goto d9
ea:
	m.StepsLeft = b - 1
	Fn9221(m, kq, kp, kn, ko, 265)
	a = m.M
	b = m.StepsLeft
	tG = m.G1
	if tG == 1 {
		goto eb
	}
	goto m
X:
	aL = 0
	aM = b7
	goto c
Z:
	oD = *(*int32)(unsafe.Add(a, uint32(gQ)))
	oE = *(*int32)(unsafe.Add(a, uint32(bm+4)))
	gR = base.B2i32(uint32(oE) <= uint32(oD))
	ks = oD
	eJ = oE
	goto aa
ab:
	if gR != 0 {
		nB = bm
		j8 = gQ
		nC = kr
		j9 = gt
		nD = dR
		nE = gR
		ka = ks
		nF = eH
		nG = gu
		nH = gK
		gr = b7
		nI = gJ
		nJ = eJ
		nK = gv
		nL = gw
		nM = gx
		nN = gy
		nO = gz
		nP = gA
		nQ = gB
		nR = gC
		nS = gD
		nT = gE
		nU = gF
		nV = gG
		nW = gH
		nX = gI
		goto x
	}
	oF = bm + 8
	tU = *(*int32)(unsafe.Add(a, uint32(oF)))
	kt = 1
	oG = dR + kt
	oH = oG
	oI = 0
	oJ = tU
	oK = bm + 32
	oL = bm + 12
	oM = bm + 20
	oN = bm + 40
	oO = kt
	oP = bm + 36
	oQ = bm + 44
	oR = oF
	oS = eJ - kt
	oT = eJ - 2
	oU = oG & 65535
	oV = 18097340
	oW = bm + 16
	goto ac
ae:
	if uint32(d) <= uint32(dT) {
		gT = ku
		gU = kv
		cw = dT
		eL = kw
		goto n
	}
	gS = d - dT
	eK = dT
ec:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dU = int32(*(*int8)(unsafe.Add(a, uint32(eK))))
	kx = base.B2i32(dU < 0)
	if dU < 0 {
		gT = dU
		gU = gS
		cw = eK
		eL = kx
		goto n
	}
	tW = int32(*(*uint8)(unsafe.Add(a, uint32(dU)+uint32(_consts[63]))))
	if tW != 0 {
		gT = dU
		gU = gS
		cw = eK
		eL = kx
		goto n
	}
	oX = 1
	ky = gS - oX
	if ky != 0 {
		gS = ky
		eK = eK + oX
		goto ec
	}
	gT = dU
	gU = ky
	cw = d
	eL = kx
n:
	if cw == d {
		nB = bz
		j8 = bG
		nC = O
		j9 = P
		nD = gT
		nE = gU
		ka = cw
		nF = eL
		nG = aG
		nH = J
		gr = c
		nI = Q
		nJ = d
		nK = g
		nL = I
		nM = h
		nN = K
		nO = R
		nP = S
		nQ = T
		nR = U
		nS = L
		nT = V
		nU = W
		nV = X
		nW = N
		nX = Y
		goto x
	}
	oY = cw + 1
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = oY
	tX = int32(*(*uint8)(unsafe.Add(a, uint32(cw))))
	a2 = oY
	b8 = tX - 35
	b9 = cw
	aS = eL
	goto af
ag:
	switch b8 {
	case 0:
		fx = bz
		fy = bG
		fz = O
		dw = P
		eh = a2
		rd = b8
		cj = b9
		ck = aS
		cl = aG
		dx = J
		a8 = c
		dy = Q
		cm = d
		bJ = g
		bK = I
		cn = h
		co = K
		cp = R
		dz = S
		cV = T
		cW = U
		dA = L
		cX = V
		dB = W
		dC = X
		dD = N
		dE = Y
		goto b4
	default:
		ep = bz
		fO = bG
		cY = O
		cZ = P
		jc = a2
		rt = b8
		fP = b9
		c0 = aS
		c1 = aG
		c2 = J
		bC = c
		c3 = Q
		cq = d
		bv = g
		c4 = I
		bL = h
		c5 = K
		c6 = R
		c7 = S
		c8 = T
		c9 = U
		da = L
		db = V
		dc = W
		dd = X
		de = N
		df = Y
		goto cy
	case 5:
		dH = bz
		dI = bG
		aO = O
		aI = P
		bM = a2
		mb = b8
		dg = b9
		mc = aS
		dJ = aG
		dh = J
		aD = c
		aU = Q
		aC = d
		aF = g
		aJ = I
		aK = h
		aP = K
		aV = R
		bw = S
		aW = T
		aX = U
		aY = L
		aZ = V
		aQ = W
		aR = X
		a0 = N
		a1 = Y
		goto cO
	case 6:
		f0 = bz
		eD = bG
		f1 = O
		dP = P
		eE = a2
		si = b8
		f2 = b9
		f3 = aS
		f4 = aG
		f5 = J
		eF = c
		f6 = Q
		f7 = d
		f8 = g
		f9 = I
		ga = h
		gb = K
		gc = R
		gd = S
		ge = T
		gf = U
		gg = L
		gh = V
		gi = W
		gj = X
		gk = N
		gl = Y
		goto dz
	case 56:
		m0 = bz
		m1 = bG
		m2 = O
		m3 = P
		m4 = a2
		m5 = b8
		m6 = b9
		m7 = aS
		m8 = aG
		m9 = J
		na = c
		nb = Q
		nc = d
		nd = g
		ne = I
		nf = h
		ng = K
		nh = R
		ni = S
		nj = T
		nk = U
		nl = L
		nm = V
		nn = W
		no = X
		np = N
		nq = Y
		goto dD
	case 57:
	case 58:
		mA = bz
		mB = bG
		mC = O
		mD = P
		mE = a2
		mF = b8
		mG = b9
		mH = aS
		mI = aG
		j2 = J
		mJ = c
		mK = Q
		mL = d
		mM = g
		mN = I
		mO = h
		mP = K
		mQ = R
		mR = S
		mS = T
		mT = U
		mU = L
		mV = V
		mW = W
		mX = X
		mY = N
		mZ = Y
		goto dB
	}
	gV = base.B2i32(a2 != d)
	goto ah
ai:
	if gV != 0 {
		cx = bz
		dm = bG
		dn = b9
		goto an
	}
	kz = *(*int32)(unsafe.Add(a, uint32(bz)))
	t0 = *(*int32)(unsafe.Add(a, uint32(kz+20)))
	t1 = *(*int32)(unsafe.Add(a, uint32(kz+24)))
	gW = t0
	gX = t1
	gY = kz
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn9542(m, gY, gW, gX, 16889097, 25)
	a = m.M
	b = m.StepsLeft
	oZ = 1
	t3 = m.G1
	if t3 == oZ {
		Z = gW
		aa = gX
		ab = O
		ac = P
		ad = a2
		ae = gV
		af = gY
		ag = aS
		ah = aG
		ai = J
		aj = c
		ak = d
		al = g
		am = I
		an = h
		ao = K
		ap = R
		aq = S
		ar = T
		as = U
		at = L
		au = V
		av = W
		aw = X
		ax = N
		ay = Y
		az = oZ
		goto b
	}
	goto al
am:
	aL = 0
	aM = c
	goto c
ao:
	t6 = int32(*(*int8)(unsafe.Add(a, uint32(a2))))
	gZ = base.B2i32(0 <= t6)
	goto ap
aq:
	if gZ != 0 {
		aH = cx
		aT = dm
		a6 = a2
		o9 = gZ
		pa = dn
		goto aI
	}
	g0 = d - a2
	goto ar
as:
	m.StepsLeft = b - 1
	t9 = Fn9231(m, g, a2, g0)
	a = m.M
	b = m.StepsLeft
	ua = m.G1
	if ua == 1 {
		Z = cx
		aa = dm
		ab = O
		ac = P
		ad = a2
		ae = g0
		af = dn
		ag = aS
		ah = aG
		ai = J
		aj = c
		ak = d
		al = g
		am = I
		an = h
		ao = K
		ap = R
		aq = S
		ar = T
		as = U
		at = L
		au = V
		av = W
		aw = X
		ax = N
		ay = Y
		az = 2
		goto b
	}
	eM = t9
	goto at
au:
	switch eM {
	case 0:
	case 1:
		o3 = cx
		o4 = dm
		o5 = a2
		o6 = eM
		o7 = dn
		goto aF
	default:
		eO = cx
		g4 = dm
		g5 = a2
		dV = eM
		goto az
	}
	eN = *(*int32)(unsafe.Add(a, uint32(cx)))
	o0 = int32(*(*uint8)(unsafe.Add(a, uint32(eN+28))))
	o1 = base.B2i32(o0 != 1)
	if o0 != 1 {
		lD = cx
		lE = dm
		lF = O
		lG = P
		lH = eN
		lI = o1
		ja = dn
		lJ = aS
		lK = aG
		lL = J
		jb = c
		lM = Q
		lN = d
		lO = g
		lP = I
		lQ = h
		lR = K
		lS = R
		lT = S
		lU = T
		lV = U
		lW = L
		lX = V
		lY = W
		lZ = X
		l5 = N
		l6 = Y
		goto cw
	}
	uc = *(*int32)(unsafe.Add(a, uint32(eN+24)))
	ud = *(*int32)(unsafe.Add(a, uint32(eN+20)))
	g1 = ud
	g2 = uc
	g3 = eN
	kA = o1
	goto av
aw:
	m.StepsLeft = b - 1
	Fn9542(m, g3, g1, g2, 16827683, 27)
	a = m.M
	b = m.StepsLeft
	uf = m.G1
	if uf == 1 {
		Z = g1
		aa = g2
		ab = O
		ac = P
		ad = g3
		ae = kA
		af = dn
		ag = aS
		ah = aG
		ai = J
		aj = c
		ak = d
		al = g
		am = I
		an = h
		ao = K
		ap = R
		aq = S
		ar = T
		as = U
		at = L
		au = V
		av = W
		aw = X
		ax = N
		ay = Y
		az = 3
		goto b
	}
	goto ax
ay:
	aL = 0
	aM = c
	goto c
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = g5 + dV
	eP = *(*int32)(unsafe.Add(a, uint32(h)))
	if eP == 0 {
		goto ed
	}
	o2 = base.B2i32(eP == g)
	if eP == g {
		i = eO
		j = g4
		k = O
		l = P
		G = o2
		n = dV
		H = eP
		o = aS
		p = aG
		q = J
		f = c
		r = Q
		e = d
		s = g
		t = I
		u = h
		v = K
		w = R
		x = S
		y = T
		z = U
		A = L
		B = V
		C = W
		D = X
		E = N
		F = Y
		goto a
	}
	kB = *(*int32)(unsafe.Add(a, uint32(eO)))
	ui = *(*int32)(unsafe.Add(a, uint32(kB+20)))
	uj = *(*int32)(unsafe.Add(a, uint32(kB+24)))
	g6 = ui
	g7 = uj
	kC = o2
	g8 = kB
	goto aB
ed:
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	i = eO
	j = g4
	k = O
	l = P
	G = g5
	n = dV
	H = eP
	o = aS
	p = aG
	q = J
	f = c
	r = Q
	e = d
	s = g
	t = I
	u = h
	v = K
	w = R
	x = S
	y = T
	z = U
	A = L
	B = V
	C = W
	D = X
	E = N
	F = Y
	goto a
aC:
	m.StepsLeft = b - 1
	Fn9542(m, g8, g6, g7, 16832267, 35)
	a = m.M
	b = m.StepsLeft
	ul = m.G1
	if ul == 1 {
		Z = g6
		aa = g7
		ab = O
		ac = P
		ad = kC
		ae = dV
		af = g8
		ag = aS
		ah = aG
		ai = J
		aj = c
		ak = d
		al = g
		am = I
		an = h
		ao = K
		ap = R
		aq = S
		ar = T
		as = U
		at = L
		au = V
		av = W
		aw = X
		ax = N
		ay = Y
		az = 4
		goto b
	}
	goto aD
aE:
	aL = 0
	aM = c
	goto c
aG:
	uo = *(*int32)(unsafe.Add(a, uint32(c)+28))
	o8 = uo
	goto aH
aJ:
	pb = a6 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = pb
	uq = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	dW = uq - 48
	bn = pb
	goto aK
aL:
	switch dW {
	case 0, 72:
		pk = bn
		pl = aG
	case 1, 2, 3, 4, 5, 6, 7:
		goto ee
	default:
		i = aH
		j = aT
		k = O
		l = P
		G = a6
		n = dW
		H = bn
		o = aS
		p = aG
		q = J
		f = c
		r = Q
		e = d
		s = g
		t = I
		u = h
		v = K
		w = R
		x = S
		y = T
		z = U
		A = L
		B = V
		C = W
		D = X
		E = N
		F = Y
		goto a
	case 32, 64:
		iC = aH
		iD = aT
		iE = O
		iF = P
		iG = a6
		iH = dW
		iI = bn
		iJ = aS
		iK = aG
		iL = J
		iM = c
		iN = Q
		iO = d
		iP = g
		iQ = I
		fv = h
		iR = K
		iS = R
		iT = S
		iU = T
		iV = U
		iW = L
		iX = V
		iY = W
		iZ = X
		i0 = N
		fw = Y
		goto b2
	case 69:
		dp = a6
		pv = dW
		hr = bn
		kI = aS
		kJ = aG
		goto bm
	}
ef:
	pm = a6 - 1
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = pm
	pn = *(*int32)(unsafe.Add(a, uint32(L)))
	hd = base.B2i32(N != pn)
	aN = pn
	he = pk
	a7 = pm
	hf = pl
	goto aM
ee:
	g9 = 0
	us = base.B2i32(uint32(d) <= uint32(a6))
	if uint32(d) <= uint32(a6) {
		bc = g9
		bd = bn
		bo = us
		be = aG
		goto d
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	pc = cy - 48
	if 9 < uint32(pc&255) {
		goto eg
	}
	bb = pc
eh:
	uv = base.B2i32(7 < uint32(bb))
	if 7 < uint32(bb) {
		bc = g9
		bd = bn
		bo = bb
		be = uv
		goto d
	}
	pd = d - a6
	if uint32(d) < uint32(pd) {
		goto ei
	}
	ca = pd
ej:
	if ca == 1 {
		goto ek
	}
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	pe = ha - 48
	if 10 <= uint32(pe&255) {
		goto el
	}
	eQ = pe
em:
	if 7 < uint32(eQ) {
		goto en
	}
	eR = eQ + bb<<3
	uw = base.B2i32(ca == 2)
	if ca == 2 {
		bc = eR
		bd = eQ
		bo = uw
		be = ca
		goto d
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(a6+2))))
	ph = cz - 48
	hb = base.B2i32(uint32(ph&255) < 10)
	if hb == 0 {
		goto eo
	}
	hc = ph
ep:
	pi = eR<<3 + hc
	uz = base.B2i32(uint32(hc) < 8)
	if uint32(hc) < 8 {
		goto eq
	}
	pj = eR
er:
	bc = pj
	bd = uz
	bo = pi
	be = hb
d:
	uA = base.B2i32(uint32(bc) < 128)
	if uint32(bc) < 128 {
		i = aH
		j = aT
		k = O
		l = P
		G = a6
		n = uA
		H = bd
		o = bo
		p = be
		q = J
		f = c
		r = Q
		e = d
		s = g
		t = I
		u = h
		v = K
		w = R
		x = S
		y = T
		z = U
		A = L
		B = V
		C = W
		D = X
		E = N
		F = Y
		goto a
	}
	pk = bd
	pl = be
	goto ef
eg:
	ut = base.B2i32(uint32((cy-97)&255) < 6)
	if uint32((cy-97)&255) < 6 {
		bc = g9
		bd = bn
		bo = ut
		be = cy
		goto d
	}
	uu = base.B2i32(5 < uint32((cy-65)&255))
	if 5 < uint32((cy-65)&255) {
		bc = g9
		bd = bn
		bo = uu
		be = cy
		goto d
	}
	bb = cy - 55
	goto eh
ei:
	ca = 0
	goto ej
ek:
	bc = bb
	bd = bn
	bo = bb
	be = ca
	goto d
el:
	pf = base.B2i32(6 <= uint32((ha-97)&255))
	if pf == 0 {
		goto es
	}
	pg = base.B2i32(uint32((ha-65)&255) < 6)
	if pg == 0 {
		goto et
	}
	eQ = ha - 55
	goto em
es:
	bc = bb
	bd = pf
	bo = bb
	be = ca
	goto d
et:
	bc = bb
	bd = pg
	bo = bb
	be = ca
	goto d
en:
	bc = bb
	bd = eQ
	bo = bb
	be = ca
	goto d
eo:
	ux = base.B2i32(uint32((cz-97)&255) < 6)
	if uint32((cz-97)&255) < 6 {
		bc = eR
		bd = ux
		bo = cz
		be = hb
		goto d
	}
	uy = base.B2i32(6 <= uint32((cz-65)&255))
	if 6 <= uint32((cz-65)&255) {
		bc = eR
		bd = uy
		bo = cz
		be = hb
		goto d
	}
	hc = cz - 55
	goto ep
eq:
	pj = pi
	goto er
aN:
	if hd != 0 {
		po = hd
		goto aS
	}
	hg = c + 28
	goto aO
aP:
	m.StepsLeft = b - 1
	uD = Fn9547(m, aH, hg)
	a = m.M
	b = m.StepsLeft
	uE = m.G1
	if uE == 1 {
		Z = aH
		aa = aT
		ab = O
		ac = P
		ad = hg
		ae = aN
		af = he
		ag = a7
		ah = hf
		ai = J
		aj = c
		ak = d
		al = g
		am = I
		an = h
		ao = K
		ap = R
		aq = S
		ar = T
		as = U
		at = L
		au = V
		av = W
		aw = X
		ax = N
		ay = Y
		az = 5
		goto b
	}
	hh = uD
	goto aQ
aR:
	if 0 <= hh {
		i = aH
		j = aT
		k = O
		l = P
		G = hh
		n = aN
		H = he
		o = a7
		p = hf
		q = J
		f = c
		r = Q
		e = d
		s = g
		t = I
		u = h
		v = K
		w = R
		x = S
		y = T
		z = U
		A = L
		B = V
		C = W
		D = X
		E = N
		F = Y
		goto a
	}
	aL = 0
	aM = c
	goto c
aT:
	pp = po
	goto aU
aW:
	hi = c + 28
	bp = kD
	goto aX
aY:
	m.StepsLeft = b - 1
	uJ = Fn9547(m, aH, hi)
	a = m.M
	b = m.StepsLeft
	uK = m.G1
	if uK == 1 {
		Z = aH
		aa = aT
		ab = O
		ac = P
		ad = hi
		ae = aN
		af = bp
		ag = a7
		ah = kE
		ai = J
		aj = c
		ak = d
		al = g
		am = I
		an = h
		ao = K
		ap = R
		aq = S
		ar = T
		as = U
		at = L
		au = V
		av = W
		aw = X
		ax = N
		ay = Y
		az = 6
		goto b
	}
	hj = uJ
	goto aZ
a0:
	if hj < 0 {
		sz = J
		sA = c
		goto dY
	}
	pr = c + 32 + bp
	*(*uint8)(unsafe.Add(a, uint32(pr))) = uint8(hj)
	kF = base.B2i32(bp != 7)
	kG = pr
	goto a1
a2:
	if kF != 0 {
		cA = bp + 1
		hk = c + 32
		goto a3
	}
	bq = 8
	kH = kG
	goto q
a4:
	m.StepsLeft = b - 1
	uO = Fn9231(m, aN, hk, cA)
	a = m.M
	b = m.StepsLeft
	uP = m.G1
	if uP == 1 {
		Z = aH
		aa = aT
		ab = O
		ac = P
		ad = cA
		ae = aN
		af = bp
		ag = a7
		ah = hk
		ai = J
		aj = c
		ak = d
		al = g
		am = I
		an = h
		ao = K
		ap = R
		aq = S
		ar = T
		as = U
		at = L
		au = V
		av = W
		aw = X
		ax = N
		ay = Y
		az = 7
		goto b
	}
	hl = uO
	goto a5
a6:
	if hl != 0 {
		bq = cA
		kH = hl
		goto q
	}
	hm = c + 32
	goto a7
a8:
	m.StepsLeft = b - 1
	uS = Fn9233(m, aN, hm, cA)
	a = m.M
	b = m.StepsLeft
	uT = m.G1
	if uT == 1 {
		Z = aH
		aa = aT
		ab = O
		ac = P
		ad = cA
		ae = aN
		af = bp
		ag = a7
		ah = hm
		ai = J
		aj = c
		ak = d
		al = g
		am = I
		an = h
		ao = K
		ap = R
		aq = S
		ar = T
		as = U
		at = L
		au = V
		av = W
		aw = X
		ax = N
		ay = Y
		az = 8
		goto b
	}
	hn = uS
	goto a9
ba:
	ps = uU
	goto bb
bc:
	ho = kH
	goto bd
be:
	m.StepsLeft = b - 1
	uX = Fn9231(m, aN, ho, bq)
	a = m.M
	b = m.StepsLeft
	uY = m.G1
	if uY == 1 {
		Z = aH
		aa = aT
		ab = O
		ac = P
		ad = bq
		ae = aN
		af = bp
		ag = a7
		ah = ho
		ai = J
		aj = c
		ak = d
		al = g
		am = I
		an = h
		ao = K
		ap = R
		aq = S
		ar = T
		as = U
		at = L
		au = V
		av = W
		aw = X
		ax = N
		ay = Y
		az = 9
		goto b
	}
	hp = uX
	goto bf
bg:
	if hp != 0 {
		do = hp
		goto r
	}
	hq = c + 32
	goto bh
bi:
	m.StepsLeft = b - 1
	u1 = Fn9233(m, aN, hq, bq)
	a = m.M
	b = m.StepsLeft
	u2 = m.G1
	if u2 == 1 {
		Z = aH
		aa = aT
		ab = O
		ac = P
		ad = bq
		ae = aN
		af = bp
		ag = a7
		ah = hq
		ai = J
		aj = c
		ak = d
		al = g
		am = I
		an = h
		ao = K
		ap = R
		aq = S
		ar = T
		as = U
		at = L
		au = V
		av = W
		aw = X
		ax = N
		ay = Y
		az = 10
		goto b
	}
	eS = u1
	goto bj
bk:
	if eS != 0 {
		do = eS
		goto r
	}
	kb = aH
	nY = aT
	nZ = O
	n0 = P
	n1 = bq
	n2 = aN
	kc = 155
	n3 = a7
	n4 = eS
	kd = J
	ke = c
	n5 = Q
	n6 = d
	n7 = g
	n8 = I
	n9 = h
	oa = K
	ob = R
	oc = S
	od = T
	oe = U
	of = L
	og = V
	oh = W
	oi = X
	oj = N
	ok = Y
	goto y
bl:
	if bp == 0 {
		goto eu
	}
ev:
	eT = *(*int32)(unsafe.Add(a, uint32(h)))
	if eT == 0 {
		goto ew
	}
	pu = base.B2i32(aN == eT)
	if aN == eT {
		bD = aH
		bS = aT
		bT = O
		bU = P
		eG = bq
		nr = pu
		ns = eT
		dQ = a7
		gm = do
		bV = J
		a3 = c
		bW = Q
		bX = d
		bY = g
		bj = I
		bZ = h
		bk = K
		by = R
		b0 = S
		bE = T
		bF = U
		b1 = L
		b2 = V
		b3 = W
		b4 = X
		b5 = N
		b6 = Y
		goto w
	}
	kb = aH
	nY = aT
	nZ = O
	n0 = P
	n1 = bq
	n2 = pu
	kc = 248
	n3 = a7
	n4 = do
	kd = J
	ke = c
	n5 = Q
	n6 = d
	n7 = g
	n8 = I
	n9 = h
	oa = K
	ob = R
	oc = S
	od = T
	oe = U
	of = L
	og = V
	oh = W
	oi = X
	oj = N
	ok = Y
	goto y
eu:
	pt = int32(*(*int8)(unsafe.Add(a, uint32(c)+32)))
	u5 = base.B2i32(0 <= pt)
	if 0 <= pt {
		i = aH
		j = aT
		k = O
		l = P
		G = bq
		n = aN
		H = u5
		o = a7
		p = do
		q = J
		f = c
		r = Q
		e = d
		s = g
		t = I
		u = h
		v = K
		w = R
		x = S
		y = T
		z = U
		A = L
		B = V
		C = W
		D = X
		E = N
		F = Y
		goto a
	}
	goto ev
ew:
	*(*int32)(unsafe.Add(a, uint32(h))) = aN
	bD = aH
	bS = aT
	bT = O
	bU = P
	eG = bq
	nr = aN
	ns = eT
	dQ = a7
	gm = do
	bV = J
	a3 = c
	bW = Q
	bX = d
	bY = g
	bj = I
	bZ = h
	bk = K
	by = R
	b0 = S
	bE = T
	bF = U
	b1 = L
	b2 = V
	b3 = W
	b4 = X
	b5 = N
	b6 = Y
	goto w
bn:
	hs = pv
	goto bo
bp:
	if hs != 0 {
		cB = aH
		dX = aT
		cb = hr
		goto bu
	}
	kK = *(*int32)(unsafe.Add(a, uint32(aH)))
	u8 = *(*int32)(unsafe.Add(a, uint32(kK+20)))
	u9 = *(*int32)(unsafe.Add(a, uint32(kK+24)))
	ht = u8
	hu = u9
	hv = kK
	goto bq
br:
	m.StepsLeft = b - 1
	Fn9542(m, hv, ht, hu, 16889097, 25)
	a = m.M
	b = m.StepsLeft
	vb = m.G1
	if vb == 1 {
		Z = ht
		aa = hu
		ab = O
		ac = P
		ad = dp
		ae = hs
		af = hv
		ag = kI
		ah = kJ
		ai = J
		aj = c
		ak = d
		al = g
		am = I
		an = h
		ao = K
		ap = R
		aq = S
		ar = T
		as = U
		at = L
		au = V
		av = W
		aw = X
		ax = N
		ay = Y
		az = 11
		goto b
	}
	goto bs
bt:
	aL = 0
	aM = c
	goto c
bv:
	pw = dp - 1
	px = *(*int32)(unsafe.Add(a, uint32(I)))
	hw = px
	dY = pw
	dq = pw - px
	goto bw
bx:
	m.StepsLeft = b - 1
	Fn9186(m, K, hw, dq)
	a = m.M
	b = m.StepsLeft
	vf = m.G1
	if vf == 1 {
		Z = cB
		aa = dX
		ab = O
		ac = P
		ad = dp
		ae = hw
		af = cb
		ag = dY
		ah = dq
		ai = J
		aj = c
		ak = d
		al = g
		am = I
		an = h
		ao = K
		ap = R
		aq = S
		ar = T
		as = U
		at = L
		au = V
		av = W
		aw = X
		ax = N
		ay = Y
		az = 12
		goto b
	}
	goto by
bz:
	*(*int32)(unsafe.Add(a, uint32(I))) = dY
	vh = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	eU = base.B2i32(vh != 123)
	goto bA
bB:
	if eU != 0 {
		e1 = O
		e2 = P
		e3 = dp
		e4 = dq
		e5 = J
		bH = c
		e6 = Q
		dv = d
		e7 = g
		e8 = I
		e9 = h
		fa = K
		fb = R
		fc = S
		fd = T
		fe = U
		ff = L
		fg = V
		fh = W
		fi = X
		fj = N
		fk = Y
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dp + 2
	hx = c + 28
	goto bC
bD:
	bA = 0
	vk = m.G1
	if vk == 2 {
		goto ex
	}
	py = bA
	pz = bA
	pA = bA
	pB = bA
	eV = cB
	pC = bA
	pD = bA
	kL = hx
	pE = bA
	pF = bA
	pG = bA
	pH = bA
ey:
	vB = m.G1
	if vB == 2 {
		goto ez
	}
	dr = bA
eA:
	vI = m.G1
	if vI == 0 {
		goto eB
	}
	pI = py
	pJ = pz
	pK = pB
	hA = pE
	pL = pF
	hB = pH
eC:
	a4 = pI
	hC = pJ
	hD = pA
	a5 = pK
	ds = eV
	hE = pC
	hF = pD
	bs = kL
	eW = pL
	hG = pG
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vM = m.G1
	if vM == 0 {
		goto eD
	}
	pN = hC
	eX = hD
	kS = hE
	kT = hG
eE:
	vO = m.G1
	if vO == 0 {
		goto eF
	}
	kU = pN
	kV = eX
	hI = ds
	kW = kS
	kX = hF
	kY = kT
eG:
	vS = m.G1
	pV = 0
	if base.B2i32(vS == pV)|base.B2i32(dr == pV) != 0 {
		goto eH
	}
eI:
	pW = 0
	vU = m.G1
	if vU == pW {
		ed = pW
		goto e
	}
	cC = kU
	pX = kV
	hJ = hI
	cD = kW
	bf = kX
	cE = kY
eJ:
	vV = m.G1
	if vV != 0 {
		goto eK
	}
	hK = base.B2i32(1114111 < uint32(bf))
eL:
	vW = m.G1
	if vW == 0 {
		goto eM
	}
	kZ = hK
	hL = hJ
eN:
	vY = m.G1
	if base.B2i32(vY == 0)|base.B2i32(dr == 1) != 0 {
		goto eO
	}
eP:
	p1 = 0
	v0 = m.G1
	if v0 == p1 {
		ed = p1
		goto e
	}
	p2 = kZ
	du = hL
eQ:
	v1 = m.G1
	v2 = m.G1
	if v2 != 0 {
		goto eR
	}
	d2 = base.B2i32(127 < uint32(bf))
eS:
	if d2 != 0 {
		goto eT
	}
	p3 = 1
eU:
	if p3 != 0 {
		goto eV
	}
eW:
	v6 = m.G1
	if v6 == 0 {
		goto eX
	}
	k1 = d2
	hM = du
eY:
	v8 = m.G1
	if base.B2i32(v8 == 0)|base.B2i32(dr == 3) != 0 {
		goto eZ
	}
e0:
	p5 = 0
	wa = m.G1
	if wa == p5 {
		ed = p5
		goto e
	}
	k2 = cC
	k3 = k1
	hN = hM
	k4 = cD
	k5 = bf
	k6 = cE
e1:
	wb = m.G1
	if wb != 0 {
		goto e2
	}
	hO = base.B2i32(a4 == a5) | eW
e3:
	wc = m.G1
	if wc == 0 {
		goto e4
	}
	hP = a4
	k8 = hO
	hQ = hN
	hR = bs
e5:
	wf = m.G1
	if base.B2i32(wf == 0)|base.B2i32(dr == 4) != 0 {
		goto e6
	}
e7:
	p9 = 0
	wh = m.G1
	if wh == p9 {
		ed = p9
		goto e
	}
	k9 = hP
	qa = k8
	qb = hQ
	la = hR
e8:
	wi = m.G1
	if wi == 0 {
		goto e9
	}
	hS = k9
	hT = k2
	hU = k3
	hV = qa
	hW = qb
	hX = k4
	e0 = k5
	hY = la
	hZ = k6
z:
	wj = m.G1
	if base.B2i32(wj == 0)|base.B2i32(dr == 5) != 0 {
		goto fa
	}
	qd = hU
fb:
	qe = hS
	qf = hT
	h0 = qd
	cd = hV
	h1 = hW
	h2 = hX
	h3 = e0
	h4 = hY
	h5 = hZ
fc:
	wm = m.G1
	if wm == 0 {
		goto fd
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	wz = m.G1
	if wz == 1 {
		Z = cB
		aa = dX
		ab = O
		ac = P
		ad = hx
		ae = eU
		af = cb
		ag = dY
		ah = dq
		ai = J
		aj = c
		ak = d
		al = g
		am = I
		an = h
		ao = K
		ap = R
		aq = S
		ar = T
		as = U
		at = L
		au = V
		av = W
		aw = X
		ax = N
		ay = Y
		az = 13
		goto b
	}
	h8 = ed
	goto bE
ex:
	vl = m.G2
	vm = m.G2
	vn = *(*int32)(unsafe.Add(a, uint32(vm)))
	*(*int32)(unsafe.Add(a, uint32(vl))) = vn - 48
	vo = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(vo)))
	vp = *(*int32)(unsafe.Add(a, uint32(br)))
	vq = *(*int32)(unsafe.Add(a, uint32(br)+12))
	vr = *(*int32)(unsafe.Add(a, uint32(br)+16))
	vs = *(*int32)(unsafe.Add(a, uint32(br)+20))
	vt = *(*int32)(unsafe.Add(a, uint32(br)+24))
	vu = *(*int32)(unsafe.Add(a, uint32(br)+28))
	vv = *(*int32)(unsafe.Add(a, uint32(br)+32))
	vw = *(*int32)(unsafe.Add(a, uint32(br)+36))
	vx = *(*int32)(unsafe.Add(a, uint32(br)+40))
	vy = *(*int32)(unsafe.Add(a, uint32(br)+44))
	vz = *(*int32)(unsafe.Add(a, uint32(br)+4))
	vA = *(*int32)(unsafe.Add(a, uint32(br)+8))
	py = vA
	pz = vq
	pA = vs
	pB = vr
	eV = vp
	pC = vt
	pD = vu
	kL = vz
	pE = vy
	pF = vv
	pG = vw
	pH = vx
	goto ey
f:
	wq = m.G2
	wr = *(*int32)(unsafe.Add(a, uint32(wq)))
	*(*int32)(unsafe.Add(a, uint32(wr))) = ec
	ws = m.G2
	wt = m.G2
	wu = *(*int32)(unsafe.Add(a, uint32(wt)))
	*(*int32)(unsafe.Add(a, uint32(ws))) = wu + 4
	wv = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(wv)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = d7
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = ea
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = d3
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = d4
	*(*int32)(unsafe.Add(a, uint32(bt)+16)) = d6
	*(*int32)(unsafe.Add(a, uint32(bt)+20)) = d5
	*(*int32)(unsafe.Add(a, uint32(bt)+24)) = d8
	*(*int32)(unsafe.Add(a, uint32(bt)+28)) = d9
	*(*int32)(unsafe.Add(a, uint32(bt)+32)) = eW
	*(*int32)(unsafe.Add(a, uint32(bt)+36)) = eb
	*(*int32)(unsafe.Add(a, uint32(bt)+40)) = hB
	*(*int32)(unsafe.Add(a, uint32(bt)+44)) = hA
	ww = m.G2
	wx = m.G2
	wy = *(*int32)(unsafe.Add(a, uint32(wx)))
	*(*int32)(unsafe.Add(a, uint32(ww))) = wy + 48
	ed = 0
	goto e
ez:
	vC = m.G2
	vD = m.G2
	vE = *(*int32)(unsafe.Add(a, uint32(vD)))
	*(*int32)(unsafe.Add(a, uint32(vC))) = vE - 4
	vF = m.G2
	vG = *(*int32)(unsafe.Add(a, uint32(vF)))
	vH = *(*int32)(unsafe.Add(a, uint32(vG)))
	dr = vH
	goto eA
eB:
	hy = *(*int32)(unsafe.Add(a, uint32(kL)))
	dZ = *(*int32)(unsafe.Add(a, uint32(eV+4)))
	vJ = base.B2i32(uint32(dZ) <= uint32(hy))
	if uint32(dZ) <= uint32(hy) {
		kO = hy
		kP = vJ
		goto A
	}
	hz = hy
fe:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(hz))))
	if 5 <= uint32(kM-9) {
		goto ff
	}
fg:
	kN = hz + 1
	vL = base.B2i32(dZ != kN)
	if dZ != kN {
		hz = kN
		goto fe
	}
	kO = dZ
	kP = vL
A:
	pI = kO
	pJ = kP
	pK = dZ
	hA = eV + 12
	pL = 1
	hB = eV + 20
	goto eC
ff:
	vK = base.B2i32(kM != 32)
	if kM != 32 {
		kO = hz
		kP = vK
		goto A
	}
	goto fg
eD:
	kQ = a5 - a4
	vN = base.B2i32(uint32(a5) < uint32(kQ))
	kR = 0
	if uint32(a5) < uint32(kQ) {
		goto fh
	}
	pM = kQ
fi:
	pN = vN
	eX = pM
	kS = kR
	kT = kR
	goto eE
fh:
	pM = kR
	goto fi
eF:
	eY = kS
	dt = kT
fj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d0 = dt + 1
	vP = base.B2i32(d0 == 0)
	if d0 == 0 {
		pS = dt
		pT = eX
		pU = vP
		goto fk
	}
	pO = base.B2i32(dt != eX)
	if pO == 0 {
		goto fl
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(a4+dt))))
	pP = d1 - 48
	if uint32(pP&255) <= 9 {
		hH = pP
		goto B
	}
	if uint32((d1-97)&255) <= 5 {
		goto fm
	}
	if 5 < uint32((d1-65)&255) {
		cc = dt
		eZ = d1
		goto C
	}
	hH = d1 - 55
B:
	pQ = eY<<4 + hH
	if uint32(hH) < 16 {
		eY = pQ
		dt = d0
		goto fj
	}
	cc = dt
	eZ = pQ
C:
	vQ = base.B2i32(cc == 0)
	if cc == 0 {
		k2 = cc
		k3 = vQ
		hN = ds
		k4 = eZ
		k5 = eY
		k6 = d0
		goto e1
	}
	pR = base.B2i32(uint32(cc) < 7)
	if uint32(cc) < 7 {
		cC = cc
		pX = pR
		hJ = ds
		cD = eZ
		bf = eY
		cE = d0
		goto eJ
	}
	pS = cc
	pT = pR
	pU = eZ
fk:
	vR = *(*int32)(unsafe.Add(a, uint32(ds)))
	kU = pS
	kV = pT
	hI = vR
	kW = pU
	kX = eY
	kY = d0
	goto eG
fl:
	cc = eX
	eZ = pO
	goto C
fm:
	hH = d1 - 87
	goto B
eH:
	m.StepsLeft = b - 1
	Fn9537(m, hI, 251)
	a = m.M
	b = m.StepsLeft
	vT = m.G1
	if vT == 1 {
		d3 = a4
		d4 = kU
		d5 = kV
		d6 = a5
		d7 = hI
		d8 = kW
		d9 = kX
		ea = bs
		eb = kY
		ec = 0
		goto f
	}
	goto eI
eK:
	hK = pX
	goto eL
eM:
	if hK == 0 {
		goto fn
	}
	pZ = hK
fo:
	vX = *(*int32)(unsafe.Add(a, uint32(hJ)))
	kZ = pZ
	hL = vX
	goto eN
fn:
	pY = base.B2i32(bf&-2048 != 55296)
	if bf&-2048 != 55296 {
		p2 = pY
		du = hJ
		goto eQ
	}
	pZ = pY
	goto fo
eO:
	m.StepsLeft = b - 1
	Fn9537(m, hL, 251)
	a = m.M
	b = m.StepsLeft
	p0 = 1
	vZ = m.G1
	if vZ == p0 {
		d3 = a4
		d4 = cC
		d5 = kZ
		d6 = a5
		d7 = hL
		d8 = cD
		d9 = bf
		ea = bs
		eb = cE
		ec = p0
		goto f
	}
	goto eP
eR:
	d2 = p2
	goto eS
eT:
	p3 = v1
	goto eU
eV:
	v3 = m.G1
	if base.B2i32(v3 == 0)|base.B2i32(dr == 2) != 0 {
		goto fp
	}
fq:
	v5 = m.G1
	if v5 == 0 {
		qe = a4
		qf = cC
		h0 = d2
		cd = a5
		h1 = du
		h2 = cD
		h3 = bf
		h4 = bs
		h5 = cE
		goto fc
	}
	goto eW
fp:
	m.StepsLeft = b - 1
	Fn9188(m, hB, bf)
	a = m.M
	b = m.StepsLeft
	v4 = m.G1
	if v4 == 1 {
		d3 = a4
		d4 = cC
		d5 = d2
		d6 = a5
		d7 = du
		d8 = cD
		d9 = bf
		ea = bs
		eb = cE
		ec = 2
		goto f
	}
	goto fq
eX:
	k0 = *(*int32)(unsafe.Add(a, uint32(hA)))
	if k0 == 0 {
		goto fr
	}
	p4 = base.B2i32(k0 == 18097328)
	if k0 == 18097328 {
		hS = a4
		hT = cC
		hU = p4
		hV = a5
		hW = du
		hX = cD
		e0 = bf
		hY = bs
		hZ = cE
		goto z
	}
	v7 = *(*int32)(unsafe.Add(a, uint32(du)))
	k1 = p4
	hM = v7
	goto eY
fr:
	*(*int32)(unsafe.Add(a, uint32(hA))) = 18097328
	hS = a4
	hT = cC
	hU = d2
	hV = a5
	hW = du
	hX = cD
	e0 = bf
	hY = bs
	hZ = cE
	goto z
eZ:
	m.StepsLeft = b - 1
	Fn9537(m, hM, 257)
	a = m.M
	b = m.StepsLeft
	v9 = m.G1
	if v9 == 1 {
		d3 = a4
		d4 = cC
		d5 = k1
		d6 = a5
		d7 = hM
		d8 = cD
		d9 = bf
		ea = bs
		eb = cE
		ec = 3
		goto f
	}
	goto e0
e2:
	hO = a5
	goto e3
e4:
	if hO == 0 {
		goto fs
	}
	p8 = hO
ft:
	k7 = *(*int32)(unsafe.Add(a, uint32(hN)))
	wd = *(*int32)(unsafe.Add(a, uint32(k7+20)))
	we = *(*int32)(unsafe.Add(a, uint32(k7+24)))
	hP = k7
	k8 = p8
	hQ = we
	hR = wd
	goto e5
fs:
	p6 = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	p7 = base.B2i32(p6 == 125)
	if p6 == 125 {
		k9 = a4
		qa = p7
		qb = hN
		la = bs
		goto e8
	}
	p8 = p7
	goto ft
e6:
	m.StepsLeft = b - 1
	Fn9542(m, hP, hR, hQ, 16786813, 20)
	a = m.M
	b = m.StepsLeft
	wg = m.G1
	if wg == 1 {
		d3 = hP
		d4 = k2
		d5 = k3
		d6 = k8
		d7 = hQ
		d8 = k4
		d9 = k5
		ea = hR
		eb = k6
		ec = 4
		goto f
	}
	goto e7
e9:
	qc = 1
	*(*int32)(unsafe.Add(a, uint32(la))) = k9 + qc
	ed = qc
	goto e
fa:
	m.StepsLeft = b - 1
	wk = Fn9194(m, hB, e0)
	a = m.M
	b = m.StepsLeft
	wl = m.G1
	if wl == 1 {
		d3 = hS
		d4 = hT
		d5 = hU
		d6 = hV
		d7 = hW
		d8 = hX
		d9 = e0
		ea = hY
		eb = hZ
		ec = 5
		goto f
	}
	qd = wk
	goto fb
fd:
	lb = 0
	h6 = qe + qf
	wn = base.B2i32(uint32(cd) <= uint32(h6))
	if uint32(cd) <= uint32(h6) {
		a4 = h6
		hC = wn
		hD = h0
		a5 = cd
		ds = h1
		hE = h2
		hF = h3
		bs = h4
		eW = lb
		hG = h5
		goto o
	}
	h7 = h6
fu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(h7))))
	if 5 <= uint32(lc-9) {
		goto fv
	}
fw:
	ld = h7 + 1
	wp = base.B2i32(uint32(ld) < uint32(cd))
	if uint32(ld) < uint32(cd) {
		h7 = ld
		goto fu
	}
	a4 = cd
	hC = wp
	hD = h0
	a5 = cd
	ds = h1
	hE = h2
	hF = h3
	bs = h4
	eW = lb
	hG = h5
	goto o
fv:
	wo = base.B2i32(lc != 32)
	if lc != 32 {
		a4 = h7
		hC = wo
		hD = h0
		a5 = cd
		ds = h1
		hE = h2
		hF = h3
		bs = h4
		eW = lb
		hG = h5
		goto o
	}
	goto fw
bF:
	if h8 != 0 {
		qz = cB
		qA = dX
		qB = O
		qC = P
		qD = h8
		qE = eU
		qF = cb
		qG = dY
		qH = dq
		qI = J
		lk = c
		qJ = Q
		qK = d
		qL = g
		qM = I
		qN = h
		qO = K
		qP = R
		qQ = S
		qR = T
		qS = U
		qT = L
		qU = V
		qV = W
		qW = X
		qX = N
		qY = Y
		goto bU
	}
	aL = 0
	aM = c
	goto c
bH:
	qg = 4
	qh = bH + 40
	qi = 0
	qj = dv - cb
	if uint32(qj) <= uint32(dv) {
		goto fx
	}
	le = qi
fy:
	fl = 0
	lf = qi
fz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fl == qg {
		qn = qg
		goto fA
	}
	if fl == le {
		goto fB
	}
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(cb+fl))))
	qk = fm - 48
	if uint32(qk&255) <= 9 {
		h9 = qk
		goto D
	}
	if uint32((fm-97)&255) <= 5 {
		goto fC
	}
	if 6 <= uint32((fm-65)&255) {
		goto fD
	}
	ql = fm - 55
fE:
	h9 = ql
D:
	qm = fl + 1
	if uint32(h9) < 16 {
		fl = qm
		lf = h9 + lf<<4
		goto fz
	}
	qn = qm - 1
fA:
	*(*int32)(unsafe.Add(a, uint32(qh))) = qn
fF:
	wC = *(*int32)(unsafe.Add(a, uint32(bH)+40))
	ee = lf
	ef = base.B2i32(wC == 4)
	goto bI
fx:
	le = qj
	goto fy
fB:
	*(*int32)(unsafe.Add(a, uint32(qh))) = le
	goto fF
fC:
	h9 = fm - 87
	goto D
fD:
	ql = -1
	goto fE
bJ:
	if ef != 0 {
		fn = cB
		id = dX
		qo = cb
		goto bO
	}
	lg = *(*int32)(unsafe.Add(a, uint32(cB)))
	wE = *(*int32)(unsafe.Add(a, uint32(lg+20)))
	wF = *(*int32)(unsafe.Add(a, uint32(lg+24)))
	ia = wE
	ib = wF
	ic = lg
	goto bK
bL:
	m.StepsLeft = b - 1
	Fn9542(m, ic, ia, ib, 16875605, 22)
	a = m.M
	b = m.StepsLeft
	wH = m.G1
	if wH == 1 {
		Z = ia
		aa = ib
		ab = e1
		ac = e2
		ad = e3
		ae = ee
		af = ic
		ag = ef
		ah = e4
		ai = e5
		aj = bH
		ak = dv
		al = e7
		am = e8
		an = e9
		ao = fa
		ap = fb
		aq = fc
		ar = fd
		as = fe
		at = ff
		au = fg
		av = fh
		aw = fi
		ax = fj
		ay = fk
		az = 14
		goto b
	}
	goto bM
bN:
	aL = 0
	aM = bH
	goto c
bP:
	qp = e3 + 5
	*(*int32)(unsafe.Add(a, uint32(bH)+28)) = qp
	ie = qp
	goto bQ
bR:
	lh = 0
	wL = m.G1
	if wL == 2 {
		goto fG
	}
	ih = fn
	ii = lh
	qq = lh
	cF = ee
fH:
	wU = m.G1
	if wU == 2 {
		goto fI
	}
	fo = lh
fJ:
	w1 = m.G1
	if w1 != 0 {
		goto fK
	}
	ij = base.B2i32(1114111 < uint32(cF))
fL:
	w2 = m.G1
	if w2 == 0 {
		goto fM
	}
	ik = ih
	li = ij
fN:
	w4 = m.G1
	qt = 0
	if base.B2i32(w4 == qt)|base.B2i32(fo == qt) != 0 {
		goto fO
	}
fP:
	qu = 0
	w6 = m.G1
	if w6 == qu {
		fq = qu
		goto g
	}
	il = ik
	qv = li
fQ:
	w7 = m.G1
	if w7 != 0 {
		goto fR
	}
	im = base.B2i32(127 < uint32(cF))
fS:
	w8 = m.G1
	if w8 == 0 {
		goto fT
	}
	in = il
fU:
	w9 = m.G1
	if base.B2i32(w9 == 0)|base.B2i32(fo == 1) != 0 {
		goto fV
	}
fW:
	xb = m.G1
	if xb == 0 {
		fq = 1
		goto g
	}
	eg = in
fX:
	xc = m.G1
	if xc == 0 {
		goto fY
	}
	fp = ii
	io = im
fZ:
	xe = m.G1
	if xe == 0 {
		goto f0
	}
	ip = eg
f1:
	xg = m.G1
	if base.B2i32(xg == 0)|base.B2i32(fo == 2) != 0 {
		goto f2
	}
f3:
	qy = 0
	xi = m.G1
	if xi == qy {
		fq = qy
		goto g
	}
	iq = ip
E:
	xj = m.G1
	if xj != 0 {
		goto f4
	}
	lj = iq + 20
f5:
	xk = m.G1
	if base.B2i32(xk == 0)|base.B2i32(fo == 3) != 0 {
		goto f6
	}
f7:
	xn = m.G1
	if xn == 0 {
		fq = 1
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	xx = m.G1
	if xx == 1 {
		Z = fn
		aa = id
		ab = e1
		ac = e2
		ad = e3
		ae = ee
		af = ie
		ag = ef
		ah = e4
		ai = e5
		aj = bH
		ak = dv
		al = e7
		am = e8
		an = e9
		ao = fa
		ap = fb
		aq = fc
		ar = fd
		as = fe
		at = ff
		au = fg
		av = fh
		aw = fi
		ax = fj
		ay = fk
		az = 15
		goto b
	}
	iw = fq
	goto bS
fG:
	wM = m.G2
	wN = m.G2
	wO = *(*int32)(unsafe.Add(a, uint32(wN)))
	*(*int32)(unsafe.Add(a, uint32(wM))) = wO - 16
	wP = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(wP)))
	wQ = *(*int32)(unsafe.Add(a, uint32(ig)))
	wR = *(*int32)(unsafe.Add(a, uint32(ig)+4))
	wS = *(*int32)(unsafe.Add(a, uint32(ig)+8))
	wT = *(*int32)(unsafe.Add(a, uint32(ig)+12))
	ih = wQ
	ii = wT
	qq = wS
	cF = wR
	goto fH
j:
	xo = m.G2
	xp = *(*int32)(unsafe.Add(a, uint32(xo)))
	*(*int32)(unsafe.Add(a, uint32(xp))) = iu
	xq = m.G2
	xr = m.G2
	xs = *(*int32)(unsafe.Add(a, uint32(xr)))
	*(*int32)(unsafe.Add(a, uint32(xq))) = xs + 4
	xt = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(xt)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ir
	*(*int32)(unsafe.Add(a, uint32(iv)+4)) = cF
	*(*int32)(unsafe.Add(a, uint32(iv)+8)) = it
	*(*int32)(unsafe.Add(a, uint32(iv)+12)) = is
	xu = m.G2
	xv = m.G2
	xw = *(*int32)(unsafe.Add(a, uint32(xv)))
	*(*int32)(unsafe.Add(a, uint32(xu))) = xw + 16
	fq = 0
	goto g
fI:
	wV = m.G2
	wW = m.G2
	wX = *(*int32)(unsafe.Add(a, uint32(wW)))
	*(*int32)(unsafe.Add(a, uint32(wV))) = wX - 4
	wY = m.G2
	wZ = *(*int32)(unsafe.Add(a, uint32(wY)))
	w0 = *(*int32)(unsafe.Add(a, uint32(wZ)))
	fo = w0
	goto fJ
fK:
	ij = qq
	goto fL
fM:
	if ij == 0 {
		goto f8
	}
	qs = ij
f9:
	w3 = *(*int32)(unsafe.Add(a, uint32(ih)))
	ik = w3
	li = qs
	goto fN
f8:
	qr = base.B2i32(cF&-2048 != 55296)
	if cF&-2048 != 55296 {
		il = ih
		qv = qr
		goto fQ
	}
	qs = qr
	goto f9
fO:
	m.StepsLeft = b - 1
	Fn9537(m, ik, 251)
	a = m.M
	b = m.StepsLeft
	w5 = m.G1
	if w5 == 1 {
		ir = ik
		is = ii
		it = li
		iu = 0
		goto j
	}
	goto fP
fR:
	im = qv
	goto fS
fT:
	if im != 0 {
		eg = il
		goto fX
	}
	in = il + 20
	goto fU
fV:
	m.StepsLeft = b - 1
	Fn9188(m, in, cF)
	a = m.M
	b = m.StepsLeft
	qw = 1
	xa = m.G1
	if xa == qw {
		ir = in
		is = ii
		it = im
		iu = qw
		goto j
	}
	goto fW
fY:
	qx = eg + 12
	xd = *(*int32)(unsafe.Add(a, uint32(qx)))
	fp = xd
	io = qx
	goto fZ
f0:
	if fp == 0 {
		goto ga
	}
	if fp == 18097328 {
		iq = eg
		goto E
	}
	xf = *(*int32)(unsafe.Add(a, uint32(eg)))
	ip = xf
	goto f1
ga:
	*(*int32)(unsafe.Add(a, uint32(io))) = 18097328
	iq = eg
	goto E
f2:
	m.StepsLeft = b - 1
	Fn9537(m, ip, 257)
	a = m.M
	b = m.StepsLeft
	xh = m.G1
	if xh == 1 {
		ir = ip
		is = fp
		it = io
		iu = 2
		goto j
	}
	goto f3
f4:
	lj = iq
	goto f5
f6:
	m.StepsLeft = b - 1
	xl = Fn9194(m, lj, cF)
	a = m.M
	b = m.StepsLeft
	xm = m.G1
	if xm == 1 {
		ir = lj
		is = fp
		it = io
		iu = 3
		goto j
	}
	goto f7
bT:
	if iw != 0 {
		ce = fn
		cG = id
		cH = e1
		cI = e2
		q0 = iw
		q1 = ee
		ix = ie
		q2 = ef
		q3 = e4
		cJ = e5
		bg = bH
		cK = e6
		cL = dv
		cM = e7
		cf = e8
		cN = e9
		cg = fa
		bI = fb
		cO = fc
		ch = fd
		ci = fe
		cP = ff
		cQ = fg
		cR = fh
		cS = fi
		cT = fj
		cU = fk
		goto bX
	}
	aL = 0
	aM = bH
	goto c
bV:
	xA = *(*int32)(unsafe.Add(a, uint32(lk)+28))
	qZ = xA
	goto bW
bY:
	xC = 1
	*(*uint8)(unsafe.Add(a, uint32(ch))) = uint8(xC)
	*(*int32)(unsafe.Add(a, uint32(cf))) = ix
	bh = *(*int32)(unsafe.Add(a, uint32(cg)))
	q4 = *(*int32)(unsafe.Add(a, uint32(ce)))
	xD = *(*int32)(unsafe.Add(a, uint32(q4+4)))
	bi = ix - xD
	fr = *(*int32)(unsafe.Add(a, uint32(q4)))
	q5 = *(*int32)(unsafe.Add(a, uint32(ci)))
	q6 = 0
	ll = base.B2i32(q5 == q6)
	if ll == q6 {
		goto gb
	}
	rc = base.B2i32(bh == bi)
	if bh == bi {
		i = ce
		j = cG
		k = cH
		l = cI
		G = bh
		n = rc
		H = bi
		o = fr
		p = ll
		q = cJ
		f = bg
		r = cK
		e = cL
		s = cM
		t = cf
		u = cN
		v = cg
		w = bI
		x = cO
		y = ch
		z = ci
		A = cP
		B = cQ
		C = cR
		D = cS
		E = cT
		F = cU
		goto a
	}
	ln = rc
	lo = ll
F:
	*(*int32)(unsafe.Add(a, uint32(bg)+44)) = bi
	*(*int32)(unsafe.Add(a, uint32(bg)+40)) = bh
	Ah = *(*int64)(unsafe.Add(a, uint32(bg)+40))
	*(*int64)(unsafe.Add(a, uint32(bg)+8)) = Ah
	ft = bg + 8
	iz = ln
	iA = bi
	fu = fr
	iB = lo
	goto bZ
gb:
	xE = *(*int32)(unsafe.Add(a, uint32(bI)))
	q7 = xE + q5<<3
	iy = q7 - 8
	if iy == 0 {
		goto gc
	}
	q9 = q7 - 4
	ra = *(*int32)(unsafe.Add(a, uint32(q9)))
	fs = *(*int32)(unsafe.Add(a, uint32(iy)))
	lm = base.B2i32(ra-fs == bi-bh)
	if ra-fs == bi-bh {
		i = ce
		j = cG
		k = cH
		l = cI
		G = bh
		n = fs
		H = bi
		o = fr
		p = lm
		q = cJ
		f = bg
		r = cK
		e = cL
		s = cM
		t = cf
		u = cN
		v = cg
		w = bI
		x = cO
		y = ch
		z = ci
		A = cP
		B = cQ
		C = cR
		D = cS
		E = cT
		F = cU
		goto a
	}
	rb = base.B2i32(bh != fs)
	if bh != fs {
		ln = rb
		lo = lm
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(q9))) = bi
	i = ce
	j = cG
	k = cH
	l = cI
	G = bh
	n = rb
	H = bi
	o = fr
	p = lm
	q = cJ
	f = bg
	r = cK
	e = cL
	s = cM
	t = cf
	u = cN
	v = cg
	w = bI
	x = cO
	y = ch
	z = ci
	A = cP
	B = cQ
	C = cR
	D = cS
	E = cT
	F = cU
	goto a
gc:
	q8 = base.B2i32(bh != bi)
	if bh != bi {
		ln = q8
		lo = iy
		goto F
	}
	i = ce
	j = cG
	k = cH
	l = cI
	G = bh
	n = q8
	H = bi
	o = fr
	p = iy
	q = cJ
	f = bg
	r = cK
	e = cL
	s = cM
	t = cf
	u = cN
	v = cg
	w = bI
	x = cO
	y = ch
	z = ci
	A = cP
	B = cQ
	C = cR
	D = cS
	E = cT
	F = cU
	goto a
b0:
	m.StepsLeft = b - 1
	Fn9533(m, fu, bI, ft)
	a = m.M
	b = m.StepsLeft
	xG = m.G1
	if xG == 1 {
		Z = ce
		aa = cG
		ab = cH
		ac = cI
		ad = ft
		ae = iz
		af = iA
		ag = fu
		ah = iB
		ai = cJ
		aj = bg
		ak = cL
		al = cM
		am = cf
		an = cN
		ao = cg
		ap = bI
		aq = cO
		ar = ch
		as = ci
		at = cP
		au = cQ
		av = cR
		aw = cS
		ax = cT
		ay = cU
		az = 16
		goto b
	}
	goto b1
b3:
	xJ = *(*int32)(unsafe.Add(a, uint32(fv)))
	if xJ != 0 {
		i = iC
		j = iD
		k = iE
		l = iF
		G = iG
		n = iH
		H = iI
		o = iJ
		p = iK
		q = iL
		f = iM
		r = iN
		e = iO
		s = iP
		t = iQ
		u = fv
		v = iR
		w = iS
		x = iT
		y = iU
		z = iV
		A = iW
		B = iX
		C = iY
		D = iZ
		E = i0
		F = fw
		goto a
	}
	xK = 1
	*(*uint8)(unsafe.Add(a, uint32(fw))) = uint8(xK)
	i = iC
	j = iD
	k = iE
	l = iF
	G = iG
	n = iH
	H = iI
	o = iJ
	p = iK
	q = iL
	f = iM
	r = iN
	e = iO
	s = iP
	t = iQ
	u = fv
	v = iR
	w = iS
	x = iT
	y = iU
	z = iV
	A = iW
	B = iX
	C = iY
	D = iZ
	E = i0
	F = fw
	goto a
b5:
	i1 = 0
	xM = base.B2i32(base.B2i32(dx == i1)&fz == i1)
	if base.B2i32(dx == i1)&fz == i1 {
		i = fx
		j = fy
		k = fz
		l = dw
		G = eh
		n = xM
		H = cj
		o = ck
		p = cl
		q = dx
		f = a8
		r = dy
		e = cm
		s = bJ
		t = bK
		u = cn
		v = co
		w = cp
		x = dz
		y = cV
		z = cW
		A = dA
		B = cX
		C = dB
		D = dC
		E = dD
		F = dE
		goto a
	}
	re = *(*int32)(unsafe.Add(a, uint32(bK)))
	i2 = cj - re
	fA = re
	goto b6
b7:
	m.StepsLeft = b - 1
	Fn9186(m, co, fA, i2)
	a = m.M
	b = m.StepsLeft
	xO = m.G1
	if xO == 1 {
		Z = fx
		aa = fy
		ab = i2
		ac = dw
		ad = eh
		ae = fA
		af = cj
		ag = ck
		ah = cl
		ai = dx
		aj = a8
		ak = cm
		al = bJ
		am = bK
		an = cn
		ao = co
		ap = cp
		aq = dz
		ar = cV
		as = cW
		at = dA
		au = cX
		av = dB
		aw = dC
		ax = dD
		ay = dE
		az = 17
		goto b
	}
	goto b8
b9:
	*(*int32)(unsafe.Add(a, uint32(bK))) = cj
	i3 = base.B2i32(uint32(cm) <= uint32(eh))
	goto ca
cb:
	if i3 != 0 {
		ek = fx
		fJ = fy
		lt = i3
		el = eh
		lu = fA
		lv = cj
		goto s
	}
	rf = cj + 2
	rg = cX - cj
	goto cc
ce:
	fC = int32(*(*int8)(unsafe.Add(a, uint32(ej-1))))
	xS = base.B2i32(fC == 10)
	if fC == 10 {
		ek = dF
		fJ = ei
		lt = xS
		el = ej
		lu = fB
		lv = fC
		goto s
	}
	fD = base.B2i32(0 <= fC)
	lp = fC
	goto cf
cg:
	if fD != 0 {
		fF = dF
		fG = ei
		fH = fD
		fI = lp
		goto k
	}
	fE = *(*int32)(unsafe.Add(a, uint32(cn)))
	if fE == 0 {
		goto gd
	}
	rj = base.B2i32(fE == bJ)
	if fE == bJ {
		fF = dF
		fG = ei
		fH = rj
		fI = fE
		goto k
	}
	lq = *(*int32)(unsafe.Add(a, uint32(dF)))
	xU = *(*int32)(unsafe.Add(a, uint32(lq+20)))
	xV = *(*int32)(unsafe.Add(a, uint32(lq+24)))
	i4 = xU
	i5 = xV
	lr = rj
	i6 = lq
	goto ch
gd:
	*(*int32)(unsafe.Add(a, uint32(cn))) = bJ
	fF = dF
	fG = ei
	fH = fD
	fI = fE
	goto k
ci:
	m.StepsLeft = b - 1
	Fn9542(m, i6, i4, i5, 16832267, 35)
	a = m.M
	b = m.StepsLeft
	xX = m.G1
	if xX == 1 {
		Z = i4
		aa = i5
		ab = lr
		ac = dw
		ad = ej
		ae = fB
		af = i6
		ag = ck
		ah = cl
		ai = dx
		aj = a8
		ak = cm
		al = bJ
		am = bK
		an = cn
		ao = co
		ap = cp
		aq = dz
		ar = cV
		as = cW
		at = dA
		au = cX
		av = dB
		aw = dC
		ax = dD
		ay = dE
		az = 18
		goto b
	}
	goto cj
ck:
	aL = 0
	aM = a8
	goto c
cl:
	rk = 1
	rl = ej + rk
	ls = fB - rk
	if ls != 0 {
		dF = fF
		ei = fG
		rh = fH
		ej = rl
		fB = ls
		ri = fI
		goto cd
	}
	rm = rl
	rn = ls
	goto cm
cn:
	ro = rm
	goto co
cp:
	x2 = 1
	*(*uint8)(unsafe.Add(a, uint32(cV))) = uint8(x2)
	*(*int32)(unsafe.Add(a, uint32(bK))) = el
	*(*int32)(unsafe.Add(a, uint32(a8)+28)) = el
	x3 = *(*int32)(unsafe.Add(a, uint32(co)))
	rp = *(*int32)(unsafe.Add(a, uint32(ek)))
	x4 = *(*int32)(unsafe.Add(a, uint32(rp+4)))
	x5 = *(*int32)(unsafe.Add(a, uint32(rp)))
	rq = *(*int32)(unsafe.Add(a, uint32(cW)))
	lw = base.B2i32(rq == 0)
	bB = el - x4
	fK = rq
	bu = x3
	i7 = x5
	goto cq
cr:
	if lw == 0 {
		goto ge
	}
	yb = base.B2i32(bB == bu)
	if bB == bu {
		fN = yb
		em = fK
		en = ck
		eo = cl
		goto i
	}
	lx = fK
	ly = ck
	lz = cl
G:
	*(*int32)(unsafe.Add(a, uint32(a8)+44)) = bB
	*(*int32)(unsafe.Add(a, uint32(a8)+40)) = bu
	Ai = *(*int64)(unsafe.Add(a, uint32(a8)+40))
	*(*int64)(unsafe.Add(a, uint32(a8)+16)) = Ai
	i9 = a8 + 16
	lA = lx
	lB = ly
	lC = lz
	goto cs
ge:
	x7 = *(*int32)(unsafe.Add(a, uint32(cp)))
	i8 = x7 + fK<<3
	rr = i8 - 8
	if rr == 0 {
		goto gf
	}
	fL = bB - bu
	fM = i8 - 4
	rs = *(*int32)(unsafe.Add(a, uint32(fM)))
	dG = *(*int32)(unsafe.Add(a, uint32(rr)))
	x9 = base.B2i32(fL == rs-dG)
	if fL == rs-dG {
		fN = x9
		em = dG
		en = fM
		eo = fL
		goto i
	}
	ya = base.B2i32(dG != bu)
	if dG != bu {
		lx = dG
		ly = fM
		lz = fL
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(fM))) = bB
	fN = ya
	em = dG
	en = fM
	eo = fL
	goto i
gf:
	x8 = base.B2i32(bB != bu)
	if bB != bu {
		lx = i8
		ly = ck
		lz = cl
		goto G
	}
	fN = x8
	em = i8
	en = ck
	eo = cl
	goto i
ct:
	m.StepsLeft = b - 1
	Fn9533(m, i7, cp, i9)
	a = m.M
	b = m.StepsLeft
	yd = m.G1
	if yd == 1 {
		Z = ek
		aa = fJ
		ab = i9
		ac = dw
		ad = bB
		ae = lA
		af = bu
		ag = lB
		ah = lC
		ai = i7
		aj = a8
		ak = cm
		al = bJ
		am = bK
		an = cn
		ao = co
		ap = cp
		aq = dz
		ar = cV
		as = cW
		at = dA
		au = cX
		av = dB
		aw = dC
		ax = dD
		ay = dE
		az = 19
		goto b
	}
	goto cu
cv:
	i = ek
	j = fJ
	k = 1
	l = dw
	G = bB
	n = em
	H = bu
	o = en
	p = eo
	q = 0
	f = a8
	r = dy
	e = cm
	s = bJ
	t = bK
	u = cn
	v = co
	w = cp
	x = dz
	y = cV
	z = cW
	A = dA
	B = cX
	C = dB
	D = dC
	E = dD
	F = dE
	goto a
cx:
	*(*int32)(unsafe.Add(a, uint32(jb)+28)) = ja + 2
	i = lD
	j = lE
	k = lF
	l = lG
	G = lH
	n = lI
	H = ja
	o = lJ
	p = lK
	q = lL
	f = jb
	r = lM
	e = lN
	s = lO
	t = lP
	u = lQ
	v = lR
	w = lS
	x = lT
	y = lU
	z = lV
	A = lW
	B = lX
	C = lY
	D = lZ
	E = l5
	F = l6
	goto a
cz:
	cr = rt
	goto cA
cB:
	m.StepsLeft = b - 1
	yi = Fn9231(m, bv, fP, cr)
	a = m.M
	b = m.StepsLeft
	yj = m.G1
	if yj == 1 {
		Z = ep
		aa = fO
		ab = cY
		ac = cZ
		ad = jc
		ae = cr
		af = fP
		ag = c0
		ah = c1
		ai = c2
		aj = bC
		ak = cq
		al = bv
		am = c4
		an = bL
		ao = c5
		ap = c6
		aq = c7
		ar = c8
		as = c9
		at = da
		au = db
		av = dc
		aw = dd
		ax = de
		ay = df
		az = 20
		goto b
	}
	jd = yi
	goto cC
cD:
	if jd != 0 {
		fR = ep
		jh = fO
		ji = jc
		l8 = jd
		goto cI
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(ep)))
	ru = int32(*(*uint8)(unsafe.Add(a, uint32(fQ+28))))
	rv = base.B2i32(ru != 1)
	if ru != 1 {
		i = ep
		j = fO
		k = cY
		l = cZ
		G = rv
		n = cr
		H = fQ
		o = c0
		p = c1
		q = c2
		f = bC
		r = c3
		e = cq
		s = bv
		t = c4
		u = bL
		v = c5
		w = c6
		x = c7
		y = c8
		z = c9
		A = da
		B = db
		C = dc
		D = dd
		E = de
		F = df
		goto a
	}
	yl = *(*int32)(unsafe.Add(a, uint32(fQ+24)))
	ym = *(*int32)(unsafe.Add(a, uint32(fQ+20)))
	je = ym
	jf = yl
	l7 = rv
	jg = fQ
	goto cE
cF:
	m.StepsLeft = b - 1
	Fn9542(m, jg, je, jf, 16827683, 27)
	a = m.M
	b = m.StepsLeft
	yo = m.G1
	if yo == 1 {
		Z = je
		aa = jf
		ab = cY
		ac = cZ
		ad = l7
		ae = cr
		af = jg
		ag = c0
		ah = c1
		ai = c2
		aj = bC
		ak = cq
		al = bv
		am = c4
		an = bL
		ao = c5
		ap = c6
		aq = c7
		ar = c8
		as = c9
		at = da
		au = db
		av = dc
		aw = dd
		ax = de
		ay = df
		az = 21
		goto b
	}
	goto cG
cH:
	aL = 0
	aM = bC
	goto c
cJ:
	*(*int32)(unsafe.Add(a, uint32(bC)+28)) = ji + l8 - 1
	fS = *(*int32)(unsafe.Add(a, uint32(bL)))
	if fS == 0 {
		goto gg
	}
	rw = base.B2i32(fS == bv)
	if fS == bv {
		i = fR
		j = jh
		k = cY
		l = cZ
		G = rw
		n = cr
		H = fS
		o = c0
		p = c1
		q = c2
		f = bC
		r = c3
		e = cq
		s = bv
		t = c4
		u = bL
		v = c5
		w = c6
		x = c7
		y = c8
		z = c9
		A = da
		B = db
		C = dc
		D = dd
		E = de
		F = df
		goto a
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(fR)))
	yr = *(*int32)(unsafe.Add(a, uint32(l9+20)))
	ys = *(*int32)(unsafe.Add(a, uint32(l9+24)))
	jj = yr
	jk = ys
	ma = rw
	jl = l9
	goto cK
gg:
	*(*int32)(unsafe.Add(a, uint32(bL))) = bv
	i = fR
	j = jh
	k = cY
	l = cZ
	G = ji
	n = cr
	H = fS
	o = c0
	p = c1
	q = c2
	f = bC
	r = c3
	e = cq
	s = bv
	t = c4
	u = bL
	v = c5
	w = c6
	x = c7
	y = c8
	z = c9
	A = da
	B = db
	C = dc
	D = dd
	E = de
	F = df
	goto a
cL:
	m.StepsLeft = b - 1
	Fn9542(m, jl, jj, jk, 16832267, 35)
	a = m.M
	b = m.StepsLeft
	yu = m.G1
	if yu == 1 {
		Z = jj
		aa = jk
		ab = cY
		ac = cZ
		ad = ma
		ae = cr
		af = jl
		ag = c0
		ah = c1
		ai = c2
		aj = bC
		ak = cq
		al = bv
		am = c4
		an = bL
		ao = c5
		ap = c6
		aq = c7
		ar = c8
		as = c9
		at = da
		au = db
		av = dc
		aw = dd
		ax = de
		ay = df
		az = 22
		goto b
	}
	goto cM
cN:
	aL = 0
	aM = bC
	goto c
cP:
	if dh != 0 {
		i = dH
		j = dI
		k = aO
		l = aI
		G = bM
		n = mb
		H = dg
		o = mc
		p = dJ
		q = dh
		f = aD
		r = aU
		e = aC
		s = aF
		t = aJ
		u = aK
		v = aP
		w = aV
		x = bw
		y = aW
		z = aX
		A = aY
		B = aZ
		C = aQ
		D = aR
		E = a0
		F = a1
		goto a
	}
	rx = dg + 2
	eq = rx
	jm = base.B2i32(uint32(aC) <= uint32(rx))
	goto cQ
cR:
	if jm != 0 {
		jM = dH
		jN = dI
		jO = bM
		jP = eq
		jQ = dg
		jR = jm
		jS = dJ
		mv = dh
		goto v
	}
	ry = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	yy = base.B2i32(ry != 63)
	if ry != 63 {
		jM = dH
		jN = dI
		jO = bM
		jP = eq
		jQ = dg
		jR = yy
		jS = dJ
		mv = dh
		goto v
	}
	rz = int32(*(*uint8)(unsafe.Add(a, uint32(eq))))
	rA = base.B2i32(rz != 35)
	if rz != 35 {
		bR = dH
		cu = dI
		r8 = bM
		mw = eq
		mx = dg
		r9 = rA
		sa = dJ
		sb = dh
		goto dt
	}
	jn = base.B2i32(uint32(aC) <= uint32(bM))
	md = rA
	goto cS
cT:
	if jn != 0 {
		mp = dH
		mq = dI
		jL = bM
		mr = jn
		ms = dg
		mt = md
		mu = dJ
		r7 = dh
		goto dq
	}
	rB = bM
	goto cU
cW:
	rF = int32(*(*int8)(unsafe.Add(a, uint32(er))))
	es = er + 1
	jo = base.B2i32(rF == 41)
	bP = rF
	goto cX
cY:
	if jo != 0 {
		bx = cs
		fV = di
		rM = er
		dM = bO
		ct = es
		fW = jo
		jx = bP
		goto dc
	}
	yC = base.B2i32(bP == 92)
	if bP == 92 {
		me = yC
		goto H
	}
	rG = base.B2i32(bP < 0)
	if bP < 0 {
		me = rG
		goto H
	}
	jF = cs
	jG = di
	jH = bN
	eB = es
	jI = bO
	mo = es
	jJ = rG
	jK = bP
	goto u
H:
	rH = base.B2i32(bP < 0)
	if bP < 0 {
		goto gh
	}
	et = es
gi:
	yD = base.B2i32(uint32(aC) <= uint32(et))
	if uint32(aC) <= uint32(et) {
		jF = cs
		jG = di
		jH = bN
		eB = et
		jI = bO
		mo = yD
		jJ = me
		jK = rH
		goto u
	}
	bQ = et
	fT = aC - et
	jp = me
	mf = rH
	goto cZ
gh:
	et = er
	goto gi
c0:
	m.StepsLeft = b - 1
	yF = Fn9231(m, aF, bQ, fT)
	a = m.M
	b = m.StepsLeft
	yG = m.G1
	if yG == 1 {
		Z = cs
		aa = di
		ab = aO
		ac = aI
		ad = bN
		ae = bQ
		af = bO
		ag = fT
		ah = jp
		ai = mf
		aj = aD
		ak = aC
		al = aF
		am = aJ
		an = aK
		ao = aP
		ap = aV
		aq = bw
		ar = aW
		as = aX
		at = aY
		au = aZ
		av = aQ
		aw = aR
		ax = a0
		ay = a1
		az = 23
		goto b
	}
	dj = yF
	goto c1
c2:
	if dj != 0 {
		dK = cs
		eu = di
		mh = fT
		dL = jp
		goto t
	}
	fU = *(*int32)(unsafe.Add(a, uint32(cs)))
	rI = int32(*(*uint8)(unsafe.Add(a, uint32(fU+28))))
	rJ = base.B2i32(rI != 1)
	if rI != 1 {
		dK = cs
		eu = di
		mh = fU
		dL = rJ
		goto t
	}
	yI = *(*int32)(unsafe.Add(a, uint32(fU+24)))
	yJ = *(*int32)(unsafe.Add(a, uint32(fU+20)))
	jq = yJ
	jr = yI
	js = fU
	mg = rJ
	goto c3
c4:
	m.StepsLeft = b - 1
	Fn9542(m, js, jq, jr, 16827683, 27)
	a = m.M
	b = m.StepsLeft
	yL = m.G1
	if yL == 1 {
		Z = jq
		aa = jr
		ab = aO
		ac = aI
		ad = bN
		ae = bQ
		af = bO
		ag = js
		ah = mg
		ai = dj
		aj = aD
		ak = aC
		al = aF
		am = aJ
		an = aK
		ao = aP
		ap = aV
		aq = bw
		ar = aW
		as = aX
		at = aY
		au = aZ
		av = aQ
		aw = aR
		ax = a0
		ay = a1
		az = 24
		goto b
	}
	goto c5
c6:
	aL = 0
	aM = aD
	goto c
c7:
	rK = int32(*(*int8)(unsafe.Add(a, uint32(bQ))))
	yO = base.B2i32(0 <= rK)
	if 0 <= rK {
		jz = dK
		jA = eu
		jB = bN
		fX = bQ
		jC = bO
		jD = yO
		jE = dL
		eA = dj
		goto l
	}
	jt = *(*int32)(unsafe.Add(a, uint32(aK)))
	if jt == 0 {
		goto gj
	}
	rL = base.B2i32(jt == aF)
	if jt == aF {
		jz = dK
		jA = eu
		jB = bN
		fX = bQ
		jC = bO
		jD = rL
		jE = dL
		eA = dj
		goto l
	}
	mi = *(*int32)(unsafe.Add(a, uint32(dK)))
	yP = *(*int32)(unsafe.Add(a, uint32(mi+20)))
	yQ = *(*int32)(unsafe.Add(a, uint32(mi+24)))
	ju = yP
	jv = yQ
	jw = mi
	mj = rL
	goto c8
gj:
	*(*int32)(unsafe.Add(a, uint32(aK))) = aF
	jz = dK
	jA = eu
	jB = bN
	fX = bQ
	jC = bO
	jD = jt
	jE = dL
	eA = dj
	goto l
c9:
	m.StepsLeft = b - 1
	Fn9542(m, jw, ju, jv, 16832267, 35)
	a = m.M
	b = m.StepsLeft
	yS = m.G1
	if yS == 1 {
		Z = ju
		aa = jv
		ab = aO
		ac = aI
		ad = bN
		ae = bQ
		af = jw
		ag = mj
		ah = dL
		ai = dj
		aj = aD
		ak = aC
		al = aF
		am = aJ
		an = aK
		ao = aP
		ap = aV
		aq = bw
		ar = aW
		as = aX
		at = aY
		au = aZ
		av = aQ
		aw = aR
		ax = a0
		ay = a1
		az = 25
		goto b
	}
	goto da
db:
	aL = 0
	aM = aD
	goto c
dd:
	*(*int32)(unsafe.Add(a, uint32(aD)+28)) = ct
	rN = *(*int32)(unsafe.Add(a, uint32(aJ)))
	ev = rN
	ew = dM - rN
	goto de
df:
	m.StepsLeft = b - 1
	Fn9186(m, aP, ev, ew)
	a = m.M
	b = m.StepsLeft
	yW = m.G1
	if yW == 1 {
		Z = bx
		aa = fV
		ab = aO
		ac = aI
		ad = ev
		ae = ew
		af = dM
		ag = ct
		ah = fW
		ai = jx
		aj = aD
		ak = aC
		al = aF
		am = aJ
		an = aK
		ao = aP
		ap = aV
		aq = bw
		ar = aW
		as = aX
		at = aY
		au = aZ
		av = aQ
		aw = aR
		ax = a0
		ay = a1
		az = 26
		goto b
	}
	goto dg
dh:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dM
	goto di
dj:
	ex = 0
	yZ = m.G1
	if yZ == 2 {
		goto gk
	}
	rO = ex
	rP = ex
	rQ = ex
gl:
	y7 = m.G1
	if y7 == 2 {
		goto gm
	}
	rR = ex
gn:
	ze = m.G1
	if ze == 0 {
		goto gp
	}
	rV = bx
	ml = rO
	dk = rP
	jy = rQ
	ey = ct
	ez = ex
	rW = ex
gq:
	zk = m.G1
	if zk == 0 {
		goto gr
	}
gs:
	zn = m.G1
	r1 = 0
	if base.B2i32(zn == r1)|base.B2i32(rR == r1) != 0 {
		goto gt
	}
h:
	zp = m.G1
	if zp == 0 {
		goto gu
	}
I:
	zz = m.G1
	if zz == 1 {
		Z = bx
		aa = fV
		ab = aO
		ac = aI
		ad = ev
		ae = ew
		af = dM
		ag = ct
		ah = fW
		ai = jx
		aj = aD
		ak = aC
		al = aF
		am = aJ
		an = aK
		ao = aP
		ap = aV
		aq = bw
		ar = aW
		as = aX
		at = aY
		au = aZ
		av = aQ
		aw = aR
		ax = a0
		ay = a1
		az = 27
		goto b
	}
	goto dk
gk:
	y0 = m.G2
	y1 = m.G2
	y2 = *(*int32)(unsafe.Add(a, uint32(y1)))
	*(*int32)(unsafe.Add(a, uint32(y0))) = y2 - 12
	y3 = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(y3)))
	y4 = *(*int32)(unsafe.Add(a, uint32(mk)))
	y5 = *(*int32)(unsafe.Add(a, uint32(mk)+4))
	y6 = *(*int32)(unsafe.Add(a, uint32(mk)+8))
	rO = y5
	rP = y4
	rQ = y6
	goto gl
gv:
	zq = m.G2
	zr = *(*int32)(unsafe.Add(a, uint32(zq)))
	*(*int32)(unsafe.Add(a, uint32(zr))) = 0
	zs = m.G2
	zt = m.G2
	zu = *(*int32)(unsafe.Add(a, uint32(zt)))
	*(*int32)(unsafe.Add(a, uint32(zs))) = zu + 4
	zv = m.G2
	mm = *(*int32)(unsafe.Add(a, uint32(zv)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = dk
	*(*int32)(unsafe.Add(a, uint32(mm)+4)) = ml
	*(*int32)(unsafe.Add(a, uint32(mm)+8)) = jy
	zw = m.G2
	zx = m.G2
	zy = *(*int32)(unsafe.Add(a, uint32(zx)))
	*(*int32)(unsafe.Add(a, uint32(zw))) = zy + 12
	goto I
gm:
	y8 = m.G2
	y9 = m.G2
	za = *(*int32)(unsafe.Add(a, uint32(y9)))
	*(*int32)(unsafe.Add(a, uint32(y8))) = za - 4
	zb = m.G2
	zc = *(*int32)(unsafe.Add(a, uint32(zb)))
	zd = *(*int32)(unsafe.Add(a, uint32(zc)))
	rR = zd
	goto gn
gp:
	zf = m.G0
	rS = zf - 16
	m.G0 = rS
	zg = 1
	*(*uint8)(unsafe.Add(a, uint32(bx+36))) = uint8(zg)
	*(*int32)(unsafe.Add(a, uint32(bx+32))) = ct
	zh = *(*int32)(unsafe.Add(a, uint32(bx+20)))
	rT = *(*int32)(unsafe.Add(a, uint32(bx)))
	zi = *(*int32)(unsafe.Add(a, uint32(rT+4)))
	zj = *(*int32)(unsafe.Add(a, uint32(rT)))
	rU = *(*int32)(unsafe.Add(a, uint32(bx+44)))
	rV = rU
	ml = zj
	dk = rS
	jy = bx + 40
	ey = ct - zi
	ez = zh
	rW = base.B2i32(rU == 0)
	goto gq
gr:
	if rW == 0 {
		goto gw
	}
	if ey == ez {
		goto h
	}
J:
	*(*int32)(unsafe.Add(a, uint32(dk)+12)) = ey
	*(*int32)(unsafe.Add(a, uint32(dk)+8)) = ez
	Aj = *(*int64)(unsafe.Add(a, uint32(dk)+8))
	*(*int64)(unsafe.Add(a, uint32(dk))) = Aj
	goto gs
gw:
	zl = *(*int32)(unsafe.Add(a, uint32(jy)))
	rX = zl + rV<<3
	rY = rX - 8
	if rY == 0 {
		goto gx
	}
	rZ = rX - 4
	zm = *(*int32)(unsafe.Add(a, uint32(rZ)))
	r0 = *(*int32)(unsafe.Add(a, uint32(rY)))
	if zm-r0 == ey-ez {
		goto h
	}
	if r0 != ez {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(rZ))) = ey
	goto h
gx:
	if ey != ez {
		goto J
	}
	goto h
gt:
	m.StepsLeft = b - 1
	Fn9533(m, ml, jy, dk)
	a = m.M
	b = m.StepsLeft
	zo = m.G1
	if zo == 1 {
		goto gv
	}
	goto h
gu:
	m.G0 = dk + 16
	goto I
dl:
	i = bx
	j = fV
	k = aO
	l = aI
	G = ev
	n = ew
	H = dM
	o = ct
	p = fW
	q = 0
	f = aD
	r = aU
	e = aC
	s = aF
	t = aJ
	u = aK
	v = aP
	w = aV
	x = bw
	y = aW
	z = aX
	A = aY
	B = aZ
	C = aQ
	D = aR
	E = a0
	F = a1
	goto a
dm:
	r2 = 1
	if uint32(eA) <= uint32(r2) {
		goto gy
	}
	mn = eA
gz:
	r3 = mn + fX
	r4 = mn
	goto dn
gy:
	mn = r2
	goto gz
do:
	r5 = base.B2i32(uint32(eB) < uint32(aC))
	if uint32(eB) < uint32(aC) {
		cs = jF
		di = jG
		bN = jH
		er = eB
		bO = jI
		rC = r5
		rD = jJ
		rE = jK
		goto cV
	}
	r6 = r5
	goto dp
dr:
	*(*int32)(unsafe.Add(a, uint32(aD)+28)) = jL
	i = mp
	j = mq
	k = aO
	l = aI
	G = jL
	n = mr
	H = ms
	o = mt
	p = mu
	q = 0
	f = aD
	r = aU
	e = aC
	s = aF
	t = aJ
	u = aK
	v = aP
	w = aV
	x = bw
	y = aW
	z = aX
	A = aY
	B = aZ
	C = aQ
	D = aR
	E = a0
	F = a1
	goto a
ds:
	i = jM
	j = jN
	k = aO
	l = aI
	G = jO
	n = jP
	H = jQ
	o = jR
	p = jS
	q = 0
	f = aD
	r = aU
	e = aC
	s = aF
	t = aJ
	u = aK
	v = aP
	w = aV
	x = aI + bw
	y = aW
	z = aX
	A = aY
	B = aZ
	C = aQ
	D = aR
	E = a0
	F = a1
	goto a
du:
	eC = aI + bw
	dl = 0
	jT = mw
	dN = aQ - mx
	cv = dl
	a9 = dl
gA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(jT))))
	switch dO - 41 {
	case 0, 17:
		goto gB
	default:
		i = bR
		j = cu
		k = aO
		l = aI
		G = dO
		n = jT
		H = dN
		o = cv
		p = a9
		q = dl
		f = aD
		r = aU
		e = aC
		s = aF
		t = aJ
		u = aK
		v = aP
		w = aV
		x = eC
		y = aW
		z = aX
		A = aY
		B = aZ
		C = aQ
		D = aR
		E = a0
		F = a1
		goto a
	case 4:
		goto gC
	case 56, 59, 64, 68, 76:
		jU = cv
		jV = a9
		goto p
	case 79:
		goto gD
	}
gE:
	jW = aD + 28
	fY = base.B2i32(a9 == 1)
	jX = dN
	jY = cv
	jZ = a9
	fZ = dl
	j0 = eC
	goto dv
gF:
	i = bR
	j = cu
	k = aO
	l = aI
	G = dO
	n = sg
	H = my
	o = jU
	p = jV
	q = dl
	f = aD
	r = aU
	e = aC
	s = aF
	t = aJ
	u = aK
	v = aP
	w = aV
	x = eC
	y = aW
	z = aX
	A = aY
	B = aZ
	C = aQ
	D = aR
	E = a0
	F = a1
	goto a
p:
	sf = 1
	sg = jT + sf
	my = dN - sf
	if my != 0 {
		jT = sg
		dN = my
		cv = jU
		a9 = jV
		goto gA
	}
	goto gF
gD:
	sd = 1
	if cv&sd != 0 {
		goto gG
	}
	se = sd
gH:
	jU = cv
	jV = se
	goto p
gB:
	zG = base.B2i32(a9 == 0)
	if a9 == 0 {
		i = bR
		j = cu
		k = aO
		l = aI
		G = dO
		n = zG
		H = dN
		o = cv
		p = a9
		q = dl
		f = aD
		r = aU
		e = aC
		s = aF
		t = aJ
		u = aK
		v = aP
		w = aV
		x = eC
		y = aW
		z = aX
		A = aY
		B = aZ
		C = aQ
		D = aR
		E = a0
		F = a1
		goto a
	}
	sc = base.B2i32((base.B2i32(a9 != -1)^aO)&1 == 0)
	if (base.B2i32(a9 != -1)^aO)&1 == 0 {
		i = bR
		j = cu
		k = aO
		l = aI
		G = dO
		n = sc
		H = dN
		o = cv
		p = a9
		q = dl
		f = aD
		r = aU
		e = aC
		s = aF
		t = aJ
		u = aK
		v = aP
		w = aV
		x = eC
		y = aW
		z = aX
		A = aY
		B = aZ
		C = aQ
		D = aR
		E = a0
		F = a1
		goto a
	}
	if dO == 58 {
		goto gE
	}
	i = bR
	j = cu
	k = base.B2i32(a9 == 1)
	l = aI
	G = dO
	n = sc
	H = dN
	o = cv
	p = a9
	q = dl
	f = aD
	r = aU
	e = aC
	s = aF
	t = aJ
	u = aK
	v = aP
	w = aV
	x = eC
	y = aW
	z = aX
	A = aY
	B = aZ
	C = aQ
	D = aR
	E = a0
	F = a1
	goto a
gC:
	jU = 1
	jV = a9
	goto p
gG:
	se = -1
	goto gH
dw:
	sh = 1
	m.StepsLeft = b - 1
	zI = Fn9539(m, bR, jW, fY, sh, aR)
	a = m.M
	b = m.StepsLeft
	zJ = m.G1
	if zJ == sh {
		Z = bR
		aa = cu
		ab = aO
		ac = aI
		ad = jW
		ae = fY
		af = jX
		ag = jY
		ah = jZ
		ai = fZ
		aj = aD
		ak = aC
		al = aF
		am = aJ
		an = aK
		ao = aP
		ap = aV
		aq = j0
		ar = aW
		as = aX
		at = aY
		au = aZ
		av = aQ
		aw = aR
		ax = a0
		ay = a1
		az = 28
		goto b
	}
	j1 = zI
	goto dx
dy:
	if j1 != 0 {
		i = bR
		j = cu
		k = aO
		l = aI
		G = j1
		n = fY
		H = jX
		o = jY
		p = jZ
		q = fZ
		f = aD
		r = aU
		e = aC
		s = aF
		t = aJ
		u = aK
		v = aP
		w = aV
		x = j0
		y = aW
		z = aX
		A = aY
		B = aZ
		C = aQ
		D = aR
		E = a0
		F = a1
		goto a
	}
	aL = fZ
	aM = aD
	goto c
dA:
	mz = base.B2i32(dP == 0)
	if dP == 0 {
		i = f0
		j = eD
		k = f1
		l = dP
		G = eE
		n = mz
		H = f2
		o = f3
		p = f4
		q = f5
		f = eF
		r = f6
		e = f7
		s = f8
		t = f9
		u = ga
		v = gb
		w = gc
		x = gd
		y = ge
		z = gf
		A = gg
		B = gh
		C = gi
		D = gj
		E = gk
		F = gl
		goto a
	}
	if f5 != 0 {
		i = f0
		j = eD
		k = f1
		l = dP
		G = eE
		n = mz
		H = f2
		o = f3
		p = f4
		q = f5
		f = eF
		r = f6
		e = f7
		s = f8
		t = f9
		u = ga
		v = gb
		w = gc
		x = gd
		y = ge
		z = gf
		A = gg
		B = gh
		C = gi
		D = gj
		E = gk
		F = gl
		goto a
	}
	sj = gd - 1
	if sj != 0 {
		i = f0
		j = eD
		k = f1
		l = dP
		G = eE
		n = mz
		H = f2
		o = f3
		p = f4
		q = 0
		f = eF
		r = f6
		e = f7
		s = f8
		t = f9
		u = ga
		v = gb
		w = gc
		x = sj
		y = ge
		z = gf
		A = gg
		B = gh
		C = gi
		D = gj
		E = gk
		F = gl
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(eD))) = eE
	aL = 1
	aM = eF
	goto c
dC:
	i = mA
	j = mB
	k = mC
	l = mD
	G = mE
	n = mF
	H = mG
	o = mH
	p = mI
	q = j2 - base.B2i32(j2 != 0)
	f = mJ
	r = mK
	e = mL
	s = mM
	t = mN
	u = mO
	v = mP
	w = mQ
	x = mR
	y = mS
	z = mT
	A = mU
	B = mV
	C = mW
	D = mX
	E = mY
	F = mZ
	goto a
dE:
	i = m0
	j = m1
	k = m2
	l = m3
	G = m4
	n = m5
	H = m6
	o = m7
	p = m8
	q = m9 + 1
	f = na
	r = nb
	e = nc
	s = nd
	t = ne
	u = nf
	v = ng
	w = nh
	x = ni
	y = nj
	z = nk
	A = nl
	B = nm
	C = nn
	D = no
	E = np
	F = nq
	goto a
dF:
	sk = *(*int32)(unsafe.Add(a, uint32(bj)))
	j3 = dQ - sk
	gn = sk
	goto dG
dH:
	m.StepsLeft = b - 1
	Fn9186(m, bk, gn, j3)
	a = m.M
	b = m.StepsLeft
	zQ = m.G1
	if zQ == 1 {
		Z = bD
		aa = bS
		ab = bT
		ac = bU
		ad = eG
		ae = j3
		af = gn
		ag = dQ
		ah = gm
		ai = bV
		aj = a3
		ak = bX
		al = bY
		am = bj
		an = bZ
		ao = bk
		ap = by
		aq = b0
		ar = bE
		as = bF
		at = b1
		au = b2
		av = b3
		aw = b4
		ax = b5
		ay = b6
		az = 29
		goto b
	}
	goto dI
dJ:
	*(*int32)(unsafe.Add(a, uint32(bj))) = dQ
	j4 = a3 + 32
	goto dK
dL:
	m.StepsLeft = b - 1
	Fn9186(m, bk, j4, eG)
	a = m.M
	b = m.StepsLeft
	zT = m.G1
	if zT == 1 {
		Z = bD
		aa = bS
		ab = bT
		ac = bU
		ad = eG
		ae = j4
		af = gn
		ag = dQ
		ah = gm
		ai = bV
		aj = a3
		ak = bX
		al = bY
		am = bj
		an = bZ
		ao = bk
		ap = by
		aq = b0
		ar = bE
		as = bF
		at = b1
		au = b2
		av = b3
		aw = b4
		ax = b5
		ay = b6
		az = 30
		goto b
	}
	goto dM
dN:
	zV = 1
	*(*uint8)(unsafe.Add(a, uint32(bE))) = uint8(zV)
	sl = *(*int32)(unsafe.Add(a, uint32(a3)+28))
	*(*int32)(unsafe.Add(a, uint32(bj))) = sl
	ba = *(*int32)(unsafe.Add(a, uint32(bk)))
	sm = *(*int32)(unsafe.Add(a, uint32(bD)))
	zW = *(*int32)(unsafe.Add(a, uint32(sm+4)))
	bl = sl - zW
	gp = *(*int32)(unsafe.Add(a, uint32(sm)))
	sn = *(*int32)(unsafe.Add(a, uint32(bF)))
	so = 0
	nt = base.B2i32(sn == so)
	if nt == so {
		goto gI
	}
	su = base.B2i32(bl == ba)
	if bl == ba {
		i = bD
		j = bS
		k = bT
		l = bU
		G = bl
		n = su
		H = ba
		o = gp
		p = nt
		q = bV
		f = a3
		r = bW
		e = bX
		s = bY
		t = bj
		u = bZ
		v = bk
		w = by
		x = b0
		y = bE
		z = bF
		A = b1
		B = b2
		C = b3
		D = b4
		E = b5
		F = b6
		goto a
	}
	nv = su
	nw = nt
K:
	*(*int32)(unsafe.Add(a, uint32(a3)+44)) = bl
	*(*int32)(unsafe.Add(a, uint32(a3)+40)) = ba
	Ak = *(*int64)(unsafe.Add(a, uint32(a3)+40))
	*(*int64)(unsafe.Add(a, uint32(a3))) = Ak
	nx = bl
	ny = nv
	nz = ba
	j6 = gp
	nA = nw
	goto dO
gI:
	zX = *(*int32)(unsafe.Add(a, uint32(by)))
	sp = zX + sn<<3
	j5 = sp - 8
	if j5 == 0 {
		goto gJ
	}
	sr = sp - 4
	ss = *(*int32)(unsafe.Add(a, uint32(sr)))
	gq = *(*int32)(unsafe.Add(a, uint32(j5)))
	nu = base.B2i32(ss-gq == bl-ba)
	if ss-gq == bl-ba {
		i = bD
		j = bS
		k = bT
		l = bU
		G = bl
		n = gq
		H = ba
		o = gp
		p = nu
		q = bV
		f = a3
		r = bW
		e = bX
		s = bY
		t = bj
		u = bZ
		v = bk
		w = by
		x = b0
		y = bE
		z = bF
		A = b1
		B = b2
		C = b3
		D = b4
		E = b5
		F = b6
		goto a
	}
	st = base.B2i32(gq != ba)
	if gq != ba {
		nv = st
		nw = nu
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(sr))) = bl
	i = bD
	j = bS
	k = bT
	l = bU
	G = bl
	n = st
	H = ba
	o = gp
	p = nu
	q = bV
	f = a3
	r = bW
	e = bX
	s = bY
	t = bj
	u = bZ
	v = bk
	w = by
	x = b0
	y = bE
	z = bF
	A = b1
	B = b2
	C = b3
	D = b4
	E = b5
	F = b6
	goto a
gJ:
	sq = base.B2i32(bl != ba)
	if bl != ba {
		nv = sq
		nw = j5
		goto K
	}
	i = bD
	j = bS
	k = bT
	l = bU
	G = bl
	n = sq
	H = ba
	o = gp
	p = j5
	q = bV
	f = a3
	r = bW
	e = bX
	s = bY
	t = bj
	u = bZ
	v = bk
	w = by
	x = b0
	y = bE
	z = bF
	A = b1
	B = b2
	C = b3
	D = b4
	E = b5
	F = b6
	goto a
dP:
	m.StepsLeft = b - 1
	Fn9533(m, j6, by, a3)
	a = m.M
	b = m.StepsLeft
	zZ = m.G1
	if zZ == 1 {
		Z = bD
		aa = bS
		ab = bT
		ac = bU
		ad = nx
		ae = ny
		af = nz
		ag = j6
		ah = nA
		ai = bV
		aj = a3
		ak = bX
		al = bY
		am = bj
		an = bZ
		ao = bk
		ap = by
		aq = b0
		ar = bE
		as = bF
		at = b1
		au = b2
		av = b3
		aw = b4
		ax = b5
		ay = b6
		az = 31
		goto b
	}
	goto dQ
dR:
	j7 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	sv = base.B2i32(uint32(j7) < uint32(e))
	if uint32(j7) < uint32(e) {
		bz = i
		bG = j
		O = k
		P = l
		ku = sv
		kv = n
		dT = j7
		kw = o
		aG = p
		J = q
		c = f
		Q = r
		d = e
		g = s
		I = t
		h = u
		K = v
		R = w
		S = x
		T = y
		U = z
		L = A
		V = B
		W = C
		X = D
		N = E
		Y = F
		goto ad
	}
	sw = sv
	sx = j7
	goto dS
dT:
	sy = 1
	if j9 == 0 {
		aL = sy
		aM = gr
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j8))) = ka
	aL = sy
	aM = gr
	goto c
dU:
	z3 = *(*int32)(unsafe.Add(a, uint32(kb)))
	ol = z3
	goto dV
dW:
	m.StepsLeft = b - 1
	Fn9537(m, ol, kc)
	a = m.M
	b = m.StepsLeft
	z5 = m.G1
	if z5 == 1 {
		Z = ol
		aa = nY
		ab = nZ
		ac = n0
		ad = n1
		ae = n2
		af = kc
		ag = n3
		ah = n4
		ai = kd
		aj = ke
		ak = n6
		al = n7
		am = n8
		an = n9
		ao = oa
		ap = ob
		aq = oc
		ar = od
		as = oe
		at = of
		au = og
		av = oh
		aw = oi
		ax = oj
		ay = ok
		az = 32
		goto b
	}
	goto dX
dZ:
	sB = sz
	goto d0
d1:
	m.G0 = aM + 48
	m.StepsLeft = b
	return aL
}
