package p46

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p36"
	"unsafe"
)

func Fn915(m *base.Module, l0 int32, l1 int32) int32 {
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
	sK = Fn6178(m, b, eM, 2, 10057)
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
	sQ = Fn4506(m, 60, hM)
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
	td = Fn4582(m, eO, hP, hQ, lI)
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
	tN = Fn4582(m, eU, hU, hV, lQ)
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
	t6 = Fn899(m, b)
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
	uk = Fn899(m, b)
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
	ux = Fn899(m, b)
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
	u0 = Fn4582(m, e8, ig, ih, mJ)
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
	vj = Fn899(m, b)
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
	vv = Fn899(m, b)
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
	vZ = Fn4582(m, fj, iy, iz, nn)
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
	wi = Fn899(m, b)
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
	wu = Fn899(m, b)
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
	wY = Fn4582(m, fu, iQ, iR, n1)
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
	xh = Fn899(m, b)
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
	xN = Fn899(m, ak)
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
	ya = Fn923(m, b)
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
	yB = Fn4582(m, fI, jj, jk, oR)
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
	yU = Fn899(m, v)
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
	zb = Fn924(m, z, 3)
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
	ze = Fn925(m, z, 314, fS, 8, 0)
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
	ej = 16794585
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
	zI = Fn9825(m, ej)
	a = m.M
	c = m.StepsLeft
	zJ = *(*int32)(unsafe.Add(a, uint32(cW)+156))
	ek = pm
	gc = zI
	jM = zJ
	goto id
ie:
	m.StepsLeft = c - 1
	zL = Fn7515(m, ej, gc, jM)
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
	zR = Fn8594(m, jP, jO, jQ, ek)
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
	Aw = Fn4583(m, jX, ge, pA)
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
	AT = Fn924(m, D, 3)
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
	AW = Fn925(m, D, 314, gg, 10, 0)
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
	Bn = Fn4582(m, gn, j6, j7, pP)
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
	BG = Fn899(m, d)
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
	Cb = Fn4582(m, gA, kh, ki, qb)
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
	CL = Fn4582(m, gH, kn, ko, qj)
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
	C8 = Fn899(m, d)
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
	DC = Fn4582(m, gV, kA, kB, qE)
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
	Ec = Fn4582(m, g2, kG, kH, qM)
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
	Ey = Fn899(m, d)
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
	EW = Fn923(m, ae)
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
	E1 = Fn924(m, cC, 3)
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
	E4 = Fn925(m, cC, 314, hb, 10, 0)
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
	Fg = Fn923(m, ag)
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
	Fl = Fn924(m, cE, 3)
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
	Fo = Fn925(m, cE, 314, hg, 2, 0)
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
	FA = Fn923(m, ai)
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
	FF = Fn924(m, cG, 3)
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
	FI = Fn925(m, cG, 314, hl, 16, 0)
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
	hn = 16830370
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
	F7 = Fn7417(m, hn, eA)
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
	Ge = Fn7908(m, 16823867, 13)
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
	Gj = Fn8594(m, hq, la, rK, eB)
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
	GC = Fn924(m, E, hu)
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
	GG = 18896756
	rQ = 0
	*(*int32)(unsafe.Add(a, _consts[2])) = rQ
	GH = *(*int32)(unsafe.Add(a, uint32(E)+124))
	m.StepsLeft = c - 1
	Im = Fn8382(m, GH, rQ)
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
	hw = 16883546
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
	G5 = Fn7521(m, lj, hw, li, 2)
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
	HJ = Fn7496(m, lq, hC, lo, lp)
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
	HZ = Fn8594(m, dI, hE, 2, aa)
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
	H3 = Fn925(m, E, eJ, cf, 0, bN)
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
	H7 = Fn924(m, dK, 3)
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
	Ia = Fn925(m, dK, 314, lA, 10, 0)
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
func Fn1228(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var bp, uM, uN, uO, uP, uQ, dL, uR, uS, uT, uU, e, ak, hU, hV, uV int32
	var uW, uX, uY, uZ, u0, u1, cS, u2, fb, an, u3, u4, u5, g, u6, bZ int32
	var u7, hW, u8, u9, va, vb, hX, vc, hY, hZ, h0, vd, ve, h1, vf, vg int32
	var h2, h3, vh, vi, vj, vk, h4, fc, fd, ao, vl, vm, vn, vo, vp, vq int32
	var fe, h5, h6, vr, ff, fg, vs, h7, h8, vt, cT, dM, c, fh, fi, fj int32
	var vu, vv, vw, vx, vy, h9, vz, fk, ia, dN, vA, ib, vB, dO, vC, ic int32
	var vD, id, vE, vF, vG, ie, dP, vH, ig, vI, ih, vJ, vK, ii, vL, ij int32
	var vM, ik, vN, aW, il, im, ap, vO, vP, vQ, vR, vS, vT, in, vU, vV int32
	var vW, fl, io, fm, vX, vY, ip, vZ, v0, iq, v1, v2, cx, ir, cU, v3 int32
	var cV, is, v4, it, v5, iu, v6, iv, v7, iw, ix, v8, iy, iz, iA, iB int32
	var iC, v9, iD, wa, wb, aX, iE, iF, aq, wc, wd, we, wf, wg, wh, iG int32
	var wi, wj, iH, iI, wk, wl, iJ, wm, iK, wn, iL, wo, iM, wp, iN, wq int32
	var iO, dQ, wr, ws, wt, iP, wu, wv, ww, wx, iQ, wy, wz, wA, iR, wB int32
	var wC, wD, iS, iT, wE, iU, iV, iW, iX, iY, wF, iZ, wG, wH, wI, fn int32
	var wJ, i0, i1, wK, wL, i2, wM, wN, wO, wP, wQ, i3, wR, wS, ac, b0 int32
	var aY, dR, wT, wU, fo, i4, i5, i6, wV, fp, wW, fq, i7, i8, wX, wY int32
	var fr, i9, ja, jb, wZ, w0, jc, cy, b1, cz, fs, jd, je, b2, jf, jg int32
	var jh, ji, jj, w1, dS, cW, T, w2, cX, w3, cY, w4, cZ, c0, w5, jk int32
	var w6, dT, w7, w8, w9, xa, jl, xb, dU, xc, xd, xe, xf, jm, xg, dV int32
	var xh, xi, xj, xk, jn, xl, dW, xm, xn, xo, xp, jo, jp, jq, jr, b3 int32
	var js, jt, ju, jv, xq, xr, xs, xt, xu, jw, t, u, v, xv, jx, xw int32
	var jy, xx, jz, xy, jA, xz, jB, xA, jC, xB, jD, xC, jE, xD, jF, xE int32
	var jG, xF, jH, xG, jI, xH, jJ, xI, jK, xJ, jL, xK, jM, xL, jN, xM int32
	var jO, xN, jP, xO, ft, fu, dX, fv, ar, jQ, xP, bq, aZ, xQ, as, jR int32
	var xR, xS, jS, xT, xU, jT, xV, xW, jU, xX, xY, jV, xZ, x0, jW, x1 int32
	var x2, jX, jY, x3, x4, jZ, j0, fw, dY, br, bs, x5, x6, fx, x7, j1 int32
	var x8, fy, x9, ya, fz, yb, yc, fA, yd, ye, fB, yf, yg, fC, yh, yi int32
	var bt, j2, yj, j3, j4, j5, b4, yk, j6, fD, j7, dZ, yl, ym, yn, yo int32
	var fE, yp, yq, yr, ys, ad, b5, a0, d0, yt, yu, fF, j8, j9, ka, yv int32
	var fG, yw, fH, kb, kc, yx, yy, fI, kd, ke, kf, yz, yA, kg, cA, b6 int32
	var cB, fJ, kh, ki, b7, kj, kk, kl, km, kn, yB, d1, c1, U, yC, c2 int32
	var yD, c3, yE, c4, c5, yF, ko, yG, d2, yH, yI, yJ, yK, kp, yL, d3 int32
	var yM, yN, yO, yP, kq, yQ, d4, yR, yS, yT, yU, kr, yV, d5, yW, yX int32
	var yY, yZ, ks, kt, ku, kv, b8, kw, kx, ky, kz, y0, y1, y2, y3, y4 int32
	var kA, w, x, y, y5, kB, y6, kC, y7, kD, y8, kE, y9, kF, za, kG int32
	var zb, kH, zc, kI, zd, kJ, ze, kK, zf, kL, zg, kM, zh, kN, zi, kO int32
	var zj, kP, zk, kQ, zl, kR, zm, kS, zn, kT, zo, fK, fL, d6, fM, at int32
	var kU, zp, bu, a1, zq, au, kV, zr, zs, kW, zt, zu, kX, zv, zw, kY int32
	var zx, zy, kZ, zz, zA, k0, zB, zC, k1, k2, zD, zE, k3, k4, fN, d7 int32
	var bv, bw, zF, zG, fO, zH, k5, zI, fP, zJ, zK, fQ, zL, zM, fR, zN int32
	var zO, fS, zP, zQ, fT, zR, zS, bx, k6, zT, h, k7, k8, k9, zU, zV int32
	var la, zW, zX, lb, lc, zY, zZ, z0, z1, ld, le, lf, av, z2, z3, z4 int32
	var z5, z6, z7, lg, z8, z9, fU, lh, li, c6, Aa, Ab, Ac, Ad, a2, Ae int32
	var Af, Ag, ae, a3, d8, Ah, Ai, fV, lj, lk, ll, Aj, fW, Ak, fX, lm int32
	var ln, Al, Am, fY, lo, lp, lq, An, Ao, lr, cC, b9, cD, fZ, ls, lt int32
	var ca, lu, lv, lw, lx, ly, Ap, d9, c7, V, Aq, c8, Ar, c9, As, da int32
	var db, At, lz, Au, ea, Av, Aw, Ax, Ay, lA, Az, eb, AA, AB, AC, AD int32
	var lB, AE, ec, AF, AG, AH, AI, lC, AJ, ed, AK, AL, AM, AN, lD, lE int32
	var lF, lG, cb, lH, lI, lJ, lK, AO, AP, AQ, AR, AS, lL, z, A, B int32
	var AT, lM, AU, lN, AV, lO, AW, lP, AX, lQ, AY, lR, AZ, lS, A0, lT int32
	var A1, lU, A2, lV, A3, lW, A4, lX, A5, lY, A6, lZ, A7, l2, A8, l3 int32
	var A9, l4, Ba, l5, Bb, l6, Bc, f0, f1, ee, f2, aw, l7, Bd, by, a4 int32
	var Be, ax, l8, Bf, Bg, l9, Bh, Bi, ma, Bj, Bk, mb, Bl, Bm, mc, Bn int32
	var Bo, md, Bp, Bq, me, mf, Br, Bs, mg, mh, f3, ef, bz, bA, Bt, Bu int32
	var f4, Bv, mi, Bw, f5, Bx, By, f6, Bz, BA, f7, BB, BC, f8, BD, BE int32
	var f9, BF, BG, bB, mj, BH, i, mk, ml, mm, BI, BJ, mn, BK, BL, mo int32
	var mp, BM, BN, BO, BP, mq, mr, ms, ay, BQ, BR, BS, BT, BU, BV, mt int32
	var BW, BX, ga, mu, mv, BY, BZ, B0, dc, eg, mw, mx, B1, B2, gb, B3 int32
	var B4, B5, B6, af, cc, a5, eh, B7, B8, gc, my, mz, mA, B9, gd, Ca int32
	var ge, mB, mC, Cb, Cc, gf, mD, mE, mF, Cd, Ce, mG, cE, cd, cF, gg int32
	var mH, mI, ce, mJ, mK, mL, mM, mN, Cf, ei, dd, W, Cg, de, Ch, df int32
	var Ci, dg, dh, Cj, mO, Ck, ej, Cl, Cm, Cn, Co, mP, Cp, ek, Cq, Cr int32
	var Cs, Ct, mQ, Cu, el, Cv, Cw, Cx, Cy, mR, Cz, em, CA, CB, CC, CD int32
	var mS, mT, mU, mV, cf, mW, mX, mY, mZ, CE, CF, CG, CH, CI, m0, C int32
	var D, E, CJ, m1, CK, m2, CL, m3, CM, m4, CN, m5, CO, m6, CP, m7 int32
	var CQ, m8, CR, m9, CS, na, CT, nb, CU, nc, CV, nd, CW, ne, CX, nf int32
	var CY, ng, CZ, nh, C0, ni, C1, nj, C2, gh, gi, en, gj, az, nk, C3 int32
	var bC, a6, C4, aA, nl, C5, C6, nm, C7, C8, nn, C9, Da, no, Db, Dc int32
	var np, Dd, De, nq, Df, Dg, nr, ns, Dh, Di, nt, nu, gk, eo, bD, bE int32
	var Dj, Dk, gl, Dl, nv, Dm, gm, Dn, Do, gn, Dp, Dq, gp, Dr, Ds, gq int32
	var Dt, Du, gr, Dv, Dw, bF, nw, Dx, Dy, Dz, di, nx, ep, DA, DB, DC int32
	var DD, ag, cg, a7, eq, DE, DF, gs, ny, nz, nA, DG, gt, DH, gu, nB int32
	var nC, DI, DJ, gv, nD, nE, nF, DK, DL, nG, cG, ch, cH, gw, nH, nI int32
	var ci, nJ, nK, nL, nM, nN, DM, er, dj, X, DN, dk, DO, dl, DP, dm int32
	var dn, DQ, nO, DR, es, DS, DT, DU, DV, nP, DW, et, DX, DY, DZ, D0 int32
	var nQ, D1, eu, D2, D3, D4, D5, nR, D6, ev, D7, D8, D9, Ea, nS, nT int32
	var nU, nV, cj, nW, nX, nY, nZ, Eb, Ec, Ed, Ee, Ef, n0, F, G, H int32
	var Eg, n1, Eh, n2, Ei, n3, Ej, n4, Ek, n5, El, n6, Em, n7, En, n8 int32
	var Eo, n9, Ep, oa, Eq, ob, Er, oc, Es, od, Et, oe, Eu, of, Ev, og int32
	var Ew, oh, Ex, oi, Ey, oj, Ez, gx, gy, ew, gz, aB, ok, EA, bG, a8 int32
	var EB, aC, ol, EC, ED, om, EE, EF, on, EG, EH, oo, EI, EJ, op, EK int32
	var EL, oq, EM, EN, or, os, EO, EP, ot, ou, gA, ex, bH, bI, EQ, ER int32
	var gB, ES, ov, ET, gC, EU, EV, gD, EW, EX, gE, EY, EZ, gF, E0, E1 int32
	var gG, E2, E3, bJ, ow, j, ox, oy, oz, E4, E5, oA, E6, E7, oB, oC int32
	var E8, E9, Fa, Fb, oD, oE, oF, aD, Fc, Fd, Fe, Ff, Fg, Fh, oG, Fi int32
	var Fj, Fk, oH, gH, oI, do, oJ, oK, Fl, oL, Fm, Fn, Fo, oM, Fp, Fq int32
	var ah, ck, a9, ey, Fr, Fs, gI, oN, oO, oP, Ft, gJ, Fu, gK, oQ, oR int32
	var Fv, Fw, gL, oS, oT, oU, Fx, Fy, oV, cI, cl, cJ, gM, oW, oX, cm int32
	var oY, oZ, o0, o1, o2, Fz, ez, dp, Y, FA, dq, FB, dr, FC, ds, dt int32
	var FD, o3, FE, eA, FF, FG, FH, FI, o4, FJ, eB, FK, FL, FM, FN, o5 int32
	var FO, eC, FP, FQ, FR, FS, o6, FT, eD, FU, FV, FW, FX, o7, o8, o9 int32
	var pa, cn, pb, pc, pd, pe, FY, FZ, F0, F1, F2, pf, I, J, K, F3 int32
	var pg, F4, ph, F5, pi, F6, pj, F7, pk, F8, pl, F9, pm, Ga, pn, Gb int32
	var po, Gc, pp, Gd, pq, Ge, pr, Gf, ps, Gg, pt, Gh, pu, Gi, pv, Gj int32
	var pw, Gk, px, Gl, py, Gm, gN, gO, eE, gP, aE, pz, Gn, bK, ba, Go int32
	var aF, pA, Gp, Gq, pB, Gr, Gs, pC, Gt, Gu, pD, Gv, Gw, pE, Gx, Gy int32
	var pF, Gz, GA, pG, pH, GB, GC, pI, pJ, gQ, eF, bL, bM, GD, GE, gR int32
	var GF, pK, GG, gS, GH, GI, gT, GJ, GK, gU, GL, GM, gV, GN, GO, gW int32
	var GP, GQ, bN, pL, GR, GS, GT, du, pM, eG, GU, GV, GW, GX, ai, co int32
	var bb, eH, GY, GZ, gX, pN, pO, pP, G0, gY, G3, gZ, pQ, pR, G4, G5 int32
	var g0, pS, pT, pU, G6, G7, pV, cK, cp, cL, g1, pW, pX, cq, pY, pZ int32
	var p0, p1, p2, G8, eI, dv, Z, G9, dw, Ha, dx, Hb, dy, dz, Hc, p3 int32
	var Hd, eJ, He, Hf, Hg, Hh, p4, Hi, eK, Hj, Hk, Hl, Hm, p5, Hn, eL int32
	var Ho, Hp, Hq, Hr, p6, Hs, eM, Ht, Hu, Hv, Hw, p7, p8, p9, qa, cr int32
	var qb, qc, qd, qe, Hx, Hy, Hz, HA, HB, qf, L, N, O, HC, qg, HD int32
	var qh, HE, qi, HF, qj, HG, qk, HH, ql, HI, qm, HJ, qn, HK, qo, HL int32
	var qp, HM, qq, HN, qr, HO, qs, HP, qt, HQ, qu, HR, qv, HS, qw, HT int32
	var qx, HU, qy, HV, g2, g3, eN, g4, aG, qz, HW, bO, bc, HX, aH, qA int32
	var HY, HZ, qB, H0, H1, qC, H2, H3, qD, H4, H5, qE, H6, H7, qF, H8 int32
	var H9, qG, qH, Ia, Ib, qI, qJ, g5, eO, bP, bQ, Ic, Id, g6, Ie, qK int32
	var If, g7, Ig, Ih, g8, Ii, Ij, g9, Ik, Il, ha, Im, In, hb, Io, Ip int32
	var bR, qL, k, qM, qN, qO, Iq, Ir, qP, Is, It, qQ, qR, Iu, Iv, Iw int32
	var Ix, qS, qT, qU, aI, Iy, Iz, IA, IB, IC, ID, qV, IE, IF, IG, qW int32
	var hc, qX, dA, qY, qZ, IH, q0, II, IJ, IK, q1, IL, IM, aj, cs, bd int32
	var eP, IN, IO, hd, q2, q3, q4, IP, he, IQ, hf, q5, q6, IR, IS, hg int32
	var q7, q8, q9, IT, IU, ra, cM, ct, cN, hh, rb, rc, cu, rd, re, rf int32
	var rg, rh, IV, eQ, dB, aa, IW, dC, IX, dD, IY, dE, dF, IZ, ri, I0 int32
	var eR, I1, I2, I3, I4, rj, I5, eS, I6, I7, I8, I9, rk, Ja, eT, Jb int32
	var Jc, Jd, Je, rl, Jf, eU, Jg, Jh, Ji, Jj, rm, rn, ro, rp, cv, rq int32
	var rr, rs, rt, Jk, Jl, Jm, Jn, Jo, ru, P, Q, R, Jp, rv, Jq, rw int32
	var Jr, rx, Js, ry, Jt, rz, Ju, rA, Jv, rB, Jw, rC, Jx, rD, Jy, rE int32
	var Jz, rF, JA, rG, JB, rH, JC, rI, JD, rJ, JE, rK, JF, rL, JG, rM int32
	var JH, rN, JI, hi, hj, eV, hk, aJ, rO, JJ, bS, be, JK, aK, rP, JL int32
	var JM, rQ, JN, JO, rR, JP, JQ, rS, JR, JS, rT, JT, JU, rU, JV, JW int32
	var rV, rW, JX, JY, rX, rY, hl, eW, bT, bU, JZ, J0, hm, J1, rZ, J2 int32
	var hn, J3, J4, ho, J5, J6, hp, J7, J8, hq, J9, Ka, hr, Kb, Kc, bV int32
	var r0, Kd, Ke, Kf, r1, bf, r2, r3, aL, Kg, Kh, Ki, Kj, Kk, Kl, r4 int32
	var Km, Kn, hs, r5, Ko, Kp, r6, Kq, Kr, Ks, bg, r7, r8, aM, Kt, Ku int32
	var Kv, Kw, Kx, Ky, r9, Kz, KA, KB, eX, dG, cO, ht, KC, sa, KD, hu int32
	var hv, eY, hw, KE, S, ab, b, eZ, sb, KF, KG, KH, KI, KJ, hx, KK int32
	var KL, sc, sd, cP, KM, se, KN, sf, KO, sg, KP, KQ, KR, KS, sh, KT int32
	var KU, hy, KV, si, KW, bh, l, sj, sk, sl, KX, KY, sm, KZ, K0, sn int32
	var so, K1, K2, K3, K4, sp, sq, sr, aN, K5, K6, K7, K8, K9, La, ss int32
	var Lb, Lc, Ld, hz, Le, st, Lf, Lg, bi, n, su, sv, sw, Lh, Li, sx int32
	var Lj, Lk, sy, sz, Ll, Lm, Ln, Lo, sA, sB, sC, aO, Lp, Lq, Lr, Ls int32
	var Lt, Lu, sD, Lv, Lw, Lx, sE, Ly, hA, Lz, sF, LA, LB, bj, o, sG int32
	var sH, sI, LC, LD, sJ, LE, LF, sK, sL, LG, LH, LI, LJ, sM, sN, sO int32
	var aP, LK, LL, LM, LN, LO, LP, sP, LQ, LR, LS, dH, sQ, LT, e0, sR int32
	var hB, aQ, sS, dI, al, LU, LV, LW, hC, hD, bW, sT, LX, sU, LY, sV int32
	var LZ, sW, L0, sX, L2, sY, L6, sZ, L9, s0, Ma, bX, s1, e1, hE, cQ int32
	var Mb, s2, Mc, s3, s4, Md, s5, s6, Me, s7, s8, Mf, Mg, Mh, s9, Mi int32
	var Mj, Mk, Ml, ta, Mm, Mn, dJ, Mo, tb, hF, Mp, tc, cR, Mq, td, te int32
	var Mr, tf, Ms, tg, Mt, Mu, Mv, Mw, th, Mx, My, ti, hG, Mz, tj, MA int32
	var bk, p, tk, tl, tm, MB, MC, tn, MD, ME, to, tp, MF, MG, MH, MI int32
	var tq, tr, ts, aR, MJ, MK, ML, MM, MN, MO, tt, MP, MQ, MR, hH, MS int32
	var tu, MT, MU, bl, q, tv, tw, tx, MV, MW, ty, MX, MY, tz, tA, MZ int32
	var M0, M1, M2, tB, tC, tD, aS, M3, M4, M5, M6, M7, M8, tE, M9, Na int32
	var Nb, tF, Nc, hI, Nd, tG, Ne, Nf, bm, r, tH, tI, tJ, Ng, Nh, tK int32
	var Ni, Nj, tL, tM, Nk, Nl, Nm, Nn, tN, tO, tP, aT, No, Np, Nq, Nr int32
	var Ns, Nt, tQ, Nu, Nv, Nw, dK, Nx, e2, Ny, tR, Nz, NA, tS, bY, NB int32
	var NC, ND, NE, hJ, hK, tT, tU, NF, tV, NG, NH, tW, tX, hL, e3, tY int32
	var tZ, NI, t0, NJ, NK, t1, NL, hM, e4, t2, t3, NM, t4, NN, NO, t5 int32
	var t6, NP, NQ, NR, t7, e5, e6, NS, t8, t9, ua, NT, ub, NU, NV, uc int32
	var ud, NW, ue, hN, hO, uf, ug, NX, uh, NY, NZ, ui, N0, hP, uj, e7 int32
	var N1, uk, N2, ul, N3, N4, um, N5, N6, N7, N8, hQ, un, N9, Oa, hR int32
	var bn, uo, up, aU, Ob, Oc, Od, Oe, Of, Og, uq, Oh, ur, s, e8, f int32
	var e9, Oi, us, hS, ut, cw, Oj, uu, Ok, Ol, uv, Om, uw, On, Oo, ux int32
	var Op, Oq, uy, Or, Os, uz, Ot, Ou, Ov, uA, Ow, Ox, Oy, uB, hT, Oz int32
	var OA, uC, OB, OC, uD, OD, uE, OE, uF, uG, OF, bo, uH, uI, aV, OG int32
	var OH, OI, OJ, OK, OL, uJ, OM, uK, ON, uL, am, OO, OP, OQ, OR, OS int32
	var OT, OU, fa, OV, OW, OX int32
	bp = 0
	uM = m.G1
	if uM == 2 {
		goto aQ
	}
	e = l0
	ak = l1
	hU = bp
	hV = bp
aR:
	uV = m.G1
	if uV == 2 {
		goto aS
	}
	cS = bp
aT:
	u2 = m.G1
	if u2 == 0 {
		goto aU
	}
	fb = hU
	an = hV
aV:
	u3 = m.G1
	if u3 == 0 {
		goto aW
	}
	c = fb
	fh = an
	fi = bp
	fj = bp
aX:
	vu = m.G1
	if vu == 0 {
		goto aY
	}
	S = e
	ab = ak
	b = c
	eZ = fh
	sb = cS
aZ:
	KF = m.G1
	if KF == 0 {
		goto a0
	}
	e2 = eZ
a1:
	Ny = m.G1
	tR = 0
	if base.B2i32(Ny == tR)|base.B2i32(sb == tR) != 0 {
		goto a2
	}
	tS = e2
a3:
	bY = tS
y:
	NB = m.G1
	if NB == 0 {
		goto a4
	}
	s = S
	e8 = ab
	f = b
	e9 = bY
z:
	Oi = m.G1
	if Oi == 0 {
		goto a5
	}
	uL = e9
a6:
	am = uL
a:
	OO = m.G1
	if OO == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	uN = m.G2
	uO = m.G2
	uP = *(*int32)(unsafe.Add(a, uint32(uO)))
	*(*int32)(unsafe.Add(a, uint32(uN))) = uP - 16
	uQ = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(uQ)))
	uR = *(*int32)(unsafe.Add(a, uint32(dL)))
	uS = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	uT = *(*int32)(unsafe.Add(a, uint32(dL)+8))
	uU = *(*int32)(unsafe.Add(a, uint32(dL)+12))
	e = uR
	ak = uS
	hU = uT
	hV = uU
	goto aR
a8:
	OP = m.G2
	OQ = *(*int32)(unsafe.Add(a, uint32(OP)))
	*(*int32)(unsafe.Add(a, uint32(OQ))) = 0
	OR = m.G2
	OS = m.G2
	OT = *(*int32)(unsafe.Add(a, uint32(OS)))
	*(*int32)(unsafe.Add(a, uint32(OR))) = OT + 4
	OU = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(OU)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = S
	*(*int32)(unsafe.Add(a, uint32(fa)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(fa)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(fa)+12)) = e2
	OV = m.G2
	OW = m.G2
	OX = *(*int32)(unsafe.Add(a, uint32(OW)))
	*(*int32)(unsafe.Add(a, uint32(OV))) = OX + 16
	m.StepsLeft = d
	return 0
aS:
	uW = m.G2
	uX = m.G2
	uY = *(*int32)(unsafe.Add(a, uint32(uX)))
	*(*int32)(unsafe.Add(a, uint32(uW))) = uY - 4
	uZ = m.G2
	u0 = *(*int32)(unsafe.Add(a, uint32(uZ)))
	u1 = *(*int32)(unsafe.Add(a, uint32(u0)))
	cS = u1
	goto aT
aU:
	fb = base.B2i32(e == 0)
	an = -2
	goto aV
aW:
	if fb != 0 {
		am = an
		goto a
	}
	u4 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if u4 == 0 {
		am = an
		goto a
	}
	u5 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if u5 == 0 {
		am = an
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if g == 0 {
		am = an
		goto a
	}
	u6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if u6 != e {
		am = an
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	switch bZ - 57 {
	case 0, 12, 16, 34, 46, 56:
		goto D
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 47, 48, 49, 50, 51, 52, 53, 54, 55:
		am = an
		goto a
	default:
	}
	if bZ == 666 {
		goto D
	}
	if bZ != 42 {
		am = an
		goto a
	}
D:
	if 5 < uint32(ak) {
		am = an
		goto a
	}
	u7 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if u7 == 0 {
		goto E
	}
	hW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if hW != 0 {
		goto a9
	}
ba:
	if ak == 4 {
		goto F
	}
	if bZ != 666 {
		goto F
	}
E:
	u9 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = u9
	m.StepsLeft = d
	return -2
F:
	va = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if va == 0 {
		goto bb
	}
	hX = *(*int32)(unsafe.Add(a, uint32(g)+40))
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = ak
	vc = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if vc != 0 {
		goto bc
	}
	if hW != 0 {
		cT = bZ
		dM = bp
		goto l
	}
	if ak == 4 {
		cT = bZ
		dM = bp
		goto l
	}
	if ak == 5 {
		goto bd
	}
	h7 = 0
be:
	if 4 < hX {
		goto bf
	}
	h8 = 0
bg:
	if hX<<1+h8 < ak<<1+h7 {
		cT = bZ
		dM = bp
		goto l
	}
	vt = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = vt
	m.StepsLeft = d
	return -5
a9:
	u8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if u8 == 0 {
		goto E
	}
	goto ba
bb:
	vb = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = vb
	m.StepsLeft = d
	return -5
l:
	c = g
	fh = base.B2i32(cT == 42)
	fi = cT
	fj = dM
	goto aX
bc:
	hY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[7])))
	if hY == 16 {
		goto bh
	}
	if hY < 8 {
		goto bi
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = h3 + 1
	vh = *(*int32)(unsafe.Add(a, uint32(g)+8))
	vi = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[8]))))
	*(*uint8)(unsafe.Add(a, uint32(h3+vh))) = uint8(vi)
	vj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(g)+uint32(_consts[8]))) = uint16(vj)
	vk = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[7])))
	h4 = vk - 8
bj:
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[7]))) = h4
bi:
	fc = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fd = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(fd) < uint32(fc) {
		goto bk
	}
	ao = fc
bl:
	if ao == 0 {
		ff = fc
		fg = fd
		goto G
	}
	if ao != 0 {
		goto bm
	}
bn:
	vn = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = vn + ao
	vo = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = vo + ao
	vp = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = vp + ao
	vq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fe = vq - ao
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = fe
	h5 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	h6 = h5 - ao
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = h6
	if ao != h5 {
		ff = fe
		fg = h6
		goto G
	}
	vr = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = vr
	ff = fe
	fg = 0
G:
	if ff != 0 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = -1
	m.StepsLeft = d
	return 0
bh:
	hZ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	h0 = 1
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = hZ + h0
	vd = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ve = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[8]))))
	*(*uint8)(unsafe.Add(a, uint32(hZ+vd))) = uint8(ve)
	h1 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = h1 + h0
	vf = *(*int32)(unsafe.Add(a, uint32(g)+8))
	vg = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[9]))))
	*(*uint8)(unsafe.Add(a, uint32(h1+vf))) = uint8(vg)
	h2 = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+uint32(_consts[8]))) = uint16(h2)
	h4 = h2
	goto bj
bk:
	ao = fd
	goto bl
bm:
	vl = *(*int32)(unsafe.Add(a, uint32(e)+12))
	vm = *(*int32)(unsafe.Add(a, uint32(g)+16))
	base.MemoryCopy(m, vl, vm, ao)
	goto bn
bo:
	vs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cT = vs
	dM = fg
	goto l
bd:
	h7 = -9
	goto be
bf:
	h8 = -9
	goto bg
aY:
	if fh == 0 {
		goto bp
	}
	vx = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if vx == 0 {
		goto bq
	}
	vy = *(*int32)(unsafe.Add(a, uint32(c)+48))
	h9 = 0
	vz = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if 1 < vz {
		dN = h9
		goto A
	}
	fk = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if fk < 2 {
		dN = h9
		goto A
	}
	if uint32(fk) < 6 {
		dN = 64
		goto A
	}
	if fk == 6 {
		goto br
	}
	ia = 192
bs:
	dN = ia
A:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fj + 1
	vA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ib = dN | (vy<<12 - 30720)
	vB = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if vB != 0 {
		goto bt
	}
	dO = ib
bu:
	vC = int32(uint32(dO) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(vA+fj))) = uint8(vC)
	ic = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ic + 1
	vD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	id = 31
	vE = base.I32_rem_u_s(dO, id)
	vF = vE | dO ^ id
	*(*uint8)(unsafe.Add(a, uint32(vD+ic))) = uint8(vF)
	vG = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if vG != 0 {
		goto bv
	}
bw:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 113
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 1
	aW = *(*int32)(unsafe.Add(a, uint32(e)+28))
	m.StepsLeft = d - 1
	Fn1245(m, aW)
	a = m.M
	d = m.StepsLeft
	il = *(*int32)(unsafe.Add(a, uint32(aW)+20))
	im = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if uint32(il) < uint32(im) {
		goto bx
	}
	ap = im
by:
	if ap == 0 {
		goto H
	}
	if ap != 0 {
		goto bz
	}
bA:
	vQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = vQ + ap
	vR = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	*(*int32)(unsafe.Add(a, uint32(aW)+16)) = vR + ap
	vS = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = vS + ap
	vT = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = vT - ap
	in = *(*int32)(unsafe.Add(a, uint32(aW)+20))
	*(*int32)(unsafe.Add(a, uint32(aW)+20)) = in - ap
	if in != ap {
		goto H
	}
	vU = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	*(*int32)(unsafe.Add(a, uint32(aW)+16)) = vU
H:
	vV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if vV != 0 {
		goto bB
	}
	vW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fl = vW
bC:
	if fl == 57 {
		goto bD
	}
	j3 = fl
bE:
	switch j3 - 69 {
	case 0:
		goto I
	default:
	case 4:
		goto J
	case 22:
		goto K
	case 34:
		goto L
	}
M:
	KB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if KB != 0 {
		hu = e
		hv = ak
		eY = c
		hw = cS
		goto N
	}
	eX = e
	dG = ak
	cO = c
	ht = cS
bF:
	KC = *(*int32)(unsafe.Add(a, uint32(cO)+116))
	if KC != 0 {
		hu = eX
		hv = dG
		eY = cO
		hw = ht
		goto N
	}
	if dG == 0 {
		goto bG
	}
	sa = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	KD = base.B2i32(sa == 666)
	if sa == 666 {
		s = eX
		e8 = dG
		f = cO
		e9 = KD
		goto z
	}
	hu = eX
	hv = dG
	eY = cO
	hw = ht
N:
	KE = *(*int32)(unsafe.Add(a, uint32(eY)+132))
	S = hu
	ab = hv
	b = eY
	eZ = KE
	sb = hw
	goto aZ
O:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = -1
	m.StepsLeft = d
	return 0
bH:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = -1
	m.StepsLeft = d
	return 0
bI:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = -1
	m.StepsLeft = d
	return 0
bJ:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = -1
	m.StepsLeft = d
	return 0
L:
	Kd = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Ke = *(*int32)(unsafe.Add(a, uint32(Kd)+44))
	if Ke != 0 {
		goto bK
	}
bL:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 113
	bg = *(*int32)(unsafe.Add(a, uint32(e)+28))
	m.StepsLeft = d - 1
	Fn1245(m, bg)
	a = m.M
	d = m.StepsLeft
	r7 = *(*int32)(unsafe.Add(a, uint32(bg)+20))
	r8 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if uint32(r7) < uint32(r8) {
		goto bM
	}
	aM = r8
bN:
	if aM == 0 {
		goto P
	}
	if aM != 0 {
		goto bO
	}
bP:
	Kv = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = Kv + aM
	Kw = *(*int32)(unsafe.Add(a, uint32(bg)+16))
	*(*int32)(unsafe.Add(a, uint32(bg)+16)) = Kw + aM
	Kx = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = Kx + aM
	Ky = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = Ky - aM
	r9 = *(*int32)(unsafe.Add(a, uint32(bg)+20))
	*(*int32)(unsafe.Add(a, uint32(bg)+20)) = r9 - aM
	if r9 != aM {
		goto P
	}
	Kz = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	*(*int32)(unsafe.Add(a, uint32(bg)+16)) = Kz
P:
	KA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if KA == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = -1
	m.StepsLeft = d
	return 0
K:
	GR = *(*int32)(unsafe.Add(a, uint32(c)+28))
	GS = *(*int32)(unsafe.Add(a, uint32(GR)+36))
	if GS == 0 {
		goto B
	}
	GT = *(*int32)(unsafe.Add(a, uint32(c)+20))
	du = GT
bQ:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	pM = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	GU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if eG == GU {
		goto bR
	}
	hc = eG
	qX = pM
	dA = du
bS:
	qY = *(*int32)(unsafe.Add(a, uint32(c)+32))
	qZ = 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = qY + qZ
	IH = *(*int32)(unsafe.Add(a, uint32(qX)+36))
	q0 = int32(*(*uint8)(unsafe.Add(a, uint32(qY+IH))))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = hc + qZ
	II = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(II+hc))) = uint8(q0)
	if q0 != 0 {
		du = dA
		goto bQ
	}
	IJ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	IK = *(*int32)(unsafe.Add(a, uint32(IJ)+44))
	if IK == 0 {
		goto B
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(q1) <= uint32(dA) {
		goto B
	}
	IL = *(*int32)(unsafe.Add(a, uint32(e)+48))
	IM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aj = dA + IM
	cs = q1 - dA
	bd = 0
	if aj == bd {
		goto bT
	}
	eP = IL ^ -1
	if 23 <= uint32(cs) {
		goto bU
	}
	hi = eP
	hj = aj
	eV = cs
bV:
	if 8 <= uint32(eV) {
		goto bW
	}
	eW = hi
	bT = hj
	bU = eV
bX:
	if bU == 0 {
		bV = eW
		goto b
	}
	JZ = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	J0 = *(*int32)(unsafe.Add(a, uint32((JZ^eW)&255<<2)+uint32(_consts[10])))
	hm = J0 ^ int32(uint32(eW)>>8)
	if bU == 1 {
		bV = hm
		goto b
	}
	J1 = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+1)))
	rZ = 2
	J2 = *(*int32)(unsafe.Add(a, uint32((J1^hm)&255<<(uint(rZ)%32))+uint32(_consts[10])))
	hn = J2 ^ int32(uint32(hm)>>8)
	if bU == rZ {
		bV = hn
		goto b
	}
	J3 = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+2)))
	J4 = *(*int32)(unsafe.Add(a, uint32((J3^hn)&255<<2)+uint32(_consts[10])))
	ho = J4 ^ int32(uint32(hn)>>8)
	if bU == 3 {
		bV = ho
		goto b
	}
	J5 = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+3)))
	J6 = *(*int32)(unsafe.Add(a, uint32((J5^ho)&255<<2)+uint32(_consts[10])))
	hp = J6 ^ int32(uint32(ho)>>8)
	if bU == 4 {
		bV = hp
		goto b
	}
	J7 = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+4)))
	J8 = *(*int32)(unsafe.Add(a, uint32((J7^hp)&255<<2)+uint32(_consts[10])))
	hq = J8 ^ int32(uint32(hp)>>8)
	if bU == 5 {
		bV = hq
		goto b
	}
	J9 = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+5)))
	Ka = *(*int32)(unsafe.Add(a, uint32((J9^hq)&255<<2)+uint32(_consts[10])))
	hr = Ka ^ int32(uint32(hq)>>8)
	if bU == 6 {
		bV = hr
		goto b
	}
	Kb = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+6)))
	Kc = *(*int32)(unsafe.Add(a, uint32((Kb^hr)&255<<2)+uint32(_consts[10])))
	bV = Kc ^ int32(uint32(hr)>>8)
b:
	r0 = bV ^ -1
bY:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = r0
B:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 103
	goto L
J:
	Dx = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Dy = *(*int32)(unsafe.Add(a, uint32(Dx)+28))
	if Dy != 0 {
		goto bZ
	}
b0:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 91
	goto K
I:
	j4 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+16))
	if j5 != 0 {
		goto b1
	}
b2:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 73
	goto J
bB:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = -1
	m.StepsLeft = d
	return 0
bp:
	if fi != 666 {
		fl = fi
		goto bC
	}
	vv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if vv == 0 {
		eX = e
		dG = ak
		cO = c
		ht = cS
		goto bF
	}
	vw = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = vw
	m.StepsLeft = d
	return -5
bq:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 113
	goto M
br:
	ia = 128
	goto bs
bt:
	dO = ib | 32
	goto bu
bv:
	ie = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dP = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ie + dP
	vH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ig = *(*int32)(unsafe.Add(a, uint32(e)+48))
	vI = int32(uint32(ig) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(vH+ie))) = uint8(vI)
	ih = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ih + dP
	vJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	vK = int32(uint32(ig) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(vJ+ih))) = uint8(vK)
	ii = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ii + dP
	vL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ij = *(*int32)(unsafe.Add(a, uint32(e)+48))
	vM = int32(uint32(ij) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(vL+ii))) = uint8(vM)
	ik = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ik + dP
	vN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(vN+ik))) = uint8(ij)
	goto bw
bx:
	ap = il
	goto by
bz:
	vO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	vP = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	base.MemoryCopy(m, vO, vP, ap)
	goto bA
bD:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	io = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fm = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = io + fm
	vX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	vY = 31
	*(*uint8)(unsafe.Add(a, uint32(vX+io))) = uint8(vY)
	ip = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ip + fm
	vZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v0 = 139
	*(*uint8)(unsafe.Add(a, uint32(vZ+ip))) = uint8(v0)
	iq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = iq + fm
	v1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v2 = 8
	*(*uint8)(unsafe.Add(a, uint32(v1+iq))) = uint8(v2)
	cx = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if cx == 0 {
		goto b3
	}
	iH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = iH + 1
	iI = 2
	wk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	wl = *(*int32)(unsafe.Add(a, uint32(cx)))
	iJ = 0
	wm = *(*int32)(unsafe.Add(a, uint32(cx)+44))
	if wm != 0 {
		goto b4
	}
	iK = iJ
b5:
	wn = *(*int32)(unsafe.Add(a, uint32(cx)+16))
	if wn != 0 {
		goto b6
	}
	iL = 0
b7:
	wo = *(*int32)(unsafe.Add(a, uint32(cx)+28))
	if wo != 0 {
		goto b8
	}
	iM = 0
b9:
	wp = *(*int32)(unsafe.Add(a, uint32(cx)+36))
	if wp != 0 {
		goto ca
	}
	iN = 0
cb:
	wq = base.B2i32(wl != iJ) | iK | iL | iM | iN
	*(*uint8)(unsafe.Add(a, uint32(wk+iH))) = uint8(wq)
	iO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dQ = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = iO + dQ
	wr = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ws = *(*int32)(unsafe.Add(a, uint32(c)+28))
	wt = *(*int32)(unsafe.Add(a, uint32(ws)+4))
	*(*uint8)(unsafe.Add(a, uint32(wr+iO))) = uint8(wt)
	iP = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = iP + dQ
	wu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	wv = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ww = *(*int32)(unsafe.Add(a, uint32(wv)+4))
	wx = int32(uint32(ww) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(wu+iP))) = uint8(wx)
	iQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = iQ + dQ
	wy = *(*int32)(unsafe.Add(a, uint32(c)+8))
	wz = *(*int32)(unsafe.Add(a, uint32(c)+28))
	wA = int32(*(*uint16)(unsafe.Add(a, uint32(wz)+6)))
	*(*uint8)(unsafe.Add(a, uint32(wy+iQ))) = uint8(wA)
	iR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = iR + dQ
	wB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	wC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	wD = int32(*(*uint8)(unsafe.Add(a, uint32(wC)+7)))
	*(*uint8)(unsafe.Add(a, uint32(wB+iR))) = uint8(wD)
	iS = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if iS != 9 {
		goto cc
	}
	iW = iI
cd:
	iX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	iY = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = iX + iY
	wF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(wF+iX))) = uint8(iW)
	iZ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = iZ + iY
	wG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	wH = *(*int32)(unsafe.Add(a, uint32(c)+28))
	wI = *(*int32)(unsafe.Add(a, uint32(wH)+12))
	*(*uint8)(unsafe.Add(a, uint32(wG+iZ))) = uint8(wI)
	fn = *(*int32)(unsafe.Add(a, uint32(c)+28))
	wJ = *(*int32)(unsafe.Add(a, uint32(fn)+16))
	if wJ != 0 {
		goto ce
	}
	i3 = fn
cf:
	wR = *(*int32)(unsafe.Add(a, uint32(i3)+44))
	if wR != 0 {
		goto cg
	}
ch:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 69
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	goto I
ci:
	yj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j3 = yj
	goto bE
b3:
	ir = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cU = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ir + cU
	v3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cV = 0
	*(*uint8)(unsafe.Add(a, uint32(v3+ir))) = uint8(cV)
	is = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = is + cU
	v4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(v4+is))) = uint8(cV)
	it = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = it + cU
	v5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(v5+it))) = uint8(cV)
	iu = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = iu + cU
	v6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(v6+iu))) = uint8(cV)
	iv = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = iv + cU
	v7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(v7+iv))) = uint8(cV)
	iw = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if iw != 9 {
		goto cj
	}
	iA = 2
ck:
	iB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	iC = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = iB + iC
	v9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(v9+iB))) = uint8(iA)
	iD = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = iD + iC
	wa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	wb = 3
	*(*uint8)(unsafe.Add(a, uint32(wa+iD))) = uint8(wb)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 113
	aX = *(*int32)(unsafe.Add(a, uint32(e)+28))
	m.StepsLeft = d - 1
	Fn1245(m, aX)
	a = m.M
	d = m.StepsLeft
	iE = *(*int32)(unsafe.Add(a, uint32(aX)+20))
	iF = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if uint32(iE) < uint32(iF) {
		goto cl
	}
	aq = iF
cm:
	if aq == 0 {
		goto Q
	}
	if aq != 0 {
		goto cn
	}
co:
	we = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = we + aq
	wf = *(*int32)(unsafe.Add(a, uint32(aX)+16))
	*(*int32)(unsafe.Add(a, uint32(aX)+16)) = wf + aq
	wg = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = wg + aq
	wh = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = wh - aq
	iG = *(*int32)(unsafe.Add(a, uint32(aX)+20))
	*(*int32)(unsafe.Add(a, uint32(aX)+20)) = iG - aq
	if iG != aq {
		goto Q
	}
	wi = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	*(*int32)(unsafe.Add(a, uint32(aX)+16)) = wi
Q:
	wj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if wj == 0 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = -1
	m.StepsLeft = d
	return 0
cj:
	ix = 4
	v8 = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if 1 < v8 {
		goto cp
	}
	iy = 0
cq:
	if iw < 2 {
		goto cr
	}
	iz = iy
cs:
	iA = iz
	goto ck
cp:
	iy = ix
	goto cq
cr:
	iz = ix
	goto cs
cl:
	aq = iE
	goto cm
cn:
	wc = *(*int32)(unsafe.Add(a, uint32(e)+12))
	wd = *(*int32)(unsafe.Add(a, uint32(aX)+16))
	base.MemoryCopy(m, wc, wd, aq)
	goto co
b4:
	iK = iI
	goto b5
b6:
	iL = 4
	goto b7
b8:
	iM = 8
	goto b9
ca:
	iN = 16
	goto cb
cc:
	iT = 4
	wE = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if 1 < wE {
		goto ct
	}
	iU = 0
cu:
	if iS < 2 {
		goto cv
	}
	iV = iU
cw:
	iW = iV
	goto cd
ct:
	iU = iT
	goto cu
cv:
	iV = iT
	goto cw
ce:
	i0 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	i1 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i0 + i1
	wK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	wL = *(*int32)(unsafe.Add(a, uint32(fn)+20))
	*(*uint8)(unsafe.Add(a, uint32(wK+i0))) = uint8(wL)
	i2 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i2 + i1
	wM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	wN = *(*int32)(unsafe.Add(a, uint32(c)+28))
	wO = *(*int32)(unsafe.Add(a, uint32(wN)+20))
	wP = int32(uint32(wO) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(wM+i2))) = uint8(wP)
	wQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	i3 = wQ
	goto cf
cg:
	wS = *(*int32)(unsafe.Add(a, uint32(e)+48))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aY = 0
	if ac == aY {
		goto cx
	}
	dR = wS ^ -1
	if 23 <= uint32(b0) {
		goto cy
	}
	ft = dR
	fu = ac
	dX = b0
cz:
	if 8 <= uint32(dX) {
		goto cA
	}
	dY = ft
	br = fu
	bs = dX
cB:
	if bs == 0 {
		bt = dY
		goto c
	}
	x5 = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	x6 = *(*int32)(unsafe.Add(a, uint32((x5^dY)&255<<2)+uint32(_consts[10])))
	fx = x6 ^ int32(uint32(dY)>>8)
	if bs == 1 {
		bt = fx
		goto c
	}
	x7 = int32(*(*uint8)(unsafe.Add(a, uint32(br)+1)))
	j1 = 2
	x8 = *(*int32)(unsafe.Add(a, uint32((x7^fx)&255<<(uint(j1)%32))+uint32(_consts[10])))
	fy = x8 ^ int32(uint32(fx)>>8)
	if bs == j1 {
		bt = fy
		goto c
	}
	x9 = int32(*(*uint8)(unsafe.Add(a, uint32(br)+2)))
	ya = *(*int32)(unsafe.Add(a, uint32((x9^fy)&255<<2)+uint32(_consts[10])))
	fz = ya ^ int32(uint32(fy)>>8)
	if bs == 3 {
		bt = fz
		goto c
	}
	yb = int32(*(*uint8)(unsafe.Add(a, uint32(br)+3)))
	yc = *(*int32)(unsafe.Add(a, uint32((yb^fz)&255<<2)+uint32(_consts[10])))
	fA = yc ^ int32(uint32(fz)>>8)
	if bs == 4 {
		bt = fA
		goto c
	}
	yd = int32(*(*uint8)(unsafe.Add(a, uint32(br)+4)))
	ye = *(*int32)(unsafe.Add(a, uint32((yd^fA)&255<<2)+uint32(_consts[10])))
	fB = ye ^ int32(uint32(fA)>>8)
	if bs == 5 {
		bt = fB
		goto c
	}
	yf = int32(*(*uint8)(unsafe.Add(a, uint32(br)+5)))
	yg = *(*int32)(unsafe.Add(a, uint32((yf^fB)&255<<2)+uint32(_consts[10])))
	fC = yg ^ int32(uint32(fB)>>8)
	if bs == 6 {
		bt = fC
		goto c
	}
	yh = int32(*(*uint8)(unsafe.Add(a, uint32(br)+6)))
	yi = *(*int32)(unsafe.Add(a, uint32((yh^fC)&255<<2)+uint32(_consts[10])))
	bt = yi ^ int32(uint32(fC)>>8)
c:
	j2 = bt ^ -1
cC:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = j2
	goto ch
cx:
	j2 = 0
	goto cC
cy:
	if ac&3 == 0 {
		cy = dR
		b1 = ac
		cz = b0
		goto m
	}
	wT = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	wU = *(*int32)(unsafe.Add(a, uint32((wT^dR)&255<<2)+uint32(_consts[10])))
	fo = wU ^ int32(uint32(dR)>>8)
	i4 = 1
	i5 = ac + i4
	i6 = b0 - i4
	if i6 == 0 {
		goto R
	}
	if i5&3 == 0 {
		goto R
	}
	wV = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+1)))
	fp = 2
	wW = *(*int32)(unsafe.Add(a, uint32((wV^fo)&255<<(uint(fp)%32))+uint32(_consts[10])))
	fq = wW ^ int32(uint32(fo)>>8)
	i7 = ac + fp
	i8 = b0 - fp
	if i8 == 0 {
		goto S
	}
	if i7&3 == 0 {
		goto S
	}
	wX = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+2)))
	wY = *(*int32)(unsafe.Add(a, uint32((wX^fq)&255<<2)+uint32(_consts[10])))
	fr = wY ^ int32(uint32(fq)>>8)
	i9 = 3
	ja = ac + i9
	jb = b0 - i9
	if jb == 0 {
		goto T
	}
	if ja&3 == 0 {
		goto T
	}
	wZ = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+3)))
	w0 = *(*int32)(unsafe.Add(a, uint32((wZ^fr)&255<<2)+uint32(_consts[10])))
	jc = 4
	cy = w0 ^ int32(uint32(fr)>>8)
	b1 = ac + jc
	cz = b0 - jc
m:
	fs = base.I32_div_u_s(cz, int32(20))
	jd = fs - 1
	if jd == 0 {
		goto cD
	}
	je = cy
	b2 = b1
	jf = aY
	jg = aY
	jh = aY
	ji = aY
	jj = jd
cE:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	w1 = *(*int32)(unsafe.Add(a, uint32(b2)))
	dS = w1 ^ je
	cW = 22
	T = 1020
	w2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dS)>>(uint(cW)%32))&T)+uint32(_consts[11])))
	cX = 14
	w3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dS)>>(uint(cX)%32))&T)+uint32(_consts[12])))
	cY = 6
	w4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dS)>>(uint(cY)%32))&T)+uint32(_consts[13])))
	cZ = 255
	c0 = 2
	w5 = *(*int32)(unsafe.Add(a, uint32(dS&cZ<<(uint(c0)%32))+uint32(_consts[14])))
	jk = w2 ^ (w3 ^ (w4 ^ w5))
	w6 = *(*int32)(unsafe.Add(a, uint32(b2+16)))
	dT = w6 ^ ji
	w7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dT)>>(uint(cW)%32))&T)+uint32(_consts[11])))
	w8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dT)>>(uint(cX)%32))&T)+uint32(_consts[12])))
	w9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dT)>>(uint(cY)%32))&T)+uint32(_consts[13])))
	xa = *(*int32)(unsafe.Add(a, uint32(dT&cZ<<(uint(c0)%32))+uint32(_consts[14])))
	jl = w7 ^ (w8 ^ (w9 ^ xa))
	xb = *(*int32)(unsafe.Add(a, uint32(b2+12)))
	dU = xb ^ jh
	xc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dU)>>(uint(cW)%32))&T)+uint32(_consts[11])))
	xd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dU)>>(uint(cX)%32))&T)+uint32(_consts[12])))
	xe = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dU)>>(uint(cY)%32))&T)+uint32(_consts[13])))
	xf = *(*int32)(unsafe.Add(a, uint32(dU&cZ<<(uint(c0)%32))+uint32(_consts[14])))
	jm = xc ^ (xd ^ (xe ^ xf))
	xg = *(*int32)(unsafe.Add(a, uint32(b2+8)))
	dV = xg ^ jf
	xh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dV)>>(uint(cW)%32))&T)+uint32(_consts[11])))
	xi = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dV)>>(uint(cX)%32))&T)+uint32(_consts[12])))
	xj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dV)>>(uint(cY)%32))&T)+uint32(_consts[13])))
	xk = *(*int32)(unsafe.Add(a, uint32(dV&cZ<<(uint(c0)%32))+uint32(_consts[14])))
	jn = xh ^ (xi ^ (xj ^ xk))
	xl = *(*int32)(unsafe.Add(a, uint32(b2+4)))
	dW = xl ^ jg
	xm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dW)>>(uint(cW)%32))&T)+uint32(_consts[11])))
	xn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dW)>>(uint(cX)%32))&T)+uint32(_consts[12])))
	xo = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dW)>>(uint(cY)%32))&T)+uint32(_consts[13])))
	xp = *(*int32)(unsafe.Add(a, uint32(dW&cZ<<(uint(c0)%32))+uint32(_consts[14])))
	jo = xm ^ (xn ^ (xo ^ xp))
	jp = jj - 1
	if jp != 0 {
		je = jk
		b2 = b2 + 20
		jf = jn
		jg = jo
		jh = jm
		ji = jl
		jj = jp
		goto cE
	}
	jq = 20
	jr = jk
	b3 = b1 + fs*jq - jq
	js = jn
	jt = jo
	ju = jm
	jv = jl
cF:
	xq = *(*int32)(unsafe.Add(a, uint32(b3)+16))
	xr = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	xs = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	xt = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	xu = *(*int32)(unsafe.Add(a, uint32(b3)))
	jw = xu ^ jr
	t = 8
	u = 255
	v = 2
	xv = *(*int32)(unsafe.Add(a, uint32(jw&u<<(uint(v)%32))+uint32(_consts[10])))
	jx = int32(uint32(jw)>>(uint(t)%32)) ^ xv
	xw = *(*int32)(unsafe.Add(a, uint32(jx&u<<(uint(v)%32))+uint32(_consts[10])))
	jy = int32(uint32(jx)>>(uint(t)%32)) ^ xw
	xx = *(*int32)(unsafe.Add(a, uint32(jy&u<<(uint(v)%32))+uint32(_consts[10])))
	jz = int32(uint32(jy)>>(uint(t)%32)) ^ xx
	xy = *(*int32)(unsafe.Add(a, uint32(jz&u<<(uint(v)%32))+uint32(_consts[10])))
	jA = xt ^ (xy ^ jt) ^ int32(uint32(jz)>>(uint(t)%32))
	xz = *(*int32)(unsafe.Add(a, uint32(jA&u<<(uint(v)%32))+uint32(_consts[10])))
	jB = int32(uint32(jA)>>(uint(t)%32)) ^ xz
	xA = *(*int32)(unsafe.Add(a, uint32(jB&u<<(uint(v)%32))+uint32(_consts[10])))
	jC = int32(uint32(jB)>>(uint(t)%32)) ^ xA
	xB = *(*int32)(unsafe.Add(a, uint32(jC&u<<(uint(v)%32))+uint32(_consts[10])))
	jD = int32(uint32(jC)>>(uint(t)%32)) ^ xB
	xC = *(*int32)(unsafe.Add(a, uint32(jD&u<<(uint(v)%32))+uint32(_consts[10])))
	jE = xs ^ (xC ^ js) ^ int32(uint32(jD)>>(uint(t)%32))
	xD = *(*int32)(unsafe.Add(a, uint32(jE&u<<(uint(v)%32))+uint32(_consts[10])))
	jF = int32(uint32(jE)>>(uint(t)%32)) ^ xD
	xE = *(*int32)(unsafe.Add(a, uint32(jF&u<<(uint(v)%32))+uint32(_consts[10])))
	jG = int32(uint32(jF)>>(uint(t)%32)) ^ xE
	xF = *(*int32)(unsafe.Add(a, uint32(jG&u<<(uint(v)%32))+uint32(_consts[10])))
	jH = int32(uint32(jG)>>(uint(t)%32)) ^ xF
	xG = *(*int32)(unsafe.Add(a, uint32(jH&u<<(uint(v)%32))+uint32(_consts[10])))
	jI = xr ^ (xG ^ ju) ^ int32(uint32(jH)>>(uint(t)%32))
	xH = *(*int32)(unsafe.Add(a, uint32(jI&u<<(uint(v)%32))+uint32(_consts[10])))
	jJ = int32(uint32(jI)>>(uint(t)%32)) ^ xH
	xI = *(*int32)(unsafe.Add(a, uint32(jJ&u<<(uint(v)%32))+uint32(_consts[10])))
	jK = int32(uint32(jJ)>>(uint(t)%32)) ^ xI
	xJ = *(*int32)(unsafe.Add(a, uint32(jK&u<<(uint(v)%32))+uint32(_consts[10])))
	jL = int32(uint32(jK)>>(uint(t)%32)) ^ xJ
	xK = *(*int32)(unsafe.Add(a, uint32(jL&u<<(uint(v)%32))+uint32(_consts[10])))
	jM = xq ^ (xK ^ jv) ^ int32(uint32(jL)>>(uint(t)%32))
	xL = *(*int32)(unsafe.Add(a, uint32(jM&u<<(uint(v)%32))+uint32(_consts[10])))
	jN = int32(uint32(jM)>>(uint(t)%32)) ^ xL
	xM = *(*int32)(unsafe.Add(a, uint32(jN&u<<(uint(v)%32))+uint32(_consts[10])))
	jO = int32(uint32(jN)>>(uint(t)%32)) ^ xM
	xN = *(*int32)(unsafe.Add(a, uint32(jO&u<<(uint(v)%32))+uint32(_consts[10])))
	jP = int32(uint32(jO)>>(uint(t)%32)) ^ xN
	xO = *(*int32)(unsafe.Add(a, uint32(jP&u<<(uint(v)%32))+uint32(_consts[10])))
	ft = int32(uint32(jP)>>(uint(t)%32)) ^ xO
	fu = b3 + 20
	dX = cz + fs*-20
	goto cz
R:
	cy = fo
	b1 = i5
	cz = i6
	goto m
S:
	cy = fq
	b1 = i7
	cz = i8
	goto m
T:
	cy = fr
	b1 = ja
	cz = jb
	goto m
cD:
	jr = cy
	b3 = b1
	js = aY
	jt = aY
	ju = aY
	jv = aY
	goto cF
cA:
	fv = ft
	ar = fu
	jQ = dX
cG:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	xP = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	bq = 255
	aZ = 2
	xQ = *(*int32)(unsafe.Add(a, uint32((xP^fv)&bq<<(uint(aZ)%32))+uint32(_consts[10])))
	as = 8
	jR = xQ ^ int32(uint32(fv)>>(uint(as)%32))
	xR = int32(*(*uint8)(unsafe.Add(a, uint32(ar+1))))
	xS = *(*int32)(unsafe.Add(a, uint32((xR^jR)&bq<<(uint(aZ)%32))+uint32(_consts[10])))
	jS = int32(uint32(jR)>>(uint(as)%32)) ^ xS
	xT = int32(*(*uint8)(unsafe.Add(a, uint32(ar+aZ))))
	xU = *(*int32)(unsafe.Add(a, uint32((xT^jS)&bq<<(uint(aZ)%32))+uint32(_consts[10])))
	jT = int32(uint32(jS)>>(uint(as)%32)) ^ xU
	xV = int32(*(*uint8)(unsafe.Add(a, uint32(ar+3))))
	xW = *(*int32)(unsafe.Add(a, uint32((xV^jT)&bq<<(uint(aZ)%32))+uint32(_consts[10])))
	jU = int32(uint32(jT)>>(uint(as)%32)) ^ xW
	xX = int32(*(*uint8)(unsafe.Add(a, uint32(ar+4))))
	xY = *(*int32)(unsafe.Add(a, uint32((xX^jU)&bq<<(uint(aZ)%32))+uint32(_consts[10])))
	jV = int32(uint32(jU)>>(uint(as)%32)) ^ xY
	xZ = int32(*(*uint8)(unsafe.Add(a, uint32(ar+5))))
	x0 = *(*int32)(unsafe.Add(a, uint32((xZ^jV)&bq<<(uint(aZ)%32))+uint32(_consts[10])))
	jW = int32(uint32(jV)>>(uint(as)%32)) ^ x0
	x1 = int32(*(*uint8)(unsafe.Add(a, uint32(ar+6))))
	x2 = *(*int32)(unsafe.Add(a, uint32((x1^jW)&bq<<(uint(aZ)%32))+uint32(_consts[10])))
	jX = int32(uint32(jW)>>(uint(as)%32)) ^ x2
	jY = 7
	x3 = int32(*(*uint8)(unsafe.Add(a, uint32(ar+jY))))
	x4 = *(*int32)(unsafe.Add(a, uint32((x3^jX)&bq<<(uint(aZ)%32))+uint32(_consts[10])))
	jZ = int32(uint32(jX)>>(uint(as)%32)) ^ x4
	j0 = ar + as
	fw = jQ - as
	if uint32(jY) < uint32(fw) {
		fv = jZ
		ar = j0
		jQ = fw
		goto cG
	}
	dY = jZ
	br = j0
	bs = fw
	goto cB
b1:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	yk = int32(*(*uint16)(unsafe.Add(a, uint32(j4)+20)))
	j6 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	fD = yk - j6
	j7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(j7) < uint32(b4+fD) {
		goto cH
	}
	dc = b4
	eg = fD
	mw = j5
	mx = j6
cI:
	if eg != 0 {
		goto cJ
	}
cK:
	B2 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gb = eg + B2
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = gb
	B3 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	B4 = *(*int32)(unsafe.Add(a, uint32(B3)+44))
	if B4 == 0 {
		goto U
	}
	if uint32(gb) <= uint32(dc) {
		goto U
	}
	B5 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	B6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	af = B6 + dc
	cc = gb - dc
	a5 = 0
	if af == a5 {
		goto cL
	}
	eh = B5 ^ -1
	if 23 <= uint32(cc) {
		goto cM
	}
	gh = eh
	gi = af
	en = cc
cN:
	if 8 <= uint32(en) {
		goto cO
	}
	eo = gh
	bD = gi
	bE = en
cP:
	if bE == 0 {
		bF = eo
		goto d
	}
	Dj = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	Dk = *(*int32)(unsafe.Add(a, uint32((Dj^eo)&255<<2)+uint32(_consts[10])))
	gl = Dk ^ int32(uint32(eo)>>8)
	if bE == 1 {
		bF = gl
		goto d
	}
	Dl = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+1)))
	nv = 2
	Dm = *(*int32)(unsafe.Add(a, uint32((Dl^gl)&255<<(uint(nv)%32))+uint32(_consts[10])))
	gm = Dm ^ int32(uint32(gl)>>8)
	if bE == nv {
		bF = gm
		goto d
	}
	Dn = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+2)))
	Do = *(*int32)(unsafe.Add(a, uint32((Dn^gm)&255<<2)+uint32(_consts[10])))
	gn = Do ^ int32(uint32(gm)>>8)
	if bE == 3 {
		bF = gn
		goto d
	}
	Dp = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+3)))
	Dq = *(*int32)(unsafe.Add(a, uint32((Dp^gn)&255<<2)+uint32(_consts[10])))
	gp = Dq ^ int32(uint32(gn)>>8)
	if bE == 4 {
		bF = gp
		goto d
	}
	Dr = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+4)))
	Ds = *(*int32)(unsafe.Add(a, uint32((Dr^gp)&255<<2)+uint32(_consts[10])))
	gq = Ds ^ int32(uint32(gp)>>8)
	if bE == 5 {
		bF = gq
		goto d
	}
	Dt = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+5)))
	Du = *(*int32)(unsafe.Add(a, uint32((Dt^gq)&255<<2)+uint32(_consts[10])))
	gr = Du ^ int32(uint32(gq)>>8)
	if bE == 6 {
		bF = gr
		goto d
	}
	Dv = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+6)))
	Dw = *(*int32)(unsafe.Add(a, uint32((Dv^gr)&255<<2)+uint32(_consts[10])))
	bF = Dw ^ int32(uint32(gr)>>8)
d:
	nw = bF ^ -1
cQ:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = nw
U:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	goto b2
cH:
	dZ = j7 - b4
	if dZ != 0 {
		goto cR
	}
cS:
	fE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fE
	yp = *(*int32)(unsafe.Add(a, uint32(c)+28))
	yq = *(*int32)(unsafe.Add(a, uint32(yp)+44))
	if yq == 0 {
		goto V
	}
	if uint32(fE) <= uint32(b4) {
		goto V
	}
	yr = *(*int32)(unsafe.Add(a, uint32(e)+48))
	ys = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ad = ys + b4
	b5 = fE - b4
	a0 = 0
	if ad == a0 {
		goto cT
	}
	d0 = yr ^ -1
	if 23 <= uint32(b5) {
		goto cU
	}
	fK = d0
	fL = ad
	d6 = b5
cV:
	if 8 <= uint32(d6) {
		goto cW
	}
	d7 = fK
	bv = fL
	bw = d6
cX:
	if bw == 0 {
		bx = d7
		goto e
	}
	zF = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	zG = *(*int32)(unsafe.Add(a, uint32((zF^d7)&255<<2)+uint32(_consts[10])))
	fO = zG ^ int32(uint32(d7)>>8)
	if bw == 1 {
		bx = fO
		goto e
	}
	zH = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+1)))
	k5 = 2
	zI = *(*int32)(unsafe.Add(a, uint32((zH^fO)&255<<(uint(k5)%32))+uint32(_consts[10])))
	fP = zI ^ int32(uint32(fO)>>8)
	if bw == k5 {
		bx = fP
		goto e
	}
	zJ = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+2)))
	zK = *(*int32)(unsafe.Add(a, uint32((zJ^fP)&255<<2)+uint32(_consts[10])))
	fQ = zK ^ int32(uint32(fP)>>8)
	if bw == 3 {
		bx = fQ
		goto e
	}
	zL = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+3)))
	zM = *(*int32)(unsafe.Add(a, uint32((zL^fQ)&255<<2)+uint32(_consts[10])))
	fR = zM ^ int32(uint32(fQ)>>8)
	if bw == 4 {
		bx = fR
		goto e
	}
	zN = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+4)))
	zO = *(*int32)(unsafe.Add(a, uint32((zN^fR)&255<<2)+uint32(_consts[10])))
	fS = zO ^ int32(uint32(fR)>>8)
	if bw == 5 {
		bx = fS
		goto e
	}
	zP = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+5)))
	zQ = *(*int32)(unsafe.Add(a, uint32((zP^fS)&255<<2)+uint32(_consts[10])))
	fT = zQ ^ int32(uint32(fS)>>8)
	if bw == 6 {
		bx = fT
		goto e
	}
	zR = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+6)))
	zS = *(*int32)(unsafe.Add(a, uint32((zR^fT)&255<<2)+uint32(_consts[10])))
	bx = zS ^ int32(uint32(fT)>>8)
e:
	k6 = bx ^ -1
cY:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = k6
V:
	zT = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = dZ + zT
	h = *(*int32)(unsafe.Add(a, uint32(e)+28))
	k7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[7])))
	if k7 == 16 {
		goto cZ
	}
	if k7 < 8 {
		goto c0
	}
	lc = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = lc + 1
	zY = *(*int32)(unsafe.Add(a, uint32(h)+8))
	zZ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[8]))))
	*(*uint8)(unsafe.Add(a, uint32(lc+zY))) = uint8(zZ)
	z0 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(h)+uint32(_consts[8]))) = uint16(z0)
	z1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[7])))
	ld = z1 - 8
c1:
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[7]))) = ld
c0:
	le = *(*int32)(unsafe.Add(a, uint32(h)+20))
	lf = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if uint32(le) < uint32(lf) {
		goto c2
	}
	av = lf
c3:
	if av == 0 {
		goto W
	}
	if av != 0 {
		goto c4
	}
c5:
	z4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = z4 + av
	z5 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = z5 + av
	z6 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = z6 + av
	z7 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = z7 - av
	lg = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = lg - av
	if av != lg {
		goto W
	}
	z8 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = z8
W:
	z9 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if z9 != 0 {
		goto O
	}
	fU = fD - dZ
	lh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(lh) < uint32(fU) {
		goto c6
	}
	mv = fU
c7:
	BY = *(*int32)(unsafe.Add(a, uint32(c)+32))
	BZ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	B0 = *(*int32)(unsafe.Add(a, uint32(BZ)+16))
	dc = 0
	eg = mv
	mw = B0
	mx = BY
	goto cI
cR:
	yl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ym = *(*int32)(unsafe.Add(a, uint32(c)+28))
	yn = *(*int32)(unsafe.Add(a, uint32(ym)+16))
	yo = *(*int32)(unsafe.Add(a, uint32(c)+32))
	base.MemoryCopy(m, yl+b4, yn+yo, dZ)
	goto cS
cT:
	k6 = 0
	goto cY
cU:
	if ad&3 == 0 {
		cA = d0
		b6 = ad
		cB = b5
		goto n
	}
	yt = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	yu = *(*int32)(unsafe.Add(a, uint32((yt^d0)&255<<2)+uint32(_consts[10])))
	fF = yu ^ int32(uint32(d0)>>8)
	j8 = 1
	j9 = ad + j8
	ka = b5 - j8
	if ka == 0 {
		goto X
	}
	if j9&3 == 0 {
		goto X
	}
	yv = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1)))
	fG = 2
	yw = *(*int32)(unsafe.Add(a, uint32((yv^fF)&255<<(uint(fG)%32))+uint32(_consts[10])))
	fH = yw ^ int32(uint32(fF)>>8)
	kb = ad + fG
	kc = b5 - fG
	if kc == 0 {
		goto Y
	}
	if kb&3 == 0 {
		goto Y
	}
	yx = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+2)))
	yy = *(*int32)(unsafe.Add(a, uint32((yx^fH)&255<<2)+uint32(_consts[10])))
	fI = yy ^ int32(uint32(fH)>>8)
	kd = 3
	ke = ad + kd
	kf = b5 - kd
	if kf == 0 {
		goto Z
	}
	if ke&3 == 0 {
		goto Z
	}
	yz = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+3)))
	yA = *(*int32)(unsafe.Add(a, uint32((yz^fI)&255<<2)+uint32(_consts[10])))
	kg = 4
	cA = yA ^ int32(uint32(fI)>>8)
	b6 = ad + kg
	cB = b5 - kg
n:
	fJ = base.I32_div_u_s(cB, int32(20))
	kh = fJ - 1
	if kh == 0 {
		goto c8
	}
	ki = cA
	b7 = b6
	kj = a0
	kk = a0
	kl = a0
	km = a0
	kn = kh
c9:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	yB = *(*int32)(unsafe.Add(a, uint32(b7)))
	d1 = yB ^ ki
	c1 = 22
	U = 1020
	yC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d1)>>(uint(c1)%32))&U)+uint32(_consts[11])))
	c2 = 14
	yD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d1)>>(uint(c2)%32))&U)+uint32(_consts[12])))
	c3 = 6
	yE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d1)>>(uint(c3)%32))&U)+uint32(_consts[13])))
	c4 = 255
	c5 = 2
	yF = *(*int32)(unsafe.Add(a, uint32(d1&c4<<(uint(c5)%32))+uint32(_consts[14])))
	ko = yC ^ (yD ^ (yE ^ yF))
	yG = *(*int32)(unsafe.Add(a, uint32(b7+16)))
	d2 = yG ^ km
	yH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d2)>>(uint(c1)%32))&U)+uint32(_consts[11])))
	yI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d2)>>(uint(c2)%32))&U)+uint32(_consts[12])))
	yJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d2)>>(uint(c3)%32))&U)+uint32(_consts[13])))
	yK = *(*int32)(unsafe.Add(a, uint32(d2&c4<<(uint(c5)%32))+uint32(_consts[14])))
	kp = yH ^ (yI ^ (yJ ^ yK))
	yL = *(*int32)(unsafe.Add(a, uint32(b7+12)))
	d3 = yL ^ kl
	yM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d3)>>(uint(c1)%32))&U)+uint32(_consts[11])))
	yN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d3)>>(uint(c2)%32))&U)+uint32(_consts[12])))
	yO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d3)>>(uint(c3)%32))&U)+uint32(_consts[13])))
	yP = *(*int32)(unsafe.Add(a, uint32(d3&c4<<(uint(c5)%32))+uint32(_consts[14])))
	kq = yM ^ (yN ^ (yO ^ yP))
	yQ = *(*int32)(unsafe.Add(a, uint32(b7+8)))
	d4 = yQ ^ kj
	yR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d4)>>(uint(c1)%32))&U)+uint32(_consts[11])))
	yS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d4)>>(uint(c2)%32))&U)+uint32(_consts[12])))
	yT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d4)>>(uint(c3)%32))&U)+uint32(_consts[13])))
	yU = *(*int32)(unsafe.Add(a, uint32(d4&c4<<(uint(c5)%32))+uint32(_consts[14])))
	kr = yR ^ (yS ^ (yT ^ yU))
	yV = *(*int32)(unsafe.Add(a, uint32(b7+4)))
	d5 = yV ^ kk
	yW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d5)>>(uint(c1)%32))&U)+uint32(_consts[11])))
	yX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d5)>>(uint(c2)%32))&U)+uint32(_consts[12])))
	yY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d5)>>(uint(c3)%32))&U)+uint32(_consts[13])))
	yZ = *(*int32)(unsafe.Add(a, uint32(d5&c4<<(uint(c5)%32))+uint32(_consts[14])))
	ks = yW ^ (yX ^ (yY ^ yZ))
	kt = kn - 1
	if kt != 0 {
		ki = ko
		b7 = b7 + 20
		kj = kr
		kk = ks
		kl = kq
		km = kp
		kn = kt
		goto c9
	}
	ku = 20
	kv = ko
	b8 = b6 + fJ*ku - ku
	kw = kr
	kx = ks
	ky = kq
	kz = kp
da:
	y0 = *(*int32)(unsafe.Add(a, uint32(b8)+16))
	y1 = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	y2 = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	y3 = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	y4 = *(*int32)(unsafe.Add(a, uint32(b8)))
	kA = y4 ^ kv
	w = 8
	x = 255
	y = 2
	y5 = *(*int32)(unsafe.Add(a, uint32(kA&x<<(uint(y)%32))+uint32(_consts[10])))
	kB = int32(uint32(kA)>>(uint(w)%32)) ^ y5
	y6 = *(*int32)(unsafe.Add(a, uint32(kB&x<<(uint(y)%32))+uint32(_consts[10])))
	kC = int32(uint32(kB)>>(uint(w)%32)) ^ y6
	y7 = *(*int32)(unsafe.Add(a, uint32(kC&x<<(uint(y)%32))+uint32(_consts[10])))
	kD = int32(uint32(kC)>>(uint(w)%32)) ^ y7
	y8 = *(*int32)(unsafe.Add(a, uint32(kD&x<<(uint(y)%32))+uint32(_consts[10])))
	kE = y3 ^ (y8 ^ kx) ^ int32(uint32(kD)>>(uint(w)%32))
	y9 = *(*int32)(unsafe.Add(a, uint32(kE&x<<(uint(y)%32))+uint32(_consts[10])))
	kF = int32(uint32(kE)>>(uint(w)%32)) ^ y9
	za = *(*int32)(unsafe.Add(a, uint32(kF&x<<(uint(y)%32))+uint32(_consts[10])))
	kG = int32(uint32(kF)>>(uint(w)%32)) ^ za
	zb = *(*int32)(unsafe.Add(a, uint32(kG&x<<(uint(y)%32))+uint32(_consts[10])))
	kH = int32(uint32(kG)>>(uint(w)%32)) ^ zb
	zc = *(*int32)(unsafe.Add(a, uint32(kH&x<<(uint(y)%32))+uint32(_consts[10])))
	kI = y2 ^ (zc ^ kw) ^ int32(uint32(kH)>>(uint(w)%32))
	zd = *(*int32)(unsafe.Add(a, uint32(kI&x<<(uint(y)%32))+uint32(_consts[10])))
	kJ = int32(uint32(kI)>>(uint(w)%32)) ^ zd
	ze = *(*int32)(unsafe.Add(a, uint32(kJ&x<<(uint(y)%32))+uint32(_consts[10])))
	kK = int32(uint32(kJ)>>(uint(w)%32)) ^ ze
	zf = *(*int32)(unsafe.Add(a, uint32(kK&x<<(uint(y)%32))+uint32(_consts[10])))
	kL = int32(uint32(kK)>>(uint(w)%32)) ^ zf
	zg = *(*int32)(unsafe.Add(a, uint32(kL&x<<(uint(y)%32))+uint32(_consts[10])))
	kM = y1 ^ (zg ^ ky) ^ int32(uint32(kL)>>(uint(w)%32))
	zh = *(*int32)(unsafe.Add(a, uint32(kM&x<<(uint(y)%32))+uint32(_consts[10])))
	kN = int32(uint32(kM)>>(uint(w)%32)) ^ zh
	zi = *(*int32)(unsafe.Add(a, uint32(kN&x<<(uint(y)%32))+uint32(_consts[10])))
	kO = int32(uint32(kN)>>(uint(w)%32)) ^ zi
	zj = *(*int32)(unsafe.Add(a, uint32(kO&x<<(uint(y)%32))+uint32(_consts[10])))
	kP = int32(uint32(kO)>>(uint(w)%32)) ^ zj
	zk = *(*int32)(unsafe.Add(a, uint32(kP&x<<(uint(y)%32))+uint32(_consts[10])))
	kQ = y0 ^ (zk ^ kz) ^ int32(uint32(kP)>>(uint(w)%32))
	zl = *(*int32)(unsafe.Add(a, uint32(kQ&x<<(uint(y)%32))+uint32(_consts[10])))
	kR = int32(uint32(kQ)>>(uint(w)%32)) ^ zl
	zm = *(*int32)(unsafe.Add(a, uint32(kR&x<<(uint(y)%32))+uint32(_consts[10])))
	kS = int32(uint32(kR)>>(uint(w)%32)) ^ zm
	zn = *(*int32)(unsafe.Add(a, uint32(kS&x<<(uint(y)%32))+uint32(_consts[10])))
	kT = int32(uint32(kS)>>(uint(w)%32)) ^ zn
	zo = *(*int32)(unsafe.Add(a, uint32(kT&x<<(uint(y)%32))+uint32(_consts[10])))
	fK = int32(uint32(kT)>>(uint(w)%32)) ^ zo
	fL = b8 + 20
	d6 = cB + fJ*-20
	goto cV
X:
	cA = fF
	b6 = j9
	cB = ka
	goto n
Y:
	cA = fH
	b6 = kb
	cB = kc
	goto n
Z:
	cA = fI
	b6 = ke
	cB = kf
	goto n
c8:
	kv = cA
	b8 = b6
	kw = a0
	kx = a0
	ky = a0
	kz = a0
	goto da
cW:
	fM = fK
	at = fL
	kU = d6
db:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	zp = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	bu = 255
	a1 = 2
	zq = *(*int32)(unsafe.Add(a, uint32((zp^fM)&bu<<(uint(a1)%32))+uint32(_consts[10])))
	au = 8
	kV = zq ^ int32(uint32(fM)>>(uint(au)%32))
	zr = int32(*(*uint8)(unsafe.Add(a, uint32(at+1))))
	zs = *(*int32)(unsafe.Add(a, uint32((zr^kV)&bu<<(uint(a1)%32))+uint32(_consts[10])))
	kW = int32(uint32(kV)>>(uint(au)%32)) ^ zs
	zt = int32(*(*uint8)(unsafe.Add(a, uint32(at+a1))))
	zu = *(*int32)(unsafe.Add(a, uint32((zt^kW)&bu<<(uint(a1)%32))+uint32(_consts[10])))
	kX = int32(uint32(kW)>>(uint(au)%32)) ^ zu
	zv = int32(*(*uint8)(unsafe.Add(a, uint32(at+3))))
	zw = *(*int32)(unsafe.Add(a, uint32((zv^kX)&bu<<(uint(a1)%32))+uint32(_consts[10])))
	kY = int32(uint32(kX)>>(uint(au)%32)) ^ zw
	zx = int32(*(*uint8)(unsafe.Add(a, uint32(at+4))))
	zy = *(*int32)(unsafe.Add(a, uint32((zx^kY)&bu<<(uint(a1)%32))+uint32(_consts[10])))
	kZ = int32(uint32(kY)>>(uint(au)%32)) ^ zy
	zz = int32(*(*uint8)(unsafe.Add(a, uint32(at+5))))
	zA = *(*int32)(unsafe.Add(a, uint32((zz^kZ)&bu<<(uint(a1)%32))+uint32(_consts[10])))
	k0 = int32(uint32(kZ)>>(uint(au)%32)) ^ zA
	zB = int32(*(*uint8)(unsafe.Add(a, uint32(at+6))))
	zC = *(*int32)(unsafe.Add(a, uint32((zB^k0)&bu<<(uint(a1)%32))+uint32(_consts[10])))
	k1 = int32(uint32(k0)>>(uint(au)%32)) ^ zC
	k2 = 7
	zD = int32(*(*uint8)(unsafe.Add(a, uint32(at+k2))))
	zE = *(*int32)(unsafe.Add(a, uint32((zD^k1)&bu<<(uint(a1)%32))+uint32(_consts[10])))
	k3 = int32(uint32(k1)>>(uint(au)%32)) ^ zE
	k4 = at + au
	fN = kU - au
	if uint32(k2) < uint32(fN) {
		fM = k3
		at = k4
		kU = fN
		goto db
	}
	d7 = k3
	bv = k4
	bw = fN
	goto cX
cZ:
	k8 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	k9 = 1
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = k8 + k9
	zU = *(*int32)(unsafe.Add(a, uint32(h)+8))
	zV = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[8]))))
	*(*uint8)(unsafe.Add(a, uint32(k8+zU))) = uint8(zV)
	la = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = la + k9
	zW = *(*int32)(unsafe.Add(a, uint32(h)+8))
	zX = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[9]))))
	*(*uint8)(unsafe.Add(a, uint32(la+zW))) = uint8(zX)
	lb = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+uint32(_consts[8]))) = uint16(lb)
	ld = lb
	goto c1
c2:
	av = le
	goto c3
c4:
	z2 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	z3 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	base.MemoryCopy(m, z2, z3, av)
	goto c5
c6:
	li = fU
	c6 = lh
dc:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if c6 != 0 {
		goto dd
	}
de:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a2
	Ae = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Af = *(*int32)(unsafe.Add(a, uint32(Ae)+44))
	if Af == 0 {
		goto aa
	}
	if a2 == 0 {
		goto aa
	}
	Ag = *(*int32)(unsafe.Add(a, uint32(e)+48))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a3 = 0
	if ae == a3 {
		goto df
	}
	d8 = Ag ^ -1
	if 23 <= uint32(a2) {
		goto dg
	}
	f0 = d8
	f1 = ae
	ee = a2
dh:
	if 8 <= uint32(ee) {
		goto di
	}
	ef = f0
	bz = f1
	bA = ee
dj:
	if bA == 0 {
		bB = ef
		goto f
	}
	Bt = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	Bu = *(*int32)(unsafe.Add(a, uint32((Bt^ef)&255<<2)+uint32(_consts[10])))
	f4 = Bu ^ int32(uint32(ef)>>8)
	if bA == 1 {
		bB = f4
		goto f
	}
	Bv = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+1)))
	mi = 2
	Bw = *(*int32)(unsafe.Add(a, uint32((Bv^f4)&255<<(uint(mi)%32))+uint32(_consts[10])))
	f5 = Bw ^ int32(uint32(f4)>>8)
	if bA == mi {
		bB = f5
		goto f
	}
	Bx = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+2)))
	By = *(*int32)(unsafe.Add(a, uint32((Bx^f5)&255<<2)+uint32(_consts[10])))
	f6 = By ^ int32(uint32(f5)>>8)
	if bA == 3 {
		bB = f6
		goto f
	}
	Bz = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+3)))
	BA = *(*int32)(unsafe.Add(a, uint32((Bz^f6)&255<<2)+uint32(_consts[10])))
	f7 = BA ^ int32(uint32(f6)>>8)
	if bA == 4 {
		bB = f7
		goto f
	}
	BB = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+4)))
	BC = *(*int32)(unsafe.Add(a, uint32((BB^f7)&255<<2)+uint32(_consts[10])))
	f8 = BC ^ int32(uint32(f7)>>8)
	if bA == 5 {
		bB = f8
		goto f
	}
	BD = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+5)))
	BE = *(*int32)(unsafe.Add(a, uint32((BD^f8)&255<<2)+uint32(_consts[10])))
	f9 = BE ^ int32(uint32(f8)>>8)
	if bA == 6 {
		bB = f9
		goto f
	}
	BF = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+6)))
	BG = *(*int32)(unsafe.Add(a, uint32((BF^f9)&255<<2)+uint32(_consts[10])))
	bB = BG ^ int32(uint32(f9)>>8)
f:
	mj = bB ^ -1
dk:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = mj
aa:
	BH = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c6 + BH
	i = *(*int32)(unsafe.Add(a, uint32(e)+28))
	mk = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[7])))
	if mk == 16 {
		goto dl
	}
	if mk < 8 {
		goto dm
	}
	mp = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = mp + 1
	BM = *(*int32)(unsafe.Add(a, uint32(i)+8))
	BN = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[8]))))
	*(*uint8)(unsafe.Add(a, uint32(mp+BM))) = uint8(BN)
	BO = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(i)+uint32(_consts[8]))) = uint16(BO)
	BP = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[7])))
	mq = BP - 8
dn:
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[7]))) = mq
dm:
	mr = *(*int32)(unsafe.Add(a, uint32(i)+20))
	ms = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if uint32(mr) < uint32(ms) {
		goto do
	}
	ay = ms
dp:
	if ay == 0 {
		goto ab
	}
	if ay != 0 {
		goto dq
	}
dr:
	BS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = BS + ay
	BT = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = BT + ay
	BU = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = BU + ay
	BV = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = BV - ay
	mt = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = mt - ay
	if ay != mt {
		goto ab
	}
	BW = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = BW
ab:
	BX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if BX != 0 {
		goto O
	}
	ga = li - c6
	mu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(mu) < uint32(ga) {
		li = ga
		c6 = mu
		goto dc
	}
	mv = ga
	goto c7
dd:
	Aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Ab = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Ac = *(*int32)(unsafe.Add(a, uint32(Ab)+16))
	Ad = *(*int32)(unsafe.Add(a, uint32(c)+32))
	base.MemoryCopy(m, Aa, Ac+Ad, c6)
	goto de
df:
	mj = 0
	goto dk
dg:
	if ae&3 == 0 {
		cC = d8
		b9 = ae
		cD = a2
		goto o
	}
	Ah = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	Ai = *(*int32)(unsafe.Add(a, uint32((Ah^d8)&255<<2)+uint32(_consts[10])))
	fV = Ai ^ int32(uint32(d8)>>8)
	lj = 1
	lk = ae + lj
	ll = a2 - lj
	if ll == 0 {
		goto ac
	}
	if lk&3 == 0 {
		goto ac
	}
	Aj = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+1)))
	fW = 2
	Ak = *(*int32)(unsafe.Add(a, uint32((Aj^fV)&255<<(uint(fW)%32))+uint32(_consts[10])))
	fX = Ak ^ int32(uint32(fV)>>8)
	lm = ae + fW
	ln = a2 - fW
	if ln == 0 {
		goto ad
	}
	if lm&3 == 0 {
		goto ad
	}
	Al = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+2)))
	Am = *(*int32)(unsafe.Add(a, uint32((Al^fX)&255<<2)+uint32(_consts[10])))
	fY = Am ^ int32(uint32(fX)>>8)
	lo = 3
	lp = ae + lo
	lq = a2 - lo
	if lq == 0 {
		goto ae
	}
	if lp&3 == 0 {
		goto ae
	}
	An = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+3)))
	Ao = *(*int32)(unsafe.Add(a, uint32((An^fY)&255<<2)+uint32(_consts[10])))
	lr = 4
	cC = Ao ^ int32(uint32(fY)>>8)
	b9 = ae + lr
	cD = a2 - lr
o:
	fZ = base.I32_div_u_s(cD, int32(20))
	ls = fZ - 1
	if ls == 0 {
		goto ds
	}
	lt = cC
	ca = b9
	lu = a3
	lv = a3
	lw = a3
	lx = a3
	ly = ls
dt:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	Ap = *(*int32)(unsafe.Add(a, uint32(ca)))
	d9 = Ap ^ lt
	c7 = 22
	V = 1020
	Aq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d9)>>(uint(c7)%32))&V)+uint32(_consts[11])))
	c8 = 14
	Ar = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d9)>>(uint(c8)%32))&V)+uint32(_consts[12])))
	c9 = 6
	As = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d9)>>(uint(c9)%32))&V)+uint32(_consts[13])))
	da = 255
	db = 2
	At = *(*int32)(unsafe.Add(a, uint32(d9&da<<(uint(db)%32))+uint32(_consts[14])))
	lz = Aq ^ (Ar ^ (As ^ At))
	Au = *(*int32)(unsafe.Add(a, uint32(ca+16)))
	ea = Au ^ lx
	Av = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ea)>>(uint(c7)%32))&V)+uint32(_consts[11])))
	Aw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ea)>>(uint(c8)%32))&V)+uint32(_consts[12])))
	Ax = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ea)>>(uint(c9)%32))&V)+uint32(_consts[13])))
	Ay = *(*int32)(unsafe.Add(a, uint32(ea&da<<(uint(db)%32))+uint32(_consts[14])))
	lA = Av ^ (Aw ^ (Ax ^ Ay))
	Az = *(*int32)(unsafe.Add(a, uint32(ca+12)))
	eb = Az ^ lw
	AA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eb)>>(uint(c7)%32))&V)+uint32(_consts[11])))
	AB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eb)>>(uint(c8)%32))&V)+uint32(_consts[12])))
	AC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eb)>>(uint(c9)%32))&V)+uint32(_consts[13])))
	AD = *(*int32)(unsafe.Add(a, uint32(eb&da<<(uint(db)%32))+uint32(_consts[14])))
	lB = AA ^ (AB ^ (AC ^ AD))
	AE = *(*int32)(unsafe.Add(a, uint32(ca+8)))
	ec = AE ^ lu
	AF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ec)>>(uint(c7)%32))&V)+uint32(_consts[11])))
	AG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ec)>>(uint(c8)%32))&V)+uint32(_consts[12])))
	AH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ec)>>(uint(c9)%32))&V)+uint32(_consts[13])))
	AI = *(*int32)(unsafe.Add(a, uint32(ec&da<<(uint(db)%32))+uint32(_consts[14])))
	lC = AF ^ (AG ^ (AH ^ AI))
	AJ = *(*int32)(unsafe.Add(a, uint32(ca+4)))
	ed = AJ ^ lv
	AK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ed)>>(uint(c7)%32))&V)+uint32(_consts[11])))
	AL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ed)>>(uint(c8)%32))&V)+uint32(_consts[12])))
	AM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ed)>>(uint(c9)%32))&V)+uint32(_consts[13])))
	AN = *(*int32)(unsafe.Add(a, uint32(ed&da<<(uint(db)%32))+uint32(_consts[14])))
	lD = AK ^ (AL ^ (AM ^ AN))
	lE = ly - 1
	if lE != 0 {
		lt = lz
		ca = ca + 20
		lu = lC
		lv = lD
		lw = lB
		lx = lA
		ly = lE
		goto dt
	}
	lF = 20
	lG = lz
	cb = b9 + fZ*lF - lF
	lH = lC
	lI = lD
	lJ = lB
	lK = lA
du:
	AO = *(*int32)(unsafe.Add(a, uint32(cb)+16))
	AP = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	AQ = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	AR = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	AS = *(*int32)(unsafe.Add(a, uint32(cb)))
	lL = AS ^ lG
	z = 8
	A = 255
	B = 2
	AT = *(*int32)(unsafe.Add(a, uint32(lL&A<<(uint(B)%32))+uint32(_consts[10])))
	lM = int32(uint32(lL)>>(uint(z)%32)) ^ AT
	AU = *(*int32)(unsafe.Add(a, uint32(lM&A<<(uint(B)%32))+uint32(_consts[10])))
	lN = int32(uint32(lM)>>(uint(z)%32)) ^ AU
	AV = *(*int32)(unsafe.Add(a, uint32(lN&A<<(uint(B)%32))+uint32(_consts[10])))
	lO = int32(uint32(lN)>>(uint(z)%32)) ^ AV
	AW = *(*int32)(unsafe.Add(a, uint32(lO&A<<(uint(B)%32))+uint32(_consts[10])))
	lP = AR ^ (AW ^ lI) ^ int32(uint32(lO)>>(uint(z)%32))
	AX = *(*int32)(unsafe.Add(a, uint32(lP&A<<(uint(B)%32))+uint32(_consts[10])))
	lQ = int32(uint32(lP)>>(uint(z)%32)) ^ AX
	AY = *(*int32)(unsafe.Add(a, uint32(lQ&A<<(uint(B)%32))+uint32(_consts[10])))
	lR = int32(uint32(lQ)>>(uint(z)%32)) ^ AY
	AZ = *(*int32)(unsafe.Add(a, uint32(lR&A<<(uint(B)%32))+uint32(_consts[10])))
	lS = int32(uint32(lR)>>(uint(z)%32)) ^ AZ
	A0 = *(*int32)(unsafe.Add(a, uint32(lS&A<<(uint(B)%32))+uint32(_consts[10])))
	lT = AQ ^ (A0 ^ lH) ^ int32(uint32(lS)>>(uint(z)%32))
	A1 = *(*int32)(unsafe.Add(a, uint32(lT&A<<(uint(B)%32))+uint32(_consts[10])))
	lU = int32(uint32(lT)>>(uint(z)%32)) ^ A1
	A2 = *(*int32)(unsafe.Add(a, uint32(lU&A<<(uint(B)%32))+uint32(_consts[10])))
	lV = int32(uint32(lU)>>(uint(z)%32)) ^ A2
	A3 = *(*int32)(unsafe.Add(a, uint32(lV&A<<(uint(B)%32))+uint32(_consts[10])))
	lW = int32(uint32(lV)>>(uint(z)%32)) ^ A3
	A4 = *(*int32)(unsafe.Add(a, uint32(lW&A<<(uint(B)%32))+uint32(_consts[10])))
	lX = AP ^ (A4 ^ lJ) ^ int32(uint32(lW)>>(uint(z)%32))
	A5 = *(*int32)(unsafe.Add(a, uint32(lX&A<<(uint(B)%32))+uint32(_consts[10])))
	lY = int32(uint32(lX)>>(uint(z)%32)) ^ A5
	A6 = *(*int32)(unsafe.Add(a, uint32(lY&A<<(uint(B)%32))+uint32(_consts[10])))
	lZ = int32(uint32(lY)>>(uint(z)%32)) ^ A6
	A7 = *(*int32)(unsafe.Add(a, uint32(lZ&A<<(uint(B)%32))+uint32(_consts[10])))
	l2 = int32(uint32(lZ)>>(uint(z)%32)) ^ A7
	A8 = *(*int32)(unsafe.Add(a, uint32(l2&A<<(uint(B)%32))+uint32(_consts[10])))
	l3 = AO ^ (A8 ^ lK) ^ int32(uint32(l2)>>(uint(z)%32))
	A9 = *(*int32)(unsafe.Add(a, uint32(l3&A<<(uint(B)%32))+uint32(_consts[10])))
	l4 = int32(uint32(l3)>>(uint(z)%32)) ^ A9
	Ba = *(*int32)(unsafe.Add(a, uint32(l4&A<<(uint(B)%32))+uint32(_consts[10])))
	l5 = int32(uint32(l4)>>(uint(z)%32)) ^ Ba
	Bb = *(*int32)(unsafe.Add(a, uint32(l5&A<<(uint(B)%32))+uint32(_consts[10])))
	l6 = int32(uint32(l5)>>(uint(z)%32)) ^ Bb
	Bc = *(*int32)(unsafe.Add(a, uint32(l6&A<<(uint(B)%32))+uint32(_consts[10])))
	f0 = int32(uint32(l6)>>(uint(z)%32)) ^ Bc
	f1 = cb + 20
	ee = cD + fZ*-20
	goto dh
ac:
	cC = fV
	b9 = lk
	cD = ll
	goto o
ad:
	cC = fX
	b9 = lm
	cD = ln
	goto o
ae:
	cC = fY
	b9 = lp
	cD = lq
	goto o
ds:
	lG = cC
	cb = b9
	lH = a3
	lI = a3
	lJ = a3
	lK = a3
	goto du
di:
	f2 = f0
	aw = f1
	l7 = ee
dv:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	Bd = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	by = 255
	a4 = 2
	Be = *(*int32)(unsafe.Add(a, uint32((Bd^f2)&by<<(uint(a4)%32))+uint32(_consts[10])))
	ax = 8
	l8 = Be ^ int32(uint32(f2)>>(uint(ax)%32))
	Bf = int32(*(*uint8)(unsafe.Add(a, uint32(aw+1))))
	Bg = *(*int32)(unsafe.Add(a, uint32((Bf^l8)&by<<(uint(a4)%32))+uint32(_consts[10])))
	l9 = int32(uint32(l8)>>(uint(ax)%32)) ^ Bg
	Bh = int32(*(*uint8)(unsafe.Add(a, uint32(aw+a4))))
	Bi = *(*int32)(unsafe.Add(a, uint32((Bh^l9)&by<<(uint(a4)%32))+uint32(_consts[10])))
	ma = int32(uint32(l9)>>(uint(ax)%32)) ^ Bi
	Bj = int32(*(*uint8)(unsafe.Add(a, uint32(aw+3))))
	Bk = *(*int32)(unsafe.Add(a, uint32((Bj^ma)&by<<(uint(a4)%32))+uint32(_consts[10])))
	mb = int32(uint32(ma)>>(uint(ax)%32)) ^ Bk
	Bl = int32(*(*uint8)(unsafe.Add(a, uint32(aw+4))))
	Bm = *(*int32)(unsafe.Add(a, uint32((Bl^mb)&by<<(uint(a4)%32))+uint32(_consts[10])))
	mc = int32(uint32(mb)>>(uint(ax)%32)) ^ Bm
	Bn = int32(*(*uint8)(unsafe.Add(a, uint32(aw+5))))
	Bo = *(*int32)(unsafe.Add(a, uint32((Bn^mc)&by<<(uint(a4)%32))+uint32(_consts[10])))
	md = int32(uint32(mc)>>(uint(ax)%32)) ^ Bo
	Bp = int32(*(*uint8)(unsafe.Add(a, uint32(aw+6))))
	Bq = *(*int32)(unsafe.Add(a, uint32((Bp^md)&by<<(uint(a4)%32))+uint32(_consts[10])))
	me = int32(uint32(md)>>(uint(ax)%32)) ^ Bq
	mf = 7
	Br = int32(*(*uint8)(unsafe.Add(a, uint32(aw+mf))))
	Bs = *(*int32)(unsafe.Add(a, uint32((Br^me)&by<<(uint(a4)%32))+uint32(_consts[10])))
	mg = int32(uint32(me)>>(uint(ax)%32)) ^ Bs
	mh = aw + ax
	f3 = l7 - ax
	if uint32(mf) < uint32(f3) {
		f2 = mg
		aw = mh
		l7 = f3
		goto dv
	}
	ef = mg
	bz = mh
	bA = f3
	goto dj
dl:
	ml = *(*int32)(unsafe.Add(a, uint32(i)+20))
	mm = 1
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ml + mm
	BI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	BJ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[8]))))
	*(*uint8)(unsafe.Add(a, uint32(ml+BI))) = uint8(BJ)
	mn = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = mn + mm
	BK = *(*int32)(unsafe.Add(a, uint32(i)+8))
	BL = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[9]))))
	*(*uint8)(unsafe.Add(a, uint32(mn+BK))) = uint8(BL)
	mo = 0
	*(*uint16)(unsafe.Add(a, uint32(i)+uint32(_consts[8]))) = uint16(mo)
	mq = mo
	goto dn
do:
	ay = mr
	goto dp
dq:
	BQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	BR = *(*int32)(unsafe.Add(a, uint32(i)+16))
	base.MemoryCopy(m, BQ, BR, ay)
	goto dr
cJ:
	B1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	base.MemoryCopy(m, B1+dc, mw+mx, eg)
	goto cK
cL:
	nw = 0
	goto cQ
cM:
	if af&3 == 0 {
		cE = eh
		cd = af
		cF = cc
		goto p
	}
	B7 = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	B8 = *(*int32)(unsafe.Add(a, uint32((B7^eh)&255<<2)+uint32(_consts[10])))
	gc = B8 ^ int32(uint32(eh)>>8)
	my = 1
	mz = af + my
	mA = cc - my
	if mA == 0 {
		goto af
	}
	if mz&3 == 0 {
		goto af
	}
	B9 = int32(*(*uint8)(unsafe.Add(a, uint32(af)+1)))
	gd = 2
	Ca = *(*int32)(unsafe.Add(a, uint32((B9^gc)&255<<(uint(gd)%32))+uint32(_consts[10])))
	ge = Ca ^ int32(uint32(gc)>>8)
	mB = af + gd
	mC = cc - gd
	if mC == 0 {
		goto ag
	}
	if mB&3 == 0 {
		goto ag
	}
	Cb = int32(*(*uint8)(unsafe.Add(a, uint32(af)+2)))
	Cc = *(*int32)(unsafe.Add(a, uint32((Cb^ge)&255<<2)+uint32(_consts[10])))
	gf = Cc ^ int32(uint32(ge)>>8)
	mD = 3
	mE = af + mD
	mF = cc - mD
	if mF == 0 {
		goto ah
	}
	if mE&3 == 0 {
		goto ah
	}
	Cd = int32(*(*uint8)(unsafe.Add(a, uint32(af)+3)))
	Ce = *(*int32)(unsafe.Add(a, uint32((Cd^gf)&255<<2)+uint32(_consts[10])))
	mG = 4
	cE = Ce ^ int32(uint32(gf)>>8)
	cd = af + mG
	cF = cc - mG
p:
	gg = base.I32_div_u_s(cF, int32(20))
	mH = gg - 1
	if mH == 0 {
		goto dw
	}
	mI = cE
	ce = cd
	mJ = a5
	mK = a5
	mL = a5
	mM = a5
	mN = mH
dx:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	Cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	ei = Cf ^ mI
	dd = 22
	W = 1020
	Cg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ei)>>(uint(dd)%32))&W)+uint32(_consts[11])))
	de = 14
	Ch = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ei)>>(uint(de)%32))&W)+uint32(_consts[12])))
	df = 6
	Ci = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ei)>>(uint(df)%32))&W)+uint32(_consts[13])))
	dg = 255
	dh = 2
	Cj = *(*int32)(unsafe.Add(a, uint32(ei&dg<<(uint(dh)%32))+uint32(_consts[14])))
	mO = Cg ^ (Ch ^ (Ci ^ Cj))
	Ck = *(*int32)(unsafe.Add(a, uint32(ce+16)))
	ej = Ck ^ mM
	Cl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ej)>>(uint(dd)%32))&W)+uint32(_consts[11])))
	Cm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ej)>>(uint(de)%32))&W)+uint32(_consts[12])))
	Cn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ej)>>(uint(df)%32))&W)+uint32(_consts[13])))
	Co = *(*int32)(unsafe.Add(a, uint32(ej&dg<<(uint(dh)%32))+uint32(_consts[14])))
	mP = Cl ^ (Cm ^ (Cn ^ Co))
	Cp = *(*int32)(unsafe.Add(a, uint32(ce+12)))
	ek = Cp ^ mL
	Cq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ek)>>(uint(dd)%32))&W)+uint32(_consts[11])))
	Cr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ek)>>(uint(de)%32))&W)+uint32(_consts[12])))
	Cs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ek)>>(uint(df)%32))&W)+uint32(_consts[13])))
	Ct = *(*int32)(unsafe.Add(a, uint32(ek&dg<<(uint(dh)%32))+uint32(_consts[14])))
	mQ = Cq ^ (Cr ^ (Cs ^ Ct))
	Cu = *(*int32)(unsafe.Add(a, uint32(ce+8)))
	el = Cu ^ mJ
	Cv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(el)>>(uint(dd)%32))&W)+uint32(_consts[11])))
	Cw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(el)>>(uint(de)%32))&W)+uint32(_consts[12])))
	Cx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(el)>>(uint(df)%32))&W)+uint32(_consts[13])))
	Cy = *(*int32)(unsafe.Add(a, uint32(el&dg<<(uint(dh)%32))+uint32(_consts[14])))
	mR = Cv ^ (Cw ^ (Cx ^ Cy))
	Cz = *(*int32)(unsafe.Add(a, uint32(ce+4)))
	em = Cz ^ mK
	CA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(em)>>(uint(dd)%32))&W)+uint32(_consts[11])))
	CB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(em)>>(uint(de)%32))&W)+uint32(_consts[12])))
	CC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(em)>>(uint(df)%32))&W)+uint32(_consts[13])))
	CD = *(*int32)(unsafe.Add(a, uint32(em&dg<<(uint(dh)%32))+uint32(_consts[14])))
	mS = CA ^ (CB ^ (CC ^ CD))
	mT = mN - 1
	if mT != 0 {
		mI = mO
		ce = ce + 20
		mJ = mR
		mK = mS
		mL = mQ
		mM = mP
		mN = mT
		goto dx
	}
	mU = 20
	mV = mO
	cf = cd + gg*mU - mU
	mW = mR
	mX = mS
	mY = mQ
	mZ = mP
dy:
	CE = *(*int32)(unsafe.Add(a, uint32(cf)+16))
	CF = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	CG = *(*int32)(unsafe.Add(a, uint32(cf)+8))
	CH = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	CI = *(*int32)(unsafe.Add(a, uint32(cf)))
	m0 = CI ^ mV
	C = 8
	D = 255
	E = 2
	CJ = *(*int32)(unsafe.Add(a, uint32(m0&D<<(uint(E)%32))+uint32(_consts[10])))
	m1 = int32(uint32(m0)>>(uint(C)%32)) ^ CJ
	CK = *(*int32)(unsafe.Add(a, uint32(m1&D<<(uint(E)%32))+uint32(_consts[10])))
	m2 = int32(uint32(m1)>>(uint(C)%32)) ^ CK
	CL = *(*int32)(unsafe.Add(a, uint32(m2&D<<(uint(E)%32))+uint32(_consts[10])))
	m3 = int32(uint32(m2)>>(uint(C)%32)) ^ CL
	CM = *(*int32)(unsafe.Add(a, uint32(m3&D<<(uint(E)%32))+uint32(_consts[10])))
	m4 = CH ^ (CM ^ mX) ^ int32(uint32(m3)>>(uint(C)%32))
	CN = *(*int32)(unsafe.Add(a, uint32(m4&D<<(uint(E)%32))+uint32(_consts[10])))
	m5 = int32(uint32(m4)>>(uint(C)%32)) ^ CN
	CO = *(*int32)(unsafe.Add(a, uint32(m5&D<<(uint(E)%32))+uint32(_consts[10])))
	m6 = int32(uint32(m5)>>(uint(C)%32)) ^ CO
	CP = *(*int32)(unsafe.Add(a, uint32(m6&D<<(uint(E)%32))+uint32(_consts[10])))
	m7 = int32(uint32(m6)>>(uint(C)%32)) ^ CP
	CQ = *(*int32)(unsafe.Add(a, uint32(m7&D<<(uint(E)%32))+uint32(_consts[10])))
	m8 = CG ^ (CQ ^ mW) ^ int32(uint32(m7)>>(uint(C)%32))
	CR = *(*int32)(unsafe.Add(a, uint32(m8&D<<(uint(E)%32))+uint32(_consts[10])))
	m9 = int32(uint32(m8)>>(uint(C)%32)) ^ CR
	CS = *(*int32)(unsafe.Add(a, uint32(m9&D<<(uint(E)%32))+uint32(_consts[10])))
	na = int32(uint32(m9)>>(uint(C)%32)) ^ CS
	CT = *(*int32)(unsafe.Add(a, uint32(na&D<<(uint(E)%32))+uint32(_consts[10])))
	nb = int32(uint32(na)>>(uint(C)%32)) ^ CT
	CU = *(*int32)(unsafe.Add(a, uint32(nb&D<<(uint(E)%32))+uint32(_consts[10])))
	nc = CF ^ (CU ^ mY) ^ int32(uint32(nb)>>(uint(C)%32))
	CV = *(*int32)(unsafe.Add(a, uint32(nc&D<<(uint(E)%32))+uint32(_consts[10])))
	nd = int32(uint32(nc)>>(uint(C)%32)) ^ CV
	CW = *(*int32)(unsafe.Add(a, uint32(nd&D<<(uint(E)%32))+uint32(_consts[10])))
	ne = int32(uint32(nd)>>(uint(C)%32)) ^ CW
	CX = *(*int32)(unsafe.Add(a, uint32(ne&D<<(uint(E)%32))+uint32(_consts[10])))
	nf = int32(uint32(ne)>>(uint(C)%32)) ^ CX
	CY = *(*int32)(unsafe.Add(a, uint32(nf&D<<(uint(E)%32))+uint32(_consts[10])))
	ng = CE ^ (CY ^ mZ) ^ int32(uint32(nf)>>(uint(C)%32))
	CZ = *(*int32)(unsafe.Add(a, uint32(ng&D<<(uint(E)%32))+uint32(_consts[10])))
	nh = int32(uint32(ng)>>(uint(C)%32)) ^ CZ
	C0 = *(*int32)(unsafe.Add(a, uint32(nh&D<<(uint(E)%32))+uint32(_consts[10])))
	ni = int32(uint32(nh)>>(uint(C)%32)) ^ C0
	C1 = *(*int32)(unsafe.Add(a, uint32(ni&D<<(uint(E)%32))+uint32(_consts[10])))
	nj = int32(uint32(ni)>>(uint(C)%32)) ^ C1
	C2 = *(*int32)(unsafe.Add(a, uint32(nj&D<<(uint(E)%32))+uint32(_consts[10])))
	gh = int32(uint32(nj)>>(uint(C)%32)) ^ C2
	gi = cf + 20
	en = cF + gg*-20
	goto cN
af:
	cE = gc
	cd = mz
	cF = mA
	goto p
ag:
	cE = ge
	cd = mB
	cF = mC
	goto p
ah:
	cE = gf
	cd = mE
	cF = mF
	goto p
dw:
	mV = cE
	cf = cd
	mW = a5
	mX = a5
	mY = a5
	mZ = a5
	goto dy
cO:
	gj = gh
	az = gi
	nk = en
dz:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	C3 = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	bC = 255
	a6 = 2
	C4 = *(*int32)(unsafe.Add(a, uint32((C3^gj)&bC<<(uint(a6)%32))+uint32(_consts[10])))
	aA = 8
	nl = C4 ^ int32(uint32(gj)>>(uint(aA)%32))
	C5 = int32(*(*uint8)(unsafe.Add(a, uint32(az+1))))
	C6 = *(*int32)(unsafe.Add(a, uint32((C5^nl)&bC<<(uint(a6)%32))+uint32(_consts[10])))
	nm = int32(uint32(nl)>>(uint(aA)%32)) ^ C6
	C7 = int32(*(*uint8)(unsafe.Add(a, uint32(az+a6))))
	C8 = *(*int32)(unsafe.Add(a, uint32((C7^nm)&bC<<(uint(a6)%32))+uint32(_consts[10])))
	nn = int32(uint32(nm)>>(uint(aA)%32)) ^ C8
	C9 = int32(*(*uint8)(unsafe.Add(a, uint32(az+3))))
	Da = *(*int32)(unsafe.Add(a, uint32((C9^nn)&bC<<(uint(a6)%32))+uint32(_consts[10])))
	no = int32(uint32(nn)>>(uint(aA)%32)) ^ Da
	Db = int32(*(*uint8)(unsafe.Add(a, uint32(az+4))))
	Dc = *(*int32)(unsafe.Add(a, uint32((Db^no)&bC<<(uint(a6)%32))+uint32(_consts[10])))
	np = int32(uint32(no)>>(uint(aA)%32)) ^ Dc
	Dd = int32(*(*uint8)(unsafe.Add(a, uint32(az+5))))
	De = *(*int32)(unsafe.Add(a, uint32((Dd^np)&bC<<(uint(a6)%32))+uint32(_consts[10])))
	nq = int32(uint32(np)>>(uint(aA)%32)) ^ De
	Df = int32(*(*uint8)(unsafe.Add(a, uint32(az+6))))
	Dg = *(*int32)(unsafe.Add(a, uint32((Df^nq)&bC<<(uint(a6)%32))+uint32(_consts[10])))
	nr = int32(uint32(nq)>>(uint(aA)%32)) ^ Dg
	ns = 7
	Dh = int32(*(*uint8)(unsafe.Add(a, uint32(az+ns))))
	Di = *(*int32)(unsafe.Add(a, uint32((Dh^nr)&bC<<(uint(a6)%32))+uint32(_consts[10])))
	nt = int32(uint32(nr)>>(uint(aA)%32)) ^ Di
	nu = az + aA
	gk = nk - aA
	if uint32(ns) < uint32(gk) {
		gj = nt
		az = nu
		nk = gk
		goto dz
	}
	eo = nt
	bD = nu
	bE = gk
	goto cP
bZ:
	Dz = *(*int32)(unsafe.Add(a, uint32(c)+20))
	di = Dz
dA:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	nx = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ep = *(*int32)(unsafe.Add(a, uint32(c)+20))
	DA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ep == DA {
		goto dB
	}
	gH = ep
	oI = nx
	do = di
dC:
	oJ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	oK = 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = oJ + oK
	Fl = *(*int32)(unsafe.Add(a, uint32(oI)+28))
	oL = int32(*(*uint8)(unsafe.Add(a, uint32(oJ+Fl))))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = gH + oK
	Fm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(Fm+gH))) = uint8(oL)
	if oL != 0 {
		di = do
		goto dA
	}
	Fn = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Fo = *(*int32)(unsafe.Add(a, uint32(Fn)+44))
	if Fo == 0 {
		goto ai
	}
	oM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(oM) <= uint32(do) {
		goto ai
	}
	Fp = *(*int32)(unsafe.Add(a, uint32(e)+48))
	Fq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ah = do + Fq
	ck = oM - do
	a9 = 0
	if ah == a9 {
		goto dD
	}
	ey = Fp ^ -1
	if 23 <= uint32(ck) {
		goto dE
	}
	gN = ey
	gO = ah
	eE = ck
dF:
	if 8 <= uint32(eE) {
		goto dG
	}
	eF = gN
	bL = gO
	bM = eE
dH:
	if bM == 0 {
		bN = eF
		goto g
	}
	GD = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	GE = *(*int32)(unsafe.Add(a, uint32((GD^eF)&255<<2)+uint32(_consts[10])))
	gR = GE ^ int32(uint32(eF)>>8)
	if bM == 1 {
		bN = gR
		goto g
	}
	GF = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+1)))
	pK = 2
	GG = *(*int32)(unsafe.Add(a, uint32((GF^gR)&255<<(uint(pK)%32))+uint32(_consts[10])))
	gS = GG ^ int32(uint32(gR)>>8)
	if bM == pK {
		bN = gS
		goto g
	}
	GH = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+2)))
	GI = *(*int32)(unsafe.Add(a, uint32((GH^gS)&255<<2)+uint32(_consts[10])))
	gT = GI ^ int32(uint32(gS)>>8)
	if bM == 3 {
		bN = gT
		goto g
	}
	GJ = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+3)))
	GK = *(*int32)(unsafe.Add(a, uint32((GJ^gT)&255<<2)+uint32(_consts[10])))
	gU = GK ^ int32(uint32(gT)>>8)
	if bM == 4 {
		bN = gU
		goto g
	}
	GL = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+4)))
	GM = *(*int32)(unsafe.Add(a, uint32((GL^gU)&255<<2)+uint32(_consts[10])))
	gV = GM ^ int32(uint32(gU)>>8)
	if bM == 5 {
		bN = gV
		goto g
	}
	GN = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+5)))
	GO = *(*int32)(unsafe.Add(a, uint32((GN^gV)&255<<2)+uint32(_consts[10])))
	gW = GO ^ int32(uint32(gV)>>8)
	if bM == 6 {
		bN = gW
		goto g
	}
	GP = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+6)))
	GQ = *(*int32)(unsafe.Add(a, uint32((GP^gW)&255<<2)+uint32(_consts[10])))
	bN = GQ ^ int32(uint32(gW)>>8)
g:
	pL = bN ^ -1
dI:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = pL
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	goto b0
dB:
	DB = *(*int32)(unsafe.Add(a, uint32(nx)+44))
	if DB == 0 {
		goto aj
	}
	if uint32(ep) <= uint32(di) {
		goto aj
	}
	DC = *(*int32)(unsafe.Add(a, uint32(e)+48))
	DD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ag = di + DD
	cg = ep - di
	a7 = 0
	if ag == a7 {
		goto dJ
	}
	eq = DC ^ -1
	if 23 <= uint32(cg) {
		goto dK
	}
	gx = eq
	gy = ag
	ew = cg
dL:
	if 8 <= uint32(ew) {
		goto dM
	}
	ex = gx
	bH = gy
	bI = ew
dN:
	if bI == 0 {
		bJ = ex
		goto h
	}
	EQ = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	ER = *(*int32)(unsafe.Add(a, uint32((EQ^ex)&255<<2)+uint32(_consts[10])))
	gB = ER ^ int32(uint32(ex)>>8)
	if bI == 1 {
		bJ = gB
		goto h
	}
	ES = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+1)))
	ov = 2
	ET = *(*int32)(unsafe.Add(a, uint32((ES^gB)&255<<(uint(ov)%32))+uint32(_consts[10])))
	gC = ET ^ int32(uint32(gB)>>8)
	if bI == ov {
		bJ = gC
		goto h
	}
	EU = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+2)))
	EV = *(*int32)(unsafe.Add(a, uint32((EU^gC)&255<<2)+uint32(_consts[10])))
	gD = EV ^ int32(uint32(gC)>>8)
	if bI == 3 {
		bJ = gD
		goto h
	}
	EW = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+3)))
	EX = *(*int32)(unsafe.Add(a, uint32((EW^gD)&255<<2)+uint32(_consts[10])))
	gE = EX ^ int32(uint32(gD)>>8)
	if bI == 4 {
		bJ = gE
		goto h
	}
	EY = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+4)))
	EZ = *(*int32)(unsafe.Add(a, uint32((EY^gE)&255<<2)+uint32(_consts[10])))
	gF = EZ ^ int32(uint32(gE)>>8)
	if bI == 5 {
		bJ = gF
		goto h
	}
	E0 = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+5)))
	E1 = *(*int32)(unsafe.Add(a, uint32((E0^gF)&255<<2)+uint32(_consts[10])))
	gG = E1 ^ int32(uint32(gF)>>8)
	if bI == 6 {
		bJ = gG
		goto h
	}
	E2 = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+6)))
	E3 = *(*int32)(unsafe.Add(a, uint32((E2^gG)&255<<2)+uint32(_consts[10])))
	bJ = E3 ^ int32(uint32(gG)>>8)
h:
	ow = bJ ^ -1
dO:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ow
aj:
	j = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ox = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[7])))
	if ox == 16 {
		goto dP
	}
	if ox < 8 {
		goto dQ
	}
	oC = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = oC + 1
	E8 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	E9 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[8]))))
	*(*uint8)(unsafe.Add(a, uint32(oC+E8))) = uint8(E9)
	Fa = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(j)+uint32(_consts[8]))) = uint16(Fa)
	Fb = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[7])))
	oD = Fb - 8
dR:
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[7]))) = oD
dQ:
	oE = *(*int32)(unsafe.Add(a, uint32(j)+20))
	oF = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if uint32(oE) < uint32(oF) {
		goto dS
	}
	aD = oF
dT:
	if aD == 0 {
		goto ak
	}
	if aD != 0 {
		goto dU
	}
dV:
	Fe = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = Fe + aD
	Ff = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = Ff + aD
	Fg = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = Fg + aD
	Fh = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = Fh - aD
	oG = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = oG - aD
	if aD != oG {
		goto ak
	}
	Fi = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = Fi
ak:
	Fj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if Fj != 0 {
		goto bJ
	}
	Fk = *(*int32)(unsafe.Add(a, uint32(c)+28))
	oH = 0
	gH = oH
	oI = Fk
	do = oH
	goto dC
dJ:
	ow = 0
	goto dO
dK:
	if ag&3 == 0 {
		cG = eq
		ch = ag
		cH = cg
		goto q
	}
	DE = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	DF = *(*int32)(unsafe.Add(a, uint32((DE^eq)&255<<2)+uint32(_consts[10])))
	gs = DF ^ int32(uint32(eq)>>8)
	ny = 1
	nz = ag + ny
	nA = cg - ny
	if nA == 0 {
		goto al
	}
	if nz&3 == 0 {
		goto al
	}
	DG = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+1)))
	gt = 2
	DH = *(*int32)(unsafe.Add(a, uint32((DG^gs)&255<<(uint(gt)%32))+uint32(_consts[10])))
	gu = DH ^ int32(uint32(gs)>>8)
	nB = ag + gt
	nC = cg - gt
	if nC == 0 {
		goto am
	}
	if nB&3 == 0 {
		goto am
	}
	DI = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+2)))
	DJ = *(*int32)(unsafe.Add(a, uint32((DI^gu)&255<<2)+uint32(_consts[10])))
	gv = DJ ^ int32(uint32(gu)>>8)
	nD = 3
	nE = ag + nD
	nF = cg - nD
	if nF == 0 {
		goto an
	}
	if nE&3 == 0 {
		goto an
	}
	DK = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+3)))
	DL = *(*int32)(unsafe.Add(a, uint32((DK^gv)&255<<2)+uint32(_consts[10])))
	nG = 4
	cG = DL ^ int32(uint32(gv)>>8)
	ch = ag + nG
	cH = cg - nG
q:
	gw = base.I32_div_u_s(cH, int32(20))
	nH = gw - 1
	if nH == 0 {
		goto dW
	}
	nI = cG
	ci = ch
	nJ = a7
	nK = a7
	nL = a7
	nM = a7
	nN = nH
dX:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	DM = *(*int32)(unsafe.Add(a, uint32(ci)))
	er = DM ^ nI
	dj = 22
	X = 1020
	DN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(er)>>(uint(dj)%32))&X)+uint32(_consts[11])))
	dk = 14
	DO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(er)>>(uint(dk)%32))&X)+uint32(_consts[12])))
	dl = 6
	DP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(er)>>(uint(dl)%32))&X)+uint32(_consts[13])))
	dm = 255
	dn = 2
	DQ = *(*int32)(unsafe.Add(a, uint32(er&dm<<(uint(dn)%32))+uint32(_consts[14])))
	nO = DN ^ (DO ^ (DP ^ DQ))
	DR = *(*int32)(unsafe.Add(a, uint32(ci+16)))
	es = DR ^ nM
	DS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(es)>>(uint(dj)%32))&X)+uint32(_consts[11])))
	DT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(es)>>(uint(dk)%32))&X)+uint32(_consts[12])))
	DU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(es)>>(uint(dl)%32))&X)+uint32(_consts[13])))
	DV = *(*int32)(unsafe.Add(a, uint32(es&dm<<(uint(dn)%32))+uint32(_consts[14])))
	nP = DS ^ (DT ^ (DU ^ DV))
	DW = *(*int32)(unsafe.Add(a, uint32(ci+12)))
	et = DW ^ nL
	DX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(et)>>(uint(dj)%32))&X)+uint32(_consts[11])))
	DY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(et)>>(uint(dk)%32))&X)+uint32(_consts[12])))
	DZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(et)>>(uint(dl)%32))&X)+uint32(_consts[13])))
	D0 = *(*int32)(unsafe.Add(a, uint32(et&dm<<(uint(dn)%32))+uint32(_consts[14])))
	nQ = DX ^ (DY ^ (DZ ^ D0))
	D1 = *(*int32)(unsafe.Add(a, uint32(ci+8)))
	eu = D1 ^ nJ
	D2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eu)>>(uint(dj)%32))&X)+uint32(_consts[11])))
	D3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eu)>>(uint(dk)%32))&X)+uint32(_consts[12])))
	D4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eu)>>(uint(dl)%32))&X)+uint32(_consts[13])))
	D5 = *(*int32)(unsafe.Add(a, uint32(eu&dm<<(uint(dn)%32))+uint32(_consts[14])))
	nR = D2 ^ (D3 ^ (D4 ^ D5))
	D6 = *(*int32)(unsafe.Add(a, uint32(ci+4)))
	ev = D6 ^ nK
	D7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ev)>>(uint(dj)%32))&X)+uint32(_consts[11])))
	D8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ev)>>(uint(dk)%32))&X)+uint32(_consts[12])))
	D9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ev)>>(uint(dl)%32))&X)+uint32(_consts[13])))
	Ea = *(*int32)(unsafe.Add(a, uint32(ev&dm<<(uint(dn)%32))+uint32(_consts[14])))
	nS = D7 ^ (D8 ^ (D9 ^ Ea))
	nT = nN - 1
	if nT != 0 {
		nI = nO
		ci = ci + 20
		nJ = nR
		nK = nS
		nL = nQ
		nM = nP
		nN = nT
		goto dX
	}
	nU = 20
	nV = nO
	cj = ch + gw*nU - nU
	nW = nR
	nX = nS
	nY = nQ
	nZ = nP
dY:
	Eb = *(*int32)(unsafe.Add(a, uint32(cj)+16))
	Ec = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	Ed = *(*int32)(unsafe.Add(a, uint32(cj)+8))
	Ee = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	Ef = *(*int32)(unsafe.Add(a, uint32(cj)))
	n0 = Ef ^ nV
	F = 8
	G = 255
	H = 2
	Eg = *(*int32)(unsafe.Add(a, uint32(n0&G<<(uint(H)%32))+uint32(_consts[10])))
	n1 = int32(uint32(n0)>>(uint(F)%32)) ^ Eg
	Eh = *(*int32)(unsafe.Add(a, uint32(n1&G<<(uint(H)%32))+uint32(_consts[10])))
	n2 = int32(uint32(n1)>>(uint(F)%32)) ^ Eh
	Ei = *(*int32)(unsafe.Add(a, uint32(n2&G<<(uint(H)%32))+uint32(_consts[10])))
	n3 = int32(uint32(n2)>>(uint(F)%32)) ^ Ei
	Ej = *(*int32)(unsafe.Add(a, uint32(n3&G<<(uint(H)%32))+uint32(_consts[10])))
	n4 = Ee ^ (Ej ^ nX) ^ int32(uint32(n3)>>(uint(F)%32))
	Ek = *(*int32)(unsafe.Add(a, uint32(n4&G<<(uint(H)%32))+uint32(_consts[10])))
	n5 = int32(uint32(n4)>>(uint(F)%32)) ^ Ek
	El = *(*int32)(unsafe.Add(a, uint32(n5&G<<(uint(H)%32))+uint32(_consts[10])))
	n6 = int32(uint32(n5)>>(uint(F)%32)) ^ El
	Em = *(*int32)(unsafe.Add(a, uint32(n6&G<<(uint(H)%32))+uint32(_consts[10])))
	n7 = int32(uint32(n6)>>(uint(F)%32)) ^ Em
	En = *(*int32)(unsafe.Add(a, uint32(n7&G<<(uint(H)%32))+uint32(_consts[10])))
	n8 = Ed ^ (En ^ nW) ^ int32(uint32(n7)>>(uint(F)%32))
	Eo = *(*int32)(unsafe.Add(a, uint32(n8&G<<(uint(H)%32))+uint32(_consts[10])))
	n9 = int32(uint32(n8)>>(uint(F)%32)) ^ Eo
	Ep = *(*int32)(unsafe.Add(a, uint32(n9&G<<(uint(H)%32))+uint32(_consts[10])))
	oa = int32(uint32(n9)>>(uint(F)%32)) ^ Ep
	Eq = *(*int32)(unsafe.Add(a, uint32(oa&G<<(uint(H)%32))+uint32(_consts[10])))
	ob = int32(uint32(oa)>>(uint(F)%32)) ^ Eq
	Er = *(*int32)(unsafe.Add(a, uint32(ob&G<<(uint(H)%32))+uint32(_consts[10])))
	oc = Ec ^ (Er ^ nY) ^ int32(uint32(ob)>>(uint(F)%32))
	Es = *(*int32)(unsafe.Add(a, uint32(oc&G<<(uint(H)%32))+uint32(_consts[10])))
	od = int32(uint32(oc)>>(uint(F)%32)) ^ Es
	Et = *(*int32)(unsafe.Add(a, uint32(od&G<<(uint(H)%32))+uint32(_consts[10])))
	oe = int32(uint32(od)>>(uint(F)%32)) ^ Et
	Eu = *(*int32)(unsafe.Add(a, uint32(oe&G<<(uint(H)%32))+uint32(_consts[10])))
	of = int32(uint32(oe)>>(uint(F)%32)) ^ Eu
	Ev = *(*int32)(unsafe.Add(a, uint32(of&G<<(uint(H)%32))+uint32(_consts[10])))
	og = Eb ^ (Ev ^ nZ) ^ int32(uint32(of)>>(uint(F)%32))
	Ew = *(*int32)(unsafe.Add(a, uint32(og&G<<(uint(H)%32))+uint32(_consts[10])))
	oh = int32(uint32(og)>>(uint(F)%32)) ^ Ew
	Ex = *(*int32)(unsafe.Add(a, uint32(oh&G<<(uint(H)%32))+uint32(_consts[10])))
	oi = int32(uint32(oh)>>(uint(F)%32)) ^ Ex
	Ey = *(*int32)(unsafe.Add(a, uint32(oi&G<<(uint(H)%32))+uint32(_consts[10])))
	oj = int32(uint32(oi)>>(uint(F)%32)) ^ Ey
	Ez = *(*int32)(unsafe.Add(a, uint32(oj&G<<(uint(H)%32))+uint32(_consts[10])))
	gx = int32(uint32(oj)>>(uint(F)%32)) ^ Ez
	gy = cj + 20
	ew = cH + gw*-20
	goto dL
al:
	cG = gs
	ch = nz
	cH = nA
	goto q
am:
	cG = gu
	ch = nB
	cH = nC
	goto q
an:
	cG = gv
	ch = nE
	cH = nF
	goto q
dW:
	nV = cG
	cj = ch
	nW = a7
	nX = a7
	nY = a7
	nZ = a7
	goto dY
dM:
	gz = gx
	aB = gy
	ok = ew
dZ:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	EA = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	bG = 255
	a8 = 2
	EB = *(*int32)(unsafe.Add(a, uint32((EA^gz)&bG<<(uint(a8)%32))+uint32(_consts[10])))
	aC = 8
	ol = EB ^ int32(uint32(gz)>>(uint(aC)%32))
	EC = int32(*(*uint8)(unsafe.Add(a, uint32(aB+1))))
	ED = *(*int32)(unsafe.Add(a, uint32((EC^ol)&bG<<(uint(a8)%32))+uint32(_consts[10])))
	om = int32(uint32(ol)>>(uint(aC)%32)) ^ ED
	EE = int32(*(*uint8)(unsafe.Add(a, uint32(aB+a8))))
	EF = *(*int32)(unsafe.Add(a, uint32((EE^om)&bG<<(uint(a8)%32))+uint32(_consts[10])))
	on = int32(uint32(om)>>(uint(aC)%32)) ^ EF
	EG = int32(*(*uint8)(unsafe.Add(a, uint32(aB+3))))
	EH = *(*int32)(unsafe.Add(a, uint32((EG^on)&bG<<(uint(a8)%32))+uint32(_consts[10])))
	oo = int32(uint32(on)>>(uint(aC)%32)) ^ EH
	EI = int32(*(*uint8)(unsafe.Add(a, uint32(aB+4))))
	EJ = *(*int32)(unsafe.Add(a, uint32((EI^oo)&bG<<(uint(a8)%32))+uint32(_consts[10])))
	op = int32(uint32(oo)>>(uint(aC)%32)) ^ EJ
	EK = int32(*(*uint8)(unsafe.Add(a, uint32(aB+5))))
	EL = *(*int32)(unsafe.Add(a, uint32((EK^op)&bG<<(uint(a8)%32))+uint32(_consts[10])))
	oq = int32(uint32(op)>>(uint(aC)%32)) ^ EL
	EM = int32(*(*uint8)(unsafe.Add(a, uint32(aB+6))))
	EN = *(*int32)(unsafe.Add(a, uint32((EM^oq)&bG<<(uint(a8)%32))+uint32(_consts[10])))
	or = int32(uint32(oq)>>(uint(aC)%32)) ^ EN
	os = 7
	EO = int32(*(*uint8)(unsafe.Add(a, uint32(aB+os))))
	EP = *(*int32)(unsafe.Add(a, uint32((EO^or)&bG<<(uint(a8)%32))+uint32(_consts[10])))
	ot = int32(uint32(or)>>(uint(aC)%32)) ^ EP
	ou = aB + aC
	gA = ok - aC
	if uint32(os) < uint32(gA) {
		gz = ot
		aB = ou
		ok = gA
		goto dZ
	}
	ex = ot
	bH = ou
	bI = gA
	goto dN
dP:
	oy = *(*int32)(unsafe.Add(a, uint32(j)+20))
	oz = 1
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = oy + oz
	E4 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	E5 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[8]))))
	*(*uint8)(unsafe.Add(a, uint32(oy+E4))) = uint8(E5)
	oA = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = oA + oz
	E6 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	E7 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[9]))))
	*(*uint8)(unsafe.Add(a, uint32(oA+E6))) = uint8(E7)
	oB = 0
	*(*uint16)(unsafe.Add(a, uint32(j)+uint32(_consts[8]))) = uint16(oB)
	oD = oB
	goto dR
dS:
	aD = oE
	goto dT
dU:
	Fc = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fd = *(*int32)(unsafe.Add(a, uint32(j)+16))
	base.MemoryCopy(m, Fc, Fd, aD)
	goto dV
dD:
	pL = 0
	goto dI
dE:
	if ah&3 == 0 {
		cI = ey
		cl = ah
		cJ = ck
		goto r
	}
	Fr = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	Fs = *(*int32)(unsafe.Add(a, uint32((Fr^ey)&255<<2)+uint32(_consts[10])))
	gI = Fs ^ int32(uint32(ey)>>8)
	oN = 1
	oO = ah + oN
	oP = ck - oN
	if oP == 0 {
		goto ao
	}
	if oO&3 == 0 {
		goto ao
	}
	Ft = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+1)))
	gJ = 2
	Fu = *(*int32)(unsafe.Add(a, uint32((Ft^gI)&255<<(uint(gJ)%32))+uint32(_consts[10])))
	gK = Fu ^ int32(uint32(gI)>>8)
	oQ = ah + gJ
	oR = ck - gJ
	if oR == 0 {
		goto ap
	}
	if oQ&3 == 0 {
		goto ap
	}
	Fv = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+2)))
	Fw = *(*int32)(unsafe.Add(a, uint32((Fv^gK)&255<<2)+uint32(_consts[10])))
	gL = Fw ^ int32(uint32(gK)>>8)
	oS = 3
	oT = ah + oS
	oU = ck - oS
	if oU == 0 {
		goto aq
	}
	if oT&3 == 0 {
		goto aq
	}
	Fx = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+3)))
	Fy = *(*int32)(unsafe.Add(a, uint32((Fx^gL)&255<<2)+uint32(_consts[10])))
	oV = 4
	cI = Fy ^ int32(uint32(gL)>>8)
	cl = ah + oV
	cJ = ck - oV
r:
	gM = base.I32_div_u_s(cJ, int32(20))
	oW = gM - 1
	if oW == 0 {
		goto d0
	}
	oX = cI
	cm = cl
	oY = a9
	oZ = a9
	o0 = a9
	o1 = a9
	o2 = oW
d1:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	Fz = *(*int32)(unsafe.Add(a, uint32(cm)))
	ez = Fz ^ oX
	dp = 22
	Y = 1020
	FA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ez)>>(uint(dp)%32))&Y)+uint32(_consts[11])))
	dq = 14
	FB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ez)>>(uint(dq)%32))&Y)+uint32(_consts[12])))
	dr = 6
	FC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ez)>>(uint(dr)%32))&Y)+uint32(_consts[13])))
	ds = 255
	dt = 2
	FD = *(*int32)(unsafe.Add(a, uint32(ez&ds<<(uint(dt)%32))+uint32(_consts[14])))
	o3 = FA ^ (FB ^ (FC ^ FD))
	FE = *(*int32)(unsafe.Add(a, uint32(cm+16)))
	eA = FE ^ o1
	FF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eA)>>(uint(dp)%32))&Y)+uint32(_consts[11])))
	FG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eA)>>(uint(dq)%32))&Y)+uint32(_consts[12])))
	FH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eA)>>(uint(dr)%32))&Y)+uint32(_consts[13])))
	FI = *(*int32)(unsafe.Add(a, uint32(eA&ds<<(uint(dt)%32))+uint32(_consts[14])))
	o4 = FF ^ (FG ^ (FH ^ FI))
	FJ = *(*int32)(unsafe.Add(a, uint32(cm+12)))
	eB = FJ ^ o0
	FK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eB)>>(uint(dp)%32))&Y)+uint32(_consts[11])))
	FL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eB)>>(uint(dq)%32))&Y)+uint32(_consts[12])))
	FM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eB)>>(uint(dr)%32))&Y)+uint32(_consts[13])))
	FN = *(*int32)(unsafe.Add(a, uint32(eB&ds<<(uint(dt)%32))+uint32(_consts[14])))
	o5 = FK ^ (FL ^ (FM ^ FN))
	FO = *(*int32)(unsafe.Add(a, uint32(cm+8)))
	eC = FO ^ oY
	FP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eC)>>(uint(dp)%32))&Y)+uint32(_consts[11])))
	FQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eC)>>(uint(dq)%32))&Y)+uint32(_consts[12])))
	FR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eC)>>(uint(dr)%32))&Y)+uint32(_consts[13])))
	FS = *(*int32)(unsafe.Add(a, uint32(eC&ds<<(uint(dt)%32))+uint32(_consts[14])))
	o6 = FP ^ (FQ ^ (FR ^ FS))
	FT = *(*int32)(unsafe.Add(a, uint32(cm+4)))
	eD = FT ^ oZ
	FU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eD)>>(uint(dp)%32))&Y)+uint32(_consts[11])))
	FV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eD)>>(uint(dq)%32))&Y)+uint32(_consts[12])))
	FW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eD)>>(uint(dr)%32))&Y)+uint32(_consts[13])))
	FX = *(*int32)(unsafe.Add(a, uint32(eD&ds<<(uint(dt)%32))+uint32(_consts[14])))
	o7 = FU ^ (FV ^ (FW ^ FX))
	o8 = o2 - 1
	if o8 != 0 {
		oX = o3
		cm = cm + 20
		oY = o6
		oZ = o7
		o0 = o5
		o1 = o4
		o2 = o8
		goto d1
	}
	o9 = 20
	pa = o3
	cn = cl + gM*o9 - o9
	pb = o6
	pc = o7
	pd = o5
	pe = o4
d2:
	FY = *(*int32)(unsafe.Add(a, uint32(cn)+16))
	FZ = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	F0 = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	F1 = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	F2 = *(*int32)(unsafe.Add(a, uint32(cn)))
	pf = F2 ^ pa
	I = 8
	J = 255
	K = 2
	F3 = *(*int32)(unsafe.Add(a, uint32(pf&J<<(uint(K)%32))+uint32(_consts[10])))
	pg = int32(uint32(pf)>>(uint(I)%32)) ^ F3
	F4 = *(*int32)(unsafe.Add(a, uint32(pg&J<<(uint(K)%32))+uint32(_consts[10])))
	ph = int32(uint32(pg)>>(uint(I)%32)) ^ F4
	F5 = *(*int32)(unsafe.Add(a, uint32(ph&J<<(uint(K)%32))+uint32(_consts[10])))
	pi = int32(uint32(ph)>>(uint(I)%32)) ^ F5
	F6 = *(*int32)(unsafe.Add(a, uint32(pi&J<<(uint(K)%32))+uint32(_consts[10])))
	pj = F1 ^ (F6 ^ pc) ^ int32(uint32(pi)>>(uint(I)%32))
	F7 = *(*int32)(unsafe.Add(a, uint32(pj&J<<(uint(K)%32))+uint32(_consts[10])))
	pk = int32(uint32(pj)>>(uint(I)%32)) ^ F7
	F8 = *(*int32)(unsafe.Add(a, uint32(pk&J<<(uint(K)%32))+uint32(_consts[10])))
	pl = int32(uint32(pk)>>(uint(I)%32)) ^ F8
	F9 = *(*int32)(unsafe.Add(a, uint32(pl&J<<(uint(K)%32))+uint32(_consts[10])))
	pm = int32(uint32(pl)>>(uint(I)%32)) ^ F9
	Ga = *(*int32)(unsafe.Add(a, uint32(pm&J<<(uint(K)%32))+uint32(_consts[10])))
	pn = F0 ^ (Ga ^ pb) ^ int32(uint32(pm)>>(uint(I)%32))
	Gb = *(*int32)(unsafe.Add(a, uint32(pn&J<<(uint(K)%32))+uint32(_consts[10])))
	po = int32(uint32(pn)>>(uint(I)%32)) ^ Gb
	Gc = *(*int32)(unsafe.Add(a, uint32(po&J<<(uint(K)%32))+uint32(_consts[10])))
	pp = int32(uint32(po)>>(uint(I)%32)) ^ Gc
	Gd = *(*int32)(unsafe.Add(a, uint32(pp&J<<(uint(K)%32))+uint32(_consts[10])))
	pq = int32(uint32(pp)>>(uint(I)%32)) ^ Gd
	Ge = *(*int32)(unsafe.Add(a, uint32(pq&J<<(uint(K)%32))+uint32(_consts[10])))
	pr = FZ ^ (Ge ^ pd) ^ int32(uint32(pq)>>(uint(I)%32))
	Gf = *(*int32)(unsafe.Add(a, uint32(pr&J<<(uint(K)%32))+uint32(_consts[10])))
	ps = int32(uint32(pr)>>(uint(I)%32)) ^ Gf
	Gg = *(*int32)(unsafe.Add(a, uint32(ps&J<<(uint(K)%32))+uint32(_consts[10])))
	pt = int32(uint32(ps)>>(uint(I)%32)) ^ Gg
	Gh = *(*int32)(unsafe.Add(a, uint32(pt&J<<(uint(K)%32))+uint32(_consts[10])))
	pu = int32(uint32(pt)>>(uint(I)%32)) ^ Gh
	Gi = *(*int32)(unsafe.Add(a, uint32(pu&J<<(uint(K)%32))+uint32(_consts[10])))
	pv = FY ^ (Gi ^ pe) ^ int32(uint32(pu)>>(uint(I)%32))
	Gj = *(*int32)(unsafe.Add(a, uint32(pv&J<<(uint(K)%32))+uint32(_consts[10])))
	pw = int32(uint32(pv)>>(uint(I)%32)) ^ Gj
	Gk = *(*int32)(unsafe.Add(a, uint32(pw&J<<(uint(K)%32))+uint32(_consts[10])))
	px = int32(uint32(pw)>>(uint(I)%32)) ^ Gk
	Gl = *(*int32)(unsafe.Add(a, uint32(px&J<<(uint(K)%32))+uint32(_consts[10])))
	py = int32(uint32(px)>>(uint(I)%32)) ^ Gl
	Gm = *(*int32)(unsafe.Add(a, uint32(py&J<<(uint(K)%32))+uint32(_consts[10])))
	gN = int32(uint32(py)>>(uint(I)%32)) ^ Gm
	gO = cn + 20
	eE = cJ + gM*-20
	goto dF
ao:
	cI = gI
	cl = oO
	cJ = oP
	goto r
ap:
	cI = gK
	cl = oQ
	cJ = oR
	goto r
aq:
	cI = gL
	cl = oT
	cJ = oU
	goto r
d0:
	pa = cI
	cn = cl
	pb = a9
	pc = a9
	pd = a9
	pe = a9
	goto d2
dG:
	gP = gN
	aE = gO
	pz = eE
d3:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	Gn = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	bK = 255
	ba = 2
	Go = *(*int32)(unsafe.Add(a, uint32((Gn^gP)&bK<<(uint(ba)%32))+uint32(_consts[10])))
	aF = 8
	pA = Go ^ int32(uint32(gP)>>(uint(aF)%32))
	Gp = int32(*(*uint8)(unsafe.Add(a, uint32(aE+1))))
	Gq = *(*int32)(unsafe.Add(a, uint32((Gp^pA)&bK<<(uint(ba)%32))+uint32(_consts[10])))
	pB = int32(uint32(pA)>>(uint(aF)%32)) ^ Gq
	Gr = int32(*(*uint8)(unsafe.Add(a, uint32(aE+ba))))
	Gs = *(*int32)(unsafe.Add(a, uint32((Gr^pB)&bK<<(uint(ba)%32))+uint32(_consts[10])))
	pC = int32(uint32(pB)>>(uint(aF)%32)) ^ Gs
	Gt = int32(*(*uint8)(unsafe.Add(a, uint32(aE+3))))
	Gu = *(*int32)(unsafe.Add(a, uint32((Gt^pC)&bK<<(uint(ba)%32))+uint32(_consts[10])))
	pD = int32(uint32(pC)>>(uint(aF)%32)) ^ Gu
	Gv = int32(*(*uint8)(unsafe.Add(a, uint32(aE+4))))
	Gw = *(*int32)(unsafe.Add(a, uint32((Gv^pD)&bK<<(uint(ba)%32))+uint32(_consts[10])))
	pE = int32(uint32(pD)>>(uint(aF)%32)) ^ Gw
	Gx = int32(*(*uint8)(unsafe.Add(a, uint32(aE+5))))
	Gy = *(*int32)(unsafe.Add(a, uint32((Gx^pE)&bK<<(uint(ba)%32))+uint32(_consts[10])))
	pF = int32(uint32(pE)>>(uint(aF)%32)) ^ Gy
	Gz = int32(*(*uint8)(unsafe.Add(a, uint32(aE+6))))
	GA = *(*int32)(unsafe.Add(a, uint32((Gz^pF)&bK<<(uint(ba)%32))+uint32(_consts[10])))
	pG = int32(uint32(pF)>>(uint(aF)%32)) ^ GA
	pH = 7
	GB = int32(*(*uint8)(unsafe.Add(a, uint32(aE+pH))))
	GC = *(*int32)(unsafe.Add(a, uint32((GB^pG)&bK<<(uint(ba)%32))+uint32(_consts[10])))
	pI = int32(uint32(pG)>>(uint(aF)%32)) ^ GC
	pJ = aE + aF
	gQ = pz - aF
	if uint32(pH) < uint32(gQ) {
		gP = pI
		aE = pJ
		pz = gQ
		goto d3
	}
	eF = pI
	bL = pJ
	bM = gQ
	goto dH
bR:
	GV = *(*int32)(unsafe.Add(a, uint32(pM)+44))
	if GV == 0 {
		goto ar
	}
	if uint32(eG) <= uint32(du) {
		goto ar
	}
	GW = *(*int32)(unsafe.Add(a, uint32(e)+48))
	GX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ai = du + GX
	co = eG - du
	bb = 0
	if ai == bb {
		goto d4
	}
	eH = GW ^ -1
	if 23 <= uint32(co) {
		goto d5
	}
	g2 = eH
	g3 = ai
	eN = co
d6:
	if 8 <= uint32(eN) {
		goto d7
	}
	eO = g2
	bP = g3
	bQ = eN
d8:
	if bQ == 0 {
		bR = eO
		goto i
	}
	Ic = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	Id = *(*int32)(unsafe.Add(a, uint32((Ic^eO)&255<<2)+uint32(_consts[10])))
	g6 = Id ^ int32(uint32(eO)>>8)
	if bQ == 1 {
		bR = g6
		goto i
	}
	Ie = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+1)))
	qK = 2
	If = *(*int32)(unsafe.Add(a, uint32((Ie^g6)&255<<(uint(qK)%32))+uint32(_consts[10])))
	g7 = If ^ int32(uint32(g6)>>8)
	if bQ == qK {
		bR = g7
		goto i
	}
	Ig = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+2)))
	Ih = *(*int32)(unsafe.Add(a, uint32((Ig^g7)&255<<2)+uint32(_consts[10])))
	g8 = Ih ^ int32(uint32(g7)>>8)
	if bQ == 3 {
		bR = g8
		goto i
	}
	Ii = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+3)))
	Ij = *(*int32)(unsafe.Add(a, uint32((Ii^g8)&255<<2)+uint32(_consts[10])))
	g9 = Ij ^ int32(uint32(g8)>>8)
	if bQ == 4 {
		bR = g9
		goto i
	}
	Ik = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+4)))
	Il = *(*int32)(unsafe.Add(a, uint32((Ik^g9)&255<<2)+uint32(_consts[10])))
	ha = Il ^ int32(uint32(g9)>>8)
	if bQ == 5 {
		bR = ha
		goto i
	}
	Im = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+5)))
	In = *(*int32)(unsafe.Add(a, uint32((Im^ha)&255<<2)+uint32(_consts[10])))
	hb = In ^ int32(uint32(ha)>>8)
	if bQ == 6 {
		bR = hb
		goto i
	}
	Io = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+6)))
	Ip = *(*int32)(unsafe.Add(a, uint32((Io^hb)&255<<2)+uint32(_consts[10])))
	bR = Ip ^ int32(uint32(hb)>>8)
i:
	qL = bR ^ -1
d9:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = qL
ar:
	k = *(*int32)(unsafe.Add(a, uint32(e)+28))
	qM = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[7])))
	if qM == 16 {
		goto ea
	}
	if qM < 8 {
		goto eb
	}
	qR = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = qR + 1
	Iu = *(*int32)(unsafe.Add(a, uint32(k)+8))
	Iv = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[8]))))
	*(*uint8)(unsafe.Add(a, uint32(qR+Iu))) = uint8(Iv)
	Iw = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(k)+uint32(_consts[8]))) = uint16(Iw)
	Ix = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[7])))
	qS = Ix - 8
ec:
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[7]))) = qS
eb:
	qT = *(*int32)(unsafe.Add(a, uint32(k)+20))
	qU = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if uint32(qT) < uint32(qU) {
		goto ed
	}
	aI = qU
ee:
	if aI == 0 {
		goto as
	}
	if aI != 0 {
		goto ef
	}
eg:
	IA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = IA + aI
	IB = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = IB + aI
	IC = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = IC + aI
	ID = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ID - aI
	qV = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = qV - aI
	if aI != qV {
		goto as
	}
	IE = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = IE
as:
	IF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if IF != 0 {
		goto bI
	}
	IG = *(*int32)(unsafe.Add(a, uint32(c)+28))
	qW = 0
	hc = qW
	qX = IG
	dA = qW
	goto bS
d4:
	qL = 0
	goto d9
d5:
	if ai&3 == 0 {
		cK = eH
		cp = ai
		cL = co
		goto s
	}
	GY = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	GZ = *(*int32)(unsafe.Add(a, uint32((GY^eH)&255<<2)+uint32(_consts[10])))
	gX = GZ ^ int32(uint32(eH)>>8)
	pN = 1
	pO = ai + pN
	pP = co - pN
	if pP == 0 {
		goto at
	}
	if pO&3 == 0 {
		goto at
	}
	G0 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+1)))
	gY = 2
	G3 = *(*int32)(unsafe.Add(a, uint32((G0^gX)&255<<(uint(gY)%32))+uint32(_consts[10])))
	gZ = G3 ^ int32(uint32(gX)>>8)
	pQ = ai + gY
	pR = co - gY
	if pR == 0 {
		goto au
	}
	if pQ&3 == 0 {
		goto au
	}
	G4 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+2)))
	G5 = *(*int32)(unsafe.Add(a, uint32((G4^gZ)&255<<2)+uint32(_consts[10])))
	g0 = G5 ^ int32(uint32(gZ)>>8)
	pS = 3
	pT = ai + pS
	pU = co - pS
	if pU == 0 {
		goto av
	}
	if pT&3 == 0 {
		goto av
	}
	G6 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+3)))
	G7 = *(*int32)(unsafe.Add(a, uint32((G6^g0)&255<<2)+uint32(_consts[10])))
	pV = 4
	cK = G7 ^ int32(uint32(g0)>>8)
	cp = ai + pV
	cL = co - pV
s:
	g1 = base.I32_div_u_s(cL, int32(20))
	pW = g1 - 1
	if pW == 0 {
		goto eh
	}
	pX = cK
	cq = cp
	pY = bb
	pZ = bb
	p0 = bb
	p1 = bb
	p2 = pW
ei:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	G8 = *(*int32)(unsafe.Add(a, uint32(cq)))
	eI = G8 ^ pX
	dv = 22
	Z = 1020
	G9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eI)>>(uint(dv)%32))&Z)+uint32(_consts[11])))
	dw = 14
	Ha = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eI)>>(uint(dw)%32))&Z)+uint32(_consts[12])))
	dx = 6
	Hb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eI)>>(uint(dx)%32))&Z)+uint32(_consts[13])))
	dy = 255
	dz = 2
	Hc = *(*int32)(unsafe.Add(a, uint32(eI&dy<<(uint(dz)%32))+uint32(_consts[14])))
	p3 = G9 ^ (Ha ^ (Hb ^ Hc))
	Hd = *(*int32)(unsafe.Add(a, uint32(cq+16)))
	eJ = Hd ^ p1
	He = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eJ)>>(uint(dv)%32))&Z)+uint32(_consts[11])))
	Hf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eJ)>>(uint(dw)%32))&Z)+uint32(_consts[12])))
	Hg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eJ)>>(uint(dx)%32))&Z)+uint32(_consts[13])))
	Hh = *(*int32)(unsafe.Add(a, uint32(eJ&dy<<(uint(dz)%32))+uint32(_consts[14])))
	p4 = He ^ (Hf ^ (Hg ^ Hh))
	Hi = *(*int32)(unsafe.Add(a, uint32(cq+12)))
	eK = Hi ^ p0
	Hj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eK)>>(uint(dv)%32))&Z)+uint32(_consts[11])))
	Hk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eK)>>(uint(dw)%32))&Z)+uint32(_consts[12])))
	Hl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eK)>>(uint(dx)%32))&Z)+uint32(_consts[13])))
	Hm = *(*int32)(unsafe.Add(a, uint32(eK&dy<<(uint(dz)%32))+uint32(_consts[14])))
	p5 = Hj ^ (Hk ^ (Hl ^ Hm))
	Hn = *(*int32)(unsafe.Add(a, uint32(cq+8)))
	eL = Hn ^ pY
	Ho = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eL)>>(uint(dv)%32))&Z)+uint32(_consts[11])))
	Hp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eL)>>(uint(dw)%32))&Z)+uint32(_consts[12])))
	Hq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eL)>>(uint(dx)%32))&Z)+uint32(_consts[13])))
	Hr = *(*int32)(unsafe.Add(a, uint32(eL&dy<<(uint(dz)%32))+uint32(_consts[14])))
	p6 = Ho ^ (Hp ^ (Hq ^ Hr))
	Hs = *(*int32)(unsafe.Add(a, uint32(cq+4)))
	eM = Hs ^ pZ
	Ht = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eM)>>(uint(dv)%32))&Z)+uint32(_consts[11])))
	Hu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eM)>>(uint(dw)%32))&Z)+uint32(_consts[12])))
	Hv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eM)>>(uint(dx)%32))&Z)+uint32(_consts[13])))
	Hw = *(*int32)(unsafe.Add(a, uint32(eM&dy<<(uint(dz)%32))+uint32(_consts[14])))
	p7 = Ht ^ (Hu ^ (Hv ^ Hw))
	p8 = p2 - 1
	if p8 != 0 {
		pX = p3
		cq = cq + 20
		pY = p6
		pZ = p7
		p0 = p5
		p1 = p4
		p2 = p8
		goto ei
	}
	p9 = 20
	qa = p3
	cr = cp + g1*p9 - p9
	qb = p6
	qc = p7
	qd = p5
	qe = p4
ej:
	Hx = *(*int32)(unsafe.Add(a, uint32(cr)+16))
	Hy = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	Hz = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	HA = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	HB = *(*int32)(unsafe.Add(a, uint32(cr)))
	qf = HB ^ qa
	L = 8
	N = 255
	O = 2
	HC = *(*int32)(unsafe.Add(a, uint32(qf&N<<(uint(O)%32))+uint32(_consts[10])))
	qg = int32(uint32(qf)>>(uint(L)%32)) ^ HC
	HD = *(*int32)(unsafe.Add(a, uint32(qg&N<<(uint(O)%32))+uint32(_consts[10])))
	qh = int32(uint32(qg)>>(uint(L)%32)) ^ HD
	HE = *(*int32)(unsafe.Add(a, uint32(qh&N<<(uint(O)%32))+uint32(_consts[10])))
	qi = int32(uint32(qh)>>(uint(L)%32)) ^ HE
	HF = *(*int32)(unsafe.Add(a, uint32(qi&N<<(uint(O)%32))+uint32(_consts[10])))
	qj = HA ^ (HF ^ qc) ^ int32(uint32(qi)>>(uint(L)%32))
	HG = *(*int32)(unsafe.Add(a, uint32(qj&N<<(uint(O)%32))+uint32(_consts[10])))
	qk = int32(uint32(qj)>>(uint(L)%32)) ^ HG
	HH = *(*int32)(unsafe.Add(a, uint32(qk&N<<(uint(O)%32))+uint32(_consts[10])))
	ql = int32(uint32(qk)>>(uint(L)%32)) ^ HH
	HI = *(*int32)(unsafe.Add(a, uint32(ql&N<<(uint(O)%32))+uint32(_consts[10])))
	qm = int32(uint32(ql)>>(uint(L)%32)) ^ HI
	HJ = *(*int32)(unsafe.Add(a, uint32(qm&N<<(uint(O)%32))+uint32(_consts[10])))
	qn = Hz ^ (HJ ^ qb) ^ int32(uint32(qm)>>(uint(L)%32))
	HK = *(*int32)(unsafe.Add(a, uint32(qn&N<<(uint(O)%32))+uint32(_consts[10])))
	qo = int32(uint32(qn)>>(uint(L)%32)) ^ HK
	HL = *(*int32)(unsafe.Add(a, uint32(qo&N<<(uint(O)%32))+uint32(_consts[10])))
	qp = int32(uint32(qo)>>(uint(L)%32)) ^ HL
	HM = *(*int32)(unsafe.Add(a, uint32(qp&N<<(uint(O)%32))+uint32(_consts[10])))
	qq = int32(uint32(qp)>>(uint(L)%32)) ^ HM
	HN = *(*int32)(unsafe.Add(a, uint32(qq&N<<(uint(O)%32))+uint32(_consts[10])))
	qr = Hy ^ (HN ^ qd) ^ int32(uint32(qq)>>(uint(L)%32))
	HO = *(*int32)(unsafe.Add(a, uint32(qr&N<<(uint(O)%32))+uint32(_consts[10])))
	qs = int32(uint32(qr)>>(uint(L)%32)) ^ HO
	HP = *(*int32)(unsafe.Add(a, uint32(qs&N<<(uint(O)%32))+uint32(_consts[10])))
	qt = int32(uint32(qs)>>(uint(L)%32)) ^ HP
	HQ = *(*int32)(unsafe.Add(a, uint32(qt&N<<(uint(O)%32))+uint32(_consts[10])))
	qu = int32(uint32(qt)>>(uint(L)%32)) ^ HQ
	HR = *(*int32)(unsafe.Add(a, uint32(qu&N<<(uint(O)%32))+uint32(_consts[10])))
	qv = Hx ^ (HR ^ qe) ^ int32(uint32(qu)>>(uint(L)%32))
	HS = *(*int32)(unsafe.Add(a, uint32(qv&N<<(uint(O)%32))+uint32(_consts[10])))
	qw = int32(uint32(qv)>>(uint(L)%32)) ^ HS
	HT = *(*int32)(unsafe.Add(a, uint32(qw&N<<(uint(O)%32))+uint32(_consts[10])))
	qx = int32(uint32(qw)>>(uint(L)%32)) ^ HT
	HU = *(*int32)(unsafe.Add(a, uint32(qx&N<<(uint(O)%32))+uint32(_consts[10])))
	qy = int32(uint32(qx)>>(uint(L)%32)) ^ HU
	HV = *(*int32)(unsafe.Add(a, uint32(qy&N<<(uint(O)%32))+uint32(_consts[10])))
	g2 = int32(uint32(qy)>>(uint(L)%32)) ^ HV
	g3 = cr + 20
	eN = cL + g1*-20
	goto d6
at:
	cK = gX
	cp = pO
	cL = pP
	goto s
au:
	cK = gZ
	cp = pQ
	cL = pR
	goto s
av:
	cK = g0
	cp = pT
	cL = pU
	goto s
eh:
	qa = cK
	cr = cp
	qb = bb
	qc = bb
	qd = bb
	qe = bb
	goto ej
d7:
	g4 = g2
	aG = g3
	qz = eN
ek:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	HW = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	bO = 255
	bc = 2
	HX = *(*int32)(unsafe.Add(a, uint32((HW^g4)&bO<<(uint(bc)%32))+uint32(_consts[10])))
	aH = 8
	qA = HX ^ int32(uint32(g4)>>(uint(aH)%32))
	HY = int32(*(*uint8)(unsafe.Add(a, uint32(aG+1))))
	HZ = *(*int32)(unsafe.Add(a, uint32((HY^qA)&bO<<(uint(bc)%32))+uint32(_consts[10])))
	qB = int32(uint32(qA)>>(uint(aH)%32)) ^ HZ
	H0 = int32(*(*uint8)(unsafe.Add(a, uint32(aG+bc))))
	H1 = *(*int32)(unsafe.Add(a, uint32((H0^qB)&bO<<(uint(bc)%32))+uint32(_consts[10])))
	qC = int32(uint32(qB)>>(uint(aH)%32)) ^ H1
	H2 = int32(*(*uint8)(unsafe.Add(a, uint32(aG+3))))
	H3 = *(*int32)(unsafe.Add(a, uint32((H2^qC)&bO<<(uint(bc)%32))+uint32(_consts[10])))
	qD = int32(uint32(qC)>>(uint(aH)%32)) ^ H3
	H4 = int32(*(*uint8)(unsafe.Add(a, uint32(aG+4))))
	H5 = *(*int32)(unsafe.Add(a, uint32((H4^qD)&bO<<(uint(bc)%32))+uint32(_consts[10])))
	qE = int32(uint32(qD)>>(uint(aH)%32)) ^ H5
	H6 = int32(*(*uint8)(unsafe.Add(a, uint32(aG+5))))
	H7 = *(*int32)(unsafe.Add(a, uint32((H6^qE)&bO<<(uint(bc)%32))+uint32(_consts[10])))
	qF = int32(uint32(qE)>>(uint(aH)%32)) ^ H7
	H8 = int32(*(*uint8)(unsafe.Add(a, uint32(aG+6))))
	H9 = *(*int32)(unsafe.Add(a, uint32((H8^qF)&bO<<(uint(bc)%32))+uint32(_consts[10])))
	qG = int32(uint32(qF)>>(uint(aH)%32)) ^ H9
	qH = 7
	Ia = int32(*(*uint8)(unsafe.Add(a, uint32(aG+qH))))
	Ib = *(*int32)(unsafe.Add(a, uint32((Ia^qG)&bO<<(uint(bc)%32))+uint32(_consts[10])))
	qI = int32(uint32(qG)>>(uint(aH)%32)) ^ Ib
	qJ = aG + aH
	g5 = qz - aH
	if uint32(qH) < uint32(g5) {
		g4 = qI
		aG = qJ
		qz = g5
		goto ek
	}
	eO = qI
	bP = qJ
	bQ = g5
	goto d8
ea:
	qN = *(*int32)(unsafe.Add(a, uint32(k)+20))
	qO = 1
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = qN + qO
	Iq = *(*int32)(unsafe.Add(a, uint32(k)+8))
	Ir = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[8]))))
	*(*uint8)(unsafe.Add(a, uint32(qN+Iq))) = uint8(Ir)
	qP = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = qP + qO
	Is = *(*int32)(unsafe.Add(a, uint32(k)+8))
	It = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[9]))))
	*(*uint8)(unsafe.Add(a, uint32(qP+Is))) = uint8(It)
	qQ = 0
	*(*uint16)(unsafe.Add(a, uint32(k)+uint32(_consts[8]))) = uint16(qQ)
	qS = qQ
	goto ec
ed:
	aI = qT
	goto ee
ef:
	Iy = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Iz = *(*int32)(unsafe.Add(a, uint32(k)+16))
	base.MemoryCopy(m, Iy, Iz, aI)
	goto eg
bT:
	r0 = 0
	goto bY
bU:
	if aj&3 == 0 {
		cM = eP
		ct = aj
		cN = cs
		goto t
	}
	IN = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	IO = *(*int32)(unsafe.Add(a, uint32((IN^eP)&255<<2)+uint32(_consts[10])))
	hd = IO ^ int32(uint32(eP)>>8)
	q2 = 1
	q3 = aj + q2
	q4 = cs - q2
	if q4 == 0 {
		goto aw
	}
	if q3&3 == 0 {
		goto aw
	}
	IP = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+1)))
	he = 2
	IQ = *(*int32)(unsafe.Add(a, uint32((IP^hd)&255<<(uint(he)%32))+uint32(_consts[10])))
	hf = IQ ^ int32(uint32(hd)>>8)
	q5 = aj + he
	q6 = cs - he
	if q6 == 0 {
		goto ax
	}
	if q5&3 == 0 {
		goto ax
	}
	IR = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+2)))
	IS = *(*int32)(unsafe.Add(a, uint32((IR^hf)&255<<2)+uint32(_consts[10])))
	hg = IS ^ int32(uint32(hf)>>8)
	q7 = 3
	q8 = aj + q7
	q9 = cs - q7
	if q9 == 0 {
		goto ay
	}
	if q8&3 == 0 {
		goto ay
	}
	IT = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+3)))
	IU = *(*int32)(unsafe.Add(a, uint32((IT^hg)&255<<2)+uint32(_consts[10])))
	ra = 4
	cM = IU ^ int32(uint32(hg)>>8)
	ct = aj + ra
	cN = cs - ra
t:
	hh = base.I32_div_u_s(cN, int32(20))
	rb = hh - 1
	if rb == 0 {
		goto el
	}
	rc = cM
	cu = ct
	rd = bd
	re = bd
	rf = bd
	rg = bd
	rh = rb
em:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	IV = *(*int32)(unsafe.Add(a, uint32(cu)))
	eQ = IV ^ rc
	dB = 22
	aa = 1020
	IW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eQ)>>(uint(dB)%32))&aa)+uint32(_consts[11])))
	dC = 14
	IX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eQ)>>(uint(dC)%32))&aa)+uint32(_consts[12])))
	dD = 6
	IY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eQ)>>(uint(dD)%32))&aa)+uint32(_consts[13])))
	dE = 255
	dF = 2
	IZ = *(*int32)(unsafe.Add(a, uint32(eQ&dE<<(uint(dF)%32))+uint32(_consts[14])))
	ri = IW ^ (IX ^ (IY ^ IZ))
	I0 = *(*int32)(unsafe.Add(a, uint32(cu+16)))
	eR = I0 ^ rg
	I1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eR)>>(uint(dB)%32))&aa)+uint32(_consts[11])))
	I2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eR)>>(uint(dC)%32))&aa)+uint32(_consts[12])))
	I3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eR)>>(uint(dD)%32))&aa)+uint32(_consts[13])))
	I4 = *(*int32)(unsafe.Add(a, uint32(eR&dE<<(uint(dF)%32))+uint32(_consts[14])))
	rj = I1 ^ (I2 ^ (I3 ^ I4))
	I5 = *(*int32)(unsafe.Add(a, uint32(cu+12)))
	eS = I5 ^ rf
	I6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eS)>>(uint(dB)%32))&aa)+uint32(_consts[11])))
	I7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eS)>>(uint(dC)%32))&aa)+uint32(_consts[12])))
	I8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eS)>>(uint(dD)%32))&aa)+uint32(_consts[13])))
	I9 = *(*int32)(unsafe.Add(a, uint32(eS&dE<<(uint(dF)%32))+uint32(_consts[14])))
	rk = I6 ^ (I7 ^ (I8 ^ I9))
	Ja = *(*int32)(unsafe.Add(a, uint32(cu+8)))
	eT = Ja ^ rd
	Jb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eT)>>(uint(dB)%32))&aa)+uint32(_consts[11])))
	Jc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eT)>>(uint(dC)%32))&aa)+uint32(_consts[12])))
	Jd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eT)>>(uint(dD)%32))&aa)+uint32(_consts[13])))
	Je = *(*int32)(unsafe.Add(a, uint32(eT&dE<<(uint(dF)%32))+uint32(_consts[14])))
	rl = Jb ^ (Jc ^ (Jd ^ Je))
	Jf = *(*int32)(unsafe.Add(a, uint32(cu+4)))
	eU = Jf ^ re
	Jg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eU)>>(uint(dB)%32))&aa)+uint32(_consts[11])))
	Jh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eU)>>(uint(dC)%32))&aa)+uint32(_consts[12])))
	Ji = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eU)>>(uint(dD)%32))&aa)+uint32(_consts[13])))
	Jj = *(*int32)(unsafe.Add(a, uint32(eU&dE<<(uint(dF)%32))+uint32(_consts[14])))
	rm = Jg ^ (Jh ^ (Ji ^ Jj))
	rn = rh - 1
	if rn != 0 {
		rc = ri
		cu = cu + 20
		rd = rl
		re = rm
		rf = rk
		rg = rj
		rh = rn
		goto em
	}
	ro = 20
	rp = ri
	cv = ct + hh*ro - ro
	rq = rl
	rr = rm
	rs = rk
	rt = rj
en:
	Jk = *(*int32)(unsafe.Add(a, uint32(cv)+16))
	Jl = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	Jm = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	Jn = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	Jo = *(*int32)(unsafe.Add(a, uint32(cv)))
	ru = Jo ^ rp
	P = 8
	Q = 255
	R = 2
	Jp = *(*int32)(unsafe.Add(a, uint32(ru&Q<<(uint(R)%32))+uint32(_consts[10])))
	rv = int32(uint32(ru)>>(uint(P)%32)) ^ Jp
	Jq = *(*int32)(unsafe.Add(a, uint32(rv&Q<<(uint(R)%32))+uint32(_consts[10])))
	rw = int32(uint32(rv)>>(uint(P)%32)) ^ Jq
	Jr = *(*int32)(unsafe.Add(a, uint32(rw&Q<<(uint(R)%32))+uint32(_consts[10])))
	rx = int32(uint32(rw)>>(uint(P)%32)) ^ Jr
	Js = *(*int32)(unsafe.Add(a, uint32(rx&Q<<(uint(R)%32))+uint32(_consts[10])))
	ry = Jn ^ (Js ^ rr) ^ int32(uint32(rx)>>(uint(P)%32))
	Jt = *(*int32)(unsafe.Add(a, uint32(ry&Q<<(uint(R)%32))+uint32(_consts[10])))
	rz = int32(uint32(ry)>>(uint(P)%32)) ^ Jt
	Ju = *(*int32)(unsafe.Add(a, uint32(rz&Q<<(uint(R)%32))+uint32(_consts[10])))
	rA = int32(uint32(rz)>>(uint(P)%32)) ^ Ju
	Jv = *(*int32)(unsafe.Add(a, uint32(rA&Q<<(uint(R)%32))+uint32(_consts[10])))
	rB = int32(uint32(rA)>>(uint(P)%32)) ^ Jv
	Jw = *(*int32)(unsafe.Add(a, uint32(rB&Q<<(uint(R)%32))+uint32(_consts[10])))
	rC = Jm ^ (Jw ^ rq) ^ int32(uint32(rB)>>(uint(P)%32))
	Jx = *(*int32)(unsafe.Add(a, uint32(rC&Q<<(uint(R)%32))+uint32(_consts[10])))
	rD = int32(uint32(rC)>>(uint(P)%32)) ^ Jx
	Jy = *(*int32)(unsafe.Add(a, uint32(rD&Q<<(uint(R)%32))+uint32(_consts[10])))
	rE = int32(uint32(rD)>>(uint(P)%32)) ^ Jy
	Jz = *(*int32)(unsafe.Add(a, uint32(rE&Q<<(uint(R)%32))+uint32(_consts[10])))
	rF = int32(uint32(rE)>>(uint(P)%32)) ^ Jz
	JA = *(*int32)(unsafe.Add(a, uint32(rF&Q<<(uint(R)%32))+uint32(_consts[10])))
	rG = Jl ^ (JA ^ rs) ^ int32(uint32(rF)>>(uint(P)%32))
	JB = *(*int32)(unsafe.Add(a, uint32(rG&Q<<(uint(R)%32))+uint32(_consts[10])))
	rH = int32(uint32(rG)>>(uint(P)%32)) ^ JB
	JC = *(*int32)(unsafe.Add(a, uint32(rH&Q<<(uint(R)%32))+uint32(_consts[10])))
	rI = int32(uint32(rH)>>(uint(P)%32)) ^ JC
	JD = *(*int32)(unsafe.Add(a, uint32(rI&Q<<(uint(R)%32))+uint32(_consts[10])))
	rJ = int32(uint32(rI)>>(uint(P)%32)) ^ JD
	JE = *(*int32)(unsafe.Add(a, uint32(rJ&Q<<(uint(R)%32))+uint32(_consts[10])))
	rK = Jk ^ (JE ^ rt) ^ int32(uint32(rJ)>>(uint(P)%32))
	JF = *(*int32)(unsafe.Add(a, uint32(rK&Q<<(uint(R)%32))+uint32(_consts[10])))
	rL = int32(uint32(rK)>>(uint(P)%32)) ^ JF
	JG = *(*int32)(unsafe.Add(a, uint32(rL&Q<<(uint(R)%32))+uint32(_consts[10])))
	rM = int32(uint32(rL)>>(uint(P)%32)) ^ JG
	JH = *(*int32)(unsafe.Add(a, uint32(rM&Q<<(uint(R)%32))+uint32(_consts[10])))
	rN = int32(uint32(rM)>>(uint(P)%32)) ^ JH
	JI = *(*int32)(unsafe.Add(a, uint32(rN&Q<<(uint(R)%32))+uint32(_consts[10])))
	hi = int32(uint32(rN)>>(uint(P)%32)) ^ JI
	hj = cv + 20
	eV = cN + hh*-20
	goto bV
aw:
	cM = hd
	ct = q3
	cN = q4
	goto t
ax:
	cM = hf
	ct = q5
	cN = q6
	goto t
ay:
	cM = hg
	ct = q8
	cN = q9
	goto t
el:
	rp = cM
	cv = ct
	rq = bd
	rr = bd
	rs = bd
	rt = bd
	goto en
bW:
	hk = hi
	aJ = hj
	rO = eV
eo:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	JJ = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	bS = 255
	be = 2
	JK = *(*int32)(unsafe.Add(a, uint32((JJ^hk)&bS<<(uint(be)%32))+uint32(_consts[10])))
	aK = 8
	rP = JK ^ int32(uint32(hk)>>(uint(aK)%32))
	JL = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+1))))
	JM = *(*int32)(unsafe.Add(a, uint32((JL^rP)&bS<<(uint(be)%32))+uint32(_consts[10])))
	rQ = int32(uint32(rP)>>(uint(aK)%32)) ^ JM
	JN = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+be))))
	JO = *(*int32)(unsafe.Add(a, uint32((JN^rQ)&bS<<(uint(be)%32))+uint32(_consts[10])))
	rR = int32(uint32(rQ)>>(uint(aK)%32)) ^ JO
	JP = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+3))))
	JQ = *(*int32)(unsafe.Add(a, uint32((JP^rR)&bS<<(uint(be)%32))+uint32(_consts[10])))
	rS = int32(uint32(rR)>>(uint(aK)%32)) ^ JQ
	JR = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+4))))
	JS = *(*int32)(unsafe.Add(a, uint32((JR^rS)&bS<<(uint(be)%32))+uint32(_consts[10])))
	rT = int32(uint32(rS)>>(uint(aK)%32)) ^ JS
	JT = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+5))))
	JU = *(*int32)(unsafe.Add(a, uint32((JT^rT)&bS<<(uint(be)%32))+uint32(_consts[10])))
	rU = int32(uint32(rT)>>(uint(aK)%32)) ^ JU
	JV = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+6))))
	JW = *(*int32)(unsafe.Add(a, uint32((JV^rU)&bS<<(uint(be)%32))+uint32(_consts[10])))
	rV = int32(uint32(rU)>>(uint(aK)%32)) ^ JW
	rW = 7
	JX = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+rW))))
	JY = *(*int32)(unsafe.Add(a, uint32((JX^rV)&bS<<(uint(be)%32))+uint32(_consts[10])))
	rX = int32(uint32(rV)>>(uint(aK)%32)) ^ JY
	rY = aJ + aK
	hl = rO - aK
	if uint32(rW) < uint32(hl) {
		hk = rX
		aJ = rY
		rO = hl
		goto eo
	}
	eW = rX
	bT = rY
	bU = hl
	goto bX
bK:
	Kf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r1 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(Kf) < uint32(r1+2) {
		goto ep
	}
	hs = r1
eq:
	r5 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = hs + r5
	Ko = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Kp = *(*int32)(unsafe.Add(a, uint32(e)+48))
	*(*uint8)(unsafe.Add(a, uint32(Ko+hs))) = uint8(Kp)
	r6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r6 + r5
	Kq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Kr = *(*int32)(unsafe.Add(a, uint32(e)+48))
	Ks = int32(uint32(Kr) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(Kq+r6))) = uint8(Ks)
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	goto bL
ep:
	bf = *(*int32)(unsafe.Add(a, uint32(e)+28))
	m.StepsLeft = d - 1
	Fn1245(m, bf)
	a = m.M
	d = m.StepsLeft
	r2 = *(*int32)(unsafe.Add(a, uint32(bf)+20))
	r3 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if uint32(r2) < uint32(r3) {
		goto er
	}
	aL = r3
es:
	if aL == 0 {
		goto az
	}
	if aL != 0 {
		goto et
	}
eu:
	Ki = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = Ki + aL
	Kj = *(*int32)(unsafe.Add(a, uint32(bf)+16))
	*(*int32)(unsafe.Add(a, uint32(bf)+16)) = Kj + aL
	Kk = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = Kk + aL
	Kl = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = Kl - aL
	r4 = *(*int32)(unsafe.Add(a, uint32(bf)+20))
	*(*int32)(unsafe.Add(a, uint32(bf)+20)) = r4 - aL
	if r4 != aL {
		goto az
	}
	Km = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	*(*int32)(unsafe.Add(a, uint32(bf)+16)) = Km
az:
	Kn = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if Kn != 0 {
		goto bH
	}
	hs = 0
	goto eq
er:
	aL = r2
	goto es
et:
	Kg = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Kh = *(*int32)(unsafe.Add(a, uint32(bf)+16))
	base.MemoryCopy(m, Kg, Kh, aL)
	goto eu
bM:
	aM = r7
	goto bN
bO:
	Kt = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Ku = *(*int32)(unsafe.Add(a, uint32(bg)+16))
	base.MemoryCopy(m, Kt, Ku, aM)
	goto bP
bG:
	m.StepsLeft = d
	return 0
a0:
	if eZ == 0 {
		goto ev
	}
	KH = *(*int32)(unsafe.Add(a, uint32(b)+136))
	switch KH - 2 {
	case 0:
		goto C
	case 1:
		goto u
	default:
	}
	Nx = *(*int32)(unsafe.Add(a, uint32(eZ*12)+uint32(_consts[15])))
	e2 = Nx
	goto a1
ev:
	m.StepsLeft = d - 1
	KG = Fn1230(m, b, ab)
	a = m.M
	d = m.StepsLeft
	bY = KG
	goto y
u:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	sQ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if 259 <= uint32(sQ) {
		goto ew
	}
	m.StepsLeft = d - 1
	Fn1227(m, b)
	a = m.M
	d = m.StepsLeft
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ab != 0 {
		goto aA
	}
	if 259 <= uint32(e0) {
		goto aA
	}
	dK = 0
v:
	bY = dK
	goto y
C:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	KI = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if KI != 0 {
		goto aB
	}
	m.StepsLeft = d - 1
	Fn1227(m, b)
	a = m.M
	d = m.StepsLeft
	KJ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if KJ != 0 {
		goto aB
	}
	if ab != 0 {
		goto ex
	}
	dH = 0
w:
	bY = dH
	goto y
ex:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = 0
	if ab == 4 {
		goto ey
	}
	Ly = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if Ly == 0 {
		goto aC
	}
	hA = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if 0 <= hA {
		goto ez
	}
	sF = 0
eA:
	LA = *(*int32)(unsafe.Add(a, uint32(b)+108))
	m.StepsLeft = d - 1
	Fn1246(m, b, sF, LA-hA, 0)
	a = m.M
	d = m.StepsLeft
	LB = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = LB
	bj = *(*int32)(unsafe.Add(a, uint32(b)))
	o = *(*int32)(unsafe.Add(a, uint32(bj)+28))
	sG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[7])))
	if sG == 16 {
		goto eB
	}
	if sG < 8 {
		goto eC
	}
	sL = *(*int32)(unsafe.Add(a, uint32(o)+20))
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = sL + 1
	LG = *(*int32)(unsafe.Add(a, uint32(o)+8))
	LH = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[8]))))
	*(*uint8)(unsafe.Add(a, uint32(sL+LG))) = uint8(LH)
	LI = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(o)+uint32(_consts[8]))) = uint16(LI)
	LJ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[7])))
	sM = LJ - 8
eD:
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[7]))) = sM
eC:
	sN = *(*int32)(unsafe.Add(a, uint32(o)+20))
	sO = *(*int32)(unsafe.Add(a, uint32(bj)+16))
	if uint32(sN) < uint32(sO) {
		goto eE
	}
	aP = sO
eF:
	if aP == 0 {
		goto aD
	}
	if aP != 0 {
		goto eG
	}
eH:
	LM = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = LM + aP
	LN = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = LN + aP
	LO = *(*int32)(unsafe.Add(a, uint32(bj)+20))
	*(*int32)(unsafe.Add(a, uint32(bj)+20)) = LO + aP
	LP = *(*int32)(unsafe.Add(a, uint32(bj)+16))
	*(*int32)(unsafe.Add(a, uint32(bj)+16)) = LP - aP
	sP = *(*int32)(unsafe.Add(a, uint32(o)+20))
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = sP - aP
	if aP != sP {
		goto aD
	}
	LQ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = LQ
aD:
	LR = *(*int32)(unsafe.Add(a, uint32(b)))
	LS = *(*int32)(unsafe.Add(a, uint32(LR)+16))
	if LS != 0 {
		goto aC
	}
	dH = 0
	goto w
eI:
	dH = 0
	goto w
aB:
	hx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = hx
	KK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	KL = *(*int32)(unsafe.Add(a, uint32(b)+108))
	sc = int32(*(*uint8)(unsafe.Add(a, uint32(KK+KL))))
	sd = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	cP = 1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = sd + cP
	KM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*uint8)(unsafe.Add(a, uint32(sd+KM))) = uint8(hx)
	se = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = se + cP
	KN = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*uint8)(unsafe.Add(a, uint32(se+KN))) = uint8(hx)
	sf = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = sf + cP
	KO = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*uint8)(unsafe.Add(a, uint32(sf+KO))) = uint8(sc)
	sg = b + 148 + sc<<2
	KP = int32(*(*uint16)(unsafe.Add(a, uint32(sg))))
	KQ = KP + cP
	*(*uint16)(unsafe.Add(a, uint32(sg))) = uint16(KQ)
	KR = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = KR - cP
	KS = *(*int32)(unsafe.Add(a, uint32(b)+108))
	sh = KS + cP
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = sh
	KT = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	KU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	if KT != KU {
		goto C
	}
	hy = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if 0 <= hy {
		goto eJ
	}
	si = 0
eK:
	m.StepsLeft = d - 1
	Fn1246(m, b, si, sh-hy, 0)
	a = m.M
	d = m.StepsLeft
	KW = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = KW
	bh = *(*int32)(unsafe.Add(a, uint32(b)))
	l = *(*int32)(unsafe.Add(a, uint32(bh)+28))
	sj = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[7])))
	if sj == 16 {
		goto eL
	}
	if sj < 8 {
		goto eM
	}
	so = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = so + 1
	K1 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	K2 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[8]))))
	*(*uint8)(unsafe.Add(a, uint32(so+K1))) = uint8(K2)
	K3 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(l)+uint32(_consts[8]))) = uint16(K3)
	K4 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[7])))
	sp = K4 - 8
eN:
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[7]))) = sp
eM:
	sq = *(*int32)(unsafe.Add(a, uint32(l)+20))
	sr = *(*int32)(unsafe.Add(a, uint32(bh)+16))
	if uint32(sq) < uint32(sr) {
		goto eO
	}
	aN = sr
eP:
	if aN == 0 {
		goto aE
	}
	if aN != 0 {
		goto eQ
	}
eR:
	K7 = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = K7 + aN
	K8 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = K8 + aN
	K9 = *(*int32)(unsafe.Add(a, uint32(bh)+20))
	*(*int32)(unsafe.Add(a, uint32(bh)+20)) = K9 + aN
	La = *(*int32)(unsafe.Add(a, uint32(bh)+16))
	*(*int32)(unsafe.Add(a, uint32(bh)+16)) = La - aN
	ss = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = ss - aN
	if aN != ss {
		goto aE
	}
	Lb = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = Lb
aE:
	Lc = *(*int32)(unsafe.Add(a, uint32(b)))
	Ld = *(*int32)(unsafe.Add(a, uint32(Lc)+16))
	if Ld != 0 {
		goto C
	}
	goto eI
eJ:
	KV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	si = KV + hy
	goto eK
eL:
	sk = *(*int32)(unsafe.Add(a, uint32(l)+20))
	sl = 1
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = sk + sl
	KX = *(*int32)(unsafe.Add(a, uint32(l)+8))
	KY = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[8]))))
	*(*uint8)(unsafe.Add(a, uint32(sk+KX))) = uint8(KY)
	sm = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = sm + sl
	KZ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	K0 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[9]))))
	*(*uint8)(unsafe.Add(a, uint32(sm+KZ))) = uint8(K0)
	sn = 0
	*(*uint16)(unsafe.Add(a, uint32(l)+uint32(_consts[8]))) = uint16(sn)
	sp = sn
	goto eN
eO:
	aN = sq
	goto eP
eQ:
	K5 = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	K6 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	base.MemoryCopy(m, K5, K6, aN)
	goto eR
ey:
	hz = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if 0 <= hz {
		goto eS
	}
	st = 0
eT:
	Lf = *(*int32)(unsafe.Add(a, uint32(b)+108))
	m.StepsLeft = d - 1
	Fn1246(m, b, st, Lf-hz, 1)
	a = m.M
	d = m.StepsLeft
	Lg = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Lg
	bi = *(*int32)(unsafe.Add(a, uint32(b)))
	n = *(*int32)(unsafe.Add(a, uint32(bi)+28))
	su = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[7])))
	if su == 16 {
		goto eU
	}
	if su < 8 {
		goto eV
	}
	sz = *(*int32)(unsafe.Add(a, uint32(n)+20))
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = sz + 1
	Ll = *(*int32)(unsafe.Add(a, uint32(n)+8))
	Lm = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[8]))))
	*(*uint8)(unsafe.Add(a, uint32(sz+Ll))) = uint8(Lm)
	Ln = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(n)+uint32(_consts[8]))) = uint16(Ln)
	Lo = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[7])))
	sA = Lo - 8
eW:
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[7]))) = sA
eV:
	sB = *(*int32)(unsafe.Add(a, uint32(n)+20))
	sC = *(*int32)(unsafe.Add(a, uint32(bi)+16))
	if uint32(sB) < uint32(sC) {
		goto eX
	}
	aO = sC
eY:
	if aO == 0 {
		goto aF
	}
	if aO != 0 {
		goto eZ
	}
e0:
	Lr = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = Lr + aO
	Ls = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = Ls + aO
	Lt = *(*int32)(unsafe.Add(a, uint32(bi)+20))
	*(*int32)(unsafe.Add(a, uint32(bi)+20)) = Lt + aO
	Lu = *(*int32)(unsafe.Add(a, uint32(bi)+16))
	*(*int32)(unsafe.Add(a, uint32(bi)+16)) = Lu - aO
	sD = *(*int32)(unsafe.Add(a, uint32(n)+20))
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = sD - aO
	if aO != sD {
		goto aF
	}
	Lv = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = Lv
aF:
	Lw = *(*int32)(unsafe.Add(a, uint32(b)))
	Lx = *(*int32)(unsafe.Add(a, uint32(Lw)+16))
	if Lx != 0 {
		goto e1
	}
	sE = 2
e2:
	dH = sE
	goto w
eS:
	Le = *(*int32)(unsafe.Add(a, uint32(b)+56))
	st = Le + hz
	goto eT
eU:
	sv = *(*int32)(unsafe.Add(a, uint32(n)+20))
	sw = 1
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = sv + sw
	Lh = *(*int32)(unsafe.Add(a, uint32(n)+8))
	Li = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[8]))))
	*(*uint8)(unsafe.Add(a, uint32(sv+Lh))) = uint8(Li)
	sx = *(*int32)(unsafe.Add(a, uint32(n)+20))
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = sx + sw
	Lj = *(*int32)(unsafe.Add(a, uint32(n)+8))
	Lk = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[9]))))
	*(*uint8)(unsafe.Add(a, uint32(sx+Lj))) = uint8(Lk)
	sy = 0
	*(*uint16)(unsafe.Add(a, uint32(n)+uint32(_consts[8]))) = uint16(sy)
	sA = sy
	goto eW
eX:
	aO = sB
	goto eY
eZ:
	Lp = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	Lq = *(*int32)(unsafe.Add(a, uint32(n)+16))
	base.MemoryCopy(m, Lp, Lq, aO)
	goto e0
e1:
	sE = 3
	goto e2
aC:
	dH = 1
	goto w
ez:
	Lz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	sF = Lz + hA
	goto eA
eB:
	sH = *(*int32)(unsafe.Add(a, uint32(o)+20))
	sI = 1
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = sH + sI
	LC = *(*int32)(unsafe.Add(a, uint32(o)+8))
	LD = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[8]))))
	*(*uint8)(unsafe.Add(a, uint32(sH+LC))) = uint8(LD)
	sJ = *(*int32)(unsafe.Add(a, uint32(o)+20))
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = sJ + sI
	LE = *(*int32)(unsafe.Add(a, uint32(o)+8))
	LF = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[9]))))
	*(*uint8)(unsafe.Add(a, uint32(sJ+LE))) = uint8(LF)
	sK = 0
	*(*uint16)(unsafe.Add(a, uint32(o)+uint32(_consts[8]))) = uint16(sK)
	sM = sK
	goto eD
eE:
	aP = sN
	goto eF
eG:
	LK = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	LL = *(*int32)(unsafe.Add(a, uint32(o)+16))
	base.MemoryCopy(m, LK, LL, aP)
	goto eH
e3:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = 0
	if ab == 4 {
		goto e4
	}
	Nc = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if Nc == 0 {
		goto aG
	}
	hI = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if 0 <= hI {
		goto e5
	}
	tG = 0
e6:
	Ne = *(*int32)(unsafe.Add(a, uint32(b)+108))
	m.StepsLeft = d - 1
	Fn1246(m, b, tG, Ne-hI, 0)
	a = m.M
	d = m.StepsLeft
	Nf = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Nf
	bm = *(*int32)(unsafe.Add(a, uint32(b)))
	r = *(*int32)(unsafe.Add(a, uint32(bm)+28))
	tH = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[7])))
	if tH == 16 {
		goto e7
	}
	if tH < 8 {
		goto e8
	}
	tM = *(*int32)(unsafe.Add(a, uint32(r)+20))
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = tM + 1
	Nk = *(*int32)(unsafe.Add(a, uint32(r)+8))
	Nl = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[8]))))
	*(*uint8)(unsafe.Add(a, uint32(tM+Nk))) = uint8(Nl)
	Nm = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(r)+uint32(_consts[8]))) = uint16(Nm)
	Nn = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[7])))
	tN = Nn - 8
e9:
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[7]))) = tN
e8:
	tO = *(*int32)(unsafe.Add(a, uint32(r)+20))
	tP = *(*int32)(unsafe.Add(a, uint32(bm)+16))
	if uint32(tO) < uint32(tP) {
		goto fa
	}
	aT = tP
fb:
	if aT == 0 {
		goto aH
	}
	if aT != 0 {
		goto fc
	}
fd:
	Nq = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = Nq + aT
	Nr = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = Nr + aT
	Ns = *(*int32)(unsafe.Add(a, uint32(bm)+20))
	*(*int32)(unsafe.Add(a, uint32(bm)+20)) = Ns + aT
	Nt = *(*int32)(unsafe.Add(a, uint32(bm)+16))
	*(*int32)(unsafe.Add(a, uint32(bm)+16)) = Nt - aT
	tQ = *(*int32)(unsafe.Add(a, uint32(r)+20))
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = tQ - aT
	if aT != tQ {
		goto aH
	}
	Nu = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = Nu
aH:
	Nv = *(*int32)(unsafe.Add(a, uint32(b)))
	Nw = *(*int32)(unsafe.Add(a, uint32(Nv)+16))
	if Nw != 0 {
		goto aG
	}
	dK = 0
	goto v
fe:
	dK = 0
	goto v
aI:
	hG = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if 0 <= hG {
		goto ff
	}
	tj = 0
fg:
	m.StepsLeft = d - 1
	Fn1246(m, b, tj, ti-hG, 0)
	a = m.M
	d = m.StepsLeft
	MA = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = MA
	bk = *(*int32)(unsafe.Add(a, uint32(b)))
	p = *(*int32)(unsafe.Add(a, uint32(bk)+28))
	tk = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[7])))
	if tk == 16 {
		goto fh
	}
	if tk < 8 {
		goto fi
	}
	tp = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = tp + 1
	MF = *(*int32)(unsafe.Add(a, uint32(p)+8))
	MG = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[8]))))
	*(*uint8)(unsafe.Add(a, uint32(tp+MF))) = uint8(MG)
	MH = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(p)+uint32(_consts[8]))) = uint16(MH)
	MI = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[7])))
	tq = MI - 8
fj:
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[7]))) = tq
fi:
	tr = *(*int32)(unsafe.Add(a, uint32(p)+20))
	ts = *(*int32)(unsafe.Add(a, uint32(bk)+16))
	if uint32(tr) < uint32(ts) {
		goto fk
	}
	aR = ts
fl:
	if aR == 0 {
		goto aJ
	}
	if aR != 0 {
		goto fm
	}
fn:
	ML = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = ML + aR
	MM = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = MM + aR
	MN = *(*int32)(unsafe.Add(a, uint32(bk)+20))
	*(*int32)(unsafe.Add(a, uint32(bk)+20)) = MN + aR
	MO = *(*int32)(unsafe.Add(a, uint32(bk)+16))
	*(*int32)(unsafe.Add(a, uint32(bk)+16)) = MO - aR
	tt = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = tt - aR
	if aR != tt {
		goto aJ
	}
	MP = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = MP
aJ:
	MQ = *(*int32)(unsafe.Add(a, uint32(b)))
	MR = *(*int32)(unsafe.Add(a, uint32(MQ)+16))
	if MR != 0 {
		goto u
	}
	goto fe
aK:
	Mp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tc = int32(*(*uint8)(unsafe.Add(a, uint32(Mp+tb))))
	cR = 1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = hF + cR
	Mq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	td = 0
	*(*uint8)(unsafe.Add(a, uint32(Mq+hF))) = uint8(td)
	te = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = te + cR
	Mr = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*uint8)(unsafe.Add(a, uint32(te+Mr))) = uint8(td)
	tf = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = tf + cR
	Ms = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*uint8)(unsafe.Add(a, uint32(tf+Ms))) = uint8(tc)
	tg = b + 148 + tc<<2
	Mt = int32(*(*uint16)(unsafe.Add(a, uint32(tg))))
	Mu = Mt + cR
	*(*uint16)(unsafe.Add(a, uint32(tg))) = uint16(Mu)
	Mv = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Mv - cR
	Mw = *(*int32)(unsafe.Add(a, uint32(b)+108))
	th = Mw + cR
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = th
	Mx = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	My = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	if Mx != My {
		goto u
	}
	ti = th
	goto aI
k:
	Mo = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	tb = dJ
	hF = Mo
	goto aK
aL:
	if aQ == 0 {
		dJ = aQ
		goto k
	}
	sS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dI = sS + aQ
	al = int32(*(*uint8)(unsafe.Add(a, uint32(dI-1))))
	LU = int32(*(*uint8)(unsafe.Add(a, uint32(dI))))
	if al != LU {
		dJ = aQ
		goto k
	}
	LV = int32(*(*uint8)(unsafe.Add(a, uint32(dI)+1)))
	if al != LV {
		dJ = aQ
		goto k
	}
	LW = int32(*(*uint8)(unsafe.Add(a, uint32(dI)+2)))
	if al != LW {
		dJ = aQ
		goto k
	}
	hC = sS
	hD = 2
fo:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	bW = aQ + hC
	sT = bW + 3
	LX = int32(*(*uint8)(unsafe.Add(a, uint32(sT))))
	if al != LX {
		bX = sT
		goto j
	}
	sU = bW + 4
	LY = int32(*(*uint8)(unsafe.Add(a, uint32(sU))))
	if al != LY {
		bX = sU
		goto j
	}
	sV = bW + 5
	LZ = int32(*(*uint8)(unsafe.Add(a, uint32(sV))))
	if al != LZ {
		bX = sV
		goto j
	}
	sW = bW + 6
	L0 = int32(*(*uint8)(unsafe.Add(a, uint32(sW))))
	if al != L0 {
		bX = sW
		goto j
	}
	sX = bW + 7
	L2 = int32(*(*uint8)(unsafe.Add(a, uint32(sX))))
	if al != L2 {
		bX = sX
		goto j
	}
	sY = bW + 8
	L6 = int32(*(*uint8)(unsafe.Add(a, uint32(sY))))
	if al != L6 {
		bX = sY
		goto j
	}
	sZ = bW + 9
	L9 = int32(*(*uint8)(unsafe.Add(a, uint32(sZ))))
	if al != L9 {
		bX = sZ
		goto j
	}
	s0 = hC + 8
	Ma = int32(*(*uint8)(unsafe.Add(a, uint32(bW+10))))
	if Ma == al {
		goto fp
	}
fq:
	bX = aQ + s0 + 2
j:
	s1 = bX - (dI + 258) + 258
	if uint32(s1) < uint32(hB) {
		goto fr
	}
	e1 = hB
fs:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e1
	hE = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if uint32(e1) < 3 {
		tb = aQ
		hF = hE
		goto aK
	}
	cQ = 1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = hE + cQ
	Mb = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*uint8)(unsafe.Add(a, uint32(Mb+hE))) = uint8(cQ)
	s2 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s2 + cQ
	Mc = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	s3 = 0
	*(*uint8)(unsafe.Add(a, uint32(s2+Mc))) = uint8(s3)
	s4 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = s4 + cQ
	Md = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	s5 = e1 - 3
	*(*uint8)(unsafe.Add(a, uint32(s4+Md))) = uint8(s5)
	s6 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = s3
	Me = int32(*(*uint8)(unsafe.Add(a, uint32(s5&255)+uint32(_consts[20]))))
	s7 = 2
	s8 = b + 1176 + Me<<(uint(s7)%32)
	Mf = int32(*(*uint16)(unsafe.Add(a, uint32(s8))))
	Mg = Mf + cQ
	*(*uint16)(unsafe.Add(a, uint32(s8))) = uint16(Mg)
	Mh = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	s9 = b + 2440 + Mh<<(uint(s7)%32)
	Mi = int32(*(*uint16)(unsafe.Add(a, uint32(s9))))
	Mj = Mi + cQ
	*(*uint16)(unsafe.Add(a, uint32(s9))) = uint16(Mj)
	Mk = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Mk - s6
	Ml = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ta = s6 + Ml
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ta
	Mm = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	Mn = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	if Mm != Mn {
		goto u
	}
	ti = ta
	goto aI
ew:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	LT = *(*int32)(unsafe.Add(a, uint32(b)+108))
	hB = sQ
	aQ = LT
	goto aL
aA:
	if e0 == 0 {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	sR = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if uint32(e0) < 3 {
		dJ = sR
		goto k
	}
	hB = e0
	aQ = sR
	goto aL
fp:
	if uint32(hD) < 250 {
		hC = s0
		hD = hD + 8
		goto fo
	}
	goto fq
fr:
	e1 = s1
	goto fs
ff:
	Mz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tj = Mz + hG
	goto fg
fh:
	tl = *(*int32)(unsafe.Add(a, uint32(p)+20))
	tm = 1
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = tl + tm
	MB = *(*int32)(unsafe.Add(a, uint32(p)+8))
	MC = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[8]))))
	*(*uint8)(unsafe.Add(a, uint32(tl+MB))) = uint8(MC)
	tn = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = tn + tm
	MD = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ME = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[9]))))
	*(*uint8)(unsafe.Add(a, uint32(tn+MD))) = uint8(ME)
	to = 0
	*(*uint16)(unsafe.Add(a, uint32(p)+uint32(_consts[8]))) = uint16(to)
	tq = to
	goto fj
fk:
	aR = tr
	goto fl
fm:
	MJ = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	MK = *(*int32)(unsafe.Add(a, uint32(p)+16))
	base.MemoryCopy(m, MJ, MK, aR)
	goto fn
e4:
	hH = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if 0 <= hH {
		goto ft
	}
	tu = 0
fu:
	MT = *(*int32)(unsafe.Add(a, uint32(b)+108))
	m.StepsLeft = d - 1
	Fn1246(m, b, tu, MT-hH, 1)
	a = m.M
	d = m.StepsLeft
	MU = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = MU
	bl = *(*int32)(unsafe.Add(a, uint32(b)))
	q = *(*int32)(unsafe.Add(a, uint32(bl)+28))
	tv = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[7])))
	if tv == 16 {
		goto fv
	}
	if tv < 8 {
		goto fw
	}
	tA = *(*int32)(unsafe.Add(a, uint32(q)+20))
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = tA + 1
	MZ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	M0 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[8]))))
	*(*uint8)(unsafe.Add(a, uint32(tA+MZ))) = uint8(M0)
	M1 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(q)+uint32(_consts[8]))) = uint16(M1)
	M2 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[7])))
	tB = M2 - 8
fx:
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[7]))) = tB
fw:
	tC = *(*int32)(unsafe.Add(a, uint32(q)+20))
	tD = *(*int32)(unsafe.Add(a, uint32(bl)+16))
	if uint32(tC) < uint32(tD) {
		goto fy
	}
	aS = tD
fz:
	if aS == 0 {
		goto aM
	}
	if aS != 0 {
		goto fA
	}
fB:
	M5 = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = M5 + aS
	M6 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = M6 + aS
	M7 = *(*int32)(unsafe.Add(a, uint32(bl)+20))
	*(*int32)(unsafe.Add(a, uint32(bl)+20)) = M7 + aS
	M8 = *(*int32)(unsafe.Add(a, uint32(bl)+16))
	*(*int32)(unsafe.Add(a, uint32(bl)+16)) = M8 - aS
	tE = *(*int32)(unsafe.Add(a, uint32(q)+20))
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = tE - aS
	if aS != tE {
		goto aM
	}
	M9 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = M9
aM:
	Na = *(*int32)(unsafe.Add(a, uint32(b)))
	Nb = *(*int32)(unsafe.Add(a, uint32(Na)+16))
	if Nb != 0 {
		goto fC
	}
	tF = 2
fD:
	dK = tF
	goto v
ft:
	MS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tu = MS + hH
	goto fu
fv:
	tw = *(*int32)(unsafe.Add(a, uint32(q)+20))
	tx = 1
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = tw + tx
	MV = *(*int32)(unsafe.Add(a, uint32(q)+8))
	MW = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[8]))))
	*(*uint8)(unsafe.Add(a, uint32(tw+MV))) = uint8(MW)
	ty = *(*int32)(unsafe.Add(a, uint32(q)+20))
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = ty + tx
	MX = *(*int32)(unsafe.Add(a, uint32(q)+8))
	MY = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[9]))))
	*(*uint8)(unsafe.Add(a, uint32(ty+MX))) = uint8(MY)
	tz = 0
	*(*uint16)(unsafe.Add(a, uint32(q)+uint32(_consts[8]))) = uint16(tz)
	tB = tz
	goto fx
fy:
	aS = tC
	goto fz
fA:
	M3 = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	M4 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	base.MemoryCopy(m, M3, M4, aS)
	goto fB
fC:
	tF = 3
	goto fD
aG:
	dK = 1
	goto v
e5:
	Nd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tG = Nd + hI
	goto e6
e7:
	tI = *(*int32)(unsafe.Add(a, uint32(r)+20))
	tJ = 1
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = tI + tJ
	Ng = *(*int32)(unsafe.Add(a, uint32(r)+8))
	Nh = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[8]))))
	*(*uint8)(unsafe.Add(a, uint32(tI+Ng))) = uint8(Nh)
	tK = *(*int32)(unsafe.Add(a, uint32(r)+20))
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = tK + tJ
	Ni = *(*int32)(unsafe.Add(a, uint32(r)+8))
	Nj = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[9]))))
	*(*uint8)(unsafe.Add(a, uint32(tK+Ni))) = uint8(Nj)
	tL = 0
	*(*uint16)(unsafe.Add(a, uint32(r)+uint32(_consts[8]))) = uint16(tL)
	tN = tL
	goto e9
fa:
	aT = tO
	goto fb
fc:
	No = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	Np = *(*int32)(unsafe.Add(a, uint32(r)+16))
	base.MemoryCopy(m, No, Np, aT)
	goto fd
a2:
	m.StepsLeft = d - 1
	Nz = m.T0[e2].(func(*base.Module, int32, int32) int32)(m, b, ab)
	a = m.M
	d = m.StepsLeft
	NA = m.G1
	if NA == 1 {
		goto a8
	}
	tS = Nz
	goto a3
a4:
	if bY&-2 == 2 {
		goto fE
	}
fF:
	if bY&-3 == 0 {
		goto fG
	}
	ND = base.B2i32(bY != 1)
	if bY != 1 {
		s = S
		e8 = ab
		f = b
		e9 = ND
		goto z
	}
	switch ab - 1 {
	case 0:
		goto fH
	default:
	case 4:
		goto x
	}
	e5 = 0
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	if 14 <= e6 {
		goto fI
	}
	NW = int32(*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))))
	ue = int32(int64(NW) | int64(e5<<(uint(e6)%32)))
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint16(ue)
	hN = ue
	hO = e6 + 3
fJ:
	if 9 <= hO {
		goto fK
	}
	if hO <= 0 {
		goto aN
	}
	ui = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ui + 1
	N0 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(ui+N0))) = uint8(hN)
aN:
	hP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = hP
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint16(hP)
	uj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e7 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = uj + e7
	N1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(uj+N1))) = uint8(e5)
	uk = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = uk + e7
	N2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(uk+N2))) = uint8(hP)
	ul = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ul + e7
	N3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	N4 = 65535
	*(*uint8)(unsafe.Add(a, uint32(ul+N3))) = uint8(N4)
	um = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = um + e7
	N5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	N6 = 255
	*(*uint8)(unsafe.Add(a, uint32(um+N5))) = uint8(N6)
	N7 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = N7 + e5
	if ab != 3 {
		goto x
	}
	N8 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	hQ = N8<<1 - 2
	un = *(*int32)(unsafe.Add(a, uint32(b)+68))
	N9 = 0
	*(*uint16)(unsafe.Add(a, uint32(hQ+un))) = uint16(N9)
	if hQ != 0 {
		goto fL
	}
fM:
	Oa = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if Oa != 0 {
		goto x
	}
	hR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = hR
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = hR
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hR
x:
	bn = *(*int32)(unsafe.Add(a, uint32(S)+28))
	m.StepsLeft = d - 1
	Fn1245(m, bn)
	a = m.M
	d = m.StepsLeft
	uo = *(*int32)(unsafe.Add(a, uint32(bn)+20))
	up = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if uint32(uo) < uint32(up) {
		goto fN
	}
	aU = up
fO:
	if aU == 0 {
		goto aO
	}
	if aU != 0 {
		goto fP
	}
fQ:
	Od = *(*int32)(unsafe.Add(a, uint32(S)+12))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = Od + aU
	Oe = *(*int32)(unsafe.Add(a, uint32(bn)+16))
	*(*int32)(unsafe.Add(a, uint32(bn)+16)) = Oe + aU
	Of = *(*int32)(unsafe.Add(a, uint32(S)+20))
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = Of + aU
	Og = *(*int32)(unsafe.Add(a, uint32(S)+16))
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = Og - aU
	uq = *(*int32)(unsafe.Add(a, uint32(bn)+20))
	*(*int32)(unsafe.Add(a, uint32(bn)+20)) = uq - aU
	if uq != aU {
		goto aO
	}
	Oh = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	*(*int32)(unsafe.Add(a, uint32(bn)+16)) = Oh
aO:
	ur = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if ur != 0 {
		s = S
		e8 = ab
		f = b
		e9 = ur
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = -1
	m.StepsLeft = d
	return 0
fE:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 666
	goto fF
fG:
	NC = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if NC != 0 {
		am = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = -1
	m.StepsLeft = d
	return 0
fH:
	NE = int32(*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))))
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	hK = int32(int64(NE) | int64(int32(2)<<(uint(hJ)%32)))
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint16(hK)
	if 14 <= hJ {
		goto fR
	}
	hL = hK
	e3 = hJ + 3
fS:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e3
	if 10 <= e3 {
		goto fT
	}
	hM = hL
	e4 = e3 + 7
fU:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e4
	if e4 == 16 {
		goto fV
	}
	if e4 < 8 {
		goto fW
	}
	t6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t6 + 1
	NP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(t6+NP))) = uint8(hM)
	NQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint16(NQ)
	NR = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	t7 = NR - 8
fX:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t7
fW:
	goto x
fR:
	tT = *(*int32)(unsafe.Add(a, uint32(b)+20))
	tU = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = tT + tU
	NF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(tT+NF))) = uint8(hK)
	tV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = tV + tU
	NG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	NH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))))
	*(*uint8)(unsafe.Add(a, uint32(tV+NG))) = uint8(NH)
	tW = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	tX = int32(base.Ui32(int32(2)) >> (uint(16-tW) % 32))
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint16(tX)
	hL = tX
	e3 = tW - 13
	goto fS
fT:
	tY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	tZ = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = tY + tZ
	NI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(tY+NI))) = uint8(hL)
	t0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t0 + tZ
	NJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	NK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))))
	*(*uint8)(unsafe.Add(a, uint32(t0+NJ))) = uint8(NK)
	t1 = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint16(t1)
	NL = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	hM = t1
	e4 = NL - 9
	goto fU
fV:
	t2 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	t3 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t2 + t3
	NM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(t2+NM))) = uint8(hM)
	t4 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t4 + t3
	NN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	NO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))))
	*(*uint8)(unsafe.Add(a, uint32(t4+NN))) = uint8(NO)
	t5 = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint16(t5)
	t7 = t5
	goto fX
fI:
	NS = int32(*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))))
	t8 = int32(int64(NS) | int64(e5<<(uint(e6)%32)))
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint16(t8)
	t9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ua = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t9 + ua
	NT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(t9+NT))) = uint8(t8)
	ub = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ub + ua
	NU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	NV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))))
	*(*uint8)(unsafe.Add(a, uint32(ub+NU))) = uint8(NV)
	uc = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	ud = int32(base.Ui32(int32(0)) >> (uint(16-uc) % 32))
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = uint16(ud)
	hN = ud
	hO = uc - 13
	goto fJ
fK:
	uf = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ug = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = uf + ug
	NX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(uf+NX))) = uint8(hN)
	uh = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = uh + ug
	NY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	NZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))))
	*(*uint8)(unsafe.Add(a, uint32(uh+NY))) = uint8(NZ)
	goto aN
fL:
	base.MemoryFill(m, un, int32(0), hQ)
	goto fM
fN:
	aU = uo
	goto fO
fP:
	Ob = *(*int32)(unsafe.Add(a, uint32(S)+12))
	Oc = *(*int32)(unsafe.Add(a, uint32(bn)+16))
	base.MemoryCopy(m, Ob, Oc, aU)
	goto fQ
a5:
	if e8 != 4 {
		goto fY
	}
	us = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if us <= 0 {
		am = 1
		goto a
	}
	hS = *(*int32)(unsafe.Add(a, uint32(s)+48))
	if us == 2 {
		goto fZ
	}
	uB = *(*int32)(unsafe.Add(a, uint32(f)+20))
	hT = 1
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = uB + hT
	Oz = *(*int32)(unsafe.Add(a, uint32(f)+8))
	OA = int32(uint32(hS) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(Oz+uB))) = uint8(OA)
	uC = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = uC + hT
	OB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	OC = int32(uint32(hS) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(OB+uC))) = uint8(OC)
	uD = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = uD + hT
	OD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	uE = *(*int32)(unsafe.Add(a, uint32(s)+48))
	OE = int32(uint32(uE) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(uD+OD))) = uint8(OE)
	uF = uE
f0:
	uG = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = uG + 1
	OF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*uint8)(unsafe.Add(a, uint32(OF+uG))) = uint8(uF)
	bo = *(*int32)(unsafe.Add(a, uint32(s)+28))
	m.StepsLeft = d - 1
	Fn1245(m, bo)
	a = m.M
	d = m.StepsLeft
	uH = *(*int32)(unsafe.Add(a, uint32(bo)+20))
	uI = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if uint32(uH) < uint32(uI) {
		goto f1
	}
	aV = uI
f2:
	if aV == 0 {
		goto aP
	}
	if aV != 0 {
		goto f3
	}
f4:
	OI = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = OI + aV
	OJ = *(*int32)(unsafe.Add(a, uint32(bo)+16))
	*(*int32)(unsafe.Add(a, uint32(bo)+16)) = OJ + aV
	OK = *(*int32)(unsafe.Add(a, uint32(s)+20))
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = OK + aV
	OL = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = OL - aV
	uJ = *(*int32)(unsafe.Add(a, uint32(bo)+20))
	*(*int32)(unsafe.Add(a, uint32(bo)+20)) = uJ - aV
	if uJ != aV {
		goto aP
	}
	OM = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	*(*int32)(unsafe.Add(a, uint32(bo)+16)) = OM
aP:
	uK = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if 0 < uK {
		goto f5
	}
f6:
	ON = *(*int32)(unsafe.Add(a, uint32(f)+20))
	uL = base.B2i32(ON == 0)
	goto a6
fY:
	m.StepsLeft = d
	return 0
fZ:
	ut = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cw = 1
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ut + cw
	Oj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*uint8)(unsafe.Add(a, uint32(Oj+ut))) = uint8(hS)
	uu = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = uu + cw
	Ok = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Ol = *(*int32)(unsafe.Add(a, uint32(s)+48))
	uv = 8
	Om = int32(uint32(Ol) >> (uint(uv) % 32))
	*(*uint8)(unsafe.Add(a, uint32(uu+Ok))) = uint8(Om)
	uw = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = uw + cw
	On = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Oo = int32(*(*uint16)(unsafe.Add(a, uint32(s)+50)))
	*(*uint8)(unsafe.Add(a, uint32(uw+On))) = uint8(Oo)
	ux = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ux + cw
	Op = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Oq = int32(*(*uint8)(unsafe.Add(a, uint32(s)+51)))
	*(*uint8)(unsafe.Add(a, uint32(ux+Op))) = uint8(Oq)
	uy = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = uy + cw
	Or = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Os = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*uint8)(unsafe.Add(a, uint32(uy+Or))) = uint8(Os)
	uz = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = uz + cw
	Ot = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Ou = *(*int32)(unsafe.Add(a, uint32(s)+8))
	Ov = int32(uint32(Ou) >> (uint(uv) % 32))
	*(*uint8)(unsafe.Add(a, uint32(uz+Ot))) = uint8(Ov)
	uA = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = uA + cw
	Ow = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Ox = int32(*(*uint16)(unsafe.Add(a, uint32(s)+10)))
	*(*uint8)(unsafe.Add(a, uint32(uA+Ow))) = uint8(Ox)
	Oy = int32(*(*uint8)(unsafe.Add(a, uint32(s)+11)))
	uF = Oy
	goto f0
f1:
	aV = uH
	goto f2
f3:
	OG = *(*int32)(unsafe.Add(a, uint32(s)+12))
	OH = *(*int32)(unsafe.Add(a, uint32(bo)+16))
	base.MemoryCopy(m, OG, OH, aV)
	goto f4
f5:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0 - uK
	goto f6
a7:
	m.StepsLeft = d
	return am
}
func Fn2478(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	nD = Fn1677(m, dr, 24)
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
	nJ = Fn2470(m, O, N)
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
	nY = Fn1851(m, I, 75, hU, cr, hU)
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
	n8 = Fn1851(m, I, 15, fX, fX, fX)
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
	dO = 16905363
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
	oI = Fn1733(m, dQ, dO, cw)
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
	oO = Fn2282(m, f6, 192, dR, f7, 0, f5, -7)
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
	o8 = Fn1851(m, I, 10, ax, cy, 0)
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
	ph = Fn1851(m, I, 116, an, cA, 0)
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
	ga = 18706056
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
	Fn1656(m, ac, af)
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
	py = *(*int32)(unsafe.Add(a, _consts[22]))
	dW = base.B2i32(py == 0)
	goto a1
a2:
	if dW != 0 {
		iU = dW
		gd = ac
		goto a8
	}
	pA = *(*int32)(unsafe.Add(a, _consts[23]))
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
	pF = 18705640
	pG = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = pG - gc
	pH = 18705676
	pI = *(*int32)(unsafe.Add(a, _consts[25]))
	iS = pI - 1
	*(*int32)(unsafe.Add(a, _consts[25])) = iS
	iT = iS
	goto a7
a9:
	pK = *(*int32)(unsafe.Add(a, _consts[26]))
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
	Fn1656(m, ap, B)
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
	p0 = *(*int32)(unsafe.Add(a, _consts[22]))
	d2 = base.B2i32(p0 == 0)
	goto bn
bo:
	if d2 != 0 {
		i0 = d2
		gh = ap
		goto bu
	}
	p2 = *(*int32)(unsafe.Add(a, _consts[23]))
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
	p7 = 18705640
	p8 = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = p8 - gg
	p9 = 18705676
	qa = *(*int32)(unsafe.Add(a, _consts[25]))
	iY = qa - 1
	*(*int32)(unsafe.Add(a, _consts[25])) = iY
	iZ = iY
	goto bt
bv:
	qc = *(*int32)(unsafe.Add(a, _consts[26]))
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
	Fn1855(m, cE, -16, B)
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
	Fn1841(m, aq, cH, B, -16)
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
	qG = Fn1851(m, aq, jq, gl, gl, gl)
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
	qV = Fn1851(m, D, 119, A, ar, 0)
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
	q2 = Fn2381(m, ek, ar, jF)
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
	gq = 16986816
gZ:
	*(*int32)(unsafe.Add(a, uint32(R))) = gq
	gr = gq
	U = q8
	goto ci
gY:
	gq = 17012021
	goto gZ
cj:
	em = 0
	rb = m.G1
	if rb == 2 {
		goto g0
	}
	bn = G
	gs = 1
	en = 16905344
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
	rA = Fn1733(m, ep, en, cM)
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
	rG = Fn2282(m, gx, 192, eq, gy, 0, gw, -7)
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
	rX = Fn2470(m, G, z)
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
	se = Fn1875(m, G, br)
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
	si = Fn1875(m, G, bt)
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
	sm = base.B2i32(kc == 1155)
	if kc == 1155 {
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
	sv = Fn1851(m, D, 78, 10000, b3, 0)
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
	Fn1656(m, bv, c)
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
	sM = *(*int32)(unsafe.Add(a, _consts[22]))
	eB = base.B2i32(sM == kB)
	cZ = kB
	goto c4
c5:
	if eB != 0 {
		kE = eB
		eD = bv
		goto db
	}
	sO = *(*int32)(unsafe.Add(a, _consts[23]))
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
	sT = 18705640
	sU = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = sU - gM
	sV = 18705676
	sW = *(*int32)(unsafe.Add(a, _consts[25]))
	kC = sW - 1
	*(*int32)(unsafe.Add(a, _consts[25])) = kC
	kD = kC
	goto da
dc:
	sY = *(*int32)(unsafe.Add(a, _consts[26]))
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
	Fn1841(m, D, b4, c, -9)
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
	tf = Fn2322(m, eF, C, 0)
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
	tl = Fn2233(m, G, bw, eI)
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
	Fn2113(m, c2, bw, kS)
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
	Fn1656(m, ad, ag)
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
	tF = *(*int32)(unsafe.Add(a, _consts[22]))
	eN = base.B2i32(tF == 0)
	goto dS
dT:
	if eN != 0 {
		k1 = eN
		gR = ad
		goto dZ
	}
	tH = *(*int32)(unsafe.Add(a, _consts[23]))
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
	tM = 18705640
	tN = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = tN - gQ
	tO = 18705676
	tP = *(*int32)(unsafe.Add(a, _consts[25]))
	kZ = tP - 1
	*(*int32)(unsafe.Add(a, _consts[25])) = kZ
	k0 = kZ
	goto dY
d0:
	tR = *(*int32)(unsafe.Add(a, _consts[26]))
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
	*(*int32)(unsafe.Add(a, _consts[27])) = b6
	if b6 != 0 {
		eR = gS
		eS = b6
		eT = ag
		goto s
	}
	k4 = gS
	k5 = ag
	gT = 18706056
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
	Fn1656(m, ca, H)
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
	ua = *(*int32)(unsafe.Add(a, _consts[22]))
	eV = base.B2i32(ua == 0)
	goto ed
ee:
	if eV != 0 {
		la = eV
		gV = ca
		goto ek
	}
	uc = *(*int32)(unsafe.Add(a, _consts[23]))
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
	uh = 18705640
	ui = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = ui - gU
	uj = 18705676
	uk = *(*int32)(unsafe.Add(a, _consts[25]))
	k8 = uk - 1
	*(*int32)(unsafe.Add(a, _consts[25])) = k8
	k9 = k8
	goto ej
el:
	um = *(*int32)(unsafe.Add(a, _consts[26]))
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
	e0 = Fn2385(m, eY)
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
	uv = Fn1875(m, L, e1)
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
	*(*int32)(unsafe.Add(a, uint32(R)+44)) = 1152
	*(*int32)(unsafe.Add(a, uint32(R)+40)) = 1153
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
	uH = Fn1837(m, e7, a0)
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
	Fn1855(m, cb, cc, cd)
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
	Fn1855(m, fc, fd, fb)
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
	Fn2284(m, L, a0, ah)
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
	u9 = Fn1851(m, K, 98, ah, lN, ai)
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
	Fn1841(m, K, fj, fi, lU)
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
	vN = Fn1851(m, a4, fk, fl, fm, fn)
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
	Fn1656(m, bF, Q)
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
	wu = *(*int32)(unsafe.Add(a, _consts[22]))
	fA = base.B2i32(wu == 0)
	goto fC
fD:
	if fA != 0 {
		mz = fA
		fC = bF
		goto fJ
	}
	ww = *(*int32)(unsafe.Add(a, _consts[23]))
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
	wB = 18705640
	wC = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = wC - hr
	wD = 18705676
	wE = *(*int32)(unsafe.Add(a, _consts[25]))
	mx = wE - 1
	*(*int32)(unsafe.Add(a, _consts[25])) = mx
	my = mx
	goto fI
fK:
	wG = *(*int32)(unsafe.Add(a, _consts[26]))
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
	Fn1841(m, P, bG, Q, -9)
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
	wX = Fn1851(m, P, 138, A, mJ, mJ)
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
	mQ = 18706056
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
	xa = Fn1851(m, P, 68, fF, fG, mT)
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
func Fn2531(m *base.Module, l0 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var R, lN, lO, lP, lQ, lR, S, lS, lT, lU, lV, lW, lX, lY, lZ, l1 int32
	var l2, l3, l4, l5, l6, l7, l8, l9, ma, mb, mc, md, aj, fz, fA, ei int32
	var cj, ej, fB, ek, el, ak, em, fC, en, eo, ep, aT, eq, al, ag, dk int32
	var er, me, mf, mg, mh, mi, mj, mk, e, ml, mm, mn, fD, mo, dl, b int32
	var c, C, mp, fE, mq, ap, mr, fF, fG, es, ms, fH, fI, fJ, fK, fL int32
	var mt, fM, fN, et, mu, dm, fO, fP, fQ, mv, fR, eu, fS, fT, fU, fV int32
	var fW, fX, mw, fY, fZ, f0, mx, f1, ev, ew, f2, f3, ck, cl, my, f4 int32
	var mz, dn, cm, bk, D, X, B, E, F, H, I, K, mA, f5, mB, f6 int32
	var f7, mC, mD, ex, mE, do, mF, f8, bl, f9, ga, gb, gc, ey, mG, mH int32
	var dp, J, mI, gd, mJ, mK, ge, cn, gf, gg, gh, mL, mM, gi, mN, co int32
	var bm, bn, mO, gj, mP, gk, mQ, mR, ez, mS, gl, mT, gm, mU, cp, gn int32
	var gp, gq, eA, ay, mV, eB, gr, mW, mX, gs, mY, dq, cq, bo, mZ, gt int32
	var m0, m1, m2, eC, m3, dr, m4, gu, bp, gv, gw, gx, ds, m5, gy, m6 int32
	var cr, O, m7, gz, m8, m9, na, eD, nb, gA, nc, gB, bq, gC, gD, gE int32
	var gF, gG, nd, ne, gH, nf, dt, cs, am, ng, gI, nh, ni, nj, eE, nk int32
	var du, nl, gJ, br, gK, gL, gM, gN, nm, gO, dv, ct, nn, gP, no, dw int32
	var cu, np, gQ, nq, nr, ns, eF, nt, dx, nu, gR, bs, eG, gS, nv, eH int32
	var gT, aU, aL, dy, cv, nw, nx, ny, dz, aM, nz, gU, nA, nB, aV, nC int32
	var dA, nD, nE, gV, gW, gX, bt, gY, cw, cx, eI, nF, nG, dB, nH, nI int32
	var nJ, dC, nK, nL, nM, dD, nN, nO, gZ, g0, dE, g1, g2, g3, g4, g5 int32
	var g6, eJ, eK, eL, eM, eN, nP, nQ, g7, eO, cy, at, aG, au, L, av int32
	var nR, dF, nS, g8, nT, cz, dG, nU, g9, nV, nW, nX, eP, nY, dH, nZ int32
	var ha, bu, hb, hc, hd, eQ, cA, ah, n0, n1, cB, he, n2, n3, n4, hf int32
	var n5, dI, cC, n6, hg, n7, n8, n9, eR, oa, dJ, ob, hh, bv, hi, hj int32
	var hk, hl, oc, hm, od, dK, bw, oe, hn, of, eS, aw, og, oh, ho, oi int32
	var hp, oj, cD, aW, ok, hq, ol, om, on, oo, op, dL, oq, or, dM, os int32
	var ot, ou, eT, ov, ow, hr, ox, oy, hs, ht, hu, hv, dN, oz, oA, cE int32
	var oB, oC, oD, hw, hx, oE, oF, oG, hy, hz, hA, oH, hB, hC, aX, aY int32
	var oI, eU, oJ, bx, cF, cG, oK, hD, oL, oM, oN, eV, oO, by, oP, hE int32
	var oQ, bz, hF, hG, dO, oR, hH, oS, dP, cH, oT, hI, oU, hJ, oV, oW int32
	var eW, oX, dQ, oY, hK, cI, hL, hM, hN, dR, cJ, cK, oZ, o0, hO, o1 int32
	var hP, hQ, eX, hR, hS, hT, hU, cL, bA, az, bB, aA, aB, aC, aD, o2 int32
	var o3, dS, o4, o5, o6, hV, eY, hW, o7, cM, cN, bC, cO, o8, hX, o9 int32
	var pa, pb, pc, pd, pe, hY, hZ, h0, h1, aZ, h2, pf, pg, cP, ph, h3 int32
	var pi, pj, pk, eZ, pl, h4, pm, h5, h6, bD, h7, h8, h9, ia, ib, e0 int32
	var ic, pn, dT, po, pp, id, ie, ig, ih, e1, cQ, pq, e2, cR, pr, bE int32
	var ps, cS, pt, e3, pu, bF, pv, pw, ii, ij, ik, bG, bH, dU, dV, dW int32
	var dX, px, il, py, pz, im, in, io, ip, iq, ir, is, it, Q, iu, iv int32
	var iw, ix, T, U, iy, V, iz, pA, iA, N, A, iB, iC, iD, e4, e5 int32
	var Z, e6, e7, e8, Y, aq, ab, pB, iE, iF, e9, bI, cT, pC, pD, iG int32
	var iH, pE, iI, pF, iJ, iK, pG, iL, pH, iM, pI, cU, G, ad, bJ, ar int32
	var bK, ac, pJ, iN, pK, iO, pL, pM, fa, pN, iP, pO, iQ, pP, cV, iR int32
	var iS, iT, iU, fb, pQ, pR, dY, pS, pT, pU, iV, pV, cW, a0, aH, aI int32
	var pW, iW, pX, pY, pZ, dZ, p0, p1, p2, iX, p3, iY, p4, bL, d0, d1 int32
	var p5, p6, p7, iZ, i0, d2, d3, p8, i1, p9, cX, bM, qa, i2, qb, i3 int32
	var qc, qd, fc, qe, i4, qf, i5, qg, cY, i6, i7, i8, d4, d5, d6, as int32
	var qh, qi, i9, qj, cZ, bN, c0, qk, ja, ql, qm, qn, fd, qo, jb, qp int32
	var jc, qq, bO, jd, je, jf, jg, qr, qs, jh, qt, c1, bP, bQ, qu, ji int32
	var qv, qw, qx, fe, qy, jj, qz, jk, qA, bR, jl, jm, jn, jo, qB, jp int32
	var qC, c2, bS, qD, jq, qE, qF, qG, ff, qH, jr, qI, js, qJ, bT, jt int32
	var ju, jv, jw, jx, qK, qL, qM, jy, qN, c3, bU, aJ, aK, qO, jz, qP int32
	var qQ, qR, fg, qS, jA, qT, jB, qU, bV, jC, jD, jE, jF, qV, fh, jG int32
	var jH, qW, c4, bW, aN, bX, qX, jI, qY, qZ, q0, q1, q2, jJ, jK, jL int32
	var q3, q4, d7, jM, jN, aO, bY, fi, d8, fj, fk, fl, ax, q5, q6, q7 int32
	var q8, jO, jP, jQ, q9, jR, ra, jS, jT, rb, jU, rc, d9, P, a1, ae int32
	var ai, aa, af, rd, re, jV, rf, c5, a2, bZ, rg, jW, rh, jX, ri, rj int32
	var fm, rk, jY, rl, jZ, rm, c6, j0, j1, j2, j3, rn, ro, rp, j4, rq int32
	var c7, b0, b1, b2, rr, j5, rs, rt, ru, fn, rv, j6, rw, j7, rx, b3 int32
	var j8, j9, ea, eb, aP, an, ry, ka, rz, c8, b4, rA, kb, rB, rC, rD int32
	var fo, rE, kc, rF, kd, rG, b5, ke, kf, kg, kh, ki, rH, rI, ec, a3 int32
	var rJ, kj, kk, rK, c9, b6, a4, rL, kl, rM, rN, rO, fp, rP, km, rQ int32
	var kn, rR, b7, ko, kp, kq, kr, rS, ks, rT, kt, ku, rU, kv, rV, kw int32
	var rW, da, ao, b8, a5, aQ, rX, kx, rY, rZ, r0, fq, r1, ky, r2, kz int32
	var r3, b9, kA, kB, kC, kD, r4, kE, kF, r5, db, ca, a6, r6, kG, r7 int32
	var r8, r9, fr, sa, kH, sb, kI, sc, aR, fs, kJ, kK, kL, ft, sd, se int32
	var cb, sf, sg, kM, kN, kO, dc, dd, cc, aE, aF, cd, sh, kP, si, de int32
	var ce, sj, kQ, sk, sl, sm, fu, sn, kR, so, kS, sp, cf, kT, kU, kV int32
	var kW, sq, sr, ss, kX, st, df, cg, dg, aS, su, kY, sv, sw, sx, fv int32
	var sy, kZ, sz, k0, sA, ch, k1, k2, k3, k4, sB, fw, k5, k6, sC, dh int32
	var ci, a7, di, sD, k7, sE, sF, sG, sH, sI, k8, k9, la, sJ, sK, ed int32
	var lb, lc, ld, le, ee, fx, lf, lg, lh, li, lj, lk, ll, lm, ln, sL int32
	var sM, lo, lp, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, sN int32
	var fy, lq, lr, ls, lt, lu, lv, lw, lx, ly, lz, lA, lB, lC, lD, lE int32
	var lF, lG, lH, lI, sO, sP, sQ, sR, lJ, sS, ef, eg, eh, lK, lL, sT int32
	var sU, sV, sW, sX, sY, dj, lM, f, g, h, i, j, k, l, n, o int32
	var p, q, r, s, t, u, v, w, x, y, z, sZ, s0, s1, s2, s3 int32
	var s4, W, s5, s6, s7 int32
	_, _, _ = ow, ox, sU
	R = 0
	lN = m.G1
	if lN == 2 {
		goto q
	}
	aj = l0
	fz = R
	fA = R
	ei = R
	cj = R
	ej = R
	fB = R
	ek = R
	el = R
	ak = R
	em = R
	fC = R
	en = R
	eo = R
	ep = R
	aT = R
	eq = R
	al = R
	ag = R
	dk = R
	er = R
r:
	me = m.G1
	if me == 2 {
		goto s
	}
	e = R
t:
	ml = m.G1
	if ml == 0 {
		goto u
	}
	dl = fz
	b = fA
	c = fB
	C = fC
v:
	mp = m.G1
	if mp == 0 {
		goto w
	}
	dn = dl
	cm = ei
	bk = ej
	D = ek
	X = el
	B = em
	E = en
	F = eo
	H = ep
	I = eq
	K = er
x:
	mA = m.G1
	if cm != 0 {
		goto y
	}
	f5 = 1
z:
	if f5 != 0 {
		goto A
	}
	do = dn
B:
	mF = m.G1
	if mF == 0 {
		goto C
	}
	ga = do
	gb = cm
D:
	gc = ga
	ey = gb
E:
	mG = m.G1
	if mG == 0 {
		goto F
	}
	dp = gc
	J = dk
G:
	mI = m.G1
	if base.B2i32(mI == 0)|base.B2i32(e == 1) != 0 {
		goto H
	}
I:
	mK = m.G1
	if mK != 0 {
		goto J
	}
	ge = C
K:
	cn = ge
	gf = ey
	gg = cj
	gh = bk
L:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	mL = m.G1
	if mL == 0 {
		goto M
	}
	co = gf
	bm = gg
	bn = gh
N:
	mO = m.G1
	if co != 0 {
		goto O
	}
	gj = 1
P:
	if gj != 0 {
		goto Q
	}
	gl = co
R:
	mT = m.G1
	if mT == 0 {
		goto S
	}
	gp = gl
	gq = bm
T:
	eA = gp
	ay = gq
U:
	mV = m.G1
	if mV == 0 {
		goto V
	}
	gr = cn
W:
	mW = m.G1
	if mW == 0 {
		goto X
	}
	dq = gr
	cq = eA
	bo = bn
Y:
	mZ = m.G1
	if cq != 0 {
		goto Z
	}
	gt = 1
aa:
	if gt != 0 {
		goto ab
	}
	dr = dq
ac:
	m4 = m.G1
	if m4 == 0 {
		goto ad
	}
	gv = dr
	gw = cq
ae:
	gx = gv
	ds = gw
af:
	m5 = m.G1
	if m5 == 0 {
		goto ag
	}
	cr = gx
	O = aT
ah:
	m7 = m.G1
	if cr != 0 {
		goto ai
	}
	gz = 1
aj:
	if gz != 0 {
		goto ak
	}
	gA = cr
al:
	nc = m.G1
	if nc == 0 {
		goto am
	}
	gD = gA
	gE = ds
an:
	gF = gD
	gG = gE
ao:
	nd = m.G1
	if nd == 0 {
		goto ap
	}
	dt = gF
	cs = gG
	am = bo
aq:
	ng = m.G1
	if cs != 0 {
		goto ar
	}
	gI = 1
as:
	if gI != 0 {
		goto at
	}
	du = dt
au:
	nl = m.G1
	if nl == 0 {
		goto av
	}
	gK = du
	gL = cs
aw:
	gM = gK
	gN = gL
ax:
	nm = m.G1
	if nm == 0 {
		goto ay
	}
	dv = gM
	ct = gN
az:
	nn = m.G1
	if nn == 0 {
		goto aA
	}
	dw = dv
	cu = ct
aB:
	np = m.G1
	if cu != 0 {
		goto aC
	}
	gQ = 1
aD:
	if gQ != 0 {
		goto aE
	}
	dx = dw
aF:
	nu = m.G1
	if nu == 0 {
		goto aG
	}
	eG = dx
	gS = cu
aH:
	nv = m.G1
	if nv == 0 {
		goto aI
	}
	aU = gS
	aL = ay
	dy = ak
	cv = al
aJ:
	nw = m.G1
	if nw == 0 {
		goto aK
	}
	dz = eG
	aM = ag
aL:
	nz = m.G1
	if base.B2i32(nz == 0)|base.B2i32(e == 7) != 0 {
		goto aM
	}
	aV = dy
aN:
	nC = m.G1
	if nC != 0 {
		goto aO
	}
	dA = base.B2i32(aM <= 0)
aP:
	nD = m.G1
	if nD == 0 {
		goto aQ
	}
	gV = dA
	gW = aL
	gX = am
aR:
	bt = gV
	gY = aU
	cw = gW
	cx = gX
	eI = X
aS:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	nF = m.G1
	if nF == 0 {
		goto aT
	}
	dB = gY
aU:
	nH = m.G1
	if base.B2i32(nH == 0)|base.B2i32(e == 8) != 0 {
		goto aV
	}
	dC = eI
aW:
	nK = m.G1
	if nK == 0 {
		goto aX
	}
	g2 = bt
	g3 = dB
	g4 = cw
	g5 = cx
	g6 = dC
aY:
	eJ = g2
	eK = g3
	eL = g4
	eM = g5
	eN = g6
k:
	nP = m.G1
	if nP == 0 {
		goto aZ
	}
	g7 = eJ
a0:
	eO = g7
	cy = eK
	at = eL
	aG = eM
	au = eN
	L = aV
	av = aM
a1:
	nR = m.G1
	if nR != 0 {
		goto a2
	}
	dF = base.B2i32(eO&255 != 95)
a3:
	nS = m.G1
	if nS == 0 {
		goto a4
	}
	cz = dF
	dG = cv
a5:
	nU = m.G1
	if cz != 0 {
		goto a6
	}
	g9 = 1
a7:
	if g9 != 0 {
		goto a8
	}
	dH = dG
a9:
	nZ = m.G1
	if nZ == 0 {
		goto ba
	}
	hc = cz
	hd = cy
bb:
	eQ = hc
	cA = hd
	ah = dH
l:
	n0 = m.G1
	n1 = m.G1
	if n1 != 0 {
		goto bc
	}
	cB = base.B2i32(L == 0)
bd:
	if cB != 0 {
		goto be
	}
	he = 1
bf:
	if he != 0 {
		goto bg
	}
	hF = cB
	hG = cA
	dO = aG
bh:
	oR = m.G1
	if oR == 0 {
		goto bi
	}
	dP = hF
	cH = hG
bj:
	oT = m.G1
	if cH != 0 {
		goto bk
	}
	hI = 1
bl:
	if hI != 0 {
		goto bm
	}
	dQ = dP
bn:
	oY = m.G1
	if oY == 0 {
		goto bo
	}
	hM = dQ
	hN = cH
bp:
	dR = hM
	cJ = hN
	cK = dO
h:
	oZ = m.G1
	if oZ == 0 {
		goto bq
	}
	hS = dR
	hT = cJ
	hU = cK
br:
	cL = hS
	bA = hT
	az = at
	bB = hU
	aA = au
	aB = L
	aC = ah
	aD = av
e:
	o2 = m.G1
	if o2 == 0 {
		goto bs
	}
	dS = cL
bt:
	o4 = m.G1
	if base.B2i32(o4 == 0)|base.B2i32(e == 17) != 0 {
		goto bu
	}
bv:
	o6 = m.G1
	if o6 == 0 {
		goto bw
	}
	cM = dS
	cN = bA
	bC = bB
	cO = C
bx:
	o8 = m.G1
	if cO != 0 {
		goto by
	}
	hX = 1
bz:
	if hX != 0 {
		goto bA
	}
bB:
	pd = m.G1
	if pd == 0 {
		goto bC
	}
	h0 = cM
	h1 = cO
bD:
	aZ = h0
	h2 = h1
bE:
	pf = m.G1
	if pf == 0 {
		goto bF
	}
	cP = h2
bG:
	ph = m.G1
	if cP != 0 {
		goto bH
	}
	h3 = 1
bI:
	if h3 != 0 {
		goto bJ
	}
	h4 = cP
bK:
	pm = m.G1
	if pm == 0 {
		goto bL
	}
	h8 = aZ
	h9 = cN
	ia = h4
bM:
	ib = h8
	e0 = h9
	ic = ia
bN:
	pn = m.G1
	if pn == 0 {
		goto bO
	}
	dU = ib
	dV = e0
	dW = bC
	dX = ic
bP:
	px = m.G1
	if base.B2i32(px == 0)|base.B2i32(e == 20) != 0 {
		goto bQ
	}
bR:
	pz = m.G1
	if pz == 0 {
		lr = dU
		ls = dV
		lt = az
		lu = dW
		lv = D
		lw = aA
		lx = aB
		ly = B
		lz = dX
		lA = E
		lB = F
		lC = H
		lD = O
		lE = I
		lF = aC
		lG = aD
		lH = J
		lI = K
		goto bS
	}
	im = dU
	in = dV
	io = az
	ip = dW
	iq = D
	ir = aA
	is = aB
	it = B
	Q = dX
	iu = E
	iv = F
	iw = H
	ix = O
	T = I
	U = aC
	iy = aD
	V = J
	iz = K
bT:
	pA = m.G1
	if pA == 0 {
		goto bU
	}
	iA = im
	N = ix
bV:
	A = iA
	iB = in
	iC = io
	iD = ip
	e4 = iq
	e5 = ir
	Z = is
	e6 = it
	e7 = iu
	e8 = iv
	Y = iw
	aq = iy
	ab = iz
bW:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	pB = m.G1
	if pB == 0 {
		goto bX
	}
	e9 = iB
	bI = iC
	cT = iD
bY:
	pC = m.G1
	if pC == 0 {
		goto bZ
	}
	cU = e9
	G = cT
	ad = e4
	bJ = e5
	ar = e6
	bK = e7
	ac = e8
b0:
	pJ = m.G1
	if cU != 0 {
		goto b1
	}
	iN = 1
b2:
	if iN != 0 {
		goto b3
	}
	iP = cU
b4:
	pO = m.G1
	if pO == 0 {
		goto b5
	}
	iS = iP
	iT = bK
b6:
	iU = iS
	fb = iT
b7:
	pQ = m.G1
	if pQ == 0 {
		goto b8
	}
	dY = iU
b9:
	pS = m.G1
	if pS == 0 {
		goto ca
	}
	cW = dY
	a0 = bI
	aH = bJ
	aI = fb
cb:
	pW = m.G1
	if cW != 0 {
		goto cc
	}
	iW = 1
cd:
	if iW != 0 {
		goto ce
	}
	iX = cW
cf:
	p3 = m.G1
	if p3 == 0 {
		goto cg
	}
	d0 = iX
	d1 = a0
ch:
	p5 = m.G1
	if base.B2i32(p5 == 0)|base.B2i32(e == 24) != 0 {
		goto ci
	}
cj:
	p7 = m.G1
	if p7 == 0 {
		d4 = d0
		d5 = d1
		d6 = aH
		as = aI
		goto i
	}
	iZ = d0
	i0 = d1
	d2 = aH
	d3 = aI
ck:
	p8 = m.G1
	if p8 == 0 {
		goto cl
	}
	cX = iZ
	bM = i0
cm:
	qa = m.G1
	if cX != 0 {
		goto cn
	}
	i2 = 1
co:
	if i2 != 0 {
		goto cp
	}
	i4 = cX
cq:
	qf = m.G1
	if qf == 0 {
		goto cr
	}
	i7 = i4
	i8 = bM
cs:
	d4 = i7
	d5 = i8
	d6 = d2
	as = d3
i:
	qh = m.G1
	if qh == 0 {
		goto ct
	}
	cZ = d4
	bN = d5
	c0 = d6
cu:
	qk = m.G1
	if cZ != 0 {
		goto cv
	}
	ja = 1
cw:
	if ja != 0 {
		goto cx
	}
	jb = cZ
cy:
	qp = m.G1
	if qp == 0 {
		goto cz
	}
	jd = jb
	je = bN
cA:
	jf = jd
	jg = je
cB:
	qr = m.G1
	if qr == 0 {
		goto cC
	}
	c1 = jf
	bP = jg
	bQ = c0
cD:
	qu = m.G1
	if c1 != 0 {
		goto cE
	}
	ji = 1
cF:
	if ji != 0 {
		goto cG
	}
	jj = c1
cH:
	qz = m.G1
	if qz == 0 {
		goto cI
	}
	jl = jj
	jm = bP
cJ:
	jn = jl
	jo = jm
cK:
	qB = m.G1
	if qB == 0 {
		goto cL
	}
	c2 = jn
	bS = jo
cM:
	qD = m.G1
	if c2 != 0 {
		goto cN
	}
	jq = 1
cO:
	if jq != 0 {
		goto cP
	}
	jr = c2
cQ:
	qI = m.G1
	if qI == 0 {
		goto cR
	}
	ju = jr
	jv = bS
cS:
	jw = ju
	jx = jv
cT:
	qK = m.G1
	if qK == 0 {
		goto cU
	}
	c3 = jw
	bU = jx
	aJ = bQ
	aK = ar
cV:
	qO = m.G1
	if c3 != 0 {
		goto cW
	}
	jz = 1
cX:
	if jz != 0 {
		goto cY
	}
	jA = c3
cZ:
	qT = m.G1
	if qT == 0 {
		goto c0
	}
	jC = jA
	jD = bU
c1:
	jE = jC
	jF = jD
c2:
	qV = m.G1
	if qV == 0 {
		goto c3
	}
	c4 = jE
	bW = jF
	aN = ad
	bX = aq
c4:
	qX = m.G1
	if c4 != 0 {
		goto c5
	}
	jI = 1
c6:
	if jI != 0 {
		goto c7
	}
c8:
	q1 = m.G1
	if q1 == 0 {
		goto c9
	}
	jK = c4
da:
	jL = jK
db:
	q3 = m.G1
	if q3 == 0 {
		goto dc
	}
	jN = jL
	aO = bW
	bY = G
	fi = aN
	d8 = aJ
	fj = aK
	fk = as
	fl = ac
	ax = bX
dd:
	q5 = m.G1
	if q5 == 0 {
		goto de
	}
	d9 = jN
	P = bY
	a1 = fi
	ae = fj
	ai = fk
	aa = fl
	af = ab
df:
	rd = m.G1
	if rd == 0 {
		goto dg
	}
	c5 = d9
	a2 = d8
	bZ = Z
dh:
	rg = m.G1
	if c5 != 0 {
		goto di
	}
	jW = 1
dj:
	if jW != 0 {
		goto dk
	}
	jY = c5
dl:
	rl = m.G1
	if rl == 0 {
		goto dm
	}
	j1 = jY
	j2 = a2
	j3 = bZ
dn:
	rn = m.G1
	if rn == 0 {
		goto do
	}
	c7 = j1
	b0 = j2
	b1 = j3
	b2 = Y
dp:
	rr = m.G1
	if c7 != 0 {
		goto dq
	}
	j5 = 1
dr:
	if j5 != 0 {
		goto ds
	}
	j6 = c7
dt:
	rw = m.G1
	if rw == 0 {
		goto du
	}
	j8 = j6
	j9 = b0
dv:
	ea = j8
	eb = j9
	aP = b1
	an = b2
j:
	ry = m.G1
	if ry == 0 {
		goto dw
	}
	c8 = ea
	b4 = eb
dx:
	rA = m.G1
	if c8 != 0 {
		goto dy
	}
	kb = 1
dz:
	if kb != 0 {
		goto dA
	}
	kc = c8
dB:
	rF = m.G1
	if rF == 0 {
		goto dC
	}
	kf = kc
	kg = b4
dD:
	kh = kf
	ki = kg
dE:
	rH = m.G1
	if rH == 0 {
		goto dF
	}
	ec = kh
	a3 = ki
dG:
	rJ = m.G1
	if rJ == 0 {
		goto dH
	}
	c9 = ec
	b6 = aO
	a4 = a1
dI:
	rL = m.G1
	if c9 != 0 {
		goto dJ
	}
	kl = 1
dK:
	if kl != 0 {
		goto dL
	}
	km = c9
dM:
	rQ = m.G1
	if rQ == 0 {
		goto dN
	}
	kp = km
	kq = b6
	kr = a4
dO:
	rS = m.G1
	if rS == 0 {
		goto dP
	}
	da = kp
	ao = kq
	b8 = kr
	a5 = a3
	aQ = aP
dQ:
	rX = m.G1
	if da != 0 {
		goto dR
	}
	kx = 1
dS:
	if kx != 0 {
		goto dT
	}
	ky = da
dU:
	r2 = m.G1
	if r2 == 0 {
		goto dV
	}
	kA = ky
	kB = b8
dW:
	kC = kA
	kD = kB
dX:
	r4 = m.G1
	if r4 == 0 {
		goto dY
	}
	db = kC
	ca = kD
	a6 = ae
dZ:
	r6 = m.G1
	if db != 0 {
		goto d0
	}
	kG = 1
d1:
	if kG != 0 {
		goto d2
	}
	kH = db
d3:
	sb = m.G1
	if sb == 0 {
		goto d4
	}
	kJ = kH
	kK = ca
d5:
	kL = kJ
	ft = kK
d6:
	sd = m.G1
	if sd == 0 {
		goto d7
	}
	kN = kL
	kO = ft
d8:
	dc = kN
	dd = ao
	cc = kO
	aE = a5
	aF = aQ
	cd = a6
f:
	sh = m.G1
	if sh == 0 {
		goto d9
	}
	de = dc
	ce = dd
ea:
	sj = m.G1
	if de != 0 {
		goto eb
	}
	kQ = 1
ec:
	if kQ != 0 {
		goto ed
	}
	kR = de
ee:
	so = m.G1
	if so == 0 {
		goto ef
	}
	kT = kR
	kU = ce
eg:
	kV = kT
	kW = kU
eh:
	sq = m.G1
	if sq == 0 {
		goto ei
	}
	df = kV
	cg = kW
	dg = cc
	aS = cd
ej:
	su = m.G1
	if df != 0 {
		goto ek
	}
	kY = 1
el:
	if kY != 0 {
		goto em
	}
	kZ = df
en:
	sz = m.G1
	if sz == 0 {
		goto eo
	}
	k1 = kZ
	k2 = cg
ep:
	k3 = k1
	k4 = k2
eq:
	sB = m.G1
	if sB == 0 {
		goto er
	}
	dh = k3
	ci = k4
	a7 = dg
	di = ax
es:
	sD = m.G1
	if dh != 0 {
		goto et
	}
	k7 = 1
eu:
	if k7 != 0 {
		goto ev
	}
ew:
	sH = m.G1
	if sH == 0 {
		goto ex
	}
	k9 = dh
ey:
	la = k9
ez:
	sJ = m.G1
	if sJ == 0 {
		goto eA
	}
	lc = la
	ld = ci
eB:
	le = lc
	ee = ld
	fx = P
	lf = a7
	lg = aE
	lh = aF
	li = aS
	lj = ai
	lk = aa
	ll = an
	lm = di
	ln = af
eC:
	sL = m.G1
	if sL == 0 {
		goto eD
	}
	lp = le
eE:
	a8 = lp
	a9 = ee
	ba = fx
	bb = lf
	bc = lg
	bd = lh
	be = li
	bf = lj
	bg = lk
	bh = ll
	bi = lm
	bj = ln
c:
	sN = m.G1
	if sN == 0 {
		goto eF
	}
	lq = A
eG:
	lr = lq
	ls = a8
	lt = a9
	lu = ba
	lv = bb
	lw = bc
	lx = bd
	ly = be
	lz = Q
	lA = bf
	lB = bg
	lC = bh
	lD = N
	lE = T
	lF = U
	lG = bi
	lH = V
	lI = bj
bS:
	sO = m.G1
	sP = m.G1
	if sP != 0 {
		goto eH
	}
	sQ = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	sR = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	lJ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	sS = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ef = sQ
	eg = lJ
	eh = sR
	lK = base.B2i32(lJ < sS)
eI:
	if lK != 0 {
		goto eJ
	}
	lL = 1
eK:
	if lL != 0 {
		goto eL
	}
eM:
	sX = m.G1
	if sX == 0 {
		goto eN
	}
eO:
	m.StepsLeft = d
	return
q:
	lO = m.G2
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = lQ - 84
	lR = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(lR)))
	lS = *(*int32)(unsafe.Add(a, uint32(S)))
	lT = *(*int32)(unsafe.Add(a, uint32(S)+4))
	lU = *(*int32)(unsafe.Add(a, uint32(S)+8))
	lV = *(*int32)(unsafe.Add(a, uint32(S)+16))
	lW = *(*int32)(unsafe.Add(a, uint32(S)+20))
	lX = *(*int32)(unsafe.Add(a, uint32(S)+24))
	lY = *(*int32)(unsafe.Add(a, uint32(S)+28))
	lZ = *(*int32)(unsafe.Add(a, uint32(S)+32))
	l1 = *(*int32)(unsafe.Add(a, uint32(S)+36))
	l2 = *(*int32)(unsafe.Add(a, uint32(S)+40))
	l3 = *(*int32)(unsafe.Add(a, uint32(S)+44))
	l4 = *(*int32)(unsafe.Add(a, uint32(S)+48))
	l5 = *(*int32)(unsafe.Add(a, uint32(S)+52))
	l6 = *(*int32)(unsafe.Add(a, uint32(S)+56))
	l7 = *(*int32)(unsafe.Add(a, uint32(S)+60))
	l8 = *(*int32)(unsafe.Add(a, uint32(S)+64))
	l9 = *(*int32)(unsafe.Add(a, uint32(S)+68))
	ma = *(*int32)(unsafe.Add(a, uint32(S)+72))
	mb = *(*int32)(unsafe.Add(a, uint32(S)+76))
	mc = *(*int32)(unsafe.Add(a, uint32(S)+80))
	md = *(*int32)(unsafe.Add(a, uint32(S)+12))
	aj = lS
	fz = lT
	fA = lU
	ei = md
	cj = lV
	ej = lW
	fB = lX
	ek = lY
	el = lZ
	ak = l2
	em = l1
	fC = l3
	en = l4
	eo = l5
	ep = l6
	aT = l7
	eq = l8
	al = l9
	ag = ma
	dk = mb
	er = mc
	goto r
a:
	sZ = m.G2
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)))
	*(*int32)(unsafe.Add(a, uint32(s0))) = z
	s1 = m.G2
	s2 = m.G2
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)))
	*(*int32)(unsafe.Add(a, uint32(s1))) = s3 + 4
	s4 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(s4)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aj
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(W)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(W)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(W)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(W)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(W)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(W)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(W)+48)) = q
	*(*int32)(unsafe.Add(a, uint32(W)+52)) = r
	*(*int32)(unsafe.Add(a, uint32(W)+56)) = s
	*(*int32)(unsafe.Add(a, uint32(W)+60)) = t
	*(*int32)(unsafe.Add(a, uint32(W)+64)) = u
	*(*int32)(unsafe.Add(a, uint32(W)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(W)+72)) = w
	*(*int32)(unsafe.Add(a, uint32(W)+76)) = x
	*(*int32)(unsafe.Add(a, uint32(W)+80)) = y
	s5 = m.G2
	s6 = m.G2
	s7 = *(*int32)(unsafe.Add(a, uint32(s6)))
	*(*int32)(unsafe.Add(a, uint32(s5))) = s7 + 84
	m.StepsLeft = d
	return
s:
	mf = m.G2
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mf))) = mh - 4
	mi = m.G2
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	e = mk
	goto t
u:
	mm = *(*int32)(unsafe.Add(a, uint32(aj)))
	mn = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	fD = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	mo = *(*int32)(unsafe.Add(a, uint32(fD)+88))
	dl = base.B2i32(mo == 0)
	b = mn
	c = mm
	C = fD
	goto v
w:
	if dl != 0 {
		im = dl
		in = ei
		io = cj
		ip = ej
		iq = ek
		ir = el
		is = ak
		it = em
		Q = C
		iu = en
		iv = eo
		iw = ep
		ix = aT
		T = eq
		U = al
		iy = ag
		V = dk
		iz = er
		goto bT
	}
	fE = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if fE != 0 {
		goto eP
	}
	ap = 0
eQ:
	mr = *(*int32)(unsafe.Add(a, uint32(C)+60))
	fF = *(*int32)(unsafe.Add(a, uint32(c)+64))
	fG = fF - 2
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = fG
	es = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if es == 0 {
		goto eR
	}
	fI = es - 1
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(fI)
	fJ = fI & 255
	fK = *(*int32)(unsafe.Add(a, uint32(c+fJ<<2)+132))
	if fJ != 0 {
		goto eS
	}
	fL = fK
eT:
	mt = *(*int32)(unsafe.Add(a, uint32(c)+48))
	fM = mt + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = fM
	dm = 0
	fO = fM
	fP = fL
eU:
	if ap == 0 {
		goto eV
	}
	if ap == 1 {
		goto eW
	}
	eu = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if eu < ap {
		goto eX
	}
	fS = eu - ap
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = fT + ap
	ev = fS
	ew = fT
eY:
	if ap <= ev {
		goto eZ
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ap + f3
	ck = ew
	cl = f3 + 1
g:
	my = *(*int32)(unsafe.Add(a, uint32(C)+48))
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	mz = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dn = f4
	cm = base.B2i32(f4 < mz)
	bk = my
	D = ap
	X = fG
	B = fO
	E = fP
	F = mr
	H = ck
	I = cl
	K = fF
	goto x
eP:
	mq = *(*int32)(unsafe.Add(a, uint32(fE)))
	ap = mq
	goto eQ
eS:
	fN = 2
	et = es - fN
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(et)
	mu = *(*int32)(unsafe.Add(a, uint32(c+et&255<<(uint(fN)%32))+132))
	dm = et
	fO = mu
	fP = fK
	goto eU
eR:
	ms = *(*int32)(unsafe.Add(a, uint32(c)+48))
	fH = ms + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = fH
	fL = fH
	goto eT
eV:
	fQ = 0
	ck = fQ
	cl = fQ
	goto g
eX:
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ap + f1
	ev = eu
	ew = f1 + 1
	goto eY
e0:
	fZ = 2
	f0 = dm - fZ
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(f0)
	mx = *(*int32)(unsafe.Add(a, uint32(c+f0&255<<(uint(fZ)%32))+132))
	ck = fW
	cl = mx
	goto g
m:
	mw = *(*int32)(unsafe.Add(a, uint32(c)+48))
	fY = mw + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = fY
	ck = fX
	cl = fY
	goto g
e1:
	fU = dm - 1
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(fU)
	fV = fU & 255
	fW = *(*int32)(unsafe.Add(a, uint32(c+fV<<2)+132))
	if fV != 0 {
		goto e0
	}
	fX = fW
	goto m
eW:
	if dm&255 != 0 {
		goto e1
	}
	mv = *(*int32)(unsafe.Add(a, uint32(c)+48))
	fR = mv + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = fR
	fX = fR
	goto m
eZ:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ev - ap
	f2 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = f2 + ap
	ck = ew
	cl = f2
	goto g
y:
	f5 = mA
	goto z
A:
	mB = m.G1
	f6 = 0
	if base.B2i32(mB == f6)|base.B2i32(e == f6) != 0 {
		goto e2
	}
	ex = dn
e3:
	mE = m.G1
	if mE == 0 {
		gc = ex
		ey = cm
		goto E
	}
	do = ex
	goto B
e2:
	f7 = 0
	m.StepsLeft = d - 1
	mC = Fn1851(m, b, 136, bk, E, f7)
	a = m.M
	d = m.StepsLeft
	mD = m.G1
	if mD == 1 {
		f = dn
		g = cm
		h = cj
		i = bk
		j = c
		k = D
		l = X
		n = ak
		o = B
		p = C
		q = E
		r = F
		s = H
		t = aT
		u = I
		v = al
		w = ag
		x = dk
		y = K
		z = f7
		goto a
	}
	ex = mC
	goto e3
C:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = do + 1
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bl = f8 + do*20
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(bl)+16)) = f9
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = f9
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(bl))) = 136
	ga = bl
	gb = f8
	goto D
F:
	mH = *(*int32)(unsafe.Add(a, uint32(C)+48))
	dp = mH
	J = K - 1
	goto G
H:
	m.StepsLeft = d - 1
	Fn2578(m, aj, dp, H)
	a = m.M
	d = m.StepsLeft
	gd = 1
	mJ = m.G1
	if mJ == gd {
		f = dp
		g = ey
		h = cj
		i = bk
		j = c
		k = D
		l = X
		n = ak
		o = B
		p = C
		q = E
		r = F
		s = H
		t = aT
		u = I
		v = al
		w = ag
		x = J
		y = K
		z = gd
		goto a
	}
	goto I
J:
	ge = dp
	goto K
M:
	mM = *(*int32)(unsafe.Add(a, uint32(cn)+52))
	gi = *(*int32)(unsafe.Add(a, uint32(b)+108))
	mN = *(*int32)(unsafe.Add(a, uint32(b)+112))
	co = base.B2i32(gi < mN)
	bm = gi
	bn = mM
	goto N
O:
	gj = mO
	goto P
Q:
	mP = m.G1
	if base.B2i32(mP == 0)|base.B2i32(e == 2) != 0 {
		goto e4
	}
	ez = co
e5:
	mS = m.G1
	if mS == 0 {
		eA = ez
		ay = bm
		goto U
	}
	gl = ez
	goto R
e4:
	gk = 0
	m.StepsLeft = d - 1
	mQ = Fn1851(m, b, 76, gk, bn, gk)
	a = m.M
	d = m.StepsLeft
	mR = m.G1
	if mR == 1 {
		f = cn
		g = co
		h = bm
		i = bn
		j = c
		k = D
		l = X
		n = ak
		o = B
		p = C
		q = E
		r = F
		s = H
		t = aT
		u = I
		v = al
		w = ag
		x = J
		y = K
		z = 2
		goto a
	}
	ez = mQ
	goto e5
S:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bm + 1
	gm = bm * 20
	mU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cp = gm + mU
	gn = 0
	*(*int32)(unsafe.Add(a, uint32(cp)+16)) = gn
	*(*int32)(unsafe.Add(a, uint32(cp)+12)) = gn
	*(*int32)(unsafe.Add(a, uint32(cp)+8)) = bn
	*(*int64)(unsafe.Add(a, uint32(cp))) = 76
	gp = gm
	gq = cp
	goto T
V:
	eB = *(*int32)(unsafe.Add(a, uint32(cn)+36))
	if eB != 0 {
		cn = eB
		gf = eA
		gg = ay
		gh = bn
		goto L
	}
	gr = eB
	goto W
X:
	mX = *(*int32)(unsafe.Add(a, uint32(C)+88))
	gs = *(*int32)(unsafe.Add(a, uint32(b)+108))
	mY = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dq = gs
	cq = base.B2i32(gs < mY)
	bo = mX
	goto Y
Z:
	gt = mZ
	goto aa
ab:
	m0 = m.G1
	if base.B2i32(m0 == 0)|base.B2i32(e == 3) != 0 {
		goto e6
	}
	eC = dq
e7:
	m3 = m.G1
	if m3 == 0 {
		gx = eC
		ds = cq
		goto af
	}
	dr = eC
	goto ac
e6:
	m.StepsLeft = d - 1
	m1 = Fn1851(m, b, 23, F, X, bo)
	a = m.M
	d = m.StepsLeft
	m2 = m.G1
	if m2 == 1 {
		f = dq
		g = cq
		h = ay
		i = bo
		j = c
		k = D
		l = X
		n = ak
		o = B
		p = C
		q = E
		r = F
		s = H
		t = aT
		u = I
		v = al
		w = ag
		x = J
		y = K
		z = 3
		goto a
	}
	eC = m1
	goto e7
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dr + 1
	gu = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bp = gu + dr*20
	*(*int32)(unsafe.Add(a, uint32(bp)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = bo
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(bp))) = 23
	gv = bp
	gw = gu
	goto ae
ag:
	gy = *(*int32)(unsafe.Add(a, uint32(b)+108))
	m6 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cr = base.B2i32(gy < m6)
	O = gy
	goto ah
ai:
	gz = m7
	goto aj
ak:
	m8 = m.G1
	if base.B2i32(m8 == 0)|base.B2i32(e == 4) != 0 {
		goto e8
	}
	eD = cr
e9:
	nb = m.G1
	if nb == 0 {
		gF = eD
		gG = ds
		goto ao
	}
	gA = eD
	goto al
e8:
	m.StepsLeft = d - 1
	m9 = Fn1851(m, b, 136, F, B, 0)
	a = m.M
	d = m.StepsLeft
	na = m.G1
	if na == 1 {
		f = cr
		g = ds
		h = ay
		i = bo
		j = c
		k = D
		l = X
		n = ak
		o = B
		p = C
		q = E
		r = F
		s = H
		t = O
		u = I
		v = al
		w = ag
		x = J
		y = K
		z = 4
		goto a
	}
	eD = m9
	goto e9
am:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O + 1
	gB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bq = gB + O*20
	gC = 0
	*(*int32)(unsafe.Add(a, uint32(bq)+16)) = gC
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = gC
	*(*int32)(unsafe.Add(a, uint32(bq)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(bq))) = 136
	gD = bq
	gE = gB
	goto an
ap:
	ne = *(*int32)(unsafe.Add(a, uint32(C)+92))
	gH = *(*int32)(unsafe.Add(a, uint32(b)+108))
	nf = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dt = gH
	cs = base.B2i32(gH < nf)
	am = ne
	goto aq
ar:
	gI = ng
	goto as
at:
	nh = m.G1
	if base.B2i32(nh == 0)|base.B2i32(e == 5) != 0 {
		goto fa
	}
	eE = dt
fb:
	nk = m.G1
	if nk == 0 {
		gM = eE
		gN = cs
		goto ax
	}
	du = eE
	goto au
fa:
	m.StepsLeft = d - 1
	ni = Fn1851(m, b, 55, am, X, B)
	a = m.M
	d = m.StepsLeft
	nj = m.G1
	if nj == 1 {
		f = dt
		g = cs
		h = ay
		i = am
		j = c
		k = D
		l = X
		n = ak
		o = B
		p = C
		q = E
		r = F
		s = H
		t = O
		u = I
		v = al
		w = ag
		x = J
		y = K
		z = 5
		goto a
	}
	eE = ni
	goto fb
av:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = du + 1
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	br = gJ + du*20
	*(*int32)(unsafe.Add(a, uint32(br)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(br))) = 55
	gK = br
	gL = gJ
	goto aw
ay:
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(C)+20)))
	dv = gO
	ct = gO - 67
	goto az
aA:
	switch ct {
	case 0:
		cL = dv
		bA = ct
		az = ay
		bB = am
		aA = X
		aB = ak
		aC = al
		aD = ag
		goto e
	default:
		eG = dv
		gS = ct
		goto aH
	case 19:
	}
	gP = *(*int32)(unsafe.Add(a, uint32(b)+108))
	no = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dw = gP
	cu = base.B2i32(gP < no)
	goto aB
aC:
	gQ = np
	goto aD
aE:
	nq = m.G1
	if base.B2i32(nq == 0)|base.B2i32(e == 6) != 0 {
		goto fc
	}
	eF = dw
fd:
	nt = m.G1
	if nt == 0 {
		cL = eF
		bA = cu
		az = ay
		bB = am
		aA = X
		aB = ak
		aC = al
		aD = ag
		goto e
	}
	dx = eF
	goto aF
fc:
	m.StepsLeft = d - 1
	nr = Fn1851(m, b, 54, E, J, B)
	a = m.M
	d = m.StepsLeft
	ns = m.G1
	if ns == 1 {
		f = dw
		g = cu
		h = ay
		i = am
		j = c
		k = D
		l = X
		n = ak
		o = B
		p = C
		q = E
		r = F
		s = H
		t = O
		u = I
		v = al
		w = ag
		x = J
		y = K
		z = 6
		goto a
	}
	eF = nr
	goto fd
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dx + 1
	gR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bs = gR + dx*20
	*(*int32)(unsafe.Add(a, uint32(bs)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(bs))) = 54
	cL = bs
	bA = gR
	az = ay
	bB = am
	aA = X
	aB = ak
	aC = al
	aD = ag
	goto e
aI:
	eH = 0
	gT = *(*int32)(unsafe.Add(a, uint32(C)+12))
	aU = base.B2i32(gT == eH)
	aL = gT
	dy = eH
	cv = eH
	goto aJ
aK:
	if aU != 0 {
		eO = eG
		cy = aU
		at = aL
		aG = am
		au = X
		L = dy
		av = ag
		goto a1
	}
	nx = *(*int32)(unsafe.Add(a, uint32(aL)))
	ny = *(*int32)(unsafe.Add(a, uint32(c)))
	dz = ny
	aM = nx
	goto aL
aM:
	gU = 1
	m.StepsLeft = d - 1
	nA = Fn2381(m, dz, aM, gU)
	a = m.M
	d = m.StepsLeft
	nB = m.G1
	if nB == gU {
		f = dz
		g = aU
		h = aL
		i = am
		j = c
		k = D
		l = X
		n = dy
		o = B
		p = C
		q = E
		r = F
		s = H
		t = O
		u = I
		v = cv
		w = aM
		x = J
		y = K
		z = 7
		goto a
	}
	aV = nA
	goto aN
aO:
	dA = dz
	goto aP
aQ:
	if dA != 0 {
		eJ = dA
		eK = aU
		eL = aL
		eM = am
		eN = X
		goto k
	}
	nE = base.B2i32(aV == 0)
	if aV == 0 {
		eJ = nE
		eK = aU
		eL = aL
		eM = am
		eN = X
		goto k
	}
	gV = aL + 8
	gW = 0
	gX = aV + 20
	goto aR
aT:
	nG = *(*int32)(unsafe.Add(a, uint32(bt)))
	dB = nG
	goto aU
aV:
	m.StepsLeft = d - 1
	nI = Fn1875(m, c, dB)
	a = m.M
	d = m.StepsLeft
	nJ = m.G1
	if nJ == 1 {
		f = bt
		g = dB
		h = cw
		i = cx
		j = c
		k = D
		l = eI
		n = aV
		o = B
		p = C
		q = E
		r = F
		s = H
		t = O
		u = I
		v = cv
		w = aM
		x = J
		y = K
		z = 8
		goto a
	}
	dC = nI
	goto aW
aX:
	if dC == 0 {
		goto fe
	}
	dD = dC
ff:
	*(*int32)(unsafe.Add(a, uint32(cx))) = dD
	nN = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(bt+8))))
	*(*uint8)(unsafe.Add(a, uint32(cw+nN))) = uint8(nO)
	gZ = cx + 4
	g0 = bt + 16
	dE = cw + 1
	g1 = base.B2i32(aM != dE)
	if aM != dE {
		bt = g0
		gY = g1
		cw = dE
		cx = gZ
		eI = dD
		goto aS
	}
	g2 = g0
	g3 = g1
	g4 = dE
	g5 = gZ
	g6 = dD
	goto aY
fe:
	nL = *(*int32)(unsafe.Add(a, uint32(c)))
	nM = *(*int32)(unsafe.Add(a, uint32(nL)+8))
	dD = nM
	goto ff
aZ:
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(C)+20)))
	g7 = nQ
	goto a0
a2:
	dF = eO
	goto a3
a4:
	if dF != 0 {
		eQ = dF
		cA = cy
		ah = cv
		goto l
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	nT = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cz = base.B2i32(g8 < nT)
	dG = g8
	goto a5
a6:
	g9 = nU
	goto a7
a8:
	nV = m.G1
	if base.B2i32(nV == 0)|base.B2i32(e == 9) != 0 {
		goto fg
	}
	eP = dG
fh:
	nY = m.G1
	if nY == 0 {
		eQ = cz
		cA = cy
		ah = eP
		goto l
	}
	dH = eP
	goto a9
fg:
	m.StepsLeft = d - 1
	nW = Fn1851(m, b, 54, E, 0, B)
	a = m.M
	d = m.StepsLeft
	nX = m.G1
	if nX == 1 {
		f = cz
		g = cy
		h = at
		i = aG
		j = c
		k = D
		l = au
		n = L
		o = B
		p = C
		q = E
		r = F
		s = H
		t = O
		u = I
		v = dG
		w = av
		x = J
		y = K
		z = 9
		goto a
	}
	eP = nW
	goto fh
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dH + 1
	ha = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bu = ha + dH*20
	hb = 0
	*(*int32)(unsafe.Add(a, uint32(bu)+16)) = hb
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = hb
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(bu))) = 54
	hc = bu
	hd = ha
	goto bb
bc:
	cB = eQ
	goto bd
be:
	he = n0
	goto bf
bg:
	n2 = m.G1
	if base.B2i32(n2 == 0)|base.B2i32(e == 10) != 0 {
		goto fi
	}
fj:
	n4 = m.G1
	if n4 == 0 {
		goto fk
	}
	dI = cB
	cC = cA
fl:
	n6 = m.G1
	if cC != 0 {
		goto fm
	}
	hg = 1
fn:
	if hg != 0 {
		goto fo
	}
	dJ = dI
fp:
	ob = m.G1
	if ob == 0 {
		goto fq
	}
	hi = dJ
	hj = cC
fr:
	hk = hi
	hl = hj
fs:
	oc = m.G1
	if oc == 0 {
		goto ft
	}
	dK = hk
	bw = hl
fu:
	oe = m.G1
	if oe == 0 {
		goto fv
	}
	cD = dK
	aW = bw
fw:
	ok = m.G1
	if aW != 0 {
		goto fx
	}
	hq = 1
fy:
	if hq != 0 {
		goto fz
	}
fA:
	oo = m.G1
	if oo == 0 {
		goto fB
	}
	dL = cD
fC:
	oq = m.G1
	if oq == 0 {
		goto fD
	}
	dM = dL
fE:
	os = m.G1
	if base.B2i32(os == 0)|base.B2i32(e == 13) != 0 {
		goto fF
	}
	eT = dM
fG:
	ov = m.G1
	if ov == 0 {
		goto fH
	}
	ht = eT
	hu = aW
fI:
	hv = ht
	dN = hu
fJ:
	oz = m.G1
	if oz == 0 {
		goto fK
	}
	cE = hv
fL:
	oB = m.G1
	if base.B2i32(oB == 0)|base.B2i32(e == 14) != 0 {
		goto fM
	}
fN:
	oD = m.G1
	if oD == 0 {
		aX = cE
		aY = dN
		goto b
	}
	hw = cE
	hx = dN
fO:
	oE = m.G1
	if oE == 0 {
		goto fP
	}
	hB = hw
	hC = hx
fQ:
	aX = hB
	aY = hC
b:
	oI = m.G1
	if oI == 0 {
		goto fR
	}
	bx = aX
	cF = aY
	cG = aG
fS:
	oK = m.G1
	if cF != 0 {
		goto fT
	}
	hD = 1
fU:
	if hD != 0 {
		goto fV
	}
	by = bx
fW:
	oP = m.G1
	if oP == 0 {
		goto fX
	}
	hF = by
	hG = cF
	dO = cG
	goto bh
fi:
	m.StepsLeft = d - 1
	Fn2578(m, aj, F, I)
	a = m.M
	d = m.StepsLeft
	n3 = m.G1
	if n3 == 1 {
		f = cB
		g = cA
		h = at
		i = aG
		j = c
		k = D
		l = au
		n = L
		o = B
		p = C
		q = E
		r = F
		s = H
		t = O
		u = I
		v = ah
		w = av
		x = J
		y = K
		z = 10
		goto a
	}
	goto fj
fk:
	hf = *(*int32)(unsafe.Add(a, uint32(b)+108))
	n5 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dI = hf
	cC = base.B2i32(hf < n5)
	goto fl
fm:
	hg = n6
	goto fn
fo:
	n7 = m.G1
	if base.B2i32(n7 == 0)|base.B2i32(e == 11) != 0 {
		goto fY
	}
	eR = dI
fZ:
	oa = m.G1
	if oa == 0 {
		hk = eR
		hl = cC
		goto fs
	}
	dJ = eR
	goto fp
fY:
	m.StepsLeft = d - 1
	n8 = Fn1851(m, b, 91, I, H, D)
	a = m.M
	d = m.StepsLeft
	n9 = m.G1
	if n9 == 1 {
		f = dI
		g = cC
		h = at
		i = aG
		j = c
		k = D
		l = au
		n = L
		o = B
		p = C
		q = E
		r = F
		s = H
		t = O
		u = I
		v = ah
		w = av
		x = J
		y = K
		z = 11
		goto a
	}
	eR = n8
	goto fZ
fq:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dJ + 1
	hh = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bv = hh + dJ*20
	*(*int32)(unsafe.Add(a, uint32(bv)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(bv))) = 91
	hi = bv
	hj = hh
	goto fr
ft:
	hm = *(*int32)(unsafe.Add(a, uint32(b)))
	od = int32(*(*uint8)(unsafe.Add(a, uint32(hm)+83)))
	dK = hm
	bw = base.B2i32(od == 0)
	goto fu
fv:
	if bw != 0 {
		hw = dK
		hx = bw
		goto fO
	}
	hn = *(*int32)(unsafe.Add(a, uint32(dK)+552))
	if hn != 0 {
		aX = hn
		aY = bw
		goto b
	}
	of = *(*int32)(unsafe.Add(a, uint32(L)))
	eS = of - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = eS
	if eS != 0 {
		aX = eS
		aY = bw
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(L)+12))
	og = *(*int32)(unsafe.Add(a, uint32(aw)+380))
	if uint32(og) <= uint32(L) {
		goto f0
	}
	oh = *(*int32)(unsafe.Add(a, uint32(aw)+372))
	if uint32(oh) <= uint32(L) {
		goto f1
	}
	oi = *(*int32)(unsafe.Add(a, uint32(aw)+376))
	if !(uint32(L) < uint32(oi)) {
		hp = *(*int32)(unsafe.Add(a, uint32(aw)+360))
		*(*int32)(unsafe.Add(a, uint32(L))) = hp
		*(*int32)(unsafe.Add(a, uint32(aw)+360)) = L
		aX = aw
		aY = hp
		goto b
	}
f0:
	oj = *(*int32)(unsafe.Add(a, uint32(aw)+552))
	cD = aw
	aW = base.B2i32(oj == 0)
	goto fw
f1:
	ho = *(*int32)(unsafe.Add(a, uint32(aw)+368))
	*(*int32)(unsafe.Add(a, uint32(L))) = ho
	*(*int32)(unsafe.Add(a, uint32(aw)+368)) = L
	aX = aw
	aY = ho
	goto b
fx:
	hq = ok
	goto fy
fz:
	ol = m.G1
	if base.B2i32(ol == 0)|base.B2i32(e == 12) != 0 {
		goto f2
	}
f3:
	on = m.G1
	if on == 0 {
		aX = cD
		aY = aW
		goto b
	}
	goto fA
f2:
	m.StepsLeft = d - 1
	Fn1656(m, cD, L)
	a = m.M
	d = m.StepsLeft
	om = m.G1
	if om == 1 {
		f = cD
		g = aW
		h = at
		i = aG
		j = c
		k = D
		l = au
		n = L
		o = B
		p = C
		q = E
		r = F
		s = H
		t = O
		u = I
		v = ah
		w = av
		x = J
		y = K
		z = 12
		goto a
	}
	goto f3
fB:
	op = *(*int32)(unsafe.Add(a, _consts[22]))
	dL = base.B2i32(op == 0)
	goto fC
fD:
	if dL != 0 {
		hv = dL
		dN = aW
		goto fJ
	}
	or = *(*int32)(unsafe.Add(a, _consts[23]))
	dM = or
	goto fE
fF:
	m.StepsLeft = d - 1
	ot = m.T0[dM].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	d = m.StepsLeft
	ou = m.G1
	if ou == 1 {
		f = dM
		g = aW
		h = at
		i = aG
		j = c
		k = D
		l = au
		n = L
		o = B
		p = C
		q = E
		r = F
		s = H
		t = O
		u = I
		v = ah
		w = av
		x = J
		y = K
		z = 13
		goto a
	}
	eT = ot
	goto fG
fH:
	ow = 18705640
	hr = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = hr - eT
	ox = 18705676
	oy = *(*int32)(unsafe.Add(a, _consts[25]))
	hs = oy - 1
	*(*int32)(unsafe.Add(a, _consts[25])) = hs
	ht = hs
	hu = hr
	goto fI
fK:
	oA = *(*int32)(unsafe.Add(a, _consts[26]))
	cE = oA
	goto fL
fM:
	m.StepsLeft = d - 1
	m.T0[cE].(func(*base.Module, int32))(m, L)
	a = m.M
	d = m.StepsLeft
	oC = m.G1
	if oC == 1 {
		f = cE
		g = dN
		h = at
		i = aG
		j = c
		k = D
		l = au
		n = L
		o = B
		p = C
		q = E
		r = F
		s = H
		t = O
		u = I
		v = ah
		w = av
		x = J
		y = K
		z = 14
		goto a
	}
	goto fN
fP:
	oF = *(*int32)(unsafe.Add(a, uint32(b)+104))
	oG = *(*int32)(unsafe.Add(a, uint32(b)+108))
	hy = oF + oG*20
	hz = hy - 4
	*(*int32)(unsafe.Add(a, uint32(hz))) = L
	hA = hy - 19
	oH = 247
	*(*uint8)(unsafe.Add(a, uint32(hA))) = uint8(oH)
	hB = hA
	hC = hz
	goto fQ
fR:
	eU = *(*int32)(unsafe.Add(a, uint32(b)+108))
	oJ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bx = eU + 1
	cF = base.B2i32(eU < oJ)
	cG = eU
	goto fS
fT:
	hD = oK
	goto fU
fV:
	oL = m.G1
	if base.B2i32(oL == 0)|base.B2i32(e == 15) != 0 {
		goto f4
	}
	eV = bx
f5:
	oO = m.G1
	if oO == 0 {
		dR = eV
		cJ = cF
		cK = cG
		goto h
	}
	by = eV
	goto fW
f4:
	m.StepsLeft = d - 1
	oM = Fn1851(m, b, 14, bx, J, bx)
	a = m.M
	d = m.StepsLeft
	oN = m.G1
	if oN == 1 {
		f = bx
		g = cF
		h = at
		i = cG
		j = c
		k = D
		l = au
		n = L
		o = B
		p = C
		q = E
		r = F
		s = H
		t = O
		u = I
		v = ah
		w = av
		x = J
		y = K
		z = 15
		goto a
	}
	eV = oM
	goto f5
fX:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = by
	hE = cG * 20
	oQ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bz = hE + oQ
	*(*int32)(unsafe.Add(a, uint32(bz)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = by
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(bz))) = 14
	dR = by
	cJ = hE
	cK = bz
	goto h
bi:
	hH = *(*int32)(unsafe.Add(a, uint32(b)+108))
	oS = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dP = hH
	cH = base.B2i32(hH < oS)
	goto bj
bk:
	hI = oT
	goto bl
bm:
	oU = m.G1
	if base.B2i32(oU == 0)|base.B2i32(e == 16) != 0 {
		goto f6
	}
	eW = dP
f7:
	oX = m.G1
	if oX == 0 {
		dR = eW
		cJ = cH
		cK = dO
		goto h
	}
	dQ = eW
	goto bn
f6:
	hJ = 0
	m.StepsLeft = d - 1
	oV = Fn1851(m, b, 9, hJ, J, hJ)
	a = m.M
	d = m.StepsLeft
	oW = m.G1
	if oW == 1 {
		f = dP
		g = cH
		h = at
		i = dO
		j = c
		k = D
		l = au
		n = L
		o = B
		p = C
		q = E
		r = F
		s = H
		t = O
		u = I
		v = ah
		w = av
		x = J
		y = K
		z = 16
		goto a
	}
	eW = oV
	goto f7
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dQ + 1
	hK = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cI = hK + dQ*20
	hL = 0
	*(*int32)(unsafe.Add(a, uint32(cI)+16)) = hL
	*(*int32)(unsafe.Add(a, uint32(cI)+12)) = hL
	*(*int32)(unsafe.Add(a, uint32(cI)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(cI))) = 9
	hM = cI
	hN = hK
	goto bp
bq:
	o0 = base.B2i32(ah == 0)
	if ah == 0 {
		cL = o0
		bA = cJ
		az = at
		bB = cK
		aA = au
		aB = L
		aC = ah
		aD = av
		goto e
	}
	hO = *(*int32)(unsafe.Add(a, uint32(b)+108))
	o1 = *(*int32)(unsafe.Add(a, uint32(b)))
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(o1)+83)))
	if hP == 0 {
		goto f8
	}
	eX = 18706056
	hR = hP
f9:
	*(*int32)(unsafe.Add(a, uint32(eX)+8)) = hO
	hS = eX
	hT = hR
	hU = hO
	goto br
f8:
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eX = hQ + ah*20
	hR = hQ
	goto f9
bs:
	o3 = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	dS = o3
	goto bt
bu:
	m.StepsLeft = d - 1
	Fn2579(m, aj, C, F, 0, dS)
	a = m.M
	d = m.StepsLeft
	o5 = m.G1
	if o5 == 1 {
		f = dS
		g = bA
		h = az
		i = bB
		j = c
		k = D
		l = aA
		n = aB
		o = B
		p = C
		q = E
		r = F
		s = H
		t = O
		u = I
		v = aC
		w = aD
		x = J
		y = K
		z = 17
		goto a
	}
	goto bv
bw:
	hV = 0
	eY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	hW = *(*int32)(unsafe.Add(a, uint32(eY)+64))
	o7 = *(*int32)(unsafe.Add(a, uint32(eY)+68))
	cM = eY
	cN = hW
	bC = hV - K
	cO = base.B2i32(hV <= hW+o7)
	goto bx
by:
	hX = o8
	goto bz
bA:
	o9 = m.G1
	if base.B2i32(o9 == 0)|base.B2i32(e == 18) != 0 {
		goto ga
	}
gb:
	pb = m.G1
	if pb == 0 {
		goto gc
	}
	goto bB
ga:
	m.StepsLeft = d - 1
	Fn2430(m, cM, b, bC)
	a = m.M
	d = m.StepsLeft
	pa = m.G1
	if pa == 1 {
		f = cM
		g = cN
		h = az
		i = bC
		j = c
		k = D
		l = aA
		n = aB
		o = B
		p = cO
		q = E
		r = F
		s = H
		t = O
		u = I
		v = aC
		w = aD
		x = J
		y = K
		z = 18
		goto a
	}
	goto gb
gc:
	pc = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aZ = pc
	h2 = cO
	goto bE
bC:
	pe = *(*int32)(unsafe.Add(a, uint32(cM)+72))
	hY = pe + bC<<2
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(hY))) = hZ
	h0 = hZ
	h1 = hY
	goto bD
bF:
	pg = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cP = base.B2i32(aZ < pg)
	goto bG
bH:
	h3 = ph
	goto bI
bJ:
	pi = m.G1
	if base.B2i32(pi == 0)|base.B2i32(e == 19) != 0 {
		goto gd
	}
	eZ = cP
ge:
	pl = m.G1
	if pl == 0 {
		ib = aZ
		e0 = cN
		ic = eZ
		goto bN
	}
	h4 = eZ
	goto bK
gd:
	m.StepsLeft = d - 1
	pj = Fn1851(m, b, 39, F, O, 0)
	a = m.M
	d = m.StepsLeft
	pk = m.G1
	if pk == 1 {
		f = aZ
		g = cN
		h = az
		i = bC
		j = c
		k = D
		l = aA
		n = aB
		o = B
		p = cP
		q = E
		r = F
		s = H
		t = O
		u = I
		v = aC
		w = aD
		x = J
		y = K
		z = 19
		goto a
	}
	eZ = pj
	goto ge
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aZ + 1
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	h6 = aZ * 20
	bD = h5 + h6
	h7 = 0
	*(*int32)(unsafe.Add(a, uint32(bD)+16)) = h7
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = h7
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(bD))) = 39
	h8 = bD
	h9 = h5
	ia = h6
	goto bM
bO:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+108))
	po = *(*int32)(unsafe.Add(a, uint32(b)))
	pp = int32(*(*uint8)(unsafe.Add(a, uint32(po)+83)))
	if pp != 0 {
		goto gf
	}
	id = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ie = 20
	ig = id + O*ie
	*(*int32)(unsafe.Add(a, uint32(ig-12))) = dT
	ih = id
	e1 = ig + ie
gg:
	*(*int32)(unsafe.Add(a, uint32(e1)+8)) = dT
	if B == 0 {
		e2 = dT
		goto n
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if 7 < uint32(cQ) {
		e2 = cQ
		goto n
	}
	pq = cQ + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(pq)
	*(*int32)(unsafe.Add(a, uint32(c+cQ<<2)+132)) = B
	e2 = cQ
n:
	if E == 0 {
		bE = e2
		goto o
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if 7 < uint32(cR) {
		bE = cR
		goto o
	}
	pr = cR + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(pr)
	*(*int32)(unsafe.Add(a, uint32(c+cR<<2)+132)) = E
	bE = cR
o:
	ps = base.B2i32(D == 0)
	if D == 0 {
		bG = bE
		bH = ps
		goto d
	}
	if D == 1 {
		goto gh
	}
	ij = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ik = base.B2i32(D <= ij)
	if D <= ij {
		bG = bE
		bH = ik
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = D
	bG = bE
	bH = ik
d:
	dU = bG
	dV = ih
	dW = e1
	dX = bH
	goto bP
gf:
	*(*int32)(unsafe.Add(a, _consts[28])) = dT
	ih = e0
	e1 = 18706056
	goto gg
gh:
	if I == 0 {
		e3 = bE
		goto p
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if 7 < uint32(cS) {
		e3 = cS
		goto p
	}
	pt = cS + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(pt)
	*(*int32)(unsafe.Add(a, uint32(c+cS<<2)+132)) = I
	e3 = cS
p:
	pu = base.B2i32(H == 0)
	if H == 0 {
		bG = e3
		bH = pu
		goto d
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	pv = base.B2i32(7 < uint32(bF))
	if 7 < uint32(bF) {
		bG = bF
		bH = pv
		goto d
	}
	pw = bF + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(pw)
	ii = c + bF<<2
	*(*int32)(unsafe.Add(a, uint32(ii)+132)) = H
	bG = bF
	bH = ii
	goto d
bQ:
	il = 1
	m.StepsLeft = d - 1
	Fn2530(m, aj, il)
	a = m.M
	d = m.StepsLeft
	py = m.G1
	if py == il {
		f = dU
		g = dV
		h = az
		i = dW
		j = c
		k = D
		l = aA
		n = aB
		o = B
		p = dX
		q = E
		r = F
		s = H
		t = O
		u = I
		v = aC
		w = aD
		x = J
		y = K
		z = 20
		goto a
	}
	goto bR
bU:
	iA = Q
	N = c + 132
	goto bV
bX:
	iE = *(*int32)(unsafe.Add(a, uint32(A)+44))
	iF = *(*int32)(unsafe.Add(a, uint32(iE)+32))
	e9 = base.B2i32(iF == 17945936)
	bI = iE
	cT = iF
	goto bY
bZ:
	if e9 == 0 {
		goto gi
	}
gj:
	iG = *(*int32)(unsafe.Add(a, uint32(c)+64))
	iH = iG - 1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = iH
	pE = *(*int32)(unsafe.Add(a, uint32(A)+60))
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if iI == 0 {
		goto gk
	}
	iK = iI - 1
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(iK)
	pG = *(*int32)(unsafe.Add(a, uint32(N+iK&255<<2)))
	iL = pG
gl:
	pH = *(*int32)(unsafe.Add(a, uint32(A)+56))
	iM = *(*int32)(unsafe.Add(a, uint32(b)+108))
	pI = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cU = base.B2i32(iM < pI)
	G = iL
	ad = pE
	bJ = pH
	ar = iH
	bK = iM
	ac = iG
	goto b0
gi:
	pD = base.B2i32(cT != 17945946)
	if cT != 17945946 {
		jN = pD
		aO = bI
		bY = cT
		fi = e4
		d8 = e5
		fj = e6
		fk = e7
		fl = e8
		ax = aq
		goto dd
	}
	goto gj
gk:
	pF = *(*int32)(unsafe.Add(a, uint32(c)+48))
	iJ = pF + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = iJ
	iL = iJ
	goto gl
b1:
	iN = pJ
	goto b2
b3:
	pK = m.G1
	if base.B2i32(pK == 0)|base.B2i32(e == 21) != 0 {
		goto gm
	}
	fa = cU
gn:
	pN = m.G1
	if pN == 0 {
		iU = fa
		fb = bK
		goto b7
	}
	iP = fa
	goto b4
gm:
	iO = 0
	m.StepsLeft = d - 1
	pL = Fn1851(m, b, 76, iO, bJ, iO)
	a = m.M
	d = m.StepsLeft
	pM = m.G1
	if pM == 1 {
		f = A
		g = cU
		h = bI
		i = G
		j = c
		k = ad
		l = bJ
		n = Z
		o = ar
		p = Q
		q = bK
		r = ac
		s = Y
		t = N
		u = T
		v = U
		w = aq
		x = V
		y = ab
		z = 21
		goto a
	}
	fa = pL
	goto gn
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bK + 1
	iQ = bK * 20
	pP = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cV = iQ + pP
	iR = 0
	*(*int32)(unsafe.Add(a, uint32(cV)+16)) = iR
	*(*int32)(unsafe.Add(a, uint32(cV)+12)) = iR
	*(*int32)(unsafe.Add(a, uint32(cV)+8)) = bJ
	*(*int64)(unsafe.Add(a, uint32(cV))) = 76
	iS = iQ
	iT = cV
	goto b6
b8:
	pR = *(*int32)(unsafe.Add(a, uint32(bI)+32))
	dY = base.B2i32(pR != 17945936)
	goto b9
ca:
	if dY != 0 {
		iZ = dY
		i0 = bI
		d2 = bJ
		d3 = fb
		goto ck
	}
	pT = *(*int32)(unsafe.Add(a, uint32(A)+80))
	pU = *(*int32)(unsafe.Add(a, uint32(Q)+48))
	iV = *(*int32)(unsafe.Add(a, uint32(b)+108))
	pV = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cW = base.B2i32(iV < pV)
	a0 = iV
	aH = pT + 1
	aI = pU
	goto cb
cc:
	iW = pW
	goto cd
ce:
	pX = m.G1
	if base.B2i32(pX == 0)|base.B2i32(e == 22) != 0 {
		goto gp
	}
	dZ = cW
gq:
	p0 = m.G1
	if base.B2i32(p0 == 0)|base.B2i32(e == 23) != 0 {
		goto gr
	}
gs:
	p2 = m.G1
	if p2 == 0 {
		d4 = dZ
		d5 = a0
		d6 = aH
		as = aI
		goto i
	}
	iX = dZ
	goto cf
gp:
	m.StepsLeft = d - 1
	pY = Fn1851(m, b, 95, aI, aH, G)
	a = m.M
	d = m.StepsLeft
	pZ = m.G1
	if pZ == 1 {
		f = A
		g = cW
		h = a0
		i = G
		j = c
		k = ad
		l = aH
		n = Z
		o = ar
		p = Q
		q = aI
		r = ac
		s = Y
		t = N
		u = T
		v = U
		w = aq
		x = V
		y = ab
		z = 22
		goto a
	}
	dZ = pY
	goto gq
gr:
	m.StepsLeft = d - 1
	Fn2529(m, c, G, 2)
	a = m.M
	d = m.StepsLeft
	p1 = m.G1
	if p1 == 1 {
		f = A
		g = dZ
		h = a0
		i = G
		j = c
		k = ad
		l = aH
		n = Z
		o = ar
		p = Q
		q = aI
		r = ac
		s = Y
		t = N
		u = T
		v = U
		w = aq
		x = V
		y = ab
		z = 23
		goto a
	}
	goto gs
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a0 + 1
	iY = a0 * 20
	p4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bL = iY + p4
	*(*int32)(unsafe.Add(a, uint32(bL)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(bL)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(bL)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(bL))) = 95
	d0 = iY
	d1 = bL
	goto ch
ci:
	m.StepsLeft = d - 1
	Fn2529(m, c, G, 2)
	a = m.M
	d = m.StepsLeft
	p6 = m.G1
	if p6 == 1 {
		f = A
		g = d0
		h = d1
		i = G
		j = c
		k = ad
		l = aH
		n = Z
		o = ar
		p = Q
		q = aI
		r = ac
		s = Y
		t = N
		u = T
		v = U
		w = aq
		x = V
		y = ab
		z = 24
		goto a
	}
	goto cj
cl:
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	p9 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cX = base.B2i32(i1 < p9)
	bM = i1
	goto cm
cn:
	i2 = qa
	goto co
cp:
	qb = m.G1
	if base.B2i32(qb == 0)|base.B2i32(e == 25) != 0 {
		goto gt
	}
	fc = cX
gu:
	qe = m.G1
	if qe == 0 {
		d4 = fc
		d5 = bM
		d6 = d2
		as = d3
		goto i
	}
	i4 = fc
	goto cq
gt:
	i3 = 1
	m.StepsLeft = d - 1
	qc = Fn1851(m, b, 72, i3, G, 0)
	a = m.M
	d = m.StepsLeft
	qd = m.G1
	if qd == i3 {
		f = A
		g = cX
		h = bM
		i = G
		j = c
		k = ad
		l = d2
		n = Z
		o = ar
		p = Q
		q = d3
		r = ac
		s = Y
		t = N
		u = T
		v = U
		w = aq
		x = V
		y = ab
		z = 25
		goto a
	}
	fc = qc
	goto gu
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bM + 1
	i5 = bM * 20
	qg = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cY = i5 + qg
	i6 = 0
	*(*int32)(unsafe.Add(a, uint32(cY)+16)) = i6
	*(*int32)(unsafe.Add(a, uint32(cY)+12)) = i6
	*(*int32)(unsafe.Add(a, uint32(cY)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(cY))) = 4294967368
	i7 = i5
	i8 = cY
	goto cs
ct:
	qi = *(*int32)(unsafe.Add(a, uint32(A)+64))
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	qj = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cZ = base.B2i32(i9 < qj)
	bN = i9
	c0 = qi
	goto cu
cv:
	ja = qk
	goto cw
cx:
	ql = m.G1
	if base.B2i32(ql == 0)|base.B2i32(e == 26) != 0 {
		goto gv
	}
	fd = cZ
gw:
	qo = m.G1
	if qo == 0 {
		jf = fd
		jg = bN
		goto cB
	}
	jb = fd
	goto cy
gv:
	m.StepsLeft = d - 1
	qm = Fn1851(m, b, 107, G, c0, G)
	a = m.M
	d = m.StepsLeft
	qn = m.G1
	if qn == 1 {
		f = A
		g = cZ
		h = bN
		i = G
		j = c
		k = ad
		l = c0
		n = Z
		o = ar
		p = Q
		q = as
		r = ac
		s = Y
		t = N
		u = T
		v = U
		w = aq
		x = V
		y = ab
		z = 26
		goto a
	}
	fd = qm
	goto gw
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bN + 1
	jc = bN * 20
	qq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bO = jc + qq
	*(*int32)(unsafe.Add(a, uint32(bO)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(bO)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(bO)+8)) = c0
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(bO))) = 107
	jd = jc
	je = bO
	goto cA
cC:
	qs = *(*int32)(unsafe.Add(a, uint32(A)+64))
	jh = *(*int32)(unsafe.Add(a, uint32(b)+108))
	qt = *(*int32)(unsafe.Add(a, uint32(b)+112))
	c1 = base.B2i32(jh < qt)
	bP = jh
	bQ = qs + 1
	goto cD
cE:
	ji = qu
	goto cF
cG:
	qv = m.G1
	if base.B2i32(qv == 0)|base.B2i32(e == 27) != 0 {
		goto gx
	}
	fe = c1
gy:
	qy = m.G1
	if qy == 0 {
		jn = fe
		jo = bP
		goto cK
	}
	jj = fe
	goto cH
gx:
	m.StepsLeft = d - 1
	qw = Fn1851(m, b, 55, bQ, ar, G)
	a = m.M
	d = m.StepsLeft
	qx = m.G1
	if qx == 1 {
		f = A
		g = c1
		h = bP
		i = G
		j = c
		k = ad
		l = bQ
		n = Z
		o = ar
		p = Q
		q = as
		r = ac
		s = Y
		t = N
		u = T
		v = U
		w = aq
		x = V
		y = ab
		z = 27
		goto a
	}
	fe = qw
	goto gy
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bP + 1
	jk = bP * 20
	qA = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bR = jk + qA
	*(*int32)(unsafe.Add(a, uint32(bR)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(bR)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(bR)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = bQ
	*(*int32)(unsafe.Add(a, uint32(bR))) = 55
	jl = jk
	jm = bR
	goto cJ
cL:
	jp = *(*int32)(unsafe.Add(a, uint32(b)+108))
	qC = *(*int32)(unsafe.Add(a, uint32(b)+112))
	c2 = base.B2i32(jp < qC)
	bS = jp
	goto cM
cN:
	jq = qD
	goto cO
cP:
	qE = m.G1
	if base.B2i32(qE == 0)|base.B2i32(e == 28) != 0 {
		goto gz
	}
	ff = c2
gA:
	qH = m.G1
	if qH == 0 {
		jw = ff
		jx = bS
		goto cT
	}
	jr = ff
	goto cQ
gz:
	m.StepsLeft = d - 1
	qF = Fn1851(m, b, 29, ad, 0, G)
	a = m.M
	d = m.StepsLeft
	qG = m.G1
	if qG == 1 {
		f = A
		g = c2
		h = bS
		i = G
		j = c
		k = ad
		l = bQ
		n = Z
		o = ar
		p = Q
		q = as
		r = ac
		s = Y
		t = N
		u = T
		v = U
		w = aq
		x = V
		y = ab
		z = 28
		goto a
	}
	ff = qF
	goto gA
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bS + 1
	js = bS * 20
	qJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bT = js + qJ
	jt = 0
	*(*int32)(unsafe.Add(a, uint32(bT)+16)) = jt
	*(*int32)(unsafe.Add(a, uint32(bT)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(bT)+8)) = jt
	*(*int32)(unsafe.Add(a, uint32(bT)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(bT))) = 29
	ju = js
	jv = bT
	goto cS
cU:
	qL = *(*int32)(unsafe.Add(a, uint32(A)+80))
	qM = *(*int32)(unsafe.Add(a, uint32(A)+56))
	jy = *(*int32)(unsafe.Add(a, uint32(b)+108))
	qN = *(*int32)(unsafe.Add(a, uint32(b)+112))
	c3 = base.B2i32(jy < qN)
	bU = jy
	aJ = qL
	aK = qM
	goto cV
cW:
	jz = qO
	goto cX
cY:
	qP = m.G1
	if base.B2i32(qP == 0)|base.B2i32(e == 29) != 0 {
		goto gB
	}
	fg = c3
gC:
	qS = m.G1
	if qS == 0 {
		jE = fg
		jF = bU
		goto c2
	}
	jA = fg
	goto cZ
gB:
	m.StepsLeft = d - 1
	qQ = Fn1851(m, b, 95, ad, aJ, aK)
	a = m.M
	d = m.StepsLeft
	qR = m.G1
	if qR == 1 {
		f = A
		g = c3
		h = bU
		i = G
		j = c
		k = ad
		l = aJ
		n = Z
		o = aK
		p = Q
		q = as
		r = ac
		s = Y
		t = N
		u = T
		v = U
		w = aq
		x = V
		y = ab
		z = 29
		goto a
	}
	fg = qQ
	goto gC
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bU + 1
	jB = bU * 20
	qU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bV = jB + qU
	*(*int32)(unsafe.Add(a, uint32(bV)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(bV)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(bV)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(bV))) = 95
	jC = jB
	jD = bV
	goto c1
c3:
	fh = *(*int32)(unsafe.Add(a, uint32(b)+12))
	jG = *(*int32)(unsafe.Add(a, uint32(fh)+64))
	jH = 0
	qW = *(*int32)(unsafe.Add(a, uint32(fh)+68))
	c4 = base.B2i32(jH <= jG+qW)
	bW = fh
	aN = jH - ac
	bX = jG
	goto c4
c5:
	jI = qX
	goto c6
c7:
	qY = m.G1
	if base.B2i32(qY == 0)|base.B2i32(e == 30) != 0 {
		goto gD
	}
gE:
	q0 = m.G1
	if q0 == 0 {
		jL = c4
		goto db
	}
	goto c8
gD:
	m.StepsLeft = d - 1
	Fn2430(m, bW, b, aN)
	a = m.M
	d = m.StepsLeft
	qZ = m.G1
	if qZ == 1 {
		f = A
		g = c4
		h = bW
		i = G
		j = c
		k = aN
		l = aJ
		n = Z
		o = aK
		p = Q
		q = as
		r = ac
		s = Y
		t = N
		u = T
		v = U
		w = bX
		x = V
		y = ab
		z = 30
		goto a
	}
	goto gE
c9:
	q2 = *(*int32)(unsafe.Add(a, uint32(bW)+72))
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(q2+aN<<2))) = jJ
	jK = jJ
	goto da
dc:
	q4 = base.B2i32(G == 0)
	if G == 0 {
		a8 = q4
		a9 = bW
		ba = G
		bb = aN
		bc = aJ
		bd = Z
		be = aK
		bf = as
		bg = ac
		bh = Y
		bi = bX
		bj = ab
		goto c
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	jM = base.B2i32(uint32(d7) < 8)
	if uint32(d7) < 8 {
		le = jM
		ee = d7
		fx = G
		lf = aN
		lg = aJ
		lh = Z
		li = aK
		lj = as
		lk = ac
		ll = Y
		lm = bX
		ln = ab
		goto eC
	}
	a8 = jM
	a9 = d7
	ba = G
	bb = aN
	bc = aJ
	bd = Z
	be = aK
	bf = as
	bg = ac
	bh = Y
	bi = bX
	bj = ab
	goto c
de:
	if bY != 17945713 {
		goto gF
	}
gG:
	q7 = *(*int32)(unsafe.Add(a, uint32(A)+72))
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)+20))
	jO = *(*int32)(unsafe.Add(a, uint32(q8)))
	jP = *(*int32)(unsafe.Add(a, uint32(c)+64))
	jQ = jP - 1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = jQ
	q9 = *(*int32)(unsafe.Add(a, uint32(A)+60))
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if jR == 0 {
		goto gH
	}
	jT = jR - 1
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(jT)
	rb = *(*int32)(unsafe.Add(a, uint32(N+jT&255<<2)))
	jU = rb
gI:
	rc = *(*int32)(unsafe.Add(a, uint32(Q)+48))
	d9 = base.B2i32(2 < jO)
	P = jU
	a1 = jO
	ae = rc
	ai = jP
	aa = q9
	af = jQ
	goto df
gF:
	q6 = base.B2i32(bY != 17945718)
	if bY != 17945718 {
		a8 = q6
		a9 = aO
		ba = bY
		bb = fi
		bc = d8
		bd = Z
		be = fj
		bf = fk
		bg = fl
		bh = Y
		bi = ax
		bj = ab
		goto c
	}
	goto gG
gH:
	ra = *(*int32)(unsafe.Add(a, uint32(c)+48))
	jS = ra + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = jS
	jU = jS
	goto gI
dg:
	if d9 != 0 {
		j1 = d9
		j2 = d8
		j3 = Z
		goto dn
	}
	re = *(*int32)(unsafe.Add(a, uint32(A)+56))
	jV = *(*int32)(unsafe.Add(a, uint32(b)+108))
	rf = *(*int32)(unsafe.Add(a, uint32(b)+112))
	c5 = base.B2i32(jV < rf)
	a2 = re
	bZ = jV
	goto dh
di:
	jW = rg
	goto dj
dk:
	rh = m.G1
	if base.B2i32(rh == 0)|base.B2i32(e == 31) != 0 {
		goto gJ
	}
	fm = c5
gK:
	rk = m.G1
	if rk == 0 {
		ea = fm
		eb = a2
		aP = bZ
		an = Y
		goto j
	}
	jY = fm
	goto dl
gJ:
	jX = 0
	m.StepsLeft = d - 1
	ri = Fn1851(m, b, 76, jX, a2, jX)
	a = m.M
	d = m.StepsLeft
	rj = m.G1
	if rj == 1 {
		f = A
		g = c5
		h = aO
		i = P
		j = c
		k = a1
		l = a2
		n = bZ
		o = ae
		p = Q
		q = ai
		r = aa
		s = Y
		t = N
		u = T
		v = U
		w = ax
		x = V
		y = af
		z = 31
		goto a
	}
	fm = ri
	goto gK
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bZ + 1
	jZ = bZ * 20
	rm = *(*int32)(unsafe.Add(a, uint32(b)+104))
	c6 = jZ + rm
	j0 = 0
	*(*int32)(unsafe.Add(a, uint32(c6)+16)) = j0
	*(*int32)(unsafe.Add(a, uint32(c6)+12)) = j0
	*(*int32)(unsafe.Add(a, uint32(c6)+8)) = a2
	*(*int64)(unsafe.Add(a, uint32(c6))) = 76
	ea = jZ
	eb = a2
	aP = c6
	an = Y
	goto j
do:
	ro = *(*int32)(unsafe.Add(a, uint32(A)+80))
	rp = *(*int32)(unsafe.Add(a, uint32(A)+56))
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	rq = *(*int32)(unsafe.Add(a, uint32(b)+112))
	c7 = base.B2i32(j4 < rq)
	b0 = j4
	b1 = ro + 2
	b2 = rp
	goto dp
dq:
	j5 = rr
	goto dr
ds:
	rs = m.G1
	if base.B2i32(rs == 0)|base.B2i32(e == 32) != 0 {
		goto gL
	}
	fn = c7
gM:
	rv = m.G1
	if rv == 0 {
		ea = fn
		eb = b0
		aP = b1
		an = b2
		goto j
	}
	j6 = fn
	goto dt
gL:
	m.StepsLeft = d - 1
	rt = Fn1851(m, b, 95, ae, b1, b2)
	a = m.M
	d = m.StepsLeft
	ru = m.G1
	if ru == 1 {
		f = A
		g = c7
		h = aO
		i = P
		j = c
		k = a1
		l = b0
		n = b1
		o = ae
		p = Q
		q = ai
		r = aa
		s = b2
		t = N
		u = T
		v = U
		w = ax
		x = V
		y = af
		z = 32
		goto a
	}
	fn = rt
	goto gM
du:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b0 + 1
	j7 = b0 * 20
	rx = *(*int32)(unsafe.Add(a, uint32(b)+104))
	b3 = j7 + rx
	*(*int32)(unsafe.Add(a, uint32(b3)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b3)+12)) = b2
	*(*int32)(unsafe.Add(a, uint32(b3)+8)) = b1
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(b3))) = 95
	j8 = j7
	j9 = b3
	goto dv
dw:
	ka = *(*int32)(unsafe.Add(a, uint32(b)+108))
	rz = *(*int32)(unsafe.Add(a, uint32(b)+112))
	c8 = base.B2i32(ka < rz)
	b4 = ka
	goto dx
dy:
	kb = rA
	goto dz
dA:
	rB = m.G1
	if base.B2i32(rB == 0)|base.B2i32(e == 33) != 0 {
		goto gN
	}
	fo = c8
gO:
	rE = m.G1
	if rE == 0 {
		kh = fo
		ki = b4
		goto dE
	}
	kc = fo
	goto dB
gN:
	m.StepsLeft = d - 1
	rC = Fn1851(m, b, 136, ae, P, 0)
	a = m.M
	d = m.StepsLeft
	rD = m.G1
	if rD == 1 {
		f = A
		g = c8
		h = aO
		i = P
		j = c
		k = a1
		l = b4
		n = aP
		o = ae
		p = Q
		q = ai
		r = aa
		s = an
		t = N
		u = T
		v = U
		w = ax
		x = V
		y = af
		z = 33
		goto a
	}
	fo = rC
	goto gO
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b4 + 1
	kd = b4 * 20
	rG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	b5 = kd + rG
	ke = 0
	*(*int32)(unsafe.Add(a, uint32(b5)+16)) = ke
	*(*int32)(unsafe.Add(a, uint32(b5)+12)) = ke
	*(*int32)(unsafe.Add(a, uint32(b5)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(b5))) = 136
	kf = kd
	kg = b5
	goto dD
dF:
	rI = *(*int32)(unsafe.Add(a, uint32(aO)+32))
	ec = base.B2i32(1 < a1)
	a3 = rI
	goto dG
dH:
	if ec != 0 {
		kp = ec
		kq = aO
		kr = a1
		goto dO
	}
	if a3 == 17945713 {
		goto gP
	}
	kj = -1
gQ:
	kk = *(*int32)(unsafe.Add(a, uint32(b)+108))
	rK = *(*int32)(unsafe.Add(a, uint32(b)+112))
	c9 = base.B2i32(kk < rK)
	b6 = kk
	a4 = kj
	goto dI
gP:
	kj = 1
	goto gQ
dJ:
	kl = rL
	goto dK
dL:
	rM = m.G1
	if base.B2i32(rM == 0)|base.B2i32(e == 34) != 0 {
		goto gR
	}
	fp = c9
gS:
	rP = m.G1
	if rP == 0 {
		dc = fp
		dd = b6
		cc = a4
		aE = a3
		aF = aP
		cd = ae
		goto f
	}
	km = fp
	goto dM
gR:
	m.StepsLeft = d - 1
	rN = Fn1851(m, b, 87, P, a4, 0)
	a = m.M
	d = m.StepsLeft
	rO = m.G1
	if rO == 1 {
		f = A
		g = c9
		h = b6
		i = P
		j = c
		k = a4
		l = a3
		n = aP
		o = ae
		p = Q
		q = ai
		r = aa
		s = an
		t = N
		u = T
		v = U
		w = ax
		x = V
		y = af
		z = 34
		goto a
	}
	fp = rN
	goto gS
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b6 + 1
	kn = b6 * 20
	rR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	b7 = kn + rR
	ko = 0
	*(*int32)(unsafe.Add(a, uint32(b7)+16)) = ko
	*(*int32)(unsafe.Add(a, uint32(b7)+12)) = ko
	*(*int32)(unsafe.Add(a, uint32(b7)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(b7))) = 87
	dc = kn
	dd = b7
	cc = a4
	aE = a3
	aF = aP
	cd = ae
	goto f
dP:
	ks = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if ks == 0 {
		goto gT
	}
	ku = ks - 1
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(ku)
	rU = *(*int32)(unsafe.Add(a, uint32(N+ku&255<<2)))
	kv = rU
gU:
	rV = *(*int32)(unsafe.Add(a, uint32(A)+80))
	kw = *(*int32)(unsafe.Add(a, uint32(b)+108))
	rW = *(*int32)(unsafe.Add(a, uint32(b)+112))
	da = base.B2i32(kw < rW)
	ao = kv
	b8 = kw
	a5 = base.B2i32(a3 == 17945713)
	aQ = rV + 1
	goto dQ
gT:
	rT = *(*int32)(unsafe.Add(a, uint32(c)+48))
	kt = rT + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = kt
	kv = kt
	goto gU
dR:
	kx = rX
	goto dS
dT:
	rY = m.G1
	if base.B2i32(rY == 0)|base.B2i32(e == 35) != 0 {
		goto gV
	}
	fq = da
gW:
	r1 = m.G1
	if r1 == 0 {
		kC = fq
		kD = b8
		goto dX
	}
	ky = fq
	goto dU
gV:
	m.StepsLeft = d - 1
	rZ = Fn1851(m, b, 95, ae, aQ, ao)
	a = m.M
	d = m.StepsLeft
	r0 = m.G1
	if r0 == 1 {
		f = A
		g = da
		h = ao
		i = P
		j = c
		k = b8
		l = a5
		n = aQ
		o = ae
		p = Q
		q = ai
		r = aa
		s = an
		t = N
		u = T
		v = U
		w = ax
		x = V
		y = af
		z = 35
		goto a
	}
	fq = rZ
	goto gW
dV:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b8 + 1
	kz = b8 * 20
	r3 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	b9 = kz + r3
	*(*int32)(unsafe.Add(a, uint32(b9)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b9)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(b9)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(b9))) = 95
	kA = kz
	kB = b9
	goto dW
dY:
	if a5 != 0 {
		goto gX
	}
	kE = 108
gY:
	kF = *(*int32)(unsafe.Add(a, uint32(b)+108))
	r5 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	db = base.B2i32(kF < r5)
	ca = kF
	a6 = kE
	goto dZ
gX:
	kE = 107
	goto gY
d0:
	kG = r6
	goto d1
d2:
	r7 = m.G1
	if base.B2i32(r7 == 0)|base.B2i32(e == 36) != 0 {
		goto gZ
	}
	fr = db
g0:
	sa = m.G1
	if sa == 0 {
		kL = fr
		ft = ca
		goto d6
	}
	kH = fr
	goto d3
gZ:
	m.StepsLeft = d - 1
	r8 = Fn1851(m, b, a6, ao, P, P)
	a = m.M
	d = m.StepsLeft
	r9 = m.G1
	if r9 == 1 {
		f = A
		g = db
		h = ao
		i = P
		j = c
		k = ca
		l = a5
		n = aQ
		o = a6
		p = Q
		q = ai
		r = aa
		s = an
		t = N
		u = T
		v = U
		w = ax
		x = V
		y = af
		z = 36
		goto a
	}
	fr = r8
	goto g0
d4:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ca + 1
	kI = ca * 20
	sc = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aR = kI + sc
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(aR)+16)) = fs
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = ao
	*(*uint16)(unsafe.Add(a, uint32(aR)+2)) = uint16(fs)
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(a6)
	*(*uint8)(unsafe.Add(a, uint32(aR)+1)) = uint8(fs)
	kJ = kI
	kK = aR
	goto d5
d7:
	se = base.B2i32(ao == 0)
	if ao == 0 {
		dc = se
		dd = ao
		cc = ft
		aE = a5
		aF = aQ
		cd = a6
		goto f
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	sf = base.B2i32(7 < uint32(cb))
	if 7 < uint32(cb) {
		dc = sf
		dd = ao
		cc = cb
		aE = a5
		aF = aQ
		cd = a6
		goto f
	}
	sg = cb + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(sg)
	kM = N + cb<<2
	*(*int32)(unsafe.Add(a, uint32(kM))) = ao
	kN = kM
	kO = cb
	goto d8
d9:
	kP = *(*int32)(unsafe.Add(a, uint32(b)+108))
	si = *(*int32)(unsafe.Add(a, uint32(b)+112))
	de = base.B2i32(kP < si)
	ce = kP
	goto ea
eb:
	kQ = sj
	goto ec
ed:
	sk = m.G1
	if base.B2i32(sk == 0)|base.B2i32(e == 37) != 0 {
		goto g1
	}
	fu = de
g2:
	sn = m.G1
	if sn == 0 {
		kV = fu
		kW = ce
		goto eh
	}
	kR = fu
	goto ee
g1:
	m.StepsLeft = d - 1
	sl = Fn1851(m, b, 29, aa, af, P)
	a = m.M
	d = m.StepsLeft
	sm = m.G1
	if sm == 1 {
		f = A
		g = de
		h = ce
		i = P
		j = c
		k = cc
		l = aE
		n = aF
		o = cd
		p = Q
		q = ai
		r = aa
		s = an
		t = N
		u = T
		v = U
		w = ax
		x = V
		y = af
		z = 37
		goto a
	}
	fu = sl
	goto g2
ef:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ce + 1
	kS = ce * 20
	sp = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cf = kS + sp
	*(*int32)(unsafe.Add(a, uint32(cf)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(cf)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(cf)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(cf)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(cf))) = 29
	kT = kS
	kU = cf
	goto eg
ei:
	sr = *(*int32)(unsafe.Add(a, uint32(A)+56))
	ss = *(*int32)(unsafe.Add(a, uint32(A)+80))
	kX = *(*int32)(unsafe.Add(a, uint32(b)+108))
	st = *(*int32)(unsafe.Add(a, uint32(b)+112))
	df = base.B2i32(kX < st)
	cg = kX
	dg = sr
	aS = ss
	goto ej
ek:
	kY = su
	goto el
em:
	sv = m.G1
	if base.B2i32(sv == 0)|base.B2i32(e == 38) != 0 {
		goto g3
	}
	fv = df
g4:
	sy = m.G1
	if sy == 0 {
		k3 = fv
		k4 = cg
		goto eq
	}
	kZ = fv
	goto en
g3:
	m.StepsLeft = d - 1
	sw = Fn1851(m, b, 95, aa, aS, dg)
	a = m.M
	d = m.StepsLeft
	sx = m.G1
	if sx == 1 {
		f = A
		g = df
		h = cg
		i = P
		j = c
		k = dg
		l = aE
		n = aF
		o = aS
		p = Q
		q = ai
		r = aa
		s = an
		t = N
		u = T
		v = U
		w = ax
		x = V
		y = af
		z = 38
		goto a
	}
	fv = sw
	goto g4
eo:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cg + 1
	k0 = cg * 20
	sA = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ch = k0 + sA
	*(*int32)(unsafe.Add(a, uint32(ch)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(ch)+12)) = dg
	*(*int32)(unsafe.Add(a, uint32(ch)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(ch))) = 95
	k1 = k0
	k2 = ch
	goto ep
er:
	fw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k5 = *(*int32)(unsafe.Add(a, uint32(fw)+64))
	k6 = 0
	sC = *(*int32)(unsafe.Add(a, uint32(fw)+68))
	dh = base.B2i32(k6 <= k5+sC)
	ci = fw
	a7 = k6 - ai
	di = k5
	goto es
et:
	k7 = sD
	goto eu
ev:
	sE = m.G1
	if base.B2i32(sE == 0)|base.B2i32(e == 39) != 0 {
		goto g5
	}
g6:
	sG = m.G1
	if sG == 0 {
		la = dh
		goto ez
	}
	goto ew
g5:
	m.StepsLeft = d - 1
	Fn2430(m, ci, b, a7)
	a = m.M
	d = m.StepsLeft
	sF = m.G1
	if sF == 1 {
		f = A
		g = dh
		h = ci
		i = P
		j = c
		k = a7
		l = aE
		n = aF
		o = aS
		p = Q
		q = ai
		r = aa
		s = an
		t = N
		u = T
		v = U
		w = di
		x = V
		y = af
		z = 39
		goto a
	}
	goto g6
ex:
	sI = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	k8 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(sI+a7<<2))) = k8
	k9 = k8
	goto ey
eA:
	sK = base.B2i32(P == 0)
	if P == 0 {
		a8 = sK
		a9 = ci
		ba = P
		bb = a7
		bc = aE
		bd = aF
		be = aS
		bf = ai
		bg = aa
		bh = an
		bi = di
		bj = af
		goto c
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	lb = base.B2i32(7 < uint32(ed))
	if 7 < uint32(ed) {
		a8 = lb
		a9 = ed
		ba = P
		bb = a7
		bc = aE
		bd = aF
		be = aS
		bf = ai
		bg = aa
		bh = an
		bi = di
		bj = af
		goto c
	}
	lc = lb
	ld = ed
	goto eB
eD:
	sM = ee + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(sM)
	lo = N + ee<<2
	*(*int32)(unsafe.Add(a, uint32(lo))) = fx
	lp = lo
	goto eE
eF:
	fy = *(*int32)(unsafe.Add(a, uint32(A)+36))
	if fy != 0 {
		A = fy
		iB = a8
		iC = a9
		iD = ba
		e4 = bb
		e5 = bc
		Z = bd
		e6 = be
		e7 = bf
		e8 = bg
		Y = bh
		aq = bi
		ab = bj
		goto bW
	}
	lq = fy
	goto eG
eH:
	ef = lr
	eg = lu
	eh = c
	lK = aj
	goto eI
eJ:
	lL = sO
	goto eK
eL:
	sT = m.G1
	if base.B2i32(sT == 0)|base.B2i32(e == 40) != 0 {
		goto g7
	}
g8:
	sW = m.G1
	if sW == 0 {
		goto g9
	}
	goto eM
g7:
	m.StepsLeft = d - 1
	sU = Fn1851(m, b, 10, eh, ef, 0)
	a = m.M
	d = m.StepsLeft
	sV = m.G1
	if sV == 1 {
		f = ef
		g = ls
		h = lt
		i = eg
		j = eh
		k = lv
		l = lw
		n = lx
		o = ly
		p = lz
		q = lA
		r = lB
		s = lC
		t = lD
		u = lE
		v = lF
		w = lG
		x = lH
		y = lI
		z = 40
		goto a
	}
	goto g8
g9:
	m.StepsLeft = d
	return
eN:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eg + 1
	sY = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dj = sY + eg*20
	lM = 0
	*(*int32)(unsafe.Add(a, uint32(dj)+16)) = lM
	*(*int32)(unsafe.Add(a, uint32(dj)+12)) = lM
	*(*int32)(unsafe.Add(a, uint32(dj)+8)) = ef
	*(*int32)(unsafe.Add(a, uint32(dj)+4)) = eh
	*(*int32)(unsafe.Add(a, uint32(dj))) = 10
	goto eO
}
func Fn5384(m *base.Module, l0 int32, l1 int32) int32 {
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
	qJ = *(*int32)(unsafe.Add(a, _consts[29]))
	gj = qJ
	gk = eX
	goto cY
cZ:
	m.StepsLeft = F - 1
	Fn3962(m, gj, 16957968, gk)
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
	rn = *(*int32)(unsafe.Add(a, _consts[29]))
	e5 = rn
	goto db
dc:
	jo = 0
	m.StepsLeft = F - 1
	Fn3962(m, e5, 16964780, jo)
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
	jp = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(e4)+12)) = jp
	e6 = jp
	goto dh
di:
	jq = 0
	m.StepsLeft = F - 1
	rt = Fn4428(m, e6, jq, 32794, 1610612736, jq, 16)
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
	Fn4438(m)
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
	ry = Fn4561(m, et)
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
	r9 = *(*int32)(unsafe.Add(a, _consts[29]))
	fe = r9
	goto dw
dx:
	jA = 0
	m.StepsLeft = F - 1
	Fn3962(m, fe, 16964780, jA)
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
	jB = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(fd)+12)) = jB
	ff = jB
	goto dC
dD:
	jC = 0
	m.StepsLeft = F - 1
	sf = Fn4428(m, ff, jC, 32794, 1610612736, jC, 16)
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
	Fn4438(m)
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
	sk = Fn4561(m, ew)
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
	sG = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	ba = 1
	sH = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	sI = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	sJ = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	sK = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	sL = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	sM = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	sN = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	sO = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	sP = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	sQ = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	sR = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	sS = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	sT = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	sU = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	sV = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	sW = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	sX = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	sY = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	sZ = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	s0 = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	s1 = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	jU = 0
	s2 = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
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
	Fn5468(m, d, fl, b, e)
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
	tl = Fn5469(m, d, b, 77, 2, c)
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
	tP = Fn5469(m, d, b, 77, 2, fr)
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
	ug = *(*int32)(unsafe.Add(a, _consts[54]))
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
	Fn4436(m, de, dK)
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
	lB = Fn7914(m, 152)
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
	uN = Fn5469(m, d, cP, 76, 3, fC)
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
	vB = Fn5469(m, fI, dj, 95, 2, dN)
	a = m.M
	F = m.StepsLeft
	vC = m.G1
	if vC == 1 {
		goto eN
	}
	goto eJ
eL:
	*(*int32)(unsafe.Add(a, uint32(dj+12))) = ht
	vF = int32(*(*uint8)(unsafe.Add(a, uint32(ht)+uint32(_consts[55]))))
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
	wr = Fn5469(m, d, b, 77, 2, fN)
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
	wO = Fn5469(m, d, fS, 77, 2, fR)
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
	wV = int32(*(*uint16)(unsafe.Add(a, uint32(hU<<(uint(m0)%32))+uint32(_consts[56]))))
	m1 = Z + 24
	hV = wV + 17967968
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
	Fn4584(m, w7)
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
	Fn4584(m, w9)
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
	xE = Fn5383(m, f6, gc, -1, 27, oC, oC)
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
func Fn5439(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var au, mX, mY, mZ, m0, m1, aa, m2, m3, m4, m5, m6, m7, m8, m9, na int32
	var nb, nc, nd, ne, nf, ng, nh, ni, nj, nk, nl, nm, nn, no, hZ, dG int32
	var dH, h0, h1, h2, h3, aU, h4, h5, h6, h7, h8, h9, ia, ib, ic, id int32
	var ie, ig, ih, ii, ij, np, nq, nr, ns, nt, nu, nv, ik, nw, nx, bc int32
	var bd, il, cP, aK, dI, cQ, aL, im, ny, cR, dJ, nz, in, dK, dL, cS int32
	var cc, cT, fA, io, fB, fC, dM, dN, dO, ip, dP, fD, iq, fE, fF, fG int32
	var fH, dQ, nA, ir, dR, fI, dS, dT, nB, dU, fJ, is, nC, it, iu, cU int32
	var cV, cW, cX, cY, cZ, nD, iv, iw, ix, iy, iz, fK, fL, iA, iB, iC int32
	var iD, iE, iF, iG, nE, dV, iH, iI, iJ, iK, iL, iM, d, e, K, H int32
	var I, J, g, h, iN, ae, aE, c, aq, av, c0, O, iO, f, aF, iP int32
	var T, L, iQ, cd, nF, iR, iS, iT, nG, aP, aQ, ce, aV, nH, nI, iU int32
	var nJ, iV, dW, dX, nK, iW, fM, iX, nL, c1, iY, dY, dZ, nM, iZ, nN int32
	var i0, i1, d0, d1, c2, fN, fO, be, aW, bf, aX, nO, i2, nP, nQ, nR int32
	var nS, nT, nU, nV, d2, nW, nX, nY, nZ, n0, n1, n2, n3, i3, i4, n4 int32
	var n5, i5, n6, n7, n8, n9, oa, ob, i6, oc, od, oe, of, og, i7, oh int32
	var d3, oi, fP, i8, i9, ja, cf, jb, bS, oj, ok, jc, ol, c3, d4, om int32
	var on, jd, oo, fQ, op, oq, d5, or, os, ot, fR, ou, ov, cg, d6, ow int32
	var je, fS, ox, oy, oz, oA, oB, c4, oC, oD, oE, oF, oG, aM, fT, c5 int32
	var jf, jg, oH, oI, oJ, oK, oL, oM, oN, fU, oO, jh, ji, jj, oP, jk int32
	var fV, d7, oQ, jl, oR, oS, fW, oT, jm, oU, oV, jn, jo, jp, jq, oW int32
	var oX, oY, oZ, o0, o1, c6, o2, o3, o4, fX, o5, d8, o6, jr, fY, fZ int32
	var f0, o7, bT, ch, ci, cj, ck, cl, cm, cn, o8, c7, o9, pa, pb, co int32
	var d9, js, jt, ea, eb, ju, ec, ed, pc, pd, ee, ef, eg, pe, pf, pg int32
	var ph, eh, ei, pi, pj, jv, aY, jw, aN, c8, aZ, a0, a1, a2, pk, ej int32
	var c9, ek, pl, f1, f2, f3, pm, pn, jx, jy, jz, da, el, em, en, po int32
	var jA, pp, pq, f4, pr, f5, jB, f6, bg, f7, ps, eo, pt, jC, pu, pv int32
	var cp, pw, f8, f9, jD, ga, a3, gb, px, jE, py, pz, bU, pA, jF, gc int32
	var pB, pC, db, cq, dc, pD, jG, pE, jH, jI, pF, pG, gd, pH, ep, pI int32
	var jJ, jK, pJ, pK, jL, bV, ge, gf, gg, eq, pL, gh, jM, jN, ay, S int32
	var jO, dd, bW, U, de, df, V, at, W, pM, er, pN, es, pO, gi, gj int32
	var gk, pP, pQ, jP, jQ, jR, dg, et, eu, ev, pR, jS, pS, pT, gl, pU int32
	var jT, gm, dh, gn, gp, pV, ew, pW, jU, pX, pY, cr, pZ, gq, gr, jV int32
	var gs, a4, gt, p0, jW, p1, p2, aR, p3, jX, gu, p4, p5, cs, di, dj int32
	var p6, jY, p7, jZ, j0, p8, p9, gv, qa, ex, qb, j1, j2, qc, qd, j3 int32
	var gw, gx, ct, gy, gz, qe, j4, gA, j5, j6, j7, j8, j9, ka, kb, X int32
	var kc, gB, gC, bX, qf, kd, ey, az, qg, a5, qh, ez, qi, ke, gD, qj int32
	var kf, bY, qk, kg, eA, eB, eC, eD, ql, kh, qm, qn, cu, qo, gE, gF int32
	var eE, ki, kj, eF, eG, qp, dk, qq, kk, kl, km, kn, bh, gG, cv, cw int32
	var cx, qr, eH, qs, qt, qu, ko, qv, eI, qw, qx, qy, eJ, kp, cy, eK int32
	var dl, qz, qA, a6, eL, aG, dm, aH, qB, eM, qC, kq, qD, qE, bZ, qF int32
	var gH, gI, eN, ah, eO, qG, dn, qH, kr, qI, qJ, gJ, qK, gK, gL, qL int32
	var ks, qM, qN, kt, ku, aI, qO, gM, b0, a7, qP, kv, qQ, kw, qR, qS int32
	var cz, qT, gN, kx, b1, qU, ky, qV, qW, qX, qY, qZ, do, gO, b2, q0 int32
	var eP, q1, eQ, eR, q2, kz, kA, q3, q4, cA, q5, gP, gQ, kB, kC, q6 int32
	var eS, eT, q7, kD, kE, q8, q9, cB, ra, gR, eU, gS, eV, dp, dq, dr int32
	var ds, rb, eW, rc, kF, rd, re, cC, rf, gT, gU, kG, kH, kI, kJ, kK int32
	var kL, kM, kN, kO, kP, kQ, kR, rg, rh, kS, P, Q, af, ai, aj, ak int32
	var Y, al, dt, kT, am, N, ax, ar, kU, an, gV, R, gW, ag, aw, ao int32
	var ap, ad, ri, kV, rj, gX, rk, gY, eX, rl, eY, rm, rn, ro, rp, rq int32
	var eZ, rr, rs, rt, ru, e0, cD, kW, kX, rv, rw, rx, ry, rz, rA, rB int32
	var gZ, rC, rD, kY, e1, e2, rE, kZ, rF, rG, bi, rH, k0, k1, rI, rJ int32
	var k2, g0, g1, rK, rL, k3, rM, rN, rO, rP, k4, k5, k6, k7, rQ, rR int32
	var rS, rT, rU, rV, e3, rW, rX, rY, k8, rZ, Z, r0, e4, g2, k9, r1 int32
	var la, r2, lb, lc, ld, aS, g3, aJ, as, r3, r4, r5, e5, r6, le, r7 int32
	var g4, g5, r8, r9, du, sa, sb, sc, sd, se, sf, sg, sh, e6, si, sj int32
	var sk, sl, sm, sn, so, sp, lf, sq, sr, ss, st, su, sv, sw, lg, sx int32
	var sy, sz, sA, sB, lh, sC, g6, sD, sE, li, sF, dv, sG, lj, sH, sI int32
	var g7, sJ, g8, lk, sK, e7, sL, g9, ha, hb, sM, sN, ll, lm, ln, hc int32
	var e8, dw, e9, sO, lo, sP, sQ, hd, sR, he, hf, lp, hg, sS, fa, sT int32
	var lq, sU, sV, cE, sW, hh, hi, lr, a8, hj, hk, sX, ls, sY, sZ, b3 int32
	var s0, lt, hl, s1, s2, dx, cF, dy, s3, lu, s4, lv, lw, s5, s6, hm int32
	var s7, fb, s8, lx, ly, s9, ta, lz, cG, hn, ho, hp, tb, hq, hr, lA int32
	var lB, lC, lD, lE, hs, ht, hu, lF, a9, b4, tc, fc, td, lG, te, tf int32
	var cH, tg, hv, hw, lH, aT, hx, hy, th, lI, ti, tj, cI, tk, hz, b5 int32
	var fd, tl, lJ, tm, tn, ba, to, hA, cJ, b6, tp, fe, tq, lK, lL, tr int32
	var ts, hB, tt, hC, lM, tu, ff, tv, lN, lO, tw, tx, hD, ty, fg, dz int32
	var fh, fi, lP, fj, fk, tz, tA, fl, tB, lQ, tC, tD, tE, tF, tG, lR int32
	var tH, tI, b7, cK, tJ, tK, tL, tM, tN, tO, tP, lS, tQ, lT, tR, tS int32
	var lU, tT, tU, tV, tW, tX, tY, tZ, t0, lV, t1, t2, t3, lW, t4, hE int32
	var t5, fm, t6, lX, t7, t8, lY, b8, fn, fo, fp, fq, fr, fs, t9, hF int32
	var hG, lZ, l8, l9, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu int32
	var bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, ua, ma, mb, mc int32
	var md, me, mf, mg, mh, mi, mj, mk, ml, mm, mn, mo, mp, mq, mr, ms int32
	var mt, mu, mv, mw, mx, my, ub, mz, aA, aB, dA, bH, bI, bJ, aC, bK int32
	var cL, ft, bL, ac, b9, aO, bM, bN, bO, aD, hH, hI, bb, bP, bQ, bR int32
	var uc, fu, fv, mA, hJ, cM, cN, ud, fw, ue, hK, hL, hM, uf, ug, mB int32
	var mC, mD, mE, hN, hO, hP, hQ, uh, mF, ui, uj, dB, uk, mG, mH, mI int32
	var hR, hS, hT, ul, fx, um, mJ, un, uo, cO, up, hU, hV, mK, dC, ca int32
	var hW, uq, mL, ur, us, cb, ut, uu, mM, hX, uv, uw, dD, hY, mN, mO int32
	var ux, mP, mQ, uy, uz, dE, uA, mR, mS, fy, uB, mT, mU, uC, uD, fz int32
	var uE, mV, mW, dF, uF, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F, G, uG, uH, uI int32
	var uJ, uK, uL, ab, uM, uN, uO int32
	_, _ = nB, rL
	au = 0
	mX = m.G1
	if mX == 2 {
		goto A
	}
	hZ = l0
	dG = l1
	dH = l2
	h0 = l3
	h1 = l4
	h2 = l5
	h3 = l6
	aU = l7
	h4 = au
	h5 = au
	h6 = au
	h7 = au
	h8 = au
	h9 = au
	ia = au
	ib = au
	ic = au
	id = au
	ie = au
	ig = au
	ih = au
	ii = au
	ij = au
B:
	np = m.G1
	if np == 2 {
		goto C
	}
	ik = au
D:
	nw = m.G1
	if nw == 0 {
		goto E
	}
	ix = dG
	iy = h4
	iz = h5
	fK = h6
	fL = h7
	iA = h8
	iB = h9
	iC = ib
	iD = ic
	iE = id
	iF = ie
	iG = ih
F:
	nE = m.G1
	if nE == 0 {
		goto G
	}
	iH = iz
	iI = fK
	iJ = iA
	iK = iB
	iL = ig
	iM = iG
H:
	d = hZ
	e = ix
	K = dH
	H = h0
	I = h1
	J = h2
	g = h3
	h = aU
	iN = iy
	ae = iH
	aE = iI
	c = fL
	aq = iJ
	av = iK
	c0 = ia
	O = ik
	iO = iC
	f = iD
	aF = iE
	iP = iF
	T = iL
	L = iM
	iQ = ii
	cd = ij
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nF = m.G1
	if nF == 0 {
		goto J
	}
	aP = iN
	aQ = iO
	ce = iP
	aV = iQ
K:
	nH = m.G1
	if nH == 0 {
		goto L
	}
M:
	nI = m.G1
	if nI == 0 {
		goto N
	}
	dW = c0
	dX = ce
O:
	nK = m.G1
	if nK == 0 {
		goto P
	}
	fO = dW
	be = aF
	aW = dX
	bf = aV
	aX = cd
Q:
	nO = m.G1
	i2 = 0
	if base.B2i32(nO == i2)|base.B2i32(O == i2) != 0 {
		goto R
	}
	d3 = aP
S:
	oi = m.G1
	if oi == 0 {
		goto T
	}
	i8 = ae
	i9 = fO
U:
	ja = d3
	cf = i8
	jb = i9
	bS = aQ
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oj = m.G1
	if oj == 0 {
		goto W
	}
	c3 = ja
	d4 = jb
X:
	om = m.G1
	if base.B2i32(om == 0)|base.B2i32(O == 1) != 0 {
		goto Y
	}
	fQ = d4
Z:
	op = m.G1
	if op == 0 {
		goto aa
	}
	d5 = fQ
ab:
	or = m.G1
	if base.B2i32(or == 0)|base.B2i32(O == 2) != 0 {
		goto ac
	}
	fR = d5
ad:
	ou = m.G1
	if ou == 0 {
		goto ae
	}
	cg = c3
	d6 = fR
af:
	ow = m.G1
	if base.B2i32(ow == 0)|base.B2i32(O == 3) != 0 {
		goto ag
	}
	d8 = d6
ah:
	o6 = m.G1
	if o6 == 0 {
		goto ai
	}
	fZ = cf
	f0 = bS
aj:
	o7 = m.G1
	if o7 == 0 {
		kG = cg
		kH = fZ
		kI = aE
		kJ = aq
		kK = av
		kL = d8
		kM = f0
		kN = be
		kO = aW
		kP = T
		kQ = bf
		kR = aX
		goto ak
	}
	bT = cg
	ch = fZ
	ci = d8
	cj = f0
	ck = be
	cl = aW
	cm = bf
	cn = aX
g:
	o8 = m.G1
	if o8 != 0 {
		goto al
	}
	c7 = c + 240
am:
	o9 = m.G1
	if base.B2i32(o9 == 0)|base.B2i32(O == 4) != 0 {
		goto an
	}
ao:
	pb = m.G1
	if pb == 0 {
		jv = bT
		aY = ch
		jw = c7
		aN = ci
		c8 = cj
		aZ = ck
		a0 = cl
		a1 = cm
		a2 = cn
		goto ap
	}
	co = bT
	d9 = ch
	js = c7
	jt = ci
	ea = cj
	eb = ck
	ju = cl
	ec = cm
	ed = cn
aq:
	pc = m.G1
	if pc == 0 {
		goto ar
	}
	ee = js
	ef = jt
	eg = ju
as:
	pe = m.G1
	if base.B2i32(pe == 0)|base.B2i32(O == 5) != 0 {
		goto at
	}
au:
	pg = m.G1
	if pg == 0 {
		goto av
	}
	eh = ee
	ei = eg
aw:
	pi = m.G1
	if base.B2i32(pi == 0)|base.B2i32(O == 6) != 0 {
		goto ax
	}
ay:
	jv = co
	aY = d9
	jw = eh
	aN = ef
	c8 = ea
	aZ = eb
	a0 = ei
	a1 = ec
	a2 = ed
ap:
	pk = m.G1
	if pk == 0 {
		goto az
	}
	c9 = jv
	ek = jw
aA:
	pl = m.G1
	if pl == 0 {
		goto aB
	}
	da = ek
	el = aq
	em = av
	en = c8
aC:
	po = m.G1
	if base.B2i32(po == 0)|base.B2i32(O == 7) != 0 {
		goto aD
	}
	f4 = c9
aE:
	pr = m.G1
	if pr == 0 {
		bV = f4
		ge = da
		gf = el
		gg = em
		eq = en
		goto m
	}
	f5 = f4
	jB = da
	f6 = el
	bg = em
	f7 = en
aF:
	ps = m.G1
	if ps == 0 {
		goto aG
	}
	eo = jB
aH:
	pt = m.G1
	if base.B2i32(pt == 0)|base.B2i32(O == 8) != 0 {
		goto aI
	}
	cp = f5
aJ:
	pw = m.G1
	if pw == 0 {
		goto aK
	}
	ga = eo
	a3 = f6
	gb = f7
aL:
	px = m.G1
	if base.B2i32(px == 0)|base.B2i32(O == 9) != 0 {
		goto aM
	}
	bU = cp
aN:
	pA = m.G1
	if pA == 0 {
		goto aO
	}
	db = bU
	cq = ga
	dc = gb
aP:
	pD = m.G1
	if cq != 0 {
		goto aQ
	}
	jG = 1
aR:
	if jG != 0 {
		goto aS
	}
	ep = db
aT:
	pI = m.G1
	if base.B2i32(pI == 0)|base.B2i32(O == 11) != 0 {
		goto aU
	}
	jL = ep
aV:
	bV = jL
	ge = cq
	gf = a3
	gg = bg
	eq = dc
m:
	pL = m.G1
	if pL == 0 {
		goto aW
	}
	ay = bV
	S = aY
	jO = ge
	dd = gf
	bW = gg
	U = aN
	de = eq
	df = aZ
	V = a0
	at = a1
	W = a2
aX:
	pM = m.G1
	if pM != 0 {
		goto aY
	}
	er = base.B2i32(bW == 0)
aZ:
	pN = m.G1
	if pN == 0 {
		goto a0
	}
	es = er
a1:
	pO = m.G1
	if pO == 0 {
		goto a2
	}
	dg = es
	et = dd
	eu = de
	ev = df
a3:
	pR = m.G1
	if base.B2i32(pR == 0)|base.B2i32(O == 12) != 0 {
		goto a4
	}
	gl = bW
a5:
	pU = m.G1
	if pU == 0 {
		gw = dg
		gx = et
		ct = gl
		gy = eu
		gz = ev
		goto n
	}
	jT = dg
	gm = et
	dh = gl
	gn = eu
	gp = ev
a6:
	pV = m.G1
	if pV == 0 {
		goto a7
	}
	ew = jT
a8:
	pW = m.G1
	if base.B2i32(pW == 0)|base.B2i32(O == 13) != 0 {
		goto a9
	}
	cr = gm
ba:
	pZ = m.G1
	if pZ == 0 {
		goto bb
	}
	gs = ew
	a4 = gn
	gt = gp
bc:
	p0 = m.G1
	if base.B2i32(p0 == 0)|base.B2i32(O == 14) != 0 {
		goto bd
	}
	aR = cr
be:
	p3 = m.G1
	if p3 == 0 {
		goto bf
	}
	cs = gs
	di = dh
	dj = gt
bg:
	p6 = m.G1
	if cs != 0 {
		goto bh
	}
	jY = 1
bi:
	if jY != 0 {
		goto bj
	}
	ex = di
bk:
	qb = m.G1
	if base.B2i32(qb == 0)|base.B2i32(O == 16) != 0 {
		goto bl
	}
	j3 = ex
bm:
	gw = cs
	gx = aR
	ct = j3
	gy = a4
	gz = dj
n:
	qe = m.G1
	if qe == 0 {
		goto bn
	}
	j7 = gw
	j8 = gx
	j9 = gy
	ka = T
bo:
	kb = j7
	X = j8
	kc = ct
	gB = j9
	gC = gz
	bX = ka
bp:
	qf = m.G1
	if qf == 0 {
		goto bq
	}
	ey = kb
	az = kc
br:
	qg = m.G1
	if qg == 0 {
		goto bs
	}
	eA = ey
	eB = gB
	eC = gC
	eD = bX
bt:
	ql = m.G1
	if base.B2i32(ql == 0)|base.B2i32(O == 17) != 0 {
		goto bu
	}
	cu = ay
bv:
	qo = m.G1
	if qo == 0 {
		goto bw
	}
	eE = cu
	ki = eA
	kj = eB
	eF = eC
	eG = eD
bx:
	qp = m.G1
	if qp == 0 {
		goto by
	}
	km = ki
	kn = kj
bz:
	bh = eE
	gG = km
	cv = kn
	cw = eF
	cx = eG
bA:
	qr = m.G1
	if qr == 0 {
		goto bB
	}
	eH = gG
bC:
	qs = m.G1
	if base.B2i32(qs == 0)|base.B2i32(O == 18) != 0 {
		goto bD
	}
bE:
	qu = m.G1
	if qu == 0 {
		bj = d
		bk = e
		bl = K
		bm = H
		bn = I
		bo = J
		bp = g
		bq = h
		br = bh
		bs = S
		bt = eH
		bu = c
		bv = X
		bw = az
		bx = U
		by = O
		bz = cv
		bA = f
		bB = cw
		bC = V
		bD = cx
		bE = L
		bF = at
		bG = W
		goto b
	}
	ko = eH
bF:
	qv = m.G1
	if qv != 0 {
		goto bG
	}
	eI = 0
bH:
	qw = m.G1
	if base.B2i32(qw == 0)|base.B2i32(O == 19) != 0 {
		goto bI
	}
bJ:
	qy = m.G1
	if qy == 0 {
		bj = d
		bk = e
		bl = K
		bm = H
		bn = I
		bo = J
		bp = g
		bq = h
		br = bh
		bs = S
		bt = eI
		bu = c
		bv = X
		bw = az
		bx = U
		by = O
		bz = cv
		bA = f
		bB = cw
		bC = V
		bD = cx
		bE = L
		bF = at
		bG = W
		goto b
	}
	eJ = bh
	kp = eI
	cy = cv
	eK = cw
	dl = cx
bK:
	qz = m.G1
	if qz == 0 {
		goto bL
	}
	a6 = eJ
	eL = kp
	aG = cy
	dm = eK
	aH = dl
h:
	qB = m.G1
	if qB == 0 {
		goto bM
	}
	eM = eL
bN:
	qC = m.G1
	if base.B2i32(qC == 0)|base.B2i32(O == 20) != 0 {
		goto bO
	}
	bZ = dm
bP:
	qF = m.G1
	if qF == 0 {
		goto bQ
	}
	eN = eM
	ah = az
	eO = at
bR:
	qG = m.G1
	if qG == 0 {
		goto bS
	}
	dn = eN
bT:
	qH = m.G1
	if base.B2i32(qH == 0)|base.B2i32(O == 21) != 0 {
		goto bU
	}
	gJ = bZ
bV:
	qK = m.G1
	if qK == 0 {
		ku = dn
		aI = gJ
		goto bW
	}
	gK = dn
	gL = gJ
bX:
	qL = m.G1
	if base.B2i32(qL == 0)|base.B2i32(O == 22) != 0 {
		goto bY
	}
	kt = gL
bZ:
	ku = gK
	aI = kt
bW:
	qO = m.G1
	if qO == 0 {
		goto b0
	}
	b0 = ku
	a7 = eO
b1:
	qP = m.G1
	if b0 != 0 {
		goto b2
	}
	kv = 1
b3:
	if kv != 0 {
		goto b4
	}
	b1 = a6
b5:
	qU = m.G1
	if H != 0 {
		goto b6
	}
	ky = 1
b7:
	if ky != 0 {
		goto b8
	}
b9:
	qY = m.G1
	if base.B2i32(qY == 0)|base.B2i32(O == 25) != 0 {
		goto ca
	}
cb:
	do = b1
	gO = b0
	b2 = aG
o:
	q0 = m.G1
	if q0 != 0 {
		goto cc
	}
	eP = base.B2i32((X|aH)&1 == 0)
cd:
	q1 = m.G1
	if q1 == 0 {
		goto ce
	}
	eQ = eP
	eR = aH
cf:
	q2 = m.G1
	if base.B2i32(q2 == 0)|base.B2i32(O == 26) != 0 {
		goto cg
	}
	cA = do
ch:
	q5 = m.G1
	if q5 == 0 {
		goto ci
	}
	gQ = cA
	kB = eQ
	kC = eR
cj:
	q6 = m.G1
	if q6 == 0 {
		goto ck
	}
	eS = kB
	eT = kC
cl:
	q7 = m.G1
	if base.B2i32(q7 == 0)|base.B2i32(O == 27) != 0 {
		goto cm
	}
	cB = gQ
cn:
	ra = m.G1
	if ra == 0 {
		goto co
	}
	eU = cB
	gS = eS
	eV = ah
	dp = b2
	dq = aI
	dr = eT
	ds = a7
p:
	rb = m.G1
	if rb != 0 {
		goto cp
	}
	eW = 0
cq:
	rc = m.G1
	if base.B2i32(rc == 0)|base.B2i32(O == 28) != 0 {
		goto cr
	}
	cC = eU
cs:
	rf = m.G1
	if rf == 0 {
		goto ct
	}
	kG = cC
	kH = S
	kI = eW
	kJ = X
	kK = eV
	kL = U
	kM = dp
	kN = dq
	kO = V
	kP = dr
	kQ = ds
	kR = W
ak:
	rg = m.G1
	if rg == 0 {
		goto cu
	}
	kS = kG
cv:
	P = d
	Q = e
	af = K
	ai = H
	aj = I
	ak = J
	Y = g
	al = h
	dt = kS
	kT = kH
	am = kI
	N = c
	ax = kJ
	ar = kK
	kU = kL
	an = O
	gV = kM
	R = f
	gW = kN
	ag = kO
	aw = kP
	ao = L
	ap = kQ
	ad = kR
cw:
	ri = m.G1
	if ri == 0 {
		goto cx
	}
	gY = kT
	eX = kU
cy:
	rl = m.G1
	if base.B2i32(rl == 0)|base.B2i32(an == 29) != 0 {
		goto cz
	}
	Z = gY
cA:
	r0 = m.G1
	if r0 == 0 {
		goto cB
	}
	aS = dt
	g3 = eX
	aJ = gV
	as = gW
cC:
	r3 = m.G1
	if base.B2i32(r3 == 0)|base.B2i32(an == 30) != 0 {
		goto cD
	}
cE:
	r5 = m.G1
	if r5 == 0 {
		goto cF
	}
	e5 = g3
cG:
	r6 = m.G1
	if r6 == 0 {
		goto cH
	}
	g5 = e5
cI:
	r8 = m.G1
	if base.B2i32(r8 == 0)|base.B2i32(an == 31) != 0 {
		goto cJ
	}
cK:
	du = g5
i:
	sa = m.G1
	if base.B2i32(sa == 0)|base.B2i32(an == 32) != 0 {
		goto cL
	}
	g6 = du
cM:
	sD = m.G1
	if sD == 0 {
		goto cN
	}
	dv = g6
cO:
	sG = m.G1
	if base.B2i32(sG == 0)|base.B2i32(an == 33) != 0 {
		goto cP
	}
	g7 = aS
cQ:
	sJ = m.G1
	if sJ == 0 {
		b8 = g7
		fn = Z
		fo = ax
		fp = ar
		fq = dv
		fr = aJ
		fs = aw
		goto j
	}
	g8 = g7
	lk = dv
cR:
	sK = m.G1
	if sK != 0 {
		goto cS
	}
	e7 = base.B2i32(ax&1 == 0)
cT:
	sL = m.G1
	if sL == 0 {
		goto cU
	}
	hc = g8
	e8 = ax
	dw = e7
	e9 = aJ
cV:
	sO = m.G1
	if base.B2i32(sO == 0)|base.B2i32(an == 34) != 0 {
		goto cW
	}
	hd = hc
cX:
	sR = m.G1
	if sR == 0 {
		cG = hd
		hn = e8
		ho = dw
		hp = e9
		goto q
	}
	he = hd
	hf = e8
	lp = dw
	hg = e9
cY:
	sS = m.G1
	if sS == 0 {
		goto cZ
	}
	fa = lp
c0:
	sT = m.G1
	if base.B2i32(sT == 0)|base.B2i32(an == 35) != 0 {
		goto c1
	}
	cE = he
c2:
	sW = m.G1
	if sW == 0 {
		goto c3
	}
	a8 = hf
	hj = fa
	hk = hg
c4:
	sX = m.G1
	if base.B2i32(sX == 0)|base.B2i32(an == 36) != 0 {
		goto c5
	}
	b3 = cE
c6:
	s0 = m.G1
	if s0 == 0 {
		goto c7
	}
	dx = b3
	cF = hj
	dy = hk
c8:
	s3 = m.G1
	if cF != 0 {
		goto c9
	}
	lu = 1
da:
	if lu != 0 {
		goto db
	}
	fb = dx
dc:
	s8 = m.G1
	if base.B2i32(s8 == 0)|base.B2i32(an == 38) != 0 {
		goto dd
	}
	lz = fb
de:
	cG = lz
	hn = a8
	ho = cF
	hp = dy
q:
	tb = m.G1
	if tb == 0 {
		goto df
	}
	lB = hn
	lC = ar
	lD = ho
	lE = aw
dg:
	hs = cG
	ht = lB
	hu = lC
	lF = lD
	a9 = hp
	b4 = lE
dh:
	tc = m.G1
	if tc == 0 {
		goto di
	}
	fc = lF
dj:
	td = m.G1
	if base.B2i32(td == 0)|base.B2i32(an == 39) != 0 {
		goto dk
	}
	cH = hu
dl:
	tg = m.G1
	if tg == 0 {
		goto dm
	}
	aT = hs
	hx = ht
	hy = fc
dn:
	th = m.G1
	if base.B2i32(th == 0)|base.B2i32(an == 40) != 0 {
		goto do
	}
	cI = cH
dp:
	tk = m.G1
	if tk == 0 {
		goto dq
	}
	b5 = hx
	fd = hy
dr:
	tl = m.G1
	if base.B2i32(tl == 0)|base.B2i32(an == 41) != 0 {
		goto ds
	}
	ba = Z
dt:
	to = m.G1
	if to == 0 {
		goto du
	}
	cJ = cI
	b6 = fd
dv:
	tp = m.G1
	if tp == 0 {
		goto dw
	}
	fe = b4
dx:
	tq = m.G1
	if base.B2i32(tq == 0)|base.B2i32(an == 42) != 0 {
		goto dy
	}
	hB = aT
dz:
	tt = m.G1
	if tt == 0 {
		b8 = hB
		fn = ba
		fo = b5
		fp = cJ
		fq = b6
		fr = a9
		fs = fe
		goto j
	}
	hC = hB
	lM = fe
dA:
	tu = m.G1
	if tu != 0 {
		goto dB
	}
	ff = 1
dC:
	tv = m.G1
	if base.B2i32(tv == 0)|base.B2i32(an == 43) != 0 {
		goto dD
	}
	hD = hC
dE:
	ty = m.G1
	if ty == 0 {
		b8 = hD
		fn = ba
		fo = b5
		fp = cJ
		fq = b6
		fr = a9
		fs = ff
		goto j
	}
	fg = hD
	dz = ba
	fh = b5
	fi = cJ
	lP = b6
	fj = a9
	fk = ff
dF:
	tz = m.G1
	if tz == 0 {
		goto dG
	}
	fl = lP
dH:
	tB = m.G1
	if base.B2i32(tB == 0)|base.B2i32(an == 44) != 0 {
		goto dI
	}
	hE = fl
dJ:
	t5 = m.G1
	if t5 == 0 {
		goto dK
	}
	fm = hE
dL:
	t6 = m.G1
	if base.B2i32(t6 == 0)|base.B2i32(an == 45) != 0 {
		goto dM
	}
	lY = fg
dN:
	b8 = lY
	fn = dz
	fo = fh
	fp = fi
	fq = fm
	fr = fj
	fs = fk
j:
	t9 = m.G1
	if t9 == 0 {
		goto dO
	}
	lZ = fn
	l8 = fo
	l9 = fp
dP:
	bj = P
	bk = Q
	bl = af
	bm = ai
	bn = aj
	bo = ak
	bp = Y
	bq = al
	br = b8
	bs = lZ
	bt = am
	bu = N
	bv = l8
	bw = l9
	bx = fq
	by = an
	bz = fr
	bA = R
	bB = as
	bC = ag
	bD = fs
	bE = ao
	bF = ap
	bG = ad
b:
	ua = m.G1
	if ua != 0 {
		goto dQ
	}
	ma = 0
dR:
	mb = bj
	mc = bk
	md = bl
	me = bm
	mf = bn
	mg = bo
	mh = bp
	mi = bq
	mj = br
	mk = bs
	ml = bt
	mm = bu
	mn = bw
	mo = bx
	mp = by
	mq = bz
	mr = bA
	ms = bB
	mt = bC
	mu = bD
	mv = bE
	mw = bF
	mx = bG
	my = ma
dS:
	ub = m.G1
	if ub != 0 {
		goto dT
	}
	mz = 0
dU:
	aA = mb
	aB = mc
	dA = md
	bH = me
	bI = mf
	bJ = mg
	aC = mh
	bK = mi
	cL = mj
	ft = mk
	bL = ml
	ac = mm
	b9 = my
	aO = mz
	bM = mo
	bN = mp
	bO = mq
	aD = mr
	hH = ms
	hI = mt
	bb = mu
	bP = mv
	bQ = mw
	bR = mx
r:
	uc = m.G1
	if uc == 0 {
		goto dV
	}
	hJ = ft
	cM = hH
	cN = hI
dW:
	ud = m.G1
	if ud == 0 {
		goto dX
	}
	fw = dA
dY:
	ue = m.G1
	if ue == 0 {
		goto dZ
	}
	hN = fw
	hO = cL
	hP = hJ
	hQ = b9
d0:
	uh = m.G1
	if base.B2i32(uh == 0)|base.B2i32(bN == 46) != 0 {
		goto d1
	}
	dB = hP
d2:
	uk = m.G1
	if uk == 0 {
		goto d3
	}
	mI = hN
	hR = hO
	hS = dB
	hT = hQ
d4:
	ul = m.G1
	if ul == 0 {
		goto d5
	}
	fx = mI
d6:
	um = m.G1
	if base.B2i32(um == 0)|base.B2i32(bN == 47) != 0 {
		goto d7
	}
	cO = hS
d8:
	up = m.G1
	if up == 0 {
		goto d9
	}
	dC = fx
	ca = hR
	hW = hT
ea:
	uq = m.G1
	if base.B2i32(uq == 0)|base.B2i32(bN == 48) != 0 {
		goto eb
	}
	cb = cO
ec:
	ut = m.G1
	uu = m.G1
	if uu != 0 {
		goto ed
	}
	mM = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(mM+4))) = cb
	*(*int32)(unsafe.Add(a, uint32(cb+8))) = mM
	*(*int32)(unsafe.Add(a, uint32(ca))) = cb
	hX = *(*int32)(unsafe.Add(a, uint32(ac)+244))
	if hX != 0 {
		goto ee
	}
ef:
	dD = aO<<1 + 3
	hY = hX
	mN = base.B2i32(bb == 0)
eg:
	if mN != 0 {
		goto eh
	}
	mO = 1
ei:
	if mO != 0 {
		goto ej
	}
	fy = dD
ek:
	uB = m.G1
	if base.B2i32(uB == 0)|base.B2i32(bN == 50) != 0 {
		goto el
	}
	fz = fy
em:
	uE = m.G1
	if uE == 0 {
		goto en
	}
eo:
	dF = ac
d:
	uF = m.G1
	if uF == 0 {
		goto ep
	}
eq:
	m.StepsLeft = b
	return
A:
	mY = m.G2
	mZ = m.G2
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	*(*int32)(unsafe.Add(a, uint32(mY))) = m0 - 92
	m1 = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(m1)))
	m2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	m3 = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	m4 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	m5 = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	m6 = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	m7 = *(*int32)(unsafe.Add(a, uint32(aa)+24))
	m8 = *(*int32)(unsafe.Add(a, uint32(aa)+28))
	m9 = *(*int32)(unsafe.Add(a, uint32(aa)+32))
	na = *(*int32)(unsafe.Add(a, uint32(aa)+36))
	nb = *(*int32)(unsafe.Add(a, uint32(aa)+40))
	nc = *(*int32)(unsafe.Add(a, uint32(aa)+44))
	nd = *(*int32)(unsafe.Add(a, uint32(aa)+48))
	ne = *(*int32)(unsafe.Add(a, uint32(aa)+52))
	nf = *(*int32)(unsafe.Add(a, uint32(aa)+56))
	ng = *(*int32)(unsafe.Add(a, uint32(aa)+60))
	nh = *(*int32)(unsafe.Add(a, uint32(aa)+64))
	ni = *(*int32)(unsafe.Add(a, uint32(aa)+68))
	nj = *(*int32)(unsafe.Add(a, uint32(aa)+72))
	nk = *(*int32)(unsafe.Add(a, uint32(aa)+76))
	nl = *(*int32)(unsafe.Add(a, uint32(aa)+80))
	nm = *(*int32)(unsafe.Add(a, uint32(aa)+84))
	nn = *(*int32)(unsafe.Add(a, uint32(aa)+88))
	no = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	hZ = m2
	dG = no
	dH = m3
	h0 = m4
	h1 = m5
	h2 = m6
	h3 = m7
	aU = m8
	h4 = m9
	h5 = na
	h6 = nc
	h7 = nb
	h8 = nd
	h9 = ne
	ia = nf
	ib = ng
	ic = nh
	id = ni
	ie = nk
	ig = nj
	ih = nl
	ii = nm
	ij = nn
	goto B
a:
	uG = m.G2
	uH = *(*int32)(unsafe.Add(a, uint32(uG)))
	*(*int32)(unsafe.Add(a, uint32(uH))) = G
	uI = m.G2
	uJ = m.G2
	uK = *(*int32)(unsafe.Add(a, uint32(uJ)))
	*(*int32)(unsafe.Add(a, uint32(uI))) = uK + 4
	uL = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(uL)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = i
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(ab)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(ab)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(ab)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(ab)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(ab)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(ab)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(ab)+48)) = v
	*(*int32)(unsafe.Add(a, uint32(ab)+52)) = w
	*(*int32)(unsafe.Add(a, uint32(ab)+56)) = x
	*(*int32)(unsafe.Add(a, uint32(ab)+60)) = y
	*(*int32)(unsafe.Add(a, uint32(ab)+64)) = z
	*(*int32)(unsafe.Add(a, uint32(ab)+68)) = A
	*(*int32)(unsafe.Add(a, uint32(ab)+72)) = C
	*(*int32)(unsafe.Add(a, uint32(ab)+76)) = B
	*(*int32)(unsafe.Add(a, uint32(ab)+80)) = D
	*(*int32)(unsafe.Add(a, uint32(ab)+84)) = E
	*(*int32)(unsafe.Add(a, uint32(ab)+88)) = F
	uM = m.G2
	uN = m.G2
	uO = *(*int32)(unsafe.Add(a, uint32(uN)))
	*(*int32)(unsafe.Add(a, uint32(uM))) = uO + 92
	m.StepsLeft = b
	return
C:
	nq = m.G2
	nr = m.G2
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	*(*int32)(unsafe.Add(a, uint32(nq))) = ns - 4
	nt = m.G2
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	ik = nv
	goto D
E:
	nx = m.G0
	bc = nx - 256
	m.G0 = bc
	bd = *(*int32)(unsafe.Add(a, uint32(aU - -64)))
	il = 8
	cP = dG + il
	aK = *(*int32)(unsafe.Add(a, uint32(cP)))
	dI = *(*int32)(unsafe.Add(a, uint32(aU+60)))
	cQ = *(*int32)(unsafe.Add(a, uint32(dI+il)))
	aL = *(*int32)(unsafe.Add(a, uint32(aU+112)))
	im = cQ + aL<<2
	ny = *(*int32)(unsafe.Add(a, uint32(im)))
	if uint32(ny) <= uint32(aK) {
		goto er
	}
	fC = aL - 8
	if uint32(aL) < uint32(fC) {
		goto es
	}
	dM = fC
et:
	dN = im - 4
	dO = aL
	ip = fC
eu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(dO) <= uint32(dM) {
		fE = dN
		fF = dO
		fG = ip
		fH = dM
		goto k
	}
	dP = dO - 1
	fD = *(*int32)(unsafe.Add(a, uint32(dN)))
	iq = dN - 4
	if uint32(aK) < uint32(fD) {
		dN = iq
		dO = dP
		ip = fD
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(aU+112))) = dP
	cU = iq
	cV = dP
	cW = fD
	cX = dM
	cY = dP + bd
	cZ = cP
e:
	nD = *(*int32)(unsafe.Add(a, uint32(dG+4)))
	iv = 0
	*(*int32)(unsafe.Add(a, uint32(bc)+248)) = iv
	*(*int64)(unsafe.Add(a, uint32(bc)+240)) = 0
	*(*int32)(unsafe.Add(a, uint32(bc)+252)) = bc + 240
	iw = *(*int32)(unsafe.Add(a, uint32(dH)))
	ix = nD
	iy = cU
	iz = cV
	fK = base.B2i32(iw == iv)
	fL = bc
	iA = aK
	iB = cW
	iC = cX
	iD = cY
	iE = iw
	iF = cZ
	iG = bd
	goto F
k:
	dQ = bc + 240
	nA = *(*int32)(unsafe.Add(a, uint32(dI)))
	ir = *(*int32)(unsafe.Add(a, uint32(dI+8)))
	dR = 0
	fI = nA - 1
ev:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dS = int32(uint32(fI-dR)>>1) + dR
	dT = *(*int32)(unsafe.Add(a, uint32(ir+dS<<2)))
	if aK == dT {
		goto ew
	}
	nB = base.B2i32(uint32(dT) < uint32(aK))
	if uint32(dT) < uint32(aK) {
		goto ex
	}
	dU = dR
ey:
	if uint32(dT) < uint32(aK) {
		goto ez
	}
	fJ = dS - 1
eA:
	if uint32(dU) <= uint32(fJ) {
		dR = dU
		fI = fJ
		goto ev
	}
	is = dU - 1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = is + bd
	nC = *(*int32)(unsafe.Add(a, uint32(ir+is<<2)))
	*(*int32)(unsafe.Add(a, uint32(dQ)+4)) = aK - nC
eB:
	it = *(*int32)(unsafe.Add(a, uint32(bc)+240))
	iu = it - bd
	*(*int32)(unsafe.Add(a, uint32(aU+112))) = iu
	cU = fE
	cV = fF
	cW = fG
	cX = fH
	cY = it
	cZ = iu
	goto e
er:
	cR = aL + 1
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	if uint32(cR) < uint32(dJ) {
		goto eC
	}
eD:
	cU = cR
	cV = aL
	cW = cQ
	cX = dJ
	cY = aL + bd
	cZ = cP
	goto e
eE:
	in = aL + 9
	if uint32(in) < uint32(dJ) {
		goto eF
	}
	dK = dJ
eG:
	if uint32(dK) <= uint32(cR) {
		fE = cR
		fF = aL
		fG = cQ
		fH = dK
		goto k
	}
	dL = dK - 1
	cS = cQ + aL<<2 + 4
	cc = aL
eH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	if uint32(aK) < uint32(cT) {
		goto eI
	}
	if aK == cT {
		goto eJ
	}
	io = cS + 4
	fB = cc + 1
	if dL != fB {
		cS = io
		cc = fB
		goto eH
	}
	fE = io
	fF = fB
	fG = cT
	fH = dL
	goto k
eC:
	nz = *(*int32)(unsafe.Add(a, uint32(cQ+cR<<2)))
	if uint32(nz) <= uint32(aK) {
		goto eE
	}
	goto eD
eF:
	dK = in
	goto eG
eI:
	*(*int32)(unsafe.Add(a, uint32(aU+112))) = cc
	cU = cS
	cV = cc
	cW = cT
	cX = dL
	cY = cc + bd
	cZ = cP
	goto e
eJ:
	fA = cc + 1
	*(*int32)(unsafe.Add(a, uint32(aU+112))) = fA
	cU = cS
	cV = fA
	cW = cT
	cX = dL
	cY = fA + bd
	cZ = cP
	goto e
es:
	dM = 0
	goto et
ew:
	*(*int32)(unsafe.Add(a, uint32(dQ)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(dQ))) = bd + dS
	goto eB
ex:
	dU = dS + 1
	goto ey
ez:
	fJ = fI
	goto eA
G:
	if fK != 0 {
		dF = fL
		goto d
	}
	dV = 0
	iH = dV
	iI = dV
	iJ = 1
	iK = dV
	iL = dV
	iM = dH + 4
	goto H
J:
	iR = ae << 2
	iS = *(*int32)(unsafe.Add(a, uint32(L)))
	iT = *(*int32)(unsafe.Add(a, uint32(iR+iS)))
	nG = int32(*(*uint16)(unsafe.Add(a, uint32(iT))))
	aP = iT
	aQ = iR
	ce = nG - 8
	aV = iS
	goto K
L:
	switch ce {
	case 0:
	case 1:
		ay = aP
		S = ae
		jO = aE
		dd = aq
		bW = av
		U = c0
		de = aQ
		df = aF
		V = ce
		at = aV
		W = cd
		goto aX
	default:
		aA = d
		aB = e
		dA = K
		bH = H
		bI = I
		bJ = J
		aC = g
		bK = h
		cL = aP
		ft = ae
		bL = aE
		ac = c
		b9 = aq
		aO = av
		bM = c0
		bN = O
		bO = aQ
		aD = f
		hH = aF
		hI = ce
		bb = T
		bP = L
		bQ = aV
		bR = cd
		goto r
	}
	goto M
N:
	if H != 0 {
		co = aP
		d9 = ae
		js = aE
		jt = c0
		ea = aQ
		eb = aF
		ju = ce
		ec = aV
		ed = cd
		goto aq
	}
	iU = 2
	nJ = int32(*(*uint8)(unsafe.Add(a, uint32(aP+iU))))
	iV = 0
	dW = iV
	dX = base.B2i32(nJ&iU == iV)
	goto O
P:
	if dX != 0 {
		bT = aP
		ch = ae
		ci = dW
		cj = aQ
		ck = aF
		cl = dX
		cm = aV
		cn = cd
		goto g
	}
	iW = 0
	fM = base.B2i32(av == iW) & aq
	iX = aE ^ 1
	if iX&base.B2i32(uint32(ae+2048) < uint32(aF)) == iW {
		goto eK
	}
eL:
	c1 = 1
	iY = ae + c1
	if uint32(aF) <= uint32(iY) {
		d0 = iY
		d1 = aV
		c2 = c1
		goto s
	}
	dY = aV + ae<<2 + 4
	dZ = c1
eM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nM = *(*int32)(unsafe.Add(a, uint32(dY)))
	iZ = 2
	nN = int32(*(*uint8)(unsafe.Add(a, uint32(nM+iZ))))
	if nN&iZ == 0 {
		goto eN
	}
	i0 = dY + 4
	i1 = dZ + 1
	if i1+(ae-aF) != 0 {
		dY = i0
		dZ = i1
		goto eM
	}
	d0 = aF
	d1 = i0
	c2 = aF - ae
s:
	fN = (fM ^ -1) & base.B2i32(uint32(c2) < 2048)
	if fN != 0 {
		bT = aP
		ch = ae
		ci = c1
		cj = aQ
		ck = fN
		cl = d0
		cm = d1
		cn = c2
		goto g
	}
	fO = c1
	be = fN
	aW = d0
	bf = d1
	aX = c2
	goto Q
eK:
	nL = base.B2i32(fM == 0)
	if fM == 0 {
		bT = aP
		ch = ae
		ci = dW
		cj = aQ
		ck = aF
		cl = nL
		cm = aV
		cn = iX
		goto g
	}
	goto eL
eN:
	d0 = ae + dZ
	d1 = dY
	c2 = dZ
	goto s
R:
	nP = m.G1
	if nP == 2 {
		goto eO
	}
	d2 = aX
eP:
	nW = m.G1
	nX = m.G1
	if nX == 2 {
		goto eQ
	}
	i3 = 0
eR:
	if base.B2i32(nW == 0)|base.B2i32(i3 == 0) != 0 {
		goto eS
	}
	i5 = d2
eT:
	n6 = m.G1
	if n6 == 0 {
		goto eU
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	oh = m.G1
	if oh == 1 {
		i = d
		j = e
		k = K
		l = H
		n = I
		o = J
		p = g
		q = h
		r = aP
		s = ae
		t = aE
		u = c
		v = aq
		w = av
		x = fO
		y = aQ
		z = f
		A = be
		B = aW
		C = T
		D = L
		E = bf
		F = aX
		G = 0
		goto a
	}
	d3 = i7
	goto S
eO:
	nQ = m.G2
	nR = m.G2
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	*(*int32)(unsafe.Add(a, uint32(nQ))) = nS - 4
	nT = m.G2
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	d2 = nV
	goto eP
eV:
	n7 = m.G2
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	*(*int32)(unsafe.Add(a, uint32(n8))) = i4
	n9 = m.G2
	oa = m.G2
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	i6 = 4
	*(*int32)(unsafe.Add(a, uint32(n9))) = ob + i6
	oc = m.G2
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	*(*int32)(unsafe.Add(a, uint32(od))) = d2
	oe = m.G2
	of = m.G2
	og = *(*int32)(unsafe.Add(a, uint32(of)))
	*(*int32)(unsafe.Add(a, uint32(oe))) = og + i6
	i7 = 0
	goto t
eQ:
	nY = m.G2
	nZ = m.G2
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	*(*int32)(unsafe.Add(a, uint32(nY))) = n0 - 4
	n1 = m.G2
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)))
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	i3 = n3
	goto eR
eS:
	i4 = 0
	m.StepsLeft = b - 1
	n4 = Fn3032(m, i4, d2)
	a = m.M
	b = m.StepsLeft
	n5 = m.G1
	if n5 == 1 {
		goto eV
	}
	i5 = n4
	goto eT
eU:
	i7 = i5
	goto t
T:
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = d3
	fP = base.B2i32(uint32(ae) < uint32(aW))
	if fP != 0 {
		i8 = aW - ae
		i9 = fP
		goto U
	}
	P = d
	Q = e
	af = K
	ai = H
	aj = I
	ak = J
	Y = g
	al = h
	dt = d3
	kT = ae
	am = aE
	N = c
	ax = aq
	ar = av
	kU = fP
	an = O
	gV = aQ
	R = f
	gW = be
	ag = ae
	aw = T
	ao = L
	ap = bf
	ad = aX
	goto cw
W:
	ok = *(*int32)(unsafe.Add(a, uint32(L)))
	jc = *(*int32)(unsafe.Add(a, uint32(bS+ok)))
	ol = *(*int32)(unsafe.Add(a, uint32(jc+16)))
	c3 = jc
	d4 = ol
	goto X
Y:
	m.StepsLeft = b - 1
	on = Fn5438(m, d, d4, h)
	a = m.M
	b = m.StepsLeft
	jd = 1
	oo = m.G1
	if oo == jd {
		i = d
		j = e
		k = K
		l = H
		n = I
		o = J
		p = g
		q = h
		r = c3
		s = cf
		t = aE
		u = c
		v = aq
		w = av
		x = d4
		y = bS
		z = f
		A = be
		B = aW
		C = T
		D = L
		E = bf
		F = aX
		G = jd
		goto a
	}
	fQ = on
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = fQ
	oq = *(*int32)(unsafe.Add(a, uint32(c3+20)))
	d5 = oq
	goto ab
ac:
	m.StepsLeft = b - 1
	os = Fn5438(m, d, d5, h)
	a = m.M
	b = m.StepsLeft
	ot = m.G1
	if ot == 1 {
		i = d
		j = e
		k = K
		l = H
		n = I
		o = J
		p = g
		q = h
		r = c3
		s = cf
		t = aE
		u = c
		v = aq
		w = av
		x = d5
		y = bS
		z = f
		A = be
		B = aW
		C = T
		D = L
		E = bf
		F = aX
		G = 2
		goto a
	}
	fR = os
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = fR
	ov = *(*int32)(unsafe.Add(a, uint32(c)+236))
	cg = c + 228
	d6 = ov
	goto af
ag:
	je = 2
	fS = 0
	ox = m.G1
	if ox == je {
		goto eW
	}
	aM = d6
	fT = cg
	c5 = je
	jf = fS
	jg = fS
eX:
	oH = m.G1
	if oH == 2 {
		goto eY
	}
	fU = fS
eZ:
	oO = m.G1
	if oO == 0 {
		goto e0
	}
	fV = jf
	d7 = jg
e1:
	oQ = m.G1
	jl = 0
	if base.B2i32(oQ == jl)|base.B2i32(fU == jl) != 0 {
		goto e2
	}
	fW = fV
e3:
	oT = m.G1
	if base.B2i32(oT == 0)|base.B2i32(fU == 1) != 0 {
		goto e4
	}
e5:
	oV = m.G1
	if oV == 0 {
		goto e6
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	o5 = m.G1
	if o5 == 1 {
		i = d
		j = e
		k = K
		l = H
		n = I
		o = J
		p = g
		q = h
		r = cg
		s = cf
		t = aE
		u = c
		v = aq
		w = av
		x = d6
		y = bS
		z = f
		A = be
		B = aW
		C = T
		D = L
		E = bf
		F = aX
		G = 3
		goto a
	}
	d8 = fX
	goto ah
eW:
	oy = m.G2
	oz = m.G2
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	*(*int32)(unsafe.Add(a, uint32(oy))) = oA - 20
	oB = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(oB)))
	oC = *(*int32)(unsafe.Add(a, uint32(c4)))
	oD = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	oE = *(*int32)(unsafe.Add(a, uint32(c4)+8))
	oF = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	oG = *(*int32)(unsafe.Add(a, uint32(c4)+16))
	aM = oC
	fT = oD
	c5 = oE
	jf = oG
	jg = oF
	goto eX
u:
	oW = m.G2
	oX = *(*int32)(unsafe.Add(a, uint32(oW)))
	*(*int32)(unsafe.Add(a, uint32(oX))) = jq
	oY = m.G2
	oZ = m.G2
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	*(*int32)(unsafe.Add(a, uint32(oY))) = o0 + 4
	o1 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(o1)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = aM
	*(*int32)(unsafe.Add(a, uint32(c6)+4)) = fT
	*(*int32)(unsafe.Add(a, uint32(c6)+8)) = c5
	*(*int32)(unsafe.Add(a, uint32(c6)+12)) = d7
	*(*int32)(unsafe.Add(a, uint32(c6)+16)) = jp
	o2 = m.G2
	o3 = m.G2
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	*(*int32)(unsafe.Add(a, uint32(o2))) = o4 + 20
	fX = 0
	goto l
eY:
	oI = m.G2
	oJ = m.G2
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	*(*int32)(unsafe.Add(a, uint32(oI))) = oK - 4
	oL = m.G2
	oM = *(*int32)(unsafe.Add(a, uint32(oL)))
	oN = *(*int32)(unsafe.Add(a, uint32(oM)))
	fU = oN
	goto eZ
e0:
	jh = *(*int32)(unsafe.Add(a, uint32(aM)))
	ji = 0
	jj = base.B2i32(jh&8192 == ji)
	if jj == ji {
		goto e7
	}
	oP = *(*int32)(unsafe.Add(a, uint32(aM+12)))
	jk = oP
e8:
	fV = jj
	d7 = jk
	goto e1
e7:
	jk = int32(uint32(jh)>>15) & 127
	goto e8
e2:
	m.StepsLeft = b - 1
	oR = Fn3047(m, aM, c5)
	a = m.M
	b = m.StepsLeft
	oS = m.G1
	if oS == 1 {
		jp = fV
		jq = 0
		goto u
	}
	fW = oR
	goto e3
e4:
	m.StepsLeft = b - 1
	Fn3036(m, aM, d7, c5, fT, fW)
	a = m.M
	b = m.StepsLeft
	jm = 1
	oU = m.G1
	if oU == jm {
		jp = fW
		jq = jm
		goto u
	}
	goto e5
e6:
	jn = c5 + d7
	jo = *(*int32)(unsafe.Add(a, uint32(aM)))
	if jo&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(aM+12))) = jn
		fX = aM
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = jo&-4161537 | jn<<15
	fX = aM
	goto l
ai:
	jr = bS + 4
	fY = cf - 1
	if fY != 0 {
		ja = cg
		cf = fY
		jb = d8
		bS = jr
		goto V
	}
	fZ = fY
	f0 = jr
	goto aj
al:
	c7 = aE
	goto am
an:
	m.StepsLeft = b - 1
	Fn5413(m, d, bT, c7, 0, h)
	a = m.M
	b = m.StepsLeft
	pa = m.G1
	if pa == 1 {
		i = d
		j = e
		k = K
		l = H
		n = I
		o = J
		p = g
		q = h
		r = bT
		s = ch
		t = c7
		u = c
		v = aq
		w = av
		x = ci
		y = cj
		z = f
		A = ck
		B = cl
		C = T
		D = L
		E = cm
		F = cn
		G = 4
		goto a
	}
	goto ao
ar:
	pd = *(*int32)(unsafe.Add(a, uint32(co+16)))
	ee = pd
	ef = 0
	eg = c + 240
	goto as
at:
	m.StepsLeft = b - 1
	Fn5573(m, d, ee, H, I, eg, h, 0)
	a = m.M
	b = m.StepsLeft
	pf = m.G1
	if pf == 1 {
		i = d
		j = e
		k = K
		l = H
		n = I
		o = J
		p = g
		q = h
		r = co
		s = d9
		t = ee
		u = c
		v = aq
		w = av
		x = ef
		y = ea
		z = f
		A = eb
		B = eg
		C = T
		D = L
		E = ec
		F = ed
		G = 5
		goto a
	}
	goto au
av:
	ph = *(*int32)(unsafe.Add(a, uint32(co+20)))
	eh = ph
	ei = c + 240
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn5573(m, d, eh, H, I, ei, h, 0)
	a = m.M
	b = m.StepsLeft
	pj = m.G1
	if pj == 1 {
		i = d
		j = e
		k = K
		l = H
		n = I
		o = J
		p = g
		q = h
		r = co
		s = d9
		t = eh
		u = c
		v = aq
		w = av
		x = ef
		y = ea
		z = f
		A = eb
		B = ei
		C = T
		D = L
		E = ec
		F = ed
		G = 6
		goto a
	}
	goto ay
az:
	ej = av + 2
	if !(ej < 256) {
		c9 = ej
		ek = base.B2i32(aq&1 == 0)
		goto aA
	}
	aA = d
	aB = e
	dA = K
	bH = H
	bI = I
	bJ = J
	aC = g
	bK = h
	cL = ej
	ft = aY
	bL = aN
	ac = c
	b9 = aq
	aO = ej
	bM = aN
	bN = O
	bO = c8
	aD = f
	hH = aZ
	hI = a0
	bb = T
	bP = L
	bQ = a1
	bR = a2
	goto r
aB:
	if ek != 0 {
		f5 = c9
		jB = ek
		f6 = aq
		bg = av
		f7 = c8
		goto aF
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+244))
	if f1 != 0 {
		goto e9
	}
	jx = aq
	jy = c8
fa:
	jz = 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c9<<(uint(jz)%32) | jz
	da = c + 32
	el = jx
	em = f1
	en = jy
	goto aC
e9:
	f2 = g + 12
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f3+4))) = f1
	pm = *(*int32)(unsafe.Add(a, uint32(c)+252))
	*(*int32)(unsafe.Add(a, uint32(f2))) = pm
	pn = *(*int32)(unsafe.Add(a, uint32(c)+244))
	*(*int32)(unsafe.Add(a, uint32(pn+8))) = f3
	jx = f2
	jy = f3
	goto fa
aD:
	jA = 1
	m.StepsLeft = b - 1
	pp = Fn5386(m, d, f, e, 26, jA, da)
	a = m.M
	b = m.StepsLeft
	pq = m.G1
	if pq == jA {
		i = d
		j = e
		k = K
		l = H
		n = I
		o = J
		p = g
		q = h
		r = c9
		s = aY
		t = da
		u = c
		v = el
		w = em
		x = aN
		y = en
		z = f
		A = aZ
		B = a0
		C = T
		D = L
		E = a1
		F = a2
		G = 7
		goto a
	}
	f4 = pp
	goto aE
aG:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 3
	eo = c + 48
	goto aH
aI:
	jC = 1
	m.StepsLeft = b - 1
	pu = Fn5386(m, d, f, e, 16, jC, eo)
	a = m.M
	b = m.StepsLeft
	pv = m.G1
	if pv == jC {
		i = d
		j = e
		k = K
		l = H
		n = I
		o = J
		p = g
		q = h
		r = f5
		s = aY
		t = eo
		u = c
		v = f6
		w = bg
		x = aN
		y = f7
		z = f
		A = aZ
		B = a0
		C = T
		D = L
		E = a1
		F = a2
		G = 8
		goto a
	}
	cp = pu
	goto aJ
aK:
	f8 = g + 12
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(cp+8))) = f9
	*(*int32)(unsafe.Add(a, uint32(f8))) = cp
	jD = f9 + 4
	*(*int32)(unsafe.Add(a, uint32(jD))) = cp
	ga = jD
	a3 = f8
	gb = f9
	goto aL
aM:
	jE = 0
	m.StepsLeft = b - 1
	py = Fn5383(m, d, f, e, 57, jE, jE)
	a = m.M
	b = m.StepsLeft
	pz = m.G1
	if pz == 1 {
		i = d
		j = e
		k = K
		l = H
		n = I
		o = J
		p = g
		q = h
		r = cp
		s = aY
		t = ga
		u = c
		v = a3
		w = bg
		x = aN
		y = gb
		z = f
		A = aZ
		B = a0
		C = T
		D = L
		E = a1
		F = a2
		G = 9
		goto a
	}
	bU = py
	goto aN
aO:
	jF = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(jF+4))) = bU
	*(*int32)(unsafe.Add(a, uint32(bU+8))) = jF
	*(*int32)(unsafe.Add(a, uint32(a3))) = bU
	gc = *(*int32)(unsafe.Add(a, uint32(c)+244))
	if gc != 0 {
		goto fb
	}
fc:
	db = bg<<1 + 7
	cq = base.B2i32(T == 0)
	dc = gc
	goto aP
fb:
	*(*int32)(unsafe.Add(a, uint32(bU+4))) = gc
	pB = *(*int32)(unsafe.Add(a, uint32(c)+252))
	*(*int32)(unsafe.Add(a, uint32(a3))) = pB
	pC = *(*int32)(unsafe.Add(a, uint32(c)+244))
	*(*int32)(unsafe.Add(a, uint32(pC+8))) = bU
	goto fc
aQ:
	jG = pD
	goto aR
aS:
	pE = m.G1
	if base.B2i32(pE == 0)|base.B2i32(O == 10) != 0 {
		goto fd
	}
	gd = db
fe:
	pH = m.G1
	if pH == 0 {
		bV = gd
		ge = cq
		gf = a3
		gg = bg
		eq = dc
		goto m
	}
	ep = gd
	goto aT
fd:
	jH = 0
	jI = 1
	m.StepsLeft = b - 1
	pF = Fn5424(m, d, f, e, 169, db, jH, jI, jH)
	a = m.M
	b = m.StepsLeft
	pG = m.G1
	if pG == jI {
		i = d
		j = e
		k = K
		l = H
		n = I
		o = J
		p = g
		q = h
		r = db
		s = aY
		t = cq
		u = c
		v = a3
		w = bg
		x = aN
		y = dc
		z = f
		A = aZ
		B = a0
		C = T
		D = L
		E = a1
		F = a2
		G = 10
		goto a
	}
	gd = pF
	goto fe
aU:
	jJ = 0
	jK = 1
	m.StepsLeft = b - 1
	pJ = Fn5424(m, d, f, e, 168, ep, jJ, jK, jJ)
	a = m.M
	b = m.StepsLeft
	pK = m.G1
	if pK == jK {
		i = d
		j = e
		k = K
		l = H
		n = I
		o = J
		p = g
		q = h
		r = ep
		s = aY
		t = cq
		u = c
		v = a3
		w = bg
		x = aN
		y = dc
		z = f
		A = aZ
		B = a0
		C = T
		D = L
		E = a1
		F = a2
		G = 11
		goto a
	}
	jL = pJ
	goto aV
aW:
	gh = g + 12
	jM = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(jM+4))) = bV
	*(*int32)(unsafe.Add(a, uint32(bV+8))) = jM
	*(*int32)(unsafe.Add(a, uint32(gh))) = bV
	jN = 0
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = jN
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = c + 240
	mb = d
	mc = e
	md = K
	me = H
	mf = I
	mg = J
	mh = g
	mi = h
	mj = bV
	mk = aY
	ml = aN
	mm = c
	mn = gh
	mo = aN
	mp = O
	mq = eq
	mr = f
	ms = aZ
	mt = a0
	mu = 1
	mv = L
	mw = a1
	mx = a2
	my = jN
	goto dS
aY:
	er = jO
	goto aZ
a0:
	if er != 0 {
		kb = er
		X = dd
		kc = bW
		gB = de
		gC = df
		bX = T
		goto bp
	}
	es = base.B2i32(dd&1 == 0)
	goto a1
a2:
	if es != 0 {
		jT = es
		gm = dd
		dh = bW
		gn = de
		gp = df
		goto a6
	}
	gi = *(*int32)(unsafe.Add(a, uint32(c)+244))
	if gi != 0 {
		goto ff
	}
	jP = de
	jQ = df
fg:
	jR = 1
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = bW<<(uint(jR)%32) | jR
	dg = c + 208
	et = gi
	eu = jP
	ev = jQ
	goto a3
ff:
	gj = g + 12
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gk+4))) = gi
	pP = *(*int32)(unsafe.Add(a, uint32(c)+252))
	*(*int32)(unsafe.Add(a, uint32(gj))) = pP
	pQ = *(*int32)(unsafe.Add(a, uint32(c)+244))
	*(*int32)(unsafe.Add(a, uint32(pQ+8))) = gk
	jP = gj
	jQ = gk
	goto fg
a4:
	jS = 1
	m.StepsLeft = b - 1
	pS = Fn5386(m, d, f, e, 26, jS, dg)
	a = m.M
	b = m.StepsLeft
	pT = m.G1
	if pT == jS {
		i = d
		j = e
		k = K
		l = H
		n = I
		o = J
		p = g
		q = h
		r = ay
		s = S
		t = dg
		u = c
		v = et
		w = bW
		x = U
		y = eu
		z = f
		A = ev
		B = V
		C = T
		D = L
		E = at
		F = W
		G = 12
		goto a
	}
	gl = pS
	goto a5
a7:
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = 3
	ew = c + 224
	goto a8
a9:
	jU = 1
	m.StepsLeft = b - 1
	pX = Fn5386(m, d, f, e, 16, jU, ew)
	a = m.M
	b = m.StepsLeft
	pY = m.G1
	if pY == jU {
		i = d
		j = e
		k = K
		l = H
		n = I
		o = J
		p = g
		q = h
		r = ay
		s = S
		t = ew
		u = c
		v = gm
		w = dh
		x = U
		y = gn
		z = f
		A = gp
		B = V
		C = T
		D = L
		E = at
		F = W
		G = 13
		goto a
	}
	cr = pX
	goto ba
bb:
	gq = g + 12
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(cr+8))) = gr
	*(*int32)(unsafe.Add(a, uint32(gq))) = cr
	jV = gr + 4
	*(*int32)(unsafe.Add(a, uint32(jV))) = cr
	gs = jV
	a4 = gq
	gt = gr
	goto bc
bd:
	jW = 0
	m.StepsLeft = b - 1
	p1 = Fn5383(m, d, f, e, 57, jW, jW)
	a = m.M
	b = m.StepsLeft
	p2 = m.G1
	if p2 == 1 {
		i = d
		j = e
		k = K
		l = H
		n = I
		o = J
		p = g
		q = h
		r = ay
		s = S
		t = gs
		u = c
		v = cr
		w = dh
		x = U
		y = a4
		z = f
		A = gt
		B = V
		C = T
		D = L
		E = at
		F = W
		G = 14
		goto a
	}
	aR = p1
	goto be
bf:
	jX = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(jX+4))) = aR
	*(*int32)(unsafe.Add(a, uint32(aR+8))) = jX
	*(*int32)(unsafe.Add(a, uint32(a4))) = aR
	gu = *(*int32)(unsafe.Add(a, uint32(c)+244))
	if gu != 0 {
		goto fh
	}
fi:
	cs = base.B2i32(T == 0)
	di = dh<<1 + 3
	dj = gu
	goto bg
fh:
	*(*int32)(unsafe.Add(a, uint32(aR+4))) = gu
	p4 = *(*int32)(unsafe.Add(a, uint32(c)+252))
	*(*int32)(unsafe.Add(a, uint32(a4))) = p4
	p5 = *(*int32)(unsafe.Add(a, uint32(c)+244))
	*(*int32)(unsafe.Add(a, uint32(p5+8))) = aR
	goto fi
bh:
	jY = p6
	goto bi
bj:
	p7 = m.G1
	if base.B2i32(p7 == 0)|base.B2i32(O == 15) != 0 {
		goto fj
	}
	gv = di
fk:
	qa = m.G1
	if qa == 0 {
		gw = cs
		gx = aR
		ct = gv
		gy = a4
		gz = dj
		goto n
	}
	ex = gv
	goto bk
fj:
	jZ = 0
	j0 = 1
	m.StepsLeft = b - 1
	p8 = Fn5424(m, d, f, e, 169, di, jZ, j0, jZ)
	a = m.M
	b = m.StepsLeft
	p9 = m.G1
	if p9 == j0 {
		i = d
		j = e
		k = K
		l = H
		n = I
		o = J
		p = g
		q = h
		r = ay
		s = S
		t = cs
		u = c
		v = aR
		w = di
		x = U
		y = a4
		z = f
		A = dj
		B = V
		C = T
		D = L
		E = at
		F = W
		G = 15
		goto a
	}
	gv = p8
	goto fk
bl:
	j1 = 0
	j2 = 1
	m.StepsLeft = b - 1
	qc = Fn5424(m, d, f, e, 168, ex, j1, j2, j1)
	a = m.M
	b = m.StepsLeft
	qd = m.G1
	if qd == j2 {
		i = d
		j = e
		k = K
		l = H
		n = I
		o = J
		p = g
		q = h
		r = ay
		s = S
		t = cs
		u = c
		v = aR
		w = ex
		x = U
		y = a4
		z = f
		A = dj
		B = V
		C = T
		D = L
		E = at
		F = W
		G = 16
		goto a
	}
	j3 = qc
	goto bm
bn:
	j4 = g + 12
	gA = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(gA+4))) = ct
	*(*int32)(unsafe.Add(a, uint32(ct+8))) = gA
	*(*int32)(unsafe.Add(a, uint32(j4))) = ct
	j5 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = j5
	j6 = c + 240
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = j6
	j7 = j6
	j8 = j5
	j9 = gA
	ka = 1
	goto bo
bq:
	kd = *(*int32)(unsafe.Add(a, uint32(ay+16)))
	ey = base.B2i32(kd == 0)
	az = kd
	goto br
bs:
	if ey != 0 {
		eE = ay
		ki = ey
		kj = gB
		eF = gC
		eG = bX
		goto bx
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(az))))
	if a5 == 66 {
		goto fl
	}
fm:
	ez = base.B2i32(a5 == 108)
	if J == 0 {
		bY = ez
		goto f
	}
	qi = *(*int32)(unsafe.Add(a, uint32(K)))
	if X&base.B2i32(S == qi-1) == 0 {
		bY = ez
		goto f
	}
	ke = base.B2i32(a5 != 108)
	if a5 != 108 {
		bh = ay
		gG = ke
		cv = ez
		cw = a5
		cx = bX
		goto bA
	}
	eU = ay
	gS = ke
	eV = az
	dp = ez
	dq = a5
	dr = bX
	ds = at
	goto p
f:
	qk = base.B2i32(X&bY != 1)
	if X&bY != 1 {
		eJ = ay
		kp = qk
		cy = bY
		eK = a5
		dl = bX
		goto bK
	}
	kg = 1
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = kg
	eA = c + 192
	eB = bY
	eC = a5
	eD = kg
	goto bt
fn:
	gD = 1
	if J == 0 {
		bY = gD
		goto f
	}
	qj = *(*int32)(unsafe.Add(a, uint32(K)))
	kf = X & base.B2i32(S == qj-1)
	if kf != 0 {
		eU = ay
		gS = kf
		eV = az
		dp = gD
		dq = a5
		dr = bX
		ds = at
		goto p
	}
	bY = gD
	goto f
fl:
	qh = *(*int32)(unsafe.Add(a, uint32(az+24)))
	if qh == 0 {
		goto fn
	}
	goto fm
bu:
	kh = 1
	m.StepsLeft = b - 1
	qm = Fn5386(m, d, f, e, 26, kh, eA)
	a = m.M
	b = m.StepsLeft
	qn = m.G1
	if qn == kh {
		i = d
		j = e
		k = K
		l = H
		n = I
		o = J
		p = g
		q = h
		r = ay
		s = S
		t = eA
		u = c
		v = X
		w = az
		x = U
		y = eB
		z = f
		A = eC
		B = V
		C = eD
		D = L
		E = at
		F = W
		G = 17
		goto a
	}
	cu = qm
	goto bv
bw:
	gE = g + 12
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(cu+8))) = gF
	*(*int32)(unsafe.Add(a, uint32(gE))) = cu
	*(*int32)(unsafe.Add(a, uint32(gF+4))) = cu
	bj = d
	bk = e
	bl = K
	bm = H
	bn = I
	bo = J
	bp = g
	bq = h
	br = cu
	bs = S
	bt = 0
	bu = c
	bv = gF
	bw = gE
	bx = U
	by = O
	bz = eB
	bA = f
	bB = eC
	bC = V
	bD = eD
	bE = L
	bF = at
	bG = W
	goto b
by:
	dk = 0
	qq = base.B2i32(J == dk)
	if J == dk {
		a6 = eE
		eL = qq
		aG = dk
		dm = eF
		aH = eG
		goto h
	}
	kk = *(*int32)(unsafe.Add(a, uint32(K)))
	kl = base.B2i32(X&base.B2i32(S == kk-1) == 0)
	if X&base.B2i32(S == kk-1) == 0 {
		a6 = eE
		eL = kl
		aG = dk
		dm = eF
		aH = eG
		goto h
	}
	km = kl
	kn = dk
	goto bz
bB:
	if H != 0 {
		ko = gG
		goto bF
	}
	eH = 0
	goto bC
bD:
	m.StepsLeft = b - 1
	Fn5413(m, d, bh, g, 0, h)
	a = m.M
	b = m.StepsLeft
	qt = m.G1
	if qt == 1 {
		i = d
		j = e
		k = K
		l = H
		n = I
		o = J
		p = g
		q = h
		r = bh
		s = S
		t = eH
		u = c
		v = X
		w = az
		x = U
		y = cv
		z = f
		A = cw
		B = V
		C = cx
		D = L
		E = at
		F = W
		G = 18
		goto a
	}
	goto bE
bG:
	eI = ko
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn5573(m, d, bh, H, I, g, h, 0)
	a = m.M
	b = m.StepsLeft
	qx = m.G1
	if qx == 1 {
		i = d
		j = e
		k = K
		l = H
		n = I
		o = J
		p = g
		q = h
		r = bh
		s = S
		t = eI
		u = c
		v = X
		w = az
		x = U
		y = cv
		z = f
		A = cw
		B = V
		C = cx
		D = L
		E = at
		F = W
		G = 19
		goto a
	}
	goto bJ
bL:
	qA = base.B2i32(cy&dl == 0)
	if cy&dl == 0 {
		a6 = eJ
		eL = qA
		aG = cy
		dm = eK
		aH = dl
		goto h
	}
	bj = d
	bk = e
	bl = K
	bm = H
	bn = I
	bo = J
	bp = g
	bq = h
	br = eJ
	bs = S
	bt = 0
	bu = c
	bv = X
	bw = az
	bx = U
	by = O
	bz = cy
	bA = f
	bB = eK
	bC = V
	bD = 1
	bE = L
	bF = at
	bG = W
	goto b
bM:
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = 3
	eM = c + 176
	goto bN
bO:
	kq = 1
	m.StepsLeft = b - 1
	qD = Fn5386(m, d, f, e, 16, kq, eM)
	a = m.M
	b = m.StepsLeft
	qE = m.G1
	if qE == kq {
		i = d
		j = e
		k = K
		l = H
		n = I
		o = J
		p = g
		q = h
		r = a6
		s = S
		t = eM
		u = c
		v = X
		w = az
		x = U
		y = aG
		z = f
		A = dm
		B = V
		C = aH
		D = L
		E = at
		F = W
		G = 20
		goto a
	}
	bZ = qD
	goto bP
bQ:
	gH = g + 12
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(bZ+8))) = gI
	*(*int32)(unsafe.Add(a, uint32(gH))) = bZ
	*(*int32)(unsafe.Add(a, uint32(gI+4))) = bZ
	eN = base.B2i32(X&1 == 0)
	ah = gH
	eO = gI
	goto bR
bS:
	if eN != 0 {
		gK = eN
		gL = bZ
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 1
	dn = c + 160
	goto bT
bU:
	kr = 1
	m.StepsLeft = b - 1
	qI = Fn5386(m, d, f, e, 26, kr, dn)
	a = m.M
	b = m.StepsLeft
	qJ = m.G1
	if qJ == kr {
		i = d
		j = e
		k = K
		l = H
		n = I
		o = J
		p = g
		q = h
		r = a6
		s = S
		t = dn
		u = c
		v = X
		w = ah
		x = U
		y = aG
		z = f
		A = bZ
		B = V
		C = aH
		D = L
		E = eO
		F = W
		G = 21
		goto a
	}
	gJ = qI
	goto bV
bY:
	ks = 0
	m.StepsLeft = b - 1
	qM = Fn5383(m, d, f, e, 57, ks, ks)
	a = m.M
	b = m.StepsLeft
	qN = m.G1
	if qN == 1 {
		i = d
		j = e
		k = K
		l = H
		n = I
		o = J
		p = g
		q = h
		r = a6
		s = S
		t = gK
		u = c
		v = X
		w = ah
		x = U
		y = aG
		z = f
		A = gL
		B = V
		C = aH
		D = L
		E = eO
		F = W
		G = 22
		goto a
	}
	kt = qM
	goto bZ
b0:
	gM = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(aI+8))) = gM
	*(*int32)(unsafe.Add(a, uint32(ah))) = aI
	*(*int32)(unsafe.Add(a, uint32(gM+4))) = aI
	b0 = base.B2i32(aG == 0)
	a7 = gM
	goto b1
b2:
	kv = qP
	goto b3
b4:
	qQ = m.G1
	if base.B2i32(qQ == 0)|base.B2i32(O == 23) != 0 {
		goto fo
	}
	cz = a6
fp:
	qT = m.G1
	if qT == 0 {
		goto fq
	}
	b1 = cz
	goto b5
fo:
	kw = 0
	m.StepsLeft = b - 1
	qR = Fn5383(m, d, f, e, 14, kw, kw)
	a = m.M
	b = m.StepsLeft
	qS = m.G1
	if qS == 1 {
		i = d
		j = e
		k = K
		l = H
		n = I
		o = J
		p = g
		q = h
		r = a6
		s = S
		t = b0
		u = c
		v = X
		w = ah
		x = U
		y = aG
		z = f
		A = aI
		B = V
		C = aH
		D = L
		E = a7
		F = W
		G = 23
		goto a
	}
	cz = qR
	goto fp
fq:
	gN = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(cz+8))) = gN
	*(*int32)(unsafe.Add(a, uint32(ah))) = cz
	kx = gN + 4
	*(*int32)(unsafe.Add(a, uint32(kx))) = cz
	do = cz
	gO = kx
	b2 = gN
	goto o
b6:
	ky = qU
	goto b7
b8:
	qV = m.G1
	if base.B2i32(qV == 0)|base.B2i32(O == 24) != 0 {
		goto fr
	}
fs:
	qX = m.G1
	if qX == 0 {
		do = b1
		gO = b0
		b2 = aG
		goto o
	}
	goto b9
fr:
	m.StepsLeft = b - 1
	Fn5413(m, d, b1, g, 0, h)
	a = m.M
	b = m.StepsLeft
	qW = m.G1
	if qW == 1 {
		i = d
		j = e
		k = K
		l = H
		n = I
		o = J
		p = g
		q = h
		r = b1
		s = S
		t = b0
		u = c
		v = X
		w = ah
		x = U
		y = aG
		z = f
		A = aI
		B = V
		C = aH
		D = L
		E = a7
		F = W
		G = 24
		goto a
	}
	goto fs
ca:
	m.StepsLeft = b - 1
	Fn5573(m, d, b1, H, I, g, h, 0)
	a = m.M
	b = m.StepsLeft
	qZ = m.G1
	if qZ == 1 {
		i = d
		j = e
		k = K
		l = H
		n = I
		o = J
		p = g
		q = h
		r = b1
		s = S
		t = b0
		u = c
		v = X
		w = ah
		x = U
		y = aG
		z = f
		A = aI
		B = V
		C = aH
		D = L
		E = a7
		F = W
		G = 25
		goto a
	}
	goto cb
cc:
	eP = gO
	goto cd
ce:
	if eP != 0 {
		gQ = do
		kB = eP
		kC = aH
		goto cj
	}
	eQ = 0
	eR = 1
	goto cf
cg:
	kz = 0
	kA = 1
	m.StepsLeft = b - 1
	q3 = Fn5424(m, d, f, e, 171, 5, kz, kA, kz)
	a = m.M
	b = m.StepsLeft
	q4 = m.G1
	if q4 == kA {
		i = d
		j = e
		k = K
		l = H
		n = I
		o = J
		p = g
		q = h
		r = do
		s = S
		t = eQ
		u = c
		v = X
		w = ah
		x = U
		y = b2
		z = f
		A = aI
		B = V
		C = eR
		D = L
		E = a7
		F = W
		G = 26
		goto a
	}
	cA = q3
	goto ch
ci:
	gP = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(cA+8))) = gP
	*(*int32)(unsafe.Add(a, uint32(ah))) = cA
	*(*int32)(unsafe.Add(a, uint32(gP+4))) = cA
	bj = d
	bk = e
	bl = K
	bm = H
	bn = I
	bo = J
	bp = g
	bq = h
	br = cA
	bs = S
	bt = eQ
	bu = c
	bv = gP
	bw = ah
	bx = U
	by = O
	bz = b2
	bA = f
	bB = aI
	bC = V
	bD = eR
	bE = L
	bF = a7
	bG = W
	goto b
ck:
	eS = 0
	eT = 1
	goto cl
cm:
	kD = 0
	kE = 1
	m.StepsLeft = b - 1
	q8 = Fn5424(m, d, f, e, 170, 5, kD, kE, kD)
	a = m.M
	b = m.StepsLeft
	q9 = m.G1
	if q9 == kE {
		i = d
		j = e
		k = K
		l = H
		n = I
		o = J
		p = g
		q = h
		r = gQ
		s = S
		t = eS
		u = c
		v = X
		w = ah
		x = U
		y = b2
		z = f
		A = aI
		B = V
		C = eT
		D = L
		E = a7
		F = W
		G = 27
		goto a
	}
	cB = q8
	goto cn
co:
	gR = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(cB+8))) = gR
	*(*int32)(unsafe.Add(a, uint32(ah))) = cB
	*(*int32)(unsafe.Add(a, uint32(gR+4))) = cB
	bj = d
	bk = e
	bl = K
	bm = H
	bn = I
	bo = J
	bp = g
	bq = h
	br = cB
	bs = S
	bt = eS
	bu = c
	bv = gR
	bw = ah
	bx = U
	by = O
	bz = b2
	bA = f
	bB = aI
	bC = V
	bD = eT
	bE = L
	bF = a7
	bG = W
	goto b
cp:
	eW = gS
	goto cq
cr:
	kF = 0
	m.StepsLeft = b - 1
	rd = Fn5383(m, d, f, e, 14, kF, kF)
	a = m.M
	b = m.StepsLeft
	re = m.G1
	if re == 1 {
		i = d
		j = e
		k = K
		l = H
		n = I
		o = J
		p = g
		q = h
		r = eU
		s = S
		t = eW
		u = c
		v = X
		w = eV
		x = U
		y = dp
		z = f
		A = dq
		B = V
		C = dr
		D = L
		E = ds
		F = W
		G = 28
		goto a
	}
	cC = rd
	goto cs
ct:
	gT = g + 12
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(cC+8))) = gU
	*(*int32)(unsafe.Add(a, uint32(gT))) = cC
	*(*int32)(unsafe.Add(a, uint32(gU+4))) = cC
	bj = d
	bk = e
	bl = K
	bm = H
	bn = I
	bo = J
	bp = g
	bq = h
	br = cC
	bs = S
	bt = eW
	bu = c
	bv = gU
	bw = gT
	bx = U
	by = O
	bz = dp
	bA = f
	bB = dq
	bC = V
	bD = dr
	bE = L
	bF = ds
	bG = W
	goto b
cu:
	rh = *(*int32)(unsafe.Add(a, uint32(c)+236))
	kS = rh
	goto cv
cx:
	kV = *(*int32)(unsafe.Add(a, uint32(dt)))
	if kV&8192 != 0 {
		goto ft
	}
	rj = *(*int32)(unsafe.Add(a, uint32(dt+12)))
	gX = rj
fu:
	rk = base.I32_div_s(gX, int32(2))
	gY = gX
	eX = rk
	goto cy
ft:
	gX = int32(uint32(kV)>>15) & 127
	goto fu
cz:
	eY = 0
	rm = m.G1
	if rm == 2 {
		goto fv
	}
	e0 = eY
	cD = eX
	kW = eY
	kX = eY
fw:
	rv = m.G1
	if rv == 2 {
		goto fx
	}
	gZ = eY
fy:
	rC = m.G1
	if rC == 0 {
		goto fz
	}
	e1 = kW
	e2 = kX
fA:
	rE = m.G1
	kZ = 0
	if base.B2i32(rE == kZ)|base.B2i32(gZ == kZ) != 0 {
		goto fB
	}
	bi = e0
fC:
	rH = m.G1
	if rH == 0 {
		goto fD
	}
	k1 = e1
fE:
	rI = m.G1
	if rI == 0 {
		goto fF
	}
	g0 = k1
	g1 = e2
fG:
	rK = m.G1
	if base.B2i32(rK == 0)|base.B2i32(gZ == 1) != 0 {
		goto fH
	}
fI:
	rN = m.G1
	if rN == 0 {
		goto fJ
	}
v:
	rP = m.G1
	if rP == 0 {
		goto fK
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	rZ = m.G1
	if rZ == 1 {
		i = P
		j = Q
		k = af
		l = ai
		n = aj
		o = ak
		p = Y
		q = al
		r = dt
		s = gY
		t = am
		u = N
		v = ax
		w = ar
		x = eX
		y = gV
		z = R
		A = gW
		B = ag
		C = aw
		D = ao
		E = ap
		F = ad
		G = 29
		goto a
	}
	Z = k8
	goto cA
fv:
	rn = m.G2
	ro = m.G2
	rp = *(*int32)(unsafe.Add(a, uint32(ro)))
	*(*int32)(unsafe.Add(a, uint32(rn))) = rp - 16
	rq = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(rq)))
	rr = *(*int32)(unsafe.Add(a, uint32(eZ)))
	rs = *(*int32)(unsafe.Add(a, uint32(eZ)+8))
	rt = *(*int32)(unsafe.Add(a, uint32(eZ)+12))
	ru = *(*int32)(unsafe.Add(a, uint32(eZ)+4))
	e0 = rr
	cD = ru
	kW = rs
	kX = rt
	goto fw
x:
	rQ = m.G2
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)))
	*(*int32)(unsafe.Add(a, uint32(rR))) = k7
	rS = m.G2
	rT = m.G2
	rU = *(*int32)(unsafe.Add(a, uint32(rT)))
	*(*int32)(unsafe.Add(a, uint32(rS))) = rU + 4
	rV = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(rV)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = k4
	*(*int32)(unsafe.Add(a, uint32(e3)+4)) = cD
	*(*int32)(unsafe.Add(a, uint32(e3)+8)) = k5
	*(*int32)(unsafe.Add(a, uint32(e3)+12)) = k6
	rW = m.G2
	rX = m.G2
	rY = *(*int32)(unsafe.Add(a, uint32(rX)))
	*(*int32)(unsafe.Add(a, uint32(rW))) = rY + 16
	k8 = 0
	goto w
fx:
	rw = m.G2
	rx = m.G2
	ry = *(*int32)(unsafe.Add(a, uint32(rx)))
	*(*int32)(unsafe.Add(a, uint32(rw))) = ry - 4
	rz = m.G2
	rA = *(*int32)(unsafe.Add(a, uint32(rz)))
	rB = *(*int32)(unsafe.Add(a, uint32(rA)))
	gZ = rB
	goto fy
fz:
	rD = base.B2i32(uint32(cD) < 5)
	if uint32(cD) < 5 {
		goto fL
	}
	kY = 40
fM:
	e1 = kY
	e2 = rD
	goto fA
fL:
	kY = cD<<3 + 20
	goto fM
fB:
	m.StepsLeft = b - 1
	rF = Fn4432(m, e0, 8, e1)
	a = m.M
	b = m.StepsLeft
	rG = m.G1
	if rG == 1 {
		k4 = e0
		k5 = e1
		k6 = e2
		k7 = 0
		goto x
	}
	bi = rF
	goto fC
fD:
	k0 = bi + 12
	*(*int64)(unsafe.Add(a, uint32(k0))) = 2
	k1 = k0
	goto fE
fF:
	if e2 != 0 {
		goto v
	}
	rJ = *(*int32)(unsafe.Add(a, uint32(bi)))
	if rJ&16777216 != 0 {
		goto fN
	}
	k2 = 17962144
fO:
	g0 = k2
	g1 = bi + 16
	goto fG
fN:
	k2 = 17962032
	goto fO
fH:
	m.StepsLeft = b - 1
	rL = Fn7419(m, g1, g0, cD)
	a = m.M
	b = m.StepsLeft
	k3 = 1
	rM = m.G1
	if rM == k3 {
		k4 = bi
		k5 = g0
		k6 = g1
		k7 = k3
		goto x
	}
	goto fI
fJ:
	rO = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = rO | 32768
	goto v
fK:
	k8 = bi
	goto w
cB:
	e4 = *(*int32)(unsafe.Add(a, uint32(N)+236))
	g2 = *(*int32)(unsafe.Add(a, uint32(e4)))
	if g2&8192 != 0 {
		goto fP
	}
	r1 = *(*int32)(unsafe.Add(a, uint32(e4+20)))
	la = e4 + 12
	r2 = *(*int32)(unsafe.Add(a, uint32(la)))
	lb = la
	lc = r1
	ld = r2
fQ:
	aS = ld
	g3 = lb
	aJ = lc
	as = g2
	goto cC
fP:
	k9 = int32(uint32(g2) >> 15)
	lb = k9
	lc = e4 + 12
	ld = k9 & 127
	goto fQ
cD:
	m.StepsLeft = b - 1
	Fn4769(m, aS, aJ, Z)
	a = m.M
	b = m.StepsLeft
	r4 = m.G1
	if r4 == 1 {
		i = P
		j = Q
		k = af
		l = ai
		n = aj
		o = ak
		p = Y
		q = al
		r = aS
		s = Z
		t = am
		u = N
		v = ax
		w = ar
		x = g3
		y = aJ
		z = R
		A = as
		B = ag
		C = aw
		D = ao
		E = ap
		F = ad
		G = 30
		goto a
	}
	goto cE
cF:
	*(*int32)(unsafe.Add(a, uint32(N)+228)) = N + 236
	e5 = base.B2i32(Z == 0)
	goto cG
cH:
	if e5 != 0 {
		du = e5
		goto i
	}
	le = Z & 3
	if le != 0 {
		du = le
		goto i
	}
	r7 = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+1)))
	g4 = r7 & 8
	if g4 != 0 {
		du = g4
		goto i
	}
	g5 = g4
	goto cI
cJ:
	m.StepsLeft = b - 1
	Fn8400(m, Z)
	a = m.M
	b = m.StepsLeft
	r9 = m.G1
	if r9 == 1 {
		i = P
		j = Q
		k = af
		l = ai
		n = aj
		o = ak
		p = Y
		q = al
		r = aS
		s = Z
		t = am
		u = N
		v = ax
		w = ar
		x = g5
		y = aJ
		z = R
		A = as
		B = ag
		C = aw
		D = ao
		E = ap
		F = ad
		G = 31
		goto a
	}
	goto cK
cL:
	sb = m.G1
	if sb == 2 {
		goto fR
	}
	e6 = Z
fS:
	si = m.G1
	sj = m.G1
	if sj == 2 {
		goto fT
	}
	lf = 0
fU:
	if base.B2i32(si == 0)|base.B2i32(lf == 0) != 0 {
		goto fV
	}
fW:
	sr = m.G1
	if sr == 0 {
		goto fX
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	sC = m.G1
	if sC == 1 {
		i = P
		j = Q
		k = af
		l = ai
		n = aj
		o = ak
		p = Y
		q = al
		r = aS
		s = Z
		t = am
		u = N
		v = ax
		w = ar
		x = du
		y = aJ
		z = R
		A = as
		B = ag
		C = aw
		D = ao
		E = ap
		F = ad
		G = 32
		goto a
	}
	g6 = lh
	goto cM
fR:
	sc = m.G2
	sd = m.G2
	se = *(*int32)(unsafe.Add(a, uint32(sd)))
	*(*int32)(unsafe.Add(a, uint32(sc))) = se - 4
	sf = m.G2
	sg = *(*int32)(unsafe.Add(a, uint32(sf)))
	sh = *(*int32)(unsafe.Add(a, uint32(sg)))
	e6 = sh
	goto fS
fY:
	ss = m.G2
	st = *(*int32)(unsafe.Add(a, uint32(ss)))
	*(*int32)(unsafe.Add(a, uint32(st))) = 0
	su = m.G2
	sv = m.G2
	sw = *(*int32)(unsafe.Add(a, uint32(sv)))
	lg = 4
	*(*int32)(unsafe.Add(a, uint32(su))) = sw + lg
	sx = m.G2
	sy = *(*int32)(unsafe.Add(a, uint32(sx)))
	*(*int32)(unsafe.Add(a, uint32(sy))) = e6
	sz = m.G2
	sA = m.G2
	sB = *(*int32)(unsafe.Add(a, uint32(sA)))
	*(*int32)(unsafe.Add(a, uint32(sz))) = sB + lg
	lh = 0
	goto y
fT:
	sk = m.G2
	sl = m.G2
	sm = *(*int32)(unsafe.Add(a, uint32(sl)))
	*(*int32)(unsafe.Add(a, uint32(sk))) = sm - 4
	sn = m.G2
	so = *(*int32)(unsafe.Add(a, uint32(sn)))
	sp = *(*int32)(unsafe.Add(a, uint32(so)))
	lf = sp
	goto fU
fV:
	m.StepsLeft = b - 1
	Fn6599(m, e6)
	a = m.M
	b = m.StepsLeft
	sq = m.G1
	if sq == 1 {
		goto fY
	}
	goto fW
fX:
	lh = e6
	goto y
cN:
	if ar != 0 {
		g8 = aS
		lk = g6
		goto cR
	}
	sE = base.B2i32(ax&1 == 0)
	if ax&1 == 0 {
		hs = aS
		ht = ax
		hu = ar
		lF = sE
		a9 = aJ
		b4 = aw
		goto dh
	}
	li = *(*int32)(unsafe.Add(a, uint32(af)))
	sF = base.B2i32(ad != li)
	if ad != li {
		fg = aS
		dz = Z
		fh = ax
		fi = ar
		lP = sF
		fj = aJ
		fk = aw
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(N)+64)) = Z
	dv = N - -64
	goto cO
cP:
	lj = 1
	m.StepsLeft = b - 1
	sH = Fn5386(m, P, R, Q, 48, lj, dv)
	a = m.M
	b = m.StepsLeft
	sI = m.G1
	if sI == lj {
		i = P
		j = Q
		k = af
		l = ai
		n = aj
		o = ak
		p = Y
		q = al
		r = aS
		s = Z
		t = am
		u = N
		v = ax
		w = ar
		x = dv
		y = aJ
		z = R
		A = as
		B = ag
		C = aw
		D = ao
		E = ap
		F = ad
		G = 33
		goto a
	}
	g7 = sH
	goto cQ
cS:
	e7 = lk
	goto cT
cU:
	if e7 != 0 {
		he = g8
		hf = ax
		lp = e7
		hg = aJ
		goto cY
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(N)+244))
	if g9 != 0 {
		goto fZ
	}
	ll = ax
	lm = aJ
f0:
	ln = 1
	*(*int32)(unsafe.Add(a, uint32(N)+128)) = ar<<(uint(ln)%32) | ln
	hc = g9
	e8 = ll
	dw = N + 128
	e9 = lm
	goto cV
fZ:
	ha = Y + 12
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(hb+4))) = g9
	sM = *(*int32)(unsafe.Add(a, uint32(N)+252))
	*(*int32)(unsafe.Add(a, uint32(ha))) = sM
	sN = *(*int32)(unsafe.Add(a, uint32(N)+244))
	*(*int32)(unsafe.Add(a, uint32(sN+8))) = hb
	ll = ha
	lm = hb
	goto f0
cW:
	lo = 1
	m.StepsLeft = b - 1
	sP = Fn5386(m, P, R, Q, 26, lo, dw)
	a = m.M
	b = m.StepsLeft
	sQ = m.G1
	if sQ == lo {
		i = P
		j = Q
		k = af
		l = ai
		n = aj
		o = ak
		p = Y
		q = al
		r = hc
		s = Z
		t = am
		u = N
		v = e8
		w = ar
		x = dw
		y = e9
		z = R
		A = as
		B = ag
		C = aw
		D = ao
		E = ap
		F = ad
		G = 34
		goto a
	}
	hd = sP
	goto cX
cZ:
	*(*int32)(unsafe.Add(a, uint32(N)+144)) = 3
	fa = N + 144
	goto c0
c1:
	lq = 1
	m.StepsLeft = b - 1
	sU = Fn5386(m, P, R, Q, 16, lq, fa)
	a = m.M
	b = m.StepsLeft
	sV = m.G1
	if sV == lq {
		i = P
		j = Q
		k = af
		l = ai
		n = aj
		o = ak
		p = Y
		q = al
		r = he
		s = Z
		t = am
		u = N
		v = hf
		w = ar
		x = fa
		y = hg
		z = R
		A = as
		B = ag
		C = aw
		D = ao
		E = ap
		F = ad
		G = 35
		goto a
	}
	cE = sU
	goto c2
c3:
	hh = Y + 12
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(cE+8))) = hi
	*(*int32)(unsafe.Add(a, uint32(hh))) = cE
	lr = hi + 4
	*(*int32)(unsafe.Add(a, uint32(lr))) = cE
	a8 = hh
	hj = lr
	hk = hi
	goto c4
c5:
	ls = 0
	m.StepsLeft = b - 1
	sY = Fn5383(m, P, R, Q, 57, ls, ls)
	a = m.M
	b = m.StepsLeft
	sZ = m.G1
	if sZ == 1 {
		i = P
		j = Q
		k = af
		l = ai
		n = aj
		o = ak
		p = Y
		q = al
		r = cE
		s = Z
		t = am
		u = N
		v = a8
		w = ar
		x = hj
		y = hk
		z = R
		A = as
		B = ag
		C = aw
		D = ao
		E = ap
		F = ad
		G = 36
		goto a
	}
	b3 = sY
	goto c6
c7:
	lt = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(lt+4))) = b3
	*(*int32)(unsafe.Add(a, uint32(b3+8))) = lt
	*(*int32)(unsafe.Add(a, uint32(a8))) = b3
	hl = *(*int32)(unsafe.Add(a, uint32(N)+244))
	if hl != 0 {
		goto f1
	}
f2:
	dx = ar<<1 + 3
	cF = base.B2i32(aw == 0)
	dy = hl
	goto c8
f1:
	*(*int32)(unsafe.Add(a, uint32(b3+4))) = hl
	s1 = *(*int32)(unsafe.Add(a, uint32(N)+252))
	*(*int32)(unsafe.Add(a, uint32(a8))) = s1
	s2 = *(*int32)(unsafe.Add(a, uint32(N)+244))
	*(*int32)(unsafe.Add(a, uint32(s2+8))) = b3
	goto f2
c9:
	lu = s3
	goto da
db:
	s4 = m.G1
	if base.B2i32(s4 == 0)|base.B2i32(an == 37) != 0 {
		goto f3
	}
	hm = dx
f4:
	s7 = m.G1
	if s7 == 0 {
		cG = hm
		hn = a8
		ho = cF
		hp = dy
		goto q
	}
	fb = hm
	goto dc
f3:
	lv = 0
	lw = 1
	m.StepsLeft = b - 1
	s5 = Fn5424(m, P, R, Q, 169, dx, lv, lw, lv)
	a = m.M
	b = m.StepsLeft
	s6 = m.G1
	if s6 == lw {
		i = P
		j = Q
		k = af
		l = ai
		n = aj
		o = ak
		p = Y
		q = al
		r = dx
		s = Z
		t = am
		u = N
		v = a8
		w = ar
		x = cF
		y = dy
		z = R
		A = as
		B = ag
		C = aw
		D = ao
		E = ap
		F = ad
		G = 37
		goto a
	}
	hm = s5
	goto f4
dd:
	lx = 0
	ly = 1
	m.StepsLeft = b - 1
	s9 = Fn5424(m, P, R, Q, 168, fb, lx, ly, lx)
	a = m.M
	b = m.StepsLeft
	ta = m.G1
	if ta == ly {
		i = P
		j = Q
		k = af
		l = ai
		n = aj
		o = ak
		p = Y
		q = al
		r = fb
		s = Z
		t = am
		u = N
		v = a8
		w = ar
		x = cF
		y = dy
		z = R
		A = as
		B = ag
		C = aw
		D = ao
		E = ap
		F = ad
		G = 38
		goto a
	}
	lz = s9
	goto de
df:
	hq = Y + 12
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hr+4))) = cG
	*(*int32)(unsafe.Add(a, uint32(cG+8))) = hr
	*(*int32)(unsafe.Add(a, uint32(hq))) = cG
	*(*int32)(unsafe.Add(a, uint32(N)+244)) = 0
	lA = N + 240
	*(*int32)(unsafe.Add(a, uint32(N)+252)) = lA
	lB = hr
	lC = hq
	lD = lA
	lE = 1
	goto dg
di:
	*(*int32)(unsafe.Add(a, uint32(N)+112)) = 3
	fc = N + 112
	goto dj
dk:
	lG = 1
	m.StepsLeft = b - 1
	te = Fn5386(m, P, R, Q, 16, lG, fc)
	a = m.M
	b = m.StepsLeft
	tf = m.G1
	if tf == lG {
		i = P
		j = Q
		k = af
		l = ai
		n = aj
		o = ak
		p = Y
		q = al
		r = hs
		s = Z
		t = am
		u = N
		v = ht
		w = hu
		x = fc
		y = a9
		z = R
		A = as
		B = ag
		C = b4
		D = ao
		E = ap
		F = ad
		G = 39
		goto a
	}
	cH = te
	goto dl
dm:
	hv = Y + 12
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(cH+8))) = hw
	*(*int32)(unsafe.Add(a, uint32(hv))) = cH
	lH = hw + 4
	*(*int32)(unsafe.Add(a, uint32(lH))) = cH
	aT = hv
	hx = hw
	hy = lH
	goto dn
do:
	lI = 0
	m.StepsLeft = b - 1
	ti = Fn5383(m, P, R, Q, 57, lI, lI)
	a = m.M
	b = m.StepsLeft
	tj = m.G1
	if tj == 1 {
		i = P
		j = Q
		k = af
		l = ai
		n = aj
		o = ak
		p = Y
		q = al
		r = aT
		s = Z
		t = am
		u = N
		v = hx
		w = cH
		x = hy
		y = a9
		z = R
		A = as
		B = ag
		C = b4
		D = ao
		E = ap
		F = ad
		G = 40
		goto a
	}
	cI = ti
	goto dp
dq:
	hz = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(cI+8))) = hz
	*(*int32)(unsafe.Add(a, uint32(aT))) = cI
	*(*int32)(unsafe.Add(a, uint32(hz+4))) = cI
	*(*int32)(unsafe.Add(a, uint32(N)+96)) = Z
	b5 = hz
	fd = N + 96
	goto dr
ds:
	lJ = 1
	m.StepsLeft = b - 1
	tm = Fn5386(m, P, R, Q, 7, lJ, fd)
	a = m.M
	b = m.StepsLeft
	tn = m.G1
	if tn == lJ {
		i = P
		j = Q
		k = af
		l = ai
		n = aj
		o = ak
		p = Y
		q = al
		r = aT
		s = Z
		t = am
		u = N
		v = b5
		w = cI
		x = fd
		y = a9
		z = R
		A = as
		B = ag
		C = b4
		D = ao
		E = ap
		F = ad
		G = 41
		goto a
	}
	ba = tm
	goto dt
du:
	hA = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(ba+8))) = hA
	*(*int32)(unsafe.Add(a, uint32(aT))) = ba
	*(*int32)(unsafe.Add(a, uint32(hA+4))) = ba
	cJ = hA
	b6 = base.B2i32(b4 == 0)
	goto dv
dw:
	if b6 != 0 {
		hC = aT
		lM = b4
		goto dA
	}
	fe = 1
	goto dx
dy:
	lK = 0
	lL = 1
	m.StepsLeft = b - 1
	tr = Fn5424(m, P, R, Q, 171, 5, lK, lL, lK)
	a = m.M
	b = m.StepsLeft
	ts = m.G1
	if ts == lL {
		i = P
		j = Q
		k = af
		l = ai
		n = aj
		o = ak
		p = Y
		q = al
		r = aT
		s = ba
		t = am
		u = N
		v = b5
		w = cJ
		x = b6
		y = a9
		z = R
		A = as
		B = ag
		C = fe
		D = ao
		E = ap
		F = ad
		G = 42
		goto a
	}
	hB = tr
	goto dz
dB:
	ff = lM
	goto dC
dD:
	lN = 0
	lO = 1
	m.StepsLeft = b - 1
	tw = Fn5424(m, P, R, Q, 170, 5, lN, lO, lN)
	a = m.M
	b = m.StepsLeft
	tx = m.G1
	if tx == lO {
		i = P
		j = Q
		k = af
		l = ai
		n = aj
		o = ak
		p = Y
		q = al
		r = hC
		s = ba
		t = am
		u = N
		v = b5
		w = cJ
		x = b6
		y = a9
		z = R
		A = as
		B = ag
		C = ff
		D = ao
		E = ap
		F = ad
		G = 43
		goto a
	}
	hD = tw
	goto dE
dG:
	tA = *(*int32)(unsafe.Add(a, _consts[57]))
	fl = tA
	goto dH
dI:
	lQ = 0
	tC = m.G1
	if tC == 2 {
		goto f5
	}
	b7 = dz
	cK = fl
f6:
	tJ = m.G1
	if tJ == 2 {
		goto f7
	}
	lS = lQ
f8:
	tQ = m.G1
	if tQ != 0 {
		goto f9
	}
	lT = base.B2i32(b7 == 0)
ga:
	tR = m.G1
	if tR == 0 {
		goto gb
	}
gc:
	tS = m.G1
	lU = 0
	if base.B2i32(tS == lU)|base.B2i32(lS == lU) != 0 {
		goto gd
	}
c:
	tU = m.G1
	if tU == 0 {
		goto ge
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	t4 = m.G1
	if t4 == 1 {
		i = P
		j = Q
		k = af
		l = ai
		n = aj
		o = ak
		p = Y
		q = al
		r = fg
		s = dz
		t = am
		u = N
		v = fh
		w = fi
		x = fl
		y = fj
		z = R
		A = as
		B = ag
		C = fk
		D = ao
		E = ap
		F = ad
		G = 44
		goto a
	}
	hE = lW
	goto dJ
f5:
	tD = m.G2
	tE = m.G2
	tF = *(*int32)(unsafe.Add(a, uint32(tE)))
	*(*int32)(unsafe.Add(a, uint32(tD))) = tF - 8
	tG = m.G2
	lR = *(*int32)(unsafe.Add(a, uint32(tG)))
	tH = *(*int32)(unsafe.Add(a, uint32(lR)))
	tI = *(*int32)(unsafe.Add(a, uint32(lR)+4))
	b7 = tH
	cK = tI
	goto f6
gf:
	tV = m.G2
	tW = *(*int32)(unsafe.Add(a, uint32(tV)))
	*(*int32)(unsafe.Add(a, uint32(tW))) = 0
	tX = m.G2
	tY = m.G2
	tZ = *(*int32)(unsafe.Add(a, uint32(tY)))
	*(*int32)(unsafe.Add(a, uint32(tX))) = tZ + 4
	t0 = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(t0)))
	*(*int32)(unsafe.Add(a, uint32(lV))) = b7
	*(*int32)(unsafe.Add(a, uint32(lV)+4)) = cK
	t1 = m.G2
	t2 = m.G2
	t3 = *(*int32)(unsafe.Add(a, uint32(t2)))
	*(*int32)(unsafe.Add(a, uint32(t1))) = t3 + 8
	lW = 0
	goto z
f7:
	tK = m.G2
	tL = m.G2
	tM = *(*int32)(unsafe.Add(a, uint32(tL)))
	*(*int32)(unsafe.Add(a, uint32(tK))) = tM - 4
	tN = m.G2
	tO = *(*int32)(unsafe.Add(a, uint32(tN)))
	tP = *(*int32)(unsafe.Add(a, uint32(tO)))
	lS = tP
	goto f8
f9:
	lT = lQ
	goto ga
gb:
	if lT != 0 {
		goto c
	}
	if b7&3 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b7+4))) = cK
	if cK == 0 {
		goto c
	}
	if cK&3 != 0 {
		goto c
	}
	goto gc
gd:
	m.StepsLeft = b - 1
	Fn4436(m, b7, cK)
	a = m.M
	b = m.StepsLeft
	tT = m.G1
	if tT == 1 {
		goto gf
	}
	goto c
ge:
	lW = b7
	goto z
dK:
	*(*int32)(unsafe.Add(a, uint32(N)+80)) = hE
	fm = N + 80
	goto dL
dM:
	lX = 1
	m.StepsLeft = b - 1
	t7 = Fn5386(m, P, R, Q, 7, lX, fm)
	a = m.M
	b = m.StepsLeft
	t8 = m.G1
	if t8 == lX {
		i = P
		j = Q
		k = af
		l = ai
		n = aj
		o = ak
		p = Y
		q = al
		r = fg
		s = dz
		t = am
		u = N
		v = fh
		w = fi
		x = fm
		y = fj
		z = R
		A = as
		B = ag
		C = fk
		D = ao
		E = ap
		F = ad
		G = 45
		goto a
	}
	lY = t7
	goto dN
dO:
	hF = Y + 12
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(b8+8))) = hG
	*(*int32)(unsafe.Add(a, uint32(hF))) = b8
	*(*int32)(unsafe.Add(a, uint32(hG+4))) = b8
	lZ = ag - 1
	l8 = hG
	l9 = hF
	goto dP
dQ:
	ma = bv
	goto dR
dT:
	mz = mn
	goto dU
dV:
	fu = ft + 1
	fv = *(*int32)(unsafe.Add(a, uint32(dA)))
	mA = base.B2i32(uint32(fu) < uint32(fv))
	if uint32(fu) < uint32(fv) {
		d = aA
		e = aB
		K = dA
		H = bH
		I = bI
		J = bJ
		g = aC
		h = bK
		iN = cL
		ae = fu
		aE = bL
		c = ac
		aq = b9
		av = aO
		c0 = bM
		O = bN
		iO = bO
		f = aD
		aF = fv
		iP = mA
		T = bb
		L = bP
		iQ = bQ
		cd = bR
		goto I
	}
	hJ = fu
	cM = fv
	cN = mA
	goto dW
dX:
	if aO == 0 {
		dF = ac
		goto d
	}
	fw = base.B2i32(b9&1 == 0)
	goto dY
dZ:
	if fw != 0 {
		mI = fw
		hR = cL
		hS = hJ
		hT = b9
		goto d4
	}
	hK = *(*int32)(unsafe.Add(a, uint32(ac)+244))
	if hK != 0 {
		goto gg
	}
	mB = cL
	mC = b9
gh:
	mD = 1
	mE = aO<<(uint(mD)%32) | mD
	*(*int32)(unsafe.Add(a, uint32(ac))) = mE
	hN = mE
	hO = mB
	hP = hK
	hQ = mC
	goto d0
gg:
	hL = aC + 12
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hM+4))) = hK
	uf = *(*int32)(unsafe.Add(a, uint32(ac)+252))
	*(*int32)(unsafe.Add(a, uint32(hL))) = uf
	ug = *(*int32)(unsafe.Add(a, uint32(ac)+244))
	*(*int32)(unsafe.Add(a, uint32(ug+8))) = hM
	mB = hL
	mC = hM
	goto gh
d1:
	mF = 1
	m.StepsLeft = b - 1
	ui = Fn5386(m, aA, aD, aB, 26, mF, ac)
	a = m.M
	b = m.StepsLeft
	uj = m.G1
	if uj == mF {
		i = aA
		j = aB
		k = hN
		l = bH
		n = bI
		o = bJ
		p = aC
		q = bK
		r = hO
		s = hP
		t = bL
		u = ac
		v = hQ
		w = aO
		x = bM
		y = bO
		z = aD
		A = cM
		B = cN
		C = bb
		D = bP
		E = bQ
		F = bR
		G = 46
		goto a
	}
	dB = ui
	goto d2
d3:
	mG = aC + 12
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	*(*int32)(unsafe.Add(a, uint32(dB+8))) = mH
	*(*int32)(unsafe.Add(a, uint32(mG))) = dB
	*(*int32)(unsafe.Add(a, uint32(mH+4))) = dB
	dF = ac
	goto d
d5:
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = 3
	fx = ac + 16
	goto d6
d7:
	mJ = 1
	m.StepsLeft = b - 1
	un = Fn5386(m, aA, aD, aB, 16, mJ, fx)
	a = m.M
	b = m.StepsLeft
	uo = m.G1
	if uo == mJ {
		i = aA
		j = aB
		k = fx
		l = bH
		n = bI
		o = bJ
		p = aC
		q = bK
		r = hR
		s = hS
		t = bL
		u = ac
		v = hT
		w = aO
		x = bM
		y = bO
		z = aD
		A = cM
		B = cN
		C = bb
		D = bP
		E = bQ
		F = bR
		G = 47
		goto a
	}
	cO = un
	goto d8
d9:
	hU = aC + 12
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(cO+8))) = hV
	*(*int32)(unsafe.Add(a, uint32(hU))) = cO
	mK = hV + 4
	*(*int32)(unsafe.Add(a, uint32(mK))) = cO
	dC = mK
	ca = hU
	hW = hV
	goto ea
eb:
	mL = 0
	m.StepsLeft = b - 1
	ur = Fn5383(m, aA, aD, aB, 57, mL, mL)
	a = m.M
	b = m.StepsLeft
	us = m.G1
	if us == 1 {
		i = aA
		j = aB
		k = dC
		l = bH
		n = bI
		o = bJ
		p = aC
		q = bK
		r = ca
		s = cO
		t = bL
		u = ac
		v = hW
		w = aO
		x = bM
		y = bO
		z = aD
		A = cM
		B = cN
		C = bb
		D = bP
		E = bQ
		F = bR
		G = 48
		goto a
	}
	cb = ur
	goto ec
ed:
	dD = cb
	hY = hW
	mN = dC
	goto eg
ee:
	*(*int32)(unsafe.Add(a, uint32(cb+4))) = hX
	uv = *(*int32)(unsafe.Add(a, uint32(ac)+252))
	*(*int32)(unsafe.Add(a, uint32(ca))) = uv
	uw = *(*int32)(unsafe.Add(a, uint32(ac)+244))
	*(*int32)(unsafe.Add(a, uint32(uw+8))) = cb
	goto ef
eh:
	mO = ut
	goto ei
ej:
	ux = m.G1
	if base.B2i32(ux == 0)|base.B2i32(bN == 49) != 0 {
		goto gi
	}
	dE = dD
gj:
	uA = m.G1
	if uA == 0 {
		goto gk
	}
	fy = dE
	goto ek
gi:
	mP = 0
	mQ = 1
	m.StepsLeft = b - 1
	uy = Fn5424(m, aA, aD, aB, 169, dD, mP, mQ, mP)
	a = m.M
	b = m.StepsLeft
	uz = m.G1
	if uz == mQ {
		i = aA
		j = aB
		k = dC
		l = bH
		n = bI
		o = bJ
		p = aC
		q = bK
		r = ca
		s = dD
		t = bL
		u = ac
		v = hY
		w = aO
		x = bM
		y = bO
		z = aD
		A = cM
		B = cN
		C = bb
		D = bP
		E = bQ
		F = bR
		G = 49
		goto a
	}
	dE = uy
	goto gj
gk:
	mR = aC + 12
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	*(*int32)(unsafe.Add(a, uint32(dE+8))) = mS
	*(*int32)(unsafe.Add(a, uint32(mR))) = dE
	*(*int32)(unsafe.Add(a, uint32(mS+4))) = dE
	dF = ac
	goto d
el:
	mT = 0
	mU = 1
	m.StepsLeft = b - 1
	uC = Fn5424(m, aA, aD, aB, 168, fy, mT, mU, mT)
	a = m.M
	b = m.StepsLeft
	uD = m.G1
	if uD == mU {
		i = aA
		j = aB
		k = dC
		l = bH
		n = bI
		o = bJ
		p = aC
		q = bK
		r = ca
		s = fy
		t = bL
		u = ac
		v = hY
		w = aO
		x = bM
		y = bO
		z = aD
		A = cM
		B = cN
		C = bb
		D = bP
		E = bQ
		F = bR
		G = 50
		goto a
	}
	fz = uC
	goto em
en:
	mV = aC + 12
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	*(*int32)(unsafe.Add(a, uint32(fz+8))) = mW
	*(*int32)(unsafe.Add(a, uint32(mV))) = fz
	*(*int32)(unsafe.Add(a, uint32(mW+4))) = fz
	goto eo
ep:
	m.G0 = dF + 256
	goto eq
}
func Fn6646(m *base.Module, l0 int32, l1 int32) int32 {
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
	dr = 16864845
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
	qp = Fn4506(m, dK, 4)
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
	Fn4510(m, gx)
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
	Fn4515(m, 4, gy)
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
	qO = Fn7433(m, bv, c, dO)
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
	qV = Fn6629(m, c, 3693, j3, j3)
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
	rk = Fn4506(m, dU, 4)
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
	Fn4510(m, gG)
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
	Fn4515(m, 4, gH)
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
	r4 = Fn4506(m, aH, 56)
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
	sa = *(*int32)(unsafe.Add(a, _consts[58]))
	if sa != 0 {
		goto fM
	}
	m.StepsLeft = b - 1
	Fn9834(m, aI)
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
	kB = *(*int32)(unsafe.Add(a, _consts[59]))
	if kB == 0 {
		goto fN
	}
	cx = kB
fO:
	if cx == 0 {
		d3 = cx
		goto h
	}
	sc = *(*int32)(unsafe.Add(a, _consts[60]))
	if sc != 0 {
		d3 = cx
		goto h
	}
	sd = *(*int32)(unsafe.Add(a, uint32(cx+328)))
	m.StepsLeft = b - 1
	Fn4507(m, sd, aI)
	a = m.M
	b = m.StepsLeft
	goto C
h:
	m.StepsLeft = b - 1
	se = Fn4417(m, d3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4507(m, se, aI)
	a = m.M
	b = m.StepsLeft
	goto C
fN:
	gP = *(*int32)(unsafe.Add(a, _consts[30]))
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
	sx = Fn4582(m, d6, gS, gT, kF)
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
	s2 = *(*int32)(unsafe.Add(a, _consts[29]))
	gY = s2
	gZ = d7
	goto f2
f3:
	m.StepsLeft = b - 1
	Fn3962(m, gY, 16957968, gZ)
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
	tx = Fn7436(m, d8, c, cz)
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
	Fn8482(m, c, 3703, eb)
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
	ub = Fn3537(m, aJ)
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
	ue = Fn3544(m, hg)
	a = m.M
	b = m.StepsLeft
	uf = *(*int32)(unsafe.Add(a, uint32(ue+12)))
	lc = uf
	goto gs
gu:
	m.StepsLeft = b - 1
	Fn7490(m, aJ, hc, 0, hh)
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
	uy = Fn3537(m, c)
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
	uB = *(*int32)(unsafe.Add(a, _consts[61]))
	if uB <= lo {
		hi = 0
		goto W
	}
	uC = *(*int32)(unsafe.Add(a, uint32(lo<<4)+uint32(_consts[62])))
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
	uY = Fn3537(m, as)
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
	u1 = Fn3544(m, ho)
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
	u6 = Fn4427(m, as)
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
	vq = Fn4506(m, eo, lF)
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
		cE = 18731348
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
	lK = 18732892
g5:
	cE = lK
	goto j
g3:
	cE = 18731344
	goto j
g2:
	cE = 18731340
	goto j
g4:
	lK = 18731276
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
	vO = Fn4506(m, ay, 4)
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
	vX = Fn6646(m, d, ev)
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
	v3 = Fn6646(m, d, ex)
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
	v9 = Fn4506(m, eA, 4)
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
	wd = Fn4702(m, c, 3704, eB)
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
		cM = 18731348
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
	l3 = 18732892
hn:
	cM = l3
	goto k
hl:
	cM = 18731344
	goto k
hk:
	cM = 18731340
	goto k
hm:
	l3 = 18731276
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
	Fn7429(m, c+16)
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
		cN = 18731348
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
	l8 = 18732892
hw:
	cN = l8
	goto l
hu:
	cN = 18731344
	goto l
ht:
	cN = 18731340
	goto l
hv:
	l8 = 18731276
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
	wW = Fn7865(m, eH)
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
	w0 = Fn5870(m, bH)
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
	xg = Fn4506(m, U, 4)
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
	xD = *(*int32)(unsafe.Add(a, _consts[63]))
	eJ = xD
	eK = mr ^ cQ - mr
	goto hP
hQ:
	hZ = 1
	m.StepsLeft = b - 1
	xF = Fn3221(m, eJ, hZ, hZ)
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
	yc = Fn7861(m, ba, eM, mB)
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
	Fn7862(m, ba, h5)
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
	yx = Fn6646(m, d, eP)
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
	yZ = Fn4506(m, id, 4)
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
	zh = *(*int32)(unsafe.Add(a, _consts[58]))
	if zh != 0 {
		goto iw
	}
	m.StepsLeft = b - 1
	Fn9834(m, cW)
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
	Fn9834(m, zd)
	a = m.M
	b = m.StepsLeft
	ze = *(*int32)(unsafe.Add(a, uint32(I+48)))
	m.StepsLeft = b - 1
	Fn9834(m, ze)
	a = m.M
	b = m.StepsLeft
	goto iB
iw:
	m0 = *(*int32)(unsafe.Add(a, _consts[59]))
	if m0 == 0 {
		goto iC
	}
	cX = m0
iD:
	if cX == 0 {
		eX = cX
		goto m
	}
	zj = *(*int32)(unsafe.Add(a, _consts[60]))
	if zj != 0 {
		eX = cX
		goto m
	}
	zk = *(*int32)(unsafe.Add(a, uint32(cX+328)))
	m.StepsLeft = b - 1
	Fn4507(m, zk, cW)
	a = m.M
	b = m.StepsLeft
	goto E
m:
	m.StepsLeft = b - 1
	zl = Fn4417(m, eX)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4507(m, zl, cW)
	a = m.M
	b = m.StepsLeft
	goto E
iC:
	in = *(*int32)(unsafe.Add(a, _consts[30]))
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
	zz = Fn6646(m, d, eY)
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
	zE = Fn6646(m, d, cZ)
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
		c0 = 18731348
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
	m3 = 18732892
iL:
	c0 = m3
	goto n
iJ:
	c0 = 18731344
	goto n
iI:
	c0 = 18731340
	goto n
iK:
	m3 = 18731276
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
	zX = Fn6646(m, d, e4)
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
	z2 = Fn6646(m, d, e5)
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
	z7 = Fn6646(m, d, e6)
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
	Ac = Fn6646(m, d, e7)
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
	Ah = Fn6646(m, d, e8)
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
		c4 = 18731348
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
	nf = 18732892
iU:
	c4 = nf
	goto o
iS:
	c4 = 18731344
	goto o
iR:
	c4 = 18731340
	goto o
iT:
	nf = 18731276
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
		db = 18731348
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
	nm = 18732892
i3:
	db = nm
	goto p
i1:
	db = 18731344
	goto p
i0:
	db = 18731340
	goto p
i2:
	nm = 18731276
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
	A2 = *(*int32)(unsafe.Add(a, _consts[64]))
	fg = A2
	goto jc
jj:
	A1 = *(*int32)(unsafe.Add(a, uint32(nx)))
	ny = A1
	goto jk
jd:
	nA = 0
	m.StepsLeft = b - 1
	Fn3962(m, fg, 16832283, nA)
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
	if iE == 18084472 {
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
	if fk == 18084472 {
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
	Fn3988(m, b1, 18084472)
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
	BU = Fn4506(m, fm, 12)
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
	Fn3989(m, b3, 16890000)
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
	Ch = *(*int32)(unsafe.Add(a, _consts[29]))
	iN = Ch
	iO = fn
	goto jX
jY:
	m.StepsLeft = b - 1
	Fn3962(m, iN, 16957968, iO)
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
	n4 = 16864845
j7:
	n5 = n4
j8:
	fw = fv
	dr = n5
	goto dA
j3:
	m.StepsLeft = b - 1
	CP = Fn6647(m, ah)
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
	n4 = 16779604
	goto j7
dB:
	CU = *(*int32)(unsafe.Add(a, _consts[65]))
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
		ds = 18731348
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
	n6 = 18732892
kg:
	ds = n6
	goto r
ke:
	ds = 18731344
	goto r
kd:
	ds = 18731340
	goto r
kf:
	n6 = 18731276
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
	Dg = Fn6025(m, iR)
	a = m.M
	b = m.StepsLeft
	fB = Dg
	fC = 2
	iU = iT
	fD = iT + 15
	goto kn
ko:
	m.StepsLeft = b - 1
	Di = Fn8399(m, fB, fD, 4621)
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
	Dn = Fn7529(m, fE)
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
	Fn3962(m, dt, 16798337, C)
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
		du = 18731348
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
	om = 18732892
kG:
	du = om
	goto s
kE:
	du = 18731344
	goto s
kD:
	du = 18731340
	goto s
kF:
	om = 18731276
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
	DI = *(*int32)(unsafe.Add(a, _consts[66]))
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
	D1 = Fn8618(m, fL, iW, iX, iY, or)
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
	Eg = *(*int32)(unsafe.Add(a, _consts[64]))
	fN = Eg
	i0 = iZ
	goto dS
dT:
	m.StepsLeft = b - 1
	Fn3962(m, fN, 16859303, 0)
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
	El = *(*int32)(unsafe.Add(a, _consts[67]))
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
	EE = Fn8618(m, fS, i2, i3, i4, oz)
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
	ET = *(*int32)(unsafe.Add(a, _consts[68]))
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
	Fc = Fn8618(m, fY, i7, i8, i9, oE)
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
	oO = Fn6025(m, jb)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	FN = Fn8679(m, oO)
	a = m.M
	b = m.StepsLeft
	oP = oO
	dv = FN
	dw = oN
	goto lb
lc:
	if dv != 0 {
		FP = *(*int32)(unsafe.Add(a, _consts[69]))
		b8 = 0
		jc = dw + 12
		jd = FP
		goto ld
	}
	b9 = 0
	goto g
le:
	m.StepsLeft = b - 1
	FR = Fn7433(m, jd, dv, jc)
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
	Gd = Fn6646(m, aB, ca)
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
	Gn = *(*int32)(unsafe.Add(a, _consts[65]))
	f8 = Gn
	goto ek
el:
	m.StepsLeft = b - 1
	Fn3962(m, f8, 16922106, 0)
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
	GC = *(*int32)(unsafe.Add(a, _consts[58]))
	if GC != 0 {
		goto lq
	}
	m.StepsLeft = b - 1
	Fn9834(m, dz)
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
		dx = 18731348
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
	o1 = 18732892
lu:
	dx = o1
	goto t
ls:
	dx = 18731344
	goto t
lr:
	dx = 18731340
	goto t
lt:
	o1 = 18731276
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
	o6 = *(*int32)(unsafe.Add(a, _consts[59]))
	if o6 == 0 {
		goto lw
	}
	dA = o6
lx:
	if dA == 0 {
		gd = dA
		goto u
	}
	GE = *(*int32)(unsafe.Add(a, _consts[60]))
	if GE != 0 {
		gd = dA
		goto u
	}
	GF = *(*int32)(unsafe.Add(a, uint32(dA+328)))
	m.StepsLeft = b - 1
	Fn4507(m, GF, dz)
	a = m.M
	b = m.StepsLeft
	goto H
u:
	m.StepsLeft = b - 1
	GG = Fn4417(m, gd)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4507(m, GG, dz)
	a = m.M
	b = m.StepsLeft
	goto H
lw:
	jw = *(*int32)(unsafe.Add(a, _consts[30]))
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
	GU = *(*int32)(unsafe.Add(a, _consts[58]))
	if GU != 0 {
		goto lC
	}
	m.StepsLeft = b - 1
	Fn9834(m, dD)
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
		dB = 18731348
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
	o8 = 18732892
lG:
	dB = o8
	goto v
lE:
	dB = 18731344
	goto v
lD:
	dB = 18731340
	goto v
lF:
	o8 = 18731276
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
	pd = *(*int32)(unsafe.Add(a, _consts[59]))
	if pd == 0 {
		goto lI
	}
	dE = pd
lJ:
	if dE == 0 {
		gi = dE
		goto w
	}
	GW = *(*int32)(unsafe.Add(a, _consts[60]))
	if GW != 0 {
		gi = dE
		goto w
	}
	GX = *(*int32)(unsafe.Add(a, uint32(dE+328)))
	m.StepsLeft = b - 1
	Fn4507(m, GX, dD)
	a = m.M
	b = m.StepsLeft
	goto I
w:
	m.StepsLeft = b - 1
	GY = Fn4417(m, gi)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4507(m, GY, dD)
	a = m.M
	b = m.StepsLeft
	goto I
lI:
	jA = *(*int32)(unsafe.Add(a, _consts[30]))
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
	Fn8449(m, i)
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
	Hf = *(*int32)(unsafe.Add(a, _consts[70]))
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
	Hg = *(*int32)(unsafe.Add(a, _consts[70]))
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
	Hb = *(*int32)(unsafe.Add(a, _consts[70]))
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
	Ha = *(*int32)(unsafe.Add(a, _consts[70]))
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
func Fn7040(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	yh = Fn7040(m, il, eU, eV, eW)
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
	yA = Fn7048(m, yz, 1, t)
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
	yN = Fn7048(m, yM, d1, t)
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
	yY = Fn7048(m, yX, d4, t)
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
	Av = int32(*(*uint16)(unsafe.Add(a, uint32(iP<<(uint(qv)%32))+uint32(_consts[71]))))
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
	l = Fn9833(m, 44)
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
	BJ = Fn7040(m, gR, i7, jc, i8)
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
	B1 = Fn7071(m, o, ac, gU)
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
	Fn7127(m, Ck)
	a = m.M
	b = m.StepsLeft
	r6 = *(*int32)(unsafe.Add(a, uint32(bf+8)))
	m.StepsLeft = b - 1
	Fn9834(m, bf)
	a = m.M
	b = m.StepsLeft
	if r6 != 0 {
		bf = r6
		goto gO
	}
av:
	m.StepsLeft = b - 1
	ej = Fn9833(m, 44)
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
	cU = Fn9833(m, 44)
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
	Cq = Fn7133(m, cU, mq, mq)
	a = m.M
	b = m.StepsLeft
	if Cq == r9 {
		goto gS
	}
	m.StepsLeft = b - 1
	Fn7127(m, cU)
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
	ek = Fn9833(m, 44)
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
	Fn9834(m, bf)
	a = m.M
	b = m.StepsLeft
	goto av
gW:
	Cp = *(*int32)(unsafe.Add(a, uint32(bf+8)))
	m.StepsLeft = b - 1
	Fn7127(m, Cp)
	a = m.M
	b = m.StepsLeft
	goto f
gX:
	Co = *(*int32)(unsafe.Add(a, uint32(bf+36)))
	m.StepsLeft = b - 1
	Fn9834(m, Co)
	a = m.M
	b = m.StepsLeft
	goto f
gY:
	Cn = *(*int32)(unsafe.Add(a, uint32(bf+24)))
	m.StepsLeft = b - 1
	Fn7127(m, Cn)
	a = m.M
	b = m.StepsLeft
	goto f
gZ:
	Cm = *(*int32)(unsafe.Add(a, uint32(bf+8)))
	m.StepsLeft = b - 1
	Fn7127(m, Cm)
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
	Fn9834(m, Cl)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9834(m, mp)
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
	Fn9834(m, mo)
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
	Cx = Fn9833(m, sj)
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
	gZ = Fn9833(m, jn+17)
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
	Cw = Fn9836(m, el, sj)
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
	CF = Fn7050(m, u, as)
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
	Fn7127(m, CL)
	a = m.M
	b = m.StepsLeft
	su = *(*int32)(unsafe.Add(a, uint32(bg+8)))
	m.StepsLeft = b - 1
	Fn9834(m, bg)
	a = m.M
	b = m.StepsLeft
	if su != 0 {
		bg = su
		goto hh
	}
az:
	m.StepsLeft = b - 1
	en = Fn9833(m, 44)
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
	cb = Fn9833(m, 44)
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
	eo = Fn9833(m, 44)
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
	ep = Fn9833(m, 44)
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
	cX = Fn9833(m, 44)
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
	CS = Fn7133(m, cX, o, p+o)
	a = m.M
	b = m.StepsLeft
	if CS == sD {
		goto hu
	}
	m.StepsLeft = b - 1
	Fn7127(m, cX)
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
	Fn9834(m, bg)
	a = m.M
	b = m.StepsLeft
	goto az
hv:
	CQ = *(*int32)(unsafe.Add(a, uint32(bg+8)))
	m.StepsLeft = b - 1
	Fn7127(m, CQ)
	a = m.M
	b = m.StepsLeft
	goto g
hw:
	CP = *(*int32)(unsafe.Add(a, uint32(bg+36)))
	m.StepsLeft = b - 1
	Fn9834(m, CP)
	a = m.M
	b = m.StepsLeft
	goto g
hx:
	CO = *(*int32)(unsafe.Add(a, uint32(bg+24)))
	m.StepsLeft = b - 1
	Fn7127(m, CO)
	a = m.M
	b = m.StepsLeft
	goto g
hy:
	CN = *(*int32)(unsafe.Add(a, uint32(bg+8)))
	m.StepsLeft = b - 1
	Fn7127(m, CN)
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
	Fn9834(m, CM)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9834(m, mB)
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
	Fn9834(m, mA)
	a = m.M
	b = m.StepsLeft
	goto g
hA:
	m.StepsLeft = b - 1
	dv = Fn9833(m, 44)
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
	cY = Fn9833(m, 44)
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
	CU = Fn7133(m, cY, mN, mN)
	a = m.M
	b = m.StepsLeft
	if CU == sR {
		goto hE
	}
	m.StepsLeft = b - 1
	Fn7127(m, cY)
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
	C9 = Fn9833(m, s6)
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
	g4 = Fn9833(m, jz+17)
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
	C8 = Fn9836(m, eu, s6)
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
	bY = Fn9833(m, 44)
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
	c1 = Fn9833(m, 44)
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
	Df = Fn7133(m, c1, mQ, ac)
	a = m.M
	b = m.StepsLeft
	if Df == tl {
		goto h0
	}
	m.StepsLeft = b - 1
	Fn7127(m, c1)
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
	Di = Fn7050(m, u, cK)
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
	ce = Fn9833(m, 44)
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
	ey = Fn9833(m, 44)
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
	Fn7127(m, Dn)
	a = m.M
	b = m.StepsLeft
	tx = *(*int32)(unsafe.Add(a, uint32(bj+8)))
	m.StepsLeft = b - 1
	Fn9834(m, bj)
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
	Fn9834(m, bj)
	a = m.M
	b = m.StepsLeft
	goto aI
ib:
	Ds = *(*int32)(unsafe.Add(a, uint32(bj+8)))
	m.StepsLeft = b - 1
	Fn7127(m, Ds)
	a = m.M
	b = m.StepsLeft
	goto h
ic:
	Dr = *(*int32)(unsafe.Add(a, uint32(bj+36)))
	m.StepsLeft = b - 1
	Fn9834(m, Dr)
	a = m.M
	b = m.StepsLeft
	goto h
id:
	Dq = *(*int32)(unsafe.Add(a, uint32(bj+24)))
	m.StepsLeft = b - 1
	Fn7127(m, Dq)
	a = m.M
	b = m.StepsLeft
	goto h
ie:
	Dp = *(*int32)(unsafe.Add(a, uint32(bj+8)))
	m.StepsLeft = b - 1
	Fn7127(m, Dp)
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
	Fn9834(m, Do)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9834(m, mZ)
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
	Fn9834(m, mY)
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
	Fn7127(m, Dv)
	a = m.M
	b = m.StepsLeft
	tK = *(*int32)(unsafe.Add(a, uint32(bk+8)))
	m.StepsLeft = b - 1
	Fn9834(m, bk)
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
	Fn9834(m, bk)
	a = m.M
	b = m.StepsLeft
	goto aJ
ij:
	DA = *(*int32)(unsafe.Add(a, uint32(bk+8)))
	m.StepsLeft = b - 1
	Fn7127(m, DA)
	a = m.M
	b = m.StepsLeft
	goto i
ik:
	Dz = *(*int32)(unsafe.Add(a, uint32(bk+36)))
	m.StepsLeft = b - 1
	Fn9834(m, Dz)
	a = m.M
	b = m.StepsLeft
	goto i
il:
	Dy = *(*int32)(unsafe.Add(a, uint32(bk+24)))
	m.StepsLeft = b - 1
	Fn7127(m, Dy)
	a = m.M
	b = m.StepsLeft
	goto i
im:
	Dx = *(*int32)(unsafe.Add(a, uint32(bk+8)))
	m.StepsLeft = b - 1
	Fn7127(m, Dx)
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
	Fn9834(m, Dw)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9834(m, m1)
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
	Fn9834(m, m0)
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
	Fn7127(m, DD)
	a = m.M
	b = m.StepsLeft
	tM = *(*int32)(unsafe.Add(a, uint32(bl+8)))
	m.StepsLeft = b - 1
	Fn9834(m, bl)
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
	Fn9834(m, bl)
	a = m.M
	b = m.StepsLeft
	goto aK
iq:
	DI = *(*int32)(unsafe.Add(a, uint32(bl+8)))
	m.StepsLeft = b - 1
	Fn7127(m, DI)
	a = m.M
	b = m.StepsLeft
	goto j
ir:
	DH = *(*int32)(unsafe.Add(a, uint32(bl+36)))
	m.StepsLeft = b - 1
	Fn9834(m, DH)
	a = m.M
	b = m.StepsLeft
	goto j
is:
	DG = *(*int32)(unsafe.Add(a, uint32(bl+24)))
	m.StepsLeft = b - 1
	Fn7127(m, DG)
	a = m.M
	b = m.StepsLeft
	goto j
it:
	DF = *(*int32)(unsafe.Add(a, uint32(bl+8)))
	m.StepsLeft = b - 1
	Fn7127(m, DF)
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
	Fn9834(m, DE)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9834(m, m3)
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
	Fn9834(m, m2)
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
	eF = Fn9833(m, 44)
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
	fn = Fn9833(m, 44)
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
	DS = Fn7050(m, u, dA)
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
	c4 = Fn9833(m, 44)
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
	DX = Fn7133(m, c4, fo, ac)
	a = m.M
	b = m.StepsLeft
	if DX == ub {
		goto iC
	}
	m.StepsLeft = b - 1
	Fn7127(m, c4)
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
	DZ = Fn7050(m, u, ch)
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
	Fn7127(m, Ep)
	a = m.M
	b = m.StepsLeft
	ut = *(*int32)(unsafe.Add(a, uint32(bp+8)))
	m.StepsLeft = b - 1
	Fn9834(m, bp)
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
	Fn7127(m, D4)
	a = m.M
	b = m.StepsLeft
	uf = *(*int32)(unsafe.Add(a, uint32(bm+8)))
	m.StepsLeft = b - 1
	Fn9834(m, bm)
	a = m.M
	b = m.StepsLeft
	if uf != 0 {
		bm = uf
		goto iH
	}
aQ:
	m.StepsLeft = b - 1
	eG = Fn9833(m, 44)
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
	Fn7127(m, Eb)
	a = m.M
	b = m.StepsLeft
	ui = *(*int32)(unsafe.Add(a, uint32(bn+8)))
	m.StepsLeft = b - 1
	Fn9834(m, bn)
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
	Fn7127(m, Ei)
	a = m.M
	b = m.StepsLeft
	uk = *(*int32)(unsafe.Add(a, uint32(bo+8)))
	m.StepsLeft = b - 1
	Fn9834(m, bo)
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
	eH = Fn9833(m, 44)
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
	Fn9834(m, bm)
	a = m.M
	b = m.StepsLeft
	goto aQ
iP:
	D9 = *(*int32)(unsafe.Add(a, uint32(bm+8)))
	m.StepsLeft = b - 1
	Fn7127(m, D9)
	a = m.M
	b = m.StepsLeft
	goto k
iQ:
	D8 = *(*int32)(unsafe.Add(a, uint32(bm+36)))
	m.StepsLeft = b - 1
	Fn9834(m, D8)
	a = m.M
	b = m.StepsLeft
	goto k
iR:
	D7 = *(*int32)(unsafe.Add(a, uint32(bm+24)))
	m.StepsLeft = b - 1
	Fn7127(m, D7)
	a = m.M
	b = m.StepsLeft
	goto k
iS:
	D6 = *(*int32)(unsafe.Add(a, uint32(bm+8)))
	m.StepsLeft = b - 1
	Fn7127(m, D6)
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
	Fn9834(m, D5)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9834(m, ne)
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
	Fn9834(m, nd)
	a = m.M
	b = m.StepsLeft
	goto k
l:
	m.StepsLeft = b - 1
	Fn9834(m, bn)
	a = m.M
	b = m.StepsLeft
	goto aS
iU:
	Eg = *(*int32)(unsafe.Add(a, uint32(bn+8)))
	m.StepsLeft = b - 1
	Fn7127(m, Eg)
	a = m.M
	b = m.StepsLeft
	goto l
iV:
	Ef = *(*int32)(unsafe.Add(a, uint32(bn+36)))
	m.StepsLeft = b - 1
	Fn9834(m, Ef)
	a = m.M
	b = m.StepsLeft
	goto l
iW:
	Ee = *(*int32)(unsafe.Add(a, uint32(bn+24)))
	m.StepsLeft = b - 1
	Fn7127(m, Ee)
	a = m.M
	b = m.StepsLeft
	goto l
iX:
	Ed = *(*int32)(unsafe.Add(a, uint32(bn+8)))
	m.StepsLeft = b - 1
	Fn7127(m, Ed)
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
	Fn9834(m, Ec)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9834(m, ng)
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
	Fn9834(m, nf)
	a = m.M
	b = m.StepsLeft
	goto l
m:
	m.StepsLeft = b - 1
	Fn9834(m, bo)
	a = m.M
	b = m.StepsLeft
	goto aT
iZ:
	En = *(*int32)(unsafe.Add(a, uint32(bo+8)))
	m.StepsLeft = b - 1
	Fn7127(m, En)
	a = m.M
	b = m.StepsLeft
	goto m
i0:
	Em = *(*int32)(unsafe.Add(a, uint32(bo+36)))
	m.StepsLeft = b - 1
	Fn9834(m, Em)
	a = m.M
	b = m.StepsLeft
	goto m
i1:
	El = *(*int32)(unsafe.Add(a, uint32(bo+24)))
	m.StepsLeft = b - 1
	Fn7127(m, El)
	a = m.M
	b = m.StepsLeft
	goto m
i2:
	Ek = *(*int32)(unsafe.Add(a, uint32(bo+8)))
	m.StepsLeft = b - 1
	Fn7127(m, Ek)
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
	Fn9834(m, Ej)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9834(m, ni)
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
	Fn9834(m, nh)
	a = m.M
	b = m.StepsLeft
	goto m
n:
	m.StepsLeft = b - 1
	Fn9834(m, bp)
	a = m.M
	b = m.StepsLeft
	goto aO
i4:
	Eu = *(*int32)(unsafe.Add(a, uint32(bp+8)))
	m.StepsLeft = b - 1
	Fn7127(m, Eu)
	a = m.M
	b = m.StepsLeft
	goto n
i5:
	Et = *(*int32)(unsafe.Add(a, uint32(bp+36)))
	m.StepsLeft = b - 1
	Fn9834(m, Et)
	a = m.M
	b = m.StepsLeft
	goto n
i6:
	Es = *(*int32)(unsafe.Add(a, uint32(bp+24)))
	m.StepsLeft = b - 1
	Fn7127(m, Es)
	a = m.M
	b = m.StepsLeft
	goto n
i7:
	Er = *(*int32)(unsafe.Add(a, uint32(bp+8)))
	m.StepsLeft = b - 1
	Fn7127(m, Er)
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
	Fn9834(m, Eq)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9834(m, nm)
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
	Fn9834(m, nl)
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
	Fn7127(m, Ex)
	a = m.M
	b = m.StepsLeft
	uz = *(*int32)(unsafe.Add(a, uint32(bq+8)))
	m.StepsLeft = b - 1
	Fn9834(m, bq)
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
	Fn9834(m, bq)
	a = m.M
	b = m.StepsLeft
	goto aV
jb:
	EC = *(*int32)(unsafe.Add(a, uint32(bq+8)))
	m.StepsLeft = b - 1
	Fn7127(m, EC)
	a = m.M
	b = m.StepsLeft
	goto o
jc:
	EB = *(*int32)(unsafe.Add(a, uint32(bq+36)))
	m.StepsLeft = b - 1
	Fn9834(m, EB)
	a = m.M
	b = m.StepsLeft
	goto o
jd:
	EA = *(*int32)(unsafe.Add(a, uint32(bq+24)))
	m.StepsLeft = b - 1
	Fn7127(m, EA)
	a = m.M
	b = m.StepsLeft
	goto o
je:
	Ez = *(*int32)(unsafe.Add(a, uint32(bq+8)))
	m.StepsLeft = b - 1
	Fn7127(m, Ez)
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
	Fn9834(m, Ey)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9834(m, no)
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
	Fn9834(m, nn)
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
	Fn7127(m, EF)
	a = m.M
	b = m.StepsLeft
	u1 = *(*int32)(unsafe.Add(a, uint32(br+8)))
	m.StepsLeft = b - 1
	Fn9834(m, br)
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
	Fn7127(m, EM)
	a = m.M
	b = m.StepsLeft
	u3 = *(*int32)(unsafe.Add(a, uint32(bs+8)))
	m.StepsLeft = b - 1
	Fn9834(m, bs)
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
	Fn9834(m, br)
	a = m.M
	b = m.StepsLeft
	goto aW
jk:
	EK = *(*int32)(unsafe.Add(a, uint32(br+8)))
	m.StepsLeft = b - 1
	Fn7127(m, EK)
	a = m.M
	b = m.StepsLeft
	goto p
jl:
	EJ = *(*int32)(unsafe.Add(a, uint32(br+36)))
	m.StepsLeft = b - 1
	Fn9834(m, EJ)
	a = m.M
	b = m.StepsLeft
	goto p
jm:
	EI = *(*int32)(unsafe.Add(a, uint32(br+24)))
	m.StepsLeft = b - 1
	Fn7127(m, EI)
	a = m.M
	b = m.StepsLeft
	goto p
jn:
	EH = *(*int32)(unsafe.Add(a, uint32(br+8)))
	m.StepsLeft = b - 1
	Fn7127(m, EH)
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
	Fn9834(m, EG)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9834(m, ns)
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
	Fn9834(m, nr)
	a = m.M
	b = m.StepsLeft
	goto p
q:
	m.StepsLeft = b - 1
	Fn9834(m, bs)
	a = m.M
	b = m.StepsLeft
	goto aX
jp:
	ER = *(*int32)(unsafe.Add(a, uint32(bs+8)))
	m.StepsLeft = b - 1
	Fn7127(m, ER)
	a = m.M
	b = m.StepsLeft
	goto q
jq:
	EQ = *(*int32)(unsafe.Add(a, uint32(bs+36)))
	m.StepsLeft = b - 1
	Fn9834(m, EQ)
	a = m.M
	b = m.StepsLeft
	goto q
jr:
	EP = *(*int32)(unsafe.Add(a, uint32(bs+24)))
	m.StepsLeft = b - 1
	Fn7127(m, EP)
	a = m.M
	b = m.StepsLeft
	goto q
js:
	EO = *(*int32)(unsafe.Add(a, uint32(bs+8)))
	m.StepsLeft = b - 1
	Fn7127(m, EO)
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
	Fn9834(m, EN)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9834(m, nu)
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
	Fn9834(m, nt)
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
	EX = Fn7051(m, EW, u7)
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
	E2 = Fn7040(m, h4, bZ, h3, b0)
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
	E6 = Fn7052(m, bt, bZ, b0)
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
	Fb = Fn7051(m, Fa, vk)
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
	Fg = Fn7040(m, h8, bZ, h7, b0)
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
	Fk = Fn7052(m, bt, bZ, b0)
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
	Fy = Fn7040(m, c8, c7, j6, cL)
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
	FQ = Fn7040(m, j8, c7, j7, cL)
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
	FY = Fn7053(m, cM, bu, fP)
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
	vU = Fn7054(m, F2)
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
	Ga = Fn7040(m, cM, kb, om, fP)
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
	c9 = Fn9833(m, 44)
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
	Ge = Fn7133(m, c9, v4, v6)
	a = m.M
	b = m.StepsLeft
	if Ge == v7 {
		goto kf
	}
	m.StepsLeft = b - 1
	Fn7127(m, c9)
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
	q = Fn9833(m, 44)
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
	Fn7127(m, GS)
	a = m.M
	b = m.StepsLeft
	wH = *(*int32)(unsafe.Add(a, uint32(bw+8)))
	m.StepsLeft = b - 1
	Fn9834(m, bw)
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
	fS = Fn9833(m, 44)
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
	Fn7127(m, GB)
	a = m.M
	b = m.StepsLeft
	wv = *(*int32)(unsafe.Add(a, uint32(bv+8)))
	m.StepsLeft = b - 1
	Fn9834(m, bv)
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
	Gm = Fn9833(m, wk)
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
	ii = Fn9833(m, kl+17)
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
	Gl = Fn9836(m, eP, wk)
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
	Fn9834(m, bv)
	a = m.M
	b = m.StepsLeft
	goto bb
kN:
	GG = *(*int32)(unsafe.Add(a, uint32(bv+8)))
	m.StepsLeft = b - 1
	Fn7127(m, GG)
	a = m.M
	b = m.StepsLeft
	goto r
kO:
	GF = *(*int32)(unsafe.Add(a, uint32(bv+36)))
	m.StepsLeft = b - 1
	Fn9834(m, GF)
	a = m.M
	b = m.StepsLeft
	goto r
kP:
	GE = *(*int32)(unsafe.Add(a, uint32(bv+24)))
	m.StepsLeft = b - 1
	Fn7127(m, GE)
	a = m.M
	b = m.StepsLeft
	goto r
kQ:
	GD = *(*int32)(unsafe.Add(a, uint32(bv+8)))
	m.StepsLeft = b - 1
	Fn7127(m, GD)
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
	Fn9834(m, GC)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9834(m, os)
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
	Fn9834(m, or)
	a = m.M
	b = m.StepsLeft
	goto r
s:
	m.StepsLeft = b - 1
	Fn9834(m, bw)
	a = m.M
	b = m.StepsLeft
	goto a5
kS:
	GX = *(*int32)(unsafe.Add(a, uint32(bw+8)))
	m.StepsLeft = b - 1
	Fn7127(m, GX)
	a = m.M
	b = m.StepsLeft
	goto s
kT:
	GW = *(*int32)(unsafe.Add(a, uint32(bw+36)))
	m.StepsLeft = b - 1
	Fn9834(m, GW)
	a = m.M
	b = m.StepsLeft
	goto s
kU:
	GV = *(*int32)(unsafe.Add(a, uint32(bw+24)))
	m.StepsLeft = b - 1
	Fn7127(m, GV)
	a = m.M
	b = m.StepsLeft
	goto s
kV:
	GU = *(*int32)(unsafe.Add(a, uint32(bw+8)))
	m.StepsLeft = b - 1
	Fn7127(m, GU)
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
	Fn9834(m, GT)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9834(m, ow)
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
	Fn9834(m, ov)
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
	Fn7127(m, Hq)
	a = m.M
	b = m.StepsLeft
	xn = *(*int32)(unsafe.Add(a, uint32(bx+8)))
	m.StepsLeft = b - 1
	Fn9834(m, bx)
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
	Fn9834(m, bx)
	a = m.M
	b = m.StepsLeft
	goto bg
lf:
	Hv = *(*int32)(unsafe.Add(a, uint32(bx+8)))
	m.StepsLeft = b - 1
	Fn7127(m, Hv)
	a = m.M
	b = m.StepsLeft
	goto t
lg:
	Hu = *(*int32)(unsafe.Add(a, uint32(bx+36)))
	m.StepsLeft = b - 1
	Fn9834(m, Hu)
	a = m.M
	b = m.StepsLeft
	goto t
lh:
	Ht = *(*int32)(unsafe.Add(a, uint32(bx+24)))
	m.StepsLeft = b - 1
	Fn7127(m, Ht)
	a = m.M
	b = m.StepsLeft
	goto t
li:
	Hs = *(*int32)(unsafe.Add(a, uint32(bx+8)))
	m.StepsLeft = b - 1
	Fn7127(m, Hs)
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
	Fn9834(m, Hr)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9834(m, oz)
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
	Fn9834(m, oy)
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
	Fn7127(m, Hy)
	a = m.M
	b = m.StepsLeft
	xp = *(*int32)(unsafe.Add(a, uint32(by+8)))
	m.StepsLeft = b - 1
	Fn9834(m, by)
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
	Fn9834(m, by)
	a = m.M
	b = m.StepsLeft
	goto bh
lm:
	HD = *(*int32)(unsafe.Add(a, uint32(by+8)))
	m.StepsLeft = b - 1
	Fn7127(m, HD)
	a = m.M
	b = m.StepsLeft
	goto u
ln:
	HC = *(*int32)(unsafe.Add(a, uint32(by+36)))
	m.StepsLeft = b - 1
	Fn9834(m, HC)
	a = m.M
	b = m.StepsLeft
	goto u
lo:
	HB = *(*int32)(unsafe.Add(a, uint32(by+24)))
	m.StepsLeft = b - 1
	Fn7127(m, HB)
	a = m.M
	b = m.StepsLeft
	goto u
lp:
	HA = *(*int32)(unsafe.Add(a, uint32(by+8)))
	m.StepsLeft = b - 1
	Fn7127(m, HA)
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
	Fn9834(m, Hz)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9834(m, oB)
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
	Fn9834(m, oA)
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
	Fn7127(m, HG)
	a = m.M
	b = m.StepsLeft
	xr = *(*int32)(unsafe.Add(a, uint32(bz+8)))
	m.StepsLeft = b - 1
	Fn9834(m, bz)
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
	Fn9834(m, bz)
	a = m.M
	b = m.StepsLeft
	goto bi
lt:
	HL = *(*int32)(unsafe.Add(a, uint32(bz+8)))
	m.StepsLeft = b - 1
	Fn7127(m, HL)
	a = m.M
	b = m.StepsLeft
	goto v
lu:
	HK = *(*int32)(unsafe.Add(a, uint32(bz+36)))
	m.StepsLeft = b - 1
	Fn9834(m, HK)
	a = m.M
	b = m.StepsLeft
	goto v
lv:
	HJ = *(*int32)(unsafe.Add(a, uint32(bz+24)))
	m.StepsLeft = b - 1
	Fn7127(m, HJ)
	a = m.M
	b = m.StepsLeft
	goto v
lw:
	HI = *(*int32)(unsafe.Add(a, uint32(bz+8)))
	m.StepsLeft = b - 1
	Fn7127(m, HI)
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
	Fn9834(m, HH)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9834(m, oF)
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
	Fn9834(m, oE)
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
	Fn7127(m, HO)
	a = m.M
	b = m.StepsLeft
	xt = *(*int32)(unsafe.Add(a, uint32(bA+8)))
	m.StepsLeft = b - 1
	Fn9834(m, bA)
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
	Fn9834(m, bA)
	a = m.M
	b = m.StepsLeft
	goto bj
lA:
	HT = *(*int32)(unsafe.Add(a, uint32(bA+8)))
	m.StepsLeft = b - 1
	Fn7127(m, HT)
	a = m.M
	b = m.StepsLeft
	goto w
lB:
	HS = *(*int32)(unsafe.Add(a, uint32(bA+36)))
	m.StepsLeft = b - 1
	Fn9834(m, HS)
	a = m.M
	b = m.StepsLeft
	goto w
lC:
	HR = *(*int32)(unsafe.Add(a, uint32(bA+24)))
	m.StepsLeft = b - 1
	Fn7127(m, HR)
	a = m.M
	b = m.StepsLeft
	goto w
lD:
	HQ = *(*int32)(unsafe.Add(a, uint32(bA+8)))
	m.StepsLeft = b - 1
	Fn7127(m, HQ)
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
	Fn9834(m, HP)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9834(m, oJ)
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
	Fn9834(m, oI)
	a = m.M
	b = m.StepsLeft
	goto w
ep:
	m.G0 = f + 320
	m.StepsLeft = b
	return e
}
func Fn9513(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn9195(m, kq, kp, kn, ko, 265)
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
	oV = 18091996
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
	tW = int32(*(*uint8)(unsafe.Add(a, uint32(dU)+uint32(_consts[72]))))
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
	Fn9516(m, gY, gW, gX, 16888734, 25)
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
	t9 = Fn9205(m, g, a2, g0)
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
	Fn9516(m, g3, g1, g2, 16827587, 27)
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
	Fn9516(m, g8, g6, g7, 16832171, 35)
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
	uD = Fn9521(m, aH, hg)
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
	uJ = Fn9521(m, aH, hi)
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
	uO = Fn9205(m, aN, hk, cA)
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
	uS = Fn9207(m, aN, hm, cA)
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
	uX = Fn9205(m, aN, ho, bq)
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
	u1 = Fn9207(m, aN, hq, bq)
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
	Fn9516(m, hv, ht, hu, 16888734, 25)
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
	Fn9160(m, K, hw, dq)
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
	Fn9511(m, hI, 251)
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
	Fn9511(m, hL, 251)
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
	Fn9162(m, hB, bf)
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
	p4 = base.B2i32(k0 == 18091984)
	if k0 == 18091984 {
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
	*(*int32)(unsafe.Add(a, uint32(hA))) = 18091984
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
	Fn9511(m, hM, 257)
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
	Fn9516(m, hP, hR, hQ, 16786795, 20)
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
	wk = Fn9168(m, hB, e0)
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
	Fn9516(m, ic, ia, ib, 16875289, 22)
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
	Fn9511(m, ik, 251)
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
	Fn9162(m, in, cF)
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
	if fp == 18091984 {
		iq = eg
		goto E
	}
	xf = *(*int32)(unsafe.Add(a, uint32(eg)))
	ip = xf
	goto f1
ga:
	*(*int32)(unsafe.Add(a, uint32(io))) = 18091984
	iq = eg
	goto E
f2:
	m.StepsLeft = b - 1
	Fn9511(m, ip, 257)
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
	xl = Fn9168(m, lj, cF)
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
	Fn9507(m, fu, bI, ft)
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
	Fn9160(m, co, fA, i2)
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
	Fn9516(m, i6, i4, i5, 16832171, 35)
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
	Fn9507(m, i7, cp, i9)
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
	yi = Fn9205(m, bv, fP, cr)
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
	Fn9516(m, jg, je, jf, 16827587, 27)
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
	Fn9516(m, jl, jj, jk, 16832171, 35)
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
	yF = Fn9205(m, aF, bQ, fT)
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
	Fn9516(m, js, jq, jr, 16827587, 27)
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
	Fn9516(m, jw, ju, jv, 16832171, 35)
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
	Fn9160(m, aP, ev, ew)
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
	Fn9507(m, ml, jy, dk)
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
	zI = Fn9513(m, bR, jW, fY, sh, aR)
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
	Fn9160(m, bk, gn, j3)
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
	Fn9160(m, bk, j4, eG)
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
	Fn9507(m, j6, by, a3)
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
	Fn9511(m, ol, kc)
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
func Fn9789(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, b int32
	a = *(*int32)(unsafe.Add(c, uint32(l0)+56))
	if a < 0 {
		*(*int32)(unsafe.Add(c, _consts[2])) = 8
		b = -1
	} else {
		b = a
	}
	return b
}
